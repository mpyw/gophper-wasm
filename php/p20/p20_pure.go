//go:build !arm64 && !amd64

package p20
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p19"
"unsafe"
)
func Fn14215(m*base.Module)int32{a:=m.M
var h,q,b,r,s,t,c,u,v,i,w,x,y,d,j,z int32
var A,B,C,D,E,e,k,F,G,H,g,I,l,J,n,o int32
var K,L,p,N,O,f int32
_=O
h=0
q=m.G0
b=q-368
m.G0=b
*_i32(a,uint32(b)+12)=h
r=Fn14217(m,1,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{f=h
goto b
}
t=Fn37990(m,b+16,28151284)
a=m.M
if t==0{f=1
goto b
}
c=Fn33865(m,1,b+16,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+12)
if 0<v{f=0
goto b
}
i=0
*_i32(a,uint32(b)+92)=i
w=Fn33869(m,c,i,b+96,128,b+92)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+92)
d=0
*_i32(a,uint32(b)+364)=d
*_i32(a,uint32(b)+360)=d
if y<=d{goto d
}
j=d
e:Fn35786(m,28151348,128,b+360,b+96,j,-1,b+364)
a=m.M
z= *_i32(a,uint32(b)+364)
if z<=0{goto f
}
g:B=0
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(B)
h: *_i32(a,uint32(b)+92)=0
C=Fn33869(m,c,1,b+96,128,b+92)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+92)
e=0
*_i32(a,uint32(b)+364)=e
*_i32(a,uint32(b)+360)=e
if E<=e{goto i
}
k=e
j:Fn35786(m,28151476,128,b+360,b+96,k,-1,b+364)
a=m.M
F= *_i32(a,uint32(b)+364)
if F<=0{goto k
}
l:H=0
*(*uint8)(unsafe.Add(a,_consts[1]))=uint8(H)
m:g=Fn33866(m,c,10)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=Fn33866(m,c,15)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(n)
*(*uint16)(unsafe.Add(a,_consts[3]))=uint16(n)
o=1
K=Fn33866(m,c,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto c
}
if g<=0{goto c
}
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(g)
if 0<l{goto n
}
p=g
o: *(*uint8)(unsafe.Add(a,_consts[4]))=uint8(p)
c:Fn32794(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn37985(m,28151284,b+16)
a=m.M
f=o
b:m.G0=b+368
return f
a:return 0
d:j=w
goto e
f:A= *_i32(a,uint32(b)+360)
if A<128{goto h
}
goto g
i:k=C
goto j
k:G= *_i32(a,uint32(b)+360)
if G<128{goto m
}
goto l
n:p=l
goto o
}
func Fn14216(m*base.Module)int32{a:=m.M
var d,aB,b,aC,aD,aE,c,aF,aG,aH,aI,aJ,k,L,aK,aL int32
var aM,aN,aO,aP,l,N,aQ,aR,aS,aT,aU,aV,n,O,aW,aX int32
var aY,aZ,a0,a1,o,P,a2,a3,a4,z,a5,Q,a6,R,a7,a8 int32
var S,T,a9,ba,A,U,V,W,X,B,Y,Z,e,p,aa,C int32
var ab,D,ac,E,F,G,bb,ad,ae,q,r,g,H,af,bc,ag int32
var s,ah,t,u,f,ai,v,h,aj,w,x,ak,i,al,am,y int32
var an,I,ao,ap,aq,ar,J,bd,as,be,bf,at,bg,j,au,av int32
var aw,bh,bi,bj,bk,ax,bl,ay,az,aA,bm,bn,bo,bp,K int32
_,_=a9,bp
d=0
aB=m.G0
b=aB-624
m.G0=b
base.MemoryFill(m,b+16,d,int32(256))
*_i32(a,uint32(b)+12)=d
aC=Fn14217(m,4,b+272)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{K=d
goto d
}
aE=Fn37990(m,b+272,28151607)
a=m.M
if aE!=0{goto k
}
l:K=1
d:m.G0=b+624
return K
a:return 0
k:c=Fn33865(m,2,b+272,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+12)
if 0<aG{K=d
goto d
}
*_i32(a,uint32(b)+348)=0
aH=Fn33869(m,c,8,b+352,128,b+348)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+348)
k=0
*_i32(a,uint32(b)+620)=k
*_i32(a,uint32(b)+616)=k
if aJ<=k{goto m
}
L=k
n:Fn35786(m,28151799,128,b+616,b+352,L,-1,b+620)
a=m.M
aK= *_i32(a,uint32(b)+620)
if aK<=0{goto o
}
p:aM=0
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(aM)
q: *_i32(a,uint32(b)+348)=0
aN=Fn33869(m,c,10,b+352,128,b+348)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+348)
l=0
*_i32(a,uint32(b)+620)=l
*_i32(a,uint32(b)+616)=l
if aP<=l{goto r
}
N=l
s:Fn35786(m,28151927,128,b+616,b+352,N,-1,b+620)
a=m.M
aQ= *_i32(a,uint32(b)+620)
if aQ<=0{goto t
}
u:aS=0
*(*uint8)(unsafe.Add(a,_consts[6]))=uint8(aS)
v: *_i32(a,uint32(b)+348)=0
aT=Fn33869(m,c,17,b+352,128,b+348)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+348)
n=0
*_i32(a,uint32(b)+620)=n
*_i32(a,uint32(b)+616)=n
if aV<=n{goto w
}
O=n
x:Fn35786(m,28152055,128,b+616,b+352,O,-1,b+620)
a=m.M
aW= *_i32(a,uint32(b)+620)
if aW<=0{goto y
}
z:aY=0
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(aY)
A: *_i32(a,uint32(b)+348)=0
aZ=Fn33869(m,c,6,b+352,128,b+348)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+348)
o=0
*_i32(a,uint32(b)+620)=o
*_i32(a,uint32(b)+616)=o
if a1<=o{goto B
}
P=o
C:Fn35786(m,28152186,128,b+616,b+352,P,-1,b+620)
a=m.M
a2= *_i32(a,uint32(b)+620)
if a2<=0{goto D
}
E:a4=0
*(*uint8)(unsafe.Add(a,_consts[8]))=uint8(a4)
F:z=Fn33866(m,c,10)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Q=Fn33866(m,c,15)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
R=0
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(R)
*(*uint16)(unsafe.Add(a,_consts[10]))=uint16(R)
a7=Fn33866(m,c,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto e
}
if z<=0{goto e
}
*(*uint8)(unsafe.Add(a,_consts[10]))=uint8(z)
if 0<Q{goto G
}
S=z
H: *(*uint8)(unsafe.Add(a,_consts[11]))=uint8(S)
e:T=127
a9=Fn33868(m,c,b+16,T,b+12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
A=b+16
U=164
V=int32(*_u16(a,uint32(A)))
if V==U{Z=A
goto I
}
W=A
X=V
J:if X==0{goto K
}
B=W+2
Y=int32(*_u16(a,uint32(B)))
if Y!=U{W=B
X=Y
goto J
}
Z=B
I:e=Z
L:p=b+16
aa=23789262
C= -3
M:ab=C+1
D=aa+2
ac=int32(*_u16(a,uint32(D)))
if ac==0{goto N
}
if ac&63488!=55296{aa=D
C=ab
goto M
}
N:E=D
F=ab
O:G=F+1
bb=int32(*_u16(a,uint32(E)))
if bb!=0{E=E+2
F=G
goto O
}
ad=int32(*_u16(a,uint32(p)))
if ad==0{y= -1
goto f
}
ae=F+2
q=ad
r=d
P:g=r+1
if q&63488!=55296{goto Q
}
s=q&65535
if s&1024!=0{t=g
u=s
goto g
}
ah=int32(*_u16(a,uint32(p+g<<1)))
if ah&64512!=56320{t=g
u=s
goto g
}
t=r+2
u=s<<10+ah-56613888
g:f=C+3
R:if ae<=f{i=t
goto b
}
ai=1
v=f+ai
h=int32(*_u16(a,uint32(f<<(uint(ai)%32))+uint32(_consts[12])))
if h&64512!=55296{w=h
x=v
goto c
}
if f==G{w=h
x=v
goto c
}
aj=int32(*_u16(a,uint32(v<<1)+uint32(_consts[12])))
if aj&64512!=56320{w=h
x=v
goto c
}
w=h<<10+aj-56613888
x=f+2
c:if w!=u{f=x
goto R
}
if uint32(u)<65536{goto S
}
ak= -2
T:y=ak+t
f:an=0
if an<=y{goto U
}
I=an
V:ao=0
ap=base.B2i32(e!=0)&base.B2i32(I!=ao)&base.B2i32(uint32(e)<uint32(I))
*(*uint8)(unsafe.Add(a,_consts[13]))=uint8(ap)
if e==ao{J=d
goto h
}
if ap!=0{goto W
}
if uint32(e)<=uint32(b+16){J=d
goto h
}
aq= -2
X:ar=int32(*_u16(a,uint32(aq+e)))
J=base.B2i32(ar==8239)|base.B2i32(ar&65407==32)
h: *(*uint8)(unsafe.Add(a,_consts[14]))=uint8(J)
Fn32794(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+12)=0
as=b+16
be=Fn35198(m,b+272,as,127,b+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
at=0
bg= *_i32(a,uint32(b)+12)
if bg<=at{goto Y
}
j=at
Z:au=as+j<<1
av=0
*_u16(a,uint32(au))=uint16(av)
if av<j{goto aa
}
ay=j
az=T
ab: *(*uint8)(unsafe.Add(a,_consts[15]))=uint8(az)
aA=0
*_i32(a,uint32(b)+352)=aA
*_i32(a,uint32(b)+620)=aA
Fn35786(m,28151671,128,b+620,b+16,ay,-1,b+352)
a=m.M
bm= *_i32(a,uint32(b)+352)
if bm<=0{goto ac
}
i:bo=0
*(*uint8)(unsafe.Add(a,_consts[16]))=uint8(bo)
ad:bp=Fn37985(m,28151607,b+272)
a=m.M
goto l
m:L=aH
goto n
o:aL= *_i32(a,uint32(b)+616)
if aL<128{goto q
}
goto p
r:N=aN
goto s
t:aR= *_i32(a,uint32(b)+616)
if aR<128{goto v
}
goto u
w:O=aT
goto x
y:aX= *_i32(a,uint32(b)+616)
if aX<128{goto A
}
goto z
B:P=aZ
goto C
D:a3= *_i32(a,uint32(b)+616)
if a3<128{goto F
}
goto E
G:S=Q
goto H
K:e=0
goto L
j:y=am
goto f
ae:am=i^ -1
goto j
b:al=int32(*_u16(a,uint32(p+i<<1)))
if al!=0{q=al
r=i
goto P
}
goto ae
Q:if G== -1{i=g
goto b
}
H=23789264
af=ae
af:bc=int32(*_u16(a,uint32(H)))
if bc==q&65535{am=r
goto j
}
ag=af-1
if ag!=0{H=H+2
af=ag
goto af
}
i=g
goto b
S:ak= -1
goto T
U:I=y<<1+p
goto V
W:aq=2
goto X
Y:j=be
goto Z
aa:aw=b+12
bh= *_i32(a,uint32(aw))
if bh<=0{goto ag
}
ax=0
ah:bl=32
*_u16(a,uint32(au))=uint16(bl)
ay=j+1
az=ax
goto ab
ag:bi=Fn35207(m,b+16,aw)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(bi))
ax=bk
goto ah
ac:bn= *_i32(a,uint32(b)+620)
if bn<128{goto ad
}
goto i
goto i
}
func Fn14218(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var k,v,w,l,e,n,b,o,p,d,f,h,q,x,r,s int32
var t,i,g,y,z,A,a,j,u int32
k=Fn14219(m,l0)
c=m.M
v=m.ExcPending
if v!=0{goto f
}
if k!=0{goto g
}
if l0==14{goto h
}
e=l0>>16
n=65535
b=l0&n
if b!=n{goto c
}
if 5<e{goto c
}
o= *(*int32)(unsafe.Add(c,uint32(l1+e<<2)))
if o!=0{goto i
}
p=9324597
j:j=p
d:u=j
k:return u
f:return 0
g:u=k
goto k
h:w= *(*int32)(unsafe.Add(c,uint32(l1)))
if w!=0{goto l
}
l=9272088
m:j=l
goto d
l:l=9370927
goto m
c:d=9844351
switch e-1{case 0:goto n
case 1:goto o
default:a=d
case 3:goto p
case 4:goto q
}
a:j=a
goto d
i:p=o+8
goto j
e:y=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if y==0{a=g
goto a
}
z= *(*int32)(unsafe.Add(c,uint32(l1+e<<2)))
A=Fn37851(m,g,z)
c=m.M
a=A
goto a
b:if b!=0{goto r
}
i=f
s:if e==1{a=i
goto a
}
g=i
goto e
q:if 3<uint32(b){a=d
goto a
}
f=26937136
goto b
p:if b==0{g=d
goto e
}
a=d
goto a
o:if 49<uint32(b){a=d
goto a
}
f=26936816
goto b
n:if 1<uint32(b){a=d
goto a
}
f=26936804
goto b
r:h=f
q=b
t:x=Fn37997(m,h)
c=m.M
r=1
s=x+h+r
t=q-r
if t!=0{h=s
q=t
goto t
}
i=s
goto s
}
func Fn14219(m*base.Module,l0 int32)int32{b:=m.M
var e,L,a,N,O,P,u,v,c,Q,R,f,q,S,T,U int32
var g,w,V,W,X,x,h,r,Y,Z,aa,i,y,ab,ac,ad int32
var z,j,s,ae,af,ag,k,A,ah,ai,aj,B,l,t,ak,al int32
var am,n,C,an,ao,ap,D,E,aq,ar,as,o,F,at,au,av int32
var aw,ax,ay,p,G,az,aA,aB,aC,H,aD,aE,aF,aG,aH,I int32
var aI,aJ,J,aK,aL,aM,K,aN,d int32
var aO int64
_,_=aH,aN
e=0
L=m.G0
a=L-368
m.G0=a
if uint32(l0-131072)<=43{goto c
}
if l0&-2==65536{goto d
}
if l0!=262159{d=e
goto b
}
aK=Fn14216(m)
b=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{d=e
goto b
}
aM=int32(*(*uint8)(unsafe.Add(b,_consts[13])))
if aM!=0{goto e
}
K=43
f: *(*uint8)(unsafe.Add(b,_consts[17]))=uint8(K)
aN=Fn37985(m,28152401,28151799)
b=m.M
d=28152400
b:m.G0=a+368
return d
c: *(*int32)(unsafe.Add(b,uint32(a)+12))=0
N=Fn14217(m,2,a+16)
b=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{d=e
goto b
}
P=Fn37990(m,a+16,28152529)
b=m.M
if P!=0{goto g
}
h:d=l0<<7+11375377
goto b
a:return 0
g:u=2
v=0
c=Fn33813(m,u,u,a+16,v,v,a+12)
b=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<R{d=e
goto b
}
f=28152593
q=1
i: *(*int32)(unsafe.Add(b,uint32(a)+92))=0
S=Fn33820(m,c,14,q,a+96,a+92)
b=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(b,uint32(a)+92))
g=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=g
*(*int32)(unsafe.Add(b,uint32(a)+360))=g
if U<=g{goto j
}
w=g
k:Fn35786(m,f,128,a+360,a+96,w,-1,a+364)
b=m.M
V= *(*int32)(unsafe.Add(b,uint32(a)+364))
if V<=0{goto l
}
m:X=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(X)
n:x=q+1
if x!=8{f=f+128
q=x
goto i
}
h=28153489
r=1
o: *(*int32)(unsafe.Add(b,uint32(a)+92))=0
Y=Fn33820(m,c,3,r,a+96,a+92)
b=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(b,uint32(a)+92))
i=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=i
*(*int32)(unsafe.Add(b,uint32(a)+360))=i
if aa<=i{goto p
}
y=i
q:Fn35786(m,h,128,a+360,a+96,y,-1,a+364)
b=m.M
ab= *(*int32)(unsafe.Add(b,uint32(a)+364))
if ab<=0{goto r
}
s:ad=0
*(*uint8)(unsafe.Add(b,uint32(h)))=uint8(ad)
t:z=r+1
if z!=8{h=h+128
r=z
goto o
}
j=28154385
s=0
u: *(*int32)(unsafe.Add(b,uint32(a)+92))=0
ae=Fn33820(m,c,11,s,a+96,a+92)
b=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(b,uint32(a)+92))
k=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=k
*(*int32)(unsafe.Add(b,uint32(a)+360))=k
if ag<=k{goto v
}
A=k
w:Fn35786(m,j,128,a+360,a+96,A,-1,a+364)
b=m.M
ah= *(*int32)(unsafe.Add(b,uint32(a)+364))
if ah<=0{goto x
}
y:aj=0
*(*uint8)(unsafe.Add(b,uint32(j)))=uint8(aj)
z:B=s+1
if B!=12{j=j+128
s=B
goto u
}
l=28155921
t=0
A: *(*int32)(unsafe.Add(b,uint32(a)+92))=0
ak=Fn33820(m,c,1,t,a+96,a+92)
b=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(b,uint32(a)+92))
n=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=n
*(*int32)(unsafe.Add(b,uint32(a)+360))=n
if am<=n{goto B
}
C=n
C:Fn35786(m,l,128,a+360,a+96,C,-1,a+364)
b=m.M
an= *(*int32)(unsafe.Add(b,uint32(a)+364))
if an<=0{goto D
}
E:ap=0
*(*uint8)(unsafe.Add(b,uint32(l)))=uint8(ap)
F:D=t+1
if D!=12{l=l+128
t=D
goto A
}
E=0
*(*int32)(unsafe.Add(b,uint32(a)+92))=E
aq=Fn33820(m,c,5,E,a+96,a+92)
b=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(b,uint32(a)+92))
o=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=o
*(*int32)(unsafe.Add(b,uint32(a)+360))=o
if as<=o{goto G
}
F=o
H:Fn35786(m,28157457,128,a+360,a+96,F,-1,a+364)
b=m.M
at= *(*int32)(unsafe.Add(b,uint32(a)+364))
if at<=0{goto I
}
J:av=0
*(*uint8)(unsafe.Add(b,_consts[18]))=uint8(av)
K: *(*int32)(unsafe.Add(b,uint32(a)+92))=0
aw=Fn33820(m,c,5,1,a+96,a+92)
b=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(b,uint32(a)+92))
p=0
*(*int32)(unsafe.Add(b,uint32(a)+364))=p
*(*int32)(unsafe.Add(b,uint32(a)+360))=p
if ay<=p{goto L
}
G=p
M:Fn35786(m,28157585,128,a+360,a+96,G,-1,a+364)
b=m.M
az= *(*int32)(unsafe.Add(b,uint32(a)+364))
if az<=0{goto N
}
O:aB=0
*(*uint8)(unsafe.Add(b,_consts[19]))=uint8(aB)
P:Fn32794(m,c)
b=m.M
aC=m.ExcPending
if aC!=0{goto a
}
H=2
Fn14220(m,a+16,H,H,28157713)
b=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn14220(m,a+16,-1,3,28157841)
b=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn14220(m,a+16,2,-1,28157969)
b=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(b,_consts[20]))
*(*int32)(unsafe.Add(b,_consts[21]))=aG
aO= *(*int64)(unsafe.Add(b,_consts[22]))
*(*int64)(unsafe.Add(b,_consts[23]))=aO
aH=Fn37985(m,28152529,a+16)
b=m.M
goto h
j:w=S
goto k
l:W= *(*int32)(unsafe.Add(b,uint32(a)+360))
if W<128{goto n
}
goto m
p:y=Y
goto q
r:ac= *(*int32)(unsafe.Add(b,uint32(a)+360))
if ac<128{goto t
}
goto s
v:A=ae
goto w
x:ai= *(*int32)(unsafe.Add(b,uint32(a)+360))
if ai<128{goto z
}
goto y
B:C=ak
goto C
D:ao= *(*int32)(unsafe.Add(b,uint32(a)+360))
if ao<128{goto F
}
goto E
G:F=aq
goto H
I:au= *(*int32)(unsafe.Add(b,uint32(a)+360))
if au<128{goto K
}
goto J
L:G=aw
goto M
N:aA= *(*int32)(unsafe.Add(b,uint32(a)+360))
if aA<128{goto P
}
goto O
d:if l0==65536{goto Q
}
I=28151476
R:aI=Fn14215(m)
b=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{goto S
}
J=0
T:d=J
goto b
Q:I=28151348
goto R
S:J=I
goto T
e:K=45
goto f
}
func Fn14221(m*base.Module,l0 int32)int32{a:=m.M
var b,g,c,d,e,h,i,f int32
b=Fn14219(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[24]))
if c!=0{goto c
}
d=28255024
*(*int32)(unsafe.Add(a,_consts[24]))=d
e=d
d:h=Fn14218(m,l0,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=h
e:return f
a:return 0
b:f=b
goto e
c:e=c
goto d
}
func Fn23606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,mM,mN,mO,c,e,b,hF,hG,mP,mQ,mR,mS,mT,eX,bm int32
var eY,bL,eZ,co,e0,c2,e1,e2,e3,hH,hI,mU,a5,a6,a7,a8 int32
var a9,ba,bb,mV,hJ,mW,mX,aT,mY,e4,bn,e5,mZ,hK,hL,m0 int32
var e6,e7,hM,m1,m2,e8,m3,hN,m4,m5,m6,e9,fa,fb,fc,fd int32
var fe,hO,m7,m8,m9,hP,bc,hQ,na,hR,hS,hT,nb,hU,hV,nc int32
var nd,ne,nf,ng,nh,ni,c3,hW,nj,hX,hY,nk,hZ,nl,nm,ff int32
var nn,h0,c4,h1,no,h2,h3,np,h4,nq,nr,fg,c5,h5,ns,h6 int32
var h7,c6,h8,nt,h9,ia,ib,nu,fh,nv,nw,c7,nx,ny,c8,ic int32
var id,ie,c9,ig,fi,nz,nA,nB,da,ih,ii,ij,nC,nD,nE,nF int32
var db,ik,fj,nG,nH,nI,dc,il,im,in,nJ,nK,nL,nM,nN,io int32
var nO,nP,ip,nQ,iq,nR,ir,g,nS,nT,aU,nU,fk,is,it,aH int32
var nV,nW,fl,nX,iu,iv,nY,nZ,iw,n0,cp,ix,n1,n2,n3,dd int32
var n4,n5,n6,n7,iy,fm,iz,n8,n9,oa,iA,ob,oc,fn,od,iB int32
var iC,oe,of,og,iD,oh,oi,oj,ok,iE,fo,iF,cq,ol,iG,om int32
var on,iH,oo,op,cr,oq,iI,or,cs,fp,iJ,fq,os,ot,de,iK int32
var iL,iM,ou,ov,df,ow,ox,oy,iN,fr,oz,oA,oB,oC,fs,ct int32
var ft,dg,O,bd,oD,oE,iO,iP,oF,iQ,dh,di,fu,oG,oH,oI int32
var iR,iS,iT,iU,oJ,oK,fv,iV,fw,dj,dk,dl,oL,oM,iW,fx int32
var dm,dn,do,dp,oN,oO,oP,fy,oQ,oR,oS,dq,dr,cu,cv,oT int32
var oU,iX,iY,oV,l,aV,j,H,aW,iZ,ds,fz,i0,oW,oX,i1 int32
var i2,oY,oZ,o0,o1,fA,o2,o3,dt,o4,du,fB,o5,aI,o6,fC int32
var fD,fE,i3,o7,o8,o9,pa,pb,pc,pd,pe,i4,pf,i5,pg,ph int32
var i6,i7,pi,i8,pj,pk,i9,pl,ja,pm,pn,po,jb,jc,pp,pq int32
var pr,jd,ps,pt,je,pu,pv,pw,px,fF,be,py,aJ,jf,pz,jg int32
var pA,pB,pC,jh,pD,B,pE,pF,pG,ji,pH,pI,pJ,pK,pL,pM int32
var pN,pO,jj,pP,pQ,pR,pS,jk,pT,pU,pV,jl,pW,pX,jm,bo int32
var pY,pZ,fG,jn,fH,dv,jo,p0,p1,jp,fI,jq,fJ,dw,jr,p2 int32
var p3,p4,p5,js,p6,p7,ai,aX,p8,p9,qa,qb,qc,qd,qe,qf int32
var qg,qh,qi,qj,qk,ql,qm,qn,qo,jt,qp,qq,qr,ju,qs,qt int32
var qu,qv,qw,qx,C,D,qy,jv,qz,jw,dx,jx,fK,qA,qB,dy int32
var jy,jz,jA,dz,qC,qD,qE,qF,bM,bf,fL,cw,qG,fM,dA,qH int32
var jB,dB,qI,jC,cx,cy,bg,qJ,fN,qK,dC,jD,qL,fO,fP,fQ int32
var jE,qM,qN,qO,jF,jG,jH,fR,jI,dD,fS,jJ,jK,qP,qQ,qR int32
var qS,qT,qU,bp,bN,bO,bP,bQ,bR,bS,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,cz,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,qV,jL int32
var bh,aY,z,aZ,aj,bT,cA,P,cB,cC,a0,bU,bi,bV,bW,cD int32
var bX,bY,bZ,b0,b1,b2,b3,fT,qW,qX,qY,fU,jM,jN,dX,w int32
var bq,Q,dY,cE,cF,fV,jO,dZ,qZ,d0,jP,b4,d1,jQ,d2,jR int32
var fW,jS,jT,q0,jU,d3,jV,q1,q2,jW,jX,q3,b5,jY,jZ,d4 int32
var j0,fX,j1,j2,q4,j3,d5,j4,q5,q6,j5,j6,q7,fY,fZ,f0 int32
var j7,q8,q9,j8,d6,f1,j9,ra,rb,d7,f2,ka,rc,rd,d8,f3 int32
var kb,re,rf,kc,cG,bj,rg,rh,kd,ke,f4,ri,f5,f6,f7,kf int32
var kg,cH,rj,rk,rl,kh,ki,f8,rm,rn,ro,s,rp,kj,rq,rr int32
var rs,rt,ru,rv,rw,f9,rx,ry,rz,rA,ga,br,bs,kk,gb,gc int32
var gd,kl,rB,km,rC,cI,cJ,cK,cL,cM,cN,kn,cO,cP,cQ,cR int32
var ge,R,E,I,S,A,T,U,V,W,X,x,Y,Z,aa,F int32
var aK,ab,ac,ad,J,ae,af,ag,ah,rD,rE,rF,gf,gg,gh,gi int32
var ko,rG,rH,kp,rI,d9,gj,kq,rJ,rK,rL,rM,rN,kr,ea,rO int32
var ks,a1,aL,G,bt,bu,bv,t,K,a2,L,bw,bx,a3,by,bz int32
var aM,bk,bA,bB,bC,bD,bE,bF,bG,eb,kt,ku,kv,gk,rP,kw int32
var kx,ec,rQ,ky,kz,kA,kB,rR,rS,gl,gm,gn,kC,rT,rU,kD int32
var kE,kF,kG,ed,kH,rV,rW,gp,gq,gr,kI,rX,rY,kJ,kK,b6 int32
var rZ,kL,kM,gs,r0,gt,gu,gv,kN,kO,cS,r1,r2,r3,kP,kQ int32
var gw,r4,r5,r6,u,r7,kR,r8,r9,sa,sb,sc,sd,se,gx,sf int32
var sg,sh,si,gy,bH,bI,sj,kS,sk,sl,sm,sn,kT,so,sp,kU int32
var gz,gA,sq,kV,kW,kX,kY,kZ,ak,al,aN,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aO,aE,k0 int32
var sr,cT,gB,gC,gD,gE,gF,gG,b7,gH,gI,gJ,gK,ee,k1,gL int32
var gM,gN,ef,gO,gP,ss,k2,st,su,sv,f,i,h,y,aF,N int32
var n,aP,cU,b8,o,aQ,a4,cV,b9,cW,eg,cX,eh,ei,ca,ej int32
var gQ,sw,sx,sy,ek,gR,k3,sz,sA,gS,sB,el,gT,k4,sC,sD int32
var em,gU,k5,sE,sF,gV,aR,sG,k6,en,gW,k7,sH,sI,sJ,sK int32
var p,gX,cY,eo,k8,k9,la,gY,sL,lb,lc,ep,sM,ld,le,lf int32
var lg,sN,sO,gZ,g0,g1,lh,sP,sQ,li,lj,lk,ll,eq,lm,sR int32
var sS,g2,g3,g4,ln,sT,sU,lo,lp,cZ,er,g5,lq,sV,sW,es int32
var g6,lr,sX,sY,et,g7,ls,sZ,s0,s1,s2,s3,lt,k,s4,bJ int32
var aG,cb,eu,ev,g8,lu,s5,s6,ew,g9,lv,s7,s8,ex,ha,lw int32
var s9,ta,tb,tc,td,lx,ly,te,tf,cc,lz,tg,cd,hb,lA,ey int32
var hc,th,ez,hd,he,hf,lB,ti,tj,lC,c0,lD,tk,lE,tl,lF int32
var tm,lG,lH,tn,lI,to,tp,tq,tr,ts,lJ,eA,tt,lK,lL,lM int32
var lN,lO,hg,tu,tv,lP,tw,tx,lQ,eB,hh,lR,ty,tz,eC,hi int32
var lS,tA,tB,lT,tC,lU,hj,eD,hk,eE,tD,lV,lW,tE,lX,tF int32
var tG,tH,v,tI,tJ,tK,tL,tM,hl,tN,tO,tP,tQ,tR,eF,tS int32
var tT,tU,tV,tW,tX,eG,lY,lZ,l2,tY,tZ,t0,hm,hn,t1,ho int32
var t2,l3,t3,t4,t5,hp,l4,eH,ce,l5,l6,t6,eI,eJ,eK,t7 int32
var t8,t9,hq,hr,l7,l8,hs,l9,ma,ua,mb,mc,md,eL,ub,uc int32
var eM,ud,ue,me,uf,mf,ug,uh,ht,mg,eN,cf,mh,mi,ui,eO int32
var eP,eQ,uj,uk,ul,hu,hv,mj,mk,hw,ml,mm,um,mn,mo,mp int32
var eR,un,uo,eS,up,hx,hy,uq,ur,hz,cg,aS,ch,ci,cj,us int32
var mq,ut,mr,uu,uv,eT,hA,uw,ux,uy,ms,mt,uz,uA,bl,bK int32
var mu,uB,hB,mv,uC,mw,hC,mx,uD,my,uE,mz,eU,uF,mA,mB int32
var eV,uG,mC,mD,mE,uH,uI,mF,uJ,uK,uL,hD,uM,mG,eW,uN int32
var q,r int32
var mH float64
var ck,c1,cl,cm,mI,cn,hE,mJ,mK,mL,uO int64
_,_,_,_,_,_,_,_,_,_,_=mW,nK,n3,oZ,pK,pN,pP,pW,p6,qj,ql
d=0
mM=m.G0
mN=m.G4
if mM-mN<65536{goto bw
}
mO=m.G0
c=mO-304
m.G0=c
e= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(e))
hF=int32(*_u8(a,uint32(l1)))
switch hF-20{case 0,30,119:goto bx
default:C=b
D=c
case 25,26:goto by
case 29,33,34,35,36,37,38:goto s
case 31,32:goto bz
case 40:goto bA
case 56:goto bB
case 122:goto bC
case 137:goto bD
case 152:goto bE
}
c:qy= *_i32(a,uint32(C)+40)
if qy!=0{goto bF
}
jv=0
bG:q=jv
r=D
b:m.G0=r+304
return q
bw:base.Wasm_trap_unreachable()
for{}
n:dE=l1
dF=b
dG=c
dH=bp
dI=e
dJ=d
dK=bN
dL=d
dM=bO
cz=e
dN=bP
dO=bQ
dP=bR
dQ=d
dR=b+124
dS=bS
dT=l1+44
dU=base.B2i32(bp==0)
dV=d
bH:dW= *_i32(a,uint32(cz)+4)
if dW==0{goto bI
}
qV= *_i32(a,uint32(dW))
if qV<=0{goto bJ
}
jL=0
bh=dE
aY=dF
z=dW+8
aZ=dG
aj=dH
bT=dI
cA=dJ
P=dK
cB=dL
cC=jL
a0=dM
bU=cz
bi=dN
bV=dO
bW=dP
cD=dQ
bX=dR
bY=dS
bZ=dT
b0=dU
b1=dW
b2=jL
b3=dV
bK:fT= *_i32(a,uint32(z)+8)
qW=int32(*_u8(a,uint32(z)+14))
if qW&64!=0{goto bL
}
if aj==0{a1=bh
aL=aY
G=z
bt=aZ
bu=aj
bv=bT
t=cA
K=P
a2=cB
L=cC
bw=a0
bx=bU
a3=bi
by=bV
bz=bW
aM=fT
bk=cD
bA=bX
bB=bY
bC=bZ
bD=b0
bE=b1
bF=b2
bG=b3
goto o
}
R=bh
E=aY
I=z
S=aZ
A=aj
T=bT
U=cA
V=P
W=cB
X=cC
x=a0
Y=bU
Z=bi
aa=bV
F=bW
aK=fT
ab=cD
ac=bX
ad=bY
J=bZ
ae=b0
af=b1
ag=b2
ah=b3
bM:if x==0{goto as
}
rD= *_i32(a,uint32(aK)+60)
if rD!=F{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
if F!=0{goto as
}
rE=int32(*_u8(a,uint32(x)))
if rE!=42{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
rF=int32(*_u8(a,uint32(x)+1))
if rF!=0{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
as:gf= *_i32(a,uint32(I)+4)
if gf!=0{goto bN
}
rI= *_i32(a,uint32(aK))
d9=0
bO:gj=int32(*_u8(a,uint32(d9+A)))
kq=int32(*_u8(a,uint32(d9+rI)))
if gj==kq{goto bP
}
rJ=int32(*_u8(a,uint32(gj)+uint32(_consts[25])))
rK=int32(*_u8(a,uint32(kq)+uint32(_consts[25])))
if rJ!=rK{goto bQ
}
bR:d9=d9+1
goto bO
bA: *_i32(a,uint32(l1)+28)= -1
qT= *_i32(a,uint32(l1)+8)
qU= *_i32(a,uint32(b))
bp=d
bN=qT
bO=d
bP=qU
bQ=l1+28
bR=d
bS=l1
goto n
bC:jw= *_i32(a,uint32(l1)+12)
dx= *_i32(a,uint32(e)+24)
if dx&40==0{goto L
}
if dx&32!=0{fK=8564039
goto at
}
if dx&4!=0{fK=8535269
goto at
}
if dx&8!=0{goto bS
}
jx=8586633
bT:fK=jx
at: *_i32(a,uint32(c)+244)=fK
*_i32(a,uint32(c)+240)=8642313
Fn22913(m,b,8615989,c+240)
a=m.M
qA=m.ExcPending
if qA!=0{goto a
}
qB= *_i32(a,uint32(b))
dy=l1
bU:jy= *_i32(a,uint32(dy)+4)
if jy&3==0{goto bV
}
bW:jA= *_i32(a,uint32(dy)+12)
if jA!=0{dy=jA
goto bU
}
L:dz= *_i32(a,uint32(l1)+16)
qC=int32(*_u8(a,uint32(dz)))
if qC==60{goto bX
}
qD= *_i32(a,uint32(dz)+16)
qE= *_i32(a,uint32(jw)+8)
qF= *_i32(a,uint32(dz)+12)
bM=qE
bf=qD
fL=qF
bY:cw= *_i32(a,uint32(fL)+8)
qG=int32(*_u8(a,uint32(b)+220))
if uint32(qG)<2{goto M
}
fM= *_i32(a,uint32(b)+280)
if fM==0{goto M
}
dA=fM
bZ:qH= *_i32(a,uint32(dA))
if bf==qH{goto b0
}
jB= *_i32(a,uint32(dA)+12)
if jB!=0{dA=jB
goto bZ
}
b1:dB=fM
b2:qI= *_i32(a,uint32(dB))
if fL==qI{goto b3
}
jC= *_i32(a,uint32(dB)+12)
if jC!=0{dB=jC
goto b2
}
M:cx= *_i32(a,uint32(bf)+8)
*_i32(a,uint32(l1)+28)= -1
cy=l1+28
bg= *_i32(a,uint32(b))
if bM==0{goto b4
}
qJ=int32(*_u8(a,uint32(e)+24))
if qJ&6!=0{goto b5
}
fN= *_i32(a,uint32(bg)+20)
if fN<=0{goto b6
}
qK= *_i32(a,uint32(bg)+16)
dC=0
b7:jD=qK+dC<<4
qL= *_i32(a,uint32(jD))
fO=bM
fP=qL
b8:fQ=int32(*_u8(a,uint32(fP)))
jE=int32(*_u8(a,uint32(fO)))
if fQ==jE{goto b9
}
qN=int32(*_u8(a,uint32(fQ)+uint32(_consts[25])))
qO=int32(*_u8(a,uint32(jE)+uint32(_consts[25])))
if qN!=qO{goto ca
}
cb:jF=1
fO=fO+jF
fP=fP+jF
goto b8
au:qz=122
*_u8(a,uint32(l1))=uint8(qz)
q=1
r=c
goto b
bE:ip= *_i32(a,uint32(b))
nQ=int32(*_u8(a,uint32(l1)+7))
if nQ&1!=0{goto cc
}
g=d
cd:nS=int32(*_u8(a,uint32(ip)+84))
nT= *_i32(a,uint32(e)+24)
aU= *_i32(a,uint32(l1)+20)
if aU!=0{goto ce
}
fk=d
cf:is= *_i32(a,uint32(l1)+8)
it=nS&255
aH=Fn23093(m,ip,is,fk,it,0)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
if aH==0{goto cg
}
iv= *_i32(a,uint32(aH)+20)
nY=int32(*_u8(a,uint32(aH)+5))
if nY&4==0{goto N
}
nZ= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nZ|524288
if fk==2{goto ch
}
n6= *_i32(a,uint32(aH)+32)
n7=int32(*_u8(a,uint32(n6)))
if n7==117{goto ci
}
iy=125829120
cj: *_i32(a,uint32(l1)+28)=iy
N:fm= *_i32(a,uint32(b))
iz= *_i32(a,uint32(fm)+364)
if iz==0{goto z
}
n8=int32(*_u8(a,uint32(fm)+181))
if n8!=0{goto z
}
n9=int32(*_u8(a,uint32(b)+220))
if n9!=0{goto z
}
oa= *_i32(a,uint32(fm)+368)
iA=0
ob= *_i32(a,uint32(aH)+32)
oc= *_i32(a,uint32(b)+260)
fn=m.T0[iz].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,oa,31,iA,ob,iA,oc)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
if fn==1{goto ck
}
if fn&-3==0{goto cl
}
iB=1
iC=8720278
cm:Fn22913(m,b,iC,0)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
*_i32(a,uint32(b)+12)=iB
*_i32(a,uint32(c)+64)=l1
Fn22913(m,b,9198376,c- -64)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
og= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=og+1
goto au
bx:nC=int32(*_u8(a,uint32(l1)+5))
if nC&16==0{C=b
D=c
goto c
}
nD= *_i32(a,uint32(e)+16)
if hF==20{goto cn
}
co:db= *_i32(a,uint32(e)+24)
if db&46!=0{goto cp
}
nJ= *_i32(a,uint32(l1)+20)
nK=Fn23505(m,l0,nJ)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
O:nM= *_i32(a,uint32(e)+16)
if nM!=nD{goto cq
}
cr:nP= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=nP|64
C=b
D=c
goto c
bD:c9= *_i32(a,uint32(e)+24)
if c9&46==0{C=b
D=c
goto c
}
if c9&32!=0{fi=8564039
goto av
}
if c9&4!=0{fi=8535269
goto av
}
if c9&8!=0{goto cs
}
ig=8586633
ct:fi=ig
av: *_i32(a,uint32(c)+116)=fi
*_i32(a,uint32(c)+112)=8553033
Fn22913(m,b,8615989,c+112)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
nA=122
*_u8(a,uint32(l1))=uint8(nA)
nB= *_i32(a,uint32(b))
da=l1
cu:ih= *_i32(a,uint32(da)+4)
if ih&3==0{goto cv
}
cw:ij= *_i32(a,uint32(da)+12)
if ij!=0{da=ij
goto cu
}
C=b
D=c
goto c
s:nh= *_i32(a,uint32(b))
ni=int32(*_u8(a,uint32(nh)+87))
if ni!=0{C=b
D=c
goto c
}
c3= *_i32(a,uint32(l1)+12)
hW=int32(*_u8(a,uint32(c3)))
if hW==176{goto cx
}
hX=hW
cy:hY=hX&255
if hY!=177{goto cz
}
hZ=c3
cA:nl= *_i32(a,uint32(hZ)+20)
nm= *_i32(a,uint32(nl))
ff=nm
cB:nn=int32(*_u8(a,uint32(l1)))
if nn==49{goto cC
}
c6= *_i32(a,uint32(l1)+16)
h8=int32(*_u8(a,uint32(c6)))
if h8==176{goto cD
}
h9=h8
cE:ia=h9&255
if ia==177{fh=c6
goto P
}
if ia==139{ib=c6
goto aw
}
c7=1
Q:if ff==c7{C=b
D=c
goto c
}
Fn22913(m,b,9045603,0)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
ny= *_i32(a,uint32(b))
c8=l1
cF:ic= *_i32(a,uint32(c8)+4)
if ic&3==0{goto cG
}
cH:ie= *_i32(a,uint32(c8)+12)
if ie!=0{c8=ie
goto cF
}
C=b
D=c
goto c
by:hP= *_i32(a,uint32(l1)+16)
if hP==0{goto s
}
bc=hP
cI:hQ= *_i32(a,uint32(bc)+4)
if hQ&532480!=0{goto cJ
}
nb=int32(*_u8(a,uint32(bc)))
hU=nb
cK:hV=hU&255
if base.B2i32(hV!=171)&base.B2i32(hV!=60)!=0{goto s
}
nc=Fn23606(m,l0,bc)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
if nc==2{q=2
r=c
goto b
}
ne=int32(*_u8(a,uint32(bc)))
if ne!=171{goto s
}
nf=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l1)+2)=uint8(nf)
ng=175
*_u8(a,uint32(l1))=uint8(ng)
q=0
r=c
goto b
bz:eX= *_i32(a,uint32(e)+12)
if eX==0{a5=d
a6=d
a7=d
a8=d
a9=d
ba=d
bb=d
goto h
}
bm= *_i32(a,uint32(eX)+16)
eY= *_i32(a,uint32(eX)+12)
if eY==0{a5=bm
a6=d
a7=d
a8=d
a9=d
ba=d
bb=d
goto h
}
bL= *_i32(a,uint32(eY)+16)
eZ= *_i32(a,uint32(eY)+12)
if eZ==0{a5=bm
a6=d
a7=bL
a8=d
a9=d
ba=d
bb=d
goto h
}
co= *_i32(a,uint32(eZ)+16)
e0= *_i32(a,uint32(eZ)+12)
if e0==0{a5=bm
a6=d
a7=bL
a8=co
a9=d
ba=d
bb=d
goto h
}
c2= *_i32(a,uint32(e0)+16)
e1= *_i32(a,uint32(e0)+12)
if e1==0{a5=bm
a6=c2
a7=bL
a8=co
a9=d
ba=d
bb=d
goto h
}
e2= *_i32(a,uint32(e1)+16)
e3= *_i32(a,uint32(e1)+12)
if e3==0{a5=bm
a6=c2
a7=bL
a8=co
a9=d
ba=d
bb=e2
goto h
}
hH= *_i32(a,uint32(e3)+16)
hI= *_i32(a,uint32(e3)+12)
if hI==0{a5=bm
a6=c2
a7=bL
a8=co
a9=hH
ba=d
bb=e2
goto h
}
mU= *_i32(a,uint32(hI)+16)
a5=bm
a6=c2
a7=bL
a8=co
a9=hH
ba=mU
bb=e2
h:mV= *_i32(a,uint32(e)+16)
hJ= *_i32(a,uint32(l1)+12)
if hJ!=0{goto cL
}
cM:aT=1
mY=int32(*_u8(a,uint32(b)+220))
if uint32(aT)<uint32(mY){q=aT
r=c
goto b
}
e4= *_i32(a,uint32(l1)+12)
bn=e4
cN:e5=int32(*_u8(a,uint32(bn)))
if 2<=uint32(e5-173){goto cO
}
m9= *_i32(a,uint32(bn)+12)
bn=m9
goto cN
bB:hG= *_i32(a,uint32(e)+4)
mP= *_i32(a,uint32(hG)+16)
*_i32(a,uint32(l1)+44)=mP
mQ=17576
*_u16(a,uint32(l1))=uint16(mQ)
mR=int32(*_u16(a,uint32(l1)+32))
mS=mR-1
*_u16(a,uint32(l1)+32)=uint16(mS)
mT= *_i32(a,uint32(hG)+24)
*_i32(a,uint32(l1)+28)=mT
C=b
D=c
goto c
cL:mW=Fn23462(m,l0,hJ)
a=m.M
mX=m.ExcPending
if mX==0{goto cM
}
a:return 0
cO:if e5==176{goto cP
}
hK=e5
cQ:hL=hK&255
switch hL-154{case 0,1,2:goto t
case 3,4,5,6,7,8,9,10,11,12,13:q=aT
r=c
goto b
case 14:goto cR
default:}
if hL!=118{q=aT
r=c
goto b
}
t:e8=e
cS:m3=int32(*_u8(a,uint32(e8)+26))
if m3&16==0{q=aT
r=c
goto b
}
hN= *_i32(a,uint32(e8)+12)
if hN!=0{e8=hN
goto cS
}
m4=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l1)+8)=base.B2i32(m4==52)
m5=156
*_u8(a,uint32(l1))=uint8(m5)
m6= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=m6|2048
*_i32(a,uint32(e)+16)=mV
e9= *_i32(a,uint32(e)+12)
if e9==0{goto i
}
*_i32(a,uint32(e9)+16)=a5
fa= *_i32(a,uint32(e9)+12)
if fa==0{goto i
}
*_i32(a,uint32(fa)+16)=a7
fb= *_i32(a,uint32(fa)+12)
if fb==0{goto i
}
*_i32(a,uint32(fb)+16)=a8
fc= *_i32(a,uint32(fb)+12)
if fc==0{goto i
}
*_i32(a,uint32(fc)+16)=a6
fd= *_i32(a,uint32(fc)+12)
if fd==0{goto i
}
*_i32(a,uint32(fd)+16)=bb
fe= *_i32(a,uint32(fd)+12)
if fe==0{goto i
}
*_i32(a,uint32(fe)+16)=a9
hO= *_i32(a,uint32(fe)+12)
if hO==0{goto i
}
*_i32(a,uint32(hO)+16)=ba
i:if e4!=0{goto cT
}
cU: *_i32(a,uint32(l1)+12)=0
q=aT
r=c
goto b
cR:m0=int32(*_u8(a,uint32(bn)+6))
if m0&32!=0{q=aT
r=c
goto b
}
e6= *_i32(a,uint32(bn)+44)
if e6==0{q=aT
r=c
goto b
}
e7=int32(*_i16(a,uint32(bn)+32))
if e7<0{goto t
}
hM= *_i32(a,uint32(e6)+4)
if hM==0{goto t
}
m1=int32(*_i16(a,uint32(e6)+34))
if m1<=e7{goto t
}
m2=int32(*_u8(a,uint32(hM+e7*12)+4))
if m2&15==0{q=aT
r=c
goto b
}
goto t
cP:mZ=int32(*_u8(a,uint32(bn)+2))
hK=mZ
goto cQ
cT:m7= *_i32(a,uint32(b))
Fn22853(m,m7,e4)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
goto cU
cJ:if hQ&524288!=0{goto cV
}
hR=int32(*_u8(a,uint32(bc)))
if hR!=114{hU=hR
goto cK
}
hS=bc+12
cW:hT= *_i32(a,uint32(hS))
if hT!=0{bc=hT
goto cI
}
goto s
cV:na= *_i32(a,uint32(bc)+20)
hS=na+8
goto cW
cx:nj=int32(*_u8(a,uint32(c3)+2))
hX=nj
goto cy
cz:if hY!=139{ff=1
goto cB
}
nk= *_i32(a,uint32(c3)+20)
hZ=nk
goto cA
P:nv= *_i32(a,uint32(fh)+20)
nw= *_i32(a,uint32(nv))
c7=nw
goto Q
aw:nu= *_i32(a,uint32(ib)+20)
fh=nu
goto P
cC:h0= *_i32(a,uint32(l1)+20)
c4= *_i32(a,uint32(h0)+8)
h1=int32(*_u8(a,uint32(c4)))
if h1==176{goto cX
}
h2=h1
cY:h3=h2&255
if h3!=177{goto cZ
}
h4=c4
c0:nq= *_i32(a,uint32(h4)+20)
nr= *_i32(a,uint32(nq))
fg=nr
c1:if fg!=ff{c7=fg
goto Q
}
c5= *_i32(a,uint32(h0)+24)
h5=int32(*_u8(a,uint32(c5)))
if h5==176{goto c2
}
h6=h5
c3:h7=h6&255
if h7==139{ib=c5
goto aw
}
if h7==177{fh=c5
goto P
}
c7=1
goto Q
cX:no=int32(*_u8(a,uint32(c4)+2))
h2=no
goto cY
cZ:if h3!=139{fg=1
goto c1
}
np= *_i32(a,uint32(c4)+20)
h4=np
goto c0
c2:ns=int32(*_u8(a,uint32(c5)+2))
h6=ns
goto c3
cD:nt=int32(*_u8(a,uint32(c6)+2))
h9=nt
goto cE
c4:if ic&1073741824!=0{C=b
D=c
goto c
}
*_i32(a,uint32(ny)+68)=id
C=b
D=c
goto c
cG:id= *_i32(a,uint32(c8)+36)
if 0<id{goto c4
}
goto cH
cs:ig=8565511
goto ct
c5:if ih&1073741824!=0{C=b
D=c
goto c
}
*_i32(a,uint32(nB)+68)=ii
C=b
D=c
goto c
cv:ii= *_i32(a,uint32(da)+36)
if 0<ii{goto c5
}
goto cw
cn:nE=int32(*_u16(a,uint32(b)+27))
nF=nE|16
*_u16(a,uint32(b)+27)=uint16(nF)
goto co
cp:if db&32!=0{fj=8564039
goto ax
}
if db&4!=0{fj=8535269
goto ax
}
if db&8!=0{goto c6
}
ik=8586633
c7:fj=ik
ax: *_i32(a,uint32(c)+100)=fj
*_i32(a,uint32(c)+96)=8595607
Fn22913(m,b,8615989,c+96)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
nH=122
*_u8(a,uint32(l1))=uint8(nH)
nI= *_i32(a,uint32(b))
dc=l1
c8:il= *_i32(a,uint32(dc)+4)
if il&3==0{goto c9
}
da:in= *_i32(a,uint32(dc)+12)
if in!=0{dc=in
goto c8
}
goto O
c6:ik=8565511
goto c7
db:if il&1073741824!=0{goto O
}
*_i32(a,uint32(nI)+68)=im
goto O
c9:im= *_i32(a,uint32(dc)+36)
if 0<im{goto db
}
goto da
cq:nN= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nN|64
io= *_i32(a,uint32(l1)+20)
nO= *_i32(a,uint32(io)+4)
*_i32(a,uint32(io)+4)=nO|536870912
goto cr
cc:iq= *_i32(a,uint32(l1)+44)
nR=int32(*_u8(a,uint32(iq)+16))
if nR!=167{goto dc
}
ir=0
dd:g=ir
goto cd
dc:ir=iq
goto dd
ce:nU= *_i32(a,uint32(aU))
fk=nU
goto cf
e:if aU==0{goto u
}
iZ= *_i32(a,uint32(aU))
if iZ<=0{goto u
}
ds=iZ
fz=aU+8
de:i0= *_i32(a,uint32(fz))
if i0!=0{goto df
}
if ds<2{goto u
}
dg:ds=ds-1
fz=fz+16
goto de
ay:oV= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=oV&(base.B2i32(g==0)^ -16385)
l=b
aV=1
j=c
H=iX
aW=iY
goto e
A: *_i32(a,uint32(c)+48)=l1
Fn22913(m,b,dq,c+48)
a=m.M
oT=m.ExcPending
if oT!=0{goto a
}
oU= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=oU+1
if dr!=0{iX=cu
iY=cv
goto ay
}
l=b
aV=0
j=c
H=cu
aW=cv
goto e
az:oN=int32(*_u8(a,uint32(l1)+7))
if oN&1!=0{goto dh
}
fy=0
oQ= *_i32(a,uint32(l1)+12)
if oQ==fy{l=b
aV=fy
j=c
H=do
aW=dp
goto e
}
*_i32(a,uint32(c)+16)=l1
Fn22913(m,b,9557101,c+16)
a=m.M
oR=m.ExcPending
if oR!=0{goto a
}
oS= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=oS+1
l=b
aV=fy
j=c
H=do
aW=dp
goto e
aA:if iW==0{goto di
}
if fx!=0{iX=dm
iY=dn
goto ay
}
do=dm
dp=dn
goto az
R:oL= *_i32(a,uint32(b))
oM=int32(*_u8(a,uint32(oL)+181))
if oM!=0{iW=fw
fx=dj
dm=dk
dn=dl
goto aA
}
dq=9198354
dr=dj
cu=dk
cv=dl
goto A
S:if dg!=0{goto dj
}
fv=0
if ft==fv{fw=ct
dj=fv
dk=O
dl=bd
goto R
}
if ct!=0{do=O
dp=bd
goto az
}
dq=9557037
dr=fv
cu=O
cv=bd
goto A
dk:fw=1
dj=0
dk=iP
dl=iO
goto R
aB:fu=1
oG=int32(*_u8(a,uint32(l1)+7))
if oG&fu!=0{l=b
aV=fu
j=c
H=dh
aW=di
goto e
}
oH= *_i32(a,uint32(l1)+12)
if oH!=0{l=b
aV=fu
j=c
H=dh
aW=di
goto e
}
l=b
aV=iQ
j=c
H=dh
aW=di
goto e
dl:iO=b+220
iP=0
oF=int32(*_u8(a,uint32(b)+220))
if uint32(oF)<2{goto dk
}
iQ=base.B2i32(iv!=0)
dh=iP
di=iO
goto aB
aC:bd=b+220
oD=int32(*_u8(a,uint32(b)+220))
if 2<=uint32(oD){iQ=dg
dh=O
di=bd
goto aB
}
if O==0{goto S
}
if g==0{goto S
}
oE= *_i32(a,uint32(O)+24)
if oE!=0{goto S
}
dq=8720528
dr=dg
cu=O
cv=bd
goto A
cg:nW= *_i32(a,uint32(b))
fl=Fn23093(m,nW,is,-2,it,0)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
iu=0
ct=base.B2i32(fl==iu)
ft=base.B2i32(fl!=iu)
dg=d
O=fl
goto aC
ch:iw= *_i32(a,uint32(aU)+24)
n0=m.G0
cp=n0-16
m.G0=cp
*_i64(a,uint32(cp)+8)= -4616189618054758400
ix= -1
n1=int32(*_u8(a,uint32(iw)))
if n1!=154{dd=ix
goto aD
}
n2= *_i32(a,uint32(iw)+8)
n3=Fn23116(m,n2,cp+8)
a=m.M
mH= *_f64(a,uint32(cp)+8)
if base.F64_gt(mH,float64(1))!=0{dd=ix
goto aD
}
dd=base.I32_trunc_sat_f64_s(base.F64_mul(mH,float64(1.34217728e+08)))
aD:m.G0=cp+16
*_i32(a,uint32(l1)+28)=dd
if 0<=dd{goto N
}
*_i32(a,uint32(c)+80)=l1
Fn22913(m,b,9433238,c+80)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
n5= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=n5+1
goto N
ci:iy=8388608
goto cj
z:iD= *_i32(a,uint32(aH)+4)
if iD&1048576==0{goto dm
}
dn:oi=m.G0
oj=m.G4
if oi-oj<65536{goto do
}
ok=m.G0
m.G0=ok-32
if aU==0{goto T
}
iE= *_i32(a,uint32(aU))
if iE<=0{goto T
}
fo=0
dp:iF=aU+8+fo<<4
dq:cq= *_i32(a,uint32(iF))
ol= *_i32(a,uint32(cq)+4)
*_i32(a,uint32(cq)+4)=ol| -2147483648
iG=int32(*_u8(a,uint32(cq)))
if iG!=173{goto dr
}
iF=cq+12
goto dq
cl:if fn!=0{goto au
}
goto z
ck:iB=23
iC=9021922
goto cm
aE:if cr&10240!=0{goto ds
}
dt:iI= *_i32(a,uint32(e)+24)
if cr&2048==0{goto du
}
ov=iI&46
*_u8(a,uint32(l1)+2)=uint8(ov)
df=cr
aF:if df&262144==0{goto aG
}
ow=int32(*_u8(a,uint32(b)+18))
if ow!=0{goto aG
}
ox= *_i32(a,uint32(b))
oy=int32(*_u8(a,uint32(ox)+24))
if oy&32==0{goto dl
}
aG:iN=0
if df&2621440==iN{goto dv
}
fr=1
oz=int32(*_u8(a,uint32(b)+220))
if uint32(fr)<uint32(oz){fs=fr
goto aH
}
oA=int32(*_u8(a,uint32(e)+26))
if oA&4!=0{goto dw
}
dx:Fn23648(m,b,l1,aH)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
fs=fr
aH:ct=fs
ft=1
dg=base.B2i32(iv!=iN)
O=aH
goto aC
dm:oh= *_i32(a,uint32(l1)+4)
if 0<=oh{cr=iD
goto aE
}
goto dn
dy:op= *_i32(a,uint32(aH)+4)
cr=op
goto aE
do:base.Wasm_trap_unreachable()
for{}
dz:oo=m.G0
m.G0=oo+32
goto dy
T:goto dz
dr:if iG==139{goto dA
}
dB:iH=fo+1
if iH!=iE{fo=iH
goto dp
}
goto T
dA:om= *_i32(a,uint32(cq)+20)
on= *_i32(a,uint32(om)+20)
Fn23680(m,on)
a=m.M
goto dB
ds:oq= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=oq|1048576
goto dt
du:if iI&42==0{df=cr
goto aF
}
or=m.G0
cs=or-16
m.G0=cs
fp= *_i32(a,uint32(e)+24)
if fp&32!=0{fq=8564039
goto aI
}
if fp&4!=0{fq=8535269
goto aI
}
if fp&8!=0{goto dC
}
iJ=8586633
dD:fq=iJ
aI: *_i32(a,uint32(cs)+4)=fq
*_i32(a,uint32(cs))=8562699
Fn22913(m,b,8615989,cs)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
if l1==0{goto U
}
ot= *_i32(a,uint32(b))
de=l1
dE:iK= *_i32(a,uint32(de)+4)
if iK&3==0{goto dF
}
dG:iM= *_i32(a,uint32(de)+12)
if iM!=0{de=iM
goto dE
}
U:m.G0=cs+16
ou= *_i32(a,uint32(aH)+4)
df=ou
goto aF
dC:iJ=8565511
goto dD
dH:if iK&1073741824!=0{goto U
}
*_i32(a,uint32(ot)+68)=iL
goto U
dF:iL= *_i32(a,uint32(de)+36)
if 0<iL{goto dH
}
goto dG
dv:fs=1
goto aH
dw:oB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=oB|1073741824
goto dx
aJ:iV=1
if ft!=0{iW=ct
fx=iV
dm=O
dn=bd
goto aA
}
fw=ct
dj=iV
dk=O
dl=bd
goto R
dj:oI= *_i32(a,uint32(O)+4)
iR=oI&65536
iS= *_i32(a,uint32(e)+24)
if iS&1==0{goto aK
}
if iR!=0{goto dI
}
iT=1
dJ:if iT==0{goto aK
}
if g==0{goto aJ
}
if iS&16384!=0{goto aJ
}
aK: *_i32(a,uint32(c)+4)=l1
if g|iR!=0{goto dK
}
iU=8894913
dL: *_i32(a,uint32(c))=iU
Fn22913(m,b,9557009,c)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
oK= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=oK+1
l=b
aV=0
j=c
H=O
aW=bd
goto e
dI:iT=g
goto dJ
dK:iU=8435963
goto dL
di:dq=9557037
dr=fx
cu=dm
cv=dn
goto A
dh: *_i32(a,uint32(c)+32)=l1
Fn22913(m,b,9557151,c+32)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
oP= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=oP+1
l=b
aV=0
j=c
H=do
aW=dp
goto e
u:i1=1
if aV==0{q=i1
r=j
goto b
}
i2= *_i32(a,uint32(l1)+12)
if i2!=0{goto dM
}
dN:if g==0{goto aL
}
o1= *_i32(a,uint32(l)+40)
if o1!=0{goto aL
}
fA= *_i32(a,uint32(e)+32)
o2=int32(*_u8(a,uint32(aW)))
if uint32(o2)<=1{goto dO
}
dP:pJ= *_i32(a,uint32(g)+8)
pK=Fn23522(m,l0,pJ)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
pM= *_i32(a,uint32(g)+12)
pN=Fn23522(m,l0,pM)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
jj= *_i32(a,uint32(g)+40)
if jj!=0{goto dQ
}
dR:Fn23674(m,fA,g)
a=m.M
pR=m.ExcPending
if pR!=0{goto a
}
pS= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=pS|32768
B:qx= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=qx|nT&16385
q=i1
r=j
goto b
df:oW=Fn23462(m,l0,i0)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
if oW!=0{goto u
}
if 1<ds{goto dg
}
goto u
dM:oY= *_i32(a,uint32(i2)+20)
oZ=Fn23522(m,l0,oY)
a=m.M
o0=m.ExcPending
if o0!=0{goto a
}
goto dN
aL:jk=0
*_u8(a,uint32(l1)+2)=uint8(jk)
pT=169
*_u8(a,uint32(l1))=uint8(pT)
pU=int32(*_u8(a,uint32(l1)+7))
if pU&1==jk{goto aM
}
pV= *_i32(a,uint32(l1)+44)
jl= *_i32(a,uint32(pV)+40)
if jl==0{goto aM
}
pW=Fn23462(m,l0,jl)
a=m.M
pX=m.ExcPending
if pX!=0{goto a
}
aM:if e==0{goto B
}
jm=j+256
bo=e
dS:pY= *_i32(a,uint32(bo)+4)
c1=0
*_i64(a,uint32(jm))=c1
*_i64(a,uint32(jm)+8)=c1
*_i64(a,uint32(j)+272)=c1
*_i64(a,uint32(j)+280)=c1
*_i64(a,uint32(j)+288)=c1
*_i32(a,uint32(j)+276)=15664
*_i32(a,uint32(j)+280)=15665
*_i32(a,uint32(j)+284)=15666
*_i32(a,uint32(j)+252)=pY
*_i32(a,uint32(j)+296)=j+248
pZ= *_i32(a,uint32(l))
*_i32(a,uint32(j)+248)=pZ
fG= *_i32(a,uint32(l1)+20)
if fG==0{goto v
}
jn= *_i32(a,uint32(fG))
if jn<=0{goto v
}
fH=fG+8
dv=jn
dT:jo= *_i32(a,uint32(fH))
if jo!=0{goto dU
}
if dv<2{goto v
}
dV:fH=fH+16
dv=dv-1
goto dT
dO:if fA!=0{goto dW
}
dt=0
dX:o4=m.G0
du=o4-16
m.G0=du
fB= *_i32(a,uint32(g))
if fB==0{goto aN
}
o5=int32(*_u8(a,uint32(g)+16))
if o5!=0{goto aN
}
if dt!=0{goto dY
}
dZ: *_i32(a,uint32(du))=fB
Fn22913(m,l,8621160,du)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
d0:m.G0=du+16
pH= *_i32(a,uint32(l))
pI=int32(*_u8(a,uint32(pH)+87))
if pI!=0{C=l
D=j
goto c
}
goto dP
dW:o3= *_i32(a,uint32(fA)+64)
dt=o3
goto dX
aO:if jd&255!=90{goto V
}
ps= *_i32(a,uint32(g)+24)
if ps==0{goto d1
}
d2:je= *_i32(a,uint32(g)+12)
if je!=0{goto d3
}
d4:Fn22913(m,l,8738595,0)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
w: *_i32(a,uint32(g)+44)=H
goto d0
aN:Fn23474(m,l,g,dt)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
pr=int32(*_u8(a,uint32(g)+16))
jd=pr
goto aO
dY:aI=dt
d5:o6= *_i32(a,uint32(aI))
fC=fB
fD=o6
d6:fE=int32(*_u8(a,uint32(fD)))
i3=int32(*_u8(a,uint32(fC)))
if fE==i3{goto d7
}
pn=int32(*_u8(a,uint32(fE)+uint32(_consts[25])))
po=int32(*_u8(a,uint32(i3)+uint32(_consts[25])))
if pn!=po{goto d8
}
d9:jb=1
fC=fC+jb
fD=fD+jb
goto d6
d8:jc= *_i32(a,uint32(aI)+36)
if jc!=0{aI=jc
goto d5
}
goto dZ
d7:if fE!=0{goto d9
}
o7= *_i32(a,uint32(l))
o8= *_i32(a,uint32(aI)+8)
o9=Fn23514(m,o7,o8,0)
a=m.M
pa=m.ExcPending
if pa!=0{goto a
}
*_i32(a,uint32(g)+8)=o9
pb= *_i32(a,uint32(l))
pc= *_i32(a,uint32(aI)+12)
pd=Fn23514(m,pb,pc,0)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
*_i32(a,uint32(g)+12)=pd
i4= *_i32(a,uint32(aI)+24)
if i4!=0{goto ea
}
i6=0
eb: *_i32(a,uint32(g)+24)=i6
i7= *_i32(a,uint32(aI)+28)
if i7!=0{goto ec
}
i9=0
ed: *_i32(a,uint32(g)+28)=i9
pl=int32(*_u16(a,uint32(aI)+17))
*_u16(a,uint32(g)+17)=uint16(pl)
ja=int32(*_u8(a,uint32(aI)+16))
*_u8(a,uint32(g)+16)=uint8(ja)
pm=int32(*_u8(a,uint32(aI)+20))
*_u8(a,uint32(g)+20)=uint8(pm)
jd=ja
goto aO
ea:pf= *_i32(a,uint32(l))
i5=0
pg=Fn23499(m,pf,i4,i5,i5)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
i6=pg
goto eb
ec:pi= *_i32(a,uint32(l))
i8=0
pj=Fn23499(m,pi,i7,i8,i8)
a=m.M
pk=m.ExcPending
if pk!=0{goto a
}
i9=pj
goto ed
V:pw=int32(*_u8(a,uint32(H)+6))
if pw&1==0{goto w
}
px= *_i32(a,uint32(g)+40)
if px==0{goto ee
}
Fn22913(m,l,8562351,0)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
goto w
d1:pt= *_i32(a,uint32(g)+28)
if pt==0{goto V
}
goto d2
d3:pu= *_i32(a,uint32(je))
if pu==1{goto V
}
goto d4
f:jf= *_i32(a,uint32(g)+24)
if jf!=0{goto ef
}
eg:jg= *_i32(a,uint32(g)+28)
if jg!=0{goto eh
}
ei: *_i64(a,uint32(g)+24)=0
pB=0
*_u8(a,uint32(g)+20)=uint8(pB)
pC= *_i32(a,uint32(aJ)+4)
*_u8(a,uint32(g)+16)=uint8(pC)
jh=int32(*_u8(a,uint32(aJ)+8))
*_u8(a,uint32(g)+17)=uint8(jh)
pD= *_i32(a,uint32(aJ)+12)
*_u8(a,uint32(g)+18)=uint8(pD)
if jh!=87{goto w
}
B=Fn22872(m,fF,52)
a=m.M
pE=m.ExcPending
if pE!=0{goto a
}
if B!=0{goto ej
}
ek: *_i32(a,uint32(g)+24)=B
goto w
el:if be==24582137{aJ=24582208
goto f
}
if be==24584624{aJ=24582224
goto f
}
if be==24582148{aJ=24582240
goto f
}
if be==24582161{aJ=24582256
goto f
}
if be==24582171{aJ=24582272
goto f
}
if be==24582177{aJ=24582288
goto f
}
if be!=24582182{goto w
}
aJ=24582304
goto f
ee:fF= *_i32(a,uint32(l))
be= *_i32(a,uint32(H)+32)
if be!=24582126{goto el
}
aJ=24582192
goto f
ef:Fn22853(m,fF,jf)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
goto eg
eh:Fn22853(m,fF,jg)
a=m.M
pA=m.ExcPending
if pA!=0{goto a
}
goto ei
ej:ck=0
*_i64(a,uint32(B)+32)=ck
*_i64(a,uint32(B))=ck
*_i64(a,uint32(B)+24)=ck
*_i64(a,uint32(B)+8)=ck
*_i32(a,uint32(B)+48)=0
*_i64(a,uint32(B)+40)=ck
*_i64(a,uint32(B)+16)=ck
pF=65535
*_u16(a,uint32(B)+34)=uint16(pF)
pG=156
*_u8(a,uint32(B))=uint8(pG)
ji=1
*_i32(a,uint32(B)+24)=ji
*_i32(a,uint32(B)+8)=ji
*_i32(a,uint32(B)+4)=276826112
goto ek
dQ:pP=Fn23462(m,l0,jj)
a=m.M
pQ=m.ExcPending
if pQ!=0{goto a
}
goto dR
em:if H==0{goto B
}
qs=int32(*_u8(a,uint32(l1)+2))
qt=int32(*_u8(a,uint32(bo)+28))
qu=qs+qt
*_u8(a,uint32(l1)+2)=uint8(qu)
qv= *_i32(a,uint32(bo)+24)
qw= *_i32(a,uint32(H)+4)
*_i32(a,uint32(bo)+24)=qv|(qw&134221824^134217744)
goto B
v:jp= *_i32(a,uint32(l1)+12)
if jp==0{goto p
}
fI= *_i32(a,uint32(jp)+20)
if fI==0{goto p
}
jq= *_i32(a,uint32(fI))
if jq<=0{goto p
}
fJ=fI+8
dw=jq
en:jr= *_i32(a,uint32(fJ))
if jr!=0{goto eo
}
if dw<2{goto p
}
ep:fJ=fJ+16
dw=dw-1
goto en
dU:p0=Fn23462(m,j+272,jo)
a=m.M
p1=m.ExcPending
if p1!=0{goto a
}
if p0!=0{goto v
}
if 1<dv{goto dV
}
goto v
p:p4=int32(*_u8(a,uint32(l1)+7))
if p4&1==0{goto aP
}
p5= *_i32(a,uint32(l1)+44)
js= *_i32(a,uint32(p5)+40)
if js==0{goto aP
}
p6=Fn23462(m,j+272,js)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
aP:ai= *_i32(a,uint32(j)+264)
if ai==0{goto C
}
aX= *_i32(a,uint32(l))
p8= *_i32(a,uint32(aX)+356)
if uint32(p8)<=uint32(ai){goto aQ
}
p9= *_i32(a,uint32(aX)+348)
if uint32(p9)<=uint32(ai){goto eq
}
qb= *_i32(a,uint32(aX)+352)
if uint32(ai)<uint32(qb){goto aQ
}
qc= *_i32(a,uint32(aX)+336)
*_i32(a,uint32(ai))=qc
*_i32(a,uint32(aX)+336)=ai
C:jt=int32(*_u16(a,uint32(j)+292))
if jt==0{goto aR
}
if jt&1!=0{goto aR
}
qp=int32(*_u8(a,uint32(bo)+28))
qq=int32(*_u8(a,uint32(l1)+2))
qr=qp+qq+1
*_u8(a,uint32(l1)+2)=uint8(qr)
ju= *_i32(a,uint32(bo)+12)
if ju!=0{bo=ju
goto dS
}
goto B
eo:p2=Fn23462(m,j+272,jr)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
if p2!=0{goto p
}
if 1<dw{goto ep
}
goto p
aQ:qd= *_i32(a,uint32(aX)+528)
if qd!=0{goto er
}
qf= *(*int32)(unsafe.Add(a,_consts[26]))
if qf!=0{goto es
}
et:qn= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[qn].(func(*base.Module,int32))(m,ai)
a=m.M
qo=m.ExcPending
if qo!=0{goto a
}
goto C
eq:qa= *_i32(a,uint32(aX)+344)
*_i32(a,uint32(ai))=qa
*_i32(a,uint32(aX)+344)=ai
goto C
er:Fn22852(m,aX,ai)
a=m.M
qe=m.ExcPending
if qe!=0{goto a
}
goto C
es:qg= *(*int32)(unsafe.Add(a,_consts[28]))
qh=m.T0[qg].(func(*base.Module,int32)int32)(m,ai)
a=m.M
qi=m.ExcPending
if qi!=0{goto a
}
qj=28166848
qk= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=qk-qh
ql=28166884
qm= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=qm-1
goto et
aR:goto em
bF:jv=2
goto bG
bS:jx=8565511
goto bT
eu:if jy&1073741824!=0{goto L
}
*_i32(a,uint32(qB)+68)=jz
goto L
bV:jz= *_i32(a,uint32(dy)+36)
if 0<jz{goto eu
}
goto bW
bX:bM=d
bf=dz
fL=jw
goto bY
b0: *_i32(a,uint32(dA))=l1
goto b1
b3: *_i32(a,uint32(dB))=l1+44
goto M
b4:bp=cw
bN=cx
bO=0
bP=bg
bQ=cy
bR=d
bS=bf
goto n
b5:bp=cw
bN=cx
bO=0
bP=bg
bQ=cy
bR=d
bS=bf
goto n
aS:dD=0
ev:fS=int32(*_u8(a,uint32(dD)+uint32(_consts[31])))
jJ=int32(*_u8(a,uint32(dD+bM)))
if fS==jJ{goto ew
}
qR=int32(*_u8(a,uint32(fS)+uint32(_consts[25])))
qS=int32(*_u8(a,uint32(jJ)+uint32(_consts[25])))
if qR!=qS{bp=cw
bN=cx
bO=bM
bP=bg
bQ=cy
bR=jI
bS=bf
goto n
}
ex:dD=dD+1
goto ev
aT:if jH!=fN{bp=cw
bN=cx
bO=bM
bP=bg
bQ=cy
bR=fR
bS=bf
goto n
}
jI=fR
goto aS
b6:jH=0
fR=d
goto aT
ey:jI=d
goto aS
ca:jG=dC+1
if jG!=fN{dC=jG
goto b7
}
goto ey
b9:if fQ!=0{goto cb
}
qM= *_i32(a,uint32(jD)+12)
jH=dC
fR=qM
goto aT
ew:if fS!=0{goto ex
}
jK= *_i32(a,uint32(bg)+16)
qP= *_i32(a,uint32(jK))
qQ= *_i32(a,uint32(jK)+12)
bp=cw
bN=cx
bO=qP
bP=bg
bQ=cy
bR=qQ
bS=bf
goto n
q:mu= *_i32(a,uint32(i))
uB= *_i32(a,uint32(mu)+364)
if uB==0{goto j
}
hB=int32(*_u8(a,uint32(f)))
if base.B2i32(hB!=168)&base.B2i32(hB!=78)!=0{goto j
}
if bK==0{goto j
}
mv= *_i32(a,uint32(bl)+4)
uC= *_i32(a,uint32(mu)+16)
mw= -1
hC=uC+12
ez:mx=mw+1
uD= *_i32(a,uint32(hC))
if uD!=bK{mw=mx
hC=hC+16
goto ez
}
if hB==78{mB=cW
goto aU
}
my= *_i32(a,uint32(mv))
if my<=0{goto j
}
uE= *_i32(a,uint32(a4))
mz=my
eU=mv+16
eA:uF= *_i32(a,uint32(eU+8))
if uE==uF{mB=eU
goto aU
}
mA=mz-1
if mA!=0{mz=mA
eU=eU+48
goto eA
}
j:hD=1
uM= *_i32(a,uint32(aF)+16)
*_i32(a,uint32(aF)+16)=uM+hD
if aF==bl{q=hD
r=h
goto b
}
mG=aF
eB:eW= *_i32(a,uint32(mG)+12)
uN= *_i32(a,uint32(eW)+16)
*_i32(a,uint32(eW)+16)=uN+1
if eW!=bl{mG=eW
goto eB
}
q=hD
r=h
goto b
r:us=int32(*_u8(a,uint32(f)+6))
if us&129==0{goto eC
}
eD:if aS==0{goto aV
}
eT=int32(*_i16(a,uint32(f)+32))
if 0<=eT{goto eE
}
uz=int32(*_u16(a,uint32(aS)+13))
uA=uz|32768
*_u16(a,uint32(aS)+13)=uint16(uA)
aV: *_u8(a,uint32(f))=uint8(cj)
if cg==0{q=2
r=h
goto b
}
bl=ch
bK=ci
goto q
eF:ho= *_i32(a,uint32(a4))
if ho==2{goto eG
}
*_i32(a,uint32(cX))=p
ud=int32(*_u8(a,uint32(i)+27))
if ud&8!=0{goto eH
}
*_u16(a,uint32(f)+32)=uint16(k)
if k<0{goto eI
}
hx=1
if 31<uint32(k){goto eJ
}
hy=hx<<(uint(k)%32)
eK:if ho==0{goto eL
}
ur= *_i32(a,uint32(i)+184)
*_i32(a,uint32(i)+184)=ur|hy
hz=hx
aW:cg=hz
aS=0
ch=o
ci=cY
cj=78
goto r
W:if N!=0{goto eM
}
eN:if eE!=0{goto eO
}
eF=8938345
eP:if b8!=0{goto eQ
}
if hk==0{goto eR
}
if eE==0{goto aX
}
tU=int32(*_u8(a,uint32(eg)+4))
if tU&128==0{goto aX
}
*_i32(a,uint32(h)+180)=n
*_i32(a,uint32(h)+176)=8746483
Fn22913(m,i,9333187,h+176)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
X:if f==0{goto Y
}
tX= *_i32(a,uint32(i))
eG=f
eS:lY= *_i32(a,uint32(eG)+4)
if lY&3==0{goto eT
}
eU:l2= *_i32(a,uint32(eG)+12)
if l2!=0{eG=l2
goto eS
}
Y:tY=int32(*_u16(a,uint32(i)+27))
tZ=tY|256
*_u16(a,uint32(i)+27)=uint16(tZ)
t0= *_i32(a,uint32(aF)+20)
*_i32(a,uint32(aF)+20)=t0+1
cg=0
aS=aP
ch=eD
ci=aG
cj=122
goto r
aY:lU=1
hj=lN
eD=0
hk=lU
eE=lU
goto W
aZ:tC=171
*_u8(a,uint32(f))=uint8(tC)
*_i32(a,uint32(f)+4)=lT|hg
q=1
r=h
goto b
eV:cg=lz
aS=aP
ch=o
ci=aG
cj=168
goto r
eW:lN= -1
if y!=0{goto eX
}
hg= *_i32(a,uint32(f)+4)
if hg&128==0{goto a0
}
tu=int32(*_u8(a,uint32(aQ)+181))
if tu!=0{goto a1
}
mI= *_i64(a,uint32(aQ)+32)
tv=int32(*_u8(a,uint32(aF)+26))
if tv&1!=0{goto eY
}
lP=30
eZ:if int32(uint32(base.I32_wrap_i64(mI))>>(uint(lP)%32))&1==0{goto a0
}
a1: *_i32(a,uint32(h)+224)=n
Fn22847(m,28,9583343,h+224)
a=m.M
tw=m.ExcPending
if tw!=0{goto a
}
*_i64(a,uint32(f)+44)=0
tx=118
*_u8(a,uint32(f))=uint8(tx)
q=1
r=h
goto b
Z:if cU!=0{bJ=cU
aG=cV
cb=b9
goto D
}
if b8!=0{bJ=cU
aG=cV
cb=b9
goto D
}
ca=0
ej= *_i32(a,uint32(cW))
if ej==ca{aR=ca
goto k
}
gQ=int32(*_u8(a,uint32(i)+25))
sw=int32(*_u8(a,uint32(i)+27))
if sw&8!=0{goto e0
}
if y==0{goto aa
}
if gQ&255==129{goto aa
}
el=0
e1:gT=int32(*_u8(a,uint32(el)+uint32(_consts[32])))
k4=int32(*_u8(a,uint32(el+y)))
if gT==k4{goto e2
}
sC=int32(*_u8(a,uint32(gT)+uint32(_consts[25])))
sD=int32(*_u8(a,uint32(k4)+uint32(_consts[25])))
if sC!=sD{goto aa
}
e3:el=el+1
goto e1
bI:f=dE
i=dF
h=dG
y=dH
aF=dI
N=dJ
n=dK
aP=dL
cU=0
b8=dM
o=cz
aQ=dN
a4=dO
cV=dP
b9=dQ
cW=dR
eg=dS
cX=dT
eh=dU
ei=dV
goto Z
a2:if b7==0{goto e4
}
ss= *_i32(a,uint32(b7)+16)
k2= *_i32(a,uint32(b7)+8)
*_i32(a,uint32(ef))=k2
*_i32(a,uint32(ee))=ss
st=int32(*_u8(a,uint32(b7)+12))
if st&72!=0{goto e5
}
e6:sv= *_i32(a,uint32(k2)+60)
f=cT
i=gB
h=gC
y=gD
aF=gE
N=gF
n=gG
aP=b7
cU=gH
b8=gI
o=gJ
aQ=gK
a4=ee
cV=sv
b9=gL
cW=gM
eg=gN
cX=ef
eh=gO
ei=gP
goto Z
bJ:cT=dE
gB=dF
gC=dG
gD=dH
gE=dI
gF=dJ
gG=dK
b7=dL
gH=0
gI=dM
gJ=cz
gK=dN
ee=dO
k1=dP
gL=dQ
gM=dR
gN=dS
ef=dT
gO=dU
gP=dV
goto a2
e7:cT=ak
gB=al
gC=am
gD=an
gE=ao
gF=ap
gG=aq
b7=ar
gH=as
gI=at
gJ=au
gK=av
ee=aw
k1=ax
gL=ay
gM=az
gN=aA
ef=aB
gO=aC
gP=aE
goto a2
d:k0=aO+1
sr= *_i32(a,uint32(aD))
if k0<sr{bh=ak
aY=al
z=aN+48
aZ=am
aj=an
bT=ao
cA=ap
P=aq
cB=ar
cC=as
a0=at
bU=au
bi=av
bV=aw
bW=ax
cD=ay
bX=az
bY=aA
bZ=aB
b0=aC
b1=aD
b2=k0
b3=aE
goto bK
}
goto e7
o:eb=0
if K==eb{ec=eb
goto a3
}
kt=int32(*_u8(a,uint32(K)))
if kt==0{ec=eb
goto a3
}
ku=kt
kv=eb
gk=K+1
e8:rP=int32(*_u8(a,uint32(ku&255)+uint32(_consts[25])))
kw=rP+kv
kx=int32(*_u8(a,uint32(gk)))
if kx!=0{ku=kx
kv=kw
gk=gk+1
goto e8
}
ec=kw
a3:rQ=int32(*_u16(a,uint32(aM)+34))
ky=ec&255
kz= *_i32(a,uint32(aM)+4)
kA=int32(*_u8(a,uint32(aM+ec&15)+64))
kB=kz+kA*12
rR=int32(*_u8(a,uint32(kB)+7))
if ky!=rR{goto a4
}
rS= *_i32(a,uint32(kB))
gl=rS
gm=K
e9:gn=int32(*_u8(a,uint32(gl)))
kC=int32(*_u8(a,uint32(gm)))
if gn==kC{goto fa
}
rT=int32(*_u8(a,uint32(gn)+uint32(_consts[25])))
rU=int32(*_u8(a,uint32(kC)+uint32(_consts[25])))
if rT!=rU{goto a4
}
fb:kD=1
gl=gl+kD
gm=gm+kD
goto e9
ab:if aj==0{ak=bh
al=aY
aN=z
am=aZ
an=aj
ao=bT
ap=cO
aq=P
ar=cP
as=cQ
at=a0
au=bU
av=bi
aw=bV
ax=bW
ay=cR
az=bX
aA=bY
aB=bZ
aC=b0
aD=b1
aO=b2
aE=b3
goto d
}
if ge!=0{ak=bh
al=aY
aN=z
am=aZ
an=aj
ao=bT
ap=cO
aq=P
ar=cP
as=cQ
at=a0
au=bU
av=bi
aw=bV
ax=bW
ay=cR
az=bX
aA=bY
aB=bZ
aC=b0
aD=b1
aO=b2
aE=b3
goto d
}
R=bh
E=aY
I=z
S=aZ
A=aj
T=bT
U=cO
V=P
W=cP
X=cQ
x=a0
Y=bU
Z=bi
aa=bV
F=bW
aK=fT
ab=cR
ac=bX
ad=bY
J=bZ
ae=b0
af=b1
ag=b2
ah=b3
goto bM
fc:cO=gb
cP=z
cQ=gc
cR=km
ge=gd
goto ab
bL:qX= *_i32(a,uint32(z)+44)
qY= *_i32(a,uint32(qX))
fU= *_i32(a,uint32(qY)+20)
jM= *_i32(a,uint32(fU))
if jM<=0{goto fd
}
jN=0
dX=jN
w=cA
bq=cB
Q=cC
dY=jM
cE=cD
cF=jN
fe:fV=0
*_i32(a,uint32(aZ)+272)=fV
jO=aZ+272
dZ=fU+8+dX<<4
qZ=int32(*_u16(a,uint32(dZ)+9))
d0=qZ&3
if d0!=2{goto ff
}
fg:jP= *_i32(a,uint32(dZ)+4)
b4=1
fh:d1=b4+jP
jQ=int32(*_u8(a,uint32(d1-1)))
if jQ==0{goto a5
}
if jQ==46{goto a5
}
b4=b4+1
goto fh
fd:cO=cA
cP=cB
cQ=cC
cR=cD
ge=0
goto ab
fi:cO=cI
cP=cJ
cQ=cK
cR=cM
ge=cN
goto ab
E:kn=dX+1
if kn<cL{dX=kn
w=cI
bq=cJ
Q=cK
dY=cL
cE=cM
cF=cN
goto fe
}
goto fi
g:if bj==0{cI=w
cJ=bq
cK=Q
cL=dY
cM=cE
cN=cF
goto E
}
rg= *_i32(a,uint32(aZ)+272)
if rg==0{goto fj
}
if 0<Q{cI=w
cJ=bq
cK=Q
cL=dY
cM=cE
cN=cF
goto E
}
gb=w
gc=Q
gd=cF
fk: *_u16(a,uint32(bh)+32)=uint16(dX)
kl=int32(*_u16(a,uint32(dZ)+9))
rB=kl|64
*_u16(a,uint32(dZ)+9)=uint16(rB)
km=cE+1
if kl&128!=0{goto fc
}
rC= *_i32(a,uint32(fU))
cI=gb
cJ=z
cK=gc
cL=rC
cM=km
cN=gd
goto E
x:bj=cG
goto g
ff:if jO==0{cG=fV
goto x
}
if d0!=3{cG=fV
goto x
}
goto fg
fl:if a0==0{goto a6
}
if b4==1{goto ac
}
d2=a0
jR=b4
fW=jP
fm:jS=int32(*_u8(a,uint32(fW)))
if jS!=0{goto fn
}
q1=int32(*_u8(a,uint32(d2)))
q2=int32(*_u8(a,uint32(q1)+uint32(_consts[25])))
jW=0
jX=q2
fo:if jW==jX{goto ac
}
bj=0
goto g
a5:goto fl
a6:b5=0
fp:jY=int32(*_u8(a,uint32(b5+d1)))
if jY==0{goto a7
}
if jY==46{goto a7
}
b5=b5+1
goto fp
ac:q3=int32(*_u8(a,uint32(a0+b4-1)))
if q3==0{goto a6
}
bj=0
goto g
fn:jT=int32(*_u8(a,uint32(jS)+uint32(_consts[25])))
q0=int32(*_u8(a,uint32(d2)))
jU=int32(*_u8(a,uint32(q0)+uint32(_consts[25])))
if jT!=jU{jW=jT
jX=jU
goto fo
}
d3=1
jV=jR-d3
if uint32(d3)<uint32(jV){d2=d2+d3
jR=jV
fW=fW+d3
goto fm
}
goto ac
fq:jZ=b5+1
if aj==0{goto a8
}
if b5==0{goto ad
}
d4=aj
j0=jZ
fX=d1
fr:j1=int32(*_u8(a,uint32(fX)))
if j1!=0{goto fs
}
q5=int32(*_u8(a,uint32(d4)))
q6=int32(*_u8(a,uint32(q5)+uint32(_consts[25])))
j5=0
j6=q6
ft:if j5==j6{goto ad
}
bj=0
goto g
a7:goto fq
a8:if P==0{goto F
}
switch d0-2{case 0:goto fu
case 1:goto fv
default:cG=1
goto x
}
ad:q7=int32(*_u8(a,uint32(b5+aj)))
if q7==0{goto a8
}
bj=0
goto g
fs:j2=int32(*_u8(a,uint32(j1)+uint32(_consts[25])))
q4=int32(*_u8(a,uint32(d4)))
j3=int32(*_u8(a,uint32(q4)+uint32(_consts[25])))
if j2!=j3{j5=j2
j6=j3
goto ft
}
d5=1
j4=j0-d5
if uint32(d5)<uint32(j4){d4=d4+d5
j0=j4
fX=fX+d5
goto fr
}
goto ad
F:kc=1
if d0!=3{cG=kc
goto x
}
*_i32(a,uint32(jO))=1
cG=kc
goto x
fv:d6=0
fw:f1=int32(*_u8(a,uint32(d6+P)))
j9=int32(*_u8(a,uint32(d6)+uint32(_consts[33])))
if f1==j9{goto fx
}
ra=int32(*_u8(a,uint32(f1)+uint32(_consts[25])))
rb=int32(*_u8(a,uint32(j9)+uint32(_consts[25])))
if ra==rb{goto a9
}
d7=0
fy:f2=int32(*_u8(a,uint32(d7+P)))
ka=int32(*_u8(a,uint32(d7)+uint32(_consts[34])))
if f2==ka{goto fz
}
rc=int32(*_u8(a,uint32(f2)+uint32(_consts[25])))
rd=int32(*_u8(a,uint32(ka)+uint32(_consts[25])))
if rc==rd{goto ba
}
d8=0
fA:f3=int32(*_u8(a,uint32(d8+P)))
kb=int32(*_u8(a,uint32(d8)+uint32(_consts[35])))
if f3==kb{goto fB
}
re=int32(*_u8(a,uint32(f3)+uint32(_consts[25])))
rf=int32(*_u8(a,uint32(kb)+uint32(_consts[25])))
if re==rf{goto bb
}
bj=0
goto g
fu:fY=jZ+d1
fZ=P
fC:f0=int32(*_u8(a,uint32(fY)))
j7=int32(*_u8(a,uint32(fZ)))
if f0==j7{goto fD
}
q8=int32(*_u8(a,uint32(f0)+uint32(_consts[25])))
q9=int32(*_u8(a,uint32(j7)+uint32(_consts[25])))
if q8!=q9{bj=0
goto g
}
fE:j8=1
fY=fY+j8
fZ=fZ+j8
goto fC
fD:if f0!=0{goto fE
}
bj=1
goto g
a9:d6=d6+1
goto fw
fx:if f1==0{goto F
}
goto a9
ba:d7=d7+1
goto fy
fz:if f2==0{goto F
}
goto ba
bb:d8=d8+1
goto fA
fB:if f3==0{goto F
}
goto bb
fj:if Q<=0{goto ae
}
rh=int32(*_u8(a,uint32(z)+14))
if rh&8==0{goto G
}
kd= *_i32(a,uint32(z)+40)
ke= *_i32(a,uint32(kd))
if ke<=0{goto G
}
f4=0
fF:ri= *_i32(a,uint32(kd+4+f4<<2))
f5=P
f6=ri
fG:f7=int32(*_u8(a,uint32(f6)))
kf=int32(*_u8(a,uint32(f5)))
if f7==kf{goto fH
}
rk=int32(*_u8(a,uint32(f7)+uint32(_consts[25])))
rl=int32(*_u8(a,uint32(kf)+uint32(_consts[25])))
if rk!=rl{goto fI
}
fJ:kh=1
f5=f5+kh
f6=f6+kh
goto fG
l:kk=1
gb=br
gc=bs+kk
gd=kk
goto fk
ae:br=w
bs=Q
goto l
fK:rn=int32(*_u16(a,uint32(bh)+32))
ro= *_i32(a,uint32(aY))
s=Fn22872(m,ro,52)
a=m.M
rp=m.ExcPending
if rp!=0{goto a
}
if s==0{goto ae
}
cl=0
*_i64(a,uint32(s)+32)=cl
*_i64(a,uint32(s))=cl
*_i64(a,uint32(s)+24)=cl
kj=0
*_i32(a,uint32(s)+48)=kj
*_i64(a,uint32(s)+40)=cl
*_i64(a,uint32(s)+16)=cl
*_i64(a,uint32(s)+8)=cl
rq=65535
*_u16(a,uint32(s)+34)=uint16(rq)
rr=168
*_u8(a,uint32(s))=uint8(rr)
*_i32(a,uint32(s)+24)=1
*_u16(a,uint32(s)+32)=uint16(rn)
*_i32(a,uint32(s)+4)=2097152
rs= *_i32(a,uint32(bq)+16)
rt= *_i32(a,uint32(bq)+8)
*_i32(a,uint32(s)+44)=rt
*_i32(a,uint32(s)+28)=rs
if w==kj{goto fL
}
f9= *_i32(a,uint32(w))
rx= *_i32(a,uint32(w)+4)
if rx<=f9{goto fM
}
*_i32(a,uint32(w))=f9+1
ga=w+f9<<4
*_i32(a,uint32(ga+20))=0
*_i64(a,uint32(ga+12))=0
*_i32(a,uint32(ga+8))=s
goto ae
G:f8=0
if w==f8{br=f8
bs=Q
goto l
}
Fn23061(m,bi,w)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
br=f8
bs=Q
goto l
fI:ki=f4+1
if ki!=ke{f4=ki
goto fF
}
goto G
fH:if f7!=0{goto fJ
}
if z==bq{goto G
}
kg=int32(*_u8(a,uint32(z)+12))
if kg&16==0{cI=w
cJ=bq
cK=Q
cL=dY
cM=cE
cN=cF
goto E
}
if kg&8!=0{goto fK
}
cH=0
if w==cH{br=cH
bs=cH
goto l
}
Fn23061(m,bi,w)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
br=cH
bs=cH
goto l
fL:ru= *_i32(a,uint32(aY))
rv=Fn23443(m,ru,s)
a=m.M
rw=m.ExcPending
if rw!=0{goto a
}
br=rv
bs=Q
goto l
fM:ry= *_i32(a,uint32(aY))
rz=Fn23509(m,ry,w,s)
a=m.M
rA=m.ExcPending
if rA!=0{goto a
}
br=rz
bs=Q
goto l
af:rN=int32(*_u8(a,uint32(E)+220))
if uint32(rN)<2{a1=R
aL=E
G=I
bt=S
bu=A
bv=T
t=U
K=V
a2=W
L=X
bw=x
bx=Y
a3=Z
by=aa
bz=F
aM=aK
bk=ab
bA=ac
bB=ad
bC=J
bD=ae
bE=af
bF=ag
bG=ah
goto o
}
if gf==0{a1=R
aL=E
G=I
bt=S
bu=A
bv=T
t=U
K=V
a2=W
L=X
bw=x
bx=Y
a3=Z
by=aa
bz=F
aM=aK
bk=ab
bA=ac
bB=ad
bC=J
bD=ae
bE=af
bF=ag
bG=ah
goto o
}
kr= *_i32(a,uint32(E)+280)
if kr==0{a1=R
aL=E
G=I
bt=S
bu=A
bv=T
t=U
K=V
a2=W
L=X
bw=x
bx=Y
a3=Z
by=aa
bz=F
aM=aK
bk=ab
bA=ac
bB=ad
bC=J
bD=ae
bE=af
bF=ag
bG=ah
goto o
}
ea=kr
fN:rO= *_i32(a,uint32(ea))
if J==rO{goto fO
}
ks= *_i32(a,uint32(ea)+12)
if ks!=0{ea=ks
goto fN
}
a1=R
aL=E
G=I
bt=S
bu=A
bv=T
t=U
K=V
a2=W
L=X
bw=x
bx=Y
a3=Z
by=aa
bz=F
aM=aK
bk=ab
bA=ac
bB=ad
bC=J
bD=ae
bE=af
bF=ag
bG=ah
goto o
bN:gg=A
gh=gf
fP:gi=int32(*_u8(a,uint32(gg)))
ko=int32(*_u8(a,uint32(gh)))
if gi==ko{goto fQ
}
rG=int32(*_u8(a,uint32(gi)+uint32(_consts[25])))
rH=int32(*_u8(a,uint32(ko)+uint32(_consts[25])))
if rG!=rH{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
fR:kp=1
gg=gg+kp
gh=gh+kp
goto fP
fQ:if gi!=0{goto fR
}
goto af
bQ:rL= *_i32(a,uint32(aK)+20)
if rL!=1{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
rM=Fn23684(m,A,aK,x)
a=m.M
if rM==0{ak=R
al=E
aN=I
am=S
an=A
ao=T
ap=U
aq=V
ar=W
as=X
at=x
au=Y
av=Z
aw=aa
ax=F
ay=ab
az=ac
aA=ad
aB=J
aC=ae
aD=af
aO=ag
aE=ah
goto d
}
goto af
bP:if gj!=0{goto bR
}
goto af
fO: *_i32(a,uint32(ea))=0
a1=R
aL=E
G=I
bt=S
bu=A
bv=T
t=U
K=V
a2=W
L=X
bw=x
bx=Y
a3=Z
by=aa
bz=F
aM=aK
bk=ab
bA=ac
bB=ad
bC=J
bD=ae
bE=af
bF=ag
bG=ah
goto o
bc:if gA==0{goto fS
}
kX=gz
kY=gA
kZ=bk
fT:ak=a1
al=aL
aN=G
am=bt
an=bu
ao=bv
ap=kU
aq=K
ar=kX
as=kY
at=bw
au=bx
av=a3
aw=by
ax=bz
ay=kZ
az=bA
aA=bB
aB=bC
aC=bD
aD=bE
aO=bF
aE=bG
goto d
fU:if b6<0{goto fV
}
if L<=0{goto ag
}
rZ=int32(*_u8(a,uint32(G)+14))
if rZ&8==0{goto ah
}
kL= *_i32(a,uint32(G)+40)
kM= *_i32(a,uint32(kL))
if kM<=0{goto ah
}
gs=0
fW:r0= *_i32(a,uint32(kL+4+gs<<2))
gt=K
gu=r0
fX:gv=int32(*_u8(a,uint32(gu)))
kN=int32(*_u8(a,uint32(gt)))
if gv==kN{goto fY
}
r2=int32(*_u8(a,uint32(gv)+uint32(_consts[25])))
r3=int32(*_u8(a,uint32(kN)+uint32(_consts[25])))
if r2!=r3{goto fZ
}
f0:kP=1
gt=gt+kP
gu=gu+kP
goto fX
ai:goto fU
a4:kE=1
kF=base.I32_extend16_s(rQ)
if kF<=kE{goto f1
}
kG=kF
f2:ed=0
f3:kH=kz+ed*12
rV=int32(*_u8(a,uint32(kH)+7))
if rV!=ky{goto bd
}
rW= *_i32(a,uint32(kH))
gp=rW
gq=K
f4:gr=int32(*_u8(a,uint32(gp)))
kI=int32(*_u8(a,uint32(gq)))
if gr==kI{goto f5
}
rX=int32(*_u8(a,uint32(gr)+uint32(_consts[25])))
rY=int32(*_u8(a,uint32(kI)+uint32(_consts[25])))
if rX!=rY{goto bd
}
f6:kJ=1
gp=gp+kJ
gq=gq+kJ
goto f4
fa:if gn!=0{goto fb
}
b6=kA
goto ai
f1:kG=kE
goto f2
f7:b6= -1
goto ai
bd:kK=ed+1
if kK!=kG{ed=kK
goto f3
}
goto f7
f5:if gr!=0{goto f6
}
b6=ed
goto ai
fV:kU=t
gz=a2
gA=L
goto bc
m:sj=int32(*_i16(a,uint32(aM)+32))
if b6==sj{goto f8
}
kS=b6
f9: *_u16(a,uint32(a1)+32)=uint16(kS)
sk=int32(*_u8(a,uint32(G)+14))
if sk&64!=0{goto ga
}
gb:kU=bH
gz=G
gA=bI+1
goto bc
ag:bH=t
bI=L
goto m
gc:r5=int32(*_u16(a,uint32(a1)+32))
r6= *_i32(a,uint32(aL))
u=Fn22872(m,r6,52)
a=m.M
r7=m.ExcPending
if r7!=0{goto a
}
if u==0{goto ag
}
cm=0
*_i64(a,uint32(u)+32)=cm
*_i64(a,uint32(u))=cm
*_i64(a,uint32(u)+24)=cm
kR=0
*_i32(a,uint32(u)+48)=kR
*_i64(a,uint32(u)+40)=cm
*_i64(a,uint32(u)+16)=cm
*_i64(a,uint32(u)+8)=cm
r8=65535
*_u16(a,uint32(u)+34)=uint16(r8)
r9=168
*_u8(a,uint32(u))=uint8(r9)
*_i32(a,uint32(u)+24)=1
*_u16(a,uint32(u)+32)=uint16(r5)
*_i32(a,uint32(u)+4)=2097152
sa= *_i32(a,uint32(a2)+16)
sb= *_i32(a,uint32(a2)+8)
*_i32(a,uint32(u)+44)=sb
*_i32(a,uint32(u)+28)=sa
if t==kR{goto gd
}
gx= *_i32(a,uint32(t))
sf= *_i32(a,uint32(t)+4)
if sf<=gx{goto ge
}
*_i32(a,uint32(t))=gx+1
gy=t+gx<<4
*_i32(a,uint32(gy+20))=0
*_i64(a,uint32(gy+12))=0
*_i32(a,uint32(gy+8))=u
goto ag
ah:gw=0
if t==gw{bH=gw
bI=L
goto m
}
Fn23061(m,a3,t)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
bH=gw
bI=L
goto m
fZ:kQ=gs+1
if kQ!=kM{gs=kQ
goto fW
}
goto ah
fY:if gv!=0{goto f0
}
kO=int32(*_u8(a,uint32(G)+12))
if kO&16==0{ak=a1
al=aL
aN=G
am=bt
an=bu
ao=bv
ap=t
aq=K
ar=a2
as=L
at=bw
au=bx
av=a3
aw=by
ax=bz
ay=bk
az=bA
aA=bB
aB=bC
aC=bD
aD=bE
aO=bF
aE=bG
goto d
}
if kO&8!=0{goto gc
}
cS=0
if t==cS{bH=cS
bI=cS
goto m
}
Fn23061(m,a3,t)
a=m.M
r1=m.ExcPending
if r1!=0{goto a
}
bH=cS
bI=cS
goto m
gd:sc= *_i32(a,uint32(aL))
sd=Fn23443(m,sc,u)
a=m.M
se=m.ExcPending
if se!=0{goto a
}
bH=sd
bI=L
goto m
ge:sg= *_i32(a,uint32(aL))
sh=Fn23509(m,sg,t,u)
a=m.M
si=m.ExcPending
if si!=0{goto a
}
bH=sh
bI=L
goto m
f8:kS= -1
goto f9
ga:sl= *_i32(a,uint32(G)+44)
sm= *_i32(a,uint32(sl))
sn= *_i32(a,uint32(sm)+20)
kT=sn+b6<<4+17
so=int32(*_u16(a,uint32(kT)))
sp=so|64
*_u16(a,uint32(kT))=uint16(sp)
goto gb
fS:sq= *_i32(a,uint32(aM)+28)
kV=sq&512
if kV!=0{goto gf
}
kW=G
gg:kX=kW
kY=0
kZ=int32(uint32(kV)>>9)^1+bk
goto fT
gf:kW=gz
goto gg
e4:f=cT
i=gB
h=gC
y=gD
aF=gE
N=gF
n=gG
aP=0
cU=gH
b8=gI
o=gJ
aQ=gK
a4=ee
cV=k1
b9=gL
cW=gM
eg=gN
cX=ef
eh=gO
ei=gP
goto Z
e5:su= *_i32(a,uint32(cT)+4)
*_i32(a,uint32(cT)+4)=su|2097152
goto e6
D:if bJ!=0{cc=bJ
goto H
}
if cb<=0{cc=bJ
goto H
}
if aP==0{cc=bJ
goto H
}
eu= *_i32(a,uint32(o)+24)
if eu&40!=0{cd=eu
goto I
}
ev=0
gh:g8=int32(*_u8(a,uint32(ev+n)))
lu=int32(*_u8(a,uint32(ev)+uint32(_consts[33])))
if g8==lu{goto gi
}
s5=int32(*_u8(a,uint32(g8)+uint32(_consts[25])))
s6=int32(*_u8(a,uint32(lu)+uint32(_consts[25])))
if s5==s6{goto be
}
ew=0
gj:g9=int32(*_u8(a,uint32(ew+n)))
lv=int32(*_u8(a,uint32(ew)+uint32(_consts[34])))
if g9==lv{goto gk
}
s7=int32(*_u8(a,uint32(g9)+uint32(_consts[25])))
s8=int32(*_u8(a,uint32(lv)+uint32(_consts[25])))
if s7==s8{goto bf
}
ex=0
gl:ha=int32(*_u8(a,uint32(ex+n)))
lw=int32(*_u8(a,uint32(ex)+uint32(_consts[35])))
if ha==lw{goto gm
}
s9=int32(*_u8(a,uint32(ha)+uint32(_consts[25])))
ta=int32(*_u8(a,uint32(lw)+uint32(_consts[25])))
if s9!=ta{cd=eu
goto I
}
gn:ex=ex+1
goto gl
k:if y==0{p=aR
goto y
}
sG= *_i32(a,uint32(o)+24)
if sG&512==0{p=aR
goto y
}
k6= *_i32(a,uint32(o)+8)
if k6==0{p=aR
goto y
}
en=0
gp:gW=int32(*_u8(a,uint32(en)+uint32(_consts[36])))
k7=int32(*_u8(a,uint32(en+y)))
if gW==k7{goto gq
}
sJ=int32(*_u8(a,uint32(gW)+uint32(_consts[25])))
sK=int32(*_u8(a,uint32(k7)+uint32(_consts[25])))
if sJ!=sK{p=aR
goto y
}
gr:en=en+1
goto gp
aj: *_i32(a,uint32(a4))=gV
aR=ej
goto k
e0:sx=int32(*_u8(a,uint32(o)+25))
if sx&4==0{aR=ca
goto k
}
if y==0{goto ak
}
sy= *_i32(a,uint32(ej))
ek=0
gs:gR=int32(*_u8(a,uint32(ek+y)))
k3=int32(*_u8(a,uint32(ek+sy)))
if gR==k3{goto gt
}
sz=int32(*_u8(a,uint32(gR)+uint32(_consts[25])))
sA=int32(*_u8(a,uint32(k3)+uint32(_consts[25])))
if sz!=sA{goto gu
}
gv:ek=ek+1
goto gs
ak:gV=base.B2i32(gQ&255!=129)
goto aj
gu:gS=0
sB=Fn23684(m,y,ej,gS)
a=m.M
if sB==gS{aR=gS
goto k
}
goto ak
gt:if gR!=0{goto gv
}
goto ak
aa:if y==0{aR=ca
goto k
}
if gQ&255==128{aR=ca
goto k
}
em=0
gw:gU=int32(*_u8(a,uint32(em)+uint32(_consts[37])))
k5=int32(*_u8(a,uint32(em+y)))
if gU==k5{goto gx
}
sE=int32(*_u8(a,uint32(gU)+uint32(_consts[25])))
sF=int32(*_u8(a,uint32(k5)+uint32(_consts[25])))
if sE==sF{goto bg
}
aR=ca
goto k
e2:if gT!=0{goto e3
}
gV=1
goto aj
bg:em=em+1
goto gw
gx:if gU!=0{goto bg
}
gV=0
goto aj
y:gX=0
if p==gX{bJ=gX
aG=cV
cb=b9
goto D
}
cY= *_i32(a,uint32(p)+60)
eo=0
if n==eo{ep=eo
goto bh
}
k8=int32(*_u8(a,uint32(n)))
if k8==0{ep=eo
goto bh
}
k9=k8
la=eo
gY=n+1
gy:sL=int32(*_u8(a,uint32(k9&255)+uint32(_consts[25])))
lb=sL+la
lc=int32(*_u8(a,uint32(gY)))
if lc!=0{k9=lc
la=lb
gY=gY+1
goto gy
}
ep=lb
bh:sM=int32(*_u16(a,uint32(p)+34))
ld=ep&255
le= *_i32(a,uint32(p)+4)
lf=int32(*_u8(a,uint32(p+ep&15)+64))
lg=le+lf*12
sN=int32(*_u8(a,uint32(lg)+7))
if ld!=sN{goto bi
}
sO= *_i32(a,uint32(lg))
gZ=sO
g0=n
gz:g1=int32(*_u8(a,uint32(gZ)))
lh=int32(*_u8(a,uint32(g0)))
if g1==lh{goto gA
}
sP=int32(*_u8(a,uint32(g1)+uint32(_consts[25])))
sQ=int32(*_u8(a,uint32(lh)+uint32(_consts[25])))
if sP!=sQ{goto bi
}
gB:li=1
gZ=gZ+li
g0=g0+li
goto gz
gq:if gW!=0{goto gr
}
*_i32(a,uint32(a4))=2
sH= *_i32(a,uint32(k6)+32)
sI= *_i32(a,uint32(sH)+16)
p=sI
goto y
al:s4=int32(*_i16(a,uint32(p)+34))
if k<s4{goto eF
}
bJ=gX
aG=cY
cb=b9+1
goto D
gC:if cZ<0{goto gD
}
s3=int32(*_i16(a,uint32(p)+32))
if cZ==s3{goto gE
}
lt=cZ
gF:k=lt
goto al
am:goto gC
bi:lj=1
lk=base.I32_extend16_s(sM)
if lk<=lj{goto gG
}
ll=lk
gH:eq=0
gI:lm=le+eq*12
sR=int32(*_u8(a,uint32(lm)+7))
if sR!=ld{goto bj
}
sS= *_i32(a,uint32(lm))
g2=sS
g3=n
gJ:g4=int32(*_u8(a,uint32(g2)))
ln=int32(*_u8(a,uint32(g3)))
if g4==ln{goto gK
}
sT=int32(*_u8(a,uint32(g4)+uint32(_consts[25])))
sU=int32(*_u8(a,uint32(ln)+uint32(_consts[25])))
if sT!=sU{goto bj
}
gL:lo=1
g2=g2+lo
g3=g3+lo
goto gJ
gA:if g1!=0{goto gB
}
cZ=lf
goto am
gG:ll=lj
goto gH
gM:cZ= -1
goto am
bj:lp=eq+1
if lp!=ll{eq=lp
goto gI
}
goto gM
gK:if g4!=0{goto gL
}
cZ=eq
goto am
gD:er=0
gN:g5=int32(*_u8(a,uint32(er+n)))
lq=int32(*_u8(a,uint32(er)+uint32(_consts[33])))
if g5==lq{goto gO
}
sV=int32(*_u8(a,uint32(g5)+uint32(_consts[25])))
sW=int32(*_u8(a,uint32(lq)+uint32(_consts[25])))
if sV==sW{goto bk
}
es=0
gP:g6=int32(*_u8(a,uint32(es+n)))
lr=int32(*_u8(a,uint32(es)+uint32(_consts[34])))
if g6==lr{goto gQ
}
sX=int32(*_u8(a,uint32(g6)+uint32(_consts[25])))
sY=int32(*_u8(a,uint32(lr)+uint32(_consts[25])))
if sX==sY{goto bl
}
et=0
gR:g7=int32(*_u8(a,uint32(et+n)))
ls=int32(*_u8(a,uint32(et)+uint32(_consts[35])))
if g7==ls{goto gS
}
sZ=int32(*_u8(a,uint32(g7)+uint32(_consts[25])))
s0=int32(*_u8(a,uint32(ls)+uint32(_consts[25])))
if sZ!=s0{goto bm
}
gT:et=et+1
goto gR
bk:er=er+1
goto gN
bm:s2=int32(*_i16(a,uint32(p)+34))
k=s2
goto al
an:s1=int32(*_u8(a,uint32(p)+29))
if s1&2==0{k= -1
goto al
}
goto bm
gO:if g5==0{goto an
}
goto bk
bl:es=es+1
goto gP
gQ:if g6==0{goto an
}
goto bl
gS:if g7!=0{goto gT
}
goto an
gE:lt= -1
goto gF
I:if y!=0{goto J
}
if cd&128==0{goto J
}
hb= *_i32(a,uint32(o)+8)
lA= *_i32(a,uint32(hb))
if lA<=0{goto J
}
ey=0
gU:hc=hb+8+ey<<4
th=int32(*_u8(a,uint32(hc)+9))
if th&3!=0{goto K
}
ez= *_i32(a,uint32(hc)+4)
if ez==0{goto gV
}
if n==0{goto K
}
hd=ez
he=n
gW:hf=int32(*_u8(a,uint32(hd)))
lB=int32(*_u8(a,uint32(he)))
if hf==lB{goto gX
}
ti=int32(*_u8(a,uint32(hf)+uint32(_consts[25])))
tj=int32(*_u8(a,uint32(lB)+uint32(_consts[25])))
if ti!=tj{goto K
}
gY:lC=1
hd=hd+lC
he=he+lC
goto gW
H:if cc!=0{goto gZ
}
tg= *_i32(a,uint32(o)+24)
cd=tg
goto I
be:ev=ev+1
goto gh
ao:tb= *_i32(a,uint32(aP)+8)
tc=int32(*_u8(a,uint32(tb)+29))
td=int32(*_u16(a,uint32(aP)+13))
lx=td&16384
if lx!=0{goto g0
}
ly=tc&2
g1:if ly!=0{cd=eu
goto I
}
if lx==0{goto g2
}
g3:tf=68
*_u8(a,uint32(f)+1)=uint8(tf)
cc=cb
goto H
gi:if g8==0{goto ao
}
goto be
bf:ew=ew+1
goto gj
gk:if g9==0{goto ao
}
goto bf
gm:if ha!=0{goto gn
}
goto ao
g0:ly=0
goto g1
g2:te=65535
*_u16(a,uint32(f)+32)=uint16(te)
goto g3
gZ:lz=1
if cc==lz{goto eV
}
hj=cc-1
eD=o
hk=eh
eE=0
goto W
J:lM= *_i32(a,uint32(o)+12)
if lM!=0{dE=f
dF=i
dG=h
dH=y
dI=aF
dJ=N
dK=n
dL=aP
dM=b8
cz=lM
dN=aQ
dO=a4
dP=aG
dQ=cb
dR=cW
dS=eg
dT=cX
dU=eh
dV=ei+1
goto bH
}
goto eW
K:lL=ey+1
if lL!=lA{ey=lL
goto gU
}
goto J
bn:c0= *_i32(a,uint32(hc))
lD= *_i32(a,uint32(c0)+4)
if cd&1!=0{goto bo
}
if lD&16==0{goto bo
}
*_i32(a,uint32(h)+144)=ez
Fn22913(m,i,8617288,h+144)
a=m.M
tk=m.ExcPending
if tk!=0{goto a
}
q=2
r=h
goto b
gV:if n==0{goto bn
}
goto K
gX:if hf!=0{goto gY
}
goto bn
bo:if lD&32768==0{goto bp
}
if cd&16384!=0{goto g4
}
lE=0
g5:if lE!=0{goto bp
}
*_i32(a,uint32(h)+128)=ez
Fn22913(m,i,8615215,h+128)
a=m.M
tl=m.ExcPending
if tl!=0{goto a
}
q=2
r=h
goto b
bp:lF=int32(*_u8(a,uint32(c0)))
if lF==176{goto g6
}
lG=lF
g7:lH=lG&255
if lH!=177{goto g8
}
lI=c0
g9:to= *_i32(a,uint32(lI)+20)
tp= *_i32(a,uint32(to))
if tp==1{goto bq
}
Fn22913(m,i,9045603,0)
a=m.M
tq=m.ExcPending
if tq!=0{goto a
}
q=2
r=h
goto b
g4:lE=base.B2i32(aF==o)
goto g5
bq:Fn23685(m,i,hb,ey,f,ei)
a=m.M
tr=m.ExcPending
if tr!=0{goto a
}
ts=int32(*_u8(a,uint32(i)+220))
if uint32(ts)<2{bl=o
bK=aG
goto q
}
lJ= *_i32(a,uint32(i)+280)
if lJ==0{bl=o
bK=aG
goto q
}
eA=lJ
ha:tt= *_i32(a,uint32(eA))
if f==tt{goto hb
}
lK= *_i32(a,uint32(eA)+12)
if lK!=0{eA=lK
goto ha
}
bl=o
bK=aG
goto q
g6:tm=int32(*_u8(a,uint32(c0)+2))
lG=tm
goto g7
g8:if lH!=139{goto bq
}
tn= *_i32(a,uint32(c0)+20)
lI=tn
goto g9
hb: *_i32(a,uint32(eA))=0
bl=o
bK=aG
goto q
eX:lO=0
hj=lN
eD=lO
hk=lO
eE=1
goto W
a0:if hg&67110912!=0{goto aY
}
lQ= *_i32(a,uint32(f)+8)
eB=0
hc:hh=int32(*_u8(a,uint32(eB+lQ)))
lR=int32(*_u8(a,uint32(eB)+uint32(_consts[38])))
if hh==lR{goto hd
}
ty=int32(*_u8(a,uint32(hh)+uint32(_consts[25])))
tz=int32(*_u8(a,uint32(lR)+uint32(_consts[25])))
if ty==tz{goto br
}
eC=0
he:hi=int32(*_u8(a,uint32(eC+lQ)))
lS=int32(*_u8(a,uint32(eC)+uint32(_consts[39])))
if hi==lS{goto hf
}
tA=int32(*_u8(a,uint32(hi)+uint32(_consts[25])))
tB=int32(*_u8(a,uint32(lS)+uint32(_consts[25])))
if tA!=tB{goto aY
}
hg:eC=eC+1
goto he
eY:if mI&1342177281==1073741825{goto a1
}
lP=29
goto eZ
br:eB=eB+1
goto hc
hd:if hh!=0{goto br
}
lT=268435456
goto aZ
hf:if hi!=0{goto hg
}
lT=536870912
goto aZ
ap: *_i32(a,uint32(f)+20)=hn
*_i32(a,uint32(f)+8)=8986883
t1=22700
*_u16(a,uint32(f))=uint16(t1)
bl=eD
bK=aG
goto q
hh: *_i32(a,uint32(N))=hl+1
hm=N+hl<<4
*_i32(a,uint32(hm+20))=0
*_i64(a,uint32(hm+12))=0
*_i32(a,uint32(hm+8))=v
hn=N
goto ap
eM:tD= *_i32(a,uint32(N))
if hj==tD{goto hi
}
Fn23061(m,aQ,N)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
goto eN
hi:lV= *_i32(a,uint32(f)+4)
if lV&8388608!=0{goto hj
}
lW= *_i32(a,uint32(f)+12)
if lW!=0{goto hk
}
hl: *_i32(a,uint32(f)+12)=0
lX= *_i32(a,uint32(f)+16)
if lX!=0{goto hm
}
hn: *_i32(a,uint32(f)+16)=0
ho:tG=int32(*_u16(a,uint32(f)+32))
tH= *_i32(a,uint32(i))
v=Fn22872(m,tH,52)
a=m.M
tI=m.ExcPending
if tI!=0{goto a
}
if v==0{hn=N
goto ap
}
cn=0
*_i64(a,uint32(v)+24)=cn
*_i64(a,uint32(v))=cn
*_i32(a,uint32(v)+48)=0
*_i64(a,uint32(v)+40)=cn
*_i64(a,uint32(v)+32)=cn
*_i64(a,uint32(v)+16)=cn
*_i64(a,uint32(v)+8)=cn
*_i32(a,uint32(v)+24)=1
*_i32(a,uint32(v)+4)=2097152
tJ= *_i32(a,uint32(aP)+16)
*_i32(a,uint32(v)+28)=tJ
tK= *_i32(a,uint32(aP)+8)
*_i32(a,uint32(v)+44)=tK
tL=65535
*_u16(a,uint32(v)+34)=uint16(tL)
tM=168
*_u8(a,uint32(v))=uint8(tM)
*_u16(a,uint32(v)+32)=uint16(tG)
hl= *_i32(a,uint32(N))
tN= *_i32(a,uint32(N)+4)
if hl<tN{goto hh
}
tO= *_i32(a,uint32(i))
tP=Fn23509(m,tO,N,v)
a=m.M
tQ=m.ExcPending
if tQ!=0{goto a
}
hn=tP
goto ap
hj: *_i32(a,uint32(f)+4)=lV& -8388609
goto ho
hk:Fn22853(m,aQ,lW)
a=m.M
tE=m.ExcPending
if tE!=0{goto a
}
goto hl
hm:Fn22853(m,aQ,lX)
a=m.M
tF=m.ExcPending
if tF!=0{goto a
}
goto hn
eO:eF=8746483
goto eP
eQ: *_i32(a,uint32(h)+220)=n
*_i32(a,uint32(h)+216)=y
*_i32(a,uint32(h)+212)=b8
*_i32(a,uint32(h)+208)=eF
Fn22913(m,i,8609789,h+208)
a=m.M
tS=m.ExcPending
if tS!=0{goto a
}
goto X
eR: *_i32(a,uint32(h)+200)=n
*_i32(a,uint32(h)+196)=y
*_i32(a,uint32(h)+192)=eF
Fn22913(m,i,8610032,h+192)
a=m.M
tT=m.ExcPending
if tT!=0{goto a
}
goto X
aX: *_i32(a,uint32(h)+164)=n
*_i32(a,uint32(h)+160)=eF
Fn22913(m,i,8623275,h+160)
a=m.M
tW=m.ExcPending
if tW!=0{goto a
}
goto X
hp:if lY&1073741824!=0{goto Y
}
*_i32(a,uint32(tX)+68)=lZ
goto Y
eT:lZ= *_i32(a,uint32(eG)+36)
if 0<lZ{goto hp
}
goto eU
eG:t2=int32(*_u8(a,uint32(i)+220))
if 2<=uint32(t2){goto hq
}
l3=0
t3= *_i32(a,uint32(o)+8)
t4= *_i32(a,uint32(t3)+36)
if k<l3{eM=k
goto aq
}
t5= *_i32(a,uint32(p)+28)
if t5&32==0{eM=k
goto aq
}
hp= *_i32(a,uint32(p)+4)
if k==0{goto hr
}
l4=k&3
eH=0
if 4<=uint32(k){goto hs
}
l7=eH
l8=eH
ht:hs=l8*12+hp+10
l9=l7
ma=l4
hu:ua=int32(*_u16(a,uint32(hs)))
mb=1
mc=int32(uint32(ua^-1)>>5)&mb+l9
md=ma-mb
if md!=0{hs=hs+12
l9=mc
ma=md
goto hu
}
eL=mc
bs:ub=int32(*_u8(a,uint32(hp+k*12)+10))
if ub&32==0{goto hv
}
uc=int32(*_u16(a,uint32(p)+36))
eM=uc+(k-eL)
aq: *_i32(a,uint32(a4))=t4+base.I32_extend16_s(eM)
cg=1
aS=l3
ch=o
ci=cY
cj=176
goto r
hq: *_i32(a,uint32(f)+44)=p
*_u16(a,uint32(f)+32)=uint16(k)
cg=1
aS=0
ch=o
ci=cY
cj=168
goto r
hr:eL=0
goto bs
hs:ce=hp+46
l5=eH
l6=eH
hw:t6=int32(*_u16(a,uint32(ce-36)))
eI= -1
eJ=5
eK=1
t7=int32(*_u16(a,uint32(ce-24)))
t8=int32(*_u16(a,uint32(ce-12)))
t9=int32(*_u16(a,uint32(ce)))
hq=int32(uint32(t6^eI)>>(uint(eJ)%32))&eK+l5+int32(uint32(t7^eI)>>(uint(eJ)%32))&eK+int32(uint32(t8^eI)>>(uint(eJ)%32))&eK+int32(uint32(t9^eI)>>(uint(eJ)%32))&eK
hr=l6+4
if k&2147483644!=hr{ce=ce+48
l5=hq
l6=hr
goto hw
}
if l4==0{eL=hq
goto bs
}
l7=hq
l8=hr
goto ht
hv:eM=eL
goto aq
eH: *_u16(a,uint32(f)+32)=uint16(k)
ue=168
*_u8(a,uint32(f)+2)=uint8(ue)
me=1
uf=int32(*_i16(a,uint32(p)+34))
mf=0
ug= *_i32(a,uint32(o)+8)
if k<mf{eS=k
goto ar
}
uh= *_i32(a,uint32(p)+28)
if uh&32==0{eS=k
goto ar
}
ht= *_i32(a,uint32(p)+4)
if k==0{goto hx
}
mg=k&3
eN=0
if 4<=uint32(k){goto hy
}
mj=eN
mk=eN
hz:hw=mk*12+ht+10
ml=mj
mm=mg
hA:um=int32(*_u16(a,uint32(hw)))
mn=1
mo=int32(uint32(um^-1)>>5)&mn+ml
mp=mm-mn
if mp!=0{hw=hw+12
ml=mo
mm=mp
goto hA
}
eR=mo
bt:un=int32(*_u8(a,uint32(ht+k*12)+10))
if un&32==0{goto hB
}
uo=int32(*_u16(a,uint32(p)+36))
eS=uo+(k-eR)
ar: *_i32(a,uint32(a4))=base.I32_extend16_s(eS)+(ug+(uf+me)*ho)+1
cg=me
aS=mf
ch=o
ci=cY
cj=176
goto r
hx:eR=0
goto bt
hy:cf=ht+46
mh=eN
mi=eN
hC:ui=int32(*_u16(a,uint32(cf-36)))
eO= -1
eP=5
eQ=1
uj=int32(*_u16(a,uint32(cf-24)))
uk=int32(*_u16(a,uint32(cf-12)))
ul=int32(*_u16(a,uint32(cf)))
hu=int32(uint32(ui^eO)>>(uint(eP)%32))&eQ+mh+int32(uint32(uj^eO)>>(uint(eP)%32))&eQ+int32(uint32(uk^eO)>>(uint(eP)%32))&eQ+int32(uint32(ul^eO)>>(uint(eP)%32))&eQ
hv=mi+4
if k&2147483644!=hv{cf=cf+48
mh=hu
mi=hv
goto hC
}
if mg==0{eR=hu
goto bt
}
mj=hu
mk=hv
goto hz
hB:eS=eR
goto ar
eI:up=68
*_u8(a,uint32(f)+1)=uint8(up)
hz=1
goto aW
eJ:hy= -1
goto eK
eL:uq= *_i32(a,uint32(i)+180)
*_i32(a,uint32(i)+180)=uq|hy
hz=hx
goto aW
eC:mq= *_i32(a,uint32(f)+12)
if mq!=0{goto hD
}
hE: *_i32(a,uint32(f)+12)=0
mr= *_i32(a,uint32(f)+16)
if mr!=0{goto hF
}
hG: *_i32(a,uint32(f)+16)=0
uv= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=uv|8388608
goto eD
hD:Fn22853(m,aQ,mq)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
goto hE
hF:Fn22853(m,aQ,mr)
a=m.M
uu=m.ExcPending
if uu!=0{goto a
}
goto hG
eE:hA= *_i32(a,uint32(cX))
uw=int32(*_u8(a,uint32(hA)+28))
if uw&96==0{goto bu
}
ux= *_i32(a,uint32(hA)+4)
uy=int32(*_u8(a,uint32(ux+eT*12)+10))
if uy&96==0{goto bu
}
hE= -1
mJ=int64(*_i16(a,uint32(hA)+34))
if 63<mJ{goto hH
}
mK=hE<<(uint(mJ)%64)^hE
hI:mL=mK
hJ:uO= *_i64(a,uint32(aS)+24)
*_i64(a,uint32(aS)+24)=mL|uO
goto aV
bu:ms=63
if uint32(ms)<=uint32(eT){goto hK
}
mt=eT
hL:mL=int64(1)<<(uint(base.I64_extend_i32_u(mt))%64)
goto hJ
hH:mK=hE
goto hI
hK:mt=ms
goto hL
aU:eV= *_i32(a,uint32(mB))
if eV==0{goto j
}
uG= *_i32(a,uint32(eV))
mC=int32(*_i16(a,uint32(f)+32))
if 0<=mC{mE=mC
goto bv
}
mD=int32(*_i16(a,uint32(eV)+32))
if 0<=mD{mE=mD
goto bv
}
mF=9313160
hM:uJ=Fn23686(m,i,uG,mF,mx)
a=m.M
uK=m.ExcPending
if uK!=0{goto a
}
if uJ!=2{goto j
}
uL=122
*_u8(a,uint32(f))=uint8(uL)
goto j
bv:uH= *_i32(a,uint32(eV)+4)
uI= *_i32(a,uint32(uH+mE*12))
mF=uI
goto hM
}
func Fn29373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var c,B,DE,N,nc,DF,DG,DH,gR,DI,nd,DJ,ne,DK,DL,nf int32
var ng,DM,nh,ni,gS,nj,nk,gT,nl,nm,gU,nn,no,gV,gW,gX int32
var gY,gZ,g0,np,nq,nr,ns,g1,DN,nt,DO,dT,nu,DP,nv,DQ int32
var dU,DR,DS,DT,dV,g2,DU,DV,DW,DX,DY,g3,g4,g5,dW,g6 int32
var g7,ck,DZ,D0,D1,D2,bH,D3,D4,D5,nw,nx,D6,D7,ny,nz int32
var nA,nB,nC,nD,aJ,nE,dX,bI,nF,D8,D9,Ea,Eb,nG,nH,dY int32
var nI,dZ,aK,cl,d0,nJ,Ec,Ed,nK,g8,nL,nM,nN,g9,Ee,Ef int32
var Eg,nO,cm,cn,d1,d2,nP,co,cp,nQ,ha,hb,hc,hd,he,hf int32
var d3,Eh,Ei,Ej,Ek,El,Em,En,Eo,Ep,Eq,Er,Es,nR,nS,nT int32
var nU,hg,Et,Eu,Ev,Ew,Ex,Ey,Ez,EA,EB,EC,ED,nV,EE,nW int32
var nX,EF,nY,EG,EH,EI,EJ,d,EK,r,nZ,EL,n0,a7,n1,n2 int32
var n3,EM,EN,hh,n4,cq,EO,EP,EQ,d4,n5,n6,ER,n7,n8,ES int32
var n9,oa,ob,ET,EU,oc,EV,EW,od,C,a8,EX,EY,EZ,E0,oe int32
var of,d5,E1,og,al,aL,aM,aN,aO,at,hi,E2,E3,E4,oh,E5 int32
var E6,hj,oi,bJ,E7,E8,oj,ok,E9,Fa,Fb,ol,om,Fc,on,oo int32
var op,oq,Fd,or,Fe,os,ot,ou,Ff,Fg,ov,Fh,hk,Fi,Fj,Fk int32
var Fl,hl,hm,hn,ho,a9,ba,bb,bc,bd,hp,ow,Fm,ox,Fn,oy int32
var oz,Fo,d6,hq,hr,oA,Fp,oB,Fq,hs,cr,cs,ct,Fr,Fs,Ft int32
var Fu,oC,Fv,Fw,ht,bK,ac,W,Fx,G,d7,cu,oD,hu,be,bf int32
var Fy,Fz,FA,FB,oE,oF,d8,oG,d9,aP,cv,ea,oH,FC,FD,oI int32
var hv,oJ,oK,oL,hw,FE,FF,FG,oM,oN,eb,cw,bL,aQ,oO,oP int32
var oQ,FH,oR,au,FI,oS,FJ,FK,oT,oU,hx,oV,oW,oX,ec,FL int32
var hy,oY,FM,hz,oZ,o0,o1,hA,hB,hC,FN,FO,FP,FQ,hD,o2 int32
var FR,FS,o3,o4,o5,o6,o7,ed,FT,o8,FU,FV,FW,ee,hE,FX int32
var FY,FZ,ef,F0,F1,F2,F3,F4,F5,F6,F7,hF,F8,F9,o9,Ga int32
var Gb,cx,bg,hG,Gc,Gd,bM,Ge,Gf,Gg,Gh,Gi,pa,Gj,pb,am int32
var pc,pd,pe,pf,pg,ph,Gk,pi,pj,pk,pl,pm,pn,po,Gl,pp int32
var Gm,Gn,pq,pr,Go,Gp,Gq,ps,Gr,Gs,hH,pt,hI,pu,pv,hJ int32
var pw,px,py,ad,pz,Gt,Gu,pA,Gv,pB,Gw,Gx,Gy,Gz,pC,pD int32
var pE,GA,pF,cy,GB,GC,GD,GE,GF,GG,GH,pG,bh,bi,av,cz int32
var pH,GI,eg,hK,GJ,GK,GL,hL,hM,GM,GN,pI,GO,GP,GQ,pJ int32
var GR,pK,an,pL,pM,pN,pO,pP,pQ,GS,pR,pS,pT,pU,pV,pW int32
var pX,GT,pY,GU,GV,pZ,p0,GW,GX,GY,p1,GZ,G1,hN,p2,hO int32
var p3,p4,hP,p5,p6,p7,ae,p8,G2,G3,p9,G4,qa,G5,G6,G7 int32
var G8,qb,qc,qd,G9,qe,cA,Ha,Hb,Hc,Hd,He,Hf,Hg,qf,bj int32
var eh,Hh,hQ,ei,ej,Hi,qg,Hj,qh,Hk,Hl,Hm,Hn,qi,Ho,qj int32
var ao,qk,ql,qm,qn,qo,qp,Hp,qq,qr,qs,qt,qu,qv,qw,Hq int32
var qx,Hr,Hs,qy,qz,Ht,Hu,Hv,qA,Hw,Hx,hR,qB,hS,qC,qD int32
var hT,qE,qF,qG,af,Hy,Hz,cB,HA,HB,qH,HC,HD,qI,HE,qJ int32
var HF,qK,qL,qM,HG,qN,cC,HH,HI,HJ,HK,HL,HM,HN,HO,qO int32
var qP,qQ,HP,HQ,HR,HS,HT,qR,qS,HU,HV,HW,ek,cD,cE,hU int32
var HX,HY,HZ,H0,hV,H1,H2,H3,H4,H5,H6,qT,qU,qV,qW,H7 int32
var H8,H9,Ia,Ib,Ic,qX,Id,Ie,If,Ig,Ih,Ii,el,em,Ij,Ik int32
var cF,Il,b,Im,p,In,Io,Ip,Iq,en,Ir,Is,It,Iu,S,Iv int32
var X,ag,eo,bk,bl,qY,qZ,Iw,q0,q1,q2,q3,Ix,q4,hW,hX int32
var ap,ep,hY,eq,Iy,Iz,hZ,q5,IA,q6,q7,IB,IC,q8,ID,IE int32
var IF,h0,IG,IH,q9,II,IJ,IK,IL,ra,bN,D,rb,f,v,bm int32
var rc,y,K,er,h1,IM,h2,cG,aq,h3,h4,h5,IN,IO,bn,h6 int32
var cH,IP,IQ,IR,h7,IS,IT,rd,h8,h9,re,ia,ib,IU,IV,ic int32
var IW,IX,id,rf,rg,rh,ri,ie,IY,rj,IZ,rk,ig,rl,rm,I0 int32
var ih,I1,rn,ro,rp,aR,aS,rq,ii,ij,I2,I3,es,I4,I5,rr int32
var rs,ik,I6,I7,rt,il,im,ru,in,rv,rw,rx,cI,I8,ry,I9 int32
var rz,rA,rB,rC,rD,rE,rF,rG,rH,io,cJ,Ja,Jb,Jc,Jd,aT int32
var bO,Je,et,Jf,ip,Jg,rI,Jh,rJ,Ji,rK,bP,cK,rL,rM,rN int32
var cL,aU,iq,eu,ev,Jj,Jk,Jl,Jm,rO,Jn,Jo,Jp,ir,Jq,is int32
var ew,it,Jr,Js,Jt,Ju,cM,Jv,iu,Jw,Jx,ex,ey,Jy,Jz,aV int32
var bo,rP,bQ,bR,JA,JB,JC,JD,JE,JF,JG,JH,JI,JJ,JK,E int32
var rQ,iv,iw,rR,ix,rS,rT,iy,JL,rU,JM,rV,JN,JO,rW,JP int32
var JQ,JR,iz,rX,JS,aw,ez,rY,rZ,iA,iB,eA,r0,JT,r1,bS int32
var bT,eB,iC,JU,JV,r2,JW,r3,r4,JX,r5,JY,JZ,J0,J1,J2 int32
var iD,J3,J4,ax,bU,eC,eD,r6,J5,J6,J7,J8,J9,Ka,Kb,r7 int32
var ar,iE,Kc,Kd,r8,Ke,Kf,Kg,r9,eE,iF,iG,iH,eF,Kh,sa int32
var Ki,Kj,Kk,eG,sb,O,iI,cN,Kl,Km,iJ,eH,Kn,sc,sd,se int32
var Ko,eI,eJ,Kp,Kq,sf,iK,Kr,Ks,Kt,Ku,Kv,Kw,Kx,ay,Ky int32
var iL,Kz,KA,sg,aW,bV,cO,eK,eL,KB,KC,KD,KE,sh,KF,si int32
var sj,sk,KG,KH,iM,iN,az,aX,aA,KI,cP,KJ,KK,KL,KM,sl int32
var sm,sn,KN,so,iO,sp,sq,KO,KP,KQ,iP,eM,cQ,iQ,KR,KS int32
var KT,sr,KU,ss,st,su,sv,sw,sx,eN,iR,bp,sy,KV,sz,KW int32
var sA,sB,sC,KX,KY,KZ,eO,K0,K1,eP,cR,iS,K2,K3,K4,sD int32
var K5,sE,sF,sG,sH,sI,sJ,eQ,iT,bq,sK,K6,sL,K7,sM,sN int32
var sO,K8,K9,La,eR,Lb,Lc,cS,sP,sQ,sR,Ld,Le,Lf,Lg,sS int32
var sT,Lh,Li,iU,Lj,Lk,Ll,Lm,Ln,Lo,Lp,Lq,Lr,Ls,Lt,Lu int32
var Lv,Lw,Lx,Ly,Lz,LA,sU,sV,sW,LB,sX,sY,eS,sZ,s0,iV int32
var s1,s2,iW,s3,eT,iX,iY,s4,iZ,eU,s5,s6,eV,s7,s8,s9 int32
var ta,LC,w,g,Y,h,e,o,LD,bW,i0,i1,eW,eX,tb,tc int32
var LE,LF,LG,LH,LI,LJ,LK,LL,i2,td,te,eY,tf,tg,th,ti int32
var tj,tk,tl,tm,i3,tn,LM,aY,eZ,i4,LN,LO,LP,LQ,LR,LS int32
var to,tp,tq,tr,i5,e0,ts,LT,e1,LU,cT,e2,LV,tt,cU,cV int32
var cW,cX,LW,LX,i6,LY,i7,i8,i9,LZ,tu,tv,tw,L0,L3,e3 int32
var e4,e5,tx,ty,L5,tz,L6,L8,Ma,Mb,Mc,ja,Md,tA,Me,Mf int32
var Mg,tB,Mh,Mi,cY,e6,tC,Mj,Mk,Ml,jb,tD,cZ,c0,tE,Mm int32
var Mn,Mo,jc,Mp,Mq,tF,Mr,Ms,Mt,jd,tG,tH,Mu,Mv,je,jf int32
var br,tI,Mw,Mx,My,Mz,MA,MB,tJ,L,MC,tK,MD,e7,aB,bs int32
var tL,e8,ME,MF,jg,tM,MG,MH,MI,MJ,tN,tO,e9,tP,fa,aZ int32
var c1,fb,tQ,MK,ML,tR,jh,tS,tT,tU,ji,MM,MN,MO,tV,c2 int32
var c3,fc,fd,tW,c4,c5,tX,fe,ff,tY,bX,MP,MQ,jj,bt,tZ int32
var t0,MR,t1,t2,fg,fh,MS,t3,c6,MT,bY,t4,MU,MV,t5,fi int32
var fj,t6,bZ,MW,MX,jk,t7,jl,jm,t8,MY,MZ,t9,M0,M1,ua int32
var ub,z,F,bu,q,uc,M2,M3,M4,jn,M5,M6,M7,M8,M9,ud int32
var Na,aC,T,Nb,bv,Nc,Nd,c7,Ne,Nf,Ng,Nh,ue,Ni,bw,a0 int32
var Nj,Nk,Nl,Nm,Nn,No,Np,jo,Nq,Nr,Ns,Nt,Nu,Nv,H,Nw int32
var uf,Nx,Ny,Nz,jp,jq,bx,jr,NA,ug,uh,NB,NC,ND,fk,fl int32
var js,ui,NE,uj,jt,uk,ul,c8,c9,b0,NF,ju,um,un,NG,NH int32
var NI,fm,fn,jv,uo,NJ,up,jw,uq,ur,fo,fp,us,ut,uu,NK int32
var NL,NM,NN,NO,NP,NQ,NR,NS,NT,NU,NV,NW,NX,NY,uv,NZ int32
var N0,N1,jx,da,jy,jz,uw,N2,N3,N4,ux,N5,N6,N7,N8,uy int32
var uz,N9,Oa,uA,Ob,uB,Oc,ah,a1,fq,uC,uD,fr,fs,jA,jB int32
var uE,uF,Od,uG,uH,Oe,Of,Og,ft,jC,P,Q,Oh,t,fu,I int32
var A,J,Oi,Oj,Ok,b1,jD,Ol,jE,Om,uI,x,On,Oo,uJ,Op int32
var Oq,Or,jF,Os,jG,Ot,Ou,uK,Ov,Ow,Ox,fv,uL,uM,uN,Oy int32
var Oz,uO,OA,uP,jH,jI,uQ,uR,uS,uT,OB,OC,uU,uV,uW,uX int32
var uY,uZ,u0,jJ,OD,fw,u1,u2,u3,u4,u5,u6,u7,u8,u9,va int32
var OE,OF,vb,OG,by,jK,vc,OH,OI,OJ,OK,vd,OL,OM,jL,ON int32
var OO,ve,OP,OQ,vf,db,OR,OS,OT,OU,OV,OW,OX,vg,OY,vh int32
var OZ,vi,vj,O0,jM,O1,O2,vk,vl,jN,vm,vn,vo,fx,O3,vp int32
var vq,vr,fy,O4,vs,O5,vt,vu,jO,jP,jQ,O6,O7,O8,O9,jR int32
var vv,Pa,Pb,Pc,vw,Pd,Pe,Pf,vx,vy,Pg,vz,Ph,Pi,vA,Pj int32
var Pk,Pl,vB,Pm,Pn,vC,dc,Po,Pp,Pq,Pr,Ps,Pt,Pu,vD,vE int32
var vF,fz,Pv,Pw,Px,Py,vG,vH,vI,jS,jT,vJ,vK,vL,vM,Pz int32
var PA,vN,vO,vP,vQ,vR,vS,vT,jU,PB,fA,vU,vV,vW,vX,vY int32
var vZ,v0,v1,v2,v3,PC,PD,v4,PE,PF,PG,PH,PI,bz,jV,PJ int32
var v5,PK,PL,PM,PN,PO,PP,PQ,PR,PS,PT,PU,PV,PW,PX,v6 int32
var PY,PZ,v7,dd,P0,P1,P2,P3,P4,P5,P6,jW,P7,P8,P9,Qa int32
var ai,jX,v8,bA,v9,wa,jY,de,Qb,Qc,Qd,Qe,Qf,Qg,Qh,Qi int32
var Qj,Qk,Ql,Qm,Qn,wb,Qo,Qp,fB,fC,Qq,wc,wd,Qr,Qs,Qt int32
var we,Qu,Qv,Qw,Qx,b2,Qy,jZ,wf,Qz,QA,wg,wh,wi,wj,QB int32
var QC,QD,QE,QF,QG,b3,wk,fD,wl,wm,wn,fE,j0,QH,QI,wo int32
var wp,wq,QJ,wr,ws,df,wt,QK,QL,j1,wu,wv,QM,fF,QN,QO int32
var dg,j2,QP,j3,ww,dh,QQ,QR,QS,wx,QT,QU,wy,wz,QV,QW int32
var QX,wA,QY,wB,wC,wD,wE,wF,wG,j4,wH,wI,j5,wJ,j6,wK int32
var wL,j7,wM,j8,QZ,fG,di,fH,bB,aD,fI,dj,fJ,Q0,Q1,Q2 int32
var j9,Q3,wN,wO,Q4,Q5,Q6,Q7,Q8,Q9,Ra,Rb,Rc,Rd,Re,Rf int32
var Rg,ka,Rh,Ri,wP,kb,Rj,kc,fK,Rk,Rl,Rm,Rn,Ro,wQ,Rp int32
var Rq,b4,fL,wR,Rr,wS,Rs,Rt,kd,Ru,Rv,wT,Rw,Rx,Ry,ke int32
var fM,fN,Rz,wU,wV,RA,wW,wX,wY,wZ,w0,w1,w2,w3,w4,w5 int32
var w6,w7,RB,RC,RD,RE,RF,RG,RH,kf,RI,RJ,w8,kg,RK,RL int32
var RM,s,w9,RN,RO,RP,RQ,RR,b5,RS,kh,xa,RT,RU,xb,xc int32
var xd,xe,RV,RW,RX,RY,RZ,R0,b6,xf,xg,R1,ki,xh,fO,kj int32
var kk,xi,xj,xk,xl,xm,xn,xo,b7,kl,b8,dk,b9,a2,km,R2 int32
var xp,kn,R3,R4,R5,fP,R6,R7,xq,R8,R9,Sa,Sb,xr,Sc,Sd int32
var ca,fQ,xs,Se,xt,Sf,Sg,ko,Sh,xu,Si,xv,xw,fR,xx,xy int32
var xz,xA,kp,kq,xB,xC,xD,dl,dm,fS,dn,xE,Sj,Sk,Sl,xF int32
var xG,xH,Sm,Sn,So,xI,xJ,xK,xL,xM,xN,xO,xP,kr,xQ,Sp int32
var Sq,Sr,Ss,xR,St,Su,ks,Sv,Sw,xS,Sx,Sy,Sz,xT,SA,xU int32
var SB,SC,xV,do,SD,SE,SF,SG,SH,SI,SJ,kt,ku,SK,SL,xW int32
var SM,SN,xX,SO,SP,SQ,SR,xY,fT,SS,ST,fU,fV,fW,fX,xZ int32
var kv,x0,x1,dp,SU,SV,SW,x2,SX,SY,x3,x4,SZ,S0,S1,x5 int32
var S2,x6,x7,x8,x9,ya,yb,kw,yc,yd,kx,ye,ky,yf,yg,kz int32
var yh,S3,S4,S5,S6,S7,S8,S9,kA,Ta,Tb,yi,kB,Tc,Td,Te int32
var a3,dq,yj,Tf,yk,Tg,bC,fY,yl,ym,yn,yo,yp,yq,yr,Th int32
var ys,Ti,yt,yu,kC,kD,yv,yw,Tj,Tk,kE,Tl,Tm,Tn,yx,yy int32
var yz,yA,yB,yC,yD,dr,yE,yF,To,Tp,Tq,Tr,yG,Ts,Tt,yH int32
var Tu,Tv,yI,fZ,Tw,Tx,f0,yJ,yK,Ty,Tz,kF,kG,f1,yL,TA int32
var yM,TB,yN,yO,yP,yQ,yR,yS,f2,yT,TC,yU,TD,yV,yW,yX int32
var TE,TF,TG,f3,yY,yZ,TH,TI,y0,TJ,TK,f4,f5,y1,cb,TL int32
var TM,kH,y2,y3,f6,kI,y4,kJ,y5,y6,kK,f7,TN,y7,TO,y8 int32
var TP,y9,TQ,za,zb,zc,zd,f8,TR,ze,kL,TS,zf,a4,TT,zg int32
var kM,kN,zh,TU,zi,kO,zj,zk,kP,kQ,kR,kS,zl,kT,zm,zn int32
var zo,f9,kU,zp,zq,zr,zs,kV,kW,TV,zt,ga,as,kX,zu,zv int32
var zw,zx,zy,zz,kY,zA,TW,TX,zB,ds,TY,TZ,T1,T2,T3,zC int32
var zD,zE,T4,zF,T5,zG,T6,zH,T7,zI,cc,T8,T9,zJ,i,j int32
var k,l,n,dt,zK,Ua,Ub,Uc,zL,zM,zN,Ud,cd,kZ,Ue,zO int32
var Uf,Ug,zP,zQ,Uh,zR,du,k0,Ui,Uj,Uk,gb,Ul,k1,gc,zS int32
var zT,aj,Um,u,Un,Z,Uo,ce,Up,Uq,Ur,zU,k2,zV,zW,k3 int32
var zX,Us,zY,k4,zZ,z0,a5,gd,Ut,Uu,z1,Uv,Uw,z2,cf,Ux int32
var Uy,z3,z4,Uz,UA,dv,ge,dw,UB,z5,z6,z7,z8,z9,k5,k6 int32
var Aa,Ab,Ac,Ad,UC,UD,UE,UF,dx,Ae,Af,UG,UH,Ag,k7,gf int32
var k8,k9,gg,UI,UJ,Ah,UK,Ai,la,UL,Aj,UM,UN,UO,UP,UQ int32
var UR,US,UT,UU,Ak,gh,UV,Al,lb,dy,UW,Am,An,lc,gi,UX int32
var UY,UZ,Ao,gj,gk,U0,Ap,ld,U1,U2,U3,U4,le,lf,lg,U5 int32
var lh,U6,li,Aq,Ar,lj,lk,ll,As,At,aE,U7,U8,U9,Va,aF int32
var Au,Vb,Vc,Av,Aw,Ax,Ay,Vd,Ve,Vf,Vg,Vh,Vi,Vj,Vk,Vl int32
var Vm,Vn,Az,AA,AB,lm,AC,AD,AE,AF,Vo,AG,Vp,AH,ln,Vq int32
var AI,AJ,AK,AL,lo,lp,lq,AM,gl,lr,ls,Vr,Vs,Vt,Vu,dz int32
var Vv,Vw,Vx,Vy,Vz,VA,AN,VB,VC,dA,VD,VE,VF,lt,VG,AO int32
var VH,AP,VI,VJ,VK,VL,VM,VN,AQ,VO,VP,VQ,VR,VS,lu,VT int32
var VU,VV,cg,lv,VW,VX,AR,AS,AT,dB,AU,ak,VY,VZ,V0,V1 int32
var V2,V3,V4,V5,V6,V7,V8,V9,Wa,lw,AV,AW,Wb,lx,Wc,Wd int32
var We,Wf,Wg,Wh,Wi,ly,AX,AY,R,Wj,lz,Wk,Wl,Wm,Wn,lA int32
var Wo,Wp,Wq,gm,gn,Wr,AZ,Ws,Wt,Wu,lB,A0,A1,U,lC,gp int32
var A2,A3,A4,dC,lD,A5,A6,A7,A8,lE,Wv,Ww,A9,dD,gq,Wx int32
var Wy,Wz,Ba,Bb,Bc,lF,lG,lH,lI,dE,lJ,WA,WB,WC,Bd,lK int32
var gr,lL,lM,dF,lN,gs,dG,lO,lP,gt,lQ,lR,lS,lT,dH,WD int32
var WE,lU,lV,lW,dI,WF,WG,lX,lY,lZ,dJ,WH,WI,WJ,WK,Be int32
var Bf,WL,WM,l8,l9,Bg,Bh,Bi,ma,mb,gu,WN,Bj,Bk,mc,md int32
var Bl,me,Bm,mf,WO,Bn,mg,Bo,WP,Bp,Bq,WQ,WR,Br,gv,Bs int32
var Bt,mh,Bu,mi,mj,mk,Bv,Bw,Bx,WS,By,Bz,BA,ml,mm,mn int32
var WT,WU,BB,BC,WV,BD,WW,WX,WY,WZ,BE,W0,W1,BF,W2,W3 int32
var W4,W5,BG,dK,W6,W7,W8,W9,Xa,gw,BH,Xb,Xc,BI,Xd,Xe int32
var BJ,Xf,Xg,Xh,Xi,Xj,gx,BK,Xk,Xl,gy,gz,Xm,BL,Xn,Xo int32
var mo,Xp,Xq,mp,mq,mr,Xr,Xs,gA,Xt,Xu,Xv,Xw,Xx,BM,Xy int32
var BN,Xz,XA,XB,XC,BO,BP,BQ,XD,XE,XF,XG,BR,BS,BT,BU int32
var XH,BV,BW,XI,XJ,XK,XL,ms,BX,XM,XN,XO,XP,mt,mu,mv int32
var XQ,XR,mw,gB,XS,BY,BZ,B0,mx,B1,B2,B3,B4,B5,XT,B6 int32
var B7,B8,my,B9,mz,Ca,XU,Cb,Cc,Cd,gC,XV,Ce,Cf,Cg,Ch int32
var XW,Ci,Cj,mA,Ck,mB,Cl,XX,Cm,Cn,Co,Cp,XY,XZ,X0,X1 int32
var X2,X3,gD,gE,X4,X5,X6,X7,mC,X8,Cq,Cr,Cs,Ct,X9,Ya int32
var Cu,Cv,Cw,Cx,Yb,Cy,Cz,Yc,CA,mD,Yd,Ye,Yf,Yg,ch,Yh int32
var Yi,CB,Yj,CC,Yk,CD,CE,Yl,CF,CG,CH,Ym,CI,mE,CJ,CK int32
var mF,CL,Yn,CM,mG,Yo,CN,CO,ci,CP,Yp,Yq,Yr,Ys,Yt,Yu int32
var mH,CQ,mI,CR,gF,CS,aa,aG,a6,mJ,Yv,mK,Yw,mL,mM,mN int64
var bD,bE,bF,gG,mO,cj,dL,Yx,Yy,Yz,YA,YB,YC,YD,YE,YF int64
var YG,mP,YH,YI,YJ,CT,CU,YK,YL,YM,CV,YN,YO,YP,CW,CX int64
var CY,CZ,YQ,YR,YS,YT,YU,YV,YW,YX,YY,dM,YZ,Y0,gH,aH int64
var mQ,C0,mR,Y1,mS,C1,mT,C2,Y2,Y3,Y4,Y5,Y6,dN,mU,C3 int64
var C4,dO,mV,C5,C6,Y7,C7,mW,C8,dP,Y8,Y9,mX,Za,Zb,Zc int64
var Zd,Ze,Zf,Zg,mY,C9,mZ,Da,Zh,gI,Zi,Zj,Zk,Zl,Zm,Zn int64
var Db,Dc,Dd,Zo,Zp,De,dQ,Zq,Zr,Zs,Zt,Zu,Zv,Zw,Zx,gJ int64
var gK,m0,Df,m1,Dg,Zy,Zz,ZA,ZB,ZC,m2,ZD,ZE,dR,ZF,Dh int64
var gL,m3,m4,Di,ZG,ZH,Dj,Dk,Dl,m5,Dm,Dn,Do,Dp,ZI,gM int64
var ZJ,ZK,ZL,Dq,m6,ZM,V,dS,bG,ZN,Dr,ZO,ZP,ZQ,Ds,gN int64
var ZR,m7,gO,Dt,Du,ZS,ZT,ZU,ZV,ZW,ZX,ZY,m8,ZZ,Z0,ab int64
var m9,aI,Z1,Z2,Z3,Z4,gP,na,Z5,Dv,Dw,Dx,Z6,Z7,Dy,Z8 int64
var gQ,Z9,aaa,Dz,aab,nb,aac,aad,aae,aaf,aag,aah,aai,aaj,aak,aal int64
var aam,aan,aao,aap,aaq,aar,aas,aat,aau,aav,aaw,aax,aay,aaz,aaA,aaB int64
var aaC int64
var DA,DB,DC,DD float32
var aaD float64
_,_,_,_,_,_,_=LU,OL,PS,PW,Vh,YH,Z8
c=l6
B=0
DE=m.G0
N=DE-80
m.G0=N
nc= *_i32(a,uint32(l0)+uint32(_consts[40]))
DF=int32(*_u8(a,uint32(nc)+28))
if DF==c{goto do
}
dp:Fn29348(m,l0,l1,l2,l3,l4,c)
a=m.M
DH= *_i32(a,uint32(l2)+uint32(_consts[41]))
gR= *_i32(a,uint32(DH))
DI=int32(*_u16(a,uint32(gR)+155))
nd=DI& -8
*_u16(a,uint32(gR)+155)=uint16(nd)
DJ=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if DJ!=0{goto dq
}
dr:DO= *_i32(a,uint32(l0)+uint32(_consts[40]))
dT=DO
ds:nu=1
DP=int32(*_u8(a,uint32(dT)+77))
if DP!=0{goto dt
}
nv=3
du:DQ= *_i32(a,uint32(l2)+uint32(_consts[41]))
dU= *_i32(a,uint32(DQ))
DR=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if DR!=0{goto dv
}
dV=nu
dw:g2=l2+224
DU=int32(*_u8(a,uint32(l0)+uint32(_consts[43])))
DV=int32(*_u8(a,uint32(dT)+28))
DW= *_i32(a,uint32(dT)+36)
Fn29360(m,l0+580968,l1+23760,l1,DV,DW,c,l3,l4)
a=m.M
DX=m.ExcPending
if DX!=0{goto a
}
DY=int32(*_u8(a,uint32(c)+uint32(_consts[44])))
*_i32(a,uint32(l2)+uint32(_consts[45]))=DY
*_i32(a,uint32(l2)+uint32(_consts[46]))=l2+150253
g3=264
g4=300
g5=276
dW=0
g6=252
g7=288
dx:if dW!=nv*72{goto dy
}
D4= *_i32(a,uint32(l7)+244)
*_i32(a,uint32(l2)+352)=D4
D5= *_i32(a,uint32(l7)+248)
*_i32(a,uint32(l2)+1688)=D5
if dV==0{goto ay
}
nw= *_i32(a,uint32(l2)+uint32(_consts[47]))
if 2<=nw{goto dz
}
hg=nw
dA: *_i32(a,uint32(l2)+uint32(_consts[48]))=hg
if hg!=0{goto ay
}
dB:Et= *_i32(a,uint32(l2)+uint32(_consts[49]))
if Et!= -1{goto dC
}
dD:Ew=Fn27557(m,l0,g2,l2+24,c,0)
a=m.M
Ex=m.ExcPending
if Ex!=0{goto a
}
*_i32(a,uint32(l2)+uint32(_consts[49]))=Ew
ay:Ey= *_i32(a,uint32(l2)+uint32(_consts[50]))
Fn29354(m,l0,l2,l3,l4,c,DU,dU)
a=m.M
Ez=m.ExcPending
if Ez!=0{goto a
}
EA=int32(*_u8(a,uint32(l0)+uint32(_consts[51])))
if EA==0{goto az
}
EB= *_i32(a,uint32(l0)+uint32(_consts[52]))
if EB==0{goto az
}
EC=int32(*_u8(a,uint32(dU)+155))
if EC&7==0{goto az
}
ED= *_i32(a,uint32(l0)+uint32(_consts[53]))
*_i32(a,uint32(l2)+uint32(_consts[50]))=ED
az:nV=1
EE= *_i32(a,uint32(l2)+uint32(_consts[50]))
nW=EE>>6
if nW<=nV{goto dE
}
nX=nW
dF: *_i32(a,uint32(l2)+uint32(_consts[54]))=nX
EF=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
if EF&253==0{goto dG
}
if dV==0{goto dH
}
dI:cF=0
Il=m.G0
b=Il-53248
m.G0=b
Im= *_i32(a,uint32(l2)+uint32(_consts[41]))
p= *_i32(a,uint32(Im))
In=int32(*_u16(a,uint32(p)+155))
Io= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Io!=0{en=cF
goto bv
}
Ip= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Ip<=0{en=cF
goto bv
}
Iq=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
en=base.B2i32(Iq==1)
bv:Ir=int32(*_u8(a,uint32(l0)+uint32(_consts[59])))
*_i32(a,uint32(b)+3148)=0
Is= *_i32(a,uint32(l0)+uint32(_consts[60]))
if Is!=0{goto dJ
}
S=B
dK:dM=0
*_i64(a,uint32(b)+2928)=dM
*_i64(a,uint32(b)+2920)=dM
*_i64(a,uint32(b)+2912)=dM
*_i64(a,uint32(b)+2904)=dM
*_i64(a,uint32(b)+3136)=dM
Iv= *_i32(a,uint32(l2)+268)
*_i32(a,uint32(b)+72)=Iv
YZ= *_i64(a,uint32(l2)+260)
*_i64(a,uint32(b)+64)=YZ
Y0= *_i64(a,uint32(l2)+252)
*_i64(a,uint32(b)+56)=Y0
X= *_i32(a,uint32(l2)+224)
ag= *_i32(a,uint32(l2)+228)
eo=b+40
bk= *_i32(a,uint32(l0)+uint32(_consts[61]))
bl= *_i32(a,uint32(l0)+uint32(_consts[62]))
qY= -1
if bk<<1<bk{goto aA
}
if bl<<1<bl{goto aA
}
if bk<<4<bk{goto aA
}
if bl<<4<bl{hW= -1
hX=qY
goto bw
}
qZ=2
Iw=base.I32_div_s(bl,qZ)
q0=14
q1=base.I32_div_s(Iw+bl<<(uint(q0)%32),bl)
q2=8
q3=4
*_i32(a,uint32(eo)+12)=(q1+q2)>>(uint(q3)%32)
Ix=base.I32_div_s(bk,qZ)
q4=base.I32_div_s(Ix+bk<<(uint(q0)%32),bk)
*_i32(a,uint32(eo)+8)=(q4+q2)>>(uint(q3)%32)
hW=q1
hX=q4
bw: *_i32(a,uint32(eo)+4)=hW
*_i32(a,uint32(eo))=hX
ap=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
ep=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
if S!=0{goto dL
}
dM:q5=l0+244012
IA= *_i32(a,uint32(l0)+uint32(_consts[65]))
q6=4
q7=q5+IA<<(uint(q6)%32)
IB= *_i32(a,uint32(q7))
IC= *_i32(a,uint32(l0)+uint32(_consts[66]))
q8=q5+IC<<(uint(q6)%32)
ID= *_i32(a,uint32(q8))
if IB==ID{goto dN
}
h0=B
dO:IG= *_i32(a,uint32(l0))
IH= *_i32(a,uint32(IG)+uint32(_consts[67]))
if IH==0{bN=B
goto Z
}
q9= *_i32(a,uint32(l0)+uint32(_consts[68]))
if q9<=0{bN=B
goto Z
}
II= *_i32(a,uint32(l0)+uint32(_consts[69]))
if II!=0{bN=B
goto Z
}
IJ= *_i32(a,uint32(l0+q9<<2)+uint32(_consts[70]))
if IJ!=8{bN=B
goto Z
}
IK= *_i32(a,uint32(l0)+uint32(_consts[62]))
IL= *_i32(a,uint32(l0)+uint32(_consts[61]))
if 307200<IK*IL{goto dP
}
ra=0
dQ:bN=ra
Z:if en!=0{goto dR
}
D=12
dS:rb=l0+253536
f=l2+224
v=l0+243744
bm=In&7
if en!=0{goto dT
}
rc=6
dU:y=l2+12776
K=l2+252
er=b+3136
h1=b+2904
IM= *_i32(a,uint32(l2)+uint32(_consts[41]))
h2= *_i32(a,uint32(IM))
cG=b+280
aq=b+1016
h3=0
h4=aq
h5=cG
dV:if h3!=4{goto dW
}
IN=int32(*_u16(a,uint32(l2)+uint32(_consts[71])))
*_u16(a,uint32(l2)+uint32(_consts[72]))=uint16(IN)
*_i64(a,uint32(b)+192)=9223372036854775807
IO=13
*_u8(a,uint32(b)+84)=uint8(IO)
bn=0
*_i32(a,uint32(b)+92)=bn
*_i32(a,uint32(b)+85)= -16711679
*_u16(a,uint32(b)+89)=uint16(bn)
*_u8(a,uint32(b)+96)=uint8(bn)
*_i32(a,uint32(b)+80)=bn
h6=b+100
base.MemoryFill(m,h6,bn,int32(90))
cH=b+1144
IP= *_i32(a,uint32(l0)+uint32(_consts[56]))
if IP!=0{h7=bn
goto bx
}
IQ= *_i32(a,uint32(l0)+uint32(_consts[57]))
if IQ<=0{h7=bn
goto bx
}
IR=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
h7=base.B2i32(IR==1)
bx:IS=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if IS==0{goto by
}
IT=int32(*_u8(a,uint32(l0+bm<<2)+uint32(_consts[73])))
if IT&32==0{goto by
}
gH=0
*_i64(a,uint32(cH)+24)=gH
*_i64(a,uint32(cH)+16)=gH
*_i64(a,uint32(cH)+8)=gH
*_i64(a,uint32(cH))=gH
bz:bP=b+2936
cK=0
rL=200
base.MemoryFill(m,bP,cK,rL)
*_u8(a,uint32(l2)+uint32(_consts[74]))=uint8(cK)
*_u8(a,uint32(l5)+32)=uint8(cK)
aH=9223372036854775807
*_i64(a,uint32(l5)+24)=aH
*_i64(a,uint32(l5)+16)=aH
*_i64(a,uint32(l5)+8)=aH
mQ=2147483647
*_i64(a,uint32(l5))=mQ
*_u8(a,uint32(b)+272)=uint8(cK)
*_i64(a,uint32(b)+264)=aH
*_i64(a,uint32(b)+256)=aH
*_i64(a,uint32(b)+248)=aH
*_i64(a,uint32(b)+240)=mQ
*_u8(a,uint32(b)+232)=uint8(cK)
*_i64(a,uint32(b)+224)=aH
*_i64(a,uint32(b)+216)=aH
*_i64(a,uint32(b)+208)=aH
*_i64(a,uint32(b)+200)=mQ
rM=85384
rN=l2+rM
cL=b+rL
aU=b+240
ev=rM
dX:if ev!=86440{goto dY
}
Jj=65535
*_u16(a,uint32(h2)+16)=uint16(Jj)
*_u8(a,uint32(h2))=uint8(c)
Jk=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if Jk&1!=0{goto dZ
}
d0:rO=0
Jn= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Jn!=0{ir=rO
goto bA
}
Jo= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Jo<=0{ir=rO
goto bA
}
Jp=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
ir=base.B2i32(Jp==1)
bA:if ir!=0{goto d1
}
Jr= *_i32(a,uint32(l0)+uint32(_consts[40]))
Js=int32(*_u8(a,uint32(Jr)+28))
Jt= *_i32(a,uint32(l0))
Ju= *_i32(a,uint32(Jt)+uint32(_consts[76]))
if Ju!=0{goto d2
}
iu=0
Jw= *_i32(a,uint32(l0)+uint32(_consts[77]))
Jx= *_i32(a,uint32(l0)+uint32(_consts[78]))
ex=base.B2i32(h0==iu)|base.B2i32(Jw!=iu)
ey=base.B2i32(Jx!=iu)
d3:Jy= *_i32(a,uint32(l0)+uint32(_consts[79]))
if Jy==0{iA=ey
iB=ex
eA=B
goto bB
}
Jz= *_i32(a,uint32(l2)+uint32(_consts[80]))
if Jz==0{iA=ey
iB=ex
eA=B
goto bB
}
aV=l2+97096
if Js&255==12{goto d4
}
rQ=3
iv=2
iw=int32(uint32(X)>>(uint(iv)%32))
rR=int32(uint32(ag)>>(uint(rQ)%32))&1|iw&iv
ix=ag&31
rS=int32(uint32(ix)>>4)
rT=int32(uint32(X)>>(uint(rQ)%32))
iy=rS|rT&iv
switch c-6{case 0,1,2:goto d5
case 3:goto d6
case 4:goto d7
case 5:goto d8
case 6:goto d9
case 7:goto ea
case 8:goto eb
case 9:goto ec
default:aw=0
}
k:ez=aw
ed:if ez!=0{goto ee
}
rY=ey
ef:if ez!=0{goto eg
}
rZ=ex
eh:iA=rY
iB=rZ
eA=ez
bB:r0= *_i32(a,uint32(l2)+uint32(_consts[80]))
if 2<r0{goto bC
}
JT= *_i32(a,uint32(l2)+uint32(_consts[48]))
if JT!=0{goto bC
}
if uint32(c)<13{goto bD
}
if r0!=2{goto bD
}
bC:r1=0
bS=r1
bT=r1
eB=1
iC=eA
bE:JU=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if JU==0{goto bF
}
JV=int32(*_u16(a,uint32(h2)+155))
r2=JV&7
JW=int32(*_u8(a,uint32(l0+r2<<2)+uint32(_consts[73])))
if JW&32==0{goto bF
}
r3=28
r4=4
JX=int32(*_u16(a,uint32(rb+r2<<(uint(r4)%32))+14))
switch JX-r4{case 0:iF=0
iG=1
iH=r3
goto bG
default:case 3:goto ei
}
bF:r5= *_i32(a,uint32(l0)+uint32(_consts[81]))
if eB==0{ax=bS
bU=bT
goto aa
}
if r5==1{goto ej
}
ek:JZ= *_i32(a,uint32(l2)+uint32(_consts[49]))
if 199<uint32(JZ){ax=bS
bU=bT
goto aa
}
J0= *_i32(a,uint32(l2)+uint32(_consts[82]))
if uint32(J0)<2{ax=bS
bU=bT
goto aa
}
el:J1=int32(*_u8(a,uint32(l2)+uint32(_consts[83])))
if J1!=1{goto em
}
en:iD=0
eo:J3=int32(*_u8(a,uint32(l2)+uint32(_consts[84])))
if J3!=1{goto ep
}
eq:ax=iD
bU=0
aa:eC= *_i32(a,uint32(l0)+uint32(_consts[75]))
if r5==1{ar=ax
goto l
}
if ax!=0{ar=ax
goto l
}
if eC&1==0{ar=ax
goto l
}
if bU!=0{ar=ax
goto l
}
eD=0
r6= *_i32(a,uint32(l2)+uint32(_consts[85]))
if r6==2147483647{ar=eD
goto l
}
J5= *_i32(a,uint32(l2)+uint32(_consts[80]))
if J5<3{ar=eD
goto l
}
J6=int32(*_u8(a,uint32(l2)+uint32(_consts[83])))
if J6!=0{ar=eD
goto l
}
J7=int32(*_u8(a,uint32(l2)+uint32(_consts[86])))
if J7!=0{ar=eD
goto l
}
J8=int32(*_u8(a,uint32(c)+uint32(_consts[87])))
J9=int32(*_u8(a,uint32(c)+uint32(_consts[88])))
Ka= *_i32(a,uint32(l0)+uint32(_consts[62]))
Kb= *_i32(a,uint32(l0)+uint32(_consts[61]))
if 101376<Ka*Kb{goto er
}
r7=150
es:ar=base.B2i32(r7<r6>>(uint(J8+J9)%32))
l:iE=int32(uint32(eC)>>3)&ar
Kc= *_i32(a,uint32(l0)+uint32(_consts[68]))
if Kc<=0{eE=iE
goto aB
}
if eC&8==0{eE=iE
goto aB
}
Kd= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 3<uint32(Kd){eE=iE
goto aB
}
r8= *_i32(a,uint32(l0))
Ke= *_i32(a,uint32(r8)+uint32(_consts[89]))
Kf= *_i32(a,uint32(r8+Ke<<2)+uint32(_consts[90]))
Kg= *_i32(a,uint32(l0)+uint32(_consts[91]))
if Kf==Kg{goto et
}
r9=ar
eu:eE=r9
aB: *_i32(a,uint32(b)+2932)=int32(uint32(eC)>>6)&bU
iF=eB
iG=eE
iH=4
bG: *_i32(a,uint32(b)+2920)=iG
*_i32(a,uint32(iH+h1))=iF
eF=iC
ev:Kh= *_i32(a,uint32(l2)+uint32(_consts[48]))
if Kh!=0{eG=1
goto aC
}
sa=0
Ki= *_i32(a,uint32(l2)+uint32(_consts[80]))
if Ki<3{eG=sa
goto aC
}
Kj=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if Kj==2{eG=sa
goto aC
}
Kk=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
eG=base.B2i32(Kk!=2)
aC:sb=b+536
O=b+1176
iI=b+2912
cN=3058
ew:if cN!=3064{goto ex
}
iJ=1
eH=0
Kn= *_i32(a,uint32(l0)+uint32(_consts[93]))
if Kn==eH{eI=eH
eJ=iJ
goto aD
}
sc=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
sd=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
if uint32(sc)<uint32(sd){goto ey
}
se=sd
ez:if uint32(c)<7{eI=eH
eJ=iJ
goto aD
}
if base.B2i32(7<uint32(se))==0{eI=eH
eJ=iJ
goto aD
}
Ko=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
eI=rc
eJ=Ko^1
aD:Kp=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if Kp!=0{goto eA
}
eB:sf=eI
eC:iK= *_i32(a,uint32(l2)+uint32(_consts[85]))
if iK==2147483647{mR=9223372036854775807
goto bH
}
C0=base.I64_extend_i32_s(iK)<<1
Kr= *_i32(a,uint32(l0)+uint32(_consts[95]))
if Kr!=1{mR=C0
goto bH
}
mR=C0+base.I64_extend_i32_s(iK>>2)
bH:if uint32(c)<9{ay=B
goto ab
}
Ks= *_i32(a,uint32(l0)+uint32(_consts[96]))
if Ks!=1{ay=B
goto ab
}
Kt= *_i32(a,uint32(l2)+uint32(_consts[41]))
Ku= *_i32(a,uint32(Kt))
Kv=int32(*_u16(a,uint32(Ku)+155))
if 4294967293<uint32(Kv&7-3){ay=B
goto ab
}
Kw= *_i32(a,uint32(l0)+uint32(_consts[97]))
if Kw==0{ay=B
goto ab
}
Kx=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
ay=Kx^1
ab:Ky= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 2<=uint32(Ky){goto eD
}
KA= *_i32(a,uint32(l0)+uint32(_consts[99]))
sg=0
az=sg
aX=cF
aA=base.B2i32(KA!=sg)
q:KI= -1
cP=0
*_u16(a,uint32(p)+130)=uint16(cP)
KJ=255
*_u8(a,uint32(p)+17)=uint8(KJ)
*_u8(a,uint32(p)+16)=uint8(KI)
*_i64(a,uint32(p)+8)=0
KK=int32(*_u16(a,uint32(p)+155))
KL=KK&65359
*_u16(a,uint32(p)+155)=uint16(KL)
*_u16(a,uint32(p)+2)=uint16(cP)
*_u8(a,uint32(p)+79)=uint8(cP)
*_u8(a,uint32(p)+64)=uint8(cP)
KM=256
*_u16(a,uint32(p)+24)=uint16(KM)
sl=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
if sl!=4{goto eE
}
sm=cP
eF: *_i32(a,uint32(p)+20)=sm*65537
sn=int32(*_u8(a,uint32(c)+uint32(_consts[101])))
KN=int32(*_u8(a,uint32(l2)+uint32(_consts[102])))
so=int32(*_u8(a,uint32(KN)+uint32(_consts[103])))
if uint32(sn)<uint32(so){goto eG
}
iO=so
eH:if 2<=uint32(iO){goto eI
}
sp=iO
eJ: *_u8(a,uint32(p)+133)=uint8(sp)
sq=0
KO= *_i32(a,uint32(l0)+uint32(_consts[56]))
if KO!=0{iP=sq
goto bI
}
KP= *_i32(a,uint32(l0)+uint32(_consts[57]))
if KP<=0{iP=sq
goto bI
}
KQ=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
iP=base.B2i32(KQ==1)
bI:if iP==0{goto eK
}
*_i64(a,uint32(b)+uint32(_consts[104]))=0
eP=0
eL:if D<<1==eP{goto eM
}
Lb=int32(*_i8(a,uint32(eP)+uint32(_consts[105])))
Lc=1
*_u8(a,uint32(Lb+(b+52352)))=uint8(Lc)
eP=eP+2
goto eL
do:DG= *_i32(a,uint32(l0)+uint32(_consts[106]))
if DG!=1{dT=nc
goto ds
}
goto dp
dq:ne=0
DK= *_i32(a,uint32(l0)+uint32(_consts[107]))
if DK==ne{goto eN
}
nt=ne
eO:Fn27462(m,l0,l2,nt,0)
a=m.M
goto dr
eN:DL=int32(*_u8(a,uint32(l0)+uint32(_consts[108])))
if DL!=0{goto eP
}
nf=253708
eQ:ng= *_i32(a,uint32(l0+nf))
if ng!=0{goto eR
}
g1=0
eS:DN=nd|g1
*_u16(a,uint32(gR)+155)=uint16(DN)
nt=g1
goto eO
eP:nf=442776
goto eQ
eR:DM= *_i32(a,uint32(l0)+uint32(_consts[109]))
nh=DM-l3
ni=int32(*_u8(a,uint32(c)+uint32(_consts[110])))
if nh<ni{goto eT
}
gS=ni
eU:nj=0
if nj<gS{goto eV
}
nk=nj
eW:gT= *_i32(a,uint32(l0)+uint32(_consts[111]))
nl=gT-l4
nm=int32(*_u8(a,uint32(c)+uint32(_consts[44])))
if nl<nm{goto eX
}
gU=nm
eY:nn=0
if nn<gU{goto eZ
}
no=nn
e0:gV=8
gW=ng+l3*gT+l4
gX=0
e1:if gX!=nk{goto e2
}
g1=gV&7
goto eS
eT:gS=nh
goto eU
eV:nk=gS
goto eW
eX:gU=nl
goto eY
eZ:no=gU
goto e0
e2:gY=gV
gZ=gW
g0=no
e3:if g0==0{gV=gY
gW=gW+gT
gX=gX+1
goto e1
}
np=gY&255
nq=int32(*_u8(a,uint32(gZ)))
if uint32(np)<uint32(nq){goto e4
}
nr=nq
e5:ns=1
gY=nr
gZ=gZ+ns
g0=g0-ns
goto e3
e4:nr=np
goto e5
dt:nv=nu
goto du
dv:DS=int32(*_u16(a,uint32(dU)+155))
DT=int32(*_u8(a,uint32(l0+DS&7<<2)+uint32(_consts[73])))
dV=base.B2i32(DT&64==0)
goto dw
a:return
dy:ck=l2+dW
DZ= *_i32(a,uint32(l7+g6))
*_i32(a,uint32(ck+12))=DZ
D0= *_i32(a,uint32(g3+l7))
*_i32(a,uint32(ck+8))=D0
D1= *_i32(a,uint32(l7+g7))
*_i32(a,uint32(ck+16))=D1
D2= *_i32(a,uint32(l7+g4))
*_i32(a,uint32(ck+20))=D2
bH=4
D3= *_i32(a,uint32(l7+g5))
*_i32(a,uint32(ck+bH))=D3
g3=g3+bH
g4=g4+bH
g5=g5+bH
dW=dW+72
g6=g6+bH
g7=g7+bH
goto dx
dz:nx= *_i32(a,uint32(l0)+uint32(_consts[40]))
D6=int32(*_u8(a,uint32(nx)+28))
if D6==c{goto e6
}
D7=int32(*_u8(a,uint32(nx)+77))
ny=2
nz=c<<(uint(ny)%32)
nA= *_i32(a,uint32(l0+nz)+uint32(_consts[112]))
*_i32(a,uint32(N)+68)=nA
nB=int32(uint32(nA*3)>>(uint(ny)%32))
*_i32(a,uint32(N)+76)=nB
*_i32(a,uint32(N)+72)=nB
nC=0
nD=Fn26790(m,l0+243744,1)
a=m.M
if nD!=0{goto e7
}
aJ=nC
e8:nE= *_i32(a,uint32(l0)+uint32(_consts[65]))
if nE!= -1{goto e9
}
dX=0
fa:if D7!=0{goto fb
}
bI=3
fc:nF=0
D8= *_i32(a,uint32(aJ)+40)
*_i32(a,uint32(N))=D8
D9= *_i32(a,uint32(aJ)+32)
*_i32(a,uint32(N)+16)=D9
Ea= *_i32(a,uint32(aJ)+44)
*_i32(a,uint32(N)+20)=Ea
Eb= *_i32(a,uint32(aJ)+48)
*_i32(a,uint32(N)+40)=Eb
nG= *_i32(a,uint32(aJ)+36)
*_i32(a,uint32(N)+36)=nG
*_i32(a,uint32(N)+56)=nG
if nF<bI{goto fd
}
nH=nF
fe:dY= *_i32(a,uint32(g2)+4)
nI=1
dZ= *_i32(a,uint32(g2))
aK=N
cl=0
d0=l2+248
ff:if base.B2i32(cl==nH)==0{goto fg
}
ha=24
hb=N+68
hc=248
hd=nC
he=40
hf=244
d3=N
fh:if hd==bI{nU=bI
goto fi
}
Eh= *_i32(a,uint32(ha+l2))
Ei= *_i32(a,uint32(l2+he))
Ej= *_i32(a,uint32(d3))
Ek= *_i32(a,uint32(d3+16))
El= *_i32(a,uint32(l0))
Em= *_i32(a,uint32(l2+hc))
En= *_i32(a,uint32(l2+hf))
Eo=int32(*_u8(a,uint32(Em+(nz+24791040+En<<1))))
Ep= *_i32(a,uint32(El+Eo*56)+uint32(_consts[113]))
Eq=m.T0[Ep].(func(*base.Module,int32,int32,int32,int32)int32)(m,Eh,Ei,Ej,Ek)
a=m.M
Er=m.ExcPending
if Er!=0{goto a
}
Es= *_i32(a,uint32(hb))
nR=1336
nS=72
nT=hd+1
if uint32(Eq)<uint32(Es){ha=ha+nS
hb=hb+4
hc=hc+nR
hd=nT
he=he+nS
hf=hf+nR
d3=d3+20
goto fh
}
nU=nT-1
fi:hg=base.B2i32(uint32(bI)<=uint32(nU))
goto dA
e6: *_i32(a,uint32(l2)+uint32(_consts[48]))=0
goto dB
e7:aJ=nD+1228
goto e8
e9:dX=l0+nE<<4+244012
goto fa
fb:bI=1
goto fc
fd:nH=bI
goto fe
fg:nJ= *_i32(a,uint32(d0))
Ec= *_i32(a,uint32(l2)+uint32(_consts[41]))
Ed= *_i32(a,uint32(Ec))
nK=int32(*_u8(a,uint32(Ed)))
if dZ&nI==0{g8=dZ
goto bJ
}
if nJ==0{g8=dZ
goto bJ
}
g8=dZ-base.B2i32(int32(1)<<(uint(nK)%32)&131077!=0)
bJ:if cl!=0{goto fj
}
nL=24
fk:if cl!=0{goto fl
}
nM=16
fm:nN= *_i32(a,uint32(d0-4))
if dY&nI==0{g9=dY
goto bK
}
if nN==0{g9=dY
goto bK
}
g9=dY-base.B2i32(int32(1)<<(uint(nK)%32)&65539!=0)
bK:Ee= *_i32(a,uint32(aJ+nL))
Ef= *_i32(a,uint32(aJ+nM))
Eg= *_i32(a,uint32(aK+16))
nO=2
cm=g8<<(uint(nO)%32)>>(uint(nJ)%32)
cn=g9<<(uint(nO)%32)>>(uint(nN)%32)
if dX==0{co=cn
cp=cm
goto ac
}
d1= *_i32(a,uint32(dX))
if d1== -1{co=cn
cp=cm
goto ac
}
d2= *_i32(a,uint32(dX)+4)
if d2== -1{co=cn
cp=cm
goto ac
}
nP=16384
if base.B2i32(d1==nP)&base.B2i32(d2==nP)!=0{co=cn
cp=cm
goto ac
}
mH=base.I64_extend_i32_s(d1<<3-131072)+base.I64_extend_i32_s(d1)*base.I64_extend_i32_s(cn)
if mH<0{goto fn
}
CQ=int64(uint64(mH+128)>>8)
fo:mI=base.I64_extend_i32_s(d2<<3-131072)+base.I64_extend_i32_s(d2)*base.I64_extend_i32_s(cm)
if mI<0{goto fp
}
CR=int64(uint64(mI+128)>>8)
fq:co=base.I32_wrap_i64(CQ)>>6
cp=base.I32_wrap_i64(CR)>>6
ac:nQ= *_i32(a,uint32(aK))
*_i32(a,uint32(aK+12))=Ee
*_i32(a,uint32(aK+8))=Ef
*_i32(a,uint32(aK+4))=nQ
*_i32(a,uint32(aK))=nQ+cp*Eg+co
aK=aK+20
cl=cl+1
d0=d0+1336
goto ff
fj:nL=28
goto fk
fl:nM=20
goto fm
fn:CQ=0-int64(uint64(128-mH)>>8)
goto fo
fp:CR=0-int64(uint64(128-mI)>>8)
goto fq
dC:Eu= *_i32(a,uint32(l0)+uint32(_consts[40]))
Ev=int32(*_u8(a,uint32(Eu)+28))
if uint32(Ev)<=uint32(c){goto ay
}
goto dD
dE:nX=nV
goto dF
aE:CA= *_i32(a,uint32(l0)+uint32(_consts[114]))
if CA!=0{goto fr
}
fs: *_i32(a,uint32(l2)+uint32(_consts[50]))=Ey
Yu= *_i32(a,uint32(l5))
*_i32(a,uint32(l7)+328)=Yu
aaB= *_i64(a,uint32(l5)+8)
*_i64(a,uint32(l7)+336)=aaB
aaC= *_i64(a,uint32(l5)+16)
*_i64(a,uint32(l7)+344)=aaC
m.G0=N+80
return
dG:if 5<uint32(c){goto aF
}
nY= *_i32(a,uint32(l0)+uint32(_consts[115]))
if nY==0{goto aF
}
EG= *_i32(a,uint32(l2)+uint32(_consts[49]))
EH= *_i32(a,uint32(nY<<2)+uint32(_consts[116]))
if uint32(EG)<uint32(EH){goto aF
}
Fn29572(m,l0,l2,l5,c,l7,9223372036854775807)
a=m.M
EI=m.ExcPending
if EI!=0{goto a
}
goto aE
aF:EJ=m.G0
d=EJ-448
m.G0=d
EK= *_i32(a,uint32(l2)+uint32(_consts[41]))
r= *_i32(a,uint32(EK))
nZ=int32(*_u8(a,uint32(c)+uint32(_consts[101])))
EL=int32(*_u8(a,uint32(l2)+uint32(_consts[102])))
n0=int32(*_u8(a,uint32(EL)+uint32(_consts[103])))
if uint32(nZ)<uint32(n0){goto ft
}
a7=n0
fu: *_u8(a,uint32(r)+133)=uint8(a7)
n1=0
*_u16(a,uint32(d)+52)=uint16(n1)
*_i32(a,uint32(d)+48)= -1
*_i64(a,uint32(d)+40)=1
*_u8(a,uint32(d)+36)=uint8(n1)
*_i32(a,uint32(d)+32)=l2
*_i32(a,uint32(d)+28)=l0
n2= *_i32(a,uint32(l2)+228)
n3= *_i32(a,uint32(l2)+224)
EM= *_i32(a,uint32(l0)+uint32(_consts[97]))
if EM<151{cq=a7
goto ad
}
EN= *_i32(a,uint32(l2)+uint32(_consts[49]))
if EN!=0{cq=a7
goto ad
}
hh=0
if base.B2i32(n3==hh)|base.B2i32(n2==hh)==hh{cq=a7
goto ad
}
if uint32(a7)<3{cq=a7
goto ad
}
n4=2
*_u8(a,uint32(r)+133)=uint8(n4)
cq=n4
ad:EO=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
if EO!=1{goto bL
}
EP=int32(*_u8(a,uint32(cq)+uint32(_consts[118])))
if c!=EP{goto bL
}
EQ=1
*_u8(a,uint32(d)+52)=uint8(EQ)
bL:d4=l0+243744
n5= *_i32(a,uint32(l2)+uint32(_consts[119]))
n6= *_i32(a,uint32(l2)+uint32(_consts[120]))
if n6!=0{goto fv
}
n7=0
fw:n8=n7&255
if n5!=0{goto fx
}
n9=0
fy:oa=n9&255
ob=2
ET= *_i32(a,uint32(n8<<(uint(ob)%32))+uint32(_consts[121]))
EU= *_i32(a,uint32(oa<<(uint(ob)%32))+uint32(_consts[121]))
oc= *_i32(a,uint32(l2)+uint32(_consts[49]))
EV= *_i32(a,uint32(l0)+uint32(_consts[81]))
if EV==1{goto fz
}
od=0
fA:C=l2+224
a8=0
*_u8(a,uint32(d)+96)=uint8(a8)
gF=9223372036854775807
*_i64(a,uint32(d)+88)=gF
*_i64(a,uint32(d)+80)=gF
*_i64(a,uint32(d)+72)=gF
*_i64(a,uint32(d)+64)=2147483647
*_u16(a,uint32(r)+130)=uint16(a8)
EX=255
*_u8(a,uint32(r)+17)=uint8(EX)
*_u8(a,uint32(r)+16)=uint8(a8)
*_i64(a,uint32(r)+8)=0
EY=int32(*_u16(a,uint32(r)+155))
EZ=EY&65359
*_u16(a,uint32(r)+155)=uint16(EZ)
*_u16(a,uint32(r)+2)=uint16(a8)
*_u8(a,uint32(r)+79)=uint8(a8)
*_u8(a,uint32(r)+64)=uint8(a8)
E0=256
*_u16(a,uint32(r)+24)=uint16(E0)
oe=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
if oe!=4{goto fB
}
of=a8
fC: *_i32(a,uint32(r)+20)=of*65537
*_i64(a,uint32(r)+8)= -9223231297218904064
d5=d+97
E1=base.B2i32(uint32(c)<9)
og=1
CS=9223372036854775807
al=0
aL=og
aM=0
aa=gF
aN=B
aO=B
at=2147483647
aG=CS
a6=CS
fD:if al==4{goto fE
}
bJ=int32(*_u8(a,uint32(al)+uint32(_consts[122])))
if al==0{goto ae
}
if uint32(c)<9{goto ae
}
E7= *_i32(a,uint32(l2)+uint32(_consts[49]))
if E7!=0{goto ae
}
if n2!=0{goto ae
}
if n3==0{a9=aL
ba=aM
bD=aa
bb=aN
bc=aO
bd=at
bE=aG
bF=a6
goto x
}
ae:E8=int32(*_u8(a,uint32(l0)+uint32(_consts[123])))
oj=aM&255
if aL&(E8&base.B2i32(al==2)&base.B2i32(oj==1))!=0{goto fF
}
if al==0{goto r
}
E9=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
if E9&1==0{goto r
}
if bJ==n8{goto r
}
Fa=int32(*_u8(a,uint32(l2)+uint32(_consts[125])))
if Fa&1==0{goto r
}
if bJ==oa{goto r
}
Fb=int32(*_u8(a,uint32(l2)+uint32(_consts[126])))
if Fb&1==0{goto r
}
if aL&(base.B2i32(al!=3)&base.B2i32(uint32(oc)<51))!=0{goto fG
}
ol=0
if base.B2i32(oj==ol)&base.B2i32(al==3)&aL==ol{goto r
}
a9=1
ba=0
bD=aa
bb=aN
bc=aO
bd=at
bE=aG
bF=a6
x:al=al+1
aL=a9
aM=ba
aa=bD
aN=bb
aO=bc
at=bd
aG=bE
a6=bF
goto fD
ft:a7=nZ
goto fu
fv:ER=int32(*_u8(a,uint32(n6)+2))
n7=ER
goto fw
fx:ES=int32(*_u8(a,uint32(n5)+2))
n9=ES
goto fy
fz:EW=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
od=base.B2i32(oc==0)&base.B2i32(EW==1)&base.B2i32(8<uint32(c))
goto fA
fB:of=oe
goto fC
H:Fr= *_i32(a,uint32(l0)+uint32(_consts[127]))
if Fr==0{goto s
}
Fs=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
if Fs&253!=0{goto s
}
Ft=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
if Ft!=1{goto s
}
if 6<uint32(c){goto s
}
Fu=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if Fu==0{goto s
}
oC=0
Fv= *_i32(a,uint32(l0)+uint32(_consts[130]))
if(cr^-1)&base.B2i32(Fv!=oC)!=0{goto s
}
*_i64(a,uint32(d)+80)=9223372036854775807
Fw= *_i32(a,uint32(l0)+uint32(_consts[40]))
ht=int32(*_u8(a,uint32(Fw)+77))
if ht!=0{goto fH
}
bK=3
fI:ac= *_i32(a,uint32(l2)+228)
W= *_i32(a,uint32(l2)+224)
Fx= *_i32(a,uint32(l2)+uint32(_consts[41]))
G= *_i32(a,uint32(Fx))
d7=oC
cu=d+384
oD=E1
fJ:if d7==bK*1336{goto fK
}
ej=d7+l2
Hi= *_i32(a,uint32(ej+288))
*_i32(a,uint32(cu)+16)=Hi
YE= *_i64(a,uint32(ej+280))
*_i64(a,uint32(cu)+8)=YE
YF= *_i64(a,uint32(ej+272))
*_i64(a,uint32(cu))=YF
d7=d7+1336
cu=cu+20
oD=ej
goto fJ
aG:cr=0
cs=aM
cj=aa
ct=at
dL=aG
goto H
aH:cr=hs
cs=aM
cj=aa
ct=at
dL=aG
goto H
fL:base.MemoryFill(m,r+82,int32(0),int32(50))
hs=oz
goto aH
bM:hs=0
goto aH
bN:if uint32(oh)<500{goto fM
}
oy=64
fN: *_i32(a,uint32(l2)+uint32(_consts[131]))=oy
oz=0
Fn29784(m,l0,l2,c,oz,l7,d- -64,aa)
a=m.M
Fo=m.ExcPending
if Fo!=0{goto a
}
gG= *_i64(a,uint32(d)+80)
if aa<=gG{goto fL
}
*_i64(a,uint32(r)+8)= -9223231297218904064
d6=0
hq=1
hr= *_i32(a,uint32(d)+64)
mO= *_i64(a,uint32(d)+72)
oA= *_i32(a,uint32(l2)+uint32(_consts[46]))
Fp=int32(*_u8(a,uint32(oA)))
if Fp==d6{cr=hq
cs=d6
cj=gG
ct=hr
dL=mO
goto H
}
oB= *_i32(a,uint32(l7)+316)
if oB==0{cr=hq
cs=d6
cj=gG
ct=hr
dL=mO
goto H
}
Fq= *_i32(a,uint32(l7)+312)
base.MemoryCopy(m,Fq,oA,oB)
cr=hq
cs=d6
cj=gG
ct=hr
dL=mO
goto H
bO:Fm=int32(*_u8(a,uint32(d)+52))
if Fm==1{goto fO
}
if 6<uint32(c){goto bM
}
fP:Fn= *_i32(a,uint32(l2)+uint32(_consts[49]))
if ow&base.B2i32(200<uint32(Fn))==0{goto bM
}
goto bN
fQ:hp=0
if hi<=hp{hs=hp
goto aH
}
ow=hp
goto bO
fE:hi= *_i32(a,uint32(l0)+uint32(_consts[132]))
E2= *_i32(a,uint32(d)+48)
E3=int32(*_u8(a,uint32(c)+uint32(_consts[87])))
E4=int32(*_u8(a,uint32(c)+uint32(_consts[88])))
oh=int32(uint32(E2)>>(uint(E3+E4)%32))
E5=int32(*_u8(a,uint32(l0)+uint32(_consts[133])))
if E5==0{goto fQ
}
E6=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
hj=int32(*_u8(a,uint32(r)))
oi=base.B2i32(hj&253!=13)&base.B2i32(2<uint32(hj))&(base.B2i32(E6!=0)&base.B2i32(hj&254!=14))
if 0<hi{ow=oi
goto bO
}
if oi!=0{goto bN
}
goto aG
fF:ok=1
a9=ok
ba=ok
bD=aa
bb=aN
bc=aO
bd=at
bE=aG
bF=a6
goto x
r: *_u8(a,uint32(r)+2)=uint8(bJ)
*_i64(a,uint32(d)+72)=0
om=0
*_i32(a,uint32(d)+64)=om
*_i32(a,uint32(d)+40)=1
*_u8(a,uint32(d)+36)=uint8(bJ)
*_i32(a,uint32(d)+44)=d- -64
Fn27610(m,C,c,om,18796,d+28)
a=m.M
Fc=m.ExcPending
if Fc!=0{goto a
}
on= *_i32(a,uint32(d)+64)
if on==2147483647{a9=aL
ba=aM
bD=aa
bb=aN
bc=aO
bd=at
bE=aG
bF=a6
goto x
}
oo=0
op= *_i32(a,uint32(l2)+uint32(_consts[119]))
oq= *_i32(a,uint32(l2)+uint32(_consts[120]))
if oq!=0{goto fR
}
or=oo
fS:if op!=0{goto fT
}
os=oo
fU:ot=os+or
ou= *_i32(a,uint32(d)+40)
if ou!=0{goto fV
}
Fg= *_i32(a,uint32(l2+31800+ot<<3))
ov=Fg+on
fW:Fh= *_i32(a,uint32(l2+ET*676+EU*52+13784+bJ<<2))
hk=ov+Fh
*_i32(a,uint32(d)+64)=hk
mJ= *_i64(a,uint32(d)+72)
Yv=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
mK=mJ<<7+(Yv*base.I64_extend_i32_s(hk)+256)>>9
*_i64(a,uint32(d)+80)=mK
if mK<aa{goto fX
}
hl=aM
mL=aa
hm=aN
hn=aO
ho=at
mM=aG
mN=a6
fY:if al!=0{a9=aL
ba=hl
bD=mL
bb=hm
bc=hn
bd=ho
bE=mM
bF=mN
goto x
}
a9=(od^og|base.B2i32(ou==0)|base.B2i32(mJ<=0))&aL
ba=hl
bD=mL
bb=hm
bc=hn
bd=ho
bE=mM
bF=mN
goto x
fG:a9=1
ba=aM
bD=aa
bb=aN
bc=aO
bd=at
bE=aG
bF=a6
goto x
fR:Fd=int32(*_u8(a,uint32(oq)+132))
or=Fd
goto fS
fT:Fe=int32(*_u8(a,uint32(op)+132))
os=Fe
goto fU
fV:Ff= *_i32(a,uint32(l2+ot<<3)+uint32(_consts[134]))
ov=Ff
goto fW
fX:Fi= *_i32(a,uint32(d5))
*_i32(a,uint32(d)+56)=Fi
Fj= *_i32(a,uint32(d5)+3)
*_i32(a,uint32(d)+59)=Fj
Fk=int32(*_u8(a,uint32(d)+96))
Yw= *_i64(a,uint32(d)+88)
Fl= *_i32(a,uint32(d)+68)
hl=bJ
mL=mK
hm=Fl
hn=Fk
ho=hk
mM=mJ
mN=Yw
goto fY
fO:if 6<uint32(c){goto aG
}
if 1<hi{goto fZ
}
ox=20
f0:if uint32(oh)<=uint32(ox){goto aG
}
goto fP
fZ:ox=100
goto f0
fM:oy=32
goto fN
bP:H7=0
*_u8(a,uint32(r)+3)=uint8(H7)
*_u8(a,uint32(r)+2)=uint8(qT)
*_i32(a,uint32(l5)+4)=qU
*_i32(a,uint32(l5))=qW
H8= *_i32(a,uint32(d)+59)
*_i32(a,uint32(l5)+36)=H8
H9= *_i32(a,uint32(d)+56)
*_i32(a,uint32(l5)+33)=H9
*_u8(a,uint32(l5)+32)=uint8(qV)
*_i64(a,uint32(l5)+24)=CZ
*_i64(a,uint32(l5)+16)=CX
*_i64(a,uint32(l5)+8)=CY
Ia= *_i32(a,uint32(l0)+uint32(_consts[135]))
if Ia!=0{goto bQ
}
Ib= *_i32(a,uint32(l0)+uint32(_consts[136]))
if Ib!=0{goto bQ
}
Ic=0
*_u8(a,uint32(l2)+uint32(_consts[74]))=uint8(Ic)
bQ:qX=int32(*_u8(a,uint32(l2)+uint32(_consts[74])))
*_u8(a,uint32(l7)+360)=uint8(qX)
*_i32(a,uint32(l7)+320)=qX
Id= *_i32(a,uint32(l2)+uint32(_consts[41]))
Ie= *_i32(a,uint32(Id))
base.MemoryCopy(m,l7,Ie,int32(160))
If=int32(*_u8(a,uint32(l2)+uint32(_consts[74])))
*_i32(a,uint32(l7)+320)=If
Ig= *_i32(a,uint32(l2)+uint32(_consts[41]))
Ih= *_i32(a,uint32(Ig))
Ii=Fn29628(m,Ih+16)
a=m.M
el=Ii&255
em=l2+el<<5
YQ= *_i64(a,uint32(em)+uint32(_consts[137]))
*_i64(a,uint32(l7)+184)=YQ
YR= *_i64(a,uint32(em)+uint32(_consts[138]))
*_i64(a,uint32(l7)+176)=YR
YS= *_i64(a,uint32(em)+uint32(_consts[139]))
*_i64(a,uint32(l7)+168)=YS
YT= *_i64(a,uint32(em)+uint32(_consts[140]))
*_i64(a,uint32(l7)+160)=YT
YU= *_i64(a,uint32(l2+el<<3)+uint32(_consts[141]))
*_i64(a,uint32(l7)+192)=YU
Ij=int32(*_u16(a,uint32(l2+el<<1)+uint32(_consts[142])))
*_u16(a,uint32(l7)+236)=uint16(Ij)
Ik=int32(*_u8(a,uint32(l2+el)+uint32(_consts[143])))
*_u8(a,uint32(l7)+200)=uint8(Ik)
YV= *_i64(a,uint32(l2)+uint32(_consts[144]))
*_i64(a,uint32(l7)+204)=YV
YW= *_i64(a,uint32(l2)+uint32(_consts[145]))
*_i64(a,uint32(l7)+212)=YW
YX= *_i64(a,uint32(l2)+uint32(_consts[146]))
*_i64(a,uint32(l7)+220)=YX
YY= *_i64(a,uint32(l2)+uint32(_consts[147]))
*_i64(a,uint32(l7)+228)=YY
m.G0=d+448
goto aE
s:qT=cs
CX=cj
qU=aN
qV=aO
qW=ct
CY=dL
CZ=a6
goto bP
fH:bK=1
goto fI
af:cD=d+384
cE=l2+272
hU=bK
f1:if hU!=0{goto f2
}
CV= *_i64(a,uint32(d)+80)
if CV<cj{goto f3
}
H5=int32(*_u16(a,uint32(r)+155))
H6=H5&65407
*_u16(a,uint32(r)+155)=uint16(H6)
goto s
bR:Hj=int32(*_u16(a,uint32(d)+156))
qh=3
Hk=Hj<<(uint(qh)%32)
*_u16(a,uint32(d)+152)=uint16(Hk)
Hl=int32(*_u16(a,uint32(d)+158))
Hm=Hl<<(uint(qh)%32)
*_u16(a,uint32(d)+154)=uint16(Hm)
Hn= *_i32(a,uint32(l0)+uint32(_consts[40]))
qi= *_i32(a,uint32(Hn)+36)
Ho= *_i32(a,uint32(d)+152)
*_i32(a,uint32(d)+8)=Ho
qj=d+8
ao=0
qk=int32(*_u16(a,uint32(qj)))
if qk&7!=0{af=ao
goto e
}
ql=int32(*_u16(a,uint32(qj)+2))
if ql&7!=0{af=ao
goto e
}
qm=5
qn=W<<(uint(qm)%32)
qo=base.I32_extend16_s(qk)
qp=qn+qo
Hp= *_i32(a,uint32(l2)+uint32(_consts[148]))
qq=Hp<<(uint(qm)%32)
if qp<qq{af=ao
goto e
}
qr=5
qs=ac<<(uint(qr)%32)
qt=base.I32_extend16_s(ql)
qu=qs+qt
qv= *_i32(a,uint32(l2)+uint32(_consts[149]))
qw=qv<<(uint(qr)%32)
if qu<qw{af=ao
goto e
}
Hq=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
qx=Hq<<3+qn+qo
Hr= *_i32(a,uint32(l2)+uint32(_consts[150]))
if Hr<<5<qx{af=ao
goto e
}
Hs=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
qy=Hs<<3+qs+qt
qz= *_i32(a,uint32(l2)+uint32(_consts[151]))
if qz<<5<qy{af=ao
goto e
}
Ht=int32(*_u8(a,uint32(C)+12))
if Ht!=1{goto ag
}
Hu= *_i32(a,uint32(l0)+uint32(_consts[40]))
Hv=int32(*_u8(a,uint32(Hu)+77))
if Hv!=0{goto ag
}
qA=int32(1)<<(uint(c)%32)
if qA&65539==0{goto bS
}
Hw= *_i32(a,uint32(C)+1356)
if Hw==0{goto bS
}
if qu<qw+32{af=ao
goto e
}
bS:if qA&131077==0{goto ag
}
Hx= *_i32(a,uint32(C)+1360)
if Hx==0{goto ag
}
if qp<qq+32{af=ao
goto e
}
ag:hR=W>>(uint(qi)%32)
qB=int32(4)<<(uint(qi)%32)
hS=base.I32_div_s(qx>>3-1,qB)
if hR<hS{af=ao
goto e
}
qC=1
qD=(qy>>3-qC)>>6
hT=4
qE=(qz+(qv^-1))>>(uint(hT)%32)+qC
qF=ac>>(uint(hT)%32)-hT
if qF+hR*qE<=qD+hS*qE{af=ao
goto e
}
if 64<qB{goto f4
}
qG=5
f5:af=base.B2i32(qD<qF+(hR-hS)*qG)
e:if af==0{ek=qg
goto af
}
Hy=int32(*_u8(a,uint32(G)+2))
Hz= *_i32(a,uint32(d)+152)
cB=0
*_u8(a,uint32(G)+2)=uint8(cB)
HA= *_i32(a,uint32(G)+8)
*_i32(a,uint32(G)+8)=Hz
HB=int32(*_u8(a,uint32(G)+16))
*_u8(a,uint32(G)+16)=uint8(cB)
qH=int32(*_u16(a,uint32(G)+155))
HC=qH|128
*_u16(a,uint32(G)+155)=uint16(HC)
Fn29655(m,d4,C,W,ac,cB,c,cB,cB)
a=m.M
HD=m.ExcPending
if HD!=0{goto a
}
if ht==0{goto f6
}
f7:qK=d+152
qL=d+308
qM= *_i32(a,uint32(l2)+uint32(_consts[152]))
HG=m.G0
qN=16
cC=HG-qN
m.G0=cC
HH=int32(*_u16(a,uint32(qK)))
HI=int32(*_u16(a,uint32(qL)))
HJ=HH-HI
*_u16(a,uint32(cC)+12)=uint16(HJ)
HK=int32(*_u16(a,uint32(qK)+2))
HL=int32(*_u16(a,uint32(qL)+2))
HM=HK-HL
*_u16(a,uint32(cC)+14)=uint16(HM)
HN=Fn29264(m,cC+12,qM,qM+262152)
a=m.M
m.G0=cC+qN
*_i64(a,uint32(d)+72)=0
HO= *_i32(a,uint32(l2)+uint32(_consts[153]))
*_i32(a,uint32(d)+64)=(HN*108- -64)>>7+HO
qO=2
qP=int32(*_u8(a,uint32(G)+133))
if uint32(qO)<=uint32(qP){goto f8
}
qQ=qP
f9:Fn29648(m,l2,d- -64,d+148,c,qQ)
a=m.M
if ht!=0{goto ga
}
HQ=0
*_u8(a,uint32(d)+136)=uint8(HQ)
mP=9223372036854775807
*_i64(a,uint32(d)+128)=mP
*_i64(a,uint32(d)+120)=mP
*_i64(a,uint32(d)+112)=mP
*_i64(a,uint32(d)+104)=2147483647
YH=Fn29649(m,l0,c,l2,C,d+104,1,2)
a=m.M
HR=m.ExcPending
if HR!=0{goto a
}
HS= *_i32(a,uint32(d)+64)
HT= *_i32(a,uint32(d)+104)
qR=HS+HT
*_i32(a,uint32(d)+64)=qR
YI= *_i64(a,uint32(d)+72)
YJ= *_i64(a,uint32(d)+112)
CT=YI+YJ
*_i64(a,uint32(d)+72)=CT
qS=qR
CU=CT
gb: *_u8(a,uint32(G)+2)=uint8(Hy)
YK=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
HU=int32(*_u16(a,uint32(G)+155))
HV=HU&65407|qH&128
*_u16(a,uint32(G)+155)=uint16(HV)
*_i64(a,uint32(d)+80)=CU<<7+(YK*base.I64_extend_i32_s(qS)+256)>>9
*_u8(a,uint32(G)+16)=uint8(HB)
HW= *_i32(a,uint32(G)+8)
*_i32(a,uint32(G)+8)=HA
ek=HW
goto af
gc:if hQ==2147483647{ek=ei
goto af
}
qg=ei
goto bR
fK:hu=0
be=d+320
bf= *_i32(a,uint32(l2)+uint32(_consts[154]))
Fy= *_i32(a,uint32(bf)+40)
*_i32(a,uint32(be))=Fy
Fz= *_i32(a,uint32(bf)+32)
*_i32(a,uint32(be)+16)=Fz
FA= *_i32(a,uint32(bf)+44)
*_i32(a,uint32(be)+20)=FA
FB= *_i32(a,uint32(bf)+48)
*_i32(a,uint32(be)+40)=FB
oE= *_i32(a,uint32(bf)+36)
*_i32(a,uint32(be)+36)=oE
*_i32(a,uint32(be)+56)=oE
if hu<bK{goto gd
}
oF=hu
ge:d8= *_i32(a,uint32(C)+4)
oG=1
d9= *_i32(a,uint32(C))
aP=be
cv=0
ea=l2+248
gf:if base.B2i32(cv==oF)==0{goto gg
}
eb=hu
cw=d+320
bL=oD
gh:if eb==bK*1336{goto gi
}
eh=eb+l2
Hh= *_i32(a,uint32(cw)+16)
*_i32(a,uint32(eh+288))=Hh
YC= *_i64(a,uint32(cw)+8)
*_i64(a,uint32(eh+280))=YC
YD= *_i64(a,uint32(cw))
*_i64(a,uint32(eh+272))=YD
eb=eb+1336
cw=cw+20
bL=eh
goto gh
aI:goto gc
gd:oF=bK
goto ge
gg:oH= *_i32(a,uint32(ea))
FC= *_i32(a,uint32(l2)+uint32(_consts[41]))
FD= *_i32(a,uint32(FC))
oI=int32(*_u8(a,uint32(FD)))
if d9&oG==0{hv=d9
goto bT
}
if oH==0{hv=d9
goto bT
}
hv=d9-base.B2i32(int32(1)<<(uint(oI)%32)&131077!=0)
bT:if cv!=0{goto gj
}
oJ=24
gk:if cv!=0{goto gl
}
oK=16
gm:oL= *_i32(a,uint32(ea-4))
if d8&oG==0{hw=d8
goto bU
}
if oL==0{hw=d8
goto bU
}
hw=d8-base.B2i32(int32(1)<<(uint(oI)%32)&65539!=0)
bU:FE= *_i32(a,uint32(bf+oJ))
FF= *_i32(a,uint32(bf+oK))
FG= *_i32(a,uint32(aP+16))
oM=2
oN= *_i32(a,uint32(aP))
*_i32(a,uint32(aP+12))=FE
*_i32(a,uint32(aP+8))=FF
*_i32(a,uint32(aP+4))=oN
*_i32(a,uint32(aP))=oN+hv<<(uint(oM)%32)>>(uint(oH)%32)*FG+hw<<(uint(oM)%32)>>(uint(oL)%32)
aP=aP+20
cv=cv+1
ea=ea+1336
goto gf
gj:oJ=28
goto gk
gl:oK=20
goto gm
gi:aQ=0
Fn26978(m,d4,C,G,aQ,l2+12536,l2+4664,l2+6520,aQ,l2+12568,l2+12600)
a=m.M
Yx= *_i64(a,uint32(l2)+uint32(_consts[155]))
*_i64(a,uint32(l2)+uint32(_consts[141]))=Yx
Yy= *_i64(a,uint32(l2)+uint32(_consts[156]))
*_i64(a,uint32(l2)+uint32(_consts[140]))=Yy
Yz= *_i64(a,uint32(l2)+uint32(_consts[157]))
*_i64(a,uint32(l2)+uint32(_consts[139]))=Yz
YA= *_i64(a,uint32(l2)+uint32(_consts[158]))
*_i64(a,uint32(l2)+uint32(_consts[138]))=YA
YB= *_i64(a,uint32(l2)+uint32(_consts[159]))
*_i64(a,uint32(l2)+uint32(_consts[137]))=YB
oO=l2+11376
oP=d+316
oQ=d+312
FH=m.G0
oR=16
au=FH-oR
m.G0=au
FI=255
*_u8(a,uint32(au)+15)=uint8(FI)
*_u8(a,uint32(au)+14)=uint8(aQ)
oS=au+14
Fn27629(m,au+8,aQ,oS,aQ,oO)
a=m.M
FJ= *_i32(a,uint32(au)+8)
*_i32(a,uint32(oP))=FJ
Fn27632(m,oP,aQ)
a=m.M
Fn27629(m,au+4,aQ,oS,1,oO)
a=m.M
FK= *_i32(a,uint32(au)+4)
*_i32(a,uint32(oQ))=FK
Fn27632(m,oQ,aQ)
a=m.M
m.G0=au+oR
oT= *_i32(a,uint32(d)+316)
if oT== -2147450880{goto gn
}
hx=oT
gp:oV= *_i32(a,uint32(d)+312)
if oV== -2147450880{goto gq
}
oX=oV
gr:if hx!=0{goto gs
}
ec=oX
gt: *_i32(a,uint32(d)+308)=ec
if ec==0{goto gu
}
oZ=ec
gv: *_i32(a,uint32(l2)+uint32(_consts[140]))=oZ
o0=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
o1=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
if uint32(o0)<uint32(o1){goto gw
}
hA=o1
gx:hB=int32(*_u8(a,uint32(l0)+uint32(_consts[160])))
hC= *_i32(a,uint32(l0)+uint32(_consts[161]))
if uint32(hC-1)<=2{goto gy
}
if hC!=4{goto I
}
if uint32(hA)<16{goto I
}
FO= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 3<uint32(FO){goto I
}
FP= *_i32(a,uint32(l2)+uint32(_consts[162]))
if 191<FP{goto I
}
gz:if 8<uint32(hB){hD=0
goto bV
}
FQ=int32(*_u8(a,uint32(hB)+uint32(_consts[163])))
hD=FQ
bV:o2=hD&255
FR=Fn29625(m,l0,l2,o2)
a=m.M
FS=m.ExcPending
if FS!=0{goto a
}
o3=d+160
o4=d+308
o5=int32(*_i16(a,uint32(o4)))
o6= -1
o7=31
ed=3
FT=int32(uint32(o5+int32(uint32(o5^o6)>>(uint(o7)%32))+ed)>>(uint(ed)%32))
*_u16(a,uint32(o3))=uint16(FT)
o8=int32(*_i16(a,uint32(o4)+2))
FU=int32(uint32(o8+int32(uint32(o8^o6)>>(uint(o7)%32))+ed)>>(uint(ed)%32))
*_u16(a,uint32(o3)+2)=uint16(FU)
FV= *_i32(a,uint32(d)+160)
*_i32(a,uint32(d)+24)=FV
Fn29256(m,d+164,l0,l2,c,d+308,d+24,FR,o2,0)
a=m.M
FW=m.ExcPending
if FW!=0{goto a
}
ee=d+164
hE= *_i32(a,uint32(l2)+uint32(_consts[152]))
*_i32(a,uint32(ee)+112)=hE
FX= *_i32(a,uint32(hE)+uint32(_consts[164]))
*_i32(a,uint32(ee)+116)=FX
*_i32(a,uint32(ee)+92)=1
FY= *_i32(a,uint32(hE)+uint32(_consts[165]))
*_i32(a,uint32(ee)+120)=FY
FZ= *_i32(a,uint32(l2)+uint32(_consts[149]))
ef=2
*_i32(a,uint32(d)+212)=(FZ-ac)<<(uint(ef)%32)
F0= *_i32(a,uint32(l2)+uint32(_consts[148]))
*_i32(a,uint32(d)+220)=(F0-W)<<(uint(ef)%32)
F1= *_i32(a,uint32(l2)+uint32(_consts[151]))
F2=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
*_i32(a,uint32(d)+216)=(F1-ac)<<(uint(ef)%32)-F2
F3= *_i32(a,uint32(l2)+uint32(_consts[150]))
F4=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
*_i32(a,uint32(d)+224)=(F3-W)<<(uint(ef)%32)-F4
if 4<=uint32(c){goto gA
}
gB:F6=Fn29279(m,l0,C,d+164,l2+121840,d+156)
a=m.M
F7=m.ExcPending
if F7!=0{goto a
}
if F6!=2147483647{qg=bL
goto bR
}
gC:hF= *_i32(a,uint32(l0)+uint32(_consts[166]))
if hF==0{goto gD
}
if 2<uint32(hF){ek=bL
goto af
}
cx=2147483647
bg= *_i32(a,uint32(d)+160)
hG=bg>>16
Gc= *_i32(a,uint32(d)+212)
if hG<Gc{bh=cx
bi=bL
goto J
}
Gd= *_i32(a,uint32(d)+216)
if Gd<hG{bh=cx
bi=bL
goto J
}
bM=base.I32_extend16_s(bg)
Ge= *_i32(a,uint32(d)+220)
if bM<Ge{bh=cx
bi=bM
goto J
}
Gf= *_i32(a,uint32(d)+224)
if Gf<bM{bh=cx
bi=bM
goto J
}
Gg=bg<<3
*_u16(a,uint32(d)+104)=uint16(Gg)
Gh=int32(uint32(bg)>>13)&65528
*_u16(a,uint32(d)+106)=uint16(Gh)
Gi= *_i32(a,uint32(l0)+uint32(_consts[40]))
pa= *_i32(a,uint32(Gi)+36)
Gj= *_i32(a,uint32(d)+104)
*_i32(a,uint32(d)+20)=Gj
pb=d+20
am=0
pc=int32(*_u16(a,uint32(pb)))
if pc&7!=0{ad=am
goto f
}
pd=int32(*_u16(a,uint32(pb)+2))
if pd&7!=0{ad=am
goto f
}
pe=5
pf=W<<(uint(pe)%32)
pg=base.I32_extend16_s(pc)
ph=pf+pg
Gk= *_i32(a,uint32(l2)+uint32(_consts[148]))
pi=Gk<<(uint(pe)%32)
if ph<pi{ad=am
goto f
}
pj=5
pk=ac<<(uint(pj)%32)
pl=base.I32_extend16_s(pd)
pm=pk+pl
pn= *_i32(a,uint32(l2)+uint32(_consts[149]))
po=pn<<(uint(pj)%32)
if pm<po{ad=am
goto f
}
Gl=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
pp=Gl<<3+pf+pg
Gm= *_i32(a,uint32(l2)+uint32(_consts[150]))
if Gm<<5<pp{ad=am
goto f
}
Gn=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
pq=Gn<<3+pk+pl
pr= *_i32(a,uint32(l2)+uint32(_consts[151]))
if pr<<5<pq{ad=am
goto f
}
Go=int32(*_u8(a,uint32(C)+12))
if Go!=1{goto ah
}
Gp= *_i32(a,uint32(l0)+uint32(_consts[40]))
Gq=int32(*_u8(a,uint32(Gp)+77))
if Gq!=0{goto ah
}
ps=int32(1)<<(uint(c)%32)
if ps&65539==0{goto bW
}
Gr= *_i32(a,uint32(C)+1356)
if Gr==0{goto bW
}
if pm<po+32{ad=am
goto f
}
bW:if ps&131077==0{goto ah
}
Gs= *_i32(a,uint32(C)+1360)
if Gs==0{goto ah
}
if ph<pi+32{ad=am
goto f
}
ah:hH=W>>(uint(pa)%32)
pt=int32(4)<<(uint(pa)%32)
hI=base.I32_div_s(pp>>3-1,pt)
if hH<hI{ad=am
goto f
}
pu=1
pv=(pq>>3-pu)>>6
hJ=4
pw=(pr+(pn^-1))>>(uint(hJ)%32)+pu
px=ac>>(uint(hJ)%32)-hJ
if px+hH*pw<=pv+hI*pw{ad=am
goto f
}
if 64<pt{goto gE
}
py=5
gF:ad=base.B2i32(pv<px+(hH-hI)*py)
f:if ad==0{bh=cx
bi=bM
goto J
}
pz= *_i32(a,uint32(d)+176)
Gt= *_i32(a,uint32(pz))
Gu= *_i32(a,uint32(pz)+16)
pA= *_i32(a,uint32(d)+172)
Gv= *_i32(a,uint32(pA))
pB= *_i32(a,uint32(pA)+16)
Gw= *_i32(a,uint32(d)+168)
Gx= *_i32(a,uint32(Gw))
Gy=m.T0[Gx].(func(*base.Module,int32,int32,int32,int32)int32)(m,Gt,Gu,Gv+pB*bM+hG,pB)
a=m.M
Gz=m.ExcPending
if Gz!=0{goto a
}
pC=d+104
pD=d+308
pE= *_i32(a,uint32(l2)+uint32(_consts[152]))
GA=m.G0
pF=16
cy=GA-pF
m.G0=cy
GB=int32(*_u16(a,uint32(pC)))
GC=int32(*_u16(a,uint32(pD)))
GD=GB-GC
*_u16(a,uint32(cy)+12)=uint16(GD)
GE=int32(*_u16(a,uint32(pC)+2))
GF=int32(*_u16(a,uint32(pD)+2))
GG=GE-GF
*_u16(a,uint32(cy)+14)=uint16(GG)
GH=Fn29264(m,cy+12,pE,pE+262152)
a=m.M
m.G0=cy+pF
pG=(GH*108- -64)>>7
*_i32(a,uint32(d)+156)=bg
bh=Gy+pG
bi=pG
J:if hF!=2{hQ=bh
ei=bi
goto aI
}
av=bh
cz= -48
pH=bi
gG:if cz==0{hQ=av
ei=pH
goto aI
}
GI=int32(*_u16(a,uint32(cz)+uint32(_consts[167])))
eg=GI+int32(uint32(bg)>>16)
hK=base.I32_extend16_s(eg)
GJ= *_i32(a,uint32(d)+212)
if hK<GJ{bj=av
goto y
}
GK= *_i32(a,uint32(d)+216)
if GK<hK{bj=av
goto y
}
GL=int32(*_u16(a,uint32(cz)+uint32(_consts[168])))
hL=GL+bg
hM=base.I32_extend16_s(hL)
GM= *_i32(a,uint32(d)+220)
if hM<GM{bj=av
goto y
}
GN= *_i32(a,uint32(d)+224)
if GN<hM{bj=av
goto y
}
pI=3
GO=eg<<(uint(pI)%32)
*_u16(a,uint32(d)+106)=uint16(GO)
GP=hL<<(uint(pI)%32)
*_u16(a,uint32(d)+104)=uint16(GP)
GQ= *_i32(a,uint32(l0)+uint32(_consts[40]))
pJ= *_i32(a,uint32(GQ)+36)
GR= *_i32(a,uint32(d)+104)
*_i32(a,uint32(d)+16)=GR
pK=d+16
an=0
pL=int32(*_u16(a,uint32(pK)))
if pL&7!=0{ae=an
goto g
}
pM=int32(*_u16(a,uint32(pK)+2))
if pM&7!=0{ae=an
goto g
}
pN=5
pO=W<<(uint(pN)%32)
pP=base.I32_extend16_s(pL)
pQ=pO+pP
GS= *_i32(a,uint32(l2)+uint32(_consts[148]))
pR=GS<<(uint(pN)%32)
if pQ<pR{ae=an
goto g
}
pS=5
pT=ac<<(uint(pS)%32)
pU=base.I32_extend16_s(pM)
pV=pT+pU
pW= *_i32(a,uint32(l2)+uint32(_consts[149]))
pX=pW<<(uint(pS)%32)
if pV<pX{ae=an
goto g
}
GT=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
pY=GT<<3+pO+pP
GU= *_i32(a,uint32(l2)+uint32(_consts[150]))
if GU<<5<pY{ae=an
goto g
}
GV=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
pZ=GV<<3+pT+pU
p0= *_i32(a,uint32(l2)+uint32(_consts[151]))
if p0<<5<pZ{ae=an
goto g
}
GW=int32(*_u8(a,uint32(C)+12))
if GW!=1{goto ai
}
GX= *_i32(a,uint32(l0)+uint32(_consts[40]))
GY=int32(*_u8(a,uint32(GX)+77))
if GY!=0{goto ai
}
p1=int32(1)<<(uint(c)%32)
if p1&65539==0{goto bX
}
GZ= *_i32(a,uint32(C)+1356)
if GZ==0{goto bX
}
if pV<pX+32{ae=an
goto g
}
bX:if p1&131077==0{goto ai
}
G1= *_i32(a,uint32(C)+1360)
if G1==0{goto ai
}
if pQ<pR+32{ae=an
goto g
}
ai:hN=W>>(uint(pJ)%32)
p2=int32(4)<<(uint(pJ)%32)
hO=base.I32_div_s(pY>>3-1,p2)
if hN<hO{ae=an
goto g
}
p3=1
p4=(pZ>>3-p3)>>6
hP=4
p5=(p0+(pW^-1))>>(uint(hP)%32)+p3
p6=ac>>(uint(hP)%32)-hP
if p6+hN*p5<=p4+hO*p5{ae=an
goto g
}
if 64<p2{goto gH
}
p7=5
gI:ae=base.B2i32(p4<p6+(hN-hO)*p7)
g:if ae==0{bj=av
goto y
}
p8= *_i32(a,uint32(d)+176)
G2= *_i32(a,uint32(p8))
G3= *_i32(a,uint32(p8)+16)
p9= *_i32(a,uint32(d)+172)
G4= *_i32(a,uint32(p9))
qa= *_i32(a,uint32(p9)+16)
G5= *_i32(a,uint32(d)+168)
G6= *_i32(a,uint32(G5))
G7=m.T0[G6].(func(*base.Module,int32,int32,int32,int32)int32)(m,G2,G3,G4+qa*hM+hK,qa)
a=m.M
G8=m.ExcPending
if G8!=0{goto a
}
qb=d+104
qc=d+308
qd= *_i32(a,uint32(l2)+uint32(_consts[152]))
G9=m.G0
qe=16
cA=G9-qe
m.G0=cA
Ha=int32(*_u16(a,uint32(qb)))
Hb=int32(*_u16(a,uint32(qc)))
Hc=Ha-Hb
*_u16(a,uint32(cA)+12)=uint16(Hc)
Hd=int32(*_u16(a,uint32(qb)+2))
He=int32(*_u16(a,uint32(qc)+2))
Hf=Hd-He
*_u16(a,uint32(cA)+14)=uint16(Hf)
Hg=Fn29264(m,cA+12,qd,qd+262152)
a=m.M
m.G0=cA+qe
qf=G7+(Hg*108- -64)>>7
if av<=qf{bj=av
goto y
}
*_i32(a,uint32(d)+156)=hL&65535|eg<<16
bj=qf
y:av=bj
cz=cz+4
pH=eg
goto gG
gn:oU=0
*_i32(a,uint32(d)+316)=oU
hx=oU
goto gp
gq:oW=0
*_i32(a,uint32(d)+312)=oW
oX=oW
goto gr
gs:ec=hx
goto gt
gu:FL= *_i32(a,uint32(l0)+uint32(_consts[40]))
hy= *_i32(a,uint32(FL)+32)
oY=65504
FM= *_i32(a,uint32(l2)+uint32(_consts[148]))
if W-hy<FM{goto gJ
}
hz=hy*oY&oY
gK: *_i32(a,uint32(d)+308)=hz
oZ=hz
goto gv
gJ:hz= -134217728-hy<<21
goto gK
gw:hA=o0
goto gx
I:hD=hB
goto bV
gy:FN= *_i32(a,uint32(hC<<2)+uint32(_consts[169]))
if hA<FN{goto I
}
goto gz
gA:F5= *_i32(a,uint32(l0)+uint32(_consts[170]))
if F5!=0{goto gC
}
goto gB
gD:F8= *_i32(a,uint32(l0)+uint32(_consts[171]))
F9= *_i32(a,uint32(d)+160)
*_i32(a,uint32(d)+12)=F9
o9=0
Ga=Fn29272(m,d+12,d+164,F8,o9,d+156,d+104,o9)
a=m.M
Gb=m.ExcPending
if Gb!=0{goto a
}
hQ=Ga
ei=bL
goto aI
gE:py=6
goto gF
gH:p7=6
goto gI
f4:qG=6
goto f5
f6:qI=1
Fn29655(m,d4,C,W,ac,0,c,qI,qI)
a=m.M
HE=m.ExcPending
if HE!=0{goto a
}
qJ=2
Fn29655(m,d4,C,W,ac,0,c,qJ,qJ)
a=m.M
HF=m.ExcPending
if HF!=0{goto a
}
goto f7
f8:qQ=qO
goto f9
ga:YG= *_i64(a,uint32(d)+72)
HP= *_i32(a,uint32(d)+64)
qS=HP
CU=YG
goto gb
f2:HX= *_i32(a,uint32(cD)+16)
*_i32(a,uint32(cE)+16)=HX
YL= *_i64(a,uint32(cD)+8)
*_i64(a,uint32(cE)+8)=YL
YM= *_i64(a,uint32(cD))
*_i64(a,uint32(cE))=YM
cD=cD+20
cE=cE+1336
hU=hU-1
goto f1
f3:HY= *_i32(a,uint32(d5)+3)
HZ= *_i32(a,uint32(d5))
H0=int32(*_u8(a,uint32(d)+96))
YN= *_i64(a,uint32(d)+88)
YO= *_i64(a,uint32(d)+72)
*_i32(a,uint32(r)+8)=ek
hV=0
*_u8(a,uint32(r)+24)=uint8(hV)
*_i32(a,uint32(r)+20)=196611
H1=int32(*_u16(a,uint32(r)+155))
H2=H1|128
*_u16(a,uint32(r)+155)=uint16(H2)
*_i32(a,uint32(d)+56)=HZ
*_i32(a,uint32(d)+59)=HY
H3= *_i32(a,uint32(d)+68)
H4= *_i32(a,uint32(d)+64)
base.MemoryFill(m,r+82,hV,int32(50))
YP=int64(*_u8(a,uint32(r)+133))
CW=YP*72340172838076673
*_i64(a,uint32(r)+134)=CW
*_i64(a,uint32(r)+142)=CW
qT=hV
CX=CV
qU=H3
qV=H0
qW=H4
CY=YO
CZ=YN
goto bP
dH: *_i32(a,uint32(l2)+uint32(_consts[48]))=1
goto dI
dJ:It= *_i32(a,uint32(l0)+uint32(_consts[40]))
Iu= *_i32(a,uint32(It)+72)
S=base.B2i32(Iu==8)
goto dK
aA:hW= -1
hX=qY
goto bw
dL:hY=b+3152
eq=0
gL:if eq!=36{hZ=b+52304+eq
*_i32(a,uint32(hZ))=hY
*_i32(a,uint32(hZ+8))=0
*_i32(a,uint32(hZ+4))=ap
hY=hY+ap*ep
eq=eq+12
goto gL
}
*_i32(a,uint32(b)+uint32(_consts[172]))=0
Iy= *_i32(a,uint32(l2)+252)
*_i32(a,uint32(b)+uint32(_consts[173]))=Iy
Iz= *_i32(a,uint32(l2)+268)
*_i32(a,uint32(b)+uint32(_consts[174]))=Iz
goto dM
dN:IE= *_i32(a,uint32(q7)+4)
IF= *_i32(a,uint32(q8)+4)
h0=base.B2i32(IE==IF)
goto dO
dP:ra= -196612
goto dQ
dR:D=28
goto dS
dT:rc=10
goto dU
dW:iq=h5
eu=0
gM:if eu!=32{goto gN
}
h3=h3+1
h4=h4+32
h5=h5- -64
goto dV
by:rd=0
h8= *_i32(a,uint32(l2)+uint32(_consts[119]))
h9= *_i32(a,uint32(l2)+uint32(_consts[120]))
re=int32(*_u8(a,uint32(l2)+uint32(_consts[126])))
ia=int32(*_u8(a,uint32(l2)+uint32(_consts[125])))
if re&ia&1!=0{goto gO
}
if(ia|re)&255==0{ig=rd
goto bY
}
if ia&1!=0{goto gP
}
ie=h8
gQ:IY=int32(*_u8(a,uint32(ie)+155))
if IY&128!=0{ig=rd
goto bY
}
rj=0
IZ=int32(*_i8(a,uint32(ie)+16))
if IZ<=rj{goto gR
}
rk=rj
gS:ig=rk
bY:rl=ig
gT:rm=l2+rl<<3
I0= *_i32(a,uint32(rm)+uint32(_consts[175]))
*_i32(a,uint32(b)+1144)=I0
ih= *_i32(a,uint32(rm)+uint32(_consts[176]))
I1=int32(*_u8(a,uint32(l0)+uint32(_consts[177])))
if I1!=2{et=ih
goto bZ
}
rn=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
ro=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
if uint32(rn)<uint32(ro){goto gU
}
rp=ro
gV:if base.B2i32(7<uint32(rp))==0{et=ih
goto bZ
}
aR= *_i32(a,uint32(l2)+uint32(_consts[119]))
aS= *_i32(a,uint32(l2)+uint32(_consts[120]))
rq=int32(*_u8(a,uint32(l2)+uint32(_consts[126])))
ii=int32(*_u8(a,uint32(l2)+uint32(_consts[125])))
if rq&ii&1!=0{goto gW
}
io=2
if(ii|rq)&255==0{aT=io
goto t
}
if ii&1!=0{goto gX
}
cJ=aR
gY:Ja=int32(*_u8(a,uint32(cJ)+155))
if Ja&128==0{goto gZ
}
g0:Jc=int32(*_i8(a,uint32(cJ)+17))
if Jc<=0{aT=io
goto t
}
Jd=Fn27150(m,cJ)
a=m.M
aT=Jd<<2
t:bO=aT
K:Je= *_i32(a,uint32(y+bO*12)+uint32(_consts[178]))
et=Je+ih
bZ:Jf= *_i32(a,uint32(l2)+uint32(_consts[179]))
ip=Jf+et
*_i32(a,uint32(b)+1148)=ip
Jg= *_i32(a,uint32(l2)+uint32(_consts[180]))
rI=Jg+et
Jh= *_i32(a,uint32(l2)+uint32(_consts[181]))
rJ=rI+Jh
*_i32(a,uint32(b)+1160)=rJ
Ji= *_i32(a,uint32(l2)+uint32(_consts[182]))
rK=Ji+rI
*_i32(a,uint32(b)+1172)=rK
if h7==0{goto bz
}
*_i32(a,uint32(b)+1168)=rK
*_i32(a,uint32(b)+1164)=rJ
*_i32(a,uint32(b)+1156)=ip
*_i32(a,uint32(b)+1152)=ip
goto bz
gO:ib=0
IU=int32(*_u8(a,uint32(h9)+155))
if IU&128==ib{goto g1
}
ic=ib
g2:IW=int32(*_u8(a,uint32(h8)+155))
if IW&128==0{goto g3
}
id=ib
g4:rf=1
rg=(id|ic)&rf
if ic&rf!=0{goto g5
}
rh=rg
g6:if id!=0{goto g7
}
ri=rg
g8:rl=ri
goto gT
g1:IV=int32(*_i8(a,uint32(h9)+16))
ic=base.B2i32(IV<=0)
goto g2
g3:IX=int32(*_i8(a,uint32(h8)+16))
id=base.B2i32(IX<=0)
goto g4
g5:rh=3
goto g6
g7:ri=rh
goto g8
gP:ie=h9
goto gQ
gR:rk=2
goto gS
gU:rp=rn
goto gV
b0:bO=2
goto K
gW:ij=0
I2=int32(*_u8(a,uint32(aS)+155))
if I2&128==ij{goto g9
}
es=ij
ha:I4=int32(*_u8(a,uint32(aR)+155))
if I4&128==0{goto hb
}
rs=ij
hc:if(es|rs)&1!=0{goto hd
}
il=int32(*_u8(a,uint32(aR)+16))
im=int32(*_u8(a,uint32(aS)+16))
ru=int32(*_i8(a,uint32(aR)+17))
in=int32(*_i8(a,uint32(aS)+17))
if 0<in{goto b1
}
if 0<ru{goto b1
}
rv=3
rw=255
if base.B2i32(uint32((im-5)&rw)<uint32(rv))^base.B2i32(uint32((il-8)&rw)<253)!=0{goto he
}
rx=1
hf:bO=rx
goto K
g9:I3=int32(*_i8(a,uint32(aS)+16))
es=base.B2i32(I3<=0)
goto ha
hb:I5=int32(*_i8(a,uint32(aR)+16))
rr=base.B2i32(I5<=0)
if es&rr!=0{goto b0
}
rs=rr
goto hc
hd:if es!=0{goto hg
}
ik=aS
hh:I6=int32(*_i8(a,uint32(ik)+17))
if I6<=0{goto b0
}
I7=Fn27150(m,ik)
a=m.M
rt=1
bO=I7<<(uint(rt)%32)|rt
goto K
hg:ik=aR
goto hh
b1:cI=0
I8=base.B2i32(in<=cI)
if base.B2i32(I8==cI)&base.B2i32(cI<ru)==cI{goto hi
}
rC=0
rD=Fn27150(m,aS)
a=m.M
rE=Fn27150(m,aR)
a=m.M
if rD|rE==rC{aT=rC
goto t
}
rF=2
if rD==0{aT=rF
goto t
}
if rE==0{aT=rF
goto t
}
rG=5
if base.B2i32(im==rG)^base.B2i32(il!=rG)!=0{goto hj
}
rH=3
hk:bO=rH
goto K
he:rx=rv
goto hf
hi:if in<=cI{goto hl
}
ry=aS
hm:I9=Fn27150(m,ry)
a=m.M
if I9==0{aT=1
goto t
}
rz=3
rA=255
if base.B2i32(uint32((im-5)&rA)<uint32(rz))^base.B2i32(uint32((il-8)&rA)<253)!=0{goto hn
}
rB=rz
ho:bO=rB
goto K
hl:ry=aR
goto hm
hn:rB=4
goto ho
hj:rH=4
goto hk
gX:cJ=aS
goto gY
gZ:Jb=int32(*_i8(a,uint32(cJ)+16))
if Jb<=0{aT=io
goto t
}
goto g0
gN: *_i64(a,uint32(iq))=9223372036854775807
*_i32(a,uint32(eu+h4))= -1
iq=iq+8
eu=eu+4
goto gM
dY: *_i32(a,uint32(l2+ev))= -1
ev=ev+132
goto dX
dZ:Jl= *_i32(a,uint32(l2)+uint32(_consts[48]))
Fn29630(m,l0,l2,1,b+1176,b+536,c,0,Jl,b+3137)
a=m.M
Jm=m.ExcPending
if Jm!=0{goto a
}
goto d0
d1:Jq= *_i32(a,uint32(l0)+uint32(_consts[75]))
is=1
ew=0
hp:if ew==28{eF=B
goto ev
}
it=1
*_i32(a,uint32(ew+(b+2908)))=Jq&(it<<(uint(is-it)%32))
is=is+it
ew=ew+4
goto hp
d2:cM=1
Jv=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if Jv&cM!=0{ex=cM
ey=cM
goto d3
}
bS=cM
bT=cM
eB=0
iC=B
goto bE
d4:bo=0
rP=15
bQ=ag&rP
bR=X&rP
switch c-6{case 0,1,2:goto hq
case 3:goto hr
case 4:goto hs
case 5:goto ht
case 6:goto hu
default:E=bo
}
c:ez=E
goto ed
hq:JJ= *_i32(a,uint32(bR<<2&48|bQ&12)+uint32(_consts[183]))
JK=int32(*_u8(a,uint32(aV+JJ)))
E=JK
goto c
hr:if(X|ag)&15==0{goto hv
}
if bR!=0{goto b2
}
if bQ==0{goto b2
}
JG=int32(*_u8(a,uint32(l2)+uint32(_consts[184])))
E=JG
goto c
hs:if(X|ag)&15==0{goto hw
}
if bR!=0{E=bo
goto c
}
if bQ==0{E=bo
goto c
}
JE=int32(*_u8(a,uint32(l2)+uint32(_consts[185])))
E=JE
goto c
ht:if(X|ag)&15==0{goto hx
}
if bR==0{E=bo
goto c
}
if bQ!=0{E=bo
goto c
}
JC=int32(*_u8(a,uint32(l2)+uint32(_consts[186])))
E=JC
goto c
hu:JA=int32(*_u8(a,uint32(l2)+uint32(_consts[187])))
E=JA
goto c
hx:JB=int32(*_u8(a,uint32(l2)+uint32(_consts[188])))
E=JB
goto c
hw:JD=int32(*_u8(a,uint32(l2)+uint32(_consts[189])))
E=JD
goto c
hv:JF=int32(*_u8(a,uint32(l2)+uint32(_consts[190])))
E=JF
goto c
b2:if bR==0{goto hy
}
if bQ==0{JH=int32(*_u8(a,uint32(l2)+uint32(_consts[191])))
E=JH
goto c
}
hy:if bR==0{E=bo
goto c
}
if bQ==0{E=bo
goto c
}
JI=int32(*_u8(a,uint32(l2)+uint32(_consts[192])))
E=JI
goto c
d5:iz=2
rX=1
JS=int32(*_u8(a,uint32(aV+iy<<4+rR<<(uint(iz)%32)+int32(uint32(X)>>(uint(rX)%32))&iz+int32(uint32(ag)>>(uint(iz)%32))&rX)+41))
aw=JS
goto k
d6:JR=int32(*_u8(a,uint32(aV+iy<<2+rR)+25))
aw=JR
goto k
d7:JQ=int32(*_u8(a,uint32(aV+iw&4+int32(uint32(ix)>>3))+17))
aw=JQ
goto k
d8:rW=1
JP=int32(*_u8(a,uint32(aV+rS<<(uint(rW)%32)+rT&rW+iw&4)+9))
aw=JP
goto k
d9:JO=int32(*_u8(a,uint32(aV+iy)+5))
aw=JO
goto k
ea:if ix!=0{goto hz
}
rV=3
hA:JN=int32(*_u8(a,uint32(aV+rV)))
aw=JN
goto k
eb:if X&31!=0{goto hB
}
rU=1
hC:JM=int32(*_u8(a,uint32(aV+rU)))
aw=JM
goto k
ec:JL=int32(*_u8(a,uint32(l2)+uint32(_consts[187])))
aw=JL
goto k
hB:rU=2
goto hC
hz:rV=4
goto hA
ee:rY=0
goto ef
eg:rZ=0
goto eh
bD:bS=iB
bT=iA
eB=1
iC=eA
goto bE
ei:iF=1
iG=0
iH=r3
goto bG
ej:JY= *_i32(a,uint32(l2)+uint32(_consts[80]))
if JY!=0{goto el
}
goto ek
em:J2=int32(*_u8(a,uint32(l2)+uint32(_consts[86])))
if J2!=1{iD=bS
goto eo
}
goto en
ep:J4=int32(*_u8(a,uint32(l2)+uint32(_consts[193])))
if J4!=1{ax=iD
bU=bT
goto aa
}
goto eq
er:r7=100
goto es
et:r9=1
goto eu
ex:Kl= *_i32(a,uint32(iI))
if Kl!=0{goto hD
}
hE:iI=iI+4
cN=cN+1
goto ew
hD:Fn29630(m,l0,l2,cN-3056,O,sb,c,eF,eG,b+80+cN)
a=m.M
Km=m.ExcPending
if Km!=0{goto a
}
goto hE
ey:se=sc
goto ez
eA:Kq= *_i32(a,uint32(l0+bm<<2)+uint32(_consts[73]))
if Kq&32!=0{sf=0
goto eC
}
goto eB
hF:aW=0
if iL==aW{goto hG
}
bV=2
cO=1
eK= *_i32(a,uint32(l2)+uint32(_consts[119]))
if eK==0{az=aW
aX=cO
aA=bV
goto q
}
eL= *_i32(a,uint32(l2)+uint32(_consts[120]))
if eL==0{az=aW
aX=cO
aA=bV
goto q
}
KB=int32(*_u8(a,uint32(eK)+155))
if KB&128==0{goto hH
}
hI:KD=int32(*_u8(a,uint32(eL)+155))
if KD&128==0{goto hJ
}
hK:sh= *_i32(a,uint32(eK)+20)
KF= *_i32(a,uint32(eL)+20)
if sh!=KF{az=aW
aX=cO
aA=bV
goto q
}
si=int32(uint32(sh)>>16)
if iL==1{goto hL
}
sk=base.B2i32(si==1)
hM:KG= *_i32(a,uint32(l0)+uint32(_consts[194]))
KH=int32(*_u8(a,uint32(c)+uint32(_consts[195])))
iM=sk
iN=(KG+int32(uint32(X+ag)>>(uint(KH)%32)))&1|base.B2i32(4294967294<=uint32(bm-3))
b3:az=iM
aX=cO
aA=iN
goto q
eD:iL= *_i32(a,uint32(l0)+uint32(_consts[196]))
Kz= *_i32(a,uint32(l0)+uint32(_consts[99]))
if Kz!=0{goto hF
}
az=0
aX=iL
aA=B
goto q
hG:az=aW
aX=cF
aA=1
goto q
hH:KC=int32(*_i8(a,uint32(eK)+16))
if KC<=0{iM=aW
iN=bV
goto b3
}
goto hI
hJ:KE=int32(*_i8(a,uint32(eL)+16))
if KE<=0{iM=aW
iN=bV
goto b3
}
goto hK
hL:sj=0
if si==sj{sk=sj
goto hM
}
az=aW
aX=cO
aA=bV
goto q
eE:sm=sl
goto eF
eG:iO=sn
goto eH
eI:sp=2
goto eJ
b4:cS= *_i32(a,uint32(l2)+uint32(_consts[197]))
sP=288
sQ= *_i32(a,uint32(l2)+244)
sR= *_i32(a,uint32(l2)+248)
Ld= *_i32(a,uint32(l2)+uint32(_consts[154]))
Le= *_i32(a,uint32(Ld)+140)
Lf=int32(*_u8(a,uint32(l2)+357))
Lg=int32(*_u8(a,uint32(l2)+356))
sS= *_i32(a,uint32(l2)+uint32(_consts[82]))
if sS==0{iU=1
goto b5
}
sT=0
Lh=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if Lh==sT{iU=sT
goto b5
}
Li= *_i32(a,uint32(l0+bm<<2)+uint32(_consts[73]))
iU=int32(uint32(Li)>>6)&1
b5: *_i32(a,uint32(l2)+uint32(_consts[198]))=iU
Lj= *_i32(a,uint32(l0)+uint32(_consts[81]))
if Lj!=1{goto i
}
if sS==0{goto i
}
Lk= *_i32(a,uint32(l2)+uint32(_consts[48]))
if Lk!=0{goto i
}
Ll= *_i32(a,uint32(l2)+uint32(_consts[49]))
if Ll!=0{goto i
}
Lm= *_i32(a,uint32(l0)+uint32(_consts[40]))
Ln=int32(*_u8(a,uint32(Lm)+28))
if uint32(Ln)<=uint32(c){goto i
}
Lo= *_i32(a,uint32(b)+2908)
if Lo==0{goto i
}
Lp= *_i32(a,uint32(b)+604)
Lq= *_i32(a,uint32(l0)+uint32(_consts[61]))
if Lp!=Lq{goto i
}
Lr= *_i32(a,uint32(b)+608)
Ls= *_i32(a,uint32(l0)+uint32(_consts[62]))
if Lr!=Ls{goto i
}
Lt= *_i32(a,uint32(l2)+24)
Lu= *_i32(a,uint32(l2)+40)
Lv= *_i32(a,uint32(b)+596)
Lw= *_i32(a,uint32(b)+612)
Lx= *_i32(a,uint32(l0))
Ly= *_i32(a,uint32(Lx+c*56)+uint32(_consts[113]))
Lz=m.T0[Ly].(func(*base.Module,int32,int32,int32,int32)int32)(m,Lt,Lu,Lv,Lw)
a=m.M
LA=m.ExcPending
if LA!=0{goto a
}
if Lz!=0{goto i
}
*_i32(a,uint32(l2)+uint32(_consts[198]))=1
i:if 10<cS{goto hN
}
sU=10
hO:sV=10
sW= *_i32(a,uint32(l2)+uint32(_consts[199]))
*_i32(a,uint32(l2)+uint32(_consts[200]))=sW
if sW==0{goto aJ
}
LB= *_i32(a,uint32(l0)+uint32(_consts[40]))
sX=int32(*_u8(a,uint32(LB)+28))
if base.B2i32(sX==15)&base.B2i32(uint32(c)<=11)==0{goto hP
}
hQ: *_i32(a,uint32(l2)+uint32(_consts[200]))=0
aJ:if cS<11{goto hR
}
sY=21-cS
hS:eS=2
sZ=7
s0=4096
iV=1
*_i64(a,uint32(l2)+uint32(_consts[201]))=9223372036854775807
s1=c*676
s2=l2+12304
iW=l2+151348
s3=l2+6520
eT=l2+4664
iX=l2+12536
iY=l2+12600
s4=rb+bm<<4
iZ=c<<(uint(eS)%32)+24791040
eU=l0+bm<<(uint(eS)%32)
s5=b+1592
s6=b+1976
eV=b+233
s7=b+1080
s8=b+53208
s9=b+1688
ta=b+1912
LC=base.B2i32(uint32(c)<9)
w=0
g=cF
Y=255
h=Ir
e=B
o= -1
hT:if w==sf+D{goto L
}
LD=int32(*_u8(a,uint32(l0)+uint32(_consts[202])))
if LD!=1{goto z
}
if w!=D{goto z
}
bW= -1
i0=aq
i1=0
hU:if i1!=4{goto hV
}
switch c-6{case 0:goto hW
default:case 3:goto hX
case 6:goto hY
case 9:goto hZ
}
z:if w!=0{goto u
}
LE= *_i32(a,uint32(l2)+uint32(_consts[48]))
if LE!=0{goto u
}
LF= *_i32(a,uint32(l0)+uint32(_consts[81]))
if LF!=1{goto aK
}
LG= *_i32(a,uint32(b)+2920)
if LG==0{goto aK
}
LH=int32(*_u8(a,uint32(l2)+uint32(_consts[83])))
if LH==1{goto h0
}
h1:LJ=int32(*_u8(a,uint32(l2)+uint32(_consts[86])))
if LJ!=1{goto aK
}
LK=1
*_u8(a,uint32(l2)+uint32(_consts[92]))=uint8(LK)
aK:LL= *_i32(a,uint32(b)+2908)
if LL==0{goto u
}
i2= *_i32(a,uint32(l2)+uint32(_consts[203]))
if i2==2147483647{goto u
}
td= *_i32(a,uint32(l2)+uint32(_consts[204]))
if td!=2147483647{goto h2
}
i3=i2
h3:tn= *_i32(a,uint32(l0)+uint32(_consts[61]))
LM= *_i32(a,uint32(l0)+uint32(_consts[62]))
aY= *_i32(a,uint32(l2)+uint32(_consts[82]))
eZ= *_i32(a,uint32(l2)+uint32(_consts[49]))
i4= *_i32(a,uint32(l0)+uint32(_consts[40]))
LN= *_i32(a,uint32(i4)+100)
LO= *_i32(a,uint32(i4)+96)
LP=int32(*_u8(a,uint32(i4)+28))
if c!=LP{goto b6
}
LQ= *_i32(a,uint32(l2)+uint32(_consts[205]))
if LQ!=0{goto b6
}
LR=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if LR==2{goto h4
}
h5:LS=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if LS!=2{goto u
}
tw=base.B2i32(2<aY)
h6: *_u8(a,uint32(l2)+uint32(_consts[92]))=uint8(tw)
u:Mi= *_i32(a,uint32(l2)+uint32(_consts[41]))
cY= *_i32(a,uint32(Mi))
e6=base.B2i32(uint32(w)<uint32(D))
if e6==0{goto h7
}
tF=0
Mr= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Mr!=0{jd=tF
goto b7
}
Ms= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Ms<=0{jd=tF
goto b7
}
Mt=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jd=base.B2i32(Mt==1)
b7:if jd!=0{goto h8
}
tG=25571536
h9:tH=w<<1+tG
Mu=int32(*_u8(a,uint32(tH)))
Mv=int32(*_u8(a,uint32(tH)+1))
z=Mu
F=Mv
bu=255
q=Y
aL:uc=0
M2= *_i32(a,uint32(l0)+uint32(_consts[56]))
if M2!=0{jn=uc
goto b8
}
M3= *_i32(a,uint32(l0)+uint32(_consts[57]))
if M3<=0{jn=uc
goto b8
}
M4=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jn=base.B2i32(M4==1)
b8:if jn==0{goto b9
}
M5= *_i32(a,uint32(l0)+uint32(_consts[206]))
if M5==0{goto b9
}
if F&255!=15{i=g
j=q
k=h
l=e
n=o
goto b
}
if z&255!=7{i=g
j=q
k=h
l=e
n=o
goto b
}
b9:M6= *_i32(a,uint32(l0)+uint32(_consts[207]))
if M6==0{goto M
}
M7= *_i32(a,uint32(l0)+uint32(_consts[208]))
if M7==0{goto M
}
if 6<uint32(c){goto M
}
M8= *_i32(a,uint32(l2)+uint32(_consts[82]))
if uint32(M8)<3{goto M
}
M9= *_i32(a,uint32(l2)+uint32(_consts[200]))
if M9!=0{goto M
}
if z&255!=1{i=g
j=q
k=h
l=e
n=o
goto b
}
if F&255==16{i=g
j=q
k=h
l=e
n=o
goto b
}
M:ud=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if ud==0{goto ca
}
Na=int32(*_u8(a,uint32(eU)+uint32(_consts[73])))
if Na&64==0{goto ca
}
if F&255!=15{i=g
j=q
k=h
l=e
n=o
goto b
}
if z&255!=1{i=g
j=q
k=h
l=e
n=o
goto b
}
ca:aC=base.I32_extend8_s(z)
T=aC<<2
Nb= *_i32(a,uint32(h1+T))
if Nb==0{i=g
j=q
k=h
l=e
n=o
goto b
}
bv=0
Nc= *_i32(a,uint32(l0))
Nd= *_i32(a,uint32(Nc)+uint32(_consts[67]))
if Nd==bv{goto ia
}
c7=1
Ne= *_i32(a,uint32(l0)+uint32(_consts[68]))
if Ne<=0{bw=c7
a0=bv
goto A
}
switch z&255-1{case 0:goto ib
default:bw=c7
a0=bv
case 3:goto ic
case 6:goto id
}
A:if ud==0{goto cb
}
Nj=int32(*_u8(a,uint32(eU)+uint32(_consts[73])))
if Nj&32==0{goto cb
}
Nk=int32(*_u16(a,uint32(s4)+14))
if Nk==aC&65535{ah=F
a1=z
goto v
}
i=g
j=q
k=h
l=e
n=o
b:w=w+1
g=i
Y=j
h=k
e=l
o=n
goto hT
eK: *_i64(a,uint32(b)+uint32(_consts[104]))=0
eM=0
ie:if D<<1!=eM{K0=int32(*_i8(a,uint32(eM)+uint32(_consts[209])))
K1=1
*_u8(a,uint32(K0+(b+52352)))=uint8(K1)
eM=eM+2
goto ie
}
cQ=1
iQ=b+2780
ig:if cQ==8{goto b4
}
KR=int32(*_u8(a,uint32(b+52352+cQ)))
if KR!=1{goto cc
}
KS=255
*_u8(a,uint32(b)+uint32(_consts[210]))=uint8(KS)
*_u8(a,uint32(b)+uint32(_consts[211]))=uint8(cQ)
KT=Fn29628(m,b+53008)
a=m.M
sr=l2+12600+KT<<1
KU=int32(*_i8(a,uint32(b)+uint32(_consts[210])))
if 0<KU{goto ih
}
sx=sr
ii:eN=int32(*_i16(a,uint32(sx)))
iR=iQ
bp=13
ij:if bp==17{goto cc
}
sy=(bp-17)&255
if uint32(sy)<=7{goto ik
}
sz=eN&7
if bp==16{goto il
}
sA=3
sB=int32(uint32(eN)>>(uint(sA)%32))&1
sC= *_i32(a,uint32(y+sz<<(uint(sA)%32))+uint32(_consts[212]))
if bp==15{goto im
}
KY= *_i32(a,uint32(y+int32(uint32(eN)>>1)&120+base.B2i32(bp!=13)<<2)+uint32(_consts[213]))
KZ= *_i32(a,uint32(y+sB<<3)+uint32(_consts[214]))
eO=KY+(KZ+sC)
aM: *_i32(a,uint32(iR))=eO
iR=iR+32
bp=bp+1
goto ij
cc:cQ=cQ+1
iQ=iQ+4
goto ig
ih:ss=int32(*_u16(a,uint32(sr)))
st=7
su=4
sv=ss&st
if uint32(su)<=uint32(sv){goto in
}
sw=sv
io:sx=int32(uint32(ss)>>5)&st*10+sw<<1+25571840
goto ii
in:sw=su
goto io
ik:KV= *_i32(a,uint32(y+eN<<5+sy<<2)+uint32(_consts[215]))
eO=KV
goto aM
il:KW= *_i32(a,uint32(y+sz<<3)+uint32(_consts[216]))
eO=KW
goto aM
im:KX= *_i32(a,uint32(y+sB<<3)+uint32(_consts[217]))
eO=KX+sC
goto aM
eM:cR=1
iS=b+2780
ip:if cR==8{goto b4
}
K2=int32(*_u8(a,uint32(b+52352+cR)))
if K2!=1{goto cd
}
K3=255
*_u8(a,uint32(b)+uint32(_consts[210]))=uint8(K3)
*_u8(a,uint32(b)+uint32(_consts[211]))=uint8(cR)
K4=Fn29628(m,b+53008)
a=m.M
sD=l2+12600+K4<<1
K5=int32(*_i8(a,uint32(b)+uint32(_consts[210])))
if 0<K5{goto iq
}
sJ=sD
ir:eQ=int32(*_i16(a,uint32(sJ)))
iT=iS
bq=13
is:if bq==17{goto cd
}
sK=(bq-17)&255
if uint32(sK)<=7{goto it
}
sL=eQ&7
if bq==16{goto iu
}
sM=3
sN=int32(uint32(eQ)>>(uint(sM)%32))&1
sO= *_i32(a,uint32(y+sL<<(uint(sM)%32))+uint32(_consts[212]))
if bq==15{goto iv
}
K9= *_i32(a,uint32(y+int32(uint32(eQ)>>1)&120+base.B2i32(bq!=13)<<2)+uint32(_consts[213]))
La= *_i32(a,uint32(y+sN<<3)+uint32(_consts[214]))
eR=K9+(La+sO)
aN: *_i32(a,uint32(iT))=eR
iT=iT+32
bq=bq+1
goto is
cd:cR=cR+1
iS=iS+4
goto ip
iq:sE=int32(*_u16(a,uint32(sD)))
sF=7
sG=4
sH=sE&sF
if uint32(sG)<=uint32(sH){goto iw
}
sI=sH
ix:sJ=int32(uint32(sE)>>5)&sF*10+sI<<1+25571840
goto ir
iw:sI=sG
goto ix
it:K6= *_i32(a,uint32(y+eQ<<5+sK<<2)+uint32(_consts[215]))
eR=K6
goto aN
iu:K7= *_i32(a,uint32(y+sL<<3)+uint32(_consts[216]))
eR=K7
goto aN
iv:K8= *_i32(a,uint32(y+sN<<3)+uint32(_consts[217]))
eR=K8+sO
goto aN
hN:sU=cS
goto hO
hP:if 8<uint32(c){goto aJ
}
if sX&255!=12{goto aJ
}
goto hQ
hR:sY=11
goto hS
aO:zK=int32(*_u8(a,uint32(b)+84))
*_u8(a,uint32(p)+2)=uint8(zK)
Ua=int32(*_u8(a,uint32(b)+96))
*_u8(a,uint32(p)+24)=uint8(Ua)
base.MemoryCopy(m,p+28,h6,int32(36))
Ub= *_i32(a,uint32(b)+136)
Uc= *_i32(a,uint32(b)+92)
*_i32(a,uint32(p)+20)=Uc
*_u8(a,uint32(p)+25)=uint8(Ub)
zL=int32(*_u8(a,uint32(b)+85))
*_u8(a,uint32(p)+133)=uint8(zL)
zM=int32(*_i8(a,uint32(b)+87))
*_u8(a,uint32(p)+16)=uint8(zM)
Dr=base.I64_extend_i32_u(zL)&255*72340172838076673
*_i64(a,uint32(p)+134)=Dr
*_i64(a,uint32(p)+142)=Dr
zN=s6+zK<<5
Ud= *_i32(a,uint32(zN+zM<<2))
*_i32(a,uint32(p)+8)=Ud
cd=0
*_i32(a,uint32(p)+12)=cd
kZ=int32(*_i8(a,uint32(b)+88))
if cd<kZ{goto iy
}
iz:zO=0
*_u16(a,uint32(p)+76)=uint16(zO)
*_u8(a,uint32(p)+79)=uint8(zO)
Uf= *_i32(a,uint32(l0)+uint32(_consts[81]))
if Uf!=1{du=cd
goto aj
}
if 6<uint32(c){du=cd
goto aj
}
Ug= *_i32(a,uint32(l2)+uint32(_consts[82]))
if Ug==0{du=cd
goto aj
}
ZO= *_i64(a,uint32(b)+264)
ZP=int64(*_u8(a,uint32(c)+uint32(_consts[87])))
ZQ=int64(*_u8(a,uint32(c)+uint32(_consts[88])))
zP= *_i32(a,uint32(l0)+uint32(_consts[208]))
if zP!=0{goto iA
}
zQ=100000
iB:if uint32(base.I32_wrap_i64(ZO>>(uint(ZP+ZQ)%64)))<=uint32(zQ){du=cd
goto aj
}
Uh= *_i32(a,uint32(l2)+uint32(_consts[49]))
if zP!=0{goto iC
}
zR=200
iD:du=base.B2i32(uint32(zR)<uint32(Uh))
aj:k0=0
Ui=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if Ui==k0{gb=k0
goto ce
}
Uj=int32(*_u8(a,uint32(eU)+uint32(_consts[73])))
if Uj&32==0{gb=k0
goto ce
}
Uk=int32(*_u16(a,uint32(s4)+14))
gb=base.B2i32(Uk!=0)
ce: *_i32(a,uint32(b)+uint32(_consts[218]))= -1
Ul= *_i32(a,uint32(l2)+uint32(_consts[48]))
if Ul!=0{goto aP
}
if gb!=0{goto aP
}
k1= *_i32(a,uint32(b)+1144)
gc=b+56
zS=b+3148
zT=80
aj=b+zT
Um=m.G0
u=Um-zT
m.G0=u
Un= *_i32(a,uint32(l2)+uint32(_consts[41]))
Z= *_i32(a,uint32(Un))
Uo=int32(*_u16(a,uint32(Z)+155))
ce= *_i32(a,uint32(l0)+uint32(_consts[81]))
Up= *_i32(a,uint32(l0)+uint32(_consts[97]))
Uq= *_i32(a,uint32(l0)+uint32(_consts[219]))
Ur= *_i32(a,uint32(l0)+uint32(_consts[40]))
zU= *_i32(a,uint32(Ur)+72)
switch zU-8{case 0:k2=25073424
goto aQ
default:zY=65535
case 2:goto iE
case 4:goto iF
}
iG:k4=base.I32_extend16_s(zY)
switch zU-8{case 0:goto iH
default:z0= -1
case 2:goto iI
case 4:goto iJ
}
iK:a5=z0
cf:Ds=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
gd= *_i32(a,uint32(l0)+uint32(_consts[220]))
Ut= *_i32(a,uint32(l0)+uint32(_consts[68]))
if Ut<=0{cf=gd
goto aR
}
Uu=int32(*_u8(a,uint32(aj)+7))
if Uu==4{cf=gd
goto aR
}
z1= *_i32(a,uint32(l0)+uint32(_consts[221]))
if z1<=0{cf=gd
goto aR
}
Uv= *_i32(a,uint32(l0)+uint32(_consts[222]))
Uw= *_i32(a,uint32(Uv+z1*13568)+uint32(_consts[223]))
if Uw!=0{goto iL
}
z2=0
iM:cf=z2
aR:Ux= *_i32(a,uint32(l0))
Uy= *_i32(a,uint32(Ux)+uint32(_consts[67]))
if Uy==0{goto iN
}
iO:dv=150
ge=0
cg:gN=(base.I64_extend_i32_u(a5+k1)*Ds+256)>>9
dw= *_i32(a,uint32(l2)+uint32(_consts[49]))
if uint32(dw)<uint32(dv){goto iP
}
Ae=1
Af=0
UG= *_i32(a,uint32(l0)+uint32(_consts[224]))
if UG==Af{k7=dt
gO=gN
gf=cf
k8=a5
k9=Ae
gg=Af
goto ch
}
UH= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 3<=uint32(UH){goto iQ
}
Ag=0
iR:k7=dt
gO=gN
gf=Ag
k8=a5
k9=Ae
gg=0
ch:UI=int32(*_u8(a,uint32(aU)+32))
if UI==0{goto ci
}
UJ=int32(*_u8(a,uint32(aj)+10))
if UJ==0{goto ci
}
Ah= *_i32(a,uint32(l0)+uint32(_consts[225]))
if Ah==1{goto iS
}
iT:if Ah!=2{goto iU
}
Ai=0
iV:la=Ai
cj:Dt= *_i64(a,uint32(aU)+16)
if gg!=0{goto ck
}
if Dt==9223372036854775807{goto ck
}
if k7!=0{goto N
}
if la==0{goto N
}
UL=int32(*_u8(a,uint32(l0)+uint32(_consts[226])))
if uint32(UL)<uint32(c){goto N
}
ck:if ce==1{goto iW
}
Du=gO
iX:if Dt<Du{goto N
}
Aj=Uo&7
UM=0
*_u16(a,uint32(u)+36)=uint16(UM)
*_i32(a,uint32(u)+32)= -1
*_i32(a,uint32(u)+16)=l2
*_i32(a,uint32(u)+12)=l0
UN= *_i32(a,uint32(l0)+uint32(_consts[81]))
if UN!=1{goto m
}
UO= *_i32(a,uint32(l0)+uint32(_consts[227]))
if UO<11{goto m
}
UP= *_i32(a,uint32(l0)+uint32(_consts[208]))
if UP==0{goto m
}
UQ= *_i32(a,uint32(l0)+uint32(_consts[132]))
if UQ<=2{goto iY
}
iZ:UU=1
*_u8(a,uint32(u)+37)=uint8(UU)
m:Ak=c*676
gh=int32(*_u8(a,uint32(c)+uint32(_consts[228])))
UV=int32(*_u8(a,uint32(l2)+uint32(_consts[102])))
Al=int32(*_u8(a,uint32(UV)+uint32(_consts[229])))
if uint32(gh)<uint32(Al){goto i0
}
lb=Al
i1:if 2<=uint32(lb){goto i2
}
dy=lb
i3:if ce!=1{lc=dy
goto cl
}
UW= *_i32(a,uint32(l0)+uint32(_consts[208]))
if UW==0{lc=dy
goto cl
}
if uint32(dw)<=uint32(dv){goto i4
}
Am=0
i5:if uint32(c)<7{goto i6
}
An=dy
i7:lc=An
cl:if S==0{goto aS
}
gi= *_i32(a,uint32(aj))
if gi==0{goto aS
}
UX= *_i32(a,uint32(gi))
UY= *_i32(a,uint32(gc))
if UX!=UY{goto aS
}
UZ=int32(*_u8(a,uint32(c)+uint32(_consts[230])))
Ao=int32(*_u8(a,uint32(c)+uint32(_consts[231])))
gj=0
gk=b+52312
i8:if gj==3{goto i9
}
U0= *_i32(a,uint32(gk))
if U0!=0{goto ja
}
*_i32(a,uint32(gk))=1
Ap=gj
jb:ld=b+52304+Ap*12
*_i32(a,uint32(zS))=ld
U1= *_i32(a,uint32(gi))
U2= *_i32(a,uint32(gi)+4)
U3= *_i32(a,uint32(ld))
U4= *_i32(a,uint32(ld)+4)
le=U1
lf=U3
lg=UZ
jc:if 0<lg{goto jd
}
U5= *_i32(a,uint32(zS))
*_i32(a,uint32(aj))=U5
aS:lh=l2+224
U6= *_i32(a,uint32(gc)+16)
*_i32(a,uint32(l2)+268)=U6
ZT= *_i64(a,uint32(gc)+8)
*_i64(a,uint32(l2)+260)=ZT
ZU= *_i64(a,uint32(gc))
*_i64(a,uint32(l2)+252)=ZU
li=1
Aq=li<<(uint(c)%32)
Ar=0
lj=li<<(uint(gh)%32)
lk=2
ll=lj<<(uint(lk)%32)
As=c<<(uint(lk)%32)
At=As+24791040
aE=0
je:if aE==4{goto jf
}
aF=int32(*_u8(a,uint32(aE)+uint32(_consts[232])))
Au=2
Vb= *_i32(a,uint32(aF<<(uint(Au)%32))+uint32(_consts[233]))
Vc=int32(*_u8(a,uint32(Vb)+uint32(_consts[234])))
Av=Vc<<(uint(Au)%32)
Aw= *_i32(a,uint32(Ak+(l0+Aj*14872)+262972+Av))
Ax= *_i32(a,uint32(l2)+uint32(_consts[82]))
if aE!=3{goto jg
}
Ay=0
jh:if Ay!=0{goto O
}
Vd= *_i32(a,uint32(l0+As)+uint32(_consts[235]))
if int32(uint32(Vd)>>(uint(aF)%32))&1==0{goto n
}
if aE==0{goto O
}
Ve=int32(*_u8(a,uint32(l0)+uint32(_consts[236])))
if Ve!=1{goto O
}
Vf=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if Vf==0{goto n
}
Vg=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if Vg==0{goto n
}
ZV= *_i64(a,uint32(l0)+uint32(_consts[237]))
ZW= *_i64(a,uint32(l0)+uint32(_consts[238]))
if base.F64_gt(base.F64_convert_i64_u(ZV),base.F64_mul(base.F64_convert_i64_u(ZW),float64(1.1)))!=0{goto O
}
if uint32(Aj-li)<uint32(lk){goto O
}
if uint32(Ax)<4{goto n
}
O:Vh=base.B2i32(ce!=1)
if ce!=1{goto aT
}
Vi= *_i32(a,uint32(l0)+uint32(_consts[224]))
if Vi==0{goto aT
}
if Ax!=0{goto cm
}
if aE==0{goto cm
}
Vj= *_i32(a,uint32(l2)+uint32(_consts[49]))
if Vj==0{goto n
}
cm:if uint32(c)<10{goto aT
}
Vk= *_i32(a,uint32(l2)+uint32(_consts[49]))
if 50<uint32(Vk){goto n
}
aT:if(k9^-1)&base.B2i32(aE!=3)==0{goto ji
}
jj:Vl= *_i32(a,uint32(l2)+1584)
Vm= *_i32(a,uint32(l2)+1580)
Vn=65280
*_u16(a,uint32(Z)+16)=uint16(Vn)
*_u8(a,uint32(Z)+2)=uint8(aF)
*_u8(a,uint32(Z)+133)=uint8(lc)
m8=9223372036854775807
*_i64(a,uint32(u)+48)=m8
*_i64(a,uint32(u)+40)=2147483647
*_u8(a,uint32(u)+20)=uint8(aF)
*_i64(a,uint32(u)+56)=m8
*_i64(a,uint32(u)+64)=m8
Az=0
*_u8(a,uint32(u)+72)=uint8(Az)
AA= *_i32(a,uint32(l2)+uint32(_consts[239]))
AB= *_i32(a,uint32(l2)+248)
lm=1
*_i32(a,uint32(u)+24)=lm
AC=31
AD=3
AE= *_i32(a,uint32(l2)+244)
AF=int32(*_u8(a,uint32(AB+(At+AE<<(uint(lm)%32)))))
Vo=int32(*_u8(a,uint32(AF)+uint32(_consts[230])))
AG=2
Vp=int32(*_u8(a,uint32(AF)+uint32(_consts[231])))
AH= *_i32(a,uint32(l2)+uint32(_consts[240]))
ln= *_i32(a,uint32(l2)+268)
Vq= *_i32(a,uint32(l2)+40)
AI=int32(*_u8(a,uint32(Vl+(At+Vm<<(uint(lm)%32)))))
*_i32(a,uint32(u)+28)=u+40
AJ= *_i32(a,uint32(l0)+uint32(_consts[40]))
AK= *_i32(a,uint32(l2)+252)
AL= *_i32(a,uint32(l2)+24)
lo=AK
lp=Az
lq=AL
jk:if lp<(AA>>(uint(AC)%32)&(AA>>(uint(AB+AD)%32))+Vo)>>(uint(AG)%32){goto jl
}
*_i32(a,uint32(l2)+252)=AK
*_i32(a,uint32(l2)+24)=AL
Vw=int32(*_u8(a,uint32(Z)+133))
Fn29648(m,l2,u+40,u+24,c,Vw)
a=m.M
Vx=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if Vx!=0{goto jm
}
jn:Vz=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if Vz!=0{goto jo
}
jp:AN=0
if uint32(c)<3{dA=AN
goto cn
}
if uint32((aF-9)&255)<248{dA=AN
goto cn
}
VB=int32(*_i8(a,uint32(Z)+76))
VC= *_i32(a,uint32(l2+aF*28+VB<<2)+uint32(_consts[241]))
dA=VC
cn:if aE!=0{lt=dA
goto co
}
VD= *_i32(a,uint32(l0)+uint32(_consts[40]))
VE=int32(*_u8(a,uint32(VD)+60))
if base.B2i32(Aq&2033663==Ar)|base.B2i32(Aq&3083263==Ar)|base.B2i32(VE==0)!=0{lt=dA
goto co
}
VF= *_i32(a,uint32(l2+c<<3)+uint32(_consts[242]))
lt=VF+dA
co:ZZ= *_i64(a,uint32(u)+48)
VG= *_i32(a,uint32(u)+40)
AO=VG+(k8+k1+lt)
*_i32(a,uint32(u)+40)=AO
Z0=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
ab=ZZ<<7+(Z0*base.I64_extend_i32_s(AO)+256)>>9
*_i64(a,uint32(u)+56)=ab
if ce!=1{aI=ab
goto o
}
VH= *_i32(a,uint32(l0)+uint32(_consts[224]))
if VH==0{aI=ab
goto o
}
AP= *_i32(a,uint32(l2)+uint32(_consts[49]))
VI= *_i32(a,uint32(l0)+uint32(_consts[208]))
if VI!=0{goto jq
}
if AP==0{aI=ab
goto o
}
VL= *_i32(a,uint32(l2)+uint32(_consts[82]))
if VL!=0{aI=ab
goto o
}
VM=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if VM!=0{aI=ab
goto o
}
VN=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if VN!=0{aI=ab
goto o
}
m9=ab>>1+ab
jr: *_i64(a,uint32(u)+56)=m9
aI=m9
o:Z1= *_i64(a,uint32(aU)+16)
if Z1<=aI{goto n
}
AQ=40
base.MemoryCopy(m,aU,u+AQ,AQ)
VO=0
*_u16(a,uint32(aj)+7)=uint16(VO)
*_u8(a,uint32(aj)+4)=uint8(aF)
VP=int32(*_u8(a,uint32(Z)+133))
*_u8(a,uint32(aj)+5)=uint8(VP)
VQ=int32(*_u8(a,uint32(u)+72))
*_u8(a,uint32(aj)+9)=uint8(VQ)
*_u8(a,uint32(Z)+3)=uint8(aF)
*_i64(a,uint32(Z)+8)= -9223231297218904064
n:aE=aE+1
goto je
js:dt=g
goto aO
L:goto js
hV:eW=bW
eX=0
jt:if eX==32{goto ju
}
tb= *_i32(a,uint32(eX+i0))
if uint32(eW)<uint32(tb){goto jv
}
tc=tb
jw:eW=tc
eX=eX+4
goto jt
ju:bW=eW
i0=i0+32
i1=i1+1
goto hU
jv:tc=eW
goto jw
hY:if uint32(bW)<4966{goto L
}
goto z
hX:if uint32(bW)<1025{goto L
}
goto z
hW:if uint32(bW)<256{goto L
}
goto z
hZ:if uint32(bW)<19864{goto L
}
goto z
h0:LI=1
*_u8(a,uint32(l2)+uint32(_consts[72]))=uint8(LI)
goto h1
h2:te=int32(*_i16(a,uint32(b)+1628))
eY=31
tf=te>>(uint(eY)%32)
tg=int32(*_i16(a,uint32(b)+1630))
th=tg>>(uint(eY)%32)
ti=int32(*_i16(a,uint32(b)+1596))
tj=ti>>(uint(eY)%32)
tk=int32(*_i16(a,uint32(b)+1598))
tl=tk>>(uint(eY)%32)
if uint32(te^tf-tf+(tg^th-th))<uint32(ti^tj-tj+(tk^tl-tl)){goto jx
}
tm=i2
jy:i3=tm
goto h3
jx:tm=td
goto jy
P:L0= *_i32(a,uint32(l0)+uint32(_consts[40]))
L3=int32(*_u8(a,uint32(L0)+77))
if L3!=0{goto u
}
e3=b+632
e4=0
e5=l2+112
jz:if e4==2{goto u
}
tx=e4+(l2+151294)
ty=int32(*_u8(a,uint32(tx)))
if ty==2{goto cp
}
L5= *_i32(a,uint32(l2)+uint32(_consts[205]))
if L5!=0{goto cp
}
if aY<3{goto aU
}
if ty!=0{goto aU
}
if tp<230400{goto aU
}
cp:tz=16
L6= *_i32(a,uint32(e5-tz))
L8= *_i32(a,uint32(e5))
Ma= *_i32(a,uint32(e3-tz))
Mb= *_i32(a,uint32(e3))
Mc= *_i32(a,uint32(l0))
ja=int32(*_u8(a,uint32(iZ+LO<<1+LN)))
Md= *_i32(a,uint32(Mc+ja*56)+uint32(_consts[113]))
tA=m.T0[Md].(func(*base.Module,int32,int32,int32,int32)int32)(m,L6,L8,Ma,Mb)
a=m.M
Me=m.ExcPending
if Me!=0{goto a
}
Mf=int32(*_u8(a,uint32(ja)+uint32(_consts[87])))
Mg=int32(*_u8(a,uint32(ja)+uint32(_consts[88])))
tB=tA>>(uint(Mf+Mg)%32)
Mh=base.B2i32(uint32(eZ)<uint32(cX))&base.B2i32(cW<tB)|base.B2i32(i3>>(uint(cU)%32)<tA)&base.B2i32(cV<tB)
*_u8(a,uint32(tx))=uint8(Mh)
aU:e3=e3+20
e4=e4+1
e5=e5+72
goto jz
b6:to=3
tp=tn*LM
if 230399<tp{goto jA
}
tq=to
jB:if eZ!=0{goto jC
}
tr=3
jD:if aY<=2{goto jE
}
i5=tr
jF:e0=40
ts= *_i32(a,uint32(l0)+uint32(_consts[81]))
if ts!=1{goto jG
}
LT= *_i32(a,uint32(l0)+uint32(_consts[208]))
if LT!=0{goto jH
}
e1=i5
jI:LU=base.B2i32(3<aY)
if 3<aY{goto jJ
}
cT=50
jK:if 3<aY{goto jL
}
e2=100
jM:LV= *_i32(a,uint32(l0)+uint32(_consts[243]))
if LV<91{cU=e1
cV=e0
cW=e2
cX=cT
goto ak
}
if aY<3{cU=e1
cV=e0
cW=e2
cX=cT
goto ak
}
Y1= *_i64(a,uint32(l0)+uint32(_consts[237]))
if uint64(Y1)<10001{cU=e1
cV=e0
cW=e2
cX=cT
goto ak
}
tt=0
cU=10
cV=tt
cW=tt
cX=cT
ak:LW=int32(*_u8(a,uint32(c)+uint32(_consts[88])))
LX=int32(*_u8(a,uint32(c)+uint32(_consts[87])))
if 1920<tn{goto jN
}
i6=1000
jO:LY= *_i32(a,uint32(l0)+uint32(_consts[244]))
if LY!=0{goto jP
}
if uint32(eZ)<=uint32(i6){goto P
}
tu=ts
jQ:if tu==1{goto P
}
if 49<i3>>(uint(LW+LX)%32){goto P
}
tv=0
*_u8(a,uint32(l2)+uint32(_consts[72]))=uint8(tv)
tw=tv
goto h6
h4: *_u8(a,uint32(l2)+uint32(_consts[72]))=uint8(base.B2i32(2<aY))
goto h5
jA:tq=4
goto jB
jC:tr=tq
goto jD
jE:i5=to
goto jF
jG:cU=i5
cV=e0
cW=100
cX=50
goto ak
jH:e1=6
goto jI
jJ:cT=1200
goto jK
jL:e2=10
goto jM
jN:i6=5000
goto jO
jP:i7= *_i32(a,uint32(l0)+uint32(_consts[245]))
i8= *_i32(a,uint32(l0)+uint32(_consts[246]))
if i8<<1<i7{goto jR
}
if i8<i7{goto jS
}
i9=base.B2i32(i8>>1<i7)
cq:if i9!=1{goto P
}
if uint32(eZ)<=uint32(i6){goto P
}
LZ= *_i32(a,uint32(l0)+uint32(_consts[81]))
tu=LZ
goto jQ
jR:i9=3
goto cq
jS:i9=2
goto cq
aV:if(eJ|base.B2i32(c0&255==23))&1==0{i=g
j=Y
k=h
l=e
n=o
goto b
}
br=int32(*_i8(a,uint32(cZ)))
tI=int32(*_u8(a,uint32(cZ)+1))
switch tI-2{case 0:goto jT
default:case 2:goto jU
case 5:goto jV
}
aW:tJ=255
L=base.I32_extend8_s(tI)
if Y&tJ!=L&tJ{goto jW
}
t3=0
c6=Y
jX:MT= *_i32(a,uint32(l2)+uint32(_consts[41]))
bY= *_i32(a,uint32(MT))
*_u8(a,uint32(bY)+17)=uint8(L)
*_u8(a,uint32(bY)+16)=uint8(br)
t4=0
*_u8(a,uint32(bY)+75)=uint8(t4)
MU=int32(*_u16(a,uint32(bY)+155))
MV=MU&64767|512
*_u16(a,uint32(bY)+155)=uint16(MV)
t5=bY+16
fi=int32(*_i8(a,uint32(t5)))
fj=int32(*_i8(a,uint32(t5)+1))
if fj<=t4{jk=fi
goto aX
}
t6=5
if base.B2i32(fi<t6)&base.B2i32(uint32(t6)<=uint32(fj))!=0{goto cr
}
bZ=0
jY:if bZ==9{goto cr
}
MW=int32(*_u8(a,uint32(bZ)+uint32(_consts[247])))
if MW==fi&255{goto jZ
}
j0:bZ=bZ+1
goto jY
cs:je=tE
jf=0
goto aV
h7:tC=0
Mj= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Mj!=0{jb=tC
goto ct
}
Mk= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Mk<=0{jb=tC
goto ct
}
Ml=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jb=base.B2i32(Ml==1)
ct:if jb!=0{goto j1
}
tD=25571904
j2:cZ=(w-D)*3+tD
c0=int32(*_u8(a,uint32(cZ)+2))
tE=0
if uint32(c)<uint32(sZ){goto cs
}
Mm= *_i32(a,uint32(l2)+uint32(_consts[49]))
if 49<uint32(Mm){goto cs
}
Mn=int32(*_u8(a,uint32(l2)+uint32(_consts[83])))
if Mn!=1{goto j3
}
j4:jc=1
j5:Mp=int32(*_u8(a,uint32(l2)+uint32(_consts[84])))
if Mp!=1{goto j6
}
j7:je=1
jf=jc
goto aV
j1:tD=25571872
goto j2
j3:Mo=int32(*_u8(a,uint32(l2)+uint32(_consts[86])))
if Mo!=1{jc=0
goto j5
}
goto j4
j6:Mq=int32(*_u8(a,uint32(l2)+uint32(_consts[193])))
if Mq!=1{je=tE
jf=jc
goto aV
}
goto j7
h8:tG=25571568
goto h9
jV:MA= *_i32(a,uint32(l0)+uint32(_consts[248]))
if je|base.B2i32(MA==0)!=0{i=g
j=Y
k=h
l=e
n=o
goto b
}
MB=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if MB&64==0{i=g
j=Y
k=h
l=e
n=o
goto b
}
goto aW
jT:My= *_i32(a,uint32(l0)+uint32(_consts[249]))
if My==0{i=g
j=Y
k=h
l=e
n=o
goto b
}
Mz=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if Mz&2!=0{goto aW
}
i=g
j=Y
k=h
l=e
n=o
goto b
jU:if jf!=0{i=g
j=Y
k=h
l=e
n=o
goto b
}
Mw= *_i32(a,uint32(l0)+uint32(_consts[250]))
if Mw==0{i=g
j=Y
k=h
l=e
n=o
goto b
}
Mx=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if Mx&8!=0{goto aW
}
i=g
j=Y
k=h
l=e
n=o
goto b
jW:MC= *_i32(a,uint32(h1+L<<2))
if MC!=0{goto cu
}
if 7<uint32((L-1)&255){e7=0
goto cv
}
tK= *_i32(a,uint32(v+L<<2+216))
if tK== -1{e7=0
goto cv
}
MD= *_i32(a,uint32(v+tK<<2+396))
e7=MD
cv:if e7!=0{goto j8
}
aB=0
j9:if aB==0{goto cu
}
bs=sb+L*60
if 7<uint32((L-1)&255){goto cw
}
tL= *_i32(a,uint32(v+L<<2+216))
if tL== -1{goto cw
}
e8=v+tL<<4+268
ka:ME= *_i32(a,uint32(l0)+uint32(_consts[40]))
MF=int32(*_u8(a,uint32(ME)+77))
if MF!=0{goto kb
}
jg=3
kc:tM=0
MG= *_i32(a,uint32(aB)+40)
*_i32(a,uint32(bs))=MG
MH= *_i32(a,uint32(aB)+32)
*_i32(a,uint32(bs)+16)=MH
MI= *_i32(a,uint32(aB)+44)
*_i32(a,uint32(bs)+20)=MI
MJ= *_i32(a,uint32(aB)+48)
*_i32(a,uint32(bs)+40)=MJ
tN= *_i32(a,uint32(aB)+36)
*_i32(a,uint32(bs)+36)=tN
*_i32(a,uint32(bs)+56)=tN
if tM<jg{goto kd
}
tO=tM
ke:e9= *_i32(a,uint32(f)+4)
tP=1
fa= *_i32(a,uint32(f))
aZ=bs
c1=0
fb=l2+248
kf:if base.B2i32(c1==tO)==0{goto kg
}
cu:fe=int32(*_i8(a,uint32(cZ)))
ff=int32(*_i8(a,uint32(cZ)+1))
if ff<=0{jj=fe
goto aY
}
tY=5
if base.B2i32(fe<tY)&base.B2i32(uint32(tY)<=uint32(ff))!=0{goto cx
}
bX=0
kh:if bX==9{goto cx
}
MP=int32(*_u8(a,uint32(bX)+uint32(_consts[247])))
if MP==fe&255{goto ki
}
kj:bX=bX+1
goto kh
j8:aB=e7+1228
goto j9
cw:e8=0
goto ka
kb:jg=1
goto kc
kd:tO=jg
goto ke
kg:tQ= *_i32(a,uint32(fb))
MK= *_i32(a,uint32(l2)+uint32(_consts[41]))
ML= *_i32(a,uint32(MK))
tR=int32(*_u8(a,uint32(ML)))
if fa&tP==0{jh=fa
goto cy
}
if tQ==0{jh=fa
goto cy
}
jh=fa-base.B2i32(int32(1)<<(uint(tR)%32)&131077!=0)
cy:if c1!=0{goto kk
}
tS=24
kl:if c1!=0{goto km
}
tT=16
kn:tU= *_i32(a,uint32(fb-4))
if e9&tP==0{ji=e9
goto cz
}
if tU==0{ji=e9
goto cz
}
ji=e9-base.B2i32(int32(1)<<(uint(tR)%32)&65539!=0)
cz:MM= *_i32(a,uint32(aB+tS))
MN= *_i32(a,uint32(aB+tT))
MO= *_i32(a,uint32(aZ+16))
tV=2
c2=jh<<(uint(tV)%32)>>(uint(tQ)%32)
c3=ji<<(uint(tV)%32)>>(uint(tU)%32)
if e8==0{c4=c3
c5=c2
goto al
}
fc= *_i32(a,uint32(e8))
if fc== -1{c4=c3
c5=c2
goto al
}
fd= *_i32(a,uint32(e8)+4)
if fd== -1{c4=c3
c5=c2
goto al
}
tW=16384
if base.B2i32(fc==tW)&base.B2i32(fd==tW)!=0{c4=c3
c5=c2
goto al
}
mS=base.I64_extend_i32_s(fc<<3-131072)+base.I64_extend_i32_s(fc)*base.I64_extend_i32_s(c3)
if mS<0{goto ko
}
C1=int64(uint64(mS+128)>>8)
kp:mT=base.I64_extend_i32_s(fd<<3-131072)+base.I64_extend_i32_s(fd)*base.I64_extend_i32_s(c2)
if mT<0{goto kq
}
C2=int64(uint64(mT+128)>>8)
kr:c4=base.I32_wrap_i64(C1)>>6
c5=base.I32_wrap_i64(C2)>>6
al:tX= *_i32(a,uint32(aZ))
*_i32(a,uint32(aZ+12))=MM
*_i32(a,uint32(aZ+8))=MN
*_i32(a,uint32(aZ+4))=tX
*_i32(a,uint32(aZ))=tX+c5*MO+c4
aZ=aZ+20
c1=c1+1
fb=fb+1336
goto kf
kk:tS=28
goto kl
km:tT=20
goto kn
ko:C1=0-int64(uint64(128-mS)>>8)
goto kp
kq:C2=0-int64(uint64(128-mT)>>8)
goto kr
ks:tZ=1
t0=0
*_u16(a,uint32(iY+bt<<(uint(tZ)%32)))=uint16(t0)
MR=255
*_u8(a,uint32(bt+iX))=uint8(MR)
Fn26978(m,v,f,cY,bt,iX,eT,s3,t0,l2+12568,iY)
a=m.M
t1=3
t2=4
Y2= *_i64(a,uint32(s3+bt<<(uint(t2)%32)))
*_i64(a,uint32(s2+bt<<(uint(t1)%32)))=Y2
fg=l2+11376+bt<<5
fh=eT+bt<<6
Y3= *_i64(a,uint32(fh)+24)
*_i64(a,uint32(fg)+24)=Y3
Y4= *_i64(a,uint32(fh)+16)
*_i64(a,uint32(fg)+16)=Y4
Y5= *_i64(a,uint32(fh)+8)
*_i64(a,uint32(fg)+8)=Y5
Y6= *_i64(a,uint32(fh))
*_i64(a,uint32(fg))=Y6
MS=int32(*_u16(a,uint32(cY)+155))
t3=int32(uint32(MS)>>(uint(t2)%32))&t1+tZ
c6=L
goto jX
aY:bt=base.I32_extend8_s(jj)
goto ks
cx:jj=ff<<2+fe-13
goto aY
kt:jj=bX+20
goto aY
ki:MQ=int32(*_u8(a,uint32(bX)+uint32(_consts[251])))
if MQ==ff&255{goto kt
}
goto kj
ku:switch c0-17{case 0:goto kv
case 1:goto kw
default:case 6:goto kx
}
ky:t9=O+c0<<5
M0= *_i32(a,uint32(t9+br<<2))
if M0!=0{z=br
F=c0
bu=L
q=c6
goto aL
}
M1= *_i32(a,uint32(t9+L<<2))
if M1!=0{z=br
F=c0
bu=L
q=c6
goto aL
}
i=g
j=c6
k=h
l=e
n=o
goto b
aX:t7=base.I32_extend8_s(jk)
goto ku
cr:jk=fj<<2+fi-13
goto aX
kz:jk=bZ+20
goto aX
jZ:MX=int32(*_u8(a,uint32(bZ)+uint32(_consts[251])))
if MX==fj&255{goto kz
}
goto j0
kx:ua=2
ub=0
*_i32(a,uint32(ta+br<<(uint(ua)%32)))=ub
*_i32(a,uint32(ta+L<<(uint(ua)%32)))=ub
z=br
F=23
bu=L
q=c6
goto aL
cA:t8=2
MY= *_i32(a,uint32(jl))
*_i32(a,uint32(jm+br<<(uint(t8)%32)))=MY
MZ= *_i32(a,uint32(jl)+4)
*_i32(a,uint32(jm+L<<(uint(t8)%32)))=MZ
goto ky
kw:jl=eT+t7<<6+t3<<3
jm=b+1752
goto cA
kv:jl=eT+t7<<6
jm=b+1720
goto cA
ia:bw=1
a0=bv
goto A
aZ:ue=F&255
if ue==16{goto kA
}
Ni= *_i32(a,uint32(O+ue<<5+T))
if Ni!=bN{i=g
j=q
k=h
l=e
n=o
goto b
}
kB:bw=0
a0=1
goto A
id:Nh= *_i32(a,uint32(l0)+uint32(_consts[252]))
if Nh==0{bw=c7
a0=bv
goto A
}
goto aZ
ic:Ng= *_i32(a,uint32(l0)+uint32(_consts[253]))
if Ng!=0{goto aZ
}
bw=c7
a0=bv
goto A
ib:Nf= *_i32(a,uint32(l0)+uint32(_consts[254]))
if Nf!=0{goto aZ
}
bw=c7
a0=bv
goto A
kA: *_i32(a,uint32(T+s9))=bN
goto kB
v:fq=base.I32_extend8_s(bu)
uC=60
uD=456
fr=base.I32_extend8_s(a1)
fs=0
jA=fr*uC+uD
jB=fq*uC+uD
kC:if fs==4008{goto kD
}
b1=fs+l2
jD=b+80+jA
Ol= *_i32(a,uint32(jD)+16)
*_i32(a,uint32(b1+288))=Ol
Za= *_i64(a,uint32(jD)+8)
*_i64(a,uint32(b1+280))=Za
Zb= *_i64(a,uint32(jD))
*_i64(a,uint32(b1+272))=Zb
if e6==0{goto kE
}
kF:uI=20
fs=fs+1336
jA=jA+uI
jB=jB+uI
goto kC
cb:Nl=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if Nl&1!=0{goto kG
}
switch z&255-4{case 0,3:ah=F
a1=z
goto v
default:}
kG:Nm= *_i32(a,uint32(l2)+uint32(_consts[48]))
if Nm!=0{goto kH
}
Np= *_i32(a,uint32(l2)+uint32(_consts[200]))
if Np==0{goto Q
}
if z&255!=1{goto Q
}
kI:jo=1
switch F&255-13{case 0:goto kJ
case 1:goto kK
default:case 3:ah=F
a1=jo
goto v
}
Q:Nu=base.B2i32(uint32(D)<=uint32(w))
if Nu==0{goto kL
}
kM:H=F&255
if(h|base.B2i32(H!=15))&1==0{goto kN
}
*_u8(a,uint32(cY)+17)=uint8(bu)
*_u8(a,uint32(cY)+16)=uint8(z)
*_u8(a,uint32(cY)+2)=uint8(F)
if uint32(w)<uint32(D){goto am
}
Nw=int32(*_u8(a,uint32(l0)+uint32(_consts[255])))
if Nw&1==0{goto am
}
uf=0
Nx= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Nx!=0{jp=uf
goto cB
}
Ny= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Ny<=0{jp=uf
goto cB
}
Nz=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jp=base.B2i32(Nz==1)
cB:if jp!=0{goto am
}
jq=int32(*_u8(a,uint32(H)+uint32(_consts[256])))
bx=0
jr=int32(*_u8(a,uint32(H)+uint32(_consts[257])))
NA=int32(*_u8(a,uint32(bP+jr<<3+aC)))
if NA==bx{c8=bx
c9=bx
goto an
}
ug=5
uh=jr<<(uint(ug)%32)
NB= *_i32(a,uint32(O+uh+T))
NC= *_i32(a,uint32(O+H<<(uint(ug)%32)+T))
if NB!=NC{c8=bx
c9=0
goto an
}
ND= *_i32(a,uint32(aq+uh+T-416))
if ND== -1{c8=bx
c9=0
goto an
}
fk=0
fl= -1
dN=9223372036854775807
js=cG+aC<<3
kO:if fk==128{goto kP
}
uk= *_i32(a,uint32(fk+(aq+aC<<2)))
if uint32(fl)<uint32(uk){goto kQ
}
ul=uk
kR:C3= *_i64(a,uint32(js))
if dN<C3{goto kS
}
C4=C3
kT:fk=fk+32
fl=ul
dN=C4
js=js- -64
goto kO
kH:switch F&255-13{case 0:goto kU
default:i=g
j=q
k=h
l=e
n=o
goto b
case 2:goto kV
}
cC:No= *_i32(a,uint32(l2)+uint32(_consts[200]))
if No!=0{goto kI
}
goto Q
kV:if z&255!=1{i=g
j=q
k=h
l=e
n=o
goto b
}
goto cC
kU:Nn= *_i32(a,uint32(T+s5))
if Nn!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
if z&255==1{goto cC
}
i=g
j=q
k=h
l=e
n=o
goto b
kK:Ns= *_i32(a,uint32(b)+1628)
Nt= *_i32(a,uint32(l2)+uint32(_consts[258]))
if Ns!=Nt{goto Q
}
ah=14
a1=jo
goto v
kJ:Nq= *_i32(a,uint32(b)+1596)
Nr= *_i32(a,uint32(l2)+uint32(_consts[258]))
if Nq!=Nr{goto Q
}
ah=13
a1=jo
goto v
kL:Nv=int32(*_u8(a,uint32(bP+F&255<<3+aC)))
if Nv!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
goto kM
kN:i=g
j=q
k=0
l=e
n=o
goto b
am:NK= *_i32(a,uint32(l0)+uint32(_consts[81]))
if NK!=1{goto ao
}
NL= *_i32(a,uint32(l2)+uint32(_consts[48]))
if NL!=0{goto ao
}
NM= *_i32(a,uint32(l0)+uint32(_consts[224]))
if NM==0{goto R
}
NN= *_i32(a,uint32(O+H<<5+T))
if NN!=0{goto kW
}
if z&255!=1{goto R
}
NP= *_i32(a,uint32(l2)+uint32(_consts[198]))
if NP!=0{goto R
}
NQ=int32(*_u8(a,uint32(l2)+uint32(_consts[71])))
if NQ==0{goto kX
}
kY:NS= *_i32(a,uint32(l0)+uint32(_consts[208]))
if NS==0{goto R
}
kZ:NT= *_i32(a,uint32(l2)+uint32(_consts[49]))
if NT==0{i=g
j=q
k=h
l=e
n=o
goto b
}
R:NU= *_i32(a,uint32(l0)+uint32(_consts[259]))
if NU==0{goto cD
}
if H!=16{goto cD
}
NV= *_i32(a,uint32(l2)+uint32(_consts[49]))
if uint32(NV)<100{i=g
j=q
k=h
l=e
n=o
goto b
}
cD:if aC<2{goto ao
}
NW= *_i32(a,uint32(l2)+uint32(_consts[49]))
if NW!=0{goto ao
}
NX=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if NX==1{i=g
j=q
k=h
l=e
n=o
goto b
}
NY=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if NY==1{i=g
j=q
k=h
l=e
n=o
goto b
}
ao:uv=0
NZ= *_i32(a,uint32(l0)+uint32(_consts[56]))
if NZ!=0{jx=uv
goto cE
}
N0= *_i32(a,uint32(l0)+uint32(_consts[57]))
if N0<=0{jx=uv
goto cE
}
N1=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jx=base.B2i32(N1==1)
cE:if jx!=0{goto a0
}
da=z&255
jy=base.B2i32(da!=1)
jz= *_i32(a,uint32(l0)+uint32(_consts[260]))
uw= *_i32(a,uint32(l2)+uint32(_consts[80]))
N2=base.B2i32(H!=16)
if N2==0{goto k0
}
k1:N3=base.B2i32(H!=14)
if N3==0{goto k2
}
k3:if uw==0{goto a1
}
if jy&base.B2i32(H==14)!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
if jy&(base.B2i32(1<uw)&base.B2i32(6<uint32(c)))&base.B2i32(H==16)!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
if H!=14{goto a1
}
if uint32(c)<9{goto a1
}
if jz!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
a1:ux= *_i32(a,uint32(O+H<<5+T))
if eF==0{goto cF
}
if da==1{goto cF
}
if ux!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
cF:if eF==0{goto a2
}
if H!=16{goto a2
}
if uint32(c)<12{goto a2
}
N5= *_i32(a,uint32(l2)+uint32(_consts[82]))
if N5!=4{i=g
j=q
k=h
l=e
n=o
goto b
}
a2:N6=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
if N6!=0{goto k4
}
k5:N8= *_i32(a,uint32(l0)+uint32(_consts[95]))
if N8<=0{goto ap
}
if da==1{goto ap
}
uy= *_i32(a,uint32(T+(l2+85272)))
if uy==2147483647{goto ap
}
if mR<base.I64_extend_i32_s(uy){i=g
j=q
k=h
l=e
n=o
goto b
}
ap:if H!=14{goto cG
}
uz= *_i32(a,uint32(T+(l2+85344)))
if uz==2147483647{goto cG
}
N9= *_i32(a,uint32(T+(l2+85312)))
if N9<<1<uz{i=g
j=q
k=h
l=e
n=o
goto b
}
cG:if uint32(D)<=uint32(w){goto a0
}
Oa=int32(*_u8(a,uint32(H+T)+uint32(_consts[261])))
uA=Oa<<2
Y7=int64(*_i32(a,uint32(s1+(l0+bm*14872)+262972+uA)))
Ob=int32(*_u8(a,uint32(b)+89))
uB=0
C7=Y7<<(uint(base.I64_extend_i32_u(base.B2i32(Ob!=uB))+base.I64_extend_i32_u(base.B2i32(jz!=uB)))%64)
if da==1{dP=C7
goto a3
}
mW=C7<<1
if da!=4{dP=mW
goto a3
}
Oc= *_i32(a,uint32(l0)+uint32(_consts[77]))
if Oc<5{dP=mW
goto a3
}
if jz!=0{goto k6
}
C8=1
k7:dP=mW<<(uint(C8)%64)
a3:Y8= *_i64(a,uint32(b)+256)
Y9=int64(*_i32(a,uint32(uA+(l2+s1+97212))))
if base.B2i32(dP!=2147483647)&base.B2i32(dP*Y9>>5<=Y8)!=0{goto a0
}
if ux!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
ah=F
a1=z
goto v
an:b0=base.I32_extend8_s(bu)
NF=int32(*_u8(a,uint32(b0+(bP+jq<<3))))
if NF==0{goto cH
}
ju=b0<<2
um=5
un=jq<<(uint(um)%32)
NG= *_i32(a,uint32(ju+(O+un)))
NH= *_i32(a,uint32(O+H<<(uint(um)%32)+ju))
if NG!=NH{goto cH
}
NI= *_i32(a,uint32(un+aq+ju-416))
if NI== -1{fo=bx
fp=0
goto a4
}
fm=0
fn= -1
dO=9223372036854775807
jv=cG+b0<<3
k8:if fm==128{goto k9
}
uq= *_i32(a,uint32(fm+(aq+b0<<2)))
if uint32(fn)<uint32(uq){goto la
}
ur=uq
lb:C5= *_i64(a,uint32(jv))
if dO<C5{goto lc
}
C6=C5
ld:fm=fm+32
fn=ur
dO=C6
jv=jv- -64
goto k8
le:c8=1
c9=jt
goto an
kP:DA=base.F32_mul(base.F32_convert_i32_u(fl),float32(1.125))
ui=jr-13
NE= *_i32(a,uint32(aq+ui<<5+aC<<2))
DB=base.F32_convert_i32_u(NE)
uj=base.F32_lt(DA,DB)
mU= *_i64(a,uint32(cG+ui<<6+aC<<3))
if mU==9223372036854775807{jt=uj
goto cI
}
if dN==mU{jt=uj
goto cI
}
jt=base.F32_lt(DA,DB)&base.F32_gt(base.F32_convert_i64_s(mU),base.F32_mul(base.F32_convert_i64_s(dN),float32(1.125)))
cI:goto le
kQ:ul=fl
goto kR
kS:C4=dN
goto kT
a4:us=(c8|fo)&(c9|fp)
if fo!=0{goto lf
}
ut=us
lg:if c8!=0{goto lh
}
uu=us
li:if uu&1!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
goto am
cH:fo=bx
fp=0
goto a4
lj:fo=1
fp=jw
goto a4
k9:DC=base.F32_mul(base.F32_convert_i32_u(fn),float32(1.125))
uo=jq-13
NJ= *_i32(a,uint32(aq+uo<<5+b0<<2))
DD=base.F32_convert_i32_u(NJ)
up=base.F32_lt(DC,DD)
mV= *_i64(a,uint32(cG+uo<<6+b0<<3))
if mV==9223372036854775807{jw=up
goto cJ
}
if dO==mV{jw=up
goto cJ
}
jw=base.F32_lt(DC,DD)&base.F32_gt(base.F32_convert_i64_s(mV),base.F32_mul(base.F32_convert_i64_s(dO),float32(1.125)))
cJ:goto lj
la:ur=fn
goto lb
lc:C6=dO
goto ld
lf:ut=c9&fp
goto lg
lh:uu=ut
goto li
kW:NO= *_i32(a,uint32(l2)+uint32(_consts[82]))
if NO!=0{goto R
}
i=g
j=q
k=h
l=e
n=o
goto b
kX:NR=int32(*_u8(a,uint32(l2)+uint32(_consts[262])))
if NR==0{goto kZ
}
goto kY
a0:ah=F
a1=z
goto v
k0:if base.B2i32(uint32(o)<500)&jy|base.B2i32(c==15)!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
goto k1
k2:N4= *_i32(a,uint32(l0)+uint32(_consts[263]))
if N4!=0{i=g
j=q
k=h
l=e
n=o
goto b
}
goto k3
k4:N7=int32(*_u8(a,uint32(eU)+uint32(_consts[73])))
if N7&32!=0{goto ap
}
goto k5
k6:C8=2
goto k7
S:jX=J<<5
v8=O+jX
bA=v8+A
v9=t+16
wa=J<<3
jY=A+s5
de=0
lk:if de!=32{goto ll
}
if J!=16{goto p
}
Qe= *_i32(a,uint32(l0)+uint32(_consts[81]))
if Qe!=1{goto p
}
Qf= *_i32(a,uint32(l0)+uint32(_consts[68]))
if Qf!=0{goto p
}
Qg= *_i32(a,uint32(l0)+uint32(_consts[224]))
if Qg==0{goto p
}
Qh= *_i32(a,uint32(bA))
if Qh!=0{goto p
}
if I!=1{goto p
}
Qi= *_i32(a,uint32(l2)+uint32(_consts[198]))
if Qi!=0{goto p
}
Qj=int32(*_u8(a,uint32(l2)+uint32(_consts[71])))
if Qj==0{goto lm
}
ln:Ql= *_i32(a,uint32(l0)+uint32(_consts[208]))
if Ql==0{goto p
}
lo:Qm= *_i32(a,uint32(l2)+uint32(_consts[49]))
if Qm==0{i=g
j=q
k=h
l=e
n=o
goto b
}
p: *_u8(a,uint32(t)+2)=uint8(ah)
Qn= *_i32(a,uint32(bA))
wb=0
*_i32(a,uint32(t)+12)=wb
*_i32(a,uint32(t)+8)=Qn
if e6==wb{goto lp
}
lq:if S==0{goto cK
}
Qp= *_i32(a,uint32(b)+3148)
if Qp==0{goto lr
}
fB=0
fC=b+52312
ls:if fB==3{goto lt
}
Qq= *_i32(a,uint32(fC))
if Qq!=0{goto lu
}
*_i32(a,uint32(fC))=1
wc=fB
lv: *_i32(a,uint32(l2)+268)=ap
wd=b+52304+wc*12
*_i32(a,uint32(b)+3148)=wd
Qr= *_i32(a,uint32(wd))
*_i32(a,uint32(l2)+252)=Qr
cK:Qs=0
*_u8(a,uint32(t)+24)=uint8(Qs)
Qt=int32(*_u8(a,uint32(l0)+uint32(_consts[264])))
if Qt!=1{goto a5
}
we=1
*_u8(a,uint32(t)+25)=uint8(we)
Qu=int32(*_u8(a,uint32(l0)+uint32(_consts[265])))
if Qu!=we{goto a5
}
Qv=int32(*_i8(a,uint32(t)+16))
Qw= *_i32(a,uint32(l2)+uint32(_consts[266]))
Qx=int32(*_u8(a,uint32(l0)+uint32(_consts[267])))
b2=0
Qy=int32(*_u8(a,uint32(t)+26))
if Qy==b2{b3=b2
goto B
}
jZ=int32(*_u8(a,uint32(t)))
wf= *_i32(a,uint32(l2)+uint32(_consts[268]))
if wf!=0{goto a6
}
Qz=int32(*_i8(a,uint32(t)+16))
QA=int32(*_u8(a,uint32(Qw+Qz*36)+32))
if uint32(QA)<2{goto a6
}
wg=int32(*_u8(a,uint32(t)+2))
if base.B2i32(wg!=15)&base.B2i32(wg!=23)!=0{goto a6
}
wh=int32(*_u8(a,uint32(jZ)+uint32(_consts[63])))
wi=int32(*_u8(a,uint32(jZ)+uint32(_consts[64])))
if uint32(wh)<uint32(wi){goto lw
}
wj=wi
lx:if 7<uint32(wj){b3=b2
goto B
}
a6:QB=Fn29629(m,jZ)
a=m.M
if QB==0{b3=b2
goto B
}
QC=int32(*_u8(a,uint32(t)+2))
if uint32((QC-25)&255)<244{b3=b2
goto B
}
QD=int32(*_i8(a,uint32(t)+17))
if 0<=QD{b3=b2
goto B
}
if wf!=0{goto aq
}
if Qx==0{goto aq
}
QE=int32(*_u8(a,uint32(t)+25))
if QE==0{goto aq
}
QF= *_i32(a,uint32(l2)+uint32(_consts[269]))
QG=Fn26782(m,QF)
a=m.M
if QG!=0{goto aq
}
wk=2
ly:if wk!=2{goto a5
}
fD=rN+Qv*132
wl= *_i32(a,uint32(fD))
if wl<0{goto lz
}
wn=wl
lA: *_u8(a,uint32(t)+25)=uint8(wn)
a5:fE=t+8
j0= -1
if ay==0{df=j0
goto a7
}
if uint32(w)<uint32(D){df=j0
goto a7
}
QH=int32(*_u8(a,uint32(l0)+uint32(_consts[270])))
if QH&1==0{df=j0
goto a7
}
QI=int32(*_u8(a,uint32(J)+uint32(_consts[257])))
wo=5
wp=416
wq= *_i32(a,uint32(aq+QI<<(uint(wo)%32)+A-wp))
QJ=int32(*_u8(a,uint32(J)+uint32(_consts[256])))
wr= *_i32(a,uint32(aq+QJ<<(uint(wo)%32)+fu<<2-wp))
if uint32(wq)<uint32(wr){goto lB
}
ws=wr
lC:df=ws
a7:wt=1
QK=int32(*_u8(a,uint32(fE)))
if QK&7==0{goto lD
}
j1=wt
lE:if aA==2{fF=wt
goto a8
}
wu=base.B2i32(aA==0)|a0|base.B2i32(uint32(D)<=uint32(w))
wv=wu^1
if wu!=0{fF=wv
goto a8
}
if I==1{fF=wv
goto a8
}
QM= *_i32(a,uint32(l2)+uint32(_consts[80]))
fF=base.B2i32(QM==0)
a8:if j1&fF==1{goto lF
}
if J!=16{goto cL
}
RL=int32(*_u8(a,uint32(l0)+uint32(_consts[264])))
if RL&1==0{goto cL
}
RM= *_i32(a,uint32(l2)+uint32(_consts[41]))
s= *_i32(a,uint32(RM))
De= *_i64(a,uint32(b)+192)
base.MemoryFill(m,b+53168,int32(0),int32(80))
w9=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
RN= *_i32(a,uint32(l0)+uint32(_consts[271]))
if RN!=0{goto a9
}
RO=int32(*_i8(a,uint32(s)+17))
if 0<RO{goto a9
}
RP=int32(*_u8(a,uint32(l0)+uint32(_consts[265])))
if RP!=1{goto a9
}
RQ= *_i32(a,uint32(l2)+uint32(_consts[266]))
RR=int32(*_u8(a,uint32(l0)+uint32(_consts[267])))
b5=0
RS=int32(*_u8(a,uint32(s)+26))
if RS==b5{b6=b5
goto C
}
kh=int32(*_u8(a,uint32(s)))
xa= *_i32(a,uint32(l2)+uint32(_consts[268]))
if xa!=0{goto ba
}
RT=int32(*_i8(a,uint32(s)+16))
RU=int32(*_u8(a,uint32(RQ+RT*36)+32))
if uint32(RU)<2{goto ba
}
xb=int32(*_u8(a,uint32(s)+2))
if base.B2i32(xb!=15)&base.B2i32(xb!=23)!=0{goto ba
}
xc=int32(*_u8(a,uint32(kh)+uint32(_consts[63])))
xd=int32(*_u8(a,uint32(kh)+uint32(_consts[64])))
if uint32(xc)<uint32(xd){goto lG
}
xe=xd
lH:if 7<uint32(xe){b6=b5
goto C
}
ba:RV=Fn29629(m,kh)
a=m.M
if RV==0{b6=b5
goto C
}
RW=int32(*_u8(a,uint32(s)+2))
if uint32((RW-25)&255)<244{b6=b5
goto C
}
RX=int32(*_i8(a,uint32(s)+17))
if 0<=RX{b6=b5
goto C
}
if xa!=0{goto ar
}
if RR==0{goto ar
}
RY=int32(*_u8(a,uint32(s)+25))
if RY==0{goto ar
}
RZ= *_i32(a,uint32(l2)+uint32(_consts[269]))
R0=Fn26782(m,RZ)
a=m.M
if R0!=0{goto ar
}
xf=2
lI:if xf==2{xg=2
goto lJ
}
a9:xg=1
lJ:R1=int32(*_i8(a,uint32(s)+16))
ki=int32(*_u8(a,uint32(s)+25))
base.MemoryCopy(m,b+53008,s,int32(160))
if ki!=0{goto lK
}
xh=1
lL:fO=s+8
kj=s+28
kk=ki<<3
xi=rN+R1*132
xj=xi+68
xk=4
xl=xi+xk
xm=0
if w9&255!=xk{goto lM
}
xn=xm
lN:xo=0
b7=xm
kl=b+53200
dQ=9223372036854775807
b8= -1
dk=xo
b9=xo
a2=ai
lO:if b7==xh{goto lP
}
base.MemoryCopy(m,s,b+53008,int32(160))
R5=int32(*_u8(a,uint32(b7)+uint32(_consts[272])))
*_u8(a,uint32(s)+24)=uint8(R5)
switch b7{case 0:goto lQ
case 1:goto lR
default:gK=dQ
fU=b8
fV=dk
fW=b9
fX=a2
}
bb:b7=b7+1
kl=kl+40
dQ=gK
b8=fU
dk=fV
b9=fW
a2=fX
goto lO
lS:if Oi|a0!=0{ai=0
goto S
}
x=A+s9
if I<2{goto T
}
On= *_i32(a,uint32(l0)+uint32(_consts[96]))
if On!=1{goto T
}
if h0==0{goto T
}
Oo= *_i32(a,uint32(l0)+uint32(_consts[75]))
if Oo&1==0{goto T
}
uJ=0
Op= *_i32(a,uint32(l0)+uint32(_consts[56]))
if Op!=0{jF=uJ
goto cM
}
Oq= *_i32(a,uint32(l0)+uint32(_consts[57]))
if Oq<=0{jF=uJ
goto cM
}
Or=int32(*_u8(a,uint32(l0)+uint32(_consts[58])))
jF=base.B2i32(Or==1)
cM:if jF!=0{goto T
}
if uint32(c)<6{i=g
j=q
k=h
l=e
n=o
goto b
}
Os= *_i32(a,uint32(l2)+uint32(_consts[41]))
jG= *_i32(a,uint32(Os))
Ot=int32(*_u16(a,uint32(jG)+155))
Ou=int32(*_u8(a,uint32(jG)+2))
Fn27629(m,b+52560,0,jG+16,int32(uint32(Ot)>>4)&3+base.B2i32(uint32((Ou-21)&255)<2),l2+11376)
a=m.M
uK=0
Ov=Fn29282(m,l0,l2,c,Q,P,b+52560,b+52548,int32(uint32(ap)>>(uint(iV)%32)),int32(uint32(ep)>>(uint(iV)%32)),uK,uK)
a=m.M
Ow=m.ExcPending
if Ow!=0{goto a
}
Ox= *_i32(a,uint32(l2)+uint32(_consts[85]))
if Ox<Ov{i=g
j=q
k=h
l=e
n=o
goto b
}
fv= *_i32(a,uint32(t)+8)
uL=fv>>19
*_u16(a,uint32(x)+2)=uint16(uL)
uM=base.I32_extend16_s(fv)>>3
*_u16(a,uint32(x))=uint16(uM)
*_u16(a,uint32(b)+uint32(_consts[273]))=uint16(uL)
*_u16(a,uint32(b)+uint32(_consts[274]))=uint16(uM)
uN=0
Fn29261(m,b+53008,l0,l2,c,b+52560,uN)
a=m.M
Oy= *_i32(a,uint32(l0)+uint32(_consts[275]))
if Oy==uN{goto lT
}
lU:uO=0
*_i32(a,uint32(b)+uint32(_consts[276]))=uO
OA= *_i32(a,uint32(b)+uint32(_consts[218]))
*_i32(a,uint32(b)+12)=OA
*_i32(a,uint32(b)+8)=uO
uP= *_i32(a,uint32(l0)+uint32(_consts[277]))
jH= *_i32(a,uint32(l0)+uint32(_consts[275]))
if 3<=jH{goto lV
}
if jH<=0{goto cN
}
if 39<=uint32(uP-1){goto lW
}
fw=12
lX:u1=3
u2=fw<<1
u3=int32(*_i16(a,uint32(b)+uint32(_consts[274])))
u4=u3>>31
u5=u3^u4-u4
if u2<=u5{by=u1
goto D
}
u6=int32(*_i16(a,uint32(b)+uint32(_consts[273])))
u7=u6>>31
u8=u6^u7-u7
if uint32(u2)<=uint32(u8){by=u1
goto D
}
u9=2
if fw<=u5{by=u9
goto D
}
if fw<=u8{by=u9
goto D
}
cN:va= *_i32(a,uint32(l0)+uint32(_consts[278]))
if 2<=va{goto lY
}
if va==1{}
as:OG=int32(*_u8(a,uint32(l0)+uint32(_consts[279])))
by=OG
D:jK=by
cO: *_u8(a,uint32(b)+uint32(_consts[280]))=uint8(jK)
lZ:vc=65528
OH=int32(uint32(fv)>>16)&vc
*_u16(a,uint32(b)+uint32(_consts[281]))=uint16(OH)
OI=fv&vc
*_u16(a,uint32(b)+uint32(_consts[276]))=uint16(OI)
OJ= *_i32(a,uint32(l0)+uint32(_consts[282]))
OK= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(b)+4)=OK
vd=0
OL=m.T0[OJ].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,v,b+53008,b+4,vd,b+53168,b+52848,A+iW,vd)
a=m.M
OM=m.ExcPending
if OM!=0{goto a
}
jL= *_i32(a,uint32(b)+uint32(_consts[274]))
*_i32(a,uint32(x))=jL
ON=int32(*_u16(a,uint32(b)+uint32(_consts[283])))
if ON==int32(uint32(jL)>>16){goto l0
}
l1:ve= *_i32(a,uint32(l2)+uint32(_consts[284]))
OP= *_i32(a,uint32(ve)+uint32(_consts[285]))
OQ=m.G0
vf=16
db=OQ-vf
m.G0=db
OR=int32(*_u16(a,uint32(x)))
OS=int32(*_u16(a,uint32(b)+uint32(_consts[218])))
OT=OR-OS
*_u16(a,uint32(db)+12)=uint16(OT)
OU=int32(*_u16(a,uint32(x)+2))
OV=int32(*_u16(a,uint32(b)+uint32(_consts[283])))
OW=OU-OV
*_u16(a,uint32(db)+14)=uint16(OW)
OX=Fn29264(m,db+12,ve,OP)
a=m.M
m.G0=db+vf
ai=(OX*108- -64)>>7
goto S
bc:goto lS
kD: *_u8(a,uint32(p)+17)=uint8(bu)
*_u8(a,uint32(p)+16)=uint8(a1)
uE=1
if fr<=uE{goto l2
}
uF=fr
l3:Od=Fn26805(m,v,uF)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[269]))=Od
uG=1
if fq<=uG{goto l4
}
uH=fq
l5:Oe=Fn26805(m,v,uH)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[286]))=Oe
Of=int32(*_u8(a,uint32(fr+er)))
if Of!=0{goto l6
}
l7:if uint32(w)<uint32(D){goto cP
}
Og=int32(*_u8(a,uint32(fq+er)))
if Og!=1{goto cP
}
*_i32(a,uint32(l2)+uint32(_consts[286]))=b+40
cP: *_i32(a,uint32(b)+uint32(_consts[287]))=s0-int32(uint32(sP)>>(uint(sQ)%32))<<(uint(sV)%32)
*_i32(a,uint32(b)+uint32(_consts[288]))=s0-int32(uint32(sP)>>(uint(sR)%32))<<(uint(sV)%32)
ft=0
*_i32(a,uint32(b)+uint32(_consts[289]))=ft
*_i32(a,uint32(b)+uint32(_consts[290]))=int32(uint32(Le)>>3)&iV
*_i32(a,uint32(b)+uint32(_consts[291]))=cS
*_i32(a,uint32(b)+uint32(_consts[292]))=sR
*_i32(a,uint32(b)+uint32(_consts[293]))=sQ
*_i32(a,uint32(b)+uint32(_consts[294]))=ag<<(uint(eS)%32)
*_i32(a,uint32(b)+uint32(_consts[295]))=X<<(uint(eS)%32)
*_i32(a,uint32(b)+uint32(_consts[296]))=Lf
*_i32(a,uint32(b)+uint32(_consts[297]))=Lg
*_i32(a,uint32(b)+uint32(_consts[298]))=ft
mX=0
*_i64(a,uint32(b)+uint32(_consts[299]))=mX
*_i32(a,uint32(b)+uint32(_consts[300]))=sY
*_i32(a,uint32(b)+uint32(_consts[301]))=sU-sZ
*_i32(a,uint32(b)+uint32(_consts[302]))=ft
*_i64(a,uint32(b)+uint32(_consts[303]))=mX
*_i64(a,uint32(b)+uint32(_consts[104]))=mX
jC=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
P= *_i32(a,uint32(l2)+228)
Q= *_i32(a,uint32(l2)+224)
Oh= *_i32(a,uint32(l2)+uint32(_consts[41]))
t= *_i32(a,uint32(Oh))
fu=int32(*_i8(a,uint32(t)+17))
I=int32(*_i8(a,uint32(t)+16))
*_i32(a,uint32(b)+uint32(_consts[304]))= -1
*_i32(a,uint32(b)+uint32(_consts[305]))=ft
A=I<<2
J=ah&255
Oi=base.B2i32(J!=16)
if J!=16{goto bc
}
Oj= *_i32(a,uint32(l2)+uint32(_consts[200]))
if Oj==0{goto bc
}
if I!=1{goto bc
}
Ok= *_i32(a,uint32(l2)+uint32(_consts[258]))
*_i32(a,uint32(b)+1692)=Ok
ai=0
goto S
l2:uF=uE
goto l3
l4:uH=uG
goto l5
l6: *_i32(a,uint32(l2)+uint32(_consts[269]))=b+40
goto l7
kE:jE=b+80+jB
Om= *_i32(a,uint32(jE)+16)
*_i32(a,uint32(b1+308))=Om
Zc= *_i64(a,uint32(jE)+8)
*_i64(a,uint32(b1+300))=Zc
Zd= *_i64(a,uint32(jE))
*_i64(a,uint32(b1+292))=Zd
goto kF
T:vg= *_i32(a,uint32(l0)+uint32(_consts[306]))
if vg==0{goto l8
}
vh=vg
l9:Ze= *_i64(a,uint32(b)+256)
OZ=int32(*_u16(a,uint32(t)+155))
vi=4
vj=3
O0= *_i32(a,uint32(l2)+uint32(_consts[41]))
jM= *_i32(a,uint32(O0))
O1=int32(*_u16(a,uint32(jM)+155))
O2=int32(*_u8(a,uint32(jM)+2))
Fn27629(m,b+53008,int32(uint32(OZ)>>(uint(vi)%32))&vj,jM+16,int32(uint32(O1)>>(uint(vi)%32))&vj+base.B2i32(uint32((O2-21)&255)<2),l2+11376)
a=m.M
vk= *_i32(a,uint32(b)+uint32(_consts[211]))
*_i32(a,uint32(b)+uint32(_consts[307]))=vk
if 7<uint32((I-1)&255){goto cQ
}
vl= *_i32(a,uint32(v+I<<2+216))
if vl== -1{goto cQ
}
jN=v+vl<<4+268
ma:vm=0
vn= *_i32(a,uint32(jN))
if vn== -1{fx=vm
goto bd
}
vo= *_i32(a,uint32(jN)+4)
if vo== -1{fx=vm
goto bd
}
if vn!=16384{fx=1
goto bd
}
fx=base.B2i32(vo!=16384)
bd:if fx!=0{goto mb
}
mc:vp=int32(*_i16(a,uint32(b)+uint32(_consts[307])))
vq= -1
vr=31
fy=3
O4=int32(uint32(vp+int32(uint32(vp^vq)>>(uint(vr)%32))+fy)>>(uint(fy)%32))
*_u16(a,uint32(b)+uint32(_consts[276]))=uint16(O4)
vs=int32(*_i16(a,uint32(b)+uint32(_consts[308])))
O5=int32(uint32(vs+int32(uint32(vs^vq)>>(uint(vr)%32))+fy)>>(uint(fy)%32))
*_u16(a,uint32(b)+uint32(_consts[281]))=uint16(O5)
*_i32(a,uint32(b)+uint32(_consts[309]))=vk
vt=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
vu=int32(*_u8(a,uint32(c)+uint32(_consts[64])))
if uint32(vt)<uint32(vu){goto md
}
jO=vu
me:jP=int32(*_u8(a,uint32(l0)+uint32(_consts[160])))
jQ= *_i32(a,uint32(l0)+uint32(_consts[161]))
if uint32(jQ-1)<=2{goto mf
}
if jQ!=4{goto U
}
if uint32(jO)<16{goto U
}
O7= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 3<uint32(O7){goto U
}
O8= *_i32(a,uint32(l2)+uint32(_consts[162]))
if 191<O8{goto U
}
mg:if 8<uint32(jP){jR=0
goto cR
}
O9=int32(*_u8(a,uint32(jP)+uint32(_consts[163])))
jR=O9
cR:vv=jR&255
Pa=Fn29625(m,l0,l2,vv)
a=m.M
Pb=m.ExcPending
if Pb!=0{goto a
}
Pc= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(b)+36)=Pc
vw=0
Fn29256(m,b+53008,l0,l2,c,b+52684,b+36,Pa,vv,vw)
a=m.M
Pd=m.ExcPending
if Pd!=0{goto a
}
Pe=int32(*_u8(a,uint32(l0)+uint32(_consts[310])))
if Pe!=0{goto mh
}
vy=vw
mi:Pg= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(b)+32)=Pg
vz=Fn29272(m,b+32,b+53008,vh,vy,x,b+53168,0)
a=m.M
Ph=m.ExcPending
if Ph!=0{goto a
}
Pi=int32(*_u16(a,uint32(x)))
vA=3
Pj=Pi<<(uint(vA)%32)
*_u16(a,uint32(b)+uint32(_consts[311]))=uint16(Pj)
Pk=int32(*_u16(a,uint32(x)+2))
Pl=Pk<<(uint(vA)%32)
*_u16(a,uint32(b)+uint32(_consts[312]))=uint16(Pl)
vB= *_i32(a,uint32(l2)+uint32(_consts[284]))
Pm= *_i32(a,uint32(vB)+uint32(_consts[285]))
Pn=m.G0
vC=16
dc=Pn-vC
m.G0=dc
Po=int32(*_u16(a,uint32(b)+uint32(_consts[311])))
Pp=int32(*_u16(a,uint32(b)+uint32(_consts[307])))
Pq=Po-Pp
*_u16(a,uint32(dc)+12)=uint16(Pq)
Pr=int32(*_u16(a,uint32(b)+uint32(_consts[312])))
Ps=int32(*_u16(a,uint32(b)+uint32(_consts[308])))
Pt=Pr-Ps
*_u16(a,uint32(dc)+14)=uint16(Pt)
Pu=Fn29264(m,dc+12,vB,Pm)
a=m.M
m.G0=dc+vC
vD=(Pu*108- -64)>>7
Zf=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
if(Zf*base.I64_extend_i32_s(vD)+256)>>9<=Ze{goto mj
}
jW=vD
mk:P7=int32(*_u16(a,uint32(x)+2))
P8=int32(*_u16(a,uint32(b)+uint32(_consts[308])))
if P7!=P8{ai=jW
goto S
}
P9=int32(*_u16(a,uint32(x)))
Qa=int32(*_u16(a,uint32(b)+uint32(_consts[307])))
if P9==Qa{i=g
j=q
k=h
l=e
n=o
goto b
}
ai=jW
goto S
lT:Oz= *_i32(a,uint32(l0)+uint32(_consts[278]))
if Oz==0{goto lZ
}
goto lU
ml:jK=2
goto cO
lV:jI=2
uQ=6
if uint32(uQ)<uint32(c){goto mm
}
uR=uQ
mn:if 9<uint32(c){goto mo
}
uS=uR
mp:if uint32(uP-1)<39{goto mq
}
uT=uS
mr:OB= *_i32(a,uint32(l0)+uint32(_consts[62]))
OC= *_i32(a,uint32(l0)+uint32(_consts[61]))
uU=int32(uint32(uT)>>(uint(base.B2i32(OB*OC<76801))%32))
uV=int32(*_i16(a,uint32(b)+uint32(_consts[274])))
uW=uV>>31
if uint32(uU)<=uint32(uV^uW-uW){by=jI
goto D
}
uX=int32(*_i16(a,uint32(b)+uint32(_consts[273])))
uY=uX>>31
if uint32(uX^uY-uY)<uint32(uU){goto cN
}
by=jI
goto D
mm:uR=4
goto mn
mo:uS=jI
goto mp
mq:uT=12
goto mr
lW:uZ=jH-1
if 9<=uint32(c){jJ=uZ*12+25572000
goto cS
}
u0=uZ*12
if 6<=uint32(c){jJ=u0+25572004
goto cS
}
jJ=u0+25572008
cS:OD= *_i32(a,uint32(jJ))
fw=OD
goto lX
lY:if uint32(c)<7{goto as
}
OE= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 1<uint32(OE){goto as
}
OF= *_i32(a,uint32(l2)+uint32(_consts[162]))
if uint32(OF)<64{goto as
}
vb= *_i32(a,uint32(l2)+uint32(_consts[49]))
if uint32(vb)<500{goto ms
}
if 5000<=uint32(vb){goto as
}
goto ml
ms:jK=3
goto cO
l0:OO=int32(*_u16(a,uint32(b)+uint32(_consts[218])))
if OO==jL&65535{i=g
j=q
k=h
l=e
n=o
goto b
}
goto l1
l8:OY= *_i32(a,uint32(l0)+uint32(_consts[171]))
vh=OY
goto l9
cQ:jN=0
goto ma
mb:if 7<uint32((I-1)&255){goto mt
}
O3= *_i32(a,uint32(l0+I&255<<2)+uint32(_consts[313]))
if O3!= -1{}
mt:goto mc
md:jO=vt
goto me
U:jR=jP
goto cR
mf:O6= *_i32(a,uint32(jQ<<2)+uint32(_consts[169]))
if jO<O6{goto U
}
goto mg
mh:Pf= *_i32(a,uint32(l0)+uint32(_consts[314]))
if Pf!=0{goto mu
}
vx=0
mv:vy=vx
goto mi
mu:vx=b+52560
goto mv
mj:Fn29261(m,b+52848,l0,l2,c,b+52720,b+52560)
a=m.M
vE=1
if c==12{goto mw
}
mx:vF=vz<<3
if base.B2i32(c==9)&base.B2i32(uint32(vF)<42380)!=0{fz=vE
goto cT
}
fz=base.B2i32(c==6)&base.B2i32(uint32(vF)<10127)
cT:Pv= *_i32(a,uint32(l0)+uint32(_consts[275]))
if Pv==0{goto my
}
mz:Px= *_i32(a,uint32(b)+uint32(_consts[307]))
*_i32(a,uint32(b)+28)=Px
Py= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(b)+24)=Py
vG=b+28
vH=b+24
vI= *_i32(a,uint32(l0)+uint32(_consts[277]))
jS= *_i32(a,uint32(l0)+uint32(_consts[275]))
if 3<=jS{goto mA
}
if jS<=0{goto cU
}
if 39<=uint32(vI-1){goto mB
}
fA=12
mC:vU=3
vV=fA<<1
vW=int32(*_i16(a,uint32(x)))
vX=vW>>31
vY=vW^vX-vX
if vV<=vY{bz=vU
goto E
}
vZ=int32(*_i16(a,uint32(x)+2))
v0=vZ>>31
v1=vZ^v0-v0
if uint32(vV)<=uint32(v1){bz=vU
goto E
}
v2=2
if fA<=vY{bz=v2
goto E
}
if fA<=v1{bz=v2
goto E
}
cU:v3= *_i32(a,uint32(l0)+uint32(_consts[278]))
if 2<=v3{goto mD
}
if v3!=1{goto j
}
if fz==0{goto j
}
PE=int32(*_u16(a,uint32(vG)))
if PE!=0{goto j
}
PF=int32(*_u16(a,uint32(vG)+2))
if PF!=0{goto j
}
PG=int32(*_u16(a,uint32(vH)))
if PG!=0{goto j
}
PH=int32(*_u16(a,uint32(vH)+2))
if PH==0{goto cV
}
j:PI=int32(*_u8(a,uint32(l0)+uint32(_consts[279])))
bz=PI
E:jV=bz
cW: *_u8(a,uint32(b)+uint32(_consts[315]))=uint8(jV)
mE:PJ=int32(*_u16(a,uint32(x)))
v5=3
PK=PJ<<(uint(v5)%32)
*_u16(a,uint32(b)+uint32(_consts[316]))=uint16(PK)
PL=int32(*_u16(a,uint32(x)+2))
PM=PL<<(uint(v5)%32)
*_u16(a,uint32(b)+uint32(_consts[317]))=uint16(PM)
PN=int32(*_u8(a,uint32(l0)+uint32(_consts[318])))
if PN!=1{goto be
}
PO= *_i32(a,uint32(l2)+uint32(_consts[162]))
if PO<64{goto be
}
if fz!=0{goto cX
}
PP= *_i32(a,uint32(l2)+uint32(_consts[82]))
if uint32(PP)<3{goto cX
}
PQ= *_i32(a,uint32(l2)+uint32(_consts[49]))
if 99<uint32(PQ){goto be
}
cX:PR= *_i32(a,uint32(b)+uint32(_consts[316]))
*_i32(a,uint32(b)+16)=PR
PS=Fn29285(m,f,v,b+52848,b+16,b+53168,x,b+52680,A+iW,0)
a=m.M
PT=m.ExcPending
if PT!=0{goto a
}
mF:v6= *_i32(a,uint32(l2)+uint32(_consts[284]))
PY= *_i32(a,uint32(v6)+uint32(_consts[285]))
PZ=m.G0
v7=16
dd=PZ-v7
m.G0=dd
P0=int32(*_u16(a,uint32(x)))
P1=int32(*_u16(a,uint32(b)+uint32(_consts[307])))
P2=P0-P1
*_u16(a,uint32(dd)+12)=uint16(P2)
P3=int32(*_u16(a,uint32(x)+2))
P4=int32(*_u16(a,uint32(b)+uint32(_consts[308])))
P5=P3-P4
*_u16(a,uint32(dd)+14)=uint16(P5)
P6=Fn29264(m,dd+12,v6,PY)
a=m.M
m.G0=dd+v7
jW=(P6*108- -64)>>7
goto mk
mw:if uint32(vz*40)<435869{fz=vE
goto cT
}
goto mx
my:Pw= *_i32(a,uint32(l0)+uint32(_consts[278]))
if Pw==0{goto mE
}
goto mz
cV:jV=2
goto cW
mA:jT=2
vJ=6
if uint32(vJ)<uint32(c){goto mG
}
vK=vJ
mH:if 9<uint32(c){goto mI
}
vL=vK
mJ:if uint32(vI-1)<39{goto mK
}
vM=vL
mL:Pz= *_i32(a,uint32(l0)+uint32(_consts[62]))
PA= *_i32(a,uint32(l0)+uint32(_consts[61]))
vN=int32(uint32(vM)>>(uint(base.B2i32(Pz*PA<76801))%32))
vO=int32(*_i16(a,uint32(x)))
vP=vO>>31
if uint32(vN)<=uint32(vO^vP-vP){bz=jT
goto E
}
vQ=int32(*_i16(a,uint32(x)+2))
vR=vQ>>31
if uint32(vQ^vR-vR)<uint32(vN){goto cU
}
bz=jT
goto E
mG:vK=4
goto mH
mI:vL=jT
goto mJ
mK:vM=12
goto mL
mB:vS=jS-1
if 9<=uint32(c){jU=vS*12+25572000
goto cY
}
vT=vS*12
if 6<=uint32(c){jU=vT+25572004
goto cY
}
jU=vT+25572008
cY:PB= *_i32(a,uint32(jU))
fA=PB
goto mC
mD:if uint32(c)<7{goto j
}
PC= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 1<uint32(PC){goto j
}
PD= *_i32(a,uint32(l2)+uint32(_consts[162]))
if uint32(PD)<64{goto j
}
v4= *_i32(a,uint32(l2)+uint32(_consts[49]))
if uint32(v4)<500{goto mM
}
if 5000<=uint32(v4){goto j
}
goto cV
mM:jV=3
goto cW
be:PU= *_i32(a,uint32(l0)+uint32(_consts[282]))
PV= *_i32(a,uint32(b)+uint32(_consts[316]))
*_i32(a,uint32(b)+20)=PV
PW=m.T0[PU].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,v,b+52848,b+20,b+53168,x,b+52680,A+iW,0)
a=m.M
PX=m.ExcPending
if PX!=0{goto a
}
goto mF
ll:if uint32(D)<=uint32(w){goto bf
}
if de==wa-104{goto bf
}
Qb=int32(*_u8(a,uint32(de+(I+(b+3040)))))
if Qb==0{goto bf
}
Qc= *_i32(a,uint32(bA))
Qd= *_i32(a,uint32(jY))
if Qc==Qd{i=g
j=q
k=h
l=e
n=o
goto b
}
bf:jY=jY+32
de=de+8
goto lk
lm:Qk=int32(*_u8(a,uint32(l2)+uint32(_consts[262])))
if Qk==0{goto lo
}
goto ln
lp:Qo= *_i32(a,uint32(v8+fu<<2))
*_i32(a,uint32(t)+12)=Qo
goto lq
lr: *_i32(a,uint32(b)+3148)=b+52340
goto cK
lt:wc= -1
goto lv
lu:fB=fB+1
fC=fC+12
goto ls
B:wk=b3
goto ly
lw:wj=wh
goto lx
aq:b3=1
goto B
lz:wm=Fn26998(m,v,f,fD+4,fD+68)
a=m.M
*_i32(a,uint32(fD))=wm
wn=wm
goto lA
lB:ws=wq
goto lC
lD:QL=int32(*_u8(a,uint32(t)+10))
j1=base.B2i32(QL&7!=0)
goto lE
w:dq= *_i32(a,uint32(b)+uint32(_consts[304]))
yj=base.B2i32(uint32(D)<=uint32(w))
if yj==0{goto mN
}
if uint32(dq)<=uint32(df){goto bg
}
if S==0{i=g
j=q
k=h
l=e
n=o
goto b
}
yk= *_i32(a,uint32(b)+3148)
if yk==0{i=g
j=q
k=h
l=e
n=o
goto b
}
*_i32(a,uint32(yk)+8)=0
i=g
j=q
k=h
l=e
n=o
goto b
lF:QN= *_i32(a,uint32(l0)+uint32(_consts[319]))
QO= *_i32(a,uint32(l2)+uint32(_consts[41]))
dg= *_i32(a,uint32(QO))
Zg= *_i64(a,uint32(b)+192)
j2=0
base.MemoryFill(m,b+53008,j2,int32(160))
*_i32(a,uint32(b)+uint32(_consts[218]))=j2
QP= *_i32(a,uint32(b)+3148)
j3=base.B2i32(uint32(D)<=uint32(w))
if j3==j2{goto mO
}
mP:j8=0
QZ= *_i32(a,uint32(b)+uint32(_consts[304]))
fG= -160
di=25572032
fH=j8
gI=9223372036854775807
bB= -1
aD=QP
fI=QZ
dj=j8
fJ=j8
mQ:if fG==0{goto mR
}
Q6= *_i32(a,uint32(l0)+uint32(_consts[319]))
if Q6!=0{goto mS
}
mT:Q9= *_i32(a,uint32(di))
*_i32(a,uint32(dg)+20)=Q9
if j3==0{goto mU
}
kb=0
Fn29655(m,v,f,Q,P,kb,c,kb,kb)
a=m.M
Rj=m.ExcPending
if Rj!=0{goto a
}
mV: *_i32(a,uint32(b)+uint32(_consts[274]))= -1
kc=b+53008+fG
fK=kc+160
if ay!=0{goto mW
}
Fn29639(m,l0,c,l2,f,fK,b+53168,1,0)
a=m.M
Rl=m.ExcPending
if Rl!=0{goto a
}
mX:Rm=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
Rn= *_i32(a,uint32(l0)+uint32(_consts[40]))
Ro=int32(*_u8(a,uint32(Rn)+64))
wQ=0
if Rm!=4{kd=wQ
goto bh
}
Rp= *_i32(a,uint32(l2)+uint32(_consts[41]))
Rq= *_i32(a,uint32(Rp))
b4=0
fL=wQ
mY:if b4==2{kd=fL
goto bh
}
if b4!=0{goto mZ
}
wR=1
m0:if wR==0{kd=fL
goto bh
}
Rr=Fn27144(m,f,b4)
a=m.M
if b4!=0{goto m1
}
wS=20
m2:Rs=int32(*_u8(a,uint32(Rq+wS)))
Rt= *_i32(a,uint32(l2+31608+Rr*12+Rs<<2))
b4=b4+1
fL=Rt+fL
goto mY
mO:ww=dg+8
dh= *_i32(a,uint32(l2)+uint32(_consts[269]))
QQ= *_i32(a,uint32(l2)+280)
QR= *_i32(a,uint32(l2)+284)
*_i32(a,uint32(b)+uint32(_consts[320]))=dh
QS=int32(*_i16(a,uint32(ww)+2))
wx=1
QT= *_i32(a,uint32(b)+uint32(_consts[293]))
QU= *_i32(a,uint32(b)+uint32(_consts[294]))
wy=4
wz=int32(int64(QS<<(uint(wx-QT)%32))+int64(QU<<(uint(wy)%32)))
QV=int32(*_i16(a,uint32(ww)))
QW= *_i32(a,uint32(b)+uint32(_consts[292]))
QX= *_i32(a,uint32(b)+uint32(_consts[295]))
wA=int32(int64(QV<<(uint(wx-QW)%32))+int64(QX<<(uint(wy)%32)))
QY=Fn26782(m,dh)
a=m.M
if QY==0{goto m3
}
wC= *_i32(a,uint32(dh)+4)
mY=base.I64_extend_i32_s(wC)*base.I64_extend_i32_s(wA)+base.I64_extend_i32_s(wC<<3-131072)
if mY<0{goto m4
}
C9=int64(uint64(mY+128)>>8)
m5:wD= *_i32(a,uint32(dh))
mZ=base.I64_extend_i32_s(wD)*base.I64_extend_i32_s(wz)+base.I64_extend_i32_s(wD<<3-131072)
if mZ<0{goto m6
}
Da=int64(uint64(mZ+128)>>8)
m7:wE=base.I32_wrap_i64(Da)
wF=base.I32_wrap_i64(C9)
m8:Zh= *_i64(a,uint32(dh)+8)
*_i64(a,uint32(b)+uint32(_consts[321]))=Zh
wG= *_i32(a,uint32(b)+uint32(_consts[288]))
j4=wF+32
wH=QR<<10+4096
if j4<wH{goto m9
}
wI=wH
na:if j4<wG{goto nb
}
j5=wI
nc: *_i32(a,uint32(b)+uint32(_consts[322]))=j5
wJ= *_i32(a,uint32(b)+uint32(_consts[287]))
j6=wE+32
wK=QQ<<10+4096
if j6<wK{goto nd
}
wL=wK
ne:if j6<wJ{goto nf
}
j7=wL
ng: *_i32(a,uint32(b)+uint32(_consts[323]))=j7
wM=1023
*_i32(a,uint32(b)+uint32(_consts[324]))=j5&wM
*_i32(a,uint32(b)+uint32(_consts[315]))=j7&wM
goto mP
m3:wB=6
wE=wz<<(uint(wB)%32)
wF=wA<<(uint(wB)%32)
goto m8
m4:C9=0-int64(uint64(128-mY)>>8)
goto m5
m6:Da=0-int64(uint64(128-mZ)>>8)
goto m7
m9:wI=j4
goto na
nb:j5=wG
goto nc
nd:wL=j6
goto ne
nf:j7=wJ
goto ng
nh:if QN!=0{goto ni
}
w7=3
nj:if w7<=bB{a3=ai
goto w
}
if j3==0{goto nk
}
kg=0
Fn29655(m,v,f,Q,P,kg,c,kg,kg)
a=m.M
RK=m.ExcPending
if RK!=0{goto a
}
a3=ai
goto w
mR: *_i32(a,uint32(b)+uint32(_consts[304]))=fI
if S==0{goto bi
}
if aD==0{goto bi
}
Q0= *_i32(a,uint32(b)+3148)
if Q0==aD{goto bi
}
*_i32(a,uint32(aD)+8)=0
bi:Q1= *_i32(a,uint32(bB<<2)+uint32(_consts[325]))
*_i32(a,uint32(dg)+20)=Q1
Q2=int32(*_u8(a,uint32(b+52560+bB)))
*_u8(a,uint32(dg)+133)=uint8(Q2)
j9=b+53008+bB*40
Q3= *_i32(a,uint32(j9))
*_i32(a,uint32(b)+200)=Q3
Zi= *_i64(a,uint32(j9)+8)
*_i64(a,uint32(b)+208)=Zi
*_i32(a,uint32(b)+uint32(_consts[305]))=dj
wN=0
*_u8(a,uint32(b)+232)=uint8(base.B2i32(dj|fJ!=wN))
Zj= *_i64(a,uint32(j9)+24)
*_i64(a,uint32(b)+224)=Zj
if S==wN{goto nh
}
wO= *_i32(a,uint32(b)+3148)
Q4= *_i32(a,uint32(wO))
*_i32(a,uint32(l2)+252)=Q4
Q5= *_i32(a,uint32(wO)+4)
*_i32(a,uint32(l2)+268)=Q5
a3=ai
goto w
cZ:fG=fG+40
di=di+4
fH=fH+1
gI=Dd
bB=w2
aD=w3
fI=w4
dj=w5
fJ=w6
goto mQ
mS:Q7=int32(*_u16(a,uint32(di+2)))
Q8=int32(*_u16(a,uint32(di)))
if Q7!=Q8{Dd=gI
w2=bB
w3=aD
w4=fI
w5=dj
w6=fJ
goto cZ
}
goto mT
mU:Ra= *_i32(a,uint32(f)+44)
Rb= *_i32(a,uint32(f)+28)
Rc= *_i32(a,uint32(f)+52)
Rd= *_i32(a,uint32(b)+uint32(_consts[322]))
Re= *_i32(a,uint32(b)+uint32(_consts[323]))
Rf= *_i32(a,uint32(l2)+uint32(_consts[41]))
Rg= *_i32(a,uint32(Rf))
ka= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b)+uint32(_consts[326]))=ka
Zk= *_i64(a,uint32(f)+56)
*_i64(a,uint32(b)+uint32(_consts[327]))=Zk
Zl= *_i64(a,uint32(f)+48)
*_i64(a,uint32(b)+uint32(_consts[328]))=Zl
Rh=int32(*_u8(a,uint32(f)+132))
Ri=int32(*_u8(a,uint32(f)+133))
Fn29653(m,b+52436,Rg+20,Rh,Ri,0)
a=m.M
wP=10
Fn26783(m,Rc+ka*(Rd>>(uint(wP)%32))+Re>>(uint(wP)%32),ka,Rb,Ra,b+52352,b+52848)
a=m.M
goto mV
mW:Fn29638(m,l0,c,Q,P,l2,f,fK,b+52540,1,Zg,b+53168,-1)
a=m.M
Rk=m.ExcPending
if Rk!=0{goto a
}
goto mX
nl:Ru=int32(*_u8(a,uint32(dg)+133))
*_u8(a,uint32(b+52560+fH))=uint8(Ru)
Rv= *_i32(a,uint32(fK))
wT=kd+Rv
*_i32(a,uint32(fK))=wT
Zm= *_i64(a,uint32(kc+168))
Zn=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
Db=Zm<<7+(Zn*base.I64_extend_i32_s(wT)+256)>>9
if gI<=Db{goto nm
}
Rw=int32(*_u8(a,uint32(kc+192)))
Rx= *_i32(a,uint32(b)+uint32(_consts[305]))
Ry= *_i32(a,uint32(b)+uint32(_consts[274]))
if S!=0{goto nn
}
wW=aD
no:Dc=Db
wX=fH
wY=wW
wZ=Ry
w0=Rx
w1=Rw
np:Dd=Dc
w2=wX
w3=wY
w4=wZ
w5=w0
w6=w1
goto cZ
bh:goto nl
mZ:wR=Ro
goto m0
m1:wS=22
goto m2
nm:Dc=gI
wX=bB
wY=aD
wZ=fI
w0=dj
w1=fJ
goto np
nn:ke= *_i32(a,uint32(b)+3148)
if aD!=ke{goto nq
}
nr:fM=0
fN=b+52312
ns:if fM==3{goto nt
}
Rz= *_i32(a,uint32(fN))
if Rz!=0{goto nu
}
*_i32(a,uint32(fN))=1
wU=fM
nv: *_i32(a,uint32(l2)+268)=ap
wV=b+52304+wU*12
RA= *_i32(a,uint32(wV))
*_i32(a,uint32(l2)+252)=RA
wW=wV
goto no
nq:if ke!=0{goto nw
}
nx: *_i32(a,uint32(b)+3148)=aD
goto nr
nw: *_i32(a,uint32(ke)+8)=0
goto nx
nt:wU= -1
goto nv
nu:fM=fM+1
fN=fN+12
goto ns
ni:w7=1
goto nj
nk:RB= *_i32(a,uint32(f)+44)
RC= *_i32(a,uint32(f)+28)
RD= *_i32(a,uint32(f)+52)
RE= *_i32(a,uint32(b)+uint32(_consts[322]))
RF= *_i32(a,uint32(b)+uint32(_consts[323]))
RG= *_i32(a,uint32(l2)+uint32(_consts[41]))
RH= *_i32(a,uint32(RG))
kf= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b)+uint32(_consts[326]))=kf
Zo= *_i64(a,uint32(f)+56)
*_i64(a,uint32(b)+uint32(_consts[327]))=Zo
Zp= *_i64(a,uint32(f)+48)
*_i64(a,uint32(b)+uint32(_consts[328]))=Zp
RI=int32(*_u8(a,uint32(f)+132))
RJ=int32(*_u8(a,uint32(f)+133))
Fn29653(m,b+52436,RH+20,RI,RJ,0)
a=m.M
w8=10
Fn26783(m,RD+kf*(RE>>(uint(w8)%32))+RF>>(uint(w8)%32),kf,RC,RB,b+52352,b+52848)
a=m.M
a3=ai
goto w
cL:if jC&255!=4{goto ny
}
xZ=0
nz:if bw!=0{goto nA
}
kv=0
nB:if j1!=0{goto nC
}
x0=kv
nD:if aX!=0{goto nE
}
x1=kv
nF: *_i32(a,uint32(t)+20)=x1
if uint32(w)<uint32(D){goto nG
}
kB=0
Fn29655(m,v,f,Q,P,kB,c,kB,kB)
a=m.M
Tc=m.ExcPending
if Tc!=0{goto a
}
nH:if ay!=0{goto nI
}
Fn29639(m,l0,c,l2,f,cL,b+52544,0,b+52540)
a=m.M
Te=m.ExcPending
if Te!=0{goto a
}
a3=ai
goto w
C:xf=b6
goto lI
lG:xe=xc
goto lH
ar:b6=1
goto C
lK:xh=xg
goto lL
lM:xn=w9
goto lN
lP:base.MemoryCopy(m,s,b+52848,int32(160))
km=b+53168+b8*40
R2= *_i32(a,uint32(km))
*_i32(a,uint32(b)+200)=R2
Zq= *_i64(a,uint32(km)+8)
*_i64(a,uint32(b)+208)=Zq
Zr= *_i64(a,uint32(km)+24)
*_i64(a,uint32(b)+224)=Zr
*_i32(a,uint32(b)+uint32(_consts[305]))=b9
xp=0
*_u8(a,uint32(b)+232)=uint8(base.B2i32(dk|b9!=xp))
if b8<=xp{goto nJ
}
nK:R4= *_i32(a,uint32(fE))
*_i32(a,uint32(bA))=R4
a3=a2
goto w
nJ:kn=0
Fn29655(m,v,f,Q,P,kn,c,kn,kn)
a=m.M
R3=m.ExcPending
if R3!=0{goto a
}
goto nK
bj:if dQ<=gJ{gK=dQ
fU=b8
fV=dk
fW=b9
fX=fT
goto bb
}
SS=int32(*_u8(a,uint32(kl)))
ST= *_i32(a,uint32(b)+uint32(_consts[305]))
base.MemoryCopy(m,b+52848,s,int32(160))
gK=gJ
fU=b7
fV=SS
fW=ST
fX=fT
goto bb
lR: *_i32(a,uint32(s)+20)=xn&255*65537
Si=3
*_u8(a,uint32(s)+60)=uint8(Si)
xv=0
xw=base.B2i32(kk==xv)
if xw==xv{goto nL
}
nM:if xw==0{goto nN
}
nO:fR=int32(*_u8(a,uint32(s)+25))
if 2<=uint32(fR){goto nP
}
xQ=fR
nQ:Sp=int32(*_i16(a,uint32(s)+8))
Sq=int32(*_i16(a,uint32(s)+10))
Sr=Fn26225(m,xQ,b+52784,b+52720,c,Sp,Sq,kj,Q,P)
a=m.M
if Sr!=0{gJ=9223372036854775807
fT=a2
goto bj
}
Ss=int32(*_u8(a,uint32(s)+2))
if Ss!=16{kt=a2
goto c0
}
xR= *_i32(a,uint32(s)+8)
base.MemoryCopy(m,b+52684,kj,int32(36))
St=int32(*_u8(a,uint32(s)+25))
Su= *_i32(a,uint32(l2)+uint32(_consts[41]))
ks= *_i32(a,uint32(Su))
Sv=int32(*_u16(a,uint32(ks)+155))
Sw=int32(*_u8(a,uint32(ks)+2))
Fn27629(m,b+52680,0,ks+16,int32(uint32(Sv)>>4)&3+base.B2i32(uint32((Sw-21)&255)<2),l2+11376)
a=m.M
xS=b+52560
Fn29261(m,xS,l0,l2,c,b+52680,0)
a=m.M
Sx=int32(*_u8(a,uint32(l0)+uint32(_consts[329])))
Sy= *_i32(a,uint32(l0)+uint32(_consts[330]))
Fn29297(m,f,v,xS,c,xl,xj,ki,Sx,Sy)
a=m.M
Sz=m.ExcPending
if Sz!=0{goto a
}
xT= *_i32(a,uint32(s)+8)
SA= *_i32(a,uint32(b)+uint32(_consts[331]))
if xT==SA{gK=dQ
fU=b8
fV=dk
fW=b9
fX=a2
goto bb
}
if xR!=xT{goto nR
}
*_i32(a,uint32(s)+8)=xR
base.MemoryCopy(m,kj,b+52684,int32(36))
*_u8(a,uint32(s)+25)=uint8(St)
kt=a2
c0:ku=0
SK= *_i32(a,uint32(l0)+uint32(_consts[40]))
SL=int32(*_u8(a,uint32(SK)+77))
if SL!=0{goto nS
}
xW=2
nT:Fn29655(m,v,f,Q,P,ku,c,ku,xW)
a=m.M
SM=m.ExcPending
if SM!=0{goto a
}
if ay!=0{goto nU
}
xX=0
Fn29639(m,l0,c,l2,f,s8,xX,1,xX)
a=m.M
SO=m.ExcPending
if SO!=0{goto a
}
nV:Zw= *_i64(a,uint32(b)+uint32(_consts[332]))
SP= *_i32(a,uint32(b)+uint32(_consts[333]))
SQ=int32(*_u8(a,uint32(s)+24))
SR= *_i32(a,uint32(l2+c*12+31168+SQ<<2))
xY=SP+SR
*_i32(a,uint32(b)+uint32(_consts[333]))=xY
Zx=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
gJ=Zw<<7+(Zx*base.I64_extend_i32_s(xY)+256)>>9
fT=kt
goto bj
lQ:fP=0
*_i32(a,uint32(s)+20)=fP
Fn29655(m,v,f,Q,P,fP,c,fP,fP)
a=m.M
R6=m.ExcPending
if R6!=0{goto a
}
if ay!=0{goto nW
}
xq=0
Fn29639(m,l0,c,l2,f,b+53168,xq,1,xq)
a=m.M
R8=m.ExcPending
if R8!=0{goto a
}
nX:R9=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
Sa= *_i32(a,uint32(l0)+uint32(_consts[40]))
Sb=int32(*_u8(a,uint32(Sa)+64))
xr=0
if R9!=4{ko=xr
goto bk
}
Sc= *_i32(a,uint32(l2)+uint32(_consts[41]))
Sd= *_i32(a,uint32(Sc))
ca=0
fQ=xr
nY:if ca==2{ko=fQ
goto bk
}
if ca!=0{goto nZ
}
xs=1
n0:if xs==0{ko=fQ
goto bk
}
Se=Fn27144(m,f,ca)
a=m.M
if ca!=0{goto n1
}
xt=20
n2:Sf=int32(*_u8(a,uint32(Sd+xt)))
Sg= *_i32(a,uint32(l2+31608+Se*12+Sf<<2))
ca=ca+1
fQ=Sg+fQ
goto nY
nW:Fn29638(m,l0,c,Q,P,l2,f,b+53168,b+52540,1,De,0,-1)
a=m.M
R7=m.ExcPending
if R7!=0{goto a
}
goto nX
n3:Sh= *_i32(a,uint32(b)+uint32(_consts[274]))
xu=ko+Sh
*_i32(a,uint32(b)+uint32(_consts[274]))=xu
Zs= *_i64(a,uint32(b)+uint32(_consts[334]))
Zt=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
gJ=Zs<<7+(Zt*base.I64_extend_i32_s(xu)+256)>>9
fT=a2
goto bj
bk:goto n3
nZ:xs=Sb
goto n0
n1:xt=22
goto n2
nL:base.MemoryCopy(m,b+52784,xl,kk)
goto nM
nN:base.MemoryCopy(m,b+52720,xj,kk)
goto nO
nP:xx=b+52784
xy=b+52720
xz=int32(*_u8(a,uint32(c)+uint32(_consts[335])))
xA=int32(*_u8(a,uint32(c)+uint32(_consts[336])))
if uint32(xA)<uint32(xz){goto n4
}
kp=xA
n5:if uint32(kp)<=16{goto n6
}
kq=kp
n7:if 112<=uint32(kq){goto n8
}
xB=kq
n9:xC=0
if xC<fR{goto oa
}
xD=xC
ob:dl=xy
dm=xx
fS=0
dn=0
oc:if base.B2i32(fS==xD)==0{goto od
}
xO=1
xP=dn&255
if uint32(xP)<=uint32(xO){goto oe
}
kr=xP
of: *_u8(a,uint32(s)+25)=uint8(kr)
xQ=kr
goto nQ
n4:kp=xz
goto n5
n6:kq=16
goto n7
n8:xB=112
goto n9
oa:xD=fR
goto ob
od:xE=4
Sj= *_i32(a,uint32(dl+xE))
Sk= *_i32(a,uint32(dm+xE))
Sl=int32(*_i16(a,uint32(fO)))
xF=Sj-(Sk+Sl)
xG=31
xH=xF>>(uint(xG)%32)
Sm= *_i32(a,uint32(dl))
Sn= *_i32(a,uint32(dm))
So=int32(*_i16(a,uint32(fO)+2))
xI=Sm-(Sn+So)
xJ=xI>>(uint(xG)%32)
if uint32(xF^xH-xH+(xI^xJ-xJ))<=uint32(xB){goto og
}
xM=dn
oh:xN=8
dl=dl+xN
dm=dm+xN
fS=fS+1
dn=xM
goto oc
og:xK=dn&255
if xK!=fS{goto oi
}
oj:xM=dn+1
goto oh
oi:xL=xK<<3
Zu= *_i64(a,uint32(dm))
*_i64(a,uint32(xx+xL))=Zu
Zv= *_i64(a,uint32(dl))
*_i64(a,uint32(xy+xL))=Zv
goto oj
oe:kr=xO
goto of
nR:xU= *_i32(a,uint32(l2)+uint32(_consts[284]))
SB= *_i32(a,uint32(xU)+uint32(_consts[285]))
SC=m.G0
xV=16
do=SC-xV
m.G0=do
SD=int32(*_u16(a,uint32(fO)))
SE=int32(*_u16(a,uint32(b)+uint32(_consts[331])))
SF=SD-SE
*_u16(a,uint32(do)+12)=uint16(SF)
SG=int32(*_u16(a,uint32(fO)+2))
SH=int32(*_u16(a,uint32(b)+uint32(_consts[337])))
SI=SG-SH
*_u16(a,uint32(do)+14)=uint16(SI)
SJ=Fn29264(m,do+12,xU,SB)
a=m.M
m.G0=do+xV
kt=(SJ*108- -64)>>7
goto c0
nS:xW=ku
goto nT
nU:Fn29638(m,l0,c,Q,P,l2,f,s8,b+52540,1,De,0,-1)
a=m.M
SN=m.ExcPending
if SN!=0{goto a
}
goto nV
ny:xZ=jC<<16|jC
goto nz
nA:kv=xZ
goto nB
nC:x0=az<<16|az
goto nD
nE:x1=x0
goto nF
nG:dp= *_i32(a,uint32(l2)+uint32(_consts[269]))
SU= *_i32(a,uint32(l2)+280)
SV= *_i32(a,uint32(l2)+284)
*_i32(a,uint32(b)+uint32(_consts[320]))=dp
SW=int32(*_i16(a,uint32(fE)+2))
x2=1
SX= *_i32(a,uint32(b)+uint32(_consts[293]))
SY= *_i32(a,uint32(b)+uint32(_consts[294]))
x3=4
x4=int32(int64(SW<<(uint(x2-SX)%32))+int64(SY<<(uint(x3)%32)))
SZ=int32(*_i16(a,uint32(fE)))
S0= *_i32(a,uint32(b)+uint32(_consts[292]))
S1= *_i32(a,uint32(b)+uint32(_consts[295]))
x5=int32(int64(SZ<<(uint(x2-S0)%32))+int64(S1<<(uint(x3)%32)))
S2=Fn26782(m,dp)
a=m.M
if S2==0{goto ok
}
x7= *_i32(a,uint32(dp)+4)
m0=base.I64_extend_i32_s(x7)*base.I64_extend_i32_s(x5)+base.I64_extend_i32_s(x7<<3-131072)
if m0<0{goto ol
}
Df=int64(uint64(m0+128)>>8)
om:x8= *_i32(a,uint32(dp))
m1=base.I64_extend_i32_s(x8)*base.I64_extend_i32_s(x4)+base.I64_extend_i32_s(x8<<3-131072)
if m1<0{goto on
}
Dg=int64(uint64(m1+128)>>8)
oo:x9=base.I32_wrap_i64(Dg)
ya=base.I32_wrap_i64(Df)
op:Zy= *_i64(a,uint32(dp)+8)
*_i64(a,uint32(b)+uint32(_consts[211]))=Zy
yb= *_i32(a,uint32(b)+uint32(_consts[288]))
kw=ya+32
yc=SV<<10+4096
if kw<yc{goto oq
}
yd=yc
or:if kw<yb{goto os
}
kx=yd
ot: *_i32(a,uint32(b)+uint32(_consts[338]))=kx
ye= *_i32(a,uint32(b)+uint32(_consts[287]))
ky=x9+32
yf=SU<<10+4096
if ky<yf{goto ou
}
yg=yf
ov:if ky<ye{goto ow
}
kz=yg
ox: *_i32(a,uint32(b)+uint32(_consts[339]))=kz
yh=1023
*_i32(a,uint32(b)+uint32(_consts[340]))=kx&yh
*_i32(a,uint32(b)+uint32(_consts[280]))=kz&yh
S3= *_i32(a,uint32(f)+44)
S4= *_i32(a,uint32(f)+28)
S5= *_i32(a,uint32(f)+52)
S6= *_i32(a,uint32(b)+uint32(_consts[338]))
S7= *_i32(a,uint32(b)+uint32(_consts[339]))
S8= *_i32(a,uint32(l2)+uint32(_consts[41]))
S9= *_i32(a,uint32(S8))
kA= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b)+uint32(_consts[326]))=kA
Zz= *_i64(a,uint32(f)+56)
*_i64(a,uint32(b)+uint32(_consts[327]))=Zz
ZA= *_i64(a,uint32(f)+48)
*_i64(a,uint32(b)+uint32(_consts[328]))=ZA
Ta=int32(*_u8(a,uint32(f)+132))
Tb=int32(*_u8(a,uint32(f)+133))
Fn29653(m,b+52436,S9+20,Ta,Tb,0)
a=m.M
yi=10
Fn26783(m,S5+kA*(S6>>(uint(yi)%32))+S7>>(uint(yi)%32),kA,S4,S3,b+52352,b+53008)
a=m.M
goto nH
ok:x6=6
x9=x4<<(uint(x6)%32)
ya=x5<<(uint(x6)%32)
goto op
ol:Df=0-int64(uint64(128-m0)>>8)
goto om
on:Dg=0-int64(uint64(128-m1)>>8)
goto oo
oq:yd=kw
goto or
os:kx=yb
goto ot
ou:yg=ky
goto ov
ow:kz=ye
goto ox
nI:ZB= *_i64(a,uint32(b)+192)
Fn29638(m,l0,c,Q,P,l2,f,cL,b+52540,0,ZB,b+52544,df)
a=m.M
Td=m.ExcPending
if Td!=0{goto a
}
a3=ai
goto w
bg:if I!=1{goto oy
}
m2= *_i64(a,uint32(b)+224)
Tg= *_i32(a,uint32(bA))
if Tg!=0{dR=m2
bC=o
goto c1
}
ZD=int64(*_u8(a,uint32(c)+uint32(_consts[87])))
ZE=int64(*_u8(a,uint32(c)+uint32(_consts[88])))
dR=m2
bC=base.I32_wrap_i64(m2>>(uint(ZD+ZE)%64))
c1:fY= *_i32(a,uint32(l0)+uint32(_consts[341]))
if fY==0{goto c2
}
ZF= *_i64(a,uint32(b)+192)
yl=int32(*_u8(a,uint32(c)+uint32(_consts[342])))
if fY!=4{goto oz
}
switch J-13{case 0,3:goto oA
default:}
oz:if fY<=0{goto oB
}
ym=fY<<5+yl<<3+25572064
oC:aaD= *_f64(a,uint32(ym))
if base.F64_lt(base.F64_convert_i64_s(ZF),base.F64_mul(aaD,base.F64_convert_i64_s(dR)))!=0{yn=1
goto oD
}
oB:yn=0
oD:if yn==0{goto c2
}
if S==0{i=g
j=q
k=h
l=e
n=bC
goto b
}
yo= *_i32(a,uint32(b)+3148)
if yo==0{i=g
j=q
k=h
l=e
n=bC
goto b
}
*_i32(a,uint32(yo)+8)=0
i=g
j=q
k=h
l=e
n=bC
goto b
mN: *_i32(a,uint32(b+jX+A+600))=dq
Tf= *_i32(a,uint32(bA))
if Tf!=0{goto bg
}
*_i32(a,uint32(A+s7))=dq
goto bg
oy:ZC= *_i64(a,uint32(b)+224)
dR=ZC
bC=o
goto c1
c2:yp=0
yq= *_i32(a,uint32(l2)+uint32(_consts[119]))
yr= *_i32(a,uint32(l2)+uint32(_consts[120]))
if yr!=0{goto oE
}
ys=yp
oF:if yq!=0{goto oG
}
yt=yp
oH:yu=l2+31800+(yt+ys)<<3
kC= *_i32(a,uint32(yu)+4)
kD= *_i32(a,uint32(b)+uint32(_consts[305]))
if kD!=0{goto oI
}
yw= *_i32(a,uint32(yu))
Tj=int32(*_u8(a,uint32(t)+133))
Fn29648(m,l2,cL,b+52536,c,Tj)
a=m.M
gL= *_i64(a,uint32(b)+224)
Tk=int32(*_u8(a,uint32(b)+232))
if Tk!=0{goto oJ
}
m4= *_i64(a,uint32(b)+208)
Di=7
ZG=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
kE= *_i32(a,uint32(b)+200)
if m4<<(uint(Di)%64)+(ZG*base.I64_extend_i32_s(kE)+256)>>9<gL<<(uint(Di)%64){goto oK
}
Tl= *_i32(a,uint32(eV))
*_i32(a,uint32(b)+uint32(_consts[343]))=Tl
Tm= *_i32(a,uint32(eV)+3)
*_i32(a,uint32(b)+uint32(_consts[344]))=Tm
ZH= *_i64(a,uint32(b)+216)
Tn= *_i32(a,uint32(b)+204)
yx=yw+kE
Dj=m4
Dk=gL
Dl=ZH
yy=Tn
oL:yz=1
*_u8(a,uint32(b)+232)=uint8(yz)
*_i32(a,uint32(b)+200)=kC
*_i64(a,uint32(b)+208)=gL
yC=kC
yD=yy
Dm=gL
dr=yx
Dn=Dj
Do=Dk
Dp=Dl
yE=yz
oM:yF=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if yF==0{goto oN
}
oO:Tp= *_i32(a,uint32(l2)+1584)
Tq= *_i32(a,uint32(l2)+1580)
Tr=int32(*_u8(a,uint32(Tp+(iZ+Tq<<1))))
if yF!=0{goto oP
}
oQ:Tt=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if Tt!=0{goto oR
}
oS:ZI=Fn29649(m,l0,Tr&255,l2,f,b+53008,1,2)
a=m.M
Tv=m.ExcPending
if Tv!=0{goto a
}
gM= *_i64(a,uint32(b)+uint32(_consts[280]))
ZJ= *_i64(a,uint32(l2)+uint32(_consts[201]))
if gM<ZJ{goto oT
}
oU:ZK= *_i64(a,uint32(b)+224)
*_i64(a,uint32(b)+224)=ZK+ZI
yI=int32(*_u8(a,uint32(b)+uint32(_consts[345])))
fZ=int32(*_u8(a,uint32(b)+232))
if fZ==0{f0=fZ
goto bl
}
if yI&255!=0{f0=fZ
goto bl
}
if dr==2147483647{f0=fZ
goto bl
}
Tw= *_i32(a,uint32(b)+uint32(_consts[343]))
*_i32(a,uint32(eV))=Tw
Tx= *_i32(a,uint32(b)+uint32(_consts[344]))
*_i32(a,uint32(eV)+3)=Tx
*_i64(a,uint32(b)+224)=Do
*_i64(a,uint32(b)+216)=Dp
*_i64(a,uint32(b)+208)=Dn
*_i32(a,uint32(b)+204)=yD
*_i32(a,uint32(b)+200)=dr
f0=0
bl:if yj==0{goto oV
}
oW:ZL= *_i64(a,uint32(b)+208)
Dq=ZL+gM
*_i64(a,uint32(b)+208)=Dq
yJ=0
yK=base.B2i32(f0!=yJ)&base.B2i32(yI&255!=yJ)
*_u8(a,uint32(b)+232)=uint8(yK)
Ty= *_i32(a,uint32(b)+200)
Tz= *_i32(a,uint32(b)+uint32(_consts[211]))
kF=Ty+Tz
m6=Dq
kG=dr
f1=yK
c3:yL=kF+a3
*_i32(a,uint32(b)+200)=yL
if e6==0{goto oX
}
yY= *_i32(a,uint32(bA))
yZ=15
if J==yZ{f8=yZ
goto c4
}
TH= *_i32(a,uint32(b+1656+A))
if TH!=yY{f8=ah
goto c4
}
TI= *_i32(a,uint32(b+jX+A+2360))
y0=TI+a3
TJ= *_i32(a,uint32(b+2840+A))
switch J-14{case 0,2:goto oY
default:zc=y0
}
oZ:if TJ<zc{goto o0
}
zd=ah
o1:f8=zd
c4:TR= *_i32(a,uint32(b+2360+f8&255<<5+A))
if yY!=0{goto c5
}
if dq== -1{goto c5
}
*_i32(a,uint32(A+s7))=dq
c5:ze=TR
kL=f8
o2:TS= *_i32(a,uint32(A+cH))
zf=TS+(ze+yL)
*_i32(a,uint32(b)+200)=zf
ZM=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
V=m6<<7+(ZM*base.I64_extend_i32_s(zf)+256)>>9
*_i64(a,uint32(b)+216)=V
a4=kL&255
if uint32(D)<=uint32(w){as=a4
bG=V
goto F
}
TT= *_i32(a,uint32(l0)+uint32(_consts[96]))
if TT!=1{as=a4
bG=V
goto F
}
zg=O+a4<<5+A
kM=int32(*_i16(a,uint32(zg)+2))
kN=int32(*_i16(a,uint32(zg)))
zh= *_i32(a,uint32(l2)+uint32(_consts[49]))
if a4==16{goto o3
}
if 149<uint32(zh){as=a4
bG=V
goto F
}
TV= *_i32(a,uint32(l0)+uint32(_consts[346]))
if TV<8{as=a4
bG=V
goto F
}
zt=65
if base.B2i32(4294967166<uint32(kM-zt))&base.B2i32(4294967167<=uint32(kN-zt))!=0{as=a4
bG=V
goto F
}
ga=a4
dS=V>>2+V
bm: *_i64(a,uint32(b)+216)=dS
as=ga
bG=dS
F:kX=1
*_u8(a,uint32(wa+bP+I))=uint8(kX)
*_u8(a,uint32(bP+as<<3+I))=uint8(kX)
if h&kX!=0{goto o4
}
kY=0
o5:zA= *_i32(a,uint32(l2)+uint32(_consts[200]))
if zA==0{ds=e
goto c6
}
if I!=1{ds=e
goto c6
}
TW= *_i32(a,uint32(O+as<<5)+4)
TX= *_i32(a,uint32(l2)+uint32(_consts[258]))
if TW==TX{goto o6
}
zB=e
o7:ds=zB
c6:ZN= *_i64(a,uint32(b)+256)
if bG<ZN{goto o8
}
if S==0{goto c7
}
zI= *_i32(a,uint32(b)+3148)
if zI==0{goto c7
}
*_i32(a,uint32(zI)+8)=0
c7:cc=g
c8:if cc==0{goto o9
}
if w==0{goto pa
}
pb:T9=1
*_u8(a,uint32(l2)+uint32(_consts[74]))=uint8(T9)
if zA==0{dt=cc
goto aO
}
if ds!=0{dt=cc
goto aO
}
zJ=0
pc:i=cc
j=q
k=kY
l=zJ
n=bC
goto b
oA:ym=yl<<3+25572224
goto oC
oE:Th=int32(*_u8(a,uint32(yr)+132))
ys=Th
goto oF
oG:Ti=int32(*_u8(a,uint32(yq)+132))
yt=Ti
goto oH
oI:yv=1
*_u8(a,uint32(b)+232)=uint8(yv)
Dh=dR<<4
*_i64(a,uint32(b)+208)=Dh
kF=kC
m6=Dh
kG=2147483647
f1=yv
goto c3
oK:yA=yw+kE
*_i32(a,uint32(b)+200)=yA
m5=9223372036854775807
yB=0
yC=yA
yD=yB
Dm=m4
dr=2147483647
Dn=m5
Do=m5
Dp=m5
yE=yB
goto oM
oJ:m3=9223372036854775807
yx=2147483647
Dj=m3
Dk=m3
Dl=m3
yy=0
goto oL
oN:To=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if To==0{kF=yC
m6=Dm
kG=dr
f1=yE
goto c3
}
goto oO
oP:yG=1
Fn29655(m,v,f,Q,P,0,c,yG,yG)
a=m.M
Ts=m.ExcPending
if Ts!=0{goto a
}
goto oQ
oR:yH=2
Fn29655(m,v,f,Q,P,0,c,yH,yH)
a=m.M
Tu=m.ExcPending
if Tu!=0{goto a
}
goto oS
oT: *_i64(a,uint32(l2)+uint32(_consts[201]))=gM
goto oU
oV: *_i64(a,uint32(b-552+J<<6+I<<3))=gM
goto oW
oX:TA=Fn29628(m,v9)
a=m.M
yM=iY+TA<<1
TB=int32(*_i8(a,uint32(v9)+1))
if 0<TB{goto pd
}
yS=yM
pe:f2=int32(*_i16(a,uint32(yS)))
yT=(J-17)&255
if uint32(yT)<=7{goto pf
}
yU=f2&7
if J==16{goto pg
}
yV=3
yW=int32(uint32(f2)>>(uint(yV)%32))&1
yX= *_i32(a,uint32(y+yU<<(uint(yV)%32))+uint32(_consts[212]))
if J==15{goto ph
}
TF= *_i32(a,uint32(y+int32(uint32(f2)>>1)&120+base.B2i32(J!=13)<<2)+uint32(_consts[213]))
TG= *_i32(a,uint32(y+yW<<3)+uint32(_consts[214]))
f3=TF+(TG+yX)
bn:ze=f3
kL=ah
goto o2
pd:yN=int32(*_u16(a,uint32(yM)))
yO=7
yP=4
yQ=yN&yO
if uint32(yP)<=uint32(yQ){goto pi
}
yR=yQ
pj:yS=int32(uint32(yN)>>5)&yO*10+yR<<1+25571840
goto pe
pi:yR=yP
goto pj
pf:TC= *_i32(a,uint32(y+f2<<5+yT<<2)+uint32(_consts[215]))
f3=TC
goto bn
pg:TD= *_i32(a,uint32(y+yU<<3)+uint32(_consts[216]))
f3=TD
goto bn
ph:TE= *_i32(a,uint32(y+yW<<3)+uint32(_consts[217]))
f3=TE+yX
goto bn
oY:TK=255
*_u8(a,uint32(b)+uint32(_consts[210]))=uint8(TK)
*_u8(a,uint32(b)+uint32(_consts[211]))=uint8(I)
f4=int32(*_i8(a,uint32(b)+uint32(_consts[211])))
f5=int32(*_i8(a,uint32(b)+uint32(_consts[210])))
if f5<=0{kH=f4
goto bo
}
y1=5
if base.B2i32(f4<y1)&base.B2i32(uint32(y1)<=uint32(f5))!=0{goto c9
}
cb=0
pk:if cb==9{goto c9
}
TL=int32(*_u8(a,uint32(cb)+uint32(_consts[247])))
if TL==f4&255{goto pl
}
pm:cb=cb+1
goto pk
pn:y3=0
f6=y3
kI=y3
po:y4=s2+y2<<3+f6<<1
kJ=f6
y5=l2+28428+f6<<2
pp:if kJ==2{zb=kI
goto pq
}
y6=y5+4
kK=y4+2
f7=kJ+1
TN=int32(*_u8(a,uint32(iX+y2)))
if uint32(TN)<=uint32(f7){y4=kK
kJ=f7
y5=y6
goto pp
}
y7=int32(*_u16(a,uint32(kK)))
TO=base.B2i32(uint32(y7)<640)
if uint32(y7)<640{goto pr
}
y8=0
ps:TP=int32(*_u16(a,uint32(kK-2)))
if 639<uint32(TP){goto pt
}
y9=y8
pu:TQ= *_i32(a,uint32(y6+y9<<3))
za=TQ+kI
if f7!=1{f6=f7
kI=za
goto po
}
zb=za
pq:zc=y0+zb
goto oZ
bo:y2=base.I32_extend8_s(kH)
goto pn
c9:kH=f5<<2+f4-13
goto bo
pv:kH=cb+20
goto bo
pl:TM=int32(*_u8(a,uint32(cb)+uint32(_consts[251])))
if TM==f5&255{goto pv
}
goto pm
pr:y8=2
goto ps
pt:y9=TO
goto pu
o0:zd=15
goto o1
o3:if 299<uint32(zh){goto bp
}
if uint32(c)<12{goto bp
}
TU= *_i32(a,uint32(l2)+uint32(_consts[82]))
if TU==4{goto bp
}
zi=17
if base.B2i32(4294967262<uint32(kM-zi))&base.B2i32(4294967263<=uint32(kN-zi))==0{ga=16
dS=V<<2
goto bm
}
bp:kO= -32768
zj=0
zk= *_i32(a,uint32(l2)+uint32(_consts[120]))
if zk!=0{goto pw
}
kQ=kO
kR=kO
kS=zj
px:zl= *_i32(a,uint32(l2)+uint32(_consts[119]))
if zl==0{kU=zj
zp=kO
zq= -32768
goto da
}
kT= *_i32(a,uint32(zl)+8)
zm=kT>>16
zn=base.I32_extend16_s(kT)
zo=base.B2i32(kT!= -2147450880)
if kS&zo==0{kU=zo
zp=zm
zq=zn
goto da
}
f9=1
kV=(kQ+zm+f9)>>(uint(f9)%32)
kW=(kR+zn+f9)>>(uint(f9)%32)
db:if 4294967135<=uint32(kW-kN-81){goto py
}
pz:if LC==0{goto pA
}
ga=16
dS=V>>2+V
goto bm
pw:kP= *_i32(a,uint32(zk)+8)
kQ=kP>>16
kR=base.I32_extend16_s(kP)
kS=base.B2i32(kP!= -2147450880)
goto px
da:if kS!=0{kV=kQ
kW=kR
goto db
}
if kU!=0{goto pB
}
zr=0
pC:if kU!=0{goto pD
}
zs=0
pE:kV=zs
kW=zr
goto db
pB:zr=zq
goto pC
pD:zs=zp
goto pE
py:if 4294967134<uint32(kV-kM-81){as=16
bG=V
goto F
}
goto pz
pA:ga=16
dS=V<<1
goto bm
o4:zu=O+as<<5+A
zv=int32(*_i16(a,uint32(zu)+2))
zw=31
zx=zv>>(uint(zw)%32)
zy=int32(*_i16(a,uint32(zu)))
zz=zy>>(uint(zw)%32)
kY=base.B2i32(1<uint32(zv^zx-zx+(zy^zz-zz)))
goto o5
o6:zB=1
goto o7
o8:base.MemoryCopy(m,aU,cL,int32(40))
*_u8(a,uint32(b)+84)=uint8(kL)
*_i64(a,uint32(b)+192)=dR
TY=int32(*_u8(a,uint32(t)+24))
*_u8(a,uint32(b)+96)=uint8(TY)
base.MemoryCopy(m,h6,t+28,int32(36))
TZ=int32(*_u8(a,uint32(t)+25))
*_i32(a,uint32(b)+136)=TZ
T1=int32(*_u16(a,uint32(t)+16))
T2= *_i32(a,uint32(t)+20)
T3=int32(*_u8(a,uint32(t)+133))
zC=as<<5
zD=s6+zC
zE=zC+O
T4= *_i32(a,uint32(zE+A))
*_i32(a,uint32(zD+A))=T4
*_u8(a,uint32(b)+85)=uint8(T3)
*_i32(a,uint32(b)+92)=T2
*_u16(a,uint32(b)+87)=uint16(T1)
*_u8(a,uint32(b)+89)=uint8(f1)
zF=0
T5=base.B2i32(kG==2147483647)&base.B2i32(f1&255!=zF)
*_u8(a,uint32(b)+90)=uint8(T5)
if zF<=fu{goto pF
}
pG:if S==0{cc=kD
goto c8
}
zH= *_i32(a,uint32(b)+80)
if zH!=0{goto pH
}
pI:T7= *_i32(a,uint32(b)+3148)
*_i32(a,uint32(b)+80)=T7
cc=kD
goto c8
pF:zG=fu<<2
T6= *_i32(a,uint32(zE+zG))
*_i32(a,uint32(zD+zG))=T6
goto pG
pH: *_i32(a,uint32(zH)+8)=0
goto pI
o9:i=0
j=q
k=kY
l=ds
n=bC
goto b
pa:T8= *_i32(a,uint32(l0)+uint32(_consts[260]))
if T8==0{zJ=ds
goto pc
}
goto pb
iy: *_u8(a,uint32(p)+17)=uint8(kZ)
Ue= *_i32(a,uint32(zN+kZ<<2))
*_i32(a,uint32(p)+12)=Ue
goto iz
iA:zQ=15000
goto iB
iC:zR=50
goto iD
aP:VR=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if VR!=0{goto dc
}
VS=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if VS!=0{goto dc
}
cg=0
at:lv= *_i32(a,uint32(l0)+uint32(_consts[132]))
if 3<=lv{goto pJ
}
AS=10
pK:AT= *_i32(a,uint32(l2)+uint32(_consts[48]))
dB= *_i32(a,uint32(l2)+uint32(_consts[49]))
AU=int32(*_u8(a,uint32(b)+84))
ak=0
VY=int32(*_u8(a,uint32(l0)+uint32(_consts[133])))
if VY!=1{R=ak
goto d
}
VZ= *_i32(a,uint32(b)+uint32(_consts[218]))
V0=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
if cg!=0{R=ak
goto d
}
if base.B2i32(c&253!=13)&base.B2i32(2<uint32(c))&(base.B2i32(V0!=0)&base.B2i32(c&254!=14))==0{R=ak
goto d
}
if lv<2{goto dd
}
V1= *_i32(a,uint32(l0)+uint32(_consts[208]))
if V1!=0{goto pL
}
if 6<uint32(c){R=ak
goto d
}
dd:V4= *_i32(a,uint32(l0)+uint32(_consts[81]))
if V4!=1{goto V
}
V5= *_i32(a,uint32(l0)+uint32(_consts[227]))
if V5<11{goto V
}
V6= *_i32(a,uint32(l0)+uint32(_consts[208]))
if V6==0{goto V
}
V7= *_i32(a,uint32(l0)+uint32(_consts[132]))
if 2<V7{lw=1
goto de
}
V8= *_i32(a,uint32(l0)+uint32(_consts[347]))
if V8==0{goto V
}
Z3= *_i64(a,uint32(l0)+uint32(_consts[348]))
if 1199<uint64(Z3){goto V
}
V9= *_i32(a,uint32(l0)+uint32(_consts[349]))
if 4<V9{lw=0
goto de
}
Wa= *_i32(a,uint32(l0)+uint32(_consts[243]))
lw=base.B2i32(uint32(dB)<4000)&base.B2i32(98<Wa)
de:AV=lw
pM:if uint32(VZ)<uint32(AS){goto pN
}
AW=0
pO:if AW!=0{R=ak
goto d
}
if AT!=0{R=ak
goto d
}
if dB==0{R=ak
goto d
}
if du|base.B2i32(uint32(AU&255)<13)==0{R=ak
goto d
}
if uint32(dB)<=300{goto pP
}
pQ:lx=1
Wc= *_i32(a,uint32(l0)+uint32(_consts[81]))
if Wc!=lx{goto W
}
Wd= *_i32(a,uint32(l0)+uint32(_consts[227]))
if Wd<11{goto W
}
We= *_i32(a,uint32(l0)+uint32(_consts[208]))
if We==0{goto W
}
Wf= *_i32(a,uint32(l0)+uint32(_consts[132]))
if 2<Wf{ly=1
goto df
}
Wg= *_i32(a,uint32(l0)+uint32(_consts[347]))
if Wg==0{goto W
}
Z4= *_i64(a,uint32(l0)+uint32(_consts[348]))
if 1199<uint64(Z4){goto W
}
Wh= *_i32(a,uint32(l0)+uint32(_consts[349]))
if 4<Wh{ly=0
goto df
}
Wi= *_i32(a,uint32(l0)+uint32(_consts[243]))
ly=base.B2i32(uint32(dB)<4000)&base.B2i32(98<Wi)
df:AX=ly
pR:if AX==0{R=lx
goto d
}
if 2<lv{goto pS
}
AY=32
pT: *_i32(a,uint32(l2)+uint32(_consts[131]))=AY
R=lx
d:if gb==0{goto pU
}
XB= *_i32(a,uint32(b)+72)
*_i32(a,uint32(K)+16)=XB
aao= *_i64(a,uint32(b)+64)
*_i64(a,uint32(K)+8)=aao
aap= *_i64(a,uint32(b)+56)
*_i64(a,uint32(K))=aap
if R==0{goto dg
}
pV:base.MemoryCopy(m,p+82,b+140,int32(50))
dg:BO=int32(*_i8(a,uint32(b)+87))
*_u8(a,uint32(p)+16)=uint8(BO)
BP=int32(*_i8(a,uint32(b)+88))
*_u8(a,uint32(p)+17)=uint8(BP)
BQ=int32(*_u8(a,uint32(b)+84))
*_u8(a,uint32(p)+2)=uint8(BQ)
XD= *_i32(a,uint32(l0)+uint32(_consts[135]))
if XD!=0{goto pW
}
XF=int32(*_u8(a,uint32(b)+89))
XG= *_i32(a,uint32(l0)+uint32(_consts[136]))
if XG!=0{goto pX
}
BR=0
pY:BS=BR
pZ: *_u8(a,uint32(l2)+uint32(_consts[74]))=uint8(BS)
BT=int32(*_u16(a,uint32(p)+155))
BU=int32(*_i8(a,uint32(p)+17))
if 0<BU{goto p0
}
BW=BT
p1:if BW&128!=0{goto dh
}
XI=int32(*_i8(a,uint32(p)+16))
if 0<XI{goto dh
}
*_i32(a,uint32(p)+20)=196611
bq:if S==0{goto au
}
ms= *_i32(a,uint32(b)+80)
if ms==0{goto au
}
BX= *_i32(a,uint32(ms))
XM= *_i32(a,uint32(b)+56)
if BX==XM{goto au
}
if uint32((BQ-25)&255)<244{goto au
}
XN= *_i32(a,uint32(ms)+4)
XO= *_i32(a,uint32(l2)+252)
XP= *_i32(a,uint32(l2)+268)
mt=BX
mu=XO
mv=ep
p2:if 0<mv{goto p3
}
au:XQ= *_i32(a,uint32(l0)+uint32(_consts[350]))
if XQ==0{goto av
}
XR=int32(*_i8(a,uint32(p)+17))
if 0<XR{goto av
}
mw=int32(*_i8(a,uint32(b)+87))
gB=int32(*_u8(a,uint32(p)+2))
if 13<=uint32(gB){goto p4
}
if uint32(gB)<=9{goto p5
}
BY= -1
p6:BZ=BY
p7:B0=int32(*_u8(a,uint32(mw<<2+BZ)+uint32(_consts[351])))
if mw!=0{goto p8
}
gC= -4
p9:if gC==0{goto av
}
XV=int32(*_u8(a,uint32(gC)+uint32(_consts[352])))
Ce=9
if uint32(Ce)<=uint32(c){goto qa
}
Cf=c
qb:Cg=3
if uint32(c)<=uint32(Cg){goto qc
}
Ch=c
qd:XW=Fn29642(m,XV)
a=m.M
Ci=int32(*_u8(a,uint32(XW)+uint32(_consts[351])))
Cj=Ch+253
qe:mA=Cj&255
if base.B2i32(uint32(Cf+6)<uint32(mA))==0{goto qf
}
gC=gC+1
goto p9
aQ:zV=Up+Uq
zW=0
if zW<zV{goto qg
}
k3=zW
qh:if 255<=k3{goto qi
}
zX=k3
qj:Us=int32(*_u16(a,uint32(k2+zX<<1)))
zY=Us
goto iG
iF:k2=25074448
goto aQ
iE:k2=25073936
goto aQ
qg:k3=zV
goto qh
qi:zX=255
goto qj
iJ:zZ=2
z0=(k4*5+zZ)>>(uint(zZ)%32)
goto iK
iI:a5=k4*5
goto cf
iH:a5=k4*20
goto cf
iL:z2=gd
goto iM
iN:z3=50
z4=32
Uz= *_i32(a,uint32(l0)+uint32(_consts[78]))
if Uz!=0{dv=z3
ge=z4
goto cg
}
UA= *_i32(a,uint32(l0)+uint32(_consts[95]))
if UA<=0{dv=z3
ge=z4
goto cg
}
goto iO
iP:ZR= *_i64(a,uint32(aU)+16)
if ZR==9223372036854775807{m7=gN
k5=a5
k6=1
goto di
}
UB=int32(*_u8(a,uint32(aj)+7))
if UB!=1{goto dj
}
z5=int32(*_i16(a,uint32(Z)+8))
z6=z5>>31
if uint32(ge)<=uint32(z5^z6-z6){goto dj
}
z7=int32(*_i16(a,uint32(Z)+10))
z8=z7>>31
if uint32(z7^z8-z8)<uint32(ge){m7=gN
k5=a5
k6=1
goto di
}
dj:z9=a5>>2
m7=(base.I64_extend_i32_u(z9+k1)*Ds+256)>>9
k5=z9
k6=0
di:if uint32(c)<=8{goto qk
}
Aa=0
ql:Ab=50
Ac=int32(uint32(dv)>>1)
if uint32(Ac)<=uint32(Ab){goto qm
}
Ad=Ac
qn:if uint32(Ad)<=uint32(dw){dx=0
goto aw
}
UC= *_i32(a,uint32(l2)+uint32(_consts[82]))
if 3<uint32(UC){goto br
}
if ce!=1{dx=0
goto aw
}
if 49<uint32(dw){dx=0
goto aw
}
if 9<=uint32(c){goto qo
}
qp:UE=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if UE==1{goto br
}
UF=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if UF!=1{dx=0
goto aw
}
br:dx=1
aw:k7=Aa
gO=m7
gf=cf
k8=k5
k9=k6
gg=dx
goto ch
qk:Aa=dt
goto ql
qm:Ad=Ab
goto qn
qo:UD= *_i32(a,uint32(l2)+uint32(_consts[82]))
if UD!=0{goto br
}
goto qp
iQ:Ag=cf
goto iR
ci:la=gf
goto cj
iS:UK=int32(*_u8(a,uint32(aj)+4))
if UK!=16{la=0
goto cj
}
goto iT
iU:Ai=gf
goto iV
N:m.G0=u+80
goto aP
iW:Du=gO*7>>3
goto iX
iY:UR= *_i32(a,uint32(l0)+uint32(_consts[347]))
if UR==0{goto m
}
ZS= *_i64(a,uint32(l0)+uint32(_consts[348]))
if 1199<uint64(ZS){goto m
}
US= *_i32(a,uint32(l0)+uint32(_consts[349]))
if 4<US{goto m
}
if 3999<uint32(dw){goto m
}
UT= *_i32(a,uint32(l0)+uint32(_consts[243]))
if UT<99{goto m
}
goto iZ
i0:lb=gh
goto i1
i2:dy=2
goto i3
i4:Am=dy
goto i5
i6:An=Am
goto i7
i9:Ap= -1
goto jb
ja:gj=gj+1
gk=gk+12
goto i8
jd:if Ao!=0{goto qq
}
qr:le=le+U2
lf=lf+U4
lg=lg-1
goto jc
qq:base.MemoryCopy(m,lf,le,Ao)
goto qr
jf:U7=int32(*_u8(a,uint32(aj)+5))
*_u8(a,uint32(Z)+133)=uint8(U7)
U8= *_i32(a,uint32(u)+32)
U9=int32(*_u8(a,uint32(c)+uint32(_consts[353])))
Va=int32(*_u8(a,uint32(c)+uint32(_consts[354])))
*_i32(a,uint32(b)+uint32(_consts[218]))=int32(uint32(U8)>>(uint(U9+Va)%32))
goto N
jg:Ay=gg
goto jh
ji:ZX= *_i64(a,uint32(aU)+16)
ZY=int64(*_i32(a,uint32(Av+(l2+Ak+97212))))
if base.B2i32(Aw==2147483647)|base.B2i32(ZX<ZY*base.I64_extend_i32_s(Aw)>>5)!=0{goto n
}
goto jj
jl:AM=0
gl=AM
lr=AM
qs:if!(lr<(Vp+AH>>(uint(AC)%32)&(AH>>(uint(AE+AD)%32)))>>(uint(AG)%32)){lo=ll*ln+lo
lp=int32(int64(lj)+int64(lp))
lq=ll*Vq+lq
goto jk
}
ls=gl+lo
*_i32(a,uint32(l2)+252)=ls
*_i32(a,uint32(l2)+24)=gl+lq
Vr=int32(*_u8(a,uint32(AJ)+28))
Vs=int32(*_u8(a,uint32(AJ)+61))
Vt=int32(*_u8(a,uint32(c)+uint32(_consts[231])))
Vu=int32(*_u8(a,uint32(c)+uint32(_consts[230])))
dz=0
Fn26774(m,lh,Vr,Vs,Vt,Vu,gh,aF,dz,dz,5,ls,ln,ls,ln,dz,dz,dz)
a=m.M
Vv=m.ExcPending
if Vv!=0{goto a
}
gl=gl+ll
lr=int32(int64(lj)+int64(lr))
goto qs
jm:Fn27610(m,lh,AI,1,18796,u+12)
a=m.M
Vy=m.ExcPending
if Vy!=0{goto a
}
goto jn
jo:Fn27610(m,lh,AI,2,18796,u+12)
a=m.M
VA=m.ExcPending
if VA!=0{goto a
}
goto jp
jq:if 799<uint32(AP){aI=ab
goto o
}
VJ=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if VJ==0{goto qt
}
qu:m9=ab*7>>3
goto jr
qt:VK=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if VK==0{aI=ab
goto o
}
goto qu
dc:lu=0
VT= *_i32(a,uint32(l2)+uint32(_consts[82]))
if VT==lu{cg=lu
goto at
}
VU= *_i32(a,uint32(l0)+uint32(_consts[208]))
if VU!=0{cg=lu
goto at
}
VV= *_i32(a,uint32(l0)+uint32(_consts[355]))
if VV==0{Z2= *_i64(a,uint32(l0)+uint32(_consts[237]))
cg=base.B2i32(uint64(Z2)<1000)
goto at
}
cg=1
goto at
pJ:VW= *_i32(a,uint32(l0)+uint32(_consts[356]))
VX= *_i32(a,uint32(l0)+uint32(_consts[357]))
if VW*VX<921601{goto qv
}
AR=12
qw:AS=AR
goto pK
qv:AR=6
goto qw
pL:if 6<uint32(c){R=ak
goto d
}
V2= *_i32(a,uint32(l0))
V3= *_i32(a,uint32(V2)+uint32(_consts[358]))
if V3==0{goto dd
}
R=ak
goto d
V:AV=0
goto pM
pN:AW=AV
goto pO
pP:Wb= *_i32(a,uint32(l0)+uint32(_consts[208]))
if Wb==0{R=ak
goto d
}
goto pQ
W:AX=0
goto pR
pS:AY=20
goto pT
qx:XC= *_i32(a,uint32(b)+72)
*_i32(a,uint32(K)+16)=XC
aaq= *_i64(a,uint32(b)+64)
*_i64(a,uint32(K)+8)=aaq
aar= *_i64(a,uint32(b)+56)
*_i64(a,uint32(K))=aar
goto dg
pU:Wj= *_i32(a,uint32(l2)+uint32(_consts[41]))
lz= *_i32(a,uint32(Wj))
Wk= *_i32(a,uint32(l0)+uint32(_consts[40]))
Wl= *_i32(a,uint32(Wk)+72)
if Wl!=8{goto h
}
if cg!=0{goto h
}
Wm= *_i32(a,uint32(l0)+uint32(_consts[359]))
if Wm==0{goto h
}
Wn=int32(*_u8(a,uint32(l0)+uint32(_consts[360])))
if Wn!=0{goto h
}
if AT!=0{goto h
}
if uint32((AU-25)&255)<244{goto h
}
lA= *_i32(a,uint32(b)+80)
if lA==0{goto h
}
Wo= *_i32(a,uint32(l0)+uint32(_consts[361]))
if Wo!=0{goto qy
}
qz:gP=0
*_i64(a,uint32(b)+uint32(_consts[362]))=gP
*_i64(a,uint32(b)+uint32(_consts[104]))=gP
*_i64(a,uint32(b)+uint32(_consts[363]))=gP
*_i64(a,uint32(b)+uint32(_consts[364]))=gP
Wq=1
*_u8(a,uint32(b)+uint32(_consts[365]))=uint8(Wq)
gm=0
gn=b+52312
qA:if gm==3{goto qB
}
Wr= *_i32(a,uint32(gn))
if Wr!=0{goto qC
}
*_i32(a,uint32(gn))=1
AZ=gm
qD: *_i32(a,uint32(l2)+268)=ap
Ws= *_i32(a,uint32(b+52304+AZ*12))
*_i32(a,uint32(l2)+252)=Ws
Wt= *_i32(a,uint32(lA))
Wu= *_i32(a,uint32(lA)+4)
lB=int32(*_u8(a,uint32(lz)+133))
A0=0
A1=m.G0
U=(A1-3136)& -64
m.G0=U
lC=1
gp=lC<<(uint(lB)%32)
A2=int32(*_u8(a,uint32(c)+uint32(_consts[366])))
A3=2
A4=A2<<(uint(A3)%32)
dC=int32(*_u8(a,uint32(c)+uint32(_consts[367])))
lD=dC<<(uint(A3)%32)
A5= *_i32(a,uint32(l2)+uint32(_consts[239]))
A6=31
A7=5
A8= *_i32(a,uint32(l2)+uint32(_consts[240]))
lE=(lB-lC)&255
if uint32(lE)<=3{goto qE
}
A9=25574784
dD=4
qF:gq=0
*_i32(a,uint32(b)+uint32(_consts[104]))=gq
*_i64(a,uint32(b)+uint32(_consts[362]))=0
Wx= *_i32(a,uint32(l2))
Wy= *_i32(a,uint32(l2)+24)
Wz= *_i32(a,uint32(l2)+40)
if gq<A4{goto qG
}
Ba=gq
qH:Bb=0
if Bb<lD{goto qI
}
Bc=Bb
qJ:lF=Wx
lG=Wy
lH=Wt
lI=gq
qK:if base.B2i32(lI==Ba)==0{goto qL
}
Bd=3
lK=dC<<(uint(Bd)%32)
gr=int32(16)<<(uint(lB<<(uint(lC)%32))%32)
lL=dD*dD
lM=A0
dF=1
lN=0
gs=A0
qM:if gs<A5&(A5>>(uint(A6)%32))>>(uint(A7)%32)+A2{goto qN
}
*_u8(a,uint32(b)+uint32(_consts[365]))=uint8(dF)
*_i32(a,uint32(b)+uint32(_consts[321]))=dF
Dv= *_i64(a,uint32(b)+uint32(_consts[364]))
if Dv==9223372036854775807{goto dk
}
Dw=Dv<<6>>2
*_i64(a,uint32(b)+uint32(_consts[364]))=Dw
if dF==0{goto dk
}
*_i64(a,uint32(b)+uint32(_consts[362]))=Dw
qO:m.G0=A1
Dx= *_i64(a,uint32(b)+uint32(_consts[362]))
Z6=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
Z7=int64(*_i32(a,uint32(b)+uint32(_consts[104])))
Dy=(Z6*Z7+256)>>9
BD=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if BD!=0{goto dl
}
WW=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if WW!=0{goto dl
}
nb=Dy+Dx<<7
qP:aac= *_i64(a,uint32(b)+256)
if aac<=nb{goto bs
}
*_i64(a,uint32(b)+256)=nb
BH=9
*_u8(a,uint32(b)+86)=uint8(BH)
Xb=int32(*_u8(a,uint32(b)+uint32(_consts[365])))
*_u8(a,uint32(b)+89)=uint8(Xb)
Xc= *_i32(a,uint32(l2)+uint32(_consts[46]))
*_u8(a,uint32(Xc))=uint8(BH)
BI= *_i32(a,uint32(l7)+316)
if BI!=0{goto qQ
}
qR:BJ= *_i32(a,uint32(l7)+316)
if BJ==0{goto bs
}
Xf= *_i32(a,uint32(l2)+uint32(_consts[46]))
Xg=int32(*_u8(a,uint32(b)+86))
base.MemoryFill(m,Xf,Xg,BJ)
bs:Xh= *_i32(a,uint32(b)+72)
*_i32(a,uint32(K)+16)=Xh
aad= *_i64(a,uint32(b)+64)
*_i64(a,uint32(K)+8)=aad
aae= *_i64(a,uint32(b)+56)
*_i64(a,uint32(K))=aae
h:if R==0{goto qx
}
Xi= *_i32(a,uint32(b)+1144)
Xj=int32(*_u8(a,uint32(b)+84))
if 13<=uint32(Xj){goto qS
}
qT:aah= *_i64(a,uint32(b)+256)
Fn29784(m,l0,l2,c,Xi,l7,cL,aah)
a=m.M
Xs=m.ExcPending
if Xs!=0{goto a
}
aai= *_i64(a,uint32(b)+216)
aaj= *_i64(a,uint32(b)+256)
if aaj<=aai{goto bt
}
base.MemoryCopy(m,b+140,lz+82,int32(50))
*_i64(a,uint32(lz)+8)= -9223231297218904064
gA=0
*_u8(a,uint32(b)+84)=uint8(gA)
*_u8(a,uint32(b)+87)=uint8(gA)
*_u8(a,uint32(b)+88)=uint8(gA)
Xt= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+240)=Xt
aak= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+248)=aak
aal= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+256)=aal
Xu=int32(*_u8(a,uint32(b)+232))
*_u8(a,uint32(b)+89)=uint8(Xu)
Xv=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if Xv==gA{goto qU
}
qV:Xx=0
*_u8(a,uint32(b)+232)=uint8(Xx)
qW:BM= *_i32(a,uint32(l2)+uint32(_consts[46]))
Xy=int32(*_u8(a,uint32(BM)))
if Xy==0{goto bt
}
BN= *_i32(a,uint32(l7)+316)
if BN==0{goto bt
}
Xz= *_i32(a,uint32(l7)+312)
base.MemoryCopy(m,Xz,BM,BN)
bt:XA= *_i32(a,uint32(b)+72)
*_i32(a,uint32(K)+16)=XA
aam= *_i64(a,uint32(b)+64)
*_i64(a,uint32(K)+8)=aam
aan= *_i64(a,uint32(b)+56)
*_i64(a,uint32(K))=aan
goto pV
qy:if 9<uint32(c){goto h
}
Wp=int32(*_u8(a,uint32(b)+89))
if Wp==1{goto h
}
if uint32(dB)<201{goto h
}
goto qz
qB:AZ= -1
goto qD
qC:gm=gm+1
gn=gn+12
goto qA
qE:Wv=int32(*_u8(a,uint32(lE)+uint32(_consts[368])))
Ww= *_i32(a,uint32(lE<<2)+uint32(_consts[369]))
A9=Ww
dD=Wv
goto qF
qG:Ba=A4
goto qH
qI:Bc=lD
goto qJ
qL:dE=0
lJ=lF
qX:if base.B2i32(dE==Bc)!=0{lF=lF+lD<<1
lG=lG+Wz
lH=lH+Wu
lI=lI+1
goto qK
}
WA=int32(*_u8(a,uint32(dE+lG)))
WB=int32(*_u8(a,uint32(dE+lH)))
WC=WA-WB
*_u16(a,uint32(lJ))=uint16(WC)
dE=dE+1
lJ=lJ+2
goto qX
qN:dG=lM
lO=dF
lP=lN
gt=0
qY:if A8&(A8>>(uint(A6)%32))>>(uint(A7)%32)+dC<=gt{goto qZ
}
lQ= *_i32(a,uint32(l2))
switch dD-4{case 0:goto q0
case 1,2,3:goto X
case 4:goto q1
default:}
if dD!=16{goto X
}
lR=dG+lQ
lS=U- -64
lT=0
q2:if lT==16{goto X
}
dH=0
q3:if dH!=32{goto q4
}
lR=lR+lK
lS=lS+32
lT=lT+1
goto q2
qZ:lM=lM+gp*dC<<5
dF=lO
lN=lP
gs=int32(int64(gs)+int64(gp))
goto qM
X:WJ= *_i32(a,uint32(l2)+48)
WK= *_i32(a,uint32(l2)+44)
Be=U+1088
Bf=U+2112
WL= *_i32(a,uint32(l2)+68)
WM= *_i32(a,uint32(A9))
l8=0
l9=lL<<1
Bg=base.B2i32(l9==l8)
if Bg==l8{goto q5
}
q6:if Bg==0{goto q7
}
q8:Bh=0
if Bh<lL{goto q9
}
Bi=Bh
ra:ma=WM
mb= -1
gu=l8
rb:if gu==Bi{goto rc
}
Bj=int32(*_i16(a,uint32(ma)))
Bk=1
mc=Bj<<(uint(Bk)%32)
md=int32(*_i16(a,uint32(U- -64+mc)))
Bl=15
me=md>>(uint(Bl)%32)
Bm= -32768
mf=base.B2i32(Bj!=0)<<(uint(Bk)%32)
WO=int32(*_i16(a,uint32(WJ+mf)))
Bn=WO+int32(uint32(md&32768)>>(uint(Bl)%32))+(md^me)
if Bn<=Bm{goto rd
}
mg=Bn
re:if 32767<=mg{goto rf
}
Bo=mg
rg:WP=int32(*_i16(a,uint32(WK+mf)))
Bp=Bo*WP>>16
Bq=me^Bp-me
*_u16(a,uint32(Be+mc))=uint16(Bq)
WQ=int32(*_u16(a,uint32(WL+mf)))
WR=Bq*WQ
*_u16(a,uint32(mc+Bf))=uint16(WR)
if Bp!=0{goto rh
}
Br=mb
ri:ma=ma+2
mb=Br
gu=gu+1
goto rb
q0:lX=dG+lQ
lY=U- -64
lZ=0
rj:if lZ==4{goto X
}
dJ=0
rk:if dJ==8{goto rl
}
WH=int32(*_u16(a,uint32(lX+dJ)))
WI=WH<<3
*_u16(a,uint32(dJ+lY))=uint16(WI)
dJ=dJ+2
goto rk
q1:lU=dG+lQ
lV=U- -64
lW=0
rm:if lW==8{goto X
}
dI=0
rn:if dI==16{goto ro
}
WF=int32(*_u16(a,uint32(lU+dI)))
WG=WF<<3
*_u16(a,uint32(dI+lV))=uint16(WG)
dI=dI+2
goto rn
q4:WD=int32(*_u16(a,uint32(lR+dH)))
WE=WD<<3
*_u16(a,uint32(dH+lS))=uint16(WE)
dH=dH+2
goto q3
ro:lU=lU+lK
lV=lV+16
lW=lW+1
goto rm
rl:lX=lX+lK
lY=lY+8
lZ=lZ+1
goto rj
rp:gv=int32(*_u16(a,uint32(U)+62))
*_u8(a,uint32(l2+149229+gs*dC+gt))=uint8(base.B2i32(gv==0))
switch gv{case 0:goto rq
case 1:goto rr
default:}
mh=0
if mh<gr{goto rs
}
Bu=mh
rt:mi=U+1088
mj=Bu
mk=mh
ru:if mj!=0{goto rv
}
Bx=mk
rw:WS= *_i32(a,uint32(b)+uint32(_consts[104]))
*_i32(a,uint32(b)+uint32(_consts[104]))=Bx+WS
rq:if gv!=0{goto rx
}
By=lO
ry:Bz=0
if Bz<gr{goto rz
}
BA=Bz
rA:ml=U- -64
mm=U+2112
mn=BA
na=0
rB:if mn!=0{goto rC
}
Z5= *_i64(a,uint32(b)+uint32(_consts[362]))
*_i64(a,uint32(b)+uint32(_consts[362]))=Z5+na>>2
dG=dG+gp<<(uint(Bd)%32)
lO=By
lP=base.I32_clz(gv+1)^31+lP
gt=int32(int64(gt)+int64(gp))
goto qY
q5:base.MemoryFill(m,Be,int32(0),l9)
goto q6
q7:base.MemoryFill(m,Bf,int32(0),l9)
goto q8
q9:Bi=lL
goto ra
rc:WN=mb+1
*_u16(a,uint32(U+62))=uint16(WN)
goto rp
rd:mg=Bm
goto re
rf:Bo=32767
goto rg
rh:Br=gu
goto ri
rr:Bs=int32(*_i16(a,uint32(U)+1088))
Bt=Bs>>31
Bx=Bs^Bt-Bt
goto rw
rs:Bu=gr
goto rt
rv:Bv=int32(*_i16(a,uint32(mi)))
Bw=Bv>>31
mi=mi+2
mj=mj-1
mk=mk+(Bv^Bw-Bw)
goto ru
rx:By=0
goto ry
rz:BA=gr
goto rA
rC:WT=int32(*_i16(a,uint32(ml)))
WU=int32(*_i16(a,uint32(mm)))
BB=WT-WU
BC=2
ml=ml+BC
mm=mm+BC
mn=mn-1
na=na+base.I64_extend_i32_u(BB*BB)
goto rB
dk:WV= *_i32(a,uint32(b)+uint32(_consts[104]))
*_i32(a,uint32(b)+uint32(_consts[104]))=WV<<11+lN<<9
goto qO
dl:WX= *_i32(a,uint32(l2)+1584)
WY= *_i32(a,uint32(l2)+1580)
WZ=int32(*_u8(a,uint32(WX+(iZ+WY<<1))))
if BD!=0{goto rD
}
rE:W1=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if W1!=0{goto rF
}
rG:Z8=Fn29649(m,l0,WZ&255,l2,f,b+53008,1,2)
a=m.M
W3=m.ExcPending
if W3!=0{goto a
}
gQ= *_i64(a,uint32(b)+uint32(_consts[280]))
Z9= *_i64(a,uint32(l2)+uint32(_consts[201]))
if gQ<Z9{goto rH
}
rI:W4= *_i32(a,uint32(b)+uint32(_consts[104]))
W5= *_i32(a,uint32(b)+uint32(_consts[211]))
BG=W4+W5
*_i32(a,uint32(b)+uint32(_consts[104]))=BG
aaa= *_i64(a,uint32(b)+uint32(_consts[362]))
Dz=aaa+gQ
*_i64(a,uint32(b)+uint32(_consts[362]))=Dz
dK=0
W6=int32(*_u8(a,uint32(b)+uint32(_consts[365])))
W7=int32(*_u8(a,uint32(b)+uint32(_consts[345])))
W8=base.B2i32(W6!=dK)&base.B2i32(W7!=dK)
*_u8(a,uint32(b)+uint32(_consts[365]))=uint8(W8)
if Dy!=0-Dx<<7{gw=dK
goto bu
}
if gQ<=0{gw=dK
goto bu
}
W9= *_i32(a,uint32(l2)+uint32(_consts[49]))
if 2999<uint32(W9){gw=dK
goto bu
}
Xa= *_i32(a,uint32(l2)+uint32(_consts[82]))
gw=base.B2i32(3<uint32(Xa))
bu:if gw!=0{goto bs
}
aab=int64(*_i32(a,uint32(l2)+uint32(_consts[50])))
nb=Dz<<7+(aab*base.I64_extend_i32_s(BG)+256)>>9
goto qP
rD:BE=1
Fn29655(m,v,f,X,ag,0,c,BE,BE)
a=m.M
W0=m.ExcPending
if W0!=0{goto a
}
goto rE
rF:BF=2
Fn29655(m,v,f,X,ag,0,c,BF,BF)
a=m.M
W2=m.ExcPending
if W2!=0{goto a
}
goto rG
rH: *_i64(a,uint32(l2)+uint32(_consts[201]))=gQ
goto rI
qQ:Xd= *_i32(a,uint32(l7)+312)
Xe=int32(*_u8(a,uint32(b)+86))
base.MemoryFill(m,Xd,Xe,BI)
goto qR
qS:gx= *_i32(a,uint32(b)+80)
BK=0
if S&base.B2i32(gx!=BK)==BK{goto dm
}
Xk= *_i32(a,uint32(gx))
Xl= *_i32(a,uint32(b)+56)
if Xk!=Xl{goto dm
}
gy=0
gz=b+52312
rJ:if gy==3{goto rK
}
Xm= *_i32(a,uint32(gz))
if Xm!=0{goto rL
}
*_i32(a,uint32(gz))=1
BL=gy
rM:Xn= *_i32(a,uint32(gx))
Xo= *_i32(a,uint32(gx)+4)
mo=b+52304+BL*12
Xp= *_i32(a,uint32(mo))
Xq= *_i32(a,uint32(mo)+4)
mp=Xn
mq=Xp
mr=ep
rN:if 0<mr{goto rO
}
*_i32(a,uint32(b)+80)=mo
dm:Xr= *_i32(a,uint32(b)+72)
*_i32(a,uint32(K)+16)=Xr
aaf= *_i64(a,uint32(b)+64)
*_i64(a,uint32(K)+8)=aaf
aag= *_i64(a,uint32(b)+56)
*_i64(a,uint32(K))=aag
goto qT
rK:BL= -1
goto rM
rL:gy=gy+1
gz=gz+12
goto rJ
rO:if ap!=0{goto rP
}
rQ:mp=mp+Xo
mq=mq+Xq
mr=mr-1
goto rN
rP:base.MemoryCopy(m,mq,mp,ap)
goto rQ
qU:Xw=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
if Xw==0{goto qW
}
goto qV
pW:XE=int32(*_u8(a,uint32(b)+89))
BS=XE
goto pZ
pX:BR=XF
goto pY
p0:XH=0
*_u8(a,uint32(p)+75)=uint8(XH)
BV=BT&-769|512
*_u16(a,uint32(p)+155)=uint16(BV)
BW=BV
goto p1
dh:XJ=int32(*_u8(a,uint32(BO+er)))
if XJ==0{goto rR
}
rS:XL=0
*_u8(a,uint32(l2)+uint32(_consts[370]))=uint8(XL)
goto bq
rR:if BU<=0{goto bq
}
XK=int32(*_u8(a,uint32(BP+er)))
if XK!=1{goto bq
}
goto rS
p3:if ap!=0{goto rT
}
rU:mt=mt+XN
mu=mu+XP
mv=mv-1
goto p2
rT:base.MemoryCopy(m,mu,mt,ap)
goto rU
av:Cp=int32(*_u8(a,uint32(l2)+uint32(_consts[74])))
*_u8(a,uint32(l7)+360)=uint8(Cp)
*_i32(a,uint32(l7)+320)=Cp
XY= *_i32(a,uint32(l2)+uint32(_consts[41]))
XZ= *_i32(a,uint32(XY))
base.MemoryCopy(m,l7,XZ,int32(160))
X0=int32(*_u8(a,uint32(l2)+uint32(_consts[74])))
*_i32(a,uint32(l7)+320)=X0
X1= *_i32(a,uint32(l2)+uint32(_consts[41]))
X2= *_i32(a,uint32(X1))
X3=Fn29628(m,X2+16)
a=m.M
gD=X3&255
gE=l2+gD<<5
aas= *_i64(a,uint32(gE)+uint32(_consts[137]))
*_i64(a,uint32(l7)+184)=aas
aat= *_i64(a,uint32(gE)+uint32(_consts[138]))
*_i64(a,uint32(l7)+176)=aat
aau= *_i64(a,uint32(gE)+uint32(_consts[139]))
*_i64(a,uint32(l7)+168)=aau
aav= *_i64(a,uint32(gE)+uint32(_consts[140]))
*_i64(a,uint32(l7)+160)=aav
aaw= *_i64(a,uint32(l2+gD<<3)+uint32(_consts[141]))
*_i64(a,uint32(l7)+192)=aaw
X4=int32(*_u16(a,uint32(l2+gD<<1)+uint32(_consts[142])))
*_u16(a,uint32(l7)+236)=uint16(X4)
X5=int32(*_u8(a,uint32(l2+gD)+uint32(_consts[143])))
*_u8(a,uint32(l7)+200)=uint8(X5)
aax= *_i64(a,uint32(l2)+uint32(_consts[144]))
*_i64(a,uint32(l7)+204)=aax
aay= *_i64(a,uint32(l2)+uint32(_consts[145]))
*_i64(a,uint32(l7)+212)=aay
aaz= *_i64(a,uint32(l2)+uint32(_consts[146]))
*_i64(a,uint32(l7)+220)=aaz
aaA= *_i64(a,uint32(l2)+uint32(_consts[147]))
*_i64(a,uint32(l7)+228)=aaA
base.MemoryCopy(m,l5,aU,int32(40))
X6=0
*_u8(a,uint32(p)+25)=uint8(X6)
X7=int32(*_u8(a,uint32(l0)+uint32(_consts[264])))
if X7!=1{goto G
}
mC=int32(*_u16(a,uint32(p)+155))
if mC&128==0{goto rV
}
if mC&64!=0{goto G
}
rW:Cq=int32(*_u8(a,uint32(p)))
Cr=int32(*_u8(a,uint32(Cq)+uint32(_consts[63])))
Cs=int32(*_u8(a,uint32(Cq)+uint32(_consts[64])))
if uint32(Cr)<uint32(Cs){goto rX
}
Ct=Cs
rY:if base.B2i32(7<uint32(Ct))==0{goto G
}
X9=int32(*_i8(a,uint32(p)+17))
if 0<X9{goto G
}
Ya=Fn26998(m,v,f,b+52352,b+53008)
a=m.M
*_u8(a,uint32(p)+25)=uint8(Ya)
G:Cu=int32(*_i8(a,uint32(p)+16))
Cv=int32(*_i8(a,uint32(p)+17))
Cw=1
if Cu<=Cw{goto rZ
}
Cx=Cu
r0:Yb=Fn26805(m,v,Cx)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[269]))=Yb
Cy=1
if Cv<=Cy{goto r1
}
Cz=Cv
r2:Yc=Fn26805(m,v,Cz)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[286]))=Yc
m.G0=b+53248
goto aE
p4:BZ=gB-13
goto p7
p5:XS= *_i32(a,uint32(gB<<2)+uint32(_consts[371]))
BY=XS
goto p6
p8:mx=13
r3:B1=mx&255
if 16<uint32(B1){goto av
}
B2=9
if uint32(B2)<=uint32(c){goto r4
}
B3=c
r5:B4=3
if uint32(c)<=uint32(B4){goto r6
}
B5=c
r7:XT=Fn29642(m,B1)
a=m.M
B6=2
B7=int32(*_u8(a,uint32(XT+mw<<(uint(B6)%32))+uint32(_consts[351])))
B8=B5+253
r8:my=B8&255
if base.B2i32(uint32(B3+6)<uint32(my))==0{goto r9
}
mx=mx+1
goto r3
r4:B3=B2
goto r5
r6:B5=B4
goto r7
r9:B9=l2+B7<<(uint(B6)%32)+97212+my*676
mz= *_i32(a,uint32(B9))
if B7!=B0&255{goto sa
}
Cd=mz-mz>>4
sb: *_i32(a,uint32(B9))=Cd
B8=my+3
goto r8
sa:Ca=mz+1
XU= *_i32(a,uint32(l0)+uint32(_consts[350]))
Cb=XU<<6
if Ca<Cb{goto sc
}
Cc=Cb
sd:Cd=Cc
goto sb
sc:Cc=Ca
goto sd
qa:Cf=Ce
goto qb
qc:Ch=Cg
goto qd
qf:Ck=l2+Ci<<2+97212+mA*676
mB= *_i32(a,uint32(Ck))
if Ci!=B0&255{goto se
}
Co=mB-mB>>4
sf: *_i32(a,uint32(Ck))=Co
Cj=mA+3
goto qe
se:Cl=mB+1
XX= *_i32(a,uint32(l0)+uint32(_consts[350]))
Cm=XX<<6
if Cl<Cm{goto sg
}
Cn=Cm
sh:Co=Cn
goto sf
sg:Cn=Cl
goto sh
rV:if mC&64!=0{goto G
}
X8=int32(*_i8(a,uint32(p)+16))
if 0<X8{goto rW
}
goto G
rX:Ct=Cr
goto rY
rZ:Cx=Cw
goto r0
r1:Cz=Cy
goto r2
fr:if dV==0{ch=1
goto ax
}
mD=0
Yd= *_i32(a,uint32(l0)+uint32(_consts[372]))
if Yd<11{ch=mD
goto ax
}
Ye= *_i32(a,uint32(l0)+uint32(_consts[208]))
if Ye!=0{ch=mD
goto ax
}
Yf=int32(*_u8(a,uint32(l2)+uint32(_consts[72])))
if Yf!=0{ch=mD
goto ax
}
Yg=int32(*_u8(a,uint32(l2)+uint32(_consts[92])))
ch=base.B2i32(Yg==0)
ax:Yh= *_i32(a,uint32(l0)+uint32(_consts[373]))
Yi= *_i32(a,uint32(l0)+uint32(_consts[374]))
CB=16
Yj=base.I32_rem_s(l3,CB)
CC=2
Yk=base.I32_rem_s(l4,CB)
CD=Yh+Yi*(l3-Yj)<<(uint(CC)%32)+(l4-Yk)<<(uint(CC)%32)
CE= -1
Yl= *_i32(a,uint32(l0)+uint32(_consts[227]))
if Yl<11{mE=CE
goto dn
}
CF= *_i32(a,uint32(l0)+uint32(_consts[61]))
CG= *_i32(a,uint32(l0)+uint32(_consts[62]))
if CF<CG{goto si
}
CH=CG
sj:if 719<CH{mE=CE
goto dn
}
Ym= *_i32(a,uint32(l0)+uint32(_consts[81]))
if Ym==1{goto sk
}
CI=400
sl:mE=CI
dn:CJ= *_i32(a,uint32(CD))
CK=int32(*_u16(a,uint32(CJ)+155))
mF=int32(uint32(base.I32_extend16_s(CK<<1))>>12)&255
if 2<=CA{goto sm
}
mG=0
if base.B2i32(mF!=mG)&ch==mG{ci=mG
goto Y
}
Yo= *_i32(a,uint32(l2)+uint32(_consts[49]))
if uint32(mE)<=uint32(Yo){ci=2048
goto Y
}
CN=int32(*_u8(a,uint32(dU)+2))
if uint32(CN)<13{ci=0
goto Y
}
if CN!=16{goto sn
}
CO=0
so:ci=CO
Y:CP=34815
Yp=ci|CK&CP
*_u16(a,uint32(CJ)+155)=uint16(Yp)
Yq=int32(*_u16(a,uint32(l7)+155))
Yr= *_i32(a,uint32(CD))
Ys=int32(*_u16(a,uint32(Yr)+155))
Yt=Yq&CP|Ys&30720
*_u16(a,uint32(l7)+155)=uint16(Yt)
goto fs
si:CH=CF
goto sj
sk:CI= -1
goto sl
sm:if mF!=0{goto sp
}
CL=0
sq:if(base.B2i32(mF==0)|ch)&1!=0{ci=CL
goto Y
}
Yn= *_i32(a,uint32(l2)+uint32(_consts[49]))
if Yn!=0{goto sr
}
CM=2048
ss:ci=CM
goto Y
sp:CL=2048
goto sq
sr:CM=0
goto ss
sn:CO=2048
goto so
}
func Fn31798(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,d,g,h,i,e,j,k,b,l,n int32
_=h
c=Fn34278(m,116)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
d:return c
a:return 0
c:d=Fn34278(m,2436)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{goto e
}
f:e=Fn31907(m,c,d,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(e))=25835660
k= *_i32(a,uint32(l2))
if k<=0{goto g
}
b:goto d
e:h=Fn31889(m,d,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto f
g:b= *_i32(a,uint32(e)+112)
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+96)=2
*_i32(a,uint32(b)+64)= -2
l=0
*_u8(a,uint32(b)+8)=uint8(l)
Fn31908(m,e,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn31908(m*base.Module,l0 int32,l1 int32){a:=m.M
var dd,de,df,e,dg,dh,di,dj,aL,dk,br,dl,p,d,aM,w int32
var dm,c,dn,do,b,f,ad,dp,bs,al,dq,bt,K,dr,ds,dt int32
var du,bu,dv,am,dw,aN,dx,dy,dz,aO,dA,dB,dC,bv,dD,bw int32
var bx,aP,dE,dF,dG,dH,dI,by,bz,bA,aQ,dJ,dK,dL,dM,dN int32
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,bB,an int32
var ao,d2,d3,L,x,y,C,aR,D,bC,N,d4,d5,bD,bE,q int32
var z,bF,bG,ap,bH,bI,bJ,bK,O,bL,aq,P,bM,h,u,r int32
var l,aS,d6,ar,E,d7,g,A,d8,bN,d9,ea,eb,ae,ec,ed int32
var ee,bO,bP,ef,bQ,eg,aT,bR,aU,bS,as,Q,eh,ei,n,s int32
var ej,ek,el,em,R,bT,aV,af,aW,bU,bV,aX,en,S,eo,bW int32
var bX,at,ep,aY,F,G,T,bY,i,au,aZ,eq,U,er,es,et int32
var eu,ev,av,ew,bZ,a0,b0,a1,b1,ex,b2,b3,b4,b5,ey,ez int32
var a2,eA,b6,b7,a3,b8,eB,a4,a5,eC,a6,H,b9,ag,ca,cb int32
var eD,eE,eF,cc,cd,eG,V,eH,eI,eJ,a7,eK,eL,W,aw,eM int32
var eN,a8,eO,eP,eQ,eR,ce,eS,X,ax,eT,eU,a9,eV,eW,eX int32
var eY,I,Y,eZ,e0,ay,cf,e1,e2,J,ba,az,e3,cg,Z,ch int32
var e4,e5,aa,ci,e6,cj,e7,e8,e9,aA,bb,fa,fb,ck,fc,cl int32
var fd,aB,fe,ff,aC,fg,fh,fi,fj,fk,fl,fm,cm,cn,co,t int32
var B,fn,cp,fo,fp,fq,ah,fr,fs,ft,cq,cr,fu,fv,fw,fx int32
var fy,fz,cs,aD,ct,cu,j,bc,fA,cv,fB,bd,fC,fD,fE,fF int32
var fG,fH,fI,fJ,fK,fL,fM,cw,aE,aF,aG,aH,fN,fO,fP,fQ int32
var ab,ac,fR,cx,be,cy,cz,fS,fT,fU,fV,fW,fX,fY,fZ,f0 int32
var f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg int32
var gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx int32
var gy,gz,gA,gB,gC,cA,bf,gD,gE,gF,gG,gH,gI,gJ,gK,gL int32
var gM,v,gN,gO,gP,cB,gQ,bg,cC,gR,cD,gS,cE,gT,gU,gV int32
var gW,o,gX,k,bh,cF,cG,gY,cH,cI,gZ,bi,g0,g1,g2,cJ int32
var g3,cK,cL,g4,cM,g5,cN,g6,bj,cO,g7,cP,g8,aI,g9,bk int32
var cQ,ha,cR,hb,cS,cT,cU,cV,cW,cX,bl,hc,hd,he,cY,bm int32
var hf,hg,hh,cZ,hi,c0,hj,c1,hk,c2,hl,hm,hn,ho,hp,hq int32
var hr,bn,hs,ht,hu,hv,bo,hw,hx,hy,hz,bp,hA,hB,hC,hD int32
var bq,hE,hF,hG,hH,hI int32
var ai,c3,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW int64
var hX,hY,hZ,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic int64
var c4,id,ie,ig,ih,ii,ij,ik,il,im,in,io,ip,iq,c5,ir int64
var c6,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG int64
var iH,iI,aj,ak,iJ,iK,iL,iM,iN,iO,iP,iQ int64
var aJ,c7,c8,c9,da,db,iR,dc,aK float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dt,dB,dM,dS,dW,d0,ee,eK,eO,eP,eS,eV,eW,ft,fJ,fL
_,_,_,_,_,_,_,_,_,_,_,_,_,_=fN,fP,f2,f4,ga,gc,ge,gk,gm,gt,gz,gB,hn,hH
dd=m.G0
de=m.G4
if dd-de<65536{goto H
}
df=m.G0
e=df-512
m.G0=e
dg= *_i32(a,uint32(l1))
if 0<dg{goto n
}
dh= *_i32(a,uint32(l0)+112)
if dh==0{goto I
}
di= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(di)+156)
aL=m.T0[dj].(func(*base.Module,int32)int32)(m,l0)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
br=Fn34402(m,e+476,aL+1928)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
p= *_i32(a,uint32(l0)+112)
d=p+8
aM=p+1000
w=p+3392
dm=m.G0
c=dm-464
m.G0=c
Fn32442(m,c+232)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=m.G0
b=do-192
m.G0=b
f=c+8
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=2
ad=c+24
dp=17
*_u8(a,uint32(ad)+10)=uint8(dp)
bs=0
*_u16(a,uint32(ad)+8)=uint16(bs)
*_i32(a,uint32(ad)+4)=bs
*_i32(a,uint32(ad))=25849780
al=c+36
dq=17
*_u8(a,uint32(al)+10)=uint8(dq)
bt=0
*_u16(a,uint32(al)+8)=uint16(bt)
*_i32(a,uint32(al)+4)=bt
*_i32(a,uint32(al))=25849780
K=0
*_u8(a,uint32(f)+108)=uint8(K)
*_i32(a,uint32(f)+88)= -2
dr=65533
*_u16(a,uint32(f)+76)=uint16(dr)
*_i32(a,uint32(f)+72)=4
*_i32(a,uint32(f)+64)=K
*_i32(a,uint32(f)+40)=K
ai=0
*_i64(a,uint32(f)+168)=ai
*_u16(a,uint32(f)+164)=uint16(K)
*_i64(a,uint32(f)+156)=ai
*_i32(a,uint32(f)+132)=2
*_u8(a,uint32(f)+128)=uint8(K)
*_i64(a,uint32(f)+120)=38654705671
*_i64(a,uint32(f)+112)=ai
ds=65535
*_u16(a,uint32(f)+100)=uint16(ds)
*_i64(a,uint32(f)+136)=ai
*_i64(a,uint32(f)+144)=ai
*_u16(a,uint32(f)+152)=uint16(K)
*_i64(a,uint32(f)+176)=12884901888
dt=Fn34399(m,c+192)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bu=Fn34402(m,b+156,aL+1928)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
am=c+120
dw= *_i32(a,uint32(am))
switch dw-1{case 0,1:goto J
default:}
o: *_i32(a,uint32(am))=1
aO=Fn34278(m,2436)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if aO!=0{goto K
}
L: *_i32(a,uint32(am)+4)=aO
bv= *_i32(a,uint32(d)+32)
if bv==0{goto M
}
dD= *_i32(a,uint32(bv)+8)
*_i32(a,uint32(f)+176)=dD
bw=p+1004
bx= *_i32(a,uint32(d)+32)
if bx!=0{goto N
}
aP=bw
O:Fn32547(m,aP,d,l1)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF=1
*_u8(a,uint32(aM)+2384)=uint8(dF)
bz=aP
bA=0
P:aQ=bz+bA
*_i32(a,uint32(f)+172)=aQ
dJ=int32(*_u8(a,uint32(d)+8))
if dJ!=1{goto p
}
dK= *_i32(a,uint32(d)+32)
if dK!=0{goto p
}
dL=int32(*_u8(a,uint32(d)+36))
if dL!=0{goto Q
}
p:dM=Fn31830(m,b+136)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
R:Fn32546(m,b+8,d,bu,l1)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn31831(m,b+136,b+8)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW=Fn32298(m,b+8)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *_i32(a,uint32(d)+40)
dZ=int32(*_u8(a,uint32(d)+36))
d0=Fn32290(m,ad,b+136)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if dZ!=0{goto S
}
bB=dY
T:an=bB
ao=1
U:d2=int32(*_u8(a,uint32(d)+720))
d3= *_i32(a,uint32(d)+724)
L= *_i32(a,uint32(d)+96)
x= *_i32(a,uint32(d)+76)
y= *_i32(a,uint32(d)+84)
C= *_i32(a,uint32(d)+68)
aJ= *_f64(a,uint32(d)+712)
aR= *_i32(a,uint32(d)+92)
D= *_i32(a,uint32(d)+72)
if ao==0{goto q
}
bC= -1
if base.B2i32(y!=bC)&base.B2i32(C!=bC)!=0{goto q
}
N=Fn35208(m,b+148,an,l1)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5=base.B2i32(y!= -1)
if y!= -1{goto r
}
if C!= -1{goto r
}
q=N
z=N
e:if aR!=0{goto s
}
if q==0{goto s
}
bF=1
if z|D!=0{goto V
}
bG=bF
W:if z<0{goto X
}
ap=bG
Y:if ap<q{goto Z
}
bH=ap
aa:if q<0{goto ab
}
bI=bH
ac:if 1000<=uint32(D){goto ad
}
bJ=D
ae:h=0
u=ap
r=bI
l=bJ
f:aS=0
*_i32(a,uint32(b)+128)=aS
*_i32(a,uint32(b)+104)=aS
d6=int32(*_u8(a,uint32(d)+36))
if d6==aS{goto af
}
if base.F64_ne(aJ,float64(0))!=0{goto ag
}
if x&L!= -1{goto ah
}
if y&C!= -1{goto ai
}
bW= -1
if ao==0{aY=bW
goto t
}
bX=8
at=b+bX
c4=0
*_i64(a,uint32(at)+12)=c4
*_i64(a,uint32(at)+20)=c4
*_i32(a,uint32(at)+8)=an
*_i32(a,uint32(at))=bX
ep= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=ep
id= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=id
ie= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=ie
ig= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=ig
aY=bW
t:F=aY
G= -1
c:T=c+108
bY=c+84
i=c+48
if d2!=0{goto aj
}
au=d3
ak:aZ= *_i32(a,uint32(b)+104)
if aZ!=0{goto al
}
am:U=b+8
er=base.I32_extend16_s(h)
es=base.I32_extend16_s(l)
et=int32(*_u8(a,uint32(d)+48))
*_u8(a,uint32(U)+4)=uint8(et)
*_u16(a,uint32(U)+2)=uint16(es)
*_u16(a,uint32(U))=uint16(er)
eu=0
*_u8(a,uint32(U)+8)=uint8(eu)
ev=int32(*_u8(a,uint32(U)+8))
*_u8(a,uint32(T)+8)=uint8(ev)
ik= *_i64(a,uint32(U))
*_i64(a,uint32(T))=ik
av=b+8
ew=int32(*_u8(a,uint32(d)+60))
if ew!=1{goto an
}
a0=int32(*_i16(a,uint32(d)+56))
b0=int32(*_u16(a,uint32(d)+728))
if base.I32_extend16_s(b0)<=0{goto ao
}
a1=b0
ap:if 0<a0{goto aq
}
b1=a1
ar:ex= *_i32(a,uint32(d)+88)
b2=ex
b3=b1
b4=a1
b5=5
as: *_i32(a,uint32(av)+8)=b5
*_u16(a,uint32(av)+4)=uint16(b2)
*_u16(a,uint32(av)+2)=uint16(b4)
*_u16(a,uint32(av))=uint16(b3)
ey= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bY)+8)=ey
il= *_i64(a,uint32(b)+8)
*_i64(a,uint32(bY))=il
ez= *_i32(a,uint32(d)+52)
if 0<ez{goto at
}
au:V=c+12
eH=int32(*_u8(a,uint32(d)+45))
*_i32(a,uint32(f)+132)=eH
eI=int32(*_u8(a,uint32(d)+732))
*_i32(a,uint32(f)+124)=eI
eJ= *_i32(a,uint32(d)+80)
if eJ== -1{aA=l
bb=h
goto u
}
if 9<=l{goto av
}
if h<2{I=l
Y=h
goto g
}
if l<=h{I=l
Y=h
goto g
}
ce=1
eS=Fn32502(m,b+72,ce,-1,0)
a=m.M
X=b+8
ax=b+72
eT=int32(*_u8(a,uint32(ax)+8))
if eT==1{goto aw
}
a9=int32(*_i16(a,uint32(ax)))
if 999<uint32(l){goto v
}
if l<a9{goto v
}
eV=Fn32502(m,X,a9,l,0)
a=m.M
h:eY=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(T)+8)=uint8(eY)
iq= *_i64(a,uint32(b)+8)
*_i64(a,uint32(T))=iq
I=l
Y=ce
g:eZ=int32(*_i16(a,uint32(d)+80))
e0=int32(*_u8(a,uint32(d)+46))
ay=b+8
*_i32(a,uint32(ay))=0
cf=I|I>>31
if cf==Y{goto ax
}
c5=0
ay: *_i64(a,uint32(ay)+4)=base.I64_extend_i32_u(base.I32_extend8_s(cf))&255|(base.I64_extend_i32_u(e0)<<32|base.I64_extend_i32_u(eZ)&65535<<16|c5)
e1= *_i32(a,uint32(ay)+8)
*_i32(a,uint32(V)+8)=e1
ir= *_i64(a,uint32(ay))
*_i64(a,uint32(V))=ir
e2= *_i32(a,uint32(i))
if e2!=2{aA=I
bb=Y
goto u
}
J= *_i32(a,uint32(d)+92)
ba= *_i32(a,uint32(d)+68)
if J|ba==0{goto az
}
cg= *_i32(a,uint32(d)+84)
if J|cg==0{goto aA
}
aa=b+8
if 0<J{goto aB
}
ci=J
aC:e6= *_i32(a,uint32(d)+72)
if J<e6{goto aD
}
cj=J
aE:e7=cj+cg
e8=J+ba
*_i32(a,uint32(aa)+24)=0
*_i64(a,uint32(aa)+16)=0
*_u16(a,uint32(aa)+14)=uint16(e8)
*_u16(a,uint32(aa)+12)=uint16(e7)
*_i32(a,uint32(aa)+8)= -1
*_i32(a,uint32(aa))=3
e9= *_i32(a,uint32(b)+32)
*_i32(a,uint32(i)+24)=e9
iy= *_i64(a,uint32(b)+24)
*_i64(a,uint32(i)+16)=iy
iz= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+8)=iz
iA= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i))=iA
w: *_i32(a,uint32(f)+72)=au
aA=I
bb=Y
u:fa=int32(*_u8(a,uint32(d)))
if fa!=0{goto x
}
fb= *_i32(a,uint32(d)+4)
if fb==1{goto aF
}
cl=b+8
*_i64(a,uint32(cl)+4)=0
*_i32(a,uint32(cl))=1
fd= *_i32(a,uint32(b)+16)
*_i32(a,uint32(V)+8)=fd
iC= *_i64(a,uint32(b)+8)
*_i64(a,uint32(V))=iC
x:aB= *_i32(a,uint32(d)+100)
fe= *_i32(a,uint32(d)+104)
ff= *_i32(a,uint32(d)+64)
aC=fe+ff
if aC==0{goto y
}
if aB==1{goto y
}
Fn32611(m,b+8,base.F64_convert_i32_s(aB),aC)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
i:Fn32606(m,c+144,b+8)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn32607(m,b+8)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if w!=0{goto aG
}
aH:fN=Fn32298(m,b+136)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP=Fn34397(m,bu)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
m.G0=b+192
ab=c+8
ac=c+232
fR= *_i32(a,uint32(ac)+12)
*_i32(a,uint32(e)+12)=fR
iJ= *_i64(a,uint32(ac)+4)
*_i64(a,uint32(e)+4)=iJ
Fn32293(m,e+16,c+248)
a=m.M
Fn32293(m,e+28,c+260)
a=m.M
base.MemoryCopy(m,e+40,c+272,int32(69))
cx=e+112
be=c+344
cy= *_i32(a,uint32(be))
*_i32(a,uint32(cx))=cy
cz=1
if uint32(cy-cz)<=uint32(cz){goto aI
}
aJ:iK= *_i64(a,uint32(ac)+128)
*_i64(a,uint32(e)+128)=iK
iL= *_i64(a,uint32(ac)+120)
*_i64(a,uint32(e)+120)=iL
Fn32605(m,e+136,c+368)
a=m.M
Fn32722(m,e+148,c+380)
a=m.M
Fn32722(m,e+160,c+392)
a=m.M
fT= *_i32(a,uint32(ac)+180)
*_i32(a,uint32(e)+180)=fT
iM= *_i64(a,uint32(ac)+172)
*_i64(a,uint32(e)+172)=iM
Fn34403(m,e+184,c+416)
a=m.M
fU= *_i32(a,uint32(ab)+12)
*_i32(a,uint32(e)+12)=fU
iN= *_i64(a,uint32(ab)+4)
*_i64(a,uint32(e)+4)=iN
Fn32292(m,e+16,c+24)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
Fn32292(m,e+28,c+36)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
base.MemoryCopy(m,e+40,c+48,int32(69))
Fn32716(m,e+112,c+120)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
iO= *_i64(a,uint32(ab)+128)
*_i64(a,uint32(e)+128)=iO
iP= *_i64(a,uint32(ab)+120)
*_i64(a,uint32(e)+120)=iP
Fn32606(m,e+136,c+144)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
Fn32723(m,e+148,c+156)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
Fn32723(m,e+160,c+168)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1= *_i32(a,uint32(ab)+180)
*_i32(a,uint32(e)+180)=f1
iQ= *_i64(a,uint32(ab)+172)
*_i64(a,uint32(e)+172)=iQ
f2=Fn34405(m,e+184,c+192)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4=Fn34397(m,c+192)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
Fn32724(m,c+168)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Fn32724(m,c+156)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
Fn32607(m,c+144)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
Fn32717(m,c+120)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga=Fn32298(m,c+36)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=Fn32298(m,c+24)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge=Fn34397(m,c+416)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
Fn32724(m,c+392)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
Fn32724(m,c+380)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
Fn32607(m,c+368)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
Fn32717(m,c+344)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk=Fn32298(m,c+260)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm=Fn32298(m,c+248)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
m.G0=c+464
Fn32449(m,e+232,e,br)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(l0)+112)
Fn32447(m,gq+752,e+232)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
Fn32448(m,e+232)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
gt=Fn34397(m,e+184)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
Fn32724(m,e+160)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
Fn32724(m,e+148)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
Fn32607(m,e+136)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn32717(m,e+112)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz=Fn32298(m,e+28)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
gB=Fn32298(m,e+16)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
cA= *_i32(a,uint32(l0)+112)
bf= *_i32(a,uint32(cA)+744)
if bf!=0{goto aK
}
aL: *_i32(a,uint32(cA)+744)=0
gG= *_i32(a,uint32(l0)+112)
gH= *(*int32)(unsafe.Add(a,_consts[375]))
if gH==2{goto z
}
gI=Fn35370(m,28248000)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if gI==0{goto z
}
Fn32438(m,28247264)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[376]))=0
Fn35371(m,28248000)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
z:gM=Fn32440(m,gG+8,28247264,1)
a=m.M
v= *_i32(a,uint32(l0)+112)
if gM==0{goto aM
}
gO=int32(*_u16(a,uint32(v)+660))
gP=int32(*_u16(a,uint32(v)+532))
cB=int32(*_u16(a,uint32(v)+184))
if cB&1!=0{goto aN
}
gQ= *_i32(a,uint32(v)+188)
bg=base.I32_extend16_s(cB)
if bg<0{goto aO
}
cC=bg>>5
aP:if cC!=1{goto A
}
gR= *_i32(a,uint32(v)+196)
if bg&2!=0{goto aQ
}
cD=gR
aR:gS=int32(*_u16(a,uint32(cD)))
cE=base.B2i32(gS==45)
aS:if cE==0{goto A
}
gT=int32(*_u16(a,uint32(v)+312))
if uint32((gT|(gO|gP))&65535)<32{goto aT
}
A:gU=0
*_u8(a,uint32(v)+uint32(_consts[377]))=uint8(gU)
b:cX= *_i32(a,uint32(l0)+112)
bl= *_i32(a,uint32(cX)+992)
*_i32(a,uint32(cX)+992)=0
if bl!=0{goto aU
}
aV:cY= *_i32(a,uint32(l0)+112)
bm= *_i32(a,uint32(cY)+996)
*_i32(a,uint32(cY)+996)=0
if bm!=0{goto aW
}
aX:cZ= *_i32(a,uint32(l0)+112)
hi=int32(*_u8(a,uint32(cZ)+3400))
if hi==1{goto aY
}
aZ:c0=Fn31828(m,e+232,cZ+3404)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
c1=c0+12
hk= *_i32(a,uint32(l1))
if hk<=0{goto a0
}
B:hn=Fn32298(m,c0)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp= *_i32(a,uint32(l0)+112)
hq= *_i32(a,uint32(hp)+3464)
hr=Fn35351(m,hq,2000000000)
a=m.M
bn=Fn35350(m,0,hr)
a=m.M
*_i32(a,uint32(l0)+80)=bn
hs= *_i32(a,uint32(l0)+84)
if bn<hs{goto a1
}
a2:ht= *_i32(a,uint32(l0)+112)
hu= *_i32(a,uint32(ht)+3484)
hv=Fn35351(m,hu,127)
a=m.M
bo=Fn35350(m,0,hv)
a=m.M
*_i32(a,uint32(l0)+84)=bo
hw= *_i32(a,uint32(l0)+80)
if hw<bo{goto a3
}
a4:hx= *_i32(a,uint32(l0)+112)
hy= *_i32(a,uint32(hx)+3460)
hz=Fn35351(m,hy,2000000000)
a=m.M
bp=Fn35350(m,0,hz)
a=m.M
*_i32(a,uint32(l0)+88)=bp
hA= *_i32(a,uint32(l0)+92)
if bp<hA{goto a5
}
a6:hB= *_i32(a,uint32(l0)+112)
hC= *_i32(a,uint32(hB)+3476)
hD=Fn35351(m,hC,127)
a=m.M
bq=Fn35350(m,0,hD)
a=m.M
*_i32(a,uint32(l0)+92)=bq
hE= *_i32(a,uint32(l0)+88)
if hE<bq{goto a7
}
a8:hF= *_i32(a,uint32(l0)+112)
hG=int32(*_i8(a,uint32(hF)+68))
*_u8(a,uint32(l0)+76)=uint8(hG)
hH=Fn34397(m,br)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
n:m.G0=e+512
return
H:base.Wasm_trap_unreachable()
for{}
I: *_i32(a,uint32(l1))=7
goto n
a:return
J:aN= *_i32(a,uint32(am)+4)
if aN==0{goto o
}
dx= *_i32(a,uint32(aN))
dy= *_i32(a,uint32(dx)+4)
m.T0[dy].(func(*base.Module,int32))(m,aN)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto o
K:dB=Fn31892(m,aO,aL)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto L
N:dG=1
*_u8(a,uint32(aM)+266)=uint8(dG)
Fn32548(m,p+1268,bx,d,l1)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=int32(*_u8(a,uint32(aM)+2384))
if dI!=0{goto a9
}
by=264
ba:bz=bw
bA=by
goto P
M:aP=p+1004
goto O
a9:by=0
goto ba
Q:dO= *_i32(a,uint32(aQ))
dP= *_i32(a,uint32(dO)+20)
dQ=m.T0[dP].(func(*base.Module,int32)int32)(m,aQ)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=Fn31830(m,b+136)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dQ!=0{goto R
}
an=0
ao=0
goto U
S:bB=0
goto T
q:q=C
z=y
goto e
r:if d5==0{goto bb
}
if N<y{goto bc
}
bE=N
bd:q=bE
z=y
goto e
bb:if N<C{goto be
}
bD=C
bf:q=C
z=bD
goto e
be:bD=N
goto bf
bc:bE=y
goto bd
s:bK=0
if bK<z{goto bg
}
O=bK
bh:if O<q{goto bi
}
bL=O
bj:if q<0{goto bk
}
aq=bL
bl:if uint32(aR-1000)<4294966297{goto bm
}
P=aR
bn:if D<0{h=P
u=O
r=aq
l= -1
goto f
}
if D<P{h=P
u=O
r=aq
l=P
goto f
}
if 999<uint32(D){goto bo
}
bM=D
bp:h=P
u=O
r=aq
l=bM
goto f
V:bG=z
goto W
X:ap=bF
goto Y
Z:bH=q
goto aa
ab:bI= -1
goto ac
ad:bJ= -1
goto ae
bg:O=z
goto bh
bi:bL=q
goto bj
bk:aq= -1
goto bl
bm:P=1
goto bn
bo:bM= -1
goto bp
af:ar=b+72
c3=0
*_i64(a,uint32(ar)+12)=c3
*_i64(a,uint32(ar)+20)=c3
*_i32(a,uint32(ar)+8)=an
*_i32(a,uint32(ar))=8
E=b+8
d7=m.G0
g=d7-48
m.G0=g
*_i32(a,uint32(g)+44)=0
A=b+72
d8= *_i32(a,uint32(A))
if d8==9{goto bq
}
bN=b+148
d9= *_i32(a,uint32(A)+8)
c7=Fn35209(m,bN,d9,g+44)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(A)+8)
ae=Fn35208(m,bN,eb,g+44)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if base.F64_ne(c7,float64(0))!=0{goto br
}
*_i64(a,uint32(g)+24)=0
*_i32(a,uint32(g)+20)= -1
ee=base.B2i32(uint32(ae)<1000)
if uint32(ae)<1000{goto bs
}
bO=9
bt: *_i32(a,uint32(g)+8)=bO
if uint32(ae)<1000{goto bu
}
bP=65810
bv: *_i32(a,uint32(g)+16)=bP
bw:ef= *_i32(a,uint32(A)+24)
*_i32(a,uint32(g)+32)=ef
bQ= *_i32(a,uint32(g)+44)
if bQ<=0{goto C
}
*_i32(a,uint32(E)+24)=0
*_i32(a,uint32(E))=9
*_i32(a,uint32(E)+8)=bQ
bx:m.G0=g+48
eg= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=eg
hR= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=hR
hS= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=hS
hT= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=hT
F=x
G=L
goto c
C:hN= *_i64(a,uint32(g)+32)
*_i64(a,uint32(E)+24)=hN
hO= *_i64(a,uint32(g)+24)
*_i64(a,uint32(E)+16)=hO
hP= *_i64(a,uint32(g)+16)
*_i64(a,uint32(E)+8)=hP
hQ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(E))=hQ
goto bx
bq:hJ= *_i64(a,uint32(A)+24)
*_i64(a,uint32(g)+32)=hJ
hK= *_i64(a,uint32(A)+16)
*_i64(a,uint32(g)+24)=hK
hL= *_i64(a,uint32(A)+8)
*_i64(a,uint32(g)+16)=hL
hM= *_i64(a,uint32(A))
*_i64(a,uint32(g)+8)=hM
goto C
br:Fn32691(m,g+8,c7)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto bw
bs:bO=2
goto bt
bu:bP=ae<<16|ae
goto bv
ag:aT=0
if r<aT{as=aT
goto j
}
c8=base.F64_add(aJ,aJ)
if base.F64_le(c8,float64(1))==0{as=aT
goto j
}
bR= -1
c9=c8
by:aU=bR+1
bS=base.B2i32(r<=aU)
if r<=aU{as=bS
goto j
}
da=base.F64_mul(c9,float64(10))
if base.F64_le(da,float64(1))!=0{bR=aU
c9=da
goto by
}
as=bS
j:if as!=0{goto bz
}
Fn32691(m,b+72,aJ)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
n=b+8
s=b+72
ej= *_i32(a,uint32(s))
if ej==9{goto bA
}
if uint32(u)<=999{goto bB
}
*_i32(a,uint32(n)+24)=0
*_i32(a,uint32(n))=9
*_i32(a,uint32(n)+8)=65810
D:em= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=em
h4= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=h4
h5= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=h5
h6= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=h6
F=x
G=L
goto c
bz:Q=b+8
*_i32(a,uint32(Q)+24)=0
*_i64(a,uint32(Q)+16)=0
*_i32(a,uint32(Q)+12)= -1
*_u16(a,uint32(Q)+10)=uint16(r)
*_u16(a,uint32(Q)+8)=uint16(u)
*_i32(a,uint32(Q))=2
eh= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=eh
hU= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=hU
hV= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=hV
hW= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=hW
F=x
G=L
goto c
bA:hX= *_i64(a,uint32(s)+24)
*_i64(a,uint32(n)+24)=hX
hY= *_i64(a,uint32(s)+16)
*_i64(a,uint32(n)+16)=hY
hZ= *_i64(a,uint32(s)+8)
*_i64(a,uint32(n)+8)=hZ
h0= *_i64(a,uint32(s))
*_i64(a,uint32(n))=h0
goto D
bB: *_u16(a,uint32(n)+18)=uint16(u)
ek=int32(*_u16(a,uint32(s)+16))
*_u16(a,uint32(n)+16)=uint16(ek)
h1= *_i64(a,uint32(s)+8)
*_i64(a,uint32(n)+8)=h1
h2= *_i64(a,uint32(s))
*_i64(a,uint32(n))=h2
h3= *_i64(a,uint32(s)+20)
*_i64(a,uint32(n)+20)=h3
el= *_i32(a,uint32(s)+28)
*_i32(a,uint32(n)+28)=el
goto D
ah:R=b+8
bT=1
if L<=bT{goto bC
}
aV=L
bD:if 999<=aV{goto bE
}
af=aV
bF:aW=999
if aW<=x{goto bG
}
bU=x
bH:if x<af{goto bI
}
bV=bU
bJ:if x<0{goto bK
}
aX=bV
bL: *_i32(a,uint32(R)+24)=0
*_i64(a,uint32(R)+16)=0
*_u16(a,uint32(R)+14)=uint16(aX)
*_u16(a,uint32(R)+12)=uint16(af)
*_i32(a,uint32(R)+8)= -1
*_i32(a,uint32(R))=3
en= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=en
h7= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=h7
h8= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=h8
h9= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=h9
F=aX
G=af
goto c
bC:aV=bT
goto bD
bE:af=999
goto bF
bG:bU=aW
goto bH
bI:bV=af
goto bJ
bK:aX=aW
goto bL
ai:S=b+8
*_i32(a,uint32(S)+24)=0
*_i64(a,uint32(S)+16)=0
*_i32(a,uint32(S)+12)= -1
*_u16(a,uint32(S)+10)=uint16(r)
*_u16(a,uint32(S)+8)=uint16(u)
*_i32(a,uint32(S))=2
eo= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+128)=eo
ia= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+120)=ia
ib= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+112)=ib
ic= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+104)=ic
aY= -1
goto t
aj:au=4
goto ak
al: *_i32(a,uint32(f)+72)=au
ih= *_i64(a,uint32(b)+104)
*_i64(a,uint32(i))=ih
ii= *_i64(a,uint32(b)+112)
*_i64(a,uint32(i)+8)=ii
ij= *_i64(a,uint32(b)+120)
*_i64(a,uint32(i)+16)=ij
eq= *_i32(a,uint32(b)+128)
*_i32(a,uint32(i)+24)=eq
goto am
an:bZ=65535
b2=65534
b3=bZ
b4=bZ
b5=0
goto as
ao:a1=a0
goto ap
aq:b1=a0
goto ar
at:a2=b+8
eA= *_i32(a,uint32(d)+380)
b6=int32(*_i16(a,uint32(d)+376))
if b6<0{goto bM
}
b7=b6>>5
bN:if b7<=0{goto bO
}
a3=p+380
b8=0
eB= *_i32(a,uint32(a3)+8)
a4=int32(*_i16(a,uint32(a3)+4))
if a4<b8{goto bP
}
a5=a4>>5
bQ:if uint32(a5)<=uint32(b8){ag=65535
goto d
}
eC= *_i32(a,uint32(a3)+16)
if a4&2!=0{goto bR
}
a6=eC
bS:H=int32(*_u16(a,uint32(a6+0)))
if H&63488!=55296{ag=H
goto d
}
if H&1024==0{goto bT
}
ag=H
d:ca=ag
bU:cb=ca
bV:eD= *_i32(a,uint32(d)+52)
eE= *_i32(a,uint32(d)+368)
eF=int32(*_u8(a,uint32(d)+364))
if eF!=0{goto bW
}
cc=eE
bX: *_i32(a,uint32(a2)+8)=cc
*_i32(a,uint32(a2)+4)=cb
*_i32(a,uint32(a2))=eD
cd=c+96
eG= *_i32(a,uint32(b)+16)
*_i32(a,uint32(cd)+8)=eG
im= *_i64(a,uint32(b)+8)
*_i64(a,uint32(cd))=im
goto au
bM:b7=eA
goto bN
bO:cb=32
goto bV
bP:a5=eB
goto bQ
bR:a6=p+386
goto bS
bT:if 1==a5{ag=H
goto d
}
b9=int32(*_u16(a,uint32(a6+2)))
if b9&64512!=56320{ag=H
goto d
}
ca=H<<10+b9-56613888
goto bU
bW:cc=0
goto bX
av:a7=b+72
if uint32(h)<=999{goto bY
}
eL=1
*_u8(a,uint32(a7)+8)=uint8(eL)
*_i32(a,uint32(a7))=65810
bZ:W=b+8
aw=b+72
eM=int32(*_u8(a,uint32(aw)+8))
if eM==1{goto b0
}
a8=int32(*_i16(a,uint32(aw)))
if 999<uint32(h){goto E
}
if h<a8{goto E
}
eO=Fn32502(m,W,a8,h,0)
a=m.M
k:eR=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(T)+8)=uint8(eR)
io= *_i64(a,uint32(b)+8)
*_i64(a,uint32(T))=io
I=h
Y=h
goto g
bY:eK=Fn32502(m,a7,h,-1,0)
a=m.M
goto bZ
b0:eN= *_i32(a,uint32(aw)+8)
*_i32(a,uint32(W)+8)=eN
in= *_i64(a,uint32(aw))
*_i64(a,uint32(W))=in
goto k
E:if h!= -1{eQ=1
*_u8(a,uint32(W)+8)=uint8(eQ)
*_i32(a,uint32(W))=65810
goto k
}
eP=Fn32502(m,W,a8,-1,0)
a=m.M
goto k
aw:eU= *_i32(a,uint32(ax)+8)
*_i32(a,uint32(X)+8)=eU
ip= *_i64(a,uint32(ax))
*_i64(a,uint32(X))=ip
goto h
v:if l!= -1{eX=1
*_u8(a,uint32(X)+8)=uint8(eX)
*_i32(a,uint32(X))=65810
goto h
}
eW=Fn32502(m,X,a9,-1,0)
a=m.M
goto h
ax:c5=256
goto ay
az:az=b+8
*_i32(a,uint32(az)+24)=0
*_i32(a,uint32(az))=1
c6=0
*_i64(a,uint32(az)+8)=c6
*_i64(a,uint32(az)+13)=c6
e3= *_i32(a,uint32(b)+32)
*_i32(a,uint32(i)+24)=e3
is= *_i64(a,uint32(b)+24)
*_i64(a,uint32(i)+16)=is
it= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+8)=it
iu= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i))=iu
goto w
aA:Z=b+8
ch=1
e4=ba+ch
*_i32(a,uint32(Z)+24)=0
*_i64(a,uint32(Z)+16)=0
*_u16(a,uint32(Z)+14)=uint16(e4)
*_u16(a,uint32(Z)+12)=uint16(ch)
*_i32(a,uint32(Z)+8)= -1
*_i32(a,uint32(Z))=3
e5= *_i32(a,uint32(b)+32)
*_i32(a,uint32(i)+24)=e5
iv= *_i64(a,uint32(b)+24)
*_i64(a,uint32(i)+16)=iv
iw= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+8)=iw
ix= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i))=ix
goto w
aB:ci=1
goto aC
aD:cj=ci
goto aE
aF:ck=b+8
*_i64(a,uint32(ck)+4)=1
*_i32(a,uint32(ck))=1
fc= *_i32(a,uint32(b)+16)
*_i32(a,uint32(V)+8)=fc
iB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(V))=iB
goto x
y:if aC!=0{goto b1
}
if aB!=1{goto b2
}
Fn32608(m,b+8)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
goto i
b1:Fn32609(m,b+8,aC)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto i
b2:Fn32610(m,b+8,base.F64_convert_i32_s(aB))
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto i
aG:Fn31831(m,p+3404,b+136)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
*_i32(a,uint32(p)+uint32(_consts[378]))=au
cm=0
*_u8(a,uint32(w)+8)=uint8(cm)
*_u8(a,uint32(p)+uint32(_consts[379]))=uint8(cm)
*_i32(a,uint32(w)+92)=bb
if aA== -1{goto b3
}
cn=aA
b4: *_i32(a,uint32(w)+72)=cn
co=0
if base.B2i32(ao==co)|base.B2i32(aZ!=8)==co{goto b5
}
fy=int32(*_u16(a,uint32(b)+120))
iI= *_i64(a,uint32(b)+112)
fz=int32(*_u16(a,uint32(b)+122))
cs=fy
aD=aZ
aj=iI
ct=fz
b6:if aD==2{goto b7
}
if uint32(aD-5)<=2{goto b8
}
dc=float64(0)
if aD!=3{aK=dc
aE=F
aF=u
aG=G
aH=r
goto l
}
aK=dc
aE=base.I32_wrap_i64(aj>>48)
aF=u
aG=base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(aj)>>32)))
aH=r
l: *_i32(a,uint32(w)+96)=aG
*_i32(a,uint32(w)+68)=aH
*_i32(a,uint32(w)+84)=aF
*_f64(a,uint32(p)+uint32(_consts[380]))=aK
*_i32(a,uint32(w)+76)=aE
goto aH
b3:cn=2147483647
goto b4
b5:t=b+8
B=b+104
fn= *_i32(a,uint32(B))
if fn==9{goto b9
}
cp=b+148
fo= *_i32(a,uint32(B)+8)
db=Fn35209(m,cp,fo,l1)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq= *_i32(a,uint32(B)+8)
ah=Fn35208(m,cp,fq,l1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if base.F64_ne(db,float64(0))!=0{goto ca
}
*_i64(a,uint32(t)+16)=0
*_i32(a,uint32(t)+12)= -1
ft=base.B2i32(uint32(ah)<1000)
if uint32(ah)<1000{goto cb
}
cq=9
cc: *_i32(a,uint32(t))=cq
if uint32(ah)<1000{goto cd
}
cr=65810
ce: *_i32(a,uint32(t)+8)=cr
cf:fu= *_i32(a,uint32(B)+24)
*_i32(a,uint32(t)+24)=fu
cg:fv=int32(*_u16(a,uint32(b)+24))
iH= *_i64(a,uint32(b)+16)
fw= *_i32(a,uint32(b)+8)
fx=int32(*_u16(a,uint32(b)+26))
cs=fv
aD=fw
aj=iH
ct=fx
goto b6
b9:iD= *_i64(a,uint32(B)+24)
*_i64(a,uint32(t)+24)=iD
iE= *_i64(a,uint32(B)+16)
*_i64(a,uint32(t)+16)=iE
iF= *_i64(a,uint32(B)+8)
*_i64(a,uint32(t)+8)=iF
iG= *_i64(a,uint32(B))
*_i64(a,uint32(t))=iG
goto cg
ca:Fn32691(m,t,db)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto cf
cb:cq=2
goto cc
cd:cr=ah<<16|ah
goto ce
b7:cu=base.I32_wrap_i64(aj)
aK=float64(0)
aE=F
aF=base.I32_extend16_s(cu)
aG=G
aH=cu>>16
goto l
b8:j=b+8
ak=0
*_i64(a,uint32(j)+8)=ak
bc=0
*_u8(a,uint32(j)+4)=uint8(bc)
*_u16(a,uint32(j)+16)=uint16(bc)
*_i64(a,uint32(j)+24)=ak
*_i64(a,uint32(j)+32)=ak
*_i64(a,uint32(j)+40)=ak
*_i64(a,uint32(j)+48)=ak
*_u16(a,uint32(j)+56)=uint16(bc)
*_i32(a,uint32(j))=25855028
Fn32409(m,j,aj)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
cv=base.I32_extend16_s(cs)
fB=m.G0
bd=fB-16
m.G0=bd
fC= *_i32(a,uint32(j)+12)
if fC==0{goto F
}
fD= *_i32(a,uint32(j)+8)
fE=Fn34595(m,fD,cv,b+16)
a=m.M
fF= *_i32(a,uint32(j)+32)
fG=Fn34595(m,fF,cv,b+40)
a=m.M
if(fE|fG)&255!=0{goto F
}
fH= *_i32(a,uint32(j)+8)
fI= *_i32(a,uint32(j)+12)
fJ=Fn34595(m,fH,fI,bd+12)
a=m.M
F:m.G0=bd+16
iR=Fn32416(m,j)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
fL=Fn32393(m,j)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
cw=base.I32_extend16_s(ct)
aK=iR
aE=F
aF=cw
aG=G
aH=cw
goto l
aI:fS= *_i32(a,uint32(be)+4)
*_i32(a,uint32(cx)+4)=fS
*_i32(a,uint32(be)+4)=0
goto aJ
aK:gD= *_i32(a,uint32(bf))
gE= *_i32(a,uint32(gD)+4)
m.T0[gE].(func(*base.Module,int32))(m,bf)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
goto aL
aM:gN=0
*_u8(a,uint32(v)+uint32(_consts[377]))=uint8(gN)
goto b
aT:gV= *_i32(a,uint32(l0))
gW= *_i32(a,uint32(gV)+156)
o=m.T0[gW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
k= *_i32(a,uint32(l0)+112)
bh= *_i32(a,uint32(k)+64)
cF=int32(*_u8(a,uint32(k)+68))
if cF!=1{goto G
}
cG=0
if base.B2i32(bh!=3)&base.B2i32(cG<bh)==cG{goto ch
}
ci:gZ=0
*_u8(a,uint32(k)+uint32(_consts[377]))=uint8(gZ)
goto b
aN:cE=1
goto aS
aO:cC=gQ
goto aP
aQ:cD=v+186
goto aR
G:bi= *_i32(a,uint32(k)+3484)
if 11<=bi{goto cj
}
g1= *_i32(a,uint32(k)+3476)
if 0<g1{goto ck
}
cJ= *_i32(a,uint32(o)+1924)
if uint32(cJ)<=65535{goto cl
}
cm:g4=0
*_u8(a,uint32(k)+uint32(_consts[377]))=uint8(g4)
goto b
ch:gY= *_i32(a,uint32(o)+76)
cH=int32(*_i16(a,uint32(o)+72))
if cH<0{goto cn
}
cI=cH>>5
co:if cI==1{goto G
}
goto ci
cn:cI=gY
goto co
cj:g0=0
*_u8(a,uint32(k)+uint32(_consts[377]))=uint8(g0)
goto b
ck:g2=0
*_u8(a,uint32(k)+uint32(_consts[377]))=uint8(g2)
goto b
cp:cM= *_i32(a,uint32(k)+3464)
*_u16(a,uint32(k)+uint32(_consts[381]))=uint16(cJ)
g5=1
*_u8(a,uint32(k)+uint32(_consts[377]))=uint8(g5)
cN=0
if cF==cN{aI=cN
goto m
}
if bh!=3{aI=0
goto m
}
g6= *_i32(a,uint32(o)+76)
bj=int32(*_i16(a,uint32(o)+72))
if bj<0{goto cq
}
cO=bj>>5
cr:if cO==0{aI=65535
goto m
}
g7= *_i32(a,uint32(o)+84)
if bj&2!=0{goto cs
}
cP=g7
ct:g8=int32(*_u16(a,uint32(cP)))
aI=g8
m: *_u16(a,uint32(k)+uint32(_consts[382]))=uint16(aI)
g9= *_i32(a,uint32(o)+396)
bk=int32(*_i16(a,uint32(o)+392))
if bk<0{goto cu
}
cQ=bk>>5
cv:if cQ!=0{goto cw
}
cS=65535
cx: *_u16(a,uint32(k)+uint32(_consts[383]))=uint16(cS)
cT=127
if uint32(cT)<=uint32(cM){goto cy
}
cU=cM
cz: *_u8(a,uint32(k)+uint32(_consts[384]))=uint8(cU)
cV=0
if cV<bi{goto cA
}
cW=cV
cB: *_u8(a,uint32(k)+uint32(_consts[385]))=uint8(cW)
goto b
cl:g3= *_i32(a,uint32(o)+396)
cK=int32(*_i16(a,uint32(o)+392))
if cK<0{goto cC
}
cL=cK>>5
cD:if cL==1{goto cp
}
goto cm
cC:cL=g3
goto cD
cq:cO=g6
goto cr
cs:cP=o+74
goto ct
cu:cQ=g9
goto cv
cw:ha= *_i32(a,uint32(o)+404)
if bk&2!=0{goto cE
}
cR=ha
cF:hb=int32(*_u16(a,uint32(cR)))
cS=hb
goto cx
cE:cR=o+394
goto cF
cy:cU=cT
goto cz
cA:cW=bi
goto cB
aU:hc= *_i32(a,uint32(bl))
hd= *_i32(a,uint32(hc)+4)
m.T0[hd].(func(*base.Module,int32))(m,bl)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto aV
aW:hf= *_i32(a,uint32(bm))
hg= *_i32(a,uint32(hf)+4)
m.T0[hg].(func(*base.Module,int32))(m,bm)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
goto aX
aY: *_i32(a,uint32(l1))=65554
goto aZ
a0:c2=l0+98
if c1==0{hm=0
*_u16(a,uint32(c2))=uint16(hm)
goto B
}
Fn35774(m,c2,c1,3)
a=m.M
hl=0
*_u16(a,uint32(l0)+104)=uint16(hl)
goto B
a1: *_i32(a,uint32(l0)+84)=bn
goto a2
a3: *_i32(a,uint32(l0)+80)=bo
goto a4
a5: *_i32(a,uint32(l0)+92)=bp
goto a6
a7: *_i32(a,uint32(l0)+88)=bq
goto a8
}
func Fn31914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g int32
c= *_i32(a,uint32(l2))
if 0<c{goto a
}
b= *_i32(a,uint32(l0)+112)
if b==0{goto b
}
d=int32(*_u8(a,uint32(b)+44))
if d==0{goto c
}
d:f=0
*_u8(a,uint32(b)+44)=uint8(f)
*_i32(a,uint32(b)+48)=l1
Fn31908(m,l0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
a:return
b: *_i32(a,uint32(l2))=7
return
c:e= *_i32(a,uint32(b)+48)
if l1==e{goto a
}
goto d
e:return
}
func Fn32548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Q,R,c,k,S,l,n,T,U,e,V,o,W,b,X,Y int32
var x,Z,p,aa,y,h,i,z,ab,q,j,r,A,B,C,f int32
var ac,D,ad,s,t,E,F,u,G,v,H,I,J,K,L,g int32
var ae,d,af,w,ag,ah,ai,aj,ak,N,al,am,an,ao,ap,aq int32
var ar,as,at,au,O,av,aw,ax,ay,az,aA,aB,aC,aD,aE,P int32
var aF int32
var aG int64
_,_,_,_,_,_,_=am,ar,at,av,ax,az,aD
Q=0
R=m.G0
c=R-864
m.G0=c
*_u8(a,uint32(l0)+2116)=uint8(Q)
k=Fn31920(m,c+128,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=l0+4
n=0
e:T= *_i32(a,uint32(n<<2)+uint32(_consts[386]))
U=2
*_u16(a,uint32(c)+68)=uint16(U)
*_i32(a,uint32(c)+64)=26254004
e=Fn35580(m,c,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=c- -64
W=m.G0
b=W-96
m.G0=b
X= *_i32(a,uint32(l1)+4)
Y= *_i32(a,uint32(X))
x=Fn35250(m,Y,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x!=0{O=x
goto c
}
p=0
aa= *_i32(a,uint32(e)+8)
y=int32(*_i16(a,uint32(e)+4))
if y<p{goto f
}
h=y>>5
g:i=5
z=int32(*_u16(a,uint32(e)+4))
if z&1!=0{g=255
goto b
}
ab= *_i32(a,uint32(e)+8)
q=base.I32_extend16_s(z)
if q<0{goto h
}
j=q>>5
i:if p<j{goto j
}
r=j
k:A=j-r
if h<A{goto l
}
B=A
m:C=0
if C<=h{goto n
}
f=C
o:ac= *_i32(a,uint32(e)+16)
D=25838516
ad=base.B2i32(f<i)
s=base.B2i32(i<f)-ad
if f<i{goto p
}
t=i
q:if t<=0{g=s
goto b
}
if q&2!=0{goto r
}
E=ac
s:F=r<<1+E
if F==D{g=s
goto b
}
u=F
G=t+1
v=D
t:H=int32(*_u16(a,uint32(u)))
I=int32(*_u16(a,uint32(v)))
if H==I{goto u
}
g=int32(uint32(H-I)>>15)|1
b: *_i32(a,uint32(b)+16)=25838516
if base.I32_extend8_s(g)!=0{goto v
}
w: *_i32(a,uint32(b)+88)=25838528
ap=2
*_u16(a,uint32(b)+28)=uint16(ap)
*_i32(a,uint32(b)+92)=8
*_i32(a,uint32(b)+24)=26254004
aG= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b))=aG
Fn35561(m,b+24,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn35529(m,o,b+24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn35521(m,b+24)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
x:m.G0=b+96
ax=Fn35527(m,c- -64,o)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn32666(m,c- -64,k,0,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn32547(m,l,k,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn35521(m,c- -64)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
P=n+1
if P!=8{l=l+264
n=P
goto e
}
Fn31911(m,k)
a=m.M
aF=m.ExcPending
if aF==0{m.G0=c+864
return
}
a:return
c:av=Fn35527(m,o,O)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto x
f:h=aa
goto g
h:j=ab
goto i
j:r=p
goto k
l:B=h
goto m
n:f=B
goto o
p:t=f
goto q
r:E=e+6
goto s
u:J=2
K=1
L=G-K
if K<L{u=u+J
G=L
v=v+J
goto t
}
g=s
goto b
v: *_i32(a,uint32(b)+20)=25838516
ae= *_i32(a,uint32(l1)+4)
d=b+24
af=8
*_u16(a,uint32(d)+4)=uint16(af)
*_i32(a,uint32(d))=26254004
w= *_i32(a,uint32(b+20))
if w==0{goto y
}
ah=int32(*_u16(a,uint32(w+10)))
if ah!=0{goto z
}
aj=168
*_i32(a,uint32(d)+16)=w
*_u16(a,uint32(d)+4)=uint16(aj)
*_i32(a,uint32(d)+12)=6
d:ak= *_i32(a,uint32(ae))
N=Fn35250(m,ak,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn35521(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=ao
if N!=0{O=N
goto c
}
goto w
y:ag=2
*_u16(a,uint32(d)+4)=uint16(ag)
goto d
z:ai=1
*_u16(a,uint32(d)+4)=uint16(ai)
*_i64(a,uint32(d)+12)=0
goto d
}
func Fn32779(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,c,i,d,j,e,k,l,f,n,o,b int32
if l1!=1{goto c
}
c=Fn32778(m,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
j= *_i32(a,uint32(l2))
if d<j{b=d
goto b
}
e= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k)+16)
f=m.T0[l].(func(*base.Module,int32)int32)(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn34825(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f!=0{b=f
goto b
}
*_i32(a,uint32(l2))=7
b=0
b:return b
c:g=Fn32780(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn32780(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,b,z,A,i,o,B,p,q,j,C,D,E,F int32
var G,k,H,I,d,c,J,l,K,e,r,s,n,L,N,O int32
var P,f,Q,t,g,R,S,T,U,V,W,u,X,Y,Z,aa int32
var v int32
var h,ab int64
_,_=N,U
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-48
m.G0=b
if l1==2{goto e
}
j=l1
f:C= *(*int32)(unsafe.Add(a,_consts[387]))
if C==0{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[387]))
if D==2{goto c
}
E=Fn35370(m,28248120)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto c
}
Fn33793(m,23,21113)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=Fn34278(m,192)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k!=0{goto g
}
h: *(*int32)(unsafe.Add(a,_consts[388]))=k
Fn35371(m,28248120)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:u= *(*int32)(unsafe.Add(a,_consts[388]))
if u==0{goto b
}
X=Fn34793(m,u,l0,j,0,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=X
i:m.G0=b+48
return v
d:base.Wasm_trap_unreachable()
for{}
e:h=0
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=0
z=Fn34420(m,l0,8868403,b+16,32,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=2
ab= *_i64(a,uint32(b)+16)
if ab==32772547957449569{goto j
}
o=i
k:B= *_i32(a,uint32(b)+12)
if 0<B{goto l
}
p=o
m:if z<=0{goto n
}
q=p
o:j=q
goto f
a:return 0
j:o=12
goto k
l:p=i
goto m
n:q=i
goto o
b:Z=Fn32783(m,l0,j,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v=Z
goto i
g:I=m.G0
d=I-80
m.G0=d
*_i32(a,uint32(d)+12)=25862558
c=d+16
J=8
*_u16(a,uint32(c)+4)=uint16(J)
*_i32(a,uint32(c))=26254004
l= *_i32(a,uint32(d+12))
if l==0{goto p
}
e=Fn35766(m,l)
a=m.M
r=int32(*_u16(a,uint32(c)+4))
if e<=1023{goto q
}
*_i32(a,uint32(c)+8)=e
s=r| -32
r: *_i32(a,uint32(c)+16)=l
*_u16(a,uint32(c)+4)=uint16(s)
*_i32(a,uint32(c)+12)=e+1
s:n=Fn34791(m,k,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn35521(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=P
*_i32(a,uint32(n))=25862416
*_i32(a,uint32(d)+16)=0
f=Fn34278(m,136)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if f!=0{goto t
}
u:S= *_i32(a,uint32(n))
T= *_i32(a,uint32(S)+36)
U=m.T0[T].(func(*base.Module,int32,int32,int32)int32)(m,n,f,d+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
m.G0=d+80
goto h
p:K=2
*_u16(a,uint32(c)+4)=uint16(K)
goto s
q:s=r&31|e<<5
goto r
t:t=0
base.MemoryFill(m,f,t,int32(136))
g=Fn34783(m,f,t)
a=m.M
R=2
*_u16(a,uint32(g)+76)=uint16(R)
*_i32(a,uint32(g)+72)=26254004
*_i32(a,uint32(g))=25988368
*_i32(a,uint32(g))=25862324
goto u
}
func Fn32783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,el,em,en,b,eo,cd,f,ep,eq,er,es,ce,cf,et,eu int32
var ev,ew,ex,ey,cg,ch,ah,ez,ci,eA,eB,cj,eC,ck,eD,eE int32
var eF,cl,eG,cm,eH,R,e,aQ,eI,cn,eJ,eK,eL,co,cp,cq int32
var cr,g,eM,eN,aR,eO,eP,eQ,eR,cs,eS,eT,eU,eV,r,eW int32
var aS,eX,ai,ct,cu,eY,eZ,e0,e1,e2,j,e3,e4,aT,aU,cv int32
var e5,e6,e7,aV,aW,S,e8,e9,fa,fb,fc,fd,fe,ff,aX,cw int32
var aY,fg,cx,aj,fh,cy,aZ,fi,cz,ak,a0,cA,fj,a1,cB,cC int32
var cD,a2,cE,al,fk,cF,cG,am,J,a3,a4,fl,cH,an,cI,fm int32
var a5,a6,fn,ao,a7,cJ,cK,cL,cM,cN,cO,ap,T,a8,fo,N int32
var fp,cP,a9,aq,ba,cQ,cR,cS,bb,cT,bc,bd,fq,fr,fs,ft int32
var fu,fv,fw,ar,cU,be,U,fx,fy,as,fz,cV,cW,bf,cX,cY int32
var cZ,bg,c0,fA,c1,c2,c3,fB,fC,fD,fE,fF,fG,fH,fI,k int32
var fJ,bh,fK,at,c4,c5,fL,bi,bj,c6,c7,fM,c8,fN,bk,c9 int32
var fO,V,da,db,fP,dc,fQ,fR,fS,fT,fU,dd,fV,fW,fX,de int32
var df,fY,fZ,f0,f1,f2,f3,f4,f5,f6,s,f7,bl,f8,f9,ga int32
var gb,t,gc,bm,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp int32
var dg,gq,dh,gr,n,l,gs,gt,gu,gv,d,gw,gx,gy,gz,h int32
var gA,gB,bn,gC,gD,gE,bo,gF,gG,gH,bp,gI,gJ,gK,gL,gM int32
var bq,gN,c,gO,W,di,dj,dk,dl,dm,gP,dn,au,br,gQ,do int32
var av,dp,bs,gR,gS,gT,dq,dr,ds,dt,du,gU,dv,aw,bt,gV int32
var dw,ax,dx,gW,gX,gY,gZ,g0,O,g1,dy,dz,g2,g3,dA,dB int32
var dC,dD,o,g4,ay,g5,g6,g7,g8,g9,dE,ha,dF,hb,hc,hd int32
var he,hf,hg,hh,dG,hi,bu,az,u,dH,P,dI,X,dJ,bv,dK int32
var dL,hj,dM,dN,dO,dP,hk,dQ,aA,aB,aC,aD,dR,bw,dS,aE int32
var dT,dU,dV,dW,hl,bx,by,bz,bA,dX,dY,dZ,d0,hm,hn,d1 int32
var d2,d3,d4,bB,ho,bC,hp,hq,H,hr,bD,hs,ht,d5,hu,bE int32
var d6,bF,hv,aF,hw,d7,hx,bG,hy,Y,hz,v,hA,bH,hB,hC int32
var hD,hE,d8,hF,hG,hH,hI,hJ,hK,hL,w,hM,bI,hN,hO,hP int32
var hQ,x,hR,bJ,hS,hT,hU,hV,hW,hX,hY,hZ,h0,h1,h2,h3 int32
var aG,h4,y,h5,bK,h6,h7,h8,h9,d9,ia,ib,ic,id,ie,ig int32
var ih,z,ii,bL,ij,ik,il,im,A,in,bM,io,ip,iq,ir,is int32
var it,iu,iv,iw,ix,iy,iz,iA,iB,ea,iC,eb,ec,iD,iE,iF int32
var iG,iH,ed,iI,iJ,iK,iL,iM,iN,ee,iO,iP,bN,iQ,iR,iS int32
var iT,iU,iV,iW,iX,iY,iZ,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,ef,aH,aI,bY,aJ,bZ,b0,b1,b2,b3,i0,i1,i2,eg,b4 int32
var i3,i4,i5,i6,i7,i8,i9,ja,aK,aL,b5,b6,b7,b8,b9,ca int32
var jb,C,D,I,Z,aa,ab,K,L,eh,jc,jd,je,jf,jg,jh int32
var cb,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,js,jt,Q,p,aM int32
var B,aN,ei,ju,jv,jw,jx,jy,ac,ej,jz,jA,jB,jC,jD,ad int32
var jE,jF,jG,jH,jI,q,E,F,G,jJ,jK,jL,cc,jM,jN,jO int32
var aO,aP,ae,jP,jQ,jR,af,ag int32
var ek int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eP,eY,e0,fc,fe,fq,fs,fu,fB,fF,fH,fQ,fW,fZ,f1,f3
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=f5,gi,gl,g6,g8,hc,he,hH,hJ,hX,h0,ic,ie,it,iw,iA
_,_,_,_,_,_,_,_,_=iD,iF,iK,i0,jm,jo,jq,js,jK
i=0
el=m.G0
em=m.G4
if el-em<65536{goto U
}
en=m.G0
b=en-448
m.G0=b
eo= *_i32(a,uint32(l2))
if 0<eo{af=b
ag=i
goto c
}
if 17<=uint32(l1){goto V
}
cd=1
if l1==8{goto W
}
f=l1
X:if cd<<(uint(f)%32)&81182==0{goto Y
}
ep= *(*int32)(unsafe.Add(a,_consts[389]))
if ep==2{goto o
}
eq=Fn35370(m,28248128)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto o
}
Fn33793(m,23,21113)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
ce=0
*_i32(a,uint32(b)+380)=ce
cf=Fn35240(m,20423,20424,ce,b+380)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[390]))=cf
eu= *_i32(a,uint32(b)+380)
if 0<eu{goto Z
}
*_i32(a,uint32(cf)+20)=21114
aa:Fn35371(m,28248128)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
o:ew= *(*int32)(unsafe.Add(a,_consts[390]))
if ew!=0{goto ab
}
cm=Fn32906(m,l0,l2)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
R=cm
e=cm
ac:aQ=0
eI= *_i32(a,uint32(l2))
if aQ<eI{aO=b
aP=aQ
ae=e
goto h
}
cn=0
*_i32(a,uint32(b)+444)=cn
eJ=2
*_u16(a,uint32(b)+384)=uint16(eJ)
*_i32(a,uint32(b)+380)=26254004
eK=int32(*_u8(a,uint32(l0)+4))
switch eK{case 0:cq=9844351
goto p
case 1:goto ad
case 2:goto ae
default:}
base.Wasm_trap_unreachable()
for{}
U:base.Wasm_trap_unreachable()
for{}
c:m.G0=af+448
return ag
V: *_i32(a,uint32(l2))=1
af=b
ag=i
goto c
W:f=cd
goto X
Y: *_i32(a,uint32(l2))=16
af=b
ag=i
goto c
a:return 0
Z: *(*int32)(unsafe.Add(a,_consts[390]))=0
goto aa
ab:ex=int32(*_u8(a,uint32(l0)+4))
switch ex{case 0:ah=9844351
goto i
case 1:goto af
case 2:goto ag
default:}
base.Wasm_trap_unreachable()
for{}
ah:Fn35368(m,28248088)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB= *(*int32)(unsafe.Add(a,_consts[390]))
cj=Fn35250(m,eB,ci)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if cj==0{goto ai
}
cl=cj
aj:eG= *(*int32)(unsafe.Add(a,_consts[391]))
Fn37808(m,eG)
a=m.M
R=cl
e=i
goto ac
i:ez=Fn37997(m,ah)
a=m.M
ci=Fn35783(m,ah,ez)
a=m.M
goto ah
ag:ey= *_i32(a,uint32(l0)+28)
cg= *_i32(a,uint32(ey)+4)
if cg!=0{goto ak
}
ch=9844351
al:ah=ch
goto i
af:ah=l0+19
goto i
ak:ch=cg
goto al
ai:ck=Fn32906(m,l0,l2)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE= *(*int32)(unsafe.Add(a,_consts[390]))
Fn35255(m,eE,ci,ck,l2)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
cl=ck
goto aj
h:if ae==0{af=aO
ag=aP
goto c
}
jP= *_i32(a,uint32(ae))
jQ= *_i32(a,uint32(jP)+4)
m.T0[jQ].(func(*base.Module,int32))(m,ae)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
af=aO
ag=aP
goto c
q:g=Fn35658(m,cn,cr,l2)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(l2))
if 0<eN{q=b
E=aQ
F=g
G=e
goto b
}
aR=Fn34278(m,2436)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if aR!=0{goto am
}
an:Fn31672(m,b+444,aR,l2)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
cs=0
eS= *_i32(a,uint32(l2))
if cs<eS{q=b
E=cs
F=g
G=e
goto b
}
eT= *_i32(a,uint32(f<<2)+uint32(_consts[392]))
eU=Fn32747(m,l0,R+73,eT,l2)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
*_i32(a,uint32(b)+312)=eU
r=b+316
eW=8
*_u16(a,uint32(r)+4)=uint16(eW)
*_i32(a,uint32(r))=26254004
aS= *_i32(a,uint32(b+312))
if aS==0{goto ao
}
ai=Fn35766(m,aS)
a=m.M
ct=int32(*_u16(a,uint32(r)+4))
if ai<=1023{goto ap
}
*_i32(a,uint32(r)+8)=ai
cu=ct| -32
aq: *_i32(a,uint32(r)+16)=aS
*_u16(a,uint32(r)+4)=uint16(cu)
*_i32(a,uint32(r)+12)=ai+1
ar:eY=Fn35529(m,b+380,r)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0=Fn35521(m,r)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(b)+312)
*_i32(a,uint32(b)+12)=e2
j=0
e3= *_i32(a,uint32(l2))
if j<e3{q=b
E=j
F=g
G=e
goto b
}
if 16<uint32(l1){goto j
}
if int32(1)<<(uint(l1)%32)&78852==0{goto j
}
e4= *_i32(a,uint32(b)+444)
aT= *_i32(a,uint32(e4)+2036)
if aT==0{goto j
}
aU=0
as:cv=aU+2
e5=int32(*_u16(a,uint32(aT+aU)))
if e5!=0{aU=cv
goto as
}
Fn32795(m,b+380,aT,(cv-2)>>1)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
j:e7=int32(*_i8(a,uint32(R)+72))
if e7!=0{goto at
}
if f==10{goto au
}
av:gp= *_i32(a,uint32(b)+444)
dg=Fn34278(m,116)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if dg==0{goto aw
}
dh=b+380
gr=m.G0
n=gr-48
m.G0=n
l=Fn31907(m,dg,gp,l2)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
gt= *_i32(a,uint32(l2))
if 0<gt{C=l
D=l2
I=b
Z=j
aa=f
ab=n
K=g
L=e
goto d
}
if 16<uint32(f){goto r
}
if int32(1)<<(uint(f)%32)&80900==0{goto r
}
gu= *_i32(a,uint32(l)+112)
Fn32666(m,dh,gu+8,2,l2)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if f!=11{aK=l
aL=l2
b5=b
b6=j
b7=f
b8=n
b9=g
ca=e
goto s
}
d=Fn34278(m,20)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if d==0{goto ax
}
gy= *_i32(a,uint32(l)+112)
gz= *_i32(a,uint32(gy)+744)
h=Fn34402(m,n+12,gz+1928)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
ek=0
*_i64(a,uint32(d)+4)=ek
*_i64(a,uint32(d)+12)=ek
*_i32(a,uint32(d))=25838504
gB= *_i32(a,uint32(l2))
if gB<=0{goto ay
}
ef=h
aH=l
aI=l2
bY=b
aJ=d
bZ=j
b0=f
b1=n
b2=g
b3=e
az:i0=Fn34397(m,ef)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
i2= *_i32(a,uint32(aI))
if 0<i2{goto aA
}
eg= *_i32(a,uint32(aH)+112)
b4= *_i32(a,uint32(eg)+40)
if b4!=0{goto aB
}
aC: *_i32(a,uint32(eg)+40)=aJ
aK=aH
aL=aI
b5=bY
b6=bZ
b7=b0
b8=b1
b9=b2
ca=b3
s:Fn31908(m,aK,aL)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
C=aK
D=aL
I=b5
Z=b6
aa=b7
ab=b8
K=b9
L=ca
d:m.G0=ab+48
eh=0
*_i32(a,uint32(I)+444)=eh
jc= *_i32(a,uint32(D))
if jc<=eh{goto aD
}
aE:jf= *_i32(a,uint32(C))
jg= *_i32(a,uint32(jf)+4)
m.T0[jg].(func(*base.Module,int32))(m,C)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
q=I
E=Z
F=K
G=L
b:if F!=0{goto aF
}
t:jK=Fn35521(m,q+380)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
cc= *_i32(a,uint32(q)+444)
if cc==0{aO=q
aP=E
ae=G
goto h
}
jM= *_i32(a,uint32(cc))
jN= *_i32(a,uint32(jM)+4)
m.T0[jN].(func(*base.Module,int32))(m,cc)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
aO=q
aP=E
ae=G
goto h
p:cr=cq
goto q
ad:cq=l0+19
goto p
ae:eL= *_i32(a,uint32(l0)+28)
co= *_i32(a,uint32(eL)+4)
if co!=0{goto aG
}
cp=9844351
aH:cr=cp
goto q
aG:cp=co
goto aH
am:eP=Fn31889(m,aR,l0,l2)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto an
ao:eX=2
*_u16(a,uint32(r)+4)=uint16(eX)
goto ar
ap:cu=ct&31|ai<<5
goto aq
aw: *_i32(a,uint32(l2))=7
q=b
E=j
F=g
G=e
goto b
k:ei=0
if p==ei{goto aI
}
ju= *_i32(a,uint32(p))
if ju<=0{goto aJ
}
aK:ac=0
e:ej=0
if p==ej{goto aL
}
jz= *_i32(a,uint32(p))
if jz<=0{goto aM
}
aN:ad=0
f:Fn32067(m,Q,ac,ad)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
jF= *_i32(a,uint32(p))
if jF<=0{goto aO
}
jG= *_i32(a,uint32(Q))
jH= *_i32(a,uint32(jG)+4)
m.T0[jH].(func(*base.Module,int32))(m,Q)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
q=aM
E=ei
F=B
G=aN
goto b
aP:cb=Fn33275(m,df,de,S,l2)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
jj= *_i32(a,uint32(cb))
jk= *_i32(a,uint32(jj)+188)
m.T0[jk].(func(*base.Module,int32,int32,int32))(m,cb,b+184,l2)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
jm=Fn34397(m,S)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
jo=Fn35521(m,b+184)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
jq=Fn35521(m,b+248)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
js=Fn35521(m,b+316)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
Q=cb
p=l2
aM=b
B=g
aN=e
goto k
at:aV=2
*_u16(a,uint32(b)+320)=uint16(aV)
aW=26254004
*_i32(a,uint32(b)+316)=aW
*_u16(a,uint32(b)+252)=uint16(aV)
*_i32(a,uint32(b)+248)=aW
*_u16(a,uint32(b)+188)=uint16(aV)
*_i32(a,uint32(b)+184)=aW
S=Fn34399(m,b+148)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *_i32(a,uint32(R))
fa= *_i32(a,uint32(e9)+12)
m.T0[fa].(func(*base.Module,int32,int32))(m,b+84,R)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=Fn35515(m,b+316,b+84,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=Fn35521(m,b+84)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
aX=b+316
cw=47
aY=0
fg= *_i32(a,uint32(b)+324)
cx=int32(*_i16(a,uint32(b)+320))
if cx<aY{goto aQ
}
aj=cx>>5
aR:fh= *_i32(a,uint32(aX)+16)
cy=int32(*_u16(a,uint32(aX)+4))
if cy&2!=0{goto aS
}
aZ=fh
aT:fi= *_i32(a,uint32(aX)+8)
cz=base.I32_extend16_s(cy)
if cz<0{goto aU
}
ak=cz>>5
aV:if aY<ak{goto aW
}
a0=ak
aX:cA=0
fj=m.G0
a1=fj-16
m.G0=a1
*_u16(a,uint32(a1)+14)=uint16(cw)
cB=ak-a0
if aj<cB{goto aY
}
cC=cB
aZ:cD=0
if cD<=aj{goto a0
}
a2=cD
a1:if a2<=0{am=cA
goto u
}
cE=a2<<1
al=aZ+a0<<1
a2:fk=int32(*_u16(a,uint32(al)))
if cw==fk{goto a3
}
cF=2
cG=cE-cF
if cG!=0{cE=cG
al=al+cF
goto a2
}
am=cA
u:m.G0=a1+16
if am!=0{goto a4
}
J= -1
a5:a3=b+316
a4=0
fl= *_i32(a,uint32(b)+324)
cH=int32(*_i16(a,uint32(b)+320))
if cH<a4{goto a6
}
an=cH>>5
a7:cI=int32(*_u16(a,uint32(a3)+4))
if cI&1!=0{goto a8
}
fm= *_i32(a,uint32(a3)+16)
a5=base.I32_extend16_s(cI)
if a5&2!=0{goto a9
}
a6=fm
ba:fn= *_i32(a,uint32(a3)+8)
if a5<0{goto bb
}
ao=a5>>5
bc:if a4<ao{goto bd
}
a7=ao
be:cJ=ao-a7
if an<cJ{goto bf
}
cK=cJ
bg:cL=0
if cL<=an{goto bh
}
cM=cL
bi:cN=Fn35769(m,a6+a7<<1,47,cM)
a=m.M
if cN!=0{goto bj
}
cO= -1
bk:ap=cO
bl:if J<ap{goto bm
}
Fn34404(m,S,l0)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW=Fn35515(m,b+184,b+316,0)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
de=3
bn:df=Fn34278(m,268)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if df!=0{goto aP
}
*_i32(a,uint32(l2))=7
fZ=Fn34397(m,S)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1=Fn35521(m,b+184)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3=Fn35521(m,b+248)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5=Fn35521(m,b+316)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
q=b
E=0
F=g
G=e
goto b
aQ:aj=fg
goto aR
aS:aZ=b+322
goto aT
aU:ak=fi
goto aV
aW:a0=aY
goto aX
aY:cC=aj
goto aZ
a0:a2=cC
goto a1
a3:am=al
goto u
a4:J=(am-aZ)>>1
goto a5
a6:an=fl
goto a7
a8:ap= -1
goto bl
a9:a6=b+322
goto ba
bb:ao=fn
goto bc
bd:a7=a4
goto be
bf:cK=an
goto bg
bh:cM=cK
goto bi
bj:cO=(cN-a6)>>1
goto bk
bm:T=0
*_i32(a,uint32(b)+80)=T
*_i32(a,uint32(b)+32)=40
*_u16(a,uint32(b)+36)=uint16(T)
*_i32(a,uint32(b)+28)=b+37
a8=b+316
fo=m.G0
N=fo-16
m.G0=N
fp= *_i32(a,uint32(a8)+8)
cP=int32(*_u16(a,uint32(a8)+4))
a9=base.I32_extend16_s(cP)
if a9<T{goto bo
}
aq=a9>>5
bp:if T<aq{goto bq
}
ba=aq
br:if cP&17==0{goto bs
}
bt:bc= -2
bd=b+322
v: *_i32(a,uint32(N)+12)=bd+ba<<1
fq=Fn35510(m,b+84,0,N+12,bc)
a=m.M
fr= *_i32(a,uint32(N)+12)
*_i32(a,uint32(N)+8)=fr
m.G0=N+16
fs=Fn34276(m,b+28,b+84,l2)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu=Fn35521(m,b+84)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
Fn32796(m,b+248,b+316,J+1,ap+(J^-1))
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
ar=b+316
cU=1
be=ap+cU
U=b+184
fx=int32(*_u8(a,uint32(U)+4))
if fx&cU!=0{goto bu
}
bv:as=int32(*_i16(a,uint32(ar)+4))
if be<0{goto bw
}
cV= *_i32(a,uint32(ar)+8)
cW=as>>5
if as<0{goto bx
}
bf=cW
by:if be<bf{goto bz
}
cX=bf
bA:cY=cV
cZ=cW
bg=cX
bB:c0=0
fA= *_i32(a,uint32(U)+8)
c1=int32(*_i16(a,uint32(U)+4))
if c1<c0{goto bC
}
c2=c1>>5
bD:if as<0{goto bE
}
c3=cZ
bF:fB=Fn35558(m,U,c0,c2,ar,bg,c3-bg)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD= *_i32(a,uint32(b)+28)
Fn34412(m,b+84,fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF=Fn34405(m,S,b+84)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH=Fn34397(m,b+84)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
*_i32(a,uint32(b)+24)=25862196
k=b+84
fJ=8
*_u16(a,uint32(k)+4)=uint16(fJ)
*_i32(a,uint32(k))=26254004
bh= *_i32(a,uint32(b+24))
if bh==0{goto bG
}
at=Fn35766(m,bh)
a=m.M
c4=int32(*_u16(a,uint32(k)+4))
if at<=1023{goto bH
}
*_i32(a,uint32(k)+8)=at
c5=c4| -32
bI: *_i32(a,uint32(k)+16)=bh
*_u16(a,uint32(k)+4)=uint16(c5)
*_i32(a,uint32(k)+12)=at+1
bJ:fL= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+8)=fL
bi=b+248
bj=int32(*_i16(a,uint32(bi)+4))
c6=int32(*_u16(a,uint32(k)+4))
if c6&1!=0{goto bK
}
c7=0
fM= *_i32(a,uint32(bi)+8)
if bj<c7{goto bL
}
c8=bj>>5
bM:fN= *_i32(a,uint32(k)+16)
bk=base.I32_extend16_s(c6)
if bk&2!=0{goto bN
}
c9=fN
bO:fO= *_i32(a,uint32(k)+8)
if bk<0{goto bP
}
V=bk>>5
bQ:da=0
if da<V{goto bR
}
db=da
bS:fP=Fn35535(m,bi,c7,c8,c9,V&(V>>31),db)
a=m.M
dc=fP
bT:fQ=Fn35521(m,k)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
fS=int32(*_u8(a,uint32(b)+36))
if fS!=0{goto bU
}
bV:if dc!=0{goto bW
}
dd=0
bX:de=dd
goto bn
bo:aq=fp
goto bp
bq:ba=T
goto br
bs:cQ=aq-ba
if J<cQ{goto bY
}
cR=cQ
bZ:cS=0
if cS<=J{goto b0
}
bb=cS
b1:if a9&2!=0{goto b2
}
cT= *_i32(a,uint32(a8)+16)
if cT!=0{bc=bb
bd=cT
goto v
}
goto bt
bY:cR=J
goto bZ
b0:bb=cR
goto b1
b2:bc=bb
bd=b+322
goto v
bu:fy=2
*_u16(a,uint32(U)+4)=uint16(fy)
goto bv
bw:fz= *_i32(a,uint32(ar)+8)
cY=fz
cZ=as>>5
bg=0
goto bB
bx:bf=cV
goto by
bz:cX=be
goto bA
bC:c2=fA
goto bD
bE:c3=cY
goto bF
bG:fK=2
*_u16(a,uint32(k)+4)=uint16(fK)
goto bJ
bH:c5=c4&31|at<<5
goto bI
bK:dc=(bj^ -1)&1
goto bT
bL:c8=fM
goto bM
bN:c9=b+90
goto bO
bP:V=fO
goto bQ
bR:db=V
goto bS
bU:fT= *_i32(a,uint32(b)+28)
Fn34280(m,fT)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto bV
bW:dd=3
goto bX
au: *_i32(a,uint32(b)+20)=25862224
s=b+316
f7=8
*_u16(a,uint32(s)+4)=uint16(f7)
*_i32(a,uint32(s))=26254004
bl= *_i32(a,uint32(b+20))
if bl==0{goto b3
}
f9=int32(*_u16(a,uint32(bl+2)))
if f9!=0{goto b4
}
gb=40
*_i32(a,uint32(s)+16)=bl
*_u16(a,uint32(s)+4)=uint16(gb)
*_i32(a,uint32(s)+12)=2
w: *_i32(a,uint32(b)+16)=25862228
t=b+248
gc=8
*_u16(a,uint32(t)+4)=uint16(gc)
*_i32(a,uint32(t))=26254004
bm= *_i32(a,uint32(b+16))
if bm==0{goto b5
}
ge=int32(*_u16(a,uint32(bm+4)))
if ge!=0{goto b6
}
gg=72
*_i32(a,uint32(t)+16)=bm
*_u16(a,uint32(t)+4)=uint16(gg)
*_i32(a,uint32(t)+12)=3
x:Fn31905(m,b+380,s,t)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi=Fn35521(m,t)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+4)=gk
gl=Fn35521(m,s)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
gn= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b))=gn
goto av
b3:f8=2
*_u16(a,uint32(s)+4)=uint16(f8)
goto w
b4:ga=1
*_u16(a,uint32(s)+4)=uint16(ga)
*_i64(a,uint32(s)+12)=0
goto w
b5:gd=2
*_u16(a,uint32(t)+4)=uint16(gd)
goto x
b6:gf=1
*_u16(a,uint32(t)+4)=uint16(gf)
*_i64(a,uint32(t)+12)=0
goto x
aA:i8= *_i32(a,uint32(aJ))
i9= *_i32(a,uint32(i8)+4)
m.T0[i9].(func(*base.Module,int32))(m,aJ)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
C=aH
D=aI
I=bY
Z=bZ
aa=b0
ab=b1
K=b2
L=b3
goto d
r:i6= *_i32(a,uint32(l)+112)
Fn32666(m,dh,i6+8,1,l2)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
aK=l
aL=l2
b5=b
b6=j
b7=f
b8=n
b9=g
ca=e
goto s
ax:gx= *_i32(a,uint32(l2))
if 0<gx{C=l
D=l2
I=b
Z=j
aa=f
ab=n
K=g
L=e
goto d
}
*_i32(a,uint32(l2))=7
C=l
D=l2
I=b
Z=j
aa=f
ab=n
K=g
L=e
goto d
ay:bn= *_i32(a,uint32(d)+12)
if bn!=0{goto b7
}
b8: *_i32(a,uint32(d)+12)=0
bo= *_i32(a,uint32(d)+8)
if bo!=0{goto b9
}
ca: *_i32(a,uint32(d)+8)=0
bp=Fn34406(m,h)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
*_i32(a,uint32(d)+12)=bp
if bp==0{goto cb
}
gJ=int32(*_u8(a,uint32(h)+4))
if gJ==0{goto y
}
gK=int32(*_u8(a,uint32(bp)+4))
if gK!=0{goto y
}
*_i32(a,uint32(l2))=7
bO=h
bP=l
bQ=l2
bR=b
bS=d
bT=j
bU=f
bV=n
bW=g
bX=e
z:ef=bO
aH=bP
aI=bQ
bY=bR
aJ=bS
bZ=bT
b0=bU
b1=bV
b2=bW
b3=bX
goto az
b7:gC= *_i32(a,uint32(bn))
gD= *_i32(a,uint32(gC)+4)
m.T0[gD].(func(*base.Module,int32))(m,bn)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto b8
b9:gF= *_i32(a,uint32(bo))
gG= *_i32(a,uint32(gF)+4)
m.T0[gG].(func(*base.Module,int32))(m,bo)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto ca
cb: *_i32(a,uint32(l2))=7
bO=h
bP=l
bQ=l2
bR=b
bS=d
bT=j
bU=f
bV=n
bW=g
bX=e
goto z
y:gL=Fn33114(m,h,l2)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(d)+8)=gL
bq=0
gN=m.G0
c=gN-256
m.G0=c
gO= *_i32(a,uint32(l2))
if bq<gO{goto g
}
W= *_i32(a,uint32(d)+4)
if W!=0{goto cc
}
cd:gY=Fn31900(m,l2)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
*_i32(a,uint32(d)+4)=gY
g0= *_i32(a,uint32(l2))
if 0<g0{goto g
}
O=Fn32906(m,h,l2)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
dy= *_i32(a,uint32(l2))
if O!=0{goto A
}
if 0<dy{goto A
}
*_i32(a,uint32(l2))=7
g:m.G0=c+256
bO=h
bP=l
bQ=l2
bR=b
bS=d
bT=j
bU=f
bV=n
bW=g
bX=e
goto z
cc: *_i32(a,uint32(c)+176)= -1
di= *_i32(a,uint32(W))
dj=c+176
dk= *_i32(a,uint32(dj))
dl=dk+1
dm= *_i32(a,uint32(di)+28)
if dm<=dl{goto ce
}
gP= *_i32(a,uint32(di))
dn=12
au=gP+dk*dn+dn
br=dl
cf:gQ= *_i32(a,uint32(au))
if 0<=gQ{goto cg
}
do=br+1
if do<dm{au=au+12
br=do
goto cf
}
av=0
B:if av!=0{goto ch
}
ci:dx= *_i32(a,uint32(W))
if dx!=0{goto cj
}
ck:Fn33742(m,W)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
goto cd
ce:av=0
goto B
cg: *_i32(a,uint32(dj))=br
av=au
goto B
ch:dp=av
cl:bs= *_i32(a,uint32(dp)+4)
if bs!=0{goto cm
}
cn:dq= *_i32(a,uint32(W))
dr=c+176
ds= *_i32(a,uint32(dr))
dt=ds+1
du= *_i32(a,uint32(dq)+28)
if du<=dt{goto co
}
gU= *_i32(a,uint32(dq))
dv=12
aw=gU+ds*dv+dv
bt=dt
cp:gV= *_i32(a,uint32(aw))
if 0<=gV{goto cq
}
dw=bt+1
if dw<du{aw=aw+12
bt=dw
goto cp
}
ax=0
C:if ax!=0{dp=ax
goto cl
}
goto ci
cm:gR= *_i32(a,uint32(bs))
gS= *_i32(a,uint32(gR)+4)
m.T0[gS].(func(*base.Module,int32))(m,bs)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
goto cn
co:ax=0
goto C
cq: *_i32(a,uint32(dr))=bt
ax=aw
goto C
cj:Fn35245(m,dx)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
goto ck
A:if 0<dy{goto l
}
dz=0
*_i32(a,uint32(c)+252)=dz
g2=int32(*_u8(a,uint32(h)+4))
switch g2{case 0:dC=9844351
goto D
case 1:goto cr
case 2:goto cs
default:}
base.Wasm_trap_unreachable()
for{}
l:if O==0{goto g
}
iX= *_i32(a,uint32(O))
iY= *_i32(a,uint32(iX)+4)
m.T0[iY].(func(*base.Module,int32))(m,O)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
goto g
E:o=Fn35658(m,dz,dD,c+252)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
ay=Fn35660(m,o,25838546,0,c+252)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6=Fn35660(m,ay,O+73,o,c+252)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
g8=Fn35660(m,o,25838561,o,c+252)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
dE=Fn35659(m,o,25838570,c+248,c+252)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
dF= *_i32(a,uint32(c)+252)
if dF==2{goto ct
}
bu=dF
az=dE
cu:if bu<=0{goto cv
}
if bu!=7{goto m
}
*_i32(a,uint32(l2))=7
m:if ay!=0{goto cw
}
cx:if o==0{goto l
}
Fn35641(m,o)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
goto l
D:dD=dC
goto E
cr:dC=h+19
goto D
cs:g3= *_i32(a,uint32(h)+28)
dA= *_i32(a,uint32(g3)+4)
if dA!=0{goto cy
}
dB=9844351
cz:dD=dB
goto E
cy:dB=dA
goto cz
ct:hb=Fn37990(m,O+73,25838584)
a=m.M
if hb!=0{goto cA
}
dG=dE
cB:hi= *_i32(a,uint32(c)+252)
bu=hi
az=dG
goto cu
cA: *_i32(a,uint32(c)+252)=0
hc=Fn35660(m,ay,25838584,o,c+252)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he=Fn35660(m,o,25838561,o,c+252)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
hg=Fn35659(m,o,25838570,c+248,c+252)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
dG=hg
goto cB
F:if H!=0{goto cC
}
cD:if bC!=0{goto cE
}
cF:if bB==0{goto m
}
Fn35641(m,bB)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
goto m
G: *_i32(a,uint32(l2))=7
goto F
H:if 0<bD{bN=bD
goto I
}
hs= *_i32(a,uint32(H))
ht= *_i32(a,uint32(hs)+20)
d5=m.T0[ht].(func(*base.Module,int32,int32,int32)int32)(m,H,0,c+252)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
if d5==0{goto J
}
bE=d5
cG:d6= *_i32(a,uint32(c)+252)
if 0<d6{bN=d6
goto I
}
*_i32(a,uint32(c)+240)=0
bF=Fn35659(m,bC,bE,c+244,c+240)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
aF= *_i32(a,uint32(c)+240)
if aF==7{bG=aF
goto K
}
if bF==0{bG=aF
goto K
}
if 0<aF{goto n
}
hw= *_i32(a,uint32(c)+244)
if hw<=0{goto n
}
d7=Fn34278(m,64)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if d7!=0{goto cH
}
bG=7
K: *_i32(a,uint32(c)+252)=bG
J:iP= *_i32(a,uint32(c)+252)
bN=iP
I:if bN!=7{goto F
}
goto G
cv:u= *_i32(a,uint32(c)+248)
if u<=0{goto cI
}
if u==1{goto cJ
}
dH=1
P=az+2
dI=u
X=bq
dJ=i
bv=u-dH
dK=i
dL=i
cK:hj=int32(*_u16(a,uint32(P-2)))
if hj==59{goto cL
}
dM=dI
dN=dJ
dO=dK
dP=dL
cM:hk=int32(*_u16(a,uint32(P)))
if hk==59{goto cN
}
aA=dM
aB=dN
aC=dO
aD=dP
cO:dR=2
bw=X+dR
if u&2147483646!=bw{P=P+4
dI=aA
X=bw
dJ=aB
bv=bv-dR
dK=aC
dL=aD
goto cK
}
if u&dH==0{bx=aA
by=aB
bz=aC
bA=aD
goto L
}
dS=aA
aE=bw
dT=aB
dU=aC
dV=aD
cP:dW=az+aE<<1
hl=int32(*_u16(a,uint32(dW)))
if hl!=59{bx=dS
by=dT
bz=dU
bA=dV
goto L
}
bx=aE
by=1
bz=dW+2
bA=u+(aE^ -1)
L:dX=bx
dY=bz
dZ=bA
d0=base.B2i32(by&255==0)
cQ:hm=int32(*_u8(a,uint32(h)+4))
switch hm{case 0:d3=9844351
goto M
case 1:goto cR
case 2:goto cS
default:}
base.Wasm_trap_unreachable()
for{}
cI:dX=u
dY=i
dZ=i
d0=1
goto cQ
cJ:dS=u
aE=bq
dT=i
dU=i
dV=i
goto cP
cL:dM=X
dN=1
dO=P
dP=bv
goto cM
cN:dQ=1
aA=X+dQ
aB=dQ
aC=P+2
aD=u+(X^ -2)
goto cO
N:bB=Fn35658(m,8636814,d4,c+252)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
bC=Fn35660(m,bB,25838592,0,c+252)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
hq= *_i32(a,uint32(d)+8)
H=Fn33118(m,hq,c+252)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
bD= *_i32(a,uint32(c)+252)
if H!=0{goto H
}
if 0<bD{goto H
}
*_i32(a,uint32(c)+252)=7
goto G
M:d4=d3
goto N
cR:d3=h+19
goto M
cS:hn= *_i32(a,uint32(h)+28)
d1= *_i32(a,uint32(hn)+4)
if d1!=0{goto cT
}
d2=9844351
cU:d4=d2
goto N
cT:d2=d1
goto cU
n:iM= *_i32(a,uint32(H))
iN= *_i32(a,uint32(iM)+20)
ee=m.T0[iN].(func(*base.Module,int32,int32,int32)int32)(m,H,0,c+252)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if ee!=0{bE=ee
goto cG
}
goto J
cH:hy= *_i32(a,uint32(c)+244)
Y=Fn35508(m,d7,bF,hy)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
*_i32(a,uint32(c)+172)=25838614
v=c+176
hA=8
*_u16(a,uint32(v)+4)=uint16(hA)
*_i32(a,uint32(v))=26254004
bH= *_i32(a,uint32(c+172))
if bH==0{goto cV
}
hC=int32(*_u16(a,uint32(bH+6)))
if hC!=0{goto cW
}
hE=104
*_i32(a,uint32(v)+16)=bH
*_u16(a,uint32(v)+4)=uint16(hE)
*_i32(a,uint32(v)+12)=4
O:d8=Fn35508(m,c+108,az,dX)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
Fn31905(m,Y,v,d8)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
hH=Fn35521(m,d8)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
hJ=Fn35521(m,v)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
hL= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+20)=hL
*_i32(a,uint32(c)+104)=25838622
w=c+176
hM=8
*_u16(a,uint32(w)+4)=uint16(hM)
*_i32(a,uint32(w))=26254004
bI= *_i32(a,uint32(c+104))
if bI==0{goto cX
}
hO=int32(*_u16(a,uint32(bI+6)))
if hO!=0{goto cY
}
hQ=104
*_i32(a,uint32(w)+16)=bI
*_u16(a,uint32(w)+4)=uint16(hQ)
*_i32(a,uint32(w)+12)=4
P: *_i32(a,uint32(c)+100)=25838630
x=c+108
hR=8
*_u16(a,uint32(x)+4)=uint16(hR)
*_i32(a,uint32(x))=26254004
bJ= *_i32(a,uint32(c+100))
if bJ==0{goto cZ
}
hT=int32(*_u16(a,uint32(bJ+6)))
if hT!=0{goto c0
}
hV=104
*_i32(a,uint32(x)+16)=bJ
*_u16(a,uint32(x)+4)=uint16(hV)
*_i32(a,uint32(x)+12)=4
Q:Fn31905(m,Y,w,x)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
hX=Fn35521(m,x)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
hZ= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+16)=hZ
h0=Fn35521(m,w)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2= *_i32(a,uint32(c)+104)
*_i32(a,uint32(c)+12)=h2
if d0==0{goto c1
}
c2:iH= *_i32(a,uint32(d)+4)
ed=Fn35512(m,c+176,bE,-1)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
Fn31904(m,iH,ed,Y,l2)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
iK=Fn35521(m,ed)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
goto n
cV:hB=2
*_u16(a,uint32(v)+4)=uint16(hB)
goto O
cW:hD=1
*_u16(a,uint32(v)+4)=uint16(hD)
*_i64(a,uint32(v)+12)=0
goto O
cX:hN=2
*_u16(a,uint32(w)+4)=uint16(hN)
goto P
cY:hP=1
*_u16(a,uint32(w)+4)=uint16(hP)
*_i64(a,uint32(w)+12)=0
goto P
cZ:hS=2
*_u16(a,uint32(x)+4)=uint16(hS)
goto Q
c0:hU=1
*_u16(a,uint32(x)+4)=uint16(hU)
*_i64(a,uint32(x)+12)=0
goto Q
c1:h3= *_i32(a,uint32(c)+244)
aG=Fn35508(m,c+176,bF,h3)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
*_i32(a,uint32(c)+96)=25838614
y=c+108
h5=8
*_u16(a,uint32(y)+4)=uint16(h5)
*_i32(a,uint32(y))=26254004
bK= *_i32(a,uint32(c+96))
if bK==0{goto c3
}
h7=int32(*_u16(a,uint32(bK+6)))
if h7!=0{goto c4
}
h9=104
*_i32(a,uint32(y)+16)=bK
*_u16(a,uint32(y)+4)=uint16(h9)
*_i32(a,uint32(y)+12)=4
R:d9=Fn35508(m,c+32,dY,dZ)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
Fn31905(m,aG,y,d9)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
ic=Fn35521(m,d9)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
ie=Fn35521(m,y)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ih= *_i32(a,uint32(c)+96)
*_i32(a,uint32(c)+8)=ih
*_i32(a,uint32(c)+28)=25838622
z=c+108
ii=8
*_u16(a,uint32(z)+4)=uint16(ii)
*_i32(a,uint32(z))=26254004
bL= *_i32(a,uint32(c+28))
if bL==0{goto c5
}
ik=int32(*_u16(a,uint32(bL+6)))
if ik!=0{goto c6
}
im=104
*_i32(a,uint32(z)+16)=bL
*_u16(a,uint32(z)+4)=uint16(im)
*_i32(a,uint32(z)+12)=4
S: *_i32(a,uint32(c)+24)=25838630
A=c+32
in=8
*_u16(a,uint32(A)+4)=uint16(in)
*_i32(a,uint32(A))=26254004
bM= *_i32(a,uint32(c+24))
if bM==0{goto c7
}
ip=int32(*_u16(a,uint32(bM+6)))
if ip!=0{goto c8
}
ir=104
*_i32(a,uint32(A)+16)=bM
*_u16(a,uint32(A)+4)=uint16(ir)
*_i32(a,uint32(A)+12)=4
T:Fn31905(m,aG,z,A)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
it=Fn35521(m,A)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
iv= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+4)=iv
iw=Fn35521(m,z)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
iy= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c))=iy
iz=59
*_u16(a,uint32(c)+108)=uint16(iz)
iA=Fn35502(m,Y,c+108,0,1)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
ea=0
iC= *_i32(a,uint32(c)+184)
eb=int32(*_i16(a,uint32(c)+180))
if eb<ea{goto c9
}
ec=eb>>5
da:iD=Fn35560(m,Y,aG,ea,ec)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
iF=Fn35521(m,aG)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
goto c2
c3:h6=2
*_u16(a,uint32(y)+4)=uint16(h6)
goto R
c4:h8=1
*_u16(a,uint32(y)+4)=uint16(h8)
*_i64(a,uint32(y)+12)=0
goto R
c5:ij=2
*_u16(a,uint32(z)+4)=uint16(ij)
goto S
c6:il=1
*_u16(a,uint32(z)+4)=uint16(il)
*_i64(a,uint32(z)+12)=0
goto S
c7:io=2
*_u16(a,uint32(A)+4)=uint16(io)
goto T
c8:iq=1
*_u16(a,uint32(A)+4)=uint16(iq)
*_i64(a,uint32(A)+12)=0
goto T
c9:ec=iC
goto da
cC:iQ= *_i32(a,uint32(H))
iR= *_i32(a,uint32(iQ)+4)
m.T0[iR].(func(*base.Module,int32))(m,H)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
goto cD
cE:Fn35641(m,bC)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto cF
cw:Fn35641(m,ay)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
goto cx
aB:i3= *_i32(a,uint32(b4))
i4= *_i32(a,uint32(i3)+4)
m.T0[i4].(func(*base.Module,int32))(m,b4)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
goto aC
aD:if aa!=13{Q=C
p=D
aM=I
B=K
aN=L
goto k
}
Fn31914(m,C,1,D)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
je= *_i32(a,uint32(D))
if je<=0{Q=C
p=D
aM=I
B=K
aN=L
goto k
}
goto aE
aI:ac=0
goto e
aJ:if B==0{goto db
}
switch int32(1){case 0:goto dc
case 1:goto dd
default:}
*_i32(a,uint32(p))=1
goto aK
db: *_i32(a,uint32(p))=1
ac=0
goto e
dd:jx= *_i32(a,uint32(B)+12)
jy= *_i32(a,uint32(jx))
ac=jy
goto e
dc:jv= *_i32(a,uint32(B)+4)
jw= *_i32(a,uint32(jv))
ac=jw
goto e
aL:ad=0
goto f
aM:if B==0{goto de
}
switch ej{case 0:goto df
case 1:goto dg
default:}
*_i32(a,uint32(p))=1
goto aN
de: *_i32(a,uint32(p))=1
ad=0
goto f
dg:jC= *_i32(a,uint32(B)+12)
jD= *_i32(a,uint32(jC))
ad=jD
goto f
df:jA= *_i32(a,uint32(B)+4)
jB= *_i32(a,uint32(jA))
ad=jB
goto f
aO:q=aM
E=Q
F=B
G=aN
goto b
aF:Fn35641(m,F)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
goto t
goto t
}
func Fn32977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,i,P,b,Q,R,j,g,S,k,T,v,w,U,l,V int32
var W,h,X,Y,Z,n,x,aa,y,ab,ac,o,ad,p,z,q int32
var d,A,ae,B,af,C,r,ag,s,D,E,ah,F,ai,aj,G int32
var ak,H,e,al,I,J,am,c,an,ao,f,ap,aq,K,ar,as int32
var L,at,au,av,N,aw,ax,ay,t,u,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL int32
_,_,_=V,X,aK
O=m.G0
i=O+ -64
m.G0=i
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=25867676
P= *_i32(a,uint32(l4))
if P<=0{goto h
}
i:m.G0=i- -64
return l0
h:b=Fn35514(m,i,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l3)+8)
j=int32(*_i16(a,uint32(l3)+4))
if j<0{goto j
}
g=j>>5
k:if 2<=g{goto l
}
if g==0{goto f
}
m: *_i32(a,uint32(l4))=9
b:aK=Fn35521(m,b)
a=m.M
aL=m.ExcPending
if aL==0{goto i
}
a:return 0
f:Z= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<0{goto n
}
x=n>>5
o:if x==0{goto p
}
aa= *_i32(a,uint32(b)+16)
if n&2!=0{goto q
}
y=aa
r:ab=int32(*_u16(a,uint32(y)))
switch ab-35{case 0,13:goto s
default:case 2:goto t
case 27:goto u
}
*_i32(a,uint32(l4))=9
goto b
j:g=R
goto k
l:S= *_i32(a,uint32(l3)+16)
if j&2!=0{goto v
}
k=S
w:T=int32(*_u16(a,uint32(k)))
v=1
w=g-v
U=int32(*_u16(a,uint32(k+w<<(uint(v)%32))))
if T!=U{goto m
}
l=0
V=Fn35518(m,b,w,1,l,l,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=0
X=Fn35518(m,b,h,1,h,h,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto f
v:k=l3+6
goto w
n:x=Z
goto o
p: *_i32(a,uint32(l0)+8)=l2
goto b
u: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l2
goto b
s:al= *_i32(a,uint32(l2)+104)
I= *_i32(a,uint32(al)+168)
if I==0{goto x
}
J=Fn34278(m,116)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if J==0{goto y
}
c=Fn31907(m,J,0,l4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l4))
if 0<ao{goto d
}
f=Fn34278(m,2436)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if f==0{goto z
}
K=Fn31892(m,f,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l4))
if as<=0{goto A
}
g:L= *_i32(a,uint32(c)+112)
if L!=0{goto B
}
C: *_i32(a,uint32(l4))=7
N=0
*_i32(a,uint32(c)+112)=N
if f==N{goto d
}
aw= *_i32(a,uint32(f))
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32))(m,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
D:aG= *_i32(a,uint32(l4))
if 0<aG{goto E
}
*_i32(a,uint32(l0)+12)=c
goto b
t:ac= *_i32(a,uint32(l2)+104)
o=0
ad= *_i32(a,uint32(l4))
if o<ad{e=o
goto c
}
p= *_i32(a,uint32(ac)+112)
if p==0{e=o
goto c
}
z= *_i32(a,uint32(p))
if z!=0{goto F
}
G: *_i32(a,uint32(l4))=1
e=0
c: *_i32(a,uint32(l0)+8)=e
goto b
q:y=b+6
goto r
F:q=p+4
d=z
H:A=int32(*_u16(a,uint32(d)+8))
if A&1!=0{goto I
}
B=int32(*_u16(a,uint32(b)+4))
if B&1!=0{goto e
}
af= *_i32(a,uint32(d)+12)
C=base.I32_extend16_s(A)
if C<0{goto J
}
r=C>>5
K:ag= *_i32(a,uint32(b)+8)
s=base.I32_extend16_s(B)
if s<0{goto L
}
D=s>>5
M:if r!=D{goto e
}
E=d+4
ah= *_i32(a,uint32(b)+16)
if s&2!=0{goto N
}
F=ah
O:ai= *_i32(a,uint32(E)+16)
aj=int32(*_u16(a,uint32(E)+4))
if aj&2!=0{goto P
}
G=ai
Q:ak=Fn37983(m,G,F,r<<1)
a=m.M
if ak==0{e=d
goto c
}
e:H= *_i32(a,uint32(q))
if H!=0{q=q+4
d=H
goto H
}
goto G
I:ae=int32(*_u16(a,uint32(b)+4))
if ae&1==0{goto e
}
e=d
goto c
J:r=af
goto K
L:D=ag
goto M
N:F=b+6
goto O
P:G=d+10
goto Q
x: *_i32(a,uint32(l4))=2
goto b
y: *_i32(a,uint32(l4))=7
goto b
d:goto D
A:t= *_i32(a,uint32(c)+112)
u= *_i32(a,uint32(t)+744)
if u==0{goto R
}
az= *_i32(a,uint32(u))
aA= *_i32(a,uint32(az)+4)
m.T0[aA].(func(*base.Module,int32))(m,u)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(t)+744)=K
aC= *_i32(a,uint32(l4))
if 0<aC{goto S
}
T:aD= *_i32(a,uint32(c)+112)
Fn32666(m,b,aD+8,1,l4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
S:Fn31908(m,c,l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
z:aq= *_i32(a,uint32(l4))
if 0<aq{goto g
}
*_i32(a,uint32(l4))=7
goto g
B:at=Fn31909(m,L)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn33742(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto C
R: *_i32(a,uint32(t)+744)=K
goto T
E:aH= *_i32(a,uint32(c))
aI= *_i32(a,uint32(aH)+4)
m.T0[aI].(func(*base.Module,int32))(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
goto b
}
func Fn33071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var cf,b,cg,c,ch,ci,aM,cj,ck,cl,aN,cm,aO,s,t,N int32
var aP,u,cn,co,O,cp,v,aQ,aR,P,aS,aT,aU,aV,aW,aX int32
var h,cq,aY,w,n,Q,aZ,x,cr,cs,R,ct,y,a0,a1,S int32
var a2,a3,a4,a5,a6,a7,z,a8,cu,a9,A,o,T,cv,ba,U int32
var cw,bb,B,bc,bd,V,be,cx,W,bf,bg,bh,X,bi,C,cy int32
var bj,bk,D,p,bl,Y,Z,cz,k,cA,bm,aa,E,bn,bo,ab int32
var bp,bq,br,ac,bs,ad,ae,cB,cC,e,cD,af,cE,F,bt,bu int32
var cF,bv,bw,bx,ag,ah,cG,ai,i,cH,aj,by,ak,bz,cI,al int32
var G,am,bA,bB,bC,q,cJ,bD,an,cK,bE,bF,bG,bH,cL,ao int32
var H,bI,cM,cN,cO,cP,cQ,cR,f,cS,ap,cT,I,bJ,bK,cU int32
var bL,bM,bN,aq,ar,cV,as,j,cW,at,bO,au,bP,cX,av,J int32
var aw,bQ,bR,bS,r,cY,bT,ax,cZ,bU,bV,bW,bX,c0,ay,K int32
var bY,c1,c2,c3,c4,c5,c6,bZ,c7,az,aA,c8,l,c9,b0,aB int32
var L,b1,b2,aC,b3,b4,b5,aD,b6,aE,aF,da,db,aG,dc,g int32
var dd,b7,de,d,df,aH,dg,dh,di,dj,dk,dl,dm,dn,aI,aJ int32
var do,dp,b8,dq,b9,dr,ds,aK,ca,cb,dt,aL,cc,du,dv,dw int32
var dx,dy,dz,dA int32
var dB,cd,ce float64
_,_,_,_,_,_,_,_,_,_,_=ch,cB,cM,cP,c1,c4,da,dm,do,dx,dz
cf=m.G0
b=cf-160
m.G0=b
cg= *_i32(a,uint32(l4))
if 0<cg{goto b
}
c=l0+16
ch=Fn35527(m,c,l2)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aM=Fn33075(m,l0,l1,l3,l4)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(l0)+80)=aM
if aM!=0{goto m
}
aN=0
n: *_i32(a,uint32(l0)+84)=aN
cm= *_i32(a,uint32(l0)+24)
aO=int32(*_i16(a,uint32(l0)+20))
if aO<0{goto o
}
s=aO>>5
p:t=s&(s>>31)
N=s-t
aP= -1
u=int32(*_i16(a,uint32(c)+4))
if u&1!=0{h=aP
goto e
}
cn=int32(*(*uint16)(unsafe.Add(a,_consts[393])))
if cn==0{h=aP
goto e
}
co= *_i32(a,uint32(c)+16)
if u&2!=0{goto q
}
O=co
r:cp= *_i32(a,uint32(c)+8)
if u<0{goto s
}
v=u>>5
t:if t<v{goto u
}
aQ=v
v:aR=0
if aR<=t{goto w
}
P=aR
x:aS=v-P
if N<aS{goto y
}
aT=aS
z:aU=0
if aU<=N{goto A
}
aV=aU
B:aW=Fn35764(m,O+P<<1,aV,25873850,-1)
a=m.M
if aW!=0{goto C
}
aX= -1
D:h=aX
e:if h<0{goto b
}
cq= *_i32(a,uint32(l0)+24)
aY=int32(*_i16(a,uint32(l0)+20))
if aY<0{goto E
}
w=aY>>5
F:if h<w{goto G
}
n=w
H:Q=w-n
aZ= -1
x=int32(*_i16(a,uint32(c)+4))
if x&1!=0{z=aZ
goto f
}
cr=int32(*(*uint16)(unsafe.Add(a,_consts[394])))
if cr==0{z=aZ
goto f
}
cs= *_i32(a,uint32(c)+16)
if x&2!=0{goto I
}
R=cs
J:ct= *_i32(a,uint32(c)+8)
if x<0{goto K
}
y=x>>5
L:if n<y{goto M
}
a0=y
N:a1=0
if a1<=n{goto O
}
S=a1
P:a2=y-S
if Q<a2{goto Q
}
a3=a2
R:a4=0
if a4<=Q{goto S
}
a5=a4
T:a6=Fn35764(m,R+S<<1,a5,25873856,-1)
a=m.M
if a6!=0{goto U
}
a7= -1
V:z=a7
f:if z<0{goto b
}
a8=44
cu= *_i32(a,uint32(l0)+24)
a9=int32(*_i16(a,uint32(l0)+20))
if a9<0{goto W
}
A=a9>>5
X:if h<A{goto Y
}
o=A
Z:T=A-o
cv= *_i32(a,uint32(c)+16)
ba=int32(*_u16(a,uint32(c)+4))
if ba&2!=0{goto aa
}
U=cv
ab:cw= *_i32(a,uint32(c)+8)
bb=base.I32_extend16_s(ba)
if bb<0{goto ac
}
B=bb>>5
ad:if o<B{goto ae
}
bc=B
af:bd=0
if bd<=o{goto ag
}
V=bd
ah:be=0
cx=m.G0
W=cx-16
m.G0=W
*_u16(a,uint32(W)+14)=uint16(a8)
bf=B-V
if T<bf{goto ai
}
bg=bf
aj:bh=0
if bh<=T{goto ak
}
X=bh
al:if X<=0{D=be
goto g
}
bi=X<<1
C=U+V<<1
am:cy=int32(*_u16(a,uint32(C)))
if a8==cy{goto an
}
bj=2
bk=bi-bj
if bk!=0{bi=bk
C=C+bj
goto am
}
D=be
g:m.G0=W+16
if D!=0{goto ao
}
p= -1
ap:if p<0{goto aq
}
bl=2
Y=h+bl
Z=p-h-bl
cz=m.G0
k=cz-16
m.G0=k
cA= *_i32(a,uint32(c)+8)
bm=int32(*_u16(a,uint32(c)+4))
aa=base.I32_extend16_s(bm)
if aa<0{goto ar
}
E=aa>>5
as:if Y<E{goto at
}
bn=E
au:bo=0
if bo<=Y{goto av
}
ab=bo
aw:if bm&17==0{goto ax
}
ay:ad= -2
ae=l0+22
h: *_i32(a,uint32(k)+12)=ae+ab<<1
cB=Fn35510(m,b+96,0,k+12,ad)
a=m.M
cC= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+8)=cC
m.G0=k+16
*_i32(a,uint32(b)+28)=25873862
e=b+32
cD=8
*_u16(a,uint32(e)+4)=uint16(cD)
*_i32(a,uint32(e))=26254004
af= *_i32(a,uint32(b+28))
if af==0{goto az
}
F=Fn35766(m,af)
a=m.M
bt=int32(*_u16(a,uint32(e)+4))
if F<=1023{goto aA
}
*_i32(a,uint32(e)+8)=F
bu=bt| -32
aB: *_i32(a,uint32(e)+16)=af
*_u16(a,uint32(e)+4)=uint16(bu)
*_i32(a,uint32(e)+12)=F+1
aC:cF=int32(*_u16(a,uint32(b)+100))
bv=1
bw=cF&bv
bx=int32(*_u16(a,uint32(e)+4))
if bx&bv!=0{goto aD
}
if bw!=0{goto aE
}
ag=b+96
ah=0
cG= *_i32(a,uint32(e)+8)
ai=base.I32_extend16_s(bx)
if ai<ah{goto aF
}
i=ai>>5
aG:cH= *_i32(a,uint32(e)+16)
if ai&2!=0{goto aH
}
aj=cH
aI:by=0
if by<i{goto aJ
}
ak=by
aK:bz=int32(*_u16(a,uint32(ag)+4))
if bz&1!=0{goto aL
}
cI= *_i32(a,uint32(ag)+8)
al=base.I32_extend16_s(bz)
if al<0{goto aM
}
G=al>>5
aN:if ah<G{goto aO
}
am=G
aP:bA=G-am
if i<bA{goto aQ
}
bB=bA
aR:bC=0
if bC<=i{goto aS
}
q=bC
aT:if aj==0{goto aU
}
cJ= *_i32(a,uint32(ag)+16)
bD=i&(i>>31)<<1
an=aj+bD
if ak<0{goto aV
}
bE=ak
aW:if bE!=q{goto aX
}
bF=1
if q==0{ao=bF
goto i
}
if al&2!=0{goto aY
}
bG=cJ
aZ:bH=am<<1+bG
if bH==an{ao=bF
goto i
}
cL=Fn35777(m,bH,an,q)
a=m.M
ao=base.B2i32(cL==0)
i:H=ao
c:bI=base.B2i32(H==0)
a0:cM=Fn35521(m,e)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+16)=cO
if bI!=0{goto j
}
bZ=0
a1:c7= *_i32(a,uint32(l0)+88)
az=p+1
aA=z+(p^ -1)
c8=m.G0
l=c8-16
m.G0=l
c9= *_i32(a,uint32(c)+8)
b0=int32(*_u16(a,uint32(c)+4))
aB=base.I32_extend16_s(b0)
if aB<0{goto a2
}
L=aB>>5
a3:if az<L{goto a4
}
b1=L
a5:b2=0
if b2<=az{goto a6
}
aC=b2
a7:if b0&17==0{goto a8
}
a9:aE= -2
aF=l0+22
k: *_i32(a,uint32(l)+12)=aF+aC<<1
da=Fn35510(m,b+32,0,l+12,aE)
a=m.M
db= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+8)=db
m.G0=l+16
aG=Fn34278(m,232)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if aG!=0{goto ba
}
*_i32(a,uint32(l4))=7
bb: *_i32(a,uint32(l0)+92)=aG
dx=Fn35521(m,b+32)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
bc:dz=Fn35521(m,b+96)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
b:m.G0=b+160
return
a:return
m:ck=Fn33075(m,l0,l1,l3,l4)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aN=ck
goto n
o:s=cm
goto p
q:O=l0+22
goto r
s:v=cp
goto t
u:aQ=t
goto v
w:P=aQ
goto x
y:aT=N
goto z
A:aV=aT
goto B
C:aX=(aW-O)>>1
goto D
E:w=cq
goto F
G:n=h
goto H
I:R=l0+22
goto J
K:y=ct
goto L
M:a0=n
goto N
O:S=a0
goto P
Q:a3=Q
goto R
S:a5=a3
goto T
U:a7=(a6-R)>>1
goto V
W:A=cu
goto X
Y:o=h
goto Z
aa:U=l0+22
goto ab
ac:B=cw
goto ad
ae:bc=o
goto af
ag:V=bc
goto ah
ai:bg=T
goto aj
ak:X=bg
goto al
an:D=C
goto g
ao:p=(D-U)>>1
goto ap
aq: *_i32(a,uint32(l4))=9
goto b
ar:E=cA
goto as
at:bn=Y
goto au
av:ab=bn
goto aw
ax:bp=E-ab
if Z<bp{goto bd
}
bq=bp
be:br=0
if br<=Z{goto bf
}
ac=br
bg:if aa&2!=0{goto bh
}
bs= *_i32(a,uint32(c)+16)
if bs!=0{ad=ac
ae=bs
goto h
}
goto ay
bd:bq=Z
goto be
bf:ac=bq
goto bg
bh:ad=ac
ae=l0+22
goto h
az:cE=2
*_u16(a,uint32(e)+4)=uint16(cE)
goto aC
aA:bu=bt&31|F<<5
goto aB
j: *_i32(a,uint32(b)+24)=25873880
f=b+32
cS=8
*_u16(a,uint32(f)+4)=uint16(cS)
*_i32(a,uint32(f))=26254004
ap= *_i32(a,uint32(b+24))
if ap==0{goto bi
}
I=Fn35766(m,ap)
a=m.M
bJ=int32(*_u16(a,uint32(f)+4))
if I<=1023{goto bj
}
*_i32(a,uint32(f)+8)=I
bK=bJ| -32
bk: *_i32(a,uint32(f)+16)=ap
*_u16(a,uint32(f)+4)=uint16(bK)
*_i32(a,uint32(f)+12)=I+1
bl:cU=int32(*_u16(a,uint32(b)+100))
bL=1
bM=cU&bL
bN=int32(*_u16(a,uint32(f)+4))
if bN&bL!=0{goto bm
}
if bM!=0{goto bn
}
aq=b+96
ar=0
cV= *_i32(a,uint32(f)+8)
as=base.I32_extend16_s(bN)
if as<ar{goto bo
}
j=as>>5
bp:cW= *_i32(a,uint32(f)+16)
if as&2!=0{goto bq
}
at=cW
br:bO=0
if bO<j{goto bs
}
au=bO
bt:bP=int32(*_u16(a,uint32(aq)+4))
if bP&1!=0{goto bu
}
cX= *_i32(a,uint32(aq)+8)
av=base.I32_extend16_s(bP)
if av<0{goto bv
}
J=av>>5
bw:if ar<J{goto bx
}
aw=J
by:bQ=J-aw
if j<bQ{goto bz
}
bR=bQ
bA:bS=0
if bS<=j{goto bB
}
r=bS
bC:if at==0{goto bD
}
cY= *_i32(a,uint32(aq)+16)
bT=j&(j>>31)<<1
ax=at+bT
if au<0{goto bE
}
bU=au
bF:if bU!=r{goto bG
}
bV=1
if r==0{ay=bV
goto l
}
if av&2!=0{goto bH
}
bW=cY
bI:bX=aw<<1+bW
if bX==ax{ay=bV
goto l
}
c0=Fn35777(m,bX,ax,r)
a=m.M
ay=base.B2i32(c0==0)
l:K=ay
d:bY=base.B2i32(K==0)
bJ:c1=Fn35521(m,f)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+8)=c3
if bY==0{bZ=1
goto a1
}
bK: *_i32(a,uint32(l4))=1
goto bc
aE:cP=Fn35521(m,e)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=cR
goto j
aD:bI=base.B2i32(bw==0)
goto a0
aF:i=cG
goto aG
aH:aj=b+38
goto aI
aJ:ak=i
goto aK
aL:H=0
goto c
aM:G=cI
goto aN
aO:am=ah
goto aP
aQ:bB=i
goto aR
aS:q=bB
goto aT
aU:H=base.B2i32(q==0)
goto c
aV:cK=Fn35766(m,an+bD)
a=m.M
bE=cK
goto aW
aX:H=0
goto c
aY:bG=b+102
goto aZ
bi:cT=2
*_u16(a,uint32(f)+4)=uint16(cT)
goto bl
bj:bK=bJ&31|I<<5
goto bk
bn:c4=Fn35521(m,f)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=c6
goto bK
bm:bY=base.B2i32(bM==0)
goto bJ
bo:j=cV
goto bp
bq:at=b+38
goto br
bs:au=j
goto bt
bu:K=0
goto d
bv:J=cX
goto bw
bx:aw=ar
goto by
bz:bR=j
goto bA
bB:r=bR
goto bC
bD:K=base.B2i32(r==0)
goto d
bE:cZ=Fn35766(m,ax+bT)
a=m.M
bU=cZ
goto bF
bG:K=0
goto d
bH:bW=b+102
goto bI
a2:L=c9
goto a3
a4:b1=az
goto a5
a6:aC=b1
goto a7
a8:b3=L-aC
if aA<b3{goto bL
}
b4=b3
bM:b5=0
if b5<=aA{goto bN
}
aD=b5
bO:if aB&2!=0{goto bP
}
b6= *_i32(a,uint32(c)+16)
if b6!=0{aE=aD
aF=b6
goto k
}
goto a9
bL:b4=aA
goto bM
bN:aD=b4
goto bO
bP:aE=aD
aF=l0+22
goto k
ba:g=Fn32060(m,aG)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(g))=25874028
b7=Fn34402(m,g+76,c7+128)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
d=Fn34472(m,g+112,l4)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
aH=0
*_i32(a,uint32(g)+228)=aH
*_i32(a,uint32(g)+224)=25874084
*_i64(a,uint32(g)+216)=0
*_i32(a,uint32(g)+212)=aH
dg= *_i32(a,uint32(l4))
if dg<=aH{goto bQ
}
bR:dl= *_i32(a,uint32(l4))
if dl<=0{goto bS
}
bT:aJ=0
do=Fn34482(m,d,3,aJ,aJ,aJ,l4)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
b8= *_i32(a,uint32(d)+72)
if b8!=0{goto bU
}
bV:b9= *_i32(a,uint32(d)+84)
if b9!=0{goto bW
}
bX:ds= *_i32(a,uint32(l4))
if 0<ds{goto bY
}
dt= *_i32(a,uint32(d)+76)
aL=dt+0
cc= *_i32(a,uint32(aL))
if cc&-2==12{goto bZ
}
cd=float64(0)
b0:ce=cd
b1: *_f64(a,uint32(g)+216)=ce
b2:goto bb
bQ:dh=Fn33115(m,b7,bZ,l4)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(g)+228)=dh
dj=Fn32781(m,b7,l4)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
*_i32(a,uint32(g)+212)=dj
goto bR
bS:dm=Fn35527(m,d+8,b+32)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
aI=0
*_i32(a,uint32(d)+92)=aI
*_i32(a,uint32(d)+80)=aI
*_i32(a,uint32(d)+95)=aI
goto bT
bU:dq= *_i32(a,uint32(b8))
*_i32(a,uint32(d)+76)=dq
goto bV
bW:dr= *_i32(a,uint32(b9))
*_i32(a,uint32(d)+88)=dr
goto bX
bY:aK=0
*_i32(a,uint32(d)+92)=aK
*_i32(a,uint32(d)+80)=aK
*_i32(a,uint32(d)+95)=aK
ca=int32(*_u16(a,uint32(d)+12))
if ca&1!=0{goto b3
}
cb=ca&30
b4: *_u16(a,uint32(d)+12)=uint16(cb)
*_f64(a,uint32(g)+216)=float64(0)
goto b2
b3:cb=2
goto b4
bZ:if cc!=12{dv= *_i32(a,uint32(d)+88)
dw=int32(*_i16(a,uint32(aL)+10))
dB= *_f64(a,uint32(dv+dw<<3))
cd=dB
goto b0
}
du=int32(*_i16(a,uint32(aL)+10))
ce=base.F64_convert_i32_s(du)
goto b1
}
func Fn33075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,f,n,as,d9,at,au,ea,bw,H,eb,bx,av,ec,by int32
var I,aw,bz,bA,ed,J,bB,bC,bD,K,ee,bE,L,ef,bF,bG int32
var o,p,bH,bI,d,bJ,eg,bK,N,O,ax,P,eh,ay,ei,Q int32
var bL,bM,az,bN,bO,bP,bQ,bR,bS,bT,ej,aA,q,ek,bU,el int32
var bV,R,bW,bX,r,aB,em,bY,aC,en,bZ,S,b0,b1,aD,b2 int32
var b3,eo,T,b4,b5,b6,U,ep,b7,V,eq,b8,b9,s,h,er int32
var aE,aF,aG,es,ca,et,cb,l,cc,eu,ev,ew,cd,ex,ce,cf int32
var cg,ey,ez,eA,e,eB,aH,eC,eD,aI,ch,eE,ci,eF,cj,eG int32
var ck,eH,eI,cl,eJ,eK,eL,i,eM,cm,cn,W,aJ,co,eN,aK int32
var X,cp,cq,aL,cr,Y,eO,cs,ct,cu,cv,eP,aM,aN,cw,eQ int32
var cx,cy,eR,eS,eT,eU,t,eV,eW,eX,eY,cz,eZ,cA,cB,Z int32
var aO,cC,e0,aP,aa,cD,cE,aQ,cF,ab,e1,cG,cH,cI,cJ,e2 int32
var aR,aS,cK,e3,ac,e4,e5,e6,cL,e7,cM,e8,cN,e9,fa,j int32
var k,fb,fc,fd,aT,fe,cO,ad,ae,cP,ff,aU,af,aV,cQ,cR int32
var cS,u,fg,cT,fh,aW,aX,cU,cV,aY,cW,aZ,cX,cY,cZ,c0 int32
var c1,v,a0,fi,c2,ag,ah,c3,fj,a1,ai,a2,c4,c5,c6,w int32
var fk,c7,fl,a3,a4,c8,c9,a5,da,a6,db,dc,dd,de,df,x int32
var fm,dg,fn,fo,a7,fp,dh,aj,ak,di,fq,a8,al,a9,dj,dk int32
var dl,y,fr,dm,fs,ba,bb,dn,do,bc,dp,bd,dq,dr,ds,dt int32
var du,z,ft,fu,dv,fv,fw,be,A,fx,fy,fz,dw,fA,bf,fB int32
var dx,am,an,dy,fC,bg,ao,bh,dz,dA,dB,B,fD,dC,fE,bi int32
var bj,dD,dE,bk,dF,bl,dG,dH,dI,dJ,dK,C,dL,fF,bm,fG int32
var bn,fH,dM,ap,aq,dN,fI,bo,ar,bp,dO,dP,dQ,D,fJ,dR int32
var fK,bq,br,dS,dT,bs,dU,bt,dV,dW,dX,dY,dZ,E,c,bu int32
var fL,fM,fN,fO,bv int32
var fP,d0,fQ,d1,d2,d3,d4,fR,d5,d6 int64
var F,d7,G,d8 float64
_,_,_,_,_,_=ey,eR,eT,eW,fL,fN
g=m.G0
b=g+ -64
m.G0=b
f=l0+16
n= -1
as= -44
u:d9= *_i32(a,uint32(as)+uint32(_consts[395]))
at=int32(*_u16(a,uint32(d9)))
au=0
ea= *_i32(a,uint32(l0)+24)
bw=int32(*_i16(a,uint32(l0)+20))
if bw<au{goto v
}
H=bw>>5
w:eb= *_i32(a,uint32(f)+16)
bx=int32(*_u16(a,uint32(f)+4))
if bx&2!=0{goto x
}
av=eb
y:ec= *_i32(a,uint32(f)+8)
by=base.I32_extend16_s(bx)
if by<0{goto z
}
I=by>>5
A:if au<I{goto B
}
aw=I
C:bz=av+aw<<1
bA=0
ed=m.G0
J=ed-16
m.G0=J
*_u16(a,uint32(J)+14)=uint16(at)
bB=I-aw
if H<bB{goto D
}
bC=bB
E:bD=0
if bD<=H{goto F
}
K=bD
G:if K<=0{o=bA
goto j
}
if at&63488==55296{goto H
}
bE=K<<1
L=bz
I:ef=int32(*_u16(a,uint32(L)))
if at==ef{goto J
}
bF=2
bG=bE-bF
if bG!=0{bE=bG
L=L+bF
goto I
}
o=bA
j:m.G0=J+16
if o!=0{goto K
}
p= -1
L:if p<n{goto M
}
bH=n
N:if n== -1{goto O
}
bI=bH
P:if p== -1{goto Q
}
d=bI
R:bJ=as+4
if bJ!=0{n=d
as=bJ
goto u
}
if d== -1{goto S
}
eg= *_i32(a,uint32(l0)+24)
bK=int32(*_i16(a,uint32(l0)+20))
if bK<0{goto T
}
N=bK>>5
U:O=N&(N>>31)
ax=N-O
P=int32(*_i16(a,uint32(f)+4))
if P&1!=0{bT= -1
goto V
}
eh= *_i32(a,uint32(f)+16)
if P&2!=0{goto W
}
ay=eh
X:ei= *_i32(a,uint32(f)+8)
if P<0{goto Y
}
Q=P>>5
Z:if O<Q{goto aa
}
bL=Q
ab:bM=0
if bM<=O{goto ac
}
az=bM
ad:bN=Q-az
if ax<bN{goto ae
}
bO=bN
af:bP=0
if bP<=ax{goto ag
}
bQ=bP
ah:bR=Fn35764(m,ay+az<<1,bQ,25873896,3)
a=m.M
if bR!=0{goto ai
}
bS= -1
aj:bT=bS
V:if bT==d{goto ak
}
ej= *_i32(a,uint32(l0)+24)
aA=int32(*_i16(a,uint32(l0)+20))
if aA<0{goto al
}
q=aA>>5
am:if uint32(d)<uint32(q){goto an
}
bV=65535
ao:R=bV&65535
bW=d+1
if bW<q{goto ap
}
bX=q
aq:if-1<=d{goto ar
}
r=0
as:aB=q-r
em= *_i32(a,uint32(f)+16)
bY=int32(*_u16(a,uint32(f)+4))
if bY&2!=0{goto at
}
aC=em
au:en= *_i32(a,uint32(f)+8)
bZ=base.I32_extend16_s(bY)
if bZ<0{goto av
}
S=bZ>>5
aw:if r<S{goto ax
}
b0=S
ay:b1=0
if b1<=r{goto az
}
aD=b1
aA:b2=aC+aD<<1
b3=0
eo=m.G0
T=eo-16
m.G0=T
*_u16(a,uint32(T)+14)=uint16(R)
b4=S-aD
if aB<b4{goto aB
}
b5=b4
aC:b6=0
if b6<=aB{goto aD
}
U=b6
aE:if U<=0{s=b3
goto k
}
if R&63488==55296{goto aF
}
b7=U<<1
V=b2
aG:eq=int32(*_u16(a,uint32(V)))
if R==eq{goto aH
}
b8=2
b9=b7-b8
if b9!=0{b7=b9
V=V+b8
goto aG
}
s=b3
k:m.G0=T+16
if s!=0{goto aI
}
h= -1
aJ:if R!=60{l=h
goto c
}
if h== -1{l=h
goto c
}
er= *_i32(a,uint32(l0)+24)
aE=int32(*_i16(a,uint32(l0)+20))
if aE<0{goto aK
}
aF=aE>>5
aL:if aF-1<=h{cc=h
goto l
}
aG=h+1
if uint32(aF)<=uint32(aG){l=h
goto c
}
es= *_i32(a,uint32(l0)+32)
if aE&2!=0{goto aM
}
ca=es
aN:et=int32(*_u16(a,uint32(aG<<1+ca)))
if et==60{goto aO
}
cb=h
aP:l=cb
c:if l!= -1{cc=l
goto l
}
bv=0
m:m.G0=b- -64
return bv
v:H=ea
goto w
x:av=l0+22
goto y
z:I=ec
goto A
B:aw=au
goto C
D:bC=H
goto E
F:K=bC
goto G
H:ee=Fn35764(m,bz,K,J+14,1)
a=m.M
o=ee
goto j
J:o=L
goto j
K:p=(o-av)>>1
goto L
M:bH=p
goto N
O:bI=p
goto P
Q:d=n
goto R
S:bv=0
goto m
l:eu=2
*_u16(a,uint32(b)+4)=uint16(eu)
*_i32(a,uint32(b))=26254004
ev=int32(*_u8(a,uint32(b)+4))
if ev&1!=0{goto aQ
}
aR:cd=0
ex= *_i32(a,uint32(b)+8)
ce=int32(*_i16(a,uint32(b)+4))
if ce<cd{goto aS
}
cf=ce>>5
aT:cg=cc-d+1
ey=Fn35558(m,b,cd,cf,f,d,cg)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(l0)+88)
e=0
eB=m.G0
aH=eB-16
m.G0=aH
eC= *_i32(a,uint32(l3))
if e<eC{c=e
goto b
}
eD= *_i32(a,uint32(b)+8)
aI=int32(*_i16(a,uint32(b)+4))
if aI<0{goto aU
}
ch=aI>>5
aV:if ch==0{c=e
goto b
}
eE= *_i32(a,uint32(b)+16)
if aI&2!=0{goto aW
}
ci=eE
aX:eF=int32(*_u16(a,uint32(ci)))
switch eF-60{case 0:goto aY
case 1:goto aZ
case 2:goto a0
default:}
*_i32(a,uint32(l3))=9
c=e
b:m.G0=aH+16
bu=0
fL=Fn35518(m,f,d,cg,bu,bu,bu)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN=Fn35521(m,b)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
bv=c
goto m
T:N=eg
goto U
W:ay=l0+22
goto X
Y:Q=ei
goto Z
aa:bL=O
goto ab
ac:az=bL
goto ad
ae:bO=ax
goto af
ag:bQ=bO
goto ah
ai:bS=(bR-ay)>>1
goto aj
ak:l=d+2
goto c
al:q=ej
goto am
an:ek= *_i32(a,uint32(l0)+32)
if aA&2!=0{goto a1
}
bU=ek
a2:el=int32(*_u16(a,uint32(d<<1+bU)))
bV=el
goto ao
a1:bU=l0+22
goto a2
ap:bX=bW
goto aq
ar:r=bX
goto as
at:aC=l0+22
goto au
av:S=en
goto aw
ax:b0=r
goto ay
az:aD=b0
goto aA
aB:b5=aB
goto aC
aD:U=b5
goto aE
aF:ep=Fn35764(m,b2,U,T+14,1)
a=m.M
s=ep
goto k
aH:s=V
goto k
aI:h=(s-aC)>>1
goto aJ
aK:aF=er
goto aL
aM:ca=l0+22
goto aN
aO:cb=aG
goto aP
aQ:ew=2
*_u16(a,uint32(b)+4)=uint16(ew)
goto aR
aS:cf=ex
goto aT
a:return 0
aU:ch=eD
goto aV
aZ:dL=Fn34278(m,16)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if dL==0{c=e
goto b
}
bm=Fn32977(m,dL,d,l1,b,l3)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(bm))=25867744
bn=0
fH= *_i32(a,uint32(b)+8)
dM=int32(*_i16(a,uint32(b)+4))
if dM<bn{goto a3
}
ap=dM>>5
a4:aq=2
dN=int32(*_u16(a,uint32(b)+4))
if dN&1!=0{E=255
goto d
}
fI= *_i32(a,uint32(b)+8)
bo=base.I32_extend16_s(dN)
if bo<0{goto a5
}
ar=bo>>5
a6:if bn<ar{goto a7
}
bp=ar
a8:dO=ar-bp
if ap<dO{goto a9
}
dP=dO
ba:dQ=0
if dQ<=ap{goto bb
}
D=dQ
bc:fJ= *_i32(a,uint32(b)+16)
dR=25867804
fK=base.B2i32(D<aq)
bq=base.B2i32(aq<D)-fK
if D<aq{goto bd
}
br=aq
be:if br<=0{E=bq
goto d
}
if bo&2!=0{goto bf
}
dS=fJ
bg:dT=bp<<1+dS
if dT==dR{E=bq
goto d
}
bs=dT
dU=br+1
bt=dR
bh:dV=int32(*_u16(a,uint32(bs)))
dW=int32(*_u16(a,uint32(bt)))
if dV==dW{goto bi
}
E=int32(uint32(dV-dW)>>15)|1
d: *_i32(a,uint32(aH)+12)=25867804
if base.I32_extend8_s(E)!=0{c=bm
goto b
}
*_i32(a,uint32(l3))=9
c=bm
goto b
a0:fR= *_i64(a,uint32(l0))
d5=fR+4
if uint64(d5)<=3{goto bj
}
fu=int32(*_u8(a,uint32(l1)+120))
if fu!=0{goto bk
}
dv=Fn34278(m,32)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
if dv==0{c=e
goto b
}
fw=m.G0
be=fw-16
m.G0=be
A=Fn32977(m,dv,d,l1,b,l3)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
*_i32(a,uint32(A))=25867820
fy= *_i32(a,uint32(l0)+8)
fz=int32(*_u16(a,uint32(l0)+12))
d6=Fn32973(m,fy,fz)
a=m.M
dw=0
*_i32(a,uint32(A)+24)=dw
*_i64(a,uint32(A)+16)=d6
fA= *_i32(a,uint32(l3))
if dw<fA{goto n
}
if d6==0{goto bl
}
bm:bf=0
fB= *_i32(a,uint32(b)+8)
dx=int32(*_i16(a,uint32(b)+4))
if dx<bf{goto bn
}
am=dx>>5
bo:an=3
dy=int32(*_u16(a,uint32(b)+4))
if dy&1!=0{C=255
goto e
}
fC= *_i32(a,uint32(b)+8)
bg=base.I32_extend16_s(dy)
if bg<0{goto bp
}
ao=bg>>5
bq:if bf<ao{goto br
}
bh=ao
bs:dz=ao-bh
if am<dz{goto bt
}
dA=dz
bu:dB=0
if dB<=am{goto bv
}
B=dB
bw:fD= *_i32(a,uint32(b)+16)
dC=25867880
fE=base.B2i32(B<an)
bi=base.B2i32(an<B)-fE
if B<an{goto bx
}
bj=an
by:if bj<=0{C=bi
goto e
}
if bg&2!=0{goto bz
}
dD=fD
bA:dE=bh<<1+dD
if dE==dC{C=bi
goto e
}
bk=dE
dF=bj+1
bl=dC
bB:dG=int32(*_u16(a,uint32(bk)))
dH=int32(*_u16(a,uint32(bl)))
if dG==dH{goto bC
}
C=int32(uint32(dG-dH)>>15)|1
e: *_i32(a,uint32(be)+12)=25867880
if base.I32_extend8_s(C)!=0{goto n
}
*_i32(a,uint32(A)+24)=l2
n:m.G0=be+16
c=A
goto b
aY:fP= *_i64(a,uint32(l0))
d0=fP+4
if uint64(d0)<=3{goto bD
}
eI=int32(*_u8(a,uint32(l1)+120))
if eI!=0{goto bE
}
cK=Fn34278(m,32)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if cK==0{c=e
goto b
}
ac=Fn32977(m,cK,d,l1,b,l3)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(ac))=25868064
e5= *_i32(a,uint32(l0)+8)
e6=int32(*_u16(a,uint32(l0)+12))
d4=Fn32973(m,e5,e6)
a=m.M
*_i32(a,uint32(ac)+24)=l0
*_i64(a,uint32(ac)+16)=d4
if d4==0{goto bF
}
bG:c=ac
goto b
aW:ci=g+ -58
goto aX
bD:if base.I32_wrap_i64(d0)==3{goto bH
}
cj=Fn34278(m,16)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if cj==0{c=e
goto b
}
ck=Fn32977(m,cj,d,l1,b,l3)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
*_i32(a,uint32(ck))=25868224
c=ck
goto b
bH: *_i32(a,uint32(l3))=9
c=e
goto b
bE:cl=Fn34278(m,40)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if cl==0{c=e
goto b
}
fQ= *_i64(a,uint32(l0))
F=base.F64_convert_i64_s(fQ)
eK= *_i32(a,uint32(eA)+124)
eL=m.G0
i=eL-80
m.G0=i
eM= *_i32(a,uint32(b)+8)
cm=int32(*_i16(a,uint32(b)+4))
if cm<0{goto bI
}
cn=cm>>5
bJ:W=2
aJ=cn-W
co=int32(*_u16(a,uint32(b)+4))
if co&1!=0{goto bK
}
eN= *_i32(a,uint32(b)+8)
aK=base.I32_extend16_s(co)
if aK<0{goto bL
}
X=aK>>5
bM:if aJ<X{goto bN
}
cp=X
bO:cq=0
if cq<=aJ{goto bP
}
aL=cq
bQ:cr=X-aL
if W<cr{goto bR
}
Y=cr
bS:eO= *_i32(a,uint32(b)+16)
cs=25867962
if W!=Y{goto bT
}
ct=1
if Y==0{aM=ct
goto o
}
if aK&2!=0{goto bU
}
cu=eO
bV:cv=aL<<1+cu
if cv==cs{aM=ct
goto o
}
eP=Fn35777(m,cv,cs,Y)
a=m.M
aM=base.B2i32(eP==0)
o:aN=aM
p: *_i32(a,uint32(i)+12)=25867962
if aN!=0{goto bW
}
eT=Fn35514(m,i+16,b)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
bX:t=Fn32977(m,cl,d,eK,i+16,l3)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn35521(m,i+16)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
*_f64(a,uint32(t)+16)=F
*_i32(a,uint32(t))=25868512
eY=Fn34592(m,F)
a=m.M
if eY!=0{goto bY
}
d7=float64(-1.8014398509481984e+16)
if base.F64_lt(F,d7)!=0{G=d7
goto q
}
if base.F64_gt(F,float64(1.8014398509481984e+16))==0{G=F
goto q
}
G=float64(1.8014398509481984e+16)
q:cz=base.F64_lt(G,float64(0))
if cz!=0{goto bZ
}
d8=G
b0:d1=base.I64_trunc_sat_f64_s(base.F64_floor(d8))
if cz!=0{goto b1
}
d2=d1
b2:d3=d2
b3: *_i64(a,uint32(t)+24)=d3
eZ= *_i32(a,uint32(b)+8)
cA=int32(*_i16(a,uint32(b)+4))
if cA<0{goto b4
}
cB=cA>>5
b5:Z=2
aO=cB-Z
cC=int32(*_u16(a,uint32(b)+4))
if cC&1!=0{goto b6
}
e0= *_i32(a,uint32(b)+8)
aP=base.I32_extend16_s(cC)
if aP<0{goto b7
}
aa=aP>>5
b8:if aO<aa{goto b9
}
cD=aa
ca:cE=0
if cE<=aO{goto cb
}
aQ=cE
cc:cF=aa-aQ
if Z<cF{goto cd
}
ab=cF
ce:e1= *_i32(a,uint32(b)+16)
cG=25867962
if Z!=ab{goto cf
}
cH=1
if ab==0{aR=cH
goto r
}
if aP&2!=0{goto cg
}
cI=e1
ch:cJ=aQ<<1+cI
if cJ==cG{aR=cH
goto r
}
e2=Fn35777(m,cJ,cG,ab)
a=m.M
aR=base.B2i32(e2==0)
r:aS=aR
s: *_u8(a,uint32(t)+32)=uint8(aS)
*_i32(a,uint32(i)+8)=25867962
m.G0=i+80
c=t
goto b
bI:cn=eM
goto bJ
bK:aN=0
goto p
bL:X=eN
goto bM
bN:cp=aJ
goto bO
bP:aL=cp
goto bQ
bR:Y=W
goto bS
bT:aN=0
goto p
bU:cu=g+ -58
goto bV
bW:cw=0
eQ= *_i32(a,uint32(b)+8)
cx=int32(*_i16(a,uint32(b)+4))
if cx<cw{goto ci
}
cy=cx>>5
cj:eR=Fn35519(m,i+16,b,cw,cy-1)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto bX
ci:cy=eQ
goto cj
bY:d3=0
goto b3
bZ:d8=base.F64_neg(G)
goto b0
b1:d2=0-d1
goto b2
b4:cB=eZ
goto b5
b6:aS=0
goto s
b7:aa=e0
goto b8
b9:cD=aO
goto ca
cb:aQ=cD
goto cc
cd:ab=Z
goto ce
cf:aS=0
goto s
cg:cI=g+ -58
goto ch
bF: *_i32(a,uint32(l3))=9
goto bG
bj:if base.I32_wrap_i64(d5)==3{goto ck
}
cN=Fn34278(m,20)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if cN==0{c=e
goto b
}
fa=m.G0
j=fa-32
m.G0=j
k=Fn32977(m,cN,d,l1,b,l3)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=256
*_u16(a,uint32(k)+16)=uint16(fc)
*_i32(a,uint32(k))=25867896
fd= *_i32(a,uint32(l3))
if 0<fd{goto f
}
aT=0
fe= *_i32(a,uint32(b)+8)
cO=int32(*_i16(a,uint32(b)+4))
if cO<aT{goto cl
}
ad=cO>>5
cm:ae=2
cP=int32(*_u16(a,uint32(b)+4))
if cP&1!=0{v=255
goto g
}
ff= *_i32(a,uint32(b)+8)
aU=base.I32_extend16_s(cP)
if aU<0{goto cn
}
af=aU>>5
co:if aT<af{goto cp
}
aV=af
cq:cQ=af-aV
if ad<cQ{goto cr
}
cR=cQ
cs:cS=0
if cS<=ad{goto ct
}
u=cS
cu:fg= *_i32(a,uint32(b)+16)
cT=25867956
fh=base.B2i32(u<ae)
aW=base.B2i32(ae<u)-fh
if u<ae{goto cv
}
aX=ae
cw:if aX<=0{v=aW
goto g
}
if aU&2!=0{goto cx
}
cU=fg
cy:cV=aV<<1+cU
if cV==cT{v=aW
goto g
}
aY=cV
cW=aX+1
aZ=cT
cz:cX=int32(*_u16(a,uint32(aY)))
cY=int32(*_u16(a,uint32(aZ)))
if cX==cY{goto cA
}
v=int32(uint32(cX-cY)>>15)|1
g:if base.I32_extend8_s(v)==0{goto cB
}
a0=0
fi= *_i32(a,uint32(b)+8)
c2=int32(*_i16(a,uint32(b)+4))
if c2<a0{goto cC
}
ag=c2>>5
cD:ah=3
c3=int32(*_u16(a,uint32(b)+4))
if c3&1!=0{x=255
goto h
}
fj= *_i32(a,uint32(b)+8)
a1=base.I32_extend16_s(c3)
if a1<0{goto cE
}
ai=a1>>5
cF:if a0<ai{goto cG
}
a2=ai
cH:c4=ai-a2
if ag<c4{goto cI
}
c5=c4
cJ:c6=0
if c6<=ag{goto cK
}
w=c6
cL:fk= *_i32(a,uint32(b)+16)
c7=25867880
fl=base.B2i32(w<ah)
a3=base.B2i32(ah<w)-fl
if w<ah{goto cM
}
a4=ah
cN:if a4<=0{x=a3
goto h
}
if a1&2!=0{goto cO
}
c8=fk
cP:c9=a2<<1+c8
if c9==c7{x=a3
goto h
}
a5=c9
da=a4+1
a6=c7
cQ:db=int32(*_u16(a,uint32(a5)))
dc=int32(*_u16(a,uint32(a6)))
if db==dc{goto cR
}
x=int32(uint32(db-dc)>>15)|1
h:if base.I32_extend8_s(x)!=0{goto cS
}
*_i32(a,uint32(j)+20)=25867880
*_i32(a,uint32(j)+16)=25867956
t:fo=1
*_u8(a,uint32(k)+16)=uint8(fo)
a7=0
fp= *_i32(a,uint32(b)+8)
dh=int32(*_i16(a,uint32(b)+4))
if dh<a7{goto cT
}
aj=dh>>5
cU:ak=3
di=int32(*_u16(a,uint32(b)+4))
if di&1!=0{z=255
goto i
}
fq= *_i32(a,uint32(b)+8)
a8=base.I32_extend16_s(di)
if a8<0{goto cV
}
al=a8>>5
cW:if a7<al{goto cX
}
a9=al
cY:dj=al-a9
if aj<dj{goto cZ
}
dk=dj
c0:dl=0
if dl<=aj{goto c1
}
y=dl
c2:fr= *_i32(a,uint32(b)+16)
dm=25867880
fs=base.B2i32(y<ak)
ba=base.B2i32(ak<y)-fs
if y<ak{goto c3
}
bb=ak
c4:if bb<=0{z=ba
goto i
}
if a8&2!=0{goto c5
}
dn=fr
c6:do=a9<<1+dn
if do==dm{z=ba
goto i
}
bc=do
dp=bb+1
bd=dm
c7:dq=int32(*_u16(a,uint32(bc)))
dr=int32(*_u16(a,uint32(bd)))
if dq==dr{goto c8
}
z=int32(uint32(dq-dr)>>15)|1
i: *_i32(a,uint32(j)+8)=25867880
if base.I32_extend8_s(z)!=0{goto f
}
ft=0
*_u8(a,uint32(k)+17)=uint8(ft)
f:m.G0=j+32
c=k
goto b
ck:cL=Fn34278(m,16)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if cL==0{c=e
goto b
}
cM=Fn32977(m,cL,d,l1,b,l3)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
*_i32(a,uint32(cM))=25868392
c=cM
goto b
c9: *_i32(a,uint32(l3))=9
goto f
cl:ad=fe
goto cm
cn:af=ff
goto co
cp:aV=aT
goto cq
cr:cR=ad
goto cs
ct:u=cR
goto cu
cv:aX=u
goto cw
cx:cU=g+ -58
goto cy
cA:cZ=2
c0=1
c1=cW-c0
if c0<c1{aY=aY+cZ
cW=c1
aZ=aZ+cZ
goto cz
}
v=aW
goto g
cB: *_i32(a,uint32(j)+12)=25867956
goto t
cC:ag=fi
goto cD
cE:ai=fj
goto cF
cG:a2=a0
goto cH
cI:c5=ag
goto cJ
cK:w=c5
goto cL
cM:a4=w
goto cN
cO:c8=g+ -58
goto cP
cR:dd=2
de=1
df=da-de
if de<df{a5=a5+dd
da=df
a6=a6+dd
goto cQ
}
x=a3
goto h
cS:fm= *_i32(a,uint32(k)+8)
*_i32(a,uint32(j)+28)=25867880
*_i32(a,uint32(j)+24)=25867956
if l1==fm{goto t
}
dg= *_i32(a,uint32(k)+8)
if dg==0{goto c9
}
fn=1
*_u8(a,uint32(dg)+120)=uint8(fn)
goto f
cT:aj=fp
goto cU
cV:al=fq
goto cW
cX:a9=a7
goto cY
cZ:dk=aj
goto c0
c1:y=dk
goto c2
c3:bb=y
goto c4
c5:dn=g+ -58
goto c6
c8:ds=2
dt=1
du=dp-dt
if dt<du{bc=bc+ds
dp=du
bd=bd+ds
goto c7
}
z=ba
goto i
bk: *_i32(a,uint32(l3))=9
c=e
goto b
bl: *_i32(a,uint32(l3))=9
goto bm
bn:am=fB
goto bo
bp:ao=fC
goto bq
br:bh=bf
goto bs
bt:dA=am
goto bu
bv:B=dA
goto bw
bx:bj=B
goto by
bz:dD=g+ -58
goto bA
bC:dI=2
dJ=1
dK=dF-dJ
if dJ<dK{bk=bk+dI
dF=dK
bl=bl+dI
goto bB
}
C=bi
goto e
a3:ap=fH
goto a4
a5:ar=fI
goto a6
a7:bp=bn
goto a8
a9:dP=ap
goto ba
bb:D=dP
goto bc
bd:br=D
goto be
bf:dS=g+ -58
goto bg
bi:dX=2
dY=1
dZ=dU-dY
if dY<dZ{bs=bs+dX
dU=dZ
bt=bt+dX
goto bh
}
E=bq
goto d
}
func Fn33270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var gF,gG,gH,g,cD,gI,gJ,cE,gK,gL,aT,gM,gN,gO,gP,gQ int32
var gR,gS,gT,gU,b,gV,gW,cF,cG,cH,gX,p,gY,cI,aU,cJ int32
var B,P,cK,cL,aV,Q,cM,cN,aW,gZ,cO,g0,cP,v,aX,g1 int32
var aY,cQ,C,aZ,g2,a0,l,a1,a2,cR,cS,g3,cT,a3,cU,cV int32
var D,cW,a4,g4,cX,a5,g5,cY,R,cZ,c0,a6,c1,g6,a7,c2 int32
var c3,c4,a8,c5,S,g7,c6,c7,T,U,c8,a9,c9,ba,g8,g9 int32
var da,ha,hb,db,hc,bb,bc,dc,bd,dd,hd,he,hf,hg,hh,de int32
var V,W,be,df,X,hi,hj,bf,hk,Y,dg,dh,bg,di,dj,dk int32
var dl,dm,dn,i,do,hl,dp,dq,Z,dr,bh,hm,ds,hn,dt,du int32
var dv,dw,aa,dx,dy,E,bi,ab,ho,bj,hp,ac,dz,dA,bk,dB int32
var dC,dD,dE,dF,dG,bl,hq,dH,dI,bm,bn,dJ,hr,dK,dL,bo int32
var dM,ad,hs,bp,dN,ht,dO,hu,w,bq,hv,br,dP,n,hw,hx int32
var hy,hz,dQ,hA,dR,dS,hB,hC,dT,dU,dV,bs,hD,hE,dW,hF int32
var dX,ae,af,bt,ag,hG,bu,hH,ah,dY,dZ,bv,d0,d1,d2,d3 int32
var d4,d5,bw,bx,hI,ai,hJ,d6,d7,d8,by,d9,ea,eb,F,ec int32
var bz,aj,hK,bA,hL,ak,ed,ee,bB,ef,eg,eh,ei,ej,ek,bC int32
var el,bD,hM,q,em,en,eo,bE,hN,al,ep,am,eq,hO,er,es int32
var et,f,r,s,eu,an,ev,bF,ew,bG,ex,G,ey,bH,ao,hP int32
var bI,hQ,ap,ez,eA,bJ,eB,eC,eD,eE,eF,eG,bK,bL,bM,bN int32
var bO,aq,bP,hR,H,hS,hT,eH,hU,eI,eJ,I,hV,hW,eK,hX int32
var hY,hZ,h0,h1,h2,h3,bQ,eL,eM,h4,eN,bR,eO,eP,J,eQ int32
var bS,ar,h5,bT,h6,as,eR,eS,bU,eT,eU,eV,eW,eX,eY,bV int32
var K,bW,h7,h8,eZ,e0,h9,e1,ia,ib,ic,id,ie,ig,ih,ii int32
var ij,bX,bY,bZ,e2,ik,j,il,o,e3,at,c,im,h,au,in int32
var e4,io,ip,iq,ir,L,is,b0,e5,e6,it,iu,iv,e7,iw,ix int32
var x,iy,e8,b1,e9,fa,N,b2,iz,fb,b3,iA,fc,av,fd,fe int32
var b4,ff,iB,b5,fg,fh,fi,b6,fj,aw,iC,fk,fl,ax,b7,iD int32
var fm,fn,b8,iE,iF,ay,iG,fo,fp,iH,iI,fq,fr,iJ,O,fs int32
var iK,e,iL,d,iM,iN,iO,iP,iQ,iR,iS,iT,ft,b9,iU,fu int32
var az,iV,fv,ca,iW,fw,aA,cb,fx,iX,cc,fy,fz,fA,cd,fB int32
var aB,iY,fC,fD,aC,u,fE,ce,iZ,fF,aD,i0,fG,cf,i1,fH int32
var aE,cg,fI,i2,ch,fJ,fK,fL,ci,fM,aF,i3,fN,fO,aG,t int32
var fP,fQ,i4,i5,i6,aH,i7,fR,i8,fS,aI,i9,fT,cj,ja,fU int32
var aJ,ck,fV,jb,cl,fW,fX,fY,cm,fZ,aK,jc,f0,f1,aL,y int32
var f2,f3,f4,cn,f5,f6,f7,jd,je,jf,jg,jh,ji,jj,jk,jl int32
var z,f8,jm,jn,jo,jp,jq,jr,js,f9,jt,ga,co,ju,jv,jw int32
var jx,jy,jz,gb,jA,jB,gc,jC,gd,cp,jD,jE,jF,jG,aM,jH int32
var jI,jJ,jK,jL,jM,jN,jO,jP,jQ,cq,aN,jR,jS,jT,jU,ge int32
var aO,jV,jW,jX,cr,jY,jZ,j0,j1,j2,j3,j4,gf,gg,cs,j5 int32
var gh,j6,j7,j8,gi,j9,ka,kb,gj,kc,kd,ke,kf,kg,aP,kh int32
var ki,kj,kk,k,kl,ct,km,aQ,gk,gl,kn,ko,cu,gm,A,cv int32
var gn,kp,gp,kq,gq,cw,kr,cx,gr,gs,ks,gt,kt,ku,gu,kv int32
var gv,kw,kx,ky,kz,kA,gw,kB,kC,kD,kE,kF,kG,kH,kI,kJ int32
var kK int32
var gx,gy,cy,cz,gz,gA,gB,gC,gD,cA,cB,kL,aR,kM,kN,kO int64
var aS,cC,gE int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=g8,ha,hd,hf,hB,hD,hV,iH,iS,jj,jp,jr,ju,jA,jD,jJ
_,_,_,_,_,_,_,_=jO,j1,j9,kw,kz,kF,kH,kJ
gF=m.G0
gG=m.G4
if gF-gG<65536{goto J
}
gH=m.G0
g=gH-144
m.G0=g
cD=0
base.MemoryFill(m,l3,cD,int32(72))
gI= *_i32(a,uint32(l4))
if cD<gI{goto m
}
gJ= *_i32(a,uint32(l0)+168)
if gJ!=0{goto e
}
cE=Fn34278(m,2436)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if cE==0{goto K
}
aT=Fn31889(m,cE,l0+128,l4)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
gN= *_i32(a,uint32(l4))
if gN<=0{goto L
}
gO= *_i32(a,uint32(aT))
gP= *_i32(a,uint32(gO)+4)
m.T0[gP].(func(*base.Module,int32))(m,aT)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
e:Fn33271(m,l0,l4)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
Fn33272(m,l0,l4)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
gT= *_i32(a,uint32(l4))
if 0<gT{goto m
}
if l2!=0{goto M
}
N: *_i32(a,uint32(l0)+192)=l2
b=Fn35514(m,g+80,l1)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
gW= *_i32(a,uint32(b)+8)
cF=int32(*_i16(a,uint32(b)+4))
if cF<0{goto O
}
cG=cF>>5
P:if cG==0{goto Q
}
cH=0
gX=m.G0
p=gX+ -64
m.G0=p
gY=2
*_u16(a,uint32(p)+4)=uint16(gY)
*_i32(a,uint32(p))=26254004
cI= *_i32(a,uint32(b)+8)
aU=int32(*_i16(a,uint32(b)+4))
if aU<cH{goto R
}
cJ=aU>>5
S:if cJ<=0{goto n
}
B=cH
P=aU
cK=cI
T:cL=base.I32_extend16_s(P)
if cL<0{goto U
}
aV=cL>>5
V:if aV<=B{l=B
a1=P
goto o
}
Q=B
cM=P
cN=aV
aW=B<<1
W:if uint32(Q)<uint32(cN){goto X
}
cP=65535
Y:v=cP&65535
aX=0
if v<aX{aY=aX
goto p
}
if uint32(v)<=255{goto Z
}
if 27<uint32(v-8206){aY=aX
goto p
}
aY=base.B2i32(uint32(v-8232)<4294967272)
p:cQ=aY
aa:C=int32(*_i16(a,uint32(b)+4))
if base.B2i32(cQ==0)&base.B2i32(v!=59)!=0{l=Q
a1=C
goto o
}
aZ=Q+1
g2= *_i32(a,uint32(b)+8)
if C<0{goto ab
}
a0=C>>5
ac:if aZ<a0{Q=aZ
cM=C
cN=a0
aW=aW+2
goto W
}
l=aZ
a1=C
o:a2=base.I32_extend16_s(a1)
cR=a2>>5
cS=59
if l<0{goto ad
}
cT= *_i32(a,uint32(b)+8)
if a2<0{goto ae
}
a3=cR
af:if l<a3{goto ag
}
cU=a3
ah:cV=cT
D=cU
ai:if a2<0{goto aj
}
cW=cR
ak:a4=cW-D
g4= *_i32(a,uint32(b)+16)
cX=int32(*_u16(a,uint32(b)+4))
if cX&2!=0{goto al
}
a5=g4
am:g5= *_i32(a,uint32(b)+8)
cY=base.I32_extend16_s(cX)
if cY<0{goto an
}
R=cY>>5
ao:if D<R{goto ap
}
cZ=R
aq:c0=0
if c0<=D{goto ar
}
a6=c0
as:c1=0
g6=m.G0
a7=g6-16
m.G0=a7
*_u16(a,uint32(a7)+14)=uint16(cS)
c2=R-a6
if a4<c2{goto at
}
c3=c2
au:c4=0
if c4<=a4{goto av
}
a8=c4
aw:if a8<=0{T=c1
goto q
}
c5=a8<<1
S=a5+a6<<1
ax:g7=int32(*_u16(a,uint32(S)))
if cS==g7{goto ay
}
c6=2
c7=c5-c6
if c7!=0{c5=c7
S=S+c6
goto ax
}
T=c1
q:m.G0=a7+16
if T!=0{goto az
}
U= -1
aA:c8= *_i32(a,uint32(b)+8)
a9=int32(*_i16(a,uint32(b)+4))
c9=a9>>5
if a9<0{goto aB
}
ba=c9
aC:if U== -1{goto aD
}
if U<ba{goto aE
}
bb=l
bc=a9
dc=c9
bd=c8
aF:if bc<0{goto aG
}
dd=dc
aH:if bb<dd{B=bb
P=bc
cK=bd
goto T
}
n:hd=Fn35515(m,b,p,0)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf=Fn35521(m,p)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
m.G0=p- -64
hh= *_i32(a,uint32(b)+8)
de=int32(*_i16(a,uint32(b)+4))
if de<0{goto aI
}
V=de>>5
aJ:W=V&(V>>31)
be=V-W
df= -1
X=int32(*_i16(a,uint32(b)+4))
if X&1!=0{i=df
goto r
}
hi=int32(*(*uint16)(unsafe.Add(a,_consts[396])))
if hi==0{i=df
goto r
}
hj= *_i32(a,uint32(b)+16)
if X&2!=0{goto aK
}
bf=hj
aL:hk= *_i32(a,uint32(b)+8)
if X<0{goto aM
}
Y=X>>5
aN:if W<Y{goto aO
}
dg=Y
aP:dh=0
if dh<=W{goto aQ
}
bg=dh
aR:di=Y-bg
if be<di{goto aS
}
dj=di
aT:dk=0
if dk<=be{goto aU
}
dl=dk
aV:dm=Fn35764(m,bf+bg<<1,dl,25879952,-1)
a=m.M
if dm!=0{goto aW
}
dn= -1
aX:i=dn
r:switch i+1{case 0:goto c
case 1:goto aY
default:}
dp=i-1
dq= *_i32(a,uint32(b)+8)
Z=int32(*_i16(a,uint32(b)+4))
dr=Z>>5
if Z<0{goto aZ
}
bh=dr
a0:if uint32(bh)<=uint32(dp){goto c
}
hm= *_i32(a,uint32(b)+16)
if Z&2!=0{goto a1
}
ds=hm
a2:hn=int32(*_u16(a,uint32(dp<<1+ds)))
if hn!=59{goto c
}
dt=0
if i<dt{dy=bh
E=dt
goto a3
}
du=dr
dv=Z
dw=dq
a4:if dv<0{goto a5
}
aa=du
a6:if i<aa{goto a7
}
dx=aa
a8:dy=aa
E=dx
a3:bi=dy-E
ab=int32(*_i16(a,uint32(b)+4))
if ab&1!=0{bl= -1
goto a9
}
ho= *_i32(a,uint32(b)+16)
if ab&2!=0{goto ba
}
bj=ho
bb:hp= *_i32(a,uint32(b)+8)
if ab<0{goto bc
}
ac=ab>>5
bd:if E<ac{goto be
}
dz=ac
bf:dA=0
if dA<=E{goto bg
}
bk=dA
bh:dB=ac-bk
if bi<dB{goto bi
}
dC=dB
bj:dD=0
if dD<=bi{goto bk
}
dE=dD
bl:dF=Fn35764(m,bj+bk<<1,dE,25879986,2)
a=m.M
if dF!=0{goto bm
}
dG= -1
bn:bl=dG
a9:if bl== -1{goto bo
}
bm=bl
bp:bn=0
bq:dJ=bn+2
hr=int32(*_u16(a,uint32(bn)+uint32(_consts[396])))
if hr!=0{bn=dJ
goto bq
}
dK=(dJ-2)>>1+i
dL=1
bo=dK<<(uint(dL)%32)
dM=dK-dL
br:ad=dM+1
hs= *_i32(a,uint32(b)+8)
bp=int32(*_i16(a,uint32(b)+4))
if bp<0{goto bs
}
dN=bp>>5
bt:if uint32(ad)<uint32(dN){goto bu
}
w=65535
bv:bq=0
if w<bq{br=bq
goto s
}
if uint32(w)<=255{goto bw
}
if 27<uint32(w-8206){br=bq
goto s
}
br=base.B2i32(uint32(w-8232)<4294967272)
s:dP=br
bx:if dP!=0{bo=bo+2
dM=ad
goto br
}
n=Fn34278(m,64)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if n!=0{goto by
}
*_i32(a,uint32(l4))=7
*_i32(a,uint32(l0)+188)=0
b:kJ=Fn35521(m,b)
a=m.M
kK=m.ExcPending
if kK!=0{goto a
}
m:m.G0=g+144
return
J:base.Wasm_trap_unreachable()
for{}
a:return
K:gL= *_i32(a,uint32(l4))
if 0<gL{goto e
}
*_i32(a,uint32(l4))=7
goto e
L: *_i32(a,uint32(l0)+168)=aT
goto e
M:gU= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=gU+1
goto N
O:cG=gW
goto P
Q: *_i32(a,uint32(l4))=7
goto b
R:cJ=cI
goto S
U:aV=cK
goto V
X:gZ= *_i32(a,uint32(b)+16)
if cM&2!=0{goto bz
}
cO=gZ
bA:g0=int32(*_u16(a,uint32(cO+aW)))
cP=g0
goto Y
bz:cO=b+6
goto bA
Z:g1=int32(*_u8(a,uint32(v)+uint32(_consts[397])))
cQ=int32(uint32(g1)>>2)&1
goto aa
ab:a0=g2
goto ac
ad:g3= *_i32(a,uint32(b)+8)
cV=g3
D=0
goto ai
ae:a3=cT
goto af
ag:cU=l
goto ah
aj:cW=cV
goto ak
al:a5=b+6
goto am
an:R=g5
goto ao
ap:cZ=D
goto aq
ar:a6=cZ
goto as
at:c3=a4
goto au
av:a8=c3
goto aw
ay:T=S
goto q
az:U=(T-a5)>>1
goto aA
aB:ba=c8
goto aC
aD:g8=Fn35560(m,p,b,l,ba-l)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
goto n
aE:da=U+1
ha=Fn35560(m,p,b,l,da-l)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
db=int32(*_i16(a,uint32(b)+4))
hc= *_i32(a,uint32(b)+8)
bb=da
bc=db
dc=db>>5
bd=hc
goto aF
aG:dd=bd
goto aH
c:dW=0
*_i32(a,uint32(l0)+120)=dW
hF= *_i32(a,uint32(b)+8)
dX=int32(*_i16(a,uint32(b)+4))
if dX<dW{goto bB
}
ae=dX>>5
bC:af=ae&(ae>>31)
bt=ae-af
ag=int32(*_i16(a,uint32(b)+4))
if ag&1!=0{bw= -1
goto bD
}
hG= *_i32(a,uint32(b)+16)
if ag&2!=0{goto bE
}
bu=hG
bF:hH= *_i32(a,uint32(b)+8)
if ag<0{goto bG
}
ah=ag>>5
bH:if af<ah{goto bI
}
dY=ah
bJ:dZ=0
if dZ<=af{goto bK
}
bv=dZ
bL:d0=ah-bv
if bt<d0{goto bM
}
d1=d0
bN:d2=0
if d2<=bt{goto bO
}
d3=d2
bP:d4=Fn35764(m,bu+bv<<1,d3,25879986,2)
a=m.M
if d4!=0{goto bQ
}
d5= -1
bR:bw=d5
bD:if bw!= -1{goto bS
}
bT:el= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=el+1
bD=Fn34278(m,el<<2+8)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
*_i32(a,uint32(l0)+112)=bD
if bD!=0{goto bU
}
*_i32(a,uint32(l4))=7
goto b
aY:do=int32(*_i16(a,uint32(b)+4))
hl= *_i32(a,uint32(b)+8)
du=do>>5
dv=do
dw=hl
goto a4
aI:V=hh
goto aJ
aK:bf=b+6
goto aL
aM:Y=hk
goto aN
aO:dg=W
goto aP
aQ:bg=dg
goto aR
aS:dj=be
goto aT
aU:dl=dj
goto aV
aW:dn=(dm-bf)>>1
goto aX
aZ:bh=dq
goto a0
a1:ds=b+6
goto a2
a5:aa=dw
goto a6
a7:dx=i
goto a8
ba:bj=b+6
goto bb
bc:ac=hp
goto bd
be:dz=E
goto bf
bg:bk=dz
goto bh
bi:dC=bi
goto bj
bk:dE=dC
goto bl
bm:dG=(dF-bj)>>1
goto bn
bo:hq= *_i32(a,uint32(b)+8)
dH=int32(*_i16(a,uint32(b)+4))
if dH<0{goto bV
}
dI=dH>>5
bW:bm=dI-1
goto bp
bV:dI=hq
goto bW
bs:dN=hs
goto bt
bu:ht= *_i32(a,uint32(b)+16)
if bp&2!=0{goto bX
}
dO=ht
bY:hu=int32(*_u16(a,uint32(dO+bo)))
w=hu
goto bv
bX:dO=b+6
goto bY
bw:hv=int32(*_u8(a,uint32(w)+uint32(_consts[397])))
dP=int32(uint32(hv)>>2)&1
goto bx
t:bs=0
hD=Fn35518(m,b,i,dT,bs,bs,bs)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
goto c
by:hx=2
*_u16(a,uint32(n)+4)=uint16(hx)
*_i32(a,uint32(n))=26254004
*_i32(a,uint32(l0)+188)=n
hy=int32(*_u8(a,uint32(n)+4))
if hy&1!=0{goto bZ
}
b0:dQ=0
hA= *_i32(a,uint32(n)+8)
dR=int32(*_i16(a,uint32(n)+4))
if dR<dQ{goto b1
}
dS=dR>>5
b2:hB=Fn35558(m,n,dQ,dS,b,ad,bm-ad)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
dT=bm-i+1
if 0<i{goto t
}
if dT!=2147483647{goto t
}
dU=int32(*_u16(a,uint32(b)+4))
if dU&1!=0{goto b3
}
dV=dU&30
b4: *_u16(a,uint32(b)+4)=uint16(dV)
goto c
bZ:hz=2
*_u16(a,uint32(n)+4)=uint16(hz)
goto b0
b1:dS=hA
goto b2
b3:dV=2
goto b4
bB:ae=hF
goto bC
bE:bu=b+6
goto bF
bG:ah=hH
goto bH
bI:dY=af
goto bJ
bK:bv=dY
goto bL
bM:d1=bt
goto bN
bO:d3=d1
goto bP
bQ:d5=(d4-bu)>>1
goto bR
bS:bx=bw
b5:hI= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=hI+1
ai=int32(*_i16(a,uint32(b)+4))
if bx<= -2{goto b6
}
d6=bx+1
d7= *_i32(a,uint32(b)+8)
d8=ai>>5
if ai<0{goto b7
}
by=d8
b8:if d6<by{goto b9
}
d9=by
ca:ea=d7
eb=d8
F=d9
cb:if ai<0{goto cc
}
ec=eb
cd:bz=ec-F
aj=int32(*_i16(a,uint32(b)+4))
if aj&1!=0{bC= -1
goto ce
}
hK= *_i32(a,uint32(b)+16)
if aj&2!=0{goto cf
}
bA=hK
cg:hL= *_i32(a,uint32(b)+8)
if aj<0{goto ch
}
ak=aj>>5
ci:if F<ak{goto cj
}
ed=ak
ck:ee=0
if ee<=F{goto cl
}
bB=ee
cm:ef=ak-bB
if bz<ef{goto cn
}
eg=ef
co:eh=0
if eh<=bz{goto cp
}
ei=eh
cq:ej=Fn35764(m,bA+bB<<1,ei,25879986,2)
a=m.M
if ej!=0{goto cr
}
ek= -1
cs:bC=ek
ce:if bC!= -1{bx=bC
goto b5
}
goto bT
b6:hJ= *_i32(a,uint32(b)+8)
ea=hJ
eb=ai>>5
F=0
goto cb
b7:by=d7
goto b8
b9:d9=d6
goto ca
cc:ec=ea
goto cd
cf:bA=b+6
goto cg
ch:ak=hL
goto ci
cj:ed=F
goto ck
cl:bB=ed
goto cm
cn:eg=bz
goto co
cp:ei=eg
goto cq
cr:ek=(ej-bA)>>1
goto cs
u:en=q<<6
if 67108863<uint32(q){goto ct
}
eo=en|4
cu:bE=Fn34278(m,eo)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if bE!=0{goto cv
}
*_i32(a,uint32(l4))=7
*_i32(a,uint32(l0)+116)=0
goto b
bU:q= *_i32(a,uint32(l0)+120)
if q<0{goto u
}
em=q<<2+4
if em!=0{goto cw
}
cx:if q!=0{goto u
}
*_i32(a,uint32(l4))=1
goto b
cw:base.MemoryFill(m,bD,int32(0),em)
goto cx
ct:eo= -1
goto cu
cv: *_i32(a,uint32(bE))=q
al=bE+4
ep=q&7
if ep!=0{goto cy
}
et=al
cz:if 7<=uint32((q-1)&67108863){goto cA
}
cB: *_i32(a,uint32(l0)+116)=al
an=0
ev= *_i32(a,uint32(b)+8)
bF=int32(*_i16(a,uint32(b)+4))
ew=bF>>5
if bF<an{goto cC
}
bG=ew
cD:ex=0
if bG<=ex{goto cE
}
G=ex
cF:if bF<0{goto cG
}
ey=ew
cH:bH=ey-G
ao=int32(*_i16(a,uint32(b)+4))
if ao&1!=0{bK= -1
goto cI
}
hP= *_i32(a,uint32(b)+16)
if ao&2!=0{goto cJ
}
bI=hP
cK:hQ= *_i32(a,uint32(b)+8)
if ao<0{goto cL
}
ap=ao>>5
cM:if G<ap{goto cN
}
ez=ap
cO:eA=0
if eA<=G{goto cP
}
bJ=eA
cQ:eB=ap-bJ
if bH<eB{goto cR
}
eC=eB
cS:eD=0
if eD<=bH{goto cT
}
eE=eD
cU:eF=Fn35764(m,bI+bJ<<1,eE,25879986,2)
a=m.M
if eF!=0{goto cV
}
eG= -1
cW:bK=eG
cI:if bK!= -1{goto cX
}
K=an
bW=an
cY:h7= *_i32(a,uint32(l0)+116)
h8= *_i32(a,uint32(b)+8)
eZ=int32(*_i16(a,uint32(b)+4))
if eZ<0{goto cZ
}
e0=eZ>>5
c0:Fn32796(m,h7+K<<6,b,bW,e0-bW)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
e1=Fn34278(m,124)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if e1==0{goto c1
}
ic= *_i32(a,uint32(l0)+116)
id=Fn32963(m,e1,l0,ic,K,l4)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
ig= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(ig+K<<2))=id
ih= *_i32(a,uint32(l4))
if 0<ih{goto b
}
Fn33273(m,l0)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
ij= *_i32(a,uint32(l0)+120)
if 0<ij{goto c2
}
c3:if l2==0{goto i
}
kd= *_i32(a,uint32(l2))
ke= *_i32(a,uint32(kd)+12)
kf=m.T0[ke].(func(*base.Module,int32)int32)(m,l2)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
if kf<=0{goto i
}
aP=0
c4:kh= *_i32(a,uint32(l2))
ki= *_i32(a,uint32(kh)+16)
kj=m.T0[ki].(func(*base.Module,int32,int32)int32)(m,l2,aP)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
*_i32(a,uint32(g)+12)=kj
k=g+16
kl=8
*_u16(a,uint32(k)+4)=uint16(kl)
*_i32(a,uint32(k))=26254004
ct= *_i32(a,uint32(g+12))
if ct==0{goto c5
}
aQ=Fn35766(m,ct)
a=m.M
gk=int32(*_u16(a,uint32(k)+4))
if aQ<=1023{goto c6
}
*_i32(a,uint32(k)+8)=aQ
gl=gk| -32
c7: *_i32(a,uint32(k)+16)=ct
*_u16(a,uint32(k)+4)=uint16(gl)
*_i32(a,uint32(k)+12)=aQ+1
c8:kn= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=kn
ko= *_i32(a,uint32(l4))
if 0<ko{goto v
}
cu= *_i32(a,uint32(l0)+112)
if cu==0{goto v
}
gm= *_i32(a,uint32(cu))
if gm!=0{goto c9
}
da: *_i32(a,uint32(l4))=1
v:kw=Fn35521(m,k)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
i:kF=Fn35527(m,l0+196,l1)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
goto b
cy:am=al
eq=ep
db:hO=2
*_u16(a,uint32(am+4))=uint16(hO)
*_i32(a,uint32(am))=26254004
er=am- -64
es=eq-1
if es!=0{am=er
eq=es
goto db
}
et=er
goto cz
cA:f=et
dc:r=2
*_u16(a,uint32(f+452))=uint16(r)
s=26254004
*_i32(a,uint32(f+448))=s
*_u16(a,uint32(f+388))=uint16(r)
*_i32(a,uint32(f+384))=s
*_u16(a,uint32(f+324))=uint16(r)
*_i32(a,uint32(f+320))=s
*_u16(a,uint32(f+260))=uint16(r)
*_i32(a,uint32(f+256))=s
*_u16(a,uint32(f+196))=uint16(r)
*_i32(a,uint32(f+192))=s
*_u16(a,uint32(f+132))=uint16(r)
*_i32(a,uint32(f+128))=s
*_u16(a,uint32(f+68))=uint16(r)
*_i32(a,uint32(f- -64))=s
*_u16(a,uint32(f+4))=uint16(r)
*_i32(a,uint32(f))=s
eu=f+512
if eu!=al+en{f=eu
goto dc
}
goto cB
cC:bG=ev
goto cD
cE:G=bG
goto cF
cG:ey=ev
goto cH
cJ:bI=b+6
goto cK
cL:ap=hQ
goto cM
cN:ez=G
goto cO
cP:bJ=ez
goto cQ
cR:eC=bH
goto cS
cT:eE=eC
goto cU
cV:eG=(eF-bI)>>1
goto cW
cX:bL=0
bM=bL
bN=an
bO=bL
aq=bL
bP=bK
dd:hR= *_i32(a,uint32(l0)+116)
H=hR+bO
hS=int32(*_u8(a,uint32(H)+4))
if hS&1!=0{goto de
}
df:eH=0
hU= *_i32(a,uint32(H+8))
eI=int32(*_i16(a,uint32(H+4)))
if eI<eH{goto dg
}
eJ=eI>>5
dh:I=bP+1
hV=Fn35558(m,H,eH,eJ,b,bM,I-bM)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
eK=Fn34278(m,124)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if eK==0{goto di
}
hZ= *_i32(a,uint32(l0)+116)
h0=Fn32963(m,eK,l0,hZ,bN,l4)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(h2+aq))=h0
h3= *_i32(a,uint32(l4))
if 0<h3{goto b
}
bQ=int32(*_i16(a,uint32(b)+4))
eL=bQ>>5
eM=bN+1
if bP<= -2{goto dj
}
eN= *_i32(a,uint32(b)+8)
if bQ<0{goto dk
}
bR=eL
dl:if I<bR{goto dm
}
eO=bR
dn:eP=eN
J=eO
do:if bQ<0{goto dp
}
eQ=eL
dq:bS=eQ-J
ar=int32(*_i16(a,uint32(b)+4))
if ar&1!=0{bV= -1
goto dr
}
h5= *_i32(a,uint32(b)+16)
if ar&2!=0{goto ds
}
bT=h5
dt:h6= *_i32(a,uint32(b)+8)
if ar<0{goto du
}
as=ar>>5
dv:if J<as{goto dw
}
eR=as
dx:eS=0
if eS<=J{goto dy
}
bU=eS
dz:eT=as-bU
if bS<eT{goto dA
}
eU=eT
dB:eV=0
if eV<=bS{goto dC
}
eW=eV
dD:eX=Fn35764(m,bT+bU<<1,eW,25879986,2)
a=m.M
if eX!=0{goto dE
}
eY= -1
dF:bV=eY
dr:if bV!= -1{bM=I
bN=eM
bO=bO- -64
aq=aq+4
bP=bV
goto dd
}
K=eM
bW=I
goto cY
de:hT=2
*_u16(a,uint32(H)+4)=uint16(hT)
goto df
dg:eJ=hU
goto dh
di: *_i32(a,uint32(l4))=7
hY= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(hY+aq))=0
goto b
dj:h4= *_i32(a,uint32(b)+8)
eP=h4
J=0
goto do
dk:bR=eN
goto dl
dm:eO=I
goto dn
dp:eQ=eP
goto dq
ds:bT=b+6
goto dt
du:as=h6
goto dv
dw:eR=J
goto dx
dy:bU=eR
goto dz
dA:eU=bS
goto dB
dC:eW=eU
goto dD
dE:eY=(eX-bT)>>1
goto dF
cZ:e0=h8
goto c0
c1: *_i32(a,uint32(l4))=7
ib= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(ib+K<<2))=0
goto b
c2:bX=0
bY=bX
bZ=bX
e2=bX
dG:ik= *_i32(a,uint32(l0)+112)
j= *_i32(a,uint32(ik+bY))
il= *_i32(a,uint32(l0)+116)
o=il+bZ
e3=0
at=m.G0
c=at+ -64
m.G0=c
im= *_i32(a,uint32(l4))
if im<=e3{goto dH
}
dI:m.G0=c- -64
kb= *_i32(a,uint32(l4))
if 0<kb{goto b
}
gj=e2+1
kc= *_i32(a,uint32(l0)+120)
if gj<kc{bY=bY+4
bZ=bZ- -64
e2=gj
goto dG
}
goto c3
dH:h=j+68
au= *_i32(a,uint32(h)+4)
if 0<au{goto dJ
}
dK:ix=2
*_u16(a,uint32(c)+4)=uint16(ix)
*_i32(a,uint32(c))=26254004
x=e3
dL:iy= *_i32(a,uint32(o)+8)
e8=int32(*_i16(a,uint32(o)+4))
if e8<0{goto dM
}
b1=e8>>5
dN:if x<b1{goto dO
}
gf= *_i32(a,uint32(j)+72)
if gf<=0{goto f
}
gg=gf
cs=0
aS=0
dP:j5= *_i32(a,uint32(h))
gh= *_i32(a,uint32(j5+cs))
cC= *_i64(a,uint32(gh))
if cC==0{goto dQ
}
if aS<=cC{gE=cC
goto w
}
*_i32(a,uint32(l4))=9
f:j9=Fn35521(m,c)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
goto dI
dJ:in= *_i32(a,uint32(h)+8)
if in==au{goto dR
}
ir= *_i32(a,uint32(h))
L=ir
dS:if L!=0{goto dT
}
dU: *_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
b0=L
e5=au
dV:e6= *_i32(a,uint32(b0))
if e6!=0{goto dW
}
dX:e7=e5-1
if e7!=0{b0=b0+4
e5=e7
goto dV
}
Fn34280(m,L)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
goto dK
dR:e4=au+10
*_i32(a,uint32(h)+8)=e4
io= *_i32(a,uint32(h))
ip=Fn34279(m,io,e4<<2)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
L=ip
goto dS
dT:is= *_i32(a,uint32(h)+4)
*_i32(a,uint32(L+is<<2))=0
goto dU
dW:it=Fn33070(m,e6)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
Fn33742(m,it)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
goto dX
dM:b1=iy
goto dN
dO:e9=59
fa=0
if fa<x{goto dY
}
N=fa
dZ:b2=b1-N
iz= *_i32(a,uint32(o)+16)
fb=int32(*_u16(a,uint32(o)+4))
if fb&2!=0{goto d0
}
b3=iz
d1:iA= *_i32(a,uint32(o)+8)
fc=base.I32_extend16_s(fb)
if fc<0{goto d2
}
av=fc>>5
d3:if N<av{goto d4
}
fd=av
d5:fe=0
if fe<=N{goto d6
}
b4=fe
d7:ff=0
iB=m.G0
b5=iB-16
m.G0=b5
*_u16(a,uint32(b5)+14)=uint16(e9)
fg=av-b4
if b2<fg{goto d8
}
fh=fg
d9:fi=0
if fi<=b2{goto ea
}
b6=fi
eb:if b6<=0{ax=ff
goto x
}
fj=b6<<1
aw=b3+b4<<1
ec:iC=int32(*_u16(a,uint32(aw)))
if e9==iC{goto ed
}
fk=2
fl=fj-fk
if fl!=0{fj=fl
aw=aw+fk
goto ec
}
ax=ff
x:m.G0=b5+16
if ax!=0{goto ee
}
b7= -1
ef:if b7== -1{goto eg
}
b8=b7
eh:iE=int32(*_u8(a,uint32(c)+4))
if iE&1!=0{goto ei
}
ej:ay=0
iG= *_i32(a,uint32(c)+8)
fo=int32(*_i16(a,uint32(c)+4))
if fo<ay{goto ek
}
fp=fo>>5
el:iH=Fn35558(m,c,ay,fp,o,x,b8-x)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
fq= *_i32(a,uint32(j)+72)
if fq==0{O=ay
goto y
}
fr= *_i32(a,uint32(h))
if fr==0{O=ay
goto y
}
iJ= *_i32(a,uint32(fr+fq<<2-4))
O=iJ
y:fs= *_i32(a,uint32(j)+104)
iK=m.G0
e=iK-144
m.G0=e
iL= *_i32(a,uint32(l4))
if 0<iL{goto d
}
d=Fn34278(m,96)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
if d!=0{goto em
}
i6= *_i32(a,uint32(l4))
if 0<i6{goto d
}
*_i32(a,uint32(l4))=7
d:m.G0=e+144
j4= *_i32(a,uint32(l4))
if j4<=0{x=b8+1
goto dL
}
goto f
dY:N=x
goto dZ
d0:b3=o+6
goto d1
d2:av=iA
goto d3
d4:fd=N
goto d5
d6:b4=fd
goto d7
d8:fh=b2
goto d9
ea:b6=fh
goto eb
ed:ax=aw
goto x
ee:b7=(ax-b3)>>1
goto ef
eg:iD= *_i32(a,uint32(o)+8)
fm=int32(*_i16(a,uint32(o)+4))
if fm<0{goto en
}
fn=fm>>5
eo:b8=fn
goto eh
en:fn=iD
goto eo
ei:iF=2
*_u16(a,uint32(c)+4)=uint16(iF)
goto ej
ek:fp=iG
goto el
j:cq= *_i32(a,uint32(d)+80)
aN= *_i32(a,uint32(d)+84)
if cq!=aN{goto ep
}
aO=cq
eq:if aO!=0{goto er
}
es: *_i32(a,uint32(d)+80)=0
cr= *_i32(a,uint32(d)+92)
if cr!=0{goto et
}
eu: *_i32(a,uint32(d)+92)=0
j1=Fn35521(m,d+16)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
Fn33742(m,d)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
goto d
g:jO=Fn35521(m,e+76)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
Fn33074(m,e+140)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
goto j
z:kO= *_i64(a,uint32(d))
if 0<=kO{goto ev
}
Fn32964(m,j,d)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
goto d
A:aH=0
*_i32(a,uint32(e)+140)=aH
i7=2
*_u16(a,uint32(e)+80)=uint16(i7)
*_i32(a,uint32(e)+76)=26254004
fR=124
i8= *_i32(a,uint32(c)+8)
fS=int32(*_i16(a,uint32(c)+4))
if fS<aH{goto ew
}
aI=fS>>5
ex:i9= *_i32(a,uint32(c)+16)
fT=int32(*_u16(a,uint32(c)+4))
if fT&2!=0{goto ey
}
cj=i9
ez:ja= *_i32(a,uint32(c)+8)
fU=base.I32_extend16_s(fT)
if fU<0{goto eA
}
aJ=fU>>5
eB:if aH<aJ{goto eC
}
ck=aJ
eD:fV=0
jb=m.G0
cl=jb-16
m.G0=cl
*_u16(a,uint32(cl)+14)=uint16(fR)
fW=aJ-ck
if aI<fW{goto eE
}
fX=fW
eF:fY=0
if fY<=aI{goto eG
}
cm=fY
eH:if cm<=0{aL=fV
goto B
}
fZ=cm<<1
aK=cj+ck<<1
eI:jc=int32(*_u16(a,uint32(aK)))
if fR==jc{goto eJ
}
f0=2
f1=fZ-f0
if f1!=0{fZ=f1
aK=aK+f0
goto eI
}
aL=fV
B:m.G0=cl+16
if aL!=0{goto eK
}
y= -1
eL:f2= *_i32(a,uint32(d)+8)
f3=int32(*_u16(a,uint32(d)+12))
if f2==0{goto eM
}
gy=base.I64_extend_i32_u(f2)
if f3&1!=0{goto eN
}
cy=1
eO:f4=int32(uint32(f3)>>1)
if f4!=0{goto eP
}
gD=cy
eQ:cA=gD
eR:cB= *_i64(a,uint32(d))
if 0<cB{goto eS
}
switch base.I32_wrap_i64(cB)+4{case 0,2:goto C
default:}
k:Fn32796(m,e+76,c,0,u)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
if y<0{goto eT
}
gb=y
eU:jA=Fn35560(m,e+76,c,u+1,u^-1+gb)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
gc=t+1
jC= *_i32(a,uint32(c)+8)
gd=int32(*_i16(a,uint32(c)+4))
if gd<0{goto eV
}
cp=gd>>5
eW:if gc<cp{goto eX
}
eY:Fn33071(m,d,j,e+76,O,l4)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
jG= *_i32(a,uint32(l4))
if 0<jG{goto g
}
aM= *_i32(a,uint32(e)+140)
if aM==0{goto D
}
*_i32(a,uint32(e)+140)=0
kN= *_i64(a,uint32(aM))
if 0<=kN{goto eZ
}
Fn32964(m,j,aM)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
D:jJ=Fn35521(m,e+76)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
Fn33074(m,e+140)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
goto z
em: *_i64(a,uint32(d)+8)=10
*_i64(a,uint32(d))=0
iN=Fn35514(m,d+16,c)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
*_i32(a,uint32(d)+92)=0
*_i32(a,uint32(d)+88)=fs
*_i64(a,uint32(d)+80)=0
iP=int32(*_u16(a,uint32(d)+20))
if 32<=uint32(iP){goto e0
}
e1:iR= *_i32(a,uint32(l4))
if 0<iR{goto j
}
iS=Fn35527(m,c,d+16)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
ft=91
b9=0
iU= *_i32(a,uint32(c)+8)
fu=int32(*_i16(a,uint32(c)+4))
if fu<b9{goto e2
}
az=fu>>5
e3:iV= *_i32(a,uint32(c)+16)
fv=int32(*_u16(a,uint32(c)+4))
if fv&2!=0{goto e4
}
ca=iV
e5:iW= *_i32(a,uint32(c)+8)
fw=base.I32_extend16_s(fv)
if fw<0{goto e6
}
aA=fw>>5
e7:if b9<aA{goto e8
}
cb=aA
e9:fx=0
iX=m.G0
cc=iX-16
m.G0=cc
*_u16(a,uint32(cc)+14)=uint16(ft)
fy=aA-cb
if az<fy{goto fa
}
fz=fy
fb:fA=0
if fA<=az{goto fc
}
cd=fA
fd:if cd<=0{aC=fx
goto E
}
fB=cd<<1
aB=ca+cb<<1
fe:iY=int32(*_u16(a,uint32(aB)))
if ft==iY{goto ff
}
fC=2
fD=fB-fC
if fD!=0{fB=fD
aB=aB+fC
goto fe
}
aC=fx
E:m.G0=cc+16
if aC!=0{goto fg
}
u= -1
fh:if u<0{goto F
}
fE=93
ce=0
iZ= *_i32(a,uint32(c)+8)
fF=int32(*_i16(a,uint32(c)+4))
if fF<ce{goto fi
}
aD=fF>>5
fj:i0= *_i32(a,uint32(c)+16)
fG=int32(*_u16(a,uint32(c)+4))
if fG&2!=0{goto fk
}
cf=i0
fl:i1= *_i32(a,uint32(c)+8)
fH=base.I32_extend16_s(fG)
if fH<0{goto fm
}
aE=fH>>5
fn:if ce<aE{goto fo
}
cg=aE
fp:fI=0
i2=m.G0
ch=i2-16
m.G0=ch
*_u16(a,uint32(ch)+14)=uint16(fE)
fJ=aE-cg
if aD<fJ{goto fq
}
fK=fJ
fr:fL=0
if fL<=aD{goto fs
}
ci=fL
ft:if ci<=0{aG=fI
goto G
}
fM=ci<<1
aF=cf+cg<<1
fu:i3=int32(*_u16(a,uint32(aF)))
if fE==i3{goto fv
}
fN=2
fO=fM-fN
if fO!=0{fM=fO
aF=aF+fN
goto fu
}
aG=fI
G:m.G0=ch+16
if aG!=0{goto fw
}
t= -1
fx:if t<u{goto F
}
gx= *_i64(a,uint32(d))
if 0<gx{goto fy
}
fP=base.I32_wrap_i64(gx)
fz:fQ=fP+6
if 5<uint32(fQ){goto A
}
if int32(1)<<(uint(fQ)%32)&43==0{goto A
}
F:Fn33071(m,d,j,c,O,l4)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
i5= *_i32(a,uint32(l4))
if 0<i5{goto j
}
goto z
e0:Fn33067(m,d,iN,l4)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
goto e1
e2:az=iU
goto e3
e4:ca=at+ -58
goto e5
e6:aA=iW
goto e7
e8:cb=b9
goto e9
fa:fz=az
goto fb
fc:cd=fz
goto fd
ff:aC=aB
goto E
fg:u=(aC-ca)>>1
goto fh
fi:aD=iZ
goto fj
fk:cf=at+ -58
goto fl
fm:aE=i1
goto fn
fo:cg=ce
goto fp
fq:fK=aD
goto fr
fs:ci=fK
goto ft
fv:aG=aF
goto G
fw:t=(aG-cf)>>1
goto fx
fy:fP= -7
goto fz
ew:aI=i8
goto ex
ey:cj=at+ -58
goto ez
eA:aJ=ja
goto eB
eC:ck=aH
goto eD
eE:fX=aI
goto eF
eG:cm=fX
goto eH
eJ:aL=aK
goto B
eK:y=(aL-cj)>>1
goto eL
eM:cA=0
goto eR
eN:cy=gy
goto eO
eP:cn=f4
cz=gy
gz=cy
fA:gA=cz*cz
if cn&1!=0{goto fB
}
gB=1
fC:gC=gB*gz
f5=int32(uint32(cn)>>1)&32767
if f5!=0{cn=f5
cz=gA
gz=gC
goto fA
}
gD=gC
goto eQ
fB:gB=gA
goto fC
fD:aR= *_i64(a,uint32(d))
if 0<=aR{goto fE
}
switch base.I32_wrap_i64(aR)+4{case 0:goto fF
default:case 2:goto fG
}
h:jn= *_i32(a,uint32(d)+8)
*_i32(a,uint32(z)+8)=jn
jo=int32(*_u16(a,uint32(d)+12))
*_u16(a,uint32(z)+12)=uint16(jo)
jp=Fn35560(m,e+76,c,0,u)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
if 0<=y{goto fH
}
fI:f9=t+1
jt= *_i32(a,uint32(c)+8)
ga=int32(*_i16(a,uint32(c)+4))
if ga<0{goto fJ
}
co=ga>>5
fK:if f9<co{goto fL
}
fM:jw= *_i32(a,uint32(e)+140)
Fn33071(m,jw,j,e+76,O,l4)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
jy= *_i32(a,uint32(l4))
if 0<jy{goto g
}
goto k
H: *_i32(a,uint32(l4))=f8
goto g
C:f7=Fn34278(m,96)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if f7==0{goto fN
}
jf=2
*_u16(a,uint32(e)+16)=uint16(jf)
*_i32(a,uint32(e)+12)=26254004
jg=Fn33066(m,f7,fs,e+12,l4)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
Fn33072(m,e+140,jg)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
jj=Fn35521(m,e+12)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
fO:jl= *_i32(a,uint32(l4))
if 0<jl{goto g
}
z= *_i32(a,uint32(e)+140)
if z!=0{goto fD
}
f8=7
goto H
eS:f6= *_i32(a,uint32(d)+8)
if cA!=0{goto fP
}
if f6!=0{f8=65810
goto H
}
fP:if f6==0{goto k
}
kL=base.I64_rem_u_s(cB,cA)
if kL!=0{goto k
}
goto C
fN:Fn33072(m,e+140,0)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
goto fO
fE: *_i64(a,uint32(z))=aR
jm=int32(*_u8(a,uint32(j)+120))
if jm!=0{goto h
}
kM= *_i64(a,uint32(d))
*_i64(a,uint32(d))=kM+1
goto h
fF: *_i64(a,uint32(z))=aR
*_i64(a,uint32(d))= -2
goto h
fG: *_i64(a,uint32(z))= -3
goto h
fH:jr=Fn35560(m,e+76,c,y+1,t+(y^-1))
a=m.M
js=m.ExcPending
if js!=0{goto a
}
goto fI
fJ:co=jt
goto fK
fL:ju=Fn35560(m,e+76,c,f9,co+(t^-1))
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
goto fM
eT:gb=t
goto eU
eV:cp=jC
goto eW
eX:jD=Fn35560(m,e+76,c,gc,cp+(t^-1))
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
goto eY
eZ:Fn33073(m,h,aM)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
goto D
ev:Fn33073(m,h,d)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
goto d
ep:if aN!=0{goto fQ
}
ge=cq
fR: *_i32(a,uint32(d)+84)=0
aO=ge
goto eq
fQ:jR= *_i32(a,uint32(aN))
jS= *_i32(a,uint32(jR)+4)
m.T0[jS].(func(*base.Module,int32))(m,aN)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
jU= *_i32(a,uint32(d)+80)
ge=jU
goto fR
er:jV= *_i32(a,uint32(aO))
jW= *_i32(a,uint32(jV)+4)
m.T0[jW].(func(*base.Module,int32))(m,aO)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
goto es
et:jY= *_i32(a,uint32(cr))
jZ= *_i32(a,uint32(jY)+4)
m.T0[jZ].(func(*base.Module,int32))(m,cr)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
goto eu
w:j8=int32(*_u8(a,uint32(j)+120))
gi=gg-1
if gi!=0{gg=gi
cs=cs+4
aS=gE+base.I64_extend_i32_u(base.B2i32(j8==0))
goto dP
}
goto f
dQ:Fn33068(m,gh,aS,l4)
a=m.M
j6=m.ExcPending
if j6!=0{goto a
}
j7= *_i32(a,uint32(l4))
if 0<j7{goto f
}
gE=aS
goto w
fS:kH=Fn35521(m,k)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
goto b
c5:km=2
*_u16(a,uint32(k)+4)=uint16(km)
goto c8
c6:gl=gk&31|aQ<<5
goto c7
I:ky= *_i32(a,uint32(l4))
if 0<ky{goto fS
}
if aP==0{goto fT
}
fU:kz=Fn35521(m,k)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
gw=aP+1
kB= *_i32(a,uint32(l2))
kC= *_i32(a,uint32(kB)+12)
kD=m.T0[kC].(func(*base.Module,int32)int32)(m,l2)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if gw<kD{aP=gw
goto c4
}
goto i
c9:A=gm
cv=cu+4
fV:gn=int32(*_u16(a,uint32(A)+8))
if gn&1!=0{goto fW
}
gp=int32(*_u16(a,uint32(g)+20))
if gp&1!=0{goto l
}
kq= *_i32(a,uint32(A)+12)
gq=base.I32_extend16_s(gn)
if gq<0{goto fX
}
cw=gq>>5
fY:kr= *_i32(a,uint32(g)+24)
cx=base.I32_extend16_s(gp)
if cx<0{goto fZ
}
gr=cx>>5
f0:if cw!=gr{goto l
}
gs=A+4
ks= *_i32(a,uint32(g)+32)
if cx&2!=0{goto f1
}
gt=ks
f2:kt= *_i32(a,uint32(gs)+16)
ku=int32(*_u16(a,uint32(gs)+4))
if ku&2!=0{goto f3
}
gu=kt
f4:kv=Fn37983(m,gu,gt,cw<<1)
a=m.M
if kv==0{goto I
}
l:gv= *_i32(a,uint32(cv))
if gv!=0{A=gv
cv=cv+4
goto fV
}
goto da
fW:kp=int32(*_u16(a,uint32(g)+20))
if kp&1==0{goto l
}
goto I
fX:cw=kq
goto fY
fZ:gr=kr
goto f0
f1:gt=g+22
goto f2
f3:gu=A+10
goto f4
fT: *_i32(a,uint32(l0)+124)=A
goto fU
}
func Fn33274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,f,g,h,c,i,j int32
var e,d int64
_=g
b=Fn32755(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
e=0
*_i64(a,uint32(b)+112)=e
*_i32(a,uint32(b))=25879640
*_i64(a,uint32(b)+120)=e
g=Fn34402(m,b+128,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
*_i64(a,uint32(b)+172)=d
*_i64(a,uint32(b)+164)=d
c=0
*_i32(a,uint32(b)+264)=c
*_u8(a,uint32(b)+262)=uint8(c)
*_u16(a,uint32(b)+260)=uint16(c)
i=2
*_u16(a,uint32(b)+200)=uint16(i)
*_i32(a,uint32(b)+196)=26254004
*_i64(a,uint32(b)+188)=d
*_u8(a,uint32(b)+184)=uint8(c)
*_i32(a,uint32(b)+180)=7
Fn33270(m,b,l1,c,l3,l4)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn33275(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,b,c,A,i,B,C,f,D,E,F,l,n,o,p,d int32
var G,H,I,J,K,L,N,O,g,q,P,Q,R,S,T,h int32
var U,j,V,W,X,e,Y,Z,aa,ab,ac,ad,r,ae,s,t int32
var af,ag,ah,ai,aj,ak,u,al,v,w,am,an,ao,ap,aq,ar int32
var x,as,at,au,av,aw,ax int32
var y,k int64
_,_,_=am,ao,av
z=m.G0
b=z-160
m.G0=b
c=Fn32755(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
y=0
*_i64(a,uint32(c)+112)=y
*_i32(a,uint32(c))=25879640
*_i64(a,uint32(c)+120)=y
i=Fn34402(m,c+128,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
*_i64(a,uint32(c)+172)=k
*_i64(a,uint32(c)+164)=k
C=2
*_u16(a,uint32(c)+200)=uint16(C)
*_i32(a,uint32(c)+196)=26254004
*_i64(a,uint32(c)+188)=k
f=0
*_u8(a,uint32(c)+184)=uint8(f)
*_i32(a,uint32(c)+180)=7
*_i32(a,uint32(c)+264)=f
*_u8(a,uint32(c)+262)=uint8(f)
*_u16(a,uint32(c)+260)=uint16(f)
D= *_i32(a,uint32(l3))
if f<D{goto d
}
if 4<=uint32(l1){goto i
}
E=int32(*_u8(a,uint32(i)+4))
switch E{case 0:o=9844351
goto e
case 1:goto j
case 2:goto k
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
d:m.G0=b+160
return c
i: *_i32(a,uint32(l3))=1
goto d
f:d=Fn35658(m,8865315,p,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l3))
if 0<H{goto g
}
I= *_i32(a,uint32(l1<<2)+uint32(_consts[398]))
if l3==0{goto l
}
J= *_i32(a,uint32(l3))
if J<=0{goto m
}
n:g=0
b:q=0
if l3==q{goto o
}
P= *_i32(a,uint32(l3))
if P<=0{goto p
}
q:h=0
c:Fn32067(m,c,g,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j=Fn35660(m,d,8591575,0,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l3))
if 0<W{goto r
}
s:e=Fn35660(m,j,I,0,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l3))
if 0<Z{goto t
}
ab=2
*_u16(a,uint32(b)+92)=uint16(ab)
*_i32(a,uint32(b)+88)=26254004
if e==0{goto u
}
ac= *_i32(a,uint32(e)+104)
ad= *_i32(a,uint32(e)+108)
r=base.B2i32(ac<ad-1)
v:if r!=0{goto h
}
w:Fn33270(m,c,b+88,0,b+16,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn35641(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn35641(m,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn35521(m,b+88)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g:Fn35641(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
e:p=o
goto f
j:o=i+19
goto e
k:F= *_i32(a,uint32(i)+28)
l= *_i32(a,uint32(F)+4)
if l!=0{goto x
}
n=9844351
y:p=n
goto f
x:n=l
goto y
l:g=0
goto b
m:if d==0{goto z
}
switch int32(1){case 0:goto A
case 1:goto B
default:}
*_i32(a,uint32(l3))=1
goto n
z: *_i32(a,uint32(l3))=1
g=0
goto b
B:N= *_i32(a,uint32(d)+12)
O= *_i32(a,uint32(N))
g=O
goto b
A:K= *_i32(a,uint32(d)+4)
L= *_i32(a,uint32(K))
g=L
goto b
o:h=0
goto c
p:if d==0{goto C
}
switch q{case 0:goto D
case 1:goto E
default:}
*_i32(a,uint32(l3))=1
goto q
C: *_i32(a,uint32(l3))=1
h=0
goto c
E:S= *_i32(a,uint32(d)+12)
T= *_i32(a,uint32(S))
h=T
goto c
D:Q= *_i32(a,uint32(d)+4)
R= *_i32(a,uint32(Q))
h=R
goto c
r:Fn35641(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto s
t:Fn35641(m,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto g
u:r=0
goto v
h:ae=2
*_u16(a,uint32(b)+20)=uint16(ae)
*_i32(a,uint32(b)+16)=26254004
s=0
*_i32(a,uint32(b)+156)=s
t=Fn35651(m,e,b+156,s,l3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+12)=t
ag= *_i32(a,uint32(l3))
if ag<=0{goto F
}
Fn35503(m,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
G:u=0
al= *_i32(a,uint32(b)+24)
v=int32(*_i16(a,uint32(b)+20))
if v<u{goto H
}
w=v>>5
I:am=Fn35560(m,b+88,b+16,u,w)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn35521(m,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if e==0{goto J
}
aq= *_i32(a,uint32(e)+104)
ar= *_i32(a,uint32(e)+108)
x=base.B2i32(aq<ar-1)
K:if x!=0{goto h
}
goto w
F: *_i32(a,uint32(b)+152)=t
ah= *_i32(a,uint32(b)+156)
Fn35513(m,b+16,1,b+152,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+8)=aj
goto G
H:w=al
goto I
J:x=0
goto K
}
func Fn33865(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,P,Q,R,b,S,v,g,T,w,U,V,W,n,x,X int32
var h,Y,Z,aa,ab,ac,ad,ae,af,ag,k,ah,y,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,z,A,au,o,av,p,B int32
var aw,ax,ay,az,aA,aB,C,aC,l,D,aD,aE,aF,aG,aH,E int32
var aI,q,F,aJ,aK,aL,aM,aN,G,aO,r,H,aP,aQ,aR,aS int32
var aT,i,j,aU,I,aV,aW,aX,aY,aZ,a0,J,a1,a2,a3,K int32
var a4,a5,s,L,a6,a7,a8,a9,ba,t,N,bb,bc,bd,be,bf int32
var u,O,bg,bh,bi,bj,bk,c,bl,f,bm,bn,bo,bp,d int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=V,Z,af,an,as,ay,aA,aG,aM,aS,aZ,a4,a9,be,bj
e=0
P=m.G0
Q=m.G4
if P-Q<65536{goto f
}
R=m.G0
b=R-176
m.G0=b
S= *_i32(a,uint32(l2))
if 0<S{d=e
goto c
}
switch l0{case 0:goto g
case 1,2,3,4,10,11,12,13,16:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
case 9:goto m
case 14:goto n
case 15:goto o
default:}
*_i32(a,uint32(l2))=16
d=e
c:m.G0=b+176
return d
f:base.Wasm_trap_unreachable()
for{}
d:bm= *_i32(a,uint32(l2))
if bm<=0{goto p
}
bn= *_i32(a,uint32(f))
bo= *_i32(a,uint32(bn)+4)
m.T0[bo].(func(*base.Module,int32))(m,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
d=e
goto c
e:bl= *_i32(a,uint32(l2))
if 0<bl{d=e
goto c
}
*_i32(a,uint32(l2))=7
d=e
goto c
b:if c!=0{f=c
goto d
}
goto e
h:u=0
O=Fn34401(m,b+104,l1,u,u,u)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn32779(m,O,l0,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn34397(m,O)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=bh
goto b
o:t=0
N=Fn34401(m,b+104,l1,t,t,t)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn31798(m,N,1,l2)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn34397(m,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=bc
goto b
n:s=0
L=Fn34401(m,b+104,l1,s,s,s)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn31798(m,L,0,l2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn34397(m,L)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=a7
goto b
l:i=0
*_i32(a,uint32(b)+40)=i
j=Fn34401(m,b+104,l1,i,i,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
I=0
aV=Fn34420(m,j,8557619,I,I,b+40)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 0<aV{goto q
}
J=Fn34278(m,268)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if J!=0{goto r
}
K=i
s:a4=Fn34397(m,j)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=K
goto b
k:G=Fn34278(m,268)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if G==0{goto e
}
r=0
H=Fn34401(m,b+104,l1,r,r,r)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn33275(m,G,2,H,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn34397(m,H)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=aQ
goto d
j:E=Fn34278(m,268)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if E==0{goto e
}
q=0
F=Fn34401(m,b+104,l1,q,q,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn33275(m,E,1,F,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn34397(m,F)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f=aK
goto d
i:C=Fn34278(m,268)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if C==0{goto e
}
l=0
D=Fn34401(m,b+104,l1,l,l,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn33275(m,C,l,D,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn34397(m,D)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=aE
goto d
m:z=0
A=Fn35508(m,b+40,z,z)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
o=Fn34278(m,268)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if o!=0{goto t
}
u:aA=Fn35521(m,A)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=o
goto b
g:v=0
g=Fn35508(m,b+40,v,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
w=Fn34278(m,2436)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w==0{goto v
}
n=0
x=Fn34401(m,b+4,l1,n,n,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
h=Fn31889(m,w,x,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn34397(m,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l2))
if 0<ab{goto w
}
k=Fn34278(m,116)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if k!=0{goto x
}
ap= *_i32(a,uint32(h))
aq= *_i32(a,uint32(ap)+4)
m.T0[aq].(func(*base.Module,int32))(m,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn35521(m,g)
a=m.M
at=m.ExcPending
if at==0{c=k
goto b
}
a:return 0
v: *_i32(a,uint32(l2))=7
V=Fn35521(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=e
goto c
w:ac= *_i32(a,uint32(h))
ad= *_i32(a,uint32(ac)+4)
m.T0[ad].(func(*base.Module,int32))(m,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=e
goto c
x:y=Fn31907(m,k,h,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l2))
if aj<=0{goto y
}
z:an=Fn35521(m,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=k
goto b
y:ak= *_i32(a,uint32(y)+112)
Fn32666(m,g,ak+8,1,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn31908(m,y,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
t:p=0
B=Fn34401(m,b+4,l1,p,p,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn33274(m,o,A,B,b+104,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn34397(m,B)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto u
q:aX=Fn32779(m,j,1,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn34397(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=aX
goto b
r:a2=Fn33275(m,J,3,j,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
K=a2
goto s
p:d=f
goto c
}
func Fn35000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,t,c,u,v,d,w,x,y,b,z,A,g int32
var B,C,D,i,e,E,F,h,G,j,H,I,J,K,f,k int32
var L,l,n,o,N int32
var O,P,Q int64
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
if l1==0{goto d
}
s= *_i32(a,uint32(l1))
if s<=0{goto e
}
n=0
f:o=n
g:N=m.G0
m.G0=N+32
return o
c:base.Wasm_trap_unreachable()
for{}
d:o=0
goto g
e:t=m.G0
c=t-256
m.G0=c
u= *(*int32)(unsafe.Add(a,_consts[399]))
*_i32(a,uint32(c)+24)=u
O= *(*int64)(unsafe.Add(a,_consts[400]))
*_i64(a,uint32(c)+16)=O
P= *(*int64)(unsafe.Add(a,_consts[401]))
*_i64(a,uint32(c)+8)=P
Q= *(*int64)(unsafe.Add(a,_consts[402]))
*_i64(a,uint32(c))=Q
v= *_i32(a,uint32(l1))
if v<=0{goto h
}
i:l=0
j:m.G0=c+256
n=l
goto f
h:d=Fn35033(m,l0,c+32,c,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
if 0<x{goto k
}
b=Fn34278(m,260)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto l
}
g=0
base.MemoryFill(m,b,g,int32(260))
*_i32(a,uint32(b)+24)=d
*_u8(a,uint32(b)+33)=uint8(g)
B= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+28)=B
C=int32(*_u8(a,uint32(c)+8))
if C==g{goto m
}
n:G= *_i32(a,uint32(d)+20)
j= *_i32(a,uint32(G)+12)
if j==0{f=b
goto b
}
m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,c,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
if I<=0{f=b
goto b
}
J=int32(*_u8(a,uint32(c)+8))
if J!=0{f=b
goto b
}
Fn35002(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o:f=0
b:k=f
p:L= *_i32(a,uint32(l1))
if L<=0{l=k
goto j
}
goto i
a:return 0
k:Fn35031(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=0
goto p
l: *_i32(a,uint32(l1))=7
Fn35031(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto o
m: *_i32(a,uint32(b)+4)=22692
*_i32(a,uint32(b)+180)= -1
*_i32(a,uint32(b))=22693
D= *_i32(a,uint32(d)+24)
*_i32(a,uint32(b)+44)=D
i=b+108
*_i32(a,uint32(b)+20)=i
e= *_i32(a,uint32(d)+12)
E=int32(*_u8(a,uint32(e)+71))
*_u8(a,uint32(b)+60)=uint8(E)
F=int32(*_u8(a,uint32(e)+80))
*_u8(a,uint32(b)+66)=uint8(F)
h=int32(*_i8(a,uint32(e)+76))
*_u8(a,uint32(b)+61)=uint8(h)
if h!=0{goto q
}
r: *_i32(a,uint32(b)+256)=1
goto n
q:base.MemoryCopy(m,i,e+72,h)
goto r
}
func Fn35033(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,a3,b,a4,a5,ae,af,ag,e,c,ah,s,B,a6,ai,a7 int32
var aj,a8,a9,ba,bb,bc,bd,be,bf,ak,bg,f,w,i,bh,bi int32
var bj,bk,C,al,am,bl,bm,D,an,bn,bo,bp,p,ao,ap,aq int32
var bq,br,E,bs,ar,F,bt,bu,bv,as,G,H,at,I,bw,bx int32
var by,bz,bA,x,bB,bC,J,au,av,bD,bE,K,aw,bF,bG,bH int32
var q,ax,ay,az,bI,bJ,L,bK,aA,N,bL,bM,bN,aB,O,P int32
var aC,Q,bO,aD,bP,bQ,aE,bR,g,t,aF,aG,aH,R,bS,S int32
var aI,aJ,aK,aL,aM,aN,T,j,aO,u,k,aP,aQ,bT,U,V int32
var bU,aR,W,r,y,X,aS,Y,bV,aT,bW,Z,aa,h,l,n int32
var aU,aV,z,bX,aW,v,aX,aY,bY,aZ,bZ,b0,ab,ac,a0,A int32
var b1,b2,b3,b4,a1,b5,a2,o int32
var ad int64
d=0
a3=m.G0
b=a3-336
m.G0=b
*_i32(a,uint32(b)+16)=d
a4=1
*_u8(a,uint32(b)+15)=uint8(a4)
a5= *_i32(a,uint32(l3))
if d<a5{o=d
goto c
}
if l1==0{goto u
}
ae=l1+60
if l2!=0{e=l1
c=l2
ah=ae
goto v
}
af=l1
ag=ae
w:ad=0
*_i64(a,uint32(b)+40)=ad
*_i64(a,uint32(b)+32)=ad
*_i64(a,uint32(b)+24)=ad
*_i32(a,uint32(b)+20)=28
e=af
c=b+20
ah=ag
v:s=0
*_u8(a,uint32(e)+60)=uint8(s)
*_u8(a,uint32(e))=uint8(s)
*_i32(a,uint32(e)+220)=s
*_i32(a,uint32(c)+24)=ah
*_i32(a,uint32(c)+20)=l0
*_i32(a,uint32(c)+12)=s
if l0==s{goto x
}
aj=int32(*_u8(a,uint32(l0)))
if aj!=117{goto y
}
ba=int32(*_u8(a,uint32(l0)+1))
if ba!=116{goto a
}
bb=int32(*_u8(a,uint32(l0)+2))
if bb!=102{goto a
}
z:bc=int32(*_u8(a,uint32(l0)+3))
switch bc-45{case 0:goto A
default:case 11:goto B
}
a:Fn35035(m,l0,e,c,l3)
a=m.M
ak=0
bg= *_i32(a,uint32(l3))
if ak<bg{o=ak
goto c
}
f= *_i32(a,uint32(c)+20)
w=b+15
i=b+16
bh=Fn35060(m,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto e
}
if bh==0{g=d
goto b
}
if f==0{goto C
}
bj=int32(*_u8(a,uint32(f)))
if bj==0{g=d
goto b
}
bk=m.G0
C=bk+ -64
m.G0=C
al= *(*int32)(unsafe.Add(a,_consts[403]))
am=int32(*_u16(a,uint32(al)))
if am!=0{goto D
}
D=f
E:an= *(*int32)(unsafe.Add(a,_consts[404]))
bn= *(*int32)(unsafe.Add(a,_consts[405]))
bo= *(*int32)(unsafe.Add(a,_consts[406]))
bp= *(*int32)(unsafe.Add(a,_consts[407]))
p=int32(uint32(an)>>1)
ao=an
ap=0
F:aq=int32(*_u16(a,uint32(bo+p<<1)))
if am==0{goto G
}
br=Fn37990(m,D,bp+aq<<1)
a=m.M
E=br
H:if E<0{G=p
H=ap
goto h
}
if E!=0{G=ao
H=p
goto h
}
bs= *(*int32)(unsafe.Add(a,_consts[408]))
ar=bs+p<<1
F=int32(*_i16(a,uint32(ar)))
if F<0{goto I
}
J:if w!=0{goto K
}
as=F
L:I=as&4095
M:m.G0=C- -64
bw= *(*int32)(unsafe.Add(a,_consts[409]))
if uint32(bw)<=uint32(I){goto N
}
aD=I
O:bP= *(*int32)(unsafe.Add(a,_consts[405]))
bQ= *(*int32)(unsafe.Add(a,_consts[410]))
aE=1
bR=int32(*_u16(a,uint32(bQ+aD<<(uint(aE)%32))))
g=bP+bR<<(uint(aE)%32)
b:t=g
P: *_i32(a,uint32(c)+20)=t
aF= *_i32(a,uint32(b)+16)
aG=0
if t!=0{goto Q
}
aH=aG
R:if aH==0{goto S
}
if aF!= -122{R=t
goto i
}
*_i32(a,uint32(l3))= -122
R=t
i:bS=int32(*_u8(a,uint32(b)+15))
S=R
aI=bS
aJ=0
T:if aI&255==0{goto j
}
if e==S{goto j
}
Fn35035(m,S,e,c,l3)
a=m.M
j:if l0==0{A=aJ
goto k
}
aK=b+272
aL= *_i32(a,uint32(c)+20)
aM=0
aN=int32(*_u8(a,uint32(aL)))
if aN==aM{z=aK
goto f
}
T=aL
j=aN
aO=aM
u=aK
U:k=T+1
if base.I32_extend8_s(j)<0{goto l
}
aP=1
aQ=int32(*_u8(a,uint32(j&255)+uint32(_consts[411])))
switch aQ{case 0:goto l
case 1:goto V
case 2:h=k
l=j
n=aP
goto d
default:}
h=k
l=aQ
n=0
d: *_u8(a,uint32(u))=uint8(l)
aU=u+1
aV=int32(*_u8(a,uint32(h)))
if aV!=0{T=h
j=aV
aO=n
u=aU
goto U
}
z=aU
f:bX=0
*_u8(a,uint32(z))=uint8(bX)
aW=34
v=17
aX=0
W:aY=v<<3
bY= *_i32(a,uint32(aY)+uint32(_consts[412]))
aZ=Fn37990(m,b+272,bY)
a=m.M
if aZ<0{ab=v
ac=aX
goto m
}
if aZ!=0{ab=aW
ac=v
goto m
}
bZ= *_i32(a,uint32(aY)+uint32(_consts[413]))
b0= *_i32(a,uint32(bZ<<2)+uint32(_consts[414]))
A=b0
k:if A!=0{o=A
goto c
}
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+4)=1
Fn35368(m,28251048)
a=m.M
b1=m.ExcPending
if b1!=0{goto e
}
b2=Fn35027(m,c,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto e
}
b4= *(*int32)(unsafe.Add(a,_consts[415]))
Fn37808(m,b4)
a=m.M
a1=0
b5= *_i32(a,uint32(l3))
if b5<=a1{goto X
}
a2=a1
Y:o=a2
c:m.G0=b+336
return o
u:if l2!=0{*_i32(a,uint32(l3))=5
o=d
goto c
}
af=b+48
ag=b+108
goto w
x:B=Fn35034(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto e
}
*_i32(a,uint32(c)+20)=B
if B==0{goto Z
}
ai=int32(*(*uint8)(unsafe.Add(a,_consts[416])))
*_u8(a,uint32(b)+15)=uint8(ai)
a7= *(*int32)(unsafe.Add(a,_consts[417]))
S=B
aI=ai
aJ=a7
goto T
e:return 0
Z: *_i32(a,uint32(l3))=2
o=0
goto c
y:if aj!=85{goto a
}
a8=int32(*_u8(a,uint32(l0)+1))
if a8!=84{goto a
}
a9=int32(*_u8(a,uint32(l0)+2))
if a9==70{goto z
}
goto a
n: *_i32(a,uint32(c)+20)=9370927
o=26238876
goto c
B:bf=int32(*_u8(a,uint32(l0)+4))
if bf!=0{goto a
}
goto n
A:bd=int32(*_u8(a,uint32(l0)+4))
if bd!=56{goto a
}
be=int32(*_u8(a,uint32(l0)+5))
if be!=0{goto a
}
goto n
C: *_i32(a,uint32(i))=1
t=0
goto P
o:I= -1
goto M
D:bl=Fn37997(m,f)
a=m.M
if!(60<=uint32(bl)){bm=Fn35058(m,C,f)
a=m.M
D=bm
goto E
}
*_i32(a,uint32(i))=15
goto o
G:bq=Fn35059(m,D,bn+aq<<1)
a=m.M
E=bq
goto H
h:at=int32(uint32(G+H)>>1)
if p!=at{p=at
ao=G
ap=H
goto F
}
goto o
I: *_i32(a,uint32(i))= -122
goto J
K:bt=int32(*_u8(a,uint32(al)+2))
bu=base.B2i32(bt==0)|int32(uint32(F&16384)>>14)
*_u8(a,uint32(w))=uint8(bu)
bv=int32(*_u16(a,uint32(ar)))
as=bv
goto L
N:bx=int32(*_u8(a,uint32(f)))
if bx!=120{g=d
goto b
}
by=int32(*_u8(a,uint32(f)+1))
if by!=45{g=d
goto b
}
bz=Fn35060(m,i)
a=m.M
bA=m.ExcPending
if bA!=0{goto e
}
if bz==0{g=d
goto b
}
x=f+2
bB=int32(*_u8(a,uint32(x)))
if bB==0{g=d
goto b
}
bC=m.G0
J=bC+ -64
m.G0=J
au= *(*int32)(unsafe.Add(a,_consts[403]))
av=int32(*_u16(a,uint32(au)))
if av!=0{goto aa
}
K=x
ab:aw= *(*int32)(unsafe.Add(a,_consts[404]))
bF= *(*int32)(unsafe.Add(a,_consts[405]))
bG= *(*int32)(unsafe.Add(a,_consts[406]))
bH= *(*int32)(unsafe.Add(a,_consts[407]))
q=int32(uint32(aw)>>1)
ax=aw
ay=0
ac:az=int32(*_u16(a,uint32(bG+q<<1)))
if av==0{goto ad
}
bJ=Fn37990(m,K,bH+az<<1)
a=m.M
L=bJ
ae:if L<0{O=q
P=ay
goto p
}
if L!=0{O=ax
P=q
goto p
}
bK= *(*int32)(unsafe.Add(a,_consts[408]))
aA=bK+q<<1
N=int32(*_i16(a,uint32(aA)))
if N<0{goto af
}
ag:if w!=0{goto ah
}
aB=N
ai:Q=aB&4095
aj:m.G0=J- -64
bO= *(*int32)(unsafe.Add(a,_consts[409]))
if uint32(bO)<=uint32(Q){g=d
goto b
}
aD=Q
goto O
q:Q= -1
goto aj
aa:bD=Fn37997(m,x)
a=m.M
if!(60<=uint32(bD)){bE=Fn35058(m,J,x)
a=m.M
K=bE
goto ab
}
*_i32(a,uint32(i))=15
goto q
ad:bI=Fn35059(m,K,bF+az<<1)
a=m.M
L=bI
goto ae
p:aC=int32(uint32(O+P)>>1)
if q!=aC{q=aC
ax=O
ay=P
goto ac
}
goto q
af: *_i32(a,uint32(i))= -122
goto ag
ah:bL=int32(*_u8(a,uint32(au)+2))
bM=base.B2i32(bL==0)|int32(uint32(N&16384)>>14)
*_u8(a,uint32(w))=uint8(bM)
bN=int32(*_u16(a,uint32(aA)))
aB=bN
goto ai
Q:aH=base.B2i32(aF<=aG)
goto R
S: *_i32(a,uint32(c)+20)=e
R=e
goto i
g:h=r
l=y
n=aa
goto d
ak:aa=1
goto g
r:if W&255==0{z=u
goto f
}
r=T+2
y=W
al:if base.I32_extend8_s(y)<0{goto s
}
X=0
aS=int32(*_u8(a,uint32(y&255)+uint32(_consts[411])))
switch aS{case 0:goto s
case 1:goto am
case 2:goto ak
default:h=r
l=aS
n=X
goto d
}
V:if aO&255!=0{h=k
l=j
n=aP
goto d
}
U=0
V=int32(*_i8(a,uint32(k)))
if V<U{h=k
l=j
n=U
goto d
}
bU=int32(*_u8(a,uint32(V)+uint32(_consts[411])))
aR=1
if uint32(aR)<uint32((bU-aR)&255){h=k
l=j
n=U
goto d
}
W=V
goto r
l:bT=int32(*_u8(a,uint32(k)))
W=bT
goto r
an:z=u
goto f
t:if Z&255!=0{r=r+1
y=Z
goto al
}
goto an
s:bW=int32(*_u8(a,uint32(r)))
Z=bW
goto t
am:Y=int32(*_i8(a,uint32(r)))
if Y<0{aa=X
goto g
}
bV=int32(*_u8(a,uint32(Y)+uint32(_consts[411])))
aT=1
if uint32((bV-aT)&255)<=uint32(aT){Z=Y
goto t
}
aa=X
goto g
ao:A=0
goto k
m:a0=int32(uint32(ab+ac)>>1)
if v!=a0{aW=ab
v=a0
aX=ac
goto W
}
goto ao
X:a2=b2
goto Y
}
func Fn35034(m*base.Module)int32{a:=m.M
var aN,bY,e,bZ,aO,b0,aP,z,b1,b2,aQ,aR,b3,X,d,b4 int32
var b5,G,Y,aS,aT,aU,Z,aV,aW,aX,aa,aY,aZ,a0,a1,ab int32
var a2,f,g,o,A,b6,ac,H,I,ad,a3,ae,a4,a5,af,J int32
var K,ag,a6,a7,a8,ah,L,ai,a9,aj,ba,bb,ak,h,p,b7 int32
var bc,bd,be,b8,q,N,B,al,bf,bg,bh,am,bi,bj,bk,an int32
var bl,bm,bn,ao,bo,i,j,r,C,b9,ap,O,P,aq,bp,ar int32
var bq,br,as,Q,R,at,bs,bt,bu,au,S,av,bv,aw,bw,bx int32
var ax,k,s,by,bz,bA,ca,ay,cb,cc,cd,ce,T,l,cf,cg int32
var bB,ch,D,ci,cj,ck,bC,c,x,bD,cl,b,cm,az,bE,bF int32
var cn,aA,U,co,cp,aB,aC,bG,bH,aD,t,bI,E,u,bJ,bK int32
var cq,aE,aF,cr,bL,aG,y,V,aH,bM,aI,cs,bN,ct,aJ,aK int32
var n,v,w,bO,bP,W,cu,bQ,F,bR,bS,cv,bT,cw,cx,aL int32
var aM,bU,bV,cy,cz,cA,cB,cC,bW,bX int32
var cD,cE,cF,cG int64
aN=0
bY=m.G0
e=bY-16
m.G0=e
Fn35368(m,28251048)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[418]))
b0= *(*int32)(unsafe.Add(a,_consts[415]))
Fn37808(m,b0)
a=m.M
if aO==0{goto w
}
bW=aO
x:m.G0=e+16
return bW
a:return 0
w:aP=0
*_i32(a,uint32(e)+12)=aP
z=9272072
Fn35368(m,aP)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[419]))
if b2==0{goto y
}
z:ce= *(*int32)(unsafe.Add(a,_consts[420]))
Fn37808(m,ce)
a=m.M
T= *(*int32)(unsafe.Add(a,_consts[419]))
if T==0{c=z
x=aN
goto e
}
l=Fn35000(m,T,e+12)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(e)+12)
if 0<cg{D=T
goto j
}
if l==0{D=T
goto j
}
bB=Fn35008(m,l,e+12)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if bB==0{c=z
x=l
goto e
}
D=bB
j:ci=int32(*_u8(a,uint32(D)))
if ci==0{c=z
x=l
goto e
}
cj= *_i32(a,uint32(e)+12)
if 0<cj{c=z
x=l
goto e
}
if l==0{c=z
x=l
goto e
}
ck=Fn37997(m,D)
a=m.M
if 60<uint32(ck){goto A
}
bC=D
B:c=bC
x=l
e:bD=e+12
cl=m.G0
b=cl-320
m.G0=b
cm= *(*int32)(unsafe.Add(a,_consts[399]))
*_i32(a,uint32(b)+24)=cm
cE= *(*int64)(unsafe.Add(a,_consts[400]))
*_i64(a,uint32(b)+16)=cE
cF= *(*int64)(unsafe.Add(a,_consts[401]))
*_i64(a,uint32(b)+8)=cF
cG= *(*int64)(unsafe.Add(a,_consts[402]))
*_i64(a,uint32(b))=cG
az=Fn37997(m,c)
a=m.M
bE=44
bF=Fn37989(m,c,bE)
a=m.M
cn=int32(*_u8(a,uint32(bF)))
if cn==bE{goto C
}
aA=0
D: *_i32(a,uint32(b)+20)=c
if aA!=0{goto E
}
aB=c
F:aC=0
bG=b+256
bH=int32(*_u8(a,uint32(aB)))
if bH==aC{W=bG
goto h
}
aD=aB
t=bH
bI=aC
E=bG
G:u=aD+1
if base.I32_extend8_s(t)<0{goto k
}
bJ=1
bK=int32(*_u8(a,uint32(t&255)+uint32(_consts[411])))
switch bK{case 0:goto k
case 1:goto H
case 2:n=u
v=t
w=bJ
goto b
default:}
n=u
v=bK
w=0
b: *_u8(a,uint32(E))=uint8(v)
bO=E+1
bP=int32(*_u8(a,uint32(n)))
if bP!=0{aD=n
t=bP
bI=w
E=bO
goto G
}
W=bO
h:cu=0
*_u8(a,uint32(W))=uint8(cu)
bQ=34
F=17
bR=aN
I:bS=F<<3
cv= *_i32(a,uint32(bS)+uint32(_consts[412]))
bT=Fn37990(m,b+256,cv)
a=m.M
if bT<0{aL=F
aM=bR
goto l
}
if bT!=0{aL=bQ
aM=F
goto l
}
cw= *_i32(a,uint32(bS)+uint32(_consts[413]))
cx= *_i32(a,uint32(cw<<2)+uint32(_consts[414]))
bV=cx
J:Fn35368(m,28251048)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[416]))=uint8(base.B2i32(aA!=aC))
*(*int32)(unsafe.Add(a,_consts[417]))=bV
if az!=0{goto K
}
L: *(*int32)(unsafe.Add(a,_consts[418]))=28250976
cz=0
*_u8(a,uint32(az)+uint32(_consts[421]))=uint8(cz)
Fn34999(m,21,22707)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *(*int32)(unsafe.Add(a,_consts[415]))
Fn37808(m,cB)
a=m.M
M:m.G0=b+320
Fn35002(m,x)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
bW=c
goto x
y:aQ= *(*int32)(unsafe.Add(a,_consts[422]))
if aQ==0{goto N
}
X=aQ
O:base.MemoryFill(m,int32(28250144),int32(0),int32(100))
d=Fn14221(m,14)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if d==0{goto m
}
b5=int32(*_u8(a,uint32(d)))
if b5==0{goto m
}
G=28250144
Y=100
if(G^d)&3!=0{goto P
}
if d&3==0{goto Q
}
aS=int32(*_u8(a,uint32(d)))
*(*uint8)(unsafe.Add(a,_consts[423]))=uint8(aS)
if aS==0{goto R
}
aT=28250145
aU=99
Z=d+1
if Z&3==0{goto S
}
aV=int32(*_u8(a,uint32(Z)))
*(*uint8)(unsafe.Add(a,_consts[424]))=uint8(aV)
if aV==0{h=aU
p=aT
goto c
}
aW=28250146
aX=98
aa=d+2
if aa&3==0{goto T
}
aY=int32(*_u8(a,uint32(aa)))
*(*uint8)(unsafe.Add(a,_consts[425]))=uint8(aY)
if aY==0{h=aX
p=aW
goto c
}
aZ=3
a0=28250147
a1=97
ab=d+aZ
if ab&aZ==0{goto U
}
a2=int32(*_u8(a,uint32(ab)))
*(*uint8)(unsafe.Add(a,_consts[426]))=uint8(a2)
if a2==0{h=a1
p=a0
goto c
}
f=96
g=28250148
o=d+4
A=1
f:if A==0{ak=g
goto n
}
b6=int32(*_u8(a,uint32(o)))
if b6==0{goto V
}
if uint32(f)<4{J=f
K=g
ag=o
goto o
}
ac=f
H=g
I=o
W:ad= *_i32(a,uint32(I))
a3= -2139062144
if(16843008-ad|ad)&a3!=a3{a6=ac
a7=H
a8=I
goto X
}
*_i32(a,uint32(H))=ad
ae=4
a4=H+ae
a5=I+ae
af=ac-ae
if 3<uint32(af){ac=af
H=a4
I=a5
goto W
}
J=af
K=a4
ag=a5
o:if J==0{ak=K
goto n
}
a6=J
a7=K
a8=ag
X:ah=a6
L=a7
ai=a8
Y:a9=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(L))=uint8(a9)
if a9==0{goto Z
}
aj=1
ba=L+aj
bb=ah-aj
if bb!=0{ah=bb
L=ba
ai=ai+aj
goto Y
}
ak=ba
n:h=0
p=ak
c:if h!=0{goto aa
}
ab:b7=0
*(*uint8)(unsafe.Add(a,_consts[427]))=uint8(b7)
p: *(*int32)(unsafe.Add(a,_consts[419]))=28250144
goto z
N:aR=Fn34600(m,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[422]))=aR
X=aR
goto O
m:bc=0
base.MemoryFill(m,int32(28250144),bc,int32(100))
if X==bc{goto q
}
bd=46
be=Fn37989(m,X,bd)
a=m.M
b8=int32(*_u8(a,uint32(be)))
if b8==bd{goto ac
}
q=0
ad:if q==0{goto q
}
N=28250144
B=q+1
al=100
if(N^B)&3!=0{goto ae
}
if B&3==0{goto af
}
bf=int32(*_u8(a,uint32(B)))
*(*uint8)(unsafe.Add(a,_consts[423]))=uint8(bf)
if bf==0{goto ag
}
bg=28250145
bh=99
am=q+2
if am&3==0{goto ah
}
bi=int32(*_u8(a,uint32(am)))
*(*uint8)(unsafe.Add(a,_consts[424]))=uint8(bi)
if bi==0{k=bh
s=bg
goto d
}
bj=28250146
bk=98
bX=3
an=q+bX
if an&bX==0{goto ai
}
bl=int32(*_u8(a,uint32(an)))
*(*uint8)(unsafe.Add(a,_consts[425]))=uint8(bl)
if bl==0{k=bk
s=bj
goto d
}
bm=28250147
bn=97
ao=q+4
if ao&3==0{goto aj
}
bo=int32(*_u8(a,uint32(ao)))
*(*uint8)(unsafe.Add(a,_consts[426]))=uint8(bo)
if bo==0{k=bn
s=bm
goto d
}
i=96
j=28250148
r=q+5
C=1
g:if C==0{ax=j
goto r
}
b9=int32(*_u8(a,uint32(r)))
if b9==0{goto ak
}
if uint32(i)<4{Q=i
R=j
at=r
goto s
}
ap=i
O=j
P=r
al:aq= *_i32(a,uint32(P))
bp= -2139062144
if(16843008-aq|aq)&bp!=bp{bs=ap
bt=O
bu=P
goto am
}
*_i32(a,uint32(O))=aq
ar=4
bq=O+ar
br=P+ar
as=ap-ar
if 3<uint32(as){ap=as
O=bq
P=br
goto al
}
Q=as
R=bq
at=br
s:if Q==0{ax=R
goto r
}
bs=Q
bt=R
bu=at
am:au=bs
S=bt
av=bu
an:bv=int32(*_u8(a,uint32(av)))
*_u8(a,uint32(S))=uint8(bv)
if bv==0{goto ao
}
aw=1
bw=S+aw
bx=au-aw
if bx!=0{au=bx
S=bw
av=av+aw
goto an
}
ax=bw
r:k=0
s=ax
d:if k!=0{goto ap
}
aq:by=0
*(*uint8)(unsafe.Add(a,_consts[427]))=uint8(by)
bz=64
bA=Fn37989(m,28250144,bz)
a=m.M
ca=int32(*_u8(a,uint32(bA)))
if ca==bz{goto ar
}
ay=by
as:if ay!=0{goto at
}
au:cc=int32(*(*uint8)(unsafe.Add(a,_consts[423])))
if cc!=0{goto p
}
q:cd=int32(*(*uint8)(unsafe.Add(a,_consts[428])))
*(*uint8)(unsafe.Add(a,_consts[429]))=uint8(cd)
cD= *(*int64)(unsafe.Add(a,_consts[430]))
*(*int64)(unsafe.Add(a,_consts[423]))=cD
goto p
P:J=Y
K=G
ag=d
goto o
Q:f=Y
g=G
o=d
A=1
goto f
R:h=Y
p=G
goto c
S:f=aU
g=aT
o=Z
A=1
goto f
T:f=aX
g=aW
o=aa
A=1
goto f
U:f=a1
g=a0
o=ab
A=1
goto f
V:h=f
p=g
goto c
Z:h=ah
p=L
goto c
aa:base.MemoryFill(m,p,int32(0),h)
goto ab
ac:q=be
goto ad
ae:Q=al
R=N
at=B
goto s
af:i=al
j=N
r=B
C=1
goto g
ag:k=al
s=N
goto d
ah:i=bh
j=bg
r=am
C=1
goto g
ai:i=bk
j=bj
r=an
C=1
goto g
aj:i=bn
j=bm
r=ao
C=1
goto g
ak:k=i
s=j
goto d
ao:k=au
s=S
goto d
ap:base.MemoryFill(m,s,int32(0),k)
goto aq
ar:ay=bA
goto as
at:cb=0
*_u8(a,uint32(ay))=uint8(cb)
goto au
A:bC=9272072
goto B
C:aA=bF
goto D
E:U=0
*_i32(a,uint32(b)+252)=U
*_u8(a,uint32(b)+92)=uint8(U)
*_u8(a,uint32(b)+32)=uint8(U)
Fn35035(m,c,b+32,b,bD)
a=m.M
co= *_i32(a,uint32(bD))
if U<co{goto M
}
cp= *_i32(a,uint32(b)+20)
aB=cp
goto F
i:n=y
v=V
w=aK
goto b
av:aK=1
goto i
t:if aG&255==0{W=E
goto h
}
y=aD+2
V=aG
aw:if base.I32_extend8_s(V)<0{goto u
}
aH=0
bM=int32(*_u8(a,uint32(V&255)+uint32(_consts[411])))
switch bM{case 0:goto u
case 1:goto ax
case 2:goto av
default:n=y
v=bM
w=aH
goto b
}
H:if bI&255!=0{n=u
v=t
w=bJ
goto b
}
aE=0
aF=int32(*_i8(a,uint32(u)))
if aF<aE{n=u
v=t
w=aE
goto b
}
cr=int32(*_u8(a,uint32(aF)+uint32(_consts[411])))
bL=1
if uint32(bL)<uint32((cr-bL)&255){n=u
v=t
w=aE
goto b
}
aG=aF
goto t
k:cq=int32(*_u8(a,uint32(u)))
aG=cq
goto t
ay:W=E
goto h
v:if aJ&255!=0{y=y+1
V=aJ
goto aw
}
goto ay
u:ct=int32(*_u8(a,uint32(y)))
aJ=ct
goto v
ax:aI=int32(*_i8(a,uint32(y)))
if aI<0{aK=aH
goto i
}
cs=int32(*_u8(a,uint32(aI)+uint32(_consts[411])))
bN=1
if uint32((cs-bN)&255)<=uint32(bN){aJ=aI
goto v
}
aK=aH
goto i
az:bV=0
goto J
l:bU=int32(uint32(aL+aM)>>1)
if F!=bU{bQ=aL
F=bU
bR=aM
goto I
}
goto az
K:base.MemoryCopy(m,int32(28250976),c,az)
goto L
}
func Fn35580(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=2
*_u16(a,uint32(l0)+4)=uint16(b)
*_i32(a,uint32(l0))=26254004
if l1!=0{goto a
}
b:return l0
a:c=Fn37997(m,l1)
a=m.M
Fn35581(m,l0,l1,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn35581(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var G,b,H,f,d,I,p,J,K,L,N,O,P,Q,R,S int32
var q,T,U,r,V,s,W,X,Y,t,Z,e,aa,ab,ac,c int32
var u,ad,v,h,i,ae,af,w,ag,j,x,g,ah,y,ai,z int32
var aj,A,ak,k,l,n,al,am,B,C,D,E,an,ao,ap,aq int32
var ar,as,at,au,av,aw,F,ax,o,ay int32
var az int64
G=m.G0
b=G-32
m.G0=b
if l2< -1{goto c
}
if l1==0{goto c
}
if l2==0{goto c
}
if l2== -1{goto f
}
f=l2
g: *_i32(a,uint32(b)+28)=0
d=Fn35034(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=int32(*_u8(a,uint32(d)))
if p!=117{goto h
}
L=int32(*_u8(a,uint32(d)+1))
if L!=116{goto b
}
N=int32(*_u8(a,uint32(d)+2))
if N!=102{goto b
}
i:O=int32(*_u8(a,uint32(d)+3))
switch O-45{case 0:goto j
default:case 11:goto k
}
b:q=b+28
T= *(*int32)(unsafe.Add(a,_consts[431]))
if T!=0{goto l
}
m:s=Fn35000(m,0,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(q))
if 0<X{goto n
}
t=s
o:e=t
p:aa= *_i32(a,uint32(b)+28)
if 0<aa{goto q
}
ac=m.G0
c=ac-16
m.G0=c
u=b+28
ad= *_i32(a,uint32(u))
if 0<ad{goto d
}
*_i32(a,uint32(c)+12)=l1
v=29
if f<=v{goto r
}
h=int32(uint32(f)>>2)+f
s:i=0
ae=Fn35509(m,l0,h,h,i,i,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto t
}
u:Fn35503(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d:m.G0=c+16
aq= *_i32(a,uint32(b)+28)
if 0<aq{goto v
}
w:as= *(*int32)(unsafe.Add(a,_consts[431]))
if as==0{goto x
}
o=e
y:if o!=0{goto z
}
c:m.G0=b+32
return
f:H=Fn37997(m,l1)
a=m.M
f=H
goto g
a:return
h:if p!=85{goto b
}
J=int32(*_u8(a,uint32(d)+1))
if J!=84{goto b
}
K=int32(*_u8(a,uint32(d)+2))
if K==70{goto i
}
goto b
e: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=l1
az= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+8)=az
Fn35524(m,l0,b+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
k:R=int32(*_u8(a,uint32(d)+4))
if R!=0{goto b
}
goto e
j:P=int32(*_u8(a,uint32(d)+4))
if P!=56{goto b
}
Q=int32(*_u8(a,uint32(d)+5))
if Q!=0{goto b
}
goto e
A: *(*int32)(unsafe.Add(a,_consts[431]))=0
Z= *(*int32)(unsafe.Add(a,_consts[420]))
Fn37808(m,Z)
a=m.M
e=r
goto p
l:Fn35368(m,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[431]))
if r!=0{goto A
}
V= *(*int32)(unsafe.Add(a,_consts[420]))
Fn37808(m,V)
a=m.M
goto m
n:Fn35002(m,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=0
goto o
q:Fn35503(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
r:h=v
goto s
t:w=l1+f
B:ag= *_i32(a,uint32(l0)+16)
j=int32(*_i16(a,uint32(l0)+4))
x=j&2
if x!=0{goto C
}
g=ag
D:ah= *_i32(a,uint32(l0)+8)
if j<0{goto E
}
y=j>>5
F: *_i32(a,uint32(c)+8)=g+y<<1
*_i32(a,uint32(c)+4)=0
ai= *_i32(a,uint32(l0)+12)
if x!=0{goto G
}
z=ai
H:Fn35009(m,e,c+8,g+z<<1,c+12,w,c+4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
A=int32(*_u16(a,uint32(l0)+4))
ak= *_i32(a,uint32(c)+8)
k=(ak-g)>>1
if k<=1023{goto I
}
*_i32(a,uint32(l0)+8)=k
l=A| -32
J: *_u16(a,uint32(l0)+4)=uint16(l)
n= *_i32(a,uint32(c)+4)
if n!=15{goto K
}
al= *_i32(a,uint32(c)+12)
am= *_i32(a,uint32(l0)+8)
B=base.I32_extend16_s(l)
if B<0{goto L
}
C=B>>5
M:D=(w-al)<<1+C
E=0
an=Fn35509(m,l0,D,D,1,E,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto B
}
goto u
C:g=l0+6
goto D
E:y=ah
goto F
G:z=29
goto H
I:l=A&31|k<<5
goto J
K:if n<=0{goto d
}
*_i32(a,uint32(u))=n
goto d
L:C=am
goto M
v:Fn35503(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto w
x:if e!=0{goto N
}
O:Fn34999(m,21,22707)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn35368(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[431]))
if aw==0{goto P
}
F=e
Q:ax= *(*int32)(unsafe.Add(a,_consts[420]))
Fn37808(m,ax)
a=m.M
o=F
goto y
N:Fn35007(m,e,0,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto O
P: *(*int32)(unsafe.Add(a,_consts[431]))=e
F=0
goto Q
z:Fn35002(m,o)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
goto c
}
func Fn37940(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=c-1|c
d= *_i32(a,uint32(l0))
if d&8!=0{*_i32(a,uint32(l0))=d|32
return-1
}
*_i64(a,uint32(l0)+4)=0
b= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0)+20)=b
e= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+16)=b+e
return 0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
