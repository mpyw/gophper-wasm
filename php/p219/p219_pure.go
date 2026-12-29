//go:build !arm64 && !amd64

package p219
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p218"
"unsafe"
)
func Fn473(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,f,j,k,l,n,b,o,p,q,r,c,s,t int32
var u,v,d,w,x,y,z,e,A,B,C,D int32
_=k
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(i-8))
if f==0{goto c
}
n= *_i32(a,uint32(f))
switch n-769{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:j= *(*int32)(unsafe.Add(a,_consts[0]))
k=Fn11970(m,j,9019099,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
d:e=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+16)=7
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
B=0
*_u8(a,uint32(e)+27)=uint8(B)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
C= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(e)+20)=C
D= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(e)+23)=D
return
e:d=Fn11437(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=7
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
x=0
*_u8(a,uint32(d)+27)=uint8(x)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
y= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(d)+20)=y
z= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(d)+23)=z
return
f:c=Fn11437(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=7
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
t=0
*_u8(a,uint32(c)+27)=uint8(t)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
u= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(c)+20)=u
v= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(c)+23)=v
return
g:b=Fn11437(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=7
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
p=0
*_u8(a,uint32(b)+27)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
q= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(b)+20)=q
r= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+23)=r
return
}
func Fn493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var k,b,l,i,e,j,n,o,p,c,d,f,g,q,r,s int32
var t,u,v,w,x,h int32
k=m.G0
b=k-96
m.G0=b
if l1==0{goto e
}
if l4!=0{goto f
}
e=l0
j=l1
g:n=Fn37997(m,e)
a=m.M
if n!=j{goto h
}
o=Fn10879(m,e,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto i
}
c=8827720
d=2
j:if l3==0{goto k
}
if l5==0{goto c
}
if l6==0{goto c
}
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=l6
Fn494(m,l3,d,8616378,b+32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:h=0
d:m.G0=b+96
return h
e:l=0
*_u8(a,uint32(l2))=uint8(l)
h=1
goto d
l: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=g
Fn10898(m,0,2,8612410,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
i:v=Fn10881(m,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
h=1
goto d
f:if uint32(l1)<8{goto b
}
i=7
e=l0+i
j=l1-i
goto g
h:c=8582139
d=1
goto j
a:return 0
k:if l5!=0{goto m
}
f=8714980
n:if l6!=0{goto o
}
g=8707918
p:if l7==0{goto l
}
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=g
Fn11193(m,l7,0,2,1,19,8612410,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
m:f=8778614
goto n
o:g=l6
goto p
c:if l5!=0{goto q
}
if l6!=0{goto r
}
*_i32(a,uint32(b)+80)=c
Fn494(m,l3,d,8635152,b+80)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
q: *_i32(a,uint32(b)+48)=c
Fn494(m,l3,d,8616388,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
r: *_i32(a,uint32(b)+68)=c
*_i32(a,uint32(b)+64)=l6
Fn494(m,l3,d,8612464,b- -64)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn659(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,c,h,i,e,f,j,k,l,n,o,p,q,r,s int32
var g,t,u,v int32
a=l0
a:d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch d-4{case 0,1,165,166:goto d
default:case 114,141,142,143,144,145,146:goto c
case 115:goto e
case 124,125,126,128:goto f
case 135,140:goto g
case 150,152,154,156,158:goto h
case 163:goto i
}
b:return a
h:u=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[9]))))
v=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
a=u+(a+v)
goto a
g:q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
if q!=149{goto b
}
r=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
s=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
g=r+(a+s<<8)
t=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if t!=121{goto b
}
a=g+3
goto a
i:o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
a=o+(a+p<<8)+4
goto a
e:l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+6)))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+5)))
a=l+(a+n<<8)
goto a
c:k=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[9]))))
a=a+k
goto a
d:if l1==0{goto b
}
goto c
f:if l1==0{goto b
}
c=a
j:h=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
i=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
e=h+(c+i<<8)
f=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if f==120{c=e
goto j
}
j=int32(*(*uint8)(unsafe.Add(b,uint32(f)+uint32(_consts[9]))))
a=e+j
goto a
}
func Fn703(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,b,d,y,i,z,A,B,o,C,p,q,D,E,e,j int32
var f,F,k,G,H,I,r,J,s,K,L,g,l,c,N,O int32
var t,P,Q,h,u,v,R,n,S int32
var w int64
x=m.G0
b=x-32
m.G0=b
d= *_i32(a,uint32(l1))
y=int32(*_u8(a,uint32(l1)+8))
if y==6{e=l1
j=d
goto b
}
*_i32(a,uint32(b)+16)=d
i= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=i
z= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=z
if i&65280!=0{goto f
}
o=i
g:if o&255==6{goto h
}
p=b+16
q=Fn11532(m,p,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q!=0{e=p
j=q
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
u=b+16
v=l2
i:Fn13803(m,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=v
j:if n==b{goto k
}
d:m.G0=b+32
return
b:f= *_i32(a,uint32(l2))
F=int32(*_u8(a,uint32(l2)+8))
if F==6{g=l2
l=f
goto c
}
*_i32(a,uint32(b))=f
k= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=k
G= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=G
if k&65280!=0{goto l
}
r=k
m:if r&255==6{goto n
}
s=Fn11532(m,b,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if s!=0{g=b
l=s
goto c
}
Fn11508(m,2,4,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=b
e:if e!=b+16{n=h
goto j
}
u=e
v=h
goto i
f:A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A+1
B=int32(*_u8(a,uint32(b)+24))
o=B
goto g
h:C= *_i32(a,uint32(b)+16)
e=b+16
j=C
goto b
a:return
c:c=Fn691(m,j,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto o
}
O= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=O+1
t=0
w=0
Fn697(m,c,l,l0,t,t,w,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=Q-1
h=g
goto e
l:H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
I=int32(*_u8(a,uint32(b)+8))
r=I
goto m
n:J= *_i32(a,uint32(b))
g=b
l=J
goto c
o: *_i32(a,uint32(l0)+8)=2
h=g
goto e
k:Fn13803(m,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
goto d
}
func Fn1245(m*base.Module,l0 int32)int32{a:=m.M
var am,l,b,z,an,A,B,ao,ap,aq,ar,as,at,au,d,q int32
var av,aw,ax,n,f,r,C,D,E,ay,F,G,H,I,J,s int32
var K,L,N,O,az,P,t,g,Q,aA,aB,c,u,aC,aD,aE int32
var R,aF,aG,aH,o,h,v,S,T,U,aI,V,W,X,Y,Z int32
var w,aa,ab,ac,ad,aJ,ae,x,i,af,aK,aL,p,ag,aM,aN int32
var aO,aP,aQ,aR,e,aS,ah,ai,aj,j,k,aT,ak,aU,al int32
var aV,y int64
_,_=aq,aN
am=m.G0
l=am-16
m.G0=l
b= *_i32(a,uint32(l0))
z= *_i32(a,uint32(b)+16)
if z!=0{goto g
}
h:A=l+8
B=Fn11452(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+8)
aq=Fn11225(m,ap,0,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+8)
at=Fn11213(m,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{e=B
goto b
}
d=B
q=1024
i:av= *_i32(a,uint32(b)+8)
aw=Fn11221(m,av,d,15,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{e=d
goto b
}
n=d
c:f=n+1
r=int32(*_i8(a,uint32(n)))
C=r&255
if C==32{n=f
goto c
}
if 4294967290<uint32(r-14){n=f
goto c
}
D=1
switch C-43{case 0:E=D
goto d
default:case 2:goto j
}
F=f-1
G=r
H=D
k:I=0
J=G-48
if uint32(J)<=9{goto l
}
t=I
m:if H!=0{goto n
}
g=t
o:if uint32(q)<=uint32(g){goto p
}
c=d
u=q
q:aC= *_i32(a,uint32(b)+8)
aD=Fn11211(m,aC,c,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
R= *_i32(a,uint32(b)+8)
aF=int32(*_u8(a,uint32(c)))
if aF!=0{goto r
}
aG=Fn11221(m,R,c,15,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{e=c
goto b
}
o=c
e:h=o+1
v=int32(*_i8(a,uint32(o)))
S=v&255
if S==32{o=h
goto e
}
if 4294967290<uint32(v-14){o=h
goto e
}
T=1
switch S-43{case 0:U=T
goto f
default:case 2:goto s
}
V=h-1
W=v
X=T
t:Y=0
Z=W-48
if uint32(Z)<=9{goto u
}
x=Y
v:if X!=0{goto w
}
i=x
x:if uint32(u)<=uint32(i){goto y
}
p=c
ag=u
z:aM= *_i32(a,uint32(b)+8)
aN=Fn11211(m,aM,p,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+8)
aQ=Fn11213(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{d=p
q=ag
goto i
}
e=p
b:Fn11415(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ah=0
ai=0
A: *_i32(a,uint32(A)+4)=ai
*_i32(a,uint32(A))=ah
y= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+16)=y
aj=base.I32_wrap_i64(y)
if aj==0{goto B
}
j=base.I32_wrap_i64(int64(uint64(y)>>32))
k=Fn11462(m,(j+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ak=k+20
if j!=0{goto C
}
D:aU=0
*_u8(a,uint32(ak+j))=uint8(aU)
al=k
E:m.G0=l+16
return al
g:Fn11415(m,z)
a=m.M
an=m.ExcPending
if an==0{goto h
}
a:return 0
d:ay=int32(*_i8(a,uint32(f)))
F=f
G=ay
H=E
goto k
j:E=0
goto d
l:s=F+1
K=J
L=I
F:N=10
O=L*N-K
az=int32(*_i8(a,uint32(s)))
P=az-48
if uint32(P)<uint32(N){s=s+1
K=P
L=O
goto F
}
t=O
goto m
n:g=0-t
goto o
p:if 4294966271<uint32(g){e=d
goto b
}
Q=g+1024
aA=Fn11463(m,d,Q)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=aA
u=Q
goto q
r:aV= *_i64(a,uint32(R)+120)
*_u32(a,uint32(b)+12)=uint32(aV)
ah=c
ai=aD
goto A
f:aI=int32(*_i8(a,uint32(h)))
V=h
W=aI
X=U
goto t
s:U=0
goto f
u:w=V+1
aa=Z
ab=Y
G:ac=10
ad=ab*ac-aa
aJ=int32(*_i8(a,uint32(w)))
ae=aJ-48
if uint32(ae)<uint32(ac){w=w+1
aa=ae
ab=ad
goto G
}
x=ad
goto v
w:i=0-x
goto x
y:if 4294966271<uint32(i){e=c
goto b
}
af=i+1024
aK=Fn11463(m,c,af)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
p=aK
ag=af
goto z
B:al=0
goto E
C:base.MemoryCopy(m,ak,aj,j)
goto D
}
func Fn1322(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Q,b,R,S,T,h,q,U,V,W,r,s,c,t,u,d int32
var e,v,w,i,X,x,y,Y,z,Z,f,o,A,B,C,g int32
var j,D,E,F,aa,ab,k,ac,G,H,ad,ae,af,ag,I,J int32
var K,ah,L,ai,aj,ak,al,am,an int32
var l,n,N,ao,p,O,P int64
Q=m.G0
b=Q-48
m.G0=b
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+32
*_i32(a,uint32(b)+16)=b+40
S=Fn11538(m,R,8796888,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(h-16))
if q==0{goto h
}
r= *_i32(a,uint32(q))
s= *_i32(a,uint32(r)+40)
if s!=0{goto i
}
c=9844351
j:t=0
if c==t{goto k
}
u=int32(*_u8(a,uint32(c)))
if u==0{goto l
}
d=c
e=u
v=t
m:w=d+1
if 0<=base.I32_extend8_s(e){f=w
goto d
}
i= -1
X=int32(*_i8(a,uint32(w)))
if-65<X{g=i
goto c
}
x=d+2
y=224
if e&y!=y{f=x
goto d
}
Y=int32(*_i8(a,uint32(x)))
if-65<Y{g=i
goto c
}
z=240
if e&z==z{goto n
}
f=d+3
d:o=v+1
A=int32(*_u8(a,uint32(f)))
if A!=0{d=f
e=A
v=o
goto m
}
B=0
if B<o{goto o
}
C=B
p:g=C
c:j=g
e:l= *_i64(a,uint32(b)+40)
if 2147483647<uint64(l){goto f
}
n= *_i64(a,uint32(b)+32)
if 2147483647<n{goto f
}
N=base.I64_extend_i32_s(j)
if l<=N{goto q
}
f:D= *_i32(a,uint32(h-12))
if D!=0{goto r
}
s:F=10401464
t:aa=int32(*_u8(a,uint32(F)+9))
Fn1428(m,1,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
h:U= *_i32(a,uint32(h)+16)
V= *_i32(a,uint32(U)+4)
*_i32(a,uint32(b))=V
Fn13876(m,0,9202913,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
i:c=s
goto j
k:j= -1
goto e
l:j=0
goto e
n:if e&248!=240{g=i
goto c
}
Z=int32(*_i8(a,uint32(d)+3))
if-65<Z{g=i
goto c
}
f=d+4
goto d
o:C=o
goto p
q:if 0<=n{goto g
}
k= *_i32(a,uint32(h-12))
if k!=0{goto u
}
v:if k!=0{goto w
}
x:H=10401464
y:ad=int32(*_u8(a,uint32(H)+9))
Fn1428(m,1,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:E= *_i32(a,uint32(D)+4)
if E!=0{F=E
goto t
}
goto s
g:if l==0{goto z
}
af=Fn15601(m,c,0,base.I32_wrap_i64(l))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ao= *_i64(a,uint32(b)+40)
I=af
p=ao
A:J=base.I32_wrap_i64(p)
O=N-p
if O<n&4294967295{goto B
}
P=n
C:K=Fn15601(m,c,J+base.I32_wrap_i64(P),j-J)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
L=Fn15592(m,I,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn15427(m,r,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ak].(func(*base.Module,int32))(m,K)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[am].(func(*base.Module,int32))(m,L)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if l2==0{goto b
}
*_i32(a,uint32(l1)+8)=3
goto b
u:ac=int32(*_u8(a,uint32(k)+24))
if ac==2{goto g
}
goto v
w:G= *_i32(a,uint32(k)+4)
if G!=0{H=G
goto y
}
goto x
z:I=0
p=0
goto A
B:P=O
goto C
}
func Fn1373(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,O,f,q,P,r,Q,h,R,S,s,t,T,u,v,w int32
var x,U,y,i,j,z,V,W,X,k,d,l,Y,A,Z,B int32
var e,C,D,E,F,c,G,aa,H,b,ab,I,g,ac,ad,ae int32
var af,J,ag,K,n,L,o,N,ah int32
p=0
O=m.G0
f=O-16
m.G0=f
q=1
P= *_i32(a,uint32(l0)+28)
if P!=q{goto j
}
h=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==6{goto k
}
s=1
t=Fn11520(m,h,s)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if t!=0{y=t
goto d
}
u=h
v=9
w=s
x=4
l:Fn11503(m,v,w,0,x,u)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
a:m.G0=f+16
return
d:i= *_i32(a,uint32(l0)+16)
j=i-16
z= *_i32(a,uint32(j))
if z==0{goto m
}
k=y+20
d= *_i32(a,uint32(z))
l= *_i32(a,uint32(i-12))
if l==0{goto e
}
Y= *_i32(a,uint32(l)+8)
A=2
Z=int32(*_u8(a,uint32(l)+24))
if Z==A{goto n
}
B=A
o:if uint32(B)<uint32(Y){goto e
}
e=0
if d==e{c=e
goto c
}
if k==0{c=e
goto c
}
C= *_i32(a,uint32(d)+64)
if C==0{c=e
goto c
}
D=Fn15177(m,C,k)
a=m.M
if D==0{c=e
goto c
}
E= *_i32(a,uint32(D)+8)
if E!=0{goto p
}
F=d
q:c=F
c:if c==0{goto a
}
G= *_i32(a,uint32(c)+20)
if G==0{goto a
}
Fn1735(m,G,l1,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
j:r=1
Fn11502(m,r,r)
a=m.M
Q=m.ExcPending
if Q==0{u=p
v=q
w=p
x=0
goto l
}
b:return
k:S= *_i32(a,uint32(h))
y=S
goto d
m:V= *_i32(a,uint32(i)+16)
W= *_i32(a,uint32(V)+4)
*_i32(a,uint32(f))=W
Fn13876(m,0,9202913,f)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
e:H= *_i32(a,uint32(d)+12)
if H==0{goto a
}
b=H
f:ab= *_i32(a,uint32(b)+4)
if ab!=1{goto g
}
I= *_i32(a,uint32(b)+44)
if I!=0{goto r
}
s:K= *_i32(a,uint32(b)+12)
if K!=0{b=K
goto f
}
g:n=b
t:L= *_i32(a,uint32(n)+24)
if L!=0{b=L
goto f
}
o= *_i32(a,uint32(n)+20)
if o==d{goto a
}
if o!=0{n=o
goto t
}
N=0
Fn13876(m,N,9479599,N)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto a
n:B=1
goto o
p:F=E
goto q
r:g=I
u:ac= *_i32(a,uint32(g)+40)
if ac!=2{goto h
}
ad=Fn1311(m,g,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{goto h
}
Fn1735(m,b,l1,j)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
i:ag= *_i32(a,uint32(b)+4)
if ag!=1{goto g
}
goto s
h:J= *_i32(a,uint32(g)+24)
if J!=0{g=J
goto u
}
goto i
goto i
}
func Fn2082(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,C,D,c,e,E,F,G,o,p,H,g,q int32
var I,f,J,r,h,i,K,s,L,d,N,O,P,Q,j,R int32
var S,t int32
var T,u,k,U,l,v,w,x,V,W,y,n int64
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=0
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
B=Fn11538(m,A,8391991,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!= -1{goto d
}
e:m.G0=b+16
return
a:return
d:D= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(D-8))
e= *_i32(a,uint32(b)+12)
if e==0{goto b
}
E=int32(*_u8(a,uint32(e)+8))
if base.B2i32(E==7)==0{goto f
}
g:T= *_i64(a,uint32(c)+8)
q=Fn1910(m,T)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
u= *_i64(a,uint32(c)+8)
k= *_i64(a,uint32(c)+32)
if 0<k{goto h
}
y=u
n=k
i:d=Fn11470(m,1,48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(d)+32)=n
*_i64(a,uint32(d)+24)=n
*_i64(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=y
*_i32(a,uint32(d))=q
Fn1933(m,d,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=d
j:if j!=0{goto k
}
t=1
l: *_i32(a,uint32(l1)+8)=t
goto e
b:P= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,P,8522245,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=0
goto j
f:F=int32(*_u8(a,uint32(e)+8))
if F!=8{goto m
}
G= *_i32(a,uint32(e))
o= *_i32(a,uint32(G)+16)
p= *(*int32)(unsafe.Add(a,_consts[12]))
if o==p{goto n
}
H=Fn13700(m,o,p)
a=m.M
g=H
c:if g==0{goto b
}
goto g
m:g=0
goto c
n:g=1
goto c
h:U= *_i64(a,uint32(c)+16)
f=q
l=U
v=k
o:J= *_i32(a,uint32(c))
r=4
h=J+base.I32_wrap_i64(l&(u+4294967295))<<(uint(r)%32)
i= *_i32(a,uint32(h))
K= *_i32(a,uint32(h)+4)
s= *_i32(a,uint32(h)+8)
*_i32(a,uint32(f+8))=s
*_i32(a,uint32(f+r))=K
*_i32(a,uint32(f))=i
if s&65280!=0{goto p
}
q:w=1
x=v-w
if x!=0{f=f+16
l=l+w
v=x
goto o
}
V= *_i64(a,uint32(c)+32)
W= *_i64(a,uint32(c)+8)
y=W
n=V
goto i
p:L= *_i32(a,uint32(i))
*_i32(a,uint32(i))=L+1
goto q
k:R=Fn1992(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1))=R
t=776
goto l
}
func Fn2217(m*base.Module,l0 int32)int32{a:=m.M
var b,i,d,o,w,x,k,l,f,p,y,g,e,n,q,j int32
var z,A,h,r,s,t,B,C,D,E,F,u,G,H,v,I int32
var c int32
b=0
i= *_i32(a,uint32(l0)+172)
if i==b{c=b
goto a
}
d= *_i32(a,uint32(l0)+164)
if uint32(d)<4{c=b
goto a
}
o=2
w=int32(*_u16(a,uint32(i)))
x=int32(*_u8(a,uint32(i+o)))
if w^55551|(x^255)==0{goto e
}
G= *_i32(a,uint32(l0)+156)
if G!=0{c=b
goto a
}
H= *_i32(a,uint32(l0)+160)
if H!=0{c=b
goto a
}
v=0
Fn2213(m,v,l0,2,8966598,v)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
return 0
a:return c
e:k=o
l=b
c:f=k+l
if uint32(d)<=uint32(f){c=b
goto a
}
if uint32(d)<=uint32(f+1){c=b
goto a
}
p=f+i
y=int32(*_u8(a,uint32(p)))
if y!=255{c=b
goto a
}
g= -8
f:e=g+p
n=int32(*_u8(a,uint32(e+9)))
if n!=255{goto d
}
if g==0{goto d
}
q=g+1
if uint32(f+q+12)<uint32(d){g=q
goto f
}
c=b
goto a
g:if uint32(h)<8{c=b
goto a
}
C=int32(*_u8(a,uint32(e+14)))
D=int32(*_u8(a,uint32(e+13)))
E=int32(*_u8(a,uint32(e+16)))
F=int32(*_u8(a,uint32(e+15)))
u=8
*_i32(a,uint32(l0)+156)=E|F<<(uint(u)%32)
*_i32(a,uint32(l0)+160)=C|D<<(uint(u)%32)
c=1
goto a
h:t=0
Fn2213(m,t,l0,2,8797286,t)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return 0
i:if n==255{c=b
goto a
}
j=g+f+10
if uint32(d)<=uint32(j){c=b
goto a
}
z=int32(*_u8(a,uint32(e+11)))
A=int32(*_u8(a,uint32(e+10)))
h=z|A<<8
if uint32(d)<uint32(h){c=b
goto a
}
if uint32(d-h)<=uint32(j){c=b
goto a
}
r=n-192
if 26<uint32(r){k=h
l=j
goto c
}
s=int32(1)<<(uint(r)%32)
if s&61167!=0{goto g
}
if s&100663296==0{k=h
l=j
goto c
}
goto h
d:goto i
b:return 0
}
func Fn2955(m*base.Module,l0 int32,l1 int32){a:=m.M
var bb,p,dM,dN,bc,bd,W,be,dO,q,bf,dP,r,X,Y,Z int32
var bg,s,aa,ab,bh,ac,bi,bj,bk,dQ,ad,dR,j,bl,bm,dS int32
var t,bn,dT,u,ae,af,ag,bo,v,ah,ai,bp,aj,bq,br,bs int32
var dU,ak,dV,bt,w,bu,dW,b,dX,bv,al,bw,dY,x,bx,dZ int32
var y,am,an,ao,by,z,ap,aq,bz,ar,bA,bB,bC,d0,bD,as int32
var bE,d1,A,bF,d2,B,at,au,av,bG,C,aw,ax,bH,ay,bI int32
var bJ,bK,d3,e,D,az,aA,E,bL,d4,k,bM,F,G,bN,H int32
var aB,bO,bP,I,f,bQ,bR,bS,bT,bU,bV,aC,bW,bX,bY,aD int32
var aE,bZ,b0,b1,b2,b3,aF,aG,b4,b5,b6,J,K,aH,b7,b8 int32
var b9,ca,cb,cc,cd,ce,cf,aI,cg,ch,ci,aJ,cj,ck,cl,cm int32
var cn,co,aK,aL,cp,cq,aM,cr,g,cs,c,d5,d,ct,L,N int32
var cu,O,aN,cv,cw,P,h,cx,cy,cz,cA,cB,cC,aO,cD,cE int32
var cF,aP,aQ,cG,cH,cI,cJ,cK,aR,aS,cL,cM,cN,Q,R,aT int32
var cO,cP,cQ,cR,cS,cT,cU,cV,cW,aU,cX,cY,cZ,aV,c0,c1 int32
var c2,c3,c4,c5,aW,aX,c6,c7,S,l,aY,c8,c9,da,db,dc int32
var dd,de,df,dg,aZ,dh,di,dj,a0,dk,dl,dm,dn,do,dp,a1 int32
var a2,dq,dr,n,ds,T,U,a3,a4,a5,V,i,dt,du,dv,dw int32
var dx,dy,dz,a6,dA,dB,dC,a7,dD,dE,dF,dG,dH,dI,dJ,a8 int32
var a9,o,dK,d6,dL,ba int32
_,_,_,_=dP,dT,dZ,d2
bb=1
p=int32(*_u8(a,uint32(l1)+216))
if p==0{ak=bb
goto b
}
dM= *_i32(a,uint32(l1)+208)
if dM!=0{ak=bb
goto b
}
dN= *_i32(a,uint32(l1)+200)
bc=3
bd=int32(uint32(dN)>>(uint(bc)%32))
W= *_i32(a,uint32(l1)+204)
be=l1+W&-8
dO= *_i32(a,uint32(be))
q=W&7
bf=q<<(uint(bc)%32)
dP=base.B2i32(uint32(q)<4)
if uint32(q)<4{goto f
}
r=0
g:X=(int32(uint32(r)>>1)^r)&572662306*3^r
Y=(int32(uint32(X)>>2)^X)&202116108*5^X
Z=(int32(uint32(Y)>>4)^Y)&15728880*17^Y
bg=(int32(uint32(Z)>>8)^Z)&65280*257^Z
if uint32(q)<4{goto h
}
s=p<<(uint(bf-32)%32)
i:aa=(int32(uint32(s)>>1)^s)&572662306*3^s
ab=(int32(uint32(aa)>>2)^aa)&202116108*5^aa
bh=4
ac=(int32(uint32(ab)>>(uint(bh)%32))^ab)&15728880*17^ab
bi=(int32(uint32(ac)>>8)^ac)&65280*257^ac
bj=16
*_i32(a,uint32(be))=dO^(bg&65535|bi<<(uint(bj)%32))
bk=l1+(W|bh)&-4
dQ= *_i32(a,uint32(bk))
*_i32(a,uint32(bk))=dQ^(bi&-65536|int32(uint32(bg)>>(uint(bj)%32)))
if 0<=base.I32_extend8_s(p){goto j
}
ad=bd-1
dR= *_i32(a,uint32(l1)+204)
if ad!=dR{j=ad
goto c
}
Fn2847(m,l1)
a=m.M
j=ad
c:bl=128
bm=l1+j&-8
dS= *_i32(a,uint32(bm))
t=j&7
bn=t<<3
dT=base.B2i32(uint32(t)<4)
if uint32(t)<4{goto k
}
u=0
l:ae=(int32(uint32(u)>>1)^u)&572662306*3^u
af=(int32(uint32(ae)>>2)^ae)&202116108*5^ae
ag=(int32(uint32(af)>>4)^af)&15728880*17^af
bo=(int32(uint32(ag)>>8)^ag)&65280*257^ag
if uint32(t)<4{goto m
}
v=bl<<(uint(bn-32)%32)
n:ah=(int32(uint32(v)>>1)^v)&572662306*3^v
ai=(int32(uint32(ah)>>2)^ah)&202116108*5^ah
bp=4
aj=(int32(uint32(ai)>>(uint(bp)%32))^ai)&15728880*17^ai
bq=(int32(uint32(aj)>>8)^aj)&65280*257^aj
br=16
*_i32(a,uint32(bm))=dS^(bo&65535|bq<<(uint(br)%32))
bs=l1+(j|bp)&-4
dU= *_i32(a,uint32(bs))
*_i32(a,uint32(bs))=dU^(bq&-65536|int32(uint32(bo)>>(uint(br)%32)))
Fn2847(m,l1)
a=m.M
*_i64(a,uint32(l1)+204)=4294967296
ak=0
b:if ak!=0{goto d
}
dV= *_i32(a,uint32(l1)+212)
bt=3
w=int32(uint32(dV)>>(uint(bt)%32))
bu=0
dW= *_i32(a,uint32(l1)+200)
b=int32(uint32(dW)>>(uint(bt)%32))
dX= *_i32(a,uint32(l1)+208)
if dX==bu{goto o
}
p:if w!=0{goto q
}
d:return
f:r=p<<(uint(bf)%32)
goto g
h:s=0
goto i
j:j=bd-1
goto c
k:u=bl<<(uint(bn)%32)
goto l
m:v=0
goto n
o:bv=1
al= *_i32(a,uint32(l1)+204)
bw=l1+al&-8
dY= *_i32(a,uint32(bw))
x=al&7
bx=x<<3
dZ=base.B2i32(uint32(x)<4)
if uint32(x)<4{goto r
}
y=0
s:am=(int32(uint32(y)>>1)^y)&572662306*3^y
an=(int32(uint32(am)>>2)^am)&202116108*5^am
ao=(int32(uint32(an)>>4)^an)&15728880*17^an
by=(int32(uint32(ao)>>8)^ao)&65280*257^ao
if uint32(x)<4{goto t
}
z=bv<<(uint(bx-32)%32)
u:ap=(int32(uint32(z)>>1)^z)&572662306*3^z
aq=(int32(uint32(ap)>>2)^ap)&202116108*5^ap
bz=4
ar=(int32(uint32(aq)>>(uint(bz)%32))^aq)&15728880*17^aq
bA=(int32(uint32(ar)>>8)^ar)&65280*257^ar
bB=16
*_i32(a,uint32(bw))=dY^(by&65535|bA<<(uint(bB)%32))
bC=l1+(al|bz)&-4
d0= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=d0^(bA&-65536|int32(uint32(by)>>(uint(bB)%32)))
bD=128
as=b-1
bE=l1+as&-8
d1= *_i32(a,uint32(bE))
A=as&7
bF=A<<3
d2=base.B2i32(uint32(A)<4)
if uint32(A)<4{goto v
}
B=0
w:at=(int32(uint32(B)>>1)^B)&572662306*3^B
au=(int32(uint32(at)>>2)^at)&202116108*5^at
av=(int32(uint32(au)>>4)^au)&15728880*17^au
bG=(int32(uint32(av)>>8)^av)&65280*257^av
if uint32(A)<4{goto x
}
C=bD<<(uint(bF-32)%32)
y:aw=(int32(uint32(C)>>1)^C)&572662306*3^C
ax=(int32(uint32(aw)>>2)^aw)&202116108*5^aw
bH=4
ay=(int32(uint32(ax)>>(uint(bH)%32))^ax)&15728880*17^ax
bI=(int32(uint32(ay)>>8)^ay)&65280*257^ay
bJ=16
*_i32(a,uint32(bE))=d1^(bG&65535|bI<<(uint(bJ)%32))
bK=l1+(as|bH)&-4
d3= *_i32(a,uint32(bK))
*_i32(a,uint32(bK))=d3^(bI&-65536|int32(uint32(bG)>>(uint(bJ)%32)))
Fn2847(m,l1)
a=m.M
*_i64(a,uint32(l1)+204)=4294967296
goto p
r:y=bv<<(uint(bx)%32)
goto s
t:z=0
goto u
v:B=bD<<(uint(bF)%32)
goto w
x:C=0
goto y
q:e=l0
D=bu
z:az= *_i32(a,uint32(l1)+204)
aA=w-D
if uint32(aA)<uint32(b){goto e
}
if b!=az{goto e
}
E=e
bL=0-D
A:Fn2847(m,l1)
a=m.M
d4=m.G0
k=d4-16
m.G0=k
bM=int32(uint32(b)>>3)
if 0<=bM-1{goto B
}
C:b5=b& -8
b6=l1+b5
J= *_i32(a,uint32(b6)+4)
K=8
aH= *_i32(a,uint32(b6))
b7=16
b8=int32(uint32(aH)>>(uint(b7)%32))
b9=65280
ca=(int32(uint32(J)>>(uint(K)%32))^b8)&b9
cb=ca<<(uint(K)%32)^(J&-65536|b8)
cc=cb^ca
cd=4
ce=15728880
cf=17
aI=(int32(uint32(cc)>>(uint(cd)%32))^cb)&ce*cf^cc
cg=2
ch=202116108
ci=5
aJ=(int32(uint32(aI)>>(uint(cg)%32))^aI)&ch*ci^aI
cj=1
ck=572662306
cl=3
*_i32(a,uint32(k)+12)=(int32(uint32(aJ)>>(uint(cj)%32))^aJ)&ck*cl^aJ
cm=(aH^J<<(uint(K)%32))&b9
cn=aH&65535|J<<(uint(b7)%32)^cm<<(uint(K)%32)
co=cn^cm
aK=(int32(uint32(co)>>(uint(cd)%32))^cn)&ce*cf^co
aL=(int32(uint32(aK)>>(uint(cg)%32))^aK)&ch*ci^aK
*_i32(a,uint32(k)+8)=(int32(uint32(aL)>>(uint(cj)%32))^aL)&ck*cl^aL
cp=b&7
if cp==0{goto D
}
base.MemoryCopy(m,E+b5,k+8,cp)
D:m.G0=k+16
cq=E+b
aM=bL-b
if uint32(b)<=uint32(w+aM){E=cq
bL=aM
goto A
}
dL=cq
ba=0-aM
E:if uint32(ba)<uint32(w){e=dL
D=ba
goto z
}
goto d
e:if b==az{goto F
}
g=az
G:cs=b-g
if uint32(aA)<uint32(cs){goto H
}
c=cs
I:d5=m.G0
d=d5-16
m.G0=d
if g==0{goto J
}
if c==0{goto a
}
c7=l1+g&-8
S= *_i32(a,uint32(c7)+4)
l=8
aY= *_i32(a,uint32(c7))
c8=16
c9=int32(uint32(aY)>>(uint(c8)%32))
da=65280
db=(int32(uint32(S)>>(uint(l)%32))^c9)&da
dc=db<<(uint(l)%32)^(S&-65536|c9)
dd=dc^db
de=4
df=15728880
dg=17
aZ=(int32(uint32(dd)>>(uint(de)%32))^dc)&df*dg^dd
dh=2
di=202116108
dj=5
a0=(int32(uint32(aZ)>>(uint(dh)%32))^aZ)&di*dj^aZ
dk=1
dl=572662306
dm=3
*_i32(a,uint32(d)+12)=(int32(uint32(a0)>>(uint(dk)%32))^a0)&dl*dm^a0
dn=(aY^S<<(uint(l)%32))&da
do=aY&65535|S<<(uint(c8)%32)^dn<<(uint(l)%32)
dp=do^dn
a1=(int32(uint32(dp)>>(uint(de)%32))^do)&df*dg^dp
a2=(int32(uint32(a1)>>(uint(dh)%32))^a1)&di*dj^a1
*_i32(a,uint32(d)+8)=(int32(uint32(a2)>>(uint(dk)%32))^a2)&dl*dm^a2
dq=g&7
dr=l-dq
if uint32(dr)<uint32(c){goto K
}
n=c
L:if n!=0{goto M
}
N:ds=c-n
if ds==0{goto a
}
T=g&-8+l1+12
U=ds
a3=e+n
O:a4=4
a5= *_i32(a,uint32(T-a4))
V= *_i32(a,uint32(T))
i=8
dt=65280
du=(a5^V<<(uint(i)%32))&dt
dv=16
dw=du<<(uint(i)%32)^(a5&65535|V<<(uint(dv)%32))
dx=dw^du
dy=15728880
dz=17
a6=(int32(uint32(dx)>>(uint(a4)%32))^dw)&dy*dz^dx
dA=2
dB=202116108
dC=5
a7=(int32(uint32(a6)>>(uint(dA)%32))^a6)&dB*dC^a6
dD=1
dE=572662306
dF=3
*_i32(a,uint32(d)+8)=(int32(uint32(a7)>>(uint(dD)%32))^a7)&dE*dF^a7
dG=int32(uint32(a5)>>(uint(dv)%32))
dH=(dG^int32(uint32(V)>>(uint(i)%32)))&dt
dI=dH<<(uint(i)%32)^(V&-65536|dG)
dJ=dI^dH
a8=(int32(uint32(dJ)>>(uint(a4)%32))^dI)&dy*dz^dJ
a9=(int32(uint32(a8)>>(uint(dA)%32))^a8)&dB*dC^a8
*_i32(a,uint32(d)+12)=(int32(uint32(a9)>>(uint(dD)%32))^a9)&dE*dF^a9
if uint32(i)<=uint32(U){goto P
}
o=U
Q:if o!=0{goto R
}
S:dK=U-o
if dK!=0{T=T+8
U=dK
a3=o+a3
goto O
}
a:m.G0=d+16
d6= *_i32(a,uint32(l1)+204)
*_i32(a,uint32(l1)+204)=d6+c
dL=e+c
ba=D+c
goto E
B:F=l1
G=E
bN=bM
T:H=4
aB= *_i32(a,uint32(F))
bO=16
bP=int32(uint32(aB)>>(uint(bO)%32))
I= *_i32(a,uint32(F+H))
f=8
bQ=65280
bR=(bP^int32(uint32(I)>>(uint(f)%32)))&bQ
bS=bR<<(uint(f)%32)^(I&-65536|bP)
bT=bS^bR
bU=15728880
bV=17
aC=(int32(uint32(bT)>>(uint(H)%32))^bS)&bU*bV^bT
bW=2
bX=202116108
bY=5
aD=(int32(uint32(aC)>>(uint(bW)%32))^aC)&bX*bY^aC
aE=1
bZ=572662306
b0=3
*_i32(a,uint32(G+H))=(int32(uint32(aD)>>(uint(aE)%32))^aD)&bZ*b0^aD
b1=(aB^I<<(uint(f)%32))&bQ
b2=aB&65535|I<<(uint(bO)%32)^b1<<(uint(f)%32)
b3=b2^b1
aF=(int32(uint32(b3)>>(uint(H)%32))^b2)&bU*bV^b3
aG=(int32(uint32(aF)>>(uint(bW)%32))^aF)&bX*bY^aF
*_i32(a,uint32(G))=(int32(uint32(aG)>>(uint(aE)%32))^aG)&bZ*b0^aG
b4=bN-aE
if b4!=0{F=F+f
G=G+f
bN=b4
goto T
}
goto C
F:Fn2847(m,l1)
a=m.M
cr=0
*_i32(a,uint32(l1)+204)=cr
g=cr
goto G
H:c=aA
goto I
J:ct=int32(uint32(c)>>3)
if 0<=ct-1{goto U
}
V:cM=c& -8
cN=l1+cM
Q= *_i32(a,uint32(cN)+4)
R=8
aT= *_i32(a,uint32(cN))
cO=16
cP=int32(uint32(aT)>>(uint(cO)%32))
cQ=65280
cR=(int32(uint32(Q)>>(uint(R)%32))^cP)&cQ
cS=cR<<(uint(R)%32)^(Q&-65536|cP)
cT=cS^cR
cU=4
cV=15728880
cW=17
aU=(int32(uint32(cT)>>(uint(cU)%32))^cS)&cV*cW^cT
cX=2
cY=202116108
cZ=5
aV=(int32(uint32(aU)>>(uint(cX)%32))^aU)&cY*cZ^aU
c0=1
c1=572662306
c2=3
*_i32(a,uint32(d)+12)=(int32(uint32(aV)>>(uint(c0)%32))^aV)&c1*c2^aV
c3=(aT^Q<<(uint(R)%32))&cQ
c4=aT&65535|Q<<(uint(cO)%32)^c3<<(uint(R)%32)
c5=c4^c3
aW=(int32(uint32(c5)>>(uint(cU)%32))^c4)&cV*cW^c5
aX=(int32(uint32(aW)>>(uint(cX)%32))^aW)&cY*cZ^aW
*_i32(a,uint32(d)+8)=(int32(uint32(aX)>>(uint(c0)%32))^aX)&c1*c2^aX
c6=c&7
if c6==0{goto a
}
base.MemoryCopy(m,e+cM,d+8,c6)
goto a
U:L=l1
N=e
cu=ct
W:O=4
aN= *_i32(a,uint32(L))
cv=16
cw=int32(uint32(aN)>>(uint(cv)%32))
P= *_i32(a,uint32(L+O))
h=8
cx=65280
cy=(cw^int32(uint32(P)>>(uint(h)%32)))&cx
cz=cy<<(uint(h)%32)^(P&-65536|cw)
cA=cz^cy
cB=15728880
cC=17
aO=(int32(uint32(cA)>>(uint(O)%32))^cz)&cB*cC^cA
cD=2
cE=202116108
cF=5
aP=(int32(uint32(aO)>>(uint(cD)%32))^aO)&cE*cF^aO
aQ=1
cG=572662306
cH=3
*_i32(a,uint32(N+O))=(int32(uint32(aP)>>(uint(aQ)%32))^aP)&cG*cH^aP
cI=(aN^P<<(uint(h)%32))&cx
cJ=aN&65535|P<<(uint(cv)%32)^cI<<(uint(h)%32)
cK=cJ^cI
aR=(int32(uint32(cK)>>(uint(O)%32))^cJ)&cB*cC^cK
aS=(int32(uint32(aR)>>(uint(cD)%32))^aR)&cE*cF^aR
*_i32(a,uint32(N))=(int32(uint32(aS)>>(uint(aQ)%32))^aS)&cG*cH^aS
cL=cu-aQ
if cL!=0{L=L+h
N=N+h
cu=cL
goto W
}
goto V
K:n=dr
goto L
M:base.MemoryCopy(m,e,d+8+dq,n)
goto N
P:o=i
goto Q
R:base.MemoryCopy(m,a3,d+8,o)
goto S
}
func Fn3140(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,f,b,G,d,H,I,J,c,K,e,L,l,N,v int32
var w,O,x,y,P,Q,R,S,z,T,U,A,V,i,n,W int32
var B,X,o,p,q,r,C,Y,Z,aa,s,t,u,ab,k,j int32
var ac,ad,D,E,ae,F int32
g=0
h=m.G0
f=h+ -64
m.G0=f
*_i32(a,uint32(f)+56)=1
b=Fn3124(m,l1,h+-16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(f)+40)=1
d=Fn3124(m,l2,h+-32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if d==0{goto i
}
I=int32(*_u8(a,uint32(b)+8))
if I!=6{i=g
goto b
}
J=int32(*_u8(a,uint32(d)+8))
if J!=6{i=g
goto b
}
c=Fn3125(m,b,h+-48)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c!=b{goto j
}
l=g
k:N= *(*int32)(unsafe.Add(a,_consts[13]))
v= *_i32(a,uint32(b))
w=20
O= *_i32(a,uint32(v)+16)
x=1
y= *_i32(a,uint32(d))
P= *_i32(a,uint32(y)+16)
Q=Fn33179(m,N,v+w,int32(uint32(O)>>(uint(x)%32)),y+w,int32(uint32(P)>>(uint(x)%32)))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(Q)
if c!=0{s=g
t=c
u=l
goto c
}
k=g
j=l
d:if j!=0{goto l
}
e:Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
D=d
E=k
m:Fn13803(m,D)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
F=E
n:m.G0=f- -64
return F
a:return 0
h:F= -1
goto n
i:D=b
E= -1
goto m
c:Fn13803(m,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k=s
j=u
goto d
f:C=Fn13684(m,l0,o,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn13803(m,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn13803(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if p==0{k=C
j=q
goto d
}
s=C
t=p
u=q
goto c
g:o=c
p=c
q=e
r=e
goto f
b:n=Fn3128(m,b,h+-48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if n==0{goto o
}
B=Fn3128(m,d,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if B!=0{o=n
p=0
q=i
r=B
goto f
}
s= -1
t=n
u=i
goto c
p:if c==0{i=e
goto b
}
S=int32(*_u8(a,uint32(c)+9))
if S!=0{goto q
}
r:U=int32(*_u8(a,uint32(e)+9))
if U==0{goto g
}
A= *_i32(a,uint32(e))
V= *_i32(a,uint32(A))
*_i32(a,uint32(A))=V+1
goto g
j:e=Fn3125(m,d,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d!=e{goto p
}
l=e
goto k
q:z= *_i32(a,uint32(c))
T= *_i32(a,uint32(z))
*_i32(a,uint32(z))=T+1
goto r
o:k= -1
j=i
goto d
l:Fn13803(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto e
goto e
}
func Fn3211(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,w,b,x,y,z,A,o,B,C,D,h,i,E,p,q int32
var r,F,c,e,G,j,k,s,t,l,H,I,u,J,v,K int32
var L,f,g,d,N,O,P,Q,R,S,T,U int32
n=0
w=m.G0
b=w-144
m.G0=b
*_i32(a,uint32(b)+12)=n
Fn3096(m,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=b+12
if z==8{goto d
}
o=0
e:B=Fn11539(m,y,o,9242667,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(D))
i=h-32
Fn3096(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=h-24
q= *_i32(a,uint32(p))
if q==0{goto f
}
c=h-28
e=Fn33818(m,q,b+16,64,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=b+16
k= *_i32(a,uint32(c))
if k!=15{f=e
g=k
d=j
goto c
}
if uint32(e)<64{f=e
g=k
d=j
goto c
}
s=0
*_i32(a,uint32(c))=s
t=e+1
l=Fn11465(m,t,2,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(p))
u=Fn33818(m,I,l,t,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
v= *_i32(a,uint32(c))
if v<=0{goto g
}
Fn11415(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c))
f=u
g=L
d=j
c: *(*int32)(unsafe.Add(a,_consts[15]))=g
N= *_i32(a,uint32(c))
if 0<N{goto h
}
P=Fn3090(m,d,f,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b+16!=d{goto i
}
j:S= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[15]))=S
T= *_i32(a,uint32(c))
if 0<T{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=P
b:m.G0=b+144
return
a:return
d:o=l0+16
goto e
f:r=0
Fn13876(m,r,8656298,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
g:f=u
g=v
d=l
goto c
h:Fn3104(m,i,8709545)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto j
k:Fn3104(m,i,9370580)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3321(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,D,E,F,c,G,k,s,H,i,t,I,u,v,J,K int32
var d,e,l,n,w,x,y,L,z,A,g,f,h,j,N,O int32
var P,B,Q,C,R,S,T,U,V,W,X,Y,Z,o,p,q int32
var r,aa int32
_=S
b=0
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
c=F-48
m.G0=c
Fn3096(m,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+44)=0
k= *_i32(a,uint32(l0)+28)
if 3<=uint32(k){goto g
}
if k==0{g=b
f=b
h=b
goto b
}
i=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t!=8{goto h
}
K= *_i32(a,uint32(i))
d=K
e=b
c:l=0
if k!=2{g=d
f=l
h=e
goto b
}
n=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w!=6{goto i
}
z= *_i32(a,uint32(n))
if z==0{g=d
f=l
h=e
goto b
}
A=z
j:g=d
f=A+20
h=e
b:j=Fn3284(m,g,h,0,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j==0{goto k
}
if f!=0{goto l
}
O=Fn3107(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=O
m:Fn34412(m,c+8,B)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
C=Fn31670(m,j,c+8,c+44)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn34397(m,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if C==0{goto n
}
Fn3317(m,l1,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:m.G0=c+48
return
f:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11503(m,p,q,0,o,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
g:s=0
Fn11502(m,s,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=s
p=1
q=b
r=b
goto e
h:switch t-1{case 0:d=b
e=b
goto c
default:case 5:goto o
}
u=1
v=Fn11520(m,i,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if v!=0{d=b
e=v
goto c
}
o=35
p=9
q=u
r=i
goto e
o:I= *_i32(a,uint32(i))
d=b
e=I
goto c
i:if w==1{g=d
f=l
h=e
goto b
}
x=2
y=Fn11520(m,n,x)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if y!=0{A=y
goto j
}
o=5
p=9
q=x
r=n
goto e
k: *_i32(a,uint32(l1)+8)=1
goto d
l:B=f
goto m
n:U= *_i32(a,uint32(j))
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32))(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(c)+44)
Fn3101(m,X,8521253)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3387(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,w,b,x,y,z,A,o,B,C,D,h,i,E,p,q int32
var r,F,c,e,G,j,k,s,t,l,H,I,u,J,v,K int32
var L,f,g,d,N,O,P,Q,R,S,T,U int32
n=0
w=m.G0
b=w-144
m.G0=b
*_i32(a,uint32(b)+12)=n
Fn3096(m,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=b+12
if z==8{goto d
}
o=0
e:B=Fn11539(m,y,o,9242667,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(D))
i=h-16
Fn3096(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=h-8
q= *_i32(a,uint32(p))
if q==0{goto f
}
c=h-12
e=Fn33868(m,q,b+16,64,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=b+16
k= *_i32(a,uint32(c))
if k!=15{f=e
g=k
d=j
goto c
}
if uint32(e)<64{f=e
g=k
d=j
goto c
}
s=0
*_i32(a,uint32(c))=s
t=e+1
l=Fn11465(m,t,2,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(p))
u=Fn33868(m,I,l,t,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
v= *_i32(a,uint32(c))
if v<=0{goto g
}
Fn11415(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c))
f=u
g=L
d=j
c: *(*int32)(unsafe.Add(a,_consts[15]))=g
N= *_i32(a,uint32(c))
if 0<N{goto h
}
P=Fn3090(m,d,f,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b+16!=d{goto i
}
j:S= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[15]))=S
T= *_i32(a,uint32(c))
if 0<T{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=P
b:m.G0=b+144
return
a:return
d:o=l0+16
goto e
f:r=0
Fn13876(m,r,8656183,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
g:f=u
g=v
d=l
goto c
h:Fn3104(m,i,8709545)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto j
k:Fn3104(m,i,9370580)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var G,g,e,k,H,r,s,d,c,l,t,u,h,v,n,w int32
var x,f,y,i,z,A,B,C,o,p,q,a,I,D,E,F int32
var J,K,j int32
G=m.G0
g=G-16
m.G0=g
e=l2+1
*(*int32)(unsafe.Add(b,uint32(g)+12))=e
if uint32(l3)<=uint32(e){goto g
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if k==0{goto a
}
H=int32(*(*uint8)(unsafe.Add(b,uint32(k)+uint32(_consts[17]))))
if H!=0{goto a
}
r=base.I32_extend8_s(k)
if r!=92{goto h
}
E=l2+2
if uint32(l3)<=uint32(E){goto a
}
F=int32(*(*uint8)(unsafe.Add(b,uint32(E))))
if 13<uint32(F){goto a
}
if int32(1)<<(uint(F)%32)&13312==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+12))=35
*(*int32)(unsafe.Add(b,uint32(l1)+56))=12
*(*int32)(unsafe.Add(b,uint32(l1)+4))=1
j=e
d:m.G0=g+16
return j
g: *(*int32)(unsafe.Add(b,uint32(l1)+12))=35
*(*int32)(unsafe.Add(b,uint32(l1)+56))=12
*(*int32)(unsafe.Add(b,uint32(l1)+4))=1
j=e
goto d
a: *(*int32)(unsafe.Add(b,uint32(l1)+56))=4
J=Fn3881(m,l0,l1,e,l3)
b=m.M
K=m.ExcPending
if K!=0{goto i
}
j=J
goto d
h:if r<0{goto j
}
D=e
k: *(*int32)(unsafe.Add(b,uint32(l1)+12))=35
*(*int32)(unsafe.Add(b,uint32(l1)+56))=12
*(*int32)(unsafe.Add(b,uint32(l1)+4))=1
j=D
goto d
j:s=g+12
d= *(*int32)(unsafe.Add(b,uint32(s)))
c=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if uint32(c)<=223{goto l
}
if uint32(c)<=239{goto m
}
f=2097151
if 244<uint32(c){a=f
goto b
}
y=d+3
if uint32(l3)<=uint32(y){a=f
goto b
}
i=int32(*(*int8)(unsafe.Add(b,uint32(d)+1)))
switch c-240{case 0:goto n
default:case 4:goto o
}
if-65<i{a=f
goto b
}
e:z=int32(*(*int8)(unsafe.Add(b,uint32(d)+2)))
if-65<z{a=f
goto b
}
A=int32(*(*int8)(unsafe.Add(b,uint32(y))))
if-65<A{a=f
goto b
}
B=6
C=63
o=A
p=4
q=(c<<(uint(B)%32)&448|i&C)<<12|z&C<<(uint(B)%32)
f: *(*int32)(unsafe.Add(b,uint32(s)))=p+d
a=q|o&63
b:if a==2097151{goto a
}
if uint32(a)<=12271{goto p
}
if uint32(a)<12289{goto c
}
if uint32(a)<=64975{goto q
}
if uint32(a)<65008{goto c
}
if uint32(a)<65534{goto a
}
if uint32(a-65536)<1048576{goto a
}
c:if uint32(a-8204)<2{goto a
}
if uint32(a-8255)<2{goto a
}
I= *(*int32)(unsafe.Add(b,uint32(g)+12))
D=I
goto k
l:l=2097151
if uint32(c)<194{a=l
goto b
}
t=d+1
if uint32(l3)<=uint32(t){a=l
goto b
}
u=int32(*(*int8)(unsafe.Add(b,uint32(t))))
if-65<u{a=l
goto b
}
o=u
p=2
q=c<<6&1984
goto f
m:h=2097151
v=d+2
if uint32(l3)<=uint32(v){a=h
goto b
}
n=int32(*(*int8)(unsafe.Add(b,uint32(d)+1)))
if c==224{goto r
}
if-65<n{a=h
goto b
}
s:w=int32(*(*int8)(unsafe.Add(b,uint32(v))))
if-65<w{a=h
goto b
}
x=6
o=w
p=3
q=(c<<(uint(x)%32)&960|n&63)<<(uint(x)%32)
goto f
r:if 224<=uint32((n- -64)&255){goto s
}
a=h
goto b
o:if i<= -113{goto e
}
a=f
goto b
n:if 208<=uint32((i- -64)&255){goto e
}
a=f
goto b
p:if uint32(a)<=8191{goto t
}
if uint32(a)<8304{goto c
}
if uint32(a-11264)<4294964624{goto a
}
goto c
t:if 894<uint32(a){goto a
}
if uint32(a-248)<645{goto a
}
goto c
q:if 4294960896<=uint32(a-63744){goto c
}
goto a
i:return 0
}
func Fn4757(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ap,aq,ar,b,as,c,u,at,E,d,F,G,H,I,v,au int32
var av,J,K,aw,w,ax,x,y,z,ay,e,L,N,az,f,O int32
var P,aA,g,Q,R,aB,h,S,T,aC,i,U,V,aD,j,W int32
var X,aE,A,Y,aF,Z,B,C,aG,k,aa,ab,aH,l,ac,ad int32
var aI,n,ae,af,aJ,o,ag,ah,aK,p,ai,aj,aL,q,ak,al int32
var aM,r,am,aN,an,s,t,D,ao,aO int32
ap=m.G0
aq=m.G4
if ap-aq<65536{goto f
}
ar=m.G0
b=ar-48
m.G0=b
as= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=as+1
c= *_i32(a,uint32(l2)+20)
if c==4{goto g
}
x= *_i32(a,uint32(l2)+16)
if l0== -1{goto h
}
switch c-1{case 0:goto b
case 1:goto i
case 2:goto j
default:s=b
}
a:D=(s-b)>>2
c: *_i32(a,uint32(l2)+20)=0
ao=D
k:m.T0[l1].(func(*base.Module,int32,int32,int32,int32))(m,b,ao,l2,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto d
}
*_i32(a,uint32(l2)+20)=c
*_i32(a,uint32(l2)+16)=x
e:m.G0=b+48
return
f:base.Wasm_trap_unreachable()
for{}
g:u= *_i32(a,uint32(l2))
at= *_i32(a,uint32(l2)+4)
if u==at{goto l
}
w=u
m:ax=255
*_u8(a,uint32(w))=uint8(ax)
*_i32(a,uint32(l2))=w+1
goto e
l:E= *_i32(a,uint32(l2)+24)
d=1
F=u-E-20
G=int32(uint32(F)>>(uint(d)%32))
if uint32(G)<=uint32(d){goto n
}
H=G
o:I=H+F
v=Fn11479(m,E,d,I,21)
a=m.M
au=m.ExcPending
if au!=0{goto d
}
if v==0{goto e
}
av= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=v
J=20
K=v+J
*_i32(a,uint32(l2)+4)=K+I
aw= *_i32(a,uint32(l2))
w=aw-av+K-J
goto m
n:H=d
goto o
d:return
b: *_i32(a,uint32(b))=x
t=1
if c!=t{D=t
goto c
}
if x==63{D=t
goto c
}
*_i32(a,uint32(l2)+16)=63
ao=t
goto k
h:if c!=0{goto b
}
s=b
goto a
j: *_i32(a,uint32(b)+8)=120
*_i64(a,uint32(b))=150323855398
B=b|12
C=int32(uint32(l0)>>28)
if C!=0{goto p
}
k=B
q:aa=int32(uint32(l0)>>24)&15
ab=aa|C
if ab!=0{goto r
}
l=k
s:ac=int32(uint32(l0)>>20)&15
ad=ac|ab
if ad!=0{goto t
}
n=l
u:ae=int32(uint32(l0)>>16)&15
af=ae|ad
if af!=0{goto v
}
o=n
w:ag=int32(uint32(l0)>>12)&15
ah=ag|af
if ah!=0{goto x
}
p=o
y:ai=int32(uint32(l0)>>8)&15
aj=ai|ah
if aj!=0{goto z
}
q=p
A:ak=int32(uint32(l0)>>4)&15
al=ak|aj
if al!=0{goto B
}
r=q
C:am=l0&15
if am|al!=0{goto D
}
an=48
E: *_i32(a,uint32(r))=an
*_i32(a,uint32(r+4))=59
s=r+8
goto a
i: *_i64(a,uint32(b))=184683593813
y=b|8
z=int32(uint32(l0)>>28)
if z!=0{goto F
}
e=y
G:L=int32(uint32(l0)>>24)&15
N=L|z
if N!=0{goto H
}
f=e
I:O=int32(uint32(l0)>>20)&15
P=O|N
if P!=0{goto J
}
g=f
K:Q=int32(uint32(l0)>>16)&15
R=Q|P
if R!=0{goto L
}
h=g
M:S=int32(uint32(l0)>>12)&15
T=S|R
if T!=0{goto N
}
i=h
O:U=int32(uint32(l0)>>8)&15
V=U|T
if V!=0{goto P
}
j=i
Q:W=int32(uint32(l0)>>4)&15
X=W|V
if X!=0{goto R
}
A=j
S:Y=l0&15
if Y|X!=0{goto T
}
Z=48
U: *_i32(a,uint32(A))=Z
s=A+4
goto a
F:ay=int32(*_i8(a,uint32(z)+uint32(_consts[18])))
*_i32(a,uint32(y))=ay
e=y+4
goto G
H:az=int32(*_i8(a,uint32(L)+uint32(_consts[18])))
*_i32(a,uint32(e))=az
f=e+4
goto I
J:aA=int32(*_i8(a,uint32(O)+uint32(_consts[18])))
*_i32(a,uint32(f))=aA
g=f+4
goto K
L:aB=int32(*_i8(a,uint32(Q)+uint32(_consts[18])))
*_i32(a,uint32(g))=aB
h=g+4
goto M
N:aC=int32(*_i8(a,uint32(S)+uint32(_consts[18])))
*_i32(a,uint32(h))=aC
i=h+4
goto O
P:aD=int32(*_i8(a,uint32(U)+uint32(_consts[18])))
*_i32(a,uint32(i))=aD
j=i+4
goto Q
R:aE=int32(*_i8(a,uint32(W)+uint32(_consts[18])))
*_i32(a,uint32(j))=aE
A=j+4
goto S
T:aF=int32(*_i8(a,uint32(Y)+uint32(_consts[18])))
Z=aF
goto U
p:aG=int32(*_i8(a,uint32(C)+uint32(_consts[18])))
*_i32(a,uint32(B))=aG
k=B+4
goto q
r:aH=int32(*_i8(a,uint32(aa)+uint32(_consts[18])))
*_i32(a,uint32(k))=aH
l=k+4
goto s
t:aI=int32(*_i8(a,uint32(ac)+uint32(_consts[18])))
*_i32(a,uint32(l))=aI
n=l+4
goto u
v:aJ=int32(*_i8(a,uint32(ae)+uint32(_consts[18])))
*_i32(a,uint32(n))=aJ
o=n+4
goto w
x:aK=int32(*_i8(a,uint32(ag)+uint32(_consts[18])))
*_i32(a,uint32(o))=aK
p=o+4
goto y
z:aL=int32(*_i8(a,uint32(ai)+uint32(_consts[18])))
*_i32(a,uint32(p))=aL
q=p+4
goto A
B:aM=int32(*_i8(a,uint32(ak)+uint32(_consts[18])))
*_i32(a,uint32(q))=aM
r=q+4
goto C
D:aN=int32(*_i8(a,uint32(am)+uint32(_consts[18])))
an=aN
goto E
}
func Fn4849(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,d,w,x,g,i,j,y,b,k,z,A,l,n,o,p int32
var q,r,B,C,D,s,E,F,t,c,G,H,I,h,e,f int32
var J,u,K int32
var L,N int64
v=m.G0
d=v-16
m.G0=d
w= *_i32(a,uint32(l0)+28)
if w!=0{goto e
}
g= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(g-16))
if i==0{goto f
}
if i!=0{}
b= *_i32(a,uint32(g-8))
if 26<uint32(b){goto c
}
if int32(1)<<(uint(b)%32)&67111040==0{goto c
}
k=g-4
z= *_i32(a,uint32(k))
if z==0{goto d
}
if 48<uint32(b){goto g
}
A= *_i32(a,uint32(b<<2)+uint32(_consts[19]))
l=A
h:n= *_i32(a,uint32(k))
o= *(*int32)(unsafe.Add(a,_consts[20]))
if o==0{goto i
}
q=o
j:if uint32(n)<=76{goto k
}
r=0
l:B=int32(*_u16(a,uint32(r<<1)+uint32(_consts[21])))
C= *_i32(a,uint32(q)+20)
D=Fn37851(m,B+26781896,C)
a=m.M
*_i32(a,uint32(d)+4)=D
*_i32(a,uint32(d))=l
s=Fn13852(m,0,8623275,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1))=s
F= *_i32(a,uint32(s)+4)
if F&64!=0{goto m
}
t=262
n: *_i32(a,uint32(l1)+8)=t
b:m.G0=d+16
return
e:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
f:j=0
Fn13876(m,j,9058008,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
d:if 48<uint32(b){goto o
}
I= *_i32(a,uint32(b<<2)+uint32(_consts[19]))
h=I
p:e=Fn37997(m,h)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
u=f+20
if e!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
K=0
*_u8(a,uint32(e+u))=uint8(K)
goto b
c:if b!= -1001{goto d
}
c=Fn11438(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+16)=15
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
H=0
*_u8(a,uint32(c)+35)=uint8(H)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
L= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(c)+20)=L
N= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(c)+27)=N
goto b
g:l=8527166
goto h
i:p=28255024
*(*int32)(unsafe.Add(a,_consts[20]))=p
q=p
goto j
k:r=n
goto l
m:t=6
goto n
o:h=8527166
goto p
q:base.MemoryCopy(m,u,h,e)
goto r
}
func Fn5035(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,g,p,q,r,d,e,s,t,u,v,w int32
var x,y,z,h,A,c,B,C,D,E,F,G,H,I,J,K int32
var L,N,i,O,j,P,Q int32
var R,S,T,f,U int64
_=I
k=m.G0
b=k-80
m.G0=b
*_i64(a,uint32(b)+64)=2
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b- -64
if n==8{goto d
}
g=0
e:p=Fn11539(m,l,g,8784391,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
v= *_i32(a,uint32(e)+8)
if uint32(v)<=1{goto g
}
R= *_i64(a,uint32(b)+64)
if uint64(R-4)<=18446744073709551612{goto h
}
c= *_i32(a,uint32(e))
B= *_i32(a,uint32(c)+56)
S=m.T0[B].(func(*base.Module,int32)int64)(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn13257(m,base.I32_wrap_i64(S))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=D
T= *_i64(a,uint32(b)+64)
Fn5127(m,b+48,c,T)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(b)+56))
if G==7{goto i
}
c:N=int32(*_u8(a,uint32(b)+57))
if N==0{goto b
}
i= *_i32(a,uint32(b)+48)
O= *_i32(a,uint32(i))
j=O-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
P= *_i32(a,uint32(b)+48)
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+80
return
d:g=l0+16
goto e
a:return
f:s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:z=int32(*_u8(a,uint32(l0)+24))
if z==8{goto j
}
h=2
k:Fn11511(m,h,9273004,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
j:h=1
goto k
i:f=0
l:H= *_i32(a,uint32(l1))
I=Fn13303(m,H,f,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
U= *_i64(a,uint32(b)+64)
Fn5127(m,b+48,c,U)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+56))
if L==7{f=f+1
goto l
}
goto c
goto c
}
func Fn5039(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,v,w,x,n,y,z,A,e,f,B,C,D,E,F int32
var G,H,g,I,o,J,K,L,N,O,p,q,r,h,i,d int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,s,j,t,k int32
var u,l int32
var ab int64
_=W
b=m.G0
c=b+ -64
m.G0=c
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(c)+36)=x
*_i32(a,uint32(c)+32)=b+ -4
if w==8{goto d
}
n=0
e:y=Fn11539(m,v,n,9242667,b+-32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(c)+60)
e= *_i32(a,uint32(A))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
E= *_i32(a,uint32(f)+8)
if E==0{goto g
}
g= *_i32(a,uint32(f))
I= *_i32(a,uint32(g))
o= *_i32(a,uint32(I))
if o==0{goto c
}
J= *_i32(a,uint32(o)+88)
if J==0{goto c
}
K=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=K
N= *_i32(a,uint32(g))
O= *_i32(a,uint32(N))
p= *_i32(a,uint32(O)+88)
q=b+ -8
if q!=0{goto h
}
r=p+548
i:h= *_i32(a,uint32(p+524))
*_i32(a,uint32(r))=h
if h!=0{goto j
}
i=0
k:if i==0{goto b
}
d=i
l:P=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(c)+48)=775
*_i32(a,uint32(c)+40)=P
ab=int64(*_u32(a,uint32(d)+12))
Fn11550(m,b+-24,8699358,5,ab)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn11555(m,b+-24,8891539,8,d+4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(d))
Fn11555(m,b+-24,8649546,5,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
W=Fn13301(m,V,b+-24)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(g))
Z= *_i32(a,uint32(Y))
aa= *_i32(a,uint32(Z)+88)
s=b+ -8
if s!=0{goto m
}
j=aa+548
n:t= *_i32(a,uint32(j))
if t==0{goto o
}
k= *_i32(a,uint32(t))
*_i32(a,uint32(j))=k
if k!=0{goto p
}
u=0
q:l=u
r:if l!=0{d=l
goto l
}
b:m.G0=c- -64
return
d:n=l0+16
goto e
a:return
f:B= *_i32(a,uint32(e)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(c))=C
Fn13876(m,0,9048228,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:F= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(c)+16)=G
Fn13876(m,0,9022407,b+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
c: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
h:r=q
goto i
j:i=h+8
goto k
m:j=s
goto n
o:l=0
goto r
p:u=k+8
goto q
}
func Fn5650(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,I,e,J,f,s,l,b,g,K,t,L,n,o,u,v int32
var w,h,x,i,y,N,p,z,A,O,P,B,C,Q,R,S int32
var D,E,T,U,j,F,V,W,k,X,q,c,d,Y,G,Z int32
var H,aa int32
r= *_i32(a,uint32(l0)+28)
if 2<=uint32(r){goto g
}
if r==0{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==8{goto h
}
B=s
i:if B&255==1{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[26]))
if C==0{goto j
}
R= *_i32(a,uint32(C)+4)
Fn11503(m,4,1,R+20,0,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
g:Fn11502(m,0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
J=m.ExcPending
if J==0{return
}
a:return
k:H=0
Fn13876(m,H,8505735,H)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
d:F= -1
if j==0{k=F
goto e
}
V= *_i32(a,uint32(j)+256)
if V!=0{k=F
goto e
}
W= *_i32(a,uint32(j)+744)
k=W
e:if 41<uint32(k){goto l
}
X= *_i32(a,uint32(k<<3)+uint32(_consts[27]))
q=X
m:c=Fn37997(m,q)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
G=d+20
if c!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
Z=0
*_u8(a,uint32(c+G))=uint8(Z)
return
c:D= *(*int32)(unsafe.Add(a,_consts[28]))
E=0
Fn10898(m,E,8192,9042920,E)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if D==0{goto k
}
U= *_i32(a,uint32(D-16))
j=U
goto d
h:l= *_i32(a,uint32(f))
b= *(*int32)(unsafe.Add(a,_consts[26]))
if b==0{p=l
goto f
}
g= *_i32(a,uint32(l)+16)
if g==b{p=l
goto f
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto p
}
w=g
q:h= *_i32(a,uint32(w)+8)
x=base.B2i32(h==b)
if h==b{i=x
goto b
}
if h!=0{w=h
goto q
}
i=x
b:y=i
r:if y==0{goto s
}
N= *_i32(a,uint32(f))
p=N
f:z= *_i32(a,uint32(p-16))
if z!=0{j=z
goto d
}
A=0
Fn13876(m,A,9048978,A)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
s:P=int32(*_u8(a,uint32(l0)+56))
B=P
goto i
p:t= *_i32(a,uint32(g)+312)
if t==0{goto t
}
L= *_i32(a,uint32(g)+328)
n=L
o=t-1
u:u= *_i32(a,uint32(n))
v=base.B2i32(u==b)
if u==b{i=v
goto b
}
if o!=0{n=n+4
o=o-1
goto u
}
i=v
goto b
t:y=0
goto r
j:Fn11503(m,9,1,0,19,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
l:q=9844351
goto m
n:base.MemoryCopy(m,G,q,c)
goto o
}
func Fn5663(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,c,F,t,G,g,H,h,b,I,J,i,K,u,L,n int32
var o,v,w,x,j,y,k,z,N,p,O,P,Q,q,R,S int32
var T,A,U,V,r,s,B,l,W,d,e,f,X,C,Y int32
var Z,D int64
E=m.G0
c=E-16
m.G0=c
F= *_i32(a,uint32(l0)+28)
if F!=2{goto g
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[29]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto h
}
p=b
i:if p==0{goto j
}
P= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,P+20,0,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
a:m.G0=c+16
return
g:t=2
Fn11502(m,t,t)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
H=m.ExcPending
if H==0{goto a
}
b:return
c:q=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==4{goto k
}
S=Fn11526(m,q,c+8,2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S!=0{goto e
}
A=0
Fn11503(m,9,2,A,A,q)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
h:if b==0{goto c
}
J= *_i32(a,uint32(h))
i= *_i32(a,uint32(J)+16)
if i==b{goto c
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto l
}
x=i
m:j= *_i32(a,uint32(x)+8)
y=base.B2i32(j==b)
if j==b{k=y
goto d
}
if j!=0{x=j
goto m
}
k=y
d:z=k
n:if z!=0{goto c
}
N= *(*int32)(unsafe.Add(a,_consts[29]))
p=N
goto i
l:u= *_i32(a,uint32(i)+312)
if u==0{goto o
}
L= *_i32(a,uint32(i)+328)
n=L
o=u-1
p:v= *_i32(a,uint32(n))
w=base.B2i32(v==b)
if v==b{k=w
goto d
}
if o!=0{n=n+4
o=o-1
goto p
}
k=w
goto d
o:z=0
goto n
j:Fn11503(m,9,1,0,18,h)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
e:V= *_i32(a,uint32(h))
r= *_i32(a,uint32(V-12))
if r==0{goto q
}
D= *_i64(a,uint32(c)+8)
if D&127!=0{goto r
}
*_i32(a,uint32(l1)+8)=2
goto a
k:Z= *_i64(a,uint32(q))
*_i64(a,uint32(c)+8)=Z
goto e
q: *_i32(a,uint32(l1)+8)=2
goto a
r:s=0
if r==s{d=s
goto f
}
B=r+132
s:l= *_i32(a,uint32(B))
if l==0{d=s
goto f
}
W=int32(*_i8(a,uint32(l)+4))
if base.I32_wrap_i64(D)!=W{B=l
goto s
}
d=l+5
f:if d==0{goto t
}
e=Fn37997(m,d)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
C=f+20
if e!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
Y=0
*_u8(a,uint32(e+C))=uint8(Y)
goto a
t: *_i32(a,uint32(l1)+8)=1
goto a
u:base.MemoryCopy(m,C,d,e)
goto v
}
func Fn5815(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,g,r,s,e,c,t,u,v,w,x,y,z int32
var A,B,C,h,D,E,d,F,G,i,H,I,J,K,L,N int32
var O,P,Q,j,R,k,S,T,U,V,W,X,l,Y,Z,aa int32
var f,ab,ac,n,ad int32
_,_,_,_,_=u,B,N,W,Y
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
g= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(g)+20)
s= *_i32(a,uint32(r))
e=g-s
c= *_i32(a,uint32(e))
if c==0{goto d
}
w=int32(*_u8(a,uint32(c)+122))
if w&8!=0{goto e
}
h=Fn5884(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h==0{goto f
}
d=h
g:F=Fn5897(m,d,b+44,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
j=Fn5886(m,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if j==0{goto i
}
l=0
Y=Fn5888(m,d,l,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(d))
f=Fn11229(m,j,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if f!=0{goto j
}
*_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l1))=ad
b:m.G0=b+48
return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[30]))
u=Fn11991(m,t,0,8521345,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:x= *_i32(a,uint32(c)+104)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+32)=z
*_i32(a,uint32(b)+36)=y
A= *(*int32)(unsafe.Add(a,_consts[30]))
B=Fn11991(m,A,0,8401052,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:E= *_i32(a,uint32(e))
d=E
goto g
h:i= *_i32(a,uint32(e))
H= *_i32(a,uint32(i)+104)
I= *_i32(a,uint32(H))
J= *_i32(a,uint32(i)+48)
*_i32(a,uint32(b)+16)=J
*_i32(a,uint32(b)+20)=I
K= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+24)=K
L= *(*int32)(unsafe.Add(a,_consts[30]))
N=Fn11991(m,L,0,8633205,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+44)
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:k= *_i32(a,uint32(e))
S= *_i32(a,uint32(k)+104)
T= *_i32(a,uint32(S))
U= *_i32(a,uint32(k)+48)
*_i32(a,uint32(b))=U
*_i32(a,uint32(b)+4)=T
V= *(*int32)(unsafe.Add(a,_consts[30]))
W=Fn11991(m,V,0,9596131,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
j: *_i32(a,uint32(l1))=f
ac= *_i32(a,uint32(f)+4)
if ac&64!=0{goto k
}
n=262
l: *_i32(a,uint32(l1)+8)=n
goto b
k:n=6
goto l
}
func Fn5962(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,H,I,J,b,o,K,p,L,q,N,r,s,t,u,O int32
var d,c,P,Q,R,S,T,v,U,V,w,W,x,X,y,z int32
var g,Y,A,k,e,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,B,al,am,C,an,D,ao,E,F,h,ap,G,l,f,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var i,aF,aG,j,aH,aI int64
_,_,_,_,_=S,ac,aj,at,aD
n=0
H=m.G0
I=m.G4
if H-I<65536{goto j
}
J=m.G0
b=J-80
m.G0=b
o=1
K= *_i32(a,uint32(l0)+28)
if K!=o{goto k
}
q=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==7{goto l
}
r=q
s=9
t=6
u=1
m:Fn11503(m,s,u,0,t,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+80
return
j:base.Wasm_trap_unreachable()
for{}
l:d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(q))
P= *_i32(a,uint32(c)+24)
if P!=2{goto n
}
i=0
v=0
U=int32(*_u8(a,uint32(c)+8))
if U&4!=0{goto o
}
x= *_i32(a,uint32(c)+16)
X= *_i32(a,uint32(c)+12)
y= *_i32(a,uint32(x+(X|base.I32_wrap_i64(i))<<2))
if y== -1{k=v
goto c
}
z=y
p:g=z+x
aG= *_i64(a,uint32(g)+16)
if aG!=i{goto e
}
Y= *_i32(a,uint32(g)+24)
if Y!=0{goto e
}
e=g
f:if e!=0{goto q
}
r:aa= *_i32(a,uint32(d)+16)
ab= *_i32(a,uint32(aa)+4)
*_i32(a,uint32(b))=ab
ac=Fn11991(m,0,0,8522588,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
k:p=1
Fn11502(m,p,p)
a=m.M
L=m.ExcPending
if L==0{r=n
s=o
t=n
u=0
goto m
}
a:return
n:Q= *_i32(a,uint32(d)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(b)+64)=R
S=Fn11991(m,0,0,8522588,b- -64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
s:ae= *_i32(a,uint32(e))
Fn11546(m,d,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[32]))
if ag!=0{goto t
}
j=1
B=0
al=int32(*_u8(a,uint32(c)+8))
if al&4!=0{goto u
}
D= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(c)+12)
E= *_i32(a,uint32(D+(ao|base.I32_wrap_i64(j))<<2))
if E== -1{l=B
goto d
}
F=E
v:h=F+D
aI= *_i64(a,uint32(h)+16)
if aI!=j{goto g
}
ap= *_i32(a,uint32(h)+24)
if ap!=0{goto g
}
f=h
h:if f!=0{goto w
}
i:ar= *_i32(a,uint32(d)+16)
as= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(b)+16)=as
at=Fn11991(m,0,0,8522588,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
c:e=k
goto f
o:aF=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(aF){goto x
}
y:e=0
goto f
x:V= *_i32(a,uint32(c)+16)
w=V+base.I32_wrap_i64(i)<<4
W=int32(*_u8(a,uint32(w)+8))
if W!=0{k=w
goto c
}
goto y
z:k=v
goto c
e:A= *_i32(a,uint32(g)+12)
if A!= -1{z=A
goto p
}
goto z
q:Z=int32(*_u8(a,uint32(e)+8))
if Z==7{goto s
}
goto r
t:ah= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(b)+48)=ai
aj=Fn11991(m,0,0,8522588,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
A:av= *_i32(a,uint32(d-4))
aw= *_i32(a,uint32(f))
ax= *_i32(a,uint32(d-8))
ay= *_i32(a,uint32(ax)+16)
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,av,aw)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto b
}
aB= *_i32(a,uint32(d)+16)
aC= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(b)+32)=aC
aD=Fn11991(m,0,0,8522588,b+32)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
d:f=l
goto h
u:aH=int64(*_u32(a,uint32(c)+20))
if uint64(j)<uint64(aH){goto B
}
C:f=0
goto h
B:am= *_i32(a,uint32(c)+16)
C=am+base.I32_wrap_i64(j)<<4
an=int32(*_u8(a,uint32(C)+8))
if an!=0{l=C
goto d
}
goto C
D:l=B
goto d
g:G= *_i32(a,uint32(h)+12)
if G!= -1{F=G
goto v
}
goto D
w:aq=int32(*_u8(a,uint32(f)+8))
if aq==7{goto A
}
goto i
goto i
}
func Fn6427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var l,a,n,o,p,c,d,e,f,g,h,i,q,r,s,t int32
var u,j,k int32
l=m.G0
a=l-128
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
n= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+92)))=a+96
*(*int32)(unsafe.Add(b,uint32(a+88)))=a+112
*(*int32)(unsafe.Add(b,uint32(a+84)))=a+100
*(*int32)(unsafe.Add(b,uint32(a+80)))=a+116
*(*int32)(unsafe.Add(b,uint32(a)+76))=a+104
*(*int32)(unsafe.Add(b,uint32(a)+72))=a+120
*(*int32)(unsafe.Add(b,uint32(a)+68))=a+108
*(*int32)(unsafe.Add(b,uint32(a)+64))=a+124
o=Fn11538(m,n,8527513,a- -64)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!= -1{goto b
}
k= -1
c:m.G0=a+128
return k
a:return 0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+100))
d= *(*int32)(unsafe.Add(b,uint32(a)+116))
e= *(*int32)(unsafe.Add(b,uint32(a)+104))
f= *(*int32)(unsafe.Add(b,uint32(a)+120))
g= *(*int32)(unsafe.Add(b,uint32(a)+108))
h= *(*int32)(unsafe.Add(b,uint32(a)+124))
i= *(*int32)(unsafe.Add(b,uint32(a)+112))
if i!=0{goto d
}
*(*int32)(unsafe.Add(b,uint32(a+20)))=c
*(*int32)(unsafe.Add(b,uint32(a+16)))=d
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
*(*int32)(unsafe.Add(b,uint32(a)+8))=f
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
*(*int32)(unsafe.Add(b,uint32(a)))=h
t=Fn6514(m,l1,l4,l2,9183182,8543748,a)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
j=t
e: *(*int32)(unsafe.Add(b,uint32(l3)))=j
k=0
goto c
d: *(*int32)(unsafe.Add(b,uint32(a+48)))=d
*(*int32)(unsafe.Add(b,uint32(a+52)))=c
*(*int32)(unsafe.Add(b,uint32(a+56)))=i
q= *(*int32)(unsafe.Add(b,uint32(a)+96))
*(*int32)(unsafe.Add(b,uint32(a+60)))=q
*(*int32)(unsafe.Add(b,uint32(a)+32))=h
*(*int32)(unsafe.Add(b,uint32(a)+36))=g
*(*int32)(unsafe.Add(b,uint32(a)+40))=f
*(*int32)(unsafe.Add(b,uint32(a)+44))=e
r=Fn6514(m,l1,l4,l2,9183182,8543685,a+32)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
j=r
goto e
}
func Fn6678(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,b,e,B,j,C,D,E,l,F,n,G,H,I,c,o int32
var J,p,K,L,q,N,r,O,s,t,g,P,u,k,d,f int32
var Q,R,v,w,S,x,h,T,U,y,V,z,W,X int32
var i,Y,Z int64
_=C
A=m.G0
b=A-32
m.G0=b
e=Fn11437(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
j=0
*_u8(a,uint32(e)+24)=uint8(j)
*_i64(a,uint32(e)+16)=4847377627310194692
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=e
C=Fn12020(m,l0,b+16,b,j,j)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E=int32(*_u8(a,uint32(b)+25))
if E==0{goto d
}
l= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(l))
n=F-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
G= *_i32(a,uint32(b)+16)
Fn13802(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d:if l1==0{goto a
}
I=int32(*_u8(a,uint32(b)+8))
if I!=7{goto a
}
c= *_i32(a,uint32(b))
if l2!=0{goto i
}
i=0
p=0
K=int32(*_u8(a,uint32(c)+8))
if K&4!=0{goto j
}
r= *_i32(a,uint32(c)+16)
O= *_i32(a,uint32(c)+12)
s= *_i32(a,uint32(r+(O|base.I32_wrap_i64(i))<<2))
if s== -1{k=p
goto c
}
t=s
k:g=t+r
Z= *_i64(a,uint32(g)+16)
if Z!=i{goto e
}
P= *_i32(a,uint32(g)+24)
if P!=0{goto e
}
d=g
f:if d==0{goto a
}
f= *_i32(a,uint32(d))
Q=int32(*_u8(a,uint32(d)+8))
if Q!=10{goto l
}
w= *_i32(a,uint32(f)+8)
S= *_i32(a,uint32(f)+12)
x= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=S
*_i32(a,uint32(l1))=w
if x&65280==0{goto a
}
h=w
g:T= *_i32(a,uint32(h))
*_i32(a,uint32(h))=T+1
a:U=int32(*_u8(a,uint32(b)+9))
if U==0{goto h
}
y= *_i32(a,uint32(b))
V= *_i32(a,uint32(y))
z=V-1
*_i32(a,uint32(y))=z
if z!=0{goto h
}
W= *_i32(a,uint32(b))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
h:m.G0=b+32
return
b:return
i:o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=o
J= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+4)=J
*_i32(a,uint32(l1))=c
if o&65280!=0{h=c
goto g
}
goto a
c:d=k
goto f
j:Y=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(Y){goto m
}
n:d=0
goto f
m:L= *_i32(a,uint32(c)+16)
q=L+base.I32_wrap_i64(i)<<4
N=int32(*_u8(a,uint32(q)+8))
if N!=0{k=q
goto c
}
goto n
o:k=p
goto c
e:u= *_i32(a,uint32(g)+12)
if u!= -1{t=u
goto k
}
goto o
l:R= *_i32(a,uint32(d)+4)
v= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=R
*_i32(a,uint32(l1))=f
if v&65280!=0{h=f
goto g
}
goto a
goto a
}
func Fn6865(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,l,n,R,d,S,e,T,U,y,z,o,p,q,r,V int64
var W,s,t,X,Y,u,v,b,c,A,B int64
var Z,w,C,aa,ab,i,D,ac,E,F,j,f,ad,G,x,k int32
var ae,af,H,I,J,g,K,ag,ah,L,N,ai,aj,O,P,Q int32
var ak,al,am,an int32
h=0
Z= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(Z-17760))
C= *_i32(a,uint32(w)+20)
if C==0{goto c
}
aa= *_i32(a,uint32(w)+8)
ab= *_i32(a,uint32(w)+16)
l=h
n=h
i=ab
D=C
d:ac=int32(*_u8(a,uint32(i)+8))
if ac==0{b=l
c=n
goto a
}
E= *_i32(a,uint32(i))
F= *_i32(a,uint32(E))
R=int64(*_u32(a,uint32(F)+196))
d=n+R
S=int64(*_u32(a,uint32(F)+192))
e=l+S
j= *_i32(a,uint32(E)+40)
if j==0{b=e
c=d
goto a
}
f= *_i32(a,uint32(j)+20)
if f==0{b=e
c=d
goto a
}
ad= *_i32(a,uint32(j)+8)
G=ad<<2&16
x=32-G
k= *_i32(a,uint32(j)+16)
if f&1!=0{goto e
}
I=k
o=e
p=d
J=f
f:if f==1{b=o
c=p
goto a
}
g=I
q=o
r=p
K=J
g:ag=int32(*_u8(a,uint32(g+8)))
if ag!=0{goto h
}
s=q
t=r
i:N=g+(0-G)
ai=int32(*_u8(a,uint32(N+40)))
if ai!=0{goto j
}
u=s
v=t
k:P=K-2
if P!=0{g=g+x+x
q=u
r=v
K=P
goto g
}
b=u
c=v
a:Q=D-1
if Q!=0{l=b
n=c
i=i+(32-aa<<2&16)
D=Q
goto d
}
A=b
B=c
l:ak=Fn13254(m)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ak
Fn11565(m,l1,A)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
Fn11565(m,l1,B)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
return
c:A=h
B=h
goto l
e:ae=int32(*_u8(a,uint32(k)+8))
if ae!=0{goto m
}
y=e
z=d
n:I=k+x
o=y
p=z
J=f-1
goto f
m:af= *_i32(a,uint32(k))
H= *_i32(a,uint32(af))
T=int64(*_u32(a,uint32(H)+196))
U=int64(*_u32(a,uint32(H)+192))
y=e+U
z=d+T
goto n
h:ah= *_i32(a,uint32(g))
L= *_i32(a,uint32(ah))
V=int64(*_u32(a,uint32(L)+196))
W=int64(*_u32(a,uint32(L)+192))
s=q+W
t=r+V
goto i
j:aj= *_i32(a,uint32(N+32))
O= *_i32(a,uint32(aj))
X=int64(*_u32(a,uint32(O)+196))
Y=int64(*_u32(a,uint32(O)+192))
u=s+Y
v=t+X
goto k
b:return
}
func Fn7021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,b,c,i,r,s,t,j,f,u,v,w,x,y,z,A int32
var B,k,C,D,l,E,F,G,d,e,H,g,I,n,J,K int32
var L,N,O,P,Q,R,S int32
var h,o,p,T int64
_,_=y,O
q=m.G0
b=q-32
m.G0=b
c= *_i32(a,uint32(l2)+uint32(_consts[33]))
i= *_i32(a,uint32(l2))
r= *_i32(a,uint32(i)+112)
*_i32(a,uint32(c)+112)=r
s= *_i32(a,uint32(i)+120)
*_i32(a,uint32(c)+120)=s
t= *_i32(a,uint32(l2)+uint32(_consts[34]))
if t!=42{goto c
}
h= *_i64(a,uint32(l2)+uint32(_consts[35]))
if h== -1{goto c
}
if h==0{goto b
}
j= *_i32(a,uint32(l3))
o=h
e:f=Fn6501(m,c,b+28)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f!=0{goto f
}
Fn11567(m,j,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g:p=o-1
if p!=0{o=p
goto e
}
b:E=int32(*_u16(a,uint32(l3)+8))
if E!=0{goto h
}
i:Fn11415(m,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=b+32
return
c:k= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=k-1
if k==0{goto b
}
j:C= *_i32(a,uint32(l3))
Fn11567(m,C,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=l-1
if l!=0{goto j
}
goto b
a:return
f:v= *_i32(a,uint32(b)+28)
Fn6502(m,c,f,v,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(j))
y=Fn13301(m,x,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11415(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto g
h:F= *_i32(a,uint32(l2))
G=int32(*_u16(a,uint32(F)+148))
if G!=1{goto k
}
L= *_i32(a,uint32(l2)+uint32(_consts[36]))
N= *_i32(a,uint32(l3))
O=Fn13301(m,L,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:Q= *_i32(a,uint32(l3))
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto i
k:d= *_i32(a,uint32(l3))
e= *_i32(a,uint32(d))
H=int32(*_u8(a,uint32(d)+8))
if H!=10{goto l
}
g= *_i32(a,uint32(e)+8)
I= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=I
*_i32(a,uint32(l1))=g
if n&65280!=0{goto m
}
n:Fn13803(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
l:T= *_i64(a,uint32(d)+4)
*_i64(a,uint32(l1)+4)=T
*_i32(a,uint32(l1))=e
goto d
m:J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto n
}
func Fn7062(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,e,s,h,t,u,i,v,w,x,b,y,z,f,A int32
var B,g,C,D,j,E,k,l,F,n,G,d,o,H,c,I int32
var J,K,L,N,O,p,P,Q int32
_=L
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
e= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(e-16))
if s==0{goto f
}
w=int32(*_u8(a,uint32(e-24)))
if w==0{goto g
}
x= *_i32(a,uint32(e-32))
b=x+48
if b==0{goto d
}
y=int32(*_u8(a,uint32(b)))
if y!=2{goto d
}
z= *_i32(a,uint32(b)+76)
if z!=0{goto h
}
d: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
b:return
f:h= *(*int32)(unsafe.Add(a,_consts[32]))
if h!=0{goto i
}
j:i=0
Fn13876(m,i,8521472,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
i:t= *_i32(a,uint32(h)+16)
u= *(*int32)(unsafe.Add(a,_consts[37]))
if t==u{goto b
}
goto j
g: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
h:f= *_i32(a,uint32(b)+72)
if f&1!=0{goto k
}
g=f
l:if g==0{goto m
}
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
j= *_i32(a,uint32(b)+68)
E= *_i32(a,uint32(b)+20)
k=28
l=E*k
F= *_i32(a,uint32(b)+4)
n=F<<17>>31&k
G=int32(*_u8(a,uint32(j+l+n)+24))
if G!=183{goto b
}
d=n+l+j+52
n:o= *_i32(a,uint32(d-36))
if o&6==0{goto c
}
H= *_i32(a,uint32(g)+16)
c=H+o&-8
I=int32(*_u8(a,uint32(c)+8))
if I==0{goto c
}
J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(c)+24)
L=Fn13285(m,J,K,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(c)+9))
if O==0{goto c
}
p= *_i32(a,uint32(c))
P= *_i32(a,uint32(p))
*_i32(a,uint32(p))=P+1
c:Q=int32(*_u8(a,uint32(d)))
if Q==183{d=d+28
goto n
}
goto b
k:A= *(*int32)(unsafe.Add(a,_consts[38]))
B= *_i32(a,uint32(A+f))
g=B
goto l
m: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
}
func Fn7125(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,t,u,i,j,k,v,w,l,x,y,z,h,A,B int32
var b,d,C,D,E,e,F,G,f,H,n,o,p,q,I,J int32
var K,g,L,r int32
s=m.G0
c=s-16
m.G0=c
*_i64(a,uint32(c)+8)=0
t= *_i32(a,uint32(l0)+28)
if t!=0{goto e
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-16))
if j==0{goto f
}
y= *_i32(a,uint32(i-12))
Fn7055(m,c+8,j,y,9844351)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h= *_i32(a,uint32(c)+8)
if h!=0{goto g
}
K= *(*int32)(unsafe.Add(a,_consts[31]))
g=K
b: *_i32(a,uint32(l1))=g
L= *_i32(a,uint32(g)+4)
if L&64!=0{goto h
}
r=262
i: *_i32(a,uint32(l1)+8)=r
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto c
}
a:return
f:k= *(*int32)(unsafe.Add(a,_consts[32]))
if k!=0{goto j
}
k:l=0
Fn13876(m,l,8521472,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
j:v= *_i32(a,uint32(k)+16)
w= *(*int32)(unsafe.Add(a,_consts[37]))
if v==w{goto c
}
goto k
g:A= *_i32(a,uint32(h)+16)
B=0
*_u8(a,uint32(h+A)+20)=uint8(B)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(c)+12)
if uint32(C)<=uint32(d){goto l
}
D=int32(*_u8(a,uint32(b)+4))
if D&64!=0{goto d
}
E= *_i32(a,uint32(b))
if E!=1{goto d
}
e=Fn11467(m,b,1,d,24)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
G= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=G& -513
*_i32(a,uint32(c)+12)=d
g=e
goto b
l:g=b
goto b
d:f=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
n= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(n){goto m
}
o=n
n:p=o+1
if p!=0{goto o
}
p:I=int32(*_u8(a,uint32(b)+4))
if I&64==0{goto q
}
r: *_i32(a,uint32(c)+12)=d
g=f
goto b
m:o=d
goto n
o:q=20
base.MemoryCopy(m,f+q,b+q,p)
goto p
q:J= *_i32(a,uint32(b))
*_i32(a,uint32(b))=J-1
goto r
h:r=6
goto i
}
func Fn7175(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,b,k,x,c,l,y,z,d,h,A,n,o,B,C,i int32
var p,D,E,F,e,G,j,q,H,f,g,I,r,s,t,J int32
var K,L,N,O,P,Q,R,u,v int32
_=Q
w=m.G0
b=w-16
m.G0=b
k= *_i32(a,uint32(l0)+124)
if k==0{goto c
}
x= *_i32(a,uint32(l0)+120)
c=x
l=k<<5
f:y=int32(*_u8(a,uint32(c+8)))
if y==0{goto a
}
z= *_i32(a,uint32(c+24))
d= *_i32(a,uint32(c))
h= *_i32(a,uint32(d)+4)
if h&4!=0{goto g
}
h:n=h&16
if l1==base.B2i32(n==0){goto a
}
o= *_i32(a,uint32(d)+20)
if n!=0{goto i
}
if h&512!=0{goto a
}
E= *_i32(a,uint32(o)+32)
F= *_i32(a,uint32(d))
e=E+(F-32)&-16
j:if e==0{goto a
}
G=int32(*_u8(a,uint32(e)+8))
j=e
q=G
k:switch q&255{case 0:goto a
default:f=j
case 10:goto l
}
m:g= *_i32(a,uint32(f))
I= *_i32(a,uint32(f)+4)
r= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=r
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=g
if r&65280==0{goto d
}
s= *_i32(a,uint32(g)+4)
if s&15!=8{goto n
}
t=0
o:if t==0{goto p
}
Fn13807(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
d:L=int32(*_u8(a,uint32(b)+8))
if L==11{goto q
}
e:P= *_i32(a,uint32(l2))
Q=Fn13286(m,P,z,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
a:u=32
v=l-u
if v!=0{c=c+u
l=v
goto f
}
c:m.G0=b+16
return
g:A= *_i32(a,uint32(d)+20)
if A!=l0{goto a
}
goto h
i:B= *_i32(a,uint32(o)+36)
C= *_i32(a,uint32(d))
i=B+C<<4
p=int32(*_u8(a,uint32(i)+8))
if p!=12{j=i
q=p
goto k
}
D= *_i32(a,uint32(i))
e=D
goto j
l:H= *_i32(a,uint32(j))
f=H+8
goto m
n:t=s&128
goto o
p:J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto d
b:return
q:N=Fn12019(m,b,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{goto c
}
goto e
goto e
}
func Fn7237(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,h,j,v,w,k,x,y,z,A,i,B int32
var C,b,d,D,E,F,e,G,H,f,I,l,n,o,p,J int32
var K,L,g,N,q int32
r=m.G0
c=r-16
m.G0=c
*_i64(a,uint32(c)+8)=0
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(u-16))
if h==0{goto f
}
y= *_i32(a,uint32(h))
z= *_i32(a,uint32(h)+4)
Fn7178(m,c+8,y,z,9844351)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i= *_i32(a,uint32(c)+8)
if i!=0{goto g
}
L= *(*int32)(unsafe.Add(a,_consts[31]))
g=L
b: *_i32(a,uint32(l1))=g
N= *_i32(a,uint32(g)+4)
if N&64!=0{goto h
}
q=262
i: *_i32(a,uint32(l1)+8)=q
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
f:j= *(*int32)(unsafe.Add(a,_consts[32]))
if j!=0{goto j
}
k:k=0
Fn13876(m,k,8521472,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
j:v= *_i32(a,uint32(j)+16)
w= *(*int32)(unsafe.Add(a,_consts[37]))
if v==w{goto c
}
goto k
g:B= *_i32(a,uint32(i)+16)
C=0
*_u8(a,uint32(i+B)+20)=uint8(C)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(c)+12)
if uint32(D)<=uint32(d){goto l
}
E=int32(*_u8(a,uint32(b)+4))
if E&64!=0{goto d
}
F= *_i32(a,uint32(b))
if F!=1{goto d
}
e=Fn11467(m,b,1,d,24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
H= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=H& -513
*_i32(a,uint32(c)+12)=d
g=e
goto b
l:g=b
goto b
d:f=Fn11462(m,(d+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto m
}
n=l
n:o=n+1
if o!=0{goto o
}
p:J=int32(*_u8(a,uint32(b)+4))
if J&64==0{goto q
}
r: *_i32(a,uint32(c)+12)=d
g=f
goto b
m:n=d
goto n
o:p=20
base.MemoryCopy(m,f+p,b+p,o)
goto p
q:K= *_i32(a,uint32(b))
*_i32(a,uint32(b))=K-1
goto r
h:q=6
goto i
}
func Fn7336(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,h,j,v,w,k,x,y,z,i,A,B int32
var b,d,C,D,E,e,F,G,f,H,l,n,o,p,I,J int32
var K,g,L,q int32
r=m.G0
c=r-16
m.G0=c
*_i64(a,uint32(c)+8)=0
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(u-16))
if h==0{goto f
}
y= *_i32(a,uint32(h)+16)
Fn7278(m,c+8,y,h,9844351)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i= *_i32(a,uint32(c)+8)
if i!=0{goto g
}
K= *(*int32)(unsafe.Add(a,_consts[31]))
g=K
b: *_i32(a,uint32(l1))=g
L= *_i32(a,uint32(g)+4)
if L&64!=0{goto h
}
q=262
i: *_i32(a,uint32(l1)+8)=q
c:m.G0=c+16
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
f:j= *(*int32)(unsafe.Add(a,_consts[32]))
if j!=0{goto j
}
k:k=0
Fn13876(m,k,8521472,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
j:v= *_i32(a,uint32(j)+16)
w= *(*int32)(unsafe.Add(a,_consts[37]))
if v==w{goto c
}
goto k
g:A= *_i32(a,uint32(i)+16)
B=0
*_u8(a,uint32(i+A)+20)=uint8(B)
b= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(c)+12)
if uint32(C)<=uint32(d){goto l
}
D=int32(*_u8(a,uint32(b)+4))
if D&64!=0{goto d
}
E= *_i32(a,uint32(b))
if E!=1{goto d
}
e=Fn11467(m,b,1,d,24)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
G= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=G& -513
*_i32(a,uint32(c)+12)=d
g=e
goto b
l:g=b
goto b
d:f=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto m
}
n=l
n:o=n+1
if o!=0{goto o
}
p:I=int32(*_u8(a,uint32(b)+4))
if I&64==0{goto q
}
r: *_i32(a,uint32(c)+12)=d
g=f
goto b
m:n=d
goto n
o:p=20
base.MemoryCopy(m,f+p,b+p,o)
goto p
q:J= *_i32(a,uint32(b))
*_i32(a,uint32(b))=J-1
goto r
h:q=6
goto i
}
func Fn7343(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,w,x,y,b,c,h,i,z,A,B,j,C,D,k,E int32
var F,l,G,n,H,I,o,p,d,q,J,K,L,N,r,O int32
var P,s,t,e,u,v,Q,f,R,S int32
var T int64
_=H
g=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-192
m.G0=b
c=g
h= -1
i=g
e:if h!=1{goto f
}
d=c
q=i
g:if q==0{goto h
}
*(*int32)(unsafe.Add(a,_consts[39]))=1
*(*int32)(unsafe.Add(a,_consts[40]))=d
*_i32(a,uint32(b)+188)=d
Fn13860(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+192
return
a:P=int32(m.ExcTag)
T=int64(m.ExcVals[0])
m.ExcPending=0
if P==0{goto i
}
m.ExcPending=1
j:return
f:z= *_i32(a,uint32(l0)+28)
if z!=0{goto k
}
l:B= *(*int32)(unsafe.Add(a,_consts[39]))
if B!=2{goto m
}
D= *(*int32)(unsafe.Add(a,_consts[41]))
if D==0{goto n
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if F==0{goto o
}
n=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(n)
H=28089328
I= *(*int32)(unsafe.Add(a,_consts[40]))
*(*int32)(unsafe.Add(a,_consts[40]))=b+16
o=b+16
p=b+12
if p==0{goto p
}
*_i32(a,uint32(o)+4)=1
*_i32(a,uint32(o))=p
d=I
q=n
goto g
k: *_i32(a,uint32(b)+188)=c
Fn11501(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto l
m: *_i32(a,uint32(b)+188)=c
j=0
Fn13876(m,j,8875370,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
n: *_i32(a,uint32(b)+188)=c
k=0
Fn13876(m,k,8664051,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
o: *_i32(a,uint32(b)+188)=c
l=0
Fn10898(m,l,2,8761821,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+188)=d
J= *(*int32)(unsafe.Add(a,_consts[41]))
K= *_i32(a,uint32(J)+8)
L=m.T0[K].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=d
if L!=0{goto q
}
r=3
r: *_i32(a,uint32(l1)+8)=r
goto b
q:r=2
goto r
i:s=int32(T)
m.G0=b
t= *_i32(a,uint32(s+4))
e= *_i32(a,uint32(s))
u=b+12
v= *_i32(a,uint32(e)+4)
if v==0{goto c
}
if u==0{goto c
}
Q= *_i32(a,uint32(e))
if Q==u{goto s
}
f=0
t:if f!=0{goto u
}
Fn14365(m,e,t)
a=m.M
S=m.ExcPending
if S!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
s:f=v
goto t
u:R= *_i32(a,uint32(b)+188)
c=R
h=f
i=t
goto e
}
func Fn7448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var i,b,e,j,k,f,l,n,g,h,o,c,p,q,r,s int32
var t,u,v,d,w,x,y,z,A,B,C,D,E,F,G,H int32
i=m.G0
b=i-48
m.G0=b
*_i32(a,uint32(b)+16)=l1
e=6
j=int32(*_u8(a,uint32(l1)+4))
if j&64!=0{goto e
}
k= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=k+1
f=262
f: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+32)=l2
l=int32(*_u8(a,uint32(l2)+4))
if l&64!=0{goto g
}
n= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=n+1
g=262
h: *_i32(a,uint32(b)+40)=g
h=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
o=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if o!=0{goto i
}
if h&1!=0{goto j
}
x=1
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(x)
y=Fn12020(m,0,27997096,b,2,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto k
}
B=int32(*_u8(a,uint32(b)+8))
if B!=0{goto c
}
*_i32(a,uint32(b)+8)=1
c:C=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(C)
b:Fn13803(m,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn13803(m,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn7440(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13803(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
m.G0=b+48
return F
e:f=e
goto f
g:g=e
goto h
i:if h&1!=0{goto l
}
q=1
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(q)
r=Fn12020(m,0,27997176,b,2,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto m
}
u=int32(*_u8(a,uint32(b)+8))
if u!=0{goto d
}
*_i32(a,uint32(b)+8)=1
d:v=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(v)
goto b
l:c=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return 0
m:Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto d
j:d=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(d)
*_i32(a,uint32(b)+8)=d
Fn10898(m,d,2,8662288,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
k:Fn13803(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto c
}
func Fn7508(m*base.Module,l0 int32)int32{a:=m.M
var t,w,x,y,z,A,B,ak,i,al,e,am,an,b,ao,C int32
var n,ap,D,o,u,aq,E,ar,as,F,p,G,at,f,g,H int32
var au,v,I,J,av,K,aw,L,N,O,q,P,r,Q,R,S int32
var T,U,V,c,d,W,X,Y,Z,aa,ab,ac,ad,h,ax,ae int32
var ay,az,aA,aB,j,aC,k,aD,aE,l,aF,aG,aH,af,ag,s int32
var aI,ah,ai,aJ,aK,aL,aM,aj,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int64
t=0
w=l0-72
x= *_i32(a,uint32(w))
if x==t{i=t
goto b
}
y=0
z= *_i32(a,uint32(x))
if z==y{i=y
goto b
}
A=0
B= *_i32(a,uint32(z)+20)
if B==A{i=A
goto b
}
ak= *_i32(a,uint32(B)+4)
i=base.B2i32(ak&-5==9)
b:al= *_i32(a,uint32(l0-8))
e= *_i32(a,uint32(l0)+16)
am= *_i32(a,uint32(e)+24)
an= *_i32(a,uint32(e)+16)
b=Fn11462(m,(am-int32(uint32(an^-1)>>30)&1)<<4+120)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
C=72
base.MemoryFill(m,b,int32(0),C)
*_i32(a,uint32(b)+64)=al
n=b+C
Fn13598(m,n,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
D=0
*_i32(a,uint32(n)+24)=D
o= *_i32(a,uint32(e)+24)
if o==D{goto c
}
u=b+104
aq=int32(*_u8(a,uint32(e)+19))
if aq&2==0{goto d
}
E= *_i32(a,uint32(e)+216)
if E==0{goto d
}
ar= *(*int32)(unsafe.Add(a,_consts[38]))
as= *_i32(a,uint32(ar+E))
F=as
g:p= *_i32(a,uint32(F))
G=p+o<<4
at=int32(*_u8(a,uint32(e)))
if at!=1{goto h
}
O=o&3
if O!=0{goto i
}
U=u
V=p
j:if uint32((o-1)&268435455)<3{goto c
}
c=U
d=V
k:aQ= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aQ
aR= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aR
W=24
aS= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=aS
X=16
aT= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=aT
Y=40
aU= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=aU
Z=32
aV= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aV
aa=48
aW= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aW
ab=56
aX= *_i64(a,uint32(d+ab))
*_i64(a,uint32(c+ab))=aX
ac= -64
ad=d-ac
if ad!=G{c=c-ac
d=ad
goto k
}
c:h= *_i32(a,uint32(l0-68))
if i!=0{goto l
}
*_i32(a,uint32(b)+4)=h
if h==0{goto m
}
aA= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=aA+1
aB= *_i32(a,uint32(h))
j=aB
e:aC= *_i32(a,uint32(l0-48))
*_i32(a,uint32(b)+24)=aC
k= *_i32(a,uint32(l0-56))
if k!=0{goto n
}
o:l= *_i32(a,uint32(l0-52))
if l!=0{goto p
}
q:aH= *_i32(a,uint32(l0-44))
*_i32(a,uint32(b)+28)=aH
af= *_i32(a,uint32(w))
if af!=0{goto r
}
aj=0
s:Fn443(m,b,aj,0)
a=m.M
aN=m.ExcPending
if aN==0{return n
}
a:return 0
d:F=e+32
goto g
h:f=u
g=p
t:H=4
au= *_i32(a,uint32(g+H))
v= *_i32(a,uint32(g))
I=8
J= *_i32(a,uint32(g+I))
*_i32(a,uint32(f+I))=J
*_i32(a,uint32(f+H))=au
*_i32(a,uint32(f))=v
if J&65280!=0{goto u
}
v:K=12
aw= *_i32(a,uint32(g+K))
*_i32(a,uint32(f+K))=aw
L=16
N=g+L
if N!=G{f=f+L
g=N
goto t
}
goto c
u:av= *_i32(a,uint32(v))
*_i32(a,uint32(v))=av+1
goto v
i:q=u
P=O
r=p
w:aO= *_i64(a,uint32(r)+8)
*_i64(a,uint32(q)+8)=aO
aP= *_i64(a,uint32(r))
*_i64(a,uint32(q))=aP
Q=16
R=q+Q
S=r+Q
T=P-1
if T!=0{q=R
P=T
r=S
goto w
}
U=R
V=S
goto j
l:ax= *_i32(a,uint32(h))
ae=Fn15411(m,ax,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn445(m,b,ae)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j=ae
goto e
m:j=t
goto e
n:aD=int32(*_u8(a,uint32(k)+4))
if aD&64==0{goto x
}
y: *_i32(a,uint32(b)+16)=k
goto o
x:aE= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aE+1
goto y
p:aF=int32(*_u8(a,uint32(l)+4))
if aF&64==0{goto z
}
A: *_i32(a,uint32(b)+20)=l
goto q
z:aG= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aG+1
goto A
r:if i!=0{goto B
}
aK= *_i32(a,uint32(af))
aL=Fn15415(m,aK,j,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aj=aL
goto s
B:if j==0{goto f
}
ag= *_i32(a,uint32(j)+12)
if ag==0{goto f
}
s=ag
C:aI= *_i32(a,uint32(s)+4)
if aI==1{goto D
}
ah= *_i32(a,uint32(s)+24)
if ah!=0{s=ah
goto C
}
f:ai=0
E:Fn443(m,b,ai,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
return n
D:ai=s
goto E
}
func Fn7937(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,j,k,l,n,o,p,q,r,h,d,s,f,i int32
var t,u,v,w,x,y,z,A,B,C,D,E,e,F,G,H int32
var I,J int32
var K int64
_=H
g=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+52)=g
*_i32(a,uint32(b)+28)=g
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -36
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -32
*_i32(a,uint32(b)+8)=c+ -24
*_i32(a,uint32(b)+12)=c+ -12
k=Fn11538(m,j,8527524,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
K= *_i64(a,uint32(b)+40)
if K&4294967289!=1{goto d
}
r= *_i32(a,uint32(b)+32)
h=int32(uint32(r)>>2)*3
d=Fn11462(m,(h+30)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=h+2
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
t= *_i32(a,uint32(b)+60)
u= *_i32(a,uint32(b)+32)
v= *_i32(a,uint32(b)+52)
w= *_i32(a,uint32(b)+40)
x=Fn37032(m,i,f,t,u,v,c+-28,c+-8,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto e
}
f:Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,D,1,8850703,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b- -64
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:p= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,p,2,8665231,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g:e= *_i32(a,uint32(b)+36)
if base.B2i32(uint32(e)<=4294967270)&base.B2i32(uint32(e)<=uint32(f))==0{goto h
}
*_i32(a,uint32(d)+16)=e
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(e+i))=uint8(J)
goto b
e:z= *_i32(a,uint32(b)+56)
A= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(b)+32)
if z==A+B{goto g
}
goto f
h:Fn11415(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[45]))
H=Fn11970(m,G,8435638,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn7945(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,F,az,aA int32
var aB,aC,aD,aE,G,aF,aG,H,w,f,aH,I,J,o,x,K int32
var g,y,L,aI,aJ,N,aK,O,aL,h,d,aM,p,aN,aO,aP int32
var P,Q,z,i,aQ,R,S,q,A,T,j,B,U,aR,aS,V int32
var aT,W,X,aU,C,k,aV,Y,Z,r,D,aa,l,E,ab,aW int32
var aX,ac,aY,ad,aZ,a0,a1,n,e,a2,s,a3,a4,a5,ae,a6 int32
var a7,a8,a9 int32
var t,af,ag,ba,ah,u,ai,aj,bb,ak,v,al,am,bc,an int64
_,_,_=aD,aF,aZ
c=m.G0
b=(c-576)& -64
m.G0=b
ao= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+60)=b+72
*_i32(a,uint32(b)+56)=b+152
*_i32(a,uint32(b)+52)=b+76
*_i32(a,uint32(b)+48)=b+156
ap=Fn11538(m,ao,8549570,b+48)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap== -1{goto b
}
at= *_i32(a,uint32(b)+76)
if at!=64{goto c
}
aw= *_i32(a,uint32(b)+72)
if aw!=32{goto d
}
F= *_i32(a,uint32(b)+156)
az= *_i32(a,uint32(b)+152)
aA=Fn36996(m,b+160,F,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto e
}
G=0
aF=Fn36905(m,b+192,G,G,64)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
H=b+192
w=b+288
f=b+544
aH= *_i32(a,uint32(f))
I=H- -64
J=b+264
o=b+160
t=32
x=aH
f:K=w+x
g=256-x
af=base.I64_extend_i32_u(g)
if uint64(t)<=uint64(af){goto g
}
if g!=0{goto h
}
i:aJ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aJ+g
ag= *_i64(a,uint32(I))
*_i64(a,uint32(I))=ag+128
ba= *_i64(a,uint32(J))
*_i64(a,uint32(J))=ba+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(ag)))
Fn36902(m,H,w)
a=m.M
N=128
base.MemoryCopy(m,w,b+416,N)
aK= *_i32(a,uint32(f))
O=aK-N
*_i32(a,uint32(f))=O
ah=t-af
if ah!=0{o=o+g
t=ah
x=O
goto f
}
j:aL=m.G0
h=aL-16
*_i32(a,uint32(h)+12)=b+160
d=0
k:aM= *_i32(a,uint32(h)+12)
p=0
*_u8(a,uint32(aM+d))=uint8(p)
aN= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aN+d+1))=uint8(p)
aO= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aO+d+2))=uint8(p)
aP= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aP+d+3))=uint8(p)
P=d+4
if 32!=P{d=P
goto k
}
Q=b+192
z=b+288
i=b+544
aQ= *_i32(a,uint32(i))
R=Q- -64
S=b+264
q=F+32
u=32
A=aQ
l:T=z+A
j=256-A
ai=base.I64_extend_i32_u(j)
if uint64(u)<=uint64(ai){goto m
}
if j!=0{goto n
}
o:aS= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aS+j
aj= *_i64(a,uint32(R))
*_i64(a,uint32(R))=aj+128
bb= *_i64(a,uint32(S))
*_i64(a,uint32(S))=bb+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aj)))
Fn36902(m,Q,z)
a=m.M
V=128
base.MemoryCopy(m,z,b+416,V)
aT= *_i32(a,uint32(i))
W=aT-V
*_i32(a,uint32(i))=W
ak=u-ai
if ak!=0{q=q+j
u=ak
A=W
goto l
}
p:X=b+192
aU= *_i32(a,uint32(b)+152)
C=b+288
k=b+544
aV= *_i32(a,uint32(k))
Y=X- -64
Z=b+264
r=aU
v=32
D=aV
q:aa=C+D
l=256-D
al=base.I64_extend_i32_u(l)
if uint64(v)<=uint64(al){goto r
}
if l!=0{goto s
}
t:aX= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aX+l
am= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=am+128
bc= *_i64(a,uint32(Z))
*_i64(a,uint32(Z))=bc+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(am)))
Fn36902(m,X,C)
a=m.M
ac=128
base.MemoryCopy(m,C,b+416,ac)
aY= *_i32(a,uint32(k))
ad=aY-ac
*_i32(a,uint32(k))=ad
an=v-al
if an!=0{r=r+l
v=an
D=ad
goto q
}
u:aZ=Fn36907(m,b+192,b+80,64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=m.G0
n=a1-16
*_i32(a,uint32(n)+12)=b+192
e=0
v:a2= *_i32(a,uint32(n)+12)
s=0
*_u8(a,uint32(a2+e))=uint8(s)
a3= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a3+e+1))=uint8(s)
a4= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a4+e+2))=uint8(s)
a5= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a5+e+3))=uint8(s)
ae=e+4
if 384!=ae{e=ae
goto v
}
a6=Fn13254(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a6
Fn11572(m,l1,b+80,32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn11572(m,l1,b+112,32)
a=m.M
a9=m.ExcPending
if a9==0{m.G0=c
return
}
a:return
b:ar= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
m.G0=c
return
c:au= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,au,1,8839464,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
m.G0=c
return
d:ax= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,ax,2,8838911,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
m.G0=c
return
e:aC= *(*int32)(unsafe.Add(a,_consts[45]))
aD=Fn11970(m,aC,8647430,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
m.G0=c
return
g:y=base.I32_wrap_i64(t)
if y!=0{goto w
}
x:L=b+544
aI= *_i32(a,uint32(L))
*_i32(a,uint32(L))=aI+y
goto j
w:base.MemoryCopy(m,K,o,y)
goto x
h:base.MemoryCopy(m,K,o,g)
goto i
m:B=base.I32_wrap_i64(u)
if B!=0{goto y
}
z:U=b+544
aR= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aR+B
goto p
y:base.MemoryCopy(m,T,q,B)
goto z
n:base.MemoryCopy(m,T,q,j)
goto o
r:E=base.I32_wrap_i64(v)
if E!=0{goto A
}
B:ab=b+544
aW= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aW+E
goto u
A:base.MemoryCopy(m,aa,r,E)
goto B
s:base.MemoryCopy(m,aa,r,l)
goto t
}
func Fn7946(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,F,az,aA int32
var aB,aC,aD,aE,G,aF,aG,H,w,f,aH,I,J,o,x,K int32
var g,y,L,aI,aJ,N,aK,O,aL,h,d,aM,p,aN,aO,aP int32
var P,Q,aQ,z,i,aR,R,S,q,A,T,j,B,U,aS,aT int32
var V,aU,W,X,C,k,aV,Y,Z,r,D,aa,l,E,ab,aW int32
var aX,ac,aY,ad,aZ,a0,a1,n,e,a2,s,a3,a4,a5,ae,a6 int32
var a7,a8,a9 int32
var t,af,ag,ba,ah,u,ai,aj,bb,ak,v,al,am,bc,an int64
_,_,_=aD,aF,aZ
c=m.G0
b=(c-576)& -64
m.G0=b
ao= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+60)=b+72
*_i32(a,uint32(b)+56)=b+152
*_i32(a,uint32(b)+52)=b+76
*_i32(a,uint32(b)+48)=b+156
ap=Fn11538(m,ao,8549570,b+48)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap== -1{goto b
}
at= *_i32(a,uint32(b)+76)
if at!=64{goto c
}
aw= *_i32(a,uint32(b)+72)
if aw!=32{goto d
}
F= *_i32(a,uint32(b)+156)
az= *_i32(a,uint32(b)+152)
aA=Fn36996(m,b+160,F,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto e
}
G=0
aF=Fn36905(m,b+192,G,G,64)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
H=b+192
w=b+288
f=b+544
aH= *_i32(a,uint32(f))
I=H- -64
J=b+264
o=b+160
t=32
x=aH
f:K=w+x
g=256-x
af=base.I64_extend_i32_u(g)
if uint64(t)<=uint64(af){goto g
}
if g!=0{goto h
}
i:aJ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aJ+g
ag= *_i64(a,uint32(I))
*_i64(a,uint32(I))=ag+128
ba= *_i64(a,uint32(J))
*_i64(a,uint32(J))=ba+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(ag)))
Fn36902(m,H,w)
a=m.M
N=128
base.MemoryCopy(m,w,b+416,N)
aK= *_i32(a,uint32(f))
O=aK-N
*_i32(a,uint32(f))=O
ah=t-af
if ah!=0{o=o+g
t=ah
x=O
goto f
}
j:aL=m.G0
h=aL-16
*_i32(a,uint32(h)+12)=b+160
d=0
k:aM= *_i32(a,uint32(h)+12)
p=0
*_u8(a,uint32(aM+d))=uint8(p)
aN= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aN+d+1))=uint8(p)
aO= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aO+d+2))=uint8(p)
aP= *_i32(a,uint32(h)+12)
*_u8(a,uint32(aP+d+3))=uint8(p)
P=d+4
if 32!=P{d=P
goto k
}
Q=b+192
aQ= *_i32(a,uint32(b)+152)
z=b+288
i=b+544
aR= *_i32(a,uint32(i))
R=Q- -64
S=b+264
q=aQ
u=32
A=aR
l:T=z+A
j=256-A
ai=base.I64_extend_i32_u(j)
if uint64(u)<=uint64(ai){goto m
}
if j!=0{goto n
}
o:aT= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aT+j
aj= *_i64(a,uint32(R))
*_i64(a,uint32(R))=aj+128
bb= *_i64(a,uint32(S))
*_i64(a,uint32(S))=bb+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aj)))
Fn36902(m,Q,z)
a=m.M
V=128
base.MemoryCopy(m,z,b+416,V)
aU= *_i32(a,uint32(i))
W=aU-V
*_i32(a,uint32(i))=W
ak=u-ai
if ak!=0{q=q+j
u=ak
A=W
goto l
}
p:X=b+192
C=b+288
k=b+544
aV= *_i32(a,uint32(k))
Y=X- -64
Z=b+264
r=F+32
v=32
D=aV
q:aa=C+D
l=256-D
al=base.I64_extend_i32_u(l)
if uint64(v)<=uint64(al){goto r
}
if l!=0{goto s
}
t:aX= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aX+l
am= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=am+128
bc= *_i64(a,uint32(Z))
*_i64(a,uint32(Z))=bc+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(am)))
Fn36902(m,X,C)
a=m.M
ac=128
base.MemoryCopy(m,C,b+416,ac)
aY= *_i32(a,uint32(k))
ad=aY-ac
*_i32(a,uint32(k))=ad
an=v-al
if an!=0{r=r+l
v=an
D=ad
goto q
}
u:aZ=Fn36907(m,b+192,b+80,64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=m.G0
n=a1-16
*_i32(a,uint32(n)+12)=b+192
e=0
v:a2= *_i32(a,uint32(n)+12)
s=0
*_u8(a,uint32(a2+e))=uint8(s)
a3= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a3+e+1))=uint8(s)
a4= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a4+e+2))=uint8(s)
a5= *_i32(a,uint32(n)+12)
*_u8(a,uint32(a5+e+3))=uint8(s)
ae=e+4
if 384!=ae{e=ae
goto v
}
a6=Fn13254(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a6
Fn11572(m,l1,b+112,32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn11572(m,l1,b+80,32)
a=m.M
a9=m.ExcPending
if a9==0{m.G0=c
return
}
a:return
b:ar= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
m.G0=c
return
c:au= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,au,1,8839464,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
m.G0=c
return
d:ax= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,ax,2,8838911,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
m.G0=c
return
e:aC= *(*int32)(unsafe.Add(a,_consts[45]))
aD=Fn11970(m,aC,8647430,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
m.G0=c
return
g:y=base.I32_wrap_i64(t)
if y!=0{goto w
}
x:L=b+544
aI= *_i32(a,uint32(L))
*_i32(a,uint32(L))=aI+y
goto j
w:base.MemoryCopy(m,K,o,y)
goto x
h:base.MemoryCopy(m,K,o,g)
goto i
m:B=base.I32_wrap_i64(u)
if B!=0{goto y
}
z:U=b+544
aS= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aS+B
goto p
y:base.MemoryCopy(m,T,q,B)
goto z
n:base.MemoryCopy(m,T,q,j)
goto o
r:E=base.I32_wrap_i64(v)
if E!=0{goto A
}
B:ab=b+544
aW= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aW+E
goto u
A:base.MemoryCopy(m,aa,r,E)
goto B
s:base.MemoryCopy(m,aa,r,l)
goto t
}
func Fn7978(m*base.Module,l0 int32,l1 int32){a:=m.M
var cK,cL,cM,c,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var ax,cZ,c0,c1,c2,c3,c4,ay,be,b,az,e,d,c5,c6,X int32
var c7,c8,bf,bg,c9,Y,G,Z,aA,bh,bi,da,aB,aa,aC,aD int32
var db,bj,ab,bk,aE,i,j,bl,bm,dc,dd,bn,bo,de,df,bp int32
var bq,H,dg,dh,br,I,ac,J,aF,ad,bs,bt,di,aG,ae,aH int32
var aI,dj,bu,af,bv,aJ,k,l,bw,dk,bx,by,dl,dm,bz,dn int32
var bA,bB,K,do,dp,bC,L,ag,N,aK,ah,bD,bE,dq,aL,ai int32
var aM,aN,dr,bF,aj,bG,aO,n,o,bH,ds,bI,bJ,dt,du,bK int32
var dv,bL,bM,O,dw,dx,bN,P,ak,Q,aP,al,bO,bP,dy,aQ int32
var am,aR,aS,dz,bQ,an,bR,aT,p,q,bS,dA,bT,bU,dB,dC int32
var bV,dD,bW,bX,aU,aV,bY,bZ,aW,r,ao,s,dE,dF,dG,b0 int32
var b1,b2,t,aX,u,ap,dH,dI,dJ,b3,b4,b5,v,aY,w,aq int32
var dK,dL,dM,b6,b7,b8,x,aZ,y,ar,dN,dO,dP,b9,ca,cb int32
var z,a0,A,as,dQ,dR,dS,cc,cd,ce,B,a1,C,at,dT,dU int32
var dV,cf,cg,ch,R,ci,S,cj,dW,ck,a2,au,cl,g,h,dX int32
var dY,f,a3,cm,D,av,a4,cn,co,cp,a5,cq,cr,cs,ct,T int32
var U,cu,cv,a6,a7,cw,dZ,a8,cx,cy,cz,a9,cA,E,F,cB int32
var d0,cC,cD,d1,d2,cE,d3,cF,cG,aw,ba,cH,bb,bc,cI,d4 int32
var bd,d5,d6,d7,V,W,d8,cJ,d9 int32
var ea,eb int64
_,_,_,_,_,_,_,_=dG,dJ,dM,dP,dS,dV,dW,d6
cK=m.G0
cL=m.G4
if cK-cL<65536{goto m
}
cM=m.G0
c=cM-128
m.G0=c
cN= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+112
*_i32(a,uint32(c)+8)=c+116
*_i32(a,uint32(c)+4)=c+120
*_i32(a,uint32(c))=c+124
cO=Fn11538(m,cN,8549570,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO== -1{goto n
}
cS= *_i32(a,uint32(c)+112)
if cS!=16{goto o
}
cV= *_i32(a,uint32(c)+120)
if cV!=48{goto p
}
cY= *_i32(a,uint32(c)+124)
ax=0
cZ=Fn37030(m,c+80,24,cY,48,ax,ax,ax)
a=m.M
if cZ!=0{goto q
}
c2= *_i32(a,uint32(c)+116)
c3= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[c3].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
ay=c+16
be= -64
b=c-be
az=0
e=m.G0
d=e+be
ea= *_i64(a,uint32(b))
eb=int64(*_u32(a,uint32(b+8)))
if ea|(eb^4294901760)!=0{goto r
}
c9=int32(*_u8(a,uint32(b+12)))
Y=c9
G=az
Z=d
aA=1
s:bh=10
bi=base.I32_div_u_s(Y,bh)
da=Y-bi*bh|48
*_u8(a,uint32(G+(e+-4)))=uint8(da)
aB=1
aa=G+aB
if 9<uint32(Y){Y=bi
G=aa
Z=Z+aB
aA=aA+aB
goto s
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto t
}
bk=aa
aE=d
u:if uint32(G)<3{H=aE
goto d
}
i=bk+d+56
j=aE
v:bl=3
bm=j+bl
dc=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bm))=uint8(dc)
dd=int32(*_u8(a,uint32(i+bl)))
*_u8(a,uint32(j))=uint8(dd)
bn=1
bo=2
de=int32(*_u8(a,uint32(i+bo)))
*_u8(a,uint32(j+bn))=uint8(de)
df=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bo))=uint8(df)
bp=4
bq=j+bp
if bm!=Z{i=i-bp
j=bq
goto v
}
H=bq
d:dg=46
*_u8(a,uint32(H))=uint8(dg)
dh=int32(*_u8(a,uint32(b+13)))
br=1
I=H+br
ac=dh
J=0
aF=br
ad=I
w:bs=10
bt=base.I32_div_u_s(ac,bs)
di=ac-bt*bs|48
*_u8(a,uint32(J+(e+-4)))=uint8(di)
aG=1
ae=J+aG
if 9<uint32(ac){ac=bt
J=ae
aF=aF+aG
ad=ad+aG
goto w
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto x
}
bv=ae
aJ=I
y:if uint32(J)<3{K=aJ
goto e
}
k=bv+d+56
l=aJ
z:bw=3
dk=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l))=uint8(dk)
bx=1
by=2
dl=int32(*_u8(a,uint32(k+by)))
*_u8(a,uint32(l+bx))=uint8(dl)
dm=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+by))=uint8(dm)
bz=l+bw
dn=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(bz))=uint8(dn)
bA=4
bB=l+bA
if bz!=ad{k=k-bA
l=bB
goto z
}
K=bB
e:do=46
*_u8(a,uint32(K))=uint8(do)
dp=int32(*_u8(a,uint32(b+14)))
bC=1
L=K+bC
ag=dp
N=0
aK=bC
ah=L
A:bD=10
bE=base.I32_div_u_s(ag,bD)
dq=ag-bE*bD|48
*_u8(a,uint32(N+(e+-4)))=uint8(dq)
aL=1
ai=N+aL
if 9<uint32(ag){ag=bE
N=ai
aK=aK+aL
ah=ah+aL
goto A
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto B
}
bG=ai
aO=L
C:if uint32(N)<3{O=aO
goto f
}
n=bG+d+56
o=aO
D:bH=3
ds=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o))=uint8(ds)
bI=1
bJ=2
dt=int32(*_u8(a,uint32(n+bJ)))
*_u8(a,uint32(o+bI))=uint8(dt)
du=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bJ))=uint8(du)
bK=o+bH
dv=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bK))=uint8(dv)
bL=4
bM=o+bL
if bK!=ah{n=n-bL
o=bM
goto D
}
O=bM
f:dw=46
*_u8(a,uint32(O))=uint8(dw)
dx=int32(*_u8(a,uint32(b+15)))
bN=1
P=O+bN
ak=dx
Q=0
aP=bN
al=P
E:bO=10
bP=base.I32_div_u_s(ak,bO)
dy=ak-bP*bO|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dy)
aQ=1
am=Q+aQ
if 9<uint32(ak){ak=bP
Q=am
aP=aP+aQ
al=al+aQ
goto E
}
if 2147483646<uint32(Q){aU=P
goto g
}
if(al-O)&3!=0{goto F
}
bR=am
aT=P
G:if uint32(Q)<3{aU=aT
goto g
}
p=bR+d+56
q=aT
H:bS=3
dA=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q))=uint8(dA)
bT=1
bU=2
dB=int32(*_u8(a,uint32(p+bU)))
*_u8(a,uint32(q+bT))=uint8(dB)
dC=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bU))=uint8(dC)
bV=q+bS
dD=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bV))=uint8(dD)
bW=4
bX=q+bW
if al!=bV{p=p-bW
q=bX
goto H
}
aU=bX
g:aV=aU-d
if uint32(aV)<46{goto I
}
bd=0
h:if bd==0{goto J
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cJ=W+20
if V!=0{goto K
}
L: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d9=0
*_u8(a,uint32(V+cJ))=uint8(d9)
b:m.G0=c+128
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cQ= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto b
o:cT= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,cT,2,8838336,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto b
p:cW= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,cW,1,8447991,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
q:c0= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,c0,1,8447991,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto b
i:if bc!=0{goto M
}
N:d4=0
*_u8(a,uint32(ay+cI))=uint8(d4)
bd=ay
goto h
I:bc=aV+1
cI=aV
goto i
j:dE=int32(*_u8(a,uint32(b+5)))
dF=int32(*_u8(a,uint32(b+4)))
if dE|dF!=0{goto O
}
if ao<0{goto P
}
b2=ao
Q:t=s
aX=aW
u=r+1
ap=b2
R:dH=int32(*_u8(a,uint32(b+7)))
dI=int32(*_u8(a,uint32(b+6)))
if dH|dI!=0{goto S
}
if ap<0{goto T
}
b5=ap
U:v=t
aY=aX
w=u+1
aq=b5
V:dK=int32(*_u8(a,uint32(b+9)))
dL=int32(*_u8(a,uint32(b+8)))
if dK|dL!=0{goto W
}
if aq<0{goto X
}
b8=aq
Y:x=v
aZ=aY
y=w+1
ar=b8
Z:dN=int32(*_u8(a,uint32(b+11)))
dO=int32(*_u8(a,uint32(b+10)))
if dN|dO!=0{goto aa
}
if ar<0{goto ab
}
cb=ar
ac:z=x
a0=aZ
A=y+1
as=cb
ad:dQ=int32(*_u8(a,uint32(b+13)))
dR=int32(*_u8(a,uint32(b+12)))
if dQ|dR!=0{goto ae
}
if as<0{goto af
}
ce=as
ag:B=z
a1=a0
C=A+1
at=ce
ah:dT=int32(*_u8(a,uint32(b+15)))
dU=int32(*_u8(a,uint32(b+14)))
if dT|dU!=0{goto ai
}
if at<0{goto aj
}
ch=at
ak:R=B
ci=a1
S=C+1
cj=ch
al:dW=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto am
}
ck=ci
an:if uint32(R)<uint32(S){goto ao
}
a2=R
ap:if uint32(a2)<2{goto aq
}
au=ck
ar:cl=au+a2
g=d
h=az
as:if au==h{goto at
}
if h==0{f=g
goto k
}
if base.B2i32(h==cl)&base.B2i32(0<=au)!=0{f=g
goto k
}
dY=58
*_u8(a,uint32(g))=uint8(dY)
f=g+1
k:a3=1
cm=b+h<<(uint(a3)%32)
D=int32(*_u8(a,uint32(cm)))
av=int32(*_u8(a,uint32(cm+a3)))
a4=av&15
if uint32(a4)<10{goto au
}
cn=a4+87
av: *_u8(a,uint32(d)+60)=uint8(cn)
if uint32(av|D<<8)<16{T=a3
U=f
goto c
}
co=int32(uint32(av)>>4)
if uint32(av)<160{goto aw
}
cp=co+87
ax: *_u8(a,uint32(d)+61)=uint8(cp)
if D==0{goto ay
}
a5=D&15
if uint32(a5)<10{goto az
}
cq=a5+87
aA: *_u8(a,uint32(d)+62)=uint8(cq)
if uint32(D)<16{goto aB
}
cr=4
cs=int32(uint32(D)>>(uint(cr)%32))
if uint32(D)<160{goto aC
}
ct=cs+87
aD: *_u8(a,uint32(d)+63)=uint8(ct)
T=cr
U=f+3
c:cu=U-f
cv=(cu+1)&3
if cv!=0{goto aE
}
a9=f
cA=T
aF:if uint32(cu)<3{aw=a9
ba=h
goto l
}
E=a9
F=cA+(e+ -8)
aG:cB=3
d0=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E))=uint8(d0)
cC=1
cD=2
d1=int32(*_u8(a,uint32(F+cD)))
*_u8(a,uint32(E+cC))=uint8(d1)
d2=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cD))=uint8(d2)
cE=E+cB
d3=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cE))=uint8(d3)
cF=4
cG=E+cF
if cE!=U{E=cG
F=F-cF
goto aG
}
aw=cG
ba=h
l:cH=ba+1
if cH<8{g=aw
h=cH
goto as
}
bb=aw-d
if uint32(bb)<46{bc=bb
cI=bb
goto i
}
bd=0
goto h
aH:if X!=0{goto aI
}
bY=2
aJ:bZ=0
aW= -1
r=bY
ao=base.B2i32(X!=bZ)
s=bZ
goto j
r:c5=int32(*_u8(a,uint32(b+1)))
c6=int32(*_u8(a,uint32(b)))
X=c5|c6
c7=int32(*_u8(a,uint32(b+3)))
c8=int32(*_u8(a,uint32(b+2)))
if c7|c8==0{goto aH
}
bf= -1
if X!=0{goto aK
}
bg=0
aL:aW=bg
r=az
ao=bf
s=base.B2i32(X==0)
goto j
aK:bg=bf
goto aL
t:aC=0
aD=e+ -5
aM:db=int32(*_u8(a,uint32(aa+aD)))
*_u8(a,uint32(aC+d))=uint8(db)
bj=1
ab=aC+bj
if aA&3!=ab{aC=ab
aD=aD-bj
goto aM
}
bk=aa-ab
aE=ab+d
goto u
x:aH=0
aI=e+ -5
aN:dj=int32(*_u8(a,uint32(ae+aI)))
*_u8(a,uint32(aH+I))=uint8(dj)
bu=1
af=aH+bu
if aF&3!=af{aH=af
aI=aI-bu
goto aN
}
bv=ae-af
aJ=af+I
goto y
B:aM=0
aN=e+ -5
aO:dr=int32(*_u8(a,uint32(ai+aN)))
*_u8(a,uint32(aM+L))=uint8(dr)
bF=1
aj=aM+bF
if aK&3!=aj{aM=aj
aN=aN-bF
goto aO
}
bG=ai-aj
aO=aj+L
goto C
F:aR=0
aS=e+ -5
aP:dz=int32(*_u8(a,uint32(am+aS)))
*_u8(a,uint32(aR+P))=uint8(dz)
bQ=1
an=aR+bQ
if aP&3!=an{aR=an
aS=aS-bQ
goto aP
}
bR=am-an
aT=an+P
goto G
aI:bY=1
goto aJ
O:dG=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aQ
}
b0=s
aR:if uint32(s)<uint32(r){goto aS
}
b1=aW
aT:t=b0
aX=b1
u=0
ap= -1
goto R
aQ:b0=r
goto aR
aS:b1=ao
goto aT
P:b2=2
goto Q
S:dJ=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aU
}
b3=t
aV:if uint32(t)<uint32(u){goto aW
}
b4=aX
aX:v=b3
aY=b4
w=0
aq= -1
goto V
aU:b3=u
goto aV
aW:b4=ap
goto aX
T:b5=3
goto U
W:dM=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aY
}
b6=v
aZ:if uint32(v)<uint32(w){goto a0
}
b7=aY
a1:x=b6
aZ=b7
y=0
ar= -1
goto Z
aY:b6=w
goto aZ
a0:b7=aq
goto a1
X:b8=4
goto Y
aa:dP=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a2
}
b9=x
a3:if uint32(x)<uint32(y){goto a4
}
ca=aZ
a5:z=b9
a0=ca
A=0
as= -1
goto ad
a2:b9=y
goto a3
a4:ca=ar
goto a5
ab:cb=5
goto ac
ae:dS=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a6
}
cc=z
a7:if uint32(z)<uint32(A){goto a8
}
cd=a0
a9:B=cc
a1=cd
C=0
at= -1
goto ah
a6:cc=A
goto a7
a8:cd=as
goto a9
af:ce=6
goto ag
ai:dV=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto ba
}
cf=B
bb:if uint32(B)<uint32(C){goto bc
}
cg=a1
bd:R=cf
ci=cg
S=0
cj= -1
goto al
ba:cf=C
goto bb
bc:cg=at
goto bd
aj:ch=7
goto ak
am:ck=cj
goto an
ao:a2=S
goto ap
aq:au= -1
goto ar
at:dX=14906
*_u16(a,uint32(g))=uint16(dX)
aw=g+2
ba=cl-1
goto l
au:cn=a4|48
goto av
aw:cp=co|48
goto ax
ay:T=2
U=f+1
goto c
az:cq=a5|48
goto aA
aB:T=3
U=f+2
goto c
aC:ct=cs|48
goto aD
aE:a6=f
a7=T
cw=cv
be:dZ=int32(*_u8(a,uint32(a7+(e+-5))))
*_u8(a,uint32(a6))=uint8(dZ)
a8=1
cx=a6+a8
cy=a7-a8
cz=cw-a8
if cz!=0{a6=cx
a7=cy
cw=cz
goto be
}
a9=cx
cA=cy
goto aF
M:base.MemoryCopy(m,ay,d,bc)
goto N
J:d5= *(*int32)(unsafe.Add(a,_consts[45]))
d6=Fn11970(m,d5,8647430,0)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto b
K:base.MemoryCopy(m,cJ,c+16,V)
goto L
}
func Fn7979(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,c,z,A int32
var B,C,D,E,F,G,H,I int64
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-176
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+160
*_i32(a,uint32(b)+8)=b+164
*_i32(a,uint32(b)+4)=b+168
*_i32(a,uint32(b))=b+172
h=Fn11538(m,g,8549570,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto d
}
l= *_i32(a,uint32(b)+160)
if l!=32{goto e
}
p= *_i32(a,uint32(b)+172)
q= *_i32(a,uint32(b)+168)
r=Fn37033(m,b+144,p,q)
a=m.M
if r!=0{goto f
}
Fn37028(m,b+128,16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+164)
w= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,b+96,b+144,b+128,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn37029(m,b+16,65,b+96,32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn11443(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=64
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
B= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+20)=B
C= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+28)=C
D= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+36)=D
E= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+44)=E
F= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+52)=F
G= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+60)=G
H= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c)+68)=H
I= *_i64(a,uint32(b)+72)
*_i64(a,uint32(c)+76)=I
*_i32(a,uint32(l1))=c
A=0
*_u8(a,uint32(c)+84)=uint8(A)
*_i32(a,uint32(l1)+8)=262
b:m.G0=b+176
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:n= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,n,2,8837842,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:s= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,s,1,8545462,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn7980(m*base.Module,l0 int32,l1 int32){a:=m.M
var cK,cL,cM,c,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var ax,cZ,c0,c1,c2,c3,c4,ay,be,b,az,e,d,c5,c6,X int32
var c7,c8,bf,bg,c9,Y,G,Z,aA,bh,bi,da,aB,aa,aC,aD int32
var db,bj,ab,bk,aE,i,j,bl,bm,dc,dd,bn,bo,de,df,bp int32
var bq,H,dg,dh,br,I,ac,J,aF,ad,bs,bt,di,aG,ae,aH int32
var aI,dj,bu,af,bv,aJ,k,l,bw,dk,bx,by,dl,dm,bz,dn int32
var bA,bB,K,do,dp,bC,L,ag,N,aK,ah,bD,bE,dq,aL,ai int32
var aM,aN,dr,bF,aj,bG,aO,n,o,bH,ds,bI,bJ,dt,du,bK int32
var dv,bL,bM,O,dw,dx,bN,P,ak,Q,aP,al,bO,bP,dy,aQ int32
var am,aR,aS,dz,bQ,an,bR,aT,p,q,bS,dA,bT,bU,dB,dC int32
var bV,dD,bW,bX,aU,aV,bY,bZ,aW,r,ao,s,dE,dF,dG,b0 int32
var b1,b2,t,aX,u,ap,dH,dI,dJ,b3,b4,b5,v,aY,w,aq int32
var dK,dL,dM,b6,b7,b8,x,aZ,y,ar,dN,dO,dP,b9,ca,cb int32
var z,a0,A,as,dQ,dR,dS,cc,cd,ce,B,a1,C,at,dT,dU int32
var dV,cf,cg,ch,R,ci,S,cj,dW,ck,a2,au,cl,g,h,dX int32
var dY,f,a3,cm,D,av,a4,cn,co,cp,a5,cq,cr,cs,ct,T int32
var U,cu,cv,a6,a7,cw,dZ,a8,cx,cy,cz,a9,cA,E,F,cB int32
var d0,cC,cD,d1,d2,cE,d3,cF,cG,aw,ba,cH,bb,bc,cI,d4 int32
var bd,d5,d6,d7,V,W,d8,cJ,d9 int32
var ea,eb int64
_,_,_,_,_,_,_,_=dG,dJ,dM,dP,dS,dV,dW,d6
cK=m.G0
cL=m.G4
if cK-cL<65536{goto m
}
cM=m.G0
c=cM-128
m.G0=c
cN= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+112
*_i32(a,uint32(c)+8)=c+116
*_i32(a,uint32(c)+4)=c+120
*_i32(a,uint32(c))=c+124
cO=Fn11538(m,cN,8549570,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO== -1{goto n
}
cS= *_i32(a,uint32(c)+112)
if cS!=32{goto o
}
cV= *_i32(a,uint32(c)+120)
if cV!=64{goto p
}
cY= *_i32(a,uint32(c)+124)
ax=0
cZ=Fn37030(m,c+80,32,cY,64,ax,ax,ax)
a=m.M
if cZ!=0{goto q
}
c2= *_i32(a,uint32(c)+116)
c3= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[c3].(func(*base.Module,int32,int32,int32))(m,c- -64,c+80,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
ay=c+16
be= -64
b=c-be
az=0
e=m.G0
d=e+be
ea= *_i64(a,uint32(b))
eb=int64(*_u32(a,uint32(b+8)))
if ea|(eb^4294901760)!=0{goto r
}
c9=int32(*_u8(a,uint32(b+12)))
Y=c9
G=az
Z=d
aA=1
s:bh=10
bi=base.I32_div_u_s(Y,bh)
da=Y-bi*bh|48
*_u8(a,uint32(G+(e+-4)))=uint8(da)
aB=1
aa=G+aB
if 9<uint32(Y){Y=bi
G=aa
Z=Z+aB
aA=aA+aB
goto s
}
if 2147483646<uint32(G){H=d
goto d
}
if(Z+1)&3!=0{goto t
}
bk=aa
aE=d
u:if uint32(G)<3{H=aE
goto d
}
i=bk+d+56
j=aE
v:bl=3
bm=j+bl
dc=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(bm))=uint8(dc)
dd=int32(*_u8(a,uint32(i+bl)))
*_u8(a,uint32(j))=uint8(dd)
bn=1
bo=2
de=int32(*_u8(a,uint32(i+bo)))
*_u8(a,uint32(j+bn))=uint8(de)
df=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(j+bo))=uint8(df)
bp=4
bq=j+bp
if bm!=Z{i=i-bp
j=bq
goto v
}
H=bq
d:dg=46
*_u8(a,uint32(H))=uint8(dg)
dh=int32(*_u8(a,uint32(b+13)))
br=1
I=H+br
ac=dh
J=0
aF=br
ad=I
w:bs=10
bt=base.I32_div_u_s(ac,bs)
di=ac-bt*bs|48
*_u8(a,uint32(J+(e+-4)))=uint8(di)
aG=1
ae=J+aG
if 9<uint32(ac){ac=bt
J=ae
aF=aF+aG
ad=ad+aG
goto w
}
if 2147483646<uint32(J){K=I
goto e
}
if(ad-H)&3!=0{goto x
}
bv=ae
aJ=I
y:if uint32(J)<3{K=aJ
goto e
}
k=bv+d+56
l=aJ
z:bw=3
dk=int32(*_u8(a,uint32(k+bw)))
*_u8(a,uint32(l))=uint8(dk)
bx=1
by=2
dl=int32(*_u8(a,uint32(k+by)))
*_u8(a,uint32(l+bx))=uint8(dl)
dm=int32(*_u8(a,uint32(k+bx)))
*_u8(a,uint32(l+by))=uint8(dm)
bz=l+bw
dn=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(bz))=uint8(dn)
bA=4
bB=l+bA
if bz!=ad{k=k-bA
l=bB
goto z
}
K=bB
e:do=46
*_u8(a,uint32(K))=uint8(do)
dp=int32(*_u8(a,uint32(b+14)))
bC=1
L=K+bC
ag=dp
N=0
aK=bC
ah=L
A:bD=10
bE=base.I32_div_u_s(ag,bD)
dq=ag-bE*bD|48
*_u8(a,uint32(N+(e+-4)))=uint8(dq)
aL=1
ai=N+aL
if 9<uint32(ag){ag=bE
N=ai
aK=aK+aL
ah=ah+aL
goto A
}
if 2147483646<uint32(N){O=L
goto f
}
if(ah-K)&3!=0{goto B
}
bG=ai
aO=L
C:if uint32(N)<3{O=aO
goto f
}
n=bG+d+56
o=aO
D:bH=3
ds=int32(*_u8(a,uint32(n+bH)))
*_u8(a,uint32(o))=uint8(ds)
bI=1
bJ=2
dt=int32(*_u8(a,uint32(n+bJ)))
*_u8(a,uint32(o+bI))=uint8(dt)
du=int32(*_u8(a,uint32(n+bI)))
*_u8(a,uint32(o+bJ))=uint8(du)
bK=o+bH
dv=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(bK))=uint8(dv)
bL=4
bM=o+bL
if bK!=ah{n=n-bL
o=bM
goto D
}
O=bM
f:dw=46
*_u8(a,uint32(O))=uint8(dw)
dx=int32(*_u8(a,uint32(b+15)))
bN=1
P=O+bN
ak=dx
Q=0
aP=bN
al=P
E:bO=10
bP=base.I32_div_u_s(ak,bO)
dy=ak-bP*bO|48
*_u8(a,uint32(Q+(e+-4)))=uint8(dy)
aQ=1
am=Q+aQ
if 9<uint32(ak){ak=bP
Q=am
aP=aP+aQ
al=al+aQ
goto E
}
if 2147483646<uint32(Q){aU=P
goto g
}
if(al-O)&3!=0{goto F
}
bR=am
aT=P
G:if uint32(Q)<3{aU=aT
goto g
}
p=bR+d+56
q=aT
H:bS=3
dA=int32(*_u8(a,uint32(p+bS)))
*_u8(a,uint32(q))=uint8(dA)
bT=1
bU=2
dB=int32(*_u8(a,uint32(p+bU)))
*_u8(a,uint32(q+bT))=uint8(dB)
dC=int32(*_u8(a,uint32(p+bT)))
*_u8(a,uint32(q+bU))=uint8(dC)
bV=q+bS
dD=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(bV))=uint8(dD)
bW=4
bX=q+bW
if al!=bV{p=p-bW
q=bX
goto H
}
aU=bX
g:aV=aU-d
if uint32(aV)<46{goto I
}
bd=0
h:if bd==0{goto J
}
V=Fn37997(m,c+16)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
cJ=W+20
if V!=0{goto K
}
L: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
d9=0
*_u8(a,uint32(V+cJ))=uint8(d9)
b:m.G0=c+128
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:cQ= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto b
o:cT= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,cT,2,8837842,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto b
p:cW= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,cW,1,8447991,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
q:c0= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,c0,1,8447991,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto b
i:if bc!=0{goto M
}
N:d4=0
*_u8(a,uint32(ay+cI))=uint8(d4)
bd=ay
goto h
I:bc=aV+1
cI=aV
goto i
j:dE=int32(*_u8(a,uint32(b+5)))
dF=int32(*_u8(a,uint32(b+4)))
if dE|dF!=0{goto O
}
if ao<0{goto P
}
b2=ao
Q:t=s
aX=aW
u=r+1
ap=b2
R:dH=int32(*_u8(a,uint32(b+7)))
dI=int32(*_u8(a,uint32(b+6)))
if dH|dI!=0{goto S
}
if ap<0{goto T
}
b5=ap
U:v=t
aY=aX
w=u+1
aq=b5
V:dK=int32(*_u8(a,uint32(b+9)))
dL=int32(*_u8(a,uint32(b+8)))
if dK|dL!=0{goto W
}
if aq<0{goto X
}
b8=aq
Y:x=v
aZ=aY
y=w+1
ar=b8
Z:dN=int32(*_u8(a,uint32(b+11)))
dO=int32(*_u8(a,uint32(b+10)))
if dN|dO!=0{goto aa
}
if ar<0{goto ab
}
cb=ar
ac:z=x
a0=aZ
A=y+1
as=cb
ad:dQ=int32(*_u8(a,uint32(b+13)))
dR=int32(*_u8(a,uint32(b+12)))
if dQ|dR!=0{goto ae
}
if as<0{goto af
}
ce=as
ag:B=z
a1=a0
C=A+1
at=ce
ah:dT=int32(*_u8(a,uint32(b+15)))
dU=int32(*_u8(a,uint32(b+14)))
if dT|dU!=0{goto ai
}
if at<0{goto aj
}
ch=at
ak:R=B
ci=a1
S=C+1
cj=ch
al:dW=base.B2i32(uint32(R)<uint32(S))
if uint32(R)<uint32(S){goto am
}
ck=ci
an:if uint32(R)<uint32(S){goto ao
}
a2=R
ap:if uint32(a2)<2{goto aq
}
au=ck
ar:cl=au+a2
g=d
h=az
as:if au==h{goto at
}
if h==0{f=g
goto k
}
if base.B2i32(h==cl)&base.B2i32(0<=au)!=0{f=g
goto k
}
dY=58
*_u8(a,uint32(g))=uint8(dY)
f=g+1
k:a3=1
cm=b+h<<(uint(a3)%32)
D=int32(*_u8(a,uint32(cm)))
av=int32(*_u8(a,uint32(cm+a3)))
a4=av&15
if uint32(a4)<10{goto au
}
cn=a4+87
av: *_u8(a,uint32(d)+60)=uint8(cn)
if uint32(av|D<<8)<16{T=a3
U=f
goto c
}
co=int32(uint32(av)>>4)
if uint32(av)<160{goto aw
}
cp=co+87
ax: *_u8(a,uint32(d)+61)=uint8(cp)
if D==0{goto ay
}
a5=D&15
if uint32(a5)<10{goto az
}
cq=a5+87
aA: *_u8(a,uint32(d)+62)=uint8(cq)
if uint32(D)<16{goto aB
}
cr=4
cs=int32(uint32(D)>>(uint(cr)%32))
if uint32(D)<160{goto aC
}
ct=cs+87
aD: *_u8(a,uint32(d)+63)=uint8(ct)
T=cr
U=f+3
c:cu=U-f
cv=(cu+1)&3
if cv!=0{goto aE
}
a9=f
cA=T
aF:if uint32(cu)<3{aw=a9
ba=h
goto l
}
E=a9
F=cA+(e+ -8)
aG:cB=3
d0=int32(*_u8(a,uint32(F+cB)))
*_u8(a,uint32(E))=uint8(d0)
cC=1
cD=2
d1=int32(*_u8(a,uint32(F+cD)))
*_u8(a,uint32(E+cC))=uint8(d1)
d2=int32(*_u8(a,uint32(F+cC)))
*_u8(a,uint32(E+cD))=uint8(d2)
cE=E+cB
d3=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(cE))=uint8(d3)
cF=4
cG=E+cF
if cE!=U{E=cG
F=F-cF
goto aG
}
aw=cG
ba=h
l:cH=ba+1
if cH<8{g=aw
h=cH
goto as
}
bb=aw-d
if uint32(bb)<46{bc=bb
cI=bb
goto i
}
bd=0
goto h
aH:if X!=0{goto aI
}
bY=2
aJ:bZ=0
aW= -1
r=bY
ao=base.B2i32(X!=bZ)
s=bZ
goto j
r:c5=int32(*_u8(a,uint32(b+1)))
c6=int32(*_u8(a,uint32(b)))
X=c5|c6
c7=int32(*_u8(a,uint32(b+3)))
c8=int32(*_u8(a,uint32(b+2)))
if c7|c8==0{goto aH
}
bf= -1
if X!=0{goto aK
}
bg=0
aL:aW=bg
r=az
ao=bf
s=base.B2i32(X==0)
goto j
aK:bg=bf
goto aL
t:aC=0
aD=e+ -5
aM:db=int32(*_u8(a,uint32(aa+aD)))
*_u8(a,uint32(aC+d))=uint8(db)
bj=1
ab=aC+bj
if aA&3!=ab{aC=ab
aD=aD-bj
goto aM
}
bk=aa-ab
aE=ab+d
goto u
x:aH=0
aI=e+ -5
aN:dj=int32(*_u8(a,uint32(ae+aI)))
*_u8(a,uint32(aH+I))=uint8(dj)
bu=1
af=aH+bu
if aF&3!=af{aH=af
aI=aI-bu
goto aN
}
bv=ae-af
aJ=af+I
goto y
B:aM=0
aN=e+ -5
aO:dr=int32(*_u8(a,uint32(ai+aN)))
*_u8(a,uint32(aM+L))=uint8(dr)
bF=1
aj=aM+bF
if aK&3!=aj{aM=aj
aN=aN-bF
goto aO
}
bG=ai-aj
aO=aj+L
goto C
F:aR=0
aS=e+ -5
aP:dz=int32(*_u8(a,uint32(am+aS)))
*_u8(a,uint32(aR+P))=uint8(dz)
bQ=1
an=aR+bQ
if aP&3!=an{aR=an
aS=aS-bQ
goto aP
}
bR=am-an
aT=an+P
goto G
aI:bY=1
goto aJ
O:dG=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto aQ
}
b0=s
aR:if uint32(s)<uint32(r){goto aS
}
b1=aW
aT:t=b0
aX=b1
u=0
ap= -1
goto R
aQ:b0=r
goto aR
aS:b1=ao
goto aT
P:b2=2
goto Q
S:dJ=base.B2i32(uint32(t)<uint32(u))
if uint32(t)<uint32(u){goto aU
}
b3=t
aV:if uint32(t)<uint32(u){goto aW
}
b4=aX
aX:v=b3
aY=b4
w=0
aq= -1
goto V
aU:b3=u
goto aV
aW:b4=ap
goto aX
T:b5=3
goto U
W:dM=base.B2i32(uint32(v)<uint32(w))
if uint32(v)<uint32(w){goto aY
}
b6=v
aZ:if uint32(v)<uint32(w){goto a0
}
b7=aY
a1:x=b6
aZ=b7
y=0
ar= -1
goto Z
aY:b6=w
goto aZ
a0:b7=aq
goto a1
X:b8=4
goto Y
aa:dP=base.B2i32(uint32(x)<uint32(y))
if uint32(x)<uint32(y){goto a2
}
b9=x
a3:if uint32(x)<uint32(y){goto a4
}
ca=aZ
a5:z=b9
a0=ca
A=0
as= -1
goto ad
a2:b9=y
goto a3
a4:ca=ar
goto a5
ab:cb=5
goto ac
ae:dS=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto a6
}
cc=z
a7:if uint32(z)<uint32(A){goto a8
}
cd=a0
a9:B=cc
a1=cd
C=0
at= -1
goto ah
a6:cc=A
goto a7
a8:cd=as
goto a9
af:ce=6
goto ag
ai:dV=base.B2i32(uint32(B)<uint32(C))
if uint32(B)<uint32(C){goto ba
}
cf=B
bb:if uint32(B)<uint32(C){goto bc
}
cg=a1
bd:R=cf
ci=cg
S=0
cj= -1
goto al
ba:cf=C
goto bb
bc:cg=at
goto bd
aj:ch=7
goto ak
am:ck=cj
goto an
ao:a2=S
goto ap
aq:au= -1
goto ar
at:dX=14906
*_u16(a,uint32(g))=uint16(dX)
aw=g+2
ba=cl-1
goto l
au:cn=a4|48
goto av
aw:cp=co|48
goto ax
ay:T=2
U=f+1
goto c
az:cq=a5|48
goto aA
aB:T=3
U=f+2
goto c
aC:ct=cs|48
goto aD
aE:a6=f
a7=T
cw=cv
be:dZ=int32(*_u8(a,uint32(a7+(e+-5))))
*_u8(a,uint32(a6))=uint8(dZ)
a8=1
cx=a6+a8
cy=a7-a8
cz=cw-a8
if cz!=0{a6=cx
a7=cy
cw=cz
goto be
}
a9=cx
cA=cy
goto aF
M:base.MemoryCopy(m,ay,d,bc)
goto N
J:d5= *(*int32)(unsafe.Add(a,_consts[45]))
d6=Fn11970(m,d5,8647430,0)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto b
K:base.MemoryCopy(m,cJ,c+16,V)
goto L
}
func Fn8044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,b,g,r,h,s,t,u,v,i,w,x,j,y,e,z int32
var A,B,k,C,D,E,F,G,H,I,J,K,L,N,f,O int32
var l,P,c,Q,R,n,S,o,T,U,V,d,W,X,p,Y int32
var Z,aa int32
var ab int64
_,_,_,_=t,D,T,Z
q=m.G0
b=q-32
m.G0=b
if l0==0{goto c
}
g=l1-20
r= *_i32(a,uint32(g))
if r==0{goto c
}
if l2==0{goto d
}
h=l2
e:s= *_i32(a,uint32(l1)+16)
t=Fn13433(m,l1,s,g,8516144,9,0,2,h,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=b+32
return
c:v=int32(*_u8(a,uint32(l1-28)))
if v!=0{goto f
}
x=int32(*_u8(a,uint32(l3)+9))
if x!=0{goto g
}
h:e=l1-56
if l2!=0{goto i
}
j:A=Fn8039(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
k= *_i32(a,uint32(A))
C= *_i32(a,uint32(l1-40))
if k==C{goto a
}
D=Fn13301(m,k,l3)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
d: *_i32(a,uint32(b)+16)=1
h=b+8
goto e
b:return
f:i=0
Fn13876(m,i,9035621,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
g:j= *_i32(a,uint32(l3))
y= *_i32(a,uint32(j))
*_i32(a,uint32(j))=y+1
goto h
k:F=Fn8040(m,b+8,e,l2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F== -1{goto l
}
L=Fn8039(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(L))
O= *_i32(a,uint32(l1-40))
if f==O{goto m
}
o= *_i32(a,uint32(b)+8)
if o!=0{goto n
}
ab= *_i64(a,uint32(b)+16)
Z=Fn13303(m,f,ab,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
i:z=int32(*_u8(a,uint32(l2)+8))
if z!=1{goto k
}
goto j
l:H= *_i32(a,uint32(l1)+16)
I= *_i32(a,uint32(H)+4)
Fn13877(m,I,l2,1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
Fn13803(m,l3)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto a
m:l=b+8
P=int32(*_u8(a,uint32(l)+16))
if P!=1{goto a
}
c= *_i32(a,uint32(l))
Q=int32(*_u8(a,uint32(c)+4))
if Q&64!=0{goto a
}
R= *_i32(a,uint32(c))
n=R-1
*_i32(a,uint32(c))=n
if n!=0{goto a
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
n:T=Fn13287(m,f,o,l3)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V=int32(*_u8(a,uint32(b)+24))
if V!=1{goto a
}
d= *_i32(a,uint32(b)+8)
W=int32(*_u8(a,uint32(d)+4))
if W&64!=0{goto a
}
X= *_i32(a,uint32(d))
p=X-1
*_i32(a,uint32(d))=p
if p!=0{goto a
}
Fn11415(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
goto a
}
func Fn8109(m*base.Module,l0 int32,l1 int64){a:=m.M
var c,b,o,p,q,r,s,t,g,u,v,w,f,x,h,y int32
var i,z,j,d,A,B,C,k,D,E,e,l,F,n,G,H int32
var I,J,K int64
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=l1&8190
if base.I32_wrap_i64(l1&1)!=0{goto e
}
*_i64(a,uint32(b)+48)=l1|16
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=c+ -4
s=Fn11538(m,r,9240643,c+-48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=s
f:if g== -1{goto c
}
u= *_i32(a,uint32(b)+60)
v= *_i32(a,uint32(u)+16)
if v==0{goto g
}
f= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(f-4160))
if x!=0{goto h
}
i=f-4168
I= *_i64(a,uint32(b)+48)
*_i64(a,uint32(f-4144))=I
z= *(*int32)(unsafe.Add(a,_consts[49]))
j=c+ -24
if j!=0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[50]))=z
*(*int32)(unsafe.Add(a,_consts[51]))=1
d= *_i32(a,uint32(b)+60)
if l1&2==0{goto d
}
A= *_i32(a,uint32(d)+16)
if 7<=uint32(A){goto k
}
l: *_i32(a,uint32(b))=d
k=Fn13852(m,0,9199123,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+60)=k
Fn8110(m,i,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(e)+4)
if l&64!=0{goto b
}
F= *_i32(a,uint32(e))
n=F-1
*_i32(a,uint32(e))=n
if n!=0{goto b
}
if l&128!=0{goto m
}
Fn11415(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:K= *_i64(a,uint32(c+-24))
*(*int64)(unsafe.Add(a,_consts[50]))=base.I64_rotl(K,int64(32))
c:m.G0=b- -64
return
e:o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=c+ -16
*_i32(a,uint32(b)+32)=c+ -4
p=Fn11538(m,o,8784385,c+-32)
a=m.M
q=m.ExcPending
if q==0{g=p
goto f
}
a:return
g:Fn11516(m,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
h:h=0
Fn13876(m,h,9022443,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
i:J= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(j))=base.I64_rotl(J,int64(32))
goto j
d:Fn8110(m,i,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
k:B= *_i32(a,uint32(d)+20)
C= *_i32(a,uint32(d+23))
if B^1651469415|(C^791624290)==0{goto d
}
goto l
m:Fn38023(m,e)
a=m.M
goto b
}
func Fn8552(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,s,I,h,J,i,K,L,t,j,N,k,u,O,l int32
var P,n,Q,R,v,o,S,p,T,U,w,x,y,z int32
var q,d,A,B,e,C,D,r,f,E,F,g,G,H int64
c=m.G0
b=c+ -64
m.G0=b
s= *_i32(a,uint32(l0)+24)
if s!=0{k=s+20
}else{q= *_i64(a,uint32(l0)+16)
if q<0{I=0
*_u8(a,uint32(b)+52)=uint8(I)
d=0-q
h=c+ -13
for{A=10
B=base.I64_div_u_s(d,A)
J=base.I32_wrap_i64(d-B*A)|48
*_u8(a,uint32(h))=uint8(J)
i=h-1
if 9<uint64(d){d=B
h=i
continue
}
break
break
}
K=45
*_u8(a,uint32(i))=uint8(K)
k=i
}else{L=0
*_u8(a,uint32(b)+52)=uint8(L)
e=q
t=c+ -12
for{j=t-1
C=10
D=base.I64_div_u_s(e,C)
N=base.I32_wrap_i64(e-D*C)|48
*_u8(a,uint32(j))=uint8(N)
if 9<uint64(e){e=D
t=j
continue
}
break
break
}
k=j
}
}
u= *_i32(a,uint32(l1)+24)
if u!=0{p=u+20
}else{r= *_i64(a,uint32(l1)+16)
if r<0{O=0
*_u8(a,uint32(b)+20)=uint8(O)
f=0-r
l=c+ -45
for{E=10
F=base.I64_div_u_s(f,E)
P=base.I32_wrap_i64(f-F*E)|48
*_u8(a,uint32(l))=uint8(P)
n=l-1
if 9<uint64(f){f=F
l=n
continue
}
break
break
}
Q=45
*_u8(a,uint32(n))=uint8(Q)
p=n
}else{R=0
*_u8(a,uint32(b)+20)=uint8(R)
g=r
v=c+ -44
for{o=v-1
G=10
H=base.I64_div_u_s(g,G)
S=base.I32_wrap_i64(g-H*G)|48
*_u8(a,uint32(o))=uint8(S)
if 9<uint64(g){g=H
v=o
continue
}
break
break
}
p=o
}
}
T=Fn14222(m,k,p)
a=m.M
U=m.ExcPending
if U!=0{return 0
}
m.G0=b- -64
w=0-T
if w!=0{z=w
}else{x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l1)+12)
z=base.B2i32(uint32(y)<uint32(x))-base.B2i32(uint32(x)<uint32(y))
}
return z
}
func Fn8577(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,n,o,p,q,e,C,D,E,d,f,F,r,G,g,H int32
var h,I int32
var i,s,t,J,j,u,K,L,N,O int64
var b,v,k,w,x,c,y,l,z,A,P float64
B=int32(*_u8(a,uint32(l1)+8))
switch B-4{case 0:goto c
case 1:goto d
default:}
a:D=Fn13685(m,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
if D<0{goto f
}
d=l2
g:f= *_i32(a,uint32(d))
F= *_i32(a,uint32(d)+4)
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=F
*_i32(a,uint32(l0))=f
if r&65280!=0{goto h
}
i:return
b:P= *_f64(a,uint32(l2))
if base.F64_lt(A,P)!=0{goto j
}
h=l2
k:O= *_i64(a,uint32(h))
I= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+8)=I
*_i64(a,uint32(l0))=O
return
l:L= *_i64(a,uint32(l2))
if i<L{goto m
}
g=l2
n:N= *_i64(a,uint32(g))
H= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+8)=H
*_i64(a,uint32(l0))=N
return
d:x= *_f64(a,uint32(l1))
p=int32(*_u8(a,uint32(l2)+8))
if p==5{A=x
goto b
}
if p!=4{goto a
}
t= *_i64(a,uint32(l2))
c=base.F64_convert_i64_s(t)
q=0
if base.B2i32(base.F64_ge(c,float64(9.223372036854776e+18))==q)&base.F64_ge(c,float64(-9.223372036854776e+18))==q{goto o
}
j=t
u=base.I64_trunc_sat_f64_s(c)
p:if j!=u{goto a
}
if base.F64_lt(x,base.F64_convert_i64_s(j))!=0{goto q
}
e=l2
r:K= *_i64(a,uint32(e))
C= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+8)=C
*_i64(a,uint32(l0))=K
return
c:i= *_i64(a,uint32(l1))
n=int32(*_u8(a,uint32(l2)+8))
if n==4{goto l
}
if n!=5{goto a
}
b=base.F64_convert_i64_s(i)
o=0
if base.B2i32(base.F64_ge(b,float64(9.223372036854776e+18))==o)&base.F64_ge(b,float64(-9.223372036854776e+18))==o{goto s
}
s=base.I64_trunc_sat_f64_s(b)
t:if s!=i{goto a
}
A=b
goto b
s:v=float64(1.8446744073709552e+19)
k=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),v)),b)
if base.F64_lt(k,float64(0))!=0{goto u
}
w=k
v:s=base.I64_trunc_sat_f64_u(w)
goto t
u:w=base.F64_add(k,v)
goto v
o:y=float64(1.8446744073709552e+19)
l=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),y)),c)
if base.F64_lt(l,float64(0))!=0{goto w
}
z=l
x:J= *_i64(a,uint32(l2))
j=J
u=base.I64_trunc_sat_f64_u(z)
goto p
w:z=base.F64_add(l,y)
goto x
q:e=l1
goto r
e:return
f:d=l1
goto g
h:G= *_i32(a,uint32(f))
*_i32(a,uint32(f))=G+1
goto i
m:g=l1
goto n
j:h=l1
goto k
}
func Fn8579(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,n,o,p,q,e,C,D,E,d,f,F,r,G,g,H int32
var h,I int32
var i,s,t,J,j,u,K,L,N,O int64
var b,v,k,w,x,c,y,l,z,A,P float64
B=int32(*_u8(a,uint32(l1)+8))
switch B-4{case 0:goto c
case 1:goto d
default:}
a:D=Fn13685(m,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
if D<0{goto f
}
d=l1
g:f= *_i32(a,uint32(d))
F= *_i32(a,uint32(d)+4)
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=F
*_i32(a,uint32(l0))=f
if r&65280!=0{goto h
}
i:return
b:P= *_f64(a,uint32(l2))
if base.F64_ge(A,P)!=0{goto j
}
h=l2
k:O= *_i64(a,uint32(h))
I= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+8)=I
*_i64(a,uint32(l0))=O
return
l:L= *_i64(a,uint32(l2))
if i<L{goto m
}
g=l1
n:N= *_i64(a,uint32(g))
H= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+8)=H
*_i64(a,uint32(l0))=N
return
d:x= *_f64(a,uint32(l1))
p=int32(*_u8(a,uint32(l2)+8))
if p==5{A=x
goto b
}
if p!=4{goto a
}
t= *_i64(a,uint32(l2))
c=base.F64_convert_i64_s(t)
q=0
if base.B2i32(base.F64_ge(c,float64(9.223372036854776e+18))==q)&base.F64_ge(c,float64(-9.223372036854776e+18))==q{goto o
}
j=t
u=base.I64_trunc_sat_f64_s(c)
p:if j!=u{goto a
}
if base.F64_ge(x,base.F64_convert_i64_s(j))!=0{goto q
}
e=l2
r:K= *_i64(a,uint32(e))
C= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+8)=C
*_i64(a,uint32(l0))=K
return
c:i= *_i64(a,uint32(l1))
n=int32(*_u8(a,uint32(l2)+8))
if n==4{goto l
}
if n!=5{goto a
}
b=base.F64_convert_i64_s(i)
o=0
if base.B2i32(base.F64_ge(b,float64(9.223372036854776e+18))==o)&base.F64_ge(b,float64(-9.223372036854776e+18))==o{goto s
}
s=base.I64_trunc_sat_f64_s(b)
t:if s!=i{goto a
}
A=b
goto b
s:v=float64(1.8446744073709552e+19)
k=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),v)),b)
if base.F64_lt(k,float64(0))!=0{goto u
}
w=k
v:s=base.I64_trunc_sat_f64_u(w)
goto t
u:w=base.F64_add(k,v)
goto v
o:y=float64(1.8446744073709552e+19)
l=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),y)),c)
if base.F64_lt(l,float64(0))!=0{goto w
}
z=l
x:J= *_i64(a,uint32(l2))
j=J
u=base.I64_trunc_sat_f64_u(z)
goto p
w:z=base.F64_add(l,y)
goto x
q:e=l1
goto r
e:return
f:d=l2
goto g
h:G= *_i32(a,uint32(f))
*_i32(a,uint32(f))=G+1
goto i
m:g=l2
goto n
j:h=l1
goto k
}
func Fn8778(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,g,h,i,B,j,k,l,C,e,D,E,F,G,n int32
var o,p,q,r,s,t,u,H,v,w,I,x,J,K,f,L int32
var N,O,P,c,d,Q,y,R,z int32
A=m.G0
b=A-4112
m.G0=b
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto f
}
if g==0{goto b
}
k=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l!=9{goto g
}
C= *(*int32)(unsafe.Add(a,_consts[52]))
e= *_i32(a,uint32(k))
D= *_i32(a,uint32(e)+16)
if C==D{goto d
}
E= *(*int32)(unsafe.Add(a,_consts[53]))
F= *_i32(a,uint32(e)+16)
if E==F{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h:n=1
o= *(*int32)(unsafe.Add(a,_consts[32]))
if o!=0{goto i
}
p=9
j:if o!=0{goto k
}
q=15
l:r=p
s=n
t=k
u=q
m:Fn11503(m,r,s,0,u,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:m.G0=b+4112
return
e:L=int32(*_u8(a,uint32(f)+100))
if L&64==0{goto n
}
O=Fn11240(m,f,b+15)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto o
}
z=2
p: *_i32(a,uint32(l1)+8)=z
goto c
b:w=0
Fn10898(m,w,8192,9074106,w)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[54]))
if x==0{goto q
}
K= *_i32(a,uint32(x)+20)
f=K
goto e
d:v= *_i32(a,uint32(e)+20)
if v!=0{f=v
goto e
}
goto b
f:h=1
i=0
Fn11502(m,i,h)
a=m.M
B=m.ExcPending
if B==0{j=0
r=h
s=i
t=j
u=j
goto m
}
a:return
g:if l!=1{goto h
}
goto b
i:p=n
goto j
k:q=0
goto l
q:Fn13878(m,9068199,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
n:Fn11510(m,1,8986953,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
o:c=Fn37997(m,b+15)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
y=d+20
if c!=0{goto r
}
s: *_i32(a,uint32(l1))=d
R=0
*_u8(a,uint32(c+y))=uint8(R)
z=262
goto p
r:base.MemoryCopy(m,y,b+15,c)
goto s
}
func Fn8829(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,k,p,F,g,G,q,r,H,s,h,I,J,t,u,v int32
var w,x,y,K,b,z,A,B,c,d,e,f,L,N,O,P int32
var i,C,D,Q,j,l,R,n,S,T,U,V,W,E,X int32
_=V
o=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-4)<=4294967292{goto g
}
g=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G!=6{goto h
}
s= *_i32(a,uint32(g))
if s!=0{h=s
goto e
}
t=0
i:u=1
if k==u{goto j
}
v=int32(*_u8(a,uint32(l0)+72))
if v==3{b=u
goto f
}
w=2
if v!=w{goto k
}
b=0
f:if k!=3{i=b
goto c
}
z=l0+80
A=9
B=int32(*_u8(a,uint32(l0)+88))
if B==A{goto l
}
if B==1{i=b
goto c
}
c=z
d=3
e=A
f=15
b:Fn11503(m,e,d,0,f,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
d:Fn11185(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=Fn11241(m,t+20,9137603,l|8,0,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if n!=0{goto m
}
E=2
n: *_i32(a,uint32(l1)+8)=E
Fn11186(m,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
c:C= *(*int32)(unsafe.Add(a,_consts[55]))
if C!=0{j=C
l=i
goto d
}
D=Fn11243(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=D
j=D
l=i
goto d
l:N= *(*int32)(unsafe.Add(a,_consts[56]))
O=Fn13505(m,z,8450230,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=O
l=b
goto d
g:p=1
Fn11502(m,p,3)
a=m.M
F=m.ExcPending
if F==0{c=o
d=o
e=p
f=0
goto b
}
a:return
e:I= *_i32(a,uint32(h)+16)
J=Fn37997(m,h+20)
a=m.M
if I==J{t=h
goto i
}
c=g
d=1
e=9
f=16
goto b
h:q=1
r=Fn11520(m,g,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{h=r
goto e
}
c=g
d=q
e=9
f=16
goto b
j:i=0
goto c
k:x=l0- -64
y=Fn11523(m,x,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if y!=2{b=base.B2i32(y!=0)
goto f
}
c=x
d=w
e=9
f=2
goto b
m:T=Fn11228(m,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11207(m,n,3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(l1))=base.I64_extend_i32_u(T)
E=4
goto n
}
func Fn9043(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,p,q,I,J,r,s,t,u,K,j,v,L,N,c,k int32
var w,O,x,e,b,P,y,Q,l,n,z,A,B,f,C,g int32
var D,R,E,S,h,F,T,d,U,V,W,X,Y,Z,G,aa int32
var o,ab,H,ac int32
_=Y
i=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
J=int32(*_u8(a,uint32(l0)+56))
if J==7{goto g
}
r=9
s=l0+48
t=1
u=6
h:Fn11503(m,r,t,0,u,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
g:j= *_i32(a,uint32(l0)+48)
v= *_i32(a,uint32(j)+20)
if v==0{goto b
}
L= *_i32(a,uint32(j)+8)
N= *_i32(a,uint32(j)+16)
c=N
k=i
w=v
i:O=int32(*_u8(a,uint32(c+8)))
switch O{case 0:h=k
goto e
default:case 8:goto j
}
b:Fn11510(m,1,8566282,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
f:q=1
Fn11502(m,q,2)
a=m.M
I=m.ExcPending
if I==0{r=q
s=i
t=i
u=0
goto h
}
a:return
k:d= *_i32(a,uint32(l0)+16)
U=Fn9044(m,d-56,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if p==1{goto c
}
if U!=0{goto c
}
W=int32(*_u8(a,uint32(d-24)))
if W==0{goto l
}
G=d-40
Fn13803(m,G)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o= *_i32(a,uint32(l0)+64)
ab= *_i32(a,uint32(l0)+68)
H= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(d-32))=H
*_i32(a,uint32(d-36))=ab
*_i32(a,uint32(G))=o
if H&65280==0{goto c
}
ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
c:return
m:if h!=0{goto k
}
goto b
e:F=w-1
if F!=0{c=c+(32-L<<2&16)
k=h
w=F
goto i
}
goto m
j:x= *_i32(a,uint32(c))
e= *_i32(a,uint32(x)+16)
b= *(*int32)(unsafe.Add(a,_consts[57]))
if e!=b{goto n
}
E=x
o:S= *_i32(a,uint32(E-8))
h=int32(int64(k)|int64(int32(1)<<(uint(S-1)%32)))
goto e
n:P=int32(*_u8(a,uint32(b)+16))
if P&1!=0{goto p
}
B=e
q:f= *_i32(a,uint32(B)+8)
C=base.B2i32(f==b)
if f==b{g=C
goto d
}
if f!=0{B=f
goto q
}
g=C
d:D=g
r:if D==0{goto b
}
R= *_i32(a,uint32(c))
E=R
goto o
p:y= *_i32(a,uint32(e)+312)
if y==0{goto s
}
Q= *_i32(a,uint32(e)+328)
l=Q
n=y-1
t:z= *_i32(a,uint32(l))
A=base.B2i32(z==b)
if z==b{g=A
goto d
}
if n!=0{l=l+4
n=n-1
goto t
}
g=A
goto d
s:D=0
goto r
l:X= *(*int32)(unsafe.Add(a,_consts[58]))
Y=Fn11970(m,X,8667581,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
}
func Fn9285(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,aw,O,ax,u,ay,az,P,Q,aA,v,w,aB,aC,R,S int32
var aD,T,U,V,W,X,Y,aE,q,Z,i,n,g,b,aF,aG int32
var r,x,aa,ab,ac,aH,ad,aI,y,o,aJ,z,A,B,ae,af int32
var ag,C,ah,D,ai,E,aK,c,aj,d,F,e,ak,al,am,j int32
var G,s,aL,k,an,aM,aN,ao,aO,ap,H,I,J,K,aq,aP int32
var L,ar,N,h,p,aQ,aR,as,at,aS,aT,au,l,f,av int32
t=0
aw= *_i32(a,uint32(l0)+28)
if aw!=2{goto g
}
u=l0+48
ay=int32(*_u8(a,uint32(l0)+56))
if ay==6{goto h
}
P=1
Q=Fn11520(m,u,P)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
if Q==0{T=u
U=P
goto i
}
v=Q
j:w=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto k
}
R=2
S=Fn11520(m,w,R)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if S!=0{q=S
goto d
}
T=w
U=R
i:V=T
W=U
X=4
Y=9
l:Fn11503(m,Y,W,0,X,V)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
return
d:Z=20
i=q+Z
n= *_i32(a,uint32(v)+16)
g=v+Z
b= *_i32(a,uint32(q)+16)
switch b{case 0:f=g
goto a
case 1:goto m
default:}
r=0
if uint32(n)<uint32(b){f=r
goto a
}
x=g+n
if base.B2i32(1023<uint32(n))&base.B2i32(9<=uint32(b))==0{goto n
}
E=0
aK=m.G0
c=aK-1024
m.G0=c
aj=b-1
if uint32(x-g)<=uint32(aj){goto o
}
d=b+1
F= -1024
p:e=c+F
*_i32(a,uint32(e+1052))=d
*_i32(a,uint32(e+1048))=d
*_i32(a,uint32(e+1044))=d
*_i32(a,uint32(e+1040))=d
*_i32(a,uint32(e+1036))=d
*_i32(a,uint32(e+1032))=d
*_i32(a,uint32(e+1028))=d
*_i32(a,uint32(e+1024))=d
ak=F+32
if ak!=0{F=ak
goto p
}
al=3
am=b&al
if uint32(al)<=uint32(aj){goto q
}
I=E
r:J=b-I
K=i+I
aq=am
s:aP=int32(*_u8(a,uint32(K)))
*_i32(a,uint32(c+aP<<2))=J
L=1
ar=aq-L
if ar!=0{J=J-L
K=K+L
aq=ar
goto s
}
t:N=x-b
if uint32(N)<uint32(g){goto u
}
h=g
v:p=0
w:aQ=int32(*_u8(a,uint32(i+p)))
aR=int32(*_u8(a,uint32(h+p)))
if aQ!=aR{goto x
}
as=p+1
if b!=as{p=as
goto w
}
l=h
b:m.G0=c+1024
f=l
a:if f!=0{goto y
}
av=2
z: *_i32(a,uint32(l1)+8)=av
return
g:O=2
Fn11502(m,O,O)
a=m.M
ax=m.ExcPending
if ax==0{V=t
W=t
X=t
Y=1
goto l
}
c:return
h:az= *_i32(a,uint32(u))
v=az
goto j
k:aC= *_i32(a,uint32(w))
q=aC
goto d
m:aF=int32(*_i8(a,uint32(i)))
aG=Fn37982(m,g,aF,n)
a=m.M
f=aG
goto a
n:if n-b<0{f=r
goto a
}
aa=b-2
ab=x-b
ac=1
aH=int32(*_i8(a,uint32(i)))
ad=b-ac
aI=int32(*_u8(a,uint32(i+ad)))
y=g
A:o=Fn37982(m,y,aH,ab+ac-y)
a=m.M
if o==0{f=r
goto a
}
aJ=int32(*_u8(a,uint32(o+ad)))
if aI!=aJ{goto e
}
z=0
if aa==z{D=z
goto f
}
A=q+21
B=o+1
ae=aa
B:af=int32(*_u8(a,uint32(A)))
ag=int32(*_u8(a,uint32(B)))
if af==ag{goto C
}
D=af-ag
f:if D!=0{goto e
}
f=o
goto a
D:f=r
goto a
e:ai=o+1
if uint32(ai)<=uint32(ab){y=ai
goto A
}
goto D
C:C=1
ah=ae-C
if ah!=0{A=A+C
B=B+C
ae=ah
goto B
}
D=z
goto f
o:l=E
goto b
q:j=b
G=E
E:s=i+G
aL=int32(*_u8(a,uint32(s)))
k=2
*_i32(a,uint32(c+aL<<(uint(k)%32)))=j
an=1
aM=int32(*_u8(a,uint32(s+an)))
*_i32(a,uint32(c+aM<<(uint(k)%32)))=j-an
aN=int32(*_u8(a,uint32(s+k)))
*_i32(a,uint32(c+aN<<(uint(k)%32)))=j-k
ao=3
aO=int32(*_u8(a,uint32(s+ao)))
*_i32(a,uint32(c+aO<<(uint(k)%32)))=j-ao
ap=4
H=G+ap
if b&-4!=H{j=j-ap
G=H
goto E
}
if am==0{goto t
}
I=H
goto r
u:l=0
goto b
F:l=at
goto b
x:if b==p{goto G
}
at=0
if h==N{l=at
goto b
}
aS=int32(*_u8(a,uint32(h+b)))
aT= *_i32(a,uint32(c+aS<<2))
au=h+aT
if uint32(au)<=uint32(N){h=au
goto v
}
goto F
G:l=h
goto b
y:av=3
goto z
}
func Fn9320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{x:=m.M
var aF,aG,aH,g,y,h,z,i,P,Q,A,Z,aa,ab,p,B int32
var ac,C,D,R,S,E,j,ad,aI,aJ,ae,F,a,c,d,q int32
var af,ag,ah,aK,aL,aM,r,G,s,H,k,T,U,I,ai,aj int32
var ak,t,J,al,K,L,V,W,N,l,am,aN,aO,an,O,b int32
var e,f,u,ao,ap,aq,aP,n,ar,as,at,au,av,X,aw,ax int32
var v,aQ,o,ay,az,aA,aB,aC,Y,aD,aE,w,aR int32
aF=m.G0
aG=m.G4
if aF-aG<65536{goto i
}
aH=m.G0
m.G0=aH-32
if l1==0{goto j
}
g=l0
y=l1
h=l2
z=l3
i=0
P=l0+l1
Q=l2+l3
k:if z==0{goto l
}
A=0
Z=A
aa=A
ab=A
p=g
B=y
ac=A
m:C=Z
D=h
R=aa
S=ab
E=ac
n:if uint32(P)<=uint32(p){a=C
c=R
d=S
q=E
goto e
}
j=0
o:ad=j+D
if uint32(Q)<=uint32(ad){F=j
goto f
}
aI=int32(*(*uint8)(unsafe.Add(x,uint32(j+p))))
aJ=int32(*(*uint8)(unsafe.Add(x,uint32(ad))))
if aI!=aJ{F=j
goto f
}
ae=j+1
if B!=ae{j=ae
goto o
}
F=B
f:if uint32(F)<=uint32(C){a=C
c=R
d=S
q=E
goto e
}
a=F
c=p-g
d=D-h
q=E+1
e:af=D+1
if uint32(af)<uint32(Q){C=a
D=af
R=c
S=d
E=q
goto n
}
ag=1
ah=p+ag
if uint32(ah)<uint32(P){Z=a
aa=c
ab=d
p=ah
B=B-ag
ac=q
goto m
}
if a!=0{goto p
}
aE=i
q:w=aE
a:aR=m.G0
m.G0=aR+32
return w
i:base.Wasm_trap_unreachable()
for{}
j:w=0
goto a
l:w=i
goto a
p:if c==0{o=a
goto c
}
if d==0{o=a
goto c
}
if uint32(q)<2{o=a
goto c
}
aK=m.G0
aL=m.G4
if aK-aL<65536{goto r
}
aM=m.G0
m.G0=aM-32
if c==0{goto s
}
r=g
G=c
s=h
H=d
k=0
T=g+c
U=h+d
t:if H==0{goto u
}
I=0
ai=I
aj=I
ak=I
t=r
J=G
al=I
v:K=ai
L=s
V=aj
W=ak
N=al
w:if uint32(T)<=uint32(t){b=K
e=V
f=W
u=N
goto g
}
l=0
x:am=l+L
if uint32(U)<=uint32(am){O=l
goto h
}
aN=int32(*(*uint8)(unsafe.Add(x,uint32(l+t))))
aO=int32(*(*uint8)(unsafe.Add(x,uint32(am))))
if aN!=aO{O=l
goto h
}
an=l+1
if J!=an{l=an
goto x
}
O=J
h:if uint32(O)<=uint32(K){b=K
e=V
f=W
u=N
goto g
}
b=O
e=t-r
f=L-s
u=N+1
g:ao=L+1
if uint32(ao)<uint32(U){K=b
L=ao
V=e
W=f
N=u
goto w
}
ap=1
aq=t+ap
if uint32(aq)<uint32(T){ai=b
aj=e
ak=f
t=aq
J=J-ap
al=u
goto v
}
if b!=0{goto y
}
ax=k
z:v=ax
b:aQ=m.G0
m.G0=aQ+32
o=v+a
c:ay=a+c
if uint32(y)<=uint32(ay){goto A
}
az=a+d
if uint32(z)<=uint32(az){goto B
}
aA=h+d+a
aB=z-az
aC=g+c+a
Y=y-ay
aD=o+i
if Y!=0{g=aC
y=Y
h=aA
z=aB
i=aD
P=aC+Y
Q=aA+aB
goto k
}
aE=aD
goto q
r:base.Wasm_trap_unreachable()
for{}
s:v=0
goto b
u:v=k
goto b
y:if e==0{n=b
goto d
}
if f==0{n=b
goto d
}
if uint32(u)<2{n=b
goto d
}
aP=Fn9320(m,r,e,s,f)
x=m.M
n=aP+b
d:ar=b+e
if uint32(G)<=uint32(ar){goto C
}
as=b+f
if uint32(H)<=uint32(as){goto D
}
at=s+f+b
au=H-as
av=r+e+b
X=G-ar
aw=n+k
if X!=0{r=av
G=X
s=at
H=au
k=aw
T=av+X
U=at+au
goto t
}
ax=aw
goto z
C:v=n+k
goto b
D:v=n+k
goto b
A:w=o+i
goto a
B:w=o+i
goto a
}
func Fn9872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,c,p,q,r,b,f,s,t,j,g,e,u,v,w,d int32
var n,x,I,y,z,J,A,K,L,B,N,C,O,P,D,Q int32
var R,h,E,F,G,H,k,i,l,S int32
o=0
c=Fn38022(m,l1+1)
a=m.M
p= *_i32(a,uint32(l2))
if l1!=0{goto e
}
G=p
H=o
f:k=G
i=0
l=H
c:if l&3==1{goto a
}
if i!=0{goto g
}
d: *_i32(a,uint32(l2))=k
S=0
*_u8(a,uint32(k+c))=uint8(S)
return c
a:Fn38023(m,c)
a=m.M
return 0
e:q=l0
r=l1
b=p
f=o
h:s=q
t=r
j=0
i:g=s
e=1-t
j:u=int32(*_u8(a,uint32(g)))
if u==61{goto k
}
d=int32(*_u16(a,uint32(u<<1)+uint32(_consts[59])))
if d==65535{goto l
}
if d==65534{goto a
}
if j!=0{goto a
}
switch f&3-1{case 0:goto m
case 1:goto n
case 2:goto o
default:}
I=d<<2
*_u8(a,uint32(b+c))=uint8(I)
h=b
b:E=1
F=f+E
if e!=0{q=g+E
r=0-e
b=h
f=F
goto h
}
G=h
H=F
goto f
k:v=1
w=j+v
if e!=0{s=g+v
t=0-e
j=w
goto i
}
k=b
i=w
l=f
goto c
l:n=1
x=e+n
if x==n{k=b
i=j
l=f
goto c
}
g=g+n
e=x
goto j
o:D=b+c
Q=int32(*_u8(a,uint32(D)))
R=Q|d
*_u8(a,uint32(D))=uint8(R)
h=b+1
goto b
n:B=b+1
N=d<<6
*_u8(a,uint32(c+B))=uint8(N)
C=b+c
O=int32(*_u8(a,uint32(C)))
P=O|int32(uint32(d)>>2)
*_u8(a,uint32(C))=uint8(P)
h=B
goto b
m:y=b+1
z=4
J=d<<(uint(z)%32)
*_u8(a,uint32(c+y))=uint8(J)
A=b+c
K=int32(*_u8(a,uint32(A)))
L=K|int32(uint32(d)>>(uint(z)%32))
*_u8(a,uint32(A))=uint8(L)
h=y
goto b
g:if 2<uint32(i){goto a
}
if(i+l)&3!=0{goto a
}
goto d
goto d
}
func Fn10056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var R,b,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,e,k,v,l,aj,w,x,y,ak,al,am,an,ao int32
var ap,n,f,z,o,aq,A,p,d,B,ar,as,at,C,au,av int32
var aw,D,q,E,F,G,H,r,ax,I,J,ay,az,aA,s,aB int32
var K,t,g,aC,aD,aE,L,aF,aG,aH,N,u,c,aI,aJ,h int32
var i,aK,aL,O,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,j,a0,P,Q int32
_,_=ah,aX
R=m.G0
b=R-32
m.G0=b
*_i32(a,uint32(b)+28)=0
Fn10047(m)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if T!=1{goto c
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if U&1==0{goto c
}
V=Fn10055(m,l0,l1,b+24,b+20,b+19)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==1{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[62]))
if X==0{goto g
}
Y= *(*int32)(unsafe.Add(a,_consts[63]))
if Y!=0{goto g
}
Z= *_i32(a,uint32(b)+24)
aa= *_i32(a,uint32(b)+20)
ab= *(*int32)(unsafe.Add(a,_consts[64]))
ac= *_i32(a,uint32(ab)+32)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,28082012,Z,aa,l2,l3,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad!=0{goto g
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if af==1{goto j
}
k: *(*int64)(unsafe.Add(a,_consts[65]))=0
ai=0
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(ai)
g:e= *(*int32)(unsafe.Add(a,_consts[66]))
k=Fn37997(m,l3)
a=m.M
if l3!=0{goto l
}
an= *_i32(a,uint32(e))
ao= *_i32(a,uint32(e)+12)
ap=base.I32_rem_u_s(int32(-1237862857),ao)
n=0
f=0
z=an+ap<<2
m:o=0
aq= *_i32(a,uint32(z))
A= *_i32(a,uint32(aq))
if A==o{q=o
goto h
}
p=A
n:d= *_i32(a,uint32(p))
B= *_i32(a,uint32(d)+12)
if l3==0{goto o
}
if B==1{goto a
}
as= *_i32(a,uint32(d)+8)
if n!=as{goto a
}
at=int32(*_u8(a,uint32(f)))
C= *_i32(a,uint32(d)+4)
au=int32(*_u8(a,uint32(C)))
if at!=au{goto a
}
av=Fn37983(m,f,C,n)
a=m.M
if av!=0{goto a
}
p:aw= *_i32(a,uint32(d))
*_i32(a,uint32(b+28))=aw
q=1
h:if q==0{goto q
}
r:c= *_i32(a,uint32(b)+28)
aI= *_i32(a,uint32(c)+48)
if aI!=0{goto s
}
t:aJ= *_i32(a,uint32(c)+52)
h=aJ+1
*_i32(a,uint32(c)+52)=h
i= *_i32(a,uint32(c)+56)
if i==0{goto d
}
aK= *_i32(a,uint32(c)+60)
switch aK{case 0:goto d
case 1:goto u
case 2:goto v
case 3:goto w
default:}
e:aZ=int32(*_u8(a,uint32(b)+19))
if aZ!=1{goto c
}
j= *_i32(a,uint32(b)+24)
a0= *_i32(a,uint32(j)+12)
P=a0-1
*_i32(a,uint32(j)+12)=P
if P==0{goto x
}
c:m.G0=b+32
return
b:return
j:ag= *(*int32)(unsafe.Add(a,_consts[67]))
ah=Fn14042(m,ag)
a=m.M
goto k
l:if k==0{goto y
}
v=5381
l=l3
z:aj=int32(*_i8(a,uint32(l)))
w=aj^v*33
x=l+1
if uint32(x)<uint32(l3+k){v=w
l=x
goto z
}
y=w
A:ak= *_i32(a,uint32(e))
al= *_i32(a,uint32(e)+12)
am=base.I32_rem_u_s(y,al)
n=k
f=l3
z=ak+am<<2
goto m
y:y=5381
goto A
B:q=o
goto h
a:D= *_i32(a,uint32(p)+8)
if D!=0{p=D
goto n
}
goto B
o:if B==0{goto a
}
ar= *_i32(a,uint32(d)+4)
if ar==f{goto p
}
goto a
q:E= *(*int32)(unsafe.Add(a,_consts[66]))
F=9511338
G=1
H=5381
r=F
C:ax=int32(*_i8(a,uint32(r)))
I=ax^H*33
J=r+1
if uint32(J)<9511339{H=I
r=J
goto C
}
ay= *_i32(a,uint32(E))
az= *_i32(a,uint32(E)+12)
aA=base.I32_rem_u_s(I,az)
s=0
aB= *_i32(a,uint32(ay+aA<<2))
K= *_i32(a,uint32(aB))
if K==s{u=s
goto i
}
t=K
D:g= *_i32(a,uint32(t))
aC= *_i32(a,uint32(g)+12)
if aC==1{goto f
}
aD= *_i32(a,uint32(g)+8)
if G!=aD{goto f
}
aE=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
L= *_i32(a,uint32(g)+4)
aF=int32(*_u8(a,uint32(L)))
if aE!=aF{goto f
}
aG=Fn37983(m,F,L,G)
a=m.M
if aG!=0{goto f
}
aH= *_i32(a,uint32(g))
*_i32(a,uint32(b+28))=aH
u=1
i:if u==0{goto e
}
goto r
E:u=s
goto i
f:N= *_i32(a,uint32(t)+8)
if N!=0{t=N
goto D
}
goto E
s: *_i32(a,uint32(c)+44)=1
goto t
d: *_i32(a,uint32(b))=l2
O=Fn9949(m,9016350,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
aN= *(*int32)(unsafe.Add(a,_consts[69]))
aO= *_i32(a,uint32(b)+24)
aP= *_i32(a,uint32(b)+20)
aQ= *_i32(a,uint32(b)+28)
aR= *(*int32)(unsafe.Add(a,_consts[64]))
aS= *_i32(a,uint32(aR)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,aN,aO,aP,1,l3,O,l4,aQ,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if aT==0{goto F
}
G:Fn38023(m,O)
a=m.M
goto e
w:aL=base.I32_rem_s(h,i)
if aL!=0{goto e
}
goto d
v:if h==i{goto d
}
goto e
u:if i<=h{goto d
}
goto e
F:aV=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if aV==1{goto H
}
I: *(*int64)(unsafe.Add(a,_consts[65]))=0
aY=0
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(aY)
goto G
H:aW= *(*int32)(unsafe.Add(a,_consts[67]))
aX=Fn14042(m,aW)
a=m.M
goto I
x:Q= *_i32(a,uint32(j)+8)
if Q!=0{goto J
}
K:Fn38023(m,j)
a=m.M
goto c
J:Fn38023(m,Q)
a=m.M
goto K
}
func Fn10438(m*base.Module,l0 int32)int32{a:=m.M
var x,y,z,b,n,A,h,B,o,p,q,C,c,r,D,E int32
var i,s,F,G,j,t,H,f,I,d,e,J,u,K,L,g int32
var N,O,v,w,k int32
var P,l int64
_=N
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
b=z-32
m.G0=b
n=l0-28
A= *_i32(a,uint32(n))
if A==0{goto f
}
h=Fn13540(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o)+20)
if p==0{k=h
goto c
}
q=l0-32
C= *_i32(a,uint32(o)+16)
c=C
r=p<<5
g:D=int32(*_u8(a,uint32(c+8)))
if D!=0{goto h
}
i:v=32
w=r-v
if w!=0{c=c+v
r=w
goto g
}
k=h
c:m.G0=b+32
return k
e:base.Wasm_trap_unreachable()
for{}
f:k=0
goto c
a:return 0
h:E= *_i32(a,uint32(c+24))
i= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=0
s= *_i32(a,uint32(i)+4)
if s!=0{goto j
}
j=0
t= *_i32(a,uint32(i))
if t==j{goto k
}
P=m.T0[t].(func(*base.Module,int32)int64)(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=P
f=j
d:I= *_i32(a,uint32(i)+8)
switch I-4{case 0:goto l
default:g=1
case 2:goto m
}
b: *_i32(a,uint32(b)+16)=g
N=Fn13286(m,h,E,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:F=m.T0[s].(func(*base.Module,int32,int32)int32)(m,q,b+28)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=0
f=F
goto d
k:l=0
f=j
goto d
l: *_i64(a,uint32(b)+8)=l
g=4
goto b
m:if f==0{L= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+8)=L
g=6
goto b
}
d= *_i32(a,uint32(b)+28)
e=Fn11462(m,(d+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
u=e+20
if d!=0{goto n
}
o:K=0
*_u8(a,uint32(d+u))=uint8(K)
*_i32(a,uint32(b)+8)=e
g=262
goto b
n:base.MemoryCopy(m,u,f,d)
goto o
}
func Fn10843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,p,q,d,r,s,t,e,u,v,w,x,y int32
var z,f,g,A,B,C,D,E,F,G,H,h,i,j,I,J int32
var K,L,N,O,P,Q,R,S,c,T,k,U int32
var V,W int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-576
m.G0=b
p= *_i32(a,uint32(l0)+24)
m.T0[p].(func(*base.Module,int32))(m,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=1
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(s))
e=m.T0[t].(func(*base.Module,int32,int32)int32)(m,r,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==1{goto e
}
z=int32(*_u8(a,uint32(b)+20))
if z==255{goto f
}
h= *_i32(a,uint32(b)+48)
i= *_i32(a,uint32(b)+44)
j= *_i32(a,uint32(l4))
if j!=0{goto g
}
h:if i!=0{goto i
}
j:if l3==0{goto k
}
l:c=e
b:T= *_i32(a,uint32(b)+16)
k= *_i32(a,uint32(T)+8)
if k!=0{goto m
}
c:m.G0=b+576
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:v= *_i32(a,uint32(l1)+520)
if v==2006{c=d
goto b
}
w= *_i32(a,uint32(l1)+556)
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32,int32,int32,int32))(m,l1,2027,9431854,8514066)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=d
goto b
f:f= *_i32(a,uint32(l1)+556)
g= *_i32(a,uint32(b)+572)
if g!=0{goto n
}
C= *_i32(a,uint32(f))
m.T0[C].(func(*base.Module,int32))(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o:E= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=E& -9
F= *_i32(a,uint32(l2)+24)
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32))(m,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=1
goto b
n:A= *_i32(a,uint32(f)+4)
m.T0[A].(func(*base.Module,int32,int32,int32,int32))(m,l1,g,b+565,b+52)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto o
g:I= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[I].(func(*base.Module,int32))(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(l4))=0
goto h
i:K= *(*int32)(unsafe.Add(a,_consts[71]))
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,i,h,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l4)+4)=h
*_i32(a,uint32(l4))=L
goto j
k:O= *_i32(a,uint32(l2)+24)
P= *_i32(a,uint32(O))
m.T0[P].(func(*base.Module,int32))(m,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u16(a,uint32(b)+42))
*_i32(a,uint32(l2))=R
S=int32(*_u16(a,uint32(b)+40))
*_i32(a,uint32(l2)+4)=S
V= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+8)=V
W= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l2)+16)=W
goto l
m:m.T0[k].(func(*base.Module,int32))(m,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
goto c
}
func Fn10894(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,r,c,s,t,u,v,w,g,f,x,h int32
var y,d,z,A,B,e,C,D,E,F,G,H,I,J,i,K int32
var L,N,j,O,P int32
var k,l,Q,R,S int64
_,_,_=z,G,L
n=m.G0
o=m.G4
if n-o<65536{goto g
}
p=m.G0
b=p-48
m.G0=b
q=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if q!=0{goto b
}
r=1
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(r)
c= *(*int32)(unsafe.Add(a,_consts[73]))
if c==0{goto c
}
s= *_i32(a,uint32(c)+16)
if s!=6{goto d
}
t= *_i32(a,uint32(c)+20)
u=int32(*_u16(a,uint32(c+24)))
if t^1819507059|(u^26479)!=0{goto d
}
*_i32(a,uint32(b))=l0
Fn11028(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=0
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(w)
b:m.G0=b+48
return
g:base.Wasm_trap_unreachable()
for{}
c:j= *(*int32)(unsafe.Add(a,_consts[74]))
if j!=0{goto h
}
e:P=0
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(P)
goto b
d:k= *(*int64)(unsafe.Add(a,_consts[75]))
if 511<=uint64(k-1){goto i
}
g=base.I32_wrap_i64(k)
j: *_i32(a,uint32(b)+32)=g
f=Fn14064(m,c+20,268439553,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f== -1{goto c
}
h=b+40
y=m.G0
d=y-16
m.G0=d
*_i64(a,uint32(d)+8)=0
l=1000000000
z=Fn37745(m,0,l,d+8)
a=m.M
Q= *_i64(a,uint32(d)+8)
R=base.I64_div_u_s(Q,l)
if h!=0{goto k
}
l:m.G0=d+16
S= *_i64(a,uint32(b)+40)
A=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
B=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
e=Fn170(m,8996476,13,S,A&B&1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+24)=9843598
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+16)=e+20
D=Fn13850(m,b+36,0,8606689,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+36)
G=Fn14037(m,f,F,D)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+36)
Fn11415(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i= *_i32(a,uint32(e)+4)
if i&64!=0{goto f
}
if i&128!=0{goto m
}
Fn11415(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f:L=Fn14042(m,f)
a=m.M
N=0
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(N)
goto b
a:return
i:g=420
goto j
k: *_i64(a,uint32(h))=R
goto l
m:Fn38023(m,e)
a=m.M
goto f
h:m.T0[j].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
goto e
}
func Fn11143(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,f,g,q,r,s,t,u,v,w,h,x,y,i,z,A int32
var j,B,k,c,l,d,n,o,p,e,C int64
b= *_i32(a,uint32(l0)+4)
switch l2{case 0:if l1<0{*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
l=4026531840
if uint64(l)<=uint64(l1){d=l
}else{d=l1
}
*_i64(a,uint32(l3))=d
*_u32(a,uint32(b)+4)=uint32(d)
u=int32(*_u16(a,uint32(l0)+80))
v=u&65015
*_u16(a,uint32(l0)+80)=uint16(v)
return 0
case 1:if l1<0{f= *_i32(a,uint32(b)+4)
if uint64(base.I64_extend_i32_u(f))<uint64(0-l1){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
g=f+base.I32_wrap_i64(l1)
*_i32(a,uint32(b)+4)=g
*_i64(a,uint32(l3))=base.I64_extend_i32_u(g)
q=int32(*_u16(a,uint32(l0)+80))
r=q&65015
*_u16(a,uint32(l0)+80)=uint16(r)
return 0
}
s=int32(*_u16(a,uint32(l0)+80))
t=s&65015
*_u16(a,uint32(l0)+80)=uint16(t)
j=4026531840
B=int64(*_u32(a,uint32(b)+4))
k=l1+B
if uint64(j)<=uint64(k){c=j
}else{c=k
}
*_i64(a,uint32(l3))=c
*_u32(a,uint32(b)+4)=uint32(c)
return 0
case 2:w= *_i32(a,uint32(b))
h= *_i32(a,uint32(w)+16)
n=base.I64_extend_i32_u(h)
if 0<l1{o=4026531840
p=l1+n
if uint64(o)<=uint64(p){e=o
}else{e=p
}
*_i64(a,uint32(l3))=e
*_u32(a,uint32(b)+4)=uint32(e)
x=int32(*_u16(a,uint32(l0)+80))
y=x&65015
*_u16(a,uint32(l0)+80)=uint16(y)
return 0
}
if uint64(n)<uint64(0-l1){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
i=h+base.I32_wrap_i64(l1)
*_i32(a,uint32(b)+4)=i
*_i64(a,uint32(l3))=base.I64_extend_i32_u(i)
z=int32(*_u16(a,uint32(l0)+80))
A=z&65015
*_u16(a,uint32(l0)+80)=uint16(A)
return 0
default:C=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(l3))=C
return-1
}
}
func Fn11858(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,n,g,h,w,o,ae,I,p,J,b,q,x,i,af,ag int32
var ah,ai,aj,ak,al,am,j,an,ao,ap,aq,ar,c,k,as,e int32
var K,y,at,L,z,N,r,s,O,au,av,P,A,Q,B,t int32
var f,C,R,S,aw,ax,l,D,E,ay,az,aA,T,U,V,aB int32
var aC,F,W,X,aD,Y,u,aE,v,aF,Z,G,aa,ab,aG,aH int32
var d int32
var aI,ac,aJ,aK,H,aL int64
_=aJ
ad=m.G0
n=ad-16
m.G0=n
g=l1+20
h= *_i32(a,uint32(l1)+16)
if l2!=0{b=g
q=h
goto f
}
w=0
if h==w{p=w
goto g
}
o=h
n:ae=int32(*_u8(a,uint32(o+(g-1))))
if 92!=ae{goto o
}
p=g+o-1
g:if p==0{b=g
q=h
goto f
}
J=p+1
b=J
q=g+h-J
f:if q&-2!=4{goto h
}
x=int32(*_u8(a,uint32(b)))
if q==4{goto p
}
j=0
if x|32!=102{c=j
goto a
}
an=int32(*_u8(a,uint32(b)+1))
if an|32!=97{c=j
goto a
}
ao=int32(*_u8(a,uint32(b)+2))
if ao|32!=108{c=j
goto a
}
ap=int32(*_u8(a,uint32(b)+3))
if ap|32!=115{c=j
goto a
}
aq=int32(*_u8(a,uint32(b)+4))
if aq|32!=101{c=j
goto a
}
ar= *(*int32)(unsafe.Add(a,_consts[78]))
c=ar
a:k=c
i:if k==0{goto h
}
aI= *_i64(a,uint32(k))
as= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+8)=as
*_i64(a,uint32(l0))=aI
d=1
b:m.G0=n+16
return d
o:I=o-1
if I!=0{o=I
goto n
}
p=w
goto g
h:e=0
K= *(*int32)(unsafe.Add(a,_consts[79]))
ac= *_i64(a,uint32(l1)+8)
if ac==0{goto q
}
H=ac
r:y= *_i32(a,uint32(K)+16)
at= *_i32(a,uint32(K)+12)
L= *_i32(a,uint32(y+(at|base.I32_wrap_i64(H))<<2))
if L== -1{goto s
}
z=L+y
N= *_i32(a,uint32(z)+24)
if N==l1{B=z
goto j
}
r=z
s=N
t:aL= *_i64(a,uint32(r)+16)
if aL!=H{goto c
}
if s==0{goto c
}
O= *_i32(a,uint32(s)+16)
au= *_i32(a,uint32(l1)+16)
if O!=au{goto c
}
av=Fn37983(m,s+20,l1+20,O)
a=m.M
if av==0{B=r
goto j
}
c:P= *_i32(a,uint32(r)+12)
if P== -1{goto u
}
A=P+y
Q= *_i32(a,uint32(A)+24)
if Q!=l1{r=A
s=Q
goto t
}
B=A
j:t=B
k:if t==0{d=e
goto b
}
f= *_i32(a,uint32(t))
C= *_i32(a,uint32(f)+12)
if C&4!=0{d=e
goto b
}
if C&1==0{goto l
}
R= *(*int32)(unsafe.Add(a,_consts[80]))
if R&256!=0{goto l
}
if C&2==0{goto d
}
if R&4096==0{goto d
}
l:S=int32(*_u8(a,uint32(f)+8))
if uint32(S)<=6{goto v
}
if S!=7{d=e
goto b
}
ax=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if ax&64!=0{d=e
goto b
}
l= *_i32(a,uint32(f))
*_i32(a,uint32(n)+12)=50
D=n+12
E=0
ay=m.G0
az=m.G4
if ay-az<65536{goto w
}
aA=m.G0
m.G0=aA-32
T= *_i32(a,uint32(D))
U= *_i32(a,uint32(l)+24)
if uint32(T)<uint32(U){u=E
goto e
}
*_i32(a,uint32(D))=T-U
V= *_i32(a,uint32(l)+20)
if V!=0{goto x
}
y:u=1
e:aE=m.G0
m.G0=aE+32
if u==0{d=e
goto b
}
d:v= *_i32(a,uint32(f))
aF= *_i32(a,uint32(f)+4)
Z= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+8)=Z
*_i32(a,uint32(l0)+4)=aF
*_i32(a,uint32(l0))=v
G=1
if Z&65280==0{d=G
goto b
}
aa= *_i32(a,uint32(v)+4)
if aa&15!=8{goto z
}
ab=0
A:if ab==0{goto B
}
Fn13807(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto C
}
d=G
goto b
p:i=0
switch x-78{case 0,32:goto D
default:c=i
goto a
case 6,38:}
E:aj=int32(*_u8(a,uint32(b)+1))
if aj|32!=114{c=i
goto a
}
ak=int32(*_u8(a,uint32(b)+2))
if ak|32!=117{c=i
goto a
}
al=int32(*_u8(a,uint32(b)+3))
if al|32!=101{c=i
goto a
}
am= *(*int32)(unsafe.Add(a,_consts[81]))
k=am
goto i
D:af=int32(*_u8(a,uint32(b)+1))
if af|32!=117{goto m
}
ag=int32(*_u8(a,uint32(b)+2))
if ag|32!=108{goto m
}
ah=int32(*_u8(a,uint32(b)+3))
if ah|32==108{ai= *(*int32)(unsafe.Add(a,_consts[82]))
k=ai
goto i
}
m:if x!=84{c=i
goto a
}
goto E
q:aJ=Fn13772(m,l1)
a=m.M
aK= *_i64(a,uint32(l1)+8)
H=aK
goto r
s:t=0
goto k
u:t=0
goto k
v:aw=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if aw&64==0{goto d
}
d=e
goto b
w:base.Wasm_trap_unreachable()
for{}
x:aB= *_i32(a,uint32(l)+8)
aC= *_i32(a,uint32(l)+16)
F=aC+8
W=V
F:X=int32(*_u8(a,uint32(F)))
if 7<=uint32(X){goto G
}
H:Y=W-1
if Y!=0{F=F+(32-aB<<2&16)
W=Y
goto F
}
goto y
G:if X!=7{u=E
goto e
}
aD=Fn11880(m,l,D)
a=m.M
if aD==0{u=E
goto e
}
goto H
z:ab=aa&128
goto A
B:aG= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aG+1
d=G
goto b
C:return 0
}
func Fn12018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,r,c,s,b,t,u,v,f,w,x,h,y,i,z,A int32
var g,B,j,k,l,C,D,n,E,F,G,H,I,J,K,o int32
var L,N,p,O,q,P,Q,R,d int32
var S int64
e=0
r=m.G0
c=r-32
m.G0=c
s=int32(*_u8(a,uint32(l0)+8))
if s!=11{d=e
goto b
}
b= *_i32(a,uint32(l0))
t=int32(*_u16(a,uint32(b)+8))
if t==65{goto g
}
n=b+8
E=int32(*_u8(a,uint32(b)+4))
if E&64!=0{goto h
}
H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H+1
I=Fn11666(m,c+16,n,l1,c+15,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b))
o=K-1
*_i32(a,uint32(b))=o
if o==0{goto i
}
d:if I!=0{goto c
}
j:N=int32(*_u8(a,uint32(l0)+9))
if N==0{goto e
}
p= *_i32(a,uint32(l0))
O= *_i32(a,uint32(p))
q=O-1
*_i32(a,uint32(p))=q
if q!=0{goto e
}
P= *_i32(a,uint32(l0))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:R= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+8)=R
S= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0))=S
d=e
b:m.G0=c+32
return d
c:d= -1
goto b
g:u= *_i32(a,uint32(b)+16)
v=int32(*_u16(a,uint32(b)+10))
f=Fn11945(m,u,l1,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f==0{goto c
}
x=int32(*_u8(a,uint32(l0)+9))
if x==0{goto f
}
h= *_i32(a,uint32(l0))
y= *_i32(a,uint32(h))
i=y-1
*_i32(a,uint32(h))=i
if i!=0{goto f
}
z= *_i32(a,uint32(l0))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f:g= *_i32(a,uint32(f))
B= *_i32(a,uint32(f)+4)
j= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+8)=j
*_i32(a,uint32(l0)+4)=B
*_i32(a,uint32(l0))=g
if j&65280==0{d=e
goto b
}
k= *_i32(a,uint32(g)+4)
if k&15!=8{goto k
}
l=0
l:if l==0{goto m
}
Fn13807(m,l0)
a=m.M
D=m.ExcPending
if D==0{d=e
goto b
}
a:return 0
k:l=k&128
goto l
m:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
d=e
goto b
h:F=Fn11666(m,c+16,n,l1,c+15,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto j
}
goto c
i:Fn13802(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn12051(m*base.Module,l0 int32){a:=m.M
var J,b,h,K,L,N,O,d,o,i,P,e,Q,R,p,S int32
var q,r,s,T,t,u,U,v,w,V,W,X,x,c,g,j int32
var y,k,Y,l,Z,aa,z,ab,A,n,B,C,D,ac,E,F int32
var ad,ae,G,af,ag,ah,f,ai,aj,H,ak int32
var I int64
_,_,_=Q,Z,ag
J=m.G0
b=J-16
m.G0=b
I= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+8)=0
h=8
K=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if K!=0{e=h
goto c
}
L=int32(*_u8(a,uint32(l0)+8))
if base.B2i32(I==0)&base.B2i32(L==6)!=0{e=h
goto c
}
N=Fn13749(m,b+8,l0,base.I32_wrap_i64(I))
a=m.M
O=m.ExcPending
if O!=0{goto b
}
d= *_i32(a,uint32(b)+8)
if N==0{goto e
}
if d==0{e=h
goto c
}
o= *_i32(a,uint32(d)+16)
i=o+8
P= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(P){q=d
r=i
s=o
goto f
}
e=i
c:Q=Fn13743(m,b+8,e,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
p= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(p)+16)
q=p
r=e
s=S
f: *_i64(a,uint32(q+s)+20)=2334395648803104367
T= *_i32(a,uint32(b)+8)
*_i32(a,uint32(T)+16)=r
t=int32(*_u8(a,uint32(l0)+8))
if t==10{goto g
}
v=l0
w=t
h:switch w&255-2{case 0,1,16:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8,9,13,15:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 14:goto t
case 17:goto u
default:x=8793884
}
v:c=x
a:g=Fn37997(m,c)
a=m.M
j= *_i32(a,uint32(b)+8)
if j!=0{goto w
}
l=g
x:Z=Fn13743(m,b+8,l,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
z= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(z)+16)
A=z
n=l
B=ab
y:if g!=0{goto z
}
A:C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(C)+16)=n
E=C
F=n
B:ad=0
*_u8(a,uint32(E+F)+20)=uint8(ad)
ae= *_i32(a,uint32(b)+8)
G=ae
C: *_i32(a,uint32(b))=G
af= *(*int32)(unsafe.Add(a,_consts[85]))
ag=Fn11991(m,af,0,9203080,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
f= *_i32(a,uint32(b)+8)
if f==0{goto d
}
ai=int32(*_u8(a,uint32(f)+4))
if ai&64!=0{goto d
}
aj= *_i32(a,uint32(f))
H=aj-1
*_i32(a,uint32(f))=H
if H!=0{goto d
}
Fn11415(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
d:m.G0=b+16
return
e:D=0
if d==D{G=D
goto C
}
ac= *_i32(a,uint32(d)+16)
E=d
F=ac
goto B
b:return
i:x=8787396
goto v
p:base.Wasm_trap_unreachable()
for{}
u:c=8524527
goto a
t:c=9023364
goto a
s:c=9017202
goto a
m:c=8423666
goto a
r:c=8952703
goto a
q:c=8952984
goto a
o:c=8987399
goto a
l:c=8850815
goto a
k:c=8524692
goto a
j:c=8482294
goto a
n:V= *_i32(a,uint32(v))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
g:u= *_i32(a,uint32(l0))
U=int32(*_u8(a,uint32(u)+16))
v=u+8
w=U
goto h
w:y= *_i32(a,uint32(j)+16)
k=y+g
Y= *_i32(a,uint32(b)+12)
if uint32(k)<uint32(Y){A=j
n=k
B=y
goto y
}
l=k
goto x
z:base.MemoryCopy(m,A+B+20,c,g)
goto A
}
func Fn12267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,c,z,A,h,B,C,b,f,p,D,E,i,F,G,H int32
var j,I,J,K,L,q,N,k,O,e,r,s,t,g,l,u int32
var P,n,Q,d,R,v,S,T,U,V,o,W,w,X,x,Y int32
var Z,aa int32
y=m.G0
c=y-16
m.G0=c
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
h=l0+A
B=int32(*_u8(a,uint32(h)+8))
if B==12{goto e
}
b=h
f:f=l0+z
p=0
*_i32(a,uint32(c)+12)=p
D=int32(*_u8(a,uint32(b)+9))
if D==p{e=b
goto c
}
E=int32(*_u8(a,uint32(b)+8))
if E==10{goto g
}
k=b
h:O= *_i32(a,uint32(k))
*_i32(a,uint32(c)+12)=O
e=k
c:r= *_i32(a,uint32(f))
s= *_i32(a,uint32(f)+4)
t= *_i32(a,uint32(f)+8)
*_i32(a,uint32(e)+8)=t
*_i32(a,uint32(e)+4)=s
*_i32(a,uint32(e))=r
g=r
l=t
u=s
i:P= *_i32(a,uint32(l1)+12)
n=l0+P
*_i32(a,uint32(n)+8)=l
*_i32(a,uint32(n)+4)=u
*_i32(a,uint32(n))=g
if l&65280!=0{goto j
}
k:d= *_i32(a,uint32(c)+12)
if d==0{goto a
}
R= *_i32(a,uint32(d))
v=R-1
*_i32(a,uint32(d))=v
if v==0{goto l
}
T= *_i32(a,uint32(d)+4)
if T&-1008!=0{goto a
}
Fn13207(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
a:V= *_i32(a,uint32(l1)+4)
o=l0+V
W=int32(*_u8(a,uint32(o)+9))
if W==0{goto d
}
w= *_i32(a,uint32(o))
X= *_i32(a,uint32(w))
x=X-1
*_i32(a,uint32(w))=x
if x!=0{goto d
}
Y= *_i32(a,uint32(o))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
d:aa= *_i32(a,uint32(l0))
m.G0=c+16
return aa+28
e:C= *_i32(a,uint32(h))
b=C
goto f
g:i= *_i32(a,uint32(b))
F= *_i32(a,uint32(i)+24)
if F!=0{goto m
}
q=i+8
N=int32(*_u8(a,uint32(i)+17))
if N==0{e=q
goto c
}
k=q
goto h
m:G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(G)+4)
j=Fn12092(m,b,f,2,int32(uint32(H)>>31),c+12)
a=m.M
I=m.ExcPending
if I==0{J= *_i32(a,uint32(j)+4)
K= *_i32(a,uint32(j)+8)
L= *_i32(a,uint32(j))
g=L
l=K
u=J
goto i
}
b:return 0
j:Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto k
l:Fn13802(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn12275(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,c,o,p,w,x,f,y,q,d,z,A,i,B,C,D int32
var E,F,r,G,j,H,b,I,J,h,k,K,s,L,g,l int32
var N,O,n,t,P,e,Q,u,R,S,T,U int32
v=m.G0
c=v-16
m.G0=c
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+8)
p=l0+o
w=int32(*_u8(a,uint32(p)+8))
if w==0{goto e
}
f=p
f:y= *_i32(a,uint32(l1)+4)
q=0
*_i32(a,uint32(c)+12)=q
d=l0+y
z=int32(*_u8(a,uint32(d)+9))
if z==q{b=d
goto c
}
A=int32(*_u8(a,uint32(d)+8))
if A==10{goto g
}
j=d
h:H= *_i32(a,uint32(j))
*_i32(a,uint32(c)+12)=H
b=j
c:I=int32(*_u8(a,uint32(f)+8))
if I==10{goto i
}
h=f
j:k= *_i32(a,uint32(h))
K= *_i32(a,uint32(h)+4)
s= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=k
if s&65280==0{g=b
goto d
}
L= *_i32(a,uint32(k))
*_i32(a,uint32(k))=L+1
g=b
d:l= *_i32(a,uint32(g))
N= *_i32(a,uint32(g)+4)
O= *_i32(a,uint32(l1)+12)
n=l0+O
t= *_i32(a,uint32(g)+8)
*_i32(a,uint32(n)+8)=t
*_i32(a,uint32(n)+4)=N
*_i32(a,uint32(n))=l
if t&65280!=0{goto k
}
l:e= *_i32(a,uint32(c)+12)
if e==0{goto a
}
Q= *_i32(a,uint32(e))
u=Q-1
*_i32(a,uint32(e))=u
if u==0{goto m
}
S= *_i32(a,uint32(e)+4)
if S&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
a:U= *_i32(a,uint32(l0))
m.G0=c+16
return U+28
e:Fn12090(m,o,l0)
a=m.M
x=m.ExcPending
if x==0{f=28089048
goto f
}
b:return 0
g:i= *_i32(a,uint32(d))
B= *_i32(a,uint32(i)+24)
if B!=0{goto n
}
r=i+8
G=int32(*_u8(a,uint32(i)+17))
if G==0{b=r
goto c
}
j=r
goto h
n:C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(C)+4)
E=Fn12092(m,d,f,8,int32(uint32(D)>>31),c+12)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
g=E
goto d
i:J= *_i32(a,uint32(f))
h=J+8
goto j
k:P= *_i32(a,uint32(l))
*_i32(a,uint32(l))=P+1
goto l
m:Fn13802(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto a
goto a
}
func Fn12373(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,y,n,g,o,d,z,A,p,B,h,e,q,C int32
var D,r,b,f,E,i,F,G,j,s,H,I,t,J,u,K int32
var v,L,w,x,N,O int32
var P int64
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+8)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==0{goto d
}
n= *_i32(a,uint32(l1)+4)
g=l0+n
if l==10{goto e
}
o=g
f:d=Fn11437(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(d))=111669149697
*_i32(a,uint32(d)+24)=0
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=778
P= *_i64(a,uint32(c))
*_i32(a,uint32(c))=d
*_i32(a,uint32(d)+16)=A
*_i64(a,uint32(d)+8)=P
h=d
e=o
q=2
g: *_i32(a,uint32(h))=q
C=int32(*_u8(a,uint32(e)+9))
if C!=0{goto h
}
r=0
i: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=h
b=r
f=e
j:E=int32(*_u8(a,uint32(l1)+27))
if E==0{goto c
}
i= *_i32(a,uint32(f))
F= *_i32(a,uint32(f)+4)
G= *_i32(a,uint32(l1)+12)
j=l0+G
s= *_i32(a,uint32(f)+8)
*_i32(a,uint32(j)+8)=s
*_i32(a,uint32(j)+4)=F
*_i32(a,uint32(j))=i
if s&65280==0{goto c
}
H= *_i32(a,uint32(i))
*_i32(a,uint32(i))=H+1
c:if b==0{goto a
}
I= *_i32(a,uint32(b))
t=I-1
*_i32(a,uint32(b))=t
if t==0{goto k
}
u= *_i32(a,uint32(b)+4)
if u==26{goto l
}
w=b
x=u
m:if x&-1008!=0{goto a
}
Fn13207(m,w)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
a:O= *_i32(a,uint32(l0))
return O+28
e:if k==n{goto n
}
p= *_i32(a,uint32(c))
B= *_i32(a,uint32(p))
h=p
e=g
q=B+1
goto g
d: *_i32(a,uint32(c)+8)=1
y= *_i32(a,uint32(l1)+4)
o=l0+y
goto f
b:return 0
n:b=0
f=g
goto j
h:D= *_i32(a,uint32(e))
r=D
goto i
k:Fn13802(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
l:K=int32(*_u8(a,uint32(b)+17))
if K&2==0{goto a
}
v= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(v)+4)
w=v
x=L
goto m
}
func Fn12631(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,b,u,v,f,h,w,x,l,y,c,i,d,z int32
var A,j,B,C,D,e,E,F,g,G,H,I,J,K,n,L int32
var N,o,O,P,k,Q,p,R,q,S,T,U int32
var V int64
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(l0))=l1
u= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(l0)+16)
h=l0+u
w=int32(*_u8(a,uint32(h)+8))
if w==6{goto g
}
l=Fn13655(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=l
i=l
h:d=l0+v
z= *_i32(a,uint32(f)+20)
A= *_i32(a,uint32(z)+36)
j=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,2,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==0{goto i
}
K=int32(*_u8(a,uint32(j)+8))
if K!=15{n=j
goto d
}
*_i32(a,uint32(d)+8)=15
b:if c==0{goto c
}
L=int32(*_u8(a,uint32(c)+4))
if L&64!=0{goto c
}
N= *_i32(a,uint32(c))
o=N-1
*_i32(a,uint32(c))=o
if o!=0{goto c
}
Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:P= *_i32(a,uint32(l1)+8)
k=l0+P
Q=int32(*_u8(a,uint32(k)+9))
if Q==0{goto e
}
p= *_i32(a,uint32(k))
R= *_i32(a,uint32(p))
q=R-1
*_i32(a,uint32(p))=q
if q!=0{goto e
}
S= *_i32(a,uint32(k))
Fn13802(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e:U= *_i32(a,uint32(l0))
m.G0=b+16
return U+28
f:base.Wasm_trap_unreachable()
for{}
g:x= *_i32(a,uint32(h))
c=0
i=x
goto h
a:return 0
d: *_i32(a,uint32(d)+8)=12
*_i32(a,uint32(d))=n
goto b
i:C= *_i32(a,uint32(f)+20)
D= *_i32(a,uint32(C)+20)
e=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,2,b,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d==e{goto j
}
J= *(*int32)(unsafe.Add(a,_consts[32]))
if J==0{n=e
goto d
}
*_i32(a,uint32(d)+8)=15
goto b
j:F=int32(*_u8(a,uint32(e)+8))
if F!=10{goto b
}
g= *_i32(a,uint32(e))
G= *_i32(a,uint32(g))
if G!=1{goto b
}
V= *_i64(a,uint32(g)+8)
H= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=H
*_i64(a,uint32(e))=V
Fn11458(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn12746(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,d,K,h,o,p,q,r,L,e,N,O,P,Q int32
var R,s,t,S,u,v,T,U,V,w,b,W,X,x,i,y int32
var Y,z,Z,aa,ab,ac,c,A,ad,f,ae,B,C,j,k,D int32
var l,E,F,n,af,ag,ah,ai,aj,ak,al,G,am,g int32
H=m.G0
I=m.G4
if H-I<65536{goto i
}
J=m.G0
d=J-32
m.G0=d
*_i32(a,uint32(l0))=l1
K= *_i32(a,uint32(l1)+4)
h=l0+K
o=int32(*_u8(a,uint32(h)+8))
if o==8{x=h
goto e
}
if o==10{goto j
}
e=h
k:N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+N)+8)=0
O=int32(*_u8(a,uint32(e)+8))
if O!=0{goto f
}
Fn12084(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[32]))
if Q==0{goto f
}
R= *_i32(a,uint32(l0))
g=R
c:m.G0=d+32
return g
i:base.Wasm_trap_unreachable()
for{}
e:i= *_i32(a,uint32(x))
y= *_i32(a,uint32(i)+16)
Y= *_i32(a,uint32(i)+20)
z= *_i32(a,uint32(Y)+12)
if z==0{goto l
}
c= *_i32(a,uint32(y)+236)
if c==0{goto d
}
A= *_i32(a,uint32(c)+4)
if A&1!=0{goto d
}
ad= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(ad)+12)
ae= *_i32(a,uint32(c)+12)
if f==ae{goto d
}
if A&4==0{goto m
}
n:af= *_i32(a,uint32(c)+8)
Fn13577(m,c,af,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ah)+8)=0
ai= *_i32(a,uint32(l0))
g=ai
goto c
j:p= *_i32(a,uint32(h))
q=8
r=p+q
L=int32(*_u8(a,uint32(p)+16))
if L==q{x=r
goto e
}
e=r
goto k
f:s=int32(*_u8(a,uint32(e)+8))
if s==10{goto o
}
u=e
v=s
p:switch v&255-2{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
case 6:goto w
case 7:goto x
case 8,9,13,15:goto y
case 10:goto z
case 11:goto A
case 12:goto B
case 14:goto C
case 16:goto D
case 17:goto E
default:w=8793884
}
F:b=w
a: *_i32(a,uint32(d))=b
Fn13878(m,8753888,d)
a=m.M
W=m.ExcPending
if W==0{X= *_i32(a,uint32(l0))
g=X
goto c
}
b:return 0
D:w=8787396
goto F
r:b=8879606
goto a
q:b=8905609
goto a
y:base.Wasm_trap_unreachable()
for{}
E:b=8524527
goto a
C:b=9023364
goto a
B:b=9017202
goto a
v:b=8423666
goto a
A:b=8952703
goto a
z:b=8952984
goto a
x:b=8987399
goto a
u:b=8850815
goto a
t:b=8524692
goto a
s:b=8482294
goto a
w:T= *_i32(a,uint32(u))
U= *_i32(a,uint32(T)+16)
V= *_i32(a,uint32(U)+4)
b=V+20
goto a
o:t= *_i32(a,uint32(e))
S=int32(*_u8(a,uint32(t)+16))
u=t+8
v=S
goto p
l:Z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(d)+16)=Z
Fn13876(m,0,9201462,d+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ab)+8)=0
ac= *_i32(a,uint32(l0))
g=ac
goto c
d:aj= *_i32(a,uint32(l1)+12)
ak=m.T0[z].(func(*base.Module,int32)int32)(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
G=l0+aj
*_i32(a,uint32(G)+8)=776
*_i32(a,uint32(G))=ak
am= *_i32(a,uint32(l0))
g=am+28
goto c
m:B= *_i32(a,uint32(c)+16)
if B!=0{goto G
}
C=c
H:j= *_i32(a,uint32(C)+12)
if j!=0{goto I
}
J:if f==0{goto K
}
l=f
L:E=base.B2i32(j==l)
if E==0{goto M
}
g:n=E
h:if n!=0{goto d
}
goto n
G:C=B
goto H
I:k=j
N:if f==k{goto O
}
D= *_i32(a,uint32(k)+8)
if D!=0{k=D
goto N
}
goto J
O:n=1
goto h
K:n=0
goto h
M:F= *_i32(a,uint32(l)+8)
if F!=0{l=F
goto L
}
goto g
goto g
}
func Fn13010(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,g,u,c,v,w,x,y,z,b,A,d,B,h,C,i int32
var D,E,F,e,G,j,H,k,I,J,K,L,l,N,n,O int32
var P,o,p,Q,R,S,q,r,T,s,U,V,f int32
_,_=O,R
*_i32(a,uint32(l0))=l1
t= *_i32(a,uint32(l1)+4)
g=l0+t
u= *_i32(a,uint32(l1)+8)
c=l0+u
v=int32(*_u8(a,uint32(c)+8))
if v==7{goto f
}
Fn13006(m,c,g,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
g:A= *_i32(a,uint32(l1)+8)
d=l0+A
B=int32(*_u8(a,uint32(d)+9))
if B==0{goto b
}
h= *_i32(a,uint32(d))
C= *_i32(a,uint32(h))
i=C-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
D= *_i32(a,uint32(d))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F= *_i32(a,uint32(l1)+4)
e=l0+F
G=int32(*_u8(a,uint32(e)+9))
if G==0{goto c
}
j= *_i32(a,uint32(e))
H= *_i32(a,uint32(j))
k=H-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
I= *_i32(a,uint32(e))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K= *(*int32)(unsafe.Add(a,_consts[32]))
if K!=0{goto h
}
l=int32(*_u8(a,uint32(l1)+27))
if l!=18{goto i
}
if b!=0{goto j
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[86]))
o=P-1
*(*int32)(unsafe.Add(a,_consts[86]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto k
}
l:Q=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if Q==1{s=p
goto d
}
f=p
e:return f
f:w= *_i32(a,uint32(c))
x=Fn13005(m,w,g,l0)
a=m.M
y=m.ExcPending
if y==0{b=x
goto g
}
a:return 0
h:L= *_i32(a,uint32(l0))
return L
d:U=Fn12112(m,l0,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=U
goto e
m:if b==0{goto n
}
R=27830836
S= *(*int32)(unsafe.Add(a,_consts[86]))
q=S-1
*(*int32)(unsafe.Add(a,_consts[86]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto o
}
p:T=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if T!=1{f=r
goto e
}
s=r
goto d
i:if l==34{goto m
}
N= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
n=2
r: *_i32(a,uint32(l0+N)+8)=n
return l1+28
q:n=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[86]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[86]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn13284(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,G,o,H,I,f,J,p,q,r,g,c,h,K,i,j int32
var k,s,t,u,l,v,n,w,x,y,L,N,O,P,Q,R int32
var S,T,U,z,A,V,B,C,b,W,D,X,Y,d int32
var Z,aa,E,ab,F,ac int64
_,_,_=H,L,Q
e=0
Z= *_i64(a,uint32(l1)+8)
if Z==0{goto g
}
h:o= *_i32(a,uint32(l0)+8)
if o&12!=0{goto i
}
f= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(l0)+12)
E= *_i64(a,uint32(l1)+8)
p= *_i32(a,uint32(f+(J|base.I32_wrap_i64(E))<<2))
if p== -1{goto a
}
q=p+f
r= *_i32(a,uint32(q)+24)
if r==l1{d=e
goto b
}
g=q
c=r
j:ab= *_i64(a,uint32(g)+16)
if ab!=E{goto c
}
if c==0{goto c
}
h= *_i32(a,uint32(c)+16)
K= *_i32(a,uint32(l1)+16)
if h!=K{goto c
}
i=0
if h==i{n=i
goto e
}
j=c+20
k=l1+20
s=h
k:t=int32(*_u8(a,uint32(j)))
u=int32(*_u8(a,uint32(k)))
if t==u{goto l
}
n=t-u
e:if n==0{d=e
goto b
}
c:w= *_i32(a,uint32(g)+12)
if w== -1{goto a
}
x=w+f
y= *_i32(a,uint32(x)+24)
if y!=l1{g=x
c=y
goto j
}
d=e
b:return d
g:G= *_i32(a,uint32(l1)+16)
aa=Fn13773(m,l1+20,G)
a=m.M
*_i64(a,uint32(l1)+8)=aa
goto h
d:S=int32(*_u8(a,uint32(l1)+4))
if S&64==0{goto m
}
n:z= *_i32(a,uint32(l0)+20)
A=1
*_i32(a,uint32(l0)+20)=z+A
V= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=V+A
B= *_i32(a,uint32(l0)+16)
C=z<<5
b=B+C
W= *_i32(a,uint32(l0)+12)
F= *_i64(a,uint32(l1)+8)
D=B+(W|base.I32_wrap_i64(F))<<2
X= *_i32(a,uint32(D))
*_i32(a,uint32(b)+12)=X
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b)+16)=F
*_i32(a,uint32(D))=C
ac= *_i64(a,uint32(l2))
Y= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=Y
*_i64(a,uint32(b))=ac
d=b
goto b
a:O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+28)
if uint32(O)<uint32(P){goto d
}
Q=Fn13288(m,l0,0)
a=m.M
R=m.ExcPending
if R!=0{goto f
}
goto d
o:L=Fn13267(m,l0,0)
a=m.M
N=m.ExcPending
if N!=0{goto f
}
goto a
i:if o&8==0{goto o
}
H=Fn13266(m,l0,0)
a=m.M
I=m.ExcPending
if I==0{goto d
}
f:return 0
l:l=1
v=s-l
if v!=0{j=j+l
k=k+l
s=v
goto k
}
n=i
goto e
m:T= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=T+1
U= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=U& -17
goto n
}
func Fn13346(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,l,r,s,n,t,i,c,f,g,u,v,w int32
var x,j,h,y,z,A,B,C,k,d,D,E,F,G,H,I int32
var J,K,L,N,e,O,P,Q int32
_,_,_,_,_,_,_,_=r,w,B,D,F,H,J,L
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+8)=0
l= *(*int32)(unsafe.Add(a,_consts[88]))
if l!=0{goto f
}
i=l0
c=l0+l1
g:if uint32(i)<uint32(c){goto h
}
i:O= *(*int32)(unsafe.Add(a,_consts[88]))
if O!=0{goto j
}
d:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
f:r=m.T0[l].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+8,b+4,l0,l1)
a=m.M
s=m.ExcPending
if s==0{n= *_i32(a,uint32(b)+8)
t= *_i32(a,uint32(b)+4)
i=n
c=n+t
goto g
}
a:return
h:f=i
k:g=int32(*_u8(a,uint32(f)))
if g==32{goto l
}
*_u8(a,uint32(b)+15)=uint8(g)
d= *(*int32)(unsafe.Add(a,_consts[89]))
switch g-38{case 0:goto m
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,23:goto n
case 22:goto o
case 24:goto p
default:}
if g==9{goto q
}
n:J=m.T0[d].(func(*base.Module,int32,int32)int32)(m,b+15,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:e=f+1
c:if uint32(e)<uint32(c){f=e
goto k
}
goto i
l:u=32
*_u8(a,uint32(b)+14)=uint8(u)
v= *(*int32)(unsafe.Add(a,_consts[89]))
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,b+14,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=f+1
if uint32(c)<=uint32(j){e=j
goto c
}
h=j
r:y=int32(*_u8(a,uint32(h)))
if y!=32{e=h
goto c
}
z=32
*_u8(a,uint32(b)+14)=uint8(z)
A= *(*int32)(unsafe.Add(a,_consts[89]))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,b+14,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=h+1
if uint32(k)<uint32(c){h=k
goto r
}
e=k
goto c
q:L=m.T0[d].(func(*base.Module,int32,int32)int32)(m,9718051,4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
m:H=m.T0[d].(func(*base.Module,int32,int32)int32)(m,9359271,5)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
p:F=m.T0[d].(func(*base.Module,int32,int32)int32)(m,9359065,4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
o:D=m.T0[d].(func(*base.Module,int32,int32)int32)(m,9359060,4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:P= *_i32(a,uint32(b)+8)
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
goto d
}
func Fn13375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,e,f,g,h,o,F,b,p,G,H,q,I,r,s,J int32
var K,L,N,t,u,i,v,O,P,Q,w,R,j,k,l,x int32
var S,c,y,T,U,z,V,A,B,W,X,Y,C,D,Z,d int32
var E int32
n=0
e= *_i32(a,uint32(l0)+316)
if l2!=0{goto g
}
if e==0{goto b
}
j=e
k=n
h:l= *_i32(a,uint32(l1+k<<2))
if l==0{d=j
goto c
}
x= *_i32(a,uint32(l)+68)
if x==0{d=j
goto c
}
S= *_i32(a,uint32(l)+64)
c=S
y=x<<5
i:T=int32(*_u8(a,uint32(c+8)))
if T==0{goto d
}
U=int32(*_u8(a,uint32(l5)))
z= *_i32(a,uint32(c))
V= *_i32(a,uint32(z)+4)
A=int32(uint32(V)>>6)
B=1
W=U|A&B
*_u8(a,uint32(l5))=uint8(W)
if(l4^A)&B!=0{goto d
}
X= *_i32(a,uint32(c+24))
Fn13374(m,X,z,l0,0,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:C=32
D=y-C
if D!=0{c=c+C
y=D
goto i
}
Z= *_i32(a,uint32(l0)+316)
d=Z
c:E=k+1
if uint32(E)<uint32(d){j=d
k=E
goto h
}
b:return
g:if e==0{goto b
}
f=n
j:g=f<<2
h= *_i32(a,uint32(l1+g))
if h==0{goto e
}
o= *_i32(a,uint32(h)+68)
if o!=0{goto k
}
l:i=l2+g
v= *_i32(a,uint32(i))
if v==0{goto e
}
Fn13313(m,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(i))
Fn11459(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(i))=0
e:w=f+1
R= *_i32(a,uint32(l0)+316)
if uint32(w)<uint32(R){f=w
goto j
}
goto b
k:F= *_i32(a,uint32(h)+64)
b=F
p=o<<5
m:G=int32(*_u8(a,uint32(b+8)))
if G==0{goto f
}
H=int32(*_u8(a,uint32(l5)))
q= *_i32(a,uint32(b))
I= *_i32(a,uint32(q)+4)
r=int32(uint32(I)>>6)
s=1
J=H|r&s
*_u8(a,uint32(l5))=uint8(J)
if(l4^r)&s!=0{goto f
}
K= *_i32(a,uint32(b+24))
L= *_i32(a,uint32(l2+g))
Fn13374(m,K,q,l0,L,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f:t=32
u=p-t
if u!=0{b=b+t
p=u
goto m
}
goto l
a:return
}
func Fn13469(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s int64
var t,u,d,v,w,x,y,z,A,B,C,c,D,E,F,G int32
var H,b,I,J,e,K int32
f= *_i64(a,uint32(l0))
*(*int64)(unsafe.Add(a,_consts[90]))=f
g= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[91]))=g
h= *_i64(a,uint32(l0)+16)
*(*int64)(unsafe.Add(a,_consts[92]))=h
Fn13757(m,28094044)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i= *_i64(a,uint32(l0)+36)
*(*int64)(unsafe.Add(a,_consts[93]))=i
j= *_i64(a,uint32(l0)+28)
*(*int64)(unsafe.Add(a,_consts[94]))=j
Fn13757(m,28094080)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k= *_i64(a,uint32(l0)+72)
*(*int64)(unsafe.Add(a,_consts[95]))=k
l= *_i64(a,uint32(l0)+64)
*(*int64)(unsafe.Add(a,_consts[96]))=l
d=28094060
Fn13742(m,d,9874,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn13741(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+60)
*(*int32)(unsafe.Add(a,_consts[97]))=x
n= *_i64(a,uint32(l0)+52)
*(*int64)(unsafe.Add(a,_consts[98]))=n
o= *_i64(a,uint32(l0)+44)
*(*int64)(unsafe.Add(a,_consts[99]))=o
y= *_i32(a,uint32(l0)+80)
*(*int32)(unsafe.Add(a,_consts[100]))=y
z= *_i32(a,uint32(l0)+84)
*(*int32)(unsafe.Add(a,_consts[101]))=z
A= *_i32(a,uint32(l0)+24)
*(*int32)(unsafe.Add(a,_consts[102]))=A
B= *_i32(a,uint32(l0)+88)
Fn11821(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[103]))
if c==0{goto b
}
D= *_i32(a,uint32(l0)+100)
if c==D{goto b
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:p= *_i64(a,uint32(l0)+120)
*(*int64)(unsafe.Add(a,_consts[104]))=p
F= *_i32(a,uint32(l0)+92)
*(*int32)(unsafe.Add(a,_consts[105]))=F
q= *_i64(a,uint32(l0)+96)
*(*int64)(unsafe.Add(a,_consts[106]))=q
r= *_i64(a,uint32(l0)+104)
*(*int64)(unsafe.Add(a,_consts[107]))=r
s= *_i64(a,uint32(l0)+112)
*(*int64)(unsafe.Add(a,_consts[88]))=s
G= *_i32(a,uint32(l0)+128)
*(*int32)(unsafe.Add(a,_consts[108]))=G
H= *_i32(a,uint32(l0)+132)
*(*int32)(unsafe.Add(a,_consts[109]))=H
b= *(*int32)(unsafe.Add(a,_consts[110]))
if b!=0{goto d
}
e:return
a:return
d:I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{goto c
}
J= *_i32(a,uint32(b))
e=J-1
*_i32(a,uint32(b))=e
if e!=0{goto c
}
Fn11415(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[110]))=0
goto e
}
func Fn14130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,n,e,x,y,f,h,b,i,o,p,q,r,z,j int64
var k,s,A,t int64
var d,u,v,w,B,C,g,D,E,F int32
_,_=B,D
c=1
d=9
l=0
d:u=int32(*_u8(a,uint32(l0+int32(uint32(d-8)>>3))))
v=1
if int32(uint32(u)>>(uint((d-v)&7)%32))&v!=0{goto e
}
n=0
f:e=n|l
if c==63{goto g
}
if int32(uint32(u)>>(uint(d&7)%32))&1!=0{goto h
}
t=0
i:c=c+2
d=d+2
l=t|e
goto d
j:return-1
e:n=int64(1)<<(uint(c)%64)
goto f
g:w=l1
k:B=28151192
x=m.Gophper.Sig_take(m)
a=m.M
y= *(*int64)(unsafe.Add(a,_consts[111]))
f=x|y
*(*int64)(unsafe.Add(a,_consts[111]))=f
h=e&f
b=3
l:i=b-2
o=int64(1)<<(uint(i)%64)
if h&o!=0{goto m
}
p=int64(2)<<(uint(i)%64)
if h&p!=0{goto n
}
q=int64(4)<<(uint(i)%64)
if h&q!=0{j=b
k=q
goto a
}
r=b+3
if r!=66{b=r
goto l
}
z= *(*int64)(unsafe.Add(a,_consts[112]))
if f&(z|e^-1)==0{goto o
}
Fn14118(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[113]))=27
return-1
p: *(*int32)(unsafe.Add(a,_consts[113]))=6
goto j
o:g=m.Gophper.Sig_wait(m,e,w)
a=m.M
if g<0{goto q
}
if g!=0{w=0
goto k
}
goto p
a: *(*int64)(unsafe.Add(a,_consts[111]))=f&(k^ -1)
return base.I32_wrap_i64(j)
m:j=b-2
k=o
goto a
n:j=b-1
k=p
goto a
b:return 0
q:if g!= -27{goto c
}
s=m.Gophper.Sig_take(m)
a=m.M
if s==0{goto c
}
D=28151192
A= *(*int64)(unsafe.Add(a,_consts[111]))
*(*int64)(unsafe.Add(a,_consts[111]))=A|s
E=0
*(*uint8)(unsafe.Add(a,_consts[114]))=uint8(E)
Fn14118(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[113]))=0-g
return-1
h:t=int64(2)<<(uint(c)%64)
goto i
}
func Fn14214(m*base.Module)int32{a:=m.M
var f,g,h,i,j,k,l int64
var n,o,p,q,d,e,b,c,r int32
f= *(*int64)(unsafe.Add(a,_consts[115]))
*(*int64)(unsafe.Add(a,_consts[116]))=f
g= *(*int64)(unsafe.Add(a,_consts[117]))
*(*int64)(unsafe.Add(a,_consts[118]))=g
h= *(*int64)(unsafe.Add(a,_consts[119]))
*(*int64)(unsafe.Add(a,_consts[120]))=h
i= *(*int64)(unsafe.Add(a,_consts[121]))
*(*int64)(unsafe.Add(a,_consts[122]))=i
j= *(*int64)(unsafe.Add(a,_consts[123]))
*(*int64)(unsafe.Add(a,_consts[124]))=j
k= *(*int64)(unsafe.Add(a,_consts[125]))
*(*int64)(unsafe.Add(a,_consts[126]))=k
l= *(*int64)(unsafe.Add(a,_consts[127]))
*(*int64)(unsafe.Add(a,_consts[128]))=l
n=Fn14215(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
c:p=Fn14216(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
e:return 28151228
a:return 0
b: *(*int32)(unsafe.Add(a,_consts[126]))=28151604
*(*int32)(unsafe.Add(a,_consts[129]))=28151476
*(*int32)(unsafe.Add(a,_consts[128]))=28151348
goto c
d: *(*int32)(unsafe.Add(a,_consts[130]))=28152186
*(*int32)(unsafe.Add(a,_consts[131]))=28152183
*(*int32)(unsafe.Add(a,_consts[122]))=28152055
*(*int32)(unsafe.Add(a,_consts[132]))=28151927
*(*int32)(unsafe.Add(a,_consts[124]))=28151799
*(*int32)(unsafe.Add(a,_consts[133]))=28151671
d=1
*(*uint8)(unsafe.Add(a,_consts[134]))=uint8(d)
e=int32(*(*uint8)(unsafe.Add(a,_consts[135])))
*(*uint8)(unsafe.Add(a,_consts[136]))=uint8(e)
*(*uint8)(unsafe.Add(a,_consts[118]))=uint8(e)
b=int32(*(*uint8)(unsafe.Add(a,_consts[137])))
*(*uint8)(unsafe.Add(a,_consts[138]))=uint8(b)
*(*uint8)(unsafe.Add(a,_consts[116]))=uint8(b)
*(*uint8)(unsafe.Add(a,_consts[139]))=uint8(b)
*(*uint8)(unsafe.Add(a,_consts[140]))=uint8(b)
c=int32(*(*uint8)(unsafe.Add(a,_consts[141])))
*(*uint8)(unsafe.Add(a,_consts[142]))=uint8(c)
*(*uint8)(unsafe.Add(a,_consts[143]))=uint8(c)
*(*uint8)(unsafe.Add(a,_consts[144]))=uint8(c)
*(*uint8)(unsafe.Add(a,_consts[145]))=uint8(c)
*(*uint8)(unsafe.Add(a,_consts[146]))=uint8(d)
r=257
*(*uint16)(unsafe.Add(a,_consts[147]))=uint16(r)
goto e
}
func Fn14258(m*base.Module,l0 int32){a:=m.M
var s,t,f,h,c,i,j,d,u,v,w,x,y,e,k,z int32
var g,A,B,l,n,b,C,o,D,p,q,r,E,F,G,H int32
var I,J int64
_=G
*(*int32)(unsafe.Add(a,_consts[148]))=0
s= *(*int32)(unsafe.Add(a,_consts[149]))
if s!=0{goto c
}
d:if l0==0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[150]))
k= *(*int32)(unsafe.Add(a,_consts[151]))
if e==k{goto a
}
*(*int32)(unsafe.Add(a,_consts[150]))=k
Fn14253(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[150]))=e
g= *(*int32)(unsafe.Add(a,_consts[152]))
if g<=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[153]))
B= *(*int32)(unsafe.Add(a,_consts[154]))
l= *(*int32)(unsafe.Add(a,_consts[155]))
n=g
b=l
f:if B<=e{goto g
}
C= *_i32(a,uint32(A+e<<2))
o=C
h:D= *_i32(a,uint32(b))
if o!=D{goto i
}
q=g-1
*(*int32)(unsafe.Add(a,_consts[152]))=q
I= *_i64(a,uint32(b+4))
*(*int64)(unsafe.Add(a,_consts[156]))=I
r=l+q*12
J= *_i64(a,uint32(r))
*_i64(a,uint32(b))=J
E= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b+8))=E
a:return
j:F= *(*int32)(unsafe.Add(a,_consts[157]))
G=Fn37951(m,9722571,24,1,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
c:t= *(*int32)(unsafe.Add(a,_consts[158]))
Fn38023(m,t)
a=m.M
f=1
h= *(*int32)(unsafe.Add(a,_consts[159]))
c=Fn37997(m,h)
a=m.M
i=c+f
if uint32(i)<=uint32(f){goto k
}
j=i
l:d=Fn38022(m,j)
a=m.M
if d==0{goto j
}
if c!=0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[158]))=d
u=0
*_u8(a,uint32(c+d))=uint8(u)
goto d
k:j=f
goto l
m:base.MemoryCopy(m,d,h,c)
goto n
e:v= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[150]))=v
w= *(*int32)(unsafe.Add(a,_consts[160]))
x= *(*int32)(unsafe.Add(a,_consts[161]))
Fn14251(m,w,x)
a=m.M
y=m.ExcPending
if y==0{return
}
b:return
g:o=0
goto h
i:p=n-1
if p==0{goto a
}
n=p
b=b+12
goto f
}
func Fn14373(m*base.Module,l0 int32){a:=m.M
var f,g,h,D,b,E,i,j,k,l,n,o,F,p,q,r int32
var s,t,u,v,w,d,x,y,z,A,B,e int32
var c,C int64
f= *_i32(a,uint32(l0)+88)
if f!=0{goto d
}
e: *_i32(a,uint32(l0)+96)=0
*_i64(a,uint32(l0)+88)=0
g= *_i32(a,uint32(l0)+68)
if g!=0{goto f
}
g: *_i32(a,uint32(l0)+76)=0
*_i64(a,uint32(l0)+68)=0
h= *_i32(a,uint32(l0)+144)
D= *_i32(a,uint32(l0)+148)
if h!=D{goto h
}
i:p=l0+136
q= *_i32(a,uint32(l0)+136)
if q!=0{goto j
}
k:C=0
*_i64(a,uint32(p)+8)=C
*_i64(a,uint32(p))=C
r= *_i32(a,uint32(l0)+160)
if r!=0{goto l
}
m: *_i32(a,uint32(l0)+168)=0
*_i64(a,uint32(l0)+160)=0
s= *_i32(a,uint32(l0)+180)
if s!=0{goto n
}
o: *_i32(a,uint32(l0)+188)=0
*_i64(a,uint32(l0)+180)=0
t= *_i32(a,uint32(l0)+192)
if t!=0{goto p
}
q: *_i32(a,uint32(l0)+200)=0
*_i64(a,uint32(l0)+192)=0
u= *_i32(a,uint32(l0)+208)
if u!=0{goto r
}
s: *_i32(a,uint32(l0)+216)=0
*_i64(a,uint32(l0)+208)=0
v= *_i32(a,uint32(l0)+220)
w= *_i32(a,uint32(l0)+228)
if v!=w{goto t
}
e=v
u:if e!=0{goto v
}
w:base.MemoryFill(m,l0,int32(0),int32(248))
return
d:Fn38023(m,f)
a=m.M
goto e
f:Fn38023(m,g)
a=m.M
goto g
h:b=h
x: *_i32(a,uint32(l0)+144)=b+40
E= *_i32(a,uint32(b))
switch E-4{case 0:goto y
default:case 14,15,17:goto z
case 16:goto A
}
b:c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
o= *_i32(a,uint32(l0)+144)
F= *_i32(a,uint32(l0)+148)
if o!=F{b=o
goto x
}
goto i
c:Fn38023(m,n)
a=m.M
goto b
a:l= *_i32(a,uint32(b)+8)
if l==0{goto b
}
n=l
goto c
z:k= *_i32(a,uint32(b)+4)
if k==0{goto b
}
n=k
goto c
A:j= *_i32(a,uint32(b)+4)
if j==0{goto a
}
Fn38023(m,j)
a=m.M
goto a
y:i= *_i32(a,uint32(b)+4)
if i==0{goto a
}
Fn38023(m,i)
a=m.M
goto a
j:Fn38023(m,q)
a=m.M
goto k
l:Fn38023(m,r)
a=m.M
goto m
n:Fn38023(m,s)
a=m.M
goto o
p:Fn38023(m,t)
a=m.M
goto q
r:Fn38023(m,u)
a=m.M
goto s
t:d=w
B:x=d-8
*_i32(a,uint32(l0)+228)=x
y= *_i32(a,uint32(d-4))
z= *_i32(a,uint32(x))
if z!=0{goto C
}
D:if y!=0{goto E
}
F:A= *_i32(a,uint32(l0)+220)
B= *_i32(a,uint32(l0)+228)
if A!=B{d=B
goto B
}
e=A
goto u
C:Fn38023(m,z)
a=m.M
goto D
E:Fn38023(m,y)
a=m.M
goto F
v:Fn38023(m,e)
a=m.M
goto w
}
func Fn14508(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,x,y,z,A,s,i,j,k,l,n,o,p,t,b,d int32
var e,f,g,h,q,u,B,C,D,E,F,G,v,r,H,w int32
var I int32
c=0
x=m.G0
y=m.G4
if x-y<65536{goto h
}
z=m.G0
m.G0=z-32
A= *_i32(a,uint32(l0)+uint32(_consts[162]))
if A&-2!=2{goto c
}
s= *_i32(a,uint32(l1)+20)
if s==0{goto b
}
i=c
j=c
k=c
l=c
n=c
o=s
p=c
i:t= *_i32(a,uint32(o)+4)
if t!=0{goto j
}
d=i
e=j
f=k
g=l
h=n
q=p
k:u= *_i32(a,uint32(o))
if u!=0{i=d
j=e
k=f
l=g
n=h
o=u
p=q
goto i
}
if q==1{goto l
}
if h!=1{goto d
}
m:Fn14610(m,l0,l1,750)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g!=1{goto e
}
n:Fn14610(m,l0,l1,751)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f!=1{goto f
}
o:Fn14610(m,l0,l1,753)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e!=1{goto g
}
p:Fn14610(m,l0,l1,752)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d!=1{goto b
}
q:Fn14610(m,l0,l1,754)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:v= *_i32(a,uint32(l1)+12)
if v==0{goto c
}
r=v
r:Fn14508(m,l0,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
w= *_i32(a,uint32(r)+8)
if w!=0{r=w
goto r
}
c:I=m.G0
m.G0=I+32
return
h:base.Wasm_trap_unreachable()
for{}
j:b= *_i32(a,uint32(t))
d=i+base.B2i32(b==110)
e=j+base.B2i32(b==112)
f=k+base.B2i32(b==111)+base.B2i32(b==96)
g=l+base.B2i32(b==98)+base.B2i32(b==106)
h=n+base.B2i32(b==113)+base.B2i32(b==107)
q=p+base.B2i32(b==109)+base.B2i32(b==105)
goto k
g:if d==1{goto q
}
goto b
f:if e==1{goto p
}
goto g
e:if f==1{goto o
}
goto f
d:if g==1{goto n
}
goto e
l:Fn14610(m,l0,l1,749)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h==1{goto m
}
goto d
a:return
}
func Fn14787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b7,aA,b8,t,u,v,w,x,b9,k,Z,y,aB,z,A,B int32
var aC,ca,b,C,d,aD,cb,D,aE,cc,E,aF,cd,F,aG,ce int32
var aH,cf,aI,cg,aJ,ch,G,aK,ci,aL,cj,aM,ck,aN,cl,aO int32
var cm,aP,cn,aQ,co,aR,cp,aS,cq,aT,aU,f,aV,aW,aa,aX int32
var cr,aY,cs,ab,aZ,a0,a1,h,ct,l,a2,cu,n,cv,a3,cw int32
var cx,a4,cy,cz,a5,cA,a6,a7,ac,ad,o,cB,cC,cD,cE,ae int32
var af,a8,ag,a9,ah,cF,cG,ba,bb,ai,cH,bc,cI,bd,be,aj int32
var bf,H,cJ,bg,bh,bi,I,bj,ak,i,bk,bl,bm,bn,al,am int32
var an,J,ao,bo,bp,ap,aq,bq,br,ar,bs,bt,bu,bv,cK,K int32
var L,N,O,P,cL,p,as,Q,bw,R,S,T,bx,cM,c,U int32
var e,by,cN,V,bz,cO,W,bA,cP,X,bB,cQ,bC,cR,bD,cS int32
var bE,cT,Y,bF,cU,bG,cV,bH,cW,bI,cX,bJ,cY,bK,cZ,bL int32
var c0,bM,c1,bN,c2,bO,bP,g,bQ,bR,at,bS,c3,bT,c4,au int32
var bU,bV,bW,j,c5,q,bX,c6,r,c7,bY,c8,c9,bZ,da,db int32
var b0,dc,b1,b2,av,aw,s,dd,de,df,dg,ax,ay,b3,az,b4 int32
var b5,dh,b6 int32
if l4&3!=0{goto d
}
if uint32(l5)<4096{goto e
}
b7= *_i32(a,uint32(l1))
if uint32(b7)<=254{goto f
}
*_i32(a,uint32(l1))=255
if uint32(l3)<=1499{goto g
}
bv=0
cK= *_i32(a,uint32(l1))
K=cK<<2+4
if l3==bv{goto h
}
L=l2+l3
base.MemoryFill(m,l4,int32(0),int32(4096))
if l3<20{goto i
}
N=l4+3072
O=l4+2048
P=l4+1024
cL= *_i32(a,uint32(l2))
p=cL
as=bv
j:Q=l2+as
bw=4
R= *_i32(a,uint32(Q+bw))
S=255
T=2
bx=l4+p&S<<(uint(T)%32)
cM= *_i32(a,uint32(bx))
c=1
*_i32(a,uint32(bx))=cM+c
U=6
e=1020
by=P+int32(uint32(p)>>(uint(U)%32))&e
cN= *_i32(a,uint32(by))
*_i32(a,uint32(by))=cN+c
V=14
bz=O+int32(uint32(p)>>(uint(V)%32))&e
cO= *_i32(a,uint32(bz))
*_i32(a,uint32(bz))=cO+c
W=22
bA=N+int32(uint32(p)>>(uint(W)%32))&e
cP= *_i32(a,uint32(bA))
*_i32(a,uint32(bA))=cP+c
X= *_i32(a,uint32(Q+8))
bB=l4+R&S<<(uint(T)%32)
cQ= *_i32(a,uint32(bB))
*_i32(a,uint32(bB))=cQ+c
bC=P+int32(uint32(R)>>(uint(U)%32))&e
cR= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=cR+c
bD=O+int32(uint32(R)>>(uint(V)%32))&e
cS= *_i32(a,uint32(bD))
*_i32(a,uint32(bD))=cS+c
bE=N+int32(uint32(R)>>(uint(W)%32))&e
cT= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=cT+c
Y= *_i32(a,uint32(Q+12))
bF=l4+X&S<<(uint(T)%32)
cU= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=cU+c
bG=P+int32(uint32(X)>>(uint(U)%32))&e
cV= *_i32(a,uint32(bG))
*_i32(a,uint32(bG))=cV+c
bH=O+int32(uint32(X)>>(uint(V)%32))&e
cW= *_i32(a,uint32(bH))
*_i32(a,uint32(bH))=cW+c
bI=N+int32(uint32(X)>>(uint(W)%32))&e
cX= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=cX+c
bJ=16
cY= *_i32(a,uint32(Q+bJ))
bK=l4+Y&S<<(uint(T)%32)
cZ= *_i32(a,uint32(bK))
*_i32(a,uint32(bK))=cZ+c
bL=P+int32(uint32(Y)>>(uint(U)%32))&e
c0= *_i32(a,uint32(bL))
*_i32(a,uint32(bL))=c0+c
bM=O+int32(uint32(Y)>>(uint(V)%32))&e
c1= *_i32(a,uint32(bM))
*_i32(a,uint32(bM))=c1+c
bN=N+int32(uint32(Y)>>(uint(W)%32))&e
c2= *_i32(a,uint32(bN))
*_i32(a,uint32(bN))=c2+c
bO=as+bJ
bP=l2+bO
if uint32(bP+bw)<uint32(L-15){p=cY
as=bO
goto j
}
g=bP
k:if uint32(L)<=uint32(g){goto a
}
bQ=L-g
bR=bQ&3
if bR!=0{goto l
}
bW=g
m:if 4294967292<uint32(g-L){goto a
}
j=bW
n:c5=int32(*_u8(a,uint32(j)))
q=2
bX=l4+c5<<(uint(q)%32)
c6= *_i32(a,uint32(bX))
r=1
*_i32(a,uint32(bX))=c6+r
c7=int32(*_u8(a,uint32(j+r)))
bY=l4+c7<<(uint(q)%32)
c8= *_i32(a,uint32(bY))
*_i32(a,uint32(bY))=c8+r
c9=int32(*_u8(a,uint32(j+q)))
bZ=l4+c9<<(uint(q)%32)
da= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=da+r
db=int32(*_u8(a,uint32(j+3)))
b0=l4+db<<(uint(q)%32)
dc= *_i32(a,uint32(b0))
*_i32(a,uint32(b0))=dc+r
b1=j+4
if b1!=g+bQ{j=b1
goto n
}
a:b2=0
av=b2
aw=b2
o:s=l4+aw
dd= *_i32(a,uint32(s))
de= *_i32(a,uint32(s+3072))
df= *_i32(a,uint32(s+2048))
dg= *_i32(a,uint32(s+1024))
ax=dd+(de+(df+dg))
*_i32(a,uint32(s))=ax
if uint32(av)<uint32(ax){goto p
}
ay=av
q:b3=aw+4
if b3!=1024{av=ay
aw=b3
goto o
}
az=l4+1020
b4=256
r:b5=b4-1
dh= *_i32(a,uint32(az))
if dh==0{az=az-4
b4=b5
goto r
}
*_i32(a,uint32(l1))=b5
if K!=0{goto s
}
t:b6=ay
u:return b6
d:return-1
e:return-66
f:aA=0
b8= *_i32(a,uint32(l1))
t=b8<<2+4
if l3==aA{goto v
}
u=l2+l3
base.MemoryFill(m,l4,int32(0),int32(4096))
if l3<20{goto w
}
v=l4+3072
w=l4+2048
x=l4+1024
b9= *_i32(a,uint32(l2))
k=b9
Z=aA
x:y=l2+Z
aB=4
z= *_i32(a,uint32(y+aB))
A=255
B=2
aC=l4+k&A<<(uint(B)%32)
ca= *_i32(a,uint32(aC))
b=1
*_i32(a,uint32(aC))=ca+b
C=6
d=1020
aD=x+int32(uint32(k)>>(uint(C)%32))&d
cb= *_i32(a,uint32(aD))
*_i32(a,uint32(aD))=cb+b
D=14
aE=w+int32(uint32(k)>>(uint(D)%32))&d
cc= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=cc+b
E=22
aF=v+int32(uint32(k)>>(uint(E)%32))&d
cd= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=cd+b
F= *_i32(a,uint32(y+8))
aG=l4+z&A<<(uint(B)%32)
ce= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=ce+b
aH=x+int32(uint32(z)>>(uint(C)%32))&d
cf= *_i32(a,uint32(aH))
*_i32(a,uint32(aH))=cf+b
aI=w+int32(uint32(z)>>(uint(D)%32))&d
cg= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=cg+b
aJ=v+int32(uint32(z)>>(uint(E)%32))&d
ch= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=ch+b
G= *_i32(a,uint32(y+12))
aK=l4+F&A<<(uint(B)%32)
ci= *_i32(a,uint32(aK))
*_i32(a,uint32(aK))=ci+b
aL=x+int32(uint32(F)>>(uint(C)%32))&d
cj= *_i32(a,uint32(aL))
*_i32(a,uint32(aL))=cj+b
aM=w+int32(uint32(F)>>(uint(D)%32))&d
ck= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=ck+b
aN=v+int32(uint32(F)>>(uint(E)%32))&d
cl= *_i32(a,uint32(aN))
*_i32(a,uint32(aN))=cl+b
aO=16
cm= *_i32(a,uint32(y+aO))
aP=l4+G&A<<(uint(B)%32)
cn= *_i32(a,uint32(aP))
*_i32(a,uint32(aP))=cn+b
aQ=x+int32(uint32(G)>>(uint(C)%32))&d
co= *_i32(a,uint32(aQ))
*_i32(a,uint32(aQ))=co+b
aR=w+int32(uint32(G)>>(uint(D)%32))&d
cp= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=cp+b
aS=v+int32(uint32(G)>>(uint(E)%32))&d
cq= *_i32(a,uint32(aS))
*_i32(a,uint32(aS))=cq+b
aT=Z+aO
aU=l2+aT
if uint32(aU+aB)<uint32(u-15){k=cm
Z=aT
goto x
}
f=aU
y:if uint32(u)<=uint32(f){goto b
}
aV=u-f
aW=aV&3
if aW!=0{goto z
}
a1=f
A:if 4294967292<uint32(f-u){goto b
}
h=a1
B:ct=int32(*_u8(a,uint32(h)))
l=2
a2=l4+ct<<(uint(l)%32)
cu= *_i32(a,uint32(a2))
n=1
*_i32(a,uint32(a2))=cu+n
cv=int32(*_u8(a,uint32(h+n)))
a3=l4+cv<<(uint(l)%32)
cw= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=cw+n
cx=int32(*_u8(a,uint32(h+l)))
a4=l4+cx<<(uint(l)%32)
cy= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=cy+n
cz=int32(*_u8(a,uint32(h+3)))
a5=l4+cz<<(uint(l)%32)
cA= *_i32(a,uint32(a5))
*_i32(a,uint32(a5))=cA+n
a6=h+4
if a6!=f+aV{h=a6
goto B
}
b:a7=0
ac=a7
ad=a7
C:o=l4+ad
cB= *_i32(a,uint32(o))
cC= *_i32(a,uint32(o+3072))
cD= *_i32(a,uint32(o+2048))
cE= *_i32(a,uint32(o+1024))
ae=cB+(cC+(cD+cE))
*_i32(a,uint32(o))=ae
if uint32(ac)<uint32(ae){goto D
}
af=ac
E:a8=ad+4
if a8!=1024{ac=af
ad=a8
goto C
}
ag=l4+1020
a9=256
F:ah=a9-1
cF= *_i32(a,uint32(ag))
if cF==0{ag=ag-4
a9=ah
goto F
}
cG= *_i32(a,uint32(l1))
if uint32(cG)<uint32(ah){ba= -48
goto c
}
*_i32(a,uint32(l1))=ah
if t!=0{goto G
}
H:bb=af
I:return bb
c:bb=ba
goto I
v:if t!=0{goto J
}
K: *_i32(a,uint32(l1))=0
ba=0
goto c
J:base.MemoryFill(m,l0,int32(0),t)
goto K
w:f=l2
goto y
z:aa=f
aX=aW
L:cr=int32(*_u8(a,uint32(aa)))
aY=l4+cr<<2
cs= *_i32(a,uint32(aY))
ab=1
*_i32(a,uint32(aY))=cs+ab
aZ=aa+ab
a0=aX-ab
if a0!=0{aa=aZ
aX=a0
goto L
}
a1=aZ
goto A
D:af=ae
goto E
G:base.MemoryCopy(m,l0,l4,t)
goto H
g:base.MemoryFill(m,l0,int32(0),int32(1024))
if l3==0{bu=0
*_i32(a,uint32(l1))=bu
return bu
}
ai=l2
M:cH=int32(*_u8(a,uint32(ai)))
bc=l0+cH<<2
cI= *_i32(a,uint32(bc))
bd=1
*_i32(a,uint32(bc))=cI+bd
be=ai+bd
if uint32(be)<uint32(l2+l3){ai=be
goto M
}
aj=l0+1020
bf=257
N:H=bf-1
cJ= *_i32(a,uint32(aj))
if cJ==0{aj=aj-4
bf=H
goto N
}
bg=H-1
*_i32(a,uint32(l1))=bg
bh=3
bi=H&bh
I=0
if uint32(bh)<=uint32(bg){goto O
}
bo=I
bp=I
P:ap=bp
aq=l0+bo<<2
bq=bi
Q:br= *_i32(a,uint32(aq))
if uint32(ap)<uint32(br){goto R
}
ar=ap
S:bs=bq-1
if bs!=0{ap=ar
aq=aq+4
bq=bs
goto Q
}
bt=ar
T:return bt
O:bj=I
ak=I
i=l0
U:bk= *_i32(a,uint32(i+12))
bl= *_i32(a,uint32(i+8))
bm= *_i32(a,uint32(i+4))
bn= *_i32(a,uint32(i))
if uint32(ak)<uint32(bn){goto V
}
al=ak
W:if uint32(al)<uint32(bm){goto X
}
am=al
Y:if uint32(am)<uint32(bl){goto Z
}
an=am
aa:if uint32(an)<uint32(bk){goto ab
}
J=an
ac:ao=bj+4
if H&-4!=ao{bj=ao
ak=J
i=i+16
goto U
}
if bi==0{bt=J
goto T
}
bo=ao
bp=J
goto P
V:al=bn
goto W
X:am=bm
goto Y
Z:an=bl
goto aa
ab:J=bk
goto ac
R:ar=br
goto S
ad:b6=0
goto u
h:if K!=0{goto ae
}
af: *_i32(a,uint32(l1))=0
goto ad
ae:base.MemoryFill(m,l0,int32(0),K)
goto af
i:g=l2
goto k
l:at=g
bS=bR
ag:c3=int32(*_u8(a,uint32(at)))
bT=l4+c3<<2
c4= *_i32(a,uint32(bT))
au=1
*_i32(a,uint32(bT))=c4+au
bU=at+au
bV=bS-au
if bV!=0{at=bU
bS=bV
goto ag
}
bW=bU
goto m
p:ay=ax
goto q
s:base.MemoryCopy(m,l0,l4,K)
goto t
}
func Fn15419(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,l,n,e,o,p,q,r,h,f,b,x,y,z,A,B int32
var C,i,j,D,E,c,s,F,t,u,v,k,w,d,G,H int32
var I,J,K,L int32
_,_=I,K
g=0
if l0==g{goto a
}
if l1==0{goto a
}
l= *_i32(a,uint32(l1)+4)
if l==18{goto a
}
n= *_i32(a,uint32(l0)+12)
if n==0{goto f
}
e=n
g:o= *_i32(a,uint32(e)+4)
p=1
q=base.B2i32(o!=p)
if o==p{goto h
}
r= *_i32(a,uint32(e)+24)
if r!=0{e=r
goto g
}
h=q
f=g
d:if l1!=f{goto i
}
a:return
f:h=1
f=g
goto d
h:h=q
f=e
goto d
i:b= *_i32(a,uint32(l1)+20)
if b!=0{goto j
}
k:i= *_i32(a,uint32(l1)+28)
j= *_i32(a,uint32(l1)+24)
if j!=0{goto l
}
m:if i!=0{goto n
}
o: *_i64(a,uint32(l1)+24)=0
D=Fn15390(m,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D<0{goto a
}
*_i32(a,uint32(l1)+20)=l0
if h!=0{goto p
}
K=Fn15402(m,f,l1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto a
j:if l==2{goto q
}
z= *_i32(a,uint32(b)+12)
if l1==z{goto r
}
s:B= *_i32(a,uint32(b)+16)
if B!=l1{goto c
}
C= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+16)=C
c: *_i32(a,uint32(l1)+20)=0
goto k
q:x= *_i32(a,uint32(b)+44)
if x!=l1{goto c
}
y= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+44)=y
goto c
r:A= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+12)=A
goto s
l: *_i32(a,uint32(j)+28)=i
goto m
n: *_i32(a,uint32(i)+24)=j
goto o
b:return
p:c= *_i32(a,uint32(l0)+12)
if c==0{goto t
}
s= *_i32(a,uint32(c)+4)
if s==18{goto a
}
if l1==c{goto a
}
F= *_i32(a,uint32(l1)+4)
if F==18{goto a
}
if s==2{goto e
}
t= *_i32(a,uint32(c)+20)
if t==0{goto e
}
u= *_i32(a,uint32(t)+16)
if u!=0{goto u
}
v=c
v:d=v
w:if l1==d{goto a
}
G= *_i32(a,uint32(d)+32)
H= *_i32(a,uint32(d)+20)
I=Fn15395(m,G,l1,H,d,0,1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
return
t: *_i32(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0)+12)=l1
return
e:k=c
x:w= *_i32(a,uint32(k)+24)
if w!=0{k=w
goto x
}
d=k
goto w
u:v=u
goto v
}
func Fn15539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,I,J,K,t,L,N,O,u,P,v,Q,w,R,e,l int32
var S,T,n,x,U,y,V,W,z,b,f,X,Y,g,h,A int32
var B,Z,aa,o,ab,ac,p,c,ad,C,ae,D,af,ag,E,q int32
var F,r,s,ah,ai,i,G,j,d,k,aj int32
H=m.G0
I=m.G4
if H-I<65536{goto k
}
J=m.G0
m.G0=J-32
if l0==0{goto b
}
K= *_i32(a,uint32(l0)+28)
if K!=0{goto b
}
if l1<0{goto l
}
t=2
L= *_i32(a,uint32(l0)+16)
N=Fn15083(m,L,l2,l1)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if N!=0{d=t
goto a
}
u=l0+16
P= *_i32(a,uint32(l0)+12)
if P!=0{goto m
}
W= *_i32(a,uint32(l0)+4)
if W==0{j=l1
goto e
}
z=u
n:b= *_i32(a,uint32(z))
if b==0{goto o
}
f=0
if b==f{g=f
goto g
}
X=int32(*_u8(a,uint32(b)+20))
if X&3!=0{g=f
goto g
}
Y= *_i32(a,uint32(b)+8)
g=Y
g:if uint32(g)<4000{j=f
goto e
}
h=g
A=0
p:B=1
if 2147483646<uint32(h){d=B
goto a
}
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(l0))
o=0
if b==o{p=o
goto h
}
ab=int32(*_u8(a,uint32(b)+20))
if ab&3!=0{p=o
goto h
}
ac= *_i32(a,uint32(b))
p=ac
h:c=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,aa,p,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
if c<0{goto q
}
if uint32(h)<=uint32(c-1){d=B
goto a
}
if b==0{goto d
}
if c==0{goto d
}
ae= *_i32(a,uint32(b)+20)
if ae&3!=0{goto d
}
D= *_i32(a,uint32(b)+8)
if uint32(D)<uint32(c){goto d
}
*_i32(a,uint32(b)+8)=D-c
af= *_i32(a,uint32(b))
*_i32(a,uint32(b))=af+c
ag= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ag-c
d:E= *_i32(a,uint32(l0)+24)
q=c+E
if base.B2i32(E<0)^base.B2i32(q<c)!=0{goto r
}
F=q
s: *_i32(a,uint32(l0)+24)=F
r=c+A
s=0
if b==s{i=s
goto i
}
ah=int32(*_u8(a,uint32(b)+20))
if ah&3!=0{i=s
goto i
}
ai= *_i32(a,uint32(b)+8)
i=ai
i:if 3999<uint32(i){h=i
A=r
goto p
}
if r<0{goto t
}
G=r
u:j=G
e:k=j
f:aj=m.G0
m.G0=aj+32
return k
k:base.Wasm_trap_unreachable()
for{}
b:k= -1
goto f
l:k=0
goto f
a: *_i32(a,uint32(l0)+28)=d
goto b
c:return 0
m:v=l0+20
Q= *_i32(a,uint32(l0)+20)
if Q==0{goto v
}
w:e=0
l= *_i32(a,uint32(u))
if l==e{n=e
goto j
}
S=int32(*_u8(a,uint32(l)+20))
if S&3!=0{n=e
goto j
}
T= *_i32(a,uint32(l)+8)
n=T
j:if 256<=uint32(n){goto x
}
y=e
y:V= *_i32(a,uint32(l0)+4)
if V!=0{z=v
goto n
}
j=y
goto e
v:w=Fn15070(m,4000)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
*_i32(a,uint32(v))=w
if w==0{d=t
goto a
}
goto w
x:x=Fn15127(m,l0,0)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if x<0{goto b
}
y=x
goto y
o:k=0
goto f
q:if c== -1{goto z
}
C=0-c
A:d=C
goto a
z:C=1546
goto A
r:F=q>>31^ -2147483648
goto s
t:G=2147483647
goto u
}
func Fn15849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aR,aS,aT,b,c,Y,Z,aU,u,aa,v,w,ab,aV,ac,j int32
var aW,x,ad,y,z,ae,aX,af,k,aY,aZ,a0,A,ag,B,C int32
var ah,a1,ai,l,a2,D,aj,E,F,ak,a3,al,n,d,a4,am int32
var o,an,a5,ao,f,ap,aq,G,ar,a6,g,p,H,I,J,as int32
var a7,at,au,av,K,a8,L,N,aw,a9,ax,h,ba,bb,ay,bc int32
var bd,be,bf,O,az,P,Q,aA,bg,aB,q,bh,R,aC,S,T int32
var aD,bi,aE,r,U,aF,aG,V,aH,W,X,aI,bj,aJ,s,aK int32
var aL,t,bk,aM,aN,bl,bm,bn,aO,i,bo,bp,bq,aP,e,aQ int32
var br int32
aR=m.G0
aS=m.G4
if aR-aS<65536{goto s
}
aT=m.G0
m.G0=aT-32
if l0==0{goto t
}
b=l0
c=0
u:Y= *_i32(a,uint32(b)+36)
Z= *_i32(a,uint32(b)+24)
if l1==0{goto v
}
if Y==0{goto a
}
a0= *_i32(a,uint32(b)+4)
if a0!=1{goto a
}
A= *_i32(a,uint32(b)+8)
ag=8928886
if A==ag{goto w
}
if A==0{goto x
}
B=A
C=ag
y:ah=int32(*_u8(a,uint32(B)))
a1=int32(*_u8(a,uint32(C)))
if ah!=a1{goto z
}
ai=1
if ah!=0{B=B+ai
C=C+ai
goto y
}
l=1
f:if l==0{goto a
}
a2= *_i32(a,uint32(b)+36)
D= *_i32(a,uint32(a2)+8)
aj=9433137
if D==aj{goto A
}
if D==0{goto B
}
E=D
F=aj
C:ak=int32(*_u8(a,uint32(E)))
a3=int32(*_u8(a,uint32(F)))
if ak!=a3{goto D
}
al=1
if ak!=0{E=E+al
F=F+al
goto C
}
n=1
g:if n==0{goto a
}
d=Fn15438(m,b,8939413)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
am=0
if d==am{goto h
}
o=am
E:an=d+o
a5=int32(*_u8(a,uint32(an)))
ao=a5-9
if 23<uint32(ao){goto o
}
if int32(1)<<(uint(ao)%32)&8388627==0{goto o
}
o=o+1
goto E
s:base.Wasm_trap_unreachable()
for{}
p:br=m.G0
m.G0=br+32
return aQ
t:aQ=0
goto p
F:aQ=e
goto p
c:if Z!=0{b=Z
c=e
goto u
}
goto F
a:be= *_i32(a,uint32(b)+36)
if be==0{e=c
goto c
}
bf= *_i32(a,uint32(b)+4)
if bf!=1{e=c
goto c
}
O= *_i32(a,uint32(b)+8)
az=8968106
if O==az{goto G
}
if O==0{goto H
}
P=O
Q=az
I:aA=int32(*_u8(a,uint32(P)))
bg=int32(*_u8(a,uint32(Q)))
if aA!=bg{goto J
}
aB=1
if aA!=0{P=P+aB
Q=Q+aB
goto I
}
q=1
i:if q==0{e=c
goto c
}
bh= *_i32(a,uint32(b)+36)
R= *_i32(a,uint32(bh)+8)
aC=9433137
if R==aC{goto K
}
if R==0{goto L
}
S=R
T=aC
M:aD=int32(*_u8(a,uint32(S)))
bi=int32(*_u8(a,uint32(T)))
if aD!=bi{goto N
}
aE=1
if aD!=0{S=S+aE
T=T+aE
goto M
}
r=1
j:if r==0{e=c
goto c
}
U= *_i32(a,uint32(b)+52)
if U==0{i=c
goto d
}
aF= *_i32(a,uint32(U)+8)
if aF==0{i=c
goto d
}
aG= *_i32(a,uint32(aF)+12)
if aG==0{i=c
goto d
}
V= *_i32(a,uint32(aG)+8)
aH=8682687
if V==aH{goto O
}
if V==0{goto P
}
W=V
X=aH
Q:aI=int32(*_u8(a,uint32(W)))
bj=int32(*_u8(a,uint32(X)))
if aI!=bj{goto R
}
aJ=1
if aI!=0{W=W+aJ
X=X+aJ
goto Q
}
s=1
k:if s==0{i=c
goto d
}
aK= *_i32(a,uint32(U)+8)
if aK==0{goto q
}
aL= *_i32(a,uint32(aK)+12)
if aL==0{goto q
}
t=aL
S:bk= *_i32(a,uint32(t)+4)
if bk==1{goto T
}
aM= *_i32(a,uint32(t)+24)
if aM!=0{t=aM
goto S
}
q:aN=0
U:bl= *_i32(a,uint32(aN)+12)
bm=Fn15849(m,bl,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if bm!=0{goto V
}
aO=c
W:i=aO
d:bo= *_i32(a,uint32(b)+12)
bp=Fn15849(m,bo,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if bp!=0{goto X
}
aP=i
Y:e=aP
goto c
v:if Y==0{goto a
}
aU= *_i32(a,uint32(b)+4)
if aU!=1{goto a
}
u= *_i32(a,uint32(b)+8)
aa=8471742
if u==aa{goto Z
}
if u==0{goto aa
}
v=u
w=aa
ab:ab=int32(*_u8(a,uint32(v)))
aV=int32(*_u8(a,uint32(w)))
if ab!=aV{goto ac
}
ac=1
if ab!=0{v=v+ac
w=w+ac
goto ab
}
j=1
l:if j==0{goto a
}
aW= *_i32(a,uint32(b)+36)
x= *_i32(a,uint32(aW)+8)
ad=9433137
if x==ad{goto ad
}
if x==0{goto ae
}
y=x
z=ad
af:ae=int32(*_u8(a,uint32(y)))
aX=int32(*_u8(a,uint32(z)))
if ae!=aX{goto ag
}
af=1
if ae!=0{y=y+af
z=z+af
goto af
}
k=1
m:if k==0{goto a
}
Fn15401(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
Fn15359(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
e=1
goto c
Z:j=1
goto l
aa:j=0
goto l
ac:j=0
goto l
ad:k=1
goto m
ae:k=0
goto m
ag:k=0
goto m
b:return 0
w:l=1
goto f
x:l=0
goto f
z:l=0
goto f
A:n=1
goto g
B:n=0
goto g
D:n=0
goto g
ah:if d==0{e=c
goto c
}
if l1==d{goto ai
}
if l1==0{goto aj
}
if d==0{goto ak
}
L=l1
N=d
al:aw=int32(*_u8(a,uint32(L)))
a9=int32(*_u8(a,uint32(N)))
if aw!=a9{goto am
}
ax=1
if aw!=0{L=L+ax
N=N+ax
goto al
}
h=1
e:if h!=0{goto an
}
ay=c
ao:bc= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[bc].(func(*base.Module,int32))(m,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
e=ay
goto c
h:goto ah
ap:if o==0{goto aq
}
g=d
p=an
ar:H=int32(*_u8(a,uint32(p)))
switch H{case 0:K=g
goto n
default:at=H
au=p
case 9,10,13,32:goto as
}
at: *_u8(a,uint32(g))=uint8(at)
av=1
g=g+av
p=au+av
goto ar
o:goto ap
n:a8=0
*_u8(a,uint32(K))=uint8(a8)
goto h
aq:f=d
r:ap=int32(*_u8(a,uint32(f)))
switch ap{case 0:goto h
default:case 9,10,13,32:goto au
}
f=f+1
goto r
au:aq=ap
G=f
av:switch aq&255{case 0:K=f
goto n
default:case 9,10,13,32:goto aw
}
f=G
goto r
aw:ar=G+1
a6=int32(*_u8(a,uint32(ar)))
aq=a6
G=ar
goto av
as:I=H
J=p
ax:switch I&255{case 0:K=g
goto n
default:at=I
au=J
goto at
case 9,10,13,32:}
as=J+1
a7=int32(*_u8(a,uint32(as)))
I=a7
J=as
goto ax
ai:h=1
goto e
aj:h=0
goto e
ak:h=0
goto e
am:h=0
goto e
an:Fn15401(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
Fn15359(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
ay=1
goto ao
G:q=1
goto i
H:q=0
goto i
J:q=0
goto i
K:r=1
goto j
L:r=0
goto j
N:r=0
goto j
O:s=1
goto k
P:s=0
goto k
R:s=0
goto k
T:aN=t
goto U
V:aO=1
goto W
X:aP=1
goto Y
}
func Fn16478(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,d,v,w,g,x,y,b,e,h,z,i,A,B int32
var j,k,C,D,l,E,F,G,H,I,J,f,K,n,o,L int32
var N,O,P,Q,R,S,T,p,q,U,V,c,W,X,Y int32
var r,Z,aa int64
_=W
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
m.G0=u-32
d= *_i32(a,uint32(l0)+1896)
v= *_i32(a,uint32(d)+584)
if v==0{goto b
}
w= *_i32(a,uint32(d)+664)
if w!=0{goto b
}
g= *_i32(a,uint32(l0)+60)
if g==0{goto e
}
x= *_i32(a,uint32(d)+620)
if x!=0{goto e
}
y=int32(*_u8(a,uint32(l0)+1952))
if y&1!=0{goto b
}
e:b= *_i32(a,uint32(l0)+2596)
e= *_i32(a,uint32(b)+40)
h=e&l1
if h==0{goto a
}
z= *_i32(a,uint32(l0)+952)
if z!=0{goto h
}
i:if e&512!=0{f=b
goto f
}
k= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(k)+116)
D=int32(*_u8(a,uint32(C)+40))
if D&8!=0{goto c
}
if g==0{goto c
}
l= *_i32(a,uint32(k))
if l<772{goto c
}
if l==65536{goto c
}
E= *_i32(a,uint32(l0)+uint32(_consts[163]))
if E!=0{goto j
}
k:G= *_i32(a,uint32(b)+60)
if G!=0{goto c
}
H=int32(*_u8(a,uint32(l0)+2009))
if H&64==0{f=b
goto f
}
c:Fn16563(m,b,d)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
J= *_i32(a,uint32(l0)+2596)
f=J
f:K= *_i32(a,uint32(f)+56)
if K==0{goto a
}
n= *_i32(a,uint32(l0)+1896)
o= *_i32(a,uint32(n)+800)
*_i32(a,uint32(n)+800)=o+1
if base.B2i32(0<o)==0{goto a
}
L= *_i32(a,uint32(l0)+32)
N= *_i32(a,uint32(l0)+1896)
O= *_i32(a,uint32(l0)+2596)
P= *_i32(a,uint32(O)+56)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,L,N)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
if Q!=0{goto a
}
S= *_i32(a,uint32(l0)+1896)
Fn16556(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
a:if e&128!=0{goto b
}
if l1!=h{goto b
}
p= *_i32(a,uint32(l0)+2596)
if l1&1!=0{goto l
}
q=88
m:U=int32(*_u8(a,uint32(p+q)))
if U!=255{goto b
}
V=m.G0
c=V-16
m.G0=c
*_i64(a,uint32(c)+8)=0
r=1000000000
W=Fn37745(m,0,r,c+8)
a=m.M
Z= *_i64(a,uint32(c)+8)
aa=base.I64_div_u_s(Z,r)
m.G0=c+16
Fn16575(m,p,aa)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
b:Y=m.G0
m.G0=Y+32
return
g:base.Wasm_trap_unreachable()
for{}
h:i= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(i)+116)
B=int32(*_u8(a,uint32(A)+40))
if B&8!=0{goto a
}
j= *_i32(a,uint32(i))
if j<772{goto a
}
if j==65536{goto a
}
goto i
j:F=int32(*_u8(a,uint32(l0)+2011))
if F&1==0{goto c
}
goto k
d:return
l:q=76
goto m
}
func Fn16813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,i,b,u,v,w,x,j,y,k,z,l,A,B,d,C int32
var e,D,E,n,F,G,o,H,f,p,I,J,K,L,g,q int32
var r,N,O,P,Q,R,S,T,h,U,s,V,c int32
t=m.G0
i=16
b=t-i
m.G0=b
u=int32(*_u8(a,uint32(l0)+2008))
if u&i==0{goto g
}
if l2!=128{goto c
}
v= *_i32(a,uint32(l0)+60)
if v!=0{goto c
}
w= *_i32(a,uint32(l0)+2284)
if w==0{goto c
}
x= *_i32(a,uint32(l0)+2436)
if x!=0{goto c
}
j=Fn16749(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if uint32(j)<2{c=j
goto b
}
c:k=b+8
if k==0{goto h
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(k))=z
l=1
i:if l==0{goto j
}
e= *_i32(a,uint32(l0)+1896)
D= *_i32(a,uint32(e))
if D!=772{goto d
}
E= *_i32(a,uint32(e)+744)
if E==0{goto d
}
n= *_i32(a,uint32(e)+716)
if n==0{goto d
}
F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(n)+52)
o=G&255
if uint32(o)<=14{goto k
}
f=0
l:if f==0{goto d
}
p=Fn18082(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p<=0{goto m
}
J= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(l0)+1896)
L= *_i32(a,uint32(K)+744)
*_i32(a,uint32(b)+8)=J+(p+L)+15
d:g= *_i32(a,uint32(b)+8)
if g&-256!=256{goto e
}
q=508
if uint32(q)<=uint32(g){goto n
}
r=q-g
o: *_i32(a,uint32(b)+8)=r
N=Fn18870(m,l1,21,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto p
}
f:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121362,1246,8858952)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=h
b:m.G0=b+16
return c
g:c=2
goto b
a:return 0
h:l=0
goto i
j:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121362,1201,8858952)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=d
goto b
k:H= *_i32(a,uint32(F+o<<2)+840)
f=H
goto l
m:c=0
goto b
e:c=1
goto b
n:r=1
goto o
q:s= *_i32(a,uint32(b)+8)
if s==0{goto e
}
V= *_i32(a,uint32(b)+12)
base.MemoryFill(m,V,int32(0),s)
goto e
p:P= *_i32(a,uint32(b)+8)
Q=Fn18857(m,l1,P,b+12,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto q
}
goto f
goto f
}
func Fn16856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var S,w,x,y,o,i,p,z,q,A,T,B,r,s,f,U int32
var C,D,E,b,F,V,G,g,j,H,W,X,c,k,Y,Z int32
var aa,h,ab,I,t,J,K,L,N,l,u,n,O,P,Q,d int32
var e,ac,ad,v,ae,R int32
if l0==0{goto b
}
S= *_i32(a,uint32(l0))
if S!=0{goto b
}
w= *_i32(a,uint32(l0)+2600)
if w!=0{o=w
goto f
}
x= *_i32(a,uint32(l0)+4)
if x==0{goto b
}
y= *_i32(a,uint32(x)+596)
if y!=0{o=y
goto f
}
b:o=0
f:if o==0{goto i
}
i=353
p=512
z= *_i32(a,uint32(l1)+8)
if uint32(z)<2{d=p
e=i
goto a
}
q= *_i32(a,uint32(l1))
A=int32(*_u8(a,uint32(q)+1))
T=int32(*_u8(a,uint32(q)))
B=2
r=z-B
*_i32(a,uint32(l1)+8)=r
s=q+B
*_i32(a,uint32(l1))=s
if A&1!=0{d=p
e=i
goto a
}
f=T<<8|A
if uint32(r)<uint32(f){d=p
e=i
goto a
}
*_i32(a,uint32(l1)+8)=r-f
*_i32(a,uint32(l1))=s+f
if l0==0{goto c
}
U= *_i32(a,uint32(l0))
if U!=0{goto c
}
C= *_i32(a,uint32(l0)+2600)
if C!=0{b=C
goto g
}
D= *_i32(a,uint32(l0)+4)
if D==0{goto c
}
E= *_i32(a,uint32(D)+596)
if E!=0{b=E
goto g
}
c:b=0
g:F=0
*_i32(a,uint32(l0)+2604)=F
if b==F{goto j
}
V= *_i32(a,uint32(b))
G=V
k:if f!=0{goto l
}
m:L= *_i32(a,uint32(l1)+8)
if L==0{goto n
}
N= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(N)))
u=1
n=L-u
*_i32(a,uint32(l1)+8)=n
O=N+u
*_i32(a,uint32(l1))=O
P=352
Q=554
if uint32(n)<uint32(l){d=Q
e=P
goto a
}
*_i32(a,uint32(l1)+8)=n-l
*_i32(a,uint32(l1))=l+O
if l==n{R=u
goto o
}
d=Q
e=P
a:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
Fn17929(m,9123752,d,8688777)
a=m.M
ad=m.ExcPending
if ad!=0{goto d
}
v=0
Fn16899(m,l0,50,e,v,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
R=v
o:return R
i:return 1
j:G= -1
goto k
l:g=G
j=s
H=f
p:if g<=0{t=g
goto h
}
W=int32(*_u8(a,uint32(j)+1))
X=int32(*_u8(a,uint32(j)))
c=0
q:k=0
if b==k{h=k
goto e
}
if c<0{h=k
goto e
}
Y= *_i32(a,uint32(b))
if Y<=c{h=k
goto e
}
Z= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(Z+c<<2))
h=aa
e:ab= *_i32(a,uint32(h)+4)
if W|X<<8==ab{goto r
}
I=c+1
if g!=I{c=I
goto q
}
t=g
h:J=2
K=H-J
if K!=0{g=t
j=j+J
H=K
goto p
}
goto m
r: *_i32(a,uint32(l0)+2604)=h
t=c
goto h
n:d=548
e=i
goto a
d:return 0
}
func Fn17041(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,k,l,n,f,g,o,p,q,r,s,d,e int32
var c int32
if l1<=0{goto c
}
h=int32(*_i8(a,uint32(l0)))
b=h&255
if 0<=h{d=b
e=1
goto b
}
if b&224==192{goto d
}
if b&240==224{goto e
}
if b&248!=240{goto f
}
if uint32(l1)<4{goto g
}
g= -3
o=int32(*_u8(a,uint32(l0)+1))
if o&192!=128{c=g
goto a
}
p=int32(*_i8(a,uint32(l0)+2))
if-65<p{c=g
goto a
}
q=int32(*_i8(a,uint32(l0)+3))
if-65<q{c=g
goto a
}
r=o<<12&258048|b<<18&1835008
if uint32(r-1114112)<4293918720{goto h
}
s=63
d=q&s|p&s<<6|r
e=4
b: *_i32(a,uint32(l2))=d
c=e
a:return c
c:return 0
d:if l1==1{goto i
}
i=int32(*_u8(a,uint32(l0)+1))
if i&192!=128{goto j
}
j=b<<6&1984
if uint32(j)<128{goto k
}
d=i&63|j
e=2
goto b
i:return-1
j:return-3
k:return-4
e:if uint32(l1)<3{goto l
}
k= -3
l=int32(*_u8(a,uint32(l0)+1))
if l&192!=128{c=k
goto a
}
n=int32(*_i8(a,uint32(l0)+2))
if-65<n{c=k
goto a
}
f=l<<6&4032|b<<12&61440
if uint32(f)<2048{goto m
}
if f&63488!=55296{goto n
}
return-2
l:return-1
m:return-4
n:d=f|n&63
e=3
goto b
f:return-2
g:return-1
h:return-4
}
func Fn17562(m*base.Module,l0 int32)int32{a:=m.M
var B,d,g,C,D,h,E,F,i,G,H,j,I,J,k,K int32
var L,l,N,O,n,P,Q,o,R,S,p,T,U,q,V,W int32
var r,X,Y,s,Z,aa,t,ab,ac,u,ad,ae,v,af,ag,w int32
var ah,ai,x,aj,ak,al,am,y,an,c,z,ao,A,e,ap,f int32
var b int32
B=m.G0
d=B-16
m.G0=d
*_i32(a,uint32(d)+12)=0
g=9393944
C=Fn18588(m,l0,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{b=g
goto b
}
h=9386335
E=Fn18588(m,l0,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{b=h
goto b
}
i=9372050
G=Fn18588(m,l0,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{b=i
goto b
}
j=9364180
I=Fn18588(m,l0,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{b=j
goto b
}
k=9368472
K=Fn18588(m,l0,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{b=k
goto b
}
l=8868735
N=Fn18588(m,l0,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{b=l
goto b
}
n=8604120
P=Fn18588(m,l0,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{b=n
goto b
}
o=8869052
R=Fn18588(m,l0,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{b=o
goto b
}
p=8604363
T=Fn18588(m,l0,p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{b=p
goto b
}
q=8868865
V=Fn18588(m,l0,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{b=q
goto b
}
r=8604227
X=Fn18588(m,l0,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{b=r
goto b
}
s=8868689
Z=Fn18588(m,l0,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{b=s
goto b
}
t=8604074
ab=Fn18588(m,l0,t)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{b=t
goto b
}
u=8869006
ad=Fn18588(m,l0,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{b=u
goto b
}
v=8604317
af=Fn18588(m,l0,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{b=v
goto b
}
w=8868819
ah=Fn18588(m,l0,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{b=w
goto b
}
x=8604181
aj=Fn18588(m,l0,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{b=x
goto b
}
al=Fn18590(m,l0,d+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<al{b=0
goto b
}
y=0
an=m.G0
c=an-16
m.G0=c
*_i32(a,uint32(c)+12)=y
z= *_i32(a,uint32(l0)+48)
if z!=0{goto d
}
A= *_i32(a,uint32(l0)+8)
if A==0{f=y
goto c
}
e=0
Fn18385(m,e,e,e,c+12,A)
a=m.M
ap= *_i32(a,uint32(c)+12)
f=ap
c:m.G0=c+16
b=f
b:m.G0=d+16
return b
a:return 0
d:ao= *_i32(a,uint32(z)+12)
f=ao
goto c
}
func Fn17657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,o,p,au,O,av,q,i,P,Q,R,r,S,T,s,t int32
var U,V,u,v,W,w,x,X,y,z,Y,Z,aa,ab,ac,ad int32
var ae,af,aw,A,ag,ah,B,ai,C,D,aj,E,F,ak,G,H int32
var al,am,c,b,ax,ay,az,aA,an,I,aB,J,K,j,ao,L int32
var e,k,l,f,N,ap,aq,g,aC,d,ar,n,aD,aE,as,aF int32
var aG,aH,at,aI int32
h=0
o= *_i32(a,uint32(l3)+4)
p=o-1
au=int32(*_u8(a,uint32(l3)+16))
if au&4!=0{goto e
}
if o==0{goto f
}
aw= *_i32(a,uint32(l3))
A= *_i32(a,uint32(aw+p<<2))
ag=0
ah=16
B=int32(uint32(A)>>(uint(ah)%32))
if B!=0{goto g
}
ai=ag
h:if B!=0{goto i
}
C=A
j:D=int32(uint32(C)>>8)
if D!=0{goto k
}
aj=0
l:if D!=0{goto m
}
E=C
n:F=int32(uint32(E)>>4)
if F!=0{goto o
}
ak=0
p:if F!=0{goto q
}
G=E
r:H=int32(uint32(G)>>2)
if H!=0{goto s
}
al=0
t:if H!=0{goto u
}
am=G
v:c=p<<5|base.B2i32(A!=ag)|ai|aj|ak|al+base.B2i32(1<uint32(am))
c:b=Fn18720(m,c+1,4,9127058,467)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if b==0{goto w
}
ay= *_i32(a,uint32(l3)+4)
if ay<=0{goto x
}
az= *_i32(a,uint32(l3))
aA= *_i32(a,uint32(az))
an=aA&1
y:if an==0{n=h
goto b
}
I= *_i32(a,uint32(l3)+4)
if I<=0{goto z
}
aB= *_i32(a,uint32(l3))
J=0
K=I
j=I<<5
A:ao=K-1
L= *_i32(a,uint32(aB+ao<<2))
if L!=0{goto B
}
g=J
C:if 1<K{J=g
K=ao
j=j-32
goto A
}
if g<=0{d=g
goto d
}
aC= *_i32(a,uint32(b))
if 661<aC{n=0
goto b
}
d=g
d:if c<d{goto D
}
*_i32(a,uint32(b+d<<2))= -1
ar=d+1
if ar!=0{goto E
}
n=ar
b:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9127058,472,8784623)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
as=0
Fn17930(m,3,106,as,as)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
at=n
F:Fn18829(m,b,9127058,478)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return at
e:O= *_i32(a,uint32(l3)+8)
if 0<O{goto G
}
ae=h
H:if o!=0{goto I
}
af=0
J:c=af
goto c
G:av= *_i32(a,uint32(l3))
q=av
i=p
P=h
Q=O
R=h
K:if i!=0{goto L
}
r= -1
M:S=0
T=16
s= *_i32(a,uint32(q))
t=int32(uint32(s)>>(uint(T)%32))
if t!=0{goto N
}
U=S
O:V=0
if t!=0{goto P
}
u=s
Q:v=int32(uint32(u)>>8)
if v!=0{goto R
}
W=V
S:if v!=0{goto T
}
w=u
U:x=int32(uint32(w)>>4)
if x!=0{goto V
}
X=0
W:if x!=0{goto X
}
y=w
Y:z=int32(uint32(y)>>2)
if z!=0{goto Z
}
Y=0
aa:if z!=0{goto ab
}
Z=y
ac:if i!=0{goto ad
}
aa=U|base.B2i32(s!=V)|W|X|Y+base.B2i32(1<uint32(Z))
ae:ab=(r^-1)&32+P+aa
ac=1
ad=Q-ac
if ad!=0{q=q+4
i=i-ac
P=ab
Q=ad
R=r
goto K
}
ae=ab
goto H
L:r=R
goto M
N:U=T
goto O
P:u=t
goto Q
R:W=8
goto S
T:w=v
goto U
V:X=4
goto W
X:y=x
goto Y
Z:Y=2
goto aa
ab:Z=z
goto ac
ad:aa=S
goto ae
I:af=ae
goto J
f:c=0
goto c
g:ai=ah
goto h
i:C=B
goto j
k:aj=8
goto l
m:E=D
goto n
o:ak=4
goto p
q:G=F
goto r
s:al=2
goto t
u:am=H
goto v
a:return 0
w:return 0
E:aG=Fn17654(m,l0,l1,l2,b,l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
at=aG
goto F
x:an=0
goto y
z:d=0
goto d
B:e=J
k= -2147483648
l=32
af:if k&L!=0{goto ag
}
f=e
ah:if L&int32(uint32(k)>>1)!=0{goto ai
}
N=f
aj:ap=2
aq=l-ap
if aq!=0{e=N
k=int32(uint32(k)>>(uint(ap)%32))
l=aq
goto af
}
g=N
goto C
ag:if e<=c{goto ak
}
al:f=e+1
goto ah
ak: *_i32(a,uint32(b+e<<2))=j+l-33
goto al
ai:if f<=c{goto am
}
an:N=f+1
goto aj
am: *_i32(a,uint32(b+f<<2))=j+l-34
goto an
D:n=d+1
goto b
}
func Fn18696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,o,f,p,g,q,c,r,s,t,h,u,v,w,i int32
var x,b,y,j,z,A,B,k,C,D,E,d,F,l,G,H int32
var I,J,K,L int32
e=int32(*_u16(a,uint32(l0)+4))
n=int32(*_u16(a,uint32(l0)+2))
o=int32(*_u16(a,uint32(l0)))
f=Fn18702(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto b
}
g=Fn18703(m,n&65535)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g==0{goto b
}
c=Fn18704(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c!=0{goto e
}
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9131902,824,8436552)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,15,524550,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:if 2<=uint32(l1){goto f
}
b=Fn18827(m,112,9131902,831)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b!=0{goto g
}
h:return 0
a:return 0
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131902,828,8436552)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn17930(m,15,524550,i,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
c: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=g
*_i32(a,uint32(b)+20)=f
K= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=K
L=int32(*_u16(a,uint32(l0)+4))
*_u16(a,uint32(b)+16)=uint16(L)
return b
g: *_i32(a,uint32(b))=l2
if l3==0{goto d
}
j=Fn18840(m,l3,9131902,836)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+4)=j
if j!=0{goto d
}
A= *_i32(a,uint32(b)+32)
l=A
i:Fn18028(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+4)
Fn18829(m,H,9131902,857)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18829(m,b,9131902,858)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto h
d:if e==65535{goto c
}
B= *_i32(a,uint32(c)+4)
k=Fn18049(m,l2,B,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+32)=k
if k!=0{goto c
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9131902,843,8436552)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
Fn17930(m,15,524557,d,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=d
goto i
}
func Fn19266(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var x,y,z,A,k,B,C,D,E,b,l,n,F,G,H,I int32
var J,i,o,p,K,c,L,N,O,P,q,j,d,Q,r,e int32
var R,S,T,U,s,f,g,V,W,t,X,h,Y,u,Z,aa int32
var v,ab int32
var w int64
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
A= *_i32(a,uint32(l0))
k= *_i32(a,uint32(A)+56)
if k==0{goto d
}
B= *_i32(a,uint32(l0)+4)
C=m.T0[k].(func(*base.Module,int32)int32)(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto d
}
v=0
g:ab=m.G0
m.G0=ab+32
return v
f:base.Wasm_trap_unreachable()
for{}
d:E=m.G0
b=E-48
m.G0=b
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8461461
*_i32(a,uint32(b)+36)=0
w=0
*_i64(a,uint32(b)+28)=w
*_i64(a,uint32(b)+20)=w
l=215
n=562
F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+80)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,F,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{f=l
g=n
goto b
}
i= *_i32(a,uint32(b)+44)
if i==0{f=l
g=n
goto b
}
if l2==0{goto h
}
o=214
p=569
K= *_i32(a,uint32(l0)+4)
if uint32(l2)<uint32(i){goto i
}
c=i
j:L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+40)
O=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,K,l1,c,l3,0,l4,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{f=o
g=p
goto b
}
q=l2-c
if q==0{goto k
}
j=l1+c
d=q
l:Q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(b)+44)
if uint32(d)<uint32(r){goto m
}
e=r
n:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+40)
T=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,Q,j,e,l3,0,l4,l5)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{f=o
g=p
goto b
}
s=d-e
if s!=0{j=j+e
d=s
goto l
}
h=1
c:m.G0=b+48
Y= *_i32(a,uint32(l0))
u= *_i32(a,uint32(Y)+60)
if u!=0{goto o
}
e:v=h
goto g
a:return 0
b:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9132492,g,9067448)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
t=0
Fn17930(m,6,f,t,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
h=0
goto c
h:h=1
goto c
i:c=l2
goto j
k:h=1
goto c
m:e=d
goto n
o:Z= *_i32(a,uint32(l0)+4)
m.T0[u].(func(*base.Module,int32))(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto e
goto e
}
func Fn20174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,f,i,j,F,k,l,d,n,o,G,H,p,q,r,s int32
var t,u int32
var I,J,g,h,K,v,b,L,c,N,e,O,w,P,Q,x int64
var R,y,S,z,T,A,U,B,V,C,W,D,X,Y,Z,aa int64
var ab,ac,ad,ae int64
E=int32(*_u8(a,uint32(l0)+15))
f=l2
i=l3
j=E
for{F=int32(*_u8(a,uint32(f)+15))
k=F^j&255
l=l1+k&15<<4
I= *_i64(a,uint32(l)+8)
J= *_i64(a,uint32(l))
d=14
g=J
n=k
h=I
for{o=l1+n&-16
K= *_i64(a,uint32(o)+8)
v=4
b=K^(g<<60|int64(uint64(h)>>(uint(v)%64)))
L= *_i64(a,uint32(o))
c=L^int64(uint64(g)>>(uint(v)%64))
N=int64(*_u32(a,uint32(base.I32_wrap_i64(h)&15<<2)+uint32(_consts[164])))
e=c^N<<32
if base.B2i32(d== -1)==0{G=int32(*_u8(a,uint32(f+d)))
H=int32(*_u8(a,uint32(l0+d)))
p=G^H
q=15
r=l1+p&q<<4
O= *_i64(a,uint32(r)+8)
w=4
P= *_i64(a,uint32(r))
Q=int64(*_u32(a,uint32(base.I32_wrap_i64(b)&q<<2)+uint32(_consts[164])))
d=d-1
g=P^int64(uint64(e)>>(uint(w)%64))^Q<<32
n=p
h=O^(c<<60|int64(uint64(b)>>(uint(w)%64)))
continue
}
break
break
}
*_u8(a,uint32(l0)+7)=uint8(c)
s=base.I32_wrap_i64(b)
*_u8(a,uint32(l0)+15)=uint8(s)
x=8
R=int64(uint64(b)>>(uint(x)%64))
*_u8(a,uint32(l0)+14)=uint8(R)
y=16
S=int64(uint64(b)>>(uint(y)%64))
*_u8(a,uint32(l0)+13)=uint8(S)
z=24
T=int64(uint64(b)>>(uint(z)%64))
*_u8(a,uint32(l0)+12)=uint8(T)
A=32
U=int64(uint64(b)>>(uint(A)%64))
*_u8(a,uint32(l0)+11)=uint8(U)
B=40
V=int64(uint64(b)>>(uint(B)%64))
*_u8(a,uint32(l0)+10)=uint8(V)
C=48
W=int64(uint64(b)>>(uint(C)%64))
*_u8(a,uint32(l0)+9)=uint8(W)
D=56
X=int64(uint64(b)>>(uint(D)%64))
*_u8(a,uint32(l0)+8)=uint8(X)
Y=int64(uint64(c)>>(uint(x)%64))
*_u8(a,uint32(l0)+6)=uint8(Y)
Z=int64(uint64(c)>>(uint(y)%64))
*_u8(a,uint32(l0)+5)=uint8(Z)
aa=int64(uint64(c)>>(uint(z)%64))
*_u8(a,uint32(l0)+4)=uint8(aa)
ab=int64(uint64(e)>>(uint(A)%64))
*_u8(a,uint32(l0)+3)=uint8(ab)
ac=int64(uint64(e)>>(uint(B)%64))
*_u8(a,uint32(l0)+2)=uint8(ac)
ad=int64(uint64(e)>>(uint(C)%64))
*_u8(a,uint32(l0)+1)=uint8(ad)
ae=int64(uint64(e)>>(uint(D)%64))
*_u8(a,uint32(l0))=uint8(ae)
t=16
u=i-t
if u!=0{f=f+t
i=u
j=s
continue
}
break
break
}
return
}
func Fn20211(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,b,h,L,i,j,k,N,O,P,Q,R,S,T,l,U int32
var V,n,W,o,X,p,Y,q,Z,r,aa,s,ab,ac,ad,t int32
var d,c,e,u,ae,v,f,af,w,ag,x,ah,y,ai,z,aj int32
var A,ak,B,al,C,am,D,an,E,ao,F,ap,G,aq,H,ar int32
var I,as,at,au,av,aw,ax,g int32
var J,ay,az,aA,aB int64
K=m.G0
b=K-80
m.G0=b
h= -1
if uint32(l2-16)<4294967281{g=h
goto a
}
if uint32(l3-17)<4294967280{g=h
goto a
}
base.MemoryFill(m,l0+72,int32(0),int32(80))
J=0
*_i64(a,uint32(b)+1)=J
L=l3<<4
*_u8(a,uint32(b))=uint8(L)
*_i64(a,uint32(b)+8)=J
i=b-l2
if l2!=0{goto b
}
c:j=1
k=i+15
N=int32(*_u8(a,uint32(k)))
O=N|j
*_u8(a,uint32(k))=uint8(O)
ay= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+56)=ay
az= *_i64(a,uint32(b))
*_i64(a,uint32(b)+48)=az
P=int32(*_u8(a,uint32(b)+63))
Q=P&192
*_u8(a,uint32(b)+63)=uint8(Q)
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0))
m.T0[S].(func(*base.Module,int32,int32,int32))(m,b+48,b- -64,R)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
aA= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+24)=aA
aB= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+16)=aB
l=int32(*_u8(a,uint32(b)+65))
U=int32(*_u8(a,uint32(b)+64))
V=l^U
*_u8(a,uint32(b)+32)=uint8(V)
n=int32(*_u8(a,uint32(b)+66))
W=l^n
*_u8(a,uint32(b)+33)=uint8(W)
o=int32(*_u8(a,uint32(b)+67))
X=n^o
*_u8(a,uint32(b)+34)=uint8(X)
p=int32(*_u8(a,uint32(b)+68))
Y=o^p
*_u8(a,uint32(b)+35)=uint8(Y)
q=int32(*_u8(a,uint32(b)+69))
Z=p^q
*_u8(a,uint32(b)+36)=uint8(Z)
r=int32(*_u8(a,uint32(b)+70))
aa=q^r
*_u8(a,uint32(b)+37)=uint8(aa)
s=int32(*_u8(a,uint32(b)+71))
ab=r^s
*_u8(a,uint32(b)+38)=uint8(ab)
ac=int32(*_u8(a,uint32(b)+72))
ad=s^ac
*_u8(a,uint32(b)+39)=uint8(ad)
t=int32(*_u8(a,uint32(b)+15))
d=b+16|int32(uint32(t&56)>>3)
c=t&7
e=l0+120
u=int32(*_u8(a,uint32(d)+15))
ae=u<<(uint(c)%32)
*_u8(a,uint32(e)+15)=uint8(ae)
v=int32(*_u8(a,uint32(d)+14))
f=8-c
af=int32(int64(v<<(uint(c)%32))|int64(int32(uint32(u)>>(uint(f)%32))))
*_u8(a,uint32(e)+14)=uint8(af)
w=int32(*_u8(a,uint32(d)+13))
ag=int32(int64(w<<(uint(c)%32))|int64(int32(uint32(v)>>(uint(f)%32))))
*_u8(a,uint32(e)+13)=uint8(ag)
x=int32(*_u8(a,uint32(d)+12))
ah=int32(int64(x<<(uint(c)%32))|int64(int32(uint32(w)>>(uint(f)%32))))
*_u8(a,uint32(e)+12)=uint8(ah)
y=int32(*_u8(a,uint32(d)+11))
ai=int32(int64(y<<(uint(c)%32))|int64(int32(uint32(x)>>(uint(f)%32))))
*_u8(a,uint32(e)+11)=uint8(ai)
z=int32(*_u8(a,uint32(d)+10))
aj=int32(int64(z<<(uint(c)%32))|int64(int32(uint32(y)>>(uint(f)%32))))
*_u8(a,uint32(e)+10)=uint8(aj)
A=int32(*_u8(a,uint32(d)+9))
ak=int32(int64(A<<(uint(c)%32))|int64(int32(uint32(z)>>(uint(f)%32))))
*_u8(a,uint32(e)+9)=uint8(ak)
B=int32(*_u8(a,uint32(d)+8))
al=int32(int64(B<<(uint(c)%32))|int64(int32(uint32(A)>>(uint(f)%32))))
*_u8(a,uint32(e)+8)=uint8(al)
C=int32(*_u8(a,uint32(d)+7))
am=int32(int64(C<<(uint(c)%32))|int64(int32(uint32(B)>>(uint(f)%32))))
*_u8(a,uint32(e)+7)=uint8(am)
D=int32(*_u8(a,uint32(d)+6))
an=int32(int64(D<<(uint(c)%32))|int64(int32(uint32(C)>>(uint(f)%32))))
*_u8(a,uint32(e)+6)=uint8(an)
E=int32(*_u8(a,uint32(d)+5))
ao=int32(int64(E<<(uint(c)%32))|int64(int32(uint32(D)>>(uint(f)%32))))
*_u8(a,uint32(e)+5)=uint8(ao)
F=int32(*_u8(a,uint32(d)+4))
ap=int32(int64(F<<(uint(c)%32))|int64(int32(uint32(E)>>(uint(f)%32))))
*_u8(a,uint32(e)+4)=uint8(ap)
G=int32(*_u8(a,uint32(d)+3))
aq=int32(int64(G<<(uint(c)%32))|int64(int32(uint32(F)>>(uint(f)%32))))
*_u8(a,uint32(e)+3)=uint8(aq)
H=int32(*_u8(a,uint32(d)+2))
ar=int32(int64(H<<(uint(c)%32))|int64(int32(uint32(G)>>(uint(f)%32))))
*_u8(a,uint32(e)+2)=uint8(ar)
I=int32(*_u8(a,uint32(d)+1))
as=int32(int64(I<<(uint(c)%32))|int64(int32(uint32(H)>>(uint(f)%32))))
*_u8(a,uint32(e)+1)=uint8(as)
at=int32(*_u8(a,uint32(d)))
au=int32(int64(at<<(uint(c)%32))|int64(int32(uint32(I)>>(uint(f)%32))))
*_u8(a,uint32(e))=uint8(au)
av=int32(*_u8(a,uint32(l0)+135))
aw=int32(*_u8(a,uint32(d)+16))
ax=av|int32(uint32(aw&int32(base.Ui32(int32(65280))>>(uint(c)%32)))>>(uint(8-c)%32))
*_u8(a,uint32(l0)+135)=uint8(ax)
g=j
a:m.G0=b+80
return g
b:base.MemoryCopy(m,i+16,l1,l2)
goto c
d:return 0
}
func Fn20906(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,c,k,o,p,q,l,b,r,f,s,g,t,h,u,i int32
var v,j,w,x,y,z,A,B,C,D,E,F,d int32
var e int64
n=m.G0
c=n-32
m.G0=c
k=l2-1454
if 3<=uint32(k){goto d
}
l= *_i32(a,uint32(k<<2)+uint32(_consts[165]))
b=Fn18826(m,128,9126479,1680)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b)+52)=13
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l
f=Fn18003(m,l0,9369073,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+8)=f
g=Fn18003(m,l0,9376737,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=g
h=Fn18003(m,l0,9380731,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=h
i=Fn18003(m,l0,9409921,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
*_i64(a,uint32(b)+120)=e
*_i32(a,uint32(b)+20)=i
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
j=0
*_i32(a,uint32(b)+48)=j
if f==j{goto b
}
if g==0{goto b
}
if h==0{goto b
}
if i==0{goto b
}
d=b
c:m.G0=c+32
return d
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9126479,1675,8436146)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=l2
Fn17930(m,15,524550,9105405,c+16)
a=m.M
q=m.ExcPending
if q==0{d=0
goto c
}
a:return 0
e:d=0
goto c
b:Fn17981(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17981(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17981(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17981(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn20904(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18829(m,b,9126479,1779)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9126479,1700,8436146)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l))
*_i32(a,uint32(c))=E
Fn17930(m,15,786691,8414489,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=j
goto c
}
func Fn21957(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,p,b,f,q,k,r,l,s,t,u,v,w,n,x,y int32
var o,z,A,B,e,g,C,D,h,E,F,G,i,H,I,J int32
var j,K,L,N,O,P,c int32
d=0
p=m.G0
b=p-32
m.G0=b
if l1&3==d{c=d
goto b
}
if l0==0{c=d
goto b
}
f=0
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=f
q= *_i32(a,uint32(l0)+24)
if q!=0{c=d
goto b
}
k= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(k)+4)
l= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l)+12)
t= *_i32(a,uint32(k)+12)
u= *_i32(a,uint32(l)+8)
v=Fn21958(m,l2,b+24)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=d
goto b
}
n= *_i32(a,uint32(b)+28)
if n!=0{goto f
}
g:if l1&1==0{e=d
goto c
}
o= *_i32(a,uint32(b)+24)
if o==0{e=d
goto c
}
z=Fn18931(m,o,b+16,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=1{c=d
goto b
}
B= *_i32(a,uint32(b)+8)
e=B
c:g= *_i32(a,uint32(b)+12)
if g|e==0{goto h
}
if g==0{goto d
}
if g==t+u{goto d
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9121716,453,9141727)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
Fn17930(m,57,105,i,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=i
b:m.G0=b+32
return c
a:return 0
f:x=Fn18931(m,n,b+20,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=1{c=d
goto b
}
goto g
h:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9121716,443,9141727)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=0
Fn17930(m,57,128,h,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=h
goto b
d:if e==0{goto e
}
if e==r+s{goto e
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9121716,457,9141727)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn17930(m,57,105,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=j
goto b
e:L= *_i32(a,uint32(b)+20)
N= *_i32(a,uint32(b)+16)
O=Fn21947(m,l0,L,g,N,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=O
goto b
}
func Fn22125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,B,s,u,c,g,h,i,j,l,n,o,C,D,E,F int32
var t,G,H,I,p,q,r,d,e,f,v,w,J,K,L,x int32
var y,N,O,z,A,P,Q,k int32
b=0
B=m.G0
s=B-16
m.G0=s
if l0==b{k=b
goto b
}
if l1==0{goto c
}
u= *_i32(a,uint32(l1))
if u==0{goto c
}
c=l1
g=u
h=b
i=b
j=b
l=b
n=b
o=b
h:C=int32(*_u8(a,uint32(g)))
switch C-99{case 0:goto i
case 1:goto j
default:p=h
q=i
r=j
d=l
e=n
f=o
case 16:goto k
}
d:v=c+20
w= *_i32(a,uint32(v))
if w!=0{c=v
g=w
h=p
i=q
j=r
l=d
n=e
o=f
goto h
}
if f==0{goto g
}
J= *_i32(a,uint32(l0+8)+44)
K=Fn18902(m,f,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto g
}
k=0
b:m.G0=s+16
return k
c:k=1
goto b
e:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9108955,t,8674644)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(s))=g
Fn17930(m,57,252,9040380,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=0
goto b
l:if h==0{p=c
q=i
r=j
d=l
e=n
f=c
goto d
}
t=68
goto e
f:p=h
q=i
r=j
d=l
e=n
f=o
goto d
k:F=Fn37990(m,8873217,g+1)
a=m.M
if F==0{goto l
}
goto f
j:E=Fn37990(m,8599415,g+1)
a=m.M
if E!=0{goto f
}
if i==0{p=h
q=c
r=j
d=l
e=c
f=o
goto d
}
t=57
goto e
i:D=Fn37990(m,8599415,g+1)
a=m.M
if D!=0{goto f
}
if j==0{p=h
q=i
r=c
d=c
e=n
f=o
goto d
}
t=46
goto e
a:return 0
g:if d==0{goto m
}
x= *_i32(a,uint32(l0)+136)
if x!=0{goto n
}
y=2
o:N=Fn18902(m,d,y)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{k=0
goto b
}
m:if e==0{goto c
}
z= *_i32(a,uint32(l0)+140)
if z!=0{goto p
}
A=4
q:P=Fn18902(m,e,A)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto c
}
k=0
goto b
n:y=x
goto o
p:A=z
goto q
}
func Fn22133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var x,c,y,j,k,z,l,n,o,p,A,B,q,C,D,E int32
var d,F,G,H,I,J,K,L,e,N,r,f,s,O,P,Q int32
var g,R,S,t,h,T,u,v,w,U,V,W,i,X,b int32
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(c)+12)=l0
y= *_i32(a,uint32(l0)+24)
if y==0{goto d
}
C= *_i32(a,uint32(l0)+48)
if C==0{goto e
}
G=Fn22135(m,l0,c+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto f
}
I= *_i32(a,uint32(l0)+64)
J= *_i32(a,uint32(c)+8)
if uint32(J)<uint32(I){goto g
}
r=0
f= *_i32(a,uint32(l0)+24)
if f==r{g=r
goto c
}
s= *_i32(a,uint32(l0)+32)
if s==0{g=f
goto c
}
O=m.T0[s].(func(*base.Module,int32)int32)(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto h
}
Q= *_i32(a,uint32(l0)+24)
g=Q
c:R= *_i32(a,uint32(l0)+48)
if l2<=0{goto i
}
t=l2
j:h=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,g,l1,t,l3,l4,l5,c+12,4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u= *_i32(a,uint32(c)+12)
v= *_i32(a,uint32(u)+24)
if v==0{b=h
goto b
}
w= *_i32(a,uint32(u)+36)
if w==0{b=h
goto b
}
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=h
b:m.G0=c+16
return b
d:j=0
k= *_i32(a,uint32(l0)+4)
if k==j{goto k
}
z= *_i32(a,uint32(k))
l=z
l:n= *(*int32)(unsafe.Add(a,_consts[166]))
if n==0{goto m
}
p=n
n:A=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,l1,l2,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q=A
o:b=q
goto b
k:l=0
goto l
m:o= *(*int32)(unsafe.Add(a,_consts[167]))
if o==0{q=j
goto o
}
p=o
goto n
a:return 0
e:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9130260,208,8405856)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
Fn17930(m,57,187,d,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=d
goto b
f:b=0
goto b
g:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9130260,218,8405856)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=0
Fn17930(m,57,194,e,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=e
goto b
h:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9130260,70,8485764)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=0
Fn17930(m,57,182,i,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b=i
goto b
i:S= *_i32(a,uint32(l0)+64)
t=S
goto j
}
func Fn22245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,A,s,u,b,g,h,i,j,l,n,o,B,C,D,E int32
var t,F,G,H,p,q,r,d,e,f,v,w,x,y,z,I int32
var J,K,L,N,O,P,k int32
c=0
A=m.G0
s=A-16
m.G0=s
if l0==c{goto h
}
if l1==0{goto c
}
u= *_i32(a,uint32(l1))
if u==0{goto c
}
b=l1
g=u
h=c
i=c
j=c
l=c
n=c
o=c
i:B=int32(*_u8(a,uint32(g)))
switch B-97{case 0:goto j
default:p=h
q=i
r=j
d=l
e=n
f=o
case 3:goto k
case 13:goto l
}
d:v=b+20
w= *_i32(a,uint32(v))
if w!=0{b=v
g=w
h=p
i=q
j=r
l=d
n=e
o=f
goto i
}
if d!=0{goto m
}
n:if e==0{goto g
}
K=Fn18915(m,e,l0+284)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto g
}
k=0
b:m.G0=s+16
return k
h:k=0
goto b
c:k=1
goto b
e:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9111571,t,8675384)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(s))=g
Fn17930(m,57,252,9040380,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=0
goto b
o:if h==0{p=b
q=i
r=j
d=l
e=n
f=b
goto d
}
t=87
goto e
f:p=h
q=i
r=j
d=l
e=n
f=o
goto d
l:E=Fn37990(m,8916750,g+1)
a=m.M
if E==0{goto o
}
goto f
k:D=Fn37990(m,8464904,g+1)
a=m.M
if D!=0{goto f
}
if i==0{p=h
q=b
r=j
d=l
e=b
f=o
goto d
}
t=63
goto e
j:C=Fn37990(m,9021161,g+1)
a=m.M
if C!=0{goto f
}
if j==0{p=h
q=i
r=b
d=b
e=n
f=o
goto d
}
t=52
goto e
a:return 0
m:x=0
y= *_i32(a,uint32(l0)+280)
if y!=0{goto p
}
z=x
q:I=Fn18917(m,d,z,y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{k=x
goto b
}
goto n
p:z=l0+24
goto q
g:if f==0{goto c
}
N= *_i32(a,uint32(l0)+20)
O=Fn18902(m,f,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto c
}
k=0
goto b
}
func Fn22302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,z,j,q,r,c,g,h,i,k,l,A,B,C,s,D int32
var E,F,n,o,d,e,t,u,G,H,v,I,J,K,w,p int32
var x,L,N,O,P,Q,y,b int32
f=0
z=m.G0
j=z-16
m.G0=j
if l0==f{b=f
goto a
}
q=1
if l1==0{b=q
goto a
}
r= *_i32(a,uint32(l1))
if r==0{b=q
goto a
}
c=l1
g=0
h=r
i=f
k=f
l=f
g:A=int32(*_u8(a,uint32(h)))
switch A-110{case 0:goto h
default:n=g
o=i
d=k
e=l
case 5:goto i
}
c:t=c+20
u= *_i32(a,uint32(t))
if u!=0{c=t
g=n
h=u
i=o
k=d
l=e
goto g
}
if d==0{goto d
}
G=Fn18900(m,d,l0+360)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{goto d
}
b=0
a:m.G0=j+16
return b
e:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9111418,s,8673270)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(j))=h
Fn17930(m,57,252,9040380,j)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=0
goto a
j:if g==0{n=c
o=i
d=k
e=c
goto c
}
s=441
goto e
f:n=g
o=i
d=k
e=l
goto c
i:C=Fn37990(m,8910085,h+1)
a=m.M
if C==0{goto j
}
goto f
h:B=Fn37990(m,8916750,h+1)
a=m.M
if B!=0{goto f
}
if i==0{n=g
o=c
d=c
e=l
goto c
}
s=430
goto e
b:return 0
d:v=1
I= *_i32(a,uint32(l0)+12)
if I!=32768{b=v
goto a
}
if e==0{b=v
goto a
}
J= *_i32(a,uint32(l0)+344)
Fn18829(m,J,9130021,966)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i64(a,uint32(l0)+344)=0
w=0
p=l0+344
x=l0+348
L=Fn18914(m,e,p,w,x)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{b=w
goto a
}
O= *_i32(a,uint32(x))
if O!=0{b=1
goto a
}
P= *_i32(a,uint32(p))
Fn18829(m,P,9130021,974)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
y=0
*_i32(a,uint32(p))=y
b=y
goto a
}
func Fn22715(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,u,v,w,x,y,z,A,b,g,f,c,l int32
var B,N,O,d,P,e,h,i,C,D,Q,n,o,E,F,G int32
var H,p,I,j,k,R,S,J,T,K,U,L int32
q= *_i32(a,uint32(l0)+4)
r=16
s= *_i32(a,uint32(l0))
t=s
u=q
v=int32(uint32(s)>>(uint(r)%32))
w=l1+252
x=int32(uint32(q)>>(uint(r)%32))
y=3
z=5
for{A=65535
b=t&A
g=u&A
f=v
c=w
l=x
B=z
for{N= *_i32(a,uint32(c-8))
O= *_i32(a,uint32(c))
d=l<<11|int32(uint32(l)>>5)-(O+((b^f)&g^b))
P= *_i32(a,uint32(c-4))
e=g<<13|int32(uint32(g)>>3)-(P+(d^(b^d)&f))
h=f<<14|int32(uint32(f)>>2)-(N+((d^e)&b^e))
i=65535
C=h&i
D=1
Q= *_i32(a,uint32(c-12))
n=d&i
o=b<<15|int32(uint32(b)>>(uint(D)%32))-(Q+(h&(n^-1)|d&e))
E=o&i
F=e&i
G=c-16
H=B-D
if H!=0{b=E
g=F
f=C
c=G
l=n
B=H
continue
}
break
break
}
p=y-1
if p!=0{if p==2{I=6
}else{I=5
}
j=63
k=2
R= *_i32(a,uint32(l1+h&j<<(uint(k)%32)))
S= *_i32(a,uint32(l1+o&j<<(uint(k)%32)))
J=65535
T= *_i32(a,uint32(l1+e&j<<(uint(k)%32)))
K=d-T
U= *_i32(a,uint32(l1+K&j<<(uint(k)%32)))
t=o-U
u=e-R
v=(h-S)&J
w=G
x=K&J
y=p
z=I
continue
}
break
break
}
L=16
*_i32(a,uint32(l0)+4)=F|n<<(uint(L)%32)
*_i32(a,uint32(l0))=E|C<<(uint(L)%32)
return
}
func Fn22928(m*base.Module,l0 int32)int32{a:=m.M
var i,q,r,s,t,u,v,w,j,x,y,z,d,A,B,C int32
var D,E,e,F,G,H,f,I,J,K,L,g,h,b,N,k int32
var O int32
var l,n,o,p,c int64
_=G
i=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
if l0!=0{goto f
}
v= *(*int32)(unsafe.Add(a,_consts[168]))
if v!=0{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[170]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,40)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=K
h:if g!=0{b=g
goto c
}
h=0
d:k=h
i:O=m.G0
m.G0=O+32
return k
e:base.Wasm_trap_unreachable()
for{}
c:c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+20)=l0
N=1
*_u16(a,uint32(b)+16)=uint16(N)
k=b
goto i
f:t=Fn22872(m,l0,40)
a=m.M
u=m.ExcPending
if u==0{g=t
goto h
}
a:return 0
g:w= *(*int32)(unsafe.Add(a,_consts[169]))
j=m.T0[w].(func(*base.Module,int32)int32)(m,40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[171]))
if uint32(y)<=39{goto j
}
k:l= *(*int64)(unsafe.Add(a,_consts[172]))
if l<=0{goto b
}
n=base.I64_extend_i32_s(j)
o=int64(*(*uint32)(unsafe.Add(a,_consts[173])))
if l-n<=o{goto l
}
*(*int32)(unsafe.Add(a,_consts[174]))=0
b:z= *(*int32)(unsafe.Add(a,_consts[170]))
d=m.T0[z].(func(*base.Module,int32)int32)(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{h=i
goto d
}
B= *(*int32)(unsafe.Add(a,_consts[175]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[173]))
e=C+E
*(*int32)(unsafe.Add(a,_consts[173]))=e
F= *(*int32)(unsafe.Add(a,_consts[176]))
if uint32(F)<uint32(e){goto m
}
n:G=28166884
H= *(*int32)(unsafe.Add(a,_consts[177]))
f=H+1
*(*int32)(unsafe.Add(a,_consts[177]))=f
I= *(*int32)(unsafe.Add(a,_consts[178]))
if uint32(I)<uint32(f){goto o
}
p:b=d
goto c
j: *(*int32)(unsafe.Add(a,_consts[171]))=40
goto k
l: *(*int32)(unsafe.Add(a,_consts[174]))=1
p= *(*int64)(unsafe.Add(a,_consts[179]))
if p==0{goto b
}
if o<p-n{goto b
}
h=i
goto d
m: *(*int32)(unsafe.Add(a,_consts[176]))=e
goto n
o: *(*int32)(unsafe.Add(a,_consts[178]))=f
goto p
}
func Fn23083(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,p,q,r,s,i,t,u,v,j,w,k,x,y,z,A int32
var l,B,C,D,h,d,b,E,f,F,e,G,H,I,n,J int32
var K,L,N,O,c,o,P int32
var Q int64
g=0
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+44)
if s!=0{c=g
goto a
}
i=int32(*_u8(a,uint32(l0)+21))
if i!=0{goto g
}
h: *_i32(a,uint32(l1)+16)=0
u= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(l0)+212)=u+1
v= *_i32(a,uint32(l0)+232)
if v!=0{goto i
}
z=int32(*_u8(a,uint32(l1)+28))
if z&8==0{goto j
}
k:l=Fn22956(m,l0,1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if l!=0{e=l
goto c
}
l:C=Fn22957(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
h=C
m:if h!=0{e=h
goto c
}
d= *_i32(a,uint32(l1)+44)
b= *_i32(a,uint32(l1)+12)
E= *_i32(a,uint32(b)+8)
if l1==E{goto n
}
o:f= *_i32(a,uint32(l1)+40)
if f==0{goto p
}
*_i32(a,uint32(f)+44)=d
if d!=0{goto d
}
*_i32(a,uint32(b))=f
e:H=int32(*_u16(a,uint32(l1)+28))
I=H&65520|1
*_u16(a,uint32(l1)+28)=uint16(I)
n=0
Q= *_i64(a,uint32(l1)+32)
if Q!=0{c=n
goto a
}
J=int32(*_u8(a,uint32(b)+40))
if J==0{c=n
goto a
}
K= *_i32(a,uint32(b)+52)
L= *_i32(a,uint32(l1))
N= *(*int32)(unsafe.Add(a,_consts[180]))
m.T0[N].(func(*base.Module,int32,int32,int32))(m,K,L,0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
o=0
q:P=m.G0
m.G0=P+32
return o
f:base.Wasm_trap_unreachable()
for{}
a:o=c
goto q
g:if i&3!=0{c=g
goto a
}
t=int32(*_u8(a,uint32(l1)+28))
if t&8!=0{c=g
goto a
}
goto h
d: *_i32(a,uint32(d)+40)=f
goto e
c:switch e&255-10{case 0,3:goto r
default:c=e
goto a
}
i:j=Fn22942(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if j!=0{e=j
goto c
}
k=0
x=Fn22954(m,l0,l1,k,k)
a=m.M
y=m.ExcPending
if y==0{h=x
goto m
}
b:return 0
j:A=int32(*_u8(a,uint32(l0)+17))
if A!=3{goto l
}
goto k
n: *_i32(a,uint32(b)+8)=d
goto o
s:F=2
*_u8(a,uint32(b)+41)=uint8(F)
*_i32(a,uint32(b))=0
goto e
p: *_i32(a,uint32(b)+4)=d
if d==0{goto s
}
goto d
r: *_i32(a,uint32(l0)+220)=15573
G=6
*_u8(a,uint32(l0)+17)=uint8(G)
*_i32(a,uint32(l0)+44)=e
c=e
goto a
}
func Fn23199(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,b,g,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,C,d,c,x,D,y,z,e,E,F,G,H,A,I int32
var f,J,K int32
B=int32(*_u8(a,uint32(l0)+10))
b=l1+B
g=int32(*_i8(a,uint32(b)))
h=g&255
if 0<=g{d=b
c=h
}else{i=int32(*_i8(a,uint32(b)+1))
j=h<<7&16256|i&127
if 0<=i{d=b+1
c=j
}else{k=int32(*_i8(a,uint32(b)+2))
l=k&127|j<<7
if 0<=k{d=b+2
c=l
}else{n=int32(*_i8(a,uint32(b)+3))
o=n&127|l<<7
if 0<=n{d=b+3
c=o
}else{p=int32(*_i8(a,uint32(b)+4))
q=p&127|o<<7
if 0<=p{d=b+4
c=q
}else{r=int32(*_i8(a,uint32(b)+5))
s=r&127|q<<7
if 0<=r{d=b+5
c=s
}else{t=int32(*_i8(a,uint32(b)+6))
u=t&127|s<<7
if 0<=t{d=b+6
c=u
}else{v=int32(*_i8(a,uint32(b)+7))
w=v&127|u<<7
if 0<=v{d=b+7
c=w
}else{C=int32(*_u8(a,uint32(b)+8))
d=b+8
c=C&127|w<<7
}
}
}
}
}
}
}
}
*_i32(a,uint32(l2)+12)=c
*_i64(a,uint32(l2))=base.I64_extend_i32_u(c)
x=d+1
*_i32(a,uint32(l2)+8)=x
D=int32(*_u16(a,uint32(l0)+14))
if uint32(c)<=uint32(D){*_u16(a,uint32(l2)+16)=uint16(c)
y=x-l1+c
if y&65532!=0{z=y
}else{z=4
}
*_u16(a,uint32(l2)+18)=uint16(z)
return
}
e=int32(*_u16(a,uint32(l0)+16))
E= *_i32(a,uint32(l2)+12)
F= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(F)+40)
H=base.I32_rem_u_s(E-e,G-4)
A=e+H
I=int32(*_u16(a,uint32(l0)+14))
if I<A{f=e
}else{f=A
}
*_u16(a,uint32(l2)+16)=uint16(f)
J= *_i32(a,uint32(l2)+8)
K=J+f-l1+4
*_u16(a,uint32(l2)+18)=uint16(K)
return
}
func Fn23230(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,c,j,k,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,e,B,f,C,D,E,F,d,g,G,H,I int32
var J,K,L,N,O,P,Q int32
var h int64
_,_,_,_=v,x,K,N
i= *_i32(a,uint32(l1)+8)
if i!=0{goto g
}
h:return
g:b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+124)
if c==0{goto b
}
if b==0{goto c
}
j= *_i32(a,uint32(b)+356)
if uint32(j)<=uint32(c){goto d
}
k= *_i32(a,uint32(b)+348)
if uint32(k)<=uint32(c){goto i
}
n= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(n){goto d
}
o= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=o
*_i32(a,uint32(b)+336)=c
b:e= *_i32(a,uint32(l1)+8)
if e==0{goto j
}
B=Fn37997(m,e)
a=m.M
f=B+1
h=base.I64_extend_i32_u(f)
if b!=0{goto k
}
E=Fn22859(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=E
l:if d==0{goto e
}
if f==0{goto e
}
base.MemoryCopy(m,d,e,f)
e: *_i32(a,uint32(l0)+124)=d
g= *_i32(a,uint32(l1)+8)
if g==0{goto f
}
G= *(*int32)(unsafe.Add(a,_consts[168]))
if G!=0{goto m
}
n:P= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[P].(func(*base.Module,int32))(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=0
goto h
c:r= *(*int32)(unsafe.Add(a,_consts[168]))
if r!=0{goto o
}
p:z= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
d:p= *_i32(a,uint32(b)+528)
if p==0{goto c
}
Fn22852(m,b,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
i:l= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=l
*_i32(a,uint32(b)+344)=c
goto b
a:return
o:s= *(*int32)(unsafe.Add(a,_consts[175]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=28166848
w= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=y-1
goto p
j: *_i32(a,uint32(l0)+124)=0
goto f
k:C=Fn22872(m,b,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto l
m:H= *(*int32)(unsafe.Add(a,_consts[175]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=O-1
goto n
}
func Fn23295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,q,r,s,t,u,v,e,f,w,x,y,z,A,B int32
var C,D,E,F,G,H,I int32
var J,K,L,N,d,g,h,i,j,k,l,n,O,c,o int64
p=int32(*_u8(a,uint32(l1)))
b=l1+p&63
q=int32(*_u8(a,uint32(l1)+1))
switch q{case 0,7:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 8:c=0
goto a
case 9:goto j
default:}
A=Fn23267(m,l0,l1,l2,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return A
a:o= *_i64(a,uint32(l2)+8)
if c<o{goto k
}
if o<c{goto l
}
E=int32(*_u16(a,uint32(l2)+20))
if 2<=uint32(E){goto m
}
H=1
*_u8(a,uint32(l2)+26)=uint8(H)
I=int32(*_i8(a,uint32(l2)+22))
return I
d:O=int64(*_i8(a,uint32(b)))
c=O
goto a
c:y=Fn23267(m,l0,l1,l2,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
return y
j:c=1
goto a
i:d= *_i64(a,uint32(b))
g=56
h=65280
i=40
j=16711680
k=24
l=4278190080
n=8
c=d<<(uint(g)%64)|d&h<<(uint(i)%64)|(d&j<<(uint(k)%64)|d&l<<(uint(n)%64))|(int64(uint64(d)>>(uint(n)%64))&l|int64(uint64(d)>>(uint(k)%64))&j|(int64(uint64(d)>>(uint(i)%64))&h|int64(uint64(d)>>(uint(g)%64))))
goto a
h:J=int64(*_u8(a,uint32(b)+5))
K=int64(*_u8(a,uint32(b)+3))
L=int64(*_u8(a,uint32(b)+2))
N=int64(*_u8(a,uint32(b)+4))
w=int32(*_u8(a,uint32(b)+1))
x=int32(*_i8(a,uint32(b)))
c=J|(K<<16|L<<24|N<<8)|base.I64_extend_i32_u(w|x<<8)<<32
goto a
g:e= *_i32(a,uint32(b))
f=8
c=base.I64_extend_i32_s(int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(e,f))
goto a
f:t=int32(*_u8(a,uint32(b)+2))
u=int32(*_u8(a,uint32(b)+1))
v=int32(*_i8(a,uint32(b)))
c=base.I64_extend_i32_s(t|(u<<8|v<<16))
goto a
e:r=int32(*_u8(a,uint32(b)+1))
s=int32(*_i8(a,uint32(b)))
c=base.I64_extend_i32_s(r|s<<8)
goto a
b:return 0
k:C=int32(*_i8(a,uint32(l2)+24))
return C
l:D=int32(*_i8(a,uint32(l2)+25))
return D
m:F=Fn23267(m,l0,l1,l2,1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
return F
}
func Fn23372(m*base.Module,l0 int32){a:=m.M
var h,i,j,d,k,l,n,o,p,q,r,s,t,u,v,b int32
var c,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,e int32
var f,g int64
_,_,_,_=p,r,H,J
Fn23377(m,l0+168)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l0)+64))
if i!=0{goto c
}
j= *_i32(a,uint32(l0)+44)
d=j-8
f= *_i64(a,uint32(d))
if 2<=uint64(f){goto f
}
k= *(*int32)(unsafe.Add(a,_consts[168]))
if k!=0{goto g
}
h:t= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[t].(func(*base.Module,int32))(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:v=1
*_u8(a,uint32(l0)+64)=uint8(v)
*_i64(a,uint32(l0)+56)=0
*_i64(a,uint32(l0)+48)=100
*_i32(a,uint32(l0)+44)=l0+66
b= *_i32(a,uint32(l0)+32)
if b==0{goto b
}
c= *_i32(a,uint32(l0)+36)
if c==0{goto d
}
w= *_i32(a,uint32(c)+356)
if uint32(w)<=uint32(b){goto e
}
x= *_i32(a,uint32(c)+348)
if uint32(x)<=uint32(b){goto i
}
z= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(z){goto e
}
A= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=A
*_i32(a,uint32(c)+336)=b
b:e=0
*_i32(a,uint32(l0)+32)=e
g=0
*_i64(a,uint32(l0)+4)=g
*_i64(a,uint32(l0)+24)=g
*_u8(a,uint32(l0)+20)=uint8(e)
*_i32(a,uint32(l0)+12)=e
return
a:return
f: *_i64(a,uint32(d))=f-1
goto c
g:l= *(*int32)(unsafe.Add(a,_consts[175]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=s-1
goto h
d:D= *(*int32)(unsafe.Add(a,_consts[168]))
if D!=0{goto j
}
k:L= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e:B= *_i32(a,uint32(c)+528)
if B==0{goto d
}
Fn22852(m,c,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:y= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=y
*_i32(a,uint32(c)+344)=b
goto b
j:E= *(*int32)(unsafe.Add(a,_consts[175]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=28166848
I= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=I-F
J=28166884
K= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=K-1
goto k
}
func Fn23377(m*base.Module,l0 int32){a:=m.M
var g,h,i,j,k,d,l,n,o,p,q,r,s,t,u,v int32
var e,w,b,c,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P int32
var f int64
_,_,_,_=q,s,I,K
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
j=int32(*_u8(a,uint32(l0)+36))
if j!=0{goto f
}
g:w= *_i32(a,uint32(l0)+8)
if w!=0{goto h
}
i:P=m.G0
m.G0=P+32
return
e:base.Wasm_trap_unreachable()
for{}
f:k= *_i32(a,uint32(l0)+12)
d=k-8
f= *_i64(a,uint32(d))
if 2<=uint64(f){goto j
}
l= *(*int32)(unsafe.Add(a,_consts[168]))
if l!=0{goto k
}
l:u= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m:e=0
*_u8(a,uint32(l0)+36)=uint8(e)
*_i32(a,uint32(l0)+20)=e
*_i32(a,uint32(l0)+12)=e
goto g
j: *_i64(a,uint32(d))=f-1
goto m
k:n= *(*int32)(unsafe.Add(a,_consts[175]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,d)
a=m.M
p=m.ExcPending
if p==0{q=28166848
r= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=r-o
s=28166884
t= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=t-1
goto l
}
a:return
h:b= *_i32(a,uint32(l0))
if b==0{goto b
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
x= *_i32(a,uint32(c)+356)
if uint32(x)<=uint32(b){goto d
}
y= *_i32(a,uint32(c)+348)
if uint32(y)<=uint32(b){goto n
}
A= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(A){goto d
}
B= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=B
*_i32(a,uint32(c)+336)=b
b: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
goto i
c:E= *(*int32)(unsafe.Add(a,_consts[168]))
if E!=0{goto o
}
p:N= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
d:C= *_i32(a,uint32(c)+528)
if C==0{goto c
}
Fn22852(m,c,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
n:z= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=z
*_i32(a,uint32(c)+344)=b
goto b
o:F= *(*int32)(unsafe.Add(a,_consts[175]))
G=m.T0[F].(func(*base.Module,int32)int32)(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=28166848
J= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=J-G
K=28166884
L= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=L-1
goto p
}
func Fn23440(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,g,s,t,u,v,h,w,x,y,c,z,A int32
var B,C,D,d,E,F,G,e,H,I,J,K,f,b,L,N int32
var i,j,k,l,n,O int64
_=F
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
r=int32(*_u8(a,uint32(l0)+220))
if r==3{goto a
}
g= *_i32(a,uint32(l0))
if g!=0{goto f
}
u= *(*int32)(unsafe.Add(a,_consts[168]))
if u!=0{goto g
}
I= *(*int32)(unsafe.Add(a,_consts[170]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,16)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
f=J
h:if f==0{goto a
}
b=f
d:n=0
*_i64(a,uint32(b))=n
*_i64(a,uint32(b)+8)=n
*_i32(a,uint32(b))=l1
O= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+4)=O
L= *_i32(a,uint32(l0)+280)
*_i32(a,uint32(b)+12)=L
*_i32(a,uint32(l0)+280)=b
a:N=m.G0
m.G0=N+32
return
e:base.Wasm_trap_unreachable()
for{}
f:s=Fn22872(m,g,16)
a=m.M
t=m.ExcPending
if t==0{f=s
goto h
}
b:return
g:v= *(*int32)(unsafe.Add(a,_consts[169]))
h=m.T0[v].(func(*base.Module,int32)int32)(m,16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[171]))
if uint32(x)<=15{goto i
}
j:i= *(*int64)(unsafe.Add(a,_consts[172]))
if i<=0{goto c
}
j=base.I64_extend_i32_s(h)
k=int64(*(*uint32)(unsafe.Add(a,_consts[173])))
if i-j<=k{goto k
}
*(*int32)(unsafe.Add(a,_consts[174]))=0
c:y= *(*int32)(unsafe.Add(a,_consts[170]))
c=m.T0[y].(func(*base.Module,int32)int32)(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if c==0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[175]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[173]))
d=B+D
*(*int32)(unsafe.Add(a,_consts[173]))=d
E= *(*int32)(unsafe.Add(a,_consts[176]))
if uint32(E)<uint32(d){goto l
}
m:F=28166884
G= *(*int32)(unsafe.Add(a,_consts[177]))
e=G+1
*(*int32)(unsafe.Add(a,_consts[177]))=e
H= *(*int32)(unsafe.Add(a,_consts[178]))
if uint32(e)<=uint32(H){b=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[178]))=e
b=c
goto d
i: *(*int32)(unsafe.Add(a,_consts[171]))=16
goto j
k: *(*int32)(unsafe.Add(a,_consts[174]))=1
l= *(*int64)(unsafe.Add(a,_consts[179]))
if l==0{goto c
}
if k<l-j{goto c
}
goto a
l: *(*int32)(unsafe.Add(a,_consts[176]))=d
goto m
}
func Fn23870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,w,x,f,b,y,z,g,A,c,d,e,n,o,B,p int32
var q,r,C,h,i,j,s,D,E,t,u,k,F,G,H,I int32
var J,K,L,N,O,P,l,Q int32
_,_=J,L
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
if l1==186{goto e
}
f=l3+1
b=Fn22859(m,base.I64_extend_i32_s(f))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{goto f
}
if f!=0{goto g
}
h:if l3!=0{goto i
}
j:g=int32(*_u8(a,uint32(b)))
A=int32(*_i8(a,uint32(g)+uint32(_consts[182])))
if A<0{goto k
}
l:if l4==0{goto m
}
h=b
i=l4
n:j=int32(*_u8(a,uint32(h)))
s=int32(*_u8(a,uint32(i)))
if j==s{goto o
}
D=int32(*_u8(a,uint32(j)+uint32(_consts[183])))
E=int32(*_u8(a,uint32(s)+uint32(_consts[183])))
t=D-E
if t!=0{k=t
goto b
}
p:u=1
h=h+u
i=i+u
goto n
d:base.Wasm_trap_unreachable()
for{}
c:Q=m.G0
m.G0=Q+32
return l
e: *_i32(a,uint32(l5))=1
l=0
goto c
a:return 0
f:Fn22993(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=7
goto c
g:base.MemoryFill(m,b,int32(0),f)
goto h
i:base.MemoryCopy(m,b,l2,l3)
goto j
k:if g==91{goto q
}
c=g
r:d=1
e=b
s:n=int32(*_u8(a,uint32(d+b)))
if c==n{goto t
}
p=n
q=d
u: *_u8(a,uint32(e))=uint8(p)
r=1
d=q+r
e=e+r
goto s
q:c=93
goto r
v:C=0
*_u8(a,uint32(e))=uint8(C)
goto l
t:o=d+1
B=int32(*_u8(a,uint32(b+o)))
if B!=c{goto v
}
p=c
q=o
goto u
b: *_i32(a,uint32(l5))=k
F= *(*int32)(unsafe.Add(a,_consts[168]))
if F!=0{goto w
}
x:O= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l=0
goto c
m:k=1
goto b
o:if j!=0{goto p
}
k=0
goto b
w:G= *(*int32)(unsafe.Add(a,_consts[175]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=N-1
goto x
}
func Fn24001(m*base.Module,l0 int32){a:=m.M
var j,k,l,n,c,f,o,p,g,q,b,r,d,h,s,t int32
var i,u,e,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa int32
_,_,_,_,_,_=z,B,J,L,U,W
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
m.G0=l-32
if l0!=0{goto c
}
d:aa=m.G0
m.G0=aa+32
return
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(l0)+36)
if 0<n{goto e
}
f:b= *_i32(a,uint32(l0)+32)
if b!=0{goto g
}
h:Q= *(*int32)(unsafe.Add(a,_consts[168]))
if Q!=0{goto i
}
j:Y= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[Y].(func(*base.Module,int32))(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
e:c=l0+40
f=0
k:o= *_i32(a,uint32(c))
Fn24001(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=f+1
q= *_i32(a,uint32(l0)+36)
if g<q{c=c+4
f=g
goto k
}
goto f
a:return
g:r= *_i32(a,uint32(b)+8)
if 0<r{goto l
}
m:e= *_i32(a,uint32(b)+4)
if e!=0{goto n
}
o:F= *(*int32)(unsafe.Add(a,_consts[168]))
if F!=0{goto p
}
q:O= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto h
l:d=b+12
h=0
r:s= *_i32(a,uint32(d))
Fn24059(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=h+1
u= *_i32(a,uint32(b)+8)
if i<u{d=d+4
h=i
goto r
}
goto m
n:v= *(*int32)(unsafe.Add(a,_consts[168]))
if v!=0{goto s
}
t:D= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto o
s:w= *(*int32)(unsafe.Add(a,_consts[175]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=C-1
goto t
p:G= *(*int32)(unsafe.Add(a,_consts[175]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=N-1
goto q
i:R= *(*int32)(unsafe.Add(a,_consts[175]))
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=28166848
V= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=V-S
W=28166884
X= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=X-1
goto j
}
func Fn24096(m*base.Module,l0 int32)int32{a:=m.M
var aO,k,z,l,O,aP,n,b,aQ,P,o,Q,A,R,S,T int32
var c,d,B,U,V,W,C,X,p,Y,t,Z,D,aa,ab,E int32
var u,ac,ad,ae,af,ag,ah,aR,ai,e,aS,q,f,g,F,aj int32
var ak,al,G,am,r,an,v,ao,H,ap,aq,I,w,ar,as,at int32
var au,av,aw,aT,ax,h,aU,ay,aV,i,J,az,aA,aB,K,aC int32
var s,aD,x,aE,L,aF,aG,N,y,aH,aI,aJ,aK,aL,aM,aW int32
var aN,j,aX int32
var aY,aZ int64
aO=m.G0
k=aO-16
m.G0=k
z= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+4)
if l!=0{goto f
}
*_i32(a,uint32(l0)+4)=1
o= *_i32(a,uint32(z))
Q=int32(*_i8(a,uint32(o)+1))
A=Q&255
if 0<=Q{goto g
}
R=int32(*_i8(a,uint32(o)+2))
S=R&255
if 0<=R{goto h
}
T=int32(*_i8(a,uint32(o)+3))
if 0<=T{goto i
}
c=o+1
d=k+8
B=int32(*_i8(a,uint32(c)))
if 0<=B{goto j
}
U=255
V=B&U
W=int32(*_i8(a,uint32(c)+1))
C=W&U
if 0<=W{goto k
}
X=int32(*_i8(a,uint32(c)+2))
p=(X&127|V<<14)&2080895
if 0<=X{goto l
}
Y=int32(*_i8(a,uint32(c)+3))
t=(C<<14|Y&127)&2080895
if 0<=Y{goto m
}
Z=int32(*_u8(a,uint32(c)+4))
D=Z|p<<14
aa=base.I32_extend8_s(Z)
if 0<=aa{goto n
}
ab=int32(*_i8(a,uint32(c)+5))
E=ab&255|t<<14
u=t|p<<7
if 0<=ab{goto o
}
ac=int32(*_i8(a,uint32(c)+6))
ad=ac&255|D<<14
if 0<=ac{goto p
}
af=int32(*_i8(a,uint32(c)+7))
ag=af&255|E<<14
ah=ad&2080895
if 0<=af{goto q
}
aR=int32(*_u8(a,uint32(c)+8))
ai=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ag<<8&532709120|(aR|ah<<(uint(ai)%32)))|base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|u<<4)<<32
e=9
a:aS= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+16)=aS&2147483647
q=e+1
d: *_i32(a,uint32(l0)+4)=q
f=q+o
g=l0+24
F=int32(*_i8(a,uint32(f)))
if 0<=F{goto r
}
aj=255
ak=F&aj
al=int32(*_i8(a,uint32(f)+1))
G=al&aj
if 0<=al{goto s
}
am=int32(*_i8(a,uint32(f)+2))
r=(am&127|ak<<14)&2080895
if 0<=am{goto t
}
an=int32(*_i8(a,uint32(f)+3))
v=(G<<14|an&127)&2080895
if 0<=an{goto u
}
ao=int32(*_u8(a,uint32(f)+4))
H=ao|r<<14
ap=base.I32_extend8_s(ao)
if 0<=ap{goto v
}
aq=int32(*_i8(a,uint32(f)+5))
I=aq&255|v<<14
w=v|r<<7
if 0<=aq{goto w
}
ar=int32(*_i8(a,uint32(f)+6))
as=ar&255|H<<14
if 0<=ar{goto x
}
au=int32(*_i8(a,uint32(f)+7))
av=au&255|I<<14
aw=as&2080895
if 0<=au{goto y
}
aT=int32(*_u8(a,uint32(f)+8))
ax=15
*_i64(a,uint32(g))=base.I64_extend_i32_u(av<<8&532709120|(aT|aw<<(uint(ax)%32)))|base.I64_extend_i32_u(int32(uint32(ap)>>3)&ax|w<<4)<<32
h=9
b:aU= *_i32(a,uint32(l0)+4)
ay=h+aU
*_i32(a,uint32(l0)+12)=ay
*_i32(a,uint32(l0)+4)=ay
e:aX= *_i32(a,uint32(l0)+8)
m.G0=k+16
return aX
z:aV= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aV+n+1
i=k+8
J=int32(*_i8(a,uint32(b)))
if 0<=J{goto A
}
az=255
aA=J&az
aB=int32(*_i8(a,uint32(b)+1))
K=aB&az
if 0<=aB{goto B
}
aC=int32(*_i8(a,uint32(b)+2))
s=(aC&127|aA<<14)&2080895
if 0<=aC{goto C
}
aD=int32(*_i8(a,uint32(b)+3))
x=(K<<14|aD&127)&2080895
if 0<=aD{goto D
}
aE=int32(*_u8(a,uint32(b)+4))
L=aE|s<<14
aF=base.I32_extend8_s(aE)
if 0<=aF{goto E
}
aG=int32(*_i8(a,uint32(b)+5))
N=aG&255|x<<14
y=x|s<<7
if 0<=aG{goto F
}
aH=int32(*_i8(a,uint32(b)+6))
aI=aH&255|L<<14
if 0<=aH{goto G
}
aK=int32(*_i8(a,uint32(b)+7))
aL=aK&255|N<<14
aM=aI&2080895
if 0<=aK{goto H
}
aW=int32(*_u8(a,uint32(b)+8))
aN=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(aL<<8&532709120|(aW|aM<<(uint(aN)%32)))|base.I64_extend_i32_u(int32(uint32(aF)>>3)&aN|y<<4)<<32
j=9
c:aY= *_i64(a,uint32(l0)+24)
aZ= *_i64(a,uint32(k)+8)
*_i64(a,uint32(l0)+24)=aY+aZ
*_i32(a,uint32(l0)+4)=j+l+n
goto e
f:O= *_i32(a,uint32(z)+4)
if l<O{goto I
}
J: *_i32(a,uint32(l0)+8)=1
goto e
I:aP= *_i32(a,uint32(z))
n=0
K:b=n+(aP+l)
aQ=int32(*_u8(a,uint32(b)))
if aQ!=0{goto z
}
P=n+1
if l-O+P!=0{n=P
goto K
}
goto J
g: *_i32(a,uint32(l0)+16)=A
q=2
goto d
h: *_i32(a,uint32(l0)+16)=A<<7&16256|S
q=3
goto d
i: *_i32(a,uint32(l0)+16)=S<<7&16256|A<<14&2080768|T
q=4
goto d
j: *_i64(a,uint32(d))=base.I64_extend_i32_u(B)&255
e=1
goto a
k: *_i64(a,uint32(d))=base.I64_extend_i32_u(V<<7&16256|C)
e=2
goto a
l: *_i64(a,uint32(d))=base.I64_extend_i32_u(p|C<<7&16256)
e=3
goto a
m: *_i64(a,uint32(d))=base.I64_extend_i32_u(t|p<<7)
e=4
goto a
n: *_i64(a,uint32(d))=base.I64_extend_i32_u(D|t<<7)|base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
e=5
goto a
o: *_i64(a,uint32(d))=base.I64_extend_i32_u(E|D<<7&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
e=6
goto a
p:ae=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ad&-266354561|E<<(uint(ae)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
e=ae
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(ag&-266354561|ah<<7)|base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
e=8
goto a
r: *_i64(a,uint32(g))=base.I64_extend_i32_u(F)&255
h=1
goto b
s: *_i64(a,uint32(g))=base.I64_extend_i32_u(ak<<7&16256|G)
h=2
goto b
t: *_i64(a,uint32(g))=base.I64_extend_i32_u(r|G<<7&16256)
h=3
goto b
u: *_i64(a,uint32(g))=base.I64_extend_i32_u(v|r<<7)
h=4
goto b
v: *_i64(a,uint32(g))=base.I64_extend_i32_u(H|v<<7)|base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
h=5
goto b
w: *_i64(a,uint32(g))=base.I64_extend_i32_u(I|H<<7&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
h=6
goto b
x:at=7
*_i64(a,uint32(g))=base.I64_extend_i32_u(as&-266354561|I<<(uint(at)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
h=at
goto b
y: *_i64(a,uint32(g))=base.I64_extend_i32_u(av&-266354561|aw<<7)|base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
h=8
goto b
A: *_i64(a,uint32(i))=base.I64_extend_i32_u(J)&255
j=1
goto c
B: *_i64(a,uint32(i))=base.I64_extend_i32_u(aA<<7&16256|K)
j=2
goto c
C: *_i64(a,uint32(i))=base.I64_extend_i32_u(s|K<<7&16256)
j=3
goto c
D: *_i64(a,uint32(i))=base.I64_extend_i32_u(x|s<<7)
j=4
goto c
E: *_i64(a,uint32(i))=base.I64_extend_i32_u(L|x<<7)|base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
j=5
goto c
F: *_i64(a,uint32(i))=base.I64_extend_i32_u(N|L<<7&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
j=6
goto c
G:aJ=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(aI&-266354561|N<<(uint(aJ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
j=aJ
goto c
H: *_i64(a,uint32(i))=base.I64_extend_i32_u(aL&-266354561|aM<<7)|base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
j=8
goto c
}
func Fn24143(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,aC,n,v,c,P,w,Q,R,S,d,x,T,U,V,y int32
var W,j,X,o,Y,z,Z,aa,A,p,ab,ac,ad,ae,af,ag int32
var aD,ah,e,aE,q,r,aF,ai,B,aj,ak,al,C,am,aG,an int32
var ao,aH,aI,b,aJ,h,aK,aL,aM,k,l,D,s,aN,E,F int32
var aO,aP,ap,aq,i,G,t,ar,aQ,as,at,aR,aS,aT,au,u int32
var av,aw,H,I,ax,aU,J,ay,K,g,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,az,L,aA,a3 int32
var f,N,aB int64
O=0
aC=m.G0
n=aC-16
m.G0=n
if O<l3{goto e
}
f:m.G0=n+16
return
e:v=O
g:c=l2+v
P=int32(*_i8(a,uint32(c)))
w=P&255
if 0<=P{q=w
r=1
goto b
}
Q=int32(*_i8(a,uint32(c)+1))
R=Q&255
if 0<=Q{goto h
}
S=int32(*_i8(a,uint32(c)+2))
if 0<=S{goto i
}
d=n+8
x=int32(*_i8(a,uint32(c)))
if 0<=x{goto j
}
T=255
U=x&T
V=int32(*_i8(a,uint32(c)+1))
y=V&T
if 0<=V{goto k
}
W=int32(*_i8(a,uint32(c)+2))
j=(W&127|U<<14)&2080895
if 0<=W{goto l
}
X=int32(*_i8(a,uint32(c)+3))
o=(y<<14|X&127)&2080895
if 0<=X{goto m
}
Y=int32(*_u8(a,uint32(c)+4))
z=Y|j<<14
Z=base.I32_extend8_s(Y)
if 0<=Z{goto n
}
aa=int32(*_i8(a,uint32(c)+5))
A=aa&255|o<<14
p=o|j<<7
if 0<=aa{goto o
}
ab=int32(*_i8(a,uint32(c)+6))
ac=ab&255|z<<14
if 0<=ab{goto p
}
ae=int32(*_i8(a,uint32(c)+7))
af=ae&255|A<<14
ag=ac&2080895
if 0<=ae{goto q
}
aD=int32(*_u8(a,uint32(c)+8))
ah=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(af<<8&532709120|(aD|ag<<(uint(ah)%32)))|base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|p<<4)<<32
e=9
a:aE= *_i32(a,uint32(n)+8)
q=aE&2147483647
r=e
b:aF= *_i32(a,uint32(l1)+8)
ai=aF+q
B=ai-2
*_i32(a,uint32(l1)+8)=B
aj=r+v
ak= *_i32(a,uint32(l1)+4)
al= *_i32(a,uint32(ak))
if al<=0{goto c
}
C=ak+4
am=al
r:aG= *_i32(a,uint32(C))
if B!=aG{goto s
}
ao= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(ao))
aI= *_i32(a,uint32(ao)+4)
b=aH+aI
aJ= *_i32(a,uint32(l1)+12)
h=ai-aJ
if uint32(h)<=127{goto t
}
if uint32(h)<=16383{goto u
}
f=base.I64_extend_i32_s(h)
if uint64(f)<=72057594037927935{goto v
}
*_u8(a,uint32(b)+8)=uint8(f)
K=base.I32_wrap_i64(f)
g=128
aV=int32(uint32(K)>>8)|g
*_u8(a,uint32(b)+7)=uint8(aV)
aW=int32(uint32(K)>>15)|g
*_u8(a,uint32(b)+6)=uint8(aW)
aX=int32(uint32(K)>>22)|g
*_u8(a,uint32(b)+5)=uint8(aX)
aY=base.I32_wrap_i64(int64(uint64(f)>>29))|g
*_u8(a,uint32(b)+4)=uint8(aY)
aZ=base.I32_wrap_i64(int64(uint64(f)>>36))|g
*_u8(a,uint32(b)+3)=uint8(aZ)
a0=base.I32_wrap_i64(int64(uint64(f)>>43))|g
*_u8(a,uint32(b)+2)=uint8(a0)
a1=base.I32_wrap_i64(int64(uint64(f)>>50))|g
*_u8(a,uint32(b)+1)=uint8(a1)
a2=base.I32_wrap_i64(int64(uint64(f)>>57))|g
*_u8(a,uint32(b))=uint8(a2)
az=9
w:L=az
d: *_i32(a,uint32(l1)+12)=B
aA= *_i32(a,uint32(l1))
a3= *_i32(a,uint32(aA)+4)
*_i32(a,uint32(aA)+4)=a3+L
c:if aj<l3{v=aj
goto g
}
goto f
h:q=w<<7&16256|R
r=2
goto b
i:q=R<<7&16256|w<<14&2080768|S
r=3
goto b
j: *_i64(a,uint32(d))=base.I64_extend_i32_u(x)&255
e=1
goto a
k: *_i64(a,uint32(d))=base.I64_extend_i32_u(U<<7&16256|y)
e=2
goto a
l: *_i64(a,uint32(d))=base.I64_extend_i32_u(j|y<<7&16256)
e=3
goto a
m: *_i64(a,uint32(d))=base.I64_extend_i32_u(o|j<<7)
e=4
goto a
n: *_i64(a,uint32(d))=base.I64_extend_i32_u(z|o<<7)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
e=5
goto a
o: *_i64(a,uint32(d))=base.I64_extend_i32_u(A|z<<7&266354560)|base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
e=6
goto a
p:ad=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ac&-266354561|A<<(uint(ad)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(p)>>11))<<32
e=ad
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(af&-266354561|ag<<7)|base.I64_extend_i32_u(int32(uint32(p)>>4))<<32
e=8
goto a
s:an=am-1
if an!=0{C=C+4
am=an
goto r
}
goto c
t: *_u8(a,uint32(b))=uint8(h)
L=1
goto d
u:aK=h&127
*_u8(a,uint32(b)+1)=uint8(aK)
aL=int32(uint32(h)>>7)|128
*_u8(a,uint32(b))=uint8(aL)
L=2
goto d
v:aM=m.G0
k=aM-16
N=f
l=1
D=k+3
s=0
x:aN=base.I32_wrap_i64(N)|128
*_u8(a,uint32(s+(k+6)))=uint8(aN)
E=1
F=s+E
aB=int64(uint64(N)>>7)
if aB!=0{N=aB
l=l+E
D=D+E
s=F
goto x
}
aO=int32(*_u8(a,uint32(k)+6))
aP=aO&127
*_u8(a,uint32(k)+6)=uint8(aP)
ap=l&3
aq=0
if 4<=uint32(l){goto y
}
av=s
aw=aq
z:H=b+aw
I=k+6+av
ax=ap
A:aU=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(H))=uint8(aU)
J=1
ay=ax-J
if ay!=0{H=H+J
I=I-J
ax=ay
goto A
}
B:az=F
goto w
y:i=D
G=aq
C:t=b+G
ar=3
aQ=int32(*_u8(a,uint32(i+ar)))
*_u8(a,uint32(t))=uint8(aQ)
as=1
at=2
aR=int32(*_u8(a,uint32(i+at)))
*_u8(a,uint32(t+as))=uint8(aR)
aS=int32(*_u8(a,uint32(i+as)))
*_u8(a,uint32(t+at))=uint8(aS)
aT=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(t+ar))=uint8(aT)
au=4
u=G+au
if l&-4!=u{i=i-au
G=u
goto C
}
if ap==0{goto B
}
av=u^ -1+F
aw=u
goto z
}
func Fn24268(m*base.Module,l0 int32){a:=m.M
var h,q,i,j,c,k,l,r,d,s,t,u,v,w,x,y int32
var z,A,B,C,e,n,o,f,D,E,F,G,H,I,J,K int32
var L,N,p,g,O,P,Q,R,S,T,U,V,W,X int32
var b int64
_,_,_,_,_,_=w,y,H,J,S,U
h=0
q= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+28)
if i==h{goto b
}
j= *_i32(a,uint32(l0)+20)
if 0<j{goto c
}
f=i
d:D= *(*int32)(unsafe.Add(a,_consts[168]))
if D!=0{goto e
}
f:L= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[L].(func(*base.Module,int32))(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:p=0
*_i32(a,uint32(l0)+28)=p
*_i32(a,uint32(l0)+20)=p
g= *_i32(a,uint32(l0)+12)
if g!=0{goto g
}
h:b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+4)=q
return
c:c=12
k=h
l=j
i:r= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(r+c))
if d!=0{goto j
}
e=l
k:n=k+1
if n<e{c=c+24
k=n
l=e
goto i
}
o= *_i32(a,uint32(l0)+28)
if o==0{goto b
}
f=o
goto d
j:s= *(*int32)(unsafe.Add(a,_consts[168]))
if s!=0{goto l
}
m:A= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[A].(func(*base.Module,int32))(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+20)
e=C
goto k
l:t= *(*int32)(unsafe.Add(a,_consts[175]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,d)
a=m.M
v=m.ExcPending
if v==0{w=28166848
x= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=z-1
goto m
}
a:return
e:E= *(*int32)(unsafe.Add(a,_consts[175]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=28166848
I= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=I-F
J=28166884
K= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=K-1
goto f
g:O= *(*int32)(unsafe.Add(a,_consts[168]))
if O!=0{goto n
}
o:W= *(*int32)(unsafe.Add(a,_consts[181]))
m.T0[W].(func(*base.Module,int32))(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto h
n:P= *(*int32)(unsafe.Add(a,_consts[175]))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=28166848
T= *(*int32)(unsafe.Add(a,_consts[173]))
*(*int32)(unsafe.Add(a,_consts[173]))=T-Q
U=28166884
V= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=V-1
goto o
}
func Fn24358(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,o,d,f,g,h,p,q,i,r,s,t,u,e,v,j int32
var w,x,y,z,A,B,k,C,D,E,F,G,l,H,I,J int32
var K,n,b int32
c=0
o=m.G0
d=o-16
m.G0=d
f= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(l2))=uint8(c)
if f==c{b=c
goto a
}
g= *_i32(a,uint32(f)+160)
if g== -1{b=c
goto a
}
*_i32(a,uint32(d)+12)=513
*_i32(a,uint32(d)+8)=g
h=Fn24987(m,d+8,1,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if h<0{goto e
}
if h==0{goto f
}
A=int32(*_u8(a,uint32(d)+15))
if A&114!=0{goto g
}
if l1==0{goto c
}
G=int32(*_u8(a,uint32(l1)+1075))
if G&64==0{goto c
}
l= *_i32(a,uint32(l1)+2064)
if l!=0{goto h
}
d:I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+8)
if J<=0{goto c
}
Fn24491(m,l1,l0,8877917,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c:n=1
*_u8(a,uint32(l2))=uint8(n)
b=n
a:m.G0=d+16
return b
b:return 0
e:if l1==0{b=c
goto a
}
q=int32(*_u8(a,uint32(l1)+1075))
if q&64==0{b=c
goto a
}
i= *_i32(a,uint32(l1)+2064)
if i!=0{goto i
}
j:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+8)
if t<=0{b=c
goto a
}
Fn24491(m,l1,l0,9090417,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=c
goto a
i:r= *_i32(a,uint32(i)+4)
if r<=0{b=c
goto a
}
goto j
f:e=1
if l1==0{b=e
goto a
}
v=int32(*_u8(a,uint32(l1)+1075))
if v&64==0{b=e
goto a
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto k
}
l:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+8)
if y<=0{b=e
goto a
}
Fn24491(m,l1,l0,8878035,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=e
goto a
k:w= *_i32(a,uint32(j)+4)
if w<=0{b=e
goto a
}
goto l
g:if l1==0{b=c
goto a
}
B=int32(*_u8(a,uint32(l1)+1075))
if B&64==0{b=c
goto a
}
k= *_i32(a,uint32(l1)+2064)
if k!=0{goto m
}
n:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+8)
if E<=0{b=c
goto a
}
Fn24491(m,l1,l0,9090375,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=c
goto a
m:C= *_i32(a,uint32(k)+4)
if C<=0{b=c
goto a
}
goto n
h:H= *_i32(a,uint32(l)+4)
if H<=0{goto c
}
goto d
goto d
}
func Fn24563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,t,b,h,e,u,v,w,x,y,i,f,z,A,j int32
var B,k,C,g,D,E,F,l,G,H,I,n,J,o,d,K int32
var p,L,q,N,c int32
var O int64
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
if l2&1!=0{goto f
}
h=0
g:if h==0{goto h
}
y= *_i32(a,uint32(l1)+uint32(_consts[184]))
if y==0{goto i
}
i=l1+16
f=0
j:if f<64{goto k
}
z=Fn24802(m,l0)
a=m.M
O=Fn24396(m,l0,z)
a=m.M
if 0<=O{j=0
goto c
}
Fn24486(m,l0,9077375,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=28
a:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
f:h=l4
goto g
h:e= *_i32(a,uint32(l1)+4)
if e==0{goto l
}
u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+16)
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,l2,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=w
goto a
l:c=23
goto a
b:return 0
i:c=23
goto a
m:L= *_i32(a,uint32(l1)+uint32(_consts[184]))
q= *_i32(a,uint32(L)+92)
if uint32(q)<=4294967265{c=23
goto a
}
N=int32(*_u8(a,uint32(q)+uint32(_consts[185])))
c=N
goto a
c: *_i32(a,uint32(b))=16384
*_i32(a,uint32(b)+4)=i
B= *_i32(a,uint32(l1)+uint32(_consts[184]))
k=Fn25770(m,B,b+12,b+8,b,b+4,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
g= *_i32(a,uint32(l1)+4)
if g==0{c=23
goto a
}
D= *_i32(a,uint32(b))
E= *_i32(a,uint32(g))
F= *_i32(a,uint32(E)+16)
l=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,l2,i,16384-D)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if l!=0{c=l
goto a
}
switch k-1{case 0:goto n
case 1,2:d=0
goto d
default:}
goto m
k:j=f+1
goto c
d:K= *_i32(a,uint32(b)+12)
p=0
if base.B2i32(k==3)|base.B2i32(K!=p)==p{c=d
goto a
}
if d==0{f=j
goto j
}
c=d
goto a
n:H= *_i32(a,uint32(l1)+uint32(_consts[184]))
Fn25769(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
n=0
*_i32(a,uint32(l1)+uint32(_consts[184]))=n
J= *_i32(a,uint32(b)+12)
if J!=0{goto o
}
o=n
p:d=o
goto d
o:o=23
goto p
}
func Fn24657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,c,f,p,q,r,s,g,t,h,u,v,w,d int32
var x,y,j,z,A,e,B,k,C,D,i,E,F,b int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
c=o-32
m.G0=c
if l2&1==0{goto f
}
g= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+4)
h=Fn24655(m,l0,g+16,t,l3,l4,c+28)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if h!=0{goto g
}
y= *_i32(a,uint32(g)+24)
if y==8{goto h
}
i=0
if l2&128==i{b=i
goto a
}
E=int32(*_u8(a,uint32(l0)+279))
if E&1!=0{b=i
goto a
}
Fn24486(m,l0,8852870,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=18
a:m.G0=c+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:f= *_i32(a,uint32(l1)+4)
if f==0{goto i
}
p= *_i32(a,uint32(f))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,l2,l3,l4)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=r
goto a
i:b=23
goto a
b:return 0
g:v= *_i32(a,uint32(g)+28)
switch v-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
default:d=9267225
}
c: *_i32(a,uint32(c)+16)=d
Fn24486(m,l0,8856271,c+16)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=h
goto a
n:d=8402354
goto c
m:d=9003827
goto c
l:d=9003854
goto c
k:d=8988702
goto c
j:d=8679593
goto c
o:Fn24486(m,l0,8783217,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=h
goto a
h:j= *_i32(a,uint32(c)+28)
z=int32(*_u16(a,uint32(l0)+277))
A=z|8
*_u16(a,uint32(l0)+277)=uint16(A)
e=0
if l0==e{b=e
goto a
}
if j==l4{b=e
goto a
}
B=int32(*_u8(a,uint32(l0)+1075))
if B&64==0{b=e
goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto p
}
d: *_i32(a,uint32(c))=l4-j
Fn24489(m,l0,8581691,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=e
goto a
p:C= *_i32(a,uint32(k)+4)
if C<=0{b=e
goto a
}
goto d
goto d
}
func Fn24867(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,ab,b,ac,ad,t,d,ae,f,u,v,w,h,e,c,x int32
var y,z,af,A,B,C,ag,ah,i,D,E,ai,j,k,F,aj int32
var G,l,H,I,J,K,ak,L,N,O,al,am,n,P,Q,an int32
var o,p,R,ao,S,q,T,ap,U,V,W,X,r,aq,Y,ar int32
var as,at,Z,au,aa,av,aw,ax,ay,az,aA,s int32
g=0
ab=m.G0
b=ab-48
m.G0=b
ac=int32(*_u8(a,uint32(l0)+1061))
if ac!=2{h=g
e=g
goto c
}
ad= *_i32(a,uint32(l2))
if ad==0{goto g
}
t=1
d= *_i32(a,uint32(l1)+104)
ae=Fn37997(m,d)
a=m.M
f=Fn37984(m,d,47,ae+t)
a=m.M
if f==d{goto h
}
u=f-d
i:if f!=0{goto j
}
v=0
k:if f!=0{goto l
}
w=0
m:h=v
e=w
c:c=l0+804
x=28
y=0
z= *_i32(a,uint32(c))
af=int32(*_u8(a,uint32(c)+62))
A=int32(*_u8(a,uint32(af)+uint32(_consts[186])))
B=A&x
C= *_i32(a,uint32(z+B<<2))
if C==y{goto n
}
ag= *_i32(a,uint32(c)+4)
ah= *_i32(a,uint32(c)+8)
i=B
D=C
E=y
o:ai=int32(*_u8(a,uint32(i+ag)))
if ai==x{l=D
goto d
}
j=0
k=(i+1)&A
F= *_i32(a,uint32(z+k<<2))
if F==j{l=j
goto d
}
aj=int32(*_u8(a,uint32(k+ah)))
G=E+1
if uint32(G&255)<=uint32(aj){i=k
D=F
E=G
goto o
}
l=j
d:H=l
p:if H!=0{goto q
}
ap=int32(*_u8(a,uint32(l0)+2165))
if ap&64!=0{goto r
}
U=9183177
s:V=U
t: *_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+32)=V
if e!=0{goto u
}
W=9844351
v: *_i32(a,uint32(b)+44)=W
if e!=0{goto w
}
X=9844351
x: *_i32(a,uint32(b)+36)=X
r=Fn24729(m,8604535,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if r==0{goto y
}
*_i32(a,uint32(b)+16)=r
Y=Fn24833(m,l0,l1,8635152,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *(*int32)(unsafe.Add(a,_consts[187]))
m.T0[as].(func(*base.Module,int32))(m,r)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if Y!=0{s=Y
goto e
}
Z=int32(*_u8(a,uint32(l1)+152))
if Z==33{goto a
}
au=int32(*_u8(a,uint32(l0)+1075))
if au&64==0{goto a
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto z
}
ax= *(*int32)(unsafe.Add(a,_consts[188]))
if ax<=0{goto a
}
A: *_i32(a,uint32(b)+4)=9183177
ay= *_i32(a,uint32(Z<<2)+uint32(_consts[189]))
*_i32(a,uint32(b))=ay
Fn24498(m,l0,9158798,b)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
a:aA=33
*_u8(a,uint32(l1)+152)=uint8(aA)
s=0
e:m.G0=b+48
return s
g:h=g
e=0
goto c
h:u=t
goto i
j:v=u
goto k
l:w=d
goto m
n:H=0
goto p
q:I=28
J=0
K= *_i32(a,uint32(c))
ak=int32(*_u8(a,uint32(c)+62))
L=int32(*_u8(a,uint32(ak)+uint32(_consts[186])))
N=L&I
O= *_i32(a,uint32(K+N<<2))
if O==J{goto B
}
al= *_i32(a,uint32(c)+4)
am= *_i32(a,uint32(c)+8)
n=N
P=O
Q=J
C:an=int32(*_u8(a,uint32(n+al)))
if an==I{q=P
goto f
}
o=0
p=(n+1)&L
R= *_i32(a,uint32(K+p<<2))
if R==o{q=o
goto f
}
ao=int32(*_u8(a,uint32(p+am)))
S=Q+1
if uint32(S&255)<=uint32(ao){n=p
P=R
Q=S
goto C
}
q=o
f:T=q
D:V=T
goto t
B:T=0
goto D
r:U=9182649
goto s
u:W=e
goto v
w:X=9718121
goto x
b:return 0
y:s=27
goto e
z:av= *_i32(a,uint32(aa)+4)
if av<=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[188]))
if 0<aw{goto A
}
goto a
goto a
}
func Fn25197(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bR,n,ar,a6,d,bS,bT,t,as,bU,at,au,a7,bV,a8,a9 int32
var ba,av,aw,bW,ax,bb,ay,az,bc,bX,D,E,bY,K,F,bd int32
var bZ,be,aA,aB,bf,L,N,O,q,bg,aC,b0,b1,bh,b2,b3 int32
var P,bi,r,b4,e,aD,bj,Q,bk,aE,R,u,v,G,bl,bm int32
var S,bn,aF,aG,aH,aI,T,aJ,bo,b5,U,b6,bp,c,aK,k int32
var f,bq,br,h,g,b7,aL,V,bs,b8,aM,W,bt,b9,aN,X int32
var bu,ca,bv,aO,aP,bw,Y,H,cb,aQ,Z,cc,aR,aa,cd,aS int32
var ab,ce,bx,aT,by,ac,ad,w,x,y,cf,bz,bA,i,j,l int32
var I,cg,aU,bB,aV,bC,z,A,ae,af,ag,bD,ah,bE,ai,aW int32
var aX,aj,aY,aZ,bF,ch,o,ak,B,J,ci,s,C,a0,bG,a1 int32
var al,am,an,bH,bI,cj,ao,bJ,ck,bK,cl,bL,cm,a2,a3,a4 int32
var bM,ap,cn,co,a5,bN,b,cp,cq,bO,cr,bP,cs,p int32
var aq,bQ,ct,cu int64
_=bS
bR=m.G0
n=bR-16
m.G0=n
ar=22
if uint32(l2)<4{p=ar
goto c
}
a6=l2-2
d=l1+1
bS=9488572
bT=m.G0
t=bT-32
aq=0
*_i64(a,uint32(t)+24)=aq
*_i64(a,uint32(t)+16)=aq
*_i64(a,uint32(t)+8)=aq
*_i64(a,uint32(t))=aq
as=int32(*(*uint8)(unsafe.Add(a,_consts[190])))
if as==0{goto w
}
bU=int32(*(*uint8)(unsafe.Add(a,_consts[191])))
if bU!=0{goto x
}
az=0
y:bc=az+1
bX=int32(*_u8(a,uint32(d+az)))
if bX==as{az=bc
goto y
}
D=bc-1
m:if a6!=D{goto z
}
P=a6
bi=ar
A:r=0
*_u8(a,uint32(P+d))=uint8(r)
b4=m.G0
e=b4-16
m.G0=e
switch int32(1){case 0:goto B
case 1:goto C
default:b= -1
}
a:m.G0=e+16
if b!=1{p=bi
goto c
}
cp=Fn25400(m,2,n,d,P+1)
a=m.M
cq=m.ExcPending
if cq!=0{goto n
}
if cp==0{goto D
}
bP=P
E:cs=93
*_u8(a,uint32(bP+d))=uint8(cs)
p=0
c:m.G0=n+16
return p
w:D=0
goto m
x:at=9488573
au=as
F:a7=t+int32(uint32(au)>>3)&28
bV= *_i32(a,uint32(a7))
a8=1
*_i32(a,uint32(a7))=int32(int64(bV)|int64(a8<<(uint(au)%32)))
a9=int32(*_u8(a,uint32(at)))
if a9!=0{at=at+a8
au=a9
goto F
}
ba=int32(*_u8(a,uint32(d)))
if ba==0{ay=d
goto o
}
av=d
aw=ba
G:bW= *_i32(a,uint32(t+int32(uint32(aw)>>3)&28))
if int32(uint32(bW)>>(uint(aw)%32))&1==0{ay=av
goto o
}
ax=av+1
bb=int32(*_u8(a,uint32(ax)))
if bb!=0{av=ax
aw=bb
goto G
}
ay=ax
o:D=ay-d
goto m
z:E=d+D
bY=int32(*_u8(a,uint32(E)))
if bY!=37{p=ar
goto c
}
K=50
F=E+1
bd=int32(*_u8(a,uint32(F)))
if bd!=K{goto H
}
bZ=int32(*_u8(a,uint32(E+2)))
if bZ!=53{L=K
N=F
goto h
}
be=E+3
aA=int32(*_u8(a,uint32(be)))
if aA==0{L=K
N=F
goto h
}
if aA==93{L=K
N=F
goto h
}
aB=aA
bf=be
I:if aB!=0{L=aB
N=bf
goto h
}
p=22
goto c
h:O=L
q=0
J:if O&255==93{goto p
}
if 14<uint32(q){goto p
}
*_u8(a,uint32(q+n))=uint8(O)
bg=int32(*_u8(a,uint32(q+(N+1))))
if bg!=0{O=bg
q=q+1
goto J
}
p=22
goto c
H:aB=bd
bf=F
goto I
p:aC=22
if q==0{p=aC
goto c
}
if O&255!=93{p=aC
goto c
}
b0=0
*_u8(a,uint32(q+n))=uint8(b0)
b1= *(*int32)(unsafe.Add(a,_consts[192]))
bh=m.T0[b1].(func(*base.Module,int32)int32)(m,n)
a=m.M
b2=m.ExcPending
if b2!=0{goto n
}
*_i32(a,uint32(l0)+20)=bh
if bh==0{goto K
}
b3=93
*_u16(a,uint32(E))=uint16(b3)
P=D
bi=aC
goto A
n:return 0
K:p=7
goto c
C:bQ=0
*_i64(a,uint32(e)+8)=bQ
*_i64(a,uint32(e))=bQ
U=int32(*_u8(a,uint32(d)))
if U==0{b=U
goto a
}
if U==58{goto L
}
bp=d
M:c=bp
aK=U
k=r
f=r
N:bq=255
br=aK&bq
h=k+e
if uint32((aK-48)&bq)<10{goto q
}
g=0
switch br-46{case 0:i=g
j=c
l=f
goto b
default:b=g
goto a
case 12:goto O
case 19,20,21,22,23,24,51,52,53,54,55,56:goto q
}
B:aD=0
*_u8(a,uint32(e))=uint8(aD)
bj=int32(*_u8(a,uint32(d)))
if bj==aD{b=aD
goto a
}
Q=bj
bk=r
aE=l1+2
R=r
u=e
v=r
P:if uint32((Q-48)&255)<=9{goto Q
}
aF=0
if Q&255!=46{b=aF
goto a
}
if R==0{b=aF
goto a
}
if v==4{b=aF
goto a
}
aG=0
*_u8(a,uint32(u)+1)=uint8(aG)
aH=aG
aI=u+1
T=v
aJ=aG
r:bo=int32(*_u8(a,uint32(aE)))
if bo!=0{Q=bo
bk=aH
aE=aE+1
R=aJ
u=aI
v=T
goto P
}
if T<4{b=0
goto a
}
b5= *_i32(a,uint32(e))
*_i32(a,uint32(n))=b5
b=1
goto a
Q:G=0
bl=bk&255
if base.B2i32(bl==G)&base.B2i32(R!=G)!=0{b=G
goto a
}
bm=255
S=bl*10+Q&bm-48
if uint32(bm)<uint32(S){b=G
goto a
}
*_u8(a,uint32(u))=uint8(S)
if R!=0{aH=S
aI=u
T=v
aJ=1
goto r
}
if 3<v{b=G
goto a
}
bn=1
aH=S
aI=u
T=v+bn
aJ=bn
goto r
i:ct= *_i64(a,uint32(e)+8)
*_i64(a,uint32(n)+8)=ct
cu= *_i64(a,uint32(e))
*_i64(a,uint32(n))=cu
b=1
goto a
e:b=0
goto a
L:b6=int32(*_u8(a,uint32(d)+1))
if b6!=58{goto e
}
bp=l1+2
goto M
j:if C!=0{goto R
}
if s==16{goto i
}
goto e
S:s=k
C=k+e
goto j
f:if 14<uint32(k){goto e
}
ci=int32(uint32(B)>>8)
*_u8(a,uint32(h))=uint8(ci)
*_u8(a,uint32(h+1))=uint8(B)
s=k+2
C=J
goto j
k:B=ak
J=h
goto f
b:if 12<uint32(k){b=i
goto a
}
I=0
cg=m.G0
aU=cg-16
*_u8(a,uint32(aU)+12)=uint8(I)
bB=int32(*_u8(a,uint32(j)))
if bB==I{o=I
goto d
}
aV=j+1
bC=I
z=I
A=aU+12
ae=r
af=bB
T:if uint32((af-48)&255)<=9{goto U
}
ai=0
if ae==ai{o=ai
goto d
}
if af!=46{o=ai
goto d
}
if z==4{o=ai
goto d
}
aW=0
*_u8(a,uint32(A)+1)=uint8(aW)
aX=aW
aj=z
aY=A+1
aZ=aW
s:bF=int32(*_u8(a,uint32(aV)))
if bF!=0{aV=aV+1
bC=aX
z=aj
A=aY
ae=aZ
af=bF
goto T
}
if aj<4{o=0
goto d
}
ch= *_i32(a,uint32(aU)+12)
*_i32(a,uint32(h))=ch
o=1
d:if o==0{b=i
goto a
}
s=k+4
C=l
goto j
V:if by!=46{b=g
goto a
}
i=g
j=H
l=h
goto b
g:if 14<uint32(k){goto e
}
cf=int32(uint32(w)>>8)
*_u8(a,uint32(h))=uint8(cf)
*_u8(a,uint32(h+1))=uint8(w)
bz=k+2
bA=int32(*_u8(a,uint32(x)))
if bA!=0{c=x
aK=bA
k=bz
f=y
goto N
}
s=bz
C=y
goto j
O:if f!=0{b=g
goto a
}
Y=int32(*_u8(a,uint32(c)+1))
if Y==0{goto S
}
H=c+1
if uint32((Y-48)&255)<10{goto t
}
switch Y&255-46{case 0:i=g
j=H
l=h
goto b
default:b=g
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto t
}
q:b7=int32(*_u8(a,uint32(br)+uint32(_consts[193])))
aL=b7&15
V=int32(*_u8(a,uint32(c)+1))
if V==0{B=aL
J=f
goto f
}
if uint32((V-48)&255)<10{goto W
}
bs=0
switch V&255-46{case 0:i=bs
j=c
l=f
goto b
default:b=bs
goto a
case 12:w=aL
x=c+2
y=f
goto g
case 19,20,21,22,23,24,51,52,53,54,55,56:}
W:b8=int32(*_u8(a,uint32(V)+uint32(_consts[193])))
aM=b8&15|aL<<4
W=int32(*_u8(a,uint32(c)+2))
if W==0{B=aM
J=f
goto f
}
if uint32((W-48)&255)<10{goto X
}
bt=0
switch W&255-46{case 0:i=bt
j=c
l=f
goto b
default:b=bt
goto a
case 12:w=aM
x=c+3
y=f
goto g
case 19,20,21,22,23,24,51,52,53,54,55,56:}
X:b9=int32(*_u8(a,uint32(W)+uint32(_consts[193])))
aN=b9&15|aM<<4
X=int32(*_u8(a,uint32(c)+3))
if X==0{B=aN
J=f
goto f
}
if uint32((X-48)&255)<10{goto Y
}
bu=0
switch X&255-46{case 0:i=bu
j=c
l=f
goto b
default:b=bu
goto a
case 12:w=aN
x=c+4
y=f
goto g
case 19,20,21,22,23,24,51,52,53,54,55,56:}
Y:ca=int32(*_u8(a,uint32(X)+uint32(_consts[193])))
bv=ca&15|aN<<4
aO=int32(*_u8(a,uint32(c)+4))
if aO==0{B=bv
J=f
goto f
}
aP=0
if uint32((aO-48)&255)<10{b=aP
goto a
}
bw=aO&255
if bw==58{goto Z
}
if bw==46{i=aP
j=c
l=f
goto b
}
b=aP
goto a
Z:w=bv
x=c+5
y=f
goto g
t:cb=int32(*_u8(a,uint32(Y)+uint32(_consts[193])))
aQ=cb&15
Z=int32(*_u8(a,uint32(c)+2))
if Z==0{ak=aQ
goto k
}
if uint32((Z-48)&255)<10{goto u
}
switch Z&255-46{case 0:i=g
j=H
l=h
goto b
default:b=g
goto a
case 12:goto aa
case 19,20,21,22,23,24,51,52,53,54,55,56:goto u
}
l:w=ac
x=ad
y=h
goto g
aa:ac=aQ
ad=c+3
goto l
u:cc=int32(*_u8(a,uint32(Z)+uint32(_consts[193])))
aR=cc&15|aQ<<4
aa=int32(*_u8(a,uint32(c)+3))
if aa==0{ak=aR
goto k
}
if uint32((aa-48)&255)<10{goto ab
}
switch aa&255-46{case 0:i=g
j=H
l=h
goto b
default:b=g
goto a
case 12:goto ac
case 19,20,21,22,23,24,51,52,53,54,55,56:}
ab:cd=int32(*_u8(a,uint32(aa)+uint32(_consts[193])))
aS=cd&15|aR<<4
ab=int32(*_u8(a,uint32(c)+4))
if ab==0{ak=aS
goto k
}
if uint32((ab-48)&255)<10{goto v
}
switch ab&255-46{case 0:i=g
j=H
l=h
goto b
default:b=g
goto a
case 12:goto ad
case 19,20,21,22,23,24,51,52,53,54,55,56:goto v
}
ac:ac=aR
ad=c+4
goto l
v:ce=int32(*_u8(a,uint32(ab)+uint32(_consts[193])))
bx=ce&15|aS<<4
aT=int32(*_u8(a,uint32(c)+5))
if aT==0{ak=bx
goto k
}
if uint32((aT-48)&255)<10{b=g
goto a
}
by=aT&255
if by!=58{goto V
}
ac=bx
ad=c+6
goto l
ad:ac=aS
ad=c+5
goto l
U:ag=0
bD=bC&255
if ae&base.B2i32(bD==ag)!=0{o=ag
goto d
}
ah=af+bD*10-48
if 255<uint32(ah){o=ag
goto d
}
*_u8(a,uint32(A))=uint8(ah)
if ae!=0{aX=ah
aj=z
aY=A
aZ=1
goto s
}
if 3<z{o=ag
goto d
}
bE=1
aX=ah
aj=z+bE
aY=A
aZ=bE
goto s
R:if s==16{goto e
}
a0=s+e-C
if a0<=0{goto i
}
bG=a0&3
a1=s+e
if uint32(C-a1)<=4294967292{goto ae
}
a3=1
af:a4=e-a3+16
bM=bG
ap=a1-a3
ag:cn=int32(*_u8(a,uint32(ap)))
*_u8(a,uint32(a4))=uint8(cn)
co=0
*_u8(a,uint32(ap))=uint8(co)
a5=1
bN=bM-a5
if bN!=0{a4=a4-a5
bM=bN
ap=ap-a5
goto ag
}
goto i
ae:al= -1
ah:am=al+e
an=al+(a1-4)
bH=4
bI=an+bH
cj=int32(*_u8(a,uint32(bI)))
*_u8(a,uint32(am+16))=uint8(cj)
ao=0
*_u8(a,uint32(bI))=uint8(ao)
bJ=an+3
ck=int32(*_u8(a,uint32(bJ)))
*_u8(a,uint32(am+15))=uint8(ck)
*_u8(a,uint32(bJ))=uint8(ao)
bK=an+2
cl=int32(*_u8(a,uint32(bK)))
*_u8(a,uint32(am+14))=uint8(cl)
*_u8(a,uint32(bK))=uint8(ao)
bL=an+1
cm=int32(*_u8(a,uint32(bL)))
*_u8(a,uint32(am+13))=uint8(cm)
*_u8(a,uint32(bL))=uint8(ao)
a2=al-bH
if a0&2147483644+a2!= -1{al=a2
goto ah
}
if bG==0{goto i
}
a3=0-a2
goto af
D:bO=Fn37997(m,d)
a=m.M
cr=0
*_u8(a,uint32(d+bO+1))=uint8(cr)
bP=bO
goto E
}
func Fn25636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,e,h,i,j,d,f,g int32
var k,l,n,o,p,q,r,s,t,u,v,w,x int64
c= *_i32(a,uint32(l0)+116)
if c!=0{goto c
}
f=0
if l1==f{g=f
goto b
}
*_i32(a,uint32(l1))=0
g=f
b:return g
c:if l1!=0{goto d
}
e:b= *_i32(a,uint32(l0)+112)
if l2==0{g=b
goto b
}
e=0
if uint32(c)<11{d=e
goto a
}
k= *_i64(a,uint32(b))
l= *_i64(a,uint32(b+3))
if k^3271992067160539136|(l^7022081783352226567)==0{goto f
}
if uint32(c)<15{d=e
goto a
}
n= *_i64(a,uint32(b))
o= *_i64(a,uint32(b+7))
if n^3271992067227648000|(o^4121133636615693613)==0{goto g
}
if uint32(c)<23{d=e
goto a
}
p= *_i64(a,uint32(b))
h=b+8
q= *_i64(a,uint32(h))
i=b+15
r= *_i64(a,uint32(i))
if p^8314880097794392064|(q^7939057112069647713)|(r^3906083710385219950)==0{goto h
}
s= *_i64(a,uint32(b))
t= *_i64(a,uint32(h))
u= *_i64(a,uint32(i))
if s^8314880097794392064|(t^7939057112069647713)|(u^3762814046751123822)==0{goto i
}
v= *_i64(a,uint32(b))
w= *_i64(a,uint32(b+8))
x= *_i64(a,uint32(b+15))
if v^8314880097794392064|(w^7939057112069647713)|(x^3544954613800331630)==0{goto j
}
j=0
k:d=j
a: *_i32(a,uint32(l2))=d
return b
d: *_i32(a,uint32(l1))=c
goto e
f: *_i32(a,uint32(l2))=1
return b
g: *_i32(a,uint32(l2))=6
return b
h: *_i32(a,uint32(l2))=3
return b
i: *_i32(a,uint32(l2))=4
return b
j:j=5
goto k
}
func Fn25637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,bH,b,aB,bI,d,e,aC,s,P,bJ,aD,Q,aE,R,S int32
var aF,aG,T,bK,U,f,bL,k,aH,aI,V,l,W,t,aJ,X int32
var aK,aL,C,D,aM,aN,bM,aO,aP,aQ,Y,n,Z,u,aR,aa int32
var aS,aT,E,F,aU,aV,bN,aW,aX,ab,o,ac,v,aY,ad,aZ int32
var a0,G,H,a1,a2,bO,a3,a4,a5,a6,a7,g,a8,w,ae,bP int32
var a9,af,ba,ag,ah,bb,bc,ai,bQ,aj,h,bR,bd,be,bf,ak int32
var p,al,x,bg,am,bh,bi,I,J,bj,bk,bS,bl,bm,bn,an int32
var q,ao,y,bo,ap,bp,bq,K,L,br,bs,bT,bt,bu,bv,aq int32
var r,ar,z,bw,as,bx,by,N,O,bz,bA,bU,i,bB,A,at int32
var bV,bC,au,bD,av,aw,bE,bF,ax,bW,ay,j,az,bX,bY,bZ int32
var b0,b1,bG,b2,aA,b3,c int32
B=0
bH=m.G0
b=bH-48
m.G0=b
*_i32(a,uint32(b)+44)=B
if l3==B{goto k
}
aB= *_i32(a,uint32(l3))
if aB==0{goto k
}
Fn18570(m,aB)
a=m.M
bI=m.ExcPending
if bI!=0{goto l
}
*_i32(a,uint32(l3))=0
k:d= -1
if uint32(l2)<39{c=d
goto a
}
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=l1
e=b+12
aC=b+24
s= -1
if e==0{f=s
goto b
}
P= *_i32(a,uint32(e)+8)
bJ= *_i32(a,uint32(e))
aD=P+bJ
Q= *_i32(a,uint32(e)+4)
aE=aD-Q
if uint32(aE)<4{f=s
goto b
}
if uint32(P)<uint32(aE){f=s
goto b
}
R= *_i32(a,uint32(Q))
S=Q+4
*_i32(a,uint32(e)+4)=S
aF=aD-S
if uint32(P)<uint32(aF){f=s
goto b
}
aG=8
T=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(aG)%32))^base.I32_rotr(R,aG)
if uint32(aF)<uint32(T){f=s
goto b
}
*_i32(a,uint32(b+40))=S
bK= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bK+T
U=0
if aC==U{f=U
goto b
}
*_i32(a,uint32(aC))=T
f=U
b:if f!=0{c=d
goto a
}
bL= *_i32(a,uint32(b)+24)
if bL!=19{c=d
goto a
}
k= *_i32(a,uint32(b)+40)
aH=9375740
aI=int32(*_u8(a,uint32(k)))
if aI==0{goto m
}
V=k+1
l=aH
W=18
t=aI
n:aJ=int32(*_u8(a,uint32(l)))
if t!=aJ{C=l
D=t
goto e
}
if aJ==0{C=l
D=t
goto e
}
if W==0{C=l
D=t
goto e
}
X=1
aK=l+X
aL=int32(*_u8(a,uint32(V)))
if aL!=0{V=V+X
l=aK
W=W-X
t=aL
goto n
}
C=aK
D=0
e:aM=C
aN=D
o:bM=int32(*_u8(a,uint32(aM)))
aO=aN-bM
if aO!=0{goto p
}
a3=B
a4=415
q:a5=a3
a6=a4
a7=0
r:g=b+12
a8=b+24
w= -1
if g==0{h=w
goto c
}
ae= *_i32(a,uint32(g)+8)
bP= *_i32(a,uint32(g))
a9=ae+bP
af= *_i32(a,uint32(g)+4)
ba=a9-af
if uint32(ba)<4{h=w
goto c
}
if uint32(ae)<uint32(ba){h=w
goto c
}
ag= *_i32(a,uint32(af))
ah=af+4
*_i32(a,uint32(g)+4)=ah
bb=a9-ah
if uint32(ae)<uint32(bb){h=w
goto c
}
bc=8
ai=int32(uint32((ag^base.I32_rotr(ag,int32(16)))&-16711936)>>(uint(bc)%32))^base.I32_rotr(ag,bc)
if uint32(bb)<uint32(ai){h=w
goto c
}
*_i32(a,uint32(b+36))=ah
bQ= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bQ+ai
aj=0
if a8==aj{h=aj
goto c
}
*_i32(a,uint32(a8))=ai
h=aj
c:if h!=0{c=d
goto a
}
bR= *_i32(a,uint32(b)+24)
if bR!=8{c=d
goto a
}
if aO==0{goto s
}
t:if a7!=0{goto u
}
v:if a5!=0{goto w
}
x:i=b+12
bB=b+28
A= -1
if i==0{j=A
goto d
}
at= *_i32(a,uint32(i)+8)
bV= *_i32(a,uint32(i))
bC=at+bV
au= *_i32(a,uint32(i)+4)
bD=bC-au
if uint32(bD)<4{j=A
goto d
}
if uint32(at)<uint32(bD){j=A
goto d
}
av= *_i32(a,uint32(au))
aw=au+4
*_i32(a,uint32(i)+4)=aw
bE=bC-aw
if uint32(at)<uint32(bE){j=A
goto d
}
bF=8
ax=int32(uint32((av^base.I32_rotr(av,int32(16)))&-16711936)>>(uint(bF)%32))^base.I32_rotr(av,bF)
if uint32(bE)<uint32(ax){j=A
goto d
}
*_i32(a,uint32(b+32))=aw
bW= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=bW+ax
ay=0
if bB==ay{j=ay
goto d
}
*_i32(a,uint32(bB))=ax
j=ay
d:if j!=0{c=d
goto a
}
az=b+12
bX= *_i32(a,uint32(az)+4)
bY= *_i32(a,uint32(az))
bZ= *_i32(a,uint32(az)+8)
if base.B2i32(uint32(bY+bZ)<=uint32(bX))==0{c=d
goto a
}
b0= *_i32(a,uint32(b)+32)
b1= *_i32(a,uint32(b)+28)
bG=Fn25613(m,b+44,b0,b1,a6)
a=m.M
b2=m.ExcPending
if b2!=0{goto l
}
if bG!=0{goto y
}
aA=0
z:if l3==0{c=aA
goto a
}
if bG!=0{c=aA
goto a
}
b3= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l3))=b3
c=0
a:m.G0=b+48
return c
l:return 0
m:aM=aH
aN=0
goto o
p:aP=9390208
aQ=int32(*_u8(a,uint32(k)))
if aQ==0{goto A
}
Y=k+1
n=aP
Z=18
u=aQ
B:aR=int32(*_u8(a,uint32(n)))
if u!=aR{E=n
F=u
goto f
}
if aR==0{E=n
F=u
goto f
}
if Z==0{E=n
F=u
goto f
}
aa=1
aS=n+aa
aT=int32(*_u8(a,uint32(Y)))
if aT!=0{Y=Y+aa
n=aS
Z=Z-aa
u=aT
goto B
}
E=aS
F=0
f:aU=E
aV=F
C:bN=int32(*_u8(a,uint32(aU)))
if aV-bN==0{goto D
}
aW=9422859
aX=int32(*_u8(a,uint32(k)))
if aX==0{goto E
}
ab=k+1
o=aW
ac=18
v=aX
F:aY=int32(*_u8(a,uint32(o)))
if v!=aY{G=o
H=v
goto g
}
if aY==0{G=o
H=v
goto g
}
if ac==0{G=o
H=v
goto g
}
ad=1
aZ=o+ad
a0=int32(*_u8(a,uint32(ab)))
if a0!=0{ab=ab+ad
o=aZ
ac=ac-ad
v=a0
goto F
}
G=aZ
H=0
g:a1=G
a2=H
G:bO=int32(*_u8(a,uint32(a1)))
if a2-bO!=0{c=d
goto a
}
a3=1
a4=716
goto q
A:aU=aP
aV=0
goto C
D:a5=B
a6=715
a7=1
goto r
E:a1=aW
a2=0
goto G
s:bd= *_i32(a,uint32(b)+36)
be=9375751
bf=int32(*_u8(a,uint32(bd)))
if bf==0{goto H
}
ak=bd+1
p=be
al=7
x=bf
I:bg=int32(*_u8(a,uint32(p)))
if x!=bg{I=p
J=x
goto h
}
if bg==0{I=p
J=x
goto h
}
if al==0{I=p
J=x
goto h
}
am=1
bh=p+am
bi=int32(*_u8(a,uint32(ak)))
if bi!=0{ak=ak+am
p=bh
al=al-am
x=bi
goto I
}
I=bh
J=0
h:bj=I
bk=J
J:bS=int32(*_u8(a,uint32(bj)))
if bk-bS!=0{c=d
goto a
}
goto t
H:bj=be
bk=0
goto J
u:bl= *_i32(a,uint32(b)+36)
bm=9390219
bn=int32(*_u8(a,uint32(bl)))
if bn==0{goto K
}
an=bl+1
q=bm
ao=7
y=bn
L:bo=int32(*_u8(a,uint32(q)))
if y!=bo{K=q
L=y
goto i
}
if bo==0{K=q
L=y
goto i
}
if ao==0{K=q
L=y
goto i
}
ap=1
bp=q+ap
bq=int32(*_u8(a,uint32(an)))
if bq!=0{an=an+ap
q=bp
ao=ao-ap
y=bq
goto L
}
K=bp
L=0
i:br=K
bs=L
M:bT=int32(*_u8(a,uint32(br)))
if bs-bT!=0{c=d
goto a
}
goto v
K:br=bm
bs=0
goto M
w:bt= *_i32(a,uint32(b)+36)
bu=9422870
bv=int32(*_u8(a,uint32(bt)))
if bv==0{goto N
}
aq=bt+1
r=bu
ar=7
z=bv
O:bw=int32(*_u8(a,uint32(r)))
if z!=bw{N=r
O=z
goto j
}
if bw==0{N=r
O=z
goto j
}
if ar==0{N=r
O=z
goto j
}
as=1
bx=r+as
by=int32(*_u8(a,uint32(aq)))
if by!=0{aq=aq+as
r=bx
ar=ar-as
z=by
goto O
}
N=bx
O=0
j:bz=N
bA=O
P:bU=int32(*_u8(a,uint32(bz)))
if bA-bU!=0{c=d
goto a
}
goto x
N:bz=bu
bA=0
goto P
y:aA= -1
goto z
}
func Fn25722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,v,f,w,x,d,y,b,e,g,c,h,o,z,p,A int32
var B,i,q,C,k,D,l,E,F,r,s,G,H,t,I,n int32
var J,K,u int32
j=0
*_i32(a,uint32(l3))=j
if l2==j{goto c
}
f=l2
d:w=base.I32_div_u_s(f<<2,int32(3))
x= *_i32(a,uint32(l0)+4)
d=m.T0[x].(func(*base.Module,int32,int32)int32)(m,w+4,l0)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
if d!=0{goto f
}
u=j
g:return u
c:v=Fn37997(m,l1)
a=m.M
f=v
goto d
e:return 0
f:if f==0{n=d
goto a
}
b=d
e=l1
g=f
h:c=int32(*_u8(a,uint32(e)))
if g==1{goto i
}
h=int32(*_u8(a,uint32(e+1)))
if g==2{goto j
}
i=2
q=int32(*_u8(a,uint32(e+i)))
C=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(i)%32)))+uint32(_consts[194])))
*_u8(a,uint32(b))=uint8(C)
k=4
D=int32(*_u8(a,uint32(c<<(uint(k)%32)&48|int32(uint32(h&240)>>(uint(k)%32)))+uint32(_consts[194])))
*_u8(a,uint32(b+1))=uint8(D)
l=3
E=int32(*_u8(a,uint32(q&63)+uint32(_consts[194])))
*_u8(a,uint32(b+l))=uint8(E)
F=int32(*_u8(a,uint32(h<<(uint(i)%32)&60|int32(uint32(q)>>6))+uint32(_consts[194])))
*_u8(a,uint32(b+i))=uint8(F)
r=b+k
s=g-l
if s!=0{b=r
e=e+l
g=s
goto h
}
n=r
a:J=0
*_u8(a,uint32(n))=uint8(J)
*_i32(a,uint32(l3))=d
K=Fn37997(m,d)
a=m.M
u=K
goto g
b:I=61
*_u8(a,uint32(b+3))=uint8(I)
*_u8(a,uint32(b+2))=uint8(t)
n=b+4
goto a
i:G=int32(*_u8(a,uint32(int32(uint32(c)>>2))+uint32(_consts[194])))
*_u8(a,uint32(b))=uint8(G)
H=int32(*_u8(a,uint32(c<<4&48)+uint32(_consts[194])))
*_u8(a,uint32(b+1))=uint8(H)
t=61
goto b
j:o=2
z=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(o)%32)))+uint32(_consts[194])))
*_u8(a,uint32(b))=uint8(z)
p=4
A=int32(*_u8(a,uint32(c<<(uint(p)%32)&48|int32(uint32(h&240)>>(uint(p)%32)))+uint32(_consts[194])))
*_u8(a,uint32(b+1))=uint8(A)
B=int32(*_u8(a,uint32(h<<(uint(o)%32)&60)+uint32(_consts[194])))
t=B
goto b
}
func Fn25857(m*base.Module,l0 int32){a:=m.M
var s,g,t,u,v,h,w,x,d,y,z,c,b,e,A,i int32
var j,f,B,C,k,D,l,n,E,o,F,p,q,G,H,r int32
var I,J,K int32
_=J
s= *_i32(a,uint32(l0)+384)
g=s+1
*_i32(a,uint32(l0)+384)=g
t= *_i32(a,uint32(l0)+368)
if uint32(g)<uint32(t){goto a
}
u=int32(*_u8(a,uint32(l0)+436))
if u!=0{goto e
}
f:E=int32(*_u8(a,uint32(l0)+220))
if E&8!=0{goto b
}
o=0
Fn25856(m,l0,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
*_i32(a,uint32(l0)+244)=0
p= *_i32(a,uint32(l0)+220)
if p&8!=0{goto b
}
q=8
*_i32(a,uint32(l0)+220)=p|q
G= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=G|q
b:H= *_i32(a,uint32(l0)+228)
if H!=1229209940{goto a
}
r=0
*_i32(a,uint32(l0)+236)=r
*_i64(a,uint32(l0)+228)=0
I= *_i32(a,uint32(l0)+412)
J=Fn25846(m,l0,I,r)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
a:return
e: *_i32(a,uint32(l0)+384)=0
v= *_i32(a,uint32(l0)+376)
h=v+1
if h!=0{goto g
}
h:x=int32(*_u8(a,uint32(l0)+437))
d=x+1
if uint32(d&255)<=6{goto i
}
n=d
j: *_u8(a,uint32(l0)+437)=uint8(n)
goto f
g:w= *_i32(a,uint32(l0)+392)
base.MemoryFill(m,w,int32(0),h)
goto h
i:y= *_i32(a,uint32(l0)+224)
z= *_i32(a,uint32(l0)+360)
c=d
k:b=c&255
e=int32(*_u8(a,uint32(b)+uint32(_consts[195])))
A=int32(*_u8(a,uint32(b)+uint32(_consts[196])))
i=z+e+(A^ -1)
j=base.I32_div_u_s(i,e)
if y&2!=0{goto d
}
f=int32(*_u8(a,uint32(b)+uint32(_consts[197])))
B= *_i32(a,uint32(l0)+364)
C=int32(*_u8(a,uint32(b)+uint32(_consts[198])))
k=f+B+(C^ -1)
D=base.I32_div_u_s(k,f)
*_i32(a,uint32(l0)+368)=D
if base.B2i32(uint32(f)<=uint32(k))&base.B2i32(uint32(e)<=uint32(i))!=0{goto d
}
l=c+1
if uint32(b)<=5{c=l
goto k
}
*_i32(a,uint32(l0)+380)=j
n=l
goto j
l: *_u8(a,uint32(l0)+437)=uint8(c)
*_i32(a,uint32(l0)+380)=j
return
d:goto l
c:return
}
func Fn25860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,h,i,z,j,A,B,k,C,D,E,l,F int32
var n,G,H,I,e,o,p,c,q,r,d,s,J,K,L,t int32
var f,u,g,v,N,O,P int32
_=C
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=x|1
Fn25836(m,l0,b+3,13)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h= *_i32(a,uint32(l0)+220)
i=768
z=int32(*_u8(a,uint32(l0)+391))
if z&32!=0{goto b
}
j=base.B2i32(h&2048==0)
c:if j==0{goto d
}
A= *_i32(a,uint32(l0)+416)
B=Fn14991(m,A,b+3,13)
a=m.M
*_i32(a,uint32(l0)+416)=B
d:k=0
C=Fn25846(m,l0,k,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+3))
l=E<<24
if 0<=l{goto e
}
Fn25806(m,l0,8961372)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
b:j=base.B2i32(h&i!=i)
goto c
f:Fn25806(m,l0,8961372)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:F=int32(*_u8(a,uint32(b)+7))
n=F<<24
if n<0{goto f
}
G=int32(*_u8(a,uint32(b)+5))
H=int32(*_u8(a,uint32(b)+4))
I=int32(*_u8(a,uint32(b)+6))
e=int32(*_u8(a,uint32(b)+11))
*_u8(a,uint32(l0)+440)=uint8(e)
o=16
p=8
c=I|H<<(uint(o)%32)|G<<(uint(p)%32)|l
*_i32(a,uint32(l0)+360)=c
q=int32(*_u8(a,uint32(b)+13))
*_u8(a,uint32(l0)+776)=uint8(q)
r=int32(*_u8(a,uint32(b)+14))
*_u8(a,uint32(l0)+748)=uint8(r)
d=int32(*_u8(a,uint32(b)+12))
*_u8(a,uint32(l0)+439)=uint8(d)
s=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(l0)+436)=uint8(s)
J=int32(*_u8(a,uint32(b)+10))
K=int32(*_u8(a,uint32(b)+8))
L=int32(*_u8(a,uint32(b)+9))
t=J|K<<(uint(o)%32)|L<<(uint(p)%32)|n
*_i32(a,uint32(l0)+364)=t
if 7<=uint32(d){goto g
}
f=base.I32_wrap_i64(int64(base.Ui64(int64(1127008025379073))>>(uint(base.I64_extend_i32_u(d)<<3)%64)))
h: *_u8(a,uint32(l0)+443)=uint8(f)
u=f*e
*_u8(a,uint32(l0)+442)=uint8(u)
g=u&255
if 8<=uint32(g){goto i
}
v=int32(uint32(g*c+7)>>3)
j: *_i32(a,uint32(l0)+376)=v
Fn25887(m,l0,l1,c,t,e,d,s,q,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
m.G0=b+16
return 3
g:f=1
goto h
i:v=int32(uint32(g)>>3)*c
goto j
}
func Fn25869(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,d,x,e,i,y,j,k,z,l,A,B,n,o,C int32
var p,f,D,E,q,F,c,r,G,s,H,g,I,t,u,J int32
var K,L,v,N,O,P,h int32
_=N
w=m.G0
b=w-528
m.G0=b
if l2&1!=0{goto c
}
if 513<uint32(l2){goto c
}
d=int32(uint32(l2)>>1)
x=int32(*_u16(a,uint32(l0)+424))
if d!=x{goto c
}
if d!=0{goto f
}
g:f=0
D=Fn25846(m,l0,f,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{h=f
goto d
}
q=b+16
F=m.G0
c=F-512
m.G0=c
if l0==0{goto b
}
if l1==0{goto b
}
if q==0{goto b
}
r=int32(*_u16(a,uint32(l1)+20))
if uint32((r-257)&65535)<=65279{goto h
}
s=r<<1&65534
if s!=0{goto i
}
j:Fn25791(m,l0,l1,8,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=Fn25829(m,l0,512)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+172)=g
if g!=0{goto k
}
Fn25808(m,l0,9145994)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=c+512
h=3
d:m.G0=b+528
return h
c:v=0
N=Fn25846(m,l0,l2,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn25816(m,l0,9018971)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=v
goto d
f:e=b+16
i=d
l:Fn25836(m,l0,b+14,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(l0)+220)
k=768
z=int32(*_u8(a,uint32(l0)+391))
if z&32!=0{goto m
}
l=base.B2i32(j&2048==0)
n:if l==0{goto o
}
A= *_i32(a,uint32(l0)+416)
B=Fn14991(m,A,b+14,2)
a=m.M
*_i32(a,uint32(l0)+416)=B
o:n=int32(*_u16(a,uint32(b)+14))
o=8
C=n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32))
*_u16(a,uint32(e))=uint16(C)
p=i-1
if p!=0{e=e+2
i=p
goto l
}
goto g
a:return 0
m:l=base.B2i32(j&k!=k)
goto n
h:Fn25808(m,l0,9053618)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:base.MemoryCopy(m,c,q,s)
goto j
k:t=int32(*_u16(a,uint32(l1)+20))
if t==0{goto e
}
u=t<<1
if u==0{goto e
}
base.MemoryCopy(m,g,c,u)
e:J= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=J|8
K= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=K|64
goto b
}
func Fn26789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var Q,n,o,p,q,r,R,e,s,t,u,S,f,T,U,v int32
var w,V,g,W,x,X,y,z,Y,A,h,Z,B,C,aa,D int32
var i,j,E,c,F,G,d,k,H,I,J,l,b,ab,K,ac int32
var L,N,ad,O,ae,P,af int32
if l5!=0{goto f
}
g:n=8
*_i32(a,uint32(l2))=n
*_i32(a,uint32(l3))=n
*_i32(a,uint32(l4))=0
return
h:o=1
*_i32(a,uint32(l4))=o
p=int32(*_i8(a,uint32(l1)+16))
q=0
if 7<uint32((p-o)&255){e=q
goto b
}
r= *_i32(a,uint32(l0+p<<2+216))
if r== -1{e=q
goto b
}
R= *_i32(a,uint32(l0+r<<2+396))
e=R
b:s=int32(*_i8(a,uint32(l1)+17))
t=0
if 7<uint32((s-1)&255){f=t
goto c
}
u= *_i32(a,uint32(l0+s<<2+216))
if u== -1{f=t
goto c
}
S= *_i32(a,uint32(l0+u<<2+396))
f=S
c:T= *_i32(a,uint32(l0)+216)
if e!=0{goto i
}
v=0
j:w= *_i32(a,uint32(T)+4)
V= *_i32(a,uint32(l0)+uint32(_consts[199]))
g=V+40
if f!=0{goto k
}
x=0
l:X= *_i32(a,uint32(g))
if X==0{goto m
}
y=x-w
z=1
Y= *_i32(a,uint32(g)+4)
A=z<<(uint(Y)%32)
h=y&(A-z)-A&y
n:Z= *_i32(a,uint32(g))
if Z==0{goto o
}
B=w-v
C=1
aa= *_i32(a,uint32(g)+4)
D=C<<(uint(aa)%32)
i=B&(D-C)-D&B
p:j=31
E=i>>(uint(j)%32)
c=i^E-E
F=h>>(uint(j)%32)
G=h^F-F
if uint32(j)<=uint32(G){goto q
}
d=G
r:k=base.B2i32(uint32(d)<=uint32(c))
if h==0{goto d
}
if i==0{goto d
}
H=31
if uint32(H)<=uint32(c){goto s
}
I=c
t:J=2
l=base.B2i32(uint32(c)<uint32(d))
b=0
u:if b==24{goto a
}
ab= *_i32(a,uint32(b+k<<(uint(J)%32))+uint32(_consts[201]))
K=ab*d
ac= *_i32(a,uint32(b+(l<<(uint(J)%32)+24797312)))
L=ac*I
if l&base.B2i32(K<L)!=0{goto a
}
if k&base.B2i32(L<K)!=0{goto a
}
b=b+8
goto u
f:Q=int32(*_u8(a,uint32(l1)+156))
if Q&2==0{goto h
}
goto g
i:U= *_i32(a,uint32(e)+4)
v=U
goto j
k:W= *_i32(a,uint32(f)+4)
x=W
goto l
m:h=0
goto n
o:i=0
goto p
q:d=j
goto r
e:af= *_i32(a,uint32(P))
*_i32(a,uint32(l3))=af
return
d:O=2
ae= *_i32(a,uint32(k<<(uint(O)%32))+uint32(_consts[200]))
*_i32(a,uint32(l2))=ae
P=base.B2i32(uint32(c)<uint32(d))<<(uint(O)%32)+24797304
goto e
s:I=H
goto t
v:N=2
ad= *_i32(a,uint32(k<<(uint(N)%32)+b)+uint32(_consts[202]))
*_i32(a,uint32(l2))=ad
P=l<<(uint(N)%32)+b+24797280
goto e
a:goto v
}
func Fn26855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var a,k,aJ,aK,o,r,s,p,t,l,u,c,v,d,w,n int32
var x,q,y,z,A,B,e,C,D,E,F,f,G,H,I,J int32
var K,L,N,O,P,Q,R,S,aL,g,T,h,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,ae,af,aM,ag,aN,ah,aO,ai,aP,aj int32
var aQ,ak,aR,i,al,j,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
a=l1<<1
k=0
for{if k!=8{aJ=int32(*(*uint8)(unsafe.Add(b,uint32(l3))))
aK=int32(*(*uint8)(unsafe.Add(b,uint32(l2))))
o=k+(l0-l1<<3)
r=int32(*(*uint16)(unsafe.Add(b,uint32(o))))
s=o+a
p=int32(*(*uint16)(unsafe.Add(b,uint32(s))))
t=s+a
l=int32(*(*uint16)(unsafe.Add(b,uint32(t))))
u=t+a
c=int32(*(*uint16)(unsafe.Add(b,uint32(u))))
v=a+u
d=int32(*(*uint16)(unsafe.Add(b,uint32(v))))
w=a+v
n=int32(*(*uint16)(unsafe.Add(b,uint32(w))))
x=a+w
q=int32(*(*uint16)(unsafe.Add(b,uint32(x))))
y=a+x
z=int32(*(*uint16)(unsafe.Add(b,uint32(y))))
A=l5-8
B=l-n
e=31
C=B>>(uint(e)%32)
D=1
E=c-d
F=E>>(uint(e)%32)
f=base.I32_extend16_s(aJ<<(uint(A)%32))
G=z-q
H=G>>(uint(e)%32)
I=q-n
J=I>>(uint(e)%32)
K=n-d
L=K>>(uint(e)%32)
N=l-c
O=N>>(uint(e)%32)
P=r-p
Q=P>>(uint(e)%32)
R=p-l
S=R>>(uint(e)%32)
aL=int32(*(*uint8)(unsafe.Add(b,uint32(l4))))
g=int32(65536)<<(uint(l5-8)%32)>>16
T=z-d
h=31
U=T>>(uint(h)%32)
V=r-c
W=V>>(uint(h)%32)
X=q-d
Y=X>>(uint(h)%32)
Z=p-c
aa=Z>>(uint(h)%32)
ab=l-c
ac=ab>>(uint(h)%32)
ad=n-d
ae=ad>>(uint(h)%32)
af=y+l1*-20
aM=int32(*(*uint16)(unsafe.Add(b,uint32(af))))
ag=a+af
aN=int32(*(*uint16)(unsafe.Add(b,uint32(ag))))
ah=a+ag
aO=int32(*(*uint16)(unsafe.Add(b,uint32(ah))))
ai=ah+l1*18
aP=int32(*(*uint16)(unsafe.Add(b,uint32(ai))))
aj=a+ai
aQ=int32(*(*uint16)(unsafe.Add(b,uint32(aj))))
ak=a+aj
aR=int32(*(*uint16)(unsafe.Add(b,uint32(ak))))
i=int32(65536)<<(uint(l5-8)%32)>>16
al=aR-d
j=31
am=al>>(uint(j)%32)
an=aM-c
ao=an>>(uint(j)%32)
ap=aQ-d
aq=ap>>(uint(j)%32)
ar=aN-c
as=ar>>(uint(j)%32)
at=aO-c
au=at>>(uint(j)%32)
av=aP-d
aw=av>>(uint(j)%32)
ax=ak+l1*-26
ay=ax+a
az=ay+a
aA=az+l1<<2
aB=aA+a
aC=aB+a
aD=aC+a
aE=aD+a
aF=aE+a
aG=aF+a
aH=aG+a
aI=aH+a
Fn26856(m,0-base.B2i32(int32(uint32(B^C-C)>>(uint(D)%32))+(E^F-F)<<(uint(D)%32)<=base.I32_extend16_s(aK<<(uint(A)%32)))&(base.B2i32(G^H-H<=f)&(base.B2i32(I^J-J<=f)&(base.B2i32(K^L-L<=f)&(base.B2i32(N^O-O<=f)&(base.B2i32(P^Q-Q<=f)&base.B2i32(R^S-S<=f)))))),aL,0-base.B2i32(T^U-U<=g)&(base.B2i32(V^W-W<=g)&(base.B2i32(X^Y-Y<=g)&(base.B2i32(Z^aa-aa<=g)&(base.B2i32(ab^ac-ac<=g)&base.B2i32(ad^ae-ae<=g))))),0-base.B2i32(al^am-am<=i)&(base.B2i32(an^ao-ao<=i)&(base.B2i32(ap^aq-aq<=i)&(base.B2i32(ar^as-as<=i)&(base.B2i32(at^au-au<=i)&base.B2i32(av^aw-aw<=i))))),ax,ay,az,o,aA,aB,aC,aD,aE,aF,aG,aH,aI,aI+a,l5)
b=m.M
k=k+2
continue
}
break
break
}
return
}
func Fn27190(m*base.Module,l0 int32){a:=m.M
var j,Y,Z,C,D,aa,ab,E,ac,ad,k,l,n,ae,af,F int32
var b,d,G,H,ag,I,ah,o,ai,e,J,aj,K,ak,L,al int32
var N,p,q,am,an,ao,ap,r,s,t,aq,u,ar,as,O,at int32
var au,v,av,f,aw,ax,w,g,ay,az,aA,x,y,P,aB,Q int32
var aC,aD,aE,aF,h,R,S,aG,T,aH,z,aI,i,U,aJ,c int32
var V,aK,A,B,W,aL,aM,aN,aO int32
var X int64
if l0!=0{goto e
}
f:return
e:j=l0+332420
if j==0{goto g
}
Y= *_i32(a,uint32(l0)+uint32(_consts[203]))
if Y!=0{goto h
}
i:C= *_i32(a,uint32(l0)+uint32(_consts[204]))
if C!=0{goto j
}
k:D= *_i32(a,uint32(l0)+uint32(_consts[205]))
if D!=0{goto l
}
m:Fn26182(m,j)
a=m.M
base.MemoryFill(m,j,int32(0),int32(148))
g:aa= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[aa].(func(*base.Module,int32))(m,l0+27264)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
E= *_i32(a,uint32(l0)+uint32(_consts[207]))
if E!=0{goto n
}
o:ad= *_i32(a,uint32(l0)+uint32(_consts[208]))
if ad==0{goto b
}
k=384
l=1
p:n= *_i32(a,uint32(l0)+uint32(_consts[208]))
ae= *_i32(a,uint32(l0)+uint32(_consts[209]))
if ae<=l{goto q
}
F=k+n
b= *_i32(a,uint32(F))
if b!=0{goto r
}
s:k=k+384
l=l+1
goto p
h:Z= *_i32(a,uint32(l0)+uint32(_consts[210]))
Fn26114(m,Z)
a=m.M
goto i
j:Fn26177(m,C)
a=m.M
goto k
l:Fn26180(m,D)
a=m.M
goto m
a:return
n:ac= *_i32(a,uint32(E-4))
Fn38023(m,ac)
a=m.M
goto o
b:L= *_i32(a,uint32(l0)+uint32(_consts[211]))
if L!=0{goto t
}
u:N=0
p=N
q=N
v:am= *_i32(a,uint32(l0)+uint32(_consts[209]))
if q<am{goto w
}
r=21308
s=0
x:t= *_i32(a,uint32(l0)+uint32(_consts[212]))
aq= *_i32(a,uint32(l0)+uint32(_consts[213]))
if aq<=s{goto y
}
u=r+t
if u!=0{goto z
}
A:r=r+21344
s=s+1
goto x
q:if n!=0{goto B
}
C:goto b
B:af= *_i32(a,uint32(n-4))
Fn38023(m,af)
a=m.M
goto C
r:d=0
D:if d!=8{goto E
}
*_i64(a,uint32(b)+uint32(_consts[214]))=0
ah= *_i32(a,uint32(b)+uint32(_consts[215]))
Fn26114(m,ah)
a=m.M
o=0
*_i32(a,uint32(b)+uint32(_consts[215]))=o
ai= *_i32(a,uint32(b)+uint32(_consts[216]))
Fn26114(m,ai)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[216]))=o
e=o
F:if e!=8{J=e+(b+252924)
aj= *_i32(a,uint32(J))
Fn26114(m,aj)
a=m.M
*_i32(a,uint32(J))=0
e=e+4
goto F
}
K= *_i32(a,uint32(F))
if K!=0{goto G
}
H:goto s
E:G=d+(b+252900)
H= *_i32(a,uint32(G))
ag= *_i32(a,uint32(b)+uint32(_consts[217]))
if ag!=0{goto I
}
I=H
J:Fn26114(m,I)
a=m.M
*_i32(a,uint32(G))=0
d=d+4
goto D
I:I=H<<1
goto J
G:ak= *_i32(a,uint32(K-4))
Fn38023(m,ak)
a=m.M
goto H
t:al= *_i32(a,uint32(L-4))
Fn38023(m,al)
a=m.M
goto u
w:an= *_i32(a,uint32(l0)+uint32(_consts[218]))
ao= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[ao].(func(*base.Module,int32))(m,an+p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
p=p+28
q=q+1
goto v
y:if t!=0{goto K
}
L:O= *_i32(a,uint32(l0)+uint32(_consts[218]))
if O!=0{goto M
}
N:au= *_i32(a,uint32(l0)+uint32(_consts[209]))
if 0<au{goto O
}
P:aF= *_i32(a,uint32(l0)+uint32(_consts[219]))
Fn26114(m,aF)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[219]))=0
h=0
Q:if h!=8{goto R
}
*_i64(a,uint32(l0)+uint32(_consts[220]))=0
aH= *_i32(a,uint32(l0)+uint32(_consts[221]))
Fn26114(m,aH)
a=m.M
z=0
*_i32(a,uint32(l0)+uint32(_consts[221]))=z
aI= *_i32(a,uint32(l0)+uint32(_consts[222]))
Fn26114(m,aI)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[222]))=z
i=z
S:if i==8{goto T
}
U=i+(l0+280508)
aJ= *_i32(a,uint32(U))
Fn26114(m,aJ)
a=m.M
*_i32(a,uint32(U))=0
i=i+4
goto S
z:ar= *_i32(a,uint32(u)+4)
Fn26114(m,ar)
a=m.M
base.MemoryFill(m,u,int32(0),int32(36))
goto A
K:as= *_i32(a,uint32(t-4))
Fn38023(m,as)
a=m.M
goto L
M:at= *_i32(a,uint32(O-4))
Fn38023(m,at)
a=m.M
goto N
O:v=l0+27292
if v!=0{goto U
}
V:w=l0+27336
if w!=0{goto W
}
X:if l0+313320!=0{goto Y
}
Z:goto P
U:av= *_i32(a,uint32(l0)+uint32(_consts[223]))
Fn26114(m,av)
a=m.M
f=0
aa:if f==12{ax= *_i32(a,uint32(l0)+uint32(_consts[224]))
Fn26114(m,ax)
a=m.M
base.MemoryFill(m,v,int32(0),int32(44))
goto V
}
aw= *_i32(a,uint32(v+f))
Fn26114(m,aw)
a=m.M
f=f+4
goto aa
W:g=0
ab:if g!=12{goto ac
}
az= *_i32(a,uint32(l0)+uint32(_consts[225]))
Fn26114(m,az)
a=m.M
aA= *_i32(a,uint32(l0)+uint32(_consts[226]))
if aA==0{goto c
}
x=0
y=4
ad:P= *_i32(a,uint32(l0)+uint32(_consts[226]))
aB= *_i32(a,uint32(l0)+uint32(_consts[227]))
if aB-1<=x{goto ae
}
Q=P+y
aC= *_i32(a,uint32(Q-4))
Fn26114(m,aC)
a=m.M
aD= *_i32(a,uint32(Q))
Fn26114(m,aD)
a=m.M
x=x+1
y=y+392
goto ad
ac:ay= *_i32(a,uint32(w+g))
Fn26114(m,ay)
a=m.M
g=g+4
goto ab
c:base.MemoryFill(m,w,int32(0),int32(48))
goto X
ae:Fn26114(m,P)
a=m.M
goto c
Y:aE= *_i32(a,uint32(l0)+uint32(_consts[228]))
Fn26114(m,aE)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[229]))=0
X=0
*_i64(a,uint32(l0)+uint32(_consts[230]))=X
*_i64(a,uint32(l0)+uint32(_consts[228]))=X
goto Z
T:c= *_i32(a,uint32(l0)+uint32(_consts[231]))
V=0
if c!=0{goto af
}
ag:Fn26221(m,l0+11232)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l0!=0{goto ah
}
ai:goto f
R:R=h+(l0+280484)
S= *_i32(a,uint32(R))
aG= *_i32(a,uint32(l0)+uint32(_consts[232]))
if aG!=0{goto aj
}
T=S
ak:Fn26114(m,T)
a=m.M
*_i32(a,uint32(R))=0
h=h+4
goto Q
aj:T=S<<1
goto ak
af:aK= *_i32(a,uint32(c)+4)
if aK==0{goto d
}
A=V
B=V
al:W= *_i32(a,uint32(c)+4)
aL= *_i32(a,uint32(c))
if uint32(aL)<=uint32(A){goto am
}
aM= *_i32(a,uint32(W+B))
Fn26109(m,aM)
a=m.M
A=A+1
B=B+4
goto al
d:Fn38023(m,c)
a=m.M
goto ag
am:Fn38023(m,W)
a=m.M
goto d
ah:aO= *_i32(a,uint32(l0-4))
Fn38023(m,aO)
a=m.M
goto ai
}
func Fn28538(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,c,d,f,g,i,j,k,l,n,o,p,q,r,s float32
var t,u,v,w,x,y,z,e,A,B,C,D float32
var E,F,G,H,I,J,K int32
b=float32(0)
E=l2*24
h= *_f32(a,uint32(l0+E))
F=l2*20
c= *_f32(a,uint32(l0+F))
G=l2*28
d= *_f32(a,uint32(l0+G))
H=l2<<2
f= *_f32(a,uint32(l0+H))
I=l2*12
g= *_f32(a,uint32(l0+I))
i=base.F32_add(f,g)
j=base.F32_add(i,i)
J=l2<<3
k= *_f32(a,uint32(l0+J))
l=base.F32_add(k,k)
n= *_f32(a,uint32(l0))
K=l2<<4
o= *_f32(a,uint32(l0+K))
p=base.F32_add(n,o)
q=base.F32_add(l,p)
*_f32(a,uint32(l1))=base.F32_add(j,q)
r=base.F32_sub(n,o)
s=base.F32_sub(base.F32_sub(b,h),h)
t=base.F32_add(r,s)
u=base.F32_sub(base.F32_sub(b,c),d)
v=base.F32_sub(g,f)
w=base.F32_sub(u,v)
x=base.F32_sub(f,g)
y=base.F32_sub(base.F32_sub(b,d),c)
z=base.F32_add(x,y)
e=float32(0.707107)
*_f32(a,uint32(l1+H))=base.F32_add(t,base.F32_mul(base.F32_add(w,z),e))
A=base.F32_sub(p,l)
B=base.F32_sub(base.F32_sub(d,c),base.F32_sub(c,d))
*_f32(a,uint32(l1+J))=base.F32_add(A,B)
C=base.F32_sub(r,s)
D=base.F32_mul(base.F32_sub(base.F32_sub(x,y),base.F32_add(v,u)),e)
*_f32(a,uint32(l1+I))=base.F32_sub(C,D)
*_f32(a,uint32(l1+K))=base.F32_sub(q,j)
*_f32(a,uint32(l1+F))=base.F32_add(t,base.F32_sub(base.F32_sub(b,base.F32_mul(z,e)),base.F32_mul(w,e)))
*_f32(a,uint32(l1+E))=base.F32_sub(A,B)
*_f32(a,uint32(l1+G))=base.F32_add(C,D)
return
}
func Fn29098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,v,j,h,w,k,l,n,o,x,y,p,d,q,z,A int32
var r,B,f,s,t,u,c,C,g,i,D,E,b int32
e=12
v= *_i32(a,uint32(l0)+288)
switch v{case 0:b=e
goto a
case 1:goto e
default:}
j=int32(*_u8(a,uint32(l0)+241))
h=int32(*_u8(a,uint32(l0)+1096))
if h==2{goto f
}
g:if 1<l3{b=e
goto a
}
if j&255==6{b=e
goto a
}
w=int32(*_u8(a,uint32(l0)+252))
if w!=0{goto h
}
if h==1{goto i
}
c=15
C= *_i32(a,uint32(l0)+268)
if C!=0{b=c
goto a
}
if l1<l2{goto j
}
g=l2
k:i= *_i32(a,uint32(l0)+1036)
if base.B2i32(g<=480)&base.B2i32(0<i)!=0{goto b
}
if base.B2i32(g<481)==base.B2i32(g<1081){goto d
}
if h!=0{goto d
}
D=int32(*_u8(a,uint32(l0)+1097))
if D!=1{b=c
goto a
}
if i<5{b=c
goto a
}
E= *_i32(a,uint32(l0)+1032)
if 1<E{goto b
}
b=c
a:return b
e:return 15
f:if uint32((j-3)&255)<2{b=e
goto a
}
goto g
h:k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(l0)+28)
if k<l{goto l
}
n=l
m:if 720<n{goto n
}
o=12
o:return o
l:n=k
goto m
n:o=15
goto o
i:x= *_i32(a,uint32(l0)+892)
if x==1{goto p
}
if l1<l2{goto q
}
t=l2
r:if 720<t{goto s
}
u=12
t:return u
p:y=int32(*_u8(a,uint32(l0)+1097))
if y==0{goto u
}
if l1<l2{goto v
}
d=l2
w:if d<720{f=d
goto c
}
q= *_i32(a,uint32(l0)+1032)
if q<4{f=d
goto c
}
z= *_i32(a,uint32(l0)+348)
A= *_i32(a,uint32(l0)+352)
r=int32(1)<<(uint(z)%32)<<(uint(A)%32)
if q<r{f=d
goto c
}
B=base.I32_div_s(l1*l2,r<<14)
if B<40{b=e
goto a
}
f=d
c:if 719<f{goto x
}
s=12
y:return s
u:if l1<l2{goto z
}
p=l2
A:f=p
goto c
z:p=l1
goto A
v:d=l1
goto w
x:s=15
goto y
q:t=l1
goto r
s:u=15
goto t
b:b=12
goto a
j:g=l1
goto k
d:if h!=2{b=c
goto a
}
if 2159<g{b=c
goto a
}
if i<9{b=c
goto a
}
goto b
goto b
}
func Fn29144(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var f,w,x,j,y,z,g,A,B,k,l,n,b,h,c,i int32
var o,p,S,T,C,U,V,D,W,X,Y,E,Z,aa,ab,F int32
var q,G,d,H,I,J,ac,ad,r,ae,s,K,L,N,O,t int32
var u,v,P,e,af,ag,ah,Q,R,ai,aj,ak int32
_=ae
f=0
w= *_i32(a,uint32(l0)+uint32(_consts[233]))
if f<w{x=w
}else{x=f
}
j= *_i32(a,uint32(l0)+uint32(_consts[234]))
y=0
if y<j{z=j
}else{z=y
}
g= -1
A=2147483647
B=f
k=l1
l=f
n=f
for{if n!=x{b=k
h=g
c=A
i=B
o=z
p=l
for{if o==0{break
}
if l5!=0{S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(b))
C=int32(*_u8(a,uint32(l6)+uint32(_consts[235])))
U= *_i32(a,uint32(b)+12)
V= *_i32(a,uint32(b)+8)
D=int32(*_u8(a,uint32(l6)+uint32(_consts[236])))
q=int32(int64(S+(T^-1))+int64(int32(1)<<(uint(C)%32)))>>(uint(C)%32)
G=int32(int64(U+(V^-1))+int64(int32(1)<<(uint(D)%32)))>>(uint(D)%32)
}else{W= *_i32(a,uint32(b)+4)
X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(l0)+uint32(_consts[199]))
E= *_i32(a,uint32(Y)+36)
Z= *_i32(a,uint32(b)+12)
aa= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(l0)+uint32(_consts[199]))
F= *_i32(a,uint32(ab)+36)
q=int32(int64(W+(X^-1))+int64(int32(1)<<(uint(E)%32)))>>(uint(E)%32)
G=int32(int64(Z+(aa^-1))+int64(int32(1)<<(uint(F)%32)))>>(uint(F)%32)
}
d= *_i32(a,uint32(b)+uint32(_consts[237]))
H=1
I=(G+H)>>(uint(H)%32)
if I<q{J=I
}else{J=q
}
if J<=d{t=h
u=c
v=i
}else{ac= *_i32(a,uint32(b+4))
ad= *_i32(a,uint32(b)+uint32(_consts[238]))
r=ac-ad
if r<=0{t=h
u=c
v=i
}else{ae=base.B2i32(d<c)
if d<c{s=0
}else{s=i
}
K=base.B2i32(s<r)&base.B2i32(d<=c)
if K!=0{L=p
}else{L=h
}
if K!=0{N=r
}else{N=s
}
if d<c{O=d
}else{O=c
}
t=L
u=O
v=N
}
}
P=1
b=b+23792
h=t
c=u
i=v
o=o-P
p=p+P
continue
break
}
g=h
A=c
B=i
k=k+j*23792
l=j+l
n=n+1
continue
}
break
break
}
if g!= -1{*_i32(a,uint32(l2))=g
e=l1+g*23792
if l5!=0{af=int32(*_u8(a,uint32(l6)+uint32(_consts[239])))
Q=af
}else{ag= *_i32(a,uint32(l0)+uint32(_consts[199]))
ah= *_i32(a,uint32(ag)+32)
Q=ah
}
R= *_i32(a,uint32(e)+uint32(_consts[238]))
ai= *_i32(a,uint32(e)+4)
if R<ai{*_i32(a,uint32(l3))=R
aj= *_i32(a,uint32(e)+uint32(_consts[237]))
*_i32(a,uint32(e)+uint32(_consts[237]))=aj+1
ak= *_i32(a,uint32(e)+uint32(_consts[238]))
*_i32(a,uint32(e)+uint32(_consts[238]))=ak+Q
}else{}
return
}
*_i32(a,uint32(l4))=1
return
}
func Fn29191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,bq,b,aM,c,aN,I,h,J,K,L,i,k,f,N,aO int32
var aP,r,d,O,P,Q,R,l,aQ,S,s,T,aR,n,U,V int32
var aS,W,X,aT,Y,t,u,Z,aU,aV,aW,aX,aa,ab,ac,v int32
var ad,ae,aY,aZ,a0,g,af,a1,a2,w,e,ag,ah,ai,aj,o int32
var a3,ak,x,al,a4,p,am,an,a5,ao,ap,a6,aq,y,z,ar int32
var a7,a8,a9,ba,as,at,au,A,av,aw,bb,bc,bd,ax,br,B int32
var ay,az,C,D,aA,aB,be,E,aC,aD,bf,aE,aF,F,G,aG int32
var aH,bg,H,aI,aJ,bh int32
var j int64
var bi,aK,bs,bt,bu,bv,bw,bx,by,bz,bA,bj,bB,bk,bC,bD float64
var bE,bF,bl,aL,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bm,bP,bn float64
var bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,bo,bp,b0,b1,b2,b3 float64
var b4,b5,b6,b7,b8,b9,ca,cb float64
q=0
bq=m.G0
b=bq-288
m.G0=b
aM=72
base.MemoryFill(m,b+144,q,aM)
j=0
*_i64(a,uint32(b)+112)=j
*_i64(a,uint32(b)+104)=j
*_i64(a,uint32(b)+96)=j
c=b+216
base.MemoryFill(m,c,q,aM)
*_i64(a,uint32(b)+136)=j
*_i64(a,uint32(b)+128)=j
*_i64(a,uint32(b)+120)=j
if q<l2{goto f
}
aN=q
g:I=b+24
h=b+120
J=l1
K=aN
h:if K==0{goto i
}
*_i64(a,uint32(b))=4607182418800017408
br= *_i32(a,uint32(J))
B=l0+br<<5
bo= *_f64(a,uint32(B)+8)
*_f64(a,uint32(b)+16)=bo
bp= *_f64(a,uint32(B))
*_f64(a,uint32(b)+8)=bp
b0= *_f64(a,uint32(B)+24)
b1= *_f64(a,uint32(B)+16)
ay=3
az=b+144
C=0
j:if ay!=C{goto k
}
E=b+96
aC=b
aD=ay
l:if aD!=0{goto m
}
*_f64(a,uint32(b)+40)=bo
*_f64(a,uint32(b)+32)=bp
*_i64(a,uint32(b)+24)=4607182418800017408
aE=3
aF=c
F=0
n:if aE!=F{goto o
}
H=h
aI=I
aJ=aE
p:if aJ!=0{goto q
}
J=J+4
K=K-1
goto h
f:aN=l2
goto g
i:L=0
i=b+144
k=b+96
f=3
N=24
aO=b+168
aP= -24
r=2
d=L
O=aO
P=i
r:if r==d{goto s
}
n=r
U=aO
V=b+192
t:if n<=d{goto u
}
X=3
aT=d<<(uint(X)%32)
Y=n-1
bv= *_f64(a,uint32(aT+(i+Y*f<<(uint(X)%32))))
bw= *_f64(a,uint32(i+f*n<<(uint(X)%32)+aT))
if base.F64_lt(base.F64_abs(bv),base.F64_abs(bw))!=0{goto v
}
w:n=Y
U=U+aP
V=V+aP
goto t
a:m.G0=b+288
return ax
b:if a0==0{ax=L
goto a
}
g=3
af=24
a1=b+240
a2= -24
w=2
e=0
ag=a1
ah=c
x:if w==e{goto y
}
p=w
am=a1
an=b+264
z:if p<=e{goto A
}
ap=3
a6=e<<(uint(ap)%32)
aq=p-1
bJ= *_f64(a,uint32(a6+(c+aq*g<<(uint(ap)%32))))
bK= *_f64(a,uint32(c+g*p<<(uint(ap)%32)+a6))
if base.F64_lt(base.F64_abs(bJ),base.F64_abs(bK))!=0{goto B
}
C:p=aq
am=am+a2
an=an+a2
goto z
D:a0=0
goto b
c:goto D
s:Q=b+216
R=0
l=r
E:if l<0{goto F
}
aQ=3
S=l<<(uint(aQ)%32)
bi= *_f64(a,uint32(S+(i+f*l<<(uint(aQ)%32))))
if base.F64_lt(base.F64_abs(bi),float64(1e-16))!=0{goto c
}
s=R
T=Q
aK=float64(0)
G:if s!=0{goto H
}
bu= *_f64(a,uint32(k+S))
*_f64(a,uint32(b+48+S))=base.F64_div(base.F64_sub(bu,aK),bi)
Q=Q+ -32
R=R-8
l=l-1
goto E
F:a0=1
goto b
H:bs= *_f64(a,uint32(T))
bt= *_f64(a,uint32(s+(b+72)))
aR=8
s=s+aR
T=T+aR
aK=base.F64_add(base.F64_mul(bs,bt),aK)
goto G
I:aa=d
ab=O
J:if aa!=r{goto K
}
d=d+1
O=N+O
P=N+P
goto r
u:aS=3
W=d<<(uint(aS)%32)
goto I
v:t=U
u=V
Z=f
L:if Z==0{aV=3
aW=k+n<<(uint(aV)%32)
bz= *_f64(a,uint32(aW))
aX=k+Y<<(uint(aV)%32)
bA= *_f64(a,uint32(aX))
*_f64(a,uint32(aW))=bA
*_f64(a,uint32(aX))=bz
goto w
}
bx= *_f64(a,uint32(u))
by= *_f64(a,uint32(t))
*_f64(a,uint32(u))=by
*_f64(a,uint32(t))=bx
aU=8
t=t+aU
u=u+aU
Z=Z-1
goto L
M:aZ=k+ac<<3
bE= *_f64(a,uint32(k+W))
bF= *_f64(a,uint32(aZ))
*_f64(a,uint32(aZ))=base.F64_add(base.F64_mul(bk,bE),bF)
aa=ac
ab=ab+N
goto J
K:bj= *_f64(a,uint32(W+(i+f*d<<(uint(aS)%32))))
if base.F64_lt(base.F64_abs(bj),float64(1e-16))!=0{goto c
}
ac=aa+1
bB= *_f64(a,uint32(i+ac*f<<3+W))
bk=base.F64_div(base.F64_neg(bB),bj)
v=ab
ad=f
ae=P
N:if ad==0{goto M
}
bC= *_f64(a,uint32(ae))
bD= *_f64(a,uint32(v))
*_f64(a,uint32(v))=base.F64_add(base.F64_mul(bk,bC),bD)
aY=8
v=v+aY
ad=ad-1
ae=ae+aY
goto N
d:if bd==0{ax=L
goto a
}
bU= *_f64(a,uint32(b)+48)
*_f64(a,uint32(l3))=bU
bV= *_f64(a,uint32(b)+72)
*_f64(a,uint32(l3)+8)=bV
bW= *_f64(a,uint32(b)+56)
*_f64(a,uint32(l3)+16)=bW
bX= *_f64(a,uint32(b)+64)
*_f64(a,uint32(l3)+24)=bX
bY= *_f64(a,uint32(b)+80)
*_f64(a,uint32(l3)+32)=bY
bZ= *_f64(a,uint32(b)+88)
*_f64(a,uint32(l3)+40)=bZ
ax=1
goto a
O:bd=0
goto d
e:goto O
y:ai=b+288
aj=0
o=w
P:if o<0{goto Q
}
a3=3
ak=o<<(uint(a3)%32)
bl= *_f64(a,uint32(ak+(c+g*o<<(uint(a3)%32))))
if base.F64_lt(base.F64_abs(bl),float64(1e-16))!=0{goto e
}
x=aj
al=ai
aL=float64(0)
R:if x!=0{goto S
}
bI= *_f64(a,uint32(h+ak))
*_f64(a,uint32(b+72+ak))=base.F64_div(base.F64_sub(bI,aL),bl)
ai=ai+ -32
aj=aj-8
o=o-1
goto P
Q:bd=1
goto d
S:bG= *_f64(a,uint32(al))
bH= *_f64(a,uint32(x+(b+96)))
a4=8
x=x+a4
al=al+a4
aL=base.F64_add(base.F64_mul(bG,bH),aL)
goto R
T:as=e
at=ag
U:if as!=w{goto V
}
e=e+1
ag=af+ag
ah=af+ah
goto x
A:a5=3
ao=e<<(uint(a5)%32)
goto T
B:y=am
z=an
ar=g
W:if ar==0{a8=3
a9=h+p<<(uint(a8)%32)
bN= *_f64(a,uint32(a9))
ba=h+aq<<(uint(a8)%32)
bO= *_f64(a,uint32(ba))
*_f64(a,uint32(a9))=bO
*_f64(a,uint32(ba))=bN
goto C
}
bL= *_f64(a,uint32(z))
bM= *_f64(a,uint32(y))
*_f64(a,uint32(z))=bM
*_f64(a,uint32(y))=bL
a7=8
y=y+a7
z=z+a7
ar=ar-1
goto W
X:bc=h+au<<3
bS= *_f64(a,uint32(h+ao))
bT= *_f64(a,uint32(bc))
*_f64(a,uint32(bc))=base.F64_add(base.F64_mul(bn,bS),bT)
as=au
at=at+af
goto U
V:bm= *_f64(a,uint32(ao+(c+g*e<<(uint(a5)%32))))
if base.F64_lt(base.F64_abs(bm),float64(1e-16))!=0{goto e
}
au=as+1
bP= *_f64(a,uint32(c+au*g<<3+ao))
bn=base.F64_div(base.F64_neg(bP),bm)
A=at
av=g
aw=ah
Y:if av==0{goto X
}
bQ= *_f64(a,uint32(aw))
bR= *_f64(a,uint32(A))
*_f64(a,uint32(A))=base.F64_add(base.F64_mul(bn,bQ),bR)
bb=8
A=A+bb
av=av-1
aw=aw+bb
goto Y
k:D=az
aA=ay
aB=b
Z:if aA==0{az=az+24
C=C+1
goto j
}
b2= *_f64(a,uint32(b+C<<3))
b3= *_f64(a,uint32(aB))
b4= *_f64(a,uint32(D))
*_f64(a,uint32(D))=base.F64_add(base.F64_mul(b2,b3),b4)
be=8
D=D+be
aA=aA-1
aB=aB+be
goto Z
m:b5= *_f64(a,uint32(aC))
b6= *_f64(a,uint32(E))
*_f64(a,uint32(E))=base.F64_add(base.F64_mul(b5,b1),b6)
bf=8
E=E+bf
aC=aC+bf
aD=aD-1
goto l
o:G=aF
aG=aE
aH=I
aa:if aG==0{aF=aF+24
F=F+1
goto n
}
b7= *_f64(a,uint32(I+F<<3))
b8= *_f64(a,uint32(aH))
b9= *_f64(a,uint32(G))
*_f64(a,uint32(G))=base.F64_add(base.F64_mul(b7,b8),b9)
bg=8
G=G+bg
aG=aG-1
aH=aH+bg
goto aa
q:ca= *_f64(a,uint32(aI))
cb= *_f64(a,uint32(H))
*_f64(a,uint32(H))=base.F64_add(base.F64_mul(ca,b0),cb)
bh=8
H=H+bh
aI=aI+bh
aJ=aJ-1
goto p
}
func Fn29215(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,n,r,o,t,f,g,h,u,i,p,v,j,b,w int32
var x,y,z,A,B,C,s int32
var k,D,q,l,E,F,c int64
d=l1
e=l2
k=4294967295
n=l1
for{if n&7!=0{r=e
}else{r=0
}
if r!=0{o=1
t=int32(*_u8(a,uint32(d)))
D=int64(*_u32(a,uint32(l0+(t^base.I32_wrap_i64(k)&255)<<2)))
d=d+o
e=e-o
k=D^int64(uint64(k)>>8)
n=n+o
continue
}
break
break
}
f=d
g=e
q=k
for{if uint32(g)<=7{break
}
F= *_i64(a,uint32(f))
c=F^q
i=base.I32_wrap_i64(c)
p=1020
v= *_i32(a,uint32(l0+6144+int32(uint32(i)>>6)&p))
j=255
b=2
w= *_i32(a,uint32(l0+7168+i&j<<(uint(b)%32)))
x= *_i32(a,uint32(l0+5120+int32(uint32(i)>>14)&p))
y= *_i32(a,uint32(l0+4096+int32(uint32(i)>>22)&p))
z= *_i32(a,uint32(l0+3072+base.I32_wrap_i64(int64(uint64(c)>>32))&j<<(uint(b)%32)))
A= *_i32(a,uint32(l0+2048+base.I32_wrap_i64(int64(uint64(c)>>40))&j<<(uint(b)%32)))
B= *_i32(a,uint32(l0+1024+base.I32_wrap_i64(int64(uint64(c)>>48))&j<<(uint(b)%32)))
C= *_i32(a,uint32(l0+base.I32_wrap_i64(int64(uint64(c)>>56))<<(uint(b)%32)))
s=8
f=f+s
g=g-s
q=base.I64_extend_i32_u(v^w^x^y^z^A^B^C)
continue
break
}
l=q
h=0
for{if base.B2i32(g==h)==0{u=int32(*_u8(a,uint32(f+h)))
E=int64(*_u32(a,uint32(l0+(u^base.I32_wrap_i64(l)&255)<<2)))
l=E^int64(uint64(l)>>8)
h=h+1
continue
}
break
break
}
return base.I32_wrap_i64(l)^ -1
}
func Fn29546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var q,k,r,s,c,l,t,z,A,ak,al int64
var am,b,B,an,ao,ap,d,e,n,aq,ar,as,f,g,h,C int32
var D,E,F,at,G,H,u,I,J,v,K,L,N,au,O,P int32
var w,Q,R,S,T,U,av,aw,ax,ay,V,W,X,az,o,p int32
var aA,i,aB,aC,aD,Y,aE,aF,Z,j,aG,aa,ab int32
var x,y,ac,ad,aH,ae,aI,af,ag,ah,aJ,ai,aj float64
_=aG
q=0
am=m.G0
b=am-32
m.G0=b
B=2
an= *_i32(a,uint32(l3)+4048)
ao= *_i32(a,uint32(an))
ap=int32(*_i8(a,uint32(ao)+16))
d=0
e=l3
n=l2+40
k=q
r=q
s=q
c:if 0<d{goto b
}
if d!=0{goto d
}
e:ar= *_i32(a,uint32(e+24))
as= *_i32(a,uint32(e+20))
f=int32(*_u8(a,uint32(ar+(l1<<(uint(B)%32)+24791040+as<<1))))
g=int32(*_u8(a,uint32(f)+uint32(_consts[240])))
h=int32(*_u8(a,uint32(f)+uint32(_consts[241])))
C=b+16
D=b+12
E= *_i32(a,uint32(l2)+uint32(_consts[242]))
if 0<=E{goto f
}
at=int32(*_u8(a,uint32(f)+uint32(_consts[241])))
G=1
H= *_i32(a,uint32(l2+d*1336+248))
u=at-(G<<(uint(H)%32)>>(uint(G)%32)-E)>>(uint(H)%32)
if uint32(u)<uint32(h){goto g
}
I=h
h:J=0
if J<=u{goto i
}
v=J
j:K= *_i32(a,uint32(l2)+uint32(_consts[243]))
if 0<=K{T=g
U=v
goto k
}
L=v
N=K
l:au=int32(*_u8(a,uint32(f)+uint32(_consts[240])))
O=1
P= *_i32(a,uint32(l2+d*1336+244))
w=au-(O<<(uint(P)%32)>>(uint(O)%32)-N)>>(uint(P)%32)
if uint32(w)<uint32(g){goto m
}
Q=g
n:R=0
if R<=w{goto o
}
S=R
p:T=S
U=L
k: *_i32(a,uint32(C))=T
*_i32(a,uint32(D))=U
q:av= *_i32(a,uint32(n-16))
aw= *_i32(a,uint32(n))
ax= *_i32(a,uint32(e+28))
ay= *_i32(a,uint32(e+44))
V= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(b)+16)
X=Fn29554(m,l0,l2,av,aw,ax,ay,f,h,g,V,W)
a=m.M
az=m.ExcPending
if az!=0{goto r
}
c=base.I64_extend_i32_u(X)
o=b+20
p=b+24
aA=m.G0
i=aA-16
m.G0=i
aB= *_i32(a,uint32(l2)+uint32(_consts[244]))
aC=int32(*_u8(a,uint32(aB)+140))
if aC&8!=0{goto s
}
Y=3
t:if c==0{goto u
}
x=base.F64_convert_i32_s(V*W)
y=base.F64_div(base.F64_convert_i64_s(c),x)
aE= *_i32(a,uint32(l2+d*72)+68)
aF=int32(*_i16(a,uint32(aE)+2))
Z=aF>>(uint(Y)%32)
ac=base.F64_convert_i32_u(Z)
if 1<Z{goto v
}
ad=float64(1)
w:aH=Fn37884(m,base.F64_div(y,ad))
a=m.M
Fn29535(m,f,y,aH,i)
a=m.M
ae=float64(0)
aI= *_f64(a,uint32(i))
af=base.F64_mul(aI,x)
if base.F64_lt(af,ae)!=0{goto x
}
ag=af
y:j=base.I32_trunc_sat_f64_s(base.F64_add(ag,float64(0.5)))
if j==0{goto z
}
ah=float64(0)
aJ= *_f64(a,uint32(i)+8)
ai=base.F64_mul(base.F64_mul(y,aJ),x)
if base.F64_lt(ai,ah)!=0{goto A
}
aj=ai
B:l=base.I64_trunc_sat_f64_s(base.F64_add(aj,float64(0.5)))
t=int64(*_i32(a,uint32(l2)+uint32(_consts[245])))
aG=base.B2i32(l<<7+(t*base.I64_extend_i32_s(j)+256)>>9<c<<11)
if l<<7+(t*base.I64_extend_i32_s(j)+256)>>9<c<<11{goto C
}
z=c<<4
D:if l<<7+(t*base.I64_extend_i32_s(j)+256)>>9<c<<11{goto E
}
aa=0
F:A=z
ab=aa
G:if o!=0{goto H
}
I:if p==0{goto a
}
*_i64(a,uint32(p))=A
a:m.G0=i+16
if d==0{goto J
}
K:ak= *_i64(a,uint32(b)+24)
al=int64(*_i32(a,uint32(b)+20))
d=d+1
e=e+1336
n=n+72
k=al+k
r=ak+r
s=s+c
goto c
L:if l6!=0{goto M
}
N:if l7!=0{goto O
}
P: *_i64(a,uint32(l5))=r
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+32
return
b:goto L
d:aq=int32(*_u8(a,uint32(l3)+12))
if aq!=1{goto b
}
goto e
f:F= *_i32(a,uint32(l2)+uint32(_consts[243]))
if F<0{L=h
N=F
goto l
}
*_i32(a,uint32(D))=h
*_i32(a,uint32(C))=g
goto q
g:I=u
goto h
i:v=I
goto j
m:Q=w
goto n
o:S=Q
goto p
r:return
s:aD= *_i32(a,uint32(l2)+uint32(_consts[246]))
Y=aD-5
goto t
u:if o!=0{goto Q
}
R:if p==0{goto a
}
*_i64(a,uint32(p))=0
goto a
Q: *_i32(a,uint32(o))=0
goto R
v:ad=base.F64_mul(ac,ac)
goto w
x:ag=ae
goto y
z:A=c<<4
ab=0
goto G
A:aj=ah
goto B
C:z=l
goto D
E:aa=j
goto F
H: *_i32(a,uint32(o))=ab
goto I
J: *_i32(a,uint32(l2+ap<<(uint(B)%32))+uint32(_consts[247]))=X
goto K
M: *_u8(a,uint32(l6))=uint8(base.B2i32(k==0))
goto N
O: *_i64(a,uint32(l7))=s<<4
goto P
}
func Fn29849(m*base.Module,l0 int32)int32{a:=m.M
var d,e,g,b,k,h,l,n,f,o,i,p,q,r,s,t int32
var u,H,I,j,J,K,v,w,x,y,L,z,A,B,C,N int32
var c int32
var O,D,E,P,F,G,Q,R,S int64
d=2
e= *_i32(a,uint32(l0))
if 12<uint32(e){c=d
goto a
}
g= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+4)
if 11<=uint32(e){goto c
}
z= *_i32(a,uint32(l0)+20)
A=z>>31
B=z^A-A
C=int32(*_u8(a,uint32(e)+uint32(_consts[248])))
S=int64(*_u32(a,uint32(l0)+24))
N= *_i32(a,uint32(l0)+16)
if base.B2i32(b*C<=B)&base.B2i32(uint64(base.I64_extend_i32_s(g-1)*base.I64_extend_i32_u(B)+base.I64_extend_i32_s(b)*base.I64_extend_i32_u(C))<=uint64(S))&base.B2i32(N!=0)!=0{goto b
}
c=d
a:return c
b:c=0
goto a
d:if v&1==0{c=d
goto a
}
goto b
c:k= *_i32(a,uint32(l0)+40)
h=31
l=k>>(uint(h)%32)
n=k^l-l
f=1
o=2
i=base.I32_div_s(b+f,o)
p= *_i32(a,uint32(l0)+36)
q=p>>(uint(h)%32)
r=p^q-q
s= *_i32(a,uint32(l0)+32)
t=s>>(uint(h)%32)
u=s^t-t
O=int64(*_u32(a,uint32(l0)+48))
D=base.I64_extend_i32_s(b)
E=base.I64_extend_i32_s(g-f)
P=int64(*_u32(a,uint32(l0)+52))
F=base.I64_extend_i32_s(i)
H=base.I32_div_s(g+f,o)
G=base.I64_extend_i32_s(H-f)
Q=int64(*_u32(a,uint32(l0)+56))
I= *_i32(a,uint32(l0)+16)
j=0
J= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(l0)+24)
v=base.B2i32(i<=n)&(base.B2i32(i<=r)&(base.B2i32(b<=u)&(base.B2i32(uint64(D+E*base.I64_extend_i32_u(u))<=uint64(O))&base.B2i32(uint64(F+G*base.I64_extend_i32_u(r))<=uint64(P))&base.B2i32(uint64(base.I64_extend_i32_u(n)*G+F)<=uint64(Q)))))&base.B2i32(I!=j)&base.B2i32(J!=j)&base.B2i32(K!=j)
if e!=12{goto d
}
w= *_i32(a,uint32(l0)+44)
x=w>>31
y=w^x-x
R=int64(*_u32(a,uint32(l0)+60))
L= *_i32(a,uint32(l0)+28)
if base.B2i32(b<=y)&base.B2i32(uint64(base.I64_extend_i32_u(y)*E+D)<=uint64(R))&base.B2i32(L!=0)&v!=0{goto b
}
c=d
goto a
}
func Fn30025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,f,b,g,P,c,Q,h,i,R,S,j,k,T,U int32
var l,n,V,W,o,p,X,Y,q,r,Z,aa,s,t,ab,ac int32
var u,v,ad,ae,w,x,af,ag,y,z,ah,ai,A,B,aj,ak int32
var C,D,al,am,E,F,an,ao,G,H,ap,aq,I,J,ar,as int32
var K,at,au,L,N,O int32
e=0
d=e
f=e
for{b=l0+d
g=15
P=int32(*_u8(a,uint32(b+g)))
c=l1+d
Q=int32(*_u8(a,uint32(c+g)))
h=P-Q
i=14
R=int32(*_u8(a,uint32(b+i)))
S=int32(*_u8(a,uint32(c+i)))
j=R-S
k=13
T=int32(*_u8(a,uint32(b+k)))
U=int32(*_u8(a,uint32(c+k)))
l=T-U
n=12
V=int32(*_u8(a,uint32(b+n)))
W=int32(*_u8(a,uint32(c+n)))
o=V-W
p=11
X=int32(*_u8(a,uint32(b+p)))
Y=int32(*_u8(a,uint32(c+p)))
q=X-Y
r=10
Z=int32(*_u8(a,uint32(b+r)))
aa=int32(*_u8(a,uint32(c+r)))
s=Z-aa
t=9
ab=int32(*_u8(a,uint32(b+t)))
ac=int32(*_u8(a,uint32(c+t)))
u=ab-ac
v=8
ad=int32(*_u8(a,uint32(b+v)))
ae=int32(*_u8(a,uint32(c+v)))
w=ad-ae
x=7
af=int32(*_u8(a,uint32(b+x)))
ag=int32(*_u8(a,uint32(c+x)))
y=af-ag
z=6
ah=int32(*_u8(a,uint32(b+z)))
ai=int32(*_u8(a,uint32(c+z)))
A=ah-ai
B=5
aj=int32(*_u8(a,uint32(b+B)))
ak=int32(*_u8(a,uint32(c+B)))
C=aj-ak
D=4
al=int32(*_u8(a,uint32(b+D)))
am=int32(*_u8(a,uint32(c+D)))
E=al-am
F=3
an=int32(*_u8(a,uint32(b+F)))
ao=int32(*_u8(a,uint32(c+F)))
G=an-ao
H=2
ap=int32(*_u8(a,uint32(b+H)))
aq=int32(*_u8(a,uint32(c+H)))
I=ap-aq
J=1
ar=int32(*_u8(a,uint32(b+J)))
as=int32(*_u8(a,uint32(c+J)))
K=ar-as
at=int32(*_u8(a,uint32(b)))
au=int32(*_u8(a,uint32(c)))
L=at-au
N=h*h+(j*j+(l*l+(o*o+(q*q+(s*s+(u*u+(w*w+(y*y+(A*A+(C*C+(E*E+(G*G+(I*I+(K*K+(L*L+f)))))))))))))))
O=d+32
if O!=512{d=O
f=N
continue
}
break
break
}
return N
}
func Fn30026(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,f,b,g,P,c,Q,h,i,R,S,j,k,T,U int32
var l,n,V,W,o,p,X,Y,q,r,Z,aa,s,t,ab,ac int32
var u,v,ad,ae,w,x,af,ag,y,z,ah,ai,A,B,aj,ak int32
var C,D,al,am,E,F,an,ao,G,H,ap,aq,I,J,ar,as int32
var K,at,au,L,N,O int32
e=0
d=e
f=e
for{b=l0+d
g=15
P=int32(*_u8(a,uint32(b+g)))
c=l1+d
Q=int32(*_u8(a,uint32(c+g)))
h=P-Q
i=14
R=int32(*_u8(a,uint32(b+i)))
S=int32(*_u8(a,uint32(c+i)))
j=R-S
k=13
T=int32(*_u8(a,uint32(b+k)))
U=int32(*_u8(a,uint32(c+k)))
l=T-U
n=12
V=int32(*_u8(a,uint32(b+n)))
W=int32(*_u8(a,uint32(c+n)))
o=V-W
p=11
X=int32(*_u8(a,uint32(b+p)))
Y=int32(*_u8(a,uint32(c+p)))
q=X-Y
r=10
Z=int32(*_u8(a,uint32(b+r)))
aa=int32(*_u8(a,uint32(c+r)))
s=Z-aa
t=9
ab=int32(*_u8(a,uint32(b+t)))
ac=int32(*_u8(a,uint32(c+t)))
u=ab-ac
v=8
ad=int32(*_u8(a,uint32(b+v)))
ae=int32(*_u8(a,uint32(c+v)))
w=ad-ae
x=7
af=int32(*_u8(a,uint32(b+x)))
ag=int32(*_u8(a,uint32(c+x)))
y=af-ag
z=6
ah=int32(*_u8(a,uint32(b+z)))
ai=int32(*_u8(a,uint32(c+z)))
A=ah-ai
B=5
aj=int32(*_u8(a,uint32(b+B)))
ak=int32(*_u8(a,uint32(c+B)))
C=aj-ak
D=4
al=int32(*_u8(a,uint32(b+D)))
am=int32(*_u8(a,uint32(c+D)))
E=al-am
F=3
an=int32(*_u8(a,uint32(b+F)))
ao=int32(*_u8(a,uint32(c+F)))
G=an-ao
H=2
ap=int32(*_u8(a,uint32(b+H)))
aq=int32(*_u8(a,uint32(c+H)))
I=ap-aq
J=1
ar=int32(*_u8(a,uint32(b+J)))
as=int32(*_u8(a,uint32(c+J)))
K=ar-as
at=int32(*_u8(a,uint32(b)))
au=int32(*_u8(a,uint32(c)))
L=at-au
N=h*h+(j*j+(l*l+(o*o+(q*q+(s*s+(u*u+(w*w+(y*y+(A*A+(C*C+(E*E+(G*G+(I*I+(K*K+(L*L+f)))))))))))))))
O=d+32
if O!=256{d=O
f=N
continue
}
break
break
}
return N
}
func Fn30035(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
b=int32(*_u8(a,uint32(l0)+99))
c=int32(*_u8(a,uint32(l0)+98))
d=int32(*_u8(a,uint32(l0)+97))
e=int32(*_u8(a,uint32(l0)+96))
f=int32(*_u8(a,uint32(l0)+67))
g=int32(*_u8(a,uint32(l0)+66))
h=int32(*_u8(a,uint32(l0)+65))
i=int32(*_u8(a,uint32(l0)+64))
j=int32(*_u8(a,uint32(l0)+35))
k=int32(*_u8(a,uint32(l0)+34))
l=int32(*_u8(a,uint32(l0)+33))
n=int32(*_u8(a,uint32(l0)+32))
o=int32(*_u8(a,uint32(l0)+3))
p=int32(*_u8(a,uint32(l0)+2))
q=int32(*_u8(a,uint32(l0)))
r=int32(*_u8(a,uint32(l0)+1))
*_i32(a,uint32(l1))=b+(c+(d+(e+(f+(g+(h+(i+(j+(k+(l+(n+(o+(p+(q+r))))))))))))))
s=int32(*_u8(a,uint32(l0)+103))
t=int32(*_u8(a,uint32(l0)+102))
u=int32(*_u8(a,uint32(l0)+101))
v=int32(*_u8(a,uint32(l0)+100))
w=int32(*_u8(a,uint32(l0)+71))
x=int32(*_u8(a,uint32(l0)+70))
y=int32(*_u8(a,uint32(l0)+69))
z=int32(*_u8(a,uint32(l0)+68))
A=int32(*_u8(a,uint32(l0)+39))
B=int32(*_u8(a,uint32(l0)+38))
C=int32(*_u8(a,uint32(l0)+37))
D=int32(*_u8(a,uint32(l0)+36))
E=int32(*_u8(a,uint32(l0)+7))
F=int32(*_u8(a,uint32(l0)+6))
G=int32(*_u8(a,uint32(l0)+4))
H=int32(*_u8(a,uint32(l0)+5))
*_i32(a,uint32(l1)+4)=s+(t+(u+(v+(w+(x+(y+(z+(A+(B+(C+(D+(E+(F+(G+H))))))))))))))
I=int32(*_u8(a,uint32(l0)+107))
J=int32(*_u8(a,uint32(l0)+106))
K=int32(*_u8(a,uint32(l0)+105))
L=int32(*_u8(a,uint32(l0)+104))
N=int32(*_u8(a,uint32(l0)+75))
O=int32(*_u8(a,uint32(l0)+74))
P=int32(*_u8(a,uint32(l0)+73))
Q=int32(*_u8(a,uint32(l0)+72))
R=int32(*_u8(a,uint32(l0)+43))
S=int32(*_u8(a,uint32(l0)+42))
T=int32(*_u8(a,uint32(l0)+41))
U=int32(*_u8(a,uint32(l0)+40))
V=int32(*_u8(a,uint32(l0)+11))
W=int32(*_u8(a,uint32(l0)+10))
X=int32(*_u8(a,uint32(l0)+8))
Y=int32(*_u8(a,uint32(l0)+9))
*_i32(a,uint32(l1)+8)=I+(J+(K+(L+(N+(O+(P+(Q+(R+(S+(T+(U+(V+(W+(X+Y))))))))))))))
Z=int32(*_u8(a,uint32(l0)+111))
aa=int32(*_u8(a,uint32(l0)+110))
ab=int32(*_u8(a,uint32(l0)+109))
ac=int32(*_u8(a,uint32(l0)+108))
ad=int32(*_u8(a,uint32(l0)+79))
ae=int32(*_u8(a,uint32(l0)+78))
af=int32(*_u8(a,uint32(l0)+77))
ag=int32(*_u8(a,uint32(l0)+76))
ah=int32(*_u8(a,uint32(l0)+47))
ai=int32(*_u8(a,uint32(l0)+46))
aj=int32(*_u8(a,uint32(l0)+45))
ak=int32(*_u8(a,uint32(l0)+44))
al=int32(*_u8(a,uint32(l0)+15))
am=int32(*_u8(a,uint32(l0)+14))
an=int32(*_u8(a,uint32(l0)+12))
ao=int32(*_u8(a,uint32(l0)+13))
*_i32(a,uint32(l1)+12)=Z+(aa+(ab+(ac+(ad+(ae+(af+(ag+(ah+(ai+(aj+(ak+(al+(am+(an+ao))))))))))))))
return
}
func Fn30258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,x,e,y,z,A,B,f,g,h,d,C,D,E,F,G int32
var i,j,c,k,l,u,H,b,I,J,K,n,o,p,L,q int32
var N,r,O,s,P,Q,R,S,T,U,V,W,X,v,w int32
if l4<=0{}else{t= *_i32(a,uint32(l0)+28)
if t==0{}else{x= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(x)+20)
y= *_i32(a,uint32(l2)+12)
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
f=l1
g=l3
h=l4
for{d=g<<2
C= *_i32(a,uint32(y+d))
D= *_i32(a,uint32(d+z))
E= *_i32(a,uint32(d+A))
F= *_i32(a,uint32(d+B))
G= *_i32(a,uint32(f))
i=D
j=C
c=G
k=E
l=F
u=t
for{H=int32(*_u16(a,uint32(c+4)))
b=2
I=int32(*_u16(a,uint32(c+b)))
J=int32(*_u16(a,uint32(c)))
K=int32(*_u16(a,uint32(c+6)))
*_u16(a,uint32(j))=uint16(K)
n= -1
o=4095
p=e+(H^n)&o<<(uint(b)%32)
L= *_i32(a,uint32(p)+uint32(_consts[249]))
q=e+(I^n)&o<<(uint(b)%32)
N= *_i32(a,uint32(q)+uint32(_consts[250]))
r=e+(J^n)&o<<(uint(b)%32)
O= *_i32(a,uint32(r))
s=16
P=int32(uint32(L+(N+O))>>(uint(s)%32))
*_u16(a,uint32(l))=uint16(P)
Q= *_i32(a,uint32(p)+uint32(_consts[251]))
R= *_i32(a,uint32(q)+uint32(_consts[252]))
S= *_i32(a,uint32(r)+uint32(_consts[253]))
T=int32(uint32(Q+(R+S))>>(uint(s)%32))
*_u16(a,uint32(k))=uint16(T)
U= *_i32(a,uint32(p)+uint32(_consts[254]))
V= *_i32(a,uint32(q)+uint32(_consts[255]))
W= *_i32(a,uint32(r)+uint32(_consts[251]))
X=int32(uint32(U+(V+W))>>(uint(s)%32))
*_u16(a,uint32(i))=uint16(X)
v=u-1
if v!=0{i=i+b
j=j+b
c=c+8
k=k+b
l=l+b
u=v
continue
}
break
break
}
w=1
if 2<=h{f=f+4
g=g+w
h=h-w
continue
}
break
break
}
}
}
return
}
func Fn30308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,I,J,e,q,r,f,s,g,K,n,o,d,t,u,v int32
var w,x,h,b,y,i,c,z,j,L,A,B,N,k,C,D int32
var O,E,P,F,Q,G,p,R,H,S,T,U int32
l=int32(*_u8(a,uint32(l2)))
I=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=l-I
J= *_i32(a,uint32(l0)+360)
e=l5-1
if e==0{}else{q=e&3
if q!=0{r=l4
f=0
s=l
for{g=1
K=int32(*_u8(a,uint32(l3+f+g)))
n=r+4
o=int32(*_u8(a,uint32(l2+f+g)))
*_i32(a,uint32(n))=o-int32(uint32(s+K)>>(uint(g)%32))
d=f+g
if q!=d{r=n
f=d
s=o
continue
}
break
break
}
t=l2+d
u=l3+d
v=n
w=o
x=e-d
}else{t=l2
u=l3
v=l4
w=l
x=e
}
if uint32(l5-2)<3{}else{h=0
b=v+16
y=w
for{i=t+h
c=1
z=int32(*_u8(a,uint32(i+c)))
j=u+h
L=int32(*_u8(a,uint32(j+c)))
*_i32(a,uint32(b-12))=z-int32(uint32(y+L)>>(uint(c)%32))
A=2
B=int32(*_u8(a,uint32(i+A)))
N=int32(*_u8(a,uint32(j+A)))
*_i32(a,uint32(b-8))=B-int32(uint32(z+N)>>(uint(c)%32))
k=4
C=3
D=int32(*_u8(a,uint32(i+C)))
O=int32(*_u8(a,uint32(j+C)))
*_i32(a,uint32(b-k))=D-int32(uint32(B+O)>>(uint(c)%32))
E=int32(*_u8(a,uint32(i+k)))
P=int32(*_u8(a,uint32(j+k)))
*_i32(a,uint32(b))=E-int32(uint32(D+P)>>(uint(c)%32))
F=h+k
if x!=F{h=F
b=b+16
y=E
continue
}
break
break
}
}
}
Q= *_i32(a,uint32(l0)+200)
if Q==0{}else{G=J+l1<<2
p=G+52
R= *_i32(a,uint32(p))
H=R-1
*_i32(a,uint32(p))=H
if H!=0{}else{S= *_i32(a,uint32(l0)+200)
T= *_i32(a,uint32(l0)+264)
U=base.I32_div_u_s(S,T)
*_i32(a,uint32(p))=U
*_i32(a,uint32(G+12))=19163
}
}
return
}
func Fn30401(m*base.Module,l0 int32)int32{a:=m.M
var b,F,G,n,g,H,I,J,K,L,h,o,p,q,r,N int32
var c,i,s,O,P,Q,R,S,T,t,j,u,v,w,U,x int32
var y,k,z,V,W,X,Y,Z,A,l,B,d,e,f,C,aa int32
var ab,D,E,ac,ad,ae,af,ag int32
b= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(b)+4)
G= *_i32(a,uint32(b))
n=G
g=F
b:if g==0{goto c
}
h=n
o=g
d:p=1
q=h+p
r=o-p
N=int32(*_u8(a,uint32(h)))
if N!=255{goto e
}
x=r
y=q
f:k=x
z=y
g:if k!=0{goto h
}
V= *_i32(a,uint32(b)+12)
W=m.T0[V].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto i
}
Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(b))
A=Y
l=Z
j:B=1
d=l+B
e=A-B
f=int32(*_u8(a,uint32(l)))
if f==255{k=e
z=d
goto g
}
if f==0{goto k
}
ab= *_i32(a,uint32(l0)+440)
D= *_i32(a,uint32(ab)+24)
if D!=0{goto l
}
m: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
*_i32(a,uint32(l0)+416)=f
return 1
c:H= *_i32(a,uint32(b)+12)
I=m.T0[H].(func(*base.Module,int32)int32)(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto n
}
K= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(b))
h=L
o=K
goto d
a:return 0
n:return 0
e:c=r
i=q
o: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=i
s= *_i32(a,uint32(l0)+440)
O= *_i32(a,uint32(s)+24)
*_i32(a,uint32(s)+24)=O+1
if c!=0{goto p
}
P= *_i32(a,uint32(b)+12)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto q
}
S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(b))
t=S
j=T
r:u=1
v=j+u
w=t-u
U=int32(*_u8(a,uint32(j)))
if U!=255{c=w
i=v
goto o
}
x=w
y=v
goto f
p:t=c
j=i
goto r
q:return 0
h:A=k
l=z
goto j
i:return 0
k: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
C= *_i32(a,uint32(l0)+440)
aa= *_i32(a,uint32(C)+24)
*_i32(a,uint32(C)+24)=aa+2
n=d
g=e
goto b
l:E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+24)=D
*_i32(a,uint32(E)+20)=116
ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+28)=f
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+4)
m.T0[ae].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(ag)+24)=0
goto m
}
func Fn30454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,g,d,x,y,z,A,B,C,D,E,h,i,j,e,F int32
var G,H,I,J,k,l,c,n,o,s,K,p,q,L,b,t int32
var N,f,O,P,u,Q,R,S,T,U,v,w int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+112)
if r==0{}else{g= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
x= *_i32(a,uint32(d)+32)
y= *_i32(a,uint32(d)+28)
z= *_i32(a,uint32(d)+24)
A= *_i32(a,uint32(d)+20)
B= *_i32(a,uint32(l1)+12)
C= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(l1))
h=l2
i=l3
j=l4
for{e=h<<2
F= *_i32(a,uint32(B+e))
G= *_i32(a,uint32(e+C))
H= *_i32(a,uint32(e+D))
I= *_i32(a,uint32(e+E))
J= *_i32(a,uint32(i))
k=G
l=F
c=J
n=H
o=I
s=r
for{K=int32(*_i16(a,uint32(n)))
p=4095
q=int32(*_i16(a,uint32(o)))
L=int32(*_i16(a,uint32(k)))
b=2
t=L<<(uint(b)%32)
N= *_i32(a,uint32(A+t))
f=1
O=int32(*_u16(a,uint32(g+(p-(q+N))<<(uint(f)%32))))
*_u16(a,uint32(c))=uint16(O)
P= *_i32(a,uint32(y+t))
u=K<<(uint(b)%32)
Q= *_i32(a,uint32(x+u))
R=int32(*_u16(a,uint32(g+(p-(q+(P+Q)>>16))<<(uint(f)%32))))
*_u16(a,uint32(c+b))=uint16(R)
S= *_i32(a,uint32(u+z))
T=int32(*_u16(a,uint32(g+(p-(q+S))<<(uint(f)%32))))
*_u16(a,uint32(c+4))=uint16(T)
U=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(c+6))=uint16(U)
v=s-f
if v!=0{k=k+b
l=l+b
c=c+8
n=n+b
o=o+b
s=v
continue
}
break
break
}
w=1
if 2<=j{h=h+w
i=i+4
j=j-w
continue
}
break
break
}
}
}
return
}
func Fn30457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,D,c,E,F,w,i,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d))=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+2)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=4095
*_u16(a,uint32(d)+6)=uint16(N)
*_u16(a,uint32(d)+4)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b))=uint16(D)
c=2
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+c))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=4095
*_u16(a,uint32(b+6))=uint16(w)
i=4
*_u16(a,uint32(b+i))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+8))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+10))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+14))=uint16(w)
*_u16(a,uint32(b+12))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,i,D,c,E,F,w,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+4)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+2)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=4095
*_u16(a,uint32(d)+6)=uint16(N)
*_u16(a,uint32(d))=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:i=4
D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+i))=uint16(D)
c=2
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+c))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=4095
*_u16(a,uint32(b+6))=uint16(w)
*_u16(a,uint32(b))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+12))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+10))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+14))=uint16(w)
*_u16(a,uint32(b+8))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,D,i,E,F,w,c,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+6)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+4)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=4095
*_u16(a,uint32(d))=uint16(N)
*_u16(a,uint32(d)+2)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+6))=uint16(D)
i=4
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+i))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=4095
*_u16(a,uint32(b))=uint16(w)
c=2
*_u16(a,uint32(b+c))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+14))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+12))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+8))=uint16(w)
*_u16(a,uint32(b+10))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,c,D,i,E,F,w,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+2)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+4)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=4095
*_u16(a,uint32(d))=uint16(N)
*_u16(a,uint32(d)+6)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:c=2
D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+c))=uint16(D)
i=4
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+i))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=4095
*_u16(a,uint32(b))=uint16(w)
*_u16(a,uint32(b+6))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+10))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+12))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+8))=uint16(w)
*_u16(a,uint32(b+14))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,D,c,E,F,w,i,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d))=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+2)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=65535
*_u16(a,uint32(d)+6)=uint16(N)
*_u16(a,uint32(d)+4)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b))=uint16(D)
c=2
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+c))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=65535
*_u16(a,uint32(b+6))=uint16(w)
i=4
*_u16(a,uint32(b+i))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+8))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+10))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+14))=uint16(w)
*_u16(a,uint32(b+12))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30477(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,i,D,c,E,F,w,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+4)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+2)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=65535
*_u16(a,uint32(d)+6)=uint16(N)
*_u16(a,uint32(d))=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:i=4
D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+i))=uint16(D)
c=2
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+c))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=65535
*_u16(a,uint32(b+6))=uint16(w)
*_u16(a,uint32(b))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+12))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+10))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+14))=uint16(w)
*_u16(a,uint32(b+8))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,D,i,E,F,w,c,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+6)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+4)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=65535
*_u16(a,uint32(d))=uint16(N)
*_u16(a,uint32(d)+2)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+6))=uint16(D)
i=4
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+i))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=65535
*_u16(a,uint32(b))=uint16(w)
c=2
*_u16(a,uint32(b+c))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+14))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+12))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+8))=uint16(w)
*_u16(a,uint32(b+10))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,A,B,C,j,k,l,n,q,r,s,t,u,f,g,b int32
var v,h,c,D,i,E,F,w,G,H,I,x,o,d,y,p int32
var J,K,L,N,z int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(A+n))
r= *_i32(a,uint32(n+B))
s= *_i32(a,uint32(n+C))
t= *_i32(a,uint32(k))
u=0
if e!=1{goto c
}
d=t
y=u
d:p=y<<1
J=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(d)+2)=uint16(J)
K=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(d)+4)=uint16(K)
L=int32(*_u16(a,uint32(p+q)))
N=65535
*_u16(a,uint32(d))=uint16(N)
*_u16(a,uint32(d)+6)=uint16(L)
e:z=1
if 2<=l{j=j+z
k=k+4
l=l-z
goto b
}
a:return
c:f=r
g=q
b=t
v=u
h=s
f:c=2
D=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(b+c))=uint16(D)
i=4
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+i))=uint16(E)
F=int32(*_u16(a,uint32(g)))
w=65535
*_u16(a,uint32(b))=uint16(w)
*_u16(a,uint32(b+6))=uint16(F)
G=int32(*_u16(a,uint32(h+c)))
*_u16(a,uint32(b+10))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+12))=uint16(H)
I=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+8))=uint16(w)
*_u16(a,uint32(b+14))=uint16(I)
x=b+16
o=v+c
if e&-2!=o{f=f+i
g=g+i
b=x
v=o
h=h+i
goto f
}
if e&1==0{goto e
}
d=x
y=o
goto d
}
func Fn30664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,K,L,g,r,N,s,O,P,h,i,Q,e,c,j,t int32
var b,u,R,k,v,l,n,w,x,y,z,A,o,B,d,p int32
var C,D,q,E,F,G,H,I,f,S int32
J=m.G0
K=m.G4
if J-K<65536{goto c
}
L=m.G0
m.G0=L-32
g=l2<<7
r=base.I32_div_u_s(int32(999999988),g)
N= *_i32(a,uint32(l0)+4)
if 999999989<=uint32(g){goto d
}
e:if r<l3{goto f
}
h=l3
g: *_i32(a,uint32(N)+80)=h
i=Fn30667(m,l0,l1,l3<<2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if l3!=0{goto h
}
i:S=m.G0
m.G0=S+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+20)=70
O= *_i32(a,uint32(s))
m.T0[O].(func(*base.Module,int32))(m,l0)
a=m.M
P=m.ExcPending
if P==0{goto e
}
a:return 0
f:h=r
goto g
h:e=l2<<7
c=0
j=h
j:t=l3-c
if uint32(j)<uint32(t){goto k
}
b=t
l:u=Fn30666(m,l0,l1,g*b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{f=c
goto b
}
k=b&3
if k==0{goto m
}
v=c+k
l=i+c<<2
n=u
w=k
n: *_i32(a,uint32(l))=n
x=n+e
y=w-1
if y!=0{l=l+4
n=x
w=y
goto n
}
z=v
A=x
o=v
B=b& -4
o:if uint32(b)<4{f=z
goto b
}
d=i+o<<2
p=A
C=0-o
D=B
p: *_i32(a,uint32(d))=p
q=4
E=p+e
*_i32(a,uint32(d+q))=E
F=E+e
*_i32(a,uint32(d+8))=F
G=F+e
*_i32(a,uint32(d+12))=G
H=C-q
I=D-q
if I!=0{d=d+16
p=G+e
C=H
D=I
goto p
}
f=0-H
b:if uint32(f)<uint32(l3){c=f
j=b
goto j
}
goto i
k:b=j
goto l
m:z=c
A=u
o=c
B=b
goto o
}
func Fn30766(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,d,h,f,l,i,b,B,C,D,n,o,E,p int32
var q,F,G,H,I,J,K,r,s,c,j,L,t,u,N,v int32
var w,O,P,Q,R,S,x,e,T,k,g int32
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
d=A-16
m.G0=d
h=38
f= *_i32(a,uint32(l0)+40)
if f==0{g=h
goto c
}
l= *_i32(a,uint32(l0)+36)
if l<=0{g=h
goto c
}
i=f+l<<2-4
h:b= *_i32(a,uint32(i))
B= *_i32(a,uint32(b)+4)
if B!=1970170211{goto a
}
C=int32(*_u16(a,uint32(b)+8))
switch C{case 0:goto i
default:case 3:goto j
}
a:r=i-4
if uint32(f)<=uint32(r){i=r
goto h
}
s= *_i32(a,uint32(l0)+36)
if s<=0{g=h
goto c
}
c=f+s<<2-4
k:j= *_i32(a,uint32(c))
L= *_i32(a,uint32(j)+4)
if L==1970170211{goto l
}
f:x=c-4
if uint32(f)<=uint32(x){c=x
goto k
}
g=h
c:m.G0=d+16
return g
g:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0)+92)=k
g=0
goto c
b:T= *_i32(a,uint32(e))
k=T
goto e
j:K=int32(*_u16(a,uint32(b)+10))
if K==10{k=b
goto e
}
goto a
i:D=int32(*_u16(a,uint32(b)+10))
switch D-4{case 0:k=b
goto e
default:goto a
case 2:}
n= *_i32(a,uint32(b))
if n==0{goto a
}
o= *_i32(a,uint32(n)+96)
E= *_i32(a,uint32(o))
p= *_i32(a,uint32(E)+32)
if p==0{goto a
}
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,o,8559672)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if q==0{goto a
}
G= *_i32(a,uint32(q))
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,b,d+8)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if H!=0{goto a
}
J= *_i32(a,uint32(d)+12)
if J!=13{goto a
}
e=i
goto b
d:return 0
l:t= *_i32(a,uint32(j))
if t==0{e=c
goto b
}
u= *_i32(a,uint32(t)+96)
N= *_i32(a,uint32(u))
v= *_i32(a,uint32(N)+32)
if v==0{e=c
goto b
}
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,u,8559672)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
if w==0{e=c
goto b
}
P= *_i32(a,uint32(w))
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,j,d+8)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
if Q!=0{e=c
goto b
}
S= *_i32(a,uint32(d)+12)
if S&-2!=14{e=c
goto b
}
goto f
goto f
}
func Fn31136(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,c,i,b,A,o,e,d,p,q,B,j,C,D,k,r int32
var s,f,l,t,u,g,n,E,F,v,w,G,H,x,y,I int32
var J,K,L,N,h int32
z=m.G0
c=z-16
m.G0=c
*_i32(a,uint32(c)+12)=0
i= *_i32(a,uint32(l2))
b=Fn30728(m,i,24,c+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o= *_i32(a,uint32(c)+12)
if o!=0{h=o
goto b
}
e=l0+4
if uint32(l1)<uint32(e){goto c
}
d=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b)+4)=uint8(d)
p=int32(*_u16(a,uint32(l0)+1))
q=8
B=p<<(uint(q)%32)|int32(uint32(p)>>(uint(q)%32))
*_u16(a,uint32(b)+6)=uint16(B)
j=int32(*_u8(a,uint32(l0)+3))
*_u8(a,uint32(b)+5)=uint8(j)
C= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(l2)+148)
*_i32(a,uint32(b)+12)=C+e-D
k=1
r=j&k
if r!=0{goto d
}
s=3
e:f=int32(uint32(j)>>(uint(k)%32))&k+s
*_i32(a,uint32(b)+8)=f
if uint32(l1)<uint32(e+f*d){goto c
}
if d!=0{goto f
}
Fn30730(m,i,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+12)
h=L
b:m.G0=c+16
return h
a:return 0
c:Fn30730(m,i,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=8
goto b
d:s=5
goto e
f:if r!=0{goto g
}
E=int32(*_u8(a,uint32(l0)+5))
F=int32(*_u8(a,uint32(l0)+4))
v=16
*_i32(a,uint32(b)+16)=E|F<<(uint(v)%32)
w=e+(d-1)*f
G=int32(*_u8(a,uint32(w)))
H=int32(*_u8(a,uint32(w)+1))
x=G<<(uint(v)%32)|H
h:y=0
*_i32(a,uint32(b))=y
*_i32(a,uint32(b)+20)=x
I= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(I))=b
*_i32(a,uint32(l2)+140)=b
J= *_i32(a,uint32(l2)+132)
*_i32(a,uint32(l2)+132)=J+d
h=y
goto b
g:l= *_i32(a,uint32(l0)+4)
t=16
u= -16711936
g=8
*_i32(a,uint32(b)+16)=int32(uint32((l^base.I32_rotr(l,t))&u)>>(uint(g)%32))^base.I32_rotr(l,g)
n= *_i32(a,uint32(e+(d-1)*f))
x=int32(uint32((n^base.I32_rotr(n,t))&u)>>(uint(g)%32))^base.I32_rotr(n,g)
goto h
}
func Fn31493(m*base.Module,l0 int32)int32{a:=m.M
var g,s,t,D,E,F,G,H,c,I,J,u,v,w,K,h int32
var i,L,N,d,O,j,P,k,l,e,f,Q,n,x,y,o int32
var p,z,R,q,A,B,r,S,C,b int32
g= *_i32(a,uint32(l0)+52)
s=int32(*_u8(a,uint32(l0)+32))
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l0)+28)
if uint32(D)<=uint32(t){goto b
}
E= *_i32(a,uint32(l0)+56)
F= *_i32(a,uint32(l0)+60)
if uint32(E)<uint32(F){l=g
e=t
goto c
}
b:G= *_i32(a,uint32(l0)+56)
H= *_i32(a,uint32(l0)+60)
if uint32(H)<=uint32(G){goto d
}
v=g
e:if s!=0{goto f
}
h=v
g:i= -1
L= *_i32(a,uint32(l0)+4)
if L!=0{b=i
goto a
}
N= *_i32(a,uint32(l0)+164)
d=Fn30817(m,N,l0+8,h)
a=m.M
O=m.ExcPending
if O!=0{goto h
}
*_i32(a,uint32(l0)+24)=0
j=d<<3
*_i32(a,uint32(l0)+28)=j
P= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=d+P
k= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+4)=base.B2i32(uint32(d)<uint32(k))
if uint32(j)<=uint32(k){b=i
goto a
}
*_i32(a,uint32(l0)+28)=j|1-k
if d==0{b=i
goto a
}
l=h
e=0
c: *_i32(a,uint32(l0)+24)=l+e
f=l0+int32(uint32(e)>>3)
Q=int32(*_u8(a,uint32(f)+8))
n=e&7
x=int32(uint32(Q)>>(uint(n)%32))
y=8
o=y-n
p=l-o
if uint32(p)<uint32(y){goto i
}
z=8
R=int32(*_u8(a,uint32(f+z)+1))
q=p-z
A=f+10
B=16-n
r=int32(int64(R<<(uint(o)%32))|int64(x))
j:if q==0{b=r
goto a
}
S=int32(*_u8(a,uint32(A)))
C= -1
b=int32(int64(S&int32(int64(C<<(uint(q)%32))^int64(C))<<(uint(B)%32))|int64(r))
a:return b
d:c=g+1
*_i32(a,uint32(l0)+52)=c
if 16<uint32(c){b= -1
goto a
}
I= *_i32(a,uint32(l0)+40)
if uint32(c)<uint32(I){goto k
}
J= *_i32(a,uint32(l0)+48)
u=J+1
l: *_i32(a,uint32(l0)+60)=u
v=c
goto e
k:u=int32(1)<<(uint(c)%32)-256
goto l
f: *_i32(a,uint32(l0)+60)=256
w=9
*_i32(a,uint32(l0)+52)=w
K=0
*_u8(a,uint32(l0)+32)=uint8(K)
h=w
goto g
h:return 0
i:q=p
A=f+9
B=o
r=x
goto j
}
func Fn31722(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,b,y,z,A,B,C,D,E,F,G,H,c,I,J int32
var K,L,N,O,P,Q,R,S,d,T,U,V,W,X,Y,Z int32
var aa,ab,e,ac int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l2))
if 0<i{goto a
}
if 23<uint32(l1){goto b
}
switch l1-5{case 0:goto e
case 1:goto f
default:case 3:goto g
}
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+56)
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+64)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
ab= *_i32(a,uint32(l2))
if 0<ab{goto a
}
e= *_i32(a,uint32(l0+l1<<2)+4)
if e<V{goto b
}
if e<=Z{goto a
}
b: *_i32(a,uint32(l2))=1
a:ac=m.G0
m.G0=ac+32
return
d:base.Wasm_trap_unreachable()
for{}
g:I= *_i32(a,uint32(l0)+36)
if I==0{goto b
}
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+56)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,8)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O)+64)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l0,8)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S= *_i32(a,uint32(l2))
if 0<S{goto a
}
d= *_i32(a,uint32(l0)+36)
if d<L{goto b
}
if Q<d{goto b
}
goto a
f:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+172)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l2))
if 0<C{goto a
}
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+168)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,A,l2)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H= *_i32(a,uint32(l2))
if 0<H{goto a
}
c= *_i32(a,uint32(l0)+28)
if c<=0{goto b
}
if F<c{goto b
}
goto a
e:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+172)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
o= *_i32(a,uint32(l2))
if 0<o{goto a
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+140)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+164)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l,r,l2)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
x= *_i32(a,uint32(l2))
if 0<x{goto a
}
b= *_i32(a,uint32(l0)+24)
if b<=0{goto b
}
if v<b{goto b
}
goto a
c:return
}
func Fn32480(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,F,b,G,H,k,I,J,l,d,n,o,c,p,q,e int32
var K,r,s,L,t,N,u,O,f,v,g,w,x,P,y,Q int32
var R,S,T,z,A,h,B,C,U,D,V,W,i,E,X,Y int32
var Z int32
var aa int64
j=0
F=m.G0
b=F+ -64
m.G0=b
Fn32474(m,b,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
aa= *_i64(a,uint32(b)+56)
if aa!=0{goto d
}
I= *_i32(a,uint32(b)+52)
Fn33742(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=0
*_i32(a,uint32(b)+52)=l
d= *_i32(a,uint32(b)+4)
if d<=l{goto b
}
n=d&3
o= *_i32(a,uint32(b)+8)
if 4<=uint32(d){goto e
}
v=j
f:g=o+v<<2
w=n
g:x= *_i32(a,uint32(g))
P= *_i32(a,uint32(x)+8)
*_i32(a,uint32(x)+8)=0-P
y=w-1
if y!=0{g=g+4
w=y
goto g
}
b:Fn32458(m,b,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn32294(m,l0,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h:S= *_i32(a,uint32(b)+52)
Fn33742(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
z= *_i32(a,uint32(b)+4)
if 0<z{goto i
}
j:X=int32(*_u8(a,uint32(b)+16))
if X!=0{goto k
}
c:m.G0=b- -64
return
a:return
d: *_i32(a,uint32(l2))=1
H=17
*_u8(a,uint32(l0)+10)=uint8(H)
k=0
*_u16(a,uint32(l0)+8)=uint16(k)
*_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=25849780
goto h
e:c=o
p=j
l:q= *_i32(a,uint32(c))
e=0
K= *_i32(a,uint32(q)+8)
*_i32(a,uint32(q)+8)=e-K
r=4
s= *_i32(a,uint32(c+r))
L= *_i32(a,uint32(s)+8)
*_i32(a,uint32(s)+8)=e-L
t= *_i32(a,uint32(c+8))
N= *_i32(a,uint32(t)+8)
*_i32(a,uint32(t)+8)=e-N
u= *_i32(a,uint32(c+12))
O= *_i32(a,uint32(u)+8)
*_i32(a,uint32(u)+8)=e-O
f=p+r
if d&2147483644!=f{c=c+16
p=f
goto l
}
if n==0{goto b
}
v=f
goto f
i:A=0
h=A
B=z
C=A
m:U= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(U+h))
if D!=0{goto n
}
i=B
o:E=C+1
if E<i{h=h+4
B=i
C=E
goto m
}
goto j
n:Fn33742(m,D)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+4)
i=W
goto o
k:Y= *_i32(a,uint32(b)+8)
Fn34280(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
goto c
}
func Fn32938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,F,b,K,L,N,v,w,O,P,Q,R,S,T int32
var U,G,V,x,W,y,X,e,z,Y,f,g,A,Z,h,i int32
var j,B,aa,k,l,n,C,ab,o,p,q,D,ac,r,s,t int32
var E,ad,u,d,c,ae int32
var af,ag float64
H=m.G0
I=m.G4
if H-I<65536{goto j
}
J=m.G0
m.G0=J-32
F=1
if l0==l1{d=F
goto b
}
b=Fn15043(m,l1,25885348,25866540,0)
a=m.M
K=m.ExcPending
if K!=0{goto i
}
if b==0{goto k
}
L= *_i32(a,uint32(l0)+96)
N= *_i32(a,uint32(b)+96)
if L==N{d=F
goto b
}
v= *_i32(a,uint32(b)+100)
w= *_i32(a,uint32(l0)+100)
if w==0{goto l
}
if v==0{goto m
}
O= *_i32(a,uint32(w))
P= *_i32(a,uint32(O)+12)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,w,v)
a=m.M
R=m.ExcPending
if R!=0{goto i
}
if Q==0{goto n
}
S= *_i32(a,uint32(l0)+100)
if S==0{goto c
}
T= *_i32(a,uint32(l0)+112)
U= *_i32(a,uint32(b)+112)
if T!=U{goto o
}
af= *_f64(a,uint32(l0)+104)
ag= *_f64(a,uint32(b)+104)
if base.F64_eq(af,ag)!=0{goto c
}
c=0
a:ae=m.G0
m.G0=ae+32
return c
j:base.Wasm_trap_unreachable()
for{}
b:c=d
goto a
i:return 0
k:c=0
goto a
c:G=int32(*_u16(a,uint32(l0)+88))
V=int32(*_u16(a,uint32(b)+88))
if G!=V{goto p
}
x=int32(*_u16(a,uint32(l0)+68))
W=int32(*_u16(a,uint32(b)+68))
if x!=W{goto q
}
y=int32(*_u16(a,uint32(l0)+70))
X=int32(*_u16(a,uint32(b)+70))
if y!=X{goto r
}
e=0
z=int32(*_u16(a,uint32(l0)+72))
Y=int32(*_u16(a,uint32(b)+72))
if z!=Y{d=e
goto b
}
f= *_i32(a,uint32(l0)+76)
g= *_i32(a,uint32(b)+76)
if f|g==0{h=1
goto d
}
A=0
if base.B2i32(f!=A)^base.B2i32(g!=A)!=0{h=A
goto d
}
if f==g{h=1
goto d
}
Z=Fn37983(m,f,g,base.I32_extend16_s(x)<<3)
a=m.M
h=base.B2i32(Z==0)
d:if h==0{d=e
goto b
}
i= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(b)+80)
if i|j==0{k=1
goto e
}
B=0
if base.B2i32(i!=B)^base.B2i32(j!=B)!=0{k=B
goto e
}
if i==j{k=1
goto e
}
aa=Fn37983(m,i,j,base.I32_extend16_s(y)<<2)
a=m.M
k=base.B2i32(aa==0)
e:if k==0{d=e
goto b
}
l= *_i32(a,uint32(l0)+84)
n= *_i32(a,uint32(b)+84)
if l|n==0{o=1
goto f
}
C=0
if base.B2i32(l!=C)^base.B2i32(n!=C)!=0{o=C
goto f
}
if l==n{o=1
goto f
}
ab=Fn37983(m,l,n,base.I32_extend16_s(z)<<3)
a=m.M
o=base.B2i32(ab==0)
f:if o==0{d=e
goto b
}
p= *_i32(a,uint32(l0)+92)
q= *_i32(a,uint32(b)+92)
if p|q==0{r=1
goto g
}
D=0
if base.B2i32(p!=D)^base.B2i32(q!=D)!=0{r=D
goto g
}
if p==q{r=1
goto g
}
ac=Fn37983(m,p,q,base.I32_extend16_s(G)<<3)
a=m.M
r=base.B2i32(ac==0)
g:if r==0{d=e
goto b
}
s= *_i32(a,uint32(l0)+96)
t= *_i32(a,uint32(b)+96)
if s|t==0{u=1
goto h
}
E=0
if base.B2i32(s!=E)^base.B2i32(t!=E)!=0{u=E
goto h
}
if s==t{u=1
goto h
}
ad=Fn37983(m,s,t,base.I32_extend16_s(x+y+z))
a=m.M
u=base.B2i32(ad==0)
h:d=u
goto b
l:if v==0{goto c
}
c=0
goto a
m:c=0
goto a
n:c=0
goto a
o:c=0
goto a
p:c=0
goto a
q:c=0
goto a
r:c=0
goto a
}
func Fn34500(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,N,b,O,c,v,P,Q,R,k,S,T,U,V,W,B int32
var C,X,Y,Z,D,f,aa,l,n,ab,E,i,ac,j,o,ad int32
var w,x,F,p,G,ae,d,y,af,q,ag,ah,ai,aj,ak,g int32
var r,H,al,am,an,ao,ap,aq,ar,I,as,s,e,at,h,au int32
var z,av,t,aw,J,K,ax,ay,az,A int32
var L int64
_,_,_=ao,aq,ay
u=0
N=m.G0
b=N-144
m.G0=b
O= *_i32(a,uint32(l5))
if u<O{A=u
goto f
}
if l1==0{goto p
}
if l2< -1{goto c
}
q:if l3==0{goto r
}
if l4<0{goto c
}
s:if l1==0{goto g
}
if l1!=l3{goto g
}
c: *_i32(a,uint32(l5))=1
A=u
f:m.G0=b+144
return A
g:c=b+80
v=0
*_u16(a,uint32(c)+4)=uint16(v)
*_i32(a,uint32(c))=26254004
if l3==v{goto t
}
if l4<v{goto u
}
if 0<=l4{goto v
}
u:Q=1
*_u16(a,uint32(c)+4)=uint16(Q)
*_i64(a,uint32(c)+12)=0
h:if l2==0{goto a
}
if l0==0{goto i
}
k=Fn15043(m,l0,25914784,25914820,0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if k==0{goto i
}
*_i32(a,uint32(b)+20)=c
T= *_i32(a,uint32(k)+4)
L=0
*_i64(a,uint32(b)+24)=L
*_i32(a,uint32(b)+16)=T
*_i64(a,uint32(b)+32)=L
U=0
*_u8(a,uint32(b)+40)=uint8(U)
V=Fn34544(m,b+16,l2,l5)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=0{goto w
}
x:D= *_i32(a,uint32(b)+24)
if D==0{goto a
}
f= *_i32(a,uint32(b)+20)
aa= *_i32(a,uint32(b)+32)
l=(aa-D)>>1
if l< -1{goto a
}
n=int32(*_u16(a,uint32(f)+4))
if n&16==0{goto a
}
ab= *_i32(a,uint32(f)+12)
E=n&2
if E!=0{goto y
}
i=ab
z:if l== -1{goto A
}
if l<i{goto B
}
F=i
C:p=F
D:if p<=1023{goto E
}
*_i32(a,uint32(f)+8)=p
G=n| -32
F:ae=G&65519
*_u16(a,uint32(f)+4)=uint16(ae)
a: *_i32(a,uint32(b)+8)=l3
I=b+8
as= *_i32(a,uint32(c)+8)
s=int32(*_i16(a,uint32(c)+4))
if s<0{goto G
}
e=s>>5
H:at= *_i32(a,uint32(l5))
if at<=0{goto I
}
J=e
J:K=J
K:ax= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=ax
ay=Fn35521(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
A=K
goto f
p:if l2==0{goto q
}
goto c
r:if l4==0{goto s
}
goto c
t:P=2
*_u16(a,uint32(c)+4)=uint16(P)
goto h
v:R=0
*_i32(a,uint32(c)+16)=l3
*_u16(a,uint32(c)+4)=uint16(R)
*_i32(a,uint32(c)+12)=l4
goto h
i: *_i32(a,uint32(b)+12)=l1
d=b+16
y=int32(uint32(l2)>>31)
af=8
*_u16(a,uint32(d)+4)=uint16(af)
*_i32(a,uint32(d))=26254004
q= *_i32(a,uint32(b+12))
if q==0{goto L
}
if l2< -1{goto d
}
if base.B2i32(y==0)&base.B2i32(l2== -1)!=0{goto d
}
if y==0{goto j
}
if l2== -1{goto j
}
ah=int32(*_u16(a,uint32(q+l2<<1)))
if ah!=0{goto d
}
g=l2
r=8
k:if g<=1023{goto M
}
*_i32(a,uint32(d)+8)=g
H=r| -32
N: *_i32(a,uint32(d)+16)=q
*_u16(a,uint32(d)+4)=uint16(H)
*_i32(a,uint32(d)+12)=g+base.B2i32(y!=0)
l:al= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=al
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+12)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,c,l5)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq=Fn35521(m,d)
a=m.M
ar=m.ExcPending
if ar==0{goto a
}
b:return 0
w:B=0
if B<=l2{goto O
}
C=B
P:X= *_i32(a,uint32(k))
Y= *_i32(a,uint32(X)+72)
m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32))(m,k,l1,C,b+16,l5)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
goto x
O:C=l1+l2<<1
goto P
y:i=29
goto z
A:ac= *_i32(a,uint32(f)+16)
if E!=0{goto Q
}
j=ac
R:if i<=0{x=j
goto m
}
o=j
S:ad=int32(*_u16(a,uint32(o)))
if ad==0{x=o
goto m
}
w=o+2
if uint32(w)<uint32(j+i<<1){o=w
goto S
}
x=w
m:p=(x-j)>>1
goto D
Q:j=f+6
goto R
B:F=l
goto C
E:G=n&31|p<<5
goto F
L:ag=2
*_u16(a,uint32(d)+4)=uint16(ag)
goto l
j:if l2!= -1{g=l2
r=8
goto k
}
aj=Fn35766(m,q)
a=m.M
ak=int32(*_u16(a,uint32(d)+4))
g=aj
r=ak
goto k
d:ai=1
*_u16(a,uint32(d)+4)=uint16(ai)
*_i64(a,uint32(d)+12)=0
goto l
M:H=r&31|g<<5
goto N
G:e=as
goto H
I:if l4<0{goto n
}
if s&1!=0{goto n
}
h= *_i32(a,uint32(I))
if l4==0{goto o
}
if h!=0{goto o
}
n: *_i32(a,uint32(l5))=1
K=e
goto K
o:if e<=0{t=h
goto e
}
if l4<e{t=h
goto e
}
au= *_i32(a,uint32(c)+16)
if s&2!=0{goto T
}
z=au
U:if z==h{t=h
goto e
}
Fn35776(m,h,z,e)
a=m.M
av= *_i32(a,uint32(I))
t=av
e:aw=Fn35780(m,t,l4,e,l5)
a=m.M
J=aw
goto J
T:z=b+86
goto U
}
func Fn35210(m*base.Module,l0 int32)int32{e:=m.M
var c,a,f,d,b int32
c=0
if l0==c{b=c
}else{a=int32(*(*uint16)(unsafe.Add(e,uint32(l0))))
f=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+8)))
if f==0{b=a
}else{d=8
b=a<<(uint(d)%32)|int32(uint32(a&65280)>>(uint(d)%32))
}
}
return b&65535
}
func Fn36027(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,i,e,g,p,q,h,r,s,f,t,c,u,v,j int32
var k,l,w,n,x,o,y,z,A,B,C int32
d=m.G0
b=d+ -64
m.G0=b
if l1&8192!=0{goto e
}
i=9055252
f:if l1&4096!=0{goto g
}
e=i
h:g=8649546
if l0==0{c=g
goto b
}
p= *_i32(a,uint32(l0))
if p!=0{c=g
goto b
}
q= *_i32(a,uint32(l0)+96)
if q==1{c=g
goto b
}
h=0
if l0==h{f=h
goto d
}
r= *_i32(a,uint32(l0))
if r!=0{f=h
goto d
}
s= *_i32(a,uint32(l0)+116)
f=s
d:if 53<uint32(f){c=8891884
goto b
}
t= *_i32(a,uint32(f<<2)+uint32(_consts[256]))
c=t
b:if l1&1!=0{goto i
}
if l1&16384!=0{goto j
}
if l1&2==0{goto a
}
if l2==0{goto k
}
if 0<=l2{goto a
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[257])))
if B&1==0{goto a
}
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=e
Fn36001(m,1,9736967,d+-48)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
a:m.G0=b- -64
return
e:i=8475577
goto f
g:e=8519359
goto h
i:u=int32(*(*uint8)(unsafe.Add(a,_consts[257])))
if u&1==0{goto a
}
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=e
Fn36001(m,1,9733450,d+-16)
a=m.M
v=m.ExcPending
if v==0{goto a
}
c:return
j:j=l2>>8
if j==2{goto l
}
k=8707918
m:if j==1{goto n
}
l=k
o:if uint32(l2&255)<=121{goto p
}
n=8707918
q:x=int32(*(*uint8)(unsafe.Add(a,_consts[257])))
if x&1==0{goto a
}
*_i32(a,uint32(b)+40)=n
*_i32(a,uint32(b)+36)=l
if l1&4!=0{goto r
}
o=8889968
s: *_i32(a,uint32(b)+32)=o
Fn36001(m,1,9733178,d+-32)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
goto a
l:k=8801437
goto m
n:l=8852560
goto o
p:w= *_i32(a,uint32(l2&127<<2)+uint32(_consts[258]))
n=w
goto q
r:o=9090271
goto s
k:z=int32(*(*uint8)(unsafe.Add(a,_consts[257])))
if z&1==0{goto a
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=e
Fn36001(m,1,9737078,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
goto a
goto a
}
func Fn36065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var D,a,c,l,n,f,g,h,o,p,E,F,G,q,H,r int32
var s,t,u,d,I,i,v,j,w,x,y,k,z,A,B,J int32
var K,L,C,e int32
D=m.G0
a=D-16
m.G0=a
if l1!=0{goto d
}
e:l=0
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(l)
if l2== -1{goto f
}
n=l2
g:f=l
g=n
h: *(*uint8)(unsafe.Add(b,uint32(f+a+14)))=uint8(g)
h=f-1
o=int32(uint32(g)>>8)
if o!=0{f=h
g=o
goto h
}
p=Fn36068(m,l0,h+a+15,1-h)
b=m.M
E=m.ExcPending
if E!=0{goto a
}
if p<0{e= -1
goto b
}
F=Fn36068(m,l0,9844351,0)
b=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{goto i
}
q=p
j:e=q
b:m.G0=a+16
return e
k:if 2147483638<uint32(c){e= -1
goto b
}
H= *(*int32)(unsafe.Add(b,uint32(l1)+4))
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
r=a+15
if uint32(c)<128{goto l
}
s=int32(uint32(c)>>8)
if s==0{d=a+14
goto c
}
*(*uint8)(unsafe.Add(b,uint32(a)+14))=uint8(s)
t=int32(uint32(c)>>16)
if t==0{d=a+13
goto c
}
*(*uint8)(unsafe.Add(b,uint32(a)+13))=uint8(t)
u=int32(uint32(c)>>24)
if u==0{d=a+12
goto c
}
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(u)
d=a+11
c:I=r-d^128
*(*uint8)(unsafe.Add(b,uint32(d)))=uint8(I)
i=d
m:if l2== -1{goto n
}
v=l2
o:j=v
w=a-i+16
x=i
p:y=1
k=x-y
*(*uint8)(unsafe.Add(b,uint32(k)))=uint8(j)
z=w+y
A=int32(uint32(j)>>8)
if A!=0{j=A
w=z
x=k
goto p
}
B=Fn36068(m,l0,k,z)
b=m.M
J=m.ExcPending
if J!=0{goto a
}
if B<0{e= -1
goto b
}
K=Fn36068(m,l0,H,c)
b=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto q
}
C=B+c
r:e=C
goto b
d:c= *(*int32)(unsafe.Add(b,uint32(l1)))
if c!=0{goto k
}
goto e
f:n=4
goto g
a:return 0
i:q= -1
goto j
l:i=r
goto m
n:v=4
goto o
q:C= -1
goto r
}
func Fn36667(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,K,L,l,c,w,N,n,o,O,P,x,y,Q,p,b int32
var z,d,h,g,q,A,R,i,B,C,D,E,j,k,r,F int32
var G,s,H,I,S,t,u,T,U,J,v,e int32
f= -1
if l0==0{e=f
goto a
}
if l1==0{e=f
goto a
}
K=int32(*_u8(a,uint32(l1)))
if K==0{e=f
goto a
}
L= *_i32(a,uint32(l0)+8)
if L==0{e=f
goto a
}
l=l1
f:c=int32(*_u8(a,uint32(l)))
if c==34{goto b
}
if c==0{goto g
}
if uint32((c-65)&255)<26{goto h
}
y=c
i:if y==base.I32_extend8_s(c){l=l+1
goto f
}
b:Q=Fn37997(m,l1)
a=m.M
p=Q+1
b=Fn38022(m,p)
a=m.M
if b==0{goto c
}
if p==0{goto c
}
base.MemoryCopy(m,b,l1,p)
c:if b==0{e=f
goto a
}
z=int32(*_u8(a,uint32(b)))
if z!=0{goto j
}
G=b
k:s=0
*_u8(a,uint32(G))=uint8(s)
H= -1
I= *_i32(a,uint32(l0)+4)
if I<=s{v=H
goto d
}
S= *_i32(a,uint32(l0)+8)
t=S
u=s
l:T= *_i32(a,uint32(t))
U=Fn37990(m,b,T)
a=m.M
if U==0{goto m
}
J=u+1
if I!=J{t=t+28
u=J
goto l
}
v=H
d:Fn38023(m,b)
a=m.M
e=v
a:return e
g:w= *_i32(a,uint32(l0)+4)
if w<=0{goto b
}
N= *_i32(a,uint32(l0)+8)
n=N
o=0
n:O= *_i32(a,uint32(n))
P=Fn37990(m,l1,O)
a=m.M
if P==0{goto o
}
x=o+1
if w!=x{n=n+28
o=x
goto n
}
goto b
o:return o
h:y=c|32
goto i
j:d=b
h=z
g=b
q=0
p:if q&1!=0{goto q
}
i=h&255
if i==34{goto r
}
if uint32((i-65)&255)<26{goto s
}
B=i
t:C=B
u:D=C
E=d
v: *_u8(a,uint32(g))=uint8(D)
j=E
k=g+1
r=q
e:F=int32(*_u8(a,uint32(j)+1))
if F!=0{d=j+1
h=F
g=k
q=r
goto p
}
G=k
goto k
q:if h&255!=34{C=h
goto u
}
A=34
R=int32(*_u8(a,uint32(d)+1))
if R==A{D=A
E=d+1
goto v
}
j=d
k=g
r=0
goto e
r:j=d
k=g
r=1
goto e
s:B=i|32
goto t
m:v=u
goto d
}
func Fn36998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32)int32{a:=m.M
var aQ,b,ab,aR,ac,aS,ad,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,E,F,o,p,q,r,ae,G,af,ag,ah,ai,H,aj,ak int32
var al,am,c,s,d,I,e,an,t,J,ao,f,K,u,L,v int32
var N,O,ap,aq,P,ar,Q,R,w,S,as,at,T,x,y,au int32
var av,U,V,W,aw,ax,ay,az,aA,aB,X,aC,aD,aE,aF,aG int32
var Y,aH,a3,aI,a4,j,g,a5,z,a6,a7,a8,aJ,aK,a9,ba int32
var k,h,bb,A,bc,bd,be,aL,bf,bg,bh,l,i,bi,B,bj int32
var bk,bl,aM int32
var C,aN,aO,D,aP,Z,aa,n int64
_=a9
aQ=m.G0
b=aQ-352
m.G0=b
ab=12
aR= *_i32(a,uint32(l4+ab))
ac=8
aS= *_i32(a,uint32(l4+ac))
ad=4
aT= *_i32(a,uint32(l4+ad))
aU= *_i32(a,uint32(l5+28))
aV= *_i32(a,uint32(l5+24))
aW= *_i32(a,uint32(l5+20))
aX= *_i32(a,uint32(l5+16))
aY= *_i32(a,uint32(l5+ab))
aZ= *_i32(a,uint32(l5+ac))
a0= *_i32(a,uint32(l5+ad))
a1= *_i32(a,uint32(l4))
a2= *_i32(a,uint32(l5))
E=a1
F=a2
o=1797285236
p=2036477234
q=857760878
r=1634760805
ae=aT
G=aX
af=aS
ag=aY
ah=aZ
ai=a0
H=aW
aj=aR
ak=aV
al=aU
am=22
d:c=7
s=base.I32_rotl(r+H,c)^ag
d=9
I=base.I32_rotl(s+r,d)^af
e=13
an=base.I32_rotl(I+s,e)^H
t=base.I32_rotl(o+G,c)^ah
J=base.I32_rotl(t+o,d)^ae
ao=base.I32_rotl(J+t,e)^G
f=18
K=base.I32_rotl(ao+J,f)^o
u=al^base.I32_rotl(E+p,c)
L=an^base.I32_rotl(K+u,c)
v=aj^base.I32_rotl(F+q,c)
N=ak^base.I32_rotl(v+q,d)
O=base.I32_rotl(L+K,d)^N
ap=base.I32_rotl(O+L,e)^u
aq=base.I32_rotl(ap+O,f)^K
P=base.I32_rotl(p+u,d)^ai
ar=base.I32_rotl(u+P,e)^E
Q=base.I32_rotl(ar+P,f)^p
R=base.I32_rotl(Q+v,c)^ao
w=base.I32_rotl(R+Q,d)^I
S=base.I32_rotl(w+R,e)^v
as=base.I32_rotl(S+w,f)^Q
at=base.I32_rotl(v+N,e)^F
T=base.I32_rotl(N+at,f)^q
x=base.I32_rotl(T+s,c)^ar
y=base.I32_rotl(x+T,d)^J
au=base.I32_rotl(y+x,e)^s
av=base.I32_rotl(au+y,f)^T
U=base.I32_rotl(I+an,f)^r
V=base.I32_rotl(U+t,c)^at
W=base.I32_rotl(V+U,d)^P
aw=base.I32_rotl(W+V,e)^t
ax=base.I32_rotl(aw+W,f)^U
ay=2
az=am-ay
if uint32(ay)<uint32(az){E=x
F=V
o=aq
p=as
q=av
r=ax
ae=y
G=R
af=w
ag=au
ah=aw
ai=W
H=L
aj=S
ak=O
al=ap
am=az
goto d
}
*_i32(a,uint32(b))=ax
*_i32(a,uint32(b+28))=S
*_i32(a,uint32(b+24))=w
*_i32(a,uint32(b+20))=y
*_i32(a,uint32(b+16))=x
*_i32(a,uint32(b+12))=aq
*_i32(a,uint32(b+8))=as
*_i32(a,uint32(b+4))=av
if base.B2i32(uint32(l2)<uint32(l0))&base.B2i32(uint64(base.I64_extend_i32_u(l0-l2))<uint64(l3))==0{goto e
}
f:aA=base.I32_wrap_i64(l3)
if aA!=0{goto g
}
h:C=0
*_i64(a,uint32(b)+56)=C
*_i64(a,uint32(b)+48)=C
*_i64(a,uint32(b)+40)=C
*_i64(a,uint32(b)+32)=C
aN=32
if uint64(aN)<=uint64(l3){goto i
}
aO=l3
j:X=l0
aC=base.B2i32(32<uint64(l3))
aa=aO
k:aD=base.I32_wrap_i64(aa)
if aD!=0{goto l
}
m:aE=X
aF=aC
n=aa
aG=0
n:Y=b+32
aH=l4+16
Fn37015(m,Y,Y,n+32,aH,b)
a=m.M
Fn36941(m,b+96,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if aG!=0{goto b
}
aI=base.I32_wrap_i64(n)
if aI==0{goto b
}
base.MemoryCopy(m,l0,b- -64,aI)
b:a4=m.G0
j=a4-16
*_i32(a,uint32(j)+12)=b+32
g=0
o:a5= *_i32(a,uint32(j)+12)
z=0
*_u8(a,uint32(a5+g))=uint8(z)
a6= *_i32(a,uint32(j)+12)
*_u8(a,uint32(a6+g+1))=uint8(z)
a7= *_i32(a,uint32(j)+12)
*_u8(a,uint32(a7+g+2))=uint8(z)
a8= *_i32(a,uint32(j)+12)
*_u8(a,uint32(a8+g+3))=uint8(z)
aJ=g+4
if 64!=aJ{g=aJ
goto o
}
if aF!=0{goto p
}
q:ba=m.G0
k=ba-16
*_i32(a,uint32(k)+12)=b
h=0
r:bb= *_i32(a,uint32(k)+12)
A=0
*_u8(a,uint32(bb+h))=uint8(A)
bc= *_i32(a,uint32(k)+12)
*_u8(a,uint32(bc+h+1))=uint8(A)
bd= *_i32(a,uint32(k)+12)
*_u8(a,uint32(bd+h+2))=uint8(A)
be= *_i32(a,uint32(k)+12)
*_u8(a,uint32(be+h+3))=uint8(A)
aL=h+4
if 32!=aL{h=aL
goto r
}
Fn36942(m,b+96,l0,l3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn36943(m,b+96,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=m.G0
l=bh-16
*_i32(a,uint32(l)+12)=b+96
i=0
s:bi= *_i32(a,uint32(l)+12)
B=0
*_u8(a,uint32(bi+i))=uint8(B)
bj= *_i32(a,uint32(l)+12)
*_u8(a,uint32(bj+i+1))=uint8(B)
bk= *_i32(a,uint32(l)+12)
*_u8(a,uint32(bk+i+2))=uint8(B)
bl= *_i32(a,uint32(l)+12)
*_u8(a,uint32(bl+i+3))=uint8(B)
aM=i+4
if 256!=aM{i=aM
goto s
}
m.G0=b+352
return 0
c:D=0
*_i64(a,uint32(b)+56)=D
*_i64(a,uint32(b)+48)=D
*_i64(a,uint32(b)+40)=D
*_i64(a,uint32(b)+32)=D
aP=32
if uint64(aP)<=uint64(l3){goto t
}
Z=l3
u:aB=base.B2i32(32<uint64(l3))
if l3!=0{X=l2
aC=aB
aa=Z
goto k
}
aE=l2
aF=aB
n=Z
aG=1
goto n
e:if uint32(l2)<=uint32(l0){goto c
}
if uint64(l3)<=uint64(base.I64_extend_i32_u(l2-l0)){goto c
}
goto f
g:base.MemoryCopy(m,l0,l2,aA)
goto h
i:aO=aN
goto j
t:Z=aP
goto u
l:base.MemoryCopy(m,b- -64,X,aD)
goto m
a:return 0
p:aK=base.I32_wrap_i64(n)
a9=Fn37014(m,l0+aK,aE+aK,l3-n,aH,1,b)
a=m.M
goto q
}
func Fn37216(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,af,ag,b,p,H,ah,q,r,ai,aj,I,ak,s,J,al int32
var t,u,am,i,j,K,L,N,an,O,P,ao,f,v,Q,ap int32
var d,aq,w,R,ar,x,y,as,at,au,av,aw,ax,z,ay,az int32
var S,aA,aB,T,aC,aD,e,k,l,aE,aF,U,n,V,W,aG int32
var X,aH,aI,aJ,A,Y,aK,aL,o,aM,aN,aO,B,C,Z,aP int32
var D,aQ,E,aR,c,g,F,aa,ab,G,aS,aT,ac,aU,h,aV int32
var aW,aX,aY,aZ,a0,ad,a1,a2 int32
ae=m.G0
af=m.G4
if ae-af<65536{goto o
}
ag=m.G0
b=ag-16
m.G0=b
if l1!=1{goto p
}
Fn16215(m,l0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
I= *_i32(a,uint32(l0)+16)
if I!=0{goto q
}
r:s=0
if l0==s{t=s
goto f
}
J= *_i32(a,uint32(l0)+12)
if J==0{t=s
goto f
}
al= *_i32(a,uint32(J)+100)
t=al
f:u=0
Fn37099(m,t,u,u,9756468,u)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
c:m.G0=b+16
return
o:base.Wasm_trap_unreachable()
for{}
p:p=0
if l0==p{q=p
goto g
}
H= *_i32(a,uint32(l0)+12)
if H==0{q=p
goto g
}
ah= *_i32(a,uint32(H)+100)
q=ah
g:r=0
Fn37099(m,q,r,r,9755550,r)
a=m.M
ai=m.ExcPending
if ai==0{*_i32(a,uint32(l0)+8)=12
goto c
}
a:return
s:i=0
if l0==i{f=i
goto h
}
j= *_i32(a,uint32(l0)+20)
if j<=0{f=i
goto h
}
K=1
L=j-K
*_i32(a,uint32(l0)+20)=L
N= *_i32(a,uint32(l0)+28)
if j!=K{goto t
}
O=i
u: *_i32(a,uint32(l0)+16)=O
P=N+L<<2
ao= *_i32(a,uint32(P))
*_i32(a,uint32(P))=0
f=ao
h:v=0
if l0==v{d=v
goto i
}
Q= *_i32(a,uint32(l0)+12)
if Q==0{d=v
goto i
}
ap= *_i32(a,uint32(Q)+100)
d=ap
i:if d!=0{goto v
}
w:w=0
if l0==w{x=w
goto j
}
R= *_i32(a,uint32(l0)+12)
if R==0{x=w
goto j
}
ar= *_i32(a,uint32(R)+100)
x=ar
j:y=0
Fn37099(m,x,y,y,9775851,y)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn16142(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn16174(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn16145(m,l0,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
q:ak= *_i32(a,uint32(I))
if ak==4{goto s
}
goto r
t:an= *_i32(a,uint32(N+j<<2-8))
O=an
goto u
x:ax= *_i32(a,uint32(f)+24)
z=Fn15347(m,ax,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if z==0{goto y
}
e= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(b)+12)
l=0
if e==l{o=l
goto d
}
if k==0{o=l
goto d
}
aE=Fn15581(m,k,8792038)
a=m.M
if aE!=0{o=8994066
goto d
}
aF= *_i32(a,uint32(e)+56)
if aF==0{goto k
}
U= *_i32(a,uint32(e)+60)
if U<=0{goto k
}
n=0
V=U
W=l
z:aG= *_i32(a,uint32(e)+56)
X= *_i32(a,uint32(aG+n))
if X!=0{goto A
}
A=V
B:Y=W+1
if Y<A{n=n+4
V=A
W=Y
goto z
}
k:aK= *_i32(a,uint32(e)+88)
aL=Fn15177(m,aK,k)
a=m.M
o=aL
d:B=o
C:if B!=0{c=z
g=B
goto e
}
C=0
if l0==C{D=C
goto l
}
Z= *_i32(a,uint32(l0)+12)
if Z==0{D=C
goto l
}
aP= *_i32(a,uint32(Z)+100)
D=aP
l:aQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=aQ
E=0
Fn37099(m,D,E,E,9763405,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=z
g=E
e:F=0
if c==F{h=F
goto b
}
if g==0{h=F
goto b
}
if d==0{goto m
}
aa= *_i32(a,uint32(d)+48)
if aa==0{goto m
}
ab=Fn15179(m,aa,c,g)
a=m.M
if ab!=0{h=ab
goto b
}
m:G=0
aS= *(*int32)(unsafe.Add(a,_consts[259]))
if aS==G{h=G
goto b
}
aT= *(*int32)(unsafe.Add(a,_consts[259]))
ac=Fn15179(m,aT,c,g)
a=m.M
if ac==0{h=G
goto b
}
aU= *_i32(a,uint32(ac)+4)
h=aU
b:aV=Fn16174(m,base.B2i32(h!=0))
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn16145(m,l0,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn16142(m,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if c!=0{goto D
}
n:ad= *_i32(a,uint32(b)+12)
if ad==0{goto c
}
a1= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[a1].(func(*base.Module,int32))(m,ad)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto c
v:aq= *_i32(a,uint32(d)+100)
if aq!=0{goto x
}
goto w
y:az= *_i32(a,uint32(f)+24)
S=Fn15578(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(d)+100)
T=Fn15433(m,aB,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if T==0{c=S
g=0
goto e
}
aD= *_i32(a,uint32(T)+8)
c=S
g=aD
goto e
E:aM= *_i32(a,uint32(e)+56)
aN= *_i32(a,uint32(aM+n))
aO= *_i32(a,uint32(aN)+8)
B=aO
goto C
A:aH= *_i32(a,uint32(X)+12)
aI=Fn15581(m,aH,k)
a=m.M
if aI!=0{goto E
}
aJ= *_i32(a,uint32(e)+60)
A=aJ
goto B
D:aZ= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aZ].(func(*base.Module,int32))(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto n
goto n
}
func Fn37280(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,G,e,H,I,f,J,K,L,o,N,v,O,c,k,P int32
var Q,g,R,S,w,p,l,x,T,n,U,y,z,V,q,r int32
var s,t,A,W,B,j,X,h,C,D,u,Y,E,i,F,b int32
var Z,aa,ab,ac,ad int32
d=0
if l1!=2{goto g
}
e=Fn16153(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+8)
if I!=0{goto f
}
f=Fn16153(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(l0)+8)
if K!=0{goto h
}
if f==0{b=d
goto a
}
o= *_i32(a,uint32(f))
if o==0{b=d
goto a
}
if e==0{b=d
goto a
}
N= *_i32(a,uint32(f)+8)
if N==0{b=d
goto a
}
v= *_i32(a,uint32(e))
if v==0{b=d
goto a
}
O= *_i32(a,uint32(e)+8)
if O==0{b=d
goto a
}
if o<=0{b=d
goto a
}
c=v
k=d
i:P= *_i32(a,uint32(f))
if P<=k{i=c
goto c
}
Q= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(Q+k<<2))
if g==0{i=c
goto c
}
R= *_i32(a,uint32(g)+4)
if R!=18{goto j
}
if c<=0{i=c
goto c
}
w=0
p=w
l=c
x=w
k:T= *_i32(a,uint32(e)+8)
n= *_i32(a,uint32(T+p))
U= *_i32(a,uint32(n)+4)
if U!=18{h=l
goto e
}
y=1
if g==n{b=y
goto a
}
z= *_i32(a,uint32(g))
if z==0{h=l
goto e
}
V= *_i32(a,uint32(n))
if V!=z{h=l
goto e
}
q= *_i32(a,uint32(g)+12)
r= *_i32(a,uint32(n)+12)
if q==r{goto l
}
if q==0{goto m
}
if r==0{goto n
}
s=q
t=r
o:A=int32(*_u8(a,uint32(s)))
W=int32(*_u8(a,uint32(t)))
if A!=W{goto p
}
B=1
if A!=0{s=s+B
t=t+B
goto o
}
j=1
d:if j!=0{b=y
goto a
}
X= *_i32(a,uint32(e))
h=X
e:C=x+1
if C<h{p=p+4
l=h
x=C
goto k
}
i=h
c:F=k+1
if F!=o{c=i
k=F
goto i
}
b=0
a:Fn16157(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
Fn16157(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab=Fn16174(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
Fn16145(m,l0,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
f:return
g:Fn16139(m,l0,12)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if l0==0{goto f
}
*_i32(a,uint32(l0)+8)=12
return
b:return
h:Fn16157(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
return
q:D=c
u=S
r:Y= *_i32(a,uint32(u))
if g!=Y{goto s
}
b=1
goto a
j:if c<=0{i=c
goto c
}
S= *_i32(a,uint32(e)+8)
goto q
l:j=1
goto d
m:j=0
goto d
n:j=0
goto d
p:j=0
goto d
s:E=D-1
if E!=0{D=E
u=u+4
goto r
}
i=c
goto c
}
func Fn37704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,h,y,z,A,i,j,k,B,l,n,C,o,f int32
var D,E,F,G,d,p,e,b,c int32
var q,r,g,s,t,u int64
v=int32(*_u16(a,uint32(l0)+104))
if v!=14{goto c
}
w=int32(*_u8(a,uint32(l0)+4))
if w!=1{goto c
}
x= *_i32(a,uint32(l0)+124)
switch x{case 0:goto f
case 1:goto d
default:}
c: *_i32(a,uint32(l0)+32)=l1
s=4294967295
t= *_i64(a,uint32(l2))
if uint64(s)<=uint64(t){goto g
}
u=t
h:n=base.I32_wrap_i64(u)
*_i32(a,uint32(l0)+36)=n
C=int32(*_u8(a,uint32(l0)+12))
if C!=0{goto i
}
o=0
j:f=Fn37548(m,l0+16,o)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
E= *_i32(a,uint32(l0)+36)
*_i64(a,uint32(l2))=base.I64_extend_i32_u(n-E)
switch f{case 0,1:c=f
goto a
default:case 10:goto k
}
d= *_i32(a,uint32(l0))
switch f-3{case 0,6:e=31
b=d
goto b
default:p=d
case 2:goto l
case 5:goto m
}
n:e=20
b=p
b:if b!=0{goto o
}
p:c=2
a:return c
d:i=int32(*_u8(a,uint32(l0)+123))
q=9-base.I64_extend_i32_u(i)
r= *_i64(a,uint32(l2))
if uint64(q)<uint64(r){goto q
}
g=r
r:j=base.I32_wrap_i64(g)
k=j&255
if k!=0{goto s
}
t: *_i64(a,uint32(l2))=g&255
B=int32(*_u8(a,uint32(l0)+123))
l=B+j
*_u8(a,uint32(l0)+123)=uint8(l)
if l&255!=9{c=0
goto a
}
*_i32(a,uint32(l0)+124)=2
return 0
f: *_i32(a,uint32(l0)+36)=13
*_i32(a,uint32(l0)+106)=332809
*_i32(a,uint32(l0)+32)=l0+110
h=2
y=Fn37548(m,l0+16,0)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
if y!=0{c=h
goto a
}
A= *_i32(a,uint32(l0)+36)
if A!=0{c=h
goto a
}
*_i32(a,uint32(l0)+124)=1
goto d
e:return 0
q:g=q
goto r
s:base.MemoryCopy(m,l1,l0+i+106,k)
goto t
g:u=s
goto h
i:o=3
goto j
k:F= *_i32(a,uint32(l0)+20)
if F==0{c=3
goto a
}
G= *_i32(a,uint32(l0))
p=G
goto n
m:e=18
b=d
goto b
l:e=14
b=d
goto b
o: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=e
goto p
}
func Fn37931(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,ae,af,ag,u,b,v,E,F,o,G,H,d,I,w,J int32
var c,ah,e,K,ai,aj,ak,al,L,am,an,ao,p,N,g,O int32
var P,Q,R,h,S,ap,T,q,i,j,U,V,x,y,f,aq int32
var r,s,z,ar,as,t,W,X,at,Y,au,A,Z,B,C,aa int32
var k,av,l,ab,n,ac,D int32
_=an
ad= *_i32(a,uint32(l2)+68)
if 0<=ad{goto i
}
O=1
if O<l1{T=O
goto f
}
P= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(l2)+64)=P-1|P
g:if l1!=1{D=0
goto c
}
ap=0
*_u8(a,uint32(l0))=uint8(ap)
return l0
c:return D
f:q=l0
i=l1-1
j:j= *_i32(a,uint32(l2)+4)
U= *_i32(a,uint32(l2)+8)
if j==U{t=q
W=i
goto h
}
V=U-j
x=Fn37982(m,j,10,V)
a=m.M
if x!=0{goto k
}
y=V
l:if uint32(y)<uint32(i){goto m
}
f=i
n:if f!=0{goto o
}
p:aq= *_i32(a,uint32(l2)+4)
r=aq+f
*_i32(a,uint32(l2)+4)=r
s=q+f
if x!=0{k=s
goto b
}
z=i-f
if z==0{k=s
goto b
}
ar= *_i32(a,uint32(l2)+8)
if r==ar{t=s
W=z
goto h
}
*_i32(a,uint32(l2)+4)=r+1
as=int32(*_u8(a,uint32(r)))
A=s
Z=z
B=as
q: *_u8(a,uint32(A))=uint8(B)
C=A+1
if B&255==10{k=C
goto b
}
aa=Z-1
if aa!=0{q=C
i=aa
goto j
}
k=C
b:if l0==0{goto r
}
av=0
*_u8(a,uint32(k))=uint8(av)
l=l0
d:if T!=0{D=l
goto c
}
ab=l2+68
s:n= *_i32(a,uint32(ab))
if n!=n{goto t
}
ac=0
u: *_i32(a,uint32(ab))=ac
if n!=n{goto s
}
D=l
goto c
v:Q= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(l2)+64)=Q-1|Q
if g==0{goto g
}
R=l2+68
w:h= *_i32(a,uint32(R))
if h!=h{goto x
}
S=0
y: *_i32(a,uint32(R))=S
if h!=h{goto w
}
goto g
i:ae= *_i32(a,uint32(l2)+68)
af=28255056
ag= *(*int32)(unsafe.Add(a,_consts[260]))
if ag!=af{goto z
}
A:u= *(*int32)(unsafe.Add(a,_consts[261]))
if ae&-1073741825==u{g=0
goto e
}
b=l2+68
v= *_i32(a,uint32(b))
if v!=0{goto B
}
E=u
C: *_i32(a,uint32(b))=E
F=1
if v==0{g=F
goto e
}
o= *_i32(a,uint32(b))
G=u|1073741824
if o!=0{goto D
}
H=G
E: *_i32(a,uint32(b))=H
if o==0{g=F
goto e
}
d=o
F:if d&1073741824==0{goto G
}
c=d
H:ah=m.G0
e=ah-16
m.G0=e
K= -100
I:ai= *_i32(a,uint32(b))
if ai!=c{goto a
}
*_i32(a,uint32(e)+12)=0
aj= *_i32(a,uint32(b))
if aj!=c{goto a
}
*_i32(a,uint32(e)+12)=0
ak= *_i32(a,uint32(b))
if ak!=c{goto a
}
*_i32(a,uint32(e)+12)=0
al= *_i32(a,uint32(b))
if al!=c{goto a
}
*_i32(a,uint32(e)+12)=0
L=K+4
if L!=0{K=L
goto I
}
am= *_i32(a,uint32(b))
if am!=c{goto a
}
J:an=Fn38010(m,b,c,0)
a=m.M
ao= *_i32(a,uint32(b))
if ao==c{goto J
}
a:m.G0=e+16
K:p= *_i32(a,uint32(b))
if p!=0{goto L
}
N=G
M: *_i32(a,uint32(b))=N
if p!=0{d=p
goto F
}
g=1
e:if l1<2{goto v
}
T=base.B2i32(g==0)
goto f
z:Fn37797(m)
a=m.M
goto A
B:E=v
goto C
D:H=o
goto E
G:I=d|1073741824
w= *_i32(a,uint32(b))
if d==w{goto N
}
J=w
O: *_i32(a,uint32(b))=J
if d!=w{goto K
}
c=I
goto H
N:J=I
goto O
L:N=p
goto M
x:S=h
goto y
h:X=Fn37929(m,l2)
a=m.M
at=m.ExcPending
if at!=0{goto P
}
if 0<=X{A=t
Z=W
B=X
goto q
}
Y=0
if l0==t{l=Y
goto d
}
au=int32(*_u8(a,uint32(l2)))
if au&16==0{l=Y
goto d
}
k=t
goto b
k:y=x-j+1
goto l
m:f=y
goto n
o:base.MemoryCopy(m,q,j,f)
goto p
P:return 0
r:l=0
goto d
t:ac=n
goto u
}
func Fn38029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,j,d,b,h,e,k,l,n,o,f,p,q int32
var i int64
c=l1
if 33<=uint32(l2){goto b
}
if l2==0{goto a
}
*_u8(a,uint32(l0))=uint8(c)
g=l0+l2
*_u8(a,uint32(g-1))=uint8(c)
if uint32(l2)<3{goto a
}
*_u8(a,uint32(l0)+2)=uint8(c)
*_u8(a,uint32(l0)+1)=uint8(c)
*_u8(a,uint32(g-3))=uint8(c)
*_u8(a,uint32(g-2))=uint8(c)
if uint32(l2)<7{goto a
}
*_u8(a,uint32(l0)+3)=uint8(c)
*_u8(a,uint32(g-4))=uint8(c)
if uint32(l2)<9{goto a
}
j=(0-l0)&3
d=l0+j
b=c&255*16843009
*_i32(a,uint32(d))=b
h=(l2-j)&60
e=d+h
*_i32(a,uint32(e-4))=b
if uint32(h)<9{goto a
}
*_i32(a,uint32(d)+8)=b
*_i32(a,uint32(d)+4)=b
*_i32(a,uint32(e-8))=b
*_i32(a,uint32(e-12))=b
if uint32(h)<25{goto a
}
*_i32(a,uint32(d)+24)=b
*_i32(a,uint32(d)+20)=b
*_i32(a,uint32(d)+16)=b
*_i32(a,uint32(d)+12)=b
*_i32(a,uint32(e-16))=b
*_i32(a,uint32(e-20))=b
k=24
*_i32(a,uint32(e-k))=b
*_i32(a,uint32(e-28))=b
l=d&4|k
n=h-l
if uint32(n)<32{goto a
}
i=base.I64_extend_i32_u(b)*4294967297
o=n
f=l+d
c: *_i64(a,uint32(f))=i
*_i64(a,uint32(f+24))=i
*_i64(a,uint32(f+16))=i
*_i64(a,uint32(f+8))=i
p=32
q=o-p
if 31<uint32(q){o=q
f=f+p
goto c
}
a:return l0
b:if l2==0{goto a
}
base.MemoryFill(m,l0,c,l2)
return l0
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
