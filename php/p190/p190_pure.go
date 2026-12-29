//go:build !arm64 && !amd64

package p190
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p189"
"math"
"unsafe"
)
func Fn459(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,aj,ak,e,b,al,am,an,ao,ap,aq,ar,as,y,at,au int32
var av,aw,ax,ay,az,L,z,c,aA,aB,aC,aD,aE,A,aF,N int32
var B,O,C,j,k,D,aG,aH,P,Q,R,t,u,aI,aJ,aK int32
var l,aL,n,aM,S,aN,f,E,T,F,U,G,V,o,W,aO int32
var g,H,X,I,Y,J,Z,p,aP,aQ,K,aR,aS,aT,aU,v int32
var aV,aa,ab,ac,h,q,aW,ad,aX,aY,w,aZ,ae,af,ag,i int32
var r,a0,ah,a1,a2,d,a3,a4,a5,a6,x,a7,s int32
var a8,a9 int64
_,_,_,_,_=ar,at,av,ax,az
ai=m.G0
aj=m.G4
if ai-aj<65536{goto i
}
ak=m.G0
e=ak-16
m.G0=e
b= -1
al=Fn11225(m,l0,0,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{s=b
goto c
}
an=Fn11218(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=60{s=b
goto c
}
ap=Fn11225(m,l0,0,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{s=b
goto c
}
ar=28160004
as= *(*int32)(unsafe.Add(a,_consts[0]))
y=0
*(*int32)(unsafe.Add(a,_consts[0]))=y
at=28159992
au= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=y
av=28160008
aw= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=y
ax=28160012
ay= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=0
az=28160000
L= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=1
z=0
c=Fn15738(m,201,z,l0,z,z,2144)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=as
*(*int32)(unsafe.Add(a,_consts[1]))=au
*(*int32)(unsafe.Add(a,_consts[2]))=aw
*(*int32)(unsafe.Add(a,_consts[3]))=ay
*(*int32)(unsafe.Add(a,_consts[4]))=L
if L==0{goto j
}
k:if c==0{s=b
goto c
}
l:aB=Fn15694(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=1{x=b
goto f
}
aD=Fn15721(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=1{goto l
}
A=Fn15723(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if A==0{x=b
goto f
}
N=8835570
B=0
O=int32(*_u8(a,uint32(A)))
if O==B{t=N
u=B
goto g
}
C=A+1
j=N
k=O
m:D=int32(*_u8(a,uint32(j)))
if D==0{goto n
}
if k==D{goto h
}
aG=Fn37838(m,k)
a=m.M
aH=Fn37838(m,D)
a=m.M
if aG==aH{goto h
}
t=j
u=k
g:aI=Fn37838(m,u)
a=m.M
aJ=int32(*_u8(a,uint32(t)))
aK=Fn37838(m,aJ)
a=m.M
if aI-aK!=0{x=b
goto f
}
l=Fn15718(m,c,8826803)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
n=Fn15718(m,c,8504552)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if l==0{d=b
goto b
}
if n==0{d=b
goto b
}
S=0
aN=int32(*_u8(a,uint32(l)))
if 9<uint32((aN-48)&255){o=S
goto d
}
f=l+1
o:E=int32(*_u8(a,uint32(f)))
if E==0{goto p
}
if uint32((E-48)&255)<10{f=f+1
goto o
}
if 25<uint32((E&223-65)&255){o=S
goto d
}
p: *_i32(a,uint32(e+12))=f
T=int32(*_u8(a,uint32(f)))
if T==0{o=1
goto d
}
F=f+1
U=T
q:G=base.B2i32(uint32((U&223-65)&255)<26)
if G==0{o=G
goto d
}
V=int32(*_u8(a,uint32(F)))
if V!=0{F=F+1
U=V
goto q
}
o=G
d:if o==0{d=b
goto b
}
W=0
aO=int32(*_u8(a,uint32(n)))
if 9<uint32((aO-48)&255){p=W
goto e
}
g=n+1
r:H=int32(*_u8(a,uint32(g)))
if H==0{goto s
}
if uint32((H-48)&255)<10{g=g+1
goto r
}
if 25<uint32((H&223-65)&255){p=W
goto e
}
s: *_i32(a,uint32(e+8))=g
X=int32(*_u8(a,uint32(g)))
if X==0{p=1
goto e
}
I=g+1
Y=X
t:J=base.B2i32(uint32((Y&223-65)&255)<26)
if J==0{p=J
goto e
}
Z=int32(*_u8(a,uint32(I)))
if Z!=0{I=I+1
Y=Z
goto t
}
p=J
e:if p==0{d=b
goto b
}
if l1==0{goto u
}
aP=Fn11470(m,1,24)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1))=aP
K=0
a8=Fn37979(m,l,K,10)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l1))
*_u32(a,uint32(aS))=uint32(a8)
a9=Fn37979(m,n,0,10)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l1))
*_u32(a,uint32(aU)+4)=uint32(a9)
v= *_i32(a,uint32(e)+12)
aV=int32(*_u8(a,uint32(v)))
if aV!=0{goto v
}
w:w= *_i32(a,uint32(e)+8)
aZ=int32(*_u8(a,uint32(w)))
if aZ==0{d=K
goto b
}
if w==0{goto x
}
ae=Fn37997(m,w)
a=m.M
af=0
if af<ae{goto y
}
ag=af
z:i=ag
A:r=Fn11462(m,(i+28)&-8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(r)+16)=i
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
ah=r+20
if i!=0{goto B
}
C:a1=0
*_u8(a,uint32(i+ah))=uint8(a1)
a2= *_i32(a,uint32(l1))
*_i32(a,uint32(a2)+12)=r
d=K
b:a3= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a3].(func(*base.Module,int32))(m,l)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a5].(func(*base.Module,int32))(m,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
x=d
f:Fn15716(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
s=x
c:m.G0=e+16
return s
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j: *(*int32)(unsafe.Add(a,_consts[6]))=1
goto k
D:t=Q
u=B
goto g
n:t=j
u=k
goto g
h:P=1
Q=j+P
R=int32(*_u8(a,uint32(C)))
if R!=0{C=C+P
j=Q
k=R
goto m
}
goto D
u:d=0
goto b
v:if v==0{goto E
}
aa=Fn37997(m,v)
a=m.M
ab=0
if ab<aa{goto F
}
ac=ab
G:h=ac
H:q=Fn11462(m,(h+28)&-8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(q)+16)=h
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
ad=q+20
if h!=0{goto I
}
J:aX=0
*_u8(a,uint32(h+ad))=uint8(aX)
aY= *_i32(a,uint32(l1))
*_i32(a,uint32(aY)+8)=q
goto w
E:h=0
goto H
F:ac=aa
goto G
I:base.MemoryCopy(m,ad,v,h)
goto J
x:i=0
goto A
y:ag=ae
goto z
B:base.MemoryCopy(m,ah,w,i)
goto C
}
func Fn553(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,b,H,I,J,K,h,L,s,N,l,O,c,P,e int32
var Q,R,S,T,U,V,W,n,X,Y,o,Z,aa,ab,t,p int32
var f,ac,u,v,i,j,w,ad,ae,q,af,ag,x,ah,ai,aj int32
var y,ak,z,al,A,B,am,d,C,an,k,ao,ap,D,aq,r int32
var ar,as,E,at,g,au,av int32
F=0
G=m.G0
b=G-48
m.G0=b
*_u8(a,uint32(b)+47)=uint8(F)
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+47
*_i32(a,uint32(b)+12)=b+28
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
I=Fn11538(m,H,9136232,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto d
}
K= *_i32(a,uint32(b)+36)
h=Fn590(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{goto f
}
l=Fn18082(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+24)=l
c=Fn11462(m,(l+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=Fn17984(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if e==0{goto b
}
R=Fn17990(m,e,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto b
}
T= *_i32(a,uint32(b)+40)
U= *_i32(a,uint32(b)+32)
V=Fn17992(m,e,T,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
n=c+20
X=Fn17993(m,e,n,b+24)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto b
}
o= *_i32(a,uint32(b)+24)
Z=int32(*_u8(a,uint32(b)+47))
if Z==1{goto g
}
p=o<<1
f=Fn11462(m,(p+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(f)+16)=p
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
u=f+20
v= *_i32(a,uint32(b)+24)
if v!=0{goto h
}
i:ah=0
*_u8(a,uint32(p+u))=uint8(ah)
ai=int32(*_u8(a,uint32(c)+4))
if ai&64!=0{goto e
}
aj= *_i32(a,uint32(c))
y=aj-1
*_i32(a,uint32(c))=y
if y!=0{goto e
}
Fn11415(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e: *_i32(a,uint32(l1))=f
g=262
c: *_i32(a,uint32(l1)+8)=g
Fn17985(m,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn592(m,h)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:m.G0=b+48
return
a:return
f:s=0
Fn10898(m,s,2,8775899,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
b:z=Fn17917(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if z!=0{goto j
}
k:r=2
ar=int32(*_u8(a,uint32(c)+4))
if ar&64!=0{g=r
goto c
}
as= *_i32(a,uint32(c))
E=as-1
*_i32(a,uint32(c))=E
if E!=0{g=r
goto c
}
Fn11415(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g=r
goto c
g: *_i32(a,uint32(c)+16)=o
*_i32(a,uint32(l1))=c
aa=0
*_u8(a,uint32(n+o))=uint8(aa)
ab=int32(*_u8(a,uint32(c)+4))
if ab&64!=0{goto l
}
t=262
m:g=t
goto c
l:t=6
goto m
h:i=u
j=n
w=v
n:ad=int32(*_u8(a,uint32(j)))
ae=int32(*_u8(a,uint32(int32(uint32(ad)>>4))+uint32(_consts[7])))
*_u8(a,uint32(i))=uint8(ae)
q=1
af=int32(*_u8(a,uint32(j)))
ag=int32(*_u8(a,uint32(af&15)+uint32(_consts[7])))
*_u8(a,uint32(i+q))=uint8(ag)
x=w-q
if x!=0{i=i+2
j=j+q
w=x
goto n
}
goto i
j:A= *(*int32)(unsafe.Add(a,_consts[8]))
if A==0{goto o
}
d=A
p:C=z
q:an= *_i32(a,uint32(d)+64)
k=base.I32_rem_s(an+1,int32(16))
*_i32(a,uint32(d)+64)=k
ao= *_i32(a,uint32(d)+68)
if ao==k{goto r
}
s: *_i32(a,uint32(d+k<<2))=C
D=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D!=0{C=D
goto q
}
goto k
o:B=Fn11492(m,1,72)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[8]))=B
d=B
goto p
r:ap=base.I32_rem_s(base.I32_extend8_s(k+1),int32(16))
*_i32(a,uint32(d)+68)=ap
goto s
}
func Fn681(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,l,n,o,p,c,q,d,r,e,s,f,t,g int32
var h,u,v,w,x,y,z,i int32
if 26<uint32(l1){goto b
}
if l2==0{return 4
}
b:if l0==0{goto c
}
j= *_i32(a,uint32(l0)+56)
if j!=1346589253{goto d
}
b= *_i32(a,uint32(l0)+72)
if b&1==0{goto e
}
switch l1{case 0:goto f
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
case 18:goto x
case 19:goto y
case 20:goto z
case 21:goto A
case 22:goto B
case 23:goto C
case 24:goto D
case 25:goto E
case 26:goto F
default:i= -34
}
G:return i
c:return-51
d:return-31
e:return-32
a:i=0
goto G
B:z= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l2))=z
goto a
z:y=int32(*_u16(a,uint32(l0)+98))
*_i32(a,uint32(l2))=y
goto a
y: *_i32(a,uint32(l2))=l0+112
goto a
w:x=int32(*_u16(a,uint32(l0)+110))
*_i32(a,uint32(l2))=x
goto a
x:w=int32(*_u16(a,uint32(l0)+108))
*_i32(a,uint32(l2))=w
goto a
v:v=int32(*_u16(a,uint32(l0)+102))
*_i32(a,uint32(l2))=v
goto a
u:u=int32(*_u16(a,uint32(l0)+100))
*_i32(a,uint32(l2))=u
goto a
t:h= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l2))=h
if h!= -1{goto a
}
return-55
s: *_i32(a,uint32(l2))=int32(uint32(b)>>13)&1
goto a
q:if b&128!=0{goto H
}
g=0
I: *_i32(a,uint32(l2))=g
goto a
r: *_i32(a,uint32(l2))=int32(uint32(b)>>7)&1
goto a
p: *_i32(a,uint32(l2))=0
goto a
o: *_i32(a,uint32(l2))=int32(uint32(b)>>10)&1
goto a
E:f= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l2))=f
if f!= -1{goto a
}
return-55
n: *_i32(a,uint32(l2))=int32(uint32(b)>>11)&1
goto a
C: *_i32(a,uint32(l2))=int32(uint32(b)>>22)&1
goto a
D:s=int32(*_u16(a,uint32(l0)+104))
*_i32(a,uint32(l2))=s<<3+88
goto a
m: *_i32(a,uint32(l2))=(l0+20)&(b<<25>>31)
goto a
k:if b&16!=0{goto J
}
e=0
K: *_i32(a,uint32(l2))=e
goto a
l:if b&16!=0{goto L
}
d=int32(uint32(b)>>8)&2
M: *_i32(a,uint32(l2))=d
goto a
F:q= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l2))=q
goto a
A:c= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l2))=c
if c!= -1{goto a
}
return-55
j:p=int32(*_u16(a,uint32(l0)+104))
*_i32(a,uint32(l2))=p
goto a
i:o=int32(*_u16(a,uint32(l0)+96))
*_i32(a,uint32(l2))=o
goto a
h:n=int32(*_u16(a,uint32(l0)+106))
*_i32(a,uint32(l2))=n
goto a
g:l= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l2))=l
goto a
f:k= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l2))=k
goto a
L:d=1
goto M
J:r= *_i32(a,uint32(l0)+88)
e=r
goto K
H:t= *_i32(a,uint32(l0)+92)
g=t
goto I
}
func Fn1084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,b,x,y,k,l,c,aa,z,ab,s,n,t,u,ac,ad int32
var A,ae,af,ag,ah,ai,B,C,D,i,aj,ak,v,al,am,an int32
var ao,ap,E,F,aq,ar,as,at,G,H,au,I,av,aw,d,ax int32
var o,J,ay,az,aA,p,K,w,L,N,aB,e,f,aC,O,P int32
var j,aD,aE,aF,aG,Q,R,S,T,U,aH,V,aI,aJ,g,aK int32
var q,W,aL,aM,X,aN,aO,aP,Y,Z,h int32
_=an
r=0
b= *_i32(a,uint32(l1)+8)
if b==r{goto g
}
x= *_i32(a,uint32(l2))
if x==0{goto h
}
y=x
k=r
l=1
i:c=Fn11122(m,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z= *_i32(a,uint32(c)+16)
if z==0{e=k
f=l
goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[9]))
if ab!=0{e=k
f=l
goto c
}
s=z
n=0
t=k
u=l
j:ac=int32(*_u8(a,uint32(b)+66))
switch ac{case 0:goto k
case 1:B=s
goto d
default:}
e=s+t
f=u
c:Fn11124(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
O= *_i32(a,uint32(l2))
if O!=0{y=O
k=e
l=f
goto i
}
P=e
j=f
l:if l5&2==0{h=j
goto b
}
aD=int32(*_u8(a,uint32(b)+66))
if aD!=1{h=j
goto b
}
aE= *(*int32)(unsafe.Add(a,_consts[9]))
if aE!=0{h=j
goto b
}
aF=Fn15064(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Q= *_i32(a,uint32(b)+20)
R= *_i32(a,uint32(b)+60)
if uint32(R)<=uint32(Q){h=j
goto b
}
S=R
T=Q
U=aF
m:aH= *_i32(a,uint32(b)+52)
V=S-T
aI=Fn11472(m,aH,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=Fn11121(m,l0,aI,V,1,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
q= *_i32(a,uint32(l3)+4)
if g!=q{goto n
}
o:aL= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=aL
aM= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=aM
X=2
aN= *(*int32)(unsafe.Add(a,_consts[9]))
if U|aN!=0{h=X
goto b
}
aO=Fn15064(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Y= *_i32(a,uint32(b)+20)
Z= *_i32(a,uint32(b)+60)
if uint32(Y)<uint32(Z){S=Z
T=Y
U=aO
goto m
}
h=X
b:if l4!=0{goto p
}
q:return h
g:return 0
h:P=r
j=1
goto l
a:return 0
r:e=w
f=p
goto c
d:C=B-n
D= *_i32(a,uint32(b)+56)
if uint32(C)<uint32(D){goto s
}
i=D
t:if i!=0{goto u
}
v: *_i32(a,uint32(b)+4)=i
v=Fn15064(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=base.B2i32(v!=4)
if am==0{goto w
}
if v==0{goto e
}
F=0
Fn10898(m,F,8,9061326,F)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn11124(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
x:ah=1
*_u8(a,uint32(b)+66)=uint8(ah)
ai= *_i32(a,uint32(c)+16)
B=ai
goto d
k:ad=int32(*_u8(a,uint32(b)+65))
A=1
ae=Fn15062(m,b,int32(uint32(ad)>>(uint(A)%32))&A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto x
}
Fn11124(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
s:i=C
goto t
u:aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,aj,ak+n,i)
goto v
e:as= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
at= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b))=at
G= *_i32(a,uint32(b)+60)
H= *_i32(a,uint32(b)+20)
if uint32(H)<uint32(G){goto y
}
if v!=4{p=u
goto f
}
Fn11124(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 2
w:an=Fn15065(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(b)+65))
if ap&1!=0{goto z
}
E=2
A: *_u8(a,uint32(b)+66)=uint8(E)
goto e
z:E=0
goto A
f:K=i-as
w=K+t
L=K+n
N= *_i32(a,uint32(c)+16)
if uint32(N)<=uint32(L){e=w
f=p
goto c
}
aB= *(*int32)(unsafe.Add(a,_consts[9]))
if aB==0{s=N
n=L
t=w
u=p
goto j
}
goto r
y:au= *_i32(a,uint32(b)+52)
I=G-H
av=Fn11472(m,au,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=Fn11121(m,l0,av,I,1,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
o= *_i32(a,uint32(l3)+4)
if d!=o{goto B
}
C:ay= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=ay
az= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=az
p=2
goto f
B: *_i32(a,uint32(d))=0
*_i32(a,uint32(d)+4)=o
if o!=0{goto D
}
J=l3
E: *_i32(a,uint32(J))=d
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(l3)+4)=d
goto C
D:J=o
goto E
n: *_i32(a,uint32(g))=0
*_i32(a,uint32(g)+4)=q
if q!=0{goto F
}
W=l3
G: *_i32(a,uint32(W))=g
*_i32(a,uint32(g)+8)=l3
*_i32(a,uint32(l3)+4)=g
goto o
F:W=q
goto G
p: *_i32(a,uint32(l4))=P
goto q
}
func Fn2136(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,y,b,z,A,B,C,l,D,E,f,g,F,c,n,o int32
var G,p,q,j,r,s,t,h,u,H,I,J,K,L,N,O int32
var v,P,w,Q,R,S,k,i,x,T int32
var d,U,V,W,X,Y,Z,aa,ab,ac,ad int64
e=0
d=0
y=m.G0
b=y-176
m.G0=b
*_i64(a,uint32(b)+168)=d
*_i64(a,uint32(b)+160)=d
*_i64(a,uint32(b)+152)=d
*_i64(a,uint32(b)+144)=d
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+128)=d
*_i32(a,uint32(b)+120)=e
*_i64(a,uint32(b)+112)=d
*_i64(a,uint32(b)+104)=d
*_i32(a,uint32(b)+100)=e
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+128
*_i32(a,uint32(b)+84)=b+104
*_i32(a,uint32(b)+88)=b+100
A=Fn11538(m,z,8391127,b+80)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A!= -1{goto e
}
f:m.G0=b+176
return
b:return
e:C= *_i32(a,uint32(l0)+16)
l=8
D= *_i32(a,uint32(C-l))
U= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+32)=U
V= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=V
W= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+48)=W
X= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+56)=X
Y= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+64)=Y
Z= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+72)=Z
aa= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+8)=aa
ab= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+16)=ab
E= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+24)=E
f=b+32
g= *_i32(a,uint32(b)+100)
F=m.G0
c=F-48
m.G0=c
if g!=0{goto g
}
p=e
q=e
j=1
h: *_i32(a,uint32(c)+40)=j
r= *_i32(a,uint32(D))
s= *_i32(a,uint32(r)+8)
if s!=0{goto i
}
k=j
i=p
x=q
j: *_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=i
if k&65280==0{goto c
}
T= *_i32(a,uint32(i))
*_i32(a,uint32(i))=T+1
c:m.G0=c+48
goto f
g:n= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+36)=n
o= *_i32(a,uint32(g))
*_i32(a,uint32(c)+32)=o
G= *_i32(a,uint32(g)+8)
p=o
q=n
j=G
goto h
i:t= *_i32(a,uint32(r))
h=t
k:u=h+8
H=int32(*_u8(a,uint32(u)))
if H==0{goto a
}
I= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+8)=I
ac= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c))=ac
J= *_i32(a,uint32(u))
ad= *_i64(a,uint32(h))
*_i32(a,uint32(f)+36)=2
*_i32(a,uint32(c)+24)=J
*_i32(a,uint32(f)+28)=c
*_i32(a,uint32(f)+24)=c+32
*_i64(a,uint32(c)+16)=ad
K=Fn12021(m,f,b+l)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K!= -1{goto l
}
d: *_i32(a,uint32(l1)+8)=1
goto c
m:Q= *_i32(a,uint32(c)+36)
R= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+40)
k=S
i=R
x=Q
goto j
a:w=h+32
if uint32(w)<uint32(t+s<<5){h=w
goto k
}
goto m
n:O=int32(*_u8(a,uint32(c)+41))
if O==0{goto a
}
v= *_i32(a,uint32(c)+32)
P= *_i32(a,uint32(v))
*_i32(a,uint32(v))=P-1
goto a
l:N=int32(*_u8(a,uint32(c)+40))
if N!=0{goto n
}
goto d
goto d
}
func Fn2214(m*base.Module,l0 int32){a:=m.M
var j,k,W,l,X,n,Y,o,Z,p,aa,q,ab,r,ac,s int32
var ad,t,ae,u,af,v,ag,w,ah,x,ai,y,aj,z,ak,A int32
var d,B,C,al,D,am,an,e,E,F,ao,f,b,ap,c,G int32
var H,I,aq,ar,J,g,K,as,L,at,N,au,O,av,P,Q int32
var h,R,S,aw,T,ax,ay,i,U,V,az int32
j=0
k= *_i32(a,uint32(l0)+4)
if k!=0{goto e
}
f:l= *_i32(a,uint32(l0)+96)
if l!=0{goto g
}
h:n= *_i32(a,uint32(l0)+104)
if n!=0{goto i
}
j:o= *_i32(a,uint32(l0)+132)
if o!=0{goto k
}
l:p= *_i32(a,uint32(l0)+136)
if p!=0{goto m
}
n:q= *_i32(a,uint32(l0)+140)
if q!=0{goto o
}
p:r= *_i32(a,uint32(l0)+172)
if r!=0{goto q
}
r:s= *_i32(a,uint32(l0)+108)
if s!=0{goto s
}
t:t= *_i32(a,uint32(l0)+112)
if t!=0{goto u
}
v:u= *_i32(a,uint32(l0)+116)
if u!=0{goto w
}
x:v= *_i32(a,uint32(l0)+120)
if v!=0{goto y
}
z:w= *_i32(a,uint32(l0)+124)
if w!=0{goto A
}
B:x= *_i32(a,uint32(l0)+128)
if x!=0{goto C
}
D:y= *_i32(a,uint32(l0)+36)
if y!=0{goto E
}
F:z= *_i32(a,uint32(l0)+40)
if z!=0{goto G
}
H:A= *_i32(a,uint32(l0)+144)
if 0<A{goto I
}
J:F= *_i32(a,uint32(l0)+148)
if F!=0{goto K
}
L:f=j
M:b=l0+180+f*12
ap= *_i32(a,uint32(b))
if 0<ap{goto N
}
O:O= *_i32(a,uint32(b)+8)
if O!=0{goto P
}
Q:P=f+1
if P!=14{f=P
goto M
}
Q= *_i32(a,uint32(l0)+368)
if 0<Q{goto R
}
S:V= *_i32(a,uint32(l0)+376)
if V!=0{goto T
}
b:base.MemoryFill(m,l0,int32(0),int32(384))
return
e:Fn11415(m,k)
a=m.M
W=m.ExcPending
if W==0{goto f
}
a:return
g:Fn11415(m,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto h
i:Fn11415(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
k:Fn11415(m,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto l
m:Fn11415(m,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto n
o:Fn11415(m,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto p
q:Fn11415(m,r)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto r
s:Fn11415(m,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto t
u:Fn11415(m,t)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto v
w:Fn11415(m,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto x
y:Fn11415(m,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto z
A:Fn11415(m,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto B
C:Fn11415(m,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto D
E:Fn11415(m,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto F
G:Fn11415(m,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto H
I:d=0
B=A
C=j
U:al= *_i32(a,uint32(l0)+148)
D= *_i32(a,uint32(al+d))
if D!=0{goto V
}
e=B
W:E=C+1
if E<e{d=d+12
B=e
C=E
goto U
}
goto J
V:Fn11415(m,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+144)
e=an
goto W
K:Fn11415(m,F)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto L
N:c=16
G=0
X:H= *_i32(a,uint32(b)+8)
I= *_i32(a,uint32(H+c-4))
if I!=0{goto Y
}
J=H
Z:g=J+c
K=int32(*_u16(a,uint32(g-14)))
if 12<uint32(K){goto c
}
if int32(1)<<(uint(K)%32)&7992==0{goto c
}
as= *_i32(a,uint32(g-12))
if uint32(as)<2{goto d
}
c:L= *_i32(a,uint32(g))
if L==0{goto d
}
Fn11415(m,L)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:N=G+1
au= *_i32(a,uint32(b))
if N<au{c=c+24
G=N
goto X
}
goto O
Y:Fn11415(m,I)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+8)
J=ar
goto Z
P:Fn11415(m,O)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto Q
R:h=8
R=Q
S=0
aa:aw= *_i32(a,uint32(l0)+376)
T= *_i32(a,uint32(aw+h))
if T!=0{goto ab
}
i=R
ac:U=S+1
if U<i{h=h+12
R=i
S=U
goto aa
}
goto S
ab:Fn11415(m,T)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+368)
i=ay
goto ac
T:Fn11415(m,V)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
goto b
}
func Fn2439(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_=k
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
a=e-544
m.G0=a
Fn9005(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+276))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+272))=8467861
Fn9007(m,2,a+272)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+260))=9529653
*(*int32)(unsafe.Add(b,uint32(a)+256))=8743724
Fn9007(m,2,a+256)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+244))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+240))=8467451
Fn9007(m,2,a+240)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+228))=8914838
*(*int32)(unsafe.Add(b,uint32(a)+224))=8966750
Fn9007(m,2,a+224)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+208))=2
*(*int64)(unsafe.Add(b,uint32(a)+212))=15
k=Fn11088(m,a+288,256,9095149,a+208)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+192))=8743442
*(*int32)(unsafe.Add(b,uint32(a)+196))=a+288
Fn9007(m,2,a+192)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+176))=8467564
*(*int32)(unsafe.Add(b,uint32(a)+180))=9066992
Fn9007(m,2,a+176)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+164))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+160))=8467432
Fn9007(m,2,a+160)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+148))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+144))=8467822
Fn9007(m,2,a+144)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+132))=9140472
*(*int32)(unsafe.Add(b,uint32(a)+128))=8743685
Fn9007(m,2,a+128)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+116))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+112))=8467810
Fn9007(m,2,a+112)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+100))=9368330
*(*int32)(unsafe.Add(b,uint32(a)+96))=8743670
Fn9007(m,2,a+96)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+80))=8467656
Fn9007(m,2,a+80)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+68))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+64))=8467707
Fn9007(m,2,a- -64)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+52))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+48))=8467643
Fn9007(m,2,a+48)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+36))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+32))=8467657
Fn9007(m,2,a+32)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8467848
Fn9007(m,2,a+16)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8467581
Fn9007(m,2,a)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn9008(m)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11006(m,l0)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
m.G0=a+544
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn2500(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,t,H,e,I,f,d,J,K,g,L,u,N,l int32
var n,v,w,x,h,y,i,z,O,o,P,Q,R,p,S,T int32
var U,A,V,q,W,X,Y,B,Z,aa,c,ab,C,D,ac,ad int32
var E,ae,af int32
var ag,ah,j,ai,aj,r,ak,al,am,an,k,ao,ap,s,aq,ar int64
var as,at int64
F=m.G0
b=F-48
m.G0=b
G= *_i32(a,uint32(l0)+28)
if G!=3{goto i
}
f=l0+48
d= *(*int32)(unsafe.Add(a,_consts[10]))
J=int32(*_u8(a,uint32(l0)+56))
if J==8{goto j
}
o=d
k:if o==0{goto l
}
Q= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,Q+20,0,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+48
return
i:t=3
Fn11502(m,t,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
e:p=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==4{goto m
}
T=Fn11526(m,p,b+40,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto g
}
A=0
Fn11503(m,9,2,A,A,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
j:if d==0{goto e
}
K= *_i32(a,uint32(f))
g= *_i32(a,uint32(K)+16)
if g==d{goto e
}
L=int32(*_u8(a,uint32(d)+16))
if L&1!=0{goto n
}
x=g
o:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==d)
if h==d{i=y
goto f
}
if h!=0{x=h
goto o
}
i=y
f:z=i
p:if z!=0{goto e
}
O= *(*int32)(unsafe.Add(a,_consts[10]))
o=O
goto k
n:u= *_i32(a,uint32(g)+312)
if u==0{goto q
}
N= *_i32(a,uint32(g)+328)
l=N
n=u-1
r:v= *_i32(a,uint32(l))
w=base.B2i32(v==d)
if v==d{i=w
goto f
}
if n!=0{l=l+4
n=n-1
goto r
}
i=w
goto f
q:z=0
goto p
l:Fn11503(m,9,1,0,18,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
g:q=l0+80
W=int32(*_u8(a,uint32(l0)+88))
if W==4{goto s
}
X=Fn11526(m,q,b+32,3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto h
}
B=0
Fn11503(m,9,3,B,B,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
m:ag= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=ag
goto g
h:aa= *_i32(a,uint32(f))
c= *_i32(a,uint32(aa-8))
ab= *_i32(a,uint32(c)+uint32(_consts[11]))
if ab!=0{goto t
}
k= *_i64(a,uint32(b)+32)
E= *_i32(a,uint32(c))
if E==0{goto c
}
ao=int64(*_i32(a,uint32(c)+uint32(_consts[12])))
if k<ao{goto c
}
ap=int64(*_i32(a,uint32(c)+uint32(_consts[13])))
if ap<k{goto c
}
s= *_i64(a,uint32(b)+40)
aq=int64(*_i32(a,uint32(c)+uint32(_consts[14])))
if s<aq{goto c
}
ar=int64(*_i32(a,uint32(c)+uint32(_consts[15])))
if ar<s{goto c
}
ae= *_i32(a,uint32(E+base.I32_wrap_i64(k)<<2))
as=int64(*_u8(a,uint32(ae+base.I32_wrap_i64(s))))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=as
goto b
s:ah= *_i64(a,uint32(q))
*_i64(a,uint32(b)+32)=ah
goto h
t:j= *_i64(a,uint32(b)+32)
C= *_i32(a,uint32(c)+uint32(_consts[16]))
if C==0{goto d
}
ai=int64(*_i32(a,uint32(c)+uint32(_consts[12])))
if j<ai{goto d
}
aj=int64(*_i32(a,uint32(c)+uint32(_consts[13])))
if aj<j{goto d
}
r= *_i64(a,uint32(b)+40)
ak=int64(*_i32(a,uint32(c)+uint32(_consts[14])))
if r<ak{goto d
}
al=int64(*_i32(a,uint32(c)+uint32(_consts[15])))
if!(al<r){D=2
ac= *_i32(a,uint32(C+base.I32_wrap_i64(j)<<(uint(D)%32)))
am=int64(*_i32(a,uint32(ac+base.I32_wrap_i64(r)<<(uint(D)%32))))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=am
goto b
}
d:an= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+16)=an
*_i64(a,uint32(b)+24)=j
Fn10898(m,0,8,8599599,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:at= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b))=at
*_i64(a,uint32(b)+8)=k
Fn10898(m,0,8,8599599,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3257(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,P,b,t,u,Q,h,R,S,v,w,T,i,j,U,x int32
var V,W,y,z,A,B,C,D,E,X,Y,F,k,l,Z,G int32
var aa,n,ab,ac,ad,ae,af,o,p,g,c,e,q,d,ag,H int32
var ah,ai,r,I,s,J,K,L,aj,ak,al,am int32
var N,an,O,ao int64
f=0
P=m.G0
b=P-16
m.G0=b
*_i64(a,uint32(b)+8)=1
*_i32(a,uint32(b)+4)=f
t= *_i32(a,uint32(l0)+28)
if uint32(t-3)<=4294967293{goto g
}
h=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==6{goto h
}
v=1
w=Fn11520(m,h,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if w!=0{i=w
goto c
}
y=h
z=v
A=4
i:B=9
C=y
D=A
E=z
j:Fn11503(m,B,E,0,D,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+16
return
d:F= *_i32(a,uint32(i)+16)
if F==0{goto k
}
k=i+20
l=Fn35802(m,0,k,base.I64_extend_i32_u(F),b+4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
G= *_i32(a,uint32(b)+4)
if 0<G{goto l
}
*_i32(a,uint32(b)+4)=0
n=Fn3266(m,b+4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+4)
if 0<ac{goto m
}
Fn34895(m,n,l,b+4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn13254(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ae
o=0
p=o
g=o
c=o
e=k
q=k
n:d=Fn34897(m,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ao= *_i64(a,uint32(b)+8)
if base.I64_extend_i32_s(g)==ao-1{goto o
}
r=g+1
I=e
s=q
J=c
p:if d!= -1{p=d
g=r
c=J
e=I
q=s
goto n
}
K=r
L=s
q:if K==0{goto e
}
if c==p{goto e
}
Fn11572(m,l1,L,p-c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:Fn35801(m,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
r:Fn32794(m,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:if 18446744072635809792<uint64(O-1073741824){goto d
}
*_i32(a,uint32(b))=1073741823
Fn11511(m,2,9098334,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
s:an= *_i64(a,uint32(b)+8)
O=an
goto f
g:u=1
Fn11502(m,u,2)
a=m.M
Q=m.ExcPending
if Q==0{B=u
C=f
D=f
E=f
goto j
}
a:return
c:if t==1{goto d
}
j=l0- -64
U=int32(*_u8(a,uint32(l0)+72))
if U==4{goto t
}
x=2
V=Fn11526(m,j,b+8,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto s
}
y=j
z=x
A=0
goto i
h:S= *_i32(a,uint32(h))
i=S
goto c
t:N= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=N
O=N
goto f
k: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
l: *(*int32)(unsafe.Add(a,_consts[17]))=G
Fn3097(m,0,8451031)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m: *_i32(a,uint32(l1)+8)=2
goto b
u:Fn35801(m,l)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto r
o:if d== -1{K=g
L=q
goto q
}
H=d-c
Fn11572(m,l1,e,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[9]))
if ai!=0{goto u
}
r=0
I=H+e
s=d+e-c
J=d
goto p
}
func Fn3324(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,K,c,L,N,O,P,Q,R,S,b,T,U,s,V,d int32
var t,u,v,w,x,g,W,h,i,X,Y,y,j,Z,z,e int32
var A,k,l,n,o,aa,ab,ac,ad,ae,af,p,ag,ah,B,C int32
var ai,aj,ak,al,am,an,ao,ap,q,D,f,aq,ar,as,E,F int32
var G,H,at,au,av,I,aw int32
var J int64
_,_=ag,au
r=0
K=m.G0
c=K-48
m.G0=c
Fn3096(m,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+28)
if N!=0{goto h
}
P= *(*int32)(unsafe.Add(a,_consts[18]))
if P==2{goto c
}
Q=Fn35370(m,28249804)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto c
}
S=m.G0
b=S-16
m.G0=b
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=25895776
Fn34355(m,b+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[19]))
s=0
V= *_i32(a,uint32(b)+12)
if V<=s{goto i
}
d=s
j: *(*int32)(unsafe.Add(a,_consts[20]))=d
if d!=0{goto k
}
Z= *(*int32)(unsafe.Add(a,_consts[21]))
z=Z
l:if z==0{goto m
}
e= *(*int32)(unsafe.Add(a,_consts[20]))
if e<=0{goto d
}
A=36
k=e*A-A
l=e<<2-4
n=e+1
n:o=0
aa= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=25895776
Fn34355(m,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+12)
if 0<ac{p=o
goto e
}
ad= *(*int32)(unsafe.Add(a,_consts[19]))
if ad<n-2{p=o
goto e
}
ae= *(*int32)(unsafe.Add(a,_consts[22]))
af= *_i32(a,uint32(ae+l))
p=af
e:ag=Fn34390(m,k+aa,p,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
B=1
C=n-B
if uint32(B)<uint32(C){k=k-36
l=l-4
n=C
goto n
}
d:Fn34999(m,9,22320)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
m.G0=b+16
Fn35371(m,28249804)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:ak= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(c+44))=ak
al= *(*int32)(unsafe.Add(a,_consts[21]))
am= *_i32(a,uint32(c)+44)
an=Fn13257(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=an
ap= *_i32(a,uint32(c)+44)
if ap<=0{goto b
}
q=al
D=0
o:f=Fn34402(m,c+8,q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=int32(*_u8(a,uint32(f)+4))
switch ar{case 0:G=9844351
goto f
case 1:goto p
case 2:goto q
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:m.G0=c+48
return
h:Fn11501(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
i:d=U
goto j
k:t= -1
J=base.I64_extend_i32_u(d)*36
u=base.I32_wrap_i64(J)
v=u+4
if uint32(v)<uint32(u){goto r
}
w=v
s:if base.I32_wrap_i64(int64(uint64(J)>>32))!=0{goto t
}
x=w
u:g=Fn34278(m,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if g!=0{goto v
}
j=r
w: *(*int32)(unsafe.Add(a,_consts[21]))=j
z=j
goto l
r:w=t
goto s
t:x=t
goto u
v: *_i32(a,uint32(g))=d
h=g+4
i=h
x:X=Fn34399(m,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y=36
if X+y!=h+d*36{i=i+y
goto x
}
j=h
goto w
m: *(*int32)(unsafe.Add(a,_consts[20]))=0
goto d
g:Fn11571(m,l1,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn34397(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
I=D+1
aw= *_i32(a,uint32(c)+44)
if I<aw{q=q+36
D=I
goto o
}
goto b
f:H=G
goto g
p:G=f+19
goto f
q:as= *_i32(a,uint32(f)+28)
E= *_i32(a,uint32(as)+4)
if E!=0{goto y
}
F=9844351
z:H=F
goto g
y:F=E
goto z
}
func Fn3558(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,b,w,W,X,x,g,c,Y,Z,aa,y,z,h,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,i,A,j,B,ak,al,C,D,am int32
var k,an,l,E,F,n,ao,ap,aq,d,e,ar,G,as,H,f int32
var I,at,J,K,o,p,au,av,aw,q,L,r,N,ax,ay,O int32
var P,az,s,aA,Q,t,R,u,aB,aC,aD,aE,S,aF,aG,aH int32
var T,v,aI,U,aJ,aK,aL,aM,aN,aO,aP int32
var aQ int64
_=aL
V=m.G0
b=V-16
m.G0=b
w= *_i32(a,uint32(l1)+12)
if w==0{goto h
}
W= *_i32(a,uint32(w)+88)
X=int32(*_i8(a,uint32(int32(uint32(W)>>28))+uint32(_consts[23])))
x=X
i:switch x-1{case 0:goto j
case 1,7:goto k
case 2,3,4,5,8,9,10,11,12:goto l
case 6:goto m
case 13:goto n
default:}
g= *_i32(a,uint32(l1)+12)
c=l1+4
if c!=0{goto o
}
p:h=0
c:ab= *_i32(a,uint32(l1)+4)
*(*int32)(unsafe.Add(a,_consts[17]))=ab
ac= *_i32(a,uint32(l1)+4)
if 0<ac{goto q
}
ae= *_i32(a,uint32(b)+12)
af=Fn3090(m,h,ae,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[17]))=ah
ai= *_i32(a,uint32(c))
if ai<=0{goto r
}
Fn3104(m,l1,9370580)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
b:m.G0=b+16
return
r: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=af
goto b
l:base.Wasm_trap_unreachable()
for{}
k:aK= *(*int32)(unsafe.Add(a,_consts[24]))
aL=Fn11547(m,l0,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l1)+12)
aO= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+12)=0
*_i32(a,uint32(aO-8))=aN
Fn3105(m,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
n:q= *_i32(a,uint32(l1)+12)
L=b+12
r=l1+4
N=0
if r!=0{goto s
}
t:u=0
d:aB= *_i32(a,uint32(l1)+4)
*(*int32)(unsafe.Add(a,_consts[17]))=aB
aC= *_i32(a,uint32(l1)+4)
if 0<aC{goto u
}
aE= *_i32(a,uint32(b)+12)
S=Fn13257(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=S
Fn13263(m,S)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+12)
if aH<=0{goto b
}
T=0
v=u
v:aQ=int64(*_i32(a,uint32(v)))
Fn11565(m,l0,aQ)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
U=T+1
aJ= *_i32(a,uint32(b)+12)
if U<aJ{T=U
v=v+4
goto v
}
goto b
m:H= *_i32(a,uint32(l1)+12)
f=l1+4
I= -1
if f==0{o=I
goto e
}
at= *_i32(a,uint32(f))
if 0<at{o=I
goto e
}
if H==0{goto w
}
J= *_i32(a,uint32(H)+88)
if J&-268435456!=1879048192{goto x
}
K=4
o=J<<(uint(K)%32)>>(uint(K)%32)
e:p=o
f:au= *_i32(a,uint32(l1)+4)
*(*int32)(unsafe.Add(a,_consts[17]))=au
av= *_i32(a,uint32(l1)+4)
if 0<av{goto y
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(p)
goto b
j:i= *_i32(a,uint32(l1)+12)
A=b+12
j=l1+4
B=0
if j!=0{goto z
}
A:n=0
g:ao= *_i32(a,uint32(l1)+4)
*(*int32)(unsafe.Add(a,_consts[17]))=ao
ap= *_i32(a,uint32(l1)+4)
if 0<ap{goto B
}
d= *_i32(a,uint32(b)+12)
e=Fn11462(m,(d+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
G=e+20
if d!=0{goto C
}
D: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=e
as=0
*_u8(a,uint32(d+G))=uint8(as)
goto b
h:x= -1
goto i
o:Y= *_i32(a,uint32(c))
if 0<Y{h=0
goto c
}
if g!=0{goto E
}
z=1
F: *_i32(a,uint32(c))=z
goto p
E:Z= *_i32(a,uint32(g)+4)
aa= *_i32(a,uint32(g)+88)
y=Fn35694(m,Z+20,aa,b+12)
a=m.M
if y!=0{h=y
goto c
}
z=17
goto F
q:Fn3104(m,l1,8883587)
a=m.M
ad=m.ExcPending
if ad==0{*_i32(a,uint32(l0)+8)=2
goto b
}
a:return
z:ak= *_i32(a,uint32(j))
if 0<ak{n=B
goto g
}
if i!=0{goto G
}
F=1
H: *_i32(a,uint32(j))=F
goto A
G:al= *_i32(a,uint32(i)+4)
C= *_i32(a,uint32(i)+88)
if C&-268435456==268435456{goto I
}
l=0
E=B
J:if A!=0{goto K
}
L:if l!=0{n=l
goto g
}
F=17
goto H
I:D=C&268435455
if D!=0{goto M
}
k=26272376
N:an= *_i32(a,uint32(k))
l=k+4
E=an
goto J
M:am= *_i32(a,uint32(al+20)+4)
k=am+D<<2
goto N
K: *_i32(a,uint32(A))=E
goto L
B:Fn3104(m,l1,8880950)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
goto b
C:base.MemoryCopy(m,G,n,d)
goto D
w: *_i32(a,uint32(f))=1
p= -1
goto f
x: *_i32(a,uint32(f))=17
p= -1
goto f
y:Fn3104(m,l1,8882056)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
goto b
s:ax= *_i32(a,uint32(r))
if 0<ax{u=N
goto d
}
if q!=0{goto O
}
R=1
P: *_i32(a,uint32(r))=R
goto t
O:ay= *_i32(a,uint32(q)+4)
O= *_i32(a,uint32(q)+88)
if O&-268435456== -536870912{goto Q
}
Q=0
t=N
R:if L!=0{goto S
}
T:if t!=0{u=t
goto d
}
R=17
goto P
Q:P=O&268435455
if P!=0{goto U
}
s=26272376
V:aA= *_i32(a,uint32(s))
Q=aA
t=s+4
goto R
U:az= *_i32(a,uint32(ay+20)+4)
s=az+P<<2
goto V
S: *_i32(a,uint32(L))=Q
goto T
u:Fn3104(m,l1,8881940)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
goto b
}
func Fn3587(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,K,c,L,s,t,N,n,O,u,P,Q,o,R,v,S int32
var T,w,x,y,z,A,B,U,j,d,b,f,g,C,D,V int32
var E,p,F,W,q,G,H,r,X,I,e,k,h,i,Y,J int32
var Z,aa int32
var ab,ac int64
l=0
K=m.G0
c=K-16
m.G0=c
Fn3096(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i64(a,uint32(c))=1
s= *_i32(a,uint32(l0)+28)
if uint32(s-3)<=4294967293{goto f
}
n=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==4{goto g
}
u=1
P=Fn11526(m,n,c+8,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{w=n
x=u
goto h
}
i:if s==1{goto d
}
o=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==4{goto j
}
v=2
S=Fn11526(m,o,c,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto d
}
w=o
x=v
h:y=9
z=w
A=x
k:B=0
Fn11503(m,y,A,B,B,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:m.G0=c+16
return
a:return
d:j= *_i32(a,uint32(c))
d=0
b= *_i32(a,uint32(c)+8)
if b<d{e=d
goto b
}
if uint32(b)<76{f=3
g=0
goto c
}
if uint32(b)<4096{e=d
goto b
}
if uint32(b)<4123{goto l
}
if uint32(b)<8192{e=d
goto b
}
if b==8192{goto m
}
if uint32(b)<12288{e=d
goto b
}
if b==12288{goto n
}
if uint32(b)<16384{e=d
goto b
}
if uint32(b)<16398{goto o
}
if b&2147483646!=28672{e=d
goto b
}
f=251
g= -28672
c:C=0
if j<C{k=C
goto p
}
D= *_i32(a,uint32((b+g)<<3+f<<2)+uint32(_consts[25]))
V=int32(*_i8(a,uint32(D)+uint32(_consts[26])))
if V<=j{e=d
goto b
}
E=D+25958449
if j!=0{goto q
}
r=E
r:X=int32(*_u8(a,uint32(r)))
if X!=0{goto s
}
I=0
t:e=I
b:k=e
p:if k!=0{goto u
}
*(*int32)(unsafe.Add(a,_consts[17]))=1
Fn3097(m,0,8936886)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
f:t=1
Fn11502(m,t,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
y=t
z=l
A=l
goto k
g:ab= *_i64(a,uint32(n))
*_i64(a,uint32(c)+8)=ab
goto i
j:ac= *_i64(a,uint32(o))
*_i64(a,uint32(c))=ac
goto d
l:f=157
g= -4096
goto c
m:f=213
g= -8192
goto c
n:f=217
g= -12288
goto c
o:f=221
g= -16384
goto c
q:p=E
F=j+1
v:W=Fn37997(m,p)
a=m.M
q=1
G=W+p+q
H=F-q
if uint32(q)<uint32(H){p=G
F=H
goto v
}
r=G
goto r
s:I=r
goto t
u:h=Fn37997(m,k)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
J=i+20
if h!=0{goto w
}
x: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
Z=0
*_u8(a,uint32(h+J))=uint8(Z)
goto e
w:base.MemoryCopy(m,J,k,h)
goto x
}
func Fn4181(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,r,s,t,u,v,g,w,x,y,z,A,h,B int32
var C,D,i,E,F,c,G,H,I,J,j,K,L,N,O,P int32
var Q,k,R,S,T,l,U,V,d,W,X,Y,n,Z,aa,ab int32
var b,ac int32
var e,f int64
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
r=int32(*_u8(a,uint32(l1)))
switch r{case 0:goto d
default:case 9,10,12,13,32:goto e
case 34:goto f
case 39:goto g
case 62:goto h
}
i: *_i32(a,uint32(l0))=3109
n= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=Z|4
aa= *_i32(a,uint32(l0)+44)
Fn3912(m,aa,l1,26)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b=l1
b:ac=m.G0
m.G0=ac+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:J=int32(*_u8(a,uint32(l0)+128))
if J!=1{goto i
}
j= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(j)+44)
*_i32(a,uint32(j)+44)=K|4
L= *_i32(a,uint32(l0)+44)
N= *_i32(a,uint32(l0)+80)
Fn3912(m,L,N,14)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(l0)+120))
if P&16==0{goto j
}
k:k= *_i32(a,uint32(l0)+32)
R=int32(*_u8(a,uint32(k)+44))
if R&1!=0{goto l
}
l=k
m:U= *_i32(a,uint32(l0)+12)
V= *_i32(a,uint32(l0)+8)
d=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,l0,l,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto n
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
Y= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=Y
b=l2
goto b
h: *_i32(a,uint32(l0))=3087
g= *_i32(a,uint32(l0)+32)
w= *_i32(a,uint32(g)+44)
*_i32(a,uint32(g)+44)=w|4
x= *_i32(a,uint32(l0)+44)
Fn3912(m,x,l1,23)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l0)+120))
if z&16==0{goto o
}
p:h= *_i32(a,uint32(l0)+32)
B=int32(*_u8(a,uint32(h)+44))
if B&1!=0{goto q
}
i=h
r:E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
c=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto s
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
I= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=I
b=l1+1
goto b
g:u= *_i32(a,uint32(l0)+44)
Fn3912(m,u,l1,29)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0))=3112
b=l1+1
goto b
f:s= *_i32(a,uint32(l0)+44)
Fn3912(m,s,l1,29)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0))=3111
b=l1+1
goto b
e: *_i32(a,uint32(l0))=3110
b=l1+1
goto b
a:return 0
o:Fn4163(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto p
q:Fn4164(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+32)
i=D
goto r
s:H= *_i32(a,uint32(l0)+124)
if H==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
j:Fn4163(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto k
l:Fn4164(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+32)
l=T
goto m
n:X= *_i32(a,uint32(l0)+124)
if X==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn5041(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,b,j,A,B,C,k,D,E,F,d,f,G,H int32
var I,J,K,L,N,c,g,O,P,Q,R,l,S,T,U,V int32
var W,n,o,X,Y,Z,aa,ab,ac,p,h,i,q,ad,ae,af int32
var ag,ah,r,s,ai,aj,ak,al,am,t,an,ao,ap,aq,ar,u int32
var as,at,au,av,aw,ax,e,ay,v,az,aA,aB,aC,aD,w,aE int32
var aF,aG,aH,aI,aJ int32
_,_=U,aB
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
b=z-640
m.G0=b
j=0
*_i32(a,uint32(b)+632)=j
A= *_i32(a,uint32(l0)+28)
B=int32(*_u8(a,uint32(l0)+24))
C= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+52)=C
*_i32(a,uint32(b)+48)=b+636
*_i32(a,uint32(b)+56)=b+632
*_i32(a,uint32(b)+60)=b+628
if B==8{goto e
}
k=j
f:D=Fn11539(m,A,k,8603560,b+48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
F= *_i32(a,uint32(b)+636)
d= *_i32(a,uint32(F))
f= *_i32(a,uint32(d-8))
if f==0{goto g
}
J= *_i32(a,uint32(f)+8)
if uint32(J)<=1{goto h
}
c= *_i32(a,uint32(f))
g= *_i32(a,uint32(c))
if g==0{goto i
}
R= *_i32(a,uint32(c)+8)
if R!=0{goto j
}
l= *_i32(a,uint32(g))
S= *_i32(a,uint32(l)+864)
T= *_i32(a,uint32(S)+140)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,l,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+8)=1
W= *_i32(a,uint32(c))
n=W
k:o= *_i32(a,uint32(n))
X= *_i32(a,uint32(b)+632)
Y= *_i32(a,uint32(b)+628)
Z= *_i32(a,uint32(o)+864)
aa= *_i32(a,uint32(Z)+12)
ab=m.T0[aa].(func(*base.Module,int32,int32,int32)int32)(m,o,X,Y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto l
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+640
return
d:base.Wasm_trap_unreachable()
for{}
e:k=l0+16
goto f
a:return
g:G= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b))=H
Fn13876(m,0,9048228,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
h:K= *_i32(a,uint32(d)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b)+16)=L
Fn13876(m,0,9022407,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
i:O= *_i32(a,uint32(d)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b)+32)=P
Fn13876(m,0,9022407,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
j:n=g
goto k
l:p= *_i32(a,uint32(c))
h= *_i32(a,uint32(p))
i= *_i32(a,uint32(h)+136)
base.MemoryCopy(m,b+68,i,int32(560))
q=0
*_i32(a,uint32(i)+532)=q
*_i64(a,uint32(i)+524)=0
ad=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if ad&1==q{e=p
goto c
}
ae= *_i32(a,uint32(h)+864)
af= *_i32(a,uint32(ae)+68)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
r= *_i32(a,uint32(c))
if ag==0{e=r
goto c
}
s= *_i32(a,uint32(r))
ai= *_i32(a,uint32(s)+864)
aj= *_i32(a,uint32(ai)+76)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,s)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(c))
t= *_i32(a,uint32(am))
an= *_i32(a,uint32(t)+864)
ao= *_i32(a,uint32(an)+68)
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(c))
u= *_i32(a,uint32(ar))
as= *_i32(a,uint32(u)+864)
at= *_i32(a,uint32(as)+72)
au=m.T0[at].(func(*base.Module,int32)int32)(m,u)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn5089(m,ak,ap,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c))
e=ax
c:ay= *_i32(a,uint32(c)+8)
if ay!=0{goto m
}
w=e
n:aE= *_i32(a,uint32(w))
aF= *_i32(a,uint32(aE)+136)
Fn13518(m,aF+524)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(c))
aI= *_i32(a,uint32(aH))
aJ= *_i32(a,uint32(aI)+136)
base.MemoryCopy(m,aJ,b+68,int32(560))
*_i32(a,uint32(l1)+8)=2
goto b
m:v= *_i32(a,uint32(e))
az= *_i32(a,uint32(v)+864)
aA= *_i32(a,uint32(az)+140)
aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,v,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(c)+8)=0
aD= *_i32(a,uint32(c))
w=aD
goto n
}
func Fn5250(m*base.Module){a:=m.M
var t,S,T,U,u,V,W,b,X,e,Y,v,Z,aa,h,ab int32
var d,w,f,ac,x,c,ad,i,y,z,j,k,l,n,A,B int32
var C,D,E,F,G,H,I,o,J,K,p,g,ae,af,L,q int32
var N,O,ag,ah,ai,aj,P,r,ak,s,al,am,Q,R,an,ao int32
var ap int32
var aq,ar,as,at,au int64
_,_,_=X,ai,ao
t=0
S=m.G0
T=m.G4
if S-T<65536{goto c
}
U=m.G0
m.G0=U-32
u= *(*int32)(unsafe.Add(a,_consts[29]))
if u!=0{goto d
}
e:W=m.G0
b=W-112
m.G0=b
X=27989984
e= *(*int32)(unsafe.Add(a,_consts[30]))
aq= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=aq
*(*int32)(unsafe.Add(a,_consts[30]))=b+8
ar= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+16)=ar
as= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+24)=as
at= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+32)=at
au= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+40)=au
Y= *_i32(a,uint32(b)+12)
v= *(*int32)(unsafe.Add(a,_consts[31]))
Z=m.T0[v].(func(*base.Module)int32)(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h=Y*(Z+4)
if 17<=uint32(h){goto f
}
d=b+48
g:w= *(*int32)(unsafe.Add(a,_consts[30]))
f= *_i32(a,uint32(w)+4)
ac= *_i32(a,uint32(w))
x= *_i32(a,uint32(ac))
c=m.T0[v].(func(*base.Module)int32)(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if f<=0{goto b
}
i=f<<2
if f==1{goto h
}
y=1
z=c<<(uint(y)%32)
j=i
k=0
l=x
n=c+i
A=t
i:B=d+k
C=j+d
*_i32(a,uint32(B))=C
D=0
E=base.B2i32(c==D)
if E==D{goto j
}
k:F=d+n
*_i32(a,uint32(B+4))=F
G=c+l
if E==0{goto l
}
m:H=j+z
I=c+G
o=A+2
if f&2147483646!=o{j=H
k=k+8
l=I
n=n+z
A=o
goto i
}
if f&y==0{goto b
}
J=I
K=o
p=H+d
n: *_i32(a,uint32(d+K<<2))=p
if c==0{goto b
}
base.MemoryCopy(m,p,J,c)
b:g= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(g))=d
ae= *_i32(a,uint32(g)+4)
if 0<ae{goto o
}
s=g
p:if 17<=uint32(h){goto q
}
Q=s
r:R=0
*_i32(a,uint32(Q))=R
*(*int32)(unsafe.Add(a,_consts[32]))=R
an= *(*int32)(unsafe.Add(a,_consts[33]))
ao=Fn14042(m,an)
a=m.M
m.G0=b+112
ap=m.G0
m.G0=ap+32
return
c:base.Wasm_trap_unreachable()
for{}
d:m.T0[u].(func(*base.Module))(m)
a=m.M
V=m.ExcPending
if V==0{goto e
}
a:return
f:ab=Fn38022(m,h)
a=m.M
d=ab
goto g
h:J=x
K=t
p=i+d
goto n
j:base.MemoryCopy(m,C,l,c)
goto k
l:base.MemoryCopy(m,F,G,c)
goto m
o:af= *(*int32)(unsafe.Add(a,_consts[34]))
L=0
q=L
N=g
O=L
s:ag= *_i32(a,uint32(N))
ah= *_i32(a,uint32(ag+q))
ai=m.T0[af].(func(*base.Module,int32)int32)(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
P=O+1
r= *(*int32)(unsafe.Add(a,_consts[30]))
ak= *_i32(a,uint32(r)+4)
if P<ak{q=q+4
N=r
O=P
goto s
}
s=r
goto p
q:al= *_i32(a,uint32(s))
Fn38023(m,al)
a=m.M
am= *(*int32)(unsafe.Add(a,_consts[30]))
Q=am
goto r
}
func Fn5440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,g,d,h,r,s,i,j,t,u,v,E,w,F,G,H int32
var I,J,K,L,N,b,k,l,f,n,O,P,o,Q,x,R int32
var S,T,U,y,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,p int32
var ag,ah,ai,z,aj,ak,al,am,an,ao,ap,A,aq,ar,B,as int32
var at,au,av,aw,ax,ay,az,aA,c,q,aB,aC,aD,aE,aF,C int32
var aG,aH,aI,aJ,D,aK,aL,aM,aN,aO int32
_=aK
e= *_i32(a,uint32(l0)+4)
if l1==0{goto h
}
g=l1+8
d= *_i32(a,uint32(l1)+4)
h=d+12
if d!=0{goto i
}
r=h
s=g
j:j=r
t=0
u=s
v=1
k:E= *_i32(a,uint32(e))
w= *_i32(a,uint32(E))
F= *_i32(a,uint32(w)+864)
G= *_i32(a,uint32(F)+68)
H=m.T0[G].(func(*base.Module,int32)int32)(m,w)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(j)+8)=H
b=j
k=t
l=v
f=u
l: *_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
n= *_i32(a,uint32(b)+12)
if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+8)
if o!=0{goto o
}
ax=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(f)+4)=uint16(ax)
ay= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(f))=ay
return
p:J= *_i32(a,uint32(i)+4)
K= *_i32(a,uint32(J)+108)
L=m.T0[K].(func(*base.Module,int32)int32)(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d)+20)=L
b=h
k=d
l=0
f=g
goto l
i:i= *_i32(a,uint32(d)+28)
if i!=0{goto p
}
j=h
t=d
u=g
v=0
goto k
h:r=e+8
s=l0+32
goto j
a:return
m:O=int32(*_u8(a,uint32(l0)+16))
if O&1!=0{goto q
}
Fn11415(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r: *_i32(a,uint32(b)+12)=0
goto n
q:Fn38023(m,n)
a=m.M
goto r
d:aK=Fn37985(m,f,D)
a=m.M
aL= *_i32(a,uint32(l0))
if aL==0{goto s
}
e:return
f:aF= *_i32(a,uint32(e))
C= *_i32(a,uint32(aF))
aG= *_i32(a,uint32(C)+864)
aH= *_i32(a,uint32(aG)+76)
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,C)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
D=aI
goto d
c:q= *_i32(a,uint32(k)+28)
if q==0{goto f
}
aB= *_i32(a,uint32(q)+4)
aC= *_i32(a,uint32(aB)+116)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,q)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
D=aD
goto d
b: *_i32(a,uint32(b)+12)=c
if l!=0{goto f
}
goto c
t:az=Fn11471(m,9553348)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=az
goto b
o:if o!=2057{goto u
}
ab=int32(*_u8(a,uint32(l0)+16))
if ab&1!=0{goto v
}
ae=Fn11471(m,8786316)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=ae
goto b
w:if l!=0{goto g
}
p= *_i32(a,uint32(k)+28)
if p==0{goto g
}
ag=int32(*_u8(a,uint32(l0)+16))
ah= *_i32(a,uint32(p)+4)
ai= *_i32(a,uint32(ah)+112)
z=m.T0[ai].(func(*base.Module,int32)int32)(m,p)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ag&1!=0{goto x
}
am=Fn11471(m,z)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+12)=am
goto c
u:if o!=2014{goto w
}
Q= *_i32(a,uint32(e))
x= *_i32(a,uint32(Q))
R= *_i32(a,uint32(x)+864)
S= *_i32(a,uint32(R)+36)
T=m.T0[S].(func(*base.Module,int32)int32)(m,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
y=int32(*_u8(a,uint32(l0)+16))
if T!=0{goto y
}
if y&1!=0{goto z
}
Z=Fn11471(m,9471240)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
y:if y&1==0{goto t
}
V=Fn11493(m,9553348)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=V
goto b
z:X=Fn11493(m,9471240)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=X
goto b
v:ac=Fn11493(m,8786316)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=ac
goto b
g:ao=int32(*_u8(a,uint32(l0)+16))
ap= *_i32(a,uint32(e))
A= *_i32(a,uint32(ap))
aq= *_i32(a,uint32(A)+864)
ar= *_i32(a,uint32(aq)+72)
B=m.T0[ar].(func(*base.Module,int32)int32)(m,A)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ao&1!=0{goto A
}
av=Fn11471(m,B)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=av
goto b
x:ak=Fn11493(m,z)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+12)=ak
goto c
A:at=Fn11493(m,B)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=at
goto b
s:aM= *_i32(a,uint32(b)+8)
aN= *_i32(a,uint32(b)+12)
Fn5340(m,aM,aN,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto e
goto e
}
func Fn5477(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,h,A,j,k,B,l,C,n,o,c int32
var D,E,F,G,p,H,I,J,q,e,K,r,L,N,O,P int32
var Q,s,R,g,d,S,T,t,U,f,V,W,X,Y,u,Z int32
var aa,ab,ac,ad,i,ae,af,ag int32
var ah int64
_=Z
v=m.G0
b=v-80
m.G0=b
*_i32(a,uint32(b)+52)=9137603
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+48
*_i32(a,uint32(b)+24)=b+52
*_i32(a,uint32(b)+20)=b+56
*_i32(a,uint32(b)+16)=b+60
x=Fn11538(m,w,8527515,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z= *_i32(a,uint32(b)+60)
h=Fn37980(m,z,b+44,10)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h!=0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[37]))
if base.B2i32(j!=68)&base.B2i32(j!=28)!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+80
return
a:return
c:k= *_i32(a,uint32(b)+52)
B=Fn37992(m,k,8437052)
a=m.M
l=B+k
C=int32(*_u8(a,uint32(l)))
if C!=0{goto f
}
n=0
g:o= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(o-8))
D= *_i32(a,uint32(c)+60)
if D==0{goto h
}
if n!=0{goto i
}
p=262144
j:H=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(c)+36)=uint16(H)
I= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(c)+32)=I
J= *_i32(a,uint32(c)+88)
if J!=0{goto k
}
l:P= *_i32(a,uint32(c)+4)
Q= *_i32(a,uint32(P))
s=Fn36687(m,Q,h,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 0<=s{goto m
}
i=0
Fn5482(m,c,i,7,i,i,9124182,1198)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
n:af=Fn37990(m,c+32,9432357)
a=m.M
if af!=0{goto o
}
d: *_i32(a,uint32(l1)+8)=2
goto b
f:n=l
goto g
h:E= *_i32(a,uint32(o)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b))=F+20
Fn13876(m,0,9022203,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:p=393216
goto j
k:q=0
*_i32(a,uint32(c)+88)=q
e= *_i32(a,uint32(c)+92)
K= *_i32(a,uint32(e))
r=K-1
*_i32(a,uint32(e))=r
if r==q{goto p
}
N= *_i32(a,uint32(e)+4)
if N&-1008!=0{goto e
}
Fn13207(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e: *_i32(a,uint32(c)+92)=0
goto l
p:Fn13596(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
m:g= *_i32(a,uint32(l0)+16)
d=Fn11470(m,1,32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(g-8))
t= *_i32(a,uint32(T)+4)
*_i32(a,uint32(d)+8)=776
*_i32(a,uint32(d))=g
*_i32(a,uint32(d)+24)=h
*_i32(a,uint32(d)+20)=s
U= *_i32(a,uint32(t))
*_i32(a,uint32(d)+16)=U
f=Fn11205(m,23285520,d,0,9140525)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if f==0{goto q
}
X= *_i32(a,uint32(g))
*_i32(a,uint32(g))=X+1
Y= *_i32(a,uint32(t)+36)
u= *_i32(a,uint32(f)+104)
ah= *_i64(a,uint32(u)+8)
*_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=u
Z=Fn13297(m,Y,ah,b- -64)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(f)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ab
ac=int32(*_u16(a,uint32(f)+80))
ad=ac|16
*_u16(a,uint32(f)+80)=uint16(ad)
goto b
q:Fn11415(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto n
o:Fn5343(m,c,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
goto d
}
func Fn5672(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,t,W,f,X,g,c,Y,Z,h,aa,u,ab,k,l,v int32
var w,x,i,y,j,z,ac,n,ad,ae,af,o,ag,ah,A,ai int32
var aj,B,p,ak,al,C,am,an,D,ao,b,E,ap,q,aq,ar int32
var e,as,at,F,au,G,H,I,J,av,aw,K,ax,L,ay,az int32
var aA,aB,N,aC,O,aD,aE,aF,aG,r,aH,P,aI,d,Q,R int32
var S,T,aJ,aK,aL,U,aM,s int32
V= *_i32(a,uint32(l0)+28)
if V!=3{goto l
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[38]))
Y=int32(*_u8(a,uint32(l0)+56))
if Y==8{goto m
}
n=c
n:if n==0{goto o
}
ae= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,ae+20,0,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
l:t=3
Fn11502(m,t,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
X=m.ExcPending
if X==0{return
}
a:return
b:o=l0- -64
ag=int32(*_u8(a,uint32(l0)+72))
if ag==6{goto p
}
A=Fn11520(m,o,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if A!=0{B=A
goto e
}
Fn11503(m,9,2,0,4,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
m:if c==0{goto b
}
Z= *_i32(a,uint32(g))
h= *_i32(a,uint32(Z)+16)
if h==c{goto b
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto q
}
x=h
r:i= *_i32(a,uint32(x)+8)
y=base.B2i32(i==c)
if i==c{j=y
goto c
}
if i!=0{x=i
goto r
}
j=y
c:z=j
s:if z!=0{goto b
}
ac= *(*int32)(unsafe.Add(a,_consts[38]))
n=ac
goto n
q:u= *_i32(a,uint32(h)+312)
if u==0{goto t
}
ab= *_i32(a,uint32(h)+328)
k=ab
l=u-1
u:v= *_i32(a,uint32(k))
w=base.B2i32(v==c)
if v==c{j=w
goto c
}
if l!=0{k=k+4
l=l-1
goto u
}
j=w
goto c
t:z=0
goto s
o:Fn11503(m,9,1,0,18,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
e:p=l0+80
ak=int32(*_u8(a,uint32(l0)+88))
if ak==6{goto v
}
C=Fn11520(m,p,3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if C!=0{D=C
goto f
}
Fn11503(m,9,3,0,4,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return
p:ah= *_i32(a,uint32(o))
B=ah
goto e
f:ao= *_i32(a,uint32(g))
b= *_i32(a,uint32(ao-16))
if b==0{goto w
}
q=0
if b==q{e=q
goto g
}
aq= *_i32(a,uint32(b)+256)
if aq==1{e=q
goto g
}
ar=int32(*_u8(a,uint32(b)+275))
e=ar
g:if e!=0{goto h
}
as=Fn36676(m,b,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!= -1{goto h
}
F=0
Fn10898(m,F,8,8971395,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
v:al= *_i32(a,uint32(p))
D=al
goto f
w:E=0
Fn13876(m,E,9048978,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
h:G=20
H=B+G
I=D+G
J=Fn36648(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if J!=0{goto x
}
y:L=0
ay=Fn36642(m,b,H,I,L,L)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto z
}
if e==0{goto d
}
aF=Fn36678(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
s=aF
i:switch s+1{case 0:goto A
case 1:goto B
default:}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
return
x:Fn36628(m,J)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K=0
Fn10898(m,K,8,9293986,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto y
d:r=Fn36678(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
switch r+1{case 0:goto C
case 1:goto j
default:}
P=10000
aI=m.G0
d=aI-16
m.G0=d
*_i32(a,uint32(d)+12)=0
Q=1000000
R=base.I32_div_u_s(P,Q)
*_i64(a,uint32(d))=base.I64_extend_i32_u(R)
*_i32(a,uint32(d)+8)=(P-R*Q)*1000
S=Fn37735(m,d)
a=m.M
if S!=0{goto D
}
E:m.G0=d+16
goto d
z:if e!=0{goto F
}
aA=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if aA&2==0{goto k
}
if b==0{goto G
}
aB= *_i32(a,uint32(b)+256)
N=aB
H:if N==0{goto k
}
Fn36614(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k:O=0
aD=Fn36642(m,b,H,I,O,O)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto d
}
*_i32(a,uint32(l1)+8)=2
return
F: *_i32(a,uint32(l1)+8)=2
return
G:N=1
goto H
j:aK=Fn36676(m,b,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{s=r
goto i
}
U=0
Fn10898(m,U,8,8971465,U)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
s=r
goto i
C:T=0
Fn10898(m,T,8,8671022,T)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto j
D: *(*int32)(unsafe.Add(a,_consts[37]))=S
goto E
A: *_i32(a,uint32(l1)+8)=2
return
B: *_i32(a,uint32(l1)+8)=3
return
}
func Fn5774(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,y,b,z,A,B,k,C,D,e,h,E,F,G,f,l int32
var H,I,J,K,n,i,j,o,L,N,O,P,Q,c,R,p int32
var q,S,r,d,s,T,U,t,V,W,X,Y,Z,aa,ab,ac int32
var ad,u,ae,v,af,ag,w,ah,x,ai,aj,ak,al,am int32
_,_,_,_,_,_,_,_=F,H,J,P,X,aa,af,aj
g=0
y=m.G0
b=y-80
m.G0=b
*_i32(a,uint32(b)+76)=g
*_i32(a,uint32(b)+72)=g
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+52)=b+72
A=Fn11538(m,z,9602938,b+48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
k= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(k)+20)
D= *_i32(a,uint32(C))
e=k-D
h= *_i32(a,uint32(e))
if h==0{goto f
}
f=int32(*_u16(a,uint32(h)+268))
if f&128!=0{goto g
}
n= *_i32(a,uint32(b)+72)
i= *_i32(a,uint32(b)+76)
j=f&96
if j==0{goto d
}
if i|n==0{goto d
}
if i!=0{goto h
}
o=2
i:Fn11511(m,o,8758067,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+80
return
a:return
f:E= *(*int32)(unsafe.Add(a,_consts[40]))
F=Fn11991(m,E,0,8520894,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
g:l= *(*int32)(unsafe.Add(a,_consts[41]))
if f&64!=0{goto j
}
J=Fn11991(m,l,0,8878747,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:H=Fn11991(m,l,0,8878393,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
d:N=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if N==1{goto k
}
*_i32(a,uint32(b)+68)=0
if j!=0{goto l
}
c=Fn5854(m,i,n,b+68)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p= *_i32(a,uint32(b)+68)
if p!=0{goto m
}
q= *_i32(a,uint32(e))
S=int32(*_u16(a,uint32(q)+268))
r=q
d=c
s=S
n:if s&256==0{v=r
goto e
}
T=Fn5895(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t= *_i32(a,uint32(e))
if T!= -1{v=t
goto e
}
V= *_i32(a,uint32(t))
*_i32(a,uint32(b)+16)=V
W= *(*int32)(unsafe.Add(a,_consts[43]))
X=Fn11991(m,W,0,8889906,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
h:o=1
goto i
k:O= *(*int32)(unsafe.Add(a,_consts[41]))
P=Fn11991(m,O,0,9420700,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
e:af=Fn5832(m,v,d,1,b+68)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if j!=0{goto c
}
w= *_i32(a,uint32(d)+4)
if w&64!=0{goto c
}
if w&128!=0{goto o
}
Fn11415(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:x= *_i32(a,uint32(b)+68)
if x!=0{goto p
}
*_i32(a,uint32(l1)+8)=3
goto b
m: *_i32(a,uint32(b)+32)=p
Z= *(*int32)(unsafe.Add(a,_consts[41]))
aa=Fn11991(m,Z,0,8635152,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+68)
Fn11415(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c==0{goto b
}
u= *_i32(a,uint32(c)+4)
if u&64!=0{goto b
}
if u&128!=0{goto q
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
l:r=h
d=g
s=f
goto n
q:Fn38023(m,c)
a=m.M
goto b
o:Fn38023(m,d)
a=m.M
goto c
p: *_i32(a,uint32(b))=x
ai= *(*int32)(unsafe.Add(a,_consts[43]))
aj=Fn11991(m,ai,0,8635152,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+68)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
goto b
}
func Fn6511(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,am,b,i,D,E,t,d,e,u,an,ao,F,G,H,j int32
var k,ap,aq,ar,I,v,J,w,f,g,x,as,at,K,L,N int32
var l,n,au,av,aw,o,ax,O,ay,az,aA,P,Q,aB,aC,h int32
var R,aD,aE,S,aF,T,aG,U,V,p,aH,W,y,c,aI,aJ int32
var X,aK,Y,aL,aM,aN,Z,aO,aa,aP,aQ,z,ab,ac,aR,aS int32
var aT,ad,aU,aV,aW,A,ae,aX,aY,aZ,af,a0,ag,a1,a2,ah int32
var a3,ai,B,a4,a5,aj,a6,a7,q,a8,C,a9,ak,ba,bb,al int32
var r,bc,bd,be int64
_=aV
s=0
am=m.G0
b=am-32
m.G0=b
i= *_i32(a,uint32(l4))
D=8996154
E=int32(*_u8(a,uint32(i)))
if E==s{j=D
k=s
goto b
}
t=i+1
d=D
e=E
o:u=int32(*_u8(a,uint32(d)))
if u==0{goto p
}
if e==u{goto e
}
an=Fn37838(m,e)
a=m.M
ao=Fn37838(m,u)
a=m.M
if an==ao{goto e
}
j=d
k=e
b:ap=Fn37838(m,k)
a=m.M
aq=int32(*_u8(a,uint32(j)))
ar=Fn37838(m,aq)
a=m.M
if ap-ar!=0{goto q
}
o=2
r:ax= *_i32(a,uint32(l4)+4)
if ax!=0{goto f
}
O= *_i32(a,uint32(l2+o<<2)+100)
if O==0{goto f
}
ay= *_i32(a,uint32(O)+24)
*_i32(a,uint32(l4)+4)=ay
f:az=Fn13254(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
P= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=P-1
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=az
if P!=0{goto s
}
t:Fn11415(m,l4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ai=l2+o<<2
B= *_i32(a,uint32(ai)+100)
if B==0{goto g
}
a4= *_i32(a,uint32(B)+24)
if a4!=0{goto g
}
Fn13313(m,B)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
aj=ai+100
a6= *_i32(a,uint32(aj))
Fn11415(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(aj))=0
g:q= *_i32(a,uint32(b)+16)
a8=int32(*_u8(a,uint32(b)+24))
if a8!=10{goto u
}
C= *_i32(a,uint32(q)+8)
a9= *_i32(a,uint32(q)+12)
ak= *_i32(a,uint32(q)+16)
*_i32(a,uint32(l1)+8)=ak
*_i32(a,uint32(l1)+4)=a9
*_i32(a,uint32(l1))=C
if ak&65280!=0{goto v
}
w:Fn13803(m,b+16)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
x:al=0
y:m.G0=b+32
return al
z:j=G
k=s
goto b
p:j=d
k=e
goto b
e:F=1
G=d+F
H=int32(*_u8(a,uint32(t)))
if H!=0{t=t+F
d=G
e=H
goto o
}
goto z
q:I=8996167
v=0
J=int32(*_u8(a,uint32(i)))
if J==v{l=I
n=v
goto c
}
w=i+1
f=I
g=J
A:x=int32(*_u8(a,uint32(f)))
if x==0{goto B
}
if g==x{goto h
}
as=Fn37838(m,g)
a=m.M
at=Fn37838(m,x)
a=m.M
if as==at{goto h
}
l=f
n=g
c:au=Fn37838(m,n)
a=m.M
av=int32(*_u8(a,uint32(l)))
aw=Fn37838(m,av)
a=m.M
o=base.B2i32(au-aw==0)
goto r
C:l=L
n=v
goto c
B:l=f
n=g
goto c
h:K=1
L=f+K
N=int32(*_u8(a,uint32(w)))
if N!=0{w=w+K
f=L
g=N
goto A
}
goto C
a:return 0
s:Q=l2+o<<2+100
D: *_i32(a,uint32(b)+8)=1
aB=Fn6510(m,l2,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto E
}
F:Fn11415(m,l4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=int32(*_u8(a,uint32(b)+9))
if aJ==0{goto i
}
X= *_i32(a,uint32(b))
aK= *_i32(a,uint32(X))
Y=aK-1
*_i32(a,uint32(X))=Y
if Y!=0{goto i
}
aL= *_i32(a,uint32(b))
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i:aN=int32(*_u8(a,uint32(b)+25))
if aN==0{goto j
}
Z= *_i32(a,uint32(b)+16)
aO= *_i32(a,uint32(Z))
aa=aO-1
*_i32(a,uint32(Z))=aa
if aa!=0{goto j
}
aP= *_i32(a,uint32(b)+16)
Fn13802(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j: *_i32(a,uint32(l1)+8)=2
al= -1
goto y
G:z=0
ab= *_i32(a,uint32(Q))
if ab==z{A=z
goto k
}
ac= *_i32(a,uint32(c))
aR= *_i32(a,uint32(ac)+16)
aS=Fn13251(m,ab,ac+20,aR)
a=m.M
if aS==0{A=z
goto k
}
aT= *_i32(a,uint32(Q))
ad= *_i32(a,uint32(c))
aU= *_i32(a,uint32(ad)+16)
aV=Fn13311(m,aT,ad+20,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
A=1
k:ae= *_i32(a,uint32(c))
aX= *_i32(a,uint32(ae)+16)
Fn11552(m,b+16,ae+20,aX,A)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(b)+9))
if aZ==0{goto l
}
af= *_i32(a,uint32(b))
a0= *_i32(a,uint32(af))
ag=a0-1
*_i32(a,uint32(af))=ag
if ag!=0{goto l
}
a1= *_i32(a,uint32(b))
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
l:ah= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=ah-1
if ah!=0{goto D
}
goto t
E:h= *_i32(a,uint32(b))
r=1
R=0
aD=int32(*_u8(a,uint32(h)+8))
if aD&4!=0{goto H
}
T= *_i32(a,uint32(h)+16)
aG= *_i32(a,uint32(h)+12)
U= *_i32(a,uint32(T+(aG|base.I32_wrap_i64(r))<<2))
if U== -1{y=R
goto d
}
V=U
I:p=V+T
bd= *_i64(a,uint32(p)+16)
if bd!=r{goto m
}
aH= *_i32(a,uint32(p)+24)
if aH!=0{goto m
}
c=p
n:if c!=0{goto G
}
goto F
d:c=y
goto n
H:bc=int64(*_u32(a,uint32(h)+20))
if uint64(r)<uint64(bc){goto J
}
K:c=0
goto n
J:aE= *_i32(a,uint32(h)+16)
S=aE+base.I32_wrap_i64(r)<<4
aF=int32(*_u8(a,uint32(S)+8))
if aF!=0{y=S
goto d
}
goto K
L:y=R
goto d
m:W= *_i32(a,uint32(p)+12)
if W!= -1{V=W
goto I
}
goto L
u:be= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l1)+4)=be
*_i32(a,uint32(l1))=q
goto x
v:ba= *_i32(a,uint32(C))
*_i32(a,uint32(C))=ba+1
goto w
}
func Fn6666(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,D,b,E,F,G,q,r,H,I,s,J,K,f,h,t int32
var u,L,i,j,v,k,w,N,O,P,x,l,d,Q,y,R int32
var n,S,z,e,T,U,V,W,X,Y,A,Z,B,aa,ab,g int32
var c,ac,ad,ae,o,af,C,ag,ah int32
var ai,aj int64
_=W
p=0
D=m.G0
b=D-112
m.G0=b
*_i32(a,uint32(b)+104)=p
*_i64(a,uint32(b)+24)=0
E= *_i32(a,uint32(l0)+28)
F=int32(*_u8(a,uint32(l0)+24))
G= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b)+4)=G
q=16
*_i32(a,uint32(b+q))=b+104
*_i32(a,uint32(b+20))=b+24
*_i32(a,uint32(b))=b+100
*_i32(a,uint32(b)+8)=b+96
*_i32(a,uint32(b)+12)=b+108
if F==8{goto e
}
r=p
f:H=Fn11539(m,E,r,8805238,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto g
}
s= *_i32(a,uint32(b)+100)
J=int32(*_u8(a,uint32(s)+8))
if J==8{goto h
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+112
return
e:r=l0+q
goto f
a:return
g: *_i32(a,uint32(l1)+8)=2
goto b
j:h= *_i32(a,uint32(b)+108)
t=0
u= *_i32(a,uint32(f))
if t<u{goto k
}
l:l=0
m:if l==0{goto n
}
d=Fn11437(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i64(a,uint32(d))=111669149697
y= *_i32(a,uint32(b)+96)
ai= *_i64(a,uint32(y))
R= *_i32(a,uint32(y)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=R
*_i64(a,uint32(d)+8)=ai
*_i32(a,uint32(b)+40)=778
*_i32(a,uint32(b)+32)=d
n= *_i32(a,uint32(b)+104)
if n!=0{goto o
}
p: *_i32(a,uint32(b)+72)=4
aj= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+64)=aj
e=Fn11437(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=0
*_u8(a,uint32(e)+24)=uint8(U)
*_i64(a,uint32(e)+16)=5638862232205918212
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(b)+88)=262
*_i32(a,uint32(b)+80)=e
V= *_i32(a,uint32(l0)+28)
W=Fn12020(m,l,b+80,l1,V-1,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(b)+89))
if Y==0{goto c
}
A= *_i32(a,uint32(b)+80)
Z= *_i32(a,uint32(A))
B=Z-1
*_i32(a,uint32(A))=B
if B!=0{goto c
}
aa= *_i32(a,uint32(b)+80)
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:g= *_i32(a,uint32(b)+32)
c= *_i32(a,uint32(b)+96)
ac=int32(*_u8(a,uint32(b)+40))
if ac!=10{goto q
}
o= *_i32(a,uint32(g)+8)
af= *_i32(a,uint32(g)+12)
C= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c)+8)=C
*_i32(a,uint32(c)+4)=af
*_i32(a,uint32(c))=o
if C&65280!=0{goto r
}
s:Fn13803(m,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
h:K= *_i32(a,uint32(s))
f= *_i32(a,uint32(K-8))
if f!=0{goto j
}
goto i
k:L= *_i32(a,uint32(f)+4)
i=L
j=t
v=u
t:k= *_i32(a,uint32(i))
if k!=h{goto u
}
v:P= *_i32(a,uint32(f)+8)
l=P-j
goto m
d:x=v-1
if x!=0{i=i+4
j=j-16
v=x
goto t
}
goto l
u:w= *_i32(a,uint32(h)+16)
N= *_i32(a,uint32(k)+16)
if w!=N{goto d
}
O=Fn37983(m,h+20,k+20,w)
a=m.M
if O!=0{goto d
}
goto v
n: *_i32(a,uint32(l1)+8)=2
goto b
o: *_i32(a,uint32(b)+48)=n
S= *_i32(a,uint32(n)+4)
if S&64!=0{goto w
}
z=262
x: *_i32(a,uint32(b)+56)=z
goto p
w:z=6
goto x
q:ad= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+8)=ad
ae= *_i32(a,uint32(b)+36)
*_i32(a,uint32(c)+4)=ae
*_i32(a,uint32(c))=g
goto b
r:ag= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ag+1
goto s
}
func Fn7540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,az,b,w,U,d,V,aA,x,aB,aC,W,y,k,aD,aE int32
var l,n,aF,aG,X,z,A,B,o,C,Y,aH,D,E,Z,aa int32
var ab,ac,ad,aI,aJ,p,aK,aL,F,aM,aN,aO,aP,c,ae,af int32
var G,e,H,f,I,aQ,aR,J,ag,ah,ai,q,r,aS,aT,aU int32
var aj,ak,K,g,L,h,N,aV,aW,O,al,am,an,s,t,aX int32
var aY,aZ,ao,ap,P,i,Q,j,R,a0,a1,S,aq,ar,as,u int32
var v,a2,a3,a4,at,au,av,a5,aw,ax,ay,a6 int32
var a7 int64
var a8 float64
T=0
az=m.G0
b=az-48
m.G0=b
*_i32(a,uint32(l0)+8)=1
if l2==T{goto a
}
w= *_i32(a,uint32(l2)+44)
if w==0{goto g
}
U=8991167
if w!=0{goto k
}
l:y=0
h:if y==0{goto g
}
*_i32(a,uint32(l0)+8)=1
a:m.G0=b+48
return l0
g:k= *_i32(a,uint32(l2)+12)
if k!=0{goto m
}
*_i32(a,uint32(l0)+8)=1
goto a
k:d=w
n:V= *_i32(a,uint32(d)+8)
if V==0{goto b
}
aA=Fn37990(m,V,8796988)
a=m.M
if aA!=0{goto b
}
x= *_i32(a,uint32(d)+36)
if x==0{goto o
}
aB= *_i32(a,uint32(x)+8)
aC=Fn37990(m,aB,U)
a=m.M
if aC==0{y=d
goto h
}
b:W= *_i32(a,uint32(d)+24)
if W!=0{d=W
goto n
}
goto l
o:if U|x!=0{goto b
}
y=d
goto h
m:aD= *_i32(a,uint32(k)+4)
if aD!=3{goto i
}
aE= *_i32(a,uint32(k)+24)
if aE!=0{goto i
}
l= *_i32(a,uint32(k)+40)
n=l
p:aF=int32(*_u8(a,uint32(n)))
switch aF{case 0:goto q
default:case 9,10,13:goto r
}
s:n=n+1
goto p
i:if l1!=0{goto t
}
ay=8707918
u: *_i32(a,uint32(b)+16)=ay
Fn13870(m,1,8968961,b+16)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
goto a
q:X=l-1
v:z=X+1
A=int32(*_u8(a,uint32(z)))
if A==32{X=z
goto v
}
if A!=0{goto w
}
ac=l
ad=0
x:aI=0
*_u8(a,uint32(ad+ac))=uint8(aI)
aJ= *_i32(a,uint32(l2)+12)
p= *_i32(a,uint32(aJ)+40)
aK=int32(*_i8(a,uint32(p)))
if aK<=57{goto y
}
c=p
z:ae=9242706
af=int32(*_u8(a,uint32(c)))
if af!=0{goto A
}
ai=ae
B:q=ai
r=0
d:aS=Fn37838(m,r)
a=m.M
aT=int32(*_u8(a,uint32(q)))
aU=Fn37838(m,aT)
a=m.M
if aS-aU==0{goto C
}
aj=9285248
ak=int32(*_u8(a,uint32(c)))
if ak!=0{goto D
}
an=aj
E:s=an
t=0
e:aX=Fn37838(m,t)
a=m.M
aY=int32(*_u8(a,uint32(s)))
aZ=Fn37838(m,aY)
a=m.M
if aX-aZ==0{goto F
}
ao=9285247
ap=int32(*_u8(a,uint32(c)))
if ap!=0{goto G
}
as=ao
H:u=as
v=0
f:a2=Fn37838(m,v)
a=m.M
a3=int32(*_u8(a,uint32(u)))
a4=Fn37838(m,a3)
a=m.M
if a2-a4==0{goto I
}
if l1!=0{goto J
}
av=8707918
K: *_i32(a,uint32(b))=av
Fn13870(m,1,9568395,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
goto a
r:aG=32
*_u8(a,uint32(n))=uint8(aG)
goto s
w:B=z
o=l
C=A
Y=T
L:if C!=32{goto j
}
if Y!=32{goto j
}
D=o
E=32
M:Z=B+1
aa=int32(*_u8(a,uint32(Z)))
if aa!=0{B=Z
o=D
C=aa
Y=E
goto L
}
if E==32{goto N
}
ab=0
O:ac=D
ad=ab
goto x
j: *_u8(a,uint32(o))=uint8(C)
aH=int32(*_u8(a,uint32(B)))
D=o+1
E=aH
goto M
N:ab= -1
goto O
y:aL=Fn37997(m,p)
a=m.M
F=0
aM=Fn13637(m,p,aL,b+40,b+32,F,F,F)
a=m.M
aN=m.ExcPending
if aN!=0{goto c
}
switch aM-4{case 0:goto P
case 1:goto Q
default:}
aO= *_i32(a,uint32(l2)+12)
aP= *_i32(a,uint32(aO)+40)
c=aP
goto z
Q: *_i32(a,uint32(l0)+8)=5
a8= *_f64(a,uint32(b)+32)
*_f64(a,uint32(l0))=a8
goto a
P: *_i32(a,uint32(l0)+8)=5
a7= *_i64(a,uint32(b)+40)
*_f64(a,uint32(l0))=base.F64_convert_i64_s(a7)
goto a
c:return 0
A:G=c+1
e=ae
H=2
f=af
R:I=int32(*_u8(a,uint32(e)))
if I==0{q=e
r=f
goto d
}
if H==0{q=e
r=f
goto d
}
if f!=I{goto S
}
T:J=1
ag=e+J
ah=int32(*_u8(a,uint32(G)))
if ah!=0{G=G+J
e=ag
H=H-J
f=ah
goto R
}
ai=ag
goto B
S:aQ=Fn37838(m,f)
a=m.M
aR=Fn37838(m,I)
a=m.M
if aQ!=aR{q=e
r=f
goto d
}
goto T
C: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=math.Float64frombits(uint64(0x7ff8000000000000))
goto a
D:K=c+1
g=aj
L=2
h=ak
U:N=int32(*_u8(a,uint32(g)))
if N==0{s=g
t=h
goto e
}
if L==0{s=g
t=h
goto e
}
if h!=N{goto V
}
W:O=1
al=g+O
am=int32(*_u8(a,uint32(K)))
if am!=0{K=K+O
g=al
L=L-O
h=am
goto U
}
an=al
goto E
V:aV=Fn37838(m,h)
a=m.M
aW=Fn37838(m,N)
a=m.M
if aV!=aW{s=g
t=h
goto e
}
goto W
F: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
G:P=c+1
i=ao
Q=3
j=ap
X:R=int32(*_u8(a,uint32(i)))
if R==0{u=i
v=j
goto f
}
if Q==0{u=i
v=j
goto f
}
if j!=R{goto Y
}
Z:S=1
aq=i+S
ar=int32(*_u8(a,uint32(P)))
if ar!=0{P=P+S
i=aq
Q=Q-S
j=ar
goto X
}
as=aq
goto H
Y:a0=Fn37838(m,j)
a=m.M
a1=Fn37838(m,R)
a=m.M
if a0!=a1{u=i
v=j
goto f
}
goto Z
I: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=math.Float64frombits(uint64(0xfff0000000000000))
goto a
J:at= *_i32(a,uint32(l1)+4)
if at!=0{goto aa
}
au=8707918
ab:av=au
goto K
aa:au=at
goto ab
t:aw= *_i32(a,uint32(l1)+4)
if aw!=0{goto ac
}
ax=8707918
ad:ay=ax
goto u
ac:ax=aw
goto ad
}
func Fn7570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,k,o,s,b,t,J,p,K,L,u,q,c,N,O,P int32
var l,Q,R,S,d,T,v,w,x,y,z,U,n,V,W,X int32
var Y,Z,A,aa,ab,r,e,f,ac,B,ad,ae,af,g,h,ag int32
var C,ah,ai,D,i,j,aj,E,ak,F,G,H,al,am int32
I=m.G0
k=I-16
m.G0=k
*_i32(a,uint32(l0)+8)=1
if l2==0{goto b
}
o= *_i32(a,uint32(l2)+44)
if o==0{goto d
}
s=8991167
if o!=0{goto g
}
h:q=0
e:if q==0{goto d
}
*_i32(a,uint32(l0)+8)=1
b:m.G0=k+16
return l0
d:c= *_i32(a,uint32(l2)+12)
if c!=0{goto i
}
*_i32(a,uint32(l0)+8)=6
am= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l0))=am
goto b
g:b=o
j:t= *_i32(a,uint32(b)+8)
if t==0{goto c
}
J=Fn37990(m,t,8796988)
a=m.M
if J!=0{goto c
}
p= *_i32(a,uint32(b)+36)
if p==0{goto k
}
K= *_i32(a,uint32(p)+8)
L=Fn37990(m,K,s)
a=m.M
if L==0{q=b
goto e
}
c:u= *_i32(a,uint32(b)+24)
if u!=0{b=u
goto j
}
goto h
k:if s|p!=0{goto c
}
q=b
goto e
i:N= *_i32(a,uint32(c)+4)
switch N-3{case 0:goto l
case 1:goto m
default:}
f:if l1!=0{goto n
}
H=8707918
o: *_i32(a,uint32(k))=H
Fn13870(m,1,8968961,k)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
m:ai= *_i32(a,uint32(c)+24)
if ai!=0{goto f
}
D= *_i32(a,uint32(c)+40)
i=Fn37997(m,D)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
E=j+20
if i!=0{goto p
}
q: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=j
ak=0
*_u8(a,uint32(E+i))=uint8(ak)
goto b
l:O= *_i32(a,uint32(c)+24)
if O!=0{goto f
}
P= *_i32(a,uint32(c)+40)
l=P
r:Q=int32(*_u8(a,uint32(l)))
switch Q{case 0:goto s
default:case 9,10,13:goto t
}
u:l=l+1
goto r
s:S= *_i32(a,uint32(l2)+12)
d= *_i32(a,uint32(S)+40)
T= *(*int32)(unsafe.Add(a,_consts[46]))
if T!=0{goto v
}
g=Fn37997(m,d)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
C=h+20
if g!=0{goto w
}
x: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=h
ah=0
*_u8(a,uint32(g+C))=uint8(ah)
goto b
t:R=32
*_u8(a,uint32(l))=uint8(R)
goto u
v:if d==0{goto y
}
v=Fn37997(m,d)
a=m.M
w=0
if w<v{goto z
}
x=w
A:y=x
B:z=Fn15089(m,d,y)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
n=Fn15087(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[46]))
X=Fn15128(m,W,n,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto C
}
aa= *_i32(a,uint32(l2)+12)
ab= *_i32(a,uint32(aa)+40)
r=ab
D:e=Fn37997(m,r)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
B=f+20
if e!=0{goto E
}
F: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
ad=0
*_u8(a,uint32(e+B))=uint8(ad)
Fn15092(m,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn15092(m,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
y:y=0
goto B
z:x=v
goto A
a:return 0
C:if n==0{goto G
}
Z= *_i32(a,uint32(n))
A=Z
H:r=A
goto D
G:A=0
goto H
E:base.MemoryCopy(m,B,r,e)
goto F
w:base.MemoryCopy(m,C,d,g)
goto x
p:base.MemoryCopy(m,E,D,i)
goto q
n:F= *_i32(a,uint32(l1)+4)
if F!=0{goto I
}
G=8707918
J:H=G
goto o
I:G=F
goto J
}
func Fn7626(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bt,bu,bv,c,C,R,bw,aH,bx,S,by,aI,aJ,g,e,aK int32
var bz,bA,aL,bB,aM,bC,aN,aO,L,bD,aP,T,U,bE,bF,bG int32
var bH,l,V,D,bI,bJ,W,X,bK,aQ,bL,Y,Z,bM,aR,aa int32
var n,E,F,o,bN,aS,bO,ab,ac,bP,aT,bQ,ad,ae,bR,aU int32
var N,aV,p,af,aW,h,q,i,j,bS,aX,bT,ag,ah,bU,aY int32
var aZ,bV,ai,aj,bW,a0,r,bX,ak,bY,bZ,a1,G,a2,b0,b int32
var b1,b2,a3,b3,b4,a4,b5,b6,a5,b7,b8,a6,b9,ca,cb,al int32
var cc,cd,ce,cf,cg,ch,s,ci,H,t,cj,a7,ck,am,an,cl int32
var a8,cm,ao,ap,cn,a9,O,co,ba,bb,cp,cq,cr,k,bc,d int32
var u,cs,bd,ct,aq,ar,cu,be,cv,as,at,cw,bf,f,bg,cx int32
var cy,au,av,cz,bh,aw,ax,cA,bi,v,cB,w,bj,I,x,cC int32
var bk,cD,ay,az,cE,bl,cF,aA,aB,cG,bm,P,cH,bn,bo,cI int32
var cJ,cK,y,J,K,z,cL,bp,cM,aC,aD,cN,bq,cO,aE,aF int32
var cP,br,Q,bs,A,aG,cQ,cR,cS,cT int32
var B,cU,cV,cW,cX,cY,cZ,c0,c1,c2 int64
_,_,_,_,_,_=bG,bX,ci,cq,cJ,cQ
bt=m.G0
bu=m.G4
if bt-bu<65536{goto w
}
bv=m.G0
c=bv-32
m.G0=c
C= *_i32(a,uint32(l1)+8)
if C!=0{goto x
}
y:m.G0=c+32
return
w:base.Wasm_trap_unreachable()
for{}
x:R= *_i32(a,uint32(l0)+292)
if R==0{goto i
}
bw=Fn37997(m,C)
a=m.M
aH=Fn13251(m,R,C,bw)
a=m.M
if aH==0{goto z
}
aJ=aH
A:g=l0+296
e= *_i32(a,uint32(aJ))
B=base.I64_extend_i32_u(e)
aK=0
bz=int32(*_u8(a,uint32(g)+8))
if bz&4!=0{goto B
}
aM= *_i32(a,uint32(g)+16)
bC= *_i32(a,uint32(g)+12)
aN= *_i32(a,uint32(aM+(bC|base.I32_wrap_i64(B))<<2))
if aN== -1{T=aK
goto j
}
aO=aN
C:L=aO+aM
cV= *_i64(a,uint32(L)+16)
if cV!=B{goto m
}
bD= *_i32(a,uint32(L)+24)
if bD!=0{goto m
}
U=L
n:if U!=0{goto D
}
E: *_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=e
bG=Fn13297(m,g,B,c+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
l= *_i32(a,uint32(e)+20)
if l==0{goto o
}
V=l+32
D= *_i32(a,uint32(l)+20)
bI=int32(*_u8(a,uint32(l)+8))
if bI&4!=0{goto F
}
if D!=0{goto G
}
*_i32(a,uint32(V))=0
p:n= *_i32(a,uint32(e)+20)
E=0
F= *_i32(a,uint32(n)+20)
o= *_i32(a,uint32(n+32))
bN= *_i32(a,uint32(n)+8)
aS=bN&4
if aS!=0{goto H
}
if uint32(F)<=uint32(o){p=E
goto d
}
bQ= *_i32(a,uint32(n)+16)
ad=o
ae=bQ+o<<5+8
I:bR=int32(*_u8(a,uint32(ae)))
if bR!=0{N=ad
goto q
}
aU=ad+1
if F!=aU{ad=aU
ae=ae+32
goto I
}
p=E
d:af=p
J:if af==0{goto o
}
aW=af
K:h= *_i32(a,uint32(aW))
q= *_i32(a,uint32(e)+20)
i= *_i32(a,uint32(q)+20)
j= *_i32(a,uint32(q+32))
bS= *_i32(a,uint32(q)+8)
aX=bS&4
if aX==0{goto L
}
aZ=3
if uint32(i)<=uint32(j){G=aZ
goto h
}
bV= *_i32(a,uint32(q)+16)
ai=j
aj=bV+j<<4+8
M:bW=int32(*_u8(a,uint32(aj)))
if bW!=0{r=ai
goto k
}
a0=ai+1
if i!=a0{ai=a0
aj=aj+16
goto M
}
G=aZ
h:a2=G
N:if a2==1{goto O
}
Fn7626(m,l0,h,l2)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
w= *_i32(a,uint32(e)+20)
bj=c+16
I= *_i32(a,uint32(w)+20)
x= *_i32(a,uint32(w+32))
cC= *_i32(a,uint32(w)+8)
bk=cC&4
if bk!=0{goto P
}
if uint32(I)<=uint32(x){goto b
}
cF= *_i32(a,uint32(w)+16)
aA=x
aB=cF+x<<5+8
Q:cG=int32(*_u8(a,uint32(aB)))
if cG!=0{P=aA
goto r
}
bm=aA+1
if I!=bm{aA=bm
aB=aB+32
goto Q
}
b:cI= *_i32(a,uint32(e)+20)
c2= *_i64(a,uint32(c)+16)
cJ=Fn13312(m,cI,c2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
R:y= *_i32(a,uint32(e)+20)
J=0
K= *_i32(a,uint32(y)+20)
z= *_i32(a,uint32(y+32))
cL= *_i32(a,uint32(y)+8)
bp=cL&4
if bp!=0{goto S
}
if uint32(K)<=uint32(z){A=J
goto e
}
cO= *_i32(a,uint32(y)+16)
aE=z
aF=cO+z<<5+8
T:cP=int32(*_u8(a,uint32(aF)))
if cP!=0{Q=aE
goto s
}
br=aE+1
if K!=br{aE=br
aF=aF+32
goto T
}
A=J
e:aG=A
U:if aG!=0{aW=aG
goto K
}
o:cQ=Fn13312(m,g,B)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
i:cS= *_i32(a,uint32(l1)+8)
Fn11415(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto y
z:bx=Fn37997(m,C)
a=m.M
S=Fn37984(m,C,58,bx+1)
a=m.M
if S==0{goto i
}
by=Fn37997(m,S)
a=m.M
aI=Fn13251(m,R,S,by)
a=m.M
if aI==0{goto i
}
aJ=aI
goto A
j:U=T
goto n
B:cU=int64(*_u32(a,uint32(g)+20))
if uint64(B)<uint64(cU){goto V
}
W:U=0
goto n
V:bA= *_i32(a,uint32(g)+16)
aL=bA+base.I32_wrap_i64(B)<<4
bB=int32(*_u8(a,uint32(aL)+8))
if bB!=0{T=aL
goto j
}
goto W
X:T=aK
goto j
m:aP= *_i32(a,uint32(L)+12)
if aP!= -1{aO=aP
goto C
}
goto X
D:bE= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(c))=bE
Fn13870(m,1,9568177,c)
a=m.M
bF=m.ExcPending
if bF==0{goto E
}
a:return
l: *_i32(a,uint32(V))=aa
goto p
t:aa=D
goto l
G:bL= *_i32(a,uint32(l)+16)
Y=0
Z=bL+8
Y:bM=int32(*_u8(a,uint32(Z)))
if bM!=0{aa=Y
goto l
}
aR=Y+1
if D!=aR{Y=aR
Z=Z+32
goto Y
}
goto t
Z:bJ= *_i32(a,uint32(l)+16)
W=0
X=bJ+8
aa:bK=int32(*_u8(a,uint32(X)))
if bK!=0{aa=W
goto l
}
aQ=W+1
if D!=aQ{W=aQ
X=X+16
goto aa
}
goto t
F:if D!=0{goto Z
}
*_i32(a,uint32(V))=0
goto p
q:if uint32(F)<=uint32(N){p=E
goto d
}
aV= *_i32(a,uint32(n)+16)
if aS!=0{goto ab
}
p=aV+N<<5
goto d
H:if uint32(F)<=uint32(o){p=E
goto d
}
bO= *_i32(a,uint32(n)+16)
ab=o
ac=bO+o<<4+8
ac:bP=int32(*_u8(a,uint32(ac)))
if bP!=0{N=ab
goto q
}
aT=ab+1
if F!=aT{ab=aT
ac=ac+16
goto ac
}
p=E
goto d
ab:af=aV+N<<4
goto J
k:bX=base.B2i32(uint32(i)<=uint32(r))
if uint32(i)<=uint32(r){goto ad
}
ak=2
ae:if aX!=0{G=ak
goto h
}
if uint32(i)<=uint32(r){G=ak
goto h
}
bY= *_i32(a,uint32(q)+16)
bZ= *_i32(a,uint32(bY+r<<5)+24)
if bZ!=0{goto af
}
a1=2
ag:G=a1
goto h
L:if uint32(i)<=uint32(j){r=j
goto k
}
bT= *_i32(a,uint32(q)+16)
ag=j
ah=bT+j<<5+8
ah:bU=int32(*_u8(a,uint32(ah)))
if bU!=0{r=ag
goto k
}
aY=ag+1
if i!=aY{ag=aY
ah=ah+32
goto ah
}
a2=3
goto N
ad:ak=3
goto ae
af:a1=1
goto ag
O:Fn7622(m,l0,h)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b=Fn11438(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
cW= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+8)=cW
b2= *_i32(a,uint32(h)+32)
*_i32(a,uint32(b)+32)=b2
cX= *_i64(a,uint32(h)+24)
*_i64(a,uint32(b)+24)=cX
cY= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+16)=cY
cZ= *_i64(a,uint32(h))
*_i64(a,uint32(b))=cZ
a3= *_i32(a,uint32(b)+12)
if a3!=0{goto ai
}
aj:a4= *_i32(a,uint32(b)+16)
if a4!=0{goto ak
}
al:a5= *_i32(a,uint32(b)+4)
if a5!=0{goto am
}
an:a6= *_i32(a,uint32(b))
if a6!=0{goto ao
}
ap:cb= *_i32(a,uint32(b)+28)
if cb!=0{goto aq
}
ar:s= *_i32(a,uint32(e)+20)
ci=0
H= *_i32(a,uint32(s)+20)
t= *_i32(a,uint32(s+32))
cj= *_i32(a,uint32(s)+8)
a7=cj&4
if a7!=0{goto as
}
if uint32(H)<=uint32(t){goto c
}
cm= *_i32(a,uint32(s)+16)
ao=t
ap=cm+t<<5+8
at:cn=int32(*_u8(a,uint32(ap)))
if cn!=0{O=ao
goto u
}
a9=ao+1
if H!=a9{ao=a9
ap=ap+32
goto at
}
c:cp= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=b
cq=Fn13284(m,l2,cp,c+16)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
k= *_i32(a,uint32(e)+20)
bc=k+32
d= *_i32(a,uint32(k)+20)
u= *_i32(a,uint32(bc))
cs= *_i32(a,uint32(k)+8)
bd=cs&4
if bd!=0{goto au
}
if uint32(d)<=uint32(u){goto f
}
cv= *_i32(a,uint32(k)+16)
as=u
at=cv+u<<5+8
av:cw=int32(*_u8(a,uint32(at)))
if cw!=0{f=as
goto v
}
bf=as+1
if d!=bf{as=bf
at=at+32
goto av
}
f:goto R
ai:b3=Fn11471(m,a3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(b)+12)=b3
goto aj
ak:b5=Fn11471(m,a4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(b)+16)=b5
goto al
am:b7=Fn11471(m,a5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(b)+4)=b7
goto an
ao:b9=Fn11471(m,a6)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(b))=b9
goto ap
aq:al=Fn11440(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+28)
ce= *_i32(a,uint32(cd)+24)
Fn13253(m,al,ce,5782,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(b)+28)
Fn13322(m,al,cg,5784)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b)+28)=al
goto ar
u:if uint32(H)<=uint32(O){goto c
}
if a7!=0{goto aw
}
co= *_i32(a,uint32(s)+16)
ba=co+O<<5
bb= *_i32(a,uint32(ba)+24)
if bb!=0{goto ax
}
c0= *_i64(a,uint32(ba)+16)
*_i64(a,0)=c0
ay:goto c
as:if uint32(H)<=uint32(t){goto c
}
ck= *_i32(a,uint32(s)+16)
am=t
an=ck+t<<4+8
az:cl=int32(*_u8(a,uint32(an)))
if cl!=0{O=am
goto u
}
a8=am+1
if H!=a8{am=a8
an=an+16
goto az
}
goto c
aw: *_i64(a,0)=base.I64_extend_i32_u(O)
goto ay
ax: *_i32(a,uint32(c+12))=bb
goto c
v:if uint32(d)<=uint32(f){goto f
}
bg=d-1
if bd!=0{goto aA
}
if f==bg{v=d
goto g
}
cy= *_i32(a,uint32(k)+16)
aw=cy+f<<5+40
ax=f+1
aB:cA=int32(*_u8(a,uint32(aw)))
if cA==0{goto aC
}
v=ax
g: *_i32(a,uint32(bc))=v
goto f
au:if uint32(d)<=uint32(u){goto f
}
ct= *_i32(a,uint32(k)+16)
aq=u
ar=ct+u<<4+8
aD:cu=int32(*_u8(a,uint32(ar)))
if cu!=0{f=aq
goto v
}
be=aq+1
if d!=be{aq=be
ar=ar+16
goto aD
}
goto f
aE:au=cx+f<<4+24
av=f+1
aF:cz=int32(*_u8(a,uint32(au)))
if cz==0{goto aG
}
v=av
goto g
aA:if f==bg{v=d
goto g
}
cx= *_i32(a,uint32(k)+16)
goto aE
aG:bh=av+1
if bh!=d{au=au+16
av=bh
goto aF
}
v=d
goto g
aC:bi=ax+1
if bi!=d{aw=aw+32
ax=bi
goto aB
}
v=d
goto g
r:if uint32(I)<=uint32(P){goto b
}
if bk!=0{goto aH
}
cH= *_i32(a,uint32(w)+16)
bn=cH+P<<5
bo= *_i32(a,uint32(bn)+24)
if bo!=0{goto aI
}
c1= *_i64(a,uint32(bn)+16)
*_i64(a,uint32(bj))=c1
aJ:goto b
P:if uint32(I)<=uint32(x){goto b
}
cD= *_i32(a,uint32(w)+16)
ay=x
az=cD+x<<4+8
aK:cE=int32(*_u8(a,uint32(az)))
if cE!=0{P=ay
goto r
}
bl=ay+1
if I!=bl{ay=bl
az=az+16
goto aK
}
goto b
aH: *_i64(a,uint32(bj))=base.I64_extend_i32_u(P)
goto aJ
aI: *_i32(a,0)=bo
goto b
s:if uint32(K)<=uint32(Q){A=J
goto e
}
bs= *_i32(a,uint32(y)+16)
if bp!=0{goto aL
}
A=bs+Q<<5
goto e
S:if uint32(K)<=uint32(z){A=J
goto e
}
cM= *_i32(a,uint32(y)+16)
aC=z
aD=cM+z<<4+8
aM:cN=int32(*_u8(a,uint32(aD)))
if cN!=0{Q=aC
goto s
}
bq=aC+1
if K!=bq{aC=bq
aD=aD+16
goto aM
}
A=J
goto e
aL:aG=bs+Q<<4
goto U
}
func Fn8120(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,f,Y,Z,l,u,n,G,aa,ab,v,ac,H,w,x,y int32
var ad,o,I,J,K,L,c,ae,g,af,N,ag,ah,d,z,ai int32
var h,e,A,p,O,P,q,Q,B,aj,R,ak,C,al,r,s int32
var S,b,am,D,E,F,t,an,T,i,j,k,ao,U,ap,aq int32
var ar,V,as,at,au,W,av,aw int32
X=m.G0
f=X-16
m.G0=f
Y= *_i32(a,uint32(l0)+28)
if Y!=0{goto j
}
l= *_i32(a,uint32(l0)+16)
u=l-4152
n= *_i32(a,uint32(u))
if n==0{goto k
}
ab= *_i32(a,uint32(l-4148))
if ab!=1{goto c
}
v= *_i32(a,uint32(l-4128))
if v==0{goto c
}
ac= *_i32(a,uint32(v))
if ac!=23672768{goto c
}
H=0
*_i32(a,uint32(f)+12)=H
w=f+12
x= *_i32(a,uint32(v)+4)
if x==H{goto e
}
y= *_i32(a,uint32(x)+56)
if y==0{goto e
}
if w==0{K=y
goto l
}
ad= *_i32(a,uint32(x)+60)
I=ad
J=y
m: *_i32(a,uint32(w))=I
K=J
l:L=K
n:c= *_i32(a,uint32(f)+12)
if c==0{goto o
}
g=Fn11462(m,(c+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(g)+16)=c
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
N=g+20
if c!=0{goto p
}
q:ag=0
*_u8(a,uint32(c+N))=uint8(ag)
ah= *_i32(a,uint32(u))
h=ah
e=g
A=22
f:p= *_i32(a,uint32(e)+16)
O= *_i32(a,uint32(h)+16)
P=base.B2i32(p!=0)&base.B2i32(uint32(p)<uint32(O))
if P!=0{goto r
}
q=h+20
s:if P!=0{goto t
}
Q=0
u:B=O+Q
if A&64!=0{r=B
s=q
goto d
}
aj= *_i32(a,uint32(e))
R=aj-1
*_i32(a,uint32(e))=R
if R!=0{r=B
s=q
goto d
}
Fn11415(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
r=B
s=q
d:S=0
b=Fn9274(m,s,r,S,S)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
D=b+20
E= *_i32(a,uint32(b)+16)
F=0
if E==F{i=F
goto g
}
t=E
v:an=int32(*_u8(a,uint32(t+(D-1))))
if 46!=an{goto w
}
i=D+t-1
g:if i!=0{goto x
}
at=int32(*_u8(a,uint32(b)+4))
if at&64!=0{goto h
}
au= *_i32(a,uint32(b))
W=au-1
*_i32(a,uint32(b))=W
if W!=0{goto h
}
Fn11415(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=6
aw= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l1))=aw
b:m.G0=f+16
return
j:Fn11501(m)
a=m.M
Z=m.ExcPending
if Z==0{goto b
}
a:return
k:G=0
Fn13876(m,G,9022530,G)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
i:al= *_i32(a,uint32(C)+16)
r=al
s=C+20
goto d
c:d= *_i32(a,uint32(l-4160))
if d==0{C=n
goto i
}
z= *_i32(a,uint32(d)+4)
if z&64!=0{h=n
e=d
A=z
goto f
}
ai= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ai+1
h=n
e=d
A=z
goto f
e:o=0
if w==o{L=o
goto n
}
I=o
J=o
goto m
o:ae= *_i32(a,uint32(u))
C=ae
goto i
p:base.MemoryCopy(m,N,L,c)
goto q
r:q=h+p+21
goto s
t:Q=p^ -1
goto u
w:T=t-1
if T!=0{t=T
goto v
}
i=F
goto g
x:j=E+(i-D^ -1)
k=Fn11462(m,(j+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
U=k+20
if j!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
ap=0
*_u8(a,uint32(j+U))=uint8(ap)
aq=int32(*_u8(a,uint32(b)+4))
if aq&64!=0{goto b
}
ar= *_i32(a,uint32(b))
V=ar-1
*_i32(a,uint32(b))=V
if V!=0{goto b
}
Fn11415(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
y:base.MemoryCopy(m,U,i+1,j)
goto z
}
func Fn8456(m*base.Module,l0 int32){a:=m.M
var i,k,j,l,n,F,G,H,I,J,K,o,p,L,q,N int32
var O,b,r,P,s,Q,c,t,R,u,S,d,v,T,w,U int32
var e,x,V,y,W,f,z,X,A,Y,g,B,Z,C,aa,h int32
var D,ab,E,ac int32
i=l0-88
k= *_i32(a,uint32(i))
if k!=0{goto i
}
j:Fn13600(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b= *_i32(a,uint32(l0-32))
if b==0{goto b
}
r= *_i32(a,uint32(b)+4)
if r&64!=0{goto b
}
P= *_i32(a,uint32(b))
s=P-1
*_i32(a,uint32(b))=s
if s!=0{goto b
}
if r&128!=0{goto k
}
Fn11415(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:c= *_i32(a,uint32(l0-28))
if c==0{goto c
}
t= *_i32(a,uint32(c)+4)
if t&64!=0{goto c
}
R= *_i32(a,uint32(c))
u=R-1
*_i32(a,uint32(c))=u
if u!=0{goto c
}
if t&128!=0{goto l
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:d= *_i32(a,uint32(l0-24))
if d==0{goto d
}
v= *_i32(a,uint32(d)+4)
if v&64!=0{goto d
}
T= *_i32(a,uint32(d))
w=T-1
*_i32(a,uint32(d))=w
if w!=0{goto d
}
if v&128!=0{goto m
}
Fn11415(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:e= *_i32(a,uint32(l0-20))
if e==0{goto e
}
x= *_i32(a,uint32(e)+4)
if x&64!=0{goto e
}
V= *_i32(a,uint32(e))
y=V-1
*_i32(a,uint32(e))=y
if y!=0{goto e
}
if x&128!=0{goto n
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e:f= *_i32(a,uint32(l0-16))
if f==0{goto f
}
z= *_i32(a,uint32(f)+4)
if z&64!=0{goto f
}
X= *_i32(a,uint32(f))
A=X-1
*_i32(a,uint32(f))=A
if A!=0{goto f
}
if z&128!=0{goto o
}
Fn11415(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f:g= *_i32(a,uint32(l0-12))
if g==0{goto g
}
B= *_i32(a,uint32(g)+4)
if B&64!=0{goto g
}
Z= *_i32(a,uint32(g))
C=Z-1
*_i32(a,uint32(g))=C
if C!=0{goto g
}
if B&128!=0{goto p
}
Fn11415(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g:h= *_i32(a,uint32(l0-8))
if h==0{goto h
}
D= *_i32(a,uint32(h)+4)
if D&64!=0{goto h
}
ab= *_i32(a,uint32(h))
E=ab-1
*_i32(a,uint32(h))=E
if E!=0{goto h
}
if D&128!=0{goto q
}
Fn11415(m,h)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h:return
i:j=l0-84
l= *_i32(a,uint32(j))
if 0<=l{goto r
}
q=k
s:Fn11415(m,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(i))=0
goto j
r:n=l
t:F= *_i32(a,uint32(i))
G= *_i32(a,uint32(F+n*40))
Fn13460(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(i))
J= *_i32(a,uint32(j))
Fn13803(m,I+J*40+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o= *_i32(a,uint32(j))
p=o-1
*_i32(a,uint32(j))=p
if 0<o{n=p
goto t
}
L= *_i32(a,uint32(i))
q=L
goto s
a:return
k:Fn38023(m,b)
a=m.M
goto b
l:Fn38023(m,c)
a=m.M
goto c
m:Fn38023(m,d)
a=m.M
goto d
n:Fn38023(m,e)
a=m.M
goto e
o:Fn38023(m,f)
a=m.M
goto f
p:Fn38023(m,g)
a=m.M
goto g
q:Fn38023(m,h)
a=m.M
return
}
func Fn8590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,aq,ar,as,d,G,H,at,c,I,f,q,au,J,r,K int32
var j,k,L,av,aw,N,s,O,t,g,P,Q,R,u,S,ax int32
var l,ay,T,az,aA,aB,aC,aD,n,aE,v,w,aF,U,x,y int32
var z,V,W,X,A,Y,B,Z,h,aG,aH,C,aI,aJ,aa,i int32
var aK,aL,aM,aN,aO,aP,aQ,ab,aR,aS,aT,ac,ad,ae,aU,D int32
var af,aV,aW,o,ag,aX,aY,aZ,ah,E,a0,ai,a1,aj,ak,a2 int32
var al,am,a3,a4,a5,an,b,a6,a7,ao,e int32
var ap,a8,a9,F,ba int64
_,_,_=aC,aN,a8
p=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto k
}
as=m.G0
d=as-48
m.G0=d
G=int32(*_u8(a,uint32(l2)+8))
if G==10{goto l
}
c=l2
I=G
m:switch I&255-6{case 0:goto n
case 1:goto o
default:}
aj=int32(*_u8(a,uint32(c)+8))
if aj==10{goto p
}
al=c
am=aj
q:switch am&255-2{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8,9,13,15:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 14:goto D
case 16:goto E
case 17:goto F
default:an=8793884
}
G:b=an
a: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=l3
Fn10898(m,0,2,8754064,d)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
a7= *(*int32)(unsafe.Add(a,_consts[47]))
if a7!=0{goto H
}
ao=0
I:e=ao
b:m.G0=d+48
return e
k:base.Wasm_trap_unreachable()
for{}
o:aR= *(*int32)(unsafe.Add(a,_consts[48]))
if uint32(d)<=uint32(aR){goto J
}
aT=int32(*_u8(a,uint32(c)+9))
if aT!=0{goto K
}
L:D= *_i32(a,uint32(c))
af= *_i32(a,uint32(D)+20)
if af!=0{goto M
}
N:E=0
O:a0=int32(*_u8(a,uint32(c)+9))
if a0==0{e=E
goto b
}
ai= *_i32(a,uint32(c))
a1= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(ai)+4)=a1& -33
e=E
goto b
n:f= *_i32(a,uint32(c))
ap= *_i64(a,uint32(f)+8)
if ap==0{goto P
}
F=ap
Q:q= *_i32(a,uint32(l0)+16)
au= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(q+(au|base.I32_wrap_i64(F))<<2))
if J== -1{goto R
}
r=J+q
K= *_i32(a,uint32(r)+24)
if K==f{t=r
goto f
}
j=r
k=K
S:ba= *_i64(a,uint32(j)+16)
if ba!=F{goto d
}
if k==0{goto d
}
L= *_i32(a,uint32(k)+16)
av= *_i32(a,uint32(f)+16)
if L!=av{goto d
}
aw=Fn37983(m,k+20,f+20,L)
a=m.M
if aw==0{t=j
goto f
}
d:N= *_i32(a,uint32(j)+12)
if N== -1{goto T
}
s=N+q
O= *_i32(a,uint32(s)+24)
if O!=f{j=s
k=O
goto S
}
t=s
f:g=t
g:if g==0{goto h
}
P=int32(*_u8(a,uint32(g)+8))
if P==12{goto U
}
u=g
S=P
V:if S==10{goto W
}
l=u
X:ay=int32(*_u8(a,uint32(l)+9))
if ay!=0{goto Y
}
Z:aA= *_i32(a,uint32(l1))
aB= *_i32(a,uint32(c))
aC=Fn13286(m,aA,aB,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
e=p
goto b
l:H= *_i32(a,uint32(l2))
at=int32(*_u8(a,uint32(H)+16))
c=H+8
I=at
goto m
h:n= *_i32(a,uint32(c))
aE= *(*int32)(unsafe.Add(a,_consts[49]))
v= *_i32(a,uint32(aE)+88)
if n!=v{goto aa
}
ab:Z= *(*int32)(unsafe.Add(a,_consts[50]))
if Z==0{goto e
}
h=Z
ac:aG=int32(*_u8(a,uint32(h)+24))
if aG==8{goto ad
}
C= *_i32(a,uint32(h)+12)
if C!=0{goto ae
}
af:aa= *_i32(a,uint32(h)+32)
if aa!=0{h=aa
goto ac
}
e:i=0
ag:if i==0{e=p
goto b
}
aK= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aK+1
*_i32(a,uint32(d)+40)=776
*_i32(a,uint32(d)+32)=i
aL= *_i32(a,uint32(l1))
aM= *_i32(a,uint32(c))
aN=Fn13286(m,aL,aM,d+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
e=p
goto b
P:a8=Fn13772(m,f)
a=m.M
a9= *_i64(a,uint32(f)+8)
F=a9
goto Q
R:g=0
goto g
T:g=0
goto g
U:Q= *_i32(a,uint32(g))
R=int32(*_u8(a,uint32(Q)+8))
if R==0{goto h
}
u=Q
S=R
goto V
W:ax= *_i32(a,uint32(u))
l=ax+8
goto X
Y:T= *_i32(a,uint32(l))
az= *_i32(a,uint32(T))
*_i32(a,uint32(T))=az+1
goto Z
c:return 0
i: *_i32(a,uint32(d)+16)=n
Fn10898(m,0,2,9200701,d+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
aQ= *(*int32)(unsafe.Add(a,_consts[47]))
if aQ!=0{goto ah
}
ab=0
ai:e=ab
goto b
aa:w= *_i32(a,uint32(n)+16)
aF= *_i32(a,uint32(v)+16)
if w!=aF{goto i
}
U=20
x=0
if w==x{B=x
goto j
}
y=n+U
z=v+U
V=w
aj:W=int32(*_u8(a,uint32(y)))
X=int32(*_u8(a,uint32(z)))
if W==X{goto ak
}
B=W-X
j:if B!=0{goto i
}
goto ab
ak:A=1
Y=V-A
if Y!=0{y=y+A
z=z+A
V=Y
goto aj
}
B=x
goto j
ad:aH= *_i32(a,uint32(h)+16)
i=aH
goto ag
ae:aI=int32(*_u8(a,uint32(C)))
if aI!=1{goto e
}
aJ= *_i32(a,uint32(C)+12)
if aJ!=0{goto e
}
goto af
ah:ab= -1
goto ai
J:Fn12081(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
e= -1
goto b
K:ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac)+4)
if ad&32==0{*_i32(a,uint32(ac)+4)=ad|32
goto L
}
ae=0
Fn13876(m,ae,9037408,ae)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
e= -1
goto b
M:aV= *_i32(a,uint32(D)+8)
aW= *_i32(a,uint32(D)+16)
o=aW
ag=af
al:aX=int32(*_u8(a,uint32(o+8)))
if aX!=0{goto am
}
an:ah=ag-1
if ah!=0{o=o+(32-aV<<2&16)
ag=ah
goto al
}
goto N
am:aY=Fn8590(m,l0,l1,o,l3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
if aY== -1{E= -1
goto O
}
goto an
E:an=8787396
goto G
s:b=8879606
goto a
r:b=8905609
goto a
z:base.Wasm_trap_unreachable()
for{}
F:b=8524527
goto a
D:b=9023364
goto a
C:b=9017202
goto a
w:b=8423666
goto a
B:b=8952703
goto a
A:b=8952984
goto a
y:b=8987399
goto a
v:b=8850815
goto a
u:b=8524692
goto a
t:b=8482294
goto a
x:a3= *_i32(a,uint32(al))
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(a4)+4)
b=a5+20
goto a
p:ak= *_i32(a,uint32(c))
a2=int32(*_u8(a,uint32(ak)+16))
al=ak+8
am=a2
goto q
H:ao= -1
goto I
}
func Fn8701(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,ar,f,F,as,G,at,u,au,H,I,av,J,aw,n,K int32
var ax,L,N,O,P,Q,R,ay,S,o,g,az,aA,c,aB,T int32
var U,aC,p,d,b,aD,V,aE,aF,aG,v,W,X,w,h,x int32
var Y,Z,y,e,z,i,aa,A,ab,ac,q,r,ad,ae,aH,af int32
var aI,ag,ah,ai,B,aJ,s,aj,j,k,C,aK,aL,t,D,ak int32
var al,am,aM,aN,aO,an,ao,aP,aQ,aR,aS,aT,aU,l,ap,aV int32
var aq,aW int32
_=aF
E=0
ar=m.G0
f=ar-16
m.G0=f
F=1
as= *_i32(a,uint32(l0)+28)
if as!=F{goto k
}
u=l0+48
au=int32(*_u8(a,uint32(l0)+56))
if au!=6{goto l
}
J= *_i32(a,uint32(u))
if J!=0{n=J
goto f
}
aw= *_i32(a,16)
S=0
o=aw
m:if o!=0{goto n
}
o:Fn11511(m,1,8431469,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=f+16
return
g:Fn11503(m,O,Q,0,R,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
k:G=1
Fn11502(m,G,G)
a=m.M
at=m.ExcPending
if at==0{O=F
P=E
Q=E
R=0
goto g
}
a:return
h:O=N
P=u
Q=L
R=16
goto g
f:K= *_i32(a,uint32(n)+16)
ax=Fn37997(m,n+20)
a=m.M
if K==ax{S=n
o=K
goto m
}
L=1
N=9
goto h
l:H=1
I=Fn11520(m,u,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if I!=0{n=I
goto f
}
L=H
N=9
goto h
p:c=Fn11473(m,g,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
T=61
U=Fn37989(m,g,T)
a=m.M
aC=int32(*_u8(a,uint32(U)))
if aC==T{goto q
}
p=0
r:if p!=0{goto s
}
d=o
t:b=Fn11462(m,(d+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
V=b+20
if d!=0{goto u
}
v:aE=0
*_u8(a,uint32(d+V))=uint8(aE)
aF=Fn13309(m,28000456,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[51]))
if v==0{goto i
}
W= *_i32(a,uint32(v))
if W==0{goto i
}
X=b+20
w= *_i32(a,uint32(b)+16)
h=W
x=v+4
w:if w==0{goto x
}
Y=int32(*_u8(a,uint32(h)))
if Y==0{goto y
}
Z=1
y=h+Z
e=X
z=w-Z
i=Y
z:aa=int32(*_u8(a,uint32(e)))
if i!=aa{q=e
r=i
goto c
}
if aa==0{q=e
r=i
goto c
}
if z==0{q=e
r=i
goto c
}
A=1
ab=e+A
ac=int32(*_u8(a,uint32(y)))
if ac!=0{y=y+A
e=ab
z=z-A
i=ac
goto z
}
q=ab
r=0
c:ad=q
ae=r
A:aH=int32(*_u8(a,uint32(ad)))
af=ae-aH
B:if af==0{goto C
}
D:ag= *_i32(a,uint32(x))
if ag!=0{h=ag
x=x+4
goto w
}
i:ah=0
E:if p==0{goto F
}
al=Fn37989(m,c,61)
a=m.M
if c!=al{goto G
}
H:aN=Fn37788(m,c)
a=m.M
an=aN
I:if an!=0{goto J
}
K: *_i32(a,uint32(f)+8)=13
*_i32(a,uint32(f))=0
ao=Fn13284(m,28000456,b,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ao!=0{goto L
}
M: *_i32(a,uint32(l1)+8)=3
goto b
n:g=S+20
az=int32(*_u8(a,uint32(g)))
if az!=61{goto p
}
goto o
q:p=U
goto r
s:d=p-g
goto t
u:base.MemoryCopy(m,V,g,d)
goto v
x:af=0
goto B
y:ad=X
ae=0
goto A
C:aI=int32(*_u8(a,uint32(h+w)))
if aI==61{ah=h
goto E
}
goto D
J:Fn38023(m,c)
a=m.M
ap= *_i32(a,uint32(b)+4)
if ap&64!=0{goto d
}
aV= *_i32(a,uint32(b))
aq=aV-1
*_i32(a,uint32(b))=aq
if aq!=0{goto d
}
if ap&128!=0{goto N
}
Fn11415(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
F:ai=Fn37989(m,c,61)
a=m.M
if c!=ai{goto O
}
P: *(*int32)(unsafe.Add(a,_consts[37]))=28
Q:goto K
R:Fn37763(m)
a=m.M
s= *(*int32)(unsafe.Add(a,_consts[51]))
if s==0{goto e
}
aj= *_i32(a,uint32(s))
if aj==0{goto e
}
j=s
k=aj
C=s
S:aK=Fn38000(m,c,k,B)
a=m.M
if aK!=0{goto j
}
aL=int32(*_u8(a,uint32(k+B)))
if aL!=61{goto j
}
Fn37786(m,k,0)
a=m.M
t=j
T:D=C+4
ak= *_i32(a,uint32(D))
if ak!=0{j=t
k=ak
C=D
goto S
}
if t==D{goto e
}
*_i32(a,uint32(t))=0
e:goto Q
O:B=ai-c
aJ=int32(*_u8(a,uint32(c+B)))
if aJ==0{goto R
}
goto P
j:if j!=C{goto U
}
V:t=j+4
goto T
U: *_i32(a,uint32(j))=k
goto V
W:aO=Fn37784(m,c,am,0)
a=m.M
an=aO
goto I
G:am=al-c
aM=int32(*_u8(a,uint32(c+am)))
if aM!=0{goto W
}
goto H
L:aQ=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if aQ&128!=0{goto X
}
aT=Fn11435(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
l=aT
Y: *_i32(a,uint32(ao))=l
*_i32(a,uint32(l)+8)=b
*_i32(a,uint32(l)+4)=ah
*_i32(a,uint32(l))=c
goto M
X:aR=Fn11413(m,12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
l=aR
goto Y
N:Fn38023(m,b)
a=m.M
goto d
}
func Fn9187(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,H,r,I,s,j,J,K,t,u,L,v,w,x,y int32
var N,h,k,O,f,P,z,A,i,b,c,B,l,C,D,d int32
var e,E,n,F,o,Q,R,g,G,S,T,U int32
p=0
q=1
H= *_i32(a,uint32(l0)+28)
if H!=q{goto h
}
j=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto i
}
t=1
u=Fn11520(m,j,t)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if u!=0{h=u
goto d
}
v=t
w=j
x=9
y=4
j:Fn11503(m,x,v,0,y,w)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
return
d:k= *_i32(a,uint32(h)+16)
if k==0{goto k
}
f=Fn11462(m,(k+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
*_i32(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
z=20
A=h+z
i=f+z
b=0
c=p
a:B=b+A
l=int32(*_u8(a,uint32(B)))
if l!=61{goto l
}
D=b+1
d=int32(*_u8(a,uint32(A+D)))
if d==0{goto b
}
e=int32(*_u8(a,uint32(B+2)))
if e==0{goto b
}
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<6)==0{goto b
}
if base.B2i32(uint32(e-48)<10)|base.B2i32(uint32(e|32-97)<6)==0{goto b
}
E=d-48
if uint32(E)<=9{n=E
goto e
}
if uint32((d-65)&255)<=5{goto m
}
n=d-87
e:F=e-48
if uint32(F)<=9{o=F
goto f
}
if uint32((e-65)&255)<=5{goto n
}
o=e-87
f:Q=o+n<<4
*_u8(a,uint32(c+i))=uint8(Q)
b=b+3
c=c+1
goto a
h:r=1
Fn11502(m,r,r)
a=m.M
I=m.ExcPending
if I==0{s=0
v=s
w=p
x=q
y=s
goto j
}
c:return
i:K= *_i32(a,uint32(j))
h=K
goto d
k: *_i32(a,uint32(l1)+8)=6
O= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l1))=O
return
b:g=b+21
o:G=g+h
S=int32(*_u8(a,uint32(G)))
switch S{case 0:goto p
default:case 9,32:goto q
case 10:goto g
case 13:goto r
}
U=61
*_u8(a,uint32(c+i))=uint8(U)
b=D
c=c+1
goto a
s: *_i32(a,uint32(f)+16)=c
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
R=0
*_u8(a,uint32(c+i))=uint8(R)
return
l:if l==0{goto s
}
*_u8(a,uint32(c+i))=uint8(l)
C=1
b=b+C
c=c+C
goto a
m:n=d-55
goto e
n:o=e-55
goto f
g:b=g-19
goto a
p:b=g-20
goto a
r:T=int32(*_u8(a,uint32(G+1)))
if T!=10{goto g
}
b=g-18
goto a
q:g=g+1
goto o
}
func Fn9420(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,g,ag,C,ah,h,ai,D,E,aj,ak,i,e,al,am,j int32
var an,F,ao,s,t,G,H,I,k,J,l,K,ap,u,aq,L int32
var N,O,ar,as,at,c,au,P,av,n,aw,ax,ay,az,Q,aA int32
var f,aB,R,aC,o,aD,aE,aF,aG,p,aH,aI,aJ,d,S,T int32
var v,aK,U,w,V,aL,aM,aN,aO,aP,x,aQ,W,aR,y,X int32
var Y,b,aS,z,Z,A,aa,q,ab,ac,aT,r,ad,B,ae int32
af=m.G0
g=af-16
m.G0=g
ag= *_i32(a,uint32(l1)+28)
if ag!=2{goto g
}
D=l1+48
E=9
aj=int32(*_u8(a,uint32(l1)+56))
if aj!=E{goto h
}
i=l1- -64
e= *(*int32)(unsafe.Add(a,_consts[53]))
al=int32(*_u8(a,uint32(l1)+72))
if al==8{goto i
}
u=e
j:if u!=0{goto k
}
L=E
N=0
O=18
l:Fn11503(m,L,2,N,O,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:m.G0=g+16
return
g:C=2
Fn11502(m,C,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
ai=m.ExcPending
if ai==0{goto b
}
a:return
h:Fn11503(m,9,1,0,14,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
c:as= *_i32(a,uint32(D))
at= *(*int32)(unsafe.Add(a,_consts[54]))
c=Fn13504(m,as,8986755,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if c==0{goto b
}
P=0
av= *_i32(a,uint32(i))
n=Fn11640(m,P,av,8511186,6,P,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if n==0{goto m
}
ay=int32(*_u8(a,uint32(n)+8))
if ay==10{goto n
}
Q=n
o:aA= *(*int32)(unsafe.Add(a,_consts[55]))
f=Fn13505(m,Q,8511095,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if f==0{goto b
}
R=0
aC= *_i32(a,uint32(i))
o=Fn11640(m,R,aC,9147760,4,R,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if o==0{b=f
goto e
}
aE= *(*int32)(unsafe.Add(a,_consts[47]))
if aE!=0{goto b
}
aF=int32(*_u8(a,uint32(o)+8))
if aF==10{goto p
}
p=o
q:aH=int32(*_u8(a,uint32(f)+20))
if aH==0{goto r
}
d=f
s:S= *_i32(a,uint32(d)+16)
T= *_i32(a,uint32(p))
v= *_i32(a,uint32(T)+16)
if S==v{goto t
}
U=1
if uint32(v)<=uint32(U){goto u
}
w=v
v:V= *_i32(a,uint32(d)+12)
aL=int32(*_u8(a,uint32(d)+21))
if aL==1{goto w
}
aO=Fn11463(m,V,w)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
x=aO
x: *_i32(a,uint32(d)+12)=x
aQ= *_i32(a,uint32(p))
W= *_i32(a,uint32(aQ)+16)
*_i32(a,uint32(d)+16)=W
aR= *_i32(a,uint32(p))
y=W
X=aR
Y=x
y:if y==0{b=d
goto e
}
base.MemoryCopy(m,Y,X+20,y)
b=d
e:aS= *_i32(a,uint32(b)+8)
if aS!=0{goto z
}
aT= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aT+1
A:if l0!=0{goto B
}
*_i32(a,uint32(b)+4)=0
B= *_i32(a,uint32(c))
*_i32(a,uint32(b))=B
if B!=0{goto C
}
ae=c
D: *_i32(a,uint32(ae)+4)=b
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(c))=b
goto b
i:if e==0{goto c
}
am= *_i32(a,uint32(i))
j= *_i32(a,uint32(am)+16)
if j==e{goto c
}
an=int32(*_u8(a,uint32(e)+16))
if an&1!=0{goto E
}
I=j
F:k= *_i32(a,uint32(I)+8)
J=base.B2i32(k==e)
if k==e{l=J
goto d
}
if k!=0{I=k
goto F
}
l=J
d:K=l
G:if K!=0{goto c
}
ap= *(*int32)(unsafe.Add(a,_consts[53]))
u=ap
goto j
E:F= *_i32(a,uint32(j)+312)
if F==0{goto H
}
ao= *_i32(a,uint32(j)+328)
s=ao
t=F-1
I:G= *_i32(a,uint32(s))
H=base.B2i32(G==e)
if G==e{l=H
goto d
}
if t!=0{s=s+4
t=t-1
goto I
}
l=H
goto d
H:K=0
goto G
k:aq= *_i32(a,uint32(u)+4)
L=3
N=aq+20
O=0
goto l
m:Fn11511(m,2,8393950,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
n:az= *_i32(a,uint32(n))
Q=az+8
goto o
p:aG= *_i32(a,uint32(o))
p=aG+8
goto q
r:aI=Fn11122(m,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d=aI
goto s
t:aK= *_i32(a,uint32(d)+12)
y=S
X=T
Y=aK
goto y
u:w=U
goto v
w:aM=Fn11469(m,V,w)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
x=aM
goto x
z:z= *_i32(a,uint32(b)+4)
if z!=0{goto J
}
A= *_i32(a,uint32(b))
aa= *_i32(a,uint32(b)+8)
if aa==0{q=A
goto f
}
*_i32(a,uint32(aa))=A
q=A
f:if q==0{goto K
}
ac=q
L: *_i32(a,uint32(ac)+4)=z
M: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
goto A
J:Z= *_i32(a,uint32(b))
*_i32(a,uint32(z))=Z
q=Z
goto f
K:ab= *_i32(a,uint32(b)+8)
if ab==0{goto M
}
ac=ab
goto L
B:r= *_i32(a,uint32(c)+4)
if b!=r{goto N
}
O:goto b
N: *_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=r
if r!=0{goto P
}
ad=c
Q: *_i32(a,uint32(ad))=b
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(c)+4)=b
goto O
P:ad=r
goto Q
C:ae=B
goto D
}
func Fn9460(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,o,C,j,D,E,p,f,F,G,q,H,I,r int32
var s,k,J,l,K,L,N,O,P,t,Q,R,e,S,T,U int32
var u,V,n,W,b,d,X,Y,Z,h,aa,ab,i,ac,v,w int32
var x,y,ad,ae,af,g,ag,z int32
_=O
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
B= *_i32(a,uint32(l0)+28)
if B!=1{goto e
}
E= *(*int32)(unsafe.Add(a,_consts[56]))
if E==0{goto f
}
g:f=Fn11441(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn13253(m,f,16,501,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=0
*_u8(a,uint32(f)+60)=uint8(q)
*_i32(a,uint32(f)+56)=q
H= *(*int32)(unsafe.Add(a,_consts[56]))
if H!=0{k=f
goto h
}
*(*int32)(unsafe.Add(a,_consts[57]))=f
r=f
s=1
i: *(*int32)(unsafe.Add(a,_consts[58]))=s
k=r
h:Fn9453(m,c+8,l0+48,k,0,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l= *_i32(a,uint32(c)+8)
if l!=0{goto j
}
k:N= *(*int32)(unsafe.Add(a,_consts[56]))
if N==0{goto l
}
m:Fn13313(m,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11415(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n:e= *_i32(a,uint32(c)+8)
S= *(*int32)(unsafe.Add(a,_consts[47]))
if S!=0{goto o
}
if e!=0{goto p
}
af= *(*int32)(unsafe.Add(a,_consts[45]))
g=af
c: *_i32(a,uint32(l1))=g
ag= *_i32(a,uint32(g)+4)
if ag&64!=0{goto q
}
z=262
r: *_i32(a,uint32(l1)+8)=z
b:m.G0=c+16
return
e:o=1
Fn11502(m,o,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
s:I= *(*int32)(unsafe.Add(a,_consts[57]))
r=I
s=p+1
goto i
f:p= *(*int32)(unsafe.Add(a,_consts[58]))
if p!=0{goto s
}
goto g
j:K= *_i32(a,uint32(l)+16)
L=0
*_u8(a,uint32(l+K)+20)=uint8(L)
goto k
l:O=28001236
P= *(*int32)(unsafe.Add(a,_consts[58]))
t=P-1
*(*int32)(unsafe.Add(a,_consts[58]))=t
if t!=0{goto n
}
*(*int32)(unsafe.Add(a,_consts[57]))=0
goto m
o:if e==0{goto b
}
T=int32(*_u8(a,uint32(e)+4))
if T&64!=0{goto b
}
U= *_i32(a,uint32(e))
u=U-1
*_i32(a,uint32(e))=u
if u!=0{goto b
}
Fn11415(m,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
p:n=0
W= *_i32(a,uint32(e)+16)
*_u8(a,uint32(e+W)+20)=uint8(n)
b= *_i32(a,uint32(c)+8)
if b==n{g=n
goto c
}
d= *_i32(a,uint32(b)+16)
X= *_i32(a,uint32(c)+12)
if uint32(X)<=uint32(d){goto t
}
Y=int32(*_u8(a,uint32(b)+4))
if Y&64!=0{goto d
}
Z= *_i32(a,uint32(b))
if Z!=1{goto d
}
h=Fn11467(m,b,1,d,24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=d
ab= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=ab& -513
*_i32(a,uint32(c)+12)=d
g=h
goto c
t:g=b
goto c
d:i=Fn11462(m,(d+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(i)+16)=d
*_i64(a,uint32(i))=94489280513
*_i64(a,uint32(i)+8)=0
v= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(v){goto u
}
w=v
v:x=w+1
if x!=0{goto w
}
x:ad=int32(*_u8(a,uint32(b)+4))
if ad&64==0{goto y
}
z: *_i32(a,uint32(c)+12)=d
g=i
goto c
u:w=d
goto v
w:y=20
base.MemoryCopy(m,i+y,b+y,x)
goto x
y:ae= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ae-1
goto z
q:z=6
goto r
}
func Fn9577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var D,c,j,E,d,F,k,G,H,r,s,t,e,f,u,I int32
var l,v,w,J,x,K,y,z,b,L,N,h,O,n,P,A int32
var Q,R,S,o,g,T,B,p,U,V,q,W,X,C,Y,Z int32
var i int32
_=Y
D=m.G0
c=D-16
m.G0=c
if l5!=0{goto d
}
if 256<=l1{goto e
}
q=Fn9585(m,l2,l3,l6)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if q==0{goto f
}
*_i32(a,uint32(c))=q
X= *_i32(a,uint32(q)+4)
if X&64!=0{goto g
}
C=262
h: *_i32(a,uint32(c)+8)=C
b:Y=Fn13302(m,l0,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
i=1
c:m.G0=c+16
return i
d:j=Fn9585(m,l2,l3,l6)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if j==0{goto i
}
d=Fn13602(m,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+48)=j
k=4
*_i32(a,uint32(d)+40)=k
*_i64(a,uint32(d)+32)=base.I64_extend_i32_s(l1)
*_i32(a,uint32(c)+8)=776
G= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d)+88)=k
*_i64(a,uint32(d)+64)=base.I64_extend_i32_s(l4)
*_i32(a,uint32(d)+72)=k
H= *(*int32)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(d)+80)=base.I64_extend_i32_s(l2-H)
if G&64!=0{goto j
}
r=262
k: *_i32(a,uint32(d)+56)=r
*_i32(a,uint32(c))=d
s= *_i32(a,uint32(l5)+24)
if s<5{goto b
}
t= *_i32(a,uint32(l5)+32)
e=t- -64
f=d+96
l:u=4
I= *_i32(a,uint32(e+u))
l= *_i32(a,uint32(e))
v=8
w= *_i32(a,uint32(e+v))
*_i32(a,uint32(f+v))=w
*_i32(a,uint32(f+u))=I
*_i32(a,uint32(f))=l
if w&65280!=0{goto m
}
n:x=12
K= *_i32(a,uint32(e+x))
*_i32(a,uint32(f+x))=K
y=16
z=e+y
if uint32(z)<uint32(t+s<<4){e=z
f=f+y
goto l
}
goto b
a:return 0
i:i=0
goto c
j:r=6
goto k
m:J= *_i32(a,uint32(l))
*_i32(a,uint32(l))=J+1
goto n
e:b=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
Fn13263(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h= *_i32(a,uint32(b)+20)
O= *_i32(a,uint32(b)+16)
n=Fn9585(m,l2,l3,l6)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if n==0{goto o
}
o=4
g=O+h<<(uint(o)%32)
*_i32(a,uint32(g)+16)=n
*_i32(a,uint32(g)+8)=o
*_i64(a,uint32(g))=base.I64_extend_i32_u(l1)
T= *_i32(a,uint32(n)+4)
*_i32(a,uint32(g)+40)=o
*_i64(a,uint32(g)+32)=base.I64_extend_i32_s(l4)
if T&64!=0{goto p
}
B=262
q: *_i32(a,uint32(g)+24)=B
p=h+3
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(p)
*_i32(a,uint32(b)+32)=0
U= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=p
V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=V+(p-U)
goto b
o:A=0
*_i32(a,uint32(b)+32)=A
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(h)
Q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h
R= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=R+(h-Q)
Fn13803(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=A
goto c
p:B=6
goto q
f:i=0
goto c
g:C=6
goto h
}
func Fn9849(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,q,I,J,b,K,L,N,O,P,f,r,Q,c,R,S int32
var T,U,g,V,o,d,W,s,X,h,Y,Z,p,t,u,aa int32
var v,w,j,i,ab,ac,ad,ae,af,ag,x,y,ah,z,ai,A int32
var aj,B,ak,C,al,am,D,E,an,ao,F,ap,aq,G,ar,as int32
var at,H,k,au,av,aw,l,ax,e,ay,az,aA,aB,aC,aD int32
var aE,aF int64
n= *(*int32)(unsafe.Add(a,_consts[60]))
q= *_i32(a,uint32(n)+4)
if q!=0{goto g
}
b=0
h:K= *_i32(a,uint32(l0)+12)
L=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if L&16!=0{goto i
}
j:P=int32(*_u8(a,uint32(b)+59))
if P==1{goto k
}
l:A= *(*int32)(unsafe.Add(a,_consts[61]))
if A&32!=0{goto m
}
H=A
n:if H&4!=0{goto o
}
p:e= *(*int32)(unsafe.Add(a,_consts[60]))
if e!=0{goto q
}
r:return
g:I= *_i32(a,uint32(n)+12)
J= *_i32(a,uint32(n)+8)
b=I+J*(q-1)
goto h
i:Fn10178(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn10177(m,b)
a=m.M
O=m.ExcPending
if O==0{goto j
}
a:return
k:f= *_i32(a,uint32(b)+64)
r= *_i32(a,uint32(b)+60)
Q=m.G0
c=Q-32
m.G0=c
R=int32(*_u8(a,uint32(b)+56))
if R!=0{goto c
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if S&1==0{goto c
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if T&1==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(c)+24)=U
aE= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(c)+16)=aE
aF= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(c)+8)=aF
g= *(*int32)(unsafe.Add(a,_consts[67]))
V= *(*int32)(unsafe.Add(a,_consts[60]))
o= *_i32(a,uint32(V)+4)
d= *_i32(a,uint32(g)+4)
if uint32(o)<uint32(d){goto s
}
s=o+32
*_i32(a,uint32(g)+4)=s
X= *_i32(a,uint32(g)+8)
h=Fn38025(m,X,s<<2)
a=m.M
*_i32(a,uint32(g)+8)=h
Y= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(d)<uint32(Y){goto t
}
u:v= *_i32(a,uint32(g)+4)
if uint32(v)<=uint32(d){j=h
goto d
}
w=(v-d)<<2
if w==0{j=h
goto d
}
base.MemoryFill(m,h+d<<2,int32(0),w)
j=h
d:i= *_i32(a,uint32(j+o<<2))
if i==0{goto c
}
ab= *_i32(a,uint32(i)+8)
if ab!=0{goto v
}
w:x= *_i32(a,uint32(i)+8)
if x!=0{goto x
}
y:Fn38023(m,i)
a=m.M
c:Fn38023(m,r)
a=m.M
y= *_i32(a,uint32(f)+4)
if y&64!=0{goto e
}
ah= *_i32(a,uint32(f))
z=ah-1
*_i32(a,uint32(f))=z
if z!=0{goto e
}
if y&128!=0{goto z
}
Fn11415(m,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:m.G0=c+32
goto l
s:W= *_i32(a,uint32(g)+8)
j=W
goto d
t:Z= *(*int32)(unsafe.Add(a,_consts[69]))
p=Z+d<<2
t=d
A: *_i32(a,uint32(p))= -1
u=t+1
aa= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(u)<uint32(aa){p=p+4
t=u
goto A
}
goto u
v:Fn10016(m,i,c+8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+16)
ae= *_i32(a,uint32(c)+8)
Fn10019(m,f,r,ad,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(c)+16)
Fn38023(m,ag)
a=m.M
goto w
x:Fn38023(m,x)
a=m.M
goto y
z:Fn38023(m,f)
a=m.M
goto e
m:aj=int32(*_u8(a,uint32(b)+58))
if aj!=0{goto b
}
B= *(*int32)(unsafe.Add(a,_consts[70]))
if B==0{goto b
}
ak= *(*int32)(unsafe.Add(a,_consts[71]))
C= *_i32(a,uint32(ak)+24)
if C!=0{goto B
}
C:am=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if am!=1{goto b
}
D= *_i32(a,uint32(l0)+8)
if D==0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[71]))
an= *_i32(a,uint32(l0)+12)
ao=int32(*_u8(a,uint32(an)+7))
if ao&1!=0{goto D
}
G= *_i32(a,uint32(E)+28)
if G==0{goto b
}
ar= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[G].(func(*base.Module,int32,int32,int32))(m,ar,b,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:at= *(*int32)(unsafe.Add(a,_consts[61]))
H=at
goto n
B:m.T0[C].(func(*base.Module,int32,int32))(m,B,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto C
D:F= *_i32(a,uint32(E)+32)
if F==0{goto b
}
ap= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[F].(func(*base.Module,int32,int32,int32))(m,ap,b,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
o:k=0
if l1==k{l=k
goto f
}
au=int32(*_u8(a,uint32(b)+53))
if au!=0{l=k
goto f
}
av=int32(*_u8(a,uint32(K)+7))
if av&1!=0{l=k
goto f
}
aw= *_i32(a,uint32(l0)+8)
l=aw
f:Fn10057(m,b,72,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto p
q:ay= *_i32(a,uint32(e)+12)
az= *_i32(a,uint32(e)+8)
aA= *_i32(a,uint32(e)+4)
aB= *_i32(a,uint32(e)+16)
m.T0[aB].(func(*base.Module,int32))(m,ay+az*(aA-1))
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aD-1
goto r
}
func Fn10942(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,K,b,p,q,L,r,N,O,P,j,s,k,Q,R,l int32
var e,S,T,t,U,u,v,V,W,X,w,x,n,y,z,A int32
var Y,Z,o,f,aa,B,ab,C,ac,D,E,F,h,G,ad,g int32
var ae,af,H,ag,I,ah,J,ai,aj,ak,c int32
var i int64
_,_=N,O
d=0
K=m.G0
b=K-128
m.G0=b
if l0==d{goto f
}
i=0
*_i64(a,uint32(b)+104)=i
*_i64(a,uint32(b)+120)=i
*_i64(a,uint32(b)+112)=i
*_i64(a,uint32(b)+96)=i
*_i32(a,uint32(b)+104)=l1
p= *(*int32)(unsafe.Add(a,_consts[73]))
if p!= -1{j=p
goto e
}
q=Fn14016(m,2,5,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if q== -1{goto g
}
N=27830612
*(*int32)(unsafe.Add(a,_consts[73]))=0
O=Fn14042(m,q)
a=m.M
P= *(*int32)(unsafe.Add(a,_consts[73]))
j=P
e:s=0
*_i32(a,uint32(b)+100)=base.B2i32(j!=s)
k=Fn14053(m,l0,s,b+96,b+92)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k!=0{goto h
}
w= *_i32(a,uint32(b)+92)
if w!=0{goto i
}
if l3!=0{goto j
}
*_i32(a,uint32(b))=l0
Fn10898(m,0,2,9523514,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=d
b:m.G0=b+128
return c
f:c=d
goto b
a:return 0
g:r=1
*(*int32)(unsafe.Add(a,_consts[73]))=r
j=r
goto e
h:if 4294967286<=uint32(k){goto k
}
l=8646096
l:if l3!=0{goto m
}
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+48)=l0
Fn10898(m,0,2,8629195,b+48)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=d
goto b
k:R= *_i32(a,uint32(k<<2)+uint32(_consts[74]))
l=R
goto l
m:e= *_i32(a,uint32(l3))
if e==0{goto c
}
S=int32(*_u8(a,uint32(e)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(e))
t=T-1
*_i32(a,uint32(e))=t
if t!=0{goto c
}
Fn11415(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c: *_i32(a,uint32(b)+84)=l
*_i32(a,uint32(b)+80)=l0
u=0
v=Fn13852(m,u,8629195,b+80)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l3))=v
*_i32(a,uint32(b)+64)=v+20
Fn10898(m,0,2,8635152,b- -64)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=u
goto b
i:x=w
n=d
n:y=n+1
z= *_i32(a,uint32(x)+28)
if z!=0{x=z
n=y
goto n
}
A=Fn11465(m,n+2,4,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l2))=A
Z= *_i32(a,uint32(b)+92)
o=A
f=Z
o:aa= *_i32(a,uint32(f)+16)
B=Fn11462(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(o))=B
C= *_i32(a,uint32(f)+16)
if C!=0{goto p
}
q:D=o+4
E= *_i32(a,uint32(f)+28)
if E!=0{o=D
f=E
goto o
}
F= *_i32(a,uint32(b)+92)
if F!=0{goto r
}
s: *_i32(a,uint32(D))=0
c=y
goto b
p:ac= *_i32(a,uint32(f)+20)
base.MemoryCopy(m,B,ac,C)
goto q
r:h=F
t:G= *_i32(a,uint32(h)+28)
ad= *_i32(a,uint32(h)+24)
Fn38023(m,ad)
a=m.M
Fn38023(m,h)
a=m.M
if G!=0{h=G
goto t
}
goto s
j:g= *_i32(a,uint32(l3))
if g==0{goto d
}
ae=int32(*_u8(a,uint32(g)+4))
if ae&64!=0{goto d
}
af= *_i32(a,uint32(g))
H=af-1
*_i32(a,uint32(g))=H
if H!=0{goto d
}
Fn11415(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d: *_i32(a,uint32(b)+32)=l0
I=0
ah= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+36)=ah
J=Fn13852(m,I,9092946,b+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l3))=J
*_i32(a,uint32(b)+16)=J+20
Fn10898(m,0,2,8635152,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=I
goto b
}
func Fn12082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,d,s,t,u,v,g,w,h,x,y,i,z,A,B,C int32
var j,D,E,F,G,H,I,J,K,L,k,N,l,O,P,Q int32
var R,S,T,n,U,V,W,X,c int32
var b,o,f,p float64
var e,q,Y int64
r=m.G0
d=r-16
m.G0=d
s=int32(*_u8(a,uint32(l1)+8))
switch s{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
default:case 5:goto m
case 9:goto n
}
Fn12533(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:c=1
b:m.G0=d+16
return c
d:Fn13315(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
l: *_i64(a,uint32(l2))=1
c=4
goto b
k: *_i64(a,uint32(l2))=0
c=4
goto b
n:O=int32(*_u8(a,uint32(l0)+4))
if O&64==0{goto o
}
p:Q= *_i32(a,uint32(l1))
q= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(d)+8)=q
*_i64(a,uint32(d))=q
Fn13870(m,2,9531794,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(l0)+4))
if S&64==0{goto q
}
f:U= *(*int32)(unsafe.Add(a,_consts[47]))
if U!=0{goto c
}
V= *_i32(a,uint32(l1))
Y= *_i64(a,uint32(V)+8)
*_i64(a,uint32(l2))=Y
c=4
goto b
m:F=int32(*_u8(a,uint32(l0)+4))
if F&64==0{goto r
}
s:b= *_f64(a,uint32(l1))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto t
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto u
}
e=base.I64_trunc_sat_f64_s(b)
g:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto e
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto e
}
if base.F64_eq(b,base.F64_convert_i64_s(e))!=0{goto e
}
Fn13652(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e: *_i64(a,uint32(l2))=e
K=int32(*_u8(a,uint32(l0)+4))
if K&64==0{goto v
}
w:N= *(*int32)(unsafe.Add(a,_consts[47]))
if N!=0{goto x
}
l=4
y:c=l
goto b
h:if i&64==0{goto z
}
A:Fn13870(m,8192,9081252,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(l0)+4))
if B&64==0{goto B
}
C:D= *(*int32)(unsafe.Add(a,_consts[47]))
if D!=0{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l2))=E
c=6
goto b
j:y= *_i32(a,uint32(l0)+4)
i=y
goto h
i:t=int32(*_u8(a,uint32(l0)+4))
if t&64==0{goto D
}
E:Fn12086(m,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
if g&64==0{goto F
}
G:x= *(*int32)(unsafe.Add(a,_consts[47]))
if x==0{i=g
goto h
}
goto c
D:u= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=u+1
goto E
a:return 0
F:w= *_i32(a,uint32(l0))
h=w-1
*_i32(a,uint32(l0))=h
if h==0{goto d
}
goto G
z:z= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=z+1
goto A
B:C= *_i32(a,uint32(l0))
j=C-1
*_i32(a,uint32(l0))=j
if j==0{goto d
}
goto C
r:G= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=G+1
goto s
t:Fn13653(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
goto g
u:Fn13653(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
o=float64(1.8446744073709552e+19)
f=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),o)),b)
if base.F64_lt(f,float64(0))!=0{goto H
}
p=f
I:e=base.I64_trunc_sat_f64_u(p)
goto g
H:p=base.F64_add(f,o)
goto I
v:L= *_i32(a,uint32(l0))
k=L-1
*_i32(a,uint32(l0))=k
if k==0{goto d
}
goto w
x:l=1
goto y
o:P= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=P+1
goto p
q:T= *_i32(a,uint32(l0))
n=T-1
*_i32(a,uint32(l0))=n
if n==0{goto d
}
goto f
goto f
}
func Fn12443(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,c,b,f,y,z,A,B,C,d,D,E,F,G,e,H int32
var i,j,g,I,k,J,K,l,L,n,N,O,o,P,Q,R int32
var S,T,U,h,V,W,X,Y,p,Z,aa,q,ab,ac,ad,ae int32
var r,af,ag,s,ah,ai int32
var aj,ak,t int64
var al,am,u,v,w float64
x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0))=l1
c=l0+x
b= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+16)
switch f-4{case 0:goto f
case 1:goto g
case 2:goto h
default:}
j=int32(*_u8(a,uint32(b)+8))
if j==f{goto i
}
if f==7{goto j
}
Q= *(*int32)(unsafe.Add(a,_consts[75]))
R=Fn13602(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=R
T=int32(*_u8(a,uint32(b)+8))
switch T-1{case 0:goto b
default:case 4:goto k
case 6:goto l
}
c:q=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c))
*_i32(a,uint32(ac)+24)=q
ad= *(*int32)(unsafe.Add(a,_consts[49]))
ae= *_i32(a,uint32(ad)+76)
r=Fn13285(m,q,ae,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(r)+9))
if ag==0{goto b
}
s= *_i32(a,uint32(r))
ah= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ah+1
b:ai= *_i32(a,uint32(l0))
return ai+28
h:C=int32(*_u8(a,uint32(b)+8))
if C==6{goto m
}
F=Fn13655(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=F
d: *_i32(a,uint32(c))=e
H= *_i32(a,uint32(e)+4)
if H&64!=0{goto n
}
i=262
o: *_i32(a,uint32(c)+8)=i
goto b
g:A=int32(*_u8(a,uint32(b)+8))
if A==5{goto p
}
am=Fn13654(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
u=am
q: *_i32(a,uint32(c)+8)=5
*_f64(a,uint32(c))=u
goto b
f:y=int32(*_u8(a,uint32(b)+8))
if y==4{goto r
}
ak=Fn13641(m,b,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
t=ak
s: *_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=t
goto b
r:aj= *_i64(a,uint32(b))
t=aj
goto s
a:return 0
p:al= *_f64(a,uint32(b))
u=al
goto q
m:d= *_i32(a,uint32(b))
D=int32(*_u8(a,uint32(d)+4))
if D&64!=0{e=d
goto d
}
E= *_i32(a,uint32(d))
*_i32(a,uint32(d))=E+1
e=d
goto d
n:i=6
goto o
i:g= *_i32(a,uint32(b))
I= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=k
*_i32(a,uint32(c)+4)=I
*_i32(a,uint32(c))=g
if k&65280==0{goto b
}
J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto b
j:switch j-1{case 0:goto t
default:case 4:goto u
}
e:l=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=l
n=Fn13300(m,l,0,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(n)+9))
if O==0{goto b
}
o= *_i32(a,uint32(n))
P= *_i32(a,uint32(o))
*_i32(a,uint32(o))=P+1
goto b
t: *_i32(a,uint32(c)+8)=7
*_i32(a,uint32(c))=23707240
goto b
u:v= *_f64(a,uint32(b))
if base.F64_eq(v,v)!=0{goto e
}
Fn13644(m,7)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
k:w= *_f64(a,uint32(b))
if base.F64_eq(w,w)!=0{goto c
}
Fn13644(m,8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
l:U= *_i32(a,uint32(b))
h=Fn13344(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(h)+4))
if W&64!=0{goto v
}
p=h
w:Z= *_i32(a,uint32(c))
*_i32(a,uint32(Z)+24)=p
goto b
v:X=Fn13279(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=X
goto w
}
func Fn12515(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,e,R,S,f,c,w,g,o,l,T,p,q,k,x,r int32
var y,z,A,s,U,B,C,D,V,i,W,X,Y,Z,E,aa int32
var F,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,j,an,ao int32
var ap,aq,ar,as,G,at,H,au,av,aw,ax,ay,az,aA,I int32
var J,t,K,u,n,aB,aC,h,L,aD,d,N int64
var b,O,v,P float64
_,_=ap,ay
Q=m.G0
e=Q-32
m.G0=e
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+8)
S= *_i32(a,uint32(l1)+4)
f=l0+S
c=l0+R
h:w=int32(*_u8(a,uint32(c)+8))
if w!=6{goto i
}
g= *_i32(a,uint32(c))
o=int32(*_i8(a,uint32(g)+20))
if 57<o{j=g
goto c
}
l= *_i32(a,uint32(g)+16)
if o<=47{goto j
}
k:p=g+20
q=e+24
k=0
x=int32(*_u8(a,uint32(p)))
r=base.B2i32(x==45)
y=p+r
J=int64(*_i8(a,uint32(y)))
if base.B2i32(1<uint32(l))&base.B2i32(J==48)!=0{i=k
goto d
}
if 19<l-r{i=k
goto d
}
t=J-48
*_i64(a,uint32(q))=t
if x==45{goto l
}
z=1
m:if l!=z{goto n
}
n=t
o:V=int32(*_u8(a,uint32(p)))
if V==45{goto p
}
if n<0{i=k
goto d
}
q:i=1
d:if i==0{j=g
goto c
}
aB= *_i64(a,uint32(e)+24)
N=aB
r:aw= *_i32(a,uint32(l1)+12)
ax= *_i32(a,uint32(l0+aw))
ay=Fn13303(m,ax,N,f)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e:aA= *_i32(a,uint32(l0))
I=aA+28
s:m.G0=e+32
return I
b: *_i64(a,uint32(e)+24)=d
N=d
goto r
t:Fn12533(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(f)+9))
if as==0{goto e
}
G= *_i32(a,uint32(f))
at= *_i32(a,uint32(G))
H=at-1
*_i32(a,uint32(G))=H
if H!=0{goto e
}
au= *_i32(a,uint32(f))
Fn13802(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
c:an= *_i32(a,uint32(l1)+12)
ao= *_i32(a,uint32(l0+an))
ap=Fn13286(m,ao,j,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
u:Fn12086(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[45]))
j=am
goto c
v:ai= *_i32(a,uint32(c))
L= *_i64(a,uint32(ai)+8)
*_i64(a,uint32(e)+8)=L
*_i64(a,uint32(e))=L
Fn13870(m,2,9531794,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(c))
aD= *_i64(a,uint32(ak)+8)
d=aD
goto b
w:d=1
goto b
x:d=0
goto b
y:b= *_f64(a,uint32(c))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto z
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto A
}
h=base.I64_trunc_sat_f64_s(b)
f:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{d=h
goto b
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{d=h
goto b
}
if base.F64_eq(b,base.F64_convert_i64_s(h))!=0{d=h
goto b
}
Fn13652(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=h
goto b
B:Fn13870(m,8192,9081252,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[47]))
if Y!=0{goto C
}
ae= *(*int32)(unsafe.Add(a,_consts[45]))
j=ae
goto c
D:W= *_i32(a,uint32(c))
c=W+8
goto h
E:aC= *_i64(a,uint32(c))
d=aC
goto b
i:switch w{case 0:goto u
case 1:goto B
case 2:goto x
case 3:goto w
case 4:goto E
case 5:goto y
default:goto t
case 9:goto v
case 10:goto D
}
j:if o!=45{j=g
goto c
}
T=int32(*_u8(a,uint32(g)+21))
if uint32((T-58)&255)<246{j=g
goto c
}
goto k
l:z=2
goto m
n:A=r^ -1+l
K=t
s=y+1
F:U=int32(*_u8(a,uint32(s)))
B=U-48
if 9<uint32(B&255){i=k
goto d
}
u=K*10+base.I64_extend_i32_u(B)&255
*_i64(a,uint32(q))=u
C=1
D=A-C
if D!=0{A=D
K=u
s=s+C
goto F
}
n=u
goto o
p:if n-1<0{i=k
goto d
}
*_i64(a,uint32(q))=0-n
goto q
a:return 0
C:Z=int32(*_u8(a,uint32(f)+9))
if Z==0{goto g
}
E= *_i32(a,uint32(f))
aa= *_i32(a,uint32(E))
F=aa-1
*_i32(a,uint32(E))=F
if F!=0{goto g
}
ab= *_i32(a,uint32(f))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g:ad= *_i32(a,uint32(l0))
I=ad
goto s
z:Fn13653(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=0
goto f
A:Fn13653(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
O=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),O)),b)
if base.F64_lt(v,float64(0))!=0{goto G
}
P=v
H:h=base.I64_trunc_sat_f64_u(P)
goto f
G:P=base.F64_add(v,O)
goto H
}
func Fn12653(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,H,I,f,o,p,J,q,r,K,g,L,N,h,O int32
var P,Q,c,s,R,S,T,b,U,V,W,t,X,Y,u,v int32
var w,Z,i,x,aa,e,ab,y,ac,ad,d,z,ae,af,j,k int32
var ag,A,ah,ai,l,aj,B,ak,C,al,am,an,n,ao,D,ap int32
var E,aq,ar,as,at int32
var au,av int64
F=m.G0
G=m.G4
if F-G<65536{goto i
}
H=m.G0
m.G0=H-32
*_i32(a,uint32(l0))=l1
I= *_i32(a,uint32(l1)+4)
f=l0+I
o=int32(*_u8(a,uint32(f)+8))
if o!=8{goto j
}
q=f
k:r= *_i32(a,uint32(q))
K= *_i32(a,uint32(l1)+8)
g=l0+K
L=int32(*_u8(a,uint32(g)+8))
if L==6{goto l
}
h=Fn13649(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if h!=0{c=h
s=h
goto d
}
P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+P)+8)=0
a:ai= *_i32(a,uint32(l1)+8)
l=l0+ai
aj=int32(*_u8(a,uint32(l)+9))
if aj==0{goto e
}
B= *_i32(a,uint32(l))
ak= *_i32(a,uint32(B))
C=ak-1
*_i32(a,uint32(B))=C
if C!=0{goto e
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
D= *_i32(a,uint32(n))
ap= *_i32(a,uint32(D))
E=ap-1
*_i32(a,uint32(D))=E
if E!=0{goto f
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
i:base.Wasm_trap_unreachable()
for{}
d:R= *_i32(a,uint32(l1)+12)
S= *_i32(a,uint32(r)+20)
T= *_i32(a,uint32(S)+20)
b=m.T0[T].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,r,s,3,0,l0+R)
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
t=W-1
*_i32(a,uint32(c))=t
if t!=0{goto c
}
Fn11415(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c:Y= *_i32(a,uint32(l1)+12)
if l0+Y!=b{goto m
}
ad=int32(*_u8(a,uint32(b)+8))
if ad!=10{goto a
}
d= *_i32(a,uint32(b))
z= *_i32(a,uint32(d))
if z==1{goto n
}
*_i32(a,uint32(d))=z-1
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
ag= *_i32(a,uint32(j)+12)
A= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=ag
*_i32(a,uint32(b))=k
if A&65280==0{goto a
}
ah= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ah+1
goto a
g:Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=1
goto a
j:if o!=10{goto g
}
p= *_i32(a,uint32(f))
J=int32(*_u8(a,uint32(p)+16))
if J!=8{goto g
}
q=p+8
goto k
l:N= *_i32(a,uint32(g))
c=0
s=N
goto d
b:return 0
m:u= *_i32(a,uint32(b)+8)
if u&65280==0{e=b
goto h
}
if u&255==10{goto o
}
i=b
p:x= *_i32(a,uint32(i))
aa= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aa+1
e=i
h:au= *_i64(a,uint32(e))
ab= *_i32(a,uint32(l1)+12)
y=l0+ab
ac= *_i32(a,uint32(e)+8)
*_i32(a,uint32(y)+8)=ac
*_i64(a,uint32(y))=au
goto a
o:v= *_i32(a,uint32(b))
w=v+8
Z=int32(*_u8(a,uint32(v)+17))
if Z==0{e=w
goto h
}
i=w
goto p
n:av= *_i64(a,uint32(d)+8)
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
func Fn12709(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,b,y,c,R,S,T,e,U,o,f,V,d int32
var z,A,W,p,X,Y,Z,aa,ab,q,ac,r,ad,B,ae,af int32
var ag,ah,g,C,ai,D,aj,s,i,t,ak,E,u,F,j,k int32
var G,al,am,H,v,I,w,l,J,an,ao,x,ap,aq,ar,h int32
var as,at,n,au,av,aw,ax,ay,K,az,aA int32
var L,aB,aC int64
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0))=l1
Q= *_i32(a,uint32(l1)+12)
b=l0+Q
y= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(c)+16)
S= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(l1)+16)
e=S+T
U= *_i32(a,uint32(e))
if R==U{goto i
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:J= *_i32(a,uint32(y))
an= *_i32(a,uint32(c)+20)
ao= *_i32(a,uint32(an)+36)
x=m.T0[ao].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,J,5,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if x==0{goto j
}
ay=int32(*_u8(a,uint32(x)+8))
switch ay{case 0:goto k
default:K=x
case 15:goto l
}
m: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=K
a:az= *_i32(a,uint32(l0))
aA=m.G0
m.G0=aA+32
return az+28
h:base.Wasm_trap_unreachable()
for{}
i:o= *_i32(a,uint32(e)+4)
if 16<=o{goto n
}
if 0<o{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
C= *_i32(a,uint32(g))
if 2<=uint32(C){goto o
}
s=g
p:i= *_i32(a,uint32(y))
t= *_i32(a,uint32(s)+16)
ak= *_i32(a,uint32(s)+12)
L= *_i64(a,uint32(i)+8)
E= *_i32(a,uint32(t+(ak|base.I32_wrap_i64(L))<<2))
if E== -1{goto q
}
u=E+t
F= *_i32(a,uint32(u)+24)
if F==i{w=u
goto e
}
j=u
k=F
r:aB= *_i64(a,uint32(j)+16)
if aB!=L{goto d
}
if k==0{goto d
}
G= *_i32(a,uint32(k)+16)
al= *_i32(a,uint32(i)+16)
if G!=al{goto d
}
am=Fn37983(m,k+20,i+20,G)
a=m.M
if am==0{w=j
goto e
}
d:H= *_i32(a,uint32(j)+12)
if H== -1{goto s
}
v=H+t
I= *_i32(a,uint32(v)+24)
if I!=i{j=v
k=I
goto r
}
w=v
e:l=w
f:if l==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
goto a
n:f=o+c
V=int32(*_u8(a,uint32(f)+8))
if V==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
z= *_i32(a,uint32(d)+4)
if z&7296==0{goto a
}
if z&128==0{goto t
}
u:ac=int32(*_u8(a,uint32(f)+8))
if ac==8{goto v
}
af=int32(*_u8(a,uint32(d)+4))
if af&128!=0{goto w
}
Fn12056(m,d,8411317)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
x: *_i32(a,uint32(b)+8)=15
goto a
t:A= *(*int32)(unsafe.Add(a,_consts[76]))
if A==0{goto y
}
p=A
z:X= *_i32(a,uint32(d)+20)
if p==X{goto A
}
Y=int32(*_u8(a,uint32(d)+5))
if Y&8==0{goto B
}
Z= *_i32(a,uint32(d)+32)
aa= *_i32(a,uint32(Z)+20)
ab=Fn13547(m,aa,p)
a=m.M
q=ab
g:if q!=0{goto a
}
goto u
y:W=Fn12017(m)
a=m.M
p=W
goto z
A:q=1
goto g
B:q=0
goto g
v:r= *_i32(a,uint32(f))
ad= *_i32(a,uint32(f)+4)
B= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=r
if B&65280==0{goto a
}
ae= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ae+1
goto a
w:Fn12054(m,d)
a=m.M
ag=m.ExcPending
if ag==0{goto x
}
b:return 0
o:ai=int32(*_u8(a,uint32(g)+4))
if ai&64==0{goto C
}
D:D=Fn13279(m,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(c)+24)=D
s=D
goto p
C: *_i32(a,uint32(g))=C-1
goto D
q:l=0
goto f
s:l=0
goto f
j:aq= *_i32(a,uint32(c)+20)
ar= *_i32(a,uint32(aq)+20)
h=m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,J,5,e,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if b==h{goto E
}
ax= *(*int32)(unsafe.Add(a,_consts[47]))
if ax==0{K=h
goto m
}
*_i32(a,uint32(b)+8)=15
goto a
E:at=int32(*_u8(a,uint32(h)+8))
if at!=10{goto a
}
n= *_i32(a,uint32(h))
au= *_i32(a,uint32(n))
if au!=1{goto a
}
aC= *_i64(a,uint32(n)+8)
av= *_i32(a,uint32(n)+16)
*_i32(a,uint32(h)+8)=av
*_i64(a,uint32(h))=aC
Fn11458(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto a
k: *_i32(a,uint32(b)+8)=1
goto a
l: *_i32(a,uint32(b)+8)=15
goto a
}
func Fn12778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,e,N,O,P,Q,R,j,k,S,s,l,t,g,h,u int32
var T,U,v,n,w,o,d,V,W,X,i,Y,x,Z,aa,y int32
var b,z,ab,ac,A,B,p,ad,ae,af,ag,ah,ai,aj,ak,al int32
var c,f,am,an,C,ao,D,ap,aq,E,F,ar,as,at,G,H int32
var au,I,av,aw,q int32
var J,ax,ay,az int64
var r,aA,K float64
_,_,_=P,ap,as
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(L))
N=int32(*_u8(a,uint32(l1)+16))
if N&10!=0{goto j
}
O=int32(*_u8(a,uint32(l0)+26))
if O&16==0{goto k
}
l:R= *_i32(a,uint32(l0)+36)
j=R
m:k= *_i32(a,uint32(j)+16)
S= *_i32(a,uint32(j)+12)
J= *_i64(a,uint32(e)+8)
s= *_i32(a,uint32(k+(S|base.I32_wrap_i64(J))<<2))
if s== -1{goto n
}
l=s+k
t= *_i32(a,uint32(l)+24)
if t==e{o=l
goto e
}
g=l
h=t
o:ax= *_i64(a,uint32(g)+16)
if ax!=J{goto c
}
if h==0{goto c
}
u= *_i32(a,uint32(h)+16)
T= *_i32(a,uint32(e)+16)
if u!=T{goto c
}
U=Fn37983(m,h+20,e+20,u)
a=m.M
if U==0{o=g
goto e
}
c:v= *_i32(a,uint32(g)+12)
if v== -1{goto p
}
n=v+k
w= *_i32(a,uint32(n)+24)
if w!=e{g=n
h=w
goto o
}
o=n
e:d=o
f:if d==0{goto q
}
W=int32(*_u8(a,uint32(d)+8))
if W==12{goto r
}
i=d
s:Y=int32(*_u8(a,uint32(l1)+16))
if Y&1==0{goto t
}
b=i
u:z=int32(*_u8(a,uint32(b)+8))
if base.B2i32(z!=10)==0{goto v
}
switch z-3{case 0:goto b
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
default:}
C:c=0
a:f=c^1
g:am= *(*int32)(unsafe.Add(a,_consts[47]))
if am!=0{goto D
}
C=int32(*_u8(a,uint32(l1)+27))
if C!=18{goto E
}
if f&1!=0{goto F
}
ap=27830836
aq= *(*int32)(unsafe.Add(a,_consts[77]))
E=aq-1
*(*int32)(unsafe.Add(a,_consts[77]))=E
F= *_i32(a,uint32(l1)+36)
if E==0{goto G
}
H:ar=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if ar==1{I=F
goto h
}
q=F
i:return q
j:j=28089216
goto m
k:P=Fn12041(m)
a=m.M
Q=m.ExcPending
if Q==0{goto l
}
d:return 0
n:d=0
goto f
p:d=0
goto f
q:V= *_i32(a,uint32(l1)+16)
f=V
goto g
r:X= *_i32(a,uint32(d))
i=X
goto s
t:x=int32(*_u8(a,uint32(i)+8))
if x==10{goto I
}
y=x
J:f=base.B2i32(1<uint32(y&255))
goto g
I:Z= *_i32(a,uint32(i))
aa=int32(*_u8(a,uint32(Z)+16))
y=aa
goto J
v:ab= *_i32(a,uint32(b))
b=ab+8
goto u
B:al= *_i32(a,uint32(b))
az= *_i64(a,uint32(al)+8)
c=base.B2i32(az!=0)
goto a
A:ag= *_i32(a,uint32(b))
ah= *_i32(a,uint32(ag)+20)
ai= *_i32(a,uint32(ah)+72)
if ai==3658{goto K
}
aj=Fn13669(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
c=aj
goto a
z:ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(ae)+24)
c=base.B2i32(af!=0)
goto a
b:c=1
goto a
y:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+16)
if 1<uint32(B){goto b
}
p=0
if B==p{c=p
goto a
}
ad=int32(*_u8(a,uint32(A)+20))
if ad==48{c=p
goto a
}
goto b
x:r= *_f64(a,uint32(b))
if base.F64_ne(r,r)!=0{goto L
}
K=r
M:if base.F64_ne(K,float64(0))!=0{goto b
}
goto C
w:ay= *_i64(a,uint32(b))
c=base.B2i32(ay!=0)
goto a
L:Fn13644(m,18)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
aA= *_f64(a,uint32(b))
K=aA
goto M
K:c=1
goto a
D:an= *_i32(a,uint32(l0))
return an
h:av=Fn12112(m,l0,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto d
}
q=av
goto i
N:if f&1==0{goto O
}
as=27830836
at= *(*int32)(unsafe.Add(a,_consts[77]))
G=at-1
*(*int32)(unsafe.Add(a,_consts[77]))=G
H= *_i32(a,uint32(l1)+36)
if G==0{goto P
}
Q:au=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if au!=1{q=H
goto i
}
I=H
goto h
E:if C==34{goto N
}
ao= *_i32(a,uint32(l1)+12)
if f&1!=0{goto R
}
D=2
S: *_i32(a,uint32(l0+ao)+8)=D
return l1+28
R:D=3
goto S
F:return l1+56
G: *(*int32)(unsafe.Add(a,_consts[77]))=65536
m.Gophper.Yield(m)
a=m.M
goto H
O:return l1+56
P: *(*int32)(unsafe.Add(a,_consts[77]))=65536
m.Gophper.Yield(m)
a=m.M
goto Q
}
func Fn12927(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,x,y,z,A,B,C,e,k,D,E,F,c,l,G,H int32
var g,I,n,J,o,K,L,d,N,O,p,P,h,Q,q,R int32
var r,S,T,f,i,U,s,V,W,j,X,t,Y,u,Z,aa int32
var ab,ac,v int32
var ad,ae,af,w int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
x=int32(*_u8(a,uint32(b)+204))
if x&2!=0{goto d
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
C= *_i32(a,uint32(l1)+4)
e=l0+C
k=int32(*_u8(a,uint32(e)+8))
D= *_i32(a,uint32(l0)+12)
E=int32(*_u8(a,uint32(D)+5))
if E&16!=0{goto e
}
f= *_i32(a,uint32(e))
if k&255==10{goto f
}
ae= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b)+60)=ae
*_i32(a,uint32(b)+56)=f
b: *_i32(a,uint32(b)+80)=4
af= *_i64(a,uint32(b)+112)
w=af+1
*_i64(a,uint32(b)+72)=w
*_i64(a,uint32(b)+112)=w
ab=int32(*_u8(a,uint32(l1)+27))
if ab!=0{goto g
}
*_i32(a,uint32(b)+104)=0
h: *_i32(a,uint32(l0))=l1
return 1
d:y=Fn12917(m,l0,l1)
a=m.M
z=m.ExcPending
if z==0{return y
}
a:return 0
e:if k&255==12{goto i
}
c=e
j:l=int32(*_u8(a,uint32(c)+8))
G= *_i32(a,uint32(l1)+16)
if G==1{goto k
}
if l&255!=10{goto l
}
m:o= *_i32(a,uint32(c))
K= *_i32(a,uint32(o))
*_i32(a,uint32(o))=K+1
L= *_i32(a,uint32(c))
p=L
n: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=p
c:P= *_i32(a,uint32(l1)+4)
h=l0+P
Q=int32(*_u8(a,uint32(h)+9))
if Q==0{goto b
}
q= *_i32(a,uint32(h))
R= *_i32(a,uint32(q))
r=R-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
S= *_i32(a,uint32(h))
Fn13802(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
i:F= *_i32(a,uint32(e))
c=F
goto j
l:d=Fn11437(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(d))=111669149698
ad= *_i64(a,uint32(c))
O= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=O
*_i64(a,uint32(d)+8)=ad
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
p=d
goto n
k:if l&255==10{goto m
}
Fn13870(m,8,8990232,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g= *_i32(a,uint32(c))
I= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=n
*_i32(a,uint32(b)+60)=I
*_i32(a,uint32(b)+56)=g
if n&65280==0{goto c
}
J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto c
f:i= *_i32(a,uint32(f)+8)
U= *_i32(a,uint32(f)+12)
s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+64)=s
*_i32(a,uint32(b)+60)=U
*_i32(a,uint32(b)+56)=i
if s&65280!=0{goto o
}
p:W= *_i32(a,uint32(l1)+4)
j=l0+W
X=int32(*_u8(a,uint32(j)+9))
if X==0{goto b
}
t= *_i32(a,uint32(j))
Y= *_i32(a,uint32(t))
u=Y-1
*_i32(a,uint32(t))=u
if u!=0{goto b
}
Z= *_i32(a,uint32(j))
Fn13802(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
o:V= *_i32(a,uint32(i))
*_i32(a,uint32(i))=V+1
goto p
g:ac= *_i32(a,uint32(l1)+12)
v=l0+ac
*_i32(a,uint32(b)+104)=v
*_i32(a,uint32(v)+8)=1
goto h
}
func Fn12936(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,A,B,C,D,E,n,c,g,F,G,o,H,I,d,J int32
var K,p,L,N,e,q,h,i,O,r,P,Q,R,s,S,t int32
var u,v,T,U,j,w,V,f,k,W,l,X,Y,x,Z,aa int32
var y int32
var ab,ac,z,ad int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
A=int32(*_u8(a,uint32(b)+204))
if A&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn13803(m,b+72)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
c=l0+n
g=int32(*_u8(a,uint32(c)+8))
F= *_i32(a,uint32(l0)+12)
G=int32(*_u8(a,uint32(F)+5))
if G&16!=0{goto e
}
if g==0{goto f
}
e=c
q=g
g:if q&255==10{goto h
}
ac= *_i64(a,uint32(e))
Q= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+64)=Q
*_i64(a,uint32(b)+56)=ac
R=int32(*_u8(a,uint32(e)+9))
if R==0{goto b
}
s= *_i32(a,uint32(e))
S= *_i32(a,uint32(s))
*_i32(a,uint32(s))=S+1
b:t= *_i32(a,uint32(l1)+8)
u=l0+t
v=int32(*_u8(a,uint32(u)+8))
if v==0{goto i
}
j=u
w=v
j:if w&255==10{goto k
}
f=j
l:k= *_i32(a,uint32(f))
W= *_i32(a,uint32(f)+4)
l= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+80)=l
*_i32(a,uint32(b)+76)=W
*_i32(a,uint32(b)+72)=k
if l&65280!=0{goto m
}
x=l
n:if x&255!=4{goto c
}
z= *_i64(a,uint32(b)+72)
ad= *_i64(a,uint32(b)+112)
if z<=ad{goto c
}
*_i64(a,uint32(b)+112)=z
c:Z=int32(*_u8(a,uint32(l1)+27))
if Z!=0{goto o
}
*_i32(a,uint32(b)+104)=0
p: *_i32(a,uint32(l0))=l1
return 1
d:B=Fn12917(m,l0,l1)
a=m.M
C=m.ExcPending
if C==0{return B
}
a:return 0
e:switch g{case 0:goto q
default:case 10:goto r
}
s:d=Fn11437(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
K= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=778
ab= *_i64(a,uint32(c))
*_i32(a,uint32(c))=d
*_i32(a,uint32(d)+16)=K
*_i64(a,uint32(d)+8)=ab
p=d
t: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=p
goto b
q: *_i32(a,uint32(c)+8)=1
goto s
r:o= *_i32(a,uint32(c))
H= *_i32(a,uint32(o))
*_i32(a,uint32(o))=H+1
I= *_i32(a,uint32(c))
p=I
goto t
f:Fn12090(m,n,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
e=28089048
q=N
goto g
h:h= *_i32(a,uint32(e))
i= *_i32(a,uint32(h)+8)
O= *_i32(a,uint32(h)+12)
r= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+64)=r
*_i32(a,uint32(b)+60)=O
*_i32(a,uint32(b)+56)=i
if r&65280==0{goto b
}
P= *_i32(a,uint32(i))
*_i32(a,uint32(i))=P+1
goto b
i:Fn12090(m,t,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
j=28089048
w=U
goto j
k:V= *_i32(a,uint32(j))
f=V+8
goto l
m:X= *_i32(a,uint32(k))
*_i32(a,uint32(k))=X+1
Y=int32(*_u8(a,uint32(b)+80))
x=Y
goto n
o:aa= *_i32(a,uint32(l1)+12)
y=l0+aa
*_i32(a,uint32(b)+104)=y
*_i32(a,uint32(y)+8)=1
goto p
}
func Fn13479(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,p,f,q,r,s,t,u,v,w,x,y,z,A int32
var B,C,D,E,F,G,c,H,I,J,g,K,L,d,h,N int32
var i,j,O,P,Q,e,R,k,S int32
var T,U,V,W,X,Y,Z,aa,ab,l,ac,ad,ae,af,ag int64
_,_,_,_,_,_,_=q,t,u,v,x,y,A
n=m.G0
b=n-160
m.G0=b
*_i32(a,uint32(b)+144)=l0
o=int32(*_u8(a,uint32(l0)+4))
if o&64==0{goto c
}
f=6
d:q=28088613
r=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
s=1
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(s)
*_i32(a,uint32(b)+152)=f
T= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(b)+8)=T
U= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(b)+16)=U
V= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+24)=V
t=28094044
W= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+36)=W
X= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(b)+44)=X
*(*int32)(unsafe.Add(a,_consts[86]))=0
*(*int64)(unsafe.Add(a,_consts[87]))=0
*(*int32)(unsafe.Add(a,_consts[84]))=4
Y= *(*int64)(unsafe.Add(a,_consts[88]))
*_i64(a,uint32(b)+80)=Y
u=28094080
Z= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(b)+72)=Z
*(*int32)(unsafe.Add(a,_consts[90]))=0
*(*int64)(unsafe.Add(a,_consts[91]))=0
*(*int32)(unsafe.Add(a,_consts[89]))=8
v=28094076
w= *(*int32)(unsafe.Add(a,_consts[92]))
*_i32(a,uint32(b)+68)=w
x=28094068
aa= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(b)+60)=aa
y=28094060
ab= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(b)+52)=ab
z=0
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(z)
l=0
*(*int64)(unsafe.Add(a,_consts[93]))=l
*(*int64)(unsafe.Add(a,_consts[94]))=l
A=28088588
ac= *(*int64)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=0
B= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b)+88)=B
C= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(b)+32)=C
D= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(b)+100)=D
ad= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(b)+104)=ad
ae= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(b)+112)=ae
af= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+120)=af
ag= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b)+128)=ag
E= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(b)+136)=E
*_i64(a,uint32(b)+92)=base.I64_rotl(ac,int64(32))
F= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(b)+140)=F
Fn13480(m,b+144,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[103]))=0
c=Fn11454(m,32768)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+8)=0
*(*int32)(unsafe.Add(a,_consts[104]))=c
*(*int32)(unsafe.Add(a,_consts[97]))=8
*_i32(a,uint32(c)+4)=c+32768
*_i32(a,uint32(c))=c+16
I=Fn13464(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[103]))
if I!=0{goto e
}
j=g
f:O= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(l1))=O
Fn13469(m,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(r)
Q=int32(*_u8(a,uint32(b)+153))
if Q==0{goto b
}
e= *_i32(a,uint32(b)+144)
R= *_i32(a,uint32(e))
k=R-1
*_i32(a,uint32(e))=k
if k!=0{goto b
}
Fn11415(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+160
return j
c:p= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=p+1
f=262
goto d
a:return 0
e:Fn11670(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[104]))
d=L
g:h= *_i32(a,uint32(d)+8)
Fn11415(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if h!=0{d=h
goto g
}
i=0
*(*int32)(unsafe.Add(a,_consts[103]))=i
j=i
goto f
}
func Fn13579(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,j,k,aV,i,aW,aX,ab,b,l,ac,ad,ae,y,z,aY int32
var aZ,af,ag,a0,A,a1,ah,B,a2,ai,C,aj,n,o,ak,a3 int32
var a4,al,D,am,E,p,a5,an,a6,ao,g,F,a7,ap,G,aq int32
var q,r,ar,a8,a9,as,H,at,I,s,au,e,J,av,c,ba int32
var aw,K,L,N,bb,ax,d,bc,ay,az,t,aA,u,aB,aC,O int32
var bd,aD,P,aE,v,w,aF,be,bf,aG,Q,aH,R,x,S,bg int32
var bh,h,aI,aJ,aK,aL,T,U,aM,V,aN,bi,aO,bj,aP,bk int32
var f,bl,bm,aQ,bn,W,bo,aR,bp,bq int32
var aS,br,bs,X,bt,aT,bu,bv,Y,bw,aU,bx,by,Z,bz int64
_,_,_=br,bu,bx
aa=0
j=m.G0
k= *_i32(a,uint32(l0))
if l2==aa{goto t
}
an=k+16
a6= *_i32(a,uint32(k)+16)
ao=a6+48
g= *_i32(a,uint32(l2))
aT= *_i64(a,uint32(g)+8)
if aT==0{goto u
}
Y=aT
v:F= *_i32(a,uint32(ao)+16)
a7= *_i32(a,uint32(ao)+12)
ap= *_i32(a,uint32(F+(a7|base.I32_wrap_i64(Y))<<2))
if ap== -1{goto w
}
G=ap+F
aq= *_i32(a,uint32(G)+24)
if aq==g{I=G
goto h
}
q=G
r=aq
x:bw= *_i64(a,uint32(q)+16)
if bw!=Y{goto d
}
if r==0{goto d
}
ar= *_i32(a,uint32(r)+16)
a8= *_i32(a,uint32(g)+16)
if ar!=a8{goto d
}
a9=Fn37983(m,r+20,g+20,ar)
a=m.M
if a9==0{I=q
goto h
}
d:as= *_i32(a,uint32(q)+12)
if as== -1{goto y
}
H=as+F
at= *_i32(a,uint32(H)+24)
if at!=g{q=H
r=at
goto x
}
I=H
h:s=I
i:if s==0{W=an
goto e
}
au=s
e=g
J=an
av=aa
z:c= *_i32(a,uint32(au))
ba=int32(*_u8(a,uint32(c)+4))
if ba&14==0{goto A
}
aw= *(*int32)(unsafe.Add(a,_consts[50]))
if aw!=0{goto B
}
C:d=0
j:bc= *_i32(a,uint32(c)+12)
if d==bc{goto D
}
ay= *_i32(a,uint32(c)+4)
if ay&8==0{aJ=ay
goto k
}
az= *_i32(a,uint32(J))
t=0
if d==t{h=t
goto c
}
if az==d{h=t
goto c
}
aA=az
E:u= *_i32(a,uint32(aA)+8)
if u!=d{goto F
}
aB=0
G:if aB!=0{aA=u
goto E
}
if u==0{h=t
goto c
}
aC=d+48
aU= *_i64(a,uint32(e)+8)
if aU==0{goto H
}
Z=aU
I:O= *_i32(a,uint32(aC)+16)
bd= *_i32(a,uint32(aC)+12)
aD= *_i32(a,uint32(O+(bd|base.I32_wrap_i64(Z))<<2))
if aD== -1{goto J
}
P=aD+O
aE= *_i32(a,uint32(P)+24)
if aE==e{R=P
goto l
}
v=P
w=aE
K:bz= *_i64(a,uint32(v)+16)
if bz!=Z{goto f
}
if w==0{goto f
}
aF= *_i32(a,uint32(w)+16)
be= *_i32(a,uint32(e)+16)
if aF!=be{goto f
}
bf=Fn37983(m,w+20,e+20,aF)
a=m.M
if bf==0{R=v
goto l
}
f:aG= *_i32(a,uint32(v)+12)
if aG== -1{goto L
}
Q=aG+O
aH= *_i32(a,uint32(Q)+24)
if aH!=e{v=Q
w=aH
goto K
}
R=Q
l:x=R
m:if x==0{goto n
}
S= *_i32(a,uint32(x))
bg=int32(*_u8(a,uint32(S)+4))
if bg&4==0{goto n
}
bh= *_i32(a,uint32(S)+12)
if bh==d{h=S
goto c
}
n:h=0
c:if h!=0{f=h
goto a
}
aI= *_i32(a,uint32(c)+4)
if aI&1==0{aJ=aI
goto k
}
f=c
a:bl=int32(*_u8(a,uint32(f)+4))
if bl&64==0{aQ=f
goto M
}
Fn13578(m,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
o:aQ=0
M:if l2!=0{goto p
}
if av==0{goto p
}
Fn11415(m,e)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
p:m.G0=j
return aQ
e:bo= *_i32(a,uint32(W))
aR= *_i32(a,uint32(bo)+256)
if aR==0{goto N
}
bp=Fn13572(m,aR,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
m.G0=j
return bp
t:aV= *_i32(a,uint32(l1)+16)
i=(aV+28)& -8
if 32769<=uint32(i){goto O
}
ab=j-(i+15)&-16
m.G0=ab
b=ab
P: *_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=l
ac=20
ad=b+ac
ae=l1+ac
if l!=0{goto Q
}
R:a0=0
*_u8(a,uint32(ad+l))=uint8(a0)
A=k+16
a1= *_i32(a,uint32(k)+16)
ah=a1+48
aS= *_i64(a,uint32(b)+8)
if aS==0{goto S
}
X=aS
T:B= *_i32(a,uint32(ah)+16)
a2= *_i32(a,uint32(ah)+12)
ai= *_i32(a,uint32(B+(a2|base.I32_wrap_i64(X))<<2))
if ai== -1{goto U
}
C=ai+B
aj= *_i32(a,uint32(C)+24)
if aj==b{E=C
goto q
}
n=C
o=aj
V:bt= *_i64(a,uint32(n)+16)
if bt!=X{goto g
}
if o==0{goto g
}
ak= *_i32(a,uint32(o)+16)
a3= *_i32(a,uint32(b)+16)
if ak!=a3{goto g
}
a4=Fn37983(m,o+20,b+20,ak)
a=m.M
if a4==0{E=n
goto q
}
g:al= *_i32(a,uint32(n)+12)
if al== -1{goto W
}
D=al+B
am= *_i32(a,uint32(D)+24)
if am!=b{n=D
o=am
goto V
}
E=D
q:p=E
r:if p!=0{goto X
}
if uint32(i)<32769{W=A
goto e
}
Fn11415(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
W=A
goto e
O:aW=Fn11462(m,i)
a=m.M
aX=m.ExcPending
if aX==0{b=aW
goto P
}
b:return 0
Q:y=ae
z=ad
Y:aY=int32(*_u8(a,uint32(y)))
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[105])))
*_u8(a,uint32(z))=uint8(aZ)
af=1
ag=y+af
if uint32(ag)<uint32(ae+l){y=ag
z=z+af
goto Y
}
goto R
S:br=Fn13772(m,b)
a=m.M
bs= *_i64(a,uint32(b)+8)
X=bs
goto T
U:p=0
goto r
W:p=0
goto r
X:au=p
e=b
J=A
av=base.B2i32(32768<uint32(i))
goto z
u:bu=Fn13772(m,g)
a=m.M
bv= *_i64(a,uint32(g)+8)
Y=bv
goto v
w:s=0
goto i
y:s=0
goto i
A:f=c
goto a
B:K=aw
Z:L= *_i32(a,uint32(K)+12)
if L!=0{goto aa
}
ab:ax= *_i32(a,uint32(K)+32)
if ax!=0{K=ax
goto Z
}
goto C
aa:N= *_i32(a,uint32(L)+12)
bb=int32(*_u8(a,uint32(L)))
if bb!=1{d=N
goto j
}
if N!=0{d=N
goto j
}
goto ab
D:f=c
goto a
k:if aJ&4!=0{goto s
}
aK= *_i32(a,uint32(c)+16)
if aK!=0{goto ac
}
aL=c
ad:T= *_i32(a,uint32(aL)+12)
if T!=0{goto ae
}
af:if d==0{goto s
}
V=d
ag:if V==T{goto ah
}
aN= *_i32(a,uint32(V)+8)
if aN!=0{V=aN
goto ag
}
s:bi= *_i32(a,uint32(J))
aO= *_i32(a,uint32(bi)+256)
if aO==0{goto ai
}
aP=Fn13572(m,aO,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if aP==0{goto o
}
f=aP
goto a
F:aB=u
goto G
H:bx=Fn13772(m,e)
a=m.M
by= *_i64(a,uint32(e)+8)
Z=by
goto I
J:x=0
goto m
L:x=0
goto m
ac:aL=aK
goto ad
ae:U=T
aj:if U==d{goto ak
}
aM= *_i32(a,uint32(U)+8)
if aM!=0{U=aM
goto aj
}
goto af
ak:f=c
goto a
ah:f=c
goto a
ai:Fn13577(m,c,l1,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
goto o
N:m.G0=j
return 0
}
func Fn14452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,D,e,c,o,E,F,p,G,q,r,H,I,s,J int32
var k,l,K,L,N,g,h,i,f,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,t,af,u,ag,v,w int32
var x,y,z,A,j,ah,n,ai,aj,ak,B,C int32
b=l0
d=0
D=m.G0
e=D-16
m.G0=e
*_u16(a,uint32(e)+8)=uint16(d)
*_i64(a,uint32(e))=0
if l1!=0{goto d
}
c=e
e:if uint32(b)<=127{goto f
}
if uint32(b)<=2047{goto g
}
if uint32(b)<=65535{goto h
}
if 2097151<uint32(b){goto i
}
J=int32(uint32(b)>>18)|240
*_u8(a,uint32(c))=uint8(J)
k=63
l=128
K=b&k|l
*_u8(a,uint32(c)+3)=uint8(K)
L=int32(uint32(b)>>6)&k|l
*_u8(a,uint32(c)+2)=uint8(L)
N=int32(uint32(b)>>12)&k|l
*_u8(a,uint32(c)+1)=uint8(N)
g=d
h=4
i=d
f=base.B2i32(uint32(b)<1114112)
c:if l2==0{goto a
}
if f==0{goto a
}
O= *_i32(a,uint32(l2))
P=int32(*_u8(a,uint32(c)))
Q= *_i32(a,uint32(l2)+4)
m.T0[Q].(func(*base.Module,int32,int32))(m,O,P)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if uint32(b)<128{goto a
}
S= *_i32(a,uint32(l2))
T=int32(*_u8(a,uint32(c)+1))
U= *_i32(a,uint32(l2)+4)
m.T0[U].(func(*base.Module,int32,int32))(m,S,T)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if g!=0{goto a
}
W= *_i32(a,uint32(l2))
X=int32(*_u8(a,uint32(c)+2))
Y= *_i32(a,uint32(l2)+4)
m.T0[Y].(func(*base.Module,int32,int32))(m,W,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if i!=0{goto a
}
aa= *_i32(a,uint32(l2))
ab=int32(*_u8(a,uint32(c)+3))
ac= *_i32(a,uint32(l2)+4)
m.T0[ac].(func(*base.Module,int32,int32))(m,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
a: *_i32(a,uint32(l3))=h
C=f-1
j:m.G0=e+16
return C
d:c=l1
goto e
i:if uint32(b)<=67108863{goto k
}
t=0
if b<t{B=t
goto l
}
af=int32(uint32(b)>>30)|252
*_u8(a,uint32(c))=uint8(af)
u=63
ag=int32(uint32(b)>>24)&u|128
*_u8(a,uint32(c)+1)=uint8(ag)
v=4
w=5
x=3
y=int32(uint32(b)>>18)&u
z=2
A=6
m:j=128
ah=y|j
*_u8(a,uint32(c+z))=uint8(ah)
n=63
ai=b&n|j
*_u8(a,uint32(c+w))=uint8(ai)
aj=int32(uint32(b)>>12)&n|j
*_u8(a,uint32(c+x))=uint8(aj)
ak=int32(uint32(b)>>6)&n|j
*_u8(a,uint32(c+v))=uint8(ak)
B=A
l: *_i32(a,uint32(l3))=B
C= -1
goto j
f: *_u8(a,uint32(c))=uint8(b)
o=1
g=d
h=o
i=d
f=o
goto c
g:E=int32(uint32(b)>>6)|192
*_u8(a,uint32(c))=uint8(E)
F=b&63|128
*_u8(a,uint32(c)+1)=uint8(F)
p=1
g=p
h=2
i=d
f=p
goto c
h:G=int32(uint32(b)>>12)|224
*_u8(a,uint32(c))=uint8(G)
q=63
r=128
H=b&q|r
*_u8(a,uint32(c)+2)=uint8(H)
I=int32(uint32(b)>>6)&q|r
*_u8(a,uint32(c)+1)=uint8(I)
s=65534
g=d
h=3
i=1
f=base.B2i32(b&s!=s)
goto c
b:return 0
k:ae=int32(uint32(b)>>24)|248
*_u8(a,uint32(c))=uint8(ae)
v=3
w=4
x=2
y=int32(uint32(b)>>18)
z=1
A=5
goto m
}
func Fn14570(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,P,Q,t,R,S,e,u,T,b,v,j,k,l,w,x int32
var n,o,y,z,p,A,B,C,D,E,U,F,V,W,X,q int32
var Y,G,Z,c,aa,H,I,ab,ac,J,ad,h,r,f,ae,af int32
var ag,ah,d,ai,K,L,aj,ak,N,al,i,s,g,am,an,ao int32
var ap,aq int32
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
m.G0=Q-32
t= *_i32(a,uint32(l0)+68)
R=Fn14569(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto j
}
e=l2
k:u=Fn14735(m,l0,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if u==0{goto e
}
b=u
l:v= *_i32(a,uint32(b)+44)
if v==6{goto m
}
F=v
n:switch F-5{case 0:goto o
case 1:goto d
default:}
p: *_i32(a,uint32(b))=l1
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=q
if q!=0{goto q
}
*_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=b
f:G=Fn14735(m,l0,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if G!=0{b=G
goto l
}
e:c= *_i32(a,uint32(l1)+12)
if c==0{goto r
}
aa= *_i32(a,uint32(c)+44)
H=base.B2i32(aa==4)
s:if e==2{goto b
}
if H==0{goto b
}
I= *_i32(a,uint32(c)+36)
ab= *_i32(a,uint32(t)+84)
ac=int32(*_u8(a,uint32(I+ab)))
if ac!=32{goto b
}
J=I+1
*_i32(a,uint32(c)+36)=J
ad= *_i32(a,uint32(c)+40)
if uint32(J)<uint32(ad){goto b
}
h= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(c)+4)
if r!=0{goto t
}
u:if h!=0{goto v
}
w:f= *_i32(a,uint32(c))
if f==0{goto g
}
ae= *_i32(a,uint32(f)+12)
if c==ae{goto x
}
y:af= *_i32(a,uint32(f)+16)
if af!=c{goto g
}
ag= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f)+16)=ag
g: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
Fn14716(m,l0,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:d= *_i32(a,uint32(l1)+16)
if d==0{goto z
}
ai= *_i32(a,uint32(d)+44)
K=base.B2i32(ai==4)
A:if e==2{goto c
}
if K==0{goto c
}
L= *_i32(a,uint32(d)+40)
aj= *_i32(a,uint32(t)+84)
ak=int32(*_u8(a,uint32(L+aj-1)))
if ak!=32{goto c
}
N=L-1
*_i32(a,uint32(d)+40)=N
al= *_i32(a,uint32(d)+36)
if uint32(al)<uint32(N){goto c
}
i= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+4)
if s!=0{goto B
}
C:if i!=0{goto D
}
E:g= *_i32(a,uint32(d))
if g==0{goto h
}
am= *_i32(a,uint32(g)+12)
if d==am{goto F
}
G:an= *_i32(a,uint32(g)+16)
if an!=d{goto h
}
ao= *_i32(a,uint32(d)+4)
*_i32(a,uint32(g)+16)=ao
h: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
Fn14716(m,l0,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:aq=m.G0
m.G0=aq+32
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:e=2
goto k
H:Fn14716(m,l0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
goto e
o:Fn14570(m,l0,b,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto p
d:Fn14607(m,l0,l1,b,646,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
m:j= *_i32(a,uint32(b)+32)
if j==0{goto d
}
k= *_i32(a,uint32(l1)+32)
if k==0{goto d
}
l=int32(*_u8(a,uint32(j)))
w=int32(*_u8(a,uint32(k)))
if l==w{goto I
}
B=l
C=w
J:if base.I32_extend8_s(C)<base.I32_extend8_s(B){goto K
}
D= -1
L:E=D
M:if E==0{goto H
}
U= *_i32(a,uint32(b)+44)
F=U
goto n
I:x=1
n=j+x
o=k+x
y=l
N:if y==0{goto O
}
z=int32(*_u8(a,uint32(o)))
p=int32(*_u8(a,uint32(n)))
A=1
if p==z{n=n+A
o=o+A
y=p
goto N
}
B=p
C=z
goto J
O:E=0
goto M
K:D=1
goto L
q: *_i32(a,uint32(q)+8)=b
*_i32(a,uint32(l1)+16)=b
goto f
r:H=0
goto s
t: *_i32(a,uint32(r)+8)=h
goto u
v: *_i32(a,uint32(h)+4)=r
goto w
x: *_i32(a,uint32(f)+12)=h
goto y
z:K=0
goto A
B: *_i32(a,uint32(s)+8)=i
goto C
D: *_i32(a,uint32(i)+4)=s
goto E
F: *_i32(a,uint32(g)+12)=i
goto G
}
func Fn14803(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,A,B,l,C,n,o,p,q,D,E,F,G,H,I,c int32
var J,am,h,K,an,ao,ap,r,s,L,N,O,t,P,aq,Q int32
var R,S,T,u,U,V,W,d,b,e,v,X,Y,Z,i,j int32
var aa,ab,ac,ar,as,at,au,w,ad,x,ae,af,ag,av,aw,ah int32
var ai,f,ax,aj,ak,y,k,al,z int32
_=ax
g=0
if l7&2==g{goto d
}
if l2== -1{u=g
goto a
}
E=l2+1
F=3
G=E&F
H=0
if uint32(F)<=uint32(l2){goto e
}
L=H
N=g
f:O=L
t=l6+N<<2
P=G
g:aq= *_i32(a,uint32(t))
Q=O+base.B2i32(aq!=0)
R=P-1
if R!=0{O=Q
t=t+4
P=R
goto g
}
S=Q
h:T=32-base.I32_clz(S)
if uint32(T)<=uint32(l0){u=T
goto a
}
return l0
d:A=32-base.I32_clz(l1)
B=33-base.I32_clz(l2)
if uint32(A)<uint32(B){goto i
}
l=B
j:C=30-base.I32_clz(l1-1)
if l0!=0{goto k
}
n=11
l:if uint32(C)<uint32(n){goto m
}
o=n
n:if uint32(o)<uint32(l){goto o
}
p=o
p:if uint32(p)<=5{goto q
}
q=p
r:if 12<=uint32(q){goto s
}
D=q
t:return D
i:l=A
goto j
k:n=l0
goto l
m:o=C
goto n
o:p=l
goto p
q:q=5
goto r
s:D=12
goto t
a:U=748
V=1
W= -2
d=u
b=W
e=l0
u:v=Fn14797(m,l5,l6,l2,d,l3,l4)
a=m.M
if 4294967176<uint32(v){y=b
k=e
goto b
}
if base.B2i32(uint32(v)<uint32(d))&base.B2i32(uint32(u)<uint32(d))!=0{z=e
goto c
}
X=Fn14796(m,l3+U,l4-U,l5,l2,v,l3,l4)
a=m.M
if 4294967176<uint32(X){y=b
k=e
goto b
}
if 0<=l2{goto v
}
ai=0
w:f=ai+X
if uint32(b+1)<uint32(f){z=e
goto c
}
ax=base.B2i32(uint32(f)<uint32(b))
if uint32(f)<uint32(b){goto x
}
aj=e
y:if uint32(f)<uint32(b){goto z
}
ak=b
A:y=ak
k=aj
b:al=d+1
if uint32(al)<=uint32(l0){d=al
b=y
e=k
goto u
}
z=k
c:return z
e:I=H
c=l6
J=g
B:am= *_i32(a,uint32(c))
h=0
K=4
an= *_i32(a,uint32(c+K))
ao= *_i32(a,uint32(c+8))
ap= *_i32(a,uint32(c+12))
r=I+base.B2i32(am!=h)+base.B2i32(an!=h)+base.B2i32(ao!=h)+base.B2i32(ap!=h)
s=J+K
if E&-4!=s{I=r
c=c+16
J=s
goto B
}
if G==0{S=r
goto h
}
L=r
N=s
goto f
v:if l2==0{goto C
}
Z=0
i=l5+8
j=l6
aa=Z
ab=Z
D:ac=4
ar=int32(*_u8(a,uint32(i-ac)))
as= *_i32(a,uint32(j))
at=int32(*_u8(a,uint32(i)))
au= *_i32(a,uint32(j+ac))
w=ar*as+aa+at*au
ad=8
x=ab+2
if(l2+V)&W!=x{i=i+ad
j=j+ad
aa=w
ab=x
goto D
}
if l2&V!=0{ah=w
goto E
}
ae=w
af=x
F:ag=af<<2
av=int32(*_u8(a,uint32(l5+4+ag)))
aw= *_i32(a,uint32(l6+ag))
ah=av*aw+ae
E:ai=int32(uint32(ah)>>3)
goto w
C:Y=0
ae=Y
af=Y
goto F
x:aj=d
goto y
z:ak=f
goto A
}
func Fn15864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,g,l,aB,X,aC,Y,t,u,aD,d,v,w,x,y,Z int32
var aE,aa,h,i,aF,ab,ac,ad,z,A,B,ae,aG,af,j,ag int32
var ah,aH,C,D,E,aI,b,aJ,aK,aL,ai,aM,aN,F,G,aO int32
var H,aP,aQ,n,o,aR,aj,I,aS,ak,al,J,aT,am,e,K int32
var aU,aV,L,an,aW,aX,aY,N,aZ,k,a0,a1,ao,O,ap,a2 int32
var aq,ar,a3,as,P,Q,R,a4,a5,a6,p,a7,a8,S,a9,at int32
var f,ba,bb,au,T,av,bc,aw,ax,bd,ay,U,V,W,be,bf int32
var bg,q,r,az,aA,bh,bi,c int32
s=0
g= -1
l= *_i32(a,uint32(l0)+60)
aB= *_i32(a,uint32(l)+16)
if aB<=s{c=g
goto a
}
X= *_i32(a,uint32(l)+8)
aC= *_i32(a,uint32(l1)+8)
if aC!=0{goto n
}
if X<=0{c=g
goto a
}
C=l
D=s
E=0
o:aI= *_i32(a,uint32(C)+28)
b= *_i32(a,uint32(aI+D))
if b!=0{goto p
}
L=C
q:an=E+1
aW= *_i32(a,uint32(L)+8)
if an<aW{C=L
D=D+4
E=an
goto o
}
c=g
a:return c
h:aA=0
bh= *_i32(a,uint32(r)+28)
*_i32(a,uint32(bh+az<<2))=aA
bi= *_i32(a,uint32(r)+16)
*_i32(a,uint32(r)+16)=bi-1
c=aA
goto a
i:a7= *_i32(a,uint32(d)+32)
a8= *_i32(a,uint32(d)+12)
S=Fn15371(m,a7,a8,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
at=0
f= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(f)+24)=at
ba= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=S
bb= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=d
au= *_i32(a,uint32(l1)+24)
if au!=0{goto r
}
ay=f
U=S
V=at
s:if U!=0{goto t
}
W=S
u:if W!=0{goto v
}
q=ay
w: *_i32(a,uint32(q)+4)=bb
*_i32(a,uint32(q)+20)=ba
if V!=0{c=V
goto a
}
r=q
az=u
goto h
n:if X<=0{c=g
goto a
}
Y=l
t=s
u=0
x:aD= *_i32(a,uint32(Y)+28)
d= *_i32(a,uint32(aD+t))
if d==0{goto d
}
v= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(d)+8)
if v==w{goto y
}
if v==0{goto z
}
if w==0{goto A
}
x=v
y=w
B:Z=int32(*_u8(a,uint32(x)))
aE=int32(*_u8(a,uint32(y)))
if Z!=aE{goto C
}
aa=1
if Z!=0{x=x+aa
y=y+aa
goto B
}
h=1
e:if h==0{goto d
}
i= *_i32(a,uint32(l1)+12)
if i!=0{goto D
}
E:ab= *_i32(a,uint32(d)+36)
if ab!=0{ad=ab
goto j
}
goto i
F:c=g
goto a
d:ag=u+1
ah= *_i32(a,uint32(l0)+60)
aH= *_i32(a,uint32(ah)+8)
if ag<aH{Y=ah
t=t+4
u=ag
goto x
}
goto F
y:h=1
goto e
z:h=0
goto e
A:h=0
goto e
C:h=0
goto e
j:z= *_i32(a,uint32(ad)+8)
if i==z{goto G
}
if i==0{goto H
}
if z==0{goto I
}
A=i
B=z
J:ae=int32(*_u8(a,uint32(A)))
aG=int32(*_u8(a,uint32(B)))
if ae!=aG{goto K
}
af=1
if ae!=0{A=A+af
B=B+af
goto J
}
j=1
f:if j!=0{goto i
}
goto d
L:ac= *_i32(a,uint32(d)+36)
if ac==0{goto d
}
ad=ac
goto j
D:aF=int32(*_u8(a,uint32(i)))
if aF!=0{goto L
}
goto E
G:j=1
goto f
H:j=0
goto f
I:j=0
goto f
K:j=0
goto f
M:aX= *_i32(a,uint32(b)+32)
aY= *_i32(a,uint32(b)+12)
N=Fn15371(m,aX,aY,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
k= *_i32(a,uint32(l0)+60)
a0= *_i32(a,uint32(k)+20)
*_i32(a,uint32(k)+20)=N
a1= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=b
ao= *_i32(a,uint32(l1)+24)
if ao==0{goto N
}
O=ao
O:ap=Fn15866(m,l0,O)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if ap==0{goto P
}
Q:ar= *_i32(a,uint32(l0)+60)
a3= *_i32(a,uint32(ar)+20)
as=ar
P=ap
Q=a3
R:if Q!=0{goto S
}
R=N
T:if R!=0{goto U
}
p=as
V: *_i32(a,uint32(p)+4)=a1
*_i32(a,uint32(p)+20)=a0
if P!=0{c=P
goto a
}
r=p
az=E
goto h
p:aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto W
}
aL=m.G0
m.G0=aL-32
ai= *_i32(a,uint32(l1)+8)
if ai==0{goto k
}
aM= *_i32(a,uint32(b)+8)
aN=Fn15581(m,ai,aM)
a=m.M
if aN!=0{goto k
}
K=0
l:aU=m.G0
m.G0=aU+32
if K!=0{goto M
}
aV= *_i32(a,uint32(l0)+60)
L=aV
goto q
W:base.Wasm_trap_unreachable()
for{}
k:F= *_i32(a,uint32(l1)+12)
if F==0{goto m
}
G= *_i32(a,uint32(b)+36)
aO=int32(*_u8(a,uint32(F)))
if aO==0{goto X
}
H=0
if G==H{e=H
goto c
}
aP= *_i32(a,uint32(G)+8)
aQ=Fn15581(m,F,aP)
a=m.M
if aQ==0{e=H
goto c
}
m:n= *_i32(a,uint32(l1)+40)
if n==0{goto g
}
o=0
aR= *_i32(a,uint32(n))
switch aR-2{case 0:goto Y
default:e=o
case 15:goto Z
}
c:K=e
goto l
X:if G==0{goto m
}
K=0
goto l
g:e=1
goto c
Z:al= *_i32(a,uint32(n)+40)
if al==0{e=o
goto c
}
J=al
aa:aT=Fn15865(m,J,b)
a=m.M
if aT!=0{goto g
}
am= *_i32(a,uint32(J)+32)
if am!=0{J=am
goto aa
}
e=o
goto c
Y:aj= *_i32(a,uint32(n)+24)
if aj==0{goto g
}
I=aj
ab:aS=Fn15865(m,I,b)
a=m.M
if aS!=0{e=o
goto c
}
ak= *_i32(a,uint32(I)+32)
if ak!=0{I=ak
goto ab
}
goto g
b:return 0
N:as=k
P=0
Q=N
goto R
P:aq= *_i32(a,uint32(O)+32)
if aq!=0{O=aq
goto O
}
goto Q
S:R=Q
goto T
U:a4= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a4].(func(*base.Module,int32))(m,R)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(l0)+60)
p=a6
goto V
r:T=au
ac:av=Fn15866(m,l0,T)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if av==0{goto ad
}
ae:ax= *_i32(a,uint32(l0)+60)
bd= *_i32(a,uint32(ax)+20)
ay=ax
U=bd
V=av
goto s
ad:aw= *_i32(a,uint32(T)+32)
if aw!=0{T=aw
goto ac
}
goto ae
t:W=U
goto u
v:be= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[be].(func(*base.Module,int32))(m,W)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
bg= *_i32(a,uint32(l0)+60)
q=bg
goto w
}
func Fn16054(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,b int32
c=0
d=Fn16049(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if d<0{b=c
goto a
}
switch l0-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:goto n
case 12:goto o
case 13:goto p
case 14:goto q
case 15:goto r
case 16:goto s
case 17:goto t
case 18:goto u
case 19:goto v
case 20:goto w
case 21:goto x
case 22:goto y
case 23:goto z
case 24:goto A
case 25:goto B
case 26:goto C
case 27:goto D
case 28:goto E
case 29:goto F
case 30:goto G
case 31:goto H
case 32:goto I
case 33:goto J
case 34:goto K
case 35:goto L
case 36:goto M
case 37:goto N
case 38:goto O
case 39:goto P
case 40:goto Q
case 41:goto R
case 42:goto S
case 43:goto T
case 44:goto U
case 45:goto V
default:b=c
}
a:return b
b:return 0
U:aa= *(*int32)(unsafe.Add(a,_consts[150]))
b=aa
goto a
T:Z= *(*int32)(unsafe.Add(a,_consts[149]))
return Z
S:Y= *(*int32)(unsafe.Add(a,_consts[148]))
return Y
R:X= *(*int32)(unsafe.Add(a,_consts[147]))
return X
Q:W= *(*int32)(unsafe.Add(a,_consts[146]))
return W
P:V= *(*int32)(unsafe.Add(a,_consts[145]))
return V
O:U= *(*int32)(unsafe.Add(a,_consts[144]))
return U
N:T= *(*int32)(unsafe.Add(a,_consts[143]))
return T
M:S= *(*int32)(unsafe.Add(a,_consts[142]))
return S
L:R= *(*int32)(unsafe.Add(a,_consts[141]))
return R
K:Q= *(*int32)(unsafe.Add(a,_consts[140]))
return Q
J:P= *(*int32)(unsafe.Add(a,_consts[139]))
return P
I:O= *(*int32)(unsafe.Add(a,_consts[138]))
return O
H:N= *(*int32)(unsafe.Add(a,_consts[137]))
return N
G:L= *(*int32)(unsafe.Add(a,_consts[136]))
return L
F:K= *(*int32)(unsafe.Add(a,_consts[135]))
return K
E:J= *(*int32)(unsafe.Add(a,_consts[134]))
return J
D:I= *(*int32)(unsafe.Add(a,_consts[133]))
return I
C:H= *(*int32)(unsafe.Add(a,_consts[132]))
return H
B:G= *(*int32)(unsafe.Add(a,_consts[131]))
return G
A:F= *(*int32)(unsafe.Add(a,_consts[130]))
return F
z:E= *(*int32)(unsafe.Add(a,_consts[129]))
return E
y:D= *(*int32)(unsafe.Add(a,_consts[128]))
return D
x:C= *(*int32)(unsafe.Add(a,_consts[127]))
return C
w:B= *(*int32)(unsafe.Add(a,_consts[126]))
return B
v:A= *(*int32)(unsafe.Add(a,_consts[125]))
return A
u:z= *(*int32)(unsafe.Add(a,_consts[124]))
return z
t:y= *(*int32)(unsafe.Add(a,_consts[123]))
return y
s:x= *(*int32)(unsafe.Add(a,_consts[122]))
return x
r:w= *(*int32)(unsafe.Add(a,_consts[121]))
return w
q:v= *(*int32)(unsafe.Add(a,_consts[120]))
return v
p:u= *(*int32)(unsafe.Add(a,_consts[119]))
return u
o:t= *(*int32)(unsafe.Add(a,_consts[118]))
return t
n:s= *(*int32)(unsafe.Add(a,_consts[117]))
return s
m:r= *(*int32)(unsafe.Add(a,_consts[116]))
return r
l:q= *(*int32)(unsafe.Add(a,_consts[115]))
return q
k:p= *(*int32)(unsafe.Add(a,_consts[114]))
return p
j:o= *(*int32)(unsafe.Add(a,_consts[113]))
return o
i:n= *(*int32)(unsafe.Add(a,_consts[112]))
return n
h:l= *(*int32)(unsafe.Add(a,_consts[111]))
return l
g:k= *(*int32)(unsafe.Add(a,_consts[110]))
return k
f:j= *(*int32)(unsafe.Add(a,_consts[109]))
return j
e:i= *(*int32)(unsafe.Add(a,_consts[108]))
return i
d:h= *(*int32)(unsafe.Add(a,_consts[107]))
return h
c:g= *(*int32)(unsafe.Add(a,_consts[106]))
return g
V:f= *(*int32)(unsafe.Add(a,_consts[151]))
return f
}
func Fn16323(m*base.Module,l0 int32){a:=m.M
var g,n,o,p,q,h,c,i,j,d,r,s,t,e,k,l int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,f,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as int32
var b int64
g=0
if l0==g{goto b
}
n= *_i32(a,uint32(l0))
if n!=0{goto b
}
Fn16313(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+932)
Fn18570(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+932)=0
h= *_i32(a,uint32(l0)+640)
if h!=0{goto c
}
d: *_i32(a,uint32(l0)+640)=0
l= *_i32(a,uint32(l0)+612)
if l!=0{goto e
}
f:v= *_i32(a,uint32(l0)+668)
Fn16474(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+672)
Fn16473(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+648)
Fn18829(m,z,9134262,3855)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+656)
Fn19451(m,B,10555)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+692)
Fn18829(m,D,9134262,3857)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+700)
G= *_i32(a,uint32(l0)+704)
Fn18831(m,F,G,9134262,3858)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+724)
Fn18829(m,I,9134262,3859)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+728)
Fn18829(m,K,9134262,3860)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+744)
Fn18829(m,N,9134262,3861)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn16315(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+908)
Fn18829(m,Q,9134262,3863)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+916)
Fn18829(m,S,9134262,3864)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f= *_i32(a,uint32(l0)+220)
if f!=0{goto g
}
h:X= *_i32(a,uint32(l0)+708)
Fn18829(m,X,9134262,3868)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l0!=0{goto i
}
j:base.MemoryFill(m,l0+224,int32(0),int32(716))
b:return
a:return
c:c=l0+616
i=h
j=g
k:d= *_i32(a,uint32(c))
if d!=0{goto l
}
e=i
m:k=j+1
if uint32(k)<uint32(e){c=c+4
i=e
j=k
goto k
}
goto d
l:r= *_i32(a,uint32(l0)+612)
if d==r{goto n
}
o:Fn18570(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c))=0
t= *_i32(a,uint32(l0)+640)
e=t
goto m
n: *_i32(a,uint32(l0)+612)=0
goto o
e:Fn18570(m,l)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+612)=0
goto f
g:U= *_i32(a,uint32(f)+76)
Fn17909(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,f,9123298,662)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto h
i:Z= *_i32(a,uint32(l0)+2656)
Fn18829(m,Z,9124791,65)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+2692)
Fn18829(m,ab,9124791,66)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+2660)
Fn17307(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+2664)
Fn17307(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0)+2668)
Fn17307(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+2672)
Fn17307(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+2676)
Fn17307(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+2680)
Fn17307(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+2684)
Fn17307(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+2688)
Fn17307(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b=0
*_i64(a,uint32(l0)+2696)=b
*_i64(a,uint32(l0)+2688)=b
*_i64(a,uint32(l0)+2680)=b
*_i64(a,uint32(l0)+2672)=b
*_i64(a,uint32(l0)+2664)=b
*_i64(a,uint32(l0)+2656)=b
*_i64(a,uint32(l0)+2648)=b
*_i64(a,uint32(l0)+2640)=b
*_i32(a,uint32(l0)+2696)=1024
goto j
}
func Fn16347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,w,c,n,x,y,o,z,p,A,B,d,C,D,E,F int32
var G,H,I,J,K,j,L,q,N,O,r,P,Q,R,b,S int32
var T,U,s,V,h,k,W,X,Y,Z,e,aa,ab,ac,l,ad int32
var ae,af,ag,ah,t,ai,aj,ak,al,am,f,g,an,ao,ap,u int32
var v,aq,ar int64
_=X
i=0
w=m.G0
c=w-16
m.G0=c
*_i32(a,uint32(c)+12)=i
if l2!=0{goto e
}
n=i
f:if n==0{goto g
}
p= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(p))
B= *_i32(a,uint32(p)+672)
d=Fn18623(m,A,l1,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn18398(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{goto d
}
F=Fn18399(m,d,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{goto d
}
H=Fn18400(m,d,0,c+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<H{goto h
}
d:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134262,5507,8877501)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=j
g=0
b:an= *_i32(a,uint32(c)+12)
Fn18831(m,f,an,9134262,5540)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn18622(m,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
u=g
i:m.G0=c+16
return u
e:n=l1
goto f
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9134262,5498,8877501)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
z=m.ExcPending
if z==0{u=i
goto i
}
a:return 0
h:q= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(q)+116)
O=int32(*_u8(a,uint32(N)+40))
if O&8!=0{goto c
}
r= *_i32(a,uint32(q))
if r<772{goto c
}
if r==65536{goto c
}
P=Fn18588(m,l1,9276512)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto c
}
R=m.G0
b=R-80
m.G0=b
*_i32(a,uint32(b)+28)=1
if d!=0{goto j
}
k:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9127447,166,9077147)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s=0
Fn17930(m,6,147,s,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l:m.G0=b+80
c:Z= *_i32(a,uint32(c)+12)
e=Fn18826(m,Z,9134262,5514)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if e==0{goto m
}
ae=Fn18400(m,d,e,c+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{goto n
}
if l3!=0{goto o
}
*_i32(a,uint32(l0)+700)=e
am= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+704)=am
f=0
g=1
goto b
p:h=b+32
*_i64(a,uint32(h)+12)= -4294967292
*_i32(a,uint32(h)+8)=b+28
*_i32(a,uint32(h)+4)=2
*_i32(a,uint32(h))=9077273
k=b+8
*_i32(a,uint32(k)+16)=0
v=0
*_i64(a,uint32(k)+8)=v
*_i64(a,uint32(k))=v
W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=W
aq= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=aq
ar= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=ar
X=Fn18632(m,d,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto l
j:S=int32(*_u8(a,uint32(d)+1))
if S&8!=0{goto p
}
goto k
m:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9134262,5516,8877501)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=0
Fn16899(m,l0,80,524303,l,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=l
g=0
goto b
n:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9134262,5524,8877501)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
t=0
Fn16899(m,l0,47,108,t,t)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=e
g=0
goto b
o:aj= *_i32(a,uint32(c)+12)
ak=Fn16346(m,l0,e,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=e
g=ak
goto b
}
func Fn16846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var N,d,u,e,O,P,f,Q,v,R,S,k,T,U,V,w int32
var b,W,X,l,Y,h,Z,x,aa,ab,y,ac,ad,n,ae,o int32
var af,ag,ah,z,ai,aj,ak,A,B,al,am,an,ao,C,ap,aq int32
var ar,D,as,E,p,at,i,au,g,j,F,G,av,H,aw,I int32
var ax,ay,q,r,s,J,az,aA,K,L,t,c int32
N=m.G0
d=N-16
m.G0=d
u= *_i32(a,uint32(l1)+8)
if uint32(u)<2{goto d
}
e= *_i32(a,uint32(l1))
O=int32(*_u8(a,uint32(e)))
P=int32(*_u8(a,uint32(e)+1))
f=O<<8|P
if u-2!=f{goto d
}
Q= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=0
v=e+2
*_i32(a,uint32(l1))=v+f
if f!=0{goto g
}
d:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9123752,121,8935546)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=0
Fn16899(m,l0,50,110,k,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=k
b:m.G0=d+16
return c
g:U=int32(*_u8(a,uint32(v)))
if U!=0{goto e
}
if uint32(f)<3{goto e
}
V=int32(*_u8(a,uint32(e)+4))
w=int32(*_u8(a,uint32(e)+3))
b=V|w<<8
if f-3==b{goto h
}
e:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9123752,139,8935546)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=0
Fn16899(m,l0,50,110,l,l)
a=m.M
Y=m.ExcPending
if Y==0{c=l
goto b
}
a:return 0
h: *_i32(a,uint32(d)+12)=b
*_i32(a,uint32(d)+8)=Q
h=e+5
*_i32(a,uint32(d)+4)=h
Z= *_i32(a,uint32(l0)+952)
if Z!=0{goto i
}
j:if w!=0{goto k
}
o=0
af=Fn37982(m,h,o,b)
a=m.M
if af!=0{goto l
}
aj= *_i32(a,uint32(l0)+2092)
Fn18829(m,aj,9123752,162)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+2092)=0
A=d+4
B=l0+2092
al= *_i32(a,uint32(B))
Fn18829(m,al,8835380,516)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(A))
ao= *_i32(a,uint32(A)+8)
C=Fn18841(m,an,ao,8835380,519)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(B))=C
if C==0{goto m
}
E=1
*_i32(a,uint32(l0)+2576)=E
c=E
goto b
c:p=0
at= *_i32(a,uint32(l0)+1896)
i= *_i32(a,uint32(at)+736)
if i==p{t=p
goto f
}
au=Fn37997(m,i)
a=m.M
if au!=b{t=p
goto f
}
g=0
if b==g{goto n
}
if b!=1{goto o
}
s=g
J=g
p:az=int32(*_u8(a,uint32(h+s)))
aA=int32(*_u8(a,uint32(i+s)))
K=J|(az^aA)
q:L=K
r:t=base.B2i32(L==0)
f: *_i32(a,uint32(l0)+2576)=t
c=1
goto b
i:x= *_i32(a,uint32(l0)+12)
aa= *_i32(a,uint32(x)+116)
ab=int32(*_u8(a,uint32(aa)+40))
if ab&8!=0{goto c
}
y= *_i32(a,uint32(x))
if y<772{goto c
}
if y==65536{goto c
}
goto j
k:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9123752,149,8935546)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
n=0
Fn16899(m,l0,112,110,n,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=n
goto b
l:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9123752,154,8935546)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
z=0
Fn16899(m,l0,112,110,z,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=o
goto b
m:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9123752,165,8935546)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=o
goto b
n:L=0
goto r
o:j=g
F=g
s:G=h+j
av=int32(*_u8(a,uint32(G)))
H=i+j
aw=int32(*_u8(a,uint32(H)))
I=1
ax=int32(*_u8(a,uint32(G+I)))
ay=int32(*_u8(a,uint32(H+I)))
q=F|(av^aw)|(ax^ay)
r=j+2
if b&-2!=r{j=r
F=q
goto s
}
if b&1==0{K=q
goto q
}
s=r
J=q
goto p
}
func Fn17637(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aK,b7,b8,j,b9,g,ca,h,r,s,t,cb,aL,cc,u,k int32
var aM,aN,aO,v,aP,aQ,w,x,aR,aS,y,z,aT,A,B,aU int32
var C,D,aV,aW,aX,aY,aZ,a0,a1,a2,cd,E,a3,a4,F,a5 int32
var G,H,a6,I,J,a7,K,L,a8,a9,N,d,i,O,P,Q int32
var ce,ba,cf,R,l,bb,bc,bd,S,be,bf,T,U,bg,bh,V int32
var W,bi,X,Y,bj,Z,aa,bk,bl,bm,bn,bo,bp,bq,br,cg int32
var ab,bs,bt,ac,bu,ad,ae,bv,af,ag,bw,ah,ai,bx,by,aj int32
var bz,bA,bB,bC,b,e,ch,ak,ci,al,cj,am,ck,an,cl,ao int32
var cm,n,cn,co,cp,bD,cq,cr,ap,bE,cs,ct,cu,aq,cv,bF int32
var cw,bG,cx,bH,cy,bI,cz,bJ,cA,bK,bL,o,f,cB,cC,bM int32
var cD,cE,ar,bN,cF,cG,cH,as,bO,bP,at,au,av,bQ,bR,bS int32
var aw,bT,ax,ay,az,aA,bU,bV,bW,aB,bX,aC,bY,c,cI,bZ int32
var cJ,b0,aD,cK,p,b1,q,aE,aF,b2,b3,cL,cM,aG,aH,aI int32
var b4,cN,cO,aJ,cP,cQ,b5,b6 int32
aK= *_i32(a,uint32(l0)+16)
b7= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(b7)+4)
j= *_i32(a,uint32(l0)+36)
b9= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(l0)+12)
Fn17286(m,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
h= *_i32(a,uint32(l0)+8)
r=0
s= *_i32(a,uint32(h)+4)
t=s-1
cb=int32(*_u8(a,uint32(h)+16))
if cb&4!=0{goto o
}
if s==0{goto p
}
cd= *_i32(a,uint32(h))
E= *_i32(a,uint32(cd+t<<2))
a3=0
a4=16
F=int32(uint32(E)>>(uint(a4)%32))
if F!=0{goto q
}
a5=a3
r:if F!=0{goto s
}
G=E
t:H=int32(uint32(G)>>8)
if H!=0{goto u
}
a6=0
v:if H!=0{goto w
}
I=G
x:J=int32(uint32(I)>>4)
if J!=0{goto y
}
a7=0
z:if J!=0{goto A
}
K=I
B:L=int32(uint32(K)>>2)
if L!=0{goto C
}
a8=0
D:if L!=0{goto E
}
a9=K
F:N=t<<5|base.B2i32(E!=a3)|a5|a6|a7|a8+base.B2i32(1<uint32(a9))
d:d= -1
i= *_i32(a,uint32(l0)+40)
O=0
P= *_i32(a,uint32(i)+4)
Q=P-1
ce=int32(*_u8(a,uint32(i)+16))
if ce&4!=0{goto G
}
if P==0{goto H
}
cg= *_i32(a,uint32(i))
ab= *_i32(a,uint32(cg+Q<<2))
bs=0
bt=16
ac=int32(uint32(ab)>>(uint(bt)%32))
if ac!=0{goto I
}
bu=bs
J:if ac!=0{goto K
}
ad=ab
L:ae=int32(uint32(ad)>>8)
if ae!=0{goto M
}
bv=0
N:if ae!=0{goto O
}
af=ad
P:ag=int32(uint32(af)>>4)
if ag!=0{goto Q
}
bw=0
R:if ag!=0{goto S
}
ah=af
T:ai=int32(uint32(ah)>>2)
if ai!=0{goto U
}
bx=0
V:if ai!=0{goto W
}
by=ah
X:aj=Q<<5|base.B2i32(ab!=bs)|bu|bv|bw|bx+base.B2i32(1<uint32(by))
e:bz=7
bA=8
bB=base.I32_div_s(aj+bz,bA)
bC=base.I32_div_s(N+bz,bA)
if bC<bB{goto Y
}
b=bC
Z:e=Fn18720(m,6,b,9131099,3114)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if e==0{c=d
goto a
}
ak=Fn17288(m,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
if ak==0{c=d
goto a
}
al=Fn17288(m,l1)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
if al==0{c=d
goto a
}
am=Fn17288(m,l1)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if am==0{c=d
goto a
}
an=Fn17288(m,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto b
}
if an==0{c=d
goto a
}
ao=Fn17288(m,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
if ao==0{c=d
goto a
}
n=Fn17288(m,l1)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
if n==0{c=d
goto a
}
co=Fn17769(m,l0,ak,al,am,l1)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if co==0{c=d
goto a
}
bD= *_i32(a,uint32(l0)+4)
if bD==0{c=d
goto a
}
cq=Fn17776(m,l0,bD,an,ao,l1)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
if cq==0{c=d
goto a
}
ap=0
bE= *_i32(a,uint32(l0)+8)
if bE==ap{aq=ap
goto f
}
cs=Fn17312(m,n,bE)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
if cs==0{aq=ap
goto f
}
cu= *_i32(a,uint32(n)+4)
aq=base.B2i32(base.B2i32(cu==0)==0)
f:if aq==0{c=d
goto a
}
if b<0{goto aa
}
cv=Fn17320(m,ak,e,b,0,1)
a=m.M
bF=cv
ab:if bF<=0{c=d
goto a
}
if b<0{goto ac
}
cw=Fn17320(m,al,b+e,b,0,1)
a=m.M
bG=cw
ad:if bG<=0{c=d
goto a
}
if b<0{goto ae
}
cx=Fn17320(m,am,e+b<<1,b,0,1)
a=m.M
bH=cx
af:if bH<=0{c=d
goto a
}
if b<0{goto ag
}
cy=Fn17320(m,an,e+b*3,b,0,1)
a=m.M
bI=cy
ah:if bI<=0{c=d
goto a
}
if b<0{goto ai
}
cz=Fn17320(m,ao,e+b<<2,b,0,1)
a=m.M
bJ=cz
aj:if bJ<=0{c=d
goto a
}
if b<0{goto ak
}
cA=Fn17320(m,n,e+b*5,b,0,1)
a=m.M
bK=cA
al:if bK<=0{c=d
goto a
}
bL=b*6
o= -1312
am:f= *_i32(a,uint32(o)+uint32(_consts[152]))
cB= *_i32(a,uint32(f))
if cB!=b8{goto c
}
cC= *_i32(a,uint32(f)+8)
if b!=cC{goto c
}
bM= *_i32(a,uint32(o)+uint32(_consts[153]))
if base.B2i32(aK<=0)|base.B2i32(aK==bM)==0{goto c
}
cD= *_i32(a,uint32(f)+4)
if g==0{goto g
}
cE= *_i32(a,uint32(g)+4)
if cE==0{goto g
}
ar= *_i32(a,uint32(f)+12)
bN= *_i32(a,uint32(g)+4)
if bN==1{goto an
}
ao:as=base.B2i32(ar|bN==0)
h:if as==0{goto c
}
g:bO=f+16
bP= *_i32(a,uint32(f)+4)
if bP==0{goto i
}
if j==0{goto i
}
if bP!=j{goto c
}
at=0
if j==at{ax=at
goto j
}
au=bO
av=b9
bQ=j
ap:bR=int32(*_u8(a,uint32(au)))
bS=int32(*_u8(a,uint32(av)))
if bR==bS{goto aq
}
ax=bR-bS
j:if ax!=0{goto c
}
i:ay=0
if bL==ay{aC=ay
goto k
}
az=e
aA=bO+cD
bU=bL
ar:bV=int32(*_u8(a,uint32(az)))
bW=int32(*_u8(a,uint32(aA)))
if bV==bW{goto as
}
aC=bV-bW
k:if aC==0{c=bM
goto a
}
c:bY=o+16
if bY!=0{o=bY
goto am
}
c=0
a:Fn18829(m,e,9131099,3175)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
if l1!=0{goto at
}
l:return c
b:return 0
o:aL= *_i32(a,uint32(h)+8)
if 0<aL{goto au
}
a1=r
av:if s!=0{goto aw
}
a2=0
ax:N=a2
goto d
au:cc= *_i32(a,uint32(h))
u=cc
k=t
aM=r
aN=aL
aO=r
ay:if k!=0{goto az
}
v= -1
aA:aP=0
aQ=16
w= *_i32(a,uint32(u))
x=int32(uint32(w)>>(uint(aQ)%32))
if x!=0{goto aB
}
aR=aP
aC:aS=0
if x!=0{goto aD
}
y=w
aE:z=int32(uint32(y)>>8)
if z!=0{goto aF
}
aT=aS
aG:if z!=0{goto aH
}
A=y
aI:B=int32(uint32(A)>>4)
if B!=0{goto aJ
}
aU=0
aK:if B!=0{goto aL
}
C=A
aM:D=int32(uint32(C)>>2)
if D!=0{goto aN
}
aV=0
aO:if D!=0{goto aP
}
aW=C
aQ:if k!=0{goto aR
}
aX=aR|base.B2i32(w!=aS)|aT|aU|aV+base.B2i32(1<uint32(aW))
aS:aY=(v^-1)&32+aM+aX
aZ=1
a0=aN-aZ
if a0!=0{u=u+4
k=k-aZ
aM=aY
aN=a0
aO=v
goto ay
}
a1=aY
goto av
az:v=aO
goto aA
aB:aR=aQ
goto aC
aD:y=x
goto aE
aF:aT=8
goto aG
aH:A=z
goto aI
aJ:aU=4
goto aK
aL:C=B
goto aM
aN:aV=2
goto aO
aP:aW=D
goto aQ
aR:aX=aP
goto aS
aw:a2=a1
goto ax
p:N=0
goto d
q:a5=a4
goto r
s:G=F
goto t
u:a6=8
goto v
w:I=H
goto x
y:a7=4
goto z
A:K=J
goto B
C:a8=2
goto D
E:a9=L
goto F
G:ba= *_i32(a,uint32(i)+8)
if 0<ba{goto aT
}
bq=O
aU:if P!=0{goto aV
}
br=0
aW:aj=br
goto e
aT:cf= *_i32(a,uint32(i))
R=cf
l=Q
bb=O
bc=ba
bd=O
aX:if l!=0{goto aY
}
S= -1
aZ:be=0
bf=16
T= *_i32(a,uint32(R))
U=int32(uint32(T)>>(uint(bf)%32))
if U!=0{goto a0
}
bg=be
a1:bh=0
if U!=0{goto a2
}
V=T
a3:W=int32(uint32(V)>>8)
if W!=0{goto a4
}
bi=bh
a5:if W!=0{goto a6
}
X=V
a7:Y=int32(uint32(X)>>4)
if Y!=0{goto a8
}
bj=0
a9:if Y!=0{goto ba
}
Z=X
bb:aa=int32(uint32(Z)>>2)
if aa!=0{goto bc
}
bk=0
bd:if aa!=0{goto be
}
bl=Z
bf:if l!=0{goto bg
}
bm=bg|base.B2i32(T!=bh)|bi|bj|bk+base.B2i32(1<uint32(bl))
bh:bn=(S^-1)&32+bb+bm
bo=1
bp=bc-bo
if bp!=0{R=R+4
l=l-bo
bb=bn
bc=bp
bd=S
goto aX
}
bq=bn
goto aU
aY:S=bd
goto aZ
a0:bg=bf
goto a1
a2:V=U
goto a3
a4:bi=8
goto a5
a6:X=W
goto a7
a8:bj=4
goto a9
ba:Z=Y
goto bb
bc:bk=2
goto bd
be:bl=aa
goto bf
bg:bm=be
goto bh
aV:br=bq
goto aW
H:aj=0
goto e
I:bu=bt
goto J
K:ad=ac
goto L
M:bv=8
goto N
O:af=ae
goto P
Q:bw=4
goto R
S:ah=ag
goto T
U:bx=2
goto V
W:by=ai
goto X
Y:b=bB
goto Z
aa:bF= -1
goto ab
ac:bG= -1
goto ad
ae:bH= -1
goto af
ag:bI= -1
goto ah
ai:bJ= -1
goto aj
ak:bK= -1
goto al
bi:if ar==0{goto bj
}
cH= *_i32(a,uint32(g)+12)
as=base.B2i32(cH==0)
goto h
an:cF= *_i32(a,uint32(g))
cG= *_i32(a,uint32(cF))
if cG==ar{goto bi
}
goto ao
bj:as=1
goto h
aq:aw=1
bT=bQ-aw
if bT!=0{au=au+aw
av=av+aw
bQ=bT
goto ap
}
ax=at
goto j
as:aB=1
bX=bU-aB
if bX!=0{az=az+aB
aA=aA+aB
bU=bX
goto ar
}
aC=ay
goto k
at:bZ= *_i32(a,uint32(l1)+36)
if bZ!=0{goto bk
}
cJ= *_i32(a,uint32(l1)+24)
b0=cJ-1
*_i32(a,uint32(l1)+24)=b0
aD= *_i32(a,uint32(l1)+32)
cK= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(cK+b0<<2))
if uint32(aD)<=uint32(p){goto m
}
b1= *_i32(a,uint32(l1)+12)
q=aD-p
*_i32(a,uint32(l1)+12)=b1-q
aE=1
aF=(b1-aE)&15
if q&aE==0{aG=q
aH=aF
goto n
}
b2=1
b3=q-b2
if aF!=0{aG=b3
aH=aF-b2
goto n
}
cL= *_i32(a,uint32(l1)+4)
cM= *_i32(a,uint32(cL)+320)
*_i32(a,uint32(l1)+4)=cM
aG=b3
aH=15
n:if aD==p+aE{goto m
}
aI=aH
b4=aG
bl:if aI==0{goto bm
}
aJ=aI-1
bn:if aJ!=0{goto bo
}
cP= *_i32(a,uint32(l1)+4)
cQ= *_i32(a,uint32(cP)+320)
*_i32(a,uint32(l1)+4)=cQ
b5=15
bp:b6=b4-2
if b6!=0{aI=b5
b4=b6
goto bl
}
m: *_i32(a,uint32(l1)+40)=0
*_i32(a,uint32(l1)+32)=p
goto l
bk: *_i32(a,uint32(l1)+36)=bZ-1
goto l
bm:cN= *_i32(a,uint32(l1)+4)
cO= *_i32(a,uint32(cN)+320)
*_i32(a,uint32(l1)+4)=cO
aJ=15
goto bn
bo:b5=aJ-1
goto bp
}
func Fn18641(m*base.Module,l0 int32)int32{a:=m.M
var U,j,h,V,W,t,X,g,Y,Z,aa,ab,ac,ad,b,u int32
var v,w,x,d,k,y,c,l,n,o,ae,z,A,af,ag,ah int32
var B,C,ai,D,aj,E,ak,al,F,am,an,ao,G,H,I,J int32
var ap,K,aq,L,p,e,ar,N,O,as,P,q,at,r,au,av int32
var aw,ax,ay,i,az,aA,Q,R,aB,aC,aD,S,aE,s,aF,aG int32
var aH,aI,T int32
var f int64
U=int32(*_u8(a,uint32(l0)+40))
if U&1!=0{goto l
}
T=1
m:return T
l:j= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+28)
if h!=0{goto n
}
aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(l0)+36)
aH=Fn18635(m,l0,-1,aF,15,aG,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
T=aH
goto m
n:if l0==0{goto o
}
g= *_i32(a,uint32(l0))
if g==0{goto d
}
if g&2048!=0{goto p
}
q:if g&49648!=0{goto r
}
s:if g&1536!=0{goto t
}
u:if g&6!=0{goto v
}
w:if g&12288==0{goto d
}
ac= *_i32(a,uint32(l0)+24)
if ac==0{goto d
}
c:ad=m.G0
b=ad-192
m.G0=b
base.MemoryFill(m,b+88,int32(0),int32(104))
f=0
*_i64(a,uint32(b)+72)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+80)=f
u=2
*_i32(a,uint32(b)+48)=u
*_i32(a,uint32(b)+72)=h
*_i32(a,uint32(b)+68)=h
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
v= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(b)+56)=v
*_i32(a,uint32(b)+52)=v
w= *_i32(a,uint32(l0))
if w!=0{goto x
}
x= -1
y: *_i32(a,uint32(b)+60)=x
d=b+48
k=24237936
y=0
c=y
l=y
z:n= *_i32(a,uint32(c)+uint32(_consts[154]))
o= -1
ae=base.B2i32(n==o)
z= *_i32(a,uint32(c)+uint32(_consts[155]))
if ae==base.B2i32(z!=o){goto b
}
A= *_i32(a,uint32(c)+uint32(_consts[156]))
if A!= -1{goto A
}
B:if n==o{goto g
}
ag= *_i32(a,uint32(d)+4)
if ag==n{goto g
}
ah= *_i32(a,uint32(d)+8)
if ah!=z{goto b
}
g:B=k+l*40
C= *_i32(a,uint32(d)+16)
if C!=0{goto C
}
D= *_i32(a,uint32(d)+20)
if D!=0{goto D
}
I= *_i32(a,uint32(d)+28)
if I==0{goto E
}
J= *_i32(a,uint32(c)+uint32(_consts[157]))
if J!=0{goto F
}
G:K= *_i32(a,uint32(c)+uint32(_consts[158]))
if K==0{goto H
}
aq=Fn18852(m,I,K)
a=m.M
if aq==0{p=B
goto e
}
b:L=c+40
if 3440!=L{c=L
l=l+1
goto z
}
e=0
f:if e==0{goto I
}
ar= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+104)=base.B2i32(ar!=0)
N= *_i32(a,uint32(e)+36)
if N!=0{goto J
}
O=11527
K:as= *_i32(a,uint32(e))
P=as
q=O
L: *_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+92)=P
at=Fn37997(m,j)
a=m.M
*_i32(a,uint32(b)+112)=j
*_i32(a,uint32(b)+108)=at
*_i32(a,uint32(b)+88)=l0
*_i32(a,uint32(b)+120)=b
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,4,e,b+88)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if r<=0{i=r
goto h
}
av= *_i32(a,uint32(b)+92)
if av!=2{i=r
goto h
}
aw= *_i32(a,uint32(b)+120)
ax=Fn18632(m,l0,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
i=ax
h:if 0<i{goto M
}
Q=i
N:R= *_i32(a,uint32(b)+180)
if R!=0{goto O
}
i:m.G0=b+192
s=Q
j:return s
o:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9134002,1112,8481305)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
t=0
Fn17930(m,6,147,t,t)
a=m.M
X=m.ExcPending
if X==0{s= -2
goto j
}
a:return 0
d:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9134002,1121,8481305)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
S=0
Fn17930(m,6,147,S,S)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
s= -2
goto j
p:Y= *_i32(a,uint32(l0)+24)
if Y!=0{goto c
}
goto q
r:Z= *_i32(a,uint32(l0)+24)
if Z!=0{goto c
}
goto s
t:aa= *_i32(a,uint32(l0)+24)
if aa!=0{goto c
}
goto u
v:ab= *_i32(a,uint32(l0)+20)
if ab!=0{goto c
}
goto w
x:x=w
goto y
e:e=p
goto f
H:p=k+c
goto e
A:af= *_i32(a,uint32(d)+12)
if af&A==0{goto b
}
goto B
C:ai= *_i32(a,uint32(c)+uint32(_consts[159]))
if C!=ai{goto b
}
p=B
goto e
D:aj= *_i32(a,uint32(c)+uint32(_consts[157]))
switch aj{case 0,2:default:goto b
}
E= *_i32(a,uint32(c)+uint32(_consts[160]))
if E==0{goto k
}
ak=Fn18852(m,D,E)
a=m.M
if ak!=0{goto k
}
al= *_i32(a,uint32(d)+20)
G=0
H=al
P: *_i32(a,uint32(d)+24)=G
*_i32(a,uint32(d)+20)=H
e=k+c
goto f
k:F= *_i32(a,uint32(c)+uint32(_consts[161]))
if F==0{goto b
}
am= *_i32(a,uint32(d)+24)
an=Fn18852(m,am,F)
a=m.M
if an!=0{goto b
}
ao= *_i32(a,uint32(d)+24)
G=ao
H=0
goto P
E:e=0
goto f
F:ap= *_i32(a,uint32(d))
if ap!=J{goto b
}
goto G
I:P=u
q=11527
goto L
J:O=N
goto K
M:az=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,5,e,b+88)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Q=az
goto N
O:Fn18829(m,R,9131175,719)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto i
goto i
}
func Fn18656(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,n,b,o,d,p,g,h,q,r,s,t,u,c,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,i,U,V,W,j,k,X,Y,Z,aa int32
var ab,ac,ad,l,ae,e int32
f=0
n= *_i32(a,uint32(l1)+8)
b=Fn18827(m,48,9128879,52)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{e=f
goto d
}
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+16)=1
d=Fn18744(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto g
}
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=u
c=n
c:v= *_i32(a,uint32(c))
switch v{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
default:}
b:c=c+8
goto c
d:return e
a:return 0
g:g= *_i32(a,uint32(b)+16)
h=1
*_i32(a,uint32(b)+16)=g-h
if h<g{e=f
goto d
}
Fn18829(m,0,9128879,169)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
Fn18963(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18829(m,b,9128879,172)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
h:K= *_i32(a,uint32(b)+44)
if K==0{goto e
}
L= *_i32(a,uint32(b)+24)
if L==0{goto e
}
N= *_i32(a,uint32(b)+28)
if N!=0{goto p
}
e: *_i32(a,uint32(b)+16)=0
Fn18829(m,d,9128879,169)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+12)
Fn18963(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18829(m,b,9128879,172)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9128879,116,8775410)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=0
Fn17930(m,6,193,i,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
o:I= *_i32(a,uint32(b)+32)
if I!=0{goto b
}
J= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=J
goto b
n:G= *_i32(a,uint32(b)+20)
if G!=0{goto b
}
H= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+20)=H
c=c+8
goto c
m:E= *_i32(a,uint32(b)+40)
if E!=0{goto b
}
F= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=F
c=c+8
goto c
l:C= *_i32(a,uint32(b)+36)
if C!=0{goto b
}
D= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=D
c=c+8
goto c
k:A= *_i32(a,uint32(b)+28)
if A!=0{goto b
}
B= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=B
c=c+8
goto c
j:y= *_i32(a,uint32(b)+24)
if y!=0{goto b
}
z= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=z
c=c+8
goto c
i:w= *_i32(a,uint32(b)+44)
if w!=0{goto b
}
x= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=x
c=c+8
goto c
p:V=Fn18966(m,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{*_i32(a,uint32(b)+12)=l2
e=b
goto d
}
j= *_i32(a,uint32(b)+16)
k=1
*_i32(a,uint32(b)+16)=j-k
if j<=k{goto q
}
f:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9128879,122,8775410)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=0
Fn17930(m,6,134,l,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return 0
q:X= *_i32(a,uint32(b)+4)
Fn18829(m,X,9128879,169)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+12)
Fn18963(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn18829(m,b,9128879,172)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto f
goto f
}
func Fn18679(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,h,E,i,F,G,j,H,k,I,J,l,K,n,L,N int32
var o,O,p,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,q,ag,ah,ai,r,aj,s,ak,al,am,f,t int32
var u,c,an,g,ao,v,ap,aq,ar,e,as,w,at,au,av,x int32
var aw,y,ax,ay,az,aA,z,aB,aC,A,aD,B,aE,aF,C,aG int32
var D,aH,aI,b int32
d=0
h= *_i32(a,uint32(l0))
if h!=0{goto e
}
f:j= *_i32(a,uint32(l0)+4)
if j!=0{goto g
}
h:l= *_i32(a,uint32(l0)+8)
if l!=0{goto i
}
j:o= *_i32(a,uint32(l0)+12)
if o!=0{goto k
}
l:if l2==0{goto m
}
X= *_i32(a,uint32(l2)+16)
Y= *_i32(a,uint32(l0)+32)
Z=Fn18888(m,l1,X,8428385,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{b=d
goto b
}
ab= *_i32(a,uint32(l2)+20)
ac= *_i32(a,uint32(l0)+24)
ad=Fn18888(m,l1,ab,8657123,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{b=d
goto b
}
af= *_i32(a,uint32(l2)+24)
q=af
n:ag= *_i32(a,uint32(l0)+36)
ah=Fn18888(m,l1,q,8428378,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto o
}
r= *_i32(a,uint32(l0)+16)
if r!=0{goto p
}
q:f= *_i32(a,uint32(l0)+28)
if f!=0{goto r
}
s:ar= *_i32(a,uint32(l0)+40)
e=0
if l2!=0{goto t
}
w=e
u:at=Fn18888(m,l1,w,8685585,ar&1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{b=e
goto b
}
av= *_i32(a,uint32(l0)+40)
x=1
if l2!=0{goto v
}
y=e
w:ax=Fn18888(m,l1,y,8863079,int32(uint32(av)>>(uint(x)%32))&x)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{b=e
goto b
}
az= *_i32(a,uint32(l0)+40)
if l2!=0{goto x
}
z=e
y:aB=Fn18888(m,l1,z,8420933,int32(uint32(az)>>2)&1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{b=e
goto b
}
A= *_i32(a,uint32(l0)+44)
if A!=0{goto z
}
A:C= *_i32(a,uint32(l0)+48)
if C!=0{goto B
}
C:b=1
b:return b
e:if l2!=0{goto D
}
i=d
E:F=Fn18891(m,l1,i,8696614,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{b=d
goto b
}
goto f
D:E= *_i32(a,uint32(l2))
i=E
goto E
a:return 0
g:if l2!=0{goto F
}
k=d
G:I=Fn18891(m,l1,k,8686703,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{b=d
goto b
}
goto h
F:H= *_i32(a,uint32(l2)+4)
k=H
goto G
i:if l2!=0{goto H
}
n=d
I:L=Fn18891(m,l1,n,8863197,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{b=d
goto b
}
goto j
H:K= *_i32(a,uint32(l2)+8)
n=K
goto I
k:if l2!=0{goto J
}
p=d
K:P=Fn18891(m,l1,p,8813595,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{b=d
goto b
}
goto l
J:O= *_i32(a,uint32(l2)+12)
p=O
goto K
m:R= *_i32(a,uint32(l0)+32)
S=Fn18888(m,l1,0,8428385,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{b=d
goto b
}
U= *_i32(a,uint32(l0)+24)
V=Fn18888(m,l1,0,8657123,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{q=d
goto n
}
b=d
goto b
o:return 0
p:if l2!=0{goto L
}
s=d
M:ak= *_i32(a,uint32(l0)+20)
al=Fn18890(m,l1,s,9072615,r,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{b=0
goto b
}
goto q
L:aj= *_i32(a,uint32(l2)+28)
s=aj
goto M
r:t=0
switch f-1126{case 0:u=24243360
goto d
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto R
case 86:goto S
case 87:goto T
case 88:goto U
case 89:goto V
case 90:goto W
case 91:goto X
default:}
switch f-1{case 0:goto Y
case 1:goto Z
case 2:goto aa
default:}
R:c=0
c:if c==0{goto ab
}
an= *_i32(a,uint32(c))
g=an
ac:if g==0{b=t
goto b
}
if l2!=0{goto ad
}
v=0
ae:ap=Fn18889(m,l1,v,8687675,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{b=t
goto b
}
goto s
d:c=u
goto c
aa:u=24243724
goto d
Z:c=24243696
goto c
Y:c=24243668
goto c
X:c=24243640
goto c
W:c=24243612
goto c
V:c=24243584
goto c
U:c=24243556
goto c
T:c=24243528
goto c
S:c=24243500
goto c
Q:c=24243472
goto c
P:c=24243444
goto c
O:c=24243416
goto c
N:c=24243388
goto c
ab:g=0
goto ac
ad:ao= *_i32(a,uint32(l2)+32)
v=ao
goto ae
t:as= *_i32(a,uint32(l2)+36)
w=as
goto u
v:aw= *_i32(a,uint32(l2)+40)
y=aw
goto w
x:aA= *_i32(a,uint32(l2)+44)
z=aA
goto y
z:if l2!=0{goto af
}
B=e
ag:aE=Fn18889(m,l1,B,8464842,A)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{b=e
goto b
}
goto A
af:aD= *_i32(a,uint32(l2)+48)
B=aD
goto ag
B:if l2!=0{goto ah
}
D=0
ai:aH=Fn18889(m,l1,D,8594220,C)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{b=e
goto b
}
goto C
ah:aG= *_i32(a,uint32(l2)+52)
D=aG
goto ai
}
func Fn18714(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,R,t,S,f,h,u,v,T,w,i,U,j int32
var V,x,y,W,z,k,l,A,B,b,n,X,Y,Z,aa,o int32
var C,D,E,ab,ac,ad,ae,d,af,F,ag,ah,ai,G,aj,p int32
var H,c,q,ak,I,al,am,an,ao,ap,aq,ar,as,J,K,at int32
var r,au,s,e,av,aw,L,ax,g,ay int32
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0)+56)=0
Q= *_i32(a,uint32(l0)+44)
R= *_i32(a,uint32(l0)+52)
t= *_i32(a,uint32(l0)+28)
S=base.I32_div_u_s(R<<8,t)
if uint32(S)<uint32(Q){goto c
}
f= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+36)
u=h+1
v= *_i32(a,uint32(l0)+40)
if uint32(v)<=uint32(u){goto h
}
x=t
y=u
i:W= *_i32(a,uint32(l0))
z=2
k=W+h<<(uint(z)%32)
l=k+v<<(uint(z)%32)
A=0
*_i32(a,uint32(l))=A
*_i32(a,uint32(l0)+36)=y
*_i32(a,uint32(l0)+28)=x+1
B= *_i32(a,uint32(k))
if B==A{goto c
}
b=B
n=k
j:X= *_i32(a,uint32(b)+8)
Y=base.I32_rem_u_s(X,f)
if h==Y{goto k
}
Z= *_i32(a,uint32(b)+4)
*_i32(a,uint32(n))=Z
aa= *_i32(a,uint32(l))
*_i32(a,uint32(b)+4)=aa
*_i32(a,uint32(l))=b
o=n
l:C= *_i32(a,uint32(o))
if C!=0{b=C
n=o
goto j
}
c:D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(l0)+12)
if E!=0{goto m
}
ad=m.T0[D].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=ad
n:af= *_i32(a,uint32(l0)+40)
F=base.I32_rem_u_s(d,af)
ag= *_i32(a,uint32(l0)+36)
if uint32(F)<uint32(ag){goto o
}
G=F
p:aj= *_i32(a,uint32(l0))
p=aj+G<<2
H= *_i32(a,uint32(p))
if H==0{s=p
goto d
}
c=H
q=p
q:ak= *_i32(a,uint32(c)+8)
if ak!=d{goto e
}
I= *_i32(a,uint32(l0)+16)
if I!=0{goto r
}
ap= *_i32(a,uint32(c))
aq= *_i32(a,uint32(l0)+4)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,ap,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto f
}
e:J=c+4
K= *_i32(a,uint32(c)+4)
if K!=0{c=K
q=J
goto q
}
s=J
d:e=Fn18826(m,12,9129249,130)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e==0{goto s
}
L=0
*_i32(a,uint32(e)+4)=L
*_i32(a,uint32(e))=l1
*_i32(a,uint32(e)+8)=d
*_i32(a,uint32(s))=e
ax= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=ax+1
g=L
b:ay=m.G0
m.G0=ay+32
return g
g:base.Wasm_trap_unreachable()
for{}
f:r= *_i32(a,uint32(q))
if r==0{s=q
goto d
}
au= *_i32(a,uint32(r))
*_i32(a,uint32(r))=l1
g=au
goto b
t:at= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=at+1
g=0
goto b
h:T= *_i32(a,uint32(l0))
w=f<<1
i=Fn18723(m,T,w,4,9129249,253)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if i==0{goto t
}
*_i32(a,uint32(l0))=i
j=f<<2
if j!=0{goto u
}
v: *_i32(a,uint32(l0)+32)=w
*_i32(a,uint32(l0)+40)=f
V= *_i32(a,uint32(l0)+28)
x=V
y=0
goto i
a:return 0
u:base.MemoryFill(m,i+j,int32(0),j)
goto v
k:o=b+4
goto l
m:ab=m.T0[E].(func(*base.Module,int32,int32)int32)(m,l1,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=ab
goto n
o:ah= *_i32(a,uint32(l0)+32)
ai=base.I32_rem_u_s(d,ah)
G=ai
goto p
r:al= *_i32(a,uint32(c))
am= *_i32(a,uint32(l0)+4)
an=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,al,l1,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto e
}
goto f
s:aw= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aw+1
g=0
goto b
}
func Fn18900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,r,s,f,t,b,u,v,g,w,x,y,z,A,B,h int32
var C,D,E,F,i,G,H,j,I,J,K,k,L,N,l,O int32
var P,Q,R,S,T,n,U,V,W,o,X,Y,Z,p,aa int32
var q,d int64
var c float64
if l1!=0{goto c
}
e=0
d:if e==0{goto e
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto f
}
x= *_i32(a,uint32(l0)+4)
switch x-1{case 0:goto g
case 1:goto h
case 2:goto i
default:}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9123201,624,9407359)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
p=0
Fn17930(m,15,129,p,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return 0
c:e=l0
goto d
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9123201,550,9407359)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,15,786690,f,f)
a=m.M
t=m.ExcPending
if t==0{return 0
}
a:return 0
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9123201,555,9407359)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
Fn17930(m,15,786690,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
i:R= *_i32(a,uint32(l0)+12)
if R==8{goto j
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9123201,620,9407359)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=0
Fn17930(m,15,130,o,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return 0
g:F= *_i32(a,uint32(l0)+12)
switch F-4{case 0:goto k
default:case 4:goto l
}
P=Fn18901(m,l0,l1,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return P
h:y= *_i32(a,uint32(l0)+12)
switch y-4{case 0:goto m
default:case 4:goto n
}
D=Fn18901(m,l0,l1,4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return D
n:q= *_i64(a,uint32(b))
if uint64(q)<=4294967295{goto o
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9123201,573,9407359)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,15,126,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
m:z= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=z
return 1
o: *_u32(a,uint32(l1))=uint32(q)
return 1
l:d= *_i64(a,uint32(b))
if uint64(d)<=4294967295{goto p
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d<0{goto q
}
Fn17929(m,9123201,601,9407359)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,15,126,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
k:i= *_i32(a,uint32(b))
if 0<=i{goto r
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9123201,590,9407359)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=0
Fn17930(m,15,125,j,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
r: *_i32(a,uint32(l1))=i
return 1
p: *_u32(a,uint32(l1))=uint32(d)
return 1
q:Fn17929(m,9123201,599,9407359)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=0
Fn17930(m,15,125,k,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return 0
j:c= *_f64(a,uint32(b))
if base.F64_ge(c,float64(0))==0{goto b
}
if base.F64_le(c,float64(4.294967295e+09))==0{goto b
}
if base.F64_ne(c,base.F64_trunc(c))==0{*_i32(a,uint32(l1))=base.I32_trunc_sat_f64_u(c)
return 1
}
b:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9123201,617,9407359)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=0
Fn17930(m,15,123,n,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
}
func Fn19822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,aa,ab,ac,ad,ae,af,I,J,z,K,L,f,A,N,B int32
var ag,ah,g,O,ai,aj,C,D,E,P,Q,R,F,S,h,T int32
var i int32
var b,j,k,l,n,o,p,q,U,c,V,d,r,s,t,u int64
var v,w,x,W,e,X,Y,Z,G,H int64
_,_=aa,ac
y=0
if l0==l1{i=y
goto a
}
aa=Fn19714(m,l0,-1,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
ac=Fn19714(m,l1,-1,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
ae=int32(*_u8(a,uint32(l0)+134))
if ae&16!=0{goto b
}
af=int32(*_u8(a,uint32(l1)+134))
if af&16!=0{goto b
}
b= *_i64(a,uint32(l0)+180)
j=56
k=65280
l=40
n=16711680
o=24
p=4278190080
q=8
U=b<<(uint(j)%64)|b&k<<(uint(l)%64)|(b&n<<(uint(o)%64)|b&p<<(uint(q)%64))|(int64(uint64(b)>>(uint(q)%64))&p|int64(uint64(b)>>(uint(o)%64))&n|(int64(uint64(b)>>(uint(l)%64))&k|int64(uint64(b)>>(uint(j)%64))))
c= *_i64(a,uint32(l1)+180)
V=c<<(uint(j)%64)|c&k<<(uint(l)%64)|(c&n<<(uint(o)%64)|c&p<<(uint(q)%64))|(int64(uint64(c)>>(uint(q)%64))&p|int64(uint64(c)>>(uint(o)%64))&n|(int64(uint64(c)>>(uint(l)%64))&k|int64(uint64(c)>>(uint(j)%64))))
if U!=V{G=V
H=U
goto d
}
I=188
d= *_i64(a,uint32(l0+I))
r=56
s=65280
t=40
u=16711680
v=24
w=4278190080
x=8
W=d<<(uint(r)%64)|d&s<<(uint(t)%64)|(d&u<<(uint(v)%64)|d&w<<(uint(x)%64))|(int64(uint64(d)>>(uint(x)%64))&w|int64(uint64(d)>>(uint(v)%64))&u|(int64(uint64(d)>>(uint(t)%64))&s|int64(uint64(d)>>(uint(r)%64))))
e= *_i64(a,uint32(l1+I))
X=e<<(uint(r)%64)|e&s<<(uint(t)%64)|(e&u<<(uint(v)%64)|e&w<<(uint(x)%64))|(int64(uint64(e)>>(uint(x)%64))&w|int64(uint64(e)>>(uint(v)%64))&u|(int64(uint64(e)>>(uint(t)%64))&s|int64(uint64(e)>>(uint(r)%64))))
if W!=X{G=X
H=W
goto d
}
J=196
z= *_i32(a,uint32(l0+J))
K=16
L= -16711936
f=8
Y=base.I64_extend_i32_u(int32(uint32((z^base.I32_rotr(z,K))&L)>>(uint(f)%32))^base.I32_rotr(z,f))
A= *_i32(a,uint32(l1+J))
Z=base.I64_extend_i32_u(int32(uint32((A^base.I32_rotr(A,K))&L)>>(uint(f)%32))^base.I32_rotr(A,f))
if Y==Z{B=0
goto f
}
G=Z
H=Y
d:if uint64(H)<uint64(G){goto g
}
N=1
h:B=N
f:if B==0{goto b
}
return B|1
a:return i
c:return 0
b:ag= *_i32(a,uint32(l0)+68)
if ag!=0{i=y
goto a
}
ah= *_i32(a,uint32(l1)+68)
if ah!=0{i=y
goto a
}
g= *_i32(a,uint32(l0)+64)
O= *_i32(a,uint32(l1)+64)
if g<O{goto i
}
if O<g{goto j
}
ai= *_i32(a,uint32(l0)+60)
aj= *_i32(a,uint32(l1)+60)
C=0
if g==C{h=C
goto e
}
D=ai
E=aj
P=g
k:Q=int32(*_u8(a,uint32(D)))
R=int32(*_u8(a,uint32(E)))
if Q==R{goto l
}
h=Q-R
e:T=0
i=base.B2i32(T<h)-base.B2i32(h<T)
goto a
g:N= -1
goto h
i:return-1
j:return 1
l:F=1
S=P-F
if S!=0{D=D+F
E=E+F
P=S
goto k
}
h=C
goto e
}
func Fn20927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,r,e,s,t,u,v,w,x,y,z,f,A,B,ah int32
var ai,C,D,g,E,F,G,H,h,I,J,aj,i,j,k,l int32
var c,n,K,L,ak,N,O,P,Q,R,S,T,U,V,o,W int32
var X,al,Y,am,an,Z,aa,p,ab,ac,ad,ae,q,af,ag,ao int32
b=0
d=24445840
for{r=l0+b
e=2
s=l2+b
t=int32(*_u16(a,uint32(s+e)))
u=l1+b
v=int32(*_u16(a,uint32(u)))
w=int32(*_u16(a,uint32(u+e)))
x=int32(*_u16(a,uint32(s)))
y=t*v+w*x
z=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y)*5039)>>24))*62207+y
f=base.I32_extend16_s(z-3329)
A=0
if A<f{B=f
}else{B=A
}
ah=int32(uint32(f)>>15)&z|B
*_u16(a,uint32(r+e))=uint16(ah)
ai=int32(*_u16(a,uint32(d)))
C=t*w
D=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(C)*5039)>>24))*62207+C
g=base.I32_extend16_s(D-3329)
E=0
if E<g{F=g
}else{F=E
}
G=ai*((int32(uint32(g)>>15)&D|F)&65535)+v*x
H=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(G)*5039)>>24))*62207+G
h=base.I32_extend16_s(H-3329)
I=0
if I<h{J=h
}else{J=I
}
aj=int32(uint32(h)>>15)&H|J
*_u16(a,uint32(r))=uint16(aj)
if uint32(b)<508{b=b+4
d=d+2
continue
}
break
break
}
if 2<=l3{i=l1
j=l2
k=l3
for{l=512
c=l
n=24445840
for{K=l0+c
L=K-510
ak=int32(*_u16(a,uint32(L)))
N=j+c
O=2
P=int32(*_u16(a,uint32(N+O)))
Q=i+c
R=int32(*_u16(a,uint32(Q)))
S=int32(*_u16(a,uint32(Q+O)))
T=int32(*_u16(a,uint32(N)))
U=ak+(P*R+S*T)
V=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(U)*5039)>>24))*62207+U
o=base.I32_extend16_s(V-3329)
W=0
if W<o{X=o
}else{X=W
}
al=int32(uint32(o)>>15)&V|X
*_u16(a,uint32(L))=uint16(al)
Y=K-512
am=int32(*_u16(a,uint32(Y)))
an=int32(*_u16(a,uint32(n)))
Z=P*S
aa=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(Z)*5039)>>24))*62207+Z
p=base.I32_extend16_s(aa-3329)
ab=0
if ab<p{ac=p
}else{ac=ab
}
ad=am+T*R+an*((int32(uint32(p)>>15)&aa|ac)&65535)
ae=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ad)*5039)>>24))*62207+ad
q=base.I32_extend16_s(ae-3329)
af=0
if af<q{ag=q
}else{ag=af
}
ao=int32(uint32(q)>>15)&ae|ag
*_u16(a,uint32(Y))=uint16(ao)
if uint32(c-512)<508{c=c+4
n=n+2
continue
}
break
break
}
if 2<k{i=i+l
j=j+l
k=k-1
continue
}
break
break
}
}else{}
return
}
func Fn21046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,I,w,x,t,ai,B,e,aj,ak,al,am,J,y,b,an int32
var C,D,c,f,ao,K,g,ap,L,h,aq,N,u,ar,O,v int32
var as,P,z,at,au,av,aw,ax,Q,E,A,ay,az,F,G,H int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var i,j,k,l,n,o,p,q,r,s,aA,aB,ah,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL int32
d=0
I= *_i32(a,uint32(l0))
w=524292
x=496
t=Fn19368(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if t==0{goto h
}
e=Fn17308(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if e==0{goto d
}
ak= *_i32(a,uint32(I))
al=Fn17316(m,e,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto d
}
J=I+4
y=int32(uint32(l1+7)>>3)
b=Fn17322(m,J,y,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if b==0{goto i
}
C=J+y
D=0
if l2==D{goto j
}
Q=C
E=d
k:A=0
ay=Fn19372(m,t,b,e,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{i=A
j=A
k=x
l=D
n=b
o=w
p=A
q=A
r=e
s=E
goto b
}
*_i32(a,uint32(l0))=Q
return t
b:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9122138,k,8677483)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
ah=0
Fn17930(m,9,o,ah,ah)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17307(m,r)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17307(m,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17307(m,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17307(m,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17307(m,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17307(m,q)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17307(m,p)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17307(m,s)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn19369(m,t)
a=m.M
aL=m.ExcPending
if aL==0{return 0
}
a:return 0
h:B=0
i=B
j=B
k=x
l=d
n=B
o=w
p=d
q=d
r=d
s=d
goto b
e:ag=0
i=aa
j=ab
k=ac
l=ad
n=ae
o=af
p=ag
q=ag
r=e
s=d
goto b
f:aa=V
ab=0
ac=W
ad=X
ae=Y
af=Z
goto e
g:V=0
W=R
X=U
Y=S
Z=T
goto f
c:R=F
S=G
T=H
U=0
goto g
d:F=499
G=0
H=524291
goto c
i:F=499
G=0
H=524291
goto c
l:i=0
j=h
k=x
l=D
n=b
o=w
p=v
q=u
r=e
s=z
goto b
j:c=int32(uint32(l1+15)>>4)
f=Fn17322(m,C,c,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if f==0{goto m
}
K=C+c
g=Fn17322(m,K,c,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if g==0{goto n
}
L=K+c
h=Fn17322(m,L,c,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if h==0{goto o
}
N=c+L
u=Fn17322(m,N,c,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if u==0{goto p
}
O=c+N
v=Fn17322(m,O,c,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if v==0{goto q
}
P=O+c
z=Fn17322(m,P,y,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if z==0{goto r
}
au=Fn19373(m,t,f,g)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto s
}
aw=Fn19374(m,t,h,u,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto l
}
Q=P+y
E=z
goto k
m:F=499
G=b
H=524291
goto c
n:R=499
S=b
T=524291
U=f
goto g
o:V=g
W=499
X=f
Y=b
Z=524291
goto f
p:aa=g
ab=h
ac=499
ad=f
ae=b
af=524291
goto e
q:i=g
j=h
k=499
l=f
n=b
o=524291
p=0
q=u
r=e
s=d
goto b
r:i=g
j=h
k=499
l=f
n=b
o=524291
p=v
q=u
r=e
s=0
goto b
s:i=g
j=h
k=x
l=f
n=b
o=w
p=v
q=u
r=e
s=z
goto b
}
func Fn21475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aF,aG,aH,d,R,aI,aJ,aK,S,aL,T,aM,aN,l,aO,aP int32
var n,aQ,aR,U,aS,e,V,aT,aU,f,aV,g,o,p,q,aW int32
var W,aX,r,j,X,Y,Z,s,aa,ab,t,u,ac,ad,v,w int32
var ae,x,y,af,z,A,ag,ah,ai,aj,ak,al,am,an,aY,B int32
var ao,ap,C,aq,D,E,ar,F,G,as,H,I,at,au,J,av int32
var k,aw,K,aZ,b,a0,a1,c,a2,L,a3,ax,a4,ay,N,a5 int32
var az,a6,aA,O,aB,a7,a8,aC,a9,aD,h,aE,P,Q,i int32
aF=m.G0
aG=m.G4
if aF-aG<65536{goto f
}
aH=m.G0
d=aH-16
m.G0=d
*_i32(a,uint32(d)+12)=0
R= *_i32(a,uint32(l0)+4)
if R!=0{goto g
}
h:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9129468,197,8877485)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
S=0
Fn17930(m,57,128,S,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
i=0
b:m.G0=d+16
return i
f:base.Wasm_trap_unreachable()
for{}
i:T= *_i32(a,uint32(R)+8)
if T==0{goto j
}
aM=Fn17304(m,T)
a=m.M
aN=base.I32_div_s(aM+7,int32(8))
l=aN
k:if l1==0{goto l
}
if uint32(l3)<uint32(l){goto m
}
aR= *_i32(a,uint32(l0)+8)
U=d+12
if U!=0{goto n
}
o:e= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(d)+12)
if l4!=0{goto p
}
K=0
aZ=m.G0
b=aZ-16
m.G0=b
*_i32(a,uint32(b)+12)=K
*_i32(a,uint32(b)+8)=1
a0= *_i32(a,uint32(e)+100)
a1= *_i32(a,uint32(a0)+8)
c=m.T0[a1].(func(*base.Module,int32,int32,int32)int32)(m,l1,V,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if c<=0{P=c
goto c
}
if c!=1{goto q
}
aB=K
r:a7= *_i32(a,uint32(b)+8)
a8=int32(*_u8(a,uint32(l1+aB)))
aC=a7&base.B2i32(a8==0)
*_i32(a,uint32(b)+8)=aC
a9= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aC+a9
s:aD= *_i32(a,uint32(b)+12)
h=c-aD
if h!=0{goto t
}
u:aE= *_i32(a,uint32(b)+12)
if aE==0{P=h
goto c
}
base.MemoryFill(m,l1+h,int32(0),aE)
P=h
c:m.G0=b+16
Q=P
v:if Q<=0{goto w
}
*_i32(a,uint32(l2))=Q
i=1
goto b
g:aI= *_i32(a,uint32(l0)+8)
if aI!=0{goto i
}
goto h
a:return 0
j:l= -1
goto k
l: *_i32(a,uint32(l2))=l
i=1
goto b
m:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9129468,207,8877485)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n=0
Fn17930(m,57,106,n,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
i=n
goto b
n:aS= *_i32(a,uint32(aR)+68)
*_i32(a,uint32(U))=aS
goto o
p:aT= *_i32(a,uint32(e)+100)
aU= *_i32(a,uint32(aT)+8)
f=m.T0[aU].(func(*base.Module,int32,int32,int32)int32)(m,l1,V,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if f<=0{goto x
}
g= *_i32(a,uint32(e)+8)
o=0
p= *_i32(a,uint32(g)+4)
q=p-1
aW=int32(*_u8(a,uint32(g)+16))
if aW&4!=0{goto y
}
if p==0{goto z
}
aY= *_i32(a,uint32(g))
B= *_i32(a,uint32(aY+q<<2))
ao=0
ap=16
C=int32(uint32(B)>>(uint(ap)%32))
if C!=0{goto A
}
aq=ao
B:if C!=0{goto C
}
D=B
D:E=int32(uint32(D)>>8)
if E!=0{goto E
}
ar=0
F:if E!=0{goto G
}
F=D
H:G=int32(uint32(F)>>4)
if G!=0{goto I
}
as=0
J:if G!=0{goto K
}
H=F
L:I=int32(uint32(H)>>2)
if I!=0{goto M
}
at=0
N:if I!=0{goto O
}
au=H
P:J=q<<5|base.B2i32(B!=ao)|aq|ar|as|at+base.B2i32(1<uint32(au))
d:av=base.I32_div_s(J+7,int32(8))
k=av-f
if k<=0{goto e
}
if f!=0{goto Q
}
R:if k==0{goto e
}
base.MemoryFill(m,l1,int32(0),k)
e:aw=av
S:Q=aw
goto v
x:aw=f
goto S
y:W= *_i32(a,uint32(g)+8)
if 0<W{goto T
}
am=o
U:if p!=0{goto V
}
an=0
W:J=an
goto d
T:aX= *_i32(a,uint32(g))
r=aX
j=q
X=o
Y=W
Z=o
X:if j!=0{goto Y
}
s= -1
Z:aa=0
ab=16
t= *_i32(a,uint32(r))
u=int32(uint32(t)>>(uint(ab)%32))
if u!=0{goto aa
}
ac=aa
ab:ad=0
if u!=0{goto ac
}
v=t
ad:w=int32(uint32(v)>>8)
if w!=0{goto ae
}
ae=ad
af:if w!=0{goto ag
}
x=v
ah:y=int32(uint32(x)>>4)
if y!=0{goto ai
}
af=0
aj:if y!=0{goto ak
}
z=x
al:A=int32(uint32(z)>>2)
if A!=0{goto am
}
ag=0
an:if A!=0{goto ao
}
ah=z
ap:if j!=0{goto aq
}
ai=ac|base.B2i32(t!=ad)|ae|af|ag+base.B2i32(1<uint32(ah))
ar:aj=(s^-1)&32+X+ai
ak=1
al=Y-ak
if al!=0{r=r+4
j=j-ak
X=aj
Y=al
Z=s
goto X
}
am=aj
goto U
Y:s=Z
goto Z
aa:ac=ab
goto ab
ac:v=u
goto ad
ae:ae=8
goto af
ag:x=w
goto ah
ai:af=4
goto aj
ak:z=y
goto al
am:ag=2
goto an
ao:ah=A
goto ap
aq:ai=aa
goto ar
V:an=am
goto W
z:J=0
goto d
A:aq=ap
goto B
C:D=C
goto D
E:ar=8
goto F
G:F=E
goto H
I:as=4
goto J
K:H=G
goto L
M:at=2
goto N
O:au=I
goto P
Q:base.MemoryCopy(m,k+l1,l1,f)
goto R
q:L=K
as:a3= *_i32(a,uint32(b)+8)
ax=l1+L
a4=int32(*_u8(a,uint32(ax)))
ay=0
N=a3&base.B2i32(a4==ay)
*_i32(a,uint32(b)+8)=N
a5= *_i32(a,uint32(b)+12)
az=N+a5
*_i32(a,uint32(b)+12)=az
a6=int32(*_u8(a,uint32(ax+1)))
aA=N&base.B2i32(a6==ay)
*_i32(a,uint32(b)+8)=aA
*_i32(a,uint32(b)+12)=aA+az
O=L+2
if c&2147483646!=O{L=O
goto as
}
if c&1==0{goto s
}
aB=O
goto r
t:base.MemoryCopy(m,l1,aD+l1,h)
goto u
w:i=0
goto b
}
func Fn21936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,bf,bg,bh,w,bi,bj,bk,bl,bm,bn,aI,bo,bp,B,bq int32
var aJ,br,Y,aK,Z,bs,I,aL,aa,ab,ac,aM,r,J,K,aN int32
var aO,ad,ae,aP,bt,L,af,aQ,aR,c,bu,N,d,bv,ag,C int32
var O,ah,aS,bw,aT,aU,aV,aW,aX,e,p,bx,D,x,by,ai int32
var aY,y,bz,aZ,aj,ak,al,a0,s,P,Q,a1,a2,am,an,a3 int32
var bA,ao,a4,ap,a5,bB,aq,ar,as,a6,t,R,S,a7,a8,at int32
var au,a9,bC,bD,z,T,av,bE,U,bF,q,V,W,aw,bG,A int32
var X,bH,bI,f,g,u,bJ,bK,bL,bM,bN,v,E,F,G,H int32
var bO,bP,bQ,ax,bR,bS,bT,bU,ba,bb,bc,bd,h,i,j,k int32
var l,n,o,bV,bW,bX,bY,bZ,ay,be,b0 int32
var az,aA,aB,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,aC int64
var aD,aE,aF,aG,aH,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn int64
var co int64
b=0
bf=m.G0
bg=m.G4
if bf-bg<65536{goto s
}
bh=m.G0
m.G0=bh-32
if l1&3==0{ay=b
goto f
}
if l0==0{ay=b
goto f
}
w= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(l0)+32)
if bi==0{goto t
}
if l1&2==0{c=b
goto c
}
bp= *_i32(a,uint32(w)+12)
B=Fn18826(m,bp,9121808,277)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if B==0{goto u
}
br= *_i32(a,uint32(w)+12)
Y=0
aK= *_i32(a,uint32(l0)+32)
if aK==Y{af=Y
goto g
}
Z= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(Z)+12)
if br!=bs{af=Y
goto g
}
I= *_i32(a,uint32(l0)+24)
aL= *_i32(a,uint32(Z)+40)
if 0<aL{goto v
}
w:bt= *_i32(a,uint32(Z)+24)
L=B+bt
b1= *_i64(a,uint32(I)+24)
*_i64(a,uint32(L)+24)=b1
b2= *_i64(a,uint32(I)+16)
*_i64(a,uint32(L)+16)=b2
b3= *_i64(a,uint32(I)+8)
*_i64(a,uint32(L)+8)=b3
b4= *_i64(a,uint32(I))
*_i64(a,uint32(L))=b4
af=1
g:if af!=0{c=B
goto c
}
aQ=B
aR=0
x:h=aR
i=0
j=b
k=b
l=aQ
n=b
o=b
b:Fn18878(m,h)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn18836(m,i,n,9121808,339)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn18836(m,j,k,9121808,340)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(w)+12)
Fn18831(m,l,bY,9121808,341)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ay=o
f:be=ay
y:b0=m.G0
m.G0=b0+32
return be
s:base.Wasm_trap_unreachable()
for{}
c:if l1&1!=0{goto z
}
aS=Fn18877(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if aS!=0{v=aS
E=0
F=b
G=b
H=b
goto d
}
aT=b
A:aU=0
aV=aU
aW=aT
aX=aU
B:h=aX
i=aV
j=b
k=b
l=c
n=aW
o=b
goto b
t:if l1&1==0{goto h
}
bj= *_i32(a,uint32(l0)+124)
if bj!=0{c=b
goto c
}
bk= *_i32(a,uint32(l0)+40)
if bk!=0{goto h
}
bl= *_i32(a,uint32(l0)+48)
if bl!=0{c=b
goto c
}
h:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9121808,273,8465991)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aI=0
Fn17930(m,57,128,aI,aI)
a=m.M
bo=m.ExcPending
if bo==0{be=0
goto y
}
a:return 0
u:aJ=0
aQ=aJ
aR=aJ
goto x
v:aa=aK
ab=aL
ac=B
C:aM=0
r=aM
az=0
J=ac
K=aM
D:aN=r+12
aA=int64(*_u16(a,uint32(aa+K)))
if r<=51{goto E
}
*_i64(a,uint32(J))=aA<<(uint(base.I64_extend_i32_u(r))%64)|az
aO=J+8
if aN==64{goto F
}
aB=int64(uint64(aA)>>(uint(base.I64_extend_i32_u(64-r))%64))
ad=aO
ae=r-52
i:if uint32(K)<510{r=ae
az=aB
J=ad
K=K+2
goto D
}
aP=1
if aP<ab{aa=aa+512
ab=ab-aP
ac=ac+384
goto C
}
goto w
E:aB=aA<<(uint(base.I64_extend_i32_u(r))%64)|az
ad=J
ae=aN
goto i
F:aB=0
ad=aO
ae=0
goto i
j:bd=0
h=bd
i=e
j=bd
k=bc
l=c
n=p
o=b
goto b
k:h=0
i=e
j=ba
k=bb
l=c
n=p
o=b
goto b
d:if c!=0{goto G
}
l:ax=Fn18887(m,v)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if ax==0{h=v
i=E
j=F
k=G
l=c
n=H
o=b
goto b
}
bS=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,ax,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn18936(m,ax)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
h=v
i=E
j=F
k=G
l=c
n=H
o=bS
goto b
m:bx= *_i32(a,uint32(l0)+40)
if bx!=0{goto H
}
bG= *_i32(a,uint32(l0)+124)
if bG==0{f=b
g=b
goto e
}
A= *_i32(a,uint32(w)+4)
X=Fn18827(m,A,9121808,302)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if X==0{bc=A
goto j
}
if A==0{f=X
g=A
goto e
}
bI= *_i32(a,uint32(l0)+124)
base.MemoryCopy(m,X,bI,A)
f=X
g=A
e:u=Fn18877(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if u==0{ba=f
bb=g
goto k
}
if e!=0{goto I
}
J:if f==0{goto K
}
bM=Fn18890(m,u,0,8438167,f,g)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{h=u
i=e
j=f
k=g
l=c
n=p
o=b
goto b
}
v=u
E=e
F=f
G=g
H=p
goto d
z:bu= *_i32(a,uint32(l0)+48)
if bu==0{goto L
}
N=64
d=Fn18827(m,N,9121808,291)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if d==0{aT=N
goto A
}
ag=0
if l0==ag{ah=ag
goto n
}
C= *_i32(a,uint32(l0)+48)
if C==0{ah=ag
goto n
}
b5= *_i64(a,uint32(C)+24)
*_i64(a,uint32(d)+24)=b5
b6= *_i64(a,uint32(C)+16)
*_i64(a,uint32(d)+16)=b6
b7= *_i64(a,uint32(C)+8)
*_i64(a,uint32(d)+8)=b7
b8= *_i64(a,uint32(C))
*_i64(a,uint32(d))=b8
O= *_i32(a,uint32(l0)+44)
b9= *_i64(a,uint32(O)+8)
*_i64(a,uint32(d)+40)=b9
ca= *_i64(a,uint32(O)+16)
*_i64(a,uint32(d)+48)=ca
cb= *_i64(a,uint32(O)+24)
*_i64(a,uint32(d)+56)=cb
cc= *_i64(a,uint32(O))
*_i64(a,uint32(d)+32)=cc
ah=1
n:if ah!=0{e=d
p=N
goto m
}
aV=d
aW=N
aX=0
goto B
L:e=0
p=b
goto m
H:D= *_i32(a,uint32(w)+4)
x=Fn18827(m,D,9121808,297)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if x==0{bc=D
goto j
}
ai=0
aY= *_i32(a,uint32(l0)+40)
if aY==ai{aw=ai
goto o
}
y= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(y)+4)
if D!=bz{aw=ai
goto o
}
aZ= *_i32(a,uint32(y)+40)
if 0<aZ{goto M
}
bC= *_i32(a,uint32(y)+24)
bD= *_i32(a,uint32(l0)+24)
z=bD
T=x+bC
av=y
p:bE= *_i32(a,uint32(av)+24)
U=T+bE
cd= *_i64(a,uint32(z)+24)
*_i64(a,uint32(U)+24)=cd
ce= *_i64(a,uint32(z)+16)
*_i64(a,uint32(U)+16)=ce
cf= *_i64(a,uint32(z)+8)
*_i64(a,uint32(U)+8)=cf
cg= *_i64(a,uint32(z))
*_i64(a,uint32(U))=cg
bF= *_i32(a,uint32(y)+12)
q=T+bF
V= *_i32(a,uint32(l0)+28)
ch= *_i64(a,uint32(V)+24)
*_i64(a,uint32(q)+24)=ch
ci= *_i64(a,uint32(V)+16)
*_i64(a,uint32(q)+16)=ci
cj= *_i64(a,uint32(V)+8)
*_i64(a,uint32(q)+8)=cj
ck= *_i64(a,uint32(V))
*_i64(a,uint32(q))=ck
W= *_i32(a,uint32(l0)+44)
cl= *_i64(a,uint32(W)+8)
*_i64(a,uint32(q)+40)=cl
cm= *_i64(a,uint32(W)+16)
*_i64(a,uint32(q)+48)=cm
cn= *_i64(a,uint32(W)+24)
*_i64(a,uint32(q)+56)=cn
co= *_i64(a,uint32(W))
*_i64(a,uint32(q)+32)=co
aw=1
o:if aw!=0{f=x
g=D
goto e
}
ba=x
bb=D
goto k
M:aj=aY
ak=aZ
al=x
N:a0=0
s=a0
aC=0
P=al
Q=a0
O:a1=s+12
aD=int64(*_u16(a,uint32(aj+Q)))
if s<=51{goto P
}
*_i64(a,uint32(P))=aD<<(uint(base.I64_extend_i32_u(s))%64)|aC
a2=P+8
if a1==64{goto Q
}
aE=int64(uint64(aD)>>(uint(base.I64_extend_i32_u(64-s))%64))
am=a2
an=s-52
q:if uint32(Q)<510{s=an
aC=aE
P=am
Q=Q+2
goto O
}
a3=1
if a3<ak{aj=aj+512
ak=ak-a3
al=al+384
goto N
}
bA= *_i32(a,uint32(y)+24)
ao=x+bA
a4= *_i32(a,uint32(l0)+24)
ap= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(ap)+40)
if a5<=0{z=a4
T=ao
av=ap
goto p
}
bB= *_i32(a,uint32(l0)+32)
aq=bB
ar=a5
as=ao
R:a6=0
t=a6
aF=0
R=as
S=a6
S:a7=t+12
aG=int64(*_u16(a,uint32(aq+S)))
if t<=51{goto T
}
*_i64(a,uint32(R))=aG<<(uint(base.I64_extend_i32_u(t))%64)|aF
a8=R+8
if a7==64{goto U
}
aH=int64(uint64(aG)>>(uint(base.I64_extend_i32_u(64-t))%64))
at=a8
au=t-52
r:if uint32(S)<510{t=au
aF=aH
R=at
S=S+2
goto S
}
a9=1
if a9<ar{aq=aq+512
ar=ar-a9
as=as+384
goto R
}
z=a4
T=ao
av=ap
goto p
P:aE=aD<<(uint(base.I64_extend_i32_u(s))%64)|aC
am=P
an=a1
goto q
Q:aE=0
am=a2
an=0
goto q
T:aH=aG<<(uint(base.I64_extend_i32_u(t))%64)|aF
at=R
au=a7
goto r
U:aH=0
at=a8
au=0
goto r
I:bK=Fn18890(m,u,0,9072615,e,p)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{h=u
i=e
j=f
k=g
l=c
n=p
o=b
goto b
}
goto J
K:v=u
E=e
F=0
G=g
H=p
goto d
G:bO= *_i32(a,uint32(w)+12)
bP=Fn18890(m,v,0,9137268,c,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{h=v
i=E
j=F
k=G
l=c
n=H
o=b
goto b
}
goto l
goto l
}
func Fn22846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var v,V,b,d,w,x,f,W,X,o,Y,y,z,k,p,A int32
var l,B,q,C,g,D,h,i,r,E,Z,aa,F,G,ab,ac int32
var H,I,J,K,L,N,O,s,P,e,Q,t,u,ad,R,ae int32
var n,S,af,ag,j,T,U,c int32
_=aa
v=0
V=m.G0
b=V-208
m.G0=b
if uint32(l1)<uint32(l6){c=v
goto a
}
if 64<uint32(l6){c=v
goto a
}
if l6==0{goto c
}
d= *_i32(a,uint32(l0))
w=d-l6
*_i32(a,uint32(l0))=w
if l5==1{goto d
}
f=0
W=Fn19282(m,l8,b,l6,f)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W<=0{c=f
goto a
}
if l3==0{c=f
goto a
}
if l4==0{c=f
goto a
}
o=Fn18826(m,l6,9132915,245)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l3))=o
if o==0{c=f
goto a
}
*_i32(a,uint32(l4))=1
y=0
z= -64
k=b-z+(z-b)&48
if l6!=0{goto e
}
f:p=l6|256
A=l1-p
if uint32(A)<=uint32(l1){goto g
}
l=0
h:if uint32(l)<uint32(l1){goto i
}
O=y
j:s=l7&255
P=s^ -1
e=O
Q=l6
t=b
u=o
k:ad=int32(*_u8(a,uint32(k+(e|32))))
R=e& -33
ae=int32(*_u8(a,uint32(k+R)))
if e==R{goto l
}
n=0
m: *_i32(a,uint32(b)+204)=n
S=n^ -1
*_i32(a,uint32(b)+204)=S
af=int32(*_u8(a,uint32(t)))
*_i32(a,uint32(b)+204)=s
*_i32(a,uint32(b)+204)=P
ag=af&P|s&(ad&S|n&ae)
*_u8(a,uint32(u))=uint8(ag)
j=1
T=e+j
U=Q-j
if U!=0{e=(T-l6)&(-2-e)>>31&T
Q=U
t=t+j
u=u+j
goto k
}
c=j
a:m.G0=b+208
return c
c:c=base.B2i32(l7!=0)
goto a
d:if l3!=0{goto n
}
o:x=1
if l4==0{c=x
goto a
}
*_i32(a,uint32(l4))=0
c=x
goto a
n: *_i32(a,uint32(l3))=l2+w
goto o
b:return 0
e:base.MemoryFill(m,k,int32(0),l6)
goto f
g:l=A
goto h
i:if uint32(l1)<uint32(p){goto p
}
B=p
q:q=0
C=y
g=q
D=q
h=l
i=B
r=l2+l
r:E=g+k
Z=int32(*_u8(a,uint32(E)))
aa=base.B2i32(i==l1+l6-d)
if i==l1+l6-d{goto s
}
F=D
t:G=(h+(q-d)^d|(h^d)^h)>>31&F
ab=int32(*_u8(a,uint32(r)))
ac=Z|G&ab
*_u8(a,uint32(E))=uint8(ac)
H=1
if i==l1+l6-d{goto u
}
I=0
v:J=C|I
K=1
L=g+K
N=i-K
if N!=0{C=J
g=(L-l6)&(-2-g)>>31&L
D=G
h=h+H
i=N
r=r+H
goto r
}
O=J
goto j
p:B=l1
goto q
s:F= -1
goto t
u:I=g
goto v
l:n=255
goto m
}
func Fn23206(m*base.Module,l0 int32)int32{a:=m.M
var i,r,j,b,f,s,t,e,u,k,v,w,H,I,x,y int32
var J,K,L,d,N,O,l,g,h,c,n,o,p,z,A,B int32
var P,C,Q,R,D,S int32
var T,U,V,W,X,Y,E,F,G,Z,q,aa,ab int64
i=0
r= *_i32(a,uint32(l0)+168)
j= *_i32(a,uint32(l0)+156)
b= *_i32(a,uint32(l0)+224)
f= *_i32(a,uint32(l0)+104)
if f<=i{goto a
}
s= *_i32(a,uint32(l0)+100)
if f!=1{goto e
}
v=i
f:w=s+v*48
X= *_i64(a,uint32(w)+8)
if X!=0{goto a
}
Y= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(w)+8)=Y
a:E= *_i64(a,uint32(l0)+80)
if E==0{goto g
}
F=1
G=base.I64_extend_i32_u(j)
Z=base.I64_div_s(E-F,G)
q=(Z+F)*G
h: *_i64(a,uint32(l0)+88)=q
*_i64(a,uint32(l0)+80)=q
H=int32(*_u8(a,uint32(l0)+7))
if H!=0{goto c
}
I=int32(*_u8(a,uint32(l0)+5))
if I==4{goto c
}
x= *_i32(a,uint32(l0)+64)
y= *_i32(a,uint32(x))
if y==0{goto d
}
J= *_i32(a,uint32(y)+48)
K=m.T0[J].(func(*base.Module,int32)int32)(m,x)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K&512==0{goto d
}
c: *_i32(a,uint32(b)+8)= -1
*_i64(a,uint32(b))= -2926318169871755815
i:if uint32(j)<uint32(r){goto j
}
d=r
k:N=int32(*_u8(a,uint32(l0)+5))
if N!=4{goto l
}
m:l= *_i32(a,uint32(l0)+52)
g=16
h= -16711936
c=8
*_i32(a,uint32(b)+12)=int32(uint32((l^base.I32_rotr(l,g))&h)>>(uint(c)%32))^base.I32_rotr(l,c)
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+16)=int32(uint32((n^base.I32_rotr(n,g))&h)>>(uint(c)%32))^base.I32_rotr(n,c)
o= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(b)+20)=int32(uint32((o^base.I32_rotr(o,g))&h)>>(uint(c)%32))^base.I32_rotr(o,c)
p= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(b)+24)=int32(uint32((p^base.I32_rotr(p,g))&h)>>(uint(c)%32))^base.I32_rotr(p,c)
z=d-28
if z!=0{goto n
}
o:A=0-d
p:B=A+d
P= *_i32(a,uint32(l0)+156)
if uint32(P)<=uint32(B){goto q
}
C= *_i32(a,uint32(l0)+68)
aa= *_i64(a,uint32(l0)+80)
Q= *_i32(a,uint32(C))
R= *_i32(a,uint32(Q)+12)
D=m.T0[R].(func(*base.Module,int32,int32,int32,int64)int32)(m,C,b,d,aa)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
ab= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=ab+base.I64_extend_i32_u(d)
if D==0{A=B
goto p
}
return D
e:t=i
e=s+56
r:u=e-48
T= *_i64(a,uint32(u))
if T==0{goto s
}
t:V= *_i64(a,uint32(e))
if V==0{goto u
}
v:k=t+2
if f&2147483646!=k{t=k
e=e+96
goto r
}
if f&1==0{goto a
}
v=k
goto f
s:U= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(u))=U
goto t
u:W= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(e))=W
goto v
g:q=0
goto h
d: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
goto i
b:return 0
j:d=j
goto k
l:Fn22879(m,4,l0+52)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto m
n:base.MemoryFill(m,b+28,int32(0),z)
goto o
q:return 0
}
func Fn23717(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,e,b,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,f,g,c,d,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
_,_,_,_,_,_=w,y,O,Q,af,ah
Fn23751(m,l1+80)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e= *_i32(a,uint32(l1)+60)
if e!=0{goto g
}
h:g= *_i32(a,uint32(l1)+64)
if g!=0{goto i
}
j:U= *_i32(a,uint32(l0)+356)
if uint32(U)<=uint32(l1){goto d
}
V= *_i32(a,uint32(l0)+348)
if uint32(V)<=uint32(l1){goto k
}
X= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(X){goto d
}
Y= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=Y
*_i32(a,uint32(l0)+336)=l1
return
a:return
g:b=e
l:i= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+60)=i
Fn23714(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+356)
if uint32(k)<=uint32(b){goto e
}
l= *_i32(a,uint32(l0)+348)
if uint32(l)<=uint32(b){goto m
}
o= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(o){goto e
}
p= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+336)=b
b:f= *_i32(a,uint32(l1)+60)
if f!=0{b=f
goto l
}
goto h
e:q= *_i32(a,uint32(l0)+528)
if q!=0{goto n
}
s= *(*int32)(unsafe.Add(a,_consts[162]))
if s!=0{goto o
}
p:A= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
m:n= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+344)=b
goto b
n:Fn22852(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
o:t= *(*int32)(unsafe.Add(a,_consts[164]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=z-1
goto p
i:c=g
q:d= *_i32(a,uint32(c))
C= *_i32(a,uint32(l0)+356)
if uint32(C)<=uint32(c){goto f
}
D= *_i32(a,uint32(l0)+348)
if uint32(D)<=uint32(c){goto r
}
F= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(F){goto f
}
G= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=G
*_i32(a,uint32(l0)+336)=c
c: *_i32(a,uint32(l1)+64)=d
if d!=0{c=d
goto q
}
goto j
f:H= *_i32(a,uint32(l0)+528)
if H!=0{goto s
}
J= *(*int32)(unsafe.Add(a,_consts[162]))
if J!=0{goto t
}
u:S= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[S].(func(*base.Module,int32))(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
r:E= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=E
*_i32(a,uint32(l0)+344)=c
goto c
s:Fn22852(m,l0,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
t:K= *(*int32)(unsafe.Add(a,_consts[164]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=R-1
goto u
d:Z= *_i32(a,uint32(l0)+528)
if Z!=0{goto v
}
ab= *(*int32)(unsafe.Add(a,_consts[162]))
if ab!=0{goto w
}
x:aj= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[aj].(func(*base.Module,int32))(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
k:W= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=W
*_i32(a,uint32(l0)+344)=l1
return
v:Fn22852(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
w:ac= *(*int32)(unsafe.Add(a,_consts[164]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=ai-1
goto x
}
func Fn23803(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,y,z,A,o,B,C,D,e,j,E,F,G,f,H int32
var I,J,K,p,L,N,O,P,d,g,Q,R,S,q,r,T int32
var s,U,V,W,h,k,X,Y,Z,aa,t,ab,ac,ad,i,l int32
var ae,af,ag,n,ah,ai,aj int32
var u,v,w,x int64
b= *_i32(a,uint32(l2))
c=int32(*_u16(a,uint32(b)+16))
y=int32(*_u8(a,uint32(c&63)+uint32(_consts[167])))
switch y-1{case 0,1:goto i
case 2:goto j
case 3:goto k
default:}
n= *_i32(a,uint32(l0))
ah=int32(*_u8(a,uint32(n)+17))
if ah&144!=0{goto l
}
aj=1
*_u16(a,uint32(n)+16)=uint16(aj)
return
j:q=c&2
r=int32(*_u8(a,uint32(b)+18))
if uint32(r)<=1{goto m
}
if q!=0{goto n
}
if c&16!=0{goto o
}
if c&1!=0{i=0
goto b
}
ac=Fn22983(m,b,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i=ac
b:x=base.I64_extend_i32_s(i)
l= *_i32(a,uint32(l0))
ae=int32(*_u8(a,uint32(l)+17))
if ae&144!=0{goto p
}
ag=4
*_u16(a,uint32(l)+16)=uint16(ag)
*_i64(a,uint32(l))=x
return
i:f= *_i32(a,uint32(l0))
H= *_i32(a,uint32(f)+20)
I=int32(*_u8(a,uint32(H)+84))
if c&2==0{goto f
}
J=int32(*_u8(a,uint32(b)+18))
if J!=1{goto f
}
K= *_i32(a,uint32(b)+12)
d=f
g=K
c:v=base.I64_extend_i32_s(g)<<(uint(base.I64_extend_i32_u(base.B2i32(1<uint32(I))))%64)
Q=int32(*_u8(a,uint32(d)+17))
if Q&144!=0{goto q
}
S=4
*_u16(a,uint32(d)+16)=uint16(S)
*_i64(a,uint32(d))=v
return
k:if c&2==0{goto g
}
z=int32(*_u8(a,uint32(b)+18))
if z!=1{goto g
}
A= *_i32(a,uint32(b)+12)
e=A
d:u=base.I64_extend_i32_s(e)
j= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(j)+17))
if E&144!=0{goto r
}
G=4
*_u16(a,uint32(j)+16)=uint16(G)
*_i64(a,uint32(j))=u
return
g:if c&16!=0{goto s
}
if c&1!=0{e=0
goto d
}
C=Fn22983(m,b,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=C
goto d
s:o= *_i32(a,uint32(b)+12)
if c&1024==0{e=o
goto d
}
B= *_i32(a,uint32(b))
e=B+o
goto d
a:return
r:Fn22916(m,j,u)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
f:if c&16!=0{goto t
}
if c&1!=0{d=f
g=0
goto c
}
N=Fn22983(m,b,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0))
d=P
g=N
goto c
t:p= *_i32(a,uint32(b)+12)
if c&1024==0{d=f
g=p
goto c
}
L= *_i32(a,uint32(b))
d=f
g=L+p
goto c
q:Fn22916(m,d,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
m:if q==0{goto h
}
if r!=1{goto h
}
T= *_i32(a,uint32(b)+12)
h=T
e:w=base.I64_extend_i32_s(h)
k= *_i32(a,uint32(l0))
X=int32(*_u8(a,uint32(k)+17))
if X&144!=0{goto u
}
Z=4
*_u16(a,uint32(k)+16)=uint16(Z)
*_i64(a,uint32(k))=w
return
h:if c&16!=0{goto v
}
if c&1!=0{h=0
goto e
}
V=Fn22983(m,b,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=V
goto e
v:s= *_i32(a,uint32(b)+12)
if c&1024==0{h=s
goto e
}
U= *_i32(a,uint32(b))
h=U+s
goto e
u:Fn22916(m,k,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
n:aa= *_i32(a,uint32(b)+12)
i=aa
goto b
o:t= *_i32(a,uint32(b)+12)
if c&1024==0{i=t
goto b
}
ab= *_i32(a,uint32(b))
i=ab+t
goto b
p:Fn22916(m,l,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
l:Fn22918(m,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
}
func Fn23997(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,j,H,I,J,v,K,w,c,ao,ap,k,aq,ar,f,as int32
var L,d,N,O,P,Q,x,R,S,T,U,V,l,W,b,at int32
var X,y,Y,au,Z,av,aw,n,o,ax,ay,aa,az,p,ab,ac int32
var ad,g,aA,ae,aB,z,aC,A,B,q,af,ag,aD,ah,C,aE int32
var r,ai,D,e,E,F,aj,G,ak,al,s,aF,aG,h,aH,am int32
var i,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,t,an int32
_,_=aM,aO
u=0
*_i32(a,uint32(l1))=u
*_i32(a,uint32(l2))=u
if l0==u{goto p
}
j=l0-2
H=l0-1
q:I=1
J=H+I
v=j+I
K=int32(*_u8(a,uint32(j+2)))
if K==32{j=v
H=J
goto q
}
w=K
c=0
r:if 0<=base.I32_extend8_s(w){goto s
}
t:ap=int32(*_u8(a,uint32(c+v+2)))
w=ap
c=c+1
goto r
p:return 1
u:if c==0{goto v
}
k=c+1
aq=Fn22857(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto w
}
x:L=0
if k<=L{d=L
goto c
}
return 7
s:ao=int32(*_u8(a,uint32(w&255)+uint32(_consts[168])))
if ao==0{goto u
}
goto t
v:return 1
c:N=c+v
O=c+J
y:P=1
Q=O+P
x=N+P
R=int32(*_u8(a,uint32(x)))
if R==32{N=x
O=Q
goto y
}
if R==40{goto z
}
i=1
d:if d==0{an=i
goto h
}
aI= *(*int32)(unsafe.Add(a,_consts[162]))
if aI!=0{goto A
}
B:aQ= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[aQ].(func(*base.Module,int32))(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
return i
C:if k!=0{goto D
}
E:if c==0{d=f
goto c
}
base.MemoryCopy(m,f,j+2,c)
d=f
goto c
a:return 0
w:f=Fn22859(m,base.I64_extend_i32_s(k))
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if f!=0{goto C
}
goto x
D:base.MemoryFill(m,f,int32(0),k)
goto E
h:return an
b: *_i32(a,uint32(l1))=d
*_i32(a,uint32(l2))=t
an=0
goto h
F:t=0
goto b
z:S=x
T=Q
G:U=1
V=T+U
l=S+U
W=int32(*_u8(a,uint32(l)))
if W==32{S=l
T=V
goto G
}
if W==41{goto F
}
b=l
i:at=int32(*_u8(a,uint32(b)))
if at==32{b=b+1
goto i
}
X=1
y=int32(*_u8(a,uint32(b)))
switch y-39{case 0:goto H
case 1,2,3,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,40,41,42,43,44,45,46,47,48:A=b
goto j
case 4,6:goto I
case 39:goto k
case 49:goto l
default:}
switch y-110{case 0:goto k
default:A=b
case 10:goto l
}
j:B=A
J:q=B+1
af=int32(*_u8(a,uint32(B)))
if 245<uint32((af-58)&255){B=q
goto J
}
ag=q-1
if af&255!=46{r=ag
goto m
}
aD=int32(*_u8(a,uint32(q)))
if uint32((aD-58)&255)<246{r=ag
goto m
}
ah=q
K:C=ah+1
aE=int32(*_u8(a,uint32(C)))
if 245<uint32((aE-58)&255){ah=C
goto K
}
r=C
m:if b!=r{goto L
}
ai=0
M:D=ai
n:e=D
e:if e==0{i=X
goto d
}
E=e
F=e+(0-V)
N:aj=1
G=F+aj
ak=E+aj
al=int32(*_u8(a,uint32(E)))
if al==32{E=ak
F=G
goto N
}
switch al-41{case 0:default:i=X
goto d
case 3:b=ak
goto i
}
s=F+2
aF=Fn22857(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto O
}
P:am=0
if am<s{i=7
goto d
}
t=am
goto b
I:A=b+1
goto j
f:e=0
goto e
H:g=b+1
Q:aA=int32(*_u8(a,uint32(g)))
if aA!=39{goto R
}
ae=g+1
aB=int32(*_u8(a,uint32(g)+1))
if aB!=39{D=ae
goto n
}
z=ae
S:aC=int32(*_u8(a,uint32(z)+1))
if aC!=0{g=z+1
goto Q
}
goto f
l:az=int32(*_u8(a,uint32(b)+1))
if az!=39{goto f
}
p=0
T:ab=b+p
ac=int32(*_u8(a,uint32(ab+2)))
if uint32((ac-48)&255)<10{goto o
}
switch ac&255-39{case 0:goto U
default:goto f
case 26,27,28,29,30,31,58,59,60,61,62,63:goto o
}
k:Y=b+4
if y&223!=78{goto V
}
au=int32(*_u8(a,uint32(b)+1))
if au&223!=85{goto W
}
Z=108
av=int32(*_u8(a,uint32(b)+2))
if av&223!=76{goto X
}
aw=int32(*_u8(a,uint32(b)+3))
if aw&223==76{D=Y
goto n
}
n=b+3
o=Z
g:ax=int32(*_u8(a,uint32(n)))
ay=int32(*_u8(a,uint32(ax)+uint32(_consts[169])))
if o==ay{goto Y
}
aa=0
Z:e=aa
goto e
V:n=b
o=110
goto g
W:n=b+1
o=117
goto g
X:n=b+2
o=Z
goto g
Y:aa=Y
goto Z
U:if(p+2)&1!=0{goto aa
}
ad=ab+3
ab:e=ad
goto e
o:p=p+1
goto T
aa:ad=0
goto ab
R:z=g
goto S
L:ai=r
goto M
ac:if s!=0{goto ad
}
ae:if G==0{t=h
goto b
}
base.MemoryCopy(m,h,l,G)
t=h
goto b
O:h=Fn22859(m,base.I64_extend_i32_s(s))
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if h!=0{goto ac
}
goto P
ad:base.MemoryFill(m,h,int32(0),s)
goto ae
A:aJ= *(*int32)(unsafe.Add(a,_consts[164]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[165]))
*(*int32)(unsafe.Add(a,_consts[165]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[166]))=aP-1
goto B
}
func Fn24157(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var y,am,f,an,z,ao,ap,b,aq,ar,i,as,at,au,av,aw int32
var A,ax,B,C,ay,D,az,aA,E,F,G,aB,aC,aD,H,p int32
var I,aE,j,g,J,c,K,q,L,N,O,d,r,P,Q,R int32
var s,S,h,T,k,U,t,V,W,u,l,X,Y,Z,aa,ab int32
var ac,aF,ad,e,aG,n,ae,af,ag,v,w,aH,ah,aI,x,aJ int32
var aK,aL,aM,aN,o,ai,aj,ak int32
var aO,al int64
y=0
am=m.G0
f=am-16
m.G0=f
an= *_i32(a,uint32(l0))
z= *_i32(a,uint32(an)+16)
*_i32(a,uint32(f)+4)=y
ao=Fn23999(m,l0,9,f+4,y)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b= *_i32(a,uint32(f)+4)
if b!=0{goto f
}
ak=ao
g:m.G0=f+16
return ak
a:return 0
f:aq=Fn23021(m,b,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto d
}
i= *_i32(a,uint32(b)+100)
as=int32(*_u8(a,uint32(i)+17))
if as&144!=0{goto h
}
au=4
*_u16(a,uint32(i)+16)=uint16(au)
*_i64(a,uint32(i))=l1
d:av=Fn22901(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=100{v=1
goto e
}
A= *_i32(a,uint32(b)+120)
if A!=0{goto i
}
j:B= *_i32(a,uint32(b))
C=25
*_i32(a,uint32(B)+64)=C
Fn22921(m,B,C)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
D=24564760
k:az=Fn22979(m,D)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(b)+36)
if F==0{goto l
}
m:aC=Fn22912(m,E,F)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
H=aC
n: *_i32(a,uint32(b)+36)=H
p=0
I=Fn23017(m,b,p)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<z{goto o
}
ag=p
p:v=base.B2i32(ag!=I)
e:w= *_i32(a,uint32(b))
aO= *_i64(a,uint32(b)+136)
if 0<aO{goto q
}
r:ah=Fn22911(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
x=0
*_i32(a,uint32(b)+36)=x
aJ=1
*_u8(a,uint32(b)+151)=uint8(aJ)
al=0
*_i64(a,uint32(b)+40)=al
aK=65282
*_u16(a,uint32(b)+148)=uint16(aK)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=al
*_i32(a,uint32(b)+48)=x
if ah==x{goto s
}
t:aM=Fn22912(m,w,ah)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
o=aM
u:if o!=0{goto v
}
ai=267
w:if v!=0{goto x
}
aj=o
y:ak=aj
goto g
h:Fn22916(m,i,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
i:ax=int32(*_u16(a,uint32(b)+144))
if ax!=0{D=A
goto k
}
goto j
l:G=0
aB=int32(*_u8(a,uint32(E)+87))
if aB==G{H=G
goto n
}
goto m
o:j=p
g=l2
J=z
z:if I<=j{v=1
goto e
}
c=j+az
K=int32(*_i8(a,uint32(c)))
q=K&255
if 0<=K{goto A
}
L=int32(*_i8(a,uint32(c)+1))
N=L&255
if 0<=L{goto B
}
O=int32(*_i8(a,uint32(c)+2))
if 0<=O{goto C
}
d=f+8
r=int32(*_i8(a,uint32(c)))
if 0<=r{goto D
}
P=255
Q=r&P
R=int32(*_i8(a,uint32(c)+1))
s=R&P
if 0<=R{goto E
}
S=int32(*_i8(a,uint32(c)+2))
h=(S&127|Q<<14)&2080895
if 0<=S{goto F
}
T=int32(*_i8(a,uint32(c)+3))
k=(s<<14|T&127)&2080895
if 0<=T{goto G
}
U=int32(*_u8(a,uint32(c)+4))
t=U|h<<14
V=base.I32_extend8_s(U)
if 0<=V{goto H
}
W=int32(*_i8(a,uint32(c)+5))
u=W&255|k<<14
l=k|h<<7
if 0<=W{goto I
}
X=int32(*_i8(a,uint32(c)+6))
Y=X&255|t<<14
if 0<=X{goto J
}
aa=int32(*_i8(a,uint32(c)+7))
ab=aa&255|u<<14
ac=Y&2080895
if 0<=aa{goto K
}
aF=int32(*_u8(a,uint32(c)+8))
ad=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ab<<8&532709120|(aF|ac<<(uint(ad)%32)))|base.I64_extend_i32_u(int32(uint32(V)>>3)&ad|l<<4)<<32
e=9
b:aG= *_i32(a,uint32(f)+8)
*_i32(a,uint32(g))=aG&2147483647
n=e
c:ae=j+n
af=J-1
if af!=0{j=ae
g=g+4
J=af
goto z
}
ag=ae
goto p
A: *_i32(a,uint32(g))=q
n=1
goto c
B: *_i32(a,uint32(g))=q<<7&16256|N
n=2
goto c
C: *_i32(a,uint32(g))=N<<7&16256|q<<14&2080768|O
n=3
goto c
D: *_i64(a,uint32(d))=base.I64_extend_i32_u(r)&255
e=1
goto b
E: *_i64(a,uint32(d))=base.I64_extend_i32_u(Q<<7&16256|s)
e=2
goto b
F: *_i64(a,uint32(d))=base.I64_extend_i32_u(h|s<<7&16256)
e=3
goto b
G: *_i64(a,uint32(d))=base.I64_extend_i32_u(k|h<<7)
e=4
goto b
H: *_i64(a,uint32(d))=base.I64_extend_i32_u(t|k<<7)|base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
e=5
goto b
I: *_i64(a,uint32(d))=base.I64_extend_i32_u(u|t<<7&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
e=6
goto b
J:Z=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(Y&-266354561|u<<(uint(Z)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
e=Z
goto b
K: *_i64(a,uint32(d))=base.I64_extend_i32_u(ab&-266354561|ac<<7)|base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
e=8
goto b
q:Fn22910(m,w,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto r
s:aL=int32(*_u8(a,uint32(w)+87))
if aL==0{o=0
goto u
}
goto t
v:ai=o
goto w
x:aj=ai
goto y
}
func Fn24471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var F,G,H,b,e,d,o,I,i,J,t,K,L,N,O,j int32
var P,Q,R,S,p,q,u,v,w,x,k,l,y,T,U,n int32
var V,f,r,g,s,z,A,W,B,h,X,C,Y,Z,aa,ab int32
var ac,D,ad,ae,af,E,ag,ah,ai,aj,c int32
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
b=H-80
m.G0=b
e= *_i32(a,uint32(l7)+8)
d= *_i32(a,uint32(e)+4)
o= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(e)+148)
if o!=I{goto h
}
j= -902
P=int32(*_u8(a,uint32(l1)+8))
if P==5{c=j
goto a
}
Q=int32(*_u8(a,uint32(e)+160))
if Q&1!=0{goto b
}
if l3!=7{goto e
}
R= *_i32(a,uint32(l2))
S= *_i32(a,uint32(l2+3))
if R^1635021626|(S^1937077345)!=0{goto e
}
p=43
q= -1
if l5!=3{k=p
l=q
goto d
}
u=int32(*_u8(a,uint32(l4)))
if uint32((u-58)&255)<246{k=p
l=q
goto d
}
v=int32(*_u8(a,uint32(l4)+1))
if uint32((v-58)&255)<246{k=p
l=q
goto d
}
w=int32(*_u8(a,uint32(l4)+2))
if uint32((w-58)&255)<246{k=p
l=q
goto d
}
x=10
k=0
l=(u*x+v)*x+w-5328
d: *_i32(a,uint32(b+76))=l
if k!=0{c=j
goto a
}
y=b+72
T= *_i32(a,uint32(b)+76)
U= *(*int32)(unsafe.Add(a,_consts[170]))
n=m.T0[U].(func(*base.Module,int32,int32)int32)(m,1,68)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
if n==0{goto i
}
*_i32(a,uint32(n))=T
f=n+8
r=0
*_i32(a,uint32(f)+16)=r
*_i64(a,uint32(f))=0
*_i32(a,uint32(f)+8)=r
*_i32(a,uint32(f)+24)=r
*_i32(a,uint32(f)+20)=1048576
*_i32(a,uint32(f)+12)=r
g=n+36
s=0
*_i32(a,uint32(g)+16)=s
*_i64(a,uint32(g))=0
*_i32(a,uint32(g)+8)=s
*_i32(a,uint32(g)+24)=s
*_i32(a,uint32(g)+20)=1048576
*_i32(a,uint32(g)+12)=s
*_i32(a,uint32(y))=n
z=0
j:if z!=0{c=j
goto a
}
A= *_i32(a,uint32(e)+76)
if A!=0{goto k
}
l:B= *_i32(a,uint32(b)+72)
*_i32(a,uint32(e)+76)=B
h=0
if d==h{c=h
goto a
}
X=int32(*_u8(a,uint32(d)+1075))
if X&64==0{c=h
goto a
}
C= *_i32(a,uint32(d)+2064)
if C!=0{goto m
}
n:Z= *_i32(a,uint32(l7))
aa= *_i32(a,uint32(Z)+8)
if aa<=0{c=h
goto a
}
ab= *_i32(a,uint32(B))
*_i32(a,uint32(b)+4)=ab
*_i32(a,uint32(b))=o
Fn24491(m,d,l7,9091182,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
c=h
a:m.G0=b+80
return c
g:base.Wasm_trap_unreachable()
for{}
h:i= -902
if d==0{c=i
goto a
}
J=int32(*_u8(a,uint32(d)+1075))
if J&64==0{c=i
goto a
}
t= *_i32(a,uint32(d)+2064)
if t!=0{goto o
}
p:L= *_i32(a,uint32(l7))
N= *_i32(a,uint32(L)+8)
if N<=0{c=i
goto a
}
*_i32(a,uint32(b- -64))=l4
*_i32(a,uint32(b)+60)=l5
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b)+52)=l3
*_i32(a,uint32(b)+48)=o
Fn24491(m,d,l7,8604985,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
c=i
goto a
o:K= *_i32(a,uint32(t)+4)
if K<=0{c=i
goto a
}
goto p
c:return 0
b:c=0
goto a
e:D= *_i32(a,uint32(e)+76)
if D==0{c=j
goto a
}
ad=Fn24507(m,D+8,l2,l3,l4,l5)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad!=0{c=j
goto a
}
if d==0{goto b
}
af=int32(*_u8(a,uint32(d)+1075))
if af&64==0{goto b
}
E= *_i32(a,uint32(d)+2064)
if E!=0{goto q
}
f:ah= *_i32(a,uint32(l7))
ai= *_i32(a,uint32(ah)+8)
if ai<=0{goto b
}
*_i32(a,uint32(b+32))=l4
*_i32(a,uint32(b)+28)=l5
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=o
Fn24491(m,d,l7,8604961,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
goto b
i: *_i32(a,uint32(y))=0
z=27
goto j
k:Fn24599(m,A)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
goto l
m:Y= *_i32(a,uint32(C)+4)
if Y<=0{c=h
goto a
}
goto n
q:ag= *_i32(a,uint32(E)+4)
if ag<=0{goto b
}
goto f
goto f
}
func Fn24617(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,P,Q,R,v,c,w,n,x,S,T,y,i,U,V,j int32
var W,b,X,z,A,Y,d,B,o,e,k,Z,aa,l,C,ab int32
var ac,p,ad,D,ae,af,q,E,f,ag,F,G,ah,ai,g,aj int32
var ak,H,al,r,I,am,an,ao,ap,J,s,K,aq,ar,as,at int32
var L,au,av,aw,ax,ay,az,N,t,aA int32
var O,h int64
u=0
P=m.G0
Q=m.G4
if P-Q<65536{goto f
}
R=m.G0
m.G0=R-32
if l1==0{goto g
}
v= *_i32(a,uint32(l0)+8)
c=v+104
w= *_i32(a,uint32(l1)+4)
n=0
x= *_i32(a,uint32(c))
if x==n{j=n
goto c
}
S= *_i32(a,uint32(c)+8)
T=base.I32_rem_u_s(w,S)
y=x+T<<2
h:i= *_i32(a,uint32(y))
if i==0{j=n
goto c
}
U= *_i32(a,uint32(i)+8)
if w!=U{y=i
goto h
}
V= *_i32(a,uint32(i)+4)
j=V
c:if j!=0{goto i
}
W= *(*int32)(unsafe.Add(a,_consts[170]))
b=m.T0[W].(func(*base.Module,int32,int32)int32)(m,1,152)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b==0{N=27
goto j
}
*_i32(a,uint32(b)+140)= -1
z=v+72
A=0
Y= *_i32(a,uint32(z)+4)
O=0
*_i64(a,uint32(b)+8)=O
*_i32(a,uint32(b)+20)=4
*_i32(a,uint32(b)+28)=A
*_i32(a,uint32(b)+16)=A
*_i64(a,uint32(b))=O
*_i32(a,uint32(b)+24)=Y
*_i32(a,uint32(b)+12)=z
d=b+32
h=0
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
B=1048576
*_i32(a,uint32(d)+28)=B
o=b+36
*_i32(a,uint32(o)+12)=B
*_i32(a,uint32(o)+8)=0
*_i64(a,uint32(o))=h
e=b+72
k=0
*_i32(a,uint32(e)+16)=k
*_i64(a,uint32(e))=0
*_i32(a,uint32(e)+8)=k
*_i32(a,uint32(e)+24)=k
*_i32(a,uint32(e)+20)=1048576
*_i32(a,uint32(e)+12)=k
Z=int32(*_u8(a,uint32(b)+144))
aa=Z&205
*_u8(a,uint32(b)+144)=uint8(aa)
*_i32(a,uint32(b)+136)=65536
*_i64(a,uint32(b)+124)=4294967295
*_i64(a,uint32(b)+104)=0
l= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(c))
if C==0{goto k
}
D=C
l:ae= *_i32(a,uint32(c)+8)
af=base.I32_rem_u_s(l,ae)
q=D+af<<2
E=q
m:f= *_i32(a,uint32(E))
if f==0{goto n
}
ag= *_i32(a,uint32(f)+8)
if ag!=l{E=f
goto m
}
F= *_i32(a,uint32(f)+4)
if F!=0{goto o
}
p: *_i32(a,uint32(f)+4)=b
I=1
q:if I==0{goto r
}
*_i32(a,uint32(l2))=b
s:N=0
j:t=N
d:aA=m.G0
m.G0=aA+32
return t
f:base.Wasm_trap_unreachable()
for{}
g:t=43
goto d
i: *_i32(a,uint32(l2))=j
goto s
a:return 0
b:I=r
goto q
k:ab= *_i32(a,uint32(c)+8)
ac= *(*int32)(unsafe.Add(a,_consts[170]))
p=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,ab,12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(c))=p
if p==0{r=u
goto b
}
D=p
goto l
n:ai= *(*int32)(unsafe.Add(a,_consts[171]))
g=m.T0[ai].(func(*base.Module,int32)int32)(m,12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if g==0{r=u
goto b
}
*_i32(a,uint32(g))=0
ak= *_i32(a,uint32(q))
*_i32(a,uint32(g))=ak
*_i32(a,uint32(g)+8)=l
*_i32(a,uint32(g)+4)=b
H=1
al= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=al+H
*_i32(a,uint32(q))=g
r=H
goto b
o:G= *_i32(a,uint32(c)+4)
if G!=0{goto t
}
u: *_i32(a,uint32(f)+4)=0
goto p
t:m.T0[G].(func(*base.Module,int32,int32))(m,l,F)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto u
r:Fn24276(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn24602(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn24504(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+116)
if ap!=0{goto v
}
e:av= *_i32(a,uint32(b)+112)
aw= *(*int32)(unsafe.Add(a,_consts[172]))
m.T0[aw].(func(*base.Module,int32))(m,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i64(a,uint32(b)+112)=0
ay= *(*int32)(unsafe.Add(a,_consts[172]))
m.T0[ay].(func(*base.Module,int32))(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
t=27
goto d
v:J=0
s=J
K=J
w:aq= *_i32(a,uint32(b)+112)
ar= *_i32(a,uint32(aq+s))
as= *(*int32)(unsafe.Add(a,_consts[172]))
m.T0[as].(func(*base.Module,int32))(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
L=K+1
au= *_i32(a,uint32(b)+116)
if uint32(L)<uint32(au){s=s+4
K=L
goto w
}
goto e
goto e
}
func Fn24891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,t,cN,d,cO,bd,u,aj,ak,al,am,be,bf,bg,an,bh int32
var ao,cP,bi,ap,cQ,bj,cR,cS,cT,c,cU,bk,v,w,bl,cV int32
var bm,bn,g,cW,x,y,aq,bo,cX,z,ar,cY,bp,cZ,h,bq int32
var br,A,B,bs,c0,bt,bu,i,c1,C,D,as,bv,c2,E,at int32
var c3,bw,c4,j,bx,au,F,G,by,c5,bz,bA,k,c6,H,I int32
var av,bB,c7,J,aw,c8,bC,c9,l,K,ax,bD,ay,az,bE,da int32
var db,dc,bF,bG,bH,bI,dd,aA,bJ,L,N,bK,de,bL,bM,n int32
var df,O,P,aB,bN,dg,Q,aC,dh,bO,di,o,R,aD,bP,aE int32
var aF,bQ,dj,dk,dl,bR,bS,bT,bU,dm,aG,S,aH,bV,aI,aJ int32
var bW,dn,do,dp,bX,bY,bZ,b0,dq,aK,T,aL,b1,aM,aN,b2 int32
var dr,ds,dt,b3,b4,b5,b6,du,aO,U,aP,b7,aQ,aR,b8,dv int32
var dw,dx,b9,ca,cb,cc,dy,aS,V,aT,cd,aU,aV,ce,dz,dA int32
var dB,cf,cg,ch,ci,dC,aW,W,aX,cj,aY,aZ,ck,dD,dE,dF int32
var cl,cm,cn,co,dG,a0,X,a1,cp,a2,a3,cq,dH,dI,dJ,cr int32
var cs,ct,cu,dK,a4,Y,a5,cv,a6,a7,cw,dL,dM,dN,cx,cy int32
var cz,cA,dO,a8,cB,Z,aa,cC,dP,cD,cE,p,dQ,ab,ac,a9 int32
var cF,dR,ad,ba,dS,cG,dT,q,cH,ae,af,cI,dU,cJ,cK,r int32
var dV,ag,ah,bb,cL,dW,ai,bc,dX,cM,dY,s,dZ,d0,d1,d2 int32
var d3,b,e int32
f=0
t=Fn25192(m,l1,8746239)
a=m.M
cN=m.ExcPending
if cN!=0{goto i
}
d=Fn24524(m,l0,8398622)
a=m.M
cO=m.ExcPending
if cO!=0{goto i
}
if t==0{e=f
goto b
}
if d==0{e=f
goto b
}
bd=t+136
u=Fn37997(m,bd)
a=m.M
aj=u+1
if uint32(l3)<uint32(aj){goto j
}
ak=0
if u==ak{ao=ak
goto k
}
al=bd
am=l2
be=u
P:bf=int32(*_u8(a,uint32(al)))
bg=int32(*_u8(a,uint32(am)))
if bf==bg{goto Q
}
ao=bf-bg
k:if ao!=0{goto j
}
cP=int32(*_u8(a,uint32(l2+u)))
if cP!=32{goto j
}
bi=l3-aj
if uint32(bi)<2{goto l
}
ap=l2+aj
cQ=int32(*_u16(a,uint32(ap)))
if cQ==19279{goto R
}
if uint32(bi)<7{goto l
}
bj=3
cR= *_i32(a,uint32(ap))
cS= *_i32(a,uint32(ap+bj))
if cR^1095062096|(cS^1213486401)==0{b=bj
goto a
}
l:b=2
a: *_i32(a,uint32(l4))=b
e=1
b:return e
i:return 0
j:if uint32(l3)<2{goto m
}
cT=int32(*_u16(a,uint32(l2)))
if cT!=8234{goto m
}
c=42
cU= *_i32(a,uint32(t)+128)
switch cU-2{case 0:goto S
default:e=f
goto b
case 5:goto T
case 6:b=c
goto a
case 7:goto U
case 11:goto V
}
Q:an=1
bh=be-an
if bh!=0{al=al+an
am=am+an
be=bh
goto P
}
ao=ak
goto k
R:b=1
goto a
m:dZ= *_i32(a,uint32(d)+28)
if dZ!=0{e=f
goto b
}
if l3==3{goto W
}
if uint32(l3)<2{e=f
goto b
}
X:d1=int32(*_u16(a,uint32(l2)))
if d1!=8235{e=f
goto b
}
n:d2= *_i32(a,uint32(t)+128)
switch d2-5{case 0,6:b=43
goto a
default:}
Fn24486(m,l0,8903830,0)
a=m.M
d3=m.ExcPending
if d3!=0{goto i
}
b= -1
goto a
V:cH=9277140
ae=l2+2
af=l2+l3
cI=Fn37997(m,cH)
a=m.M
if uint32(l3)<3{ai=ae
goto o
}
dU=int32(*_u8(a,uint32(ae)))
if 9<uint32((dU-48)&255){ai=ae
goto o
}
cJ=3
cK=l2+cJ
if l3==cJ{ah=cK
bb=ae
goto p
}
r=cK
Y:dV=int32(*_u8(a,uint32(r)))
if uint32((dV-48)&255)<10{goto Z
}
ah=r
bb=r-1
p:cL=0
if ah==af{s=cL
goto c
}
dW=int32(*_u8(a,uint32(ah)))
if dW!=32{s=cL
goto c
}
ai=bb+2
o:bc=ai+cI
if uint32(af)<uint32(bc){goto q
}
dX=Fn25110(m,ai,cH,cI)
a=m.M
if dX==0{goto q
}
cM=1
dY=int32(*_u8(a,uint32(bc)))
if dY==32{s=cM
goto c
}
if bc+2==af{s=cM
goto c
}
q:s=0
c:if s!=0{b=c
goto a
}
e=f
goto b
U:cB=9276614
Z=l2+2
aa=l2+l3
cC=Fn37997(m,cB)
a=m.M
if uint32(l3)<3{ad=Z
goto r
}
dP=int32(*_u8(a,uint32(Z)))
if 9<uint32((dP-48)&255){ad=Z
goto r
}
cD=3
cE=l2+cD
if l3==cD{ac=cE
a9=Z
goto s
}
p=cE
aa:dQ=int32(*_u8(a,uint32(p)))
if uint32((dQ-48)&255)<10{goto ab
}
ac=p
a9=p-1
s:cF=0
if ac==aa{q=cF
goto d
}
dR=int32(*_u8(a,uint32(ac)))
if dR!=32{q=cF
goto d
}
ad=a9+2
r:ba=ad+cC
if uint32(aa)<uint32(ba){goto t
}
dS=Fn25110(m,ad,cB,cC)
a=m.M
if dS==0{goto t
}
cG=1
dT=int32(*_u8(a,uint32(ba)))
if dT==32{q=cG
goto d
}
if ba+2==aa{q=cG
goto d
}
t:q=0
d:if q!=0{b=c
goto a
}
e=f
goto b
T:bq= *_i32(a,uint32(d)+28)
if bq==0{goto ac
}
au=bq
ad:F=l2+2
G=l2+l3
by=Fn37997(m,au)
a=m.M
if uint32(l3)<3{J=F
goto u
}
c5=int32(*_u8(a,uint32(F)))
if 9<uint32((c5-48)&255){J=F
goto u
}
bz=3
bA=l2+bz
if l3==bz{I=bA
av=F
goto v
}
k=bA
ae:c6=int32(*_u8(a,uint32(k)))
if uint32((c6-48)&255)<10{goto af
}
I=k
av=k-1
v:bB=0
if I==G{l=bB
goto e
}
c7=int32(*_u8(a,uint32(I)))
if c7!=32{l=bB
goto e
}
J=av+2
u:aw=J+by
if uint32(G)<uint32(aw){goto w
}
c8=Fn25110(m,J,au,by)
a=m.M
if c8==0{goto w
}
bC=1
c9=int32(*_u8(a,uint32(aw)))
if c9==32{l=bC
goto e
}
if aw+2==G{l=bC
goto e
}
w:l=0
e:if l!=0{b=c
goto a
}
K= *_i32(a,uint32(d)+28)
ax=9295379
if K==0{goto ag
}
bD=int32(*_u8(a,uint32(K)))
if bD!=0{goto ah
}
bI=ax
ai:dd=int32(*_u8(a,uint32(bI)))
aA=base.B2i32(dd==0)
x:if aA!=0{goto aj
}
ak:R= *_i32(a,uint32(d)+28)
aD=9196863
if R==0{goto al
}
bP=int32(*_u8(a,uint32(R)))
if bP!=0{goto am
}
bU=aD
an:dm=int32(*_u8(a,uint32(bU)))
aG=base.B2i32(dm==0)
y:if aG!=0{b=c
goto a
}
S= *_i32(a,uint32(d)+28)
aH=9298382
if S==0{goto ao
}
bV=int32(*_u8(a,uint32(S)))
if bV!=0{goto ap
}
b0=aH
aq:dq=int32(*_u8(a,uint32(b0)))
aK=base.B2i32(dq==0)
z:if aK!=0{b=c
goto a
}
T= *_i32(a,uint32(d)+28)
aL=9277140
if T==0{goto ar
}
b1=int32(*_u8(a,uint32(T)))
if b1!=0{goto as
}
b6=aL
at:du=int32(*_u8(a,uint32(b6)))
aO=base.B2i32(du==0)
A:if aO!=0{b=c
goto a
}
U= *_i32(a,uint32(d)+28)
aP=9305076
if U==0{goto au
}
b7=int32(*_u8(a,uint32(U)))
if b7!=0{goto av
}
cc=aP
aw:dy=int32(*_u8(a,uint32(cc)))
aS=base.B2i32(dy==0)
B:if aS!=0{b=c
goto a
}
V= *_i32(a,uint32(d)+28)
aT=9325205
if V==0{goto ax
}
cd=int32(*_u8(a,uint32(V)))
if cd!=0{goto ay
}
ci=aT
az:dC=int32(*_u8(a,uint32(ci)))
aW=base.B2i32(dC==0)
C:if aW!=0{b=c
goto a
}
W= *_i32(a,uint32(d)+28)
aX=9313199
if W==0{goto aA
}
cj=int32(*_u8(a,uint32(W)))
if cj!=0{goto aB
}
co=aX
aC:dG=int32(*_u8(a,uint32(co)))
a0=base.B2i32(dG==0)
D:if a0!=0{b=c
goto a
}
X= *_i32(a,uint32(d)+28)
a1=9186876
if X==0{goto aD
}
cp=int32(*_u8(a,uint32(X)))
if cp!=0{goto aE
}
cu=a1
aF:dK=int32(*_u8(a,uint32(cu)))
a4=base.B2i32(dK==0)
E:if a4!=0{b=c
goto a
}
Y= *_i32(a,uint32(d)+28)
a5=9238232
if Y==0{goto aG
}
cv=int32(*_u8(a,uint32(Y)))
if cv!=0{goto aH
}
cA=a5
aI:dO=int32(*_u8(a,uint32(cA)))
a8=base.B2i32(dO==0)
F:if a8!=0{b=c
goto a
}
e=f
goto b
S:bk=9167207
v=l2+2
w=l2+l3
bl=Fn37997(m,bk)
a=m.M
if uint32(l3)<3{z=v
goto G
}
cV=int32(*_u8(a,uint32(v)))
if 9<uint32((cV-48)&255){z=v
goto G
}
bm=3
bn=l2+bm
if l3==bm{y=bn
aq=v
goto H
}
g=bn
aJ:cW=int32(*_u8(a,uint32(g)))
if uint32((cW-48)&255)<10{goto aK
}
y=g
aq=g-1
H:bo=0
if y==w{h=bo
goto f
}
cX=int32(*_u8(a,uint32(y)))
if cX!=32{h=bo
goto f
}
z=aq+2
G:ar=z+bl
if uint32(w)<uint32(ar){goto I
}
cY=Fn25110(m,z,bk,bl)
a=m.M
if cY==0{goto I
}
bp=1
cZ=int32(*_u8(a,uint32(ar)))
if cZ==32{h=bp
goto f
}
if ar+2==w{h=bp
goto f
}
I:h=0
f:if h!=0{b=c
goto a
}
e=f
goto b
aL:y=x
aq=x-1
goto H
aK:x=g+1
if uint32(x)<uint32(w){g=x
goto aJ
}
goto aL
ac:br=9183177
A=l2+2
B=l2+l3
bs=Fn37997(m,br)
a=m.M
if uint32(l3)<3{E=A
goto J
}
c0=int32(*_u8(a,uint32(A)))
if 9<uint32((c0-48)&255){E=A
goto J
}
bt=3
bu=l2+bt
if l3==bt{D=bu
as=A
goto K
}
i=bu
aM:c1=int32(*_u8(a,uint32(i)))
if uint32((c1-48)&255)<10{goto aN
}
D=i
as=i-1
K:bv=0
if D==B{j=bv
goto g
}
c2=int32(*_u8(a,uint32(D)))
if c2!=32{j=bv
goto g
}
E=as+2
J:at=E+bs
if uint32(B)<uint32(at){goto L
}
c3=Fn25110(m,E,br,bs)
a=m.M
if c3==0{goto L
}
bw=1
c4=int32(*_u8(a,uint32(at)))
if c4==32{j=bw
goto g
}
if at+2==B{j=bw
goto g
}
L:j=0
g:if j==0{e=f
goto b
}
bx= *_i32(a,uint32(d)+28)
if bx==0{b=c
goto a
}
au=bx
goto ad
aO:D=C
as=C-1
goto K
aN:C=i+1
if uint32(C)<uint32(B){i=C
goto aM
}
goto aO
aP:I=H
av=H-1
goto v
af:H=k+1
if uint32(H)<uint32(G){k=H
goto ae
}
goto aP
ag:aA=base.B2i32(K|ax==0)
goto x
ah:ay=K+1
az=ax
bE=bD
aQ:da=int32(*_u8(a,uint32(bE)+uint32(_consts[173])))
db=int32(*_u8(a,uint32(az)))
dc=int32(*_u8(a,uint32(db)+uint32(_consts[173])))
if da!=dc{goto aR
}
bF=1
bG=az+bF
bH=int32(*_u8(a,uint32(ay)))
if bH!=0{ay=ay+bF
az=bG
bE=bH
goto aQ
}
bI=bG
goto ai
aR:aA=0
goto x
aj:bJ=9276614
L=l2+2
N=l2+l3
bK=Fn37997(m,bJ)
a=m.M
if uint32(l3)<3{Q=L
goto M
}
de=int32(*_u8(a,uint32(L)))
if 9<uint32((de-48)&255){Q=L
goto M
}
bL=3
bM=l2+bL
if l3==bL{P=bM
aB=L
goto N
}
n=bM
aS:df=int32(*_u8(a,uint32(n)))
if uint32((df-48)&255)<10{goto aT
}
P=n
aB=n-1
N:bN=0
if P==N{o=bN
goto h
}
dg=int32(*_u8(a,uint32(P)))
if dg!=32{o=bN
goto h
}
Q=aB+2
M:aC=Q+bK
if uint32(N)<uint32(aC){goto O
}
dh=Fn25110(m,Q,bJ,bK)
a=m.M
if dh==0{goto O
}
bO=1
di=int32(*_u8(a,uint32(aC)))
if di==32{o=bO
goto h
}
if aC+2==N{o=bO
goto h
}
O:o=0
h:if o!=0{b=c
goto a
}
goto ak
aU:P=O
aB=O-1
goto N
aT:O=n+1
if uint32(O)<uint32(N){n=O
goto aS
}
goto aU
al:aG=base.B2i32(R|aD==0)
goto y
am:aE=R+1
aF=aD
bQ=bP
aV:dj=int32(*_u8(a,uint32(bQ)+uint32(_consts[173])))
dk=int32(*_u8(a,uint32(aF)))
dl=int32(*_u8(a,uint32(dk)+uint32(_consts[173])))
if dj!=dl{goto aW
}
bR=1
bS=aF+bR
bT=int32(*_u8(a,uint32(aE)))
if bT!=0{aE=aE+bR
aF=bS
bQ=bT
goto aV
}
bU=bS
goto an
aW:aG=0
goto y
ao:aK=base.B2i32(S|aH==0)
goto z
ap:aI=S+1
aJ=aH
bW=bV
aX:dn=int32(*_u8(a,uint32(bW)+uint32(_consts[173])))
do=int32(*_u8(a,uint32(aJ)))
dp=int32(*_u8(a,uint32(do)+uint32(_consts[173])))
if dn!=dp{goto aY
}
bX=1
bY=aJ+bX
bZ=int32(*_u8(a,uint32(aI)))
if bZ!=0{aI=aI+bX
aJ=bY
bW=bZ
goto aX
}
b0=bY
goto aq
aY:aK=0
goto z
ar:aO=base.B2i32(T|aL==0)
goto A
as:aM=T+1
aN=aL
b2=b1
aZ:dr=int32(*_u8(a,uint32(b2)+uint32(_consts[173])))
ds=int32(*_u8(a,uint32(aN)))
dt=int32(*_u8(a,uint32(ds)+uint32(_consts[173])))
if dr!=dt{goto a0
}
b3=1
b4=aN+b3
b5=int32(*_u8(a,uint32(aM)))
if b5!=0{aM=aM+b3
aN=b4
b2=b5
goto aZ
}
b6=b4
goto at
a0:aO=0
goto A
au:aS=base.B2i32(U|aP==0)
goto B
av:aQ=U+1
aR=aP
b8=b7
a1:dv=int32(*_u8(a,uint32(b8)+uint32(_consts[173])))
dw=int32(*_u8(a,uint32(aR)))
dx=int32(*_u8(a,uint32(dw)+uint32(_consts[173])))
if dv!=dx{goto a2
}
b9=1
ca=aR+b9
cb=int32(*_u8(a,uint32(aQ)))
if cb!=0{aQ=aQ+b9
aR=ca
b8=cb
goto a1
}
cc=ca
goto aw
a2:aS=0
goto B
ax:aW=base.B2i32(V|aT==0)
goto C
ay:aU=V+1
aV=aT
ce=cd
a3:dz=int32(*_u8(a,uint32(ce)+uint32(_consts[173])))
dA=int32(*_u8(a,uint32(aV)))
dB=int32(*_u8(a,uint32(dA)+uint32(_consts[173])))
if dz!=dB{goto a4
}
cf=1
cg=aV+cf
ch=int32(*_u8(a,uint32(aU)))
if ch!=0{aU=aU+cf
aV=cg
ce=ch
goto a3
}
ci=cg
goto az
a4:aW=0
goto C
aA:a0=base.B2i32(W|aX==0)
goto D
aB:aY=W+1
aZ=aX
ck=cj
a5:dD=int32(*_u8(a,uint32(ck)+uint32(_consts[173])))
dE=int32(*_u8(a,uint32(aZ)))
dF=int32(*_u8(a,uint32(dE)+uint32(_consts[173])))
if dD!=dF{goto a6
}
cl=1
cm=aZ+cl
cn=int32(*_u8(a,uint32(aY)))
if cn!=0{aY=aY+cl
aZ=cm
ck=cn
goto a5
}
co=cm
goto aC
a6:a0=0
goto D
aD:a4=base.B2i32(X|a1==0)
goto E
aE:a2=X+1
a3=a1
cq=cp
a7:dH=int32(*_u8(a,uint32(cq)+uint32(_consts[173])))
dI=int32(*_u8(a,uint32(a3)))
dJ=int32(*_u8(a,uint32(dI)+uint32(_consts[173])))
if dH!=dJ{goto a8
}
cr=1
cs=a3+cr
ct=int32(*_u8(a,uint32(a2)))
if ct!=0{a2=a2+cr
a3=cs
cq=ct
goto a7
}
cu=cs
goto aF
a8:a4=0
goto E
aG:a8=base.B2i32(Y|a5==0)
goto F
aH:a6=Y+1
a7=a5
cw=cv
a9:dL=int32(*_u8(a,uint32(cw)+uint32(_consts[173])))
dM=int32(*_u8(a,uint32(a7)))
dN=int32(*_u8(a,uint32(dM)+uint32(_consts[173])))
if dL!=dN{goto ba
}
cx=1
cy=a7+cx
cz=int32(*_u8(a,uint32(a6)))
if cz!=0{a6=a6+cx
a7=cy
cw=cz
goto a9
}
cA=cy
goto aI
ba:a8=0
goto F
bb:ac=ab
a9=ab-1
goto s
ab:ab=p+1
if uint32(ab)<uint32(aa){p=ab
goto aa
}
goto bb
bc:ah=ag
bb=ag-1
goto p
Z:ag=r+1
if uint32(ag)<uint32(af){r=ag
goto Y
}
goto bc
W:d0=int32(*_u8(a,uint32(l2)))
if d0!=43{goto X
}
goto n
goto n
}
func Fn25750(m*base.Module,l0 int32)int32{a:=m.M
var k,G,h,H,I,b,l,J,K,n,L,N,o,O,P,p int32
var Q,R,q,S,T,r,U,V,s,W,X,t,Y,Z,u,aa int32
var ab,v,ac,ad,w,ae,af,x,ag,ah,y,ai,aj,ak,d,z int32
var A,c,e,i,al,am,an,ao,ap,aq,ar,f,g,j,as,at int32
var au,av,aw,B,ax,ay,C,az,D,aA,E int32
var F,aB,aC int64
_=H
if l0==0{goto b
}
k=16
G=m.G0
h=G-k
m.G0=h
*_i64(a,uint32(h)+8)=0
F=1000000000
H=Fn37745(m,0,F,h+8)
a=m.M
aB= *_i64(a,uint32(h)+8)
aC=base.I64_div_u_s(aB,F)
m.G0=h+16
c:I= *_i32(a,uint32(l0))
b= *_i32(a,uint32(I)+76)
l= *_i32(a,uint32(l0)+60)
if l!=0{goto d
}
e:n= *_i32(a,uint32(l0)+84)
if n!=0{goto f
}
g:o= *_i32(a,uint32(l0)+128)
if o!=0{goto h
}
i:p= *_i32(a,uint32(l0)+140)
if p!=0{goto j
}
k:q= *_i32(a,uint32(l0)+152)
if q!=0{goto l
}
m:r= *_i32(a,uint32(l0)+164)
if r!=0{goto n
}
o:s= *_i32(a,uint32(l0)+192)
if s!=0{goto p
}
q:t= *_i32(a,uint32(l0)+204)
if t!=0{goto r
}
s:u= *_i32(a,uint32(l0)+216)
if u!=0{goto t
}
u:v= *_i32(a,uint32(l0)+228)
if v!=0{goto v
}
w:w= *_i32(a,uint32(l0)+240)
if w!=0{goto x
}
y:x= *_i32(a,uint32(l0)+252)
if x!=0{goto z
}
A:y= *_i32(a,uint32(l0)+116)
if y!=0{goto B
}
C:ak= *_i32(a,uint32(l0))
d= *_i32(a,uint32(ak)+76)
z= *_i32(a,uint32(l0+24)+4)
A= *_i32(a,uint32(l0+k)+4)
if A!=0{goto D
}
E:if z!=0{goto F
}
G:aw= *_i32(a,uint32(l0))
B=Fn25596(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if B== -37{goto H
}
E=B
I:return E
b:return-39
d:J= *_i32(a,uint32(b)+12)
m.T0[J].(func(*base.Module,int32,int32))(m,l,b)
a=m.M
K=m.ExcPending
if K==0{*_i32(a,uint32(l0)+60)=0
goto e
}
a:return 0
f:L= *_i32(a,uint32(b)+12)
m.T0[L].(func(*base.Module,int32,int32))(m,n,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
goto g
h:O= *_i32(a,uint32(b)+12)
m.T0[O].(func(*base.Module,int32,int32))(m,o,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+128)=0
goto i
j:Q= *_i32(a,uint32(b)+12)
m.T0[Q].(func(*base.Module,int32,int32))(m,p,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
goto k
l:S= *_i32(a,uint32(b)+12)
m.T0[S].(func(*base.Module,int32,int32))(m,q,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
goto m
n:U= *_i32(a,uint32(b)+12)
m.T0[U].(func(*base.Module,int32,int32))(m,r,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+164)=0
goto o
p:W= *_i32(a,uint32(b)+12)
m.T0[W].(func(*base.Module,int32,int32))(m,s,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+192)=0
goto q
r:Y= *_i32(a,uint32(b)+12)
m.T0[Y].(func(*base.Module,int32,int32))(m,t,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+204)=0
goto s
t:aa= *_i32(a,uint32(b)+12)
m.T0[aa].(func(*base.Module,int32,int32))(m,u,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+216)=0
goto u
v:ac= *_i32(a,uint32(b)+12)
m.T0[ac].(func(*base.Module,int32,int32))(m,v,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+228)=0
goto w
x:ae= *_i32(a,uint32(b)+12)
m.T0[ae].(func(*base.Module,int32,int32))(m,w,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+240)=0
goto y
z:ag= *_i32(a,uint32(b)+12)
m.T0[ag].(func(*base.Module,int32,int32))(m,x,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+252)=0
goto A
B:ai= *_i32(a,uint32(b)+12)
m.T0[ai].(func(*base.Module,int32,int32))(m,y,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+116)=0
goto C
D:c=A
J:e= *_i32(a,uint32(c))
i= *_i32(a,uint32(c)+4)
if i!=0{goto K
}
al= *_i32(a,uint32(c)+8)
*_i32(a,uint32(al)+4)=e
L:if e!=0{goto M
}
am= *_i32(a,uint32(c)+8)
*_i32(a,uint32(am))=i
N:an= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(d)+12)
m.T0[ao].(func(*base.Module,int32,int32))(m,an,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(d)+12)
m.T0[aq].(func(*base.Module,int32,int32))(m,c,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if e!=0{c=e
goto J
}
goto E
K: *_i32(a,uint32(i))=e
goto L
M: *_i32(a,uint32(e)+4)=i
goto N
F:f=z
O:g= *_i32(a,uint32(f))
j= *_i32(a,uint32(f)+4)
if j!=0{goto P
}
as= *_i32(a,uint32(f)+8)
*_i32(a,uint32(as)+4)=g
Q:if g!=0{goto R
}
at= *_i32(a,uint32(f)+8)
*_i32(a,uint32(at))=j
S:au= *_i32(a,uint32(d)+12)
m.T0[au].(func(*base.Module,int32,int32))(m,f,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if g!=0{f=g
goto O
}
goto G
P: *_i32(a,uint32(j))=g
goto Q
R: *_i32(a,uint32(g)+4)=j
goto S
H:ay= *_i32(a,uint32(l0))
C= *_i32(a,uint32(ay)+76)
az= *_i32(a,uint32(C)+96)
if az==0{goto T
}
D=Fn25744(m,C,aC)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if D==0{goto c
}
E=D
goto I
T:return-37
}
func Fn25987(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,ae,g,E,af,i,r,j,n,ag,s,F,G,H,I,J int32
var ah,t,K,k,ai,b,aj,f,ak,al,am,an,ao,ap,aq,ar int32
var as,L,at,au,u,v,av,N,aw,O,ax,ay,l,P,Q,az int32
var aA,h,c,aB,aC,aD,o,R,aE,aF,aG,aH,aI,aJ,aK,S int32
var aL,w,T,aM,U,aN,aO,aP,x,d,aQ,aR,aS,p,V,aT int32
var aU,aV,aW,aX,aY,aZ,W,a0,y,X,a1,Y,a2,a3,a4,e int32
var a5,a6,a7,q,Z,a8,a9,ba,bb,bc,bd,be,aa,bf,z,ab int32
var bg,ac,bh,bi,bj int32
var ad,bk,bl,bm,bn,bo,bp,bq,br,bs,A,B,C int64
D=0
ae=m.G0
g=ae-32
m.G0=g
*_i32(a,uint32(g)+8)=D
*_i64(a,uint32(g))=0
E= *_i32(a,uint32(l0)+404)
af=int32(*_u8(a,uint32(E)+304))
if 2<uint32((af-1)&255){x=29
goto b
}
i=E
r=D
f:j=r<<2
n= *_i32(a,uint32(i+j)+308)
if n==0{goto g
}
s=29
if n&-2!=4{h=s
goto a
}
F= *_i32(a,uint32(i)+20)
if F==0{h=s
goto a
}
G=2
if l1==G{goto h
}
H=n
i:I=28
J=i+H*I
ah= *_i32(a,uint32(J)+44)
t=F+ah*I
K= *_i32(a,uint32(t)+12)
if K==0{h=s
goto a
}
k=J+36
ai= *_i32(a,uint32(k))
if ai==1{goto j
}
b=Fn25953(m,164)
a=m.M
if b!=0{goto k
}
l: *_i32(a,uint32(g+j))=b
if b==0{goto m
}
f= *_i32(a,uint32(t)+12)
bk= *_i64(a,uint32(f))
*_i64(a,uint32(b))=bk
bl= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=bl
bm= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+16)=bm
ak= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b)+64)=ak
al= *_i32(a,uint32(f)+76)
*_i32(a,uint32(b)+76)=al
am=int32(*_u16(a,uint32(f)+80))
*_u16(a,uint32(b)+80)=uint16(am)
an= *_i32(a,uint32(f)+82)
*_i32(a,uint32(b)+82)=an
ao= *_i32(a,uint32(f)+88)
*_i32(a,uint32(b)+88)=ao
bn= *_i64(a,uint32(f)+92)
*_i64(a,uint32(b)+92)=bn
bo= *_i64(a,uint32(f)+100)
*_i64(a,uint32(b)+100)=bo
bp= *_i64(a,uint32(f)+108)
*_i64(a,uint32(b)+108)=bp
bq= *_i64(a,uint32(f)+116)
*_i64(a,uint32(b)+116)=bq
br= *_i64(a,uint32(f)+124)
*_i64(a,uint32(b)+124)=br
ap=int32(*_u8(a,uint32(f)+132))
*_u8(a,uint32(b)+132)=uint8(ap)
aq=int32(*_u8(a,uint32(f)+133))
*_u8(a,uint32(b)+133)=uint8(aq)
ar= *_i32(a,uint32(l0)+44)
bs= *_i64(a,uint32(ar))
*_i64(a,uint32(b))=bs
*_i32(a,uint32(g)+16)=1
as= *_i32(a,uint32(l0)+404)
L=Fn25984(m,as,k,b,g+16)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
if L!=0{h=L
goto a
}
au= *_i32(a,uint32(k))
if au!=0{goto n
}
o: *_i32(a,uint32(g+20+j))=b
ay= *_i32(a,uint32(l0)+404)
l=ay
d:P=r+1
Q=int32(*_u8(a,uint32(l)+304))
if uint32(P)<uint32(Q){i=l
r=P
goto f
}
az= *_i32(a,uint32(l))
aA=Fn25994(m,l2,az- -64,Q,g+20,l1)
a=m.M
h=aA
a:c= *_i32(a,uint32(g))
if c==0{x=h
goto b
}
aB=m.G0
aC=m.G4
if aB-aC<65536{goto p
}
aD=m.G0
m.G0=aD-32
o= *_i32(a,uint32(c)+160)
if o!=0{goto q
}
r:aE= *_i32(a,uint32(c)+12)
if aE!=0{goto s
}
t:aJ= *_i32(a,uint32(c)+60)
if aJ!=0{goto u
}
v:S=0
*_i32(a,uint32(c)+60)=S
*_i64(a,uint32(c)+52)=0
Fn25955(m,c+68)
a=m.M
Fn25955(m,c+136)
a=m.M
Fn25955(m,c+144)
a=m.M
aL= *_i32(a,uint32(c)+156)
if aL!=0{goto w
}
x:aO= *_i32(a,uint32(c)+152)
Fn38023(m,aO)
a=m.M
*_i64(a,uint32(c)+152)=0
Fn38023(m,c)
a=m.M
aP=m.G0
m.G0=aP+32
x=h
b:d= *_i32(a,uint32(g)+4)
if d!=0{goto y
}
z:e= *_i32(a,uint32(g)+8)
if e!=0{goto A
}
B:m.G0=g+32
return x
g:ag= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(g+20+j))=ag
l=i
goto d
h:H=n|G
goto i
j: *_i32(a,uint32(g+20+j))=K
l=i
goto d
k:base.MemoryFill(m,b+20,int32(0),int32(144))
aj=2
*_u16(a,uint32(b)+80)=uint16(aj)
*_i32(a,uint32(b)+76)=131074
*_i32(a,uint32(b)+16)=1
ad=0
*_i64(a,uint32(b))=ad
*_i64(a,uint32(b)+8)=ad
goto l
m:h=26
goto a
c:return 0
n:u=0
v=t
C:av= *_i32(a,uint32(l0)+404)
N=Fn25985(m,av,k,b,v,u)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
if N!=0{h=N
goto a
}
O=u+1
ax= *_i32(a,uint32(k))
if uint32(O)<uint32(ax){u=O
v=v+28
goto C
}
goto o
p:base.Wasm_trap_unreachable()
for{}
q:R= *_i32(a,uint32(o))
if R!=0{goto D
}
E:Fn25955(m,o+144)
a=m.M
Fn38023(m,o)
a=m.M
goto r
D:Fn25935(m,R)
a=m.M
goto E
s:aF= *_i32(a,uint32(c)+48)
if aF!=0{goto F
}
G: *_i32(a,uint32(c)+48)=0
A=0
*_i64(a,uint32(c)+40)=A
*_i64(a,uint32(c)+32)=A
*_i64(a,uint32(c)+24)=A
goto t
F:aG= *_i32(a,uint32(c)+24)
Fn38023(m,aG)
a=m.M
aH= *_i32(a,uint32(c)+28)
Fn38023(m,aH)
a=m.M
aI= *_i32(a,uint32(c)+32)
Fn38023(m,aI)
a=m.M
goto G
u:aK= *_i32(a,uint32(c)+52)
Fn38023(m,aK)
a=m.M
goto v
w:w=20
T=S
H:aM= *_i32(a,uint32(c)+152)
Fn25955(m,aM+w)
a=m.M
U=T+1
aN= *_i32(a,uint32(c)+156)
if uint32(U)<uint32(aN){w=w+28
T=U
goto H
}
goto x
y:aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto I
}
aS=m.G0
m.G0=aS-32
p= *_i32(a,uint32(d)+160)
if p!=0{goto J
}
K:aT= *_i32(a,uint32(d)+12)
if aT!=0{goto L
}
M:aY= *_i32(a,uint32(d)+60)
if aY!=0{goto N
}
O:W=0
*_i32(a,uint32(d)+60)=W
*_i64(a,uint32(d)+52)=0
Fn25955(m,d+68)
a=m.M
Fn25955(m,d+136)
a=m.M
Fn25955(m,d+144)
a=m.M
a0= *_i32(a,uint32(d)+156)
if a0!=0{goto P
}
Q:a3= *_i32(a,uint32(d)+152)
Fn38023(m,a3)
a=m.M
*_i64(a,uint32(d)+152)=0
Fn38023(m,d)
a=m.M
a4=m.G0
m.G0=a4+32
goto z
I:base.Wasm_trap_unreachable()
for{}
J:V= *_i32(a,uint32(p))
if V!=0{goto R
}
S:Fn25955(m,p+144)
a=m.M
Fn38023(m,p)
a=m.M
goto K
R:Fn25935(m,V)
a=m.M
goto S
L:aU= *_i32(a,uint32(d)+48)
if aU!=0{goto T
}
U: *_i32(a,uint32(d)+48)=0
B=0
*_i64(a,uint32(d)+40)=B
*_i64(a,uint32(d)+32)=B
*_i64(a,uint32(d)+24)=B
goto M
T:aV= *_i32(a,uint32(d)+24)
Fn38023(m,aV)
a=m.M
aW= *_i32(a,uint32(d)+28)
Fn38023(m,aW)
a=m.M
aX= *_i32(a,uint32(d)+32)
Fn38023(m,aX)
a=m.M
goto U
N:aZ= *_i32(a,uint32(d)+52)
Fn38023(m,aZ)
a=m.M
goto O
P:y=20
X=W
V:a1= *_i32(a,uint32(d)+152)
Fn25955(m,a1+y)
a=m.M
Y=X+1
a2= *_i32(a,uint32(d)+156)
if uint32(Y)<uint32(a2){y=y+28
X=Y
goto V
}
goto Q
A:a5=m.G0
a6=m.G4
if a5-a6<65536{goto W
}
a7=m.G0
m.G0=a7-32
q= *_i32(a,uint32(e)+160)
if q!=0{goto X
}
Y:a8= *_i32(a,uint32(e)+12)
if a8!=0{goto Z
}
aa:bd= *_i32(a,uint32(e)+60)
if bd!=0{goto ab
}
ac:aa=0
*_i32(a,uint32(e)+60)=aa
*_i64(a,uint32(e)+52)=0
Fn25955(m,e+68)
a=m.M
Fn25955(m,e+136)
a=m.M
Fn25955(m,e+144)
a=m.M
bf= *_i32(a,uint32(e)+156)
if bf!=0{goto ad
}
e:bi= *_i32(a,uint32(e)+152)
Fn38023(m,bi)
a=m.M
*_i64(a,uint32(e)+152)=0
Fn38023(m,e)
a=m.M
bj=m.G0
m.G0=bj+32
goto B
W:base.Wasm_trap_unreachable()
for{}
X:Z= *_i32(a,uint32(q))
if Z!=0{goto ae
}
af:Fn25955(m,q+144)
a=m.M
Fn38023(m,q)
a=m.M
goto Y
ae:Fn25935(m,Z)
a=m.M
goto af
Z:a9= *_i32(a,uint32(e)+48)
if a9!=0{goto ag
}
ah: *_i32(a,uint32(e)+48)=0
C=0
*_i64(a,uint32(e)+40)=C
*_i64(a,uint32(e)+32)=C
*_i64(a,uint32(e)+24)=C
goto aa
ag:ba= *_i32(a,uint32(e)+24)
Fn38023(m,ba)
a=m.M
bb= *_i32(a,uint32(e)+28)
Fn38023(m,bb)
a=m.M
bc= *_i32(a,uint32(e)+32)
Fn38023(m,bc)
a=m.M
goto ah
ab:be= *_i32(a,uint32(e)+52)
Fn38023(m,be)
a=m.M
goto ac
ad:z=20
ab=aa
ai:bg= *_i32(a,uint32(e)+152)
Fn25955(m,bg+z)
a=m.M
ac=ab+1
bh= *_i32(a,uint32(e)+156)
if uint32(ac)<uint32(bh){z=z+28
ab=ac
goto ai
}
goto e
goto e
}
func Fn27514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var X,w,I,x,r,J,y,K,b,c,L,Y,N,O,n,s int32
var t,P,f,Z,aa,g,ab,ac,Q,R,h,z,u,ad,A,d int32
var i,j,ae,af,k,ag,ah,S,v,T,U,B,ai,aj,C,V int32
var D,o,E,p,l,e,ak,al,F,G,q,W,H int32
X= *_i32(a,uint32(l0)+580)
if X!=0{goto h
}
y=4
if 16777215<uint32(l3){goto i
}
if 65535<uint32(l3){goto j
}
if uint32(l3)<256{goto k
}
K=2
l:b=K
c=y
a: *_i32(a,uint32(l5))=b
*_i32(a,uint32(l6))=c
L=4
if base.B2i32(b==L)&base.B2i32(c==L)!=0{H=l2
goto f
}
Y= *_i32(a,uint32(l0)+580)
if Y!=0{goto m
}
B=0
ai= *_i32(a,uint32(l0)+4)
aj= *_i32(a,uint32(l0))
C=ai*aj
if B<C{goto n
}
V=B
o:D=V
o=0
E=C-1
p=B
p:if D==0{goto q
}
if E!=0{goto r
}
F=o
G=p
q=l2-o
s:if q!=0{goto t
}
u:W=1
D=D-W
o=F+q
E=E-W
p=q+G
goto p
h:if l3<0{goto v
}
w=l3<<1
if 16777215<uint32(w){x=4
goto g
}
if 65535<uint32(w){x=3
goto g
}
if uint32(w)<256{goto w
}
I=2
x:x=I
g:r=x
y:if 16777215<uint32(l4){goto z
}
if 65535<uint32(l4){goto A
}
if uint32(l4)<256{goto B
}
J=2
C:b=r
c=J
goto a
v:r= -1
goto y
w:I=1
goto x
z:b=r
c=4
goto a
A:b=r
c=3
goto a
B:J=1
goto C
i:b=4
c=y
goto a
j:b=3
c=y
goto a
k:K=1
goto l
f:return H
m:N=0
if b<4{goto D
}
O=N
E:n=N
s=0
t=0
F:P= *_i32(a,uint32(l0))
if P<=t{H=n
goto f
}
if t<P-1{goto G
}
Q=n
R=s
H:h=Q
z=0
u=R
I:ad= *_i32(a,uint32(l0)+4)
if z<ad{goto J
}
n=h
s=u
t=t+1
goto F
D:O=32-b<<3
goto E
G:f=l1+n
Z= *_i32(a,uint32(l1+s))
aa= *_i32(a,uint32(l0)+4)
g=Z+aa*(b-4)
switch c-1{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
default:}
b:Q=n+c
R=s+4
goto H
N: *_i32(a,uint32(f))=g
goto b
M: *_u8(a,uint32(f))=uint8(g)
ab=int32(uint32(g)>>16)
*_u8(a,uint32(f)+2)=uint8(ab)
ac=int32(uint32(g)>>8)
*_u8(a,uint32(f)+1)=uint8(ac)
goto b
L: *_u16(a,uint32(f))=uint16(g)
goto b
K: *_u8(a,uint32(f))=uint8(g)
goto b
J:A=u+4
d= *_i32(a,uint32(l1+u))
if d<0{goto O
}
k=l1+h
switch b-1{case 0:goto P
case 1:goto Q
case 2:goto R
case 3:goto S
default:}
c:S=h+b
v=d+1
if v!=0{goto T
}
U:T=S+v
U=v+A
V:h=T
z=z+1
u=U
goto I
O:i=l1+h
j=int32(uint32(d)>>(uint(O)%32))
switch b-1{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
default:}
d:T=h+b
U=A
goto V
Z: *_i32(a,uint32(i))=j
goto d
Y: *_u8(a,uint32(i))=uint8(j)
ae=int32(uint32(j)>>16)
*_u8(a,uint32(i)+2)=uint8(ae)
af=int32(uint32(j)>>8)
*_u8(a,uint32(i)+1)=uint8(af)
goto d
X: *_u16(a,uint32(i))=uint16(j)
goto d
W: *_u8(a,uint32(i))=uint8(j)
goto d
S: *_i32(a,uint32(k))=d
goto c
R: *_u8(a,uint32(k))=uint8(d)
ag=int32(uint32(d)>>16)
*_u8(a,uint32(k)+2)=uint8(ag)
ah=int32(uint32(d)>>8)
*_u8(a,uint32(k)+1)=uint8(ah)
goto c
Q: *_u16(a,uint32(k))=uint16(d)
goto c
P: *_u8(a,uint32(k))=uint8(d)
goto c
T:base.MemoryCopy(m,l1+S,l1+A,v)
goto U
n:V=C
goto o
q:H=p
goto f
r:l=l1+p
e= *_i32(a,uint32(l1+o))
switch b-1{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
default:}
e:F=o+4
G=p+b
q=e+1
goto s
ad: *_i32(a,uint32(l))=e
goto e
ac: *_u8(a,uint32(l))=uint8(e)
ak=int32(uint32(e)>>16)
*_u8(a,uint32(l)+2)=uint8(ak)
al=int32(uint32(e)>>8)
*_u8(a,uint32(l)+1)=uint8(al)
goto e
ab: *_u16(a,uint32(l))=uint16(e)
goto e
aa: *_u8(a,uint32(l))=uint8(e)
goto e
t:base.MemoryCopy(m,l1+G,l1+F,q)
goto u
}
func Fn29261(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var U,V,W,X,Y,s,t,Z,u,v,w,c,e,aa,x,y int32
var z,d,f,ab,A,B,k,l,g,ac,C,D,n,o,h,ad int32
var E,i,F,G,j,H,ae,af,I,p,J,ag,ah,K,q,L int32
var b,r,ai,aj,ak,N,O,P,Q,R,S,al,am,an,ao,ap int32
var aq int32
var T,ar int64
U=int32(*_u8(a,uint32(l1)+uint32(_consts[174])))
*_i32(a,uint32(l0))=U
V=int32(*_u8(a,uint32(l1)+uint32(_consts[175])))
*_u8(a,uint32(l0)+8)=uint8(V)
W= *_i32(a,uint32(l1)+uint32(_consts[176]))
*_i32(a,uint32(l0)+12)=W
X=int32(*_u8(a,uint32(l1)+uint32(_consts[177])))
if X!=0{Y= *_i32(a,uint32(l1)+uint32(_consts[178]))
if Y!=0{s=l5
}else{s=0
}
t=s
}else{t=0
}
*_i32(a,uint32(l0)+4)=t
Z= *_i32(a,uint32(l2)+uint32(_consts[179]))
u=Z<<3
v=int32(*_i16(a,uint32(l4)+2))
w=v-8184
if w<u{c=u
}else{c=w
}
if c<= -16383{e= -16383
}else{e=c
}
*_i32(a,uint32(l0)+16)=e
aa= *_i32(a,uint32(l2)+uint32(_consts[180]))
x=aa<<3
y=int32(*_i16(a,uint32(l4)))
z=y-8184
if z<x{d=x
}else{d=z
}
if d<= -16383{f= -16383
}else{f=d
}
*_i32(a,uint32(l0)+24)=f
ab= *_i32(a,uint32(l2)+uint32(_consts[181]))
A=ab<<3
B=v+8184
if A<B{k=A
}else{k=B
}
if k<c{l=c
}else{l=k
}
if 16383<=l{g=16383
}else{g=l
}
*_i32(a,uint32(l0)+20)=g
ac= *_i32(a,uint32(l2)+uint32(_consts[182]))
C=ac<<3
D=y+8184
if C<D{n=C
}else{n=D
}
if n<d{o=d
}else{o=n
}
if 16383<=o{h=16383
}else{h=o
}
*_i32(a,uint32(l0)+28)=h
ad= *_i32(a,uint32(l1)+uint32(_consts[183]))
if ad==3{E= *_i32(a,uint32(l2)+224)
i= -64-E<<5
if i<f{F=f
}else{F=i
}
*_i32(a,uint32(l0)+24)=F
G= *_i32(a,uint32(l2)+228)
j= -64-G<<5
if j<e{H=e
}else{H=j
}
*_i32(a,uint32(l0)+16)=H
ae= *_i32(a,uint32(l1)+uint32(_consts[184]))
af=int32(*_u8(a,uint32(l3)+uint32(_consts[185])))
I=ae<<3-(E+af)<<5- -64
if i<I{p=I
}else{p=i
}
if h<p{J=h
}else{J=p
}
*_i32(a,uint32(l0)+28)=J
ag= *_i32(a,uint32(l1)+uint32(_consts[186]))
ah=int32(*_u8(a,uint32(l3)+uint32(_consts[187])))
K=ag<<3-(G+ah)<<5- -64
if j<K{q=K
}else{q=j
}
if g<q{L=g
}else{L=q
}
*_i32(a,uint32(l0)+20)=L
}else{}
b=l0+32
r= *_i32(a,uint32(l2)+uint32(_consts[188]))
ai= *_i32(a,uint32(l2)+uint32(_consts[189]))
aj= *_i32(a,uint32(l2)+uint32(_consts[190]))
*_i32(a,uint32(b))=l4
*_i32(a,uint32(b)+28)=aj
*_i32(a,uint32(b)+24)=ai
ak=0
*_u8(a,uint32(b)+8)=uint8(ak)
N=int32(*_i16(a,uint32(l4)+2))
O= -1
P=31
Q=int32(*_i16(a,uint32(l4)))
R=3
*_i32(a,uint32(b)+4)=((N+int32(uint32(N^O)>>(uint(P)%32)))<<13+24576)&-65536|int32(uint32(Q+int32(uint32(Q^O)>>(uint(P)%32))+R)>>(uint(R)%32))&65535
if r!=0{*_i32(a,uint32(b)+12)=r
S= *_i32(a,uint32(r)+uint32(_consts[191]))
al= *_i32(a,uint32(S))
*_i32(a,uint32(b)+16)=al
am= *_i32(a,uint32(S)+4)
*_i32(a,uint32(b)+20)=am
}else{}
an=int32(*_u8(a,uint32(l3)+uint32(_consts[192])))
*_i32(a,uint32(l0)+108)=an
ao=int32(*_u8(a,uint32(l3)+uint32(_consts[193])))
*_i32(a,uint32(l0)+104)=ao
*_i32(a,uint32(l0)+76)=l2+24
*_i32(a,uint32(l0)+72)=l2+272
ap= *_i32(a,uint32(l1))
aq=int32(*_u8(a,uint32(l1)+uint32(_consts[194])))
T=0
*_i64(a,uint32(l0)+88)=T
*_i64(a,uint32(l0)+80)=T
*_u8(a,uint32(l0)+68)=uint8(aq)
*_i32(a,uint32(l0)+64)=ap+l3*56+52144
ar= *_i64(a,uint32(l2)+uint32(_consts[195]))
*_i64(a,uint32(l0)+96)=ar
return
}
func Fn29281(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aK,f,aL,N,j,O,o,p,aM,aN,P,Q,R,q,S,bi int32
var bj,T,aO,r,bk,aP,aQ,k,s,l,U,t,aR,aS,V,W int32
var X,u,Y,bl,bm,Z,aT,v,bn,aU,aV,b,w,aa,g,c int32
var x,ab,h,d,y,ac,i,z,e,n,ad,ae,A,aW,aX,af int32
var ag,ah,B,ai,bo,bp,aj,aY,C,bq,aZ,a0,ak,al,am,D int32
var a1,a2,an,ao,ap,E,aq,br,bs,ar,a3,F,bt,a4,a5,as int32
var at,au,G,a6,a7,av,aw,ax,H,ay,bu,bv,az,a8,I,bw int32
var a9,ba,aA,aB,aC,J,bb,bc,aD,aE,aF,K,aG,bx,by,aH int32
var bd,L,bz,be,bf,aI,aJ,bg,bh int32
_,_,_,_,_,_=bk,bn,bq,bt,bw,bz
aK=0
f=l3+l4
if l5==aK{k=2147483647
s=0
l=aK
U=l0
for{if s<=f{t=0
aR=int32(4)<<(uint(l2)%32)
if t<aR{aS=aR
}else{aS=t
}
V=U
W=l1
X=aS
u=t
Y=t
for{if X!=0{bl=int32(*_i16(a,uint32(V)))
bm=int32(*_i16(a,uint32(W)))
Z=bl-bm
aT=2
V=V+aT
W=W+aT
X=X-1
u=Z+u
Y=Z*Z+Y
continue
}
break
break
}
v=Y-int32(uint32(u*u)>>(uint(l2+2)%32))
bn=base.B2i32(v<k)
if v<k{aU=v
}else{aU=k
}
if v<k{aV=s
}else{aV=l
}
k=aU
s=s+16
l=aV
U=U+32
continue
}
break
break
}
b=k
w= -8
aa=l0+l<<1-16
g=l
for{if 9<=w{break
}
aC=w+l
if aC<0{aI=b
aJ=g
}else{if f<aC{aI=b
aJ=g
}else{J=0
bb=int32(4)<<(uint(l2)%32)
if J<bb{bc=bb
}else{bc=J
}
aD=aa
aE=l1
aF=bc
K=J
aG=J
for{if aF!=0{bx=int32(*_i16(a,uint32(aD)))
by=int32(*_i16(a,uint32(aE)))
aH=bx-by
bd=2
aD=aD+bd
aE=aE+bd
aF=aF-1
K=aH+K
aG=aH*aH+aG
continue
}
break
break
}
L=aG-int32(uint32(K*K)>>(uint(l2+2)%32))
bz=base.B2i32(L<b)
if L<b{be=L
}else{be=b
}
if L<b{bf=aC
}else{bf=g
}
aI=be
aJ=bf
}
}
b=aI
w=w+16
aa=aa+32
g=aJ
continue
break
}
c=b
x= -4
ab=l0+g<<1-8
h=g
for{if 5<=x{break
}
au=x+g
if au<0{aA=c
aB=h
}else{if f<au{aA=c
aB=h
}else{G=0
a6=int32(4)<<(uint(l2)%32)
if G<a6{a7=a6
}else{a7=G
}
av=ab
aw=l1
ax=a7
H=G
ay=G
for{if ax!=0{bu=int32(*_i16(a,uint32(av)))
bv=int32(*_i16(a,uint32(aw)))
az=bu-bv
a8=2
av=av+a8
aw=aw+a8
ax=ax-1
H=az+H
ay=az*az+ay
continue
}
break
break
}
I=ay-int32(uint32(H*H)>>(uint(l2+2)%32))
bw=base.B2i32(I<c)
if I<c{a9=I
}else{a9=c
}
if I<c{ba=au
}else{ba=h
}
aA=a9
aB=ba
}
}
c=aA
x=x+8
ab=ab+16
h=aB
continue
break
}
d=c
y= -2
ac=l0+h<<1-4
i=h
for{if 3<=y{break
}
am=y+h
if am<0{as=d
at=i
}else{if f<am{as=d
at=i
}else{D=0
a1=int32(4)<<(uint(l2)%32)
if D<a1{a2=a1
}else{a2=D
}
an=ac
ao=l1
ap=a2
E=D
aq=D
for{if ap!=0{br=int32(*_i16(a,uint32(an)))
bs=int32(*_i16(a,uint32(ao)))
ar=br-bs
a3=2
an=an+a3
ao=ao+a3
ap=ap-1
E=ar+E
aq=ar*ar+aq
continue
}
break
break
}
F=aq-int32(uint32(E*E)>>(uint(l2+2)%32))
bt=base.B2i32(F<d)
if F<d{a4=F
}else{a4=d
}
if F<d{a5=am
}else{a5=i
}
as=a4
at=a5
}
}
d=as
y=y+4
ac=ac+8
i=at
continue
break
}
z= -1
e=d
n=i
ad=l0+i<<1-2
for{if 1<z{bg=e
bh=n
break
}
ae=z+i
if ae<0{ak=e
al=n
}else{if f<ae{ak=e
al=n
}else{A=0
aW=int32(4)<<(uint(l2)%32)
if A<aW{aX=aW
}else{aX=A
}
af=ad
ag=l1
ah=aX
B=A
ai=A
for{if ah!=0{bo=int32(*_i16(a,uint32(af)))
bp=int32(*_i16(a,uint32(ag)))
aj=bo-bp
aY=2
af=af+aY
ag=ag+aY
ah=ah-1
B=aj+B
ai=aj*aj+ai
continue
}
break
break
}
C=ai-int32(uint32(B*B)>>(uint(l2+2)%32))
bq=base.B2i32(C<e)
if C<e{aZ=C
}else{aZ=e
}
if C<e{a0=ae
}else{a0=n
}
ak=aZ
al=a0
}
}
z=z+2
e=ak
n=al
ad=ad+4
continue
break
}
}else{aL=0
N=l0
j=2147483647
O=aL
o=aL
for{if f|f>>31+1==o{bg=j
bh=O
break
}
p=0
aM=int32(4)<<(uint(l2)%32)
if p<aM{aN=aM
}else{aN=p
}
P=N
Q=l1
R=aN
q=p
S=p
for{if R!=0{bi=int32(*_i16(a,uint32(P)))
bj=int32(*_i16(a,uint32(Q)))
T=bi-bj
aO=2
P=P+aO
Q=Q+aO
R=R-1
q=T+q
S=T*T+S
continue
}
break
break
}
r=S-int32(uint32(q*q)>>(uint(l2+2)%32))
bk=base.B2i32(r<j)
if r<j{aP=r
}else{aP=j
}
if r<j{aQ=o
}else{aQ=O
}
N=N+2
j=aP
O=aQ
o=o+1
continue
break
}
}
*_i32(a,uint32(l6))=bg
return bh-l3
}
func Fn29662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ae,af,ag,f,A,ah,i,g,dW,j,o,dX,dY,ci,cj,c int32
var b,dZ,d0,ai,k,d,d1,ck,h,e,aj,cl,ak,al,B,C int32
var cm,cn,co,cp,cq,cr,cs,ct,am,an,ao,ap,cu,D,E,cv int32
var d2,d3,cw,cx,cy,cz,d4,cA,cB,cC,cD,cE,aq,ar,as,at int32
var cF,F,G,cG,d5,d6,cH,cI,cJ,cK,d7,cL,cM,cN,cO,cP int32
var cQ,cR,cS,au,av,aw,ax,cT,H,I,d8,d9,cU,cV,cW,cX int32
var cY,cZ,c0,c1,c2,ay,az,aA,aB,c3,J,K,ea,eb,c4,c5 int32
var c6,c7,c8,c9,da,L,ec,ed,p,N,ee,ef,eg,eh,ei,ej int32
var t,db,aC,aD,u,aE,O,P,Q,dc,dd,de,df,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,dg,ek,el,em,dh,aQ,di,dj int32
var dk,dl,R,aR,aS,aT,aU,aV,aW,aX,v,aY,aZ,a0,en,eo int32
var dm,ep,eq,q,dn,er,es,et,do,a1,dp,a2,dq,S,a3,a4 int32
var a5,a6,a7,a8,a9,T,ba,bb,eu,ev,U,dr,ew,ex,ey,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,V,bl,bm,ez,W,eA,ds,eB int32
var eC,eD,X,dt,du,dv,dw,dx,bn,bo,bp,bq,br,bs,bt,bu int32
var eE,eF,dy,dz,dA,dB,Y,Z,eG,eH,r,aa,eI,eJ,eK,eL int32
var eM,eN,w,dC,bv,bw,x,dD,dE,dF,dG,bx,by,bz,bA,bB int32
var bC,bD,bE,bF,bG,dH,eO,eP,eQ,y,eR,dI,dJ,dK,dL,bH int32
var bI,bJ,bK,bL,bM,z,bN,bO,bP,s,eS,eT,dM,eU,eV,bQ int32
var dN,eW,eX,eY,dO,bR,dP,bS,bT,bU,bV,bW,bX,bY,ab,bZ int32
var b0,b1,eZ,e0,l,dQ,e1,e2,e3,b2,b3,b4,b5,b6,b7,ac int32
var b8,b9,ca,e4,n,e5,dR,e6,e7,e8,dS,e9,dT,dU,cb,dV int32
var cc,cd,ce,fa,cf,cg,ch,ad int32
ae=l2
af=l3
ag=l4
f=l0
A=0
ah=l5
k:if!(A<=0){return
}
i= *_i32(a,uint32(ag))
g= *_i32(a,uint32(ae))
dW= *_i32(a,uint32(l0)+4048)
j= *_i32(a,uint32(dW))
o= *_i32(a,uint32(l0)+uint32(_consts[196]))
*_i32(a,uint32(j)+68)=o
dX= *_i32(a,uint32(f+24))
dY= *_i32(a,uint32(f+20))
ci=1
cj=int32(*_u8(a,uint32(dX+(l1<<2+24791040+dY<<(uint(ci)%32)))))
c=int32(*_u8(a,uint32(cj)+uint32(_consts[197])))
b=int32(*_u8(a,uint32(cj)+uint32(_consts[198])))
dZ= *_i32(a,uint32(l0)+uint32(_consts[199]))
d0= *_i32(a,uint32(dZ)+140)
ai=int32(uint32(d0)>>3)&ci
k= *_i32(a,uint32(f+28))
d= *_i32(a,uint32(af))
d1=int32(*_i8(a,uint32(j)+17))
if d1<=0{goto e
}
ck=int32(*_u8(a,uint32(j)+75))
if ck&254!=2{goto e
}
h=j+68
e= *_i32(a,uint32(ah))
if A!=0{goto f
}
if ck!=3{goto f
}
aj=int32(*_u8(a,uint32(j)+74))
if ai==0{goto l
}
cl=1
ak=int32(uint32(g)>>(uint(cl)%32))
al=int32(uint32(i)>>(uint(cl)%32))
B= *_i32(a,uint32(l0)+uint32(_consts[200]))
C=0
switch aj{case 0:goto m
case 1:goto n
default:}
a:c9=ak
da=al
o:L=int32(*_u8(a,uint32(j)))
ec=int32(*_u8(a,uint32(L)+uint32(_consts[201])))
ed=int32(*_u8(a,uint32(L)+uint32(_consts[202])))
p=int32(*_u8(a,uint32(L)+uint32(_consts[198])))
N= *_i32(a,uint32(f+44))
ee=int32(*_u8(a,uint32(h)+7))
if ee==2{goto p
}
ej= *_i32(a,uint32(h))
t=ej
q:db=2
aC=base.B2i32(db<<(uint(ed)%32)==b)
aD=base.B2i32(db<<(uint(ec)%32)==c)
u=0
aE=1
O=da<<(uint(aE)%32)
P=c9<<(uint(aE)%32)
Q=k<<(uint(aE)%32)
if aC|aD==u{goto r
}
if aC!=1{goto g
}
if aD!=1{goto g
}
di=0
if di<c{goto s
}
dj=di
t:dk=0
if dk<b{goto u
}
dl=dk
v:R=1
aR=Q
aS=t
aT=O
aU=P
aV=u
w:if aV==dj{goto b
}
aW=aU
aX=dl
v=aS
aY=aR
aZ=aT
x:if aX!=0{goto y
}
aR=aR+N<<(uint(R)%32)
aS=aS+p<<(uint(R)%32)
aT=e<<(uint(R)%32)+aT
aU=d<<(uint(R)%32)+aU
aV=aV+1
goto w
c:ad=4
ae=ae+ad
af=af+ad
ag=ag+ad
f=f+1336
A=A+1
ah=ah+ad
goto k
e:if ai!=0{goto z
}
fa= *_i32(a,uint32(f+44))
cf=g
cg=k
ch=c
A:if 0<ch{goto B
}
goto c
h:Z=int32(*_u8(a,uint32(j)))
eG=int32(*_u8(a,uint32(Z)+uint32(_consts[201])))
eH=int32(*_u8(a,uint32(Z)+uint32(_consts[202])))
r=int32(*_u8(a,uint32(Z)+uint32(_consts[198])))
aa= *_i32(a,uint32(f+44))
eI=int32(*_u8(a,uint32(h)+7))
if eI==2{goto C
}
eN= *_i32(a,uint32(h))
w=eN
D:dC=2
bv=base.B2i32(dC<<(uint(eH)%32)==b)
bw=base.B2i32(dC<<(uint(eG)%32)==c)
x=0
if bv|bw==x{goto E
}
eR=base.B2i32(bv!=1)
if bv!=1{goto i
}
if bw!=1{goto i
}
dI=0
if dI<c{goto F
}
dJ=dI
G:dK=0
if dK<b{goto H
}
dL=dK
I:bH=k
bI=g
bJ=i
bK=w
bL=x
J:if bL==dJ{goto d
}
bM=dL
z=bK
bN=bJ
bO=bH
bP=bI
K:if bM!=0{goto L
}
bH=bH+aa
bI=bI+d
bJ=bJ+e
bK=bK+r<<1
bL=bL+1
goto J
l:switch aj{case 0:dt=aj
goto j
case 1:goto M
default:}
N:goto h
f:if ai==0{goto h
}
c8=1
c9=int32(uint32(g)>>(uint(c8)%32))
da=int32(uint32(i)>>(uint(c8)%32))
goto o
n:cL=1
cM=al<<(uint(cL)%32)
cN=ak<<(uint(cL)%32)
if B==8{goto O
}
cY=0
if cY<c{goto P
}
cZ=cY
Q:c0=0
if c0<b{goto R
}
c1=c0
S:c2=1
ay=o
az=cM
aA=cN
aB=C
T:if aB==cZ{goto a
}
c3=0
J=c3
K=c3
U:if c1==J{goto V
}
ea=int32(*_u16(a,uint32(aA+K)))
eb=int32(*_u16(a,uint32(az+K)))
c4=ea-eb
c5=c4>>31
c6=26-int32(uint32(int32(uint32(c4^c5-c5)>>(uint(B-8)%32)))>>4)
if uint32(c6)<=64{goto W
}
c7=0
X: *_u8(a,uint32(ay+J))=uint8(c7)
J=J+1
K=K+2
goto U
m:cm=1
cn=al<<(uint(cm)%32)
co=ak<<(uint(cm)%32)
if B==8{goto Y
}
cA=0
if cA<c{goto Z
}
cB=cA
aa:cC=0
if cC<b{goto ab
}
cD=cC
ac:cE=1
aq=o
ar=cn
as=co
at=C
ad:if at==cB{goto a
}
cF=0
F=cF
G=cF
ae:if cD==F{goto af
}
cG=26
d5=int32(*_u16(a,uint32(as+G)))
d6=int32(*_u16(a,uint32(ar+G)))
cH=d5-d6
cI=cH>>31
cJ=int32(uint32(int32(uint32(cH^cI-cI)>>(uint(B-8)%32)))>>4)
if uint32(cG)<=uint32(cJ){goto ag
}
cK=cJ
ah:d7=cK+38
*_u8(a,uint32(aq+F))=uint8(d7)
F=F+1
G=G+2
goto ae
Y:cp=0
if cp<c{goto ai
}
cq=cp
aj:cr=0
if cr<b{goto ak
}
cs=cr
al:ct=1
am=o
an=cn
ao=co
ap=C
am:if ap==cq{goto a
}
cu=0
D=cu
E=cu
an:if cs==D{goto ao
}
cv=26
d2=int32(*_u16(a,uint32(ao+E)))
d3=int32(*_u16(a,uint32(an+E)))
cw=d2-d3
cx=cw>>31
cy=int32(uint32(cw^cx-cx)>>4)
if uint32(cv)<=uint32(cy){goto ap
}
cz=cy
aq:d4=cz+38
*_u8(a,uint32(am+D))=uint8(d4)
D=D+1
E=E+2
goto an
ai:cq=c
goto aj
ak:cs=b
goto al
ao:am=am+b
an=an+e<<(uint(ct)%32)
ao=ao+d<<(uint(ct)%32)
ap=ap+1
goto am
ap:cz=cv
goto aq
Z:cB=c
goto aa
ab:cD=b
goto ac
af:aq=aq+b
ar=ar+e<<(uint(cE)%32)
as=d<<(uint(cE)%32)+as
at=at+1
goto ad
ag:cK=cG
goto ah
O:cO=0
if cO<c{goto ar
}
cP=cO
as:cQ=0
if cQ<b{goto at
}
cR=cQ
au:cS=1
au=o
av=cM
aw=cN
ax=C
av:if ax==cP{goto a
}
cT=0
H=cT
I=cT
aw:if cR==H{goto ax
}
d8=int32(*_u16(a,uint32(aw+I)))
d9=int32(*_u16(a,uint32(av+I)))
cU=d8-d9
cV=cU>>31
cW=26-int32(uint32(cU^cV-cV)>>4)
if uint32(cW)<=64{goto ay
}
cX=0
az: *_u8(a,uint32(au+H))=uint8(cX)
H=H+1
I=I+2
goto aw
ar:cP=c
goto as
at:cR=b
goto au
ax:au=au+b
av=av+e<<(uint(cS)%32)
aw=aw+d<<(uint(cS)%32)
ax=ax+1
goto av
ay:cX=cW
goto az
P:cZ=c
goto Q
R:c1=b
goto S
V:ay=ay+b
az=az+e<<(uint(c2)%32)
aA=d<<(uint(c2)%32)+aA
aB=aB+1
goto T
W:c7=c6
goto X
p:ef= *_i32(a,uint32(L<<4)+uint32(_consts[203]))
eg=int32(*_i8(a,uint32(h)+5))
eh=int32(*_i8(a,uint32(h)+4))
ei= *_i32(a,uint32(ef+eg<<6+eh<<2))
t=ei+24798208
goto q
b:goto c
r:dc=0
if dc<c{goto aA
}
dd=dc
aB:de=0
if de<b{goto aC
}
df=de
aD:aF=1
aG=Q
aH=t
aI=O
aJ=P
aK=u
aE:if aK==dd{goto b
}
aL=aH
aM=aG
aN=df
aO=aI
aP=aJ
aF:if aN!=0{goto aG
}
aG=aG+N<<(uint(aF)%32)
aH=aH+p
aI=e<<(uint(aF)%32)+aI
aJ=d<<(uint(aF)%32)+aJ
aK=aK+1
goto aE
aA:dd=c
goto aB
aC:df=b
goto aD
aG:dg=int32(*_u8(a,uint32(aL)))
ek=int32(*_u16(a,uint32(aP)))
el=int32(*_u16(a,uint32(aO)))
em=int32(uint32(dg*ek+el*(64-dg)+32)>>6)
*_u16(a,uint32(aM))=uint16(em)
dh=1
aQ=2
aL=aL+dh
aM=aM+aQ
aN=aN-dh
aO=aO+aQ
aP=aP+aQ
goto aF
g:do=0
if do<c{goto aH
}
a1=do
aI:dp=0
if dp<b{goto aJ
}
a2=dp
aK:dq=0
if base.B2i32(aD==dq)&base.B2i32(aC==1)==dq{goto aL
}
bd=1
be=Q
bf=t
bg=O
bh=P
bi=u
aM:if bi==a1{goto b
}
bj=bh
bk=a2
V=bf
bl=be
bm=bg
aN:if bk!=0{goto aO
}
be=be+N<<(uint(bd)%32)
bf=bf+p
bg=e<<(uint(bd)%32)+bg
bh=d<<(uint(bd)%32)+bh
bi=bi+1
goto aM
s:dj=c
goto t
u:dl=b
goto v
y:a0=1
en=int32(*_u8(a,uint32(v+a0)))
eo=int32(*_u8(a,uint32(v)))
dm=p+v
ep=int32(*_u8(a,uint32(dm)))
eq=int32(*_u8(a,uint32(dm+a0)))
q=2
dn=int32(uint32(en+(eo+ep)+eq+q)>>(uint(q)%32))
er=int32(*_u16(a,uint32(aW)))
es=int32(*_u16(a,uint32(aZ)))
et=int32(uint32(dn*er+es*(64-dn)+32)>>6)
*_u16(a,uint32(aY))=uint16(et)
aW=aW+q
aX=aX-a0
v=v+q
aY=aY+q
aZ=aZ+q
goto x
aH:a1=c
goto aI
aJ:a2=b
goto aK
aL:S=1
a3=Q
a4=t
a5=O
a6=P
a7=u
aP:if a7==a1{goto b
}
a8=a6
a9=a2
T=a4
ba=a3
bb=a5
aQ:if a9==0{a3=a3+N<<(uint(S)%32)
a4=a4+p<<(uint(S)%32)
a5=e<<(uint(S)%32)+a5
a6=d<<(uint(S)%32)+a6
a7=a7+1
goto aP
}
eu=int32(*_u8(a,uint32(T)))
ev=int32(*_u8(a,uint32(p+T)))
U=1
dr=int32(uint32(eu+ev+U)>>(uint(U)%32))
ew=int32(*_u16(a,uint32(a8)))
ex=int32(*_u16(a,uint32(bb)))
ey=int32(uint32(dr*ew+ex*(64-dr)+32)>>6)
*_u16(a,uint32(ba))=uint16(ey)
bc=2
a8=a8+bc
a9=a9-U
T=T+U
ba=ba+bc
bb=bb+bc
goto aQ
aO:ez=int32(*_u8(a,uint32(V)))
W=1
eA=int32(*_u8(a,uint32(V+W)))
ds=int32(uint32(ez+eA+W)>>(uint(W)%32))
eB=int32(*_u16(a,uint32(bj)))
eC=int32(*_u16(a,uint32(bm)))
eD=int32(uint32(ds*eB+eC*(64-ds)+32)>>6)
*_u16(a,uint32(bl))=uint16(eD)
X=2
bj=bj+X
bk=bk-W
V=V+X
bl=bl+X
bm=bm+X
goto aN
j:du=0
if du<c{goto aR
}
dv=du
aS:dw=0
if dw<b{goto aT
}
dx=dw
aU:bn=o
bo=g
bp=i
bq=0
aV:if bq!=dv{goto aW
}
goto N
M:dt=1
goto j
aR:dv=c
goto aS
aT:dx=b
goto aU
aW:br=dx
bs=bn
bt=bp
bu=bo
aX:if br==0{bn=bn+b
bo=bo+d
bp=bp+e
bq=bq+1
goto aV
}
eE=int32(*_u8(a,uint32(bu)))
eF=int32(*_u8(a,uint32(bt)))
dy=eE-eF
dz=dy>>31
dA=int32(uint32(dy^dz-dz)>>4)
if dt!=0{goto aY
}
dB=dA+38
aZ: *_u8(a,uint32(bs))=uint8(dB)
Y=1
br=br-Y
bs=bs+Y
bt=bt+Y
bu=bu+Y
goto aX
aY:dB=26-dA
goto aZ
C:eJ= *_i32(a,uint32(Z<<4)+uint32(_consts[203]))
eK=int32(*_i8(a,uint32(h)+5))
eL=int32(*_i8(a,uint32(h)+4))
eM= *_i32(a,uint32(eJ+eK<<6+eL<<2))
w=eM+24798208
goto D
d:goto c
E:dD=0
if dD<c{goto a0
}
dE=dD
a1:dF=0
if dF<b{goto a2
}
dG=dF
a3:bx=k
by=g
bz=i
bA=w
bB=x
a4:if bB==dE{goto d
}
bC=bx
bD=dG
bE=by
bF=bz
bG=bA
a5:if bD!=0{goto a6
}
bx=bx+aa
by=by+d
bz=bz+e
bA=bA+r
bB=bB+1
goto a4
a0:dE=c
goto a1
a2:dG=b
goto a3
a6:dH=int32(*_u8(a,uint32(bG)))
eO=int32(*_u8(a,uint32(bE)))
eP=int32(*_u8(a,uint32(bF)))
eQ=int32(uint32(dH*eO+eP*(64-dH)+32)>>6)
*_u8(a,uint32(bC))=uint8(eQ)
y=1
bC=bC+y
bD=bD-y
bE=bE+y
bF=bF+y
bG=bG+y
goto a5
i:dO=0
if dO<c{goto a7
}
bR=dO
a8:dP=0
if dP<b{goto a9
}
bS=dP
ba:if eR|bw!=0{goto bb
}
b2=k
b3=g
b4=i
b5=w
b6=x
bc:if b6==bR{goto d
}
b7=bS
ac=b5
b8=b4
b9=b2
ca=b3
bd:if b7!=0{goto be
}
b2=b2+aa
b3=b3+d
b4=b4+e
b5=b5+r
b6=b6+1
goto bc
F:dJ=c
goto G
H:dL=b
goto I
L:s=1
eS=int32(*_u8(a,uint32(z+s)))
eT=int32(*_u8(a,uint32(z)))
dM=r+z
eU=int32(*_u8(a,uint32(dM)))
eV=int32(*_u8(a,uint32(dM+s)))
bQ=2
dN=int32(uint32(eS+(eT+eU)+eV+bQ)>>(uint(bQ)%32))
eW=int32(*_u8(a,uint32(bP)))
eX=int32(*_u8(a,uint32(bN)))
eY=int32(uint32(dN*eW+eX*(64-dN)+32)>>6)
*_u8(a,uint32(bO))=uint8(eY)
bM=bM-s
z=z+bQ
bN=bN+s
bO=bO+s
bP=bP+s
goto K
a7:bR=c
goto a8
a9:bS=b
goto ba
bb:bT=k
bU=g
bV=i
bW=w
bX=x
bf:if bX==bR{goto d
}
bY=bS
ab=bW
bZ=bV
b0=bT
b1=bU
bg:if bY==0{bT=bT+aa
bU=bU+d
bV=bV+e
bW=bW+r<<1
bX=bX+1
goto bf
}
eZ=int32(*_u8(a,uint32(ab)))
e0=int32(*_u8(a,uint32(r+ab)))
l=1
dQ=int32(uint32(eZ+e0+l)>>(uint(l)%32))
e1=int32(*_u8(a,uint32(b1)))
e2=int32(*_u8(a,uint32(bZ)))
e3=int32(uint32(dQ*e1+e2*(64-dQ)+32)>>6)
*_u8(a,uint32(b0))=uint8(e3)
bY=bY-l
ab=ab+l
bZ=bZ+l
b0=b0+l
b1=b1+l
goto bg
be:e4=int32(*_u8(a,uint32(ac)))
n=1
e5=int32(*_u8(a,uint32(ac+n)))
dR=int32(uint32(e4+e5+n)>>(uint(n)%32))
e6=int32(*_u8(a,uint32(ca)))
e7=int32(*_u8(a,uint32(b8)))
e8=int32(uint32(dR*e6+e7*(64-dR)+32)>>6)
*_u8(a,uint32(b9))=uint8(e8)
b7=b7-n
ac=ac+2
b8=b8+n
b9=b9+n
ca=ca+n
goto bd
z:dS=1
e9= *_i32(a,uint32(f+44))
dT=0
if dT<c{goto bh
}
dU=dT
bi:cb=1
dV=b<<(uint(cb)%32)
cc=g<<(uint(dS)%32)
cd=k<<(uint(dS)%32)
ce=dU
bj:if ce!=0{goto bk
}
goto c
bh:dU=c
goto bi
bk:if dV!=0{goto bl
}
bm:cc=cc+d<<(uint(cb)%32)
cd=cd+e9<<(uint(cb)%32)
ce=ce-1
goto bj
bl:base.MemoryCopy(m,cd,cc,dV)
goto bm
B:if b!=0{goto bn
}
bo:cf=cf+d
cg=cg+fa
ch=ch-1
goto A
bn:base.MemoryCopy(m,cg,cf,b)
goto bo
}
func Fn29791(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,A,c,B,d,C,D,E,F,G,H,I,J,K,e,f int32
var L,g,N,h,O,i,j,P,k,l,Q,n,o,R,S,T int32
var U,V,W,X,Y,Z,p,q,aa,r,ab,s,ac,t,u,ad int32
var v,w,ae,x,y,af,ag,z int32
b=1
A= *_i32(a,uint32(l0)+uint32(_consts[204]))
*_i32(a,uint32(l1)+uint32(_consts[205]))=base.B2i32(A==b)
if l2!=2{c= *_i32(a,uint32(l0)+uint32(_consts[206]))
if c!=2{B=int32(*_u8(a,uint32(l0)+uint32(_consts[207])))
d=B
}else{d=b
}
*_i32(a,uint32(l1)+uint32(_consts[208]))=d
*_i32(a,uint32(l1)+uint32(_consts[209]))=base.B2i32(c==1)
C= *_i32(a,uint32(l0)+uint32(_consts[210]))
*_i32(a,uint32(l1)+uint32(_consts[211]))=C
D= *_i32(a,uint32(l0)+uint32(_consts[212]))
*_i32(a,uint32(l1)+uint32(_consts[213]))=D
E= *_i32(a,uint32(l0)+uint32(_consts[214]))
*_i32(a,uint32(l1)+uint32(_consts[215]))=E
F= *_i32(a,uint32(l0)+uint32(_consts[216]))
G= *_i32(a,uint32(l1)+uint32(_consts[205]))
if G!=0{*_i32(a,uint32(l1)+uint32(_consts[217]))=0
*_i32(a,uint32(l1)+uint32(_consts[218]))=1
}else{if F==0{H= *_i32(a,uint32(l0)+uint32(_consts[219]))
*_i32(a,uint32(l1)+uint32(_consts[218]))=H
I= *_i32(a,uint32(l0)+uint32(_consts[220]))
*_i32(a,uint32(l1)+uint32(_consts[217]))=I
}else{J= *_i32(a,uint32(l0)+uint32(_consts[221]))
*_i32(a,uint32(l1)+uint32(_consts[218]))=J
K= *_i32(a,uint32(l0)+uint32(_consts[222]))
*_i32(a,uint32(l1)+uint32(_consts[217]))=K
}
}
e= *_i32(a,uint32(l0)+uint32(_consts[223]))
if e!=0{f=383332
}else{f=383324
}
L= *_i32(a,uint32(l0+f))
*_i32(a,uint32(l1)+uint32(_consts[224]))=L
if e!=0{g=383336
}else{g=383328
}
N= *_i32(a,uint32(l0+g))
*_i32(a,uint32(l1)+uint32(_consts[225]))=N
h=int32(*_u8(a,uint32(l0)+uint32(_consts[226])))
*_u8(a,uint32(l1)+uint32(_consts[227]))=uint8(h)
O= *_i32(a,uint32(l0)+uint32(_consts[228]))
if O!=0{i=int32(*_u8(a,uint32(l0)+uint32(_consts[229])))
*_u8(a,uint32(l1)+uint32(_consts[227]))=uint8(i)
j=i
}else{j=h
}
P=int32(*_u8(a,uint32(l0)+uint32(_consts[230])))
*_i32(a,uint32(l1)+uint32(_consts[231]))=P
k=2
if j&255==k{l=1
}else{l=k
}
Q=int32(*_u8(a,uint32(l0)+uint32(_consts[232])))
if Q!=0{n=0
}else{n=l
}
*_u8(a,uint32(l1)+uint32(_consts[233]))=uint8(n)
o= *_i32(a,uint32(l0)+uint32(_consts[234]))
if o==0{}else{R= *_i32(a,uint32(o<<3)+uint32(_consts[235]))
*_i32(a,uint32(l1)+uint32(_consts[231]))=R
}
}else{*_i64(a,uint32(l1)+uint32(_consts[208]))=0
*_i32(a,uint32(l1)+uint32(_consts[211]))=2147483647
S= *_i32(a,uint32(l0)+uint32(_consts[236]))
*_i32(a,uint32(l1)+uint32(_consts[213]))=S
T= *_i32(a,uint32(l0)+uint32(_consts[237]))
*_i32(a,uint32(l1)+uint32(_consts[215]))=T
U= *_i32(a,uint32(l0)+uint32(_consts[216]))
V= *_i32(a,uint32(l1)+uint32(_consts[205]))
if V!=0{*_i32(a,uint32(l1)+uint32(_consts[217]))=0
*_i32(a,uint32(l1)+uint32(_consts[218]))=1
}else{if U==0{W= *_i32(a,uint32(l0)+uint32(_consts[219]))
*_i32(a,uint32(l1)+uint32(_consts[218]))=W
X= *_i32(a,uint32(l0)+uint32(_consts[220]))
*_i32(a,uint32(l1)+uint32(_consts[217]))=X
}else{Y= *_i32(a,uint32(l0)+uint32(_consts[238]))
*_i32(a,uint32(l1)+uint32(_consts[218]))=Y
Z= *_i32(a,uint32(l0)+uint32(_consts[239]))
*_i32(a,uint32(l1)+uint32(_consts[217]))=Z
}
}
p= *_i32(a,uint32(l0)+uint32(_consts[223]))
if p!=0{q=383340
}else{q=383324
}
aa= *_i32(a,uint32(l0+q))
*_i32(a,uint32(l1)+uint32(_consts[224]))=aa
if p!=0{r=383344
}else{r=383328
}
ab= *_i32(a,uint32(l0+r))
*_i32(a,uint32(l1)+uint32(_consts[225]))=ab
s=int32(*_u8(a,uint32(l0)+uint32(_consts[226])))
*_u8(a,uint32(l1)+uint32(_consts[227]))=uint8(s)
ac= *_i32(a,uint32(l0)+uint32(_consts[228]))
if ac!=0{t=int32(*_u8(a,uint32(l0)+uint32(_consts[240])))
*_u8(a,uint32(l1)+uint32(_consts[227]))=uint8(t)
u=t
}else{u=s
}
ad=int32(*_u8(a,uint32(l0)+uint32(_consts[230])))
*_i32(a,uint32(l1)+uint32(_consts[231]))=ad
v=2
if u&255==v{w=1
}else{w=v
}
ae=int32(*_u8(a,uint32(l0)+uint32(_consts[232])))
if ae!=0{x=0
}else{x=w
}
*_u8(a,uint32(l1)+uint32(_consts[233]))=uint8(x)
y= *_i32(a,uint32(l0)+uint32(_consts[234]))
if y==0{}else{af= *_i32(a,uint32(y<<3)+uint32(_consts[241]))
*_i32(a,uint32(l1)+uint32(_consts[231]))=af
}
}
ag= *_i32(a,uint32(l1)+uint32(_consts[242]))
if ag==l2{}else{z= *_i32(a,uint32(l1)+uint32(_consts[243]))
if z==0{}else{*_i64(a,uint32(z)+uint32(_consts[244]))=0
}
}
*_i32(a,uint32(l1)+uint32(_consts[242]))=l2
return
}
func Fn29991(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,c,e,f,b,l,n,o,aw,g,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,ax,h,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,d,ay,ae,i,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av int32
j=l4& -2
if j!=0{k=l3+j*3
c=l0
e=l1
f=l2
b=l3
for{l=int32(*_u8(a,uint32(f)))
n=8
o=int32(uint32(l*26149)>>(uint(n)%32))
aw=int32(*_u8(a,uint32(c)))
g=int32(uint32(aw*19077)>>(uint(n)%32))
p=o+g
q=14234
r=p-q
if uint32(q)<=uint32(p){s=255
}else{s=0
}
if uint32(r)<16384{t=int32(uint32(r)>>6)
}else{t=s
}
*_u8(a,uint32(b+2))=uint8(t)
u=int32(*_u8(a,uint32(e)))
v=int32(uint32(u*33050)>>8)
w=v+g
x=17685
y=w-x
if uint32(x)<=uint32(w){z=255
}else{z=0
}
if uint32(y)<16384{A=int32(uint32(y)>>6)
}else{A=z
}
*_u8(a,uint32(b))=uint8(A)
B=8
C=int32(uint32(l*13320)>>(uint(B)%32))+int32(uint32(u*6419)>>(uint(B)%32))
D=g-C
E=D+8708
if-8708<=D{F=255
}else{F=0
}
if uint32(E)<16384{G=int32(uint32(E)>>6)
}else{G=F
}
*_u8(a,uint32(b+1))=uint8(G)
ax=int32(*_u8(a,uint32(c+1)))
h=int32(uint32(ax*19077)>>8)
H=h+o
I=14234
J=H-I
if uint32(I)<=uint32(H){K=255
}else{K=0
}
if uint32(J)<16384{L=int32(uint32(J)>>6)
}else{L=K
}
*_u8(a,uint32(b+5))=uint8(L)
N=h-C
O=N+8708
if-8708<=N{P=255
}else{P=0
}
if uint32(O)<16384{Q=int32(uint32(O)>>6)
}else{Q=P
}
*_u8(a,uint32(b+4))=uint8(Q)
R=h+v
S=17685
T=R-S
if uint32(S)<=uint32(R){U=255
}else{U=0
}
if uint32(T)<16384{V=int32(uint32(T)>>6)
}else{V=U
}
*_u8(a,uint32(b+3))=uint8(V)
W=1
X=f+W
Y=e+W
Z=c+2
aa=b+6
if aa!=k{c=Z
e=Y
f=X
b=aa
continue
}
break
break
}
ab=Z
ac=Y
ad=X
d=k
}else{ab=l0
ac=l1
ad=l2
d=l3
}
if l4&1!=0{ay=int32(*_u8(a,uint32(ab)))
ae=8
i=int32(uint32(ay*19077)>>(uint(ae)%32))
af=int32(*_u8(a,uint32(ad)))
ag=i+int32(uint32(af*26149)>>(uint(ae)%32))
ah=14234
ai=ag-ah
if uint32(ah)<=uint32(ag){aj=255
}else{aj=0
}
if uint32(ai)<16384{ak=int32(uint32(ai)>>6)
}else{ak=aj
}
*_u8(a,uint32(d)+2)=uint8(ak)
al=int32(*_u8(a,uint32(ac)))
am=int32(uint32(al*33050)>>8)+i
an=17685
ao=am-an
if uint32(an)<=uint32(am){ap=255
}else{ap=0
}
if uint32(ao)<16384{aq=int32(uint32(ao)>>6)
}else{aq=ap
}
*_u8(a,uint32(d))=uint8(aq)
ar=8
as=i-(int32(uint32(al*6419)>>(uint(ar)%32))+int32(uint32(af*13320)>>(uint(ar)%32)))
at=as+8708
if-8708<=as{au=255
}else{au=0
}
if uint32(at)<16384{av=int32(uint32(at)>>6)
}else{av=au
}
*_u8(a,uint32(d)+1)=uint8(av)
}else{}
return
}
func Fn29992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,c,e,f,b,l,n,o,aw,g,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,ax,h,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,d,ay,ae,i,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av int32
j=l4& -2
if j!=0{k=l3+j*3
c=l0
e=l1
f=l2
b=l3
for{l=int32(*_u8(a,uint32(e)))
n=8
o=int32(uint32(l*33050)>>(uint(n)%32))
aw=int32(*_u8(a,uint32(c)))
g=int32(uint32(aw*19077)>>(uint(n)%32))
p=o+g
q=17685
r=p-q
if uint32(q)<=uint32(p){s=255
}else{s=0
}
if uint32(r)<16384{t=int32(uint32(r)>>6)
}else{t=s
}
*_u8(a,uint32(b+2))=uint8(t)
u=int32(*_u8(a,uint32(f)))
v=int32(uint32(u*26149)>>8)
w=v+g
x=14234
y=w-x
if uint32(x)<=uint32(w){z=255
}else{z=0
}
if uint32(y)<16384{A=int32(uint32(y)>>6)
}else{A=z
}
*_u8(a,uint32(b))=uint8(A)
B=8
C=int32(uint32(u*13320)>>(uint(B)%32))+int32(uint32(l*6419)>>(uint(B)%32))
D=g-C
E=D+8708
if-8708<=D{F=255
}else{F=0
}
if uint32(E)<16384{G=int32(uint32(E)>>6)
}else{G=F
}
*_u8(a,uint32(b+1))=uint8(G)
ax=int32(*_u8(a,uint32(c+1)))
h=int32(uint32(ax*19077)>>8)
H=h+o
I=17685
J=H-I
if uint32(I)<=uint32(H){K=255
}else{K=0
}
if uint32(J)<16384{L=int32(uint32(J)>>6)
}else{L=K
}
*_u8(a,uint32(b+5))=uint8(L)
N=h-C
O=N+8708
if-8708<=N{P=255
}else{P=0
}
if uint32(O)<16384{Q=int32(uint32(O)>>6)
}else{Q=P
}
*_u8(a,uint32(b+4))=uint8(Q)
R=h+v
S=14234
T=R-S
if uint32(S)<=uint32(R){U=255
}else{U=0
}
if uint32(T)<16384{V=int32(uint32(T)>>6)
}else{V=U
}
*_u8(a,uint32(b+3))=uint8(V)
W=1
X=f+W
Y=e+W
Z=c+2
aa=b+6
if aa!=k{c=Z
e=Y
f=X
b=aa
continue
}
break
break
}
ab=Z
ac=Y
ad=X
d=k
}else{ab=l0
ac=l1
ad=l2
d=l3
}
if l4&1!=0{ay=int32(*_u8(a,uint32(ab)))
ae=8
i=int32(uint32(ay*19077)>>(uint(ae)%32))
af=int32(*_u8(a,uint32(ac)))
ag=i+int32(uint32(af*33050)>>(uint(ae)%32))
ah=17685
ai=ag-ah
if uint32(ah)<=uint32(ag){aj=255
}else{aj=0
}
if uint32(ai)<16384{ak=int32(uint32(ai)>>6)
}else{ak=aj
}
*_u8(a,uint32(d)+2)=uint8(ak)
al=int32(*_u8(a,uint32(ad)))
am=int32(uint32(al*26149)>>8)+i
an=14234
ao=am-an
if uint32(an)<=uint32(am){ap=255
}else{ap=0
}
if uint32(ao)<16384{aq=int32(uint32(ao)>>6)
}else{aq=ap
}
*_u8(a,uint32(d))=uint8(aq)
ar=8
as=i-(int32(uint32(af*6419)>>(uint(ar)%32))+int32(uint32(al*13320)>>(uint(ar)%32)))
at=as+8708
if-8708<=as{au=255
}else{au=0
}
if uint32(at)<16384{av=int32(uint32(at)>>6)
}else{av=au
}
*_u8(a,uint32(d)+1)=uint8(av)
}else{}
return
}
func Fn30453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,ae,af,ag,ah,ai,aj,q,r,s,e,t,u,v,w,x int32
var g,ak,f,al,H,I,am,an,ao,ap,aq,y,z,A,B,C int32
var h,J,i,j,k,d,D,K,L,ar,c,as,l,N,O,at int32
var au,n,P,av,aw,E,ax,ay,Q,az,aA,aB,aC,R,F,S int32
var T,U,V,W,X,Y,Z,aa,o,ab,aD,p,aE,ac,ad,aF int32
var aG,aH,aI,aJ,G int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
ae= *_i32(a,uint32(l0)+140)
af= *_i32(a,uint32(ae&3<<2)+uint32(_consts[245]))
ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(l1)+4)
ai= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(l0)+112)
q=l2
r=l3
s=l4
e=af
t=aj
for{u=q<<2
v= *_i32(a,uint32(ag+u))
w= *_i32(a,uint32(u+ah))
x= *_i32(a,uint32(u+ai))
g= *_i32(a,uint32(r))
if g&3!=0{ak=int32(*_i16(a,uint32(w)))
f=1
al=int32(*_u16(a,uint32(b+e&254+ak<<(uint(f)%32))))
H=3
I=b+e&255<<(uint(f)%32)
am=int32(*_i16(a,uint32(x)))
an=int32(*_u16(a,uint32(I+am<<(uint(f)%32))))
ao=int32(*_i16(a,uint32(v)))
ap=int32(*_i16(a,uint32(I+ao<<(uint(f)%32))))
aq=al<<(uint(H)%32)&2016|an<<8&63488|int32(uint32(ap)>>(uint(H)%32))
*_u16(a,uint32(g))=uint16(aq)
y=2
z=v+y
A=w+y
B=x+y
C=g+4
h=t-f
}else{z=v
A=w
B=x
C=g
h=t
}
J=int32(uint32(h)>>1)
if J!=0{i=z
j=A
k=B
d=e
D=C
K=J
for{L=254
ar=int32(*_i16(a,uint32(j)))
c=1
as=int32(*_u16(a,uint32(b+d&L+ar<<(uint(c)%32))))
l=3
N=2016
O=b+d&255<<(uint(c)%32)
at=int32(*_i16(a,uint32(k)))
au=int32(*_u16(a,uint32(O+at<<(uint(c)%32))))
n=8
P=63488
av=int32(*_i16(a,uint32(i)))
aw=int32(*_i16(a,uint32(O+av<<(uint(c)%32))))
E=2
ax=int32(*_i16(a,uint32(j+E)))
ay=int32(*_u16(a,uint32(b+int32(uint32(d)>>(uint(n)%32))&L+ax<<(uint(c)%32))))
Q=b+int32(uint32(d)>>7)&510
az=int32(*_i16(a,uint32(k+E)))
aA=int32(*_u16(a,uint32(Q+az<<(uint(c)%32))))
aB=int32(*_i16(a,uint32(i+E)))
aC=int32(*_i16(a,uint32(Q+aB<<(uint(c)%32))))
R=16
*_i32(a,uint32(D))=as<<(uint(l)%32)&N|au<<(uint(n)%32)&P|int32(uint32(aw)>>(uint(l)%32))|(ay<<(uint(l)%32)&N|aA<<(uint(n)%32)&P|int32(uint32(aC)>>(uint(l)%32)))<<(uint(R)%32)
F=4
S=i+F
T=j+F
U=k+F
V=D+n
W=base.I32_rotl(d,R)
X=K-c
if X!=0{i=S
j=T
k=U
d=W
D=V
K=X
continue
}
break
break
}
Y=S
Z=T
aa=U
o=W
ab=V
}else{Y=z
Z=A
aa=B
o=e
ab=C
}
if h&1!=0{aD=int32(*_i16(a,uint32(Z)))
p=1
aE=int32(*_u16(a,uint32(b+o&254+aD<<(uint(p)%32))))
ac=3
ad=b+o&255<<(uint(p)%32)
aF=int32(*_i16(a,uint32(aa)))
aG=int32(*_u16(a,uint32(ad+aF<<(uint(p)%32))))
aH=int32(*_i16(a,uint32(Y)))
aI=int32(*_i16(a,uint32(ad+aH<<(uint(p)%32))))
aJ=aE<<(uint(ac)%32)&2016|aG<<8&63488|int32(uint32(aI)>>(uint(ac)%32))
*_u16(a,uint32(ab))=uint16(aJ)
}else{}
G=1
if uint32(G)<uint32(s){q=q+G
r=r+4
s=s-G
e=o
t=h
continue
}
break
break
}
}else{}
return
}
func Fn30475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,ae,af,ag,ah,ai,aj,q,r,s,e,t,u,v,w,x int32
var g,ak,f,al,H,I,am,an,ao,ap,aq,y,z,A,B,C int32
var h,J,i,j,k,d,D,K,l,L,E,ar,c,as,n,N int32
var O,at,au,P,av,aw,Q,ax,ay,R,az,aA,aB,aC,F,S int32
var T,U,V,W,X,Y,Z,aa,o,ab,aD,p,aE,ac,ad,aF int32
var aG,aH,aI,aJ,G int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
ae= *_i32(a,uint32(l0)+140)
af= *_i32(a,uint32(ae&3<<2)+uint32(_consts[246]))
ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(l1)+4)
ai= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(l0)+112)
q=l2
r=l3
s=l4
e=af
t=aj
for{u=q<<2
v= *_i32(a,uint32(ag+u))
w= *_i32(a,uint32(u+ah))
x= *_i32(a,uint32(u+ai))
g= *_i32(a,uint32(r))
if g&3!=0{ak=int32(*_u16(a,uint32(w)))
f=1
al=int32(*_u16(a,uint32(b+e&254+ak<<(uint(f)%32))))
H=3
I=b+e&255<<(uint(f)%32)
am=int32(*_u16(a,uint32(x)))
an=int32(*_u16(a,uint32(I+am<<(uint(f)%32))))
ao=int32(*_u16(a,uint32(v)))
ap=int32(*_u16(a,uint32(I+ao<<(uint(f)%32))))
aq=al<<(uint(H)%32)&2016|an<<8&63488|int32(uint32(ap)>>(uint(H)%32))
*_u16(a,uint32(g))=uint16(aq)
y=2
z=v+y
A=w+y
B=x+y
C=g+4
h=t-f
}else{z=v
A=w
B=x
C=g
h=t
}
J=int32(uint32(h)>>1)
if J!=0{i=z
j=A
k=B
d=e
D=C
K=J
for{l=8
L=254
E=2
ar=int32(*_u16(a,uint32(j+E)))
c=1
as=int32(*_u16(a,uint32(b+int32(uint32(d)>>(uint(l)%32))&L+ar<<(uint(c)%32))))
n=3
N=2016
O=b+int32(uint32(d)>>7)&510
at=int32(*_u16(a,uint32(k+E)))
au=int32(*_u16(a,uint32(O+at<<(uint(c)%32))))
P=63488
av=int32(*_u16(a,uint32(i+E)))
aw=int32(*_u16(a,uint32(O+av<<(uint(c)%32))))
Q=16
ax=int32(*_u16(a,uint32(j)))
ay=int32(*_u16(a,uint32(b+d&L+ax<<(uint(c)%32))))
R=b+d&255<<(uint(c)%32)
az=int32(*_u16(a,uint32(k)))
aA=int32(*_u16(a,uint32(R+az<<(uint(c)%32))))
aB=int32(*_u16(a,uint32(i)))
aC=int32(*_u16(a,uint32(R+aB<<(uint(c)%32))))
*_i32(a,uint32(D))=(as<<(uint(n)%32)&N|au<<(uint(l)%32)&P|int32(uint32(aw)>>(uint(n)%32)))<<(uint(Q)%32)|(ay<<(uint(n)%32)&N|aA<<(uint(l)%32)&P|int32(uint32(aC)>>(uint(n)%32)))
F=4
S=i+F
T=j+F
U=k+F
V=D+l
W=base.I32_rotl(d,Q)
X=K-c
if X!=0{i=S
j=T
k=U
d=W
D=V
K=X
continue
}
break
break
}
Y=S
Z=T
aa=U
o=W
ab=V
}else{Y=z
Z=A
aa=B
o=e
ab=C
}
if h&1!=0{aD=int32(*_u16(a,uint32(Z)))
p=1
aE=int32(*_u16(a,uint32(b+o&254+aD<<(uint(p)%32))))
ac=3
ad=b+o&255<<(uint(p)%32)
aF=int32(*_u16(a,uint32(aa)))
aG=int32(*_u16(a,uint32(ad+aF<<(uint(p)%32))))
aH=int32(*_u16(a,uint32(Y)))
aI=int32(*_u16(a,uint32(ad+aH<<(uint(p)%32))))
aJ=aE<<(uint(ac)%32)&2016|aG<<8&63488|int32(uint32(aI)>>(uint(ac)%32))
*_u16(a,uint32(ab))=uint16(aJ)
}else{}
G=1
if uint32(G)<uint32(s){q=q+G
r=r+4
s=s-G
e=o
t=h
continue
}
break
break
}
}else{}
return
}
func Fn30708(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,b,i,B,C,D,j,E,F,e,k,l,G,H int32
var I,f,n,J,K,L,o,p,N,O,q,P,c,r,g,Q int32
var R,h,s,S,T,U,t,u,V,W,v,X,w,x,Y,Z int32
var aa int32
var d int64
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
b= *_i32(a,uint32(l0)+364)
if l1!=0{goto e
}
f:D= *_i32(a,uint32(l0)+228)
if D!=0{goto g
}
*_i32(a,uint32(b)+4)=19617
a:F= *_i32(a,uint32(l0)+244)
if 0<F{goto h
}
i: *_i64(a,uint32(b)+36)= -4294967285
*_i64(a,uint32(b)+28)=0
*_i64(a,uint32(b)+20)=281474976710656
*_i32(a,uint32(b)+80)=0
Z= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+76)=Z
aa=m.G0
m.G0=aa+32
return
d:base.Wasm_trap_unreachable()
for{}
e:i= *_i32(a,uint32(l0))
*_i32(a,uint32(i)+20)=47
B= *_i32(a,uint32(i))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C==0{goto f
}
b:return
g:j= *_i32(a,uint32(l0)+316)
E= *_i32(a,uint32(l0)+324)
if E==0{goto j
}
if j==0{goto k
}
*_i32(a,uint32(b)+4)=19616
goto a
j:if j!=0{*_i32(a,uint32(b)+4)=19614
goto a
}
*_i32(a,uint32(b)+4)=19613
goto a
k: *_i32(a,uint32(b)+4)=19615
goto a
h:e=248
k=0
l:l= *_i32(a,uint32(l0+e))
G= *_i32(a,uint32(l0)+228)
if G!=0{goto m
}
n:f= *_i32(a,uint32(l)+20)
if 16<=uint32(f){goto o
}
p:o=b+84+f<<2
p= *_i32(a,uint32(o))
if p==0{goto q
}
c=p
r:d=0
*_i64(a,uint32(c)+56)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
r=b+e
g=0
*_i32(a,uint32(r-188))=g
*_i32(a,uint32(r-204))=g
Q= *_i32(a,uint32(l0)+228)
if Q==g{goto s
}
c:R= *_i32(a,uint32(l0)+320)
if R==0{goto t
}
s:h= *_i32(a,uint32(l)+24)
if 16<=uint32(h){goto u
}
v:t=b+148+h<<2
u= *_i32(a,uint32(t))
if u==0{goto w
}
w=u
x:base.MemoryFill(m,w,int32(0),int32(256))
t:x=k+1
Y= *_i32(a,uint32(l0)+244)
if x<Y{e=e+4
k=x
goto l
}
goto i
m:H= *_i32(a,uint32(l0)+316)
if H!=0{goto c
}
I= *_i32(a,uint32(l0)+324)
if I!=0{goto c
}
goto n
o:n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+24)=f
*_i32(a,uint32(n)+20)=125
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J))
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto p
q:N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(N))
q=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,64)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(o))=q
c=q
goto r
u:s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+24)=h
*_i32(a,uint32(s)+20)=125
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S))
m.T0[T].(func(*base.Module,int32))(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto v
w:V= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(V))
v=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,256)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(t))=v
w=v
goto x
}
func Fn30831(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,z,c,b,o,i,A,p,B,C,g,D,E,F int32
var G,H,j,q,I,r,J,K,L,s,N,O,P,Q,d,e int32
var f,h,R,k,t,S,l,T,u,v,U,V,n,W int32
w=m.G0
x=m.G4
if w-x<65536{goto i
}
y=m.G0
m.G0=y-32
if l1==0{goto j
}
if l0==0{goto k
}
z= *_i32(a,uint32(l0)+32)
c=l1
b=z
o=0
b:i=int32(*_u8(a,uint32(c)))
switch i-4{case 0:goto l
default:case 4,5:goto m
case 8,9:goto n
case 10,11:goto o
case 12,13:goto p
case 14,15:goto q
case 16,17:goto r
case 18,19:goto s
case 20,21:goto t
}
*_i32(a,uint32(l0)+32)=b
l=0
c:if o!=0{goto u
}
v:n=l
d:W=m.G0
m.G0=W+32
return n
i:base.Wasm_trap_unreachable()
for{}
j:n=6
goto d
k:n=40
goto d
a:if i&1!=0{goto w
}
h=d
x:R=int32(*_u16(a,uint32(c+2)))
k=l2+R
t=1
S=int32(*_u8(a,uint32(c+t)))
switch S-t{case 0:goto y
case 1:goto z
default:}
*_i32(a,uint32(k))=h
e:c=c+4
b=f
goto b
m:Q=int32(*_u8(a,uint32(b)))
d=Q
e=24
f=b+1
goto a
s:s=8
N=int32(*_u8(a,uint32(b)))
O=int32(*_u8(a,uint32(b)+1))
P=int32(*_u8(a,uint32(b)+2))
d=N|(O<<(uint(s)%32)|P<<16)
e=s
f=b+3
goto a
r:r=8
J=int32(*_u8(a,uint32(b)+2))
K=int32(*_u8(a,uint32(b)+1))
L=int32(*_u8(a,uint32(b)))
d=J|(K<<(uint(r)%32)|L<<16)
e=r
f=b+3
goto a
q:I= *_i32(a,uint32(b))
d=I
e=0
f=b+4
goto a
p:j= *_i32(a,uint32(b))
q=8
d=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(j,q)
e=0
f=b+4
goto a
o:H=int32(*_u16(a,uint32(b)))
d=H
e=16
f=b+2
goto a
n:F=int32(*_u8(a,uint32(b)+1))
G=int32(*_u8(a,uint32(b)))
d=F|G<<8
e=16
f=b+2
goto a
t:g=int32(*_u8(a,uint32(c+1)))
D= *_i32(a,uint32(l0)+36)
if uint32(D-b)<uint32(g){goto A
}
if i!=24{goto f
}
if g==0{goto f
}
E=int32(*_u16(a,uint32(c+2)))
base.MemoryCopy(m,l2+E,b,g)
f:c=c+4
b=b+g
goto b
l:A=int32(*_u16(a,uint32(c+2)))
p=Fn30819(m,l0,A)
a=m.M
B=m.ExcPending
if B!=0{goto g
}
if p!=0{l=p
goto c
}
C= *_i32(a,uint32(l0)+32)
c=c+4
b=C
o=1
goto b
g:return 0
A:l=85
goto c
w:h=d<<(uint(e)%32)>>(uint(e)%32)
goto x
z: *_u16(a,uint32(k))=uint16(h)
goto e
y: *_u8(a,uint32(k))=uint8(h)
goto e
u:T= *_i32(a,uint32(l0)+20)
if T!=0{goto B
}
C: *_i64(a,uint32(l0)+32)=0
goto v
B:u= *_i32(a,uint32(l0))
if u!=0{goto D
}
h: *_i32(a,uint32(l0))=0
goto C
D:v= *_i32(a,uint32(l0)+28)
U= *_i32(a,uint32(v)+8)
m.T0[U].(func(*base.Module,int32,int32))(m,v,u)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
goto h
goto h
}
func Fn30912(m*base.Module,l0 int32){a:=m.M
var aq,c,b,f,s,ar,as,at,au,E,av,F,aw,ax,h,t int32
var G,i,H,ay,j,u,I,g,J,az,aA,d,aB,aC,K,L int32
var aD,aE,e,v,w,x,aF,k,N,O,P,Q,y,aG,R,aH int32
var aI,aJ,aK,l,S,aL,n,T,U,V,W,aM,aN,o,X,Y int32
var Z,aa,aO,ab,aP,ac,ad,ae,aQ,p,z,af,A,ag,aR,q int32
var B,ah,C,ai,aj,aS,aT,aU,aV,ak,al,r,am,aW,aX,D int32
var an,ao,ap,aY,aZ int32
aq=m.G0
c=aq-16
m.G0=c
b= *_i32(a,uint32(l0)+104)
f= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(l0)+784)
ar=1
*_u8(a,uint32(s)+24)=uint8(ar)
as= *_i32(a,uint32(l0)+556)
at=m.T0[as].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1635148146,b,c+8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto c
}
E= *_i32(a,uint32(b)+8)
av= *_i32(a,uint32(c)+8)
F=Fn30819(m,b,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(c)+12)=F
if F!=0{goto c
}
ax= *_i32(a,uint32(b)+36)
h= *_i32(a,uint32(b)+32)
if uint32(h+3)<uint32(ax){goto e
}
i=0
H=h
f: *_i32(a,uint32(b)+32)=H
ay= *_i32(a,uint32(b)+36)
j= *_i32(a,uint32(b)+32)
if uint32(j+3)<uint32(ay){goto g
}
g=0
J=j
h: *_i32(a,uint32(b)+32)=J
if base.B2i32(i!=131072)&base.B2i32(i!=65536)!=0{goto b
}
az= *_i32(a,uint32(s)+12)
aA= *_i32(a,uint32(az))
if g!=aA{goto b
}
d=Fn30728(m,f,44,c+12)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(s)+28)=d
aC= *_i32(a,uint32(c)+12)
if aC!=0{goto b
}
K=0
L=Fn30786(m,f,8,K,g,K,c+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(d))=L
aE= *_i32(a,uint32(c)+12)
if aE!=0{goto b
}
if 0<g{goto i
}
j:if i<131072{goto b
}
aQ= *_i32(a,uint32(b)+36)
p= *_i32(a,uint32(b)+32)
if uint32(p+3)<uint32(aQ){goto k
}
A=0
ag=p
l: *_i32(a,uint32(b)+32)=ag
aR= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(b)+32)
if uint32(q+3)<uint32(aR){goto m
}
C=0
ai=q
n: *_i32(a,uint32(b)+32)=ai
if C!=0{goto o
}
p:if A==0{goto b
}
aT= *_i32(a,uint32(c)+8)
aU=Fn30919(m,l0,A+E,d+32,d+4,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(c)+12)=aU
b:Fn30821(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c:m.G0=c+16
return
a:return
e:t= *_i32(a,uint32(h))
G=8
i=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(t,G)
H=h+4
goto f
g:u= *_i32(a,uint32(j))
I=8
g=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(u,I)
J=j+4
goto h
d:ak= *_i32(a,uint32(d))
if x!=0{goto q
}
ap=ak
r:Fn30730(m,f,ap)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(d))=0
goto b
i:e=L
v= -4
w=1
x=0
s:aF= *_i32(a,uint32(b)+36)
k= *_i32(a,uint32(b)+32)
if uint32(k+1)<uint32(aF){goto t
}
P=0
Q=k
u: *_i32(a,uint32(b)+32)=Q
y=P&65535
*_u16(a,uint32(e))=uint16(y)
aG= *_i32(a,uint32(c)+8)
if uint32(aG)<uint32(y<<2){goto d
}
R=0
aH=Fn30786(m,f,8,R,y,R,c+12)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(e)+4)=aH
aJ= *_i32(a,uint32(c)+12)
if aJ!=0{goto d
}
aK=int32(*_u16(a,uint32(e)))
if aK!=0{goto v
}
w:ac=8
ad=1
ae=x+ad
if ae!=g{e=e+ac
v=v+ac
w=w+ad
x=ae
goto s
}
goto j
t:N=int32(*_u16(a,uint32(k)))
O=8
P=N<<(uint(O)%32)|int32(uint32(N)>>(uint(O)%32))
Q=k+2
goto u
v:l=4
S=0
x:aL= *_i32(a,uint32(b)+36)
n= *_i32(a,uint32(b)+32)
if uint32(n+1)<uint32(aL){goto y
}
V=0
W=n
z: *_i32(a,uint32(b)+32)=W
aM= *_i32(a,uint32(e)+4)
*_i32(a,uint32(aM+l-4))=base.I32_extend16_s(V&65535)<<2
aN= *_i32(a,uint32(b)+36)
o= *_i32(a,uint32(b)+32)
if uint32(o+1)<uint32(aN){goto A
}
Z=0
aa=o
B: *_i32(a,uint32(b)+32)=aa
aO= *_i32(a,uint32(e)+4)
*_i32(a,uint32(aO+l))=base.I32_extend16_s(Z&65535)<<2
ab=S+1
aP=int32(*_u16(a,uint32(e)))
if uint32(ab)<uint32(aP){l=l+8
S=ab
goto x
}
goto w
y:T=int32(*_u16(a,uint32(n)))
U=8
V=T<<(uint(U)%32)|int32(uint32(T)>>(uint(U)%32))
W=n+2
goto z
A:X=int32(*_u16(a,uint32(o)))
Y=8
Z=X<<(uint(Y)%32)|int32(uint32(X)>>(uint(Y)%32))
aa=o+2
goto B
k:z= *_i32(a,uint32(p))
af=8
A=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(af)%32))^base.I32_rotr(z,af)
ag=p+4
goto l
m:B= *_i32(a,uint32(q))
ah=8
C=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(ah)%32))^base.I32_rotr(B,ah)
ai=q+4
goto n
o:aj=Fn30920(m,l0,C+E,d+4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(c)+12)=aj
if aj!=0{goto b
}
goto p
q:al=ak
r=v
am=w
C:aW= *_i32(a,uint32(al+r))
Fn30730(m,f,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
D= *_i32(a,uint32(d))
*_i32(a,uint32(D+r))=0
an=1
ao=am-an
if an<ao{al=D
r=r-8
am=ao
goto C
}
ap=D
goto r
}
func Fn30937(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,c,x,l,N,y,O,z,A,P,b,Q,R,d int32
var n,B,h,C,D,E,o,f,g,e,p,q,i,r,j,s int32
var k,t,u,v,w,F,G,H,I,S,T,U,V int32
J=m.G0
K=m.G4
if J-K<65536{goto e
}
L=m.G0
c=L-16
m.G0=c
x= *_i32(a,uint32(l0)+100)
l=0
*_i32(a,uint32(c)+8)=l
*_i32(a,uint32(l0)+940)=l
*_u8(a,uint32(l0)+944)=uint8(l)
N= *_i32(a,uint32(l0)+556)
y=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1447121475,l1,c+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+12)=y
if y!=0{goto b
}
z= *_i32(a,uint32(c)+4)
if uint32(z)<24{goto b
}
A=Fn30818(m,l1,z,c+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+12)=A
if A!=0{goto b
}
b=Fn30728(m,x,56,c+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c)+12)
if R==0{goto f
}
g:Fn30730(m,x,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn30820(m,l1,c+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:V= *_i32(a,uint32(c)+12)
m.G0=c+16
return V
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:d= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+48)=d
n= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+52)=n
B=int32(*_u16(a,uint32(d)))
h=8
C=B<<(uint(h)%32)|int32(uint32(B)>>(uint(h)%32))
*_u16(a,uint32(b))=uint16(C)
D=int32(*_u16(a,uint32(d)+2))
E=D<<(uint(h)%32)|int32(uint32(D)>>(uint(h)%32))
*_u16(a,uint32(b)+2)=uint16(E)
if C&65535!=1{goto c
}
if E&65535!=0{goto c
}
o= *_i32(a,uint32(d)+4)
f=16
g= -16711936
e=8
p=int32(uint32((o^base.I32_rotr(o,f))&g)>>(uint(e)%32))^base.I32_rotr(o,e)
*_i32(a,uint32(b)+4)=p
q= *_i32(a,uint32(d)+8)
i=int32(uint32((q^base.I32_rotr(q,f))&g)>>(uint(e)%32))^base.I32_rotr(q,e)
*_i32(a,uint32(b)+8)=i
r= *_i32(a,uint32(d)+12)
j=int32(uint32((r^base.I32_rotr(r,f))&g)>>(uint(e)%32))^base.I32_rotr(r,e)
*_i32(a,uint32(b)+12)=j
s= *_i32(a,uint32(d)+16)
k=int32(uint32((s^base.I32_rotr(s,f))&g)>>(uint(e)%32))^base.I32_rotr(s,e)
*_i32(a,uint32(b)+16)=k
t= *_i32(a,uint32(d)+20)
u=int32(uint32((t^base.I32_rotr(t,f))&g)>>(uint(e)%32))^base.I32_rotr(t,e)
*_i32(a,uint32(b)+20)=u
if uint32(n)<=uint32(p){goto c
}
if uint32(n)<=uint32(u){goto c
}
v=0
*_u8(a,uint32(b)+44)=uint8(v)
*_i32(a,uint32(b)+40)=v
*_i32(a,uint32(b)+36)=u+d
*_i32(a,uint32(b)+24)=d+p
w= *_i32(a,uint32(c)+4)
if uint32(k)<uint32(w){goto h
}
F=v
i:if k!=0{goto j
}
G=0
k: *_i32(a,uint32(b)+32)=G
if uint32(j)<uint32(w){goto l
}
H=0
m:if j!=0{goto n
}
I=0
o: *_i32(a,uint32(b)+28)=I
if i==0{goto d
}
if uint32(w)<=uint32(i){goto d
}
S=1
*_u8(a,uint32(b)+44)=uint8(S)
*_i32(a,uint32(b)+40)=d+i
d: *_i32(a,uint32(l0)+936)=b
goto b
c: *_i32(a,uint32(c)+12)=8
goto g
h:F=d+k
goto i
j:G=F
goto k
l:H=d+j
goto m
n:I=H
goto o
}
func Fn31247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,aa,ab,D,ac,E,d,h,F,G,H,i,j,k,c,ad int32
var ae,af,I,l,n,o,p,J,K,L,q,N,O,r,s,t int32
var e,ag,ah,ai,P,aj,u,v,f,Q,R,S,w,T,U,V int32
var x,y,z,b,ak,al,am,W,A,B,X,Y,an,C,ao,ap int32
var aq,ar,g,as int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto e
}
ab=m.G0
m.G0=ab-32
D= *_i32(a,uint32(l0)+24)
if D==0{goto f
}
E=D
g:d= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(d)+6)
F=8
G=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(F)%32))^base.I32_rotr(h,F)
if G==0{goto c
}
H= *_i32(a,uint32(E)+40)
i=0
j=G
h:k=int32(uint32(i+j)>>1)
c=d+6+k*11
ad=int32(*_u8(a,uint32(c)+5))
ae=int32(*_u8(a,uint32(c)+4))
af=int32(*_u8(a,uint32(c)+6))
I=ad<<8|ae<<16|af
if uint32(l3)<uint32(I){goto i
}
if uint32(l3)<=uint32(I){goto j
}
l=k+1
n=j
k:if uint32(l)<uint32(n){i=l
j=n
goto h
}
c:g=0
a:as=m.G0
m.G0=as+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:ac= *_i32(a,uint32(l0)+12)
E=ac
goto g
l:ao= *_i32(a,uint32(l1)+12)
ap= *_i32(a,uint32(ao)+12)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto m
}
g=aq
goto a
b:g=C
goto a
n:X=int32(*_u8(a,uint32(b)+8))
Y=int32(*_u8(a,uint32(b)+7))
if H==15{goto o
}
C=Y<<8|X
goto b
j:o= *_i32(a,uint32(c)+11)
p= *_i32(a,uint32(c)+7)
J=8
K=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(p,J)
if K==0{goto d
}
L=K+d
q= *_i32(a,uint32(L))
N=8
O=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(q,N)
if O==0{goto d
}
r=0
s=O
p:t=int32(uint32(r+s)>>1)
e=L+t<<2
ag=int32(*_u8(a,uint32(e)+5))
ah=int32(*_u8(a,uint32(e)+4))
ai=int32(*_u8(a,uint32(e)+6))
P=ag<<8|ah<<16|ai
if uint32(l2)<uint32(P){goto q
}
aj=int32(*_u8(a,uint32(e)+7))
if uint32(l2)<=uint32(P+aj){goto l
}
u=t+1
v=s
r:if uint32(u)<uint32(v){r=u
s=v
goto p
}
d:f=0
Q=8
R=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(Q)%32))^base.I32_rotr(o,Q)
if R==f{C=f
goto b
}
S=R+d
w= *_i32(a,uint32(S))
T=8
U=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(w,T)
if U==0{C=f
goto b
}
if H==15{goto s
}
V=5
t:x=f
y=U
u:z=int32(uint32(x+y)>>1)
b=S+z*V
ak=int32(*_u8(a,uint32(b)+5))
al=int32(*_u8(a,uint32(b)+4))
am=int32(*_u8(a,uint32(b)+6))
W=ak<<8|al<<16|am
if uint32(l2)<uint32(W){goto v
}
if uint32(l2)<=uint32(W){goto n
}
A=z+1
B=y
w:if uint32(A)<uint32(B){x=A
y=B
goto u
}
goto c
i:l=i
n=k
goto k
q:u=r
v=t
goto r
s:V=6
goto t
v:A=x
B=z
goto w
o:an=int32(*_u8(a,uint32(b)+9))
g=an|(X<<8|Y<<16)
goto a
m:return 0
}
func Fn31423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var X,b,g,Y,s,e,t,Z,u,aa,v,ab,w,x,y,h int32
var k,z,A,ac,ad,ae,B,C,af,D,ag,E,d,l,F,G int32
var ah,ai,c,aj,H,I,J,ak,K,al,L,am,N,O,n,P int32
var i,Q,j,o,p,R,an,S,q,T,r,U,V,W,f int32
X=m.G0
b=X-16
m.G0=b
g= *_i32(a,uint32(l0)+12)
if g!=0{goto e
}
f:e=g+1
t= *_i32(a,uint32(l0)+16)
if uint32(e)<=uint32(t){goto g
}
*_i32(a,uint32(b)+4)=0
u=g&-8+8
aa= *_i32(a,uint32(l0)+20)
v=Fn30732(m,l5,16,t,u,aa,b+4)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l0)+20)=v
w= *_i32(a,uint32(b)+4)
if w!=0{f=w
goto a
}
*_i32(a,uint32(l0)+16)=u
x=v
h:y=4
h=x+e<<(uint(y)%32)
k=0
*_i32(a,uint32(h-y))=k
*_i32(a,uint32(h-16))=k
z= *_i32(a,uint32(h-12))
if z==k{goto c
}
A=int32(uint32(z)>>3)
if A==0{goto c
}
ac= *_i32(a,uint32(h-8))
base.MemoryFill(m,ac,int32(0),A)
c: *_i32(a,uint32(l0)+12)=e
if e==0{goto i
}
ai= *_i32(a,uint32(l0)+20)
c=ai+e<<4-16
j:aj= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+12)=0
H=3
I=int32(uint32(l3+7)>>(uint(H)%32))
J=int32(uint32(aj)>>(uint(H)%32))
if uint32(I)<=uint32(J){goto k
}
K=(I+7)&1073741816
al= *_i32(a,uint32(c)+8)
L=Fn30732(m,l5,1,J,K,al,b+12)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(c)+8)=L
N= *_i32(a,uint32(b)+12)
if N!=0{f=N
goto a
}
*_i32(a,uint32(c)+4)=K<<3
O=L
l: *_i32(a,uint32(c))=l3
n=0
if l3==n{f=n
goto a
}
P=128
i=O
Q=l3
j=P
o=int32(uint32(P)>>(uint(l2&7)%32))
p=l1+int32(uint32(l2)>>3)
m:R=int32(*_u8(a,uint32(i)))
an=int32(*_u8(a,uint32(p)))
if o&an!=0{goto n
}
S=R&(j^ -1)
o: *_u8(a,uint32(i))=uint8(S)
q=j>>1
if q!=0{goto p
}
T=128
q:r=int32(uint32(o)>>1)
if r!=0{goto r
}
U=128
s:V=0
W=Q-1
if W!=0{i=i+base.B2i32(q==V)
Q=W
j=T
o=U
p=p+base.B2i32(r==V)
goto m
}
f=n
a:m.G0=b+16
return f
e:Y= *_i32(a,uint32(l0)+20)
s=4
*_i32(a,uint32(Y+g<<(uint(s)%32)-s))=l4
goto f
g:Z= *_i32(a,uint32(l0)+20)
x=Z
goto h
b:return 0
i:ad= *_i32(a,uint32(l0)+16)
if ad!=0{goto t
}
B=0
*_i32(a,uint32(b)+8)=B
C=8
af= *_i32(a,uint32(l0)+20)
D=Fn30732(m,l5,16,B,C,af,b+C)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0)+20)=D
E= *_i32(a,uint32(b)+8)
if E!=0{f=E
goto a
}
*_i32(a,uint32(l0)+16)=8
d=D
u:l=0
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d))=l
F= *_i32(a,uint32(d)+4)
if F==l{goto d
}
G=int32(uint32(F)>>3)
if G==0{goto d
}
ah= *_i32(a,uint32(d)+8)
base.MemoryFill(m,ah,int32(0),G)
d: *_i32(a,uint32(l0)+12)=1
c=d
goto j
t:ae= *_i32(a,uint32(l0)+20)
d=ae
goto u
k:ak= *_i32(a,uint32(c)+8)
O=ak
goto l
n:S=j|R
goto o
p:T=q
goto q
r:U=r
goto s
}
func Fn32152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var X,Y,Z,b,aa,o,ab,c,ac,x,y,z,A,ad,j,k int32
var B,C,ae,l,n,d,af,ag,ah,ai,aj,ak,al int32
var D,p,f,E,F,G,H,g,q,r,I,J,K,L,s,t int64
var N,O,h,P,Q,R,S,i,u,v,T,U,V,W,w,e int64
X=m.G0
Y=m.G4
if X-Y<65536{goto f
}
Z=m.G0
b=Z-16
m.G0=b
aa= *_i32(a,uint32(l3))
if 0<aa{goto c
}
if base.B2i32(l1!=23)&base.B2i32(l1!=2)==0{goto g
}
Fn31703(m,l0,l1,l2,l3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:m.G0=b+16
return
f:base.Wasm_trap_unreachable()
for{}
g:o=Fn31686(m,l0,2,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=Fn31686(m,l0,1,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+12)=c
D=base.I64_extend_i32_s(o)
if 0<l2{goto h
}
t=D+base.I64_extend_i32_s(l2)
if t<= -235{goto i
}
l=c
h=t
j:P=base.I64_extend_i32_s(l)
if o<6{i=h
goto d
}
if 5<h{i=h
goto d
}
Q=12
R=base.I64_rem_s(P*Q+17,int64(19))
if R<0{goto k
}
S=Q
l:i=h-base.I64_extend_i32_u(base.B2i32(R<S))
d:if 0<=i{d=l
e=i
goto b
}
n=l-1
u=i
v=P*12+5
m:T=u+13
if 18446744073709551608<uint64(u){goto n
}
U=base.I64_rem_s(v,int64(19))
V=12
if U<0{goto o
}
W=V
p:w=T-base.I64_extend_i32_u(base.B2i32(U<W))
if w<0{n=n-1
u=w
v=v-V
goto m
}
d=n
e=w
b: *_i32(a,uint32(b)+12)=d
Fn31688(m,l0,2,base.I32_wrap_i64(e))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+12)
Fn31688(m,l0,1,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+204)
m.T0[aj].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
ak=m.ExcPending
if ak==0{goto c
}
a:return
h:p=D+base.I64_extend_i32_u(l2)
if 235<=p{goto q
}
j=c
f=p
r:E=base.I64_extend_i32_s(j)
if 4<o{g=f
goto e
}
if f<5{g=f
goto e
}
F=12
G=base.I64_rem_s(E*F+17,int64(19))
if G<0{goto s
}
H=F
t:g=f+base.I64_extend_i32_u(base.B2i32(G<H))
e:if g<13{d=j
e=g
goto b
}
k=j+1
q=g
r=E*12+29
u:I=q-13
if q<18{goto v
}
J=base.I64_rem_s(r,int64(19))
K=12
if J<0{goto w
}
L=K
x:s=I+base.I64_extend_i32_u(base.B2i32(J<L))
if 13<=uint64(s){k=k+1
q=s
r=r+K
goto u
}
d=k
e=s
goto b
q:x=base.I32_wrap_i64(p)
y=base.I32_div_u_s(x,int32(235))
z=y*19
A=c+z
*_i32(a,uint32(b+12))=A
if base.B2i32(z<0)^base.B2i32(A<c)==0{ad= *_i32(a,uint32(b)+12)
j=ad
f=base.I64_extend_i32_u(x-y*235)
goto r
}
*_i32(a,uint32(l3))=1
goto c
s:H= -7
goto t
v:d=k
e=I
goto b
w:L= -7
goto x
i:N=0-t
O=base.I64_div_u_s(N,int64(235))
B=base.I32_wrap_i64(O)* -19
C=c+B
*_i32(a,uint32(b+12))=C
if base.B2i32(B<0)^base.B2i32(C<c)==0{ae= *_i32(a,uint32(b)+12)
l=ae
h=O*235-N
goto j
}
*_i32(a,uint32(l3))=1
goto c
k:S= -7
goto l
n:d=n
e=T
goto b
o:W= -7
goto p
}
func Fn32483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aI,aJ,aK,b,aL,aM,aN,aO,aP,aQ,aR,w,W,g,aS,X int32
var h,Y,x,aT,aU,p,aV,Z,y,aW,aX,i,q,aa,z,ab int32
var aY,ac,aZ,a0,ad,ae,c,af,a1,a2,a3,a4,r,A,a5,a6 int32
var a7,a8,a9,ba,bb,bc,f,ag,ah,ai,aj,s,ak,B,C,al int32
var D,bd,be,am,E,an,F,G,ao,bf,H,I,J,t,K,bg int32
var bh,ap,aq,L,N,O,P,ar,Q,as,bi,at,bj,bk,au,j int32
var bl,bm,bn,bo,av,bp,bq,br,bs,bt,bu,aw,ax,ay,d,bv int32
var e,bw,bx,by,az,aA,aB,bz,k,bA,bB,bC,bD,bE,bF,l int32
var R,bG,aC,n,aD,S,bH,bI,u,bJ,T,bK,bL,o,v,aE int32
var U,aF,bM,aG,bN,bO,aH,V,bP,bQ,bR,bS,bT int32
var bU int64
_=bS
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto j
}
aK=m.G0
b=aK-144
m.G0=b
aL= *_i32(a,uint32(l2))
aM= *_i32(a,uint32(aL)+44)
m.T0[aM].(func(*base.Module,int32,int32,int32))(m,b+120,l2,l4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l4))
if 0<aO{goto g
}
aP= *_i32(a,uint32(l0)+12)
aQ= *_i32(a,uint32(b)+136)
aR= *_i32(a,uint32(l0)+32)
if aP<aQ+aR{goto k
}
*_i32(a,uint32(b)+116)= -1
w=0
*_i32(a,uint32(b)+104)=w
W= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+112)=W
*_i32(a,uint32(b)+108)=W
g=b+120
aS= *_i32(a,uint32(g)+16)
if aS<=w{ae=w
goto l
}
X= *_i32(a,uint32(g))
if X!=0{goto m
}
p= *_i32(a,uint32(l2)+4)
aV= *_i32(a,uint32(g)+4)
Z=0
y= *_i32(a,uint32(aV+Z))
if Z<=y{goto n
}
aX= *_i32(a,uint32(p)+12)
i=p
q=aX+y&2147483647
e: *_i32(a,uint32(b+100))=q
aa= *_i32(a,uint32(g)+8)
if aa!=0{goto o
}
aZ= *_i32(a,uint32(g)+12)
a0= *_i32(a,uint32(aZ+0))
ad=a0
p: *_i32(a,uint32(l2)+12)=ad
ae=1
l:if ae==0{goto b
}
c=1
q:af= *_i32(a,uint32(b)+100)
a1=Fn37990(m,af,8780748)
a=m.M
if a1!=0{goto r
}
s:l=b+120
R=0
if c<R{V=R
goto h
}
bG= *_i32(a,uint32(l)+16)
if bG<=c{V=R
goto h
}
aC= *_i32(a,uint32(l))
if aC!=0{goto t
}
u= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(l)+4)
T= *_i32(a,uint32(bJ+c<<2))
if 0<=T{goto u
}
bL= *_i32(a,uint32(u)+12)
o=u
v=bL+T&2147483647
f: *_i32(a,uint32(b+100))=v
aE= *_i32(a,uint32(l)+8)
if aE!=0{goto v
}
bN= *_i32(a,uint32(l)+12)
bO= *_i32(a,uint32(bN+c<<2))
aH=bO
w: *_i32(a,uint32(l2)+12)=aH
V=1
h:if V!=0{c=c+1
goto q
}
b:bS=Fn32234(m,b+104)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
g:m.G0=b+144
return
j:base.Wasm_trap_unreachable()
for{}
a:return
k: *_i32(a,uint32(l4))=8
goto g
m:h= *_i32(a,uint32(l2)+4)
Y= *_i32(a,uint32(h)+20)
x=int32(*_u16(a,uint32(X+0)))
if!(x<Y){aU= *_i32(a,uint32(h)+12)
i=h
q=aU+x-Y
goto e
}
aT= *_i32(a,uint32(h)+4)
i=h
q=aT+x
goto e
n:aW= *_i32(a,uint32(p)+4)
i=p
q=aW+y
goto e
o:z=int32(*_u16(a,uint32(aa+0)))
ab= *_i32(a,uint32(i)+32)
if ab<=z{goto x
}
ac=z
y:ad=ac|1610612736
goto p
x:aY= *_i32(a,uint32(i)+28)
ac=aY+(z-ab)
goto y
z:bP=int32(*_u8(a,uint32(b)+16))
if bP==0{goto b
}
bQ= *_i32(a,uint32(b)+8)
Fn34280(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
r:a2= *_i32(a,uint32(l0)+4)
a3= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(a2+a3<<2))=af
a4= *_i32(a,uint32(l0)+16)
r=b+92
A= *_i32(a,uint32(b)+100)
*_i32(a,uint32(r))=A
if A==0{goto A
}
a5=Fn37997(m,A)
a=m.M
*_i32(a,uint32(r)+4)=a5
B:a6= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(l0)+20)
bU= *_i64(a,uint32(r))
*_i64(a,uint32(b))=bU
Fn34237(m,a4,b,a6+a7,l4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l2))
ba= *_i32(a,uint32(a9)+44)
m.T0[ba].(func(*base.Module,int32,int32,int32))(m,b+68,l2,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l4))
if 0<bc{goto b
}
f=b+68
ag=8514944
ah=0
ai= *_i32(a,uint32(f))
if ai!=0{goto C
}
ao= *_i32(a,uint32(f)+16)
if ao<=0{goto D
}
bf= *_i32(a,uint32(f)+4)
H= *_i32(a,uint32(l2)+4)
I=ao
J=ah
E:t=int32(uint32(I+J)>>1)
K= *_i32(a,uint32(bf+t<<2))
if 0<=K{goto F
}
bh= *_i32(a,uint32(H)+12)
ap=bh+K&2147483647
G:aq=Fn37990(m,ag,ap)
a=m.M
if aq<0{goto H
}
if aq==0{O=t
P=H
goto i
}
L=I
N=t+1
I:if N<L{I=L
J=N
goto E
}
j=0
c:if j==0{goto J
}
bl= *_i32(a,uint32(l2))
bm= *_i32(a,uint32(bl)+16)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,l2,b- -64,l4)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
av=0
*_i32(a,uint32(b)+60)=av
*_i32(a,uint32(b)+12)=40
*_i32(a,uint32(b)+8)=b+17
*_u16(a,uint32(b)+16)=uint16(av)
bp= *_i32(a,uint32(b)+64)
Fn34277(m,b+8,bn,bp,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l4))
if 0<br{goto z
}
*_i32(a,uint32(b)+116)= -1
bs= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+112)=bs
bt= *_i32(a,uint32(b)+8)
bu= *_i32(a,uint32(b)+60)
aw=Fn34233(m,b+104,bt,bu)
a=m.M
if aw<=1{goto K
}
ax= *_i32(a,uint32(b)+112)
ay=1
d=ax+ay
bv=int32(*_u8(a,uint32(ax)))
e=int32(uint32(bv)>>(uint(ay)%32))
if e<=80{goto L
}
if uint32(e)<=107{goto M
}
if uint32(e)<=125{goto N
}
az=int32(*_u8(a,uint32(d)+2))
aA=int32(*_u8(a,uint32(d)+1))
aB=int32(*_u8(a,uint32(d)))
if e==126{goto O
}
bz=int32(*_u8(a,uint32(d)+3))
k=bz|(aA<<16|aB<<24|az<<8)
d:bA= *_i32(a,uint32(l0)+8)
bB= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(bA+bB<<2))=k
bC= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=bC+1
P:bD=int32(*_u8(a,uint32(b)+16))
if bD!=0{goto Q
}
R:if aw<2{goto b
}
goto s
A: *_i32(a,uint32(r)+4)=0
goto B
i:ar= *_i32(a,uint32(f)+8)
if ar!=0{goto S
}
bj= *_i32(a,uint32(f)+12)
bk= *_i32(a,uint32(bj+O<<2))
au=bk
T: *_i32(a,uint32(l2)+12)=au
j=1
goto c
C:aj= *_i32(a,uint32(f)+16)
if aj<=0{goto U
}
s= *_i32(a,uint32(l2)+4)
ak= *_i32(a,uint32(s)+20)
B=aj
C=ah
V:al=B+C
D=int32(*_u16(a,uint32(ai+al&-2)))
if D<ak{goto W
}
be= *_i32(a,uint32(s)+12)
am=be+D+(0-ak)
X:E=int32(uint32(al)>>1)
an=Fn37990(m,ag,am)
a=m.M
if an<0{goto Y
}
if an==0{O=E
P=s
goto i
}
F=B
G=E+1
Z:if G<F{B=F
C=G
goto V
}
j=0
goto c
U:j=0
goto c
W:bd= *_i32(a,uint32(s)+4)
am=bd+D
goto X
Y:F=E
G=C
goto Z
D:j=0
goto c
F:bg= *_i32(a,uint32(H)+4)
ap=bg+K
goto G
H:L=t
N=J
goto I
S:Q=int32(*_u16(a,uint32(ar+O<<1)))
as= *_i32(a,uint32(P)+32)
if as<=Q{goto aa
}
at=Q
ab:au=at|1610612736
goto T
aa:bi= *_i32(a,uint32(P)+28)
at=bi+(Q-as)
goto ab
J: *_i32(a,uint32(l4))=3
goto b
K: *_i32(a,uint32(l4))=3
goto P
L:k=e-16
goto d
M:bw=int32(*_u8(a,uint32(d)))
k=bw|e<<8-20736
goto d
N:bx=int32(*_u8(a,uint32(d)+1))
by=int32(*_u8(a,uint32(d)))
k=bx|(e<<16|by<<8)-7077888
goto d
O:k=aA<<8|aB<<16|az
goto d
Q:bE= *_i32(a,uint32(b)+8)
Fn34280(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto R
t:n= *_i32(a,uint32(l2)+4)
aD= *_i32(a,uint32(n)+20)
S=int32(*_u16(a,uint32(aC+c<<1)))
if!(S<aD){bI= *_i32(a,uint32(n)+12)
o=n
v=bI+S-aD
goto f
}
bH= *_i32(a,uint32(n)+4)
o=n
v=bH+S
goto f
u:bK= *_i32(a,uint32(u)+4)
o=u
v=bK+T
goto f
v:U=int32(*_u16(a,uint32(aE+c<<1)))
aF= *_i32(a,uint32(o)+32)
if aF<=U{goto ac
}
aG=U
ad:aH=aG|1610612736
goto w
ac:bM= *_i32(a,uint32(o)+28)
aG=bM+(U-aF)
goto ad
}
func Fn33082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,aA,aB,c,aC,I,J,K,aD,aE,aF,aG,aH,L,j,b int32
var aI,N,k,O,P,aJ,r,Q,s,R,aK,t,l,u,S,T int32
var U,g,aL,V,v,aM,W,X,Y,Z,aN,w,n,aO,aa,ab int32
var x,aP,y,ac,z,ad,aQ,A,o,B,ae,af,ag,h,aR,ah int32
var C,aS,ai,aj,ak,al,aT,D,p,aU,am,an,aV,E,aW,e int32
var aX,f,aY,ao,aZ,ap,a0,aq,i,ar,as,at,a1,au,av,aw int32
var ax,a2,ay,a3,a4,a5,F,G,a6,a7,q,a8,a9,ba,H,bb int32
var bc,bd,d int32
az=m.G0
aA=m.G4
if az-aA<65536{goto n
}
aB=m.G0
c=aB-16
m.G0=c
aC= *_i32(a,uint32(l2)+8)
I=int32(*_i16(a,uint32(l2)+4))
if I<0{goto o
}
J=I>>5
p:if J==0{d=0
goto b
}
K= *_i32(a,uint32(l0)+88)
aD= *_i32(a,uint32(K))
aE= *_i32(a,uint32(aD)+100)
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,K)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l2)+8)
L=int32(*_u16(a,uint32(l2)+4))
j=base.I32_extend16_s(L)
if j<0{goto q
}
b=j>>5
r:aI=int32(*_u16(a,uint32(l1)+4))
N=1
k=aI&N
O=L&N
if aF!=0{goto s
}
if O!=0{goto t
}
if k!=0{goto u
}
x=0
aP= *_i32(a,uint32(l2)+16)
if j&2!=0{goto v
}
y=aP
w:ac=0
if ac<b{goto x
}
z=ac
y:ad=int32(*_u16(a,uint32(l1)+4))
if ad&1!=0{goto z
}
aQ= *_i32(a,uint32(l1)+8)
A=base.I32_extend16_s(ad)
if A<0{goto A
}
o=A>>5
B:if x<o{goto C
}
B=o
D:ae=o-B
if b<ae{goto E
}
af=ae
F:ag=0
if ag<=b{goto G
}
h=ag
H:if y==0{goto I
}
aR= *_i32(a,uint32(l1)+16)
ah=b&(b>>31)<<1
C=y+ah
if z<0{goto J
}
ai=z
K:if ai!=h{goto L
}
aj=1
if h==0{D=aj
goto h
}
if A&2!=0{goto M
}
ak=aR
N:al=B<<1+ak
if al==C{D=aj
goto h
}
aT=Fn35777(m,al,C,h)
a=m.M
D=base.B2i32(aT==0)
h:p=D
d:if p==0{d=x
goto b
}
O:aU= *_i32(a,uint32(l2)+8)
am=int32(*_i16(a,uint32(l2)+4))
if am<0{goto P
}
an=am>>5
Q:d=an
b:m.G0=c+16
return d
n:base.Wasm_trap_unreachable()
for{}
o:J=aC
goto p
a:return 0
q:b=aH
goto r
e:aV= *_i32(a,uint32(l0)+88)
E=Fn33302(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if E==0{goto R
}
e=Fn33408(m,E,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f=Fn33408(m,E,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if e==0{goto i
}
if f==0{goto i
}
*_i32(a,uint32(c)+12)=0
ao=Fn33061(m,e,c+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ap=Fn33061(m,f,c+12)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if ap== -1{G=ao
goto f
}
aq=ap
i=ao
j:ar=int32(uint32(i)>>16)
if ar!=0{goto S
}
a4=Fn33061(m,e,c+12)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i=a4
goto j
s:if O!=0{goto T
}
if k!=0{goto e
}
P=0
aJ= *_i32(a,uint32(l2)+16)
if j&2!=0{goto U
}
r=aJ
V:Q=0
if Q<b{goto W
}
s=Q
X:R=int32(*_u16(a,uint32(l1)+4))
if R&1!=0{goto Y
}
aK= *_i32(a,uint32(l1)+8)
t=base.I32_extend16_s(R)
if t<0{goto Z
}
l=t>>5
aa:if P<l{goto ab
}
u=l
ac:S=l-u
if b<S{goto ad
}
T=S
ae:U=0
if U<=b{goto af
}
g=U
ag:if r==0{goto ah
}
aL= *_i32(a,uint32(l1)+16)
V=b&(b>>31)<<1
v=r+V
if s<0{goto ai
}
W=s
aj:if W!=g{goto ak
}
X=1
if g==0{w=X
goto k
}
if t&2!=0{goto al
}
Y=aL
am:Z=u<<1+Y
if Z==v{w=X
goto k
}
aN=Fn35777(m,Z,v,g)
a=m.M
w=base.B2i32(aN==0)
k:n=w
g:if n==0{goto e
}
an:aO= *_i32(a,uint32(l2)+8)
aa=int32(*_i16(a,uint32(l2)+4))
if aa<0{goto ao
}
ab=aa>>5
ap:d=ab
goto b
T:if k!=0{goto an
}
goto e
U:r=l2+6
goto V
W:s=b
goto X
Y:n=0
goto g
Z:l=aK
goto aa
ab:u=P
goto ac
ad:T=b
goto ae
af:g=T
goto ag
ah:n=base.B2i32(g==0)
goto g
ai:aM=Fn35766(m,v+V)
a=m.M
W=aM
goto aj
ak:n=0
goto g
al:Y=l1+6
goto am
ao:ab=aO
goto ap
t:if k!=0{goto O
}
d=0
goto b
u:d=0
goto b
v:y=l2+6
goto w
x:z=b
goto y
z:p=0
goto d
A:o=aQ
goto B
C:B=x
goto D
E:af=b
goto F
G:h=af
goto H
I:p=base.B2i32(h==0)
goto d
J:aS=Fn35766(m,C+ah)
a=m.M
ai=aS
goto K
L:p=0
goto d
M:ak=l1+6
goto N
P:an=aU
goto Q
R: *_i32(a,uint32(l3))=7
d=0
goto b
l:if e==0{d=H
goto b
}
bb=Fn33058(m,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn33742(m,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
d=H
goto b
c:a8=Fn33058(m,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn33742(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
H=q
goto l
f:a6=Fn33060(m,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
q=a6-base.B2i32(G!= -1)
goto c
i: *_i32(a,uint32(l3))=7
F=0
if f==F{H=F
goto l
}
q=F
goto c
S:as=int32(uint32(aq)>>16)
if as==0{goto m
}
av=as
aq:aw=0
if i== -1{q=aw
goto c
}
if av!=ar{q=aw
goto c
}
ax=Fn33061(m,e,c+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ay=Fn33061(m,f,c+12)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ay!= -1{aq=ay
i=ax
goto j
}
G=ax
goto f
m:at=Fn33061(m,f,c+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
au=int32(uint32(at)>>16)
if au==0{goto m
}
if at== -1{G=i
goto f
}
av=au
goto aq
}
func Fn33606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,ag,ah,ai,v,w,x,y,aj,ak,z,A,h,al,am,B int32
var C,i,an,D,ao,E,ap,F,j,aq,k,G,H,ar,I,as int32
var at,J,au,K,av,L,aw,N,l,ax,n,O,P,ay,Q,az int32
var aA,R,aB,S,aC,aD,aE,aF,aG,T,d,o,e,U,aH,f int32
var V,aI,W,p,aJ,q,X,Y,aK,Z,aL,aM,aa,aN,r,ab int32
var s,t,u,ac,ad,ae,af,b,g,aO int32
c=0
ag=m.G0
ah=m.G4
if ag-ah<65536{goto f
}
ai=m.G0
m.G0=ai-32
v=76
w=l0+v
x=l1+v
y=9844351
aj=int32(*_u8(a,uint32(x)+4))
switch aj{case 0:h=y
goto c
case 1:goto g
case 2:goto h
default:}
i:base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
b:aO=m.G0
m.G0=aO+32
return g
j:if base.B2i32(an==0)==0{goto k
}
D=int32(*_u16(a,uint32(l0)+128))
if D&1!=0{goto l
}
E=int32(*_u16(a,uint32(l1)+128))
if E&1!=0{b=c
goto a
}
ap= *_i32(a,uint32(l0)+132)
F=base.I32_extend16_s(D)
if F<0{goto m
}
j=F>>5
n:aq= *_i32(a,uint32(l1)+132)
k=base.I32_extend16_s(E)
if k<0{goto o
}
G=k>>5
p:if j!=G{b=c
goto a
}
H=l0+124
ar= *_i32(a,uint32(l1)+140)
if k&2!=0{goto q
}
I=ar
r:as= *_i32(a,uint32(H)+16)
at=int32(*_u16(a,uint32(H)+4))
if at&2!=0{goto s
}
J=as
t:au=Fn37983(m,J,I,j<<1)
a=m.M
if base.B2i32(au==0)==0{b=c
goto a
}
u:K=int32(*_u16(a,uint32(l0)+616))
if K&1!=0{goto v
}
L=int32(*_u16(a,uint32(l1)+616))
if L&1!=0{b=c
goto a
}
aw= *_i32(a,uint32(l0)+620)
N=base.I32_extend16_s(K)
if N<0{goto w
}
l=N>>5
x:ax= *_i32(a,uint32(l1)+620)
n=base.I32_extend16_s(L)
if n<0{goto y
}
O=n>>5
z:if l!=O{b=c
goto a
}
P=l0+612
ay= *_i32(a,uint32(l1)+628)
if n&2!=0{goto A
}
Q=ay
B:az= *_i32(a,uint32(P)+16)
aA=int32(*_u16(a,uint32(P)+4))
if aA&2!=0{goto C
}
R=az
D:aB=Fn37983(m,R,Q,l<<1)
a=m.M
if base.B2i32(aB==0)==0{b=c
goto a
}
E:S= *_i32(a,uint32(l0)+116)
aC= *_i32(a,uint32(l1)+116)
aD= *_i32(a,uint32(S))
aE= *_i32(a,uint32(aD)+12)
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,S,aC)
a=m.M
aG=m.ExcPending
if aG!=0{goto F
}
if aF==0{b=c
goto a
}
T=0
d=T
o=T
G:e=l0+d
U=int32(*_u16(a,uint32(e+192)))
if U&1!=0{goto H
}
f=l1+d
V=int32(*_u16(a,uint32(f+192)))
if V&1!=0{b=c
goto a
}
aI= *_i32(a,uint32(e+196))
W=base.I32_extend16_s(U)
if W<0{goto I
}
p=W>>5
J:aJ= *_i32(a,uint32(f+196))
q=base.I32_extend16_s(V)
if q<0{goto K
}
X=q>>5
L:if p!=X{b=c
goto a
}
Y=e+188
aK= *_i32(a,uint32(f+204))
if q&2!=0{goto M
}
Z=aK
N:aL= *_i32(a,uint32(Y)+16)
aM=int32(*_u16(a,uint32(Y)+4))
if aM&2!=0{goto O
}
aa=aL
P:aN=Fn37983(m,aa,Z,p<<1)
a=m.M
r=base.B2i32(base.B2i32(aN==0)!=0)
Q:if r&1!=0{goto R
}
e:if r&1==0{b=c
goto a
}
ab=572
s=l0+ab
t=l1+ab
u=0
S:ac= *_i32(a,uint32(s))
ad= *_i32(a,uint32(t))
ae=base.B2i32(ac==ad)
if 8<uint32(u){b=ae
goto a
}
af=4
if ad==ac{s=s+af
t=t+af
u=u+1
goto S
}
b=ae
a:g=b
goto b
d:an=Fn37990(m,h,i)
a=m.M
goto j
T:i=l0+95
goto d
c:al=int32(*_u8(a,uint32(w)+4))
switch al{case 0:i=y
goto d
case 1:goto T
case 2:goto U
default:goto i
}
g:h=l1+95
goto c
h:ak= *_i32(a,uint32(x)+28)
z= *_i32(a,uint32(ak)+4)
if z!=0{goto V
}
A=9844351
W:h=A
goto c
V:A=z
goto W
U:am= *_i32(a,uint32(w)+28)
B= *_i32(a,uint32(am)+4)
if B!=0{goto X
}
C=9844351
Y:i=C
goto d
X:C=B
goto Y
k:g=0
goto b
l:ao=int32(*_u16(a,uint32(l1)+128))
if ao&1!=0{goto u
}
g=0
goto b
m:j=ap
goto n
o:G=aq
goto p
q:I=l1+130
goto r
s:J=l0+130
goto t
v:av=int32(*_u16(a,uint32(l1)+616))
if av&1!=0{goto E
}
g=0
goto b
w:l=aw
goto x
y:O=ax
goto z
A:Q=l1+618
goto B
C:R=l0+618
goto D
F:return 0
H:aH=int32(*_u16(a,uint32(l1+d+192)))
r=aH
goto Q
I:p=aI
goto J
K:X=aJ
goto L
M:Z=f+194
goto N
O:aa=e+194
goto P
R:if uint32(o)<5{d=d- -64
o=o+1
goto G
}
goto e
goto e
}
func Fn33612(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var H,b,I,J,l,c,K,L,N,n,O,o,p,P,Q,R int32
var q,g,r,s,t,S,u,h,d,v,T,U,w,e,f,x int32
var y,i,V,z,j,W,X,A,Y,B,C,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,D,k,aj,ak,al,E,F,am,an,ao,ap int32
var aq,ar,G int32
_,_,_,_,_,_,_=P,Z,ad,ah,ak,an,aq
H=m.G0
b=H-16
m.G0=b
I= *_i32(a,uint32(l6))
if 0<I{goto g
}
l=l0>>31
c=l0^l-l
if l2==0{goto c
}
if 1000<=uint32(c){goto h
}
i:K=90
*_u16(a,uint32(b))=uint16(K)
L=int32(*_u8(a,uint32(l5)+4))
if L&1!=0{goto j
}
k:n=0
O= *_i32(a,uint32(l5)+8)
o=int32(*_i16(a,uint32(l5)+4))
if o<n{goto l
}
p=o>>5
m:P=Fn35518(m,l5,n,p,b,0,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+16
return
g:Fn35503(m,l5)
a=m.M
J=m.ExcPending
if J==0{goto b
}
a:return
c:if 86400000<=uint32(c){goto n
}
q=3600000
g=base.I32_div_u_s(c,q)
*_i32(a,uint32(b))=g
r=c-g*q
s=60000
t=base.I32_div_u_s(r,s)
*_i32(a,uint32(b)+4)=t
S=base.I32_div_u_s((r-t*s)&65535,int32(1000))
*_i32(a,uint32(b)+8)=S
u=2
if l4!=0{goto o
}
h=u
p:d=base.B2i32(l3==0)
if uint32(d)<uint32(h){goto q
}
f=u
r:x=43
if 0<=l0{j=x
goto e
}
y=f
i=b
s:V= *_i32(a,uint32(i))
if V==0{goto t
}
j=45
e: *_u16(a,uint32(b)+14)=uint16(j)
W=int32(*_u8(a,uint32(l5)+4))
if W&1!=0{goto u
}
v:A=0
Y= *_i32(a,uint32(l5)+8)
B=int32(*_i16(a,uint32(l5)+4))
if B<A{goto w
}
C=B>>5
x:Z=Fn35518(m,l5,A,C,b+14,0,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=base.I32_div_u_s(c,int32(36000000))
ac=ab|48
*_u16(a,uint32(b)+14)=uint16(ac)
ad=Fn35502(m,l5,b+14,0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=base.I32_rem_u_s(g,int32(10))
ag=af|48
*_u16(a,uint32(b)+14)=uint16(ag)
ah=Fn35502(m,l5,b+14,0,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if f==1{goto b
}
D=f-1
k=b+4
y:if l1==0{goto z
}
f:E= *_i32(a,uint32(k))
F=base.I32_div_s(E,int32(10))
am=F+48
*_u16(a,uint32(b)+14)=uint16(am)
an=Fn35502(m,l5,b+14,0,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=E-F*10+48
*_u16(a,uint32(b)+14)=uint16(ap)
aq=Fn35502(m,l5,b+14,0,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G=D-1
if G!=0{D=G
k=k+4
goto y
}
goto b
h:if l4==0{goto c
}
if 59999<uint32(c){goto c
}
goto i
j:N=2
*_u16(a,uint32(l5)+4)=uint16(N)
goto k
l:p=O
goto m
n:Fn35503(m,l5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l6))=1
goto b
o:h=1
goto p
q:if l4!=0{goto A
}
v=8
B:T= *_i32(a,uint32(b+v))
if T!=0{e=h
goto d
}
if l3==0{goto C
}
if l4!=0{goto D
}
U= *_i32(a,uint32(b)+4)
if U!=0{goto E
}
w=d
F:e=w
d:f=e+1
goto r
A:v=4
goto B
C:e=d
goto d
D:e=d
goto d
E:w=1
goto F
t:z=y-1
if z!=0{y=z
i=i+4
goto s
}
j=x
goto e
u:X=2
*_u16(a,uint32(l5)+4)=uint16(X)
goto v
w:C=Y
goto x
z:aj=58
*_u16(a,uint32(b)+14)=uint16(aj)
ak=Fn35502(m,l5,b+14,0,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto f
goto f
}
func Fn33802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,R,b,S,T,t,U,u,v,V,W,X,Y,w,h,d int32
var Z,q,aa,ab,ac,x,y,e,ad,z,f,i,ae,A,B,C int32
var D,j,k,E,l,af,F,n,ag,G,r,H,ah,ai,I,c int32
var aj,ak,J,K,al,L,N,am,s,O,an,o,ao,P,ap,Q int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,g int32
var aF,aG,aH int64
_,_=ak,av
p=0
R=m.G0
b=R-80
m.G0=b
S= *_i32(a,uint32(l1))
if p<S{g=p
goto b
}
T= *_i32(a,uint32(l0)+120)
t=Fn35666(m,T,25888104,0,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+124)=t
u= *_i32(a,uint32(l1))
if u==2{goto f
}
if 0<u{g=p
goto b
}
w=0
*_i32(a,uint32(b)+32)=w
h=l0+96
d=Fn35660(m,t,8497425,w,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=b+32
if q!=0{goto g
}
h:e=0
d:ad= *_i32(a,uint32(b)+32)
if 0<ad{goto e
}
z= *_i32(a,uint32(b)+24)
if 14<uint32(z-1){goto e
}
f=z+1
if f<=0{goto c
}
if f&1!=0{goto i
}
B=e
C=h
D=f
j:if f==1{goto c
}
j=B
k=C
E=D+2
k:l=int32(*_u16(a,uint32(j)))
if uint32(l)<=127{goto l
}
m:F=0
n: *_u8(a,uint32(k))=uint8(F)
n=int32(*_u16(a,uint32(j+2)))
if uint32(n)<=127{goto o
}
p:G=0
q: *_u8(a,uint32(k+1))=uint8(G)
r=2
H=E-r
if r<H{j=j+4
k=k+r
E=H
goto k
}
c:if d!=0{goto r
}
s:I=l0+96
c=l0+80
aj=int32(*_u8(a,uint32(l0)+80))
if aj==0{goto t
}
ax=Fn37990(m,c,I)
a=m.M
if ax==0{goto u
}
v:az=Fn37990(m,c,8833407)
a=m.M
if az==0{goto w
}
x:aB=Fn37990(m,c,8999800)
a=m.M
if aB==0{goto y
}
z:aD=Fn33803(m,l0,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
g=aD
b:m.G0=b+80
return g
a:return 0
f: *_i32(a,uint32(l1))= -127
v= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(v)+8)
*_i32(a,uint32(v)+8)=V+1
W= *_i32(a,uint32(l0)+4)
X=Fn33807(m,l0+8,W,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g=X
goto b
g:aa= *_i32(a,uint32(q))
if 0<aa{e=0
goto d
}
if d!=0{goto A
}
y=1
B: *_i32(a,uint32(q))=y
goto h
A:ab= *_i32(a,uint32(d)+4)
ac= *_i32(a,uint32(d)+88)
x=Fn35694(m,ab+20,ac,b+24)
a=m.M
if x!=0{e=x
goto d
}
y=17
goto B
e:ah=int32(*(*uint8)(unsafe.Add(a,_consts[247])))
*_u8(a,uint32(h)+8)=uint8(ah)
aF= *(*int64)(unsafe.Add(a,_consts[248]))
*_i64(a,uint32(h))=aF
goto c
i:i=int32(*_u16(a,uint32(e)))
if uint32(i)<=127{goto C
}
D:A=0
E: *_u8(a,uint32(h))=uint8(A)
B=e+2
C=l0+97
D=f-1
goto j
C:ae= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[249]))
if int32(uint32(ae)>>(uint(i)%32))&1!=0{A=i
goto E
}
goto D
l:af= *_i32(a,uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[249]))
if int32(uint32(af)>>(uint(l)%32))&1!=0{F=l
goto n
}
goto m
o:ag= *_i32(a,uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[249]))
if int32(uint32(ag)>>(uint(n)%32))&1!=0{G=n
goto q
}
goto p
r:Fn35641(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto s
t:ak=Fn37985(m,c,I)
a=m.M
J= *_i32(a,uint32(l0)+112)
K=J|2
*_i32(a,uint32(l0)+112)=K
al=Fn37990(m,c,8833407)
a=m.M
if al==0{goto F
}
N=K
G:am=Fn37990(m,c,8999800)
a=m.M
if am==0{goto H
}
I:s=b+32
O=8733193
*_i32(a,uint32(s))=O
an=Fn37997(m,O)
a=m.M
*_i32(a,uint32(s)+4)=an
o=b+24
*_i32(a,uint32(o))=c
if c==0{goto J
}
ao=Fn37997(m,c)
a=m.M
*_i32(a,uint32(o)+4)=ao
K:aG= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=aG
aH= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=aH
P=l0+44
Fn34422(m,P,b+16,b+8,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Q=0
*_u8(a,uint32(b)+40)=uint8(Q)
*_i32(a,uint32(b)+36)=Q
*_i32(a,uint32(b)+32)=25888124
aq=Fn34402(m,b+44,P)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+24)=0
as= *_i32(a,uint32(l0))
Fn31671(m,as,b+32,l0,b+24,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+32)=25888124
au= *_i32(a,uint32(b)+24)
av=Fn34397(m,aq)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g=au
goto b
F:L=J|3
*_i32(a,uint32(l0)+112)=L
N=L
goto G
H: *_i32(a,uint32(l0)+112)=N|4
goto I
J: *_i32(a,uint32(o)+4)=0
goto K
u:ay= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=ay|2
goto v
w:aA= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=aA|1
goto x
y:aC= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=aC|4
goto z
}
func Fn34020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,W,X,Y,b,d,Z,h,r,aa,s,e,t,i,j,ab int32
var ac,k,u,ad,v,ae,w,x,l,af,y,z,ag,ah,ai,aj int32
var ak,al,am,A,an,B,C,ao,f,ap,D,aq,E,F,n,G int32
var ar,as,H,I,o,at,J,K,au,av,aw,ax,ay,L,az,aA int32
var N,aB,aC,g,O,aD,p,P,aE,Q,R,S,T,U,V,c int32
q=0
W=m.G0
X=m.G4
if W-X<65536{goto e
}
Y=m.G0
b=Y-16
m.G0=b
d= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+12)=d
if d<=l3{goto f
}
aa= *_i32(a,uint32(l0)+20)
s=int32(*_i16(a,uint32(l0)+16))
if s<0{goto g
}
e=s>>5
h:if 0<e{goto i
}
f=d
j:ap= *_i32(a,uint32(l0)+84)
if 0<=ap{V=f
goto k
}
D=1
*_i32(a,uint32(l0)+84)=f+D
aq= *_i32(a,uint32(l2))
T=f
U=aq+D
l: *_i32(a,uint32(l0)+88)=U
V=T
k: *_i32(a,uint32(l2))=V
c=2
a:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+84)=S
T=Q
U=R
goto l
m:E=d
F=h
n=q
G=q
n:if l4==0{goto d
}
if l3!=E{goto d
}
c=1
goto a
f:Z= *_i32(a,uint32(l0)+20)
h=int32(*_i16(a,uint32(l0)+16))
if h<0{goto o
}
r=h>>5
p:if 0<r{goto m
}
Q=d
R=d
S=d
goto c
o:r=Z
goto p
g:e=aa
goto h
i:t=1
i=e+t
j=e<<(uint(t)%32)-2
q:ab= *_i32(a,uint32(l0)+76)
ac= *_i32(a,uint32(l0)+20)
k=int32(*_i16(a,uint32(l0)+16))
if k<0{goto r
}
u=k>>5
s:if uint32(i-2)<uint32(u){goto t
}
w=65535
u:x=w&65535
l=Fn33996(m,ab,x)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if l==0{goto v
}
al= *_i32(a,uint32(l))
am= *_i32(a,uint32(al)+8)
A=m.T0[am].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,l1,b+12,l3,l4)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if A!=2{c=A
goto a
}
w:B=1
C=i-B
if uint32(B)<uint32(C){i=C
j=j-2
goto q
}
ao= *_i32(a,uint32(b)+12)
f=ao
goto j
r:u=ac
goto s
t:ad= *_i32(a,uint32(l0)+28)
if k&2!=0{goto x
}
v=ad
y:ae=int32(*_u16(a,uint32(v+j)))
w=ae
goto u
x:v=l0+18
goto y
b:return 0
v:y=0
z= *_i32(a,uint32(b)+12)
if z<=l3{c=y
goto a
}
ag= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(ag)+36)
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,l1,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!=x{c=y
goto a
}
ak= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ak-1
goto w
z:aE= *_i32(a,uint32(l2))
Q=g
R=g
S=aE
goto c
d:ar= *_i32(a,uint32(l0)+76)
as= *_i32(a,uint32(l0)+28)
if F&2!=0{goto A
}
H=as
B:I=int32(*_u16(a,uint32(H+n)))
o=Fn33996(m,ar,I)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if o==0{goto C
}
az= *_i32(a,uint32(o))
aA= *_i32(a,uint32(az)+8)
N=m.T0[aA].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,o,l1,b+12,l3,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if N!=2{c=N
goto a
}
aC= *_i32(a,uint32(b)+12)
g=aC
D:O=G+1
aD= *_i32(a,uint32(l0)+20)
p=int32(*_i16(a,uint32(l0)+16))
if p<0{goto E
}
P=p>>5
F:if O<P{E=g
F=p
n=n+2
G=O
goto n
}
goto z
A:H=l0+18
goto B
C:J=0
K= *_i32(a,uint32(b)+12)
if l3<=K{c=J
goto a
}
au= *_i32(a,uint32(l1))
av= *_i32(a,uint32(au)+36)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,l1,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw!=I{c=J
goto a
}
ay= *_i32(a,uint32(b)+12)
L=ay+1
*_i32(a,uint32(b)+12)=L
g=L
goto D
E:P=aD
goto F
}
func Fn34509(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,W,X,Y,Z,aa,j,ab,z,ac,A,B,n,C int32
var D,ad,o,E,F,ae,G,af,H,ag,k,I,b,ah,J,ai int32
var p,aj,ak,al,am,an,q,ao,ap,g,r,s,K,L,N,O int32
var P,t,u,v,Q,R,S,h,l,T,w,x,U,V,aq,i int32
var d,y int32
c= *_i32(a,uint32(l0)+4)
e= -1
if l1&-1024==55296{d=e
goto a
}
f= *_i32(a,uint32(c)+32)
W= *_i32(a,uint32(f)+4)
if uint32(l1)<=65535{goto g
}
if uint32(l1)<=1114111{goto h
}
ag= *_i32(a,uint32(f)+12)
k=ag-1
c:I=1
b=int32(*_u16(a,uint32(W+k<<(uint(I)%32))))
if b==I{d=e
goto a
}
ah=int32(*_u16(a,uint32(c)+12))
if uint32(b)<uint32(ah){goto i
}
if 64511<uint32(b){d=e
goto a
}
ak=int32(*_u16(a,uint32(c)+28))
if uint32(b)<uint32(ak){d=e
goto a
}
al= *_i32(a,uint32(c)+36)
am=int32(*_u16(a,uint32(c)+22))
an=int32(*_u16(a,uint32(c)+26))
q=al+(am+(b-an))&-2
ao=int32(*_u16(a,uint32(c)+30))
if uint32(ao)<=uint32(b){g=q
goto d
}
ap=int32(*_u16(a,uint32(q)))
g=q+ap&31<<1+2
d:if 1114111<uint32(l2){d=e
goto a
}
if uint32(l2)<=13311{goto j
}
R=l2<<6&65472
S=(int32(uint32(l2)>>9)+13312)&32766
h=g
e:l=int32(*_u16(a,uint32(h)))
if uint32(l)<uint32(S){goto k
}
w= -1
if S!=l&32766{i=w
goto b
}
x=int32(*_u16(a,uint32(h)+2))
if uint32(x)<uint32(R){goto l
}
if R!=x&65472{i=w
goto b
}
U=h
V=x<<16&4128768
m:aq=int32(*_u16(a,uint32(U)+4))
i=V|aq
b:d=i>>1
a:y=d
f:return y
g:X= *_i32(a,uint32(f))
Y=int32(*_u16(a,uint32(X+int32(uint32(l1)>>5)&134217726)))
k=Y+l1&63
goto c
h:Z= *_i32(a,uint32(f)+16)
if Z<=l1{goto n
}
j= *_i32(a,uint32(f))
ab=int32(*_u8(a,uint32(f)+22))
if ab!=0{goto o
}
z=2040
p:ac=int32(*_u16(a,uint32(j+l1>>14<<1+z)))
A=int32(*_i16(a,uint32(j+int32(uint32(l1)>>8)&62+ac<<1)))
B=A&65535
n=int32(uint32(l1)>>4)
C=n&31
if 0<=A{goto q
}
o=1
E=2
F=j+B&32767<<(uint(o)%32)+n&24<<(uint(o)%32)+int32(uint32(C)>>(uint(E)%32))&6
ae=int32(*_u16(a,uint32(F)))
G=n&7<<(uint(o)%32)
af=int32(*_u16(a,uint32(F+G)+2))
H=ae<<(uint(G+E)%32)&196608|af
r:k=H+l1&15
goto c
n:aa= *_i32(a,uint32(f)+12)
k=aa-2
goto c
o:z=128
goto p
q:D=1
ad=int32(*_u16(a,uint32(j+C<<(uint(D)%32)+B<<(uint(D)%32))))
H=ad
goto r
i:if b==2{goto s
}
J=int32(*_u16(a,uint32(c)+10))
if J==b{goto t
}
ai= *_i32(a,uint32(c)+36)
p=ai+b&65534
if uint32(b)<=uint32(J){g=p
goto d
}
aj=int32(*_u16(a,uint32(p)))
g=p+aj&31<<1+2
goto d
s:if 20<uint32(l2-4449){d=e
goto a
}
y=(l1*21+l2)*28-2639516
goto f
t:if 26<uint32(l2-4520){d=e
goto a
}
y=l1+l2-4519
goto f
j:r=l2<<1
s=int32(*_u16(a,uint32(g)))
if uint32(s)<uint32(r){goto u
}
u=s
v=g
v:if r!=u&32766{i= -1
goto b
}
Q=int32(*_u16(a,uint32(v)+2))
if u&1==0{i=Q
goto b
}
U=v
V=Q<<16
goto m
u:K=s
L=g
w:N=1
O=L+K&N<<(uint(N)%32)
P=O+4
t=int32(*_u16(a,uint32(O)+4))
if uint32(t)<uint32(r){K=t
L=P
goto w
}
u=t
v=P
goto v
k:T=1
h=h+l&T<<(uint(T)%32)+4
goto e
l:if base.I32_extend16_s(l)<0{i=w
goto b
}
h=h+6
goto e
}
func Fn35053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var d,b2,C,b3,aX,b4,aY,v,J,K,ah,j,b5,b6,aZ,a0 int32
var a1,a2,a3,a4,ai,aj,r,s,a5,ak,al,am,a6,a7,a8,b int32
var c,a9,an,ao,D,k,b7,ap,E,ba,b8,bb,bc,w,l,n int32
var bd,b9,be,ca,aq,cb,bf,ar,as,cc,L,N,bg,x,t,bh int32
var bi,F,at,bj,bk,bl,e,i,O,u,P,G,y,cd,bm,bn int32
var bo,bp,bq,br,bs,Q,au,H,bt,o,R,ce,bu,bv,bw,cf int32
var z,p,q,S,av,aw,ax,cg,ay,az,T,aA,aB,aC,aD,aE int32
var ch,aF,aG,aH,U,aI,V,W,X,Y,A,I,f,bx,by,aJ int32
var bz,aK,ci,bA,bB,bC,bD,bE,bF,bG,g,bH,h,cj,bI,ck int32
var bJ,cl,bK,cm,Z,cn,bL,co,bM,cp,bN,cq,bO,bP,aL,bQ int32
var bR,aM,bS,cr,aa,bT,bU,bV,aN,aO,cs,aP,bW,ct,B,ab int32
var ac,bX,bY,aQ,aR,cu,aS,bZ,b0,b1,aT,ad,ae,af,ag,cv int32
var cw,cx,cy,aU,aV,aW int32
_=cc
d=l2
b2=m.G0
C=b2-16
m.G0=C
*_i32(a,uint32(C)+12)=0
b3= *_i32(a,uint32(l0)+24)
aX=int32(*_u8(a,uint32(b3)+200))
if aX==12{goto n
}
if aX==219{goto o
}
aY= -1
p:v=aY
q:J=l0+37
K= *_i32(a,uint32(l3))
ah=l4-K
j=0
if l1==j{O=j
goto d
}
b5= *_i32(a,uint32(l1)+8)
if b5<=0{O=j
goto d
}
b6= *_i32(a,uint32(l1)+4)
if v==0{goto r
}
a2=ah
a3=l9
s:a4=0
ai=j
aj=j
r=j
s=j
t:a5=l1+b6+a4<<2
ak= *_i32(a,uint32(a5))
al=ak&16777215
if al==0{b=ai
c=aj
goto g
}
am=r+s
if v<0{goto u
}
a6=base.B2i32(v==0)^base.B2i32(am!=1)
if a6!=0{goto v
}
a7=ai
w:if a6!=0{goto x
}
a8=aj
y:b=a7
c=a8
g:if r<d{goto z
}
if a2<=s{goto A
}
a9=K+s
an=r
ao=s+1
B:D=int32(*_u8(a,uint32(a9)))
k=a5+4
b7= *_i32(a,uint32(k))
ap=int32(uint32(b7)>>24)
if uint32(D)<uint32(ap){e=b
i=c
goto a
}
E=int32(uint32(ak)>>24)
ba=int32(*_u8(a,uint32(k+E<<2-1)))
if uint32(ba)<uint32(D){e=b
i=c
goto a
}
if E!=ba-ap+1{goto C
}
b8= *_i32(a,uint32(k+(D-ap)<<2))
bi=b8
D:F=bi&16777215
if F==0{e=b
i=c
goto a
}
if uint32(F)<2031616{a4=F
ai=b
aj=c
r=an
s=ao
goto t
}
at=an+ao
if v<0{goto E
}
bj=base.B2i32(v==0)^base.B2i32(at!=1)
if bj!=0{goto F
}
bk=b
G:if bj!=0{goto H
}
bl=c
I:e=bk
i=bl
a:if e==0{goto J
}
*_i32(a,uint32(C+12))=i& -8388609
O=e
d:u=O
h:if 0<u{goto K
}
aL=0
if aL<=u{aW=aL
goto i
}
*_u8(a,uint32(l0)+255)=uint8(d)
if 0<d{goto L
}
B=aL
ab=K
M:ac=0-u
if uint32(ac)<=uint32(B){aV=ab
goto j
}
bX=(ac-B)&3
if bX==0{goto N
}
bY=bX
aQ=B
aR=ab
O:cu=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(l0+222+aQ))=uint8(cu)
aS=1
bZ=aQ+aS
b0=aR+aS
b1=bY-aS
if b1!=0{bY=b1
aQ=bZ
aR=b0
goto O
}
aT=bZ
ad=b0
P:if 4294967292<uint32(u+B){aV=ad
goto j
}
ae=0
Q:af=l0+aT+ae
ag=ae+ad
cv=int32(*_u8(a,uint32(ag)))
*_u8(a,uint32(af+222))=uint8(cv)
cw=int32(*_u8(a,uint32(ag+1)))
*_u8(a,uint32(af+223))=uint8(cw)
cx=int32(*_u8(a,uint32(ag+2)))
*_u8(a,uint32(af+224))=uint8(cx)
cy=int32(*_u8(a,uint32(ag+3)))
*_u8(a,uint32(af+225))=uint8(cy)
aU=ae+4
if ac-aT!=aU{ae=aU
goto Q
}
aV=aU+ad
j: *_u8(a,uint32(l0)+254)=uint8(ac)
*_i32(a,uint32(l3))=aV
R:aW=1
i:m.G0=C+16
return aW
n:b4=int32(*_i8(a,uint32(l0)+48))
v=b4
goto q
o:aY=1
goto p
r:aZ=1
if aZ<d{O=j
goto d
}
if 0<ah{goto S
}
a0=ah
T:if d!=1{goto U
}
a1=0
V:a2=a1
a3=aZ
goto s
S:a0=1
goto T
U:a1=a0
goto V
u:b=am
c=al
goto g
v:a7=am
goto w
x:a8=al
goto y
C:bc=0
if uint32(ak)<33554432{x=E
t=bc
goto b
}
w=D<<24
l=E
n=bc
bd=E
W:if uint32(bd)<=4{goto X
}
bf=2
ar=base.I32_div_s(l+n,bf)
as= *_i32(a,uint32(k+ar<<(uint(bf)%32)))
cc=base.B2i32(uint32(w|16777215)<uint32(as))
if uint32(w|16777215)<uint32(as){goto Y
}
L=l
Z:if uint32(w|16777215)<uint32(as){goto aa
}
N=ar
ab:bg=L-N
if 1<bg{l=L
n=N
bd=bg
goto W
}
x=L
t=N
b:if x<=t{e=b
i=c
goto a
}
bh= *_i32(a,uint32(k+t<<2))
if int32(uint32(bh)>>24)!=D{e=b
i=c
goto a
}
bi=bh
goto D
A:if a3!=0{e=b
i=c
goto a
}
bb=r+s
if 31<bb{e=b
i=c
goto a
}
u=0-bb
goto h
z:a9=J+r
an=r+1
ao=s
goto B
X:b9= *_i32(a,uint32(k+n<<2))
if uint32(w)<=uint32(b9){x=l
t=n
goto b
}
be=n+1
ca= *_i32(a,uint32(k+be<<2))
if uint32(w)<=uint32(ca){goto ac
}
aq=n+2
if l<=aq{goto k
}
cb= *_i32(a,uint32(k+aq<<2))
if uint32(cb)<uint32(w){goto k
}
x=l
t=aq
goto b
ac:x=l
t=be
goto b
k:x=l
t=n+3
goto b
Y:L=ar
goto Z
aa:N=n
goto ab
E:e=at
i=F
goto a
F:bk=at
goto G
H:bl=F
goto I
J:u=0
goto h
K: *_i32(a,uint32(l3))=K+(u-d)
P= *_i32(a,uint32(C)+12)
if uint32(P)<=3145727{goto ad
}
bw=1
cf= *_i32(a,uint32(l1)+12)
z=l1+cf+P&262143<<(uint(bw)%32)
p=int32(uint32(P)>>18)-12
q= *_i32(a,uint32(l5))
if l7==0{goto l
}
S= *_i32(a,uint32(l7))
if S==0{goto l
}
if p<=0{goto ae
}
if uint32(q)<uint32(l6){goto af
}
V=z
W=q
X=p
Y=S
e: *_i32(a,uint32(l7))=Y
A=V
I=W
f=X
c: *_i32(a,uint32(l5))=I
if 0<f{goto ag
}
ah:aW=bw
goto i
ad:G=P-2031616
y= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(y){o=G
R=y
goto f
}
if G<=65535{goto ai
}
cd=int32(uint32(G)>>10)-10304
*_u16(a,uint32(y))=uint16(cd)
bm=G&1023| -9216
bn=2
bo=y+bn
if uint32(l6)<=uint32(bo){goto aj
}
*_u16(a,uint32(bo))=uint16(bm)
bp=4
bq=1
ak:br=bq
bs=bp
Q= -1
al:au=y+bs
if l7==0{o=Q
R=au
goto f
}
H= *_i32(a,uint32(l7))
if H==0{o=Q
R=au
goto f
}
*_i32(a,uint32(H))=l8
if br!=0{goto am
}
bt=H+4
an: *_i32(a,uint32(l7))=bt
o=Q
R=au
f: *_i32(a,uint32(l5))=R
if 0<=o{goto ao
}
ap:goto R
ai: *_u16(a,uint32(y))=uint16(G)
bp=2
bq=0
goto ak
aj:br=0
bs=bn
Q=bm&57343
goto al
am: *_i32(a,uint32(H)+4)=l8
bt=H+8
goto an
ao:if l0!=0{goto aq
}
ar: *_i32(a,uint32(l10))=15
goto ap
aq:if uint32(o)<=65535{goto as
}
ce=o&1023|56320
*_u16(a,uint32(l0)+118)=uint16(ce)
bu=int32(uint32(o)>>10)-10304
bv=2
at: *_u8(a,uint32(l0)+65)=uint8(bv)
*_u16(a,uint32(l0)+116)=uint16(bu)
goto ar
as:bu=o
bv=1
goto at
af:aB=z
aC=p
aD=q
aE=S
au: *_i32(a,uint32(aE))=l8
ch=int32(*_u16(a,uint32(aB)))
*_u16(a,uint32(aD))=uint16(ch)
aF=aC-1
aG=aE+4
aH=2
U=aD+aH
aI=aB+aH
if uint32(aC)<uint32(aH){V=aI
W=U
X=aF
Y=aG
goto e
}
if uint32(U)<uint32(l6){aB=aI
aC=aF
aD=U
aE=aG
goto au
}
V=aI
W=U
X=aF
Y=aG
goto e
l:if p<=0{goto av
}
if uint32(l6)<=uint32(q){goto aw
}
av=z
aw=p
ax=q
ax:cg=int32(*_u16(a,uint32(av)))
*_u16(a,uint32(ax))=uint16(cg)
ay=aw-1
az=2
T=ax+az
aA=av+az
if uint32(aw)<uint32(az){A=aA
I=T
f=ay
goto c
}
if uint32(T)<uint32(l6){av=aA
aw=ay
ax=T
goto ax
}
A=aA
I=T
f=ay
goto c
ae:V=z
W=q
X=p
Y=S
goto e
av:A=z
I=q
f=p
goto c
aw:A=z
I=q
f=p
goto c
ag:if l0==0{goto m
}
*_u8(a,uint32(l0)+65)=uint8(f)
bx=l0+116
by=f&7
if by==0{goto ay
}
aJ=A
bz=by
aK=bx
az:ci=int32(*_u16(a,uint32(aJ)))
*_u16(a,uint32(aK))=uint16(ci)
bA=2
bB=aK+bA
bC=aJ+bA
bD=bz-1
if bD!=0{aJ=bC
bz=bD
aK=bB
goto az
}
bE=bC
bF=bB
bG=f& -8
aA:if uint32(f)<8{goto m
}
g=bE
bH=bG+8
h=bF
aB:cj=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(h))=uint16(cj)
bI=2
ck=int32(*_u16(a,uint32(g+bI)))
*_u16(a,uint32(h+bI))=uint16(ck)
bJ=4
cl=int32(*_u16(a,uint32(g+bJ)))
*_u16(a,uint32(h+bJ))=uint16(cl)
bK=6
cm=int32(*_u16(a,uint32(g+bK)))
*_u16(a,uint32(h+bK))=uint16(cm)
Z=8
cn=int32(*_u16(a,uint32(g+Z)))
*_u16(a,uint32(h+Z))=uint16(cn)
bL=10
co=int32(*_u16(a,uint32(g+bL)))
*_u16(a,uint32(h+bL))=uint16(co)
bM=12
cp=int32(*_u16(a,uint32(g+bM)))
*_u16(a,uint32(h+bM))=uint16(cp)
bN=14
cq=int32(*_u16(a,uint32(g+bN)))
*_u16(a,uint32(h+bN))=uint16(cq)
bO=16
bP=bH-Z
if Z<bP{g=g+bO
bH=bP
h=h+bO
goto aB
}
m: *_i32(a,uint32(l10))=15
goto ah
ay:bE=A
bF=bx
bG=f
goto aA
L:bQ=d&3
bR=0
if 4<=uint32(d){goto aC
}
bT=J
bU=bR
aD:bV=bQ
aN=bT
aO=l0+bU+222
aE:cs=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(aO))=uint8(cs)
aP=1
bW=bV-aP
if bW!=0{bV=bW
aN=aN+aP
aO=aO+aP
goto aE
}
aF:ct= *_i32(a,uint32(l3))
B=d
ab=ct
goto M
aC:aM=bR
aG:bS=J+aM
cr= *_i32(a,uint32(bS))
*_i32(a,uint32(bS+185))=cr
aa=aM+4
if d&2147483644!=aa{aM=aa
goto aG
}
if bQ==0{goto aF
}
bT=J+aa
bU=aa
goto aD
N:aT=B
ad=ab
goto P
}
func Fn35335(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var h,a,b,c,d,i,e,f int32
_=i
if l1<0{goto b
}
a=l1
c:if uint32(a-2)<=6{goto d
}
e:f=0
f:return f
b:h=Fn37997(m,l0)
g=m.M
a=h
goto c
d:b=l0
c=a-1
g:d=int32(*(*int8)(unsafe.Add(g,uint32(b))))
i=base.B2i32(uint32((d&223-65)&255)<26)
if uint32((d&223-65)&255)<26{goto h
}
a:if uint32((d&223-65)&255)<26{f=1
goto f
}
goto e
h:e=1
if c!=0{b=b+e
c=c-e
goto g
}
goto a
goto a
}
func Fn35807(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,E,n,b,F,G,r,H,s,t,o,I,f,g,J,K int32
var L,u,v,N,c,h,O,P,Q,w,x,R,d,i,S,T int32
var U,y,z,V,e,j,W,X,Y,A,B,Z,k,l,aa,ab int32
var ac,C,D,ad,p int32
q=0
E= *_i32(a,uint32(l2))
if q<E{p=q
goto a
}
n= *_i32(a,uint32(l1)+24)
b=Fn35800(m,l0,n,l2)
a=m.M
F=m.ExcPending
if F!=0{goto m
}
G= *_i32(a,uint32(l2))
if 0<G{p=b
goto a
}
r= *_i32(a,uint32(b)+56)
H= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(l1)+12)
t= *_i32(a,uint32(b)+12)
if s<t{goto n
}
o=t
o:if o!=0{goto p
}
q: *_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b)+56)=r
if n<=0{goto b
}
if n==0{goto b
}
I= *_i32(a,uint32(l1)+56)
base.MemoryCopy(m,r,I,n)
b:f= *_i32(a,uint32(b)+60)
g= *_i32(a,uint32(l1)+56)
if uint32(f)<uint32(g){goto c
}
J= *_i32(a,uint32(l1)+24)
if uint32(g+J)<=uint32(f){goto c
}
K= *_i32(a,uint32(b)+56)
u=K
v=g
r: *_i32(a,uint32(b)+60)=u+(f-v)
N= *_i32(a,uint32(l1)+56)
c=N
d:h= *_i32(a,uint32(b)+64)
if uint32(h)<uint32(c){goto e
}
O= *_i32(a,uint32(l1)+24)
if uint32(c+O)<=uint32(h){goto e
}
P= *_i32(a,uint32(b)+56)
w=P
x=c
s: *_i32(a,uint32(b)+64)=w+(h-x)
R= *_i32(a,uint32(l1)+56)
d=R
f:i= *_i32(a,uint32(b)+68)
if uint32(i)<uint32(d){goto g
}
S= *_i32(a,uint32(l1)+24)
if uint32(d+S)<=uint32(i){goto g
}
T= *_i32(a,uint32(b)+56)
y=T
z=d
t: *_i32(a,uint32(b)+68)=y+(i-z)
V= *_i32(a,uint32(l1)+56)
e=V
h:j= *_i32(a,uint32(b)+72)
if uint32(j)<uint32(e){goto i
}
W= *_i32(a,uint32(l1)+24)
if uint32(e+W)<=uint32(j){goto i
}
X= *_i32(a,uint32(b)+56)
A=X
B=e
u: *_i32(a,uint32(b)+72)=A+(j-B)
Z= *_i32(a,uint32(l1)+56)
k=Z
j:l= *_i32(a,uint32(b)+48)
if uint32(l)<uint32(k){goto k
}
aa= *_i32(a,uint32(l1)+24)
if uint32(k+aa)<=uint32(l){goto k
}
ab= *_i32(a,uint32(b)+56)
C=k
D=ab
v: *_i32(a,uint32(b)+48)=D+(l-C)
l:ad= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=ad& -33
p=b
a:return p
m:return 0
n:o=s
goto o
p:base.MemoryCopy(m,b,l1,o)
goto q
c:if uint32(f)<uint32(l1){c=g
goto d
}
L= *_i32(a,uint32(l1)+12)
if uint32(l1+L)<=uint32(f){c=g
goto d
}
u=b
v=l1
goto r
e:if uint32(h)<uint32(l1){d=c
goto f
}
Q= *_i32(a,uint32(l1)+12)
if uint32(l1+Q)<=uint32(h){d=c
goto f
}
w=b
x=l1
goto s
g:if uint32(i)<uint32(l1){e=d
goto h
}
U= *_i32(a,uint32(l1)+12)
if uint32(l1+U)<=uint32(i){e=d
goto h
}
y=b
z=l1
goto t
i:if uint32(j)<uint32(l1){k=e
goto j
}
Y= *_i32(a,uint32(l1)+12)
if uint32(l1+Y)<=uint32(j){k=e
goto j
}
A=b
B=l1
goto u
k:if uint32(l)<uint32(l1){goto l
}
ac= *_i32(a,uint32(l1)+12)
if uint32(l1+ac)<=uint32(l){goto l
}
C=l1
D=b
goto v
}
func Fn37053(m*base.Module,l0 int32,l1 int32){a:=m.M
var ei,b,H,ej,bE,cR,cS,ah,bF,cn,cT,cU,a2,a3,a4,a5 int32
var a6,a7,a8,e,ek,el,c,cV,em,aL,h,i,j,bG,co,cW int32
var en,ai,aj,k,l,n,cp,a9,I,eo,cX,ep,cY,ak,J,eq int32
var cZ,er,c0,al,K,es,c1,et,c2,am,L,eu,c3,ev,c4,N int32
var an,ew,c5,ex,c6,O,ao,ey,c7,ez,c8,P,ap,eA,c9,eB int32
var da,Q,aq,eC,db,eD,dc,R,ar,eE,cq,eF,dd,S,as,eG int32
var cr,eH,de,T,at,eI,cs,eJ,df,U,au,eK,ct,eL,dg,av int32
var aM,eM,cu,eN,dh,aT,aY,eO,cv,eP,di,ba,bb,eQ,cw,eR int32
var dj,dk,eS,dl,bH,o,p,q,bI,r,s,t,aN,bJ,aU,bK int32
var bc,bL,bM,bd,bN,bO,be,bP,bQ,bf,bR,bS,bg,bT,bU,bh int32
var bi,bV,cx,bj,eT,bW,eU,bX,eV,bY,eW,bZ,eX,eY,dm,eZ int32
var e0,dn,e1,e2,do,e3,e4,dp,e5,e6,dq,e7,e8,dr,e9,fa int32
var ds,fb,fc,dt,aw,b0,cy,du,dv,bk,bl,bm,bn,bo,bp,bq int32
var f,fd,fe,d,dw,ff,aO,u,v,w,b1,cz,dx,fg,ax,ay int32
var x,y,z,cA,br,V,fh,dy,fi,dz,az,W,fj,dA,fk,dB int32
var aA,X,fl,dC,fm,dD,aB,Y,fn,dE,fo,dF,Z,aC,fp,dG int32
var fq,dH,aa,aD,fr,dI,fs,dJ,ab,aE,ft,dK,fu,dL,ac,aF int32
var fv,dM,fw,dN,ad,aG,fx,cB,fy,dO,ae,aH,fz,cC,fA,dP int32
var af,aI,fB,cD,fC,dQ,ag,aJ,fD,cE,fE,dR,aK,aP,fF,cF int32
var fG,dS,aV,aZ,fH,cG,fI,dT,bs,bt,fJ,cH,fK,dU,dV,fL int32
var dW,b2,A,B,C,b3,D,E,F,aQ,b4,aW,b5,bu,b6,b7 int32
var bv,b8,b9,bw,ca,cb,bx,cc,cd,by,ce,cf,bz,bA,cg,cI int32
var bB,fM,ch,fN,ci,fO,cj,fP,ck,fQ,fR,dX,fS,fT,dY,fU int32
var fV,dZ,fW,fX,d0,fY,fZ,d1,f0,f1,d2,f2,f3,d3,f4,f5 int32
var cJ,G,aR,g,d4,cK,cL,d5,cM,cN,d6,cO,d7,cP,d8,cQ int32
var f6,bC,a0,f7,cl,f8,f9,ga,d9,gb,bD,a1,gc,cm,gd,ge int32
var gf,ea int32
var gg,gh,gi,gj,aX,aS,eb,ec,ed,ee,ef,eg,eh,gk,gl,gm int64
var gn int64
ei=m.G0
b=ei-288
m.G0=b
H=l0+40
ej= *_i32(a,uint32(l0+32))
bE=int32(uint32(ej)>>3)&63
cR=H+bE
if 56<=uint32(bE){cS=64-bE
if cS!=0{base.MemoryCopy(m,cR,int32(26752144),cS)
}else{}
ah=b+256
bF=0
for{cn= *_i32(a,uint32(H+bF))
cT=8
*_i32(a,uint32(b+bF))=int32(uint32((cn^base.I32_rotr(cn,int32(16)))&-16711936)>>(uint(cT)%32))^base.I32_rotr(cn,cT)
cU=bF+4
if cU!=64{bF=cU
continue
}
break
break
}
gg= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(ah)+24)=gg
gh= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(ah)+16)=gh
gi= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(ah)+8)=gi
gj= *_i64(a,uint32(l0))
*_i64(a,uint32(ah))=gj
a2=b+276
a3=b+280
a4=b+272
a5=b+284
a6=b+268
a7=b+260
a8=b+264
e= -192
for{ek= *_i32(a,uint32(a5))
el= *_i32(a,uint32(e)+uint32(_consts[250]))
c=b+e
cV=c+192
em= *_i32(a,uint32(cV))
aL= *_i32(a,uint32(a4))
h=26
i=21
j=7
bG= *_i32(a,uint32(a2))
co= *_i32(a,uint32(a3))
cW=ek+(el+(em+(base.I32_rotl(aL,h)^base.I32_rotl(aL,i)^base.I32_rotl(aL,j)))+(aL&(bG^co)^co))
en= *_i32(a,uint32(a6))
ai=cW+en
*_i32(a,uint32(a6))=ai
aj= *_i32(a,uint32(ah))
k=30
l=19
n=10
cp= *_i32(a,uint32(a8))
a9= *_i32(a,uint32(a7))
I=base.I32_rotl(aj,k)^base.I32_rotl(aj,l)^base.I32_rotl(aj,n)+cW+((cp|a9)&aj|cp&a9)
*_i32(a,uint32(a5))=I
eo= *_i32(a,uint32(e)+uint32(_consts[251]))
cX=c+196
ep= *_i32(a,uint32(cX))
cY=eo+(ep+(co+(bG^ai&(bG^aL))+(base.I32_rotl(ai,h)^base.I32_rotl(ai,i)^base.I32_rotl(ai,j))))
ak=cp+cY
*_i32(a,uint32(a8))=ak
J=I&(aj|a9)|aj&a9+cY+(base.I32_rotl(I,k)^base.I32_rotl(I,l)^base.I32_rotl(I,n))
*_i32(a,uint32(a3))=J
eq= *_i32(a,uint32(e)+uint32(_consts[252]))
cZ=c+200
er= *_i32(a,uint32(cZ))
c0=eq+(bG+er)+(aL^ak&(aL^ai))+(base.I32_rotl(ak,h)^base.I32_rotl(ak,i)^base.I32_rotl(ak,j))
al=a9+c0
*_i32(a,uint32(a7))=al
K=J&(I|aj)|I&aj+(base.I32_rotl(J,k)^base.I32_rotl(J,l)^base.I32_rotl(J,n))+c0
*_i32(a,uint32(a2))=K
es= *_i32(a,uint32(e)+uint32(_consts[253]))
c1=c+204
et= *_i32(a,uint32(c1))
c2=es+(aL+et)+(al&(ak^ai)^ai)+(base.I32_rotl(al,h)^base.I32_rotl(al,i)^base.I32_rotl(al,j))
am=aj+c2
*_i32(a,uint32(ah))=am
L=K&(I|J)|I&J+(base.I32_rotl(K,k)^base.I32_rotl(K,l)^base.I32_rotl(K,n))+c2
*_i32(a,uint32(a4))=L
eu= *_i32(a,uint32(e)+uint32(_consts[254]))
c3=c+208
ev= *_i32(a,uint32(c3))
c4=eu+(ev+ai)+(am&(ak^al)^ak)+(base.I32_rotl(am,h)^base.I32_rotl(am,i)^base.I32_rotl(am,j))
N=c4+(L&(K|J)|K&J+(base.I32_rotl(L,k)^base.I32_rotl(L,l)^base.I32_rotl(L,n)))
*_i32(a,uint32(a6))=N
an=I+c4
*_i32(a,uint32(a5))=an
ew= *_i32(a,uint32(e)+uint32(_consts[255]))
c5=c+212
ex= *_i32(a,uint32(c5))
c6=ew+(ex+ak)+(an&(am^al)^al)+(base.I32_rotl(an,h)^base.I32_rotl(an,i)^base.I32_rotl(an,j))
O=c6+(N&(K|L)|K&L+(base.I32_rotl(N,k)^base.I32_rotl(N,l)^base.I32_rotl(N,n)))
*_i32(a,uint32(a8))=O
ao=c6+J
*_i32(a,uint32(a3))=ao
ey= *_i32(a,uint32(e)+uint32(_consts[256]))
c7=c+216
ez= *_i32(a,uint32(c7))
c8=ey+(ez+al)+(ao&(am^an)^am)+(base.I32_rotl(ao,h)^base.I32_rotl(ao,i)^base.I32_rotl(ao,j))
P=c8+(O&(L|N)|L&N+(base.I32_rotl(O,k)^base.I32_rotl(O,l)^base.I32_rotl(O,n)))
*_i32(a,uint32(a7))=P
ap=K+c8
*_i32(a,uint32(a2))=ap
eA= *_i32(a,uint32(e)+uint32(_consts[257]))
c9=c+220
eB= *_i32(a,uint32(c9))
da=eA+(eB+am)+(ap&(ao^an)^an)+(base.I32_rotl(ap,h)^base.I32_rotl(ap,i)^base.I32_rotl(ap,j))
Q=da+(P&(O|N)|O&N+(base.I32_rotl(P,k)^base.I32_rotl(P,l)^base.I32_rotl(P,n)))
*_i32(a,uint32(ah))=Q
aq=L+da
*_i32(a,uint32(a4))=aq
eC= *_i32(a,uint32(e)+uint32(_consts[258]))
db=c+224
eD= *_i32(a,uint32(db))
dc=eC+(eD+an)+(aq&(ao^ap)^ao)+(base.I32_rotl(aq,h)^base.I32_rotl(aq,i)^base.I32_rotl(aq,j))
R=dc+(Q&(O|P)|O&P+(base.I32_rotl(Q,k)^base.I32_rotl(Q,l)^base.I32_rotl(Q,n)))
*_i32(a,uint32(a5))=R
ar=N+dc
*_i32(a,uint32(a6))=ar
eE= *_i32(a,uint32(e)+uint32(_consts[259]))
cq=c+228
eF= *_i32(a,uint32(cq))
dd=eE+(eF+ao)+(ar&(aq^ap)^ap)+(base.I32_rotl(ar,h)^base.I32_rotl(ar,i)^base.I32_rotl(ar,j))
S=dd+(R&(Q|P)|Q&P+(base.I32_rotl(R,k)^base.I32_rotl(R,l)^base.I32_rotl(R,n)))
*_i32(a,uint32(a3))=S
as=O+dd
*_i32(a,uint32(a8))=as
eG= *_i32(a,uint32(e)+uint32(_consts[260]))
cr=c+232
eH= *_i32(a,uint32(cr))
de=eG+(ap+eH)+(as&(aq^ar)^aq)+(base.I32_rotl(as,h)^base.I32_rotl(as,i)^base.I32_rotl(as,j))
T=de+(S&(Q|R)|Q&R+(base.I32_rotl(S,k)^base.I32_rotl(S,l)^base.I32_rotl(S,n)))
*_i32(a,uint32(a2))=T
at=P+de
*_i32(a,uint32(a7))=at
eI= *_i32(a,uint32(e)+uint32(_consts[261]))
cs=c+236
eJ= *_i32(a,uint32(cs))
df=eI+eJ+aq+(at&(as^ar)^ar)+(base.I32_rotl(at,h)^base.I32_rotl(at,i)^base.I32_rotl(at,j))
U=df+(T&(R|S)|R&S+(base.I32_rotl(T,k)^base.I32_rotl(T,l)^base.I32_rotl(T,n)))
*_i32(a,uint32(a4))=U
au=Q+df
*_i32(a,uint32(ah))=au
eK= *_i32(a,uint32(e)+uint32(_consts[262]))
ct=c+240
eL= *_i32(a,uint32(ct))
dg=eK+eL+ar+(au&(as^at)^as)+(base.I32_rotl(au,h)^base.I32_rotl(au,i)^base.I32_rotl(au,j))
av=dg+(U&(T|S)|T&S+(base.I32_rotl(U,k)^base.I32_rotl(U,l)^base.I32_rotl(U,n)))
*_i32(a,uint32(a6))=av
aM=R+dg
*_i32(a,uint32(a5))=aM
eM= *_i32(a,uint32(e)+uint32(_consts[263]))
cu=c+244
eN= *_i32(a,uint32(cu))
dh=eM+eN+as+(aM&(au^at)^at)+(base.I32_rotl(aM,h)^base.I32_rotl(aM,i)^base.I32_rotl(aM,j))
aT=dh+(av&(T|U)|T&U+(base.I32_rotl(av,k)^base.I32_rotl(av,l)^base.I32_rotl(av,n)))
*_i32(a,uint32(a8))=aT
aY=S+dh
*_i32(a,uint32(a3))=aY
eO= *_i32(a,uint32(e)+uint32(_consts[264]))
cv=c+248
eP= *_i32(a,uint32(cv))
di=eO+eP+at+(aY&(au^aM)^au)+(base.I32_rotl(aY,h)^base.I32_rotl(aY,i)^base.I32_rotl(aY,j))
ba=di+(aT&(av|U)|av&U+(base.I32_rotl(aT,k)^base.I32_rotl(aT,l)^base.I32_rotl(aT,n)))
*_i32(a,uint32(a7))=ba
bb=T+di
*_i32(a,uint32(a2))=bb
eQ= *_i32(a,uint32(e)+uint32(_consts[265]))
cw=c+252
eR= *_i32(a,uint32(cw))
dj=eQ+eR+au+(bb&(aM^aY)^aM)+(base.I32_rotl(bb,h)^base.I32_rotl(bb,i)^base.I32_rotl(bb,j))
dk=dj+(ba&(aT|av)|aT&av+(base.I32_rotl(ba,k)^base.I32_rotl(ba,l)^base.I32_rotl(ba,n)))
*_i32(a,uint32(ah))=dk
*_i32(a,uint32(a4))=U+dj
if e!=0{eS= *_i32(a,uint32(cV))
dl= *_i32(a,uint32(cq))
bH= *_i32(a,uint32(cv))
o=15
p=13
q=10
bI= *_i32(a,uint32(cX))
r=25
s=14
t=3
aN=eS+(dl+(base.I32_rotl(bH,o)^base.I32_rotl(bH,p)^int32(uint32(bH)>>(uint(q)%32))))+(base.I32_rotl(bI,r)^base.I32_rotl(bI,s)^int32(uint32(bI)>>(uint(t)%32)))
*_i32(a,uint32(c+256))=aN
bJ= *_i32(a,uint32(cr))
aU= *_i32(a,uint32(cw))
bK= *_i32(a,uint32(cZ))
bc=bI+bJ+(base.I32_rotl(aU,o)^base.I32_rotl(aU,p)^int32(uint32(aU)>>(uint(q)%32)))+(base.I32_rotl(bK,r)^base.I32_rotl(bK,s)^int32(uint32(bK)>>(uint(t)%32)))
*_i32(a,uint32(c+260))=bc
bL= *_i32(a,uint32(cs))
bM= *_i32(a,uint32(c1))
bd=bK+(bL+(base.I32_rotl(aN,o)^base.I32_rotl(aN,p)^int32(uint32(aN)>>(uint(q)%32))))+(base.I32_rotl(bM,r)^base.I32_rotl(bM,s)^int32(uint32(bM)>>(uint(t)%32)))
*_i32(a,uint32(c+264))=bd
bN= *_i32(a,uint32(ct))
bO= *_i32(a,uint32(c3))
be=bM+(bN+(base.I32_rotl(bc,o)^base.I32_rotl(bc,p)^int32(uint32(bc)>>(uint(q)%32))))+(base.I32_rotl(bO,r)^base.I32_rotl(bO,s)^int32(uint32(bO)>>(uint(t)%32)))
*_i32(a,uint32(c+268))=be
bP= *_i32(a,uint32(cu))
bQ= *_i32(a,uint32(c5))
bf=bO+(bP+(base.I32_rotl(bd,o)^base.I32_rotl(bd,p)^int32(uint32(bd)>>(uint(q)%32))))+(base.I32_rotl(bQ,r)^base.I32_rotl(bQ,s)^int32(uint32(bQ)>>(uint(t)%32)))
*_i32(a,uint32(c+272))=bf
bR= *_i32(a,uint32(cv))
bS= *_i32(a,uint32(c7))
bg=bQ+(bR+(base.I32_rotl(be,o)^base.I32_rotl(be,p)^int32(uint32(be)>>(uint(q)%32))))+(base.I32_rotl(bS,r)^base.I32_rotl(bS,s)^int32(uint32(bS)>>(uint(t)%32)))
*_i32(a,uint32(c+276))=bg
bT= *_i32(a,uint32(c9))
bU= *_i32(a,uint32(db))
bh=bT+aN+(base.I32_rotl(bg,o)^base.I32_rotl(bg,p)^int32(uint32(bg)>>(uint(q)%32)))+(base.I32_rotl(bU,r)^base.I32_rotl(bU,s)^int32(uint32(bU)>>(uint(t)%32)))
*_i32(a,uint32(c+284))=bh
bi=bS+(aU+(base.I32_rotl(bf,o)^base.I32_rotl(bf,p)^int32(uint32(bf)>>(uint(q)%32))))+(base.I32_rotl(bT,r)^base.I32_rotl(bT,s)^int32(uint32(bT)>>(uint(t)%32)))
*_i32(a,uint32(c+280))=bi
bV=dl+(base.I32_rotl(bJ,r)^base.I32_rotl(bJ,s)^int32(uint32(bJ)>>(uint(t)%32)))+bd+(base.I32_rotl(bh,o)^base.I32_rotl(bh,p)^int32(uint32(bh)>>(uint(q)%32)))
*_i32(a,uint32(c+292))=bV
cx= *_i32(a,uint32(cq))
bj=bc+bU+(base.I32_rotl(bi,o)^base.I32_rotl(bi,p)^int32(uint32(bi)>>(uint(q)%32)))+(base.I32_rotl(cx,r)^base.I32_rotl(cx,s)^int32(uint32(cx)>>(uint(t)%32)))
*_i32(a,uint32(c+288))=bj
eT= *_i32(a,uint32(cs))
bW=eT+(bf+(base.I32_rotl(bN,r)^base.I32_rotl(bN,s)^int32(uint32(bN)>>(uint(t)%32))))+(base.I32_rotl(bV,o)^base.I32_rotl(bV,p)^int32(uint32(bV)>>(uint(q)%32)))
*_i32(a,uint32(c+300))=bW
eU= *_i32(a,uint32(cr))
bX=eU+(be+(base.I32_rotl(bL,r)^base.I32_rotl(bL,s)^int32(uint32(bL)>>(uint(t)%32))))+(base.I32_rotl(bj,o)^base.I32_rotl(bj,p)^int32(uint32(bj)>>(uint(q)%32)))
*_i32(a,uint32(c+296))=bX
eV= *_i32(a,uint32(ct))
bY=eV+(bg+(base.I32_rotl(bP,r)^base.I32_rotl(bP,s)^int32(uint32(bP)>>(uint(t)%32))))+(base.I32_rotl(bX,o)^base.I32_rotl(bX,p)^int32(uint32(bX)>>(uint(q)%32)))
*_i32(a,uint32(c+304))=bY
eW= *_i32(a,uint32(cu))
bZ=eW+(bi+(base.I32_rotl(bR,r)^base.I32_rotl(bR,s)^int32(uint32(bR)>>(uint(t)%32))))+(base.I32_rotl(bW,o)^base.I32_rotl(bW,p)^int32(uint32(bW)>>(uint(q)%32)))
*_i32(a,uint32(c+308))=bZ
*_i32(a,uint32(c+312))=bH+(base.I32_rotl(aU,r)^base.I32_rotl(aU,s)^int32(uint32(aU)>>(uint(t)%32)))+bh+(base.I32_rotl(bY,o)^base.I32_rotl(bY,p)^int32(uint32(bY)>>(uint(q)%32)))
eX= *_i32(a,uint32(cw))
*_i32(a,uint32(c+316))=eX+(bj+(base.I32_rotl(aN,r)^base.I32_rotl(aN,s)^int32(uint32(aN)>>(uint(t)%32))))+(base.I32_rotl(bZ,o)^base.I32_rotl(bZ,p)^int32(uint32(bZ)>>(uint(q)%32)))
e=e- -64
continue
}
break
break
}
eY= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=eY+dk
dm=l0+4
eZ= *_i32(a,uint32(dm))
e0= *_i32(a,uint32(b+260))
*_i32(a,uint32(dm))=eZ+e0
dn=l0+8
e1= *_i32(a,uint32(dn))
e2= *_i32(a,uint32(b+264))
*_i32(a,uint32(dn))=e1+e2
do=l0+12
e3= *_i32(a,uint32(do))
e4= *_i32(a,uint32(b+268))
*_i32(a,uint32(do))=e3+e4
dp=l0+16
e5= *_i32(a,uint32(dp))
e6= *_i32(a,uint32(b+272))
*_i32(a,uint32(dp))=e5+e6
dq=l0+20
e7= *_i32(a,uint32(dq))
e8= *_i32(a,uint32(b+276))
*_i32(a,uint32(dq))=e7+e8
dr=l0+24
e9= *_i32(a,uint32(dr))
fa= *_i32(a,uint32(b+280))
*_i32(a,uint32(dr))=e9+fa
ds=l0+28
fb= *_i32(a,uint32(ds))
fc= *_i32(a,uint32(b+284))
*_i32(a,uint32(ds))=fb+fc
aX=0
*_i64(a,uint32(H)+48)=aX
*_i64(a,uint32(H)+40)=aX
*_i64(a,uint32(H)+32)=aX
*_i64(a,uint32(H)+24)=aX
*_i64(a,uint32(H)+16)=aX
*_i64(a,uint32(H)+8)=aX
*_i64(a,uint32(H))=aX
}else{dt=56-bE
if dt==0{}else{base.MemoryCopy(m,cR,int32(26752144),dt)
}
}
aS= *_i64(a,uint32(l0+32))
eb=56
ec=65280
ed=40
ee=16711680
ef=24
eg=4278190080
eh=8
*_i64(a,uint32(l0+96))=aS<<(uint(eb)%64)|aS&ec<<(uint(ed)%64)|(aS&ee<<(uint(ef)%64)|aS&eg<<(uint(eh)%64))|(int64(uint64(aS)>>(uint(eh)%64))&eg|int64(uint64(aS)>>(uint(ef)%64))&ee|(int64(uint64(aS)>>(uint(ed)%64))&ec|int64(uint64(aS)>>(uint(eb)%64))))
aw=b+256
b0=0
for{cy= *_i32(a,uint32(H+b0))
du=8
*_i32(a,uint32(b+b0))=int32(uint32((cy^base.I32_rotr(cy,int32(16)))&-16711936)>>(uint(du)%32))^base.I32_rotr(cy,du)
dv=b0+4
if dv!=64{b0=dv
continue
}
break
break
}
gk= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(aw)+24)=gk
gl= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(aw)+16)=gl
gm= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(aw)+8)=gm
gn= *_i64(a,uint32(l0))
*_i64(a,uint32(aw))=gn
bk=b+276
bl=b+280
bm=b+272
bn=b+284
bo=b+268
bp=b+260
bq=b+264
f= -192
for{fd= *_i32(a,uint32(bn))
fe= *_i32(a,uint32(f)+uint32(_consts[250]))
d=b+f
dw=d+192
ff= *_i32(a,uint32(dw))
aO= *_i32(a,uint32(bm))
u=26
v=21
w=7
b1= *_i32(a,uint32(bk))
cz= *_i32(a,uint32(bl))
dx=fd+(fe+(ff+(base.I32_rotl(aO,u)^base.I32_rotl(aO,v)^base.I32_rotl(aO,w)))+(aO&(b1^cz)^cz))
fg= *_i32(a,uint32(bo))
ax=dx+fg
*_i32(a,uint32(bo))=ax
ay= *_i32(a,uint32(aw))
x=30
y=19
z=10
cA= *_i32(a,uint32(bq))
br= *_i32(a,uint32(bp))
V=base.I32_rotl(ay,x)^base.I32_rotl(ay,y)^base.I32_rotl(ay,z)+dx+((cA|br)&ay|cA&br)
*_i32(a,uint32(bn))=V
fh= *_i32(a,uint32(f)+uint32(_consts[251]))
dy=d+196
fi= *_i32(a,uint32(dy))
dz=fh+(fi+(cz+(b1^ax&(b1^aO))+(base.I32_rotl(ax,u)^base.I32_rotl(ax,v)^base.I32_rotl(ax,w))))
az=cA+dz
*_i32(a,uint32(bq))=az
W=V&(ay|br)|ay&br+dz+(base.I32_rotl(V,x)^base.I32_rotl(V,y)^base.I32_rotl(V,z))
*_i32(a,uint32(bl))=W
fj= *_i32(a,uint32(f)+uint32(_consts[252]))
dA=d+200
fk= *_i32(a,uint32(dA))
dB=fj+(b1+fk)+(aO^az&(aO^ax))+(base.I32_rotl(az,u)^base.I32_rotl(az,v)^base.I32_rotl(az,w))
aA=br+dB
*_i32(a,uint32(bp))=aA
X=W&(V|ay)|V&ay+(base.I32_rotl(W,x)^base.I32_rotl(W,y)^base.I32_rotl(W,z))+dB
*_i32(a,uint32(bk))=X
fl= *_i32(a,uint32(f)+uint32(_consts[253]))
dC=d+204
fm= *_i32(a,uint32(dC))
dD=fl+(aO+fm)+(aA&(az^ax)^ax)+(base.I32_rotl(aA,u)^base.I32_rotl(aA,v)^base.I32_rotl(aA,w))
aB=ay+dD
*_i32(a,uint32(aw))=aB
Y=X&(V|W)|V&W+(base.I32_rotl(X,x)^base.I32_rotl(X,y)^base.I32_rotl(X,z))+dD
*_i32(a,uint32(bm))=Y
fn= *_i32(a,uint32(f)+uint32(_consts[254]))
dE=d+208
fo= *_i32(a,uint32(dE))
dF=fn+(fo+ax)+(aB&(az^aA)^az)+(base.I32_rotl(aB,u)^base.I32_rotl(aB,v)^base.I32_rotl(aB,w))
Z=dF+(Y&(X|W)|X&W+(base.I32_rotl(Y,x)^base.I32_rotl(Y,y)^base.I32_rotl(Y,z)))
*_i32(a,uint32(bo))=Z
aC=V+dF
*_i32(a,uint32(bn))=aC
fp= *_i32(a,uint32(f)+uint32(_consts[255]))
dG=d+212
fq= *_i32(a,uint32(dG))
dH=fp+(fq+az)+(aC&(aB^aA)^aA)+(base.I32_rotl(aC,u)^base.I32_rotl(aC,v)^base.I32_rotl(aC,w))
aa=dH+(Z&(X|Y)|X&Y+(base.I32_rotl(Z,x)^base.I32_rotl(Z,y)^base.I32_rotl(Z,z)))
*_i32(a,uint32(bq))=aa
aD=dH+W
*_i32(a,uint32(bl))=aD
fr= *_i32(a,uint32(f)+uint32(_consts[256]))
dI=d+216
fs= *_i32(a,uint32(dI))
dJ=fr+(fs+aA)+(aD&(aB^aC)^aB)+(base.I32_rotl(aD,u)^base.I32_rotl(aD,v)^base.I32_rotl(aD,w))
ab=dJ+(aa&(Y|Z)|Y&Z+(base.I32_rotl(aa,x)^base.I32_rotl(aa,y)^base.I32_rotl(aa,z)))
*_i32(a,uint32(bp))=ab
aE=X+dJ
*_i32(a,uint32(bk))=aE
ft= *_i32(a,uint32(f)+uint32(_consts[257]))
dK=d+220
fu= *_i32(a,uint32(dK))
dL=ft+(fu+aB)+(aE&(aD^aC)^aC)+(base.I32_rotl(aE,u)^base.I32_rotl(aE,v)^base.I32_rotl(aE,w))
ac=dL+(ab&(aa|Z)|aa&Z+(base.I32_rotl(ab,x)^base.I32_rotl(ab,y)^base.I32_rotl(ab,z)))
*_i32(a,uint32(aw))=ac
aF=Y+dL
*_i32(a,uint32(bm))=aF
fv= *_i32(a,uint32(f)+uint32(_consts[258]))
dM=d+224
fw= *_i32(a,uint32(dM))
dN=fv+(fw+aC)+(aF&(aD^aE)^aD)+(base.I32_rotl(aF,u)^base.I32_rotl(aF,v)^base.I32_rotl(aF,w))
ad=dN+(ac&(aa|ab)|aa&ab+(base.I32_rotl(ac,x)^base.I32_rotl(ac,y)^base.I32_rotl(ac,z)))
*_i32(a,uint32(bn))=ad
aG=Z+dN
*_i32(a,uint32(bo))=aG
fx= *_i32(a,uint32(f)+uint32(_consts[259]))
cB=d+228
fy= *_i32(a,uint32(cB))
dO=fx+(fy+aD)+(aG&(aF^aE)^aE)+(base.I32_rotl(aG,u)^base.I32_rotl(aG,v)^base.I32_rotl(aG,w))
ae=dO+(ad&(ac|ab)|ac&ab+(base.I32_rotl(ad,x)^base.I32_rotl(ad,y)^base.I32_rotl(ad,z)))
*_i32(a,uint32(bl))=ae
aH=aa+dO
*_i32(a,uint32(bq))=aH
fz= *_i32(a,uint32(f)+uint32(_consts[260]))
cC=d+232
fA= *_i32(a,uint32(cC))
dP=fz+(aE+fA)+(aH&(aF^aG)^aF)+(base.I32_rotl(aH,u)^base.I32_rotl(aH,v)^base.I32_rotl(aH,w))
af=dP+(ae&(ac|ad)|ac&ad+(base.I32_rotl(ae,x)^base.I32_rotl(ae,y)^base.I32_rotl(ae,z)))
*_i32(a,uint32(bk))=af
aI=ab+dP
*_i32(a,uint32(bp))=aI
fB= *_i32(a,uint32(f)+uint32(_consts[261]))
cD=d+236
fC= *_i32(a,uint32(cD))
dQ=fB+fC+aF+(aI&(aH^aG)^aG)+(base.I32_rotl(aI,u)^base.I32_rotl(aI,v)^base.I32_rotl(aI,w))
ag=dQ+(af&(ad|ae)|ad&ae+(base.I32_rotl(af,x)^base.I32_rotl(af,y)^base.I32_rotl(af,z)))
*_i32(a,uint32(bm))=ag
aJ=ac+dQ
*_i32(a,uint32(aw))=aJ
fD= *_i32(a,uint32(f)+uint32(_consts[262]))
cE=d+240
fE= *_i32(a,uint32(cE))
dR=fD+fE+aG+(aJ&(aH^aI)^aH)+(base.I32_rotl(aJ,u)^base.I32_rotl(aJ,v)^base.I32_rotl(aJ,w))
aK=dR+(ag&(af|ae)|af&ae+(base.I32_rotl(ag,x)^base.I32_rotl(ag,y)^base.I32_rotl(ag,z)))
*_i32(a,uint32(bo))=aK
aP=ad+dR
*_i32(a,uint32(bn))=aP
fF= *_i32(a,uint32(f)+uint32(_consts[263]))
cF=d+244
fG= *_i32(a,uint32(cF))
dS=fF+fG+aH+(aP&(aJ^aI)^aI)+(base.I32_rotl(aP,u)^base.I32_rotl(aP,v)^base.I32_rotl(aP,w))
aV=dS+(aK&(af|ag)|af&ag+(base.I32_rotl(aK,x)^base.I32_rotl(aK,y)^base.I32_rotl(aK,z)))
*_i32(a,uint32(bq))=aV
aZ=ae+dS
*_i32(a,uint32(bl))=aZ
fH= *_i32(a,uint32(f)+uint32(_consts[264]))
cG=d+248
fI= *_i32(a,uint32(cG))
dT=fH+fI+aI+(aZ&(aJ^aP)^aJ)+(base.I32_rotl(aZ,u)^base.I32_rotl(aZ,v)^base.I32_rotl(aZ,w))
bs=dT+(aV&(aK|ag)|aK&ag+(base.I32_rotl(aV,x)^base.I32_rotl(aV,y)^base.I32_rotl(aV,z)))
*_i32(a,uint32(bp))=bs
bt=af+dT
*_i32(a,uint32(bk))=bt
fJ= *_i32(a,uint32(f)+uint32(_consts[265]))
cH=d+252
fK= *_i32(a,uint32(cH))
dU=fJ+fK+aJ+(bt&(aP^aZ)^aP)+(base.I32_rotl(bt,u)^base.I32_rotl(bt,v)^base.I32_rotl(bt,w))
dV=dU+(bs&(aV|aK)|aV&aK+(base.I32_rotl(bs,x)^base.I32_rotl(bs,y)^base.I32_rotl(bs,z)))
*_i32(a,uint32(aw))=dV
*_i32(a,uint32(bm))=ag+dU
if f!=0{fL= *_i32(a,uint32(dw))
dW= *_i32(a,uint32(cB))
b2= *_i32(a,uint32(cG))
A=15
B=13
C=10
b3= *_i32(a,uint32(dy))
D=25
E=14
F=3
aQ=fL+(dW+(base.I32_rotl(b2,A)^base.I32_rotl(b2,B)^int32(uint32(b2)>>(uint(C)%32))))+(base.I32_rotl(b3,D)^base.I32_rotl(b3,E)^int32(uint32(b3)>>(uint(F)%32)))
*_i32(a,uint32(d+256))=aQ
b4= *_i32(a,uint32(cC))
aW= *_i32(a,uint32(cH))
b5= *_i32(a,uint32(dA))
bu=b3+b4+(base.I32_rotl(aW,A)^base.I32_rotl(aW,B)^int32(uint32(aW)>>(uint(C)%32)))+(base.I32_rotl(b5,D)^base.I32_rotl(b5,E)^int32(uint32(b5)>>(uint(F)%32)))
*_i32(a,uint32(d+260))=bu
b6= *_i32(a,uint32(cD))
b7= *_i32(a,uint32(dC))
bv=b5+(b6+(base.I32_rotl(aQ,A)^base.I32_rotl(aQ,B)^int32(uint32(aQ)>>(uint(C)%32))))+(base.I32_rotl(b7,D)^base.I32_rotl(b7,E)^int32(uint32(b7)>>(uint(F)%32)))
*_i32(a,uint32(d+264))=bv
b8= *_i32(a,uint32(cE))
b9= *_i32(a,uint32(dE))
bw=b7+(b8+(base.I32_rotl(bu,A)^base.I32_rotl(bu,B)^int32(uint32(bu)>>(uint(C)%32))))+(base.I32_rotl(b9,D)^base.I32_rotl(b9,E)^int32(uint32(b9)>>(uint(F)%32)))
*_i32(a,uint32(d+268))=bw
ca= *_i32(a,uint32(cF))
cb= *_i32(a,uint32(dG))
bx=b9+(ca+(base.I32_rotl(bv,A)^base.I32_rotl(bv,B)^int32(uint32(bv)>>(uint(C)%32))))+(base.I32_rotl(cb,D)^base.I32_rotl(cb,E)^int32(uint32(cb)>>(uint(F)%32)))
*_i32(a,uint32(d+272))=bx
cc= *_i32(a,uint32(cG))
cd= *_i32(a,uint32(dI))
by=cb+(cc+(base.I32_rotl(bw,A)^base.I32_rotl(bw,B)^int32(uint32(bw)>>(uint(C)%32))))+(base.I32_rotl(cd,D)^base.I32_rotl(cd,E)^int32(uint32(cd)>>(uint(F)%32)))
*_i32(a,uint32(d+276))=by
ce= *_i32(a,uint32(dK))
cf= *_i32(a,uint32(dM))
bz=ce+aQ+(base.I32_rotl(by,A)^base.I32_rotl(by,B)^int32(uint32(by)>>(uint(C)%32)))+(base.I32_rotl(cf,D)^base.I32_rotl(cf,E)^int32(uint32(cf)>>(uint(F)%32)))
*_i32(a,uint32(d+284))=bz
bA=cd+(aW+(base.I32_rotl(bx,A)^base.I32_rotl(bx,B)^int32(uint32(bx)>>(uint(C)%32))))+(base.I32_rotl(ce,D)^base.I32_rotl(ce,E)^int32(uint32(ce)>>(uint(F)%32)))
*_i32(a,uint32(d+280))=bA
cg=dW+(base.I32_rotl(b4,D)^base.I32_rotl(b4,E)^int32(uint32(b4)>>(uint(F)%32)))+bv+(base.I32_rotl(bz,A)^base.I32_rotl(bz,B)^int32(uint32(bz)>>(uint(C)%32)))
*_i32(a,uint32(d+292))=cg
cI= *_i32(a,uint32(cB))
bB=bu+cf+(base.I32_rotl(bA,A)^base.I32_rotl(bA,B)^int32(uint32(bA)>>(uint(C)%32)))+(base.I32_rotl(cI,D)^base.I32_rotl(cI,E)^int32(uint32(cI)>>(uint(F)%32)))
*_i32(a,uint32(d+288))=bB
fM= *_i32(a,uint32(cD))
ch=fM+(bx+(base.I32_rotl(b8,D)^base.I32_rotl(b8,E)^int32(uint32(b8)>>(uint(F)%32))))+(base.I32_rotl(cg,A)^base.I32_rotl(cg,B)^int32(uint32(cg)>>(uint(C)%32)))
*_i32(a,uint32(d+300))=ch
fN= *_i32(a,uint32(cC))
ci=fN+(bw+(base.I32_rotl(b6,D)^base.I32_rotl(b6,E)^int32(uint32(b6)>>(uint(F)%32))))+(base.I32_rotl(bB,A)^base.I32_rotl(bB,B)^int32(uint32(bB)>>(uint(C)%32)))
*_i32(a,uint32(d+296))=ci
fO= *_i32(a,uint32(cE))
cj=fO+(by+(base.I32_rotl(ca,D)^base.I32_rotl(ca,E)^int32(uint32(ca)>>(uint(F)%32))))+(base.I32_rotl(ci,A)^base.I32_rotl(ci,B)^int32(uint32(ci)>>(uint(C)%32)))
*_i32(a,uint32(d+304))=cj
fP= *_i32(a,uint32(cF))
ck=fP+(bA+(base.I32_rotl(cc,D)^base.I32_rotl(cc,E)^int32(uint32(cc)>>(uint(F)%32))))+(base.I32_rotl(ch,A)^base.I32_rotl(ch,B)^int32(uint32(ch)>>(uint(C)%32)))
*_i32(a,uint32(d+308))=ck
*_i32(a,uint32(d+312))=b2+(base.I32_rotl(aW,D)^base.I32_rotl(aW,E)^int32(uint32(aW)>>(uint(F)%32)))+bz+(base.I32_rotl(cj,A)^base.I32_rotl(cj,B)^int32(uint32(cj)>>(uint(C)%32)))
fQ= *_i32(a,uint32(cH))
*_i32(a,uint32(d+316))=fQ+(bB+(base.I32_rotl(aQ,D)^base.I32_rotl(aQ,E)^int32(uint32(aQ)>>(uint(F)%32))))+(base.I32_rotl(ck,A)^base.I32_rotl(ck,B)^int32(uint32(ck)>>(uint(C)%32)))
f=f- -64
continue
}
break
break
}
fR= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fR+dV
dX=l0+4
fS= *_i32(a,uint32(dX))
fT= *_i32(a,uint32(b+260))
*_i32(a,uint32(dX))=fS+fT
dY=l0+8
fU= *_i32(a,uint32(dY))
fV= *_i32(a,uint32(b+264))
*_i32(a,uint32(dY))=fU+fV
dZ=l0+12
fW= *_i32(a,uint32(dZ))
fX= *_i32(a,uint32(b+268))
*_i32(a,uint32(dZ))=fW+fX
d0=l0+16
fY= *_i32(a,uint32(d0))
fZ= *_i32(a,uint32(b+272))
*_i32(a,uint32(d0))=fY+fZ
d1=l0+20
f0= *_i32(a,uint32(d1))
f1= *_i32(a,uint32(b+276))
*_i32(a,uint32(d1))=f0+f1
d2=l0+24
f2= *_i32(a,uint32(d2))
f3= *_i32(a,uint32(b+280))
*_i32(a,uint32(d2))=f2+f3
d3=l0+28
f4= *_i32(a,uint32(d3))
f5= *_i32(a,uint32(b+284))
*_i32(a,uint32(d3))=f4+f5
cJ= *_i32(a,uint32(l0))
G=16
aR= -16711936
g=8
*_i32(a,uint32(l1))=int32(uint32((cJ^base.I32_rotr(cJ,G))&aR)>>(uint(g)%32))^base.I32_rotr(cJ,g)
d4=4
cK= *_i32(a,uint32(l0+d4))
*_i32(a,uint32(l1+d4))=int32(uint32((cK^base.I32_rotr(cK,G))&aR)>>(uint(g)%32))^base.I32_rotr(cK,g)
cL= *_i32(a,uint32(l0+g))
*_i32(a,uint32(l1+g))=int32(uint32((cL^base.I32_rotr(cL,G))&aR)>>(uint(g)%32))^base.I32_rotr(cL,g)
d5=12
cM= *_i32(a,uint32(l0+d5))
*_i32(a,uint32(l1+d5))=int32(uint32((cM^base.I32_rotr(cM,G))&aR)>>(uint(g)%32))^base.I32_rotr(cM,g)
cN= *_i32(a,uint32(l0+G))
*_i32(a,uint32(l1+G))=int32(uint32((cN^base.I32_rotr(cN,G))&aR)>>(uint(g)%32))^base.I32_rotr(cN,g)
d6=20
cO= *_i32(a,uint32(l0+d6))
*_i32(a,uint32(l1+d6))=int32(uint32((cO^base.I32_rotr(cO,G))&aR)>>(uint(g)%32))^base.I32_rotr(cO,g)
d7=24
cP= *_i32(a,uint32(l0+d7))
*_i32(a,uint32(l1+d7))=int32(uint32((cP^base.I32_rotr(cP,G))&aR)>>(uint(g)%32))^base.I32_rotr(cP,g)
d8=28
cQ= *_i32(a,uint32(l0+d8))
*_i32(a,uint32(l1+d8))=int32(uint32((cQ^base.I32_rotr(cQ,G))&aR)>>(uint(g)%32))^base.I32_rotr(cQ,g)
f6=m.G0
bC=f6-G
*_i32(a,uint32(bC)+12)=b
a0=0
for{f7= *_i32(a,uint32(bC)+12)
cl=0
*_u8(a,uint32(f7+a0))=uint8(cl)
f8= *_i32(a,uint32(bC)+12)
*_u8(a,uint32(f8+a0+1))=uint8(cl)
f9= *_i32(a,uint32(bC)+12)
*_u8(a,uint32(f9+a0+2))=uint8(cl)
ga= *_i32(a,uint32(bC)+12)
*_u8(a,uint32(ga+a0+3))=uint8(cl)
d9=a0+4
if 288!=d9{a0=d9
continue
}
break
break
}
gb=m.G0
bD=gb-16
*_i32(a,uint32(bD)+12)=l0
a1=0
for{gc= *_i32(a,uint32(bD)+12)
cm=0
*_u8(a,uint32(gc+a1))=uint8(cm)
gd= *_i32(a,uint32(bD)+12)
*_u8(a,uint32(gd+a1+1))=uint8(cm)
ge= *_i32(a,uint32(bD)+12)
*_u8(a,uint32(ge+a1+2))=uint8(cm)
gf= *_i32(a,uint32(bD)+12)
*_u8(a,uint32(gf+a1+3))=uint8(cm)
ea=a1+4
if 104!=ea{a1=ea
continue
}
break
break
}
m.G0=b+288
return
}
func Fn37279(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,as,at,au,av,l,aw,G,ax,H,I,c,ay,az,J,aA int32
var aB,aC,b,aD,q,e,aE,r,s,aF,aG,aH,t,d,aI,g int32
var K,L,N,O,P,Q,u,R,S,v,T,U,w,V,W,X int32
var Y,x,y,z,A,Z,aa,B,ab,ac,ad,f,ae,C,af,aJ int32
var aK,aL,aM,aN,aO,ag,D,E,ah,aP,h,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,ai,aj,ak,n,F,al,aZ,i,a0,am,a1,an int32
var a2,a3,ao,a4,a5,a6,a7,a8,j,ap,a9,aq,ba,bb,bc,bd int32
var ar,be,k,bf,p,bg,bh,bi int32
o=0
as=m.G0
at=m.G4
if as-at<65536{goto k
}
au=m.G0
m.G0=au-32
if l1!=1{goto l
}
l= *_i32(a,uint32(l0)+16)
if l!=0{goto m
}
H=o
I=o
n:c=Fn16153(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+8)
if az!=0{goto e
}
J=0
if c==J{k=J
goto c
}
aA= *_i32(a,uint32(c))
if aA==0{k=c
goto c
}
aB= *_i32(a,uint32(c)+8)
if aB==0{k=c
goto c
}
aC= *(*int32)(unsafe.Add(a,_consts[266]))
b=m.T0[aC].(func(*base.Module,int32)int32)(m,12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
q= *_i32(a,uint32(c))
e=Fn15163(m,q)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<q{goto o
}
p:Fn15165(m,e,10348)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k=b
c:if c!=k{goto q
}
r:p=Fn16165(m,k)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if p!=0{goto s
}
t:Fn16145(m,l0,p)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
e:bi=m.G0
m.G0=bi+32
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn16139(m,l0,12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if l0==0{goto e
}
*_i32(a,uint32(l0)+8)=12
goto e
a:return
m:aw= *_i32(a,uint32(l)+28)
G=0
*_i32(a,uint32(l)+28)=G
ax= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=G
H=aw
I=ax
goto n
h:k=0
goto c
o:r=o
s=o
u:aF= *_i32(a,uint32(c))
if s<aF{goto v
}
t=0
w:d=Fn15408(m,t)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=0
if e==g{h=g
goto b
}
if d==0{h=g
goto b
}
K= *_i32(a,uint32(e)+4)
if K==0{h=g
goto b
}
L= *_i32(a,uint32(e)+16)
N=base.I32_rotl(L,int32(15))
O=L^15104
P=int32(*_u8(a,uint32(d)))
if P!=0{goto x
}
w=O
V=N
y:W= *_i32(a,uint32(e))
X=w*81
Y=7
x=5
y=base.I32_rotl(X+base.I32_rotl(V+w*9,Y)*x,Y)*x
z=y^X+base.I32_rotl(y,int32(14))
A=z^y+base.I32_rotl(z,int32(26))
Z=A^z+base.I32_rotl(A,x)
aa=Z^A+base.I32_rotl(Z,int32(24))
B=K-1
ab=aa&B
ac=W+ab*20
ad= *_i32(a,uint32(ac))
if ad==0{h=g
goto b
}
f=ac
ae=ad
C=0
z:if ae!=aa|-2147483648{goto f
}
af= *_i32(a,uint32(f)+4)
aJ= *_i32(a,uint32(e)+12)
if aJ==0{goto g
}
if d!=af{goto g
}
aK= *_i32(a,uint32(f)+8)
if aK!=0{goto g
}
aL= *_i32(a,uint32(f)+12)
if aL==0{goto i
}
g:aM=Fn37990(m,af,d)
a=m.M
if aM!=0{goto f
}
aN= *_i32(a,uint32(f)+8)
if aN!=0{goto f
}
aO= *_i32(a,uint32(f)+12)
if aO==0{goto i
}
f:ag=C+(ab+1)
if ag&B!=0{goto A
}
D=W
B:E= *_i32(a,uint32(D))
if E==0{h=g
goto b
}
ah=C+1
if uint32(ah)<=uint32((ag-E)&B){f=D
ae=E
C=ah
goto z
}
h=g
b:if h==0{goto C
}
aU= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aU].(func(*base.Module,int32))(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
D:ar=s+1
if q!=ar{r=r+4
s=ar
goto u
}
goto p
v:aG= *_i32(a,uint32(c)+8)
aH= *_i32(a,uint32(aG+r))
t=aH
goto w
j:Fn15165(m,e,10348)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ai= *_i32(a,uint32(b)+8)
if ai!=0{goto E
}
F:bc= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bc].(func(*base.Module,int32))(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto h
G:aW=Fn16161(m,b,t)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<=aW{goto D
}
goto j
x:Q=P
u=d+1
R=O
S=N
H:v=(R+Q&255)*9
T=base.I32_rotl(v+S,int32(7))*5
U=int32(*_u8(a,uint32(u)))
if U!=0{Q=U
u=u+1
R=v
S=T
goto H
}
w=v
V=T
goto y
I:aP= *_i32(a,uint32(f)+16)
h=aP
goto b
i:goto I
A:D=f+20
goto B
C:aQ=Fn15172(m,e,d,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if 0<=aQ{goto G
}
aS= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aS].(func(*base.Module,int32))(m,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto j
E:aj= *_i32(a,uint32(b))
if 0<aj{goto J
}
aq=ai
K:ba= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[ba].(func(*base.Module,int32))(m,aq)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto F
J:ak=0
n=aj
F=ak
al=ak
L:aZ= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(aZ+F))
if i==0{j=n
goto d
}
a0= *_i32(a,uint32(i)+4)
if a0!=18{j=n
goto d
}
am= *_i32(a,uint32(i))
if am==0{j=n
goto d
}
a1= *_i32(a,uint32(am)+4)
if a1==18{j=n
goto d
}
an= *_i32(a,uint32(i)+8)
if an!=0{goto M
}
N:ao= *_i32(a,uint32(i)+12)
if ao!=0{goto O
}
P:a6= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a6].(func(*base.Module,int32))(m,i)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(b))
j=a8
d:ap=al+1
if ap<j{n=j
F=F+4
al=ap
goto L
}
a9= *_i32(a,uint32(b)+8)
aq=a9
goto K
M:a2= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a2].(func(*base.Module,int32))(m,an)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto N
O:a4= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a4].(func(*base.Module,int32))(m,ao)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto P
q:Fn16157(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto r
s: *_i32(a,uint32(p)+8)=I
*_i32(a,uint32(p)+28)=H
goto t
}
func Fn37326(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,W,X,Y,t,d,Z,aa,ab,u,ac,e,ad,ae,f,v int32
var w,b,x,y,af,j,z,A,ag,k,B,g,ah,ai,C,l int32
var aj,n,D,E,ak,o,al,am,an,F,ao,c,G,h,H,I int32
var ap,J,K,L,N,O,P,Q,R,p,i,aq,ar,S,as,at int32
var au,q,av,aw,ax,ay,az,aA int32
var T,U,r,s float64
V=m.G0
W=m.G4
if V-W<65536{goto i
}
X=m.G0
m.G0=X-32
if 2<=uint32(l1){goto j
}
t=1
if l1==t{goto k
}
l:u=Fn37335(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if u!=0{goto m
}
s=math.Float64frombits(uint64(0x7ff8000000000000))
e:ax=Fn16173(m,s)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn16145(m,l0,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:aA=m.G0
m.G0=aA+32
return
i:base.Wasm_trap_unreachable()
for{}
j:Fn16139(m,l0,12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:av= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[av].(func(*base.Module,int32))(m,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
s=r
goto e
n:at= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[at].(func(*base.Module,int32))(m,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
q=d
r=T
goto c
f:b= *_i32(a,uint32(f)+4)
x=b&3
if x==0{goto o
}
p:j=26754208
g:z= *_i32(a,uint32(f)+8)
A=4
ag= *_i32(a,uint32(j+z&15<<2-A))
k=int32(uint32(z)>>(uint(A)%32))&31+ag
if b<=0{goto q
}
E=7
ak=base.I32_rem_u_s(b,E)
o=b-1
al=base.I32_div_u_s(o,int32(100))
am=base.I32_div_u_s(o,int32(400))
an=base.I32_rem_s(ak+(al^-1)+int32(uint32(o)>>2)+am+k,E)
F=an
r:ao=base.I32_rem_u_s((F+6)&255,int32(7))
c=k-ao+3
if c<=0{goto s
}
if x==0{goto t
}
if uint32(c)<=365{i=c
goto d
}
p= -365
h:i=p+c
d:aq= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aq].(func(*base.Module,int32))(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
S=1
as=base.I32_div_s(i-S,int32(7))
U=base.F64_convert_i32_s(as+S)
if w!=0{s=U
goto e
}
q=v
r=U
goto c
u:T=math.Float64frombits(uint64(0x7ff8000000000000))
e=Fn37328(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if e==0{q=d
r=T
goto c
}
ae= *_i32(a,uint32(e))
if ae&-2!=14{goto n
}
f=e
v=d
w=0
goto f
k:d=Fn16150(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+8)
if aa!=0{goto v
}
if d!=0{goto u
}
goto l
v:Fn16139(m,l0,11)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
m:f=u
v=0
w=t
goto f
o:y=26754160
af=base.I32_rem_s(b,int32(25))
if af!=0{j=y
goto g
}
if b&12==0{j=y
goto g
}
goto p
q:B=0
g=B-b
ah=base.I32_div_u_s(g,int32(100))
ai=base.I32_div_u_s(g,int32(400))
C=2
l=7
aj=base.I32_rem_u_s(g,l)
n=base.I32_rem_s(ah-(ai+int32(uint32(g)>>(uint(C)%32))+aj)+k-C,l)
if n<B{goto w
}
D=n
x:F=D
goto r
w:D=n+l
goto x
s:G=b-1
if G!=0{goto y
}
h= -1
z:if h&3!=0{goto A
}
H=366
if h&12!=0{goto B
}
I=H
C:ap=base.I32_rem_s(h,int32(25))
if ap!=0{goto D
}
J=I
E:K=J
F:i=K+c
goto d
y:h=G
goto z
A:K=365
goto F
B:I=365
goto C
D:J=H
goto E
G:if N!=0{goto H
}
R= -366
I:p=R
goto h
t:L=366
N=b&12
if N!=0{goto J
}
O=L
K:P=base.I32_rem_s(b,int32(25))
if P!=0{goto L
}
Q=O
M:if uint32(c)<=uint32(Q){i=c
goto d
}
if P==0{goto G
}
p= -366
goto h
J:O=365
goto K
L:Q=L
goto M
H:R= -365
goto I
}
func Fn37331(m*base.Module,l0 int32)int32{a:=m.M
var g,ae,e,i,D,E,af,O,ag,ah,P,Q,ai,b,c,aj int32
var h,t,F,ak,G,u,v,H,R,al,S,j,I,T,w,U int32
var J,V,K,am,x,an,ao,k,ap,y,aq,ar,l,W,as,at int32
var n,au,av,o,aw,X,ax,ay,az,z,aA,aB,Y,d,A,L int32
var aC,Z,aa,N,B,ab,aD,p,aE,aF,aG,q,aH,aI,aJ,r int32
var ac,aK,aL,s,aM,aN,aO,C,aP,aQ,aR,aS,aT,aU,f int32
var ad float64
g=0
ae=m.G0
e=ae-128
m.G0=e
i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+12)=e+16
D=i&15
if 11<uint32(D-1){f=g
goto a
}
E= *_i32(a,uint32(l0)+4)
if E&3!=0{goto c
}
af=base.I32_rem_s(E,int32(25))
if E&12!=0{goto h
}
O=1
i:if O==0{goto c
}
ag= *_i32(a,uint32(D<<2)+uint32(_consts[267]))
if int32(uint32(i)>>4)&31<=ag{goto d
}
f=g
a:m.G0=e+128
return f
d:P=12288
if i&P==P{f=g
goto a
}
Q=983040
if i&Q==Q{f=g
goto a
}
ad= *_f64(a,uint32(l0)+16)
if base.F64_ge(ad,float64(0))==0{f=g
goto a
}
if base.F64_lt(ad,float64(60))==0{f=g
goto a
}
ai=int32(*_u16(a,uint32(l0)+24))
if 2878<uint32(base.I32_extend16_s(ai<<3)>>4+1439){f=g
goto a
}
b=e+12
c=e+115
aj=m.G0
h=aj-112
t= *_i32(a,uint32(l0)+4)
if 0<t{goto e
}
F= *_i32(a,uint32(b))
if uint32(c)<=uint32(F){goto e
}
*_i32(a,uint32(b))=F+1
ak=45
*_u8(a,uint32(F))=uint8(ak)
e:if t<=0{goto j
}
G=t
k:if G<=0{goto l
}
u=G
v=0
m:H=10
R=base.I32_div_u_s(u,H)
al=u-R*H|48
*_u8(a,uint32(v+h))=uint8(al)
S=v+1
if uint32(u)<uint32(H){goto n
}
if uint32(v)<98{u=R
v=S
goto m
}
n:j=h+S
o:if 3<j-h{goto p
}
I=h|4
T=I-j
if T==0{w=I
goto f
}
base.MemoryFill(m,j,int32(48),T)
w=I
f:if uint32(w)<=uint32(h){goto g
}
U=w
q:J= *_i32(a,uint32(b))
if uint32(c)<=uint32(J){goto g
}
V=1
K=U-V
am=int32(*_u8(a,uint32(K)))
*_i32(a,uint32(b))=J+V
*_u8(a,uint32(J))=uint8(am)
if uint32(h)<uint32(K){U=K
goto q
}
g:x= *_i32(a,uint32(b))
if uint32(x)<uint32(c){goto r
}
k=x
s:ap= *_i32(a,uint32(l0)+8)
y=ap&15
if uint32(k)<uint32(c){goto t
}
l=k
u:if uint32(l)<uint32(c){goto v
}
n=l
w:if uint32(n)<uint32(c){goto x
}
o=n
y:aw= *_i32(a,uint32(l0)+8)
X=int32(uint32(aw)>>4)&31
if uint32(o)<uint32(c){goto z
}
z=o
A:if uint32(z)<uint32(c){goto B
}
C:Y=int32(*_u16(a,uint32(l0)+24))
if Y&8191!=0{goto D
}
E:aR= *_i32(a,uint32(e)+12)
aS=0
*_u8(a,uint32(aR))=uint8(aS)
aT=Fn15578(m,e+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto F
}
f=aT
goto a
c:ah= *_i32(a,uint32(D<<2)+uint32(_consts[268]))
if ah<int32(uint32(i)>>4)&31{f=g
goto a
}
goto d
h:O=af
goto i
j:G=1-t
goto k
l:j=h
goto o
p:w=j
goto f
r: *_i32(a,uint32(b))=x+1
an=45
*_u8(a,uint32(x))=uint8(an)
ao= *_i32(a,uint32(b))
k=ao
goto s
t: *_i32(a,uint32(b))=k+1
aq=base.B2i32(9<uint32(y))|48
*_u8(a,uint32(k))=uint8(aq)
ar= *_i32(a,uint32(b))
l=ar
goto u
v: *_i32(a,uint32(b))=l+1
if uint32(y)<10{goto G
}
W=y+246
H:as=W|48
*_u8(a,uint32(l))=uint8(as)
at= *_i32(a,uint32(b))
n=at
goto w
G:W=y
goto H
x: *_i32(a,uint32(b))=n+1
au=45
*_u8(a,uint32(n))=uint8(au)
av= *_i32(a,uint32(b))
o=av
goto y
z: *_i32(a,uint32(b))=o+1
ax=base.I32_div_u_s(X,int32(10))
ay=ax|48
*_u8(a,uint32(o))=uint8(ay)
az= *_i32(a,uint32(b))
z=az
goto A
B: *_i32(a,uint32(b))=z+1
aA=base.I32_rem_u_s(X,int32(10))
aB=aA|48
*_u8(a,uint32(z))=uint8(aB)
goto C
D:d=e+12
A=base.I32_extend16_s(Y<<3)>>4
if A==0{goto I
}
Z=A>>31
aa=A^Z-Z
N=base.I32_div_u_s(aa&65535,int32(60))
B= *_i32(a,uint32(d))
if uint32(B)<uint32(c){goto J
}
p=B
K:if uint32(p)<uint32(c){goto L
}
q=p
M:if uint32(q)<uint32(c){goto N
}
r=q
O:ac=aa-N*60
if uint32(r)<uint32(c){goto P
}
s=r
Q:if uint32(s)<uint32(c){goto R
}
C=s
S:if uint32(c)<=uint32(C){goto b
}
*_i32(a,uint32(d))=C+1
aP=base.I32_rem_u_s(ac&255,int32(10))
aQ=aP|48
*_u8(a,uint32(C))=uint8(aQ)
b:goto E
I:L= *_i32(a,uint32(d))
if uint32(c)<=uint32(L){goto b
}
*_i32(a,uint32(d))=L+1
aC=90
*_u8(a,uint32(L))=uint8(aC)
goto b
J: *_i32(a,uint32(d))=B+1
if A<0{goto T
}
ab=43
U: *_u8(a,uint32(B))=uint8(ab)
aD= *_i32(a,uint32(d))
p=aD
goto K
T:ab=45
goto U
L: *_i32(a,uint32(d))=p+1
aE=base.I32_div_u_s(N&255,int32(10))
aF=aE|48
*_u8(a,uint32(p))=uint8(aF)
aG= *_i32(a,uint32(d))
q=aG
goto M
N: *_i32(a,uint32(d))=q+1
aH=base.I32_rem_u_s(N&255,int32(10))
aI=aH|48
*_u8(a,uint32(q))=uint8(aI)
aJ= *_i32(a,uint32(d))
r=aJ
goto O
P: *_i32(a,uint32(d))=r+1
aK=58
*_u8(a,uint32(r))=uint8(aK)
aL= *_i32(a,uint32(d))
s=aL
goto Q
R: *_i32(a,uint32(d))=s+1
aM=base.I32_div_u_s(ac&255,int32(10))
aN=aM|48
*_u8(a,uint32(s))=uint8(aN)
aO= *_i32(a,uint32(d))
C=aO
goto S
F:return 0
}
func Fn37517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var P,aC,s,aD,x,aE,j,t,b,u,c,Q,k,y,aF,z int32
var A,v,aG,aH,R,aI,l,g,h,S,T,U,d,e,i,V int32
var W,X,Y,Z,aa,ab,n,ac,ad,B,w,ae,p,C,D,af int32
var E,ag,aJ,ah,ai,aj,ak,aK,al,am,an,F,G,ao,ap,aq int32
var aL,ar,as,at,H,q,I,J,au,o,aM,f,aN,aO,av,aw int32
var aP,aQ,aR,K,ax,ay,az,aA,aB,L,r,N,aS,O,aT,aU int32
_=aF
P=0
if l0==P{goto l
}
if l2&64!=0{goto d
}
aC= *_i32(a,uint32(l0)+8)
if aC==0{goto m
}
n:ac= *_i32(a,uint32(l0)+8)
if l2&128!=0{goto o
}
if ac!=4{goto d
}
p:ad= *_i32(a,uint32(l0)+12)
if ad!=0{N=ad
goto g
}
B= *_i32(a,uint32(l0))
w=l0+16
ae=0
p=int32(*_u16(a,uint32(l0)+4))
if p!=0{goto q
}
if w==0{L=P
goto e
}
aB=0
*_i32(a,uint32(w))=aB
r=aB
h: *_i32(a,uint32(l0)+12)=r
if r!=0{N=r
goto g
}
return 0
d:if l1!=0{goto r
}
s:aU= *_i32(a,uint32(l0))
return aU
f:return O
l:if l1==0{O=26754604
goto f
}
*_i32(a,uint32(l1))=0
return 26754604
m:s=0
if l0==s{goto i
}
aD= *_i32(a,uint32(l0)+8)
if aD==0{goto t
}
i:goto n
t:x=int32(*_u16(a,uint32(l0)+4))
if x==0{goto u
}
aE= *_i32(a,uint32(l0))
j=0
t=1
b=s
v:u=j+aE
c=int32(*_u8(a,uint32(u)))
if 0<=base.I32_extend8_s(c){goto w
}
k=1
y=0
aF=base.B2i32(c&224==192)
if c&224==192{z=y
A=k
goto j
}
if c&240==224{goto x
}
if c&248!=240{goto y
}
z=y
A=3
j:v=A+j
if uint32(x)<=uint32(v){goto z
}
aG=int32(*_i8(a,uint32(u)+1))
if-64<=aG{goto A
}
if c&224==192{goto B
}
aH=int32(*_i8(a,uint32(u)+2))
if-65<aH{goto C
}
if z!=0{goto D
}
R=0
aI=int32(*_i8(a,uint32(u)+3))
if-64<=aI{d=R
e=b
i=k
goto a
}
l=v
g=R
h=b
b:S=l+1
if uint32(S)<uint32(x){j=S
t=g
b=h
goto v
}
T=g
U=h
E:d=T
e=U
i=0
a:switch s{case 0:goto F
case 1:goto G
case 2,3:goto H
default:n=4
case 5:goto I
}
c: *_i32(a,uint32(l0)+8)=n
goto i
u:T=1
U=s
goto E
w:if 31<uint32(c){l=j
g=t
h=b
goto b
}
if int32(1)<<(uint(c)%32)&9728!=0{goto J
}
Q=0
K:if Q!=0{l=j
g=t
h=b
goto b
}
l=j
g=t
h=1
goto b
J:Q=base.B2i32(uint32(c)<=13)
goto K
x:z=1
A=2
goto j
y:d=y
e=b
i=k
goto a
z:d=0
e=b
i=k
goto a
A:d=0
e=b
i=k
goto a
B:l=v
g=0
h=b
goto b
C:d=0
e=b
i=k
goto a
D:l=v
g=0
h=b
goto b
I:n=5
goto c
F:Y=1
if(d^-1|e)&Y==0{n=Y
goto c
}
Z=4
if d&e!=0{goto L
}
aa=3
M:if i!=0{goto N
}
ab=aa
O:n=ab
goto c
G:if e!=0{goto P
}
W=1
Q:if d!=0{goto R
}
X=5
S:n=X
goto c
H:if i!=0{goto T
}
V=2
U:n=V
goto c
T:V=5
goto U
P:W=5
goto Q
R:X=W
goto S
L:aa=Z
goto M
N:ab=Z
goto O
o:if 2<=uint32(ac-1){goto p
}
goto d
g:if l1==0{O=N
goto f
}
aS= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1))=aS
O=N
goto f
e:r=L
goto h
q:C=1
if p!=C{goto V
}
ao=ae
ap=C
W:aq=1
aL=int32(*_u8(a,uint32(ao+B)))
ar=int32(*_u16(a,uint32(aL<<(uint(aq)%32))+uint32(_consts[269])))
if uint32(ar)<2048{goto X
}
as=3
Y:if uint32(ar)<128{goto Z
}
at=as
aa:H=at+ap
ab:q=Fn38022(m,H)
a=m.M
if q!=0{goto ac
}
if l3!=0{goto ad
}
ae:r=0
goto h
V:D=ae
af=C
af:E=1
ag=D+B
aJ=int32(*_u8(a,uint32(ag+E)))
ah=int32(*_u16(a,uint32(aJ<<(uint(E)%32))+uint32(_consts[269])))
if uint32(ah)<2048{goto ag
}
ai=3
ah:if uint32(ah)<128{goto ai
}
aj=ai
aj:ak=1
aK=int32(*_u8(a,uint32(ag)))
al=int32(*_u16(a,uint32(aK<<(uint(ak)%32))+uint32(_consts[269])))
if uint32(al)<2048{goto ak
}
am=3
al:if uint32(al)<128{goto am
}
an=am
an:F=aj+(an+af)
G=D+2
if p&-2!=G{D=G
af=F
goto af
}
if p&1==0{H=F
goto ab
}
ao=G
ap=F
goto W
ag:ai=2
goto ah
ai:aj=E
goto aj
ak:am=2
goto al
am:an=ak
goto an
X:as=2
goto Y
Z:at=aq
goto aa
ac:I=B
J=0
au=p
ao:o=J+q
aM=int32(*_u8(a,uint32(I)))
f=int32(*_u16(a,uint32(aM<<1)+uint32(_consts[269])))
if uint32(f)<=127{goto ap
}
if uint32(f)<=2047{goto aq
}
av=63
aw=128
aP=f&av|aw
*_u8(a,uint32(o)+2)=uint8(aP)
aQ=int32(uint32(f)>>12)|224
*_u8(a,uint32(o))=uint8(aQ)
aR=int32(uint32(f)>>6)&av|aw
*_u8(a,uint32(o)+1)=uint8(aR)
K=3
k:ax=1
ay=au-ax
if ay!=0{I=I+ax
J=K+J
au=ay
goto ao
}
az=H-1
aA=0
*_u8(a,uint32(q+az))=uint8(aA)
if w==aA{L=q
goto e
}
*_i32(a,uint32(w))=az
L=q
goto e
ap: *_u8(a,uint32(o))=uint8(f)
K=1
goto k
aq:aN=f&63|128
*_u8(a,uint32(o)+1)=uint8(aN)
aO=int32(uint32(f)>>6)|192
*_u8(a,uint32(o))=uint8(aO)
K=2
goto k
ad: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=14
goto ae
r:aT=int32(*_u16(a,uint32(l0)+4))
*_i32(a,uint32(l1))=aT
goto s
}
func Fn37564(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,d,u,v,O,l,P,w,x,y,Q,R,S,T int32
var e,n,o,z,p,f,g,h,A,B,C,D,q,r,E,s int32
var F,G,H,t,i,U,V,I,W,X,Y,Z,J,K,aa,L int32
var N,c int32
j=1
b= *_i32(a,uint32(l2)+4)
if 1610608640<uint32(b-4096){c=j
goto a
}
k= *_i32(a,uint32(l2)+16)
d= *_i32(a,uint32(l2)+12)
if uint32(d)<uint32(k){c=j
goto a
}
u= *_i32(a,uint32(l2))
v=u+b
*_i32(a,uint32(l0)+8)=v
O= *_i32(a,uint32(l2)+8)
l=O+d
*_i32(a,uint32(l0)+12)=l
P= *_i32(a,uint32(l0)+4)
w=1
x=int32(uint32(b)>>(uint(w)%32))+v+int32(uint32(l+u)>>(uint(w)%32))+l+524288
*_i32(a,uint32(l0)+4)=x
y= *_i32(a,uint32(l0))
if y==0{e=b
n=k
o=d
goto d
}
if x==P{e=b
n=k
o=d
goto d
}
Fn37542(m,y,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
*_i32(a,uint32(l0))=0
R= *_i32(a,uint32(l2)+4)
S= *_i32(a,uint32(l2)+16)
T= *_i32(a,uint32(l2)+12)
e=R
n=S
o=T
d: *_i32(a,uint32(l0)+72)=n
*_i32(a,uint32(l0)+76)=o
z=e+1
*_i32(a,uint32(l0)+60)=z
p= *_i32(a,uint32(l2)+20)
switch p-3{case 0:f=23665
g=23664
goto b
case 1:goto f
default:c=j
case 15:goto g
case 16:goto h
case 17:goto i
}
a:return c
c:return 0
e:U= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=t
V= *_i32(a,uint32(l0)+88)
I=z<<(uint(i^1)%32)
*_i32(a,uint32(l0)+88)=I
if base.B2i32(t==U)&base.B2i32(I==V)==0{goto j
}
k:J= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l0)+68)=J
K=0
if J!=0{c=K
goto a
}
aa= *_i32(a,uint32(l0)+72)
if i!=0{goto l
}
L=1
m:if i!=0{goto n
}
N=16
o: *_i32(a,uint32(l0)+68)=int32(uint32(aa)>>(uint(L)%32))+N
c=K
goto a
b: *_i32(a,uint32(l0)+44)=g
*_i32(a,uint32(l0)+40)=f
h=1
A=e-h
B=int32(uint32(A)>>(uint(h)%32))|A
C=int32(uint32(B)>>2)|B
D=int32(uint32(C)>>4)|C
q=int32(uint32(D)>>(uint(h)%32))|int32(uint32(D)>>9)|65535
r=p&15
if r==3{goto p
}
E=int32(uint32(q)>>(uint(h)%32))
q:if 16777216<uint32(q){goto r
}
s=q
s: *_i32(a,uint32(l0)+64)=s
if 2<uint32(r){goto t
}
F=1
u:G=F+s
if 3<uint32(r){goto v
}
H=G
w:t=H
i=base.B2i32(p&16==0)
goto e
f:f=23673
g=23672
goto b
g: *_i32(a,uint32(l0)+64)=65535
*_i32(a,uint32(l0)+44)=23670
*_i32(a,uint32(l0)+40)=23671
t=65536
i=0
goto e
i:f=23669
g=23668
goto b
h:f=23667
g=23666
goto b
p:E=16777215
goto q
r:s=E
goto s
t:F=1025
goto u
v:H=G+65536
goto w
j:W= *_i32(a,uint32(l0)+48)
Fn37542(m,W,l1)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
*_i32(a,uint32(l0)+48)=0
Y= *_i32(a,uint32(l0)+52)
Fn37542(m,Y,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
*_i32(a,uint32(l0)+52)=0
goto k
l:L=2
goto m
n:N=4
goto o
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
