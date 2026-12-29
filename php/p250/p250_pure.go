//go:build !arm64 && !amd64

package p250
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p249"
"unsafe"
)
func Fn143(m*base.Module,l0 int32)int32{a:=m.M
var e,T,U,d,V,i,W,q,j,o,X,r,Y,Z,s,k int32
var t,aa,f,g,u,ab,p,v,w,ac,x,ad,y,z,A,l int32
var B,n,C,D,E,F,G,H,b,c,I,J,K,L,N,O int32
var P,Q,ae,af,ag,h,ah,ai,aj,R,ak,al int32
var S,am,an,ao,ap,aq,ar,as,at,au,av int64
e= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(e)+24)
U= *_i32(a,uint32(e)+16)
d=Fn11462(m,(T-int32(uint32(U^-1)>>30)&1)<<4- -64)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
S=0
*_i64(a,uint32(d)+8)=S
*_i64(a,uint32(d))=S
i=d+16
Fn13598(m,i,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=0
*_i32(a,uint32(i)+24)=q
j= *_i32(a,uint32(e)+24)
if j==q{goto b
}
o=d+48
X=int32(*_u8(a,uint32(e)+19))
if X&2==0{goto c
}
r= *_i32(a,uint32(e)+216)
if r==0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[0]))
Z= *_i32(a,uint32(Y+r))
s=Z
d:k= *_i32(a,uint32(s))
t=k+j<<4
aa=int32(*_u8(a,uint32(e)))
if aa!=1{goto e
}
A=j&3
if A!=0{goto f
}
G=o
H=k
g:if uint32((j-1)&268435455)<3{goto b
}
b=G
c=H
h:ao= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ao
ap= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ap
I=24
aq= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=aq
J=16
ar= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ar
K=40
as= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=as
L=32
at= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=at
N=48
au= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=au
O=56
av= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=av
P= -64
Q=c-P
if Q!=t{b=b-P
c=Q
goto h
}
b:Fn13604(m,i,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0-12))
*_i32(a,uint32(d)+4)=af
ag=int32(*_u8(a,uint32(l0-7)))
*_u8(a,uint32(d)+9)=uint8(ag)
h= *_i32(a,uint32(l0-4))
if h!=0{goto i
}
j:aj=int32(*_u8(a,uint32(l0-8)))
*_u8(a,uint32(d)+8)=uint8(aj)
R= *_i32(a,uint32(l0-16))
if R!=0{goto k
}
l:return i
a:return 0
c:s=e+32
goto d
e:f=o
g=k
m:u=4
ab= *_i32(a,uint32(g+u))
p= *_i32(a,uint32(g))
v=8
w= *_i32(a,uint32(g+v))
*_i32(a,uint32(f+v))=w
*_i32(a,uint32(f+u))=ab
*_i32(a,uint32(f))=p
if w&65280!=0{goto n
}
o:x=12
ad= *_i32(a,uint32(g+x))
*_i32(a,uint32(f+x))=ad
y=16
z=g+y
if z!=t{f=f+y
g=z
goto m
}
goto b
n:ac= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ac+1
goto o
f:l=o
B=A
n=k
p:am= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=am
an= *_i64(a,uint32(n))
*_i64(a,uint32(l))=an
C=16
D=l+C
E=n+C
F=B-1
if F!=0{l=D
B=F
n=E
goto p
}
G=D
H=E
goto g
i:ah=int32(*_u8(a,uint32(h)+4))
if ah&64==0{goto q
}
r: *_i32(a,uint32(d)+12)=h
goto j
q:ai= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ai+1
goto r
k:ak=Fn374(m,R)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d))=ak
goto l
}
func Fn166(m*base.Module)int32{a:=m.M
var l,d,e,u,f,b,v,n,w,o,g,h,x,i,y,p int32
var j,k,q,z,A,c,r,s,t,B,C,D int32
l= *(*int32)(unsafe.Add(a,_consts[1]))
if l==0{goto e
}
d=l
f:e= *(*int32)(unsafe.Add(a,_consts[2]))
if e!=0{goto g
}
h:f= *(*int32)(unsafe.Add(a,_consts[3]))
if f==0{goto i
}
A=int32(*_u8(a,uint32(f)))
if A!=0{c=f
goto b
}
a:c=9320635
b:r= *(*int32)(unsafe.Add(a,_consts[1]))
if r!=0{goto j
}
s=10236884
k:t=Fn167(m,c,s)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if t==0{goto l
}
d:return t
e:d=10236884
goto f
g:u=int32(*_u8(a,uint32(e)))
if u!=0{c=e
goto b
}
goto h
i:b=Fn13251(m,28086840,8926003,14)
a=m.M
if b==0{goto a
}
v=int32(*_u8(a,uint32(b)+8))
if v!=6{goto a
}
n= *_i32(a,uint32(b))
w= *_i32(a,uint32(n)+16)
if w==0{goto a
}
o= *_i32(a,uint32(d)+4)
if o!=0{goto m
}
n:q=0
o:if q==0{goto a
}
z= *_i32(a,uint32(b))
c=z+20
goto b
m:g=0
h=o-1
p:x= *_i32(a,uint32(d)+8)
i=int32(uint32(g+h)>>1)
y= *_i32(a,uint32(x+i<<3))
p=Fn382(m,n+20,y)
a=m.M
if p<0{goto q
}
if p==0{goto r
}
j=i+1
k=h
s:if j<=k{g=j
h=k
goto p
}
goto n
q:j=g
k=i-1
goto s
r:q=1
goto o
j:s=r
goto k
c:return 0
l:C= *(*int32)(unsafe.Add(a,_consts[4]))
Fn13876(m,C,8761314,0)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
goto d
goto d
}
func Fn312(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,e,r,f,s,d,t,u,v,g,w,h,i,j,k int32
var l,x,y int32
var n,z,c,o,p int64
q=m.G0
b=q-16
m.G0=b
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto b
}
d=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto c
}
u=Fn11526(m,d,b+8,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{h=9
goto d
}
z= *_i64(a,uint32(b)+8)
c=z
e:if 0<=c{goto f
}
g=1
Fn11511(m,g,9434711,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=g
d:i=d
j=h
k=1
g:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h:m.G0=b+16
return
f:o=1000
p=base.I64_div_u_s(c,o)
Fn309(m,l1,p,(c-p*o)*1000000)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto h
b:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{i=0
j=e
k=0
goto g
}
a:return
c:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
c=n
goto e
}
func Fn774(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,c,e,q,r,f,s,d,g,h,t,u,v int32
var w,i,x,j,y,z,k,A,l,B,C,D int32
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
c= *_i32(a,uint32(l0)+16)
e=c-12
q= *_i32(a,uint32(e))
if q!=0{goto d
}
e:f=0
Fn13876(m,f,9048417,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
f:d=c-16
g= *_i32(a,uint32(d))
if g==0{goto g
}
u=Fn22903(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto h
}
*_i32(a,uint32(l1)+8)=3
goto b
d:r=int32(*_u8(a,uint32(c-8)))
if r!=0{goto f
}
goto e
g:h=0
Fn13876(m,h,9048257,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
h:w= *_i32(a,uint32(e))
i= *_i32(a,uint32(d))
if i==0{goto i
}
x= *_i32(a,uint32(i))
j=x
j:y=Fn23098(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(d))
if k==0{goto k
}
A= *_i32(a,uint32(k))
l=A
l:B=Fn22924(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b))=B
Fn743(m,w,y,8621614,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:j=0
goto j
k:l=0
goto l
}
func Fn857(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,b,p,q,e,f,c,g,h,r,d,i,j,k,l,s int32
var t,u,n,v int32
o=m.G0
b=o-32
m.G0=b
p=int32(*_u8(a,uint32(l0)+101))
if p&1!=0{goto a
}
q= *_i32(a,uint32(l0)+4)
e=0
*_i32(a,uint32(b)+28)=e
f=b+28
c= *_i32(a,uint32(q))
if c==e{goto b
}
g= *_i32(a,uint32(c)+16)
if base.B2i32(g!=31153)&base.B2i32(g!=7247)!=0{goto b
}
h= *_i32(a,uint32(c)+104)
if f!=0{goto c
}
d:if h!= -4{}
b:r= *_i32(a,uint32(b)+28)
if r!= -1{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[5]))
i= *(*int32)(unsafe.Add(a,_consts[6]))
if i==0{goto e
}
k=i
f:if uint32(d)<=76{goto g
}
l=0
h:s=int32(*_u16(a,uint32(l<<1)+uint32(_consts[7])))
t= *_i32(a,uint32(k)+20)
u=Fn37851(m,s+26781896,t)
a=m.M
*_i32(a,uint32(b)+12)=u
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l2
n=0
Fn11193(m,l0,n,8,n,3,8619239,b)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
a:m.G0=b+32
return
c: *_i32(a,uint32(f))=h
goto d
e:j=28255024
*(*int32)(unsafe.Add(a,_consts[6]))=j
k=j
goto f
g:l=d
goto h
i:return
}
func Fn961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var v,g,w,x,y,f,h,i,z,c,j,k,e,A,l,B int32
var n,C,D,E,F,G,H,I,J,K,L,N,o,O,p,P int32
var q,Q,r,R,s,S,t,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,d,b,bx,by,bz,bA,u int32
_,_,_=x,bx,bz
v=m.G0
g=v-16
m.G0=g
w= *(*int32)(unsafe.Add(a,_consts[8]))
x=Fn11547(m,l0,w)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
f= *_i32(a,uint32(l0))
h=4
*_i32(a,uint32(f)+72)=h
*_i64(a,uint32(f)+64)=base.I64_extend_i32_u(l3)
*_i32(a,uint32(f)+56)=h
*_i64(a,uint32(f)+48)=base.I64_extend_i32_u(l2)
*_i32(a,uint32(f)+40)=h
*_i64(a,uint32(f)+32)=base.I64_extend_i32_u(l1)
i=Fn13257(m,l4)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(f)+88)=775
*_i32(a,uint32(f)+80)=i
*_i32(a,uint32(g)+12)=l5
if l4!=0{goto f
}
g:m.G0=g+16
return
c:return
f:c=0
h:j= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=j+4
k= *_i32(a,uint32(j))
e=0
if l1<=1023{goto i
}
switch l1-1024{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
default:}
switch l1-2048{case 0,1:goto d
case 2:goto n
default:}
if l1!=1536{d=e
goto b
}
switch c{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
default:d=e
}
b:b=d
a:if b!=0{goto u
}
bz=Fn13301(m,i,k)
a=m.M
bA=m.ExcPending
if bA!=0{goto c
}
e:u=c+1
if l4!=u{c=u
goto h
}
goto g
t:bw= *(*int32)(unsafe.Add(a,_consts[9]))
d=bw
goto b
s:bv= *(*int32)(unsafe.Add(a,_consts[10]))
b=bv
goto a
r:bu= *(*int32)(unsafe.Add(a,_consts[11]))
b=bu
goto a
q:bt= *(*int32)(unsafe.Add(a,_consts[12]))
b=bt
goto a
p:bs= *(*int32)(unsafe.Add(a,_consts[13]))
b=bs
goto a
o:br= *(*int32)(unsafe.Add(a,_consts[14]))
b=br
goto a
l:switch c{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
default:d=e
goto b
}
k:switch c{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
default:d=e
goto b
}
j:switch c{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
default:d=e
goto b
}
H:switch c{case 0:goto I
case 1:goto J
case 2:goto K
default:d=e
goto b
}
L:switch c{case 0:goto M
case 1:goto N
case 2:goto O
default:d=e
goto b
}
P:switch c{case 0:goto Q
case 1:goto R
case 2:goto S
default:d=e
goto b
}
T:switch c{case 0:goto U
case 1:goto V
case 2:goto W
default:d=e
goto b
}
X:switch c{case 0:goto Y
case 1:goto Z
case 2:goto aa
default:d=e
goto b
}
ab:switch c{case 0:goto ac
case 1:goto ad
default:d=e
goto b
}
ae:switch c{case 0:goto af
case 1:goto ag
default:d=e
goto b
}
ah:switch c{case 0:goto ai
case 1:goto aj
default:d=e
goto b
}
ak:switch c{case 0:goto al
case 1:goto am
default:d=e
goto b
}
an:switch c{case 0:goto ao
case 1:goto ap
default:d=e
goto b
}
aq:switch c{case 0:goto ar
case 1:goto as
default:d=e
goto b
}
at:switch c{case 0:goto au
case 1:goto av
default:d=e
goto b
}
aw:switch c{case 0:goto ax
case 1:goto ay
default:d=e
goto b
}
az:switch c{case 0:goto aA
case 1:goto aB
default:d=e
goto b
}
aC:switch c{case 0:goto aD
case 1:goto aE
case 2:goto aF
default:d=e
goto b
}
aG:switch c{case 0:goto aH
case 1:goto aI
case 2:goto aJ
default:d=e
goto b
}
m:switch c{case 0:goto aK
case 1:goto aL
case 2:goto aM
case 3:goto aN
default:d=e
goto b
}
aO:switch c{case 0:goto aP
case 1:goto aQ
default:d=e
goto b
}
aR:switch c{case 0:goto aS
case 1:goto aT
default:d=e
goto b
}
aU:switch c{case 0:goto aV
case 1:goto aW
default:d=e
goto b
}
aX:switch c{case 0:goto aY
case 1:goto aZ
default:d=e
goto b
}
a0:switch c{case 0:goto a1
case 1:goto a2
default:d=e
goto b
}
a3:switch c{case 0:goto a4
case 1:goto a5
default:d=e
goto b
}
a6:switch c{case 0:goto a7
case 1:goto a8
default:d=e
goto b
}
a9:switch c{case 0:goto ba
case 1:goto bb
default:d=e
goto b
}
bc:switch c{case 0:goto bd
case 1:goto be
default:d=e
goto b
}
bf:switch c{case 0:goto bg
case 1:goto bh
default:d=e
goto b
}
bi:switch c{case 0:goto bj
case 1:goto bk
default:d=e
goto b
}
bl:switch c{case 0:goto bm
case 1:goto bn
default:d=e
goto b
}
bo:switch c{case 0:goto bp
case 1:goto bq
default:d=e
goto b
}
br:switch c{case 0:goto bs
case 1:goto bt
default:d=e
goto b
}
bu:switch c{case 0:goto bv
case 1:goto bw
case 2:goto bx
default:d=e
goto b
}
by:S= *(*int32)(unsafe.Add(a,_consts[15]))
if c!=0{goto bz
}
t=S
bA:b=t
goto a
bB:R= *(*int32)(unsafe.Add(a,_consts[16]))
if c!=0{goto bC
}
s=R
bD:b=s
goto a
bE:Q= *(*int32)(unsafe.Add(a,_consts[17]))
if c!=0{goto bF
}
r=Q
bG:b=r
goto a
bH:P= *(*int32)(unsafe.Add(a,_consts[18]))
if c!=0{goto bI
}
q=P
bJ:b=q
goto a
bK:O= *(*int32)(unsafe.Add(a,_consts[19]))
if c!=0{goto bL
}
p=O
bM:b=p
goto a
bN:N= *(*int32)(unsafe.Add(a,_consts[20]))
if c!=0{goto bO
}
o=N
bP:b=o
goto a
bQ:switch c{case 0:goto bR
case 1:goto bS
case 2:goto bT
case 3:goto bU
case 4:goto bV
default:d=e
goto b
}
bW:switch c{case 0:goto bX
case 1:goto bY
case 2:goto bZ
case 3:goto b0
case 4:goto b1
default:d=e
goto b
}
n:B= *(*int32)(unsafe.Add(a,_consts[14]))
if c!=0{goto b2
}
n=B
b3:b=n
goto a
d:A= *(*int32)(unsafe.Add(a,_consts[13]))
if c!=0{goto b4
}
l=A
b5:b=l
goto a
i:switch l1-68{case 0,1,2,4,5:goto bW
case 3:goto bQ
default:d=e
goto b
case 188,189,211:goto d
case 190,193,195,198,199,200,201,206,210,214,215,219,440,441:goto bN
case 196,202,203,204,205,208,209,212:goto bK
case 207:goto by
case 213:goto bH
case 216:goto bE
case 217,218:goto bB
case 444:goto br
case 445,446:goto bo
case 447:goto bl
case 448:goto bi
case 449:goto bf
case 450,451,452:goto bc
case 453:goto a9
case 458,461:goto a6
case 459,478:goto a3
case 460:goto a0
case 464:goto aX
case 465,467,468,469,479:goto aU
case 466:goto aR
case 470:goto aO
case 471:goto az
case 472:goto aw
case 473:goto at
case 474:goto aq
case 475:goto an
case 476:goto ak
case 477:goto ah
case 480:goto ae
case 481:goto ab
case 700,701:goto X
case 702:goto T
case 703:goto P
case 704:goto L
case 705:goto H
case 706:goto aG
case 707:goto aC
case 708:goto bu
}
b4:l=0
goto b5
b2:n=0
goto b3
b1:G= *(*int32)(unsafe.Add(a,_consts[11]))
b=G
goto a
b0:F= *(*int32)(unsafe.Add(a,_consts[21]))
b=F
goto a
bZ:E= *(*int32)(unsafe.Add(a,_consts[22]))
b=E
goto a
bY:D= *(*int32)(unsafe.Add(a,_consts[23]))
b=D
goto a
bX:C= *(*int32)(unsafe.Add(a,_consts[24]))
b=C
goto a
bV:L= *(*int32)(unsafe.Add(a,_consts[14]))
b=L
goto a
bU:K= *(*int32)(unsafe.Add(a,_consts[11]))
b=K
goto a
bT:J= *(*int32)(unsafe.Add(a,_consts[22]))
b=J
goto a
bS:I= *(*int32)(unsafe.Add(a,_consts[25]))
b=I
goto a
bR:H= *(*int32)(unsafe.Add(a,_consts[26]))
b=H
goto a
bO:o=0
goto bP
bL:p=0
goto bM
bI:q=0
goto bJ
bF:r=0
goto bG
bC:s=0
goto bD
bz:t=0
goto bA
bx:V= *(*int32)(unsafe.Add(a,_consts[14]))
b=V
goto a
bw:U= *(*int32)(unsafe.Add(a,_consts[11]))
b=U
goto a
bv:T= *(*int32)(unsafe.Add(a,_consts[27]))
b=T
goto a
bt:X= *(*int32)(unsafe.Add(a,_consts[28]))
b=X
goto a
bs:W= *(*int32)(unsafe.Add(a,_consts[20]))
b=W
goto a
bq:Z= *(*int32)(unsafe.Add(a,_consts[29]))
b=Z
goto a
bp:Y= *(*int32)(unsafe.Add(a,_consts[20]))
b=Y
goto a
bn:ab= *(*int32)(unsafe.Add(a,_consts[29]))
b=ab
goto a
bm:aa= *(*int32)(unsafe.Add(a,_consts[15]))
b=aa
goto a
bk:ad= *(*int32)(unsafe.Add(a,_consts[30]))
b=ad
goto a
bj:ac= *(*int32)(unsafe.Add(a,_consts[20]))
b=ac
goto a
bh:af= *(*int32)(unsafe.Add(a,_consts[27]))
b=af
goto a
bg:ae= *(*int32)(unsafe.Add(a,_consts[15]))
b=ae
goto a
be:ah= *(*int32)(unsafe.Add(a,_consts[20]))
b=ah
goto a
bd:ag= *(*int32)(unsafe.Add(a,_consts[19]))
b=ag
goto a
bb:aj= *(*int32)(unsafe.Add(a,_consts[31]))
b=aj
goto a
ba:ai= *(*int32)(unsafe.Add(a,_consts[32]))
b=ai
goto a
a8:al= *(*int32)(unsafe.Add(a,_consts[33]))
b=al
goto a
a7:ak= *(*int32)(unsafe.Add(a,_consts[34]))
b=ak
goto a
a5:an= *(*int32)(unsafe.Add(a,_consts[30]))
b=an
goto a
a4:am= *(*int32)(unsafe.Add(a,_consts[15]))
b=am
goto a
a2:ap= *(*int32)(unsafe.Add(a,_consts[15]))
b=ap
goto a
a1:ao= *(*int32)(unsafe.Add(a,_consts[20]))
b=ao
goto a
aZ:ar= *(*int32)(unsafe.Add(a,_consts[12]))
b=ar
goto a
aY:aq= *(*int32)(unsafe.Add(a,_consts[19]))
b=aq
goto a
aW:at= *(*int32)(unsafe.Add(a,_consts[22]))
b=at
goto a
aV:as= *(*int32)(unsafe.Add(a,_consts[35]))
b=as
goto a
aT:av= *(*int32)(unsafe.Add(a,_consts[35]))
b=av
goto a
aS:au= *(*int32)(unsafe.Add(a,_consts[22]))
b=au
goto a
aQ:ax= *(*int32)(unsafe.Add(a,_consts[22]))
b=ax
goto a
aP:aw= *(*int32)(unsafe.Add(a,_consts[36]))
b=aw
goto a
aN:aB= *(*int32)(unsafe.Add(a,_consts[9]))
b=aB
goto a
aM:aA= *(*int32)(unsafe.Add(a,_consts[10]))
b=aA
goto a
aL:az= *(*int32)(unsafe.Add(a,_consts[12]))
b=az
goto a
aK:ay= *(*int32)(unsafe.Add(a,_consts[13]))
b=ay
goto a
aJ:aE= *(*int32)(unsafe.Add(a,_consts[11]))
b=aE
goto a
aI:aD= *(*int32)(unsafe.Add(a,_consts[37]))
b=aD
goto a
aH:aC= *(*int32)(unsafe.Add(a,_consts[14]))
b=aC
goto a
aF:aH= *(*int32)(unsafe.Add(a,_consts[10]))
b=aH
goto a
aE:aG= *(*int32)(unsafe.Add(a,_consts[34]))
b=aG
goto a
aD:aF= *(*int32)(unsafe.Add(a,_consts[13]))
b=aF
goto a
aB:aJ= *(*int32)(unsafe.Add(a,_consts[38]))
b=aJ
goto a
aA:aI= *(*int32)(unsafe.Add(a,_consts[39]))
b=aI
goto a
ay:aL= *(*int32)(unsafe.Add(a,_consts[40]))
b=aL
goto a
ax:aK= *(*int32)(unsafe.Add(a,_consts[41]))
b=aK
goto a
av:aN= *(*int32)(unsafe.Add(a,_consts[41]))
b=aN
goto a
au:aM= *(*int32)(unsafe.Add(a,_consts[15]))
b=aM
goto a
as:aP= *(*int32)(unsafe.Add(a,_consts[22]))
b=aP
goto a
ar:aO= *(*int32)(unsafe.Add(a,_consts[13]))
b=aO
goto a
ap:aR= *(*int32)(unsafe.Add(a,_consts[42]))
b=aR
goto a
ao:aQ= *(*int32)(unsafe.Add(a,_consts[13]))
b=aQ
goto a
am:aT= *(*int32)(unsafe.Add(a,_consts[42]))
b=aT
goto a
al:aS= *(*int32)(unsafe.Add(a,_consts[41]))
b=aS
goto a
aj:aV= *(*int32)(unsafe.Add(a,_consts[23]))
b=aV
goto a
ai:aU= *(*int32)(unsafe.Add(a,_consts[43]))
b=aU
goto a
ag:aX= *(*int32)(unsafe.Add(a,_consts[20]))
b=aX
goto a
af:aW= *(*int32)(unsafe.Add(a,_consts[35]))
b=aW
goto a
ad:aZ= *(*int32)(unsafe.Add(a,_consts[20]))
b=aZ
goto a
ac:aY= *(*int32)(unsafe.Add(a,_consts[13]))
b=aY
goto a
aa:a2= *(*int32)(unsafe.Add(a,_consts[30]))
b=a2
goto a
Z:a1= *(*int32)(unsafe.Add(a,_consts[41]))
b=a1
goto a
Y:a0= *(*int32)(unsafe.Add(a,_consts[20]))
b=a0
goto a
W:a5= *(*int32)(unsafe.Add(a,_consts[30]))
b=a5
goto a
V:a4= *(*int32)(unsafe.Add(a,_consts[41]))
b=a4
goto a
U:a3= *(*int32)(unsafe.Add(a,_consts[15]))
b=a3
goto a
S:a8= *(*int32)(unsafe.Add(a,_consts[44]))
b=a8
goto a
R:a7= *(*int32)(unsafe.Add(a,_consts[45]))
b=a7
goto a
Q:a6= *(*int32)(unsafe.Add(a,_consts[35]))
b=a6
goto a
O:bb= *(*int32)(unsafe.Add(a,_consts[46]))
b=bb
goto a
N:ba= *(*int32)(unsafe.Add(a,_consts[47]))
b=ba
goto a
M:a9= *(*int32)(unsafe.Add(a,_consts[48]))
b=a9
goto a
K:be= *(*int32)(unsafe.Add(a,_consts[22]))
b=be
goto a
J:bd= *(*int32)(unsafe.Add(a,_consts[19]))
b=bd
goto a
I:bc= *(*int32)(unsafe.Add(a,_consts[15]))
b=bc
goto a
G:bi= *(*int32)(unsafe.Add(a,_consts[22]))
b=bi
goto a
F:bh= *(*int32)(unsafe.Add(a,_consts[49]))
b=bh
goto a
E:bg= *(*int32)(unsafe.Add(a,_consts[35]))
b=bg
goto a
D:bf= *(*int32)(unsafe.Add(a,_consts[50]))
b=bf
goto a
C:bm= *(*int32)(unsafe.Add(a,_consts[22]))
b=bm
goto a
B:bl= *(*int32)(unsafe.Add(a,_consts[33]))
b=bl
goto a
A:bk= *(*int32)(unsafe.Add(a,_consts[34]))
b=bk
goto a
z:bj= *(*int32)(unsafe.Add(a,_consts[20]))
b=bj
goto a
y:bq= *(*int32)(unsafe.Add(a,_consts[11]))
b=bq
goto a
x:bp= *(*int32)(unsafe.Add(a,_consts[10]))
b=bp
goto a
w:bo= *(*int32)(unsafe.Add(a,_consts[20]))
b=bo
goto a
v:bn= *(*int32)(unsafe.Add(a,_consts[13]))
b=bn
goto a
u:bx=Fn13285(m,i,b,k)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
goto e
goto e
}
func Fn1169(m*base.Module,l0 int64)int32{a:=m.M
var p,e,F,G,q,H,i,I,r,j,s,J,K,t,u,b int32
var L,c,v,N,w,O,x,y,k,d,l,f,z,n,A,B int32
var g,h,C,D,P,E,o int32
var Q int64
p=base.I32_wrap_i64(l0)
if p!=0{goto d
}
e:i=0
f:if i!=0{goto g
}
r=9244252
j= *(*int32)(unsafe.Add(a,_consts[51]))
s= *_i32(a,uint32(j)+20)
if s==0{o=r
goto c
}
J= *_i32(a,uint32(j)+8)
K= *_i32(a,uint32(j)+16)
t=0
u=s
b=K
h:if J&4!=0{goto i
}
L= *_i32(a,uint32(b)+24)
c=L
v=b+32
j:N=int32(*_u8(a,uint32(b)+8))
if N==0{goto a
}
if c==0{goto a
}
w= *_i32(a,uint32(b))
O=int32(*_u8(a,uint32(w)+8))
if O!=4{goto a
}
x=9155547
y=int32(*_u8(a,uint32(c+20)))
if y==0{goto k
}
k=c+21
d=x
l=7
f=y
l:z=int32(*_u8(a,uint32(d)))
if f!=z{g=d
h=f
goto b
}
if z==0{g=d
h=f
goto b
}
if l==0{g=d
h=f
goto b
}
n=1
A=d+n
B=int32(*_u8(a,uint32(k)))
if B!=0{k=k+n
d=A
l=l-n
f=B
goto l
}
g=A
h=0
b:C=g
D=h
m:P=int32(*_u8(a,uint32(C)))
if D-P!=0{goto a
}
Q= *_i64(a,uint32(w))
if Q==l0{goto n
}
a:E=u-1
if E!=0{t=c
u=E
b=v
goto h
}
o=r
c:return o
d:e=24595216
o:F= *_i32(a,uint32(e+4))
if F!=p{goto p
}
G=int32(*_u8(a,uint32(e+12)))
if G&1==0{i=e
goto f
}
p:q=e+16
H= *_i32(a,uint32(q))
if H!=0{e=q
goto o
}
goto e
g:I= *_i32(a,uint32(i))
return I
n:o=c+28
goto c
i:c=t
v=b+16
goto j
k:C=x
D=0
goto m
}
func Fn1179(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,n,v,c,w,d,b,x,h,e,y,o,z,i,j,p int32
var q,r,f,s,g,t,A,k,B,l,C,D,E int32
var F int64
u= *_i32(a,uint32(l0)+28)
if u!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[52]))
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto e
}
l=b
f:if l==0{goto g
}
D= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,D+20,0,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
A= *_i32(a,uint32(d))
k=A
c:F=int64(*_i32(a,uint32(k-52)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=F
return
k:B= *(*int32)(unsafe.Add(a,_consts[52]))
l=B
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
z= *_i32(a,uint32(e)+328)
i=z
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
}
func Fn1203(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,n,w,c,x,d,b,y,h,e,z,o,A,i,j,p int32
var q,r,f,s,g,t,B,k,u,C,l,D,E,F int32
var G int64
v= *_i32(a,uint32(l0)+28)
if v!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[53]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto e
}
l=b
f:if l==0{goto g
}
E= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,E+20,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
B= *_i32(a,uint32(d))
k=B
c:u=4
G=int64(*_i32(a,uint32(k-u)))
*_i32(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=G
return
k:C= *(*int32)(unsafe.Add(a,_consts[53]))
l=C
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
A= *_i32(a,uint32(e)+328)
i=A
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn1214(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,n,w,c,x,d,b,y,h,e,z,o,A,i,j,p int32
var q,r,f,s,g,t,B,k,u,C,l,D,E,F int32
var G int64
v= *_i32(a,uint32(l0)+28)
if v!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[54]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto e
}
l=b
f:if l==0{goto g
}
E= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,E+20,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
B= *_i32(a,uint32(d))
k=B
c:u=4
G=int64(*_i32(a,uint32(k-u)))
*_i32(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=G
return
k:C= *(*int32)(unsafe.Add(a,_consts[54]))
l=C
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
A= *_i32(a,uint32(e)+328)
i=A
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn1285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aa,k,ab,b,v,H,w,c,d,x,ac,ad,I,J,K,l int32
var n,ae,af,ag,y,L,z,e,f,A,ah,ai,N,O,P,o int32
var p,aj,ak,al,B,Q,C,g,h,D,am,an,R,S,T,q int32
var r,ao,ap,aq,E,U,F,i,j,G,ar,as,V,W,X,s int32
var t,at,au,av,u,Y,aw,Z int32
aa=m.G0
k=aa-16
m.G0=k
ab= *_i32(a,uint32(l1)+16)
if ab!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[55]))=0
k:if l1!=0{goto l
}
Y=0
m: *_i32(a,uint32(l2+l3))=Y
Z=0
n:m.G0=k+16
return Z
o: *_i32(a,uint32(k))=l1
Fn10898(m,0,2,9204888,k)
a=m.M
aw=m.ExcPending
if aw!=0{goto p
}
Z= -1
goto n
a: *(*int32)(unsafe.Add(a,_consts[55]))=u
goto k
q:y=0
L=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if L==y{o=b
p=y
goto b
}
z=8956940
e=b
f=L
r:A=int32(*_u8(a,uint32(e)))
if A==0{goto s
}
if f==A{goto f
}
ah=Fn37838(m,f)
a=m.M
ai=Fn37838(m,A)
a=m.M
if ah==ai{goto f
}
o=e
p=f
b:aj=Fn37838(m,p)
a=m.M
ak=int32(*_u8(a,uint32(o)))
al=Fn37838(m,ak)
a=m.M
if aj-al==0{u=10398180
goto a
}
B=0
Q=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if Q==B{q=b
r=B
goto c
}
C=8942907
g=b
h=Q
t:D=int32(*_u8(a,uint32(g)))
if D==0{goto u
}
if h==D{goto g
}
am=Fn37838(m,h)
a=m.M
an=Fn37838(m,D)
a=m.M
if am==an{goto g
}
q=g
r=h
c:ao=Fn37838(m,r)
a=m.M
ap=int32(*_u8(a,uint32(q)))
aq=Fn37838(m,ap)
a=m.M
if ao-aq==0{u=10398232
goto a
}
E=0
U=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if U==E{s=b
t=E
goto d
}
F=8942378
i=b
j=U
v:G=int32(*_u8(a,uint32(i)))
if G==0{goto w
}
if j==G{goto h
}
ar=Fn37838(m,j)
a=m.M
as=Fn37838(m,G)
a=m.M
if ar==as{goto h
}
s=i
t=j
d:at=Fn37838(m,t)
a=m.M
au=int32(*_u8(a,uint32(s)))
av=Fn37838(m,au)
a=m.M
if at-av!=0{goto o
}
u=10398284
goto a
j:b=l1+20
v=0
H=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if H==v{l=b
n=v
goto e
}
w=9139581
c=b
d=H
x:x=int32(*_u8(a,uint32(c)))
if x==0{goto y
}
if d==x{goto i
}
ac=Fn37838(m,d)
a=m.M
ad=Fn37838(m,x)
a=m.M
if ac==ad{goto i
}
l=c
n=d
e:ae=Fn37838(m,n)
a=m.M
af=int32(*_u8(a,uint32(l)))
ag=Fn37838(m,af)
a=m.M
if ae-ag!=0{goto q
}
u=10398128
goto a
z:l=J
n=v
goto e
y:l=c
n=d
goto e
i:I=1
J=c+I
K=int32(*_u8(a,uint32(w)))
if K!=0{w=w+I
c=J
d=K
goto x
}
goto z
A:o=O
p=y
goto b
s:o=e
p=f
goto b
f:N=1
O=e+N
P=int32(*_u8(a,uint32(z)))
if P!=0{z=z+N
e=O
f=P
goto r
}
goto A
B:q=S
r=B
goto c
u:q=g
r=h
goto c
g:R=1
S=g+R
T=int32(*_u8(a,uint32(C)))
if T!=0{C=C+R
g=S
h=T
goto t
}
goto B
C:s=W
t=E
goto d
w:s=i
t=j
goto d
h:V=1
W=i+V
X=int32(*_u8(a,uint32(F)))
if X!=0{F=F+V
i=W
j=X
goto v
}
goto C
l:Y=l1+20
goto m
p:return 0
}
func Fn1543(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,D,Y,e,Z,E,l,aa,F,f,s,n,g,t,G,ab int32
var ac,H,ad,h,I,u,J,v,w,K,ae,L,o,N,c,af int32
var x,p,i,y,O,ag,ah,P,ai,j,Q,d,R,z,A,S int32
var aj,T,q,ak,U,B,C,V,al,W,r,am,X,k,an int32
b=0
if l0==b{e=b
goto i
}
D= *_i32(a,uint32(l0))
if D==0{e=b
goto i
}
Y= *_i32(a,uint32(D))
e=Y
i:if e==0{goto k
}
if e==0{goto j
}
E= *_i32(a,uint32(e)+12)
if E==0{goto j
}
l=E
l:aa= *_i32(a,uint32(l)+4)
if aa==1{goto m
}
F= *_i32(a,uint32(l)+24)
if F!=0{l=F
goto l
}
j:f=0
n:if f==0{k=b
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[60]))
n=0
g= *_i32(a,uint32(f)+36)
if g==n{h=n
goto b
}
t= *_i32(a,uint32(g)+16)
if s==t{goto o
}
if t&1!=0{goto p
}
G=t
q:if G!=0{h=n
goto b
}
ab= *_i32(a,uint32(g)+8)
ac=Fn15581(m,ab,s)
a=m.M
if ac==0{h=n
goto b
}
H=1
ad= *_i32(a,uint32(g)+16)
if ad!=0{h=H
goto b
}
*_i32(a,uint32(g)+16)=s
h=H
b:I=h
r:if I==0{k=b
goto a
}
u= *_i32(a,uint32(f)+8)
J=8792282
if u==J{goto s
}
if u==0{goto t
}
v=u
w=J
u:K=int32(*_u8(a,uint32(v)))
ae=int32(*_u8(a,uint32(w)))
if K!=ae{goto v
}
L=1
if K!=0{v=v+L
w=w+L
goto u
}
o=1
d:if o==0{k=b
goto a
}
N= *_i32(a,uint32(f)+12)
if N==0{k=b
goto a
}
c=N
w:af= *_i32(a,uint32(c)+4)
if af!=1{goto e
}
x= *(*int32)(unsafe.Add(a,_consts[60]))
p=0
i= *_i32(a,uint32(c)+36)
if i==p{j=p
goto c
}
y= *_i32(a,uint32(i)+16)
if x==y{goto x
}
if y&1!=0{goto y
}
O=y
z:if O!=0{j=p
goto c
}
ag= *_i32(a,uint32(i)+8)
ah=Fn15581(m,ag,x)
a=m.M
if ah==0{j=p
goto c
}
P=1
ai= *_i32(a,uint32(i)+16)
if ai!=0{j=P
goto c
}
*_i32(a,uint32(i)+16)=x
j=P
c:Q=j
A:if Q==0{goto e
}
d= *_i32(a,uint32(c)+8)
R=8419902
if d==R{goto B
}
if d==0{goto C
}
z=d
A=R
D:S=int32(*_u8(a,uint32(z)))
aj=int32(*_u8(a,uint32(A)))
if S!=aj{goto E
}
T=1
if S!=0{z=z+T
A=A+T
goto D
}
q=1
f:if q!=0{goto F
}
U=8507682
if d==U{goto G
}
if d==0{goto H
}
B=d
C=U
I:V=int32(*_u8(a,uint32(B)))
al=int32(*_u8(a,uint32(C)))
if V!=al{goto J
}
W=1
if V!=0{B=B+W
C=C+W
goto I
}
r=1
g:if r==0{goto e
}
Fn1768(m,c,l1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto h
}
return 0
k:Fn1428(m,11,1)
a=m.M
Z=m.ExcPending
if Z==0{return-1
}
h:return 0
a:Fn1768(m,k,l1,l0)
a=m.M
an=m.ExcPending
if an!=0{goto h
}
return 0
m:f=l
goto n
o:I=1
goto r
p:G=0
goto q
s:o=1
goto d
t:o=0
goto d
v:o=0
goto d
K:k=0
goto a
e:X= *_i32(a,uint32(c)+24)
if X!=0{c=X
goto w
}
goto K
x:Q=1
goto A
y:O=0
goto z
B:q=1
goto f
C:q=0
goto f
E:q=0
goto f
F:Fn1768(m,c,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto h
}
return 0
G:r=1
goto g
H:r=0
goto g
J:r=0
goto g
}
func Fn1608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,l,b,n,h,i,f,o,c,d,p,j,k int32
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
l= *_i32(a,uint32(g))
b=l
b:if b==0{goto c
}
h= *_i32(a,uint32(b)+4)
if 18<uint32(h){goto a
}
if int32(1)<<(uint(h)%32)&262150==0{goto a
}
i= *_i32(a,uint32(b)+36)
if i==0{goto a
}
f= *_i32(a,uint32(i)+12)
if f!=0{goto d
}
a: *_i32(a,uint32(l1)+8)=6
o= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(l1))=o
return 0
c:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{return-1
}
e:return 0
d:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
k=0
*_u8(a,uint32(c+j))=uint8(k)
return k
f:base.MemoryCopy(m,j,f,c)
goto g
}
func Fn1612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,f,h,n,b,o,p,e,q,c,d,r,i,s int32
var t,u,g,v int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
f=0
if l0==f{b=f
goto b
}
h= *_i32(a,uint32(l0))
if h==0{b=f
goto b
}
n= *_i32(a,uint32(h))
b=n
b:if b==0{goto e
}
p= *_i32(a,uint32(b)+32)
e=Fn15426(m,p,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e!=0{goto f
}
*_i32(a,uint32(l1)+8)=1
g=0
c:v=m.G0
m.G0=v+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:Fn1428(m,11,1)
a=m.M
o=m.ExcPending
if o==0{g= -1
goto c
}
a:return 0
f:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1))=d
s=0
*_u8(a,uint32(c+i))=uint8(s)
*_i32(a,uint32(l1)+8)=262
t= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
goto c
g:base.MemoryCopy(m,i,e,c)
goto h
}
func Fn1616(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,t,b,u,v,h,w,n,c,i,o,x,d,y,z int32
var p,f,j,q,A,e,B,C,r,s,k int32
g=0
if l0==g{b=g
goto a
}
l= *_i32(a,uint32(l0))
if l==0{b=g
goto a
}
t= *_i32(a,uint32(l)+8)
b=t
a:if b!=0{goto h
}
i:h=1
w= *_i32(a,uint32(l0)+4)
if w!=h{k=h
goto b
}
n= *_i32(a,uint32(l0)+44)
if n==0{k=h
goto b
}
c=n
j:i=0
if c==i{d=i
goto c
}
o= *_i32(a,uint32(c))
if o==0{d=i
goto c
}
x= *_i32(a,uint32(o)+8)
d=x
c:if d==0{goto d
}
y= *_i32(a,uint32(d)+4)
if y!=0{goto d
}
*_i32(a,uint32(d)+4)=l1
z= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=z+1
d:p= *_i32(a,uint32(c)+12)
if p!=0{goto k
}
e:s= *_i32(a,uint32(c)+24)
if s!=0{c=s
goto j
}
k=1
b:return k
h:u= *_i32(a,uint32(b)+4)
if u==0{*_i32(a,uint32(b)+4)=l1
v= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=v+1
goto i
}
return 0
k:f=p
l:j=0
if f==j{e=j
goto f
}
q= *_i32(a,uint32(f))
if q==0{e=j
goto f
}
A= *_i32(a,uint32(q)+8)
e=A
f:if e==0{goto g
}
B= *_i32(a,uint32(e)+4)
if B!=0{goto g
}
*_i32(a,uint32(e)+4)=l1
C= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=C+1
g:r= *_i32(a,uint32(f)+24)
if r!=0{f=r
goto l
}
goto e
goto e
}
func Fn1680(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var e,o,c,h,i,p,b,q,j,r,k,d,s,l,n,t int32
var f,u,v,w,g,x,y,z,A int32
var B int64
e=0
o=m.G0
c=o-32
m.G0=c
h= *_i32(a,uint32(l0))
if h==e{b=e
goto b
}
i= *_i32(a,uint32(h))
if i==0{b=e
goto b
}
p= *_i32(a,uint32(i))
b=p
b:if l1<0{goto c
}
if b==0{goto c
}
*_i64(a,uint32(c)+24)=0
Fn1681(m,c+8,l0,b,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j= *_i32(a,uint32(c)+8)
if j!=0{f=j
goto d
}
r= *_i32(a,uint32(b)+4)
switch r-9{case 0,4:goto f
default:}
t= *_i32(a,uint32(b)+12)
f=t
d:u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+20)
B= *_i64(a,uint32(c)+16)
g=Fn1772(m,b,f,u,v,w,c+24,B)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g!=0{goto g
}
c: *_i32(a,uint32(l2)+8)=1
h:m.G0=c+32
return
g:y= *_i32(a,uint32(l0))
Fn1735(m,g,l2,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn1682(m,l0,g,l1,l2)
a=m.M
A=m.ExcPending
if A==0{goto h
}
a:return
f:if b==0{goto e
}
k= *_i32(a,uint32(b)+12)
if k==0{goto e
}
d=k
i:s= *_i32(a,uint32(d)+4)
if s==1{goto j
}
l= *_i32(a,uint32(d)+24)
if l!=0{d=l
goto i
}
e:n=0
k:f=n
goto d
j:n=d
goto k
}
func Fn1848(m*base.Module,l0 int32){a:=m.M
var e,f,g,c,p,b,q,h,i,r,d,j,s,t,u,k int32
var l,v,w,n,x,o,y,z,A int32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+20)
if f!=0{goto c
}
o=e
d:Fn13313(m,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0))
Fn11415(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0))=0
return
c:g= *_i32(a,uint32(e)+16)
c=g
e:p=int32(*_u8(a,uint32(c)+8))
if p==0{goto b
}
b= *_i32(a,uint32(c))
q= *_i32(a,uint32(b))
h=q-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
i= *_i32(a,uint32(b)+20)
if i!=0{goto f
}
g:Fn13313(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:n=c+32
if n!=g+f<<5{c=n
goto e
}
x= *_i32(a,uint32(l0))
o=x
goto d
f:r= *_i32(a,uint32(b)+16)
d=r
j=i<<4
h:s=int32(*_u8(a,uint32(d+8)))
if s==13{goto i
}
j:k=16
l=j-k
if l!=0{d=d+k
j=l
goto h
}
goto g
i:t= *_i32(a,uint32(d))
Fn11415(m,t)
a=m.M
u=m.ExcPending
if u==0{goto j
}
a:return
}
func Fn1866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,k,l,n,d,o,p,q,r,e,s,t,u,f,b,v int32
var g,h,w,i,x,y,z,j,A,B,C,D int32
_=x
c=Fn1864(m,l1,l2,1,l3,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(n)+108)
o=Fn37997(m,d)
a=m.M
p=Fn13251(m,l,d,o)
a=m.M
q= *_i32(a,uint32(p))
r= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(r)+104)
s=Fn37997(m,e)
a=m.M
t=Fn1865(m,l0,q,l1,c,l2,e,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c!=0{goto c
}
d:if t!=0{goto e
}
b:return
a:return
c:if l2!=0{goto f
}
g:Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
f:f=l2
b=c
h:v=int32(*_u8(a,uint32(b+8)))
if uint32((v-7)&255)<=1{goto i
}
Fn13803(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j:j=f-1
if j!=0{f=j
b=b+16
goto h
}
goto g
i:g= *_i32(a,uint32(l0)+8)
if g==0{goto k
}
i=g
l:x=Fn13302(m,i,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto j
k:h=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=h
i=h
goto l
e:B=Fn16175(m,9844351)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16145(m,l1,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn1927(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var h,b,i,f,j,k,c,l,d,n,g,o int32
var e,p,q int64
h=m.G0
b=h-16
m.G0=b
e= *_i64(a,uint32(l0)+32)
if base.B2i32(l1<e)&base.B2i32(0<=l1)==0{goto c
}
k= *_i32(a,uint32(l0))
p= *_i64(a,uint32(l0)+8)
q= *_i64(a,uint32(l0)+16)
c=k+base.I32_wrap_i64((p-1)&(q+l1))<<4
Fn13803(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c+8))=g
*_i32(a,uint32(c)+4)=n
*_i32(a,uint32(c))=d
if g&65280==0{goto b
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
b:m.G0=b+16
return
c: *_i64(a,uint32(b))=l1
*_i64(a,uint32(b)+8)=e-1
i= *(*int32)(unsafe.Add(a,_consts[63]))
if e==0{goto d
}
f=9012659
e:Fn1920(m,i,f,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:f=9012897
goto e
a:return
}
func Fn1934(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,o,c,p,q,r,d,f,s,t int32
var g,u,v,e,w,x int64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+64)
l= *_i32(a,uint32(k)+8)
b=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g= *_i64(a,uint32(l1)+32)
u= *_i64(a,uint32(l1)+8)
if g==u{goto c
}
d:c= *_i32(a,uint32(b))
p= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l1)+24)
d=q+r<<4
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=f
*_i32(a,uint32(d)+4)=p
*_i32(a,uint32(d))=c
if f&65280!=0{goto e
}
f:v= *_i64(a,uint32(l1)+32)
e=1
*_i64(a,uint32(l1)+32)=v+e
w= *_i64(a,uint32(l1)+8)
x= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l1)+24)=(w-e)&(x+e)
t=m.G0
m.G0=t+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:Fn1925(m,l1,g<<1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
e:s= *_i32(a,uint32(c))
*_i32(a,uint32(c))=s+1
goto f
}
func Fn1968(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,b,l,n,o,d,p,g,h,c,q,r,s,t,u int32
var v,i,j,w int32
var e int64
f= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1))
b=Fn11470(m,1,28)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn11470(m,8,32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=n
d=Fn11437(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i64(a,uint32(b)+16)=34359738376
*_i32(a,uint32(b)+4)=d
*_i64(a,uint32(b)+8)=0
e= -1
*_i64(a,uint32(d))=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+24)=e
g= *_i32(a,uint32(f)+8)
if g!=0{goto d
}
b:j=Fn11470(m,1,4)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(j))=b
return j
}
a:return 0
d:h= *_i32(a,uint32(f))
c=h
e:q=int32(*_u8(a,uint32(c+8)))
if q==0{goto c
}
r=Fn1942(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn1943(m,k,c,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto c
}
Fn1957(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:i=c+32
if uint32(i)<uint32(h+g<<5){c=i
goto e
}
goto b
goto b
}
func Fn1969(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,b,l,n,o,d,p,g,h,c,q,r,s,t,u int32
var v,i,j,w int32
var e int64
f= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1))
b=Fn11470(m,1,28)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn11470(m,8,32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=n
d=Fn11437(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i64(a,uint32(b)+16)=34359738376
*_i32(a,uint32(b)+4)=d
*_i64(a,uint32(b)+8)=0
e= -1
*_i64(a,uint32(d))=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+24)=e
g= *_i32(a,uint32(f)+8)
if g!=0{goto d
}
b:j=Fn11470(m,1,4)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(j))=b
return j
}
a:return 0
d:h= *_i32(a,uint32(f))
c=h
e:q=int32(*_u8(a,uint32(c+8)))
if q==0{goto c
}
r=Fn1942(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn1943(m,k,c,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
Fn1957(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:i=c+32
if uint32(i)<uint32(h+g<<5){c=i
goto e
}
goto b
goto b
}
func Fn2101(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,f,n,c,o,p,q,e int32
var r,s,t,d,g,u int64
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8391991,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:l= *_i32(a,uint32(b)+12)
f=2
n= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(n-8))
r= *_i64(a,uint32(c)+32)
if r<=0{e=f
goto b
}
s= *_i64(a,uint32(c)+8)
t= *_i64(a,uint32(c)+16)
d=0
e:o= *_i32(a,uint32(c))
p=Fn13691(m,l,o+base.I32_wrap_i64((d+t)&(s+4294967295))<<4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto f
}
*_i64(a,uint32(l1))=d
e=4
b: *_i32(a,uint32(l1)+8)=e
goto d
f:g=d+1
u= *_i64(a,uint32(c)+32)
if g<u{d=g
goto e
}
e=f
goto b
}
func Fn2127(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,c,q,r,s,g,h,t,d,u int32
var v,w,e,x,y,z,A,f,B,C,i int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
l=Fn11538(m,k,8391991,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto d
}
e:m.G0=b+16
return
a:return
d:o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o-8))
c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
q=int32(*_u8(a,uint32(c)+8))
if base.B2i32(q==7)==0{goto f
}
g:u= *_i32(a,uint32(p))
v=Fn1939(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=Fn11470(m,1,4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e))=v
Fn1963(m,e,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=e
h:if f!=0{goto i
}
i=1
j: *_i32(a,uint32(l1)+8)=i
goto e
b:z= *(*int32)(unsafe.Add(a,_consts[64]))
Fn1920(m,z,8522245,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
goto h
f:r=int32(*_u8(a,uint32(c)+8))
if r!=8{goto k
}
s= *_i32(a,uint32(c))
g= *_i32(a,uint32(s)+16)
h= *(*int32)(unsafe.Add(a,_consts[65]))
if g==h{goto l
}
t=Fn13700(m,g,h)
a=m.M
d=t
c:if d==0{goto b
}
goto g
k:d=0
goto c
l:d=1
goto c
i:B=Fn2014(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=B
i=776
goto j
}
func Fn2181(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,e,j,b,k,c,l,n,d,o,p,q,r,s,t int32
var f,u,v,g,w int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
j=m.G0
b=j-16
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[66]))
c=Fn11640(m,k,e,8418371,3,0,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[66]))
d=Fn11640(m,n,e,8884994,5,0,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=p
Fn11557(m,l1,8418371,3,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11557(m,l1,8884994,5,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(c)+9))
if t!=0{goto c
}
d:v=int32(*_u8(a,uint32(d)+9))
if v!=0{goto e
}
f:m.G0=b+16
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
c:f= *_i32(a,uint32(c))
u= *_i32(a,uint32(f))
*_i32(a,uint32(f))=u+1
goto d
e:g= *_i32(a,uint32(d))
w= *_i32(a,uint32(g))
*_i32(a,uint32(g))=w+1
goto f
}
func Fn2243(m*base.Module,l0 int32){a:=m.M
var g,d,h,b,e,i,p,j,k,q,r,s,c,f,l,t int32
var n,o,u,v,w int32
if l0!=0{goto e
}
f:return
e:g= *_i32(a,uint32(l0)+12)
if l0!=g{goto g
}
h:c= *_i32(a,uint32(l0)+8)
if c!=0{goto i
}
j:Fn11415(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
g:d=g
k:h= *_i32(a,uint32(d)+12)
b= *_i32(a,uint32(d)+8)
if b!=0{goto l
}
m:Fn11415(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!=l0{d=h
goto k
}
goto h
l:e= *_i32(a,uint32(b))
if e==10438120{goto b
}
if e==0{goto n
}
k=e
o:Fn11415(m,k)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto m
n:i= *_i32(a,uint32(b)+12)
if i!=0{goto p
}
q:j= *_i32(a,uint32(b)+16)
if j==0{goto b
}
k=j
goto o
p:Fn11415(m,i)
a=m.M
p=m.ExcPending
if p==0{goto q
}
a:return
i:f= *_i32(a,uint32(c))
if f==10438120{goto c
}
if f==0{goto r
}
o=f
s:Fn11415(m,o)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto j
r:l= *_i32(a,uint32(c)+12)
if l!=0{goto t
}
d:n= *_i32(a,uint32(c)+16)
if n==0{goto c
}
o=n
goto s
t:Fn11415(m,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
goto d
}
func Fn2518(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,n,v,c,w,d,b,x,h,e,y,o,z,i,j,p int32
var q,r,f,s,g,t,A,k,B,C,l,D,E,F int32
var G int64
u= *_i32(a,uint32(l0)+28)
if u!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[67]))
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto e
}
l=b
f:if l==0{goto g
}
E= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,E+20,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
A= *_i32(a,uint32(d))
k=A
c:B= *_i32(a,uint32(k-8))
G=int64(*_i32(a,uint32(B)+12))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=G
return
k:C= *(*int32)(unsafe.Add(a,_consts[67]))
l=C
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
z= *_i32(a,uint32(e)+328)
i=z
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn2537(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,n,v,c,w,d,b,x,h,e,y,o,z,i,j,p int32
var q,r,f,s,g,t,A,k,B,C,l,D,E,F int32
var G int64
u= *_i32(a,uint32(l0)+28)
if u!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[67]))
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto e
}
l=b
f:if l==0{goto g
}
E= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,E+20,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
A= *_i32(a,uint32(d))
k=A
c:B= *_i32(a,uint32(k-8))
G=int64(*_i32(a,uint32(B)+4))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=G
return
k:C= *(*int32)(unsafe.Add(a,_consts[67]))
l=C
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
z= *_i32(a,uint32(e)+328)
i=z
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn2538(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,n,v,c,w,d,b,x,h,e,y,o,z,i,j,p int32
var q,r,f,s,g,t,A,k,B,C,l,D,E,F int32
var G int64
u= *_i32(a,uint32(l0)+28)
if u!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[67]))
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto e
}
l=b
f:if l==0{goto g
}
E= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,E+20,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
A= *_i32(a,uint32(d))
k=A
c:B= *_i32(a,uint32(k-8))
G=int64(*_i32(a,uint32(B)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=G
return
k:C= *(*int32)(unsafe.Add(a,_consts[67]))
l=C
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
z= *_i32(a,uint32(e)+328)
i=z
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn2567(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,n,v,c,w,d,b,x,h,e,y,o,z,i,j,p int32
var q,r,f,s,g,t,A,k,B,C,D,l,E,F,G int32
u= *_i32(a,uint32(l0)+28)
if u!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[67]))
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto e
}
l=b
f:if l==0{goto g
}
F= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,F+20,0,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
w=m.ExcPending
if w==0{return
}
a:return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
y=int32(*_u8(a,uint32(b)+16))
if y&1!=0{goto h
}
r=e
i:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto i
}
g=s
b:t=g
j:if t==0{goto k
}
A= *_i32(a,uint32(d))
k=A
c:B= *_i32(a,uint32(k-8))
C= *_i32(a,uint32(B)+uint32(_consts[68]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(C)
return
k:D= *(*int32)(unsafe.Add(a,_consts[67]))
l=D
goto f
h:o= *_i32(a,uint32(e)+312)
if o==0{goto l
}
z= *_i32(a,uint32(e)+328)
i=z
j=o-1
m:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto m
}
g=q
goto b
l:t=0
goto j
g:Fn11503(m,9,1,0,18,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
}
func Fn2572(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,c,d,n,o,p,f,q,g,r,e,s,t,h int32
var u,v,b,i,w int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
c=22
if l1!=0{b=c
goto a
}
if 2147483647<uint64(l2){b=c
goto a
}
if l3<0{b=c
goto a
}
d= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(d)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,d,base.I32_wrap_i64(l2))
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(l0)+36)
if uint32(q)<uint32(l3){goto d
}
e=f
e:if e==0{goto f
}
t= *_i32(a,uint32(d)+4)
h=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,d,e,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if h<0{b=c
goto a
}
*_i32(a,uint32(l4)+4)=h
v= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l4))=v
b=0
a:i=b
g:w=m.G0
m.G0=w+32
return i
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d:g=Fn11479(m,f,1,l3,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0)+36)=l3
*_i32(a,uint32(l0)+32)=g
e=g
goto e
f:Fn2708(m,8402445,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
i=1
goto g
}
func Fn2775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,c,q,r,e,s,d,f,g,t,h,u,i,j,k,b int32
var v,l,w,n,o,x,y,z,A int32
var B float64
_=z
p=m.G0
c=p-16
m.G0=c
q=Fn13540(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1))=1
e=Fn13279(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=l0-16
f=Fn31602(m,d)
a=m.M
if f==0{goto b
}
B=Fn37884(m,base.F64_convert_i32_s(int32(10)))
a=m.M
g=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(f),B),float64(1e-06)))+1
c:t= *_i32(a,uint32(d))
if t==0{goto d
}
h=1
u= *_i32(a,uint32(d)+8)
if u==h{goto e
}
i=h
f:j=i
g:k=g+int32(uint32(j)>>31)
b=Fn11462(m,(k+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
l=b+20
Fn14169(m,l,10,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n= *_i32(a,uint32(b)+16)
o=l+n
x=int32(*_u8(a,uint32(o-1)))
if x==0{goto h
}
y=0
*_u8(a,uint32(o))=uint8(y)
i: *_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=b
z=Fn13293(m,e,8771525,3,c)
a=m.M
A=m.ExcPending
if A==0{m.G0=c+16
return e
}
a:return 0
b:g=1
goto c
d:j=0
goto g
e:i= -1
goto f
h: *_i32(a,uint32(b)+16)=n-1
goto i
}
func Fn2902(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bg,bU,bV,b6,aC,V,b,bh,bi,bj,bk,bW,o,aD,W,h int32
var X,bl,aE,Y,j,Z,aF,aa,ab,bm,bn,bo,bp,ac,ad,ae int32
var af,bq,br,bs,bt,ag,ah,ai,aj,bu,bv,bw,ak,p,q,c int32
var r,aG,s,k,t,aH,u,v,w,x,y,z,A,B,C,D int32
var al,bx,by,bX,d,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,bz,bY,aW,e,bA,bB,bC,bD,bZ,E,aX,am,i int32
var an,bE,aY,ao,l,ap,aZ,aq,ar,bF,bG,bH,bI,as,at,au int32
var av,bJ,bK,bL,bM,aw,ax,ay,az,bN,bO,bP,aA,F,G,f int32
var H,a0,I,n,J,a1,K,L,N,O,P,Q,R,S,T,U int32
var aB,bQ,bR,b0,g,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bS,b1,b2,b3,b4,bT,b5 int32
bg= *_i32(a,uint32(l0)+16)
bU=3
bV=bg+l2<<(uint(bU)%32)
*_i32(a,uint32(l0)+16)=bV
b6= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=b6+base.B2i32(uint32(bV)<uint32(bg))+int32(uint32(l2)>>29)
aC=int32(uint32(bg)>>(uint(bU)%32))&63
V=64-aC
if uint32(V)<=uint32(l2){b=l0+24
if V!=0{base.MemoryCopy(m,b+aC,l1,V)
}else{}
bh= *_i32(a,uint32(b)+12)
bi= *_i32(a,uint32(b)+4)
bj= *_i32(a,uint32(b)+8)
bk= *_i32(a,uint32(b))
bW= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(l0)+8)
h=3
X=base.I32_rotl(bk+bW+(o&(aD^W)^aD),h)
bl= *_i32(a,uint32(b)+16)
aE=7
Y=base.I32_rotl(aD+bi+(X&(o^W)^W),aE)
j=11
Z=base.I32_rotl(W+bj+(Y&(X^o)^o),j)
aF=19
aa=base.I32_rotl(o+bh+(Z&(X^Y)^X),aF)
ab=base.I32_rotl(X+bl+(aa&(Y^Z)^Y),h)
bm= *_i32(a,uint32(b)+32)
bn= *_i32(a,uint32(b)+28)
bo= *_i32(a,uint32(b)+24)
bp= *_i32(a,uint32(b)+20)
ac=base.I32_rotl(Y+bp+(ab&(aa^Z)^Z),aE)
ad=base.I32_rotl(Z+bo+(ac&(aa^ab)^aa),j)
ae=base.I32_rotl(aa+bn+(ad&(ac^ab)^ab),aF)
af=base.I32_rotl(ab+bm+(ae&(ad^ac)^ac),h)
bq= *_i32(a,uint32(b)+48)
br= *_i32(a,uint32(b)+44)
bs= *_i32(a,uint32(b)+40)
bt= *_i32(a,uint32(b)+36)
ag=base.I32_rotl(ac+bt+(af&(ad^ae)^ad),aE)
ah=base.I32_rotl(ad+bs+(ag&(ae^af)^ae),j)
ai=base.I32_rotl(ae+br+(ah&(ag^af)^af),aF)
aj=base.I32_rotl(af+bq+(ai&(ag^ah)^ag),h)
bu= *_i32(a,uint32(b)+60)
bv= *_i32(a,uint32(b)+56)
bw= *_i32(a,uint32(b)+52)
ak=base.I32_rotl(ag+bw+(aj&(ah^ai)^ah),aE)
p=base.I32_rotl(ah+bv+(ak&(ai^aj)^ai),j)
q=base.I32_rotl(ai+bu+(p&(aj^ak)^aj),aF)
c=1518500249
r=base.I32_rotl(bk+aj+(q&(p|ak)|p&ak)+c,h)
aG=5
s=base.I32_rotl(ak+bl+(r&(p|q)|p&q)+c,aG)
k=9
t=base.I32_rotl(p+bm+(s&(q|r)|q&r)+c,k)
aH=13
u=base.I32_rotl(q+bq+(t&(s|r)|s&r)+c,aH)
v=base.I32_rotl(bi+r+(u&(s|t)|s&t)+c,h)
w=base.I32_rotl(s+bp+(v&(t|u)|t&u)+c,aG)
x=base.I32_rotl(t+bt+(w&(u|v)|u&v)+c,k)
y=base.I32_rotl(u+bw+(x&(w|v)|w&v)+c,aH)
z=base.I32_rotl(bj+v+(y&(w|x)|w&x)+c,h)
A=base.I32_rotl(w+bo+(z&(x|y)|x&y)+c,aG)
B=base.I32_rotl(x+bs+(A&(y|z)|y&z)+c,k)
C=base.I32_rotl(y+bv+(B&(A|z)|A&z)+c,aH)
D=base.I32_rotl(bh+z+(C&(A|B)|A&B)+c,h)
al=base.I32_rotl(A+bn+(D&(B|C)|B&C)+c,aG)
bx=base.I32_rotl(B+br+(al&(C|D)|C&D)+c,k)
by=base.I32_rotl(C+bu+(bx&(al|D)|al&D)+c,aH)
bX=by^bx
d=1859775393
aI=base.I32_rotl(bk+D+(bX^al)+d,h)
aJ=base.I32_rotl(al+bm+(aI^bX)+d,k)
aK=base.I32_rotl(bx+bl+(aJ^(aI^by))+d,j)
aL=15
aM=base.I32_rotl(by+bq+(aJ^aI^aK)+d,aL)
aN=base.I32_rotl(bj+aI+(aK^aJ^aM)+d,h)
aO=base.I32_rotl(aJ+bs+(aM^aK^aN)+d,k)
aP=base.I32_rotl(aK+bo+(aO^(aM^aN))+d,j)
aQ=base.I32_rotl(aM+bv+(aO^aN^aP)+d,aL)
aR=base.I32_rotl(bi+aN+(aP^aO^aQ)+d,h)
aS=base.I32_rotl(aO+bt+(aQ^aP^aR)+d,k)
aT=base.I32_rotl(aP+bp+(aS^(aQ^aR))+d,j)
aU=base.I32_rotl(aQ+bw+(aS^aR^aT)+d,aL)
aV=base.I32_rotl(bh+aR+(aT^aS^aU)+d,h)
*_i32(a,uint32(l0))=aV+bW
bz=base.I32_rotl(aS+br+(aU^aT^aV)+d,k)
*_i32(a,uint32(l0)+12)=aD+bz
bY=base.I32_rotl(aT+bn+(aU^aV^bz)+d,j)
*_i32(a,uint32(l0)+8)=W+bY
*_i32(a,uint32(l0)+4)=o+base.I32_rotl(aU+bu+(bz^aV^bY)+d,aL)
if uint32(aC^127)<uint32(l2){aW=V
for{e=l1+aW
bA= *_i32(a,uint32(e)+12)
bB= *_i32(a,uint32(e)+4)
bC= *_i32(a,uint32(e)+8)
bD= *_i32(a,uint32(e))
bZ= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l0)+4)
aX= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l0)+8)
i=3
an=base.I32_rotl(bD+bZ+(E&(aX^am)^aX),i)
bE= *_i32(a,uint32(e)+16)
aY=7
ao=base.I32_rotl(aX+bB+(an&(E^am)^am),aY)
l=11
ap=base.I32_rotl(am+bC+(ao&(an^E)^E),l)
aZ=19
aq=base.I32_rotl(E+bA+(ap&(an^ao)^an),aZ)
ar=base.I32_rotl(an+bE+(aq&(ao^ap)^ao),i)
bF= *_i32(a,uint32(e)+32)
bG= *_i32(a,uint32(e)+28)
bH= *_i32(a,uint32(e)+24)
bI= *_i32(a,uint32(e)+20)
as=base.I32_rotl(ao+bI+(ar&(aq^ap)^ap),aY)
at=base.I32_rotl(ap+bH+(as&(aq^ar)^aq),l)
au=base.I32_rotl(aq+bG+(at&(as^ar)^ar),aZ)
av=base.I32_rotl(ar+bF+(au&(at^as)^as),i)
bJ= *_i32(a,uint32(e)+48)
bK= *_i32(a,uint32(e)+44)
bL= *_i32(a,uint32(e)+40)
bM= *_i32(a,uint32(e)+36)
aw=base.I32_rotl(as+bM+(av&(at^au)^at),aY)
ax=base.I32_rotl(at+bL+(aw&(au^av)^au),l)
ay=base.I32_rotl(au+bK+(ax&(aw^av)^av),aZ)
az=base.I32_rotl(av+bJ+(ay&(aw^ax)^aw),i)
bN= *_i32(a,uint32(e)+60)
bO= *_i32(a,uint32(e)+56)
bP= *_i32(a,uint32(e)+52)
aA=base.I32_rotl(aw+bP+(az&(ax^ay)^ax),aY)
F=base.I32_rotl(ax+bO+(aA&(ay^az)^ay),l)
G=base.I32_rotl(ay+bN+(F&(az^aA)^az),aZ)
f=1518500249
H=base.I32_rotl(bD+az+(G&(F|aA)|F&aA)+f,i)
a0=5
I=base.I32_rotl(aA+bE+(H&(F|G)|F&G)+f,a0)
n=9
J=base.I32_rotl(F+bF+(I&(G|H)|G&H)+f,n)
a1=13
K=base.I32_rotl(G+bJ+(J&(I|H)|I&H)+f,a1)
L=base.I32_rotl(bB+H+(K&(I|J)|I&J)+f,i)
N=base.I32_rotl(I+bI+(L&(J|K)|J&K)+f,a0)
O=base.I32_rotl(J+bM+(N&(K|L)|K&L)+f,n)
P=base.I32_rotl(K+bP+(O&(N|L)|N&L)+f,a1)
Q=base.I32_rotl(bC+L+(P&(N|O)|N&O)+f,i)
R=base.I32_rotl(N+bH+(Q&(O|P)|O&P)+f,a0)
S=base.I32_rotl(O+bL+(R&(P|Q)|P&Q)+f,n)
T=base.I32_rotl(P+bO+(S&(R|Q)|R&Q)+f,a1)
U=base.I32_rotl(bA+Q+(T&(R|S)|R&S)+f,i)
aB=base.I32_rotl(R+bG+(U&(S|T)|S&T)+f,a0)
bQ=base.I32_rotl(S+bK+(aB&(T|U)|T&U)+f,n)
bR=base.I32_rotl(T+bN+(bQ&(aB|U)|aB&U)+f,a1)
b0=bR^bQ
g=1859775393
a2=base.I32_rotl(bD+U+(b0^aB)+g,i)
a3=base.I32_rotl(aB+bF+(a2^b0)+g,n)
a4=base.I32_rotl(bQ+bE+(a3^(a2^bR))+g,l)
a5=15
a6=base.I32_rotl(bR+bJ+(a3^a2^a4)+g,a5)
a7=base.I32_rotl(bC+a2+(a4^a3^a6)+g,i)
a8=base.I32_rotl(a3+bL+(a6^a4^a7)+g,n)
a9=base.I32_rotl(a4+bH+(a8^(a6^a7))+g,l)
ba=base.I32_rotl(a6+bO+(a8^a7^a9)+g,a5)
bb=base.I32_rotl(bB+a7+(a9^a8^ba)+g,i)
bc=base.I32_rotl(a8+bM+(ba^a9^bb)+g,n)
bd=base.I32_rotl(a9+bI+(bc^(ba^bb))+g,l)
be=base.I32_rotl(ba+bP+(bc^bb^bd)+g,a5)
bf=base.I32_rotl(bA+bb+(bd^bc^be)+g,i)
*_i32(a,uint32(l0))=bf+bZ
bS=base.I32_rotl(bc+bK+(be^bd^bf)+g,n)
*_i32(a,uint32(l0)+12)=aX+bS
b1=base.I32_rotl(bd+bG+(be^bf^bS)+g,l)
*_i32(a,uint32(l0)+8)=am+b1
*_i32(a,uint32(l0)+4)=E+base.I32_rotl(be+bN+(bS^bf^b1)+g,a5)
b2=aW- -64
if uint32(aW+127)<uint32(l2){aW=b2
continue
}
break
break
}
b3=b2
}else{b3=V
}
b4=0
bT=b3
}else{b4=aC
bT=0
}
b5=l2-bT
if b5!=0{base.MemoryCopy(m,l0+b4+24,l1+bT,b5)
}else{}
return
}
func Fn2922(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+16)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+16)=h
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+24
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn2923(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn2923(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+24,l1+f,n)
}else{}
return
}
func Fn2926(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+20)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+20)=h
o= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+28
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn2927(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn2927(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+28,l1+f,n)
}else{}
return
}
func Fn2930(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+32)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+32)=h
o= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+40
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn2931(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn2931(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+40,l1+f,n)
}else{}
return
}
func Fn2934(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+40)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+40)=h
o= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+48
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn2935(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn2935(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+48,l1+f,n)
}else{}
return
}
func Fn2938(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+32)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+32)=h
o= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+40
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn2939(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn2939(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+40,l1+f,n)
}else{}
return
}
func Fn3090(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,b,g,h,c,l,e,i,n,o,p,j,q,f int32
d=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(l2))=d
Fn35786(m,d,d,b+12,l0,l1,-1,l2)
a=m.M
g= *_i32(a,uint32(l2))
if base.B2i32(g!=15)&base.B2i32(g!= -124)!=0{f=d
goto a
}
h= *_i32(a,uint32(b)+12)
c=Fn11462(m,(h+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=0
*_i32(a,uint32(l2))=e
i=c+20
n= *_i32(a,uint32(b)+12)
Fn35786(m,i,n,e,l0,l1,-1,l2)
a=m.M
o= *_i32(a,uint32(l2))
if 0<o{goto c
}
j=0
*_i32(a,uint32(l2))=j
q= *_i32(a,uint32(b)+12)
*_u8(a,uint32(i+q))=uint8(j)
f=c
a:m.G0=b+16
return f
b:return 0
c:Fn11415(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f=e
goto a
}
func Fn3119(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,c,f,r,g,s int32
var t,h,u,v,w int32
d=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(q))
f=c-16
Fn3096(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g= *_i32(a,uint32(c-8))
if g==0{goto e
}
v=Fn33799(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(v)
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:s= *_i32(a,uint32(c-12))
*(*int32)(unsafe.Add(a,_consts[70]))=s
Fn3104(m,f,9022530)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn13876(m,h,9022530,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn3302(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,e,l,n,o,p,c,d,q,f,r,g int32
h=m.G0
b=h-16
m.G0=b
Fn3096(m,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
*_i32(a,uint32(b)+12)=0
e=Fn33588(m,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[70]))=n
o= *_i32(a,uint32(b)+12)
if 0<o{goto c
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1))=d
r=0
*_u8(a,uint32(c+f))=uint8(r)
g=262
f: *_i32(a,uint32(l1)+8)=g
g:m.G0=b+16
return
a:return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto g
c:Fn3097(m,0,8742171)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=2
goto f
d:base.MemoryCopy(m,f,e,c)
goto e
}
func Fn3308(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,d,k,l,n,o,e,p,q,r,f,s,c int32
var g,t,u,v,w,x int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto d
}
e=0
e:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(r))
Fn3096(m,f-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto f
}
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+32)
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(w)
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=l0+16
goto e
f:g=0
Fn13876(m,g,8927173,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn3311(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,d,k,l,n,o,e,p,q,r,f,s,c int32
var g,t,u,v,w,x int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto d
}
e=0
e:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(r))
Fn3096(m,f-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto f
}
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+52)
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(w)
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=l0+16
goto e
f:g=0
Fn13876(m,g,8927173,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn3459(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,c,f,s,d,g,t,u,v,w int32
var x,h,y,i,e,z,A,B,C,j,k,D,E int32
_=D
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o+ -64
m.G0=b
Fn3096(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
if q!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
f=c-40
Fn3096(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= *_i32(a,uint32(c-32))
if d==0{goto e
}
u= *_i32(a,uint32(d))
v= *_i32(a,uint32(u)+96)
w=m.T0[v].(func(*base.Module,int32)int32)(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=Fn35514(m,b,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=c-36
e=Fn3116(m,h,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{goto f
}
*_i32(a,uint32(l1))=e
C=int32(*_u8(a,uint32(e)+4))
if C&64!=0{goto g
}
j=262
h:k=j
i: *_i32(a,uint32(l1)+8)=k
D=Fn35521(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn11501(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:g=0
Fn13876(m,g,8641601,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:A= *_i32(a,uint32(i))
Fn3102(m,f,A,8850456)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=2
goto i
g:j=6
goto h
}
func Fn3580(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,f,n,d,o,g,p,q,e,h,i,r,s int32
var c,t,u int32
j=m.G0
b=j-80
m.G0=b
Fn3096(m,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if l!=1{goto c
}
g=l0+48
p=Fn11608(m,g,b+32,b+12,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
s=m.G0
c=s-16
m.G0=c
*_i32(a,uint32(c)+12)=b+12
*_i32(a,uint32(c)+8)=2522
Fn35848(m,26053112,22635,22636,c+8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.G0=c+16
Fn11603(m,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+80
return
a:return
c:f=1
Fn11502(m,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:e= *_i32(a,uint32(b)+8)
if e!=0{goto e
}
h=9
f:if e!=0{goto g
}
i=12
h:Fn11503(m,h,1,e,i,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:h=2
goto f
g:i=0
goto h
}
func Fn3638(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,t,h,u,i,v,w,x,j,y,b,k,l,c int32
var z,d,A,B,n,C,o,p,q,r,s,D int32
_,_=v,A
if l1&128==0{goto a
}
e= *_i32(a,uint32(l2))
f=e<<2
g= *_i32(a,uint32(l0))
if g!=0{goto c
}
i=f
d:v=Fn13743(m,l0,i,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(l2))
j=x
e:if j<=0{goto a
}
y= *_i32(a,uint32(l0))
b=y
k=0
f:if b!=0{goto g
}
d=4
h:A=Fn13743(m,l0,d,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
n= *_i32(a,uint32(l0))
C= *_i32(a,uint32(n)+16)
o=n
p=d
q=C
i: *_i32(a,uint32(o+q)+20)=538976288
r= *_i32(a,uint32(l0))
*_i32(a,uint32(r)+16)=p
s=k+1
D= *_i32(a,uint32(l2))
if s<D{b=r
k=s
goto f
}
a:return
c:t= *_i32(a,uint32(g)+16)
h=t+f
u= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(u){j=e
goto e
}
i=h
goto d
b:return
g:l= *_i32(a,uint32(b)+16)
c=l+4
z= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(z){o=b
p=c
q=l
goto i
}
d=c
goto h
}
func Fn4094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,n,c,f,o,g,p,h,i,q,j,k,l,d int32
e=254
b= *_i32(a,uint32(l1))
if uint32(l2)<uint32(b+2){d=e
goto a
}
if uint32(l3)<=65535{goto b
}
if uint32(l2)<uint32(b+4){d=e
goto a
}
c=1
*_i32(a,uint32(l1))=b+c
f=l3-65536
o=int32(uint32(f)>>18)|216
*_u8(a,uint32(b))=uint8(o)
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=g+c
p=int32(uint32(f)>>10)
*_u8(a,uint32(g))=uint8(p)
h= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h+c
i=l3&1023|56320
q=int32(uint32(i)>>8)
*_u8(a,uint32(h))=uint8(q)
j=i
k=4
c:l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+1
*_u8(a,uint32(l))=uint8(j)
d=k
a:return base.I32_extend8_s(d)
b: *_i32(a,uint32(l1))=b+1
n=int32(uint32(l3)>>8)
*_u8(a,uint32(b))=uint8(n)
j=l3
k=2
goto c
}
func Fn4141(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,n,o,p,d,q,r,s,t,e,u,v,f,g,w,x int32
var h,i,c,j,k,y,z,A,B,l int32
_,_,_,_=s,u,w,y
b= *_i32(a,uint32(l0)+108)
n= *_i32(a,uint32(b)+20)
if n==3{goto c
}
l=10
d:return l
c:o= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(o))
d=Fn4160(m,p,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+24)=d
if d==0{goto b
}
r= *_i32(a,uint32(b)+12)
s=Fn3928(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+20)=4
e= *_i32(a,uint32(b)+16)
if e!=0{goto e
}
f:f= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(f)+8)
if g!=0{goto g
}
i=f
h:c= *_i32(a,uint32(i)+4)
if c==0{goto b
}
j= *_i32(a,uint32(c)+16)
if j==c{goto b
}
k= *_i32(a,uint32(b)+12)
if k!=0{goto i
}
j:y=Fn4137(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+4)
*_i32(a,uint32(A)+4)=0
b:B= *_i32(a,uint32(b)+24)
l=B
goto d
a:return 0
e:u=Fn3928(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto f
g:w=Fn4117(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h= *_i32(a,uint32(b)+4)
*_i32(a,uint32(h)+8)=0
i=h
goto h
i: *_i32(a,uint32(k)+28)=j
goto j
}
func Fn4332(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,e,o,p,f,g,c,h,i,q,r,j,k,d,s,t int32
var b,u,l int32
n=int32(*_u8(a,uint32(l2+l3-1)))
e=int32(*_u8(a,uint32(l2)))
o= *(*int32)(unsafe.Add(a,_consts[72]))
p=base.I32_rem_u_s(n*(e*e)+l3,o)
f=p<<4
g= *_i32(a,uint32(f)+uint32(_consts[73]))
if g==0{goto a
}
c=f+21700320
h=g
b:i= *_i32(a,uint32(c)+8)
if l3==i{goto c
}
if uint32(l3)<uint32(i){goto a
}
d:r= *_i32(a,uint32(c)+12)
j=r<<4
k= *_i32(a,uint32(j)+uint32(_consts[74]))
if k!=0{c=j+21700304
h=k
goto b
}
a:d=0
e:if d!=0{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[75]))
b=Fn3771(m,l0,t,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
if b!=0{goto h
}
l=0
i:return l
c:q=Fn37983(m,h,l2,l3)
a=m.M
if base.B2i32(q==0)==0{goto d
}
d=c
goto e
f:s= *_i32(a,uint32(d)+4)
return s
g:return 0
h:if l1==0{goto j
}
*_i32(a,uint32(b)+28)=l1
k:l=b
goto i
j: *_i32(a,uint32(b)+28)=b
goto k
}
func Fn4376(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,e,k,l,f,g,n,o,p,h,d,q,r,s,t int32
var u,v,w,x,y,z,i,A,B,b int32
_,_,_=r,s,t
j=m.G0
c=j-32
m.G0=c
e=l0+68
k= *_i32(a,uint32(l0)+84)
Fn3790(m,e,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
*_i32(a,uint32(l0)+72)=f
if l2!=0{goto c
}
g=f
d:if g==0{goto e
}
p=int32(*_u8(a,uint32(l1)))
h=base.B2i32(p==63)
d=Fn4355(m,28081424,l0,0,l1+h,l2-h,20,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=28081412{b=d
goto b
}
r=28081440
s=28081436
t=28081432
u= *(*int32)(unsafe.Add(a,_consts[76]))
v=Fn3784(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[76]))=v
x= *(*int32)(unsafe.Add(a,_consts[77]))
y=Fn4337(m,x,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=y
i= *(*int32)(unsafe.Add(a,_consts[78]))
if i==0{b=d
goto b
}
A=Fn4330(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[78]))=A
b=d
b:m.G0=c+32
return b
a:return 0
c:g=l1
goto d
e:n= *_i32(a,uint32(l0)+84)
Fn3790(m,e,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=0
goto b
}
func Fn4377(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,e,k,l,f,g,n,o,p,h,d,q,r,s,t int32
var u,v,w,x,y,z,i,A,B,b int32
_,_,_=r,s,t
j=m.G0
c=j-32
m.G0=c
e=l0+76
k= *_i32(a,uint32(l0)+84)
Fn3790(m,e,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
*_i32(a,uint32(l0)+80)=f
if l2!=0{goto c
}
g=f
d:if g==0{goto e
}
p=int32(*_u8(a,uint32(l1)))
h=base.B2i32(p==35)
d=Fn4355(m,28081424,l0,0,l1+h,l2-h,21,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=28081412{b=d
goto b
}
r=28081440
s=28081436
t=28081432
u= *(*int32)(unsafe.Add(a,_consts[76]))
v=Fn3784(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[76]))=v
x= *(*int32)(unsafe.Add(a,_consts[77]))
y=Fn4337(m,x,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=y
i= *(*int32)(unsafe.Add(a,_consts[78]))
if i==0{b=d
goto b
}
A=Fn4330(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[78]))=A
b=d
b:m.G0=c+32
return b
a:return 0
c:g=l1
goto d
e:n= *_i32(a,uint32(l0)+84)
Fn3790(m,e,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=0
goto b
}
func Fn4452(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,t,g,u,b,v,w,h,i,x,j,k,l,n,y int32
var o,p,z,A,B,c,q,r,d,C,s int32
e=0
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto d
}
b=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto e
}
h=1
i=Fn11520(m,b,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{o=i
goto c
}
j=b
k=9
l=h
n=4
f:Fn11503(m,k,l,0,n,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:return
c:p=Fn4414(m,o,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if p==0{goto b
}
A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
c= *_i32(a,uint32(p)+12)
if c==0{goto b
}
q= *_i32(a,uint32(c))
if q==0{goto b
}
r=q
d=c+4
g:Fn11571(m,l1,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s= *_i32(a,uint32(d))
if s!=0{r=s
d=d+4
goto g
}
goto b
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{j=e
k=f
l=e
n=0
goto f
}
a:return
e:w= *_i32(a,uint32(b))
o=w
goto c
}
func Fn4783(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,b,c,f,g,p,h,q,r,i,s,j,k,d,l int32
var t,e,u int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-16
f= *_i32(a,uint32(c))
if f==0{goto d
}
if f!=0{}
e:h=b-8
*_i64(a,uint32(h))=0
q=Fn13254(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=q
i=Fn4785(m,c,3553,1,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=b-4
*_i32(a,uint32(j))=0
*_i32(a,uint32(h))=i
switch i{case 0,15,21,22,24,32:goto f
default:}
k= *_i32(a,uint32(c))
d=0
if k==d{e=d
goto b
}
l= *_i32(a,uint32(k)+540)
if l==0{e=d
goto b
}
t= *_i32(a,uint32(l)+24)
e=t
b: *_i32(a,uint32(j))=e
Fn13803(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
f:return
c:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
d:g=0
Fn13876(m,g,9058008,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
goto e
}
func Fn5097(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,c,d,j,k,l,n,o,p,q,e,f,r int32
var s,t,u,v,w int32
_=u
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-32
m.G0=b
c= *_i32(a,uint32(l0)+80)
d= *_i32(a,uint32(c))
if d==0{goto d
}
n= *_i32(a,uint32(d)+8)
if uint32(n)<=1{goto e
}
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+28)
if f!=0{goto f
}
t= *_i32(a,uint32(e)+68)
u=m.T0[t].(func(*base.Module,int32,int64)int32)(m,e,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g: *_i64(a,uint32(l0)+104)= -1
Fn5096(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:j= *_i32(a,uint32(c)+24)
k= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=k
Fn13876(m,0,9048228,b)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:o= *_i32(a,uint32(c)+24)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b)+16)=p
Fn13876(m,0,9022407,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:r=int32(*_u8(a,uint32(f)+56))
if r!=1{goto g
}
Fn13870(m,2,8988115,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn5257(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,c,j,k,e,l,n,o,b,p,q,r,s int32
var t,f,u int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
d= *(*int32)(unsafe.Add(a,_consts[79]))
if d!=0{goto c
}
d:r= *(*int32)(unsafe.Add(a,_consts[82]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
f=s
f:u=m.G0
m.G0=u+32
return f
b:base.Wasm_trap_unreachable()
for{}
c:c= *(*int32)(unsafe.Add(a,_consts[80]))
if c==0{goto g
}
e= *_i32(a,uint32(c)+12)
if e==0{goto a
}
l=int32(*_u8(a,uint32(e)))
if l==1{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[81]))
o= *_i32(a,uint32(c))
if n!=o{goto a
}
h:b= *_i32(a,uint32(d))
p=int32(*_u8(a,uint32(b)+4))
if p&64==0{goto i
}
j: *_i32(a,uint32(l0)+24)=b
f=0
goto f
a: *(*int64)(unsafe.Add(a,_consts[81]))=0
goto d
g:j=int32(*_u8(a,uint32(l0)+29))
if j!=1{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[81]))
if k==0{goto h
}
goto a
i:q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=q+1
goto j
e:return 0
}
func Fn5272(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,d,j,c,k,l,e,n,b,o,p,q,r,f int32
var s,t,u int32
var v,w int64
_=t
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
d=i-16
m.G0=d
j= *(*int32)(unsafe.Add(a,_consts[83]))
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto b
}
l= *_i32(a,uint32(c)+84)
if l==0{goto b
}
e=Fn5162(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(c)+104)
o=int32(*_u8(a,uint32(b)+4))
if o&64==0{goto d
}
e: *_i32(a,uint32(e))=b
v= *_i64(a,uint32(b)+8)
if v==0{goto f
}
f=b
g:base.MemoryCopy(m,e+4,c,int32(156))
*_i32(a,uint32(c)+84)=0
s= *(*int32)(unsafe.Add(a,_consts[84]))
*_i32(a,uint32(d)+8)=13
*_i32(a,uint32(d))=e
t=Fn13284(m,s,f,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=d+16
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p= *_i32(a,uint32(b))
*_i32(a,uint32(b))=p+1
goto e
f:q= *_i32(a,uint32(b)+16)
w=Fn13773(m,b+20,q)
a=m.M
*_i64(a,uint32(b)+8)=w
r= *_i32(a,uint32(e))
f=r
goto g
}
func Fn5312(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,i,j,s,k,l,n,o,t,u int32
var p,b,v,q int32
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto d
}
if c==0{goto b
}
g=int32(*_u8(a,uint32(l0)+56))
if g==3{b=1
goto a
}
switch g-1{case 0:goto b
case 1:goto e
default:}
h=1
i=l0+48
j=Fn11523(m,i,h)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if j!=2{goto f
}
k=i
l=9
n=h
o=3
g:Fn11503(m,l,n,0,o,k)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
return
a:v=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if v!=0{goto h
}
q=2
i: *_i32(a,uint32(l1)+8)=q
*(*uint8)(unsafe.Add(a,_consts[85]))=uint8(b)
return
f:b=base.B2i32(j!=0)
goto a
e:b=0
goto a
b:u=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if u!=0{goto j
}
p=2
k: *_i32(a,uint32(l1)+8)=p
return
d:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{f=0
k=e
l=d
n=f
o=f
goto g
}
c:return
j:p=3
goto k
h:q=3
goto i
}
func Fn5370(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,d,l,n,e,o,p,q,c,r,s,f,g int32
var t,h,u,v,w,x int32
var y int64
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0-8))
d=28090392
l= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[87]))=l
n=int32(*_u8(a,uint32(b)+81))
if n!=0{goto d
}
e:f= *_i32(a,uint32(b))
if f==0{goto a
}
g= *_i32(a,uint32(f)+60)
if g==0{goto a
}
m.T0[g].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:h= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(l1))=h
u= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(l2))=(u-h)>>4
v=Fn13540(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=m.G0
m.G0=x+32
return v
c:base.Wasm_trap_unreachable()
for{}
d:e= *(*int32)(unsafe.Add(a,_consts[87]))
o= *(*int32)(unsafe.Add(a,_consts[88]))
if e==o{goto f
}
c=e
g:y= *_i64(a,uint32(b)+72)
r= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c)+8)=r
*_i64(a,uint32(c))=y
s= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=s+16
goto e
f:Fn13218(m,d)
a=m.M
p=m.ExcPending
if p==0{q= *(*int32)(unsafe.Add(a,_consts[87]))
c=q
goto g
}
b:return 0
}
func Fn5462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,o,p,h,q,r,d,i,s,j,t,e,k,u,l int32
var f,n,v,g int32
b=0
c= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(c)+4)
if o==b{g=b
goto a
}
p= *_i32(a,uint32(l0)+32)
if p<=l1{g=b
goto a
}
h= *_i32(a,uint32(c)+28)
if h!=0{goto c
}
t= *_i32(a,uint32(c)+40)
e=t+l1<<4
k= *_i32(a,uint32(e))
u= *_i32(a,uint32(e)+4)
l= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l2)+8)=l
*_i32(a,uint32(l2)+4)=u
*_i32(a,uint32(l2))=k
if l&65280!=0{f=k
goto b
}
return 1
a:return g
b:n=1
v= *_i32(a,uint32(f))
*_i32(a,uint32(f))=v+n
g=n
goto a
c:q= *_i32(a,uint32(h))
r= *_i32(a,uint32(q)+48)
d=r+l1*24
i= *_i32(a,uint32(d))
s= *_i32(a,uint32(d)+4)
j= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l2)+8)=j
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=i
if j&65280!=0{f=i
goto b
}
return 1
}
func Fn5879(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,i,e,j,f,k int32
var l,c,g,n int64
if l1==0{return-1
}
d= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(d))
b= *_i32(a,uint32(d)+24)
base.MemoryFill(m,l1,int32(0),int32(144))
i=int32(*_u8(a,uint32(b)+122))
if i&8!=0{e=16384
}else{l=int64(*_u32(a,uint32(b)))
*_i64(a,uint32(l1)+48)=l
e=32768
}
j= *_i32(a,uint32(b)+16)
f=e|j&511
*_i32(a,uint32(l1)+24)=f
c=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(l1)+88)=c
*_i64(a,uint32(l1)+104)=c
*_i64(a,uint32(l1)+72)=c
k=int32(*_u8(a,uint32(h)+268))
if k&4==0{*_i32(a,uint32(l1)+24)=f&49517
}else{}
g= -1
*_i64(a,uint32(l1)+40)=g
*_i64(a,uint32(l1)+16)=1
*_i64(a,uint32(l1))=12
*_i64(a,uint32(l1)+64)=g
*_i32(a,uint32(l1)+56)= -1
n=int64(*_u16(a,uint32(b)+120))
*_i64(a,uint32(l1)+8)=n
return 0
}
func Fn5920(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,d,e,l,b,n,c,o,p,h,q,r,f,s,t int32
var g,u,i int64
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
d=0
e=Fn14087(m,d,d)
a=m.M
if e<d{goto d
}
b=Fn11462(m,e<<2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=Fn14087(m,e,b)
a=m.M
if c<0{goto e
}
h=Fn13257(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
Fn13263(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c!=0{goto f
}
b:Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d: *_i32(a,uint32(l1)+8)=2
l= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[89]))=l
return
e:o= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[89]))=o
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
f:f=b
g=0
g:u=int64(*_u32(a,uint32(f)))
Fn11558(m,l1,g,u)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=g+1
if base.I64_extend_i32_u(c)!=i{f=f+4
g=i
goto g
}
goto b
goto b
}
func Fn6353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,c int32
var o int64
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+48)))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+56
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8570544,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(a)+4))=j
o= *(*int64)(unsafe.Add(b,uint32(a)+56))
*(*uint32)(unsafe.Add(b,uint32(a)+8))=uint32(o)
k= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+12))=k
l=Fn6514(m,l1,l4,l2,9305513,8600108,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=l
c=0
goto c
}
func Fn6396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,c int32
var o int64
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+48)))=a+56
*(*int32)(unsafe.Add(b,uint32(a)+44))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8785150,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:o= *(*int64)(unsafe.Add(b,uint32(a)+56))
*(*int64)(unsafe.Add(b,uint32(a+16)))=o
h= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+8))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a)+12))=k
l=Fn6514(m,l1,l4,l2,9172839,8785210,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=l
c=0
goto c
}
func Fn6397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,c int32
var o float64
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+48)))=a+56
*(*int32)(unsafe.Add(b,uint32(a)+44))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8997804,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:o= *(*float64)(unsafe.Add(b,uint32(a)+56))
*(*float64)(unsafe.Add(b,uint32(a+16)))=o
h= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+8))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a)+12))=k
l=Fn6514(m,l1,l4,l2,9197791,8864175,a)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=l
c=0
goto c
}
func Fn6418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,o,c int32
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+48)))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+44))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8391515,a+32)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c= -1
c:m.G0=a+80
return c
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+60))
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(a)+4))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+8))=k
l= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a)+12))=l
n=Fn6514(m,l1,l4,l2,9174075,8437258,a)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=n
c=0
goto c
}
func Fn6496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,k,l,n,o,p,q,r,d int32
var s int64
_=q
e=m.G0
b=e-32
m.G0=b
f=Fn6499(m,l2,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{goto c
}
c= *_i32(a,uint32(b)+28)
if c<=0{goto d
}
j=Fn13257(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=j
Fn6500(m,l2,b+8,c,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e:n=int32(*_u16(a,uint32(l2)+148))
if n==0{goto f
}
p= *_i32(a,uint32(l3))
q=Fn13302(m,p,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g:d=0
b:m.G0=b+32
return d
a:return 0
c:h=int32(*_u16(a,uint32(l2)+148))
if h==0{goto h
}
Fn11567(m,l3,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= -1
goto b
h: *_i32(a,uint32(l1)+8)=2
d= -1
goto b
d: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
goto e
f:o= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=o
s= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=s
goto g
}
func Fn6520(m*base.Module,l0 int32,l1 int32){b:=m.M
var q,a,i,r,e,s,f,t,u,j,g,v,h,w int32
var k,c,l,n,d,o,p int64
q=m.G0
a=q-32
m.G0=a
i=a+31
k=base.I64_extend_i32_s(l1)
if l1<0{r=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(r)
e=a+30
c=0-k
for{l=10
n=base.I64_div_u_s(c,l)
s=base.I32_wrap_i64(c-n*l)|48
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(s)
f=e-1
if 9<uint64(c){e=f
c=n
continue
}
break
break
}
t=45
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(t)
h=f
}else{u=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(u)
j=i
d=k
for{g=j-1
o=10
p=base.I64_div_u_s(d,o)
v=base.I32_wrap_i64(d-p*o)|48
*(*uint8)(unsafe.Add(b,uint32(g)))=uint8(v)
if 9<uint64(d){j=g
d=p
continue
}
break
break
}
h=g
}
Fn6484(m,l0,h,i-h)
b=m.M
w=m.ExcPending
if w!=0{return
}
m.G0=a+32
return
}
func Fn6521(m*base.Module,l0 int32,l1 int64){b:=m.M
var p,a,i,q,e,r,f,s,t,j,g,u,h,v int32
var c,k,l,d,n,o int64
p=m.G0
a=p-32
m.G0=a
i=a+31
if l1<0{q=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(q)
c=0-l1
e=a+30
for{k=10
l=base.I64_div_u_s(c,k)
r=base.I32_wrap_i64(c-l*k)|48
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(r)
f=e-1
if 9<uint64(c){c=l
e=f
continue
}
break
break
}
s=45
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(s)
h=f
}else{t=0
*(*uint8)(unsafe.Add(b,uint32(a)+31))=uint8(t)
d=l1
j=i
for{g=j-1
n=10
o=base.I64_div_u_s(d,n)
u=base.I32_wrap_i64(d-o*n)|48
*(*uint8)(unsafe.Add(b,uint32(g)))=uint8(u)
if 9<uint64(d){d=o
j=g
continue
}
break
break
}
h=g
}
Fn6484(m,l0,h,i-h)
b=m.M
v=m.ExcPending
if v!=0{return
}
m.G0=a+32
return
}
func Fn6683(m*base.Module,l0 int32)int32{a:=m.M
var n,V,W,d,X,Y,Z,aa,o,ab,p,ac,q,ad,r,ae int32
var s,af,t,g,k,ag,u,ah,ai,v,h,w,aj,e,f,x int32
var ak,l,y,z,al,A,am,B,C,D,i,E,j,F,G,H int32
var I,J,K,b,c,L,N,O,P,Q,R,S,T,U int32
var an,ao,ap,aq,ar,as,at,au,av,aw int64
n=1
V= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(l0)+16)
d=Fn11470(m,n,(V-int32(uint32(W^-1)>>30)&n)<<4+83368)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=65535
*_u16(a,uint32(d)+uint32(_consts[90]))=uint16(Y)
Z=Fn11470(m,1,208)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(d))=Z
o=Fn11440(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(d)+20)=o
p=0
Fn13253(m,o,p,4974,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
q=Fn11440(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(d)+uint32(_consts[91]))=q
r=0
Fn13253(m,q,r,4975,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
s=d+83320
Fn13598(m,s,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=0
*_i32(a,uint32(d)+uint32(_consts[92]))=t
g= *_i32(a,uint32(l0)+24)
if g==t{goto b
}
k=d+83352
ag=int32(*_u8(a,uint32(l0)+19))
if ag&2==0{goto c
}
u= *_i32(a,uint32(l0)+216)
if u==0{goto c
}
ah= *(*int32)(unsafe.Add(a,_consts[0]))
ai= *_i32(a,uint32(ah+u))
v=ai
d:h= *_i32(a,uint32(v))
w=h+g<<4
aj=int32(*_u8(a,uint32(l0)))
if aj!=1{goto e
}
D=g&3
if D!=0{goto f
}
J=k
K=h
g:if uint32((g-1)&268435455)<3{goto b
}
b=J
c=K
h:ap= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ap
aq= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aq
L=24
ar= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ar
N=16
as= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=as
O=40
at= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=at
P=32
au= *_i64(a,uint32(c+P))
*_i64(a,uint32(b+P))=au
Q=48
av= *_i64(a,uint32(c+Q))
*_i64(a,uint32(b+Q))=av
R=56
aw= *_i64(a,uint32(c+R))
*_i64(a,uint32(b+R))=aw
S= -64
T=c-S
if T!=w{b=b-S
c=T
goto h
}
b:U=27996444
base.MemoryCopy(m,U,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[93]))=4976
*(*int32)(unsafe.Add(a,_consts[94]))=83320
*_i32(a,uint32(d)+uint32(_consts[95]))=U
*(*int32)(unsafe.Add(a,_consts[96]))=0
return s
a:return 0
c:v=l0+32
goto d
e:e=k
f=h
i:x=4
ak= *_i32(a,uint32(f+x))
l= *_i32(a,uint32(f))
y=8
z= *_i32(a,uint32(f+y))
*_i32(a,uint32(e+y))=z
*_i32(a,uint32(e+x))=ak
*_i32(a,uint32(e))=l
if z&65280!=0{goto j
}
k:A=12
am= *_i32(a,uint32(f+A))
*_i32(a,uint32(e+A))=am
B=16
C=f+B
if C!=w{e=e+B
f=C
goto i
}
goto b
j:al= *_i32(a,uint32(l))
*_i32(a,uint32(l))=al+1
goto k
f:i=k
E=D
j=h
l:an= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=an
ao= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ao
F=16
G=i+F
H=j+F
I=E-1
if I!=0{i=G
E=I
j=H
goto l
}
J=G
K=H
goto g
}
func Fn6877(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,e,k,g,c,l,h,n,o,d,p,i,q,f int32
j=m.G0
b=j-272
m.G0=b
e= *_i32(a,uint32(l0)+16)
k=int32(*_u16(a,uint32(e-6)))
*_i32(a,uint32(b)+4)=k
g=e-268
*_i32(a,uint32(b))=g
c=Fn11088(m,b+16,255,9094969,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
h=1
n=int32(*_u8(a,uint32(g)))
if n==0{f=h
goto b
}
o= *_i32(a,uint32(e-12))
if o==0{f=h
goto b
}
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto c
}
d: *_i32(a,uint32(l1))=d
q=0
*_u8(a,uint32(c+i))=uint8(q)
f=262
b: *_i32(a,uint32(l1)+8)=f
m.G0=b+272
return
a:return
c:base.MemoryCopy(m,i,b+16,c)
goto d
}
func Fn6968(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,n,o,b,h,p,f,q,r,s,c,i,t,u,d int32
var j,v,w,x,y,z,k,l int32
_,_=r,y
e= *_i32(a,uint32(l0)+uint32(_consts[91]))
g= *_i32(a,uint32(e)+20)
if g!=0{goto d
}
e:return
d:n= *_i32(a,uint32(e)+8)
o= *_i32(a,uint32(e)+16)
b=o
h=g
f:p=int32(*_u8(a,uint32(b)+8))
if p==0{goto a
}
f= *_i32(a,uint32(b))
if f==0{goto a
}
q= *_i32(a,uint32(f))
r=Fn6490(m,q,l1,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c= *_i32(a,uint32(f)+40)
if c==0{goto a
}
i= *_i32(a,uint32(c)+20)
if i==0{goto a
}
t= *_i32(a,uint32(c)+8)
u= *_i32(a,uint32(c)+16)
d=u
j=i
g:v=int32(*_u8(a,uint32(d+8)))
if v!=0{goto h
}
c:k=j-1
if k!=0{d=d+(32-t<<2&16)
j=k
goto g
}
a:l=h-1
if l!=0{b=b+(32-n<<2&16)
h=l
goto f
}
goto e
b:return
h:w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w))
y=Fn6490(m,x,l1,1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto c
goto c
}
func Fn7238(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,d,e,k,l,f,n,g,b,o,p,c,q,r int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(j-16))
if d==0{goto b
}
g= *_i32(a,uint32(d))
if g==0{goto c
}
c= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1))=c
q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto d
}
r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=r+1
*_i32(a,uint32(l1)+8)=262
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:e= *(*int32)(unsafe.Add(a,_consts[97]))
if e!=0{goto g
}
h:f=0
Fn13876(m,f,8521472,f)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(e)+16)
l= *(*int32)(unsafe.Add(a,_consts[98]))
if k==l{goto e
}
goto h
c:b= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l1))=b
o=int32(*_u8(a,uint32(b)+4))
if o&64==0{p= *_i32(a,uint32(b))
*_i32(a,uint32(b))=p+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
d: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,f,c,g,h,d,i,j,k,e,l,n,o,p,q,r int32
b= *_i32(a,uint32(l2))
f=int32(*_u8(a,uint32(l0)+8))
switch f-8{case 0:goto b
case 1:goto c
default:}
d:Fn7818(m,l3,8987169,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e:return
c:j= *(*int32)(unsafe.Add(a,_consts[100]))
k= *(*int32)(unsafe.Add(a,_consts[101]))
e=Fn13506(m,l0,0,j,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{goto f
}
o=Fn11115(m,e,1,b+l1<<2-4,8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!= -1{goto e
}
Fn7818(m,l3,9059566,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(c)+16)
h= *(*int32)(unsafe.Add(a,_consts[99]))
if g!=h{goto d
}
d= *_i32(a,uint32(c-32))
if!(d<0){*_i32(a,uint32(b+l1<<2-4))=d
return
}
Fn7818(m,l3,9048203,0)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
f:Fn7818(m,l3,8783371,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
}
func Fn7897(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,p,q,r,s int32
var t,d int32
_=q
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,8635180,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
k= *_i32(a,uint32(b)+8)
if k!=32{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
p= *_i32(a,uint32(b)+12)
q=Fn36997(m,c+20,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1))=c
s=0
*_u8(a,uint32(c)+52)=uint8(s)
t= *_i32(a,uint32(c)+4)
if t&64!=0{goto e
}
d=262
f: *_i32(a,uint32(l1)+8)=d
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[97]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[102]))
Fn11514(m,l,1,8838641,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e:d=6
goto f
}
func Fn8004(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,c,p,d,q int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,8635180,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
k= *_i32(a,uint32(b)+8)
if k!=1248{goto d
}
o= *_i32(a,uint32(b)+12)
c=Fn11453(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=1216
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
base.MemoryCopy(m,c+20,o+32,d)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(c)+1236)=uint8(q)
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[97]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[102]))
Fn11514(m,l,1,8839564,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn8010(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,c,p,d,q int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,8635180,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
k= *_i32(a,uint32(b)+8)
if k!=3584{goto d
}
o= *_i32(a,uint32(b)+12)
c=Fn11453(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=1184
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
base.MemoryCopy(m,c+20,o+2400,d)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=0
*_u8(a,uint32(c)+1204)=uint8(q)
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[97]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[102]))
Fn11514(m,l,1,8839614,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn8111(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,d,e,f,o,p,q,g,b,h,r,i,s,j int32
var t,u,v int32
var k int64
_=p
l= *_i32(a,uint32(l0)+28)
if l!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
d=c-4128
e= *_i32(a,uint32(d))
if e==0{goto e
}
k=0
*_i64(a,uint32(c-4120))=k
p=Fn11225(m,e,k,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c-4152
b= *_i32(a,uint32(g))
if b!=0{goto f
}
g:j= *_i32(a,uint32(d))
if j!=0{goto h
}
c:v=0
*_u8(a,uint32(c-4100))=uint8(v)
i:return
d:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
e:f=0
Fn13876(m,f,9022530,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
f:h= *_i32(a,uint32(b)+4)
if h&64!=0{goto b
}
r= *_i32(a,uint32(b))
i=r-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if h&128!=0{goto j
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b: *_i32(a,uint32(g))=0
goto g
j:Fn38023(m,b)
a=m.M
goto b
h:t=Fn11240(m,j,c-4100)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
goto c
goto c
}
func Fn8199(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,e,f,p,q,c,r,s,g int32
var d,h,i int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=0
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
n=Fn11538(m,l,8805266,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
e= *_i32(a,uint32(k-4128))
if e==0{goto c
}
d= *_i64(a,uint32(b)+8)
if d<=0{goto d
}
h=4026531840
if uint64(h)<=uint64(d){goto e
}
i=d
f:c=Fn11212(m,e,base.I32_wrap_i64(i))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(l1))=c
s= *_i32(a,uint32(c)+4)
if s&64!=0{goto h
}
g=262
i: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
a:return
c:f=0
Fn13876(m,f,9022530,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
d:Fn11511(m,1,9435437,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:i=h
goto f
g: *_i32(a,uint32(l1)+8)=2
goto b
h:g=6
goto i
}
func Fn8221(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,b,d,k,e,l,f,n,g,o,p,q,r int32
var s int32
var t int64
_=r
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-24))
b= *_i32(a,uint32(c)+4)
if b==0{goto e
}
d= *_i32(a,uint32(b))
if d!=0{goto f
}
*_i32(a,uint32(c))=0
g: *_i32(a,uint32(c)+4)=d
k= *_i32(a,uint32(c)+8)
e=1
*_i32(a,uint32(c)+8)=k-e
t= *_i64(a,uint32(b)+8)
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=l
*_i64(a,uint32(l1))=t
f=0
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+16)=f
n= *_i32(a,uint32(b)+20)
g=n-e
*_i32(a,uint32(b)+20)=g
if g!=0{goto a
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=int32(*_u8(a,uint32(l1)+8))
if p==0{goto h
}
c:return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
e: *_i32(a,uint32(l1)+8)=0
goto a
f: *_i32(a,uint32(d)+4)=0
goto g
h:q= *(*int32)(unsafe.Add(a,_consts[103]))
r=Fn11970(m,q,8908413,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto c
goto c
}
func Fn8222(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,b,d,k,e,l,f,n,g,o,p,q,r int32
var s int32
var t int64
_=r
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(j-24))
b= *_i32(a,uint32(c))
if b==0{goto e
}
d= *_i32(a,uint32(b)+4)
if d!=0{goto f
}
*_i32(a,uint32(c)+4)=0
g: *_i32(a,uint32(c))=d
k= *_i32(a,uint32(c)+8)
e=1
*_i32(a,uint32(c)+8)=k-e
t= *_i64(a,uint32(b)+8)
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=l
*_i64(a,uint32(l1))=t
f=0
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b)+16)=f
n= *_i32(a,uint32(b)+20)
g=n-e
*_i32(a,uint32(b)+20)=g
if g!=0{goto a
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=int32(*_u8(a,uint32(l1)+8))
if p==0{goto h
}
c:return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
e: *_i32(a,uint32(l1)+8)=0
goto a
f: *_i32(a,uint32(d))=0
goto g
h:q= *(*int32)(unsafe.Add(a,_consts[103]))
r=Fn11970(m,q,8908373,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto c
goto c
}
func Fn8311(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,d,n,o,p,q,r,b,s,t,u,f,g,h int32
var v,e,i,w,c,x int32
var y int64
_,_=p,t
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l-16))
n=int32(*_u8(a,uint32(d)+20))
if n&1!=0{goto d
}
r= *_i32(a,uint32(d)+16)
if r!=0{goto e
}
f:s= *(*int32)(unsafe.Add(a,_consts[103]))
t=Fn11970(m,s,8695587,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:o= *(*int32)(unsafe.Add(a,_consts[103]))
p=Fn11970(m,o,9477748,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
g:f= *_i32(a,uint32(b)+8)
if f&65280==0{c=b
goto b
}
if f&255==10{goto h
}
e=b
i:i= *_i32(a,uint32(e))
w= *_i32(a,uint32(i))
*_i32(a,uint32(i))=w+1
c=e
b:y= *_i64(a,uint32(c))
x= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=x
*_i64(a,uint32(l1))=y
return
e:b= *_i32(a,uint32(d))
if b!=0{goto g
}
goto f
h:g= *_i32(a,uint32(b))
h=g+8
v=int32(*_u8(a,uint32(g)+17))
if v==0{c=h
goto b
}
e=h
goto i
}
func Fn8421(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,i,b,j,e,k,l,n,o,p,q,r,d,s int32
var f,t int32
_=q
g=m.G0
c=g-16
m.G0=c
h= *_i32(a,uint32(l0)+28)
if h!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(b-56))
if j== -1{goto d
}
l=int32(*_u8(a,uint32(b-47)))
if l&1==0{goto e
}
d= *_i32(a,uint32(b-16))
s= *_i32(a,uint32(b-12))
f= *_i32(a,uint32(b-8))
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=s
*_i32(a,uint32(l1))=d
if f&65280==0{goto a
}
t= *_i32(a,uint32(d))
*_i32(a,uint32(d))=t+1
a:m.G0=c+16
return
c:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
d:e=0
Fn13876(m,e,9057933,e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
e:n= *_i32(a,uint32(b)+16)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(c))=o
p= *(*int32)(unsafe.Add(a,_consts[104]))
q=Fn11991(m,p,0,9516328,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
goto a
}
func Fn8451(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,f,d,g,h,i,j,k,l,n,o int32
var c,p int64
e=m.G0
a=e-112
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+32
c=0
*(*int64)(unsafe.Add(b,uint32(a)+48))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
d=a+36
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
g= *(*int32)(unsafe.Add(b,_consts[65]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+56
*(*int32)(unsafe.Add(b,uint32(a)))=a+108
h=Fn11538(m,f,9600789,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto c
}
k= *(*int32)(unsafe.Add(b,uint32(a)+108))
l=Fn8446(m,k,6426,a+24)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn11603(m,d)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
if l== -1{goto b
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=4
p= *(*int64)(unsafe.Add(b,uint32(a)+24))
*(*int64)(unsafe.Add(b,uint32(l1)))=p
b:m.G0=a+112
return
a:return
c:Fn11603(m,d)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn8722(m*base.Module,l0 int32)int32{a:=m.M
var i,c,e,f,j,g,k,l,d,n,o,p,q,r,b,s int32
var h,t,u,v int32
var w,x,y int64
i=m.G0
c=i-16
m.G0=c
e= *(*int32)(unsafe.Add(a,_consts[105]))
if e==0{goto c
}
d=e
d:n=int32(*_u8(a,uint32(d)+4))
if n&128!=0{goto e
}
q=Fn11437(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
f:s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=s
w= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=w
x= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=x
y= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=y
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
h=Fn13301(m,d,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{goto b
}
u=int32(*_u8(a,uint32(d)+4))
if u&128!=0{goto g
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=c+16
return base.B2i32(h!=0)
c:f=Fn11440(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[105]))=f
g=0
Fn13253(m,f,g,6649,g)
a=m.M
k=m.ExcPending
if k==0{l= *(*int32)(unsafe.Add(a,_consts[105]))
d=l
goto d
}
a:return 0
e:o=Fn11413(m,28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto f
g:Fn38023(m,b)
a=m.M
goto b
}
func Fn8824(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,d,r,e,f,s,t,b,u,v,w,x,g,h,i int32
var j,k,l,n,y,o,z,A,B,C,p int32
c=1
q= *_i32(a,uint32(l0)+28)
if q!=c{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[97]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=f
l=h
n=1
j:Fn11503(m,l,n,0,j,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:o= *_i32(a,uint32(b)+20)
Fn11185(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn11225(m,o,0,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11188(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if A== -1{goto k
}
p=3
l: *_i32(a,uint32(l1)+8)=p
return
c:d=1
Fn11502(m,d,d)
a=m.M
r=m.ExcPending
if r==0{e=0
j=e
k=0
l=c
n=e
goto j
}
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[100]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[101]))
w= *_i32(a,uint32(b)+16)
if v==w{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
f:h=1
goto g
h:i=0
goto i
k:p=2
goto l
}
func Fn9000(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,e,d,h,c,i,j,k,l,n,f,o,p int32
g=m.G0
b=g-32
m.G0=b
e= *_i32(a,uint32(l0)+24)
if e==0{goto a
}
d=Fn13251(m,e,8940735,27)
a=m.M
if d==0{goto a
}
h=int32(*_u8(a,uint32(d)+8))
if h!=6{goto a
}
c= *_i32(a,uint32(d))
i=int32(*_u8(a,uint32(c)+4))
if i&64==0{goto d
}
e: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=c+20
Fn13876(m,0,8718192,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l=int32(*_u8(a,uint32(c)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(c))
f=n-1
*_i32(a,uint32(c))=f
if f!=0{goto c
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c:m.G0=b+32
return
a: *_i32(a,uint32(b)+4)=8707918
*_i32(a,uint32(b))=l1
Fn13876(m,0,8718192,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
d:j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
goto e
b:return
}
func Fn9193(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,g,h,o,c,b,i,d,j,k,l,f,n int32
e= *_i32(a,uint32(l0)+20)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+20)=h
o= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=o+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&63
b=64-c
if uint32(b)<=uint32(l2){i=l0+28
if b!=0{base.MemoryCopy(m,i+c,l1,b)
}else{}
Fn9191(m,l0,i)
a=m.M
if uint32(c^127)<uint32(l2){d=b
for{Fn9191(m,l0,l1+d)
a=m.M
j=d- -64
if uint32(d+127)<uint32(l2){d=j
continue
}
break
break
}
k=j
}else{k=b
}
l=0
f=k
}else{l=c
f=0
}
n=l2-f
if n!=0{base.MemoryCopy(m,l0+l+28,l1+f,n)
}else{}
return
}
func Fn9287(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,F,n,G,c,H,I,o,p,J,d,e,K,L,q,r int32
var N,s,t,u,v,w,x,O,f,g,P,y,h,i,j,z int32
var A,B,k,C,l,D,E int32
b=0
F= *_i32(a,uint32(l0)+28)
if F!=2{goto d
}
c=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto e
}
o=1
p=Fn11520(m,c,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p==0{s=c
t=o
goto f
}
d=p
g:e=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==6{goto h
}
q=2
r=Fn11520(m,e,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if r!=0{f=r
goto b
}
s=e
t=q
f:u=s
v=4
w=t
x=9
i:Fn11503(m,x,w,0,v,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
b:g= *_i32(a,uint32(f)+16)
P= *_i32(a,uint32(d)+16)
if uint32(g)<=uint32(P){goto j
}
E=2
k: *_i32(a,uint32(l1)+8)=E
return
d:n=2
Fn11502(m,n,n)
a=m.M
G=m.ExcPending
if G==0{u=b
v=b
w=b
x=1
goto i
}
a:return
e:I= *_i32(a,uint32(c))
d=I
goto g
h:L= *_i32(a,uint32(e))
f=L
goto b
j:y=20
h=0
if g==h{l=h
goto c
}
i=d+y
j=f+y
z=g
l:A=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(j)))
if A==B{goto m
}
l=A-B
c:if l!=0{goto n
}
D=3
o:E=D
goto k
m:k=1
C=z-k
if C!=0{i=i+k
j=j+k
z=C
goto l
}
l=h
goto c
n:D=2
goto o
}
func Fn9407(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,c,a,h,i,q,d,e,l,n,r,f,j,o,p,k int32
var s int32
if l1!=0{goto c
}
k=l0
d:s=0
*(*uint8)(unsafe.Add(b,uint32(k)))=uint8(s)
return k-l0
c:g=l1
c=l0
a=l0
e:h=g-1
i=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if i==43{goto f
}
if uint32(h)<2{goto a
}
if i!=37{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<6)==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if base.B2i32(uint32(e-48)<10)|base.B2i32(uint32(e|32-97)<6)==0{goto a
}
l=6
n=9
r=int32(uint32(e)>>(uint(l)%32))*n+(e&15|(int32(uint32(d)>>(uint(l)%32))*n+d)<<4)
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(r)
f=g-3
j=a+2
b:o=1
p=c+o
if f!=0{g=f
c=p
a=j+o
goto e
}
k=p
goto d
f:q=32
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(q)
f=h
j=a
goto b
a: *(*uint8)(unsafe.Add(b,uint32(c)))=uint8(i)
f=h
j=a
goto b
}
func Fn9616(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,b,f,q,g,r,c,h,i,s,t,j,k,d,u int32
var l,v int32
var w,n,o int64
e=0
p=m.G0
b=p-32
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto d
}
c=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==4{goto e
}
i=1
if h==i{goto f
}
s=Fn11526(m,c,b+24,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto g
}
j=c
k=9
d=i
h:Fn11503(m,k,d,0,d,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i:m.G0=b+32
return
b: *_i32(a,uint32(b)+16)=l
Fn9675(m,l0,l1,4,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
c: *_i64(a,uint32(b)+8)=o
l=4
goto b
e:n= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=n
o=n
goto c
g:w= *_i64(a,uint32(b)+24)
o=w
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{j=e
k=f
d=e
goto h
}
a:return
f: *_i64(a,uint32(b)+24)=0
l=1
goto b
}
func Fn9653(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,b,p,f,g,c,q,h,r,d,i,j,k,e,l int32
var s,t int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(p)+24)
if f!=0{goto b
}
d=b
c:i=6
*_i32(a,uint32(d)+40)=i
j= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(d)+32)=j
k= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(k)+112)=j
*_i32(a,uint32(k)+120)=i
e= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+4)=s
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1))=e
if l&65280!=0{goto d
}
e:return
a:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
f:return
b:g=b+32
c=g
g:Fn13599(m,b,c)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
*_i32(a,uint32(c+8))=1
h=c+16
if h!=g+f<<4{c=h
goto g
}
r= *_i32(a,uint32(l0)+16)
d=r
goto c
d:t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
goto e
}
func Fn9659(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,q,f,r,b,s,t,g,h,u,i,j,k,l,v int32
var n,o,w,x,c,y,p,z int32
d=0
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto d
}
b=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto e
}
g=1
h=Fn11520(m,b,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{n=h
goto b
}
i=9
j=b
k=g
l=4
f:Fn11503(m,i,k,0,l,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:return
b:o= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(o)+16)
Fn11636(m,w,o,8827907,4,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=c
if p&65280==0{goto c
}
z= *_i32(a,uint32(c))
*_i32(a,uint32(c))=z+1
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{i=e
j=d
k=d
l=0
goto f
}
a:return
e:t= *_i32(a,uint32(b))
n=t
goto b
}
func Fn9680(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,h,i,d,e,j,k,l,b,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,f int32
_,_,_,_=o,r,u,z
g=int32(*_u8(a,uint32(l1)+8))
if g==1{goto c
}
d= *_i32(a,uint32(l1))
e=d+20
j= *_i32(a,uint32(d)+16)
k=Fn9794(m,l0,e,e+j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
d:switch b{case 0:f=b
goto e
case 1:goto f
default:case 14:goto g
case 15:goto h
}
w= *(*int32)(unsafe.Add(a,_consts[107]))
if w!=0{goto i
}
y= *(*int32)(unsafe.Add(a,_consts[108]))
z=Fn11970(m,y,8455381,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:f= -1
e:return f
f:t= *(*int32)(unsafe.Add(a,_consts[106]))
u=Fn11970(m,t,9057110,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:q= *(*int32)(unsafe.Add(a,_consts[106]))
r=Fn11970(m,q,8701571,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:n= *(*int32)(unsafe.Add(a,_consts[106]))
o=Fn11970(m,n,8468522,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
c:c=0
h=Fn9794(m,l0,c,c)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
a:return 0
i:Fn11491(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn9783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if uint32(l2)<=uint32(l1){goto b
}
d=int32(*_u8(a,uint32(l1)))
switch d-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto c
default:case 4:goto d
}
g= *_i32(a,uint32(l0))
Fn9780(m,g,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l1
return 0
b:b= *_i32(a,uint32(l0))
Fn9780(m,b,l3)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
}
a:return 0
c:return l1+1
d:e=Fn9773(m,l0,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return e
}
func Fn9785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if uint32(l2)<=uint32(l1){goto b
}
d=int32(*_u8(a,uint32(l1)))
switch d-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto c
default:case 4:goto d
}
g= *_i32(a,uint32(l0))
Fn9780(m,g,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l1
return 0
b:b= *_i32(a,uint32(l0))
Fn9780(m,b,l3)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
}
a:return 0
c:return l1+1
d:e=Fn9773(m,l0,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return e
}
func Fn10326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,d,e,j,k,l,c,n int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-384
m.G0=b
i=28085460
base.MemoryCopy(m,i,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[109]))=7929
d=8
*(*int32)(unsafe.Add(a,_consts[110]))=d
e=0
*(*int32)(unsafe.Add(a,_consts[111]))=e
base.MemoryFill(m,b+d,e,int32(376))
j= *(*int32)(unsafe.Add(a,_consts[112]))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,8658477,9,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+368)=23647520
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=k
c=Fn11597(m,b+8,0,536870912)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[113]))=c
*_i32(a,uint32(c)+292)=7930
*_i32(a,uint32(c)+280)=28085460
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn10404(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,e,c,f,n,g,o,d,p,q int32
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,9602941,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!= -1{goto d
}
e:m.G0=b+16
return
b:return
d:l= *_i32(a,uint32(l0)+16)
e=l-8
c= *_i32(a,uint32(e))
if c==0{goto a
}
f= *_i32(a,uint32(c)+4)
if f&64!=0{goto a
}
n= *_i32(a,uint32(c))
g=n-1
*_i32(a,uint32(c))=g
if g!=0{goto a
}
if f&128!=0{goto f
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:d= *_i32(a,uint32(b)+12)
if d==0{goto c
}
p=int32(*_u8(a,uint32(d)+4))
if p&64!=0{goto c
}
q= *_i32(a,uint32(d))
*_i32(a,uint32(d))=q+1
c: *_i32(a,uint32(e))=d
*_i32(a,uint32(l1)+8)=3
goto e
f:Fn38023(m,c)
a=m.M
goto a
}
func Fn10531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,n,o,p,q,b,r,c,f,g,h,i,j,k,l int32
var s,t int64
d=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if d!=0{goto b
}
e=l0
c:if l1!=0{goto d
}
p=Fn11462(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
b=p
f:if d==0{goto a
}
*_i32(a,uint32(b))=l0
r=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if r!=1{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[116]))
if c==0{goto a
}
if l1!=0{goto g
}
f=66
h:if l1!=0{goto i
}
g=65
j:h= *_i32(a,uint32(c))
if g!=h{goto k
}
l:if h==f{goto a
}
j=c+f<<3
t= *_i64(a,uint32(j)+8)
*_i64(a,uint32(j)+8)=t+base.I64_extend_i32_u(l0)
a:if d!=0{goto m
}
k=0
n:if b!=0{goto o
}
l=0
p:return b+l
b:e=l0+8
goto c
d:n=Fn11413(m,e)
a=m.M
o=m.ExcPending
if o==0{b=n
goto f
}
e:return 0
g:f=74
goto h
i:g=73
goto j
k:i=c+g<<3
s= *_i64(a,uint32(i)+8)
*_i64(a,uint32(i)+8)=s+1
goto l
m:k=8
goto n
o:l=k
goto p
}
func Fn10533(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,n,o,p,q,b,r,c,f,g,h,i,j,k,l int32
var s,t int64
d=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if d!=0{goto b
}
e=l1
c:if l2!=0{goto d
}
p=Fn11470(m,l0,e)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
b=p
f:if d==0{goto a
}
*_i32(a,uint32(b))=l1
r=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if r!=1{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[116]))
if c==0{goto a
}
if l2!=0{goto g
}
f=68
h:if l2!=0{goto i
}
g=67
j:h= *_i32(a,uint32(c))
if g!=h{goto k
}
l:if h==f{goto a
}
j=c+f<<3
t= *_i64(a,uint32(j)+8)
*_i64(a,uint32(j)+8)=t+base.I64_extend_i32_u(l1)
a:if d!=0{goto m
}
k=0
n:if b!=0{goto o
}
l=0
p:return b+l
b:e=l1+8
goto c
d:n=Fn11492(m,l0,e)
a=m.M
o=m.ExcPending
if o==0{b=n
goto f
}
e:return 0
g:f=76
goto h
i:g=75
goto j
k:i=c+g<<3
s= *_i64(a,uint32(i)+8)
*_i64(a,uint32(i)+8)=s+1
goto l
m:k=8
goto n
o:l=k
goto p
}
func Fn10537(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,h,o,d,i,j,p,e,q,b,f,g,k,l,n int32
var r,s int64
c=0
h=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if l0==c{e=c
goto b
}
if h&1!=0{goto c
}
d=c
i=0
d:j=i+l0
if l1!=0{goto e
}
Fn11415(m,j)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
e=d
b:if h&1==0{goto a
}
q=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if q!=1{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[116]))
if b==0{goto a
}
if l1!=0{goto g
}
f=72
h:if l1!=0{goto i
}
g=71
j:k= *_i32(a,uint32(b))
if g!=k{goto k
}
l:if k==f{goto a
}
n=b+f<<3
s= *_i64(a,uint32(n)+8)
*_i64(a,uint32(n)+8)=s+base.I64_extend_i32_u(e)
a:return
c:o= *_i32(a,uint32(l0-4))
d=o
i= -8
goto d
e:Fn38023(m,j)
a=m.M
e=d
goto b
f:return
g:f=80
goto h
i:g=79
goto j
k:l=b+g<<3
r= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l)+8)=r+1
goto l
}
func Fn10806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,o,d,e,p,f,q,r,s int32
var t,u,v,w,x,c int32
var y,z,A int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+68)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,l0,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+92)
y= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=y
d=1
e=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+24,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{c=d
goto b
}
z= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=z
f=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b+16,l2,l3,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{c=d
goto b
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+84)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{c=d
goto b
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+100)
A= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=A
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,l0,b+8,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
b:m.G0=b+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn10871(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,d,k,v,b,w,x,y,z,l,A,n,e,f,g int32
var B,o,h,p,C,D,q,E,r,i,s,t,u,F int32
_,_=x,C
j= *_i32(a,uint32(l0))
c= *_i32(a,uint32(j)+4)
if c!=0{goto a
}
b:return 0
a:d= *_i32(a,uint32(l1))
if d==0{goto c
}
v= *_i32(a,uint32(d)+16)
b=v+1
w= *_i32(a,uint32(l1)+4)
if uint32(w)<=uint32(b){goto d
}
l=d
e:A=44
*_u8(a,uint32(b+l+19))=uint8(A)
n= *_i32(a,uint32(l1))
*_i32(a,uint32(n)+16)=b
e= *_i32(a,uint32(j)+4)
f=Fn37997(m,e)
a=m.M
g=b+f
B= *_i32(a,uint32(l1)+4)
if uint32(g)<uint32(B){r=b
i=f
s=g
t=e
u=n
goto f
}
o=f
h=g
p=e
g:C=Fn13743(m,l1,h,0)
a=m.M
D=m.ExcPending
if D!=0{goto h
}
q= *_i32(a,uint32(l1))
E= *_i32(a,uint32(q)+16)
r=E
i=o
s=h
t=p
u=q
f:if i!=0{goto i
}
j:F= *_i32(a,uint32(l1))
*_i32(a,uint32(F)+16)=s
goto b
c:k=Fn37997(m,c)
a=m.M
o=k
h=k
p=c
goto g
d:x=Fn13743(m,l1,b,0)
a=m.M
y=m.ExcPending
if y==0{z= *_i32(a,uint32(l1))
l=z
goto e
}
h:return 0
i:base.MemoryCopy(m,r+u+20,t,i)
goto j
}
func Fn10933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,d,e,n,c int32
f=m.G0
b=f-16
m.G0=b
if l1==0{goto a
}
g= *_i32(a,uint32(l1)+16)
switch g{case 0:goto a
default:case 2:goto d
case 4:goto e
case 5:goto f
}
b:d= -1
if l5==8{c=d
goto c
}
*_i32(a,uint32(b))=l1+20
if l5==16{goto g
}
e=1
h:Fn10898(m,0,e,9583843,b)
a=m.M
n=m.ExcPending
if n!=0{goto i
}
c=d
c:m.G0=b+16
return c
a: *_i32(a,uint32(l2+l3))=l1
c=0
goto c
e:l= *_i32(a,uint32(l1)+20)
if l!=1718383203{goto b
}
goto a
d:j=int32(*_u16(a,uint32(l1)+20))
if j==26220{goto a
}
k=int32(*_u16(a,uint32(l1)+20))
if k==29551{goto a
}
goto b
f:h= *_i32(a,uint32(l1)+20)
i=int32(*_u8(a,uint32(l1+24)))
if h^1702390125|(i^100)!=0{goto b
}
goto a
g:e=2
goto h
i:return 0
}
func Fn11246(m*base.Module,l0 int32){a:=m.M
var i,f,j,c,d,k,l,n,o,p,b,q,g,r,s,t int32
var u,e,h,v,w,x int32
_=w
i= *_i32(a,uint32(l0)+8)
f=8785150
j=Fn37997(m,f)
a=m.M
c=Fn13251(m,i,f,j)
a=m.M
if c!=0{goto d
}
e:return
d:d= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(d))
if uint32(k)<2{goto a
}
l=Fn13279(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+16)=775
*_i32(a,uint32(l0)+8)=l
o=int32(*_u8(a,uint32(d)+4))
if o&64!=0{goto a
}
p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p-1
a:b= *_i32(a,uint32(c))
q= *_i32(a,uint32(b))
if uint32(q)<2{goto f
}
g=Fn13279(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=g
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{e=g
goto c
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t-1
u= *_i32(a,uint32(c))
e=u
c:h=8935680
v=Fn37997(m,h)
a=m.M
w=Fn13311(m,e,h,v)
a=m.M
x=m.ExcPending
if x==0{goto e
}
b:return
f:e=b
goto c
}
func Fn11370(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,c,h,d,i,j,e,b,n,f,o,p,k,q,r,s int32
var t,l,u int32
g= *_i32(a,uint32(l0)+8)
if g!=0{goto c
}
c= *_i32(a,uint32(l0))
h= *_i32(a,uint32(c)+4)
d= *_i32(a,uint32(c))
if 56<=uint32(h-d){goto d
}
i=72
j=h-c
if uint32(j)<=uint32(i){goto e
}
e=j
f:b=Fn11462(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+4)=b+e
*_i32(a,uint32(b))=b+72
f=b+16
g: *_i32(a,uint32(l0)+8)=f
Fn13253(m,f,16,8632,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+8)
k=p
h:q= *_i32(a,uint32(l1))
r=Fn13284(m,k,q,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t=int32(*_u8(a,uint32(l2)+9))
if t==0{goto b
}
l= *_i32(a,uint32(l2))
u= *_i32(a,uint32(l))
*_i32(a,uint32(l))=u+1
b:return
c:k=g
goto h
d: *_i32(a,uint32(c))=d+56
f=d
goto g
e:e=i
goto f
a:return
}
func Fn11502(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,d,c,n,o,f,g,e,h,p,i,q,j,r int32
_=o
k=m.G0
b=k-32
m.G0=b
l= *(*int32)(unsafe.Add(a,_consts[80]))
d= *_i32(a,uint32(l)+28)
c=Fn12010(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b+16))=d
*_i32(a,uint32(b))=c
o=base.B2i32(uint32(d)<uint32(l0))
if uint32(d)<uint32(l0){goto c
}
f=8454802
d:if l0==l1{goto e
}
g=f
f: *_i32(a,uint32(b)+4)=g
if uint32(d)<uint32(l0){goto g
}
e=l1
h: *_i32(a,uint32(b)+8)=e
if e==1{goto i
}
h=8635180
j: *_i32(a,uint32(b)+12)=h
Fn13879(m,8758899,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
i= *_i32(a,uint32(c)+4)
if i&64!=0{goto b
}
q= *_i32(a,uint32(c))
j=q-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
if i&128!=0{goto k
}
Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+32
return
a:return
c:f=8465638
goto d
e:g=8406670
goto f
g:e=l0
goto h
i:h=9844351
goto j
k:Fn38023(m,c)
a=m.M
goto b
}
func Fn11631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,g,h,i,j,b,k,c,d,l,n,o,p,q,r,e int32
var s,t int32
_,_=i,o
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
i=28089396
j= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=l0
b=Fn11462(m,(l3+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=b+20
if l3!=0{goto d
}
e:d=0
*_u8(a,uint32(l3+c))=uint8(d)
l= *_i32(a,uint32(l1)+20)
n= *_i32(a,uint32(l)+24)
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,l4,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(b))
e=r-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[117]))=j
t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:base.MemoryCopy(m,c,l2,l3)
goto e
}
func Fn11690(m*base.Module,l0 int32)int32{a:=m.M
var c,f,U,V,j,W,X,g,d,v,w,x,k,y,Y,Z int32
var aa,e,l,z,ab,A,ac,ad,ae,h,B,C,af,D,ag,E int32
var i,ah,ai,aj,ak,F,al,G,H,n,o,I,am,J,an,K int32
var p,L,q,N,ao,O,P,r,s,Q,ap,R,aq,S,t,T int32
var u,b int32
c=0
f= *_i32(a,uint32(l0)+8)
U=int32(*_u16(a,uint32(f)))
if U!=515{b=c
goto a
}
V=int32(*_u8(a,uint32(f)+2))
if V&1!=0{b=c
goto a
}
j= *_i32(a,uint32(f)+8)
W=int32(*_u16(a,uint32(j)))
if W!=64{b=c
goto a
}
X=int32(*_u8(a,uint32(j)+16))
if X!=6{b=c
goto a
}
g= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(j)+8)
v= *_i32(a,uint32(d)+16)
w= *(*int32)(unsafe.Add(a,_consts[118]))
x= *_i32(a,uint32(w)+260)
k= *_i32(a,uint32(x)+16)
if v==k{goto f
}
e=v
l=w
g:z= *_i32(a,uint32(l)+264)
ab= *_i32(a,uint32(z)+16)
if ab==e{goto h
}
h=e
B=l
i:C= *_i32(a,uint32(B)+84)
af= *_i32(a,uint32(C)+16)
if af!=h{goto j
}
D=20
ag=Fn13678(m,d+D,h,C+D,h)
a=m.M
if ag!=0{goto k
}
E=3
l:i=E
b:if i!=2{b=c
goto a
}
ah= *_i32(a,uint32(f)+12)
ai=int32(*_u16(a,uint32(ah)))
if ai!=64{b=c
goto a
}
aj=int32(*_u16(a,uint32(g)))
if aj!=64{b=c
goto a
}
ak=int32(*_u8(a,uint32(g)+16))
if ak!=6{b=c
goto a
}
F= *_i32(a,uint32(g)+8)
al= *_i32(a,uint32(F)+16)
if al!=3{b=c
goto a
}
G=F+20
H=8515688
if G==H{goto m
}
n=G
o=H
I=3
n:am=int32(*_u8(a,uint32(n)))
J=int32(*_u8(a,uint32(am)+uint32(_consts[119])))
an=int32(*_u8(a,uint32(o)))
K=int32(*_u8(a,uint32(an)+uint32(_consts[119])))
if J==K{goto o
}
q=J-K
c:if q==0{goto p
}
N= *_i32(a,uint32(g)+8)
ao= *_i32(a,uint32(N)+16)
if ao!=3{b=c
goto a
}
O=N+20
P=8510381
if O==P{goto q
}
r=O
s=P
Q=3
r:ap=int32(*_u8(a,uint32(r)))
R=int32(*_u8(a,uint32(ap)+uint32(_consts[119])))
aq=int32(*_u8(a,uint32(s)))
S=int32(*_u8(a,uint32(aq)+uint32(_consts[119])))
if R==S{goto s
}
u=R-S
d:b=base.B2i32(u==0)
a:return b
f:y=20
Y=Fn13678(m,d+y,k,x+y,k)
a=m.M
if Y!=0{Z= *(*int32)(unsafe.Add(a,_consts[118]))
aa= *_i32(a,uint32(d)+16)
e=aa
l=Z
goto g
}
i=1
goto b
h:A=20
ac=Fn13678(m,d+A,e,z+A,e)
a=m.M
if ac!=0{ad= *(*int32)(unsafe.Add(a,_consts[118]))
ae= *_i32(a,uint32(d)+16)
h=ae
B=ad
goto i
}
i=2
goto b
j:i=0
goto b
k:E=0
goto l
m:q=0
goto c
t:q=0
goto c
o:p=1
L=I-p
if L!=0{n=n+p
o=o+p
I=L
goto n
}
goto t
p:return 1
q:u=0
goto d
e:u=0
goto d
s:t=1
T=Q-t
if T!=0{r=r+t
s=s+t
Q=T
goto r
}
goto e
goto e
}
func Fn11755(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,c,j,d,k,l,n,f,o,g,p,q,r,h,s int32
var e,t int32
i=m.G0
b=i-16
m.G0=b
c= *_i32(a,uint32(l2))
j=int32(*_u8(a,uint32(l2)+8))
if j!=6{goto d
}
Fn11754(m,l0,l1,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l2!=b{goto e
}
e=l2
b:Fn13803(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e:m.G0=b+16
return
c:Fn11754(m,l0,l1,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=b
goto b
d: *_i32(a,uint32(b))=c
d= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=d
k= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=k
if d&65280!=0{goto f
}
f=d
g:if f&255==6{goto h
}
g=Fn11532(m,b,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g!=0{h=g
goto c
}
Fn11508(m,2,4,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=b
goto b
f:l= *_i32(a,uint32(c))
*_i32(a,uint32(c))=l+1
n=int32(*_u8(a,uint32(b)+8))
f=n
goto g
h:o= *_i32(a,uint32(b))
h=o
goto c
a:return
}
func Fn11844(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,g,h,o,e,i,p,j,q,c,r,k,s,l int32
var n,t,u int32
f=0
if l1==f{goto a
}
b=l0+l1
d=f
b:g=d+(b-1)
if uint32(g)<uint32(l0){goto c
}
h=d-1
o=int32(*_u8(a,uint32(g)))
if o==47{d=h
goto b
}
e=h
d:i=e+(b-1)
if uint32(i)<uint32(l0){goto e
}
j=e-1
q=int32(*_u8(a,uint32(i)))
if q!=47{e=j
goto d
}
c=j
f:r=int32(*_u8(a,uint32(c+b)))
if r!=47{goto g
}
k=c-1
if uint32(l0)<=uint32(b+k){c=k
goto f
}
s=47
*_u16(a,uint32(l0))=uint16(s)
return 1
a:return 0
c:u=47
*_u16(a,uint32(l0))=uint16(u)
return 1
e:p=46
*_u16(a,uint32(l0))=uint16(p)
return 1
g:l=l1+c
n=1
t=0
*_u8(a,uint32(l+l0+n))=uint8(t)
return l+n
}
func Fn11852(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,G,b,H,I,e,J,K,L,N,c,f,g,O,i,t int32
var j,k,u,v,P,l,w,x,n,y,o,p,z,A,Q,q int32
var B,d,C,R,r,S,T,U,V,D,W,h,s,X,E,Y int32
_=T
F=l2
G=m.G0
b=G-32
m.G0=b
*_u8(a,uint32(b)+31)=uint8(F)
Fn11853(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11854(m,l1,b+31)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e= *_i32(a,uint32(l1))
J=int32(*_u16(a,uint32(e)))
if J!=64{goto d
}
h=e
e:s= *_i32(a,uint32(h)+8)
X= *_i32(a,uint32(h)+12)
E= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l0)+8)=E
*_i32(a,uint32(l0)+4)=X
*_i32(a,uint32(l0))=s
if E&65280!=0{goto f
}
g:m.G0=b+32
return
a:return
d:K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
m.G0=N-32
c=e
f=0
i:g=int32(*_u16(a,uint32(c)))
if g!=3{goto j
}
O= *_i32(a,uint32(c)+16)
c=O
f=f+24
goto i
k:r=Fn11462(m,C+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11669(m,e,r+8)
a=m.M
*_i64(a,uint32(r))=115964116993
*_i32(a,uint32(b)+16)=267
*_i32(a,uint32(b)+8)=r
U= *_i32(a,uint32(l1))
Fn11670(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
D=Fn11648(m,b+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1))=D
h=D
goto e
h:base.Wasm_trap_unreachable()
for{}
c:R=m.G0
m.G0=R+32
goto k
b:C=d+f
goto c
l:d=12
goto b
m:C=f+24
goto c
n:if g&128!=0{goto o
}
x=8
n=int32(uint32(g)>>(uint(x)%32))
y=n<<2+x
if n==0{d=y
goto b
}
o=c+8
p=y
z=n
p:A= *_i32(a,uint32(o))
if A!=0{goto q
}
q=p
r:B=z-1
if B!=0{o=o+4
p=q
z=B
goto p
}
d=q
goto b
j:switch g+ -64{case 0,1:goto m
case 2:goto l
default:}
goto n
o:i= *_i32(a,uint32(c)+8)
t=i<<2+12
if i==0{d=t
goto b
}
j=c+12
k=t
u=i
s:v= *_i32(a,uint32(j))
if v!=0{goto t
}
l=k
u:w=u-1
if w!=0{j=j+4
k=l
u=w
goto s
}
d=l
goto b
t:P=Fn11668(m,v)
a=m.M
l=P+k
goto u
q:Q=Fn11668(m,A)
a=m.M
q=Q+p
goto r
f:Y= *_i32(a,uint32(s))
*_i32(a,uint32(s))=Y+1
goto g
}
func Fn12006(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,o,p,q,g,r,h,i,j,k,d,l,s int32
var n int32
b= *(*int32)(unsafe.Add(a,_consts[80]))
if b==0{goto b
}
c= *_i32(a,uint32(b)+12)
e=int32(*_u8(a,uint32(c)))
if e!=1{goto c
}
k=c
d:d= *_i32(a,uint32(k)+12)
if l0!=0{goto e
}
f:if d==0{goto g
}
s= *_i32(a,uint32(d)+4)
return s+20
a:n=9844351
*_i32(a,uint32(l0))=n
return n
b:if l0!=0{goto a
}
return 9844351
h:if l0!=0{goto a
}
return 9844351
c:f= *_i32(a,uint32(b))
o=int32(*_u8(a,uint32(f)+24))
if o&252==204{goto i
}
h=c
i=e
j:j=1
if uint32(j)<uint32((i-j)&255){goto h
}
k=h
goto d
i:p= *(*int32)(unsafe.Add(a,_consts[120]))
q= *_i32(a,uint32(f)+16)
g= *_i32(a,uint32(p+q<<2))
r=int32(*_u8(a,uint32(g)))
h=g
i=r
goto j
e:if d!=0{goto k
}
l=9844351
l: *_i32(a,uint32(l0))=l
goto f
k:l=9362338
goto l
g:return 9844351
}
func Fn12010(m*base.Module)int32{a:=m.M
var f,e,j,g,k,l,n,o,d,b,h,p,q,r,s,t int32
var c,u,v,i int32
f= *(*int32)(unsafe.Add(a,_consts[80]))
e= *_i32(a,uint32(f)+12)
j=int32(*_u8(a,uint32(e)))
if j==1{d=e
goto a
}
g= *_i32(a,uint32(f))
k=int32(*_u8(a,uint32(g)+24))
if k&252!=204{d=e
goto a
}
l= *(*int32)(unsafe.Add(a,_consts[120]))
n= *_i32(a,uint32(g)+16)
o= *_i32(a,uint32(l+n<<2))
d=o
a:b= *_i32(a,uint32(d)+8)
h= *_i32(a,uint32(d)+12)
if h!=0{goto d
}
if b==0{goto b
}
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{i=b
goto c
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t+1
return b
c:return i
b:c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
v=0
*_u8(a,uint32(c)+24)=uint8(v)
*_i64(a,uint32(c)+16)=7955997337506021380
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c
goto c
d:if b==0{goto b
}
p= *_i32(a,uint32(h)+4)
q=Fn11828(m,p,b)
a=m.M
r=m.ExcPending
if r==0{return q
}
e:return 0
}
func Fn12074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,i,j,k,l,n,d,o,p,q,r,b,e,s int32
var f,t int32
c=0
g=int32(*_u8(a,uint32(l0)+4))
if g&64==c{goto e
}
f:i=int32(*_u8(a,uint32(l1)+4))
if i&64==0{goto g
}
h:Fn12075(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(l0)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(l0))
d=n-1
*_i32(a,uint32(l0))=d
switch d{case 0:goto i
case 1:goto c
default:b=c
}
b:e= *_i32(a,uint32(l1)+4)
if e&64!=0{goto d
}
s= *_i32(a,uint32(l1))
f=s-1
*_i32(a,uint32(l1))=f
if f!=0{goto d
}
if e&128!=0{goto j
}
Fn11415(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d:return b
e:h= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=h+1
goto f
g:j= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=j+1
goto h
a:return 0
c:p= *(*int32)(unsafe.Add(a,_consts[97]))
if p!=0{b=c
goto b
}
q=Fn13285(m,l0,l1,28089048)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
goto b
i:Fn13315(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=c
goto b
j:Fn38023(m,l1)
a=m.M
return b
}
func Fn12102(m*base.Module,l0 int32){a:=m.M
var i,d,c,j,f,k,l,g,b,p,n,q,h,e,o,r int32
i= *_i32(a,uint32(l0)+56)
d=(i+7)& -8
c= *(*int32)(unsafe.Add(a,_consts[121]))
j= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c))
if uint32(d)<=uint32(j-f){goto a
}
k=d+16
l=j-c
if uint32(l)<uint32(k){goto b
}
g=l
c:b=Fn11462(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
*_i32(a,uint32(b)+8)=c
*(*int32)(unsafe.Add(a,_consts[121]))=b
*_i32(a,uint32(b)+4)=b+g
n=b+16
*_i32(a,uint32(b))=n+d
q= *_i32(a,uint32(l0)+56)
h=q
e=n
e:if h!=0{goto f
}
g:o= *_i32(a,uint32(l0)+36)
if o&1!=0{goto h
}
*_i32(a,uint32(l0)+36)=e
return
a: *_i32(a,uint32(c))=f+d
h=i
e=f
goto e
b:g=k
goto c
d:return
f:base.MemoryFill(m,e,int32(0),h)
goto g
h:r= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(r+o))=e
return
}
func Fn12449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,k,l,d,n,o,p,f,b,q,g,e,r,h,s int32
var i int32
j= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(j))
k= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l))
n= *_i32(a,uint32(d)+4)
o= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(d)+16)
f=o+p
b=Fn11462(m,(f+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{return 0
}
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=1
g=b+20
e= *_i32(a,uint32(d)+16)
if e!=0{base.MemoryCopy(m,g,d+20,e)
}else{}
r= *_i32(a,uint32(c)+16)
h=r+1
if h!=0{base.MemoryCopy(m,g+e,c+20,h)
}else{}
*_i32(a,uint32(b)+4)=k&n&512|22
s= *_i32(a,uint32(l1)+12)
i=l0+s
*_i32(a,uint32(i))=b
*_i32(a,uint32(i)+8)=262
return l1+28
}
func Fn12496(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,d,k,l,c,n,o,e,f int32
var p int64
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
switch j{case 0:goto a
default:case 10:goto b
}
c:c=Fn11437(m)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
p= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=p
e=c
e:f=g+h
*_i32(a,uint32(f)+8)=778
*_i32(a,uint32(f))=e
return l1+28
a: *_i32(a,uint32(b)+8)=1
goto c
b:d= *_i32(a,uint32(b))
k= *_i32(a,uint32(d))
*_i32(a,uint32(d))=k+1
l= *_i32(a,uint32(b))
e=l
goto e
d:return 0
}
func Fn12673(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12575(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12597(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12575(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12674(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12577(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12599(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12577(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12676(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12578(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12601(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12578(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12687(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12585(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12606(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12585(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12688(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12586(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12607(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12586(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12689(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,b,n,c,f,o,p,q,r,d,e,s int32
var g,t,u,v int32
var w int64
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+24)
if i<0{goto c
}
l= *_i32(a,uint32(l1)+4)
b=l0+l
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto b
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f==1{goto d
}
*_i32(a,uint32(c))=f-1
d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
g= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if g&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u=Fn12587(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return u
c:j=Fn12608(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:w= *_i64(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=w
Fn11458(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn12587(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
}
func Fn12858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,c,k,f,l,n,d,o,p,b,q,r,s,e int32
var t,u,g,v,w,x,y int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(k))
l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l1)+16)
d=l+n
o= *_i32(a,uint32(c)+20)
p= *_i32(a,uint32(o)+36)
b=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,f,2,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto d
}
Fn12855(m,c,f,d,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:x= *_i32(a,uint32(l0))
y=m.G0
m.G0=y+32
return x+28
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:r=int32(*_u8(a,uint32(b)+8))
if r==15{goto e
}
e= *_i32(a,uint32(d)+8)
if e==0{goto f
}
u= *_i32(a,uint32(e)+28)
if u&33554431!=0{goto g
}
g=0
h:Fn12421(m,b,g,l1,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:s= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+s)+8)=1
goto b
f:Fn12421(m,b,0,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:g=e
goto h
}
func Fn12866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,c,l,d,e,n,o,p,b,q,f,r,s int32
var t,u,v,w,x,g,y,z,A int32
_,_=o,s
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==6{goto e
}
b=Fn13655(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(b)+16)
if f!=0{goto f
}
u=int32(*_u8(a,uint32(c)+8))
if u!=0{goto c
}
Fn12084(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto b
}
x= *_i32(a,uint32(b))
g=x-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:z= *_i32(a,uint32(l0))
A=m.G0
m.G0=A+32
return z+28
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+16)
if e==0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[122]))
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,d+20,e)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return 0
f:r= *(*int32)(unsafe.Add(a,_consts[122]))
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,b+20,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
goto c
}
func Fn12907(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,d,o,p,e,q,f,r,s,g,h,i,t,j,u int32
var c,v,k,w,l,x,y,z int32
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+4)
b=l0+n
d=int32(*_u8(a,uint32(b)+8))
if d==12{goto d
}
e=l1+8
q= *_i32(a,uint32(l1)+8)
f=l0+q
if d==10{g=b
h=f
i=e
goto b
}
Fn13870(m,8,8884338,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn12716(m,b,f,2,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=e
e:u= *_i32(a,uint32(j))
c=l0+u
v=int32(*_u8(a,uint32(c)+9))
if v==0{goto c
}
k= *_i32(a,uint32(c))
w= *_i32(a,uint32(k))
l=w-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
x= *_i32(a,uint32(c))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i32(a,uint32(l0))
return z+28
b:Fn12598(m,g,h,2,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
j=i
goto e
d:o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(b))
g=p
h=l0+o
i=l1+8
goto b
a:return 0
}
func Fn12988(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,x,y,n,b,g,z,o,h,p,c,d,q,A,B,r int32
var i,s,j,e,C,f,D,t,E,F,u,G,v,H,I,k int32
var w,J int64
l= *_i32(a,uint32(l1)+4)
x=int32(*_u8(a,uint32(l)+8))
if x!=6{goto e
}
y= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(y))
b= *_i32(a,uint32(l))
g= *_i32(a,uint32(n)+16)
z= *_i32(a,uint32(n)+12)
w= *_i64(a,uint32(b)+8)
o= *_i32(a,uint32(g+(z|base.I32_wrap_i64(w))<<2))
if o== -1{goto f
}
h=o+g
p= *_i32(a,uint32(h)+24)
if p==b{j=h
goto b
}
c=h
d=p
g:J= *_i64(a,uint32(c)+16)
if J!=w{goto a
}
if d==0{goto a
}
q= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(b)+16)
if q!=A{goto a
}
B=Fn37983(m,d+20,b+20,q)
a=m.M
if B==0{j=c
goto b
}
a:r= *_i32(a,uint32(c)+12)
if r== -1{goto h
}
i=r+g
s= *_i32(a,uint32(i)+24)
if s!=b{c=i
d=s
goto g
}
j=i
b:e=j
c:C= *(*int32)(unsafe.Add(a,_consts[123]))
f=C-1
if e!=0{goto i
}
*(*int32)(unsafe.Add(a,_consts[123]))=f
F= *_i32(a,uint32(l1)+16)
if f==0{goto j
}
k:u=l1+F
G=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
if G!=1{k=u
goto d
}
v=u
l:H=Fn12112(m,l0,v)
a=m.M
I=m.ExcPending
if I!=0{goto m
}
k=H
d:return k
e:return l1+28
f:e=0
goto c
h:e=0
goto c
i: *(*int32)(unsafe.Add(a,_consts[123]))=f
D= *_i32(a,uint32(e))
if f==0{goto n
}
o:t=l1+D
E=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
if E==1{v=t
goto l
}
k=t
goto d
n: *(*int32)(unsafe.Add(a,_consts[123]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
j: *(*int32)(unsafe.Add(a,_consts[123]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
m:return 0
}
func Fn13003(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,e,l,n,o,d,p,q,r,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,g,G,H,h,b,I,c,J,K int32
var L,i,j,k,N int32
var O int64
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
e=l0+f
l=int32(*_u8(a,uint32(e)+8))
switch l{case 0:goto c
default:d=e
case 10:goto d
}
b:p=int32(*_u8(a,uint32(d)+8))
switch p-1{case 0:goto e
case 1,2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
default:h=0
}
m:b=h
a:I= *_i32(a,uint32(l1)+12)
if b==0{goto n
}
i=6
j=b
o:k=l0+I
*_i32(a,uint32(k)+8)=i
*_i32(a,uint32(k))=j
N= *_i32(a,uint32(l0))
return N+28
d:o= *_i32(a,uint32(e))
d=o+8
goto b
c:Fn12090(m,f,l0)
a=m.M
n=m.ExcPending
if n==0{d=28089048
goto b
}
p:return 0
l:E= *_i32(a,uint32(d))
F=Fn13513(m,E)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[118]))
if F!=0{goto q
}
H= *_i32(a,uint32(g)+192)
h=H
goto m
k:C= *(*int32)(unsafe.Add(a,_consts[118]))
D= *_i32(a,uint32(C)+16)
b=D
goto a
j:A= *(*int32)(unsafe.Add(a,_consts[118]))
B= *_i32(a,uint32(A)+184)
b=B
goto a
i:y= *(*int32)(unsafe.Add(a,_consts[118]))
z= *_i32(a,uint32(y)+120)
b=z
goto a
h:w= *(*int32)(unsafe.Add(a,_consts[118]))
x= *_i32(a,uint32(w)+180)
b=x
goto a
g:u= *(*int32)(unsafe.Add(a,_consts[118]))
v= *_i32(a,uint32(u)+176)
b=v
goto a
f:s= *(*int32)(unsafe.Add(a,_consts[118]))
t= *_i32(a,uint32(s)+172)
b=t
goto a
e:q= *(*int32)(unsafe.Add(a,_consts[118]))
r= *_i32(a,uint32(q)+168)
b=r
goto a
q:G= *_i32(a,uint32(g)+188)
b=G
goto a
n:c=Fn11438(m)
a=m.M
J=m.ExcPending
if J!=0{goto p
}
*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
K=0
*_u8(a,uint32(c)+32)=uint8(K)
O= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(c)+20)=O
L= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(c)+28)=L
i=262
j=c
goto o
}
func Fn13046(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,l,f,g,n,o,p,q,h,i,r,c,s,d,t int32
var u,b,j,v int32
e=0
k= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l1)+12)
f=k+l
g= *_i32(a,uint32(f))
if g==e{goto a
}
i=g
b:r= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+4)
s= *(*int32)(unsafe.Add(a,_consts[128]))
d= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(s-d)<uint32(c){goto c
}
*(*int32)(unsafe.Add(a,_consts[129]))=d+c
b=d
j=e
d: *_i32(a,uint32(b)+28)=r
*_i32(a,uint32(b)+24)=j
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=i
v= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(b)+32)=v
return l1+28
a:n= *(*int32)(unsafe.Add(a,_consts[127]))
o= *_i32(a,uint32(n)+16)
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(p)+12)
h= *_i32(a,uint32(o+q<<5))
*_i32(a,uint32(f))=h
i=h
goto b
c: *_i32(a,uint32(l0))=l1
t=Fn12045(m,c)
a=m.M
u=m.ExcPending
if u==0{b=t
j=262144
goto d
}
return 0
}
func Fn13216(m*base.Module,l0 int32){a:=m.M
var d,j,k,e,f,g,l,n,o,p,q,r,s int64
var t,h,b,u,v,w,x,c,y,i int32
d=0
t=m.G0
h=16
b=t-h
m.G0=b
u=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
*_u8(a,uint32(l0))=uint8(u)
v=int32(*(*uint16)(unsafe.Add(a,_consts[131])))
*_u16(a,uint32(l0)+1)=uint16(v)
j= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(l0)+4)=j
w= *(*int32)(unsafe.Add(a,_consts[133]))
*_i32(a,uint32(l0)+12)=w
k= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(l0)+16)=k
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
x=m.G0
c=x-h
m.G0=c
y= *(*int32)(unsafe.Add(a,_consts[135]))
i=Fn37745(m,y,1,c+8)
a=m.M
if i!=0{*(*int32)(unsafe.Add(a,_consts[5]))=i
}else{*_i32(a,uint32(b)+12)=0
e= *_i64(a,uint32(c)+8)
f=1000000000
g=base.I64_div_u_s(e,f)
*_i64(a,uint32(b))=g
l=e-g*f
*_u32(a,uint32(b)+8)=uint32(l)
}
m.G0=c+16
n=int64(*_i32(a,uint32(b)+8))
o= *_i64(a,uint32(b))
p= *(*int64)(unsafe.Add(a,_consts[136]))
*_i64(a,uint32(l0)+32)=p
q= *(*int64)(unsafe.Add(a,_consts[137]))
*_i64(a,uint32(l0)+40)=q
r= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(l0)+48)=r
s= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(l0)+24)=n+o*1000000000-s
m.G0=b+16
return
}
func Fn13244(m*base.Module,l0 int32)int32{a:=m.M
var z,A,B,C,b,c,o,p,D,j,q,E,F,d,r,G int32
var s,H,I,J,K,e,f,t,u,L,k,v,N,O,g,w int32
var P,Q,R,x,h,l,S,y,i,n,T int32
z=m.G0
A=m.G4
if z-A<65536{goto h
}
B=m.G0
m.G0=B-32
C=int32(*_u8(a,uint32(l0)+204))
if C&16!=0{goto i
}
b=l0
j:c=0
o= *_i32(a,uint32(b)+140)
if o==c{i=c
goto a
}
if o==1{goto k
}
j= *_i32(a,uint32(b)+144)
q= *_i32(a,uint32(j)+20)
if q==0{i=c
goto a
}
E= *_i32(a,uint32(j)+8)
F= *_i32(a,uint32(j)+16)
d=F
r=q
l:G=int32(*_u8(a,uint32(d+8)))
if G==0{goto c
}
s= *_i32(a,uint32(d))
H=m.G0
I=m.G4
if H-I<65536{goto m
}
J=m.G0
m.G0=J-32
K=int32(*_u8(a,uint32(s)+204))
if K&16!=0{goto n
}
e=s
o:f=0
t= *_i32(a,uint32(e)+140)
if t==f{h=f
goto b
}
if t==1{goto p
}
k= *_i32(a,uint32(e)+144)
v= *_i32(a,uint32(k)+20)
if v==0{h=f
goto b
}
N= *_i32(a,uint32(k)+8)
O= *_i32(a,uint32(k)+16)
g=O
w=v
q:P=int32(*_u8(a,uint32(g+8)))
if P==0{goto d
}
Q= *_i32(a,uint32(g))
R=Fn13244(m,Q)
a=m.M
if R==0{goto d
}
l=1
e:S=m.G0
m.G0=S+32
if l==0{goto c
}
n=1
f:T=m.G0
m.G0=T+32
return n
h:base.Wasm_trap_unreachable()
for{}
i:n=1
goto f
a:n=i
goto f
k:p= *_i32(a,uint32(b)+144)
D=int32(*_u8(a,uint32(p)+204))
if D&16==0{b=p
goto j
}
i=1
goto a
r:i=c
goto a
c:y=r-1
if y!=0{d=d+(32-E<<2&16)
r=y
goto l
}
goto r
m:base.Wasm_trap_unreachable()
for{}
n:l=1
goto e
b:l=h
goto e
p:u= *_i32(a,uint32(e)+144)
L=int32(*_u8(a,uint32(u)+204))
if L&16==0{e=u
goto o
}
h=1
goto b
g:h=f
goto b
d:x=w-1
if x!=0{g=g+(32-N<<2&16)
w=x
goto q
}
goto g
goto g
}
func Fn13273(m*base.Module,l0 int32)int32{a:=m.M
var c,k,d,l,n,o,r,s,t,h,i,p,b,f,u,v int32
var w,e,x,y,z,g,q,j int32
c= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+20)
if k==0{j=c
}else{d= *_i32(a,uint32(l0)+16)
l=k<<5
n=32
o=l-n
if o&n!=0{i=c
p=d
}else{r=int32(*_u8(a,uint32(d)+8))
if r!=12{h=c
}else{s= *_i32(a,uint32(d))
t=int32(*_u8(a,uint32(s)+8))
if t!=0{h=c
}else{h=c-1
}
}
i=h
p=d+32
}
if o==0{j=i
}else{b=p
f=i
for{u=int32(*_u8(a,uint32(b+8)))
if u!=12{e=f
}else{v= *_i32(a,uint32(b))
w=int32(*_u8(a,uint32(v)+8))
if w!=0{e=f
}else{e=f-1
}
}
x=int32(*_u8(a,uint32(b+40)))
if x!=12{g=e
}else{y= *_i32(a,uint32(b+32))
z=int32(*_u8(a,uint32(y)+8))
if z!=0{g=e
}else{g=e-1
}
}
q=b- -64
if q!=d+l{b=q
f=g
continue
}
break
break
}
j=g
}
}
return j
}
func Fn13336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,p,k,q,g,h,r,l,s,i,j,t,n,f int32
var o,c int32
d=0
e= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l0)+8)
k=p&4
if k!=0{goto c
}
if uint32(e)<=uint32(b){c=d
goto a
}
s= *_i32(a,uint32(l0)+16)
i=b
j=s+b<<5+8
d:t=int32(*_u8(a,uint32(j)))
if t!=0{f=i
goto b
}
n=i+1
if e!=n{i=n
j=j+32
goto d
}
c=d
a:return c
b:if uint32(e)<=uint32(f){c=d
goto a
}
o= *_i32(a,uint32(l0)+16)
if k!=0{goto e
}
c=o+f<<5
goto a
c:if uint32(e)<=uint32(b){c=d
goto a
}
q= *_i32(a,uint32(l0)+16)
g=b
h=q+b<<4+8
f:r=int32(*_u8(a,uint32(h)))
if r!=0{f=g
goto b
}
l=g+1
if e!=l{g=l
h=h+16
goto f
}
c=d
goto a
e:return o+f<<4
}
func Fn13574(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,j,d,k,l,c,e,n,f int32
g= *(*int32)(unsafe.Add(a,_consts[140]))
if g!=0{goto a
}
b=28090144
b: *_i64(a,uint32(b))=1125899906842625
*_i64(a,uint32(b)+44)=0
j= *_i32(a,uint32(l2)+16)
if l1!=0{goto c
}
d=8515686
d:k=Fn13786(m,9582906,1,l2+20,j,d,5)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
c=0
e=base.B2i32(l1!=c)
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+8)=k
n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+52)=l0
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+72)=c
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b)+60)=c
if l1!=0{goto f
}
f=9898
g: *_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+28)=28094288
return b
a:h=Fn11470(m,1,92)
a=m.M
i=m.ExcPending
if i==0{b=h
goto b
}
e:return 0
c:d=8508462
goto d
f:f=9897
goto g
}
func Fn13599(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,v,w,x,e,f,g,y,c,h,z,i,A,j int32
var k,l,d,B,C,D,E,b,F,n,G,o,H,p,I,q int32
var r,J int32
s=int32(*_u8(a,uint32(l1)+9))
if s==0{goto a
}
t=int32(*_u8(a,uint32(l1)+8))
if t!=10{goto b
}
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u)+24)
if v==0{goto b
}
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w)+224)
e= *_i32(a,uint32(x+(l1-l0-32)>>2))
if e==0{goto d
}
d=e
e:B= *_i32(a,uint32(d)+28)
if B&33554431==0{goto b
}
C= *_i32(a,uint32(l1))
Fn12097(m,C+24,d)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b:E=int32(*_u8(a,uint32(l1)+9))
if E==0{goto a
}
b= *_i32(a,uint32(l1))
F= *_i32(a,uint32(b))
n=F-1
*_i32(a,uint32(b))=n
if n==0{goto f
}
o= *_i32(a,uint32(b)+4)
if o==26{goto g
}
q=b
r=o
h:if r&-1008!=0{goto a
}
Fn13207(m,q)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
a:return
d:f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+124)
if g!=0{goto i
}
j:l=0
k:d=l
goto e
i:y= *_i32(a,uint32(f)+120)
c=y
h=g<<5
l:z=int32(*_u8(a,uint32(c+8)))
if z!=0{goto m
}
n:j=32
k=h-j
if k!=0{c=c+j
h=k
goto l
}
goto j
m:i= *_i32(a,uint32(c))
A= *_i32(a,uint32(i))
if A==l1-l0{l=i
goto k
}
goto n
c:return
f:Fn13802(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
return
g:H=int32(*_u8(a,uint32(b)+17))
if H&2==0{goto a
}
p= *_i32(a,uint32(b)+8)
I= *_i32(a,uint32(p)+4)
q=p
r=I
goto h
}
func Fn13980(m*base.Module,l0 int32){a:=m.M
var j,k,l,b,c,d,n,e,f,g,o,h,p,q,r,s int32
var t,u,i,v,w,x,y,z,A,B,C,D,E,F,G int32
_=s
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
b= *(*int32)(unsafe.Add(a,_consts[141]))
if b==0{goto b
}
c=69
d=Fn37989(m,b,c)
a=m.M
n=int32(*_u8(a,uint32(d)))
if n==c{goto e
}
e=0
f:if e==0{goto g
}
h:p=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
if p!=7{goto i
}
j:i= *_i32(a,uint32(l0))
v= *(*int32)(unsafe.Add(a,_consts[144]))
if i==v{goto b
}
Fn13315(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[144]))
y=Fn13279(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=y
k:G=m.G0
m.G0=G+32
return
d:base.Wasm_trap_unreachable()
for{}
b:A= *(*int32)(unsafe.Add(a,_consts[142]))
m.T0[A].(func(*base.Module,int32))(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn13957(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto l
}
c:goto k
e:e=d
goto f
g:f=101
g=Fn37989(m,b,f)
a=m.M
o=int32(*_u8(a,uint32(g)))
if o==f{goto m
}
h=0
n:if h==0{goto b
}
goto h
m:h=g
goto n
i:q= *(*int32)(unsafe.Add(a,_consts[118]))
r= *_i32(a,uint32(q)+296)
s=Fn11840(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
if u!=7{goto b
}
goto j
a:return
l:E= *(*int32)(unsafe.Add(a,_consts[145]))
Fn13968(m,E,10066,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
goto c
}
func Fn13997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,t,b,l,n,g,u,h,o,i,j,v,p,w,q,d int32
var c,x,f,y,z,A,B,k,r,C,D,E,F,G,H,s int32
var I,J,K,L,N int32
_,_,_,_,_=C,E,H,I,K
e=0
t=m.G0
b=t-176
m.G0=b
l= -1
Fn37763(m)
a=m.M
n=Fn37989(m,l0,61)
a=m.M
if l0==n{goto e
}
g=n-l0
u=int32(*_u8(a,uint32(l0+g)))
if u!=0{d=e
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[146]))
if h==0{d=e
goto b
}
o= *_i32(a,uint32(h))
if o==0{d=e
goto b
}
i=o
j=h+4
f:v=Fn38000(m,l0,i,g)
a=m.M
if v==0{goto g
}
h:q= *_i32(a,uint32(j))
if q!=0{i=q
j=j+4
goto f
}
d=e
b:c=d
i:if c==0{k=l
goto c
}
x=int32(*_u8(a,uint32(c)))
if x==0{k=l
goto c
}
f=Fn14064(m,c,l1|4,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f<0{goto j
}
z=Fn14066(m,f,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
B= *_i32(a,uint32(b)+56)
if B&61440!=4096{goto d
}
k=f
c:m.G0=b+176
return k
d:H=Fn14042(m,f)
a=m.M
*_i32(a,uint32(b)+16)=c
s= *(*int32)(unsafe.Add(a,_consts[147]))
I=Fn37939(m,s,9744120,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn37926(m,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn13860(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(b))=c
r= *(*int32)(unsafe.Add(a,_consts[147]))
C=Fn37939(m,r,9736677,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn37926(m,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn13860(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:c=0
goto i
k:d=p+1
goto b
g:p=i+g
w=int32(*_u8(a,uint32(p)))
if w==61{goto k
}
goto h
a:return 0
}
func Fn14050(m*base.Module,l0 int32)int32{a:=m.M
var h,b,e,c,d,i,j,k,l,n,g,f int32
h=m.G0
b=h-32
m.G0=b
e=4096
c:c=Fn38022(m,e+1)
a=m.M
if c==0{goto d
}
d=m.Gophper.Net_interfaces(m,c,e)
a=m.M
if uint32(d)<=uint32(e){goto e
}
Fn38023(m,c)
a=m.M
if 0<=d{e=d
goto c
}
*(*int32)(unsafe.Add(a,_consts[5]))=0-d
d:f=0
a:m.G0=b+32
return f
e:i=0
*_u8(a,uint32(d+c))=uint8(i)
*_i32(a,uint32(b)+28)=c
b:j=Fn14045(m,b+28,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
if j==0{goto g
}
l= *_i32(a,uint32(b)+20)
n=Fn37990(m,l,l0)
a=m.M
if n!=0{goto b
}
g= *_i32(a,uint32(b)+8)
if g==0{goto b
}
Fn38023(m,c)
a=m.M
f=g
goto a
g:Fn38023(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[5]))=43
f=0
goto a
f:return 0
}
func Fn14242(m*base.Module,l0 int32){a:=m.M
var f,b,g,h,n,c,d,i,e,o,j,k,p,q,l,r int32
var s,t,u,v int32
_,_=p,u
f= *(*int32)(unsafe.Add(a,_consts[148]))
b=Fn37997(m,l0)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[149]))
h=b+g+1
n= *(*int32)(unsafe.Add(a,_consts[150]))
if uint32(n)<uint32(h){goto a
}
j=g
k=f
b:if b!=0{goto c
}
d:p=28158628
q= *(*int32)(unsafe.Add(a,_consts[149]))
l=q+b
*(*int32)(unsafe.Add(a,_consts[149]))=l
r= *(*int32)(unsafe.Add(a,_consts[148]))
s=0
*_u8(a,uint32(r+l))=uint8(s)
return
e:t= *(*int32)(unsafe.Add(a,_consts[147]))
u=Fn37951(m,9722571,24,1,t)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
a:c=1
d=h<<(uint(c)%32)
*(*int32)(unsafe.Add(a,_consts[150]))=d
if uint32(d)<=uint32(c){goto g
}
i=d
h:e=Fn38025(m,f,i)
a=m.M
if e==0{goto e
}
*(*int32)(unsafe.Add(a,_consts[148]))=e
o= *(*int32)(unsafe.Add(a,_consts[149]))
j=o
k=e
goto b
g:i=c
goto h
c:base.MemoryCopy(m,j+k,l0,b)
goto d
f:return
}
func Fn14253(m*base.Module){a:=m.M
var k,l,c,n,d,e,f,b,o,g,h,i,p,q,r,j int32
var s,t,u,v int32
var w int64
_,_,_=o,s,u
k= *(*int32)(unsafe.Add(a,_consts[151]))
if k!=0{goto a
}
b:return
c:t= *(*int32)(unsafe.Add(a,_consts[147]))
u=Fn37951(m,9722571,24,1,t)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
a:l= *(*int32)(unsafe.Add(a,_consts[152]))
c=1
n= *(*int32)(unsafe.Add(a,_consts[153]))
d=12
e=n*d+d
if uint32(e)<=uint32(c){goto e
}
f=e
f:b=Fn38025(m,l,f)
a=m.M
if b==0{goto c
}
*(*int32)(unsafe.Add(a,_consts[152]))=b
o=28158472
g= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=g+1
h=b+g*12
i= *(*int32)(unsafe.Add(a,_consts[154]))
p= *(*int32)(unsafe.Add(a,_consts[155]))
if i<p{goto g
}
j=0
h: *_i32(a,uint32(h))=j
s=28158460
w= *(*int64)(unsafe.Add(a,_consts[157]))
*_i64(a,uint32(h)+4)=w
*(*int64)(unsafe.Add(a,_consts[157]))=0
goto b
e:f=c
goto f
g:q= *(*int32)(unsafe.Add(a,_consts[156]))
r= *_i32(a,uint32(q+i<<2))
j=r
goto h
d:return
}
func Fn14266(m*base.Module){a:=m.M
var c,d,e,k,f,b,l,n,o,p,g,h,i,q,r,s int32
var t,u,j,v,w,x,y int32
_,_,_,_=r,t,v,x
c= *(*int32)(unsafe.Add(a,_consts[151]))
if 0<c{goto b
}
c:h= *(*int32)(unsafe.Add(a,_consts[158]))
i= *(*int32)(unsafe.Add(a,_consts[149]))
if i!=0{goto d
}
e:t=Fn37926(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[147]))
v=Fn37942(m,7,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn37926(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:d=c
f:e=d-1
*(*int32)(unsafe.Add(a,_consts[151]))=e
k= *(*int32)(unsafe.Add(a,_consts[157]))
f=k+e<<4
b= *_i32(a,uint32(f))
l= *(*int32)(unsafe.Add(a,_consts[159]))
n=Fn37990(m,b,l)
a=m.M
if n!=0{goto g
}
Fn38023(m,b)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[151]))
if 0<g{d=g
goto f
}
goto c
g:o= *_i32(a,uint32(f)+4)
Fn14251(m,b,o)
a=m.M
p=m.ExcPending
if p==0{Fn38023(m,b)
a=m.M
return
}
a:return
d:q= *(*int32)(unsafe.Add(a,_consts[148]))
r=Fn37951(m,q,1,i,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[149]))=0
goto e
}
func Fn14290(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,d,i,j,e,k,l,n,o,c,p,q,r,s int32
var f int32
var t int64
g=m.G0
b=g-32
m.G0=b
h=int32(*(*uint8)(unsafe.Add(a,_consts[160])))
if h==0{goto b
}
c:j=Fn37997(m,l1)
a=m.M
e=Fn13251(m,28158952,l1,j)
a=m.M
if e!=0{goto d
}
*_i32(a,uint32(b))=8884994
l=Fn11493(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn14291(m,b+4,l,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=0
c=Fn11492(m,1,20)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11585(m,c,b,0,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=c
Fn13292(m,28158952,l1,r,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=c
e:t= *_i64(a,uint32(f)+4)
*_i64(a,uint32(l0))=t
m.G0=b+32
return
b:d=1
*(*uint8)(unsafe.Add(a,_consts[160]))=uint8(d)
Fn13253(m,28158952,8,0,d)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
d:k= *_i32(a,uint32(e))
f=k
goto e
}
func Fn14302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,v,b,k,w,d,l,x,n,g,y,z,A,c,B,o int32
var C,h,i,p,q,r,e,s,f,t,D,E,u,F int32
j=0
v=m.G0
b=v-16
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[161]))
if k==j{g=j
goto c
}
w= *(*int32)(unsafe.Add(a,_consts[162]))
d=w
l=k
d:x= *_i32(a,uint32(d+68))
if x==l0{g=d
goto c
}
n=l-1
if n!=0{d=d+176
l=n
goto d
}
g=0
c:y=int32(*_u8(a,uint32(l1)))
if y!=2{goto a
}
z=int32(*_u8(a,uint32(l1)+16))
if z&1!=0{goto a
}
A=int32(*_u8(a,uint32(g)+24))
if A&8!=0{goto a
}
c= *_i32(a,uint32(l1)+8)
if c!=0{goto e
}
f:D= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(l0)+4)
u=20
*_i32(a,uint32(b)+4)=E+u
*_i32(a,uint32(b))=D+u
Fn13872(m,1,8767672,b)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+16
return 0
e:if l0==c{goto a
}
B=int32(*_u8(a,uint32(l0)+16))
if B&1!=0{goto h
}
r=c
i:e= *_i32(a,uint32(r)+8)
s=base.B2i32(e==l0)
if e==l0{f=s
goto b
}
if e!=0{r=e
goto i
}
f=s
b:t=f
j:if t!=0{goto a
}
goto f
h:o= *_i32(a,uint32(c)+312)
if o==0{goto k
}
C= *_i32(a,uint32(c)+328)
h=C
i=o-1
l:p= *_i32(a,uint32(h))
q=base.B2i32(p==l0)
if p==l0{f=q
goto b
}
if i!=0{h=h+4
i=i-1
goto l
}
f=q
goto b
k:t=0
goto j
g:return 0
}
func Fn14479(m*base.Module,l0 int32)int32{a:=m.M
var b,e,j,k,l,c,n,o,d,p,q,r,s,t,u,v int32
var f,w,g,h,x,i int32
var y,z int64
b= *_i32(a,uint32(l0)+68)
e= *_i32(a,uint32(b)+96)
j= *_i32(a,uint32(b)+100)
if j==0{goto b
}
if e==0{goto c
}
d:l= *_i32(a,uint32(l0)+uint32(_consts[164]))
c=Fn14718(m,l,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+60)=1
*_i32(a,uint32(c)+44)=5
z= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+36)=z
o= *_i32(a,uint32(l0)+uint32(_consts[164]))
d= *_i32(a,uint32(b)+100)
p= *_i32(a,uint32(d)+8)
q=Fn14437(m,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+32)=q
s= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+28)=s
t= *_i32(a,uint32(d)+12)
u=Fn14474(m,l0,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+20)=u
f= *_i32(a,uint32(b)+104)
w= *_i32(a,uint32(b)+100)
g=4
h=(w-f)>>(uint(g)%32)+1
x= *_i32(a,uint32(b)+112)
if uint32(h)<uint32(x){goto e
}
i=0
f: *_i32(a,uint32(b)+100)=i
return c
b: *_i32(a,uint32(b)+96)=0
return e
c:k= *_i32(a,uint32(l0)+uint32(_consts[163]))
y= *_i64(a,uint32(k)+288)
*_i64(a,uint32(b))=base.I64_rotl(y,int64(32))
goto d
a:return 0
e:i=f+h<<(uint(g)%32)
goto f
}
func Fn14541(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,p,f,d,g,q,h,r,i,s,b,t,j,k,u int32
var l,n,v,o,w,x,y,z int32
c= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+28)
if e!=0{goto b
}
c:f= *_i32(a,uint32(l1))
if f!=0{goto d
}
e:if c==0{goto f
}
r= *_i32(a,uint32(c)+44)
i=base.B2i32(r==4)
g:if i!=0{goto h
}
i:b= *_i32(a,uint32(l1)+16)
if b==0{goto j
}
t= *_i32(a,uint32(b)+44)
j=base.B2i32(t==4)
k:if j==0{goto a
}
k= *_i32(a,uint32(l0)+68)
if b==0{goto l
}
u= *_i32(a,uint32(b)+44)
l=base.B2i32(u==4)
m:if l==0{goto a
}
n= *_i32(a,uint32(b)+40)
v= *_i32(a,uint32(b)+36)
if uint32(n)<=uint32(v){goto a
}
o=n-1
w= *_i32(a,uint32(k)+84)
x=int32(*_u8(a,uint32(o+w)))
if x!=32{goto a
}
*_i32(a,uint32(b)+40)=o
y= *_i32(a,uint32(l1)+28)
z= *_i32(a,uint32(y)+16)
if z&1040!=16{goto a
}
*_i32(a,uint32(k)+16)=1
a:return
b:p= *_i32(a,uint32(e))
if p==84{goto a
}
goto c
d:d=f
n:g= *_i32(a,uint32(d)+28)
if g!=0{goto o
}
p:h= *_i32(a,uint32(d))
if h!=0{d=h
goto n
}
goto e
o:q= *_i32(a,uint32(g)+20)
if q==10135{goto a
}
goto p
f:i=0
goto g
h:Fn14543(m,l0,l1,c)
a=m.M
s=m.ExcPending
if s==0{goto i
}
return
j:j=0
goto k
l:l=0
goto m
}
func Fn14569(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,N,c,k,l,O,P,Q,n,o,p,q,d,r int32
var R,e,S,T,s,t,U,V,u,v,w,W,x,X,y,Y int32
var z,Z,aa,A,f,B,C,ab,ac,ad,D,E,F,G,g,H int32
var ae,h,af,ag,I,J,ah,ai,K,L int32
i= *_i32(a,uint32(l1)+20)
if i!=0{goto d
}
e:W= *_i32(a,uint32(l1)+32)
if W==0{goto f
}
x= *_i32(a,uint32(l1)+28)
if x==0{goto a
}
X= *_i32(a,uint32(x))
y=X-84
if 19<uint32(y){goto a
}
if int32(1)<<(uint(y)%32)&525313==0{goto a
}
return 1
d:b=i
g:j= *_i32(a,uint32(b)+4)
if j==0{goto b
}
N= *_i32(a,uint32(j))
if N!=164{goto b
}
c= *_i32(a,uint32(b)+24)
if c==0{goto c
}
k=8873963
l=int32(*_i8(a,uint32(c)))
O=Fn14713(m,l)
a=m.M
P=int32(*(*int8)(unsafe.Add(a,_consts[165])))
Q=Fn14713(m,P)
a=m.M
if O==Q{goto h
}
s=c
t=k
i:U=int32(*_i8(a,uint32(s)))
V=int32(*_i8(a,uint32(t)))
if V<U{goto j
}
u= -1
k:v=u
l:if v!=0{goto c
}
return 1
b:w= *_i32(a,uint32(b))
if w!=0{b=w
goto g
}
goto e
c:return 0
h:n=c
o=k
p=l
m:if p&255==0{goto n
}
q=1
d=n+q
r=int32(*_i8(a,uint32(d)))
R=Fn14713(m,r)
a=m.M
e=o+q
S=int32(*_i8(a,uint32(e)))
T=Fn14713(m,S)
a=m.M
if R==T{n=d
o=e
p=r
goto m
}
s=d
t=e
goto i
n:v=0
goto l
j:u=1
goto k
f:return 0
a:Y= *_i32(a,uint32(l1)+32)
z=Fn14573(m,l0,l0+924,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto o
}
if z!=0{goto p
}
A=0
q:if A==10135{goto r
}
f= *_i32(a,uint32(l1)+32)
B=8450764
C=int32(*_i8(a,uint32(f)))
ab=Fn14713(m,C)
a=m.M
ac=int32(*(*int8)(unsafe.Add(a,_consts[166])))
ad=Fn14713(m,ac)
a=m.M
if ab==ad{goto s
}
I=f
J=B
t:ah=int32(*_i8(a,uint32(I)))
ai=int32(*_i8(a,uint32(J)))
if ai<ah{goto u
}
K= -1
v:L=K
w:return base.B2i32(L==0)
o:return 0
p:aa= *_i32(a,uint32(z)+20)
A=aa
goto q
r:return 1
s:D=f
E=B
F=C
x:if F&255==0{goto y
}
G=1
g=D+G
H=int32(*_i8(a,uint32(g)))
ae=Fn14713(m,H)
a=m.M
h=E+G
af=int32(*_i8(a,uint32(h)))
ag=Fn14713(m,af)
a=m.M
if ae==ag{D=g
E=h
F=H
goto x
}
I=g
J=h
goto t
y:L=0
goto w
u:K=1
goto v
}
func Fn14722(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,d,e,c,b,f,n,o,p,q,g,r,s,t int32
var u,h,v,w,x,y,i,z,A,B,C int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
d=l1+20
e=d
c=0
d:b= *_i32(a,uint32(e))
if b==0{goto b
}
if b!=l2{e=b
c=b
goto d
}
f= *_i32(a,uint32(l2))
if c!=0{goto e
}
*_i32(a,uint32(d))=f
b:n= *_i32(a,uint32(l2)+8)
Fn14716(m,l0,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2)+12)
Fn14716(m,l0,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[164]))
r= *_i32(a,uint32(l2)+20)
s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,g,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[164]))
v= *_i32(a,uint32(l2)+24)
w= *_i32(a,uint32(h))
x= *_i32(a,uint32(w)+8)
m.T0[x].(func(*base.Module,int32,int32))(m,h,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[164]))
z= *_i32(a,uint32(i))
A= *_i32(a,uint32(z)+8)
m.T0[A].(func(*base.Module,int32,int32))(m,i,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=m.G0
m.G0=C+32
return
c:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(c))=f
goto b
a:return
}
func Fn14989(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,k,f,l,c,n int32
var g,d,h,e,i,j int64
b= *_i32(a,uint32(l0)+uint32(_consts[167]))
if l2==0{goto b
}
if l1==b{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[173]))=b
*_i32(a,uint32(l0)+uint32(_consts[167]))=l1
k= *_i32(a,uint32(l0)+uint32(_consts[171]))
*_i32(a,uint32(l0)+uint32(_consts[171]))=l1
*_i32(a,uint32(l0)+uint32(_consts[172]))=l1+(k-b)
f=l1
c:l= *_i32(a,uint32(l0)+uint32(_consts[168]))
if l==0{goto a
}
g= *_i64(a,uint32(l0)+uint32(_consts[169]))
if g==0{goto a
}
d= *_i64(a,uint32(l0)+uint32(_consts[170]))
if uint64(g)<uint64(d){goto a
}
c= *_i32(a,uint32(l0)+uint32(_consts[171]))
h=d-base.I64_extend_i32_u(f-c)
if uint64(h)<=uint64(d){goto d
}
e=0
e:n= *_i32(a,uint32(l0)+uint32(_consts[172]))
i=base.I64_extend_i32_u(c-n)
if uint64(e)<uint64(i){goto f
}
j=i
g: *_i32(a,uint32(l0)+uint32(_consts[172]))=c-base.I32_wrap_i64(j)
a:return
b:if l2==0{goto a
}
f=b
goto c
d:e=h
goto e
f:j=e
goto g
}
func Fn15045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,h,i,j,b,k,l,n,o,p,c,d,q,r int32
var s,t int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(i)+4)
if h==j{goto d
}
d= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(d))
r= *_i32(a,uint32(q)+28)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,d,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
a:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l1)+36)
if b==0{goto f
}
l= *_i32(a,uint32(l1)+20)
n= *_i32(a,uint32(l1)+56)
if l!=n{goto b
}
o= *_i32(a,uint32(l1)+16)
if o!=l2{goto b
}
p= *_i32(a,uint32(l1)+24)
if p!=2{goto a
}
*_i32(a,uint32(l1)+24)=l3
goto a
f: *_i32(a,uint32(l1)+24)=l3
*_i32(a,uint32(l1)+16)=l2
*_i32(a,uint32(l1)+36)=1
k= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+20)=k
goto a
b:c=1
*_u8(a,uint32(l1)+54)=uint8(c)
*_i32(a,uint32(l1)+24)=2
*_i32(a,uint32(l1)+36)=b+c
goto a
e:return
}
func Fn15268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,l,n,d,b,e,o,f,g,h,p,q,r,i int32
if l0==0{goto c
}
Fn15260(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
if k!=0{goto d
}
b=1
*_i32(a,uint32(l0)+288)=l2&b
e=int32(uint32(l2)>>(uint(b)%32))
*_i32(a,uint32(l0)+16)=e&b
*_i32(a,uint32(l0)+268)=int32(uint32(l2)>>7)&b
*_i32(a,uint32(l0)+104)=int32(uint32(l2)>>4)&b
o= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=o&8087648|l2&133921791
f=8
*_i32(a,uint32(l0)+276)=e&6|int32(uint32(l2)>>24)&f
g=l2^ -1
*_i32(a,uint32(l0)+364)=int32(uint32(g)>>12)&b
*_i32(a,uint32(l0)+208)=int32(uint32(g)>>(uint(f)%32))&b
e:h=Fn15293(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{goto f
}
i=0
g:return i
c:return 0
a:return 0
d:if l0==0{goto h
}
*_i32(a,uint32(l0)+288)=1
c=l2&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(c)>>8)==0)
l= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=l&6889572|l2&74000869
if c!=0{goto i
}
j:if l2&524288==0{goto b
}
d= *_i32(a,uint32(l0)+296)
if d==0{goto b
}
Fn15099(m,d,0)
a=m.M
b: *_i32(a,uint32(l0)+364)=0
h:goto e
i:n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+72)=10349
goto j
f:q=Fn15264(m,l0,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=q
goto g
}
func Fn15337(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,e,s,c,d,t,f,g int32
var h,i int32
if l0==0{goto a
}
j= *_i32(a,uint32(l0)+8)
b=Fn15384(m,j,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if b==0{goto d
}
n= *_i32(a,uint32(l0)+216)
switch n-1{case 0:goto e
case 1:goto f
default:}
e= *_i32(a,uint32(l0)+52)
if e!=0{c=e
goto b
}
s= *_i32(a,uint32(l0)+8)
c=s
b:d= *_i32(a,uint32(c)+16)
if d==0{goto g
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(d)+24)=b
h: *_i32(a,uint32(b)+20)=c
*_i32(a,uint32(c)+16)=b
t= *_i32(a,uint32(b)+4)
if t==3{goto a
}
f= *_i32(a,uint32(l0)+36)
if f==0{goto a
}
g=65535
h= *_i32(a,uint32(f)+28)
if uint32(g)<=uint32(h){goto i
}
i=h
j: *_u16(a,uint32(b)+56)=uint16(i)
a:return
c:return
d:Fn15273(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
f:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q)+48)
c=r
goto b
e:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(o)+44)
c=p
goto b
g: *_i32(a,uint32(c)+12)=b
goto h
i:i=g
goto j
}
func Fn15340(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,e,s,c,d,t,f,g int32
var h,i int32
if l0==0{goto a
}
j= *_i32(a,uint32(l0)+8)
b=Fn15377(m,j,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if b==0{goto d
}
n= *_i32(a,uint32(l0)+216)
switch n-1{case 0:goto e
case 1:goto f
default:}
e= *_i32(a,uint32(l0)+52)
if e!=0{c=e
goto b
}
s= *_i32(a,uint32(l0)+8)
c=s
b:d= *_i32(a,uint32(c)+16)
if d==0{goto g
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(d)+24)=b
h: *_i32(a,uint32(b)+20)=c
*_i32(a,uint32(c)+16)=b
t= *_i32(a,uint32(b)+4)
if t==3{goto a
}
f= *_i32(a,uint32(l0)+36)
if f==0{goto a
}
g=65535
h= *_i32(a,uint32(f)+28)
if uint32(g)<=uint32(h){goto i
}
i=h
j: *_u16(a,uint32(b)+56)=uint16(i)
a:return
c:return
d:Fn15273(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
f:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q)+48)
c=r
goto b
e:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(o)+44)
c=p
goto b
g: *_i32(a,uint32(c)+12)=b
goto h
i:i=g
goto j
}
func Fn15341(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,e,s,c,d,t,f,g int32
var h,i int32
if l0==0{goto a
}
j= *_i32(a,uint32(l0)+8)
b=Fn15389(m,j,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if b==0{goto d
}
n= *_i32(a,uint32(l0)+216)
switch n-1{case 0:goto e
case 1:goto f
default:}
e= *_i32(a,uint32(l0)+52)
if e!=0{c=e
goto b
}
s= *_i32(a,uint32(l0)+8)
c=s
b:d= *_i32(a,uint32(c)+16)
if d==0{goto g
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(d)+24)=b
h: *_i32(a,uint32(b)+20)=c
*_i32(a,uint32(c)+16)=b
t= *_i32(a,uint32(b)+4)
if t==3{goto a
}
f= *_i32(a,uint32(l0)+36)
if f==0{goto a
}
g=65535
h= *_i32(a,uint32(f)+28)
if uint32(g)<=uint32(h){goto i
}
i=h
j: *_u16(a,uint32(b)+56)=uint16(i)
a:return
c:return
d:Fn15273(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
f:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q)+48)
c=r
goto b
e:o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(o)+44)
c=p
goto b
g: *_i32(a,uint32(c)+12)=b
goto h
i:i=g
goto j
}
func Fn15375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,e,f,i,j,k,l,d,n,o,p,q,r int32
var c int64
if l1!=0{goto c
}
d:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[174]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,52)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto e
}
f:goto d
a:return 0
e:c=0
*_i64(a,uint32(b))=c
e=0
*_i32(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=2
if l0==e{goto b
}
f= *_i32(a,uint32(l0)+80)
if f==0{goto b
}
i=Fn15102(m,f,l1,-1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
g: *_i32(a,uint32(b)+8)=d
if d!=0{goto h
}
Fn15363(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto f
b:k=Fn15578(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
goto g
h: *_i32(a,uint32(b)+32)=l0
n= *(*int32)(unsafe.Add(a,_consts[175]))
if n==0{goto i
}
o= *(*int32)(unsafe.Add(a,_consts[176]))
if o==0{goto j
}
p= *(*int32)(unsafe.Add(a,_consts[176]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return b
i:return b
j:return b
}
func Fn15413(m*base.Module)int32{a:=m.M
var j,k,l,n,b,o,d,p,e,q,f,r,s,g,t,u int32
var v,w,h,i,x int32
var c int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *(*int32)(unsafe.Add(a,_consts[174]))
b=m.T0[n].(func(*base.Module,int32)int32)(m,24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto d
}
h=0
e:i=h
f:x=m.G0
m.G0=x+32
return i
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=18
d=Fn15578(m,8994066)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d!=0{goto g
}
h:g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[t].(func(*base.Module,int32))(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
goto e
g:e=Fn15578(m,8792038)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e!=0{goto i
}
f= *_i32(a,uint32(b)+8)
if f==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[r].(func(*base.Module,int32))(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto h
i:i=b
goto f
}
func Fn15456(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var f,c,b,e,g,h,i,j,a int32
f=0
if l0==f{a=f
}else{c=1
b=int32(*(*uint8)(unsafe.Add(d,uint32(l1))))
if uint32((b-48)&255)<10{a=c
}else{if uint32((b&223-65)&255)<26{a=c
}else{if uint32(b-45)<2{a=c
}else{if b==95{a=c
}else{if b==126{a=c
}else{e=base.I32_extend8_s(b)
g= *(*int32)(unsafe.Add(d,uint32(l0)+36))
if g&1!=0{h=(e-91)&255
if 35<=uint32(h){a=0
}else{i=int32(*(*uint8)(unsafe.Add(d,uint32(h)+uint32(_consts[177]))))
a=i
}
}else{if g&4==0{a=0
}else{if e<33{a=1
}else{if e==33{a=0
}else{j=int32(*(*uint8)(unsafe.Add(d,uint32(b)+uint32(_consts[178]))))
a=j
}
}
}
}
}
}
}
}
}
}
return a&255
}
func Fn15505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,i,b,j,g,k,l,n,o,h,p,q,r,c,s,t int32
var e,u,v,w,f int32
_=u
d=0
i=m.G0
b=i-16
m.G0=b
if l3==d{f=d
goto c
}
j= *_i32(a,uint32(l3)+32)
if l1!=j{f=d
goto c
}
g=Fn15503(m,l3,l2,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if g<0{goto d
}
if l0==0{goto a
}
if g!=0{goto a
}
t= *_i32(a,uint32(l3)+20)
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l2
e=0
u=Fn15486(m,l0,t,513,2,l2,e,e,e,9766579,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:w= *_i32(a,uint32(b)+12)
f=w
c:m.G0=b+16
return f
b:return 0
d:if l0!=0{goto e
}
c=0
Fn15147(m,c,c,c,23,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
e:l=int32(*_u8(a,uint32(l0)+28))
if l&2!=0{goto f
}
h=0
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0))
Fn15147(m,h,p,q,23,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
f:n= *_i32(a,uint32(l0))
Fn15273(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
goto a
}
func Fn15534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,l,g,n,h,i,o,e,f,j,p,k,q,r,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+44)
if d==0{goto f
}
*_i32(a,uint32(l0)+36)=1
*_i32(a,uint32(l0)+32)=l1
g= *_i32(a,uint32(d)+44)
if g!=0{goto g
}
h:h=l0+36
i= *_i32(a,uint32(d)+48)
if i==0{e=h
goto c
}
Fn15180(m,i,10369,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=h
c:f= *_i32(a,uint32(l1)+48)
if f==0{goto d
}
j= *_i32(a,uint32(f)+44)
if j!=0{goto i
}
e:k= *_i32(a,uint32(f)+48)
if k==0{goto d
}
Fn15180(m,k,10369,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
d:r= *_i32(a,uint32(e))
c=r
a:return c
f:l= *_i32(a,uint32(l1)+48)
if l==0{c=b
goto a
}
*_i32(a,uint32(l0)+36)=1
*_i32(a,uint32(l0)+32)=l1
e=l0+36
goto c
g:Fn15180(m,g,10368,l0)
a=m.M
n=m.ExcPending
if n==0{goto h
}
b:return 0
i:Fn15180(m,j,10368,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto e
goto e
}
func Fn15736(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,g,e,n,h,o,i,j,f,p,k,l,b int32
d=0
c= -1
if l0==d{b=c
goto a
}
if l1|l2==0{b=c
goto a
}
if l1!=0{goto d
}
e:if l2!=0{goto f
}
g:g= *_i32(a,uint32(l0)+20)
if g==0{goto b
}
e= *_i32(a,uint32(g)+36)
if e==0{goto b
}
if l1!=0{goto h
}
i:h=0
if l2==h{b=h
goto a
}
o= *_i32(a,uint32(e)+28)
*_i32(a,uint32(l2))=o
return 0
a:return b
d: *_i32(a,uint32(l1))=0
goto e
f: *_i32(a,uint32(l2))=0
goto g
b:i= *_i32(a,uint32(l0)+64)
if i==0{b=c
goto a
}
if l2==0{f=d
goto c
}
j=Fn15417(m,i,0)
a=m.M
if j<=0{goto j
}
*_i32(a,uint32(l2))=j
f=d
c:if l1!=0{goto k
}
l:b=f
goto a
h:n= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l1))=n
goto i
j:f= -1
goto c
k:p= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(p)+32)
if k==0{b=c
goto a
}
l= *_i32(a,uint32(k)+72)
if l==0{b=c
goto a
}
*_i32(a,uint32(l1))=l
goto l
}
func Fn15771(m*base.Module,l0 int32)int32{a:=m.M
var h,b,k,i,f,l,n,g,o,c,p,q,j,d,e,r int32
h= *_i32(a,uint32(l0)+64)
b= *_i32(a,uint32(l0)+60)
if h<b{goto b
}
if b<=0{goto c
}
if 268435455<uint32(b){goto d
}
i=1
f=int32(uint32(b+i)>>(uint(i)%32))+b
e:l= *_i32(a,uint32(l0)+68)
n= *(*int32)(unsafe.Add(a,_consts[179]))
g=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l,f<<3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g==0{goto f
}
*_i32(a,uint32(l0)+60)=f
*_i32(a,uint32(l0)+68)=g
q= *_i32(a,uint32(l0)+64)
j=g
d=q
g: *_i32(a,uint32(l0)+64)=d+1
*_i64(a,uint32(j+d<<3))= -1
return d
d: *_i32(a,uint32(l0)+12)=2
e=0
Fn15147(m,e,e,e,14,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return-1
b:k= *_i32(a,uint32(l0)+68)
j=k
d=h
goto g
c:f=4
goto e
a:return 0
f: *_i32(a,uint32(l0)+12)=2
c=0
Fn15147(m,c,c,c,14,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return-1
}
func Fn15919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var k,b,l,n,o,p,q,r,e,s,h,i,c,t,f,g int32
var d,u,v,j,w,x,y,z int32
_=l
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+28)=0
l=Fn15902(m,b+28,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn15578(m,9612762)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn15592(m,o,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=Fn15592(m,q,9822789)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l2==0{g=l3
goto c
}
if l3!=0{g=l3
goto c
}
h=0
i= *_i32(a,uint32(l2))
switch i-2{case 0,19,20,21,22:goto f
case 1,7,8,9,10,11,16,17,18:f=h
goto d
case 2,3,12:c=36
goto b
case 4,5,6:goto g
case 13:goto h
case 14:goto i
case 15,23:goto j
case 24:goto k
default:}
if i!=2000{f=h
goto d
}
k:c=20
b:t= *_i32(a,uint32(l2+c))
f=t
d:g=f
c:d=0
*_i32(a,uint32(b+16))=d
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=u
*_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b)+8)=l6
*_i32(a,uint32(b)+12)=l7
Fn15910(m,l0,g,l1,2,d,d,d,e,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j= *_i32(a,uint32(b)+28)
if j!=0{goto l
}
m:if e!=0{goto n
}
e:m.G0=b+32
return
a:return
i:c=32
goto b
g:c=16
goto b
j:c=24
goto b
f:c=12
goto b
h:c=52
goto b
l:w= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto m
n:y= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[y].(func(*base.Module,int32))(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
goto e
}
func Fn16009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
if l0==0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[174]))
b=m.T0[c].(func(*base.Module,int32)int32)(m,28)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b))=25
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
j= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(j)+16)
l=Fn15932(m,k+48,10,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=l{goto d
}
*_i32(a,uint32(l0)+16)=2
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+1
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+4)
Fn15147(m,p,q,r,16,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
b:return 0
a:return 0
c: *_i32(a,uint32(l0)+16)=2
e= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=e+1
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+4)
Fn15147(m,f,g,h,16,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
d:return b
}
func Fn16016(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v int32
var c int64
d= *(*int32)(unsafe.Add(a,_consts[174]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,36)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
c=0
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=26
*_i32(a,uint32(b)+20)=l1
k= *_i32(a,uint32(l0)+28)
l= *_i32(a,uint32(k)+16)
n=Fn15932(m,l+48,10,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<=n{goto c
}
*_i32(a,uint32(l0)+16)=2
p= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=p+1
q= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+4)
Fn15147(m,q,r,s,16,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
b: *_i32(a,uint32(l0)+16)=2
f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=f+1
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
Fn15147(m,g,h,i,16,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
c:return b
}
func Fn16070(m*base.Module,l0 int32)int32{e:=m.M
var g,b,a,n,h,i,o,f,j,c,p,k,l,d,q,r int32
g=0
if l0==g{goto d
}
b=g
e:a=l0+b
n=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
h=n-9
if int32(1)<<(uint(h)%32)&8388627!=0{goto f
}
i=0
g:if i!=0{goto h
}
o=Fn37997(m,a)
e=m.M
f=o+a
j=f-1
if uint32(j)<=uint32(a){d=f
goto a
}
c=j
i:p=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
k=p-9
if 23<uint32(k){goto b
}
if int32(1)<<(uint(k)%32)&8388627==0{goto b
}
l=c-1
if uint32(a)<uint32(l){c=l
goto i
}
d=a+1
a:if b!=0{goto c
}
if d!=f{goto c
}
return 0
d:return 0
j:return q
f:i=base.B2i32(uint32(h)<=23)
goto g
h:b=b+1
goto e
k:d=c+1
goto a
b:goto k
c:q=Fn15577(m,a,d-l0-b)
e=m.M
r=m.ExcPending
if r==0{goto j
}
return 0
}
func Fn16151(m*base.Module,l0 int32)int32{a:=m.M
var e,i,j,k,l,n,b,c,d,o,p,q,r,f,s,t int32
var u,v,w,x,y,g,z,A,B,C,D,E,h int32
var F float64
e=0
if l0==e{goto c
}
k= *_i32(a,uint32(l0))
switch k{case 0:goto d
case 1,9:goto e
case 2:goto f
case 3:goto g
case 4:goto h
default:h=e
case 8:goto i
}
j:return h
c:i=Fn15578(m,9844351)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
i:D=Fn15578(m,9844351)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=D
goto j
g:F= *_f64(a,uint32(l0)+16)
B=Fn16152(m,F)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return B
f:y= *_i32(a,uint32(l0)+8)
if y!=0{goto k
}
g=8905609
l:z=Fn15578(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return z
h:v= *_i32(a,uint32(l0)+24)
w=Fn15578(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return w
e:b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto b
}
d= *_i32(a,uint32(b)+8)
if d!=0{goto m
}
b:o=Fn15578(m,9844351)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
d:l=Fn15578(m,9844351)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
m:if 2<=c{goto n
}
f=d
o:s= *_i32(a,uint32(f))
t=Fn15408(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
n:Fn16135(m,d,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+8)
f=r
goto o
k:g=8879606
goto l
}
func Fn16228(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,j,k,d,l,n,e,o int32
f=m.G0
b=f-48
m.G0=b
if l0==0{goto a
}
if l1!=1{goto e
}
h= *_i32(a,uint32(l0)+20)
if h<=0{goto f
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
j= *_i32(a,uint32(c))
if j==2{e=c
goto d
}
Fn16193(m,l0,1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
if d==0{goto c
}
l= *_i32(a,uint32(d))
if l==2{e=d
goto d
}
c: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:m.G0=b+48
return
e: *_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
f: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
d:o= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(o==0)
goto a
}
func Fn16233(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,j,k,d,l,n,e int32
var o float64
f=m.G0
b=f-48
m.G0=b
if l0==0{goto a
}
if l1!=1{goto e
}
h= *_i32(a,uint32(l0)+20)
if h<=0{goto f
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
j= *_i32(a,uint32(c))
if j==3{e=c
goto d
}
Fn16188(m,l0,1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
if d==0{goto c
}
l= *_i32(a,uint32(d))
if l==3{e=d
goto d
}
c: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:m.G0=b+48
return
e: *_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
f: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
d:o= *_f64(a,uint32(e)+16)
*_f64(a,uint32(e)+16)=base.F64_floor(o)
goto a
}
func Fn16234(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,c,j,k,d,l,n,e int32
var o float64
f=m.G0
b=f-48
m.G0=b
if l0==0{goto a
}
if l1!=1{goto e
}
h= *_i32(a,uint32(l0)+20)
if h<=0{goto f
}
c= *_i32(a,uint32(l0)+16)
if c==0{goto c
}
j= *_i32(a,uint32(c))
if j==3{e=c
goto d
}
Fn16188(m,l0,1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
if d==0{goto c
}
l= *_i32(a,uint32(d))
if l==3{e=d
goto d
}
c: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:m.G0=b+48
return
e: *_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
g=m.ExcPending
if g==0{goto a
}
b:return
f: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
d:o= *_f64(a,uint32(e)+16)
*_f64(a,uint32(e)+16)=base.F64_ceil(o)
goto a
}
func Fn16266(m*base.Module,l0 int32){a:=m.M
var f,g,d,e,h,q,b,r,i,s,j,t,u,k,v,w int32
var x,y,z,c,l,n,o,p,A int32
f=0
g= *_i32(a,uint32(l0))
if 2<=g{goto d
}
e:return
d:d=g
e=f
h=f
f:q= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(q+e))
if b==0{c=d
goto a
}
r= *_i32(a,uint32(b)+4)
if r!=18{c=d
goto a
}
i= *_i32(a,uint32(b))
if i==0{c=d
goto a
}
s= *_i32(a,uint32(i)+4)
if s==18{c=d
goto a
}
j= *_i32(a,uint32(b)+8)
if j!=0{goto g
}
h:k= *_i32(a,uint32(b)+12)
if k!=0{goto i
}
b:x= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z= *_i32(a,uint32(l0))
c=z
a:l=1
n=h+l
o=c-l
if n<o{d=c
e=e+4
h=n
goto f
}
*_i32(a,uint32(l0))=1
p= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(p+o<<2))
*_i32(a,uint32(p))=A
goto e
g:t= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[t].(func(*base.Module,int32))(m,j)
a=m.M
u=m.ExcPending
if u==0{goto h
}
c:return
i:v= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[v].(func(*base.Module,int32))(m,k)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
goto b
goto b
}
func Fn16282(m*base.Module,l0 int32){a:=m.M
var p,q,r,s,i,b,t,g,u,v,w,x,j,c,y,z int32
var k,d,A,h,e,B,l,n,C,D,E,F,G,H,I,o int32
var f,J,K int32
_=E
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+940)
i= *_i32(a,uint32(s)+272)
b= *_i32(a,uint32(i))
if b!=0{goto d
}
e:if b!=0{goto f
}
g:z= *_i32(a,uint32(l0)+940)
k= *_i32(a,uint32(z)+276)
d= *_i32(a,uint32(k))
if d!=0{goto h
}
i:if d!=0{goto j
}
k:K=m.G0
m.G0=K+32
return
c:base.Wasm_trap_unreachable()
for{}
d:t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(i))=t
goto e
f:g=b
l:u= *_i32(a,uint32(g)+8)
Fn16928(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn16305(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+940)
j= *_i32(a,uint32(x)+272)
c= *_i32(a,uint32(j))
if c!=0{goto m
}
n:if c!=0{g=c
goto l
}
goto g
a:return
m:y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(j))=y
goto n
h:A= *_i32(a,uint32(d)+12)
*_i32(a,uint32(k))=A
goto i
j:h=d
o:e= *_i32(a,uint32(h)+8)
B= *_i32(a,uint32(e)+20)
if B==0{goto b
}
l= *_i32(a,uint32(e)+24)
if l==0{goto b
}
n= *_i32(a,uint32(e)+28)
C= *_i32(a,uint32(l0)+2732)
if n==C{goto b
}
D= *_i32(a,uint32(l)+4)
E=m.T0[D].(func(*base.Module,int32)int32)(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:Fn16928(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16305(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+940)
o= *_i32(a,uint32(I)+276)
f= *_i32(a,uint32(o))
if f!=0{goto p
}
q:if f!=0{h=f
goto o
}
goto k
p:J= *_i32(a,uint32(f)+12)
*_i32(a,uint32(o))=J
goto q
}
func Fn16508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,o,p,c,q,d,e,r,f,i,s,t,g int32
var u,v,h,w,x int32
var j,y,z int64
_,_=o,w
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
b=n-80
m.G0=b
o=Fn17932(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=Fn18049(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto f
}
b:h=0
c:w=Fn17933(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b+80
return h
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *_i32(a,uint32(b)+28)=0
d=b+32
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+28
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8407762
e=b+8
*_i32(a,uint32(e)+16)=0
j=0
*_i64(a,uint32(e)+8)=j
*_i64(a,uint32(e))=j
r= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=r
y= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=y
z= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=z
f=0
if c==f{g=f
goto d
}
i= *_i32(a,uint32(c)+92)
if i==0{g=f
goto d
}
s=m.T0[i].(func(*base.Module,int32)int32)(m,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=s
d:if g==0{h=c
goto c
}
u= *_i32(a,uint32(b)+28)
if u==0{h=c
goto c
}
Fn18028(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn16541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,k,l,d,n,o,p,e,q,r,f,s,t int32
var u,v,w,x,g,c int32
h=m.G0
b=h-16
m.G0=b
i=Fn16385(m,l1,b+12,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto d
}
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(o+p*20))
if e==0{goto c
}
q=Fn19830(m,e,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto c
}
c=0
b:m.G0=b+16
return c
a:return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9134436,138,8412209)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,20,247,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=d
goto b
c:f= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=f+1
if base.B2i32(0<f)==0{goto e
}
s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(s+t*20)+4)
Fn18570(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(b)+12)
g=w+x*20
*_i32(a,uint32(g)+4)=l1
*_i32(a,uint32(l0))=g
c=1
goto b
e:c=0
goto b
}
func Fn16593(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,f,g,h,i,d,j,k,l,n,o int32
c=0
if l0==c{goto b
}
a=c
c:e=int32(*(*uint16)(unsafe.Add(b,uint32(a)+uint32(_consts[180]))))
if l0!=e{goto d
}
j= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[181])))
return j
b:return 0
a:return l0|16777216
e:o= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[182])))
return o
f:n= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[183])))
return n
g:l= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[184])))
return l
h:k= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[185])))
return k
d:f=int32(*(*uint16)(unsafe.Add(b,uint32(a)+uint32(_consts[186]))))
if f==l0{goto e
}
g=int32(*(*uint16)(unsafe.Add(b,uint32(a)+uint32(_consts[187]))))
if g==l0{goto f
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(a)+uint32(_consts[188]))))
if h==l0{goto g
}
i=int32(*(*uint16)(unsafe.Add(b,uint32(a)+uint32(_consts[189]))))
if i==l0{goto h
}
d=a+40
if d!=360{a=d
goto c
}
goto a
goto a
}
func Fn16833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,g,h,i,j,c,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,d,y,e,f int32
b=0
*_u8(a,uint32(l0)+2281)=uint8(b)
g= *_i32(a,uint32(l0)+uint32(_consts[190]))
if g==b{goto e
}
if l2!=128{goto b
}
h= *_i32(a,uint32(l0)+60)
if h!=0{goto b
}
i= *_i32(a,uint32(l0)+2284)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+2436)
if j!=0{goto b
}
c=Fn16749(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if uint32(c)<2{f=c
goto d
}
b:l=Fn18870(m,l1,19,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto c
}
o=Fn18859(m,l1,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
q= *_i32(a,uint32(l0)+uint32(_consts[190]))
r= *_i32(a,uint32(l0)+uint32(_consts[191]))
s=Fn18873(m,l1,q,r,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto c
}
u=Fn18860(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
c:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9121362,2466,8915563)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
e:return 2
d:return f
a:return 0
f:e=1
*_u8(a,uint32(l0)+2281)=uint8(e)
f=e
goto d
}
func Fn16835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,g,h,i,j,c,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,d,y,e,f int32
b=0
*_u8(a,uint32(l0)+2283)=uint8(b)
g= *_i32(a,uint32(l0)+uint32(_consts[192]))
if g==b{goto e
}
if l2!=128{goto b
}
h= *_i32(a,uint32(l0)+60)
if h!=0{goto b
}
i= *_i32(a,uint32(l0)+2284)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+2436)
if j!=0{goto b
}
c=Fn16749(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if uint32(c)<2{f=c
goto d
}
b:l=Fn18870(m,l1,20,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto c
}
o=Fn18859(m,l1,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
q= *_i32(a,uint32(l0)+uint32(_consts[192]))
r= *_i32(a,uint32(l0)+uint32(_consts[193]))
s=Fn18873(m,l1,q,r,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto c
}
u=Fn18860(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
c:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9121362,2521,8915699)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
e:return 2
d:return f
a:return 0
f:e=1
*_u8(a,uint32(l0)+2283)=uint8(e)
f=e
goto d
}
func Fn16934(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,e,l,f,c,i,j,n,o,b,g,p,k,q,r,s int32
var t,d int32
h=l2
e=0
l=m.G0
f=l-16
m.G0=f
if h==257{goto c
}
b= *_i32(a,uint32(l0)+940)
*_i64(a,uint32(b)+300)=0
*_i32(a,uint32(b)+292)=0
*_u8(a,uint32(b)+288)=uint8(h)
g=int32(*_u16(a,uint32(b)+266))
*_u16(a,uint32(b)+296)=uint16(g)
*_u16(a,uint32(b)+264)=uint16(g)
p=g+1
*_u16(a,uint32(b)+266)=uint16(p)
k=12
q=Fn18855(m,l1,k,f+k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{d=e
goto b
}
s=Fn18869(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{d=e
goto b
}
d:d=1
b:m.G0=f+16
return d
c:c= *_i32(a,uint32(l0)+940)
*_i64(a,uint32(c)+300)=0
*_i32(a,uint32(c)+292)=0
i=1
*_u8(a,uint32(c)+288)=uint8(i)
j=int32(*_u16(a,uint32(c)+266))
*_u16(a,uint32(c)+296)=uint16(j)
*_u16(a,uint32(c)+264)=uint16(j)
n=Fn18870(m,l1,1,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
d=e
goto b
a:return 0
}
func Fn17049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,f,k,c,l,d,e,n,g,o,p int32
if l2<0{goto c
}
b=l2
d:if 2147483647<=uint32(b){goto e
}
c= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0))
if uint32(l)<=uint32(b){goto f
}
if c!=0{g=c
goto b
}
d=0
g:e=Fn18828(m,d,b+1,9134288,314)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=e
if e!=0{g=e
goto b
}
*_i32(a,uint32(l0)+8)=d
return 0
c:if l1!=0{h=Fn37997(m,l1)
a=m.M
b=h
goto d
}
return 0
e:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134288,305,8508433)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
Fn17930(m,13,223,f,f)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
b: *_i32(a,uint32(l0))=b
if l1!=0{goto h
}
i:return 1
f:d=c
goto g
h:if b!=0{goto j
}
k:o= *_i32(a,uint32(l0)+8)
p=0
*_u8(a,uint32(o+b))=uint8(p)
goto i
j:base.MemoryCopy(m,g,l1,b)
goto k
}
func Fn17147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,i,c,j,k,l,n,o,p,d,q,r int32
var s,t,u,v int32
if l1==0{goto b
}
e=Fn18072(m,l1,9420218)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto b
}
b=Fn17099(m,24126696)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto d
}
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1))
c=Fn19055(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if h&8!=0{goto e
}
p= *_i32(a,uint32(b)+4)
if p==0{goto f
}
c:r= *_i32(a,uint32(b))
Fn17014(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=c
t= *_i32(a,uint32(b)+4)
Fn17036(m,t,5,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g: *_i32(a,uint32(l0))=b
b:return 1
h:Fn17094(m,b,24126696)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
d:return 0
e:k= *_i32(a,uint32(b))
Fn17014(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b))=c
n= *_i32(a,uint32(b)+4)
Fn17124(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto g
f:d=Fn17099(m,24126376)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto h
}
goto c
goto c
}
func Fn17189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,i,e,j,k,f,l,g,n,o,h,p,q,c int32
d= -1
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{c=d
goto a
}
switch l1-79{case 0:goto c
case 1:goto d
case 2:goto e
default:}
if base.B2i32(l1!=1)&base.B2i32(l1!=128)==0{goto f
}
g:if l0==0{goto h
}
i= *_i32(a,uint32(l0)+44)
e=i
i:if e!=0{goto j
}
return 0
a:return c
j:if l0==0{goto k
}
o= *_i32(a,uint32(l0)+44)
h=o
l:p=Fn17205(m,h,l1,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=p
goto a
e:n= *_i32(a,uint32(b)+4)
return n
d:g=0
if l2<g{c=g
goto a
}
*_i32(a,uint32(b)+4)=l2
return 1
c:j= *_i32(a,uint32(b))
Fn18829(m,j,9119336,161)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if l3==0{goto m
}
f=Fn18840(m,l3,9119336,166)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(b))=f
return base.B2i32(f!=0)
f: *_i32(a,uint32(b)+8)=1
goto g
h:e=0
goto i
b:return 0
m: *_i32(a,uint32(b))=0
return 1
k:h=0
goto l
}
func Fn17249(m*base.Module,l0 int32)int32{a:=m.M
var b,h,c,i,j,d,k,l,n,o,p,e,q,f,r,s int32
var g int32
_=l
b=Fn18827(m,48,9124117,279)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto b
}
g=0
c:return g
a:return 0
b: *_i64(a,uint32(b)+24)=6322191875120
c=Fn19029(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+40)=c
if c==0{goto d
}
*_i32(a,uint32(l0)+40)=b
d=Fn18826(m,15408,9124117,37)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto e
}
*_i64(a,uint32(b)+8)=15408
*_i64(a,uint32(b)+16)=0
f=1
*_i32(a,uint32(l0)+20)=f
r=int32(*_u8(a,uint32(b)+44))
s=r|8
*_u8(a,uint32(b)+44)=uint8(s)
g=f
goto c
d:Fn18829(m,b,9124117,290)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
e:l=Fn17244(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9124117,309,8499196)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,32,524320,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
}
func Fn17450(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,q,b,d,r,g,h,s,i,e,j,k,t,f,l,u int32
var n,v,w,x,y,o,z,p int32
c=0
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+12)=c
d=Fn17089(m,l2,b+12,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d<0{goto b
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
h=Fn17210(m,l1,g,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!=h{goto d
}
c:n=1
e:v= *_i32(a,uint32(b)+12)
Fn18829(m,v,9124952,107)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
p=n
f:m.G0=b+16
return p
b:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9124952,92,8700917)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=0
Fn17930(m,13,524301,o,o)
a=m.M
z=m.ExcPending
if z==0{p=c
goto f
}
a:return 0
d:i=d
e=h
j=c
g:if e<=0{n=c
goto e
}
k=e+j
t= *_i32(a,uint32(b)+12)
f=i-e
l=Fn17210(m,l1,k+t,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l!=f{i=f
e=l
j=k
goto g
}
goto c
goto c
}
func Fn17553(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,g,h,c,i,j,k,l,n,o,d,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
e= *_i32(a,uint32(l0)+4)
if e==0{goto c
}
j= *_i32(a,uint32(l0))
k=Fn19065(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==22{goto b
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9132289,30,9056823)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,46,108,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
b:A= *_i32(a,uint32(l0)+4)
return A
d: *_i32(a,uint32(b))=1
q=Fn19055(m,21)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+8)
*_i32(a,uint32(t))=q
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u)+8)
*_i32(a,uint32(v)+8)=1
w= *_i32(a,uint32(l0))
Fn17014(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn19055(m,22)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=y
goto b
c:b=Fn17099(m,24142792)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+4)=b
if b!=0{goto d
}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132289,41,8499822)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,46,524301,c,c)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
}
func Fn17721(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,D,c,E,F,G,r,i,e,f,j,H,k,I,s,t int32
var J,u,g,l,K,n,L,v,w,N,x,h,o,O,p,P int32
var y,z,Q,A,q,B,C,d int32
b=0
D=m.G0
c=D-16
m.G0=c
*_i32(a,uint32(c)+12)=b
E= *_i32(a,uint32(l0)+4)
switch E-4{case 0:goto e
default:d=b
case 2:goto f
}
a:m.G0=c+16
return d
b: *_i32(a,uint32(l1))=C
d=1
goto a
c:f=e
j=9046385
g:H=int32(*_i8(a,uint32(f)))
k=Fn18778(m,H)
a=m.M
I=int32(*_i8(a,uint32(j)))
s=Fn18778(m,I)
a=m.M
if k!=s{u=s
goto h
}
t=1
J=int32(*_u8(a,uint32(f)))
if J!=0{f=f+t
j=j+t
goto g
}
u=k
h:if k-u==0{q=24168144
goto d
}
g=e
l=9046869
i:K=int32(*_i8(a,uint32(g)))
n=Fn18778(m,K)
a=m.M
L=int32(*_i8(a,uint32(l)))
v=Fn18778(m,L)
a=m.M
if n!=v{x=v
goto j
}
w=1
N=int32(*_u8(a,uint32(g)))
if N!=0{g=g+w
l=l+w
goto i
}
x=n
j:if n-x==0{q=24168152
goto d
}
h=e
o=9017062
k:O=int32(*_i8(a,uint32(h)))
p=Fn18778(m,O)
a=m.M
P=int32(*_i8(a,uint32(o)))
y=Fn18778(m,P)
a=m.M
if p!=y{A=y
goto l
}
z=1
Q=int32(*_u8(a,uint32(h)))
if Q!=0{h=h+z
o=o+z
goto k
}
A=p
l:if p-A!=0{d=b
goto a
}
q=24168160
d:B= *_i32(a,uint32(q))
if B<0{d=b
goto a
}
C=B
goto b
e:i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+12)=i
if i==0{d=b
goto a
}
e=i
goto c
f:F=Fn18920(m,l0,c+12)
a=m.M
G=m.ExcPending
if G!=0{goto m
}
if F==0{d=b
goto a
}
r= *_i32(a,uint32(c)+12)
if r!=0{e=r
goto c
}
C=4
goto b
m:return 0
}
func Fn17760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,c,d,l,n,e,o,p,f,g,q,r,h,s int32
var t,u,b,v int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+56)
if d==0{goto e
}
p= *_i32(a,uint32(l1))
if p==c{goto f
}
g:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134136,806,8406055)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn17930(m,16,101,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
b:v=m.G0
m.G0=v+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9134136,799,8406055)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
o=m.ExcPending
if o==0{b=0
goto b
}
a:return 0
c:if l0==l1{goto h
}
t=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto b
f:f= *_i32(a,uint32(l1)+4)
if f==0{goto c
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto c
}
if f==g{goto c
}
goto g
h:b=1
goto b
}
func Fn17779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,j,k,e,l,n,c,f,g,o,h,p,q,r,s int32
var t,i,u int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+88)
if d==0{goto d
}
n= *_i32(a,uint32(l1))
if b!=n{goto b
}
c= *_i32(a,uint32(l0)+16)
if c!=0{goto e
}
p= *_i32(a,uint32(l2))
if b!=p{goto b
}
c:q=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9134136,985,8800410)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9134136,989,8800410)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn17930(m,16,101,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:f= *_i32(a,uint32(l1)+4)
if c!=f{goto f
}
g=0
g:if g!=0{goto b
}
o= *_i32(a,uint32(l2))
if b!=o{goto b
}
h= *_i32(a,uint32(l2)+4)
if h==0{goto c
}
if h==c{goto c
}
goto b
f:g=f
goto g
}
func Fn17783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,B,C,D,E,r,F,G,H,i,I,b,s,J,c,K int32
var L,N,O,P,Q,R,S,T,U,d,t,V,u,j,W,e int32
var v,f,k,l,w,x,X,Y,n,o,p,y,Z,aa,q,ab int32
var ac,z,A,ad,g,ae int32
h=0
B=m.G0
C=m.G4
if B-C<65536{goto h
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l0))
r= *_i32(a,uint32(E)+204)
if r!=0{goto i
}
H= *_i32(a,uint32(l0)+92)
if H==0{goto j
}
if l3!=0{b=l3
s=0
goto d
}
i=Fn17284(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if i!=0{b=i
s=i
goto d
}
g=0
b:ae=m.G0
m.G0=ae+32
return g
h:base.Wasm_trap_unreachable()
for{}
i:F=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
G=m.ExcPending
if G==0{g=F
goto b
}
a:return 0
j:g=0
goto b
d:Fn17286(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=Fn17288(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{d=h
goto c
}
L=Fn17316(m,c,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{d=h
goto c
}
O= *_i32(a,uint32(l0)+8)
P=Fn17351(m,c,O,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{d=h
goto c
}
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0)+92)
T=Fn17300(m,l1,l2,c,R,b,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=base.B2i32(T!=0)
c:if b!=0{goto k
}
e:Fn17285(m,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=d
goto b
k:t= *_i32(a,uint32(b)+36)
if t!=0{goto l
}
V= *_i32(a,uint32(b)+24)
u=V-1
*_i32(a,uint32(b)+24)=u
j= *_i32(a,uint32(b)+32)
W= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(W+u<<2))
if uint32(j)<=uint32(e){goto f
}
v= *_i32(a,uint32(b)+12)
f=j-e
*_i32(a,uint32(b)+12)=v-f
k=1
l=(v-k)&15
if f&k==0{n=f
o=l
goto g
}
w=1
x=f-w
if l!=0{n=x
o=l-w
goto g
}
X= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(X)+320)
*_i32(a,uint32(b)+4)=Y
n=x
o=15
g:if j==e+k{goto f
}
p=o
y=n
m:if p==0{goto n
}
q=p-1
o:if q!=0{goto p
}
ab= *_i32(a,uint32(b)+4)
ac= *_i32(a,uint32(ab)+320)
*_i32(a,uint32(b)+4)=ac
z=15
q:A=y-2
if A!=0{p=z
y=A
goto m
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=e
goto e
l: *_i32(a,uint32(b)+36)=t-1
goto e
n:Z= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(Z)+320)
*_i32(a,uint32(b)+4)=aa
q=15
goto o
p:z=q-1
goto q
}
func Fn18238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,w,b,j,g,k,x,l,n,o,d,p,q,h,r,y int32
var s,t,e,z,A,B,C,u,v,D,E,F,G,i,H,I int32
var J,f int32
c=0
w=m.G0
b=w-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
if l0==c{f=c
goto b
}
if l2!=0{goto g
}
d=0
h:p=1
if l1==0{goto c
}
q= *_i32(a,uint32(l1))
if q==0{goto c
}
h=l1
r=q
i:y=Fn37990(m,9137268,r)
a=m.M
if y==0{goto j
}
s=h+20
t= *_i32(a,uint32(s))
if t!=0{h=s
r=t
goto i
}
c:e=0
k:if d|e==0{f=p
goto b
}
if e==0{goto d
}
z=Fn18909(m,e,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
i=0
e:Fn17305(m,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+8)
Fn17307(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=0
b:m.G0=b+16
return f
g:if l1==0{goto f
}
j= *_i32(a,uint32(l1))
if j==0{goto f
}
g=l1
k=j
l:x=Fn37990(m,8438167,k)
a=m.M
if x==0{goto m
}
l=g+20
n= *_i32(a,uint32(l))
if n!=0{g=l
k=n
goto l
}
f:o=0
n:d=o
goto h
m:o=g
goto n
j:e=h
goto k
d:if d==0{goto o
}
B=Fn18909(m,d,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
u= *_i32(a,uint32(b)+12)
if B==0{i=u
goto e
}
v=u
p:D= *_i32(a,uint32(b)+8)
E=Fn18229(m,l0,D,v)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{f=p
goto b
}
G= *_i32(a,uint32(b)+12)
i=G
goto e
a:return 0
o:v=0
goto p
}
func Fn18346(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,i,j,k,l,n,o,p,e,q,r,s,t int32
var u,v,w,x,y,z,d,A,b int32
c=1
f= *_i32(a,uint32(l0)+76)
switch f{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:b=c
}
b:return b
f:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+68)
v= *_i32(a,uint32(l0)+4)
w=Fn18341(m,t,l0+9,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{b=c
goto b
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9132372,47,8890833)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
Fn17930(m,16,166,d,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=d
goto b
d:r= *_i32(a,uint32(l0)+68)
Fn18338(m,l0+9,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 1
e:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+68)
k= *_i32(a,uint32(l0)+4)
l=Fn18310(m,i,l0+9,j,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{b=c
goto b
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9132372,37,8890833)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,16,166,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
c:g= *_i32(a,uint32(l0)+68)
Fn18311(m,l0+9,g)
a=m.M
h=m.ExcPending
if h==0{return 1
}
a:return 0
}
func Fn18508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,e,g,h,i,j,k,d,l,n,o,p,c int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
e=Fn18496(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e<=0{c=e
goto b
}
h= *_i32(a,uint32(l2)+4)
if h!=2{c=0
goto b
}
switch l0-1{case 0:goto d
default:case 6:goto e
}
c:d=Fn18495(m,l0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l0!=7{c=d
goto b
}
if d<=0{c=d
goto b
}
n= *_i32(a,uint32(b)+12)
o=Fn19060(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l2)+24)=0
*_i32(a,uint32(l2)+20)=o
c=d
b:m.G0=b+16
return c
a:return 0
e: *_i32(a,uint32(l2)+28)=50
*_i32(a,uint32(l2)+24)=b+12
*_i32(a,uint32(b)+12)=l2+40
goto c
d:i= *_i32(a,uint32(l2)+20)
j=Fn19057(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l2)+20)=0
*_i32(a,uint32(l2)+24)=j
goto c
}
func Fn18515(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,r,b,l,s,t,u,v,w,x,y,z,c,e,A,f int32
var B,n,o,C,p,q,D,E,g,F,h,i,j,k int32
d=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=d
switch l0-7{case 0:goto e
case 1:goto f
default:k=d
}
c:m.G0=b+16
return k
a: *_i32(a,uint32(l2+i))=h
k=j
goto c
f:u= *_i32(a,uint32(l2)+32)
v=Fn18929(m,u,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto d
}
x= *_i32(a,uint32(l2))
y= *_i32(a,uint32(x)+12)
z= *_i32(a,uint32(b)+12)
c=y
e=z
g:A=int32(*_i8(a,uint32(c)))
f=Fn18778(m,A)
a=m.M
B=int32(*_i8(a,uint32(e)))
n=Fn18778(m,B)
a=m.M
if f!=n{p=n
goto h
}
o=1
C=int32(*_u8(a,uint32(c)))
if C!=0{c=c+o
e=e+o
goto g
}
p=f
h:if f-p!=0{goto d
}
q=1
h=q
i=20
j=q
goto a
e:l=0
s= *_i32(a,uint32(l2))
t=int32(*_u8(a,uint32(s)))
if t&6!=l{h=l
i=4
j=1
goto a
}
k=d
goto c
d:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9131175,2071,8431118)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
g=0
Fn17930(m,6,524550,g,g)
a=m.M
F=m.ExcPending
if F==0{h=g
i=20
j=0
goto a
}
b:return 0
}
func Fn18516(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,j,r,k,s,t,e,l,b,u,i,v,w,n,f,o int32
var c,x,y,p,z,A,d,B,C,q,D,E,g,F,G,H int32
h= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=0
j=Fn18585(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if j!=408{goto g
}
v=Fn18493(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
n= *_i32(a,uint32(v)+8)
if n==0{goto c
}
f= *_i32(a,uint32(n)+16)
if f==0{goto c
}
o=0
if f<=o{goto h
}
c=o
i:x= *_i32(a,uint32(c)+uint32(_consts[194]))
if x==f{goto j
}
y= *_i32(a,uint32(c)+uint32(_consts[195]))
if y==f{goto k
}
p=c+16
if p!=656{c=p
goto i
}
d=0
d: *_i32(a,uint32(l2)+24)=d
g=d
e:if g==0{goto l
}
F=Fn37997(m,g)
a=m.M
*_i32(a,uint32(l2)+20)=F
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
return G
c:E= *_i32(a,uint32(l2)+24)
g=E
goto e
m:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn17929(m,9131175,1547,8935739)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
q=0
Fn17930(m,6,224,q,q)
a=m.M
D=m.ExcPending
if D==0{return 0
}
b:return 0
g:if j!=28{goto m
}
k=Fn18583(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if k==0{goto n
}
t= *_i32(a,uint32(k)+36)
e=t
o:if e==0{goto c
}
switch e-1126{case 0:l=24243360
goto f
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto t
case 86:goto u
case 87:goto v
case 88:goto w
case 89:goto x
case 90:goto y
case 91:goto z
default:}
switch e-1{case 0:goto A
case 1:goto B
case 2:goto C
default:}
t:b=0
a:if b==0{goto D
}
u= *_i32(a,uint32(b))
i=u
E: *_i32(a,uint32(l2)+24)=i
g=i
goto e
n:e=0
goto o
f:b=l
goto a
C:l=24243724
goto f
B:b=24243696
goto a
A:b=24243668
goto a
z:b=24243640
goto a
y:b=24243612
goto a
x:b=24243584
goto a
w:b=24243556
goto a
v:b=24243528
goto a
u:b=24243500
goto a
s:b=24243472
goto a
r:b=24243444
goto a
q:b=24243416
goto a
p:b=24243388
goto a
D:i=0
goto E
h:d=0
goto d
k:A= *_i32(a,uint32(c)+uint32(_consts[196]))
d=A
goto d
j:z= *_i32(a,uint32(c)+uint32(_consts[197]))
d=z
goto d
l:return 1
}
func Fn18927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,i,b,j,k,f,g,l,e,n,o,p,q,r,h,s int32
var t,u,v,d int32
c=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=c
if l0!=0{goto d
}
e:d=1
b:m.G0=b+16
return d
d:j=Fn18928(m,l0,l1,0,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
f= *_i32(a,uint32(b)+12)
if f==0{goto f
}
e=Fn18826(m,f,9123201,1647)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{d=c
goto b
}
o=Fn18928(m,l0,l1,e,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{h=e
goto c
}
q= *_i32(a,uint32(b)+12)
Fn18831(m,e,q,9123201,1653)
a=m.M
r=m.ExcPending
if r==0{d=c
goto b
}
a:return 0
c:s= *_i32(a,uint32(l2))
t= *_i32(a,uint32(l3))
Fn18831(m,s,t,9123201,1658)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l2))=h
v= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l3))=v
goto e
f:g=Fn18827(m,1,9123201,1641)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g==0{d=c
goto b
}
h=g
goto c
}
func Fn18995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,q,b,r,s,t,e,f,u,v,w,x,c,g int32
var y,d,z,A,B,h,i,j,C,D,k,E,F,l,G int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+40)
b=Fn19286(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto b
}
s= *_i32(a,uint32(b))
t= *_i32(a,uint32(s)+92)
if base.B2i32(t!=0)==0{goto b
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+56)
if f!=0{goto e
}
c=e
f:g= *_i32(a,uint32(c)+92)
if g==0{goto g
}
y= *_i32(a,uint32(b)+4)
d=0
z=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,y,l1,l2,l3,l4,d,d,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b))
h=B
i=z
h:j= *_i32(a,uint32(h)+60)
if j!=0{goto i
}
c:k=i
j:l=k
k:G=m.G0
m.G0=G+32
return l
d:base.Wasm_trap_unreachable()
for{}
b:E=Fn19270(m,l1,l2,l3,l4)
a=m.M
F=m.ExcPending
if F==0{l=E
goto k
}
a:return 0
e:u= *_i32(a,uint32(b)+4)
v=m.T0[f].(func(*base.Module,int32)int32)(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{k=0
goto j
}
x= *_i32(a,uint32(b))
c=x
goto f
g:h=c
i=0
goto h
i:C= *_i32(a,uint32(b)+4)
m.T0[j].(func(*base.Module,int32))(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn19310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,b,e,j,f,k,l,c,n,g,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,h int32
d=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
e= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(e)+88)
if j&61440!=4096{c=5
goto b
}
f= *_i32(a,uint32(e)+68)
if f==0{c= -1
goto b
}
k=Fn17060(m,f,24342612,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
c=16
b:n= *_i32(a,uint32(l1)+12)
g=Fn19342(m,n,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<g{goto e
}
c:z= *_i32(a,uint32(b)+8)
Fn17052(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:h=0
f:m.G0=b+16
return h
a:return 0
e:p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(p))
r=Fn19055(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+12)
v=Fn20006(m,l0,r,c,t,u,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{h=1
goto f
}
x= *_i32(a,uint32(b)+12)
Fn18829(m,x,9128779,71)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
goto c
}
func Fn19355(m*base.Module,l0 int32)int32{a:=m.M
var e,j,c,f,g,k,l,n,o,p,q,b,r,s,t,h int32
var u,v,w,x,y,z,A,B,i,C,D,E,d int32
e=0
j=m.G0
c=j-16
m.G0=c
f=c+12
g=c+4
if f!=0{goto d
}
e:if g!=0{goto f
}
g:q= *_i32(a,uint32(c)+8)
b=Fn19339(m,0,c+12,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto h
}
v= *_i32(a,uint32(c)+4)
w=Fn19354(m,b,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto i
}
z= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=z& -61441
A= *_i32(a,uint32(c)+4)
B= *_i32(a,uint32(A))
i=Fn19065(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=912{goto j
}
E= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=E|4096
b:d=b
c:m.G0=c+16
return d
d:k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(k)+8)
*_i32(a,uint32(f))=l
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n))
*_i32(a,uint32(c+8))=o
goto e
f:p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(g))=p
goto g
a:return 0
h:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9132442,690,9365965)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,4,524292,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=e
goto c
i:Fn19369(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=e
goto c
j:if i!=6{goto b
}
D= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=D|0
goto b
goto b
}
func Fn19459(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
b=m.G0
c=m.G4
if b-c<65536{goto c
}
d=m.G0
m.G0=d-32
if l0!=0{goto d
}
e:x=m.G0
m.G0=x+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e= *_i32(a,uint32(l0))
switch e-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
default:}
b:Fn18829(m,l0,9134088,889)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
l:u= *_i32(a,uint32(l0)+4)
Fn18643(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
k:s= *_i32(a,uint32(l0)+4)
Fn19968(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
j:q= *_i32(a,uint32(l0)+4)
Fn20024(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
i:o= *_i32(a,uint32(l0)+4)
Fn18570(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
h:l= *_i32(a,uint32(l0)+4)
Fn18570(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
g:j= *_i32(a,uint32(l0)+4)
Fn18570(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
f:f= *_i32(a,uint32(l0)+4)
Fn18829(m,f,9134088,867)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+8)
Fn18829(m,h,9134088,868)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
}
func Fn19802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,u,j,b,e,v,w,x,c,f,d,k,l,y,n,g int32
var o,p,z,A,q,B,C,r,s,D,t,h int32
i=0
if l0==i{goto d
}
if l1==0{goto e
}
u= *_i32(a,uint32(l1))
j=u
f:if j<=0{h=1
goto b
}
b=i
g:e=0
if l1==e{c=e
goto a
}
if b<0{c=e
goto a
}
v= *_i32(a,uint32(l1))
if v<=b{c=e
goto a
}
w= *_i32(a,uint32(l1)+4)
x= *_i32(a,uint32(w+b<<2))
c=x
a:f= *_i32(a,uint32(c)+4)
d=f+1
h:k=int32(*_u8(a,uint32(d-1)))
l=k-44
if 14<uint32(l){goto c
}
if int32(1)<<(uint(l)%32)&16389==0{goto c
}
y=int32(*_u8(a,uint32(d)))
if y!=0{goto i
}
n=f
j:g=n
k:o=0
p=int32(*_u8(a,uint32(g)))
z=base.B2i32(p==43)
A= *_i32(a,uint32(c)+8)
if p==43{goto l
}
q=o
m:B=Fn19951(m,l0,g+z,4097,A,q)
a=m.M
C=m.ExcPending
if C!=0{goto n
}
if B==0{h=o
goto b
}
r=1
s=b+r
if l1==0{goto o
}
D= *_i32(a,uint32(l1))
t=D
p:if s<t{b=s
goto g
}
h=r
b:return h
d:return 0
e:j= -1
goto f
c:if k==0{g=f
goto k
}
d=d+1
goto h
i:n=d
goto j
l:q= -1
goto m
n:return 0
o:t= -1
goto p
}
func Fn20028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,l,f,d,n,o,g,h,p,q,r,i,s,e int32
var c int32
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=k
if l0!=0{goto c
}
d:f=0
e:d=Fn17080(m,l0,b+12,l2,24363748)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if d==0{goto f
}
o= *_i32(a,uint32(l1))
g= *_i32(a,uint32(b)+12)
h=o-g+l2
if 0<h{goto g
}
i=g
h: *_i32(a,uint32(l1))=i
c=d
a:m.G0=b+16
return c
c:l= *_i32(a,uint32(l0))
if l!=0{f=1
goto e
}
goto d
b:return 0
f:c=0
goto a
i:if f!=0{goto j
}
Fn17094(m,d,24363748)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
e=0
if l0==e{c=e
goto a
}
*_i32(a,uint32(l0))=0
c=e
goto a
g:p=Fn17080(m,d+200,b+12,h,24363864)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto i
}
r= *_i32(a,uint32(b)+12)
i=r
goto h
j:c=0
goto a
}
func Fn20418(m*base.Module,l0 int32)int32{a:=m.M
var h,b,i,j,k,f,l,d,n,o,e,p,q,g,r,s int32
var t int32
var c,u,v int64
h=m.G0
b=h-16
m.G0=b
c=0
*_i64(a,uint32(l0)+664)=c
*_i64(a,uint32(l0)+672)=c
*_i32(a,uint32(l0)+688)= -1
i=int32(*_u8(a,uint32(l0)+680))
j=i&252
*_u8(a,uint32(l0)+680)=uint8(j)
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
u= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+4)=u
k= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+12)=k
f=l0+128
l=int32(*_u8(a,uint32(l0)+80))
if l&2!=0{goto a
}
e=0
p=Fn20387(m,f,e,e,b,16,e)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=p
c:r= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(l0)+616)=r
v= *_i64(a,uint32(l0)+296)
*_i64(a,uint32(l0)+620)=v
s=int32(*_u8(a,uint32(l0)+80))
t=s|4
*_u8(a,uint32(l0)+80)=uint8(t)
m.G0=b+16
return g
a:d=0
n=Fn20385(m,f,d,d,b,16,d)
a=m.M
o=m.ExcPending
if o==0{g=n
goto c
}
b:return 0
}
func Fn20509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a,o,g,h,i,j,k,l,f,p,n int32
if 1073741824<=uint32(l3){c=l1
d=l2
e=l3
for{a=1073741824
o=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
g=1
Fn20505(m,d,c,8,a,l0+128,l0+256,l0+384,l0+32,int32(uint32(o)>>(uint(g)%32))&g)
b=m.M
h=c+a
i=d+a
j=e-a
if e<a{c=h
d=i
e=j
continue
}
break
break
}
k=h
l=i
f=j
}else{k=l1
l=l2
f=l3
}
if f!=0{p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
n=1
Fn20505(m,l,k,8,f,l0+128,l0+256,l0+384,l0+32,int32(uint32(p)>>(uint(n)%32))&n)
b=m.M
}else{}
return 1
}
func Fn20598(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,j,f,c,k,g,l,n,h,d,i,o int32
e= *_i32(a,uint32(l0)+112)
b=64-e
if uint32(l2)<=uint32(b){h=l1
d=l2
i=e
}else{if e!=0{j=l0+48
if b!=0{base.MemoryCopy(m,e+j,l1,b)
}else{}
Fn20599(m,l0,j,64)
a=m.M
*_i32(a,uint32(l0)+112)=0
f=l1+b
c=l2-b
}else{f=l1
c=l2
}
if uint32(c)<65{h=f
d=c
i=0
}else{k=c&63
if k!=0{g=k
}else{g=64
}
l=c-g
Fn20599(m,l0,f,l)
a=m.M
n= *_i32(a,uint32(l0)+112)
h=f+l
d=g
i=n
}
}
if d!=0{base.MemoryCopy(m,l0+i+48,h,d)
}else{}
o= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=o+d
return 1
}
func Fn21023(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,d,n,b,o,p,q,r,s,t,u,v,h,w,e int32
var x,i,j,k,f,y,z,g int32
c=0
l=m.G0
d=l-16
m.G0=d
n= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=n
b=Fn20003(m,d+12,l1,c,c,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{g=c
goto b
}
p= *_i32(a,uint32(b))
if p!=1034{goto d
}
r= *_i32(a,uint32(b))
s=Fn18392(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=1034{goto e
}
e=Fn18580(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{f=0
goto c
}
i=0
j= *_i32(a,uint32(e)+80)
*_i32(a,uint32(e)+80)=j+1
if i<j{goto f
}
k=i
g:f=k
c:Fn18570(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f==0{g=c
goto b
}
z= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0))=z
g=f
b:m.G0=d+16
return g
a:return 0
d:Fn18570(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c
goto b
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133819,876,9170248)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,6,219,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
goto c
f:k=e
goto g
}
func Fn21024(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,d,n,b,o,p,q,r,s,t,u,v,h,w,e int32
var x,i,j,k,f,y,z,g int32
c=0
l=m.G0
d=l-16
m.G0=d
n= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=n
b=Fn20003(m,d+12,l1,c,c,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{g=c
goto b
}
p= *_i32(a,uint32(b))
if p!=1035{goto d
}
r= *_i32(a,uint32(b))
s=Fn18392(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=1035{goto e
}
e=Fn18580(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{f=0
goto c
}
i=0
j= *_i32(a,uint32(e)+80)
*_i32(a,uint32(e)+80)=j+1
if i<j{goto f
}
k=i
g:f=k
c:Fn18570(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f==0{g=c
goto b
}
z= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0))=z
g=f
b:m.G0=d+16
return g
a:return 0
d:Fn18570(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c
goto b
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133819,876,9170248)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,6,219,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
goto c
f:k=e
goto g
}
func Fn21026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,d,n,b,o,p,q,r,s,t,u,v,h,w,e int32
var x,i,j,k,f,y,z,g int32
c=0
l=m.G0
d=l-16
m.G0=d
n= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=n
b=Fn20003(m,d+12,l1,c,c,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{g=c
goto b
}
p= *_i32(a,uint32(b))
if p!=1088{goto d
}
r= *_i32(a,uint32(b))
s=Fn18392(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=1088{goto e
}
e=Fn18580(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{f=0
goto c
}
i=0
j= *_i32(a,uint32(e)+80)
*_i32(a,uint32(e)+80)=j+1
if i<j{goto f
}
k=i
g:f=k
c:Fn18570(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if f==0{g=c
goto b
}
z= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0))=z
g=f
b:m.G0=d+16
return g
a:return 0
d:Fn18570(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=c
goto b
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133819,876,9170248)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,6,219,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
goto c
f:k=e
goto g
}
func Fn21499(m*base.Module,l0 int32)int32{a:=m.M
var b,j,k,c,e,l,n,f,o,d,g,p,q,h,r,s int32
var t,i,u int32
var v int64
b=Fn18827(m,12,9129375,163)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c:v= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=v
k= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=k
c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
e= *_i32(a,uint32(c)+80)
*_i32(a,uint32(c)+80)=e+1
if 0<e{goto b
}
Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9129375,169,8425268)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,57,786691,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=170
e:Fn18829(m,b,9129375,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
b:d= *_i32(a,uint32(b)+8)
if d==0{goto f
}
g= *_i32(a,uint32(d)+80)
*_i32(a,uint32(d)+80)=g+1
if 0<g{goto g
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9129375,175,8425268)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
Fn17930(m,57,786691,h,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+4)
Fn18343(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=177
goto e
f:return b
g:return b
}
func Fn21648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,j,k,b,l,n,o,p,c,q,d,r,s,e int32
var t,u,v,w,x,y,z,f int32
g=Fn21649(m,l0,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
f=0
c:return f
a:return 0
b:i= *_i32(a,uint32(l0)+16)
if i==0{goto d
}
n= *_i32(a,uint32(l0)+4)
if n!=0{goto e
}
d= *_i32(a,uint32(l0+8))
if d==0{goto f
}
u= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+24)
x= *_i32(a,uint32(l0)+28)
y=Fn21643(m,d,u,v,w,x,1,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
goto c
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9130650,579,8877702)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=0
Fn17930(m,57,132,b,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9130650,584,8877702)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=0
Fn17930(m,57,136,c,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9130650,591,8877702)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,57,129,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
}
func Fn21914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,w,j,b,x,k,y,z,A,B,l,C,D,E,n,c int32
var e,F,f,G,o,p,H,q,I,d,g,J,h,K,r,s int32
var L,t,u,v int32
i=0
if l0==i{goto c
}
w= *_i32(a,uint32(l0)+4)
j=w
d:b=Fn20906(m,j,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto e
}
v=i
f:return v
c:j=0
goto d
a:return 0
e:k=Fn22821(m,l0,8915922,8773743)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn22822(m,l0,9072221)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+52)
if z!=0{goto g
}
l=0
h: *_i32(a,uint32(b)+52)=B&-9|l
C=Fn22822(m,l0,9072183)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+52)
if C!=0{goto i
}
n=0
j: *_i32(a,uint32(b)+52)=E&-5|n
c=k
e=8773743
k:F=int32(*_i8(a,uint32(c)))
f=Fn18778(m,F)
a=m.M
G=int32(*_i8(a,uint32(e)))
o=Fn18778(m,G)
a=m.M
if f!=o{q=o
goto l
}
p=1
H=int32(*_u8(a,uint32(c)))
if H!=0{c=c+p
e=e+p
goto k
}
q=f
l:if f-q==0{goto m
}
d=k
g=9023392
n:J=int32(*_i8(a,uint32(d)))
h=Fn18778(m,J)
a=m.M
K=int32(*_i8(a,uint32(g)))
r=Fn18778(m,K)
a=m.M
if h!=r{t=r
goto o
}
s=1
L=int32(*_u8(a,uint32(d)))
if L!=0{d=d+s
g=g+s
goto n
}
t=h
o:u= *_i32(a,uint32(b)+52)
if h-t==0{goto p
}
*_i32(a,uint32(b)+52)=u& -4
b:v=b
goto f
g:l=8
goto h
i:n=4
goto j
m:I= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=I|1
goto b
p: *_i32(a,uint32(b)+52)=u|2
goto b
}
func Fn22005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,j,k,l,c,n,o,p,g,h,q,i,r,s,t,u int32
var v,w,x,y,z,f,A,B,C,D,d,E,e,F int32
b=0
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
m.G0=l-32
if l1&3==0{e=b
goto c
}
if l0==0{e=b
goto c
}
c=Fn18877(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{e=b
goto c
}
o= *_i32(a,uint32(l0)+128)
if o==0{d=b
goto b
}
if l1&1==0{goto d
}
p= *_i32(a,uint32(l0)+140)
if p!=0{goto g
}
g=0
h:if g==0{goto d
}
h=0
q= *_i32(a,uint32(l0)+140)
if q!=0{goto i
}
i=h
j:r= *_i32(a,uint32(l0)+144)
s= *_i32(a,uint32(r)+12)
t=Fn18890(m,c,h,8438167,i,s<<2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=1{d=b
goto b
}
d:if l1&2!=0{goto k
}
e:f=Fn18887(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{d=b
goto b
}
B=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,f,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18936(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=B
b:Fn18878(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=d
c:F=m.G0
m.G0=F+32
return e
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:g=l0
goto h
i:i=l0
goto j
k:v= *_i32(a,uint32(l0)+128)
w= *_i32(a,uint32(l0)+144)
x= *_i32(a,uint32(w)+12)
y=Fn18890(m,c,0,9137268,v,x<<1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=b
goto b
}
goto e
goto e
}
func Fn22134(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,p,d,e,f,g,q,h,i,r,s,t,u,j,k int32
var v,l,n,w,x,y,o,z int32
b= *_i32(a,uint32(l0)+24)
if b==0{goto c
}
h= *_i32(a,uint32(l0)+52)
if h==0{goto b
}
i= *_i32(a,uint32(l0)+32)
if i!=0{goto d
}
j=h
k=b
e:m.T0[j].(func(*base.Module,int32,int32,int32))(m,k,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l= *_i32(a,uint32(l0)+24)
if l==0{goto b
}
n= *_i32(a,uint32(l0)+36)
if n==0{goto b
}
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:return
c:c= *_i32(a,uint32(l0)+4)
if c==0{goto f
}
p= *_i32(a,uint32(c))
d=p
g:e= *(*int32)(unsafe.Add(a,_consts[198]))
if e==0{goto h
}
g=e
i:m.T0[g].(func(*base.Module,int32,int32,int32))(m,d,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j:return
f:d=0
goto g
h:f= *(*int32)(unsafe.Add(a,_consts[199]))
if f==0{goto j
}
g=f
goto i
a:return
k:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9130260,70,8485764)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=0
Fn17930(m,57,182,o,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
d:r=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto k
}
t= *_i32(a,uint32(l0)+52)
u= *_i32(a,uint32(l0)+24)
j=t
k=u
goto e
}
func Fn22205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,i,j,k,c,d,l,b,n,o,p,e,q,f,r,s int32
var t,u,v,g,w int32
h= *_i32(a,uint32(l0)+4)
if h!=1{goto c
}
b=Fn19292(m,l3,1,l2,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto d
}
f=Fn22225(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{goto b
}
s=Fn19301(m,b,l5,l6)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
v= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
if g==0{goto b
}
base.MemoryCopy(m,l1,v,g)
b:Fn19293(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return base.B2i32(f!=0)
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9132964,103,8892912)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
if k==2{goto f
}
c=193
g:d=0
Fn17930(m,57,c,d,d)
a=m.M
l=m.ExcPending
if l==0{return 0
}
a:return 0
f:c=192
goto g
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9132964,109,8892912)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,57,524324,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
e:Fn19293(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
}
func Fn22380(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,b,i,d,e,f,j,p,g,k,l,n,q,r,s int32
var t,u,h int32
c=0
o=m.G0
b=o-16
m.G0=b
if l0==c{h=c
goto b
}
*_i64(a,uint32(b)+8)=0
if l1==0{goto c
}
i= *_i32(a,uint32(l1))
if i==0{goto c
}
d=l1
e=i
f=c
j=c
d:p=Fn37990(m,8847667,e)
a=m.M
if p!=0{goto e
}
if f!=0{goto f
}
g=d
k=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
e=n
f=k
j=g
goto d
}
*_i32(a,uint32(b)+8)=g
c:q=Fn22376(m,l0,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=q
b:m.G0=b+16
return h
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9111368,148,8672193)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
goto b
e:g=j
k=f
goto g
a:return 0
}
func Fn23018(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var e,f,n,g,h,o,b,d,p,i,j,k,q,r,s,l int32
var t,u,c float64
var v int64
e=24564760
if l0==0{b=e
goto b
}
f= *_i32(a,uint32(l0)+120)
if f==0{goto c
}
n=int32(*_u16(a,uint32(l0)+144))
if uint32(n)<=uint32(l1){goto c
}
b=f+l1*40
b:d=int32(*_u16(a,uint32(b)+16))
if d&8!=0{goto f
}
if d&36!=0{goto g
}
if d&18==0{c=float64(0)
goto a
}
u=Fn22865(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
c=u
a:if l0!=0{goto h
}
i:return c
c:g= *_i32(a,uint32(l0))
h=25
*_i32(a,uint32(g)+64)=h
Fn22921(m,g,h)
a=m.M
o=m.ExcPending
if o==0{b=e
goto b
}
d:return float64(0)
f:t= *_f64(a,uint32(b))
c=t
goto a
g:v= *_i64(a,uint32(b))
c=base.F64_convert_i64_s(v)
goto a
h:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+36)
if j==0{goto j
}
e:r=Fn22912(m,i,j)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
l=r
k: *_i32(a,uint32(l0)+36)=l
goto i
j:k=0
q=int32(*_u8(a,uint32(i)+87))
if q==k{l=k
goto k
}
goto e
goto e
}
func Fn23222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,j,d,k,e,l,n,o,c,f,p,q int32
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l3))
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+80)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,l0,l2,b+24)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=int32(*_u16(a,uint32(b)+40))
k= *_i32(a,uint32(b)+36)
if uint32(k)<=uint32(d){goto a
}
e= *_i32(a,uint32(l1)+60)
if uint32(e)<=uint32(l2){goto c
}
if uint32(l2+d)<=uint32(e){goto c
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=74816
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(l3))=11
a:m.G0=b+48
return
b:return
c:n= *_i32(a,uint32(l0)+52)
o=int32(*_u16(a,uint32(b)+42))
c= *_i32(a,uint32(l2+o-4))
f=8
p= *_i32(a,uint32(l0)+4)
Fn23220(m,n,int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c,f),3,p,l3)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
goto a
}
func Fn23328(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,e,o,f,p,g,q,b,r,s,c,h,t,u,i,j int32
var v,k,w,l,x,y,z,A,d int32
n= *_i32(a,uint32(l2))
if n!=0{goto b
}
e= *_i32(a,uint32(l1)+56)
o= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l0)+52)
p= *_i32(a,uint32(f)+40)
g= *_i32(a,uint32(l0)+56)
q=int32(*_u8(a,uint32(l0)+9))
b=g+q
r=int32(*_u8(a,uint32(b)+5))
s=int32(*_u8(a,uint32(b)+6))
c=r<<8|s
h=p-c
if h!=0{goto d
}
e:t=int32(*_u16(a,uint32(l0)+18))
u=int32(*_u16(a,uint32(l0)+24))
i=t+u<<1
if i!=0{goto f
}
g:v=0
*_u8(a,uint32(l1))=uint8(v)
k=Fn23221(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k!=0{d=k
goto c
}
l=Fn23301(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l!=0{d=l
goto c
}
y=int32(*_u8(a,uint32(f)+17))
if y==0{goto b
}
z=Fn23219(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
c: *_i32(a,uint32(l2))=d
b:return
d:base.MemoryCopy(m,e+c,c+g,h)
goto e
f:if o==1{goto h
}
j=0
i:base.MemoryCopy(m,e+j,b,i)
goto g
h:j=100
goto i
a:return
}
func Fn23441(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,d,b,r,k,i,s,e,f,g,l,n,t,o,p int32
var q,u,h int32
c=0
if l1==c{h=c
goto a
}
j= *_i32(a,uint32(l1))
if j==0{h=c
goto a
}
d= *_i32(a,uint32(l1)+4)
b=Fn22872(m,l0,base.I64_extend_i32_u(d)+1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{h=c
goto a
}
if d!=0{goto c
}
d:k=0
*_u8(a,uint32(d+b))=uint8(k)
i=int32(*_u8(a,uint32(b)))
s=int32(*_i8(a,uint32(i)+uint32(_consts[200])))
if s<k{goto e
}
f:h=b
a:return h
b:return 0
c:base.MemoryCopy(m,b,j,d)
goto d
e:if i==91{goto g
}
e=i
h:f=1
g=b
i:l=int32(*_u8(a,uint32(f+b)))
if e==l{goto j
}
o=l
p=f
k: *_u8(a,uint32(g))=uint8(o)
q=1
f=p+q
g=g+q
goto i
g:e=93
goto h
l:u=0
*_u8(a,uint32(g))=uint8(u)
goto f
j:n=f+1
t=int32(*_u8(a,uint32(b+n)))
if t!=e{goto l
}
o=e
p=n
goto k
}
func Fn23509(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,h,i,j,k,f,l,n,o,b,g,d int32
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=e<<1
c=e<<5|8
h= *_i32(a,uint32(l0)+356)
if uint32(h)<=uint32(l1){goto a
}
i= *_i32(a,uint32(l0)+348)
if uint32(i)<=uint32(l1){goto f
}
j= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(j){goto a
}
k=int32(*_u16(a,uint32(l0)+310))
if uint32(c)<=uint32(k){goto c
}
a:f=Fn22873(m,l0,l1,base.I64_extend_i32_u(c))
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if f!=0{b=f
goto d
}
Fn23061(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l2!=0{goto g
}
e:return 0
d:g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
d=b+g<<4
*_i32(a,uint32(d+20))=0
*_i64(a,uint32(d+12))=0
*_i32(a,uint32(d+8))=l2
return b
c:b=l1
goto d
f:if 129<=uint32(c){goto a
}
goto c
b:return 0
g:Fn22853(m,l0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto e
goto e
}
func Fn23654(m*base.Module,l0 int32)int32{a:=m.M
var D,E,F,f,b,G,H,I,g,J,h,K,i,q,r,s int32
var t,j,d,L,c,N,O,P,k,Q,l,R,n,u,v,w int32
var x,o,e,S,y,z,A,B,p,C,T int32
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
m.G0=F-32
f=int32(*_u8(a,uint32(l0)))
if 1<uint32((f-43)&255){p=l0
goto a
}
b= *_i32(a,uint32(l0)+16)
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
m.G0=I-32
g=int32(*_u8(a,uint32(b)))
if 1<uint32((g-43)&255){j=b
goto b
}
J= *_i32(a,uint32(b)+16)
h=Fn23654(m,J)
a=m.M
K= *_i32(a,uint32(b)+12)
i=Fn23654(m,K)
a=m.M
q= *_i32(a,uint32(i)+4)
if q&268435457!=268435456{goto f
}
g:if g==44{goto h
}
s=i
i:d=s
j:L=m.G0
m.G0=L+32
c= *_i32(a,uint32(l0)+12)
N=m.G0
O=m.G4
if N-O<65536{goto k
}
P=m.G0
m.G0=P-32
k=int32(*_u8(a,uint32(c)))
if 1<uint32((k-43)&255){o=c
goto c
}
Q= *_i32(a,uint32(c)+16)
l=Fn23654(m,Q)
a=m.M
R= *_i32(a,uint32(c)+12)
n=Fn23654(m,R)
a=m.M
u= *_i32(a,uint32(n)+4)
if u&268435457!=268435456{goto l
}
m:if k==44{goto n
}
w=n
o:e=w
p:S=m.G0
m.G0=S+32
y= *_i32(a,uint32(e)+4)
if y&268435457!=268435456{goto q
}
r:if f==44{goto s
}
A=e
t:C=A
u:T=m.G0
m.G0=T+32
return C
d:base.Wasm_trap_unreachable()
for{}
a:C=p
goto u
e:base.Wasm_trap_unreachable()
for{}
b:d=j
goto j
v:if base.B2i32(q&536870913!=536870912)&base.B2i32(r&268435457!=268435456)!=0{j=b
goto b
}
if g==44{goto w
}
t=h
x:j=t
goto b
f:r= *_i32(a,uint32(h)+4)
if r&536870913!=536870912{goto v
}
goto g
h:s=h
goto i
w:t=i
goto x
y:if base.B2i32(y&536870913!=536870912)&base.B2i32(z&268435457!=268435456)!=0{p=l0
goto a
}
if f==44{goto z
}
B=d
A:p=B
goto a
k:base.Wasm_trap_unreachable()
for{}
c:e=o
goto p
B:if base.B2i32(u&536870913!=536870912)&base.B2i32(v&268435457!=268435456)!=0{o=c
goto c
}
if k==44{goto C
}
x=l
D:o=x
goto c
l:v= *_i32(a,uint32(l)+4)
if v&536870913!=536870912{goto B
}
goto m
n:w=l
goto o
C:x=n
goto D
q:z= *_i32(a,uint32(d)+4)
if z&536870913!=536870912{goto y
}
goto r
s:A=d
goto t
z:B=e
goto A
}
func Fn23673(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,c,q,j,d,k,l,f,r,g,s,t,u,v,e int32
var h,n,w,i int32
var o int64
b=0
if l1==b{i=b
goto b
}
p= *_i32(a,uint32(l1))
c=Fn22872(m,l0,base.I64_extend_i32_u(p<<2+4))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{i=b
goto b
}
j= *_i32(a,uint32(l1))
*_i32(a,uint32(c))=j
if 0<j{goto d
}
e:i=c
b:return i
a:return 0
d:d=4
k=b
f:l=0
f= *_i32(a,uint32(l1+d))
if f==l{h=l
goto c
}
r=Fn37997(m,f)
a=m.M
g=r+1
o=base.I64_extend_i32_u(g)
if l0!=0{goto g
}
u=Fn22859(m,o)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=u
h:if e==0{h=0
goto c
}
if g!=0{goto i
}
j:h=e
c: *_i32(a,uint32(d+c))=h
n=k+1
w= *_i32(a,uint32(l1))
if n<w{d=d+4
k=n
goto f
}
goto e
g:s=Fn22872(m,l0,o)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=s
goto h
i:base.MemoryCopy(m,e,f,g)
goto j
}
func Fn23681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,c,g,p,d,h,q,i,j,r,s,e,t,f,u int32
var v int32
var k,l,n int64
o=int32(*_u8(a,uint32(l1)))
switch o-168{case 0,2:goto d
default:}
a:return 0
d:b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(b)+4)
if c==0{goto b
}
g= *_i32(a,uint32(c))
if g<=0{goto b
}
p= *_i32(a,uint32(l1)+28)
d=c+24
h=g
e:q= *_i32(a,uint32(d))
if p==q{goto f
}
i=h-1
if i!=0{d=d+48
h=i
goto e
}
b:j=2
k= *_i64(a,uint32(b)+8)
if k<=0{f=j
goto c
}
r= *_i32(a,uint32(l1)+28)
s= *_i32(a,uint32(b)+16)
e=s
l=k
g:t= *_i32(a,uint32(e))
if t==r{goto a
}
n=l-1
if n!=0{e=e+4
l=n
goto g
}
f=j
c:u=int32(*_u16(a,uint32(l0)+20))
v=u|f
*_u16(a,uint32(l0)+20)=uint16(v)
goto a
f:f=1
goto c
}
func Fn23705(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,k,l,n,d,b,e,o,p,f,g,h,i,q,r,s int32
var t,j,u int32
_=q
c=l2
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
if l1==0{goto a
}
d=l1
d:b=d
e:e= *_i32(a,uint32(b)+4)
if e&532480==0{goto f
}
if e&524288!=0{goto g
}
f=int32(*_u8(a,uint32(b)))
if f!=114{i=f
goto b
}
g=b+12
h:h= *_i32(a,uint32(g))
if h!=0{b=h
goto e
}
a: *_u8(a,uint32(l0)+8)=uint8(c)
i:u=m.G0
m.G0=u+32
return
c:base.Wasm_trap_unreachable()
for{}
j:goto a
k: *_u8(a,uint32(l0)+8)=uint8(c)
if c!=i&255{goto l
}
s= *_i32(a,uint32(b)+12)
Fn23705(m,l0,s,c)
a=m.M
t=m.ExcPending
if t!=0{goto m
}
j= *_i32(a,uint32(b)+16)
if j!=0{d=j
goto d
}
goto j
b:goto k
f:o=int32(*_u8(a,uint32(b)))
i=o
goto b
g:p= *_i32(a,uint32(b)+20)
g=p+8
goto h
l:q=Fn23706(m,l0,d,0)
a=m.M
r=m.ExcPending
if r==0{goto i
}
m:return
}
func Fn23791(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,g,d,h,c,i,j,k,l,n,o,e,p,q int32
b=int32(*_u8(a,uint32(l1)+20))
if b!=0{goto c
}
k=int32(*_u8(a,uint32(l1)+21))
if k&4!=0{goto d
}
e=0
Fn22991(m,l0,9844351,e,1,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e:Fn22869(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
c: *_i32(a,uint32(l0)+20)=b
f= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(f)+16))
if g&1==0{goto e
}
switch b-100{case 0:c=8953370
goto b
case 1:goto f
default:}
d=8646069
if 28<uint32(b){c=d
goto b
}
if int32(1)<<(uint(b)%32)&21037060!=0{c=d
goto b
}
h= *_i32(a,uint32(b<<2)+uint32(_consts[201]))
c=h
b:Fn22991(m,l0,c,-1,1,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn22869(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:c=8953956
goto b
a:return
d:l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1)+16)
Fn22991(m,l0,l,n,1,15567)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
}
func Fn23816(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,e,l,n,h,o,p,q,i,c,d,j,k,r,s int32
var t,u,f,v int32
g=0
b= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(b)+16))
if e&2==g{goto d
}
l=int32(*_u8(a,uint32(b)+18))
if l!=1{goto d
}
n= *_i32(a,uint32(b)+12)
c=b
d=n
a:j=int32(*_u16(a,uint32(c)+16))
k=514
if j&k!=k{goto e
}
r=int32(*_u8(a,uint32(c)+18))
if r!=1{goto e
}
s= *_i32(a,uint32(c)+8)
f=s
f:if f==0{goto b
}
Fn23815(m,l0,l1-1,l2+4,d,f)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b:return
d:if e&16!=0{goto g
}
if e&1!=0{c=b
d=g
goto a
}
p=Fn22983(m,b,1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
i= *_i32(a,uint32(l2))
if i==0{goto b
}
c=i
d=p
goto a
g:h= *_i32(a,uint32(b)+12)
if e&1024==0{c=b
d=h
goto a
}
o= *_i32(a,uint32(b))
c=b
d=o+h
goto a
c:return
e:if j&1!=0{goto b
}
t=Fn22866(m,c,1)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
f=t
goto f
}
func Fn23930(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,c,h,d,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_,_=j,q,s
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-16
m.G0=b
if l1<=0{goto b
}
if l1&1==0{goto d
}
Fn23920(m,l0,l1,l2,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(b))=8995438
c=Fn22877(m,8536932,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=1
*_i32(a,uint32(l0)+20)=d
i= *_i32(a,uint32(l0))
j=Fn22917(m,i,c,-1,d,-1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[202]))
if l!=0{goto e
}
f:u= *(*int32)(unsafe.Add(a,_consts[203]))
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
e:n= *(*int32)(unsafe.Add(a,_consts[204]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=28166848
r= *(*int32)(unsafe.Add(a,_consts[205]))
*(*int32)(unsafe.Add(a,_consts[205]))=r-o
s=28166884
t= *(*int32)(unsafe.Add(a,_consts[206]))
*(*int32)(unsafe.Add(a,_consts[206]))=t-1
goto f
}
func Fn23960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,c,h,d,e,f,i,p,q,j,k,l,b,r,s,n int32
var o int32
if l1!=0{goto c
}
l= *_i32(a,uint32(l0)+48)
if l==0{goto a
}
b=l
d:r= *_i32(a,uint32(b)+8)
if r!=0{goto e
}
n=b
f: *_i32(a,uint32(l2))=n
*_i32(a,uint32(l3))=b+24
return 0
a:o=0
*_i32(a,uint32(l3))=o
*_i32(a,uint32(l2))=o
return 1
c:g= *_i32(a,uint32(l0)+44)
if g==0{goto a
}
c=g
g:h= *_i32(a,uint32(c))
if h==0{goto b
}
d=h
e=l1
h:f=int32(*_u8(a,uint32(e)))
i=int32(*_u8(a,uint32(d)))
if f==i{goto i
}
p=int32(*_u8(a,uint32(f)+uint32(_consts[207])))
q=int32(*_u8(a,uint32(i)+uint32(_consts[207])))
if p!=q{goto b
}
j:j=1
d=d+j
e=e+j
goto h
b:k= *_i32(a,uint32(c)+44)
if k!=0{c=k
goto g
}
goto a
i:if f!=0{goto j
}
b=c
goto d
e:s= *_i32(a,uint32(b)+4)
n=s
goto f
}
func Fn24062(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,j,k,c,l,e,n,f,o,p,q,r,s int32
var d int32
g=m.G0
b=g-112
m.G0=b
*_i32(a,uint32(b)+4)=l2
h= *_i32(a,uint32(l0)+8)
if h==0{goto d
}
e:m.G0=b+112
return
d:i= *_i32(a,uint32(b)+4)
j=Fn22857(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{d=0
goto c
}
c=0
*_u16(a,uint32(b)+28)=uint16(c)
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,i)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto b
}
n= *_i32(a,uint32(b)+24)
f=0
*_u8(a,uint32(e+n))=uint8(f)
o= *_i32(a,uint32(b)+20)
if o==f{goto b
}
p=int32(*_u8(a,uint32(b)+29))
if p&4!=0{goto b
}
q=Fn22875(m,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
c: *_i32(a,uint32(l0)+8)=1
*_i32(a,uint32(l0)+4)=d
goto e
a:return
b:s= *_i32(a,uint32(b)+12)
d=s
goto c
}
func Fn24353(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,g,c,h,d,i,j,k,l,n,e,o,p,q,r int32
var s,t,u int32
_=s
f=m.G0
b=f-1040
m.G0=b
g=int32(*_u8(a,uint32(l0)+17))
if g&1==0{goto a
}
c= *_i32(a,uint32(l0)+8)
if l1==0{goto b
}
h=int32(*_u8(a,uint32(l1)+1075))
if h&64==0{goto b
}
d= *_i32(a,uint32(l1)+2064)
if d!=0{goto d
}
e:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+8)
if k<=0{goto b
}
l= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b))=l
Fn24491(m,l1,l0,9094107,b)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
b:e= *_i32(a,uint32(c)+160)
if e== -1{goto a
}
o=int32(*_u8(a,uint32(c)+316))
if o!=3{goto a
}
p=Fn25402(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if p<0{goto a
}
r= *_i32(a,uint32(c)+160)
s=Fn14031(m,r,b+16,1024,0)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
a:u=1
*_u8(a,uint32(l2))=uint8(u)
m.G0=b+1040
return 0
d:i= *_i32(a,uint32(d)+4)
if i<=0{goto b
}
goto e
c:return 0
}
func Fn24365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,d,g,r,h,s,i,j,k,t,l,n,u,v,o,e int32
var f,p,b,c int32
_=u
q=m.G0
d=q-16
m.G0=d
g=1
r=int32(*_u16(a,uint32(l0)))
switch r-g{case 0:goto d
case 1:goto e
case 2:goto f
default:f=g
}
c:p=0
*_u8(a,uint32(l2))=uint8(p)
b=f
c=p
a: *_u16(a,uint32(l3))=uint16(c)
m.G0=d+16
return b
f:if 3<=uint32(l1){goto g
}
e=0
*_u8(a,uint32(l2))=uint8(e)
b=e
c=e
goto a
e:k=Fn25400(m,2,l0+8,l2,46)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if k!=0{f=k
goto c
}
l=int32(*_u16(a,uint32(l0)+2))
n=8
b=0
c=(l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32)))&65535
goto a
d:h=Fn25400(m,1,l0+4,l2,46)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if h!=0{f=h
goto c
}
i=int32(*_u16(a,uint32(l0)+2))
j=8
b=0
c=(i<<(uint(j)%32)|int32(uint32(i)>>(uint(j)%32)))&65535
goto a
b:return 0
g: *_i32(a,uint32(d))=l0+2
u=Fn24725(m,l2,46,8635152,d)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
o=0
b=o
c=o
goto a
}
func Fn24608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,b,g,j,k,l,n,o,p,e,q,r,s,f,t int32
var u,h,d int32
i=m.G0
c=i-16
m.G0=c
b= *_i32(a,uint32(l4)+8)
g= *_i32(a,uint32(b)+4)
j=int32(*_u8(a,uint32(l4)+17))
if j&1==0{goto c
}
n= *_i32(a,uint32(l4)+4)
o=Fn24306(m,n,g,b+40,l1,l2,c+12)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
e=o
d:if e!=0{goto e
}
f= *_i32(a,uint32(c)+12)
if f==0{goto f
}
if f<0{goto g
}
h=f
h:d=h
a:m.G0=c+16
return d
c:k=Fn24281(m,b+40,l1,l2,c+12)
a=m.M
l=m.ExcPending
if l==0{e=k
goto d
}
b:return 0
e:if e==81{goto i
}
Fn24486(m,g,9147739,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d= -902
goto a
i:q=int32(*_u8(a,uint32(b)+144))
r=q|64
*_u8(a,uint32(b)+144)=uint8(r)
d= -504
goto a
f:t=int32(*_u8(a,uint32(b)+144))
u=t|64
*_u8(a,uint32(b)+144)=uint8(u)
d= -504
goto a
g:h= -902
goto h
}
func Fn24860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,h,i,e,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,d int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+16)
c=Fn25192(m,g,8746198)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{d=0
goto c
}
i=int32(*_u8(a,uint32(l0)+1075))
if i&64==0{goto b
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto d
}
l= *(*int32)(unsafe.Add(a,_consts[208]))
if l<=0{goto b
}
e:n=int32(*_u8(a,uint32(c)+152))
o= *_i32(a,uint32(n<<2)+uint32(_consts[209]))
*_i32(a,uint32(b))=o
Fn24498(m,l0,9551950,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:q=int32(*_u8(a,uint32(c)+152))
if q==0{goto f
}
v=Fn24835(m,l0,c,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
c:m.G0=b+16
return d
a:return 0
d:j= *_i32(a,uint32(e)+4)
if j<=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[208]))
if 0<k{goto e
}
goto b
f:r= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(r)+216)
t=Fn24996(m,l0,l1,s,1,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto c
}
func Fn24876(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,g,d,h,e,i,j,k,l,n,o int32
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+16)=9310080
c=Fn24833(m,l0,l1,8635152,b+16)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if c==0{goto c
}
d:m.G0=b+32
return c
b:return 0
c:if l0==0{goto a
}
d=int32(*_u8(a,uint32(l1)+152))
if d==9{goto a
}
h=int32(*_u8(a,uint32(l0)+1075))
if h&64==0{goto a
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto e
}
k= *(*int32)(unsafe.Add(a,_consts[208]))
if k<=0{goto a
}
f: *_i32(a,uint32(b)+4)=9310080
l= *_i32(a,uint32(d<<2)+uint32(_consts[209]))
*_i32(a,uint32(b))=l
Fn24498(m,l0,9158798,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:o=9
*_u8(a,uint32(l1)+152)=uint8(o)
goto d
e:i= *_i32(a,uint32(e)+4)
if i<=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[208]))
if 0<j{goto f
}
goto a
goto a
}
func Fn24936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,b int32
c=Fn25192(m,l1,8746280)
a=m.M
d=m.ExcPending
if d!=0{goto e
}
if c!=0{goto f
}
g:return 1
e:return 0
f:if uint32(l3)<4{goto c
}
e= *_i32(a,uint32(l2))
if e!=1381123373{goto c
}
b=45
b: *_i32(a,uint32(l4))=b
goto g
c:f= *_i32(a,uint32(c)+88)
if f==2{goto h
}
if 3<=uint32(l3){goto i
}
if l3!=0{goto d
}
return 0
a:b=42
goto b
h:switch l3-2{case 0:case 1:goto j
default:goto a
}
i=int32(*_u8(a,uint32(l2)))
if i!=46{goto a
}
j=int32(*_u8(a,uint32(l2)+1))
if j!=10{goto a
}
b=43
goto b
j:g=int32(*_u8(a,uint32(l2)))
if g!=46{goto a
}
h=int32(*_u8(a,uint32(l2)+1))
if h!=13{goto a
}
b=43
goto b
d:n=int32(*_u8(a,uint32(l2)))
if n==43{goto a
}
return 0
i:k=int32(*_u16(a,uint32(l2)))
l=int32(*_u8(a,uint32(l2+2)))
if k^20267|(l^75)!=0{goto d
}
b=43
goto b
}
func Fn25159(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,j,f,a,g,k,l,h,i,n,o,p,c,d int32
var s,q,r int64
e=0
j= -1
f=l1+1
a=int32(uint32(f)>>6)
g= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if uint32(g)<=uint32(a){c=j
d=e
goto a
}
k= *(*int32)(unsafe.Add(b,uint32(l0)))
s= *(*int64)(unsafe.Add(b,uint32(k+a<<3)))
q=int64(uint64(s)>>(uint(base.I64_extend_i32_u(f))%64))
if q==0{goto b
}
p=f+base.I32_wrap_i64(base.I64_ctz(q))
c:c=p
d=1
a: *(*int32)(unsafe.Add(b,uint32(l2)))=c
return d
d:h=a<<3+k+8
i=l<<6
n=l+g
e:r= *(*int64)(unsafe.Add(b,uint32(h)))
if r==0{goto f
}
p=base.I32_wrap_i64(base.I64_ctz(r))-i
goto c
b:if a==g-1{c=j
d=e
goto a
}
l=a^ -1
goto d
f:o=n-1
if o!=0{h=h+8
i=i+ -64
n=o
goto e
}
c= -1
d=e
goto a
}
func Fn25353(m*base.Module,l0 int32){a:=m.M
var A,f,g,h,p,d,B,C,q,D,j,E,F,b,c,G int32
var H,I,J,K,k,i,r,s,L,N,O,t,u,v,w,l int32
var x,n,o,y,e,z int32
_=G
A=m.G0
f=A-16
m.G0=f
g= *_i32(a,uint32(l0)+40)
if g!=0{goto i
}
j:p= *_i32(a,uint32(l0)+20)
if p==0{goto a
}
d= *_i32(a,uint32(p)+188)
if d==0{goto a
}
B= *_i32(a,uint32(d))
if B!=922961{q=d
goto c
}
if g==0{b=d
goto d
}
j=d
k:E=int32(*_u8(a,uint32(g)+4))
if E&16==0{b=j
goto d
}
Fn24447(m,l0,4)
a=m.M
F=m.ExcPending
if F!=0{goto e
}
b=j
d:c=b+20
G=Fn37806(m,c)
a=m.M
H=28255056
I= *(*int32)(unsafe.Add(a,_consts[210]))
if I!=H{goto l
}
m: *_i32(a,uint32(b)+44)=28255056
J=int32(*_u8(a,uint32(b)+48))
K=J|1
*_u8(a,uint32(b)+48)=uint8(K)
k=0
i= *_i32(a,uint32(c))
r=i&128
s=i&15
if s==k{n=k
o=k
goto b
}
L=28255056
N= *(*int32)(unsafe.Add(a,_consts[210]))
if N!=L{goto n
}
o:O= *(*int32)(unsafe.Add(a,_consts[211]))
t= *_i32(a,uint32(c)+4)
if O!=t&1073741823{goto f
}
if i&3!=1{goto g
}
u= *_i32(a,uint32(c)+20)
if u==0{goto g
}
*_i32(a,uint32(c)+20)=u-1
a:m.G0=f+16
return
c: *_i32(a,uint32(f))=q
Fn24486(m,l0,9067878,f)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
goto a
p:C= *_i32(a,uint32(h))
if C==922961{j=h
goto k
}
q=h
goto c
i:h= *_i32(a,uint32(g)+160)
if h!=0{goto p
}
goto j
e:return
l:Fn37797(m)
a=m.M
goto m
f:goto a
b:y=b+24
q:e= *_i32(a,uint32(y))
if e==e{goto r
}
z=e
s: *_i32(a,uint32(y))=z
if e!=e{goto q
}
if s==0{goto h
}
if r==0{goto h
}
*_i32(a,uint32(o)+80)=0
h:goto f
n:Fn37797(m)
a=m.M
goto o
g:if r!=0{goto t
}
u:v=t<<1&(i<<29)>>31&2147483647
w= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(c)+16)
*_i32(a,uint32(w))=l
x=28255056
if l==28255128{n=v
o=x
goto b
}
*_i32(a,uint32(l-4))=w
n=v
o=x
goto b
t: *(*int32)(unsafe.Add(a,_consts[212]))=b+36
goto u
r:z=n
goto s
}
func Fn25489(m*base.Module,l0 int32)int32{a:=m.M
var e,c,f,g,h,i,j,k,l,n,o,p,q,r,d,s int32
var t,u,b int32
e=int32(*_u8(a,uint32(l0)+1624))
if e&2!=0{b=0
goto b
}
c=1
f= *_i32(a,uint32(l0)+328)
if f!=0{b=c
goto b
}
g= *_i32(a,uint32(l0)+32)
if g!=0{b=c
goto b
}
h= *_i32(a,uint32(l0)+44)
if h!=0{b=c
goto b
}
i= *_i32(a,uint32(l0+72)+8)
if base.B2i32(i==0)==0{goto a
}
j= *_i32(a,uint32(l0+104)+8)
if base.B2i32(j==0)==0{goto a
}
k= *_i32(a,uint32(l0+136)+8)
if base.B2i32(k==0)==0{goto a
}
l= *_i32(a,uint32(l0+168)+8)
if base.B2i32(l==0)==0{goto a
}
n= *_i32(a,uint32(l0+200)+8)
if base.B2i32(n==0)==0{goto a
}
o= *_i32(a,uint32(l0+232)+8)
if base.B2i32(o==0)==0{goto a
}
p= *_i32(a,uint32(l0+264)+8)
if base.B2i32(p==0)==0{goto a
}
q= *_i32(a,uint32(l0+296)+8)
if q==0{goto c
}
a:r= *_i32(a,uint32(l0)+1516)
if 0<r{b=c
goto b
}
c:d=0
s= *_i32(a,uint32(l0)+56)
if s==d{b=d
goto b
}
t= *_i32(a,uint32(l0)+1548)
u= *_i32(a,uint32(l0)+1432)
b=base.B2i32(uint32(u)<uint32(t))
b:return b
}
func Fn25520(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,y,h,f,i,j,z int64
var A,k,l,n,B,o,C,p,c,D,E,q,r,s,F,d int32
var G,H,I,t,e,u,v,w,b,J,K,L,x int32
g=base.I64_extend_i32_s(l1)
A= *_i32(a,uint32(l0)+24)
if A==0{goto c
}
k= *_i32(a,uint32(l0)+4)
y= *_i64(a,uint32(l0)+16)
h=y^g
f=33
i=(int64(uint64(h)>>(uint(f)%64))^h)* -49064778989728563
j=(int64(uint64(i)>>(uint(f)%64))^i)* -4265267296055464877
l= *_i32(a,uint32(l0)+28)
n=base.I32_wrap_i64(int64(uint64(int64(uint64(j)>>(uint(f)%64))^j)>>(uint(base.I64_extend_i32_u(64-l))%64)))
B= *_i32(a,uint32(k+n<<2))
if B==0{goto c
}
o= -1
C= *_i32(a,uint32(l0))
p=1
c=n
e:z= *_i64(a,uint32(C+c<<3))
if g==z{goto f
}
q=1
r=p+q
s=(c+q)&int32(int64(o<<(uint(l)%32))^int64(o))
F= *_i32(a,uint32(k+s<<2))
if uint32(r)<=uint32(F){p=r
c=s
goto e
}
c:d=0
g:if d==0{goto h
}
G=int32(*_u8(a,uint32(d)+92))
if G&2==0{*_i32(a,uint32(d)+44)=l2
return 0
}
h:if l1&1==0{goto a
}
H=int32(*_u8(a,uint32(l0)+1623))
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+1488)
if uint32(I)<=uint32(l1){goto a
}
t= *_i32(a,uint32(l0)+56)
if t==0{goto d
}
e=t
i:u= *_i32(a,uint32(e)+4)
if l1<=u{goto j
}
v= *_i32(a,uint32(e)+88)
if v!=0{e=v
goto i
}
d:w= *_i32(a,uint32(l0)+44)
if w==0{goto a
}
b=w
k:J=int32(*_u8(a,uint32(b)+8))
if J!=1{goto b
}
K= *_i32(a,uint32(b)+36)
if K!=0{goto b
}
L= *_i32(a,uint32(b)+4)
if L!=l1{goto b
}
*_i32(a,uint32(b)+68)=l2
return 0
f:D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(D+c<<2))
d=E
goto g
a:return-501
j:if l1<u{goto d
}
*_i32(a,uint32(e)+68)=l2
return 0
b:x= *_i32(a,uint32(b)+88)
if x!=0{b=x
goto k
}
goto a
goto a
}
func Fn25669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,k,l,c,n,b,o,e,f,p,q,r,s,g,h,t int32
var u,v,w,x,i,d int32
_=w
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l0)+4)
b=m.T0[n].(func(*base.Module,int32,int32)int32)(m,140,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{d= -6
goto b
}
*_i32(a,uint32(b))=l6
e= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+4)=e
f=b+8
p=Fn25614(m,f,e,l2,l4,l6)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
g=1
*_i32(a,uint32(l3))=g
*_i32(a,uint32(l7))=b
*_i32(a,uint32(l5))=g
h= -1536
e:t= *_i32(a,uint32(b)+4)
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(l1)+8)
w=Fn25615(m,f,t,u,c+8,v,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=h+8
if i!=0{h=i
goto e
}
d=0
b:m.G0=c+16
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:r= *_i32(a,uint32(l0)+12)
m.T0[r].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= -1
goto b
}
func Fn25688(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,c,k,d,l,n,o,p,q,e,r int32
var s,t int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l1)+472)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l1)+468)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l1)+456)
if d!=0{goto g
}
h: *_i32(a,uint32(l1))=0
o= *_i32(a,uint32(l1)+24)
if o!=0{goto i
}
j:t=m.G0
m.G0=t+32
return
b:base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(l0)+12)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l1)+472)=0
goto d
}
a:return
e:Fn18570(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1)+468)=0
goto f
g:l= *_i32(a,uint32(l0)+12)
m.T0[l].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto h
i:p= *_i32(a,uint32(l1)+136)
Fn17305(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+136)=0
e= *_i32(a,uint32(l1)+144)
if e!=0{goto k
}
l: *_i32(a,uint32(l1)+24)=0
goto j
k:r= *_i32(a,uint32(l0)+12)
m.T0[r].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+144)=0
goto l
}
func Fn25731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,w,k,h,l,i,d,n,o,e,p,f,j,x,q int32
var r,s,t,u,v,y,b int32
c= -1
g= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0))
k=g+w
h= *_i32(a,uint32(l0)+4)
l=k-h
if uint32(l)<4{b=c
goto a
}
if uint32(g)<uint32(l){b=c
goto a
}
i= *_i32(a,uint32(h))
d=h+4
*_i32(a,uint32(l0)+4)=d
n=k-d
if uint32(g)<uint32(n){b=c
goto a
}
o=8
e=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(i,o)
if uint32(n)<uint32(e){b=c
goto a
}
p=0
if e!=0{goto b
}
t=d
c:u=t
v=0
d: *_i32(a,uint32(l1))=u
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=y+e
if l2==0{b=p
goto a
}
*_i32(a,uint32(l2))=v
b=p
a:return b
b:f=d
j=e
e:x=int32(*_u8(a,uint32(f)))
if x!=0{u=f
v=j
goto d
}
q=1
r=f+q
s=j-q
if s!=0{f=r
j=s
goto e
}
t=r
goto c
}
func Fn25854(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,B,l,n,b,c,f,o,C,g,p,h,q,r,d int32
var i,s,e,D,t,u,v,w,x,y,z,A int32
_=D
j= *_i32(a,uint32(l0)+4)
k=int32(*_u8(a,uint32(l2)))
B=int32(*_u8(a,uint32(l1)))
l=k+B
*_u8(a,uint32(l1))=uint8(l)
if 2<=uint32(j){n=1
b=k
c=l1+n
f=l2+n
o=l
for{C=int32(*_u8(a,uint32(c)))
g=int32(*_u8(a,uint32(f)))
p=o&255
h=p-b
q=31
r=h>>(uint(q)%32)
d=h^r-r
i=g-b
s=i>>(uint(q)%32)
e=i^s-s
D=base.B2i32(uint32(d)<uint32(e))
if uint32(d)<uint32(e){t=g
}else{t=p
}
u=i+h
v=u>>31
if uint32(d)<uint32(e){w=d
}else{w=e
}
if uint32(u^v-v)<uint32(w){x=b
}else{x=t
}
y=C+x
*_u8(a,uint32(c))=uint8(y)
z=1
A=c+z
if uint32(A)<uint32(l1+j){b=g
c=A
f=f+z
o=y
continue
}
break
break
}
}else{}
return
}
func Fn25919(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,c,d,e,f,i,g,j,k,l int32
h=m.G0
b=h-16
m.G0=b
c=int32(*_u8(a,uint32(l1)+2))
if uint32((c-13)&255)<244{goto a
}
d=int32(*_u8(a,uint32(l1)+3))
if uint32((d-32)&255)<225{goto a
}
e=int32(*_u8(a,uint32(l1)+4))
if 23<uint32(e){goto a
}
f=int32(*_u8(a,uint32(l1)+6))
if uint32(f)<61{goto b
}
a:Fn25808(m,l0,8807542)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
d:m.G0=b+16
return
b: *_u8(a,uint32(b)+13)=uint8(e)
*_u8(a,uint32(b)+12)=uint8(d)
*_u8(a,uint32(b)+11)=uint8(c)
*_u8(a,uint32(b)+15)=uint8(f)
g=int32(*_u16(a,uint32(l1)))
*_u8(a,uint32(b)+10)=uint8(g)
j=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(b)+14)=uint8(j)
k=int32(uint32(g)>>8)
*_u8(a,uint32(b)+9)=uint8(k)
Fn25910(m,l0,1950960965,b+9,7)
a=m.M
l=m.ExcPending
if l==0{goto d
}
c:return
}
func Fn25934(m*base.Module)int32{b:=m.M
var a,c,e int32
var d int64
a=Fn38022(m,176)
b=m.M
if a!=0{base.MemoryFill(m,a,int32(0),int32(176))
c=1
*(*int32)(unsafe.Add(b,uint32(a)+160))=c
e=2
*(*uint16)(unsafe.Add(b,uint32(a)+156))=uint16(e)
*(*int32)(unsafe.Add(b,uint32(a)+152))=131074
*(*int32)(unsafe.Add(b,uint32(a)+104))=c
*(*int32)(unsafe.Add(b,uint32(a)+80))=c
*(*int32)(unsafe.Add(b,uint32(a)+56))=c
*(*int32)(unsafe.Add(b,uint32(a)+32))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+112))=c
*(*int32)(unsafe.Add(b,uint32(a)+88))=c
d=4294967297
*(*int64)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+40))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
*(*int64)(unsafe.Add(b,uint32(a)+136))=d
*(*int32)(unsafe.Add(b,uint32(a)+128))=c
*(*int32)(unsafe.Add(b,uint32(a)+120))=c
*(*int32)(unsafe.Add(b,uint32(a)+96))=c
*(*int64)(unsafe.Add(b,uint32(a)+68))=d
*(*int64)(unsafe.Add(b,uint32(a)+48))=d
*(*int32)(unsafe.Add(b,uint32(a)+24))=c
}else{}
return a
}
func Fn26012(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,f,i,d,j,k,l,n,c,o,p,q,r,g,e int32
h=m.G0
b=h-16
m.G0=b
f= *_i32(a,uint32(l0))
i= *_i32(a,uint32(f)+4)
d= *_i32(a,uint32(l0)+4)
if uint32(i-d)<=3{goto b
}
n= *_i32(a,uint32(f))
c=n+d
o=int32(*_u8(a,uint32(c)+3))
p=int32(*_u8(a,uint32(c)+2))
q=int32(*_u8(a,uint32(c)+1))
r=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l0)+4)=d+4
if l1!=0{goto c
}
d:g=1
if l2==0{e=g
goto a
}
*_i32(a,uint32(l2))=p<<8|q<<16|o
e=g
a:m.G0=b+16
return e
b:j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=k
Fn25952(m,j,9334741,b)
a=m.M
l=m.ExcPending
if l==0{e=0
goto a
}
return 0
c: *_u8(a,uint32(l1))=uint8(r)
goto d
}
func Fn26129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,P,ak,al,Q,R,f,am,e,g,an,S,c,ao,h,i int32
var d,b,l,ap,n,r,s,T,U,t,u,v,w,x,aq,y int32
var z,ar,A,B,V,o,W,C,X,Y,Z,p,D,E,aa,ab int32
var ac,F,G,H,ad,ae,I,j,as,af,at,J,ag,ah,q,K int32
var L,ai,aj,N,O int32
k=0
P= *_i32(a,uint32(l0)+84)
ak= *_i32(a,uint32(l0)+96)
al=base.B2i32(k<l1)
if k<l1{Q=ak
}else{Q=k
}
R=P>>(uint(Q)%32)
f=l0+al<<2
am= *_i32(a,uint32(f)+8)
e= *_i32(a,uint32(f)+24)
if l3==e{g=R+am-e
}else{g=0
}
an= *_i32(a,uint32(l0)+92)
if k<l1{S=an
}else{S=0
}
c=P>>(uint(S)%32)
ao= *_i32(a,uint32(f))
h= *_i32(a,uint32(f)+16)
i=c+ao-h
if l2!=0{d=0
}else{d=R
}
b= *_i32(a,uint32(f)+32)
l= *_i32(a,uint32(l0+l1<<2+40))
ap=int32(*_u8(a,uint32(l0)+140))
if ap&8!=0{n=1
r=l<<(uint(n)%32)
s=r+b*l2<<(uint(n)%32)
T=s+h<<(uint(n)%32)
if l2<l3{U=l3
}else{U=l2
}
t=l2
u=s
v=s-c<<(uint(n)%32)
w=T
x=T-2
for{if base.B2i32(t==U)==0{aq=int32(*_u16(a,uint32(u)))
y=v
z=c
for{if z!=0{*_u16(a,uint32(y))=uint16(aq)
y=y+2
z=z-1
continue
}
break
break
}
ar=int32(*_u16(a,uint32(x)))
A=w
B=i
for{if B!=0{*_u16(a,uint32(A))=uint16(ar)
A=A+2
B=B-1
continue
}
break
break
}
V=1
o=b<<(uint(V)%32)
t=t+V
u=o+u
v=o+v
w=w+o
x=o+x
continue
}
break
break
}
W=1
C=r+(0-c)<<(uint(W)%32)
X=0
if X<d{Y=d
}else{Y=X
}
Z=1
p=(h+c+i)<<(uint(Z)%32)
D=Y
E=C-b*d<<(uint(W)%32)
for{if D!=0{if p!=0{base.MemoryCopy(m,E,C,p)
}else{}
D=D-1
E=b<<(uint(Z)%32)+E
continue
}
break
break
}
aa=1
ab=0
if ab<g{ac=g
}else{ac=ab
}
F=1
G=ac
H=r+(b*e<<(uint(aa)%32)-c<<(uint(aa)%32))
for{if G!=0{if p!=0{base.MemoryCopy(m,H,C+(e-F)*b<<(uint(F)%32),p)
}else{}
G=G-1
H=b<<(uint(F)%32)+H
continue
}
break
break
}
return
}
ad=0-c
if l2<l3{ae=l3
}else{ae=l2
}
I=ae-l2
j=l+b*l2
for{if I!=0{if c!=0{as=int32(*_u8(a,uint32(j)))
base.MemoryFill(m,j+ad,as,c)
}else{}
if i!=0{af=h+j
at=int32(*_u8(a,uint32(af-1)))
base.MemoryFill(m,af,at,i)
}else{}
I=I-1
j=b+j
continue
}
break
break
}
J=l+ad
ag=0
if ag<d{ah=d
}else{ah=ag
}
q=h+c+i
K=J-b*d
L=ah
for{if L!=0{if q!=0{base.MemoryCopy(m,K,J,q)
}else{}
K=b+K
L=L-1
continue
}
break
break
}
ai=0
if ai<g{aj=g
}else{aj=ai
}
N=l+(b*e-c)
O=aj
for{if O!=0{if q!=0{base.MemoryCopy(m,N,J+(e-1)*b,q)
}else{}
N=b+N
O=O-1
continue
}
break
break
}
return
}
func Fn26206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var g,a,e,f,j,c,k,d,l,h,i,n int32
g=l1<<1
a=l0
e=l0+g
f=0
for{if base.B2i32(f==2)==0{if l3!=0{j=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
c= -8
for{if c!=0{*(*uint16)(unsafe.Add(b,uint32(a+c)))=uint16(j)
c=c+2
continue
}
break
break
}
k=int32(*(*uint16)(unsafe.Add(b,uint32(a+g-2))))
d=0
for{if d==8{break
}
*(*uint16)(unsafe.Add(b,uint32(d+e)))=uint16(k)
d=d+2
continue
break
}
}else{l=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
h=16843009
*(*int32)(unsafe.Add(b,uint32(a-4)))=l*h
i=a+l1
n=int32(*(*uint8)(unsafe.Add(b,uint32(i-1))))
*(*int32)(unsafe.Add(b,uint32(i)))=n*h
}
a=a+l2
e=l2+e
f=f+1
continue
}
break
break
}
return
}
func Fn26263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){h:=m.M
var i,c,d,e,b,u,f,j,k,v,l,n,a,o,p,q int32
var r,s,t,g int32
i=1
c=l0
d=l1
e=0
for{if l6!=e{b=0
for{if b==l5<<(uint(i)%32){break
}
u=int32(*(*int16)(unsafe.Add(h,uint32(c+b))))
f=l3*u
if f<0{j=0-int32(uint32(32-f)>>6)
}else{j=int32(uint32(f+32)>>6)
}
k=d+b
v=int32(*(*uint16)(unsafe.Add(h,uint32(k))))
l=j+v
n=0
if n<l{a=l
}else{a=n
}
switch l4-10{case 0:q=1023
if uint32(q)<=uint32(a){r=q
}else{r=a
}
g=r
default:o=255
if uint32(o)<=uint32(a){p=o
}else{p=a
}
g=p
case 2:s=4095
if uint32(s)<=uint32(a){t=s
}else{t=a
}
g=t
}
*(*uint16)(unsafe.Add(h,uint32(k)))=uint16(g)
b=b+2
continue
break
}
c=c- -64
d=d+l2<<(uint(i)%32)
e=e+1
continue
}
break
break
}
return
}
func Fn26851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var r,b,af,ag,u,e,f,g,h,i,j,v,k,l,w,x int32
var y,z,c,A,B,C,D,n,E,F,G,H,I,J,K,L int32
var N,ah,o,O,p,P,Q,R,S,T,U,V,W,X,Y,Z int32
var q,aa,ab,ac,s,ad,d,ai,t,aj,ae,ak,al int32
r=4
b=l0-6
b:if r==0{return
}
af=int32(*_u8(a,uint32(l3)))
ag=int32(*_u8(a,uint32(l2)))
u=int32(*_u16(a,uint32(b)))
e=b+2
f=int32(*_u16(a,uint32(e)))
g=b+4
h=int32(*_u16(a,uint32(g)))
i=b+6
j=int32(*_u16(a,uint32(i)))
v=8
k=b+v
l=int32(*_u16(a,uint32(k)))
w=b+10
x=int32(*_u16(a,uint32(w)))
y=l5-v
z=f-l
c=31
A=z>>(uint(c)%32)
B=1
C=h-j
D=C>>(uint(c)%32)
n=base.I32_extend16_s(af<<(uint(y)%32))
E=x-l
F=E>>(uint(c)%32)
G=l-j
H=G>>(uint(c)%32)
I=u-f
J=I>>(uint(c)%32)
K=f-h
L=K>>(uint(c)%32)
N=0-base.B2i32(int32(uint32(z^A-A)>>(uint(B)%32))+(C^D-D)<<(uint(B)%32)<=base.I32_extend16_s(ag<<(uint(y)%32)))&(base.B2i32(E^F-F<=n)&(base.B2i32(G^H-H<=n)&(base.B2i32(I^J-J<=n)&base.B2i32(K^L-L<=n))))
ah=int32(*_u8(a,uint32(l4)))
o=int32(65536)<<(uint(l5-8)%32)>>16
O=x-j
p=31
P=O>>(uint(p)%32)
Q=u-h
R=Q>>(uint(p)%32)
S=f-h
T=S>>(uint(p)%32)
U=l-j
V=U>>(uint(p)%32)
if N==0{goto a
}
if 0-base.B2i32(O^P-P<=o)&(base.B2i32(Q^R-R<=o)&(base.B2i32(S^T-T<=o)&base.B2i32(U^V-V<=o)))==0{goto a
}
W=int32(*_u16(a,uint32(w)))
X=int32(*_u16(a,uint32(k)))
Y=int32(*_u16(a,uint32(i)))
Z=int32(*_u16(a,uint32(e)))
q=1
aa=Z<<(uint(q)%32)
ab=int32(*_u16(a,uint32(g)))
ac=4
s=ab<<(uint(q)%32)+ac
ad=int32(*_u16(a,uint32(b)))
d=3
ai=int32(uint32(Y+(aa+(s+ad*d)))>>(uint(d)%32))
*_u16(a,uint32(e))=uint16(ai)
t=Y<<(uint(q)%32)
aj=int32(uint32(X+(t+(ad+s+aa)))>>(uint(d)%32))
*_u16(a,uint32(g))=uint16(aj)
ae=X<<(uint(q)%32)
ak=int32(uint32(W+(ae+(Z+s+t)))>>(uint(d)%32))
*_u16(a,uint32(i))=uint16(ak)
al=int32(uint32(t+ab+ae+W*d+ac)>>(uint(d)%32))
*_u16(a,uint32(k))=uint16(al)
c:r=r-1
b=b+l1<<1
goto b
a:Fn26836(m,N,ah,e,g,i,k,l5)
a=m.M
goto c
}
func Fn27086(m*base.Module,l0 int32){a:=m.M
var d,e,g,h,b,i,j,k,l,f,n,o,p,q,r,s int32
var c,t,u,v,w,x int32
var y,z int64
d=0
e= *_i32(a,uint32(l0)+216)
g= *_i32(a,uint32(l0)+48)
h= *_i32(a,uint32(l0)+52)
b= *_i32(a,uint32(l0)+uint32(_consts[213]))
i= *_i32(a,uint32(b)+96)
j= *_i32(a,uint32(b)+100)
k=int32(*_u8(a,uint32(b)+76))
l= *_i32(a,uint32(l0)+460)
f= *_i32(a,uint32(l0)+uint32(_consts[214]))
n= *_i32(a,uint32(f)+4)
o= *_i32(a,uint32(f))
p=Fn26183(m,e+1228,g,h,i,j,k,64,l,e+1216,n,o,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
b:c= *_i32(a,uint32(l0)+216)
t= *_i32(a,uint32(b)+72)
*_i32(a,uint32(c)+1328)=t
u= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c)+1332)=u
y= *_i64(a,uint32(b)+84)
*_i64(a,uint32(c)+1336)=y
v=int32(*_u8(a,uint32(b)+77))
*_u8(a,uint32(c)+1344)=uint8(v)
w= *_i32(a,uint32(b)+104)
*_i32(a,uint32(c)+1348)=w
x= *_i32(a,uint32(b)+92)
*_i32(a,uint32(c)+1352)=x
z= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(c)+1356)=z
return
a:return
c:r= *_i32(a,uint32(l0)+44)
Fn26098(m,r,2,8670781,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn27116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var B,j,C,D,k,E,F,G,d,l,n,H,e,o,I,p int32
var J,K,L,q,N,O,P,Q,R,S,r,T,U,s,V,f int32
var b,t,u,W,h,v,X,w,g,x,Y,y,Z,aa,ab,z int32
var ac,ad,i,ae,A,af,ag,c,ah,ai int32
B= *_i32(a,uint32(l1)+4048)
j= *_i32(a,uint32(B))
Fn26779(m,l0,l1,l3,l5,l4,l6)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D=int32(*_u8(a,uint32(j)+132))
if D!=0{goto d
}
k=2
E= *_i32(a,uint32(l1+l3<<(uint(k)%32))+uint32(_consts[215]))
F=int32(*_u16(a,uint32(l1+l3<<1)+uint32(_consts[216])))
G=int32(*_u16(a,uint32(E+F<<(uint(k)%32))))
if G==0{goto d
}
d=0
l=base.B2i32(l3!=d)
n=int32(*_u8(a,uint32(l0)+449))
H= *_i32(a,uint32(l1)+4048)
e= *_i32(a,uint32(H))
o=int32(*_u16(a,uint32(e)+155))
I= *_i32(a,uint32(l1+o&7<<2)+uint32(_consts[217]))
if I!=0{g=d
goto c
}
p=int32(1)<<(uint(l6)%32)
if p&399376!=0{g=d
goto c
}
if l==0{goto i
}
q=o&128
if q!=0{goto e
}
N=int32(*_i8(a,uint32(e)+16))
if 0<N{goto e
}
O=int32(*_u8(a,uint32(e)+3))
P=int32(*_u8(a,uint32(O)+uint32(_consts[218])))
Q=int32(*_u8(a,uint32(P)+uint32(_consts[219])))
f=Q
b=d
f:if p&99848!=0{h=b
goto g
}
if n!=0{goto j
}
u=1
W=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l6)%32))&u|b<<(uint(u)%32))+uint32(_consts[220])))
h=W
g:v=255
X= *_i32(a,uint32(h&v<<6+f&v<<2)+uint32(_consts[221]))
if X!=0{goto k
}
w=0
l:g=w
c:x=l1+l3*1336
Y= *_i32(a,uint32(x+28))
y= *_i32(a,uint32(x+44))
Fn27118(m,l1,l3,g&255,l6,Y+(y*l4+l5)<<2,y,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
d:if l3!=0{goto h
}
aa= *_i32(a,uint32(l0)+uint32(_consts[213]))
ab=int32(*_u8(a,uint32(aa)+77))
if ab!=0{c=0
goto a
}
z=1
ac=int32(*_u8(a,uint32(l1)+12))
if ac!=z{c=z
goto a
}
ad= *_i32(a,uint32(l1)+4048)
i= *_i32(a,uint32(ad))
ae=int32(*_u8(a,uint32(i)+155))
if ae&128!=0{c=0
goto a
}
A=0
af=int32(*_i8(a,uint32(i)+16))
if A<af{c=A
goto a
}
ag=int32(*_u8(a,uint32(i)+3))
c=base.B2i32(ag==13)
a:if c==0{goto h
}
ah=int32(*_u8(a,uint32(j)))
Fn26367(m,l1,l4,l5,l6,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
h:return
b:return
i:J= *_i32(a,uint32(l1)+4072)
K= *_i32(a,uint32(l1)+4076)
L=int32(*_u8(a,uint32(J+K*l4+l5)))
g=L
goto c
e:R= *_i32(a,uint32(l1)+4072)
S= *_i32(a,uint32(l1)+4076)
r=l1+l*1336
T= *_i32(a,uint32(r)+24)
U= *_i32(a,uint32(r)+20)
s=int32(*_u8(a,uint32(int32(int64(R+S*(l4<<(uint(T)%32)))+int64(l5<<(uint(U)%32))))))
if q!=0{f=s
b=1
goto f
}
V=int32(*_i8(a,uint32(e)+16))
f=s
b=base.B2i32(0<V)
goto f
j:if b!=0{goto m
}
t=2
n:h=t
goto g
m:t=1
goto n
k:w=f
goto l
}
func Fn27222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,h,d,l,b,e,c,n,i,o,p,f,q,r,g,j int32
k= *_i32(a,uint32(l0)+uint32(_consts[222]))
if k!=0{goto c
}
h=Fn38024(m,1,8)
a=m.M
if h!=0{goto d
}
d=0
e: *_i32(a,uint32(l0)+uint32(_consts[222]))=d
if d!=0{goto c
}
Fn26098(m,l0+334644,2,8423558,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c:if l2==0{goto a
}
if l3==0{goto a
}
b=Fn38022(m,16)
a=m.M
if b==0{goto a
}
*_i32(a,uint32(b))=l1
e=Fn38022(m,l3)
a=m.M
*_i32(a,uint32(b)+4)=e
if e==0{goto f
}
if l3!=0{goto g
}
h: *_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
c=b
i:if c==0{goto j
}
k:i= *_i32(a,uint32(l0)+uint32(_consts[222]))
o= *_i32(a,uint32(i)+4)
p= *_i32(a,uint32(i))
f=Fn38025(m,o,p<<2+4)
a=m.M
if f==0{goto l
}
m:g= *_i32(a,uint32(l0)+uint32(_consts[222]))
*_i32(a,uint32(g)+4)=f
j= *_i32(a,uint32(g))
*_i32(a,uint32(g))=j+1
*_i32(a,uint32(f+j<<2))=c
return
d:d=h
goto e
b:return
a:c=0
goto i
f:Fn38023(m,b)
a=m.M
goto a
g:base.MemoryCopy(m,e,l2,l3)
goto h
j:Fn26098(m,l0+334644,2,9142593,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto k
l:if c!=0{goto n
}
o:Fn26098(m,l0+334644,2,8423529,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto m
n:q= *_i32(a,uint32(c)+4)
Fn38023(m,q)
a=m.M
Fn38023(m,c)
a=m.M
goto o
}
func Fn27522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,b,e,p,f,c,q,g,h,r,s,t,i,j,u int32
var v,w,d,k,l,x int32
n=int32(*_u8(a,uint32(l0)+447))
if n!=0{}else{o=int32(*_u8(a,uint32(l0)+444))
if o!=0{}else{b= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+uint32(_consts[213]))
p= *_i32(a,uint32(e)+32)
f=p-1
c= *_i32(a,uint32(l1)+4)
if b&f|f&c==0{*_i32(a,uint32(l1)+uint32(_consts[223]))=0
}else{}
if l3!=0{}else{q=int32(*_u8(a,uint32(e)+28))
if q==15{g=int32(uint32(c)>>4)&1|int32(uint32(b)>>3)&2
}else{g=0
}
h=l1+g
r=int32(*_u8(a,uint32(h)+uint32(_consts[223])))
if r&1!=0{}else{s= *_i32(a,uint32(l0)+504)
t= *_i32(a,uint32(l0)+512)
i=1073741808
j=2
u= *_i32(a,uint32(s+t*(b&i)<<(uint(j)%32)+c&i<<(uint(j)%32)))
v=int32(*_u16(a,uint32(u)+155))
w= *_i32(a,uint32(l0)+uint32(_consts[224]))
d=w
for{if 0<d{k=1
l=d-k
Fn27487(m,l2,int32(uint32(base.I32_extend16_s(v<<1)>>12)>>(uint(l)%32))&k)
a=m.M
d=l
continue
}
break
break
}
x=1
*_u8(a,uint32(h)+uint32(_consts[223]))=uint8(x)
}
}
}
}
return
}
func Fn27577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,k,l,b,n,o,c,p,q,d,r,s,e,f,g,h int32
var i,j,t,u,v,w int32
x= *_i32(a,uint32(l0)+12)
k=x-l3
l=int32(*_u8(a,uint32(l2)+uint32(_consts[225])))
if k<l{b=k
}else{b=l
}
n=0
if n<b{o=b
}else{o=n
}
c= *_i32(a,uint32(l0)+16)
p=c-l4
q=int32(*_u8(a,uint32(l2)+uint32(_consts[226])))
if p<q{d=p
}else{d=q
}
r=0
if r<d{s=d
}else{s=r
}
e=l1+l3*c+l4
f=8
g=0
for{if o!=g{h=s
i=f
j=e
for{if h!=0{t=i&255
u=int32(*_u8(a,uint32(j)))
if uint32(t)<uint32(u){v=t
}else{v=u
}
w=1
h=h-w
i=v
j=j+w
continue
}
break
break
}
e=e+c
f=i
g=g+1
continue
}
break
break
}
return f&255
}
func Fn27926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){b:=m.M
var h,i,j,k,l,n,o,p,c,d,e,f,g,a,q,r int32
var s,t int32
if l8!=0{h=l5
}else{h=l2
}
if l8!=0{i=l2
}else{i=l5
}
if l8!=0{j=l4
}else{j=l1
}
if l8!=0{k=l1
}else{k=l4
}
l=0
if l<l3{n=l3
}else{n=l
}
o=0
if o<l2{p=l2
}else{p=o
}
c=l0
d=k
e=l6
f=j
g=0
for{if base.B2i32(n==g)==0{a=0
for{if base.B2i32(p==a)==0{q=int32(*(*uint8)(unsafe.Add(b,uint32(e+a))))
r=int32(*(*uint8)(unsafe.Add(b,uint32(d+a))))
s=int32(*(*uint8)(unsafe.Add(b,uint32(a+f))))
t=int32(uint32(q*r+s*(64-q)+32)>>6)
*(*uint8)(unsafe.Add(b,uint32(c+a)))=uint8(t)
a=a+1
continue
}
break
break
}
c=c+l2
d=d+i
e=e+l7
f=f+h
g=g+1
continue
}
break
break
}
return
}
func Fn28617(m*base.Module,l0 int32){a:=m.M
var e,n,b,f,o,i,c,g,h,j,d,p,k,l int32
e=0
n= *_i32(a,uint32(l0)+uint32(_consts[227]))
if n!=0{b=e
f=e
for{o= *_i32(a,uint32(l0)+uint32(_consts[228]))
if uint32(o)<=uint32(b){l=1
break
}
i=0
c=i
g=l0+49924+f<<2
h=i
for{j= *_i32(a,uint32(l0)+uint32(_consts[229]))
if uint32(j)<=uint32(h){break
}
d= -1
p= *_i32(a,uint32(l0)+uint32(_consts[228]))
*_i32(a,uint32(g))=int32(int64(d<<(uint(c+j)%32))^int64(d))|int32(int64(d<<(uint(p-b)%32))^int64(d))<<8
k=1
c=c-k
g=g+4
h=h+k
continue
break
}
b=b+1
f=f-c
continue
break
}
}else{*_i32(a,uint32(l0)+uint32(_consts[230]))=0
l=e
}
*_u8(a,uint32(l0)+uint32(_consts[231]))=uint8(l)
return
}
func Fn29198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)float64{a:=m.M
var g,c,e,b,d,f int32
var h,i,j,k,l,n,o,p,q,r,s,t,u,v,w,x float64
g=m.G0
c=g-32
e=l1<<3
h= *_f64(a,uint32(l2)+24)
i= *_f64(a,uint32(l2)+16)
j= *_f64(a,uint32(l2)+8)
k= *_f64(a,uint32(l2))
b=l0-e+16
d=0
for{if d==32{break
}
u= *_f64(a,uint32(b))
f=8
v= *_f64(a,uint32(b-f))
w= *_f64(a,uint32(b-24))
x= *_f64(a,uint32(b-16))
*_f64(a,uint32(d+c))=base.F64_add(base.F64_mul(h,u),base.F64_add(base.F64_mul(i,v),base.F64_add(base.F64_mul(k,w),base.F64_mul(j,x))))
b=e+b
d=d+f
continue
break
}
l= *_f64(a,uint32(l3)+24)
n= *_f64(a,uint32(c)+24)
o= *_f64(a,uint32(l3)+16)
p= *_f64(a,uint32(c)+16)
q= *_f64(a,uint32(l3))
r= *_f64(a,uint32(c))
s= *_f64(a,uint32(l3)+8)
t= *_f64(a,uint32(c)+8)
return base.F64_add(base.F64_mul(l,n),base.F64_add(base.F64_mul(o,p),base.F64_add(base.F64_mul(q,r),base.F64_mul(s,t))))
}
func Fn29313(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,c,d,e,f,b,l,n,g,o,h,i,p int32
j=int32(*_u16(a,uint32(l1)+155))
k=int32(*_u8(a,uint32(l1)+2))
c=int32(uint32(j)>>4)&3+base.B2i32(uint32((k-21)&255)<2)
d=int32(*_i8(a,uint32(l1)+16))
e=int32(*_i8(a,uint32(l1)+17))
if 0<e{goto b
}
o=int32(*_u8(a,uint32(l2)+40))
if uint32(c)<uint32(o){goto c
}
h=l2+d<<2+44
d:i=h
e:p= *_i32(a,uint32(i))
*_i32(a,uint32(l0))=p
return
b:f=5
if base.B2i32(d<f)&base.B2i32(uint32(f)<=uint32(e))!=0{goto a
}
b= -9
f:if b==0{goto a
}
l=int32(*_u8(a,uint32(b)+uint32(_consts[232])))
if l==d&255{goto g
}
h:b=b+1
goto f
a:if l3!=0{goto i
}
g=0
j:i=l2+c<<3+g
goto e
g:n=int32(*_u8(a,uint32(b)+uint32(_consts[233])))
if n==e&255{goto a
}
goto h
i:g=4
goto j
c:h=l2+c<<3
goto d
}
func Fn29317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var g,h,i,j,b,c,s,t,k,u,v,l,n,w,d,e int32
var f,x,y,o,z,A,p,q,r int32
var B int64
if l3!=0{*_i64(a,uint32(l3))=0
}else{}
g=0
if g<l4{h=l4
}else{h=g
}
i=1
if l5<=i{j=i
}else{j=l5
}
b=0
for{if b!=h{c=l0+b<<2
s=int32(*_i16(a,uint32(c)+2))
t=int32(*_i16(a,uint32(l1)+2))
k=s-t
u=int32(*_i16(a,uint32(c)))
v=int32(*_i16(a,uint32(l1)))
l=u-v
n=l2+b
w=0
*_u8(a,uint32(n))=uint8(w)
d=l1+4
e=1
f=k*k+l*l
for{if e==j{break
}
x=int32(*_i16(a,uint32(c)+2))
y=int32(*_i16(a,uint32(d)+2))
o=x-y
z=int32(*_i16(a,uint32(c)))
A=int32(*_i16(a,uint32(d)))
p=z-A
q=o*o+p*p
if q<f{*_u8(a,uint32(n))=uint8(e)
r=q
}else{r=f
}
d=d+4
e=e+1
f=r
continue
break
}
if l3!=0{B= *_i64(a,uint32(l3))
*_i64(a,uint32(l3))=B+base.I64_extend_i32_s(f)
}else{}
b=b+1
continue
}
break
break
}
return
}
func Fn29320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,d,l,e,b,f,g,n,x,y,o,p,h,q,c int32
var r,s,t,u,i,v,w int32
j=0
k=int32(*_u8(a,uint32(l0)+49))
*_i32(a,uint32(l3))=l1-4
*_i32(a,uint32(l2))=j
d=1
if uint32(k)<=uint32(d){l=d
}else{l=k
}
e=l-1
b=0
f=l0+32
g=j
for{if e!=0{n=f+2
x=int32(*_u16(a,uint32(n)))
y=int32(*_u16(a,uint32(f)))
o=x-y
p=o>>31
h=o^p-p
q=d<<(uint(l1)%32)-h
if h<q{c=h
}else{c=q
}
if c==0{r=g+1
*_i32(a,uint32(l2))=r
s=r
}else{s=g
}
if b<c{t=c
}else{t=b
}
e=e-1
b=t
f=n
g=s
continue
}
break
break
}
u=0
if u<b{i=32-base.I32_clz(b)
}else{i=u
}
v= *_i32(a,uint32(l3))
if v<i{w=i
}else{w=v
}
return w
}
func Fn29325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,o,e,f,g,p,h,i,c,j,k,l,d,n,q,r int32
b=l2+l1*1336
o= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(l2)+4092)
f= *_i32(a,uint32(l2)+4084)
g=int32(*_u8(a,uint32(l0)+uint32(_consts[234])))
p= *_i32(a,uint32(b)+20)
h=int32(uint32(g)>>(uint(p)%32))
if uint32(h)<4{i=2
}else{i=0
}
if l1!=0{c=i
}else{c=0
}
*_i32(a,uint32(l3))=c+h
j=int32(*_u8(a,uint32(l0)+uint32(_consts[235])))
k=int32(uint32(j)>>(uint(o)%32))
if uint32(k)<4{l=2
}else{l=0
}
if l1!=0{d=l
}else{d=0
}
*_i32(a,uint32(l4))=d+k
n=b+16
if l5!=0{q= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l5))=(e&(e>>31)>>3+j)>>(uint(q)%32)+d
}else{}
if l6!=0{r= *_i32(a,uint32(n)+4)
*_i32(a,uint32(l6))=(f&(f>>31)>>3+g)>>(uint(r)%32)+c
}else{}
return
}
func Fn29407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,b,g,h,i,c,j,d,e,k,l,n,o,p,q,r int32
var s int32
var t float32
_,_,_,_,_=h,k,n,p,r
f=m.G0
b=f-288
m.G0=b
if l1==0{goto b
}
*_i32(a,uint32(b)+16)=l0
g= *_i32(a,uint32(l4<<2)+uint32(_consts[236]))
*_i32(a,uint32(b)+20)=g
h=Fn37958(m,b+32,256,8609615,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=Fn37934(m,b+32,9154951)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto b
}
d=0
e=l2
d:if d==l3{goto e
}
t= *_f32(a,uint32(e))
*_f64(a,uint32(b))=base.F64_promote_f32(t)
p=Fn37939(m,c,8868883,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if uint32(d)<uint32(l3-1){goto f
}
c:d=d+1
e=e+4
goto d
b:m.G0=b+288
return
a:return
e:k=Fn37942(m,10,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn37923(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:r=Fn37942(m,44,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn29709(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,j,d,k,f,b,e,l,g,n,h,o,p,q,r int32
i=m.G0
c=i-16
m.G0=c
j= *_i32(a,uint32(l0)+uint32(_consts[237]))
if j!=0{goto a
}
d= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(l0)+uint32(_consts[238]))=uint8(k)
f=int32(*_u8(a,uint32(l0)+uint32(_consts[239])))
b=f
e=f<<2+3016
b:l= *_i32(a,uint32(d)+uint32(_consts[240]))
if l<=b{goto a
}
g=b+d
n=int32(*_u8(a,uint32(g)+uint32(_consts[241])))
*_u8(a,uint32(l0)+uint32(_consts[238]))=uint8(n)
h=int32(*_u8(a,uint32(g+256)))
*_i32(a,uint32(l0)+uint32(_consts[242]))=base.B2i32(h!=3)&base.B2i32(h!=6)
o= *_i32(a,uint32(l0)+uint32(_consts[243]))
p= *_i32(a,uint32(l0)+uint32(_consts[244]))
q=Fn29495(m,l0,o,p,b,c+12,c+8)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
*_i32(a,uint32(d+e))=q
b=b+1
e=e+4
goto b
a:m.G0=c+16
return
c:return
}
func Fn29970(m*base.Module,l0 int32){a:=m.M
var c,i,j,k,e,l,n,o,p,q,b,d,f,r,s,g int32
var h,t,u,v,w,x,y,z int32
c=0
i= *_i32(a,uint32(l0)+24)
if i<=c{goto b
}
c:return
b:j= *_i32(a,uint32(l0)+4)
if j!=0{goto d
}
k= *_i32(a,uint32(l0)+20)
if k==0{goto e
}
e=28238756
f:l= *_i32(a,uint32(e))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto g
}
a:v= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+24)=v+w
x= *_i32(a,uint32(l0)+68)
y= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+68)=x+y
z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=z+1
goto c
e:o= *_i32(a,uint32(l0)+52)
p= *_i32(a,uint32(l0)+8)
if o*p<=0{goto a
}
q= *_i32(a,uint32(l0)+76)
b=c
d=c
f=q
h:r= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(b+f))
*_u8(a,uint32(r+d))=uint8(s)
g= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(g+b))=0
h=d+1
t= *_i32(a,uint32(l0)+52)
u= *_i32(a,uint32(l0)+8)
if h<t*u{b=b+4
d=h
f=g
goto h
}
goto a
d:e=28238752
goto f
g:return
}
func Fn30197(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,c,j,d,o,p,q,r,e,k,s,t,u,v,g int32
var h,l,i,n,w,x,y,z int32
f=0
if l3<=f{goto a
}
if l3!=1{goto b
}
l=f
c:i=l<<1
n=l2+i
w=int32(*_u16(a,uint32(n)))
x=int32(*_u16(a,uint32(l0+i)))
y=int32(*_u16(a,uint32(l1+i)))
z=w+(x-y)
*_u16(a,uint32(n))=uint16(z)
a:return
b:b=l2
c=l1
j=f
d=l0
d:o=int32(*_u16(a,uint32(b)))
p=int32(*_u16(a,uint32(d)))
q=int32(*_u16(a,uint32(c)))
r=o+(p-q)
*_u16(a,uint32(b))=uint16(r)
e=2
k=b+e
s=int32(*_u16(a,uint32(k)))
t=int32(*_u16(a,uint32(d+e)))
u=int32(*_u16(a,uint32(c+e)))
v=s+(t-u)
*_u16(a,uint32(k))=uint16(v)
g=4
h=j+e
if l3&2147483646!=h{b=b+g
c=c+g
j=h
d=d+g
goto d
}
if l3&1==0{goto a
}
l=h
goto c
}
func Fn30221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,c,s,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(e))
q= *_i32(a,uint32(l2))
r= *_i32(a,uint32(q+f<<2))
h=r
b=p+3
k=j
for{c=2
s=int32(*_u8(a,uint32(b-c)))
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b-i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+4
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,e,f,g,p,q,r,h,b,k,c,s,t,i int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
e=l1
f=l3
g=l4
for{p= *_i32(a,uint32(e))
q= *_i32(a,uint32(l2))
r= *_i32(a,uint32(q+f<<2))
h=r
b=p+1
k=j
for{c=2
s=int32(*_u8(a,uint32(b+c)))
t= *_i32(a,uint32(d+s<<(uint(c)%32))+2048)
i=1
u=int32(*_u8(a,uint32(b+i)))
v= *_i32(a,uint32(d+u<<(uint(c)%32))+1024)
w=int32(*_u8(a,uint32(b)))
x= *_i32(a,uint32(d+w<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u8(a,uint32(h))=uint8(y)
l=k-i
if l!=0{h=h+i
b=b+4
k=l
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,d,e,i,v,w,x,f,j,k,l,n,o,p,b,c int32
var q,y,z,A,r,B,C,D,s,E,F,G,t,H,I,J int32
var g,u int32
h=l3&3
if h!=0{d=l1
e=l2
i=h
for{v=int32(*_u8(a,uint32(d)))
w= *_i32(a,uint32(l0)+328)
x=int32(uint32(v)>>(uint(w)%32))
*_u8(a,uint32(e))=uint8(x)
f=1
j=e+f
k=d+f
l=i-f
if l!=0{d=k
e=j
i=l
continue
}
break
break
}
n=k
o=j
p=l3& -4
}else{n=l1
o=l2
p=l3
}
if 3<=uint32(l3-1){b=n
c=o
q=p
for{y=int32(*_u8(a,uint32(b)))
z= *_i32(a,uint32(l0)+328)
A=int32(uint32(y)>>(uint(z)%32))
*_u8(a,uint32(c))=uint8(A)
r=1
B=int32(*_u8(a,uint32(b+r)))
C= *_i32(a,uint32(l0)+328)
D=int32(uint32(B)>>(uint(C)%32))
*_u8(a,uint32(c+r))=uint8(D)
s=2
E=int32(*_u8(a,uint32(b+s)))
F= *_i32(a,uint32(l0)+328)
G=int32(uint32(E)>>(uint(F)%32))
*_u8(a,uint32(c+s))=uint8(G)
t=3
H=int32(*_u8(a,uint32(b+t)))
I= *_i32(a,uint32(l0)+328)
J=int32(uint32(H)>>(uint(I)%32))
*_u8(a,uint32(c+t))=uint8(J)
g=4
u=q-g
if u!=0{b=b+g
c=c+g
q=u
continue
}
break
break
}
}else{}
return
}
func Fn30482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,d,e,h,s,t,u,i,j,k,l,n,o,p,b,c int32
var q,v,w,x,f,y,z,A,B,C,D,E,F,G,r int32
g=l3&3
if g!=0{d=l1
e=l2
h=g
for{s= *_i32(a,uint32(d))
t= *_i32(a,uint32(l0)+412)
u=s<<(uint(t)%32)
*_u8(a,uint32(e))=uint8(u)
i=1
j=e+i
k=d+4
l=h-i
if l!=0{d=k
e=j
h=l
continue
}
break
break
}
n=k
o=j
p=l3& -4
}else{n=l1
o=l2
p=l3
}
if 3<=uint32(l3-1){b=n
c=o
q=p
for{v= *_i32(a,uint32(b))
w= *_i32(a,uint32(l0)+412)
x=v<<(uint(w)%32)
*_u8(a,uint32(c))=uint8(x)
f=4
y= *_i32(a,uint32(b+f))
z= *_i32(a,uint32(l0)+412)
A=y<<(uint(z)%32)
*_u8(a,uint32(c+1))=uint8(A)
B= *_i32(a,uint32(b+8))
C= *_i32(a,uint32(l0)+412)
D=B<<(uint(C)%32)
*_u8(a,uint32(c+2))=uint8(D)
E= *_i32(a,uint32(b+12))
F= *_i32(a,uint32(l0)+412)
G=E<<(uint(F)%32)
*_u8(a,uint32(c+3))=uint8(G)
r=q-f
if r!=0{b=b+16
c=c+f
q=r
continue
}
break
break
}
}else{}
return
}
func Fn30806(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,q,r,s,c,h,t,b,i,u,v,w,j,k,l,d int32
var n,o,p,e,f int32
g=0
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
c=s-16
m.G0=c
h=85
t= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(b+3){e=g
f=h
goto a
}
i= *_i32(a,uint32(l0)+20)
if i!=0{goto c
}
j= *_i32(a,uint32(l0))
if j==0{goto d
}
k=b
l=j+b
e:d= *_i32(a,uint32(l))
n=8
o=k
p=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(n)%32))^base.I32_rotr(d,n)
f: *_i32(a,uint32(l0)+8)=o+4
e=p
f=0
a: *_i32(a,uint32(l1))=f
m.G0=c+16
return e
b:base.Wasm_trap_unreachable()
for{}
d:o=b
p=0
goto f
c:u=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+12,4)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
if u!=4{e=g
f=h
goto a
}
w= *_i32(a,uint32(l0)+8)
k=w
l=c+12
goto e
g:return 0
}
func Fn30865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,g,b,h,d,i,j,k,l int32
var n,o,p,q,r,s,t int64
e=m.G0
c=e-16
m.G0=c
*_i32(a,uint32(c)+12)=0
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f))
b=Fn30728(m,g,68,c+12)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
d= *_i32(a,uint32(c)+12)
if d==0{n= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(b))=n
o= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+8)=o
p= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+16)=p
q= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+24)=q
i= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+32)=i
j= *_i32(a,uint32(l0)+62)
*_i32(a,uint32(b)+38)=j
k=int32(*_u16(a,uint32(l0)+60))
*_u16(a,uint32(b)+36)=uint16(k)
r= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+44)=r
s= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b)+52)=s
t= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+60)=t
*_i32(a,uint32(l1)+72)=1398163232
*_i32(a,uint32(l1)+152)=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+12)=l
}else{}
m.G0=c+16
return d
}
func Fn30951(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,j,c,k,l,n,o,d,p,e,f,g,q,r,s int32
var t,h,u int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+308)
if j!=3{goto a
}
c= *_i32(a,uint32(l0)+348)
k= *_i32(a,uint32(l0)+340)
if c==k{goto a
}
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+344)
o= *_i32(a,uint32(l0)+336)
d=Fn30786(m,l,4,n,o,c,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+348)=d
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+16)=e
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l0)+344)=f
g=f<<2
if g!=0{goto c
}
d:r= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+340)=r
a:s= *_i32(a,uint32(l0)+16)
if s==0{goto e
}
f:m.G0=b+16
return
b:return
c:q= *_i32(a,uint32(l0)+340)
base.MemoryCopy(m,d,q,g)
goto d
e:t= *_i32(a,uint32(l0)+340)
h=t+l1<<2
u= *_i32(a,uint32(h))
*_i32(a,uint32(h))=u+l2
goto f
}
func Fn30992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,d,r,i,e,s,D,b,E,j,F,t,G,k,H,I int32
var l,f,g,J,n,o,u,p,v,w,K,L,c,x int32
var y,h,z,A,B,C,N int64
_=J
q=0
d= *_i32(a,uint32(l0)+496)
if d==q{return 6
}
r= *_i32(a,uint32(d)+32)
if r!=0{i=8
e=r
s=q
for{D= *_i32(a,uint32(d)+28)
b=D+i
E= *_i32(a,uint32(b-8))
if E!=l2{c=e
}else{j= *_i32(a,uint32(b-4))
if l1<j{F= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=F
c=e
}else{t= *_i32(a,uint32(b+4))
if t<l1{G= *_i32(a,uint32(b+8))
*_i32(a,uint32(l3))=G
c=e
}else{k=l1-j
H= *_i32(a,uint32(b+8))
I= *_i32(a,uint32(b))
l=H-I
f=t-j
g=0
y=base.I64_extend_i32_s(f)
J=base.B2i32(f<g)
if f<g{h=0-y
}else{h=y
}
if h==0{n=2147483647
}else{z=base.I64_extend_i32_s(l)
if l<0{A=0-z
}else{A=z
}
B=base.I64_extend_i32_s(k)
if k<0{C=0-B
}else{C=B
}
N=base.I64_div_u_s(A*C+int64(uint64(h)>>1),h)
n=base.I32_wrap_i64(N)
}
o=0
u=k>>31|1
if l<o{p=o-u
}else{p=u
}
if f<g{v=o-p
}else{v=p
}
if v<0{w=g-n
}else{w=n
}
K= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=w+K
L= *_i32(a,uint32(d)+32)
c=L
}
}
}
x=s+1
if uint32(x)<uint32(c){i=i+20
e=c
s=x
continue
}
break
break
}
}else{}
return 0
}
func Fn31188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,c,f,R,u,S,v,w,T,U,V,W,x,b,X,n int32
var d,y,z,Y,e,Z,aa,A,B,g,ab,C,D,o,p,E int32
var q,h,F,ac,ad,r,ae,af,G int32
var i,H,I,J,ag,K,L,ah,s,ai,N,j,k,l,aj,O int64
var ak,P,al,Q int64
_=ab
t= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(c)+140)
R= *_i32(a,uint32(c)+32)
u= *_i32(a,uint32(l1)+16)
if u!=0{goto b
}
v=t
c:w=(v+32)>>6
T= *_i32(a,uint32(l1))
switch T{case 0:goto d
case 1:goto e
default:G=7
}
f:return G
b:S=base.I32_div_s(t*u+36,int32(72))
v=S
goto c
a:x=0
b= *_i32(a,uint32(c)+88)
X= *_i32(a,uint32(c)+32)
n=X+x
d= *_i32(a,uint32(n)+8)
y=32
z=6
Y=int32(uint32(d+y)>>(uint(z)%32))
*_u16(a,uint32(b)+12)=uint16(Y)
e= *_i32(a,uint32(n)+12)
Z=int32(uint32(e+y)>>(uint(z)%32))
*_u16(a,uint32(b)+14)=uint16(Z)
aa=int32(*_u8(a,uint32(c)+8))
if aa&1!=0{goto g
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
ac=int32(*_i16(a,uint32(n)))
*_i32(a,uint32(b)+32)=ac<<6
*_i32(a,uint32(b)+36)=d
h:ad= *_i32(a,uint32(f)+36)
r=6
*_i32(a,uint32(l0)+24)=ad<<(uint(r)%32)
ae=int32(*_u16(a,uint32(f)+4))
*_i32(a,uint32(l0)+36)=ae<<(uint(r)%32)
af= *_i32(a,uint32(f)+40)
*_i32(a,uint32(l0)+28)=0-af<<(uint(r)%32)
G=x
goto f
e:V= *_i32(a,uint32(f)+40)
W= *_i32(a,uint32(f)+36)
if w==V+W{goto a
}
return 23
d:U= *_i32(a,uint32(R)+12)
if w==(U+32)>>6{goto a
}
return 23
g:i=int64(*_u16(a,uint32(c)+68))
if i==0{goto i
}
g=0
H=int64(uint64(i)>>1)
I=base.I64_extend_i32_s(d)
ab=base.B2i32(d<g)
if d<g{goto j
}
J=I
k:ag=base.I64_div_u_s(H|J<<16,i)
C=base.I32_wrap_i64(ag)
if d<g{goto l
}
D=C
m:K=base.I64_extend_i32_s(e)
if e<0{goto n
}
L=K
o:ah=base.I64_div_u_s(H|L<<16,i)
o=D
p=base.I32_wrap_i64(ah)
E=int32(uint32(e)>>31)
p: *_i32(a,uint32(b)+16)=o
if E!=0{goto q
}
q=p
r: *_i32(a,uint32(b)+20)=q
s=base.I64_extend_i32_s(q)
ai=int64(*_i16(a,uint32(c)+72))
N=s*ai
j=63
k=32768
l=16
h= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(N+N>>(uint(j)%64)+k)>>(uint(l)%64)))&h
aj=int64(*_i16(a,uint32(c)+70))
O=aj*s
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64)))+63)&h
ak=int64(*_i16(a,uint32(c)+74))
P=ak*s
F=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64)))+F)&h
al=int64(*_i16(a,uint32(c)+76))
Q=al*base.I64_extend_i32_s(o)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64)))+F)&h
goto h
i:A=2147483647
if d<0{goto s
}
B=A
t:o=B
p=A
E=int32(uint32(e)>>31)
goto p
s:B= -2147483647
goto t
j:J=0-I
goto k
l:D=g-C
goto m
n:L=0-K
goto o
q:q=0-p
goto r
}
func Fn31198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,g,h,e,q,b,c,i,j,r,k,l,n,s,o int32
var p,t int32
f= *_i32(a,uint32(l3)+8)
d= *_i32(a,uint32(l3)+32)
g= *_i32(a,uint32(d)+28)
h=g<<1
if uint32(h)<uint32(l1){e=h
}else{e=l1
}
if e!=0{q= *_i32(a,uint32(d)+24)
b=q+g*f
c=0
for{i=int32(*_u8(a,uint32(l0+c)))
j=int32(uint32(i&64*9)>>6)+i
if c&1!=0{r=int32(*_u8(a,uint32(b)))
k=r|j&15
l=b+1
}else{k=j<<4
l=b
}
*_u8(a,uint32(b))=uint8(k)
n=c+1
if e!=n{b=l
c=n
continue
}
break
break
}
s= *_i32(a,uint32(l3)+8)
o=s
}else{o=f
}
p=o+1
*_i32(a,uint32(l3)+8)=p
t=int32(*_u16(a,uint32(d)+14))
if uint32(t)<=uint32(p){*_i32(a,uint32(l4))=19947
}else{}
return 0
}
func Fn31221(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,e,b,s,h,i,f,g,j,t,u,k,c,d,v,w int32
var l,n,o,p,q int32
r= *_i32(a,uint32(l1))
e=r+1
if 65535<uint32(e){goto a
}
b= *_i32(a,uint32(l0)+16)
s=int32(*_u8(a,uint32(b)+6))
h=s<<8
i=int32(*_u8(a,uint32(b)+7))
f=h|i
if uint32(f)<uint32(e){goto b
}
g=f
c:j=g-f
t=int32(*_u8(a,uint32(b)+9))
u=int32(*_u8(a,uint32(b)+8))
k=t|u<<8
if uint32(j)<uint32(k){goto d
}
e:o=0
p=o
q=o
f: *_i32(a,uint32(l1))=p
return q
a:return 0
b:g=e
goto c
d:c=b+j<<1+10
d=g
g:v=int32(*_u8(a,uint32(c+1)))
w=int32(*_u8(a,uint32(c)))
l=v|w<<8
if l!=0{p=d
q=l
goto f
}
if 65534<uint32(d){goto h
}
n=d+1
if uint32(0-(h+i)+n)<uint32(k){c=c+2
d=n
goto g
}
goto e
h:return 0
}
func Fn31284(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,e,p,f,q,r,g,s,c,t,d,u,h,i int32
var v,j,w,k,b,x int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
e=l0+528
p= *_i32(a,uint32(l0)+556)
f=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1668112752,l1,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto d
}
k=f
e:b=k
b:x=m.G0
m.G0=x+32
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:r= *_i32(a,uint32(l0)+528)
g=Fn30818(m,l1,r,l0+524)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{goto f
}
c=l0+536
t= *_i32(a,uint32(l0)+556)
d=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1145913680,l1,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto g
}
v= *_i32(a,uint32(l0)+536)
j=Fn30818(m,l1,v,l0+532)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j==0{goto h
}
*_i32(a,uint32(c))=0
k=j
goto e
f: *_i32(a,uint32(e))=0
b=g
goto b
g:h=0
*_i32(a,uint32(c))=h
if d&255!=142{goto i
}
i=h
j:b=i
goto b
i:i=d
goto j
h:b=0
goto b
}
func Fn31402(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=0
d= *_i32(a,uint32(l0)+8)
base.MemoryFill(m,l0+16,b,int32(84))
*_i32(a,uint32(l0)+136)=20122
*_i32(a,uint32(l0)+132)=20123
*_i32(a,uint32(l0)+128)=20124
*_i32(a,uint32(l0)+124)=20125
*_i32(a,uint32(l0)+120)=20126
*_i32(a,uint32(l0)+116)=20127
*_i32(a,uint32(l0)+108)=20128
*_i32(a,uint32(l0)+104)=20129
*_i32(a,uint32(l0)+100)=20130
*_i32(a,uint32(l0)+12)=d
*_i32(a,uint32(l0)+164)=20131
*_i32(a,uint32(l0)+160)=20132
*_i32(a,uint32(l0)+156)=20133
*_i32(a,uint32(l0)+152)=20134
*_i32(a,uint32(l0)+148)=20135
*_i32(a,uint32(l0)+144)=20136
c=l0+12
*_i32(a,uint32(l0)+112)=c
*_i32(a,uint32(l0)+140)=c
return b
}
func Fn31509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ak,b,o,E,g,al,h,R,am,F,G,H,p,i,S,an int32
var T,I,q,U,V,r,j,c,e,J,W,X,Y,s,t,Z int32
var u,k,v,ao,K,L,aa,w,ap,aq,ab,N,x,ac,ad,y int32
var l,d,f,O,ae,af,ag,z,A,ah,B,n,C,ar,P,Q int32
var ai,as,aj,D int32
ak=m.G0
b=ak-16
m.G0=b
o= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(l0))
if uint32(o)<=uint32(E){H=E
goto c
}
g=E
j:al=int32(*_u8(a,uint32(g)))
switch al{case 0,9,10,12,13,32:F=g
goto a
default:H=g
case 37:goto k
}
c: *_i32(a,uint32(l0))=H
p= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=p
i= *_i32(a,uint32(l0)+8)
if uint32(i)<=uint32(p){D=0
goto b
}
if l4!=0{goto l
}
ab=b+12
N=0
x= *_i32(a,uint32(ab))
if uint32(x)<uint32(i){goto m
}
ai=N
n: *_i32(a,uint32(l3))=ai
as= *_i32(a,uint32(b)+12)
aj=as
o: *_i32(a,uint32(l0))=aj
D=0
b:m.G0=b+16
return D
p:H=G
goto c
a:G=F+1
if uint32(G)<uint32(o){g=G
goto j
}
goto p
k:h=g+1
R=37
q:switch R-10{case 0,3:goto r
default:}
if o!=h{goto s
}
F=o
goto a
r:F=h-1
goto a
s:am=int32(*_u8(a,uint32(h)))
h=h+1
R=am
goto q
l:S=3
an=int32(*_u8(a,uint32(p)))
if an!=60{D=S
goto b
}
*_i32(a,uint32(b)+12)=p+1
T=b+12
I=0
q= *_i32(a,uint32(T))
if uint32(q)<uint32(i){goto t
}
aa=I
u: *_i32(a,uint32(l3))=aa
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=w
ap= *_i32(a,uint32(l0)+8)
if uint32(w)<uint32(ap){goto v
}
w:aj=w+1
goto o
t:U=l2<<1
V=i-q
if uint32(U)<uint32(V){goto x
}
r=V
y:if r==0{goto z
}
j=0
c=I
e=1
A:J=int32(*_u8(a,uint32(j+q)))
switch J{case 0,9,10,12,13,32:s=c
t=e
goto d
default:}
if base.I32_extend8_s(J)<0{u=j
k=c
v=e
goto e
}
W=int32(*_u8(a,uint32(J)+uint32(_consts[245])))
if 15<uint32(W){u=j
k=c
v=e
goto e
}
X=e<<4|W
if e&16==0{goto B
}
*_u8(a,uint32(l1+c))=uint8(X)
Y=1
s=c+Y
t=Y
d:Z=j+1
if r!=Z{j=Z
c=s
e=t
goto A
}
u=r
k=s
v=t
e:if v==1{K=u
L=k
goto f
}
ao=v<<4
*_u8(a,uint32(l1+k))=uint8(ao)
K=u
L=k+1
f: *_i32(a,uint32(T))=K+q
aa=L
goto u
x:r=U
goto y
z:K=0
L=I
goto f
B:s=c
t=X
goto d
v:aq=int32(*_u8(a,uint32(w)))
if aq!=62{D=S
goto b
}
goto w
m:ac=l2<<1
ad=i-x
if uint32(ac)<uint32(ad){goto C
}
y=ad
D:if y==0{goto E
}
l=0
d=N
f=1
F:O=int32(*_u8(a,uint32(l+x)))
switch O{case 0,9,10,12,13,32:z=d
A=f
goto g
default:}
if base.I32_extend8_s(O)<0{B=l
n=d
C=f
goto h
}
ae=int32(*_u8(a,uint32(O)+uint32(_consts[245])))
if 15<uint32(ae){B=l
n=d
C=f
goto h
}
af=f<<4|ae
if f&16==0{goto G
}
*_u8(a,uint32(l1+d))=uint8(af)
ag=1
z=d+ag
A=ag
g:ah=l+1
if y!=ah{l=ah
d=z
f=A
goto F
}
B=y
n=z
C=A
h:if C==1{P=B
Q=n
goto i
}
ar=C<<4
*_u8(a,uint32(l1+n))=uint8(ar)
P=B
Q=n+1
i: *_i32(a,uint32(ab))=P+x
ai=Q
goto n
C:y=ac
goto D
E:P=0
Q=N
goto i
G:z=d
A=af
goto g
}
func Fn31562(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,h,b,i,d,e,f,j,k,v,l,n,o,p,q,w int32
var r,g,s,t,u,x,y int32
if l0!=0{goto b
}
c=0
c:if uint32(c)<=uint32(l0){goto a
}
h=c-l0
if uint32(l1)<uint32(h){goto d
}
b=h
e:if b==0{goto a
}
i=0
if b!=1{goto f
}
s=i
t=l2
g:u=l0+s
x=int32(*_u8(a,uint32(u)))
y=x^int32(uint32(t)>>8)
*_u8(a,uint32(u))=uint8(y)
a:return
b:c=l0+l1
goto c
d:b=l1
goto e
f:d=i
e=l2
h:f=l0+d
j=int32(*_u8(a,uint32(f)))
k=8
v=j^int32(uint32(e)>>(uint(k)%32))
*_u8(a,uint32(f))=uint8(v)
l=f+1
n=int32(*_u8(a,uint32(l)))
o=52845
p=22719
q=(e+j)*o+p
w=n^int32(uint32(q)>>(uint(k)%32))
*_u8(a,uint32(l))=uint8(w)
r=(q+n)*o+p
g=d+2
if b&-2!=g{d=g
e=r
goto h
}
if b&1==0{goto a
}
s=g
t=r
goto g
}
func Fn31601(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,v,h,w,x,c,i,y,d,e,j,z,k,l,f int32
var n,o,p,q,A,r,s,B,t,C,u int32
g=0
if l0!=l1{goto a
}
b:u=0
c:return u
a:b= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l1)+4)
if v<b{goto d
}
c=b
e:i= *_i32(a,uint32(l1)+12)
if c<=0{goto f
}
y= *_i32(a,uint32(l0)+12)
d=i
e=y
j=g
g:z= *_i32(a,uint32(e))
*_i32(a,uint32(d))=z
k=4
l=d+k
f=j+1
n= *_i32(a,uint32(l0))
if f<n{d=l
e=e+k
j=f
goto g
}
o=l
p=n
q=f
h:A= *_i32(a,uint32(l1))
r=A-q
if 0<r{goto i
}
t=p
j: *_i32(a,uint32(l1))=t
C= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=C
goto b
d:h=Fn31607(m,l1,b)
a=m.M
w=m.ExcPending
if w!=0{goto k
}
if h!=0{u=h
goto c
}
x= *_i32(a,uint32(l0))
c=x
goto e
k:return 0
f:o=i
p=c
q=g
goto h
i:s=r<<2
if s!=0{goto l
}
m:B= *_i32(a,uint32(l0))
t=B
goto j
l:base.MemoryFill(m,o,int32(0),s)
goto m
}
func Fn31607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,d,e,f,g,o,p,q,r,s,t,b,h,i int32
var j,c,u int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
if l1<0{goto d
}
d= *_i32(a,uint32(l0)+4)
if l1<=d{goto a
}
e=2
f=l1<<(uint(e)%32)
g= *_i32(a,uint32(l0)+12)
if g!=0{goto e
}
r= *(*int32)(unsafe.Add(a,_consts[246]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
b=s
g:if b==0{goto h
}
*_i32(a,uint32(l0)+12)=b
h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l1
i=l1-h
if i<=0{goto a
}
j=i<<2
if j==0{goto a
}
base.MemoryFill(m,b+h<<2,int32(0),j)
a:c=0
b:u=m.G0
m.G0=u+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:c= -3
goto b
e:o= *(*int32)(unsafe.Add(a,_consts[247]))
p=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,g,d<<(uint(e)%32),f)
a=m.M
q=m.ExcPending
if q==0{b=p
goto g
}
f:return 0
h:c= -2
goto b
}
func Fn31679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,c,ai,aj,ak,N,al,am,an,ao,ap,aq,ar,O,as,at int32
var b,au,P,Q,R,u,v,k,S,w,T,x,y,l,U,z int32
var V,n,A,o,W,B,X,C,Y,d,e,f,i,av,D,p int32
var q,E,Z,F,aa,ab,G,r,s,H,ac,ad,ae,I,t,J int32
var af,K,ag,ah,L,g,h,aw,ax,ay int32
_=ao
j=m.G0
c=j+ -64
m.G0=c
*_i32(a,uint32(c)+12)=0
ai=Fn35390(m,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l3))
if 0<ak{goto d
}
N=0
*_u8(a,uint32(c)+24)=uint8(N)
*_i32(a,uint32(c)+20)=N
*_i32(a,uint32(c)+16)=25833332
al=Fn34402(m,j+-36,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn31671(m,ai,j+-48,0,j+-52,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(c)+16)=25833332
ao=Fn34397(m,al)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l3))
if 0<aq{goto d
}
ar= *_i32(a,uint32(c)+12)
O= *_i32(a,uint32(ar)+16)
as= *_i32(a,uint32(O))
at= *_i32(a,uint32(as)+92)
b=m.T0[at].(func(*base.Module,int32)int32)(m,O)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if(l1^b)&3!=0{goto j
}
P=0
Q=base.B2i32(l2!=P)
if b&3==P{goto k
}
if l2==0{goto l
}
R=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1))=uint8(R)
if R==0{goto m
}
u=1
v=l1+u
k=l2-u
S=0
w=b+u
if w&3==S{goto e
}
if k==0{goto e
}
T=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(T)
if T==0{g=k
h=v
goto b
}
x=2
y=l1+x
l=l2-x
U=0
z=b+x
if z&3==U{goto f
}
if l==0{goto f
}
V=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(V)
if V==0{g=l
h=y
goto b
}
n=3
A=l1+n
o=l2-n
W=0
B=b+n
if B&n==W{goto g
}
if o==0{goto g
}
X=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(X)
if X==0{g=o
h=A
goto b
}
C=4
Y=l2-C
d=Y
e=l1+C
f=b+C
i=base.B2i32(Y!=0)
c:if i==0{L=e
goto h
}
av=int32(*_u8(a,uint32(f)))
if av==0{goto n
}
if uint32(d)<4{r=d
s=e
H=f
goto i
}
D=d
p=e
q=f
o:E= *_i32(a,uint32(q))
Z= -2139062144
if(16843008-E|E)&Z!=Z{ac=D
ad=p
ae=q
goto p
}
*_i32(a,uint32(p))=E
F=4
aa=p+F
ab=q+F
G=D-F
if 3<uint32(G){D=G
p=aa
q=ab
goto o
}
r=G
s=aa
H=ab
i:if r==0{L=s
goto h
}
ac=r
ad=s
ae=H
p:I=ac
t=ad
J=ae
q:af=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(t))=uint8(af)
if af==0{goto r
}
K=1
ag=t+K
ah=I-K
if ah!=0{I=ah
t=ag
J=J+K
goto q
}
L=ag
h:g=0
h=L
b:if g!=0{goto s
}
t:aw= *_i32(a,uint32(c)+12)
Fn34825(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u8(a,uint32(l1+l2-1)))
if ay==0{goto d
}
*_i32(a,uint32(l3))=15
d:m.G0=c- -64
return
a:return
j:r=l2
s=l1
H=b
goto i
k:d=l2
e=l1
f=b
i=Q
goto c
l:d=l2
e=l1
f=b
i=Q
goto c
m:g=l2
h=l1
goto b
e:d=k
e=v
f=w
i=base.B2i32(k!=S)
goto c
f:d=l
e=y
f=z
i=base.B2i32(l!=U)
goto c
g:d=o
e=A
f=B
i=base.B2i32(o!=W)
goto c
n:g=d
h=e
goto b
r:g=I
h=t
goto b
s:base.MemoryFill(m,h,int32(0),g)
goto t
}
func Fn31756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,l,c,n,b,o,p,q,r,s,t,u,d int32
var e,v,w,x,f,y,g,z int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l2))
if k<=0{goto e
}
g=0
f:z=m.G0
m.G0=z+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:Fn35368(m,28246928)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(l0))
if c!=0{e=c
goto b
}
Fn33793(m,11,20422)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=Fn34278(m,8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto g
}
c:d=0
*_i32(a,uint32(l0))=d
f=d
h:y= *(*int32)(unsafe.Add(a,_consts[248]))
Fn37808(m,y)
a=m.M
g=f
goto f
a:return 0
b:v= *_i32(a,uint32(e)+4)
w=Fn35250(m,v,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto h
g: *_i32(a,uint32(b))=25833504
p=Fn35242(m,20423,20424,0,32,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+4)=p
r= *_i32(a,uint32(l2))
if r<=0{e=b
goto b
}
s= *_i32(a,uint32(b))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn31757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,h,i,c,j,b,k,l,n,o,p,q,r,d int32
var s,t,u,v int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l3))
if h<=0{goto e
}
f:v=m.G0
m.G0=v+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn35368(m,28246928)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c= *_i32(a,uint32(l0))
if c!=0{d=c
goto b
}
Fn33793(m,11,20422)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=Fn34278(m,8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto g
}
c: *_i32(a,uint32(l0))=0
h:u= *(*int32)(unsafe.Add(a,_consts[248]))
Fn37808(m,u)
a=m.M
goto f
a:return
b:s= *_i32(a,uint32(d)+4)
Fn35257(m,s,l1,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
g: *_i32(a,uint32(b))=25833504
l=Fn35242(m,20423,20424,0,32,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+4)=l
o= *_i32(a,uint32(l3))
if o<=0{d=b
goto b
}
p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn31793(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,c,j,k,l,f,n,b,o,e,p,d,g,h,q,r int32
var s,t,u,v,w,x int32
_=s
i=m.G0
c=i-80
m.G0=c
j= *(*int32)(unsafe.Add(a,_consts[249]))
if j==2{goto b
}
k=Fn35370(m,28246984)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto b
}
f=Fn34278(m,136)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f==0{goto c
}
*_i32(a,uint32(c)+12)=25835628
b=c+16
o=8
*_u16(a,uint32(b)+4)=uint16(o)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto d
}
d=Fn35766(m,e)
a=m.M
g=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
h=g| -32
f: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+1
g:q=Fn33420(m,f,28800000,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[250]))=q
s=Fn35521(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=u
h:Fn33793(m,9,20432)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn35371(m,28246984)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b: *_i32(a,uint32(l0)+8)=28246968
*_i32(a,uint32(l0)+4)=28246964
x= *(*int32)(unsafe.Add(a,_consts[250]))
*_i32(a,uint32(l0))=x
m.G0=c+80
return
a:return
c: *(*int32)(unsafe.Add(a,_consts[250]))=0
goto h
d:p=2
*_u16(a,uint32(b)+4)=uint16(p)
goto g
e:h=g&31|d<<5
goto f
}
func Fn31855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,i,e,f float64
var j,k,l,c,g,n,o,b,p,h,q,r,s,t,u,v int32
var w,x,y,z,A,B,C int32
d=float64(0)
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
c=l-16
m.G0=c
g= *_i32(a,uint32(l0)+76)
if g==0{f=d
goto b
}
n= *_i32(a,uint32(g))
o= *_i32(a,uint32(n)+12)
b=m.T0[o].(func(*base.Module,int32)int32)(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{f=d
goto b
}
h= *_i32(a,uint32(l3)+4)
base.MemoryFill(m,b+4,int32(0),int32(120))
q=2
*_u8(a,uint32(b)+124)=uint8(q)
r=int32(*_u8(a,uint32(b)+140))
s=r&240
*_u8(a,uint32(b)+140)=uint8(s)
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+44)
m.T0[u].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,b,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l3)+4)
if h==w{e=d
goto c
}
*_i32(a,uint32(c)+12)=0
i=Fn31681(m,b,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+12)
if y<=0{e=i
goto c
}
*_i32(a,uint32(l3)+8)=h
*_i32(a,uint32(l3)+4)=h
e=float64(0)
c:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=e
b:Fn32053(m,l2,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn31945(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,g,o,h,p,i,e,q,f,j,r,k,s,t int32
var l,u,v,d,w,x,y int32
_=w
n=m.G0
c=n-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
g=int32(*_u16(a,uint32(l1)+4))
if g&1!=0{goto d
}
h=int32(*_u16(a,uint32(b)+468))
if h&1!=0{d=b
goto b
}
p= *_i32(a,uint32(l1)+8)
i=base.I32_extend16_s(g)
if i<0{goto e
}
e=i>>5
f:q= *_i32(a,uint32(b)+472)
f=base.I32_extend16_s(h)
if f<0{goto g
}
j=f>>5
h:if e!=j{d=b
goto b
}
r= *_i32(a,uint32(b)+480)
if f&2!=0{goto i
}
k=r
j:s= *_i32(a,uint32(l1)+16)
t=int32(*_u16(a,uint32(l1)+4))
if t&2!=0{goto k
}
l=s
l:u=Fn37983(m,l,k,e<<1)
a=m.M
if u==0{goto a
}
v= *_i32(a,uint32(l0)+112)
d=v
b:w=Fn35527(m,d+464,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
a:m.G0=c+16
return
d:o=int32(*_u16(a,uint32(b)+468))
if o&1==0{d=b
goto b
}
goto a
e:e=p
goto f
g:j=q
goto h
i:k=b+470
goto j
k:l=l1+6
goto l
c:return
}
func Fn31948(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,g,o,h,p,i,e,q,f,j,r,k,s,t int32
var l,u,v,d,w,x,y int32
_=w
n=m.G0
c=n-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
g=int32(*_u16(a,uint32(l1)+4))
if g&1!=0{goto d
}
h=int32(*_u16(a,uint32(b)+596))
if h&1!=0{d=b
goto b
}
p= *_i32(a,uint32(l1)+8)
i=base.I32_extend16_s(g)
if i<0{goto e
}
e=i>>5
f:q= *_i32(a,uint32(b)+600)
f=base.I32_extend16_s(h)
if f<0{goto g
}
j=f>>5
h:if e!=j{d=b
goto b
}
r= *_i32(a,uint32(b)+608)
if f&2!=0{goto i
}
k=r
j:s= *_i32(a,uint32(l1)+16)
t=int32(*_u16(a,uint32(l1)+4))
if t&2!=0{goto k
}
l=s
l:u=Fn37983(m,l,k,e<<1)
a=m.M
if u==0{goto a
}
v= *_i32(a,uint32(l0)+112)
d=v
b:w=Fn35527(m,d+592,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
a:m.G0=c+16
return
d:o=int32(*_u16(a,uint32(b)+596))
if o&1==0{d=b
goto b
}
goto a
e:e=p
goto f
g:j=q
goto h
i:k=b+598
goto j
k:l=l1+6
goto l
c:return
}
func Fn31950(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,g,o,h,p,i,e,q,f,j,r,k,s,t int32
var l,u,v,d,w,x,y int32
_=w
n=m.G0
c=n-16
m.G0=c
b= *_i32(a,uint32(l0)+112)
if b==0{goto a
}
g=int32(*_u16(a,uint32(l1)+4))
if g&1!=0{goto d
}
h=int32(*_u16(a,uint32(b)+248))
if h&1!=0{d=b
goto b
}
p= *_i32(a,uint32(l1)+8)
i=base.I32_extend16_s(g)
if i<0{goto e
}
e=i>>5
f:q= *_i32(a,uint32(b)+252)
f=base.I32_extend16_s(h)
if f<0{goto g
}
j=f>>5
h:if e!=j{d=b
goto b
}
r= *_i32(a,uint32(b)+260)
if f&2!=0{goto i
}
k=r
j:s= *_i32(a,uint32(l1)+16)
t=int32(*_u16(a,uint32(l1)+4))
if t&2!=0{goto k
}
l=s
l:u=Fn37983(m,l,k,e<<1)
a=m.M
if u==0{goto a
}
v= *_i32(a,uint32(l0)+112)
d=v
b:w=Fn35527(m,d+244,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(c)+12)=0
Fn31908(m,l0,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
a:m.G0=c+16
return
d:o=int32(*_u16(a,uint32(b)+248))
if o&1==0{d=b
goto b
}
goto a
e:e=p
goto f
g:j=q
goto h
i:k=b+250
goto j
k:l=l1+6
goto l
c:return
}
func Fn31994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,b,c,i,j,k,l,n,o,p,d,q,r,s,t int32
var u,v,w,f,x,y,z,A,g,B,C,D int32
_,_,_=l,o,t
e=0
h=m.G0
b=h-80
m.G0=b
*_i32(a,uint32(b)+76)=e
*_i32(a,uint32(b)+28)=40
*_u16(a,uint32(b)+32)=uint16(e)
*_i32(a,uint32(b)+24)=b+33
c=b+16
*_i32(a,uint32(c))=l0
if l0==e{goto c
}
i=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(c)+4)=i
d:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(c)+4)
l=Fn34270(m,b+24,j,k,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn34273(m,b+24,95,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=b+8
*_i32(a,uint32(d))=l1
if l1==0{goto e
}
q=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(d)+4)=q
f:r= *_i32(a,uint32(d))
s= *_i32(a,uint32(d)+4)
t=Fn34270(m,b+24,r,s,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[251]))
w= *_i32(a,uint32(b)+24)
f=Fn35250(m,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f==0{goto g
}
g=f
h:B=int32(*_u8(a,uint32(b)+32))
if B!=0{goto i
}
b:m.G0=b+80
return g
c: *_i32(a,uint32(c)+4)=0
goto d
a:return 0
e: *_i32(a,uint32(d)+4)=0
goto f
g:y= *(*int32)(unsafe.Add(a,_consts[251]))
z=Fn35250(m,y,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto h
i:C= *_i32(a,uint32(b)+24)
Fn34280(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn32164(m*base.Module){a:=m.M
var e,r,b,j,s,t,u,v,w,c,x,k,d,y,f,z int32
var l,n,A,B,h,C,D,E,F,G,H,I,J,K int32
var L,N,o,O int64
var g,p,q,i,P float64
_,_,_=u,y,J
e=0
r=m.G0
b=r-288
m.G0=b
*_i32(a,uint32(b)+284)=e
j=Fn34401(m,b+12,8436105,e,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn32149(m,b+48,j,b+284)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn34397(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+284)
if w<=0{goto e
}
f:J=Fn31667(m,b+48)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+288
return
}
a:return
e:c=b+48
x=m.G0
k=16
d=x-k
m.G0=d
y=Fn37732(m,d)
a=m.M
L= *_i64(a,uint32(d))
N= *_i64(a,uint32(d)+8)
m.G0=d+k
o=1000
O=base.I64_div_s(N,o)
g=base.F64_convert_i64_s(L*o+O)
f=b+284
z= *_i32(a,uint32(f))
if z<=0{goto g
}
b:E= *_i32(a,uint32(b)+284)
if E<=0{goto h
}
c:P=Fn31681(m,b+48,b+284)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*float64)(unsafe.Add(a,_consts[252]))=P
H=Fn31686(m,b+48,1,b+284)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[253]))=H
goto f
i: *_i32(a,uint32(f))=1
goto b
g:p=float64(1.838821689216e+17)
if base.F64_gt(g,p)!=0{goto j
}
q=float64(-1.84303902528e+17)
if base.F64_lt(g,q)!=0{goto k
}
A=Fn34592(m,g)
a=m.M
if A!=0{goto i
}
B=int32(*_u8(a,uint32(c)+140))
i=g
h=B
d: *_f64(a,uint32(c)+128)=i
C=h&240|9
*_u8(a,uint32(c)+140)=uint8(C)
base.MemoryFill(m,b+52,int32(0),int32(120))
D=2
*_u8(a,uint32(c)+124)=uint8(D)
goto b
j:l=int32(*_u8(a,uint32(c)+140))
if l&16!=0{i=p
h=l
goto d
}
*_i32(a,uint32(f))=1
goto b
k:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{i=q
h=n
goto d
}
*_i32(a,uint32(f))=1
goto b
h:Fn31703(m,b+48,1,-80,b+284)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
goto c
}
func Fn32272(m*base.Module,l0 int32)int32{a:=m.M
var g,i,f,b,j,d,e,k,h,l,c int32
g=0
i= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(l0)+4))
if f<g{goto c
}
b=f>>5
d:if b==0{c=g
goto b
}
j= *_i32(a,uint32(l0)+16)
if f&2!=0{goto e
}
d=j
f:e=int32(*_u16(a,uint32(d)))
if e!=104{goto g
}
if b<2{goto a
}
h:k=int32(*_u16(a,uint32(d)+2))
if k|32!=105{goto a
}
h=1
if b==2{c=h
goto b
}
l=int32(*_u16(a,uint32(d)+4))
switch l-65{case 0,4,32,36:goto a
default:c=h
}
b:return c
c:b=i
goto d
a:c=base.B2i32(e==73)
goto b
e:d=l0+6
goto f
g:if base.B2i32(e==72)&base.B2i32(2<=b)!=0{goto h
}
if e==105{c=1
goto b
}
goto a
goto a
}
func Fn32273(m*base.Module,l0 int32)int32{b:=m.M
var h,i,g,c,d,j,e,f,k,l,n,a int32
h=0
i= *(*int32)(unsafe.Add(b,uint32(l0)+8))
g=int32(*(*int16)(unsafe.Add(b,uint32(l0)+4)))
if g<h{goto d
}
c=g>>5
e:if c==0{a=h
goto a
}
d=1
j= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if g&2!=0{goto f
}
e=j
g:f=int32(*(*uint16)(unsafe.Add(b,uint32(e))))
switch f-104{case 0:goto h
case 1,2,3,4,5,6:goto i
case 7:a=d
goto a
default:}
if f==56{a=d
goto a
}
if f==79{a=d
goto a
}
i:if base.B2i32(f==72)&base.B2i32(2<=c)!=0{goto c
}
if c<2{goto b
}
if f!=49{goto b
}
k=int32(*(*uint16)(unsafe.Add(b,uint32(e)+2)))
if k!=49{goto b
}
if c==2{a=d
goto a
}
l=int32(*(*uint16)(unsafe.Add(b,uint32(e)+4)))
if l==32{a=d
goto a
}
b:return 0
a:return a
d:c=i
goto e
c:n=int32(*(*uint16)(unsafe.Add(b,uint32(e)+2)))
a=base.B2i32((n-79)&65503==0)
goto a
h:if c<2{goto b
}
goto c
f:e=l0+6
goto g
}
func Fn32277(m*base.Module,l0 int32)int32{a:=m.M
var f,c,b,g,h,i,j,k,l,n,o,p,q,d,r,s int32
var e,t,u,v,w,x,y int32
_,_,_,_,_,_=n,p,r,t,v,x
f=m.G0
c=f-144
m.G0=c
b=Fn34278(m,280)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
b:m.G0=c+144
return b
a:return 0
c:h= *_i32(a,uint32(l0)+140)
i=Fn35514(m,c+80,l0+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35514(m,c+12,l0+76)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b))=25849596
n=Fn35514(m,b+8,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35514(m,b+76,k)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+140)=h
*_i32(a,uint32(b))=25849456
d=148
r=Fn35514(m,b+d,l0+d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=216
t=Fn35514(m,b+e,l0+e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34827(m,c+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn34827(m,c+76)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn32442(m*base.Module,l0 int32){a:=m.M
var d,h,f,e,i,g,b,j,k,l,n int32
var c int64
_=l
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=2
d=l0+16
h=17
*_u8(a,uint32(d)+10)=uint8(h)
f=0
*_u16(a,uint32(d)+8)=uint16(f)
*_i32(a,uint32(d)+4)=f
*_i32(a,uint32(d))=25849780
e=l0+28
i=17
*_u8(a,uint32(e)+10)=uint8(i)
g=0
*_u16(a,uint32(e)+8)=uint16(g)
*_i32(a,uint32(e)+4)=g
*_i32(a,uint32(e))=25849780
b=0
*_u8(a,uint32(l0)+108)=uint8(b)
*_i32(a,uint32(l0)+88)= -2
j=65533
*_u16(a,uint32(l0)+76)=uint16(j)
*_i32(a,uint32(l0)+72)=4
*_i32(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+40)=b
c=0
*_i64(a,uint32(l0)+168)=c
*_u16(a,uint32(l0)+164)=uint16(b)
*_i64(a,uint32(l0)+156)=c
*_i32(a,uint32(l0)+132)=2
*_u8(a,uint32(l0)+128)=uint8(b)
*_i64(a,uint32(l0)+120)=38654705671
*_i64(a,uint32(l0)+112)=c
k=65535
*_u16(a,uint32(l0)+100)=uint16(k)
*_i64(a,uint32(l0)+136)=c
*_i64(a,uint32(l0)+144)=c
*_u16(a,uint32(l0)+152)=uint16(b)
*_i64(a,uint32(l0)+176)=12884901888
l=Fn34399(m,l0+184)
a=m.M
n=m.ExcPending
if n!=0{return
}
return
}
func Fn32444(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,c,l,d,e,n,f,o,g,p,h,q,r,i int32
var s,t int32
var u,v,w,x int64
_=s
j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=j
u= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=u
b=16
Fn32292(m,l0+b,l1+b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=28
Fn32292(m,l0+c,l1+c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=40
base.MemoryCopy(m,l0+d,l1+d,int32(69))
e=112
Fn32716(m,l0+e,l1+e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
v= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+128)=v
w= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+120)=w
f=136
Fn32606(m,l0+f,l1+f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=148
Fn32723(m,l0+g,l1+g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=160
Fn32723(m,l0+h,l1+h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1)+180)
*_i32(a,uint32(l0)+180)=r
x= *_i64(a,uint32(l1)+172)
*_i64(a,uint32(l0)+172)=x
i=184
s=Fn34405(m,l0+i,l1+i)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
}
func Fn32519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,b,f,k,l,n,o,p,e,g,q,h,r,s,t,u int32
var v,w,c,d,i,x,y,z,A,B,C int32
_,_,_,_=n,s,v,B
j=m.G0
b=j-112
m.G0=b
f=Fn34402(m,b+12,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
Fn32513(m,b+48,f,l2,l5)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n=Fn34397(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(b)+56)
e=int32(*_i16(a,uint32(b)+52))
if e<0{goto c
}
g=e>>5
d:if g!=1{goto e
}
q= *_i32(a,uint32(b)+64)
if e&2!=0{goto f
}
h=q
g:r=int32(*_u16(a,uint32(h)))
switch r-48{case 0:goto h
case 1:goto i
default:}
e:c=b+48
*_i32(a,uint32(l0))=26254004
d=int32(*_i16(a,uint32(c)+4))
*_u16(a,uint32(l0)+4)=uint16(d)
if d&2!=0{goto j
}
x= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+16)=x
y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+12)=y
if d<0{goto k
}
l:A=1
*_u16(a,uint32(c)+4)=uint16(A)
*_i64(a,uint32(c)+12)=0
a:B=Fn35521(m,b+48)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+112
return
}
b:return
c:g=p
goto d
i:if l4==0{goto m
}
v=Fn35514(m,l0,l4+640)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
h:s=Fn35514(m,l0,l3+640)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
f:h=b+54
goto g
m:u=2
*_u16(a,uint32(l0)+4)=uint16(u)
*_i32(a,uint32(l0))=26254004
goto a
j:if l0==c{goto a
}
i=d>>5<<1
if i==0{goto a
}
base.MemoryCopy(m,l0+6,b+54,i)
goto a
k:z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=z
goto l
}
func Fn32529(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_,_,_,_,_,_=b,d,f,h,j,l,o,q
*_i32(a,uint32(l0)+4)=25856488
*_i32(a,uint32(l0))=25856464
*_i32(a,uint32(l0)+680)=25857368
b=Fn35521(m,l0+684)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+584)=25857368
d=Fn35521(m,l0+588)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+488)=25857368
f=Fn35521(m,l0+492)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+392)=25857368
h=Fn35521(m,l0+396)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+296)=25857368
j=Fn35521(m,l0+300)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+200)=25857368
l=Fn35521(m,l0+204)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+104)=25857368
o=Fn35521(m,l0+108)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+8)=25857368
q=Fn35521(m,l0+12)
a=m.M
r=m.ExcPending
if r==0{return l0
}
a:return 0
}
func Fn32797(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,u,i,K,f,L,j,k,N,c,v,l,w,O,n,g int32
var o,x,y,z,b,P,A,p,Q,d,R,q,r,B,C,s int32
var D,t,E,F,G,H,I,e,J int32
h=int32(*_i16(a,uint32(l0)+4))
u=int32(*_u16(a,uint32(l1)+4))
if u&1!=0{goto b
}
i=0
K= *_i32(a,uint32(l0)+8)
if h<i{goto c
}
f=h>>5
d:L= *_i32(a,uint32(l1)+16)
j=base.I32_extend16_s(u)
if j&2!=0{goto e
}
k=L
f:N= *_i32(a,uint32(l1)+8)
if j<0{goto g
}
c=j>>5
h:v=0
if v<c{goto i
}
l=v
j:w=int32(*_u16(a,uint32(l0)+4))
if w&1!=0{e=255
goto a
}
O= *_i32(a,uint32(l0)+8)
n=base.I32_extend16_s(w)
if n<0{goto k
}
g=n>>5
l:if i<g{goto m
}
o=g
n:x=g-o
if f<x{goto o
}
y=x
p:z=0
if z<=f{goto q
}
b=z
r:if k==0{goto s
}
P= *_i32(a,uint32(l0)+16)
A=c&(c>>31)<<1
p=k+A
if l<0{goto t
}
d=l
u:R=base.B2i32(b<d)
q=base.B2i32(d<b)-R
if b<d{goto v
}
r=d
w:if r<=0{e=q
goto a
}
if n&2!=0{goto x
}
B=P
y:C=o<<1+B
if C==p{e=q
goto a
}
s=C
D=r+1
t=p
z:E=int32(*_u16(a,uint32(s)))
F=int32(*_u16(a,uint32(t)))
if E==F{goto A
}
e=int32(uint32(E-F)>>15)|1
a:J=base.I32_extend8_s(e)
B:return J
b:return(h^ -1)&1
c:f=K
goto d
e:k=l1+6
goto f
g:c=N
goto h
i:l=c
goto j
k:g=O
goto l
m:o=i
goto n
o:y=f
goto p
q:b=y
goto r
s:J=base.I32_extend8_s(base.B2i32(b!=0))
goto B
t:Q=Fn35766(m,p+A)
a=m.M
d=Q
goto u
v:r=b
goto w
x:B=l0+6
goto y
A:G=2
H=1
I=D-H
if H<I{s=s+G
D=I
t=t+G
goto z
}
e=q
goto a
}
func Fn33158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,f,k,l,g,n,b,o,h,i,d int32
var c int64
e=0
j= *_i32(a,uint32(l1))
if e<j{d=e
goto a
}
f= *_i32(a,uint32(l0)+128)
if f==0{goto c
}
i=f
d: *_i32(a,uint32(l0)+16)=i
d=1
a:return d
c:k=Fn34499(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
g=0
n= *_i32(a,uint32(l1))
if g<n{d=g
goto a
}
b=Fn34278(m,84)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if b==0{goto e
}
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+72)=c
*_i32(a,uint32(b)+80)=0
*_i32(a,uint32(b)+28)=301989888
*_i32(a,uint32(b)+24)=k
*_i32(a,uint32(l0)+128)=b
i=b
goto d
b:return 0
e: *_i32(a,uint32(l1))=7
h=0
*_i32(a,uint32(l0)+128)=h
return h
}
func Fn33746(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,f,p,q,r,s,t,g,u,h,v,i,d,w,e int32
var j,k,x,l,y,z,n,A,B,C,D,E,b int32
c=0
if l0==l1{goto b
}
o= *_i32(a,uint32(l0))
f=4
p= *_i32(a,uint32(o-f))
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r-f))
t= *_i32(a,uint32(s)+4)
if q!=t{b=c
goto a
}
g=int32(*_u16(a,uint32(l0)+8))
if g&1!=0{goto c
}
h=int32(*_u16(a,uint32(l1)+8))
if h&1!=0{b=c
goto a
}
v= *_i32(a,uint32(l0)+12)
i=base.I32_extend16_s(g)
if i<0{goto d
}
d=i>>5
e:w= *_i32(a,uint32(l1)+12)
e=base.I32_extend16_s(h)
if e<0{goto f
}
j=e>>5
g:if d!=j{b=c
goto a
}
k=l0+4
x= *_i32(a,uint32(l1)+20)
if e&2!=0{goto h
}
l=x
i:y= *_i32(a,uint32(k)+16)
z=int32(*_u16(a,uint32(k)+4))
if z&2!=0{goto j
}
n=y
k:A=Fn37983(m,n,l,d<<1)
a=m.M
if base.B2i32(A==0)==0{b=c
goto a
}
l:B= *_i32(a,uint32(l0)+68)
C= *_i32(a,uint32(l1)+68)
if B!=C{b=c
goto a
}
D= *_i32(a,uint32(l0)+72)
E= *_i32(a,uint32(l1)+72)
b=base.B2i32(D==E)
a:return b
b:return 1
c:u=int32(*_u16(a,uint32(l1)+8))
if u&1!=0{goto l
}
b=c
goto a
d:d=v
goto e
f:j=w
goto g
h:l=l1+10
goto i
j:n=l0+10
goto k
}
func Fn34175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,j,k,l,n,o,c,d,b,e,p,q,r,s int32
var f,t,u,v,w int32
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l3))
if 0<j{goto b
}
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(k)+32)
n=m.T0[l].(func(*base.Module,int32)int32)(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
c= *_i32(a,uint32(l2))
if c<0{goto a
}
d= *_i32(a,uint32(l2)+8)
if d<c{goto a
}
b= *_i32(a,uint32(l2)+12)
if b<d{goto a
}
e= *_i32(a,uint32(l2)+4)
if e<b{goto a
}
if e<=n{goto f
}
a: *_i32(a,uint32(l3))=1
g:w=m.G0
m.G0=w+32
return
e:base.Wasm_trap_unreachable()
for{}
b:goto g
c:return
f:if b!=0{goto h
}
d:f=1
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+48)
m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1,l2,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
goto b
h:p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(p)+36)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l1,b-1)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r&64512==55296{goto b
}
goto d
goto d
}
func Fn34432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,Q,R,S,f,T,U,V,i,W,v,X,Y,b,e,j int32
var Z,w,q,r,x,aa,y,z,A,B,C,D,E,c,d,F int32
var ab,G,ac,H,ad,I,ae,k,af,ag,ah,ai,J,aj,l,ak int32
var K,g,al,h,n,am,s,t,L,o,N,an,u,O,P int32
p=0
Q=m.G0
R=m.G4
if Q-R<65536{goto f
}
S=m.G0
f=S-16
m.G0=f
T= *_i32(a,uint32(l1))
if T<=0{goto g
}
P=p
h:m.G0=f+16
return P
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(f)+12)=0
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+20)
i=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,l0,f+12,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v= *_i32(a,uint32(f)+12)
if i==0{u=p
goto b
}
X= *_i32(a,uint32(l1))
if 0<X{u=p
goto b
}
if v<0{goto i
}
b=v
j:e=l0+4
j=Fn35525(m,e,b+1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if j==0{goto k
}
if b<=0{goto c
}
w=b&7
if w==0{goto l
}
q=i
r=j
x=w
m:aa=int32(*_u8(a,uint32(q)))
*_u16(a,uint32(r))=uint16(aa)
y=r+2
z=1
A=q+z
B=x-z
if B!=0{q=A
r=y
x=B
goto m
}
C=A
D=y
E=b& -8
n:if uint32(b)<8{goto c
}
c=C
d=D
F=E+8
o:ab=int32(*_u8(a,uint32(c)))
*_u16(a,uint32(d))=uint16(ab)
G=2
ac=int32(*_u8(a,uint32(c+1)))
*_u16(a,uint32(d+G))=uint16(ac)
H=4
ad=int32(*_u8(a,uint32(c+G)))
*_u16(a,uint32(d+H))=uint16(ad)
I=6
ae=int32(*_u8(a,uint32(c+3)))
*_u16(a,uint32(d+I))=uint16(ae)
k=8
af=int32(*_u8(a,uint32(c+H)))
*_u16(a,uint32(d+k))=uint16(af)
ag=int32(*_u8(a,uint32(c+5)))
*_u16(a,uint32(d+10))=uint16(ag)
ah=int32(*_u8(a,uint32(c+I)))
*_u16(a,uint32(d+12))=uint16(ah)
ai=int32(*_u8(a,uint32(c+7)))
*_u16(a,uint32(d+14))=uint16(ai)
J=F-k
if k<J{c=c+k
d=d+16
F=J
goto o
}
c:aj=0
*_u16(a,uint32(j+b<<1))=uint16(aj)
if b< -1{goto d
}
l=int32(*_u16(a,uint32(e)+4))
if l&16==0{goto d
}
ak= *_i32(a,uint32(e)+12)
K=l&2
if K!=0{goto p
}
g=ak
q:if b== -1{goto r
}
if b<g{goto s
}
L=g
t:o=L
u:if o<=1023{goto v
}
*_i32(a,uint32(e)+8)=o
N=l| -32
w:an=N&65519
*_u16(a,uint32(e)+4)=uint16(an)
d:u=e
b:O=u
x:P=O
goto h
a:return 0
i:Y=Fn37997(m,i)
a=m.M
b=Y
goto j
k: *_i32(a,uint32(l1))=7
O=0
goto x
l:C=i
D=j
E=b
goto n
p:g=29
goto q
r:al= *_i32(a,uint32(e)+16)
if K!=0{goto y
}
h=al
z:if g<=0{t=h
goto e
}
n=h
A:am=int32(*_u16(a,uint32(n)))
if am==0{t=n
goto e
}
s=n+2
if uint32(s)<uint32(h+g<<1){n=s
goto A
}
t=s
e:o=(t-h)>>1
goto u
y:h=l0+10
goto z
s:L=b
goto t
v:N=l&31|o<<5
goto w
}
func Fn34711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,i,f,b,c,g,j,k,l,h,n,o,p,q,r int32
var s int64
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+8)
i= *_i32(a,uint32(e))
if 0<i{goto a
}
f= *_i32(a,uint32(l0)+712)
if 99<=f{goto c
}
*_i32(a,uint32(l0)+712)=f+1
g=Fn34278(m,120)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if g!=0{goto d
}
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+8)
*_i32(a,uint32(q))=7
r= *_i32(a,uint32(l0)+712)
*_i32(a,uint32(l0+r<<2+312))=0
a:return 0
c: *_i32(a,uint32(e))=66051
b= *_i32(a,uint32(d)+12)
if b==0{goto a
}
c=0
*_u16(a,uint32(b)+40)=uint16(c)
*_u16(a,uint32(b)+8)=uint16(c)
s= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(b))=s
return c
b:return 0
d:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+8)
h=Fn34699(m,g,l1,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l0)+712)
*_i32(a,uint32(l0+o<<2+312))=h
return h
}
func Fn34760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,i,b,j,k,c,l,n,o,p,q,r,s,t,u int32
var v,w,f,x,y,z,d,A,B,C,D,E,F,G,H,I int32
var e int32
_,_,_=q,y,H
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i+ -64
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+52)
c=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,l2,l4)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto e
}
b:d=0
if l1==d{e=d
goto c
}
A= *_i32(a,uint32(l1))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=d
c:m.G0=b- -64
return e
d:base.Wasm_trap_unreachable()
for{}
f:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+36)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35521(m,b)
a=m.M
I=m.ExcPending
if I==0{e=F
goto c
}
a:return 0
e: *_i32(a,uint32(b))=26254004
n=2
*_u16(a,uint32(b)+4)=uint16(n)
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,c,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+4)
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+60)
f=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f!=0{goto f
}
y=Fn35521(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn34829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,k,b,l,h,c,i,n,d,j,o,e,p,q,f,r int32
g=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
l= *_i32(a,uint32(l3))
if g<l{goto a
}
h=int32(*_u16(a,uint32(l0)+8))
c=base.I32_extend16_s(h)
i=h&17
if i!=0{d=g
goto b
}
if c&2!=0{goto e
}
n= *_i32(a,uint32(l0)+20)
d=n
b:j=0
o= *_i32(a,uint32(l0)+12)
if c<j{goto f
}
e=c>>5
g:if e==0{goto c
}
p=int32(*_u16(a,uint32(d)))
if uint32(p)<2{goto c
}
*_i32(a,uint32(l3))=1
a:m.G0=b+16
return
e:d=l0+10
goto b
c:if i!=0{f=j
goto d
}
if c&2!=0{goto h
}
q= *_i32(a,uint32(l0)+20)
f=q
d:Fn34830(m,f,e,b+12,l2,0,1,l3)
a=m.M
r=m.ExcPending
if r!=0{goto i
}
goto a
f:e=o
goto g
h:f=l0+10
goto d
i:return
}
func Fn34861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,p,f,q,r,s,t,u,v,w,g,h,c,d,i,x int32
var y,j,k,z,l,A,n,B,C,o,b int32
e=0
if l0==l1{goto c
}
p= *_i32(a,uint32(l0))
f=4
q= *_i32(a,uint32(p-f))
r= *_i32(a,uint32(q)+4)
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s-f))
u= *_i32(a,uint32(t)+4)
if r!=u{b=e
goto a
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l1)+4)
if v!=w{b=e
goto a
}
g=1
h= *_i32(a,uint32(l0)+36)
if h<=0{b=g
goto a
}
c=60
d=e
i=h
d:x=int32(*_u16(a,uint32(l0+c)))
y=int32(*_u16(a,uint32(l1+c)))
if x!=y{goto b
}
j=l0+d
k=40
z= *_i32(a,uint32(j+k))
l=l1+d
A= *_i32(a,uint32(l+k))
if z!=A{goto b
}
n=16
B= *_i32(a,uint32(j+n))
C= *_i32(a,uint32(l+n))
if B!=C{goto b
}
o=i-1
if o!=0{c=c+2
d=d+4
i=o
goto d
}
b=g
a:return b
c:return 1
e:b=0
goto a
b:goto e
}
func Fn34875(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,l,g,b,c,h,d,n,o,p,i,j,k,q int32
e= *_i32(a,uint32(l0)+328)
if e==0{goto b
}
b=e
c:c= *_i32(a,uint32(l0)+344)
h= *_i32(a,uint32(l0)+332)
if h<b{goto d
}
d=Fn34279(m,c,b<<4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+344)=d
if d==0{goto e
}
o= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l0)+328)=o<<1
p= *_i32(a,uint32(l0)+332)
i=d
j=p
f:k=i+j<<3
*_i32(a,uint32(k)+4)=l2
*_i32(a,uint32(k))=l1
q= *_i32(a,uint32(l0)+332)
*_i32(a,uint32(l0)+332)=q+1
return
b:f=Fn34278(m,80)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+344)=f
if f==0{goto g
}
g=10
*_i32(a,uint32(l0)+328)=g
b=g
goto c
a:return
g: *_i32(a,uint32(l0)+340)=7
return
d:i=c
j=h
goto f
e: *_i32(a,uint32(l0)+340)=7
*_i32(a,uint32(l0)+344)=c
return
}
func Fn34921(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,g,h,b,i,j,d int32
if l1<=2{if uint32(l0)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[254])))
b=l0&31+e<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[254])))
b=l0&31+f<<2
}else{if 1114111<uint32(l0){b=6052
}else{g=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[255])))
h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[254])))
b=l0&31+h<<2
}
}
}
i=int32(*_u16(a,uint32(b<<1)+uint32(_consts[254])))
j= *_i32(a,uint32(l1<<2+i<<2)+uint32(_consts[256]))
d=j
}else{d=0
}
return d
}
func Fn34925(m*base.Module,l0 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l0)<=159{return base.B2i32(l0==9)|base.B2i32(l0==32)
}
if uint32(l0)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[257])))
b=l0&31+d<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[257])))
b=l0&31+e<<2
}else{if 1114111<uint32(l0){b=4756
}else{f=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[258])))
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[257])))
b=l0&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[257])))
return base.B2i32(h&31==12)
}
func Fn34960(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,i,c,g,h,b,d,p,e,j,q,r,k,s,t int32
var l,n,u,v,w int32
o=l1
f= *_i32(a,uint32(l0)+92)
i= *_i32(a,uint32(l0)+84)
if i==0{goto c
}
c=f+1
g= *_i32(a,uint32(l0)+88)
if g<=f{goto d
}
l=g
n=i
e: *_i32(a,uint32(l0)+92)=c
*_u16(a,uint32(n+(l-c)<<1))=uint16(o)
return c
c:return f
f:u= *_i32(a,uint32(l0)+84)
Fn34280(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i64(a,uint32(l0)+84)=0
w= *_i32(a,uint32(l0)+92)
return w
d:h=g
g:b=h<<1
if b<=c{h=b
goto g
}
d=Fn34278(m,h<<2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto f
}
e= *_i32(a,uint32(l0)+92)
j=1
q= *_i32(a,uint32(l0)+84)
r= *_i32(a,uint32(l0)+88)
if e<=0{goto b
}
k=e<<1
if k==0{goto b
}
base.MemoryCopy(m,d+(b-e)<<(uint(j)%32),q+(r-e)<<(uint(j)%32),k)
b:s= *_i32(a,uint32(l0)+84)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+88)=b
*_i32(a,uint32(l0)+84)=d
l=b
n=d
goto e
}
a:return 0
}
func Fn35133(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,k,l,n,d,o,p,e,q,r,s,t,b,c int32
var u,v int32
var f,g int64
_=l
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
k=int32(*_u8(a,uint32(l1)+8))
if k!=0{goto d
}
d=Fn35000(m,9269271,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2))
if p<=0{goto e
}
b:v=m.G0
m.G0=v+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l=Fn35036(m,9269271,l2)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
e:f=0
*_i64(a,uint32(l0)+52)=f
*_i64(a,uint32(l0)+44)=f
e= *(*int32)(unsafe.Add(a,_consts[259]))
if e!=0{goto f
}
t=Fn38022(m,16)
a=m.M
b=t
g:if b!=0{goto h
}
c=0
i: *_i32(a,uint32(l0)+8)=c
if c!=0{goto j
}
Fn35002(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l2))=7
goto b
f:q= *(*int32)(unsafe.Add(a,_consts[260]))
r=m.T0[e].(func(*base.Module,int32,int32)int32)(m,q,16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto g
h:g=0
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+8)=g
c=b
goto i
j: *_i32(a,uint32(c))=d
goto b
}
func Fn35194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{d:=m.M
var h,e,i,j,f,c,k,a,l,n,o,p,g,b int32
h=m.G0
e=h-16
m.G0=e
if l2==0{goto d
}
if l5!=0{goto e
}
f=e+12
f:c=Fn35195(m,l0,l1,l4,f)
d=m.M
k=m.ExcPending
if k!=0{goto b
}
if l2==2{goto g
}
a=56319
h:if a<l1{b=c
goto a
}
if c<55295{b=c
goto a
}
l= *(*int32)(unsafe.Add(d,uint32(f)))
if l3==l{goto i
}
if l1<55296{b=55295
goto a
}
*(*int32)(unsafe.Add(d,uint32(f)))=l3
if uint32(c)<=uint32(a){goto c
}
b=a
a:m.G0=e+16
return b
d:i=Fn35195(m,l0,l1,l4,l5)
d=m.M
j=m.ExcPending
if j==0{b=i
goto a
}
b:return 0
e:f=l5
goto f
g:a=57343
goto h
c:n=Fn35195(m,l0,a+1,l4,e+8)
d=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *(*int32)(unsafe.Add(d,uint32(e)+8))
if p==l3{goto j
}
g=a
k:b=g
goto a
i:if uint32(a)<=uint32(c){b=c
goto a
}
goto c
j:g=n
goto k
}
func Fn35236(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,q,e,D,b,f,E,F,G,H,I,c,J,r int32
var l,n,d,g,K,s,t,u,v,h,i,w,j,L,x,k int32
var N,y,o,z,p,O int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
q= *_i32(a,uint32(l0)+16)
if q!=0{goto f
}
*_i32(a,uint32(l2))=16
g:p=0
b:O=m.G0
m.G0=O+32
return p
e:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l2))=7
p=0
goto b
f:e=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto g
}
b= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0))
if f!=0{goto i
}
H=Fn34278(m,b+13)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=H
j: *_i32(a,uint32(l0))=c
if c==0{goto h
}
*_i32(a,uint32(c))=b+9
J= *_i32(a,uint32(l1))
r=J
l=c
k:n=l+4
d=r+1
if d<=0{goto c
}
if d&1!=0{goto l
}
t=e
u=n
v=d
m:if d==1{goto c
}
h=t
i=u
w=v+2
n:j=int32(*_u16(a,uint32(h)))
if uint32(j)<=127{goto o
}
p:x=0
q: *_u8(a,uint32(i))=uint8(x)
k=int32(*_u16(a,uint32(h+2)))
if uint32(k)<=127{goto r
}
d:y=0
s: *_u8(a,uint32(i+1))=uint8(y)
o=2
z=w-o
if o<z{h=h+4
i=i+o
w=z
goto n
}
c:p=n
goto b
a:return 0
i:E= *_i32(a,uint32(f))
if b<E{r=b
l=f
goto k
}
F=Fn34279(m,f,b+13)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto j
l:g=int32(*_u16(a,uint32(e)))
if uint32(g)<=127{goto t
}
u:s=0
v: *_u8(a,uint32(n))=uint8(s)
t=e+2
u=l+5
v=d-1
goto m
t:K= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[261]))
if int32(uint32(K)>>(uint(g)%32))&1!=0{s=g
goto v
}
goto u
o:L= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[261]))
if int32(uint32(L)>>(uint(j)%32))&1!=0{x=j
goto q
}
goto p
r:N= *_i32(a,uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[261]))
if int32(uint32(N)>>(uint(k)%32))&1!=0{y=k
goto s
}
goto d
goto d
}
func Fn35368(m*base.Module,l0 int32){a:=m.M
var A,d,b,n,o,B,C,c,D,p,E,F,q,g,f,r int32
var s,G,H,I,t,u,v,w,h,x,i,j,y,e,z,k int32
var J int32
var l int64
_=E
A=m.G0
d=A-16
m.G0=d
if l0!=0{goto g
}
b=28251604
h:n= *_i32(a,uint32(b)+24)
if n!=0{k=n
goto b
}
o= *_i32(a,uint32(b)+24)
if o!=0{k=o
goto b
}
B= *(*int32)(unsafe.Add(a,_consts[262]))
if B!= -1{goto i
}
j:c= *(*int32)(unsafe.Add(a,_consts[263]))
Fn35364(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
p= *_i32(a,uint32(b)+24)
if p==0{goto k
}
q=p
l:g=0
f= *_i32(a,uint32(c))
r=f&128
s=f&15
if s==g{i=g
j=g
goto a
}
G=28255056
H= *(*int32)(unsafe.Add(a,_consts[210]))
if H!=G{goto m
}
n:I= *(*int32)(unsafe.Add(a,_consts[211]))
t= *_i32(a,uint32(c)+4)
if I!=t&1073741823{goto d
}
if f&3!=1{goto e
}
u= *_i32(a,uint32(c)+20)
if u==0{goto e
}
*_i32(a,uint32(c)+20)=u-1
o:k=q
b:Fn35364(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
m.G0=d+16
return
g:b=l0
goto h
i: *_i32(a,uint32(d)+12)=22867
*_i32(a,uint32(d)+8)=d+12
Fn35360(m,d+8)
a=m.M
C=m.ExcPending
if C==0{goto j
}
c:return
k:l=0
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=l
*_i64(a,uint32(b))=l
E=28251520
F= *(*int32)(unsafe.Add(a,_consts[264]))
*(*int32)(unsafe.Add(a,_consts[264]))=b
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b)+24)=b
q=b
goto l
d:goto o
a:y=c+4
p:e= *_i32(a,uint32(y))
if e==e{goto q
}
z=e
r: *_i32(a,uint32(y))=z
if e!=e{goto p
}
if s==0{goto f
}
if r==0{goto f
}
*_i32(a,uint32(j)+80)=0
f:goto d
m:Fn37797(m)
a=m.M
goto n
e:if r!=0{goto s
}
t:v=t<<1&(f<<29)>>31&2147483647
w= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(c)+16)
*_i32(a,uint32(w))=h
x=28255056
if h==28255128{i=v
j=x
goto a
}
*_i32(a,uint32(h-4))=w
i=v
j=x
goto a
s: *(*int32)(unsafe.Add(a,_consts[212]))=c+16
goto t
q:z=i
goto r
}
func Fn35485(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,b,e,l,n,o,p,j,q,f,r,g,s,t,u int32
var v,h,w,x,y,z,A,i,B,C,D,E,d int32
c=0
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+24)=c
e=b+12
l= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e))=l
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e)+8)=n
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(e)+4)=p
j=Fn35461(m,l0,l1&-3,b+31,b+24)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if uint32(j-91)<=1{goto d
}
i=b+12
B= *_i32(a,uint32(i))
*_i32(a,uint32(l0)+12)=B
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(i)+4)
*_i32(a,uint32(C)+4)=D
E= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+16)=E
d=c
a:m.G0=b+32
return d
b:return 0
d:f=Fn35461(m,l0,l1&-7,b+31,b+24)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if j!=91{goto e
}
h=b+12
w= *_i32(a,uint32(h))
*_i32(a,uint32(l0)+12)=w
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(h)+4)
*_i32(a,uint32(x)+4)=y
z= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+16)=z
if f!=58{d=c
goto a
}
c:A= *_i32(a,uint32(b)+24)
d=base.B2i32(A<=0)
goto a
e:g=b+12
s= *_i32(a,uint32(g))
*_i32(a,uint32(l0)+12)=s
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(g)+4)
*_i32(a,uint32(t)+4)=u
v= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+16)=v
switch f-78{case 0,2:goto c
case 1:d=c
goto a
default:}
if f==112{goto c
}
d=c
goto a
}
func Fn35838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,h,A,d,e,i,B,q,j,r,b,s,f,C,t int32
var u,c,v,g,D,k,l,E,w,F,n,G,x,y,z int32
o=0
p=int32(*_u16(a,uint32(l0)+4))
h=base.I32_extend16_s(p)
if p&17!=0{d=o
goto b
}
if h&2!=0{d=l0+6
goto b
}
A= *_i32(a,uint32(l0)+16)
d=A
b:e= *_i32(a,uint32(l1))
i=d+e<<1
B= *_i32(a,uint32(l0)+8)
if h<0{goto c
}
q=h>>5
d:j=q-e
if j<=0{c=i
goto a
}
r=1
b=i
s=j+r
e:f=int32(*_u16(a,uint32(b)))
if 256<=uint32(f){goto f
}
C=int32(*_u8(a,uint32(f)+uint32(_consts[265])))
if C&4==0{c=b
goto a
}
g:t=1
u=s-t
if t<u{b=b+2
s=u
goto e
}
c=i+j<<(uint(r)%32)
a:v=c-d
g=v>>1
*_i32(a,uint32(l1))=g
D= *_i32(a,uint32(l0)+8)
k=int32(*_i16(a,uint32(l0)+4))
if k<0{goto h
}
l=k>>5
i:if l!=g{goto j
}
y=o
z=e
k: *_i32(a,uint32(l1))=z
return y
c:q=B
goto d
f:if uint32((f-8234)&65535)<65508{c=b
goto a
}
if 24<=uint32((f-8208)&65535){goto g
}
c=b
goto a
h:l=D
goto i
j:if uint32(g)<uint32(l){goto l
}
n=65535
m:G=base.B2i32(n==l2)
if n==l2{goto n
}
x=e
o:y=G
z=x
goto k
l:E= *_i32(a,uint32(l0)+16)
if k&2!=0{goto p
}
w=E
q:F=int32(*_u16(a,uint32(w+v)))
n=F
goto m
p:w=l0+6
goto q
n:x=g+1
goto o
}
func Fn35839(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,r,e,f,l,g,b,h,n,s,o,p,t,i,j int32
var q,k int32
d=0
c= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(l0)+4))
if e<d{goto b
}
f=e>>5
c:if base.B2i32(f<=c)|base.B2i32(uint32(f)<=uint32(c))!=0{k=d
goto a
}
l=1
g=c<<(uint(l)%32)
b=c+l
h=d
n=e
d:s= *_i32(a,uint32(l0)+16)
if n&2!=0{goto e
}
o=s
f:p=int32(*_u16(a,uint32(o+g)))
if 9<uint32((p-48)&65535){k=h
goto a
}
*_i32(a,uint32(l1))=b
t= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(l0)+4))
if i<0{goto g
}
j=i>>5
h:q=h*10+p-48
if base.B2i32(b<j)&base.B2i32(uint32(b)<uint32(j))!=0{g=g+2
b=b+1
h=q
n=i
goto d
}
k=q
a:return k
b:f=r
goto c
e:o=l0+6
goto f
g:j=t
goto h
}
func Fn35859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,i,j,c,d,g,k,e,f,l,n,h,o int32
b=Fn35856(m,l0,l1,0,1,l2,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{goto d
}
d=c>>5
e:if d<254{goto a
}
g= *_i32(a,uint32(l3))
if g&4!=0{goto a
}
if c&17!=0{e=0
goto b
}
if c&2!=0{e=b+6
goto b
}
k= *_i32(a,uint32(b)+16)
e=k
b:f=e
f:if uint32(f)<uint32(e+d<<1){goto g
}
if d==254{goto h
}
i: *_i32(a,uint32(l3))=g|4
a:return b
c:return 0
d:d=j
goto e
g:l=int32(*_u16(a,uint32(f)))
if uint32(l)<=127{f=f+2
goto f
}
goto a
h:n= *_i32(a,uint32(b)+16)
if c&2!=0{goto j
}
h=n
k:o=int32(*_u16(a,uint32(h)+506))
if o==46{goto a
}
goto i
j:h=b+6
goto k
}
func Fn35982(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aL,ad,D,ae,af,E,c,F,d,G,aM,aN,H,ag,ah,ai int32
var r,s,aO,aP,aQ,aj,b,ak,al,I,e,J,f,K,aR,aS int32
var L,am,an,ao,t,u,aT,aU,aV,ap,aq,ar,N,g,O,h int32
var P,aW,aX,Q,as,at,au,v,w,aY,aZ,a0,av,aw,R,i int32
var S,j,T,a1,a2,U,ax,ay,az,x,y,a3,a4,a5,aA,aB int32
var V,k,W,l,X,a6,a7,Y,aC,aD,aE,z,A,a8,a9,ba int32
var aF,aG,Z,n,aa,o,ab,bb,bc,ac,aH,aI,aJ,B,C,bd int32
var be,bf,p,q,aK int32
aL=int32(*_u8(a,uint32(l0)))
ad=base.B2i32(aL==60)
*_i32(a,uint32(l1))=ad
D=l0+ad
ae=9362219
af=int32(*_u8(a,uint32(D)))
if af!=0{goto i
}
ai=ae
j:r=ai
s=0
b:aO=Fn37838(m,s)
a=m.M
aP=int32(*_u8(a,uint32(r)))
aQ=Fn37838(m,aP)
a=m.M
if aO-aQ!=0{goto k
}
aj=4
l:b=D+aj
ak=9439262
al=int32(*_u8(a,uint32(b)))
if al!=0{goto m
}
ao=ak
n:t=ao
u=0
c:aT=Fn37838(m,u)
a=m.M
aU=int32(*_u8(a,uint32(t)))
aV=Fn37838(m,aU)
a=m.M
if aT-aV==0{p=7
q=8695704
goto a
}
ap=8
aq=9439261
ar=int32(*_u8(a,uint32(b)))
if ar!=0{goto o
}
au=aq
p:v=au
w=0
d:aY=Fn37838(m,w)
a=m.M
aZ=int32(*_u8(a,uint32(v)))
a0=Fn37838(m,aZ)
a=m.M
if aY-a0==0{p=ap
q=8695686
goto a
}
av=9439077
aw=int32(*_u8(a,uint32(b)))
if aw!=0{goto q
}
az=av
r:x=az
y=0
e:a3=Fn37838(m,y)
a=m.M
a4=int32(*_u8(a,uint32(x)))
a5=Fn37838(m,a4)
a=m.M
if a3-a5==0{p=ap
q=8559708
goto a
}
aA=9439076
aB=int32(*_u8(a,uint32(b)))
if aB!=0{goto s
}
aE=aA
t:z=aE
A=0
f:a8=Fn37838(m,A)
a=m.M
a9=int32(*_u8(a,uint32(z)))
ba=Fn37838(m,a9)
a=m.M
if a8-ba==0{p=9
q=8559707
goto a
}
aF=9439270
aG=int32(*_u8(a,uint32(b)))
if aG!=0{goto u
}
aJ=aF
v:B=aJ
C=0
g:bd=Fn37838(m,C)
a=m.M
be=int32(*_u8(a,uint32(B)))
bf=Fn37838(m,be)
a=m.M
if bd-bf!=0{aK=0
goto w
}
p=8
q=8814902
a: *_i32(a,uint32(l2))=q
aK=p+b
w:return aK
i:E=D+1
c=ae
F=3
d=af
x:G=int32(*_u8(a,uint32(c)))
if G==0{r=c
s=d
goto b
}
if F==0{r=c
s=d
goto b
}
if d!=G{goto y
}
z:H=1
ag=c+H
ah=int32(*_u8(a,uint32(E)))
if ah!=0{E=E+H
c=ag
F=F-H
d=ah
goto x
}
ai=ag
goto j
y:aM=Fn37838(m,d)
a=m.M
aN=Fn37838(m,G)
a=m.M
if aM!=aN{r=c
s=d
goto b
}
goto z
k:aj=0
goto l
m:I=b+1
e=ak
J=6
f=al
A:K=int32(*_u8(a,uint32(e)))
if K==0{t=e
u=f
goto c
}
if J==0{t=e
u=f
goto c
}
if f!=K{goto B
}
C:L=1
am=e+L
an=int32(*_u8(a,uint32(I)))
if an!=0{I=I+L
e=am
J=J-L
f=an
goto A
}
ao=am
goto n
B:aR=Fn37838(m,f)
a=m.M
aS=Fn37838(m,K)
a=m.M
if aR!=aS{t=e
u=f
goto c
}
goto C
o:N=b+1
g=aq
O=7
h=ar
D:P=int32(*_u8(a,uint32(g)))
if P==0{v=g
w=h
goto d
}
if O==0{v=g
w=h
goto d
}
if h!=P{goto E
}
F:Q=1
as=g+Q
at=int32(*_u8(a,uint32(N)))
if at!=0{N=N+Q
g=as
O=O-Q
h=at
goto D
}
au=as
goto p
E:aW=Fn37838(m,h)
a=m.M
aX=Fn37838(m,P)
a=m.M
if aW!=aX{v=g
w=h
goto d
}
goto F
q:R=b+1
i=av
S=7
j=aw
G:T=int32(*_u8(a,uint32(i)))
if T==0{x=i
y=j
goto e
}
if S==0{x=i
y=j
goto e
}
if j!=T{goto H
}
I:U=1
ax=i+U
ay=int32(*_u8(a,uint32(R)))
if ay!=0{R=R+U
i=ax
S=S-U
j=ay
goto G
}
az=ax
goto r
H:a1=Fn37838(m,j)
a=m.M
a2=Fn37838(m,T)
a=m.M
if a1!=a2{x=i
y=j
goto e
}
goto I
s:V=b+1
k=aA
W=8
l=aB
J:X=int32(*_u8(a,uint32(k)))
if X==0{z=k
A=l
goto f
}
if W==0{z=k
A=l
goto f
}
if l!=X{goto K
}
L:Y=1
aC=k+Y
aD=int32(*_u8(a,uint32(V)))
if aD!=0{V=V+Y
k=aC
W=W-Y
l=aD
goto J
}
aE=aC
goto t
K:a6=Fn37838(m,l)
a=m.M
a7=Fn37838(m,X)
a=m.M
if a6!=a7{z=k
A=l
goto f
}
goto L
u:Z=b+1
n=aF
aa=7
o=aG
M:ab=int32(*_u8(a,uint32(n)))
if ab==0{B=n
C=o
goto g
}
if aa==0{B=n
C=o
goto g
}
if o!=ab{goto N
}
h:ac=1
aH=n+ac
aI=int32(*_u8(a,uint32(Z)))
if aI!=0{Z=Z+ac
n=aH
aa=aa-ac
o=aI
goto M
}
aJ=aH
goto v
N:bb=Fn37838(m,o)
a=m.M
bc=Fn37838(m,ab)
a=m.M
if bb!=bc{B=n
C=o
goto g
}
goto h
goto h
}
func Fn36061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,c,j,k,f,d,l,n,o,p,q,e int32
g=m.G0
b=g-16
m.G0=b
if l2!=0{goto c
}
Fn37790(m,9260364,9132116,696,8491789)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+16
return e
d:q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=q
*_i32(a,uint32(l2))=0
e= -1
goto a
c:h=Fn36056(m,l0,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto d
}
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=c
j= *_i32(a,uint32(l0)+28)
if uint32(c)<uint32(j){goto e
}
f= -1
f: *_i32(a,uint32(l0)+8)=f
d= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=d
*_i32(a,uint32(l2))=d+c
if d==0{goto g
}
l=Fn36056(m,l0,b+8)
a=m.M
n=m.ExcPending
if n==0{o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=o
e=l
goto a
}
b:return 0
e:k=int32(*_u8(a,uint32(c)))
f=k
goto f
g:e= -1
goto a
}
func Fn36076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,c,b,j,e,k,l,n,o,p,d,f,q int32
if l1!=0{goto d
}
Fn37790(m,9260270,9125207,392,9404006)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:if l0==0{goto e
}
g= -1
h= *_i32(a,uint32(l0)+32)
if h!=0{f=g
goto c
}
i= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+20)
b=i-c
if l2!=0{goto f
}
if c!=0{goto g
}
*_i32(a,uint32(l1)+4)=9844351
d=b
a: *_i32(a,uint32(l1))=d
f=0
c:return f
e: *_i32(a,uint32(l1)+4)=0
d=0
goto a
f:j= *_i32(a,uint32(l0)+40)
e=Fn36085(m,b+1,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l1)+4)=e
if e==0{f=g
goto c
}
if b!=0{goto h
}
i:n= *_i32(a,uint32(l1)+4)
o=0
*_u8(a,uint32(n+b))=uint8(o)
d=b
goto a
b:return 0
h:l= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,e,l,b)
goto i
g: *_i32(a,uint32(l1)+4)=c
p=0
*_u8(a,uint32(b+c))=uint8(p)
d=b
goto a
}
func Fn36290(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,g,h,i,j,d,e,k,l,c,n,f int32
a=l0
if uint32(a)<=127{goto b
}
if uint32(a)<=2047{goto c
}
if uint32(a)<=65535{goto d
}
if 2097151<uint32(a){f= -401
goto e
}
j=int32(uint32(a)>>18)|240
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(j)
d=63
e=128
k=int32(uint32(a)>>6)&d|e
*(*uint8)(unsafe.Add(b,uint32(l1)+2))=uint8(k)
l=int32(uint32(a)>>12)&d|e
*(*uint8)(unsafe.Add(b,uint32(l1)+1))=uint8(l)
c=l1+3
a:n=a&63|128
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(n)
f=c-l1+1
e:return f
b: *(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(a)
return 1
c:g=int32(uint32(a)>>6)|192
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(g)
c=l1+1
goto a
d:h=int32(uint32(a)>>12)|224
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(h)
i=int32(uint32(a)>>6)&63|128
*(*uint8)(unsafe.Add(b,uint32(l1)+1))=uint8(i)
c=l1+2
goto a
}
func Fn36569(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,e,b,t,c,u,v,w,f,g,k,l,n,h int32
var o,x,p,q,r,s int32
d=0
if l1==d{goto a
}
i=l1&3
if uint32(l1)<4{goto b
}
j= -2128831035
e=d
c:b=l0+e
t=int32(*_i8(a,uint32(b)))
c=16777619
u=int32(*_i8(a,uint32(b+1)))
v=int32(*_i8(a,uint32(b+2)))
w=int32(*_i8(a,uint32(b+3)))
f=((((j^t)*c^u)*c^v)*c^w)*c
g=e+4
if l1&-4!=g{j=f
e=g
goto c
}
if i==0{s=f
goto d
}
k=f
l=g
e:n=k
h=l0+l
o=i
f:x=int32(*_i8(a,uint32(h)))
p=(n^x)*16777619
q=1
r=o-q
if r!=0{n=p
h=h+q
o=r
goto f
}
s=p
d:return s
a:return-2128831035
b:k= -2128831035
l=d
goto e
}
func Fn36654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,j,e,k,l,n,o,p,q,g,r,s,f,d,t,u int32
var h,i,v,b int32
c=0
j=m.G0
e=j-16
m.G0=e
k=Fn36650(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{b=c
goto b
}
n=Fn36637(m,l0,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=c
goto b
}
if l1==0{goto c
}
if 65536<=uint32(l2){goto d
}
g=0
r=Fn36641(m,l0,g,l1,l2,g,l3,l4,l5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{b=c
goto b
}
f=0
e:d=Fn36648(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d==0{goto f
}
Fn36628(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h= *_i32(a,uint32(d)+28)
if int32(1)<<(uint(h)%32)&280!=0{goto g
}
i=0
h:if i!=0{b=d
goto b
}
v= *_i32(a,uint32(l0)+256)
if v!=1{f=d
goto e
}
b=d
b:m.G0=e+16
return b
a:return 0
c:Fn36713(m,l0,8657391,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=c
goto b
d: *_i32(a,uint32(e))=65535
Fn36713(m,l0,9101901,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=c
goto b
f:b=f
goto b
g:i=base.B2i32(uint32(h)<=8)
goto h
}
func Fn36744(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,e,B,k,b,C,l,D,n,f,g,h,o,p,q,r int32
var s,t,c,E,u,i,v,w,x,y,z,A,d int32
j= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+4)
if uint32(e+16)<uint32(j){goto b
}
f=32
c:g=0
if l0==g{d=g
goto a
}
h= *_i32(a,uint32(l0)+8)
if h==0{d=g
goto a
}
o= *_i32(a,uint32(l0)+4)
if uint32(o^2147483647)<=uint32(f){goto d
}
r=1
s=f+o+r
if uint32(s)<=uint32(h){d=r
goto a
}
t=h
e:c=t<<1
if uint32(c)<uint32(s){t=c
goto e
}
E= *_i32(a,uint32(l0))
u=2147483647
if uint32(u)<=uint32(c){goto f
}
i=c
g:v=Fn38025(m,E,i)
a=m.M
if v!=0{goto h
}
w= *_i32(a,uint32(l0))
if w!=26626304{goto i
}
j:x=0
*_i32(a,uint32(l0)+4)=x
*_i32(a,uint32(l0))=26626304
y=x
k:z=y
A=0
l: *_i32(a,uint32(l0)+8)=z
d=A
a:return base.B2i32(d==0)
b:B= *_i32(a,uint32(l0))
k=j-e
b=Fn36862(m,B+e,k,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto m
}
if b<0{goto n
}
if uint32(b)<uint32(k){goto o
}
if b==2147483647{goto p
}
f=b+1
goto c
m:return 0
n:l= *_i32(a,uint32(l0))
if l!=26626304{goto q
}
r: *_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=26626304
return 1
q:Fn38023(m,l)
a=m.M
goto r
o:D= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=D+b
return 1
p:n= *_i32(a,uint32(l0))
if n!=26626304{goto s
}
t: *_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=26626304
return 1
s:Fn38023(m,n)
a=m.M
goto t
d:p= *_i32(a,uint32(l0))
if p!=26626304{goto u
}
v:q=0
*_i32(a,uint32(l0)+4)=q
*_i32(a,uint32(l0))=26626304
y=q
goto k
u:Fn38023(m,p)
a=m.M
goto v
f:i=u
goto g
h: *_i32(a,uint32(l0))=v
z=i
A=1
goto l
i:Fn38023(m,w)
a=m.M
goto j
}
func Fn36749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,b,h,l,n,i,o,f,p,g,e,j,q,c int32
d=0
k=m.G0
b=k-1088
m.G0=b
*_i32(a,uint32(b)+1056)=d
h=Fn14088(m,l0,b+1060,b+32,1024,b+1056)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if h!=0{goto d
}
i= *_i32(a,uint32(b)+1056)
if i==0{goto e
}
f= *_i32(a,uint32(i))
if f==0{c=d
goto a
}
p=Fn37997(m,f)
a=m.M
g=p+1
e=Fn38022(m,g)
a=m.M
if e==0{goto c
}
if g==0{goto c
}
base.MemoryCopy(m,e,f,g)
c:if l1==0{c=e
goto a
}
if e!=0{c=e
goto a
}
j=0
Fn36718(m,l1,8402340,j)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=j
a:m.G0=b+1088
return c
b:return 0
d: *(*int32)(unsafe.Add(a,_consts[5]))=h
if l1==0{c=d
goto a
}
*_i32(a,uint32(b)+16)=l0
Fn36718(m,l1,8784201,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
c=d
goto a
e:if l1==0{c=d
goto a
}
*_i32(a,uint32(b))=l0
Fn36718(m,l1,8456874,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c=d
goto a
}
func Fn36846(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,b,d,z,A,B,e,C,c int32
if l0==0{c= -1
goto c
}
f= *_i32(a,uint32(l0))
switch f{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
default:}
j:d=Fn17917(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d!=0{goto k
}
e=0
l: *_i32(a,uint32(l0)+4)=2
*_i32(a,uint32(l0)+8)=e
Fn17914(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= -1
c:return c
b:if 0<b{c=0
goto c
}
goto j
i:w= *_i32(a,uint32(l0)+12)
x=Fn17991(m,w,24236892)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto b
h:t= *_i32(a,uint32(l0)+12)
u=Fn17991(m,t,24236780)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=u
goto b
g:q= *_i32(a,uint32(l0)+12)
r=Fn17991(m,q,24236444)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto b
f:n= *_i32(a,uint32(l0)+12)
o=Fn17991(m,n,24236332)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto b
e:j= *_i32(a,uint32(l0)+12)
k=Fn17991(m,j,24236220)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
goto b
d:g= *_i32(a,uint32(l0)+12)
h=Fn17991(m,g,24267732)
a=m.M
i=m.ExcPending
if i==0{b=h
goto b
}
a:return 0
k:A=Fn17923(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=A
goto l
}
func Fn36930(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var p,Z,b,aa,q,r,h,x,y,ab,z,i,A,B,C,c int32
var s,D,j,f,ac,k,ad,ae,E,F,af,ag,ah,G,H,ai int32
var aj,ak,I,J,al,am,an,t,u,l,v,K,ao,ap,aq,w int32
var L,ar,N,O,as,d,at,P,Q,R,S,T,au,n,U,av int32
var aw,V,ax,ay,W,X,az,aA,aB,g,e,aC,o,aD,aE,aF int32
var Y int32
p=0
Z=m.G0
b=Z-256
m.G0=b
base.MemoryFill(m,b,p,int32(200))
aa=0
*_u8(a,uint32(b)+236)=uint8(aa)
*_i32(a,uint32(b)+232)=64
*_i64(a,uint32(b)+224)=309237645312
q=base.I32_wrap_i64(l2)
if q!=0{goto b
}
c:as=m.G0
d=as-16
m.G0=d
at=int32(*_u8(a,uint32(b+236)))
if at!=0{goto d
}
P=b+224
Q= *_i32(a,uint32(P))
R=b+228
S= *_i32(a,uint32(R))
if Q==S{goto e
}
n=Q
U=S
f:if U-1==n{goto g
}
aw=6
*_u8(a,uint32(d)+15)=uint8(aw)
V=1
Fn36923(m,b,d+15,n,V)
a=m.M
ax=128
*_u8(a,uint32(d)+15)=uint8(ax)
ay= *_i32(a,uint32(b+228))
W=ay-V
h:Fn36923(m,b,d+15,W,1)
a=m.M
Fn36922(m,b)
a=m.M
i:X=0
az= *_i32(a,uint32(b+232))
Fn36924(m,b,l0,X,az)
a=m.M
aA=1
*_u8(a,uint32(b+236))=uint8(aA)
*_i32(a,uint32(b+224))=X
m.G0=d+16
aB=m.G0
g=aB-16
*_i32(a,uint32(g)+12)=b
e=0
j:aC= *_i32(a,uint32(g)+12)
o=0
*_u8(a,uint32(aC+e))=uint8(o)
aD= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aD+e+1))=uint8(o)
aE= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aE+e+2))=uint8(o)
aF= *_i32(a,uint32(g)+12)
*_u8(a,uint32(aF+e+3))=uint8(o)
Y=e+4
if 256!=Y{e=Y
goto j
}
m.G0=b+256
return
b:r=p
h=p
k:x= *_i32(a,uint32(b)+228)
if x==r{goto l
}
z=x
i=r
m:A=l1+h
B=z-i
C=q-h
if uint32(B)<uint32(C){goto n
}
c=C
o:s=0
if c==s{goto a
}
D=c&3
if 4<=uint32(c){goto p
}
u=s
q:l=b+(i+u)
v=A+u
K=D
r:ao=int32(*_u8(a,uint32(l)))
ap=int32(*_u8(a,uint32(v)))
aq=ao^ap
*_u8(a,uint32(l))=uint8(aq)
w=1
L=K-w
if L!=0{l=l+w
v=v+w
K=L
goto r
}
a:ar= *_i32(a,uint32(b)+224)
N=ar+c
*_i32(a,uint32(b)+224)=N
O=c+h
if uint32(O)<uint32(q){r=N
h=O
goto k
}
goto c
l:Fn36922(m,b)
a=m.M
y=0
*_i32(a,uint32(b)+224)=y
ab= *_i32(a,uint32(b)+228)
z=ab
i=y
goto m
n:c=B
goto o
p:j=s
s:f=j+(b+i)
ac=int32(*_u8(a,uint32(f)))
k=A+j
ad=int32(*_u8(a,uint32(k)))
ae=ac^ad
*_u8(a,uint32(f))=uint8(ae)
E=1
F=f+E
af=int32(*_u8(a,uint32(F)))
ag=int32(*_u8(a,uint32(k+E)))
ah=af^ag
*_u8(a,uint32(F))=uint8(ah)
G=2
H=f+G
ai=int32(*_u8(a,uint32(H)))
aj=int32(*_u8(a,uint32(k+G)))
ak=ai^aj
*_u8(a,uint32(H))=uint8(ak)
I=3
J=f+I
al=int32(*_u8(a,uint32(J)))
am=int32(*_u8(a,uint32(k+I)))
an=al^am
*_u8(a,uint32(J))=uint8(an)
t=j+4
if c&-4!=t{j=t
goto s
}
if D==0{goto a
}
u=t
goto q
d:Fn36922(m,b)
a=m.M
goto i
e:Fn36922(m,b)
a=m.M
T=0
*_i32(a,uint32(P))=T
au= *_i32(a,uint32(R))
n=T
U=au
goto f
g:av=134
*_u8(a,uint32(d)+15)=uint8(av)
W=n
goto h
}
func Fn36961(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int64,l4 int32,l5 int64,l6 int32)int32{a:=m.M
var b,c,e,f,d int32
b=base.I32_wrap_i64(l1)
if b!=0{base.MemoryFill(m,l0,int32(0),b)
}else{}
if 4294967296<=uint64(l1){*(*int32)(unsafe.Add(a,_consts[5]))=22
return-1
}
if uint64(l1)<=15{*(*int32)(unsafe.Add(a,_consts[5]))=28
return-1
}
if base.B2i32(uint32(l6)<2147483649)&base.B2i32(uint64(l3|l5)<=4294967295)==0{*(*int32)(unsafe.Add(a,_consts[5]))=22
return-1
}
if base.B2i32(8191<uint32(l6))&base.B2i32(l5!=0)==0{*(*int32)(unsafe.Add(a,_consts[5]))=28
return-1
}
if l0==l2{*(*int32)(unsafe.Add(a,_consts[5]))=28
return-1
}
c=0
e=Fn36959(m,base.I32_wrap_i64(l5),int32(uint32(l6)>>10),1,l2,base.I32_wrap_i64(l3),l4,16,l0,b,c,c,2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e!=0{d= -1
}else{d=c
}
return d
}
func Fn36964(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var s,t,j,b,k,d,u,l,v,w,f,g,x,y,I,n int32
var J,z,A,B,o,c,p,e,C,q,D,E,h,i,F,G int32
var K,r,L,H int32
s=9582552
t=int32(*_u8(a,uint32(l0)))
if t==0{goto f
}
j=l0+1
b=s
k=9
d=t
g:u=int32(*_u8(a,uint32(b)))
if d!=u{f=b
g=d
goto a
}
if u==0{f=b
g=d
goto a
}
if k==0{f=b
g=d
goto a
}
l=1
v=b+l
w=int32(*_u8(a,uint32(j)))
if w!=0{j=j+l
b=v
k=k-l
d=w
goto g
}
f=v
g=0
a:x=f
y=g
h:I=int32(*_u8(a,uint32(x)))
if y-I==0{goto i
}
A=9582512
B=int32(*_u8(a,uint32(l0)))
if B==0{goto j
}
o=l0+1
c=A
p=8
e=B
k:C=int32(*_u8(a,uint32(c)))
if e!=C{h=c
i=e
goto b
}
if C==0{h=c
i=e
goto b
}
if p==0{h=c
i=e
goto b
}
q=1
D=c+q
E=int32(*_u8(a,uint32(o)))
if E!=0{o=o+q
c=D
p=p-q
e=E
goto k
}
h=D
i=0
b:F=h
G=i
l:K=int32(*_u8(a,uint32(F)))
if G-K==0{goto m
}
*(*int32)(unsafe.Add(a,_consts[5]))=28
return-1
f:x=s
y=0
goto h
i:if 4294967296<=uint64(l2){goto n
}
n=Fn36960(m,l0,l1,base.I32_wrap_i64(l2),2)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if n==0{z=n
goto o
}
if n!= -35{goto d
}
*(*int32)(unsafe.Add(a,_consts[5]))=28
d:z= -1
o:return z
n: *(*int32)(unsafe.Add(a,_consts[5]))=22
goto d
c:return 0
j:F=A
G=0
goto l
m:if 4294967296<=uint64(l2){goto p
}
r=Fn36960(m,l0,l1,base.I32_wrap_i64(l2),1)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if r==0{H=r
goto q
}
if r!= -35{goto e
}
*(*int32)(unsafe.Add(a,_consts[5]))=28
e:H= -1
q:return H
p: *(*int32)(unsafe.Add(a,_consts[5]))=22
goto e
}
func Fn37154(m*base.Module,l0 int32){a:=m.M
var c,j,d,k,e,l,n,f,o,p,g,q,r,h,s,t int32
var i,u,v,w,x int32
var b int64
c= *_i32(a,uint32(l0)+24)
if c!=0{goto c
}
d:d= *_i32(a,uint32(l0)+28)
if d!=0{goto e
}
f:e= *_i32(a,uint32(l0)+8)
if e!=0{goto g
}
h:f= *_i32(a,uint32(l0)+12)
if f!=0{goto i
}
j:g= *_i32(a,uint32(l0)+16)
if g!=0{goto k
}
l:h= *_i32(a,uint32(l0)+20)
if h!=0{goto m
}
n:i= *_i32(a,uint32(l0)+32)
if i!=0{goto o
}
b:b= -1
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
w= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
c:Fn16141(m,c)
a=m.M
j=m.ExcPending
if j==0{goto d
}
a:return
e:Fn16141(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto f
g:l= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[l].(func(*base.Module,int32))(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto h
i:o= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[o].(func(*base.Module,int32))(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto j
k:q= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[q].(func(*base.Module,int32))(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto l
m:s= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[s].(func(*base.Module,int32))(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto n
o:u= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[u].(func(*base.Module,int32))(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn37212(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,C,D,E,F,c,d,j,k,l,G,n,o,H int32
var b,I,p,J,K,h,q,e,L,f,r,s,t,N,u,v int32
var w,O,g,x,y,i,P,Q,R,S,T int32
z=m.G0
A=m.G4
if z-A<65536{goto i
}
B=m.G0
m.G0=B-32
if l1==1{goto j
}
k:D= *(*int32)(unsafe.Add(a,_consts[266]))
E= *(*int32)(unsafe.Add(a,_consts[267]))
m.T0[E].(func(*base.Module,int32,int32,int32))(m,D,9755502,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+8)=12
c:T=m.G0
m.G0=T+32
return
i:base.Wasm_trap_unreachable()
for{}
l:c=0
if l0==c{b=c
goto d
}
d= *_i32(a,uint32(l0)+20)
if d<=0{b=c
goto d
}
j=1
k=d-j
*_i32(a,uint32(l0)+20)=k
l= *_i32(a,uint32(l0)+28)
if d!=j{goto m
}
n=c
n: *_i32(a,uint32(l0)+16)=n
o=l+k<<2
H= *_i32(a,uint32(o))
*_i32(a,uint32(o))=0
b=H
d:I= *_i32(a,uint32(b))
if I==4{h=b
goto e
}
p=Fn16177(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p!=0{h=p
goto e
}
Fn16139(m,l0,15)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
j:C= *_i32(a,uint32(l0)+16)
if C!=0{goto l
}
goto k
a:return
e:q=9844351
e= *_i32(a,uint32(h)+24)
if e==0{i=q
goto f
}
L= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(L))
if f==0{goto b
}
r= *_i32(a,uint32(f)+44)
if r==0{goto g
}
s= *_i32(a,uint32(r)+48)
if s==0{goto g
}
t=Fn15177(m,s,e)
a=m.M
if t!=0{g=t
goto h
}
g:N= *_i32(a,uint32(f)+40)
if N==1{goto b
}
u= *_i32(a,uint32(f)+48)
if u==0{goto b
}
v= *_i32(a,uint32(u)+48)
if v==0{goto b
}
w=Fn15177(m,v,e)
a=m.M
if w!=0{g=w
goto h
}
b:O=Fn15111(m,e)
a=m.M
g=O
h:if g==0{i=q
goto f
}
x= *_i32(a,uint32(g)+64)
if x!=0{goto o
}
y=9844351
p:i=y
f:P=Fn16175(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn16145(m,l0,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn16142(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
m:G= *_i32(a,uint32(l+d<<2-8))
n=G
goto n
o:y=x
goto p
}
func Fn37251(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,b,c,H,y,h,i,j,k,z,I,A,d,J int32
var l,n,o,p,B,K,C,e,L,D,N,q,r,s,t,E int32
var O,F,f,P,Q,u,R,g,G int32
v=0
w= *_i32(a,uint32(l0)+4)
if w==1{goto h
}
x=v
i:b=l1
c=v
j:H= *_i32(a,uint32(b)+4)
if H==18{goto k
}
l:return
h:x=l0
goto i
k:if w!=1{goto e
}
y= *_i32(a,uint32(l0)+36)
if y==0{goto f
}
h= *_i32(a,uint32(y)+12)
i= *_i32(a,uint32(b)+12)
if h==i{goto m
}
if h==0{goto n
}
if i==0{goto o
}
j=h
k=i
p:z=int32(*_u8(a,uint32(j)))
I=int32(*_u8(a,uint32(k)))
if z!=I{goto q
}
A=1
if z!=0{j=j+A
k=k+A
goto p
}
d=1
a:if d==0{goto f
}
J= *_i32(a,uint32(l0)+36)
l= *_i32(a,uint32(J)+8)
n= *_i32(a,uint32(b)+8)
if l==n{goto r
}
if l==0{goto s
}
if n==0{goto t
}
o=l
p=n
u:B=int32(*_u8(a,uint32(o)))
K=int32(*_u8(a,uint32(p)))
if B!=K{goto v
}
C=1
if B!=0{o=o+C
p=p+C
goto u
}
e=1
b:if e!=0{g=c
goto d
}
f:L= *_i32(a,uint32(b)+12)
D=Fn15433(m,l0,L)
a=m.M
N=m.ExcPending
if N!=0{goto g
}
if D==0{goto e
}
q= *_i32(a,uint32(D)+8)
r= *_i32(a,uint32(b)+8)
if q==r{goto w
}
if q==0{goto x
}
if r==0{goto y
}
s=q
t=r
z:E=int32(*_u8(a,uint32(s)))
O=int32(*_u8(a,uint32(t)))
if E!=O{goto A
}
F=1
if E!=0{s=s+F
t=t+F
goto z
}
f=1
c:if f!=0{g=c
goto d
}
e:P= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(b)+12)
u=Fn15353(m,x,P,Q)
a=m.M
R=m.ExcPending
if R!=0{goto g
}
if c!=0{goto B
}
C:g=u
d:G= *_i32(a,uint32(b))
if G!=0{b=G
c=g
goto j
}
goto l
m:d=1
goto a
n:d=0
goto a
o:d=0
goto a
q:d=0
goto a
r:e=1
goto b
s:e=0
goto b
t:e=0
goto b
v:e=0
goto b
g:return
w:f=1
goto c
x:f=0
goto c
y:f=0
goto c
A:f=0
goto c
B:if u==0{g=c
goto d
}
*_i32(a,uint32(c))=u
goto C
}
func Fn37380(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,e,I,f,t,J,u,v,h,d,K,i,b,w,L,N int32
var x,j,y,O,P,Q,z,R,S,A,k,T,U,B,V,W int32
var l,X,c,C,n,D,Y,Z,g int32
var o,E,p,aa,q,F,ab,r,s,ac,ad,G int64
H=l0
e=0
I=m.G0
f=I-16
m.G0=f
t=Fn37517(m,l1,f+12,64,e)
a=m.M
if t==e{g=e
goto a
}
J= *_i32(a,uint32(f)+12)
u=J+5
if 65536<=uint32(u){goto j
}
v=0
o=base.I64_extend_i32_u(u)
if 4294967295<uint64(o){i=v
goto b
}
h=Fn38022(m,base.I32_wrap_i64(o))
a=m.M
if h==0{i=v
goto b
}
d=Fn38022(m,24)
a=m.M
if d!=0{goto k
}
Fn38023(m,h)
a=m.M
b=0
l:if b==0{goto m
}
w=1
L=int32(*_u8(a,uint32(b)))
if L!=w{goto c
}
E= *_i64(a,uint32(b)+16)
p=E+1
if p==0{goto c
}
aa= *_i64(a,uint32(b)+8)
if uint64(p)<=uint64(aa){goto n
}
c:N=0
*_u8(a,uint32(b))=uint8(N)
d:j=0
y=Fn14991(m,j,j,j)
a=m.M
if l1!=0{goto o
}
z=y
p:R=int32(*_u8(a,uint32(b)))
if R!=1{goto e
}
q= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(q){goto e
}
F=q+4
ab= *_i64(a,uint32(b)+8)
if uint64(F)<=uint64(ab){goto q
}
e:S=0
*_u8(a,uint32(b))=uint8(S)
f:k= *_i32(a,uint32(f)+12)
T=int32(*_u8(a,uint32(b)))
if T!=1{goto g
}
r= *_i64(a,uint32(b)+16)
s=r+base.I64_extend_i32_u(k)
if uint64(s)<uint64(r){goto g
}
ac= *_i64(a,uint32(b)+8)
if uint64(s)<=uint64(ac){goto r
}
g:U=0
*_u8(a,uint32(b))=uint8(U)
h:V=int32(*_u8(a,uint32(b)))
if V==0{goto s
}
W=int32(*_u8(a,uint32(b)))
if W==1{goto t
}
G=0
u:l=base.I32_wrap_i64(G)&65535
X= *_i32(a,uint32(b)+4)
c=Fn38022(m,16)
a=m.M
if c==0{goto v
}
*_u16(a,uint32(c)+10)=uint16(l)
*_u16(a,uint32(c)+8)=uint16(H)
*_i32(a,uint32(c)+4)=768
*_i32(a,uint32(c))=0
if l!=0{goto w
}
*_i32(a,uint32(c)+12)=0
x:n=c
i:D=n
y:if b!=0{goto z
}
A:g=D
a:m.G0=f+16
return g
j:if l2!=0{goto B
}
C:g=e
goto a
B: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=18
goto C
b:b=i
goto l
k: *_i64(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=o
*_i32(a,uint32(d)+4)=h
K=1
*_u8(a,uint32(d))=uint8(K)
*_u8(a,uint32(d)+1)=uint8(int32(1))
i=d
goto b
m:if l2!=0{goto D
}
E:g=e
goto a
D: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=14
goto E
n:x= *_i32(a,uint32(b)+4)
if x==0{goto d
}
*_i64(a,uint32(b)+16)=p
*_u8(a,uint32(x+base.I32_wrap_i64(E)))=uint8(w)
goto d
o:O= *_i32(a,uint32(l1))
P=int32(*_u16(a,uint32(l1)+4))
Q=Fn14991(m,y,O,P)
a=m.M
z=Q
goto p
q:A= *_i32(a,uint32(b)+4)
if A==0{goto f
}
*_i64(a,uint32(b)+16)=F
*_i32(a,uint32(A+base.I32_wrap_i64(q)))=z
goto f
r:B= *_i32(a,uint32(b)+4)
if B==0{goto h
}
*_i64(a,uint32(b)+16)=s
if k!=0{goto F
}
G:goto h
F:base.MemoryCopy(m,B+base.I32_wrap_i64(r),t,k)
goto G
s:if l2!=0{goto H
}
I:D=e
goto y
H: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=20
goto I
t:ad= *_i64(a,uint32(b)+16)
G=ad
goto u
v:n=0
goto i
w:C=Fn37438(m,X,l)
a=m.M
*_i32(a,uint32(c)+12)=C
if C!=0{goto x
}
Fn38023(m,c)
a=m.M
n=0
goto i
z:Y=int32(*_u8(a,uint32(b)+1))
if Y==1{goto J
}
K:Fn38023(m,b)
a=m.M
goto A
J:Z= *_i32(a,uint32(b)+4)
Fn38023(m,Z)
a=m.M
goto K
}
func Fn37497(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var i,d,b,e,j,f,g,k,l,n,c int64
var o,p,h,q,r,s,t,u int32
i= -1
o=int32(*_u8(a,uint32(l0)+40))
if o!=0{c=i
goto a
}
if l2<0{goto b
}
p= *_i32(a,uint32(l0)+32)
if p==0{goto b
}
if l1!=0{goto c
}
if l2==0{goto c
}
b:h=l0+12
if h!=0{goto d
}
e:return-1
a:return c
c:q=int32(*_u8(a,uint32(l0)+53))
if q!=0{c=i
goto a
}
d=0
if l2==d{c=d
goto a
}
r=int32(*_u8(a,uint32(l0)+52))
if r&1!=0{c=d
goto a
}
b=d
f:e=Fn37455(m,l0,l1+base.I32_wrap_i64(b),l2-b,1)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
if e<0{goto h
}
if e!=0{goto i
}
u=1
*_u8(a,uint32(l0)+52)=uint8(u)
g=b
j:k= *_i64(a,uint32(l0)+56)
l=k+g
if uint64(l)<uint64(k){goto k
}
n=l
l: *_i64(a,uint32(l0)+56)=n
c=g
goto a
d: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=18
goto e
g:return 0
h:t=1
*_u8(a,uint32(l0)+53)=uint8(t)
if b==0{goto m
}
j=b
n:return j
m:j= -1
goto n
i:f=b+e
if uint64(l2)<=uint64(f){g=f
goto j
}
b=f
goto f
k:n= -1
goto l
}
func Fn37512(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int64
var h,i,j,k int32
b= *_i64(a,uint32(l1))
if b&2!=0{c= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=c
}else{}
if b&4!=0{d= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=d
}else{}
if b&8!=0{e= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=e
}else{}
if b&16!=0{f= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=f
}else{}
if b&32!=0{h= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=h
}else{}
if b&64!=0{i=int32(*_u16(a,uint32(l1)+52))
*_u16(a,uint32(l0)+52)=uint16(i)
}else{}
if b&128!=0{j=int32(*_u16(a,uint32(l1)+54))
*_u16(a,uint32(l0)+54)=uint16(j)
}else{}
if b&256!=0{k= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=k
}else{}
g= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=g|b
return 0
}
func Fn37622(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,e,b,o,h,p,i,j,q,k,l,d,r,s,t int32
var n,f int32
g=l4& -4
if g==0{return 0
}
c=0
e= -8-l1
for{b=c+l3
o=int32(*_u8(a,uint32(b+3)))
if o==235{h=b+2
p=int32(*_u8(a,uint32(h)))
i=p<<16
j=b+1
q=int32(*_u8(a,uint32(j)))
k=q<<8
l=int32(*_u8(a,uint32(b)))
if l2!=0{d=c+(l1+8)+(i|k|l)<<2
}else{d=e+(i+k+l)<<2
}
r=int32(uint32(d)>>10)
*_u8(a,uint32(j))=uint8(r)
s=int32(uint32(d)>>18)
*_u8(a,uint32(h))=uint8(s)
t=int32(uint32(d)>>2)
*_u8(a,uint32(b))=uint8(t)
}else{}
n=4
f=c+n
if uint32(f)<uint32(g){c=f
e=e-n
continue
}
break
break
}
return f
}
func Fn37642(m*base.Module,l0 int64)int32{var a,b int64
var c int32
a=l0-3
if 30<uint64(a){goto b
}
switch base.I32_wrap_i64(a)-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:goto a
case 29:goto k
default:}
c=26772896
l:return c
a:return 0
k:return 26772608
c:return 26772640
d:return 26772672
e:return 26772704
f:return 26772736
g:return 26772768
i:return 26772800
h:return 26772832
j:return 26772864
b:b=l0-4611686018427387905
if 1<uint64(b){goto a
}
if base.I32_wrap_i64(b)-1!=0{c=26772544
goto l
}
return 26772576
}
func Fn37689(m*base.Module,l0 int64)int32{var a,b int64
var c int32
a=l0-3
if 30<uint64(a){goto b
}
switch base.I32_wrap_i64(a)-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:goto a
case 29:goto k
default:}
c=26781752
l:return c
a:return 0
k:return 26781536
c:return 26781560
d:return 26781584
e:return 26781608
f:return 26781632
g:return 26781656
i:return 26781680
h:return 26781704
j:return 26781728
b:b=l0-4611686018427387905
if 1<uint64(b){goto a
}
if base.I32_wrap_i64(b)-1!=0{c=26781488
goto l
}
return 26781512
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
