//go:build !arm64 && !amd64

package p202
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p201"
"math"
"unsafe"
)
func Fn365(m*base.Module,l0 int32,l1 int64)int64{a:=m.M
var t,R,S,h,u,i,v,w,x,e int64
var c,T,y,U,V,d,j,W,z,X,A,Y,Z,aa,B,k int32
var C,l,f,n,ab,D,E,o,F,G,p,q,H,I,J,K int32
var b,L,ac,g,ad,N,ae,af,r,O,P,s,ag,Q int32
t=0
if l1&3!=t{c=0
goto b
}
R=base.I64_rem_s(l1,int64(100))
if R!=0{c=1
goto b
}
S=base.I64_rem_s(l1,int64(400))
c=base.B2i32(S==0)
b:T= *_i32(a,uint32(l0))
switch T-1{case 0:goto d
case 1:goto e
case 2:goto f
default:e=t
}
a:return e
f:V= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+4)
j=base.I32_wrap_i64(l1-base.I64_extend_i32_u(base.B2i32(d<3)))
W=base.I32_div_s(j,int32(400))
z=base.I32_rem_s(j,int32(100))
X=base.I32_div_s(j,int32(-100))
A=1
Y=base.I32_rem_s(d+9,int32(12))
Z=base.I32_div_s(base.I32_extend16_s(Y*26+24),int32(10))
aa=base.I32_div_s(base.I32_extend8_s(z),int32(4))
B=7
k=base.I32_rem_s(W+z+X<<(uint(A)%32)+base.I32_extend16_s(Z+A)+base.I32_extend8_s(aa),B)
if k<0{goto g
}
C=k
h:l=V-C
if l<0{goto i
}
f=l
j:n= *_i32(a,uint32(l0)+8)
if n<2{p=f
goto c
}
ab= *_i32(a,uint32(c*48+d<<2)+uint32(_consts[0]))
D=7
E=n-1
o=f
k:F=o+7
if ab<=F{p=o
goto c
}
G=E-1
if G!=0{E=G
o=F
goto k
}
p=f+n*D-D
c:h=base.I64_extend_i32_s(p*86400)
q=d-1
if q<=0{e=h
goto a
}
H=3
I=q&H
J=c*48
K=0
if uint32(H)<=uint32(d-2){goto l
}
O=K
v=h
m:P=I
s=J+O<<2+10236912
w=v
n:ag= *_i32(a,uint32(s))
x=w+base.I64_extend_i32_s(ag*86400)
Q=P-1
if Q!=0{P=Q
s=s+4
w=x
goto n
}
e=x
goto a
e:U= *_i32(a,uint32(l0)+4)
return base.I64_extend_i32_s(U*86400)
d:y= *_i32(a,uint32(l0)+4)
return(base.I64_extend_i32_u(c&base.B2i32(59<y))+base.I64_extend_i32_s(y-1))*86400
g:C=k+B
goto h
i:f=l+7
goto j
l:b=J+10236912
L=K
u=h
o:ac= *_i32(a,uint32(b+12))
g=86400
ad= *_i32(a,uint32(b+8))
N=4
ae= *_i32(a,uint32(b+N))
af= *_i32(a,uint32(b))
i=base.I64_extend_i32_s(ac*g)+(base.I64_extend_i32_s(ad*g)+(base.I64_extend_i32_s(ae*g)+(u+base.I64_extend_i32_s(af*g))))
r=L+N
if q&2147483644!=r{b=b+16
L=r
u=i
goto o
}
if I==0{e=i
goto a
}
O=r
v=i
goto m
}
func Fn447(m*base.Module,l0 int32){a:=m.M
var h,i,e,b,z,l,n,o,A,p,B,C,q,D,E,F int32
var G,H,I,J,K,j,f,c,L,r,s,t,N,u,O,P int32
var Q,R,S,k,g,d,T,v,w,x,U,y,V,W int32
_,_,_=B,O,V
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+4)
switch h-5{case 0:goto h
default:case 4,8:goto b
}
if h!=18{goto i
}
j:G= *_i32(a,uint32(l0)+12)
Fn415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+4)
if I==1{goto k
}
l:j= *_i32(a,uint32(l0))
if j==0{goto d
}
f= *_i32(a,uint32(j)+8)
if f!=0{goto m
}
R= *_i32(a,uint32(l0)+4)
if R!=9{goto n
}
o: *_i32(a,uint32(j))=0
d:Fn417(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
b:return
h:i= *_i32(a,uint32(l0))
if i==0{goto c
}
e= *_i32(a,uint32(i)+8)
if e!=0{goto p
}
q=0
*_i32(a,uint32(i))=q
*_i32(a,uint32(l0))=q
c:D= *_i32(a,uint32(l0)+20)
if D!=0{goto b
}
Fn417(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
p:b= *_i32(a,uint32(e))
if b==0{goto e
}
z= *_i32(a,uint32(b)+4)
l=z-1
*_i32(a,uint32(b)+4)=l
if l!=0{goto e
}
n= *_i32(a,uint32(b))
if n!=0{goto q
}
r:o= *_i32(a,uint32(b)+8)
if o!=0{goto s
}
t:Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:p= *_i32(a,uint32(e)+4)
if p==0{goto c
}
B=Fn416(m,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(e)+4)=0
goto c
q: *_i32(a,uint32(n))=0
goto r
s: *_i32(a,uint32(o))=0
goto t
a:return
u:k= *_i32(a,uint32(l0))
if k==0{goto b
}
g= *_i32(a,uint32(k)+8)
if g!=0{goto v
}
if h!=9{goto w
}
x: *_i32(a,uint32(k))=0
goto b
i:F= *_i32(a,uint32(l0)+20)
if F!=0{goto u
}
goto j
k:J= *_i32(a,uint32(l0)+44)
Fn415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto l
m:c= *_i32(a,uint32(f))
if c==0{goto f
}
L= *_i32(a,uint32(c)+4)
r=L-1
*_i32(a,uint32(c)+4)=r
if r!=0{goto f
}
s= *_i32(a,uint32(c))
if s!=0{goto y
}
z:t= *_i32(a,uint32(c)+8)
if t!=0{goto A
}
B:Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f:u= *_i32(a,uint32(f)+4)
if u==0{goto d
}
O=Fn416(m,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(f)+4)=0
Fn417(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
y: *_i32(a,uint32(s))=0
goto z
A: *_i32(a,uint32(t))=0
goto B
n: *_i32(a,uint32(l0))=0
goto o
v:d= *_i32(a,uint32(g))
if d==0{goto g
}
T= *_i32(a,uint32(d)+4)
v=T-1
*_i32(a,uint32(d)+4)=v
if v!=0{goto g
}
w= *_i32(a,uint32(d))
if w!=0{goto C
}
D:x= *_i32(a,uint32(d)+8)
if x!=0{goto E
}
F:Fn11415(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g:y= *_i32(a,uint32(g)+4)
if y==0{goto b
}
V=Fn416(m,y)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(g)+4)=0
return
C: *_i32(a,uint32(w))=0
goto D
E: *_i32(a,uint32(x))=0
goto F
w: *_i32(a,uint32(l0))=0
goto x
}
func Fn517(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,t,Q,f,R,c,u,p,b,g,S,v,T,q,r,w int32
var x,y,h,z,i,A,U,V,B,W,C,X,D,Y,Z,aa int32
var E,j,e,ab,F,ac,ad,G,ae,s,af,H,ag,I,k,ah int32
var ai,aj,ak,al,l,am,an,ao,ap,J,aq,K,L,ar,d,N int32
var as,n,at,au,O,av,aw,ax,ay,P,az int32
_,_=am,ax
o=0
t= *_i32(a,uint32(l0)+28)
if uint32(t-3)<=4294967293{goto g
}
c=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==8{goto h
}
B=u
i:if B&255==6{goto j
}
C=Fn11520(m,c,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if C!=0{E=C
goto e
}
D= *(*int32)(unsafe.Add(a,_consts[1]))
if D==0{goto k
}
Z= *_i32(a,uint32(D)+4)
Fn11503(m,5,1,Z+20,0,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
g:Fn11502(m,1,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
R=m.ExcPending
if R==0{return
}
a:return
b:if t==1{goto c
}
ab=int32(*_u8(a,uint32(l0)+72))
if ab&254==2{goto c
}
F=l0- -64
ac=Fn11523(m,F,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=2{goto c
}
G=2
Fn11503(m,9,G,0,G,F)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
e:j=0
e=E
goto b
h:p= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==0{j=p
e=o
goto b
}
g= *_i32(a,uint32(p)+16)
if g==b{j=p
e=o
goto b
}
S=int32(*_u8(a,uint32(b)+16))
if S&1!=0{goto l
}
y=g
m:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==b)
if h==b{i=z
goto d
}
if h!=0{y=h
goto m
}
i=z
d:A=i
n:if A!=0{goto o
}
V=int32(*_u8(a,uint32(l0)+56))
B=V
goto i
l:v= *_i32(a,uint32(g)+312)
if v==0{goto p
}
T= *_i32(a,uint32(g)+328)
q=T
r=v-1
q:w= *_i32(a,uint32(q))
x=base.B2i32(w==b)
if w==b{i=x
goto d
}
if r!=0{q=q+4
r=r-1
goto q
}
i=x
goto d
p:A=0
goto n
o:U= *_i32(a,uint32(c))
j=U
e=o
goto b
j:W= *_i32(a,uint32(c))
E=W
goto e
k:Fn11503(m,9,1,0,34,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
c:s=Fn576(m,j,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if s==0{goto r
}
H=Fn19865(m,s)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
I=0
k=Fn17197(m,24127388)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if k==0{l=I
goto f
}
ai=Fn19111(m,k,H)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{l=I
goto f
}
ak=Fn602(m,k)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
l=ak
f:am=Fn17198(m,k)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn18570(m,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if e!=0{goto s
}
t:if l==0{goto u
}
aw= *(*int32)(unsafe.Add(a,_consts[2]))
ax=Fn11547(m,l1,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
P= *_i32(a,uint32(l1))
az=0
*_u8(a,uint32(P-4))=uint8(az)
*_i32(a,uint32(P-8))=l
return
r: *_i32(a,uint32(l1)+8)=2
return
s:Fn20017(m,s)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto t
u:J=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if J!=0{goto v
}
w: *_i32(a,uint32(l1)+8)=2
return
v:K= *(*int32)(unsafe.Add(a,_consts[3]))
if K==0{goto x
}
d=K
y:N=J
z:as= *_i32(a,uint32(d)+64)
n=base.I32_rem_s(as+1,int32(16))
*_i32(a,uint32(d)+64)=n
at= *_i32(a,uint32(d)+68)
if at==n{goto A
}
B: *_i32(a,uint32(d+n<<2))=N
O=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if O!=0{N=O
goto z
}
goto w
x:L=Fn11492(m,1,72)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=L
d=L
goto y
A:au=base.I32_rem_s(base.I32_extend8_s(n+1),int32(16))
*_i32(a,uint32(d)+68)=au
goto B
}
func Fn1026(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,b,w,av,j,aw,H,x,ax,ay,az,I,aA,k,e,aB int32
var y,l,aC,J,aD,z,A,K,L,N,n,O,o,P,aE,aF int32
var B,aG,aH,aI,C,aJ,p,aK,aL,aM,aN,aO,aP,q,D,aQ int32
var aR,Q,aS,r,R,aT,aU,f,aV,aW,g,aX,E,aY,S,s int32
var F,aZ,T,a0,a1,U,t,V,a2,h,i,W,a3,G,X,Y int32
var a4,Z,a5,aa,ab,ac,u,ad,v,ae,af,ag,ah,ai,aj,c int32
var d,ak,al,am,an,ao,ap,aq,ar int32
var a6,as,at,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int64
au=m.G0
b=au-32
m.G0=b
*_i64(a,uint32(b)+24)=0
w= *_i32(a,uint32(l0)+28)
if 3<=uint32(w){goto j
}
H=1
if w==0{p=H
goto c
}
x=l0+48
ax=int32(*_u8(a,uint32(l0)+56))
if ax==4{goto k
}
ay=Fn11526(m,x,b+24,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto h
}
I=0
Fn11503(m,9,1,I,I,x)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=b+32
return
j:Fn11502(m,0,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
aw=m.ExcPending
if aw==0{goto b
}
a:return
c:as= *_i64(a,uint32(b)+24)
if 2147483648<=as{goto l
}
if 8<=uint32(p-1){goto m
}
aM= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+20)=0
aN= *_i32(a,uint32(aM-8))
aO=Fn1058(m,aN,as,p,b+20)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
q= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(q)+4)
if D==0{goto d
}
aQ= *_i32(a,uint32(q)+8)
aR= *_i32(a,uint32(q))
Q=aQ+aR
aS=int32(*_u8(a,uint32(Q+D-1)))
if aS!=0{goto d
}
r=D-1
n: *_i32(a,uint32(q)+4)=r
R=r-1
aT=int32(*_u8(a,uint32(R+Q)))
if aT!=0{goto d
}
if r!=0{r=R
goto n
}
d:aU= *_i32(a,uint32(b)+20)
f= *(*int32)(unsafe.Add(a,_consts[4]))
aV= *_i32(a,uint32(f)+24)
aW= *_i32(a,uint32(f)+16)
g=Fn11462(m,(aV-int32(uint32(aW^-1)>>30)&1)<<4- -64)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
at=0
*_i64(a,uint32(g)+8)=at
*_i64(a,uint32(g))=at
E=g+16
Fn13598(m,E,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
S=0
*_i32(a,uint32(E)+24)=S
s= *_i32(a,uint32(f)+24)
if s==S{goto e
}
F=g+48
aZ=int32(*_u8(a,uint32(f)+19))
if aZ&2==0{goto i
}
T= *_i32(a,uint32(f)+216)
if T==0{goto i
}
a0= *(*int32)(unsafe.Add(a,_consts[5]))
a1= *_i32(a,uint32(a0+T))
U=a1
o:t= *_i32(a,uint32(U))
V=t+s<<4
a2=int32(*_u8(a,uint32(f)))
if a2!=1{goto p
}
ac=s&3
if ac!=0{goto q
}
ai=F
aj=t
r:if uint32((s-1)&268435455)<3{goto e
}
c=ai
d=aj
s:a9= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=a9
ba= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ba
ak=24
bb= *_i64(a,uint32(d+ak))
*_i64(a,uint32(c+ak))=bb
al=16
bc= *_i64(a,uint32(d+al))
*_i64(a,uint32(c+al))=bc
am=40
bd= *_i64(a,uint32(d+am))
*_i64(a,uint32(c+am))=bd
an=32
be= *_i64(a,uint32(d+an))
*_i64(a,uint32(c+an))=be
ao=48
bf= *_i64(a,uint32(d+ao))
*_i64(a,uint32(c+ao))=bf
ap=56
bg= *_i64(a,uint32(d+ap))
*_i64(a,uint32(c+ap))=bg
aq= -64
ar=d-aq
if ar!=V{c=c-aq
d=ar
goto s
}
e: *_i32(a,uint32(g)+4)=aO
*_i32(a,uint32(g)+8)=aU
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=E
goto b
h:if w!=2{p=H
goto c
}
k=l0- -64
e= *(*int32)(unsafe.Add(a,_consts[6]))
aB=int32(*_u8(a,uint32(l0)+72))
if aB==8{goto t
}
B=e
u:if B==0{goto v
}
aH= *_i32(a,uint32(B)+4)
Fn11503(m,3,2,aH+20,0,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
k:a6= *_i64(a,uint32(x))
*_i64(a,uint32(b)+24)=a6
goto h
f:aJ= *_i32(a,uint32(C-8))
p=aJ
goto c
t:y= *_i32(a,uint32(k))
if e==0{C=y
goto f
}
l= *_i32(a,uint32(y)+16)
if l==e{C=y
goto f
}
aC=int32(*_u8(a,uint32(e)+16))
if aC&1!=0{goto w
}
N=l
x:n= *_i32(a,uint32(N)+8)
O=base.B2i32(n==e)
if n==e{o=O
goto g
}
if n!=0{N=n
goto x
}
o=O
g:P=o
y:if P!=0{goto z
}
aF= *(*int32)(unsafe.Add(a,_consts[6]))
B=aF
goto u
w:J= *_i32(a,uint32(l)+312)
if J==0{goto A
}
aD= *_i32(a,uint32(l)+328)
z=aD
A=J-1
B:K= *_i32(a,uint32(z))
L=base.B2i32(K==e)
if K==e{o=L
goto g
}
if A!=0{z=z+4
A=A-1
goto B
}
o=L
goto g
A:P=0
goto y
z:aE= *_i32(a,uint32(k))
C=aE
goto f
v:Fn11503(m,9,2,0,18,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
l: *_i32(a,uint32(b)+8)=2147483647
*_i64(a,uint32(b))=int64(-9223372036854775807-1)
Fn11511(m,1,9101269,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
m:Fn11511(m,2,8971602,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
i:U=f+32
goto o
p:h=F
i=t
C:W=4
a3= *_i32(a,uint32(i+W))
G= *_i32(a,uint32(i))
X=8
Y= *_i32(a,uint32(i+X))
*_i32(a,uint32(h+X))=Y
*_i32(a,uint32(h+W))=a3
*_i32(a,uint32(h))=G
if Y&65280!=0{goto D
}
E:Z=12
a5= *_i32(a,uint32(i+Z))
*_i32(a,uint32(h+Z))=a5
aa=16
ab=i+aa
if ab!=V{h=h+aa
i=ab
goto C
}
goto e
D:a4= *_i32(a,uint32(G))
*_i32(a,uint32(G))=a4+1
goto E
q:u=F
ad=ac
v=t
F:a7= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=a7
a8= *_i64(a,uint32(v))
*_i64(a,uint32(u))=a8
ae=16
af=u+ae
ag=v+ae
ah=ad-1
if ah!=0{u=af
ad=ah
v=ag
goto F
}
ai=af
aj=ag
goto r
}
func Fn1435(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,c,b,e,G,H,I,i,q,r,j,J,k,s,K int32
var t,u,L,v,N,l,O,d,P,w,Q,R,S,T,x,f int32
var U,V,W,y,X,Y,z,Z,aa,A,ab,B,ac,ad,ae,af int32
var ag,ah,ai,aj,n,ak,al,am,h,an,C,ao,ap,aq,g,o int32
var D,ar,p,as,at int32
E=m.G0
F=m.G4
if E-F<65536{goto h
}
c=m.G0
b=c+ -64
m.G0=b
e=0
*_i32(a,uint32(b)+56)=e
*_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+28)=e
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -12
*_i32(a,uint32(c+-44))=c+ -36
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -28
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -32
H=Fn11538(m,G,8635155,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
i= *_i32(a,uint32(b)+60)
if i==0{goto i
}
q=1
r=0
j=Fn15204(m,i,-1,r)
a=m.M
if j==r{k=q
goto d
}
if i==j{k=q
goto d
}
J=int32(*_u8(a,uint32(j)))
k=base.B2i32(J&255!=0)
d:s=k
j:if s!=0{goto k
}
t= *_i32(a,uint32(b)+60)
u= *_i32(a,uint32(b)+28)
if u!=0{goto l
}
B=Fn15347(m,t,c+-20)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+48)=B
ad= *_i32(a,uint32(b)+44)
if ad!=0{goto m
}
n=0
ak= *_i32(a,uint32(b)+60)
al=Fn15378(m,n,n,ak,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=al
n:if h==0{goto o
}
C= *_i32(a,uint32(b)+32)
if C!=0{goto p
}
q:aq= *_i32(a,uint32(l0)+16)
g=aq-16
o=0
if g==o{p=o
goto e
}
D= *_i32(a,uint32(g))
if D==0{p=o
goto e
}
ar= *_i32(a,uint32(D))
p=ar
e:if p!=0{goto r
}
f:Fn443(m,g,h,g)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:s= -1
goto j
k:Fn1428(m,5,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
l:L= *_i32(a,uint32(b)+36)
v=Fn1779(m,t,c+-16,c+-20,u,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+40)=v
if v!=0{f=0
goto c
}
l=0
O= *_i32(a,uint32(b)+48)
d=Fn15378(m,l,l,O,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d==0{f=d
goto c
}
w= *_i32(a,uint32(b)+52)
if w==0{f=d
goto c
}
Q= *_i32(a,uint32(b)+44)
R=Fn1781(m,d,w,c+-24,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d==0{goto g
}
T= *_i32(a,uint32(d)+4)
x=1
if uint32(x)<uint32(T-x){goto g
}
*_i32(a,uint32(d)+36)=R
g:f=d
c:U= *_i32(a,uint32(b)+48)
V= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y= *_i32(a,uint32(b)+44)
if y!=0{goto s
}
t:z= *_i32(a,uint32(b)+40)
if z==0{h=f
goto n
}
if f!=0{goto u
}
A=z
v:Fn1428(m,A,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
s:X= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[X].(func(*base.Module,int32))(m,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto t
u:Fn15359(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+40)
A=aa
goto v
m:ae= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ae].(func(*base.Module,int32))(m,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+44)
ah= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ah].(func(*base.Module,int32))(m,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn1428(m,14,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
o:Fn1428(m,11,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
p:ao= *_i32(a,uint32(b)+56)
Fn15428(m,h,ao,C)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto q
r:Fn448(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto f
goto f
}
func Fn2597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,b,j,s,t,L,N,u,k,O,P,v,w,Q,R,l int32
var S,n,T,x,U,o,V,y,z,A,B,C,W,c,e,D int32
var d,E,p,f,F,G,X,Y,H,Z,aa,q,g,I,J,r int32
var ab,ac,h,i int32
K=m.G0
b=K-16
m.G0=b
j= *_i32(a,uint32(l1)+280)
s=j+l2
t= *_i32(a,uint32(l1)+284)
if s<t{c=j
e=s
goto b
}
L= *_i32(a,uint32(l1)+288)
if L!=0{goto f
}
N= *_i32(a,uint32(l1)+292)
u=l1+N
k=2
O=int32(*_u8(a,uint32(u-k)))
*_u8(a,uint32(l1))=uint8(O)
P=int32(*_u8(a,uint32(u-1)))
*_u8(a,uint32(l1)+1)=uint8(P)
v=16
*_i32(a,uint32(l1)+280)=j-t+v
*_i32(a,uint32(l1)+284)=v
*_i32(a,uint32(l1)+292)=k
w=k
g:Q=Fn2655(m,b+15,1,l0)
a=m.M
R=m.ExcPending
if R!=0{goto e
}
if Q!=1{goto a
}
l=int32(*_u8(a,uint32(b)+15))
S=base.B2i32(l==0)
*_i32(a,uint32(l3))=S
if l==0{goto a
}
n=Fn2655(m,l1+w,l,l0)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
x=int32(*_u8(a,uint32(b)+15))
if n!=x{goto a
}
if x==0{goto a
}
U= *_i32(a,uint32(l1)+292)
o=U+n
*_i32(a,uint32(l1)+292)=o
V= *_i32(a,uint32(l1)+284)
y=V+n<<3
*_i32(a,uint32(l1)+284)=y
z= *_i32(a,uint32(l1)+280)
A=z+l2
if A<=y{c=z
e=A
goto b
}
if o<=25{w=o
goto g
}
i= -1
c:m.G0=b+16
return i
b:if 2240<e{goto h
}
if l2<=0{goto i
}
D=0
if l2==1{goto j
}
d=0
E=D
k:p=d+c
f=1
F=p+f
G=8
X=base.I32_div_s(F,G)
Y=int32(*_u8(a,uint32(l1+X)))
H=7
Z=base.I32_div_s(p,G)
aa=int32(*_u8(a,uint32(l1+Z)))
q=int32(int64(int32(uint32(Y)>>(uint(F&H)%32))&f<<(uint(d+f)%32))|int64(int32(int64(int32(uint32(aa)>>(uint(p&H)%32))&f<<(uint(d)%32))|int64(E))))
g=d+2
if g!=l2&2147483646{d=g
E=q
goto k
}
if l2&1==0{h=q
goto d
}
I=g
J=q
r=g+c
l:ab=base.I32_div_s(r,int32(8))
ac=int32(*_u8(a,uint32(l1+ab)))
h=int32(int64(int32(uint32(ac)>>(uint(r&7)%32))&1<<(uint(I)%32))|int64(J))
d: *_i32(a,uint32(l1)+280)=e
i=h
goto c
f:i= -1
goto c
m: *_i32(a,uint32(l1)+288)=1
B= *_i32(a,uint32(l1)+280)
C=B+l2
W= *_i32(a,uint32(l1)+284)
if C<=W{c=B
e=C
goto b
}
i= -1
goto c
a:goto m
e:return 0
h:h= -1
goto d
i:h=0
goto d
j:I=0
J=D
r=c
goto l
}
func Fn2746(m*base.Module,l0 int32)int32{a:=m.M
var g,o,I,h,d,p,J,q,b,r,K,L,i,N,s,O int32
var j,k,t,u,e,P,Q,R,S,v,w,x,y,l,z,T int32
var U,V,A,W,X,B,C,D,f,Y,Z,aa,ab,n,E,ac int32
var ad,ae,F,af,G,ag,H,c int32
g=0
if l0==g{c=g
goto b
}
o=1
I= *_i32(a,uint32(l0)+uint32(_consts[8]))
if I==o{c=o
goto b
}
h= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
p=Fn11475(m,d,4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[9]))=p
q=0
if p==q{c=q
goto b
}
if d!=0{goto c
}
d:W= *_i32(a,uint32(l0))
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i64(a,uint32(l0)+uint32(_consts[10]))=4294967296
B=0
*_i32(a,uint32(l0))=B
C=1
*_i32(a,uint32(l0)+uint32(_consts[8]))=C
D= *_i32(a,uint32(l0)+uint32(_consts[11]))
if D<B{c=C
goto b
}
f=l0+D&255<<2
Y= *_i32(a,uint32(f)+16)
Z= *_i32(a,uint32(f)+uint32(_consts[12]))
aa= *_i32(a,uint32(f)+1040)
ab= *_i32(a,uint32(f)+2064)
*_i32(a,uint32(l0)+uint32(_consts[11]))=Y<<16+Z<<24+aa<<8+ab
return 1
b:return c
a:return 0
e:if b!=0{goto f
}
G=s
g:Fn11415(m,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H=0
*_i32(a,uint32(l0)+uint32(_consts[9]))=H
c=H
goto b
c:b=g
h:r=b<<2
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(r+K))
i=Fn11474(m,h<<2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
s= *_i32(a,uint32(l0)+uint32(_consts[9]))
*_i32(a,uint32(s+r))=i
if i==0{goto e
}
if h!=0{goto i
}
j:y=b+1
if y!=d{b=y
goto h
}
l=0
z=d
k:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T+l))
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
A=z-1
if A!=0{l=l+4
z=A
goto k
}
goto d
i:O= *_i32(a,uint32(l0)+uint32(_consts[11]))
j=i
k=L
t=h
l:u=int32(*_u8(a,uint32(k)))
if u!=O{goto m
}
v=2130706432
n: *_i32(a,uint32(j))=v
w=1
x=t-w
if x!=0{j=j+4
k=k+w
t=x
goto l
}
goto j
m:e=u<<2
P= *_i32(a,uint32(l0+16+e))
Q= *_i32(a,uint32(e+(l0+6200)))
R= *_i32(a,uint32(e+(l0+1040)))
S= *_i32(a,uint32(e+(l0+2064)))
v=P<<16+Q<<24+R<<8+S
goto n
f:n=0
E=b
o:ac= *_i32(a,uint32(l0)+uint32(_consts[9]))
ad= *_i32(a,uint32(ac+n))
Fn11415(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
F=E-1
if F!=0{n=n+4
E=F
goto o
}
af= *_i32(a,uint32(l0)+uint32(_consts[9]))
G=af
goto g
}
func Fn2792(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,P,b,h,s,Q,t,e,R,S,T,u,v,U,w,x int32
var V,W,X,y,c,Y,i,Z,z,aa,ab,j,ac,A,ad,ae int32
var B,C,k,l,n,D,af,ag,ah,f,ai,E,aj,F,G,ak int32
var H,I,al,o,p,q,am,J,d,an,K,ao,ap,aq,ar,as int32
var at int32
var L,au,N,av,g,aw,O int64
r=0
P=m.G0
b=P-32
m.G0=b
*_i64(a,uint32(b)+24)=1
*_i64(a,uint32(b)+16)=17
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto g
}
t=1
e=l0+48
R=Fn2785(m,e,b+4,t,0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{goto h
}
L=17
if h==1{g=L
goto c
}
i=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{goto i
}
z=2
aa=Fn11526(m,i,b+24,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa==0{B=i
C=z
goto j
}
k:if h!=3{g=L
goto c
}
j=l0+80
ac=int32(*_u8(a,uint32(l0)+88))
if ac==4{goto l
}
A=3
ad=Fn11526(m,j,b+16,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad!=0{goto m
}
B=j
C=A
j:k=9
l=B
n=C
e:D=0
Fn11503(m,k,n,D,D,l)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
d:m.G0=b+32
return
c:aw= *_i64(a,uint32(b)+24)
ag=Fn2791(m,aw,g,b+12,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag==0{goto d
}
f= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(f))
if ai==0{goto n
}
E=1
aj= *_i32(a,uint32(f)+8)
if aj==E{goto o
}
F=E
p:G=F
q:if G==0{goto r
}
H=Fn31602(m,f)
a=m.M
if H==0{goto s
}
I=base.I32_ctz(int32(2))
al=base.I32_div_u_s(I+H-1,I)
o=al
t:O= *_i64(a,uint32(b)+24)
if O<=268435455{goto u
}
f:Fn11511(m,2,9525996,0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto d
m:av= *_i64(a,uint32(b)+16)
g=av
goto c
g:s=1
Fn11502(m,s,3)
a=m.M
Q=m.ExcPending
if Q==0{k=s
l=r
n=r
goto e
}
b:return
h:T= *(*int32)(unsafe.Add(a,_consts[13]))
if T==0{goto v
}
w:k=1
l=e
n=t
goto e
v:u=int32(*_u8(a,uint32(e)+8))
if u==10{goto x
}
w=e
x=u
y:switch x&255-2{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
case 6:goto F
case 7:goto G
case 8,9,13,15:goto H
case 10:goto I
case 11:goto J
case 12:goto K
case 14:goto L
case 16:goto M
case 17:goto N
default:y=8793884
}
O:c=y
a: *_i32(a,uint32(b))=c
Fn11510(m,1,8752155,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto w
M:y=8787396
goto O
A:c=8879606
goto a
z:c=8905609
goto a
H:base.Wasm_trap_unreachable()
for{}
N:c=8524527
goto a
L:c=9023364
goto a
K:c=9017202
goto a
E:c=8423666
goto a
J:c=8952703
goto a
I:c=8952984
goto a
G:c=8987399
goto a
D:c=8850815
goto a
C:c=8524692
goto a
B:c=8482294
goto a
F:V= *_i32(a,uint32(w))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
x:v= *_i32(a,uint32(e))
U=int32(*_u8(a,uint32(v)+16))
w=v+8
x=U
goto y
i:au= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=au
goto k
l:N= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=N
g=N
goto c
n:G=0
goto q
o:F= -1
goto p
r: *_i32(a,uint32(l1)+8)=6
ak= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(l1))=ak
goto d
s:o=1
goto t
P:J=base.I32_div_u_s(o+q-1,q)
d=Fn11465(m,J,p,24)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(d)+16)=J*p
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
K=d+20
ao= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(b)+24)
aq= *_i32(a,uint32(b)+8)
Fn14175(m,K,0,ao,ap,aq,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
as= *_i32(a,uint32(d)+16)
at=0
*_u8(a,uint32(K+as))=uint8(at)
goto d
u:p=base.I32_wrap_i64(O)
q=p<<3
if uint32(o)<=uint32(0-q){goto P
}
goto f
goto f
}
func Fn2832(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,ay,b,az,E,aA,w,j,aB,aC,aD,F,G,aE,H,I int32
var aF,aG,aH,J,c,aI,x,k,aJ,aK,aL,K,L,aM,N,O int32
var aN,aO,aP,P,d,aQ,o,p,Q,aR,aS,aT,aU,aV,aW,aX int32
var aY,r,q,y,aZ,R,S,a0,a1,z,a2,h,a3,a4,i,a5 int32
var A,a6,T,s,B,a7,U,a8,a9,V,t,W,ba,l,n,X int32
var bb,C,Y,Z,bc,aa,bd,ab,ac,ad,u,ae,v,af,ag,ah int32
var ai,aj,ak,e,f,al,am,an,ao,ap,aq,ar,as,be,bf,bg int32
var g,at,au,bh,bi,bj int32
var bk,av,aw,ax,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int64
D=0
ay=m.G0
b=ay-48
m.G0=b
az= *_i32(a,uint32(l0)+28)
if az!=2{goto i
}
w=1
j=l0+48
aB=Fn2785(m,j,b+36,w,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto j
}
x=2
k=l0- -64
aJ=Fn2785(m,k,b+32,x,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto k
}
aL= *(*int32)(unsafe.Add(a,_consts[13]))
if aL!=0{o=k
p=x
goto d
}
K=int32(*_u8(a,uint32(k)+8))
if K==10{goto l
}
N=k
O=K
m:switch O&255-2{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
case 8,9,13,15:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 14:goto z
case 16:goto A
case 17:goto B
default:P=8793884
}
C:d=P
b: *_i32(a,uint32(b))=d
Fn11510(m,2,8752155,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
o=k
p=x
d:Q=0
Fn11503(m,1,p,Q,Q,o)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f:m.G0=b+48
return
k:aS=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if aS==0{goto D
}
E:r= *_i32(a,uint32(b)+32)
q= *_i32(a,uint32(b)+36)
y= *_i32(a,uint32(r)+8)
aZ= *_i32(a,uint32(q)+8)
if y!=aZ{goto F
}
if y==1{goto G
}
a1=Fn31599(m,r,q)
a=m.M
z=a1
g:if z<=0{goto H
}
h= *(*int32)(unsafe.Add(a,_consts[16]))
a3= *_i32(a,uint32(h)+24)
a4= *_i32(a,uint32(h)+16)
i=Fn11462(m,(a3-int32(uint32(a4^-1)>>30)&1)<<4- -64)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ax=0
*_i64(a,uint32(i)+8)=ax
*_i64(a,uint32(i))=ax
A=i+16
Fn13598(m,A,h)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
T=0
*_i32(a,uint32(A)+24)=T
s= *_i32(a,uint32(h)+24)
if s==T{goto e
}
B=i+48
a7=int32(*_u8(a,uint32(h)+19))
if a7&2==0{goto h
}
U= *_i32(a,uint32(h)+216)
if U==0{goto h
}
a8= *(*int32)(unsafe.Add(a,_consts[5]))
a9= *_i32(a,uint32(a8+U))
V=a9
I:t= *_i32(a,uint32(V))
W=t+s<<4
ba=int32(*_u8(a,uint32(h)))
if ba!=1{goto J
}
ad=s&3
if ad!=0{goto K
}
aj=B
ak=t
L:if uint32((s-1)&268435455)<3{goto e
}
e=aj
f=ak
M:bn= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=bn
bo= *_i64(a,uint32(f))
*_i64(a,uint32(e))=bo
al=24
bp= *_i64(a,uint32(f+al))
*_i64(a,uint32(e+al))=bp
am=16
bq= *_i64(a,uint32(f+am))
*_i64(a,uint32(e+am))=bq
an=40
br= *_i64(a,uint32(f+an))
*_i64(a,uint32(e+an))=br
ao=32
bs= *_i64(a,uint32(f+ao))
*_i64(a,uint32(e+ao))=bs
ap=48
bt= *_i64(a,uint32(f+ap))
*_i64(a,uint32(e+ap))=bt
aq=56
bu= *_i64(a,uint32(f+aq))
*_i64(a,uint32(e+aq))=bu
ar= -64
as=f-ar
if as!=W{e=e-ar
f=as
goto M
}
e:Fn14160(m,i)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=A
Fn14157(m,27980936,r,q)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=m.G0
g=bg-32
m.G0=g
*_i64(a,uint32(g)+8)=3
at=1
*_i32(a,uint32(g)+20)=at
*_i32(a,uint32(g)+24)=0
bv=0
*_u32(a,uint32(g)+28)=uint32(bv)
*_i32(a,uint32(g)+4)=at
*_i32(a,uint32(g)+16)=g+20
au=27980936
Fn14156(m,au,au,g+4)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
m.G0=g+32
Fn14200(m,i,27978404,27980936)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn14156(m,i,i,q)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto f
i:E=2
Fn11502(m,E,E)
a=m.M
aA=m.ExcPending
if aA==0{o=D
p=D
goto d
}
a:return
j:aD= *(*int32)(unsafe.Add(a,_consts[13]))
if aD!=0{o=j
p=w
goto d
}
F=int32(*_u8(a,uint32(j)+8))
if F==10{goto N
}
H=j
I=F
O:switch I&255-2{case 0:goto P
case 1:goto Q
case 2:goto R
case 3:goto S
case 4:goto T
case 5:goto U
case 6:goto V
case 7:goto W
case 8,9,13,15:goto X
case 10:goto Y
case 11:goto Z
case 12:goto aa
case 14:goto ab
case 16:goto ac
case 17:goto ad
default:J=8793884
}
ae:c=J
c: *_i32(a,uint32(b)+16)=c
Fn11510(m,1,8752155,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
o=j
p=w
goto d
ac:J=8787396
goto ae
Q:c=8879606
goto c
P:c=8905609
goto c
X:base.Wasm_trap_unreachable()
for{}
ad:c=8524527
goto c
ab:c=9023364
goto c
aa:c=9017202
goto c
U:c=8423666
goto c
Z:c=8952703
goto c
Y:c=8952984
goto c
W:c=8987399
goto c
T:c=8850815
goto c
S:c=8524692
goto c
R:c=8482294
goto c
V:aF= *_i32(a,uint32(H))
aG= *_i32(a,uint32(aF)+16)
aH= *_i32(a,uint32(aG)+4)
c=aH+20
goto c
N:G= *_i32(a,uint32(j))
aE=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aE
goto O
A:P=8787396
goto C
o:d=8879606
goto b
n:d=8905609
goto b
v:base.Wasm_trap_unreachable()
for{}
B:d=8524527
goto b
z:d=9023364
goto b
y:d=9017202
goto b
s:d=8423666
goto b
x:d=8952703
goto b
w:d=8952984
goto b
u:d=8987399
goto b
r:d=8850815
goto b
q:d=8524692
goto b
p:d=8482294
goto b
t:aN= *_i32(a,uint32(N))
aO= *_i32(a,uint32(aN)+16)
aP= *_i32(a,uint32(aO)+4)
d=aP+20
goto b
l:L= *_i32(a,uint32(k))
aM=int32(*_u8(a,uint32(L)+16))
N=L+8
O=aM
goto m
D:Fn14203(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(b)+40)=0
aU=Fn5951(m,b+40,8,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!= -1{goto af
}
av=Fn5991(m,27992962)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i64(a,uint32(b)+40)=av
aw=av
ag:Fn14198(m,27978404,aw)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=1
*(*uint8)(unsafe.Add(a,_consts[15]))=uint8(aY)
goto E
af:bk= *_i64(a,uint32(b)+40)
aw=bk
goto ag
F:R=1
if y==R{goto ah
}
S=R
ai:z=S
goto g
ah:S= -1
goto ai
G:a0=Fn31599(m,q,r)
a=m.M
z=a0
goto g
H:Fn11511(m,1,9512708,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto f
h:V=h+32
goto I
J:l=B
n=t
aj:X=4
bb= *_i32(a,uint32(n+X))
C= *_i32(a,uint32(n))
Y=8
Z= *_i32(a,uint32(n+Y))
*_i32(a,uint32(l+Y))=Z
*_i32(a,uint32(l+X))=bb
*_i32(a,uint32(l))=C
if Z&65280!=0{goto ak
}
al:aa=12
bd= *_i32(a,uint32(n+aa))
*_i32(a,uint32(l+aa))=bd
ab=16
ac=n+ab
if ac!=W{l=l+ab
n=ac
goto aj
}
goto e
ak:bc= *_i32(a,uint32(C))
*_i32(a,uint32(C))=bc+1
goto al
K:u=B
ae=ad
v=t
am:bl= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=bl
bm= *_i64(a,uint32(v))
*_i64(a,uint32(u))=bm
af=16
ag=u+af
ah=v+af
ai=ae-1
if ai!=0{u=ag
ae=ai
v=ah
goto am
}
aj=ag
ak=ah
goto L
}
func Fn2837(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,X,d,Y,t,Z,n,f,aa,ab,ac,u,v,ad,w,x int32
var ae,af,ag,y,b,ah,o,g,ai,aj,ak,z,A,al,B,C int32
var am,an,ao,D,c,ap,i,j,E,aq,F,G,ar,e,as,H int32
var at,I,au,av,aw,ax,k,J,K,h,L,ay,az,N,aA,aB int32
var p,O,q,P,aC,Q,aD,aE int32
var R,S,r,T,U,V,l,W int64
s=0
X=m.G0
d=X-32
m.G0=d
Y= *_i32(a,uint32(l0)+28)
if Y!=2{goto f
}
n=1
f=l0+48
aa=Fn2785(m,f,d+28,n,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if aa==0{goto g
}
o=2
g=l0- -64
ai=Fn2785(m,g,d+24,o,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
if ai!=0{goto h
}
ak= *(*int32)(unsafe.Add(a,_consts[13]))
if ak!=0{i=o
j=g
goto d
}
z=int32(*_u8(a,uint32(g)+8))
if z==10{goto i
}
B=g
C=z
j:switch C&255-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
case 8,9,13,15:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
default:D=8793884
}
z:c=D
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
i=o
j=g
d:E=0
Fn11503(m,1,i,E,E,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
A:m.G0=d+32
return
h:F= *_i32(a,uint32(d)+28)
G= *_i32(a,uint32(d)+24)
ar=m.G0
e=ar-16
m.G0=e
R= -1
as= *_i32(a,uint32(F)+8)
H=1
at= *_i32(a,uint32(G)+8)
if base.B2i32(as==H)^base.B2i32(at==H)==0{goto B
}
W=R
C:m.G0=e+16
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=W
goto A
f:t=2
Fn11502(m,t,t)
a=m.M
Z=m.ExcPending
if Z==0{i=s
j=s
goto d
}
c:return
g:ac= *(*int32)(unsafe.Add(a,_consts[13]))
if ac!=0{i=n
j=f
goto d
}
u=int32(*_u8(a,uint32(f)+8))
if u==10{goto D
}
w=f
x=u
E:switch x&255-2{case 0:goto F
case 1:goto G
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
case 16:goto S
case 17:goto T
default:y=8793884
}
U:b=y
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
i=n
j=f
goto d
S:y=8787396
goto U
G:b=8879606
goto b
F:b=8905609
goto b
N:base.Wasm_trap_unreachable()
for{}
T:b=8524527
goto b
R:b=9023364
goto b
Q:b=9017202
goto b
K:b=8423666
goto b
P:b=8952703
goto b
O:b=8952984
goto b
M:b=8987399
goto b
J:b=8850815
goto b
I:b=8524692
goto b
H:b=8482294
goto b
L:ae= *_i32(a,uint32(w))
af= *_i32(a,uint32(ae)+16)
ag= *_i32(a,uint32(af)+4)
b=ag+20
goto b
D:v= *_i32(a,uint32(f))
ad=int32(*_u8(a,uint32(v)+16))
w=v+8
x=ad
goto E
x:D=8787396
goto z
l:c=8879606
goto a
k:c=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:c=8524527
goto a
w:c=9023364
goto a
v:c=9017202
goto a
p:c=8423666
goto a
u:c=8952703
goto a
t:c=8952984
goto a
r:c=8987399
goto a
o:c=8850815
goto a
n:c=8524692
goto a
m:c=8482294
goto a
q:am= *_i32(a,uint32(B))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
c=ao+20
goto a
i:A= *_i32(a,uint32(g))
al=int32(*_u8(a,uint32(A)+16))
B=A+8
C=al
goto j
V:Fn14149(m,9722699)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
B:I=Fn31610(m,e,8)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
if I!=0{goto W
}
Fn14182(m,e,F,G)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
ax= *_i32(a,uint32(e)+8)
if ax==1{l=R
goto e
}
k= *_i32(a,uint32(e))
if k<=0{goto X
}
J=k&3
K= *_i32(a,uint32(e)+12)
if uint32(k)<4{goto Y
}
h=K
S=0
L=0
Z:ay= *_i32(a,uint32(h+12))
az= *_i32(a,uint32(h+8))
N=4
aA= *_i32(a,uint32(h+N))
aB= *_i32(a,uint32(h))
r=base.I64_extend_i32_u(base.I32_popcnt(ay))+(base.I64_extend_i32_u(base.I32_popcnt(az))+(base.I64_extend_i32_u(base.I32_popcnt(aA))+(S+base.I64_extend_i32_u(base.I32_popcnt(aB)))))
p=L+N
if k&2147483644!=p{h=h+16
S=r
L=p
goto Z
}
if J==0{l=r
goto e
}
T=r
O=p
aa:q=K+O<<2
U=T
P=J
ab:aC= *_i32(a,uint32(q))
V=U+base.I64_extend_i32_u(base.I32_popcnt(aC))
Q=P-1
if Q!=0{q=q+4
U=V
P=Q
goto ab
}
l=V
e:Fn31597(m,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
W=l
goto C
W:if I== -2{goto V
}
Fn14151(m)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
X:l=0
goto e
Y:T=0
O=0
goto aa
}
func Fn2979(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,p,C,q,c,D,l,r,E,F,G,d,e,f,H,I int32
var J,K,L,N,g,s,O,P,Q,R,b,t,u,v,w,S int32
var h,i,j,x,T,y,U,z,V,A,n,k,o int32
if l1==0{goto a
}
B= *_i32(a,uint32(l0))
p=B+l2
*_i32(a,uint32(l0))=p
C= *_i32(a,uint32(l0)+4)
q=15
*_i32(a,uint32(l0)+4)=C|base.B2i32(uint32(q)<uint32(l2|p))
c= *_i32(a,uint32(l0)+40)
if uint32(c+l2)<=uint32(q){goto b
}
l=l1+l2
if c!=0{goto c
}
g=l1
d:s=l-16
if uint32(g)<=uint32(s){goto e
}
k=g
f:if uint32(l)<=uint32(k){goto a
}
o=l-k
if o!=0{goto g
}
h: *_i32(a,uint32(l0)+40)=o
a:return
b:if l2!=0{goto i
}
j:D= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=D+l2
return
i:base.MemoryCopy(m,l0+c+24,l1,l2)
goto j
c:r=16-c
if r!=0{goto k
}
l:E= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=0
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+24)
d= -2048144777
e=13
f= -1640531535
*_i32(a,uint32(l0)+8)=base.I32_rotl(F+G*d,e)*f
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+12)=base.I32_rotl(H+I*d,e)*f
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+16)=base.I32_rotl(J+K*d,e)*f
L= *_i32(a,uint32(l0)+20)
N= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+20)=base.I32_rotl(L+N*d,e)*f
g=l1-E+16
goto d
k:base.MemoryCopy(m,l0+24+c,l1,r)
goto l
e:O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+12)
R= *_i32(a,uint32(l0)+8)
b=g
t=O
u=P
v=Q
w=R
m:S= *_i32(a,uint32(b))
h= -2048144777
i=13
j= -1640531535
x=base.I32_rotl(S*h+w,i)*j
*_i32(a,uint32(l0)+8)=x
T= *_i32(a,uint32(b+4))
y=base.I32_rotl(T*h+v,i)*j
*_i32(a,uint32(l0)+12)=y
U= *_i32(a,uint32(b+8))
z=base.I32_rotl(U*h+u,i)*j
*_i32(a,uint32(l0)+16)=z
V= *_i32(a,uint32(b+12))
A=base.I32_rotl(V*h+t,i)*j
*_i32(a,uint32(l0)+20)=A
n=b+16
if uint32(n)<=uint32(s){b=n
t=A
u=z
v=y
w=x
goto m
}
k=n
goto f
g:base.MemoryCopy(m,l0+24,k,o)
goto h
}
func Fn3123(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,s,t,u,v,h,w,x,y,e,f,z,i,A int32
var B,C,j,D,E,F,g,G,k,H,l,I,J,K,L,n int32
var N,o,O,p,P,Q,R,S,T,U,V,W,q,X,r,Y int32
d=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=d
*_i32(a,uint32(b)+56)=d
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+28)=d
Fn3096(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+28)
u=int32(*_u8(a,uint32(l0)+24))
v= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(c+-48))=c+ -8
*_i32(a,uint32(c+-44))=c+ -16
*_i32(a,uint32(b))=c+ -36
*_i32(a,uint32(b)+8)=c+ -4
*_i32(a,uint32(b)+12)=c+ -12
if u==8{goto d
}
h=0
e:w=Fn11539(m,t,h,8549569,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
y= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(y))
f=e-16
Fn3096(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=e-8
A= *_i32(a,uint32(i))
if A==0{goto f
}
E= *_i32(a,uint32(b)+60)
F= *_i32(a,uint32(b)+52)
g=e-12
Fn3088(m,c+-20,c+-28,E,F,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k= *_i32(a,uint32(g))
if 0<k{goto g
}
J= *_i32(a,uint32(b)+56)
K= *_i32(a,uint32(b)+48)
Fn3088(m,c+-24,c+-32,J,K,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n= *_i32(a,uint32(g))
if 0<n{goto h
}
Q= *_i32(a,uint32(i))
R= *_i32(a,uint32(b)+44)
S= *_i32(a,uint32(b)+36)
T= *_i32(a,uint32(b)+40)
U= *_i32(a,uint32(b)+32)
V=Fn33179(m,Q,R,S,T,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q= *_i32(a,uint32(b)+44)
if q!=0{goto i
}
j:r= *_i32(a,uint32(b)+40)
if r!=0{goto k
}
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(V)
b:m.G0=b- -64
return
a:return
d:h=l0+16
goto e
f:B= *_i32(a,uint32(e-12))
*(*int32)(unsafe.Add(a,_consts[18]))=B
Fn3104(m,f,9022530)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
Fn13876(m,j,9022530,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g: *(*int32)(unsafe.Add(a,_consts[18]))=k
Fn3104(m,f,9382619)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l= *_i32(a,uint32(b)+44)
if l!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
l:Fn11415(m,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto m
h: *(*int32)(unsafe.Add(a,_consts[18]))=n
Fn3104(m,f,9382661)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o= *_i32(a,uint32(b)+44)
if o!=0{goto n
}
o:p= *_i32(a,uint32(b)+40)
if p!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=2
goto b
n:Fn11415(m,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto o
p:Fn11415(m,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto q
i:Fn11415(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto j
k:Fn11415(m,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
goto c
}
func Fn3299(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Q,b,R,g,t,S,h,T,u,U,V,e,i,v,w int32
var x,W,y,z,d,j,A,B,C,k,f,D,X,Y,l,n int32
var o,E,F,G,H,Z,I,aa,J,K,ab,ac,ad,ae,af,ag int32
var ah int32
var L,ai,aj,p,q,r,N,ak,s,O,P int64
c=0
L=0
Q=m.G0
b=Q-32
m.G0=b
Fn3096(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g= *_i32(a,uint32(l0)+28)
if uint32(g-4)<=4294967292{goto j
}
h=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==4{goto k
}
u=1
U=Fn11526(m,h,b+24,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto c
}
l=h
n=0
o=u
d:E=9
F=l
G=n
H=o
l:Fn11503(m,E,H,0,G,F)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=b+32
return
a:return
e:Fn11511(m,1,9246814,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+8)=0
ab=Fn33578(m,base.I32_wrap_i64(P),J,K,b+8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[18]))=ad
ae= *_i32(a,uint32(b)+8)
if 0<ae{goto m
}
Fn3150(m,ab,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
g:if uint64(s-2147483648)<=18446744069414584319{goto n
}
*_u32(a,uint32(b)+12)=uint32(s)
P=O
J=I
K=b+12
goto f
o:if k!=0{P=r
J=f
K=0
goto f
}
s=q
O=r
I=f
goto g
p:N= *_i64(a,uint32(b)+24)
if 2<uint64(N){goto e
}
ak= *_i64(a,uint32(b)+16)
s=ak
O=N
I=d
goto g
j:t=1
Fn11502(m,t,3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
E=t
F=c
G=0
H=c
goto l
c:e=1
if g==e{q=L
k=e
f=c
goto h
}
i=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v!=6{goto q
}
y= *_i32(a,uint32(i))
if y==0{d=c
goto i
}
z=y
r:d=z+20
i:if g!=3{q=L
k=e
f=d
goto h
}
j=l0+80
A=int32(*_u8(a,uint32(l0)+88))
if A!=4{goto s
}
aj= *_i64(a,uint32(j))
C=0
p=aj
t: *_i64(a,uint32(b)+16)=p
q=p
k=C
f=d
h:r= *_i64(a,uint32(b)+24)
if uint64(r)<=2{goto o
}
goto e
k:ai= *_i64(a,uint32(h))
*_i64(a,uint32(b)+24)=ai
goto c
u:D=3
X=Fn11526(m,j,b+16,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto p
}
l=j
n=B
o=D
goto d
q:if v==1{d=c
goto i
}
w=2
x=Fn11520(m,i,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if x!=0{z=x
goto r
}
l=i
n=5
o=w
goto d
s:B=1
if A!=B{goto u
}
C=e
p=0
goto t
n: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:Fn3097(m,0,8730737)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3704(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,w,x,y,z,A,B,h,j,k,C,l,n,D,d int32
var e,o,p,E,F,G,H,I,q,J,K,f,L,N,O,P int32
var Q,R,r,S,T,U,g,s,V,W,X,Y,Z,aa,ab,ac int32
var t,u,i,ad,v,ae int32
_=Z
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
w= *_i32(a,uint32(l0)+28)
x= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+20)=x
*_i32(a,uint32(c+-32))=c+ -8
*_i32(a,uint32(b)+16)=c+ -4
*_i32(a,uint32(b)+24)=c+ -12
*_i32(a,uint32(b)+28)=c+ -20
y=Fn11538(m,w,9600769,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
A= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(A))
h=B-24
j= *_i32(a,uint32(h))
if j==0{goto g
}
l= *_i32(a,uint32(b)+56)
if l==0{goto h
}
n=Fn3674(m,j,l,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if n!=0{d=n
goto d
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
a:return
g:k=0
Fn13876(m,k,9048938,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
d:e= *_i32(a,uint32(h))
o= *_i32(a,uint32(b)+52)
if l2!=0{goto i
}
K=m.G0
f=K-16
m.G0=f
L=Fn35930(m,e,o,d,f+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto j
}
P= *_i32(a,uint32(f)+12)
Q=Fn35910(m,e,P,0,f+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!= -1{goto k
}
l:S= *_i32(a,uint32(e)+4)
g=S
e:m.G0=f+16
if g==0{goto m
}
s=g
n:V=Fn35913(m,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=V
Fn10898(m,0,2,8626521,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:if d==0{goto b
}
t= *_i32(a,uint32(d))
if t!=0{goto o
}
f:Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
h:d=0
goto d
m: *_i32(a,uint32(l1)+8)=3
goto c
p:Y= *(*int32)(unsafe.Add(a,_consts[20]))
Z=Fn11547(m,l1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(b)+40)
*_i32(a,uint32(ab-8))=ac
goto c
i:p=Fn35930(m,e,o,d,c+-16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{s=p
goto n
}
F= *_i32(a,uint32(h))
G= *_i32(a,uint32(b)+48)
H=Fn35910(m,F,G,0,c+-24)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto p
}
q=0
Fn10898(m,q,2,9060553,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
j:O= *_i32(a,uint32(e)+4)
g=O
goto e
q:T=Fn35914(m,e,r,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=T
goto e
k:r= *_i32(a,uint32(f)+8)
if r!=0{goto q
}
goto l
o:u=t
i=d+4
r:Fn35919(m,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
v= *_i32(a,uint32(i))
if v!=0{u=v
i=i+4
goto r
}
goto f
goto f
}
func Fn4368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var c,d,f,C,D,E,o,p,q,i,r,s,F,t,G,H int32
var u,v,j,I,e,g,J,k,K,L,w,N,O,l,x,y int32
var z,P,A,h,n,Q,R,B,b int32
if uint32(l3)<=uint32(l2){b=l2
goto a
}
c=l2
d= -1
i:f=int32(*_u8(a,uint32(c)))
if f!=92{goto j
}
C= *_i32(a,uint32(l1)+8)
if C!=1{goto k
}
l:if l8!=0{goto m
}
n:switch f-37{case 0:goto o
default:b=l2
case 9:o=c
goto e
}
a:return b
b:J= *_i32(a,uint32(l1)+8)
if J!=7{goto f
}
k=1
K= *_i32(a,uint32(l7))
if K!=k{goto f
}
L= *_i32(a,uint32(l6))
w=l4+1
if uint32(L+(w^-1))<2{l=k
goto g
}
N=int32(*_u8(a,uint32(w)))
if 25<uint32((N&223-65)&255){l=k
goto g
}
O=int32(*_u8(a,uint32(l4)+2))
l=base.B2i32(O!=58)
g:if l==0{b=e
goto a
}
if g==2{y=1
goto h
}
b=e
goto a
k:if uint32(d-2)<4294967294{b=l2
goto a
}
r= *_i32(a,uint32(l0)+8)
if r==0{goto p
}
v=r
q:j=Fn3744(m,v)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if j==0{goto r
}
*_i64(a,uint32(j)+4)=94489280512
*_i32(a,uint32(j))=c
e=c
g=d+1
goto b
s:if uint32(d-2)<4294967294{b=l2
goto a
}
e=c
g=d+1
goto b
t:if 1<uint32(q){b=l2
goto a
}
e=i
g=d+2
goto b
j:if f!=47{goto l
}
if uint32(d-2)<4294967294{b=l2
goto a
}
e=c
g=d+1
goto b
m:if base.B2i32(f==63)|base.B2i32(f==35)!=0{goto s
}
goto n
e:p=1
q=d+p
i=o+p
if uint32(i)<uint32(l3){c=i
d=q
goto i
}
goto t
o:if uint32(l3)<uint32(c+3){b=l2
goto a
}
D=int32(*_u8(a,uint32(c)+1))
if D!=50{b=l2
goto a
}
E=int32(*_u8(a,uint32(c)+2))
if E|32!=101{b=l2
goto a
}
o=c+2
goto e
p:s=Fn4329(m,1,16)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
*_i32(a,uint32(l0)+8)=s
t=0
G=Fn3783(m,s)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if G!=0{b=t
goto a
}
u= *_i32(a,uint32(l0)+8)
if u==0{b=t
goto a
}
v=u
goto q
c:return 0
r:return 0
h:z=1
*_i32(a,uint32(l7))=y-z
P= *_i32(a,uint32(l6))
A=P-z
if uint32(A)<=uint32(l4){goto d
}
h=A
u:n=h-1
Q=int32(*_u8(a,uint32(n)))
if Q!=47{goto v
}
*_i32(a,uint32(l5))=h
B=h
w: *_i32(a,uint32(l6))=B
b=e
goto a
f:if g!=2{b=e
goto a
}
x= *_i32(a,uint32(l7))
if x==0{b=e
goto a
}
y=x
goto h
d:R= *_i32(a,uint32(l5))
B=R
goto w
v:if uint32(l4)<uint32(n){h=n
goto u
}
goto d
goto d
}
func Fn4384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,s,t,g,u,v,b,c,Q,w int64
var d,h,x,i,R,S,y,j,e,k,l,n,T,z,A,B int32
var U,C,V,D,E,o,W,F,G,X,H,Y,I,J,p,Z int32
var K,L,aa,N,ab,O,P,q,ac,ad,f int32
r=0
d=l3+l5<<3
if uint32(l2)<=uint32(l1){goto e
}
h=1
x=21366928
s=10
i=l1+h
if uint32(l2)<=uint32(i){goto k
}
R=int32(*_u8(a,uint32(l1)))
if R!=48{e=l1
k=x
g=s
l=h
goto c
}
S=int32(*_u8(a,uint32(i)))
if S|32!=120{goto l
}
y=21367184
t=16
j=l1+2
m:if uint32(j)<uint32(l2){e=j
k=y
g=t
l=0
goto c
}
*_i64(a,uint32(d))=0
n:F= *_i32(a,uint32(l0)+8)
if F!=0{J=F
goto f
}
G=Fn4329(m,1,16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+8)=G
H=Fn3783(m,G)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if H!=0{f=H
goto b
}
I= *_i32(a,uint32(l0)+8)
if I!=0{J=I
goto f
}
return 2
b:return f
g:if uint64(w)<256{goto d
}
K= *_i32(a,uint32(l0)+8)
if K!=0{P=K
goto h
}
L=Fn4329(m,1,16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+8)=L
N=Fn3783(m,L)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if N!=0{f=N
goto b
}
O= *_i32(a,uint32(l0)+8)
if O!=0{P=O
goto h
}
return 2
e: *_i64(a,uint32(d))=0
A= *_i32(a,uint32(l0)+8)
if A!=0{E=A
goto i
}
B=Fn4329(m,1,16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+8)=B
C=Fn3783(m,B)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if C!=0{f=C
goto b
}
D= *_i32(a,uint32(l0)+8)
if D!=0{E=D
goto i
}
return 2
c:if uint32(l2)<=uint32(e){c=r
goto j
}
n=e
u=r
o:T=int32(*_u8(a,uint32(n)))
v=int64(*_u8(a,uint32(k+T)))
if v==255{goto e
}
b=u*g+v
if 4294967295<uint64(b){c=b
goto j
}
z=n+1
if uint32(z)<uint32(l2){n=z
u=b
goto o
}
c=b
j: *_i64(a,uint32(d))=c
if l==0{goto n
}
w=c
goto g
k:e=l1
k=x
g=s
l=h
goto c
l:y=22465264
t=8
j=i
goto m
i:o=Fn3744(m,E)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if o==0{goto p
}
*_i64(a,uint32(o)+4)=25769803776
*_i32(a,uint32(o))=l1
return 12
a:return 0
p:return 2
f:p=Fn3744(m,J)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if p!=0{*_i64(a,uint32(p)+4)=30064771072
*_i32(a,uint32(p))=l1
Q= *_i64(a,uint32(d))
w=Q
goto g
}
return 2
d:f=0
goto b
h:q=Fn3744(m,P)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if q==0{goto q
}
*_i64(a,uint32(q)+4)=34359738368
*_i32(a,uint32(q))=l1
ad= *_i32(a,uint32(l4))
if ad== -1{goto d
}
*_i32(a,uint32(l4))=l5
goto d
q:return 2
}
func Fn4492(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,b,t,u,e,v,w,h,x,y,z,i,A,k,B,C int32
var c,l,D,n,E,o,p,q,f,g,j,r,F,d,G,H int32
var I int32
var J,K int64
s=m.G0
b=s-48
m.G0=b
t=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if t==0{goto g
}
if uint32(l0)<=2{goto h
}
C= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+40)=C
J= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+32)=J
if l0!=3{goto a
}
c=l1
i:if c==0{goto a
}
if l0==2{q=c
goto c
}
l= *(*int32)(unsafe.Add(a,_consts[22]))
D= *_i32(a,uint32(l)+16)
n=Fn11472(m,l+20,D)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if l0!=3{goto j
}
p=0
*(*int32)(unsafe.Add(a,_consts[23]))=p
f=c
g=n
j=p
d:r=0
*(*int32)(unsafe.Add(a,_consts[24]))=r
*_u8(a,uint32(b)+28)=uint8(r)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+24)=l0
F= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+12)=F
K= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(b)+16)=K
d=Fn4493(m,b+8,b+32,f)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[27]))=d
if d!=0{goto k
}
if j!=0{goto e
}
f:Fn11415(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
e:Fn11415(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:m.G0=b+48
return
g:Fn11041(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u==0{goto a
}
b:return
c: *(*int32)(unsafe.Add(a,_consts[28]))=0
f=q
g=22569856
j=1
goto d
h:e=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=e
switch l0-1{case 0:goto l
case 1:goto m
default:}
*(*int32)(unsafe.Add(a,_consts[29]))=775
*(*int32)(unsafe.Add(a,_consts[30]))=e
Fn11066(m,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
m: *(*int32)(unsafe.Add(a,_consts[31]))=775
*(*int32)(unsafe.Add(a,_consts[32]))=e
i= *(*int32)(unsafe.Add(a,_consts[33]))
if i==0{goto a
}
A=int32(*_u8(a,uint32(i)))
if A==0{goto a
}
k=Fn11471(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if k==0{goto a
}
q=k
goto c
l: *(*int32)(unsafe.Add(a,_consts[34]))=775
*(*int32)(unsafe.Add(a,_consts[35]))=e
h= *(*int32)(unsafe.Add(a,_consts[36]))
if h==0{goto a
}
x=int32(*_u8(a,uint32(h)))
if x==0{goto a
}
y=Fn11471(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=y
goto i
j:o=0
*(*int32)(unsafe.Add(a,_consts[37]))=o
f=c
g=n
j=o
goto d
k:switch l0-2{case 0:goto n
case 1:goto o
default:}
*(*int32)(unsafe.Add(a,_consts[37]))=d
goto f
o: *(*int32)(unsafe.Add(a,_consts[23]))=d
goto f
n: *(*int32)(unsafe.Add(a,_consts[28]))=d
goto e
}
func Fn4940(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,c,b,D,E,F,n,G,H,I,h,i,J,K,L int32
var N,O,P,Q,R,j,o,S,T,U,V,W,f,p,q,X int32
var Y,g,Z,r,d,e,s,t,aa,u,v,ab,k,l,w,x int32
var ac,y,ad,ae,af,ag,z,A int32
var ah,ai,aj int64
B=m.G0
C=m.G4
if B-C<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
D= *_i32(a,uint32(l0)+28)
E=int32(*_u8(a,uint32(l0)+24))
F= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+36)=F
*_i32(a,uint32(b)+32)=c+ -12
*_i32(a,uint32(b)+40)=c+ -4
*_i32(a,uint32(b)+44)=c+ -8
if E==8{goto e
}
n=0
f:G=Fn11539(m,D,n,9510944,c+-32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
I= *_i32(a,uint32(b)+52)
h= *_i32(a,uint32(I))
i= *_i32(a,uint32(h-8))
if i==0{goto g
}
N= *_i32(a,uint32(i)+8)
if uint32(N)<=1{goto h
}
R= *_i32(a,uint32(b)+56)
j= *_i32(a,uint32(i))
o= *_i32(a,uint32(j))
S= *_i32(a,uint32(o)+4)
T= *_i32(a,uint32(S)+100)
U=m.T0[T].(func(*base.Module,int32)int32)(m,o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if R!=U{goto i
}
f= *_i32(a,uint32(b)+56)
p= *_i32(a,uint32(b)+60)
q= *_i32(a,uint32(j))
X= *_i32(a,uint32(q)+4)
Y= *_i32(a,uint32(X)+132)
g=m.T0[Y].(func(*base.Module,int32)int32)(m,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if g!=0{goto j
}
A=2
k: *_i32(a,uint32(l1)+8)=A
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
e:n=l0+16
goto f
a:return
g:J= *_i32(a,uint32(h)+16)
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(b))=K
Fn13876(m,0,9048228,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
h:O= *_i32(a,uint32(h)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b)+16)=P
Fn13876(m,0,9022407,c+-48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:Fn13879(m,8491124,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j:if f==0{goto c
}
r=0
if f!=1{goto l
}
l=r
m:w=p+l<<4
aj= *_i64(a,uint32(w))
x=g+l*24
ac= *_i32(a,uint32(w)+8)
*_i32(a,uint32(x)+8)=ac
*_i64(a,uint32(x))=aj
c:y= *_i32(a,uint32(j))
ad= *_i32(a,uint32(y)+4)
ae= *_i32(a,uint32(ad)+68)
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,y,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto n
}
z=3
o:A=z
goto k
l:d=p
e=g
s=r
p:ah= *_i64(a,uint32(d))
t=8
aa= *_i32(a,uint32(d+t))
*_i32(a,uint32(e+t))=aa
*_i64(a,uint32(e))=ah
ai= *_i64(a,uint32(d+16))
u=32
v=24
ab= *_i32(a,uint32(d+v))
*_i32(a,uint32(e+u))=ab
*_i64(a,uint32(e+v))=ai
k=s+2
if f&-2!=k{d=d+u
e=e+48
s=k
goto p
}
if f&1==0{goto c
}
l=k
goto m
n:z=2
goto o
}
func Fn5389(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,y,b,h,z,c,i,j,A,B,C,f,D,k,E,F int32
var l,n,o,p,q,r,s,G,d,H,I,J,K,L,t,N int32
var u,O,P,v,Q,g,R,S,T,U,V,W int32
var X,Y,Z,w,x int64
e=0
y=m.G0
b=y-96
m.G0=b
*_i64(a,uint32(b)+16)=2
base.MemoryFill(m,b+24,e,int32(72))
h= *_i32(a,uint32(l0)+28)
if h&-2!=2{goto f
}
c=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=6{goto g
}
C= *_i32(a,uint32(c))
*_i32(a,uint32(b)+64)=C
d:if h==2{goto c
}
f=l0+80
D=int32(*_u8(a,uint32(l0)+88))
if D==4{goto h
}
k=3
E=Fn11526(m,f,b+16,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
l=f
n=k
o=9
i:p=o
q=l
r=n
s=0
j:Fn11503(m,p,r,0,s,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+96
return
c:d= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(d-32))
if H==0{goto k
}
L=int32(*_u8(a,uint32(d-82)))
if L&16!=0{goto l
}
Z= *_i64(a,uint32(b)+16)
*_u32(a,uint32(b)+88)=uint32(Z)
u= *_i32(a,uint32(b)+64)
if u!=0{goto m
}
w= *_i64(a,uint32(b)+56)
if w<=0{goto n
}
x=w-1
o: *_i64(a,uint32(b)+56)=x
v= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+32)=v
Q= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+28)=Q
g= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+24)=g
if v&65280!=0{goto p
}
q:S=Fn5376(m,b+24,d-96,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto r
}
*_i32(a,uint32(l1)+8)=3
goto b
f:Fn11502(m,2,3)
a=m.M
z=m.ExcPending
if z==0{l=e
n=e
o=1
goto i
}
a:return
g:if i==4{goto s
}
j=1
A=Fn11533(m,c,b- -64,b+56,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto d
}
p=9
q=c
r=j
s=28
goto j
s:X= *_i64(a,uint32(c))
*_i64(a,uint32(b)+56)=X
goto d
h:Y= *_i64(a,uint32(f))
*_i64(a,uint32(b)+16)=Y
goto c
k:I= *_i32(a,uint32(d)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b))=J+20
Fn13876(m,0,9022203,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
l:t=0
Fn13876(m,t,8852646,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
n:Fn11511(m,1,9426023,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
m:O= *_i32(a,uint32(u)+16)
if O!=0{x= -1
goto o
}
Fn11516(m,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
p:R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+1
goto q
r:U=int32(*_u8(a,uint32(b)+32))
if U!=0{goto t
}
e: *_i32(a,uint32(l1)+8)=2
goto b
t:Fn13803(m,b+24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto e
goto e
}
func Fn5559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,j,u,v,k,w,x,y,z,A,n,B,C,D,E int32
var F,o,G,H,c,I,e,J,p,K,L,N,O,h,P,q int32
var Q,l,R,S,T,U,d,V,f,W,r,X,Y,Z,aa,i int32
var ab,s,t int32
var ac int64
var ad float64
b= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(b)+4)
if g!=0{goto f
}
t=0
g:return t
f:j=0
if g==j{k=j
goto c
}
u= *_i32(a,uint32(g)+120)
if u==0{k=j
goto c
}
v=int32(*_u16(a,uint32(g)+144))
k=v
c:if k<=l1{goto h
}
y= *_i32(a,uint32(b)+4)
z=Fn23019(m,y,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
switch z-1{case 0:goto i
case 1:goto j
default:case 3:goto k
case 4:goto l
}
Q= *_i32(a,uint32(b)+4)
l=Fn22923(m,Q,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l==0{goto m
}
U= *_i32(a,uint32(b)+4)
d=Fn23017(m,U,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if 2<=uint32(d){goto n
}
if d==0{goto o
}
Z=int32(*_u8(a,uint32(l)))
aa= *_i32(a,uint32(Z<<2)+uint32(_consts[39]))
i=aa
d: *_i32(a,uint32(l2))=i
ab= *_i32(a,uint32(i)+4)
if ab&64!=0{goto p
}
s=262
q: *_i32(a,uint32(l2)+8)=s
b:t=1
goto g
h:w= *_i32(a,uint32(l0)+64)
Fn5529(m,w,l0,9121568,266)
a=m.M
x=m.ExcPending
if x==0{return 0
}
a:return 0
k:F= *_i32(a,uint32(b)+4)
o=Fn23016(m,F,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+4)
c=Fn23017(m,H,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 2<=uint32(c){goto r
}
if c==0{goto s
}
N=int32(*_u8(a,uint32(o)))
O= *_i32(a,uint32(N<<2)+uint32(_consts[39]))
h=O
e: *_i32(a,uint32(l2))=h
P= *_i32(a,uint32(h)+4)
if P&64!=0{goto t
}
q=262
u: *_i32(a,uint32(l2)+8)=q
goto b
j:D= *_i32(a,uint32(b)+4)
ad=Fn23018(m,D,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l2)+8)=5
*_f64(a,uint32(l2))=ad
goto b
i:B= *_i32(a,uint32(b)+4)
ac=Fn22902(m,B,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=ac
goto b
l:n=1
*_i32(a,uint32(l2)+8)=n
return n
r:e=Fn11465(m,c,1,24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if c!=0{goto v
}
w:K=0
*_u8(a,uint32(c+p))=uint8(K)
h=e
goto e
v:base.MemoryCopy(m,p,o,c)
goto w
s:L= *(*int32)(unsafe.Add(a,_consts[14]))
h=L
goto e
t:q=6
goto u
m:S= *_i32(a,uint32(l0)+64)
Fn5529(m,S,l0,9121568,305)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return 0
n:f=Fn11465(m,d,1,24)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
r=f+20
if d!=0{goto x
}
y:X=0
*_u8(a,uint32(d+r))=uint8(X)
i=f
goto d
x:base.MemoryCopy(m,r,l,d)
goto y
o:Y= *(*int32)(unsafe.Add(a,_consts[14]))
i=Y
goto d
p:s=6
goto q
}
func Fn5634(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,d,f,k,p,q,r,s,U,V,t,W,u,g,e,X int32
var v,Y,l,n,w,x,y,h,z,i,A,Z,B,C,D,E int32
var aa,ab,ac,j,ad,c,o,ae,F,G,af,ag,ah,ai,aj,ak int32
var H,I,al,J,K,am,an,ao,L,b,ap,N,O,aq,P,ar int32
var Q,as,R,at int32
var S int64
T=m.G0
d=T-16
m.G0=d
f= *_i32(a,uint32(l0)+28)
if uint32(f)<=2{goto i
}
Fn11502(m,0,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:m.G0=d+16
return
e:if c!=0{goto j
}
Q=Fn36693(m,o)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if Q==0{goto k
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(Q)
goto c
i:if f!=0{goto l
}
q=0
m:r= *(*int32)(unsafe.Add(a,_consts[40]))
s=0
Fn10898(m,s,8192,9042920,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if r!=0{goto n
}
t=0
Fn13876(m,t,8505735,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
f:Fn11510(m,1,9073643,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
g:u= *_i32(a,uint32(k))
g= *_i32(a,uint32(u)+16)
e= *(*int32)(unsafe.Add(a,_consts[41]))
if g!=e{goto o
}
B=u
p:C= *_i32(a,uint32(B-16))
if C!=0{goto q
}
E=0
Fn13876(m,E,9048978,E)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
r:if p&255!=8{goto f
}
goto g
l:k=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if f!=1{goto r
}
if p&255==8{goto g
}
q=k
goto m
a:return
n:V= *_i32(a,uint32(r-16))
c=q
o=V
goto e
o:X=int32(*_u8(a,uint32(e)+16))
if X&1!=0{goto s
}
y=g
t:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==e)
if h==e{i=z
goto d
}
if h!=0{y=h
goto t
}
i=z
d:A=i
u:if A==0{goto f
}
Z= *_i32(a,uint32(k))
B=Z
goto p
s:v= *_i32(a,uint32(g)+312)
if v==0{goto v
}
Y= *_i32(a,uint32(g)+328)
l=Y
n=v-1
w:w= *_i32(a,uint32(l))
x=base.B2i32(w==e)
if w==e{i=x
goto d
}
if n!=0{l=l+4
n=n-1
goto w
}
i=x
goto d
v:A=0
goto u
q:if f==2{goto x
}
D=0
y:c=D
o=C
goto e
x:D=l0- -64
goto y
j:ae=int32(*_u8(a,uint32(c)+8))
switch ae-4{case 0:goto z
default:case 2:goto A
}
H=int32(*_u8(a,uint32(c)+8))
if H==10{goto B
}
J=c
K=H
C:switch K&255-2{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8,9,13,15:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 14:goto P
case 16:goto Q
case 17:goto R
default:L=8793884
}
S:b=L
b: *_i32(a,uint32(d))=b
Fn13878(m,8752249,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
h:O=Fn36694(m,o,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if O==0{goto T
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(O)
goto c
U:N=base.I32_wrap_i64(S)
goto h
z:S= *_i64(a,uint32(c))
if 0<=S{goto U
}
Fn13880(m,9047217,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
A:F= *_i32(a,uint32(c))
G=F+20
af=Fn37980(m,G,d+12,10)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(d)+12)
ai= *_i32(a,uint32(F)+16)
if ah==G+ai{N=af
goto h
}
Fn13880(m,9047217,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
Q:L=8787396
goto S
E:b=8879606
goto b
D:b=8905609
goto b
L:base.Wasm_trap_unreachable()
for{}
R:b=8524527
goto b
P:b=9023364
goto b
O:b=9017202
goto b
I:b=8423666
goto b
N:b=8952703
goto b
M:b=8952984
goto b
K:b=8987399
goto b
H:b=8850815
goto b
G:b=8524692
goto b
F:b=8482294
goto b
J:am= *_i32(a,uint32(J))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
b=ao+20
goto b
B:I= *_i32(a,uint32(c))
al=int32(*_u8(a,uint32(I)+16))
J=I+8
K=al
goto C
T:P=0
Fn10898(m,P,2,8522329,P)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
k:R=0
Fn10898(m,R,2,8522329,R)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn5935(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,H,b,f,I,c,J,p,q,K,r,d,L,N,s,g int32
var O,t,P,Q,h,R,u,S,T,i,U,v,V,W,j,k int32
var l,n,o,w,x,y,z,X,A,Y,Z,aa,B,ab,C,ac int32
var ad,D,ae int32
var E,af,ag,ah,F,ai,aj,G int64
e=0
E=0
H=m.G0
b=H-32
m.G0=b
*_i64(a,uint32(b)+16)=E
*_i64(a,uint32(b)+8)=E
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967292{goto g
}
c=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto h
}
r= *_i32(a,uint32(c))
if r!=0{d=r
goto d
}
s=0
i:g=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==4{goto j
}
t=2
P=Fn11526(m,g,b+24,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{j=g
k=t
goto e
}
k:if f==2{goto b
}
h=l0+80
R=int32(*_u8(a,uint32(l0)+88))
if R==4{goto l
}
u=3
S=Fn11526(m,h,b+16,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{j=h
k=u
goto e
}
m:if f!=4{goto b
}
i=l0+96
U=int32(*_u8(a,uint32(l0)+104))
if U==4{goto n
}
v=4
V=Fn11526(m,i,b+8,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto b
}
j=i
k=v
e:l=j
n=k
o=0
f:w=l
x=o
y=n
z=9
o:Fn11503(m,z,y,0,x,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:m.G0=b+32
return
b:A=s+20
Y=Fn10878(m,A,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto p
}
F= *_i64(a,uint32(b)+24)
if F&24576!=0{goto q
}
G=F
r:C=base.I32_wrap_i64(G)
if C&61440==4096{goto s
}
*(*int32)(unsafe.Add(a,_consts[42]))=63
D= -1
t:if D<0{goto u
}
*_i32(a,uint32(l1)+8)=3
goto c
g:Fn11502(m,2,4)
a=m.M
I=m.ExcPending
if I==0{w=e
x=e
y=e
z=1
goto o
}
a:return
d:L= *_i32(a,uint32(d)+16)
N=Fn37997(m,d+20)
a=m.M
if L==N{s=d
goto i
}
l=c
n=1
o=16
goto f
h:p=1
q=Fn11520(m,c,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if q!=0{d=q
goto d
}
l=c
n=p
o=16
goto f
j:af= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=af
goto k
l:ag= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=ag
goto m
n:ah= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=ah
goto b
p: *_i32(a,uint32(l1)+8)=2
goto c
q:ai= *_i64(a,uint32(b)+16)
if ai==0{goto v
}
B=0
Fn10898(m,B,2,9081614,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
aj= *_i64(a,uint32(b)+24)
G=aj
goto r
v:Fn11511(m,3,8597308,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
s:ac=Fn14100(m,A,C&-61441)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
D=ac
goto t
u: *_i32(a,uint32(l1)+8)=2
ae= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[43]))=ae
goto c
}
func Fn5969(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,I,aO,o,i,c,y,J,j,z,p,A,k,e,K,L int64
var q,N,O,P,Q,R,S,l,r,f,T,U,s,V,W,X int64
var Y,Z,t,g,aa,ab,u,ac,ad,ae,af,ag,ah,n,B,C int64
var D,ai,aj,ak,al,am,an,E,aP,F,aQ,aR,ao,ap,aS,aT int64
var aq,ar,as,at,v,G,aU,h,au,av,w,aw,ax,ay,az,aA int64
var aB,aC,aV int64
var aW,b,aX,x,aD,aY,aE,aZ,H,a0,aF,a1,a2,aG,aH,aI int32
var aJ,a3,a4,aK,aL,a5,aM,aN int32
_=a5
d=0
aW=m.G0
b=aW-96
m.G0=b
aX= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(aX-4))
*_i64(a,uint32(b)+88)=d
aD=1
aY= *_i32(a,uint32(l0)+28)
if aY!=aD{goto d
}
H=l0+48
a0=int32(*_u8(a,uint32(l0)+56))
if a0==4{goto e
}
aF=1
a1=Fn11526(m,H,b+88,aF)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto f
}
aG=aF
aH=H
aI=9
g:aJ=0
Fn11503(m,aI,aG,aJ,aJ,aH)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
b:m.G0=b+96
return
c:if o<0{goto h
}
if o==0{goto i
}
i=2549297995355413924
c=4865540595714422341
y=o
J=d
j=d
z=d
p=1
A=6364136223846793005
k=1442695040888963407
j:aK=b+48
e=32
K=int64(uint64(j)>>(uint(e)%64))
L=int64(uint64(c)>>(uint(e)%64))
q=4294967295
N=j&q
O=c&q
P=N*O
Q=int64(uint64(P)>>(uint(e)%64))+N*L
R=O*K+Q&q
*_i64(a,uint32(aK)+8)=c*z+i*j+K*L+int64(uint64(Q)>>(uint(e)%64))+int64(uint64(R)>>(uint(e)%64))
*_i64(a,uint32(aK))=P&q|R<<(uint(e)%64)
aL=b+16
S=1
l=y&S
a5=base.B2i32(l==0)
if l==0{goto k
}
r=c
l:f=32
T=int64(uint64(p)>>(uint(f)%64))
U=int64(uint64(r)>>(uint(f)%64))
s=4294967295
V=p&s
W=r&s
X=V*W
Y=int64(uint64(X)>>(uint(f)%64))+V*U
Z=W*T+Y&s
*_i64(a,uint32(aL)+8)=r*J+(0-l)&i*p+T*U+int64(uint64(Y)>>(uint(f)%64))+int64(uint64(Z)>>(uint(f)%64))
*_i64(a,uint32(aL))=X&s|Z<<(uint(f)%64)
aM=b+32
t=c+1
g=32
aa=int64(uint64(k)>>(uint(g)%64))
ab=int64(uint64(t)>>(uint(g)%64))
u=4294967295
ac=k&u
ad=t&u
ae=ac*ad
af=int64(uint64(ae)>>(uint(g)%64))+ac*ab
ag=ad*aa+af&u
*_i64(a,uint32(aM)+8)=t*A+(i+base.I64_extend_i32_u(base.B2i32(t==0)))*k+aa*ab+int64(uint64(af)>>(uint(g)%64))+int64(uint64(ag)>>(uint(g)%64))
*_i64(a,uint32(aM))=ae&u|ag<<(uint(g)%64)
aN=b- -64
ah=c*i
n=32
B=int64(uint64(c)>>(uint(n)%64))
C=4294967295
D=c&C
ai=D*D
aj=D*B
ak=int64(uint64(ai)>>(uint(n)%64))+aj
al=aj+ak&C
*_i64(a,uint32(aN)+8)=ah+ah+B*B+int64(uint64(ak)>>(uint(n)%64))+int64(uint64(al)>>(uint(n)%64))
*_i64(a,uint32(aN))=ai&C|al<<(uint(n)%64)
am= *_i64(a,uint32(b)+48)
an=am+k
if l==0{goto m
}
E=an
n:aP= *_i64(a,uint32(b)+56)
if l==0{goto o
}
F=base.I64_extend_i32_u(base.B2i32(uint64(an)<uint64(am)))+(aP+A)
p:aQ= *_i64(a,uint32(b)+72)
aR= *_i64(a,uint32(b)+64)
ao= *_i64(a,uint32(b)+24)
ap= *_i64(a,uint32(b)+16)
aS= *_i64(a,uint32(b)+40)
aT= *_i64(a,uint32(b)+32)
aq=int64(uint64(y)>>1)
if aq!=0{i=aQ
c=aR
y=aq
J=ao
j=E
z=F
p=ap
A=aS
k=aT
goto j
}
ar=ao
as=E
at=F
v=ap
q:G= *_i64(a,uint32(x))
aU= *_i64(a,uint32(x)+8)
h=32
au=int64(uint64(v)>>(uint(h)%64))
av=int64(uint64(G)>>(uint(h)%64))
w=4294967295
aw=v&w
ax=G&w
ay=aw*ax
az=int64(uint64(ay)>>(uint(h)%64))+aw*av
aA=ax*au+az&w
*_i64(a,uint32(b)+8)=G*ar+aU*v+au*av+int64(uint64(az)>>(uint(h)%64))+int64(uint64(aA)>>(uint(h)%64))
*_i64(a,uint32(b))=ay&w|aA<<(uint(h)%64)
aB= *_i64(a,uint32(b))
aC=aB+as
*_i64(a,uint32(x))=aC
aV= *_i64(a,uint32(b)+8)
*_i64(a,uint32(x)+8)=base.I64_extend_i32_u(base.B2i32(uint64(aC)<uint64(aB)))+(aV+at)
goto b
f:aO= *_i64(a,uint32(b)+88)
o=aO
goto c
d:aE=1
Fn11502(m,aE,aE)
a=m.M
aZ=m.ExcPending
if aZ==0{aG=0
aH=0
aI=aD
goto g
}
a:return
e:I= *_i64(a,uint32(H))
*_i64(a,uint32(b)+88)=I
o=I
goto c
h:Fn11511(m,1,9434711,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
i:ar=d
as=d
at=d
v=1
goto q
k:r=S
goto l
m:E=j
goto n
o:F=z
goto p
}
func Fn6386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,K,b,r,L,s,N,t,O,u,v,w,x,P,e,y int32
var Q,R,z,S,A,c,B,f,C,T,U,g,D,E,V,W int32
var F,X,Y,d,h,Z,l,aa,n,G,i,ab,H,o,j,p int32
var ac,ad,ae,I,af,ag,q int32
var ah,J int64
k=0
K=m.G0
b=K-16
m.G0=b
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
r=1
L= *_i32(a,uint32(l0)+28)
if L!=r{goto e
}
t=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==7{goto f
}
u=9
v=t
w=6
x=1
g:Fn11503(m,u,x,0,w,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
q= -1
b:m.G0=b+16
return q
f:e= *_i32(a,uint32(t))
y= *_i32(a,uint32(e)+24)
if y==0{q= -1
goto b
}
Q=Fn37997(m,l2)
a=m.M
Fn6483(m,b,y<<1,l2,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
z= *_i32(a,uint32(e)+20)
if z!=0{goto h
}
i:af= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=af
ag= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=ag
q=0
goto b
e:s=1
Fn11502(m,s,s)
a=m.M
N=m.ExcPending
if N==0{u=r
v=k
w=k
x=0
goto g
}
a:return 0
h:S= *_i32(a,uint32(e)+16)
A=0
c=S
B=A
f=A
C=z
j:T=int32(*_u8(a,uint32(e)+8))
if T&4!=0{goto k
}
U= *_i32(a,uint32(c)+24)
ah= *_i64(a,uint32(c)+16)
g=U
D=f
J=ah
E=c+32
l:V=int32(*_u8(a,uint32(c)+8))
switch V{case 0:goto m
default:F=c
case 10:goto n
}
o:if g!=0{goto p
}
Y=m.G0
d=Y-80
m.G0=d
*_i64(a,uint32(d))=J
h=Fn11088(m,d+16,64,9012999,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
l= *_i32(a,uint32(l1)+136)
if l==0{goto q
}
aa= *_i32(a,uint32(l)+16)
n=aa+h
G=1
i=Fn11470(m,n+G,G)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
H= *_i32(a,uint32(l1)+136)
o= *_i32(a,uint32(H)+16)
if o!=0{goto r
}
s:if h==0{j=i
p=n
goto c
}
base.MemoryCopy(m,o+i,d+16,h)
j=i
p=n
c:Fn6484(m,b,j,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l!=0{goto t
}
d:m.G0=d+80
u:Fn6523(m,b,F,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
m:I=C-1
if I!=0{c=E
B=g
f=D
C=I
goto j
}
goto i
k:g=B
D=f+1
J=base.I64_extend_i32_u(f)
E=c+16
goto l
n:W= *_i32(a,uint32(c))
F=W+8
goto o
p:Fn6526(m,b,g,l1,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto u
q:j=d+16
p=h
goto c
r:base.MemoryCopy(m,i,H+20,o)
goto s
t:Fn11415(m,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
goto d
}
func Fn6551(m*base.Module,l0 int32,l1 int32){a:=m.M
var bP,c,b,bQ,Q,bR,f,A,bS,bT,R,S,bU,aQ,bV,T int32
var U,bW,aR,V,j,k,bX,aS,bY,W,X,bZ,aT,aU,b0,Y int32
var Z,b1,aV,o,b2,aa,b3,b4,aW,B,aX,C,D,p,b5,aY int32
var b6,ab,ac,b7,aZ,b8,ad,ae,b9,a0,K,a1,q,af,E,d int32
var r,ca,a2,cb,ag,ah,cc,a3,cd,ai,aj,ce,a4,h,a5,cf int32
var cg,ak,al,ch,a6,am,an,ci,a7,s,F,G,t,cj,a8,ck int32
var ao,ap,cl,a9,cm,aq,ar,cn,ba,L,bb,u,v,g,co,N int32
var H,as,bc,bd,be,cp,bf,bg,bh,bi,bj,at,bk,bl,bm,bn int32
var cq,bo,au,bp,cr,cs,ct,bq,cu,av,br,cv,cw,aw,O,cx int32
var ax,ay,I,bs,az,bt,bu,bv,aA,cy,bw,bx,by,cz,w,cA int32
var cB,cC,cD,e,x,cE,bz,cF,aB,aC,cG,bA,cH,aD,aE,cI int32
var bB,i,bC,cJ,cK,aF,aG,cL,bD,aH,aI,cM,bE,y,l,n int32
var cN,bF,cO,aJ,aK,cP,bG,bH,cQ,aL,aM,cR,bI,z,cS,aN int32
var cT,cU,bJ,J,bK,cV,bL,cW,bM,cX,cY int32
var cZ float64
var bN,aO,bO,aP,P,c0 int64
_,_,_,_=b2,cA,cC,cS
bP=m.G0
c=bP-32
m.G0=c
b= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(b)+24)
Q=Fn13257(m,int32(uint32(bQ)>>1))
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
f=b+32
A= *_i32(a,uint32(b)+20)
bS=int32(*_u8(a,uint32(b)+8))
if bS&4!=0{goto A
}
if A!=0{goto B
}
*_i32(a,uint32(f))=0
q:j= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(f))
bX= *_i32(a,uint32(b)+8)
aS=bX&4
if aS==0{goto C
}
aU=3
if uint32(j)<=uint32(k){B=aU
goto j
}
b0= *_i32(a,uint32(b)+16)
Y=k
Z=b0+k<<4+8
D:b1=int32(*_u8(a,uint32(Z)))
if b1!=0{o=Y
goto m
}
aV=Y+1
if j!=aV{Y=aV
Z=Z+16
goto D
}
B=aU
j:aX=B
E:if aX!=3{goto r
}
F:cV=int32(*_u8(a,uint32(l0)+9))
if cV==0{goto s
}
bL= *_i32(a,uint32(l0))
cW= *_i32(a,uint32(bL))
bM=cW-1
*_i32(a,uint32(bL))=bM
if bM!=0{goto s
}
cX= *_i32(a,uint32(l0))
Fn13802(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
s: *_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=Q
m.G0=c+32
return
a:return
n: *_i32(a,uint32(f))=V
goto q
t:V=A
goto n
B:bV= *_i32(a,uint32(b)+16)
T=0
U=bV+8
G:bW=int32(*_u8(a,uint32(U)))
if bW!=0{V=T
goto n
}
aR=T+1
if A!=aR{T=aR
U=U+32
goto G
}
goto t
H:bT= *_i32(a,uint32(b)+16)
R=0
S=bT+8
I:bU=int32(*_u8(a,uint32(S)))
if bU!=0{V=R
goto n
}
aQ=R+1
if A!=aQ{R=aQ
S=S+16
goto I
}
goto t
A:if A!=0{goto H
}
*_i32(a,uint32(f))=0
goto q
m:b2=base.B2i32(uint32(j)<=uint32(o))
if uint32(j)<=uint32(o){goto J
}
aa=2
K:if aS!=0{B=aa
goto j
}
if uint32(j)<=uint32(o){B=aa
goto j
}
b3= *_i32(a,uint32(b)+16)
b4= *_i32(a,uint32(b3+o<<5)+24)
if b4!=0{goto L
}
aW=2
M:B=aW
goto j
C:if uint32(j)<=uint32(k){o=k
goto m
}
bY= *_i32(a,uint32(b)+16)
W=k
X=bY+k<<5+8
N:bZ=int32(*_u8(a,uint32(X)))
if bZ!=0{o=W
goto m
}
aT=W+1
if j!=aT{W=aT
X=X+32
goto N
}
aX=3
goto E
J:aa=3
goto K
L:aW=1
goto M
r:C=0
D= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(f))
b5= *_i32(a,uint32(b)+8)
aY=b5&4
if aY!=0{goto O
}
if uint32(D)<=uint32(p){q=C
goto b
}
b8= *_i32(a,uint32(b)+16)
ad=p
ae=b8+p<<5+8
P:b9=int32(*_u8(a,uint32(ae)))
if b9!=0{K=ad
goto u
}
a0=ad+1
if D!=a0{ad=a0
ae=ae+32
goto P
}
q=C
b:af=q
Q:if af==0{goto o
}
E= *_i32(a,uint32(af))
d= *_i32(a,uint32(b)+20)
r= *_i32(a,uint32(f))
ca= *_i32(a,uint32(b)+8)
a2=ca&4
if a2!=0{goto R
}
if uint32(d)<=uint32(r){goto c
}
cd= *_i32(a,uint32(b)+16)
ai=r
aj=cd+r<<5+8
S:ce=int32(*_u8(a,uint32(aj)))
if ce!=0{h=ai
goto v
}
a4=ai+1
if d!=a4{ai=a4
aj=aj+32
goto S
}
c:F=0
G= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(f))
cj= *_i32(a,uint32(b)+8)
a8=cj&4
if a8!=0{goto T
}
if uint32(G)<=uint32(t){u=F
goto d
}
cm= *_i32(a,uint32(b)+16)
aq=t
ar=cm+t<<5+8
U:cn=int32(*_u8(a,uint32(ar)))
if cn!=0{L=aq
goto w
}
ba=aq+1
if G!=ba{aq=ba
ar=ar+32
goto U
}
u=F
d:v=u
V:if v==0{goto o
}
g= *_i32(a,uint32(v))
switch l1-1{case 0:goto W
case 1:goto X
default:}
Y:cs=int32(*_u8(a,uint32(v)+8))
if cs!=10{goto Z
}
av= *_i32(a,uint32(g)+8)
br= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c)+16)=br
cv= *_i32(a,uint32(g)+12)
*_i32(a,uint32(c)+12)=cv
*_i32(a,uint32(c)+8)=av
if br&65280==0{goto e
}
cw= *_i32(a,uint32(av))
*_i32(a,uint32(av))=cw+1
e:aw=int32(*_i8(a,uint32(E)+20))
if 57<aw{goto k
}
O= *_i32(a,uint32(E)+16)
if aw<=47{goto aa
}
ab:ax=E+20
ay=c+24
I=0
bs=int32(*_u8(a,uint32(ax)))
az=base.B2i32(bs==45)
bt=ax+az
bN=int64(*_i8(a,uint32(bt)))
if base.B2i32(1<uint32(O))&base.B2i32(bN==48)!=0{w=I
goto f
}
if 19<O-az{w=I
goto f
}
aO=bN-48
*_i64(a,uint32(ay))=aO
if bs==45{goto ac
}
bu=1
ad:if O!=bu{goto ae
}
P=aO
af:cz=int32(*_u8(a,uint32(ax)))
if cz==45{goto ag
}
if P<0{w=I
goto f
}
ah:w=1
f:if w==0{goto k
}
c0= *_i64(a,uint32(c)+24)
cA=Fn13303(m,Q,c0,c+8)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
o:e= *_i32(a,uint32(b)+20)
x= *_i32(a,uint32(f))
cE= *_i32(a,uint32(b)+8)
bz=cE&4
if bz!=0{goto ai
}
if uint32(e)<=uint32(x){goto g
}
cH= *_i32(a,uint32(b)+16)
aD=x
aE=cH+x<<5+8
aj:cI=int32(*_u8(a,uint32(aE)))
if cI!=0{i=aD
goto x
}
bB=aD+1
if e!=bB{aD=bB
aE=aE+32
goto aj
}
g:l= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(f))
cN= *_i32(a,uint32(b)+8)
bF=cN&4
if bF==0{goto ak
}
bH=3
if uint32(l)<=uint32(n){J=bH
goto l
}
cQ= *_i32(a,uint32(b)+16)
aL=n
aM=cQ+n<<4+8
al:cR=int32(*_u8(a,uint32(aM)))
if cR!=0{z=aL
goto p
}
bI=aL+1
if l!=bI{aL=bI
aM=aM+16
goto al
}
J=bH
l:bK=J
am:if bK!=3{goto r
}
goto F
u:if uint32(D)<=uint32(K){q=C
goto b
}
a1= *_i32(a,uint32(b)+16)
if aY!=0{goto an
}
q=a1+K<<5
goto b
O:if uint32(D)<=uint32(p){q=C
goto b
}
b6= *_i32(a,uint32(b)+16)
ab=p
ac=b6+p<<4+8
ao:b7=int32(*_u8(a,uint32(ac)))
if b7!=0{K=ab
goto u
}
aZ=ab+1
if D!=aZ{ab=aZ
ac=ac+16
goto ao
}
q=C
goto b
an:af=a1+K<<4
goto Q
v:if uint32(d)<=uint32(h){goto c
}
a5=d-1
if a2!=0{goto ap
}
if h==a5{s=d
goto h
}
cg= *_i32(a,uint32(b)+16)
am=cg+h<<5+40
an=h+1
aq:ci=int32(*_u8(a,uint32(am)))
if ci==0{goto ar
}
s=an
h: *_i32(a,uint32(f))=s
goto c
R:if uint32(d)<=uint32(r){goto c
}
cb= *_i32(a,uint32(b)+16)
ag=r
ah=cb+r<<4+8
as:cc=int32(*_u8(a,uint32(ah)))
if cc!=0{h=ag
goto v
}
a3=ag+1
if d!=a3{ag=a3
ah=ah+16
goto as
}
goto c
at:ak=cf+h<<4+24
al=h+1
au:ch=int32(*_u8(a,uint32(ak)))
if ch==0{goto av
}
s=al
goto h
ap:if h==a5{s=d
goto h
}
cf= *_i32(a,uint32(b)+16)
goto at
av:a6=al+1
if a6!=d{ak=ak+16
al=a6
goto au
}
s=d
goto h
ar:a7=an+1
if a7!=d{am=am+32
an=a7
goto aq
}
s=d
goto h
w:if uint32(G)<=uint32(L){u=F
goto d
}
bb= *_i32(a,uint32(b)+16)
if a8!=0{goto aw
}
u=bb+L<<5
goto d
T:if uint32(G)<=uint32(t){u=F
goto d
}
ck= *_i32(a,uint32(b)+16)
ao=t
ap=ck+t<<4+8
ax:cl=int32(*_u8(a,uint32(ap)))
if cl!=0{L=ao
goto w
}
a9=ao+1
if G!=a9{ao=a9
ap=ap+16
goto ax
}
u=F
goto d
aw:v=bb+L<<4
goto V
X:cZ=Fn37967(m,g+20)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_f64(a,uint32(c)+8)=cZ
goto e
W:co= *_i32(a,uint32(g)+16)
if co==0{goto Y
}
N=g+21
y:H=N+1
as=int32(*_i8(a,uint32(N)))
bc=as&255
if bc==32{N=H
goto y
}
if 4294967290<uint32(as-14){N=H
goto y
}
bd=1
switch bc-43{case 0:be=bd
goto z
default:case 2:goto ay
}
bf=H-1
bg=as
bh=bd
az:bi=0
bj=bg-48
if uint32(bj)<=9{goto aA
}
au=bi
aB:if bh!=0{goto aC
}
bp=au
aD: *_i32(a,uint32(c)+16)=4
*_i64(a,uint32(c)+8)=base.I64_extend_i32_s(bp)
goto e
z:cp=int32(*_i8(a,uint32(H)))
bf=H
bg=cp
bh=be
goto az
ay:be=0
goto z
aA:at=bf+1
bk=bj
bl=bi
aE:bm=10
bn=bl*bm-bk
cq=int32(*_i8(a,uint32(at)))
bo=cq-48
if uint32(bo)<uint32(bm){at=at+1
bk=bo
bl=bn
goto aE
}
au=bn
goto aB
aC:bp=0-au
goto aD
Z: *_i32(a,uint32(c)+8)=g
ct= *_i32(a,uint32(v)+4)
bq= *_i32(a,uint32(v)+8)
*_i32(a,uint32(c)+16)=bq
*_i32(a,uint32(c)+12)=ct
if bq&65280==0{goto e
}
cu= *_i32(a,uint32(g))
*_i32(a,uint32(g))=cu+1
goto e
k:cC=Fn13286(m,Q,E,c+8)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto o
aa:if aw!=45{goto k
}
cx=int32(*_u8(a,uint32(E)+21))
if uint32((cx-58)&255)<246{goto k
}
goto ab
ac:bu=2
goto ad
ae:bv=az^ -1+O
bO=aO
aA=bt+1
aF:cy=int32(*_u8(a,uint32(aA)))
bw=cy-48
if 9<uint32(bw&255){w=I
goto f
}
aP=bO*10+base.I64_extend_i32_u(bw)&255
*_i64(a,uint32(ay))=aP
bx=1
by=bv-bx
if by!=0{bv=by
bO=aP
aA=aA+bx
goto aF
}
P=aP
goto af
ag:if P-1<0{w=I
goto f
}
*_i64(a,uint32(ay))=0-P
goto ah
x:if uint32(e)<=uint32(i){goto g
}
bC=e-1
if bz!=0{goto aG
}
if i==bC{y=e
goto i
}
cK= *_i32(a,uint32(b)+16)
aH=cK+i<<5+40
aI=i+1
aH:cM=int32(*_u8(a,uint32(aH)))
if cM==0{goto aI
}
y=aI
i: *_i32(a,uint32(f))=y
goto g
ai:if uint32(e)<=uint32(x){goto g
}
cF= *_i32(a,uint32(b)+16)
aB=x
aC=cF+x<<4+8
aJ:cG=int32(*_u8(a,uint32(aC)))
if cG!=0{i=aB
goto x
}
bA=aB+1
if e!=bA{aB=bA
aC=aC+16
goto aJ
}
goto g
aK:aF=cJ+i<<4+24
aG=i+1
aL:cL=int32(*_u8(a,uint32(aF)))
if cL==0{goto aM
}
y=aG
goto i
aG:if i==bC{y=e
goto i
}
cJ= *_i32(a,uint32(b)+16)
goto aK
aM:bD=aG+1
if bD!=e{aF=aF+16
aG=bD
goto aL
}
y=e
goto i
aI:bE=aI+1
if bE!=e{aH=aH+32
aI=bE
goto aH
}
y=e
goto i
p:cS=base.B2i32(uint32(l)<=uint32(z))
if uint32(l)<=uint32(z){goto aN
}
aN=2
aO:if bF!=0{J=aN
goto l
}
if uint32(l)<=uint32(z){J=aN
goto l
}
cT= *_i32(a,uint32(b)+16)
cU= *_i32(a,uint32(cT+z<<5)+24)
if cU!=0{goto aP
}
bJ=2
aQ:J=bJ
goto l
ak:if uint32(l)<=uint32(n){z=n
goto p
}
cO= *_i32(a,uint32(b)+16)
aJ=n
aK=cO+n<<5+8
aR:cP=int32(*_u8(a,uint32(aK)))
if cP!=0{z=aJ
goto p
}
bG=aJ+1
if l!=bG{aJ=bG
aK=aK+32
goto aR
}
bK=3
goto am
aN:aN=3
goto aO
aP:bJ=1
goto aQ
}
func Fn6620(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,b,B,h,o,p,k,i,q,l,e,C,D,E,F,G int32
var j,H,r,d,s,I,J,n,K,f,t,u,c,L,v,N int32
var O,w,P,x,Q,R,S,T,g,U,y,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,z int32
A=m.G0
b=A-16
m.G0=b
B= *_i32(a,uint32(l1)+20)
h= *_i32(a,uint32(l0))
o= *_i32(a,uint32(h))
p=base.I32_rem_u_s(B,o)
k= *_i32(a,uint32(l1)+16)
i=0
q=h
l=o
f:e= *_i32(a,uint32(q)+8)
if uint32(p)<uint32(i){j=l
goto e
}
C= *_i32(a,uint32(e)+4)
if uint32(C+i)<=uint32(p){j=l
goto e
}
D= *_i32(a,uint32(e))
E=Fn6590(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto g
}
G= *_i32(a,uint32(h))
j=G
e:H= *_i32(a,uint32(e)+4)
r=H+i
if uint32(r)<uint32(j){i=r
q=e
l=j
goto f
}
h:s=0
Fn10898(m,s,2,8953885,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:z= -1
i:m.G0=b+16
return z
j:Fn6616(m,d,h+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n= *_i32(a,uint32(d)+136)
if n==0{goto k
}
K= *_i32(a,uint32(n)+16)
f=K
t=n+20
l:u=f+k
c=Fn11462(m,(u+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
v=c+20
if f!=0{goto m
}
n:if k!=0{goto o
}
p: *_i32(a,uint32(b))=c
N=Fn6514(m,d,0,b+12,9263302,9223099,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w= *_i32(a,uint32(c)+4)
if w&64!=0{goto c
}
P= *_i32(a,uint32(c))
x=P-1
*_i32(a,uint32(c))=x
if x!=0{goto c
}
if w&128!=0{goto q
}
Fn11415(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:R= *_i32(a,uint32(b)+12)
S=Fn6489(m,d,R,N)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<=S{goto r
}
s:y=0
Fn10898(m,y,2,8653997,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+12)
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
g:d= *_i32(a,uint32(e))
if d!=0{goto j
}
goto h
a:return 0
k:f=17
t=23338592
goto l
m:base.MemoryCopy(m,v,t,f)
goto n
o:base.MemoryCopy(m,f+v,l1+20,k)
goto p
q:Fn38023(m,c)
a=m.M
goto c
t:Y= *_i32(a,uint32(b)+12)
Fn11415(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+8)
if aa!=2{goto d
}
ab=int32(*_u8(a,uint32(g)))
if ab!=58{goto d
}
ac=int32(*_u8(a,uint32(g)+1))
if ac&254!=48{goto d
}
Fn11415(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
z=0
goto i
r:g=Fn6501(m,d,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if g!=0{goto t
}
goto s
d:Fn11415(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
goto b
}
func Fn7170(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,d,o,p,q,L,g,N,r,s,t,u,O,v,w,P int32
var h,x,i,Q,y,z,R,A,B,C,D,S,b,c,T,e int32
var U,V,E,W,F,X,Y,G,Z,j,k,H,l,aa,ab,ac int32
var ad,ae,I,f,af,ag,J,n int32
_=ad
K=m.G0
d=K-16
m.G0=d
o= *_i32(a,uint32(l0)+28)
if l1!=0{goto g
}
v=1
if o!=v{goto h
}
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto d
}
i=l0+48
if x==6{goto i
}
y=1
z=Fn11520(m,i,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if z!=0{G=z
goto e
}
A=i
B=9
C=y
D=34
j:Fn11503(m,B,C,0,D,A)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=d+16
return
c: *_i32(a,uint32(n-8))=0
goto b
f:l=Fn12028(m,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if l==0{goto k
}
I= *_i32(a,uint32(H))
f= *_i32(a,uint32(l)+4)
*_i32(a,uint32(I)+32)=f
af=int32(*_u8(a,uint32(f)+4))
if af&64!=0{goto l
}
ag= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ag+1
J=262
m: *_i32(a,uint32(I)+40)=J
*_i32(a,uint32(k-16))=l
n=k
goto c
e:Z= *_i32(a,uint32(l0)+16)
j=G
k=Z
H=l0+16
goto f
d:b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+48)
if c==0{goto n
}
T= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(T)+4)
*_i32(a,uint32(b)+32)=e
U=int32(*_u8(a,uint32(e)+4))
if U&64!=0{goto o
}
V= *_i32(a,uint32(e))
*_i32(a,uint32(e))=V+1
E=262
p: *_i32(a,uint32(b)+40)=E
W= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b-16))=W
if l1==0{n=b
goto c
}
F=b-32
Fn13803(m,F)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=Y+1
*_i32(a,uint32(b-24))=776
*_i32(a,uint32(F))=c
n=b
goto c
g:p=1
if o!=p{goto q
}
N=int32(*_u8(a,uint32(l0)+56))
if N==8{goto d
}
r=1
s=9
t=l0+48
u=18
r:Fn11503(m,s,r,0,u,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
q:q=1
Fn11502(m,q,q)
a=m.M
L=m.ExcPending
if L==0{g=0
r=g
s=p
t=g
u=g
goto r
}
a:return
h:w=1
Fn11502(m,w,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=0
A=h
B=v
C=h
D=h
goto j
i:Q= *_i32(a,uint32(i))
G=Q
goto e
n:j=0
k=b
H=l0+16
goto f
o:E=6
goto p
k:ab= *(*int32)(unsafe.Add(a,_consts[13]))
if ab!=0{goto b
}
*_i32(a,uint32(d))=j
ac= *(*int32)(unsafe.Add(a,_consts[44]))
ad=Fn11991(m,ac,-1,8457296,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
l:J=6
goto m
}
func Fn7668(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,b,f,j,g,k,B,l,n,C,h,o,D,E,p int32
var F,q,G,H,I,J,r,K,e,s,t,L,N,u,O,v int32
var w,P,x,Q,y,R,S,d,z,T,i,U,V,W,X,Y int32
var Z,aa,ab,ac int64
A=m.G0
c=A-32
m.G0=c
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(b))
if f!=0{goto l
}
g= *_i32(a,uint32(b)+4)
if g==0{goto b
}
if l1==0{n=g
goto f
}
k=g
m:Fn38023(m,k)
a=m.M
b:h= *_i32(a,uint32(b)+8)
if h!=0{goto n
}
q= *_i32(a,uint32(b)+12)
if q==0{goto c
}
Fn13313(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l1==0{goto g
}
o:H= *_i32(a,uint32(b)+12)
Fn38023(m,H)
a=m.M
c:r= *_i32(a,uint32(b)+16)
if r!=0{goto p
}
v= *_i32(a,uint32(b)+28)
if v==0{goto d
}
w=b+28
Fn13313(m,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l1==0{y=w
goto h
}
x=w
q:Q= *_i32(a,uint32(x))
Fn38023(m,Q)
a=m.M
d:d= *_i32(a,uint32(b)+24)
if d==0{goto e
}
z= *_i32(a,uint32(b)+20)
if z==0{goto e
}
T= *_i32(a,uint32(z)+8)
if T!=1{goto e
}
i= *_i32(a,uint32(d))
if i==0{goto i
}
if l1!=0{goto r
}
Fn11415(m,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i:Z= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+24)=Z
aa= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+16)=aa
Fn7672(m,c+16,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
ab= *_i64(a,uint32(d)+32)
*_i64(a,uint32(c)+8)=ab
ac= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c))=ac
Fn7672(m,c,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l1==0{goto s
}
Fn38023(m,d)
a=m.M
Fn38023(m,b)
a=m.M
j:m.G0=c+32
return
f:Fn11415(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
t:Fn11415(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(b)+4)
if l==0{goto b
}
n=l
goto f
l:if l1==0{goto t
}
Fn38023(m,f)
a=m.M
j= *_i32(a,uint32(b)+4)
if j!=0{k=j
goto m
}
goto b
a:return
g:I= *_i32(a,uint32(b)+12)
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
n:if l1!=0{goto u
}
Fn11415(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p= *_i32(a,uint32(b)+12)
if p==0{goto c
}
Fn13313(m,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto g
u:Fn38023(m,h)
a=m.M
o= *_i32(a,uint32(b)+12)
if o==0{goto c
}
Fn13313(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto o
h:R= *_i32(a,uint32(y))
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
p:Fn13313(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=b+28
s= *_i32(a,uint32(b)+16)
if l1!=0{goto v
}
Fn11415(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u= *_i32(a,uint32(e))
if u==0{goto d
}
Fn13313(m,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
y=e
goto h
v:Fn38023(m,s)
a=m.M
t= *_i32(a,uint32(e))
if t==0{goto d
}
Fn13313(m,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x=e
goto q
k:Fn11415(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
s:Fn11415(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto k
e:if l1==0{goto k
}
Fn38023(m,b)
a=m.M
goto j
r:Fn38023(m,i)
a=m.M
goto i
}
func Fn7802(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,O,u,P,g,Q,h,c,R,l,i,S,v,T,n int32
var o,w,x,y,j,z,k,A,U,e,V,W,X,p,B,C int32
var Y,Z,aa,q,ab,ac,f,D,ad,E,ae,r,af,ag,ah,F int32
var G,H,I,ai,aj,ak,s,J,al,am,K,an,ao,ap,aq,d int32
var ar,as,t,L,at,au,av,aw int32
_,_=W,av
N=m.G0
b=N-32
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=1{goto g
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[45]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto h
}
r=c
i:if r==0{goto j
}
ag= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,ag+20,0,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:m.G0=b+32
return
g:u=1
Fn11502(m,u,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
k:K=p-24
*_i64(a,uint32(K))=4294967296
an= *_i32(a,uint32(e-12))
ao= *_i32(a,uint32(e-16))
ap=Fn14020(m,q,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[46]))=d
*_i32(a,uint32(K))=d
if d==6{goto d
}
if d==26{goto d
}
if d<= -10001{goto l
}
as=Fn37789(m,d)
a=m.M
t=as
m:if t!=0{goto n
}
L=9844351
o: *_i32(a,uint32(b)+24)=L
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=8545340
Fn10898(m,0,2,8631619,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:au= *_i32(a,uint32(B))
av=Fn14042(m,au)
a=m.M
Fn13803(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(b))=f
if s!=0{goto p
}
J=9844351
q: *_i32(a,uint32(b)+4)=J
Fn10898(m,0,2,8631560,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13803(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:F= *(*int32)(unsafe.Add(a,_consts[47]))
if F==0{goto s
}
H=F
t:if uint32(f)<=76{goto u
}
I=0
v:ai=int32(*_u16(a,uint32(I<<1)+uint32(_consts[48])))
aj= *_i32(a,uint32(H)+20)
ak=Fn37851(m,ai+26781896,aj)
a=m.M
s=ak
goto e
h:l= *_i32(a,uint32(h))
if c==0{e=l
goto f
}
i= *_i32(a,uint32(l)+16)
if i==c{e=l
goto f
}
S=int32(*_u8(a,uint32(c)+16))
if S&1!=0{goto w
}
y=i
x:j= *_i32(a,uint32(y)+8)
z=base.B2i32(j==c)
if j==c{k=z
goto c
}
if j!=0{y=j
goto x
}
k=z
c:A=k
y:if A==0{goto z
}
U= *_i32(a,uint32(h))
e=U
f:V= *(*int32)(unsafe.Add(a,_consts[49]))
W=Fn11547(m,l1,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p= *_i32(a,uint32(l1))
B=p-32
C=e-28
Y= *_i32(a,uint32(C))
Z= *_i32(a,uint32(e-24))
aa= *_i32(a,uint32(e-20))
q=Fn14016(m,Y,Z,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(B))=q
ac= *_i32(a,uint32(C))
*_i32(a,uint32(p-28))=ac
if 0<=q{goto k
}
f= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[46]))=f
if-10001<f{goto r
}
D= -10000-f-1
if uint32(D)<=3{goto A
}
E=8646096
B:s=E
goto e
z:ae= *(*int32)(unsafe.Add(a,_consts[45]))
r=ae
goto i
w:v= *_i32(a,uint32(i)+312)
if v==0{goto C
}
T= *_i32(a,uint32(i)+328)
n=T
o=v-1
D:w= *_i32(a,uint32(n))
x=base.B2i32(w==c)
if w==c{k=x
goto c
}
if o!=0{n=n+4
o=o-1
goto D
}
k=x
goto c
C:A=0
goto y
A:ad= *_i32(a,uint32(D<<2)+uint32(_consts[50]))
E=ad
goto B
j:Fn11503(m,9,1,0,18,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
s:G=28255024
*(*int32)(unsafe.Add(a,_consts[47]))=G
H=G
goto t
u:I=f
goto v
p:J=s
goto q
l:ar=Fn14059(m,-10000-d)
a=m.M
t=ar
goto m
n:L=t
goto o
}
func Fn7803(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,O,u,P,g,Q,h,c,R,l,i,S,v,T,n int32
var o,w,x,y,j,z,k,A,U,e,V,W,X,p,B,C int32
var Y,Z,aa,q,ab,ac,f,D,ad,E,ae,r,af,ag,ah,F int32
var G,H,I,ai,aj,ak,s,J,al,am,K,an,ao,ap,aq,d int32
var ar,as,t,L,at,au,av,aw int32
_,_=W,av
N=m.G0
b=N-32
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=1{goto g
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[45]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto h
}
r=c
i:if r==0{goto j
}
ag= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,ag+20,0,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:m.G0=b+32
return
g:u=1
Fn11502(m,u,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
k:K=p-24
*_i64(a,uint32(K))=4294967296
an= *_i32(a,uint32(e-12))
ao= *_i32(a,uint32(e-16))
ap=Fn14018(m,q,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[46]))=d
*_i32(a,uint32(K))=d
if d==6{goto d
}
if d==26{goto d
}
if d<= -10001{goto l
}
as=Fn37789(m,d)
a=m.M
t=as
m:if t!=0{goto n
}
L=9844351
o: *_i32(a,uint32(b)+24)=L
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=8545156
Fn10898(m,0,2,8631619,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:au= *_i32(a,uint32(B))
av=Fn14042(m,au)
a=m.M
Fn13803(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(b))=f
if s!=0{goto p
}
J=9844351
q: *_i32(a,uint32(b)+4)=J
Fn10898(m,0,2,8631560,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13803(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:F= *(*int32)(unsafe.Add(a,_consts[47]))
if F==0{goto s
}
H=F
t:if uint32(f)<=76{goto u
}
I=0
v:ai=int32(*_u16(a,uint32(I<<1)+uint32(_consts[48])))
aj= *_i32(a,uint32(H)+20)
ak=Fn37851(m,ai+26781896,aj)
a=m.M
s=ak
goto e
h:l= *_i32(a,uint32(h))
if c==0{e=l
goto f
}
i= *_i32(a,uint32(l)+16)
if i==c{e=l
goto f
}
S=int32(*_u8(a,uint32(c)+16))
if S&1!=0{goto w
}
y=i
x:j= *_i32(a,uint32(y)+8)
z=base.B2i32(j==c)
if j==c{k=z
goto c
}
if j!=0{y=j
goto x
}
k=z
c:A=k
y:if A==0{goto z
}
U= *_i32(a,uint32(h))
e=U
f:V= *(*int32)(unsafe.Add(a,_consts[49]))
W=Fn11547(m,l1,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p= *_i32(a,uint32(l1))
B=p-32
C=e-28
Y= *_i32(a,uint32(C))
Z= *_i32(a,uint32(e-24))
aa= *_i32(a,uint32(e-20))
q=Fn14016(m,Y,Z,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(B))=q
ac= *_i32(a,uint32(C))
*_i32(a,uint32(p-28))=ac
if 0<=q{goto k
}
f= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[46]))=f
if-10001<f{goto r
}
D= -10000-f-1
if uint32(D)<=3{goto A
}
E=8646096
B:s=E
goto e
z:ae= *(*int32)(unsafe.Add(a,_consts[45]))
r=ae
goto i
w:v= *_i32(a,uint32(i)+312)
if v==0{goto C
}
T= *_i32(a,uint32(i)+328)
n=T
o=v-1
D:w= *_i32(a,uint32(n))
x=base.B2i32(w==c)
if w==c{k=x
goto c
}
if o!=0{n=n+4
o=o-1
goto D
}
k=x
goto c
C:A=0
goto y
A:ad= *_i32(a,uint32(D<<2)+uint32(_consts[50]))
E=ad
goto B
j:Fn11503(m,9,1,0,18,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
s:G=28255024
*(*int32)(unsafe.Add(a,_consts[47]))=G
H=G
goto t
u:I=f
goto v
p:J=s
goto q
l:ar=Fn14059(m,-10000-d)
a=m.M
t=ar
goto m
n:L=t
goto o
}
func Fn8118(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,h,L,N,o,r,p,A,O,s,P,t,Q,u,v,w int32
var x,R,q,B,C,D,E,c,S,i,T,F,U,V,d,W int32
var X,e,f,y,z,G,H,j,k,Y,I,Z,l,b,n,aa int32
var ab,g,ac,ad,J,ae int32
K=m.G0
h=K-16
m.G0=h
L= *_i32(a,uint32(l0)+28)
if L!=0{goto h
}
o= *_i32(a,uint32(l0)+16)
r=o-4152
p= *_i32(a,uint32(r))
if p==0{goto i
}
s=1
P= *_i32(a,uint32(o-4148))
if P!=s{goto d
}
t= *_i32(a,uint32(o-4128))
if t==0{goto d
}
Q= *_i32(a,uint32(t))
if Q!=23672768{goto d
}
u=0
*_i32(a,uint32(h)+12)=u
v=h+12
w= *_i32(a,uint32(t)+4)
if w==u{goto e
}
x= *_i32(a,uint32(w)+56)
if x==0{goto e
}
if v==0{D=x
goto j
}
R= *_i32(a,uint32(w)+60)
B=R
C=x
k: *_i32(a,uint32(v))=B
D=C
j:E=D
l:c= *_i32(a,uint32(h)+12)
if c==0{goto m
}
i=Fn11462(m,(c+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(i)+16)=c
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
F=i+20
if c!=0{goto n
}
o:U=0
*_u8(a,uint32(c+F))=uint8(U)
V= *_i32(a,uint32(r))
e=i
f=V
f:y=0
z= *_i32(a,uint32(e)+16)
if z==y{l=e
b=f
n=y
goto c
}
G= *_i32(a,uint32(f)+16)
if uint32(G)<=uint32(z){l=e
b=f
n=y
goto c
}
H=z+1
j=G-H
k=Fn11462(m,(j+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
I=k+20
if j!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
Z=0
*_u8(a,uint32(j+I))=uint8(Z)
g=e
g:ac=int32(*_u8(a,uint32(g)+4))
if ac&64!=0{goto a
}
ad= *_i32(a,uint32(g))
J=ad-1
*_i32(a,uint32(g))=J
if J!=0{goto a
}
Fn11415(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
a:m.G0=h+16
return
h:Fn11501(m)
a=m.M
N=m.ExcPending
if N==0{goto a
}
b:return
i:A=0
Fn13876(m,A,9022530,A)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
c: *_i32(a,uint32(l1))=b
aa=int32(*_u8(a,uint32(b)+4))
if aa&64!=0{goto r
}
ab= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ab+1
*_i32(a,uint32(l1)+8)=262
if n!=0{goto a
}
g=l
goto g
d:d= *_i32(a,uint32(o-4160))
if d==0{goto s
}
W=int32(*_u8(a,uint32(d)+4))
if W&64!=0{e=d
f=p
goto f
}
X= *_i32(a,uint32(d))
*_i32(a,uint32(d))=X+1
e=d
f=p
goto f
e:q=0
if v==q{E=q
goto l
}
B=q
C=q
goto k
m:S= *_i32(a,uint32(r))
l=u
b=S
n=s
goto c
n:base.MemoryCopy(m,F,E,c)
goto o
s:l=0
b=p
n=s
goto c
p:base.MemoryCopy(m,I,f+H+20,j)
goto q
r: *_i32(a,uint32(l1)+8)=6
if n==0{g=l
goto g
}
goto a
goto a
}
func Fn8176(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var z,b,e,A,B,l,C,D,E,F,G,H,n,I,J,K int32
var L,o,p,i,N,O,P,Q,R,S,T,q,r,U,V,s int32
var W,c,f,X,t,Y,j,u,Z,v,k,aa,ab,d,g,ac int32
var w,x,ad,y,ae,af,ag,ah,h int32
var ai int64
_,_=K,ag
z=m.G0
b=z-32
m.G0=b
*_i32(a,uint32(b)+28)=0
e= *_i32(a,uint32(l0)+72)
if e!=0{goto g
}
h:D=int32(*_u8(a,uint32(l0)+64))
if D!=0{goto i
}
j:F= *_i32(a,uint32(l0)+40)
G=Fn11213(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto k
}
o= *_i32(a,uint32(l0)+76)
if o!=0{goto l
}
T= *_i32(a,uint32(l0)+40)
q=0
r=Fn11221(m,T,q,q,b+28)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if r==0{goto d
}
V= *_i32(a,uint32(b)+28)
c=V
f=r
m:if l3!=0{d=c
goto b
}
X= *_i32(a,uint32(l0)+24)
if X&1==0{d=c
goto b
}
if c==0{d=c
goto b
}
t=c+f
Y=int32(*_u8(a,uint32(t-1)))
if Y!=10{d=c
goto b
}
j=c-1
*_i32(a,uint32(b)+28)=j
u=0
if j==u{k=u
goto e
}
Z=int32(*_u8(a,uint32(t-2)))
if Z!=13{k=j
goto e
}
v=c-2
*_i32(a,uint32(b)+28)=v
k=v
e:aa=0
*_u8(a,uint32(k+f))=uint8(aa)
ab= *_i32(a,uint32(b)+28)
d=ab
b:g=Fn11462(m,(d+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(g)+16)=d
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
w=g+20
if d!=0{goto n
}
o: *_i32(a,uint32(l0)+72)=g
x=0
*_u8(a,uint32(w+d))=uint8(x)
Fn11415(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ai= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=ai+l2
h=x
c:m.G0=b+32
return h
g:A=int32(*_u8(a,uint32(e)+4))
if A&64!=0{goto f
}
B= *_i32(a,uint32(e))
l=B-1
*_i32(a,uint32(e))=l
if l!=0{goto f
}
Fn11415(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f: *_i32(a,uint32(l0)+72)=0
goto h
a:return 0
i:Fn13803(m,l0+56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+64)=0
goto j
k:n= -1
if l1!=0{h=n
goto c
}
I= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b))=I
J= *(*int32)(unsafe.Add(a,_consts[51]))
K=Fn11991(m,J,0,9204206,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=n
goto c
d:y= -1
if l1!=0{h=y
goto c
}
ae= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=ae
af= *(*int32)(unsafe.Add(a,_consts[51]))
ag=Fn11991(m,af,0,9204206,b+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=y
goto c
p:s= *_i32(a,uint32(b)+28)
W=0
*_u8(a,uint32(i+s))=uint8(W)
c=s
f=i
goto m
l:p=1
i=Fn11465(m,o+p,p,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l0)+76)
Q=Fn11221(m,O,i,P+1,b+28)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto p
}
Fn11415(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
n:base.MemoryCopy(m,w,f,d)
goto o
}
func Fn8522(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ah,ai,aj,c,z,A,ak,p,al,B,am,an,C,D,E int32
var F,ao,ap,g,aq,G,ar,d,as,at,au,av,aw,ax,ay,h int32
var f,az,H,aA,q,r,I,J,K,i,L,j,N,aB,O,P int32
var aC,e,s,aD,Q,t,R,k,l,S,aE,aF,T,u,U,v int32
var n,aG,V,aH,o,aI,aJ,aK,aL,W,X,aM,Y,Z,aN,aO int32
var aP,aa,b,aQ int32
var ab,aR,w,ac,aS,ad,ae,af,aT,aU,x,aV,aW,aX,ag int64
_=aT
y=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto j
}
aj=m.G0
c=aj-32
m.G0=c
*_i64(a,uint32(c)+24)=0
z= *_i32(a,uint32(l0)+28)
if uint32(z-3)<=4294967293{goto k
}
if z==1{ac=0
goto f
}
p=l0- -64
al=int32(*_u8(a,uint32(l0)+72))
if al==4{goto l
}
B=2
am=Fn11526(m,p,c+24,B)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am!=0{goto m
}
C=9
D=p
E=B
n:F=0
Fn11503(m,C,E,F,F,D)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
c:m.G0=c+32
return
j:base.Wasm_trap_unreachable()
for{}
f:g=l0+48
aq=int32(*_u8(a,uint32(l0)+56))
switch aq-7{case 0:goto o
case 1:goto p
default:}
q:W=int32(*_u8(a,uint32(g)+8))
if W==10{goto r
}
Y=g
Z=W
s:switch Z&255-2{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8,9,13,15:goto B
case 10:goto C
case 11:goto D
case 12:goto E
case 14:goto F
case 16:goto G
case 17:goto H
default:aa=8793884
}
I:b=aa
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8751495,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
goto c
g:if uint64(w)<2{ac=w
goto f
}
Fn11511(m,2,9289445,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto c
m:aR= *_i64(a,uint32(c)+24)
w=aR
goto g
k:A=1
Fn11502(m,A,2)
a=m.M
ak=m.ExcPending
if ak==0{C=A
D=0
E=y
goto n
}
b:return
l:ab= *_i64(a,uint32(p))
*_i64(a,uint32(c)+24)=ab
w=ab
goto g
p:d= *_i32(a,uint32(g))
as= *_i32(a,uint32(d)+20)
at= *_i32(a,uint32(as)+76)
if at!=0{goto J
}
K:h= *_i32(a,uint32(d)+16)
f= *(*int32)(unsafe.Add(a,_consts[52]))
if h!=f{goto L
}
O=h
M:P=O+48
aC= *(*int32)(unsafe.Add(a,_consts[53]))
e= *_i32(a,uint32(aC)+304)
af= *_i64(a,uint32(e)+8)
if af==0{goto N
}
x=af
O:s= *_i32(a,uint32(P)+16)
aD= *_i32(a,uint32(P)+12)
Q= *_i32(a,uint32(s+(aD|base.I32_wrap_i64(x))<<2))
if Q== -1{goto P
}
t=Q+s
R= *_i32(a,uint32(t)+24)
if R==e{v=t
goto h
}
k=t
l=R
Q:aV= *_i64(a,uint32(k)+16)
if aV!=x{goto d
}
if l==0{goto d
}
S= *_i32(a,uint32(l)+16)
aE= *_i32(a,uint32(e)+16)
if S!=aE{goto d
}
aF=Fn37983(m,l+20,e+20,S)
a=m.M
if aF==0{v=k
goto h
}
d:T= *_i32(a,uint32(k)+12)
if T== -1{goto R
}
u=T+s
U= *_i32(a,uint32(u)+24)
if U!=e{k=u
l=U
goto Q
}
v=u
h:n=v
i:if n!=0{goto S
}
V=y
T:aH= *_i32(a,uint32(d)+16)
o=0
Fn12023(m,V,d,aH,c+8,o,o,o,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
aJ=int32(*_u8(a,uint32(c)+16))
switch aJ{case 0:goto c
default:case 4:goto U
}
aX=Fn13641(m,c+8,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
Fn13803(m,c+8)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
ag=aX
V: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ag
goto c
o:G= *_i32(a,uint32(g))
if ac==0{goto W
}
ad=Fn8521(m,G)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if ad<0{goto c
}
ae=ad
X: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ae
goto c
W:aS=int64(*_u32(a,uint32(G)+24))
ae=aS
goto X
J: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
au= *_i32(a,uint32(d)+20)
av= *_i32(a,uint32(au)+76)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,d,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{goto c
}
ay= *(*int32)(unsafe.Add(a,_consts[13]))
if ay!=0{goto c
}
goto K
L:az=int32(*_u8(a,uint32(f)+16))
if az&1!=0{goto Y
}
K=h
Z:i= *_i32(a,uint32(K)+8)
L=base.B2i32(i==f)
if i==f{j=L
goto e
}
if i!=0{K=i
goto Z
}
j=L
e:N=j
aa:if N==0{goto q
}
aB= *_i32(a,uint32(d)+16)
O=aB
goto M
Y:H= *_i32(a,uint32(h)+312)
if H==0{goto ab
}
aA= *_i32(a,uint32(h)+328)
q=aA
r=H-1
ac:I= *_i32(a,uint32(q))
J=base.B2i32(I==f)
if I==f{j=J
goto e
}
if r!=0{q=q+4
r=r-1
goto ac
}
j=J
goto e
ab:N=0
goto aa
N:aT=Fn13772(m,e)
a=m.M
aU= *_i64(a,uint32(e)+8)
x=aU
goto O
P:n=0
goto i
R:n=0
goto i
S:aG= *_i32(a,uint32(n))
V=aG
goto T
U:aW= *_i64(a,uint32(c)+8)
ag=aW
goto V
G:aa=8787396
goto I
u:b=8879606
goto a
t:b=8905609
goto a
B:base.Wasm_trap_unreachable()
for{}
H:b=8524527
goto a
F:b=9023364
goto a
E:b=9017202
goto a
y:b=8423666
goto a
D:b=8952703
goto a
C:b=8952984
goto a
A:b=8987399
goto a
x:b=8850815
goto a
w:b=8524692
goto a
v:b=8482294
goto a
z:aN= *_i32(a,uint32(Y))
aO= *_i32(a,uint32(aN)+16)
aP= *_i32(a,uint32(aO)+4)
b=aP+20
goto a
r:X= *_i32(a,uint32(g))
aM=int32(*_u8(a,uint32(X)+16))
Y=X+8
Z=aM
goto s
}
func Fn8707(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,p,W,q,X,r,i,Y,s,Z,t,u,v,w,aa int32
var j,ab,d,ac,ad,k,ae,e,af,x,ag,y,ah,z,A,ai int32
var l,aj,f,ak,B,n int32
var al,o,g float64
var C,D,E,F,G,H,I,am,J,an,ao,K,ap,aq,h,L int64
var N,ar,O,P,Q,R,as,at,au,S,T,U,V,av int64
_=ac
c=m.G0
b=c+ -64
m.G0=b
p=1
W= *_i32(a,uint32(l0)+28)
if W!=p{goto e
}
i=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==5{goto f
}
s=1
o=Fn11529(m,i,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if base.F64_eq(o,o)!=0{g=o
goto c
}
t=s
u=i
v=9
w=20
g:Fn11503(m,v,t,0,w,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b- -64
return
c:j=c+ -32
ab=m.G0
d=ab-16
m.G0=d
if j!=0{goto h
}
i:m.G0=d+16
F=0
*_i64(a,uint32(b)+56)=F
*_i64(a,uint32(b)+48)=F
k=c+ -16
ae=m.G0
e=ae-16
m.G0=e
af= *(*int32)(unsafe.Add(a,_consts[54]))
x=Fn37745(m,af,1,e+8)
a=m.M
if x!=0{goto j
}
*_i32(a,uint32(k)+12)=0
G= *_i64(a,uint32(e)+8)
H=1000000000
I=base.I64_div_u_s(G,H)
*_i64(a,uint32(k))=I
am=G-I*H
*_u32(a,uint32(k)+8)=uint32(am)
k:m.G0=e+16
if base.F64_le(g,float64(1.8446744073e+10))&base.F64_ge(g,float64(0))==0{goto l
}
J=base.I64_trunc_sat_f64_u(base.F64_mul(g,float64(1e+09)))
an= *_i64(a,uint32(b)+40)
ao= *_i64(a,uint32(b)+32)
K=an*1000+ao*1000000000
if uint64(J)<uint64(K){goto m
}
ap=int64(*_i32(a,uint32(b)+56))
aq= *_i64(a,uint32(b)+48)
h=J-K
L=1000000000
N=base.I64_div_u_s(h,L)
*_i64(a,uint32(b)+16)=N
ar=h-N*L
*_u32(a,uint32(b)+24)=uint32(ar)
z=Fn37735(m,c+-48)
a=m.M
if z!=0{goto n
}
A=0
o:if A==0{goto d
}
p:ai= *(*int32)(unsafe.Add(a,_consts[42]))
if ai!=27{goto q
}
O=0
*_i64(a,uint32(b)+56)=O
*_i64(a,uint32(b)+48)=O
l=c+ -16
aj=m.G0
f=aj-16
m.G0=f
ak= *(*int32)(unsafe.Add(a,_consts[54]))
B=Fn37745(m,ak,1,f+8)
a=m.M
if B!=0{goto r
}
*_i32(a,uint32(l)+12)=0
P= *_i64(a,uint32(f)+8)
Q=1000000000
R=base.I64_div_u_s(P,Q)
*_i64(a,uint32(l))=R
as=P-R*Q
*_u32(a,uint32(l)+8)=uint32(as)
s:m.G0=f+16
at=int64(*_i32(a,uint32(b)+56))
au= *_i64(a,uint32(b)+48)
S=at-ap+(au-aq)*1000000000
if uint64(h)<=uint64(S){goto d
}
T=h-S
U=1000000000
V=base.I64_div_u_s(T,U)
*_i64(a,uint32(b)+16)=V
av=T-V*U
*_u32(a,uint32(b)+24)=uint32(av)
n=Fn37735(m,c+-48)
a=m.M
if n!=0{goto t
}
u:if n!=0{goto p
}
d: *_i32(a,uint32(l1)+8)=3
goto b
e:q=1
Fn11502(m,q,q)
a=m.M
X=m.ExcPending
if X==0{r=0
t=r
u=0
v=p
w=r
goto g
}
a:return
f:al= *_f64(a,uint32(i))
g=al
goto c
h: *_i64(a,uint32(d)+8)=0
ac=Fn37745(m,0,1000,d+8)
a=m.M
C= *_i64(a,uint32(d)+8)
D=1000000000
E=base.I64_div_u_s(C,D)
*_i64(a,uint32(j))=E
ad=base.I32_div_u_s(base.I32_wrap_i64(C-E*D),int32(1000))
*_i64(a,uint32(j)+8)=base.I64_extend_i32_u(ad)
goto i
j: *(*int32)(unsafe.Add(a,_consts[42]))=x
goto k
l: *_i64(a,uint32(b))=18446744073
Fn11511(m,1,8442270,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
m:y=0
Fn10898(m,y,2,8930575,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n: *(*int32)(unsafe.Add(a,_consts[42]))=z
A= -1
goto o
q: *_i32(a,uint32(l1)+8)=2
goto b
r: *(*int32)(unsafe.Add(a,_consts[42]))=B
goto s
t: *(*int32)(unsafe.Add(a,_consts[42]))=n
goto u
}
func Fn8900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var J,K,ah,ai,L,aj,ak,al,am,an,ao,ap,N,O,P,Q int32
var g,R,w,x,y,h,H,r,c,s,I,b,d,e,S,T int32
var z,A,aq,t,u,U,V,W,X,Y,Z,aa,ab,ac,i,j int32
var k,l,f,n,o,p,q,v,B,C,D,E,F,G,ad,ae int32
var af,ag int32
J=0
if l2!=0{goto c
}
K=J
d:if K==0{goto e
}
aj= *_i32(a,uint32(l0)+20)
ak= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l4))
an= *_i32(a,uint32(l2))
ao= *_i32(a,uint32(l3))
ap= *_i32(a,uint32(l1))
N=ak
O=ap
P=aj
Q=al
g=am
R=an
w=ao
f:x=8
y=N
h=O
H=0
r=P
c=Q
s=R
g:if uint32(x)<uint32(y){goto h
}
b=x-y
d=int32(int64(c<<(uint(b)%32))|int64(H))
e=0
if b==e{goto i
}
if s==0{goto j
}
T=1
z=s-T
A=h+T
aq=int32(*_u8(a,uint32(h)))
t= *_i32(a,uint32(aq<<2)+uint32(_consts[55]))
u=t&128|r
if t&192==0{goto k
}
if u!=0{goto l
}
W=b
X=d
Y=c
m:Z=W
aa=e
ab=X
ac=Y
n:i=Z
j=aa
k=A
l=ab
f=0
n=ac
o=z
a:if i|f!=0{x=i
y=j
h=k
H=l
r=f
c=n
s=o
goto g
}
if g!=0{goto o
}
p=i
q=j
v=l
B=f
C=n
D=2
E=0
F=o
G=k
b: *_i32(a,uint32(l2))=F
*_i32(a,uint32(l1))=G
*_i32(a,uint32(l0)+20)=B
*_i32(a,uint32(l4))=E
*_i32(a,uint32(l3))=w
ad=q-p
*_i32(a,uint32(l0)+16)=ad+8
if uint32(q)<uint32(p){goto p
}
ae=v<<(uint(ad)%32)
q: *_i32(a,uint32(l0)+12)=ae|C
ag=D
r:return ag
c:K=l1
goto d
e:ah= *_i32(a,uint32(l0)+24)
if ah!=0{ag=J
goto r
}
ai= *_i32(a,uint32(l0)+16)
if ai!=0{goto s
}
L=0
t:return L
s:L=4
goto t
o: *_u8(a,uint32(w))=uint8(l)
af=1
N=j
O=k
P=f
Q=n
g=g-af
R=o
w=w+af
goto f
h:I=y-x
i=0
j=I
k=h
l=int32(uint32(c)>>(uint(I)%32))|H
f=r
n=int32(base.Ui32(int32(65535))>>(uint(16-I)%32))&c
o=s
goto a
i:i=0
j=e
k=h
l=d
f=r
n=c
o=s
goto a
j:S=0
p=b
q=e
v=d
B=r
C=c
D=S
E=g
F=S
G=h
goto b
l:switch b-2{case 0,6:p=b
q=e
v=d
B=u
C=c
D=3
E=g
F=z
G=A
goto b
default:}
*_i32(a,uint32(l0)+24)=1
i=b
j=e
k=A
l=d
f=u
n=c
o=z
goto a
k:if u!=0{goto u
}
if 6<=uint32(b){goto v
}
V=6-b
Z=0
aa=V
ab=int32(uint32(t)>>(uint(V)%32))|d
ac=t&int32(base.Ui32(int32(63))>>(uint(b)%32))
goto n
u:p=b
q=e
v=d
B=u
C=c
D=3
E=g
F=z
G=A
goto b
v:U=b-6
W=U
X=int32(int64(t<<(uint(U)%32))|int64(d))
Y=0
goto m
p:ae=int32(uint32(v)>>(uint(p-q)%32))
goto q
}
func Fn10228(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var af,ag,ah,c,p,F,G,w,f,g,x,ai,aj,H,I,J int32
var q,r,ak,al,am,K,y,L,z,h,i,A,an,ao,N,O int32
var P,s,t,ap,aq,ar,Q,B,R,C,j,k,D,as,at,S int32
var T,U,u,v,au,av,aw,E,V,l,ax,W,ay,b,az,X int32
var Y,Z,aA,aa,aB,aC,ab,ac,aD,d,ad,aE,aF,aG,n,aH int32
var aI,e,aJ,ae,aK,aL,o int32
af=m.G0
ag=m.G4
if af-ag<65536{goto l
}
ah=m.G0
c=ah-16
m.G0=c
p=0
*_i32(a,uint32(c)+12)=p
F=9425719
G=int32(*_u8(a,uint32(l2)))
if G==p{q=F
r=p
goto c
}
w=l2+1
f=F
g=G
m:x=int32(*_u8(a,uint32(f)))
if x==0{goto n
}
if g==x{goto f
}
ai=Fn37838(m,g)
a=m.M
aj=Fn37838(m,x)
a=m.M
if ai==aj{goto f
}
q=f
r=g
c:ak=Fn37838(m,r)
a=m.M
al=int32(*_u8(a,uint32(q)))
am=Fn37838(m,al)
a=m.M
if ak-am==0{E=23642096
goto g
}
K=9272072
y=0
L=int32(*_u8(a,uint32(l2)))
if L==y{s=K
t=y
goto d
}
z=l2+1
h=K
i=L
o:A=int32(*_u8(a,uint32(h)))
if A==0{goto p
}
if i==A{goto h
}
an=Fn37838(m,i)
a=m.M
ao=Fn37838(m,A)
a=m.M
if an==ao{goto h
}
s=h
t=i
d:ap=Fn37838(m,t)
a=m.M
aq=int32(*_u8(a,uint32(s)))
ar=Fn37838(m,aq)
a=m.M
if ap-ar==0{E=23642108
goto g
}
Q=9370927
B=0
R=int32(*_u8(a,uint32(l2)))
if R==B{u=Q
v=B
goto e
}
C=l2+1
j=Q
k=R
q:D=int32(*_u8(a,uint32(j)))
if D==0{goto r
}
if k==D{goto i
}
as=Fn37838(m,k)
a=m.M
at=Fn37838(m,D)
a=m.M
if as==at{goto i
}
u=j
v=k
e:au=Fn37838(m,v)
a=m.M
av=int32(*_u8(a,uint32(u)))
aw=Fn37838(m,av)
a=m.M
if au-aw!=0{goto s
}
E=23642120
g:V= *_i32(a,uint32(E)+4)
if V!=0{goto t
}
s:l=Fn11462(m,(l1+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l)+16)=l1
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
W=l+20
if l1!=0{goto u
}
v:ay=0
*_u8(a,uint32(l1+W))=uint8(ay)
o=l
b:m.G0=c+16
return o
l:base.Wasm_trap_unreachable()
for{}
t:b=Fn11462(m,(l1+28)&-8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if l1!=0{goto j
}
d=0
w:ad=b+20
aE=0
*_u8(a,uint32(ad+d))=uint8(aE)
if uint32(l1)<=uint32(d){goto x
}
aF=int32(*_u8(a,uint32(b)+4))
if aF&64!=0{goto k
}
aG= *_i32(a,uint32(b))
if aG!=1{goto k
}
n=Fn11467(m,b,1,d,24)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+16)=d
aI= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=aI& -513
o=n
goto b
y:q=I
r=p
goto c
n:q=f
r=g
goto c
f:H=1
I=f+H
J=int32(*_u8(a,uint32(w)))
if J!=0{w=w+H
f=I
g=J
goto m
}
goto y
z:s=O
t=y
goto d
p:s=h
t=i
goto d
h:N=1
O=h+N
P=int32(*_u8(a,uint32(z)))
if P!=0{z=z+N
h=O
i=P
goto o
}
goto z
A:u=T
v=B
goto e
r:u=j
v=k
goto e
i:S=1
T=j+S
U=int32(*_u8(a,uint32(C)))
if U!=0{C=C+S
j=T
k=U
goto q
}
goto A
a:return 0
u:base.MemoryCopy(m,W,l0,l1)
goto v
j: *_i32(a,uint32(c)+8)= -1
X=63
Y=Fn8951(m,0,l0,l1,c+12,c+8)
a=m.M
if 255<uint32(Y){goto B
}
Z=Y
C:aA= *_i32(a,uint32(c)+8)
if aA== -1{goto D
}
aa=Z
E:aB=m.T0[V].(func(*base.Module,int32)int32)(m,aa&65535)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
ab= *_i32(a,uint32(b)+16)
*_u8(a,uint32(b+20+ab))=uint8(aB)
ac=ab+1
*_i32(a,uint32(b)+16)=ac
aD= *_i32(a,uint32(c)+12)
if uint32(aD)<uint32(l1){goto j
}
d=ac
goto w
B:Z=X
goto C
D:aa=X
goto E
x:o=b
goto b
k:e=Fn11462(m,(d+28)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ae=d+1
if ae!=0{goto F
}
G:aK=int32(*_u8(a,uint32(b)+4))
if aK&64!=0{o=e
goto b
}
aL= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aL-1
o=e
goto b
F:base.MemoryCopy(m,e+20,ad,ae)
goto G
}
func Fn10295(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,N,O,P,b,w,Q,R,S,T,U,V,W,X,d,e int32
var l,Y,h,x,y,Z,aa,z,q,r,A,ab,B,n,C,s int32
var t,D,ac,E,o,ad,F,p,i,u,v,G,ae,H,j,af int32
var ag,ah,I,ai,aj,ak,al,am,c,k,g,an,ao,J,ap,K int32
var L,aq,ar int32
f=0
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
b=P-32
m.G0=b
w=0
*_i32(a,uint32(b)+28)=w
*_i32(a,uint32(b)+24)=w
Q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+20
R=Fn11538(m,Q,8549570,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto c
}
T= *_i32(a,uint32(b)+28)
if T==0{goto i
}
V= *_i32(a,uint32(b)+24)
if V==0{goto j
}
X= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(X-16))
if d==0{goto c
}
e= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(b)+16)
Y=m.G0
h=Y-16
m.G0=h
x=0
*_i32(a,uint32(h)+12)=x
if d==x{c=f
goto b
}
if e==0{c=f
goto b
}
y= *_i32(a,uint32(d)+64)
if y==0{c=f
goto b
}
Z= *_i32(a,uint32(d)+68)
if Z!=0{c=f
goto b
}
aa= *_i32(a,uint32(y)+4)
if aa!=1{c=f
goto b
}
z=9437078
if l==z{goto k
}
if l==0{goto l
}
q=l
r=z
m:A=int32(*_u8(a,uint32(q)))
ab=int32(*_u8(a,uint32(r)))
if A!=ab{goto n
}
B=1
if A!=0{q=q+B
r=r+B
goto m
}
n=1
e:if n!=0{goto o
}
ai= *_i32(a,uint32(d)+64)
aj=Fn15422(m,ai,e,l,h+12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj<0{goto p
}
q:am= *_i32(a,uint32(h)+12)
c=am
b:m.G0=h+16
if c==0{goto c
}
k=Fn37997(m,c)
a=m.M
g=Fn11476(m,k,1,24)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if g==0{goto r
}
*_i32(a,uint32(g)+16)=k
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
J=g+20
if k!=0{goto s
}
t:ap=0
*_u8(a,uint32(k+J))=uint8(ap)
K=g
L=262
u: *_i32(a,uint32(l1))=K
*_i32(a,uint32(l1)+8)=L
aq= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aq].(func(*base.Module,int32))(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:Fn11516(m,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
j:Fn11516(m,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
k:n=1
goto e
l:n=0
goto e
n:n=0
goto e
o:C=8565601
if e==C{goto v
}
if e==0{goto w
}
s=e
t=C
x:D=int32(*_u8(a,uint32(s)))
ac=int32(*_u8(a,uint32(t)))
if D!=ac{goto y
}
E=1
if D!=0{s=s+E
t=t+E
goto x
}
o=1
f:ad= *_i32(a,uint32(d)+64)
F= *_i32(a,uint32(ad)+48)
if F==0{c=f
goto b
}
p=F
z:i= *_i32(a,uint32(p)+12)
if o!=0{goto A
}
if i==0{goto g
}
B:if i==e{goto C
}
if i==0{goto D
}
if e==0{goto E
}
u=i
v=e
F:G=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(v)))
if G!=ae{goto G
}
H=1
if G!=0{u=u+H
v=v+H
goto F
}
j=1
d:if j==0{goto g
}
H:af= *_i32(a,uint32(p)+8)
ag=Fn15717(m,d,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=ag
goto b
v:o=1
goto f
w:o=0
goto f
y:o=0
goto f
I:c=f
goto b
g:I= *_i32(a,uint32(p))
if I!=0{p=I
goto z
}
goto I
A:if i!=0{goto B
}
goto H
C:j=1
goto d
D:j=0
goto d
E:j=0
goto d
G:j=0
goto d
p:Fn15697(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto q
r:ao= *(*int32)(unsafe.Add(a,_consts[14]))
K=ao
L=6
goto u
s:base.MemoryCopy(m,J,c,k)
goto t
}
func Fn10314(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,w,x,y,z,A,B,b,o,C,D,c,p,E,F,q int32
var l,G,H,I,J,K,L,N,O,e,n,g,P,r,Q,i int32
var R,S,s,T,U,V,W,X,Y,Z,j,d,h,f,aa,ab int32
var t,ac,u,v,ad,ae,af,ag int32
_=Y
k=0
w=m.G0
x=m.G4
if w-x<65536{goto i
}
y=m.G0
m.G0=y-32
z= *_i32(a,uint32(l0)+28)
if z!=0{goto j
}
B= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(B-16))
if b==0{goto f
}
if b==0{j=k
goto b
}
o= *_i32(a,uint32(b)+64)
if o==0{j=k
goto b
}
C= *_i32(a,uint32(b)+4)
if C!=0{n=o
goto d
}
D= *_i32(a,uint32(b)+20)
if D==0{j=k
goto b
}
k:c= *_i32(a,uint32(b)+64)
p= *_i32(a,uint32(b)+20)
E= *_i32(a,uint32(p)+212)
if 1<E{e=c
goto c
}
if c==0{goto g
}
F= *_i32(a,uint32(c)+24)
if F!=0{n=c
goto d
}
q=c
l:l= *_i32(a,uint32(q)+20)
if l==0{goto g
}
G= *_i32(a,uint32(l)+24)
if G==0{q=l
goto l
}
e=c
c:if e!=0{n=e
goto d
}
d=0
e:if d==0{goto f
}
h=Fn37997(m,d)
a=m.M
f=Fn11476(m,h,1,24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if f==0{goto m
}
*_i32(a,uint32(f)+16)=h
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
t=f+20
if h!=0{goto n
}
o:ac=0
*_u8(a,uint32(h+t))=uint8(ac)
u=f
v=262
p: *_i32(a,uint32(l1))=u
*_i32(a,uint32(l1)+8)=v
ad= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ad].(func(*base.Module,int32))(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h:ag=m.G0
m.G0=ag+32
return
i:base.Wasm_trap_unreachable()
for{}
j:Fn11501(m)
a=m.M
A=m.ExcPending
if A==0{goto h
}
a:return
f: *_i32(a,uint32(l1)+8)=6
af= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(l1))=af
goto h
q: *_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
d=0
goto e
b:d=j
goto e
d:g=Fn15549(m,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g==0{goto r
}
Fn15707(m,b,g,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s= *_i32(a,uint32(g)+28)
if s!=0{goto s
}
t:V= *_i32(a,uint32(g)+16)
W=Fn15072(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn15550(m,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
j=W
goto b
u:O= *_i32(a,uint32(b)+64)
e=O
goto c
g:H= *_i32(a,uint32(p)+56)
I= *_i32(a,uint32(b)+72)
if H<I{e=c
goto c
}
J= *_i32(a,uint32(b))
if J==3{e=c
goto c
}
K=Fn15695(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto q
}
N= *_i32(a,uint32(b))
if N!=3{goto k
}
goto u
r:r= *_i32(a,uint32(b)+20)
if r!=0{goto v
}
i=0
Fn15147(m,i,i,i,1,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w: *_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
d=0
goto e
v:Fn15273(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto w
s:T= *_i32(a,uint32(b)+20)
Fn15274(m,T,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto t
m:ab= *(*int32)(unsafe.Add(a,_consts[14]))
u=ab
v=6
goto p
n:base.MemoryCopy(m,t,d,h)
goto o
}
func Fn10529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ab,d,B,C,ac,n,e,D,u,h,v,i,w,ad,ae,x int32
var E,F,G,o,p,af,ag,ah,H,I,q,f,ai,r,y,g int32
var aj,ak,al,am,an,J,K,b,ao,L,N,ap,aq,O,ar,as int32
var at,s,au,av,z,aw,ax,P,Q,A,R,S,ay,T,t,az int32
var k,aA,U,aB,aC,aD,V,W,X,aE,l,aF,Y,aG,aH,aI int32
var j,aJ,aK,Z,aa,aL,c int32
_=aH
ab=m.G0
d=ab-4112
m.G0=d
B=35
C=Fn37989(m,l1,B)
a=m.M
ac=int32(*_u8(a,uint32(C)))
if ac==B{goto h
}
n=0
i:if n==0{goto j
}
e=0
D=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if D!=0{goto k
}
G=l1
l:o=G
p=0
c:af=Fn37838(m,p)
a=m.M
ag=int32(*_u8(a,uint32(o)))
ah=Fn37838(m,ag)
a=m.M
H=Fn37997(m,n)
a=m.M
if H==0{c=e
goto b
}
if af-ah!=0{goto m
}
I=6
n:q=l1+I
f=Fn37997(m,q)
a=m.M
if 4095<uint32(f){c=e
goto b
}
ai=int32(*_u8(a,uint32(l2)))
if ai!=114{c=e
goto b
}
r=f-H
if r!=0{goto o
}
p:y=0
*_u8(a,uint32(d+16+r))=uint8(y)
g=Fn9274(m,q,r,y,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn10881(m,d+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto q
}
K=16
b=Fn37442(m,d+K,K,d+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if b==0{goto r
}
if l5==0{goto d
}
L=8692988
N=8998892
ap= *_i32(a,uint32(l5)+8)
aq=Fn37997(m,L)
a=m.M
O=Fn13251(m,ap,L,aq)
a=m.M
if O==0{goto s
}
ar= *_i32(a,uint32(O))
as=Fn37997(m,N)
a=m.M
at=Fn13251(m,ar,N,as)
a=m.M
s=at
t:if s==0{goto d
}
au=int32(*_u8(a,uint32(s)+8))
if au==6{goto u
}
v:S=0
Fn10898(m,S,2,8998616,S)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d:T=0
t=Fn37422(m,b,n+1,T)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if t!=0{goto w
}
aH=Fn37372(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
j=T
e:aJ=int32(*_u8(a,uint32(g)+4))
if aJ&64!=0{c=j
goto b
}
aK= *_i32(a,uint32(g))
Z=aK-1
*_i32(a,uint32(g))=Z
if Z!=0{c=j
goto b
}
aa=j
x:Fn11415(m,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=aa
b:m.G0=d+4112
return c
h:n=C
goto i
j:c=0
goto b
k:u=9439226
h=l1
v=5
i=D
y:w=int32(*_u8(a,uint32(h)))
if w==0{o=h
p=i
goto c
}
if v==0{o=h
p=i
goto c
}
if i!=w{goto z
}
A:x=1
E=h+x
F=int32(*_u8(a,uint32(u)))
if F!=0{u=u+x
h=E
v=v-x
i=F
goto y
}
G=E
goto l
z:ad=Fn37838(m,i)
a=m.M
ae=Fn37838(m,w)
a=m.M
if ad!=ae{o=h
p=i
goto c
}
goto A
m:I=0
goto n
o:base.MemoryCopy(m,d+16,q,r)
goto p
a:return 0
q:am=int32(*_u8(a,uint32(g)+4))
if am&64!=0{c=e
goto b
}
an= *_i32(a,uint32(g))
J=an-1
*_i32(a,uint32(g))=J
if J==0{aa=e
goto x
}
c=e
goto b
r:j=e
goto e
s:s=0
goto t
u:av= *_i32(a,uint32(s))
z=av+20
if b==0{A= -1
goto f
}
aw= *_i32(a,uint32(b)+28)
Fn38023(m,aw)
a=m.M
if z==0{goto g
}
ax=int32(*_u8(a,uint32(z)))
if ax==0{goto g
}
P=Fn37993(m,z)
a=m.M
*_i32(a,uint32(b)+28)=P
if P!=0{A=0
goto f
}
Fn37398(m,b+8,14,0)
a=m.M
R= -1
B:if R==0{goto d
}
goto v
f:R=A
goto B
g:Q=0
*_i32(a,uint32(b)+28)=Q
A=Q
goto f
w:k=Fn11436(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(k)+4)=t
*_i32(a,uint32(k))=b
U=0
*_i32(a,uint32(k)+16)=U
*_i64(a,uint32(k)+8)=0
if t==U{goto C
}
aB= *_i32(a,uint32(t)+12)
aC= *_i32(a,uint32(aB))
aD= *_i32(a,uint32(aC)+24)
V=int32(uint32(aD)>>6)&1
D:if 0<V{goto E
}
W=23656436
F:X=Fn11205(m,W,k,0,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if l4==0{j=X
goto e
}
l=Fn11462(m,(f+28)&8184)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l)+16)=f
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
Y=l+20
if f!=0{goto G
}
H: *_i32(a,uint32(l4))=l
aG=0
*_u8(a,uint32(Y+f))=uint8(aG)
j=X
goto e
C:V= -1
goto D
E:W=23656400
goto F
G:base.MemoryCopy(m,Y,q,f)
goto H
}
func Fn11024(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,D,o,h,p,E,F,q,i,G,H,I,J,K,L int32
var N,O,P,Q,R,j,c,S,f,r,g,T,s,t,U,u int32
var V,W,v,X,Y,Z,aa,w,ab,d,e,ac,x,ad,ae,af int32
var k,l,ag,y int32
var ah,z,n,A,B int64
C=m.G0
b=C-8240
m.G0=b
D=int32(*_u8(a,uint32(l0)))
if D==0{goto e
}
o=b+32
h= *(*int32)(unsafe.Add(a,_consts[57]))
if o==0{goto f
}
E=Fn37997(m,h)
a=m.M
if 4096<uint32(E+1){goto g
}
F=Fn37991(m,o,h)
a=m.M
q=F
h:i=q
b:if i==0{goto i
}
j:H=Fn11471(m,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+24)=H
J=Fn37997(m,b+32)
a=m.M
*_i32(a,uint32(b)+28)=J
K=Fn13812(m,b+24,l0,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto k
}
O=Fn5951(m,b+4136,8,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto l
}
m:R=Fn37997(m,l1)
a=m.M
j=R+14
c=Fn11462(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=Fn37997(m,l1)
a=m.M
if f!=0{goto n
}
o:r=f+c
z= *_i64(a,uint32(b)+uint32(_consts[58]))
if f+1<j{goto p
}
t=r
B=z
q:U=0
*_u8(a,uint32(t))=uint8(U)
*_i64(a,uint32(b)+uint32(_consts[58]))=B
u= *_i32(a,uint32(b)+24)
V= *_i32(a,uint32(b)+28)
W=int32(*_u8(a,uint32(u+V-1)))
*_i32(a,uint32(b))=u
*_i32(a,uint32(b)+8)=c
if W==47{goto r
}
v=9440401
s: *_i32(a,uint32(b)+4)=v
X=Fn11088(m,b+4144,4096,9173839,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 4096<=X{goto t
}
w=Fn14008(m,b+4144)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if l2==0{goto c
}
if w== -1{goto c
}
d=Fn37997(m,b+4144)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
x=e+20
if d!=0{goto u
}
v: *_i32(a,uint32(l2))=e
ad=0
*_u8(a,uint32(d+x))=uint8(ad)
c:ae= *_i32(a,uint32(b)+24)
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=w
l=c
d:Fn11415(m,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
y=k
w:m.G0=b+8240
return y
e:y= -1
goto w
f:p=Fn37993(m,h)
a=m.M
if p!=0{q=p
goto h
}
*(*int32)(unsafe.Add(a,_consts[42]))=48
i=0
goto b
g: *(*int32)(unsafe.Add(a,_consts[42]))=68
i=0
goto b
i:G=0
*_u8(a,uint32(b)+32)=uint8(G)
goto j
a:return 0
k:N= *_i32(a,uint32(b)+24)
k= -1
l=N
goto d
l:ah=Fn5991(m,27992962)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i64(a,uint32(b)+uint32(_consts[58]))=ah
goto m
n:base.MemoryCopy(m,c,l1,f)
goto o
p:g=r
n=z
x:T=int32(*_u8(a,uint32(base.I32_wrap_i64(n)&31)+uint32(_consts[59])))
*_u8(a,uint32(g))=uint8(T)
s=g+1
A=int64(uint64(n)>>5)
if uint32(g+2)<uint32(j+c){g=s
n=A
goto x
}
t=s
B=A
goto q
r:v=9844351
goto s
t:Fn11415(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+24)
k= -1
l=aa
goto d
u:base.MemoryCopy(m,x,b+4144,d)
goto v
}
func Fn11139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,l,d,n,f,w,o,x,y,i,j,z,A,R,k int32
var g,h,S,B,T,c,b,U,V,W,X,Y,Z,aa,C,p int32
var q,ab,ac,ad,ae,D,af,E,ag,F,G,H,ah,ai,I,r int32
var J,aj,ak,al,am,an,e,ao,K,s,L,ap,N,aq,ar,as int32
var O,t,P,at,Q,au,av,aw,ax int32
u=9439294
v=int32(*_u8(a,uint32(l1)))
if v==0{goto f
}
l=l1+1
d=u
n=6
f=v
g:w=int32(*_u8(a,uint32(d)))
if f!=w{i=d
j=f
goto b
}
if w==0{i=d
j=f
goto b
}
if n==0{i=d
j=f
goto b
}
o=1
x=d+o
y=int32(*_u8(a,uint32(l)))
if y!=0{l=l+o
d=x
n=n-o
f=y
goto g
}
i=x
j=0
b:z=i
A=j
h:R=int32(*_u8(a,uint32(z)))
if A-R!=0{c=l1
goto c
}
k=l1+7
if l4==0{c=k
goto c
}
g=Fn37997(m,k)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
B=h+20
if g!=0{goto i
}
j: *_i32(a,uint32(l4))=h
T=0
*_u8(a,uint32(g+B))=uint8(T)
c=k
c:b=Fn11470(m,1,84)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+52)
W=Fn11016(m,c,V&-1073741825,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
switch W+3{case 0,3:goto k
default:}
Fn11415(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
f:z=u
A=0
goto h
a:return 0
i:base.MemoryCopy(m,B,k,g)
goto j
k:if l3&1024!=0{goto d
}
Z=1
*_u8(a,uint32(b)+80)=uint8(Z)
aa= *_i32(a,uint32(b))
if aa==0{goto d
}
C=0
p=C
q=C
l:ab= *_i32(a,uint32(b)+16)
ac= *_i32(a,uint32(ab+q))
ad=Fn10878(m,ac,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto m
}
n:H=p+1
ah= *_i32(a,uint32(b))
if uint32(H)<uint32(ah){p=H
q=q+4
goto l
}
d:ai=Fn37997(m,c)
a=m.M
I=Fn37984(m,c,47,ai+1)
a=m.M
if I!=0{goto o
}
r=c
p:J=Fn37997(m,r)
a=m.M
*_i32(a,uint32(b)+68)=J
aj=Fn11472(m,r,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+64)=aj
al= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=al|1
am= *_i32(a,uint32(b))
if am!=0{goto q
}
as=Fn37997(m,c)
a=m.M
O=Fn37984(m,c,47,as+1)
a=m.M
if O!=0{goto r
}
t=c
s:P= *_i32(a,uint32(b)+56)
if P!=0{goto t
}
e:Q=t-base.B2i32(1<t-c)-c
*_i32(a,uint32(b)+60)=Q
au=Fn11472(m,c,Q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+56)=au
u:aw=Fn11205(m,23672768,b,0,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
return aw
m:D= *_i32(a,uint32(b)+72)
if D==0{goto v
}
F=D
w:G= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=G+1
*_i32(a,uint32(F+G<<2))=p
goto n
v:af= *_i32(a,uint32(b))
E=Fn11465(m,af,4,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+72)=E
F=E
goto w
o:r=I+1
goto p
q:an= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(an))
ao=Fn37997(m,e)
a=m.M
K=Fn37984(m,e,47,ao+1)
a=m.M
if K!=0{goto x
}
s=e
y:L= *_i32(a,uint32(b)+56)
if L!=0{goto z
}
A:N=s-base.B2i32(1<s-e)-e
*_i32(a,uint32(b)+60)=N
aq=Fn11472(m,e,N)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+56)=aq
goto u
x:s=K+1
goto y
z:Fn11415(m,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto A
r:t=O+1
goto s
t:Fn11415(m,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto e
goto e
}
func Fn11179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,F,b,q,r,k,e,l,f,n,G,H,o,s,t,u int32
var h,i,I,J,K,v,c,L,N,O,P,w,Q,R,S,T int32
var U,V,W,X,Y,x,Z,aa,y,ab,ac,z,A,ad,ae,B int32
var af,ag,C,ah,ai,D,E,aj,ak,al,am,an,ao,j,ap,aq int32
var ar,as,p,at,d int32
_=V
g=0
F=m.G0
b=F-352
m.G0=b
q=9439286
r=int32(*_u8(a,uint32(l1)))
if r!=0{goto g
}
u=q
h:h=u
i=0
d:I=Fn37838(m,i)
a=m.M
J=int32(*_u8(a,uint32(h)))
K=Fn37838(m,J)
a=m.M
if I-K!=0{goto i
}
v=7
j:c=l1+v
L=Fn10881(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{d=g
goto b
}
switch l2-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
default:}
*_i32(a,uint32(b))=l2
Fn13880(m,9142160,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=g
b:m.G0=b+352
return d
g:k=l1+1
e=q
l=6
f=r
q:n=int32(*_u8(a,uint32(e)))
if n==0{h=e
i=f
goto d
}
if l==0{h=e
i=f
goto d
}
if f!=n{goto r
}
s:o=1
s=e+o
t=int32(*_u8(a,uint32(k)))
if t!=0{k=k+o
e=s
l=l-o
f=t
goto q
}
u=s
goto h
r:G=Fn37838(m,f)
a=m.M
H=Fn37838(m,n)
a=m.M
if G!=H{h=e
i=f
goto d
}
goto s
i:v=g
goto j
a:return 0
c:if j== -1{goto t
}
p=0
Fn8856(m,p,p,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=1
goto b
p:am= *_i32(a,uint32(l3))
an=Fn14107(m,c,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j=an
goto c
e:aj=Fn14109(m,c,-1,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=aj
goto c
o:D= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+348)=D
E=D
goto e
n:B=Fn14093(m,l3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if B==0{C= -1
goto u
}
ag= *_i32(a,uint32(B)+8)
*_i32(a,uint32(b+348))=ag
C=0
u:if C==0{goto v
}
*_i32(a,uint32(b)+64)=l3
Fn11192(m,l0,l4,8,2,1,29,8613468,b- -64)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=g
goto b
f:ad=Fn14109(m,c,A,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
j=ad
goto c
m:z= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+348)=z
A=z
goto f
l:x=Fn14092(m,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x==0{y= -1
goto w
}
aa= *_i32(a,uint32(x)+8)
*_i32(a,uint32(b+348))=aa
y=0
w:if y==0{goto x
}
*_i32(a,uint32(b)+48)=l3
Fn11192(m,l0,l4,8,2,1,29,8613442,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=g
goto b
k:O=Fn14106(m,c,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto y
}
z:X=Fn14101(m,c,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j=X
goto c
y:w=Fn37934(m,c,8437053)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if w==0{goto A
}
V=Fn37923(m,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto z
A:R= *(*int32)(unsafe.Add(a,_consts[42]))
S=Fn10949(m,R,b+80,256)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+36)=S
*_i32(a,uint32(b)+32)=c
Fn11192(m,l0,l4,8,2,1,17,8617332,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=0
goto b
x:ab= *_i32(a,uint32(b)+348)
A=ab
goto f
v:ah= *_i32(a,uint32(b)+348)
E=ah
goto e
t:ap= *(*int32)(unsafe.Add(a,_consts[42]))
aq=Fn10949(m,ap,b+80,256)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+16)=aq
Fn11192(m,l0,l4,8,2,1,29,8629299,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=0
goto b
}
func Fn11223(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,b,j,k,d,l,n,o,c,p,e,q,r,f int32
var s int32
_=l
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+32)
if j==0{c=b
goto a
}
k= *_i32(a,uint32(b))
if k==0{c=b
goto a
}
d=0
l=Fn11208(m,l0,d,d,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0))
c=o
a:p= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=p&2147483647
e= *_i32(a,uint32(c)+12)
if e==0{goto d
}
q=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
f=q
e:s=m.G0
m.G0=s+32
return f
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d:f=0
goto e
}
func Fn11311(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,o,p,H,c,I,J,e,d,q,r,f,s,g,t int32
var u,v,w,x,K,L,N,h,y,O,i,z,A,P,j,Q int32
var R,S,T,U,V,W,X,Y,k,B,Z,l,C,D,aa,n int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,E,ak,F,al,am int32
var an,ao int64
G=m.G0
b=G-16
m.G0=b
o= *_i32(a,uint32(l0)+56)
p= *_i32(a,uint32(l1)+60)
H=int32(*_u8(a,uint32(o+p<<4)+8))
if H==254{goto a
}
c= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(c)+8)
J= *_i32(a,uint32(l1)+64)
e=I+J*56
d= *_i32(a,uint32(e)+24)
q= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+8)=255
r=q+d<<2
f= *_i32(a,uint32(l1)+4)
if f<0{goto d
}
Z= *_i32(a,uint32(r))
if f!=Z{goto e
}
n=d
f:ab= *_i32(a,uint32(l0)+24)
ao= *_i64(a,uint32(ab+int32(uint32(n)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(ao)>>(uint(base.I64_extend_i32_u(n))%64)))&1==0{goto b
}
ac= *_i32(a,uint32(l1)+80)
ad= *_i32(a,uint32(ac))
ae= *_i32(a,uint32(c)+40)
af=int32(*_u8(a,uint32(ae+p<<5)+28))
Fn11326(m,b,o+ad<<4,base.B2i32(af&48!=16))
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
b:ah= *_i32(a,uint32(l1)+60)
Fn11315(m,l0,l0,ah,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
aj=int32(*_u8(a,uint32(b)+9))
if aj==0{goto a
}
E= *_i32(a,uint32(b))
ak= *_i32(a,uint32(E))
F=ak-1
*_i32(a,uint32(E))=F
if F!=0{goto a
}
al= *_i32(a,uint32(b))
Fn13802(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
a:m.G0=b+16
return
d:s= *_i32(a,uint32(e)+20)
if s==0{goto b
}
g=0
t=s
g:u=2
v=g<<(uint(u)%32)
w= *_i32(a,uint32(r+v))
x= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(x)+12)
L= *_i32(a,uint32(x)+8)
N= *_i32(a,uint32(l1)+64)
h= *_i32(a,uint32(L+N*56)+24)
y=K+h<<(uint(u)%32)
O= *_i32(a,uint32(y))
if w!=O{goto h
}
j=h
i:Q= *_i32(a,uint32(l0)+24)
an= *_i64(a,uint32(Q+int32(uint32(j)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(an)>>(uint(base.I64_extend_i32_u(j))%64)))&1!=0{goto j
}
k=t
k:B=g+1
if uint32(B)<uint32(k){g=B
t=k
goto g
}
goto b
h:i=y+4
z=h
l:A=z+1
P= *_i32(a,uint32(i))
if w!=P{i=i+4
z=A
goto l
}
j=A
goto i
j:R= *_i32(a,uint32(l0)+56)
S= *_i32(a,uint32(l1)+80)
T= *_i32(a,uint32(S+v))
U= *_i32(a,uint32(c)+40)
V= *_i32(a,uint32(l1)+60)
W=int32(*_u8(a,uint32(U+V<<5)+28))
Fn11326(m,b,R+T<<4,base.B2i32(W&48!=16))
a=m.M
X=m.ExcPending
if X==0{Y= *_i32(a,uint32(e)+20)
k=Y
goto k
}
c:return
e:l=d<<2+q+4
C=d
m:D=C+1
aa= *_i32(a,uint32(l))
if f!=aa{l=l+4
C=D
goto m
}
n=D
goto f
}
func Fn11400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,j,b,s,t,u,v,w,k,l,x,y,z,n,A,g int32
var B,C,D,E,F,h,G,H,I,J,K,L,o,N,i,O int32
var e,P,c int32
var p,q,Q,r,f int64
d= -1
j= *_i32(a,uint32(l0)+68)
if l1==j{c=d
goto a
}
b=l1-24
d:s=int32(*_u8(a,uint32(b+23)))
if s==2{goto e
}
f:if b-4!=j{b=b-28
goto d
}
c=d
a:return c
g:u=int32(*_u8(a,uint32(b+20)))
switch u-1{case 0:goto h
case 1:goto i
default:c=d
goto a
case 35:goto j
case 36:goto k
}
l:goto g
e:t= *_i32(a,uint32(b+8))
if t==l2{goto l
}
goto f
b: *_i64(a,uint32(l3))=f
P= *_i32(a,uint32(b+e+24))
c=int32(uint32(P)>>4)-3
goto a
c:f=r
e= -24
goto b
i:H=int32(*_u8(a,uint32(b+21)))
if H!=8{c=d
goto a
}
I=int32(*_u8(a,uint32(b+22)))
if I!=1{c=d
goto a
}
J=int32(*_u8(a,uint32(l0)+7))
if J&2!=0{goto m
}
L= *_i32(a,uint32(l0)+124)
o=4
N= *_i32(a,uint32(b+o))
i=L+N<<(uint(o)%32)
n:O=int32(*_u8(a,uint32(i)+8))
if O!=4{c=d
goto a
}
Q= *_i64(a,uint32(i))
r=Q
goto c
h:k=int32(*_u8(a,uint32(b+22)))
l=int32(*_u8(a,uint32(b+21)))
if l==8{goto o
}
if l!=1{c=d
goto a
}
if k&255!=8{c=d
goto a
}
C=int32(*_u8(a,uint32(l0)+7))
if C&2!=0{goto p
}
E= *_i32(a,uint32(l0)+124)
F= *_i32(a,uint32(b))
h=E+F<<4
q:G=int32(*_u8(a,uint32(h)+8))
if G!=4{c=d
goto a
}
q= *_i64(a,uint32(h))
if q==int64(-9223372036854775807-1){c=d
goto a
}
f=0-q
e= -20
goto b
j:w=int32(*_u8(a,uint32(b+21)))
if w!=8{c=d
goto a
}
f=1
e= -24
goto b
k:v=int32(*_u8(a,uint32(b+21)))
if v!=8{c=d
goto a
}
f= -1
e= -24
goto b
o:if k&255!=1{c=d
goto a
}
x=int32(*_u8(a,uint32(l0)+7))
if x&2!=0{goto r
}
z= *_i32(a,uint32(l0)+124)
n=4
A= *_i32(a,uint32(b+n))
g=z+A<<(uint(n)%32)
s:B=int32(*_u8(a,uint32(g)+8))
if B!=4{c=d
goto a
}
p= *_i64(a,uint32(g))
if p==int64(-9223372036854775807-1){c=d
goto a
}
r=0-p
goto c
r:y= *_i32(a,uint32(b+4))
g=y
goto s
p:D= *_i32(a,uint32(b))
h=D
goto q
m:K= *_i32(a,uint32(b+4))
i=K
goto n
}
func Fn11651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,u,e,f,L,v,w,x,l,n,y,N,z,O,A,o int32
var B,p,C,P,D,Q,j,E,q,F,G,r,g,R,h,S int32
var k,H,s,I,J,t,i,T,c,U,V,b,d,W int32
K= *(*int32)(unsafe.Add(a,_consts[53]))
u= *_i32(a,uint32(K)+12)
e= *_i32(a,uint32(u)+16)
f= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(f)+16)
if e!=L{goto d
}
v=20
w=f+v
x=u+v
if w==x{goto g
}
if e==0{goto e
}
l=w
n=x
y=e
h:N=int32(*_u8(a,uint32(l)))
z=int32(*_u8(a,uint32(N)+uint32(_consts[60])))
O=int32(*_u8(a,uint32(n)))
A=int32(*_u8(a,uint32(O)+uint32(_consts[60])))
if z==A{goto i
}
p=z-A
f:if p!=0{goto d
}
C= *_i32(a,uint32(f)+4)
if C&64!=0{goto b
}
P= *_i32(a,uint32(f))
D=P-1
*_i32(a,uint32(f))=D
if D!=0{goto b
}
if C&128!=0{goto j
}
Fn11415(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
b:j= *(*int32)(unsafe.Add(a,_consts[61]))
E= *_i32(a,uint32(j)+4)
q= *_i32(a,uint32(j))
if 16<=uint32(E-q){goto k
}
F=32
G=E-j
if uint32(G)<=uint32(F){goto l
}
r=G
m:g=Fn11462(m,r)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
*_i32(a,uint32(g)+8)=j
*(*int32)(unsafe.Add(a,_consts[61]))=g
*_i32(a,uint32(g)+4)=g+r
*_i32(a,uint32(g))=g+32
h=g+16
n: *_i32(a,uint32(h)+8)=l0
*_i32(a,uint32(h))=275
if l0==0{b=h
d=28088592
goto a
}
S=int32(*_u16(a,uint32(l0)))
switch S+ -64{case 0:goto o
case 1:goto p
default:}
b=h
d=l0+4
a:W= *_i32(a,uint32(d))
*_i32(a,uint32(b)+4)=W
return b
d:k= *(*int32)(unsafe.Add(a,_consts[61]))
H= *_i32(a,uint32(k)+4)
s= *_i32(a,uint32(k))
if 16<=uint32(H-s){goto q
}
I=32
J=H-k
if uint32(J)<=uint32(I){goto r
}
t=J
s:i=Fn11462(m,t)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*_i32(a,uint32(i)+8)=k
*(*int32)(unsafe.Add(a,_consts[61]))=i
*_i32(a,uint32(i)+4)=i+t
*_i32(a,uint32(i))=i+32
c=i+16
t: *_i32(a,uint32(c)+12)=l1
*_i32(a,uint32(c)+8)=l0
*_i32(a,uint32(c))=517
if l0!=0{goto u
}
V=int32(*_u16(a,uint32(l1)))
switch V+ -64{case 0:goto v
case 1:goto w
default:}
b=c
d=l1+4
goto a
g:p=0
goto f
e:p=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto f
i:o=1
B=y-o
if B!=0{l=l+o
n=n+o
y=B
goto h
}
goto e
j:Fn38023(m,f)
a=m.M
goto b
c:return 0
k: *_i32(a,uint32(j))=q+16
h=q
goto n
l:r=F
goto m
p:b=h
d=l0+20
goto a
o:b=h
d=l0+20
goto a
q: *_i32(a,uint32(k))=s+16
c=s
goto t
r:t=I
goto s
u:U=int32(*_u16(a,uint32(l0)))
switch U+ -64{case 0:goto x
case 1:goto y
default:}
b=c
d=l0+4
goto a
y:b=c
d=l0+20
goto a
x:b=c
d=l0+20
goto a
w:b=c
d=l1+20
goto a
v:b=c
d=l1+20
goto a
}
func Fn11678(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,D,E,r,F,c,s,G,H,t,I,J,K,b,u,v int32
var L,N,O,d,P,e,Q,f,R,S,T,g,w,U,h,V int32
var i,W,j,X,Y,Z,k,x,aa,l,ab,n,y,z,A,o int32
var ac,p,ad,ae,af,q,B,ag,ah,ai int32
_,_,_=R,X,ad
C=m.G0
D=m.G4
if C-D<65536{goto h
}
E=m.G0
m.G0=E-32
if l1==0{goto c
}
r=int32(*_u16(a,uint32(l1)))
if base.B2i32(r!=142)&base.B2i32(r!=132)==0{goto i
}
Fn11679(m,l0,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11674(m,l0,l1,0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=int32(*_u16(a,uint32(l1)))
if uint32(b)<=532{goto j
}
v=b-533
if 9<uint32(v){goto e
}
if int32(1)<<(uint(v)%32)&617==0{goto e
}
b:l= *_i32(a,uint32(l0))
if l==0{goto k
}
ab= *_i32(a,uint32(l)+16)
z=ab
A=l
l:o=z+1
ac= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(ac){q=o
B=A
goto m
}
p=o
n:ad=Fn13743(m,l0,p,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0))
q=p
B=af
m:ag=10
*_u8(a,uint32(q+B+19))=uint8(ag)
ah= *_i32(a,uint32(l0))
*_i32(a,uint32(ah)+16)=q
c:ai=m.G0
m.G0=ai+32
return
h:base.Wasm_trap_unreachable()
for{}
i:F= *_i32(a,uint32(l1)+8)
if F==0{goto c
}
c=l1+12
s=0
o:G= *_i32(a,uint32(c))
Fn11678(m,l0,G,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=s+1
I= *_i32(a,uint32(l1)+8)
if uint32(t)<uint32(I){c=c+4
s=t
goto o
}
goto c
a:return
f:y= *_i32(a,uint32(l0))
*_i32(a,uint32(y)+16)=n
z=n
A=y
goto l
d:h= *_i32(a,uint32(l0))
if h==0{goto p
}
V= *_i32(a,uint32(h)+16)
i=V+1
W= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(W){k=i
x=h
goto q
}
j=i
r:X=Fn13743(m,l0,j,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0))
k=j
x=Z
q:aa=59
*_u8(a,uint32(k+x+19))=uint8(aa)
n=k
goto f
g:if b==133{goto b
}
if b==279{goto b
}
goto d
e:switch b-772{case 0:goto b
case 1:goto d
case 2:goto s
default:}
if uint32(b-1024)<2{goto b
}
goto d
t:if u==1{goto g
}
goto b
j:u=b-68
if uint32(u)<=3{goto t
}
goto g
s:L= *_i32(a,uint32(l1)+12)
N= *_i32(a,uint32(L)+12)
O= *_i32(a,uint32(N)+20)
if O!=0{goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto u
}
P= *_i32(a,uint32(d)+16)
e=P+1
Q= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(Q){g=e
w=d
goto v
}
f=e
w:R=Fn13743(m,l0,f,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0))
g=f
w=T
v:U=59
*_u8(a,uint32(g+w+19))=uint8(U)
n=g
goto f
u:f=1
goto w
p:j=1
goto r
k:p=1
goto n
}
func Fn12334(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,L,d,j,k,N,O,e,l,n,P,o,p,q int32
var r,s,Q,R,g,t,S,u,v,T,U,w,V,W,h,X int32
var Y,Z,b,x,aa,ab,y,ac,ad,z,ae,af,ag,A,ah,ai int32
var c,B,C,D,aj,i,E,ak,f,al,F,G,H,am,an int32
var ao int64
I=m.G0
J=m.G4
if I-J<65536{goto f
}
K=m.G0
m.G0=K-32
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
d=l0+L
j= *_i32(a,uint32(l1)+32)
k=l0+j
N=int32(*_u8(a,uint32(k)+8))
if N==0{goto g
}
e=k
h:l=int32(*_u8(a,uint32(d)+8))
if l!=8{goto i
}
o=d
j:p= *_i32(a,uint32(o))
q= *_i32(a,uint32(l1)+8)
r=l0+q
s=int32(*_u8(a,uint32(r)+8))
if s==0{goto k
}
g=r
t=s
l:if t&255!=6{goto m
}
S= *_i32(a,uint32(g))
b=0
x=S
n:aa=int32(*_u8(a,uint32(e)+8))
if aa==10{goto o
}
y=e
p:ac= *_i32(a,uint32(p)+20)
ad= *_i32(a,uint32(ac)+24)
z=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,x,y,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if b==0{goto c
}
af=int32(*_u8(a,uint32(b)+4))
if af&64!=0{goto c
}
ag= *_i32(a,uint32(b))
A=ag-1
*_i32(a,uint32(b))=A
if A!=0{goto c
}
Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ai=int32(*_u8(a,uint32(l1)+27))
if ai==0{goto b
}
if z==0{goto b
}
c=z
q:B= *_i32(a,uint32(c)+8)
if B&65280==0{f=c
goto d
}
if B&255==10{goto r
}
i=c
s:E= *_i32(a,uint32(i))
ak= *_i32(a,uint32(E))
*_i32(a,uint32(E))=ak+1
f=i
d:al= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(l1)+12)
ao= *_i64(a,uint32(f))
*_i64(a,uint32(l0+F))=ao
G=F
H=al
t: *_i32(a,uint32(l0+G)+8)=H
b:am= *_i32(a,uint32(l0))
an=m.G0
m.G0=an+32
return am+56
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,j,l0)
a=m.M
O=m.ExcPending
if O==0{e=28089048
goto h
}
a:return 0
m:h=Fn13649(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h!=0{b=h
x=h
goto n
}
Y=int32(*_u8(a,uint32(l1)+27))
if Y&6==0{goto b
}
Z= *_i32(a,uint32(l1)+12)
G=Z
H=0
goto t
e:u= *_i32(a,uint32(l1)+8)
v=l0+u
T=int32(*_u8(a,uint32(v)+8))
if T!=0{goto u
}
Fn12090(m,u,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
w=28089048
v:Fn12307(m,d,w,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(l1)+27))
if W==0{goto b
}
c=28089048
goto q
i:if l!=10{goto e
}
n= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(n)+16))
if P!=8{goto e
}
o=n+8
goto j
k:Fn12090(m,q,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
g=28089048
t=R
goto l
u:w=v
goto v
o:ab= *_i32(a,uint32(e))
y=ab+8
goto p
r:C= *_i32(a,uint32(c))
D=C+8
aj=int32(*_u8(a,uint32(C)+17))
if aj==0{f=D
goto d
}
i=D
goto s
}
func Fn12371(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,c,p,g,J,q,K,r,L,s,N,O,h,t,u,d int32
var P,Q,v,R,i,e,w,x,S,T,y,z,j,U,b,f int32
var k,V,l,W,X,n,A,Y,Z,B,aa,C,ab,D,ac,E int32
var F,ad,ae,o,af,G,ag,H,ah,ai,aj int32
var ak int64
*_i32(a,uint32(l0))=l1
I= *_i32(a,uint32(l1)+8)
c=l0+I
p=int32(*_u8(a,uint32(c)+8))
if p!=0{goto g
}
*_i32(a,uint32(c)+8)=1
r=l1+4
L= *_i32(a,uint32(l1)+4)
s=l0+L
N=int32(*_u8(a,uint32(s)+8))
if N!=12{z=r
goto c
}
O= *_i32(a,uint32(s))
t=O
u=r
h:d=Fn11437(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(d))=111669149697
*_i32(a,uint32(d)+24)=0
Q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=778
ak= *_i64(a,uint32(c))
*_i32(a,uint32(c))=d
*_i32(a,uint32(d)+16)=Q
*_i64(a,uint32(d)+8)=ak
i=d
e=t
w=u
x=2
i: *_i32(a,uint32(i))=x
S=int32(*_u8(a,uint32(e)+9))
if S!=0{goto j
}
y=0
k: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=i
b=y
f=e
k=w
d:V=int32(*_u8(a,uint32(l1)+27))
if V==0{goto e
}
l= *_i32(a,uint32(f))
W= *_i32(a,uint32(f)+4)
X= *_i32(a,uint32(l1)+12)
n=l0+X
A= *_i32(a,uint32(f)+8)
*_i32(a,uint32(n)+8)=A
*_i32(a,uint32(n)+4)=W
*_i32(a,uint32(n))=l
if A&65280==0{goto e
}
Y= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Y+1
e:if b==0{goto b
}
Z= *_i32(a,uint32(b))
B=Z-1
*_i32(a,uint32(b))=B
if B==0{goto l
}
C= *_i32(a,uint32(b)+4)
if C==26{goto m
}
E=b
F=C
n:if F&-1008!=0{goto b
}
Fn13207(m,E)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:ae= *_i32(a,uint32(k))
o=l0+ae
af=int32(*_u8(a,uint32(o)+9))
if af==0{goto f
}
G= *_i32(a,uint32(o))
ag= *_i32(a,uint32(G))
H=ag-1
*_i32(a,uint32(G))=H
if H!=0{goto f
}
ah= *_i32(a,uint32(o))
Fn13802(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:aj= *_i32(a,uint32(l0))
return aj+28
c:j=0
Fn13876(m,j,8521714,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=j
f=28089048
k=z
goto d
o:if c==h{goto p
}
v= *_i32(a,uint32(c))
R= *_i32(a,uint32(v))
i=v
e=h
w=g
x=R+1
goto i
q:h= *_i32(a,uint32(q))
if p==10{goto o
}
t=h
u=g
goto h
g:g=l1+4
J= *_i32(a,uint32(l1)+4)
q=l0+J
K=int32(*_u8(a,uint32(q)+8))
if K==12{goto q
}
z=g
goto c
a:return 0
p:b=0
f=h
k=g
goto d
j:T= *_i32(a,uint32(e))
y=T
goto k
l:Fn13802(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:ab=int32(*_u8(a,uint32(b)+17))
if ab&2==0{goto b
}
D= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(D)+4)
E=D
F=ac
goto n
}
func Fn12464(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,e,t,u,f,W,X,g,h,i,v,c,w,x,y int32
var z,Y,A,Z,B,C,aa,D,ab,j,ac,ad,ae,af,k,l int32
var E,F,G,n,H,I,J,K,ag,L,ah,N,O,o,P,ai int32
var d,aj,Q,p,R,q,b,S,ak,al,am,T,an,U,V,ao int32
var ap int32
r=0
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+4)
e=l0+s
t= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(u))
*_i32(a,uint32(e+t<<2))=f
W=int32(*_u8(a,uint32(u)+9))
if W!=0{goto c
}
d:g=1
h=t+g
if uint32(h)<=uint32(g){goto e
}
i=h
f:v=i&3
if uint32(h)<4{goto g
}
c=e
w=0
x=512
y=r
h:z= *_i32(a,uint32(c+12))
Y= *_i32(a,uint32(z)+16)
A= *_i32(a,uint32(c+8))
Z= *_i32(a,uint32(A)+16)
B=4
C= *_i32(a,uint32(c+B))
aa= *_i32(a,uint32(C)+16)
D= *_i32(a,uint32(c))
ab= *_i32(a,uint32(D)+16)
j=Y+(Z+(aa+(ab+w)))
ac= *_i32(a,uint32(z)+4)
ad= *_i32(a,uint32(A)+4)
ae= *_i32(a,uint32(C)+4)
af= *_i32(a,uint32(D)+4)
k=ac&(ad&(ae&(x&af)))
l=y+B
if i&-4!=l{c=c+16
w=j
x=k
y=l
goto h
}
if v==0{o=j
P=k
goto i
}
E=j
F=k
G=l
j:n=l0+(s+G<<2)
H=E
I=F
J=v
k:K= *_i32(a,uint32(n))
ag= *_i32(a,uint32(K)+16)
L=ag+H
ah= *_i32(a,uint32(K)+4)
N=I&ah
O=J-1
if O!=0{n=n+4
H=L
I=N
J=O
goto k
}
o=L
P=N
i:ai= *_i32(a,uint32(l1)+12)
d=Fn11462(m,(o+28)&-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
Q=l0+ai
*_i32(a,uint32(Q)+8)=262
*_i32(a,uint32(Q))=d
*_i32(a,uint32(d)+4)=P|22
p=d+20
R=0
q=e
l:b= *_i32(a,uint32(q))
S= *_i32(a,uint32(b)+16)
if S!=0{goto m
}
n:ak= *_i32(a,uint32(b)+16)
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto b
}
am= *_i32(a,uint32(b))
T=am-1
*_i32(a,uint32(b))=T
if T!=0{goto b
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:U=p+ak
V=R+1
ao= *_i32(a,uint32(l1)+16)
if uint32(V)<=uint32(ao){p=U
R=V
q=q+4
goto l
}
ap=0
*_u8(a,uint32(U))=uint8(ap)
return l1+28
c:X= *_i32(a,uint32(f))
*_i32(a,uint32(f))=X+1
goto d
e:i=g
goto f
g:E=0
F=512
G=r
goto j
a:return 0
m:base.MemoryCopy(m,p,b+20,S)
goto n
}
func Fn13153(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,e,Q,f,s,t,u,R,j,S,b,T,U,v,V,W int32
var X,k,Y,w,Z,x,y,aa,z,A,g,ab,B,l,c,C int32
var D,E,ac,n,F,ad,h,ae,G,af,ag,o,ah,H,ai,I int32
var J,aj,ak,p,al,K,am,L,an,ao,ap,q,aq,N,ar,O int32
var i,as,at,au,r int32
var d,av,aw,ax int64
P= *_i32(a,uint32(l1)+8)
e=l0+P
Q= *_i32(a,uint32(l1)+4)
f=l0+Q
s=int32(*_u8(a,uint32(f)+8))
if s!=7{goto i
}
j=f
j:S=int32(*_u8(a,uint32(e)+8))
if S==4{goto k
}
*_i32(a,uint32(l0))=l1
Fn12572(m,j,e,14,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l1)+4)
k=l0+X
Y=int32(*_u8(a,uint32(k)+9))
if Y==0{goto a
}
w= *_i32(a,uint32(k))
Z= *_i32(a,uint32(w))
x=Z-1
*_i32(a,uint32(w))=x
if x==0{i=k
goto c
}
a:au= *_i32(a,uint32(l0))
r=au
e:return r+28
c:as= *_i32(a,uint32(i))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto a
d:an= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+an)+8)=1
*_i32(a,uint32(l0))=l1
Fn12073(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
ap= *_i32(a,uint32(l1)+4)
q=l0+ap
aq=int32(*_u8(a,uint32(q)+9))
if aq==0{goto a
}
N= *_i32(a,uint32(q))
ar= *_i32(a,uint32(N))
O=ar-1
*_i32(a,uint32(N))=O
if O!=0{goto a
}
i=q
goto c
f: *_i32(a,uint32(l0))=l1
Fn12576(m,J,e,l1,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak= *_i32(a,uint32(l1)+4)
p=l0+ak
al=int32(*_u8(a,uint32(p)+9))
if al==0{goto a
}
K= *_i32(a,uint32(p))
am= *_i32(a,uint32(K))
L=am-1
*_i32(a,uint32(K))=L
if L!=0{goto a
}
i=p
goto c
i:if s!=10{J=f
goto f
}
t= *_i32(a,uint32(f))
u=t+8
R=int32(*_u8(a,uint32(t)+16))
if R!=7{J=u
goto f
}
j=u
goto j
g:C= *_i32(a,uint32(c)+8)
if C&65280==0{h=c
goto h
}
if C&255==10{goto l
}
n=c
m:F= *_i32(a,uint32(n))
ad= *_i32(a,uint32(F))
*_i32(a,uint32(F))=ad+1
h=n
h:ax= *_i64(a,uint32(h))
ae= *_i32(a,uint32(l1)+12)
G=l0+ae
af= *_i32(a,uint32(h)+8)
*_i32(a,uint32(G)+8)=af
*_i64(a,uint32(G))=ax
*_i32(a,uint32(l0))=l1
ag= *_i32(a,uint32(l1)+4)
o=l0+ag
ah=int32(*_u8(a,uint32(o)+9))
if ah==0{r=l1
goto e
}
H= *_i32(a,uint32(o))
ai= *_i32(a,uint32(H))
I=ai-1
*_i32(a,uint32(H))=I
if I==0{i=o
goto c
}
r=l1
goto e
n:y= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(b)+12)
z= *_i32(a,uint32(y+(aa|base.I32_wrap_i64(d))<<2))
if z!= -1{goto o
}
p:l=0
q:if l==0{goto d
}
c=l
goto g
k:d= *_i64(a,uint32(e))
b= *_i32(a,uint32(j))
T=int32(*_u8(a,uint32(b)+8))
if T&4==0{goto n
}
av=int64(*_u32(a,uint32(b)+20))
if uint64(av)<=uint64(d){goto d
}
U= *_i32(a,uint32(b)+16)
v=U+base.I32_wrap_i64(d)<<4
V=int32(*_u8(a,uint32(v)+8))
if V!=0{c=v
goto g
}
goto d
b:return 0
o:A=z
r:g=A+y
aw= *_i64(a,uint32(g)+16)
if aw!=d{goto s
}
ab= *_i32(a,uint32(g)+24)
if ab==0{l=g
goto q
}
s:B= *_i32(a,uint32(g)+12)
if B!= -1{A=B
goto r
}
goto p
l:D= *_i32(a,uint32(c))
E=D+8
ac=int32(*_u8(a,uint32(D)+17))
if ac==0{h=E
goto h
}
n=E
goto m
}
func Fn13392(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,c,A,f,g,B,j,C,D,E,k,F,G,l,n int32
var o,H,I,J,b,K,L,h,p,N,O,P,Q,R,S,e int32
var T,q,U,V,W,X,r,d,s,Y,t,u,Z,aa,i,v int32
var ab,w,x int32
y=int32(*_u8(a,uint32(l1)+8))
if y==6{goto b
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
c=Fn13655(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==1{goto e
}
*_i32(a,uint32(l1))=c
G= *_i32(a,uint32(c)+4)
if G&64!=0{goto f
}
l=262
g: *_i32(a,uint32(l1)+8)=l
b:n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n)+16)
H=int32(*_u8(a,uint32(l2)+8))
if H!=6{goto h
}
b=n
i:K= *_i32(a,uint32(l2))
L= *_i32(a,uint32(K)+16)
h=L+o
p=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
N=int32(*_u8(a,uint32(b)+4))
if N&64!=0{goto c
}
O= *_i32(a,uint32(b))
if O!=1{goto c
}
if p&1!=0{goto j
}
R=Fn11467(m,b,1,h,24)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=R
k: *_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=h
T= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=T& -513
i=e
d: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=i
v= *_i32(a,uint32(l2))
ab= *_i32(a,uint32(v)+16)
w=ab+1
if w!=0{goto l
}
m:return
a:return
e:f= *_i32(a,uint32(c)+16)
g=Fn11413(m,(f+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=644245094401
j=g+20
if f!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
C=0
*_u8(a,uint32(f+j))=uint8(C)
D=int32(*_u8(a,uint32(c)+4))
if D&64!=0{goto b
}
E= *_i32(a,uint32(c))
k=E-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
Fn11415(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
n:base.MemoryCopy(m,j,c+20,f)
goto o
f:l=6
goto g
h:Fn13646(m,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l1))
b=J
goto i
c:q=(h+28)& -8
if p&1!=0{goto p
}
W=Fn11462(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
r=22
d=W
q: *_i32(a,uint32(d)+16)=h
*_i32(a,uint32(d)+4)=r
*_i64(a,uint32(d)+8)=0
s=1
*_i32(a,uint32(d))=s
Y= *_i32(a,uint32(b)+16)
t=Y+s
if t!=0{goto r
}
s:Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{i=d
goto d
}
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa-1
i=d
goto d
j:P=Fn11468(m,b,1,h,24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=P
goto k
p:U=Fn11413(m,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=150
d=U
goto q
r:u=20
base.MemoryCopy(m,d+u,b+u,t)
goto s
l:x=20
base.MemoryCopy(m,i+o+x,v+x,w)
goto m
}
func Fn13409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var L,N,O,f,e,s,k,P,t,l,u,g,h,v,Q,R int32
var w,n,x,o,i,b,p,y,q,z,S,A,T,B,U,V int32
var W,X,Y,Z,aa,d,ab,ac,C,ad,ae,af,ag,ah,ai,D int32
var aj,E,ak,al,j,F,am,G,H,an,I,J,ao,c int32
var K,ap,aq,r,ar int64
_,_=Z,ap
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
f=O-16
m.G0=f
e= -1
s= *(*int32)(unsafe.Add(a,_consts[64]))
K= *_i64(a,uint32(l0)+8)
if K==0{goto j
}
r=K
k:k= *_i32(a,uint32(s)+16)
P= *_i32(a,uint32(s)+12)
t= *_i32(a,uint32(k+(P|base.I32_wrap_i64(r))<<2))
if t== -1{goto l
}
l=t+k
u= *_i32(a,uint32(l)+24)
if u==l0{o=l
goto e
}
g=l
h=u
m:ar= *_i64(a,uint32(g)+16)
if ar!=r{goto d
}
if h==0{goto d
}
v= *_i32(a,uint32(h)+16)
Q= *_i32(a,uint32(l0)+16)
if v!=Q{goto d
}
R=Fn37983(m,h+20,l0+20,v)
a=m.M
if R==0{o=g
goto e
}
d:w= *_i32(a,uint32(g)+12)
if w== -1{goto n
}
n=w+k
x= *_i32(a,uint32(n)+24)
if x!=l0{g=n
h=x
goto m
}
o=n
e:i=o
f:if i==0{c=e
goto a
}
b= *_i32(a,uint32(i))
p=int32(*_u8(a,uint32(b)+36))
if l2!=4{q=p
goto g
}
if l3!=4{q=p
goto g
}
y=4
*_u8(a,uint32(b)+36)=uint8(y)
q=y
g:z=int32(*_u8(a,uint32(b)+38))
if l2&q&255==0{c=e
goto a
}
S= *(*int32)(unsafe.Add(a,_consts[65]))
if S==0{goto o
}
p:if z&1==0{goto q
}
r:d= *_i32(a,uint32(b)+20)
ab=int32(*_u8(a,uint32(l1)+4))
if ab&64==0{goto s
}
t:C= *_i32(a,uint32(b)+4)
if C!=0{goto u
}
v:if z&1==0{goto b
}
ai= *_i32(a,uint32(b)+24)
if ai==d{goto b
}
D= *_i32(a,uint32(d)+4)
if D&64!=0{goto b
}
aj= *_i32(a,uint32(d))
E=aj-1
*_i32(a,uint32(d))=E
if E!=0{goto b
}
if D&128!=0{goto w
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
b:al= *_i32(a,uint32(b)+20)
if d==al{goto x
}
j=0
F= *_i32(a,uint32(l1)+4)
if F&64!=0{c=j
goto a
}
am= *_i32(a,uint32(l1))
G=am-1
*_i32(a,uint32(l1))=G
if G!=0{c=j
goto a
}
if F&128==0{J=j
goto h
}
Fn38023(m,l1)
a=m.M
c=j
a:m.G0=f+16
return c
i:base.Wasm_trap_unreachable()
for{}
j:ap=Fn13772(m,l0)
a=m.M
aq= *_i64(a,uint32(l0)+8)
r=aq
goto k
l:i=0
goto f
n:i=0
goto f
o:A=Fn11440(m)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*(*int32)(unsafe.Add(a,_consts[65]))=A
B=0
Fn13253(m,A,8,B,B)
a=m.M
U=m.ExcPending
if U==0{goto p
}
c:return 0
q:V=1
*_u8(a,uint32(b)+38)=uint8(V)
*_u8(a,uint32(b)+37)=uint8(p)
W= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=W
X= *(*int32)(unsafe.Add(a,_consts[65]))
Y= *_i32(a,uint32(b))
*_i32(a,uint32(f)+8)=13
*_i32(a,uint32(f))=b
Z=Fn13284(m,X,Y,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
goto r
s:ac= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ac+1
goto t
h:Fn11415(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
c=J
goto a
y:H= *_i32(a,uint32(l1)+4)
if H&64!=0{c=e
goto a
}
an= *_i32(a,uint32(l1))
I=an-1
*_i32(a,uint32(l1))=I
if I!=0{c=e
goto a
}
if H&128==0{J=e
goto h
}
Fn38023(m,l1)
a=m.M
c=e
goto a
u:ad= *_i32(a,uint32(b)+8)
ae= *_i32(a,uint32(b)+12)
af= *_i32(a,uint32(b)+16)
ag=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,l1,ad,ae,af,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if ag!=0{goto y
}
goto v
w:Fn38023(m,d)
a=m.M
goto b
x: *_i32(a,uint32(b)+20)=l1
c=0
goto a
}
func Fn13453(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,W,g,y,z,X,l,n,A,Y,B,Z,aa,ab,f,C int32
var o,D,E,p,c,ac,b,F,e,G,ad,H,I,ae,J,af int32
var d,q,ag,K,r,L,h,i,N,ah,ai,O,s,P,t,j int32
var aj,Q,R,ak,S,T,al,u,k,U,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax int32
var v,V,ay,az,w,aA int64
_=ay
x=0
W=m.G0
g=W-16
m.G0=g
y= *(*int32)(unsafe.Add(a,_consts[66]))
z= *_i32(a,uint32(l1)+312)
if z==x{goto h
}
X= *_i32(a,uint32(l1)+328)
l=X
n=z-1
i:A= *_i32(a,uint32(l))
Y=base.B2i32(A==y)
if A==y{goto j
}
if n!=0{l=l+4
n=n-1
goto i
}
j:B=Y
k:if B==0{goto l
}
aw= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(g))=aw
Fn13872(m,1,8930747,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
h:B=0
goto k
l:Z=int32(*_u8(a,uint32(l1)))
if Z==1{goto m
}
f= *(*int32)(unsafe.Add(a,_consts[67]))
C= *_i32(a,uint32(f)+4)
o= *_i32(a,uint32(f))
if 24<=uint32(C-o){goto n
}
D=40
E=C-f
if uint32(E)<=uint32(D){goto o
}
p=E
p:c=Fn11462(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
*_i32(a,uint32(c)+8)=f
*(*int32)(unsafe.Add(a,_consts[67]))=c
*_i32(a,uint32(c)+4)=c+p
*_i32(a,uint32(c))=c+40
b=c+16
e: *_i32(a,uint32(l1)+284)=b
v=0
*_i64(a,uint32(b)+16)=v
*_i64(a,uint32(b)+8)=v
*_i64(a,uint32(b))=v
F=0
e=l1+48
G=Fn13251(m,e,9006018,6)
a=m.M
if G!=0{goto q
}
H=x
r: *_i32(a,uint32(b)+20)=H
I=Fn13251(m,e,9019611,5)
a=m.M
if I!=0{goto s
}
J=F
t: *_i32(a,uint32(b)+4)=J
af= *(*int32)(unsafe.Add(a,_consts[53]))
d= *_i32(a,uint32(af)+96)
V= *_i64(a,uint32(d)+8)
if V==0{goto u
}
w=V
v:q= *_i32(a,uint32(e)+16)
ag= *_i32(a,uint32(e)+12)
K= *_i32(a,uint32(q+(ag|base.I32_wrap_i64(w))<<2))
if K== -1{goto w
}
r=K+q
L= *_i32(a,uint32(r)+24)
if L==d{t=r
goto f
}
h=r
i=L
x:aA= *_i64(a,uint32(h)+16)
if aA!=w{goto b
}
if i==0{goto b
}
N= *_i32(a,uint32(i)+16)
ah= *_i32(a,uint32(d)+16)
if N!=ah{goto b
}
ai=Fn37983(m,i+20,d+20,N)
a=m.M
if ai==0{t=h
goto f
}
b:O= *_i32(a,uint32(h)+12)
if O== -1{goto y
}
s=O+q
P= *_i32(a,uint32(s)+24)
if P!=d{h=s
i=P
goto x
}
t=s
f:j=t
g:if j!=0{goto z
}
Q=0
A: *_i32(a,uint32(b)+12)=Q
R=Fn13251(m,e,8485641,7)
a=m.M
if R!=0{goto B
}
S=F
C: *_i32(a,uint32(b)+8)=S
T=Fn13251(m,e,8451282,4)
a=m.M
if T!=0{goto D
}
u=0
E: *_i32(a,uint32(b)+16)=u
k= *_i32(a,uint32(l1)+296)
if k==3895{goto a
}
if k==0{goto a
}
if k==9854{goto a
}
U= *_i32(a,uint32(l1)+8)
if U==0{goto c
}
am= *_i32(a,uint32(U)+296)
if am!=k{goto c
}
an= *_i32(a,uint32(b)+20)
ao= *_i32(a,uint32(an)+12)
if ao==l1{goto a
}
ap= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(ap)+12)
if aq==l1{goto a
}
ar= *_i32(a,uint32(b)+12)
as= *_i32(a,uint32(ar)+12)
if as==l1{goto a
}
at= *_i32(a,uint32(b)+8)
au= *_i32(a,uint32(at)+12)
if au==l1{goto a
}
av= *_i32(a,uint32(u)+12)
if av!=l1{goto c
}
a: *_i32(a,uint32(l1)+296)=9854
c:m.G0=g+16
return 0
m:aa=Fn11413(m,24)
a=m.M
ab=m.ExcPending
if ab==0{b=aa
goto e
}
d:return 0
n: *_i32(a,uint32(f))=o+24
b=o
goto e
o:p=D
goto p
q:ad= *_i32(a,uint32(G))
H=ad
goto r
s:ae= *_i32(a,uint32(I))
J=ae
goto t
u:ay=Fn13772(m,d)
a=m.M
az= *_i64(a,uint32(d)+8)
w=az
goto v
w:j=0
goto g
y:j=0
goto g
z:aj= *_i32(a,uint32(j))
Q=aj
goto A
B:ak= *_i32(a,uint32(R))
S=ak
goto C
D:al= *_i32(a,uint32(T))
u=al
goto E
}
func Fn13636(m*base.Module,l0 int32){a:=m.M
var q,r,s,b,g,d,h,t,u,e,f,v,i,w,c,x int32
var y,j,k,z,A,B,l,C,D,E,n,F,G,H,I,J int32
var K,L,N,O,P,o,Q,R,p int32
var S,T,U int64
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
b=s-32
m.G0=b
c:g=int32(*_u8(a,uint32(l0)+8))
if g!=10{goto e
}
d= *_i32(a,uint32(l0))
h= *_i32(a,uint32(d))
if h==1{goto f
}
*_i32(a,uint32(d))=h-1
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+8)
v= *_i32(a,uint32(e)+12)
i= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+4)=v
*_i32(a,uint32(l0))=f
if i&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
goto c
d:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return
g: *_i32(a,uint32(b)+24)=0
n= *_i32(a,uint32(l0))
F= *_i32(a,uint32(n)+20)
G= *_i32(a,uint32(F)+72)
H=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,n,b+16,19)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H== -1{goto h
}
i:Fn13803(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
o=4
Q=int32(*_u8(a,uint32(b)+24))
if Q&254==o{goto j
}
*_i64(a,uint32(l0))=1
p=o
k: *_i32(a,uint32(l0)+8)=p
goto a
l:D= *_i32(a,uint32(l0))
T= *_i64(a,uint32(D)+8)
Fn13803(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=T
goto a
m: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=1
goto a
n: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
goto a
o:c= *_i32(a,uint32(l0))
x=int32(*_i8(a,uint32(c)+20))
if x<=57{goto p
}
q: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
r:A=int32(*_u8(a,uint32(c)+4))
if A&64!=0{goto a
}
B= *_i32(a,uint32(c))
l=B-1
*_i32(a,uint32(c))=l
if l!=0{goto a
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
e:switch g-1{case 0,1:goto n
case 2:goto m
default:goto a
case 5:goto o
case 7:goto g
case 8:goto l
}
f:S= *_i64(a,uint32(d)+8)
t= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l0)+8)=t
*_i64(a,uint32(l0))=S
Fn11458(m,d)
a=m.M
u=m.ExcPending
if u==0{goto c
}
b:return
p:y= *_i32(a,uint32(c)+16)
j=0
k=Fn13637(m,c+20,y,l0,l0,1,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+8)=k
if k!=0{goto r
}
goto q
h:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+16)
L= *_i32(a,uint32(K)+4)
N= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(b)+4)=N
*_i32(a,uint32(b))=L
Fn13870(m,2,8614725,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto i
j:U= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=U
R= *_i32(a,uint32(b)+24)
p=R
goto k
}
func Fn13675(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,e,h,k,l,n,c,o,D,E,p,F,G,H int32
var I,J,q,i,d,j,r,s,t,f,u,K,L,v,N,O int32
var P,Q,R,w,x,S,T,U,V,W,X,y,Y,b,Z int32
var aa,ab,z,ac,ad,g int64
_=W
A=m.G0
B=m.G4
if A-B<65536{goto k
}
C=m.G0
e=C-16
m.G0=e
h=int32(*_u8(a,uint32(l1)+8))
if h==4{i=l1
goto c
}
if h==10{goto l
}
c=l1
o=h
m:if o!=8{goto d
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+20)
p= *_i32(a,uint32(E)+92)
if p==0{goto d
}
F=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,6,l0,c,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{b=0
goto b
}
d:aa=Fn13639(m,c,e+15)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(e)+15))
if I!=1{d=c
z=aa
goto e
}
Fn13659(m,9359023,c,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q= -1
if l0==c{b=q
goto b
}
*_i32(a,uint32(l0)+8)=0
b=q
b:m.G0=e+16
return b
k:base.Wasm_trap_unreachable()
for{}
f:Fn13872(m,1,8679908,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:j=int32(*_u8(a,uint32(l2)+8))
if j==4{x=l2
goto g
}
if j==10{goto n
}
f=l2
u=j
o:if u!=8{goto h
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(K)+20)
v= *_i32(a,uint32(L)+92)
if v==0{goto h
}
N=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,6,l0,d,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{b=0
goto b
}
h:ac=Fn13639(m,f,e+14)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(e)+14))
if Q!=1{g=ac
goto i
}
Fn13659(m,9359023,d,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w= -1
if l0==d{b=w
goto b
}
*_i32(a,uint32(l0)+8)=0
b=w
goto b
c:ab= *_i64(a,uint32(i))
d=i
z=ab
goto e
l:k= *_i32(a,uint32(l1))
l=k+8
n=int32(*_u8(a,uint32(k)+16))
if n==4{i=l
goto c
}
c=l
o=n
goto m
a:return 0
i:if 64<=uint64(g){goto p
}
if l0==d{goto q
}
j: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=z<<(uint(g)%64)
r:b=0
goto b
g:ad= *_i64(a,uint32(x))
g=ad
goto i
n:r= *_i32(a,uint32(l2))
s=r+8
t=int32(*_u8(a,uint32(r)+16))
if t==4{x=s
goto g
}
f=s
u=t
goto o
p:if 0<g{goto s
}
T= *(*int32)(unsafe.Add(a,_consts[69]))
if T==0{goto f
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if U&1!=0{goto f
}
V= *(*int32)(unsafe.Add(a,_consts[71]))
W=Fn11991(m,V,0,8679908,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y= -1
if l0==d{b=y
goto b
}
*_i32(a,uint32(l0)+8)=0
b=y
goto b
s:if l0==d{goto t
}
u: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
goto r
t:Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto u
q:Fn13803(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
goto j
}
func Fn13676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,e,h,l,n,o,c,p,D,E,q,F,G,H int32
var I,J,r,i,d,j,s,t,u,f,v,K,L,w,N,O int32
var P,Q,R,x,y,S,T,U,V,W,X,z,Y,b,Z int32
var aa,ab,k,ac,ad,g int64
_=W
A=m.G0
B=m.G4
if A-B<65536{goto k
}
C=m.G0
e=C-16
m.G0=e
h=int32(*_u8(a,uint32(l1)+8))
if h==4{i=l1
goto c
}
if h==10{goto l
}
c=l1
p=h
m:if p!=8{goto d
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+20)
q= *_i32(a,uint32(E)+92)
if q==0{goto d
}
F=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,7,l0,c,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{b=0
goto b
}
d:aa=Fn13639(m,c,e+15)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(e)+15))
if I!=1{d=c
k=aa
goto e
}
Fn13659(m,9357780,c,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r= -1
if l0==c{b=r
goto b
}
*_i32(a,uint32(l0)+8)=0
b=r
b:m.G0=e+16
return b
k:base.Wasm_trap_unreachable()
for{}
f:Fn13872(m,1,8679908,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:j=int32(*_u8(a,uint32(l2)+8))
if j==4{y=l2
goto g
}
if j==10{goto n
}
f=l2
v=j
o:if v!=8{goto h
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(K)+20)
w= *_i32(a,uint32(L)+92)
if w==0{goto h
}
N=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,7,l0,d,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{b=0
goto b
}
h:ac=Fn13639(m,f,e+14)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(e)+14))
if Q!=1{g=ac
goto i
}
Fn13659(m,9357780,d,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x= -1
if l0==d{b=x
goto b
}
*_i32(a,uint32(l0)+8)=0
b=x
goto b
c:ab= *_i64(a,uint32(i))
d=i
k=ab
goto e
l:l= *_i32(a,uint32(l1))
n=l+8
o=int32(*_u8(a,uint32(l)+16))
if o==4{i=n
goto c
}
c=n
p=o
goto m
a:return 0
i:if 64<=uint64(g){goto p
}
if l0==d{goto q
}
j: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=k>>(uint(g)%64)
r:b=0
goto b
g:ad= *_i64(a,uint32(y))
g=ad
goto i
n:s= *_i32(a,uint32(l2))
t=s+8
u=int32(*_u8(a,uint32(s)+16))
if u==4{y=t
goto g
}
f=t
v=u
goto o
p:if 0<g{goto s
}
T= *(*int32)(unsafe.Add(a,_consts[69]))
if T==0{goto f
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if U&1!=0{goto f
}
V= *(*int32)(unsafe.Add(a,_consts[71]))
W=Fn11991(m,V,0,8679908,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
z= -1
if l0==d{b=z
goto b
}
*_i32(a,uint32(l0)+8)=0
b=z
goto b
s:if l0==d{goto t
}
u: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=k>>63
goto r
t:Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto u
q:Fn13803(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
goto j
}
func Fn13781(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,W,X,Y,Z,aa,ab,ac,ad,e,y,c,ae,z,af int64
var A,ag,B,ah,C,ai,D,aj,E,ak,g,F,al int64
var b,G,H,I,J,h,d,K,i,j,k,l,n,L,N,am int32
var O,P,o,p,an,q,r,s,Q,R,S,t,T,u,U,f int32
var ao,V,ap,v int32
w=5381
if 8<=uint32(l1){goto j
}
d=l0
c=w
K=l1
k:switch K-1{case 0:L=d
E=c
goto a
case 1:n=d
D=c
goto b
case 2:l=d
C=c
goto c
case 3:k=d
B=c
goto d
case 4:j=d
A=c
goto e
case 5:i=d
z=c
goto f
case 6:goto l
default:g=c
}
m:F=g|int64(-9223372036854775807-1)
N= *(*int32)(unsafe.Add(a,_consts[72]))
am= *(*int32)(unsafe.Add(a,_consts[73]))
O= *_i32(a,uint32(N+(am|base.I32_wrap_i64(g))<<2))
if O!= -1{goto n
}
o:f=Fn11466(m,l1,1,24)
a=m.M
ao=m.ExcPending
if ao!=0{goto p
}
if f==0{v=0
goto g
}
*_i32(a,uint32(f)+16)=l1
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=644245094401
V=f+20
if l1!=0{goto q
}
r: *_i64(a,uint32(f)+8)=F
ap=0
*_u8(a,uint32(l1+V))=uint8(ap)
v=f
g:return v
j:b=l0
x=w
G=l1
s:H=7
W=int64(*_i8(a,uint32(b+H)))
X=int64(*_i8(a,uint32(b+6)))
Y=int64(*_i8(a,uint32(b+5)))
Z=int64(*_i8(a,uint32(b+4)))
aa=int64(*_i8(a,uint32(b+3)))
ab=int64(*_i8(a,uint32(b+2)))
ac=int64(*_i8(a,uint32(b+1)))
ad=int64(*_i8(a,uint32(b)))
e=33
y=W+(X+(Y+(Z+(aa+(ab+(ac+(ad+x*e)*e)*e)*e)*e)*e)*e)*e
I=8
J=b+I
h=G-I
if uint32(H)<uint32(h){b=J
x=y
G=h
goto s
}
d=J
c=y
K=h
goto k
a:ak=int64(*_i8(a,uint32(L)))
g=ak+E*33
goto m
b:aj=int64(*_i8(a,uint32(n)))
L=n+1
E=aj+D*33
goto a
c:ai=int64(*_i8(a,uint32(l)))
n=l+1
D=ai+C*33
goto b
d:ah=int64(*_i8(a,uint32(k)))
l=k+1
C=ah+B*33
goto c
e:ag=int64(*_i8(a,uint32(j)))
k=j+1
B=ag+A*33
goto d
f:af=int64(*_i8(a,uint32(i)))
j=i+1
A=af+z*33
goto e
l:ae=int64(*_i8(a,uint32(d)))
i=d+1
z=ae+c*33
goto f
n:P=O
t:o=P+N
al= *_i64(a,uint32(o)+16)
if al!=F{goto h
}
p= *_i32(a,uint32(o)+24)
an= *_i32(a,uint32(p)+16)
if an!=l1{goto h
}
q=0
if l1==q{u=q
goto i
}
r=p+20
s=l0
Q=l1
u:R=int32(*_u8(a,uint32(r)))
S=int32(*_u8(a,uint32(s)))
if R==S{goto v
}
u=R-S
i:if u==0{v=p
goto g
}
h:U= *_i32(a,uint32(o)+12)
if U!= -1{P=U
goto t
}
goto o
v:t=1
T=Q-t
if T!=0{r=r+t
s=s+t
Q=T
goto u
}
u=q
goto i
p:return 0
q:base.MemoryCopy(m,V,l0,l1)
goto r
}
func Fn15136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var p,q,w,x,L,r,a,b,g,N,y,O,z,A,i,B int32
var C,s,t,j,D,h,k,E,P,F,Q,G,R,S,H,I int32
var l,u,n,v,d,e,f,J,K,o int32
_=O
p= -1
if l1==0{o=p
goto b
}
if l2==0{o=p
goto b
}
if l4==0{o=p
goto b
}
if l3==0{goto d
}
w= *(*int32)(unsafe.Add(c,uint32(l4)))
if w<=0{n=l1
v=l3
goto c
}
x=w+l3
L= *(*int32)(unsafe.Add(c,uint32(l2)))
r=l1+L&-2
a=l1
b=l3
e:g=int32(*(*int8)(unsafe.Add(c,uint32(b))))
if 0<=g{goto f
}
y=g&255
if uint32(g)<=4294967263{goto g
}
O=base.B2i32(uint32(g)<4294967280)
if uint32(g)<4294967280{goto h
}
z=65536
i:if uint32(g)<4294967280{goto j
}
A=4
k:i=A
B=z
C=y&15
l:if x-b<i{n=a
v=b
goto c
}
s=C
t=1
m:j= -2
D=int32(*(*uint8)(unsafe.Add(c,uint32(t+b))))
if D&192!=128{d=a
e=b
f=j
goto a
}
h=s<<6
k=h|D&63
E=t+1
if i!=E{s=k
t=E
goto m
}
if uint32(k)<uint32(B){d=a
e=b
f=j
goto a
}
if 1114111<uint32(h){d=a
e=b
f=j
goto a
}
if s&67108832==864{d=a
e=b
f=j
goto a
}
if uint32(h)<=65535{goto n
}
if r-a<4{goto o
}
F=k-65536
Q=int32(uint32(F)>>10)
*(*uint8)(unsafe.Add(c,uint32(a)+1))=uint8(Q)
G=3
R=int32(uint32(h)>>8)&G|220
*(*uint8)(unsafe.Add(c,uint32(a)+2))=uint8(R)
S=int32(uint32(F)>>18)|216
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(S)
H=4
I=G
p: *(*uint8)(unsafe.Add(c,uint32(I+a)))=uint8(k)
l=b+i
u=a+H
q:if uint32(l)<uint32(x){a=u
b=l
goto e
}
n=u
v=l
c:d=n
e=v
f=n-l1
a: *(*int32)(unsafe.Add(c,uint32(l2)))=d-l1
J=f
K=e-l3
r: *(*int32)(unsafe.Add(c,uint32(l4)))=K
o=J
b:return o
d:q=0
*(*int32)(unsafe.Add(c,uint32(l2)))=q
J=q
K=q
goto r
f:if!(uint32(r)<=uint32(a)){*(*uint8)(unsafe.Add(c,uint32(a)+1))=uint8(g)
N=0
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(N)
l=b+1
u=a+2
goto q
}
d=a
e=b
f= -3
goto a
g:if!(uint32(g)<4294967234){i=2
B=128
C=y&31
goto l
}
d=a
e=b
f= -2
goto a
h:z=2048
goto i
j:A=3
goto k
n:if!(uint32(r)<=uint32(a)){P=int32(uint32(h)>>8)
*(*uint8)(unsafe.Add(c,uint32(a)))=uint8(P)
H=2
I=1
goto p
}
d=a
e=b
f= -3
goto a
o:d=a
e=b
f= -3
goto a
}
func Fn15157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,r,s,t,b,k,f,u,l,v,i,w,e,h,j,n int32
var o,x,y,z,A,B,g,c,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,p,q,R,S,T,U,V,W,X,Y int32
var Z,aa int32
_=F
d=0
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
b=t-96
m.G0=b
k=0
*_i32(a,uint32(b)+92)=k
if l0==k{g=d
c=d
goto b
}
f= *_i32(a,uint32(l0)+36)
if f==0{g=d
c=d
goto b
}
u= *_i32(a,uint32(f)+4)
if u!=0{goto g
}
l= *_i32(a,uint32(l0)+40)
if l<2{goto h
}
v= *_i32(a,uint32(l0)+48)
i= *_i32(a,uint32(v+l<<2-8))
if i==0{goto i
}
w= *_i32(a,uint32(i)+4)
e=i
h=f
j=base.B2i32(w==0)
c:n= *(*int32)(unsafe.Add(a,_consts[74]))
o= *(*int32)(unsafe.Add(a,_consts[75]))
if j==0{goto j
}
A= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+64)=A
m.T0[n].(func(*base.Module,int32,int32,int32))(m,o,9614507,b- -64)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=e
c=h
b:C= *(*int32)(unsafe.Add(a,_consts[74]))
D= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(b)+48)=l1
m.T0[C].(func(*base.Module,int32,int32,int32))(m,D,9612762,b+48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn15593(m,b+92,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+92)
if H!=0{goto k
}
l:if l0==0{goto d
}
Fn15146(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if c==0{goto d
}
p= *(*int32)(unsafe.Add(a,_consts[74]))
q= *(*int32)(unsafe.Add(a,_consts[75]))
R= *_i32(a,uint32(c)+4)
if R!=0{goto m
}
V= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=V
m.T0[p].(func(*base.Module,int32,int32,int32))(m,q,9614507,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e:X= *(*int32)(unsafe.Add(a,_consts[75]))
Y= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[Y].(func(*base.Module,int32,int32,int32))(m,X,9843598,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn15146(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d:m.G0=b+96
return
f:base.Wasm_trap_unreachable()
for{}
g:e=f
h=d
j=d
goto c
h:e=f
h=d
j=1
goto c
i:g=0
c=f
goto b
j:x= *_i32(a,uint32(e)+4)
y= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+84)=y
*_i32(a,uint32(b)+80)=x
m.T0[n].(func(*base.Module,int32,int32,int32))(m,o,9614456,b+80)
a=m.M
z=m.ExcPending
if z==0{g=e
c=h
goto b
}
a:return
k:I= *(*int32)(unsafe.Add(a,_consts[74]))
J= *(*int32)(unsafe.Add(a,_consts[75]))
K= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+32)=K
m.T0[I].(func(*base.Module,int32,int32,int32))(m,J,8635152,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+92)
O= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[O].(func(*base.Module,int32))(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto l
m:S= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b)+20)=T
*_i32(a,uint32(b)+16)=S
m.T0[p].(func(*base.Module,int32,int32,int32))(m,q,9614456,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
goto e
}
func Fn15319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,w,x,y,z,A,B,C,h,i,D,b,E,F,G,H int32
var I,J,K,L,N,O,P,Q,j,R,S,T,U,V,W,X int32
var Y,k,Z,aa,c,d,l,n,o,ab,p,q,ac,e,ad,ae int32
var f,r,af,ag,s,g,t,ah,ai,aj,ak,u,al,am,an int32
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
if l0==0{goto b
}
if l3==0{goto b
}
y=int32(*_u8(a,uint32(l0)+362))
if y&128!=0{goto b
}
z= *_i32(a,uint32(l0)+104)
if z==0{goto h
}
i:B= *_i32(a,uint32(l0)+12)
if B==0{goto b
}
C= *_i32(a,uint32(l0)+8)
if C==0{goto b
}
h= *_i32(a,uint32(l0))
if h==0{goto b
}
i= *_i32(a,uint32(h)+16)
if i==0{goto b
}
D= *_i32(a,uint32(l0)+4)
b=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,D,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto b
}
F= *_i32(a,uint32(l0)+8)
G=Fn15357(m,F,l1,l2,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto j
}
K= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=0
L= *_i32(a,uint32(l0)+48)
N= *_i32(a,uint32(l0)+44)
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l0)+36)
Q= *(*int32)(unsafe.Add(a,_consts[76]))
j=m.T0[Q].(func(*base.Module,int32)int32)(m,20)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+48)=j
if j==0{goto k
}
*_i32(a,uint32(l0)+44)=5
*_i64(a,uint32(l0)+36)=0
T=Fn15192(m,l0,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<0{goto c
}
V= *_i32(a,uint32(b)+4)
if V==0{goto l
}
m: *_i64(a,uint32(b)+28)=4294967297
*_i32(a,uint32(b)+40)=0
Y= *_i32(a,uint32(l0)+36)
k= *_i32(a,uint32(Y)+16)
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+12)=k
Fn15231(m,l0,l2,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+40)
if 2<=aa{goto d
}
n:f= *_i32(a,uint32(l0)+36)
r= *_i32(a,uint32(f)+36)
af= *_i32(a,uint32(f)+16)
ag= *_i32(a,uint32(f)+12)
s=r+(af-ag)
if uint32(s)<uint32(r){goto o
}
g=s
p:t= *_i32(a,uint32(l0)+444)
if uint32(t^-1)<uint32(g){goto q
}
*_i32(a,uint32(l0)+444)=t+g
c:Fn15292(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+48)
aj= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aj].(func(*base.Module,int32))(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+48)=L
*_i32(a,uint32(l0)+44)=N
*_i32(a,uint32(l0)+40)=O
*_i32(a,uint32(l0)+36)=P
u= *_i32(a,uint32(l0)+24)
if u!=0{goto r
}
e: *_i32(a,uint32(l0)+24)=K
b:an=m.G0
m.G0=an+32
return
g:base.Wasm_trap_unreachable()
for{}
h:A= *_i32(a,uint32(l0)+276)
if A&-9==0{goto b
}
goto i
a:return
j:Fn15273(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn15292(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:Fn15273(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
l:W=Fn15470(m,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+4)=W
goto m
d:c=0
if l0==c{e=c
goto f
}
d= *_i32(a,uint32(l0)+40)
if d<=0{e=c
goto f
}
l=1
n=d-l
*_i32(a,uint32(l0)+40)=n
o= *_i32(a,uint32(l0)+48)
if d!=l{goto s
}
p=c
t: *_i32(a,uint32(l0)+36)=p
q=o+n<<2
ac= *_i32(a,uint32(q))
*_i32(a,uint32(q))=0
e=ac
f:Fn15292(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+40)
if 1<ae{goto d
}
goto n
s:ab= *_i32(a,uint32(o+d<<2-8))
p=ab
goto t
o:g= -1
goto p
q: *_i32(a,uint32(l0)+444)= -1
goto c
r:al= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[al].(func(*base.Module,int32))(m,u)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
goto e
}
func Fn15503(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,aD,i,d,q,aE,e,I,J,K,L,N,O,r,P,Q int32
var s,R,S,t,T,U,V,W,u,v,w,x,X,Y,y,Z int32
var aa,ab,c,ac,z,ad,aF,aG,aH,aI,aJ,aK,ae,A,B,af int32
var aL,f,ag,aM,b,aN,ah,aO,ai,j,aj,ak,l,al,n,aP int32
var am,an,C,ao,aQ,ap,aq,aR,aS,aT,aU,aV,ar,aW,D,as int32
var aX,aY,k,at,o,au,p,aZ,av,aw,E,ax,a0,ay,a1,a2 int32
var F,az,a3,a4,a5,a6,g,aA,G,a7,a8,H,aB,a9,ba int32
var aC int64
_=aS
h=0
if l2!=0{goto m
}
n:if l1==0{g=h
goto b
}
if l0==0{g=h
goto b
}
aD=int32(*_u8(a,uint32(l1)))
if aD==0{g=h
goto b
}
i= *_i32(a,uint32(l0)+32)
if i==0{g=h
goto b
}
d= *_i32(a,uint32(i)+64)
if d==0{goto o
}
e=0
if d==e{f=e
goto c
}
if l1==0{f=e
goto c
}
I= *_i32(a,uint32(d)+4)
if I==0{f=e
goto c
}
J= *_i32(a,uint32(d)+16)
K=base.I32_rotl(J,int32(15))
L=J^15104
N=int32(*_u8(a,uint32(l1)))
if N!=0{goto p
}
t=L
T=K
q:U= *_i32(a,uint32(d))
V=t*81
W=7
u=5
v=base.I32_rotl(V+base.I32_rotl(T+t*9,W)*u,W)*u
w=v^V+base.I32_rotl(v,int32(14))
x=w^v+base.I32_rotl(w,int32(26))
X=x^w+base.I32_rotl(x,u)
Y=X^x+base.I32_rotl(X,int32(24))
y=I-1
Z=Y&y
aa=U+Z*20
ab= *_i32(a,uint32(aa))
if ab==0{f=e
goto c
}
c=aa
ac=ab
z=0
r:if ac!=Y|-2147483648{goto e
}
ad= *_i32(a,uint32(c)+4)
aF= *_i32(a,uint32(d)+12)
if aF==0{goto f
}
if l1!=ad{goto f
}
aG= *_i32(a,uint32(c)+8)
if aG!=0{goto f
}
aH= *_i32(a,uint32(c)+12)
if aH==0{goto h
}
f:aI=Fn37990(m,ad,l1)
a=m.M
if aI!=0{goto e
}
aJ= *_i32(a,uint32(c)+8)
if aJ!=0{goto e
}
aK= *_i32(a,uint32(c)+12)
if aK==0{goto h
}
e:ae=z+(Z+1)
if ae&y!=0{goto s
}
A=U
t:B= *_i32(a,uint32(A))
if B==0{f=e
goto c
}
af=z+1
if uint32(af)<=uint32((ae-B)&y){c=A
ac=B
z=af
goto r
}
f=e
c:if f!=0{g=h
goto b
}
ag=d
u:aM= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[aM].(func(*base.Module,int32)int32)(m,24)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if b==0{g= -1
goto b
}
*_i32(a,uint32(b)+16)=0
aC=0
*_i64(a,uint32(b)+8)=aC
*_i64(a,uint32(b))=aC
*_i32(a,uint32(b)+20)=i
ah=Fn15578(m,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+4)=ah
if ah==0{goto v
}
ap= *_i32(a,uint32(l0)+48)
if ap==0{goto i
}
aq= *_i32(a,uint32(i)+64)
if aq==0{goto i
}
aR= *_i32(a,uint32(ap)+4)
aS=Fn15185(m,aq,aR,10361)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
i:aU=Fn15172(m,ag,l1,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{goto w
}
if l2!=0{goto x
}
y: *_i32(a,uint32(b)+8)=l0
a5= *_i32(a,uint32(l0)+20)
a6=Fn15417(m,a5,0)
a=m.M
*_i32(a,uint32(l0)+48)=b
*_i32(a,uint32(l0)+40)=2
*_i32(a,uint32(b)+16)=a6
g=1
b:return g
m: *_i32(a,uint32(l2))=0
goto n
d:H= *_i32(a,uint32(b)+8)
if H!=0{goto z
}
A:a9= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[a9].(func(*base.Module,int32))(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
return-1
g:a7= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[a7].(func(*base.Module,int32))(m,G)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto d
B:aA= *_i32(a,uint32(b)+12)
if aA==0{goto d
}
G=aA
goto g
o:q=Fn15163(m,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(i)+64)=q
if q!=0{ag=q
goto u
}
return-1
a:return 0
p:O=N
r=l1+1
P=L
Q=K
C:s=(P+O&255)*9
R=base.I32_rotl(s+Q,int32(7))*5
S=int32(*_u8(a,uint32(r)))
if S!=0{O=S
r=r+1
P=s
Q=R
goto C
}
t=s
T=R
goto q
D:aL= *_i32(a,uint32(c)+16)
f=aL
goto c
h:goto D
s:A=c+20
goto t
v:ai= *_i32(a,uint32(b)+20)
if ai==0{goto B
}
j= *_i32(a,uint32(b)+12)
if j==0{goto d
}
aj= *_i32(a,uint32(ai)+80)
if aj==0{G=j
goto g
}
ak= -1
if j==0{C=ak
goto j
}
l=aj
E:if l==0{C=ak
goto j
}
al= *_i32(a,uint32(l)+16)
if al!=0{goto F
}
G:an= *_i32(a,uint32(l)+20)
if an!=0{l=an
goto E
}
C=0
j:ao=C
H:if ao!=0{goto d
}
aQ= *_i32(a,uint32(b)+12)
G=aQ
goto g
F:n=al
I:if uint32(j)<uint32(n+20){goto J
}
aP= *_i32(a,uint32(n)+4)
if!(uint32(aP)<uint32(j)){ao=1
goto H
}
J:am= *_i32(a,uint32(n))
if am!=0{n=am
goto I
}
goto G
w:if b!=0{goto K
}
L:return-1
K:ar= *_i32(a,uint32(b)+20)
if ar!=0{goto M
}
D=0
N:as= *_i32(a,uint32(b)+4)
if as!=0{goto O
}
P:k= *_i32(a,uint32(b)+12)
if k==0{goto k
}
if D!=0{goto Q
}
ay=k
R:a1= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[a1].(func(*base.Module,int32))(m,ay)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
k:F= *_i32(a,uint32(b)+8)
if F!=0{goto S
}
T:a3= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[a3].(func(*base.Module,int32))(m,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto L
M:aW= *_i32(a,uint32(ar)+80)
D=aW
goto N
O:aX= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aX].(func(*base.Module,int32))(m,as)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto P
Q:at= -1
if k==0{E=at
goto l
}
o=D
U:if o==0{E=at
goto l
}
au= *_i32(a,uint32(o)+16)
if au!=0{goto V
}
W:aw= *_i32(a,uint32(o)+20)
if aw!=0{o=aw
goto U
}
E=0
l:ax=E
X:if ax!=0{goto k
}
a0= *_i32(a,uint32(b)+12)
ay=a0
goto R
V:p=au
Y:if uint32(k)<uint32(p+20){goto Z
}
aZ= *_i32(a,uint32(p)+4)
if!(uint32(aZ)<uint32(k)){ax=1
goto X
}
Z:av= *_i32(a,uint32(p))
if av!=0{p=av
goto Y
}
goto W
S:az=0
*_i32(a,uint32(F)+40)=az
*_i32(a,uint32(F)+48)=az
goto T
x: *_i32(a,uint32(l2))=b
goto y
z:aB=0
*_i32(a,uint32(H)+40)=aB
*_i32(a,uint32(H)+48)=aB
goto A
}
func Fn15651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,S,T,U,V,W,X,o,G,g,h,i,Y,p,q,r int32
var Z,b,s,aD,aE,aa,t,ab,ac,H,c,I,j,ad,J,ae int32
var af,u,v,ag,ah,aF,K,ai,aj,L,d,N,k,ak,O,al int32
var am,w,x,an,ao,aG,ap,y,aq,ar,l,as,aH,n,at,au int32
var av,P,aw,ax,ay,az,Q,aA,z,aB,aI,aC,aJ,A,B,C int32
var R,D,e,E,aK,F int32
f=0
if uint32(l1)<2{F=f
goto a
}
S=int32(*_u8(a,uint32(l0)))
if 25<uint32(S|32-97){F=f
goto a
}
T=S&63*3
U=int32(*_u8(a,uint32(T)+uint32(_consts[77])))
if U==0{F=f
goto a
}
V=1
W=l1-V
X=int32(*_u16(a,uint32(T)+uint32(_consts[78])))
o=X
G=X+U
g=f
h=V
i=f
h:Y=1
p=int32(uint32(G-o)>>(uint(Y)%32))+o
q=int32(*_u16(a,uint32(p<<(uint(Y)%32))+uint32(_consts[79])))
r=q+24066576
Z=int32(*_u8(a,uint32(q)+uint32(_consts[80])))
b=Z&63
s=l0+h
aD=int32(*_u8(a,uint32(s)))
aE=int32(*_u8(a,uint32(q)+uint32(_consts[81])))
aa=aD-aE
if aa!=0{y=aa
goto e
}
t=q+24066578
ab=s+1
if uint32(l1)<uint32(b){goto i
}
ai=b-1
if ai==0{goto j
}
aj=int32(*_u8(a,uint32(ab)))
if aj==0{goto k
}
L=s+2
d=t
N=ai-1
k=aj
l:ak=int32(*_u8(a,uint32(d)))
if k!=ak{w=d
x=k
goto b
}
if ak==0{w=d
x=k
goto b
}
if N==0{w=d
x=k
goto b
}
O=1
al=d+O
am=int32(*_u8(a,uint32(L)))
if am!=0{L=L+O
d=al
N=N-O
k=am
goto l
}
w=al
x=0
b:an=w
ao=x
m:aG=int32(*_u8(a,uint32(an)))
ap=ao-aG
n:y=ap
e:if y<0{goto o
}
if y!=0{goto p
}
aq=0
ar=base.I32_extend8_s(Z)
l=b+h
as=base.B2i32(uint32(l1)<=uint32(l))
if as==aq{goto q
}
n=aq
r:at=base.B2i32(uint32(n|32-123)<4294967270)&base.B2i32(uint32(n-58)<4294967286)
au=base.B2i32(n==59)
if au==0{goto s
}
t:P=b+r+1
aw=2
ax=au+l
u:az=P
Q=P
aA=aw
z=ax
v:if ar&64==0{e=Q
E=z
goto c
}
aB=Q+aA
if at|as!=0{e=aB
E=z
goto c
}
aI=int32(*_u8(a,uint32(az)))
aC=p+aI
aJ=int32(*_u8(a,uint32(b+r)+2))
A=aC
B=aC+aJ
C=aB
R=l
D=z
f:if uint32(A)<uint32(B){o=A
G=B
g=C
h=R
i=D
goto h
}
e=C
E=D
c:if e==0{goto w
}
*_i32(a,uint32(l3))=E
aK=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(l4))=aK
F=e+1
a:return F
i:if W==0{goto x
}
ac=int32(*_u8(a,uint32(ab)))
if ac==0{goto y
}
H=s+2
c=t
I=W-1
j=ac
z:ad=int32(*_u8(a,uint32(c)))
if j!=ad{u=c
v=j
goto d
}
if ad==0{u=c
v=j
goto d
}
if I==0{u=c
v=j
goto d
}
J=1
ae=c+J
af=int32(*_u8(a,uint32(H)))
if af!=0{H=H+J
c=ae
I=I-J
j=af
goto z
}
u=ae
v=0
d:ag=u
ah=v
A:aF=int32(*_u8(a,uint32(ag)))
K=ah-aF
B:if K!=0{y=K
goto e
}
e=g
E=i
goto c
x:K=0
goto B
y:ag=t
ah=0
goto A
j:ap=0
goto n
k:an=t
ao=0
goto m
o:A=o
B=p
C=g
R=h
D=i
goto f
p:A=p+1
B=G
C=g
R=h
D=i
goto f
q:aH=int32(*_u8(a,uint32(l0+l)))
n=aH
goto r
g:az=ay
Q=g
aA=0
z=i
goto v
C:av=b+r+1
if base.B2i32(n!=61)&at==0{ay=av
goto g
}
P=av
aw=2
ax=l
goto u
s:if 0<=ar{goto D
}
if l2!=0{goto C
}
goto t
D:ay=b+r+1
goto g
w:return 0
}
func Fn15785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,y,z,A,f,p,B,q,r,d,C,D,j,E,F,s int32
var G,t,u,e,H,I,k,J,g,K,v,o,L,N,w,O int32
var l,P,Q,b,R,n,S,x,T,h,U,c int32
i=0
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
f=A-32
m.G0=f
if l1==0{goto d
}
F= *_i32(a,uint32(l1)+4)
if F!=3{goto e
}
g= *_i32(a,uint32(l1)+48)
K= *_i32(a,uint32(l1)+52)
if g<=K{goto f
}
g:Q= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[Q].(func(*base.Module,int32)int32)(m,20)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+16)=l6
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
x= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l1)+52)=x+1
T= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(T+x<<2))=b
c=b
b:m.G0=f+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:p=1450
*_i32(a,uint32(l0)+12)=p
B= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0))
r=9259768
*_i32(a,uint32(f))=r
d=0
C=Fn15158(m,d,d,d,d,d,14,p,3,d,r,q,d,B-q,9740734,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<=C{c=i
goto b
}
*_i32(a,uint32(l0)+12)=2
j=0
Fn15147(m,j,j,j,14,j)
a=m.M
E=m.ExcPending
if E==0{c=i
goto b
}
a:return 0
e:s=1450
*_i32(a,uint32(l0)+12)=s
G= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0))
u=8596445
*_i32(a,uint32(f)+16)=u
e=0
H=Fn15158(m,e,e,e,e,e,14,s,3,e,u,t,e,G-t,9740734,f+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=H{c=i
goto b
}
*_i32(a,uint32(l0)+12)=2
k=0
Fn15147(m,k,k,k,14,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=i
goto b
i: *_i32(a,uint32(l0)+12)=2
h=0
Fn15147(m,h,h,h,14,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=h
goto b
f:if g<=0{goto j
}
if 536870911<uint32(g){goto i
}
v=1
o=int32(uint32(g+v)>>(uint(v)%32))+g
k:L= *_i32(a,uint32(l1)+56)
N= *(*int32)(unsafe.Add(a,_consts[82]))
w=m.T0[N].(func(*base.Module,int32,int32)int32)(m,L,o<<2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if w==0{goto l
}
*_i32(a,uint32(l1)+48)=o
*_i32(a,uint32(l1)+56)=w
goto g
j:o=4
goto k
l: *_i32(a,uint32(l0)+12)=2
l=0
Fn15147(m,l,l,l,14,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=0
goto b
h: *_i32(a,uint32(l0)+12)=2
n=0
Fn15147(m,n,n,n,14,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=0
goto b
}
func Fn16050(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,e,t,b,u,f,v,n,c,w,x,d,y,z,A,o int32
var p,B,i,q,C,j,D,E,F,G,g,H,I,r,k,J int32
var K,L,N,l int32
var h int64
_=F
s=m.G0
e=s-32
m.G0=e
t= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[t].(func(*base.Module,int32)int32)(m,120)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto e
}
base.MemoryFill(m,b+4,int32(0),int32(116))
*_i32(a,uint32(b)+112)=9151943
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+64)=l2
n=1
*_i32(a,uint32(b))=n
*_i32(a,uint32(b)+52)=6
switch l1-n{case 0,2,3,4,5,6,7,8,9,10,11,12,13,14,20,27,28,42,43:goto f
default:r=256
case 18,24,26:goto g
case 44,45:k=l0
goto c
}
h: *_i32(a,uint32(b)+48)=r
k=l0
c:J= *(*int32)(unsafe.Add(a,_consts[83]))
K=Fn15173(m,J,k,9151943,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto i
}
*_i32(a,uint32(b)+88)=l1
l=b
d:m.G0=e+32
return l
a:return 0
e:f=0
Fn15147(m,f,f,f,15,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
goto d
f:r=16640
goto h
g: *_i32(a,uint32(b)+48)=64
c=Fn15876(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto j
}
*_i32(a,uint32(c))=1011
x= *(*int32)(unsafe.Add(a,_consts[76]))
d=m.T0[x].(func(*base.Module,int32)int32)(m,32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto k
}
h=0
*_i64(a,uint32(d))=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i32(a,uint32(d))=33
*_i32(a,uint32(c)+32)=d
*_i32(a,uint32(e)+16)=1
o=0
p=Fn37958(m,o,o,9432408,e+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i= *_i32(a,uint32(c)+32)
q=p+1
C= *(*int32)(unsafe.Add(a,_consts[76]))
j=m.T0[C].(func(*base.Module,int32)int32)(m,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(i)+8)=j
if j==0{goto l
}
*_i32(a,uint32(e))=1
F=Fn37958(m,j,q,9432408,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(i)+16)=1
*_i32(a,uint32(i)+12)=p-3
g=c
b: *_i32(a,uint32(b)+68)=g
H= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=H|134217728
I= *_i32(a,uint32(b)+8)
k=I
goto c
j:g=0
goto b
k: *_i32(a,uint32(c)+32)=0
z= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
goto b
l:Fn15878(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=0
goto b
i:Fn15879(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
goto d
}
func Fn16275(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,Q,R,S,T,U,V,W,X,Y,Z,u,aa,f,v,w int32
var b,x,g,y,h,ab,d,ac,z,A,B,C,p,D,E,i int32
var F,ad,ae,j,k,G,H,I,af,J,K,ag,c,q,ah,ai int32
var aj,ak,al,L,l,am,an,e,n,N,O,o,r,ao,ap,aq int32
var ar,s,as,P,at int32
_,_=ab,ac
if l1==0{goto j
}
T=Fn16175(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn16145(m,l0,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[W].(func(*base.Module,int32))(m,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn16211(m,l0,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+8)
if Z!=0{goto e
}
c:u= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(u)))
if aa!=47{goto e
}
f=u
k: *_i32(a,uint32(l0))=f+1
v=int32(*_u8(a,uint32(f)+1))
if uint32((v-48)&255)<=9{goto l
}
i=0
m:F= *_i32(a,uint32(l0)+16)
if F!=0{goto n
}
o:Fn16139(m,l0,11)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:P= *_i32(a,uint32(l0))
at=int32(*_u8(a,uint32(P)))
if at==47{f=P
goto k
}
e:return
j:t= *_i32(a,uint32(l0))
Q=int32(*_u8(a,uint32(t)))
if Q!=47{goto c
}
R=int32(*_u8(a,uint32(t)+1))
if R==49{goto c
}
Fn16274(m,l0,1901,9793350,0)
a=m.M
S=m.ExcPending
if S==0{goto c
}
a:return
l:w=0
b=w
x=v
g=f+2
y=w
p: *_i32(a,uint32(l0))=g
h=x&255
ab=base.B2i32(214748364<b)
if 214748364<b{goto q
}
d=b*10
r:ac=base.B2i32(-2147483601-h<d)
if-2147483601-h<d{goto s
}
z=h-48
t:A=z+d
B=1
if-2147483601-h<d{goto u
}
C=y
v:if 214748364<b{goto w
}
p=C
x:D=int32(*_u8(a,uint32(g)))
if uint32((D-48)&255)<10{b=A
x=D
g=g+1
y=p
goto p
}
if p!=0{goto y
}
E=A
z:i=E
goto m
q:d=b
goto r
s:z=0
goto t
u:C=B
goto v
w:p=B
goto x
y:E=0
goto z
A:j=0
if l0==j{c=j
goto f
}
k= *_i32(a,uint32(l0)+20)
if k<=0{c=j
goto f
}
G=1
H=k-G
*_i32(a,uint32(l0)+20)=H
I= *_i32(a,uint32(l0)+28)
if k!=G{goto B
}
J=j
C: *_i32(a,uint32(l0)+16)=J
K=I+H<<2
ag= *_i32(a,uint32(K))
*_i32(a,uint32(K))=0
c=ag
f:if i<=0{goto g
}
q= *_i32(a,uint32(c)+4)
if q==0{goto g
}
ah= *_i32(a,uint32(q))
if ah==1{goto D
}
g:Fn16142(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn16163(m,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn16145(m,l0,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
n:ad= *_i32(a,uint32(F))
if ad==1{goto A
}
goto o
B:af= *_i32(a,uint32(I+k<<2-8))
J=af
goto C
D:L= *_i32(a,uint32(q)+8)
l= *_i32(a,uint32(L))
if l==0{goto h
}
am= *_i32(a,uint32(l)+4)
if am==18{s=l
goto d
}
an= *_i32(a,uint32(l)+12)
e=an
n=0
E:if e==0{goto h
}
N= *_i32(a,uint32(e)+4)
if 13<uint32(N){o=n
goto i
}
if int32(1)<<(uint(N)%32)&8706==0{o=n
goto i
}
O=n+1
if O==i{s=e
goto d
}
o=O
i:r= *_i32(a,uint32(e)+24)
if o<=i{e=r
n=o
goto E
}
if r!=0{s=r
goto d
}
h:Fn16142(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn16163(m,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn16145(m,l0,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
d: *_i32(a,uint32(L))=s
Fn16145(m,l0,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
goto b
}
func Fn16389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var B,h,e,s,C,t,D,f,i,E,j,F,G,H,k,I int32
var J,d,u,b,p,l,K,L,v,N,O,w,q,n,P,Q int32
var R,x,o,y,S,T,r,z,g,U,V,A,W,X,Y,Z int32
var aa,c int32
B=m.G0
h=B-16
m.G0=h
e= *_i32(a,uint32(l1)+716)
if e==0{goto n
}
if l6!=0{goto o
}
p:if l2==0{goto q
}
if l3==0{goto r
}
I=Fn16387(m,l0,e,l2)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if I==0{goto s
}
d= *_i32(a,uint32(e)+28)
if d<=127{goto t
}
if d<=511{goto u
}
if d==512{goto v
}
if d==1024{goto w
}
if d==2048{goto x
}
h:u=0
*_i32(a,uint32(l3))=u
if l4!=0{goto y
}
z:if l5!=0{w=u
goto i
}
j:q=1
k:n= *_i32(a,uint32(l2))
if q==0{goto A
}
if n==0{goto B
}
Q= *_i32(a,uint32(l3))
if Q!=0{goto l
}
if n==0{goto C
}
R= *_i32(a,uint32(n)+16)
x=R
D:if x&2097152!=0{goto l
}
c=0
a:m.G0=h+16
return c
n:c=0
goto a
o:s=0
*_i32(a,uint32(l6))=s
C= *_i32(a,uint32(l1)+712)
*_i32(a,uint32(h)+4)=C
t=Fn18739(m,s,21)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if t==0{goto f
}
f= *_i32(a,uint32(t))
if f==0{goto f
}
i=Fn19446(m,f,h+4)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
if i<0{goto f
}
j=0
if f==j{k=j
goto g
}
if i<0{k=j
goto g
}
F= *_i32(a,uint32(f))
if F<=i{k=j
goto g
}
G= *_i32(a,uint32(f)+4)
H= *_i32(a,uint32(G+i<<2))
k=H
g: *_i32(a,uint32(l6))=k
f:if l2|l3==0{c=1
goto a
}
goto p
c:return 0
q:c=0
goto a
r:c=0
goto a
s:c=0
goto a
i: *_i32(a,uint32(l5))=w
goto j
b:p=0
l= *_i32(a,uint32(l0+b<<2)+840)
if l==p{q=p
goto k
}
K= *_i32(a,uint32(l)+36)
if K!=0{goto E
}
v=1
F:if v==0{q=p
goto k
}
*_i32(a,uint32(l3))=l
if l4!=0{goto G
}
H:if l5==0{goto j
}
O= *_i32(a,uint32(l0+b<<2)+900)
w=O
goto i
x:b=13
goto b
w:b=12
goto b
I:b=9
goto b
v:b=8
goto b
J:b=6
goto b
K:b=5
goto b
L:b=4
goto b
M:b=3
goto b
N:b=2
goto b
O:b=1
goto b
t:switch d{case 0:goto I
case 1:b=0
goto b
case 2:goto O
default:goto h
case 4:goto N
case 8:goto M
case 16:goto L
case 32:goto K
}
u:if d==128{goto J
}
if d!=256{goto h
}
b=7
goto b
y: *_i32(a,uint32(l4))=0
goto z
E:L=Fn17989(m,l)
a=m.M
v=L
goto F
G:N= *_i32(a,uint32(l0+b<<2)+676)
*_i32(a,uint32(l4))=N
goto H
A:Fn16474(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
c=0
goto a
B:c=0
goto a
l:o= *_i32(a,uint32(e)+28)
if l4==0{goto m
}
if o==64{goto m
}
y=0
S= *_i32(a,uint32(l4))
if S==y{c=y
goto a
}
m:if l7!=0{goto d
}
T= *_i32(a,uint32(l1))
if uint32(T-1024)<4294967041{goto d
}
r= *_i32(a,uint32(e)+24)
if r!=128{goto P
}
switch o-2{case 0:g=9420132
goto e
default:c=1
goto a
case 14:goto Q
}
C:x=0
goto D
d:c=1
goto a
e:U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(l0)+672)
A=Fn16508(m,U,g,V)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
if A==0{goto d
}
X= *_i32(a,uint32(l2))
Fn16474(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
Z= *_i32(a,uint32(l3))
Fn16473(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
*_i32(a,uint32(l3))=0
*_i32(a,uint32(l2))=A
goto d
Q:g=9379801
goto e
R:g=9379777
goto e
P:if r!=64{goto S
}
switch o-2{case 0:g=9420110
goto e
default:c=1
goto a
case 14:goto R
}
S:if r!=4{goto d
}
z=1
if o!=z{c=z
goto a
}
g=9385445
goto e
}
func Fn16559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,c,e,s,t,u,v,w,x,y,z,f,A,B,n,o int32
var p,q,g,h,C,D,E,F,i,G,d,H,I,J,j,K int32
var L,N,O,P,k,Q,R,S,l,T,b int32
r=m.G0
c=r-16
m.G0=c
e= *_i32(a,uint32(l0)+36)
if uint32(e-769)<4{goto c
}
switch e-65277{case 0,2:goto c
case 1:goto d
default:}
if e!=256{goto d
}
c: *_i32(a,uint32(l1)+584)=32
s= *_i32(a,uint32(l0)+2132)
if s!=0{goto e
}
t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(t))
if base.B2i32(u==1)==0{goto f
}
v= *_i32(a,uint32(l0)+2596)
w= *_i32(a,uint32(v)+604)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{goto g
}
B= *_i32(a,uint32(l0)+2596)
n= *_i32(a,uint32(l0)+1912)
if n==0{goto h
}
q=n
i:g=l1+588
h= *_i32(a,uint32(l1)+584)
if h!=0{goto j
}
k: *_i32(a,uint32(c)+12)=h
C=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,c+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto l
}
d= *_i32(a,uint32(c)+12)
if d!=0{goto m
}
n:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9122809,419,9020231)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn16899(m,l0,80,303,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=j
b:m.G0=c+16
return b
d:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9122809,364,9020231)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=0
Fn16899(m,l0,80,259,l,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=l
goto b
e: *_i32(a,uint32(l1)+584)=0
b=1
goto b
f:b=0
goto b
g:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122809,394,9020231)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn16899(m,l0,80,277,f,f)
a=m.M
A=m.ExcPending
if A==0{b=f
goto b
}
a:return 0
h:o= *_i32(a,uint32(B)+280)
if o!=0{goto o
}
p=10645
p:q=p
goto i
o:p=o
goto p
j:base.MemoryFill(m,g,int32(0),h)
goto k
l:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9122809,409,9020231)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=0
Fn16899(m,l0,80,301,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=i
goto b
q: *_i32(a,uint32(l1)+584)=d
L=Fn16433(m,l0,g,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto r
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9122809,426,9020231)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k=0
Fn16899(m,l0,80,302,k,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=k
goto b
m:H= *_i32(a,uint32(l1)+584)
if uint32(d)<=uint32(H){goto q
}
goto n
r:b=1
goto b
}
func Fn16745(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,bt,bu,b,ar,as,P,c,Q,l,at,R,au,av,w,x int32
var aw,ax,bv,ay,az,S,d,T,n,aA,U,aB,aC,y,z,aD int32
var aE,bw,aF,aG,V,e,W,o,aH,X,aI,aJ,A,B,aK,aL int32
var bx,aM,aN,Y,f,Z,p,aO,aa,aP,aQ,C,D,aR,aS,by int32
var aT,aU,ab,g,ac,q,aV,ad,aW,aX,E,F,aY,aZ,bz,a0 int32
var a1,ae,h,af,r,a2,ag,a3,a4,G,H,a5,a6,bA,a7,a8 int32
var ah,i,ai,s,a9,aj,ba,bb,I,J,bc,bd,bB,be,bf,ak int32
var j,al,t,bg,am,bh,bi,K,L,bj,bk,bC,bD,bE,bF,bl int32
var bm,an,k,ao,u,bn,ap,bo,bp,N,O,bq,br,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,aq,bP,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY,bZ,bs int32
v= *_i32(a,uint32(l0)+12)
if v==772{goto c
}
if v==65536{goto m
}
aq= *_i32(a,uint32(l1))
if aq==v{goto c
}
if(v^aq)&65280==0{goto n
}
o:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9128825,100,8677722)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn16699(m,l0,70,267)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
return 0
c:bW= *_i32(a,uint32(l1)+8)
if 16385<=uint32(bW){goto p
}
bs=1
q:return bs
m:bt= *_i32(a,uint32(l1))
if bt&-256==768{goto c
}
bu= *_i32(a,uint32(l0)+2608)
if bu!=0{goto r
}
Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9128825,71,8677722)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn16699(m,l0,70,267)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
return 0
r:b= *_i32(a,uint32(l0)+2444)
ar=9607925
as=int32(*_u8(a,uint32(b)))
if as==0{goto s
}
P=b+1
c=ar
Q=3
l=as
t:at=int32(*_u8(a,uint32(c)))
if l!=at{w=c
x=l
goto d
}
if at==0{w=c
x=l
goto d
}
if Q==0{w=c
x=l
goto d
}
R=1
au=c+R
av=int32(*_u8(a,uint32(P)))
if av!=0{P=P+R
c=au
Q=Q-R
l=av
goto t
}
w=au
x=0
d:aw=w
ax=x
u:bv=int32(*_u8(a,uint32(aw)))
if ax-bv==0{goto b
}
ay=9607844
az=int32(*_u8(a,uint32(b)))
if az==0{goto v
}
S=b+1
d=ay
T=4
n=az
w:aA=int32(*_u8(a,uint32(d)))
if n!=aA{y=d
z=n
goto e
}
if aA==0{y=d
z=n
goto e
}
if T==0{y=d
z=n
goto e
}
U=1
aB=d+U
aC=int32(*_u8(a,uint32(S)))
if aC!=0{S=S+U
d=aB
T=T-U
n=aC
goto w
}
y=aB
z=0
e:aD=y
aE=z
x:bw=int32(*_u8(a,uint32(aD)))
if aE-bw==0{goto b
}
aF=9609290
aG=int32(*_u8(a,uint32(b)))
if aG==0{goto y
}
V=b+1
e=aF
W=4
o=aG
z:aH=int32(*_u8(a,uint32(e)))
if o!=aH{A=e
B=o
goto f
}
if aH==0{A=e
B=o
goto f
}
if W==0{A=e
B=o
goto f
}
X=1
aI=e+X
aJ=int32(*_u8(a,uint32(V)))
if aJ!=0{V=V+X
e=aI
W=W-X
o=aJ
goto z
}
A=aI
B=0
f:aK=A
aL=B
A:bx=int32(*_u8(a,uint32(aK)))
if aL-bx==0{goto b
}
aM=9276632
aN=int32(*_u8(a,uint32(b)))
if aN==0{goto B
}
Y=b+1
f=aM
Z=4
p=aN
C:aO=int32(*_u8(a,uint32(f)))
if p!=aO{C=f
D=p
goto g
}
if aO==0{C=f
D=p
goto g
}
if Z==0{C=f
D=p
goto g
}
aa=1
aP=f+aa
aQ=int32(*_u8(a,uint32(Y)))
if aQ!=0{Y=Y+aa
f=aP
Z=Z-aa
p=aQ
goto C
}
C=aP
D=0
g:aR=C
aS=D
D:by=int32(*_u8(a,uint32(aR)))
if aS-by==0{goto b
}
aT=9241395
aU=int32(*_u8(a,uint32(b)))
if aU==0{goto E
}
ab=b+1
g=aT
ac=4
q=aU
F:aV=int32(*_u8(a,uint32(g)))
if q!=aV{E=g
F=q
goto h
}
if aV==0{E=g
F=q
goto h
}
if ac==0{E=g
F=q
goto h
}
ad=1
aW=g+ad
aX=int32(*_u8(a,uint32(ab)))
if aX!=0{ab=ab+ad
g=aW
ac=ac-ad
q=aX
goto F
}
E=aW
F=0
h:aY=E
aZ=F
G:bz=int32(*_u8(a,uint32(aY)))
if aZ-bz==0{goto b
}
a0=9195616
a1=int32(*_u8(a,uint32(b)))
if a1==0{goto H
}
ae=b+1
h=a0
af=4
r=a1
I:a2=int32(*_u8(a,uint32(h)))
if r!=a2{G=h
H=r
goto i
}
if a2==0{G=h
H=r
goto i
}
if af==0{G=h
H=r
goto i
}
ag=1
a3=h+ag
a4=int32(*_u8(a,uint32(ae)))
if a4!=0{ae=ae+ag
h=a3
af=af-ag
r=a4
goto I
}
G=a3
H=0
i:a5=G
a6=H
J:bA=int32(*_u8(a,uint32(a5)))
if a6-bA==0{goto b
}
a7=9308409
a8=int32(*_u8(a,uint32(b)))
if a8==0{goto K
}
ah=b+1
i=a7
ai=4
s=a8
L:a9=int32(*_u8(a,uint32(i)))
if s!=a9{I=i
J=s
goto j
}
if a9==0{I=i
J=s
goto j
}
if ai==0{I=i
J=s
goto j
}
aj=1
ba=i+aj
bb=int32(*_u8(a,uint32(ah)))
if bb!=0{ah=ah+aj
i=ba
ai=ai-aj
s=bb
goto L
}
I=ba
J=0
j:bc=I
bd=J
M:bB=int32(*_u8(a,uint32(bc)))
if bd-bB==0{goto b
}
be=9607832
bf=int32(*_u8(a,uint32(b)))
if bf==0{goto N
}
ak=b+1
j=be
al=3
t=bf
O:bg=int32(*_u8(a,uint32(j)))
if t!=bg{K=j
L=t
goto k
}
if bg==0{K=j
L=t
goto k
}
if al==0{K=j
L=t
goto k
}
am=1
bh=j+am
bi=int32(*_u8(a,uint32(ak)))
if bi!=0{ak=ak+am
j=bh
al=al-am
t=bi
goto O
}
K=bh
L=0
k:bj=K
bk=L
P:bC=int32(*_u8(a,uint32(bj)))
if bk-bC!=0{goto Q
}
b:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9128825,57,8677722)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn16699(m,l0,-1,156)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
return 0
Q:bl=9298372
bm=int32(*_u8(a,uint32(b)))
if bm==0{goto R
}
an=b+1
k=bl
ao=4
u=bm
S:bn=int32(*_u8(a,uint32(k)))
if u!=bn{N=k
O=u
goto l
}
if bn==0{N=k
O=u
goto l
}
if ao==0{N=k
O=u
goto l
}
ap=1
bo=k+ap
bp=int32(*_u8(a,uint32(an)))
if bp!=0{an=an+ap
k=bo
ao=ao-ap
u=bp
goto S
}
N=bo
O=0
l:bq=N
br=O
T:bG=int32(*_u8(a,uint32(bq)))
Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if br-bG==0{goto U
}
Fn17929(m,9128825,67,8677722)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn16699(m,l0,-1,267)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
return 0
s:aw=ar
ax=0
goto u
v:aD=ay
aE=0
goto x
y:aK=aF
aL=0
goto A
B:aR=aM
aS=0
goto D
E:aY=aT
aZ=0
goto G
H:a5=a0
a6=0
goto J
K:bc=a7
bd=0
goto M
N:bj=be
bk=0
goto P
a:return 0
R:bq=bl
br=0
goto T
U:Fn17929(m,9128825,61,8677722)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn16699(m,l0,-1,155)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
return 0
n:bP= *_i32(a,uint32(l1)+4)
if bP!=21{*_i32(a,uint32(l0)+12)=aq&65535
goto o
}
Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9128825,93,8677722)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn16699(m,l0,-1,267)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
return 0
p:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9128825,110,8677722)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn16699(m,l0,22,146)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
bs=0
goto q
}
func Fn16966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,d,b,A,B,C,o,D,p,q,i,E,F,e,r,j int32
var f,s,G,H,g,I,J,k,K,t,h,L,N,O,l,P int32
var u,Q,R,S,v,T,U,V,W,X,w,Y,x,Z,aa,ab int32
var ac,n,ad,c,ae,af,y int32
z=m.G0
d=z-16
m.G0=d
b=Fn19438(m,10893)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto d
}
e:if b==0{goto f
}
p= *_i32(a,uint32(l1)+8)
if uint32(p)<2{goto c
}
q=p-2
i= *_i32(a,uint32(l1))
E=int32(*_u8(a,uint32(i)))
F=int32(*_u8(a,uint32(i)+1))
e=E<<8|F
if uint32(q)<uint32(e){goto c
}
*_i32(a,uint32(l1)+8)=q-e
r=i+2
*_i32(a,uint32(l1))=r+e
if e!=0{goto g
}
h:Z= *_i32(a,uint32(l0)+656)
Fn19451(m,Z,10555)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+656)=b
y=1
i:m.G0=d+16
return y
b:Fn19451(m,b,10555)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn19982(m,c)
a=m.M
af=m.ExcPending
if af==0{y=0
goto i
}
a:return 0
d: *_i32(a,uint32(b)+20)=10894
goto e
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133899,2690,8590885)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=0
Fn16899(m,l0,80,524303,o,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto b
c:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9133899,2695,8590885)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n=0
Fn16899(m,l0,50,159,n,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=n
goto b
g:j=e
f=r
j:if j!=1{goto k
}
l:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133899,2705,8590885)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
Fn16899(m,l0,50,159,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=k
goto b
m:t=f+2
*_i32(a,uint32(d)+12)=t
h=Fn19980(m,d+12,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{goto n
}
u=g+t
Q= *_i32(a,uint32(d)+12)
if u!=Q{goto o
}
U=Fn19448(m,b,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto p
}
x=s-g
if x!=0{j=x
f=u
goto j
}
goto h
k:s=j-2
G=int32(*_u8(a,uint32(f)+1))
H=int32(*_u8(a,uint32(f)))
g=G|H<<8
if uint32(g)<=uint32(s){goto m
}
goto l
n:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9133899,2711,8590885)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=0
Fn16899(m,l0,50,524301,l,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=l
goto b
o:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9133899,2715,8590885)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
v=0
Fn16899(m,l0,50,131,v,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=h
goto b
p:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9133899,2720,8590885)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
w=0
Fn16899(m,l0,80,524303,w,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=h
goto b
}
func Fn16974(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ac,b,D,ad,ae,j,af,E,ag,ah,k,s,t,l,ai int32
var aj,ak,n,h,al,am,u,o,an,ao,ap,d,aq,ar,as,at int32
var c,au,F,av,aw,v,G,H,I,p,ax,J,ay,az,K,aA int32
var aB,q,aC,aD,aE,aF,L,aG,f,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,w,aS,aT,i,r,N,O,aU,aV,P,x,Q int32
var aW,R,y,aX,S,T,U,V,z,A,aY,W,aZ,a0,X,a1 int32
var a2,B,Y,C,a3,a4,a5,Z,a6,aa,a7,a8,ab,g int32
_,_,_,_,_,_=ad,as,ay,aE,aQ,a7
e=0
ac=m.G0
b=ac-144
m.G0=b
*_i32(a,uint32(b)+136)=e
*_i32(a,uint32(b)+72)=e
D= *_i32(a,uint32(l0)+4)
ad=Fn16434(m,l0,115,e,b+136)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if l1==0{goto l
}
s= *_i32(a,uint32(b)+136)
t=l1-1
l=0
if s==l{n=l
goto c
}
if t<0{n=l
goto c
}
ai= *_i32(a,uint32(s))
if ai<=t{n=l
goto c
}
aj= *_i32(a,uint32(s)+4)
ak= *_i32(a,uint32(aj+t<<2))
n=ak
c:h=n
m:if h==0{g=e
goto b
}
al=Fn19899(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{g=e
goto b
}
u= *_i32(a,uint32(l0)+2128)
o=0
if u==o{d=o
goto d
}
if l1<0{d=o
goto d
}
an= *_i32(a,uint32(u))
if an<=l1{d=o
goto d
}
ao= *_i32(a,uint32(u)+4)
ap= *_i32(a,uint32(ao+l1<<2))
d=ap
d:if d==0{g=e
goto b
}
aq=Fn19099(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto n
}
ab=d
o:g=ab
b:m.G0=b+144
return g
a:return 0
l:j=0
if l0==j{k=j
goto e
}
af= *_i32(a,uint32(l0))
if af!=0{k=j
goto e
}
E= *_i32(a,uint32(l0)+1784)
if E==0{k=j
goto e
}
ag= *_i32(a,uint32(E))
ah= *_i32(a,uint32(ag))
k=ah
e:h=k
goto m
n:as=Fn17932(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=Fn19100(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if c==0{goto f
}
F=0
if c==F{goto p
}
av= *_i32(a,uint32(c)+16)
aw=Fn19453(m,av,F)
a=m.M
v=aw
q:if v==0{goto f
}
G=b+72
H=b+132
I=b+76
p= *_i32(a,uint32(v))
if p==0{goto g
}
if H!=0{goto r
}
s:if G!=0{goto t
}
u:if I!=0{goto v
}
g:J= *_i32(a,uint32(b)+132)
if J!=0{goto w
}
K=9420218
x:aA= *_i32(a,uint32(D))
aB= *_i32(a,uint32(D)+672)
q=Fn18003(m,aA,K,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if q==0{goto y
}
L=h+4
aG= *_i32(a,uint32(h)+28)
f=Fn17054(m,4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn19957(m,aG,q,b,b+140)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{goto z
}
A:Fn17052(m,f)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn19096(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17981(m,q)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn17935(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
g=0
goto b
h:a7=Fn17933(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ab=aa
goto o
f:Fn19096(m,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
aa=d
goto h
p:v=0
goto q
r:ax= *_i32(a,uint32(p))
*_i32(a,uint32(H))=ax
goto s
t: *_i32(a,uint32(G))=p+8
goto u
v: *_i32(a,uint32(I))=p+40
goto g
w:ay=Fn19064(m,b+80,50,J,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
K=b+80
goto x
y:Fn19096(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn17935(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=0
goto b
B:w=0
if c==w{goto C
}
aS= *_i32(a,uint32(c)+16)
aT=Fn19452(m,aS)
a=m.M
i=aT
D:if i<=0{C=w
goto i
}
r=w
E:N=b+72
O=b+76
if c==0{goto F
}
aU= *_i32(a,uint32(c)+16)
aV=Fn19453(m,aU,r)
a=m.M
P=aV
G:x= *_i32(a,uint32(P))
if x==0{goto j
}
if N!=0{goto H
}
I:if O!=0{goto J
}
j:Q= *_i32(a,uint32(b)+76)
aW= *_i32(a,uint32(L)+4)
R=256
y=aW&R
aX= *_i32(a,uint32(Q)+4)
if y!=aX&R{goto K
}
T=Fn17056(m,L,Q)
a=m.M
if y!=0{goto L
}
U=T
M:V=U
N:if V==0{goto O
}
P:Y=r+1
if i!=Y{r=Y
goto E
}
C=i
i:Fn17052(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn19096(m,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17981(m,q)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if C!=i{goto Q
}
Z=0
R:aa=Z
goto h
z:aK= *_i32(a,uint32(b)+140)
aL=Fn17049(m,f,b,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto B
}
goto A
C:i= -1
goto D
F:P=0
goto G
H: *_i32(a,uint32(N))=x+8
goto I
J: *_i32(a,uint32(O))=x+40
goto j
K:if y!=0{goto S
}
S=1
T:V=S
goto N
S:S= -1
goto T
L:U=0-T
goto M
O:z= *_i32(a,uint32(b)+72)
A= *_i32(a,uint32(f))
aY= *_i32(a,uint32(z))
W=A-aY
if W!=0{B=W
goto k
}
if A!=0{goto U
}
V:a1= *_i32(a,uint32(f)+4)
a2= *_i32(a,uint32(z)+4)
B=a1-a2
k:if B==0{C=r
goto i
}
goto P
U:aZ= *_i32(a,uint32(f)+8)
a0= *_i32(a,uint32(z)+8)
X=Fn37983(m,aZ,a0,A)
a=m.M
if X!=0{B=X
goto k
}
goto V
Q:Z=d
goto R
}
func Fn17296(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,X,Y,o,b,p,c,q,r,s,Z,aa,t,u,v int64
var ab,ac,w,x,y,ad,ae,z,A,B,C,D,af,ag,E,F int64
var G,ah,ai,H,I,J,K,L int64
var N,O,P,d,e,Q,R,f,g,h,S,T,i,j,U,V int32
var k,W int32
l=int64(*_u32(a,uint32(l1)))
n=l*l
*_u32(a,uint32(l0))=uint32(n)
X=int64(*_u32(a,uint32(l1)))
Y=int64(*_u32(a,uint32(l1)+4))
o=X*Y
b=32
p=o+int64(uint64(n)>>(uint(b)%64))
c=4294967295
q=p&c+o
*_u32(a,uint32(l0)+4)=uint32(q)
N=base.I32_wrap_i64(int64(uint64(q)>>(uint(b)%64)))
O=N+base.I32_wrap_i64(int64(uint64(p)>>(uint(b)%64)))
r=int64(*_u32(a,uint32(l1)+4))
s=base.I64_extend_i32_u(O)+r*r
Z=int64(*_u32(a,uint32(l1)))
aa=int64(*_u32(a,uint32(l1)+8))
t=Z*aa
u=s&c+t
v=u&c+t
*_u32(a,uint32(l0)+8)=uint32(v)
ab=int64(*_u32(a,uint32(l1)))
ac=int64(*_u32(a,uint32(l1)+12))
w=ab*ac
P=base.I32_wrap_i64(int64(uint64(s)>>(uint(b)%64)))
d=P+base.B2i32(uint32(O)<uint32(N))
e=d+base.I32_wrap_i64(int64(uint64(u)>>(uint(b)%64)))
Q=e+base.I32_wrap_i64(int64(uint64(v)>>(uint(b)%64)))
x=w+base.I64_extend_i32_u(Q)
y=x&c+w
ad=int64(*_u32(a,uint32(l1)+4))
ae=int64(*_u32(a,uint32(l1)+8))
z=ad*ae
A=y&c+z
B=A&c+z
*_u32(a,uint32(l0)+12)=uint32(B)
R=base.B2i32(uint32(d)<uint32(P))+base.B2i32(uint32(e)<uint32(d))+base.B2i32(uint32(Q)<uint32(e))
f=R+base.I32_wrap_i64(int64(uint64(x)>>(uint(b)%64)))
g=f+base.I32_wrap_i64(int64(uint64(y)>>(uint(b)%64)))
h=g+base.I32_wrap_i64(int64(uint64(A)>>(uint(b)%64)))
S=h+base.I32_wrap_i64(int64(uint64(B)>>(uint(b)%64)))
C=int64(*_u32(a,uint32(l1)+8))
D=base.I64_extend_i32_u(S)+C*C
af=int64(*_u32(a,uint32(l1)+4))
ag=int64(*_u32(a,uint32(l1)+12))
E=af*ag
F=D&c+E
G=F&c+E
*_u32(a,uint32(l0)+16)=uint32(G)
ah=int64(*_u32(a,uint32(l1)+8))
ai=int64(*_u32(a,uint32(l1)+12))
H=ah*ai
T=base.B2i32(uint32(f)<uint32(R))+base.B2i32(uint32(g)<uint32(f))+base.B2i32(uint32(h)<uint32(g))+base.B2i32(uint32(S)<uint32(h))
i=T+base.I32_wrap_i64(int64(uint64(D)>>(uint(b)%64)))
j=i+base.I32_wrap_i64(int64(uint64(F)>>(uint(b)%64)))
U=j+base.I32_wrap_i64(int64(uint64(G)>>(uint(b)%64)))
I=H+base.I64_extend_i32_u(U)
J=I&c+H
*_u32(a,uint32(l0)+20)=uint32(J)
K=int64(*_u32(a,uint32(l1)+12))
V=base.B2i32(uint32(i)<uint32(T))+base.B2i32(uint32(j)<uint32(i))+base.B2i32(uint32(U)<uint32(j))
k=V+base.I32_wrap_i64(int64(uint64(I)>>(uint(b)%64)))
W=k+base.I32_wrap_i64(int64(uint64(J)>>(uint(b)%64)))
L=K*K+base.I64_extend_i32_u(W)
*_u32(a,uint32(l0)+24)=uint32(L)
*_i32(a,uint32(l0)+28)=base.I32_wrap_i64(int64(uint64(L)>>(uint(b)%64)))+(base.B2i32(uint32(k)<uint32(V))+base.B2i32(uint32(W)<uint32(k)))
return
}
func Fn17833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,D,E,i,F,G,j,H,k,I,J,K,l,L,N,n int32
var o,O,P,p,Q,b,R,f,S,c,q,T,U,V,W,X int32
var r,s,Y,Z,aa,ab,ac,ad,ae,t,u,af,ag,ah,ai,aj int32
var ak,g,v,al,am,an,ao,e,w,x,y,ap,aq,ar,z,as int32
var at,d,au,A,h,B,av int32
C=m.G0
D=m.G4
if C-D<65536{goto k
}
E=m.G0
m.G0=E-32
if l3!=0{goto l
}
i=0
m:if i==0{goto n
}
k= *_i32(a,uint32(l0))
I= *_i32(a,uint32(k)+4)
if I!=406{goto o
}
N= *_i32(a,uint32(l1))
if N==k{goto p
}
q:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9134136,864,8696299)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
p=0
Fn17930(m,16,101,p,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=0
e:B=h
r:av=m.G0
m.G0=av+32
return B
k:base.Wasm_trap_unreachable()
for{}
l:i=l2
goto m
n:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9127565,492,8585946)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=0
Fn17930(m,16,786690,j,j)
a=m.M
H=m.ExcPending
if H==0{B=0
goto r
}
a:return 0
o:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134136,860,8696299)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
Fn17930(m,16,786689,l,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=0
goto e
d:b=0
if l4!=0{c=l4
q=b
goto f
}
R= *_i32(a,uint32(l0)+104)
f=Fn17281(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if f!=0{c=f
q=f
goto f
}
A=0
s:h=A
goto e
p:n= *_i32(a,uint32(l0)+16)
if n==0{goto d
}
o= *_i32(a,uint32(l1)+4)
if o==0{goto d
}
if n==o{goto d
}
goto q
f:if l2==0{goto g
}
T= *_i32(a,uint32(l1)+8)
U= *_i32(a,uint32(l0)+40)
V=Fn17352(m,T,l2,U,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{d=b
goto b
}
X= *_i32(a,uint32(l0))
r= *_i32(a,uint32(X)+144)
if r==0{goto g
}
s= *_i32(a,uint32(l1)+8)
Y=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,s,s,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{d=b
goto b
}
g:if l3==0{goto h
}
aa= *_i32(a,uint32(l1)+12)
ab= *_i32(a,uint32(l0)+40)
ac=Fn17352(m,aa,l3,ab,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{d=b
goto b
}
ae= *_i32(a,uint32(l0))
t= *_i32(a,uint32(ae)+144)
if t==0{goto h
}
u= *_i32(a,uint32(l1)+12)
af=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,u,u,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{d=b
goto b
}
h:ah= *_i32(a,uint32(l1)+16)
ai= *_i32(a,uint32(l0)+40)
aj=Fn17352(m,ah,24142280,ai,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{d=b
goto b
}
g= *_i32(a,uint32(l1)+16)
v=0
al= *_i32(a,uint32(g)+4)
if al!=1{e=v
goto i
}
am= *_i32(a,uint32(g))
an= *_i32(a,uint32(am))
if an!=1{e=v
goto i
}
ao= *_i32(a,uint32(g)+12)
e=base.B2i32(ao==0)
i:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+144)
if x==0{goto c
}
if e==0{goto j
}
y= *_i32(a,uint32(w)+152)
if y==0{goto j
}
ap= *_i32(a,uint32(l1)+16)
aq=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,ap,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto c
}
d=b
b:Fn17285(m,q)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
A=d
goto s
c: *_i32(a,uint32(l1)+20)=e
d=1
goto b
j:z= *_i32(a,uint32(l1)+16)
as=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,z,z,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{d=b
goto b
}
goto c
goto c
}
func Fn17838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a4,a5,a6,a7,a8,i,ae,s,k,a9,H,ba,b,af,bb,e int32
var c,bc,f,bd,o,be,I,bf,bg,bh,bi,bj,bk,bl,bm,bn int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD int32
var bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,J,b0,g,ag,ah,t,u,b1,b2,l int32
var n,h,K,ai,L,aj,p,q,ak,al,N,am,an,O,ao,ap int32
var aq,ar,as,v,b3,at,P,au,Q,av,R,aw,ax,ay,az,aA int32
var w,aB,b4,x,aC,aD,S,T,y,aE,aF,b5,z,aG,aH,b6 int32
var A,aI,aJ,aK,aL,r,aM,b7,B,aN,U,V,C,aO,aP,b8 int32
var D,aQ,aR,b9,E,aS,aT,aU,j,aV,d,aW,ca,aX,W,cb int32
var F,aY,G,X,Y,aZ,a0,cc,cd,Z,aa,ab,a1,ce,cf,ac int32
var cg,ch,a2,a3,ci,ad,cj int32
a4=m.G0
a5=m.G4
if a4-a5<65536{goto j
}
a6=m.G0
m.G0=a6-32
a7=Fn17777(m,l0,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto k
}
i= *_i32(a,uint32(l0)+40)
ae= *_i32(a,uint32(l0))
s= *_i32(a,uint32(ae)+132)
k= *_i32(a,uint32(ae)+128)
if l2!=0{b=l2
af=0
goto d
}
a9= *_i32(a,uint32(l0)+104)
H=Fn17281(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if H!=0{b=H
af=H
goto d
}
ad= -1
e:cj=m.G0
m.G0=cj+32
return ad
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:ad=1
goto e
d:Fn17286(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
e= -1
c=Fn17288(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
f=Fn17288(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
o=Fn17288(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
I=Fn17288(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if I==0{d=e
goto b
}
bg= *_i32(a,uint32(l1)+8)
bh=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,bg,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{d=e
goto b
}
bj= *_i32(a,uint32(l1)+20)
if bj==0{goto l
}
bO= *_i32(a,uint32(l0)+68)
bP=Fn17355(m,c,c,bO,i)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{d=e
goto b
}
bR= *_i32(a,uint32(l1)+8)
bS=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,c,bR,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{d=e
goto b
}
bU= *_i32(a,uint32(l0)+72)
bV=Fn17355(m,c,c,bU,i)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{d=e
goto b
}
m:bX= *_i32(a,uint32(l1)+12)
bY=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,bX,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY==0{d=e
goto b
}
J=0
b0=m.G0
g=b0-16
if c!=0{goto n
}
ag=J
o:if ag==0{goto p
}
t= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
b1=int32(*_u8(a,uint32(f)+16))
if b1&4==0{goto q
}
r:l= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(c)+4)
if l<n{goto s
}
h=n
t:if h<=0{w=J
goto u
}
K=u
ai=J
L=t
aj=h
v:p= *_i32(a,uint32(K))
q= *_i32(a,uint32(L))
ak=p^q
al=31
N=(p-q^q|ak^p)>>(uint(al)%32)
*_i32(a,uint32(g)+12)=N
am= -1
an=N^am
*_i32(a,uint32(g)+12)=an
O=(q^(p^(q-p)|ak))>>(uint(al)%32)
*_i32(a,uint32(g)+12)=O
ao=O^am
*_i32(a,uint32(g)+12)=ao
ap=1
aq=ao&(N|ai&an)|O&ap
ar=4
as=aj-ap
if as!=0{K=K+ar
ai=aq
L=L+ar
aj=as
goto v
}
w=aq
u:if l<=n{r=w
goto f
}
aB=l-h
if aB&1!=0{goto w
}
S=w
T=h
x:if aB==1{r=S
goto f
}
y=u+T<<2
aE=l-T
aF=S
y:b5= *_i32(a,uint32(y))
if b5!=0{goto z
}
z= -1
A: *_i32(a,uint32(g)+12)=z
aG= -1
aH=z^aG
*_i32(a,uint32(g)+12)=aH
b6= *_i32(a,uint32(y+4))
if b6!=0{goto B
}
A=aG
C: *_i32(a,uint32(g)+12)=A
aI=A^ -1
*_i32(a,uint32(g)+12)=aI
aJ=1
aK=aI&aJ|A&(aH&aJ|aF&z)
aL=aE-2
if aL!=0{y=y+8
aE=aL
aF=aK
goto y
}
r=aK
f:if n<=l{j=r
goto c
}
aM=n-h
if aM&1!=0{goto D
}
U=r
V=h
E:if aM==1{j=U
goto c
}
C=t+V<<2
aO=n-V
aP=U
F:b8= *_i32(a,uint32(C))
if b8!=0{goto G
}
D= -1
H: *_i32(a,uint32(g)+12)=D
aQ= -1
aR=D^aQ
*_i32(a,uint32(g)+12)=aR
b9= *_i32(a,uint32(C+4))
if b9!=0{goto I
}
E=aQ
J: *_i32(a,uint32(g)+12)=E
aS=E^ -1
*_i32(a,uint32(g)+12)=aS
aT=aS|E&(aR|aP&D)
aU=aO-2
if aU!=0{C=C+8
aO=aU
aP=aT
goto F
}
j=aT
c:aV=j
K:d=base.B2i32(aV==0)
b:if b!=0{goto L
}
g:Fn17285(m,af)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ad=d
goto e
l:bk= *_i32(a,uint32(l1)+16)
bl=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,bk,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{d=e
goto b
}
bn=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,o,f,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{d=e
goto b
}
bp=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,I,o,f,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{d=e
goto b
}
br= *_i32(a,uint32(l0)+76)
if br!=0{goto M
}
bB= *_i32(a,uint32(l0)+68)
bC=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,o,bB,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{d=e
goto b
}
bE=Fn17355(m,c,c,f,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{d=e
goto b
}
bG= *_i32(a,uint32(l1)+8)
bH=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,c,bG,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{d=e
goto b
}
N:bJ= *_i32(a,uint32(l0)+72)
bK=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,bJ,I,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{d=e
goto b
}
bM=Fn17355(m,c,c,f,i)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{goto m
}
d=e
goto b
M:bs=Fn17361(m,f,o,i)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{d=e
goto b
}
bu=Fn17355(m,f,f,o,i)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{d=e
goto b
}
bw=Fn17358(m,c,c,f,i)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{d=e
goto b
}
by= *_i32(a,uint32(l1)+8)
bz=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,c,c,by,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto N
}
d=e
goto b
n:ag=f
goto o
p:ah=0
aV=base.B2i32(c==ah)-base.B2i32(f==ah)
goto K
O:v= *_i32(a,uint32(f)+4)
b3= *_i32(a,uint32(c)+4)
at=v-b3
if at!=0{j=at
goto c
}
P=0
if v<=P{j=P
goto c
}
au=v<<2-4
Q=au+t
av=v+1
R=u+au
P:aw= *_i32(a,uint32(R))
ax= *_i32(a,uint32(Q))
if aw==ax{goto Q
}
if uint32(ax)<uint32(aw){goto R
}
aA= -1
S:j=aA
goto c
q:b2=int32(*_u8(a,uint32(c)+16))
if b2&4==0{goto O
}
goto r
s:h=l
goto t
Q:ay=4
az=av-1
if 2<=az{Q=Q-ay
av=az
R=R-ay
goto P
}
j=P
goto c
R:aA=1
goto S
w:b4= *_i32(a,uint32(u+h<<2))
if b4!=0{goto T
}
x= -1
U: *_i32(a,uint32(g)+12)=x
aC=x^ -1
*_i32(a,uint32(g)+12)=aC
aD=1
S=aC&aD|x&w
T=h+aD
goto x
T:x=0
goto U
z:z=0
goto A
B:A=0
goto C
D:b7= *_i32(a,uint32(t+h<<2))
if b7!=0{goto V
}
B= -1
W: *_i32(a,uint32(g)+12)=B
aN=B^ -1
*_i32(a,uint32(g)+12)=aN
U=aN|B&r
V=h+1
goto E
V:B=0
goto W
G:D=0
goto H
I:E=0
goto J
L:aW= *_i32(a,uint32(b)+36)
if aW!=0{goto X
}
ca= *_i32(a,uint32(b)+24)
aX=ca-1
*_i32(a,uint32(b)+24)=aX
W= *_i32(a,uint32(b)+32)
cb= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(cb+aX<<2))
if uint32(W)<=uint32(F){goto h
}
aY= *_i32(a,uint32(b)+12)
G=W-F
*_i32(a,uint32(b)+12)=aY-G
X=1
Y=(aY-X)&15
if G&X==0{Z=G
aa=Y
goto i
}
aZ=1
a0=G-aZ
if Y!=0{Z=a0
aa=Y-aZ
goto i
}
cc= *_i32(a,uint32(b)+4)
cd= *_i32(a,uint32(cc)+320)
*_i32(a,uint32(b)+4)=cd
Z=a0
aa=15
i:if W==F+X{goto h
}
ab=aa
a1=Z
Y:if ab==0{goto Z
}
ac=ab-1
aa:if ac!=0{goto ab
}
cg= *_i32(a,uint32(b)+4)
ch= *_i32(a,uint32(cg)+320)
*_i32(a,uint32(b)+4)=ch
a2=15
ac:a3=a1-2
if a3!=0{ab=a2
a1=a3
goto Y
}
h: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=F
goto g
X: *_i32(a,uint32(b)+36)=aW-1
goto g
Z:ce= *_i32(a,uint32(b)+4)
cf= *_i32(a,uint32(ce)+320)
*_i32(a,uint32(b)+4)=cf
ac=15
goto aa
ab:a2=ac-1
goto ac
}
func Fn18093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var H,b,s,I,t,J,K,n,L,o,h,N,O,P,e,u int32
var Q,v,c,w,x,p,y,z,R,S,T,U,V,W,X,f int32
var A,Y,B,q,C,Z,i,aa,ab,D,ac,ad,ae,af,ag,ah int32
var d,ai,aj,E,ak,al,am,r,an,g,ao,ap,aq,ar,F,G int32
var j,k,l,as,at int32
_,_=S,T
H=m.G0
b=H-96
m.G0=b
s=Fn19065(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if s!=0{goto h
}
i:if l0==0{goto j
}
T=Fn17010(m,b+16,80,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9132214,114,8429592)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=b+16
Fn17930(m,6,121,8607934,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
F=0
l:G=0
j=F
k=G
l=G
b:Fn18028(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17981(m,k)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
m.G0=b+96
return l
d:A= *_i32(a,uint32(f)+20)
Y= *_i32(a,uint32(f)+16)
B= *_i32(a,uint32(f)+12)
q= *_i32(a,uint32(f)+8)
C=0
if l1==C{i=0
goto e
}
if l2!= -1{i=l2
goto e
}
Z=Fn37997(m,l1)
a=m.M
i=Z
e:if q== -1{d=C
goto f
}
aa=Fn19057(m,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
D=Fn18049(m,l6,aa,l7)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if D!=0{d=D
goto f
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9132214,127,8429592)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn19057(m,q)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17930(m,6,160,af,0)
a=m.M
ah=m.ExcPending
if ah==0{F=0
goto l
}
a:return 0
h: *_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+16)=0
t= *(*int32)(unsafe.Add(a,_consts[84]))
if t!=0{goto m
}
n:u=Fn19067(m,b+16,24173968,34,24,11339)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u!=0{f=u
goto d
}
goto i
m:Fn19455(m,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[84]))
n=Fn19446(m,K,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[84]))
h=0
if o==h{e=h
goto c
}
if n<0{e=h
goto c
}
N= *_i32(a,uint32(o))
if N<=n{e=h
goto c
}
O= *_i32(a,uint32(o)+4)
P= *_i32(a,uint32(O+n<<2))
e=P
c:if e!=0{f=e
goto d
}
goto n
j:v=b+16
c=0
o:w=v+c
x=int32(*_u8(a,uint32(c)+uint32(_consts[85])))
if x==0{goto p
}
*_u8(a,uint32(w))=uint8(x)
p=c+1
if 79!=p{c=p
goto o
}
y=v+p
z=c+9260976
q:R=0
*_u8(a,uint32(y))=uint8(R)
S=Fn37997(m,z)
a=m.M
goto k
p:y=w
z=9260975+c
goto q
f:if B== -1{goto r
}
ai=Fn19057(m,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
E=Fn18003(m,l6,ai,l7)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if E!=0{g=E
goto g
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9132214,137,8429592)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=0
Fn17930(m,6,161,r,r)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
j=d
k=r
l=0
goto b
g:if A!=0{goto s
}
aq=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l4,l1,i,l3,d,g,l5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=d
k=g
l=aq
goto b
r:g=0
goto g
s:ao=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l4,l1,i,l3,d,g,l5,l6,l7)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=d
k=g
l=ao
goto b
}
func Fn18573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var u,v,w,b,x,y,i,e,z,A,B,C,D,E,F,j int32
var G,H,I,J,k,K,l,L,N,d,O,P,Q,n,R,S int32
var T,h,o,U,V,p,W,X,f,g,Y,Z,q,aa,c,r int32
var s,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var t int64
_,_,_=A,E,L
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
b=w-48
m.G0=b
*_i32(a,uint32(b)+44)=0
if l1!=0{goto g
}
x=Fn19057(m,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=x
h:e=Fn18620(m,l0,i,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{goto b
}
A=Fn17932(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn18616(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==1{goto i
}
L=Fn17933(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=Fn18566(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+44)=d
if d==0{goto j
}
S=Fn18561(m,d,l3,l1,-1,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{c=d
goto c
}
h= *_i32(a,uint32(d)+8)
if h==0{c=d
goto c
}
if l6!=0{goto k
}
p= *_i32(a,uint32(h)+132)
if p==0{goto l
}
W=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,d,l4,l5)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto d
}
f=180
g=489
e:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9133819,g,8481133)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=0
Fn17930(m,6,f,q,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=d
c:r= *_i32(a,uint32(c)+20)
s=1
*_i32(a,uint32(c)+20)=r-s
if s<r{goto b
}
Fn18565(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn18789(m,17,c,c+40)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+24)
Fn19031(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c)+28)
Fn19451(m,af,11585)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn18829(m,c,9133819,1769)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b: *_i32(a,uint32(b)+44)=0
d:Fn18622(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+44)
m.G0=b+48
return aj
f:base.Wasm_trap_unreachable()
for{}
g:i=l1
goto h
a:return 0
i:E=Fn17935(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l6!=0{goto m
}
j=9137268
n: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=j
*_i32(a,uint32(b)+36)=0
t=0
*_i64(a,uint32(b)+28)=t
*_i64(a,uint32(b)+20)=t
G=Fn18617(m,e,b+44,135,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==1{goto d
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133819,445,8481133)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
Fn17930(m,6,180,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l= *_i32(a,uint32(b)+44)
if l!=0{c=l
goto c
}
goto b
m:j=8438167
goto n
j:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133819,460,8481133)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
Fn17930(m,6,524294,n,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
k:o= *_i32(a,uint32(h)+128)
if o==0{goto o
}
U=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,d,l4,l5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto d
}
f=180
g=479
goto e
o:f=150
g=474
goto e
l:f=150
g=484
goto e
}
func Fn18715(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,Q,R,S,q,r,T,U,V,W,d,X,s,Y,Z,aa int32
var t,ab,u,v,b,h,i,j,ac,w,ad,ae,af,ag,ah,ai int32
var aj,ak,x,e,al,f,am,an,y,k,ao,ap,l,n,z,A int32
var B,C,o,aq,ar,as,D,at,E,au,F,av,G,H,I,J int32
var K,L,N,p,O,c,P,aw int32
g=0
Q=m.G0
R=m.G4
if Q-R<65536{goto e
}
S=m.G0
m.G0=S-32
*_i32(a,uint32(l0)+56)=0
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+12)
if r!=0{goto f
}
V=m.T0[q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=V
g:X= *_i32(a,uint32(l0)+40)
s=base.I32_rem_u_s(d,X)
Y= *_i32(a,uint32(l0)+36)
if uint32(s)<uint32(Y){goto h
}
t=s
i:ab= *_i32(a,uint32(l0))
u=ab+t<<2
v= *_i32(a,uint32(u))
if v==0{c=g
goto b
}
h=v
j=u
b=h
i=j
j:ac= *_i32(a,uint32(b)+8)
if ac!=d{goto c
}
w= *_i32(a,uint32(l0)+16)
if w!=0{goto k
}
ah= *_i32(a,uint32(b))
ai= *_i32(a,uint32(l0)+4)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,ah,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto d
}
c:x= *_i32(a,uint32(b)+4)
if x!=0{h=x
j=b+4
b=h
i=j
goto j
}
c=g
b:P=c
l:aw=m.G0
m.G0=aw+32
return P
e:base.Wasm_trap_unreachable()
for{}
f:T=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l1,q)
a=m.M
U=m.ExcPending
if U==0{d=T
goto g
}
a:return 0
h:Z= *_i32(a,uint32(l0)+32)
aa=base.I32_rem_u_s(d,Z)
t=aa
goto i
m:e= *_i32(a,uint32(i))
if e==0{c=g
goto b
}
al= *_i32(a,uint32(e)+4)
*_i32(a,uint32(i))=al
f= *_i32(a,uint32(e))
Fn18829(m,e,9129249,162)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+52)
y=an-1
*_i32(a,uint32(l0)+52)=y
k= *_i32(a,uint32(l0)+28)
if uint32(k)<17{c=f
goto b
}
ao= *_i32(a,uint32(l0)+48)
ap=base.I32_div_u_s(y<<8,k)
if uint32(ao)<uint32(ap){c=f
goto b
}
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+36)
z=2
A= *_i32(a,uint32(l0)+40)
B=l+n<<(uint(z)%32)+A<<(uint(z)%32)-4
C= *_i32(a,uint32(B))
*_i32(a,uint32(B))=0
if n!=0{goto n
}
o=Fn18723(m,l,A,4,9129249,293)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if o==0{goto o
}
*_i32(a,uint32(l0))=o
D=o
p:at= *_i32(a,uint32(l0)+32)
E=1
*_i32(a,uint32(l0)+32)=int32(uint32(at)>>(uint(E)%32))
au= *_i32(a,uint32(l0)+40)
F=int32(uint32(au)>>(uint(E)%32))
*_i32(a,uint32(l0)+40)=F
av= *_i32(a,uint32(l0)+28)
G=F
H=D
I=av
q:J=1
*_i32(a,uint32(l0)+28)=I-J
K=G-J
*_i32(a,uint32(l0)+36)=K
L=H+K<<2
N= *_i32(a,uint32(L))
if N==0{goto r
}
p=N
s:O= *_i32(a,uint32(p)+4)
if O!=0{p=O
goto s
}
*_i32(a,uint32(p)+4)=C
c=f
goto b
d:goto m
k:ad= *_i32(a,uint32(b))
ae= *_i32(a,uint32(l0)+4)
af=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,ad,l1,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto c
}
goto d
n:G=n
H=l
I=k
goto q
o:ar= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ar+1
as= *_i32(a,uint32(l0))
D=as
goto p
r: *_i32(a,uint32(L))=C
P=f
goto l
}
func Fn19043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,s,b,t,u,v,w,x,y,f,z,A,B,C,h,D int32
var E,F,G,i,H,I,J,K,j,L,N,O,P,k,Q,R int32
var S,T,l,U,V,W,X,n,Y,Z,aa,ab,o,ac,ad,ae int32
var af,p,ag,ah,ai,aj,q,ak,al,am,an,r,ao,ap,e,aq int32
var d,g int32
c=0
s=m.G0
b=s-16
m.G0=b
if l0==c{g=c
goto d
}
t=Fn19032(m,28164064,11728)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{g=c
goto d
}
v= *(*int32)(unsafe.Add(a,_consts[86]))
if v==0{g=c
goto d
}
w= *(*int32)(unsafe.Add(a,_consts[87]))
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{g=c
goto d
}
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b))=l1& -32769
y= *(*int32)(unsafe.Add(a,_consts[88]))
f=Fn18716(m,y,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f==0{d=c
goto b
}
if l1&32768!=0{e=f
goto c
}
A= *_i32(a,uint32(f)+4)
if A==0{e=f
goto c
}
B= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+8)=B
C= *(*int32)(unsafe.Add(a,_consts[88]))
h=Fn18716(m,C,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h==0{d=c
goto b
}
E= *_i32(a,uint32(h)+4)
if E==0{e=h
goto c
}
F= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+8)=F
G= *(*int32)(unsafe.Add(a,_consts[88]))
i=Fn18716(m,G,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{d=c
goto b
}
I= *_i32(a,uint32(i)+4)
if I==0{e=i
goto c
}
J= *_i32(a,uint32(i)+12)
*_i32(a,uint32(b)+8)=J
K= *(*int32)(unsafe.Add(a,_consts[88]))
j=Fn18716(m,K,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if j==0{d=c
goto b
}
N= *_i32(a,uint32(j)+4)
if N==0{e=j
goto c
}
O= *_i32(a,uint32(j)+12)
*_i32(a,uint32(b)+8)=O
P= *(*int32)(unsafe.Add(a,_consts[88]))
k=Fn18716(m,P,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k==0{d=c
goto b
}
R= *_i32(a,uint32(k)+4)
if R==0{e=k
goto c
}
S= *_i32(a,uint32(k)+12)
*_i32(a,uint32(b)+8)=S
T= *(*int32)(unsafe.Add(a,_consts[88]))
l=Fn18716(m,T,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l==0{d=c
goto b
}
V= *_i32(a,uint32(l)+4)
if V==0{e=l
goto c
}
W= *_i32(a,uint32(l)+12)
*_i32(a,uint32(b)+8)=W
X= *(*int32)(unsafe.Add(a,_consts[88]))
n=Fn18716(m,X,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if n==0{d=c
goto b
}
Z= *_i32(a,uint32(n)+4)
if Z==0{e=n
goto c
}
aa= *_i32(a,uint32(n)+12)
*_i32(a,uint32(b)+8)=aa
ab= *(*int32)(unsafe.Add(a,_consts[88]))
o=Fn18716(m,ab,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if o==0{d=c
goto b
}
ad= *_i32(a,uint32(o)+4)
if ad==0{e=o
goto c
}
ae= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+8)=ae
af= *(*int32)(unsafe.Add(a,_consts[88]))
p=Fn18716(m,af,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if p==0{d=c
goto b
}
ah= *_i32(a,uint32(p)+4)
if ah==0{e=p
goto c
}
ai= *_i32(a,uint32(p)+12)
*_i32(a,uint32(b)+8)=ai
aj= *(*int32)(unsafe.Add(a,_consts[88]))
q=Fn18716(m,aj,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if q==0{d=c
goto b
}
al= *_i32(a,uint32(q)+4)
if al==0{e=q
goto c
}
am= *_i32(a,uint32(q)+12)
*_i32(a,uint32(b)+8)=am
an= *(*int32)(unsafe.Add(a,_consts[88]))
r=Fn18716(m,an,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if r==0{d=c
goto b
}
ap= *_i32(a,uint32(r)+4)
if ap!=0{d=c
goto b
}
e=r
c:aq= *_i32(a,uint32(e)+12)
d=aq
b:g=d
d:m.G0=b+16
return g
a:return 0
}
func Fn20053(m*base.Module,l0 int32)int32{b:=m.M
var y,z,A,B,C,D,E,F,G,H,a,e,f,g,h,i int32
var j,k,l,n,c,I,o,p,q,r,s,t,u,v,w,x int32
var d int32
y= *(*int32)(unsafe.Add(b,_consts[89]))
z= *(*int32)(unsafe.Add(b,_consts[90]))
A= *(*int32)(unsafe.Add(b,_consts[91]))
B= *(*int32)(unsafe.Add(b,_consts[92]))
C= *(*int32)(unsafe.Add(b,_consts[93]))
D= *(*int32)(unsafe.Add(b,_consts[94]))
E= *(*int32)(unsafe.Add(b,_consts[95]))
F= *(*int32)(unsafe.Add(b,_consts[96]))
G= *(*int32)(unsafe.Add(b,_consts[97]))
H= *(*int32)(unsafe.Add(b,_consts[98]))
a=l0
e=y
f=z
g=A
h=B
i=C
j=D
k=E
l=F
n=G
c=H
b:I= *(*int32)(unsafe.Add(b,uint32(a)))
switch I{case 0:goto c
default:d=c
case 40:goto d
case 41:goto e
case 42:goto f
case 43:goto g
case 44:goto h
case 45:goto i
case 46:goto j
case 48:goto k
case 49:goto l
case 50:goto m
}
a:a=a+8
c=d
goto b
c:return 1
j:if c!=0{d=c
goto a
}
x= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[98]))=x
d=x
goto a
i:if n!=0{d=c
goto a
}
w= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[97]))=w
a=a+8
n=w
goto b
h:if l!=0{d=c
goto a
}
v= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[96]))=v
a=a+8
l=v
goto b
m:if k!=0{d=c
goto a
}
u= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[95]))=u
a=a+8
k=u
goto b
k:if j!=0{d=c
goto a
}
t= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[94]))=t
a=a+8
j=t
goto b
l:if i!=0{d=c
goto a
}
s= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[93]))=s
a=a+8
i=s
goto b
g:if h!=0{d=c
goto a
}
r= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[92]))=r
a=a+8
h=r
goto b
f:if g!=0{d=c
goto a
}
q= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[91]))=q
a=a+8
g=q
goto b
e:if f!=0{d=c
goto a
}
p= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[90]))=p
a=a+8
f=p
goto b
d:if e!=0{d=c
goto a
}
o= *(*int32)(unsafe.Add(b,uint32(a+4)))
*(*int32)(unsafe.Add(b,_consts[89]))=o
a=a+8
e=o
goto b
}
func Fn20424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,o,y,z,A,B,p,e,c,q,l,C,D,E,F int32
var f,i,G,H,I,J,r,j,s,g,t,u,K,v,L,N int32
var w,O,P,Q,n,k,R,S,T,U,V,W,X,h int32
var Y,Z,aa,x,ab,ac,ad,ae,af int64
d=m.G0
b=d+ -64
m.G0=b
if l3==16{goto d
}
e=l3&15
if e!=0{goto e
}
c=16
f:q=c+16
if q!=l3{goto g
}
f=l1
i=l2
h:Y= *_i64(a,uint32(f)+8)
Z= *_i64(a,uint32(f))
aa= *_i64(a,uint32(l0)+32)
x=0
*_i64(a,uint32(l0)+32)=x
ab= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=x
*_i64(a,uint32(b)+56)=ab
*_i64(a,uint32(b)+48)=aa
*_i64(a,uint32(b)+16)=Z
*_i64(a,uint32(b)+24)=Y
G= *_i32(a,uint32(l0)+112)
H= *_i32(a,uint32(G)+4)
I=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,f,16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto i
}
if c!=0{goto j
}
k:if e==0{goto c
}
r=16-e
if r==0{goto c
}
base.MemoryCopy(m,d+-32+e,b+e,r)
c:j=l0+32
s=0
if c!=1{goto l
}
k=s
m:R=int32(*_u8(a,uint32(k+b)))
S=int32(*_u8(a,uint32(d+-32+k)))
T=R^S
*_u8(a,uint32(i+16+k))=uint8(T)
n:ac= *_i64(a,uint32(b)+56)
*_i64(a,uint32(j)+8)=ac
ad= *_i64(a,uint32(b)+48)
*_i64(a,uint32(j))=ad
U= *_i32(a,uint32(l0)+112)
V= *_i32(a,uint32(U)+4)
W=m.T0[V].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,i,d+-32,16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto o
}
ae= *_i64(a,uint32(b)+24)
*_i64(a,uint32(j)+8)=ae
af= *_i64(a,uint32(b)+16)
*_i64(a,uint32(j))=af
h=l3
b:m.G0=b- -64
return h
d:o=16
y= *_i32(a,uint32(l0)+112)
z= *_i32(a,uint32(y)+4)
A=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l1,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto p
}
p=0
q:h=p
goto b
a:return 0
p:p=o
goto q
e:c=e
goto f
g:l=l3-q
C= *_i32(a,uint32(l0)+112)
D= *_i32(a,uint32(C)+4)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l1,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{f=l1+l
i=l2+l
goto h
}
h=0
goto b
i:h=0
goto b
j:base.MemoryCopy(m,d+-32,f+16,c)
goto k
l:g=s
r:t=g+i
u=g+b
K=int32(*_u8(a,uint32(u)))
v=d+ -32+g
L=int32(*_u8(a,uint32(v)))
N=K^L
*_u8(a,uint32(t+16))=uint8(N)
w=1
O=int32(*_u8(a,uint32(u+w)))
P=int32(*_u8(a,uint32(v+w)))
Q=O^P
*_u8(a,uint32(t+17))=uint8(Q)
n=g+2
if c&30!=n{g=n
goto r
}
if c&1==0{goto n
}
k=n
goto m
o:h=0
goto b
}
func Fn20666(m*base.Module,l0 int32){a:=m.M
var N,b,f,c,g,t,h,i,O,d,u,v,w,x,j,k int32
var y,e,z,l,A,n,B,o,C,D,E,p,q,F,r,G int32
var H,s,I,J int32
var K,L int64
N=m.G0
b=N-16
f=256
c=1
for{g=int32(uint32(f)>>1)
if g!=0{t=2
h=0
i=l0
for{O= *_i32(a,uint32(f&510<<(uint(t)%32)+24439360+(h^-1)<<2))
d=i
u=c
for{v=d+c<<(uint(t)%32)
w= *_i32(a,uint32(v))
x= *_i32(a,uint32(d))
j=w+x
k=8380417
y=j-k
e= -1
z=31
l=y&(j^e)>>(uint(z)%32)
*_i32(a,uint32(b)+12)=l
A=l^e
*_i32(a,uint32(b)+12)=A
*_i32(a,uint32(d))=A&y|j&l
K=base.I64_extend_i32_u(x-w+k)*base.I64_extend_i32_u(8380417-O)
n=base.I32_wrap_i64(int64(uint64(K*4236238847&4294967295*8380417+K)>>32))
B=n-k
o=B&(n^e)>>(uint(z)%32)
*_i32(a,uint32(b)+12)=o
C=o^e
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(v))=C&B|n&o
D=u-1
if D!=0{d=d+4
u=D
continue
}
break
break
}
E=h+1
if E!=g{h=E
i=i+c<<3
continue
}
break
break
}
p=c<<1
}else{p=c<<1
}
if p<256{f=g
c=p
continue
}
break
break
}
q=0
for{F=l0+q
L=int64(*_u32(a,uint32(F)))
r=base.I32_wrap_i64(int64(uint64(L*8395782&4294967294*8380417+L*41978)>>32))
G=r-8380417
H= -1
s=G&(r^H)>>31
*_i32(a,uint32(b)+12)=s
I=s^H
*_i32(a,uint32(b)+12)=I
*_i32(a,uint32(F))=G&I|r&s
J=q+4
if J!=1024{q=J
continue
}
break
break
}
return
}
func Fn21410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var au,e,av,aw,i,ax,c,ay,az,aA,j,aB,k,R,aC,aD int32
var l,aE,f,n,S,T,aF,aG,o,aH,p,U,aI,aJ,q,aK int32
var r,d,aL,aM,s,aN,t,u,v,aO,V,aP,w,g,W,X int32
var Y,x,Z,aa,y,z,ab,ac,A,B,ad,C,D,ae,E,F int32
var af,ag,ah,ai,aj,ak,al,am,aQ,G,an,ao,H,ap,I,J int32
var aq,K,L,ar,N,O,as,at,P,h,aR,aS,aT,aU,aV,aW int32
var aX,aY,b,aZ,a0,Q int32
_=aZ
au=m.G0
e=au-16
m.G0=e
if l3!=0{goto i
}
c=Fn20062(m,l0,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if c==0{goto j
}
if l2==0{goto k
}
if l4&1==0{goto l
}
R= *_i32(a,uint32(l2)+68)
if R!=0{f=R
n=8419125
goto c
}
Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9120825,140,8450571)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
l=0
Fn17930(m,57,221,l,l)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b=l
b:aZ=Fn17198(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Q=b
d:m.G0=e+16
return Q
i:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9120825,713,8973563)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
ax=m.ExcPending
if ax==0{Q=i
goto d
}
a:return 0
j:Q=0
goto d
k:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9120825,126,8450571)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j=0
Fn17930(m,57,786690,j,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=j
goto b
c:S=0
if l4&3==S{p=S
goto e
}
T= *_i32(a,uint32(l2)+64)
if T!=0{p=T
goto e
}
Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9120825,147,8450571)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
o=0
Fn17930(m,57,220,o,o)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b=o
goto b
m:f=k
n=l4<<29>>31&8553213
goto c
l:k=0
if l4&2==k{goto m
}
f=k
n=8419140
goto c
e:if l4&4==0{r=0
goto f
}
U=l2+8
if U!=0{r=U
goto f
}
Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9120825,154,8450571)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
q=0
Fn17930(m,57,226,q,q)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=q
goto b
f:d= *_i32(a,uint32(l2)+8)
if d==0{goto n
}
t=0
u= *_i32(a,uint32(d)+4)
v=u-1
aO=int32(*_u8(a,uint32(d)+16))
if aO&4!=0{goto o
}
if u==0{goto p
}
aQ= *_i32(a,uint32(d))
G= *_i32(a,uint32(aQ+v<<2))
an=0
ao=16
H=int32(uint32(G)>>(uint(ao)%32))
if H!=0{goto q
}
ap=an
r:if H!=0{goto s
}
I=G
t:J=int32(uint32(I)>>8)
if J!=0{goto u
}
aq=0
v:if J!=0{goto w
}
K=I
x:L=int32(uint32(K)>>4)
if L!=0{goto y
}
ar=0
z:if L!=0{goto A
}
N=K
B:O=int32(uint32(N)>>2)
if O!=0{goto C
}
as=0
D:if O!=0{goto E
}
at=N
F:P=v<<5|base.B2i32(G!=an)|ap|aq|ar|as+base.B2i32(1<uint32(at))
g: *_i32(a,uint32(e)+4)=P
*_i32(a,uint32(e))=n
h=0
aR=Fn17237(m,c,9823661,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<=0{b=h
goto b
}
if f!=0{goto G
}
H:if p!=0{goto I
}
J:if r!=0{goto K
}
h:b=1
goto b
n:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9120825,161,8450571)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
s=0
Fn17930(m,57,158,s,s)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b=s
goto b
o:V= *_i32(a,uint32(d)+8)
if 0<V{goto L
}
al=t
M:if u!=0{goto N
}
am=0
O:P=am
goto g
L:aP= *_i32(a,uint32(d))
w=aP
g=v
W=t
X=V
Y=t
P:if g!=0{goto Q
}
x= -1
R:Z=0
aa=16
y= *_i32(a,uint32(w))
z=int32(uint32(y)>>(uint(aa)%32))
if z!=0{goto S
}
ab=Z
T:ac=0
if z!=0{goto U
}
A=y
V:B=int32(uint32(A)>>8)
if B!=0{goto W
}
ad=ac
X:if B!=0{goto Y
}
C=A
Z:D=int32(uint32(C)>>4)
if D!=0{goto aa
}
ae=0
ab:if D!=0{goto ac
}
E=C
ad:F=int32(uint32(E)>>2)
if F!=0{goto ae
}
af=0
af:if F!=0{goto ag
}
ag=E
ah:if g!=0{goto ai
}
ah=ab|base.B2i32(y!=ac)|ad|ae|af+base.B2i32(1<uint32(ag))
aj:ai=(x^-1)&32+W+ah
aj=1
ak=X-aj
if ak!=0{w=w+4
g=g-aj
W=ai
X=ak
Y=x
goto P
}
al=ai
goto M
Q:x=Y
goto R
S:ab=aa
goto T
U:A=z
goto V
W:ad=8
goto X
Y:C=B
goto Z
aa:ae=4
goto ab
ac:E=D
goto ad
ae:af=2
goto af
ag:ag=F
goto ah
ai:ah=Z
goto aj
N:am=al
goto O
p:P=0
goto g
q:ap=ao
goto r
s:I=H
goto t
u:aq=8
goto v
w:K=J
goto x
y:ar=4
goto z
A:N=L
goto B
C:as=2
goto D
E:at=O
goto F
G:aT=Fn18103(m,c,9360579,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{b=h
goto b
}
goto H
I:aV=Fn18103(m,c,9614554,p)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{b=h
goto b
}
goto J
K:aX=Fn18105(m,c,r)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{b=h
goto b
}
goto h
goto h
}
func Fn22457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,E,l,k,F,G,b,H,I,J,K,e,L,N,O int32
var P,Q,n,o,R,S,p,T,U,V,W,X,Y,q,Z,r int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,s,f,t,u,v,g int32
var w,x,ak,al,am,an,ao,ap,y,h,z,A,B,i,C,D int32
var aq,ar,as,j int32
_,_=al,ar
d=m.G0
c=d+ -64
m.G0=c
if l2==0{goto e
}
l=l2
f:k=1
if l1==0{j=k
goto c
}
F=Fn37997(m,l1)
a=m.M
G= *_i32(a,uint32(l0))
b=Fn18003(m,G,l1,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto g
}
e=Fn22431(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if e==0{goto h
}
if b==0{goto i
}
Q= *_i32(a,uint32(b)+12)
n=1
o=int32(uint32(Q)>>(uint(n)%32))&n
j:if o!=0{goto k
}
U=Fn22458(m,l0,l1,0,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
if 50<=uint32(F){goto l
}
q=int32(*_u8(a,uint32(l0)+16))
if q&2==0{goto m
}
if q&4==0{goto n
}
o:am= *_i32(a,uint32(l0)+24)
Fn17985(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+20)
Fn17981(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+28)=e
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+24)=0
y=l0+32
h=0
p:z=y+h
A=l1+h
B=int32(*_u8(a,uint32(A)))
if B==0{goto q
}
*_u8(a,uint32(z))=uint8(B)
i=h+1
if 49!=i{h=i
goto p
}
C=y+i
D=l1+i
r:aq=0
*_u8(a,uint32(C))=uint8(aq)
ar=Fn37997(m,D)
a=m.M
j=k
c:m.G0=c- -64
return j
e:E= *_i32(a,uint32(l0)+4)
l=E
goto f
b:Fn17981(m,b)
a=m.M
as=m.ExcPending
if as==0{j=0
goto c
}
a:return 0
g:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9129927,396,9008915)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c))=l1
Fn17930(m,57,122,9071018,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
h:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9129927,402,9008915)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+16)=l1
Fn17930(m,57,174,8607290,d+-48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
i:o=0
goto j
k:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9129927,413,9008915)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p=0
Fn17930(m,57,183,p,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
l:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9129927,435,9008915)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+32)=l1
Fn17930(m,57,122,8825016,d+-32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
m:Z=int32(*_u8(a,uint32(l0)+32))
if Z==0{goto d
}
r=l0+32
aa=Fn18072(m,b,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9129927,442,9008915)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(c)+52)=r
*_i32(a,uint32(c)+48)=l1
Fn17930(m,57,174,8620675,d+-16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
d:Fn17981(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
j=k
goto c
n:ag= *_i32(a,uint32(b)+16)
if ag==0{goto s
}
t:ai= *_i32(a,uint32(l0)+88)
Fn17981(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+92)=e
*_i32(a,uint32(l0)+88)=b
s=l0+96
f=0
u:t=s+f
u=l1+f
v=int32(*_u8(a,uint32(u)))
if v==0{goto v
}
*_u8(a,uint32(t))=uint8(v)
g=f+1
if 49!=g{f=g
goto u
}
w=s+g
x=l1+g
w:ak=0
*_u8(a,uint32(w))=uint8(ak)
al=Fn37997(m,x)
a=m.M
goto o
s:ah= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=ah+1
goto t
v:w=t
x=u
goto w
q:C=z
D=A
goto r
}
func Fn22760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,g,C,D,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,E,b,c,F,G,H,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,e,x,y,z,f,W,A,X,Y,B int32
if l2!=0{goto a
}
b:return
a:d=0
c:g=int32(uint32(d)>>3)
C=int32(*_u8(a,uint32(l0+g)))
D=int32(*_u8(a,uint32(l4)))
h=int32(*_u8(a,uint32(l4)+1))
i=int32(*_u8(a,uint32(l4)+2))
j=int32(*_u8(a,uint32(l4)+3))
k=int32(*_u8(a,uint32(l4)+4))
l=int32(*_u8(a,uint32(l4)+5))
n=int32(*_u8(a,uint32(l4)+6))
o=int32(*_u8(a,uint32(l4)+7))
p=int32(*_u8(a,uint32(l4)+8))
q=int32(*_u8(a,uint32(l4)+9))
r=int32(*_u8(a,uint32(l4)+10))
s=int32(*_u8(a,uint32(l4)+11))
t=int32(*_u8(a,uint32(l4)+12))
u=int32(*_u8(a,uint32(l4)+13))
v=int32(*_u8(a,uint32(l4)+15))
w=int32(*_u8(a,uint32(l4)+14))
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
b=1
c=7
F=w<<(uint(b)%32)|int32(uint32(v)>>(uint(c)%32))
*_u8(a,uint32(l4)+14)=uint8(F)
G=u<<(uint(b)%32)|int32(uint32(w)>>(uint(c)%32))
*_u8(a,uint32(l4)+13)=uint8(G)
H=t<<(uint(b)%32)|int32(uint32(u)>>(uint(c)%32))
*_u8(a,uint32(l4)+12)=uint8(H)
I=s<<(uint(b)%32)|int32(uint32(t)>>(uint(c)%32))
*_u8(a,uint32(l4)+11)=uint8(I)
J=r<<(uint(b)%32)|int32(uint32(s)>>(uint(c)%32))
*_u8(a,uint32(l4)+10)=uint8(J)
K=q<<(uint(b)%32)|int32(uint32(r)>>(uint(c)%32))
*_u8(a,uint32(l4)+9)=uint8(K)
L=p<<(uint(b)%32)|int32(uint32(q)>>(uint(c)%32))
*_u8(a,uint32(l4)+8)=uint8(L)
N=o<<(uint(b)%32)|int32(uint32(p)>>(uint(c)%32))
*_u8(a,uint32(l4)+7)=uint8(N)
O=n<<(uint(b)%32)|int32(uint32(o)>>(uint(c)%32))
*_u8(a,uint32(l4)+6)=uint8(O)
P=l<<(uint(b)%32)|int32(uint32(n)>>(uint(c)%32))
*_u8(a,uint32(l4)+5)=uint8(P)
Q=k<<(uint(b)%32)|int32(uint32(l)>>(uint(c)%32))
*_u8(a,uint32(l4)+4)=uint8(Q)
R=j<<(uint(b)%32)|int32(uint32(k)>>(uint(c)%32))
*_u8(a,uint32(l4)+3)=uint8(R)
S=int32(uint32(j)>>(uint(c)%32))&b|i<<(uint(b)%32)
*_u8(a,uint32(l4)+2)=uint8(S)
T=int32(uint32(i)>>(uint(c)%32))&b|h<<(uint(b)%32)
*_u8(a,uint32(l4)+1)=uint8(T)
U=int32(*_u8(a,uint32(l4)))
V=D<<(uint(b)%32)|int32(uint32(h)>>(uint(c)%32))
*_u8(a,uint32(l4))=uint8(V)
e=d&c
x=C<<(uint(e)%32)<<24>>31& -128
y=U^x
if l5!=0{goto e
}
z=x
f:f=1
W=int32(uint32(z)>>7)&f|v<<(uint(f)%32)
*_u8(a,uint32(l4)+15)=uint8(W)
A=l1+g
X=int32(*_u8(a,uint32(A)))
Y=X&(int32(-129)>>(uint(e)%32))|int32(uint32(y&128)>>(uint(e)%32))
*_u8(a,uint32(A))=uint8(Y)
B=d+f
if l2!=B{d=B
goto c
}
goto b
d:return
e:z=y
goto f
}
func Fn22831(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,L,N,b,l,n,o,p,x,O,P,Q,q,y,z,e int32
var R,S,f,d,g,T,U,c,A,B,C,h,i,D,V,j int32
var W,X,E,Y,Z,aa,F,ab,ac,ad,G,ae,af,ag,r,s int32
var t,k,H,ah,ai,aj,u,I,v,w,ak int32
var al,am,J int64
K=m.G0
L=m.G4
if K-L<65536{goto e
}
N=m.G0
m.G0=N-32
b=l0+208
al= *_i64(a,uint32(b)+56)
if al!=0{w= -2
goto a
}
am= *_i64(a,uint32(b)+48)
J=am+base.I64_extend_i32_u(l2)
if 2305843009213693952<uint64(J){w= -1
goto a
}
*_i64(a,uint32(b)+48)=J
l= *_i32(a,uint32(b)+368)
if l==0{goto f
}
if l2==0{v=l
goto b
}
n=l1
o=l2
p=l
g:x=p+(b- -64)
O=int32(*_u8(a,uint32(x)))
P=int32(*_u8(a,uint32(n)))
Q=O^P
*_u8(a,uint32(x))=uint8(Q)
q=1
y=o-q
z=n+q
e=(p+q)&15
if e==0{goto h
}
if o!=1{n=z
o=y
p=e
goto g
}
h:if e!=0{v=e
goto b
}
R= *_i32(a,uint32(b)+360)
m.T0[R].(func(*base.Module,int32,int32))(m,b- -64,l0+304)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
f=y
d=z
i:g=f& -16
if g!=0{goto j
}
c=f
A=d
k:if c==0{goto d
}
B=c&3
C=0
if 4<=uint32(c){goto l
}
s=C
m:t=d+(s+g)
k=s+b- -64
H=B
n:ah=int32(*_u8(a,uint32(k)))
ai=int32(*_u8(a,uint32(t)))
aj=ah^ai
*_u8(a,uint32(k))=uint8(aj)
u=1
I=H-u
if I!=0{t=t+u
k=k+u
H=I
goto n
}
d:v=c
b: *_i32(a,uint32(b)+368)=v
w=0
a:ak=m.G0
m.G0=ak+32
return base.B2i32(w==0)
e:base.Wasm_trap_unreachable()
for{}
f:f=l2
d=l1
goto i
c:return 0
j:T= *_i32(a,uint32(b)+356)
m.T0[T].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,d,g)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
c=f&15
A=d+g
goto k
l:h=C
o:i=h+b
D=i- -64
V=int32(*_u8(a,uint32(D)))
j=h+A
W=int32(*_u8(a,uint32(j)))
X=V^W
*_u8(a,uint32(D))=uint8(X)
E=i+65
Y=int32(*_u8(a,uint32(E)))
Z=int32(*_u8(a,uint32(j+1)))
aa=Y^Z
*_u8(a,uint32(E))=uint8(aa)
F=i+66
ab=int32(*_u8(a,uint32(F)))
ac=int32(*_u8(a,uint32(j+2)))
ad=ab^ac
*_u8(a,uint32(F))=uint8(ad)
G=i+67
ae=int32(*_u8(a,uint32(G)))
af=int32(*_u8(a,uint32(j+3)))
ag=ae^af
*_u8(a,uint32(G))=uint8(ag)
r=h+4
if c&-4!=r{h=r
goto o
}
if B==0{goto d
}
s=r
goto m
}
func Fn22937(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,b,I,J,i,K,u,j,o,v,p,w,x,L,N,O int32
var P,Q,R,y,S,d,g,T,U,V,W,X,Y,z,Z,aa int32
var ab,ac,ad,ae,k,af,A,ag,B,l,ah,ai,aj,ak,q,C int32
var c,e,al,n,am,an,ao,f,r int32
var s,D,E,t,h,F,ap,G int64
H=m.G0
b=H-16
m.G0=b
I= *_i32(a,uint32(l0)+28)
J= *_i32(a,uint32(I)+4)
i= *_i32(a,uint32(J)+36)
if i<=0{goto g
}
K= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(K)+4)
j= *_i32(a,uint32(u)+36)
if i<j{goto h
}
o=j
i:v= *_i32(a,uint32(u))
s=base.I64_extend_i32_s(i)
D=s*base.I64_extend_i32_u(l1)
E=D-s
t=base.I64_extend_i32_s(j)
p=base.I32_wrap_i64(E)
h=E
j:w=0
*_i32(a,uint32(b)+12)=w
F=base.I64_div_s(h,t)
x=base.I32_wrap_i64(F)
L= *(*int32)(unsafe.Add(a,_consts[99]))
N= *_i32(a,uint32(l0)+8)
O= *_i32(a,uint32(N)+4)
P= *_i32(a,uint32(O)+36)
Q=base.I32_div_u_s(L,P)
if x==Q{f=w
goto c
}
R= *_i32(a,uint32(v)+220)
y=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,v,x+1,b+12,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if y!=0{c=y
goto b
}
d= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(d)+20)
T=int32(*_u8(a,uint32(d)+28))
if T&4==0{goto d
}
U= *_i32(a,uint32(g)+28)
V= *_i32(a,uint32(d)+24)
if uint32(U)<uint32(V){goto d
}
W= *_i32(a,uint32(g)+104)
if W==0{A=d
goto k
}
X=Fn22942(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=X
e:if k!=0{c=k
goto b
}
af= *_i32(a,uint32(b)+12)
A=af
k:ap=base.I64_rem_s(h,s)
ag= *_i32(a,uint32(A)+4)
B=ag-base.I32_wrap_i64(t*F)+p
if o!=0{goto l
}
m:l=0
ah= *_i32(a,uint32(b)+12)
ai= *_i32(a,uint32(ah)+8)
*_u8(a,uint32(ai))=uint8(l)
if l3!=0{c=l
goto b
}
if h!=0{c=l
goto b
}
aj= *_i32(a,uint32(l0)+28)
ak= *_i32(a,uint32(aj)+4)
q= *_i32(a,uint32(ak)+48)
C=8
*_i32(a,uint32(B+28))=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(C)%32))^base.I32_rotr(q,C)
c=l
b:e= *_i32(a,uint32(b)+12)
if e==0{f=c
goto c
}
al=int32(*_u8(a,uint32(e)+28))
if al&32!=0{goto n
}
Fn22906(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=c
c:if f!=0{r=f
goto f
}
G=h+t
if G<D{p=p+j
h=G
goto j
}
r=f
f:m.G0=b+16
return r
g:r=0
goto f
h:o=i
goto i
a:return 0
d:z= *_i32(a,uint32(g)+44)
if z!=0{c=z
goto b
}
Z= *_i32(a,uint32(g)+156)
aa= *_i32(a,uint32(g)+168)
if uint32(aa)<uint32(Z){goto o
}
ad=Fn22944(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k=ad
goto e
o:ab=Fn22943(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=ab
goto e
l:base.MemoryCopy(m,B,l2+base.I32_wrap_i64(ap),o)
goto m
n:n= *_i32(a,uint32(e)+20)
am= *_i32(a,uint32(n)+144)
*_i32(a,uint32(n)+144)=e
*_i32(a,uint32(e)+16)=am
an= *_i32(a,uint32(n)+128)
*_i32(a,uint32(n)+128)=an-1
f=c
goto c
}
func Fn23010(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,q,r,s,t,u,v,w,x,y,z,b,A,e,B,C int32
var D,f,g,h,i,E,c,F int32
var G,H,I,J,K,L,N,j,O,k,P,Q,l,R,S,n int64
var T,o,p int64
switch l1{case 0,11:r=1
*_u16(a,uint32(l2)+16)=uint16(r)
return
case 1:G=int64(*_i8(a,uint32(l0)))
s=4
*_u16(a,uint32(l2)+16)=uint16(s)
*_i64(a,uint32(l2))=G
return
case 2:t=int32(*_u8(a,uint32(l0)+1))
u=int32(*_i8(a,uint32(l0)))
v=4
*_u16(a,uint32(l2)+16)=uint16(v)
*_i64(a,uint32(l2))=base.I64_extend_i32_s(t|u<<8)
return
case 3:w=int32(*_u8(a,uint32(l0)+2))
x=int32(*_u8(a,uint32(l0)+1))
y=int32(*_i8(a,uint32(l0)))
z=4
*_u16(a,uint32(l2)+16)=uint16(z)
*_i64(a,uint32(l2))=base.I64_extend_i32_s(w|(x<<8|y<<16))
return
case 4:b= *_i32(a,uint32(l0))
A=4
*_u16(a,uint32(l2)+16)=uint16(A)
e=8
*_i64(a,uint32(l2))=base.I64_extend_i32_s(int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(b,e))
return
case 5:B=int32(*_u8(a,uint32(l0)+1))
C=int32(*_i8(a,uint32(l0)))
H=int64(*_u8(a,uint32(l0)+5))
I=int64(*_u8(a,uint32(l0)+4))
J=int64(*_u8(a,uint32(l0)+3))
K=int64(*_u8(a,uint32(l0)+2))
D=4
*_u16(a,uint32(l2)+16)=uint16(D)
*_i64(a,uint32(l2))=H|(J<<16|K<<24|I<<8)|base.I64_extend_i32_u(B|C<<8)<<32
return
case 6,7:L=int64(*_u8(a,uint32(l0)+7))
N=int64(*_u8(a,uint32(l0)+5))
j=16
O=int64(*_u8(a,uint32(l0)+4))
k=24
P=int64(*_u8(a,uint32(l0)+1))
Q=int64(*_u8(a,uint32(l0)))
l=P<<(uint(j)%64)|Q<<(uint(k)%64)
R=int64(*_u8(a,uint32(l0)+3))
S=int64(*_u8(a,uint32(l0)+2))
n=8
T=int64(*_u8(a,uint32(l0)+6))
o=L|(N<<(uint(j)%64)|O<<(uint(k)%64)|(l|(R|S<<(uint(n)%64)))<<32)|T<<(uint(n)%64)
if l1!=6{f=8
if o&4503599627370495!=0{g=1
}else{g=f
}
p=2146435072
if l&p!=p{h=f
}else{h=g
}
i=h
}else{i=4
}
*_u16(a,uint32(l2)+16)=uint16(i)
*_i64(a,uint32(l2))=o
return
case 8,9:E=4
*_u16(a,uint32(l2)+16)=uint16(E)
*_i64(a,uint32(l2))=base.I64_extend_i32_u(l1-8)
return
case 10:d=0
*_i32(a,uint32(l2)+12)=d
q=1025
*_u16(a,uint32(l2)+16)=uint16(q)
*_i32(a,uint32(l2))=d
return
default: *_i32(a,uint32(l2)+8)=l0
c=1
*_i32(a,uint32(l2)+12)=int32(uint32(l1-12)>>(uint(c)%32))
F=int32(*_u16(a,uint32(l1&c<<(uint(c)%32))+uint32(_consts[100])))
*_u16(a,uint32(l2)+16)=uint16(F)
return
}
}
func Fn23570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,F,G,H,h,I,J,t,f,K,u,v,j,L,N,O int32
var w,k,x,i,l,P,y,z,Q,R,e,S,n,T,U,o int32
var A,V,W,X,Y,d,p,Z,q,aa,B,C,ab,ac,ad,ae int32
var D,af,b int32
var ag,ah,ai,E,aj,ak,r,g int64
var s float64
_=X
c=0
F=m.G0
G=m.G4
if F-G<65536{goto j
}
H=m.G0
h=H-16
m.G0=h
if l0==0{b=c
goto a
}
I=int32(*_u8(a,uint32(l0)+5))
if I&8!=0{D=l0
goto e
}
J=int32(*_u8(a,uint32(l0)))
switch J-157{case 0:goto k
default:b=c
case 16:goto l
case 17:B=l0
goto f
}
a:m.G0=h+16
return b
j:base.Wasm_trap_unreachable()
for{}
e:af= *_i32(a,uint32(D)+8)
*_i32(a,uint32(l1))=af
b=1
goto a
f:C=0
*_i32(a,uint32(h)+12)=C
ab= *_i32(a,uint32(B)+12)
ac=Fn23570(m,ab,h+12,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{b=c
goto a
}
ae= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l1))=0-ae
b=1
goto a
k:if l2==0{b=c
goto a
}
j= *_i32(a,uint32(l2)+8)
if j==0{b=c
goto a
}
L= *_i32(a,uint32(l2))
N=int32(*_u8(a,uint32(L)+34))
if N&128!=0{b=c
goto a
}
O= *_i32(a,uint32(j)+220)
w=1
k=int32(*_i16(a,uint32(l0)+32))
if 31<k{goto m
}
x=w<<(uint(k-w)%32)
n: *_i32(a,uint32(j)+220)=O|x
i=0
l= *_i32(a,uint32(l2)+240)
if l==i{d=i
goto d
}
P= *_i32(a,uint32(l)+100)
y=P+k*40
z=y-24
Q=int32(*_u8(a,uint32(z)))
if Q&1!=0{d=i
goto d
}
R= *_i32(a,uint32(l))
e=Fn22928(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if e==0{d=i
goto d
}
n=y-40
T=int32(*_u8(a,uint32(e)+17))
if T&144!=0{goto o
}
p:o= *_i32(a,uint32(n)+16)
*_i32(a,uint32(e)+16)=o
ag= *_i64(a,uint32(n)+8)
*_i64(a,uint32(e)+8)=ag
ah= *_i64(a,uint32(n))
*_i64(a,uint32(e))=ah
A=o& -4097
*_u16(a,uint32(e)+16)=uint16(A)
if o&18==0{goto g
}
V=int32(*_u8(a,uint32(z)+1))
if V&32!=0{goto g
}
W=A|16384
*_u16(a,uint32(e)+16)=uint16(W)
X=Fn22989(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
g:d=e
d:if d==0{b=c
goto a
}
ai=int64(*_u16(a,uint32(d)+16))
if int64(1)<<(uint(ai)%64)&1347440720==0{q=c
goto h
}
E=0
p=int32(*_u16(a,uint32(d)+16))
if p&36!=0{goto q
}
if p&8!=0{goto r
}
if p&18==0{r=E
goto i
}
Z= *_i32(a,uint32(d)+8)
if Z==0{r=E
goto i
}
ak=Fn22864(m,d)
a=m.M
r=ak
i:g=r
c:if 2147483647<uint64(g){q=c
goto h
}
*_u32(a,uint32(l1))=uint32(g)
q=1
h:Fn22976(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
b=q
goto a
l:t= *_i32(a,uint32(l0)+12)
if t==0{b=c
goto a
}
f=t
s:K=int32(*_u8(a,uint32(f)+5))
if K&8!=0{D=f
goto e
}
u=int32(*_u8(a,uint32(f)))
if u!=173{goto t
}
v= *_i32(a,uint32(f)+12)
if v!=0{f=v
goto s
}
b=c
goto a
t:if u!=174{b=c
goto a
}
B=f
goto f
m:x= -2147483648
goto n
b:return 0
o:Fn22918(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto p
q:aj= *_i64(a,uint32(d))
g=aj
goto c
r:s= *_f64(a,uint32(d))
if base.F64_lt(s,float64(-9.223372036854775e+18))!=0{goto u
}
if base.F64_gt(s,float64(9.223372036854775e+18))!=0{goto v
}
g=base.I64_trunc_sat_f64_s(s)
goto c
u:g=int64(-9223372036854775807-1)
goto c
v:g=9223372036854775807
goto c
}
func Fn23640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var U,c,d,V,x,i,j,W,X,Y,Z,e,y,b,z,aa int32
var ab,k,A,f,l,ac,n,o,p,q,B,ad,C,D,ae,af int32
var E,ag,ah,F,g,G,H,h,r,I,J,ai,s,t,aj,ak int32
var K,al,am,an,u,ao,L,ap,aq,ar,v,as,N,at,au int32
var O,P,Q,R,w,av,S,T int64
var aw float64
_,_,_,_=X,am,ap,at
U=m.G0
c=U-32
m.G0=c
d= *_i32(a,uint32(l0)+8)
V=int32(*_u8(a,uint32(l1)+5))
if V&8!=0{goto h
}
b= *_i32(a,uint32(l1)+8)
z=c+16
O=0
aa=int32(*_u8(a,uint32(b)))
if aa!=48{goto c
}
ab=int32(*_u8(a,uint32(b)+1))
if ab|32!=120{goto c
}
k=1
i:A=1
f=k+A
l=int32(*_u8(a,uint32(b+k+A)))
if l==48{k=f
goto i
}
ac=int32(*_u8(a,uint32(l)+uint32(_consts[101])))
if ac&8==0{goto j
}
n=l
o=f
P=O
k:p=1
Q=base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(n<<(uint(p)%32)))>>7)&9+n)&15)|P<<4
q=o+p
B=int32(*_u8(a,uint32(b+o+p)))
ad=int32(*_u8(a,uint32(B)+uint32(_consts[101])))
if ad&8!=0{n=B
o=q
P=Q
goto k
}
C=q
R=Q
D=b+q
l: *_i64(a,uint32(z))=R
if 16<C-f{F=2
goto d
}
ae=int32(*_u8(a,uint32(D)))
g=base.B2i32(ae!=0)
m:if g==2{goto e
}
G=0
if base.B2i32(l2!=G)|base.B2i32(g!=3)==G{goto e
}
w= *_i64(a,uint32(c)+16)
if l2==0{goto f
}
if w!=int64(-9223372036854775807-1){goto f
}
e:if b==0{goto a
}
H=8432686
h=int32(*_u8(a,uint32(b)))
if h==0{s=h
t=H
goto g
}
if h==48{goto n
}
I=h
J=H
o:ai=int32(*_u8(a,uint32(I)+uint32(_consts[102])))
s=ai
t=J
g:aj=int32(*_u8(a,uint32(t)))
ak=int32(*_u8(a,uint32(aj)+uint32(_consts[102])))
if s!=ak{goto p
}
q: *_i32(a,uint32(c)+4)=l1
if l2!=0{goto r
}
K=9844351
s: *_i32(a,uint32(c))=K
Fn22913(m,l0,9198327,c)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
a:m.G0=c+32
return
h:x= *_i32(a,uint32(l1)+8)
if l2!=0{goto t
}
i=x
u:j= *_i32(a,uint32(d)+108)
W= *_i32(a,uint32(d)+112)
if W<=j{goto v
}
*_i32(a,uint32(d)+108)=j+1
Z= *_i32(a,uint32(d)+104)
e=Z+j*20
y=0
*_i32(a,uint32(e)+16)=y
*_i32(a,uint32(e)+12)=y
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=i
*_i32(a,uint32(e))=73
goto a
t:i=0-x
goto u
v:X=Fn23055(m,d,73,i,l3,0)
a=m.M
Y=m.ExcPending
if Y==0{goto a
}
b:return
f:ar= *_i32(a,uint32(d))
v=Fn22872(m,ar,8)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if v!=0{goto w
}
x:N=0
at=Fn23478(m,d,74,N,l3,N,v,-14)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
d:g=F
goto m
c:af=Fn38005(m,b,9363044)
a=m.M
E=af&1073741823
ag=int32(*_u8(a,uint32(b+E)))
ah=Fn23037(m,b,z,E+base.B2i32(ag!=0),1)
a=m.M
F=ah
goto d
j:C=f
R=O
D=b+f
goto l
p:am=Fn23116(m,b,c+24)
a=m.M
if l2!=0{goto y
}
z:an= *_i32(a,uint32(d))
u=Fn22872(m,an,8)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if u!=0{goto A
}
B:L=0
ap=Fn23478(m,d,154,L,l3,L,u,-13)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto a
n:r=int32(*_u8(a,uint32(b)+1))
if r==0{goto C
}
if r&223==88{goto q
}
I=r
J=8432687
goto o
C:s=0
t=8432687
goto g
r:K=9510599
goto s
y:aw= *_f64(a,uint32(c)+24)
*_f64(a,uint32(c)+24)=base.F64_neg(aw)
goto z
A:av= *_i64(a,uint32(c)+24)
*_i64(a,uint32(u))=av
goto B
w:if g==3{goto D
}
S=0-w
E:if l2!=0{goto F
}
T=w
G: *_i64(a,uint32(v))=T
goto x
D:S=int64(-9223372036854775807-1)
goto E
F:T=S
goto G
}
func Fn23786(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,H,b,c,t,u,I,J,K,L,d,i,v,N,l,w int32
var x,e,f,j,O,n,o,p,y,z,P,Q,R,A,S,q int32
var r,T,U,B,V,C,W,X,Y,D,k,s,E,Z,aa,F int32
var g,ab,ac,G,ad,ae,af int32
_=ae
h=0
H=m.G0
b=H-144
m.G0=b
c= *_i32(a,uint32(l2))
if c==h{d=h
goto c
}
t=int32(*_u16(a,uint32(c)+16))
u=514
if t&u!=u{goto f
}
I=int32(*_u8(a,uint32(c)+18))
if I!=1{goto f
}
J= *_i32(a,uint32(c)+8)
d=J
c:if d!=0{goto h
}
i=9844351
i:v=8626825
N= *_i32(a,uint32(l0))
l= *_i32(a,uint32(N)+20)
w= *_i32(a,uint32(l)+20)
if w<=0{g=v
goto a
}
x= *_i32(a,uint32(l)+16)
e=h
j:f=x+e<<4
j= *_i32(a,uint32(f)+4)
if j==0{goto d
}
O= *_i32(a,uint32(f))
n=i
o=O
k:p=int32(*_u8(a,uint32(o)))
y=int32(*_u8(a,uint32(n)))
if p==y{goto l
}
X=int32(*_u8(a,uint32(p)+uint32(_consts[102])))
Y=int32(*_u8(a,uint32(y)+uint32(_consts[102])))
if X!=Y{goto m
}
n:D=1
n=n+D
o=o+D
goto k
f:if t&1!=0{d=h
goto c
}
K=Fn22866(m,c,1)
a=m.M
L=m.ExcPending
if L==0{d=K
goto c
}
b:return
h:i=d
goto i
g:m.G0=b+144
return
a: *_i32(a,uint32(b))=i
ab=Fn22878(m,128,b+16,g,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
G=1
*_i32(a,uint32(l0)+20)=G
ad= *_i32(a,uint32(l0))
ae=Fn22917(m,ad,ab,-1,G,-1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto g
o:g=8617434
goto a
e:goto o
d:F=e+1
if F!=w{e=F
goto j
}
g=v
goto a
m:if e!=0{goto d
}
k=0
p:s=int32(*_u8(a,uint32(k)+uint32(_consts[103])))
E=int32(*_u8(a,uint32(i+k)))
if s==E{goto q
}
Z=int32(*_u8(a,uint32(s)+uint32(_consts[102])))
aa=int32(*_u8(a,uint32(E)+uint32(_consts[102])))
if Z!=aa{goto d
}
r:k=k+1
goto p
l:if p!=0{goto n
}
if uint32(e)<2{goto e
}
z=9067516
P=int32(*_u8(a,uint32(j)+8))
if P!=0{g=z
goto a
}
Q= *_i32(a,uint32(j)+16)
if Q!=0{g=z
goto a
}
R= *_i32(a,uint32(x)+28)
A= *_i32(a,uint32(R)+48)
if A!=0{goto s
}
t:Fn22973(m,j)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
C=0
*_i32(a,uint32(f)+12)=C
*_i32(a,uint32(f)+4)=C
Fn22951(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto g
s:S= *_i32(a,uint32(f)+12)
q=A
u:r= *_i32(a,uint32(q)+8)
T= *_i32(a,uint32(r)+24)
if S==T{goto v
}
w:B= *_i32(a,uint32(q))
if B!=0{q=B
goto u
}
goto t
v:U= *_i32(a,uint32(r)+20)
*_i32(a,uint32(r)+24)=U
goto w
q:if s!=0{goto r
}
goto e
goto e
}
func Fn23842(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,u,v,w,n,x,y,z,A,b,e,i,o,B,C,D int32
var E,c,g,F,G,p,H,I,J,d,j,h,K,q,L,f int32
var r,k,s,N,l,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z int64
_,_,_=C,S,U
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
w= *_i32(a,uint32(l2))
Z=int64(*_u16(a,uint32(w)+16))
if int64(1)<<(uint(Z)%64)&-6148914691236517206!=0{goto c
}
n= *_i32(a,uint32(l0)+8)
x=int32(*_i16(a,uint32(n)+16))
if 0<=x{goto h
}
A= *_i32(a,uint32(n)+8)
b=A
i:if b==0{goto c
}
e= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(e)+16))
o=514
if i&o==o{goto j
}
if i&1!=0{c=e
goto d
}
k:C=Fn22866(m,e,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l2))
c=E
d:g=int32(*_u16(a,uint32(c)+16))
if g&2==0{goto e
}
F=int32(*_u8(a,uint32(c)+18))
if F!=1{goto e
}
G= *_i32(a,uint32(c)+12)
d=G
b:j= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=j-1
h= *_i32(a,uint32(b)+32)
if h!=0{goto l
}
L= *_i32(a,uint32(b)+28)
f=L+d
f:r= *_i32(a,uint32(b)+16)
if r<=f{goto m
}
k=r-f
*_i32(a,uint32(b)+16)=k
if k!=0{goto n
}
o:N= *_i32(a,uint32(b)+16)
if N!=0{goto c
}
p: *_i32(a,uint32(b)+12)=0
l= *_i32(a,uint32(b)+32)
if l!=0{goto q
}
r: *_i32(a,uint32(b)+32)=0
c:Y=m.G0
m.G0=Y+32
return
g:base.Wasm_trap_unreachable()
for{}
h:y=Fn23012(m,l0,36)
a=m.M
z=m.ExcPending
if z==0{b=y
goto i
}
a:return
j:if i&1!=0{c=e
goto d
}
B=int32(*_u8(a,uint32(e)+18))
if B!=1{goto k
}
c=e
goto d
e:if g&16!=0{goto s
}
if g&1!=0{d=0
goto b
}
I=Fn22983(m,c,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
goto b
s:p= *_i32(a,uint32(c)+12)
if g&1024==0{d=p
goto b
}
H= *_i32(a,uint32(c))
d=H+p
goto b
l:if j<2{f=d
goto f
}
K= *_i32(a,uint32(h))
q=j<<2-8
if q!=0{goto t
}
u:f=d+K
goto f
t:base.MemoryCopy(m,h,h+4,q)
goto u
m: *_i32(a,uint32(b)+16)=0
goto p
n:s= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,s,f+s,k)
goto o
q:O= *(*int32)(unsafe.Add(a,_consts[104]))
if O!=0{goto v
}
w:W= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[W].(func(*base.Module,int32))(m,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto r
v:P= *(*int32)(unsafe.Add(a,_consts[106]))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=28166848
T= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=T-Q
U=28166884
V= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=V-1
goto w
}
func Fn24003(m*base.Module,l0 int32)int32{a:=m.M
var ak,h,c,al,x,am,an,ao,ap,y,aq,f,z,ar,as,at int32
var A,B,au,C,av,aw,D,E,F,ax,ay,az,G,i,H,I int32
var J,b,o,K,L,N,p,O,P,Q,d,q,R,S,T,r int32
var U,g,V,j,W,s,X,Y,t,k,Z,aa,ab,ac,ad,ae int32
var aA,af,e,aB,l,n,ag,ah,u,v,ai,w,aC,aj int32
var aD int64
ak=m.G0
h=ak-16
m.G0=h
c= *_i32(a,uint32(l0)+56)
al= *_i32(a,uint32(c))
x=Fn22901(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
switch x-100{case 0:goto g
case 1:w=3
goto c
default:aj=x
}
h:m.G0=h+16
return aj
c:aC= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aC|w
aj=0
goto h
g:an= *_i32(a,uint32(c))
aD=Fn22902(m,an,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i64(a,uint32(c)+8)=aD
ap= *_i32(a,uint32(c))
y=Fn23017(m,ap,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
f= *_i32(a,uint32(c))
if f!=0{goto i
}
as=Fn22979(m,24564760)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
i=as
j:H=78
if y<=0{w=H
goto c
}
I=0
J= *_i32(a,uint32(c)+20)
if 2<=J{goto k
}
v=i
ai=I
l: *_i32(a,uint32(c)+16)=v
*_i32(a,uint32(c+ai<<2)+24)=i+y-v
w=H
goto c
b:return 0
e:av=Fn22979(m,C)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
D= *_i32(a,uint32(f))
E= *_i32(a,uint32(f)+36)
if E==0{goto m
}
n:ay=Fn22912(m,D,E)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
G=ay
o: *_i32(a,uint32(f)+36)=G
i=av
goto j
f:A= *_i32(a,uint32(f))
B=25
*_i32(a,uint32(A)+64)=B
Fn22921(m,A,B)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
C=24564760
goto e
i:z= *_i32(a,uint32(f)+120)
if z==0{goto f
}
ar=int32(*_u16(a,uint32(f)+144))
if uint32(ar)<2{goto f
}
C=z+40
goto e
m:F=0
ax=int32(*_u8(a,uint32(D)+87))
if ax==F{G=F
goto o
}
goto n
k:b=i
o=c+24
K=I
L=0
p:N=int32(*_i8(a,uint32(b)))
p=N&255
if 0<=N{goto q
}
O=int32(*_i8(a,uint32(b)+1))
P=O&255
if 0<=O{goto r
}
Q=int32(*_i8(a,uint32(b)+2))
if 0<=Q{goto s
}
d=h+8
q=int32(*_i8(a,uint32(b)))
if 0<=q{goto t
}
R=255
S=q&R
T=int32(*_i8(a,uint32(b)+1))
r=T&R
if 0<=T{goto u
}
U=int32(*_i8(a,uint32(b)+2))
g=(U&127|S<<14)&2080895
if 0<=U{goto v
}
V=int32(*_i8(a,uint32(b)+3))
j=(r<<14|V&127)&2080895
if 0<=V{goto w
}
W=int32(*_u8(a,uint32(b)+4))
s=W|g<<14
X=base.I32_extend8_s(W)
if 0<=X{goto x
}
Y=int32(*_i8(a,uint32(b)+5))
t=Y&255|j<<14
k=j|g<<7
if 0<=Y{goto y
}
Z=int32(*_i8(a,uint32(b)+6))
aa=Z&255|s<<14
if 0<=Z{goto z
}
ac=int32(*_i8(a,uint32(b)+7))
ad=ac&255|t<<14
ae=aa&2080895
if 0<=ac{goto A
}
aA=int32(*_u8(a,uint32(b)+8))
af=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ad<<8&532709120|(aA|ae<<(uint(af)%32)))|base.I64_extend_i32_u(int32(uint32(X)>>3)&af|k<<4)<<32
e=9
a:aB= *_i32(a,uint32(h)+8)
l=e
n=aB&2147483647
d:ag=n+L
*_i32(a,uint32(o))=ag
ah=b+l
u=K+1
if u<J-1{b=ah
o=o+4
K=u
L=ag
goto p
}
v=ah
ai=u
goto l
q:l=1
n=p
goto d
r:l=2
n=p<<7&16256|P
goto d
s:l=3
n=P<<7&16256|p<<14&2080768|Q
goto d
t: *_i64(a,uint32(d))=base.I64_extend_i32_u(q)&255
e=1
goto a
u: *_i64(a,uint32(d))=base.I64_extend_i32_u(S<<7&16256|r)
e=2
goto a
v: *_i64(a,uint32(d))=base.I64_extend_i32_u(g|r<<7&16256)
e=3
goto a
w: *_i64(a,uint32(d))=base.I64_extend_i32_u(j|g<<7)
e=4
goto a
x: *_i64(a,uint32(d))=base.I64_extend_i32_u(s|j<<7)|base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
e=5
goto a
y: *_i64(a,uint32(d))=base.I64_extend_i32_u(t|s<<7&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
e=6
goto a
z:ab=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(aa&-266354561|t<<(uint(ab)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
e=ab
goto a
A: *_i64(a,uint32(d))=base.I64_extend_i32_u(ad&-266354561|ae<<7)|base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
e=8
goto a
}
func Fn24094(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var p,C,D,E,g,F,d,h,l,G,H,I,J,q,K,i int32
var r,s,L,N,O,P,Q,j,k,t,u,R,S,v,n,w int32
var T,U,c,x,V,W,b,X,y,z,Y,A,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,o,al,e,f,am,B int32
_,_=ae,ag
p=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
g=E-16
m.G0=g
F= *_i32(a,uint32(l0)+44)
if F==0{goto g
}
B=p
h:m.G0=g+16
return B
f:base.Wasm_trap_unreachable()
for{}
g:d=l0+52
h= *_i32(a,uint32(l0)+52)
if h==0{goto i
}
*_i32(a,uint32(d))=0
l=Fn23070(m,h,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d))=h
if l==0{goto c
}
*_i32(a,uint32(l0)+52)=0
H=Fn23062(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+44)
if J!=0{goto c
}
*_i32(a,uint32(l0)+44)=H
c:if l!=4{goto j
}
q=0
k:K= *_i32(a,uint32(d))
i=q
r=base.B2i32(K==0)
l:if i!=0{j=i
goto d
}
if r==0{j=i
goto d
}
s= *_i32(a,uint32(l0))
L= *_i32(a,uint32(s))
N= *_i32(a,uint32(s)+8)
O= *_i32(a,uint32(l0)+4)
P=Fn23039(m,L,N,O,8809557,l1,0,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=P
d:k=0
switch j{case 0:goto m
case 1:goto n
default:e=k
f=j
}
b: *_i32(a,uint32(l0)+44)=f
am= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=am+1
B=e
goto h
i:i=p
r=1
goto l
a:return 0
j:q=l
goto k
m:v=0
n= *_i32(a,uint32(d))
if n==v{c=v
goto e
}
w=0
T= *_i32(a,uint32(n)+16)
if T==w{c=w
goto e
}
U= *_i32(a,uint32(n))
c=U
e:x=7
V=Fn22857(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{e=k
f=x
goto b
}
b=Fn22859(m,base.I64_extend_i32_s(c)+36)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b==0{e=k
f=x
goto b
}
y=0
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b)+4)=c
z=b+16
*_i32(a,uint32(b))=z
Y= *_i32(a,uint32(d))
A=Fn23064(m,Y,z,c,y,15578)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if A!=0{goto o
}
ak= *_i32(a,uint32(b))
o=0
*_u8(a,uint32(ak+c))=uint8(o)
al= *_i32(a,uint32(b))
*_u8(a,uint32(al+c+1))=uint8(o)
e=b
f=o
goto b
n:t=267
*_i32(a,uint32(l0)+44)=t
u= *_i32(a,uint32(l0))
R= *_i32(a,uint32(u)+12)
*_i32(a,uint32(g)+8)=R
*_i64(a,uint32(g))=l1
Fn24032(m,u,9593092,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=k
f=t
goto b
o:aa= *(*int32)(unsafe.Add(a,_consts[104]))
if aa!=0{goto p
}
q:ai= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[ai].(func(*base.Module,int32))(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=0
f=A
goto b
p:ab= *(*int32)(unsafe.Add(a,_consts[106]))
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=28166848
af= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=af-ac
ag=28166884
ah= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=ah-1
goto q
}
func Fn24134(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,e,c,v,w,d,x,y,z,A,k,l,B,n,C,D int32
var E,F,G,H,I,J,K,L,N,o,O,P,f,Q,R,S int32
var p,T,U,g,V,W,X,Y,Z,aa,b,h,ab,q,ac,i int32
var ad,ae,af,ag,ah,j int32
var ai,r,s,aj,t int64
_,_,_=G,I,Z
u=m.G0
e=u-16
m.G0=e
if l2==1{goto c
}
c=l0+84
v= *_i32(a,uint32(l0)+84)
if v!=0{goto b
}
w= *_i32(a,uint32(l0))
ai= *_i64(a,uint32(w)+8)
*_i64(a,uint32(e))=ai
d=Fn22877(m,9545170,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+44)
if y==0{goto h
}
if d==0{goto b
}
i:C= *(*int32)(unsafe.Add(a,_consts[104]))
if C!=0{goto j
}
k:K= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[K].(func(*base.Module,int32))(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:N= *_i32(a,uint32(l0)+44)
if N!=0{goto c
}
o= *_i32(a,uint32(c))
O=Fn23021(m,o,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto d
}
r=base.I64_extend_i32_s(l1)
f= *_i32(a,uint32(o)+100)
Q=int32(*_u8(a,uint32(f)+17))
if Q&144!=0{goto l
}
S=4
*_u16(a,uint32(f)+16)=uint16(S)
*_i64(a,uint32(f))=r
d:p= *_i32(a,uint32(c))
T=Fn23021(m,p,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto e
}
s=base.I64_extend_i32_s(l2)
g= *_i32(a,uint32(p)+100)
V=int32(*_u8(a,uint32(g)+57))
if V&144!=0{goto m
}
X=4
*_u16(a,uint32(g)+56)=uint16(X)
*_i64(a,uint32(g)+40)=s
e:Y= *_i32(a,uint32(c))
Z=Fn22901(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b= *_i32(a,uint32(c))
if b==0{goto n
}
h= *_i32(a,uint32(b))
aj= *_i64(a,uint32(b)+136)
if 0<aj{goto o
}
p:q=Fn22911(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i=0
*_i32(a,uint32(b)+36)=i
ad=1
*_u8(a,uint32(b)+151)=uint8(ad)
t=0
*_i64(a,uint32(b)+40)=t
ae=65282
*_u16(a,uint32(b)+148)=uint16(ae)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=t
*_i32(a,uint32(b)+48)=i
if q==i{goto q
}
f:ag=Fn22912(m,h,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=ag
g: *_i32(a,uint32(l0)+44)=j
c:m.G0=e+16
return
a:return
h:if d==0{*_i32(a,uint32(l0)+44)=7
goto b
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z))
k=0
l=Fn22900(m,A,d,-1,133,k,c,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l==1{goto r
}
n=l
s: *_i32(a,uint32(l0)+44)=n
goto i
r:n=11
goto s
j:D= *(*int32)(unsafe.Add(a,_consts[106]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=J-1
goto k
l:Fn22916(m,f,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
m:Fn22916(m,g+40,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
n:j=0
goto g
o:Fn22910(m,h,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto p
q:af=int32(*_u8(a,uint32(h)+87))
if af==0{j=0
goto g
}
goto f
goto f
}
func Fn24166(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aT,k,aU,aV,aW,P,Q,b,R,aX,aY,d,z,S,T,U int32
var A,V,l,W,p,X,B,Y,Z,C,q,aa,ab,ac,ad,ae int32
var af,aZ,ag,e,r,D,ah,E,ai,aj,ak,f,g,F,al,am int32
var an,G,ao,n,ap,s,aq,H,ar,as,I,t,at,au,av,aw int32
var ax,ay,a0,az,h,a1,u,c,a2,aA,J,aB,aC,aD,i,K int32
var aE,aF,aG,L,aH,o,aI,v,aJ,N,aK,aL,O,w,aM,aN int32
var aO,aP,aQ,aR,a3,aS,j,a4,x,y,a5 int32
aT=m.G0
k=aT-16
m.G0=k
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(aU)+12)
aW= *_i32(a,uint32(aV)+68)
if aW!=2{goto h
}
c= *_i32(a,uint32(l1))
a2= *_i32(a,uint32(l1)+4)
if uint32(a2)<=uint32(c){goto i
}
aA=int32(*_i8(a,uint32(c)))
J=aA&255
if 0<=aA{x=J
y=1
goto d
}
aB=int32(*_i8(a,uint32(c)+1))
aC=aB&255
if 0<=aB{goto j
}
aD=int32(*_i8(a,uint32(c)+2))
if 0<=aD{goto k
}
i=k+8
K=int32(*_i8(a,uint32(c)))
if 0<=K{goto l
}
aE=255
aF=K&aE
aG=int32(*_i8(a,uint32(c)+1))
L=aG&aE
if 0<=aG{goto m
}
aH=int32(*_i8(a,uint32(c)+2))
o=(aH&127|aF<<14)&2080895
if 0<=aH{goto n
}
aI=int32(*_i8(a,uint32(c)+3))
v=(L<<14|aI&127)&2080895
if 0<=aI{goto o
}
aJ=int32(*_u8(a,uint32(c)+4))
N=aJ|o<<14
aK=base.I32_extend8_s(aJ)
if 0<=aK{goto p
}
aL=int32(*_i8(a,uint32(c)+5))
O=aL&255|v<<14
w=v|o<<7
if 0<=aL{goto q
}
aM=int32(*_i8(a,uint32(c)+6))
aN=aM&255|N<<14
if 0<=aM{goto r
}
aP=int32(*_i8(a,uint32(c)+7))
aQ=aP&255|O<<14
aR=aN&2080895
if 0<=aP{goto s
}
a3=int32(*_u8(a,uint32(c)+8))
aS=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(aQ<<8&532709120|(a3|aR<<(uint(aS)%32)))|base.I64_extend_i32_u(int32(uint32(aK)>>3)&aS|w<<4)<<32
j=9
a:a4= *_i32(a,uint32(k)+8)
x=a4&2147483647
y=j
d: *_i32(a,uint32(l1))=c+y
a5= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=x+a5-2
e:m.G0=k+16
return
h:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(l1)+4)
if uint32(P)<uint32(Q){goto t
}
u: *_i32(a,uint32(l2))= -1
goto e
v:ah=int32(*_i8(a,uint32(b)+1))
E=ah&255
if 0<=ah{goto w
}
ai=int32(*_i8(a,uint32(b)+2))
aj=ai&255
if 0<=ai{goto x
}
ak=int32(*_i8(a,uint32(b)+3))
if 0<=ak{goto y
}
f=b+1
g=k+8
F=int32(*_i8(a,uint32(f)))
if 0<=F{goto z
}
al=255
am=F&al
an=int32(*_i8(a,uint32(f)+1))
G=an&al
if 0<=an{goto A
}
ao=int32(*_i8(a,uint32(f)+2))
n=(ao&127|am<<14)&2080895
if 0<=ao{goto B
}
ap=int32(*_i8(a,uint32(f)+3))
s=(G<<14|ap&127)&2080895
if 0<=ap{goto C
}
aq=int32(*_u8(a,uint32(f)+4))
H=aq|n<<14
ar=base.I32_extend8_s(aq)
if 0<=ar{goto D
}
as=int32(*_i8(a,uint32(f)+5))
I=as&255|s<<14
t=s|n<<7
if 0<=as{goto E
}
at=int32(*_i8(a,uint32(f)+6))
au=at&255|H<<14
if 0<=at{goto F
}
aw=int32(*_i8(a,uint32(f)+7))
ax=aw&255|I<<14
ay=au&2080895
if 0<=aw{goto G
}
a0=int32(*_u8(a,uint32(f)+8))
az=15
*_i64(a,uint32(g))=base.I64_extend_i32_u(ax<<8&532709120|(a0|ay<<(uint(az)%32)))|base.I64_extend_i32_u(int32(uint32(ar)>>3)&az|t<<4)<<32
h=9
b:a1= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l2))=a1&2147483647
u=h
f: *_i32(a,uint32(l1))=b+u+1
goto e
t:b=P
H:R=int32(*_i8(a,uint32(b)))
if R==1{goto v
}
if 0<=R{r=1
goto g
}
aX=int32(*_i8(a,uint32(b)+1))
if 0<=aX{r=2
goto g
}
aY=int32(*_i8(a,uint32(b)+2))
if 0<=aY{r=3
goto g
}
d=k+8
z=int32(*_i8(a,uint32(b)))
if 0<=z{goto I
}
S=255
T=z&S
U=int32(*_i8(a,uint32(b)+1))
A=U&S
if 0<=U{goto J
}
V=int32(*_i8(a,uint32(b)+2))
l=(V&127|T<<14)&2080895
if 0<=V{goto K
}
W=int32(*_i8(a,uint32(b)+3))
p=(A<<14|W&127)&2080895
if 0<=W{goto L
}
X=int32(*_u8(a,uint32(b)+4))
B=X|l<<14
Y=base.I32_extend8_s(X)
if 0<=Y{goto M
}
Z=int32(*_i8(a,uint32(b)+5))
C=Z&255|p<<14
q=p|l<<7
if 0<=Z{goto N
}
aa=int32(*_i8(a,uint32(b)+6))
ab=aa&255|B<<14
if 0<=aa{goto O
}
ad=int32(*_i8(a,uint32(b)+7))
ae=ad&255|C<<14
af=ab&2080895
if 0<=ad{goto P
}
aZ=int32(*_u8(a,uint32(b)+8))
ag=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ae<<8&532709120|(aZ|af<<(uint(ag)%32)))|base.I64_extend_i32_u(int32(uint32(Y)>>3)&ag|q<<4)<<32
e=9
c:r=e
g:D=r+b
*_i32(a,uint32(l1))=D
if uint32(D)<uint32(Q){b=D
goto H
}
goto u
I: *_i64(a,uint32(d))=base.I64_extend_i32_u(z)&255
e=1
goto c
J: *_i64(a,uint32(d))=base.I64_extend_i32_u(T<<7&16256|A)
e=2
goto c
K: *_i64(a,uint32(d))=base.I64_extend_i32_u(l|A<<7&16256)
e=3
goto c
L: *_i64(a,uint32(d))=base.I64_extend_i32_u(p|l<<7)
e=4
goto c
M: *_i64(a,uint32(d))=base.I64_extend_i32_u(B|p<<7)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
e=5
goto c
N: *_i64(a,uint32(d))=base.I64_extend_i32_u(C|B<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
e=6
goto c
O:ac=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ab&-266354561|C<<(uint(ac)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
e=ac
goto c
P: *_i64(a,uint32(d))=base.I64_extend_i32_u(ae&-266354561|af<<7)|base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
e=8
goto c
w: *_i32(a,uint32(l2))=E
u=1
goto f
x: *_i32(a,uint32(l2))=E<<7&16256|aj
u=2
goto f
y: *_i32(a,uint32(l2))=aj<<7&16256|E<<14&2080768|ak
u=3
goto f
z: *_i64(a,uint32(g))=base.I64_extend_i32_u(F)&255
h=1
goto b
A: *_i64(a,uint32(g))=base.I64_extend_i32_u(am<<7&16256|G)
h=2
goto b
B: *_i64(a,uint32(g))=base.I64_extend_i32_u(n|G<<7&16256)
h=3
goto b
C: *_i64(a,uint32(g))=base.I64_extend_i32_u(s|n<<7)
h=4
goto b
D: *_i64(a,uint32(g))=base.I64_extend_i32_u(H|s<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
h=5
goto b
E: *_i64(a,uint32(g))=base.I64_extend_i32_u(I|H<<7&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
h=6
goto b
F:av=7
*_i64(a,uint32(g))=base.I64_extend_i32_u(au&-266354561|I<<(uint(av)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
h=av
goto b
G: *_i64(a,uint32(g))=base.I64_extend_i32_u(ax&-266354561|ay<<7)|base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
h=8
goto b
i: *_i32(a,uint32(l2))= -1
goto e
j:x=J<<7&16256|aC
y=2
goto d
k:x=aC<<7&16256|J<<14&2080768|aD
y=3
goto d
l: *_i64(a,uint32(i))=base.I64_extend_i32_u(K)&255
j=1
goto a
m: *_i64(a,uint32(i))=base.I64_extend_i32_u(aF<<7&16256|L)
j=2
goto a
n: *_i64(a,uint32(i))=base.I64_extend_i32_u(o|L<<7&16256)
j=3
goto a
o: *_i64(a,uint32(i))=base.I64_extend_i32_u(v|o<<7)
j=4
goto a
p: *_i64(a,uint32(i))=base.I64_extend_i32_u(N|v<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
j=5
goto a
q: *_i64(a,uint32(i))=base.I64_extend_i32_u(O|N<<7&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
j=6
goto a
r:aO=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(aN&-266354561|O<<(uint(aO)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
j=aO
goto a
s: *_i64(a,uint32(i))=base.I64_extend_i32_u(aQ&-266354561|aR<<7)|base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
j=8
goto a
}
func Fn24413(m*base.Module,l0 int32){a:=m.M
var J,c,w,K,b,L,x,N,O,P,Q,R,k,y,d,S int32
var T,U,z,V,W,X,Y,Z,l,A,B,aa,ab,ac,s,C int32
var ad,ae,af,t,D,ag,ah,ai,aj int32
var f,n,g,ak,al,am,u,o,E,an,h,e,ao,ap,aq,v int64
var p,q,F,G,r,i,H,I,j int64
J=m.G0
c=J-32
m.G0=c
w= *_i32(a,uint32(l0))
if w==0{goto f
}
K= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(K)+144)
if b==0{goto b
}
L=int32(*_u8(a,uint32(b)+1075))
if L&64==0{goto b
}
x= *_i32(a,uint32(b)+2064)
if x!=0{goto k
}
P= *(*int32)(unsafe.Add(a,_consts[109]))
if P<=0{goto b
}
l:Q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c)+16)=Q
Fn24494(m,b,8563079,c+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:f=0
k=w
m:y= *_i32(a,uint32(k)+12)
d= *_i32(a,uint32(k)+4)
Fn24753(m,b,d,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn24409(m,b,d,c+31)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto c
}
U=int32(*_u8(a,uint32(b)+1075))
if U&64==0{goto c
}
z= *_i32(a,uint32(b)+2064)
if z!=0{goto n
}
X= *(*int32)(unsafe.Add(a,_consts[109]))
if X<=0{goto c
}
o:Y=int32(*_u8(a,uint32(c)+31))
*_i32(a,uint32(c))=Y
Fn24494(m,b,9093335,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c:l= *_i32(a,uint32(b)+16)
if l==0{goto d
}
A= *_i32(a,uint32(l)+444)
if A==0{goto d
}
B=A-1
*_i32(a,uint32(l)+444)=B
if B!=0{goto d
}
*_i32(a,uint32(l)+8)=0
d: *_i32(a,uint32(b)+16)=0
aa=int32(*_u8(a,uint32(c)+31))
if aa==1{goto p
}
n=0
g= *_i64(a,uint32(d)+256)
if g==n{i=n
goto q
}
if g<=0{h=g
e=n
goto g
}
ak= *_i64(a,uint32(d)+224)
if ak==0{h=g
e=n
goto g
}
s=b+1096
Fn25425(m,s)
a=m.M
C=d+224
al= *_i64(a,uint32(s))
am= *_i64(a,uint32(C))
u=al-am
if 9223372036854774<u{goto r
}
if u< -9223372036854774{goto s
}
ad= *_i32(a,uint32(s)+8)
ae= *_i32(a,uint32(C)+8)
af=base.I32_div_s(ad-ae,int32(1000))
o=base.I64_extend_i32_s(af)+u*1000
h:if g==o{goto t
}
E=g-o
u:an= *_i64(a,uint32(d)+256)
h=an
e=E
g:if h==0{r=e
goto e
}
if h<=0{r=e
goto e
}
ao= *_i64(a,uint32(d)+240)
if ao==0{r=e
goto e
}
t=b+1096
Fn25425(m,t)
a=m.M
D=d+240
ap= *_i64(a,uint32(t))
aq= *_i64(a,uint32(D))
v=ap-aq
if 9223372036854774<v{goto v
}
if v< -9223372036854774{goto w
}
ag= *_i32(a,uint32(t)+8)
ah= *_i32(a,uint32(D)+8)
ai=base.I32_div_s(ag-ah,int32(1000))
p=base.I64_extend_i32_s(ai)+v*1000
i:if h==p{goto x
}
q=h-p
y:if q<e{goto z
}
F=e
A:if e==0{goto B
}
G=F
C:r=G
e:i=r
q:if i==0{j=f
goto j
}
if i<f{goto D
}
H=f
E:if f==0{goto F
}
I=H
G:j=I
j:if y!=0{f=j
k=y
goto m
}
if j==0{goto f
}
Fn24766(m,b,j,11)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f:m.G0=c+32
return
k:N= *_i32(a,uint32(x)+4)
if N<=0{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[109]))
if 0<O{goto l
}
goto b
a:return
n:V= *_i32(a,uint32(z)+4)
if V<=0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[109]))
if 0<W{goto o
}
goto c
p:Fn24677(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn24410(m,b,d,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=f
goto j
r:o=9223372036854775807
goto h
s:o=int64(-9223372036854775807-1)
goto h
t:E= -1
goto u
v:p=9223372036854775807
goto i
w:p=int64(-9223372036854775807-1)
goto i
x:q= -1
goto y
z:F=q
goto A
B:G=q
goto C
D:H=i
goto E
F:I=i
goto G
}
func Fn24431(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,b,c,G,n,H,I,J,s,h,t,K,L,u,N,O int32
var P,Q,v,R,w,S,o,i,x,j,T,k,U,y,z,f int32
var V,W,X,Y,A,p,g,Z,aa,ab,B,C,q,ac,D,ad int32
var ae,af,r,E,ag,ah,d,e,ai,aj,l int32
_,_,_=O,ae,ah
F=m.G0
b=F-240
m.G0=b
*_i32(a,uint32(l3))=0
c=Fn37934(m,l1,8437053)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l2))=c
if c==0{goto g
}
n=0
H= *_i32(a,uint32(c)+68)
if H<n{goto h
}
J=Fn37920(m,c)
a=m.M
s= *_i32(a,uint32(c)+56)
if J==0{h=s
goto e
}
Fn37921(m,c)
a=m.M
h=s
e:if h<0{goto i
}
t=h
j:K=Fn14066(m,t,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{l=n
goto c
}
u= *_i32(a,uint32(b)+56)
if u&61440!=32768{l=n
goto c
}
N= *_i32(a,uint32(l2))
O=Fn37923(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+60)
v=0
R=Fn14085(m)
a=m.M
*_i32(a,uint32(l2))=v
w=Fn24956(m,l0,b+176,41)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if w!=0{d=w
e=v
goto b
}
o=b+224
*_i32(a,uint32(o)+12)=8000000
*_i32(a,uint32(o)+8)=0
*_i64(a,uint32(o))=0
i=0
x=Fn37997(m,l1)
a=m.M
if x==i{f=i
goto d
}
j=x
k:T=int32(*_u8(a,uint32(j+(l1-1))))
if T==47{goto l
}
z=j-1
if z!=0{j=z
goto k
}
f=i
d:V=Fn25394(m,b+224,l1,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto m
}
n:d=27
e=0
b:ai= *(*int32)(unsafe.Add(a,_consts[110]))
m.T0[ai].(func(*base.Module,int32))(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=d
c:m.G0=b+240
return l
a:return 0
g:d=23
e=0
goto b
h:I= *_i32(a,uint32(c)+56)
h=I
goto e
i: *(*int32)(unsafe.Add(a,_consts[42]))=8
t= -1
goto j
l:k=j
o:U=int32(*_u8(a,uint32(k+(l1-1))))
if U!=47{goto p
}
y=k-1
if y!=0{k=y
goto o
}
f=i
goto d
p:f=k
goto d
f:A=27
p= *_i32(a,uint32(b+224))
if p==0{goto q
}
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+20)=b+176
g=Fn24729(m,8690543,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[110]))
m.T0[aa].(func(*base.Module,int32))(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if g==0{d=A
e=0
goto b
}
B=384
if Q!=R{goto r
}
C=u|B
s: *_i32(a,uint32(b))=C
q=Fn14064(m,g,268455936,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if q!= -1{goto t
}
u:d=23
e=g
goto b
m:if f==0{goto f
}
X=Fn25394(m,b+224,9440401,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto f
}
goto n
q:d=A
e=0
goto b
r:C=B
goto s
t:D=Fn37915(m,q,8437053)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l2))=D
if D!=0{goto v
}
ae=Fn14042(m,q)
a=m.M
af=m.G0
r=af-16
m.G0=r
E=Fn14097(m,g,r+12,28254700,28254704,1)
a=m.M
if E== -1{goto w
}
ag= *(*int32)(unsafe.Add(a,_consts[111]))
ah=Fn37760(m,E,ag)
a=m.M
x:m.G0=r+16
goto u
v: *_i32(a,uint32(l3))=g
l=0
goto c
w: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto x
}
func Fn25773(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,r,F,e,G,H,I,f,g,s,J,c,K,h,L int32
var N,O,t,i,u,j,v,b,k,P,w,x,Q,d,l,y int32
var R,n,o,p,z,q,A,S,T,B,C int32
D= *_i32(a,uint32(l0)+576)
switch D{case 0:goto f
case 1:goto g
case 2:goto h
default:B= -31
}
i:return B
a:C=2
*_i32(a,uint32(l0)+576)=C
return C
j: *_i32(a,uint32(l0)+576)=1
return 2
b:k= *_i32(a,uint32(l1)+4)
if uint32(b)<=uint32(k){goto k
}
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+16)
if w==x{goto a
}
Q= *_i32(a,uint32(l1))
d=k
l=w
y=Q
l:R=int32(*_u8(a,uint32(l)))
n=l+1
*_i32(a,uint32(l1)+8)=n
o=d+8
*_i32(a,uint32(l1)+4)=o
p=int32(int64(R<<(uint(d)%32))|int64(y))
*_i32(a,uint32(l1))=p
if uint32(b)<=uint32(o){goto c
}
if x!=n{d=o
l=n
y=p
goto l
}
goto a
d:if 3<=uint32(c){goto m
}
h= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(l1)+16)
if h==L{goto j
}
N=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(l1)+8)=h+1
O= *_i32(a,uint32(l1))
t=c|8
i=int32(int64(O)|int64(N<<(uint(c)%32)))
n:u=3
*_i32(a,uint32(l1))=int32(uint32(i)>>(uint(u)%32))
*_i32(a,uint32(l1)+4)=t-u
j=i&7
if j==0{goto o
}
*_i32(a,uint32(l2))=j
b=j
goto b
g:J= *_i32(a,uint32(l1)+4)
c=J
goto d
f:r= *_i32(a,uint32(l1)+4)
if r!=0{goto p
}
e= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(l1)+16)
if e==G{goto q
}
H=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(l1)+8)=e+1
I= *_i32(a,uint32(l1))
f=7
g=H|I
r: *_i32(a,uint32(l1)+4)=f
s=1
*_i32(a,uint32(l1))=int32(uint32(g)>>(uint(s)%32))
if g&s!=0{c=f
goto d
}
*_i32(a,uint32(l2))=0
return 1
h:E= *_i32(a,uint32(l2))
b=E
goto b
p:F= *_i32(a,uint32(l1))
f=r-1
g=F
goto r
q:return 2
m:K= *_i32(a,uint32(l1))
t=c
i=K
goto n
o:v=1
*_i32(a,uint32(l2))=v
*_i32(a,uint32(l0)+576)=0
return v
e: *_i32(a,uint32(l1))=int32(uint32(q)>>(uint(b)%32))
*_i32(a,uint32(l1)+4)=z-b
A=1
S= *_i32(a,uint32(b<<2)+uint32(_consts[112]))
T= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=int32(int64(S&q)+int64(A<<(uint(T)%32)))
*_i32(a,uint32(l0)+576)=0
B=A
goto i
k:P= *_i32(a,uint32(l1))
z=k
q=P
goto e
c:z=d+8
q=p
goto e
goto c
}
func Fn27179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,s,k,t,aA,u,aB,I,l,J,K,aC,L,v,N,w int32
var O,P,Q,R,x,aD,S,y,T,z,U,V,W,X,Y,n int32
var Z,aa,ab,aE,ac,A,ad,B,ae,af,ag,ah,f,d,h,ai int32
var aj,C,ak,al,am,o,an,i,ao,ap,aq,ar,c,aF,p,as int32
var at,b,aG,au,av,q,D,r,aw,ax,aH,aI,ay,j,az,E int32
var F,G,e,aJ,aK,H int32
g=l0+468
s=int32(*_u8(a,uint32(l1)+4053))
k= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l1))
aA= *_i32(a,uint32(l0)+216)
u= *_i32(a,uint32(aA)+80)
aB=int32(*_u8(a,uint32(l1)+4052))
if aB==1{goto f
}
n=255
if s&1==0{ai=n
aj=n
goto g
}
Z=n
aa=n
h:ab=k-1
aE= *_i32(a,uint32(g)+12)
ac= *_i32(a,uint32(g)+16)
A=8
ad=base.B2i32(t<aE)
i:if ad&1!=0{goto j
}
f=Z
d=aa
h=A&255
k:if d!=255{goto l
}
ai=f
aj=h
g:C=ai
ak=255
al=aj
am=0
m:o=C
an=ak
i=al
ao=am
ap=C
n:if o==255{goto o
}
if i==255{c=o
goto b
}
if an==ap{goto p
}
ar=i
q:c=ar
b:if l3!=0{H=c
goto c
}
aF= *_i32(a,uint32(l1)+uint32(_consts[113]))
p=aF+ao*18
as=p+12508
at=8
b=Fn27039(m,l2+at,as,at)
a=m.M
aG=int32(*_u8(a,uint32(l2)+32))
if aG!=0{goto r
}
s:ay= *_i32(a,uint32(l0)+uint32(_consts[114]))
j=ay+1
if c==0{G=b
goto d
}
if j-1<=c{e=j+(b^ -1)
goto a
}
az=c<<1
if az<j{goto t
}
if b<=(j+(c^-1))<<1{goto u
}
G=j+(b^ -1)
d:e=G
a:if base.B2i32(0<=e)&base.B2i32(e<=ay)!=0{H=e
goto c
}
aJ= *_i32(a,uint32(l1)+uint32(_consts[115]))
Fn26098(m,aJ,7,8600145,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto v
}
H=e
c:return H
l:if f!=d{goto e
}
if d!=h{goto e
}
o=f
an=d
i=d
ao=2
ap=d
goto n
f:I=1
l=t-I
J=255
if s&I!=0{goto w
}
x=J
x:aD= *_i32(a,uint32(g)+12)
S= *_i32(a,uint32(g)+16)
y=8
T=base.B2i32(l<aD)
y:if T&1!=0{goto z
}
Y=y&255
if s&1!=0{Z=Y
aa=x
goto h
}
f=Y
d=x
h=J
goto k
w:K=k-1
aC= *_i32(a,uint32(g)+12)
L= *_i32(a,uint32(g)+16)
v=8
N=base.B2i32(l<aC)
A:if N&1==0{x=v&255
goto x
}
w=v
O=base.B2i32(K<L)
B:if O&1==0{v=w
N=0
goto A
}
P=w&255
Q=int32(*_u8(a,uint32(u+L*l+K)))
if uint32(P)<uint32(Q){goto C
}
R=Q
D:w=R
O=0
goto B
C:R=P
goto D
z:z=y
U=base.B2i32(k<S)
E:if U&1==0{y=z
T=0
goto y
}
V=z&255
W=int32(*_u8(a,uint32(u+S*l+k)))
if uint32(V)<uint32(W){goto F
}
X=W
G:z=X
U=0
goto E
F:X=V
goto G
j:B=A
ae=base.B2i32(ab<ac)
H:if ae&1==0{A=B
ad=0
goto i
}
af=B&255
ag=int32(*_u8(a,uint32(u+ac*t+ab)))
if uint32(af)<uint32(ag){goto I
}
ah=ag
J:B=ah
ae=0
goto H
I:ah=af
goto J
e:C=f
ak=d
al=h
am=base.B2i32(d==h)|base.B2i32(f==h)|base.B2i32(f==d)
goto m
o:if i!=255{goto K
}
aq=0
L:c=aq
goto b
K:aq=i
goto L
p:ar=o
goto q
r:au=int32(*_u16(a,uint32(p)+uint32(_consts[116])))
av=int32(uint32(au)>>4)+5
q=as
D=0
M:r=int32(*_u16(a,uint32(q)))
if D<base.I32_extend8_s(b){goto N
}
aw=r-int32(uint32(r)>>(uint(av)%32))
O: *_u16(a,uint32(q))=uint16(aw)
ax=D+1
if 7!=ax{q=q+2
D=ax
goto M
}
aH=int32(*_u16(a,uint32(p)+uint32(_consts[116])))
aI=aH+base.B2i32(uint32(au)<32)
*_u16(a,uint32(p)+uint32(_consts[116]))=uint16(aI)
goto s
N:aw=r+(32768-r)>>(uint(av)%32)
goto O
t:if az<b{G=b
goto d
}
E=1
if b&E!=0{e=(b+E)>>(uint(E)%32)+c
goto a
}
e=c-b>>1
goto a
u:F=1
if b&F!=0{e=(b+F)>>(uint(F)%32)+c
goto a
}
e=c-b>>1
goto a
v:return 0
}
func Fn29152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,O,P,g,b,u,v,w,x,y,z,A,B,C,h,f int32
var Q,R,D,E,S,c,F,e,i,j,k,l,n,o,T,U int32
var G,V,W,p,q,X,Y,Z,aa,r,ab,ac,ad,ae,af,ag int32
var H,ah,I,J,s,K,L,ai,t,aj int32
var N,ak int64
d=0
O=m.G0
P=m.G4
if O-P<65536{goto e
}
g=m.G0
b=(g-14368)& -32
m.G0=b
u=g
v=d
w= -1
x=d
y=d
z=d
A=d
B=d
C=d
f:if w!=1{goto g
}
c=u
F=v
e=x
i=y
j=z
k=A
l=B
n=C
h:if F!=0{goto i
}
*_i32(a,uint32(l0)+220)=1
N=0
*_i64(a,uint32(b)+24)=N
*_i64(a,uint32(b)+16)=N
j:aa=int32(*_u8(a,uint32(c)+uint32(_consts[117])))
if aa!=0{goto a
}
r= *_i32(a,uint32(e)+uint32(_consts[118]))
ab= *_i32(a,uint32(c)+uint32(_consts[119]))
if ab<=r{goto a
}
*_i32(a,uint32(e)+uint32(_consts[118]))=r+n
ac= *_i32(a,uint32(e)+uint32(_consts[120]))
*_i32(a,uint32(e)+uint32(_consts[120]))=ac+1
ad= *_i32(a,uint32(j))
ae= *_i32(a,uint32(ad)+uint32(_consts[121]))
Fn27439(m,c,i,l,r,b+12320,b+8224,b+4128,b+32,b+24,b+16,ae)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *_i32(a,uint32(e)+uint32(_consts[120]))
*_i32(a,uint32(e)+uint32(_consts[120]))=ag-1
goto j
e:base.Wasm_trap_unreachable()
for{}
g:h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(h)+uint32(_consts[122]))=l0+12
f= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(f))
R=int32(*_u8(a,uint32(f)+uint32(_consts[123])))
D=l0+224
E=b+12
if E!=0{*_i32(a,uint32(D)+4)=1
*_i32(a,uint32(D))=E
S=int32(*_u8(a,uint32(R)+uint32(_consts[124])))
c=f
F=0
e=Q
i=h
j=l0+4
k=f+590520
l=h+224
n=S
goto h
}
base.Wasm_trap_unreachable()
for{}
b:ah=int32(m.ExcTag)
ak=int64(m.ExcVals[0])
m.ExcPending=0
if ah==0{goto k
}
m.ExcPending=1
l:return 0
c:m.G0=g
return H
i:o=0
*_i32(a,uint32(l0)+220)=o
T= *_i32(a,uint32(c))
U= *_i32(a,uint32(c)+uint32(_consts[125]))
G=base.I32_div_s(U+8,int32(16))
V=int32(*_u8(a,uint32(k)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[124])))
p=o
q=o
m:X= *_i32(a,uint32(c)+uint32(_consts[119]))
if X<=p{H=d
goto c
}
Y= *_i32(a,uint32(c)+uint32(_consts[126]))
m.T0[Y].(func(*base.Module,int32,int32,int32,int32))(m,T+80392,q,G-1,G)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
p=p+W
q=q+1
goto m
n: *_i32(a,uint32(l0)+220)=0
H=1
goto c
a:goto n
k:I=int32(ak)
m.G0=b
J= *_i32(a,uint32(I+4))
s= *_i32(a,uint32(I))
K=b+12
L= *_i32(a,uint32(s)+4)
if L==0{goto d
}
if K==0{goto d
}
ai= *_i32(a,uint32(s))
if ai==K{goto o
}
t=0
p:if t==0{goto q
}
u=c
v=J
w=t
x=e
y=i
z=j
A=k
B=l
C=n
goto f
d:base.Wasm_trap_unreachable()
for{}
o:t=L
goto p
q:Fn14365(m,s,J)
a=m.M
aj=m.ExcPending
if aj!=0{goto l
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var E,F,G,e,f,g,h,H,i,j,k,l,I,n,o,J int32
var p,K,L,N,O,P,q,Q,R,r,S,s,t,u,v,w int32
var x,y,z,A,B,C,D,b,c,d,T int32
E=m.G0
F=m.G4
if E-F<65536{goto b
}
G=m.G0
m.G0=G-32
e=l0+224
f=l6*1336
g=int32(*_u8(a,uint32(l2)+uint32(_consts[127])))
h= *_i32(a,uint32(l0)+uint32(_consts[128]))
if h<0{goto c
}
i=g
d:j=i>>2
k=int32(*_u8(a,uint32(l2)+uint32(_consts[129])))
l= *_i32(a,uint32(l0)+uint32(_consts[130]))
if l<0{goto e
}
n=k
f:if j<=l3{goto a
}
o=n>>2
if o<=l4{goto a
}
J= *_i32(a,uint32(l0)+uint32(_consts[131]))
p= *_i32(a,uint32(J))
if l6==0{goto g
}
h:P=int32(*_u8(a,uint32(p)))
q=l0+f+240
Q= *_i32(a,uint32(q)+4)
R= *_i32(a,uint32(q)+8)
r=int32(*_u8(a,uint32(P<<2+24791040+Q<<1+R)))
S=int32(*_u8(a,uint32(l7)+12))
if S==0{goto i
}
Fn29117(m,l6,l5,l3,l4,r&255,l1,l7)
a=m.M
j:T=m.G0
m.G0=T+32
return
b:base.Wasm_trap_unreachable()
for{}
c:H= *_i32(a,uint32(e+f+24))
i=h>>(uint(H+3)%32)+g
goto d
e:I= *_i32(a,uint32(e+l6*1336+20))
n=l>>(uint(I+3)%32)+k
goto f
a:goto j
i:Fn29120(m,l6,l5,l3,l4,r&255,l1,l7)
a=m.M
goto a
k:s=l1<<2
t= *_i32(a,uint32(s)+uint32(_consts[132]))
u=o-l4
if t<u{goto l
}
v=u
m:w= *_i32(a,uint32(s)+uint32(_consts[133]))
x=j-l3
if w<x{goto n
}
y=x
o:z=int32(*_u8(a,uint32(l1)+uint32(_consts[134])))
A=z<<2
B= *_i32(a,uint32(A)+uint32(_consts[133]))
C= *_i32(a,uint32(A)+uint32(_consts[132]))
D=l5
b=0
p:if y<=b{goto a
}
c=D
d=0
q:if v<=d{goto r
}
Fn29700(m,l0,z,l2,l3+b,l4+d,c,0,l7)
a=m.M
c=c+B*C
d=d+C
goto q
g:K=int32(*_u8(a,uint32(l2)+uint32(_consts[135])))
L=int32(*_u8(a,uint32(l2)+uint32(_consts[136])))
N=int32(*_u8(a,uint32(l2)+uint32(_consts[137])))
O=int32(*_u8(a,uint32(int32(int64(p+l4>>(uint(K)%32))+int64(l3>>(uint(L)%32)<<(uint(N)%32)))+134)))
if l1!=O{goto k
}
goto h
l:v=t
goto m
n:y=w
goto o
r:D=c
b=b+B
goto p
}
func Fn29904(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b int64
c=int32(*_u8(a,uint32(l0+479)))
d=int32(*_u8(a,uint32(l0+447)))
e=int32(*_u8(a,uint32(l0+415)))
f=int32(*_u8(a,uint32(l0+383)))
g=int32(*_u8(a,uint32(l0+351)))
h=int32(*_u8(a,uint32(l0+319)))
i=int32(*_u8(a,uint32(l0+287)))
j=int32(*_u8(a,uint32(l0+255)))
k=int32(*_u8(a,uint32(l0+223)))
l=int32(*_u8(a,uint32(l0+191)))
n=int32(*_u8(a,uint32(l0+159)))
o=int32(*_u8(a,uint32(l0+127)))
p=int32(*_u8(a,uint32(l0+95)))
q=int32(*_u8(a,uint32(l0+63)))
r=int32(*_u8(a,uint32(l0-1)))
s=int32(*_u8(a,uint32(l0+31)))
b=base.I64_extend_i32_u(int32(uint32((c+(d+(e+(f+(g+(h+(i+(j+(k+(l+(n+(o+(p+(q+(r+s))))))))))))))+8)&65520)>>4))*72340172838076673
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0+40))=b
*_i64(a,uint32(l0+32))=b
*_i64(a,uint32(l0- -64))=b
*_i64(a,uint32(l0+72))=b
*_i64(a,uint32(l0+96))=b
*_i64(a,uint32(l0+104))=b
*_i64(a,uint32(l0+128))=b
*_i64(a,uint32(l0+136))=b
*_i64(a,uint32(l0+160))=b
*_i64(a,uint32(l0+168))=b
*_i64(a,uint32(l0+192))=b
*_i64(a,uint32(l0+200))=b
*_i64(a,uint32(l0+224))=b
*_i64(a,uint32(l0+232))=b
*_i64(a,uint32(l0+264))=b
*_i64(a,uint32(l0+256))=b
*_i64(a,uint32(l0+296))=b
*_i64(a,uint32(l0+288))=b
*_i64(a,uint32(l0+328))=b
*_i64(a,uint32(l0+320))=b
*_i64(a,uint32(l0+360))=b
*_i64(a,uint32(l0+352))=b
*_i64(a,uint32(l0+392))=b
*_i64(a,uint32(l0+384))=b
*_i64(a,uint32(l0+424))=b
*_i64(a,uint32(l0+416))=b
*_i64(a,uint32(l0+456))=b
*_i64(a,uint32(l0+448))=b
*_i64(a,uint32(l0+488))=b
*_i64(a,uint32(l0+480))=b
return
}
func Fn30348(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,k,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,d,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,e int32
var as,at,f,g,c,au int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+332)
k= *_i32(a,uint32(b)+32)
switch k{case 0:goto f
case 1:goto g
case 2:goto d
default:}
e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=48
as= *_i32(a,uint32(e))
m.T0[as].(func(*base.Module,int32))(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:f= *_i32(a,uint32(b)+36)
g= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+16)=base.B2i32(f==g-1)
c= *_i32(a,uint32(l0)+8)
if c!=0{goto h
}
i:au=m.G0
m.G0=au+32
return
e:base.Wasm_trap_unreachable()
for{}
d:ac= *_i32(a,uint32(l0)+184)
if ac==0{goto j
}
k:af= *_i32(a,uint32(l0)+364)
ag= *_i32(a,uint32(af))
m.T0[ag].(func(*base.Module,int32,int32))(m,l0,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+344)
aj= *_i32(a,uint32(ai))
m.T0[aj].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+44)
if al==0{goto l
}
m:ap= *_i32(a,uint32(l0)+348)
aq= *_i32(a,uint32(ap)+8)
m.T0[aq].(func(*base.Module,int32))(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto b
g:Fn30349(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn30350(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+316)
if Q!=0{goto c
}
R= *_i32(a,uint32(l0)+324)
if R==0{goto c
}
S= *_i32(a,uint32(l0)+180)
if S!=0{goto c
}
T= *_i32(a,uint32(l0)+332)
U= *_i32(a,uint32(T)+20)
if U==0{goto n
}
c:V= *_i32(a,uint32(l0)+364)
W= *_i32(a,uint32(V))
m.T0[W].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+344)
Z= *_i32(a,uint32(Y))
m.T0[Z].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto b
f:Fn30349(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn30350(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+176)
if o==0{goto o
}
p:y= *_i32(a,uint32(l0)+360)
z= *_i32(a,uint32(y))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+184)
C= *_i32(a,uint32(l0)+364)
D= *_i32(a,uint32(C))
m.T0[D].(func(*base.Module,int32,int32))(m,l0,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+40)
if 1<F{goto q
}
d=0
r:G= *_i32(a,uint32(l0)+344)
H= *_i32(a,uint32(G))
m.T0[H].(func(*base.Module,int32,int32))(m,l0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+336)
K= *_i32(a,uint32(J))
m.T0[K].(func(*base.Module,int32,int32))(m,l0,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+184)
if N!=0{goto s
}
*_i32(a,uint32(b)+12)=1
goto b
a:return
o:p= *_i32(a,uint32(l0)+352)
q= *_i32(a,uint32(p))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+356)
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+340)
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32,int32))(m,l0,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto p
q:d=3
goto r
s: *_i32(a,uint32(b)+12)=0
goto b
n: *_i32(a,uint32(b)+32)=2
ab= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=ab+1
goto d
j:Fn30349(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn30350(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto k
l:am= *_i32(a,uint32(l0)+348)
an= *_i32(a,uint32(am)+4)
m.T0[an].(func(*base.Module,int32))(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto m
h: *_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+12)=f
goto i
}
func Fn31938(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,B,C,D,b,E,p,F,q,r,k,c,G,s,H,t int32
var I,J,K,L,N,e,O,u,v,w,h,x,P,Q,R,f int32
var S,T,U,V,y,W,z,i,X,Y,Z,A,aa,l,ab,ac int32
var ad,n,ae,af,ag,ah,ai,aj,o,ak,al,g,am,an,ao,ap int32
var aq,ar,j int32
_,_,_,_,_=ac,ak,am,ao,aq
d=0
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
b=D-320
m.G0=b
E= *_i32(a,uint32(l0)+112)
if E==0{j=d
goto c
}
p= *_i32(a,uint32(l2)+4)
if p<0{j=d
goto c
}
F= *_i32(a,uint32(l1)+8)
q=int32(*_i16(a,uint32(l1)+4))
if q<0{goto g
}
r=q>>5
h:if r<=p{j=d
goto c
}
*_i32(a,uint32(b)+316)=0
*_i32(a,uint32(b)+312)=25895776
k=b+316
c=Fn32853(m,b+104)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s= *_i32(a,uint32(l2)+4)
H= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(H)+996)
if t!=0{f=t
goto d
}
I= *_i32(a,uint32(l0)+112)
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+156)
L=m.T0[K].(func(*base.Module,int32)int32)(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=Fn32846(m,I+8,L,1,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if e==0{goto i
}
w= *_i32(a,uint32(l0)+112)
h= *_i32(a,uint32(w)+996)
if h!=0{goto j
}
x=e
k: *_i32(a,uint32(w)+996)=x
if h==0{goto l
}
P= *_i32(a,uint32(e))
Q= *_i32(a,uint32(P)+4)
m.T0[Q].(func(*base.Module,int32))(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=h
d:S= *_i32(a,uint32(b)+316)
if 0<S{g=d
goto b
}
Fn32850(m,f,l1,s,c,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+316)
if 0<U{g=d
goto b
}
V= *_i32(a,uint32(c)+68)
y=0
W= *_i32(a,uint32(c)+64)
z= *_i32(a,uint32(c)+64)
if base.B2i32(V&256==y)&base.B2i32(y<W)!=0{goto m
}
*_i32(a,uint32(l2)+8)=z+s
g=d
b:am=Fn35521(m,c+136)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn35521(m,c+72)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn32393(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=g
c:m.G0=b+320
return j
f:base.Wasm_trap_unreachable()
for{}
g:r=F
goto h
a:return 0
i:u= *_i32(a,uint32(l0)+112)
v= *_i32(a,uint32(u)+996)
*_i32(a,uint32(u)+996)=v
*_i32(a,uint32(b)+316)=7
f=v
goto d
j:x=h
goto k
l:f=e
goto d
m: *_i32(a,uint32(l2)+4)=z
i=Fn32037(m,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(f)+4)
Fn32857(m,c,i,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A=Fn34278(m,112)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A==0{goto n
}
*_i32(a,uint32(b)+4)=c+200
n=Fn31822(m,A,i,b+4,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=af
ag= *_i32(a,uint32(b)+316)
if ag<=0{o=n
goto e
}
ah= *_i32(a,uint32(n))
ai= *_i32(a,uint32(ah)+4)
m.T0[ai].(func(*base.Module,int32))(m,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
o=0
e:ak=Fn32044(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g=o
goto b
n:l=0
ab= *_i32(a,uint32(b)+316)
if l<ab{o=l
goto e
}
*_i32(a,uint32(b)+316)=7
ac=Fn32044(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=l
goto b
}
func Fn32220(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,d,au,e,b,f,av int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if 4294966995<=uint32(l1-1601){goto d
}
at= *_i32(a,uint32(l2))
if 0<at{b=c
goto a
}
d=11
au=base.I32_rem_s(l1*d+14,int32(30))
if au<d{goto e
}
e=354
f:b=e
a:f=b
g:av=m.G0
m.G0=av+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+164)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l2))
if 0<o{b=c
goto a
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+164)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l2))
if 0<t{b=c
goto a
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+164)
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,2,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(l2))
if 0<y{b=c
goto a
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+164)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,3,l2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l2))
if 0<D{b=c
goto a
}
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+164)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,4,l2)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l2))
if 0<I{b=c
goto a
}
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+164)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,5,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *_i32(a,uint32(l2))
if 0<O{b=c
goto a
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+164)
R=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,6,l2)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T= *_i32(a,uint32(l2))
if 0<T{b=c
goto a
}
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+164)
W=m.T0[V].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,7,l2)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(l2))
if 0<Y{b=c
goto a
}
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+164)
ab=m.T0[aa].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,8,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(l2))
if 0<ad{b=c
goto a
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+164)
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,9,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(l2))
if 0<ai{b=c
goto a
}
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj)+164)
al=m.T0[ak].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,10,l2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
an= *_i32(a,uint32(l2))
if 0<an{b=c
goto a
}
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+164)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,11,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(l2))
if 0<as{b=c
goto a
}
f=aq+(al+(ag+(ab+(W+(R+(L+(G+(B+(w+(l+r))))))))))
goto g
b:return 0
e:e=355
goto f
}
func Fn33162(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,h,B,C,ah,ai,o,aj,d,p,e,f,q,r,D int32
var ak,al,E,F,G,am,an,b,ao,H,I,ap,aq,x,J,K int32
var g,L,y,i,s,j,t,N,O,ar,as,P,at,au,c,av int32
var Q,R,aw,ax,z,S,T,A,U,V,ay,u,W,X,v,Y int32
var Z,aa,w,ab,ac,ad,ae,af,k int32
var ag int64
l=0
n= -1
h= *_i32(a,uint32(l0)+52)
if h==l{k=n
goto a
}
B= *_i32(a,uint32(l1)+16)
if B&12!=0{goto f
}
o=3071
g:aj= *_i32(a,uint32(l1)+24)
if aj!=0{goto h
}
V=1
i:ay=int32(*_u8(a,uint32(h)))
u=0
j:W=l2+u
X=u+(h+ay<<1)
v=int32(*_u16(a,uint32(X)))
if uint32(o)<uint32(v){goto k
}
Y=0
l:if 4095<uint32(v){goto m
}
Z=Y
n: *_u16(a,uint32(W))=uint16(Z)
aa=2
w=int32(*_u16(a,uint32(X+aa)))
if uint32(o)<uint32(w){goto o
}
ab=0
p:if 4095<uint32(w){goto q
}
ac=ab
r: *_u16(a,uint32(W+aa))=uint16(ac)
ad=u+4
if ad!=768{u=ad
goto j
}
ae= *_i32(a,uint32(l1)+16)
af=0
if V&base.B2i32(ae&2==af)==af{goto s
}
t:k=ae|o<<16
a:return k
f:C=int32(uint32(B)>>4)&7+1
ah=int32(*_u8(a,uint32(h)))
if uint32(ah)<=uint32(C){k=n
goto a
}
ai=int32(*_u16(a,uint32(h+C<<1)))
o=ai
goto g
h:d=4096
p=0
e=l
f=l
q=l
u:r=0
if d<r{b=r
goto b
}
D= *_i32(a,uint32(l0)+60)
if d<D{goto v
}
if d&2147483640!=4096{b=r
goto b
}
al= *_i32(a,uint32(l0)+64)
E=1
F=al+D<<(uint(E)%32)+d<<(uint(E)%32)+ -8192
w:G=int32(*_u16(a,uint32(F)))
if G==0{b=r
goto b
}
am= *_i32(a,uint32(l0)+68)
an=int32(*_u16(a,uint32(am+G<<1)))
b=an<<16
b:ao= *_i32(a,uint32(l1)+24)
H=int32(*_u8(a,uint32(ao+int32(uint32(b)>>24))))
I=0
if base.B2i32(2<=uint32(b))&base.B2i32(H==I)==I{goto x
}
ap= *_i32(a,uint32(l1)+28)
if uint32(b)<uint32(ap){goto y
}
K=b
z:g=K
A:if d==4100{goto B
}
if g==0{i=p
s=e
j=f
t=q
goto c
}
if uint32(g)<uint32(e){k=n
goto a
}
if p==0{y=f
goto d
}
if f!=0{y=f
goto d
}
if e==q{goto C
}
L=0
D:y=L
d:i=p
s=g
j=y
t=q
c:N=d+1
if N!=4104{d=N
p=i
e=s
f=j
q=t
goto u
}
O=0
ar= *_i32(a,uint32(l0)+60)
if 25<ar{goto E
}
c=O
e:av= *_i32(a,uint32(l1)+24)
Q=int32(*_u8(a,uint32(av+int32(uint32(c)>>24))))
R=0
if base.B2i32(2<=uint32(c))&base.B2i32(Q==R)==R{goto F
}
aw= *_i32(a,uint32(l1)+28)
if uint32(c)<uint32(aw){goto G
}
T=c
H:A=T
I:if uint32(A)<uint32(s){k=n
goto a
}
if j!=0{goto J
}
U=A
K:V=base.B2i32(uint32(i)<uint32(U))&base.B2i32(uint32(t)<uint32(i))
goto i
v:ak= *_i32(a,uint32(l0)+64)
F=ak+d<<1
goto w
x:g=b&16777215|H<<24
goto A
y:aq= *_i32(a,uint32(l1)+32)
x=aq
L:J= *_i32(a,uint32(x))
if uint32(J)<=uint32(b|65535){x=x+4
goto L
}
K=J<<24+b
goto z
B:i=g
s=e
j=f
t=e
goto c
C:L=g
goto D
M:P=int32(*_u16(a,uint32(as+50)))
if P==0{c=O
goto e
}
at= *_i32(a,uint32(l0)+68)
au=int32(*_u16(a,uint32(at+P<<1)))
c=au<<16
goto e
E:as= *_i32(a,uint32(l0)+64)
goto M
F:A=c&16777215|Q<<24
goto I
G:ax= *_i32(a,uint32(l1)+32)
z=ax
N:S= *_i32(a,uint32(z))
if uint32(S)<=uint32(c|65535){z=z+4
goto N
}
T=S<<24+c
goto H
J:U=j
goto K
k:Y=v&4088
goto l
m:Z=v&64512
goto n
o:ab=w&4088
goto p
q:ac=w&64512
goto r
s: *_i32(a,uint32(l2+112))=0
ag=0
*_i64(a,uint32(l2+104))=ag
*_i64(a,uint32(l2+96))=ag
goto t
}
func Fn33297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,N,b,O,P,f,Q,t,l,R,u,v,S,g,d,n int32
var h,T,U,w,i,V,W,e,o,X,Y,Z,x,y,z,A int32
var aa,ab,j,k,B,ac,ad,p,C,D,E,q,F,G,H,ae int32
var af,ag,ah,ai,aj,ak,al int32
var I,J int64
var c,K,r,L float64
_,_,_,_,_,_=X,aa,ac,ae,ai,ak
s=0
N=m.G0
b=N-304
m.G0=b
O= *_i32(a,uint32(l0)+112)
if O==s{goto e
}
P= *_i32(a,uint32(l3)+4)
f=Fn35517(m,b+240,l1,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
I= -4294967296
*_i64(a,uint32(b)+232)=I
t=25935596
*_i32(a,uint32(b)+228)=t
*_i64(a,uint32(b)+220)=I
*_i32(a,uint32(b)+216)=t
l=Fn32037(m,b+120)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u= *_i32(a,uint32(l0)+112)
v= *_i32(a,uint32(u))
if v==0{goto f
}
g=v
d=s
n=u+4
h= -1
g:T=int32(*_u8(a,uint32(g)+121))
if T==0{j=d
k=h
goto c
}
U=int32(*_u8(a,uint32(g)+122))
if U==0{j=d
k=h
goto c
}
*_i64(a,uint32(b)+112)= -4294967296
*_i32(a,uint32(b)+108)=25935596
w=0
i=Fn32037(m,b+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn32972(m,g,f,b+108,float64(1.7592186044416e+13),w,w,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e= *_i32(a,uint32(b)+112)
if d<e{goto h
}
z=d
A=h
i:aa=Fn32044(m,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
j=z
k=A
c:B= *_i32(a,uint32(n))
if B!=0{g=B
d=j
n=n+4
h=k
goto g
}
p=j
C=k
j:D= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=p+D
if 0<p{H= -1
goto k
}
E=D
q=C
l:F=0
if F<q{goto m
}
G=F
n:H=G+E
k: *_i32(a,uint32(l3)+8)=H
ae=Fn32041(m,l2,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l2)+24)
if ag!=1{goto b
}
c= *_f64(a,uint32(l2)+8)
if 9218868437227405312<uint64(base.I64_reinterpret_f64(c)&9223372036854775807){goto b
}
J=base.I64_reinterpret_f64(c)
if 9218868437227405312<uint64(J&9223372036854775807){r=math.Float64frombits(uint64(0x7ff8000000000000))
goto d
}
K=math.Float64frombits(uint64(0x7ff0000000000000))
if base.F64_eq(base.F64_abs(c),K)!=0{r=K
goto d
}
if J<0{goto o
}
r=base.F64_floor(c)
d:L=r
p:if base.F64_le(c,float64(2.147483647e+09))==0{goto b
}
if base.F64_ge(c,float64(-2.147483648e+09))==0{goto b
}
if base.F64_ne(c,L)!=0{goto b
}
Fn32051(m,l2,base.I32_trunc_sat_f64_s(c))
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:ai=Fn32044(m,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn35521(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
q:m.G0=b+304
return
e: *_i32(a,uint32(l3)+8)=0
goto q
a:return
f:S= *_i32(a,uint32(l3)+4)
E=S
q= -1
goto l
r:ac=Fn32044(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
p=e
C=o
goto j
h:o= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+224)=o
*_i32(a,uint32(b)+220)=e
X=Fn32041(m,l,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(f)+8)
x=int32(*_i16(a,uint32(f)+4))
if x<0{goto s
}
y=x>>5
t:if e==y{goto r
}
z=e
A=o
goto i
s:y=Z
goto t
m:G=q
goto n
o:L=base.F64_ceil(c)
goto p
}
func Fn33324(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Y,Z,aa,e,s,E,ab,ac,ad,h,ae,af,i,t,j,u int32
var ag,ah,ai,b,F,v,G,aj,ak,al,c,H,am,an,ao,d int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,I,az,w,J,K,L int32
var x,y,aA,aB,aC,k,N,f,l,O,z,aD,aE,aF,n,g int32
var o,aG,aH,P,Q,p,q,R,aI,aJ,aK,aL,aM,aN,A int32
var B,r,S,T,U,V,W,aO,C,X,D float64
Y=m.G0
Z=m.G4
if Y-Z<65536{goto k
}
aa=m.G0
e=aa-16
m.G0=e
s= *_i32(a,uint32(l0)+80)
if s==0{goto a
}
E=0
ab= *_i32(a,uint32(s)+4)
if ab<=E{h=E
goto l
}
ac= *_i32(a,uint32(s)+12)
ad= *_i32(a,uint32(ac+0))
h=ad
l:B= *_f64(a,uint32(h))
if base.F64_gt(B,l1)==0{goto m
}
n:ae= *_i32(a,uint32(h)+12)
af= *_i32(a,uint32(h)+8)
P=ae
X=B
Q=af
o:p=P
q=Q
D=X
R=1
p:aI= *_i32(a,uint32(q)+68)
aJ= *_i32(a,uint32(p)+68)
if aI!=aJ{goto d
}
aK= *_i32(a,uint32(q)+72)
aL= *_i32(a,uint32(p)+72)
if aK!=aL{goto d
}
if R==0{goto a
}
aM=Fn33324(m,l0,D,0,l3,l4,l5)
a=m.M
aN=m.ExcPending
if aN!=0{goto c
}
A=aM
e:m.G0=e+16
return A
k:base.Wasm_trap_unreachable()
for{}
a:A=0
goto e
f:i=0
t= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(t)+4)
u=j-1
if u<i{b=i
goto g
}
ag= *_i32(a,uint32(t)+4)
if ag<=u{b=i
goto g
}
ah= *_i32(a,uint32(t)+12)
ai= *_i32(a,uint32(ah+u<<2))
b=ai
g:r= *_f64(a,uint32(b))
if base.F64_eq(r,l1)!=0{goto q
}
F=i
r:if F!=0{o=b
C=r
goto h
}
if base.F64_ge(l1,r)!=0{goto s
}
if j<3{o=b
C=r
goto h
}
L= *_i32(a,uint32(l0)+80)
x=j-2
y=0
if x<y{k=y
goto i
}
aA= *_i32(a,uint32(L)+4)
if aA<=x{k=y
goto i
}
aB= *_i32(a,uint32(L)+12)
aC= *_i32(a,uint32(aB+x<<2))
k=aC
i:V= *_f64(a,uint32(k))
if base.F64_lt(V,l1)!=0{g=b
goto b
}
N=base.B2i32(l2==0)
if N&base.F64_eq(l1,V)!=0{g=b
goto b
}
f=j-3
l=k
t:if f+1<2{g=l
goto b
}
O= *_i32(a,uint32(l0)+80)
z=0
if f<z{n=z
goto j
}
aD= *_i32(a,uint32(O)+4)
if aD<=f{n=z
goto j
}
aE= *_i32(a,uint32(O)+12)
aF= *_i32(a,uint32(aE+f<<2))
n=aF
j:W= *_f64(a,uint32(n))
if base.F64_lt(W,l1)!=0{g=l
goto b
}
if N&base.F64_eq(l1,W)==0{f=f-1
l=n
goto t
}
g=l
b:aO= *_f64(a,uint32(g))
o=g
C=aO
h:aG= *_i32(a,uint32(o)+12)
aH= *_i32(a,uint32(o)+8)
P=aG
X=C
Q=aH
goto o
m:if l2==0{goto f
}
if base.F64_ne(l1,B)!=0{goto f
}
goto n
q:F=l2
goto r
s:v= *_i32(a,uint32(l0)+76)
if v==0{goto a
}
G=0
aj= *_i32(a,uint32(v)+4)
if aj<=G{c=G
goto u
}
ak= *_i32(a,uint32(v)+12)
al= *_i32(a,uint32(ak+0))
c=al
u:H= *_i32(a,uint32(l0)+76)
am= *_i32(a,uint32(H)+4)
if am<=1{d=0
goto v
}
an= *_i32(a,uint32(H)+12)
ao= *_i32(a,uint32(an+4))
d=ao
v:ap= *_i32(a,uint32(d)+68)
aq= *_i32(a,uint32(d)+72)
ar= *_i32(a,uint32(c))
as= *_i32(a,uint32(ar)+36)
at=m.T0[as].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,c,l1,ap,aq,l2,e+8)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
av= *_i32(a,uint32(c)+68)
aw= *_i32(a,uint32(c)+72)
ax= *_i32(a,uint32(d))
ay= *_i32(a,uint32(ax)+36)
I=m.T0[ay].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,d,l1,av,aw,l2,e)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if at|I==0{goto a
}
S= *_f64(a,uint32(e)+8)
T= *_f64(a,uint32(e))
w=base.B2i32(I==0)|base.F64_lt(S,T)
if w!=0{goto w
}
J=d
x:if w!=0{goto y
}
U=T
z:if w!=0{goto A
}
K=c
B:p=J
q=K
D=U
R=0
goto p
c:return 0
w:J=c
goto x
y:U=S
goto z
A:K=d
goto B
d: *_i32(a,uint32(l4))=q
*_f64(a,uint32(l3))=D
*_i32(a,uint32(l5))=p
A=1
goto e
}
func Fn33534(m*base.Module,l0 int32)int32{a:=m.M
var cD,b,aQ,cE,Q,aR,aS,cF,aT,aU,aV,aW,aX,e,aY,cG int32
var R,y,S,aZ,h,cH,a0,cI,T,U,a1,a2,V,a3,W,a4 int32
var a5,a6,a7,a8,i,X,cJ,a9,z,A,ba,cK,Y,B,Z,bb int32
var bc,bd,j,cL,be,cM,aa,ab,bf,bg,ac,bh,ad,bi,bj,bk int32
var bl,bm,k,bn,f,bo,cN,ae,C,af,bp,l,cO,bq,cP,ag int32
var ah,br,bs,ai,bt,aj,bu,bv,bw,bx,by,n,ak,cQ,bz,D int32
var E,bA,cR,al,F,am,bB,bC,bD,o,cS,bE,cT,an,ao,bF int32
var bG,ap,bH,aq,bI,bJ,bK,bL,bM,p,ar,cU,bN,G,H,bO int32
var cV,as,I,at,bP,bQ,bR,q,cW,bS,cX,au,av,bT,bU,aw int32
var bV,ax,bW,bX,bY,bZ,b0,r,d,b1,b2,cY,ay,J,az,b3 int32
var s,cZ,b4,c0,aA,aB,b5,b6,aC,b7,aD,b8,b9,ca,cb,cc int32
var t,K,c1,cd,L,N,ce,c2,aE,O,aF,cf,cg,ch,u,c3 int32
var ci,c4,aG,aH,cj,ck,aI,cl,aJ,cm,cn,co,cp,cq,v,cr int32
var g,cs,c5,aK,P,aL,ct,w,c6,cu,c7,aM,aN,cv,cw,aO int32
var cx,aP,cy,cz,cA,cB,cC,x,c int32
cD=m.G0
b=cD-32
m.G0=b
aQ=5
cE= *_i32(a,uint32(l0)+8)
Q=int32(*_i16(a,uint32(l0)+4))
if Q<0{goto k
}
aR=Q>>(uint(aQ)%32)
l:switch aR-1{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
default:}
b:c= -1
a:m.G0=b+32
return c
q:cr=0
g=5
cs=int32(*_u16(a,uint32(l0)+4))
if cs&1!=0{x=255
goto c
}
c5= *_i32(a,uint32(l0)+8)
aK=base.I32_extend16_s(cs)
if aK<0{goto r
}
P=aK>>5
s:if cr<P{goto t
}
aL=P
u:ct=P-aL
if g<ct{goto v
}
w=ct
w:c6= *_i32(a,uint32(l0)+16)
cu=25884888
c7=base.B2i32(w<g)
aM=base.B2i32(g<w)-c7
if w<g{goto x
}
aN=g
y:if aN<=0{x=aM
goto c
}
if aK&2!=0{goto z
}
cv=c6
A:cw=aL<<1+cv
if cw==cu{x=aM
goto c
}
aO=cw
cx=aN+1
aP=cu
B:cy=int32(*_u16(a,uint32(aO)))
cz=int32(*_u16(a,uint32(aP)))
if cy==cz{goto C
}
x=int32(uint32(cy-cz)>>15)|1
c: *_i32(a,uint32(b)+28)=25884888
if base.I32_extend8_s(x)==0{c=aQ
goto a
}
goto b
p:d=4
b1=0
b2=int32(*_u16(a,uint32(l0)+4))
if b2&1!=0{t=255
goto d
}
cY= *_i32(a,uint32(l0)+8)
ay=base.I32_extend16_s(b2)
if ay<0{goto D
}
J=ay>>5
E:if b1<J{goto F
}
az=J
G:b3=J-az
if d<b3{goto H
}
s=b3
I:cZ= *_i32(a,uint32(l0)+16)
b4=25884868
c0=base.B2i32(s<d)
aA=base.B2i32(d<s)-c0
if s<d{goto J
}
aB=d
K:if aB<=0{t=aA
goto d
}
if ay&2!=0{goto L
}
b5=cZ
M:b6=az<<1+b5
if b6==b4{t=aA
goto d
}
aC=b6
b7=aB+1
aD=b4
N:b8=int32(*_u16(a,uint32(aC)))
b9=int32(*_u16(a,uint32(aD)))
if b8==b9{goto O
}
t=int32(uint32(b8-b9)>>15)|1
d: *_i32(a,uint32(b)+24)=25884868
if base.I32_extend8_s(t)==0{c=d
goto a
}
K=0
c1= *_i32(a,uint32(l0)+8)
cd=int32(*_i16(a,uint32(l0)+4))
if cd<K{goto P
}
L=cd>>5
Q:N=4
ce=int32(*_u16(a,uint32(l0)+4))
if ce&1!=0{v=255
goto e
}
c2= *_i32(a,uint32(l0)+8)
aE=base.I32_extend16_s(ce)
if aE<0{goto R
}
O=aE>>5
S:if K<O{goto T
}
aF=O
U:cf=O-aF
if L<cf{goto V
}
cg=cf
W:ch=0
if ch<=L{goto X
}
u=ch
Y:c3= *_i32(a,uint32(l0)+16)
ci=25884878
c4=base.B2i32(u<N)
aG=base.B2i32(N<u)-c4
if u<N{goto Z
}
aH=N
aa:if aH<=0{v=aG
goto e
}
if aE&2!=0{goto ab
}
cj=c3
ac:ck=aF<<1+cj
if ck==ci{v=aG
goto e
}
aI=ck
cl=aH+1
aJ=ci
ad:cm=int32(*_u16(a,uint32(aI)))
cn=int32(*_u16(a,uint32(aJ)))
if cm==cn{goto ae
}
v=int32(uint32(cm-cn)>>15)|1
e: *_i32(a,uint32(b)+20)=25884878
if base.I32_extend8_s(v)!=0{goto b
}
c=K
goto a
o:bn=0
f=3
bo=int32(*_u16(a,uint32(l0)+4))
if bo&1!=0{n=255
goto f
}
cN= *_i32(a,uint32(l0)+8)
ae=base.I32_extend16_s(bo)
if ae<0{goto af
}
C=ae>>5
ag:if bn<C{goto ah
}
af=C
ai:bp=C-af
if f<bp{goto aj
}
l=bp
ak:cO= *_i32(a,uint32(l0)+16)
bq=25884844
cP=base.B2i32(l<f)
ag=base.B2i32(f<l)-cP
if l<f{goto al
}
ah=f
am:if ah<=0{n=ag
goto f
}
if ae&2!=0{goto an
}
br=cO
ao:bs=af<<1+br
if bs==bq{n=ag
goto f
}
ai=bs
bt=ah+1
aj=bq
ap:bu=int32(*_u16(a,uint32(ai)))
bv=int32(*_u16(a,uint32(aj)))
if bu==bv{goto aq
}
n=int32(uint32(bu-bv)>>15)|1
f: *_i32(a,uint32(b)+16)=25884844
if base.I32_extend8_s(n)==0{goto ar
}
ak=0
cQ= *_i32(a,uint32(l0)+8)
bz=int32(*_i16(a,uint32(l0)+4))
if bz<ak{goto as
}
D=bz>>5
at:E=3
bA=int32(*_u16(a,uint32(l0)+4))
if bA&1!=0{p=255
goto g
}
cR= *_i32(a,uint32(l0)+8)
al=base.I32_extend16_s(bA)
if al<0{goto au
}
F=al>>5
av:if ak<F{goto aw
}
am=F
ax:bB=F-am
if D<bB{goto ay
}
bC=bB
az:bD=0
if bD<=D{goto aA
}
o=bD
aB:cS= *_i32(a,uint32(l0)+16)
bE=25884852
cT=base.B2i32(o<E)
an=base.B2i32(E<o)-cT
if o<E{goto aC
}
ao=E
aD:if ao<=0{p=an
goto g
}
if al&2!=0{goto aE
}
bF=cS
aF:bG=am<<1+bF
if bG==bE{p=an
goto g
}
ap=bG
bH=ao+1
aq=bE
aG:bI=int32(*_u16(a,uint32(ap)))
bJ=int32(*_u16(a,uint32(aq)))
if bI==bJ{goto aH
}
p=int32(uint32(bI-bJ)>>15)|1
g: *_i32(a,uint32(b)+12)=25884852
if base.I32_extend8_s(p)==0{goto aI
}
ar=0
cU= *_i32(a,uint32(l0)+8)
bN=int32(*_i16(a,uint32(l0)+4))
if bN<ar{goto aJ
}
G=bN>>5
aK:H=3
bO=int32(*_u16(a,uint32(l0)+4))
if bO&1!=0{r=255
goto h
}
cV= *_i32(a,uint32(l0)+8)
as=base.I32_extend16_s(bO)
if as<0{goto aL
}
I=as>>5
aM:if ar<I{goto aN
}
at=I
aO:bP=I-at
if G<bP{goto aP
}
bQ=bP
aQ:bR=0
if bR<=G{goto aR
}
q=bR
aS:cW= *_i32(a,uint32(l0)+16)
bS=25884860
cX=base.B2i32(q<H)
au=base.B2i32(H<q)-cX
if q<H{goto aT
}
av=H
aU:if av<=0{r=au
goto h
}
if as&2!=0{goto aV
}
bT=cW
aW:bU=at<<1+bT
if bU==bS{r=au
goto h
}
aw=bU
bV=av+1
ax=bS
aX:bW=int32(*_u16(a,uint32(aw)))
bX=int32(*_u16(a,uint32(ax)))
if bW==bX{goto aY
}
r=int32(uint32(bW-bX)>>15)|1
h: *_i32(a,uint32(b)+8)=25884860
if base.I32_extend8_s(r)!=0{goto b
}
c=3
goto a
n:aX=0
e=2
aY=int32(*_u16(a,uint32(l0)+4))
if aY&1!=0{i=255
goto i
}
cG= *_i32(a,uint32(l0)+8)
R=base.I32_extend16_s(aY)
if R<0{goto aZ
}
y=R>>5
a0:if aX<y{goto a1
}
S=y
a2:aZ=y-S
if e<aZ{goto a3
}
h=aZ
a4:cH= *_i32(a,uint32(l0)+16)
a0=25884832
cI=base.B2i32(h<e)
T=base.B2i32(e<h)-cI
if h<e{goto a5
}
U=e
a6:if U<=0{i=T
goto i
}
if R&2!=0{goto a7
}
a1=cH
a8:a2=S<<1+a1
if a2==a0{i=T
goto i
}
V=a2
a3=U+1
W=a0
a9:a4=int32(*_u16(a,uint32(V)))
a5=int32(*_u16(a,uint32(W)))
if a4==a5{goto ba
}
i=int32(uint32(a4-a5)>>15)|1
i: *_i32(a,uint32(b)+4)=25884832
if base.I32_extend8_s(i)==0{goto bb
}
X=0
cJ= *_i32(a,uint32(l0)+8)
a9=int32(*_i16(a,uint32(l0)+4))
if a9<X{goto bc
}
z=a9>>5
bd:A=2
ba=int32(*_u16(a,uint32(l0)+4))
if ba&1!=0{k=255
goto j
}
cK= *_i32(a,uint32(l0)+8)
Y=base.I32_extend16_s(ba)
if Y<0{goto be
}
B=Y>>5
bf:if X<B{goto bg
}
Z=B
bh:bb=B-Z
if z<bb{goto bi
}
bc=bb
bj:bd=0
if bd<=z{goto bk
}
j=bd
bl:cL= *_i32(a,uint32(l0)+16)
be=25884838
cM=base.B2i32(j<A)
aa=base.B2i32(A<j)-cM
if j<A{goto bm
}
ab=A
bn:if ab<=0{k=aa
goto j
}
if Y&2!=0{goto bo
}
bf=cL
bp:bg=Z<<1+bf
if bg==be{k=aa
goto j
}
ac=bg
bh=ab+1
ad=be
bq:bi=int32(*_u16(a,uint32(ac)))
bj=int32(*_u16(a,uint32(ad)))
if bi==bj{goto br
}
k=int32(uint32(bi-bj)>>15)|1
j: *_i32(a,uint32(b))=25884838
if base.I32_extend8_s(k)!=0{goto b
}
c=7
goto a
m:aS=6
cF= *_i32(a,uint32(l0)+16)
if Q&2!=0{goto bs
}
aT=cF
bt:aU=int32(*_u16(a,uint32(aT)))
if aU==49{goto bu
}
aV= -1
bv:if aU==48{goto bw
}
aW=aV
bx:c=aW
goto a
k:aR=cE
goto l
bs:aT=l0+aS
goto bt
bu:aV=7
goto bv
bw:aW=aS
goto bx
aZ:y=cG
goto a0
a1:S=aX
goto a2
a3:h=e
goto a4
a5:U=h
goto a6
a7:a1=l0+6
goto a8
ba:a6=2
a7=1
a8=a3-a7
if a7<a8{V=V+a6
a3=a8
W=W+a6
goto a9
}
i=T
goto i
bb:c=6
goto a
bc:z=cJ
goto bd
be:B=cK
goto bf
bg:Z=X
goto bh
bi:bc=z
goto bj
bk:j=bc
goto bl
bm:ab=j
goto bn
bo:bf=l0+6
goto bp
br:bk=2
bl=1
bm=bh-bl
if bl<bm{ac=ac+bk
bh=bm
ad=ad+bk
goto bq
}
k=aa
goto j
af:C=cN
goto ag
ah:af=bn
goto ai
aj:l=f
goto ak
al:ah=l
goto am
an:br=l0+6
goto ao
aq:bw=2
bx=1
by=bt-bx
if bx<by{ai=ai+bw
bt=by
aj=aj+bw
goto ap
}
n=ag
goto f
ar:c=1
goto a
as:D=cQ
goto at
au:F=cR
goto av
aw:am=ak
goto ax
ay:bC=D
goto az
aA:o=bC
goto aB
aC:ao=o
goto aD
aE:bF=l0+6
goto aF
aH:bK=2
bL=1
bM=bH-bL
if bL<bM{ap=ap+bK
bH=bM
aq=aq+bK
goto aG
}
p=an
goto g
aI:c=2
goto a
aJ:G=cU
goto aK
aL:I=cV
goto aM
aN:at=ar
goto aO
aP:bQ=G
goto aQ
aR:q=bQ
goto aS
aT:av=q
goto aU
aV:bT=l0+6
goto aW
aY:bY=2
bZ=1
b0=bV-bZ
if bZ<b0{aw=aw+bY
bV=b0
ax=ax+bY
goto aX
}
r=au
goto h
D:J=cY
goto E
F:az=b1
goto G
H:s=d
goto I
J:aB=s
goto K
L:b5=l0+6
goto M
O:ca=2
cb=1
cc=b7-cb
if cb<cc{aC=aC+ca
b7=cc
aD=aD+ca
goto N
}
t=aA
goto d
P:L=c1
goto Q
R:O=c2
goto S
T:aF=K
goto U
V:cg=L
goto W
X:u=cg
goto Y
Z:aH=u
goto aa
ab:cj=l0+6
goto ac
ae:co=2
cp=1
cq=cl-cp
if cp<cq{aI=aI+co
cl=cq
aJ=aJ+co
goto ad
}
v=aG
goto e
r:P=c5
goto s
t:aL=cr
goto u
v:w=g
goto w
x:aN=w
goto y
z:cv=l0+6
goto A
C:cA=2
cB=1
cC=cx-cB
if cB<cC{aO=aO+cA
cx=cC
aP=aP+cA
goto B
}
x=aM
goto c
}
func Fn33599(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bm,b,bn,bo,bp,aw,k,l,E,n,bq,F,br,o,ax,ay int32
var G,az,aA,aB,aC,aD,aE,c,H,bs,e,bt,aF,I,p,J int32
var aG,aH,aI,K,aJ,L,N,bu,bv,O,bw,aK,q,r,P,aL int32
var aM,s,bx,Q,by,t,aN,aO,R,f,aP,aQ,aR,u,aS,S int32
var aT,bz,v,aU,g,T,bA,w,aV,bB,U,V,bC,bD,d,aW int32
var x,bE,bF,W,X,bG,h,bH,aX,Y,y,Z,aY,aZ,a0,aa int32
var a1,ab,ac,bI,bJ,bK,bL,bM,bN,ad,bO,i,bP,a2,ae,z int32
var af,a3,a4,a5,ag,a6,ah,ai,bQ,bR,aj,bS,a7,A,B,ak int32
var a8,bT,al,am,bU,C,a9,ba,an,bb,bc,bd,be,bf,bg,ao int32
var bV,bW,ap,aq,bX,j,bY,bh,ar,D,as,bi,bj,bk,at,bl int32
var au,av,bZ,b0,b1,b2,b3,b4 int32
_,_,_,_,_,_,_,_,_,_=bu,bE,bI,bK,bM,bQ,bV,bZ,b1,b3
bm=m.G0
b=bm-80
m.G0=b
Fn35503(m,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l2))
if 0<bo{goto c
}
bp= *_i32(a,uint32(l0)+8)
aw=int32(*_i16(a,uint32(l0)+4))
if aw<0{goto l
}
k=aw>>5
m:l=k&(k>>31)
E=k-l
n=int32(*_i16(a,uint32(l0)+4))
if n&1!=0{c= -1
goto n
}
bq= *_i32(a,uint32(l0)+16)
if n&2!=0{goto o
}
F=bq
p:br= *_i32(a,uint32(l0)+8)
if n<0{goto q
}
o=n>>5
r:if l<o{goto s
}
ax=o
t:ay=0
if ay<=l{goto u
}
G=ay
v:az=o-G
if E<az{goto w
}
aA=az
x:aB=0
if aB<=E{goto y
}
aC=aB
z:aD=Fn35764(m,F+G<<1,aC,25885858,2)
a=m.M
if aD!=0{goto A
}
aE= -1
B:c=aE
n:if c<0{goto C
}
*_i32(a,uint32(b)+76)=4718664
H=0
bs=m.G0
e=bs-16
m.G0=e
bt= *_i32(a,uint32(l0)+8)
aF=int32(*_u16(a,uint32(l0)+4))
I=base.I32_extend16_s(aF)
if I<H{goto D
}
p=I>>5
E:if H<p{goto F
}
J=p
G:if aF&17==0{goto H
}
I:L= -2
N=l0+6
f: *_i32(a,uint32(e)+12)=N+J<<1
bu=Fn35510(m,b+12,0,e+12,L)
a=m.M
bv= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bv
m.G0=e+16
O=b+12
bw= *_i32(a,uint32(b)+20)
aK=int32(*_i16(a,uint32(b)+16))
if aK<0{goto J
}
q=aK>>5
K:r=q&(q>>31)
P=q-r
aL= -1
aM=b+76
if aM==0{x=aL
goto g
}
s=int32(*_i16(a,uint32(O)+4))
if s&1!=0{x=aL
goto g
}
bx= *_i32(a,uint32(O)+16)
if s&2!=0{goto L
}
Q=bx
M:by= *_i32(a,uint32(O)+8)
if s<0{goto N
}
t=s>>5
O:if r<t{goto P
}
aN=t
Q:aO=0
if aO<=r{goto R
}
R=aO
S:f=Q+R<<1
aP=t-R
if P<aP{goto T
}
aQ=aP
U:aR=0
if aR<=P{goto V
}
u=aR
W:if aM==0{goto X
}
if f==0{goto Y
}
if u< -1{goto Z
}
aS=int32(*_u16(a,uint32(b+78)))
if u<0{goto aa
}
v=u
ab:if v<2{goto ac
}
if v==1{goto ad
}
aU=f+v<<1
g=aU
ae:T=g-2
bA=int32(*_u16(a,uint32(T)))
if bA!=aS{goto d
}
w=0
af:aV=int32(*_u16(a,uint32(g+w-4)))
bB=int32(*_u16(a,uint32(w+(b+80-4))))
if aV!=bB{goto d
}
U=w-2
if-2!=U{w=U
goto af
}
V=g+U-2
if f==V{goto h
}
if aV&64512!=56320{goto h
}
bC=int32(*_u16(a,uint32(V-2)))
if bC&64512==55296{goto d
}
h:if g==aU{goto e
}
if aS&64512!=55296{goto e
}
bD=int32(*_u16(a,uint32(g)))
if bD&64512!=56320{goto e
}
d:if T!=f+2{g=T
goto ae
}
d=0
b:if d!=0{goto ag
}
aW= -1
ah:x=aW
g:bE=Fn35521(m,b+12)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 0<=x{goto ai
}
ad=0
bO=m.G0
i=bO-16
m.G0=i
bP= *_i32(a,uint32(l0)+8)
a2=int32(*_u16(a,uint32(l0)+4))
ae=base.I32_extend16_s(a2)
if ae<ad{goto aj
}
z=ae>>5
ak:if ad<z{goto al
}
af=z
am:if a2&17==0{goto an
}
ao:ah= -2
ai=l0+6
i: *_i32(a,uint32(i)+12)=ai+af<<1
bQ=Fn35510(m,b+12,0,i+12,ah)
a=m.M
bR= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+8)=bR
m.G0=i+16
aj=b+12
bS= *_i32(a,uint32(b)+20)
a7=int32(*_i16(a,uint32(b)+16))
if a7<0{goto ap
}
A=a7>>5
aq:B=A&(A>>31)
ak=A-B
a8=int32(*_u16(a,uint32(aj)+4))
if a8&1!=0{goto ar
}
bT= *_i32(a,uint32(aj)+16)
al=base.I32_extend16_s(a8)
if al&2!=0{goto as
}
am=bT
at:bU= *_i32(a,uint32(aj)+8)
if al<0{goto au
}
C=al>>5
av:if B<C{goto aw
}
a9=C
ax:ba=0
if ba<=B{goto ay
}
an=ba
az:bb=C-an
if ak<bb{goto aA
}
bc=bb
aB:bd=0
if bd<=ak{goto aC
}
be=bd
aD:bf=Fn35769(m,am+an<<1,72,be)
a=m.M
if bf!=0{goto aE
}
bg= -1
aF:ao=bg
aG:bV=Fn35521(m,b+12)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if 0<=ao{goto aH
}
*_i32(a,uint32(l2))=1
c:m.G0=b+80
return
a:return
l:k=bp
goto m
o:F=l0+6
goto p
q:o=br
goto r
s:ax=l
goto t
u:G=ax
goto v
w:aA=E
goto x
y:aC=aA
goto z
A:aE=(aD-F)>>1
goto B
C: *_i32(a,uint32(l2))=1
goto c
D:p=bt
goto E
F:J=H
goto G
H:aG=p-J
if c<aG{goto aI
}
aH=aG
aJ:aI=0
if aI<=c{goto aK
}
K=aI
aL:if I&2!=0{goto aM
}
aJ= *_i32(a,uint32(l0)+16)
if aJ!=0{L=K
N=aJ
goto f
}
goto I
aI:aH=c
goto aJ
aK:K=aH
goto aL
aM:L=K
N=l0+6
goto f
J:q=bw
goto K
L:Q=b+18
goto M
N:t=by
goto O
P:aN=r
goto Q
R:R=aN
goto S
T:aQ=P
goto U
V:u=aQ
goto W
X:d=f
goto b
Y:d=0
goto b
Z:d=0
goto b
e:d=V
goto b
aa:S=0
aN:aT=S+2
bz=int32(*_u16(a,uint32(f+S)))
if bz!=0{S=aT
goto aN
}
v=(aT-2)>>1
goto ab
ac:d=0
goto b
ad:d=0
goto b
ag:aW=(d-Q)>>1
goto ah
ai:W=0
X=x+2
bG=m.G0
h=bG-16
m.G0=h
bH= *_i32(a,uint32(l0)+8)
aX=int32(*_u16(a,uint32(l0)+4))
Y=base.I32_extend16_s(aX)
if Y<W{goto aO
}
y=Y>>5
aP:if W<y{goto aQ
}
Z=y
aR:if aX&17==0{goto aS
}
aT:ab= -2
ac=l0+6
j: *_i32(a,uint32(h)+12)=ac+Z<<1
bI=Fn35510(m,b+12,0,h+12,ab)
a=m.M
bJ= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=bJ
m.G0=h+16
bK=Fn35515(m,l1,b+12,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn35521(m,b+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto c
aO:y=bH
goto aP
aQ:Z=W
goto aR
aS:aY=y-Z
if X<aY{goto aU
}
aZ=aY
aV:a0=0
if a0<=X{goto aW
}
aa=a0
aX:if Y&2!=0{goto aY
}
a1= *_i32(a,uint32(l0)+16)
if a1!=0{ab=aa
ac=a1
goto j
}
goto aT
aU:aZ=X
goto aV
aW:aa=aZ
goto aX
aY:ab=aa
ac=l0+6
goto j
aj:z=bP
goto ak
al:af=ad
goto am
an:a3=z-af
if c<a3{goto aZ
}
a4=a3
a0:a5=0
if a5<=c{goto a1
}
ag=a5
a2:if ae&2!=0{goto a3
}
a6= *_i32(a,uint32(l0)+16)
if a6!=0{ah=ag
ai=a6
goto i
}
goto ao
aZ:a4=c
goto a0
a1:ag=a4
goto a2
a3:ah=ag
ai=l0+6
goto i
ap:A=bS
goto aq
ar:ao= -1
goto aG
as:am=b+18
goto at
au:C=bU
goto av
aw:a9=B
goto ax
ay:an=a9
goto az
aA:bc=ak
goto aB
aC:be=bc
goto aD
aE:bg=(bf-am)>>1
goto aF
aH:ap=0
aq=ao+1
bX=m.G0
j=bX-16
m.G0=j
bY= *_i32(a,uint32(l0)+8)
bh=int32(*_u16(a,uint32(l0)+4))
ar=base.I32_extend16_s(bh)
if ar<ap{goto a4
}
D=ar>>5
a5:if ap<D{goto a6
}
as=D
a7:if bh&17==0{goto a8
}
a9:au= -2
av=l0+6
k: *_i32(a,uint32(j)+12)=av+as<<1
bZ=Fn35510(m,b+12,0,j+12,au)
a=m.M
b0= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+8)=b0
m.G0=j+16
b1=Fn35515(m,l1,b+12,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=Fn35521(m,b+12)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto c
a4:D=bY
goto a5
a6:as=ap
goto a7
a8:bi=D-as
if aq<bi{goto ba
}
bj=bi
bb:bk=0
if bk<=aq{goto bc
}
at=bk
bd:if ar&2!=0{goto be
}
bl= *_i32(a,uint32(l0)+16)
if bl!=0{au=at
av=bl
goto k
}
goto a9
ba:bj=aq
goto bb
bc:at=bj
goto bd
be:au=at
av=l0+6
goto k
}
func Fn34419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,D,c,E,F,G,q,r,l,s,t,H,k,u,v,I int32
var w,x,J,e,K,f,i,L,n,N,O,P,b,Q,y,d int32
var R,o,S,z,A,T,p,U,V,W,B,j,X,Y,Z,g int32
var aa,C int64
h=0
D=m.G0
c=D-80
m.G0=c
E= *_i32(a,uint32(l1))
if h<E{g=h
goto a
}
F=int32(*_u8(a,uint32(l0)+4))
switch F{case 0:g=h
goto a
case 1:goto g
case 2:goto h
default:}
base.Wasm_trap_unreachable()
for{}
a:m.G0=c+80
return g
e:s=64
t=Fn37989(m,l,s)
a=m.M
H=int32(*_u8(a,uint32(t)))
if H==s{goto i
}
k=0
j:if k==0{g=h
goto a
}
u=61
v=Fn37989(m,l,u)
a=m.M
I=int32(*_u8(a,uint32(v)))
if I==u{goto k
}
w=0
l:if uint32(k)<uint32(w){goto m
}
*_i32(a,uint32(l1))=3
g=h
goto a
h:G= *_i32(a,uint32(l0)+28)
q= *_i32(a,uint32(G)+4)
if q!=0{goto n
}
r=9844351
o:l=r
goto e
g:l=l0+19
goto e
n:r=q
goto o
i:k=t
goto j
k:w=v
goto l
m:x=k+1
*_i32(a,uint32(c)+16)=x
J=Fn37997(m,x)
a=m.M
*_i32(a,uint32(c)+20)=J
aa= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+8)=aa
e=0
K=m.G0
f=K-32
m.G0=f
i=c+24
*_i32(a,uint32(i)+52)=e
*_i32(a,uint32(i)+4)=40
*_u16(a,uint32(i)+8)=uint16(e)
*_i32(a,uint32(i))=c+33
L= *_i32(a,uint32(l1))
if L<=e{goto p
}
q:m.G0=f+32
O= *_i32(a,uint32(l1))
if 0<O{j=e
goto c
}
P= *_i32(a,uint32(c)+76)
if P==0{j=e
goto c
}
b=Fn34278(m,120)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if b!=0{goto r
}
*_i32(a,uint32(l1))=7
j=e
c:X=int32(*_u8(a,uint32(c)+32))
if X==0{g=j
goto a
}
Y= *_i32(a,uint32(c)+24)
Fn34280(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
g=j
goto a
p:n=f+16
*_i32(a,uint32(n)+4)=i
*_i32(a,uint32(n))=25895284
C= *_i64(a,uint32(c+8))
*_i64(a,uint32(f)+24)=C
*_i64(a,uint32(f)+8)=C
Fn35296(m,f+8,n,0,l1)
a=m.M
N=m.ExcPending
if N==0{goto q
}
b:return 0
r:y= *_i32(a,uint32(c)+24)
d= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+104)=32
R=2
*_u16(a,uint32(b)+8)=uint16(R)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
o=0
*_i32(a,uint32(b)+116)=o
*_i32(a,uint32(b)+112)=d
*_i32(a,uint32(b)+108)=o
*_i32(a,uint32(b))=25897764
if d==o{goto d
}
S= *_i32(a,uint32(l1))
if 0<S{goto d
}
z=0
if z<=d{goto s
}
A=z
t:if A==0{goto u
}
Fn33742(m,0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=Fn34278(m,d+1)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(b)+108)=p
if p!=0{goto v
}
w: *_i32(a,uint32(l1))=7
f:j=b
goto c
d:goto f
s:A=y
goto t
u: *_i32(a,uint32(l1))=1
goto f
x: *_i32(a,uint32(b)+116)=B
goto d
v:if d!=0{goto y
}
z:V= *_i32(a,uint32(b)+108)
W=0
*_u8(a,uint32(V+d))=uint8(W)
B= *_i32(a,uint32(b)+108)
if B!=0{goto x
}
goto w
y:base.MemoryCopy(m,p,y,d)
goto z
}
func Fn34488(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32){a:=m.M
var C,D,b,c,f,E,p,q,F,h,G,r,s,i,j,t int32
var u,H,I,J,K,L,v,w,N,e,d,O,k,P,x,y int32
var l,n,z,A,Q,R,S,T,U,o,B,V,g int32
C=l3
D= *_i32(a,uint32(l4))
if 0<D{goto b
}
b= *_i32(a,uint32(l0)+92)
c= *_i32(a,uint32(l0)+84)
if c==0{goto f
}
F= *_i32(a,uint32(c)+4)
if F<=b{goto g
}
h:if 32767<b{goto i
}
K= *_i32(a,uint32(l0)+84)
L= *_i32(a,uint32(K))
v=L
j:w= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=w+1
*_f64(a,uint32(v+w<<3))=l1
N= *_i32(a,uint32(l4))
if 0<N{goto b
}
e= *_i32(a,uint32(l0)+80)
d= *_i32(a,uint32(l0)+72)
O= *_i32(a,uint32(d)+4)
if O<=e{goto k
}
o=e
B=d
l: *_i32(a,uint32(l0)+80)=o+1
V= *_i32(a,uint32(B))
g=V+o<<4
*_i32(a,uint32(g)+12)=0
*_u16(a,uint32(g)+10)=uint16(b)
*_u16(a,uint32(g)+8)=uint16(C)
*_i32(a,uint32(g)+4)=l2
*_i32(a,uint32(g))=13
b:return
c: *_i32(a,uint32(l4))=7
return
i: *_i32(a,uint32(l4))=8
return
d: *_i32(a,uint32(l4))=7
return
f:f=Fn34278(m,80)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f!=0{goto m
}
*_i32(a,uint32(l4))=7
*_i32(a,uint32(l0)+84)=0
return
a:return
m:p=8
base.MemoryFill(m,f+p,int32(0),int32(72))
*_i32(a,uint32(f)+4)=p
q=f+16
*_i32(a,uint32(f))=q
*_i32(a,uint32(l0)+84)=f
v=q
goto j
g:if b<=0{goto d
}
h=Fn34278(m,b<<4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if h==0{goto d
}
r= *_i32(a,uint32(c))
s= *_i32(a,uint32(c)+4)
if b<s{goto n
}
i=s
o:j=b<<1
if i<j{goto p
}
t=j
q:u=t<<3
if u!=0{goto r
}
s:H=int32(*_u8(a,uint32(c)+8))
if H!=0{goto t
}
u:J=1
*_u8(a,uint32(c)+8)=uint8(J)
*_i32(a,uint32(c)+4)=j
*_i32(a,uint32(c))=h
goto h
n:i=b
goto o
p:t=i
goto q
r:base.MemoryCopy(m,h,r,u)
goto s
t:Fn34280(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto u
k:if e<=0{goto c
}
k=Fn34278(m,e<<5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if k==0{goto c
}
x= *_i32(a,uint32(d))
y= *_i32(a,uint32(d)+4)
if e<y{goto v
}
l=y
w:n=e<<1
if l<n{goto x
}
z=n
y:A=z<<4
if A!=0{goto z
}
A:Q=int32(*_u8(a,uint32(d)+8))
if Q!=0{goto B
}
e:S=1
*_u8(a,uint32(d)+8)=uint8(S)
*_i32(a,uint32(d)+4)=n
*_i32(a,uint32(d))=k
T= *_i32(a,uint32(l0)+72)
U= *_i32(a,uint32(l0)+80)
o=U
B=T
goto l
v:l=e
goto w
x:z=l
goto y
z:base.MemoryCopy(m,k,x,A)
goto A
B:Fn34280(m,x)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto e
goto e
}
func Fn34547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,ab,ac,e,ad,D,E,f,k,ae,F,h,af,i,l,ag int32
var s,t,G,n,H,ah,u,I,J,ai,aj,v,w,K,o,ak int32
var L,al,am,N,an,x,ao,ap,O,y,z,aq,ar,P,as,A int32
var p,at,B,j,au,Q,R,b,S,av,g,aw,ax,ay,az,aA int32
var aB,aC,q,T,U,V,r,W,C,X,aD,Y,c,aE,aF,Z int32
var aa,aG int32
d=l2
ab= *_i32(a,uint32(l0)+20)
if ab<=1{goto i
}
j:if d!=0{goto k
}
l: *_u8(a,uint32(l0)+24)=uint8(d)
x= *_i32(a,uint32(l0)+16)
ao=l1&1023|56320
*_u16(a,uint32(x)+2)=uint16(ao)
ap=int32(uint32(l1)>>10)-10304
*_u16(a,uint32(x))=uint16(ap)
O=x+4
*_i32(a,uint32(l0)+16)=O
if uint32(d)<2{aa=O
goto e
}
f:aG= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aG-2
return 1
i:ac= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l0)+8)
E=ad-D
f=E>>1
if f< -1{goto g
}
k=int32(*_u16(a,uint32(e)+4))
if k&16==0{goto g
}
ae= *_i32(a,uint32(e)+12)
F=k&2
if F!=0{goto m
}
h=ae
n:if f== -1{goto o
}
if f<h{goto p
}
G=h
q:n=G
r:if n<=1023{goto s
}
*_i32(a,uint32(e)+8)=n
H=k| -32
t:ah=H&65519
*_u16(a,uint32(e)+4)=uint16(ah)
g:u= *_i32(a,uint32(l0)+4)
I=2
J=f+I
ai= *_i32(a,uint32(u)+12)
aj=int32(*_u16(a,uint32(u)+4))
if aj&I!=0{goto u
}
v=ai<<1
v:if v<J{goto w
}
w=v
x:if w<=256{goto y
}
K=w
z:o=Fn35525(m,u,K)
a=m.M
ak=m.ExcPending
if ak!=0{goto A
}
*_i32(a,uint32(l0)+8)=o
if o==0{goto B
}
*_i32(a,uint32(l0)+16)=o+E
*_i32(a,uint32(l0)+12)=o+(ac-D)
L= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(L)+12)
am=int32(*_u16(a,uint32(L)+4))
if am&2!=0{goto C
}
N=al
D: *_i32(a,uint32(l0)+20)=N-f
goto j
m:h=29
goto n
o:af= *_i32(a,uint32(e)+16)
if F!=0{goto E
}
i=af
F:if h<=0{t=i
goto h
}
l=i
G:ag=int32(*_u16(a,uint32(l)))
if ag==0{t=l
goto h
}
s=l+2
if uint32(s)<uint32(i+h<<1){l=s
goto G
}
t=s
h:n=(t-i)>>1
goto r
E:i=e+6
goto F
p:G=f
goto q
s:H=k&31|n<<5
goto t
u:v=58
goto v
w:w=J
goto x
y:K=256
goto z
A:return 0
B: *_i32(a,uint32(l3))=7
return 0
C:N=29
goto D
e: *_i32(a,uint32(l0)+12)=aa
goto f
H:y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+32)=y
z=y-2
*_i32(a,uint32(l0)+28)=z
aq=int32(*_u16(a,uint32(z)))
if aq&64512!=56320{goto a
}
ar= *_i32(a,uint32(l0)+8)
if uint32(z)<=uint32(ar){goto a
}
P=y-4
as=int32(*_u16(a,uint32(P)))
if as&64512!=55296{goto a
}
*_i32(a,uint32(l0)+28)=P
a:A=0
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+32)=p
at= *_i32(a,uint32(l0)+12)
if uint32(p)<=uint32(at){r=A
goto b
}
B=p-2
*_i32(a,uint32(l0)+28)=B
j=int32(*_u16(a,uint32(B)))
if j&64512!=56320{b=j
goto c
}
au= *_i32(a,uint32(l0)+8)
if uint32(B)<=uint32(au){b=j
goto c
}
Q=p-4
R=int32(*_u16(a,uint32(Q)))
if R&64512!=55296{b=j
goto c
}
*_i32(a,uint32(l0)+28)=Q
b=j+R<<10-56613888
c:if b&-1024==55296{r=A
goto b
}
S= *_i32(a,uint32(l0))
av=int32(*_u16(a,uint32(S)+6))
if uint32(b)<uint32(av){r=A
goto b
}
g= *_i32(a,uint32(S)+32)
aw= *_i32(a,uint32(g)+4)
if uint32(b)<=65535{goto I
}
if uint32(b)<=1114111{goto J
}
aC= *_i32(a,uint32(g)+12)
q=aC-1
d:T=1
U=int32(*_u16(a,uint32(aw+q<<(uint(T)%32))))
if 64511<uint32(U){goto K
}
V=0
L:r=V
b:if uint32(d)<uint32(r&255){goto a
}
W= *_i32(a,uint32(l0)+16)
if uint32(l1)<65536{goto M
}
C=2
N:X=C<<1
*_i32(a,uint32(l0)+16)=W+X
aD= *_i32(a,uint32(l0)+32)
Y=W
O:c=Y-2
aE=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(c+X))=uint16(aE)
if aD!=c{Y=c
goto O
}
if 65535<l1{goto P
}
Z=l1
Q: *_u16(a,uint32(c))=uint16(Z)
if 1<uint32(d){goto f
}
aa=c+C<<1
goto e
k:an=int32(*_u8(a,uint32(l0)+24))
if uint32(d)<uint32(an){goto H
}
goto l
I:ax= *_i32(a,uint32(g))
ay=int32(*_u16(a,uint32(ax+int32(uint32(b)>>5)&134217726)))
q=ay+b&63
goto d
J:az= *_i32(a,uint32(g)+16)
if!(az<=b){aB=Fn35190(m,g,b)
a=m.M
q=aB
goto d
}
aA= *_i32(a,uint32(g)+12)
q=aA-2
goto d
K:V=int32(uint32(U)>>(uint(T)%32))
goto L
M:C=1
goto N
P:aF=l1&1023|56320
*_u16(a,uint32(c+2))=uint16(aF)
Z=int32(uint32(l1)>>10)-10304
goto Q
}
func Fn34938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,i,j,r,k,b,s,J,g,K,L,N,l,n,o,t int32
var d,f,u,v,w,c,O,x,h,y,P,Q,R,p,q,z int32
var A,B,C,S,D,e,E,T,F,G,H int32
if l2!=0{goto e
}
I=int32(*_u16(a,uint32(l1)))
i=I
j=l1+2
f:r=i+1
if 5<=i{goto g
}
u=r
v=j
h:w=u+1
c=v
i:O=int32(*_u16(a,uint32(c)))
if O==l3{goto j
}
S=int32(*_u16(a,uint32(c)+2))
D=S&32767
if uint32(D)<16384{e=c+4
goto b
}
if D!=32767{e=c+6
goto b
}
e=c+8
b:E=w-1
if 2<E{w=E
c=e
goto i
}
T=int32(*_u16(a,uint32(e)))
if T==l3{goto k
}
G=0
*_i32(a,uint32(l0)+8)=G
H=G
l:return H
e:i=l2
j=l1
goto f
g:k=r
b=j
m:s=int32(uint32(k)>>1)
J=int32(*_u16(a,uint32(b)))
if l3<J{goto n
}
o=k-s
t=int32(*_u16(a,uint32(b)+2))
if uint32(t)<64512{goto o
}
if t==65535{goto p
}
d=o
f=b+6
a:if 5<d{k=d
b=f
goto m
}
u=d
v=f
goto h
n:g=int32(*_u16(a,uint32(b)+2))
if uint32(g)<64512{l=g
n=b+4
goto c
}
if g==65535{goto q
}
N=int32(*_u16(a,uint32(b)+4))
l=N|g<<16+67108864
n=b+6
c:d=s
f=n+l<<1
goto a
q:K=int32(*_u16(a,uint32(b)+6))
L=int32(*_u16(a,uint32(b)+4))
l=K|L<<16
n=b+8
goto c
o:d=o
f=b+4
goto a
p:d=o
f=b+8
goto a
j:x=c+2
h=int32(*_i16(a,uint32(x)))
if h<0{goto r
}
y=h&65535
if uint32(h)<16384{p=y
q=c+4
goto d
}
if h!=32767{goto s
}
Q=int32(*_u16(a,uint32(c)+6))
R=int32(*_u16(a,uint32(c)+4))
p=Q|R<<16
q=c+8
d:z=1
A=q+p<<(uint(z)%32)
B=int32(*_u16(a,uint32(A)))
if 64<=uint32(B){goto t
}
C=z
u: *_i32(a,uint32(l0)+8)=A
return C
r: *_i32(a,uint32(l0)+8)=x
return 2
s:P=int32(*_u16(a,uint32(c)+4))
p=P|y<<16-1073741824
q=c+6
goto d
t:C=int32(uint32(B)>>15)^3
goto u
k: *_i32(a,uint32(l0)+8)=e+2
F=int32(*_u16(a,uint32(e)+2))
if uint32(F)<64{H=1
goto l
}
return int32(uint32(F)>>15)^3
}
func Fn35092(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,N,b,f,g,O,o,P,Q,h,p,q,r,R,s,t int32
var u,i,j,v,S,k,w,x,y,z,A,c,d,T,B,U int32
var C,V,D,W,E,X,F,Y,G,Z,H,aa,I,J,ab,ac int32
var ad,K,l,n,L int32
e= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(e)+48)
if 8<=N{goto d
}
L= -9
e:return L
d:b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if uint32(f)<=uint32(b){goto f
}
g=b+2
if uint32(f)<uint32(g){goto g
}
Q=int32(*_u8(a,uint32(b)+1))
h=int32(*_u8(a,uint32(b)))
p=Q|h<<8
if h&248==216{goto h
}
K=p
i:l=K
n=g
a: *_i32(a,uint32(l0)+8)=n
L=l
goto e
f: *_i32(a,uint32(l1))=8
return 65535
g:O=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e)+37)=uint8(O)
o=1
*_i32(a,uint32(l0)+8)=b+o
*_i32(a,uint32(l1))=11
P= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(P)+36)=uint8(o)
return 65535
h:if h&4!=0{goto b
}
q=b+4
if uint32(q)<=uint32(f){goto j
}
s=f-b
*_u8(a,uint32(e)+36)=uint8(s)
t=e+37
u=s&7
if u==0{goto k
}
i=t
j=b
v=u
l:S=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(S)
k=1
w=i+k
x=j+k
y=v-k
if y!=0{i=w
j=x
v=y
goto l
}
z=w
A=x
m:if uint32(b-f)<=4294967288{goto n
}
c: *_i32(a,uint32(l1))=11
l=65535
n=f
goto a
b:ab=2
*_u8(a,uint32(e)+36)=uint8(ab)
ac=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e)+37)=uint8(ac)
ad=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(e)+38)=uint8(ad)
*_i32(a,uint32(l1))=12
K=65535
goto i
j:r=int32(*_u8(a,uint32(g)))
if r&252!=220{goto b
}
R=int32(*_u8(a,uint32(b)+3))
l=R|r<<8+p<<10-56613888
n=q
goto a
k:z=t
A=b
goto m
n:c=z
d=A
o:T=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c))=uint8(T)
B=1
U=int32(*_u8(a,uint32(d+B)))
*_u8(a,uint32(c+B))=uint8(U)
C=2
V=int32(*_u8(a,uint32(d+C)))
*_u8(a,uint32(c+C))=uint8(V)
D=3
W=int32(*_u8(a,uint32(d+D)))
*_u8(a,uint32(c+D))=uint8(W)
E=4
X=int32(*_u8(a,uint32(d+E)))
*_u8(a,uint32(c+E))=uint8(X)
F=5
Y=int32(*_u8(a,uint32(d+F)))
*_u8(a,uint32(c+F))=uint8(Y)
G=6
Z=int32(*_u8(a,uint32(d+G)))
*_u8(a,uint32(c+G))=uint8(Z)
H=7
aa=int32(*_u8(a,uint32(d+H)))
*_u8(a,uint32(c+H))=uint8(aa)
I=8
J=d+I
if J!=f{c=c+I
d=J
goto o
}
goto c
goto c
}
func Fn35096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,N,b,f,g,O,o,P,Q,h,p,q,r,R,s,t int32
var u,i,j,v,S,k,w,x,y,z,A,c,d,T,B,U int32
var C,V,D,W,E,X,F,Y,G,Z,H,aa,I,J,ab,ac int32
var ad,K,l,n,L int32
e= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(e)+48)
if 8<=N{goto d
}
L= -9
e:return L
d:b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if uint32(f)<=uint32(b){goto f
}
g=b+2
if uint32(f)<uint32(g){goto g
}
Q=int32(*_u8(a,uint32(b)))
h=int32(*_u8(a,uint32(b)+1))
p=Q|h<<8
if h&248==216{goto h
}
K=p
i:l=K
n=g
a: *_i32(a,uint32(l0)+8)=n
L=l
goto e
f: *_i32(a,uint32(l1))=8
return 65535
g:O=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e)+37)=uint8(O)
o=1
*_i32(a,uint32(l0)+8)=b+o
*_i32(a,uint32(l1))=11
P= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(P)+36)=uint8(o)
return 65535
h:if h&4!=0{goto b
}
q=b+4
if uint32(q)<=uint32(f){goto j
}
s=f-b
*_u8(a,uint32(e)+36)=uint8(s)
t=e+37
u=s&7
if u==0{goto k
}
i=t
j=b
v=u
l:S=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(S)
k=1
w=i+k
x=j+k
y=v-k
if y!=0{i=w
j=x
v=y
goto l
}
z=w
A=x
m:if uint32(b-f)<=4294967288{goto n
}
c: *_i32(a,uint32(l1))=11
l=65535
n=f
goto a
b:ab=2
*_u8(a,uint32(e)+36)=uint8(ab)
ac=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e)+37)=uint8(ac)
ad=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(e)+38)=uint8(ad)
*_i32(a,uint32(l1))=12
K=65535
goto i
j:r=int32(*_u8(a,uint32(b)+3))
if r&252!=220{goto b
}
R=int32(*_u8(a,uint32(g)))
l=R|r<<8+p<<10-56613888
n=q
goto a
k:z=t
A=b
goto m
n:c=z
d=A
o:T=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c))=uint8(T)
B=1
U=int32(*_u8(a,uint32(d+B)))
*_u8(a,uint32(c+B))=uint8(U)
C=2
V=int32(*_u8(a,uint32(d+C)))
*_u8(a,uint32(c+C))=uint8(V)
D=3
W=int32(*_u8(a,uint32(d+D)))
*_u8(a,uint32(c+D))=uint8(W)
E=4
X=int32(*_u8(a,uint32(d+E)))
*_u8(a,uint32(c+E))=uint8(X)
F=5
Y=int32(*_u8(a,uint32(d+F)))
*_u8(a,uint32(c+F))=uint8(Y)
G=6
Z=int32(*_u8(a,uint32(d+G)))
*_u8(a,uint32(c+G))=uint8(Z)
H=7
aa=int32(*_u8(a,uint32(d+H)))
*_u8(a,uint32(c+H))=uint8(aa)
I=8
J=d+I
if J!=f{c=c+I
d=J
goto o
}
goto c
goto c
}
func Fn35379(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var G,k,b,H,I,J,K,as,l,L,N,O,c,d,n,P int32
var o,Q,p,at,R,q,au,S,T,r,s,e,f,g,t,u int32
var h,v,U,V,W,X,Y,w,av,Z,aa,ab,i,ac,ad,ae int32
var x,af,j,y,ag,ah,z,A,ai,aj,ak,al,B,C,D,E int32
var aw,ax,am,an,F,ay,ao,ap,aq,ar,az int32
G=0
k=l1-1
b=k&65535
if b==G{r=l3
s=0
}else{if k&1==0{l=l3
L=k
N=b
}else{H=1
I=b<<(uint(H)%32)
J=int32(*_u16(a,uint32(l0+I)))
K=base.I32_div_u_s(l3,J)
as=l3-K*J
*_u16(a,uint32(l4+I))=uint16(as)
l=K
L=l1-2
N=b-H
}
if l1==2{r=l
s=b
}else{O=N<<1-2
c=l0+O
d=O+l4
n=l
P=L
for{o=2
Q=int32(*_u16(a,uint32(c+o)))
p=base.I32_div_u_s(n,Q)
at=n-p*Q
*_u16(a,uint32(d+o))=uint16(at)
R=int32(*_u16(a,uint32(c)))
q=base.I32_div_u_s(p,R)
au=p-q*R
*_u16(a,uint32(d))=uint16(au)
S=4
T=P-o
if T&65535!=0{c=c-S
d=d-S
n=q
P=T
continue
}
break
break
}
r=q
s=b
}
}
*_u16(a,uint32(l4))=uint16(r)
e=l2
f=l5
g=l6
t=l7
u=l8
h=0
v=G
for{if f!=0{*_i32(a,uint32(f))=e
U=f+4
}else{U=0
}
V=h<<1
W=l4+V
X=int32(*_u16(a,uint32(W)))
if X!=0{Y=X
w=e
for{av=Fn37997(m,w)
a=m.M
Z=1
aa=av+w+Z
ab=Y-Z
if ab&65535!=0{Y=ab
w=aa
continue
}
break
break
}
i=aa
}else{i=e
}
if g!=0{*_i32(a,uint32(g))=i
ac=g+4
}else{ac=0
}
ad=i+1
ae=int32(*_u8(a,uint32(i)))
if ae==0{B=ad
C=t
D=u
E=v
}else{x=ad
af=ae
j=t
y=u
ag=v
for{if y&65535!=0{*_u8(a,uint32(j))=uint8(af)
ah=1
z=j+ah
A=y-ah
}else{z=j
A=0
}
ai=1
aj=ag+ai
ak=int32(*_u8(a,uint32(x)))
al=x+ai
if ak!=0{x=al
af=ak
j=z
y=A
ag=aj
continue
}
break
break
}
B=al
C=z
D=A
E=aj
}
if h!=s{aw=int32(*_u16(a,uint32(l0+V)))
ax=int32(*_u16(a,uint32(W)))
am=aw+(ax^ -1)
if am&65535!=0{an=am
F=B
for{ay=Fn37997(m,F)
a=m.M
ao=1
ap=ay+F+ao
aq=an-ao
if aq&65535!=0{an=aq
F=ap
continue
}
break
break
}
ar=ap
}else{ar=B
}
e=ar
f=U
g=ac
t=C
u=D
h=h+1
v=E
continue
}
break
break
}
if D&65535!=0{az=0
*_u8(a,uint32(C))=uint8(az)
}else{}
return E&65535
}
func Fn35505(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,D,o,e,E,p,f,d,F,q,g,G,r,h,s,t int32
var i,j,u,v,w,b,x,c,y,k,z,l,A,H,B,C int32
var I,J,K,L int32
n=0
*_u16(a,uint32(l0)+4)=uint16(n)
*_i32(a,uint32(l0))=26254004
if l2<=n{goto d
}
if l2<l1{goto e
}
d=l2
f:if uint32(d)<=29{goto g
}
if 2147483637<uint32(d){goto a
}
q=(d<<1+20)& -16
g=Fn34278(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if g==0{goto a
}
r=1
*_i32(a,uint32(g))=r
h=4
s=g+h
*_i32(a,uint32(l0)+16)=s
*_i32(a,uint32(l0)+12)=int32(uint32(q-h)>>(uint(r)%32))
t=s
i=h
h: *_u16(a,uint32(l0)+4)=uint16(i)
if i&2!=0{goto i
}
j=t
j:u=7
v=l2&u
w=0
if uint32(u)<=uint32(l2-1){goto k
}
z=w
l:l=j+z<<1
A=v
m:H=0
*_u16(a,uint32(l))=uint16(H)
B=A-1
if B!=0{l=l+2
A=B
goto m
}
n:C=int32(*_u16(a,uint32(l0)+4))
if uint32(l2)<=1023{goto o
}
*_i32(a,uint32(l0)+8)=l2
J=C|65504
*_u16(a,uint32(l0)+4)=uint16(J)
return l0
a:L=1
*_u16(a,uint32(l0)+4)=uint16(L)
*_i64(a,uint32(l0)+12)=0
return l0
c:K=1
*_u16(a,uint32(l0)+4)=uint16(K)
*_i64(a,uint32(l0)+12)=0
return l0
d:if l1<=29{goto p
}
if 2147483637<uint32(l1){goto c
}
o=(l1<<1+20)& -16
e=Fn34278(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if e==0{goto c
}
p=1
*_i32(a,uint32(e))=p
f=4
*_u16(a,uint32(l0)+4)=uint16(f)
*_i32(a,uint32(l0)+16)=e+f
*_i32(a,uint32(l0)+12)=int32(uint32(o-f)>>(uint(p)%32))
return l0
p:D=2
*_u16(a,uint32(l0)+4)=uint16(D)
return l0
b:return 0
e:d=l1
goto f
g:F= *_i32(a,uint32(l0)+16)
t=F
i=2
goto h
i:j=l0+6
goto j
k:b=j
x=w
q:c=0
*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
y=8
*_u16(a,uint32(b+y))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
k=x+y
if l2&2147483640!=k{b=b+16
x=k
goto q
}
if v==0{goto n
}
z=k
goto l
o:I=C&31|l2<<5
*_u16(a,uint32(l0)+4)=uint16(I)
return l0
}
func Fn35707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,z,e,A,f,k,l,n,s,t,o,u,B,v,C,D int32
var g,p,w,E,F,b,h,q,x,G,H,I,J,K,r,L int32
var i,j,N,O,y,c int32
d=0
z=m.G0
e=z-16
m.G0=e
A= *_i32(a,uint32(l4))
if d<A{c=d
goto a
}
if l2==0{goto d
}
if 0<=l3{goto c
}
*_i32(a,uint32(l4))=1
c=d
a:m.G0=e+16
return c
c:f= *_i32(a,uint32(l1)+8)
if f==0{c=d
goto a
}
if l3<f{goto e
}
if 0<f{goto f
}
g:c=f
goto a
d:if l3==0{goto c
}
*_i32(a,uint32(l4))=1
c=d
goto a
e: *_i32(a,uint32(l4))=15
c=f
goto a
f:k=l2
l=0
n=d
s=f
h:t= *_i32(a,uint32(l1))
if t!=0{goto i
}
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(C+n))
g=D
j:if g&-268435456==1610612736{goto k
}
if 268435455<uint32(g){goto l
}
if g!=0{goto m
}
r=26272368
n:L= *_i32(a,uint32(r))
i=r+4
j=L
b: *_i32(a,uint32(e)+12)=i
Fn35513(m,k,1,e+12,j)
a=m.M
N=m.ExcPending
if N!=0{goto o
}
O= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=O
y=s-1
if y!=0{k=k- -64
l=l+2
n=n+4
s=y
goto h
}
goto g
i:o=int32(*_u16(a,uint32(l+t)))
u= *_i32(a,uint32(l0)+32)
if u<=o{goto p
}
v=o
q:g=v|1610612736
goto j
p:B= *_i32(a,uint32(l0)+28)
v=B+(o-u)
goto q
k:p=g&268435455
w= *_i32(a,uint32(l0)+28)
if p<w{goto r
}
F= *_i32(a,uint32(l0)+8)
b=F+(p-w)<<1
s:h=int32(*_u16(a,uint32(b)))
if h&64512!=56320{goto t
}
if uint32(h)<=57326{goto u
}
if uint32(h)<=57342{goto v
}
I=int32(*_u16(a,uint32(b)+4))
J=int32(*_u16(a,uint32(b)+2))
i=b+6
j=I|J<<16
goto b
r:E= *_i32(a,uint32(l0)+24)
b=E+p<<1
goto s
t:q=0
w:x=q+2
G=int32(*_u16(a,uint32(b+q)))
if G!=0{q=x
goto w
}
i=b
j=(x-2)>>1
goto b
u:i=b+2
j=h&1023
goto b
v:H=int32(*_u16(a,uint32(b)+2))
i=b+4
j=H|h<<16+537985024
goto b
l: *_i32(a,uint32(l4))=17
c=0
goto a
m:K= *_i32(a,uint32(l0)+4)
r=K+g<<2
goto n
o:return 0
}
func Fn36101(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,t,u,v,c,w,f,e,x,g,h,i,j,y,k,z int32
var A,l,B,C,n,D,E,o,F,G,p,H,I,J,K,q int32
var r,L,N,s,O,P,Q,R,b,S,T,U,V int32
d=0
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
c=v-4112
m.G0=c
if l0!=0{goto f
}
Fn37790(m,9260885,9130324,88,8785655)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9560313,9130324,420,9089665)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9260832,9130324,419,9089665)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:Fn37790(m,9560313,9130324,89,8785655)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:w=int32(*_u16(a,uint32(l0)))
if w!=3{goto i
}
switch l1-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
default:case 9:goto c
case 10:goto n
case 11:goto o
case 12:goto p
case 13:goto q
case 14:b=d
goto a
}
s= *_i32(a,uint32(l0)+8)
O= *_i32(a,uint32(s)+8)
P= *_i32(a,uint32(O)+8)
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,s,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
b=Q
a:m.G0=c+4112
return b
q:N= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+16)=N
b=1
goto a
p:r=1
if l2==0{b=r
goto a
}
L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l2))=L
b=r
goto a
o:K=int32(*_u8(a,uint32(l0)+20))
q=1
b=int32(uint32(K)>>(uint(q)%32))&q
goto a
n:J=int32(*_u8(a,uint32(l0)+20))
b=J&1
goto a
c:D= *_i32(a,uint32(l0)+8)
if D==0{goto h
}
E=int32(*_u16(a,uint32(l0)))
if E!=3{goto g
}
r:o= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(o)+8)
G= *_i32(a,uint32(F)+12)
p=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,o,c+16,4096)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if p<0{goto s
}
d:if p==4096{goto c
}
b=1
goto a
m:k= *_i32(a,uint32(l0)+12)
z=Fn14043(m,k,3,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if l2!=0{goto t
}
l=0
u: *_i32(a,uint32(c))=z&-5|l
B=Fn14043(m,k,4,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto v
}
n=1
w:b=n
goto a
k:y= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+12)=y
b=1
goto a
j:h= *_i32(a,uint32(l0)+12)
if l2!=0{goto x
}
y:i= -1
if h==i{goto z
}
j=1
A:b=j
goto a
l:f= *_i32(a,uint32(l0)+8)
if f==0{b=d
goto a
}
e=f
B:x= *_i32(a,uint32(e)+8)
if l2==x{b=1
goto a
}
g= *_i32(a,uint32(e)+16)
if g!=0{e=g
goto B
}
b=d
goto a
x: *_i32(a,uint32(l2))=h
goto y
z:j=i
goto A
b:return 0
t:l=4
goto u
v:n= -1
goto w
s:I= *(*int32)(unsafe.Add(a,_consts[42]))
if I==27{goto r
}
goto d
goto d
}
func Fn36915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aa,b,d,ab,c,ac,P,Q,j,G,k,ad,H,l,R,I int32
var ae,af,S,ag,ah,T,ai,U,V,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,J,W,K,L,N,az,aA int32
var aB,aC,aD,aE,aF,aG,O,n,aH,aI,aJ,aK,o,p,q,aL int32
var r,s,e,aM,t,u,aN,v,w,aO,x,y,z,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,X,a5,a6 int32
var a7,a8,A,g,B,a9,C,h,f,ba,D,bb,E,bc,F,i int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int64
var bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,Y,Z int64
aa=m.G0
b=aa-304
m.G0=b
d=b- -64
ab=m.G0
c=ab-176
m.G0=c
ac= *_i32(a,uint32(l3))
*_i32(a,uint32(c))=ac
P=4
bt= *_i64(a,uint32(l3+P))
*_i64(a,uint32(c)+4)=bt
Q= *_i32(a,uint32(l3+12))
*_i32(a,uint32(c)+12)=Q
j=c
G=Q
k=P
for{if k&3!=0{T=G
}else{ad=int32(*_u8(a,uint32(int32(uint32(k)>>2))+uint32(_consts[138])))
H=24
l=base.I32_rotl(G,H)
R=8
I=255
ae=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(R)%32))&I)+uint32(_consts[139])))
af=int32(*_u8(a,uint32(l&I)+uint32(_consts[139])))
S=16
ag=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(S)%32))&I)+uint32(_consts[139])))
ah=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(H)%32)))+uint32(_consts[139])))
T=ad^(ae<<(uint(R)%32)|af|ag<<(uint(S)%32)|ah<<(uint(H)%32))
}
ai= *_i32(a,uint32(j))
U=T^ai
*_i32(a,uint32(j+16))=U
V=k+1
if V!=44{j=j+4
G=U
k=V
continue
}
break
break
}
aj= *_i32(a,uint32(c))
*_i32(a,uint32(d))=aj
bu= *_i64(a,uint32(c)+4)
*_i64(a,uint32(d+4))=bu
bv= *_i64(a,uint32(c)+12)
*_i64(a,uint32(d+12))=bv
bw= *_i64(a,uint32(c)+20)
*_i64(a,uint32(d+20))=bw
bx= *_i64(a,uint32(c)+28)
*_i64(a,uint32(d+28))=bx
by= *_i64(a,uint32(c)+36)
*_i64(a,uint32(d+36))=by
bz= *_i64(a,uint32(c)+44)
*_i64(a,uint32(d+44))=bz
bA= *_i64(a,uint32(c)+52)
*_i64(a,uint32(d+52))=bA
ak= *_i32(a,uint32(c)+60)
*_i32(a,uint32(d+60))=ak
al= *_i32(a,uint32(c)+64)
*_i32(a,uint32(d- -64))=al
bB= *_i64(a,uint32(c)+68)
*_i64(a,uint32(d+68))=bB
bC= *_i64(a,uint32(c)+76)
*_i64(a,uint32(d+76))=bC
bD= *_i64(a,uint32(c)+84)
*_i64(a,uint32(d+84))=bD
bE= *_i64(a,uint32(c)+92)
*_i64(a,uint32(d+92))=bE
bF= *_i64(a,uint32(c)+100)
*_i64(a,uint32(d+100))=bF
bG= *_i64(a,uint32(c)+108)
*_i64(a,uint32(d+108))=bG
bH= *_i64(a,uint32(c)+116)
*_i64(a,uint32(d+116))=bH
am= *_i32(a,uint32(c)+124)
*_i32(a,uint32(d+124))=am
an= *_i32(a,uint32(c)+128)
*_i32(a,uint32(d+128))=an
ao= *_i32(a,uint32(c)+132)
*_i32(a,uint32(d+132))=ao
ap= *_i32(a,uint32(c)+136)
*_i32(a,uint32(d+136))=ap
aq= *_i32(a,uint32(c)+140)
*_i32(a,uint32(d+140))=aq
ar= *_i32(a,uint32(c)+144)
*_i32(a,uint32(d+144))=ar
as= *_i32(a,uint32(c)+148)
*_i32(a,uint32(d+148))=as
at= *_i32(a,uint32(c)+152)
*_i32(a,uint32(d+152))=at
au= *_i32(a,uint32(c)+156)
*_i32(a,uint32(d+156))=au
av= *_i32(a,uint32(c)+160)
*_i32(a,uint32(d+160))=av
aw= *_i32(a,uint32(c)+164)
*_i32(a,uint32(d+164))=aw
ax= *_i32(a,uint32(c)+168)
*_i32(a,uint32(d+168))=ax
ay= *_i32(a,uint32(c)+172)
*_i32(a,uint32(d+172))=ay
m.G0=c+176
bI= *_i64(a,uint32(l2))
*_i64(a,uint32(l0))=bI
J=int32(*_u16(a,uint32(l2+2)))
W=4
K=int32(*_u16(a,uint32(l2+W)))
L=int32(*_u16(a,uint32(l2)))
N=int32(*_u16(a,uint32(l2+6)))
az= *_i32(a,uint32(l1+12))
aA= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+300)=N^(az^aA)
aB= *_i32(a,uint32(l1+8))
aC= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+296)=K^(aB^aC)
aD= *_i32(a,uint32(l1+W))
aE= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+292)=J^(aD^aE)
aF= *_i32(a,uint32(l1))
aG= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+288)=L^(aF^aG)
O=0
for{n=b- -64+O
aH= *_i32(a,uint32(n+20))
*_i32(a,uint32(b)+260)=aH^J
aI= *_i32(a,uint32(n+16))
*_i32(a,uint32(b)+256)=aI^L
aJ= *_i32(a,uint32(n+28))
*_i32(a,uint32(b)+268)=aJ^N
aK= *_i32(a,uint32(n+24))
*_i32(a,uint32(b)+264)=aK^K
bJ= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+48)=bJ
bK= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+56)=bK
bL= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+32)=bL
bM= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+40)=bM
o=b+272
p=b+48
q=b+32
aL= *_i32(a,uint32(q))
r= *_i32(a,uint32(p)+12)
s=22
e=1020
aM= *_i32(a,uint32(int32(uint32(r)>>(uint(s)%32))&e)+uint32(_consts[140]))
t= *_i32(a,uint32(p)+8)
u=14
aN= *_i32(a,uint32(int32(uint32(t)>>(uint(u)%32))&e)+uint32(_consts[141]))
v= *_i32(a,uint32(p)+4)
w=6
aO= *_i32(a,uint32(int32(uint32(v)>>(uint(w)%32))&e)+uint32(_consts[142]))
x= *_i32(a,uint32(p))
y=255
z=2
aP= *_i32(a,uint32(x&y<<(uint(z)%32))+uint32(_consts[143]))
*_i32(a,uint32(o))=aL^(aM^(aN^(aO^aP)))
aQ= *_i32(a,uint32(q)+4)
aR= *_i32(a,uint32(int32(uint32(x)>>(uint(s)%32))&e)+uint32(_consts[140]))
aS= *_i32(a,uint32(int32(uint32(r)>>(uint(u)%32))&e)+uint32(_consts[141]))
aT= *_i32(a,uint32(int32(uint32(t)>>(uint(w)%32))&e)+uint32(_consts[142]))
aU= *_i32(a,uint32(v&y<<(uint(z)%32))+uint32(_consts[143]))
*_i32(a,uint32(o)+4)=aQ^(aR^(aS^(aT^aU)))
aV= *_i32(a,uint32(q)+8)
aW= *_i32(a,uint32(int32(uint32(v)>>(uint(s)%32))&e)+uint32(_consts[140]))
aX= *_i32(a,uint32(int32(uint32(x)>>(uint(u)%32))&e)+uint32(_consts[141]))
aY= *_i32(a,uint32(int32(uint32(r)>>(uint(w)%32))&e)+uint32(_consts[142]))
aZ= *_i32(a,uint32(t&y<<(uint(z)%32))+uint32(_consts[143]))
*_i32(a,uint32(o)+8)=aV^(aW^(aX^(aY^aZ)))
a0= *_i32(a,uint32(q)+12)
a1= *_i32(a,uint32(int32(uint32(t)>>(uint(s)%32))&e)+uint32(_consts[140]))
a2= *_i32(a,uint32(int32(uint32(v)>>(uint(u)%32))&e)+uint32(_consts[141]))
a3= *_i32(a,uint32(int32(uint32(x)>>(uint(w)%32))&e)+uint32(_consts[142]))
a4= *_i32(a,uint32(r&y<<(uint(z)%32))+uint32(_consts[143]))
*_i32(a,uint32(o)+12)=a0^(a1^(a2^(a3^a4)))
bN= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+296)=bN
bO= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+288)=bO
X=O+16
if X!=144{O=X
continue
}
break
break
}
a5= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b)+244)=a5^J
a6= *_i32(a,uint32(b)+224)
*_i32(a,uint32(b)+240)=a6^L
a7= *_i32(a,uint32(b)+236)
*_i32(a,uint32(b)+252)=a7^N
a8= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+248)=a8^K
bP= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+16)=bP
bQ= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+24)=bQ
bR= *_i64(a,uint32(b)+240)
*_i64(a,uint32(b))=bR
bS= *_i64(a,uint32(b)+248)
*_i64(a,uint32(b)+8)=bS
A=b+272
g=16
B=b+g
a9= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+4)
h=8
f=255
ba=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(h)%32))&f)+uint32(_consts[139])))
D= *_i32(a,uint32(B))
bb=int32(*_u8(a,uint32(D&f)+uint32(_consts[139])))
E= *_i32(a,uint32(B)+8)
bc=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(g)%32))&f)+uint32(_consts[139])))
F= *_i32(a,uint32(B)+12)
i=24
bd=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(i)%32)))+uint32(_consts[139])))
*_i32(a,uint32(A))=a9^(ba<<(uint(h)%32)|bb|bc<<(uint(g)%32)|bd<<(uint(i)%32))
be= *_i32(a,uint32(b)+4)
bf=int32(*_u8(a,uint32(C&f)+uint32(_consts[139])))
bg=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(h)%32))&f)+uint32(_consts[139])))
bh=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(g)%32))&f)+uint32(_consts[139])))
bi=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(i)%32)))+uint32(_consts[139])))
*_i32(a,uint32(A)+4)=be^(bf|bg<<(uint(h)%32)|bh<<(uint(g)%32)|bi<<(uint(i)%32))
bj= *_i32(a,uint32(b)+8)
bk=int32(*_u8(a,uint32(E&f)+uint32(_consts[139])))
bl=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(h)%32))&f)+uint32(_consts[139])))
bm=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(g)%32))&f)+uint32(_consts[139])))
bn=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[139])))
*_i32(a,uint32(A)+8)=bj^(bk|bl<<(uint(h)%32)|bm<<(uint(g)%32)|bn<<(uint(i)%32))
bo= *_i32(a,uint32(b)+12)
bp=int32(*_u8(a,uint32(F&f)+uint32(_consts[139])))
bq=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(h)%32))&f)+uint32(_consts[139])))
br=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(g)%32))&f)+uint32(_consts[139])))
bs=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(i)%32)))+uint32(_consts[139])))
*_i32(a,uint32(A)+12)=bo^(bp|bq<<(uint(h)%32)|br<<(uint(g)%32)|bs<<(uint(i)%32))
Y= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+296)=Y
Z= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+288)=Z
*_i64(a,uint32(l0+16))=Y
*_i64(a,uint32(l0+8))=Z
m.G0=b+304
return
}
func Fn37030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var d,c,f,a,u,o,A,v,B,C,D,E,F,G,j,H int32
var ah,I,k,i,p,J,w,K,L,N,O,P,Q,ai,R,S int32
var T,U,aj,V,W,X,Y,Z,x,y,aa,ab,z,l,n,q int32
var r,ac,g,e,h,ad,ae,af,ag,s,t int32
d=0
if l3!=0{goto f
}
ad=0
if l6==ad{s=d
t=ad
goto b
}
ae=d
af=d
ag=d
g: *(*int32)(unsafe.Add(b,uint32(l6)))=l2+ae
s=af
t=ag
b:if l5!=0{goto h
}
i:return t
f:c=d
f=d
a=d
u=d
j:o=int32(*(*uint8)(unsafe.Add(b,uint32(l2+c))))
A=255
v=(o&223-55)&A
B=65526
C=8
D=int32(uint32(v+B^(v+65520))>>(uint(C)%32))
E=o^48
F=int32(uint32(E+B)>>(uint(C)%32))
if(D|F)&A==0{goto k
}
if uint32(l1)<=uint32(a){X=c
Y=f
goto d
}
U=v&D|F&E
if f&255==0{V=c
W=U
goto e
}
aj=U|u
*(*uint8)(unsafe.Add(b,uint32(l0+a)))=uint8(aj)
Z=c
x=f^ -1
y=a+1
aa=u
l:ab=1
z=Z+ab
if uint32(z)<uint32(l3){c=z
f=x
a=y
u=aa
goto j
}
l=z
n=ab
q=x
r=y
c:if q&255!=0{goto m
}
if n!=0{goto n
}
ac=0
o:g=l
e=ac
h=n-1
a:if l6!=0{ae=g
af=e
ag=h
goto g
}
if l3==g{s=e
t=h
goto b
}
*(*int32)(unsafe.Add(b,_consts[42]))=28
s=e
t= -1
goto b
d: *(*int32)(unsafe.Add(b,_consts[42]))=68
l=X
n=0
q=Y
r=a
goto c
p:X=i
Y=0
goto d
e:Z=V
x=255
y=a
aa=W<<4
goto l
q:if uint32(l1)<=uint32(a){goto p
}
V=i
W=w&N|O&P
goto e
k:G=1
if l4==0{l=c
n=G
q=f
r=a
goto c
}
if f&255!=0{l=c
n=G
q=f
r=a
goto c
}
j=0
H=Fn37989(m,l4,o)
b=m.M
ah=int32(*(*uint8)(unsafe.Add(b,uint32(H))))
if ah==o&255{goto r
}
I=j
s:if I==0{g=c
e=a
h=j
goto a
}
k=c+1
if uint32(l3)<=uint32(k){goto t
}
i=k
u:p=int32(*(*uint8)(unsafe.Add(b,uint32(l2+i))))
J=255
w=(p&223-55)&J
K=65526
L=8
N=int32(uint32(w+K^(w+65520))>>(uint(L)%32))
O=p^48
P=int32(uint32(O+K)>>(uint(L)%32))
if(N|P)&J!=0{goto q
}
Q=Fn37989(m,l4,p)
b=m.M
ai=int32(*(*uint8)(unsafe.Add(b,uint32(Q))))
if ai==p&255{goto v
}
R=0
w:if R==0{g=i
e=a
h=j
goto a
}
S=i+1
if uint32(S)<uint32(l3){i=S
goto u
}
if uint32(k)<uint32(l3){goto x
}
T=k
y:g=T
e=a
h=j
goto a
r:I=H
goto s
t:g=k
e=a
h=j
goto a
v:R=Q
goto w
x:T=l3
goto y
m: *(*int32)(unsafe.Add(b,_consts[42]))=28
g=l-1
e=0
h= -1
goto a
n:ac=r
goto o
h: *(*int32)(unsafe.Add(b,uint32(l5)))=s
goto i
}
func Fn37440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var w,Y,Z,aa,e,ab,x,y,z,A,B,C,b,D,l,E int32
var ac,ad,ae,c,r,F,f,d,G,H,af,ag,h,ah,I,J int32
var K,ai,aj,ak,al,L,n,j,N,O,P,s,Q,R,S,am int32
var an,ao,T,k,ap,aq,U,g,i,ar,as,at int32
var o,au,p,V,av,aw,W,X,t,u,v,q int64
w=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
m.G0=aa-32
o= -1
if l0==0{v=o
goto d
}
if l1==0{goto k
}
e=Fn37997(m,l1)
a=m.M
if 65536<=uint32(e){goto l
}
if l2&2112!=0{f=l1
d=w
goto e
}
ab=int32(*_u8(a,uint32(l1)))
if ab==0{f=l1
d=w
goto e
}
if e!=0{goto m
}
n:c=0
b:if c==0{v=o
goto d
}
r=0
F=Fn37517(m,c,r,r,l3)
a=m.M
if F==r{i=c
u=o
goto f
}
f=F
d=c
e:if l2&195!=0{goto o
}
L=18
n= *_i32(a,uint32(l0)+92)
if n==0{g=L
goto a
}
if f==0{g=L
goto a
}
j=9
aw= *_i64(a,uint32(n)+8)
if aw==0{g=j
goto a
}
N=int32(*_u8(a,uint32(f)))
if N==0{goto p
}
O=N
P=5381
s=f+1
q:Q=P*33+O&255
R=int32(*_u8(a,uint32(s)))
if R!=0{O=R
P=Q
s=s+1
goto q
}
S=Q
r:am= *_i32(a,uint32(n)+16)
an= *_i32(a,uint32(n))
ao=base.I32_rem_u_s(S,an)
T= *_i32(a,uint32(am+ao<<2))
if T==0{g=j
goto a
}
k=T
s:ap= *_i32(a,uint32(k))
aq=Fn37990(m,f,ap)
a=m.M
if aq==0{goto t
}
U= *_i32(a,uint32(k)+24)
if U!=0{k=U
goto s
}
g=j
a:if l3!=0{goto u
}
v:t= -1
g:i=d
u=t
f:if i!=0{goto w
}
x:v=u
d:q=v
c:at=m.G0
m.G0=at+32
return q
j:base.Wasm_trap_unreachable()
for{}
k:if l3!=0{goto y
}
z:q= -1
goto c
y: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=18
goto z
l:if l3!=0{goto A
}
B:q= -1
goto c
A: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=18
goto B
m:x=1
y=int32(uint32(l2)>>11)&3
switch y-x{case 0:goto C
case 1:goto D
case 2:goto E
default:B=x
C=y
}
F:b=Fn38022(m,20)
a=m.M
if b==0{goto G
}
l=Fn38022(m,e+1)
a=m.M
*_i32(a,uint32(b))=l
if l==0{goto H
}
if e!=0{goto I
}
J:E=0
*_i32(a,uint32(b)+16)=E
*_i64(a,uint32(b)+8)=0
*_u16(a,uint32(b)+4)=uint16(e)
*_u8(a,uint32(e+l))=uint8(E)
if B!=0{goto K
}
ac=Fn37525(m,b,C)
a=m.M
if ac!=5{goto L
}
ad= *_i32(a,uint32(b))
Fn38023(m,ad)
a=m.M
ae= *_i32(a,uint32(b)+12)
Fn38023(m,ae)
a=m.M
Fn38023(m,b)
a=m.M
Fn37398(m,l3,18,0)
a=m.M
goto n
h:B=0
C=A
goto F
C:A=2
goto h
E:z=0
Fn37398(m,l3,18,z)
a=m.M
c=z
goto b
D:A=4
goto h
G:D=0
Fn37398(m,l3,14,D)
a=m.M
c=D
goto b
H:Fn38023(m,b)
a=m.M
c=0
goto b
I:base.MemoryCopy(m,l,l1,e)
goto J
K:c=b
goto b
L:c=b
goto b
o:au= *_i64(a,uint32(l0)+48)
if au!=0{goto M
}
N:if l3!=0{goto O
}
P:i=d
u=o
goto f
M:if l2&1!=0{goto Q
}
G=11598
R:p=0
S:H=Fn37387(m,l0,p,l2,l3)
a=m.M
if H==0{goto T
}
af= *_i32(a,uint32(H)+48)
ag=Fn37517(m,af,0,l2,l3)
a=m.M
h=ag
U:if h==0{goto i
}
if l2&2!=0{goto V
}
K=h
W:ai=m.T0[G].(func(*base.Module,int32,int32)int32)(m,f,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto X
}
if ai!=0{goto i
}
if l3!=0{goto Y
}
Z:if d!=0{goto aa
}
ab:q=p
goto c
Q:G=23624
goto R
i:V=p+1
av= *_i64(a,uint32(l0)+48)
if uint64(V)<uint64(av){p=V
goto S
}
goto N
T:h=0
goto U
V:ah=Fn37997(m,h)
a=m.M
I=Fn37984(m,h,47,ah+1)
a=m.M
if I!=0{goto ac
}
J=h
ad:K=J
goto W
ac:J=I+1
goto ad
X:return 0
Y: *_i64(a,uint32(l3))=0
goto Z
aa:ak= *_i32(a,uint32(d))
Fn38023(m,ak)
a=m.M
al= *_i32(a,uint32(d)+12)
Fn38023(m,al)
a=m.M
Fn38023(m,d)
a=m.M
goto ab
O: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=9
goto P
p:S=5381
goto r
t:if l2&8!=0{goto ae
}
X= *_i64(a,uint32(k)+16)
if X== -1{g=j
goto a
}
t=X
goto g
ae:W= *_i64(a,uint32(k)+8)
if W== -1{g=j
goto a
}
t=W
goto g
u: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=g
goto v
w:ar= *_i32(a,uint32(i))
Fn38023(m,ar)
a=m.M
as= *_i32(a,uint32(i)+12)
Fn38023(m,as)
a=m.M
Fn38023(m,i)
a=m.M
goto x
}
func Fn37494(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var e,I,J,K,L,N,O,aB,p,P,Q,R,aC,u,S,T int64
var aD,c int64
var aE,b,d,U,aF,aG,h,v,aH,aI,q,V,r,aJ,W,aK int32
var X,aL,aM,aN,aO,i,Y,aP,aQ,Z,w,x,aR,j,y,z int32
var aa,ab,ac,ad,aS,s,ae,k,aT,af,aU,ag,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,A,ah,B,C,f,ai,a4,aj,ak,al,a5 int32
var am,a6,a7,a8,a9,ba,bb,D,an,bc,bd,E,be,l,ao,bf int32
var bg,ap,g,bh,n,F,G,aq,ar,as,at,bi,t,au,o,bj int32
var av,bk,aw,bl,bm,bn,bo,ax,bp,ay,H,az,aA,bq,br,bs int32
var bt int32
e=0
aE=m.G0
b=aE-112
m.G0=b
switch l4{case 0:goto g
case 1:goto h
case 2:c=e
goto a
case 3:goto i
case 4:goto j
case 5:goto k
default:case 14:goto l
}
aD=Fn37489(m,l0,l2,l3,l4)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
c=aD
a:m.G0=b+112
return c
k:if l1==0{c=e
goto a
}
bs= *_i32(a,uint32(l1))
Fn38023(m,bs)
a=m.M
Fn38023(m,l1)
a=m.M
c=e
goto a
j:aA=l1+16
if 8<=uint64(l3){goto m
}
T= -1
n:c=T
goto a
l: *_i32(a,uint32(b+24))= -1
ax=16
*_i64(a,uint32(b+ax))=85899345925
*_i64(a,uint32(b)+8)=17179869187
*_i64(a,uint32(b))=8589934593
bp=m.G0
ay=bp-ax
*_i32(a,uint32(ay)+12)=b
H=b
u=int64(1)<<(uint(base.I64_extend_i32_u(int32(0)))%64)
o:az=H+4
*_i32(a,uint32(ay)+12)=az
S=int64(*_i32(a,uint32(H)))
if 0<=S{H=az
u=u|int64(1)<<(uint(S)%64)
goto o
}
c=u
goto a
i:bo=0
*_u16(a,uint32(l2)+54)=uint16(bo)
R= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=R|128
if R&8==0{c=e
goto a
}
aC= *_i64(a,uint32(l2)+32)
*_i64(a,uint32(l2)+32)=aC-12
c=e
goto a
h:p=Fn37497(m,l0,l2,l3)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if p<0{goto p
}
g=l1+4
bh=m.G0
n=bh-16
m.G0=n
if p!=0{goto q
}
r:m.G0=n+16
c=p
goto a
g:d=l1+4
*_i32(a,uint32(d)+8)=878082192
*_i64(a,uint32(d))=2541551403134113400
U= *_i32(a,uint32(l1))
aF=Fn37997(m,U)
a=m.M
I=base.I64_extend_i32_u(aF)
aG=m.G0
h=aG-16
m.G0=h
if I!=0{goto s
}
t:m.G0=h+16
L=Fn37497(m,l0,b+100,12)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if L<0{goto u
}
if L!=12{goto v
}
x=b+100
aR=m.G0
j=aR-16
m.G0=j
y=x
N=12
z=x
w:aa=int32(*_u8(a,uint32(y)))
if x!=0{goto x
}
ad=aa
y: *_u8(a,uint32(j)+15)=uint8(ad)
aS= *_i32(a,uint32(d))
s= -1
ae=j+15
k=1
aT=Fn14991(m,aS^s,ae,k)
a=m.M
af=aT^s
*_i32(a,uint32(d))=af
aU= *_i32(a,uint32(d)+4)
ag=(aU+af&255)*134775813+k
*_i32(a,uint32(d)+4)=ag
aV=int32(uint32(ag)>>24)
*_u8(a,uint32(j)+15)=uint8(aV)
aW= *_i32(a,uint32(d)+8)
aX=Fn14991(m,aW^s,ae,k)
a=m.M
*_i32(a,uint32(d)+8)=aX^s
O=N-1
if O!=0{y=y+k
N=O
z=z+k
goto w
}
m.G0=j+16
aY=Fn37502(m,l0,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if aY<0{c=e
goto a
}
a0=int32(*_u8(a,uint32(b)+32))
if a0&32==0{c=e
goto a
}
a1=Fn37483(m,l0,b+28)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1<=0{goto z
}
A:an=int32(*_u8(a,uint32(b)+111))
bc=int32(*_u8(a,uint32(b)+29))
if an==bc{c=e
goto a
}
bd=int32(*_u8(a,uint32(b)+83))
if bd==an{c=e
goto a
}
E=l1+16
if E!=0{goto B
}
c:c= -1
goto a
s:v=U
J=I
C:aH=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(h)+15)=uint8(aH)
aI= *_i32(a,uint32(d))
q= -1
V=h+15
r=1
aJ=Fn14991(m,aI^q,V,r)
a=m.M
W=aJ^q
*_i32(a,uint32(d))=W
aK= *_i32(a,uint32(d)+4)
X=(aK+W&255)*134775813+r
*_i32(a,uint32(d)+4)=X
aL=int32(uint32(X)>>24)
*_u8(a,uint32(h)+15)=uint8(aL)
aM= *_i32(a,uint32(d)+8)
aN=Fn14991(m,aM^q,V,r)
a=m.M
*_i32(a,uint32(d)+8)=aN^q
K=J-1
if K!=0{v=v+r
J=K
goto C
}
goto t
b:return 0
u:i=l1+16
if l0==0{goto D
}
Y=Fn37471(m,l0)
a=m.M
if i==0{goto d
}
aP= *_i32(a,uint32(Y))
*_i32(a,uint32(i))=aP
aQ= *_i32(a,uint32(Y)+4)
Z=aQ
E: *_i32(a,uint32(i)+4)=Z
d:c= -1
goto a
D:if i==0{goto d
}
*_i32(a,uint32(i))=18
Z=0
goto E
v:w=l1+16
if w!=0{goto F
}
G:c= -1
goto a
F: *_i32(a,uint32(w)+4)=0
*_i32(a,uint32(w))=17
goto G
x:ab= *_i32(a,uint32(d)+8)
ac=aa^int32(uint32((ab&65533^3)*(ab|2))>>8)
*_u8(a,uint32(z))=uint8(ac)
ad=ac
goto y
z:a3=int32(*_u8(a,uint32(b)+32))
if a3&16==0{c=e
goto a
}
aB= *_i64(a,uint32(b)+72)
A=b+28
ah=l1+16
B=m.G0
C=B+ -64
m.G0=C
*_i64(a,uint32(C)+56)=aB
f=Fn37817(m,B+-8,B+-56)
a=m.M
if f==0{goto H
}
aj= *_i32(a,uint32(f)+20)
if aj<=79{goto I
}
al=aj
J:a5= *_i32(a,uint32(f)+4)
am=5
a6= *_i32(a,uint32(f)+8)
a7= *_i32(a,uint32(f))
a8=a5<<(uint(am)%32)+a6<<11+int32(uint32(a7)>>1)
*_u16(a,uint32(A))=uint16(a8)
a9= *_i32(a,uint32(f)+12)
ba= *_i32(a,uint32(f)+16)
bb=a9+(al<<9+ba<<(uint(am)%32))+24608
*_u16(a,uint32(A)+2)=uint16(bb)
D=0
e:m.G0=C- -64
if D<0{goto c
}
goto A
H: *_i32(a,uint32(A))=2162688
ai= -1
if ah==0{D=ai
goto e
}
a4= *(*int32)(unsafe.Add(a,_consts[42]))
Fn37398(m,ah,18,a4)
a=m.M
D=ai
goto e
I:ak=80
*_i32(a,uint32(f)+20)=ak
al=ak
goto J
B: *_i32(a,uint32(E)+4)=0
*_i32(a,uint32(E))=27
goto c
p:l=l1+16
if l0==0{goto K
}
ao=Fn37471(m,l0)
a=m.M
if l==0{goto f
}
bf= *_i32(a,uint32(ao))
*_i32(a,uint32(l))=bf
bg= *_i32(a,uint32(ao)+4)
ap=bg
L: *_i32(a,uint32(l)+4)=ap
f:c= -1
goto a
K:if l==0{goto f
}
*_i32(a,uint32(l))=18
ap=0
goto L
q:F=l2
P=p
G=l2
M:aq=int32(*_u8(a,uint32(F)))
if l2!=0{goto N
}
at=aq
O: *_u8(a,uint32(n)+15)=uint8(at)
bi= *_i32(a,uint32(g))
t= -1
au=n+15
o=1
bj=Fn14991(m,bi^t,au,o)
a=m.M
av=bj^t
*_i32(a,uint32(g))=av
bk= *_i32(a,uint32(g)+4)
aw=(bk+av&255)*134775813+o
*_i32(a,uint32(g)+4)=aw
bl=int32(uint32(aw)>>24)
*_u8(a,uint32(n)+15)=uint8(bl)
bm= *_i32(a,uint32(g)+8)
bn=Fn14991(m,bm^t,au,o)
a=m.M
*_i32(a,uint32(g)+8)=bn^t
Q=P-1
if Q!=0{F=F+o
P=Q
G=G+o
goto M
}
goto r
N:ar= *_i32(a,uint32(g)+8)
as=aq^int32(uint32((ar&65533^3)*(ar|2))>>8)
*_u8(a,uint32(G))=uint8(as)
at=as
goto O
m:bq= *_i32(a,uint32(aA))
*_i32(a,uint32(l2))=bq
br= *_i32(a,uint32(aA)+4)
*_i32(a,uint32(l2)+4)=br
T=8
goto n
}
func Fn37813(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var u,v,w,X,c,x,Y,d,j,y,Z,e,k,z,aa,f int32
var b,l,n,A,o,B,C,D,p,E,g,F,ab,G,H,I int32
var J,K,h,ac,L,N,ad,O,q int32
var P,Q,R,r,s,S,t,i,T,U,V,W int64
_=X
u= -1
if uint64(l0-67908586878892801)<18310926899920143615{q=u
}else{v=3
P=l0-951868800
Q=86400
R=base.I64_div_s(P,Q)
r=P-R*Q
s=r>>63+R
S=146097
t=base.I64_div_s(s,S)
i=s-t*S
w=base.I32_wrap_i64(i)
X=base.B2i32(i<0)
if i<0{c=w+146097
}else{c=w
}
x=36524
Y=base.I32_div_u_s(c,x)
if uint32(c-146096)<uint32(x){d=v
}else{d=Y
}
j=d*-36524+c
y=1461
Z=base.I32_div_s(j,y)
if uint32(j-36525)<uint32(y){e=24
}else{e=Z
}
k=e*-1461+j
z=365
aa=base.I32_div_s(k,z)
if uint32(k-1460)<uint32(z){f=v
}else{f=aa
}
b=f*-365+k
T=base.I64_rem_s(s+3,int64(7))
U=32
if i<0{V=(t<<(uint(U)%64)-4294967296)>>(uint(U)%64)
}else{V=t
}
l=0
if f!=0{n=l
}else{if e!=0{n=1
}else{n=base.B2i32(d==0)
}
}
A=31
if A<=b{o=l
B=b
C=A
for{D=o+1
p=B-C
E=int32(*_i8(a,uint32(o)+uint32(_consts[144])))
if E<=p{o=D
B=p
C=E
continue
}
break
break
}
g=D
F=p
}else{g=l
F=b
}
ab=base.B2i32(9<uint32(g))
W=base.I64_extend_i32_s(d*100+e<<2+f)+V*400+base.I64_extend_i32_u(ab)
if uint64(W-2147483548)<18446744069414584320{q=u
}else{G=306
if b<G{H=b+n+59
}else{H=b-G
}
*_i32(a,uint32(l1)+28)=H
I=base.I32_wrap_i64(T)
if T<0{J=I+7
}else{J=I
}
*_i32(a,uint32(l1)+24)=J
*_i32(a,uint32(l1)+12)=F+1
K=base.I32_wrap_i64(r)
if r<0{h=K+86400
}else{h=K
}
ac=base.I32_div_u_s(h,int32(3600))
*_i32(a,uint32(l1)+8)=ac
*_i32(a,uint32(l1)+20)=base.I32_wrap_i64(W)+100
L=60
N=base.I32_div_u_s(h,L)
ad=base.I32_rem_u_s(N,L)
*_i32(a,uint32(l1)+4)=ad
if 9<uint32(g){O= -10
}else{O=2
}
*_i32(a,uint32(l1)+16)=O+g
*_i32(a,uint32(l1))=h-N*60
q=0
}
}
return q
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
