//go:build !arm64 && !amd64

package p167
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p166"
"unsafe"
)
func Fn790(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,b,G,H,I,ao,f,o,ap,J,aq,ar,K,L,N int32
var O,as,p,at,d,P,au,Q,av,R,aw,g,ax,q,ay,az int32
var aA,r,s,aB,aC,S,aD,h,i,aE,T,aF,aG,U,t,aH int32
var aI,aJ,aK,V,aL,aM,aN,aO,W,aP,X,aQ,aR,aS,Y,aT int32
var Z,aU,aV,aW,aX,aY,aZ,a0,aa,ab,u,v,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,ac,ba,ad,bb,j,w,l,bc,x,y,k int32
var ae,z,af,ag,ah,A,bd,ai,aj,ak,be,e,bf,bg,bh,bi int32
var bj,bk,bl int32
var bm,B,C,al,D,am,E,n,bn,an int64
_,_,_,_=a7,bf,bh,bk
F=0
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+32)=3
G= *_i32(a,uint32(l0)+28)
if 2<=uint32(G){goto i
}
f= *_i32(a,uint32(l0)+16)
if G==0{goto d
}
o=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==4{goto j
}
J=1
aq=Fn11526(m,o,c+-32,J)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto d
}
K=J
L=o
N=9
k:O=0
Fn11503(m,N,K,O,O,L)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:m.G0=b- -64
return
d:p=f-24
at= *_i32(a,uint32(p))
if at!=0{goto l
}
m:Q=0
Fn13876(m,Q,9048336,Q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
i:H=1
I=0
Fn11502(m,I,H)
a=m.M
ao=m.ExcPending
if ao==0{K=I
L=0
N=H
goto k
}
a:return
j:bm= *_i64(a,uint32(o))
*_i64(a,uint32(b)+32)=bm
goto d
n:R= *_i32(a,uint32(P))
if R==0{goto o
}
aw=int32(*_u16(a,uint32(R)+144))
g=aw
p:ax=int32(*_u8(a,uint32(b)+32))
if ax&1==0{goto f
}
q=f-8
ay= *_i32(a,uint32(q))
if ay!=0{goto f
}
az=Fn11465(m,g,4,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(q))=az
if g<=0{goto f
}
r=F
s=F
q:aB= *_i32(a,uint32(d))
aC= *_i32(a,uint32(aB))
S=Fn22922(m,aC,s)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h=Fn37997(m,S)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
T=i+20
if h!=0{goto r
}
s:aF=0
*_u8(a,uint32(h+T))=uint8(aF)
aG= *_i32(a,uint32(q))
*_i32(a,uint32(aG+r))=i
U=s+1
if g!=U{r=r+4
s=U
goto q
}
f:t=f-12
*_i32(a,uint32(t))=g
aH=Fn13254(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aH
t:aJ= *_i32(a,uint32(d))
aK= *_i32(a,uint32(aJ))
V=Fn22901(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if V!=100{goto u
}
aY= *_i32(a,uint32(t))
aZ=Fn13257(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=aZ
aa= *_i32(a,uint32(t))
if 0<aa{goto v
}
w:bj= *_i32(a,uint32(l1))
bk=Fn13301(m,bj,c+-48)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto t
l:d=f-20
P= *_i32(a,uint32(d))
au=int32(*_u8(a,uint32(P)+8))
if au!=0{goto n
}
goto m
o:g=0
goto p
r:base.MemoryCopy(m,T,S,h)
goto s
u:if V==101{goto e
}
aM= *(*int32)(unsafe.Add(a,_consts[0]))
if aM==0{goto x
}
y:Fn13803(m,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
x:aN= *_i32(a,uint32(p))
aO= *_i32(a,uint32(d))
W= *_i32(a,uint32(aO))
if W==0{goto z
}
aP= *_i32(a,uint32(W))
X=aP
A:aQ=Fn23098(m,X)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(d))
Y= *_i32(a,uint32(aS))
if Y==0{goto B
}
aT= *_i32(a,uint32(Y))
Z=aT
C:aU=Fn22924(m,Z)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b))=aU
Fn743(m,aN,aQ,8621674,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto y
z:X=0
goto A
B:Z=0
goto C
v:B= *_i64(a,uint32(b)+32)
ab=0
u=ab
v=ab
C=0
D:a1= *_i32(a,uint32(p))
a2= *_i32(a,uint32(d))
a3= *_i32(a,uint32(a2))
Fn758(m,a1,a3,u,c+-24)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=base.B2i32(B&2==0)
if a5==0{goto E
}
F:if B&1==0{goto g
}
if B&2==0{goto h
}
a9=int32(*_u8(a,uint32(b)+49))
if a9==0{goto h
}
ac= *_i32(a,uint32(b)+40)
ba= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=ba+1
h:ad= *_i32(a,uint32(b)+16)
bb= *_i32(a,uint32(f-8))
j= *_i32(a,uint32(bb+v))
w=int32(*_i8(a,uint32(j)+20))
if 57<w{goto c
}
l= *_i32(a,uint32(j)+16)
if w<=47{goto G
}
H:x=j+20
y=c+ -8
k=0
ae=int32(*_u8(a,uint32(x)))
z=base.B2i32(ae==45)
af=x+z
al=int64(*_i8(a,uint32(af)))
if base.B2i32(1<uint32(l))&base.B2i32(al==48)!=0{e=k
goto b
}
if 19<l-z{e=k
goto b
}
D=al-48
*_i64(a,uint32(y))=D
if ae==45{goto I
}
ag=1
J:if l!=ag{goto K
}
n=D
L:be=int32(*_u8(a,uint32(x)))
if be==45{goto M
}
if n<0{e=k
goto b
}
N:e=1
b:if e==0{goto c
}
bn= *_i64(a,uint32(b)+56)
bf=Fn13303(m,ad,bn,c+-24)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g:an=C+1
if base.I64_extend_i32_u(aa)!=an{u=u+1
v=v+4
C=an
goto D
}
goto w
E:a6= *_i32(a,uint32(b)+16)
a7=Fn13303(m,a6,C,c+-24)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto F
c:bh=Fn13286(m,ad,j,c+-24)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto g
G:if w!=45{goto c
}
bc=int32(*_u8(a,uint32(j)+21))
if uint32((bc-58)&255)<246{goto c
}
goto H
I:ag=2
goto J
K:ah=z^ -1+l
am=D
A=af+1
O:bd=int32(*_u8(a,uint32(A)))
ai=bd-48
if 9<uint32(ai&255){e=k
goto b
}
E=am*10+base.I64_extend_i32_u(ai)&255
*_i64(a,uint32(y))=E
aj=1
ak=ah-aj
if ak!=0{ah=ak
am=E
A=A+aj
goto O
}
n=E
goto L
M:if n-1<0{e=k
goto b
}
*_i64(a,uint32(y))=0-n
goto N
}
func Fn795(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,R,S,T,q,U,V,c,W,X,r,s,Y,Z,aa,e int32
var ab,t,u,ac,ad,ae,f,af,v,b,ag,w,x,ah,ai,aj int32
var g,ak,y,z,al,am,an,h,ao,ap,A,B,aq,ar,as,i int32
var at,C,D,au,av,aw,j,ax,ay,E,F,az,aA,aB,k,aC int32
var G,H,aD,aE,aF,l,aG,I,J,d,aH,K,L,aI,aJ,aK int32
var n,aL,N,O,aM,aN,aO,o,aP,P,Q,aQ,aR,aS,aT,aU int32
var aV int32
p=l0+ -64
R= *_i32(a,uint32(p))
if R!=0{goto b
}
S= *_i32(a,uint32(l0-60))
if S!=0{goto b
}
T= *_i32(a,uint32(l0-56))
if T!=0{goto b
}
q=0
*_i32(a,uint32(l2))=q
*_i32(a,uint32(l1))=q
U=Fn13542(m,l0,l1,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return U
b:c=28090392
W= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[2]))=W
X= *_i32(a,uint32(l0-56))
if X==0{goto c
}
r= *_i32(a,uint32(l0-44))
if r!=0{goto i
}
j:t= *_i32(a,uint32(l0-40))
if t==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[2]))
ac= *(*int32)(unsafe.Add(a,_consts[3]))
if u==ac{goto k
}
f=u
l: *_i32(a,uint32(f)+8)=776
*_i32(a,uint32(f))=t
af= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=af+16
c:v= *_i32(a,uint32(p))
if v!=0{goto m
}
n:J= *_i32(a,uint32(l0-60))
if J!=0{goto o
}
p:Q= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l1))=Q
aQ= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l2))=(aQ-Q)>>4
aR= *_i32(a,uint32(l0)+24)
if aR!=0{goto d
}
aS= *_i32(a,uint32(l0)+16)
aT= *_i32(a,uint32(aS)+24)
if aT!=0{goto d
}
return 0
a:return 0
i:s= *(*int32)(unsafe.Add(a,_consts[2]))
Y= *(*int32)(unsafe.Add(a,_consts[3]))
if s==Y{goto q
}
e=s
r: *_i32(a,uint32(e)+8)=776
*_i32(a,uint32(e))=r
ab= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=ab+16
goto j
q:Fn13218(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[2]))
e=aa
goto r
k:Fn13218(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[2]))
f=ae
goto l
m:b=v
s:ag= *_i32(a,uint32(b)+12)
if ag==0{goto e
}
w= *_i32(a,uint32(b)+24)
if w!=0{goto t
}
u:y= *_i32(a,uint32(b)+28)
if y==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[2]))
al= *(*int32)(unsafe.Add(a,_consts[3]))
if z==al{goto v
}
h=z
w: *_i32(a,uint32(h)+8)=776
*_i32(a,uint32(h))=y
ao= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=ao+16
e:ap= *_i32(a,uint32(b)+32)
if ap==0{goto f
}
A= *_i32(a,uint32(b)+44)
if A!=0{goto x
}
y:C= *_i32(a,uint32(b)+48)
if C==0{goto f
}
D= *(*int32)(unsafe.Add(a,_consts[2]))
au= *(*int32)(unsafe.Add(a,_consts[3]))
if D==au{goto z
}
j=D
A: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=C
ax= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=ax+16
f:ay= *_i32(a,uint32(b)+52)
if ay==0{goto g
}
E= *_i32(a,uint32(b)+64)
if E!=0{goto B
}
C:G= *_i32(a,uint32(b)+68)
if G==0{goto g
}
H= *(*int32)(unsafe.Add(a,_consts[2]))
aD= *(*int32)(unsafe.Add(a,_consts[3]))
if H==aD{goto D
}
l=H
E: *_i32(a,uint32(l)+8)=776
*_i32(a,uint32(l))=G
aG= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=aG+16
g:I= *_i32(a,uint32(b))
if I!=0{b=I
goto s
}
goto n
t:x= *(*int32)(unsafe.Add(a,_consts[2]))
ah= *(*int32)(unsafe.Add(a,_consts[3]))
if x==ah{goto F
}
g=x
G: *_i32(a,uint32(g)+8)=776
*_i32(a,uint32(g))=w
ak= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=ak+16
goto u
F:Fn13218(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[2]))
g=aj
goto G
v:Fn13218(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[2]))
h=an
goto w
x:B= *(*int32)(unsafe.Add(a,_consts[2]))
aq= *(*int32)(unsafe.Add(a,_consts[3]))
if B==aq{goto H
}
i=B
I: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=A
at= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=at+16
goto y
H:Fn13218(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[2]))
i=as
goto I
z:Fn13218(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[2]))
j=aw
goto A
B:F= *(*int32)(unsafe.Add(a,_consts[2]))
az= *(*int32)(unsafe.Add(a,_consts[3]))
if F==az{goto J
}
k=F
K: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=E
aC= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=aC+16
goto C
J:Fn13218(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *(*int32)(unsafe.Add(a,_consts[2]))
k=aB
goto K
D:Fn13218(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[2]))
l=aF
goto E
o:d=J
L:aH= *_i32(a,uint32(d)+8)
if aH==0{goto h
}
K= *_i32(a,uint32(d)+20)
if K!=0{goto M
}
N:N= *_i32(a,uint32(d)+24)
if N==0{goto h
}
O= *(*int32)(unsafe.Add(a,_consts[2]))
aM= *(*int32)(unsafe.Add(a,_consts[3]))
if O==aM{goto O
}
o=O
P: *_i32(a,uint32(o)+8)=776
*_i32(a,uint32(o))=N
aP= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=aP+16
h:P= *_i32(a,uint32(d))
if P!=0{d=P
goto L
}
goto p
M:L= *(*int32)(unsafe.Add(a,_consts[2]))
aI= *(*int32)(unsafe.Add(a,_consts[3]))
if L==aI{goto Q
}
n=L
R: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=K
aL= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=aL+16
goto N
Q:Fn13218(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[2]))
n=aK
goto R
O:Fn13218(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[2]))
o=aO
goto P
d:aU=Fn13540(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
return aU
}
func Fn905(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,ar,as,D,at,au,av,E,F,G,aw,ax,ay,az,H int64
var aA,I,aB,J,aC,K,aD,aE,L,N,O,aF,P,aG,Q,aH int64
var R,aI,aJ,aK,aL,aM,S,aN int64
var aO,aP,aQ,i,aR,T,U,V,W,p,e,X,q,aS,aT,l int32
var Y,Z,aU,aV,r,aa,ab,f,c,b,s,aW,t,u,v,ac int32
var ad,ae,w,af,x,ag,ah,y,aX,aY,aZ,j,a0,n,a1,ai int32
var aj,ak,al,z,a2,a3,a4,k,a5,o,a6,am,an,g,ao,h int32
var a7,d,ap,aq,A int32
_,_,_=aR,a0,a5
B= *_i64(a,uint32(l1)+32)
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+128)
if aP==0{goto f
}
aQ=m.G0
i=aQ-16
m.G0=i
*_i64(a,uint32(i)+8)=0
C=1000000000
aR=Fn37745(m,0,C,i+8)
a=m.M
ar= *_i64(a,uint32(i)+8)
as=base.I64_div_u_s(ar,C)
m.G0=i+16
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+128)
if U==0{goto f
}
V=U
W=T+128
j:p= *_i32(a,uint32(l0))
e=V+p
D= *_i64(a,uint32(l0)+24)
if D!=0{goto k
}
av= *_i64(a,uint32(e)+16)
if av<=0{goto c
}
l=e
g:Y= *_i32(a,uint32(l))
if Y!=0{V=Y
W=l
goto j
}
f:E= *_i64(a,uint32(l1)+96)
if E==0{goto l
}
G=E
m:aV= *_i32(a,uint32(l0)+4)
aw=int64(*_u32(a,uint32(l0)+16))
ax=base.I64_rem_u_s(G,aw)
r=aV+base.I32_wrap_i64(ax)<<2
aa= *_i32(a,uint32(r))
if aa==0{h=r
goto a
}
ab=aa
f=r
n:c= *_i32(a,uint32(l0))
b=ab+c
ay= *_i64(a,uint32(b)+96)
az= *_i64(a,uint32(l1)+96)
if ay!=az{goto d
}
s= *_i32(a,uint32(b)+104)
aW= *_i32(a,uint32(l1)+104)
if s!=aW{goto d
}
t=0
if s==t{x=t
goto h
}
u=b+108
v=l1+108
ac=s
o:ad=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(v)))
if ad==ae{goto p
}
x=ad-ae
h:if x!=0{goto d
}
if l2!=0{goto q
}
r:ah= *_i32(a,uint32(b)+4)
y= *_i32(a,uint32(b))
*_i32(a,uint32(ah+c))=y
if y!=0{goto s
}
t:I= *_i64(a,uint32(c)+80)
if I!=0{goto u
}
v:J= *_i64(a,uint32(c)+72)
if J!=0{goto w
}
x:aC= *_i64(a,uint32(b)+16)
if aC<=0{goto y
}
aZ=m.G0
j=aZ-16
m.G0=j
*_i64(a,uint32(j)+8)=0
K=1000000000
a0=Fn37745(m,0,K,j+8)
a=m.M
aD= *_i64(a,uint32(j)+8)
aE=base.I64_div_u_s(aD,K)
m.G0=j+16
n= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(n)+128)
*_i32(a,uint32(b))=a1
*_i32(a,uint32(b)+4)=128
ai=b-n
*_i32(a,uint32(n)+128)=ai
*_i64(a,uint32(b)+48)=aE
aj= *_i32(a,uint32(b))
if aj==0{h=f
goto a
}
*_i32(a,uint32(aj+n)+4)=ai
h=f
a:a7= *_i32(a,uint32(h))
*_i32(a,uint32(l1))=a7
d= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+4)=h-d
ap=l1-d
*_i32(a,uint32(h))=ap
aq= *_i32(a,uint32(l1))
if aq!=0{goto z
}
A:aK= *_i64(a,uint32(d)+80)
aL= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(d)+80)=aK+aL
aM= *_i64(a,uint32(d)+72)
S=1
*_i64(a,uint32(d)+72)=aM+S
aN= *_i64(a,uint32(d)+40)
*_i64(a,uint32(d)+40)=aN+S
A=1
i:return A
c:X= *_i32(a,uint32(e)+4)
q= *_i32(a,uint32(e))
*_i32(a,uint32(X+p))=q
if q!=0{goto B
}
C:aS= *_i32(a,uint32(l0)+8)
Fn924(m,aS,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto e
}
l=W
goto g
k:at= *_i64(a,uint32(e)+16)
if at<=0{goto c
}
au= *_i64(a,uint32(e)+48)
if D<as-au{goto c
}
l=e
goto g
B: *_i32(a,uint32(p+q)+4)=X
goto C
e:return 0
l:Z=l1+88
aU= *_i32(a,uint32(Z)+16)
F=Fn13773(m,l1+108,aU)
a=m.M
*_i64(a,uint32(Z)+8)=F
G=F
goto m
D:h=g
goto a
d:L= *_i64(a,uint32(b)+8)
if L!=0{goto E
}
N= *_i64(a,uint32(l0)+32)
if N==0{goto F
}
O=N
ak=56
G:aF= *_i64(a,uint32(b+ak))
if B<=aF+O{goto H
}
al= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(b))
*_i32(a,uint32(al+c))=z
if z!=0{goto I
}
J:P= *_i64(a,uint32(c)+80)
if P!=0{goto K
}
L:Q= *_i64(a,uint32(c)+72)
if Q!=0{goto M
}
N:aH= *_i64(a,uint32(b)+16)
if aH<=0{goto O
}
a4=m.G0
k=a4-16
m.G0=k
*_i64(a,uint32(k)+8)=0
R=1000000000
a5=Fn37745(m,0,R,k+8)
a=m.M
aI= *_i64(a,uint32(k)+8)
aJ=base.I64_div_u_s(aI,R)
m.G0=k+16
o= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(o)+128)
*_i32(a,uint32(b))=a6
*_i32(a,uint32(b)+4)=128
am=b-o
*_i32(a,uint32(o)+128)=am
*_i64(a,uint32(b)+48)=aJ
an= *_i32(a,uint32(b))
if an==0{g=f
goto b
}
*_i32(a,uint32(an+o)+4)=am
g=f
b:ao= *_i32(a,uint32(g))
if ao!=0{ab=ao
f=g
goto n
}
goto D
p:w=1
af=ac-w
if af!=0{u=u+w
v=v+w
ac=af
goto o
}
x=t
goto h
q:ag=0
H= *_i64(a,uint32(b)+8)
if H==0{A=ag
goto i
}
aA= *_i64(a,uint32(b)+32)
if B<=aA+H{A=ag
goto i
}
goto r
s: *_i32(a,uint32(c+y)+4)=ah
goto t
u:aB= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c)+80)=I-aB
goto v
w: *_i64(a,uint32(c)+72)=J-1
goto x
y:aX= *_i32(a,uint32(l0)+8)
Fn924(m,aX,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto e
}
h=f
goto a
F:g=b
goto b
E:O=L
ak=32
goto G
H:g=b
goto b
I: *_i32(a,uint32(c+z)+4)=al
goto J
K:aG= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c)+80)=P-aG
goto L
M: *_i64(a,uint32(c)+72)=Q-1
goto N
O:a2= *_i32(a,uint32(l0)+8)
Fn924(m,a2,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto e
}
g=f
goto b
z: *_i32(a,uint32(d+aq)+4)=ap
goto A
}
func Fn1205(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,aa,b,ab,E,ac,p,d,ad,ae,j,af,F,ag,q,r int32
var G,H,I,k,J,l,K,ah,s,L,t,ai,N,aj,ak,u int32
var e,n,al,O,P,Q,R,v,w,x,y,z,am,c,an,g int32
var ao,S,ap,aq,ar,T,as,at,au,av,aw,ax,ay,h,az,U int32
var aA,aB,aC,o,aD,aE,aF,aG,aH,aI,aJ,aK,V,aL,W,A int32
var aM,B,aN,aO,aP,aQ,aR,aS,aT,C,X,aU int32
var Y,aV,f,aW,aX,D,Z int64
i=0
aa=m.G0
b=aa-80
m.G0=b
ab= *_i32(a,uint32(l0)+28)
if ab!=3{goto o
}
p=l0+48
d= *(*int32)(unsafe.Add(a,_consts[4]))
ad=int32(*_u8(a,uint32(l0)+56))
if ad==8{goto p
}
s=d
q:L=1
if s!=0{goto r
}
v=9
w=i
x=p
y=L
z=18
g:Fn11503(m,v,y,w,z,x)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:m.G0=b+80
return
h: *_i32(a,uint32(l1)+8)=2
goto c
s:Fn11511(m,2,8714180,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(e-4))=6
*_i32(a,uint32(l1)+8)=2
goto c
i: *_i32(a,uint32(e-4))=C
if C!=0{goto t
}
X=3
u: *_i32(a,uint32(l1)+8)=X
goto c
j:o=0
*_i32(a,uint32(b)+76)=o
aD=Fn11607(m,u,o,o,o,c,b+76)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto v
}
aK= *_i32(a,uint32(c))
if aK==28090144{goto w
}
x:A= *_i32(a,uint32(e-12))
if A!=0{goto y
}
z:B= *_i32(a,uint32(e-8))
if B!=0{goto A
}
B:aO= *_i32(a,uint32(n))
*_i32(a,uint32(b)+32)=749
aP=Fn24763(m,aO,20014,b+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto h
}
aR= *_i32(a,uint32(n))
*_i32(a,uint32(b)+16)=n
aS=Fn24763(m,aR,10015,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
C=aS
goto i
b:Fn11603(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
h= *_i32(a,uint32(e-8))
if h==0{goto d
}
az= *_i32(a,uint32(h))
U=az-1
*_i32(a,uint32(h))=U
if U==0{goto C
}
aB= *_i32(a,uint32(h)+4)
if aB&-1008!=0{goto d
}
Fn13207(m,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d: *_i32(a,uint32(c)+16)=0
Z=0
*_i64(a,uint32(c)+8)=Z
*_i64(a,uint32(c))=Z
goto j
D:aw= *_i32(a,uint32(g)+4)
if aw&-1008!=0{goto b
}
Fn13207(m,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
k:aq=int32(*_u8(a,uint32(l0)+88))
if aq==4{goto E
}
aX=Fn13641(m,u,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D=aX
F:if f!=3{goto l
}
if D&1==0{goto l
}
T=0
Fn10898(m,T,2,9032944,T)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l:at= *_i32(a,uint32(n))
*_i64(a,uint32(b))=D
au=Fn24763(m,at,base.I32_wrap_i64(f),b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
C=au
goto i
m:if uint64(f-30009)<2{goto k
}
if f!=20014{goto s
}
c=e-24
an= *_i32(a,uint32(c))
if an==0{goto j
}
g= *_i32(a,uint32(e-12))
if g==0{goto b
}
ao= *_i32(a,uint32(g))
S=ao-1
*_i32(a,uint32(g))=S
if S!=0{goto D
}
Fn13596(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
o:E=3
Fn11502(m,E,E)
a=m.M
ac=m.ExcPending
if ac==0{v=1
w=i
x=i
y=i
z=0
goto g
}
a:return
n:v=R
w=O
x=P
y=Q
z=0
goto g
r:al= *_i32(a,uint32(s)+4)
O=al+20
P=p
Q=L
R=3
goto n
e:t=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto G
}
N=2
aj=Fn11526(m,t,b- -64,N)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto H
}
aV= *_i64(a,uint32(b)+64)
f=aV
I:u=l0+80
e= *_i32(a,uint32(l0)+48)
n=e-56
if 16<uint64(f){goto m
}
if int64(1)<<(uint(f)%64)&74184==0{goto m
}
goto k
p:if d==0{goto e
}
ae= *_i32(a,uint32(p))
j= *_i32(a,uint32(ae)+16)
if j==d{goto e
}
af=int32(*_u8(a,uint32(d)+16))
if af&1!=0{goto J
}
I=j
K:k= *_i32(a,uint32(I)+8)
J=base.B2i32(k==d)
if k==d{l=J
goto f
}
if k!=0{I=k
goto K
}
l=J
f:K=l
L:if K!=0{goto e
}
ah= *(*int32)(unsafe.Add(a,_consts[4]))
s=ah
goto q
J:F= *_i32(a,uint32(j)+312)
if F==0{goto M
}
ag= *_i32(a,uint32(j)+328)
q=ag
r=F-1
N:G= *_i32(a,uint32(q))
H=base.B2i32(G==d)
if G==d{l=H
goto f
}
if r!=0{q=q+4
r=r-1
goto N
}
l=H
goto f
M:K=0
goto L
G:Y= *_i64(a,uint32(t))
*_i64(a,uint32(b)+64)=Y
f=Y
goto I
H:O=i
P=t
Q=N
R=9
goto n
E:aW= *_i64(a,uint32(u))
D=aW
goto F
C:Fn13596(m,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto d
v:aF= *(*int32)(unsafe.Add(a,_consts[0]))
if aF==0{goto O
}
P:aI= *_i32(a,uint32(b)+76)
Fn11415(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto h
O:aG= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+48)=aG
Fn11510(m,2,8634285,b+48)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto P
w:V=Fn11446(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
W= *_i32(a,uint32(c))
base.MemoryCopy(m,V,W,int32(156))
*_i32(a,uint32(W)+8)=0
*_i32(a,uint32(c))=V
goto x
y:aM= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aM+1
goto z
A:aN= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aN+1
goto B
t:X=2
goto u
}
func Fn1557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,c,af,ag,ah,ai,F,aj,ak,al,b,l,r,G,am,an int32
var ao,ap,H,aq,ar,as,at,I,J,au,av,aw,ax,u,ay,az int32
var aA,n,aB,K,aC,aD,aE,aF,aG,aH,L,aI,aJ,aK,d,N int32
var aL,v,O,P,aM,s,aN,Q,aO,aP,w,x,aQ,f,h,aR int32
var aS,aT,o,aU,aV,j,aW,R,S,T,U,aX,aY,aZ,y,a0 int32
var V,a1,t,a2,W,a3,a4,z,A,a5,X,B,a6,a7,a8,a9 int32
var Y,ba,bb,bc,p,bd,be,Z,bf,C,bg,bh,D,E,bi,g int32
var i,bj,bk,bl,q,bm,bn,k,bo,aa,ab,ac,ad,bp,bq,br int32
var e int32
var bs,bt,bu int64
_=aO
ae=m.G0
c=ae-32
m.G0=c
af= *_i32(a,uint32(l1)+32)
ag= *_i32(a,uint32(af)+4)
if ag==13{goto m
}
*_i64(a,uint32(c)+8)=0
y=Fn15666(m,843,c+8,9370927,32)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if y!=0{goto n
}
o:p= *_i32(a,uint32(c)+8)
if p!=0{goto p
}
q:C=0
*_i32(a,uint32(c)+12)=C
bg= *(*int32)(unsafe.Add(a,_consts[0]))
if bg!=0{e=C
goto c
}
Fn1427(m,12,9057535,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
e=C
c:m.G0=c+32
return e
m: *_i64(a,uint32(c)+24)=0
*_i32(a,uint32(c)+12)=841
*_i32(a,uint32(c)+8)=842
ah= *_i32(a,uint32(l0)+4)
ai= *_i32(a,uint32(ah)+12)
*_i32(a,uint32(c)+20)=ai
*_i32(a,uint32(c)+16)=c+24
F=c+8
aj= *_i32(a,uint32(l1)+4)
switch aj-1{case 0:goto r
default:case 8,10,12:goto e
}
f:w= *_i32(a,uint32(c)+24)
if w!=0{goto s
}
aZ= *(*int32)(unsafe.Add(a,_consts[5]))
e=aZ
goto c
e:aL= *_i32(a,uint32(F)+12)
v=0
O= *_i32(a,uint32(aL)+72)
if O==v{s=v
goto g
}
P=Fn13327(m,O,base.I64_rotl(base.I64_extend_i32_u(l1),int64(60)))
a=m.M
if P==0{s=v
goto g
}
aM= *_i32(a,uint32(P))
s=aM
g:if s!=0{goto t
}
aN= *_i32(a,uint32(l1)+12)
Q=aN
u:aO=Fn1553(m,F,Q,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
goto f
r:ak= *(*int32)(unsafe.Add(a,_consts[6]))
al=Fn1580(m,l1,ak)
a=m.M
if al==0{goto d
}
b= *_i32(a,uint32(l1)+8)
l=Fn37997(m,b)
a=m.M
switch l-2{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
default:}
d:N=0
C:if N!=0{goto f
}
goto e
a:N=d
goto C
h:d=1
goto a
A:bu= *_i64(a,uint32(b))
if bu!=28268948331128674{goto d
}
goto h
B:bs=int64(*_u8(a,uint32(b+8)))
bt= *_i64(a,uint32(b))
if bs|(bt^8389765641417220450)!=0{goto d
}
goto h
z:L=1
aI= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(b+3))
if aI^1920298867|(aJ^6644594)==0{d=L
goto a
}
aK=Fn37983(m,b,8764904,l+1)
a=m.M
if aK==0{d=L
goto a
}
goto d
y:n=1
aB= *_i32(a,uint32(b))
K=b+4
aC=int32(*_u16(a,uint32(K)))
if aB^1700949349|(aC^100)==0{d=n
goto a
}
aD= *_i32(a,uint32(b))
aE=int32(*_u16(a,uint32(K)))
if aD^1970302569|(aE^116)==0{d=n
goto a
}
aF=Fn37983(m,b,8811066,l+1)
a=m.M
if aF==0{d=n
goto a
}
aG=Fn37983(m,b,8933358,l+1)
a=m.M
if aG==0{d=n
goto a
}
aH=Fn37983(m,b,8781093,l+1)
a=m.M
if aH!=0{goto d
}
d=n
goto a
w:u=1
ay= *_i32(a,uint32(b))
if ay==7106403{d=u
goto a
}
az= *_i32(a,uint32(b))
if az==6778217{d=u
goto a
}
aA= *_i32(a,uint32(b))
if aA!=7496311{goto d
}
d=u
goto a
v:I=1
J=b+2
au=int32(*_u8(a,uint32(J)))
av=int32(*_u16(a,uint32(b)))
if au|(av^29282)==0{d=I
goto a
}
aw=int32(*_u8(a,uint32(J)))
ax=int32(*_u16(a,uint32(b)))
if aw|(ax^29288)!=0{goto d
}
d=I
goto a
x:r=1
G=b+4
am=int32(*_u8(a,uint32(G)))
an= *_i32(a,uint32(b))
if am|(an^1634038369)==0{d=r
goto a
}
ao=int32(*_u8(a,uint32(G)))
ap= *_i32(a,uint32(b))
if ao|(ap^1702060386)==0{d=r
goto a
}
H=b+4
aq=int32(*_u8(a,uint32(H)))
ar= *_i32(a,uint32(b))
if aq|(ar^1802398060)==0{d=r
goto a
}
as=int32(*_u8(a,uint32(H)))
at= *_i32(a,uint32(b))
if as|(at^1635018093)!=0{goto d
}
d=r
goto a
t:Q=s
goto u
b:return 0
s:x=0
aQ= *_i32(a,uint32(w)+16)
*_u8(a,uint32(w+aQ)+20)=uint8(x)
f= *_i32(a,uint32(c)+24)
if f==x{e=x
goto c
}
h= *_i32(a,uint32(f)+16)
aR= *_i32(a,uint32(c)+28)
if uint32(aR)<=uint32(h){goto D
}
aS=int32(*_u8(a,uint32(f)+4))
if aS&64!=0{goto i
}
aT= *_i32(a,uint32(f))
if aT!=1{goto i
}
o=Fn11467(m,f,1,h,24)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+16)=h
aV= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=aV& -513
e=o
goto c
D:e=f
goto c
i:j=Fn11462(m,(h+28)&-8)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i32(a,uint32(j)+16)=h
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
R= *_i32(a,uint32(f)+16)
if uint32(h)<uint32(R){goto E
}
S=R
F:T=S+1
if T!=0{goto G
}
H:aX=int32(*_u8(a,uint32(f)+4))
if aX&64!=0{e=j
goto c
}
aY= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aY-1
e=j
goto c
E:S=h
goto F
G:U=20
base.MemoryCopy(m,j+U,f+U,T)
goto H
I:D= *_i32(a,uint32(c)+8)
if D!=0{goto J
}
br= *(*int32)(unsafe.Add(a,_consts[5]))
e=br
goto c
n:V=Fn15124(m,9370927)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
t=Fn15561(m,843,0,c+8,V)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if t!=0{goto K
}
Y= -1
L:ba=Fn15681(m,y)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
Fn15129(m,V)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if 0<=ba|Y{goto I
}
goto o
K:W= *_i32(a,uint32(l1)+12)
if W==0{goto M
}
a3= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(a3)+12)
z=W
N:A=Fn1845(m,y,t,z,0,1,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
X= *_i32(a,uint32(z)+24)
if X==0{B=A
goto j
}
if A==0{z=X
goto N
}
B=A
j:a6=Fn15551(m,t)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8=Fn15550(m,t)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
Y=a6|B|a8
goto L
M:B=0
goto j
p:bd=int32(*_u8(a,uint32(p)+4))
if bd&64!=0{goto k
}
be= *_i32(a,uint32(p))
Z=be-1
*_i32(a,uint32(p))=Z
if Z!=0{goto k
}
Fn11415(m,p)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
k: *_i32(a,uint32(c)+8)=0
goto q
J:E=0
bi= *_i32(a,uint32(D)+16)
*_u8(a,uint32(D+bi)+20)=uint8(E)
g= *_i32(a,uint32(c)+8)
if g==E{e=E
goto c
}
i= *_i32(a,uint32(g)+16)
bj= *_i32(a,uint32(c)+12)
if uint32(bj)<=uint32(i){goto O
}
bk=int32(*_u8(a,uint32(g)+4))
if bk&64!=0{goto l
}
bl= *_i32(a,uint32(g))
if bl!=1{goto l
}
q=Fn11467(m,g,1,i,24)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
*_i64(a,uint32(q)+8)=0
*_i32(a,uint32(q)+16)=i
bn= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=bn& -513
e=q
goto c
O:e=g
goto c
l:k=Fn11462(m,(i+28)&-8)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
*_i32(a,uint32(k)+16)=i
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
aa= *_i32(a,uint32(g)+16)
if uint32(i)<uint32(aa){goto P
}
ab=aa
Q:ac=ab+1
if ac!=0{goto R
}
S:bp=int32(*_u8(a,uint32(g)+4))
if bp&64!=0{e=k
goto c
}
bq= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bq-1
e=k
goto c
P:ab=i
goto Q
R:ad=20
base.MemoryCopy(m,k+ad,g+ad,ac)
goto S
}
func Fn2169(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,Q,b,R,S,T,U,o,V,W,X,c,p,y,i,q int32
var Y,l,Z,e,j,d,aa,z,ab,r,s,ac,A,B,h,k int32
var t,C,ad,ae,af,ag,ah,ai,f,D,E,aj,ak,u,F,al int32
var G,am,v,an,H,I,J,ao,K,L,N,n,O,ap,w,aq int32
var ar,P int32
var g,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int64
var aH int64
x=0
Q=m.G0
b=Q-160
m.G0=b
g=0
*_i64(a,uint32(b)+152)=g
*_i64(a,uint32(b)+144)=g
*_i64(a,uint32(b)+136)=g
*_i64(a,uint32(b)+128)=g
*_i64(a,uint32(b)+120)=g
*_i64(a,uint32(b)+112)=g
*_i32(a,uint32(b)+104)=x
*_i64(a,uint32(b)+96)=g
*_i64(a,uint32(b)+88)=g
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
S=Fn11538(m,R,8869253,b+80)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!= -1{goto c
}
d:m.G0=b+160
return
a:return
c:U= *_i32(a,uint32(l0)+16)
o=8
V= *_i32(a,uint32(U-o))
as= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=as
at= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=at
au= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=au
av= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=av
aw= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=aw
ax= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=ax
ay= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=ay
az= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=az
W= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=W
X=m.G0
c=X-80
m.G0=c
p= *_i32(a,uint32(V))
y=32
i=b+y
aA= *_i64(a,uint32(i)+40)
*_i64(a,uint32(c)+72)=aA
aB= *_i64(a,uint32(i)+32)
*_i64(a,uint32(c)+64)=aB
aC= *_i64(a,uint32(i)+24)
*_i64(a,uint32(c)+56)=aC
aD= *_i64(a,uint32(i)+16)
*_i64(a,uint32(c)+48)=aD
aE= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c)+40)=aE
aF= *_i64(a,uint32(i))
*_i64(a,uint32(c)+32)=aF
q=b+o
aG= *_i64(a,uint32(q))
*_i64(a,uint32(c)+8)=aG
aH= *_i64(a,uint32(q)+8)
*_i64(a,uint32(c)+16)=aH
Y= *_i32(a,uint32(q)+16)
*_i32(a,uint32(c)+24)=Y
l=c+y
Z=m.G0
e=Z-16
m.G0=e
j= *_i32(a,uint32(p)+16)
d=Fn11470(m,1,28)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z=Fn11470(m,j,32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(d))=z
r=j<<2
s=Fn11462(m,r)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(d)+20)=j
*_i32(a,uint32(d)+16)=j
*_i32(a,uint32(d)+4)=s
*_i64(a,uint32(d)+8)=0
if r!=0{goto e
}
f:A= *_i32(a,uint32(p)+8)
if A==0{n=d
goto b
}
B= *_i32(a,uint32(p))
h=B
k=0
t=x
g:C=h+8
ad=int32(*_u8(a,uint32(C)))
if ad!=0{goto h
}
K=k
L=t
i:N=h+32
if uint32(N)<uint32(B+A<<5){h=N
k=K
t=L
goto g
}
n=d
b:m.G0=e+16
if n==0{goto j
}
O=Fn11470(m,1,4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(O))=n
w=O
k:m.G0=c+80
if w!=0{goto l
}
P=1
m: *_i32(a,uint32(l1)+8)=P
goto d
e:base.MemoryFill(m,s,int32(255),r)
goto f
h: *_i32(a,uint32(l)+28)=h
*_i32(a,uint32(l)+36)=2
*_i32(a,uint32(l)+24)=e
ae=Fn12021(m,l,c+o)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto n
}
o:Fn1941(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13803(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=0
goto b
p:f=z+k<<5
D= *_i32(a,uint32(h+12))
*_i32(a,uint32(f)+12)=D
E=s+D&(j-1)<<2
aj= *_i32(a,uint32(E))
*_i32(a,uint32(E))=k
*_i32(a,uint32(f)+28)=aj
ak= *_i32(a,uint32(h+4))
u= *_i32(a,uint32(h))
F= *_i32(a,uint32(C))
*_i32(a,uint32(f)+8)=F
*_i32(a,uint32(f)+4)=ak
*_i32(a,uint32(f))=u
if F&65280!=0{goto q
}
r:G= *_i32(a,uint32(e)+8)
*_i32(a,uint32(f)+24)=G
am= *_i32(a,uint32(e)+4)
*_i32(a,uint32(f)+20)=am
v= *_i32(a,uint32(e))
*_i32(a,uint32(f)+16)=v
if G&65280!=0{goto s
}
t:H=1
I=t+H
*_i32(a,uint32(d)+12)=I
J=k+H
*_i32(a,uint32(d)+8)=J
Fn13803(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
K=J
L=I
goto i
n:ag=int32(*_u8(a,uint32(e)+8))
if ag!=0{goto p
}
goto o
q:al= *_i32(a,uint32(u))
*_i32(a,uint32(u))=al+1
goto r
s:an= *_i32(a,uint32(v))
*_i32(a,uint32(v))=an+1
goto t
j:w=0
goto k
l:aq=Fn1997(m,w)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1))=aq
P=776
goto m
}
func Fn2447(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,aq,K,ar,j,as,k,c,at,au,l,av,L,aw,x,y int32
var N,O,P,n,Q,o,R,S,z,ax,ay,az,d,A,aA,B int32
var p,aB,T,aC,C,D,U,V,W,q,X,r,Y,aD,Z,aE int32
var aF,aG,E,aH,aa,ab,ac,aI,aJ,s,ad,e,aK,g,aL,aM int32
var ae,aN,aO,aP,aQ,aR,t,aS,af,ag,ah,aT,aU,u,F,G int32
var ai,aV,aW,b,aX,aj,aY,aZ,v,H,a0,a1,a2,ak,al,am int32
var an,f,ao,h,i,a3,a4,a5,a6,a7,a8,a9,ba,ap,bb,I int32
var w,bc,bd,be,bf int32
J=0
aq= *_i32(a,uint32(l0)+28)
if aq!=2{goto j
}
k=l0+48
c= *(*int32)(unsafe.Add(a,_consts[7]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto k
}
z=c
l:if z==0{goto m
}
ay= *_i32(a,uint32(z)+4)
Fn11503(m,3,1,ay+20,0,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
return
j:K=2
Fn11502(m,K,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
as=m.ExcPending
if as==0{return
}
a:return
b:ad=8
e= *_i32(a,uint32(s-ad))
aK= *_i32(a,uint32(k))
g= *_i32(a,uint32(aK-ad))
aL= *_i32(a,uint32(g)+uint32(_consts[8]))
if aL==0{w= -1
goto c
}
aM= *_i32(a,uint32(e)+uint32(_consts[8]))
if aM!=0{w= -2
goto c
}
ae= -3
aN= *_i32(a,uint32(g)+4)
aO= *_i32(a,uint32(e)+4)
if aN!=aO{I=ae
goto f
}
aP= *_i32(a,uint32(g)+8)
aQ= *_i32(a,uint32(e)+8)
if aP!=aQ{I=ae
goto f
}
aR= *_i32(a,uint32(e)+12)
if aR<=0{w= -4
goto c
}
t=Fn11474(m,5120)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
af=0
base.MemoryFill(m,t,af,int32(5120))
ag= *_i32(a,uint32(g)+4)
if ag<=af{goto g
}
ah= *_i32(a,uint32(g)+8)
if ah<=0{goto g
}
aT= *_i32(a,uint32(g)+uint32(_consts[9]))
aU= *_i32(a,uint32(e))
u=J
n:F=aU
G=aT
ai=ah
o:aV= *_i32(a,uint32(F))
aW=int32(*_u8(a,uint32(aV+u)))
b=t+aW*20
aX= *_i32(a,uint32(b))
aj=1
*_i32(a,uint32(b))=aX+aj
aY= *_i32(a,uint32(b)+4)
aZ= *_i32(a,uint32(G))
v= *_i32(a,uint32(aZ+u<<2))
H=255
*_i32(a,uint32(b)+4)=aY+int32(uint32(v)>>16)&H
a0= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=a0+int32(uint32(v)>>8)&H
a1= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=a1+v&H
a2= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=a2+int32(uint32(v)>>24)&127
ak=4
al=ai-aj
if al!=0{F=F+ak
G=G+ak
ai=al
goto o
}
am=u+1
if am!=ag{u=am
goto n
}
g:an= *_i32(a,uint32(e)+12)
if 0<an{goto p
}
q:Fn11415(m,t)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
I=0
f:w=I
c:switch w+4{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:}
*_i32(a,uint32(l1)+8)=3
return
v:aJ= *_i32(a,uint32(Z))
s=aJ
goto b
h:if E==0{goto w
}
aH= *_i32(a,uint32(E)+4)
aa=0
ab=aH+20
ac=3
x:Fn11503(m,ac,2,ab,aa,A)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return
y:aG= *(*int32)(unsafe.Add(a,_consts[7]))
E=aG
goto h
z:Z=l0- -64
aE=int32(*_u8(a,uint32(l0)+72))
if aE==8{goto v
}
Fn11503(m,9,2,0,18,Z)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return
i:A=l0- -64
aA=int32(*_u8(a,uint32(l0)+72))
if aA!=8{E=d
goto h
}
B= *_i32(a,uint32(A))
if d==0{s=B
goto b
}
p= *_i32(a,uint32(B)+16)
if p==d{s=B
goto b
}
aB=int32(*_u8(a,uint32(d)+16))
if aB&1!=0{goto A
}
W=p
B:q= *_i32(a,uint32(W)+8)
X=base.B2i32(q==d)
if q==d{r=X
goto d
}
if q!=0{W=q
goto B
}
r=X
d:Y=r
C:if Y==0{goto y
}
aD= *_i32(a,uint32(A))
s=aD
goto b
k:if c==0{goto z
}
au= *_i32(a,uint32(k))
l= *_i32(a,uint32(au)+16)
if l==c{d=c
goto i
}
av=int32(*_u8(a,uint32(c)+16))
if av&1!=0{goto D
}
P=l
E:n= *_i32(a,uint32(P)+8)
Q=base.B2i32(n==c)
if n==c{o=Q
goto e
}
if n!=0{P=n
goto E
}
o=Q
e:R=o
F:S= *(*int32)(unsafe.Add(a,_consts[7]))
if R!=0{d=S
goto i
}
z=S
goto l
D:L= *_i32(a,uint32(l)+312)
if L==0{goto G
}
aw= *_i32(a,uint32(l)+328)
x=aw
y=L-1
H:N= *_i32(a,uint32(x))
O=base.B2i32(N==c)
if N==c{o=O
goto e
}
if y!=0{x=x+4
y=y-1
goto H
}
o=O
goto e
G:R=0
goto F
m:Fn11503(m,9,1,0,18,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
return
A:T= *_i32(a,uint32(p)+312)
if T==0{goto I
}
aC= *_i32(a,uint32(p)+328)
C=aC
D=T-1
J:U= *_i32(a,uint32(C))
V=base.B2i32(U==d)
if U==d{r=V
goto d
}
if D!=0{C=C+4
D=D-1
goto J
}
r=V
goto d
I:Y=0
goto C
w:aa=18
ab=J
ac=9
goto x
r:Fn11511(m,2,8650792,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
return
s:Fn11511(m,2,9545295,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
return
t:Fn11511(m,2,8888911,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
return
u:Fn11511(m,1,8650856,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
return
p:f=t
ao=an
h=e+6200
K:i= *_i32(a,uint32(f))
if 0<i{goto L
}
M:ap=ao-1
if ap!=0{f=f+20
ao=ap
h=h+4
goto K
}
goto q
L:a3= *_i32(a,uint32(f+4))
a4=base.I32_div_u_s(a3,i)
*_i32(a,uint32(h-6184))=a4
a5= *_i32(a,uint32(f+8))
a6=base.I32_div_u_s(a5,i)
*_i32(a,uint32(h-5160))=a6
a7= *_i32(a,uint32(f+12))
a8=base.I32_div_u_s(a7,i)
*_i32(a,uint32(h-4136))=a8
a9= *_i32(a,uint32(f+16))
ba=base.I32_div_u_s(a9,i)
*_i32(a,uint32(h))=ba
goto M
}
func Fn2883(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,b,r,s,e,t,f,u,v,w,J,x,K,L int32
var N,g,y,O,P,h,Q,R,z,A,k,B,i,C,l,S int32
var j,n,T,U,o,D,E,V,c,p,W,F,X,q,Y,Z int32
var aa,ab,ac,d,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ int32
var aK int64
G=m.G0
H=m.G4
if G-H<65536{goto b
}
I=m.G0
b=I-16
m.G0=b
aK= *_i64(a,uint32(l1)+32)
r=118
s= *_i32(a,uint32(l1)+32)
e=int32(uint32(s)>>3)&127
if uint32(e)<uint32(r){goto c
}
t=246
d:f=t-e
u=3
v=f<<(uint(u)%32)
w=v+s
*_i32(a,uint32(l1)+32)=w
J= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=J+int32(uint32(f)>>29)+base.B2i32(uint32(w)<uint32(v))
*_i64(a,uint32(b)+8)=aK
x=int32(*_u16(a,uint32(l1)+170))
K=int32(uint32(x)>>2)
*_u8(a,uint32(b)+7)=uint8(K)
L=int32(*_u8(a,uint32(l1)+168))
N=L<<(uint(u)%32)&56|x<<6|1
*_u8(a,uint32(b)+6)=uint8(N)
g=128-e
if uint32(g)<=uint32(f){goto e
}
k=0
B=e
f:i=l1+40
C=f-k
if C!=0{goto g
}
h:l= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=l+80
S= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=S+base.B2i32(4294967215<uint32(l))
j=int32(uint32(l)>>3)&127
if 118<=uint32(j){goto i
}
o=0
D=j
j:E=10-o
if E!=0{goto k
}
l:V= *_i32(a,uint32(l1)+24)
c= *_i32(a,uint32(l1)+28)
p=15
*_i32(a,uint32(l1)+24)=V+c&p
W= *_i32(a,uint32(l1))
F=W+int32(uint32(c)>>27)
*_i32(a,uint32(l1))=F
X= *_i32(a,uint32(l1)+20)
q=31
*_i32(a,uint32(l1)+20)=X+int32(uint32(c)>>4)&q
Y= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=Y+int32(uint32(c)>>9)&p
Z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=Z+int32(uint32(c)>>13)&q
aa= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aa+int32(uint32(c)>>18)&p
ab= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ab+int32(uint32(c)>>22)&q
*_u8(a,uint32(l0))=uint8(F)
ac= *_i32(a,uint32(l1))
d=8
ad=int32(uint32(ac)>>(uint(d)%32))
*_u8(a,uint32(l0)+1)=uint8(ad)
ae=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(ae)
af=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(af)
ag= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(ag)
ah= *_i32(a,uint32(l1)+4)
ai=int32(uint32(ah)>>(uint(d)%32))
*_u8(a,uint32(l0)+5)=uint8(ai)
aj=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(aj)
ak=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(ak)
al= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(al)
am= *_i32(a,uint32(l1)+8)
an=int32(uint32(am)>>(uint(d)%32))
*_u8(a,uint32(l0)+9)=uint8(an)
ao=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(ao)
ap=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(ap)
aq= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(aq)
ar= *_i32(a,uint32(l1)+12)
as=int32(uint32(ar)>>(uint(d)%32))
*_u8(a,uint32(l0)+13)=uint8(as)
at=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(at)
au=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(au)
av= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(av)
aw= *_i32(a,uint32(l1)+16)
ax=int32(uint32(aw)>>(uint(d)%32))
*_u8(a,uint32(l0)+17)=uint8(ax)
ay=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(ay)
az=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(az)
aA= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(aA)
aB= *_i32(a,uint32(l1)+20)
aC=int32(uint32(aB)>>(uint(d)%32))
*_u8(a,uint32(l0)+21)=uint8(aC)
aD=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(aD)
aE=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(aE)
aF= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+24)=uint8(aF)
aG= *_i32(a,uint32(l1)+24)
aH=int32(uint32(aG)>>(uint(d)%32))
*_u8(a,uint32(l0)+25)=uint8(aH)
aI=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+26)=uint8(aI)
aJ=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+27)=uint8(aJ)
base.MemoryFill(m,l1,int32(0),int32(176))
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:t=r
goto d
e:y=l1+40
if g!=0{goto m
}
n:O= *_i32(a,uint32(l1)+172)
m.T0[O].(func(*base.Module,int32,int32))(m,l1,y)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if uint32(e^255)<uint32(f){goto o
}
A=g
p:k=A
B=0
goto f
m:base.MemoryCopy(m,y+e,int32(21275440),g)
goto n
a:return
o:h=g
q:Q= *_i32(a,uint32(l1)+172)
m.T0[Q].(func(*base.Module,int32,int32))(m,l1,h+21275440)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
z=h+128
if uint32(h+255)<uint32(f){h=z
goto q
}
A=z
goto p
g:base.MemoryCopy(m,B+i,k+21275440,C)
goto h
i:n=128-j
if n!=0{goto r
}
s:T= *_i32(a,uint32(l1)+172)
m.T0[T].(func(*base.Module,int32,int32))(m,l1,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
o=n
D=0
goto j
r:base.MemoryCopy(m,j+i,b+6,n)
goto s
k:base.MemoryCopy(m,D+i,b+6+o,E)
goto l
}
func Fn2988(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,E,d,e,F,G,h,r,H,s,I,J,K,t,u,i int32
var L,N,f,O,P,v,Q,R,g,S,T,w,U,c,j,x int32
var V,y,W,X,z,Y,k,A,B,Z,C,aa,D int32
var b,l,ab,p,n,o int64
q=0
E=m.G0
d=E-48
m.G0=d
base.MemoryFill(m,l0,q,int32(576))
if l1==q{goto c
}
e=Fn13251(m,l1,9072615,4)
a=m.M
if e!=0{goto g
}
u=Fn13251(m,l1,8510740,6)
a=m.M
if u==0{goto c
}
i=u
h:L=int32(*_u8(a,uint32(i)+8))
if L==10{goto i
}
f=i
j:if e!=0{goto k
}
P=int32(*_u8(a,uint32(f)+8))
if P!=6{goto l
}
m:g= *_i32(a,uint32(f))
S=int32(*_u8(a,uint32(g)+4))
if S&64!=0{c=g
goto f
}
T= *_i32(a,uint32(g))
*_i32(a,uint32(g))=T+1
c=g
f:j= *_i32(a,uint32(c)+16)
if uint32(j)<=135{goto n
}
if 257<=uint32(j){goto o
}
k=j
p:A=l0+576
if k!=0{goto q
}
r:B= *_i32(a,uint32(c)+4)
if B&64!=0{goto d
}
Z= *_i32(a,uint32(c))
C=Z-1
*_i32(a,uint32(c))=C
if C!=0{goto d
}
if B&128!=0{goto s
}
Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d:n=0
*_i64(a,uint32(l0)+528)=n
*_i64(a,uint32(l0)+520)=n
*_i64(a,uint32(l0)+512)=n
*_i32(a,uint32(l0)+560)=A
*_i64(a,uint32(l0)+544)=n
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
D=k+ -64
*_i32(a,uint32(l0)+540)=D
*_i32(a,uint32(l0)+536)=int32(uint32(D)>>3)
b:m.G0=d+48
return
c:o=0
*_i64(a,uint32(l0)+528)=o
*_i64(a,uint32(l0)+520)=o
*_i64(a,uint32(l0)+512)=o
*_i32(a,uint32(l0)+560)=21320640
*_i64(a,uint32(l0)+544)=o
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
*_i64(a,uint32(l0)+536)=549755813904
goto b
g:F=int32(*_u8(a,uint32(e)+8))
if F==10{goto t
}
h=e
u:r=Fn13251(m,l1,8510740,6)
a=m.M
if r!=0{i=r
goto h
}
H=int32(*_u8(a,uint32(h)+8))
if H!=4{goto v
}
w:b= *_i64(a,uint32(h))
if l0!=0{goto x
}
y:goto b
t:G= *_i32(a,uint32(e))
h=G+8
goto u
v:s=0
Fn10898(m,s,8192,9050048,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(h)+8))
if J!=4{goto c
}
goto w
a:return
x:if b==0{goto z
}
ab= *_i64(a,uint32(l0)+544)
if ab==b{goto A
}
B: *_i64(a,uint32(l0)+248)=9097354517224871855-b
*_i64(a,uint32(l0)+240)=b+2883454493032893253
*_i64(a,uint32(l0)+232)= -3588858202114426737-b
*_i64(a,uint32(l0)+224)=b-242834301215959509
*_i64(a,uint32(l0)+216)= -7032137544937171245-b
*_i64(a,uint32(l0)+208)=b+5321830579834785047
*_i64(a,uint32(l0)+200)= -1485321483350670907-b
*_i64(a,uint32(l0)+192)=b-4329134394285701654
*_i64(a,uint32(l0)+184)=7238261902898274248-b
*_i64(a,uint32(l0)+176)=b+3556072174620004746
*_i64(a,uint32(l0)+168)=2111919702937427193-b
*_i64(a,uint32(l0)+160)=b+4554437623014685352
*_i64(a,uint32(l0)+152)= -2833645246901970632-b
*_i64(a,uint32(l0)+144)=b+5690594596133299313
*_i64(a,uint32(l0)+136)= -6688317018830679928-b
*_i64(a,uint32(l0)+128)=b-3818837453329782724
*_i64(a,uint32(l0)+120)=5487137525590930912-b
*_i64(a,uint32(l0)+112)=b-8204357891075471176
*_i64(a,uint32(l0)+104)=2410270004345854594-b
*_i64(a,uint32(l0)+96)=b+8711581037947681227
*_i64(a,uint32(l0)+88)=2262974939099578482-b
*_i64(a,uint32(l0)+80)=b-2623469361688619810
*_i64(a,uint32(l0)+72)=2066345149520216444-b
*_i64(a,uint32(l0)+64)=b-4734510112055689544
C:p=0
*_i64(a,uint32(l0)+512)=p
*_i64(a,uint32(l0)+528)=p
*_i64(a,uint32(l0)+520)=p
*_i64(a,uint32(l0)+544)=b
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
*_i32(a,uint32(l0)+516)=1
t=0
D: *_i32(a,uint32(l0)+560)=t
*_i64(a,uint32(l0)+536)=549755813904
goto y
z:l=0
*_i64(a,uint32(l0)+528)=l
*_i64(a,uint32(l0)+520)=l
*_i64(a,uint32(l0)+512)=l
*_i64(a,uint32(l0)+544)=l
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
t=21320640
goto D
A:K= *_i32(a,uint32(l0)+560)
if K==0{goto C
}
goto B
i:N= *_i32(a,uint32(i))
f=N+8
goto j
k: *_i32(a,uint32(d)+32)=9399035
Fn13876(m,0,8726094,d+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
E:w=Fn13649(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w==0{goto b
}
c=w
goto f
l:v=0
Fn10898(m,v,8192,8574930,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(f)+8))
if R!=6{goto E
}
goto m
n:x= *_i32(a,uint32(c)+4)
if x&64!=0{goto e
}
V= *_i32(a,uint32(c))
y=V-1
*_i32(a,uint32(c))=y
if y!=0{goto e
}
if x&128!=0{goto F
}
Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e: *_i32(a,uint32(d)+8)=j
*_i32(a,uint32(d)+4)=136
*_i32(a,uint32(d))=9399035
Fn13876(m,0,9047161,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
F:Fn38023(m,c)
a=m.M
goto e
o:z=256
*_i32(a,uint32(d)+20)=z
*_i32(a,uint32(d)+16)=9399035
Fn10898(m,0,2,9072699,d+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=z
goto p
q:base.MemoryCopy(m,A,c+20,k)
goto r
s:Fn38023(m,c)
a=m.M
goto d
}
func Fn2994(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,E,d,e,F,G,h,r,H,s,I,J,K,t,u,i int32
var L,N,f,O,P,v,Q,R,g,S,T,w,U,c,j,x int32
var V,y,W,X,z,Y,k,A,B,Z,C,aa,D int32
var b,l,ab,p,n,o int64
q=0
E=m.G0
d=E-48
m.G0=d
base.MemoryFill(m,l0,q,int32(576))
if l1==q{goto c
}
e=Fn13251(m,l1,9072615,4)
a=m.M
if e!=0{goto g
}
u=Fn13251(m,l1,8510740,6)
a=m.M
if u==0{goto c
}
i=u
h:L=int32(*_u8(a,uint32(i)+8))
if L==10{goto i
}
f=i
j:if e!=0{goto k
}
P=int32(*_u8(a,uint32(f)+8))
if P!=6{goto l
}
m:g= *_i32(a,uint32(f))
S=int32(*_u8(a,uint32(g)+4))
if S&64!=0{c=g
goto f
}
T= *_i32(a,uint32(g))
*_i32(a,uint32(g))=T+1
c=g
f:j= *_i32(a,uint32(c)+16)
if uint32(j)<=135{goto n
}
if 257<=uint32(j){goto o
}
k=j
p:A=l0+576
if k!=0{goto q
}
r:B= *_i32(a,uint32(c)+4)
if B&64!=0{goto d
}
Z= *_i32(a,uint32(c))
C=Z-1
*_i32(a,uint32(c))=C
if C!=0{goto d
}
if B&128!=0{goto s
}
Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d:n=0
*_i64(a,uint32(l0)+528)=n
*_i64(a,uint32(l0)+520)=n
*_i64(a,uint32(l0)+512)=n
*_i32(a,uint32(l0)+560)=A
*_i64(a,uint32(l0)+544)=n
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
D=k+ -64
*_i32(a,uint32(l0)+540)=D
*_i32(a,uint32(l0)+536)=int32(uint32(D)>>3)
b:m.G0=d+48
return
c:o=0
*_i64(a,uint32(l0)+528)=o
*_i64(a,uint32(l0)+520)=o
*_i64(a,uint32(l0)+512)=o
*_i32(a,uint32(l0)+560)=21320640
*_i64(a,uint32(l0)+544)=o
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
*_i64(a,uint32(l0)+536)=549755813904
goto b
g:F=int32(*_u8(a,uint32(e)+8))
if F==10{goto t
}
h=e
u:r=Fn13251(m,l1,8510740,6)
a=m.M
if r!=0{i=r
goto h
}
H=int32(*_u8(a,uint32(h)+8))
if H!=4{goto v
}
w:b= *_i64(a,uint32(h))
if l0!=0{goto x
}
y:goto b
t:G= *_i32(a,uint32(e))
h=G+8
goto u
v:s=0
Fn10898(m,s,8192,9050048,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(h)+8))
if J!=4{goto c
}
goto w
a:return
x:if b==0{goto z
}
ab= *_i64(a,uint32(l0)+544)
if ab==b{goto A
}
B: *_i64(a,uint32(l0)+248)=9097354517224871855-b
*_i64(a,uint32(l0)+240)=b+2883454493032893253
*_i64(a,uint32(l0)+232)= -3588858202114426737-b
*_i64(a,uint32(l0)+224)=b-242834301215959509
*_i64(a,uint32(l0)+216)= -7032137544937171245-b
*_i64(a,uint32(l0)+208)=b+5321830579834785047
*_i64(a,uint32(l0)+200)= -1485321483350670907-b
*_i64(a,uint32(l0)+192)=b-4329134394285701654
*_i64(a,uint32(l0)+184)=7238261902898274248-b
*_i64(a,uint32(l0)+176)=b+3556072174620004746
*_i64(a,uint32(l0)+168)=2111919702937427193-b
*_i64(a,uint32(l0)+160)=b+4554437623014685352
*_i64(a,uint32(l0)+152)= -2833645246901970632-b
*_i64(a,uint32(l0)+144)=b+5690594596133299313
*_i64(a,uint32(l0)+136)= -6688317018830679928-b
*_i64(a,uint32(l0)+128)=b-3818837453329782724
*_i64(a,uint32(l0)+120)=5487137525590930912-b
*_i64(a,uint32(l0)+112)=b-8204357891075471176
*_i64(a,uint32(l0)+104)=2410270004345854594-b
*_i64(a,uint32(l0)+96)=b+8711581037947681227
*_i64(a,uint32(l0)+88)=2262974939099578482-b
*_i64(a,uint32(l0)+80)=b-2623469361688619810
*_i64(a,uint32(l0)+72)=2066345149520216444-b
*_i64(a,uint32(l0)+64)=b-4734510112055689544
C:p=0
*_i64(a,uint32(l0)+512)=p
*_i64(a,uint32(l0)+528)=p
*_i64(a,uint32(l0)+520)=p
*_i64(a,uint32(l0)+544)=b
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
*_i32(a,uint32(l0)+516)=1
t=0
D: *_i32(a,uint32(l0)+560)=t
*_i64(a,uint32(l0)+536)=549755813904
goto y
z:l=0
*_i64(a,uint32(l0)+528)=l
*_i64(a,uint32(l0)+520)=l
*_i64(a,uint32(l0)+512)=l
*_i64(a,uint32(l0)+544)=l
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
t=21320640
goto D
A:K= *_i32(a,uint32(l0)+560)
if K==0{goto C
}
goto B
i:N= *_i32(a,uint32(i))
f=N+8
goto j
k: *_i32(a,uint32(d)+32)=9368770
Fn13876(m,0,8726094,d+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
E:w=Fn13649(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w==0{goto b
}
c=w
goto f
l:v=0
Fn10898(m,v,8192,8574930,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(f)+8))
if R!=6{goto E
}
goto m
n:x= *_i32(a,uint32(c)+4)
if x&64!=0{goto e
}
V= *_i32(a,uint32(c))
y=V-1
*_i32(a,uint32(c))=y
if y!=0{goto e
}
if x&128!=0{goto F
}
Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e: *_i32(a,uint32(d)+8)=j
*_i32(a,uint32(d)+4)=136
*_i32(a,uint32(d))=9368770
Fn13876(m,0,9047161,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
F:Fn38023(m,c)
a=m.M
goto e
o:z=256
*_i32(a,uint32(d)+20)=z
*_i32(a,uint32(d)+16)=9368770
Fn10898(m,0,2,9072699,d+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=z
goto p
q:base.MemoryCopy(m,A,c+20,k)
goto r
s:Fn38023(m,c)
a=m.M
goto d
}
func Fn3249(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,a7,k,B,a8,C,a9,ba,ak,al,bb,D,E,c,bc,bd int32
var am,an,be,F,b,ao,G,bf,ap,bg,bh,H,bi,aq,ar,bj int32
var as,t,bk,bl,at,au,I,bm,av,J,aw,K,L,ax,ay,az int32
var bn,aA,d,bo,u,bp,bq,aB,l,br,v,bs,bt,aC,N,i int32
var bu,bv,aD,O,P,Q,aE,bw,aF,bx,R,r,by,S,T,U int32
var aG,aH,aI,V,aJ,W,aK,X,bz,e,aL,g,Y,h,aM,aN int32
var aO,n,Z,w,bA,o,aP,bB,bC,aQ,bD,aR,aa,ab,ac,ad int32
var aS,bE,ae,aT,af,j,s,bF,bG,aU,aV,bH,bI,aW,p,f int32
var bJ,bK,ag,aX,aY,aZ,bL,a0,a1,a2,bM,a3,a4,x,y,z int32
var A,bN int32
var bO,q,a5,ah,a6,ai int64
aj=0
a7=m.G0
k=a7-16
m.G0=k
*_i64(a,uint32(k)+8)=0
B= *_i32(a,uint32(l0)+28)
if uint32(B-5)<=4294967292{goto q
}
C=l0+48
a9=int32(*_u8(a,uint32(l0)+56))
if a9==6{goto r
}
ak=1
al=Fn11520(m,C,ak)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if al==0{a3=C
a4=ak
goto g
}
D=al
s:E=l0- -64
c= *_i32(a,uint32(D)+16)
bc=int32(*_u8(a,uint32(l0)+72))
if bc==6{goto t
}
am=2
an=Fn11520(m,E,am)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if an==0{a3=E
a4=am
goto g
}
F=an
u:b= *_i32(a,uint32(F)+16)
ao=9844351
if B==2{I=ao
goto e
}
G=l0+80
bf=int32(*_u8(a,uint32(l0)+88))
if bf==4{goto v
}
ap=3
bg=Fn11526(m,G,k+8,ap)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto h
}
x=G
y=9
z=ap
A=0
f:Fn11503(m,y,z,0,A,x)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
c:m.G0=k+16
return
q:Fn11502(m,2,4)
a=m.M
a8=m.ExcPending
if a8==0{x=aj
y=1
z=aj
A=0
goto f
}
a:return
g:x=a3
y=9
z=a4
A=4
goto f
r:ba= *_i32(a,uint32(C))
D=ba
goto s
t:bd= *_i32(a,uint32(E))
F=bd
goto u
e:q= *_i64(a,uint32(k)+8)
if uint64(q-2147483648)<18446744069414584321{goto i
}
if 0<=q{goto w
}
if uint64(0-q)<=uint64(base.I64_extend_i32_u(c)){goto j
}
i:Fn11511(m,3,9526658,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto c
h:if B!=4{I=ao
goto e
}
H=l0+96
bi=int32(*_u8(a,uint32(l0)+104))
if bi!=6{goto x
}
as= *_i32(a,uint32(H))
if as!=0{t=as
goto k
}
at=0
y:I=at+20
goto e
v:bO= *_i64(a,uint32(G))
*_i64(a,uint32(k)+8)=bO
goto h
l:x=H
y=9
z=au
A=16
goto f
k:bk= *_i32(a,uint32(t)+16)
bl=Fn37997(m,t+20)
a=m.M
if bk==bl{at=t
goto y
}
au=4
goto l
x:aq=4
ar=Fn11520(m,H,aq)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if ar!=0{t=ar
goto k
}
au=aq
goto l
j:av=20
J=F+av
aw=base.I32_wrap_i64(q)
K=D+av
if c!=0{goto z
}
A:ah=base.I64_extend_i32_s(c)
m:if ah<0{goto n
}
d=Fn11472(m,J,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if b!=0{goto B
}
C:l=Fn11472(m,K,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if c!=0{goto D
}
E:N=base.I32_wrap_i64(q>>63)&c+aw
i=l+N
switch b{case 0:f=i
goto b
case 1:goto F
default:}
aD=c-N
if uint32(aD)<uint32(b){goto G
}
O=l+c
if base.B2i32(1023<uint32(aD))&base.B2i32(9<=uint32(b))==0{goto H
}
X=0
bz=m.G0
e=bz-1024
m.G0=e
aL=b-1
if uint32(O-i)<=uint32(aL){goto I
}
g=b+1
Y= -1024
J:h=e+Y
*_i32(a,uint32(h+1052))=g
*_i32(a,uint32(h+1048))=g
*_i32(a,uint32(h+1044))=g
*_i32(a,uint32(h+1040))=g
*_i32(a,uint32(h+1036))=g
*_i32(a,uint32(h+1032))=g
*_i32(a,uint32(h+1028))=g
*_i32(a,uint32(h+1024))=g
aM=Y+32
if aM!=0{Y=aM
goto J
}
aN=3
aO=b&aN
if uint32(aN)<=uint32(aL){goto K
}
ab=X
L:ac=b-ab
ad=d+ab
aS=aO
M:bE=int32(*_u8(a,uint32(ad)))
*_i32(a,uint32(e+bE<<2))=ac
ae=1
aT=aS-ae
if aT!=0{ac=ac-ae
ad=ad+ae
aS=aT
goto M
}
N:af=O-b
if uint32(af)<uint32(i){goto O
}
j=i
P:s=0
Q:bF=int32(*_u8(a,uint32(d+s)))
bG=int32(*_u8(a,uint32(j+s)))
if bF!=bG{goto R
}
aU=s+1
if b!=aU{s=aU
goto Q
}
p=j
d:m.G0=e+1024
f=p
b:Fn11415(m,l)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn11415(m,d)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if f!=0{goto S
}
if b!=0{goto T
}
U:ai=base.I64_extend_i32_s(b)
o:if ai<0{goto n
}
*_i32(a,uint32(l1)+8)=2
goto c
w:if uint64(base.I64_extend_i32_u(c))<uint64(q){goto i
}
goto j
n:a1=0
a2=Fn3263(m,K,c,J,b,aw,a1,1,a1,I)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if 0<=a2{goto V
}
*_i32(a,uint32(l1)+8)=2
goto c
z:L=K
ax=c
W:a5= -1
ay=int32(*_i8(a,uint32(L)))
if ay<0{ah=a5
goto m
}
az=L+1
if ay==13{goto X
}
Y:aA=ax-1
if aA!=0{L=az
ax=aA
goto W
}
goto A
X:bn=int32(*_u8(a,uint32(az)))
if bn==10{ah=a5
goto m
}
goto Y
B:u=d
Z:bp=int32(*_u8(a,uint32(u)))
bq=int32(*_u8(a,uint32(bp)+uint32(_consts[10])))
*_u8(a,uint32(u))=uint8(bq)
aB=u+1
if uint32(aB)<uint32(d+b){u=aB
goto Z
}
goto C
D:v=l
aa:bs=int32(*_u8(a,uint32(v)))
bt=int32(*_u8(a,uint32(bs)+uint32(_consts[10])))
*_u8(a,uint32(v))=uint8(bt)
aC=v+1
if uint32(aC)<uint32(l+c){v=aC
goto aa
}
goto E
F:bu=int32(*_i8(a,uint32(d)))
bv=Fn37982(m,i,bu,c-N)
a=m.M
f=bv
goto b
G:f=0
goto b
H:P=O-b
if uint32(P)<uint32(i){goto ab
}
Q=1
aE=b-2
bw=int32(*_i8(a,uint32(d)))
aF=b-Q
bx=int32(*_u8(a,uint32(d+aF)))
R=i
ac:r=Fn37982(m,R,bw,P+Q-R)
a=m.M
if r==0{goto ad
}
by=int32(*_u8(a,uint32(r+aF)))
if by==bx{goto ae
}
af:aK=r+1
if uint32(aK)<=uint32(P){R=aK
goto ac
}
f=0
goto b
ab:f=0
goto b
ad:f=0
goto b
ae:S=0
if aE==S{W=S
goto p
}
T=d+Q
U=r+1
aG=aE
ag:aH=int32(*_u8(a,uint32(T)))
aI=int32(*_u8(a,uint32(U)))
if aH==aI{goto ah
}
W=aH-aI
p:if W==0{f=r
goto b
}
goto af
ah:V=1
aJ=aG-V
if aJ!=0{T=T+V
U=U+V
aG=aJ
goto ag
}
W=S
goto p
I:p=X
goto d
K:n=b
Z=X
ai:w=d+Z
bA=int32(*_u8(a,uint32(w)))
o=2
*_i32(a,uint32(e+bA<<(uint(o)%32)))=n
aP=1
bB=int32(*_u8(a,uint32(w+aP)))
*_i32(a,uint32(e+bB<<(uint(o)%32)))=n-aP
bC=int32(*_u8(a,uint32(w+o)))
*_i32(a,uint32(e+bC<<(uint(o)%32)))=n-o
aQ=3
bD=int32(*_u8(a,uint32(w+aQ)))
*_i32(a,uint32(e+bD<<(uint(o)%32)))=n-aQ
aR=4
aa=Z+aR
if b&-4!=aa{n=n-aR
Z=aa
goto ai
}
if aO==0{goto N
}
ab=aa
goto L
O:p=0
goto d
aj:p=aV
goto d
R:if b==s{goto ak
}
aV=0
if j==af{p=aV
goto d
}
bH=int32(*_u8(a,uint32(j+b)))
bI= *_i32(a,uint32(e+bH<<2))
aW=j+bI
if uint32(aW)<=uint32(af){j=aW
goto P
}
goto aj
ak:p=j
goto d
S: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f-l)
goto c
T:ag=J
aX=b
al:a6= -1
aY=int32(*_i8(a,uint32(ag)))
if aY<0{ai=a6
goto o
}
aZ=ag+1
if aY==13{goto am
}
an:a0=aX-1
if a0!=0{ag=aZ
aX=a0
goto al
}
goto U
am:bL=int32(*_u8(a,uint32(aZ)))
if bL==10{ai=a6
goto o
}
goto an
V: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(a2)
goto c
}
func Fn3390(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,b,r,P,Q,R,S,s,T,U,V,c,d,W int32
var g,h,t,X,Y,Z,aa,ab,ac,ad,u,ae,af,i,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,v,aq,j,ar,as,at,au,av int32
var aw,ax,ay,e,k,l,w,x,az,aA,aB,y,aC,z,A,B int32
var C,n,D,aD,E,f,aE,aF,aG,aH,F,aI,o,aJ,p,aK int32
var aL,aM,aN,aO,aP,aQ,q,G,aR,aS,aT,aU,aV,H,aW,aX int32
var I,J,aY,K int64
var aZ,a0 float64
_,_,_,_=ai,at,aM,aW
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
b=O-144
m.G0=b
*_i64(a,uint32(b)+128)=0
r=0
*_i32(a,uint32(b)+124)=r
Fn3096(m,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+28)
R=int32(*_u8(a,uint32(l0)+24))
S= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b)+20)=S
*_i32(a,uint32(b)+16)=b+124
*_i32(a,uint32(b)+24)=b+140
*_i32(a,uint32(b)+28)=b+128
if R==8{goto j
}
s=0
k:T=Fn11539(m,Q,s,8784320,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T== -1{goto e
}
V= *_i32(a,uint32(b)+124)
c= *_i32(a,uint32(V))
d=c-16
Fn3096(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=c-8
h= *_i32(a,uint32(g))
if h==0{goto l
}
I= *_i64(a,uint32(b)+128)
if I==0{goto m
}
ab=2
*_u16(a,uint32(b)+64)=uint16(ab)
*_i32(a,uint32(b)+60)=26254004
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=4294967295
*_i32(a,uint32(b)+44)=25842244
J=I-1
if 3<uint64(J){goto n
}
switch base.I32_wrap_i64(J)-1{case 0:goto f
case 1:goto g
case 2:goto o
default:}
ac= *_i32(a,uint32(b)+140)
Fn13640(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= *_i32(a,uint32(g))
ae= *_i32(a,uint32(b)+140)
af= *_i32(a,uint32(ae))
i=c-12
ag= *_i32(a,uint32(u))
ah= *_i32(a,uint32(ag)+48)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,u,af,b+60,b+44,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[12]))=ak
al= *_i32(a,uint32(i))
if al<=0{goto d
}
Fn3104(m,d,9062029)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:aW=Fn35521(m,b+60)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e:m.G0=b+144
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:s=l0+16
goto k
l:t=0
Fn13876(m,t,8656183,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
d:q=c-12
G=Fn3116(m,b+60,q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(q))
*(*int32)(unsafe.Add(a,_consts[12]))=aS
aT= *_i32(a,uint32(q))
if 0<aT{goto p
}
*_i32(a,uint32(l1))=G
aV= *_i32(a,uint32(G)+4)
if aV&64!=0{goto q
}
H=262
r: *_i32(a,uint32(l1)+8)=H
goto b
f:o= *_i32(a,uint32(b)+140)
aJ=int32(*_u8(a,uint32(o)+8))
if aJ==5{goto s
}
aY= *_i64(a,uint32(o))
K=aY
t:p=c-12
aK= *_i32(a,uint32(h))
aL= *_i32(a,uint32(aK)+60)
aM=m.T0[aL].(func(*base.Module,int32,int64,int32,int32,int32)int32)(m,h,K,b+60,b+44,p)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(p))
*(*int32)(unsafe.Add(a,_consts[12]))=aO
aP= *_i32(a,uint32(p))
if aP<=0{goto d
}
Fn3104(m,d,9062029)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:aH=int32(*_u8(a,uint32(l0)+24))
if aH==8{goto u
}
F=3
v:Fn11511(m,F,8494754,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
o:ay=int32(*_u8(a,uint32(l0)+24))
if ay==8{goto w
}
Fn11511(m,3,9080899,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
g:ao= *_i32(a,uint32(b)+140)
Fn13642(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
v= *_i32(a,uint32(g))
aq= *_i32(a,uint32(b)+140)
aZ= *_f64(a,uint32(aq))
j=c-12
ar= *_i32(a,uint32(v))
as= *_i32(a,uint32(ar)+36)
at=m.T0[as].(func(*base.Module,int32,float64,int32,int32,int32)int32)(m,v,aZ,b+60,b+44,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(j))
*(*int32)(unsafe.Add(a,_consts[12]))=av
aw= *_i32(a,uint32(j))
if aw<=0{goto d
}
Fn3104(m,d,9062029)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x: *_i64(a,uint32(b)+128)=3
an=2
*_u16(a,uint32(b)+64)=uint16(an)
*_i32(a,uint32(b)+60)=26254004
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=4294967295
*_i32(a,uint32(b)+44)=25842244
goto g
m:Y= *_i32(a,uint32(b)+140)
Z=int32(*_u8(a,uint32(Y)+8))
if Z!=4{goto x
}
*_i64(a,uint32(b)+128)=2
aa=2
*_u16(a,uint32(b)+64)=uint16(aa)
*_i32(a,uint32(b)+60)=26254004
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=4294967295
*_i32(a,uint32(b)+44)=25842244
goto f
w:e=b+40
k= *(*int32)(unsafe.Add(a,_consts[13]))
if k==0{goto y
}
l= *_i32(a,uint32(k)+12)
w=int32(*_u8(a,uint32(l)))
if w!=1{goto z
}
C=l
A:n= *_i32(a,uint32(C)+12)
if e!=0{goto B
}
C:if n==0{goto D
}
aD= *_i32(a,uint32(n)+4)
f=aD+20
c: *_i32(a,uint32(b))=f
aE= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+4)=aE
Fn11511(m,2,9082163,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
h:E=9844351
*_i32(a,uint32(e))=E
f=E
goto c
y:if e!=0{goto h
}
f=9844351
goto c
E:if e!=0{goto h
}
f=9844351
goto c
z:x= *_i32(a,uint32(k))
az=int32(*_u8(a,uint32(x)+24))
if az&252==204{goto F
}
z=l
A=w
G:B=1
if uint32(B)<uint32((A-B)&255){goto E
}
C=z
goto A
F:aA= *(*int32)(unsafe.Add(a,_consts[14]))
aB= *_i32(a,uint32(x)+16)
y= *_i32(a,uint32(aA+aB<<2))
aC=int32(*_u8(a,uint32(y)))
z=y
A=aC
goto G
B:if n!=0{goto H
}
D=9844351
I: *_i32(a,uint32(e))=D
goto C
H:D=9362338
goto I
D:f=9844351
goto c
u:F=2
goto v
s:a0= *_f64(a,uint32(o))
K=base.I64_trunc_sat_f64_s(a0)
goto t
p:Fn3104(m,d,9370461)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:H=6
goto r
}
func Fn4220(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var V,W,X,y,z,k,l,A,f,Y,B,Z,C,n,D,E int32
var o,p,F,g,aa,G,ab,H,q,I,J,r,s,K,h,ac int32
var L,ad,N,t,O,ae,af,ag,ah,d,P,Q,ai,aj,ak,al int32
var u,am,an,ao,R,ap,aq,v,ar,as,c,at,S,w,x,T int32
var i,au,j,av,aw,ax,ay,U,b,az int32
var e int64
V=m.G0
W=m.G4
if V-W<65536{goto d
}
X=m.G0
m.G0=X-32
y=int32(*_u8(a,uint32(l1)))
switch y-45{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,16:goto f
case 15:goto g
case 17:goto h
default:}
if y==0{goto i
}
f: *_i32(a,uint32(l0))=3143
U=l1
j:b=U
a:az=m.G0
m.G0=az+32
return b
d:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
i:ae=int32(*_u8(a,uint32(l0)+128))
if ae==1{goto l
}
S= *_i32(a,uint32(l0)+72)
w= *_i32(a,uint32(l0)+68)
if uint32(S)<uint32(w+3){goto m
}
j=w
n:av=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
*_u8(a,uint32(j)+2)=uint8(av)
aw=int32(*(*uint16)(unsafe.Add(a,_consts[16])))
*_u16(a,uint32(j))=uint16(aw)
*_i32(a,uint32(l0)+68)=j+3
ax= *_i32(a,uint32(l0)+44)
Fn3912(m,ax,l1,45)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l0))=3143
b=l1+1
goto a
o: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
h:J= *_i32(a,uint32(l0)+72)
r= *_i32(a,uint32(l0)+68)
if uint32(J)<uint32(r+1){goto r
}
N=62
t=r
s: *_u8(a,uint32(t))=uint8(N)
*_i32(a,uint32(l0))=3130
O=1
*_i32(a,uint32(l0)+68)=t+O
b=l1+O
goto a
g:E= *_i32(a,uint32(l0)+72)
o= *_i32(a,uint32(l0)+68)
if uint32(E)<uint32(o+1){goto t
}
H=60
q=o
u: *_u8(a,uint32(q))=uint8(H)
*_i32(a,uint32(l0))=3145
I=1
*_i32(a,uint32(l0)+68)=q+I
b=l1+I
goto a
e:z= *_i32(a,uint32(l0)+72)
k= *_i32(a,uint32(l0)+68)
if uint32(z)<uint32(k+1){goto v
}
C=45
n=k
w: *_u8(a,uint32(n))=uint8(C)
D=1
*_i32(a,uint32(l0)+68)=n+D
b=l1+D
goto a
v:l= *_i32(a,uint32(l0)+64)
A=z-l+4097
f=Fn4328(m,l,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto q
}
*_i32(a,uint32(l0)+72)=f+A
B=f+(k-l)
*_i32(a,uint32(l0)+68)=B
Z=int32(*_u8(a,uint32(l1)))
C=Z
n=B
goto w
b:return 0
t:p= *_i32(a,uint32(l0)+64)
F=E-p+4097
g=Fn4328(m,p,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto p
}
*_i32(a,uint32(l0)+72)=g+F
G=g+(o-p)
*_i32(a,uint32(l0)+68)=G
ab=int32(*_u8(a,uint32(l1)))
H=ab
q=G
goto u
r:s= *_i32(a,uint32(l0)+64)
K=J-s+4097
h=Fn4328(m,s,K)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto o
}
*_i32(a,uint32(l0)+72)=h+K
L=h+(r-s)
*_i32(a,uint32(l0)+68)=L
ad=int32(*_u8(a,uint32(l1)))
N=ad
t=L
goto s
l:af= *_i32(a,uint32(l0)+44)
ag= *_i32(a,uint32(l0)+80)
Fn3912(m,af,ag,15)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
d= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d)+40)=2
P= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=P
Q= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(d)+20)=Q
ai= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=ai
if Q==P{c=d
goto c
}
aj=int32(*_u8(a,uint32(l0)+120))
if aj&16==0{goto x
}
u=d
y:am=int32(*_u8(a,uint32(u)+44))
if am&1!=0{goto z
}
R=u
A:ap= *_i32(a,uint32(l0)+12)
aq= *_i32(a,uint32(l0)+8)
v=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,l0,R,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(l0)+32)=v
if v!=0{c=v
goto c
}
as= *_i32(a,uint32(l0)+124)
if as!=0{U=l2
goto j
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto a
c:e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
at= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=at
b=l2
goto a
x:Fn4163(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
al= *_i32(a,uint32(l0)+32)
u=al
goto y
z:Fn4164(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao= *_i32(a,uint32(l0)+32)
R=ao
goto A
m:x= *_i32(a,uint32(l0)+64)
T=S-x+4099
i=Fn4328(m,x,T)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l0)+64)=i
if i==0{goto k
}
*_i32(a,uint32(l0)+72)=i+T
j=i+(w-x)
goto n
}
func Fn4259(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,i,v,q,w,r,f,x,y,c,g,z,A,B,C,b int32
var D,E,F,G,d,H,I,J,K,j,s,k,e,L,N,t int32
var u,O,P,Q,l,n,R,S,T,U,h,o,V,W,X,Y int32
var Z int32
p= *_i32(a,uint32(l0)+72)
i= *_i32(a,uint32(l0)+64)
v= *_i32(a,uint32(l0)+100)
q=i+v
if uint32(p)<uint32(q+4){goto h
}
c=q
i:g= *_i32(a,uint32(l0)+112)
if g==0{goto j
}
if 1114111<uint32(g){goto k
}
if g&2095104==55296{goto l
}
if uint32(g-64976)<=31{goto m
}
b=g
n:if b<=589821{goto o
}
if b<=851965{goto p
}
if b<=983037{goto q
}
if uint32(b-983038)<2{goto a
}
if uint32(b-1114110)<2{goto a
}
if 1<uint32(b-1048574){d=b
goto b
}
a:D= *_i32(a,uint32(l0)+44)
E= *_i32(a,uint32(l0)+52)
Fn3912(m,D,E,35)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
G= *_i32(a,uint32(l0)+112)
d=G
b:if uint32(d)<=31{goto r
}
if 32<uint32(d-127){j=d
goto s
}
f:H= *_i32(a,uint32(l0)+44)
I= *_i32(a,uint32(l0)+52)
Fn3912(m,H,I,7)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
K= *_i32(a,uint32(l0)+112)
j=K
s:if 159<uint32(j){e=j
goto g
}
s=j
t:k= *_i32(a,uint32(s<<2)+uint32(_consts[17]))
*_i32(a,uint32(l0)+112)=k
if 127<uint32(k){e=k
goto g
}
*_u8(a,uint32(c))=uint8(k)
h=1
d: *_i32(a,uint32(l0)+68)=h+c
return l1
h:w= *_i32(a,uint32(l0)+68)
r=p-i+4100
f=Fn4328(m,i,r)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto u
}
*_i32(a,uint32(l0)+72)=f+r
*_i32(a,uint32(l0)+68)=f+(w-i)
y= *_i32(a,uint32(l0)+100)
c=f+y
goto i
c:return 0
u: *_i32(a,uint32(l0)+124)=2
return l2
e:V= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(l0)+52)
Fn3912(m,V,W,o)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
Y=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
*_u8(a,uint32(c)+2)=uint8(Y)
Z=int32(*(*uint16)(unsafe.Add(a,_consts[16])))
*_u16(a,uint32(c))=uint16(Z)
*_i32(a,uint32(l0)+68)=c+3
return l1
j:o=38
goto e
k:o=5
goto e
l:o=39
goto e
m:z= *_i32(a,uint32(l0)+44)
A= *_i32(a,uint32(l0)+52)
Fn3912(m,z,A,35)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l0)+112)
b=C
goto n
o:if b<=327677{goto v
}
if b<=458749{goto w
}
if uint32(b-458750)<2{goto a
}
if uint32(b-524286)<2{goto a
}
d=b
goto b
v:if b<=196605{goto x
}
if uint32(b-196606)<2{goto a
}
if uint32(b-262142)<2{goto a
}
d=b
goto b
x:if uint32(b-65534)<2{goto a
}
if uint32(b-131070)<2{goto a
}
d=b
goto b
w:if uint32(b-327678)<2{goto a
}
if uint32(b-393214)<2{goto a
}
d=b
goto b
p:if b<=720893{goto y
}
if uint32(b-720894)<2{goto a
}
if uint32(b-786430)<2{goto a
}
d=b
goto b
y:if uint32(b-589822)<2{goto a
}
if uint32(b-655358)<2{goto a
}
d=b
goto b
q:if uint32(b-851966)<2{goto a
}
if uint32(b-917502)<2{goto a
}
d=b
goto b
g:if uint32(e)<=2047{goto z
}
if uint32(e)<=65535{goto A
}
if 2097151<uint32(e){h=0
goto d
}
l=63
n=128
R=e&l|n
*_u8(a,uint32(c)+3)=uint8(R)
S=int32(uint32(e)>>18)|240
*_u8(a,uint32(c))=uint8(S)
T=int32(uint32(e)>>6)&l|n
*_u8(a,uint32(c)+2)=uint8(T)
U=int32(uint32(e)>>12)&l|n
*_u8(a,uint32(c)+1)=uint8(U)
h=4
goto d
r:if 12<uint32(d){goto f
}
if int32(1)<<(uint(d)%32)&5632==0{goto f
}
s=d
goto t
z:L=e&63|128
*_u8(a,uint32(c)+1)=uint8(L)
N=int32(uint32(e)>>6)|192
*_u8(a,uint32(c))=uint8(N)
h=2
goto d
A:t=63
u=128
O=e&t|u
*_u8(a,uint32(c)+2)=uint8(O)
P=int32(uint32(e)>>12)|224
*_u8(a,uint32(c))=uint8(P)
Q=int32(uint32(e)>>6)&t|u
*_u8(a,uint32(c)+1)=uint8(Q)
h=3
goto d
}
func Fn4601(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,j,t,e,d,k,u,g,v,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,K,l,L,h,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,f,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,n int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,c,aE,i,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,o,aR,aS,aT,aU,aV,aW int32
var aX,aY,b,p,aZ int32
q=m.G0
r=m.G4
if q-r<65536{goto k
}
s=m.G0
m.G0=s-32
if uint32(l0)<=1119{e=l0<<1+22603168
goto e
}
if l0==8254{k=126
goto l
}
if uint32(l0+-8192)<=4351{e=l0<<1+22589024
goto e
}
if uint32(l0-19968)<=20991{e=l0<<1+22574176
goto e
}
j= *(*int32)(unsafe.Add(a,_consts[18]))
if l0<j{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[19]))
if t<=l0{goto f
}
e=(l0-j)<<1+22656096
e:d=int32(*_u16(a,uint32(e)))
if d!=0{goto m
}
f:if 65292<l0{goto n
}
if l0==0{goto o
}
if l0!=165{goto p
}
k=92
l:u=int32(*_u8(a,uint32(l1)+29))
if u<<8!=1024{goto q
}
r: *_i32(a,uint32(l1)+28)=1024
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,k,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<=J{goto d
}
g:b= -1
b:p=b
s:aZ=m.G0
m.G0=aZ+32
return p
k:base.Wasm_trap_unreachable()
for{}
d:p=0
goto s
c:aE=int32(*_u8(a,uint32(l1)+29))
if aE<<8!=512{goto t
}
h: *_i32(a,uint32(l1)+28)=512
o= -1
aR= *_i32(a,uint32(l1)+24)
aS= *_i32(a,uint32(l1)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8)&127,aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT<0{b=o
goto b
}
aV= *_i32(a,uint32(l1)+24)
aW= *_i32(a,uint32(l1)+16)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,c&127,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX<0{b=o
goto b
}
goto d
u:c=8514
goto c
i:aC=Fn4752(m,l0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if 0<=aC{goto d
}
goto g
p:if l0==8741{goto u
}
goto i
v:if uint32(d)<=32895{c=d
goto c
}
ad=int32(*_u8(a,uint32(l1)+29))
if ad<<8!=768{goto w
}
x: *_i32(a,uint32(l1)+28)=768
n= -1
au= *_i32(a,uint32(l1)+24)
av= *_i32(a,uint32(l1)+16)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,int32(uint32(d)>>8)&127,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{b=n
goto b
}
ay= *_i32(a,uint32(l1)+24)
az= *_i32(a,uint32(l1)+16)
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,d&127,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<0{b=n
goto b
}
goto d
j:L=int32(*_u8(a,uint32(l1)+29))
if L!=0{goto y
}
z: *_i32(a,uint32(l1)+28)=0
Z= *_i32(a,uint32(l1)+24)
aa= *_i32(a,uint32(l1)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,l,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<=ab{goto d
}
goto g
m:if 127<uint32(d){goto v
}
l=d
goto j
n:switch l0-65504{case 0:goto A
case 1:goto B
case 2:goto C
default:}
if l0!=65293{goto D
}
c=8541
goto c
o:l=l0
goto j
q:g= -1
v= *_i32(a,uint32(l1)+24)
w= *_i32(a,uint32(l1)+16)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,27,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{b=g
goto b
}
z= *_i32(a,uint32(l1)+24)
A= *_i32(a,uint32(l1)+16)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,40,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{b=g
goto b
}
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,74,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{b=g
goto b
}
goto r
a:return 0
C:c=8780
goto c
B:c=8562
goto c
A:c=8561
goto c
D:if l0==65340{c=8512
goto c
}
goto i
y:h= -1
N= *_i32(a,uint32(l1)+24)
O= *_i32(a,uint32(l1)+16)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,27,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<0{b=h
goto b
}
R= *_i32(a,uint32(l1)+24)
S= *_i32(a,uint32(l1)+16)
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,40,R)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<0{b=h
goto b
}
V= *_i32(a,uint32(l1)+24)
W= *_i32(a,uint32(l1)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,66,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<0{b=h
goto b
}
goto z
w:f= -1
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+16)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,27,ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{b=f
goto b
}
ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,36,ai)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<0{b=f
goto b
}
am= *_i32(a,uint32(l1)+24)
an= *_i32(a,uint32(l1)+16)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,40,am)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<0{b=f
goto b
}
aq= *_i32(a,uint32(l1)+24)
ar= *_i32(a,uint32(l1)+16)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,68,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as<0{b=f
goto b
}
goto x
t:i= -1
aF= *_i32(a,uint32(l1)+24)
aG= *_i32(a,uint32(l1)+16)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,27,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<0{b=i
goto b
}
aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+16)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,36,aJ)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{b=i
goto b
}
aN= *_i32(a,uint32(l1)+24)
aO= *_i32(a,uint32(l1)+16)
aP=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,66,aN)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<0{b=i
goto b
}
goto h
goto h
}
func Fn4693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aH,aa,ab,h,p,ac,K,ad,L,N,O,ae,af,s,ag,B int32
var j,t,C,ah,ai,aj,i,q,ak,P,al,Q,R,aI,am,u int32
var an,D,k,v,E,ao,F,r,f,S,ap,aq,w,ar,as,at int32
var T,au,U,V,aJ,av,x,aw,G,l,y,H,ax,ay,g,n int32
var az,aA,aB,W,aC,X,Y,Z,aD,aE,z,aF,I,o,A,J int32
var aG,c,b,d,e int32
aH= *_i32(a,uint32(l4))
switch aH-1{case 0:goto g
case 1:goto h
default:}
F= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l1))
if uint32(r)<4{goto f
}
f=F+4
S= *_i32(a,uint32(F))
ap=8
aq=int32(uint32((S^base.I32_rotr(S,int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(S,ap)
if aq!=65279{goto i
}
*_i32(a,uint32(l0))=f
ay=r-4
*_i32(a,uint32(l1))=ay
g=f
n=ay
j: *_i32(a,uint32(l4))=1
az=0
aA=base.B2i32(l3!=az)
aB=n& -4
W=g+aB
if l3==az{goto k
}
if aB==0{o=l2
A=g
J=aA
goto b
}
aC=l2+l3<<2
X=l2
Y=g
l:Z= *_i32(a,uint32(Y))
aD=8
*_i32(a,uint32(X))=int32(uint32((Z^base.I32_rotr(Z,int32(16)))&-16711936)>>(uint(aD)%32))^base.I32_rotr(Z,aD)
aE=4
z=X+aE
aF=base.B2i32(uint32(z)<uint32(aC))
I=Y+aE
if uint32(W)<=uint32(I){o=z
A=I
J=aF
goto b
}
if uint32(z)<uint32(aC){X=z
Y=I
goto l
}
o=z
A=I
J=aF
b:if A!=W{c=o
b=A
d=g
e=n
goto a
}
aG=0
if J&base.B2i32(n&3!=aG)==aG{goto m
}
*_i32(a,uint32(o))= -1
c=o+4
b=g+n
d=g
e=n
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=d+e-b
return(c-l2)>>2
h:ai=0
aj=base.B2i32(l3!=ai)
i= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l1))
ak=q& -4
P=i+ak
if l3==ai{goto n
}
if ak==0{k=l2
v=i
E=aj
goto c
}
al=l2+l3<<2
Q=l2
R=i
o:aI= *_i32(a,uint32(R))
*_i32(a,uint32(Q))=aI
am=4
u=Q+am
an=base.B2i32(uint32(u)<uint32(al))
D=R+am
if uint32(P)<=uint32(D){k=u
v=D
E=an
goto c
}
if uint32(u)<uint32(al){Q=u
R=D
goto o
}
k=u
v=D
E=an
c:if v!=P{c=k
b=v
d=i
e=q
goto a
}
ao=0
if E&base.B2i32(q&3!=ao)==ao{goto p
}
*_i32(a,uint32(k))= -1
c=k+4
b=i+q
d=i
e=q
goto a
g:aa=0
ab=base.B2i32(l3!=aa)
h= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l1))
ac=p& -4
K=h+ac
if l3==aa{goto q
}
if ac==0{j=l2
t=h
C=ab
goto d
}
ad=l2+l3<<2
L=l2
N=h
r:O= *_i32(a,uint32(N))
ae=8
*_i32(a,uint32(L))=int32(uint32((O^base.I32_rotr(O,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(O,ae)
af=4
s=L+af
ag=base.B2i32(uint32(s)<uint32(ad))
B=N+af
if uint32(K)<=uint32(B){j=s
t=B
C=ag
goto d
}
if uint32(s)<uint32(ad){L=s
N=B
goto r
}
j=s
t=B
C=ag
d:if t!=K{c=j
b=t
d=h
e=p
goto a
}
ah=0
if C&base.B2i32(p&3!=ah)==ah{goto s
}
*_i32(a,uint32(j))= -1
c=j+4
b=h+p
d=h
e=p
goto a
q:j=l2
t=h
C=ab
goto d
s:c=j
b=K
d=h
e=p
goto a
n:k=l2
v=i
E=aj
goto c
p:c=k
b=P
d=i
e=q
goto a
f:g=F
n=r
goto j
i:if aq!= -131072{goto f
}
*_i32(a,uint32(l0))=f
*_i32(a,uint32(l4))=2
w=r-4
*_i32(a,uint32(l1))=w
ar=0
as=base.B2i32(l3!=ar)
at=w& -4
T=f+at
if l3==ar{goto t
}
if at==0{l=l2
y=f
H=as
goto e
}
au=l2+l3<<2
U=l2
V=f
u:aJ= *_i32(a,uint32(V))
*_i32(a,uint32(U))=aJ
av=4
x=U+av
aw=base.B2i32(uint32(x)<uint32(au))
G=V+av
if uint32(T)<=uint32(G){l=x
y=G
H=aw
goto e
}
if uint32(x)<uint32(au){U=x
V=G
goto u
}
l=x
y=G
H=aw
e:if y!=T{c=l
b=y
d=f
e=w
goto a
}
ax=0
if H&base.B2i32(r&3!=ax)==ax{goto v
}
*_i32(a,uint32(l))= -1
c=l+4
b=r+F
d=f
e=w
goto a
t:l=l2
y=f
H=as
goto e
v:c=l
b=T
d=f
e=w
goto a
k:o=l2
A=g
J=aA
goto b
m:c=o
b=W
d=g
e=n
goto a
}
func Fn4810(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,aw,c,k,ax,p,ay,az,C,D,aA,E,aB,q,aC,aD int32
var F,G,aE,d,r,aF,H,aG,aH,I,J,K,L,N,O,P int32
var aI,l,s,aJ,aK,Q,R,aL,n,t,aM,S,aN,aO,T,U int32
var V,b,f,u,g,W,X,aP,v,Y,Z,aa,o,ab,ac,aQ int32
var i,aR,aS,w,aT,aU,ad,aV,aW,h,x,ae,af,y,aX,ag int32
var ah,aY,j,ai,aj,ak,aZ,a0,a1,a2,a3,z,al,A,am,a4 int32
var B,an,ao,ap,aq,ar,as,at,au,av,a5 int32
var a6,a7,a8,a9,ba int64
e=0
aw=m.G0
c=aw-16
m.G0=c
*_i64(a,uint32(c))=0
k= *_i32(a,uint32(l0)+28)
if l2!=0{goto p
}
if uint32(k-3)<=4294967293{goto q
}
q=l0+48
aC=int32(*_u8(a,uint32(l0)+56))
if aC==6{goto r
}
F=1
G=Fn11520(m,q,F)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if G!=0{d=G
goto g
}
I=q
J=F
K=4
s:L=9
N=I
O=K
P=J
t:Fn11503(m,L,P,0,O,N)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:m.G0=c+16
return
h:Fn11503(m,av,au,0,at,as)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
i:as=ap
at=ar
au=aq
av=9
goto h
j:ap=an
aq=ao
ar=4
goto i
c:u= *_i32(a,uint32(l0)+16)
g=u-16
W= *_i32(a,uint32(g))
if W==0{goto u
}
if W!=0{}
v=u-8
*_i64(a,uint32(v))=0
Y= *_i32(a,uint32(b)+16)
if Y==0{goto d
}
Z=250
aa= *_i32(a,uint32(g))
o=c+12
if aa==0{goto v
}
if o!=0{goto w
}
x:ac= *_i32(a,uint32(aa)+544)
if ac==0{goto y
}
aQ=Fn1794(m,ac)
a=m.M
i=aQ
f:aR= *_i32(a,uint32(c)+12)
if aR!=0{w=Z
goto k
}
if i==0{w=Z
goto k
}
aS=Fn37997(m,i)
a=m.M
w=250-aS
k:if uint32(w)<uint32(Y){goto d
}
aT= *_i32(a,uint32(g))
a7=Fn36448(m,aT,18)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if a7==0{goto z
}
ah= *_i32(a,uint32(b)+16)
aY=Fn37982(m,b+20,10,ah)
a=m.M
if aY==0{j=ah
goto e
}
d: *_i32(a,uint32(v))=33
*_i32(a,uint32(l1)+8)=2
goto b
l:a6= *_i64(a,uint32(T))
*_i64(a,uint32(c))=a6
b=U
f=V
goto c
m:s=l0- -64
aJ=int32(*_u8(a,uint32(l0)+72))
if aJ==6{goto A
}
Q=2
R=Fn11520(m,s,Q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if R==0{an=s
ao=Q
goto j
}
n=R
B:if k==2{b=n
f=l
goto c
}
t=l0+80
aM=int32(*_u8(a,uint32(l0)+88))
if aM==4{T=t
U=n
V=l
goto l
}
S=3
aN=Fn11526(m,t,c,S)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{b=n
f=l
goto c
}
ap=t
aq=S
ar=0
goto i
p:if k&-2!=2{goto C
}
p=l0+48
ay=int32(*_u8(a,uint32(l0)+56))
if ay==6{goto D
}
C=1
D=Fn11520(m,p,C)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if D!=0{l=D
goto m
}
an=p
ao=C
goto j
C:Fn11502(m,2,3)
a=m.M
ax=m.ExcPending
if ax==0{as=e
at=e
au=e
av=1
goto h
}
a:return
D:az= *_i32(a,uint32(p))
l=az
goto m
q:E=1
Fn11502(m,E,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
L=E
N=e
O=e
P=e
goto t
g:if k==1{goto E
}
r=l0- -64
aF=int32(*_u8(a,uint32(l0)+72))
if aF==4{goto F
}
H=2
aG=Fn11526(m,r,c,H)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{b=d
f=d
goto c
}
I=r
J=H
K=0
goto s
r:aD= *_i32(a,uint32(q))
d=aD
goto g
E:b=d
f=d
goto c
F:T=r
U=d
V=d
goto l
A:aK= *_i32(a,uint32(s))
n=aK
goto B
u:X=0
Fn13876(m,X,9058008,X)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
e:ai=u-4
aj= *_i32(a,uint32(g))
if l2!=0{goto G
}
ba= *_i64(a,uint32(c))
a2=Fn36453(m,aj,b+20,j,ba)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
z=a2
H: *_i32(a,uint32(ai))=0
*_i32(a,uint32(v))=z
switch z{case 0,15,21,22,24,32:goto I
default:}
al= *_i32(a,uint32(g))
A=0
if al==A{B=A
goto n
}
am= *_i32(a,uint32(al)+540)
if am==0{B=A
goto n
}
a4= *_i32(a,uint32(am)+24)
B=a4
n: *_i32(a,uint32(ai))=B
*_i32(a,uint32(l1)+8)=2
goto b
o:j=0
goto e
J:i=ab
goto f
v:ab=0
if o==ab{goto J
}
*_i32(a,uint32(o))=38
i=0
goto f
w: *_i32(a,uint32(o))=0
goto x
y:i=0
goto f
z:ad=b+20
aV= *_i32(a,uint32(g))
a8=Fn36448(m,aV,13)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
h= *_i32(a,uint32(b)+16)
if a8!=0{goto K
}
if h==0{goto o
}
x=0
L:ae=int32(*_i8(a,uint32(x+ad)))
if ae==32{goto d
}
if 4294967291<=uint32(ae-14){goto d
}
af=x+1
if af!=h{x=af
goto L
}
j=h
goto e
M:y=0
N:aX=int32(*_i8(a,uint32(y+ad)))
if 94<=uint32(aX-33){goto d
}
ag=y+1
if ag!=h{y=ag
goto N
}
j=h
goto e
K:if h!=0{goto M
}
goto o
G:ak=20
aZ= *_i32(a,uint32(f)+16)
a9= *_i64(a,uint32(c))
a0=Fn36454(m,aj,f+ak,aZ,b+ak,j,a9)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
z=a0
goto H
I: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5191(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Q,R,S,d,s,T,t,U,V,b,e,u,W,v,X,Y int32
var h,Z,f,aa,w,ab,ac,p,i,ad,x,j,y,ae,z,af int32
var A,ag,k,ah,g,ai,B,aj,ak,q,l,al,C,n,D,am int32
var E,an,F,ao,c,G,ap,H,aq,ar,I,as,J,K,o,L int32
var N,at,au,r,O,P,av,aw,ax,ay,az,aA,aB,aC,aD int32
Q=m.G0
R=m.G4
if Q-R<65536{goto g
}
S=m.G0
m.G0=S-32
d= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1)+316)
if uint32(s)<=uint32(d){goto h
}
i:t= *(*int32)(unsafe.Add(a,_consts[20]))
U= *_i32(a,uint32(t)+152)
if uint32(U)<=uint32(d){goto j
}
k:b=l2+d
*_i32(a,uint32(l0))=b
e= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(l1)+316)
if uint32(u)<=uint32(e){goto l
}
m:v= *(*int32)(unsafe.Add(a,_consts[20]))
X= *_i32(a,uint32(v)+152)
if uint32(X)<=uint32(e){goto n
}
o: *_i32(a,uint32(b)+20)=e+l2
h= *_i32(a,uint32(b)+8)
if h==0{goto c
}
if h&1!=0{goto p
}
j=h+l2
*_i32(a,uint32(b)+8)=j
y= *_i32(a,uint32(j)+4)
ae=int32(*_u8(a,uint32(l1)+296))
if ae==0{goto q
}
*_i32(a,uint32(j)+4)=y|64
z= *_i32(a,uint32(b)+8)
af= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=af& -257
r:A= *_i32(a,uint32(b)+8)
ag= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=ag& -33
c:k= *_i32(a,uint32(b)+12)
if k==0{goto d
}
if k&1!=0{goto s
}
n=k+l2
*_i32(a,uint32(b)+12)=n
D= *_i32(a,uint32(n)+4)
am=int32(*_u8(a,uint32(l1)+296))
if am==0{goto t
}
*_i32(a,uint32(n)+4)=D|64
E= *_i32(a,uint32(b)+12)
an= *_i32(a,uint32(E)+4)
*_i32(a,uint32(E)+4)=an& -257
u:F= *_i32(a,uint32(b)+12)
ao= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=ao& -33
d:c= *_i32(a,uint32(b)+16)
if c==0{goto e
}
G= *_i32(a,uint32(l1)+316)
if uint32(G)<=uint32(c){goto v
}
w:H= *(*int32)(unsafe.Add(a,_consts[20]))
aq= *_i32(a,uint32(H)+152)
if uint32(aq)<=uint32(c){goto x
}
y:I=c+l2
*_i32(a,uint32(b)+16)=I
Fn5179(m,I,l1,l2,3893,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:J= *_i32(a,uint32(b)+32)
if J!=0{goto z
}
A:K= *_i32(a,uint32(b)+36)
if K==0{goto f
}
o=K+l2
*_i32(a,uint32(b)+36)=o
L= *_i32(a,uint32(o))
if L!=0{goto B
}
r=o
C:O= *_i32(a,uint32(r)+4)
if O==0{goto f
}
P=l2+O
*_i32(a,uint32(r)+4)=P
Fn5181(m,P,l1,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:Fn5192(m,b+24,l1,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:aD=m.G0
m.G0=aD+32
return
g:base.Wasm_trap_unreachable()
for{}
D:Fn5231(m,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *(*int32)(unsafe.Add(a,_consts[21]))
Fn14365(m,aB,-1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:Fn5231(m,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[21]))
Fn14365(m,ay,-1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:T= *_i32(a,uint32(l1)+320)
if uint32(d)<=uint32(s+T){goto b
}
goto i
j:V= *_i32(a,uint32(t)+156)
if uint32(d)<uint32(V){goto b
}
goto k
l:W= *_i32(a,uint32(l1)+320)
if uint32(e)<=uint32(u+W){goto b
}
goto m
n:Y= *_i32(a,uint32(v)+156)
if uint32(e)<uint32(Y){goto b
}
goto o
p:Z= *(*int32)(unsafe.Add(a,_consts[22]))
f=Z+h&-2
aa=int32(*_u8(a,uint32(l1)+296))
if aa!=0{goto F
}
w=Fn5233(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if f==w{goto G
}
x=w
H: *_i32(a,uint32(b)+8)=x
goto c
F: *_i32(a,uint32(b)+8)=f
goto c
a:return
G:ac= *_i32(a,uint32(f)+16)
p=ac+21
i=Fn5217(m,p)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i==0{goto E
}
if p!=0{goto I
}
J: *_i64(a,uint32(i))=2018634629121
x=i
goto H
I:base.MemoryCopy(m,i,f,p)
goto J
q: *_i32(a,uint32(j)+4)=y|320
goto r
s:ah= *(*int32)(unsafe.Add(a,_consts[22]))
g=ah+k&-2
ai=int32(*_u8(a,uint32(l1)+296))
if ai!=0{goto K
}
B=Fn5233(m,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if g==B{goto L
}
C=B
M: *_i32(a,uint32(b)+12)=C
goto d
K: *_i32(a,uint32(b)+12)=g
goto d
L:ak= *_i32(a,uint32(g)+16)
q=ak+21
l=Fn5217(m,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if l==0{goto D
}
if q!=0{goto N
}
O: *_i64(a,uint32(l))=2018634629121
C=l
goto M
N:base.MemoryCopy(m,l,g,q)
goto O
t: *_i32(a,uint32(n)+4)=D|320
goto u
v:ap= *_i32(a,uint32(l1)+320)
if uint32(c)<=uint32(G+ap){goto e
}
goto w
x:ar= *_i32(a,uint32(H)+156)
if uint32(c)<uint32(ar){goto e
}
goto y
z: *_i32(a,uint32(b)+32)=J+l2
goto A
B:N=l2+L
*_i32(a,uint32(o))=N
Fn5181(m,N,l1,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+36)
r=au
goto C
}
func Fn5688(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var al,e,b,I,f,J,c,am,p,an,j,ao,q,ap,K,L int32
var r,N,s,aq,t,ar,as,O,at,P,Q,R,au,k,av,aw int32
var l,u,S,v,ax,w,ay,az,T,aA,U,V,W,aB,g,aC int32
var d,aD,aE,X,Y,n,aF,x,aG,Z,aa,y,aH,z,aI,A int32
var aJ,aK,aL,h,ab,aM,ac,B,aN,aO,aP,ad,aQ,ae,af,aR int32
var o,aS,aT,C,aU,D,aV,E,aW,aX,aY,i,ag,aZ,ah,F int32
var G,a0,a1,a2,ai,a3,aj,ak,a4,H int32
_,_,_,_,_,_=ar,ay,aJ,aO,aW,a1
al=m.G0
e=al-32
m.G0=e
b=l2+20
I= *_i32(a,uint32(l2)+16)
f=Fn37982(m,b,46,I)
a=m.M
J=f-b
if f!=0{goto g
}
c=I
h:if uint32(c)<3{goto b
}
am=int32(*_u8(a,uint32(b)))
if am!=34{goto b
}
p=c-1
an=int32(*_u8(a,uint32(b+p)))
if an!=34{goto b
}
j=1
i:ao=int32(*_u8(a,uint32(j+b)))
if ao==34{goto j
}
K=j
k:L=K+1
if uint32(L)<uint32(p){j=L
goto i
}
r= *_i32(a,uint32(l0))
if r!=0{goto l
}
t=c
m:ar=Fn13743(m,l0,t,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
O= *_i32(a,uint32(l0))
at= *_i32(a,uint32(O)+16)
P=t
Q=O
R=at
n:if c!=0{goto o
}
p:au= *_i32(a,uint32(l0))
*_i32(a,uint32(au)+16)=P
if f!=0{goto e
}
d:H=0
f:m.G0=e+32
return H
e:g=f+1
aC= *_i32(a,uint32(l2)+16)
d=aC+(J^ -1)
if uint32(d)<3{goto c
}
aD=int32(*_u8(a,uint32(g)))
if aD!=34{goto c
}
aE=int32(*_u8(a,uint32(d+f)))
if aE!=34{goto c
}
X=1
Y=d-X
n=X
q:aF=int32(*_u8(a,uint32(n+g)))
if aF==34{goto r
}
Z=n
s:aa=Z+1
if uint32(aa)<uint32(Y){n=aa
goto q
}
y= *_i32(a,uint32(l0))
if y==0{goto t
}
aH= *_i32(a,uint32(y)+16)
z=aH+1
aI= *_i32(a,uint32(l0)+4)
if uint32(z)<uint32(aI){h=z
ab=y
goto u
}
A=z
v:aJ=Fn13743(m,l0,A,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l0))
h=A
ab=aL
u:aM=46
*_u8(a,uint32(h+ab+19))=uint8(aM)
ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+16)=h
B=h+d
aN= *_i32(a,uint32(l0)+4)
if uint32(aN)<=uint32(B){goto w
}
ae=h
af=ac
x:if d!=0{goto y
}
z:aR= *_i32(a,uint32(l0))
*_i32(a,uint32(aR)+16)=B
goto d
b:k=Fn36683(m,l1,b,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if k==0{goto A
}
l=Fn37997(m,k)
a=m.M
u= *_i32(a,uint32(l0))
if u!=0{goto B
}
w=l
C:ay=Fn13743(m,l0,w,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
T= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(T)+16)
U=w
V=T
W=aA
D:if l!=0{goto E
}
F:aB= *_i32(a,uint32(l0))
*_i32(a,uint32(aB)+16)=U
Fn38023(m,k)
a=m.M
if f==0{goto d
}
goto e
g:c=J
goto h
j:q=j+1
if q==p{goto b
}
ap=int32(*_u8(a,uint32(q+b)))
if ap!=34{goto b
}
K=q
goto k
l:N= *_i32(a,uint32(r)+16)
s=N+c
aq= *_i32(a,uint32(l0)+4)
if uint32(s)<uint32(aq){P=s
Q=r
R=N
goto n
}
t=s
goto m
a:return 0
o:base.MemoryCopy(m,Q+R+20,b,c)
goto p
A: *_i32(a,uint32(e))=l2
Fn10898(m,0,8,9576441,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
H= -1
goto f
B:S= *_i32(a,uint32(u)+16)
v=S+l
ax= *_i32(a,uint32(l0)+4)
if uint32(v)<uint32(ax){U=v
V=u
W=S
goto D
}
w=v
goto C
E:base.MemoryCopy(m,V+W+20,k,l)
goto F
c:o=Fn36683(m,l1,g,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if o==0{goto G
}
C= *_i32(a,uint32(l0))
if C==0{goto H
}
aU= *_i32(a,uint32(C)+16)
D=aU+1
aV= *_i32(a,uint32(l0)+4)
if uint32(D)<uint32(aV){i=D
ag=C
goto I
}
E=D
J:aW=Fn13743(m,l0,E,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0))
i=E
ag=aY
I:aZ=46
*_u8(a,uint32(i+ag+19))=uint8(aZ)
ah= *_i32(a,uint32(l0))
*_i32(a,uint32(ah)+16)=i
F=Fn37997(m,o)
a=m.M
G=F+i
a0= *_i32(a,uint32(l0)+4)
if uint32(a0)<=uint32(G){goto K
}
aj=ah
ak=i
L:if F!=0{goto M
}
N:a4= *_i32(a,uint32(l0))
*_i32(a,uint32(a4)+16)=G
Fn38023(m,o)
a=m.M
goto d
r:x=n+1
if x==Y{goto c
}
aG=int32(*_u8(a,uint32(x+g)))
if aG!=34{goto c
}
Z=x
goto s
t:A=1
goto v
w:aO=Fn13743(m,l0,B,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ad= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(ad)+16)
ae=aQ
af=ad
goto x
y:base.MemoryCopy(m,ae+af+20,g,d)
goto z
G: *_i32(a,uint32(e)+16)=l2
Fn10898(m,0,8,9576441,e+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
H= -1
goto f
H:E=1
goto J
K:a1=Fn13743(m,l0,G,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ai= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(ai)+16)
aj=ai
ak=a3
goto L
M:base.MemoryCopy(m,aj+ak+20,o,F)
goto N
}
func Fn7252(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,ao,ap,aq,k,A,B,ar,C,D,E,F,G,H,I,as int32
var e,s,d,J,at,au,K,av,l,aw,ax,ay,g,az,L,N int32
var O,aA,t,P,aB,n,aC,aD,Q,h,R,S,f,aE,T,aF int32
var u,v,U,V,W,o,X,p,Y,Z,aG,aa,ab,aH,ac,i int32
var aI,ad,ae,af,aJ,w,ag,aK,q,aL,aM,aN,aO,ah,aP,aQ int32
var aR,b,aS,ai,aj,ak,aT,x,al,aU,aV,j,am,aW,aX,y int32
var z,aY,an,aZ,c,a0,a1,a2,a3 int32
var a4,a5,a6,a7 int64
_,_=aM,a2
r=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto j
}
aq=m.G0
k=aq-16
m.G0=k
A= *_i32(a,uint32(l0)+28)
if 2<=uint32(A){goto k
}
if A==0{e=r
goto d
}
D=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto l
}
if E==1{e=r
goto d
}
F=9
G=19
H=D
I=1
m:Fn11503(m,F,I,0,G,H)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
a:m.G0=k+16
return
j:base.Wasm_trap_unreachable()
for{}
d:s= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(s-16))
if d==0{goto n
}
l= *_i32(a,uint32(d))
if l==0{goto g
}
aw=int32(*_u8(a,uint32(l)+4))
if aw&16==0{goto g
}
ax= *_i32(a,uint32(s-12))
ay= *_i32(a,uint32(d)+4)
g=Fn11641(m,ax,ay,0)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if g==0{goto a
}
L= *_i32(a,uint32(g)+8)
if L&65280==0{n=g
goto h
}
if L&255==10{goto o
}
t=g
p:P= *_i32(a,uint32(t))
aB= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aB+1
n=t
h:a4= *_i64(a,uint32(n))
aC= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l1)+8)=aC
*_i64(a,uint32(l1))=a4
goto a
k:B=1
Fn11502(m,0,B)
a=m.M
ar=m.ExcPending
if ar==0{C=0
F=B
G=r
H=C
I=C
goto m
}
b:return
l:e=D
goto d
n:J= *(*int32)(unsafe.Add(a,_consts[0]))
if J!=0{goto q
}
r:K=0
Fn13876(m,K,8521472,K)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto a
q:at= *_i32(a,uint32(J)+16)
au= *(*int32)(unsafe.Add(a,_consts[23]))
if at==au{goto a
}
goto r
g:if e==0{goto s
}
Q= *_i32(a,uint32(e))
h= *_i32(a,uint32(Q)+16)
R=s-12
if l!=0{goto t
}
S=R
u:f= *_i32(a,uint32(S))
if h!=f{goto v
}
aa=Q
ab=h
w:aH= *_i32(a,uint32(d)+8)
if ab!=aH{goto e
}
ac= *_i32(a,uint32(d)+12)
if ac<16{goto e
}
i=ac+aa
aI=int32(*_u8(a,uint32(i)+8))
if aI==0{goto e
}
ad= *_i32(a,uint32(i)+8)
if ad&65280==0{q=i
goto i
}
if ad&255==10{goto x
}
w=i
y:ag= *_i32(a,uint32(w))
aK= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=aK+1
q=w
i:a5= *_i64(a,uint32(q))
aL= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l1)+8)=aL
*_i64(a,uint32(l1))=a5
goto a
o:N= *_i32(a,uint32(g))
O=N+8
aA=int32(*_u8(a,uint32(N)+17))
if aA==0{n=O
goto h
}
t=O
goto p
s:Fn11510(m,1,8593932,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto a
z:a1= *(*int32)(unsafe.Add(a,_consts[23]))
a2=Fn11970(m,a1,8749854,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
goto a
e:aM=28089396
aN= *(*int32)(unsafe.Add(a,_consts[24]))
aO= *_i32(a,uint32(R))
*(*int32)(unsafe.Add(a,_consts[24]))=aO
ah= *_i32(a,uint32(e))
aP= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(ah)+20)
aR= *_i32(a,uint32(aQ)+20)
b=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ah,aP,0,d+8,k)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[24]))=aN
if b!=k{goto A
}
aV=int32(*_u8(a,uint32(b)+8))
if aV!=10{c=b
goto c
}
j= *_i32(a,uint32(b))
am= *_i32(a,uint32(j))
if am==1{goto B
}
*_i32(a,uint32(j))=am-1
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+8)
aY= *_i32(a,uint32(y)+12)
an= *_i32(a,uint32(y)+16)
*_i32(a,uint32(b)+8)=an
*_i32(a,uint32(b)+4)=aY
*_i32(a,uint32(b))=z
if an&65280==0{c=b
goto c
}
aZ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aZ+1
c=b
c:a7= *_i64(a,uint32(c))
a0= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=a0
*_i64(a,uint32(l1))=a7
goto a
t:S=l+20
goto u
v:aE=int32(*_u8(a,uint32(f)+16))
if aE&1!=0{goto C
}
W=h
D:o= *_i32(a,uint32(W)+8)
X=base.B2i32(o==f)
if o==f{p=X
goto f
}
if o!=0{W=o
goto D
}
p=X
f:Y=p
E:if Y==0{goto z
}
Z= *_i32(a,uint32(e))
aG= *_i32(a,uint32(Z)+16)
aa=Z
ab=aG
goto w
C:T= *_i32(a,uint32(h)+312)
if T==0{goto F
}
aF= *_i32(a,uint32(h)+328)
u=aF
v=T-1
G:U= *_i32(a,uint32(u))
V=base.B2i32(U==f)
if U==f{p=V
goto f
}
if v!=0{u=u+4
v=v-1
goto G
}
p=V
goto f
F:Y=0
goto E
x:ae= *_i32(a,uint32(i))
af=ae+8
aJ=int32(*_u8(a,uint32(ae)+17))
if aJ==0{q=af
goto i
}
w=af
goto y
A:ai= *_i32(a,uint32(b)+8)
if ai&65280==0{c=b
goto c
}
if ai&255==10{goto H
}
x=b
I:al= *_i32(a,uint32(x))
aU= *_i32(a,uint32(al))
*_i32(a,uint32(al))=aU+1
c=x
goto c
H:aj= *_i32(a,uint32(b))
ak=aj+8
aT=int32(*_u8(a,uint32(aj)+17))
if aT==0{c=ak
goto c
}
x=ak
goto I
B:a6= *_i64(a,uint32(j)+8)
aW= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=aW
*_i64(a,uint32(b))=a6
Fn11458(m,j)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
c=b
goto c
}
func Fn7933(m*base.Module,l0 int32,l1 int32){a:=m.M
var bu,c,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,p,bG,bH int32
var bI,e,bJ,w,D,bK,q,f,E,bL,b,W,bM,X,bN,Y int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,Z,F,aa,ab,ac,ad int32
var ae,G,H,I,af,ag,ah,ai,aj,ak,al,am,g,an,ao,h int32
var ap,aq,i,ar,as,j,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,J,K,aQ int32
var aR,aS,aT,aU,aV,aW,aX,L,N,aY,aZ,a0,a1,a2,a3,a4 int32
var O,P,a5,a6,a7,a8,a9,ba,Q,R,bb,bc,bd,bY,bZ,b0 int32
var r,k,b1,x,b2,b3,b4,be,b5,b6,b7,b8,b9,ca,cb,cc int32
var s,l,cd,y,ce,cf,cg,bf,bg,ch,d,z,ci,cj,bh,ck int32
var cl,bi,cm,cn,co,bj,cp,cq,cr,bk,cs,ct,bl,cu,cv,cw int32
var cx,cy,bm,cz,t,n,cA,A,cB,cC,cD,bn,bo,cE,S,bp int32
var cF,u,o,cG,B,cH,cI,cJ,bq,T,br,cK,cL,cM,cN,cO int32
var bs,cP int32
var U,C,v,cQ,bt,V int64
_,_=bH,cN
bu=m.G0
c=bu-80
m.G0=c
bv= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+28))=c+40
*_i32(a,uint32(c+24))=c- -64
*_i32(a,uint32(c+20))=c+44
*_i32(a,uint32(c+16))=c+68
*_i32(a,uint32(c)+12)=c+52
*_i32(a,uint32(c)+8)=c+76
*_i32(a,uint32(c)+4)=c+48
*_i32(a,uint32(c))=c+72
bw=Fn11538(m,bv,8543680,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw== -1{goto d
}
bA= *_i32(a,uint32(c)+44)
if bA!=24{goto e
}
bD= *_i32(a,uint32(c)+40)
if bD!=32{goto f
}
p= *_i32(a,uint32(c)+48)
if uint32(p)<=15{goto g
}
if 4294967287<=uint32(p){goto h
}
e=Fn11462(m,(p+28)&-8)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(e)+16)=p
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
w=e+20
D= *_i32(a,uint32(c)+72)
bK= *_i32(a,uint32(c)+76)
U=int64(*_u32(a,uint32(c)+52))
q= *_i32(a,uint32(c)+68)
f= *_i32(a,uint32(c)+64)
C=int64(*_u32(a,uint32(c)+48))
if 16<=uint64(C){goto i
}
T= -1
j:br=c+56
if br!=0{goto k
}
l:if T!=0{goto m
}
V= *_i64(a,uint32(c)+56)
if base.B2i32(uint64(V)<=4294967270)&base.B2i32(uint64(V)<=uint64(base.I64_extend_i32_u(p)))==0{goto n
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
bs=base.I32_wrap_i64(V)
*_i32(a,uint32(e)+16)=bs
cP=0
*_u8(a,uint32(bs+w))=uint8(cP)
b:m.G0=c+80
return
a:return
d:by= *(*int32)(unsafe.Add(a,_consts[0]))
Fn7880(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
e:bB= *(*int32)(unsafe.Add(a,_consts[25]))
Fn11514(m,bB,3,8840657,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
f:bE= *(*int32)(unsafe.Add(a,_consts[25]))
Fn11514(m,bE,4,8838220,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:bG= *(*int32)(unsafe.Add(a,_consts[25]))
bH=Fn11970(m,bG,8435638,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
i:v=C-16
E=16
bL=m.G0
b=bL-400
m.G0=b
*_i32(a,uint32(b)+4)=0
W=12
bM= *_i32(a,uint32(q+W))
X=8
bN= *_i32(a,uint32(q+X))
Y=4
bO= *_i32(a,uint32(q+Y))
bP= *_i32(a,uint32(f+28))
bQ= *_i32(a,uint32(f+24))
bR= *_i32(a,uint32(f+20))
bS= *_i32(a,uint32(f+E))
bT= *_i32(a,uint32(f+W))
bU= *_i32(a,uint32(f+X))
bV= *_i32(a,uint32(f+Y))
bW= *_i32(a,uint32(q))
bX= *_i32(a,uint32(f))
Z=bW
F=bX
aa=857760878
ab=1634760805
ac=2036477234
ad=bM
ae=bO
G=bT
H=bU
I=bV
af=bP
ag=bQ
ah=bS
ai=1797285236
aj=bN
ak=bR
al=10
o:am=F+ab
g=16
an=base.I32_rotl(Z^am,g)
ao=an+ah
h=12
ap=base.I32_rotl(ao^F,h)
aq=ap+am
i=8
ar=base.I32_rotl(aq^an,i)
as=ar+ao
j=7
at=base.I32_rotl(as^ap,j)
au=G+ai
av=base.I32_rotl(ad^au,g)
aw=av+af
ax=base.I32_rotl(aw^G,h)
ay=ax+au
az=at+ay
aA=ac+H
aB=base.I32_rotl(aj^aA,g)
aC=aB+ag
aD=base.I32_rotl(aC^H,h)
aE=aD+aA
aF=base.I32_rotl(aE^aB,i)
aG=base.I32_rotl(az^aF,g)
aH=aa+I
aI=base.I32_rotl(ae^aH,g)
aJ=aI+ak
aK=base.I32_rotl(aJ^I,h)
aL=aK+aH
aM=base.I32_rotl(aL^aI,i)
aN=aM+aJ
aO=aG+aN
aP=base.I32_rotl(aO^at,h)
J=aP+az
K=base.I32_rotl(J^aG,i)
aQ=K+aO
aR=base.I32_rotl(av^ay,i)
aS=aR+aw
aT=base.I32_rotl(aS^ax,j)
aU=aT+aE
aV=base.I32_rotl(aU^aM,g)
aW=aV+as
aX=base.I32_rotl(aW^aT,h)
L=aX+aU
N=base.I32_rotl(L^aV,i)
aY=N+aW
aZ=aC+aF
a0=base.I32_rotl(aZ^aD,j)
a1=a0+aL
a2=base.I32_rotl(a1^ar,g)
a3=a2+aS
a4=base.I32_rotl(a3^a0,h)
O=a4+a1
P=base.I32_rotl(O^a2,i)
a5=P+a3
a6=base.I32_rotl(aK^aN,j)
a7=a6+aq
a8=base.I32_rotl(a7^aR,g)
a9=a8+aZ
ba=base.I32_rotl(a9^a6,h)
Q=ba+a7
R=base.I32_rotl(Q^a8,i)
bb=R+a9
bc=al-1
if bc!=0{Z=P
F=base.I32_rotl(aQ^aP,j)
aa=O
ab=Q
ac=L
ad=R
ae=N
G=base.I32_rotl(aY^aX,j)
H=base.I32_rotl(a5^a4,j)
I=base.I32_rotl(bb^ba,j)
af=a5
ag=bb
ah=aY
ai=J
aj=K
ak=aQ
al=bc
goto o
}
*_i32(a,uint32(b+E))=Q
*_i32(a,uint32(b+44))=R
*_i32(a,uint32(b+40))=K
*_i32(a,uint32(b+36))=N
*_i32(a,uint32(b+32))=P
*_i32(a,uint32(b+28))=J
*_i32(a,uint32(b+24))=L
*_i32(a,uint32(b+20))=O
bd=16
cQ= *_i64(a,uint32(q+bd))
*_i64(a,uint32(b)+8)=cQ
Fn37004(m,b+80,b+4,b+bd)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn36941(m,b+144,b+80)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=m.G0
r=b0-16
*_i32(a,uint32(r)+12)=b+80
k=0
p:b1= *_i32(a,uint32(r)+12)
x=0
*_u8(a,uint32(b1+k))=uint8(x)
b2= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b2+k+1))=uint8(x)
b3= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b3+k+2))=uint8(x)
b4= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b4+k+3))=uint8(x)
be=k+4
if 64!=be{k=be
goto p
}
Fn36942(m,b+144,bK,U)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn36942(m,b+144,26713248,(0-U)&15)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn36942(m,b+144,D,v)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn36942(m,b+144,26713248,(0-v)&15)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i64(a,uint32(b)+72)=U
Fn36942(m,b+144,b+72,8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i64(a,uint32(b)+72)=v
Fn36942(m,b+144,b+72,8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn36943(m,b+144,b+48)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=m.G0
s=cc-16
*_i32(a,uint32(s)+12)=b+144
l=0
q:cd= *_i32(a,uint32(s)+12)
y=0
*_u8(a,uint32(cd+l))=uint8(y)
ce= *_i32(a,uint32(s)+12)
*_u8(a,uint32(ce+l+1))=uint8(y)
cf= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cf+l+2))=uint8(y)
cg= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cg+l+3))=uint8(y)
bf=l+4
if 256!=bf{l=bf
goto q
}
bg=0
ch=m.G0
d=ch-16
*_i32(a,uint32(d)+12)=b+48
*_i32(a,uint32(d)+8)=D+base.I32_wrap_i64(C)-E
*_u16(a,uint32(d)+6)=uint16(bg)
z=bg
r:ci=int32(*_u16(a,uint32(d)+6))
cj= *_i32(a,uint32(d)+12)
bh=cj+z
ck=int32(*_u8(a,uint32(bh)))
cl= *_i32(a,uint32(d)+8)
bi=cl+z
cm=int32(*_u8(a,uint32(bi)))
cn=ci|(ck^cm)
*_u16(a,uint32(d)+6)=uint16(cn)
co=int32(*_u16(a,uint32(d)+6))
bj=1
cp=int32(*_u8(a,uint32(bh+bj)))
cq=int32(*_u8(a,uint32(bi+bj)))
cr=co|(cp^cq)
*_u16(a,uint32(d)+6)=uint16(cr)
bk=z+2
if bk!=16{z=bk
goto r
}
cs=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(cs)
ct=int32(*_u16(a,uint32(d)+6))
bl=1
cu=ct-bl
*_u16(a,uint32(d)+6)=uint16(cu)
cv=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
cw=int32(*_u16(a,uint32(d)+6))
cx=int32(uint32(cv)>>2)^int32(uint32(cw)>>15)
*_u16(a,uint32(d)+6)=uint16(cx)
cy=int32(*_u16(a,uint32(d)+6))
bm=cy-bl
cz=m.G0
t=cz-16
*_i32(a,uint32(t)+12)=b+48
n=0
s:cA= *_i32(a,uint32(t)+12)
A=0
*_u8(a,uint32(cA+n))=uint8(A)
cB= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cB+n+1))=uint8(A)
cC= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cC+n+2))=uint8(A)
cD= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cD+n+3))=uint8(A)
bn=n+4
if 16!=bn{n=bn
goto s
}
if w==0{S=bm
goto c
}
if bm!=0{goto t
}
Fn37005(m,w,D,v,b+4,b+16)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
S=0
c:bp=16
cF=m.G0
u=cF-bp
*_i32(a,uint32(u)+12)=b+bp
o=0
u:cG= *_i32(a,uint32(u)+12)
B=0
*_u8(a,uint32(cG+o))=uint8(B)
cH= *_i32(a,uint32(u)+12)
*_u8(a,uint32(cH+o+1))=uint8(B)
cI= *_i32(a,uint32(u)+12)
*_u8(a,uint32(cI+o+2))=uint8(B)
cJ= *_i32(a,uint32(u)+12)
*_u8(a,uint32(cJ+o+3))=uint8(B)
bq=o+4
if 32!=bq{o=bq
goto u
}
m.G0=b+400
T=S
goto j
t:bo=base.I32_wrap_i64(v)
if bo!=0{goto v
}
w:S= -1
goto c
v:base.MemoryFill(m,w,int32(0),bo)
goto w
k:if T!=0{goto x
}
bt=C-16
y: *_i64(a,uint32(br))=bt
goto l
x:bt=0
goto y
m:Fn11415(m,e)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:Fn11415(m,e)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *(*int32)(unsafe.Add(a,_consts[25]))
cN=Fn11970(m,cM,8435638,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto b
goto b
}
func Fn8405(m*base.Module,l0 int32,l1 int64){a:=m.M
var X,Y,e,b,Z,aa,ab,ac,ad,ae,af,f,c,ag,A,ah int32
var o,p,B,C,D,g,E,h,F,ai,aj,ak,q,al,am,an int32
var r,ao,ap,aq,ar,as,G,at,au,i,av,s,aw,H,ax,I int32
var ay,J,K,az,aA,aB,aC,t,aD,L,aE,j,u,aF,aG,aH int32
var aI,aJ,N,aK,aL,aM,d,v,aN,aO,aP,aQ,aR,w,aS,aT int32
var aU,aV,O,aW,aX,k,aY,x,aZ,P,a0,Q,a1,R,S,a2 int32
var a3,a4,T int32
var l,y,a5,U,a6,a7,V,z,a8,n,a9,W,ba int64
_,_,_=ab,ae,al
X=m.G0
Y=m.G4
if X-Y<65536{goto i
}
e=m.G0
b=e+ -64
m.G0=b
Fn8376(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
l= *_i64(a,uint32(l0)+80)
if l1<l{goto j
}
y= *_i64(a,uint32(l0)+88)
if l1-l<y{goto f
}
if y== -1{goto f
}
*_i64(a,uint32(e+-32))=y
*_i64(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+24)=l
ad= *(*int32)(unsafe.Add(a,_consts[27]))
ae=Fn11991(m,ad,0,9011385,e+-48)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=b- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j: *_i64(a,uint32(b))=l1
*_i64(a,uint32(b)+8)=l
aa= *(*int32)(unsafe.Add(a,_consts[27]))
ab=Fn11991(m,aa,0,9011639,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
f:a5= *_i64(a,uint32(l0)+64)
if a5==l1{goto k
}
f= *_i32(a,uint32(l0)+16)
c= *(*int32)(unsafe.Add(a,_consts[28]))
if f!=c{goto l
}
m: *_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=l1
Fn8376(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(l0)+16)
q=0
al=Fn13433(m,aj,ak,q,8808984,4,q,1,e+-16,q)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[0]))
if an!=0{goto b
}
*_i64(a,uint32(l0)+64)=l1
U= *_i64(a,uint32(l0)+88)
if U!= -1{goto n
}
o:r= *_i32(a,uint32(l0)+24)
if r==0{goto b
}
ao= *_i32(a,uint32(r)+64)
ap= *_i32(a,uint32(ao)+4)
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto b
}
Fn8376(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
G= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(G)+64)
au= *_i32(a,uint32(at)+8)
i=m.T0[au].(func(*base.Module,int32)int32)(m,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if i==0{goto g
}
s= *_i32(a,uint32(i))
aw= *_i32(a,uint32(i)+4)
H= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+40)=H
*_i32(a,uint32(l0)+36)=aw
*_i32(a,uint32(l0)+32)=s
if H&65280==0{goto g
}
ax= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ax+1
g:I= *_i32(a,uint32(l0)+24)
ay= *_i32(a,uint32(I)+64)
J= *_i32(a,uint32(ay)+12)
if J!=0{goto p
}
a7= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+48)=a7
*_i32(a,uint32(l0)+56)=4
goto b
c:v= *_i32(a,uint32(d))
if v==0{goto b
}
aN= *_i32(a,uint32(v)+64)
aO= *_i32(a,uint32(aN)+4)
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto b
}
Fn8376(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
w= *_i32(a,uint32(l0)+24)
if w==0{goto b
}
aS= *_i32(a,uint32(w)+64)
aT= *_i32(a,uint32(aS)+4)
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,w)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto b
}
O= *_i32(a,uint32(d))
aW= *_i32(a,uint32(O)+64)
aX= *_i32(a,uint32(aW)+8)
k=m.T0[aX].(func(*base.Module,int32)int32)(m,O)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if k==0{goto h
}
x= *_i32(a,uint32(k))
aZ= *_i32(a,uint32(k)+4)
P= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+40)=P
*_i32(a,uint32(l0)+36)=aZ
*_i32(a,uint32(l0)+32)=x
if P&65280==0{goto h
}
a0= *_i32(a,uint32(x))
*_i32(a,uint32(x))=a0+1
h:Q= *_i32(a,uint32(l0)+24)
a1= *_i32(a,uint32(Q)+64)
R= *_i32(a,uint32(a1)+12)
if R!=0{goto q
}
ba= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+48)=ba
T=4
r: *_i32(a,uint32(l0)+56)=T
goto b
k:d=l0+24
goto c
s:V= *_i64(a,uint32(l0)+64)
if V<=l1{n=V
goto d
}
Fn8376(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
z=0
*_i64(a,uint32(l0)+64)=z
t= *_i32(a,uint32(l0)+24)
if t==0{n=z
goto d
}
aD= *_i32(a,uint32(t)+64)
L= *_i32(a,uint32(aD)+20)
if L==0{n=z
goto d
}
m.T0[L].(func(*base.Module,int32))(m,t)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
a8= *_i64(a,uint32(l0)+64)
n=a8
d:j=l0+24
if l1<=n{d=j
goto c
}
t:u= *_i32(a,uint32(j))
if u==0{goto b
}
aF= *_i32(a,uint32(u)+64)
aG= *_i32(a,uint32(aF)+4)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,u)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{d=j
goto c
}
Fn8376(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
N= *_i32(a,uint32(l0)+24)
aK= *_i32(a,uint32(N)+64)
aL= *_i32(a,uint32(aK)+16)
m.T0[aL].(func(*base.Module,int32))(m,N)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
a9= *_i64(a,uint32(l0)+64)
W=a9+1
*_i64(a,uint32(l0)+64)=W
if W<l1{goto t
}
d=j
goto c
l:ag=int32(*_u8(a,uint32(c)+16))
if ag&1!=0{goto u
}
D=f
v:g= *_i32(a,uint32(D)+8)
E=base.B2i32(g==c)
if g==c{h=E
goto e
}
if g!=0{D=g
goto v
}
h=E
e:F=h
w:if F==0{goto s
}
goto m
u:A= *_i32(a,uint32(f)+312)
if A==0{goto x
}
ah= *_i32(a,uint32(f)+328)
o=ah
p=A-1
y:B= *_i32(a,uint32(o))
C=base.B2i32(B==c)
if B==c{h=C
goto e
}
if p!=0{o=o+4
p=p-1
goto y
}
h=C
goto e
x:F=0
goto w
n:a6= *_i64(a,uint32(l0)+80)
if U<=l1-a6{goto b
}
goto o
p:K=l0+48
m.T0[J].(func(*base.Module,int32,int32))(m,I,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[0]))
if aA==0{goto b
}
Fn13803(m,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
goto b
q:S=l0+48
m.T0[R].(func(*base.Module,int32,int32))(m,Q,S)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[0]))
if a3==0{goto b
}
Fn13803(m,S)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
T=0
goto r
}
func Fn9310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,W,q,H,X,r,Y,s,Z,n,aa,t,d,ab,I,J int32
var u,v,w,K,L,N,x,O,y,h,ac,P,ad,i,ae,Q int32
var af,j,ag,R,ah,S,z,o,ai,T,p,aj,b,A,B,c int32
var e,ak,C,D,U,E,F,al,k,am,an,l,ao,ap,f,aq int32
var V,ar,as,G int32
if 1<uint32(l1){goto f
}
if l1!=0{goto g
}
h:h=Fn11462(m,(l1+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(h)+16)=l1
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
P=h+20
if l1!=0{goto i
}
j:ad=0
*_u8(a,uint32(l1+P))=uint8(ad)
return h
b:return G
c:A=l0+l1
B=b+20
c=l0
e=B
k:ak=int32(*_i8(a,uint32(l2)))
C=Fn37982(m,c,ak,A-c)
a=m.M
if C!=0{goto l
}
if uint32(c)<uint32(A){goto m
}
F=e
n:al=0
*_u8(a,uint32(F))=uint8(al)
k=F-B
am=int32(*_u8(a,uint32(b)+4))
if am&64!=0{goto d
}
an= *_i32(a,uint32(b))
if an!=1{goto d
}
l=Fn11467(m,b,1,k,24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+16)=k
ap= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=ap& -513
return l
o:if d==0{goto p
}
S=1
z=l4-S
if uint32(S)<uint32(l4){goto q
}
T=z*d+l1
p=Fn11462(m,(T+28)&-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(p)+16)=T
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
b=p
goto c
f:if l4==1{goto r
}
if l4==0{goto s
}
t=l0
d=0
t:ab=int32(*_i8(a,uint32(l2)))
I=Fn37982(m,t,ab,l0+l1-t)
a=m.M
if I==0{goto o
}
J=1
t=I+J
d=d+J
goto t
r:g=Fn11462(m,(l1+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(g)+16)=l1
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
q=g+20
if l1!=0{goto u
}
v:H=l1+q
X=0
*_u8(a,uint32(H))=uint8(X)
r=q
w:Y=int32(*_i8(a,uint32(l2)))
s=Fn37982(m,r,Y,H-r)
a=m.M
if s==0{G=g
goto b
}
Z=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(s))=uint8(Z)
r=s+1
goto w
a:return 0
u:base.MemoryCopy(m,q,l0,l1)
goto v
s:n=Fn11462(m,(l1+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(n)+16)=l1
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
b=n
goto c
x:i=Fn11462(m,(l4+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(i)+16)=l4
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
Q=i+20
if l4!=0{goto y
}
z:af=0
*_u8(a,uint32(l4+Q))=uint8(af)
G=i
goto b
g:u=0
if l1==u{y=u
goto e
}
v=l0
w=l2
K=l1
A:L=int32(*_u8(a,uint32(v)))
N=int32(*_u8(a,uint32(w)))
if L==N{goto B
}
y=L-N
e:if y==0{goto x
}
goto h
B:x=1
O=K-x
if O!=0{v=v+x
w=w+x
K=O
goto A
}
y=u
goto e
i:base.MemoryCopy(m,P,l0,l1)
goto j
y:base.MemoryCopy(m,Q,l3,l4)
goto z
p:j=Fn11462(m,(l1+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(j)+16)=l1
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
R=j+20
if l1!=0{goto C
}
D:ah=0
*_u8(a,uint32(l1+R))=uint8(ah)
return j
C:base.MemoryCopy(m,R,l0,l1)
goto D
q:o=Fn11465(m,d,z,(l1+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(o)+16)=z*d+l1
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
b=o
goto c
l:D=C-c
if D!=0{goto E
}
F:U=e+D
if l4!=0{goto G
}
H:c=C+1
e=l4+U
goto k
E:base.MemoryCopy(m,e,c,D)
goto F
G:base.MemoryCopy(m,U,l3,l4)
goto H
m:E=A-c
if E!=0{goto I
}
J:F=e+E
goto n
I:base.MemoryCopy(m,e,c,E)
goto J
d:f=Fn11462(m,(k+28)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
V=k+1
if V!=0{goto K
}
L:ar=int32(*_u8(a,uint32(b)+4))
if ar&64!=0{G=f
goto b
}
as= *_i32(a,uint32(b))
*_i32(a,uint32(b))=as-1
return f
K:base.MemoryCopy(m,f+20,B,V)
goto L
}
func Fn9348(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,ba,c,y,bb,z,bc,bd,ah,ai,be,A,B,C,bf,bg int32
var aj,ak,bh,t,b,D,E,bi,al,bj,bk,F,am,an,ao,bl int32
var bm,p,bn,ap,bo,aq,q,G,bp,j,ar,as,at,au,av,aw int32
var H,ax,ay,az,u,I,aA,k,aB,bq,br,J,r,bs,K,L int32
var N,aC,aD,aE,O,aF,P,aG,Q,bt,d,aH,e,R,f,aI int32
var aJ,aK,l,S,v,bu,n,aL,bv,bw,aM,bx,aN,T,U,V int32
var W,aO,by,X,aP,Y,h,s,bz,bA,aQ,aR,bB,bC,aS,i int32
var aT,aU,aV,aW,aX,Z,aa,ab,aY,aZ,a0,a1,bD int32
var a2,bE,bF,w,a3,ac,ad,a4,ae,a5,x,a6,af,a7,a8,o int64
var a9,g int64
ag=0
a2=0
ba=m.G0
c=ba-16
m.G0=c
*_i64(a,uint32(c)+8)=a2
*_i64(a,uint32(c))=a2
y= *_i32(a,uint32(l0)+28)
if uint32(y-5)<=4294967292{goto j
}
z=l0+48
bc=int32(*_u8(a,uint32(l0)+56))
if bc==6{goto k
}
ah=1
ai=Fn11520(m,z,ah)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if ai==0{aW=z
aX=ah
goto f
}
A=ai
l:B=l0- -64
C= *_i32(a,uint32(A)+16)
bf=int32(*_u8(a,uint32(l0)+72))
if bf==6{goto m
}
aj=2
ak=Fn11520(m,B,aj)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if ak==0{aW=B
aX=aj
goto f
}
t=ak
n:b= *_i32(a,uint32(t)+16)
D=1
if y==2{p=D
goto c
}
E=l0+80
bi=int32(*_u8(a,uint32(l0)+88))
if bi==4{goto o
}
al=3
bj=Fn11526(m,E,c+8,al)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto g
}
Z=E
aa=0
ab=al
h:aY=Z
aZ=aa
a0=ab
a1=9
p:Fn11503(m,a1,a0,0,aZ,aY)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
e:m.G0=c+16
return
j:Fn11502(m,2,4)
a=m.M
bb=m.ExcPending
if bb==0{aY=ag
aZ=0
a0=ag
a1=1
goto p
}
a:return
f:Z=aW
aa=4
ab=aX
goto h
k:bd= *_i32(a,uint32(z))
A=bd
goto l
m:bg= *_i32(a,uint32(B))
t=bg
goto n
c:if b==0{goto q
}
ap=A+20
w= *_i64(a,uint32(c)+8)
if w!=0{goto r
}
q=ap
G=C
s:if p==0{goto t
}
a6=base.I64_extend_i32_u(G)
*_i64(a,uint32(c))=a6
af=a6
u:j=t+20
if b==1{goto v
}
H=base.I32_wrap_i64(af)
if uint32(H)<uint32(b){goto w
}
ax=b-2
ay=1
az=b-ay
u=H+q
I=u-b
aA=H
k=q
o=0
x:aB=0
if base.B2i32(base.B2i32(uint32(b)<9)==aB)&base.B2i32(1023<uint32(aA))==aB{goto y
}
Q=0
bt=m.G0
d=bt-1024
m.G0=d
aH=b-1
if uint32(u-k)<=uint32(aH){goto z
}
e=b+1
R= -1024
A:f=d+R
*_i32(a,uint32(f+1052))=e
*_i32(a,uint32(f+1048))=e
*_i32(a,uint32(f+1044))=e
*_i32(a,uint32(f+1040))=e
*_i32(a,uint32(f+1036))=e
*_i32(a,uint32(f+1032))=e
*_i32(a,uint32(f+1028))=e
*_i32(a,uint32(f+1024))=e
aI=R+32
if aI!=0{R=aI
goto A
}
aJ=3
aK=b&aJ
if uint32(aJ)<=uint32(aH){goto B
}
U=Q
C:V=b-U
W=j+U
aO=aK
D:by=int32(*_u8(a,uint32(W)))
*_i32(a,uint32(d+by<<2))=V
X=1
aP=aO-X
if aP!=0{V=V-X
W=W+X
aO=aP
goto D
}
E:Y=u-b
if uint32(Y)<uint32(k){goto F
}
h=k
G:s=0
H:bz=int32(*_u8(a,uint32(j+s)))
bA=int32(*_u8(a,uint32(h+s)))
if bz!=bA{goto I
}
aQ=s+1
if b!=aQ{s=aQ
goto H
}
i=h
d:m.G0=d+1024
if i==0{g=o
goto b
}
aT=i
J:a9=o+1
aU=aT+b
aV=u-aU
if uint32(b)<=uint32(aV){aA=aV
k=aU
o=a9
goto x
}
g=a9
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=g
goto e
g:if y!=4{p=D
goto c
}
F=l0+96
am=int32(*_u8(a,uint32(l0)+104))
if am!=4{goto K
}
bF= *_i64(a,uint32(F))
*_i64(a,uint32(c))=bF
p=0
goto c
o:bE= *_i64(a,uint32(E))
*_i64(a,uint32(c)+8)=bE
goto g
L:ao=4
bl=Fn11526(m,F,c,ao)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{Z=F
aa=an
ab=ao
goto h
}
p=0
goto c
K:an=1
if am!=an{goto L
}
*_i64(a,uint32(c))=0
p=D
goto c
q:Fn11516(m,2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto e
r:a3=base.I64_extend_i32_u(C)
if w<0{goto M
}
ad=w
N:if uint64(ad)<=uint64(a3){goto O
}
P:Fn11511(m,3,9526658,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto e
O:aq=base.I32_wrap_i64(ad)
q=aq+ap
G=C-aq
goto s
M:ac=w+a3
*_i64(a,uint32(c)+8)=ac
if ac<0{goto P
}
ad=ac
goto N
t:a4=base.I64_extend_i32_u(G)
ae= *_i64(a,uint32(c))
if ae<0{goto Q
}
x=ae
R:if base.B2i32(uint64(x)<=uint64(a4))&base.B2i32(0<=x)!=0{af=x
goto u
}
Fn11511(m,4,9526658,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto e
Q:a5=ae+a4
*_i64(a,uint32(c))=a5
x=a5
goto R
v:ar=int32(*_i8(a,uint32(j)))
as=base.I32_wrap_i64(af)
at=Fn37982(m,q,ar,as)
a=m.M
if at==0{goto S
}
au=at
a7=0
T:a8=a7+1
av=au+1
aw=Fn37982(m,av,ar,q+as-av)
a=m.M
if aw!=0{au=aw
a7=a8
goto T
}
g=a8
goto b
S:g=0
goto b
w:g=0
goto b
y:if uint32(I)<uint32(k){g=o
goto b
}
bq=int32(*_i8(a,uint32(j)))
br=int32(*_u8(a,uint32(j+az)))
J=k
U:r=Fn37982(m,J,bq,I+ay-J)
a=m.M
if r==0{g=o
goto b
}
bs=int32(*_u8(a,uint32(r+az)))
if bs==br{goto V
}
W:aG=r+1
if uint32(aG)<=uint32(I){J=aG
goto U
}
g=o
goto b
V:K=0
if ax==K{P=K
goto i
}
L=t+21
N=r+1
aC=ax
X:aD=int32(*_u8(a,uint32(L)))
aE=int32(*_u8(a,uint32(N)))
if aD==aE{goto Y
}
P=aD-aE
i:if P==0{aT=r
goto J
}
goto W
Y:O=1
aF=aC-O
if aF!=0{L=L+O
N=N+O
aC=aF
goto X
}
P=K
goto i
z:i=Q
goto d
B:l=b
S=Q
Z:v=j+S
bu=int32(*_u8(a,uint32(v)))
n=2
*_i32(a,uint32(d+bu<<(uint(n)%32)))=l
aL=1
bv=int32(*_u8(a,uint32(v+aL)))
*_i32(a,uint32(d+bv<<(uint(n)%32)))=l-aL
bw=int32(*_u8(a,uint32(v+n)))
*_i32(a,uint32(d+bw<<(uint(n)%32)))=l-n
aM=3
bx=int32(*_u8(a,uint32(v+aM)))
*_i32(a,uint32(d+bx<<(uint(n)%32)))=l-aM
aN=4
T=S+aN
if b&-4!=T{l=l-aN
S=T
goto Z
}
if aK==0{goto E
}
U=T
goto C
F:i=0
goto d
aa:i=aR
goto d
I:if b==s{goto ab
}
aR=0
if h==Y{i=aR
goto d
}
bB=int32(*_u8(a,uint32(h+b)))
bC= *_i32(a,uint32(d+bB<<2))
aS=h+bC
if uint32(aS)<=uint32(Y){h=aS
goto G
}
goto aa
ab:i=h
goto d
}
func Fn10114(m*base.Module,l0 int32)int32{a:=m.M
var v,bu,b,F,L,az,bv,bw,e,N,w,G,O,aA,bx,by int32
var d,P,bz,c,bA,Q,x,bB,aB,f,bC,R,aC,S,bD,bE int32
var aD,g,bF,T,aE,bG,bH,bI,aF,bJ,U,y,bK,aG,h,bL int32
var V,aH,bM,aI,aJ,bN,aK,i,bO,W,aL,bP,X,bQ,bR,aM int32
var j,bS,Y,aN,z,aO,bT,aP,bU,bV,bW,bX,bY,bZ,Z,aa int32
var aQ,b0,ab,A,b1,aR,k,b2,ac,aS,aT,ad,b3,b4,aU,l int32
var b5,ae,aV,b6,af,b7,b8,aW,n,b9,ag,aX,ca,H,cb,aY int32
var aZ,a0,ah,a1,ai,aj,cc,a2,cd,o,a3,a4,I,ak,ce,a5 int32
var J,cf,cg,ch,ci,cj,a6,ck,cl,al,B,cm,cn,a7,co,am int32
var C,cp,a8,p,cq,an,a9,cr,ba,bb,cs,bc,q,ct,ao,bd int32
var ap,cu,cv,be,r,cw,aq,bf,D,bg,cx,bh,cy,cz,cA,cB int32
var ar,as,bi,cC,at,E,cD,bj,s,cE,au,bk,bl,av,cF,cG int32
var bm,t,cH,aw,bn,cI,ax,cJ,cK,bo,u,cL,ay,bp,cM,K int32
var cN,bq,br int32
var cO,cP,cQ,bs,bt int64
v=0
bu=m.G0
b=bu-112
m.G0=b
if l0<v{e=v
goto c
}
F= *(*int32)(unsafe.Add(a,_consts[29]))
if F==0{e=v
goto c
}
L= *_i32(a,uint32(F)+4)
if uint32(L)<=uint32(l0){e=v
goto c
}
az=L+(l0^ -1)
if uint32(L)<=uint32(az){e=v
goto c
}
bv= *_i32(a,uint32(F)+12)
bw= *_i32(a,uint32(F)+8)
e=bv+bw*az
c:N=l0-1
w=0
if N<w{d=w
goto d
}
G= *(*int32)(unsafe.Add(a,_consts[29]))
if G==0{d=w
goto d
}
O= *_i32(a,uint32(G)+4)
if uint32(O)<=uint32(N){d=w
goto d
}
aA=O+(N^ -1)
if uint32(O)<=uint32(aA){d=w
goto d
}
bx= *_i32(a,uint32(G)+12)
by= *_i32(a,uint32(G)+8)
d=bx+by*aA
d:cO= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+88)=cO
cP= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+80)=cP
cQ= *_i64(a,uint32(e))
*_i64(a,uint32(b)+72)=cQ
P=Fn9973(m,b+72,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
c=Fn38022(m,24)
a=m.M
bs=0
*_i64(a,uint32(c)+4)=bs
*_i32(a,uint32(c))=8810989
*_i64(a,uint32(c)+12)=bs
*_i32(a,uint32(c)+20)=0
bA=Fn37997(m,P)
a=m.M
Q=bA+1
x=Fn38022(m,Q)
a=m.M
if x==0{goto j
}
if Q==0{goto j
}
base.MemoryCopy(m,x,P,Q)
j:bB=Fn37997(m,x)
a=m.M
aB=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=8913567
bC=Fn9952(m,x,bB)
a=m.M
*_i32(a,uint32(f)+16)=aB
*_i32(a,uint32(f)+12)=aB
*_i32(a,uint32(f)+8)=bC
Fn38023(m,x)
a=m.M
R=c+8
p:aC= *_i32(a,uint32(R))
if aC!=0{R=aC+12
goto p
}
*_i32(a,uint32(R))=f
*_i32(a,uint32(b)+64)=l0
S=Fn9949(m,9016350,b- -64)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn37997(m,S)
a=m.M
aD=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8798479
bF=Fn9952(m,S,bE)
a=m.M
*_i32(a,uint32(g)+16)=aD
*_i32(a,uint32(g)+12)=aD
*_i32(a,uint32(g)+8)=bF
Fn38023(m,S)
a=m.M
T=c+8
q:aE= *_i32(a,uint32(T))
if aE!=0{T=aE+12
goto q
}
*_i32(a,uint32(T))=g
if d!=0{goto r
}
a0= *(*int32)(unsafe.Add(a,_consts[30]))
if a0!=0{o=a0
goto h
}
ah=0
a1= *(*int32)(unsafe.Add(a,_consts[13]))
if a1==ah{o=ah
goto h
}
ai=a1
s:aj= *_i32(a,uint32(ai)+12)
if aj!=0{goto t
}
u:a2= *_i32(a,uint32(ai)+32)
if a2!=0{ai=a2
goto s
}
o=ah
h:a3=0
bt= *(*int64)(unsafe.Add(a,_consts[31]))
if bt== -1{goto v
}
B=base.I32_wrap_i64(bt)
i:cm=Fn10053(m,o,b+108)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=0{goto w
}
if o==0{goto b
}
cz=0
*_u8(a,uint32(b)+99)=uint8(cz)
cA=Fn10055(m,o,B,b+104,b+100,b+99)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
switch cA{case 0:goto x
case 1:goto y
default:}
e:bi=8947381
cC=Fn37997(m,bi)
a=m.M
at=cC+1
E=Fn38022(m,at)
a=m.M
if E==0{goto k
}
if at==0{goto k
}
base.MemoryCopy(m,E,bi,at)
k:cD=Fn37997(m,E)
a=m.M
bj=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=4
*_i32(a,uint32(s))=8922776
cE=Fn9952(m,E,cD)
a=m.M
*_i32(a,uint32(s)+16)=bj
*_i32(a,uint32(s)+12)=bj
*_i32(a,uint32(s)+8)=cE
Fn38023(m,E)
a=m.M
au=c+8
z:bk= *_i32(a,uint32(au))
if bk!=0{au=bk+12
goto z
}
*_i32(a,uint32(au))=s
bl= *_i32(a,uint32(b)+104)
if bl!=0{goto A
}
B:cM=int32(*_u8(a,uint32(b)+99))
if cM!=1{goto b
}
K= *_i32(a,uint32(b)+104)
cN= *_i32(a,uint32(K)+12)
bq=cN-1
*_i32(a,uint32(K)+12)=bq
if bq==0{goto C
}
b:Fn38023(m,P)
a=m.M
m.G0=b+112
return c
a:return 0
r:bG= *_i32(a,uint32(d)+72)
bH=Fn10053(m,bG,b+108)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH!=0{goto D
}
bV=0
*_u8(a,uint32(b)+99)=uint8(bV)
bW= *_i32(a,uint32(d)+72)
bX= *_i32(a,uint32(d)+68)
bY=Fn10055(m,bW,bX,b+104,b+100,b+99)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
switch bY{case 0:goto E
case 1:goto F
default:}
f:aQ=8947381
b0=Fn37997(m,aQ)
a=m.M
ab=b0+1
A=Fn38022(m,ab)
a=m.M
if A==0{goto l
}
if ab==0{goto l
}
base.MemoryCopy(m,A,aQ,ab)
l:b1=Fn37997(m,A)
a=m.M
aR=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=4
*_i32(a,uint32(k))=8922776
b2=Fn9952(m,A,b1)
a=m.M
*_i32(a,uint32(k)+16)=aR
*_i32(a,uint32(k)+12)=aR
*_i32(a,uint32(k)+8)=b2
Fn38023(m,A)
a=m.M
ac=c+8
G:aS= *_i32(a,uint32(ac))
if aS!=0{ac=aS+12
goto G
}
*_i32(a,uint32(ac))=k
aT= *_i32(a,uint32(b)+104)
if aT!=0{goto H
}
I:ca=int32(*_u8(a,uint32(b)+99))
if ca!=1{goto b
}
H= *_i32(a,uint32(b)+104)
cb= *_i32(a,uint32(H)+12)
aY=cb-1
*_i32(a,uint32(H)+12)=aY
if aY==0{goto J
}
K:goto b
D:aF=8800869
bJ=Fn37997(m,aF)
a=m.M
U=bJ+1
y=Fn38022(m,U)
a=m.M
if y==0{goto m
}
if U==0{goto m
}
base.MemoryCopy(m,y,aF,U)
m:bK=Fn37997(m,y)
a=m.M
aG=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8922776
bL=Fn9952(m,y,bK)
a=m.M
*_i32(a,uint32(h)+16)=aG
*_i32(a,uint32(h)+12)=aG
*_i32(a,uint32(h)+8)=bL
Fn38023(m,y)
a=m.M
V=c+8
L:aH= *_i32(a,uint32(V))
if aH!=0{V=aH+12
goto L
}
*_i32(a,uint32(V))=h
bM= *_i32(a,uint32(b)+108)
aI=20
aJ=bM+aI
bN=Fn37997(m,aJ)
a=m.M
aK=0
i=Fn38022(m,aI)
a=m.M
*_i32(a,uint32(i)+4)=8
*_i32(a,uint32(i))=8934998
bO=Fn9952(m,aJ,bN)
a=m.M
*_i32(a,uint32(i)+16)=aK
*_i32(a,uint32(i)+12)=aK
*_i32(a,uint32(i)+8)=bO
W=c+8
M:aL= *_i32(a,uint32(W))
if aL!=0{W=aL+12
goto M
}
*_i32(a,uint32(W))=i
bP= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b)+32)=bP
X=Fn9949(m,8442666,b+32)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn37997(m,X)
a=m.M
aM=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=6
*_i32(a,uint32(j))=8699416
bS=Fn9952(m,X,bR)
a=m.M
*_i32(a,uint32(j)+16)=aM
*_i32(a,uint32(j)+12)=aM
*_i32(a,uint32(j)+8)=bS
Fn38023(m,X)
a=m.M
Y=c+8
N:aN= *_i32(a,uint32(Y))
if aN!=0{Y=aN+12
goto N
}
*_i32(a,uint32(Y))=j
z= *_i32(a,uint32(b)+108)
aO= *_i32(a,uint32(z)+4)
if aO&64!=0{goto b
}
bT= *_i32(a,uint32(z))
aP=bT-1
*_i32(a,uint32(z))=aP
if aP!=0{goto b
}
if aO&128!=0{goto O
}
Fn11415(m,z)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
O:Fn38023(m,z)
a=m.M
goto b
E:aa=Fn9993(m,c,8515948)
a=m.M
if aa!=0{goto P
}
Fn9991(m,c,8515948,12,9053814,6,0)
a=m.M
goto f
F:Z=Fn9993(m,c,8515948)
a=m.M
if Z==0{Fn9991(m,c,8515948,12,9053691,7,0)
a=m.M
goto f
}
Fn9945(m,Z,32)
a=m.M
Fn9941(m,Z,9053691,0)
a=m.M
goto f
P:Fn9945(m,aa,32)
a=m.M
Fn9941(m,aa,9053814,0)
a=m.M
goto f
H:ad=Fn9862(m,aT)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn37997(m,ad)
a=m.M
aU=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=8
*_i32(a,uint32(l))=8934998
b5=Fn9952(m,ad,b4)
a=m.M
*_i32(a,uint32(l)+16)=aU
*_i32(a,uint32(l)+12)=aU
*_i32(a,uint32(l)+8)=b5
Fn38023(m,ad)
a=m.M
ae=c+8
Q:aV= *_i32(a,uint32(ae))
if aV!=0{ae=aV+12
goto Q
}
*_i32(a,uint32(ae))=l
b6= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+48)=b6
af=Fn9949(m,8442666,b+48)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn37997(m,af)
a=m.M
aW=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=6
*_i32(a,uint32(n))=8699416
b9=Fn9952(m,af,b8)
a=m.M
*_i32(a,uint32(n)+16)=aW
*_i32(a,uint32(n)+12)=aW
*_i32(a,uint32(n)+8)=b9
Fn38023(m,af)
a=m.M
ag=c+8
R:aX= *_i32(a,uint32(ag))
if aX!=0{ag=aX+12
goto R
}
*_i32(a,uint32(ag))=n
goto I
J:aZ= *_i32(a,uint32(H)+8)
if aZ!=0{goto S
}
T:Fn38023(m,H)
a=m.M
goto K
S:Fn38023(m,aZ)
a=m.M
goto T
U:cd= *_i32(a,uint32(aj)+104)
o=cd
goto h
t:cc=int32(*_u8(a,uint32(aj)))
if cc!=1{goto U
}
goto u
v:a4= *(*int32)(unsafe.Add(a,_consts[13]))
if a4==0{al=a3
goto n
}
I=a4
V:ak= *_i32(a,uint32(I)+12)
if ak!=0{goto W
}
X:a5= *_i32(a,uint32(I)+32)
if a5!=0{I=a5
goto V
}
al=a3
n:B=al
goto i
Y:J= *_i32(a,uint32(I))
if J==0{goto Z
}
ch= *(*int32)(unsafe.Add(a,_consts[0]))
if ch==0{goto g
}
ci=int32(*_u8(a,uint32(J)+24))
if ci!=149{goto g
}
cj= *_i32(a,uint32(J)+20)
if cj!=0{goto g
}
a6= *(*int32)(unsafe.Add(a,_consts[32]))
if a6==0{goto g
}
ck= *_i32(a,uint32(a6)+20)
B=ck
goto i
W:ce=int32(*_u8(a,uint32(ak)))
if ce!=1{goto Y
}
goto X
Z:cf= *_i32(a,uint32(ak)+68)
cg= *_i32(a,uint32(cf)+20)
B=cg
goto i
g:cl= *_i32(a,uint32(J)+20)
al=cl
goto n
w:a7=8800869
co=Fn37997(m,a7)
a=m.M
am=co+1
C=Fn38022(m,am)
a=m.M
if C==0{goto o
}
if am==0{goto o
}
base.MemoryCopy(m,C,a7,am)
o:cp=Fn37997(m,C)
a=m.M
a8=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=4
*_i32(a,uint32(p))=8922776
cq=Fn9952(m,C,cp)
a=m.M
*_i32(a,uint32(p)+16)=a8
*_i32(a,uint32(p)+12)=a8
*_i32(a,uint32(p)+8)=cq
Fn38023(m,C)
a=m.M
an=c+8
aa:a9= *_i32(a,uint32(an))
if a9!=0{an=a9+12
goto aa
}
*_i32(a,uint32(an))=p
cr= *_i32(a,uint32(b)+108)
ba=20
bb=cr+ba
cs=Fn37997(m,bb)
a=m.M
bc=0
q=Fn38022(m,ba)
a=m.M
*_i32(a,uint32(q)+4)=8
*_i32(a,uint32(q))=8934998
ct=Fn9952(m,bb,cs)
a=m.M
*_i32(a,uint32(q)+16)=bc
*_i32(a,uint32(q)+12)=bc
*_i32(a,uint32(q)+8)=ct
ao=c+8
ab:bd= *_i32(a,uint32(ao))
if bd!=0{ao=bd+12
goto ab
}
*_i32(a,uint32(ao))=q
*_i32(a,uint32(b))=B
ap=Fn9949(m,8442666,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn37997(m,ap)
a=m.M
be=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=6
*_i32(a,uint32(r))=8699416
cw=Fn9952(m,ap,cv)
a=m.M
*_i32(a,uint32(r)+16)=be
*_i32(a,uint32(r)+12)=be
*_i32(a,uint32(r)+8)=cw
Fn38023(m,ap)
a=m.M
aq=c+8
ac:bf= *_i32(a,uint32(aq))
if bf!=0{aq=bf+12
goto ac
}
*_i32(a,uint32(aq))=r
D= *_i32(a,uint32(b)+108)
bg= *_i32(a,uint32(D)+4)
if bg&64!=0{goto b
}
cx= *_i32(a,uint32(D))
bh=cx-1
*_i32(a,uint32(D))=bh
if bh!=0{goto b
}
if bg&128!=0{goto ad
}
Fn11415(m,D)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
ad:Fn38023(m,D)
a=m.M
goto b
x:as=Fn9993(m,c,8515948)
a=m.M
if as!=0{goto ae
}
Fn9991(m,c,8515948,12,9053814,6,0)
a=m.M
goto e
y:ar=Fn9993(m,c,8515948)
a=m.M
if ar==0{Fn9991(m,c,8515948,12,9053691,7,0)
a=m.M
goto e
}
Fn9945(m,ar,32)
a=m.M
Fn9941(m,ar,9053691,0)
a=m.M
goto e
ae:Fn9945(m,as,32)
a=m.M
Fn9941(m,as,9053814,0)
a=m.M
goto e
A:av=Fn9862(m,bl)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn37997(m,av)
a=m.M
bm=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=8
*_i32(a,uint32(t))=8934998
cH=Fn9952(m,av,cG)
a=m.M
*_i32(a,uint32(t)+16)=bm
*_i32(a,uint32(t)+12)=bm
*_i32(a,uint32(t)+8)=cH
Fn38023(m,av)
a=m.M
aw=c+8
af:bn= *_i32(a,uint32(aw))
if bn!=0{aw=bn+12
goto af
}
*_i32(a,uint32(aw))=t
cI= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+16)=cI
ax=Fn9949(m,8442666,b+16)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=Fn37997(m,ax)
a=m.M
bo=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=6
*_i32(a,uint32(u))=8699416
cL=Fn9952(m,ax,cK)
a=m.M
*_i32(a,uint32(u)+16)=bo
*_i32(a,uint32(u)+12)=bo
*_i32(a,uint32(u)+8)=cL
Fn38023(m,ax)
a=m.M
ay=c+8
ag:bp= *_i32(a,uint32(ay))
if bp!=0{ay=bp+12
goto ag
}
*_i32(a,uint32(ay))=u
goto B
C:br= *_i32(a,uint32(K)+8)
if br!=0{goto ah
}
ai:Fn38023(m,K)
a=m.M
goto b
ah:Fn38023(m,br)
a=m.M
goto ai
}
func Fn11309(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Q,l,R,n,S,w,T,x,U,V,W,o,X,Y,p,Z int32
var q,aa,y,ab,z,ac,ad,ae,r,af,j,s,k,ag,ah,A int32
var f,B,b,ai,aj,g,ak,al,C,am,an,ao,ap,c,D,aq int32
var t,h,E,F,ar,i,as,G,at,au,av,aw,H,I,ax,ay int32
var az,aA,aB,J,u,aC,aD,aE,aF,v,K,L,aG,aH,aI,N int32
var aJ,O,aK,aL,e,d,P,aM,aN,aO int32
_=aN
Q=int32(*_u8(a,uint32(l1)+25))
if Q==1{goto m
}
n:Y=int32(*_u8(a,uint32(l1)+26))
if Y==1{goto o
}
p:j=int32(*_u8(a,uint32(l1)+27))
s= *_i32(a,uint32(l1)+12)
k=1
ag= *_i32(a,uint32(l0)+68)
ah= *_i32(a,uint32(l0)+64)
A=28
f=ag+ah*A
B=l1+A
if uint32(f)<=uint32(B){e=k
goto c
}
b=B
q:ai=int32(*_u8(a,uint32(b+25)))
if ai!=j{goto g
}
aj= *_i32(a,uint32(b+4))
if aj!=s{goto g
}
g=int32(*_u8(a,uint32(b+24)))
if uint32(g)<=186{goto r
}
C=g-187
if 11<uint32(C){goto s
}
if int32(1)<<(uint(C)%32)&3843!=0{goto e
}
ao=Fn11379(m,l0,b,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=ao
b:if d!=0{goto t
}
P=0
*_u8(a,uint32(l1)+26)=uint8(P)
*_i32(a,uint32(l1)+16)=P
aM=31
*_u8(a,uint32(l1)+24)=uint8(aM)
*_i32(a,uint32(l1)+8)= -1
aN=Fn11379(m,l0,l1,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
return
m:l= *_i32(a,uint32(l0)+124)
R= *_i32(a,uint32(l1)+4)
n=l+R<<4
S=int32(*_u8(a,uint32(n)+9))
if S==0{o=l
goto h
}
w= *_i32(a,uint32(n))
T= *_i32(a,uint32(w))
x=T-1
*_i32(a,uint32(w))=x
if x!=0{o=l
goto h
}
U= *_i32(a,uint32(n))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+124)
o=W
h:X= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(o+X<<4)+8)=1
goto n
a:return
o:p= *_i32(a,uint32(l0)+124)
Z= *_i32(a,uint32(l1)+8)
q=p+Z<<4
aa=int32(*_u8(a,uint32(q)+9))
if aa==0{r=p
goto i
}
y= *_i32(a,uint32(q))
ab= *_i32(a,uint32(y))
z=ab-1
*_i32(a,uint32(y))=z
if z!=0{r=p
goto i
}
ac= *_i32(a,uint32(q))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+124)
r=ae
i:af= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(r+af<<4)+8)=1
goto p
c:d=e
goto b
f:aI=int32(*_u8(a,uint32(l2)+9))
if aI==0{e=k
goto c
}
N= *_i32(a,uint32(l2))
aJ= *_i32(a,uint32(N))
O=aJ-1
*_i32(a,uint32(N))=O
if O!=0{e=k
goto c
}
aK= *_i32(a,uint32(l2))
Fn13802(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=1
goto b
u:u=0
aC= *_i32(a,uint32(l0)+28)
aD= *_i32(a,uint32(aC-12))
aE=int32(*_u8(a,uint32(l2)+8))
if int32(uint32(aD)>>(uint(aE)%32))&1==u{e=u
goto c
}
aF=int32(*_u8(a,uint32(l0)+5))
if aF&16!=0{e=u
goto c
}
*_i32(a,uint32(b+4))= -1
*_i32(a,uint32(b+24))=0
*_i64(a,uint32(b+8))= -1
v=b
v:K=v+28
L=int32(*_u8(a,uint32(v+52)))
if L==111{goto w
}
if L!=62{v=K
goto v
}
w:aG=Fn11379(m,l0,K,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d=aG
goto b
g:ay=int32(*_u8(a,uint32(b+26)))
if ay!=j{goto j
}
az= *_i32(a,uint32(b+8))
if az!=s{goto j
}
aA=Fn11382(m,l0,b,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=aA
goto b
e:if uint32(f)<=uint32(b){goto f
}
c=b
D=j
x:if D&255!=j{goto k
}
aq= *_i32(a,uint32(c)+4)
if aq!=s{goto k
}
t=1
h=int32(*_u8(a,uint32(c)+24))
if uint32(h)<=186{goto y
}
E=h-187
if 11<uint32(E){goto l
}
if int32(1)<<(uint(E)%32)&3843!=0{i=t
goto d
}
l:i=0
d:as=int32(*_u8(a,uint32(l2)+9))
if as!=0{goto z
}
A:au=Fn11379(m,l0,c,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto B
}
H=c+28
if i&base.B2i32(uint32(H)<uint32(f))==0{goto f
}
I=H
C:ax=int32(*_u8(a,uint32(c)+53))
c=I
D=ax
goto x
r:if g==48{goto e
}
if g==98{goto e
}
if g==124{goto u
}
ak=Fn11379(m,l0,b,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=ak
goto b
s:am=Fn11379(m,l0,b,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=am
goto b
D:ar= *_i32(a,uint32(c)+16)
i=base.B2i32(ar==1)
goto d
k:F=c+28
if uint32(f)<=uint32(F){goto f
}
I=F
goto C
y:if h==48{i=t
goto d
}
if h==70{goto D
}
if h!=98{goto l
}
i=t
goto d
z:G= *_i32(a,uint32(l2))
at= *_i32(a,uint32(G))
*_i32(a,uint32(G))=at+1
goto A
B:Fn13803(m,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=0
goto b
j:J=b+28
if uint32(J)<uint32(f){b=J
goto q
}
e=k
goto c
t: *_i32(a,uint32(l1)+4)= -1
*_i32(a,uint32(l1)+24)=0
*_i64(a,uint32(l1)+8)= -1
return
}
func Fn11594(m*base.Module){a:=m.M
var c,ad,ae,af,b,j,G,k,l,n,o,p,q,r,y,z int32
var ag,A,ah,H,I,ai,J,K,f,L,e,B,g,N,O,P int32
var aj,ak,al,am,an,Q,R,S,T,C,s,d,h,i,t,U int32
var u,v,ao,w,ap,aq,ar,V,W,as,at,au,av,aw,D,x int32
var X,Y,ax,Z,aa,E,ab,ac,ay,F,az,aA,aB,aC,aD,aE int32
var aF,aG,aH int32
var aI int64
_,_,_=am,aq,av
c=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto h
}
af=m.G0
b=af-400
m.G0=b
j=c
G= -1
k=c
l=c
n=c
o=c
p=c
q=c
r=c
y=c
z=c
i:switch G-1{case 0:goto j
case 1:goto k
default:}
*(*int32)(unsafe.Add(a,_consts[13]))=0
ag=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if ag==1{goto l
}
H= *(*int32)(unsafe.Add(a,_consts[34]))
I= *_i32(a,uint32(H))
if I==0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[21]))
J=I
K=H
f=ai
L=0
m:e=J
B=L
g=K
N=y
b:if B==0{goto n
}
if N==0{goto o
}
*(*int32)(unsafe.Add(a,_consts[21]))=f
*_i32(a,uint32(b)+368)=g
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=p
*_i32(a,uint32(b)+384)=r
*_i32(a,uint32(b)+388)=n
*_i32(a,uint32(b)+392)=q
*_i32(a,uint32(b)+396)=k
Fn37753(m,1)
a=m.M
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
p:m.G0=b+400
return
a:goto p
c:ax=int32(m.ExcTag)
aI=int64(m.ExcVals[0])
m.ExcPending=0
if ax==0{goto q
}
m.ExcPending=1
r:return
d:C=R
s=S
d=n
h=p
i=q
t=r
U=y
u=T
e:if C==0{goto s
}
if U!=0{goto t
}
as= *_i32(a,uint32(t))
*_i32(a,uint32(b)+368)=l
*_i32(a,uint32(b)+372)=j
*_i32(a,uint32(b)+376)=o
*_i32(a,uint32(b)+380)=h
*_i32(a,uint32(b)+384)=t
*_i32(a,uint32(b)+392)=i
*_i32(a,uint32(b)+396)=s
*_i32(a,uint32(b)+388)=d
at=int32(*_u8(a,uint32(d)+76))
au= *_i32(a,uint32(d)+84)
av=m.T0[as].(func(*base.Module,int32,int32)int32)(m,at,au)
a=m.M
aw=m.ExcPending
if aw!=0{Y=u
goto c
}
*(*int32)(unsafe.Add(a,_consts[21]))=h
D=d
x=i
f:X=s-1
if X!=0{goto u
}
goto a
j:J=j
K=l
f=o
L=1
goto m
k:R=1
S=k
T=z
goto d
l:A= *(*int32)(unsafe.Add(a,_consts[35]))
if A==0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[36]))
R=0
S=A
T=ah+A<<5
goto d
n: *(*int32)(unsafe.Add(a,_consts[21]))=b+16
O=b+16
P=b+12
if P!=0{*_i32(a,uint32(O)+4)=1
*_i32(a,uint32(O))=P
B=1
N=0
goto b
}
base.Wasm_trap_unreachable()
for{}
v:e=Q
B=0
g=g+4
goto b
o: *_i32(a,uint32(b)+368)=g
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=p
*_i32(a,uint32(b)+384)=r
*_i32(a,uint32(b)+388)=n
*_i32(a,uint32(b)+392)=q
*_i32(a,uint32(b)+396)=k
*_i32(a,uint32(b)+372)=e
aj=int32(*_u8(a,uint32(e)+76))
ak= *_i32(a,uint32(e)+84)
al= *_i32(a,uint32(e)+40)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,aj,ak)
a=m.M
an=m.ExcPending
if an!=0{Y=z
goto c
}
*(*int32)(unsafe.Add(a,_consts[21]))=f
Q= *_i32(a,uint32(g)+4)
if Q!=0{goto v
}
goto a
u:C=0
s=X
d=D
i=x
u=x
goto e
t: *(*int32)(unsafe.Add(a,_consts[21]))=h
*_i32(a,uint32(b)+368)=l
*_i32(a,uint32(b)+372)=j
*_i32(a,uint32(b)+376)=o
*_i32(a,uint32(b)+380)=h
*_i32(a,uint32(b)+384)=t
*_i32(a,uint32(b)+388)=d
*_i32(a,uint32(b)+392)=i
*_i32(a,uint32(b)+396)=s
Fn37753(m,1)
a=m.M
base.Wasm_trap_unreachable()
for{}
s:v=u-32
ao=int32(*_u8(a,uint32(u-24)))
if ao==0{D=d
x=v
goto f
}
w= *_i32(a,uint32(v))
ap= *_i32(a,uint32(w)+40)
if ap==0{D=w
x=v
goto f
}
aq=28089328
ar= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=b+192
V=b+192
W=b+12
if W!=0{*_i32(a,uint32(V)+4)=2
*_i32(a,uint32(V))=W
C=1
d=w
h=ar
i=v
t=w+40
U=0
goto e
}
base.Wasm_trap_unreachable()
for{}
q:Z=int32(aI)
m.G0=b
aa= *_i32(a,uint32(Z+4))
E= *_i32(a,uint32(Z))
ab=b+12
ac= *_i32(a,uint32(E)+4)
if ac==0{goto g
}
if ab==0{goto g
}
ay= *_i32(a,uint32(E))
if ay==ab{goto w
}
F=0
x:if F!=0{goto y
}
Fn14365(m,E,aa)
a=m.M
aH=m.ExcPending
if aH!=0{goto r
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
w:F=ac
goto x
y:az= *_i32(a,uint32(b)+396)
aA= *_i32(a,uint32(b)+392)
aB= *_i32(a,uint32(b)+388)
aC= *_i32(a,uint32(b)+384)
aD= *_i32(a,uint32(b)+380)
aE= *_i32(a,uint32(b)+376)
aF= *_i32(a,uint32(b)+372)
aG= *_i32(a,uint32(b)+368)
j=aF
G=F
k=az
l=aG
n=aB
o=aE
p=aD
q=aA
r=aC
y=aa
z=Y
goto i
}
func Fn11784(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,ac,b,ad,ae,af,ag,ah,i,ai,aj,x,ak,al,c,am int32
var y,z,A,B,C,d,p,D,an,E,ao,ap,q,aq,F,ar int32
var as,j,G,H,r,s,at,I,au,av,e,J,K,aw,k,L int32
var ax,f,ay,az,t,u,g,aA,aB,aC,N,aD,aE,l,aF,O int32
var P,Q,aG,aH,aI,aJ,aK,aL,R,S,aM,aN,T,U,aO,n int32
var V,aP,h,v,o,aQ,W,X,Y,aR,aS,aT,w,aU,aV,aW int32
var Z,aa int32
_,_=aK,aV
ab=0
ac=m.G0
b=ac-32
m.G0=b
*_u8(a,uint32(b)+31)=uint8(ab)
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+31
ae=Fn11538(m,ad,9136266,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto b
}
ag=Fn13254(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ag
i=1
ai=int32(*_u8(a,uint32(b)+31))
if ai==i{goto h
}
T= *(*int32)(unsafe.Add(a,_consts[37]))
U= *_i32(a,uint32(T)+20)
if U==0{goto b
}
aO= *_i32(a,uint32(T)+16)
n=aO
V=U<<5
i:aP=int32(*_u8(a,uint32(n+8)))
if aP==0{goto e
}
h= *_i32(a,uint32(n))
v= *_i32(a,uint32(h)+16)
if v==0{goto e
}
o= *_i32(a,uint32(h))
aQ= *_i32(a,uint32(h)+4)
W= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+16)=W
*_i32(a,uint32(b)+12)=aQ
*_i32(a,uint32(b)+8)=o
if W&65280==0{w=v
goto f
}
X= *_i32(a,uint32(o)+4)
if X&15!=8{goto j
}
Y=0
k:if Y==0{goto l
}
Fn13807(m,b+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(h)+16)
w=aT
f:aU= *_i32(a,uint32(l1))
aV=Fn13285(m,aU,w,b+8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
e:Z=32
aa=V-Z
if aa!=0{n=n+Z
V=aa
goto i
}
b:m.G0=b+32
return
a:return
h:aj= *(*int32)(unsafe.Add(a,_consts[38]))
x=Fn11470(m,aj+2,16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[38]))
c=Fn11462(m,al<<2+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(c))=8802553
y= *(*int32)(unsafe.Add(a,_consts[35]))
if y==0{e=i
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[36]))
A=134217727
B=y+A
C=B&A
if C!=0{goto m
}
r=z
s=i
n:at=int32(*_u8(a,uint32(r)+8))
if at==0{e=s
goto c
}
I= *_i32(a,uint32(r))
au= *_i32(a,uint32(I)+84)
av= *_i32(a,uint32(I)+20)
*_i32(a,uint32(c+au<<2))=av
e=s+1
c: *_i32(a,uint32(c+e<<2))=8661596
J= *(*int32)(unsafe.Add(a,_consts[37]))
K= *_i32(a,uint32(J)+20)
if K!=0{goto o
}
p:Fn11415(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn11415(m,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
m:d=z
p=i
D=(C+1)&268435454
q:an=int32(*_u8(a,uint32(d+8)))
if an!=0{goto r
}
q=p
s:aq=int32(*_u8(a,uint32(d+40)))
if aq!=0{goto t
}
j=q
u:G=d- -64
H=D-2
if H!=0{d=G
p=j
D=H
goto q
}
if B&1!=0{e=j
goto c
}
r=G
s=j
goto n
r:E= *_i32(a,uint32(d))
ao= *_i32(a,uint32(E)+84)
ap= *_i32(a,uint32(E)+20)
*_i32(a,uint32(c+ao<<2))=ap
q=p+1
goto s
t:F= *_i32(a,uint32(d+32))
ar= *_i32(a,uint32(F)+84)
as= *_i32(a,uint32(F)+20)
*_i32(a,uint32(c+ar<<2))=as
j=q+1
goto u
o:aw= *_i32(a,uint32(J)+16)
k=aw
L=K<<5
v:ax=int32(*_u8(a,uint32(k+8)))
if ax==0{goto d
}
f= *_i32(a,uint32(k))
ay= *_i32(a,uint32(f)+16)
if ay==0{goto d
}
az= *_i32(a,uint32(f)+12)
t=int32(uint32(az)>>8)
if t!=8388607{goto w
}
u=e
x:g=x+u<<4
aA=int32(*_u8(a,uint32(g)+8))
if aA==0{goto y
}
z:l= *_i32(a,uint32(f))
aF= *_i32(a,uint32(f)+4)
O= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+16)=O
*_i32(a,uint32(b)+12)=aF
*_i32(a,uint32(b)+8)=l
if O&65280==0{goto g
}
P= *_i32(a,uint32(l)+4)
if P&15!=8{goto A
}
Q=0
B:if Q==0{goto C
}
Fn13807(m,b+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g:aI= *_i32(a,uint32(g))
aJ= *_i32(a,uint32(f)+16)
aK=Fn13285(m,aI,aJ,b+8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d:R=32
S=L-R
if S!=0{k=k+R
L=S
goto v
}
goto p
w:if uint32(e)<uint32(t){goto d
}
u=t
goto x
y:aB=Fn13254(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=aB
N= *_i32(a,uint32(c+u<<2))
aD=Fn37997(m,N)
a=m.M
Fn11557(m,l1,N,aD,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto z
A:Q=P&128
goto B
C:aG= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aG+1
goto g
j:Y=X&128
goto k
l:aR= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aR+1
w=v
goto f
}
func Fn12457(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,h,R,i,S,T,d,e,t,U,n,V,W,u,X,o int32
var Y,Z,aa,ab,v,f,ac,w,p,ad,x,ae,y,q,z,af int32
var ag,ah,j,ai,aj,b,A,ak,al,am,k,an,ao,c,B,ap int32
var C,aq,D,ar,as,E,F,at,G,au,H,av,aw,I,J,g int32
var ax,K,r,ay,L,az,aA,aB,N,aC,aD,O,aE,aF,aG,P int32
var s,aH,aI,l int32
Q= *_i32(a,uint32(l1)+8)
h=l0+Q
R= *_i32(a,uint32(l1)+4)
i=l0+R
S=int32(*_u8(a,uint32(i)+8))
if S!=6{goto d
}
T=int32(*_u8(a,uint32(h)+8))
if T!=6{goto d
}
d= *_i32(a,uint32(h))
e= *_i32(a,uint32(i))
t= *_i32(a,uint32(e)+16)
if t==0{goto j
}
u= *_i32(a,uint32(d)+16)
if u==0{goto k
}
aa= *_i32(a,uint32(e)+4)
ab= *_i32(a,uint32(d)+4)
v=t+u
f=Fn11462(m,(v+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(f)+16)=v
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
w=f+20
p= *_i32(a,uint32(e)+16)
if p!=0{goto l
}
m:ad= *_i32(a,uint32(d)+16)
x=ad+1
if x!=0{goto n
}
o: *_i32(a,uint32(f)+4)=aa&ab&512|22
ae= *_i32(a,uint32(l1)+12)
y=l0+ae
*_i32(a,uint32(y))=f
q=y
e: *_i32(a,uint32(q)+8)=262
l=l1
c:return l+28
d: *_i32(a,uint32(l0))=l1
z=int32(*_u8(a,uint32(i)+8))
if z!=6{goto p
}
j= *_i32(a,uint32(i))
ai=int32(*_u8(a,uint32(j)+4))
if ai&64!=0{b=j
goto f
}
aj= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aj+1
b=j
f:A=int32(*_u8(a,uint32(h)+8))
if A!=6{goto q
}
k= *_i32(a,uint32(h))
an=int32(*_u8(a,uint32(k)+4))
if an&64!=0{c=k
goto g
}
ao= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ao+1
c=k
g:B= *_i32(a,uint32(b)+16)
if B==0{goto r
}
F= *_i32(a,uint32(c)+16)
if F==0{goto s
}
J=B+F
g=Fn11462(m,(J+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(g)+16)=J
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g))=1
K=g+20
r= *_i32(a,uint32(b)+16)
if r!=0{goto t
}
u:ay= *_i32(a,uint32(c)+16)
L=ay+1
if L!=0{goto v
}
w:az= *_i32(a,uint32(c)+4)
aA= *_i32(a,uint32(b)+4)
aB= *_i32(a,uint32(l1)+12)
N=l0+aB
*_i32(a,uint32(N))=g
*_i32(a,uint32(N)+8)=262
*_i32(a,uint32(g)+4)=az&aA&512|22
aC=int32(*_u8(a,uint32(b)+4))
if aC&64!=0{goto h
}
aD= *_i32(a,uint32(b))
O=aD-1
*_i32(a,uint32(b))=O
if O!=0{goto h
}
Fn11415(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
h:aF=int32(*_u8(a,uint32(c)+4))
if aF&64!=0{goto b
}
aG= *_i32(a,uint32(c))
P=aG-1
*_i32(a,uint32(c))=P
if P!=0{goto b
}
s=c
i:Fn11415(m,s)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:aI= *_i32(a,uint32(l0))
l=aI
goto c
j:U= *_i32(a,uint32(l1)+12)
n=l0+U
*_i32(a,uint32(n))=d
V=int32(*_u8(a,uint32(d)+4))
if V&64==0{W= *_i32(a,uint32(d))
*_i32(a,uint32(d))=W+1
q=n
goto e
}
*_i32(a,uint32(n)+8)=6
l=l1
goto c
k:X= *_i32(a,uint32(l1)+12)
o=l0+X
*_i32(a,uint32(o))=e
Y=int32(*_u8(a,uint32(e)+4))
if Y&64==0{Z= *_i32(a,uint32(e))
*_i32(a,uint32(e))=Z+1
q=o
goto e
}
*_i32(a,uint32(o)+8)=6
l=l1
goto c
a:return 0
l:base.MemoryCopy(m,w,e+20,p)
goto m
n:base.MemoryCopy(m,w+p,d+20,x)
goto o
p:if z==0{goto x
}
y:ag=Fn13655(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b=ag
goto f
x:Fn12084(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto y
q:if A==0{goto z
}
A:al=Fn13655(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=al
goto g
z:Fn12086(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto A
r:ap= *_i32(a,uint32(l1)+12)
C=l0+ap
*_i32(a,uint32(C))=c
aq= *_i32(a,uint32(c)+4)
if aq&64!=0{goto B
}
D=262
C: *_i32(a,uint32(C)+8)=D
ar=int32(*_u8(a,uint32(b)+4))
if ar&64!=0{goto b
}
as= *_i32(a,uint32(b))
E=as-1
*_i32(a,uint32(b))=E
if E==0{s=b
goto i
}
goto b
B:D=6
goto C
s:at= *_i32(a,uint32(l1)+12)
G=l0+at
*_i32(a,uint32(G))=b
au= *_i32(a,uint32(b)+4)
if au&64!=0{goto D
}
H=262
E: *_i32(a,uint32(G)+8)=H
av=int32(*_u8(a,uint32(c)+4))
if av&64!=0{goto b
}
aw= *_i32(a,uint32(c))
I=aw-1
*_i32(a,uint32(c))=I
if I==0{s=c
goto i
}
goto b
D:H=6
goto E
t:base.MemoryCopy(m,K,b+20,r)
goto u
v:base.MemoryCopy(m,K+r,c+20,L)
goto w
}
func Fn12570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ar,e,as,i,L,at,au,o,av,aw,ax,ay,b,d,az,aA int32
var aB,aC,aD,h,p,aE,N,q,O,j,k,P,aF,aG,Q,r int32
var R,s,f,aH,t,u,aI,S,v,w,x,T,U,V,y,W int32
var z,aJ,aK,aL,aM,aN,X,aO,Y,aP,aQ,aR,g,Z,aS,aa int32
var aT,aU,l,aV,aW,A,B,aX,ab,C,D,E,ac,ad,ae,F int32
var af,G,H,aY,ag,aZ,a0,c,a1,a2,ah,a3,ai,aj,ak,a4 int32
var I,al,a5,n,a6,am,a7,a8,an,ao,a9,ba,bb,bc,ap,bd int32
var be,J int32
var aq,bf,bg,K,bh,bi int64
_,_=aB,bf
ar=m.G0
e=ar-32
m.G0=e
*_i32(a,uint32(l0))=l1
as= *_i32(a,uint32(l1)+4)
i=l0+as
L=int32(*_u8(a,uint32(i)+8))
if L==6{goto g
}
if L==0{goto q
}
r:o=Fn13649(m,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if o!=0{b=o
d=o
goto h
}
aw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aw)+8)=0
ax= *_i32(a,uint32(l0))
J=ax
i:m.G0=e+32
return J
h:az=int32(*_u8(a,uint32(l1)+16))
if az&10!=0{goto s
}
aA=int32(*_u8(a,uint32(l0)+26))
if aA&16==0{goto t
}
u:aD= *_i32(a,uint32(l0)+36)
h=aD
v:aq= *_i64(a,uint32(b)+8)
if aq==0{goto w
}
K=aq
x:p= *_i32(a,uint32(h)+16)
aE= *_i32(a,uint32(h)+12)
N= *_i32(a,uint32(p+(aE|base.I32_wrap_i64(K))<<2))
if N== -1{goto y
}
q=N+p
O= *_i32(a,uint32(q)+24)
if O==b{s=q
goto j
}
j=q
k=O
z:bh= *_i64(a,uint32(j)+16)
if bh!=K{goto d
}
if k==0{goto d
}
P= *_i32(a,uint32(k)+16)
aF= *_i32(a,uint32(b)+16)
if P!=aF{goto d
}
aG=Fn37983(m,k+20,b+20,P)
a=m.M
if aG==0{s=j
goto j
}
d:Q= *_i32(a,uint32(j)+12)
if Q== -1{goto A
}
r=Q+p
R= *_i32(a,uint32(r)+24)
if R!=b{j=r
k=R
goto z
}
s=r
j:f=s
k:if f==0{goto B
}
aU=int32(*_u8(a,uint32(f)+8))
if aU!=12{c=f
goto b
}
l= *_i32(a,uint32(f))
aV=int32(*_u8(a,uint32(l)+8))
if aV!=0{goto l
}
aW= *(*int32)(unsafe.Add(a,_consts[39]))
A= *_i32(a,uint32(aW)+88)
if b==A{goto c
}
B= *_i32(a,uint32(b)+16)
aX= *_i32(a,uint32(A)+16)
if B==aX{goto C
}
D:H=28089048
switch l2-1{case 0:goto E
default:case 2,4:c=H
goto b
}
aY= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e)+20)=b
if aY&2!=0{goto F
}
ag=9844351
G: *_i32(a,uint32(e)+16)=ag
Fn13870(m,2,9200675,e+16)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if l2!=2{c=H
goto b
}
a0= *(*int32)(unsafe.Add(a,_consts[0]))
if a0!=0{c=H
goto b
}
*_i32(a,uint32(l)+8)=1
l:c=l
b:if d==0{goto e
}
a1=int32(*_u8(a,uint32(d)+4))
if a1&64!=0{goto e
}
a2= *_i32(a,uint32(d))
ah=a2-1
*_i32(a,uint32(d))=ah
if ah!=0{goto e
}
Fn11415(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e:switch l2{case 0,3:goto H
default:}
a7= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a7))=c
a8= *_i32(a,uint32(l1)+12)
an=a8
ao=12
I: *_i32(a,uint32(l0+an)+8)=ao
a9= *_i32(a,uint32(l0))
J=a9+28
goto i
g:ay= *_i32(a,uint32(i))
b=ay
d=0
goto h
q:Fn12084(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(i)+8))
if au==6{goto g
}
goto r
a:return 0
c:Fn13172(m,l2,l1,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if d==0{goto f
}
bb=int32(*_u8(a,uint32(d)+4))
if bb&64!=0{goto f
}
bc= *_i32(a,uint32(d))
ap=bc-1
*_i32(a,uint32(d))=ap
if ap!=0{goto f
}
Fn11415(m,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
f:be= *_i32(a,uint32(l0))
J=be+28
goto i
s:h=28089216
goto v
t:aB=Fn12041(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto u
w:bf=Fn13772(m,b)
a=m.M
bg= *_i64(a,uint32(b)+8)
K=bg
goto x
y:f=0
goto k
A:f=0
goto k
B:aH= *(*int32)(unsafe.Add(a,_consts[39]))
t= *_i32(a,uint32(aH)+88)
if b==t{goto c
}
u= *_i32(a,uint32(b)+16)
aI= *_i32(a,uint32(t)+16)
if u==aI{goto J
}
K:switch l2-1{case 0:goto L
default:case 2,4:c=28089048
goto b
}
aL=int32(*_u8(a,uint32(b)+4))
if aL&64==0{goto M
}
N:aN= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e)+4)=b
if aN&2!=0{goto O
}
X=9844351
P: *_i32(a,uint32(e))=X
Fn13870(m,2,9200675,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Y=28089048
if l2!=2{g=Y
goto m
}
aP= *(*int32)(unsafe.Add(a,_consts[0]))
if aP!=0{g=Y
goto m
}
aQ=Fn13286(m,h,b,28089048)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
g=aQ
m:Z= *_i32(a,uint32(b)+4)
if Z&64!=0{c=g
goto b
}
aS= *_i32(a,uint32(b))
aa=aS-1
*_i32(a,uint32(b))=aa
if aa!=0{c=g
goto b
}
if Z&128!=0{goto Q
}
Fn11415(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=g
goto b
J:S=20
v=0
if u==v{z=v
goto n
}
w=b+S
x=t+S
T=u
R:U=int32(*_u8(a,uint32(w)))
V=int32(*_u8(a,uint32(x)))
if U==V{goto S
}
z=U-V
n:if z==0{goto c
}
goto K
S:y=1
W=T-y
if W!=0{w=w+y
x=x+y
T=W
goto R
}
z=v
goto n
L:aJ=Fn13285(m,h,b,28089048)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=aJ
goto b
M:aM= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aM+1
goto N
O:X=9605829
goto P
Q:Fn38023(m,b)
a=m.M
c=g
goto b
C:ab=20
C=0
if B==C{G=C
goto o
}
D=b+ab
E=A+ab
ac=B
T:ad=int32(*_u8(a,uint32(D)))
ae=int32(*_u8(a,uint32(E)))
if ad==ae{goto U
}
G=ad-ae
o:if G==0{goto c
}
goto D
U:F=1
af=ac-F
if af!=0{D=D+F
E=E+F
ac=af
goto T
}
G=C
goto o
E: *_i32(a,uint32(l)+8)=1
goto l
F:ag=9605829
goto G
H:ai= *_i32(a,uint32(c)+8)
if ai&65280==0{n=c
goto p
}
if ai&255==10{goto V
}
I=c
W:al= *_i32(a,uint32(I))
a5= *_i32(a,uint32(al))
*_i32(a,uint32(al))=a5+1
n=I
p:a6= *_i32(a,uint32(n)+8)
am= *_i32(a,uint32(l1)+12)
bi= *_i64(a,uint32(n))
*_i64(a,uint32(l0+am))=bi
an=am
ao=a6
goto I
V:aj= *_i32(a,uint32(c))
ak=aj+8
a4=int32(*_u8(a,uint32(aj)+17))
if a4==0{n=ak
goto p
}
I=ak
goto W
}
func Fn13297(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var o,p,S,T,U,V,f,W,X,Y,Z,aa,b,ab,ac,ad int32
var ae,af,ag,ah,i,ai,aj,q,ak,al,am,c,an,ao,ap,aq int32
var r,s,t,j,u,ar,v,as,w,x,k,at,y,au,av,aw int32
var z,A,B,e,ax,C,ay,az,aA,aB,aC,aD,D,g,E,l int32
var F,G,n,H,I,J,K,L,aE,aF,aG,aH,N,O,h int32
var P,d,aI,aJ,Q,R int64
_,_,_,_=U,X,Z,av
o= *_i32(a,uint32(l0)+8)
if o&4!=0{goto g
}
if o&8!=0{goto h
}
ar= *_i32(a,uint32(l0)+28)
v= *_i32(a,uint32(l0)+16)
as= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v+(as|base.I32_wrap_i64(l1))<<2))
if w!= -1{goto i
}
j:au= *_i32(a,uint32(l0)+20)
if uint32(au)<uint32(ar){goto b
}
av=Fn13288(m,l0,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:z= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=z+1
A= *_i32(a,uint32(l0)+16)
B=z<<5
e=A+B
ax= *_i32(a,uint32(l0)+12)
C=(ax|base.I32_wrap_i64(l1))<<2
ay= *_i32(a,uint32(A+C))
*_i32(a,uint32(e)+12)=ay
az= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(az+C))=B
aJ= *_i64(a,uint32(l0)+40)
if aJ<=l1{goto k
}
l: *_i32(a,uint32(e)+24)=0
*_i64(a,uint32(e)+16)=l1
aA= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aA+1
aB= *_i32(a,uint32(l2)+4)
aC= *_i32(a,uint32(l2)+8)
aD= *_i32(a,uint32(l2))
*_i32(a,uint32(e))=aD
N=aB
O=aC
h=e
m: *_i32(a,uint32(h)+8)=O
*_i32(a,uint32(h)+4)=N
return h
c:D= *_i32(a,uint32(l0)+16)
g=base.I32_wrap_i64(l1)
E=D+g<<4
l= *_i32(a,uint32(l0)+20)
if uint64(l1)<=uint64(base.I64_extend_i32_u(l)){goto d
}
if l==g{goto d
}
F=4
G=l<<(uint(F)%32)
n=G+D+8
H=g<<(uint(F)%32)-G
n: *_i32(a,uint32(n))=0
I=16
J=H-I
if J!=0{n=n+I
H=J
goto n
}
d:K=1
L=g+K
*_i32(a,uint32(l0)+20)=L
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(L)
aE= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aE+K
aF= *_i32(a,uint32(l2)+4)
aG= *_i32(a,uint32(l2)+8)
aH= *_i32(a,uint32(l2))
*_i32(a,uint32(E))=aH
N=aF
O=aG
h=E
goto m
g:p= *_i32(a,uint32(l0)+20)
if uint64(l1)<uint64(base.I64_extend_i32_u(p)){goto o
}
f= *_i32(a,uint32(l0)+28)
P=base.I64_extend_i32_u(f)
if uint64(l1)<uint64(P){goto c
}
if uint64(P)<=uint64(int64(uint64(l1)>>1)){goto e
}
W= *_i32(a,uint32(l0)+24)
if uint32(W)<=uint32(int32(uint32(f)>>1)){goto e
}
X=Fn13260(m,l0,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
o:S= *_i32(a,uint32(l0)+16)
T=int32(*_u8(a,uint32(S+base.I32_wrap_i64(l1)<<4)+8))
if T!=0{goto p
}
U=Fn13267(m,l0,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
p:return 0
a:return 0
e:if uint32(f)<=uint32(p){goto q
}
r:Z=Fn13267(m,l0,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
q: *_i32(a,uint32(l0)+28)=f<<1
goto r
h:b= *_i32(a,uint32(l0)+28)
if uint64(l1)<uint64(base.I64_extend_i32_u(b)){goto s
}
ak=int32(*_u8(a,uint32(l0)+4))
if ak&128!=0{goto t
}
if b==8{goto u
}
ap=Fn11462(m,b*40)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
r=ap
v:s=0
t=s-b<<1
*_i32(a,uint32(l0)+12)=t
*_i32(a,uint32(l0)+8)=16
j=b<<3
u=r+j
*_i32(a,uint32(l0)+16)=u
if j==s{goto b
}
base.MemoryFill(m,u+t<<2,int32(255),j)
goto b
s:ab=int32(*_u8(a,uint32(l0)+4))
if ab&128!=0{goto w
}
if b==8{goto x
}
ag=Fn11462(m,b<<4|8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i=ag
f:ai=20
*_u8(a,uint32(l0)+8)=uint8(ai)
aj= *_i32(a,uint32(l0)+12)
q=i-aj<<2
*_i32(a,uint32(l0)+16)=q
*_i64(a,uint32(q-8))= -1
goto c
w:ac=Fn11413(m,b<<4|8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i=ac
goto f
x:ae=Fn11446(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
i=ae
goto f
t:al=Fn11413(m,b*40)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=al
goto v
u:c=Fn11450(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
ao=16
*_u8(a,uint32(l0)+8)=uint8(ao)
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
i:x=w
y:k=x+v
aI= *_i64(a,uint32(k)+16)
if aI!=l1{goto z
}
at= *_i32(a,uint32(k)+24)
if at==0{return 0
}
z:y= *_i32(a,uint32(k)+12)
if y!= -1{x=y
goto y
}
goto j
k:Q=l1+1
if Q<l1{goto A
}
R=Q
B: *_i64(a,uint32(l0)+40)=R
goto l
A:R=9223372036854775807
goto B
}
func Fn14230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,C,ao,p,O,ap,P,D,f,aq,h,q,c,k,E,Q int32
var r,s,R,l,S,T,t,U,u,v,V,F,G,ar,H,w int32
var W,X,n,x,Y,Z,o,aa,ab,as,ac,y,at,au,ad,av int32
var z,ae,g,af,aw,ag,ah,A,d,ai,ax,aj,ak,ay,al,b int32
var am,B,I,e,J,i,an,K,L,N int64
j=0
am=base.I64_extend_i32_u(l1)
C= *_i32(a,uint32(l0)+68)
B=base.I64_extend_i32_u(C)
if uint32(C)<uint32(l1){D=j
goto c
}
if uint64(B-am)<4{D=0
goto c
}
ao= *_i32(a,uint32(l0)+64)
p= *_i32(a,uint32(ao+l1))
O=8
ap=int32(*_u8(a,uint32(l0)+72))
if ap!=0{goto f
}
P=p
g:D=P
c:I=am+4
if uint64(B)<uint64(I){b=j
goto a
}
if uint64(B-I)<8{b=j
goto a
}
f= *_i32(a,uint32(l0)+64)
aq=int32(*_u8(a,uint32(l0)+72))
h=aq&1
e=B
q=C
J=I
c=j
k=D
E=j
h:Q=f+base.I32_wrap_i64(J)
r= *_i32(a,uint32(Q))
s= *_i32(a,uint32(Q+4))
R=8
if h!=0{goto i
}
l=s
j:if l== -1{goto k
}
if uint32(l3)<=uint32(l){b=c
goto a
}
i=base.I64_extend_i32_u(l)<<3+base.I64_extend_i32_u(l2)
an=e-i
S=base.B2i32(uint64(i)<=uint64(e))&base.B2i32(7<uint64(an))
if S==0{goto b
}
T=f+base.I32_wrap_i64(i)
t= *_i32(a,uint32(T+4))
U=8
if h!=0{goto l
}
u=t
m:if uint32(q)<uint32(u){goto b
}
v= *_i32(a,uint32(T))
V=8
if h!=0{goto n
}
F=v
o:if uint64(e-base.I64_extend_i32_u(u))<=uint64(base.I64_extend_i32_u(F)){goto b
}
G=u+f
if G==0{goto b
}
ar=int32(*_u8(a,uint32(F+G)))
if ar==0{ac=G
goto p
}
b:H=0
if uint64(e)<uint64(i){n=H
goto d
}
if uint64(an)<4{n=0
goto d
}
w= *_i32(a,uint32(f+base.I32_wrap_i64(i)))
W=8
if h!=0{goto q
}
X=w
r:n=X
d:K=i+4
if uint64(e)<uint64(K){o=H
goto e
}
if uint64(e-K)<4{o=H
goto e
}
x= *_i32(a,uint32(f+base.I32_wrap_i64(K)))
Y=8
if h!=0{goto s
}
Z=x
t:o=Z
e:aa=0
if S&base.B2i32(n!=aa)==aa{b=c
goto a
}
if uint32(q)<uint32(o){b=c
goto a
}
if uint64(e-base.I64_extend_i32_u(o))<uint64(base.I64_extend_i32_u(n)){b=c
goto a
}
ab=o+f
as=int32(*_u8(a,uint32(ab+n-1)))
if as!=0{b=c
goto a
}
ac=ab
p:y= -680
u:at= *_i32(a,uint32(y)+uint32(_consts[40]))
au=Fn37990(m,ac,at)
a=m.M
if au!=0{goto v
}
av= *_i32(a,uint32(y)+uint32(_consts[41]))
z=av
w:if uint32(q)<uint32(k){b=c
goto a
}
ae=8
if h!=0{goto x
}
g=r
y:if uint64(e-base.I64_extend_i32_u(k))<uint64(base.I64_extend_i32_u(g)){b=c
goto a
}
af= *_i32(a,uint32(l5))
aw=Fn37997(m,z)
a=m.M
ag=aw+g
ah=ag+8
if uint32(af)<uint32(ah){b=c
goto a
}
*_i32(a,uint32(l5))=af-ah
A=ag+E
d=Fn38025(m,c,A+1)
a=m.M
if d==0{b=c
goto a
}
ai=d+E
if g!=0{goto z
}
A:ax=Fn37997(m,z)
a=m.M
aj=ax+1
if aj!=0{goto B
}
C:if l== -1{goto D
}
al= *_i32(a,uint32(l0)+68)
L=base.I64_extend_i32_u(al)
N=J+8
if uint64(N)<=uint64(L){goto E
}
b=d
a:Fn38023(m,b)
a=m.M
return 0
f:P=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(p,O)
goto g
F:b=d
goto a
i:l=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(s,R)
goto j
k:z=9844351
goto w
l:u=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(t,U)
goto m
n:F=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(v,V)
goto o
q:X=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(w,W)
goto r
s:Z=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(Y)%32))^base.I32_rotr(x,Y)
goto t
v:ad=y+8
if ad!=0{y=ad
goto u
}
b=c
goto a
x:g=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(r,ae)
goto y
z:base.MemoryCopy(m,ai,f+k,g)
goto A
B:base.MemoryCopy(m,g+ai,z,aj)
goto C
E:if 7<uint64(L-N){e=L
q=al
J=N
c=d
k=g+k
E=A
goto h
}
goto F
G: *_i32(a,uint32(l4))=ak
return d
D:if A==0{goto H
}
ak=A-1
ay=int32(*_u8(a,uint32(d+ak)))
if ay==0{goto G
}
b=d
goto a
H:b=d
goto a
}
func Fn14833(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var eG,d,eH,eI,eJ,eK,bC,z,b,n,o,p,q,A,B,bD int32
var eL,r,e,c,f,eM,eN,ag,eO,bE,eP,bF,bG,ah,bH,C int32
var eQ,bI,bJ,bK,D,bL,ai,g,bM,bN,bO,bP,aj,ak,al,E int32
var am,bQ,bR,an,ao,bS,bT,ap,bU,bV,bW,eR,h,bX,F,i int32
var G,bY,bZ,H,b0,eS,eT,eU,eV,aq,b1,ar,b2,b3,b4,eW int32
var eX,b5,as,eY,at,b6,s,b7,I,au,b8,av,eZ,b9,e0,ca int32
var cb,cc,aw,cd,J,e1,ce,cf,cg,K,ch,ax,j,ci,cj,ck int32
var cl,ay,az,aA,aB,aC,cm,cn,aD,aE,co,cp,cq,cr,e2,cs int32
var e3,L,aF,aG,ct,aH,N,O,cu,cv,cw,cx,e4,e5,cy,cz int32
var cA,e6,e7,aI,aJ,cB,aK,cC,cD,cE,cF,e8,e9,cG,aL,cH int32
var fa,t,u,cI,aM,aN,cJ,aO,cK,cL,cM,cN,cO,aP,cP,cQ int32
var cR,aQ,P,cS,aR,fb,cT,cU,cV,cW,cX,Q,aS,cY,aT,fc int32
var cZ,fd,c0,c1,c2,aU,c3,R,fe,c4,c5,c6,S,c7,aV,k int32
var c8,c9,da,db,aW,aX,aY,aZ,a0,dc,dd,a1,a2,de,df,dg int32
var dh,ff,di,fg,T,U,a3,dj,a4,V,W,dk,dl,dm,dn,fh int32
var fi,do,dp,dq,fj,fk,a5,a6,dr,a7,ds,dt,du,dv,fl,fm int32
var dw,a8,dx,fn,v,w,dy,a9,ba,dz,bb,dA,dB,dC,dD,dE int32
var bc,dF,dG,dH,bd,X,dI,be,fo,fp,dJ,dK,dL,dM,dN,Y int32
var bf,dO,bg,fq,dP,fr,dQ,dR,dS,bh,dT,Z,fs,dU,dV,dW int32
var aa,dX,bi,l,dY,dZ,d0,d1,bj,bk,bl,bm,bn,d2,d3,bo int32
var bp,d4,d5,d6,d7,ft,d8,fu,ab,ac,bq,d9,br,ad,ae,ea int32
var eb,ec,ed,fv,fw,ee,ef,eg,fx,fy,bs,bt,eh,bu,ei,ej int32
var ek,el,fz,fA,em,bv,en,fB,x,y,eo,bw,bx,ep,by,eq int32
var er,es,et,eu,bz,ev,ew,ex,bA,af,bB,ey,fC,fD,ez,eA int32
var eB,eC,fE,eD,eE,eF int32
_,_,_=e2,ff,ft
eG=m.G0
d=eG-16
m.G0=d
eH= *_i32(a,uint32(l1)+2152)
eI= *_i32(a,uint32(l1)+2156)
eJ= *_i32(a,uint32(l1)+2384)
eK= *_i32(a,uint32(l1)+2388)
bC=Fn14816(m,l0,eH,eI,l1+188,l1+3504,eJ,eK)
a=m.M
if uint32(bC)<=4294967176{goto i
}
eF=bC
j:m.G0=d+16
return eF
i:z= *_i32(a,uint32(l1)+2388)
b= *_i32(a,uint32(l1)+2384)
n= *_i32(a,uint32(l1)+2156)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l0)+4)
bD= *_i32(a,uint32(l1)+3504)
eL= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+12)=255
e=eL-r
c=(B-A)>>3
switch bD{case 0:s=e
goto e
case 1:goto k
case 2,3:goto l
default:}
s=0
e:b7= *_i32(a,uint32(l1)+3644)
*_i32(a,uint32(d)+12)=31
I=d+12
if uint32(c)<=1499{goto m
}
if b&3!=0{goto a
}
if uint32(z)<4096{goto a
}
e2=Fn14786(m,b,I,q,c,0,b)
a=m.M
a:cs=0
switch b7{case 0:goto n
case 1:P=cs
goto f
default:}
if b7&-2!=2{P=cs
goto f
}
aL=n+1032
cH= *_i32(a,uint32(d)+12)
fa=int32(*_u16(a,uint32(aL)+2))
if uint32(cH)<=uint32(fa){goto o
}
cQ= -1
p:cR=cQ
q:aQ=cR
r:if 4294967176<uint32(aQ){goto s
}
P=aQ
f:if A!=B{goto t
}
cV=P
u:cW=int32(uint32(cV)>>3)
v:cX= *_i32(a,uint32(l1)+3640)
*_i32(a,uint32(d)+12)=35
Q=d+12
if uint32(c)<=1499{goto w
}
if b&3!=0{goto b
}
if uint32(z)<4096{goto b
}
ff=Fn14786(m,b,Q,p,c,0,b)
a=m.M
b:di=0
switch cX{case 0:goto x
case 1:X=di
goto g
default:}
if cX&-2!=2{X=di
goto g
}
a8=n+3256
dx= *_i32(a,uint32(d)+12)
fn=int32(*_u16(a,uint32(a8)+2))
if uint32(dx)<=uint32(fn){goto y
}
dG= -1
z:dH=dG
A:bd=dH
B:if 4294967176<uint32(bd){goto C
}
X=bd
g:if A!=B{goto D
}
dL=X
E:dM=int32(uint32(dL)>>3)
F:dN= *_i32(a,uint32(l1)+3648)
*_i32(a,uint32(d)+12)=52
Y=d+12
if uint32(c)<=1499{goto G
}
if b&3!=0{goto c
}
if uint32(z)<4096{goto c
}
ft=Fn14786(m,b,Y,o,c,0,b)
a=m.M
c:d8=0
switch dN{case 0:goto H
case 1:af=d8
goto h
default:}
if dN&-2!=2{af=d8
goto h
}
bv=n+1804
en= *_i32(a,uint32(d)+12)
fB=int32(*_u16(a,uint32(bv)+2))
if uint32(en)<=uint32(fB){goto I
}
ew= -1
J:ex=ew
K:bA=ex
L:if 4294967176<uint32(bA){goto M
}
af=bA
h:if A!=B{goto N
}
eB=af
O:eC=int32(uint32(eB)>>3)
P:fE= *_i32(a,uint32(l1)+3788)
if 32511<uint32(c){goto Q
}
eD=3
R:if 127<uint32(c){goto S
}
eE=2
T:eF=fE+(eD+eE+s+cW+dM+eC)
goto j
l:f=d+12
if b&3!=0{goto U
}
if uint32(z)<4096{goto V
}
eM= *_i32(a,uint32(f))
if uint32(eM)<=254{goto W
}
*_i32(a,uint32(f))=255
if uint32(e)<=1499{goto X
}
eR=Fn14786(m,b,f,r,e,0,b)
a=m.M
h=eR
d:if 4294967176<uint32(h){s=e
goto e
}
if 1023<uint32(e){goto Y
}
bX=3
Z:F= *_i32(a,uint32(d)+12)
i=0
if i<=F{goto aa
}
as=i
ab:if bD==2{goto ac
}
at=as
ad:if uint32(e)<256{goto ae
}
b6=at+6
af:s=base.B2i32(16383<uint32(e))+bX+b6
goto e
k:s=1
goto e
U:h= -1
goto d
V:h= -66
goto d
W:eN=Fn14786(m,b,f,r,e,1,b)
a=m.M
h=eN
goto d
X:base.MemoryFill(m,b,int32(0),int32(1024))
if e==0{bW=0
*_i32(a,uint32(f))=bW
h=bW
goto d
}
ag=r
ag:eO=int32(*_u8(a,uint32(ag)))
bE=b+eO<<2
eP= *_i32(a,uint32(bE))
bF=1
*_i32(a,uint32(bE))=eP+bF
bG=ag+bF
if uint32(bG)<uint32(r+e){ag=bG
goto ag
}
ah=b+1020
bH=257
ah:C=bH-1
eQ= *_i32(a,uint32(ah))
if eQ==0{ah=ah-4
bH=C
goto ah
}
bI=C-1
*_i32(a,uint32(f))=bI
bJ=3
bK=C&bJ
D=0
if uint32(bJ)<=uint32(bI){goto ai
}
bQ=D
bR=D
aj:an=bR
ao=b+bQ<<2
bS=bK
ak:bT= *_i32(a,uint32(ao))
if uint32(an)<uint32(bT){goto al
}
ap=an
am:bU=bS-1
if bU!=0{an=ap
ao=ao+4
bS=bU
goto ak
}
bV=ap
an:h=bV
goto d
ai:bL=D
ai=D
g=b
ao:bM= *_i32(a,uint32(g+12))
bN= *_i32(a,uint32(g+8))
bO= *_i32(a,uint32(g+4))
bP= *_i32(a,uint32(g))
if uint32(ai)<uint32(bP){goto ap
}
aj=ai
aq:if uint32(aj)<uint32(bO){goto ar
}
ak=aj
as:if uint32(ak)<uint32(bN){goto at
}
al=ak
au:if uint32(al)<uint32(bM){goto av
}
E=al
aw:am=bL+4
if C&-4!=am{bL=am
ai=E
g=g+16
goto ao
}
if bK==0{bV=E
goto an
}
bQ=am
bR=E
goto aj
ap:aj=bP
goto aq
ar:ak=bO
goto as
at:al=bN
goto au
av:E=bM
goto aw
al:ap=bT
goto am
Y:bX=4
goto Z
aa:if F==0{goto ax
}
G=n+8
bY=i
bZ=i
H=b
ay:b0=4
eS=int32(*_u8(a,uint32(G-b0)))
eT= *_i32(a,uint32(H))
eU=int32(*_u8(a,uint32(G)))
eV= *_i32(a,uint32(H+b0))
aq=eS*eT+bY+eU*eV
b1=8
ar=bZ+2
if(F+1)&-2!=ar{G=G+b1
bY=aq
bZ=ar
H=H+b1
goto ay
}
if F&1!=0{b5=aq
goto az
}
b2=aq
b3=ar
aA:b4=b3<<2
eW=int32(*_u8(a,uint32(b4+(n+4))))
eX= *_i32(a,uint32(b+b4))
b5=eW*eX+b2
az:as=int32(uint32(b5)>>3)
goto ab
ax:b2=i
b3=i
goto aA
ac:eY= *_i32(a,uint32(l1)+3636)
at=eY+as
goto ad
ae:b6=at
goto af
aB: *_i32(a,uint32(I))=0
goto a
m:au= *_i32(a,uint32(I))
b8=au<<2+4
if b8!=0{goto aC
}
aD:if c==0{goto aB
}
av=q
aE:eZ=int32(*_u8(a,uint32(av)))
b9=b+eZ<<2
e0= *_i32(a,uint32(b9))
ca=1
*_i32(a,uint32(b9))=e0+ca
cb=av+ca
if uint32(cb)<uint32(q+c){av=cb
goto aE
}
cc=2
aw=b+au<<(uint(cc)%32)
cd=au+cc
aF:J=cd-1
e1= *_i32(a,uint32(aw))
if e1==0{aw=aw-4
cd=J
goto aF
}
ce=J-1
*_i32(a,uint32(I))=ce
cf=3
cg=J&cf
K=0
if uint32(cf)<=uint32(ce){goto aG
}
cm=K
cn=K
aH:aD=cn
aE=b+cm<<2
co=cg
aI:cp= *_i32(a,uint32(aE))
if uint32(aD)<uint32(cp){goto aJ
}
cq=aD
aK:cr=co-1
if cr!=0{aD=cq
aE=aE+4
co=cr
goto aI
}
goto a
aC:base.MemoryFill(m,b,int32(0),b8)
goto aD
aG:ch=K
ax=K
j=b
aL:ci= *_i32(a,uint32(j+12))
cj= *_i32(a,uint32(j+8))
ck= *_i32(a,uint32(j+4))
cl= *_i32(a,uint32(j))
if uint32(ax)<uint32(cl){goto aM
}
ay=ax
aN:if uint32(ay)<uint32(ck){goto aO
}
az=ay
aP:if uint32(az)<uint32(cj){goto aQ
}
aA=az
aR:if uint32(aA)<uint32(ci){goto aS
}
aB=aA
aT:aC=ch+4
if J&-4!=aC{ch=aC
ax=aB
j=j+16
goto aL
}
if cg==0{goto a
}
cm=aC
cn=aB
goto aH
aM:ay=cl
goto aN
aO:az=ck
goto aP
aQ:aA=cj
goto aR
aS:aB=ci
goto aT
aJ:cq=cp
goto aK
s:cW=c*10
goto v
n:e3= *_i32(a,uint32(d)+12)
L=0
aF=3
aG=e3+1
if 2<=uint32(aG){goto aU
}
cB=L
aK=L
aV:cC=1
cD=int32(*_u16(a,uint32(aK<<(uint(cC)%32))+uint32(_consts[42])))
if cD==65535{goto aW
}
cE=cD
aX:cF=2
e8= *_i32(a,uint32(base.I32_extend16_s(cE)<<(uint(aF)%32)<<(uint(cF)%32))+uint32(_consts[43]))
e9= *_i32(a,uint32(b+aK<<(uint(cF)%32)))
cG=e8*e9+cB
aY:aQ=int32(uint32(cG)>>8)
goto r
aU:ct=1
if uint32(aG)<=uint32(ct){goto aZ
}
aH=aG
a0:N=24029648
O=b
cu=L
cv=L
a1:cw=int32(*_u16(a,uint32(N+2)))
if cw==65535{goto a2
}
cx=cw
a3:e4= *_i32(a,uint32(base.I32_extend16_s(cx)<<(uint(aF)%32)<<2)+uint32(_consts[43]))
e5= *_i32(a,uint32(O+4))
cy=int32(*_u16(a,uint32(N)))
if cy==65535{goto a4
}
cz=cy
a5:cA=2
e6= *_i32(a,uint32(base.I32_extend16_s(cz)<<(uint(aF)%32)<<(uint(cA)%32))+uint32(_consts[43]))
e7= *_i32(a,uint32(O))
aI=e4*e5+(e6*e7+cu)
aJ=cv+cA
if aH&-2!=aJ{N=N+4
O=O+8
cu=aI
cv=aJ
goto a1
}
if aH&1==0{cG=aI
goto aY
}
cB=aI
aK=aJ
goto aV
aZ:aH=ct
goto a0
a2:cx=1
goto a3
a4:cz=1
goto a5
aW:cE=cC
goto aX
o:t=1
u=int32(*_u16(a,uint32(aL)))
if u!=0{goto a6
}
cI=t
a7:aM=cI<<2+aL+8
aN=b
cJ=cH+t
aO=0
a8:cK= *_i32(a,uint32(aN))
if cK!=0{goto a9
}
aP=aO
ba:cP=cJ-1
if cP!=0{aM=aM+8
aN=aN+4
cJ=cP
aO=aP
goto a8
}
cQ=int32(uint32(aP)>>8)
goto p
a6:cI=t<<(uint(u-t)%32)
goto a7
a9:cL= *_i32(a,uint32(aM))
cM=int32(uint32(cL)>>16)+1
cN=8
cO=cM<<(uint(cN)%32)-int32(uint32(cM<<24-int32(int64(cL)+int64(t<<(uint(u)%32)))<<(uint(cN)%32))>>(uint(u)%32))
if!(uint32(u<<8+256)<=uint32(cO)){aP=cK*cO+aO
goto ba
}
cR= -1
goto q
t:cS=P
aR=q
bb:fb=int32(*_u8(a,uint32(aR)))
cT=cS+fb
cU=aR+1
if uint32(cU)<uint32(q+c){cS=cT
aR=cU
goto bb
}
cV=cT
goto u
bc: *_i32(a,uint32(Q))=0
goto b
w:aS= *_i32(a,uint32(Q))
cY=aS<<2+4
if cY!=0{goto bd
}
be:if c==0{goto bc
}
aT=p
bf:fc=int32(*_u8(a,uint32(aT)))
cZ=b+fc<<2
fd= *_i32(a,uint32(cZ))
c0=1
*_i32(a,uint32(cZ))=fd+c0
c1=aT+c0
if uint32(c1)<uint32(p+c){aT=c1
goto bf
}
c2=2
aU=b+aS<<(uint(c2)%32)
c3=aS+c2
bg:R=c3-1
fe= *_i32(a,uint32(aU))
if fe==0{aU=aU-4
c3=R
goto bg
}
c4=R-1
*_i32(a,uint32(Q))=c4
c5=3
c6=R&c5
S=0
if uint32(c5)<=uint32(c4){goto bh
}
dc=S
dd=S
bi:a1=dd
a2=b+dc<<2
de=c6
bj:df= *_i32(a,uint32(a2))
if uint32(a1)<uint32(df){goto bk
}
dg=a1
bl:dh=de-1
if dh!=0{a1=dg
a2=a2+4
de=dh
goto bj
}
goto b
bd:base.MemoryFill(m,b,int32(0),cY)
goto be
bh:c7=S
aV=S
k=b
bm:c8= *_i32(a,uint32(k+12))
c9= *_i32(a,uint32(k+8))
da= *_i32(a,uint32(k+4))
db= *_i32(a,uint32(k))
if uint32(aV)<uint32(db){goto bn
}
aW=aV
bo:if uint32(aW)<uint32(da){goto bp
}
aX=aW
bq:if uint32(aX)<uint32(c9){goto br
}
aY=aX
bs:if uint32(aY)<uint32(c8){goto bt
}
aZ=aY
bu:a0=c7+4
if R&-4!=a0{c7=a0
aV=aZ
k=k+16
goto bm
}
if c6==0{goto b
}
dc=a0
dd=aZ
goto bi
bn:aW=db
goto bo
bp:aX=da
goto bq
br:aY=c9
goto bs
bt:aZ=c8
goto bu
bk:dg=df
goto bl
C:dM=c*10
goto F
x:fg= *_i32(a,uint32(d)+12)
T=0
U=2
a3=fg+1
if uint32(U)<=uint32(a3){goto bv
}
dr=T
a7=T
bw:ds=1
dt=int32(*_u16(a,uint32(a7<<(uint(ds)%32))+uint32(_consts[44])))
if dt==65535{goto bx
}
du=dt
by:dv=2
fl= *_i32(a,uint32(base.I32_extend16_s(du)<<(uint(U)%32)<<(uint(dv)%32))+uint32(_consts[43]))
fm= *_i32(a,uint32(b+a7<<(uint(dv)%32)))
dw=fl*fm+dr
bz:bd=int32(uint32(dw)>>8)
goto B
bv:dj=1
if uint32(a3)<=uint32(dj){goto bA
}
a4=a3
bB:V=24029568
W=b
dk=T
dl=T
bC:dm=int32(*_u16(a,uint32(V+2)))
if dm==65535{goto bD
}
dn=dm
bE:fh= *_i32(a,uint32(base.I32_extend16_s(dn)<<(uint(U)%32)<<2)+uint32(_consts[43]))
fi= *_i32(a,uint32(W+4))
do=int32(*_u16(a,uint32(V)))
if do==65535{goto bF
}
dp=do
bG:dq=2
fj= *_i32(a,uint32(base.I32_extend16_s(dp)<<(uint(U)%32)<<(uint(dq)%32))+uint32(_consts[43]))
fk= *_i32(a,uint32(W))
a5=fh*fi+(fj*fk+dk)
a6=dl+dq
if a4&-2!=a6{V=V+4
W=W+8
dk=a5
dl=a6
goto bC
}
if a4&1==0{dw=a5
goto bz
}
dr=a5
a7=a6
goto bw
bA:a4=dj
goto bB
bD:dn=1
goto bE
bF:dp=1
goto bG
bx:du=ds
goto by
y:v=1
w=int32(*_u16(a,uint32(a8)))
if w!=0{goto bH
}
dy=v
bI:a9=dy<<2+a8+8
ba=b
dz=dx+v
bb=0
bJ:dA= *_i32(a,uint32(ba))
if dA!=0{goto bK
}
bc=bb
bL:dF=dz-1
if dF!=0{a9=a9+8
ba=ba+4
dz=dF
bb=bc
goto bJ
}
dG=int32(uint32(bc)>>8)
goto z
bH:dy=v<<(uint(w-v)%32)
goto bI
bK:dB= *_i32(a,uint32(a9))
dC=int32(uint32(dB)>>16)+1
dD=8
dE=dC<<(uint(dD)%32)-int32(uint32(dC<<24-int32(int64(dB)+int64(v<<(uint(w)%32)))<<(uint(dD)%32))>>(uint(w)%32))
if!(uint32(w<<8+256)<=uint32(dE)){bc=dA*dE+bb
goto bL
}
dH= -1
goto A
D:dI=X
be=p
bM:fo=int32(*_u8(a,uint32(be)))
fp=int32(*_u8(a,uint32(fo)+uint32(_consts[45])))
dJ=dI+fp
dK=be+1
if uint32(dK)<uint32(c+p){dI=dJ
be=dK
goto bM
}
dL=dJ
goto E
bN: *_i32(a,uint32(Y))=0
goto c
G:bf= *_i32(a,uint32(Y))
dO=bf<<2+4
if dO!=0{goto bO
}
bP:if c==0{goto bN
}
bg=o
bQ:fq=int32(*_u8(a,uint32(bg)))
dP=b+fq<<2
fr= *_i32(a,uint32(dP))
dQ=1
*_i32(a,uint32(dP))=fr+dQ
dR=bg+dQ
if uint32(dR)<uint32(o+c){bg=dR
goto bQ
}
dS=2
bh=b+bf<<(uint(dS)%32)
dT=bf+dS
bR:Z=dT-1
fs= *_i32(a,uint32(bh))
if fs==0{bh=bh-4
dT=Z
goto bR
}
dU=Z-1
*_i32(a,uint32(Y))=dU
dV=3
dW=Z&dV
aa=0
if uint32(dV)<=uint32(dU){goto bS
}
d2=aa
d3=aa
bT:bo=d3
bp=b+d2<<2
d4=dW
bU:d5= *_i32(a,uint32(bp))
if uint32(bo)<uint32(d5){goto bV
}
d6=bo
bW:d7=d4-1
if d7!=0{bo=d6
bp=bp+4
d4=d7
goto bU
}
goto c
bO:base.MemoryFill(m,b,int32(0),dO)
goto bP
bS:dX=aa
bi=aa
l=b
bX:dY= *_i32(a,uint32(l+12))
dZ= *_i32(a,uint32(l+8))
d0= *_i32(a,uint32(l+4))
d1= *_i32(a,uint32(l))
if uint32(bi)<uint32(d1){goto bY
}
bj=bi
bZ:if uint32(bj)<uint32(d0){goto b0
}
bk=bj
b1:if uint32(bk)<uint32(dZ){goto b2
}
bl=bk
b3:if uint32(bl)<uint32(dY){goto b4
}
bm=bl
b5:bn=dX+4
if Z&-4!=bn{dX=bn
bi=bm
l=l+16
goto bX
}
if dW==0{goto c
}
d2=bn
d3=bm
goto bT
bY:bj=d1
goto bZ
b0:bk=d0
goto b1
b2:bl=dZ
goto b3
b4:bm=dY
goto b5
bV:d6=d5
goto bW
M:eC=c*10
goto P
H:fu= *_i32(a,uint32(d)+12)
ab=0
ac=2
bq=fu+1
if uint32(ac)<=uint32(bq){goto b6
}
eh=ab
bu=ab
b7:ei=1
ej=int32(*_u16(a,uint32(bu<<(uint(ei)%32))+uint32(_consts[46])))
if ej==65535{goto b8
}
ek=ej
b9:el=2
fz= *_i32(a,uint32(base.I32_extend16_s(ek)<<(uint(ac)%32)<<(uint(el)%32))+uint32(_consts[43]))
fA= *_i32(a,uint32(b+bu<<(uint(el)%32)))
em=fz*fA+eh
ca:bA=int32(uint32(em)>>8)
goto L
b6:d9=1
if uint32(bq)<=uint32(d9){goto cb
}
br=bq
cc:ad=24029712
ae=b
ea=ab
eb=ab
cd:ec=int32(*_u16(a,uint32(ad+2)))
if ec==65535{goto ce
}
ed=ec
cf:fv= *_i32(a,uint32(base.I32_extend16_s(ed)<<(uint(ac)%32)<<2)+uint32(_consts[43]))
fw= *_i32(a,uint32(ae+4))
ee=int32(*_u16(a,uint32(ad)))
if ee==65535{goto cg
}
ef=ee
ch:eg=2
fx= *_i32(a,uint32(base.I32_extend16_s(ef)<<(uint(ac)%32)<<(uint(eg)%32))+uint32(_consts[43]))
fy= *_i32(a,uint32(ae))
bs=fv*fw+(fx*fy+ea)
bt=eb+eg
if br&-2!=bt{ad=ad+4
ae=ae+8
ea=bs
eb=bt
goto cd
}
if br&1==0{em=bs
goto ca
}
eh=bs
bu=bt
goto b7
cb:br=d9
goto cc
ce:ed=1
goto cf
cg:ef=1
goto ch
b8:ek=ei
goto b9
I:x=1
y=int32(*_u16(a,uint32(bv)))
if y!=0{goto ci
}
eo=x
cj:bw=eo<<2+bv+8
bx=b
ep=en+x
by=0
ck:eq= *_i32(a,uint32(bx))
if eq!=0{goto cl
}
bz=by
cm:ev=ep-1
if ev!=0{bw=bw+8
bx=bx+4
ep=ev
by=bz
goto ck
}
ew=int32(uint32(bz)>>8)
goto J
ci:eo=x<<(uint(y-x)%32)
goto cj
cl:er= *_i32(a,uint32(bw))
es=int32(uint32(er)>>16)+1
et=8
eu=es<<(uint(et)%32)-int32(uint32(es<<24-int32(int64(er)+int64(x<<(uint(y)%32)))<<(uint(et)%32))>>(uint(y)%32))
if!(uint32(y<<8+256)<=uint32(eu)){bz=eq*eu+by
goto cm
}
ex= -1
goto K
N:bB=o
ey=af
cn:fC=int32(*_u8(a,uint32(bB)))
fD=int32(*_u8(a,uint32(fC)+uint32(_consts[47])))
ez=ey+fD
eA=bB+1
if uint32(eA)<uint32(c+o){bB=eA
ey=ez
goto cn
}
eB=ez
goto O
Q:eD=4
goto R
S:eE=3
goto T
}
func Fn15026(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,U,p,l,V,W,q,X,k,b,s,A,t,j,u,f int32
var h,i,B,C,D,E,v,c,d,e,g,F,Y,G,r,Z int32
var aa,ab,ac,H,ad,ae,I,J,K,w,af,x,L,N,O,P int32
var y,o,z int32
var ag,Q,R,S,T int64
_,_,_,_=V,Z,ad,ag
n=0
U=m.G0
p=U-16
m.G0=p
if l0== -1{z=n
goto e
}
l=Fn38022(m,19)
a=m.M
if l==0{z=n
goto e
}
*_i32(a,uint32(p))=l0
V=Fn37958(m,l,19,9342841,p)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
q=0
X=m.G0
k=X-48
m.G0=k
if l==q{o=q
goto d
}
if l1==0{o=q
goto d
}
b=Fn38022(m,168)
a=m.M
if b==0{o=q
goto d
}
*_i64(a,uint32(b)+104)=0
*_i64(a,uint32(b)+28)=35184372088832
*_i64(a,uint32(b)+80)=4294967295
s=0
*_i32(a,uint32(b)+16)=s
*_i32(a,uint32(b)+44)=s
A=int32(*_u8(a,uint32(l1)))
if A==s{goto b
}
t=l1+1
j=n
u=A
f=n
h=n
i=n
i:B=(u-48)&255
if uint32(B)<=9{goto j
}
switch u&255-43{case 0:goto b
default:c=j
d=f
e=h
g=i
case 27:goto k
case 28:goto l
case 35:goto m
case 39:goto n
case 41:goto o
case 54:goto p
case 59:goto q
case 61:goto r
case 71:goto s
case 76:goto t
case 77:goto u
}
a:F=int32(*_u8(a,uint32(t)))
if F!=0{t=t+1
j=c
u=F
f=d
h=e
i=g
goto i
}
if c!=7247{goto v
}
switch e{case 0:goto w
case 1:goto b
default:}
f:Y=Fn37997(m,l)
a=m.M
G=Y+1
r=Fn38022(m,G)
a=m.M
*_i32(a,uint32(b)+24)=r
if r==0{goto b
}
*_i32(a,uint32(k)+32)=l
Z=Fn37958(m,r,G,8635152,k+32)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if l0!= -1{goto x
}
*_i32(a,uint32(k))=438
if c==31153{goto y
}
I=1
z:if g!=0{goto A
}
J=268439552
B:if c==7247{goto C
}
K=I|J
D:w=Fn14064(m,l,K|d,k)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
*_i32(a,uint32(b)+20)=w
if w!= -1{x=w
goto g
}
Fn38023(m,r)
a=m.M
b:Fn38023(m,b)
a=m.M
o=0
d:m.G0=k+48
Fn38023(m,l)
a=m.M
z=o
e:m.G0=p+16
return z
c:return 0
g:if c==1{goto E
}
if c==7247{goto F
}
G:L=0
*_i32(a,uint32(b))=L
O=88
P=L
H: *_i32(a,uint32(b+O))=P
T=0
*_i64(a,uint32(b)+96)=T
y=0
*_i32(a,uint32(b)+116)=y
*_i64(a,uint32(b)+8)=T
*_i32(a,uint32(b)+104)=y
*_i32(a,uint32(b)+56)=y
o=b
goto d
j: *_i32(a,uint32(b)+80)=B
c=j
d=f
e=h
g=i
goto a
h: *_i32(a,uint32(b)+44)=v
c=j
d=f
e=v
g=i
goto a
o:v=1
goto h
m:c=j
d=f|4
e=h
g=i
goto a
l:v= -1
goto h
k: *_i32(a,uint32(b)+84)=4
c=j
d=f
e=h
g=i
goto a
n: *_i32(a,uint32(b)+84)=3
c=j
d=f
e=h
g=i
goto a
r: *_i32(a,uint32(b)+84)=2
c=j
d=f
e=h
g=i
goto a
q: *_i32(a,uint32(b)+84)=1
c=j
d=f
e=h
g=i
goto a
u:c=j
d=f
e=h
g=1
goto a
p:E=1
*_i32(a,uint32(b)+16)=E
c=E
d=f
e=h
g=i
goto a
t:D=31153
*_i32(a,uint32(b)+16)=D
c=D
d=f
e=h
g=i
goto a
s:C=7247
*_i32(a,uint32(b)+16)=C
c=C
d=f
e=h
g=i
goto a
v:if c==0{goto b
}
if e!= -1{goto f
}
goto b
w: *_i32(a,uint32(b)+44)=1
goto f
x:if d&4!=0{goto I
}
J: *_i32(a,uint32(b)+20)=l0
x=l0
goto g
I:ab=Fn14043(m,l0,3,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
H=4
*_i32(a,uint32(k)+16)=ab|H
ad=Fn14043(m,l0,H,k+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
goto J
y:I=32768
goto z
A:J=268455936
goto B
C:K=67108864
goto D
F:Q=Fn14067(m,x,0,1)
a=m.M
R=0
*_i64(a,uint32(b)+72)=R
N=0
*_i32(a,uint32(b))=N
*_i32(a,uint32(b)+52)=N
if Q!= -1{goto K
}
S=R
L: *_i64(a,uint32(b)+64)=S
O=48
P= -1
goto H
E:ag=Fn14067(m,x,0,2)
a=m.M
*_i32(a,uint32(b)+16)=31153
goto G
K:S=Q
goto L
}
func Fn15644(m*base.Module,l0 int32){a:=m.M
var b,l,aI,V,aJ,aK,aL,n,o,aM,aN,W,X,p,aO,aP int32
var Y,z,A,aQ,Z,aa,aR,ab,aS,c,f,q,B,ac,C,ad int32
var D,ae,E,af,F,ag,G,ah,ai,aT,aU,aj,aV,H,ak,I int32
var al,J,am,K,an,L,ao,ap,aW,aq,aX,aY,aZ,d,e,i int32
var N,ar,as,a0,a1,a2,r,j,O,k,s,a3,a4,a5,at,a6 int32
var au,av,g,t,P,aw,ax,ay,Q,R,u,a7,az,a8,a9,h int32
var S,ba,bb,v,bc,T,aA,aB,aC,aD,bd,aE,aF,be,w,x int32
var y,U,aG,aH,bf,bg,bh,bi,bj,bk,bl,bm,bn int32
_=a4
b=0
l= *_i32(a,uint32(l0)+36)
aI= *_i32(a,uint32(l)+16)
V=9
*_i32(a,uint32(l)+16)=aI+V
aJ= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=aJ+V
aK= *_i32(a,uint32(l0)+360)
Fn15640(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
n= *_i32(a,uint32(l0)+36)
o= *_i32(a,uint32(n)+16)
aM= *_i32(a,uint32(n)+20)
if uint32(aM)<=uint32(o){goto j
}
aN=int32(*_u8(a,uint32(o)))
if aN==62{c=o
f=n
q=b
goto g
}
W=0
if aK&524288!=0{goto k
}
X=50000
l:p=Fn15643(m,l0,24066376,W,W,X)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP=int32(*_u8(a,uint32(l0)+363))
if aP&4==0{goto d
}
if p==0{goto d
}
Y=int32(*_u8(a,uint32(p)))
if Y==0{goto d
}
z=Y
A=p
m:if uint32((z-65)&255)<=25{goto n
}
o:Z=A+1
aa=int32(*_u8(a,uint32(Z)))
if aa!=0{z=aa
A=Z
goto m
}
d:Fn15640(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
ab= *_i32(a,uint32(l0)+36)
aS= *_i32(a,uint32(ab)+16)
c=aS
f=ab
q=p
g:B=int32(*_u8(a,uint32(c)))
if uint32(B-97)<26{goto p
}
ac=B
q:switch ac-80{case 0:goto r
default:d=b
e=b
case 3:goto s
}
a:i= *_i32(a,uint32(l0)+36)
N= *_i32(a,uint32(i)+16)
ar= *_i32(a,uint32(i)+32)
as= *_i32(a,uint32(i)+28)
a0= *_i32(a,uint32(l0)+212)
if 1<a0{w=N
x=ar
y=as
goto e
}
a1= *_i32(a,uint32(i)+52)
a2= *_i32(a,uint32(i)+20)
r=N
j=a2-N
O=ar
k=as
s=a1&64
t:if s!=0{goto u
}
if 64<uint32(j){goto v
}
a3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(a3)+16)=r
a4=Fn15280(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
at= *_i32(a,uint32(l0)+36)
a6= *_i32(a,uint32(at)+20)
au= *_i32(a,uint32(at)+16)
av=a6-au
g=au
t=av
P=base.B2i32(j==av)
h:if t==0{w=g
x=O
y=k
goto e
}
aw=int32(*_u8(a,uint32(g)))
if aw!=10{goto w
}
ay=1
Q=k+ay
R=ay
x:u= *_i32(a,uint32(l0)+36)
a7=int32(*_u8(a,uint32(u)+52))
if a7&64!=0{goto c
}
az= *_i32(a,uint32(u)+16)
a8= *_i32(a,uint32(u)+12)
if az-a8<501{goto c
}
a9= *_i32(a,uint32(u)+20)
if 499<a9-az{goto c
}
h= *_i32(a,uint32(l0)+36)
S= *_i32(a,uint32(h))
if S==0{goto c
}
ba= *_i32(a,uint32(h)+16)
bb= *_i32(a,uint32(h)+12)
v=ba-bb
if uint32(v)<81{goto c
}
bc= *_i32(a,uint32(S)+16)
T=Fn15074(m,bc,v-80)
a=m.M
if T!=0{goto y
}
aD=v
z:bd= *_i32(a,uint32(S)+16)
Fn15086(m,bd,h,aD)
a=m.M
c:aE=1
aF=g+aE
be= *_i32(a,uint32(l0)+212)
if be<2{r=aF
j=t-aE
O=R
k=Q
s=P
goto t
}
w=aF
x=R
y=Q
e:U= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(U)+32)=x
*_i32(a,uint32(U)+28)=y
*_i32(a,uint32(U)+16)=w
aG= *_i32(a,uint32(l0))
if aG==0{goto f
}
aH= *_i32(a,uint32(aG))
if aH==0{goto f
}
bf= *_i32(a,uint32(l0)+212)
if bf!=0{goto f
}
bg= *_i32(a,uint32(l0)+4)
m.T0[aH].(func(*base.Module,int32,int32,int32,int32))(m,bg,q,e,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
f:bi= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[bi].(func(*base.Module,int32))(m,q)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[bk].(func(*base.Module,int32))(m,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
bm= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[bm].(func(*base.Module,int32))(m,e)
a=m.M
bn=m.ExcPending
if bn==0{return
}
b:return
j:c=o
f=n
q=b
goto g
k:X=10000000
goto l
n:aQ=z|32
*_u8(a,uint32(A))=uint8(aQ)
goto o
i:Fn15640(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY=Fn15646(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
d=aY
e=aq
goto a
s:H=int32(*_u8(a,uint32(c)+1))
if uint32(H-97)<26{goto A
}
ak=H
B:if ak!=89{goto C
}
I=int32(*_u8(a,uint32(c)+2))
if uint32(I-97)<26{goto D
}
al=I
E:if al!=83{goto F
}
J=int32(*_u8(a,uint32(c)+3))
if uint32(J-97)<26{goto G
}
am=J
H:if am!=84{goto I
}
K=int32(*_u8(a,uint32(c)+4))
if uint32(K-97)<26{goto J
}
an=K
K:if an!=69{goto L
}
L=int32(*_u8(a,uint32(c)+5))
if uint32(L-97)<26{goto M
}
ao=L
N:if ao!=77{d=b
e=b
goto a
}
ap=6
*_i32(a,uint32(f)+16)=c+ap
aW= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=aW+ap
aq=0
goto i
r:C=int32(*_u8(a,uint32(c)+1))
if uint32(C-97)<26{goto O
}
ad=C
P:if ad!=85{goto Q
}
D=int32(*_u8(a,uint32(c)+2))
if uint32(D-97)<26{goto R
}
ae=D
S:if ae!=66{goto T
}
E=int32(*_u8(a,uint32(c)+3))
if uint32(E-97)<26{goto U
}
af=E
V:if af!=76{goto W
}
F=int32(*_u8(a,uint32(c)+4))
if uint32(F-97)<26{goto X
}
ag=F
Y:if ag!=73{goto Z
}
G=int32(*_u8(a,uint32(c)+5))
if uint32(G-97)<26{goto aa
}
ah=G
ab:if ah!=67{goto ac
}
ai=6
*_i32(a,uint32(f)+16)=c+ai
aT= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=aT+ai
Fn15640(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
aj=Fn15646(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aj!=0{aq=aj
goto i
}
d=b
e=b
goto a
p:ac=B&95
goto q
O:ad=C&95
goto P
Q:d=b
e=b
goto a
R:ae=D&95
goto S
T:d=b
e=b
goto a
U:af=E&95
goto V
W:d=b
e=b
goto a
X:ag=F&95
goto Y
Z:d=b
e=b
goto a
aa:ah=G&95
goto ab
ac:d=b
e=b
goto a
A:ak=H&95
goto B
C:d=b
e=b
goto a
D:al=I&95
goto E
F:d=b
e=b
goto a
G:am=J&95
goto H
I:d=b
e=b
goto a
J:an=K&95
goto K
L:d=b
e=b
goto a
M:ao=L&95
goto N
u:g=r
t=j
P=s
goto h
v:g=r
t=j
P=s
goto h
w:ax=O+1
if aw!=62{Q=k
R=ax
goto x
}
w=g+1
x=ax
y=k
goto e
y:aA= *_i32(a,uint32(h)+36)
aB=aA+T
if uint32(aB)<uint32(aA){goto ad
}
aC=aB
ae: *_i32(a,uint32(h)+36)=aC
aD=v-T
goto z
ad:aC= -1
goto ae
}
func Fn16155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,F,ax,c,G,H,I,ay,J,K,b,L,s,N,e,O int32
var P,az,aA,t,u,aB,aC,v,h,Q,l,R,S,T,d,U int32
var V,n,o,w,W,p,X,Y,Z,aa,ab,x,ac,y,ad,ae int32
var aD,aE,aF,aG,aH,aI,aJ,af,ag,z,i,ah,ai,aj,ak,al int32
var am,an,ao,A,ap,aq,ar,aK,aL,aM,aN,aO,aP,aQ,as,at int32
var B,f,g,C,D,aR,aS,aT,aU,q,r,aV,aW,au,av,aw int32
var E,j int32
k=0
if l0==k{goto f
}
if l1==0{goto g
}
if l0==l1{goto h
}
F= *_i32(a,uint32(l0)+4)
if F!=2{goto i
}
ax= *_i32(a,uint32(l0)+20)
c=ax
G=1
H=l0
j:I= *_i32(a,uint32(l1)+4)
if I!=2{goto k
}
ay= *_i32(a,uint32(l1)+20)
J=l1
K=1
b=ay
l:if c==b{goto m
}
e=1
O= *_i32(a,uint32(c)+4)
if O==18{j=e
goto a
}
P= *_i32(a,uint32(b)+4)
if P==18{j=e
goto a
}
az= *_i32(a,uint32(b)+28)
if c==az{j=e
goto a
}
aA= *_i32(a,uint32(b)+24)
if aA==c{goto n
}
if O!=1{h=e
goto c
}
if P!=1{h=e
goto c
}
t= *_i32(a,uint32(c)+40)
if 0<=t{h=e
goto c
}
u= *_i32(a,uint32(b)+40)
if 0<=u{h=e
goto c
}
aB= *_i32(a,uint32(c)+32)
aC= *_i32(a,uint32(b)+32)
if aB!=aC{h=e
goto c
}
if u<t{goto o
}
v= -1
p:if t!=u{j=v
goto a
}
h=v
c:Q= *_i32(a,uint32(b)+20)
if Q==0{goto q
}
l=Q
R=0
r:if l==c{goto s
}
S=R+1
T= *_i32(a,uint32(l)+20)
if T!=0{l=T
R=S
goto r
}
d=S
U=l
t:V= *_i32(a,uint32(c)+20)
if V==0{goto u
}
n=0
o=V
w=1-d
v:if b==o{goto w
}
W=1
p=n+W
X= *_i32(a,uint32(o)+20)
if X!=0{n=p
o=X
w=w+W
goto v
}
if o!=U{goto x
}
if n<d{z=c
i=p
goto d
}
Y=n-d
if(Y+1)&7!=0{goto y
}
ac=p
y=c
z:if uint32(Y)<7{z=y
i=d
goto d
}
ad=ac
ae=y
A:aD= *_i32(a,uint32(ae)+20)
aE= *_i32(a,uint32(aD)+20)
aF= *_i32(a,uint32(aE)+20)
aG= *_i32(a,uint32(aF)+20)
aH= *_i32(a,uint32(aG)+20)
aI= *_i32(a,uint32(aH)+20)
aJ= *_i32(a,uint32(aI)+20)
af= *_i32(a,uint32(aJ)+20)
ag=ad-8
if d<ag{ad=ag
ae=af
goto A
}
z=af
i=d
d:if d<=i{B=b
goto e
}
ah=(d-i)&7
if ah==0{goto B
}
ai=b
aj=d
ak=ah
C:al=1
am=aj-al
an= *_i32(a,uint32(ai)+20)
ao=ak-al
if ao!=0{ai=an
aj=am
ak=ao
goto C
}
A=an
ap=am
D:if 4294967288<uint32(i-d){B=A
goto e
}
aq=A
ar=ap
E:aK= *_i32(a,uint32(aq)+20)
aL= *_i32(a,uint32(aK)+20)
aM= *_i32(a,uint32(aL)+20)
aN= *_i32(a,uint32(aM)+20)
aO= *_i32(a,uint32(aN)+20)
aP= *_i32(a,uint32(aO)+20)
aQ= *_i32(a,uint32(aP)+20)
as= *_i32(a,uint32(aQ)+20)
at=ar-8
if i<at{aq=as
ar=at
goto E
}
B=as
e:f=B
g=z
F:C= *_i32(a,uint32(g)+20)
D= *_i32(a,uint32(f)+20)
if C==D{goto G
}
if C==0{goto H
}
if D!=0{f=D
g=C
goto F
}
return-2
f:return-2
g:return-2
h:return 0
i:c=l0
G=k
H=0
goto j
a:return j
k:J=k
K=k
b=l1
goto l
m:if G==K{goto I
}
if I==2{goto J
}
N= -1
K:return N
I:if F!=2{goto L
}
L=J
M:s= *_i32(a,uint32(L)+28)
if s!=0{goto N
}
return-1
L:return 0
N:if s!=H{L=s
goto M
}
j=1
goto a
J:N=1
goto K
n:return-1
o:v=1
goto p
q:d=0
U=b
goto t
s:return 1
u:return-2
w:return-1
x:return-2
y:Z=c
aa=0
O:ab= *_i32(a,uint32(Z)+20)
x=aa+1
if w&7!=x{Z=ab
aa=x
goto O
}
ac=p-x
y=ab
goto z
B:A=b
ap=d
goto D
G:aR= *_i32(a,uint32(f)+28)
if aR==g{goto P
}
aS= *_i32(a,uint32(f)+24)
if aS==g{goto Q
}
aT= *_i32(a,uint32(g)+4)
if aT!=1{goto b
}
aU= *_i32(a,uint32(f)+4)
if aU!=1{goto b
}
q= *_i32(a,uint32(g)+40)
if 0<=q{goto b
}
r= *_i32(a,uint32(f)+40)
if 0<=r{goto b
}
aV= *_i32(a,uint32(g)+32)
aW= *_i32(a,uint32(f)+32)
if aV!=aW{goto b
}
if q==r{goto b
}
if q<r{goto R
}
au=h
S:if r<q{goto T
}
av=au
U:return av
H:return-2
P:return 1
Q:return-1
b:aw=g
V:E= *_i32(a,uint32(aw)+24)
if E==0{goto W
}
if f!=E{aw=E
goto V
}
j=1
goto a
R:au= -1
goto S
T:av=1
goto U
W:return-1
}
func Fn17378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var oE,oF,oG,a8,r,fF,fG,fH,a9,ba,fI,fJ,bb,bc,bd,fK int32
var fL,be,bf,bg,bh,fM,fN,bi,bj,bk,bl,bm,fO,fP,bn,bo int32
var bp,bq,br,bs,fQ,fR,bt,bu,bv,bw,bx,by,bz,fS,fT,bA int32
var bB,bC,bD,bE,bF,fU,fV,bG,bH,bI,bJ,bK,fW,fX,bL,bM int32
var bN,bO,fY,fZ,bP,bQ,bR,f0,f1,bS,bT,f2,f3,bU,f4,bV int32
var bW,ag,w,s,bX,oH,f5,oI,oJ,x,Q,ah,bY,bZ,ai,oK int32
var oL,b0,oM,oN,b1,oO,oP,b2,f6,oQ,oR,f7,f8,f9,ga,R int32
var y,b,p,gb,t,gc,b3,gd,oS,ge,gf,b4,gg,oT,gh,aj int32
var gi,gj,gk,gl,gm,b5,b6,gn,gp,gq,gr,gs,gt,ak,al,c int32
var q,gu,b7,gv,oU,gw,gx,b8,gy,oV,gz,am,gA,gB,gC,gD int32
var gE,b9,ca,gF,gG,gH,gI,gJ,gK,an,ao,gL,z,o,d,gM int32
var gN,gO,cb,cc,gP,gQ,cd,ce,cf,gR,gS,cg,ch,ci,cj,gT int32
var gU,ck,cl,cm,cn,co,gV,gW,cp,cq,cr,cs,ct,cu,gX,gY int32
var cv,cw,cx,cy,cz,cA,cB,gZ,g0,cC,cD,cE,cF,cG,cH,g1 int32
var g2,cI,cJ,cK,cL,cM,g3,g4,cN,cO,cP,cQ,g5,g6,cR,cS int32
var cT,g7,g8,cU,cV,g9,ha,cW,hb,u,hc,hd,he,hf,cX,cY int32
var hg,hh,cZ,c0,c1,hi,hj,c2,c3,c4,c5,hk,hl,c6,c7,c8 int32
var c9,da,hm,hn,db,dc,dd,de,df,dg,ho,hp,dh,di,dj,dk int32
var dl,dm,dn,hq,hr,do,dp,dq,dr,ds,dt,hs,ht,du,dv,dw int32
var dx,dy,hu,hv,dz,dA,dB,dC,hw,hx,dD,dE,dF,hy,hz,dG int32
var dH,hA,hB,dI,hC,n,hD,hE,hF,dJ,dK,hG,hH,dL,dM,dN int32
var hI,hJ,dO,dP,dQ,dR,hK,hL,dS,dT,dU,dV,dW,hM,hN,dX int32
var dY,dZ,d0,d1,d2,hO,hP,d3,d4,d5,d6,d7,d8,d9,hQ,hR int32
var ea,eb,ec,ed,ee,ef,hS,hT,eg,eh,ei,ej,ek,hU,hV,el int32
var em,en,eo,hW,hX,ep,eq,er,hY,hZ,es,et,h0,h1,eu,h2 int32
var h3,A,B,C,h4,S,ev,ew,ex,h5,h6,h7,ap,ey,ez,eA int32
var eB,T,h8,aq,eC,h9,ia,U,ar,as,at,au,eD,eE,ib,eF int32
var ic,id,ie,eG,eH,ig,av,eI,D,E,F,ih,V,eJ,eK,eL int32
var ii,ij,ik,aw,eM,eN,eO,eP,W,il,ax,eQ,im,in,X,ay int32
var az,aA,aB,eR,eS,io,eT,ip,aC,eU,G,H,I,iq,eV,ir int32
var is,it,iu,aD,iv,eW,iw,eX,ix,eY,iy,eZ,iz,e0,iA,e1 int32
var e2,iB,iC,iD,aE,aF,aG,aH,Y,aI,iE,iF,iG,e3,iH,iI int32
var iJ,e4,iK,aJ,aK,aL,e5,iL,iM,iN,iO,e6,iP,iQ,iR,iS int32
var iT,e7,iU,e8,iV,iW,aM,iX,J,K,L,iY,Z,e9,fa,fb int32
var iZ,i0,i1,aN,fc,fd,fe,ff,aa,i2,aO,fg,i3,i4,ab,aP int32
var aQ,aR,aS,fh,fi,i5,i6,i7,i8,ac,i9,ja,jb,N,O,P int32
var jc,ad,fj,fk,fl,jd,je,jf,aT,fm,fn,fo,fp,ae,jg,aU int32
var fq,jh,ji,af,aV,aW,aX,aY,fr,fs,jj,jk,jl,jm,jn,jo int32
var jp,aZ,oW,jq,oX int32
var oY,oZ,jr,o0,o1,o2,o3,e,js,i,jt,o4,o5,o6,o7,o8 int64
var o9,ju,jv,jw,pa,pb,pc,pd,pe,pf,pg,ph,jx,jy,jz,jA int64
var pi,pj,pk,pl,pm,pn,po,pp,pq,pr,jB,jC,jD,jE,jF,ps int64
var pt,pu,pv,pw,px,py,pz,pA,pB,pC,pD,jG,jH,jI,jJ,jK int64
var jL,pE,pF,pG,pH,pI,pJ,pK,pL,pM,pN,pO,pP,pQ,pR,jM int64
var jN,jO,jP,jQ,jR,jS,pS,pT,pU,pV,pW,pX,pY,pZ,p0,p1 int64
var p2,p3,p4,p5,p6,p7,jT,jU,jV,jW,jX,jY,jZ,j0,p8,p9 int64
var qa,qb,qc,qd,qe,qf,qg,qh,qi,qj,qk,ql,j1,j2,j3,j4 int64
var j5,j6,j7,qm,qn,qo,qp,qq,qr,qs,qt,qu,qv,qw,qx,j8 int64
var j9,ka,kb,kc,kd,qy,qz,qA,qB,qC,qD,qE,qF,qG,qH,ke int64
var kf,kg,kh,ki,qI,qJ,qK,qL,qM,qN,qO,qP,kj,kk,kl,km int64
var qQ,qR,qS,qT,qU,qV,kn,ko,kp,qW,qX,qY,qZ,kq,kr,q0 int64
var q1,ks,q2,q3,kt,q4,q5,q6,q7,f,ku,j,kv,q8,q9,ra int64
var rb,rc,rd,kw,kx,ky,re,rf,rg,rh,ri,rj,rk,rl,kz,kA int64
var kB,kC,rm,rn,ro,rp,rq,rr,rs,rt,ru,rv,kD,kE,kF,kG int64
var kH,rw,rx,ry,rz,rA,rB,rC,rD,rE,rF,rG,rH,kI,kJ,kK int64
var kL,kM,kN,rI,rJ,rK,rL,rM,rN,rO,rP,rQ,rR,rS,rT,rU int64
var rV,kO,kP,kQ,kR,kS,kT,kU,rW,rX,rY,rZ,r0,r1,r2,r3 int64
var r4,r5,r6,r7,r8,r9,sa,sb,kV,kW,kX,kY,kZ,k0,k1,k2 int64
var sc,sd,se,sf,sg,sh,si,sj,sk,sl,sm,sn,so,sp,k3,k4 int64
var k5,k6,k7,k8,k9,sq,sr,ss,st,su,sv,sw,sx,sy,sz,sA int64
var sB,la,lb,lc,ld,le,lf,sC,sD,sE,sF,sG,sH,sI,sJ,sK int64
var sL,lg,lh,li,lj,lk,sM,sN,sO,sP,sQ,sR,sS,sT,ll,lm int64
var ln,lo,sU,sV,sW,sX,sY,sZ,lp,lq,lr,s0,s1,s2,s3,ls int64
var lt,s4,s5,lu,v,s6,s7,lv,s8,s9,ta,tb,g,lw,k,lx int64
var tc,td,te,tf,tg,th,ly,lz,lA,ti,tj,tk,tl,tm,tn,to int64
var tp,lB,lC,lD,lE,tq,tr,ts,tt,tu,tv,tw,tx,ty,tz,lF int64
var lG,lH,lI,lJ,tA,tB,tC,tD,tE,tF,tG,tH,tI,tJ,tK,tL int64
var lK,lL,lM,lN,lO,lP,tM,tN,tO,tP,tQ,tR,tS,tT,tU,tV int64
var tW,tX,tY,tZ,lQ,lR,lS,lT,lU,lV,lW,t0,t1,t2,t3,t4 int64
var t5,t6,t7,t8,t9,ua,ub,uc,ud,ue,uf,lX,lY,lZ,l7,l8 int64
var l9,ma,mb,ug,uh,ui,uj,uk,ul,um,un,uo,up,uq,ur,us int64
var ut,mc,md,me,mf,mg,mh,mi,uu,uv,uw,ux,uy,uz,uA,uB int64
var uC,uD,uE,uF,mj,mk,ml,mm,mn,mo,uG,uH,uI,uJ,uK,uL int64
var uM,uN,uO,uP,mp,mq,mr,ms,mt,uQ,uR,uS,uT,uU,uV,uW int64
var uX,mu,mv,mw,mx,uY,uZ,u0,u1,u2,u3,my,mz,mA,u4,u5 int64
var u6,u7,mB,mC,u8,u9,mD,va,vb,mE,vc,vd,ve,vf,h,mF int64
var l,mG,vg,vh,vi,vj,vk,vl,mH,mI,mJ,vm,vn,vo,vp,vq int64
var vr,vs,vt,mK,mL,mM,mN,vu,vv,vw,vx,vy,vz,vA,vB,vC int64
var vD,mO,mP,mQ,mR,mS,vE,vF,vG,vH,vI,vJ,vK,vL,vM,vN int64
var vO,vP,mT,mU,mV,mW,mX,mY,vQ,vR,vS,vT,vU,vV,vW,vX int64
var vY,vZ,v0,v1,v2,v3,mZ,m0,m1,m2,m3,m4,m5,v4,v5,v6 int64
var v7,v8,v9,wa,wb,wc,wd,we,wf,wg,wh,wi,wj,m6,m7,m8 int64
var m9,na,nb,nc,nd,wk,wl,wm,wn,wo,wp,wq,wr,ws,wt,wu int64
var wv,ww,wx,ne,nf,ng,nh,ni,nj,nk,wy,wz,wA,wB,wC,wD int64
var wE,wF,wG,wH,wI,wJ,nl,nm,nn,no,np,nq,wK,wL,wM,wN int64
var wO,wP,wQ,wR,wS,wT,nr,ns,nt,nu,nv,wU,wV,wW,wX,wY int64
var wZ,w0,w1,nw,nx,ny,nz,w2,w3,w4,w5,w6,w7,nA,nB,nC int64
var w8,w9,xa,xb,nD,nE,xc,xd,nF,nG,nH,xe,xf,nI,xg,xh int64
var a0,nJ,xi,xj,nK,xk,xl,nL,ft,nM,nN,xm,xn,nO,fu,nP int64
var xo,xp,nQ,xq,xr,a1,nR,xs,xt,nS,xu,xv,nT,nU,fv,nV int64
var nW,xw,xx,nX,xy,xz,a2,nY,xA,xB,nZ,xC,xD,n0,fw,n1 int64
var n2,xE,xF,n3,fx,n4,xG,xH,n5,xI,xJ,a3,n6,xK,xL,n7 int64
var xM,xN,n8,n9,fy,oa,ob,xO,xP,oc,xQ,xR,a4,od,xS,xT int64
var oe,xU,xV,of,fz,og,oh,xW,xX,oi,fA,oj,xY,xZ,ok,x0 int64
var x1,a5,ol,x2,x3,om,x4,x5,on,oo,fB,op,oq,x6,x7,or int64
var x8,x9,a6,os,ya,yb,ot,yc,yd,ou,fC,ov,ow,ye,yf,ox int64
var fD,oy,yg,yh,oz,yi,yj,a7,oA,yk,yl,oB,ym,yn,oC,oD int64
var fE int64
_=oH
oE=m.G0
oF=m.G4
if oE-oF<65536{goto w
}
oG=m.G0
m.G0=oG-32
a8=l4|l5
r=base.I32_div_s(l3,int32(2))
if l3!=8{goto h
}
if a8!=0{goto h
}
oY=int64(*_u32(a,uint32(l2)))
oZ=int64(*_u32(a,uint32(l1)))
jr=oY*oZ
*_u32(a,uint32(l0))=uint32(jr)
o0=int64(*_u32(a,uint32(l2)))
o1=int64(*_u32(a,uint32(l1)+4))
o2=int64(*_u32(a,uint32(l2)+4))
o3=int64(*_u32(a,uint32(l1)))
e=32
js=o2*o3+int64(uint64(jr)>>(uint(e)%64))
i=4294967295
jt=o0*o1+js&i
*_u32(a,uint32(l0)+4)=uint32(jt)
o4=int64(*_u32(a,uint32(l2)+8))
o5=int64(*_u32(a,uint32(l1)))
o6=int64(*_u32(a,uint32(l2)+4))
o7=int64(*_u32(a,uint32(l1)+4))
fF=base.I32_wrap_i64(int64(uint64(jt)>>(uint(e)%64)))
fG=fF+base.I32_wrap_i64(int64(uint64(js)>>(uint(e)%64)))
o8=int64(*_u32(a,uint32(l2)))
o9=int64(*_u32(a,uint32(l1)+8))
ju=base.I64_extend_i32_u(fG)+o8*o9
jv=o6*o7+ju&i
jw=o4*o5+jv&i
*_u32(a,uint32(l0)+8)=uint32(jw)
pa=int64(*_u32(a,uint32(l2)))
pb=int64(*_u32(a,uint32(l1)+12))
pc=int64(*_u32(a,uint32(l2)+4))
pd=int64(*_u32(a,uint32(l1)+8))
pe=int64(*_u32(a,uint32(l2)+8))
pf=int64(*_u32(a,uint32(l1)+4))
fH=base.I32_wrap_i64(int64(uint64(ju)>>(uint(e)%64)))
a9=fH+base.B2i32(uint32(fG)<uint32(fF))
ba=a9+base.I32_wrap_i64(int64(uint64(jv)>>(uint(e)%64)))
fI=ba+base.I32_wrap_i64(int64(uint64(jw)>>(uint(e)%64)))
pg=int64(*_u32(a,uint32(l2)+12))
ph=int64(*_u32(a,uint32(l1)))
jx=base.I64_extend_i32_u(fI)+pg*ph
jy=pe*pf+jx&i
jz=pc*pd+jy&i
jA=pa*pb+jz&i
*_u32(a,uint32(l0)+12)=uint32(jA)
pi=int64(*_u32(a,uint32(l2)+16))
pj=int64(*_u32(a,uint32(l1)))
pk=int64(*_u32(a,uint32(l2)+12))
pl=int64(*_u32(a,uint32(l1)+4))
pm=int64(*_u32(a,uint32(l2)+8))
pn=int64(*_u32(a,uint32(l1)+8))
po=int64(*_u32(a,uint32(l2)+4))
pp=int64(*_u32(a,uint32(l1)+12))
fJ=base.B2i32(uint32(a9)<uint32(fH))+base.B2i32(uint32(ba)<uint32(a9))+base.B2i32(uint32(fI)<uint32(ba))
bb=fJ+base.I32_wrap_i64(int64(uint64(jx)>>(uint(e)%64)))
bc=bb+base.I32_wrap_i64(int64(uint64(jy)>>(uint(e)%64)))
bd=bc+base.I32_wrap_i64(int64(uint64(jz)>>(uint(e)%64)))
fK=bd+base.I32_wrap_i64(int64(uint64(jA)>>(uint(e)%64)))
pq=int64(*_u32(a,uint32(l2)))
pr=int64(*_u32(a,uint32(l1)+16))
jB=base.I64_extend_i32_u(fK)+pq*pr
jC=po*pp+jB&i
jD=pm*pn+jC&i
jE=pk*pl+jD&i
jF=pi*pj+jE&i
*_u32(a,uint32(l0)+16)=uint32(jF)
ps=int64(*_u32(a,uint32(l2)))
pt=int64(*_u32(a,uint32(l1)+20))
pu=int64(*_u32(a,uint32(l2)+4))
pv=int64(*_u32(a,uint32(l1)+16))
pw=int64(*_u32(a,uint32(l2)+8))
px=int64(*_u32(a,uint32(l1)+12))
py=int64(*_u32(a,uint32(l2)+12))
pz=int64(*_u32(a,uint32(l1)+8))
pA=int64(*_u32(a,uint32(l2)+16))
pB=int64(*_u32(a,uint32(l1)+4))
fL=base.B2i32(uint32(bb)<uint32(fJ))+base.B2i32(uint32(bc)<uint32(bb))+base.B2i32(uint32(bd)<uint32(bc))+base.B2i32(uint32(fK)<uint32(bd))
be=fL+base.I32_wrap_i64(int64(uint64(jB)>>(uint(e)%64)))
bf=be+base.I32_wrap_i64(int64(uint64(jC)>>(uint(e)%64)))
bg=bf+base.I32_wrap_i64(int64(uint64(jD)>>(uint(e)%64)))
bh=bg+base.I32_wrap_i64(int64(uint64(jE)>>(uint(e)%64)))
fM=bh+base.I32_wrap_i64(int64(uint64(jF)>>(uint(e)%64)))
pC=int64(*_u32(a,uint32(l2)+20))
pD=int64(*_u32(a,uint32(l1)))
jG=base.I64_extend_i32_u(fM)+pC*pD
jH=pA*pB+jG&i
jI=py*pz+jH&i
jJ=pw*px+jI&i
jK=pu*pv+jJ&i
jL=ps*pt+jK&i
*_u32(a,uint32(l0)+20)=uint32(jL)
pE=int64(*_u32(a,uint32(l2)+24))
pF=int64(*_u32(a,uint32(l1)))
pG=int64(*_u32(a,uint32(l2)+20))
pH=int64(*_u32(a,uint32(l1)+4))
pI=int64(*_u32(a,uint32(l2)+16))
pJ=int64(*_u32(a,uint32(l1)+8))
pK=int64(*_u32(a,uint32(l2)+12))
pL=int64(*_u32(a,uint32(l1)+12))
pM=int64(*_u32(a,uint32(l2)+8))
pN=int64(*_u32(a,uint32(l1)+16))
pO=int64(*_u32(a,uint32(l2)+4))
pP=int64(*_u32(a,uint32(l1)+20))
fN=base.B2i32(uint32(be)<uint32(fL))+base.B2i32(uint32(bf)<uint32(be))+base.B2i32(uint32(bg)<uint32(bf))+base.B2i32(uint32(bh)<uint32(bg))+base.B2i32(uint32(fM)<uint32(bh))
bi=fN+base.I32_wrap_i64(int64(uint64(jG)>>(uint(e)%64)))
bj=bi+base.I32_wrap_i64(int64(uint64(jH)>>(uint(e)%64)))
bk=bj+base.I32_wrap_i64(int64(uint64(jI)>>(uint(e)%64)))
bl=bk+base.I32_wrap_i64(int64(uint64(jJ)>>(uint(e)%64)))
bm=bl+base.I32_wrap_i64(int64(uint64(jK)>>(uint(e)%64)))
fO=bm+base.I32_wrap_i64(int64(uint64(jL)>>(uint(e)%64)))
pQ=int64(*_u32(a,uint32(l2)))
pR=int64(*_u32(a,uint32(l1)+24))
jM=base.I64_extend_i32_u(fO)+pQ*pR
jN=pO*pP+jM&i
jO=pM*pN+jN&i
jP=pK*pL+jO&i
jQ=pI*pJ+jP&i
jR=pG*pH+jQ&i
jS=pE*pF+jR&i
*_u32(a,uint32(l0)+24)=uint32(jS)
pS=int64(*_u32(a,uint32(l2)))
pT=int64(*_u32(a,uint32(l1)+28))
pU=int64(*_u32(a,uint32(l2)+4))
pV=int64(*_u32(a,uint32(l1)+24))
pW=int64(*_u32(a,uint32(l2)+8))
pX=int64(*_u32(a,uint32(l1)+20))
pY=int64(*_u32(a,uint32(l2)+12))
pZ=int64(*_u32(a,uint32(l1)+16))
p0=int64(*_u32(a,uint32(l2)+16))
p1=int64(*_u32(a,uint32(l1)+12))
p2=int64(*_u32(a,uint32(l2)+20))
p3=int64(*_u32(a,uint32(l1)+8))
p4=int64(*_u32(a,uint32(l2)+24))
p5=int64(*_u32(a,uint32(l1)+4))
fP=base.B2i32(uint32(bi)<uint32(fN))+base.B2i32(uint32(bj)<uint32(bi))+base.B2i32(uint32(bk)<uint32(bj))+base.B2i32(uint32(bl)<uint32(bk))+base.B2i32(uint32(bm)<uint32(bl))+base.B2i32(uint32(fO)<uint32(bm))
bn=fP+base.I32_wrap_i64(int64(uint64(jM)>>(uint(e)%64)))
bo=bn+base.I32_wrap_i64(int64(uint64(jN)>>(uint(e)%64)))
bp=bo+base.I32_wrap_i64(int64(uint64(jO)>>(uint(e)%64)))
bq=bp+base.I32_wrap_i64(int64(uint64(jP)>>(uint(e)%64)))
br=bq+base.I32_wrap_i64(int64(uint64(jQ)>>(uint(e)%64)))
bs=br+base.I32_wrap_i64(int64(uint64(jR)>>(uint(e)%64)))
fQ=bs+base.I32_wrap_i64(int64(uint64(jS)>>(uint(e)%64)))
p6=int64(*_u32(a,uint32(l2)+28))
p7=int64(*_u32(a,uint32(l1)))
jT=base.I64_extend_i32_u(fQ)+p6*p7
jU=p4*p5+jT&i
jV=p2*p3+jU&i
jW=p0*p1+jV&i
jX=pY*pZ+jW&i
jY=pW*pX+jX&i
jZ=pU*pV+jY&i
j0=pS*pT+jZ&i
*_u32(a,uint32(l0)+28)=uint32(j0)
p8=int64(*_u32(a,uint32(l2)+28))
p9=int64(*_u32(a,uint32(l1)+4))
qa=int64(*_u32(a,uint32(l2)+24))
qb=int64(*_u32(a,uint32(l1)+8))
qc=int64(*_u32(a,uint32(l2)+20))
qd=int64(*_u32(a,uint32(l1)+12))
qe=int64(*_u32(a,uint32(l2)+16))
qf=int64(*_u32(a,uint32(l1)+16))
qg=int64(*_u32(a,uint32(l2)+12))
qh=int64(*_u32(a,uint32(l1)+20))
qi=int64(*_u32(a,uint32(l2)+8))
qj=int64(*_u32(a,uint32(l1)+24))
fR=base.B2i32(uint32(bn)<uint32(fP))+base.B2i32(uint32(bo)<uint32(bn))+base.B2i32(uint32(bp)<uint32(bo))+base.B2i32(uint32(bq)<uint32(bp))+base.B2i32(uint32(br)<uint32(bq))+base.B2i32(uint32(bs)<uint32(br))+base.B2i32(uint32(fQ)<uint32(bs))
bt=fR+base.I32_wrap_i64(int64(uint64(jT)>>(uint(e)%64)))
bu=bt+base.I32_wrap_i64(int64(uint64(jU)>>(uint(e)%64)))
bv=bu+base.I32_wrap_i64(int64(uint64(jV)>>(uint(e)%64)))
bw=bv+base.I32_wrap_i64(int64(uint64(jW)>>(uint(e)%64)))
bx=bw+base.I32_wrap_i64(int64(uint64(jX)>>(uint(e)%64)))
by=bx+base.I32_wrap_i64(int64(uint64(jY)>>(uint(e)%64)))
bz=by+base.I32_wrap_i64(int64(uint64(jZ)>>(uint(e)%64)))
fS=bz+base.I32_wrap_i64(int64(uint64(j0)>>(uint(e)%64)))
qk=int64(*_u32(a,uint32(l2)+4))
ql=int64(*_u32(a,uint32(l1)+28))
j1=base.I64_extend_i32_u(fS)+qk*ql
j2=qi*qj+j1&i
j3=qg*qh+j2&i
j4=qe*qf+j3&i
j5=qc*qd+j4&i
j6=qa*qb+j5&i
j7=p8*p9+j6&i
*_u32(a,uint32(l0)+32)=uint32(j7)
qm=int64(*_u32(a,uint32(l2)+8))
qn=int64(*_u32(a,uint32(l1)+28))
qo=int64(*_u32(a,uint32(l2)+12))
qp=int64(*_u32(a,uint32(l1)+24))
qq=int64(*_u32(a,uint32(l2)+16))
qr=int64(*_u32(a,uint32(l1)+20))
qs=int64(*_u32(a,uint32(l2)+20))
qt=int64(*_u32(a,uint32(l1)+16))
qu=int64(*_u32(a,uint32(l2)+24))
qv=int64(*_u32(a,uint32(l1)+12))
fT=base.B2i32(uint32(bt)<uint32(fR))+base.B2i32(uint32(bu)<uint32(bt))+base.B2i32(uint32(bv)<uint32(bu))+base.B2i32(uint32(bw)<uint32(bv))+base.B2i32(uint32(bx)<uint32(bw))+base.B2i32(uint32(by)<uint32(bx))+base.B2i32(uint32(bz)<uint32(by))+base.B2i32(uint32(fS)<uint32(bz))
bA=fT+base.I32_wrap_i64(int64(uint64(j1)>>(uint(e)%64)))
bB=bA+base.I32_wrap_i64(int64(uint64(j2)>>(uint(e)%64)))
bC=bB+base.I32_wrap_i64(int64(uint64(j3)>>(uint(e)%64)))
bD=bC+base.I32_wrap_i64(int64(uint64(j4)>>(uint(e)%64)))
bE=bD+base.I32_wrap_i64(int64(uint64(j5)>>(uint(e)%64)))
bF=bE+base.I32_wrap_i64(int64(uint64(j6)>>(uint(e)%64)))
fU=bF+base.I32_wrap_i64(int64(uint64(j7)>>(uint(e)%64)))
qw=int64(*_u32(a,uint32(l2)+28))
qx=int64(*_u32(a,uint32(l1)+8))
j8=base.I64_extend_i32_u(fU)+qw*qx
j9=qu*qv+j8&i
ka=qs*qt+j9&i
kb=qq*qr+ka&i
kc=qo*qp+kb&i
kd=qm*qn+kc&i
*_u32(a,uint32(l0)+36)=uint32(kd)
qy=int64(*_u32(a,uint32(l2)+28))
qz=int64(*_u32(a,uint32(l1)+12))
qA=int64(*_u32(a,uint32(l2)+24))
qB=int64(*_u32(a,uint32(l1)+16))
qC=int64(*_u32(a,uint32(l2)+20))
qD=int64(*_u32(a,uint32(l1)+20))
qE=int64(*_u32(a,uint32(l2)+16))
qF=int64(*_u32(a,uint32(l1)+24))
fV=base.B2i32(uint32(bA)<uint32(fT))+base.B2i32(uint32(bB)<uint32(bA))+base.B2i32(uint32(bC)<uint32(bB))+base.B2i32(uint32(bD)<uint32(bC))+base.B2i32(uint32(bE)<uint32(bD))+base.B2i32(uint32(bF)<uint32(bE))+base.B2i32(uint32(fU)<uint32(bF))
bG=fV+base.I32_wrap_i64(int64(uint64(j8)>>(uint(e)%64)))
bH=bG+base.I32_wrap_i64(int64(uint64(j9)>>(uint(e)%64)))
bI=bH+base.I32_wrap_i64(int64(uint64(ka)>>(uint(e)%64)))
bJ=bI+base.I32_wrap_i64(int64(uint64(kb)>>(uint(e)%64)))
bK=bJ+base.I32_wrap_i64(int64(uint64(kc)>>(uint(e)%64)))
fW=bK+base.I32_wrap_i64(int64(uint64(kd)>>(uint(e)%64)))
qG=int64(*_u32(a,uint32(l2)+12))
qH=int64(*_u32(a,uint32(l1)+28))
ke=base.I64_extend_i32_u(fW)+qG*qH
kf=qE*qF+ke&i
kg=qC*qD+kf&i
kh=qA*qB+kg&i
ki=qy*qz+kh&i
*_u32(a,uint32(l0)+40)=uint32(ki)
qI=int64(*_u32(a,uint32(l2)+16))
qJ=int64(*_u32(a,uint32(l1)+28))
qK=int64(*_u32(a,uint32(l2)+20))
qL=int64(*_u32(a,uint32(l1)+24))
qM=int64(*_u32(a,uint32(l2)+24))
qN=int64(*_u32(a,uint32(l1)+20))
fX=base.B2i32(uint32(bG)<uint32(fV))+base.B2i32(uint32(bH)<uint32(bG))+base.B2i32(uint32(bI)<uint32(bH))+base.B2i32(uint32(bJ)<uint32(bI))+base.B2i32(uint32(bK)<uint32(bJ))+base.B2i32(uint32(fW)<uint32(bK))
bL=fX+base.I32_wrap_i64(int64(uint64(ke)>>(uint(e)%64)))
bM=bL+base.I32_wrap_i64(int64(uint64(kf)>>(uint(e)%64)))
bN=bM+base.I32_wrap_i64(int64(uint64(kg)>>(uint(e)%64)))
bO=bN+base.I32_wrap_i64(int64(uint64(kh)>>(uint(e)%64)))
fY=bO+base.I32_wrap_i64(int64(uint64(ki)>>(uint(e)%64)))
qO=int64(*_u32(a,uint32(l2)+28))
qP=int64(*_u32(a,uint32(l1)+16))
kj=base.I64_extend_i32_u(fY)+qO*qP
kk=qM*qN+kj&i
kl=qK*qL+kk&i
km=qI*qJ+kl&i
*_u32(a,uint32(l0)+44)=uint32(km)
qQ=int64(*_u32(a,uint32(l2)+28))
qR=int64(*_u32(a,uint32(l1)+20))
qS=int64(*_u32(a,uint32(l2)+24))
qT=int64(*_u32(a,uint32(l1)+24))
fZ=base.B2i32(uint32(bL)<uint32(fX))+base.B2i32(uint32(bM)<uint32(bL))+base.B2i32(uint32(bN)<uint32(bM))+base.B2i32(uint32(bO)<uint32(bN))+base.B2i32(uint32(fY)<uint32(bO))
bP=fZ+base.I32_wrap_i64(int64(uint64(kj)>>(uint(e)%64)))
bQ=bP+base.I32_wrap_i64(int64(uint64(kk)>>(uint(e)%64)))
bR=bQ+base.I32_wrap_i64(int64(uint64(kl)>>(uint(e)%64)))
f0=bR+base.I32_wrap_i64(int64(uint64(km)>>(uint(e)%64)))
qU=int64(*_u32(a,uint32(l2)+20))
qV=int64(*_u32(a,uint32(l1)+28))
kn=base.I64_extend_i32_u(f0)+qU*qV
ko=qS*qT+kn&i
kp=qQ*qR+ko&i
*_u32(a,uint32(l0)+48)=uint32(kp)
qW=int64(*_u32(a,uint32(l2)+24))
qX=int64(*_u32(a,uint32(l1)+28))
f1=base.B2i32(uint32(bP)<uint32(fZ))+base.B2i32(uint32(bQ)<uint32(bP))+base.B2i32(uint32(bR)<uint32(bQ))+base.B2i32(uint32(f0)<uint32(bR))
bS=f1+base.I32_wrap_i64(int64(uint64(kn)>>(uint(e)%64)))
bT=bS+base.I32_wrap_i64(int64(uint64(ko)>>(uint(e)%64)))
f2=bT+base.I32_wrap_i64(int64(uint64(kp)>>(uint(e)%64)))
qY=int64(*_u32(a,uint32(l2)+28))
qZ=int64(*_u32(a,uint32(l1)+24))
kq=base.I64_extend_i32_u(f2)+qY*qZ
kr=qW*qX+kq&i
*_u32(a,uint32(l0)+52)=uint32(kr)
q0=int64(*_u32(a,uint32(l2)+28))
q1=int64(*_u32(a,uint32(l1)+28))
f3=base.B2i32(uint32(bS)<uint32(f1))+base.B2i32(uint32(bT)<uint32(bS))+base.B2i32(uint32(f2)<uint32(bT))
bU=f3+base.I32_wrap_i64(int64(uint64(kq)>>(uint(e)%64)))
f4=bU+base.I32_wrap_i64(int64(uint64(kr)>>(uint(e)%64)))
ks=q0*q1+base.I64_extend_i32_u(f4)
*_u32(a,uint32(l0)+56)=uint32(ks)
*_i32(a,uint32(l0)+60)=base.I32_wrap_i64(int64(uint64(ks)>>(uint(e)%64)))+(base.B2i32(uint32(bU)<uint32(f3))+base.B2i32(uint32(f4)<uint32(bU)))
i:oX=m.G0
m.G0=oX+32
return
w:base.Wasm_trap_unreachable()
for{}
h:if l3<=15{goto x
}
R=1
y=r<<2
b=l1+y
p=l4+r
gb=0
t=gb-l4
if gb<=t{goto j
}
gc=2
b3=p<<(uint(gc)%32)-t<<(uint(gc)%32)+b-4
gd=t
y:oS= *_i32(a,uint32(b3))
if oS==0{goto z
}
al= -1
d:c=l2+y
q=l5+r
if 0<=l5{goto k
}
gu=2
b7=q<<(uint(gu)%32)-l5<<(uint(gu)%32)+l2-4
gv=l5
A:oU= *_i32(a,uint32(b7))
if oU==0{goto B
}
ao= -1
e:switch al*3+ao+4{case 0:goto C
case 1,3,4,5,7:goto D
case 2:goto E
case 6:goto F
case 8:goto G
default:z=R
}
b:if l3&2147483646!=16{goto l
}
if a8!=0{goto l
}
o=l6+l3<<2
d=l6+32
q2=int64(*_u32(a,uint32(d)))
q3=int64(*_u32(a,uint32(l6)))
kt=q2*q3
*_u32(a,uint32(o))=uint32(kt)
q4=int64(*_u32(a,uint32(d)))
q5=int64(*_u32(a,uint32(l6)+4))
q6=int64(*_u32(a,uint32(d)+4))
q7=int64(*_u32(a,uint32(l6)))
f=32
ku=q6*q7+int64(uint64(kt)>>(uint(f)%64))
j=4294967295
kv=q4*q5+ku&j
*_u32(a,uint32(o)+4)=uint32(kv)
q8=int64(*_u32(a,uint32(d)+8))
q9=int64(*_u32(a,uint32(l6)))
ra=int64(*_u32(a,uint32(d)+4))
rb=int64(*_u32(a,uint32(l6)+4))
gM=base.I32_wrap_i64(int64(uint64(kv)>>(uint(f)%64)))
gN=gM+base.I32_wrap_i64(int64(uint64(ku)>>(uint(f)%64)))
rc=int64(*_u32(a,uint32(d)))
rd=int64(*_u32(a,uint32(l6)+8))
kw=base.I64_extend_i32_u(gN)+rc*rd
kx=ra*rb+kw&j
ky=q8*q9+kx&j
*_u32(a,uint32(o)+8)=uint32(ky)
re=int64(*_u32(a,uint32(d)))
rf=int64(*_u32(a,uint32(l6)+12))
rg=int64(*_u32(a,uint32(d)+4))
rh=int64(*_u32(a,uint32(l6)+8))
ri=int64(*_u32(a,uint32(d)+8))
rj=int64(*_u32(a,uint32(l6)+4))
gO=base.I32_wrap_i64(int64(uint64(kw)>>(uint(f)%64)))
cb=gO+base.B2i32(uint32(gN)<uint32(gM))
cc=cb+base.I32_wrap_i64(int64(uint64(kx)>>(uint(f)%64)))
gP=cc+base.I32_wrap_i64(int64(uint64(ky)>>(uint(f)%64)))
rk=int64(*_u32(a,uint32(d)+12))
rl=int64(*_u32(a,uint32(l6)))
kz=base.I64_extend_i32_u(gP)+rk*rl
kA=ri*rj+kz&j
kB=rg*rh+kA&j
kC=re*rf+kB&j
*_u32(a,uint32(o)+12)=uint32(kC)
rm=int64(*_u32(a,uint32(d)+16))
rn=int64(*_u32(a,uint32(l6)))
ro=int64(*_u32(a,uint32(d)+12))
rp=int64(*_u32(a,uint32(l6)+4))
rq=int64(*_u32(a,uint32(d)+8))
rr=int64(*_u32(a,uint32(l6)+8))
rs=int64(*_u32(a,uint32(d)+4))
rt=int64(*_u32(a,uint32(l6)+12))
gQ=base.B2i32(uint32(cb)<uint32(gO))+base.B2i32(uint32(cc)<uint32(cb))+base.B2i32(uint32(gP)<uint32(cc))
cd=gQ+base.I32_wrap_i64(int64(uint64(kz)>>(uint(f)%64)))
ce=cd+base.I32_wrap_i64(int64(uint64(kA)>>(uint(f)%64)))
cf=ce+base.I32_wrap_i64(int64(uint64(kB)>>(uint(f)%64)))
gR=cf+base.I32_wrap_i64(int64(uint64(kC)>>(uint(f)%64)))
ru=int64(*_u32(a,uint32(d)))
rv=int64(*_u32(a,uint32(l6)+16))
kD=base.I64_extend_i32_u(gR)+ru*rv
kE=rs*rt+kD&j
kF=rq*rr+kE&j
kG=ro*rp+kF&j
kH=rm*rn+kG&j
*_u32(a,uint32(o)+16)=uint32(kH)
rw=int64(*_u32(a,uint32(d)))
rx=int64(*_u32(a,uint32(l6)+20))
ry=int64(*_u32(a,uint32(d)+4))
rz=int64(*_u32(a,uint32(l6)+16))
rA=int64(*_u32(a,uint32(d)+8))
rB=int64(*_u32(a,uint32(l6)+12))
rC=int64(*_u32(a,uint32(d)+12))
rD=int64(*_u32(a,uint32(l6)+8))
rE=int64(*_u32(a,uint32(d)+16))
rF=int64(*_u32(a,uint32(l6)+4))
gS=base.B2i32(uint32(cd)<uint32(gQ))+base.B2i32(uint32(ce)<uint32(cd))+base.B2i32(uint32(cf)<uint32(ce))+base.B2i32(uint32(gR)<uint32(cf))
cg=gS+base.I32_wrap_i64(int64(uint64(kD)>>(uint(f)%64)))
ch=cg+base.I32_wrap_i64(int64(uint64(kE)>>(uint(f)%64)))
ci=ch+base.I32_wrap_i64(int64(uint64(kF)>>(uint(f)%64)))
cj=ci+base.I32_wrap_i64(int64(uint64(kG)>>(uint(f)%64)))
gT=cj+base.I32_wrap_i64(int64(uint64(kH)>>(uint(f)%64)))
rG=int64(*_u32(a,uint32(d)+20))
rH=int64(*_u32(a,uint32(l6)))
kI=base.I64_extend_i32_u(gT)+rG*rH
kJ=rE*rF+kI&j
kK=rC*rD+kJ&j
kL=rA*rB+kK&j
kM=ry*rz+kL&j
kN=rw*rx+kM&j
*_u32(a,uint32(o)+20)=uint32(kN)
rI=int64(*_u32(a,uint32(d)+24))
rJ=int64(*_u32(a,uint32(l6)))
rK=int64(*_u32(a,uint32(d)+20))
rL=int64(*_u32(a,uint32(l6)+4))
rM=int64(*_u32(a,uint32(d)+16))
rN=int64(*_u32(a,uint32(l6)+8))
rO=int64(*_u32(a,uint32(d)+12))
rP=int64(*_u32(a,uint32(l6)+12))
rQ=int64(*_u32(a,uint32(d)+8))
rR=int64(*_u32(a,uint32(l6)+16))
rS=int64(*_u32(a,uint32(d)+4))
rT=int64(*_u32(a,uint32(l6)+20))
gU=base.B2i32(uint32(cg)<uint32(gS))+base.B2i32(uint32(ch)<uint32(cg))+base.B2i32(uint32(ci)<uint32(ch))+base.B2i32(uint32(cj)<uint32(ci))+base.B2i32(uint32(gT)<uint32(cj))
ck=gU+base.I32_wrap_i64(int64(uint64(kI)>>(uint(f)%64)))
cl=ck+base.I32_wrap_i64(int64(uint64(kJ)>>(uint(f)%64)))
cm=cl+base.I32_wrap_i64(int64(uint64(kK)>>(uint(f)%64)))
cn=cm+base.I32_wrap_i64(int64(uint64(kL)>>(uint(f)%64)))
co=cn+base.I32_wrap_i64(int64(uint64(kM)>>(uint(f)%64)))
gV=co+base.I32_wrap_i64(int64(uint64(kN)>>(uint(f)%64)))
rU=int64(*_u32(a,uint32(d)))
rV=int64(*_u32(a,uint32(l6)+24))
kO=base.I64_extend_i32_u(gV)+rU*rV
kP=rS*rT+kO&j
kQ=rQ*rR+kP&j
kR=rO*rP+kQ&j
kS=rM*rN+kR&j
kT=rK*rL+kS&j
kU=rI*rJ+kT&j
*_u32(a,uint32(o)+24)=uint32(kU)
rW=int64(*_u32(a,uint32(d)))
rX=int64(*_u32(a,uint32(l6)+28))
rY=int64(*_u32(a,uint32(d)+4))
rZ=int64(*_u32(a,uint32(l6)+24))
r0=int64(*_u32(a,uint32(d)+8))
r1=int64(*_u32(a,uint32(l6)+20))
r2=int64(*_u32(a,uint32(d)+12))
r3=int64(*_u32(a,uint32(l6)+16))
r4=int64(*_u32(a,uint32(d)+16))
r5=int64(*_u32(a,uint32(l6)+12))
r6=int64(*_u32(a,uint32(d)+20))
r7=int64(*_u32(a,uint32(l6)+8))
r8=int64(*_u32(a,uint32(d)+24))
r9=int64(*_u32(a,uint32(l6)+4))
gW=base.B2i32(uint32(ck)<uint32(gU))+base.B2i32(uint32(cl)<uint32(ck))+base.B2i32(uint32(cm)<uint32(cl))+base.B2i32(uint32(cn)<uint32(cm))+base.B2i32(uint32(co)<uint32(cn))+base.B2i32(uint32(gV)<uint32(co))
cp=gW+base.I32_wrap_i64(int64(uint64(kO)>>(uint(f)%64)))
cq=cp+base.I32_wrap_i64(int64(uint64(kP)>>(uint(f)%64)))
cr=cq+base.I32_wrap_i64(int64(uint64(kQ)>>(uint(f)%64)))
cs=cr+base.I32_wrap_i64(int64(uint64(kR)>>(uint(f)%64)))
ct=cs+base.I32_wrap_i64(int64(uint64(kS)>>(uint(f)%64)))
cu=ct+base.I32_wrap_i64(int64(uint64(kT)>>(uint(f)%64)))
gX=cu+base.I32_wrap_i64(int64(uint64(kU)>>(uint(f)%64)))
sa=int64(*_u32(a,uint32(d)+28))
sb=int64(*_u32(a,uint32(l6)))
kV=base.I64_extend_i32_u(gX)+sa*sb
kW=r8*r9+kV&j
kX=r6*r7+kW&j
kY=r4*r5+kX&j
kZ=r2*r3+kY&j
k0=r0*r1+kZ&j
k1=rY*rZ+k0&j
k2=rW*rX+k1&j
*_u32(a,uint32(o)+28)=uint32(k2)
sc=int64(*_u32(a,uint32(d)+28))
sd=int64(*_u32(a,uint32(l6)+4))
se=int64(*_u32(a,uint32(d)+24))
sf=int64(*_u32(a,uint32(l6)+8))
sg=int64(*_u32(a,uint32(d)+20))
sh=int64(*_u32(a,uint32(l6)+12))
si=int64(*_u32(a,uint32(d)+16))
sj=int64(*_u32(a,uint32(l6)+16))
sk=int64(*_u32(a,uint32(d)+12))
sl=int64(*_u32(a,uint32(l6)+20))
sm=int64(*_u32(a,uint32(d)+8))
sn=int64(*_u32(a,uint32(l6)+24))
gY=base.B2i32(uint32(cp)<uint32(gW))+base.B2i32(uint32(cq)<uint32(cp))+base.B2i32(uint32(cr)<uint32(cq))+base.B2i32(uint32(cs)<uint32(cr))+base.B2i32(uint32(ct)<uint32(cs))+base.B2i32(uint32(cu)<uint32(ct))+base.B2i32(uint32(gX)<uint32(cu))
cv=gY+base.I32_wrap_i64(int64(uint64(kV)>>(uint(f)%64)))
cw=cv+base.I32_wrap_i64(int64(uint64(kW)>>(uint(f)%64)))
cx=cw+base.I32_wrap_i64(int64(uint64(kX)>>(uint(f)%64)))
cy=cx+base.I32_wrap_i64(int64(uint64(kY)>>(uint(f)%64)))
cz=cy+base.I32_wrap_i64(int64(uint64(kZ)>>(uint(f)%64)))
cA=cz+base.I32_wrap_i64(int64(uint64(k0)>>(uint(f)%64)))
cB=cA+base.I32_wrap_i64(int64(uint64(k1)>>(uint(f)%64)))
gZ=cB+base.I32_wrap_i64(int64(uint64(k2)>>(uint(f)%64)))
so=int64(*_u32(a,uint32(d)+4))
sp=int64(*_u32(a,uint32(l6)+28))
k3=base.I64_extend_i32_u(gZ)+so*sp
k4=sm*sn+k3&j
k5=sk*sl+k4&j
k6=si*sj+k5&j
k7=sg*sh+k6&j
k8=se*sf+k7&j
k9=sc*sd+k8&j
*_u32(a,uint32(o)+32)=uint32(k9)
sq=int64(*_u32(a,uint32(d)+8))
sr=int64(*_u32(a,uint32(l6)+28))
ss=int64(*_u32(a,uint32(d)+12))
st=int64(*_u32(a,uint32(l6)+24))
su=int64(*_u32(a,uint32(d)+16))
sv=int64(*_u32(a,uint32(l6)+20))
sw=int64(*_u32(a,uint32(d)+20))
sx=int64(*_u32(a,uint32(l6)+16))
sy=int64(*_u32(a,uint32(d)+24))
sz=int64(*_u32(a,uint32(l6)+12))
g0=base.B2i32(uint32(cv)<uint32(gY))+base.B2i32(uint32(cw)<uint32(cv))+base.B2i32(uint32(cx)<uint32(cw))+base.B2i32(uint32(cy)<uint32(cx))+base.B2i32(uint32(cz)<uint32(cy))+base.B2i32(uint32(cA)<uint32(cz))+base.B2i32(uint32(cB)<uint32(cA))+base.B2i32(uint32(gZ)<uint32(cB))
cC=g0+base.I32_wrap_i64(int64(uint64(k3)>>(uint(f)%64)))
cD=cC+base.I32_wrap_i64(int64(uint64(k4)>>(uint(f)%64)))
cE=cD+base.I32_wrap_i64(int64(uint64(k5)>>(uint(f)%64)))
cF=cE+base.I32_wrap_i64(int64(uint64(k6)>>(uint(f)%64)))
cG=cF+base.I32_wrap_i64(int64(uint64(k7)>>(uint(f)%64)))
cH=cG+base.I32_wrap_i64(int64(uint64(k8)>>(uint(f)%64)))
g1=cH+base.I32_wrap_i64(int64(uint64(k9)>>(uint(f)%64)))
sA=int64(*_u32(a,uint32(d)+28))
sB=int64(*_u32(a,uint32(l6)+8))
la=base.I64_extend_i32_u(g1)+sA*sB
lb=sy*sz+la&j
lc=sw*sx+lb&j
ld=su*sv+lc&j
le=ss*st+ld&j
lf=sq*sr+le&j
*_u32(a,uint32(o)+36)=uint32(lf)
sC=int64(*_u32(a,uint32(d)+28))
sD=int64(*_u32(a,uint32(l6)+12))
sE=int64(*_u32(a,uint32(d)+24))
sF=int64(*_u32(a,uint32(l6)+16))
sG=int64(*_u32(a,uint32(d)+20))
sH=int64(*_u32(a,uint32(l6)+20))
sI=int64(*_u32(a,uint32(d)+16))
sJ=int64(*_u32(a,uint32(l6)+24))
g2=base.B2i32(uint32(cC)<uint32(g0))+base.B2i32(uint32(cD)<uint32(cC))+base.B2i32(uint32(cE)<uint32(cD))+base.B2i32(uint32(cF)<uint32(cE))+base.B2i32(uint32(cG)<uint32(cF))+base.B2i32(uint32(cH)<uint32(cG))+base.B2i32(uint32(g1)<uint32(cH))
cI=g2+base.I32_wrap_i64(int64(uint64(la)>>(uint(f)%64)))
cJ=cI+base.I32_wrap_i64(int64(uint64(lb)>>(uint(f)%64)))
cK=cJ+base.I32_wrap_i64(int64(uint64(lc)>>(uint(f)%64)))
cL=cK+base.I32_wrap_i64(int64(uint64(ld)>>(uint(f)%64)))
cM=cL+base.I32_wrap_i64(int64(uint64(le)>>(uint(f)%64)))
g3=cM+base.I32_wrap_i64(int64(uint64(lf)>>(uint(f)%64)))
sK=int64(*_u32(a,uint32(d)+12))
sL=int64(*_u32(a,uint32(l6)+28))
lg=base.I64_extend_i32_u(g3)+sK*sL
lh=sI*sJ+lg&j
li=sG*sH+lh&j
lj=sE*sF+li&j
lk=sC*sD+lj&j
*_u32(a,uint32(o)+40)=uint32(lk)
sM=int64(*_u32(a,uint32(d)+16))
sN=int64(*_u32(a,uint32(l6)+28))
sO=int64(*_u32(a,uint32(d)+20))
sP=int64(*_u32(a,uint32(l6)+24))
sQ=int64(*_u32(a,uint32(d)+24))
sR=int64(*_u32(a,uint32(l6)+20))
g4=base.B2i32(uint32(cI)<uint32(g2))+base.B2i32(uint32(cJ)<uint32(cI))+base.B2i32(uint32(cK)<uint32(cJ))+base.B2i32(uint32(cL)<uint32(cK))+base.B2i32(uint32(cM)<uint32(cL))+base.B2i32(uint32(g3)<uint32(cM))
cN=g4+base.I32_wrap_i64(int64(uint64(lg)>>(uint(f)%64)))
cO=cN+base.I32_wrap_i64(int64(uint64(lh)>>(uint(f)%64)))
cP=cO+base.I32_wrap_i64(int64(uint64(li)>>(uint(f)%64)))
cQ=cP+base.I32_wrap_i64(int64(uint64(lj)>>(uint(f)%64)))
g5=cQ+base.I32_wrap_i64(int64(uint64(lk)>>(uint(f)%64)))
sS=int64(*_u32(a,uint32(d)+28))
sT=int64(*_u32(a,uint32(l6)+16))
ll=base.I64_extend_i32_u(g5)+sS*sT
lm=sQ*sR+ll&j
ln=sO*sP+lm&j
lo=sM*sN+ln&j
*_u32(a,uint32(o)+44)=uint32(lo)
sU=int64(*_u32(a,uint32(d)+28))
sV=int64(*_u32(a,uint32(l6)+20))
sW=int64(*_u32(a,uint32(d)+24))
sX=int64(*_u32(a,uint32(l6)+24))
g6=base.B2i32(uint32(cN)<uint32(g4))+base.B2i32(uint32(cO)<uint32(cN))+base.B2i32(uint32(cP)<uint32(cO))+base.B2i32(uint32(cQ)<uint32(cP))+base.B2i32(uint32(g5)<uint32(cQ))
cR=g6+base.I32_wrap_i64(int64(uint64(ll)>>(uint(f)%64)))
cS=cR+base.I32_wrap_i64(int64(uint64(lm)>>(uint(f)%64)))
cT=cS+base.I32_wrap_i64(int64(uint64(ln)>>(uint(f)%64)))
g7=cT+base.I32_wrap_i64(int64(uint64(lo)>>(uint(f)%64)))
sY=int64(*_u32(a,uint32(d)+20))
sZ=int64(*_u32(a,uint32(l6)+28))
lp=base.I64_extend_i32_u(g7)+sY*sZ
lq=sW*sX+lp&j
lr=sU*sV+lq&j
*_u32(a,uint32(o)+48)=uint32(lr)
s0=int64(*_u32(a,uint32(d)+24))
s1=int64(*_u32(a,uint32(l6)+28))
g8=base.B2i32(uint32(cR)<uint32(g6))+base.B2i32(uint32(cS)<uint32(cR))+base.B2i32(uint32(cT)<uint32(cS))+base.B2i32(uint32(g7)<uint32(cT))
cU=g8+base.I32_wrap_i64(int64(uint64(lp)>>(uint(f)%64)))
cV=cU+base.I32_wrap_i64(int64(uint64(lq)>>(uint(f)%64)))
g9=cV+base.I32_wrap_i64(int64(uint64(lr)>>(uint(f)%64)))
s2=int64(*_u32(a,uint32(d)+28))
s3=int64(*_u32(a,uint32(l6)+24))
ls=base.I64_extend_i32_u(g9)+s2*s3
lt=s0*s1+ls&j
*_u32(a,uint32(o)+52)=uint32(lt)
s4=int64(*_u32(a,uint32(d)+28))
s5=int64(*_u32(a,uint32(l6)+28))
ha=base.B2i32(uint32(cU)<uint32(g8))+base.B2i32(uint32(cV)<uint32(cU))+base.B2i32(uint32(g9)<uint32(cV))
cW=ha+base.I32_wrap_i64(int64(uint64(ls)>>(uint(f)%64)))
hb=cW+base.I32_wrap_i64(int64(uint64(lt)>>(uint(f)%64)))
lu=s4*s5+base.I64_extend_i32_u(hb)
*_u32(a,uint32(o)+56)=uint32(lu)
*_i32(a,uint32(o)+60)=base.I32_wrap_i64(int64(uint64(lu)>>(uint(f)%64)))+(base.B2i32(uint32(cW)<uint32(ha))+base.B2i32(uint32(hb)<uint32(cW)))
hc=z
H:s6=int64(*_u32(a,uint32(l2)))
s7=int64(*_u32(a,uint32(l1)))
lv=s6*s7
*_u32(a,uint32(l0))=uint32(lv)
s8=int64(*_u32(a,uint32(l2)))
s9=int64(*_u32(a,uint32(l1)+4))
ta=int64(*_u32(a,uint32(l2)+4))
tb=int64(*_u32(a,uint32(l1)))
g=32
lw=ta*tb+int64(uint64(lv)>>(uint(g)%64))
k=4294967295
lx=s8*s9+lw&k
*_u32(a,uint32(l0)+4)=uint32(lx)
tc=int64(*_u32(a,uint32(l2)+8))
td=int64(*_u32(a,uint32(l1)))
te=int64(*_u32(a,uint32(l2)+4))
tf=int64(*_u32(a,uint32(l1)+4))
hd=base.I32_wrap_i64(int64(uint64(lx)>>(uint(g)%64)))
he=hd+base.I32_wrap_i64(int64(uint64(lw)>>(uint(g)%64)))
tg=int64(*_u32(a,uint32(l2)))
th=int64(*_u32(a,uint32(l1)+8))
ly=base.I64_extend_i32_u(he)+tg*th
lz=te*tf+ly&k
lA=tc*td+lz&k
*_u32(a,uint32(l0)+8)=uint32(lA)
ti=int64(*_u32(a,uint32(l2)))
tj=int64(*_u32(a,uint32(l1)+12))
tk=int64(*_u32(a,uint32(l2)+4))
tl=int64(*_u32(a,uint32(l1)+8))
tm=int64(*_u32(a,uint32(l2)+8))
tn=int64(*_u32(a,uint32(l1)+4))
hf=base.I32_wrap_i64(int64(uint64(ly)>>(uint(g)%64)))
cX=hf+base.B2i32(uint32(he)<uint32(hd))
cY=cX+base.I32_wrap_i64(int64(uint64(lz)>>(uint(g)%64)))
hg=cY+base.I32_wrap_i64(int64(uint64(lA)>>(uint(g)%64)))
to=int64(*_u32(a,uint32(l2)+12))
tp=int64(*_u32(a,uint32(l1)))
lB=base.I64_extend_i32_u(hg)+to*tp
lC=tm*tn+lB&k
lD=tk*tl+lC&k
lE=ti*tj+lD&k
*_u32(a,uint32(l0)+12)=uint32(lE)
tq=int64(*_u32(a,uint32(l2)+16))
tr=int64(*_u32(a,uint32(l1)))
ts=int64(*_u32(a,uint32(l2)+12))
tt=int64(*_u32(a,uint32(l1)+4))
tu=int64(*_u32(a,uint32(l2)+8))
tv=int64(*_u32(a,uint32(l1)+8))
tw=int64(*_u32(a,uint32(l2)+4))
tx=int64(*_u32(a,uint32(l1)+12))
hh=base.B2i32(uint32(cX)<uint32(hf))+base.B2i32(uint32(cY)<uint32(cX))+base.B2i32(uint32(hg)<uint32(cY))
cZ=hh+base.I32_wrap_i64(int64(uint64(lB)>>(uint(g)%64)))
c0=cZ+base.I32_wrap_i64(int64(uint64(lC)>>(uint(g)%64)))
c1=c0+base.I32_wrap_i64(int64(uint64(lD)>>(uint(g)%64)))
hi=c1+base.I32_wrap_i64(int64(uint64(lE)>>(uint(g)%64)))
ty=int64(*_u32(a,uint32(l2)))
tz=int64(*_u32(a,uint32(l1)+16))
lF=base.I64_extend_i32_u(hi)+ty*tz
lG=tw*tx+lF&k
lH=tu*tv+lG&k
lI=ts*tt+lH&k
lJ=tq*tr+lI&k
*_u32(a,uint32(l0)+16)=uint32(lJ)
tA=int64(*_u32(a,uint32(l2)))
tB=int64(*_u32(a,uint32(l1)+20))
tC=int64(*_u32(a,uint32(l2)+4))
tD=int64(*_u32(a,uint32(l1)+16))
tE=int64(*_u32(a,uint32(l2)+8))
tF=int64(*_u32(a,uint32(l1)+12))
tG=int64(*_u32(a,uint32(l2)+12))
tH=int64(*_u32(a,uint32(l1)+8))
tI=int64(*_u32(a,uint32(l2)+16))
tJ=int64(*_u32(a,uint32(l1)+4))
hj=base.B2i32(uint32(cZ)<uint32(hh))+base.B2i32(uint32(c0)<uint32(cZ))+base.B2i32(uint32(c1)<uint32(c0))+base.B2i32(uint32(hi)<uint32(c1))
c2=hj+base.I32_wrap_i64(int64(uint64(lF)>>(uint(g)%64)))
c3=c2+base.I32_wrap_i64(int64(uint64(lG)>>(uint(g)%64)))
c4=c3+base.I32_wrap_i64(int64(uint64(lH)>>(uint(g)%64)))
c5=c4+base.I32_wrap_i64(int64(uint64(lI)>>(uint(g)%64)))
hk=c5+base.I32_wrap_i64(int64(uint64(lJ)>>(uint(g)%64)))
tK=int64(*_u32(a,uint32(l2)+20))
tL=int64(*_u32(a,uint32(l1)))
lK=base.I64_extend_i32_u(hk)+tK*tL
lL=tI*tJ+lK&k
lM=tG*tH+lL&k
lN=tE*tF+lM&k
lO=tC*tD+lN&k
lP=tA*tB+lO&k
*_u32(a,uint32(l0)+20)=uint32(lP)
tM=int64(*_u32(a,uint32(l2)+24))
tN=int64(*_u32(a,uint32(l1)))
tO=int64(*_u32(a,uint32(l2)+20))
tP=int64(*_u32(a,uint32(l1)+4))
tQ=int64(*_u32(a,uint32(l2)+16))
tR=int64(*_u32(a,uint32(l1)+8))
tS=int64(*_u32(a,uint32(l2)+12))
tT=int64(*_u32(a,uint32(l1)+12))
tU=int64(*_u32(a,uint32(l2)+8))
tV=int64(*_u32(a,uint32(l1)+16))
tW=int64(*_u32(a,uint32(l2)+4))
tX=int64(*_u32(a,uint32(l1)+20))
hl=base.B2i32(uint32(c2)<uint32(hj))+base.B2i32(uint32(c3)<uint32(c2))+base.B2i32(uint32(c4)<uint32(c3))+base.B2i32(uint32(c5)<uint32(c4))+base.B2i32(uint32(hk)<uint32(c5))
c6=hl+base.I32_wrap_i64(int64(uint64(lK)>>(uint(g)%64)))
c7=c6+base.I32_wrap_i64(int64(uint64(lL)>>(uint(g)%64)))
c8=c7+base.I32_wrap_i64(int64(uint64(lM)>>(uint(g)%64)))
c9=c8+base.I32_wrap_i64(int64(uint64(lN)>>(uint(g)%64)))
da=c9+base.I32_wrap_i64(int64(uint64(lO)>>(uint(g)%64)))
hm=da+base.I32_wrap_i64(int64(uint64(lP)>>(uint(g)%64)))
tY=int64(*_u32(a,uint32(l2)))
tZ=int64(*_u32(a,uint32(l1)+24))
lQ=base.I64_extend_i32_u(hm)+tY*tZ
lR=tW*tX+lQ&k
lS=tU*tV+lR&k
lT=tS*tT+lS&k
lU=tQ*tR+lT&k
lV=tO*tP+lU&k
lW=tM*tN+lV&k
*_u32(a,uint32(l0)+24)=uint32(lW)
t0=int64(*_u32(a,uint32(l2)))
t1=int64(*_u32(a,uint32(l1)+28))
t2=int64(*_u32(a,uint32(l2)+4))
t3=int64(*_u32(a,uint32(l1)+24))
t4=int64(*_u32(a,uint32(l2)+8))
t5=int64(*_u32(a,uint32(l1)+20))
t6=int64(*_u32(a,uint32(l2)+12))
t7=int64(*_u32(a,uint32(l1)+16))
t8=int64(*_u32(a,uint32(l2)+16))
t9=int64(*_u32(a,uint32(l1)+12))
ua=int64(*_u32(a,uint32(l2)+20))
ub=int64(*_u32(a,uint32(l1)+8))
uc=int64(*_u32(a,uint32(l2)+24))
ud=int64(*_u32(a,uint32(l1)+4))
hn=base.B2i32(uint32(c6)<uint32(hl))+base.B2i32(uint32(c7)<uint32(c6))+base.B2i32(uint32(c8)<uint32(c7))+base.B2i32(uint32(c9)<uint32(c8))+base.B2i32(uint32(da)<uint32(c9))+base.B2i32(uint32(hm)<uint32(da))
db=hn+base.I32_wrap_i64(int64(uint64(lQ)>>(uint(g)%64)))
dc=db+base.I32_wrap_i64(int64(uint64(lR)>>(uint(g)%64)))
dd=dc+base.I32_wrap_i64(int64(uint64(lS)>>(uint(g)%64)))
de=dd+base.I32_wrap_i64(int64(uint64(lT)>>(uint(g)%64)))
df=de+base.I32_wrap_i64(int64(uint64(lU)>>(uint(g)%64)))
dg=df+base.I32_wrap_i64(int64(uint64(lV)>>(uint(g)%64)))
ho=dg+base.I32_wrap_i64(int64(uint64(lW)>>(uint(g)%64)))
ue=int64(*_u32(a,uint32(l2)+28))
uf=int64(*_u32(a,uint32(l1)))
lX=base.I64_extend_i32_u(ho)+ue*uf
lY=uc*ud+lX&k
lZ=ua*ub+lY&k
l7=t8*t9+lZ&k
l8=t6*t7+l7&k
l9=t4*t5+l8&k
ma=t2*t3+l9&k
mb=t0*t1+ma&k
*_u32(a,uint32(l0)+28)=uint32(mb)
ug=int64(*_u32(a,uint32(l2)+28))
uh=int64(*_u32(a,uint32(l1)+4))
ui=int64(*_u32(a,uint32(l2)+24))
uj=int64(*_u32(a,uint32(l1)+8))
uk=int64(*_u32(a,uint32(l2)+20))
ul=int64(*_u32(a,uint32(l1)+12))
um=int64(*_u32(a,uint32(l2)+16))
un=int64(*_u32(a,uint32(l1)+16))
uo=int64(*_u32(a,uint32(l2)+12))
up=int64(*_u32(a,uint32(l1)+20))
uq=int64(*_u32(a,uint32(l2)+8))
ur=int64(*_u32(a,uint32(l1)+24))
hp=base.B2i32(uint32(db)<uint32(hn))+base.B2i32(uint32(dc)<uint32(db))+base.B2i32(uint32(dd)<uint32(dc))+base.B2i32(uint32(de)<uint32(dd))+base.B2i32(uint32(df)<uint32(de))+base.B2i32(uint32(dg)<uint32(df))+base.B2i32(uint32(ho)<uint32(dg))
dh=hp+base.I32_wrap_i64(int64(uint64(lX)>>(uint(g)%64)))
di=dh+base.I32_wrap_i64(int64(uint64(lY)>>(uint(g)%64)))
dj=di+base.I32_wrap_i64(int64(uint64(lZ)>>(uint(g)%64)))
dk=dj+base.I32_wrap_i64(int64(uint64(l7)>>(uint(g)%64)))
dl=dk+base.I32_wrap_i64(int64(uint64(l8)>>(uint(g)%64)))
dm=dl+base.I32_wrap_i64(int64(uint64(l9)>>(uint(g)%64)))
dn=dm+base.I32_wrap_i64(int64(uint64(ma)>>(uint(g)%64)))
hq=dn+base.I32_wrap_i64(int64(uint64(mb)>>(uint(g)%64)))
us=int64(*_u32(a,uint32(l2)+4))
ut=int64(*_u32(a,uint32(l1)+28))
mc=base.I64_extend_i32_u(hq)+us*ut
md=uq*ur+mc&k
me=uo*up+md&k
mf=um*un+me&k
mg=uk*ul+mf&k
mh=ui*uj+mg&k
mi=ug*uh+mh&k
*_u32(a,uint32(l0)+32)=uint32(mi)
uu=int64(*_u32(a,uint32(l2)+8))
uv=int64(*_u32(a,uint32(l1)+28))
uw=int64(*_u32(a,uint32(l2)+12))
ux=int64(*_u32(a,uint32(l1)+24))
uy=int64(*_u32(a,uint32(l2)+16))
uz=int64(*_u32(a,uint32(l1)+20))
uA=int64(*_u32(a,uint32(l2)+20))
uB=int64(*_u32(a,uint32(l1)+16))
uC=int64(*_u32(a,uint32(l2)+24))
uD=int64(*_u32(a,uint32(l1)+12))
hr=base.B2i32(uint32(dh)<uint32(hp))+base.B2i32(uint32(di)<uint32(dh))+base.B2i32(uint32(dj)<uint32(di))+base.B2i32(uint32(dk)<uint32(dj))+base.B2i32(uint32(dl)<uint32(dk))+base.B2i32(uint32(dm)<uint32(dl))+base.B2i32(uint32(dn)<uint32(dm))+base.B2i32(uint32(hq)<uint32(dn))
do=hr+base.I32_wrap_i64(int64(uint64(mc)>>(uint(g)%64)))
dp=do+base.I32_wrap_i64(int64(uint64(md)>>(uint(g)%64)))
dq=dp+base.I32_wrap_i64(int64(uint64(me)>>(uint(g)%64)))
dr=dq+base.I32_wrap_i64(int64(uint64(mf)>>(uint(g)%64)))
ds=dr+base.I32_wrap_i64(int64(uint64(mg)>>(uint(g)%64)))
dt=ds+base.I32_wrap_i64(int64(uint64(mh)>>(uint(g)%64)))
hs=dt+base.I32_wrap_i64(int64(uint64(mi)>>(uint(g)%64)))
uE=int64(*_u32(a,uint32(l2)+28))
uF=int64(*_u32(a,uint32(l1)+8))
mj=base.I64_extend_i32_u(hs)+uE*uF
mk=uC*uD+mj&k
ml=uA*uB+mk&k
mm=uy*uz+ml&k
mn=uw*ux+mm&k
mo=uu*uv+mn&k
*_u32(a,uint32(l0)+36)=uint32(mo)
uG=int64(*_u32(a,uint32(l2)+28))
uH=int64(*_u32(a,uint32(l1)+12))
uI=int64(*_u32(a,uint32(l2)+24))
uJ=int64(*_u32(a,uint32(l1)+16))
uK=int64(*_u32(a,uint32(l2)+20))
uL=int64(*_u32(a,uint32(l1)+20))
uM=int64(*_u32(a,uint32(l2)+16))
uN=int64(*_u32(a,uint32(l1)+24))
ht=base.B2i32(uint32(do)<uint32(hr))+base.B2i32(uint32(dp)<uint32(do))+base.B2i32(uint32(dq)<uint32(dp))+base.B2i32(uint32(dr)<uint32(dq))+base.B2i32(uint32(ds)<uint32(dr))+base.B2i32(uint32(dt)<uint32(ds))+base.B2i32(uint32(hs)<uint32(dt))
du=ht+base.I32_wrap_i64(int64(uint64(mj)>>(uint(g)%64)))
dv=du+base.I32_wrap_i64(int64(uint64(mk)>>(uint(g)%64)))
dw=dv+base.I32_wrap_i64(int64(uint64(ml)>>(uint(g)%64)))
dx=dw+base.I32_wrap_i64(int64(uint64(mm)>>(uint(g)%64)))
dy=dx+base.I32_wrap_i64(int64(uint64(mn)>>(uint(g)%64)))
hu=dy+base.I32_wrap_i64(int64(uint64(mo)>>(uint(g)%64)))
uO=int64(*_u32(a,uint32(l2)+12))
uP=int64(*_u32(a,uint32(l1)+28))
mp=base.I64_extend_i32_u(hu)+uO*uP
mq=uM*uN+mp&k
mr=uK*uL+mq&k
ms=uI*uJ+mr&k
mt=uG*uH+ms&k
*_u32(a,uint32(l0)+40)=uint32(mt)
uQ=int64(*_u32(a,uint32(l2)+16))
uR=int64(*_u32(a,uint32(l1)+28))
uS=int64(*_u32(a,uint32(l2)+20))
uT=int64(*_u32(a,uint32(l1)+24))
uU=int64(*_u32(a,uint32(l2)+24))
uV=int64(*_u32(a,uint32(l1)+20))
hv=base.B2i32(uint32(du)<uint32(ht))+base.B2i32(uint32(dv)<uint32(du))+base.B2i32(uint32(dw)<uint32(dv))+base.B2i32(uint32(dx)<uint32(dw))+base.B2i32(uint32(dy)<uint32(dx))+base.B2i32(uint32(hu)<uint32(dy))
dz=hv+base.I32_wrap_i64(int64(uint64(mp)>>(uint(g)%64)))
dA=dz+base.I32_wrap_i64(int64(uint64(mq)>>(uint(g)%64)))
dB=dA+base.I32_wrap_i64(int64(uint64(mr)>>(uint(g)%64)))
dC=dB+base.I32_wrap_i64(int64(uint64(ms)>>(uint(g)%64)))
hw=dC+base.I32_wrap_i64(int64(uint64(mt)>>(uint(g)%64)))
uW=int64(*_u32(a,uint32(l2)+28))
uX=int64(*_u32(a,uint32(l1)+16))
mu=base.I64_extend_i32_u(hw)+uW*uX
mv=uU*uV+mu&k
mw=uS*uT+mv&k
mx=uQ*uR+mw&k
*_u32(a,uint32(l0)+44)=uint32(mx)
uY=int64(*_u32(a,uint32(l2)+28))
uZ=int64(*_u32(a,uint32(l1)+20))
u0=int64(*_u32(a,uint32(l2)+24))
u1=int64(*_u32(a,uint32(l1)+24))
hx=base.B2i32(uint32(dz)<uint32(hv))+base.B2i32(uint32(dA)<uint32(dz))+base.B2i32(uint32(dB)<uint32(dA))+base.B2i32(uint32(dC)<uint32(dB))+base.B2i32(uint32(hw)<uint32(dC))
dD=hx+base.I32_wrap_i64(int64(uint64(mu)>>(uint(g)%64)))
dE=dD+base.I32_wrap_i64(int64(uint64(mv)>>(uint(g)%64)))
dF=dE+base.I32_wrap_i64(int64(uint64(mw)>>(uint(g)%64)))
hy=dF+base.I32_wrap_i64(int64(uint64(mx)>>(uint(g)%64)))
u2=int64(*_u32(a,uint32(l2)+20))
u3=int64(*_u32(a,uint32(l1)+28))
my=base.I64_extend_i32_u(hy)+u2*u3
mz=u0*u1+my&k
mA=uY*uZ+mz&k
*_u32(a,uint32(l0)+48)=uint32(mA)
u4=int64(*_u32(a,uint32(l2)+24))
u5=int64(*_u32(a,uint32(l1)+28))
hz=base.B2i32(uint32(dD)<uint32(hx))+base.B2i32(uint32(dE)<uint32(dD))+base.B2i32(uint32(dF)<uint32(dE))+base.B2i32(uint32(hy)<uint32(dF))
dG=hz+base.I32_wrap_i64(int64(uint64(my)>>(uint(g)%64)))
dH=dG+base.I32_wrap_i64(int64(uint64(mz)>>(uint(g)%64)))
hA=dH+base.I32_wrap_i64(int64(uint64(mA)>>(uint(g)%64)))
u6=int64(*_u32(a,uint32(l2)+28))
u7=int64(*_u32(a,uint32(l1)+24))
mB=base.I64_extend_i32_u(hA)+u6*u7
mC=u4*u5+mB&k
*_u32(a,uint32(l0)+52)=uint32(mC)
u8=int64(*_u32(a,uint32(l2)+28))
u9=int64(*_u32(a,uint32(l1)+28))
hB=base.B2i32(uint32(dG)<uint32(hz))+base.B2i32(uint32(dH)<uint32(dG))+base.B2i32(uint32(hA)<uint32(dH))
dI=hB+base.I32_wrap_i64(int64(uint64(mB)>>(uint(g)%64)))
hC=dI+base.I32_wrap_i64(int64(uint64(mC)>>(uint(g)%64)))
mD=u8*u9+base.I64_extend_i32_u(hC)
*_u32(a,uint32(l0)+56)=uint32(mD)
*_i32(a,uint32(l0)+60)=base.I32_wrap_i64(int64(uint64(mD)>>(uint(g)%64)))+(base.B2i32(uint32(dI)<uint32(hB))+base.B2i32(uint32(hC)<uint32(dI)))
n=l0+l3<<2
va=int64(*_u32(a,uint32(c)))
vb=int64(*_u32(a,uint32(b)))
mE=va*vb
*_u32(a,uint32(n))=uint32(mE)
vc=int64(*_u32(a,uint32(c)))
vd=int64(*_u32(a,uint32(b)+4))
ve=int64(*_u32(a,uint32(c)+4))
vf=int64(*_u32(a,uint32(b)))
h=32
mF=ve*vf+int64(uint64(mE)>>(uint(h)%64))
l=4294967295
mG=vc*vd+mF&l
*_u32(a,uint32(n)+4)=uint32(mG)
vg=int64(*_u32(a,uint32(c)+8))
vh=int64(*_u32(a,uint32(b)))
vi=int64(*_u32(a,uint32(c)+4))
vj=int64(*_u32(a,uint32(b)+4))
hD=base.I32_wrap_i64(int64(uint64(mG)>>(uint(h)%64)))
hE=hD+base.I32_wrap_i64(int64(uint64(mF)>>(uint(h)%64)))
vk=int64(*_u32(a,uint32(c)))
vl=int64(*_u32(a,uint32(b)+8))
mH=base.I64_extend_i32_u(hE)+vk*vl
mI=vi*vj+mH&l
mJ=vg*vh+mI&l
*_u32(a,uint32(n)+8)=uint32(mJ)
vm=int64(*_u32(a,uint32(c)))
vn=int64(*_u32(a,uint32(b)+12))
vo=int64(*_u32(a,uint32(c)+4))
vp=int64(*_u32(a,uint32(b)+8))
vq=int64(*_u32(a,uint32(c)+8))
vr=int64(*_u32(a,uint32(b)+4))
hF=base.I32_wrap_i64(int64(uint64(mH)>>(uint(h)%64)))
dJ=hF+base.B2i32(uint32(hE)<uint32(hD))
dK=dJ+base.I32_wrap_i64(int64(uint64(mI)>>(uint(h)%64)))
hG=dK+base.I32_wrap_i64(int64(uint64(mJ)>>(uint(h)%64)))
vs=int64(*_u32(a,uint32(c)+12))
vt=int64(*_u32(a,uint32(b)))
mK=base.I64_extend_i32_u(hG)+vs*vt
mL=vq*vr+mK&l
mM=vo*vp+mL&l
mN=vm*vn+mM&l
*_u32(a,uint32(n)+12)=uint32(mN)
vu=int64(*_u32(a,uint32(c)+16))
vv=int64(*_u32(a,uint32(b)))
vw=int64(*_u32(a,uint32(c)+12))
vx=int64(*_u32(a,uint32(b)+4))
vy=int64(*_u32(a,uint32(c)+8))
vz=int64(*_u32(a,uint32(b)+8))
vA=int64(*_u32(a,uint32(c)+4))
vB=int64(*_u32(a,uint32(b)+12))
hH=base.B2i32(uint32(dJ)<uint32(hF))+base.B2i32(uint32(dK)<uint32(dJ))+base.B2i32(uint32(hG)<uint32(dK))
dL=hH+base.I32_wrap_i64(int64(uint64(mK)>>(uint(h)%64)))
dM=dL+base.I32_wrap_i64(int64(uint64(mL)>>(uint(h)%64)))
dN=dM+base.I32_wrap_i64(int64(uint64(mM)>>(uint(h)%64)))
hI=dN+base.I32_wrap_i64(int64(uint64(mN)>>(uint(h)%64)))
vC=int64(*_u32(a,uint32(c)))
vD=int64(*_u32(a,uint32(b)+16))
mO=base.I64_extend_i32_u(hI)+vC*vD
mP=vA*vB+mO&l
mQ=vy*vz+mP&l
mR=vw*vx+mQ&l
mS=vu*vv+mR&l
*_u32(a,uint32(n)+16)=uint32(mS)
vE=int64(*_u32(a,uint32(c)))
vF=int64(*_u32(a,uint32(b)+20))
vG=int64(*_u32(a,uint32(c)+4))
vH=int64(*_u32(a,uint32(b)+16))
vI=int64(*_u32(a,uint32(c)+8))
vJ=int64(*_u32(a,uint32(b)+12))
vK=int64(*_u32(a,uint32(c)+12))
vL=int64(*_u32(a,uint32(b)+8))
vM=int64(*_u32(a,uint32(c)+16))
vN=int64(*_u32(a,uint32(b)+4))
hJ=base.B2i32(uint32(dL)<uint32(hH))+base.B2i32(uint32(dM)<uint32(dL))+base.B2i32(uint32(dN)<uint32(dM))+base.B2i32(uint32(hI)<uint32(dN))
dO=hJ+base.I32_wrap_i64(int64(uint64(mO)>>(uint(h)%64)))
dP=dO+base.I32_wrap_i64(int64(uint64(mP)>>(uint(h)%64)))
dQ=dP+base.I32_wrap_i64(int64(uint64(mQ)>>(uint(h)%64)))
dR=dQ+base.I32_wrap_i64(int64(uint64(mR)>>(uint(h)%64)))
hK=dR+base.I32_wrap_i64(int64(uint64(mS)>>(uint(h)%64)))
vO=int64(*_u32(a,uint32(c)+20))
vP=int64(*_u32(a,uint32(b)))
mT=base.I64_extend_i32_u(hK)+vO*vP
mU=vM*vN+mT&l
mV=vK*vL+mU&l
mW=vI*vJ+mV&l
mX=vG*vH+mW&l
mY=vE*vF+mX&l
*_u32(a,uint32(n)+20)=uint32(mY)
vQ=int64(*_u32(a,uint32(c)+24))
vR=int64(*_u32(a,uint32(b)))
vS=int64(*_u32(a,uint32(c)+20))
vT=int64(*_u32(a,uint32(b)+4))
vU=int64(*_u32(a,uint32(c)+16))
vV=int64(*_u32(a,uint32(b)+8))
vW=int64(*_u32(a,uint32(c)+12))
vX=int64(*_u32(a,uint32(b)+12))
vY=int64(*_u32(a,uint32(c)+8))
vZ=int64(*_u32(a,uint32(b)+16))
v0=int64(*_u32(a,uint32(c)+4))
v1=int64(*_u32(a,uint32(b)+20))
hL=base.B2i32(uint32(dO)<uint32(hJ))+base.B2i32(uint32(dP)<uint32(dO))+base.B2i32(uint32(dQ)<uint32(dP))+base.B2i32(uint32(dR)<uint32(dQ))+base.B2i32(uint32(hK)<uint32(dR))
dS=hL+base.I32_wrap_i64(int64(uint64(mT)>>(uint(h)%64)))
dT=dS+base.I32_wrap_i64(int64(uint64(mU)>>(uint(h)%64)))
dU=dT+base.I32_wrap_i64(int64(uint64(mV)>>(uint(h)%64)))
dV=dU+base.I32_wrap_i64(int64(uint64(mW)>>(uint(h)%64)))
dW=dV+base.I32_wrap_i64(int64(uint64(mX)>>(uint(h)%64)))
hM=dW+base.I32_wrap_i64(int64(uint64(mY)>>(uint(h)%64)))
v2=int64(*_u32(a,uint32(c)))
v3=int64(*_u32(a,uint32(b)+24))
mZ=base.I64_extend_i32_u(hM)+v2*v3
m0=v0*v1+mZ&l
m1=vY*vZ+m0&l
m2=vW*vX+m1&l
m3=vU*vV+m2&l
m4=vS*vT+m3&l
m5=vQ*vR+m4&l
*_u32(a,uint32(n)+24)=uint32(m5)
v4=int64(*_u32(a,uint32(c)))
v5=int64(*_u32(a,uint32(b)+28))
v6=int64(*_u32(a,uint32(c)+4))
v7=int64(*_u32(a,uint32(b)+24))
v8=int64(*_u32(a,uint32(c)+8))
v9=int64(*_u32(a,uint32(b)+20))
wa=int64(*_u32(a,uint32(c)+12))
wb=int64(*_u32(a,uint32(b)+16))
wc=int64(*_u32(a,uint32(c)+16))
wd=int64(*_u32(a,uint32(b)+12))
we=int64(*_u32(a,uint32(c)+20))
wf=int64(*_u32(a,uint32(b)+8))
wg=int64(*_u32(a,uint32(c)+24))
wh=int64(*_u32(a,uint32(b)+4))
hN=base.B2i32(uint32(dS)<uint32(hL))+base.B2i32(uint32(dT)<uint32(dS))+base.B2i32(uint32(dU)<uint32(dT))+base.B2i32(uint32(dV)<uint32(dU))+base.B2i32(uint32(dW)<uint32(dV))+base.B2i32(uint32(hM)<uint32(dW))
dX=hN+base.I32_wrap_i64(int64(uint64(mZ)>>(uint(h)%64)))
dY=dX+base.I32_wrap_i64(int64(uint64(m0)>>(uint(h)%64)))
dZ=dY+base.I32_wrap_i64(int64(uint64(m1)>>(uint(h)%64)))
d0=dZ+base.I32_wrap_i64(int64(uint64(m2)>>(uint(h)%64)))
d1=d0+base.I32_wrap_i64(int64(uint64(m3)>>(uint(h)%64)))
d2=d1+base.I32_wrap_i64(int64(uint64(m4)>>(uint(h)%64)))
hO=d2+base.I32_wrap_i64(int64(uint64(m5)>>(uint(h)%64)))
wi=int64(*_u32(a,uint32(c)+28))
wj=int64(*_u32(a,uint32(b)))
m6=base.I64_extend_i32_u(hO)+wi*wj
m7=wg*wh+m6&l
m8=we*wf+m7&l
m9=wc*wd+m8&l
na=wa*wb+m9&l
nb=v8*v9+na&l
nc=v6*v7+nb&l
nd=v4*v5+nc&l
*_u32(a,uint32(n)+28)=uint32(nd)
wk=int64(*_u32(a,uint32(c)+28))
wl=int64(*_u32(a,uint32(b)+4))
wm=int64(*_u32(a,uint32(c)+24))
wn=int64(*_u32(a,uint32(b)+8))
wo=int64(*_u32(a,uint32(c)+20))
wp=int64(*_u32(a,uint32(b)+12))
wq=int64(*_u32(a,uint32(c)+16))
wr=int64(*_u32(a,uint32(b)+16))
ws=int64(*_u32(a,uint32(c)+12))
wt=int64(*_u32(a,uint32(b)+20))
wu=int64(*_u32(a,uint32(c)+8))
wv=int64(*_u32(a,uint32(b)+24))
hP=base.B2i32(uint32(dX)<uint32(hN))+base.B2i32(uint32(dY)<uint32(dX))+base.B2i32(uint32(dZ)<uint32(dY))+base.B2i32(uint32(d0)<uint32(dZ))+base.B2i32(uint32(d1)<uint32(d0))+base.B2i32(uint32(d2)<uint32(d1))+base.B2i32(uint32(hO)<uint32(d2))
d3=hP+base.I32_wrap_i64(int64(uint64(m6)>>(uint(h)%64)))
d4=d3+base.I32_wrap_i64(int64(uint64(m7)>>(uint(h)%64)))
d5=d4+base.I32_wrap_i64(int64(uint64(m8)>>(uint(h)%64)))
d6=d5+base.I32_wrap_i64(int64(uint64(m9)>>(uint(h)%64)))
d7=d6+base.I32_wrap_i64(int64(uint64(na)>>(uint(h)%64)))
d8=d7+base.I32_wrap_i64(int64(uint64(nb)>>(uint(h)%64)))
d9=d8+base.I32_wrap_i64(int64(uint64(nc)>>(uint(h)%64)))
hQ=d9+base.I32_wrap_i64(int64(uint64(nd)>>(uint(h)%64)))
ww=int64(*_u32(a,uint32(c)+4))
wx=int64(*_u32(a,uint32(b)+28))
ne=base.I64_extend_i32_u(hQ)+ww*wx
nf=wu*wv+ne&l
ng=ws*wt+nf&l
nh=wq*wr+ng&l
ni=wo*wp+nh&l
nj=wm*wn+ni&l
nk=wk*wl+nj&l
*_u32(a,uint32(n)+32)=uint32(nk)
wy=int64(*_u32(a,uint32(c)+8))
wz=int64(*_u32(a,uint32(b)+28))
wA=int64(*_u32(a,uint32(c)+12))
wB=int64(*_u32(a,uint32(b)+24))
wC=int64(*_u32(a,uint32(c)+16))
wD=int64(*_u32(a,uint32(b)+20))
wE=int64(*_u32(a,uint32(c)+20))
wF=int64(*_u32(a,uint32(b)+16))
wG=int64(*_u32(a,uint32(c)+24))
wH=int64(*_u32(a,uint32(b)+12))
hR=base.B2i32(uint32(d3)<uint32(hP))+base.B2i32(uint32(d4)<uint32(d3))+base.B2i32(uint32(d5)<uint32(d4))+base.B2i32(uint32(d6)<uint32(d5))+base.B2i32(uint32(d7)<uint32(d6))+base.B2i32(uint32(d8)<uint32(d7))+base.B2i32(uint32(d9)<uint32(d8))+base.B2i32(uint32(hQ)<uint32(d9))
ea=hR+base.I32_wrap_i64(int64(uint64(ne)>>(uint(h)%64)))
eb=ea+base.I32_wrap_i64(int64(uint64(nf)>>(uint(h)%64)))
ec=eb+base.I32_wrap_i64(int64(uint64(ng)>>(uint(h)%64)))
ed=ec+base.I32_wrap_i64(int64(uint64(nh)>>(uint(h)%64)))
ee=ed+base.I32_wrap_i64(int64(uint64(ni)>>(uint(h)%64)))
ef=ee+base.I32_wrap_i64(int64(uint64(nj)>>(uint(h)%64)))
hS=ef+base.I32_wrap_i64(int64(uint64(nk)>>(uint(h)%64)))
wI=int64(*_u32(a,uint32(c)+28))
wJ=int64(*_u32(a,uint32(b)+8))
nl=base.I64_extend_i32_u(hS)+wI*wJ
nm=wG*wH+nl&l
nn=wE*wF+nm&l
no=wC*wD+nn&l
np=wA*wB+no&l
nq=wy*wz+np&l
*_u32(a,uint32(n)+36)=uint32(nq)
wK=int64(*_u32(a,uint32(c)+28))
wL=int64(*_u32(a,uint32(b)+12))
wM=int64(*_u32(a,uint32(c)+24))
wN=int64(*_u32(a,uint32(b)+16))
wO=int64(*_u32(a,uint32(c)+20))
wP=int64(*_u32(a,uint32(b)+20))
wQ=int64(*_u32(a,uint32(c)+16))
wR=int64(*_u32(a,uint32(b)+24))
hT=base.B2i32(uint32(ea)<uint32(hR))+base.B2i32(uint32(eb)<uint32(ea))+base.B2i32(uint32(ec)<uint32(eb))+base.B2i32(uint32(ed)<uint32(ec))+base.B2i32(uint32(ee)<uint32(ed))+base.B2i32(uint32(ef)<uint32(ee))+base.B2i32(uint32(hS)<uint32(ef))
eg=hT+base.I32_wrap_i64(int64(uint64(nl)>>(uint(h)%64)))
eh=eg+base.I32_wrap_i64(int64(uint64(nm)>>(uint(h)%64)))
ei=eh+base.I32_wrap_i64(int64(uint64(nn)>>(uint(h)%64)))
ej=ei+base.I32_wrap_i64(int64(uint64(no)>>(uint(h)%64)))
ek=ej+base.I32_wrap_i64(int64(uint64(np)>>(uint(h)%64)))
hU=ek+base.I32_wrap_i64(int64(uint64(nq)>>(uint(h)%64)))
wS=int64(*_u32(a,uint32(c)+12))
wT=int64(*_u32(a,uint32(b)+28))
nr=base.I64_extend_i32_u(hU)+wS*wT
ns=wQ*wR+nr&l
nt=wO*wP+ns&l
nu=wM*wN+nt&l
nv=wK*wL+nu&l
*_u32(a,uint32(n)+40)=uint32(nv)
wU=int64(*_u32(a,uint32(c)+16))
wV=int64(*_u32(a,uint32(b)+28))
wW=int64(*_u32(a,uint32(c)+20))
wX=int64(*_u32(a,uint32(b)+24))
wY=int64(*_u32(a,uint32(c)+24))
wZ=int64(*_u32(a,uint32(b)+20))
hV=base.B2i32(uint32(eg)<uint32(hT))+base.B2i32(uint32(eh)<uint32(eg))+base.B2i32(uint32(ei)<uint32(eh))+base.B2i32(uint32(ej)<uint32(ei))+base.B2i32(uint32(ek)<uint32(ej))+base.B2i32(uint32(hU)<uint32(ek))
el=hV+base.I32_wrap_i64(int64(uint64(nr)>>(uint(h)%64)))
em=el+base.I32_wrap_i64(int64(uint64(ns)>>(uint(h)%64)))
en=em+base.I32_wrap_i64(int64(uint64(nt)>>(uint(h)%64)))
eo=en+base.I32_wrap_i64(int64(uint64(nu)>>(uint(h)%64)))
hW=eo+base.I32_wrap_i64(int64(uint64(nv)>>(uint(h)%64)))
w0=int64(*_u32(a,uint32(c)+28))
w1=int64(*_u32(a,uint32(b)+16))
nw=base.I64_extend_i32_u(hW)+w0*w1
nx=wY*wZ+nw&l
ny=wW*wX+nx&l
nz=wU*wV+ny&l
*_u32(a,uint32(n)+44)=uint32(nz)
w2=int64(*_u32(a,uint32(c)+28))
w3=int64(*_u32(a,uint32(b)+20))
w4=int64(*_u32(a,uint32(c)+24))
w5=int64(*_u32(a,uint32(b)+24))
hX=base.B2i32(uint32(el)<uint32(hV))+base.B2i32(uint32(em)<uint32(el))+base.B2i32(uint32(en)<uint32(em))+base.B2i32(uint32(eo)<uint32(en))+base.B2i32(uint32(hW)<uint32(eo))
ep=hX+base.I32_wrap_i64(int64(uint64(nw)>>(uint(h)%64)))
eq=ep+base.I32_wrap_i64(int64(uint64(nx)>>(uint(h)%64)))
er=eq+base.I32_wrap_i64(int64(uint64(ny)>>(uint(h)%64)))
hY=er+base.I32_wrap_i64(int64(uint64(nz)>>(uint(h)%64)))
w6=int64(*_u32(a,uint32(c)+20))
w7=int64(*_u32(a,uint32(b)+28))
nA=base.I64_extend_i32_u(hY)+w6*w7
nB=w4*w5+nA&l
nC=w2*w3+nB&l
*_u32(a,uint32(n)+48)=uint32(nC)
w8=int64(*_u32(a,uint32(c)+24))
w9=int64(*_u32(a,uint32(b)+28))
hZ=base.B2i32(uint32(ep)<uint32(hX))+base.B2i32(uint32(eq)<uint32(ep))+base.B2i32(uint32(er)<uint32(eq))+base.B2i32(uint32(hY)<uint32(er))
es=hZ+base.I32_wrap_i64(int64(uint64(nA)>>(uint(h)%64)))
et=es+base.I32_wrap_i64(int64(uint64(nB)>>(uint(h)%64)))
h0=et+base.I32_wrap_i64(int64(uint64(nC)>>(uint(h)%64)))
xa=int64(*_u32(a,uint32(c)+28))
xb=int64(*_u32(a,uint32(b)+24))
nD=base.I64_extend_i32_u(h0)+xa*xb
nE=w8*w9+nD&l
*_u32(a,uint32(n)+52)=uint32(nE)
xc=int64(*_u32(a,uint32(c)+28))
xd=int64(*_u32(a,uint32(b)+28))
h1=base.B2i32(uint32(es)<uint32(hZ))+base.B2i32(uint32(et)<uint32(es))+base.B2i32(uint32(h0)<uint32(et))
eu=h1+base.I32_wrap_i64(int64(uint64(nD)>>(uint(h)%64)))
h2=eu+base.I32_wrap_i64(int64(uint64(nE)>>(uint(h)%64)))
nF=xc*xd+base.I64_extend_i32_u(h2)
*_u32(a,uint32(n)+56)=uint32(nF)
*_i32(a,uint32(n)+60)=base.I32_wrap_i64(int64(uint64(nF)>>(uint(h)%64)))+(base.B2i32(uint32(eu)<uint32(h1))+base.B2i32(uint32(h2)<uint32(eu)))
nG=0
h3=0
if l3<=h3{goto I
}
if 4<=uint32(l3){goto J
}
ey=l6
ez=l0
eA=n
eB=l3
nM=nG
K:nN=nM
T=h3
h8=eB
L:xm=int64(*_u32(a,uint32(eA+T)))
xn=int64(*_u32(a,uint32(ez+T)))
nO=xm+(nN+xn)
*_u32(a,uint32(ey+T))=uint32(nO)
fu=int64(uint64(nO)>>32)
aq=T+4
eC=h8-1
if eC!=0{nN=fu
T=aq
h8=eC
goto L
}
if uint32(eB)<4{fv=fu
goto m
}
h9=0
ia=h9
nP=fu
U=h9
M:ar=U+(ey+aq)
as=U+(eA+aq)
xo=int64(*_u32(a,uint32(as)))
at=U+(ez+aq)
xp=int64(*_u32(a,uint32(at)))
nQ=xo+(nP+xp)
*_u32(a,uint32(ar))=uint32(nQ)
au=4
xq=int64(*_u32(a,uint32(as+au)))
xr=int64(*_u32(a,uint32(at+au)))
a1=32
nR=xq+(xr+int64(uint64(nQ)>>(uint(a1)%64)))
*_u32(a,uint32(ar+au))=uint32(nR)
eD=8
xs=int64(*_u32(a,uint32(as+eD)))
xt=int64(*_u32(a,uint32(at+eD)))
nS=xs+(xt+int64(uint64(nR)>>(uint(a1)%64)))
*_u32(a,uint32(ar+eD))=uint32(nS)
eE=12
xu=int64(*_u32(a,uint32(as+eE)))
xv=int64(*_u32(a,uint32(at+eE)))
nT=xu+(xv+int64(uint64(nS)>>(uint(a1)%64)))
*_u32(a,uint32(ar+eE))=uint32(nT)
nU=int64(uint64(nT)>>(uint(a1)%64))
ib=ia+au
if eC!=ib{ia=ib
nP=nU
U=U+16
goto M
}
fv=nU
m:eF=base.I32_wrap_i64(fv)
N:if hc==0{ip=eF
goto n
}
iW=eF
O:aM=l6+l3<<2
oa=0
iX=0
if l3<=iX{goto P
}
if 4<=uint32(l3){goto Q
}
fc=aM
fd=aM
fe=l6
ff=l3
og=oa
R:oh=og
aa=iX
i2=ff
S:xW=int64(*_u32(a,uint32(fe+aa)))
xX=int64(*_u32(a,uint32(fd+aa)))
oi=xW+(oh+xX)
*_u32(a,uint32(fc+aa))=uint32(oi)
fA=int64(uint64(oi)>>32)
aO=aa+4
fg=i2-1
if fg!=0{oh=fA
aa=aO
i2=fg
goto S
}
if uint32(ff)<4{fB=fA
goto o
}
i3=0
i4=i3
oj=fA
ab=i3
T:aP=ab+(fc+aO)
aQ=ab+(fe+aO)
xY=int64(*_u32(a,uint32(aQ)))
aR=ab+(fd+aO)
xZ=int64(*_u32(a,uint32(aR)))
ok=xY+(oj+xZ)
*_u32(a,uint32(aP))=uint32(ok)
aS=4
x0=int64(*_u32(a,uint32(aQ+aS)))
x1=int64(*_u32(a,uint32(aR+aS)))
a5=32
ol=x0+(x1+int64(uint64(ok)>>(uint(a5)%64)))
*_u32(a,uint32(aP+aS))=uint32(ol)
fh=8
x2=int64(*_u32(a,uint32(aQ+fh)))
x3=int64(*_u32(a,uint32(aR+fh)))
om=x2+(x3+int64(uint64(ol)>>(uint(a5)%64)))
*_u32(a,uint32(aP+fh))=uint32(om)
fi=12
x4=int64(*_u32(a,uint32(aQ+fi)))
x5=int64(*_u32(a,uint32(aR+fi)))
on=x4+(x5+int64(uint64(om)>>(uint(a5)%64)))
*_u32(a,uint32(aP+fi))=uint32(on)
oo=int64(uint64(on)>>(uint(a5)%64))
i5=i4+aS
if fg!=i5{i4=i5
oj=oo
ab=ab+16
goto T
}
fB=oo
o:i6=base.I32_wrap_i64(fB)
U:i7=i6+iW
V:i8=2
ac=l0+r<<(uint(i8)%32)
i9=l3<<(uint(i8)%32)
ja=l6+i9
op=0
jb=0
if l3<=jb{goto W
}
if 4<=uint32(l3){goto X
}
fm=ac
fn=ac
fo=ja
fp=l3
ov=op
Y:ow=ov
ae=jb
jg=fp
Z:ye=int64(*_u32(a,uint32(fo+ae)))
yf=int64(*_u32(a,uint32(fn+ae)))
ox=ye+(ow+yf)
*_u32(a,uint32(fm+ae))=uint32(ox)
fD=int64(uint64(ox)>>32)
aU=ae+4
fq=jg-1
if fq!=0{ow=fD
ae=aU
jg=fq
goto Z
}
if uint32(fp)<4{fE=fD
goto p
}
jh=0
ji=jh
oy=fD
af=jh
aa:aV=af+(fm+aU)
aW=af+(fo+aU)
yg=int64(*_u32(a,uint32(aW)))
aX=af+(fn+aU)
yh=int64(*_u32(a,uint32(aX)))
oz=yg+(oy+yh)
*_u32(a,uint32(aV))=uint32(oz)
aY=4
yi=int64(*_u32(a,uint32(aW+aY)))
yj=int64(*_u32(a,uint32(aX+aY)))
a7=32
oA=yi+(yj+int64(uint64(oz)>>(uint(a7)%64)))
*_u32(a,uint32(aV+aY))=uint32(oA)
fr=8
yk=int64(*_u32(a,uint32(aW+fr)))
yl=int64(*_u32(a,uint32(aX+fr)))
oB=yk+(yl+int64(uint64(oA)>>(uint(a7)%64)))
*_u32(a,uint32(aV+fr))=uint32(oB)
fs=12
ym=int64(*_u32(a,uint32(aW+fs)))
yn=int64(*_u32(a,uint32(aX+fs)))
oC=ym+(yn+int64(uint64(oB)>>(uint(a7)%64)))
*_u32(a,uint32(aV+fs))=uint32(oC)
oD=int64(uint64(oC)>>(uint(a7)%64))
jj=ji+aY
if fq!=jj{ji=jj
oy=oD
af=af+16
goto aa
}
fE=oD
p:jk=base.I32_wrap_i64(fE)
ab:jl=jk+i7
if jl==0{goto c
}
jm=i9+ac
jn= *_i32(a,uint32(jm))
jo=jn+jl
*_i32(a,uint32(jm))=jo
if uint32(jn)<=uint32(jo){goto c
}
jp=2
aZ=r<<(uint(jp)%32)+l3<<(uint(jp)%32)+l0+4
ac:oW= *_i32(a,uint32(aZ))
jq=oW+1
*_i32(a,uint32(aZ))=jq
if jq==0{aZ=aZ+4
goto ac
}
c:goto i
x:bV=l3+l4
bW=l3+l5
if bW<=bV{goto ad
}
ag=bV
w=l2
s=bW
bX=l1
ae:if ag<=0{goto af
}
f5=l0+s<<2
oI= *_i32(a,uint32(bX))
oJ=Fn17290(m,l0,w,s,oI)
a=m.M
*_i32(a,uint32(f5))=oJ
if ag==1{goto a
}
x=ag
Q=0
ag:ah=Q+f5
bY=4
bZ=l0+Q
ai=Q+bX
oK= *_i32(a,uint32(ai+bY))
oL=Fn17289(m,bZ+bY,w,s,oK)
a=m.M
*_i32(a,uint32(ah+bY))=oL
if x==2{goto a
}
b0=8
oM= *_i32(a,uint32(ai+b0))
oN=Fn17289(m,bZ+b0,w,s,oM)
a=m.M
*_i32(a,uint32(ah+b0))=oN
if uint32(x)<4{goto a
}
b1=12
oO= *_i32(a,uint32(ai+b1))
oP=Fn17289(m,bZ+b1,w,s,oO)
a=m.M
*_i32(a,uint32(ah+b1))=oP
if x==4{goto a
}
b2=16
f6=Q+b2
oQ= *_i32(a,uint32(ai+b2))
oR=Fn17289(m,f6+l0,w,s,oQ)
a=m.M
*_i32(a,uint32(ah+b2))=oR
if 5<uint32(x){x=x-4
Q=f6
goto ag
}
a:f7=l4+l5
if 0<=f7{goto c
}
f8=0
f9=f8-f7<<2
if f9==f8{goto c
}
ga=2
base.MemoryFill(m,l0+l3<<3+l4<<(uint(ga)%32)+l5<<(uint(ga)%32),int32(0),f9)
goto i
ad:ag=bW
w=l1
s=bV
bX=l2
goto ae
af:oH=Fn17290(m,l0,w,s,0)
a=m.M
goto a
n:aC=l6+l3<<2
eU=0
if l3<=eU{goto ah
}
if 4<=uint32(l3){goto ai
}
aF=aC
aG=l6
aH=aC
Y=l3
aI=eU
aj:if Y&1!=0{goto ak
}
iH=aF
iI=aG
iJ=aH
e4=aI
iK=Y
al:if Y==1{e8=e4
goto q
}
aJ=iH
aK=iI
aL=iJ
e5=e4
iL=iK
am:iM= *_i32(a,uint32(aK))
iN=iM-e5
iO= *_i32(a,uint32(aL))
*_i32(a,uint32(aJ))=iN-iO
e6=4
iP= *_i32(a,uint32(aK+e6))
iQ=base.B2i32(uint32(iN)<uint32(iO))+base.B2i32(uint32(iM)<uint32(e5))
iR=iP-iQ
iS= *_i32(a,uint32(aL+e6))
*_i32(a,uint32(aJ+e6))=iR-iS
iT=base.B2i32(uint32(iR)<uint32(iS))+base.B2i32(uint32(iP)<uint32(iQ))
e7=8
iU=iL-2
if iU!=0{aJ=aJ+e7
aK=aK+e7
aL=aL+e7
e5=iT
iL=iU
goto am
}
e8=iT
q:iV=e8
an:i7=ip-iV
goto V
r:av=0
Fn17378(m,l0,l1,l2,r,av,av,eH)
a=m.M
eI=l0+l3<<2
Fn17378(m,eI,b,c,r,l4,l5,eH)
a=m.M
nV=0
if l3<=av{goto ao
}
if 4<=uint32(l3){goto ap
}
eM=l6
eN=l0
eO=eI
eP=l3
n1=nV
aq:n2=n1
W=av
il=eP
ar:xE=int64(*_u32(a,uint32(eO+W)))
xF=int64(*_u32(a,uint32(eN+W)))
n3=xE+(n2+xF)
*_u32(a,uint32(eM+W))=uint32(n3)
fx=int64(uint64(n3)>>32)
ax=W+4
eQ=il-1
if eQ!=0{n2=fx
W=ax
il=eQ
goto ar
}
if uint32(eP)<4{fy=fx
goto s
}
im=0
in=im
n4=fx
X=im
as:ay=X+(eM+ax)
az=X+(eO+ax)
xG=int64(*_u32(a,uint32(az)))
aA=X+(eN+ax)
xH=int64(*_u32(a,uint32(aA)))
n5=xG+(n4+xH)
*_u32(a,uint32(ay))=uint32(n5)
aB=4
xI=int64(*_u32(a,uint32(az+aB)))
xJ=int64(*_u32(a,uint32(aA+aB)))
a3=32
n6=xI+(xJ+int64(uint64(n5)>>(uint(a3)%64)))
*_u32(a,uint32(ay+aB))=uint32(n6)
eR=8
xK=int64(*_u32(a,uint32(az+eR)))
xL=int64(*_u32(a,uint32(aA+eR)))
n7=xK+(xL+int64(uint64(n6)>>(uint(a3)%64)))
*_u32(a,uint32(ay+eR))=uint32(n7)
eS=12
xM=int64(*_u32(a,uint32(az+eS)))
xN=int64(*_u32(a,uint32(aA+eS)))
n8=xM+(xN+int64(uint64(n7)>>(uint(a3)%64)))
*_u32(a,uint32(ay+eS))=uint32(n8)
n9=int64(uint64(n8)>>(uint(a3)%64))
io=in+aB
if eQ!=io{in=io
n4=n9
X=X+16
goto as
}
fy=n9
s:eT=base.I32_wrap_i64(fy)
at:if ig!=0{iW=eT
goto O
}
ip=eT
goto n
t:eG=l3<<2
if eG!=0{goto au
}
av:eH=l6+l3<<3
ig=R
goto r
l:ic=2
id=0
ie=l6+l3<<3
Fn17378(m,l6+l3<<(uint(ic)%32),l6,l6+r<<(uint(ic)%32),r,id,id,ie)
a=m.M
eH=ie
ig=z
goto r
D:if l3&2147483646!=16{goto t
}
if a8!=0{goto t
}
u=l6+l3<<2
v=0
*_i64(a,uint32(u)+56)=v
*_i64(a,uint32(u)+48)=v
*_i64(a,uint32(u)+40)=v
*_i64(a,uint32(u)+32)=v
*_i64(a,uint32(u)+24)=v
*_i64(a,uint32(u)+16)=v
*_i64(a,uint32(u)+8)=v
*_i64(a,uint32(u))=v
hc=R
goto H
G:Fn17377(m,l6,l1,b,p,t)
a=m.M
Fn17377(m,l6+y,c,l2,q,l5)
a=m.M
z=R
goto b
F:Fn17377(m,l6,l1,b,p,t)
a=m.M
gL=0
Fn17377(m,l6+y,l2,c,q,gL-l5)
a=m.M
z=gL
goto b
E:Fn17377(m,l6,b,l1,p,l4)
a=m.M
Fn17377(m,l6+y,c,l2,q,l5)
a=m.M
z=0
goto b
C:Fn17377(m,l6,b,l1,p,l4)
a=m.M
Fn17377(m,l6+y,l2,c,q,0-l5)
a=m.M
z=R
goto b
j:if t<=0{goto u
}
gf=2
b4=t<<(uint(gf)%32)+p<<(uint(gf)%32)+l1-4
gg=t+1
aw:oT= *_i32(a,uint32(b4))
if oT==0{goto ax
}
al=1
goto d
z:ge=gd+1
if ge!=0{b3=b3-4
gd=ge
goto y
}
goto j
u:aj=0
if p==aj{ak=aj
goto f
}
gi=(p-1)<<2
gj= *_i32(a,uint32(l1+gi))
gk= *_i32(a,uint32(b+gi))
if gj!=gk{goto ay
}
if p<2{ak=aj
goto f
}
gm=p<<2-8
b5=l1+gm
b6=b+gm
gn=p-1
az:gp= *_i32(a,uint32(b5))
gq= *_i32(a,uint32(b6))
if gp==gq{goto aA
}
if uint32(gq)<uint32(gp){goto aB
}
gt= -1
aC:ak=gt
f:al=ak
goto d
ax:gh=gg-1
if 2<=gh{b4=b4-4
gg=gh
goto aw
}
goto u
ay:if uint32(gk)<uint32(gj){goto aD
}
gl= -1
aE:al=gl
goto d
aD:gl=1
goto aE
aA:gr=4
gs=gn-1
if 0<gs{b5=b5-gr
b6=b6-gr
gn=gs
goto az
}
ak=aj
goto f
aB:gt=1
goto aC
k:if l5<=0{goto v
}
gx=2
b8=l5<<(uint(gx)%32)+q<<(uint(gx)%32)+c-4
gy=l5+1
aF:oV= *_i32(a,uint32(b8))
if oV==0{goto aG
}
ao=1
goto e
B:gw=gv+1
if gw!=0{b7=b7-4
gv=gw
goto A
}
goto k
v:am=0
if q==am{an=am
goto g
}
gA=(q-1)<<2
gB= *_i32(a,uint32(c+gA))
gC= *_i32(a,uint32(l2+gA))
if gB!=gC{goto aH
}
if q<2{an=am
goto g
}
gE=q<<2-8
b9=c+gE
ca=l2+gE
gF=q-1
aI:gG= *_i32(a,uint32(b9))
gH= *_i32(a,uint32(ca))
if gG==gH{goto aJ
}
if uint32(gH)<uint32(gG){goto aK
}
gK= -1
aL:an=gK
g:ao=an
goto e
aG:gz=gy-1
if 2<=gz{b8=b8-4
gy=gz
goto aF
}
goto v
aH:if uint32(gC)<uint32(gB){goto aM
}
gD= -1
aN:ao=gD
goto e
aM:gD=1
goto aN
aJ:gI=4
gJ=gF-1
if 0<gJ{b9=b9-gI
ca=ca-gI
gF=gJ
goto aI
}
an=am
goto g
aK:gK=1
goto aL
I:eF=0
goto N
J:A=l6
B=l0
C=n
h4=l3
nH=nG
aO:xe=int64(*_u32(a,uint32(C)))
xf=int64(*_u32(a,uint32(B)))
nI=xe+(nH+xf)
*_u32(a,uint32(A))=uint32(nI)
S=4
xg=int64(*_u32(a,uint32(C+S)))
xh=int64(*_u32(a,uint32(B+S)))
a0=32
nJ=xg+xh+int64(uint64(nI)>>(uint(a0)%64))
*_u32(a,uint32(A+S))=uint32(nJ)
ev=8
xi=int64(*_u32(a,uint32(C+ev)))
xj=int64(*_u32(a,uint32(B+ev)))
nK=xi+xj+int64(uint64(nJ)>>(uint(a0)%64))
*_u32(a,uint32(A+ev))=uint32(nK)
ew=12
xk=int64(*_u32(a,uint32(C+ew)))
xl=int64(*_u32(a,uint32(B+ew)))
nL=xk+xl+int64(uint64(nK)>>(uint(a0)%64))
*_u32(a,uint32(A+ew))=uint32(nL)
ft=int64(uint64(nL)>>(uint(a0)%64))
ex=16
h5=A+ex
h6=C+ex
h7=B+ex
ap=h4-S
if uint32(S)<=uint32(ap){A=h5
B=h7
C=h6
h4=ap
nH=ft
goto aO
}
if ap==0{fv=ft
goto m
}
ey=h5
ez=h7
eA=h6
eB=ap
nM=ft
goto K
au:base.MemoryFill(m,l6+eG,int32(0),eG)
goto av
ao:eT=0
goto at
ap:D=l6
E=l0
F=eI
ih=l3
nW=nV
aP:xw=int64(*_u32(a,uint32(F)))
xx=int64(*_u32(a,uint32(E)))
nX=xw+(nW+xx)
*_u32(a,uint32(D))=uint32(nX)
V=4
xy=int64(*_u32(a,uint32(F+V)))
xz=int64(*_u32(a,uint32(E+V)))
a2=32
nY=xy+xz+int64(uint64(nX)>>(uint(a2)%64))
*_u32(a,uint32(D+V))=uint32(nY)
eJ=8
xA=int64(*_u32(a,uint32(F+eJ)))
xB=int64(*_u32(a,uint32(E+eJ)))
nZ=xA+xB+int64(uint64(nY)>>(uint(a2)%64))
*_u32(a,uint32(D+eJ))=uint32(nZ)
eK=12
xC=int64(*_u32(a,uint32(F+eK)))
xD=int64(*_u32(a,uint32(E+eK)))
n0=xC+xD+int64(uint64(nZ)>>(uint(a2)%64))
*_u32(a,uint32(D+eK))=uint32(n0)
fw=int64(uint64(n0)>>(uint(a2)%64))
eL=16
ii=D+eL
ij=F+eL
ik=E+eL
aw=ih-V
if uint32(V)<=uint32(aw){D=ii
E=ik
F=ij
ih=aw
nW=fw
goto aP
}
if aw==0{fy=fw
goto s
}
eM=ii
eN=ik
eO=ij
eP=aw
n1=fw
goto aq
ah:iV=0
goto an
ai:G=aC
H=l6
I=aC
iq=l3
eV=eU
aQ:ir= *_i32(a,uint32(H))
is=ir-eV
it= *_i32(a,uint32(I))
*_i32(a,uint32(G))=is-it
if uint32(ir)<uint32(eV){goto aR
}
iu=0
aS:aD=4
iv= *_i32(a,uint32(H+aD))
eW=iu-base.B2i32(uint32(is)<uint32(it))+iv
iw= *_i32(a,uint32(I+aD))
*_i32(a,uint32(G+4))=eW-iw
eX=8
ix= *_i32(a,uint32(H+eX))
eY=ix-base.B2i32(uint32(eW)<uint32(iw))-base.B2i32(uint32(iv)<uint32(eW))
iy= *_i32(a,uint32(I+eX))
*_i32(a,uint32(G+eX))=eY-iy
eZ=12
iz= *_i32(a,uint32(H+eZ))
e0=iz-base.B2i32(uint32(eY)<uint32(iy))-base.B2i32(uint32(ix)<uint32(eY))
iA= *_i32(a,uint32(I+eZ))
*_i32(a,uint32(G+eZ))=e0-iA
e1=base.B2i32(uint32(e0)<uint32(iA))+base.B2i32(uint32(iz)<uint32(e0))
e2=16
iB=G+e2
iC=I+e2
iD=H+e2
aE=iq-aD
if uint32(aD)<=uint32(aE){G=iB
H=iD
I=iC
iq=aE
eV=e1
goto aQ
}
if aE==0{e8=e1
goto q
}
aF=iB
aG=iD
aH=iC
Y=aE
aI=e1
goto aj
aR:iu= -1
goto aS
ak:iE= *_i32(a,uint32(aG))
iF=iE-aI
iG= *_i32(a,uint32(aH))
*_i32(a,uint32(aF))=iF-iG
e3=4
iH=aF+e3
iI=aG+e3
iJ=aH+e3
e4=base.B2i32(uint32(iF)<uint32(iG))+base.B2i32(uint32(iE)<uint32(aI))
iK=Y-1
goto al
P:i6=0
goto U
Q:J=aM
K=aM
L=l6
iY=l3
ob=oa
aT:xO=int64(*_u32(a,uint32(L)))
xP=int64(*_u32(a,uint32(K)))
oc=xO+(ob+xP)
*_u32(a,uint32(J))=uint32(oc)
Z=4
xQ=int64(*_u32(a,uint32(L+Z)))
xR=int64(*_u32(a,uint32(K+Z)))
a4=32
od=xQ+xR+int64(uint64(oc)>>(uint(a4)%64))
*_u32(a,uint32(J+Z))=uint32(od)
e9=8
xS=int64(*_u32(a,uint32(L+e9)))
xT=int64(*_u32(a,uint32(K+e9)))
oe=xS+xT+int64(uint64(od)>>(uint(a4)%64))
*_u32(a,uint32(J+e9))=uint32(oe)
fa=12
xU=int64(*_u32(a,uint32(L+fa)))
xV=int64(*_u32(a,uint32(K+fa)))
of=xU+xV+int64(uint64(oe)>>(uint(a4)%64))
*_u32(a,uint32(J+fa))=uint32(of)
fz=int64(uint64(of)>>(uint(a4)%64))
fb=16
iZ=J+fb
i0=L+fb
i1=K+fb
aN=iY-Z
if uint32(Z)<=uint32(aN){J=iZ
K=i1
L=i0
iY=aN
ob=fz
goto aT
}
if aN==0{fB=fz
goto o
}
fc=iZ
fd=i1
fe=i0
ff=aN
og=fz
goto R
W:jk=0
goto ab
X:N=ac
O=ac
P=ja
jc=l3
oq=op
aU:x6=int64(*_u32(a,uint32(P)))
x7=int64(*_u32(a,uint32(O)))
or=x6+(oq+x7)
*_u32(a,uint32(N))=uint32(or)
ad=4
x8=int64(*_u32(a,uint32(P+ad)))
x9=int64(*_u32(a,uint32(O+ad)))
a6=32
os=x8+x9+int64(uint64(or)>>(uint(a6)%64))
*_u32(a,uint32(N+ad))=uint32(os)
fj=8
ya=int64(*_u32(a,uint32(P+fj)))
yb=int64(*_u32(a,uint32(O+fj)))
ot=ya+yb+int64(uint64(os)>>(uint(a6)%64))
*_u32(a,uint32(N+fj))=uint32(ot)
fk=12
yc=int64(*_u32(a,uint32(P+fk)))
yd=int64(*_u32(a,uint32(O+fk)))
ou=yc+yd+int64(uint64(ot)>>(uint(a6)%64))
*_u32(a,uint32(N+fk))=uint32(ou)
fC=int64(uint64(ou)>>(uint(a6)%64))
fl=16
jd=N+fl
je=P+fl
jf=O+fl
aT=jc-ad
if uint32(ad)<=uint32(aT){N=jd
O=jf
P=je
jc=aT
oq=fC
goto aU
}
if aT==0{fE=fC
goto p
}
fm=jd
fn=jf
fo=je
fp=aT
ov=fC
goto Y
}
func Fn18307(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,e,G,H,w,I,x,J,K,L,N,y,z int32
var f,A,g,l,n,b,h,c,i,u,d,B,v,o,p,C int64
var O,j,P,k,Q,q,R,r,S,T,s,aq,U,D,E,V int64
var W,X,Y,Z,aa,ab,ar,ac,ad,t,as,ae,af,at,ag,ah int64
var ai,au,aj,ak,al,av,aw,am,an,ax,ao,ap,ay,az int64
F= *_i32(a,uint32(l1)+12)
e=1
f=base.I64_extend_i32_s(F<<(uint(e)%32))
A=base.I64_extend_i32_s(F)
G= *_i32(a,uint32(l1)+16)
g=base.I64_extend_i32_s(G)
H= *_i32(a,uint32(l1)+8)
l=base.I64_extend_i32_s(H<<(uint(e)%32))
w= *_i32(a,uint32(l1)+20)
n=base.I64_extend_i32_s(w<<(uint(e)%32))
I= *_i32(a,uint32(l1)+4)
b=base.I64_extend_i32_s(I<<(uint(e)%32))
x= *_i32(a,uint32(l1)+24)
h=base.I64_extend_i32_s(x)
J= *_i32(a,uint32(l1))
c=base.I64_extend_i32_s(J<<(uint(e)%32))
K= *_i32(a,uint32(l1)+32)
L=19
i=base.I64_extend_i32_s(K*L)
u=base.I64_extend_i32_s(K)
N= *_i32(a,uint32(l1)+36)
y=38
d=base.I64_extend_i32_s(N*y)
z= *_i32(a,uint32(l1)+28)
B=base.I64_extend_i32_s(z<<(uint(e)%32))
v=base.I64_extend_i32_s(w)
o=base.I64_extend_i32_s(H)
p=base.I64_extend_i32_s(z*y)
C=base.I64_extend_i32_s(z)
O=b*f+o*o+c*g+p*C+i*base.I64_extend_i32_s(x<<(uint(e)%32))+d*n
j=33554432
P=O+j
k=26
Q=b*g+l*A+v*c+i*B+d*h+P>>(uint(k)%64)
q=16777216
R=Q+q
r=25
S=f*A+g*l+n*b+h*c+i*u+d*B+R>>(uint(r)%64)
T=S+j
s=4227858432
aq=S-T&s
*_u32(a,uint32(l0)+24)=uint32(aq)
U=base.I64_extend_i32_s(I)
D=base.I64_extend_i32_s(x*L)
E=base.I64_extend_i32_s(G<<(uint(e)%32))
V=base.I64_extend_i32_s(J)
W=base.I64_extend_i32_s(w*y)*v+V*V+D*E+f*p+i*l+b*d
X=W+j
Y=n*D+c*U+g*p+i*f+d*o+X>>(uint(k)%64)
Z=Y+q
aa=c*o+b*U+D*h+n*p+i*E+d*f+Z>>(uint(r)%64)
ab=aa+j
ar=aa-ab&s
*_u32(a,uint32(l0)+8)=uint32(ar)
ac=l*v+g*f+b*h+c*C+d*u+T>>(uint(k)%64)
ad=ac+q
t=4261412864
as=ac-ad&t
*_u32(a,uint32(l0)+28)=uint32(as)
ae=c*A+b*o+h*p+i*n+d*g+ab>>(uint(k)%64)
af=ae+q
at=ae-af&t
*_u32(a,uint32(l0)+12)=uint32(at)
ag=base.I64_extend_i32_s(N)
ah=h*l+g*g+f*n+b*B+c*u+d*ag+ad>>(uint(r)%64)
ai=ah+j
au=ah-ai&s
*_u32(a,uint32(l0)+32)=uint32(au)
aj= -67108864
ak=O-P&aj+af>>(uint(r)%64)
al=ak+j
av=Q-R&t+int64(uint64(al)>>(uint(k)%64))
*_u32(a,uint32(l0)+20)=uint32(av)
aw=ak-al&s
*_u32(a,uint32(l0)+16)=uint32(aw)
am=f*h+v*E+l*C+b*u+c*ag+ai>>(uint(k)%64)
an=am+q
ax=am-an&t
*_u32(a,uint32(l0)+36)=uint32(ax)
ao=W-X&aj+an>>(uint(r)%64)*19
ap=ao+j
ay=Y-Z&t+int64(uint64(ap)>>(uint(k)%64))
*_u32(a,uint32(l0)+4)=uint32(ay)
az=ao-ap&s
*_u32(a,uint32(l0))=uint32(az)
return
}
func Fn18627(m*base.Module,l0 int32)int32{a:=m.M
var R,d,b,S,j,n,T,o,p,U,V,q,r,W,X,k int32
var Y,Z,e,f,aa,s,t,u,ab,v,ac,w,ad,ae,g,af int32
var x,y,z,ag,A,ah,B,ai,aj,h,ak,C,D,E,al,F int32
var am,G,an,ao,i,ap,H,I,J,aq,K,ar,L,as,at,l int32
var N,au,O,av,P,aw,ax,ay,az,Q,aA,aB,aC,aD,aE,c int32
R=m.G0
d=R-16
m.G0=d
b=Fn18827(m,80,9134002,273)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if b!=0{goto e
}
f:c=0
c:m.G0=d+16
return c
b:return 0
e:j= *_i32(a,uint32(l0)+64)
if j!=0{goto g
}
o=0
h: *_i32(a,uint32(b)+64)=o
*_i32(a,uint32(b)+8)=0
p= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=p
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=U
V= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=V
q= *_i32(a,uint32(l0)+8)
if q!=0{goto i
}
j:X= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(b)+60)=X
k= *_i32(a,uint32(l0)+16)
if k!=0{goto k
}
l:e= *_i32(a,uint32(l0))
if e&2048!=0{goto m
}
if e&49648!=0{goto n
}
if e&1536!=0{goto o
}
if e&12288!=0{goto p
}
if e&6!=0{goto a
}
d:l= *_i32(a,uint32(l0)+68)
if l!=0{goto q
}
O=0
r: *_i32(a,uint32(b)+68)=O
if p!=0{goto a
}
av= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+12)=av
P= *_i32(a,uint32(l0)+64)
if P==0{c=b
goto c
}
aw= *_i32(a,uint32(l0)+4)
ax= *_i32(a,uint32(l0)+8)
ay=Fn18564(m,P,aw,d+12,ax)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay==0{goto a
}
Q= *_i32(a,uint32(d)+12)
aA= *_i32(a,uint32(Q)+24)
*_i32(a,uint32(Q)+24)=aA+1
aB= *_i32(a,uint32(b)+16)
Fn18433(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(d)+12)
*_i32(a,uint32(b)+16)=aD
c=b
goto c
a:Fn18622(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto f
g:n= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=n+1
if base.B2i32(0<n)==0{goto a
}
T= *_i32(a,uint32(l0)+64)
o=T
goto h
i:r=Fn18840(m,q,9134002,286)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(b)+8)=r
if r==0{goto a
}
goto j
k:Y= *_i32(a,uint32(k)+24)
*_i32(a,uint32(k)+24)=Y+1
Z= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=Z
goto l
m:f= *_i32(a,uint32(l0)+20)
if f!=0{goto s
}
t:s= *_i32(a,uint32(l0)+24)
if s==0{goto d
}
t= *_i32(a,uint32(l0)+20)
if t==0{goto a
}
u= *_i32(a,uint32(t)+40)
if u==0{goto u
}
v=m.T0[u].(func(*base.Module,int32)int32)(m,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(b)+24)=v
w=v
v:if w!=0{c=b
goto c
}
ad= *_i32(a,uint32(b)+20)
Fn18395(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(b)+20)=0
goto a
s: *_i32(a,uint32(b)+20)=f
aa= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=aa+1
goto t
u:ab= *_i32(a,uint32(b)+24)
w=ab
goto v
n:g= *_i32(a,uint32(l0)+20)
if g!=0{goto w
}
x:x= *_i32(a,uint32(l0)+24)
if x==0{goto d
}
y= *_i32(a,uint32(l0)+20)
if y==0{goto a
}
z= *_i32(a,uint32(y)+108)
if z==0{goto y
}
A=m.T0[z].(func(*base.Module,int32)int32)(m,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(b)+24)=A
B=A
z:if B!=0{c=b
goto c
}
ai= *_i32(a,uint32(b)+20)
Fn18644(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(b)+20)=0
goto a
w: *_i32(a,uint32(b)+20)=g
af= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=af+1
goto x
y:ag= *_i32(a,uint32(b)+24)
B=ag
goto z
o:h= *_i32(a,uint32(l0)+20)
if h!=0{goto A
}
B:C= *_i32(a,uint32(l0)+24)
if C==0{goto d
}
D= *_i32(a,uint32(l0)+20)
if D==0{goto a
}
E= *_i32(a,uint32(D)+44)
if E==0{goto C
}
F=m.T0[E].(func(*base.Module,int32)int32)(m,C)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(b)+24)=F
G=F
D:if G!=0{c=b
goto c
}
an= *_i32(a,uint32(b)+20)
Fn17952(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i32(a,uint32(b)+20)=0
goto a
A: *_i32(a,uint32(b)+20)=h
ak= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=ak+1
goto B
C:al= *_i32(a,uint32(b)+24)
G=al
goto D
p:i= *_i32(a,uint32(l0)+20)
if i!=0{goto E
}
F:H= *_i32(a,uint32(l0)+24)
if H==0{goto d
}
I= *_i32(a,uint32(l0)+20)
if I==0{goto a
}
J= *_i32(a,uint32(I)+44)
if J==0{goto G
}
K=m.T0[J].(func(*base.Module,int32)int32)(m,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(b)+24)=K
L=K
H:if L!=0{c=b
goto c
}
as= *_i32(a,uint32(b)+20)
Fn18412(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(b)+20)=0
goto a
E: *_i32(a,uint32(b)+20)=i
ap= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=ap+1
goto F
G:aq= *_i32(a,uint32(b)+24)
L=aq
goto H
q:N= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=N+1
if base.B2i32(0<N)==0{goto a
}
au= *_i32(a,uint32(l0)+68)
O=au
goto r
}
func Fn20200(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,ad,b,I,ae,g,d,af,c,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,J,aw,u,h,K,L,N int32
var v,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,O,ba,bb,bc,i,w,x,y int32
var P,Q,bd,be,bf,bg,R,z,A,j,S,T,bh,U,bi,bj int32
var B,bk,bl,bm,C,D,V,bn,bo,bp,k,W,X,Y,E,bq int32
var Z,br,aa int32
var ab,ac,bs,e,l,n,o,p,q,r,s,f,bt,bu,F,G int64
var H,bv,bw int64
t=0
ad=m.G0
b=ad-112
m.G0=b
I=int32(*_u8(a,uint32(l0)+408))
ae=I&251
*_u8(a,uint32(l0)+408)=uint8(ae)
if I&40!=8{goto b
}
aa=t
c:m.G0=b+112
return aa
b:ab=0
*_i64(a,uint32(b)+32)=ab
*_i64(a,uint32(b)+40)=ab
ac=3
*_i64(a,uint32(b)+56)=base.I64_extend_i32_u(l3)<<(uint(ac)%64)
bs=int64(*_u32(a,uint32(l0)+20))
*_i64(a,uint32(b)+48)=bs<<(uint(ac)%64)
g=l0+152
d=l0+92
af=m.G0
c=af-16
m.G0=c
if d&7!=0{goto d
}
bt= *_i64(a,uint32(d)+8)
bu= *_i64(a,uint32(d))
F=bt
G=bu
e:H=1
*_i64(a,uint32(c)+8)=F<<63|int64(uint64(G)>>(uint(H)%64))
*_i64(a,uint32(c))=(0-G&H)&-2233785415175766016^int64(uint64(F)>>(uint(H)%64))
Fn20172(m,g,c)
a=m.M
m.G0=c+16
J= *_i32(a,uint32(l0)+8)
if J!=0{goto f
}
g:u=l3& -16
if u!=0{goto h
}
i:h=l3&15
if h!=0{goto j
}
k:N=b+32
v=16
Fn20205(m,g,N,b+48,v)
a=m.M
ax=int32(*_u8(a,uint32(b)+32))
ay=int32(*_u8(a,uint32(l0)+140))
az=ax^ay
*_u8(a,uint32(b)+32)=uint8(az)
aA=int32(*_u8(a,uint32(b)+33))
aB=int32(*_u8(a,uint32(l0)+141))
aC=aA^aB
*_u8(a,uint32(b)+33)=uint8(aC)
aD=int32(*_u8(a,uint32(b)+34))
aE=int32(*_u8(a,uint32(l0)+142))
aF=aD^aE
*_u8(a,uint32(b)+34)=uint8(aF)
aG=int32(*_u8(a,uint32(b)+35))
aH=int32(*_u8(a,uint32(l0)+143))
aI=aG^aH
*_u8(a,uint32(b)+35)=uint8(aI)
aJ=int32(*_u8(a,uint32(b)+36))
aK=int32(*_u8(a,uint32(l0)+144))
aL=aJ^aK
*_u8(a,uint32(b)+36)=uint8(aL)
aM=int32(*_u8(a,uint32(b)+37))
aN=int32(*_u8(a,uint32(l0)+145))
aO=aM^aN
*_u8(a,uint32(b)+37)=uint8(aO)
aP=int32(*_u8(a,uint32(b)+38))
aQ=int32(*_u8(a,uint32(l0)+146))
aR=aP^aQ
*_u8(a,uint32(b)+38)=uint8(aR)
aS=int32(*_u8(a,uint32(b)+39))
aT=int32(*_u8(a,uint32(l0)+147))
aU=aS^aT
*_u8(a,uint32(b)+39)=uint8(aU)
aV=int32(*_u8(a,uint32(b)+40))
aW=int32(*_u8(a,uint32(l0)+148))
aX=aV^aW
*_u8(a,uint32(b)+40)=uint8(aX)
aY=int32(*_u8(a,uint32(b)+41))
aZ=int32(*_u8(a,uint32(l0)+149))
a0=aY^aZ
*_u8(a,uint32(b)+41)=uint8(a0)
a1=int32(*_u8(a,uint32(b)+42))
a2=int32(*_u8(a,uint32(l0)+150))
a3=a1^a2
*_u8(a,uint32(b)+42)=uint8(a3)
a4=int32(*_u8(a,uint32(b)+43))
a5=int32(*_u8(a,uint32(l0)+151))
a6=a4^a5
*_u8(a,uint32(b)+43)=uint8(a6)
a7=int32(*_u8(a,uint32(b)+47))
a8=a7&127
*_u8(a,uint32(b)+47)=uint8(a8)
*_i32(a,uint32(b)+12)=v
a9= *_i32(a,uint32(l0))
O=Fn18036(m,a9,l0+108,b+12,N,v)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bv= *_i64(a,uint32(l0)+115)
*_i64(a,uint32(b)+71)=bv
bw= *_i64(a,uint32(l0)+108)
*_i64(a,uint32(b)+64)=bw
bb=int32(*_u8(a,uint32(l0)+123))
bc=bb|128
*_u8(a,uint32(b)+79)=uint8(bc)
if l3!=0{goto l
}
E=base.B2i32(O==0)
m:bq=int32(*_u8(a,uint32(l0)+408))
if E!=0{goto n
}
Z=12
o:br=bq&243|Z
*_u8(a,uint32(l0)+408)=uint8(br)
aa=E^1
goto c
d:ag=int32(*_u8(a,uint32(d)+15))
*_u8(a,uint32(c))=uint8(ag)
ah=int32(*_u8(a,uint32(d)+14))
*_u8(a,uint32(c)+1)=uint8(ah)
ai=int32(*_u8(a,uint32(d)+13))
*_u8(a,uint32(c)+2)=uint8(ai)
aj=int32(*_u8(a,uint32(d)+12))
*_u8(a,uint32(c)+3)=uint8(aj)
ak=int32(*_u8(a,uint32(d)+11))
*_u8(a,uint32(c)+4)=uint8(ak)
al=int32(*_u8(a,uint32(d)+10))
*_u8(a,uint32(c)+5)=uint8(al)
am=int32(*_u8(a,uint32(d)+9))
*_u8(a,uint32(c)+6)=uint8(am)
an=int32(*_u8(a,uint32(d)+8))
*_u8(a,uint32(c)+7)=uint8(an)
ao=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(c)+8)=uint8(ao)
ap=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(c)+9)=uint8(ap)
aq=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(c)+10)=uint8(aq)
ar=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(c)+11)=uint8(ar)
as=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(c)+12)=uint8(as)
at=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(c)+13)=uint8(at)
au=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(c)+14)=uint8(au)
av=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c)+15)=uint8(av)
e= *_i64(a,uint32(c))
l=56
n=65280
o=40
p=16711680
q=24
r=4278190080
s=8
f= *_i64(a,uint32(c)+8)
F=e<<(uint(l)%64)|e&n<<(uint(o)%64)|(e&p<<(uint(q)%64)|e&r<<(uint(s)%64))|(int64(uint64(e)>>(uint(s)%64))&r|int64(uint64(e)>>(uint(q)%64))&p|(int64(uint64(e)>>(uint(o)%64))&n|int64(uint64(e)>>(uint(l)%64))))
G=f<<(uint(l)%64)|f&n<<(uint(o)%64)|(f&p<<(uint(q)%64)|f&r<<(uint(s)%64))|(int64(uint64(f)>>(uint(s)%64))&r|int64(uint64(f)>>(uint(q)%64))&p|(int64(uint64(f)>>(uint(o)%64))&n|int64(uint64(f)>>(uint(l)%64))))
goto e
f:aw= *_i32(a,uint32(l0)+20)
Fn20205(m,g,b+32,J,(aw+15)&-16)
a=m.M
goto g
h:Fn20205(m,g,b+32,l1,u)
a=m.M
goto i
j:K=16-h
if K!=0{goto p
}
q:if h!=0{goto r
}
s:L=16
Fn20205(m,g,b+32,b+L,L)
a=m.M
goto k
p:base.MemoryFill(m,b+16|h,int32(0),K)
goto q
r:base.MemoryCopy(m,b+16,l1+u,h)
goto s
a:return 0
l:i=l3
w=t
x=l1
y=l2
P=t
t:Q=16
*_i32(a,uint32(b)+92)=Q
bd= *_i32(a,uint32(l0))
be=Fn18036(m,bd,b+96,b+92,b- -64,Q)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=bg+1
if 2<=uint32(i){goto u
}
D=0
v:V=D+w
bn=int32(*_u8(a,uint32(b+96+D)))
bo=int32(*_u8(a,uint32(l1+V)))
bp=bn^bo
*_u8(a,uint32(l2+V))=uint8(bp)
w:k=16
W=P|base.B2i32(be==0)
X=w+k
if uint32(X)<uint32(l3){i=i-k
w=X
x=x+k
y=y+k
P=W
goto t
}
Y=0
E=base.B2i32(O==Y)|base.B2i32(W!=Y)
goto m
u:R=1
if uint32(i)<=uint32(R){goto x
}
z=i
y:if 16<=uint32(z){goto z
}
A=z
A:j=0
B:S=j+y
T=b+96+j
bh=int32(*_u8(a,uint32(T)))
U=j+x
bi=int32(*_u8(a,uint32(U)))
bj=bh^bi
*_u8(a,uint32(S))=uint8(bj)
B=1
bk=int32(*_u8(a,uint32(T+B)))
bl=int32(*_u8(a,uint32(U+B)))
bm=bk^bl
*_u8(a,uint32(S+B))=uint8(bm)
C=j+2
if A&30!=C{j=C
goto B
}
if A&1==0{goto w
}
D=C
goto v
x:z=R
goto y
z:A=16
goto A
n:Z=8
goto o
}
func Fn22927(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,b,p,g,q,e,h,r,i,j,k,s,t,y,z,A int32
var B,C,D,E,F,c,G,H,I,J,K,u,f,l,v,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var d,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,n,o,ax,w int32
_,_,_,_=W,Y,ao,aq
x=m.G0
b=x-304
m.G0=b
if l2==0{goto c
}
p= *_i32(a,uint32(l1)+20)
if p<=0{goto c
}
g= *_i32(a,uint32(l1)+16)
q=p-1
e=q
h=g+q<<4
n:r= *_i32(a,uint32(h))
if r==0{goto f
}
i=r
j=l2
o:k=int32(*_u8(a,uint32(i)))
s=int32(*_u8(a,uint32(j)))
if k==s{goto p
}
J=int32(*_u8(a,uint32(k)+uint32(_consts[49])))
K=int32(*_u8(a,uint32(s)+uint32(_consts[49])))
if J!=K{goto f
}
q:u=1
i=i+u
j=j+u
goto o
g:m.G0=b+304
return w
e:ax= *_i32(a,uint32(o+n<<4)+4)
w=ax
goto g
h:w=0
goto g
c: *_i32(a,uint32(b))=l2
Fn22926(m,l0,1,8617368,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto h
r:if 0<=e{n=e
o=g
goto e
}
goto c
s:d= *_i32(a,uint32(b)+24)
if d==0{goto d
}
if l0==0{goto i
}
ad= *_i32(a,uint32(l0)+356)
if uint32(ad)<=uint32(d){goto j
}
ae= *_i32(a,uint32(l0)+348)
if uint32(ae)<=uint32(d){goto t
}
ag= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(ag){goto j
}
ah= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=ah
*_i32(a,uint32(l0)+336)=d
d:Fn22932(m,b+20)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1)+16)
n=1
o=av
goto e
b:Fn22932(m,b+20)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto h
k:S= *(*int32)(unsafe.Add(a,_consts[50]))
if S!=0{goto u
}
v:aa= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[aa].(func(*base.Module,int32))(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
l:Q= *_i32(a,uint32(l0)+528)
if Q==0{goto k
}
Fn22852(m,l0,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
w:O= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(O){goto l
}
P= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=P
*_i32(a,uint32(l0)+336)=c
goto b
f:if e!=0{goto m
}
f=0
x:l=int32(*_u8(a,uint32(f)+uint32(_consts[52])))
v=int32(*_u8(a,uint32(l2+f)))
if l==v{goto y
}
L=int32(*_u8(a,uint32(l)+uint32(_consts[49])))
N=int32(*_u8(a,uint32(v)+uint32(_consts[49])))
if L!=N{goto m
}
z:f=f+1
goto x
p:if k!=0{goto q
}
if e!=1{goto r
}
t=0
base.MemoryFill(m,b+24,t,int32(132))
base.MemoryFill(m,b+228,t,int32(76))
*_i32(a,uint32(b)+20)=l1
y= *_i32(a,uint32(l1)+268)
*_i32(a,uint32(b)+188)=y
*_i32(a,uint32(l1)+268)=b+20
z=int32(*_u8(a,uint32(l1)+87))
if z!=0{goto A
}
B:B=Fn22931(m,b+20)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto s
}
D= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=D
E= *_i32(a,uint32(b)+32)
Fn22926(m,l0,E,8635152,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c= *_i32(a,uint32(b)+24)
if c==0{goto b
}
if l0==0{goto k
}
G= *_i32(a,uint32(l0)+356)
if uint32(G)<=uint32(c){goto l
}
H= *_i32(a,uint32(l0)+348)
if uint32(c)<uint32(H){goto w
}
I= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=I
*_i32(a,uint32(l0)+344)=c
goto b
A:Fn22913(m,b+20,8402340,0)
a=m.M
A=m.ExcPending
if A==0{goto B
}
a:return 0
m:if 0<e{e=e-1
h=h-16
goto n
}
goto c
y:if l!=0{goto z
}
n=0
o=g
goto e
u:T= *(*int32)(unsafe.Add(a,_consts[53]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=28166848
X= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=X-U
Y=28166884
Z= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=Z-1
goto v
i:ak= *(*int32)(unsafe.Add(a,_consts[50]))
if ak!=0{goto C
}
D:as= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[as].(func(*base.Module,int32))(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
j:ai= *_i32(a,uint32(l0)+528)
if ai==0{goto i
}
Fn22852(m,l0,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto d
t:af= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=af
*_i32(a,uint32(l0)+344)=d
goto d
C:al= *(*int32)(unsafe.Add(a,_consts[53]))
am=m.T0[al].(func(*base.Module,int32)int32)(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=28166848
ap= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=ap-am
aq=28166884
ar= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=ar-1
goto D
}
func Fn23105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,I,q,J,K,r,L,N,O,i,P,Q,R,S,T,l int32
var U,V,W,n,X,Y,Z,s,aa,ab,ac,j,ad,ae,af,ag int32
var ah,o,ai,aj,ak,p,al,am,t,an,k,ao,u,ap,f,b int32
var aq,ar,g,as,at,au,av,v,aw,w,ax,x,y,h,ay,z int32
var d int32
var A,B,C,D,E,F,G,H,c int64
_,_=V,aj
if l1!=0{goto j
}
Y= *(*int32)(unsafe.Add(a,_consts[50]))
if Y!=0{goto k
}
am= *(*int32)(unsafe.Add(a,_consts[56]))
t=m.T0[am].(func(*base.Module,int32)int32)(m,84)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if t==0{goto c
}
k=t
h:base.MemoryFill(m,k,int32(0),int32(84))
b=k
i:aq=int32(*_u8(a,uint32(b)+76))
if aq!=0{d=b
goto b
}
c=0
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
ar=1
*_u8(a,uint32(b)+77)=uint8(ar)
d=b
b:return d
c:g=0
as=int32(*_u8(a,uint32(l0)+87))
if as!=0{d=g
goto b
}
at=int32(*_u8(a,uint32(l0)+88))
if at!=0{d=g
goto b
}
au=1
*_u8(a,uint32(l0)+87)=uint8(au)
av= *_i32(a,uint32(l0)+200)
if 0<av{goto l
}
m:v=0
*_u16(a,uint32(l0)+308)=uint16(v)
aw= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=aw+1
w= *_i32(a,uint32(l0)+268)
if w==v{d=g
goto b
}
Fn22913(m,w,8402340,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
x= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(x)+12)=7
y= *_i32(a,uint32(x)+168)
if y==0{d=g
goto b
}
h=y
n: *_i32(a,uint32(h)+12)=7
ay= *_i32(a,uint32(h)+40)
*_i32(a,uint32(h)+40)=ay+1
z= *_i32(a,uint32(h)+168)
if z!=0{h=z
goto n
}
d=g
goto b
d: *_i32(a,uint32(e)+56)=15587
*_i32(a,uint32(e)+52)=0
goto c
e:base.MemoryFill(m,f,int32(0),int32(84))
*_i32(a,uint32(e)+56)=15587
*_i32(a,uint32(e)+52)=f
b=f
goto i
o:ao= *(*int32)(unsafe.Add(a,_consts[56]))
u=m.T0[ao].(func(*base.Module,int32)int32)(m,84)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if u==0{goto d
}
f=u
goto e
j:e= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+4)=I
q= *_i32(a,uint32(e)+52)
if q!=0{b=q
goto i
}
J= *(*int32)(unsafe.Add(a,_consts[50]))
if J==0{goto o
}
K= *(*int32)(unsafe.Add(a,_consts[57]))
r=m.T0[K].(func(*base.Module,int32)int32)(m,84)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(N)<=83{goto p
}
q:A= *(*int64)(unsafe.Add(a,_consts[59]))
if A<=0{goto f
}
B=base.I64_extend_i32_s(r)
C=int64(*(*uint32)(unsafe.Add(a,_consts[54])))
if A-B<=C{goto r
}
*(*int32)(unsafe.Add(a,_consts[60]))=0
f:O= *(*int32)(unsafe.Add(a,_consts[56]))
i=m.T0[O].(func(*base.Module,int32)int32)(m,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if i==0{goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[53]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[54]))
l=R+T
*(*int32)(unsafe.Add(a,_consts[54]))=l
U= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(U)<uint32(l){goto s
}
t:V=28166884
W= *(*int32)(unsafe.Add(a,_consts[55]))
n=W+1
*(*int32)(unsafe.Add(a,_consts[55]))=n
X= *(*int32)(unsafe.Add(a,_consts[62]))
if uint32(n)<=uint32(X){f=i
goto e
}
*(*int32)(unsafe.Add(a,_consts[62]))=n
f=i
goto e
a:return 0
p: *(*int32)(unsafe.Add(a,_consts[58]))=84
goto q
r: *(*int32)(unsafe.Add(a,_consts[60]))=1
D= *(*int64)(unsafe.Add(a,_consts[63]))
if D==0{goto f
}
if C<D-B{goto f
}
goto d
s: *(*int32)(unsafe.Add(a,_consts[61]))=l
goto t
k:Z= *(*int32)(unsafe.Add(a,_consts[57]))
s=m.T0[Z].(func(*base.Module,int32)int32)(m,84)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(ab)<=83{goto u
}
v:E= *(*int64)(unsafe.Add(a,_consts[59]))
if E<=0{goto g
}
F=base.I64_extend_i32_s(s)
G=int64(*(*uint32)(unsafe.Add(a,_consts[54])))
if E-F<=G{goto w
}
*(*int32)(unsafe.Add(a,_consts[60]))=0
g:ac= *(*int32)(unsafe.Add(a,_consts[56]))
j=m.T0[ac].(func(*base.Module,int32)int32)(m,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if j==0{goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[53]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[54]))
o=af+ah
*(*int32)(unsafe.Add(a,_consts[54]))=o
ai= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(ai)<uint32(o){goto x
}
y:aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[55]))
p=ak+1
*(*int32)(unsafe.Add(a,_consts[55]))=p
al= *(*int32)(unsafe.Add(a,_consts[62]))
if uint32(p)<=uint32(al){k=j
goto h
}
*(*int32)(unsafe.Add(a,_consts[62]))=p
k=j
goto h
u: *(*int32)(unsafe.Add(a,_consts[58]))=84
goto v
w: *(*int32)(unsafe.Add(a,_consts[60]))=1
H= *(*int64)(unsafe.Add(a,_consts[63]))
if H==0{goto g
}
if H-F<=G{goto c
}
goto g
x: *(*int32)(unsafe.Add(a,_consts[61]))=o
goto y
l: *_i32(a,uint32(l0)+296)=1
goto m
}
func Fn23363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,G,H,b,c,I,J,K,i,L,N,O,P,Q,R,S int32
var T,U,V,j,W,X,Y,Z,aa,ab,ac,ad,ae,af,p,ag int32
var ah,q,k,l,d,r,s,ai,aj,ak,al,n,t,am,u,v int32
var o,an,ao,ap,w,aq,ar,g,x,as,e,y,at,au,av,aw int32
var z,ax,A,ay,B,az,C,aA,aB,aC,aD,aE,f,aF,D,E int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,h int32
_,_,_,_,_,_,_=J,Q,S,aa,ac,aL,aN
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
b=H-80
m.G0=b
c= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+4)
J=Fn22907(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=0
i= *_i32(a,uint32(l0)+16)
if i!=0{goto h
}
i: *_i32(a,uint32(l0)+16)=0
j= *_i32(a,uint32(l0)+20)
if j!=0{goto j
}
k:p=0
*_i32(a,uint32(l0)+20)=p
if p<l3{goto l
}
m:o=0
*_u16(a,uint32(b)+76)=uint16(o)
*_i32(a,uint32(b)+72)=o
*_i32(a,uint32(b)+64)=o
*_i64(a,uint32(b)+56)=0
an= *_i32(a,uint32(c)+12)
ao= *_i32(a,uint32(an)+124)
*_i32(a,uint32(b)+68)=ao
Fn22863(m,b+56,9609324,7)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
w= *_i32(a,uint32(l0)+20)
if w!=0{goto n
}
o:ar= *_i32(a,uint32(c)+16)
g= *_i32(a,uint32(ar))
if g!=0{goto p
}
av= *_i32(a,uint32(b)+72)
aw= *_i32(a,uint32(b)+64)
if uint32(av)<uint32(aw){goto b
}
z=0
q:Fn22863(m,b+56,g,z)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:A= *_i32(a,uint32(l0)+16)
if A!=0{goto r
}
s:B= *_i32(a,uint32(b)+60)
if B==0{goto c
}
az= *_i32(a,uint32(b)+72)
C=0
*_u8(a,uint32(B+az))=uint8(C)
aA= *_i32(a,uint32(b)+68)
if aA==C{goto c
}
aB=int32(*_u8(a,uint32(b)+77))
if aB&4!=0{goto c
}
aC=Fn22875(m,b+56)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=aC
t:if f==0{goto u
}
aF= *_i32(a,uint32(c)+12)
D=0
E=Fn22900(m,aF,f,-1,128,D,l0+4,D)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[50]))
if aH!=0{goto v
}
w:aP= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[aP].(func(*base.Module,int32))(m,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if E!=0{goto x
}
aW=Fn23364(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h=aW
d:m.G0=b+80
return h
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:L= *(*int32)(unsafe.Add(a,_consts[50]))
if L!=0{goto y
}
z:U= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[U].(func(*base.Module,int32))(m,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
y:N= *(*int32)(unsafe.Add(a,_consts[53]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=T-1
goto z
j:W= *(*int32)(unsafe.Add(a,_consts[50]))
if W!=0{goto A
}
B:ae= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[ae].(func(*base.Module,int32))(m,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto k
A:X= *(*int32)(unsafe.Add(a,_consts[53]))
Y=m.T0[X].(func(*base.Module,int32)int32)(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=28166848
ab= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=ab-Y
ac=28166884
ad= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=ad-1
goto B
l:ag= *_i32(a,uint32(c)+16)
ah=int32(*_u8(a,uint32(ag)+5))
q=l3
k=l4
l=base.B2i32(ah&32==0)<<2+l0+16
C:d= *_i32(a,uint32(k))
if d==0{goto e
}
r=int32(*_u16(a,uint32(d)+16))
s=514
if r&s!=s{goto f
}
ai=int32(*_u8(a,uint32(d)+18))
if ai!=1{goto f
}
aj= *_i32(a,uint32(d)+8)
n=aj
D:if n==0{goto e
}
*_i32(a,uint32(b)+48)=n
t=Fn22877(m,8635152,b+48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l))=t
if t==0{h=7
goto d
}
e:u=4
v=q-1
if v!=0{q=v
k=k+u
l=l+u
goto C
}
goto m
f:if r&1!=0{goto e
}
ak=Fn22866(m,d,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
n=ak
goto D
n: *_i32(a,uint32(b)+32)=w
Fn22868(m,b+56,9480513,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto o
p:x= *_i32(a,uint32(b)+72)
as=Fn37997(m,g)
a=m.M
e=as&1073741823
y=x+e
at= *_i32(a,uint32(b)+64)
if uint32(at)<=uint32(y){z=e
goto q
}
if e==0{goto b
}
*_i32(a,uint32(b)+72)=y
if e==0{goto b
}
au= *_i32(a,uint32(b)+60)
base.MemoryCopy(m,au+x,g,e)
goto b
r: *_i32(a,uint32(b)+16)=A
Fn22868(m,b+56,9236197,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto s
c:aE= *_i32(a,uint32(b)+60)
f=aE
goto t
u:h=7
goto d
v:aI= *(*int32)(unsafe.Add(a,_consts[53]))
aJ=m.T0[aI].(func(*base.Module,int32)int32)(m,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=28166848
aM= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=aM-aJ
aN=28166884
aO= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=aO-1
goto w
x:aR= *_i32(a,uint32(c)+12)
aS=Fn22924(m,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b))=aS
aU=Fn22877(m,8635152,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(c)+8)=aU
h=E
goto d
}
func Fn23381(m*base.Module,l0 int32)int32{a:=m.M
var Z,b0,g,b1,Q,aa,i,j,t,au,H,b,av,aw,ax,ay int32
var b2,az,aA,b3,b4,aB,aC,b5,b6,b7,b8,aD,aE,b9,aF,ca int32
var aG,cb,aH,cc,aI,cd,ce,cf,cg,y,z,ch,aJ,aK,k,ci int32
var aL,cj,aM,aN,R,c,ck,cl,S,l,u,aO,I,d,aP,aQ int32
var aR,aS,cm,aT,aU,cn,co,aV,aW,cp,cq,cr,cs,aX,aY,ct int32
var aZ,cu,a0,cv,a1,cw,a2,cx,cy,cz,cA,A,B,cB,a3,a4 int32
var h,a5,T,a6,cC,ab,C,v,cD,cE,cF,cG,cH,cI,cJ,ac int32
var cK,cL,cM,U,ad,ae,af,a7,a8,J,a9,K,cN,ag,ah,ba int32
var cO,cP,cQ,bb,ai,V,aj,ak,bc,al,r,n,w,bd,L,e int32
var be,bf,bg,bh,cR,bi,bj,cS,cT,bk,bl,cU,cV,cW,cX,bm int32
var bn,cY,bo,cZ,bp,c0,bq,c1,br,c2,c3,c4,c5,D,E,c6 int32
var bs,bt,o,c7,bu,c8,bv,c9,s,p,x,bw,N,f,bx,by int32
var bz,bA,da,bB,bC,db,dc,bD,bE,dd,de,df,dg,bF,bG,dh int32
var bH,di,bI,dj,bJ,dk,bK,dl,dm,dn,do,F,G,dp,bL,bM int32
var q,dq,dr,bN,bO,O,am,P,an,bP,ds,ao,ap,W,aq,dt int32
var ar,bQ,du,dv,dw,X,Y,as,dx,bR,bS,bT,dy,bU,dz,bV int32
var bW,bX,at,dA,dB,bY,bZ,dC,dD,dE int64
Z=0
b0=m.G0
g=b0-16
m.G0=g
b1=int32(*_u8(a,uint32(l0)+21))
if b1!=0{goto q
}
ak=l0+168
bc=int32(*_u8(a,uint32(l0)+20))
if bc==12{goto r
}
c9= *_i32(a,uint32(l0)+8)
s=c9
s:p=g+12
x= *_i32(a,uint32(ak)+4)
if uint32(x)<=uint32(s){goto t
}
N= *_i32(a,uint32(ak))
f=N+s
bx=int32(*_u8(a,uint32(f)))
by=int32(uint32(bx)>>4)
if uint32(bx)<=191{F=by
G=1
goto e
}
switch by-12{case 0:goto u
case 1:goto v
case 2:goto w
default:}
bF=s+8
if uint32(x)<=uint32(bF){goto x
}
dh=int32(*_u8(a,uint32(f+1)))
if dh!=0{goto y
}
di=int32(*_u8(a,uint32(f+2)))
if di!=0{goto z
}
dj=int32(*_u8(a,uint32(f+3)))
if dj!=0{goto A
}
dk=int32(*_u8(a,uint32(f+4)))
if dk!=0{goto B
}
dl=int32(*_u8(a,uint32(bF+N)))
dm=int32(*_u8(a,uint32(f+6)))
dn=int32(*_u8(a,uint32(f+5)))
do=int32(*_u8(a,uint32(f+7)))
F=dl|(dm<<16|dn<<24|do<<8)
G=9
e:bZ=base.I64_extend_i32_u(G)+(base.I64_extend_i32_u(F)+base.I64_extend_i32_u(s))
if uint64(base.I64_extend_i32_u(x))<uint64(bZ){goto C
}
D:bL=F
bM=G
E: *_i32(a,uint32(p))=bL
q=bM
a:dq= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+8)=q+s+dq
bR=bc
bS=Z
F:if bR&255!=11{goto l
}
bT= *_i32(a,uint32(l0)+24)
if bT==0{goto l
}
dy= *_i32(a,uint32(l0)+32)
bU=dy+bT*24-8
dE= *_i64(a,uint32(bU))
*_i64(a,uint32(bU))=dE+1
l:dz= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dz+1
bV=bS
G:m.G0=g+16
return bV
j:dx=int32(*_u8(a,uint32(l0)+20))
bR=dx
bS=as
goto F
f: *_u8(a,uint32(l0)+20)=uint8(Y)
as=X
goto j
m:an= *_i32(a,uint32(l0)+32)
bP=an+O*24
ds= *_i32(a,uint32(bP-16))
if uint32(ds)<=uint32(am){goto H
}
if uint32(a5)<4294967294{as=P
goto j
}
bQ=O
I:du= *_i32(a,uint32(S))
dv= *_i32(a,uint32(an+bQ*24-20))
dw=int32(*_u8(a,uint32(du+dv)))
X=P
Y=dw&15
goto f
J:dr= *_i32(a,uint32(g)+8)
bN=dr+(c+h)
*_i32(a,uint32(l0)+8)=bN
bO= *_i32(a,uint32(l0)+24)
if bO==0{as=Z
goto j
}
O=bO
am=bN
P=Z
goto m
K:bV=7
goto G
q:Q=int32(*_u8(a,uint32(l0)+20))
if Q==12{goto L
}
aN= *_i32(a,uint32(l0)+8)
R=aN
c=aN
M:ck= *_i32(a,uint32(l0)+168)
cl=int32(*_u8(a,uint32(c+ck)))
S=l0+168
l=g+8
u= *_i32(a,uint32(S)+4)
if uint32(u)<=uint32(c){goto N
}
I= *_i32(a,uint32(S))
d=I+c
aP=int32(*_u8(a,uint32(d)))
aQ=int32(uint32(aP)>>4)
if uint32(aP)<=191{A=aQ
B=1
goto g
}
switch aQ-12{case 0:goto O
case 1:goto P
case 2:goto Q
default:}
aX=c+8
if uint32(u)<=uint32(aX){goto R
}
ct=int32(*_u8(a,uint32(d+1)))
if ct!=0{goto S
}
cu=int32(*_u8(a,uint32(d+2)))
if cu!=0{goto T
}
cv=int32(*_u8(a,uint32(d+3)))
if cv!=0{goto U
}
cw=int32(*_u8(a,uint32(d+4)))
if cw!=0{goto V
}
cx=int32(*_u8(a,uint32(aX+I)))
cy=int32(*_u8(a,uint32(d+6)))
cz=int32(*_u8(a,uint32(d+5)))
cA=int32(*_u8(a,uint32(d+7)))
A=cx|(cy<<16|cz<<24|cA<<8)
B=9
g:bX=base.I64_extend_i32_u(B)+(base.I64_extend_i32_u(A)+base.I64_extend_i32_u(c))
if uint64(base.I64_extend_i32_u(u))<uint64(bX){goto W
}
X:a3=A
a4=B
Y: *_i32(a,uint32(l))=a3
h=a4
b:a5=cl&15-13
if uint32(a5)<4294967294{goto J
}
T= *_i32(a,uint32(l0)+24)
a6= *_i32(a,uint32(l0)+28)
if uint32(T)<uint32(a6){goto Z
}
ab=a6<<1+3
at=base.I64_extend_i32_u(ab)*24
C= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(l0)+32)
if v==0{goto aa
}
cF= *_i32(a,uint32(C)+356)
if uint32(cF)<=uint32(v){goto k
}
cG= *_i32(a,uint32(C)+348)
if uint32(cG)<=uint32(v){goto ab
}
cH= *_i32(a,uint32(C)+352)
if uint32(v)<uint32(cH){goto k
}
dA=int64(*_u16(a,uint32(C)+310))
if uint64(at)<=uint64(dA){U=v
ad=R
ae=T
af=Q
goto n
}
k:cI=Fn22873(m,C,v,at)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto o
}
ac=cI
ac:if ac==0{goto K
}
cK=int32(*_u8(a,uint32(l0)+20))
cL= *_i32(a,uint32(l0)+8)
cM= *_i32(a,uint32(l0)+24)
U=ac
ad=cL
ae=cM
af=cK
n: *_i32(a,uint32(l0)+32)=U
*_i32(a,uint32(l0)+28)=ab
a7=U
a8=ad
J=ae
a9=af
ad:K=a7+J*24
*_i32(a,uint32(K)+4)=c
*_i32(a,uint32(K))=a8
*_i64(a,uint32(K)+16)= -1
cN= *_i32(a,uint32(g)+8)
dB= *_i64(a,uint32(l0)+56)
*_u32(a,uint32(K)+12)=uint32(dB)
ag=c+h
*_i32(a,uint32(K)+8)=cN+ag
ah=0
if J==ah{ai=J
V=ah
goto p
}
ba=0
if a9==ba{ai=J
V=ba
goto p
}
Fn23382(m,l0)
a=m.M
cO=m.ExcPending
if cO!=0{goto o
}
cP= *_i32(a,uint32(l0)+24)
cQ=int32(*_u8(a,uint32(l0)+65))
if cQ!=0{goto ae
}
bb=0
af:ai=cP
V=bb
p: *_i32(a,uint32(l0)+8)=ag
aj=ai+1
*_i32(a,uint32(l0)+24)=aj
if aj==0{X=V
Y=ah
goto f
}
O=aj
am=ag
P=V
goto m
L:aa=l0+168
i= *_i32(a,uint32(l0)+8)
j=g+12
t= *_i32(a,uint32(aa)+4)
if uint32(t)<=uint32(i){goto ag
}
H= *_i32(a,uint32(aa))
b=H+i
av=int32(*_u8(a,uint32(b)))
aw=int32(uint32(av)>>4)
if uint32(av)<=191{y=aw
z=1
goto h
}
switch aw-12{case 0:goto ah
case 1:goto ai
case 2:goto aj
default:}
aD=i+8
if uint32(t)<=uint32(aD){goto ak
}
b9=int32(*_u8(a,uint32(b+1)))
if b9!=0{goto al
}
ca=int32(*_u8(a,uint32(b+2)))
if ca!=0{goto am
}
cb=int32(*_u8(a,uint32(b+3)))
if cb!=0{goto an
}
cc=int32(*_u8(a,uint32(b+4)))
if cc!=0{goto ao
}
cd=int32(*_u8(a,uint32(aD+H)))
ce=int32(*_u8(a,uint32(b+6)))
cf=int32(*_u8(a,uint32(b+5)))
cg=int32(*_u8(a,uint32(b+7)))
y=cd|(ce<<16|cf<<24|cg<<8)
z=9
h:bW=base.I64_extend_i32_u(z)+(base.I64_extend_i32_u(y)+base.I64_extend_i32_u(i))
if uint64(base.I64_extend_i32_u(t))<uint64(bW){goto ap
}
aq:aJ=y
aK=z
ar: *_i32(a,uint32(j))=aJ
k=aK
c:ci= *_i32(a,uint32(g)+12)
aL=k+i+ci
cj= *_i32(a,uint32(l0)+172)
if uint32(aL)<uint32(cj){goto as
}
aM=i
at:R=i
c=aM
goto M
ag:au=0
*_i32(a,uint32(j))=au
k=au
goto c
aj:aB=i+4
if uint32(t)<=uint32(aB){goto au
}
b5=int32(*_u8(a,uint32(aB+H)))
b6=int32(*_u8(a,uint32(b+2)))
b7=int32(*_u8(a,uint32(b+1)))
b8=int32(*_u8(a,uint32(b+3)))
y=b5|(b6<<16|b7<<24|b8<<8)
z=5
goto h
ai:az=i+2
if uint32(t)<=uint32(az){goto av
}
b3=int32(*_u8(a,uint32(az+H)))
b4=int32(*_u8(a,uint32(b+1)))
y=b3|b4<<8
z=3
goto h
ah:ax=i+1
if!(uint32(t)<=uint32(ax)){b2=int32(*_u8(a,uint32(ax+H)))
y=b2
z=2
goto h
}
ay=0
*_i32(a,uint32(j))=ay
k=ay
goto c
av:aA=0
*_i32(a,uint32(j))=aA
k=aA
goto c
au:aC=0
*_i32(a,uint32(j))=aC
k=aC
goto c
ak:aE=0
*_i32(a,uint32(j))=aE
k=aE
goto c
al:aF=0
*_i32(a,uint32(j))=aF
k=aF
goto c
am:aG=0
*_i32(a,uint32(j))=aG
k=aG
goto c
an:aH=0
*_i32(a,uint32(j))=aH
k=aH
goto c
ao:aI=0
*_i32(a,uint32(j))=aI
k=aI
goto c
ap:ch= *_i32(a,uint32(aa)+40)
if uint64(base.I64_extend_i32_u(t-ch))<uint64(bW){aJ=0
aK=0
goto ar
}
goto aq
as:aM=aL
goto at
N:aO=0
*_i32(a,uint32(l))=aO
h=aO
goto b
Q:aV=c+4
if uint32(u)<=uint32(aV){goto aw
}
cp=int32(*_u8(a,uint32(aV+I)))
cq=int32(*_u8(a,uint32(d+2)))
cr=int32(*_u8(a,uint32(d+1)))
cs=int32(*_u8(a,uint32(d+3)))
A=cp|(cq<<16|cr<<24|cs<<8)
B=5
goto g
P:aT=c+2
if uint32(u)<=uint32(aT){goto ax
}
cn=int32(*_u8(a,uint32(aT+I)))
co=int32(*_u8(a,uint32(d+1)))
A=cn|co<<8
B=3
goto g
O:aR=c+1
if!(uint32(u)<=uint32(aR)){cm=int32(*_u8(a,uint32(aR+I)))
A=cm
B=2
goto g
}
aS=0
*_i32(a,uint32(l))=aS
h=aS
goto b
ax:aU=0
*_i32(a,uint32(l))=aU
h=aU
goto b
aw:aW=0
*_i32(a,uint32(l))=aW
h=aW
goto b
R:aY=0
*_i32(a,uint32(l))=aY
h=aY
goto b
S:aZ=0
*_i32(a,uint32(l))=aZ
h=aZ
goto b
T:a0=0
*_i32(a,uint32(l))=a0
h=a0
goto b
U:a1=0
*_i32(a,uint32(l))=a1
h=a1
goto b
V:a2=0
*_i32(a,uint32(l))=a2
h=a2
goto b
W:cB= *_i32(a,uint32(S)+40)
if uint64(base.I64_extend_i32_u(u-cB))<uint64(bX){a3=0
a4=0
goto Y
}
goto X
Z:cC= *_i32(a,uint32(l0)+32)
a7=cC
a8=R
J=T
a9=Q
goto ad
aa:cD=Fn22872(m,C,at)
a=m.M
cE=m.ExcPending
if cE==0{ac=cD
goto ac
}
o:return 0
ab:if 6<=uint32(ab){goto k
}
U=v
ad=R
ae=T
af=Q
goto n
ae:bb=7
goto af
r:al=l0+168
r= *_i32(a,uint32(l0)+8)
n=g+12
w= *_i32(a,uint32(al)+4)
if uint32(w)<=uint32(r){goto ay
}
L= *_i32(a,uint32(al))
e=L+r
be=int32(*_u8(a,uint32(e)))
bf=int32(uint32(be)>>4)
if uint32(be)<=191{D=bf
E=1
goto i
}
switch bf-12{case 0:goto az
case 1:goto aA
case 2:goto aB
default:}
bm=r+8
if uint32(w)<=uint32(bm){goto aC
}
cY=int32(*_u8(a,uint32(e+1)))
if cY!=0{goto aD
}
cZ=int32(*_u8(a,uint32(e+2)))
if cZ!=0{goto aE
}
c0=int32(*_u8(a,uint32(e+3)))
if c0!=0{goto aF
}
c1=int32(*_u8(a,uint32(e+4)))
if c1!=0{goto aG
}
c2=int32(*_u8(a,uint32(bm+L)))
c3=int32(*_u8(a,uint32(e+6)))
c4=int32(*_u8(a,uint32(e+5)))
c5=int32(*_u8(a,uint32(e+7)))
D=c2|(c3<<16|c4<<24|c5<<8)
E=9
i:bY=base.I64_extend_i32_u(E)+(base.I64_extend_i32_u(D)+base.I64_extend_i32_u(r))
if uint64(base.I64_extend_i32_u(w))<uint64(bY){goto aH
}
aI:bs=D
bt=E
aJ: *_i32(a,uint32(n))=bs
o=bt
d:c7= *_i32(a,uint32(g)+12)
bu=o+r+c7
c8= *_i32(a,uint32(l0)+172)
if uint32(bu)<uint32(c8){goto aK
}
bv=r
aL:s=bv
goto s
ay:bd=0
*_i32(a,uint32(n))=bd
o=bd
goto d
aB:bk=r+4
if uint32(w)<=uint32(bk){goto aM
}
cU=int32(*_u8(a,uint32(bk+L)))
cV=int32(*_u8(a,uint32(e+2)))
cW=int32(*_u8(a,uint32(e+1)))
cX=int32(*_u8(a,uint32(e+3)))
D=cU|(cV<<16|cW<<24|cX<<8)
E=5
goto i
aA:bi=r+2
if uint32(w)<=uint32(bi){goto aN
}
cS=int32(*_u8(a,uint32(bi+L)))
cT=int32(*_u8(a,uint32(e+1)))
D=cS|cT<<8
E=3
goto i
az:bg=r+1
if!(uint32(w)<=uint32(bg)){cR=int32(*_u8(a,uint32(bg+L)))
D=cR
E=2
goto i
}
bh=0
*_i32(a,uint32(n))=bh
o=bh
goto d
aN:bj=0
*_i32(a,uint32(n))=bj
o=bj
goto d
aM:bl=0
*_i32(a,uint32(n))=bl
o=bl
goto d
aC:bn=0
*_i32(a,uint32(n))=bn
o=bn
goto d
aD:bo=0
*_i32(a,uint32(n))=bo
o=bo
goto d
aE:bp=0
*_i32(a,uint32(n))=bp
o=bp
goto d
aF:bq=0
*_i32(a,uint32(n))=bq
o=bq
goto d
aG:br=0
*_i32(a,uint32(n))=br
o=br
goto d
aH:c6= *_i32(a,uint32(al)+40)
if uint64(base.I64_extend_i32_u(w-c6))<uint64(bY){bs=0
bt=0
goto aJ
}
goto aI
aK:bv=bu
goto aL
t:bw=0
*_i32(a,uint32(p))=bw
q=bw
goto a
w:bD=s+4
if uint32(x)<=uint32(bD){goto aO
}
dd=int32(*_u8(a,uint32(bD+N)))
de=int32(*_u8(a,uint32(f+2)))
df=int32(*_u8(a,uint32(f+1)))
dg=int32(*_u8(a,uint32(f+3)))
F=dd|(de<<16|df<<24|dg<<8)
G=5
goto e
v:bB=s+2
if uint32(x)<=uint32(bB){goto aP
}
db=int32(*_u8(a,uint32(bB+N)))
dc=int32(*_u8(a,uint32(f+1)))
F=db|dc<<8
G=3
goto e
u:bz=s+1
if!(uint32(x)<=uint32(bz)){da=int32(*_u8(a,uint32(bz+N)))
F=da
G=2
goto e
}
bA=0
*_i32(a,uint32(p))=bA
q=bA
goto a
aP:bC=0
*_i32(a,uint32(p))=bC
q=bC
goto a
aO:bE=0
*_i32(a,uint32(p))=bE
q=bE
goto a
x:bG=0
*_i32(a,uint32(p))=bG
q=bG
goto a
y:bH=0
*_i32(a,uint32(p))=bH
q=bH
goto a
z:bI=0
*_i32(a,uint32(p))=bI
q=bI
goto a
A:bJ=0
*_i32(a,uint32(p))=bJ
q=bJ
goto a
B:bK=0
*_i32(a,uint32(p))=bK
q=bK
goto a
C:dp= *_i32(a,uint32(ak)+40)
if uint64(base.I64_extend_i32_u(x-dp))<uint64(bZ){bL=0
bM=0
goto E
}
goto D
H:ao=O-1
*_i32(a,uint32(l0)+24)=ao
dC=int64(*_u32(a,uint32(bP-12)))
*_i64(a,uint32(l0)+56)=dC
ap=0
if ao==ap{X=P
Y=ap
goto f
}
W=O*24+an-40
aq=ao
aQ:dt= *_i32(a,uint32(W))
if uint32(am)<uint32(dt){goto aR
}
ar=aq-1
*_i32(a,uint32(l0)+24)=ar
dD=int64(*_u32(a,uint32(W+4)))
*_i64(a,uint32(l0)+56)=dD
if ar!=0{W=W-24
aq=ar
goto aQ
}
X=P
Y=ap
goto f
aR:bQ=aq
goto I
}
func Fn23471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var r,A,b,g,B,C,D,E,F,G,H,I,s,J,K,L int32
var N,O,o,t,P,j,f,Q,u,p,R,k,l,n,v,w int32
var S,x,y,z,T,c,U,i,V,d,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,h,an,ao,ap,q int32
var aq,ar,as,at,au,av,aw int32
var e int64
_,_=ah,aj
r=0
A=m.G0
b=A-176
m.G0=b
*_i32(a,uint32(b)+76)=r
*_i32(a,uint32(b)+72)=r
g=Fn23633(m,l0,l1,b+76,b+72,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if g==0{goto g
}
e=0
*_i64(a,uint32(b)+104)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+96)=e
*_i64(a,uint32(b)+148)=e
*_i64(a,uint32(b)+156)=e
*_i64(a,uint32(b)+164)=e
*_i32(a,uint32(b)+172)=0
*_i64(a,uint32(b)+128)=e
*_i64(a,uint32(b)+120)=e
*_i64(a,uint32(b)+112)=e
*_i64(a,uint32(b)+88)=e
*_i32(a,uint32(b)+104)= -1
*_i32(a,uint32(b)+80)=1
*_i32(a,uint32(b)+96)=g
E= *_i32(a,uint32(g))
*_i32(a,uint32(b)+88)=E
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G)+28)
I= *_i32(a,uint32(g)+60)
*_i32(a,uint32(b)+140)=l0
if H==I{goto h
}
s=327684
i: *_i32(a,uint32(b)+164)=s
*_i32(a,uint32(b)+144)=b+80
J=Fn23490(m,b+140,l6)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l6!=0{goto j
}
k:if J!=0{goto c
}
if l3==0{goto l
}
o=0
t= *_i32(a,uint32(l3))
if t==o{c=o
goto d
}
P= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l3)+4)
f=Fn22872(m,P,base.I64_extend_i32_u(j)+1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if f==0{c=o
goto d
}
if j!=0{goto m
}
n:u=0
*_u8(a,uint32(j+f))=uint8(u)
p=int32(*_u8(a,uint32(f)))
R=int32(*_i8(a,uint32(p)+uint32(_consts[64])))
if R<u{goto o
}
p:c=f
d:U= *_i32(a,uint32(g))
*_i32(a,uint32(b- -64))=c
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+52)=1
i= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+60)=U
Fn23496(m,l0,9541726,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{h=i
goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto e
}
W= *_i32(a,uint32(d)+356)
if uint32(W)<=uint32(c){goto f
}
X= *_i32(a,uint32(d)+348)
if uint32(X)<=uint32(c){goto q
}
Z= *_i32(a,uint32(d)+352)
if uint32(c)<uint32(Z){goto f
}
aa= *_i32(a,uint32(d)+336)
*_i32(a,uint32(c))=aa
*_i32(a,uint32(d)+336)=c
h=i
b:an= *_i32(a,uint32(g))
*_i32(a,uint32(b+32))=l4
*_i32(a,uint32(b)+28)=l5
*_i32(a,uint32(b)+24)=an
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=19
Fn23496(m,l0,9289812,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l2))
aq= *_i32(a,uint32(l0)+208)
ar=Fn23635(m,ap,q,aq-q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(g))
*_i32(a,uint32(b)+12)=at
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=h
Fn23496(m,l0,8906753,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+76)
Fn23630(m,l0,av,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:m.G0=b+176
return
a:return
g:if l6==0{goto c
}
C= *_i32(a,uint32(l0))
Fn22853(m,C,l6)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
h:s=65540
goto i
j:L= *_i32(a,uint32(l0))
Fn22853(m,L,l6)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
l:O= *_i32(a,uint32(b)+72)
h=O
goto b
m:base.MemoryCopy(m,f,t,j)
goto n
o:if p==91{goto r
}
k=p
s:l=f
n=1
t:v=int32(*_u8(a,uint32(n+f)))
if k==v{goto u
}
x=v
y=n
v: *_u8(a,uint32(l))=uint8(x)
z=1
l=l+z
n=y+z
goto t
r:k=93
goto s
w:T=0
*_u8(a,uint32(l))=uint8(T)
goto p
u:w=n+1
S=int32(*_u8(a,uint32(f+w)))
if k!=S{goto w
}
x=k
y=w
goto v
e:ad= *(*int32)(unsafe.Add(a,_consts[50]))
if ad!=0{goto x
}
y:al= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[al].(func(*base.Module,int32))(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=i
goto b
f:ab= *_i32(a,uint32(d)+528)
if ab==0{goto e
}
Fn22852(m,d,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=i
goto b
q:Y= *_i32(a,uint32(d)+344)
*_i32(a,uint32(c))=Y
*_i32(a,uint32(d)+344)=c
h=i
goto b
x:ae= *(*int32)(unsafe.Add(a,_consts[53]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=28166848
ai= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=ai-af
aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=ak-1
goto y
}
func Fn23563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aa,j,h,u,ab,ac,i,ad,ae,af,n,ag,ah,k,o,d int32
var f,p,v,e,w,g,x,q,y,b,z,c,A,B,C,D int32
var E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T,ai int32
var U,V,r,W,X,l int32
var Y,Z,s,t,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int64
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int64
var aL,aM,aN int64
aa=m.G0
j=aa-16
m.G0=j
h= *_i32(a,uint32(l1))
u=h+l2
ab= *_i32(a,uint32(l1)+4)
if uint32(ab)<uint32(u){goto d
}
d=l1
f=h
e:if l3<f{goto f
}
U=f
g: *_i32(a,uint32(d))=U+l2
V=l2*48
if V!=0{goto h
}
i:if l2<=0{l=d
goto a
}
r=l3*48+d+24
W=l3
j: *_i32(a,uint32(r))= -1
X=W+1
if X<l2+l3{r=r+48
W=X
goto j
}
l=d
a:m.G0=j+16
return l
d:if 200<=u{goto k
}
Y=200
Z=base.I64_extend_i32_s(l2)+base.I64_extend_i32_s(h)<<1
if Y<=Z{goto l
}
s=Z
m:t=s*48|8
i= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(i)+356)
if uint32(ad)<=uint32(l1){goto b
}
ae= *_i32(a,uint32(i)+348)
if uint32(ae)<=uint32(l1){goto n
}
af= *_i32(a,uint32(i)+352)
if uint32(l1)<uint32(af){goto b
}
aj=int64(*_u16(a,uint32(i)+310))
if uint64(t)<=uint64(aj){k=l1
o=h
goto c
}
b:n=Fn22873(m,i,l1,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto o
}
if n==0{goto p
}
ah= *_i32(a,uint32(n))
k=n
o=ah
c: *_u32(a,uint32(k)+4)=uint32(s)
d=k
f=o
goto e
k: *_i32(a,uint32(j))=200
Fn22913(m,l0,9104585,j)
a=m.M
ac=m.ExcPending
if ac==0{l=0
goto a
}
o:return 0
l:s=Y
goto m
n:if 129<=uint64(t){goto b
}
k=l1
o=h
goto c
p:l=0
goto a
f:p=(f-l3)&3
if p!=0{goto q
}
q=f
r:if uint32(l3-f)<=4294967292{goto s
}
t:ai= *_i32(a,uint32(d))
U=ai
goto g
q:v=48
e=f*v+d-40
w=p
u:g=e+l2*v
ak= *_i64(a,uint32(e)+40)
*_i64(a,uint32(g)+40)=ak
al= *_i64(a,uint32(e)+32)
*_i64(a,uint32(g)+32)=al
am= *_i64(a,uint32(e)+24)
*_i64(a,uint32(g)+24)=am
an= *_i64(a,uint32(e)+16)
*_i64(a,uint32(g)+16)=an
ao= *_i64(a,uint32(e)+8)
*_i64(a,uint32(g)+8)=ao
ap= *_i64(a,uint32(e))
*_i64(a,uint32(g))=ap
x=w-1
if x!=0{e=e-48
w=x
goto u
}
q=f-p
goto r
s:y=48
b=q*y+d-184
z=q
v:c=b+l2*y
A=184
aq= *_i64(a,uint32(b+A))
*_i64(a,uint32(c+A))=aq
B=176
ar= *_i64(a,uint32(b+B))
*_i64(a,uint32(c+B))=ar
C=168
as= *_i64(a,uint32(b+C))
*_i64(a,uint32(c+C))=as
D=160
at= *_i64(a,uint32(b+D))
*_i64(a,uint32(c+D))=at
E=152
au= *_i64(a,uint32(b+E))
*_i64(a,uint32(c+E))=au
F=144
av= *_i64(a,uint32(b+F))
*_i64(a,uint32(c+F))=av
G=96
aw= *_i64(a,uint32(b+G))
*_i64(a,uint32(c+G))=aw
H=104
ax= *_i64(a,uint32(b+H))
*_i64(a,uint32(c+H))=ax
I=112
ay= *_i64(a,uint32(b+I))
*_i64(a,uint32(c+I))=ay
J=120
az= *_i64(a,uint32(b+J))
*_i64(a,uint32(c+J))=az
K=128
aA= *_i64(a,uint32(b+K))
*_i64(a,uint32(c+K))=aA
L=136
aB= *_i64(a,uint32(b+L))
*_i64(a,uint32(c+L))=aB
N=88
aC= *_i64(a,uint32(b+N))
*_i64(a,uint32(c+N))=aC
O=80
aD= *_i64(a,uint32(b+O))
*_i64(a,uint32(c+O))=aD
P=72
aE= *_i64(a,uint32(b+P))
*_i64(a,uint32(c+P))=aE
Q= -64
aF= *_i64(a,uint32(b-Q))
*_i64(a,uint32(c-Q))=aF
R=56
aG= *_i64(a,uint32(b+R))
*_i64(a,uint32(c+R))=aG
S=48
aH= *_i64(a,uint32(b+S))
*_i64(a,uint32(c+S))=aH
aI= *_i64(a,uint32(b))
*_i64(a,uint32(c))=aI
aJ= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=aJ
aK= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=aK
aL= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=aL
aM= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+32)=aM
aN= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+40)=aN
T=z-4
if l3<T{b=b-192
z=T
goto v
}
goto t
h:base.MemoryFill(m,d+l3*48+8,int32(0),V)
goto i
}
func Fn23620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,u,U,v,w,V,k,x,l,W,X,Y,Z,y,f,aa int32
var z,b,A,ab,B,C,ac,D,E,F,c,ad,n,G,h,e int32
var o,H,ae,p,af,I,i,q,ag,J,K,ah,ai,j,aj,ak int32
var al,am,an,ao,ap,aq,L,ar,N,r,O,as,P,at,Q,au int32
var R,av,aw,S,ax,T,s,ay,az,aA,aB,g,t,aC,aD int32
_=az
d= *_i32(a,uint32(l0)+8)
if l5==0{f=l6
goto e
}
u= *_i32(a,uint32(l1)+36)
if u!=0{goto i
}
*_i32(a,uint32(l5))=0
f=l6
e:if l4!=0{goto j
}
k:z=52
l:b=int32(*_u16(a,uint32(z+l1)))
if b==1{goto m
}
D= *_i32(a,uint32(l0)+32)
if b<=D{goto n
}
F= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=F+b
c=F+1
c:if f==0{goto f
}
if l7!=c{goto f
}
ad= *_i32(a,uint32(f)+36)
if ad==0{n=f
goto o
}
f:n=0
o:if b!=0{goto p
}
q:if l3==0{goto g
}
s= *_i32(a,uint32(d)+108)
ay= *_i32(a,uint32(d)+112)
if ay<=s{goto r
}
*_i32(a,uint32(d)+108)=s+1
aB= *_i32(a,uint32(d)+104)
g=aB+s*20
*_i32(a,uint32(g)+16)=0
*_i32(a,uint32(g)+12)=l3
*_i32(a,uint32(g)+8)=b
*_i32(a,uint32(g)+4)=c
*_i32(a,uint32(g))=99
g:if b==1{goto s
}
aD= *_i32(a,uint32(l0)+32)
if b<=aD{goto d
}
*_i32(a,uint32(l0)+36)=c
*_i32(a,uint32(l0)+32)=b
d:return c
i:U= *_i32(a,uint32(l0)+64)
v=1
w=U-v
*_i32(a,uint32(l0)+64)=w
*_i32(a,uint32(l5))=w
*_i32(a,uint32(l0)+56)=l2+v
V= *_i32(a,uint32(l5))
k= *_i32(a,uint32(l0))
x=0
l=Fn23499(m,k,u,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u8(a,uint32(k)+87))
if X==0{goto t
}
u:if l!=0{goto v
}
w:y=0
*_i32(a,uint32(l0)+56)=y
f=y
goto e
a:return 0
t:Fn23555(m,l0,l,V,16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto u
v:Fn22853(m,k,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto w
j:aa=int32(*_u8(a,uint32(l1)+55))
if aa&8!=0{z=50
goto l
}
goto k
m:A=int32(*_u8(a,uint32(l0)+19))
if A!=0{C=A-1
*_u8(a,uint32(l0)+19)=uint8(C)
ac= *_i32(a,uint32(l0+C&255<<2)+136)
c=ac
goto c
}
ab= *_i32(a,uint32(l0)+48)
B=ab+1
*_i32(a,uint32(l0)+48)=B
c=B
goto c
n: *_i32(a,uint32(l0)+32)=D-b
E= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=E+b
c=E
goto c
p:G=1
h=c
e=0
o=8
x:H= *_i32(a,uint32(l1)+4)
if n==0{goto y
}
p=int32(*_u16(a,uint32(e+H)))
af= *_i32(a,uint32(n)+4)
I=int32(*_u16(a,uint32(af+e)))
if I==65534{i=p
goto h
}
if I==p&65535{goto b
}
i=p
h:if i&65535==65534{goto z
}
am= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(l1)+12)
Fn23579(m,am,an,l2,base.I32_extend16_s(i),h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
A:ap= *_i32(a,uint32(l1)+4)
aq=int32(*_i16(a,uint32(ap+e)))
if aq<0{goto b
}
L= *_i32(a,uint32(d)+108)
if L<=0{goto b
}
ar= *_i32(a,uint32(d)+104)
N=20
r=ar+L*N
O=r-N
as=int32(*_u8(a,uint32(O)))
if as!=89{goto b
}
P= *_i32(a,uint32(d))
at=int32(*_u8(a,uint32(P)+87))
if at!=0{goto b
}
Q=r-19
au=int32(*_i8(a,uint32(Q)))
R=r-4
av= *_i32(a,uint32(R))
Fn23059(m,P,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
S=0
*_i32(a,uint32(R))=S
*_u8(a,uint32(Q))=uint8(S)
ax=189
*_u8(a,uint32(O))=uint8(ax)
b:T=e+2
if b<<(uint(G)%32)!=T{h=h+1
e=T
o=o+16
goto x
}
goto q
y:ae=int32(*_u16(a,uint32(e+H)))
i=ae
goto h
z: *_i32(a,uint32(l0)+56)=l2+G
q= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(l1)+40)
J= *_i32(a,uint32(ag+o))
if J!=0{goto B
}
j=0
C:aj=int32(*_u8(a,uint32(q)+87))
if aj==0{goto D
}
E:if j!=0{goto F
}
G: *_i32(a,uint32(l0)+56)=0
goto A
B:K=0
ah=Fn23499(m,q,J,K,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=ah
goto C
D:Fn23480(m,l0,j,h)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto E
F:Fn22853(m,q,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto G
r:az=Fn23055(m,d,99,c,b,l3)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
s:if c==0{goto d
}
t=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(t){goto d
}
aC=t+1
*_u8(a,uint32(l0)+19)=uint8(aC)
*_i32(a,uint32(l0+t<<2)+136)=c
return c
}
func Fn24420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,S,f,T,s,t,u,g,U,V,c,v,W,w,X,Y int32
var Z,aa,x,y,z,ab,A,ac,i,ad,ae,af,B,ag,ah,ai int32
var aj,ak,j,C,D,E,F,b,al,G,am,an,ao,h,H,d int32
var o,ap,aq,I,ar,as,at,au,p,av,aw,ax,ay,az,J,aA int32
var k,aB,aC,aD,aE,l,K,L,aF,N,aG,aH,aI,aJ,aK,e int32
var O,n,q,P,aL,Q,aM,aN,R,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0 int64
r=0
S=m.G0
f=S-32
m.G0=f
*_u8(a,uint32(f)+31)=uint8(r)
T= *_i32(a,uint32(l1)+4)
if T==r{goto p
}
s= *_i32(a,uint32(l1)+20)
if s!=0{u=s
goto j
}
t= *_i32(a,uint32(l1)+44)
if t!=0{u=t
goto j
}
c=l1
k:if l3!=0{goto l
}
v= *_i32(a,uint32(l2)+444)
if v==0{goto l
}
if c==0{goto b
}
W=int32(*_u8(a,uint32(c)+1075))
if W&64==0{goto b
}
w= *_i32(a,uint32(c)+2064)
if w!=0{goto q
}
Z= *(*int32)(unsafe.Add(a,_consts[65]))
if Z<=0{goto b
}
r:aY= *_i64(a,uint32(l2))
*_i32(a,uint32(f)+8)=v
*_i64(a,uint32(f))=aY
Fn24494(m,c,8556336,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=f+32
return
p:c=l1
goto k
j:g= *_i32(a,uint32(u)+144)
if l1!=g{goto s
}
t:c=g
goto k
s:aT= *_i64(a,uint32(l1)+432)
*_i64(a,uint32(g)+432)=aT
aU= *_i64(a,uint32(l1)+440)
*_i64(a,uint32(g)+440)=aU
aV= *_i64(a,uint32(l1)+1000)
*_i64(a,uint32(g)+1000)=aV
aW= *_i64(a,uint32(l1)+952)
*_i64(a,uint32(g)+952)=aW
aX= *_i64(a,uint32(l1)+976)
*_i64(a,uint32(g)+976)=aX
U= *_i32(a,uint32(g)+1076)
V= *_i32(a,uint32(l1)+1076)
*_i32(a,uint32(g)+1076)=U&-3|V&2
goto t
l:x= *_i32(a,uint32(l2)+440)
y=(l3|x)&1
if y!=0{goto u
}
z=0
v: *_i32(a,uint32(l2)+440)=z|x&-524289
if y!=0{goto w
}
A=f+31
ac=m.G0
i=ac-16
m.G0=i
Fn24753(m,c,l2,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn24409(m,c,l2,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{goto d
}
af=int32(*_u8(a,uint32(c)+1075))
if af&64==0{goto d
}
B= *_i32(a,uint32(c)+2064)
if B!=0{goto x
}
ai= *(*int32)(unsafe.Add(a,_consts[65]))
if ai<=0{goto d
}
y:aj=int32(*_u8(a,uint32(A)))
*_i32(a,uint32(i))=aj
Fn24494(m,c,9093335,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:j= *_i32(a,uint32(c)+16)
if j==0{goto g
}
C= *_i32(a,uint32(j)+444)
if C==0{goto g
}
D=C-1
*_i32(a,uint32(j)+444)=D
if D!=0{goto g
}
*_i32(a,uint32(j)+8)=0
g: *_i32(a,uint32(c)+16)=0
m.G0=i+16
z:if l1==0{goto A
}
E= *_i32(a,uint32(l1)+20)
if E!=0{goto B
}
F=0
C:b=F
D:al=int32(*_u8(a,uint32(f)+31))
if b!=0{goto E
}
G=1
F:if G!=0{goto G
}
an= *_i32(a,uint32(l0)+24)
ao=m.G0
h=ao-48
m.G0=h
H= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(H)+144)
o= *_i32(a,uint32(H)+452)
if o==0{goto h
}
ap= *_i32(a,uint32(b)+12)
if uint32(an+ap)<uint32(o){goto h
}
if d==0{goto e
}
aq=int32(*_u8(a,uint32(d)+1075))
if aq&64==0{goto e
}
I= *_i32(a,uint32(d)+2064)
if I!=0{goto H
}
at= *(*int32)(unsafe.Add(a,_consts[65]))
if at<=0{goto e
}
I: *_i32(a,uint32(h)+32)=o
Fn24494(m,d,8440250,h+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e:p= *_i32(a,uint32(b))
if p==0{goto h
}
av= *_i32(a,uint32(p)+4)
Fn24677(m,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+16)
ay= *_i32(a,uint32(ax)+144)
Fn24410(m,ay,av,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
h:J= *_i32(a,uint32(b)+16)
aA= *_i32(a,uint32(J)+148)
if aA==0{goto m
}
k= *_i32(a,uint32(J)+144)
Fn24753(m,k,l2,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+16)
aD=Fn24775(m,aC,k,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l= *_i32(a,uint32(k)+16)
if l==0{goto i
}
K= *_i32(a,uint32(l)+444)
if K==0{goto i
}
L=K-1
*_i32(a,uint32(l)+444)=L
if L!=0{goto i
}
*_i32(a,uint32(l)+8)=0
i: *_i32(a,uint32(k)+16)=0
if aD==0{goto m
}
if d==0{goto f
}
aF=int32(*_u8(a,uint32(d)+1075))
if aF&64==0{goto f
}
N= *_i32(a,uint32(d)+2064)
if N!=0{goto J
}
aI= *(*int32)(unsafe.Add(a,_consts[65]))
if aI<=0{goto f
}
K:aZ= *_i64(a,uint32(l2))
*_i64(a,uint32(h)+16)=aZ
Fn24494(m,d,9011038,h+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f:Fn24410(m,d,l2,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:m.G0=h+48
goto b
q:X= *_i32(a,uint32(w)+4)
if X<=0{goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[65]))
if 0<Y{goto r
}
goto b
a:return
u:z=524288
goto v
w:ab=1
*_u8(a,uint32(f)+31)=uint8(ab)
goto z
x:ag= *_i32(a,uint32(B)+4)
if ag<=0{goto d
}
ah= *(*int32)(unsafe.Add(a,_consts[65]))
if 0<ah{goto y
}
goto d
A:b=0
goto D
B:F=E+340
goto C
E:G=al
goto F
G:Fn24410(m,c,l2,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
H:ar= *_i32(a,uint32(I)+4)
if ar<=0{goto e
}
as= *(*int32)(unsafe.Add(a,_consts[65]))
if 0<as{goto I
}
goto e
m:e=l2+84
*_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=b
O= *_i32(a,uint32(b)+12)
if O==0{goto L
}
n= *_i32(a,uint32(b)+4)
q=n+12
if n!=0{goto M
}
P=b
N:aL= *_i32(a,uint32(P))
*_i32(a,uint32(e)+8)=n
*_i32(a,uint32(e)+12)=aL
if n!=0{goto O
}
aM= *_i32(a,uint32(b))
*_i32(a,uint32(aM)+8)=e
*_i32(a,uint32(b))=e
n: *_i32(a,uint32(b)+12)=O+1
if d==0{goto c
}
aN=int32(*_u8(a,uint32(d)+1075))
if aN&64==0{goto c
}
R= *_i32(a,uint32(d)+2064)
if R!=0{goto P
}
aQ= *(*int32)(unsafe.Add(a,_consts[65]))
if aQ<=0{goto c
}
Q:a0= *_i64(a,uint32(l2))
aR= *_i32(a,uint32(b)+12)
*_i32(a,uint32(h)+8)=aR
*_i64(a,uint32(h))=a0
Fn24494(m,d,8708231,h)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto c
J:aG= *_i32(a,uint32(N)+4)
if aG<=0{goto f
}
aH= *(*int32)(unsafe.Add(a,_consts[65]))
if 0<aH{goto K
}
goto f
L: *_i64(a,uint32(e)+8)=0
*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+4)=e
goto n
M:P=q
goto N
o: *_i32(a,uint32(q))=e
goto n
R: *_i32(a,uint32(b)+4)=e
goto o
O:Q= *_i32(a,uint32(q))
if Q==0{goto R
}
*_i32(a,uint32(Q)+8)=e
goto o
P:aO= *_i32(a,uint32(R)+4)
if aO<=0{goto c
}
aP= *(*int32)(unsafe.Add(a,_consts[65]))
if 0<aP{goto Q
}
goto c
goto c
}
func Fn24479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var V,b,c,W,X,l,Y,Z,v,w,aa,x,d,y,n,ab int32
var ac,z,ad,ae,A,j,k,af,ag,ah,B,C,ai,h,aj,D int32
var ak,al,am,an,ao,o,E,p,ap,aq,F,ar,G,as,at,e int32
var f,au,H,av,aw,ax,ay,az,aA,aB,I,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,i,q,aN,J,K,g,r,aO,aP,L int32
var s,aQ,aR,N,O,aS,P,t,aT,aU,Q,u,aV,aW,R,S int32
var T,aX,U,aY,aZ,a0,a1,a2,a3,a4 int32
_=aL
V=m.G0
b=V-80
m.G0=b
*_i32(a,uint32(l4))=0
c= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=l1
X= *_i32(a,uint32(c)+156)
if X!=3{g=56
goto h
}
l= *_i32(a,uint32(c+80))
if l==0{goto l
}
Y= *_i32(a,uint32(l)+8)
Z= *_i32(a,uint32(l)+12)
v=base.B2i32(uint32(Z)<=uint32(Y))
m:if v!=0{goto n
}
o:x=0
*_i32(a,uint32(l4))=x
d= *_i32(a,uint32(l0)+8)
y=d+80
n= *_i32(a,uint32(y))
if n==x{goto p
}
ab= *_i32(a,uint32(n)+8)
ac= *_i32(a,uint32(n)+12)
z=base.B2i32(uint32(ac)<=uint32(ab))
q:if z==0{goto r
}
A=int32(*_u8(a,uint32(d)+160))
if A&2!=0{goto s
}
o=56
if A&4!=0{e=o
goto c
}
E=int32(*_u8(a,uint32(d)+172))
if E&1!=0{goto t
}
G=E
u:if G&2!=0{goto v
}
w:e=81
c:if l1==0{goto x
}
f=e
e:au=int32(*_u8(a,uint32(l1)+1075))
if au&64==0{goto g
}
H= *_i32(a,uint32(l1)+2064)
if H!=0{goto y
}
z:aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(aw)+8)
if ax<=0{goto g
}
ay= *_i32(a,uint32(d)+148)
az= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+44)=az
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+36)=l3
*_i32(a,uint32(b)+32)=ay
Fn24491(m,l1,l0,8441139,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g:if f!=0{i=f
goto i
}
aB=int32(*_u8(a,uint32(l1)+1075))
if aB&64==0{goto d
}
I= *_i32(a,uint32(l1)+2064)
if I!=0{goto A
}
B:aD= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(aD)+8)
if aE<=0{goto d
}
aF= *_i32(a,uint32(c)+148)
aG= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+20)=aG
*_i32(a,uint32(b)+16)=aF
Fn24491(m,l1,l0,8439338,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d:aI= *_i32(a,uint32(c))
aJ= *_i32(a,uint32(c)+148)
aK= *_i32(a,uint32(l4))
aL=Fn25516(m,aI,aJ,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i=0
i:q=Fn24474(m,l0,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if i!=0{goto C
}
J=0
D:if J!=0{goto j
}
if q==81{goto j
}
if q!=0{K=q
goto E
}
j:K=i
E:g=K
h:r= *_i32(a,uint32(c+80))
if r==0{goto F
}
aO= *_i32(a,uint32(r)+8)
aP= *_i32(a,uint32(r)+12)
L=base.B2i32(uint32(aP)<=uint32(aO))
G:if L!=0{goto H
}
I:if g!=0{goto J
}
O=0
K:if O!=0{goto b
}
aS=int32(*_u8(a,uint32(c)+160))
if aS&6!=0{goto b
}
P= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(P+112))
if t==0{goto L
}
aT= *_i32(a,uint32(t)+8)
aU= *_i32(a,uint32(t)+12)
Q=base.B2i32(uint32(aU)<=uint32(aT))
M:if Q!=0{goto N
}
O:S= *_i32(a,uint32(l1)+20)
if S==0{goto b
}
T= *_i32(a,uint32(l1)+4)
if T== -1{goto b
}
Fn25155(m,S+48,T)
a=m.M
b:if l1==0{goto f
}
aX=int32(*_u8(a,uint32(l1)+1075))
if aX&64==0{goto f
}
U= *_i32(a,uint32(l1)+2064)
if U!=0{goto P
}
k:aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+8)
if a0<=0{goto f
}
a1= *_i32(a,uint32(c)+148)
a2= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+12)=a2
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=a1
Fn24491(m,l1,l0,8441176,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
f:a4= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(a4)+4)=W
m.G0=b+80
return g
l:v=1
goto m
n:w=Fn24473(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if w!=0{g=w
goto h
}
goto o
a:return 0
x:if e!=0{i=e
goto i
}
goto d
p:z=1
goto q
r:ad=Fn24283(m,y,l2,l3,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=ad
goto c
s: *_i32(a,uint32(l4))=0
j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(j)+152)
if k!=0{goto Q
}
if l1==0{goto d
}
h=0
aj=int32(*_u8(a,uint32(l1)+1075))
if aj&64==h{f=h
goto e
}
D= *_i32(a,uint32(l1)+2064)
if D!=0{goto R
}
S:al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al)+8)
if am<=0{f=h
goto e
}
an= *_i32(a,uint32(j)+148)
*_i32(a,uint32(b)+48)=an
Fn24491(m,l1,l0,9435808,b+48)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=h
goto e
Q:af=int32(*_u8(a,uint32(j)+160))
ag= *_i32(a,uint32(j)+148)
if uint32(k)<=13{goto T
}
B=8707918
U: *_i32(a,uint32(b)+76)=B
*_i32(a,uint32(b)+72)=k
*_i32(a,uint32(b)+64)=ag
if af&4!=0{goto V
}
C=8785484
W: *_i32(a,uint32(b)+68)=C
Fn24486(m,l1,9522159,b- -64)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=56
goto c
T:ah= *_i32(a,uint32(k<<2)+uint32(_consts[66]))
B=ah
goto U
V:C=8654641
goto W
R:ak= *_i32(a,uint32(D)+4)
if ak<=0{f=h
goto e
}
goto S
t:p= *_i32(a,uint32(d+8))
if p==0{goto X
}
ap= *_i32(a,uint32(p)+8)
aq= *_i32(a,uint32(p)+12)
F=base.B2i32(uint32(aq)<=uint32(ap))
Y:if F!=0{e=o
goto c
}
ar=int32(*_u8(a,uint32(d)+172))
G=ar
goto u
X:F=1
goto Y
v:as= *_i32(a,uint32(d)+168)
at= *_i32(a,uint32(d)+148)
if as<at{e=o
goto c
}
goto w
y:av= *_i32(a,uint32(H)+4)
if av<=0{goto g
}
goto z
A:aC= *_i32(a,uint32(I)+4)
if aC<=0{goto d
}
goto B
C:J=base.B2i32(i!=81)
goto D
F:L=1
goto G
H:s= *_i32(a,uint32(c+112))
if s==0{goto Z
}
aQ= *_i32(a,uint32(s)+8)
aR= *_i32(a,uint32(s)+12)
N=base.B2i32(uint32(aR)<=uint32(aQ))
aa:if N!=0{goto b
}
goto I
Z:N=1
goto aa
J:O=base.B2i32(g!=81)
goto K
L:Q=1
goto M
N:u= *_i32(a,uint32(P+80))
if u==0{goto ab
}
aV= *_i32(a,uint32(u)+8)
aW= *_i32(a,uint32(u)+12)
R=base.B2i32(uint32(aW)<=uint32(aV))
ac:if R!=0{goto b
}
goto O
ab:R=1
goto ac
P:aY= *_i32(a,uint32(U)+4)
if aY<=0{goto f
}
goto k
goto k
}
func Fn24558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,d,c,t,H,I,u,v,i,J,K,w,L,p,x,N int32
var y,q,O,P,Q,R,r,S,T,U,V,e,W,g,X,Y int32
var Z,aa,ab,ac,ad,ae,af,z,ag,ah,ai,aj,ak,A,al,am int32
var an,ao,ap,s,j,f,k,l,aq,B,ar,as,C,at,au,n int32
var o,b,av,D,aw,ax,E,F,h int32
var ay int64
_,_,_,_,_,_=O,U,ab,aj,ao,aw
G=m.G0
d=G-48
m.G0=d
c=l1+16408
t=23
H= *_i32(a,uint32(l1)+16)
switch H{case 0:h=t
goto c
case 1,2,4:goto l
default:D=t
}
m:aw=Fn15010(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
E=0
F=D
n: *_i32(a,uint32(l1)+16)=E
h=F
c:m.G0=d+48
return h
l:I= *_i32(a,uint32(l1)+uint32(_consts[67]))
u= *_i32(a,uint32(l1)+uint32(_consts[68]))
v=l1+20
i=0
h:if i<64{goto o
}
J=Fn24802(m,l0)
a=m.M
ay=Fn24396(m,l0,J)
a=m.M
if 0<=ay{p=0
goto i
}
Fn24486(m,l0,9077375,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w=28
L= *_i32(a,uint32(l1)+16)
if L==0{h=w
goto c
}
D=w
goto m
b:if u==0{h=b
goto c
}
av= *_i32(a,uint32(l1)+16)
if av!=1{h=b
goto c
}
E=l3
F=b
goto n
d: *_i32(a,uint32(l1)+16)=o
b=n
goto b
e:f= *_i32(a,uint32(l1)+uint32(_consts[69]))
if uint32(e)<uint32(f){goto p
}
k=f
q: *_i32(a,uint32(l1)+uint32(_consts[68]))=e-k
*_i32(a,uint32(l1)+uint32(_consts[69]))=f-k
*_i32(a,uint32(l1)+uint32(_consts[67]))=j+k
if uint32(e)<uint32(f){n=0
o=3
goto d
}
if uint32(f)<uint32(e){goto r
}
l=0
s:aq= *_i32(a,uint32(l1)+16)
if aq==0{b=l
goto b
}
B=0
ar=Fn15010(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if uint32(f)<uint32(e){n=l
o=B
goto d
}
if ar==0{n=l
o=B
goto d
}
C= *_i32(a,uint32(l1)+uint32(_consts[70]))
if C!=0{goto t
}
Fn24486(m,l0,9472877,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
b=61
goto b
u:b=0
goto b
f:n=s
o=0
goto d
j:s=61
goto f
v:A= *_i32(a,uint32(l1)+uint32(_consts[70]))
if A!=0{goto w
}
Fn24486(m,l0,9472877,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
x:an= *_i32(a,uint32(l1)+16)
if an==0{goto y
}
ao=Fn15010(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto j
k:z= *_i32(a,uint32(l1)+uint32(_consts[70]))
if z!=0{goto z
}
Fn24486(m,l0,9472877,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
A:ai= *_i32(a,uint32(l1)+16)
if ai==0{goto B
}
aj=Fn15010(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto j
C: *_i32(a,uint32(l1)+16)=0
goto k
i: *_i32(a,uint32(l1)+uint32(_consts[71]))=16384
*_i32(a,uint32(l1)+uint32(_consts[72]))=v
x=Fn15008(m,c,5)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
y= *_i32(a,uint32(l1)+uint32(_consts[71]))
if y==16384{goto g
}
if 1<uint32(x){goto g
}
*_i32(a,uint32(l1)+16)=l3
q= *_i32(a,uint32(l1)+4)
if q==0{goto D
}
Q= *_i32(a,uint32(q))
R= *_i32(a,uint32(Q)+16)
r=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,l2,v,16384-y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if r==0{goto g
}
T= *_i32(a,uint32(l1)+16)
if T==0{b=r
goto b
}
U=Fn15010(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s=r
goto f
o:p=i+1
goto i
a:return 0
g:switch x+5{case 0:goto u
default:goto v
case 2:goto E
case 5:i=p
goto h
case 6:goto F
}
D:O=Fn15010(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s=23
goto f
E:ad= *_i32(a,uint32(l1)+16)
if ad!=1{goto k
}
ae=Fn15005(m,c,-15)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto G
}
goto C
F:e= *_i32(a,uint32(l1)+uint32(_consts[68]))
if l3!=4{goto H
}
g= *_i32(a,uint32(l1)+uint32(_consts[67]))
if uint32(e)<2{j=g
goto e
}
X=int32(*_u8(a,uint32(g)))
if X!=31{j=g
goto e
}
Y=int32(*_u8(a,uint32(g)+1))
if Y!=139{j=g
goto e
}
Fn24486(m,l0,9031550,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+16)
if aa==0{goto I
}
ab=Fn15010(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
b=23
goto b
H:W= *_i32(a,uint32(l1)+uint32(_consts[67]))
j=W
goto e
I:b=23
goto b
G: *_i32(a,uint32(l1)+uint32(_consts[68]))=u
*_i32(a,uint32(l1)+uint32(_consts[67]))=I
*_i32(a,uint32(l1)+uint32(_consts[69]))=4
*_i32(a,uint32(l1)+16)=2
i=p
goto h
z: *_i32(a,uint32(d)+32)=z
Fn24486(m,l0,8626078,d+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto A
B:b=61
goto b
w: *_i32(a,uint32(d))=A
Fn24486(m,l0,8626078,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto x
y:b=61
goto b
p:k=e
goto q
r:l=23
goto s
t: *_i32(a,uint32(d)+16)=C
Fn24486(m,l0,8626078,d+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
b=61
goto b
}
func Fn24683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,p,P,Q,R,S,T,U,q,V,W,X,Y,r int32
var s,Z,aa,e,ab,ac,b,ad,ae,af,ag,ah,i,ai,aj,t int32
var j,ak,c,al,u,v,k,am,w,d,x,g,an,l,y,ao int32
var ap,z,A,aq,B,ar,as,at,au,C,av,D,aw,ax,ay,az int32
var E,aA,F,G,aB,aC,aD,H,aE,I,aF,aG,f,aH,n,aI int32
var aJ,h,o,J,K int64
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
m.G0=O-32
p=43
P= *_i32(a,uint32(l2)+8)
switch P{case 0:goto d
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
default:f=p
}
e:Fn24679(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
n=f
f:aI=m.G0
m.G0=aI+32
return n
h:base.Wasm_trap_unreachable()
for{}
m:Fn25070(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f=43
goto e
b:f=27
goto e
d:x= *_i32(a,uint32(l2)+44)
if x!=0{goto n
}
o:aq= *_i32(a,uint32(l2)+88)
*_i32(a,uint32(l1)+88)=aq
B= *_i32(a,uint32(l2)+48)
ar= *_i32(a,uint32(l1)+48)
as= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[as].(func(*base.Module,int32))(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+48)=0
if B!=0{goto p
}
q:D= *_i32(a,uint32(l2)+56)
aw= *_i32(a,uint32(l1)+56)
ax= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[ax].(func(*base.Module,int32))(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+56)=0
if D!=0{goto r
}
g:F= *_i32(a,uint32(l2)+52)
G=0
aB= *_i32(a,uint32(l1)+52)
aC= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[aC].(func(*base.Module,int32))(m,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
H=0
*_i32(a,uint32(l1)+52)=H
if F==H{n=G
goto f
}
aE= *(*int32)(unsafe.Add(a,_consts[74]))
I=m.T0[aE].(func(*base.Module,int32)int32)(m,F)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+52)=I
if I!=0{n=G
goto f
}
goto b
c:if d!=0{f=d
goto e
}
goto d
l:ac= *(*int32)(unsafe.Add(a,_consts[75]))
b=m.T0[ac].(func(*base.Module,int32)int32)(m,80)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if b==0{goto b
}
o=3255307777713450285
*_i64(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i64(a,uint32(b)+20)=o
*_i64(a,uint32(b)+28)=o
ae=Fn24956(m,l0,b+36,23)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto s
}
J=0
*_i64(a,uint32(b)+72)=J
*_i64(a,uint32(b)+64)=J
i=Fn24686(m,l1,b,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if i!=0{d=i
goto c
}
aj= *_i32(a,uint32(l2)+32)
t= *_i32(a,uint32(aj)+4)
if t==0{d=i
goto c
}
j=t
t:ak= *(*int32)(unsafe.Add(a,_consts[75]))
c=m.T0[ak].(func(*base.Module,int32)int32)(m,368)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{goto b
}
base.MemoryFill(m,c,int32(0),int32(368))
K=0
*_i64(a,uint32(c)+72)=K
*_i64(a,uint32(c)+80)=K
u= *_i32(a,uint32(b)+8)
if u!=0{goto u
}
v=b
v: *_i32(a,uint32(v)+4)=c
*_i32(a,uint32(c)+360)=1
*_i32(a,uint32(c))=b
*_i32(a,uint32(b)+8)=c
k=Fn24683(m,l0,c,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if k!=0{d=k
goto c
}
w= *_i32(a,uint32(j)+4)
if w!=0{j=w
goto t
}
d=k
goto c
k:if l1==0{goto w
}
W= *_i32(a,uint32(l2)+32)
X= *_i32(a,uint32(l2)+28)
Y= *_i32(a,uint32(l2)+24)
r= *_i32(a,uint32(l2)+20)
aJ= *_i64(a,uint32(l2)+64)
s= *_i32(a,uint32(l1)+28)
if s!=0{goto x
}
y:h=0
*_i64(a,uint32(l1)+24)=h
*_i64(a,uint32(l1)+16)=h
e=0
*_i32(a,uint32(l1)+100)=e
*_i64(a,uint32(l1)+92)=h
*_i64(a,uint32(l1)+64)=h
*_i32(a,uint32(l1)+36)=e
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+360)=1
*_i32(a,uint32(l1)+72)=e
ab= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ab& -5
*_i32(a,uint32(l1)+32)=l1
if r==e{goto d
}
*_i64(a,uint32(l1)+64)=aJ
*_i32(a,uint32(l1)+32)=W
*_i32(a,uint32(l1)+28)=X
*_i32(a,uint32(l1)+24)=Y
*_i32(a,uint32(l1)+20)=r
*_i32(a,uint32(l1)+8)=3
goto d
j:U= *_i32(a,uint32(l2)+16)
q=Fn24685(m,l1,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if q!=26{d=q
goto c
}
goto d
i:Q= *_i32(a,uint32(l2)+16)
R= *_i32(a,uint32(l2)+64)
S=Fn24684(m,l1,Q,R)
a=m.M
T=m.ExcPending
if T==0{d=S
goto c
}
a:return 0
w:f=p
goto e
x:Z= *_i32(a,uint32(l1)+32)
m.T0[s].(func(*base.Module,int32))(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto y
s:ag= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
u:v=u
goto v
n:g=Fn25069(m,x)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if g==0{goto b
}
if l1==0{goto m
}
l= *_i32(a,uint32(l1)+12)
if l&1!=0{goto z
}
A=l
A: *_i32(a,uint32(l1)+44)=g
*_i32(a,uint32(l1)+12)=A|1
goto o
z:y= *_i32(a,uint32(l1)+44)
if g!=y{goto B
}
z=l
C:A=z& -2
goto A
B:Fn25070(m,y)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l1)+12)
z=ap
goto C
p:au= *(*int32)(unsafe.Add(a,_consts[74]))
C=m.T0[au].(func(*base.Module,int32)int32)(m,B)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+48)=C
if C==0{goto b
}
goto q
r:az= *(*int32)(unsafe.Add(a,_consts[74]))
E=m.T0[az].(func(*base.Module,int32)int32)(m,D)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+56)=E
if E==0{goto b
}
goto g
goto g
}
func Fn25580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,b,Y,Z,y,O,P,Q,z,A,B,c,aa,C,ab,D int32
var ac,E,e,l,R,n,f,o,ad,F,g,G,H,I,p,q int32
var ae,r,h,af,ag,i,S,s,J,K,ah,t,j,ai,aj,k int32
var u,L,v,ak,T,N,al,am,an,w,d,x,ao,ap,U,aq int32
var ar,as,at,au,V,av int32
var W int64
X=m.G0
b=X-48
m.G0=b
if l0!=24635152{goto o
}
Fn37790(m,8815703,9128436,104,9402916)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
o:Y= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(l0))
y=b+36
O=0
*_i32(a,uint32(y)+8)=O
if l2!=0{goto p
}
P=O
q: *_i32(a,uint32(y))=P
if l2!=0{goto r
}
Q=0
s: *_i32(a,uint32(y)+4)=Q
z=Y
A=Z
b:B=b+28
c=b+36
aa= *_i32(a,uint32(c)+8)
switch aa{case 0:goto t
default:case 9:goto d
case 11:goto g
case 12:goto h
}
Fn37790(m,9436744,9131271,1201,8518170)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
p:P=l1
goto q
r:Q=l1+l2
goto s
i:m.G0=b+48
return V
u:V= -501
goto i
e:if x!=0{goto v
}
ao= *_i32(a,uint32(b)+32)
if ao!=1{goto b
}
ap= *_i32(a,uint32(b)+28)
U=int32(*_u8(a,uint32(ap)))
if U!=117{goto w
}
at= *_i32(a,uint32(b))
if at==1{goto x
}
j:au= *(*int32)(unsafe.Add(a,_consts[76]))
A=au
goto b
a:x=d
goto e
k:J=1
K= -1
ah=int32(*_u8(a,uint32(S&255)+uint32(_consts[77])))
if ah!=J{d=K
goto a
}
t=i+1
*_i32(a,uint32(c))=t
if t==s{u=t
L=J
v=i
goto l
}
j=t
y:ai=int32(*_u8(a,uint32(j)))
aj=int32(*_u8(a,uint32(ai)+uint32(_consts[77])))
if aj!=0{goto z
}
u=j
L=0
v=j-1
l:if B!=0{goto A
}
B:if L==0{goto C
}
D:T=9
if b==0{w=T
goto f
}
*_i32(a,uint32(b)+8)=1
*_i64(a,uint32(b))=0
w=T
f: *_i32(a,uint32(c)+8)=w
d=0
goto a
E:if g==e{d=o
goto a
}
i=g
S=G
s=e
goto k
t:I= *_i32(a,uint32(c))
p= *_i32(a,uint32(c)+4)
if I==p{h=I
goto m
}
q=I
F:ae=int32(*_u8(a,uint32(q)))
if ae!=32{h=q
goto m
}
r=q+1
*_i32(a,uint32(c))=r
if r!=p{q=r
goto F
}
h=r
m:if h==p{x= -2
goto e
}
af=int32(*_u8(a,uint32(h)))
i=h
S=af
s=p
goto k
g:E= *_i32(a,uint32(c))
e= *_i32(a,uint32(c)+4)
if E==e{f=E
goto n
}
l=E
G:R=int32(*_u8(a,uint32(l)))
if base.B2i32(R!=32)&base.B2i32(R!=9)!=0{f=l
goto n
}
n=l+1
*_i32(a,uint32(c))=n
if n!=e{l=n
goto G
}
f=n
n:if f==e{x= -2
goto e
}
o= -1
ad=int32(*_u8(a,uint32(f)))
if ad!=44{d=o
goto a
}
F=f+1
*_i32(a,uint32(c))=F
if F==e{d=o
goto a
}
g=F
H:G=int32(*_u8(a,uint32(g)))
if base.B2i32(G!=32)&base.B2i32(G!=9)!=0{goto E
}
H=g+1
*_i32(a,uint32(c))=H
if H!=e{g=H
goto H
}
d=o
goto a
d:D=Fn25585(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if D==0{goto d
}
if D== -1{d=D
goto a
}
goto g
h:C=Fn25586(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if C==0{goto h
}
if C== -1{d=C
goto a
}
goto d
c:return 0
I:u=k
L=J
v=k-1
goto l
z:k=j+1
*_i32(a,uint32(c))=k
if k!=s{j=k
goto y
}
goto I
A: *_i32(a,uint32(B))=i
*_i32(a,uint32(B)+4)=u-i
goto B
J:N=v+2
*_i32(a,uint32(c))=N
if N==s{d=K
goto a
}
al=int32(*_u8(a,uint32(N)))
if al==40{goto K
}
am=Fn25587(m,c,b)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
if am!=0{d=K
goto a
}
w=9
goto f
C:ak=int32(*_u8(a,uint32(u)))
if ak==61{goto J
}
goto D
K:if b!=0{goto L
}
M: *_i32(a,uint32(c))=v+3
w=12
goto f
L: *_i64(a,uint32(b))=6
goto M
v:if x!= -2{goto u
}
*_i32(a,uint32(l0)+4)=z
*_i32(a,uint32(l0))=A
V=0
goto i
w:if U!=105{goto b
}
aq= *_i32(a,uint32(b))
if aq==0{as=int32(*_u8(a,uint32(b)+8))
z=as
goto b
}
ar= *(*int32)(unsafe.Add(a,_consts[78]))
z=ar
goto b
N:A=base.I32_wrap_i64(W)
goto b
x:W= *_i64(a,uint32(b)+8)
if uint64(W)<8{goto N
}
goto j
goto j
}
func Fn30451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,j,k,l,n,o,ax,ay,az,aA,aB,aC,y,z,A,g int32
var B,C,D,E,F,p,aD,e,G,aE,h,S,aF,aG,T,aH int32
var aI,U,aJ,V,aK,aL,aM,aN,H,I,J,K,q,W,r,s int32
var f,t,L,X,aO,c,N,aP,d,Y,aQ,aR,Z,aS,u,aa int32
var aT,v,ab,aU,ac,ad,aV,w,ae,aW,aX,aY,O,aZ,af,a0 int32
var a1,ag,a2,a3,a4,ah,a5,a6,a7,P,ai,aj,ak,al,am,an int32
var ao,ap,x,aq,ar,a8,as,at,a9,ba,au,bb,i,bc,Q,bd int32
var av,aw,be,bf,bg,bh,bi,R int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
j= *_i32(a,uint32(l0)+456)
k= *_i32(a,uint32(j)+32)
l= *_i32(a,uint32(j)+28)
n= *_i32(a,uint32(j)+24)
o= *_i32(a,uint32(j)+20)
ax= *_i32(a,uint32(l0)+140)
ay= *_i32(a,uint32(ax&3<<2)+uint32(_consts[79]))
az= *_i32(a,uint32(l1)+8)
aA= *_i32(a,uint32(l1)+4)
aB= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(l0)+112)
y=l2
z=l3
A=l4
g=ay
B=aC
for{C=y<<2
D= *_i32(a,uint32(az+C))
E= *_i32(a,uint32(C+aA))
F= *_i32(a,uint32(C+aB))
p= *_i32(a,uint32(z))
if p&3!=0{aD=int32(*_i16(a,uint32(F)))
e=1
G=aD<<(uint(e)%32)
aE=int32(*_i16(a,uint32(D)))
h=2
S=aE<<(uint(h)%32)
aF= *_i32(a,uint32(l+S))
aG=int32(*_i16(a,uint32(E)))
T=aG<<(uint(h)%32)
aH= *_i32(a,uint32(k+T))
aI=int32(*_u16(a,uint32(G+(b+(aF+aH)>>16<<(uint(e)%32))+g&254)))
U=3
aJ= *_i32(a,uint32(S+o))
V=g<<(uint(e)%32)&510
aK=int32(*_u16(a,uint32(b+aJ<<(uint(e)%32)+G+V)))
aL= *_i32(a,uint32(T+n))
aM=int32(*_i16(a,uint32(b+aL<<(uint(e)%32)+G+V)))
aN=aI<<(uint(U)%32)&2016|aK<<8&63488|int32(uint32(aM)>>(uint(U)%32))
*_u16(a,uint32(p))=uint16(aN)
H=D+h
I=E+h
J=F+h
K=p+4
q=B-e
}else{H=D
I=E
J=F
K=p
q=B
}
W=int32(uint32(q)>>1)
if W!=0{r=H
s=I
f=g
t=J
L=K
X=W
for{aO=int32(*_i16(a,uint32(t)))
c=1
N=aO<<(uint(c)%32)
aP=int32(*_i16(a,uint32(r)))
d=2
Y=aP<<(uint(d)%32)
aQ= *_i32(a,uint32(l+Y))
aR=int32(*_i16(a,uint32(s)))
Z=aR<<(uint(d)%32)
aS= *_i32(a,uint32(k+Z))
u=16
aa=254
aT=int32(*_u16(a,uint32(N+(b+(aQ+aS)>>(uint(u)%32)<<(uint(c)%32))+f&aa)))
v=3
ab=2016
aU= *_i32(a,uint32(Y+o))
ac=510
ad=f<<(uint(c)%32)&ac
aV=int32(*_u16(a,uint32(b+aU<<(uint(c)%32)+N+ad)))
w=8
ae=63488
aW= *_i32(a,uint32(n+Z))
aX=int32(*_i16(a,uint32(b+aW<<(uint(c)%32)+N+ad)))
aY=int32(*_i16(a,uint32(t+d)))
O=aY<<(uint(c)%32)
aZ=int32(*_i16(a,uint32(r+d)))
af=aZ<<(uint(d)%32)
a0= *_i32(a,uint32(l+af))
a1=int32(*_i16(a,uint32(s+d)))
ag=a1<<(uint(d)%32)
a2= *_i32(a,uint32(k+ag))
a3=int32(*_u16(a,uint32(O+(b+(a0+a2)>>(uint(u)%32)<<(uint(c)%32))+int32(uint32(f)>>(uint(w)%32))&aa)))
a4= *_i32(a,uint32(af+o))
ah=int32(uint32(f)>>7)&ac
a5=int32(*_u16(a,uint32(b+a4<<(uint(c)%32)+O+ah)))
a6= *_i32(a,uint32(n+ag))
a7=int32(*_i16(a,uint32(b+a6<<(uint(c)%32)+O+ah)))
*_i32(a,uint32(L))=aT<<(uint(v)%32)&ab|aV<<(uint(w)%32)&ae|int32(uint32(aX)>>(uint(v)%32))|(a3<<(uint(v)%32)&ab|a5<<(uint(w)%32)&ae|int32(uint32(a7)>>(uint(v)%32)))<<(uint(u)%32)
P=4
ai=r+P
aj=s+P
ak=t+P
al=L+w
am=base.I32_rotl(f,u)
an=X-c
if an!=0{r=ai
s=aj
f=am
t=ak
L=al
X=an
continue
}
break
break
}
ao=ai
ap=aj
x=am
aq=ak
ar=al
}else{ao=H
ap=I
x=g
aq=J
ar=K
}
if q&1!=0{a8=int32(*_i16(a,uint32(ao)))
as=2
at=a8<<(uint(as)%32)
a9= *_i32(a,uint32(l+at))
ba=int32(*_i16(a,uint32(ap)))
au=ba<<(uint(as)%32)
bb= *_i32(a,uint32(k+au))
i=1
bc=int32(*_i16(a,uint32(aq)))
Q=bc<<(uint(i)%32)
bd=int32(*_u16(a,uint32(b+(a9+bb)>>16<<(uint(i)%32)+Q+x&254)))
av=3
aw=x<<(uint(i)%32)&510
be= *_i32(a,uint32(at+o))
bf=int32(*_u16(a,uint32(aw+(b+be<<(uint(i)%32)+Q))))
bg= *_i32(a,uint32(au+n))
bh=int32(*_i16(a,uint32(b+bg<<(uint(i)%32)+Q+aw)))
bi=bd<<(uint(av)%32)&2016|bf<<8&63488|int32(uint32(bh)>>(uint(av)%32))
*_u16(a,uint32(ar))=uint16(bi)
}else{}
R=1
if uint32(R)<uint32(A){y=y+R
z=z+4
A=A-R
g=x
B=q
continue
}
break
break
}
}else{}
return
}
func Fn30625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var an,k,ao,ap,b,l,d,e,aq,C,ar,n,as,D,at,p int32
var E,au,F,av,q,G,aw,ax,r,H,I,ay,az,s,aA,aB int32
var t,J,aC,aD,u,K,L,N,f,O,P,Q,R,S,T,U int32
var V,g,c,v,aE,h,w,W,x,X,Y,y,Z,aa,o,z int32
var ab,A,ac,aF,B,ad,ae,i,j,aG,aH,af,ag,ah,ai,aI int32
var aJ,aj,ak,aK,aL,aM,al,am int32
an=m.G0
k=an-208
m.G0=k
ao= *_i32(a,uint32(l0)+324)
ap= *_i32(a,uint32(l1)+80)
b=l2
l=0
for{d=l+k
e=l+ap
aq= *_i32(a,uint32(e+128))
C= -64
ar=int32(*_i16(a,uint32(b-C)))
n=aq*ar
as= *_i32(a,uint32(e+192))
D=96
at=int32(*_i16(a,uint32(b+D)))
p=as*at
E=(n-p)*7223
au= *_i32(a,uint32(e-C))
F=32
av=int32(*_i16(a,uint32(b+F)))
q=au*av
G=p+q
aw=int32(*_i16(a,uint32(b)))
ax= *_i32(a,uint32(e))
r=aw*ax<<13|1024
H=G*10438+r
I=E+p*-637+H
ay= *_i32(a,uint32(e+160))
az=int32(*_i16(a,uint32(b+80)))
s=ay*az
aA= *_i32(a,uint32(e+F))
aB=int32(*_i16(a,uint32(b+16)))
t=aA*aB
J=(s+t)*5027
aC= *_i32(a,uint32(e+D))
aD=int32(*_i16(a,uint32(b+48)))
u=aC*aD
K=(u+t)*7663
L=(t-u)*1395
N=J+(K-L)
f=11
*_i32(a,uint32(d+168))=(I-N)>>(uint(f)%32)
*_i32(a,uint32(d))=(I+N)>>(uint(f)%32)
O=(q-n)*2578
P=O+(n*-15083+r)+E
Q=(u+s)* -11295
R=Q+(L+K)
*_i32(a,uint32(d+140))=(P-R)>>(uint(f)%32)
S=28
*_i32(a,uint32(d+S))=(R+P)>>(uint(f)%32)
T=O+q*-20239+H
U=J+s*15326+Q
*_i32(a,uint32(d+112))=(T-U)>>(uint(f)%32)
*_i32(a,uint32(d+56))=(U+T)>>(uint(f)%32)
*_i32(a,uint32(d+84))=((n-G)*11585+r)>>(uint(f)%32)
V=l+4
if V!=S{b=b+2
l=V
continue
}
break
break
}
g=ao+128
c=k
v=0
for{aE= *_i32(a,uint32(l3+v))
h=aE+l4
w= *_i32(a,uint32(c+12))
W=4
x= *_i32(a,uint32(c+W))
X=(w+x)*7663
Y=(x-w)*1395
y= *_i32(a,uint32(c+20))
Z=(y+x)*5027
aa=X-Y+Z
o= *_i32(a,uint32(c+16))
z= *_i32(a,uint32(c+24))
ab=(o-z)*7223
A= *_i32(a,uint32(c+8))
ac=z+A
aF= *_i32(a,uint32(c))
B=aF<<13+131072
ad=ac*10438+B
ae=ab+z*-637+ad
i=18
j=1023
aG=int32(*_u8(a,uint32(g+int32(uint32(aa+ae)>>(uint(i)%32))&j)))
*_u8(a,uint32(h))=uint8(aG)
aH=int32(*_u8(a,uint32(g+int32(uint32(ae-aa)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+6)=uint8(aH)
af=(w+y)* -11295
ag=af+(X+Y)
ah=(A-o)*2578
ai=ah+(o*-15083+B)+ab
aI=int32(*_u8(a,uint32(g+int32(uint32(ag+ai)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+1)=uint8(aI)
aJ=int32(*_u8(a,uint32(g+int32(uint32(ai-ag)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+5)=uint8(aJ)
aj=Z+y*15326+af
ak=ah+A*-20239+ad
aK=int32(*_u8(a,uint32(g+int32(uint32(aj+ak)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+2)=uint8(aK)
aL=int32(*_u8(a,uint32(g+int32(uint32(ak-aj)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+4)=uint8(aL)
aM=int32(*_u8(a,uint32(g+int32(uint32((o-ac)*11585+B)>>(uint(i)%32))&j)))
*_u8(a,uint32(h)+3)=uint8(aM)
al=28
am=v+W
if am!=al{c=c+al
v=am
continue
}
break
break
}
m.G0=k+208
return
}
func Fn30650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var af,s,ag,ah,f,b,x,d,g,y,z,k,ai,aj,ak,al int32
var am,an,l,h,t,ao,ap,aq,A,ar,as,B,C,D,at,au int32
var E,av,aw,F,ax,ay,G,H,az,I,J,n,K,L,N,O int32
var P,Q,i,u,v,aA,e,c,w,R,o,aB,aC,aD,aE,aF int32
var p,j,aG,S,aH,T,U,V,W,X,Y,Z,q,r,aI,aJ int32
var aa,ab,aK,aL,ac,ad,ae int32
af=m.G0
s=af-128
ag= *_i32(a,uint32(l0)+324)
ah= *_i32(a,uint32(l1)+80)
f=0
b=l2
x=9
c:if f!=16{goto d
}
e:P=1
Q=x-P
if uint32(P)<uint32(Q){f=f+4
b=b+2
x=Q
goto c
}
i=ag+128
u=l3
v=0
f:aA= *_i32(a,uint32(u))
e=aA+l4
c=v+s
w= *_i32(a,uint32(c+4))
R= *_i32(a,uint32(c+8))
if w|R!=0{j=R
goto a
}
o=0
aB= *_i32(a,uint32(c+12))
if aB!=0{j=o
goto a
}
aC= *_i32(a,uint32(c+20))
if aC!=0{j=o
goto a
}
aD= *_i32(a,uint32(c+24))
if aD!=0{j=o
goto a
}
aE= *_i32(a,uint32(c+28))
if aE!=0{j=o
goto a
}
aF= *_i32(a,uint32(c))
p=int32(*_u8(a,uint32(i+int32(uint32(aF+16)>>5)&1023)))
*_u8(a,uint32(e)+2)=uint8(p)
*_u8(a,uint32(e)+1)=uint8(p)
*_u8(a,uint32(e))=uint8(p)
ac=p
ad=3
g: *_u8(a,uint32(e+ad))=uint8(ac)
ae=v+32
if ae!=128{u=u+4
v=ae
goto f
}
return
d:d=f+ah
g=f+s
y=int32(*_i16(a,uint32(b+16)))
z=int32(*_u16(a,uint32(b+32)))
if(y|z)&65535!=0{h=z
goto b
}
k=0
ai=int32(*_u16(a,uint32(b+48)))
if ai!=0{h=k
goto b
}
aj=int32(*_u16(a,uint32(b+80)))
if aj!=0{h=k
goto b
}
ak=int32(*_u16(a,uint32(b+96)))
if ak!=0{h=k
goto b
}
al=int32(*_u16(a,uint32(b+112)))
if al!=0{h=k
goto b
}
am=int32(*_i16(a,uint32(b)))
an= *_i32(a,uint32(d))
l=am*an<<2
*_i32(a,uint32(g))=l
*_i32(a,uint32(g- -64))=l
*_i32(a,uint32(g+32))=l
N=l
O=96
h: *_i32(a,uint32(s+(O+f)))=N
goto e
b:t=96
ao=int32(*_i16(a,uint32(b+t)))
ap= *_i32(a,uint32(d+192))
aq= *_i32(a,uint32(d- -64))
A=ao*ap*-6270+aq*base.I32_extend16_s(h)*15137
ar=int32(*_i16(a,uint32(b)))
as= *_i32(a,uint32(d))
B=ar*as<<14
C=2048
D=A+B+C
at= *_i32(a,uint32(d+160))
au=int32(*_i16(a,uint32(b+80)))
E=at*au
av= *_i32(a,uint32(d+224))
aw=int32(*_i16(a,uint32(b+112)))
F=av*aw
ax= *_i32(a,uint32(d+t))
ay=int32(*_i16(a,uint32(b+48)))
G=ax*ay
H=32
az= *_i32(a,uint32(d+H))
I=az*y
J=E*-4926+F*-4176+G*7373+I*20995
n=12
*_i32(a,uint32(g))=(D+J)>>(uint(n)%32)
*_i32(a,uint32(g+t))=(D-J)>>(uint(n)%32)
K=B-A+C
L=E*11893+F*-1730+G*-17799+I*8697
*_i32(a,uint32(g+H))=(K+L)>>(uint(n)%32)
N=(K-L)>>(uint(n)%32)
O=64
goto h
a:aG= *_i32(a,uint32(c+24))
S=aG*-6270+j*15137
aH= *_i32(a,uint32(c))
T=aH<<14
U=262144
V=S+T+U
W= *_i32(a,uint32(c+28))
X= *_i32(a,uint32(c+20))
Y= *_i32(a,uint32(c+12))
Z=W*-4176+w*20995+X*-4926+Y*7373
q=19
r=1023
aI=int32(*_u8(a,uint32(i+int32(uint32(V+Z)>>(uint(q)%32))&r)))
*_u8(a,uint32(e))=uint8(aI)
aJ=int32(*_u8(a,uint32(i+int32(uint32(V-Z)>>(uint(q)%32))&r)))
*_u8(a,uint32(e)+3)=uint8(aJ)
aa=T-S+U
ab=W*-1730+w*8697+X*11893+Y*-17799
aK=int32(*_u8(a,uint32(i+int32(uint32(aa+ab)>>(uint(q)%32))&r)))
*_u8(a,uint32(e)+1)=uint8(aK)
aL=int32(*_u8(a,uint32(i+int32(uint32(aa-ab)>>(uint(q)%32))&r)))
ac=aL
ad=2
goto g
}
func Fn30677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,c,b,d,p,C,as,at,D,au,E,F,q,G,H,av int32
var e,aw,I,J,ax,K,ay,az,L,N,O,r,P,Q,aA,aB int32
var aC,aD,s,h,t,u,R,S,T,U,aE,v,aF,V,W,aG int32
var aH,aI,i,aJ,X,Y,Z,aK,aa,ab,ac,j,ad,ae,af,ag int32
var w,f,ah,aL,k,l,aM,ai,aN,aO,x,aj,y,ak,aP,aQ int32
var al,z,g,am,aR,n,aS,an,aT,aU,A,ao,B,ap,aV,aW int32
var aq,ar int32
o=0
if l3<=o{goto a
}
c= *_i32(a,uint32(l0)+112)
b= *_i32(a,uint32(l0)+460)
d= *_i32(a,uint32(l0)+120)
if d<=0{goto c
}
if c!=0{goto d
}
ab=b+72
ac=b+84
j=d&3
ad=d&2147483644
ae=base.B2i32(uint32(d)<4)
af=o
e:ag= *_i32(a,uint32(b)+88)
if ag!=0{goto f
}
z=0
if ae==z{goto g
}
ao=z
h:B=ab+ao<<2
ap=j
i:aV= *_i32(a,uint32(B))
aW=0
*_u16(a,uint32(aV))=uint16(aW)
aq=ap-1
if aq!=0{B=B+4
ap=aq
goto i
}
b: *_i32(a,uint32(b)+88)=base.B2i32(ag==0)
ar=af+1
if ar!=l3{af=ar
goto e
}
a:return
c:p=l2
C=l3
j:as= *_i32(a,uint32(p))
if c!=0{goto k
}
l:at= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=base.B2i32(at==0)
D=C-1
if D!=0{p=p+4
C=D
goto j
}
goto a
k:base.MemoryFill(m,as,int32(0),c)
goto l
d:au= *_i32(a,uint32(l0)+324)
E=b+72
F=c-1
q=o
m:G=q<<2
H=l2+G
av= *_i32(a,uint32(H))
if c!=0{goto n
}
o:e=0
p:aw= *_i32(a,uint32(G+l1))
I=aw+e
J= *_i32(a,uint32(H))
ax= *_i32(a,uint32(b)+88)
if ax!=0{goto q
}
az= *_i32(a,uint32(E+e<<2))
L=J
N=az
O=I
r=1
P=d
r:Q=e<<2
aA= *_i32(a,uint32(b)+20)
aB= *_i32(a,uint32(Q+aA))
aC= *_i32(a,uint32(b)+28)
aD= *_i32(a,uint32(aC+Q))
s=0
h=L
t=N
u=O
R=s
S=s
T=c
U=s
s:aE=int32(*_u8(a,uint32(u)))
v=t+r<<1
aF=int32(*_i16(a,uint32(v)))
V=int32(*_u8(a,uint32(aE+(au+(S+aF+8)>>4))))
W=int32(*_u8(a,uint32(aD+V)))
aG=int32(*_u8(a,uint32(h)))
aH=W+aG
*_u8(a,uint32(h))=uint8(aH)
aI=int32(*_u8(a,uint32(W+aB)))
i=V-aI
aJ=i*3+U
*_u16(a,uint32(t))=uint16(aJ)
X=i*5+R
Y=T-1
if Y!=0{h=h+r
t=v
u=u+P
R=i
S=i*7
T=Y
U=X
goto s
}
*_u16(a,uint32(v))=uint16(X)
Z=e+1
if Z!=d{e=Z
goto p
}
aK= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=base.B2i32(aK==0)
aa=q+1
if aa!=l3{q=aa
goto m
}
goto a
n:base.MemoryFill(m,av,int32(0),c)
goto o
q:K=2
ay= *_i32(a,uint32(E+e<<(uint(K)%32)))
L=J+F
N=ay+c<<1+K
O=I+F*d
r= -1
P=0-d
goto r
f:w=0
if ae==w{goto t
}
aj=w
u:y=ab+aj<<2
ak=j
v:aP= *_i32(a,uint32(y))
aQ=0
*_u16(a,uint32(aP+2))=uint16(aQ)
al=ak-1
if al!=0{y=y+4
ak=al
goto v
}
goto b
t:f=ac
ah=w
w:aL= *_i32(a,uint32(f-12))
k=2
l=0
*_u16(a,uint32(aL+k))=uint16(l)
aM= *_i32(a,uint32(f-8))
*_u16(a,uint32(aM+k))=uint16(l)
ai=4
aN= *_i32(a,uint32(f-ai))
*_u16(a,uint32(aN+k))=uint16(l)
aO= *_i32(a,uint32(f))
*_u16(a,uint32(aO+k))=uint16(l)
x=ah+ai
if ad!=x{f=f+16
ah=x
goto w
}
if j==0{goto b
}
aj=x
goto u
g:g=ac
am=z
x:aR= *_i32(a,uint32(g-12))
n=0
*_u16(a,uint32(aR))=uint16(n)
aS= *_i32(a,uint32(g-8))
*_u16(a,uint32(aS))=uint16(n)
an=4
aT= *_i32(a,uint32(g-an))
*_u16(a,uint32(aT))=uint16(n)
aU= *_i32(a,uint32(g))
*_u16(a,uint32(aU))=uint16(n)
A=am+an
if ad!=A{g=g+16
am=A
goto x
}
if j==0{goto b
}
ao=A
goto h
}
func Fn30689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,b,h,q,r,s,aD,aE,aF,t,aG,I,u,J,K,L int32
var aH,aI,N,aJ,O,P,Q,v,R,S,c,e,f,T,U,w int32
var V,W,X,Y,Z,aa,ab,ac,aK,g,aL,x,i,d,aM,ad int32
var ae,af,aN,ag,aO,ah,aP,aQ,ai,aj,aR,ak,aS,aT,al,am int32
var an,ao,aU,ap,aq,j,aV,aW,aX,k,y,aY,l,aZ,n,a0 int32
var z,A,ar,as,at,au,av,o,B,aw,C,D,ax,p,ay,az int32
var aA,E,aB,F,G,aC int32
H=0
if H<l3{goto a
}
b:return
c:o= *_i32(a,uint32(b)+40)
if l3!=1{goto d
}
E=o
e:aB= *_i32(a,uint32(b)+36)
if E!=0{goto f
}
F=aB
g:G=0
*_u16(a,uint32(F)+4)=uint16(G)
*_i32(a,uint32(F))=G
aC=base.B2i32(E==G)
h: *_i32(a,uint32(b)+40)=aC
return
a:b= *_i32(a,uint32(l0)+460)
h= *_i32(a,uint32(l0)+112)
q=h*6
if h==0{goto c
}
r= *_i32(a,uint32(l0)+324)
s= *_i32(a,uint32(l0)+136)
aD= *_i32(a,uint32(s)+8)
aE= *_i32(a,uint32(s)+4)
aF= *_i32(a,uint32(s))
t= *_i32(a,uint32(b)+44)
aG= *_i32(a,uint32(b)+28)
I=h-1
u=H
i:J=u<<2
K= *_i32(a,uint32(l2+J))
L= *_i32(a,uint32(l1+J))
aH= *_i32(a,uint32(b)+40)
if aH!=0{goto j
}
N=1
aJ= *_i32(a,uint32(b)+36)
O=L
P=N
Q=K
v=3
R=N
S=aJ
k: *_i32(a,uint32(b)+40)=P
c=0
e=O
f=S
T=c
U=c
w=Q
V=c
W=c
X=c
Y=c
Z=c
aa=c
ab=c
ac=h
l:aK=int32(*_u8(a,uint32(e)))
g=f+v<<1
aL=int32(*_i16(a,uint32(g)))
x=8
i=4
d=2
aM= *_i32(a,uint32(t+(V+aL+x)>>(uint(i)%32)<<(uint(d)%32)))
ad=int32(*_u8(a,uint32(aK+(r+aM))))
ae=3
af=int32(uint32(ad)>>(uint(ae)%32))
aN= *_i32(a,uint32(aG+af<<(uint(d)%32)))
ag=1
aO=int32(*_u8(a,uint32(e+ag)))
ah=g+d
aP=int32(*_i16(a,uint32(ah)))
aQ= *_i32(a,uint32(t+(T+aP+x)>>(uint(i)%32)<<(uint(d)%32)))
ai=int32(*_u8(a,uint32(aO+(r+aQ))))
aj=int32(uint32(ai)>>(uint(d)%32))
aR=int32(*_u8(a,uint32(e+d)))
ak=g+i
aS=int32(*_i16(a,uint32(ak)))
aT= *_i32(a,uint32(t+(U+aS+x)>>(uint(i)%32)<<(uint(d)%32)))
al=int32(*_u8(a,uint32(aR+(r+aT))))
am=int32(uint32(al)>>(uint(ae)%32))
an=aN+aj<<6+am<<(uint(ag)%32)
ao=int32(*_u16(a,uint32(an)))
if ao!=0{goto m
}
Fn30693(m,l0,af,aj,am)
a=m.M
aU=int32(*_u16(a,uint32(an)))
ap=aU
n:aq=1
j=ap&65535-aq
*_u8(a,uint32(w))=uint8(j)
aV=int32(*_u8(a,uint32(j+aF)))
aW=int32(*_u8(a,uint32(j+aE)))
aX=int32(*_u8(a,uint32(j+aD)))
k=al-aX
y=3
aY=k*y+Y
*_u16(a,uint32(f+4))=uint16(aY)
l=ai-aW
aZ=l*y+X
*_u16(a,uint32(f+2))=uint16(aZ)
n=ad-aV
a0=n*y+W
*_u16(a,uint32(f))=uint16(a0)
z=7
A=5
ar=k*A+ab
as=l*A+aa
at=n*A+Z
au=ac-aq
if au!=0{e=e+v
f=g
T=l*z
U=k*z
w=w+R
V=n*z
W=at
X=as
Y=ar
Z=n
aa=l
ab=k
ac=au
goto l
}
*_u16(a,uint32(g))=uint16(at)
*_u16(a,uint32(ak))=uint16(ar)
*_u16(a,uint32(ah))=uint16(as)
av=u+1
if av!=l3{u=av
goto i
}
goto b
j:aI= *_i32(a,uint32(b)+36)
O=L+I*3
P=0
Q=K+I
v= -3
R= -1
S=aI+q+6
goto k
m:ap=ao
goto n
d:B= *_i32(a,uint32(b)+36)
aw=B+q+6
if o!=0{goto o
}
C=aw
p:if o!=0{goto q
}
D=B
r:ax=l3&2147483646
s:p=0
*_u16(a,uint32(D)+4)=uint16(p)
*_i32(a,uint32(D))=p
*_u16(a,uint32(C)+4)=uint16(p)
*_i32(a,uint32(C))=p
ay=ax-2
if ay!=0{ax=ay
goto s
}
az=0
aA=base.B2i32(o!=az)
if l3&1==az{aC=aA
goto h
}
E=aA
goto e
o:C=B
goto p
q:D=aw
goto r
f:F=aB+q+6
goto g
}
func Fn30931(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,a int32
b=0
if l1<=1935833198{goto b
}
if l1<=1970168942{goto c
}
if l1<=1986228845{goto d
}
if l1<=1986815855{goto e
}
if l1==1986815856{goto f
}
if l1!=2020108148{a=b
goto a
}
return l0+476
a:return a
f:a=l0+316
goto a
g:if l1!=1986294627{a=b
goto a
}
return l0+314
h:return l0+326
i:return l0+328
j:return l0+312
k:return l0+502
l:return l0+500
m:return l0+414
n:return l0+416
o:return l0+408
p:return l0+412
q:return l0+406
r:return l0+410
s:return l0+400
t:return l0+404
u:return l0+398
v:return l0+402
w:return l0+460
x:return l0+234
y:return l0+236
z:if l1!=1751347046{a=b
goto a
}
return l0+238
A:return l0+466
B:return l0+464
C:return l0+478
D:w=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(w)<11{a=b
goto a
}
x= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return x+36
E:u=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(u)<10{a=b
goto a
}
v= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return v+32
F:s=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(s)<9{a=b
goto a
}
t= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return t+28
G:q=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(q)<8{a=b
goto a
}
r= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return r+24
H:o=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(o)<7{a=b
goto a
}
p= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return p+20
I:l=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(l)<6{a=b
goto a
}
n= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return n+16
J:j=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(j)<5{a=b
goto a
}
k= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return k+12
K:h=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(h)<4{a=b
goto a
}
i= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return i+8
L:f=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(f)<3{a=b
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return g+4
M:d=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+614)))
if uint32(d)<2{a=b
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+616))
return e
b:if l1<=1751346272{goto N
}
if l1<=1751347821{goto O
}
switch l1-1751347822{case 0:goto y
case 1,2,3,4:a=b
goto a
case 5:goto x
default:}
if l1==1751413603{goto w
}
if l1!=1751934832{a=b
goto a
}
return l0+462
N:switch l1-1735618608{case 0:goto M
case 1:goto L
case 2:goto K
case 3:goto J
case 4:goto I
case 5:goto H
case 6:goto G
case 7:goto F
case 8:goto E
case 9:goto D
default:}
if l1==1668311156{goto C
}
if l1!=1751216995{a=b
goto a
}
return l0+458
O:switch l1-1751346273{case 0:goto B
case 1,2:a=b
goto a
case 3:goto A
default:goto z
}
c:if l1<=1936750702{goto P
}
switch l1-1936750703{case 0:goto r
case 1,2,3:a=b
goto a
case 4:goto q
default:}
switch l1-1936750959{case 0:goto p
case 1,2,3:a=b
goto a
case 4:goto o
default:}
switch l1-1937011311{case 0:goto n
default:a=b
goto a
case 4:goto m
}
P:switch l1-1935833199{case 0:goto v
case 1,2,3:a=b
goto a
case 4:goto u
default:}
switch l1-1935833455{case 0:goto t
default:a=b
goto a
case 4:goto s
}
d:switch l1-1970168943{case 0:goto l
case 1,2,3:a=b
goto a
case 4:goto k
default:}
if l1==1986098019{goto j
}
if l1!=1986228070{a=b
goto a
}
return l0+330
e:switch l1-1986228846{case 0:goto i
case 1,2,3,4:a=b
goto a
case 5:goto h
default:goto g
}
}
func Fn31029(m*base.Module,l0 int32){a:=m.M
var z,A,B,C,t,D,E,b,c,l,d,F,G,H,I,J int32
var n,e,K,L,N,O,P,o,f,Q,R,S,T,U,p,g int32
var V,W,X,Y,Z,aa,q,r,u,ab,ac,v,ad,ae,af,ag int32
var w,ah,ai,aj,ak,al,am,an,ao,ap,s,aq,ar,as,at,au int32
var av,aw,ax,ay,az,x,aA,aB,aC,aD,aE,aF,aG,aH,y,aI int32
var aJ,aK int32
var h,i,j,k int64
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
m.G0=B-32
if l0!=0{goto d
}
e:aK=m.G0
m.G0=aK+32
return
c:base.Wasm_trap_unreachable()
for{}
d:C= *_i32(a,uint32(l0)+100)
t= *_i32(a,uint32(l0)+580)
if t!=0{goto f
}
g:b= *_i32(a,uint32(l0)+760)
if b!=0{goto h
}
i:y= *_i32(a,uint32(l0)+588)
if y!=0{goto j
}
b: *_i32(a,uint32(l0)+784)=0
goto e
f:D= *_i32(a,uint32(t)+12)
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E==0{goto g
}
a:return
h:c= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+108)
if l!=0{goto k
}
l:n= *_i32(a,uint32(b)+1240)
if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+36)
if o!=0{goto o
}
p:p= *_i32(a,uint32(b)+1204)
if p!=0{goto q
}
r:aa= *_i32(a,uint32(b)+2020)
if aa!=0{goto s
}
t: *_i32(a,uint32(b)+152)=0
*_i64(a,uint32(b)+144)=0
ag= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(ag)+28)
ah= *_i32(a,uint32(b)+1192)
Fn30730(m,w,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i64(a,uint32(b)+1192)=0
aj= *_i32(a,uint32(b)+1188)
Fn30730(m,w,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i64(a,uint32(b)+1180)=0
*_i32(a,uint32(b)+1188)=0
Fn31031(m,b+3108,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn31030(m,c,b+1372)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+3056)
if an!=0{goto u
}
v:s=0
*_i32(a,uint32(b)+3052)=s
*_u8(a,uint32(b)+3048)=uint8(s)
*_i32(a,uint32(b)+3060)=s
aq= *_i32(a,uint32(b)+3088)
Fn30730(m,c,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+3088)=0
as= *_i32(a,uint32(b)+1348)
Fn30730(m,c,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+1348)=0
au= *_i32(a,uint32(b)+1352)
Fn30730(m,c,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+1352)=0
aw= *_i32(a,uint32(b)+1360)
Fn30730(m,c,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+1360)=0
ay= *_i32(a,uint32(b)+1364)
Fn30730(m,c,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+1364)=0
x= *_i32(a,uint32(b)+3104)
if x!=0{goto w
}
x:aE= *_i32(a,uint32(b)+3128)
Fn30730(m,c,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+3128)=0
aG= *_i32(a,uint32(l0)+760)
Fn30730(m,C,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+760)=0
goto i
k:d=b+108
F= *_i32(a,uint32(l)+28)
G= *_i32(a,uint32(b)+140)
if G!=0{goto y
}
z:I= *_i32(a,uint32(b)+136)
Fn30730(m,F,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d)+32)=0
h=0
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
goto l
y:Fn30820(m,l,b+140)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto z
m:e=b+1240
K= *_i32(a,uint32(n)+28)
L= *_i32(a,uint32(b)+1272)
if L!=0{goto A
}
B:O= *_i32(a,uint32(b)+1268)
Fn30730(m,K,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+32)=0
i=0
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
goto n
A:Fn30820(m,n,b+1272)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto B
o:f=b+36
Q= *_i32(a,uint32(o)+28)
R= *_i32(a,uint32(b)+68)
if R!=0{goto C
}
D:T= *_i32(a,uint32(b)+64)
Fn30730(m,Q,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(f)+32)=0
j=0
*_i64(a,uint32(f)+24)=j
*_i64(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=j
*_i64(a,uint32(f))=j
goto p
C:Fn30820(m,o,b+68)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto D
q:g=b+1204
V= *_i32(a,uint32(p)+28)
W= *_i32(a,uint32(b)+1236)
if W!=0{goto E
}
F:Y= *_i32(a,uint32(b)+1232)
Fn30730(m,V,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(g)+32)=0
k=0
*_i64(a,uint32(g)+24)=k
*_i64(a,uint32(g)+16)=k
*_i64(a,uint32(g)+8)=k
*_i64(a,uint32(g))=k
goto r
E:Fn30820(m,p,b+1236)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto F
s:q=b+2024
r=q
u=0
G:ab= *_i32(a,uint32(r))
Fn31030(m,c,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v=u+1
ad= *_i32(a,uint32(b)+2020)
if uint32(v)<uint32(ad){r=r+4
u=v
goto G
}
ae= *_i32(a,uint32(q))
Fn30730(m,c,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(q))=0
goto t
u:ao= *_i32(a,uint32(b)+4)
Fn30820(m,ao,b+3056)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto v
w:aA= *_i32(a,uint32(b)+3100)
m.T0[x].(func(*base.Module,int32))(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+3100)
Fn30730(m,c,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+3100)=0
goto x
j:aI= *_i32(a,uint32(y)+72)
m.T0[aI].(func(*base.Module,int32))(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
goto b
}
func Fn31573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aa,b,ab,ac,E,F,n,x,k,G,H,I,ad,ae,J,o int32
var y,af,K,p,ag,g,c,L,N,ah,q,ai,O,P,Q,R int32
var aj,S,T,ak,U,r,z,al,V,s,am,d,an,ao,ap,aq int32
var ar,W,t,A,as,X,u,at,h,au,B,l,av,i,aw,Y int32
var C,D,ax,Z,v,ay,w,az,aA,e,f,j,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM int32
aa=m.G0
b=aa+ -64
m.G0=b
ab= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=ab
ac= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+4)=ac
E=int32(*_u8(a,uint32(l4)+9))
if E!=0{goto g
}
F=9
h:n=b
x=l4
k=0
G=F
i:H=n+8
I= *_i32(a,uint32(n))
*_i32(a,uint32(H))=I
ad=int32(*_u8(a,uint32(x)))
if ad!=0{goto j
}
c=k
k:L=1
N=G-L
if N!=0{n=n+4
x=x+L
k=c
G=N
goto i
}
if E==0{goto l
}
m:if l5!=0{goto n
}
ap=int32(*_u8(a,uint32(l4)+10))
if ap!=0{goto o
}
au= *_i32(a,uint32(l1))
B=c
l=au
p:av=int32(*_u8(a,uint32(l4)+11))
if av!=0{goto q
}
az= *_i32(a,uint32(l2))
aA= *_i32(a,uint32(b)+44)
e=l
f=az
j=aA
a:aB= *_i32(a,uint32(b)+8)
aC= *_i32(a,uint32(b)+12)
aD= *_i32(a,uint32(b)+16)
aE= *_i32(a,uint32(b)+20)
aF= *_i32(a,uint32(b)+24)
aG= *_i32(a,uint32(b)+28)
Fn31571(m,l3,aB,aC,aD,aE,aF,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto f
}
aI= *_i32(a,uint32(b)+32)
aJ= *_i32(a,uint32(b)+36)
aK= *_i32(a,uint32(b)+40)
Fn31571(m,l3,aI,aJ,aK,j,e,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto f
}
*_i32(a,uint32(l1))=e
aM= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=aM
*_i32(a,uint32(l2))=f
m.G0=b- -64
return
g:F=10
goto h
j:ae= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(l0)+8)
if uint32((ae-J)>>3)<=uint32(k){goto r
}
K=J+k<<3
p= *_i32(a,uint32(K))
ag= *_i32(a,uint32(K)+4)
switch ag-1{case 0:goto s
case 1:goto t
default:g=p
}
b: *_i32(a,uint32(H))=g+I
c=k+1
goto k
r:o=0
y= *_i32(a,uint32(l0)+4)
if y==o{g=o
goto b
}
af= *_i32(a,uint32(y))
if af!=0{g=o
goto b
}
*_i32(a,uint32(y))=130
g=o
goto b
s:g=(p+p>>31- -8192)>>14
goto b
t:g=p<<16
goto b
l:ah= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+44)=ah
goto m
n:q= *_i32(a,uint32(b)+44)
ai= *_i32(a,uint32(l2))
O=q-ai
P=31
Q=O>>(uint(P)%32)
R= *_i32(a,uint32(b)+40)
aj= *_i32(a,uint32(l1))
S=R-aj
T=S>>(uint(P)%32)
ak= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l0)+8)
if uint32((ak-U)>>3)<=uint32(c){goto u
}
V=U+c<<3
s= *_i32(a,uint32(V))
am= *_i32(a,uint32(V)+4)
switch am-1{case 0:goto v
case 1:goto w
default:d=s
}
c:if O^Q-Q<S^T-T{goto x
}
ao= *_i32(a,uint32(l1))
e=ao
f=d+q
j=q
goto a
u:r=0
z= *_i32(a,uint32(l0)+4)
if z==r{d=r
goto c
}
al= *_i32(a,uint32(z))
if al!=0{d=r
goto c
}
*_i32(a,uint32(z))=130
d=r
goto c
v:d=(s+s>>31- -8192)>>14
goto c
w:d=s<<16
goto c
x:an= *_i32(a,uint32(l2))
e=d+R
f=an
j=q
goto a
o:aq= *_i32(a,uint32(b)+40)
ar= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(l0)+8)
if uint32((ar-W)>>3)<=uint32(c){goto y
}
X=W+c<<3
u= *_i32(a,uint32(X))
at= *_i32(a,uint32(X)+4)
switch at-1{case 0:goto z
case 1:goto A
default:h=u
}
d:B=c+1
l=h+aq
goto p
y:t=0
A= *_i32(a,uint32(l0)+4)
if A==t{h=t
goto d
}
as= *_i32(a,uint32(A))
if as!=0{h=t
goto d
}
*_i32(a,uint32(A))=130
h=t
goto d
z:h=(u+u>>31- -8192)>>14
goto d
A:h=u<<16
goto d
q:i= *_i32(a,uint32(b)+44)
aw= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l0)+8)
if uint32((aw-Y)>>3)<=uint32(B){goto B
}
Z=Y+B<<3
v= *_i32(a,uint32(Z))
ay= *_i32(a,uint32(Z)+4)
switch ay-1{case 0:goto C
case 1:goto D
default:w=v
}
e:e=l
f=w+i
j=i
goto a
B:C=0
D= *_i32(a,uint32(l0)+4)
if D==C{w=C
goto e
}
ax= *_i32(a,uint32(D))
if ax!=0{w=C
goto e
}
*_i32(a,uint32(D))=130
e=l
f=i
j=i
goto a
C:w=(v+v>>31- -8192)>>14
goto e
D:e=l
f=v<<16+i
j=i
goto a
f:return
}
func Fn33092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 int32)int32{a:=m.M
var C,ce,b,cf,cg,ch,D,ci,cj,ck,cl,cm,aP,cn,aQ,c int32
var co,aR,cp,cq,cr,i,O,cs,E,P,e,Q,o,ct,d,F int32
var cu,aS,cv,cw,cx,cy,aT,aU,cz,R,S,cA,T,U,cB,p int32
var aV,V,aW,cC,W,G,aX,aY,X,aZ,a0,a1,j,cD,a2,Y int32
var cE,q,cF,Z,aa,a3,a4,ab,a5,ac,a6,a7,a8,a9,ba,r int32
var bb,bc,ad,bd,ae,af,cG,H,cH,ag,ah,cI,s,be,ai,bf int32
var cJ,aj,I,ak,bg,bh,bi,k,cK,bj,al,cL,t,cM,am,an int32
var bk,bl,ao,bm,ap,bn,bo,bp,bq,br,u,bs,bt,cN,cO,cP int32
var cQ,cR,cS,cT,J,bu,aq,ar,cU,K,cV,as,at,cW,v,bv int32
var au,bw,cX,av,L,aw,bx,by,bz,l,cY,bA,ax,cZ,w,c0 int32
var ay,az,bB,bC,aA,bD,aB,bE,bF,bG,bH,bI,x,bJ,bK,c1 int32
var y,c2,aC,aD,c3,aE,c4,bL,z,bM,aF,bN,c5,aG,N,bO int32
var bP,aH,bQ,bR,bS,n,c6,bT,aI,c7,A,c8,aJ,aK,bU,bV int32
var aL,bW,aM,bX,bY,bZ,b0,b1,B,b2,aN,b3,f,g,h,b4 int32
var b5,b6,b7,aO,c9,da,db,dc,b8 int32
var dd,b9,ca,cb,de,cc,cd float64
_,_,_,_=cQ,cS,c9,db
C=0
ce=m.G0
b=ce-208
m.G0=b
cf= *_i32(a,uint32(l5))
if cf<=C{goto i
}
b8=C
j:m.G0=b+208
return b8
i:cg= *_i32(a,uint32(l0)+80)
ch= *_i32(a,uint32(l0)+76)
D=ch+l1<<4
ci= *_i32(a,uint32(D))
if ci&-2==12{goto k
}
aP=l1
cb=float64(0)
l:cn=2
*_u16(a,uint32(b)+148)=uint16(cn)
aQ=26254004
*_i32(a,uint32(b)+144)=aQ
*_i32(a,uint32(b)+76)=25874064
c=b+80
co=8
*_u16(a,uint32(c)+4)=uint16(co)
*_i32(a,uint32(c))=aQ
aR= *_i32(a,uint32(b+76))
if aR==0{goto m
}
cq=168
*_i32(a,uint32(c)+16)=aR
*_u16(a,uint32(c)+4)=uint16(cq)
*_i32(a,uint32(c)+12)=5
n:cr= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+8)=cr
i=l0+8
O=b+86
cs= *_i32(a,uint32(l0)+76)
E=aP
P=cs
e=C
Q=C
o:o=P+E<<4
ct= *_i32(a,uint32(o))
if ct==6{goto p
}
d=E+1
F=P+d<<4
cu= *_i32(a,uint32(F))
if cu&-2==12{goto q
}
aT=1
if Q!=0{f=d
g=e
h=aT
goto a
}
aU=int32(*_u16(a,uint32(c)+4))
if aU&1!=0{goto r
}
R= *_i32(a,uint32(o)+4)
S=int32(*_u16(a,uint32(o)+8))
cA= *_i32(a,uint32(c)+16)
T=base.I32_extend16_s(aU)
if T&2!=0{goto s
}
U=cA
t:cB= *_i32(a,uint32(c)+8)
if T<0{goto u
}
p=T>>5
v:aV=0
if aV<p{goto w
}
V=aV
x:aW=int32(*_u16(a,uint32(i)+4))
if aW&1!=0{r=255
goto c
}
cC= *_i32(a,uint32(i)+8)
W=base.I32_extend16_s(aW)
if W<0{goto y
}
G=W>>5
z:if R<G{goto A
}
aX=G
B:aY=0
if aY<=R{goto C
}
X=aY
D:aZ=G-X
if S<aZ{goto E
}
a0=aZ
F:a1=0
if a1<=S{goto G
}
j=a1
H:if U==0{goto I
}
cD= *_i32(a,uint32(i)+16)
a2=p&(p>>31)<<1
Y=U+a2
if V<0{goto J
}
q=V
K:cF=base.B2i32(j<q)
Z=base.B2i32(q<j)-cF
if j<q{goto L
}
aa=q
M:if aa<=0{r=Z
goto c
}
if W&2!=0{goto N
}
a3=cD
O:a4=X<<1+a3
if a4==Y{r=Z
goto c
}
ab=a4
a5=aa+1
ac=Y
P:a6=int32(*_u16(a,uint32(ab)))
a7=int32(*_u16(a,uint32(ac)))
if a6==a7{goto Q
}
r=int32(uint32(a6-a7)>>15)|1
c:bb=base.I32_extend8_s(r)
R:bc=bb
S:if bc==0{goto T
}
bt=int32(*_u16(a,uint32(b)+148))
if 31<uint32(bt){y=bt
goto g
}
cN= *_i32(a,uint32(l2))
cO= *_i32(a,uint32(cN)+8)
m.T0[cO].(func(*base.Module,int32,int32,int32,float64,int32))(m,b+12,l2,l3,base.F64_sub(l4,cb),l5)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
cQ=Fn35529(m,b+144,b+12)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
cS=Fn35521(m,b+12)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
J=int32(*_i16(a,uint32(b)+148))
if e==0{y=J
goto g
}
bu=int32(*_u16(a,uint32(c)+4))
if bu&1!=0{goto U
}
aq=b+144
ar=0
cU= *_i32(a,uint32(b)+152)
if J<ar{goto V
}
K=J>>5
W:cV= *_i32(a,uint32(c)+16)
as=base.I32_extend16_s(bu)
if as&2!=0{goto X
}
at=cV
Y:cW= *_i32(a,uint32(c)+8)
if as<0{goto Z
}
v=as>>5
aa:bv=0
if bv<v{goto ab
}
au=bv
ac:bw=int32(*_u16(a,uint32(aq)+4))
if bw&1!=0{x=255
goto d
}
cX= *_i32(a,uint32(aq)+8)
av=base.I32_extend16_s(bw)
if av<0{goto ad
}
L=av>>5
ae:if ar<L{goto af
}
aw=L
ag:bx=L-aw
if K<bx{goto ah
}
by=bx
ai:bz=0
if bz<=K{goto aj
}
l=bz
ak:if at==0{goto al
}
cY= *_i32(a,uint32(aq)+16)
bA=v&(v>>31)<<1
ax=at+bA
if au<0{goto am
}
w=au
an:c0=base.B2i32(l<w)
ay=base.B2i32(w<l)-c0
if l<w{goto ao
}
az=w
ap:if az<=0{x=ay
goto d
}
if av&2!=0{goto aq
}
bB=cY
ar:bC=aw<<1+bB
if bC==ax{x=ay
goto d
}
aA=bC
bD=az+1
aB=ax
as:bE=int32(*_u16(a,uint32(aA)))
bF=int32(*_u16(a,uint32(aB)))
if bE==bF{goto at
}
x=int32(uint32(bE-bF)>>15)|1
d:bJ=base.I32_extend8_s(x)
au:bK=bJ
av:if bK==0{f=d
g=e
h=aT
goto a
}
c1=int32(*_u16(a,uint32(b)+148))
y=c1
g:if y&1!=0{goto aw
}
aC= *_i32(a,uint32(o)+4)
aD=int32(*_u16(a,uint32(o)+8))
c3= *_i32(a,uint32(b)+160)
if y&2!=0{goto ax
}
aE=c3
ay:c4= *_i32(a,uint32(b)+152)
bL=base.I32_extend16_s(y)
if bL<0{goto az
}
z=bL>>5
aA:bM=0
if bM<z{goto aB
}
aF=bM
aC:bN=int32(*_u16(a,uint32(i)+4))
if bN&1!=0{B=255
goto e
}
c5= *_i32(a,uint32(i)+8)
aG=base.I32_extend16_s(bN)
if aG<0{goto aD
}
N=aG>>5
aE:if aC<N{goto aF
}
bO=N
aG:bP=0
if bP<=aC{goto aH
}
aH=bP
aI:bQ=N-aH
if aD<bQ{goto aJ
}
bR=bQ
aK:bS=0
if bS<=aD{goto aL
}
n=bS
aM:if aE==0{goto aN
}
c6= *_i32(a,uint32(i)+16)
bT=z&(z>>31)<<1
aI=aE+bT
if aF<0{goto aO
}
A=aF
aP:c8=base.B2i32(n<A)
aJ=base.B2i32(A<n)-c8
if n<A{goto aQ
}
aK=A
aR:if aK<=0{B=aJ
goto e
}
if aG&2!=0{goto aS
}
bU=c6
aT:bV=aH<<1+bU
if bV==aI{B=aJ
goto e
}
aL=bV
bW=aK+1
aM=aI
aU:bX=int32(*_u16(a,uint32(aL)))
bY=int32(*_u16(a,uint32(aM)))
if bX==bY{goto aV
}
B=int32(uint32(bX-bY)>>15)|1
e:b2=base.I32_extend8_s(B)
aW:aN=b2
aX:if aN!=0{goto aY
}
b3=d
aZ:f=d
g=b3
h=base.B2i32(aN==0)
a:b4= *_i32(a,uint32(l0)+76)
b5= *_i32(a,uint32(b4+f<<4)+12)
if f<b5{goto a0
}
b6=f
a1:b7=b6+1
if b7<cg{E=b7
P=b4
e=g
Q=h
goto o
}
aO=g
h:c9=Fn35521(m,c)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
db=Fn35521(m,b+144)
a=m.M
dc=m.ExcPending
if dc!=0{goto b
}
b8=aO
goto j
k:cj= *_i32(a,uint32(D))
switch cj-12{case 0:goto a2
case 1:goto a3
default:b9=float64(-1.23456789e+08)
}
a4:ca=b9
a5:aP=l1+1
cb=ca
goto l
a3:cl= *_i32(a,uint32(l0)+88)
cm=int32(*_i16(a,uint32(D)+10))
dd= *_f64(a,uint32(cl+cm<<3))
b9=dd
goto a4
a2:ck=int32(*_i16(a,uint32(D)+10))
ca=base.F64_convert_i32_s(ck)
goto a5
m:cp=2
*_u16(a,uint32(c)+4)=uint16(cp)
goto n
p:aO=e
goto h
q:aS=E+2
cv= *_i32(a,uint32(F))
switch cv-12{case 0:goto a6
case 1:goto a7
default:cc=float64(-1.23456789e+08)
}
a8:cd=cc
a9:if base.F64_ne(cd,l4)!=0{f=aS
g=e
h=Q
goto a
}
aO=aS
goto h
a7:cx= *_i32(a,uint32(l0)+88)
cy=int32(*_i16(a,uint32(F)+10))
de= *_f64(a,uint32(cx+cy<<3))
cc=de
goto a8
a6:cw=int32(*_i16(a,uint32(F)+10))
cd=base.F64_convert_i32_s(cw)
goto a9
r:cz=int32(*_u8(a,uint32(l0)+12))
bc=(cz^ -1)&1
goto S
s:U=O
goto t
u:p=cB
goto v
w:V=p
goto x
y:G=cC
goto z
A:aX=R
goto B
C:X=aX
goto D
E:a0=S
goto F
G:j=a0
goto H
I:bb=base.I32_extend8_s(base.B2i32(j!=0))
goto R
J:cE=Fn35766(m,Y+a2)
a=m.M
q=cE
goto K
L:aa=j
goto M
N:a3=l0+14
goto O
Q:a8=2
a9=1
ba=a5-a9
if a9<ba{ab=ab+a8
a5=ba
ac=ac+a8
goto P
}
r=Z
goto c
T:if e!=0{f=d
g=e
h=0
goto a
}
ad=int32(*_i16(a,uint32(b)+148))
bd=int32(*_u16(a,uint32(c)+4))
if bd&1!=0{goto ba
}
ae=b+144
af=0
cG= *_i32(a,uint32(b)+152)
if ad<af{goto bb
}
H=ad>>5
bc:cH= *_i32(a,uint32(c)+16)
ag=base.I32_extend16_s(bd)
if ag&2!=0{goto bd
}
ah=cH
be:cI= *_i32(a,uint32(c)+8)
if ag<0{goto bf
}
s=ag>>5
bg:be=0
if be<s{goto bh
}
ai=be
bi:bf=int32(*_u16(a,uint32(ae)+4))
if bf&1!=0{u=255
goto f
}
cJ= *_i32(a,uint32(ae)+8)
aj=base.I32_extend16_s(bf)
if aj<0{goto bj
}
I=aj>>5
bk:if af<I{goto bl
}
ak=I
bm:bg=I-ak
if H<bg{goto bn
}
bh=bg
bo:bi=0
if bi<=H{goto bp
}
k=bi
bq:if ah==0{goto br
}
cK= *_i32(a,uint32(ae)+16)
bj=s&(s>>31)<<1
al=ah+bj
if ai<0{goto bs
}
t=ai
bt:cM=base.B2i32(k<t)
am=base.B2i32(t<k)-cM
if k<t{goto bu
}
an=t
bv:if an<=0{u=am
goto f
}
if aj&2!=0{goto bw
}
bk=cK
bx:bl=ak<<1+bk
if bl==al{u=am
goto f
}
ao=bl
bm=an+1
ap=al
by:bn=int32(*_u16(a,uint32(ao)))
bo=int32(*_u16(a,uint32(ap)))
if bn==bo{goto bz
}
u=int32(uint32(bn-bo)>>15)|1
f:bs=base.I32_extend8_s(u)
bA:f=d
g=d
h=base.B2i32(bs==0)
goto a
ba:f=d
g=d
h=base.B2i32((ad^-1)&1==0)
goto a
bb:H=cG
goto bc
bd:ah=O
goto be
bf:s=cI
goto bg
bh:ai=s
goto bi
bj:I=cJ
goto bk
bl:ak=af
goto bm
bn:bh=H
goto bo
bp:k=bh
goto bq
br:bs=base.I32_extend8_s(base.B2i32(k!=0))
goto bA
bs:cL=Fn35766(m,al+bj)
a=m.M
t=cL
goto bt
bu:an=k
goto bv
bw:bk=b+150
goto bx
bz:bp=2
bq=1
br=bm-bq
if bq<br{ao=ao+bp
bm=br
ap=ap+bp
goto by
}
u=am
goto f
b:return 0
U:bK=(J^ -1)&1
goto av
V:K=cU
goto W
X:at=O
goto Y
Z:v=cW
goto aa
ab:au=v
goto ac
ad:L=cX
goto ae
af:aw=ar
goto ag
ah:by=K
goto ai
aj:l=by
goto ak
al:bJ=base.I32_extend8_s(base.B2i32(l!=0))
goto au
am:cZ=Fn35766(m,ax+bA)
a=m.M
w=cZ
goto an
ao:az=l
goto ap
aq:bB=b+150
goto ar
at:bG=2
bH=1
bI=bD-bH
if bH<bI{aA=aA+bG
bD=bI
aB=aB+bG
goto as
}
x=ay
goto d
aw:c2=int32(*_u8(a,uint32(l0)+12))
aN=(c2^ -1)&1
goto aX
ax:aE=b+150
goto ay
az:z=c4
goto aA
aB:aF=z
goto aC
aD:N=c5
goto aE
aF:bO=aC
goto aG
aH:aH=bO
goto aI
aJ:bR=aD
goto aK
aL:n=bR
goto aM
aN:b2=base.I32_extend8_s(base.B2i32(n!=0))
goto aW
aO:c7=Fn35766(m,aI+bT)
a=m.M
A=c7
goto aP
aQ:aK=n
goto aR
aS:bU=l0+14
goto aT
aV:bZ=2
b0=1
b1=bW-b0
if b0<b1{aL=aL+bZ
bW=b1
aM=aM+bZ
goto aU
}
B=aJ
goto e
aY:b3=e
goto aZ
a0:b6=b5
goto a1
}
func Fn33803(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,ak,b,al,am,c,g,an,F,ao,G,h,H,I,u,i int32
var v,k,J,w,K,L,l,n,N,O,ap,aq,ar,as,x,P int32
var at,o,au,Q,av,R,aw,ax,ay,az,aA,aB,aC,S,aD,aE int32
var aF,aG,aH,d,aI,p,aJ,T,U,V,W,y,aK,X,z,Y int32
var A,q,aL,B,r,aM,Z,aN,aO,aa,ab,C,aP,aQ,ac,ad int32
var D,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,ae,a4 int32
var a5,a6,a7,af,ag,E,ah,a8,a9,ba,bb,bc,bd,s,e,ai int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,aj,bp,bq,br,bs int32
var t,bt,f int32
var bu,bv,bw int64
_,_,_,_,_,_,_=ar,aB,aS,aU,a9,bb,bj
j=0
ak=m.G0
b=ak-112
m.G0=b
al= *_i32(a,uint32(l1))
if j<al{f=j
goto b
}
am= *_i32(a,uint32(l0)+124)
c=l0+80
g=Fn35660(m,am,c,0,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
F= *_i32(a,uint32(l1))
if F==2{goto m
}
if 0<F{t=j
goto d
}
*_i32(a,uint32(l0)+128)=g
S=0
if l1==S{goto n
}
aD= *_i32(a,uint32(l1))
if aD<=0{goto o
}
p:d=0
c:aI= *_i32(a,uint32(l1))
if 0<aI{f=j
goto b
}
p=l0+8
aJ=int32(*_u8(a,uint32(p)+4))
switch aJ{case 0:z=9844351
goto e
case 1:goto q
case 2:goto r
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+112
return f
a:return 0
d:if g==0{f=t
goto b
}
Fn35641(m,g)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=t
goto b
s:aj= *_i32(a,uint32(l0)+4)
bp= *_i32(a,uint32(aj)+8)
*_i32(a,uint32(aj)+8)=bp+1
bq= *_i32(a,uint32(l0)+4)
br=Fn33807(m,l0+8,bq,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
t=br
goto d
m:ao=Fn37997(m,c)
a=m.M
G=1
*_u8(a,uint32(l0)+116)=uint8(G)
*_i32(a,uint32(l1))= -127
h= *_i32(a,uint32(l0)+112)
if h&G!=0{goto f
}
if ao<7{goto f
}
H=8833407
I=int32(*_u8(a,uint32(c)))
if I==0{goto t
}
u=l0+81
i=H
v=5
k=I
u:J=int32(*_u8(a,uint32(i)))
if k!=J{l=i
n=k
goto g
}
if J==0{l=i
n=k
goto g
}
if v==0{l=i
n=k
goto g
}
w=1
K=i+w
L=int32(*_u8(a,uint32(u)))
if L!=0{u=u+w
i=K
v=v-w
k=L
goto u
}
l=K
n=0
g:N=l
O=n
v:ap=int32(*_u8(a,uint32(N)))
if O-ap!=0{goto f
}
aq=0
*_u8(a,uint32(l0)+86)=uint8(aq)
*_i32(a,uint32(l0)+112)=h|1
j:x=b- -64
P=8733193
*_i32(a,uint32(x))=P
at=Fn37997(m,P)
a=m.M
*_i32(a,uint32(x)+4)=at
o=b+28
*_i32(a,uint32(o))=c
if c==0{goto w
}
au=Fn37997(m,c)
a=m.M
*_i32(a,uint32(o)+4)=au
x:bv= *_i64(a,uint32(x))
*_i64(a,uint32(b)+16)=bv
bw= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=bw
Q=l0+44
Fn34422(m,Q,b+16,b+8,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
R=0
*_u8(a,uint32(b)+72)=uint8(R)
*_i32(a,uint32(b)+68)=R
*_i32(a,uint32(b)+64)=25888124
aw=Fn34402(m,b+76,Q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+28)=0
ay= *_i32(a,uint32(l0))
Fn31671(m,ay,b- -64,l0,b+28,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+64)=25888124
aA= *_i32(a,uint32(b)+28)
aB=Fn34397(m,aw)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
t=aA
goto d
f:if h&2==0{goto y
}
if h&4!=0{goto s
}
*_i32(a,uint32(l0)+112)=h|4
bu= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(c))=bu
as=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
*_u8(a,uint32(c)+8)=uint8(as)
goto j
t:N=H
O=0
goto v
y: *_i32(a,uint32(l0)+112)=h|2
ar=Fn37985(m,c,l0+96)
a=m.M
goto j
w: *_i32(a,uint32(o)+4)=0
goto x
n:d=0
goto c
o:if g==0{goto z
}
switch S{case 0:goto A
case 1:goto B
default:}
*_i32(a,uint32(l1))=1
goto p
z: *_i32(a,uint32(l1))=1
d=0
goto c
B:aG= *_i32(a,uint32(g)+12)
aH= *_i32(a,uint32(aG))
d=aH
goto c
A:aE= *_i32(a,uint32(g)+4)
aF= *_i32(a,uint32(aE))
d=aF
goto c
k:A=0
q=Fn34401(m,b- -64,d,A,A,A)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
B=0
r=Fn34401(m,b+28,Y,B,B,B)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Z=9844351
aN=int32(*_u8(a,uint32(r)+4))
switch aN{case 0:C=Z
goto h
case 1:goto C
case 2:goto D
default:}
E:base.Wasm_trap_unreachable()
for{}
e:Y=z
goto k
q:z=l0+27
goto e
r:T= *_i32(a,uint32(p)+28)
U= *_i32(a,uint32(T)+8)
if U!=0{z=U
goto e
}
V=9844351
W= *_i32(a,uint32(T)+4)
if W!=0{goto F
}
y=V
G:aK=int32(*_u8(a,uint32(y)))
if aK==64{goto H
}
X=y
I:Y=X
goto k
F:y=W
goto G
H:X=V
goto I
J:aS=Fn34397(m,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn34397(m,q)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn37990(m,c,l0+96)
a=m.M
if aW!=0{goto K
}
L:aZ=int32(*_u8(a,uint32(d)))
if aZ!=0{goto M
}
N:a1=Fn37990(m,c,8999800)
a=m.M
if a1!=0{goto l
}
a2=int32(*_u8(a,uint32(l0)+116))
if a2!=0{goto O
}
P:a3= *_i32(a,uint32(l1))
if a3<=0{goto Q
}
af=0
R:f=af
goto b
i:aR=Fn37990(m,C,D)
a=m.M
goto J
S:D=q+19
goto i
h:aP=int32(*_u8(a,uint32(q)+4))
switch aP{case 0:D=Z
goto i
case 1:goto S
case 2:goto T
default:goto E
}
C:C=r+19
goto h
D:aO= *_i32(a,uint32(r)+28)
aa= *_i32(a,uint32(aO)+4)
if aa!=0{goto U
}
ab=9844351
V:C=ab
goto h
U:ab=aa
goto V
T:aQ= *_i32(a,uint32(q)+28)
ac= *_i32(a,uint32(aQ)+4)
if ac!=0{goto W
}
ad=9844351
X:D=ad
goto i
W:ad=ac
goto X
K:Fn33806(m,p,8733193,c,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l1))
if 0<aY{f=j
goto b
}
goto L
l:ag=l0+44
E=0
ah=Fn34401(m,b- -64,d,E,E,E)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn34405(m,ag,ah)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn34397(m,ah)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if base.B2i32(aR==0)==0{goto Y
}
bn=Fn33804(m,l0,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
f=bn
goto b
M:a0=Fn37990(m,d,8476035)
a=m.M
if a0!=0{goto l
}
goto N
O: *_i32(a,uint32(l1))= -127
goto P
Q:ae= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(ae)+8)
*_i32(a,uint32(ae)+8)=a4+1
a5= *_i32(a,uint32(l0)+4)
a6=Fn33807(m,l0+8,a5,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
af=a6
goto R
Y:Fn33806(m,ag,8733193,c,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
s=m.G0
e=s+ -64
m.G0=e
ai=0
*_u8(a,uint32(e)+24)=uint8(ai)
*_i32(a,uint32(e)+20)=ai
*_i32(a,uint32(e)+16)=25888124
be=Fn34402(m,s+-36,l0+44)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(e)+12)=0
bg= *_i32(a,uint32(l0))
Fn31671(m,bg,s+-48,l0,s+-52,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(e)+16)=25888124
bi= *_i32(a,uint32(e)+12)
bj=Fn34397(m,be)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
m.G0=e- -64
bl=Fn33807(m,p,bi,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
f=bl
goto b
}
func Fn34694(m*base.Module,l0 int32)int32{a:=m.M
var h,i,ai,j,d,t,b,aj,ak,k,l,u,al,H,v,am int32
var I,an,J,K,w,L,N,x,y,O,z,ao,n,ap,o,P int32
var aq,ar,as,Q,c,at,au,p,q,A,av,R,B,aw,S,ax int32
var T,U,C,V,W,D,E,X,Y,F,ay,Z,aa,f,az,ab int32
var ac,ad,aA,G,aB,aC,ae,r,aD,af,ag,e,s,g,ah int32
h=l0+536
i= *_i32(a,uint32(l0)+12)
ai=int32(*_u16(a,uint32(h+i<<1)))
j=l0+24
d= *_i32(a,uint32(j+i<<2))
t= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(t)+244)
aj= *_i32(a,uint32(b)+32)
if aj<=d{goto a
}
ak= *_i32(a,uint32(b)+28)
if d<ak{goto a
}
k= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+24)
if l<0{goto e
}
if k<=l{goto e
}
u= *_i32(a,uint32(b)+20)
al= *_i32(a,uint32(u+l<<2))
if d!=al{goto k
}
v=l+1
*_i32(a,uint32(b)+24)=v
if uint32(k)<=uint32(v){goto a
}
am= *_i32(a,uint32(u+v<<2))
y=am
l:O= *_i32(a,uint32(b)+40)
z=(i+1)&127
ao= *_i32(a,uint32(l0)+8)
if z!=ao{e=z
s=O
g=y
goto b
}
*_i32(a,uint32(l0)+8)=(i+7)&127
e=z
s=O
g=y
b: *_i32(a,uint32(l0)+20)=e
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l0)+16)=g
ah=1
*_u16(a,uint32(h+e<<(uint(ah)%32)))=uint16(s)
*_i32(a,uint32(j+e<<2))=g
return ah
f:base.Wasm_trap_unreachable()
for{}
a: *_i32(a,uint32(t)+232)=d
*_i32(a,uint32(b)+24)= -1
n=Fn34678(m,t)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
if n== -1{goto m
}
o= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(o)+236)
aq= *_i32(a,uint32(o)+256)
if aq!=0{goto n
}
Z=o
o:aa= *_i32(a,uint32(l0)+12)
f=(aa+1)&127
az= *_i32(a,uint32(l0)+8)
if f==az{goto p
}
q: *_i32(a,uint32(l0)+20)=f
*_i32(a,uint32(l0)+12)=f
*_i32(a,uint32(l0)+16)=n
*_u16(a,uint32(h+f<<1))=uint16(P)
*_i32(a,uint32(j+f<<2))=n
ab=6
ac=Z
r:ad=Fn34678(m,ac)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
if ad== -1{goto g
}
G= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(G)+256)
if aB!=0{goto g
}
aC= *_i32(a,uint32(G)+236)
ae= *_i32(a,uint32(l0)+12)
r=(ae+1)&127
aD= *_i32(a,uint32(l0)+8)
if r==aD{goto s
}
t: *_i32(a,uint32(l0)+12)=r
af=1
*_u16(a,uint32(h+r<<(uint(af)%32)))=uint16(aC)
*_i32(a,uint32(j+r<<2))=ad
ag=ab-af
if ag!=0{ab=ag
ac=G
goto r
}
g:return 1
h:w=J
L=K
u:N= *_i32(a,uint32(w))
if d<N{y=N
goto l
}
x=L+1
*_i32(a,uint32(b)+24)=x
if x!=k{w=w+4
L=x
goto u
}
base.Wasm_trap_unreachable()
for{}
e:I=0
*_i32(a,uint32(b)+24)=I
if k<=I{goto f
}
an= *_i32(a,uint32(b)+20)
J=an
K=0
goto h
k:H=0
*_i32(a,uint32(b)+24)=H
J=u
K=H
goto h
c:return 0
m:return 0
n:ar= *_i32(a,uint32(o)+244)
Fn34688(m,ar,d,n,ai,P)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
Q= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(Q)+244)
at= *_i32(a,uint32(c)+32)
if at<=d{goto d
}
au= *_i32(a,uint32(c)+28)
if d<au{goto d
}
p= *_i32(a,uint32(c)+8)
q= *_i32(a,uint32(c)+24)
if q<0{goto i
}
if p<=q{goto i
}
A= *_i32(a,uint32(c)+20)
av= *_i32(a,uint32(A+q<<2))
if d!=av{goto v
}
B=q+1
*_i32(a,uint32(c)+24)=B
if uint32(p)<=uint32(B){goto d
}
aw= *_i32(a,uint32(A+B<<2))
E=aw
w:X= *_i32(a,uint32(c)+40)
Y= *_i32(a,uint32(l0)+12)
F=(Y+1)&127
ay= *_i32(a,uint32(l0)+8)
if F!=ay{e=F
s=X
g=E
goto b
}
*_i32(a,uint32(l0)+8)=(Y+7)&127
e=F
s=X
g=E
goto b
d: *_i32(a,uint32(c)+24)= -1
Z=Q
goto o
j:C=T
V=U
x:W= *_i32(a,uint32(C))
if d<W{E=W
goto w
}
D=V+1
*_i32(a,uint32(c)+24)=D
if D!=p{C=C+4
V=D
goto x
}
base.Wasm_trap_unreachable()
for{}
i:S=0
*_i32(a,uint32(c)+24)=S
if p<=S{goto f
}
ax= *_i32(a,uint32(c)+20)
T=ax
U=0
goto j
v:R=0
*_i32(a,uint32(c)+24)=R
T=A
U=R
goto j
p: *_i32(a,uint32(l0)+8)=(aa+7)&127
goto q
s: *_i32(a,uint32(l0)+8)=(ae+7)&127
goto t
}
func Fn35122(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,aa,ab,n,c,ac,C,h,D,E,F,b,x,o,f,i int32
var d,ad,G,H,ae,I,e,p,t,u,af,g,ag,J,ah,y int32
var q,K,L,N,O,ai,aj,z,P,Q,ak,R,S,A,T,r int32
var v,U,V,al,s,W,X,am,B,Y,Z,j,k,l int32
_=af
w= *_i32(a,uint32(l0)+12)
aa= *_i32(a,uint32(l0)+8)
ab=m.G0
n=ab-16
c= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(c)+24)
C= *_i32(a,uint32(c)+56)
h= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+16)
if uint32(D)<uint32(h){goto i
}
E=0
j:if E!=0{goto k
}
F=0
l:b=D
x=F
o=C
f=aa
d:if x==0{goto m
}
if uint32(w)<=uint32(f){goto e
}
if o&1024!=0{goto f
}
I=int32(*_u16(a,uint32(f)))
if I&64512!=56320{goto f
}
e=o<<10+I-56613888
p=f+2
g:t=3
u=h-b
af=base.B2i32(t<u)
if t<u{goto n
}
g=n+12
o:if 65535<e{goto p
}
y=2
q=n+14
K=int32(uint32(e)>>12)| -32
q: *_u8(a,uint32(g))=uint8(K)
L=y+g
N=63
O=128
ai=e&N|O
*_u8(a,uint32(L))=uint8(ai)
aj=int32(uint32(e)>>6)&N|O
*_u8(a,uint32(L-1))=uint8(aj)
if b!=g{goto r
}
j=b+y+1
k=e
l=p
a:b=j
x=0
o=k
f=l
goto d
i:E=C
goto j
k: *_i32(a,uint32(c)+56)=0
F=1
goto l
p:if t<u{goto s
}
J=n+12
t:ah=int32(uint32(e)>>12)&63|128
*_u8(a,uint32(J)+1)=uint8(ah)
y=t
q=n+15
K=int32(uint32(e)>>18)| -16
goto q
b:if uint32(w)<=uint32(f){goto c
}
if uint32(b)<uint32(h){goto c
}
ag= *_i32(a,uint32(l1))
if 0<ag{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+16)=b
return
e: *_i32(a,uint32(c)+56)=o
goto b
f: *_i32(a,uint32(l1))=12
goto e
m:if uint32(w)<=uint32(f){goto b
}
if uint32(h)<=uint32(b){goto b
}
i=f+2
d=int32(*_u16(a,uint32(f)))
if uint32(d)<=127{goto u
}
if uint32(d)<=2047{goto v
}
if ac==26239276{e=d
p=i
goto g
}
if d&63488!=55296{e=d
p=i
goto g
}
x=1
o=d
f=i
goto d
u: *_u8(a,uint32(b))=uint8(d)
j=b+1
k=d
l=i
goto a
v:ad=int32(uint32(d)>>6)|192
*_u8(a,uint32(b))=uint8(ad)
G=d&63| -128
H=b+1
if!(uint32(H)<uint32(h)){*_u8(a,uint32(c)+76)=uint8(G)
ae=1
*_u8(a,uint32(c)+63)=uint8(ae)
*_i32(a,uint32(l1))=15
j=H
k=d
l=i
goto a
}
*_u8(a,uint32(b)+1)=uint8(G)
j=b+2
k=d
l=i
goto a
n:g=b
goto o
s:J=b
goto t
h:j=Z
k=e
l=p
goto a
w:r=A
v=T
x:U=int32(*_u8(a,uint32(v)))
if uint32(r)<uint32(h){goto y
}
V=int32(*_i8(a,uint32(c)+63))
al=V+1
*_u8(a,uint32(c)+63)=uint8(al)
*_u8(a,uint32(V+z))=uint8(U)
*_i32(a,uint32(l1))=15
s=r
z:W=int32(*_u8(a,uint32(v+1)))
if uint32(h)<=uint32(s){goto A
}
*_u8(a,uint32(s))=uint8(W)
B=s+1
B:Y=v+2
if uint32(Y)<=uint32(q){r=B
v=Y
goto x
}
Z=B
goto h
r:if uint32(q)<uint32(g){j=b
k=e
l=p
goto a
}
z=c+76
if(g+q)&1!=0{goto C
}
P=int32(*_u8(a,uint32(g)))
if uint32(h)<=uint32(b){goto D
}
*_u8(a,uint32(b))=uint8(P)
R=b+1
E:if 3<u{goto F
}
S=n+12
G:A=R
T=S+1
H:if g!=q{goto w
}
Z=A
goto h
C:A=b
T=g
goto H
D:Q=int32(*_i8(a,uint32(c)+63))
ak=Q+1
*_u8(a,uint32(c)+63)=uint8(ak)
*_u8(a,uint32(Q+z))=uint8(P)
*_i32(a,uint32(l1))=15
R=b
goto E
F:S=b
goto G
y: *_u8(a,uint32(r))=uint8(U)
s=r+1
goto z
A:X=int32(*_i8(a,uint32(c)+63))
am=X+1
*_u8(a,uint32(c)+63)=uint8(am)
*_u8(a,uint32(X+z))=uint8(W)
*_i32(a,uint32(l1))=15
B=s
goto B
}
func Fn35154(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,P,C,Q,R,h,S,j,T,u,D,b,g,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,v,w,E,aj int32
var F,x,ak,c,d,al,am,an,G,ao,ap,aq,k,i,l,n int32
var o,p,y,z,ar,H,I,as,at,au,q,r,av,aw,ax,ay int32
var az,s,J,A,aA,K,L,aB,aC,aD,aE,aF,aG,N,aH,e int32
var f,aI,aJ,O,aK,aL,B int32
t= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+8)
Q=P-C
R= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+16)
S=(R-h)>>1
if Q<S{goto d
}
j=S
e:if j<8{goto f
}
T=int32(uint32(j)>>3)
u=T
D=0
b=C
g:g=D+h
U=int32(*_u8(a,uint32(b)))
*_u16(a,uint32(g))=uint16(U)
V=2
W=int32(*_u8(a,uint32(b+1)))
*_u16(a,uint32(g+V))=uint16(W)
X=4
Y=int32(*_u8(a,uint32(b+V)))
*_u16(a,uint32(g+X))=uint16(Y)
Z=6
aa=int32(*_u8(a,uint32(b+3)))
*_u16(a,uint32(g+Z))=uint16(aa)
ab=int32(*_u8(a,uint32(b+X)))
*_u16(a,uint32(g+8))=uint16(ab)
ac=int32(*_u8(a,uint32(b+5)))
*_u16(a,uint32(g+10))=uint16(ac)
ad=int32(*_u8(a,uint32(b+Z)))
*_u16(a,uint32(g+12))=uint16(ad)
ae=int32(*_u8(a,uint32(b+7)))
*_u16(a,uint32(g+14))=uint16(ae)
if base.I32_extend8_s(ae|(ad|(ac|(ab|(aa|(Y|(U|W)))))))<0{ai=u
v=g
w=b
goto h
}
af=D+16
ag=b+8
ah=1
if ah<u{u=u-ah
D=af
b=ag
goto g
}
ai=0
v=af+h
w=ag
h:E=T-ai
aj=E<<3
F=j-aj
x=0
if t==x{goto i
}
ak=h+aj<<1
if E<=0{k=x
i=t
l=v
n=w
o=ak
p=F
goto a
}
c=x
d=t
al=E+1
j: *_i32(a,uint32(d))=c
*_i32(a,uint32(d+28))=c+7
*_i32(a,uint32(d+24))=c+6
*_i32(a,uint32(d+20))=c+5
am=4
*_i32(a,uint32(d+16))=c+am
*_i32(a,uint32(d+12))=c+3
an=8
*_i32(a,uint32(d+an))=c+2
G=1
*_i32(a,uint32(d+am))=c+G
ao=c+an
ap=d+32
aq=al-G
if uint32(G)<uint32(aq){c=ao
d=ap
al=aq
goto j
}
k=ao
i=ap
l=v
n=w
o=ak
p=F
a:if 0<p{goto k
}
q=l
r=n
l:if uint32(P)<=uint32(r){s=q
J=r
goto c
}
if uint32(q)<uint32(R){s=q
J=r
goto c
}
ax=15
ay=q
az=r
m: *_i32(a,uint32(l1))=ax
s=ay
J=az
c:if i==0{goto n
}
if s==o{B=i
goto b
}
A=(s-o)>>1
aA=A&7
if aA==0{goto o
}
K=k
L=i
aB=aA
p: *_i32(a,uint32(L))=K
aC=L+4
aD=1
aE=K+aD
aF=aB-aD
if aF!=0{K=aE
L=aC
aB=aF
goto p
}
aG=aE
N=aC
aH=A& -8
q:if uint32(A)<8{B=N
goto b
}
e=aG
f=N
aI=aH
r: *_i32(a,uint32(f))=e
*_i32(a,uint32(f+28))=e+7
*_i32(a,uint32(f+24))=e+6
*_i32(a,uint32(f+20))=e+5
aJ=4
*_i32(a,uint32(f+16))=e+aJ
*_i32(a,uint32(f+12))=e+3
O=8
*_i32(a,uint32(f+O))=e+2
*_i32(a,uint32(f+aJ))=e+1
aK=f+32
aL=aI-O
if aL!=0{e=e+O
f=aK
aI=aL
goto r
}
B=aK
b: *_i32(a,uint32(l0)+24)=B
*_i32(a,uint32(l0)+16)=s
*_i32(a,uint32(l0)+8)=J
return
d:j=Q
goto e
f:k=0
i=t
l=h
n=C
o=h
p=j
goto a
i:k=x
i=0
l=v
n=w
o=h
p=F
goto a
s:av= *_i32(a,uint32(l0)+4)
aw=1
*_u8(a,uint32(av)+36)=uint8(aw)
*_u8(a,uint32(av)+37)=uint8(H)
ax=12
ay=y
az=z+aw
goto m
k:y=l
z=n
ar=p+1
t:H=int32(*_i8(a,uint32(z)))
if H<0{goto s
}
I=1
as=z+I
*_u16(a,uint32(y))=uint16(H)
at=y+2
au=ar-I
if I<au{y=at
z=as
ar=au
goto t
}
q=at
r=as
goto l
n:B=0
goto b
o:aG=k
N=i
aH=A
goto q
}
func Fn35296(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,aj,g,ak,al,am,b,d,h,L,c,l,o,p,an,y int32
var N,O,n,q,P,z,Q,e,R,S,T,i,A,r,U,s int32
var V,t,W,X,ao,Y,u,ap,Z,aa,f,aq,v,B,ab,w int32
var ar,ac,ad,ae,C,D,E,af,as,ag,F,G,H,j,I,at int32
var k,J,au,av,aw,ax,ay,ah,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,ai,x int32
_=aq
K=0
aj=m.G0
g=aj-1008
m.G0=g
ak= *_i32(a,uint32(l3))
if K<ak{goto d
}
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(l0)+4)
b=al
d=K
h=am
i:if h==0{H=b
j=d
goto f
}
L=0
c=L
l=L-b
o=b
j:p=c+b
an=int32(*_u8(a,uint32(p)))
if an==32{goto k
}
O=5
if d==25{x=O
goto b
}
n=h-c
q=Fn37982(m,p,61,n)
a=m.M
P=Fn37982(m,p,59,n)
a=m.M
if q==0{goto c
}
z=q-b
if z+1==c{goto c
}
Q=P-b-c
if P!=0{goto l
}
e= -1
m:R=c^ -1
if uint32(e)<=uint32(R+z){goto c
}
S=z-c
if 24<uint32(S){x=O
goto b
}
T=0
i=g+d*40
A=o
r=T
U=l+q
n:s=int32(*_i8(a,uint32(A)))
if s!=32{goto o
}
t=r
p:W=1
X=U-W
if X!=0{A=A+W
r=t
U=X
goto n
}
ao=0
*_u8(a,uint32(t+i))=uint8(ao)
*_i32(a,uint32(i)+28)=t
Y=S+1
if uint32(n)<=uint32(Y){f=Y
goto g
}
u=q+1
q:ap=int32(*_u8(a,uint32(u+(b+(T-b)))))
if ap==32{goto r
}
f=u+l
g:if h-f==c{goto c
}
if f==e{x=3
goto b
}
*_i32(a,uint32(i)+32)=f+b+c
aq=base.B2i32(e== -1)
if e== -1{goto s
}
v=Q
t:B=v-f
if v==f{C=B
goto h
}
ab=0-f
w=v
u:ar=int32(*_u8(a,uint32(w+o-1)))
if ar==32{goto v
}
ad=w+ab
if ad!=0{goto w
}
ae=B
x:C=ae
h:if e== -1{goto y
}
D=R+(h-e)
z: *_i32(a,uint32(i)+36)=C
if 0<d{goto A
}
B:F=d+1
C:if e== -1{goto D
}
G=b+e+c+1
E:if D!=0{b=G
d=F
h=D
goto i
}
H=G
j=F
f: *_i32(a,uint32(l0))=H
I=0
Fn34868(m,g,j,40,22858,I,I,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if j<=0{goto d
}
k=g
J=I
F:au= *_i32(a,uint32(k+28))
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(av)+8)
m.T0[aw].(func(*base.Module,int32,int32,int32))(m,l1,k,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(ay)+8)
if l2!=0{goto G
}
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,l1,26244705,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e:ai=J+1
if j!=ai{k=k+40
J=ai
goto F
}
d:m.G0=g+1008
return
b: *_i32(a,uint32(l3))=x
*_i32(a,uint32(l0))=p
goto d
c:x=3
goto b
k:y=1
N=c+y
if h!=N{c=N
l=l-y
o=o+y
goto j
}
H=b
j=d
goto f
l:e=Q
goto m
o:if uint32((s-65)&255)<26{goto H
}
V=s
I: *_u8(a,uint32(r+i))=uint8(V)
t=r+1
goto p
H:V=s|32
goto I
r:Z=u+1
aa=l+Z
if uint32(aa)<uint32(n){u=Z
goto q
}
f=aa
goto g
s:v=n
goto t
v:ac=w-1
if ab+ac!=0{w=ac
goto u
}
C=B
goto h
w:ae=ad
goto x
y:D=0
goto z
A:E=g
af=d
J:as=Fn37990(m,E,i)
a=m.M
if as==0{F=d
goto C
}
ag=af-1
if ag!=0{E=E+40
af=ag
goto J
}
goto B
D:G=0
goto E
a:return
G:m.T0[ah].(func(*base.Module,int32,int32,int32))(m,l1,9359020,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(k+32))
aB= *_i32(a,uint32(k+36))
aC= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(aC)+8)
m.T0[aD].(func(*base.Module,int32,int32,int32))(m,l1,aA,aB)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if j-1<=J{goto e
}
aF= *_i32(a,uint32(l1))
aG= *_i32(a,uint32(aF)+8)
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,l1,9360477,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto e
goto e
}
func Fn35452(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,am,b,an,ao,ap,k,o,aq,ar,I,as,at,J,au,av int32
var g,e,h,K,s,L,t,N,u,p,v,w,O,P,aw,x int32
var y,ax,Q,l,R,ay,S,az,aA,aB,aC,z,q,aD,T,aE int32
var aF,aG,aH,A,B,U,aI,V,W,r,aJ,X,aK,aL,aM,aN int32
var Y,C,Z,aO,n,aP,aQ,aR,aa,D,aS,aT,aU,c,aV,ab int32
var ac,i,aW,E,F,aX,G,ad,d,ae,af,ag,f,H,aY,ah int32
var ai,aZ,aj,ak,a0,a1,a2,al,a3,a4,a5,a6,a7 int32
_,_,_,_,_,_,_=ao,au,aA,aF,aL,aQ,a1
j=0
am=m.G0
b=am-16
m.G0=b
an=91
*_u16(a,uint32(b)+14)=uint16(an)
ao=Fn35502(m,l1,b+14,j,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
o=k& -2
if k<4{g=j
e=o
goto c
}
if k!=o{g=j
e=o
goto c
}
aq= *_i32(a,uint32(l0)+8)
ar= *_i32(a,uint32(aq))
if ar!=0{g=j
e=o
goto c
}
I= *_i32(a,uint32(l0)+44)
if I==0{goto e
}
as= *_i32(a,uint32(I)+4)
if as==0{goto e
}
g=j
e=k
c:if g<e{goto h
}
i:Z= *_i32(a,uint32(l0)+44)
if Z==0{goto f
}
aO= *_i32(a,uint32(Z)+4)
if aO<=0{goto f
}
n=0
j:aP=123
*_u16(a,uint32(b)+14)=uint16(aP)
aQ=Fn35502(m,l1,b+14,0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aa= *_i32(a,uint32(l0)+44)
D=0
if n<D{c=D
goto g
}
aS= *_i32(a,uint32(aa)+4)
if aS<=n{c=D
goto g
}
aT= *_i32(a,uint32(aa)+12)
aU= *_i32(a,uint32(aT+n<<2))
c=aU
g:aV= *_i32(a,uint32(c)+8)
ab=int32(*_i16(a,uint32(c)+4))
if ab<0{goto k
}
ac=ab>>5
l:if 0<ac{goto m
}
n:a0=125
*_u16(a,uint32(b)+14)=uint16(a0)
a1=Fn35502(m,l1,b+14,0,1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
al=n+1
a3= *_i32(a,uint32(l0)+44)
a4= *_i32(a,uint32(a3)+4)
if al<a4{n=al
goto j
}
f:a5=93
*_u16(a,uint32(b)+14)=uint16(a5)
a6=Fn35502(m,l1,b+14,0,1)
a=m.M
a7=m.ExcPending
if a7==0{m.G0=b+16
return a6
}
a:return 0
e:at=94
*_u16(a,uint32(b)+14)=uint16(at)
J=1
au=Fn35502(m,l1,b+14,0,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g=J
e=k-1
goto c
h:h=g
o:K= *_i32(a,uint32(l0)+8)
s=h<<2
L=K+s
t= *_i32(a,uint32(L+4))
if uint32(t-55297)<=1023{goto p
}
q= *_i32(a,uint32(L))
Fn35450(m,l1,q,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
T=t-1
if T!=q{goto q
}
r:C=h+2
s:if C<e{h=C
goto o
}
goto i
d:if h<w{goto t
}
u:C=A
goto s
v:A=w
goto d
p:N=s+8
u=N+K
p=h
v=N
w:w=p+2
if e<=w{goto v
}
O=8
P=p+2
aw= *_i32(a,uint32(u))
if aw<56320{u=u+O
p=P
v=v+O
goto w
}
x=v
y=P
x:ax= *_i32(a,uint32(l0)+8)
Q=ax+x
l= *_i32(a,uint32(Q))
if 57343<l{A=y
goto d
}
R= *_i32(a,uint32(Q+4))
Fn35450(m,l1,l,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
S=R-1
if S!=l{goto y
}
z:z=y+2
if z<e{x=x+8
y=z
goto x
}
A=z
goto d
y:if base.B2i32(l==R-2)&base.B2i32(l!=56319)==0{goto A
}
B:Fn35450(m,l1,S,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto z
A:az=45
*_u16(a,uint32(b)+14)=uint16(az)
aA=Fn35502(m,l1,b+14,0,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto B
q:if base.B2i32(q==t-2)&base.B2i32(q!=56319)==0{goto C
}
D:Fn35450(m,l1,T,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto r
C:aE=45
*_u16(a,uint32(b)+14)=uint16(aE)
aF=Fn35502(m,l1,b+14,0,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto D
t:B=s
U=h-2
E:aI= *_i32(a,uint32(l0)+8)
V=aI+B
W= *_i32(a,uint32(V+4))
r= *_i32(a,uint32(V))
Fn35450(m,l1,r,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
X=W-1
if X!=r{goto F
}
G:Y=U+2
if Y<p{B=B+8
U=Y
goto E
}
goto u
F:if base.B2i32(r==W-2)&base.B2i32(r!=56319)==0{goto H
}
I:Fn35450(m,l1,X,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto G
H:aK=45
*_u16(a,uint32(b)+14)=uint16(aK)
aL=Fn35502(m,l1,b+14,0,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto I
k:ac=aV
goto l
m:i=0
J:aW= *_i32(a,uint32(c)+8)
E=int32(*_i16(a,uint32(c)+4))
if E<0{goto K
}
F=E>>5
L:if uint32(F)<=uint32(i){f=65535
goto b
}
aX= *_i32(a,uint32(c)+16)
if E&2!=0{goto M
}
G=aX
N:ad=G+i<<1
d=int32(*_u16(a,uint32(ad)))
if d&63488!=55296{f=d
goto b
}
if d&1024==0{goto O
}
if i<=0{f=d
goto b
}
ag=int32(*_u16(a,uint32(ad-2)))
if ag&64512!=55296{f=d
goto b
}
f=d+ag<<10-56613888
b:H=f
P:Fn35450(m,l1,H,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if uint32(H)<65536{goto Q
}
ah=2
R:ai=ah+i
aZ= *_i32(a,uint32(c)+8)
aj=int32(*_i16(a,uint32(c)+4))
if aj<0{goto S
}
ak=aj>>5
T:if ai<ak{i=ai
goto J
}
goto n
K:F=aW
goto L
M:G=c+6
goto N
O:ae=i+1
if ae==F{f=d
goto b
}
af=int32(*_u16(a,uint32(G+ae<<1)))
if af&64512!=56320{f=d
goto b
}
H=d<<10+af-56613888
goto P
Q:ah=1
goto R
S:ak=aZ
goto T
}
func Fn35502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var V,W,X,c,s,e,o,t,Y,u,Z,b,g,aa,v,f int32
var ab,w,ac,ad,ae,p,h,af,x,i,ag,y,ah,z,ai,aj int32
var A,ak,al,B,j,am,C,D,E,an,ao,ap,F,aq,G,q int32
var ar,as,H,at,au,I,J,K,av,aw,ax,ay,L,az,aA,N int32
var aB,aC,k,O,P,Q,R,aD,aE,aF,l,aG,S,T,U,aH int32
var n,r,aI,aJ,d int32
_,_=ar,aB
V=m.G0
W=m.G4
if V-W<65536{goto j
}
X=m.G0
c=X-80
m.G0=c
if l1==0{d=l0
goto a
}
if l3==0{d=l0
goto a
}
s=int32(*_u16(a,uint32(l0)+4))
if s&17!=0{d=l0
goto a
}
e=l1+l2<<1
if l3<0{goto k
}
b=l3
g=s
l:aa= *_i32(a,uint32(l0)+8)
v=base.I32_extend16_s(g)
if v<0{goto m
}
f=v>>5
n:if g&25!=0{goto d
}
ab= *_i32(a,uint32(l0)+12)
if g&2!=0{goto o
}
w=ab
p:if w-f<b{goto d
}
if g&4!=0{goto q
}
p=g
r:h=f+b
*_i32(a,uint32(c)+76)=h
if 4<b{l=p
goto f
}
af= *_i32(a,uint32(l0)+16)
if p&2!=0{goto s
}
x=af
t:i=f<<1+x
ag=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(i))=uint16(ag)
if b<2{goto e
}
y=2
ah=int32(*_u16(a,uint32(e)+2))
*_u16(a,uint32(i+y))=uint16(ah)
if b==y{goto e
}
z=4
ai=int32(*_u16(a,uint32(e)+4))
*_u16(a,uint32(i+z))=uint16(ai)
if b!=z{goto e
}
aj=int32(*_u16(a,uint32(e)+6))
*_u16(a,uint32(i+6))=uint16(aj)
e:A=int32(*_u16(a,uint32(l0)+4))
if h<=1023{goto u
}
*_i32(a,uint32(l0)+8)=h
al=A|65504
*_u16(a,uint32(l0)+4)=uint16(al)
d=l0
a:m.G0=c+80
return d
j:base.Wasm_trap_unreachable()
for{}
k:o=0
v:t=o+2
Y=int32(*_u16(a,uint32(e+o)))
if Y!=0{o=t
goto v
}
u=(t-2)>>1
if u==0{d=l0
goto a
}
Z=int32(*_u16(a,uint32(l0)+4))
b=u
g=Z
goto l
m:f=aa
goto n
f:if b<=0{n=l
goto g
}
aG= *_i32(a,uint32(l0)+16)
if l&2!=0{goto w
}
S=aG
x:T=f<<1+S
if e==T{n=l
goto g
}
U=b<<1
if U!=0{goto y
}
z:aH=int32(*_u16(a,uint32(l0)+4))
n=aH
g:r= *_i32(a,uint32(c)+76)
if r<=1023{goto A
}
*_i32(a,uint32(l0)+8)=r
aJ=n|65504
*_u16(a,uint32(l0)+4)=uint16(aJ)
d=l0
goto a
d:B=f+b
*_i32(a,uint32(c+76))=B
j=int32(*_u16(a,uint32(l0)+4))
if base.B2i32(b<0)^base.B2i32(B<f)!=0{goto B
}
if j&25!=0{goto c
}
F= *_i32(a,uint32(l0)+16)
if j&4!=0{goto C
}
G=1
D:if G==0{goto c
}
if j&2!=0{goto E
}
q=F
F:if uint32(e+b<<1)<=uint32(q){goto c
}
if uint32(q+f<<1)<=uint32(e){goto c
}
ar=Fn35508(m,c+12,e,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
H=int32(*_u16(a,uint32(c)+16))
if H&1!=0{goto G
}
ay= *_i32(a,uint32(c)+28)
if H&2!=0{goto H
}
L=ay
I:az=Fn35502(m,l0,L,0,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
N=az
J:aB=Fn35521(m,c+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
d=N
goto a
o:w=29
goto p
q:ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(ac-4))
if ad!=1{goto d
}
ae=int32(*_u16(a,uint32(l0)+4))
p=ae
goto r
s:x=l0+6
goto t
u:ak=A&31|h<<5
*_u16(a,uint32(l0)+4)=uint16(ak)
d=l0
goto a
B:if j&4==0{goto h
}
am= *_i32(a,uint32(l0)+16)
C=am-4
D= *_i32(a,uint32(C))
E=1
*_i32(a,uint32(C))=D-E
if D!=E{goto h
}
an= *_i32(a,uint32(l0)+16)
Fn34280(m,an-4)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
h:ap=1
*_u16(a,uint32(l0)+4)=uint16(ap)
*_i64(a,uint32(l0)+12)=0
d=l0
goto a
b:return 0
c:k= *_i32(a,uint32(c)+76)
O=2147483637
P=k>>2+128
if O-k<P{goto K
}
Q=k+P
L:R=0
aD=Fn35509(m,l0,k,Q,1,R,R)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD==0{d=l0
goto a
}
aF=int32(*_u16(a,uint32(l0)+4))
l=aF
goto f
C:aq= *_i32(a,uint32(F-4))
G=base.B2i32(aq==1)
goto D
E:q=l0+6
goto F
G:at=int32(*_u8(a,uint32(l0)+4))
if at&4==0{goto i
}
au= *_i32(a,uint32(l0)+16)
I=au-4
J= *_i32(a,uint32(I))
K=1
*_i32(a,uint32(I))=J-K
if J!=K{goto i
}
av= *_i32(a,uint32(l0)+16)
Fn34280(m,av-4)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
i:ax=1
*_u16(a,uint32(l0)+4)=uint16(ax)
*_i64(a,uint32(l0)+12)=0
N=l0
goto J
H:L=c+18
goto I
K:Q=O
goto L
w:S=l0+6
goto x
y:base.MemoryCopy(m,T,e,U)
goto z
A:aI=n&31|r<<5
*_u16(a,uint32(l0)+4)=uint16(aI)
d=l0
goto a
}
func Fn35508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
_=c
b=2
*_u16(a,uint32(l0)+4)=uint16(b)
*_i32(a,uint32(l0))=26254004
c=Fn35502(m,l0,l1,0,l2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return l0
}
func Fn36525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,ag,d,H,ah,ai,g,u,I,v,w,J,K,p,h,x int32
var aj,e,L,f,b,c,ak,N,O,y,P,Q,al,z,am,k int32
var A,R,an,S,T,U,V,W,q,ao,X,Y,ap,r,i,j int32
var B,Z,aq,aa,ar,C,as,l,n,D,at,ab,au,s,ac,ad int32
var ae,af,E,F,G,o int32
t=0
ag=m.G0
d=ag-32
m.G0=d
H= *_i32(a,uint32(l2)+4)
if H== -2{goto k
}
*_i32(a,uint32(d))=H
ah= *_i32(a,uint32(l2))
ai=int32(*_i8(a,uint32(ah)))
g=int32(*_i8(a,uint32(ai)+uint32(_consts[82])))
if g== -62{goto c
}
u=76
I=u-g
if u<=I{goto l
}
v=I
m:w=0-g
if v<=w&(g>>31){goto c
}
J=0
if J<g{goto n
}
K=J
o:p=K
h=t
p:x=p+w
if x==1{e=h
goto g
}
aj=int32(*_i8(a,uint32(p)+uint32(_consts[83])))
if x!=aj{e=h
goto g
}
if h==4{goto q
}
*_i32(a,uint32(d|4+h<<2))=x
e=h+1
g:L=p+1
if w+L<v{p=L
h=e
goto p
}
switch e+2{case 0:o=e
goto b
default:case 2:goto c
}
f=e+1
switch e+3{case 0:o=f
goto b
default:b=f
c=8644740
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
}
a:ak=Fn37997(m,c)
a=m.M
N=1
O=ak-b<<(uint(N)%32)+N
if 0<b{goto w
}
q=O
x:ao= *_i32(a,uint32(l0))
if ao<q{goto y
}
ap= *_i32(a,uint32(l1))
r=c
i=ap
j=0
z:B=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(i))=uint8(B)
if B!=37{goto A
}
aq=int32(*_u8(a,uint32(r)+1))
if aq!=115{goto h
}
if b<=j{goto h
}
aa=2
ar= *_i32(a,uint32(j<<(uint(aa)%32)+d))
C= *_i32(a,uint32(ar<<(uint(aa)%32))+uint32(_consts[84]))
as=int32(*_u8(a,uint32(C)))
if as!=34{goto d
}
l=0
n=C
B:D=int32(*_u8(a,uint32(n)+1))
if D!=92{goto C
}
at=int32(*_u8(a,uint32(n)+2))
if at!=92{goto d
}
ab=n+2
D: *_u8(a,uint32(l+i))=uint8(D)
l=l+1
n=ab
goto B
b:m.G0=d+32
return o
k:b=t
c=8644740
goto a
c: *_i32(a,uint32(d)+4)= -2
b=1
c=8619023
goto a
l:v=u
goto m
n:K=g
goto o
q:b=1
c=8619023
goto a
v:b=f
c=8613552
goto a
u:b=f
c=8613612
goto a
t:b=f
c=8613666
goto a
s:b=f
c=8616789
goto a
r:b=f
c=8619023
goto a
w:y=t
P=O
E:Q=2
al= *_i32(a,uint32(d+y<<(uint(Q)%32)))
z= *_i32(a,uint32(al<<(uint(Q)%32))+uint32(_consts[84]))
am=int32(*_u8(a,uint32(z)))
if am!=34{goto e
}
k=z
A=0
F:R=int32(*_u8(a,uint32(k)+1))
if R!=92{goto G
}
an=int32(*_u8(a,uint32(k)+2))
if an!=92{goto e
}
S=k+2
H:k=S
A=A+1
goto F
I:q=V
goto x
i:V=U+P
W=y+1
if W!=b{y=W
P=V
goto E
}
goto I
e:T=Fn37997(m,z)
a=m.M
if 0<=T{U=T
goto i
}
o= -2
goto b
G:switch R-34{case 0:U=A
goto i
default:S=k+1
goto H
case 5,10:goto e
}
y:X=q<<1
if X<q{goto J
}
Y=X
K: *_i32(a,uint32(l0))=Y
o= -1
goto b
J:Y=2147483647
goto K
f:r=G+r
i=E+i
j=F
goto z
A:Z=1
if B!=0{E=Z
F=j
G=Z
goto f
}
o=0
goto b
h:af=1
E=af
F=j
G=af
goto f
j:E=ae
F=j+1
G=2
goto f
d:s=0
L:ac=int32(*_u8(a,uint32(s+C)))
*_u8(a,uint32(s+i))=uint8(ac)
ad=s+1
if ac!=0{s=ad
goto L
}
ae=ad-1
goto j
M:au=0
*_u8(a,uint32(l+i))=uint8(au)
ae=l
goto j
C:switch D-34{case 0:goto M
default:ab=n+1
goto D
case 5,10:goto d
}
}
func Fn36564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var J,b,n,K,o,L,N,O,P,Q,R,c,f,p,S,q int32
var T,U,V,W,X,Y,Z,r,aa,s,ab,t,u,v,ac,ad int32
var w,ae,x,af,h,y,i,z,ag,A,B,ah,C,ai,D,j int32
var aj,ak,E,al,am,an,ao,F,G,ap,H,aq,I,k,ar,as int32
var at,au,av,aw,d,ax,ay,l,az,aA,aB,e int32
var g int64
J=m.G0
b=J-416
m.G0=b
*_i32(a,uint32(b)+376)=l4
*_i32(a,uint32(b)+380)=l3
n=Fn36487(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
switch n{case 0,15,21,22,23,24,25,32,42:goto f
default:e=n
}
b:m.G0=b+416
return e
f:o=Fn36506(m,l0,b+380,b+376,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
switch o{case 0,15,21,22,23,24,25,32,42:goto g
default:}
N=Fn36462(m,l0,o,9389912)
a=m.M
O=m.ExcPending
if O==0{e=N
goto b
}
a:return 0
g:P=Fn36478(m,l0,l1,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if l0==0{goto h
}
R= *_i32(a,uint32(l0)+40)
c=R+P*16800
i:f= *_i32(a,uint32(b)+376)
p= *_i32(a,uint32(b)+380)
S=int32(*_u8(a,uint32(l0)+1))
if S&2!=0{goto j
}
*_i64(a,uint32(b))=l5
E=Fn37958(m,b+384,22,9012998,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if 23<=uint32(E){goto k
}
*_i32(a,uint32(b)+28)=6
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+24)=9605961
ao= *_i32(a,uint32(c)+128)
F= *_i32(a,uint32(ao)+544)
if F!=0{goto l
}
G=0
m: *_i32(a,uint32(b)+32)=G
ap= *_i32(a,uint32(c)+128)
H= *_i32(a,uint32(ap)+544)
if H==0{goto n
}
aq= *_i32(a,uint32(H)+4)
I=aq
o: *_i32(a,uint32(b)+60)=2
*_i32(a,uint32(b)+56)=9836296
*_i32(a,uint32(b)+52)=E
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+36)=I
*_i32(a,uint32(b)+48)=b+384
k=Fn36455(m,c,b+16,6,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 43<=uint32(k){goto d
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4402406522881))>>(uint(base.I64_extend_i32_u(k))%64)))&1==0{goto d
}
as=int32(*_u8(a,uint32(k)+uint32(_consts[85])))
d=as
c:switch d{case 0,15,21,22,23,24,25,32,42:goto p
default:}
ax=Fn36458(m,c,d,9364636,8654063,52)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e=ax
goto b
h:c=0
goto i
p:l=Fn36535(m,c,b+16,350,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l&-17==0{e=l
goto b
}
aA=Fn36458(m,c,l,9430445,8904062,37)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e=aA
goto b
e:av=Fn36461(m,c,5,9421717)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=av
goto c
j:g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
q=b+16
T= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=T+1
U=128
*_u8(a,uint32(q))=uint8(U)
V=int32(*_u16(a,uint32(c)+28))
W=Fn2321(m,V)
a=m.M
*_i32(a,uint32(q)+12)=W
X=4
*_u8(a,uint32(b)+20)=uint8(X)
Y=28
*_u8(a,uint32(b)+17)=uint8(Y)
Z= *_i32(a,uint32(c)+128)
r= *_i32(a,uint32(Z)+544)
if r==0{goto q
}
aa= *_i32(a,uint32(r)+4)
s=aa
r:ab=0
*_u8(a,uint32(b)+21)=uint8(ab)
t=65535
u=(s+f)&t
v=8
ac=(u<<(uint(v)%32)|int32(uint32(u)>>(uint(v)%32)))&t
*_u16(a,uint32(b)+18)=uint16(ac)
ad= *_i32(a,uint32(c)+128)
w= *_i32(a,uint32(ad)+544)
if w==0{goto s
}
ae= *_i32(a,uint32(w)+4)
x=ae
t:af=int32(*_u8(a,uint32(b)+20))
h=x+f+af
y=8
*_i32(a,uint32(b)+24)=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(h,y)
i=base.I32_wrap_i64(l5)
z=8
*_i32(a,uint32(b)+40)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(z)%32))^base.I32_rotr(i,z)
*_i32(a,uint32(b)+396)=28
*_i64(a,uint32(b)+384)=0
*_i32(a,uint32(b)+392)=b+16
ag= *_i32(a,uint32(c)+128)
A= *_i32(a,uint32(ag)+544)
if A!=0{goto u
}
B=0
v: *_i32(a,uint32(b)+400)=B
ah= *_i32(a,uint32(c)+128)
C= *_i32(a,uint32(ah)+544)
if C==0{goto w
}
ai= *_i32(a,uint32(C)+4)
D=ai
x: *_i32(a,uint32(b)+412)=f
*_i32(a,uint32(b)+408)=p
*_i32(a,uint32(b)+404)=D
j=Fn36455(m,c,b+384,4,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 43<=uint32(j){goto e
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4402406522881))>>(uint(base.I64_extend_i32_u(j))%64)))&1==0{goto e
}
ak=int32(*_u8(a,uint32(j)+uint32(_consts[85])))
d=ak
goto c
q:s=0
goto r
s:x=0
goto t
u:B=A+8
goto v
w:D=0
goto x
k:am=Fn36458(m,c,17,9373133,9542400,50)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=am
goto c
l:G=F+8
goto m
n:I=0
goto o
d:at=Fn36461(m,c,5,9422341)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=at
goto c
}
func Fn36688(m*base.Module,l0 int32)int32{a:=m.M
var r,O,c,g,s,t,u,n,P,v,w,Q,b,R,f,S int32
var T,U,x,k,e,V,W,X,l,j,o,y,z,A,Y,B int32
var C,D,E,F,p,G,H,I,J,Z,K,q,d,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,L,an,N,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var h int32
var i int64
r=0
O=m.G0
c=O-128
m.G0=c
if l0==r{h= -1
goto d
}
g=l0+884
if g!=0{goto h
}
e:w=0
*_i32(a,uint32(l0)+896)=w
Q= *_i32(a,uint32(l0)+768)
if Q!=0{h=w
goto d
}
b=Fn38022(m,52)
a=m.M
if b==0{goto i
}
*_i32(a,uint32(b)+48)=0
i=0
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
f=Fn36649(m,l0,9558533)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if f==0{goto c
}
T= *_i32(a,uint32(f)+28)
if T==2{goto j
}
Fn38023(m,b)
a=m.M
Fn36628(m,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn36713(m,l0,9145486,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
h= -1
d:m.G0=c+128
return h
h:s= *_i32(a,uint32(g))
if s!=26626304{goto k
}
u=256
n=Fn38022(m,u)
a=m.M
*_i32(a,uint32(g))=n
if n==0{goto l
}
P=0
*_u8(a,uint32(n))=uint8(P)
v=u
m: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g)+8)=v
goto e
k:t=0
*_i32(a,uint32(g)+4)=t
*_u8(a,uint32(s))=uint8(t)
goto e
l: *_i32(a,uint32(g))=26626304
v=0
goto m
i:Fn36713(m,l0,8402340,0)
a=m.M
R=m.ExcPending
if R==0{h= -1
goto d
}
a:return 0
c:Fn38023(m,b)
a=m.M
h= -1
goto d
j:if f==0{goto n
}
U= *_i32(a,uint32(f))
x=U
o:if 0<x{goto p
}
q:Fn36628(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b))
if ap==0{goto r
}
ar= *_i32(a,uint32(b)+4)
if ar==0{goto s
}
at= *_i32(a,uint32(b)+8)
if at==0{goto t
}
av= *_i32(a,uint32(b)+16)
if av==0{goto u
}
ax= *_i32(a,uint32(b)+20)
if ax==0{goto v
}
az= *_i32(a,uint32(b)+28)
if az==0{goto w
}
aB= *_i32(a,uint32(b)+44)
if aB==0{goto x
}
aD= *_i32(a,uint32(b)+48)
if aD==0{goto y
}
*_i32(a,uint32(l0)+768)=b
h=0
goto d
n:x=0
goto o
p:k=r
z:e=Fn36673(m,f,k,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn36673(m,f,k,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=W
f:j=l+1
o=int32(*_i8(a,uint32(l)))
y=o&255
if y==32{l=j
goto f
}
if 4294967290<uint32(o-14){l=j
goto f
}
z=1
switch y-43{case 0:A=z
goto g
default:case 2:goto A
}
B=j-1
C=o
D=z
B:E=0
F=C-48
if uint32(F)<=9{goto C
}
q=E
D:if D!=0{goto E
}
d=q
F:aa=Fn37990(m,e,8761600)
a=m.M
if aa==0{goto G
}
ab=Fn37990(m,e,8902771)
a=m.M
if ab==0{goto H
}
ac=Fn37990(m,e,8526932)
a=m.M
if ac==0{goto I
}
ad=Fn37990(m,e,8895262)
a=m.M
if ad==0{goto J
}
ae=Fn37990(m,e,8807724)
a=m.M
if ae==0{goto K
}
af=Fn37990(m,e,8808866)
a=m.M
if af==0{goto L
}
ag=Fn37990(m,e,9393054)
a=m.M
if ag==0{goto M
}
ah=Fn37990(m,e,8794680)
a=m.M
if ah==0{goto N
}
ai=Fn37990(m,e,9393044)
a=m.M
if ai==0{goto O
}
aj=Fn37990(m,e,8897244)
a=m.M
if aj==0{goto P
}
ak=Fn37990(m,e,9393087)
a=m.M
if ak==0{goto Q
}
al=Fn37990(m,e,9089453)
a=m.M
if al==0{goto R
}
am=Fn37990(m,e,8889685)
a=m.M
if am!=0{goto b
}
*_i32(a,uint32(b)+48)=d
b:L=k+1
if f==0{goto S
}
an= *_i32(a,uint32(f))
N=an
T:if L<N{k=L
goto z
}
goto q
g:Y=int32(*_i8(a,uint32(j)))
B=j
C=Y
D=A
goto B
A:A=0
goto g
C:p=B+1
G=F
H=E
U:I=10
J=H*I-G
Z=int32(*_i8(a,uint32(p)))
K=Z-48
if uint32(K)<uint32(I){p=p+1
G=K
H=J
goto U
}
q=J
goto D
E:d=0-q
goto F
G: *_i32(a,uint32(b))=d
goto b
H: *_i32(a,uint32(b)+4)=d
goto b
I: *_i32(a,uint32(b)+8)=d
goto b
J: *_i32(a,uint32(b)+12)=d
goto b
K: *_i32(a,uint32(b)+16)=d
goto b
L: *_i32(a,uint32(b)+20)=d
goto b
M: *_i32(a,uint32(b)+24)=d
goto b
N: *_i32(a,uint32(b)+28)=d
goto b
O: *_i32(a,uint32(b)+32)=d
goto b
P: *_i32(a,uint32(b)+36)=d
goto b
Q: *_i32(a,uint32(b)+40)=d
goto b
R: *_i32(a,uint32(b)+44)=d
goto b
S:N=0
goto T
r: *_i32(a,uint32(c))=8761600
Fn36713(m,l0,8615297,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
s: *_i32(a,uint32(c)+16)=8902771
Fn36713(m,l0,8615297,c+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
t: *_i32(a,uint32(c)+32)=8526932
Fn36713(m,l0,8615297,c+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
u: *_i32(a,uint32(c)+48)=8807724
Fn36713(m,l0,8615297,c+48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
v: *_i32(a,uint32(c)+64)=8808866
Fn36713(m,l0,8615297,c- -64)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
w: *_i32(a,uint32(c)+80)=8794680
Fn36713(m,l0,8615297,c+80)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
x: *_i32(a,uint32(c)+96)=9089453
Fn36713(m,l0,8615297,c+96)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
y: *_i32(a,uint32(c)+112)=8889685
Fn36713(m,l0,8615297,c+112)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
goto c
}
func Fn36980(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,mK,b,p,Z,r,aa,s,ab,t,ac,u,ad,v,ae,w int32
var af,x,ag,y,ah,z,A,B,mL,mM,ai,C,mN,aj,D,ak int32
var n,mO,al,am,mP,an,ao,mQ,ap,aq,mR,ar,as,mS,at,au int32
var mT,av,aw,mU,ax,ay,mV,az,aA,mW,aB,c,aC,mX,aD,aE int32
var aF,mY,aG,mZ,aH,aI,aJ,m0,aK,m1,aL,aM,aN,m2,aO,m3 int32
var aP,aQ,aR,m4,aS,m5,aT,aU,aV,m6,aW,m7,aX,aY,aZ,m8 int32
var a0,m9,a1,a2,a3,na,a4,a5,a6,nb,a7,a8,a9,nc,ba,bb int32
var bc,nd,bd,be,bf,ne,bg,bh,bi,nf,bj,bk,bl,ng,bm,bn int32
var bo,nh,bp,bq,br,ni,bs,bt,bu,nj,bv,bw,nk,bx,by,bz int32
var nl,bA,bB,bC,nm,bD,bE,bF,nn,bG,bH,bI,no,bJ,bK,bL int32
var np,bM,bN,bO,nq,bP,bQ,bR,nr,bS,ns,bT,nt,bU,bV,nu int32
var bW,bX,nv,bY,bZ,nw,b0,b1,nx,b2,b3,ny,b4,b5,nz,b6 int32
var b7,nA,b8,b9,nB,ca,cb,d,cc,nC,cd,ce,nD,cf,cg,nE int32
var ch,ci,nF,cj,ck,nG,cl,cm,nH,cn,co,nI,cp,cq,cr,nJ int32
var cs,ct,nK,cu,cv,nL,cw,cx,nM,cy,cz,nN,cA,cB,nO,cC int32
var cD,nP,cE,cF,nQ,cG,cH,nR,cI,cJ,nS,cK,cL,nT,cM,cN int32
var nU,cO,cP,nV,cQ,cR,nW,cS,cT,nX,cU,cV,nY,cW,cX,nZ int32
var cY,cZ,n0,c0,c1,n1,c2,c3,n2,c4,c5,n3,c6,c7,n4,c8 int32
var c9,n5,da,db,n6,dc,n7,n8,dd,de,n9,df,dg,oa,dh,di int32
var ob,dj,dk,oc,dl,dm,od,dn,do,oe,dp,dq,of,dr,ds,og int32
var dt,du,e,dv,oh,dw,dx,oi,dy,dz,oj,dA,dB,ok,dC,dD int32
var ol,dE,dF,om,dG,dH,on,dI,dJ,dK,oo,dL,dM,op,dN,dO int32
var oq,dP,dQ,or,dR,dS,os,dT,dU,ot,dV,dW,ou,dX,dY,ov int32
var dZ,d0,ow,d1,d2,ox,d3,d4,oy,d5,d6,oz,d7,d8,oA,d9 int32
var ea,oB,eb,ec,oC,ed,ee,oD,ef,eg,oE,eh,ei,oF,ej,ek int32
var oG,el,em,oH,en,eo,oI,ep,eq,oJ,er,es,oK,et,eu,oL int32
var ev,oM,ew,oN,ex,ey,oO,ez,eA,oP,eB,eC,oQ,eD,eE,oR int32
var eF,eG,oS,eH,eI,oT,eJ,eK,oU,eL,eM,oV,eN,eO,f,eP int32
var oW,eQ,eR,oX,eS,eT,oY,eU,eV,oZ,eW,eX,o0,eY,eZ,o1 int32
var e0,e1,o2,e2,e3,e4,o3,e5,e6,o4,e7,e8,o5,e9,fa,o6 int32
var fb,fc,o7,fd,fe,o8,ff,fg,o9,fh,fi,pa,fj,fk,pb,fl int32
var fm,pc,fn,fo,pd,fp,fq,pe,fr,fs,pf,ft,fu,pg,fv,fw int32
var ph,fx,fy,pi,fz,fA,pj,fB,fC,pk,fD,fE,pl,fF,fG,pm int32
var fH,fI,pn,fJ,fK,po,fL,fM,pp,fN,fO,pq,fP,pr,ps,fQ int32
var fR,pt,fS,fT,pu,fU,fV,pv,fW,fX,pw,fY,fZ,px,f0,f1 int32
var py,f2,f3,pz,f4,f5,pA,f6,f7,g,f8,pB,f9,ga,pC,gb int32
var gc,pD,gd,ge,pE,gf,gg,pF,gh,gi,pG,gj,gk,pH,gl,gm int32
var gn,pI,gp,gq,pJ,gr,gs,pK,gt,gu,pL,gv,gw,pM,gx,gy int32
var pN,gz,gA,pO,gB,gC,pP,gD,gE,pQ,gF,gG,pR,gH,gI,pS int32
var gJ,gK,pT,gL,gM,pU,gN,gO,pV,gP,gQ,pW,gR,gS,pX,gT int32
var gU,pY,gV,gW,pZ,gX,gY,p0,gZ,g0,p1,g1,g2,p2,g3,g4 int32
var p3,g5,g6,p4,g7,g8,p5,g9,p6,p7,ha,hb,p8,hc,hd,p9 int32
var he,hf,qa,hg,hh,qb,hi,hj,qc,hk,hl,qd,hm,hn,qe,ho int32
var hp,qf,hq,hr,h,hs,qg,ht,hu,qh,hv,hw,qi,hx,hy,qj int32
var hz,hA,qk,hB,hC,ql,hD,hE,qm,hF,hG,hH,qn,hI,hJ,qo int32
var hK,hL,qp,hM,hN,qq,hO,hP,qr,hQ,hR,qs,hS,hT,qt,hU int32
var hV,qu,hW,hX,qv,hY,hZ,qw,h0,h1,qx,h2,h3,qy,h4,h5 int32
var qz,h6,h7,qA,h8,h9,qB,ia,ib,qC,ic,id,qD,ie,ig,qE int32
var ih,ii,qF,ij,ik,qG,il,im,qH,in,io,qI,ip,iq,qJ,ir int32
var is,qK,it,qL,qM,iu,iv,qN,iw,ix,qO,iy,iz,qP,iA,iB int32
var qQ,iC,iD,qR,iE,iF,qS,iG,iH,qT,iI,iJ,qU,iK,iL,i int32
var iM,qV,iN,iO,qW,iP,iQ,qX,iR,iS,qY,iT,iU,qZ,iV,iW int32
var q0,iX,iY,q1,iZ,i0,i1,q2,i2,i3,q3,i4,i5,q4,i6,i7 int32
var q5,i8,i9,q6,ja,jb,q7,jc,jd,q8,je,jf,q9,jg,jh,ra int32
var ji,jj,rb,jk,jl,rc,jm,jn,rd,jo,jp,re,jq,jr,rf,js int32
var jt,rg,ju,jv,rh,jw,jx,ri,jy,jz,rj,jA,jB,rk,jC,jD int32
var rl,jE,jF,rm,jG,jH,rn,jI,jJ,ro,jK,jL,rp,jM,rq,jN int32
var rr,jO,jP,rs,jQ,jR,rt,jS,jT,ru,jU,jV,rv,jW,jX,rw int32
var jY,jZ,rx,j0,j1,ry,j2,j3,rz,j4,j5,j,j6,rA,j7,j8 int32
var rB,j9,ka,rC,kb,kc,rD,kd,ke,rE,kf,kg,rF,kh,ki,rG int32
var kj,kk,kl,rH,km,kn,rI,ko,kp,rJ,kq,kr,rK,ks,kt,rL int32
var ku,kv,rM,kw,kx,rN,ky,kz,rO,kA,kB,rP,kC,kD,rQ,kE int32
var kF,rR,kG,kH,rS,kI,kJ,rT,kK,kL,rU,kM,kN,rV,kO,kP int32
var rW,kQ,kR,rX,kS,kT,rY,kU,kV,rZ,kW,kX,r0,kY,kZ,r1 int32
var k0,k1,r2,k2,k3,r3,k4,k5,r4,k6,E,k7,F,k8,G,k9 int32
var H,la,I,lb,J,lc,K,ld,L,le,N,lf,O,lg,P,r5 int32
var lh,Q,r6,li,R,r7,lj,S,r8,lk,T,r9,ll,U,sa,lm int32
var V,sb,ln,W,sc,lo,X,sd,l,lp,Y,se,lq,sf,lr,ls int32
var lt,sg,lu,lv,lw,sh,lx,ly,lz,si,lA,lB,lC,sj,lD,lE int32
var lF,sk,lG,lH,lI,sl,lJ,lK,lL,sm,lM,lN,lO,sn,lP,lQ int32
var k,lR,so,lS,sp,lT,lU,lV,sq,lW,sr,lX,lY,lZ,ss,l3 int32
var st,l4,l5,l6,su,l7,sv,l8,l9,ma,sw,mb,sx,mc,md,me int32
var sy,mf,sz,mg,mh,mi,sA,mj,sB,mk,ml,mm,sC,mn,sD,mo int32
var mp,mq,sE,mr,sF,ms,mt,mu,sG,mv,sH,mw,mx,my,sI,mz int32
var sJ,mA,sK,mB,sL,mC,sM,mD,sN,mE,sO,mF,sP,mG,sQ,mH int32
var sR,mI,sS int32
var o,mJ,sT,sU,sV,sW,sX,sY,sZ,s0,s1,s2,s3,s4,s5,s6 int64
var s7 int64
_=mL
q=0
mK=m.G0
b=mK-160
m.G0=b
p=1
*_i32(a,uint32(l0))=p
Z=4
r=l0+Z
o=0
*_i64(a,uint32(r))=o
aa=12
s=l0+aa
*_i64(a,uint32(s))=o
ab=20
t=l0+ab
*_i64(a,uint32(t))=o
ac=28
u=l0+ac
*_i64(a,uint32(u))=o
ad=44
v=l0+ad
*_i64(a,uint32(v))=o
ae=36
w=l0+ae
mJ=4294967296
*_i64(a,uint32(w))=mJ
af=52
x=l0+af
*_i64(a,uint32(x))=o
ag=60
y=l0+ag
*_i64(a,uint32(y))=o
ah=68
z=l0+ah
*_i64(a,uint32(z))=o
A=76
B=l0+A
*_i64(a,uint32(B))=mJ
mL=28253540
mM=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
ai=84
C=l0+ai
base.MemoryFill(m,C,q,A)
mN=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
aj=2
D=128
ak=int32(uint32(mM)>>(uint(aj)%32))^int32(uint32(l2&D)>>7)
n=l2-l2&(q-ak)<<(uint(p)%32)
mO= *_i32(a,uint32(l1+Z))
al= *_i32(a,uint32(r))
am=8
mP= *_i32(a,uint32(l1+am))
an=l0+am
ao= *_i32(a,uint32(an))
mQ= *_i32(a,uint32(l1+aa))
ap= *_i32(a,uint32(s))
aq=16
mR= *_i32(a,uint32(l1+aq))
ar=l0+aq
as= *_i32(a,uint32(ar))
mS= *_i32(a,uint32(l1+ab))
at= *_i32(a,uint32(t))
au=24
mT= *_i32(a,uint32(l1+au))
av=l0+au
aw= *_i32(a,uint32(av))
mU= *_i32(a,uint32(l1+ac))
ax= *_i32(a,uint32(u))
ay=32
mV= *_i32(a,uint32(l1+ay))
az=l0+ay
aA= *_i32(a,uint32(az))
mW= *_i32(a,uint32(l1+ae))
aB= *_i32(a,uint32(w))
c=q-(int32(uint32(mN)>>(uint(aj)%32))^int32(uint32((n^p)&255-p)>>31))
aC= *_i32(a,uint32(l0))
mX= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c&(aC^mX)^aC
*_i32(a,uint32(w))=aB^(aB^mW)&c
*_i32(a,uint32(az))=aA^(aA^mV)&c
*_i32(a,uint32(u))=ax^(ax^mU)&c
*_i32(a,uint32(av))=aw^(aw^mT)&c
*_i32(a,uint32(t))=at^(at^mS)&c
*_i32(a,uint32(ar))=as^(as^mR)&c
*_i32(a,uint32(s))=ap^(ap^mQ)&c
*_i32(a,uint32(an))=ao^(ao^mP)&c
*_i32(a,uint32(r))=al^(al^mO)&c
aD=40
aE=l0+aD
aF= *_i32(a,uint32(aE))
mY= *_i32(a,uint32(l1+aD))
aG= *_i32(a,uint32(v))
mZ= *_i32(a,uint32(l1+ad))
aH=48
aI=l0+aH
aJ= *_i32(a,uint32(aI))
m0= *_i32(a,uint32(l1+aH))
aK= *_i32(a,uint32(x))
m1= *_i32(a,uint32(l1+af))
aL=56
aM=l0+aL
aN= *_i32(a,uint32(aM))
m2= *_i32(a,uint32(l1+aL))
aO= *_i32(a,uint32(y))
m3= *_i32(a,uint32(l1+ag))
aP= -64
aQ=l0-aP
aR= *_i32(a,uint32(aQ))
m4= *_i32(a,uint32(l1-aP))
aS= *_i32(a,uint32(z))
m5= *_i32(a,uint32(l1+ah))
aT=72
aU=l0+aT
aV= *_i32(a,uint32(aU))
m6= *_i32(a,uint32(l1+aT))
aW= *_i32(a,uint32(B))
m7= *_i32(a,uint32(l1+A))
*_i32(a,uint32(B))=(aW^m7)&c^aW
*_i32(a,uint32(aU))=aV^(aV^m6)&c
*_i32(a,uint32(z))=aS^(aS^m5)&c
*_i32(a,uint32(aQ))=aR^(aR^m4)&c
*_i32(a,uint32(y))=aO^(aO^m3)&c
*_i32(a,uint32(aM))=aN^(aN^m2)&c
*_i32(a,uint32(x))=aK^(aK^m1)&c
*_i32(a,uint32(aI))=aJ^(aJ^m0)&c
*_i32(a,uint32(v))=aG^(aG^mZ)&c
*_i32(a,uint32(aE))=aF^(aF^mY)&c
aX=80
aY=l0+aX
aZ= *_i32(a,uint32(aY))
m8= *_i32(a,uint32(l1+aX))
a0= *_i32(a,uint32(C))
m9= *_i32(a,uint32(l1+ai))
a1=88
a2=l0+a1
a3= *_i32(a,uint32(a2))
na= *_i32(a,uint32(l1+a1))
a4=92
a5=l0+a4
a6= *_i32(a,uint32(a5))
nb= *_i32(a,uint32(l1+a4))
a7=96
a8=l0+a7
a9= *_i32(a,uint32(a8))
nc= *_i32(a,uint32(l1+a7))
ba=100
bb=l0+ba
bc= *_i32(a,uint32(bb))
nd= *_i32(a,uint32(l1+ba))
bd=104
be=l0+bd
bf= *_i32(a,uint32(be))
ne= *_i32(a,uint32(l1+bd))
bg=108
bh=l0+bg
bi= *_i32(a,uint32(bh))
nf= *_i32(a,uint32(l1+bg))
bj=112
bk=l0+bj
bl= *_i32(a,uint32(bk))
ng= *_i32(a,uint32(l1+bj))
bm=116
bn=l0+bm
bo= *_i32(a,uint32(bn))
nh= *_i32(a,uint32(l1+bm))
*_i32(a,uint32(bn))=(bo^nh)&c^bo
*_i32(a,uint32(bk))=bl^(bl^ng)&c
*_i32(a,uint32(bh))=bi^(bi^nf)&c
*_i32(a,uint32(be))=bf^(bf^ne)&c
*_i32(a,uint32(bb))=bc^(bc^nd)&c
*_i32(a,uint32(a8))=a9^(a9^nc)&c
*_i32(a,uint32(a5))=a6^(a6^nb)&c
*_i32(a,uint32(a2))=a3^(a3^na)&c
*_i32(a,uint32(C))=a0^(a0^m9)&c
*_i32(a,uint32(aY))=aZ^(aZ^m8)&c
bp=120
bq=l0+bp
br= *_i32(a,uint32(bq))
ni= *_i32(a,uint32(l1+bp))
bs=124
bt=l0+bs
bu= *_i32(a,uint32(bt))
nj= *_i32(a,uint32(l1+bs))
bv=l0+D
bw= *_i32(a,uint32(bv))
nk= *_i32(a,uint32(l1+D))
bx=132
by=l0+bx
bz= *_i32(a,uint32(by))
nl= *_i32(a,uint32(l1+bx))
bA=136
bB=l0+bA
bC= *_i32(a,uint32(bB))
nm= *_i32(a,uint32(l1+bA))
bD=140
bE=l0+bD
bF= *_i32(a,uint32(bE))
nn= *_i32(a,uint32(l1+bD))
bG=144
bH=l0+bG
bI= *_i32(a,uint32(bH))
no= *_i32(a,uint32(l1+bG))
bJ=148
bK=l0+bJ
bL= *_i32(a,uint32(bK))
np= *_i32(a,uint32(l1+bJ))
bM=152
bN=l0+bM
bO= *_i32(a,uint32(bN))
nq= *_i32(a,uint32(l1+bM))
bP=156
bQ=l0+bP
bR= *_i32(a,uint32(bQ))
nr= *_i32(a,uint32(l1+bP))
*_i32(a,uint32(bQ))=(bR^nr)&c^bR
*_i32(a,uint32(bN))=bO^(bO^nq)&c
*_i32(a,uint32(bK))=bL^(bL^np)&c
*_i32(a,uint32(bH))=bI^(bI^no)&c
*_i32(a,uint32(bE))=bF^(bF^nn)&c
*_i32(a,uint32(bB))=bC^(bC^nm)&c
*_i32(a,uint32(by))=bz^(bz^nl)&c
*_i32(a,uint32(bv))=bw^(bw^nk)&c
*_i32(a,uint32(bt))=bu^(bu^nj)&c
*_i32(a,uint32(bq))=br^(br^ni)&c
bS=l1+160
ns=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
bT=2
nt= *_i32(a,uint32(l1+164))
bU=l0+4
bV= *_i32(a,uint32(bU))
nu= *_i32(a,uint32(l1+168))
bW=l0+8
bX= *_i32(a,uint32(bW))
nv= *_i32(a,uint32(l1+172))
bY=l0+12
bZ= *_i32(a,uint32(bY))
nw= *_i32(a,uint32(l1+176))
b0=l0+16
b1= *_i32(a,uint32(b0))
nx= *_i32(a,uint32(l1+180))
b2=l0+20
b3= *_i32(a,uint32(b2))
ny= *_i32(a,uint32(l1+184))
b4=l0+24
b5= *_i32(a,uint32(b4))
nz= *_i32(a,uint32(l1+188))
b6=l0+28
b7= *_i32(a,uint32(b6))
nA= *_i32(a,uint32(l1+192))
b8=l0+32
b9= *_i32(a,uint32(b8))
nB= *_i32(a,uint32(l1+196))
ca=l0+36
cb= *_i32(a,uint32(ca))
d=0-(int32(uint32(ns)>>(uint(bT)%32))^int32(uint32((n^bT)&255-1)>>31))
cc= *_i32(a,uint32(l0))
nC= *_i32(a,uint32(bS))
*_i32(a,uint32(l0))=d&(cc^nC)^cc
*_i32(a,uint32(ca))=cb^(cb^nB)&d
*_i32(a,uint32(b8))=b9^(b9^nA)&d
*_i32(a,uint32(b6))=b7^(b7^nz)&d
*_i32(a,uint32(b4))=b5^(b5^ny)&d
*_i32(a,uint32(b2))=b3^(b3^nx)&d
*_i32(a,uint32(b0))=b1^(b1^nw)&d
*_i32(a,uint32(bY))=bZ^(bZ^nv)&d
*_i32(a,uint32(bW))=bX^(bX^nu)&d
*_i32(a,uint32(bU))=bV^(bV^nt)&d
cd=l0+40
ce= *_i32(a,uint32(cd))
nD= *_i32(a,uint32(l1+200))
cf=l0+44
cg= *_i32(a,uint32(cf))
nE= *_i32(a,uint32(l1+204))
ch=l0+48
ci= *_i32(a,uint32(ch))
nF= *_i32(a,uint32(l1+208))
cj=l0+52
ck= *_i32(a,uint32(cj))
nG= *_i32(a,uint32(l1+212))
cl=l0+56
cm= *_i32(a,uint32(cl))
nH= *_i32(a,uint32(l1+216))
cn=l0+60
co= *_i32(a,uint32(cn))
nI= *_i32(a,uint32(l1+220))
cp= -64
cq=l0-cp
cr= *_i32(a,uint32(cq))
nJ= *_i32(a,uint32(bS-cp))
cs=l0+68
ct= *_i32(a,uint32(cs))
nK= *_i32(a,uint32(l1+228))
cu=l0+72
cv= *_i32(a,uint32(cu))
nL= *_i32(a,uint32(l1+232))
cw=l0+76
cx= *_i32(a,uint32(cw))
nM= *_i32(a,uint32(l1+236))
*_i32(a,uint32(cw))=(cx^nM)&d^cx
*_i32(a,uint32(cu))=cv^(cv^nL)&d
*_i32(a,uint32(cs))=ct^(ct^nK)&d
*_i32(a,uint32(cq))=cr^(cr^nJ)&d
*_i32(a,uint32(cn))=co^(co^nI)&d
*_i32(a,uint32(cl))=cm^(cm^nH)&d
*_i32(a,uint32(cj))=ck^(ck^nG)&d
*_i32(a,uint32(ch))=ci^(ci^nF)&d
*_i32(a,uint32(cf))=cg^(cg^nE)&d
*_i32(a,uint32(cd))=ce^(ce^nD)&d
cy=l0+80
cz= *_i32(a,uint32(cy))
nN= *_i32(a,uint32(l1+240))
cA=l0+84
cB= *_i32(a,uint32(cA))
nO= *_i32(a,uint32(l1+244))
cC=l0+88
cD= *_i32(a,uint32(cC))
nP= *_i32(a,uint32(l1+248))
cE=l0+92
cF= *_i32(a,uint32(cE))
nQ= *_i32(a,uint32(l1+252))
cG=l0+96
cH= *_i32(a,uint32(cG))
nR= *_i32(a,uint32(l1+256))
cI=l0+100
cJ= *_i32(a,uint32(cI))
nS= *_i32(a,uint32(l1+260))
cK=l0+104
cL= *_i32(a,uint32(cK))
nT= *_i32(a,uint32(l1+264))
cM=l0+108
cN= *_i32(a,uint32(cM))
nU= *_i32(a,uint32(l1+268))
cO=l0+112
cP= *_i32(a,uint32(cO))
nV= *_i32(a,uint32(l1+272))
cQ=l0+116
cR= *_i32(a,uint32(cQ))
nW= *_i32(a,uint32(l1+276))
*_i32(a,uint32(cQ))=(cR^nW)&d^cR
*_i32(a,uint32(cO))=cP^(cP^nV)&d
*_i32(a,uint32(cM))=cN^(cN^nU)&d
*_i32(a,uint32(cK))=cL^(cL^nT)&d
*_i32(a,uint32(cI))=cJ^(cJ^nS)&d
*_i32(a,uint32(cG))=cH^(cH^nR)&d
*_i32(a,uint32(cE))=cF^(cF^nQ)&d
*_i32(a,uint32(cC))=cD^(cD^nP)&d
*_i32(a,uint32(cA))=cB^(cB^nO)&d
*_i32(a,uint32(cy))=cz^(cz^nN)&d
cS=l0+120
cT= *_i32(a,uint32(cS))
nX= *_i32(a,uint32(l1+280))
cU=l0+124
cV= *_i32(a,uint32(cU))
nY= *_i32(a,uint32(l1+284))
cW=l0+128
cX= *_i32(a,uint32(cW))
nZ= *_i32(a,uint32(l1+288))
cY=l0+132
cZ= *_i32(a,uint32(cY))
n0= *_i32(a,uint32(l1+292))
c0=l0+136
c1= *_i32(a,uint32(c0))
n1= *_i32(a,uint32(l1+296))
c2=l0+140
c3= *_i32(a,uint32(c2))
n2= *_i32(a,uint32(l1+300))
c4=l0+144
c5= *_i32(a,uint32(c4))
n3= *_i32(a,uint32(l1+304))
c6=l0+148
c7= *_i32(a,uint32(c6))
n4= *_i32(a,uint32(l1+308))
c8=l0+152
c9= *_i32(a,uint32(c8))
n5= *_i32(a,uint32(l1+312))
da=l0+156
db= *_i32(a,uint32(da))
n6= *_i32(a,uint32(l1+316))
*_i32(a,uint32(da))=(db^n6)&d^db
*_i32(a,uint32(c8))=c9^(c9^n5)&d
*_i32(a,uint32(c6))=c7^(c7^n4)&d
*_i32(a,uint32(c4))=c5^(c5^n3)&d
*_i32(a,uint32(c2))=c3^(c3^n2)&d
*_i32(a,uint32(c0))=c1^(c1^n1)&d
*_i32(a,uint32(cY))=cZ^(cZ^n0)&d
*_i32(a,uint32(cW))=cX^(cX^nZ)&d
*_i32(a,uint32(cU))=cV^(cV^nY)&d
*_i32(a,uint32(cS))=cT^(cT^nX)&d
dc=l1+320
n7=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
n8= *_i32(a,uint32(l1+324))
dd=l0+4
de= *_i32(a,uint32(dd))
n9= *_i32(a,uint32(l1+328))
df=l0+8
dg= *_i32(a,uint32(df))
oa= *_i32(a,uint32(l1+332))
dh=l0+12
di= *_i32(a,uint32(dh))
ob= *_i32(a,uint32(l1+336))
dj=l0+16
dk= *_i32(a,uint32(dj))
oc= *_i32(a,uint32(l1+340))
dl=l0+20
dm= *_i32(a,uint32(dl))
od= *_i32(a,uint32(l1+344))
dn=l0+24
do= *_i32(a,uint32(dn))
oe= *_i32(a,uint32(l1+348))
dp=l0+28
dq= *_i32(a,uint32(dp))
of= *_i32(a,uint32(l1+352))
dr=l0+32
ds= *_i32(a,uint32(dr))
og= *_i32(a,uint32(l1+356))
dt=l0+36
du= *_i32(a,uint32(dt))
e=0-(int32(uint32(n7)>>2)^int32(uint32((n^3)&255-1)>>31))
dv= *_i32(a,uint32(l0))
oh= *_i32(a,uint32(dc))
*_i32(a,uint32(l0))=e&(dv^oh)^dv
*_i32(a,uint32(dt))=du^(du^og)&e
*_i32(a,uint32(dr))=ds^(ds^of)&e
*_i32(a,uint32(dp))=dq^(dq^oe)&e
*_i32(a,uint32(dn))=do^(do^od)&e
*_i32(a,uint32(dl))=dm^(dm^oc)&e
*_i32(a,uint32(dj))=dk^(dk^ob)&e
*_i32(a,uint32(dh))=di^(di^oa)&e
*_i32(a,uint32(df))=dg^(dg^n9)&e
*_i32(a,uint32(dd))=de^(de^n8)&e
dw=l0+40
dx= *_i32(a,uint32(dw))
oi= *_i32(a,uint32(l1+360))
dy=l0+44
dz= *_i32(a,uint32(dy))
oj= *_i32(a,uint32(l1+364))
dA=l0+48
dB= *_i32(a,uint32(dA))
ok= *_i32(a,uint32(l1+368))
dC=l0+52
dD= *_i32(a,uint32(dC))
ol= *_i32(a,uint32(l1+372))
dE=l0+56
dF= *_i32(a,uint32(dE))
om= *_i32(a,uint32(l1+376))
dG=l0+60
dH= *_i32(a,uint32(dG))
on= *_i32(a,uint32(l1+380))
dI= -64
dJ=l0-dI
dK= *_i32(a,uint32(dJ))
oo= *_i32(a,uint32(dc-dI))
dL=l0+68
dM= *_i32(a,uint32(dL))
op= *_i32(a,uint32(l1+388))
dN=l0+72
dO= *_i32(a,uint32(dN))
oq= *_i32(a,uint32(l1+392))
dP=l0+76
dQ= *_i32(a,uint32(dP))
or= *_i32(a,uint32(l1+396))
*_i32(a,uint32(dP))=(dQ^or)&e^dQ
*_i32(a,uint32(dN))=dO^(dO^oq)&e
*_i32(a,uint32(dL))=dM^(dM^op)&e
*_i32(a,uint32(dJ))=dK^(dK^oo)&e
*_i32(a,uint32(dG))=dH^(dH^on)&e
*_i32(a,uint32(dE))=dF^(dF^om)&e
*_i32(a,uint32(dC))=dD^(dD^ol)&e
*_i32(a,uint32(dA))=dB^(dB^ok)&e
*_i32(a,uint32(dy))=dz^(dz^oj)&e
*_i32(a,uint32(dw))=dx^(dx^oi)&e
dR=l0+80
dS= *_i32(a,uint32(dR))
os= *_i32(a,uint32(l1+400))
dT=l0+84
dU= *_i32(a,uint32(dT))
ot= *_i32(a,uint32(l1+404))
dV=l0+88
dW= *_i32(a,uint32(dV))
ou= *_i32(a,uint32(l1+408))
dX=l0+92
dY= *_i32(a,uint32(dX))
ov= *_i32(a,uint32(l1+412))
dZ=l0+96
d0= *_i32(a,uint32(dZ))
ow= *_i32(a,uint32(l1+416))
d1=l0+100
d2= *_i32(a,uint32(d1))
ox= *_i32(a,uint32(l1+420))
d3=l0+104
d4= *_i32(a,uint32(d3))
oy= *_i32(a,uint32(l1+424))
d5=l0+108
d6= *_i32(a,uint32(d5))
oz= *_i32(a,uint32(l1+428))
d7=l0+112
d8= *_i32(a,uint32(d7))
oA= *_i32(a,uint32(l1+432))
d9=l0+116
ea= *_i32(a,uint32(d9))
oB= *_i32(a,uint32(l1+436))
*_i32(a,uint32(d9))=(ea^oB)&e^ea
*_i32(a,uint32(d7))=d8^(d8^oA)&e
*_i32(a,uint32(d5))=d6^(d6^oz)&e
*_i32(a,uint32(d3))=d4^(d4^oy)&e
*_i32(a,uint32(d1))=d2^(d2^ox)&e
*_i32(a,uint32(dZ))=d0^(d0^ow)&e
*_i32(a,uint32(dX))=dY^(dY^ov)&e
*_i32(a,uint32(dV))=dW^(dW^ou)&e
*_i32(a,uint32(dT))=dU^(dU^ot)&e
*_i32(a,uint32(dR))=dS^(dS^os)&e
eb=l0+120
ec= *_i32(a,uint32(eb))
oC= *_i32(a,uint32(l1+440))
ed=l0+124
ee= *_i32(a,uint32(ed))
oD= *_i32(a,uint32(l1+444))
ef=l0+128
eg= *_i32(a,uint32(ef))
oE= *_i32(a,uint32(l1+448))
eh=l0+132
ei= *_i32(a,uint32(eh))
oF= *_i32(a,uint32(l1+452))
ej=l0+136
ek= *_i32(a,uint32(ej))
oG= *_i32(a,uint32(l1+456))
el=l0+140
em= *_i32(a,uint32(el))
oH= *_i32(a,uint32(l1+460))
en=l0+144
eo= *_i32(a,uint32(en))
oI= *_i32(a,uint32(l1+464))
ep=l0+148
eq= *_i32(a,uint32(ep))
oJ= *_i32(a,uint32(l1+468))
er=l0+152
es= *_i32(a,uint32(er))
oK= *_i32(a,uint32(l1+472))
et=l0+156
eu= *_i32(a,uint32(et))
oL= *_i32(a,uint32(l1+476))
*_i32(a,uint32(et))=(eu^oL)&e^eu
*_i32(a,uint32(er))=es^(es^oK)&e
*_i32(a,uint32(ep))=eq^(eq^oJ)&e
*_i32(a,uint32(en))=eo^(eo^oI)&e
*_i32(a,uint32(el))=em^(em^oH)&e
*_i32(a,uint32(ej))=ek^(ek^oG)&e
*_i32(a,uint32(eh))=ei^(ei^oF)&e
*_i32(a,uint32(ef))=eg^(eg^oE)&e
*_i32(a,uint32(ed))=ee^(ee^oD)&e
*_i32(a,uint32(eb))=ec^(ec^oC)&e
ev=l1+480
oM=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
ew=4
oN= *_i32(a,uint32(l1+484))
ex=l0+ew
ey= *_i32(a,uint32(ex))
oO= *_i32(a,uint32(l1+488))
ez=l0+8
eA= *_i32(a,uint32(ez))
oP= *_i32(a,uint32(l1+492))
eB=l0+12
eC= *_i32(a,uint32(eB))
oQ= *_i32(a,uint32(l1+496))
eD=l0+16
eE= *_i32(a,uint32(eD))
oR= *_i32(a,uint32(l1+500))
eF=l0+20
eG= *_i32(a,uint32(eF))
oS= *_i32(a,uint32(l1+504))
eH=l0+24
eI= *_i32(a,uint32(eH))
oT= *_i32(a,uint32(l1+508))
eJ=l0+28
eK= *_i32(a,uint32(eJ))
oU= *_i32(a,uint32(l1+512))
eL=l0+32
eM= *_i32(a,uint32(eL))
oV= *_i32(a,uint32(l1+516))
eN=l0+36
eO= *_i32(a,uint32(eN))
f=0-(int32(uint32(oM)>>2)^int32(uint32((n^ew)&255-1)>>31))
eP= *_i32(a,uint32(l0))
oW= *_i32(a,uint32(ev))
*_i32(a,uint32(l0))=f&(eP^oW)^eP
*_i32(a,uint32(eN))=eO^(eO^oV)&f
*_i32(a,uint32(eL))=eM^(eM^oU)&f
*_i32(a,uint32(eJ))=eK^(eK^oT)&f
*_i32(a,uint32(eH))=eI^(eI^oS)&f
*_i32(a,uint32(eF))=eG^(eG^oR)&f
*_i32(a,uint32(eD))=eE^(eE^oQ)&f
*_i32(a,uint32(eB))=eC^(eC^oP)&f
*_i32(a,uint32(ez))=eA^(eA^oO)&f
*_i32(a,uint32(ex))=ey^(ey^oN)&f
eQ=l0+40
eR= *_i32(a,uint32(eQ))
oX= *_i32(a,uint32(l1+520))
eS=l0+44
eT= *_i32(a,uint32(eS))
oY= *_i32(a,uint32(l1+524))
eU=l0+48
eV= *_i32(a,uint32(eU))
oZ= *_i32(a,uint32(l1+528))
eW=l0+52
eX= *_i32(a,uint32(eW))
o0= *_i32(a,uint32(l1+532))
eY=l0+56
eZ= *_i32(a,uint32(eY))
o1= *_i32(a,uint32(l1+536))
e0=l0+60
e1= *_i32(a,uint32(e0))
o2= *_i32(a,uint32(l1+540))
e2= -64
e3=l0-e2
e4= *_i32(a,uint32(e3))
o3= *_i32(a,uint32(ev-e2))
e5=l0+68
e6= *_i32(a,uint32(e5))
o4= *_i32(a,uint32(l1+548))
e7=l0+72
e8= *_i32(a,uint32(e7))
o5= *_i32(a,uint32(l1+552))
e9=l0+76
fa= *_i32(a,uint32(e9))
o6= *_i32(a,uint32(l1+556))
*_i32(a,uint32(e9))=(fa^o6)&f^fa
*_i32(a,uint32(e7))=e8^(e8^o5)&f
*_i32(a,uint32(e5))=e6^(e6^o4)&f
*_i32(a,uint32(e3))=e4^(e4^o3)&f
*_i32(a,uint32(e0))=e1^(e1^o2)&f
*_i32(a,uint32(eY))=eZ^(eZ^o1)&f
*_i32(a,uint32(eW))=eX^(eX^o0)&f
*_i32(a,uint32(eU))=eV^(eV^oZ)&f
*_i32(a,uint32(eS))=eT^(eT^oY)&f
*_i32(a,uint32(eQ))=eR^(eR^oX)&f
fb=l0+80
fc= *_i32(a,uint32(fb))
o7= *_i32(a,uint32(l1+560))
fd=l0+84
fe= *_i32(a,uint32(fd))
o8= *_i32(a,uint32(l1+564))
ff=l0+88
fg= *_i32(a,uint32(ff))
o9= *_i32(a,uint32(l1+568))
fh=l0+92
fi= *_i32(a,uint32(fh))
pa= *_i32(a,uint32(l1+572))
fj=l0+96
fk= *_i32(a,uint32(fj))
pb= *_i32(a,uint32(l1+576))
fl=l0+100
fm= *_i32(a,uint32(fl))
pc= *_i32(a,uint32(l1+580))
fn=l0+104
fo= *_i32(a,uint32(fn))
pd= *_i32(a,uint32(l1+584))
fp=l0+108
fq= *_i32(a,uint32(fp))
pe= *_i32(a,uint32(l1+588))
fr=l0+112
fs= *_i32(a,uint32(fr))
pf= *_i32(a,uint32(l1+592))
ft=l0+116
fu= *_i32(a,uint32(ft))
pg= *_i32(a,uint32(l1+596))
*_i32(a,uint32(ft))=(fu^pg)&f^fu
*_i32(a,uint32(fr))=fs^(fs^pf)&f
*_i32(a,uint32(fp))=fq^(fq^pe)&f
*_i32(a,uint32(fn))=fo^(fo^pd)&f
*_i32(a,uint32(fl))=fm^(fm^pc)&f
*_i32(a,uint32(fj))=fk^(fk^pb)&f
*_i32(a,uint32(fh))=fi^(fi^pa)&f
*_i32(a,uint32(ff))=fg^(fg^o9)&f
*_i32(a,uint32(fd))=fe^(fe^o8)&f
*_i32(a,uint32(fb))=fc^(fc^o7)&f
fv=l0+120
fw= *_i32(a,uint32(fv))
ph= *_i32(a,uint32(l1+600))
fx=l0+124
fy= *_i32(a,uint32(fx))
pi= *_i32(a,uint32(l1+604))
fz=l0+128
fA= *_i32(a,uint32(fz))
pj= *_i32(a,uint32(l1+608))
fB=l0+132
fC= *_i32(a,uint32(fB))
pk= *_i32(a,uint32(l1+612))
fD=l0+136
fE= *_i32(a,uint32(fD))
pl= *_i32(a,uint32(l1+616))
fF=l0+140
fG= *_i32(a,uint32(fF))
pm= *_i32(a,uint32(l1+620))
fH=l0+144
fI= *_i32(a,uint32(fH))
pn= *_i32(a,uint32(l1+624))
fJ=l0+148
fK= *_i32(a,uint32(fJ))
po= *_i32(a,uint32(l1+628))
fL=l0+152
fM= *_i32(a,uint32(fL))
pp= *_i32(a,uint32(l1+632))
fN=l0+156
fO= *_i32(a,uint32(fN))
pq= *_i32(a,uint32(l1+636))
*_i32(a,uint32(fN))=(fO^pq)&f^fO
*_i32(a,uint32(fL))=fM^(fM^pp)&f
*_i32(a,uint32(fJ))=fK^(fK^po)&f
*_i32(a,uint32(fH))=fI^(fI^pn)&f
*_i32(a,uint32(fF))=fG^(fG^pm)&f
*_i32(a,uint32(fD))=fE^(fE^pl)&f
*_i32(a,uint32(fB))=fC^(fC^pk)&f
*_i32(a,uint32(fz))=fA^(fA^pj)&f
*_i32(a,uint32(fx))=fy^(fy^pi)&f
*_i32(a,uint32(fv))=fw^(fw^ph)&f
fP=l1+640
pr=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
ps= *_i32(a,uint32(l1+644))
fQ=l0+4
fR= *_i32(a,uint32(fQ))
pt= *_i32(a,uint32(l1+648))
fS=l0+8
fT= *_i32(a,uint32(fS))
pu= *_i32(a,uint32(l1+652))
fU=l0+12
fV= *_i32(a,uint32(fU))
pv= *_i32(a,uint32(l1+656))
fW=l0+16
fX= *_i32(a,uint32(fW))
pw= *_i32(a,uint32(l1+660))
fY=l0+20
fZ= *_i32(a,uint32(fY))
px= *_i32(a,uint32(l1+664))
f0=l0+24
f1= *_i32(a,uint32(f0))
py= *_i32(a,uint32(l1+668))
f2=l0+28
f3= *_i32(a,uint32(f2))
pz= *_i32(a,uint32(l1+672))
f4=l0+32
f5= *_i32(a,uint32(f4))
pA= *_i32(a,uint32(l1+676))
f6=l0+36
f7= *_i32(a,uint32(f6))
g=0-(int32(uint32(pr)>>2)^int32(uint32((n^5)&255-1)>>31))
f8= *_i32(a,uint32(l0))
pB= *_i32(a,uint32(fP))
*_i32(a,uint32(l0))=g&(f8^pB)^f8
*_i32(a,uint32(f6))=f7^(f7^pA)&g
*_i32(a,uint32(f4))=f5^(f5^pz)&g
*_i32(a,uint32(f2))=f3^(f3^py)&g
*_i32(a,uint32(f0))=f1^(f1^px)&g
*_i32(a,uint32(fY))=fZ^(fZ^pw)&g
*_i32(a,uint32(fW))=fX^(fX^pv)&g
*_i32(a,uint32(fU))=fV^(fV^pu)&g
*_i32(a,uint32(fS))=fT^(fT^pt)&g
*_i32(a,uint32(fQ))=fR^(fR^ps)&g
f9=l0+40
ga= *_i32(a,uint32(f9))
pC= *_i32(a,uint32(l1+680))
gb=l0+44
gc= *_i32(a,uint32(gb))
pD= *_i32(a,uint32(l1+684))
gd=l0+48
ge= *_i32(a,uint32(gd))
pE= *_i32(a,uint32(l1+688))
gf=l0+52
gg= *_i32(a,uint32(gf))
pF= *_i32(a,uint32(l1+692))
gh=l0+56
gi= *_i32(a,uint32(gh))
pG= *_i32(a,uint32(l1+696))
gj=l0+60
gk= *_i32(a,uint32(gj))
pH= *_i32(a,uint32(l1+700))
gl= -64
gm=l0-gl
gn= *_i32(a,uint32(gm))
pI= *_i32(a,uint32(fP-gl))
gp=l0+68
gq= *_i32(a,uint32(gp))
pJ= *_i32(a,uint32(l1+708))
gr=l0+72
gs= *_i32(a,uint32(gr))
pK= *_i32(a,uint32(l1+712))
gt=l0+76
gu= *_i32(a,uint32(gt))
pL= *_i32(a,uint32(l1+716))
*_i32(a,uint32(gt))=(gu^pL)&g^gu
*_i32(a,uint32(gr))=gs^(gs^pK)&g
*_i32(a,uint32(gp))=gq^(gq^pJ)&g
*_i32(a,uint32(gm))=gn^(gn^pI)&g
*_i32(a,uint32(gj))=gk^(gk^pH)&g
*_i32(a,uint32(gh))=gi^(gi^pG)&g
*_i32(a,uint32(gf))=gg^(gg^pF)&g
*_i32(a,uint32(gd))=ge^(ge^pE)&g
*_i32(a,uint32(gb))=gc^(gc^pD)&g
*_i32(a,uint32(f9))=ga^(ga^pC)&g
gv=l0+80
gw= *_i32(a,uint32(gv))
pM= *_i32(a,uint32(l1+720))
gx=l0+84
gy= *_i32(a,uint32(gx))
pN= *_i32(a,uint32(l1+724))
gz=l0+88
gA= *_i32(a,uint32(gz))
pO= *_i32(a,uint32(l1+728))
gB=l0+92
gC= *_i32(a,uint32(gB))
pP= *_i32(a,uint32(l1+732))
gD=l0+96
gE= *_i32(a,uint32(gD))
pQ= *_i32(a,uint32(l1+736))
gF=l0+100
gG= *_i32(a,uint32(gF))
pR= *_i32(a,uint32(l1+740))
gH=l0+104
gI= *_i32(a,uint32(gH))
pS= *_i32(a,uint32(l1+744))
gJ=l0+108
gK= *_i32(a,uint32(gJ))
pT= *_i32(a,uint32(l1+748))
gL=l0+112
gM= *_i32(a,uint32(gL))
pU= *_i32(a,uint32(l1+752))
gN=l0+116
gO= *_i32(a,uint32(gN))
pV= *_i32(a,uint32(l1+756))
*_i32(a,uint32(gN))=(gO^pV)&g^gO
*_i32(a,uint32(gL))=gM^(gM^pU)&g
*_i32(a,uint32(gJ))=gK^(gK^pT)&g
*_i32(a,uint32(gH))=gI^(gI^pS)&g
*_i32(a,uint32(gF))=gG^(gG^pR)&g
*_i32(a,uint32(gD))=gE^(gE^pQ)&g
*_i32(a,uint32(gB))=gC^(gC^pP)&g
*_i32(a,uint32(gz))=gA^(gA^pO)&g
*_i32(a,uint32(gx))=gy^(gy^pN)&g
*_i32(a,uint32(gv))=gw^(gw^pM)&g
gP=l0+120
gQ= *_i32(a,uint32(gP))
pW= *_i32(a,uint32(l1+760))
gR=l0+124
gS= *_i32(a,uint32(gR))
pX= *_i32(a,uint32(l1+764))
gT=l0+128
gU= *_i32(a,uint32(gT))
pY= *_i32(a,uint32(l1+768))
gV=l0+132
gW= *_i32(a,uint32(gV))
pZ= *_i32(a,uint32(l1+772))
gX=l0+136
gY= *_i32(a,uint32(gX))
p0= *_i32(a,uint32(l1+776))
gZ=l0+140
g0= *_i32(a,uint32(gZ))
p1= *_i32(a,uint32(l1+780))
g1=l0+144
g2= *_i32(a,uint32(g1))
p2= *_i32(a,uint32(l1+784))
g3=l0+148
g4= *_i32(a,uint32(g3))
p3= *_i32(a,uint32(l1+788))
g5=l0+152
g6= *_i32(a,uint32(g5))
p4= *_i32(a,uint32(l1+792))
g7=l0+156
g8= *_i32(a,uint32(g7))
p5= *_i32(a,uint32(l1+796))
*_i32(a,uint32(g7))=(g8^p5)&g^g8
*_i32(a,uint32(g5))=g6^(g6^p4)&g
*_i32(a,uint32(g3))=g4^(g4^p3)&g
*_i32(a,uint32(g1))=g2^(g2^p2)&g
*_i32(a,uint32(gZ))=g0^(g0^p1)&g
*_i32(a,uint32(gX))=gY^(gY^p0)&g
*_i32(a,uint32(gV))=gW^(gW^pZ)&g
*_i32(a,uint32(gT))=gU^(gU^pY)&g
*_i32(a,uint32(gR))=gS^(gS^pX)&g
*_i32(a,uint32(gP))=gQ^(gQ^pW)&g
g9=l1+800
p6=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
p7= *_i32(a,uint32(l1+804))
ha=l0+4
hb= *_i32(a,uint32(ha))
p8= *_i32(a,uint32(l1+808))
hc=l0+8
hd= *_i32(a,uint32(hc))
p9= *_i32(a,uint32(l1+812))
he=l0+12
hf= *_i32(a,uint32(he))
qa= *_i32(a,uint32(l1+816))
hg=l0+16
hh= *_i32(a,uint32(hg))
qb= *_i32(a,uint32(l1+820))
hi=l0+20
hj= *_i32(a,uint32(hi))
qc= *_i32(a,uint32(l1+824))
hk=l0+24
hl= *_i32(a,uint32(hk))
qd= *_i32(a,uint32(l1+828))
hm=l0+28
hn= *_i32(a,uint32(hm))
qe= *_i32(a,uint32(l1+832))
ho=l0+32
hp= *_i32(a,uint32(ho))
qf= *_i32(a,uint32(l1+836))
hq=l0+36
hr= *_i32(a,uint32(hq))
h=0-(int32(uint32(p6)>>2)^int32(uint32((n^6)&255-1)>>31))
hs= *_i32(a,uint32(l0))
qg= *_i32(a,uint32(g9))
*_i32(a,uint32(l0))=h&(hs^qg)^hs
*_i32(a,uint32(hq))=hr^(hr^qf)&h
*_i32(a,uint32(ho))=hp^(hp^qe)&h
*_i32(a,uint32(hm))=hn^(hn^qd)&h
*_i32(a,uint32(hk))=hl^(hl^qc)&h
*_i32(a,uint32(hi))=hj^(hj^qb)&h
*_i32(a,uint32(hg))=hh^(hh^qa)&h
*_i32(a,uint32(he))=hf^(hf^p9)&h
*_i32(a,uint32(hc))=hd^(hd^p8)&h
*_i32(a,uint32(ha))=hb^(hb^p7)&h
ht=l0+40
hu= *_i32(a,uint32(ht))
qh= *_i32(a,uint32(l1+840))
hv=l0+44
hw= *_i32(a,uint32(hv))
qi= *_i32(a,uint32(l1+844))
hx=l0+48
hy= *_i32(a,uint32(hx))
qj= *_i32(a,uint32(l1+848))
hz=l0+52
hA= *_i32(a,uint32(hz))
qk= *_i32(a,uint32(l1+852))
hB=l0+56
hC= *_i32(a,uint32(hB))
ql= *_i32(a,uint32(l1+856))
hD=l0+60
hE= *_i32(a,uint32(hD))
qm= *_i32(a,uint32(l1+860))
hF= -64
hG=l0-hF
hH= *_i32(a,uint32(hG))
qn= *_i32(a,uint32(g9-hF))
hI=l0+68
hJ= *_i32(a,uint32(hI))
qo= *_i32(a,uint32(l1+868))
hK=l0+72
hL= *_i32(a,uint32(hK))
qp= *_i32(a,uint32(l1+872))
hM=l0+76
hN= *_i32(a,uint32(hM))
qq= *_i32(a,uint32(l1+876))
*_i32(a,uint32(hM))=(hN^qq)&h^hN
*_i32(a,uint32(hK))=hL^(hL^qp)&h
*_i32(a,uint32(hI))=hJ^(hJ^qo)&h
*_i32(a,uint32(hG))=hH^(hH^qn)&h
*_i32(a,uint32(hD))=hE^(hE^qm)&h
*_i32(a,uint32(hB))=hC^(hC^ql)&h
*_i32(a,uint32(hz))=hA^(hA^qk)&h
*_i32(a,uint32(hx))=hy^(hy^qj)&h
*_i32(a,uint32(hv))=hw^(hw^qi)&h
*_i32(a,uint32(ht))=hu^(hu^qh)&h
hO=l0+80
hP= *_i32(a,uint32(hO))
qr= *_i32(a,uint32(l1+880))
hQ=l0+84
hR= *_i32(a,uint32(hQ))
qs= *_i32(a,uint32(l1+884))
hS=l0+88
hT= *_i32(a,uint32(hS))
qt= *_i32(a,uint32(l1+888))
hU=l0+92
hV= *_i32(a,uint32(hU))
qu= *_i32(a,uint32(l1+892))
hW=l0+96
hX= *_i32(a,uint32(hW))
qv= *_i32(a,uint32(l1+896))
hY=l0+100
hZ= *_i32(a,uint32(hY))
qw= *_i32(a,uint32(l1+900))
h0=l0+104
h1= *_i32(a,uint32(h0))
qx= *_i32(a,uint32(l1+904))
h2=l0+108
h3= *_i32(a,uint32(h2))
qy= *_i32(a,uint32(l1+908))
h4=l0+112
h5= *_i32(a,uint32(h4))
qz= *_i32(a,uint32(l1+912))
h6=l0+116
h7= *_i32(a,uint32(h6))
qA= *_i32(a,uint32(l1+916))
*_i32(a,uint32(h6))=(h7^qA)&h^h7
*_i32(a,uint32(h4))=h5^(h5^qz)&h
*_i32(a,uint32(h2))=h3^(h3^qy)&h
*_i32(a,uint32(h0))=h1^(h1^qx)&h
*_i32(a,uint32(hY))=hZ^(hZ^qw)&h
*_i32(a,uint32(hW))=hX^(hX^qv)&h
*_i32(a,uint32(hU))=hV^(hV^qu)&h
*_i32(a,uint32(hS))=hT^(hT^qt)&h
*_i32(a,uint32(hQ))=hR^(hR^qs)&h
*_i32(a,uint32(hO))=hP^(hP^qr)&h
h8=l0+120
h9= *_i32(a,uint32(h8))
qB= *_i32(a,uint32(l1+920))
ia=l0+124
ib= *_i32(a,uint32(ia))
qC= *_i32(a,uint32(l1+924))
ic=l0+128
id= *_i32(a,uint32(ic))
qD= *_i32(a,uint32(l1+928))
ie=l0+132
ig= *_i32(a,uint32(ie))
qE= *_i32(a,uint32(l1+932))
ih=l0+136
ii= *_i32(a,uint32(ih))
qF= *_i32(a,uint32(l1+936))
ij=l0+140
ik= *_i32(a,uint32(ij))
qG= *_i32(a,uint32(l1+940))
il=l0+144
im= *_i32(a,uint32(il))
qH= *_i32(a,uint32(l1+944))
in=l0+148
io= *_i32(a,uint32(in))
qI= *_i32(a,uint32(l1+948))
ip=l0+152
iq= *_i32(a,uint32(ip))
qJ= *_i32(a,uint32(l1+952))
ir=l0+156
is= *_i32(a,uint32(ir))
qK= *_i32(a,uint32(l1+956))
*_i32(a,uint32(ir))=(is^qK)&h^is
*_i32(a,uint32(ip))=iq^(iq^qJ)&h
*_i32(a,uint32(in))=io^(io^qI)&h
*_i32(a,uint32(il))=im^(im^qH)&h
*_i32(a,uint32(ij))=ik^(ik^qG)&h
*_i32(a,uint32(ih))=ii^(ii^qF)&h
*_i32(a,uint32(ie))=ig^(ig^qE)&h
*_i32(a,uint32(ic))=id^(id^qD)&h
*_i32(a,uint32(ia))=ib^(ib^qC)&h
*_i32(a,uint32(h8))=h9^(h9^qB)&h
it=l1+960
qL=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
qM= *_i32(a,uint32(l1+964))
iu=l0+4
iv= *_i32(a,uint32(iu))
qN= *_i32(a,uint32(l1+968))
iw=l0+8
ix= *_i32(a,uint32(iw))
qO= *_i32(a,uint32(l1+972))
iy=l0+12
iz= *_i32(a,uint32(iy))
qP= *_i32(a,uint32(l1+976))
iA=l0+16
iB= *_i32(a,uint32(iA))
qQ= *_i32(a,uint32(l1+980))
iC=l0+20
iD= *_i32(a,uint32(iC))
qR= *_i32(a,uint32(l1+984))
iE=l0+24
iF= *_i32(a,uint32(iE))
qS= *_i32(a,uint32(l1+988))
iG=l0+28
iH= *_i32(a,uint32(iG))
qT= *_i32(a,uint32(l1+992))
iI=l0+32
iJ= *_i32(a,uint32(iI))
qU= *_i32(a,uint32(l1+996))
iK=l0+36
iL= *_i32(a,uint32(iK))
i=0-(int32(uint32(qL)>>2)^int32(uint32((n^7)&255-1)>>31))
iM= *_i32(a,uint32(l0))
qV= *_i32(a,uint32(it))
*_i32(a,uint32(l0))=i&(iM^qV)^iM
*_i32(a,uint32(iK))=iL^(iL^qU)&i
*_i32(a,uint32(iI))=iJ^(iJ^qT)&i
*_i32(a,uint32(iG))=iH^(iH^qS)&i
*_i32(a,uint32(iE))=iF^(iF^qR)&i
*_i32(a,uint32(iC))=iD^(iD^qQ)&i
*_i32(a,uint32(iA))=iB^(iB^qP)&i
*_i32(a,uint32(iy))=iz^(iz^qO)&i
*_i32(a,uint32(iw))=ix^(ix^qN)&i
*_i32(a,uint32(iu))=iv^(iv^qM)&i
iN=l0+40
iO= *_i32(a,uint32(iN))
qW= *_i32(a,uint32(l1+1000))
iP=l0+44
iQ= *_i32(a,uint32(iP))
qX= *_i32(a,uint32(l1+1004))
iR=l0+48
iS= *_i32(a,uint32(iR))
qY= *_i32(a,uint32(l1+1008))
iT=l0+52
iU= *_i32(a,uint32(iT))
qZ= *_i32(a,uint32(l1+1012))
iV=l0+56
iW= *_i32(a,uint32(iV))
q0= *_i32(a,uint32(l1+1016))
iX=l0+60
iY= *_i32(a,uint32(iX))
q1= *_i32(a,uint32(l1+1020))
iZ= -64
i0=l0-iZ
i1= *_i32(a,uint32(i0))
q2= *_i32(a,uint32(it-iZ))
i2=l0+68
i3= *_i32(a,uint32(i2))
q3= *_i32(a,uint32(l1+1028))
i4=l0+72
i5= *_i32(a,uint32(i4))
q4= *_i32(a,uint32(l1+1032))
i6=l0+76
i7= *_i32(a,uint32(i6))
q5= *_i32(a,uint32(l1+1036))
*_i32(a,uint32(i6))=(i7^q5)&i^i7
*_i32(a,uint32(i4))=i5^(i5^q4)&i
*_i32(a,uint32(i2))=i3^(i3^q3)&i
*_i32(a,uint32(i0))=i1^(i1^q2)&i
*_i32(a,uint32(iX))=iY^(iY^q1)&i
*_i32(a,uint32(iV))=iW^(iW^q0)&i
*_i32(a,uint32(iT))=iU^(iU^qZ)&i
*_i32(a,uint32(iR))=iS^(iS^qY)&i
*_i32(a,uint32(iP))=iQ^(iQ^qX)&i
*_i32(a,uint32(iN))=iO^(iO^qW)&i
i8=l0+80
i9= *_i32(a,uint32(i8))
q6= *_i32(a,uint32(l1+1040))
ja=l0+84
jb= *_i32(a,uint32(ja))
q7= *_i32(a,uint32(l1+1044))
jc=l0+88
jd= *_i32(a,uint32(jc))
q8= *_i32(a,uint32(l1+1048))
je=l0+92
jf= *_i32(a,uint32(je))
q9= *_i32(a,uint32(l1+1052))
jg=l0+96
jh= *_i32(a,uint32(jg))
ra= *_i32(a,uint32(l1+1056))
ji=l0+100
jj= *_i32(a,uint32(ji))
rb= *_i32(a,uint32(l1+1060))
jk=l0+104
jl= *_i32(a,uint32(jk))
rc= *_i32(a,uint32(l1+1064))
jm=l0+108
jn= *_i32(a,uint32(jm))
rd= *_i32(a,uint32(l1+1068))
jo=l0+112
jp= *_i32(a,uint32(jo))
re= *_i32(a,uint32(l1+1072))
jq=l0+116
jr= *_i32(a,uint32(jq))
rf= *_i32(a,uint32(l1+1076))
*_i32(a,uint32(jq))=(jr^rf)&i^jr
*_i32(a,uint32(jo))=jp^(jp^re)&i
*_i32(a,uint32(jm))=jn^(jn^rd)&i
*_i32(a,uint32(jk))=jl^(jl^rc)&i
*_i32(a,uint32(ji))=jj^(jj^rb)&i
*_i32(a,uint32(jg))=jh^(jh^ra)&i
*_i32(a,uint32(je))=jf^(jf^q9)&i
*_i32(a,uint32(jc))=jd^(jd^q8)&i
*_i32(a,uint32(ja))=jb^(jb^q7)&i
*_i32(a,uint32(i8))=i9^(i9^q6)&i
js=l0+120
jt= *_i32(a,uint32(js))
rg= *_i32(a,uint32(l1+1080))
ju=l0+124
jv= *_i32(a,uint32(ju))
rh= *_i32(a,uint32(l1+1084))
jw=l0+128
jx= *_i32(a,uint32(jw))
ri= *_i32(a,uint32(l1+1088))
jy=l0+132
jz= *_i32(a,uint32(jy))
rj= *_i32(a,uint32(l1+1092))
jA=l0+136
jB= *_i32(a,uint32(jA))
rk= *_i32(a,uint32(l1+1096))
jC=l0+140
jD= *_i32(a,uint32(jC))
rl= *_i32(a,uint32(l1+1100))
jE=l0+144
jF= *_i32(a,uint32(jE))
rm= *_i32(a,uint32(l1+1104))
jG=l0+148
jH= *_i32(a,uint32(jG))
rn= *_i32(a,uint32(l1+1108))
jI=l0+152
jJ= *_i32(a,uint32(jI))
ro= *_i32(a,uint32(l1+1112))
jK=l0+156
jL= *_i32(a,uint32(jK))
rp= *_i32(a,uint32(l1+1116))
*_i32(a,uint32(jK))=(jL^rp)&i^jL
*_i32(a,uint32(jI))=jJ^(jJ^ro)&i
*_i32(a,uint32(jG))=jH^(jH^rn)&i
*_i32(a,uint32(jE))=jF^(jF^rm)&i
*_i32(a,uint32(jC))=jD^(jD^rl)&i
*_i32(a,uint32(jA))=jB^(jB^rk)&i
*_i32(a,uint32(jy))=jz^(jz^rj)&i
*_i32(a,uint32(jw))=jx^(jx^ri)&i
*_i32(a,uint32(ju))=jv^(jv^rh)&i
*_i32(a,uint32(js))=jt^(jt^rg)&i
jM=l1+1120
rq=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
jN=8
rr= *_i32(a,uint32(l1+1124))
jO=l0+4
jP= *_i32(a,uint32(jO))
rs= *_i32(a,uint32(l1+1128))
jQ=l0+jN
jR= *_i32(a,uint32(jQ))
rt= *_i32(a,uint32(l1+1132))
jS=l0+12
jT= *_i32(a,uint32(jS))
ru= *_i32(a,uint32(l1+1136))
jU=l0+16
jV= *_i32(a,uint32(jU))
rv= *_i32(a,uint32(l1+1140))
jW=l0+20
jX= *_i32(a,uint32(jW))
rw= *_i32(a,uint32(l1+1144))
jY=l0+24
jZ= *_i32(a,uint32(jY))
rx= *_i32(a,uint32(l1+1148))
j0=l0+28
j1= *_i32(a,uint32(j0))
ry= *_i32(a,uint32(l1+1152))
j2=l0+32
j3= *_i32(a,uint32(j2))
rz= *_i32(a,uint32(l1+1156))
j4=l0+36
j5= *_i32(a,uint32(j4))
j=0-(int32(uint32(rq)>>2)^int32(uint32((n^jN)&255-1)>>31))
j6= *_i32(a,uint32(l0))
rA= *_i32(a,uint32(jM))
*_i32(a,uint32(l0))=j&(j6^rA)^j6
*_i32(a,uint32(j4))=j5^(j5^rz)&j
*_i32(a,uint32(j2))=j3^(j3^ry)&j
*_i32(a,uint32(j0))=j1^(j1^rx)&j
*_i32(a,uint32(jY))=jZ^(jZ^rw)&j
*_i32(a,uint32(jW))=jX^(jX^rv)&j
*_i32(a,uint32(jU))=jV^(jV^ru)&j
*_i32(a,uint32(jS))=jT^(jT^rt)&j
*_i32(a,uint32(jQ))=jR^(jR^rs)&j
*_i32(a,uint32(jO))=jP^(jP^rr)&j
j7=l0+40
j8= *_i32(a,uint32(j7))
rB= *_i32(a,uint32(l1+1160))
j9=l0+44
ka= *_i32(a,uint32(j9))
rC= *_i32(a,uint32(l1+1164))
kb=l0+48
kc= *_i32(a,uint32(kb))
rD= *_i32(a,uint32(l1+1168))
kd=l0+52
ke= *_i32(a,uint32(kd))
rE= *_i32(a,uint32(l1+1172))
kf=l0+56
kg= *_i32(a,uint32(kf))
rF= *_i32(a,uint32(l1+1176))
kh=l0+60
ki= *_i32(a,uint32(kh))
rG= *_i32(a,uint32(l1+1180))
kj= -64
kk=l0-kj
kl= *_i32(a,uint32(kk))
rH= *_i32(a,uint32(jM-kj))
km=l0+68
kn= *_i32(a,uint32(km))
rI= *_i32(a,uint32(l1+1188))
ko=l0+72
kp= *_i32(a,uint32(ko))
rJ= *_i32(a,uint32(l1+1192))
kq=l0+76
kr= *_i32(a,uint32(kq))
rK= *_i32(a,uint32(l1+1196))
*_i32(a,uint32(kq))=(kr^rK)&j^kr
*_i32(a,uint32(ko))=kp^(kp^rJ)&j
*_i32(a,uint32(km))=kn^(kn^rI)&j
*_i32(a,uint32(kk))=kl^(kl^rH)&j
*_i32(a,uint32(kh))=ki^(ki^rG)&j
*_i32(a,uint32(kf))=kg^(kg^rF)&j
*_i32(a,uint32(kd))=ke^(ke^rE)&j
*_i32(a,uint32(kb))=kc^(kc^rD)&j
*_i32(a,uint32(j9))=ka^(ka^rC)&j
*_i32(a,uint32(j7))=j8^(j8^rB)&j
ks=l0+80
kt= *_i32(a,uint32(ks))
rL= *_i32(a,uint32(l1+1200))
ku=l0+84
kv= *_i32(a,uint32(ku))
rM= *_i32(a,uint32(l1+1204))
kw=l0+88
kx= *_i32(a,uint32(kw))
rN= *_i32(a,uint32(l1+1208))
ky=l0+92
kz= *_i32(a,uint32(ky))
rO= *_i32(a,uint32(l1+1212))
kA=l0+96
kB= *_i32(a,uint32(kA))
rP= *_i32(a,uint32(l1+1216))
kC=l0+100
kD= *_i32(a,uint32(kC))
rQ= *_i32(a,uint32(l1+1220))
kE=l0+104
kF= *_i32(a,uint32(kE))
rR= *_i32(a,uint32(l1+1224))
kG=l0+108
kH= *_i32(a,uint32(kG))
rS= *_i32(a,uint32(l1+1228))
kI=l0+112
kJ= *_i32(a,uint32(kI))
rT= *_i32(a,uint32(l1+1232))
kK=l0+116
kL= *_i32(a,uint32(kK))
rU= *_i32(a,uint32(l1+1236))
*_i32(a,uint32(kK))=(kL^rU)&j^kL
*_i32(a,uint32(kI))=kJ^(kJ^rT)&j
*_i32(a,uint32(kG))=kH^(kH^rS)&j
*_i32(a,uint32(kE))=kF^(kF^rR)&j
*_i32(a,uint32(kC))=kD^(kD^rQ)&j
*_i32(a,uint32(kA))=kB^(kB^rP)&j
*_i32(a,uint32(ky))=kz^(kz^rO)&j
*_i32(a,uint32(kw))=kx^(kx^rN)&j
*_i32(a,uint32(ku))=kv^(kv^rM)&j
*_i32(a,uint32(ks))=kt^(kt^rL)&j
kM=l0+120
kN= *_i32(a,uint32(kM))
rV= *_i32(a,uint32(l1+1240))
kO=l0+124
kP= *_i32(a,uint32(kO))
rW= *_i32(a,uint32(l1+1244))
kQ=l0+128
kR= *_i32(a,uint32(kQ))
rX= *_i32(a,uint32(l1+1248))
kS=l0+132
kT= *_i32(a,uint32(kS))
rY= *_i32(a,uint32(l1+1252))
kU=l0+136
kV= *_i32(a,uint32(kU))
rZ= *_i32(a,uint32(l1+1256))
kW=l0+140
kX= *_i32(a,uint32(kW))
r0= *_i32(a,uint32(l1+1260))
kY=l0+144
kZ= *_i32(a,uint32(kY))
r1= *_i32(a,uint32(l1+1264))
k0=l0+148
k1= *_i32(a,uint32(k0))
r2= *_i32(a,uint32(l1+1268))
k2=l0+152
k3= *_i32(a,uint32(k2))
r3= *_i32(a,uint32(l1+1272))
k4=l0+156
k5= *_i32(a,uint32(k4))
r4= *_i32(a,uint32(l1+1276))
*_i32(a,uint32(k4))=(k5^r4)&j^k5
*_i32(a,uint32(k2))=k3^(k3^r3)&j
*_i32(a,uint32(k0))=k1^(k1^r2)&j
*_i32(a,uint32(kY))=kZ^(kZ^r1)&j
*_i32(a,uint32(kW))=kX^(kX^r0)&j
*_i32(a,uint32(kU))=kV^(kV^rZ)&j
*_i32(a,uint32(kS))=kT^(kT^rY)&j
*_i32(a,uint32(kQ))=kR^(kR^rX)&j
*_i32(a,uint32(kO))=kP^(kP^rW)&j
*_i32(a,uint32(kM))=kN^(kN^rV)&j
k6=72
E=l0+k6
sT= *_i64(a,uint32(E))
*_i64(a,uint32(b)+32)=sT
k7= -64
F=l0-k7
sU= *_i64(a,uint32(F))
*_i64(a,uint32(b)+24)=sU
k8=56
G=l0+k8
sV= *_i64(a,uint32(G))
*_i64(a,uint32(b)+16)=sV
k9=48
H=l0+k9
sW= *_i64(a,uint32(H))
*_i64(a,uint32(b)+8)=sW
la=40
I=l0+la
sX= *_i64(a,uint32(I))
*_i64(a,uint32(b))=sX
sY= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+40)=sY
sZ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+48)=sZ
s0= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+56)=s0
s1= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+64)=s1
s2= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+72)=s2
lb=112
J=l0+lb
s3= *_i64(a,uint32(J))
*_i64(a,uint32(b)+112)=s3
lc=104
K=l0+lc
s4= *_i64(a,uint32(K))
*_i64(a,uint32(b)+104)=s4
ld=96
L=l0+ld
s5= *_i64(a,uint32(L))
*_i64(a,uint32(b)+96)=s5
le=88
N=l0+le
s6= *_i64(a,uint32(N))
*_i64(a,uint32(b)+88)=s6
lf=80
O=l0+lf
s7= *_i64(a,uint32(O))
*_i64(a,uint32(b)+80)=s7
lg=120
P=l0+lg
r5= *_i32(a,uint32(P))
lh=124
Q=l0+lh
r6= *_i32(a,uint32(Q))
li=128
R=l0+li
r7= *_i32(a,uint32(R))
lj=132
S=l0+lj
r8= *_i32(a,uint32(S))
lk=136
T=l0+lk
r9= *_i32(a,uint32(T))
ll=140
U=l0+ll
sa= *_i32(a,uint32(U))
lm=144
V=l0+lm
sb= *_i32(a,uint32(V))
ln=148
W=l0+ln
sc= *_i32(a,uint32(W))
lo=152
X=l0+lo
sd= *_i32(a,uint32(X))
l=0
lp=156
Y=l0+lp
se= *_i32(a,uint32(Y))
*_i32(a,uint32(b)+156)=l-se
*_i32(a,uint32(b)+152)=l-sd
*_i32(a,uint32(b)+148)=l-sc
*_i32(a,uint32(b)+144)=l-sb
*_i32(a,uint32(b)+140)=l-sa
*_i32(a,uint32(b)+136)=l-r9
*_i32(a,uint32(b)+132)=l-r8
*_i32(a,uint32(b)+128)=l-r7
*_i32(a,uint32(b)+124)=l-r6
*_i32(a,uint32(b)+120)=l-r5
lq=4
sf= *_i32(a,uint32(b+lq))
lr=l0+lq
ls= *_i32(a,uint32(lr))
lt=8
sg= *_i32(a,uint32(b+lt))
lu=l0+lt
lv= *_i32(a,uint32(lu))
lw=12
sh= *_i32(a,uint32(b+lw))
lx=l0+lw
ly= *_i32(a,uint32(lx))
lz=16
si= *_i32(a,uint32(b+lz))
lA=l0+lz
lB= *_i32(a,uint32(lA))
lC=20
sj= *_i32(a,uint32(b+lC))
lD=l0+lC
lE= *_i32(a,uint32(lD))
lF=24
sk= *_i32(a,uint32(b+lF))
lG=l0+lF
lH= *_i32(a,uint32(lG))
lI=28
sl= *_i32(a,uint32(b+lI))
lJ=l0+lI
lK= *_i32(a,uint32(lJ))
lL=32
sm= *_i32(a,uint32(b+lL))
lM=l0+lL
lN= *_i32(a,uint32(lM))
lO=36
sn= *_i32(a,uint32(b+lO))
lP=l0+lO
lQ= *_i32(a,uint32(lP))
k=l-ak
lR= *_i32(a,uint32(l0))
so= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=k&(lR^so)^lR
*_i32(a,uint32(lP))=lQ^(lQ^sn)&k
*_i32(a,uint32(lM))=lN^(lN^sm)&k
*_i32(a,uint32(lJ))=lK^(lK^sl)&k
*_i32(a,uint32(lG))=lH^(lH^sk)&k
*_i32(a,uint32(lD))=lE^(lE^sj)&k
*_i32(a,uint32(lA))=lB^(lB^si)&k
*_i32(a,uint32(lx))=ly^(ly^sh)&k
*_i32(a,uint32(lu))=lv^(lv^sg)&k
*_i32(a,uint32(lr))=ls^(ls^sf)&k
lS= *_i32(a,uint32(I))
sp= *_i32(a,uint32(b+la))
lT=44
lU=l0+lT
lV= *_i32(a,uint32(lU))
sq= *_i32(a,uint32(b+lT))
lW= *_i32(a,uint32(H))
sr= *_i32(a,uint32(b+k9))
lX=52
lY=l0+lX
lZ= *_i32(a,uint32(lY))
ss= *_i32(a,uint32(b+lX))
l3= *_i32(a,uint32(G))
st= *_i32(a,uint32(b+k8))
l4=60
l5=l0+l4
l6= *_i32(a,uint32(l5))
su= *_i32(a,uint32(b+l4))
l7= *_i32(a,uint32(F))
sv= *_i32(a,uint32(b-k7))
l8=68
l9=l0+l8
ma= *_i32(a,uint32(l9))
sw= *_i32(a,uint32(b+l8))
mb= *_i32(a,uint32(E))
sx= *_i32(a,uint32(b+k6))
mc=76
md=l0+mc
me= *_i32(a,uint32(md))
sy= *_i32(a,uint32(b+mc))
*_i32(a,uint32(md))=(me^sy)&k^me
*_i32(a,uint32(E))=mb^(mb^sx)&k
*_i32(a,uint32(l9))=ma^(ma^sw)&k
*_i32(a,uint32(F))=l7^(l7^sv)&k
*_i32(a,uint32(l5))=l6^(l6^su)&k
*_i32(a,uint32(G))=l3^(l3^st)&k
*_i32(a,uint32(lY))=lZ^(lZ^ss)&k
*_i32(a,uint32(H))=lW^(lW^sr)&k
*_i32(a,uint32(lU))=lV^(lV^sq)&k
*_i32(a,uint32(I))=lS^(lS^sp)&k
mf= *_i32(a,uint32(O))
sz= *_i32(a,uint32(b+lf))
mg=84
mh=l0+mg
mi= *_i32(a,uint32(mh))
sA= *_i32(a,uint32(b+mg))
mj= *_i32(a,uint32(N))
sB= *_i32(a,uint32(b+le))
mk=92
ml=l0+mk
mm= *_i32(a,uint32(ml))
sC= *_i32(a,uint32(b+mk))
mn= *_i32(a,uint32(L))
sD= *_i32(a,uint32(b+ld))
mo=100
mp=l0+mo
mq= *_i32(a,uint32(mp))
sE= *_i32(a,uint32(b+mo))
mr= *_i32(a,uint32(K))
sF= *_i32(a,uint32(b+lc))
ms=108
mt=l0+ms
mu= *_i32(a,uint32(mt))
sG= *_i32(a,uint32(b+ms))
mv= *_i32(a,uint32(J))
sH= *_i32(a,uint32(b+lb))
mw=116
mx=l0+mw
my= *_i32(a,uint32(mx))
sI= *_i32(a,uint32(b+mw))
*_i32(a,uint32(mx))=(my^sI)&k^my
*_i32(a,uint32(J))=mv^(mv^sH)&k
*_i32(a,uint32(mt))=mu^(mu^sG)&k
*_i32(a,uint32(K))=mr^(mr^sF)&k
*_i32(a,uint32(mp))=mq^(mq^sE)&k
*_i32(a,uint32(L))=mn^(mn^sD)&k
*_i32(a,uint32(ml))=mm^(mm^sC)&k
*_i32(a,uint32(N))=mj^(mj^sB)&k
*_i32(a,uint32(mh))=mi^(mi^sA)&k
*_i32(a,uint32(O))=mf^(mf^sz)&k
mz= *_i32(a,uint32(P))
sJ= *_i32(a,uint32(b+lg))
mA= *_i32(a,uint32(Q))
sK= *_i32(a,uint32(b+lh))
mB= *_i32(a,uint32(R))
sL= *_i32(a,uint32(b+li))
mC= *_i32(a,uint32(S))
sM= *_i32(a,uint32(b+lj))
mD= *_i32(a,uint32(T))
sN= *_i32(a,uint32(b+lk))
mE= *_i32(a,uint32(U))
sO= *_i32(a,uint32(b+ll))
mF= *_i32(a,uint32(V))
sP= *_i32(a,uint32(b+lm))
mG= *_i32(a,uint32(W))
sQ= *_i32(a,uint32(b+ln))
mH= *_i32(a,uint32(X))
sR= *_i32(a,uint32(b+lo))
mI= *_i32(a,uint32(Y))
sS= *_i32(a,uint32(b+lp))
*_i32(a,uint32(Y))=(mI^sS)&k^mI
*_i32(a,uint32(X))=mH^(mH^sR)&k
*_i32(a,uint32(W))=mG^(mG^sQ)&k
*_i32(a,uint32(V))=mF^(mF^sP)&k
*_i32(a,uint32(U))=mE^(mE^sO)&k
*_i32(a,uint32(T))=mD^(mD^sN)&k
*_i32(a,uint32(S))=mC^(mC^sM)&k
*_i32(a,uint32(R))=mB^(mB^sL)&k
*_i32(a,uint32(Q))=mA^(mA^sK)&k
*_i32(a,uint32(P))=mz^(mz^sJ)&k
m.G0=b+160
return
}
func Fn37147(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,aN,b,h,U,i,aO,l,V,W,aP,aQ,aR,aS,aT,X int32
var aU,aV,j,aW,aX,Y,Z,s,aY,aa,ab,aZ,ac,a0,a1,a2 int32
var a3,a4,c,e,t,u,a5,v,a6,ad,ae,af,ag,A,ah,ai int32
var aj,B,ak,al,am,an,w,C,ao,D,ap,aq,ar,E,as,at int32
var F,G,H,au,av,I,J,K,aw,a7,a8,a9,n,ba,bb,bc int32
var bd,x,be,ax,o,ay,bf,L,N,O,az,bg,aA,p,P,Q int32
var R,aB,bh,aC,q,aD,aE,S,aF,aG,y,aH,aI,bi,T,bj int32
var g,aJ,bk,bl,bm,aK,bn,d,bo,z,bp,bq,br,bs,bt,bu int32
var bv,aL,bw,bx,by,bz,bA,bB,aM,bC,f int32
var bD,bE,bF,bG,k int64
r=0
aN=m.G0
b=aN-80
m.G0=b
h= -1
if l0==r{f=h
goto b
}
if l1==0{goto m
}
if l2==0{goto n
}
U=123
i= *_i32(a,uint32(l0))
aO=int32(*_u8(a,uint32(l1)))
if aO==U{goto o
}
aV= *_i32(a,uint32(l0)+204)
j=Fn37104(m,aV,l1,b+76)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(b)+76)
if aX==0{goto p
}
Y= *_i32(a,uint32(i)+16)
if Y==0{goto h
}
Z= *_i32(a,uint32(Y)+12)
if Z==0{goto h
}
s=Z
q:aY= *_i32(a,uint32(s)+4)
if aY==1{goto r
}
aa= *_i32(a,uint32(s)+24)
if aa!=0{s=aa
goto q
}
h:ab=0
s:aZ= *_i32(a,uint32(b)+76)
ac=Fn15433(m,ab,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if ac==0{goto t
}
a3= *_i32(a,uint32(ac)+8)
if j!=0{c=j
e=a3
goto c
}
f=h
b:m.G0=b+80
return f
m:f=0
goto b
n:f=0
goto b
c:t= *_i32(a,uint32(l0)+96)
u=0
a5=m.G0
v=a5-16
m.G0=v
if t==u{n=u
goto d
}
if c==0{n=u
goto d
}
a6= *_i32(a,uint32(t)+4)
if a6==0{n=u
goto d
}
ad= *_i32(a,uint32(t)+16)
ae=base.I32_rotl(ad,int32(15))
af=ad^15104
ag=int32(*_u8(a,uint32(c)))
if ag!=0{goto u
}
am=ae
an=af
v:w=an*9
C=base.I32_rotl(am+w,int32(7))*5
if e==0{F=C
G=w
goto i
}
ao=int32(*_u8(a,uint32(e)))
if ao==0{F=C
G=w
goto i
}
D=e+1
ap=ao
aq=C
ar=w
w:E=(ar+ap&255)*9
as=base.I32_rotl(E+aq,int32(7))*5
at=int32(*_u8(a,uint32(D)))
if at!=0{D=D+1
ap=at
aq=as
ar=E
goto w
}
F=as
G=E
i:H=0
au=G*9
av=5
I=base.I32_rotl(F+au,int32(7))*av
J=I^au+base.I32_rotl(I,int32(14))
K=J^I+base.I32_rotl(J,int32(26))
aw=K^J+base.I32_rotl(K,av)
a7=Fn15170(m,t,c,e,H,aw^K+base.I32_rotl(aw,int32(24)),v+12)
a=m.M
a8= *_i32(a,uint32(v)+12)
if a8==H{n=H
goto d
}
a9= *_i32(a,uint32(a7)+16)
n=a9
d:m.G0=v+16
if n!=0{goto x
}
y:bb= *_i32(a,uint32(l0)+96)
if bb==0{goto z
}
A:if i!=0{goto B
}
C:aH= *_i32(a,uint32(l0))
aI=0
if l3==aI{aK=aI
goto j
}
bi= *_i32(a,uint32(l0)+88)
T=Fn16239(m,bi,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if T!=0{goto D
}
E: *_i32(a,uint32(b)+16)=c
Fn37099(m,l0,aH,0,9767488,b+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
f=h
goto b
F: *_i32(a,uint32(b)+48)=l1
Fn37099(m,l0,i,0,9741719,b+48)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
c=l1
e=r
goto c
o:l=1
V=U
G:W=V&255
if W==0{goto F
}
if W!=125{goto H
}
aQ= *_i32(a,uint32(l0)+204)
aR=Fn15102(m,aQ,l1+1,l-2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+204)
X=Fn15102(m,aT,l1+l,-1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if X!=0{c=X
e=aR
goto c
}
f=h
goto b
H:aP=int32(*_u8(a,uint32(l1+l)))
l=l+1
V=aP
goto G
a:return 0
p:if j!=0{c=j
e=r
goto c
}
f=h
goto b
r:ab=s
goto s
t:a1= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+64)=a1
Fn37099(m,l0,i,0,9734414,b- -64)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if j!=0{c=j
e=r
goto c
}
f=h
goto b
u:A=c+1
ah=ag
ai=ae
aj=af
I:B=(aj+ah&255)*9
ak=base.I32_rotl(B+ai,int32(7))*5
al=int32(*_u8(a,uint32(A)))
if al!=0{A=A+1
ah=al
ai=ak
aj=B
goto I
}
am=ak
an=B
goto v
x: *_i32(a,uint32(b)+32)=c
Fn37099(m,l0,i,0,9766506,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto y
z:bc=Fn15163(m,20)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+96)=bc
goto A
B:x=i
J:be= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(be)+32)
if ax!=0{goto K
}
L:if x!=0{goto M
}
N:y=0
k:if y!=0{x=y
goto J
}
goto C
K:o=ax
O:ay= *_i32(a,uint32(o)+4)
if ay==0{goto g
}
bf= *_i32(a,uint32(ay)+4)
if bf!=20{goto g
}
L= *_i32(a,uint32(o)+12)
if L==c{goto P
}
if L==0{goto Q
}
if c==0{goto R
}
N=L
O=c
S:az=int32(*_u8(a,uint32(N)))
bg=int32(*_u8(a,uint32(O)))
if az!=bg{goto T
}
aA=1
if az!=0{N=N+aA
O=O+aA
goto S
}
p=1
e:if p==0{goto g
}
P= *_i32(a,uint32(o)+16)
if P==e{goto U
}
if P==0{goto V
}
if e==0{goto W
}
Q=P
R=e
X:aB=int32(*_u8(a,uint32(Q)))
bh=int32(*_u8(a,uint32(R)))
if aB!=bh{goto Y
}
aC=1
if aB!=0{Q=Q+aC
R=R+aC
goto X
}
q=1
f:if q!=0{f=0
goto b
}
g:aD= *_i32(a,uint32(o))
if aD!=0{o=aD
goto O
}
goto L
P:p=1
goto e
Q:p=0
goto e
R:p=0
goto e
T:p=0
goto e
U:q=1
goto f
V:q=0
goto f
W:q=0
goto f
Y:q=0
goto f
M:aE= *_i32(a,uint32(x)+8)
if aE!=0{y=aE
goto k
}
S=x
Z:aF= *_i32(a,uint32(S)+4)
if aF!=0{y=aF
goto k
}
aG= *_i32(a,uint32(S))
if aG!=0{S=aG
goto Z
}
goto N
j:bn= *(*int32)(unsafe.Add(a,_consts[87]))
d=m.T0[bn].(func(*base.Module,int32)int32)(m,48)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if d==0{goto aa
}
k=0
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d)+40)=k
*_i64(a,uint32(d)+32)=k
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d))=k
*_i32(a,uint32(d)+12)=c
bq= *_i32(a,uint32(l0)+204)
br=Fn15102(m,bq,l2,-1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(d)+20)=br
if e!=0{goto ab
}
ac: *_i32(a,uint32(d)+8)=1
aL=0
*_i32(a,uint32(d)+24)=aL
if l3==aL{goto ad
}
*_i32(a,uint32(d)+28)=aK
l:by= *_i32(a,uint32(l0)+96)
bz=Fn15173(m,by,c,e,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{goto ae
}
Fn37145(m,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b))=c
aM=0
Fn37099(m,l0,aH,aM,9766506,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
f=aM
goto b
D:g= *_i32(a,uint32(l0)+88)
bD= *_i64(a,uint32(g)+68)
*_i64(a,uint32(g)+68)=4294967297
bE= *_i64(a,uint32(g))
bF= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(g))=base.I64_rotl(bF,int64(32))
bG= *_i64(a,uint32(g)+56)
*_i64(a,uint32(g)+56)=0
aJ=Fn16244(m,T,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i64(a,uint32(g)+68)=bD
*_i64(a,uint32(g))=bE
*_i64(a,uint32(g)+56)=bG
Fn16141(m,T)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if aJ!=0{aK=aJ
goto j
}
goto E
aa:z=0
Fn37099(m,z,z,z,9768538,z)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto l
ab:bt= *_i32(a,uint32(l0)+204)
bu=Fn15102(m,bt,e,-1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(d)+16)=bu
goto ac
ad:bw=Fn16175(m,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(d)+28)=bw
goto l
ae:f=0
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
