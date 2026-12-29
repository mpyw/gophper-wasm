//go:build !arm64 && !amd64

package p207
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p206"
"math"
"unsafe"
)
func Fn709(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,G,b,d,H,u,I,J,v,w,K,L,g,k,l,e int32
var N,x,O,P,y,z,Q,R,h,n,o,f,S,A,T,U int32
var B,V,W,p,q,r,C,X,i,j,D,E,F,Y,s,t int32
var Z,aa int32
c=0
G=m.G0
b=G-48
m.G0=b
d= *_i32(a,uint32(l1))
H=int32(*_u8(a,uint32(l1)+8))
switch H-6{case 0:g=l1
k=d
l=c
goto b
case 1:goto g
default:}
*_i32(a,uint32(b)+32)=d
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+40)=u
I= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+36)=I
if u&65280!=0{goto h
}
i:v=b+32
w=Fn11532(m,v,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if w!=0{g=v
k=w
l=c
goto b
}
Fn11508(m,1,26,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
D=b+32
E=l2
F=l3
j:Fn13803(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=E
t=F
k:if b+16==s{goto l
}
m:if t==b{goto n
}
e:m.G0=b+48
return
b:e= *_i32(a,uint32(l2))
N=int32(*_u8(a,uint32(l2)+8))
switch N-6{case 0:h=l2
n=e
o=c
goto c
case 1:goto o
default:}
*_i32(a,uint32(b)+16)=e
x= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=x
O= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=O
if x&65280!=0{goto p
}
q:y=b+16
z=Fn11532(m,y,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if z!=0{h=y
n=z
o=c
goto c
}
Fn11508(m,2,26,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=b+16
j=l3
f:if g!=b+32{s=i
t=j
goto k
}
D=g
E=i
F=j
goto j
g:g=l1
k=0
l=d
goto b
h:J= *_i32(a,uint32(d))
*_i32(a,uint32(d))=J+1
goto i
a:return
c:f= *_i32(a,uint32(l3))
S=int32(*_u8(a,uint32(l3)+8))
switch S-6{case 0:p=l3
q=f
r=c
goto d
case 1:goto r
default:}
*_i32(a,uint32(b))=f
A= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+8)=A
T= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+4)=T
if A&65280!=0{goto s
}
t:B=Fn11532(m,b,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if B!=0{p=b
q=B
r=0
goto d
}
Fn11508(m,3,26,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=h
j=b
goto f
o:h=l2
n=0
o=e
goto c
p:P= *_i32(a,uint32(e))
*_i32(a,uint32(e))=P+1
goto q
d:C=0
Fn708(m,l0,l,k,o,n,r,q,-1,C,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i=h
j=p
goto f
r:p=l3
q=0
r=f
goto d
s:U= *_i32(a,uint32(f))
*_i32(a,uint32(f))=U+1
goto t
l:Fn13803(m,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto m
n:Fn13803(m,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto e
goto e
}
func Fn886(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,D,b,f,t,E,j,F,G,u,v,H,w,k,I,x int32
var J,K,l,n,L,y,N,O,c,z,o,P,Q,R,S,T int32
var g,U,V,W,h,X,Y,Z,A,B,p,q,r,s,aa int32
var i,ab,C,ac,d,ad,ae int64
e=0
i=0
D=m.G0
b=D-32
m.G0=b
*_i64(a,uint32(b)+8)=1
*_i64(a,uint32(b))=i
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto j
}
j=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto k
}
u=1
v=Fn11520(m,j,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if v!=0{w=v
goto d
}
p=9
q=j
r=u
s=4
e:Fn11503(m,p,r,0,s,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f:m.G0=b+32
return
j:t=1
Fn11502(m,t,4)
a=m.M
E=m.ExcPending
if E==0{p=t
q=e
r=e
s=0
goto e
}
a:return
d:if f==1{goto l
}
k=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto m
}
x=2
J=Fn11526(m,k,b+8,x)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{A=k
B=x
goto g
}
n:if uint32(f)<3{goto o
}
l=l0+80
if f!=4{c=l
d=i
goto b
}
n=l0+96
L=int32(*_u8(a,uint32(l0)+104))
if L==4{goto p
}
y=4
N=Fn11526(m,n,b,y)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{A=n
B=y
goto g
}
ac= *_i64(a,uint32(b))
c=l
d=ac
b:ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=ad
z= *(*int32)(unsafe.Add(a,_consts[0]))
if z!=0{goto q
}
r:R= *(*int32)(unsafe.Add(a,_consts[1]))
S=Fn915(m,R,w,502,b+16,1,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto s
}
if c==0{goto c
}
h= *_i32(a,uint32(c))
X= *_i32(a,uint32(h)+24)
if X!=0{goto t
}
Fn13804(m,h+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(h)+16)=2
c: *_i32(a,uint32(l1)+8)=2
goto f
k:G= *_i32(a,uint32(j))
w=G
goto d
g:p=9
q=A
r=B
s=0
goto e
l:c=e
d=i
goto b
m:ab= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=ab
goto n
o:c=e
d=i
goto b
p:C= *_i64(a,uint32(n))
*_i64(a,uint32(b))=C
c=l
d=C
goto b
q:o= *(*int32)(unsafe.Add(a,_consts[1]))
if o==0{goto h
}
P= *_i32(a,uint32(o)+12)
if P!=0{goto h
}
Q=Fn874(m,z)
a=m.M
*_i32(a,uint32(o)+12)=Q
h:goto r
s:if c==0{goto i
}
g= *_i32(a,uint32(c))
U= *_i32(a,uint32(g)+24)
if U!=0{goto u
}
Fn13804(m,g+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(g)+16)=3
i: *_i32(a,uint32(l1)+8)=4
ae= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1))=ae
goto f
u:Fn11615(m,g,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
t:Fn11615(m,h,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
goto c
}
func Fn888(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,D,b,f,t,E,j,F,G,u,v,H,w,k,I,x int32
var J,K,l,n,L,y,N,O,c,z,o,P,Q,R,S,T int32
var g,U,V,W,h,X,Y,Z,A,B,p,q,r,s,aa int32
var i,ab,C,ac,d,ad,ae int64
e=0
i=0
D=m.G0
b=D-32
m.G0=b
*_i64(a,uint32(b)+8)=1
*_i64(a,uint32(b))=i
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto j
}
j=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto k
}
u=1
v=Fn11520(m,j,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if v!=0{w=v
goto d
}
p=9
q=j
r=u
s=4
e:Fn11503(m,p,r,0,s,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f:m.G0=b+32
return
j:t=1
Fn11502(m,t,4)
a=m.M
E=m.ExcPending
if E==0{p=t
q=e
r=e
s=0
goto e
}
a:return
d:if f==1{c=e
d=i
goto b
}
k=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto l
}
x=2
J=Fn11526(m,k,b+8,x)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{A=k
B=x
goto g
}
m:if uint32(f)<3{c=e
d=i
goto b
}
l=l0+80
if f!=4{goto n
}
n=l0+96
L=int32(*_u8(a,uint32(l0)+104))
if L==4{goto o
}
y=4
N=Fn11526(m,n,b,y)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{A=n
B=y
goto g
}
ac= *_i64(a,uint32(b))
c=l
d=ac
b:ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=0-ad
z= *(*int32)(unsafe.Add(a,_consts[0]))
if z!=0{goto p
}
q:R= *(*int32)(unsafe.Add(a,_consts[1]))
S=Fn915(m,R,w,502,b+16,1,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto r
}
if c==0{goto c
}
h= *_i32(a,uint32(c))
X= *_i32(a,uint32(h)+24)
if X!=0{goto s
}
Fn13804(m,h+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(h)+16)=2
c: *_i32(a,uint32(l1)+8)=2
goto f
k:G= *_i32(a,uint32(j))
w=G
goto d
g:p=9
q=A
r=B
s=0
goto e
l:ab= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=ab
goto m
n:c=l
d=i
goto b
o:C= *_i64(a,uint32(n))
*_i64(a,uint32(b))=C
c=l
d=C
goto b
p:o= *(*int32)(unsafe.Add(a,_consts[1]))
if o==0{goto h
}
P= *_i32(a,uint32(o)+12)
if P!=0{goto h
}
Q=Fn874(m,z)
a=m.M
*_i32(a,uint32(o)+12)=Q
h:goto q
r:if c==0{goto i
}
g= *_i32(a,uint32(c))
U= *_i32(a,uint32(g)+24)
if U!=0{goto t
}
Fn13804(m,g+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(g)+16)=3
i: *_i32(a,uint32(l1)+8)=4
ae= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1))=ae
goto f
t:Fn11615(m,g,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
s:Fn11615(m,h,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
goto c
}
func Fn1298(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ay,b,u,v,L,w,N,x,c,d,y,az,aA,O,P,Q int32
var l,n,aB,aC,aD,R,z,S,A,e,f,B,aE,aF,T,U int32
var V,o,p,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,W int32
var aS,X,aT,Y,aU,aV,aW,Z,aa,g,C,ab,ac,D,ad,E int32
var h,i,F,aX,aY,ae,af,ag,q,r,aZ,a0,a1,ah,ai,G int32
var aj,H,j,k,I,a2,a3,ak,al,am,s,t,a4,a5,a6,an int32
var ao,a7,a8,ap,a9,aq,ba,ar,as,bb,bc,J,K,bd,be,at int32
var bf,au,bg,av,bh,bi,aw int32
var ax,bj,bk,bl,bm,bn int64
_,_=aK,aQ
ay=m.G0
b=ay-16
m.G0=b
ax=0
*_i64(a,uint32(b)+8)=ax
*_i64(a,uint32(b))=ax
if l2!= -1{goto b
}
u= *_i32(a,uint32(l0)+32)
if u==0{goto b
}
v= *_i32(a,uint32(l0)+36)
if v==0{goto b
}
L= *_i32(a,uint32(l1))
w=0
N=int32(*_u8(a,uint32(u)))
if N==w{l=L
n=w
goto c
}
x=u+1
c=L
d=N
n:y=int32(*_u8(a,uint32(c)))
if y==0{goto o
}
if d==y{goto g
}
az=Fn37838(m,d)
a=m.M
aA=Fn37838(m,y)
a=m.M
if az==aA{goto g
}
l=c
n=d
c:aB=Fn37838(m,n)
a=m.M
aC=int32(*_u8(a,uint32(l)))
aD=Fn37838(m,aC)
a=m.M
if aB-aD!=0{goto b
}
R= *_i32(a,uint32(l1)+4)
z=0
S=int32(*_u8(a,uint32(v)))
if S==z{o=R
p=z
goto d
}
A=v+1
e=R
f=S
p:B=int32(*_u8(a,uint32(e)))
if B==0{goto q
}
if f==B{goto h
}
aE=Fn37838(m,f)
a=m.M
aF=Fn37838(m,B)
a=m.M
if aE==aF{goto h
}
o=e
p=f
d:aG=Fn37838(m,p)
a=m.M
aH=int32(*_u8(a,uint32(o)))
aI=Fn37838(m,aH)
a=m.M
if aG-aI!=0{goto b
}
aJ= *_i32(a,uint32(l0)+8)
bj=int64(*_u32(a,uint32(l0)+44))
aK=Fn11225(m,aJ,bj,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+32)
aN=Fn11471(m,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b))=aN
r:aV=Fn1299(m,l0,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto i
}
Z=0
if l2!= -1{goto s
}
aa=Z
t:g=aa
C=Z
u:ab= *_i32(a,uint32(b))
ac= *_i32(a,uint32(l1))
D=0
ad=int32(*_u8(a,uint32(ab)))
if ad==D{q=ac
r=D
goto e
}
E=ab+1
h=ac
i=ad
v:F=int32(*_u8(a,uint32(h)))
if F==0{goto w
}
if i==F{goto j
}
aX=Fn37838(m,i)
a=m.M
aY=Fn37838(m,F)
a=m.M
if aX==aY{goto j
}
q=h
r=i
e:aZ=Fn37838(m,r)
a=m.M
a0=int32(*_u8(a,uint32(q)))
a1=Fn37838(m,a0)
a=m.M
if aZ-a1==0{goto x
}
if C!=0{goto i
}
J=g
K=0
k:bd=Fn1299(m,l0,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{g=J
C=K
goto u
}
i:at= *_i32(a,uint32(b))
if at!=0{goto y
}
z:au= *_i32(a,uint32(b)+4)
if au!=0{goto A
}
B:av= *_i32(a,uint32(b)+8)
if av!=0{goto C
}
l:bi= *_i32(a,uint32(l0)+8)
bn= *_i64(a,uint32(bi)+120)
*_u32(a,uint32(l0)+44)=uint32(bn)
aw=0
D:m.G0=b+16
return aw
b:aP= *_i32(a,uint32(l0)+8)
aQ=Fn11225(m,aP,0,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
W= *_i32(a,uint32(l0)+32)
if W!=0{goto E
}
F:X= *_i32(a,uint32(l0)+36)
if X!=0{goto G
}
H: *_i64(a,uint32(l0)+32)=0
Y= *_i32(a,uint32(l0)+40)
if Y!=0{goto I
}
J: *_i64(a,uint32(l0)+40)=0
goto r
K:l=P
n=w
goto c
o:l=c
n=d
goto c
g:O=1
P=c+O
Q=int32(*_u8(a,uint32(x)))
if Q!=0{x=x+O
c=P
d=Q
goto n
}
goto K
L:o=U
p=z
goto d
q:o=e
p=f
goto d
h:T=1
U=e+T
V=int32(*_u8(a,uint32(A)))
if V!=0{A=A+T
e=U
f=V
goto p
}
goto L
a:return 0
E:Fn11415(m,W)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto F
G:Fn11415(m,X)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto H
I:Fn11415(m,Y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto J
s:aa=l2
goto t
M:q=af
r=D
goto e
w:q=h
r=i
goto e
j:ae=1
af=h+ae
ag=int32(*_u8(a,uint32(E)))
if ag!=0{E=E+ae
h=af
i=ag
goto v
}
goto M
x:ah= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(l1)+4)
G=0
aj=int32(*_u8(a,uint32(ah)))
if aj==G{s=ai
t=G
goto f
}
H=ah+1
j=ai
k=aj
N:I=int32(*_u8(a,uint32(j)))
if I==0{goto O
}
if k==I{goto m
}
a2=Fn37838(m,k)
a=m.M
a3=Fn37838(m,I)
a=m.M
if a2==a3{goto m
}
s=j
t=k
f:a4=Fn37838(m,t)
a=m.M
a5=int32(*_u8(a,uint32(s)))
a6=Fn37838(m,a5)
a=m.M
if a4-a6!=0{goto P
}
if g==0{goto Q
}
J=g-1
K=C
goto k
R:s=al
t=G
goto f
O:s=j
t=k
goto f
m:ak=1
al=j+ak
am=int32(*_u8(a,uint32(H)))
if am!=0{H=H+ak
j=al
k=am
goto N
}
goto R
P:J=g
K=1
goto k
Q:an= *_i32(a,uint32(b)+8)
if an!=0{goto S
}
ao=9844351
T:a7=Fn11471(m,ao)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ap= *_i32(a,uint32(l0)+32)
if ap!=0{goto U
}
V:aq= *_i32(a,uint32(l0)+36)
if aq!=0{goto W
}
X:ar=l0+32
*_i64(a,uint32(l0)+32)=0
as= *_i32(a,uint32(l0)+40)
if as!=0{goto Y
}
Z:bk= *_i64(a,uint32(b)+8)
*_i64(a,uint32(ar)+8)=bk
bl= *_i64(a,uint32(b))
*_i64(a,uint32(ar))=bl
bc= *_i32(a,uint32(l0)+8)
bm= *_i64(a,uint32(bc)+120)
*_u32(a,uint32(l0)+44)=uint32(bm)
aw=a7
goto D
S:ao=an
goto T
U:Fn11415(m,ap)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto V
W:Fn11415(m,aq)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto X
Y:Fn11415(m,as)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto Z
y:Fn11415(m,at)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto z
A:Fn11415(m,au)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto B
C:Fn11415(m,av)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto l
goto l
}
func Fn2376(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,q,c,r,s,t,u,v,w,b,x,y,z,A,d,g int32
var B,h,C,i,D,E,F,G,H,j,k,l,n,I,J,K int32
var o,p,e,L,N int32
_=y
f=0
q=m.G0
c=q-32
m.G0=c
r= *_i32(a,uint32(l0)+28)
s= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(c)+20)=s
*_i32(a,uint32(c)+16)=c+28
t=Fn11538(m,r,9242667,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto c
}
v= *_i32(a,uint32(c)+28)
w= *_i32(a,uint32(v))
b= *_i32(a,uint32(w-8))
if b==0{goto f
}
A=m.G0
d=A-4112
m.G0=d
if b==0{e=f
goto b
}
g= *_i32(a,uint32(b)+uint32(_consts[3]))
if g!=0{goto g
}
h: *_i32(a,uint32(d))=9237319
h=Fn11086(m,d+16,4096,9834883,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=0
*_i32(a,uint32(b)+uint32(_consts[4]))=i
*_u8(a,uint32(b)+148)=uint8(i)
D= *_i32(a,uint32(b))
E=Fn2414(m,b,D,d+16,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=h{e=f
goto b
}
*_i32(a,uint32(b)+144)=0
G=Fn2408(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{e=f
goto b
}
j=b+148
i:k=int32(*_u8(a,uint32(j)))
if 9<uint32((k-48)&255){goto d
}
l=int32(*_u8(a,uint32(b)+149))
if 9<uint32((l-48)&255){goto d
}
n=int32(*_u8(a,uint32(b)+150))
if 9<uint32((n-48)&255){goto d
}
I=int32(*_u8(a,uint32(b)+151))
if I==32{goto j
}
d:J=Fn2408(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto i
}
e=f
b:m.G0=d+4112
if e==0{goto k
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+32
return
a:return
f:x= *(*int32)(unsafe.Add(a,_consts[5]))
y=Fn11970(m,x,9048492,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
g:Fn11415(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[3]))=0
goto h
j:o=k*100+l*10+n-5328
*_i32(a,uint32(b)+144)=o
base.MemoryCopy(m,j,b+152,int32(4092))
p= *_i32(a,uint32(b)+uint32(_consts[4]))
if p!=0{goto l
}
m:e=base.B2i32(o==250)
goto b
l: *_i32(a,uint32(b)+uint32(_consts[4]))=p-4
goto m
k:L=int32(*_u8(a,uint32(b)+148))
if L!=0{goto n
}
e: *_i32(a,uint32(l1)+8)=2
goto c
n: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto e
goto e
}
func Fn4525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,x,y,q,z,r,b,s,i,j,g,t,A,B,C,k int32
var D,u,E,F,v,G,d,e,f,n,c,l,h,o,H,I int32
var p int32
w= *_i32(a,uint32(l4))
x=int32(uint32(w)>>8)
y=w&255
q= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l1))
r=q+z
if z==0{goto e
}
b=l2
s=q
i=x
j=y
f:g=int32(*_i8(a,uint32(s)))
t=g&255
A=t-9
if int32(1)<<(uint(A)%32)&8388627!=0{goto g
}
B=0
h:if B!=0{d=b
e=i
f=j
goto b
}
if t==61{d=b
e=i
f=j
goto b
}
C=g-65
if uint32(C&255)<=25{k=C
goto a
}
if uint32((g-97)&255)<=25{goto i
}
if uint32((g-48)&255)<=9{goto j
}
switch t-43{case 0:k=62
goto a
default:case 4:goto k
}
*_i32(a,uint32(b))= -1
d=b+4
e=i
f=j
b:n=s+1
if uint32(r)<=uint32(n){c=d
l=n
h=e
o=f
goto d
}
if 8<l2+l3<<2-d{b=d
s=n
i=e
j=f
goto f
}
c=d
l=n
h=e
o=f
d:if l==r{goto l
}
*_i32(a,uint32(l4))=o&255|h<<8
p=c
c: *_i32(a,uint32(l0))=l
*_i32(a,uint32(l1))=r-l
return(p-l2)>>2
e:c=l2
l=q
h=x
o=y
goto d
g:B=base.B2i32(uint32(A)<=23)
goto h
a:D=6
u=i<<(uint(D)%32)
E=k|u
F=j+D
if F!=24{d=b
e=E
f=F
goto b
}
v=255
*_i32(a,uint32(b)+8)=E&v
*_i32(a,uint32(b)+4)=int32(uint32(u)>>8)&v
*_i32(a,uint32(b))=int32(uint32(u)>>16)&v
G=0
d=b+12
e=G
f=G
goto b
i:k=g-71
goto a
j:k=g+4
goto a
k:k=63
goto a
l:switch o-12{case 0:default:p=c
goto c
case 6:goto m
}
I=4
*_i32(a,uint32(c))=int32(uint32(h)>>(uint(I)%32))&255
p=c+I
goto c
m:H=255
*_i32(a,uint32(c)+4)=int32(uint32(h)>>2)&H
*_i32(a,uint32(c))=int32(uint32(h)>>10)&H
p=c+8
goto c
}
func Fn5449(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var d,r,s,t,c,u,v,g,w,x,y,z,A,e,f,h int32
var B,C,D,i,E,F,G,H,j,I,J,K,k,L,N,O int32
var P,l,Q,R,S,T,U,n,V,W,X,Y,Z,o,aa,ab int32
var ac,p,ad,ae,af,ag,q,ah,b int32
var ai int64
d=0
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-16
m.G0=c
if 21<uint64(l1){goto d
}
switch base.I32_wrap_i64(l1)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,14,15,17,18:b=d
goto a
case 13:goto e
case 16:goto f
case 19:goto g
case 20:goto h
default:}
z=Fn5355(m,c+7,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{b=d
goto a
}
e=1
f=int32(*_u8(a,uint32(c)+7))
h=int32(*_u8(a,uint32(l0)+16))
if f==int32(uint32(h)>>(uint(e)%32))&e{b=e
goto a
}
B=h&253|f<<1
*_u8(a,uint32(l0)+16)=uint8(B)
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(C))
i= *_i32(a,uint32(D))
E= *_i32(a,uint32(i)+864)
F= *_i32(a,uint32(E)+192)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,i,f)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{b=e
goto a
}
j=0
Fn5440(m,l0,j,9124145,410)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=j
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:if l1!=1000{b=d
goto a
}
u=Fn5355(m,c+7,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{b=d
goto a
}
g= *_i32(a,uint32(l0)+4)
w=int32(*_u8(a,uint32(g)+4))
x=int32(*_u8(a,uint32(c)+7))
y=w&251|x<<2
*_u8(a,uint32(g)+4)=uint8(y)
b=1
goto a
b:return 0
f:Y=Fn5355(m,c+7,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{b=d
goto a
}
o=1
aa=int32(*_u8(a,uint32(c)+7))
*_i32(a,uint32(c))=aa^o
ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(ab))
p= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(p)+864)
ae= *_i32(a,uint32(ad)+144)
af=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,p,201,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af==0{b=o
goto a
}
q=0
Fn5440(m,l0,q,9124145,478)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
b=q
goto a
e:T=Fn5355(m,c+7,l2)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{b=d
goto a
}
n= *_i32(a,uint32(l0)+4)
V=int32(*_u8(a,uint32(n)+4))
W=int32(*_u8(a,uint32(c)+7))
X=V&239|W<<4
*_u8(a,uint32(n)+4)=uint8(X)
b=1
goto a
g:O=Fn5355(m,c+7,l2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O==0{b=d
goto a
}
l= *_i32(a,uint32(l0)+4)
Q=int32(*_u8(a,uint32(l)+4))
R=int32(*_u8(a,uint32(c)+7))
S=Q&247|R<<3
*_u8(a,uint32(l)+4)=uint8(S)
b=1
goto a
h:J=Fn5354(m,c+8,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{b=d
goto a
}
k= *_i32(a,uint32(l0)+4)
L=int32(*_u8(a,uint32(k)+4))
ai= *_i64(a,uint32(c)+8)
N=L&254|base.B2i32(ai==1073741824)
*_u8(a,uint32(k)+4)=uint8(N)
b=1
goto a
}
func Fn5623(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,F,G,H,e,s int64
var I,b,t,J,f,K,g,c,L,N,h,O,u,P,n,o int32
var v,w,x,i,y,j,z,Q,p,R,S,T,q,U,V,W int32
var A,X,Y,d,B,Z,aa,ab,C,ac,D,ad,k,E,ae,af int32
var l,ag,ah,ai,aj,ak,al,am,an int32
r=0
I=m.G0
b=I-16
m.G0=b
*_i64(a,uint32(b)+8)=r
t= *_i32(a,uint32(l0)+28)
if uint32(t-3)<=4294967293{goto g
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[6]))
L=int32(*_u8(a,uint32(l0)+56))
if L==8{goto h
}
p=c
i:if p==0{goto j
}
S= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,S+20,0,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+16
return
g:Fn11502(m,1,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
K=m.ExcPending
if K==0{goto b
}
a:return
c:if t==1{goto d
}
q=l0- -64
U=int32(*_u8(a,uint32(l0)+72))
if U==4{goto k
}
V=Fn11526(m,q,b+8,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto d
}
A=0
Fn11503(m,9,2,A,A,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
h:if c==0{goto c
}
N= *_i32(a,uint32(g))
h= *_i32(a,uint32(N)+16)
if h==c{goto c
}
O=int32(*_u8(a,uint32(c)+16))
if O&1!=0{goto l
}
x=h
m:i= *_i32(a,uint32(x)+8)
y=base.B2i32(i==c)
if i==c{j=y
goto e
}
if i!=0{x=i
goto m
}
j=y
e:z=j
n:if z!=0{goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[6]))
p=Q
goto i
l:u= *_i32(a,uint32(h)+312)
if u==0{goto o
}
P= *_i32(a,uint32(h)+328)
n=P
o=u-1
p:v= *_i32(a,uint32(n))
w=base.B2i32(v==c)
if v==c{j=w
goto e
}
if o!=0{n=n+4
o=o-1
goto p
}
j=w
goto e
o:z=0
goto n
j:Fn11503(m,9,1,0,18,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
d:Y= *_i32(a,uint32(g))
d= *_i32(a,uint32(Y-12))
if d==0{goto q
}
G= *_i64(a,uint32(b)+8)
if G<0{goto r
}
if d==0{goto s
}
ab= *_i32(a,uint32(d)+4)
C=ab
t:H= *_i64(a,uint32(b)+8)
if base.I64_extend_i32_u(C)<=H{goto u
}
D=0
if d==D{goto v
}
ad= *_i32(a,uint32(d))
k=ad
w:if k<=0{goto x
}
E=Fn13257(m,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
Fn13263(m,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
l=D
e=r
y:ag= *_i32(a,uint32(b)+8)
ah=Fn36675(m,d,l,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto z
}
ak= *_i32(a,uint32(b)+8)
al=Fn36673(m,d,l,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn11563(m,l1,e,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:s=e+1
if base.I64_extend_i32_u(k)!=s{l=l+1
e=s
goto y
}
goto b
k:F= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=F
goto d
q:B=0
Fn13876(m,B,9048848,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
r:Fn11511(m,2,9434711,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
s:C=0
goto t
u:Fn11511(m,2,8508940,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
v:k=0
goto w
x: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
z:Fn11559(m,l1,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto f
goto f
}
func Fn5826(m*base.Module,l0 int32){a:=m.M
var l,d,e,n,o,b,p,q,r,g,s,f,t,u,v,w int32
var x,y,z,A,c,h,B,i,C,D,E,F,j,G,H,k int32
var I,J,K,L int32
var N int64
_,_=G,I
l=m.G0
d=l-16
m.G0=d
e= *_i32(a,uint32(l0)+12)
if e!=0{goto d
}
e:b= *_i32(a,uint32(l0))
if b!=0{goto f
}
g:f= *_i32(a,uint32(l0)+236)
if f!=0{goto h
}
i:v=int32(*_u8(a,uint32(l0)+48))
if v&8==0{goto j
}
k:x=int32(*_u8(a,uint32(l0)+160))
if x&8==0{goto l
}
m:z=int32(*_u8(a,uint32(l0)+104))
if z&8==0{goto n
}
o:c= *_i32(a,uint32(l0)+256)
if c!=0{goto p
}
q:D=int32(*_u8(a,uint32(l0)+248))
if D!=0{goto r
}
s:j= *_i32(a,uint32(l0)+220)
if j!=0{goto t
}
u:k= *_i32(a,uint32(l0)+224)
if k!=0{goto v
}
w:K=int32(*_u8(a,uint32(l0)+269))
if K&1!=0{goto x
}
Fn11415(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
y:m.G0=d+16
return
d:n=int32(*_u8(a,uint32(l0)+269))
if n&1!=0{goto z
}
Fn11415(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
A: *_i32(a,uint32(l0)+12)=0
goto e
z:Fn38023(m,e)
a=m.M
goto A
a:return
f:p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto b
}
q=int32(*_u16(a,uint32(l0)+268))
r= *_i32(a,uint32(b))
g=r-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
if q&256!=0{goto B
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b: *_i32(a,uint32(l0))=0
goto g
B:Fn38023(m,b)
a=m.M
goto b
h:t=int32(*_u8(a,uint32(l0)+269))
if t&1!=0{goto C
}
Fn11415(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
D: *_i32(a,uint32(l0)+236)=0
goto i
C:Fn38023(m,f)
a=m.M
goto D
j:Fn13313(m,l0+40)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+48)=8
goto k
l:Fn13313(m,l0+152)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+160)=8
goto m
n:Fn13313(m,l0+96)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+104)=8
goto o
p:h= *_i32(a,uint32(c)+4)
if h&64!=0{goto c
}
B= *_i32(a,uint32(c))
i=B-1
*_i32(a,uint32(c))=i
if i!=0{goto c
}
if h&128!=0{goto E
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c: *_i32(a,uint32(l0)+256)=0
goto q
E:Fn38023(m,c)
a=m.M
goto c
r:E= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+248)=0
*_i32(a,uint32(d)+8)=E
N= *_i64(a,uint32(l0)+240)
*_i64(a,uint32(d))=N
Fn13803(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto s
t:G=Fn11207(m,j,3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+220)=0
goto u
v:I=Fn11207(m,k,3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+224)=0
goto w
x:Fn38023(m,l0)
a=m.M
goto y
}
func Fn6449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,u,i,K,L,o,N,v,O,w,c,j,x,e,k,P int32
var Q,f,y,z,R,S,A,T,U,B,C,p,V,q,d,l int32
var D,r,s,E,t,W,g,X,Y,Z,aa,b,ab,ac,F,ad int32
var G,ae,H,I,af,n,ag int32
var ah,J int64
h=0
u=m.G0
i=u+ -64
m.G0=i
Fn6484(m,l0,9212976,7)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1)+24)
o=Fn11462(m,L<<2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v= *_i32(a,uint32(l1)+20)
if v==0{n=h
goto b
}
O= *_i32(a,uint32(l1)+16)
w=h
c=O
j=h
x=v
e=65535
k=h
f:P=int32(*_u8(a,uint32(l1)+8))
if P&4!=0{goto g
}
Q= *_i32(a,uint32(c)+24)
ah= *_i64(a,uint32(c)+16)
f=Q
y=k
J=ah
z=c+32
h:R=int32(*_u8(a,uint32(c)+8))
if R==0{d=j
l=e
goto c
}
*_i32(a,uint32(o+j<<2))=c
if f!=0{goto i
}
*_i64(a,uint32(i))=J
A=u+ -48
T=Fn11088(m,A,40,9012999,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
B=A
C=T
j:p=j+1
Fn6525(m,l0,B,C,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l3==0{d=p
l=e
goto c
}
q=int32(*_u16(a,uint32(l3)))
if e==65535{d=p
l=q
goto c
}
if e!=q{goto k
}
d=p
l=q
c:D=x-1
if D!=0{w=f
c=z
j=d
x=D
e=l
k=y
goto f
}
r=0
if d<=r{n=r
goto b
}
s=o
E=d
l:t= *_i32(a,uint32(s))
W=int32(*_u8(a,uint32(t)+8))
if W==6{goto m
}
Z=Fn13655(m,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=Z
e:ab= *_i32(a,uint32(b)+16)
Fn6484(m,l0,b+20,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
F= *_i32(a,uint32(b)+4)
if F&64!=0{goto d
}
ad= *_i32(a,uint32(b))
G=ad-1
*_i32(a,uint32(b))=G
if G!=0{goto d
}
if F&128!=0{goto n
}
Fn11415(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d:H=E-1
if H!=0{s=s+4
E=H
goto l
}
n=r
b:Fn11415(m,o)
a=m.M
ag=m.ExcPending
if ag==0{m.G0=i- -64
return n
}
a:return 0
k:I=0
Fn10898(m,I,2,9599697,I)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n= -1
goto b
g:f=w
y=k+1
J=base.I64_extend_i32_u(k)
z=c+16
goto h
i:S= *_i32(a,uint32(f)+16)
B=f+20
C=S
goto j
m:g= *_i32(a,uint32(t))
X=int32(*_u8(a,uint32(g)+4))
if X&64!=0{b=g
goto e
}
Y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Y+1
b=g
goto e
n:Fn38023(m,b)
a=m.M
goto d
}
func Fn6630(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aD,c,g,N,i,O,P,r,s,Q,R,t,aE,u,aF,aG int32
var aH,b,d,aI,aJ,S,v,w,j,aK,T,h,U,e,aL,V int32
var W,k,X,x,y,aM,aN,Y,l,Z,aO,z,aa,ab,ac,ad int32
var A,aP,ae,aQ,af,n,ag,B,C,aR,aS,ah,o,ai,aT,D int32
var aj,ak,al,am,E,aU,an,aV,ao,ap,F,aq,G,H,aW,ar int32
var p,as,at,I,aX,aY,J,au,av,K,aZ,aw,a0,f,ax,a1 int32
var a2,a3,a4,a5,a6,a7,a8,ay,a9,ba,bb,bc,bd,L,be,az int32
var bf,bg,bh,aA,aB,bi,aC,bj,q int32
aD=m.G0
c=aD-32
m.G0=c
g= *_i32(a,uint32(l0))
N= -1
i=l1+20
O=Fn37997(m,i)
a=m.M
if uint32(O-257)<4294967040{t=N
goto f
}
P=O
r=i
h:s=int32(*_u8(a,uint32(r)))
if uint32((s&223-65)&255)<26{goto d
}
if uint32((s-48)&255)<10{goto d
}
if s&254==44{goto d
}
t= -1
f:if t== -1{goto i
}
u= *_i32(a,uint32(l1)+16)
aF= *_i32(a,uint32(g))
aG= *_i32(a,uint32(aF)+136)
aH= *_i32(a,uint32(aG)+16)
b=u+aH
d=Fn11462(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(g))
S= *_i32(a,uint32(aJ)+136)
v= *_i32(a,uint32(S)+16)
if v!=0{goto j
}
k:if u!=0{goto l
}
m:w=0
if b<=w{h=w
goto g
}
j=w
n:aK=int32(*_u8(a,uint32(d+j)))
if aK==123{h=j
goto g
}
T=j+1
if b!=T{j=T
goto n
}
o:if b<=0{goto p
}
W=0
if b!=1{goto q
}
ad=d
A=W
r:aP=int32(*_u8(a,uint32(ad)))
ae=8
aQ=int32(*_u16(a,uint32((aP^int32(uint32(A&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[7])))
f=aQ^A<<(uint(ae)%32)
b: *_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+16)=d
ax=0
a1=Fn6514(m,ax,ax,c+28,9206186,8635180,c+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn11415(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=0
*_u16(a,uint32(g)+16)=uint16(a4)
a5= *_i32(a,uint32(c)+28)
a6=Fn6974(m,g,base.I32_extend16_s(f&16383),a5,a1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if 0<=a6{goto s
}
t:ay=0
Fn10898(m,ay,8,8953885,ay)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(c)+28)
Fn11415(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
q= -1
e:m.G0=c+32
return q
u:t=0
goto f
d:Q=1
R=P-Q
if R!=0{P=R
r=r+Q
goto h
}
goto u
i: *_i32(a,uint32(c))=i
Fn10898(m,0,8,8620893,c)
a=m.M
aE=m.ExcPending
if aE==0{q=N
goto e
}
a:return 0
j:base.MemoryCopy(m,d,S+20,v)
goto k
l:base.MemoryCopy(m,d+v,i,u)
goto m
v:if e<=0{goto w
}
ao=d+h
ap=0
if e!=1{goto x
}
av=ao
K=ap
y:aZ=int32(*_u8(a,uint32(av)+1))
aw=8
a0=int32(*_u16(a,uint32((aZ^int32(uint32(K&65280)>>(uint(aw)%32)))<<1)+uint32(_consts[7])))
f=a0^K<<(uint(aw)%32)
goto b
c:if b<=0{goto z
}
af=0
if b!=1{goto A
}
am=d
E=af
B:aU=int32(*_u8(a,uint32(am)))
an=8
aV=int32(*_u16(a,uint32((aU^int32(uint32(E&65280)>>(uint(an)%32)))<<1)+uint32(_consts[7])))
f=aV^E<<(uint(an)%32)
goto b
C:if h^-1+b==e{goto c
}
if e!=0{goto v
}
goto c
g:if b==h{goto o
}
U=h+1
if b<=U{goto c
}
e=0
D:aL=int32(*_u8(a,uint32(e+(d+U))))
if aL==125{goto C
}
V=e+1
if h^-1+b!=V{e=V
goto D
}
goto c
p:f=0
goto b
q:k=d
X=b&2147483646
x=W
E:y=1
aM=int32(*_u8(a,uint32(k+y)))
aN=int32(*_u8(a,uint32(k)))
Y=65280
l=8
Z=int32(*_u16(a,uint32((aN^int32(uint32(x&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[7])))
aO=int32(*_u16(a,uint32((aM^int32(uint32((Z^x<<(uint(l)%32))&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[7])))
z=aO^Z<<(uint(l)%32)
aa=2
ab=k+aa
ac=X-aa
if ac!=0{k=ab
X=ac
x=z
goto E
}
if b&1==0{f=z
goto b
}
ad=ab
A=z
goto r
z:f=0
goto b
A:n=d
ag=b&2147483646
B=af
F:C=1
aR=int32(*_u8(a,uint32(n+C)))
aS=int32(*_u8(a,uint32(n)))
ah=65280
o=8
ai=int32(*_u16(a,uint32((aS^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[7])))
aT=int32(*_u16(a,uint32((aR^int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[7])))
D=aT^ai<<(uint(o)%32)
aj=2
ak=n+aj
al=ag-aj
if al!=0{n=ak
ag=al
B=D
goto F
}
if b&1==0{f=D
goto b
}
am=ak
E=D
goto B
w:f=0
goto b
x:F=ao
aq=e&2147483646
G=ap
G:H=1
aW=int32(*_u8(a,uint32(F+H)))
ar=65280
p=8
as=int32(*_u16(a,uint32((aW^int32(uint32(G&ar)>>(uint(p)%32)))<<(uint(H)%32))+uint32(_consts[7])))
at=2
I=F+at
aX=int32(*_u8(a,uint32(I)))
aY=int32(*_u16(a,uint32((int32(uint32((as^G<<(uint(p)%32))&ar)>>(uint(p)%32))^aX)<<(uint(H)%32))+uint32(_consts[7])))
J=aY^as<<(uint(p)%32)
au=aq-at
if au!=0{F=I
aq=au
G=J
goto G
}
if e&1==0{f=J
goto b
}
av=I
K=J
goto y
H:bc= *_i32(a,uint32(c)+28)
Fn11415(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
L=Fn6953(m,g,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if L==0{goto I
}
bg= *_i32(a,uint32(g)+uint32(_consts[8]))
if bg==0{goto J
}
aB=0
Fn10898(m,aB,8,8903654,aB)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aC= -1
K:Fn6952(m,L,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
q=aC
goto e
s:a8= *_i32(a,uint32(g)+uint32(_consts[8]))
if a8==0{goto H
}
goto t
I:az=0
Fn10898(m,az,8,8903654,az)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
q= -1
goto e
J:bh= *_i32(a,uint32(L)+4)
if bh!=1{goto L
}
aA=0
M:aC=aA
goto K
L:aA= -1
goto M
}
func Fn6676(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,b,F,l,o,c,G,f,g,H,p,I,d,J,q,h int32
var i,r,K,L,s,N,t,O,u,v,k,P,w,n,j,Q int32
var R,S,x,T,y,U,V,W,z,X,A,Y,Z,aa,B,ab int32
var C,ac,ad,ae int32
var af,ag,ah,e,ai,aj,ak,al,D int64
_=Q
E=m.G0
b=E-32
m.G0=b
F= *_i32(a,uint32(l1))
l= *_i32(a,uint32(F)+24)
o=l+1
c=Fn11470(m,o,16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=Fn37997(m,l0)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
p=g+20
if f!=0{goto h
}
i:I=0
*_u8(a,uint32(f+p))=uint8(I)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=g
d=Fn11439(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d)+16)=24
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=0
*_u8(a,uint32(d)+44)=uint8(q)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=d
af= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(d)+20)=af
ag= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(d)+28)=ag
ah= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(d)+36)=ah
if q<l{goto j
}
k:Q=Fn12020(m,l2,b+16,b,o,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(c)+9))
if S==0{goto c
}
x= *_i32(a,uint32(c))
T= *_i32(a,uint32(x))
y=T-1
*_i32(a,uint32(x))=y
if y!=0{goto c
}
U= *_i32(a,uint32(c))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:W=int32(*_u8(a,uint32(b)+25))
if W==0{goto d
}
z= *_i32(a,uint32(b)+16)
X= *_i32(a,uint32(z))
A=X-1
*_i32(a,uint32(z))=A
if A!=0{goto d
}
Y= *_i32(a,uint32(b)+16)
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:aa=int32(*_u8(a,uint32(b)+9))
if aa==0{goto e
}
B= *_i32(a,uint32(b))
ab= *_i32(a,uint32(B))
C=ab-1
*_i32(a,uint32(B))=C
if C!=0{goto e
}
ac= *_i32(a,uint32(b))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae==0{m.G0=b+32
return
}
a:return
h:base.MemoryCopy(m,p,l0,f)
goto i
j:h=c+16
e=0
l:i= *_i32(a,uint32(l1))
r=0
K=int32(*_u8(a,uint32(i)+8))
if K&4!=0{goto m
}
t= *_i32(a,uint32(i)+16)
O= *_i32(a,uint32(i)+12)
u= *_i32(a,uint32(t+(O|base.I32_wrap_i64(e))<<2))
if u== -1{n=r
goto b
}
v=u
n:k=v+t
aj= *_i64(a,uint32(k)+16)
if aj!=e{goto f
}
P= *_i32(a,uint32(k)+24)
if P!=0{goto f
}
j=k
g:if j==0{goto o
}
ak= *_i64(a,uint32(j)+8)
*_i64(a,uint32(h)+8)=ak
al= *_i64(a,uint32(j))
*_i64(a,uint32(h))=al
p:D=e+1
if base.I64_extend_i32_u(l)!=D{h=h+16
e=D
goto l
}
goto k
b:j=n
goto g
m:ai=int64(*_u32(a,uint32(i)+20))
if uint64(e)<uint64(ai){goto q
}
r:j=0
goto g
q:L= *_i32(a,uint32(i)+16)
s=L+base.I32_wrap_i64(e)<<4
N=int32(*_u8(a,uint32(s)+8))
if N!=0{n=s
goto b
}
goto r
s:n=r
goto b
f:w= *_i32(a,uint32(k)+12)
if w!= -1{v=w
goto n
}
goto s
o: *_i32(a,uint32(h+8))=1
goto p
}
func Fn6710(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6440(m,l0,l1,h,9206186,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6993(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=4981
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6719(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6420(m,l0,h,9234432,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6986(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=4991
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6747(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6440(m,l0,l1,h,9285715,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6988(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=4990
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6828(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6366(m,l0,h,9305456,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6999(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5002
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6830(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6366(m,l0,h,9305470,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6999(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5002
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6831(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6366(m,l0,h,9295644,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6999(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5002
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6835(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6373(m,l0,h,9248582,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6991(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5003
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6836(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6373(m,l0,h,9231141,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6991(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5003
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6841(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6366(m,l0,h,9295658,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6999(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=5002
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6851(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6422(m,l0,h,9240864,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn7000(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=4992
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6928(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,f,h,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,G,i,H,I,j,J,k,K,e int32
var L,N,l,O,g,P,n,Q,R,S int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=0
f=d-83320
h= *_i32(a,uint32(f))
p=int32(*_u16(a,uint32(h)+148))
*_u16(a,uint32(d-83304))=uint16(base.B2i32(p!=1))
q=Fn6420(m,l0,h,9234420,b,b+8,b+6,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s=int32(*_i16(a,uint32(b)+6))
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(b)+8)
v=Fn6974(m,f,s,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto d
}
e:y= *_i32(a,uint32(b))
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:A= *_i32(a,uint32(b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+148))
if D==1{goto g
}
R= *_i32(a,uint32(b)+12)
Fn6986(m,l0,l1,f,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:x= *_i32(a,uint32(d-1328))
if x==0{goto f
}
goto e
g:E=int32(*_u16(a,uint32(b)+6))
F= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=F
*_u16(a,uint32(c)+4)=uint16(E)
*_i32(a,uint32(c))=4991
H= *_i32(a,uint32(f))
I=int32(*_u8(a,uint32(H)+200))
*_u8(a,uint32(c)+16)=uint8(I)
j=d-17756
J= *_i32(a,uint32(j))
if J==i{goto h
}
k=d-17752
K= *_i32(a,uint32(k))
*_i32(a,uint32(K)+12)=c
*_i32(a,uint32(k))=c
i:e= *_i32(a,uint32(l0)+16)
L=int32(*_u8(a,uint32(l0)+24))
if L!=10{goto j
}
g= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=n
*_i32(a,uint32(l1)+4)=P
*_i32(a,uint32(l1))=g
if n&65280==0{goto b
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto b
h: *_i32(a,uint32(j))=c
*_i32(a,uint32(d-17752))=c
goto i
j:N= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=e
if l&65280==0{goto b
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto b
}
func Fn6982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,r,s,b,t,u,v,w,x,y,z,A,g,B,C,d int32
var h,D,E,F,G,H,i,I,j,J,K,L,N,O,P,Q int32
var c,R,e,S,k,T,U,V,W,X int32
var l,f,n,o,Y,p,Z int64
_=W
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
b=s-16
m.G0=b
l=0
*_i64(a,uint32(b)+8)=l
*_i64(a,uint32(b))=l
t= *_i32(a,uint32(l1)+uint32(_consts[12]))
if t==42{goto f
}
g:u= *_i32(a,uint32(l1))
v=int32(*_u16(a,uint32(u)+148))
if v!=1{goto h
}
Fn11567(m,l1+81960,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
i:n=1
o=f+n
if uint64(o)<=uint64(n){goto j
}
if l2!=0{goto k
}
p=f
l:d= *_i32(a,uint32(l1)+uint32(_consts[14]))
h= *_i32(a,uint32(l1))
D= *_i32(a,uint32(h)+112)
*_i32(a,uint32(d)+112)=D
E= *_i32(a,uint32(h)+120)
*_i32(a,uint32(d)+120)=E
F=m.T0[l3].(func(*base.Module,int32,int32,int64,int32)int32)(m,d,b,p,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!= -1{goto c
}
H=int32(*_u8(a,uint32(b)+9))
if H==0{goto d
}
i= *_i32(a,uint32(b))
I= *_i32(a,uint32(i))
j=I-1
*_i32(a,uint32(i))=j
if j!=0{goto d
}
J= *_i32(a,uint32(b))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:L= *_i32(a,uint32(l1))
N=int32(*_u16(a,uint32(L)+148))
if N!=1{goto m
}
Fn11567(m,l1+81960,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
f:f= *_i64(a,uint32(l1)+uint32(_consts[13]))
if-2<f{goto i
}
goto g
h: *_i32(a,uint32(l0)+8)=2
goto b
a:return
c:P= *_i32(a,uint32(l1))
Q=int32(*_u16(a,uint32(P)+148))
if Q!=1{goto n
}
V= *_i32(a,uint32(l1)+uint32(_consts[15]))
W=Fn13301(m,V,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
j:if base.I32_wrap_i64(o)!=1{goto o
}
p:z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b))=z
g=775
q: *_i32(a,uint32(b)+8)=g
goto c
o:x= *_i32(a,uint32(l1))
y=int32(*_u8(a,uint32(x)+186))
if y!=0{g=1
goto q
}
goto p
k:B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=B
Y= *_i64(a,uint32(l1)+uint32(_consts[13]))
p=Y
goto l
m: *_i32(a,uint32(l0)+8)=2
goto b
n:c= *_i32(a,uint32(b))
R=int32(*_u8(a,uint32(b)+8))
if R!=10{goto r
}
e= *_i32(a,uint32(c)+8)
S= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+8)=k
*_i32(a,uint32(l0)+4)=S
*_i32(a,uint32(l0))=e
if k&65280!=0{goto s
}
t:Fn13803(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
r:Z= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l0)+4)=Z
*_i32(a,uint32(l0))=c
goto b
s:T= *_i32(a,uint32(e))
*_i32(a,uint32(e))=T+1
goto t
}
func Fn7313(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,C,c,l,D,E,n,F,G,H,I,o,J int32
var p,q,K,L,e,r,N,d,s,O,f,P,g,Q,t,R int32
var S,T,i,U,j,u,V,W,X,k,v,Y,h,Z,aa,w int32
var ab,ac,ad,x,y int32
_,_=S,ac
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=0{goto f
}
C= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(C-16))
if c==0{goto g
}
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
I=int32(*_u8(a,uint32(c)+19))
if I&1==0{goto c
}
o= *_i32(a,uint32(c)+216)
if o==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[16]))
p= *_i32(a,uint32(J+o))
if p!=0{goto h
}
i:K=Fn11541(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=K
d:r= *_i32(a,uint32(e)+20)
if r==0{goto b
}
N= *_i32(a,uint32(e)+16)
d=N
s=r<<5
j:O=int32(*_u8(a,uint32(d+8)))
if O==0{goto e
}
f= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(f)+12))
if P&64==0{goto e
}
g= *_i32(a,uint32(d+24))
Q= *_i32(a,uint32(c)+348)
if Q!=0{goto k
}
t=27996872
l:R= *_i32(a,uint32(t))
S=Fn11547(m,b,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i= *_i32(a,uint32(b))
*_i32(a,uint32(i-8))=7
*_i32(a,uint32(i-16))=f
U= *_i32(a,uint32(f)+24)
*_i32(a,uint32(i-12))=U
j= *_i32(a,uint32(b))
*_i32(a,uint32(j)+32)=g
u=6
V=int32(*_u8(a,uint32(g)+4))
if V&64==0{goto m
}
k=j
v=u
n: *_i32(a,uint32(j)+40)=v
Y= *_i32(a,uint32(f)+24)
h= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(k)+48)=h
Z=int32(*_u8(a,uint32(h)+4))
if Z&64!=0{goto o
}
aa= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aa+1
w=262
p: *_i32(a,uint32(k)+56)=w
ab= *_i32(a,uint32(l1))
ac=Fn13302(m,ab,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:x=32
y=s-x
if y!=0{d=d+x
s=y
goto j
}
b:m.G0=b+16
return
f:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
g:l= *(*int32)(unsafe.Add(a,_consts[17]))
if l!=0{goto q
}
r:n=0
Fn13876(m,n,8521472,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
q:D= *_i32(a,uint32(l)+16)
E= *(*int32)(unsafe.Add(a,_consts[18]))
if D==E{goto b
}
goto r
c:e=c+160
goto d
h:q= *_i32(a,uint32(p)+4)
if q!=0{e=q
goto d
}
goto i
k:t=27996876
goto l
m:W= *_i32(a,uint32(g))
*_i32(a,uint32(g))=W+1
X= *_i32(a,uint32(b))
k=X
v=262
goto n
o:w=u
goto p
}
func Fn7357(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,j,t,u,v,h,g,w,d,c,x,k,y,z,l int32
var A,B,C,D,f,E,e,F,n,G,H,I,J,i,K,L int32
var N,O,o,P,p,Q,R,S,T,U,q,V,W,X,Y,r int32
_=K
s=m.G0
b=s-32
m.G0=b
j=Fn9432(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+28)=j
u=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if u==1{goto g
}
h: *_i32(a,uint32(b)+24)=l0
if l1!=0{goto i
}
j:Fn7358(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+28)
Fn9433(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
r=0
k:m.G0=b+32
return r
a:return 0
g:v=1
*_u8(a,uint32(j)+40)=uint8(v)
goto h
b:X= *_i32(a,uint32(b)+28)
Fn9433(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r= -1
goto k
l:T=int32(*_u8(a,uint32(c)+4))
if T&64!=0{goto c
}
U= *_i32(a,uint32(c))
q=U-1
*_i32(a,uint32(c))=q
if q!=0{goto c
}
Fn11415(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:Fn7358(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
i:h=l0+l1
g=l0
m:w=int32(*_u8(a,uint32(g)))
d=w&127
if uint32(h)<=uint32(g+d){goto b
}
c=Fn11462(m,(d+28)&248)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if d!=0{goto n
}
o:y=0
*_u8(a,uint32(d+k))=uint8(y)
z= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=z+d+1
l=Fn9439(m,b+28)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn9440(m,l,b+24,h,b+28)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto l
}
*_i32(a,uint32(b)+16)=13
*_i32(a,uint32(b)+8)=l
D=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if D!=10{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[21]))
E=int32(*_u8(a,uint32(f)+16))
if E!=7{goto d
}
e= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(e))
if uint32(F)<2{goto p
}
n=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(f)+16)=775
*_i32(a,uint32(f)+8)=n
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{i=n
goto e
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J= *_i32(a,uint32(f)+8)
i=J
e:K=Fn13286(m,i,c,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:N=int32(*_u8(a,uint32(c)+4))
if N&64!=0{goto f
}
O= *_i32(a,uint32(c))
o=O-1
*_i32(a,uint32(c))=o
if o!=0{goto f
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f:p= *_i32(a,uint32(b)+24)
if uint32(p)<uint32(h){g=p
goto m
}
goto j
n:base.MemoryCopy(m,k,g+1,d)
goto o
p:i=e
goto e
}
func Fn7667(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,e,c,r,b,j,s,t,u,v,w,x,y,g int32
var h,z,A,k,B,C,D,E,l,d,i,F,n,G,H,I int32
var J,K,L,f int32
_=D
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
e=q-16
m.G0=e
c=Fn11435(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b= *_i32(a,uint32(l2))
j=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l2))=b+1
s= *_i32(a,uint32(b)+1)
*_i32(a,uint32(l2))=b+5
*_i32(a,uint32(c))=base.I32_extend8_s(j)
*_i32(a,uint32(c)+4)=s
t= *_i32(a,uint32(b)+5)
*_i32(a,uint32(l2))=b+9
*_i32(a,uint32(c)+8)=t
switch j{case 0:goto e
case 1,2,3:goto f
case 4:goto g
case 5:goto h
default:}
c:m.G0=e+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
b: *_i32(a,uint32(c)+12)=f
goto c
h:H=int32(*_u8(a,uint32(b)+12))
I=int32(*_u8(a,uint32(b)+11))
J=int32(*_u8(a,uint32(b)+10))
K=int32(*_u8(a,uint32(b)+9))
*_i32(a,uint32(l2))=b+13
L= *_i32(a,uint32(l0+J<<10+K<<2+I<<18+H<<26))
f=L
goto b
g:d= *_i32(a,uint32(b)+9)
*_i32(a,uint32(l2))=b+13
if d==2147483647{f=0
goto b
}
i=Fn11462(m,d+1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n= *_i32(a,uint32(l2))
if d!=0{goto i
}
j:G=0
*_u8(a,uint32(d+i))=uint8(G)
*_i32(a,uint32(l2))=d+n
f=i
goto b
f:g= *_i32(a,uint32(b)+9)
*_i32(a,uint32(l2))=b+13
h=Fn11440(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+12)=h
Fn13253(m,h,g,5781,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{goto c
}
k=g
k:B=Fn7667(m,l0,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=B
D=Fn13301(m,h,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l=k-1
if l!=0{k=l
goto k
}
goto c
e:u=int32(*_u8(a,uint32(b)+12))
v=int32(*_u8(a,uint32(b)+11))
w=int32(*_u8(a,uint32(b)+10))
x=int32(*_u8(a,uint32(b)+9))
*_i32(a,uint32(l2))=b+13
y= *_i32(a,uint32(l1+w<<10+x<<2+v<<18+u<<26))
f=y
goto b
i:base.MemoryCopy(m,i,n,d)
goto j
}
func Fn7914(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,k int32
var A,e,a9,B,n,ba,l,f,bb,c,C,bc,D,bd,E,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,F,o,G,H,I,J,K int32
var p,q,r,L,N,O,P,Q,R,S,T,g,U,V,h,W int32
var X,i,Y,Z,j,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,s,t,ax,ay int32
var az,aA,aB,aC,aD,aE,u,v,aF,aG,aH,aI,aJ,aK,aL,w int32
var x,aM,aN,aO,aP,aQ,aR,y,z,aS,aT,bo,bp,aU,bq,br int32
var bs,bt,bu,bv,bw int32
var aV,bx int64
_=bs
d=m.G0
b=d+ -64
m.G0=b
aW= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d+-32))=d+ -20
*_i32(a,uint32(b)+28)=d+ -4
*_i32(a,uint32(b)+24)=d+ -24
*_i32(a,uint32(b)+20)=d+ -8
*_i32(a,uint32(b)+16)=d+ -16
aX=Fn11538(m,aW,8543744,d+-48)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX== -1{goto d
}
aV= *_i64(a,uint32(b)+48)
if uint64(aV-4294967271)<=18446744069414584345{goto e
}
a3= *_i32(a,uint32(b)+40)
if a3!=24{goto f
}
a6= *_i32(a,uint32(b)+44)
if a6!=32{goto g
}
k=base.I32_wrap_i64(aV)
A=(k+28)& -8
if uint32(A)<uint32(k){goto h
}
e=Fn11462(m,A)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(e)+16)=k
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
B=20
n=e+B
ba=0
*_u8(a,uint32(k+n))=uint8(ba)
bx= *_i64(a,uint32(b)+48)
l= *_i32(a,uint32(b)+56)
f= *_i32(a,uint32(b)+60)
bb=m.G0
c=bb-32
m.G0=c
C=12
bc= *_i32(a,uint32(l+C))
D=8
bd= *_i32(a,uint32(l+D))
E=4
be= *_i32(a,uint32(l+E))
bf= *_i32(a,uint32(f+28))
bg= *_i32(a,uint32(f+24))
bh= *_i32(a,uint32(f+B))
bi= *_i32(a,uint32(f+16))
bj= *_i32(a,uint32(f+C))
bk= *_i32(a,uint32(f+D))
bl= *_i32(a,uint32(f+E))
bm= *_i32(a,uint32(l))
bn= *_i32(a,uint32(f))
F=bm
o=bn
G=857760878
H=1634760805
I=2036477234
J=bc
K=be
p=bj
q=bk
r=bl
L=bf
N=bg
O=bi
P=1797285236
Q=bd
R=bh
S=10
i:T=o+H
g=16
U=base.I32_rotl(F^T,g)
V=U+O
h=12
W=base.I32_rotl(V^o,h)
X=W+T
i=8
Y=base.I32_rotl(X^U,i)
Z=Y+V
j=7
aa=base.I32_rotl(Z^W,j)
ab=p+P
ac=base.I32_rotl(J^ab,g)
ad=ac+L
ae=base.I32_rotl(ad^p,h)
af=ae+ab
ag=aa+af
ah=I+q
ai=base.I32_rotl(Q^ah,g)
aj=ai+N
ak=base.I32_rotl(aj^q,h)
al=ak+ah
am=base.I32_rotl(al^ai,i)
an=base.I32_rotl(ag^am,g)
ao=G+r
ap=base.I32_rotl(K^ao,g)
aq=ap+R
ar=base.I32_rotl(aq^r,h)
as=ar+ao
at=base.I32_rotl(as^ap,i)
au=at+aq
av=an+au
aw=base.I32_rotl(av^aa,h)
s=aw+ag
t=base.I32_rotl(s^an,i)
ax=t+av
ay=base.I32_rotl(ac^af,i)
az=ay+ad
aA=base.I32_rotl(az^ae,j)
aB=aA+al
aC=base.I32_rotl(aB^at,g)
aD=aC+Z
aE=base.I32_rotl(aD^aA,h)
u=aE+aB
v=base.I32_rotl(u^aC,i)
aF=v+aD
aG=aj+am
aH=base.I32_rotl(aG^ak,j)
aI=aH+as
aJ=base.I32_rotl(aI^Y,g)
aK=aJ+az
aL=base.I32_rotl(aK^aH,h)
w=aL+aI
x=base.I32_rotl(w^aJ,i)
aM=x+aK
aN=base.I32_rotl(ar^au,j)
aO=aN+X
aP=base.I32_rotl(aO^ay,g)
aQ=aP+aG
aR=base.I32_rotl(aQ^aN,h)
y=aR+aO
z=base.I32_rotl(y^aP,i)
aS=z+aQ
aT=S-1
if aT!=0{F=x
o=base.I32_rotl(ax^aw,j)
G=w
H=y
I=u
J=z
K=v
p=base.I32_rotl(aF^aE,j)
q=base.I32_rotl(aM^aL,j)
r=base.I32_rotl(aS^aR,j)
L=aM
N=aS
O=aF
P=s
Q=t
R=ax
S=aT
goto i
}
*_i32(a,uint32(c))=y
*_i32(a,uint32(c+28))=z
*_i32(a,uint32(c+24))=t
*_i32(a,uint32(c+20))=v
*_i32(a,uint32(c+16))=x
*_i32(a,uint32(c+12))=s
*_i32(a,uint32(c+8))=u
*_i32(a,uint32(c+4))=w
bo=Fn37002(m,n,bx,l+16,c)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
m.G0=c+32
if bo!=0{goto j
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
bu= *_i32(a,uint32(b)+48)
bv=0
*_u8(a,uint32(n+bu))=uint8(bv)
b:m.G0=b- -64
return
h: *_i32(a,uint32(b))=k
Fn13872(m,1,9517805,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
d:aZ= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
e:a1= *(*int32)(unsafe.Add(a,_consts[22]))
Fn11514(m,a1,1,9435437,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
f:a4= *(*int32)(unsafe.Add(a,_consts[22]))
Fn11514(m,a4,2,8840224,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
g:a7= *(*int32)(unsafe.Add(a,_consts[22]))
Fn11514(m,a7,3,8838582,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
j:aU= *_i32(a,uint32(e)+4)
if aU&64!=0{goto c
}
if aU&128!=0{goto k
}
Fn11415(m,e)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c:br= *(*int32)(unsafe.Add(a,_consts[22]))
bs=Fn11970(m,br,8647430,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
k:Fn38023(m,e)
a=m.M
goto c
}
func Fn8038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,b,c,A,Y,B,Z,aa,ab,ac,C,D,ad,E,ae,af int32
var q,ag,ah,F,ai,aj,f,ak,al,am,an,ao,d,r,ap,G int32
var s,H,j,k,I,aq,ar,J,t,K,u,i,as,l,at,au int32
var L,av,N,aw,ax,O,ay,P,az,Q,R,n,aA,S,v,w int32
var e,T,U,aB,V,aC,aD,W,g,aE,aF,aG,x,o,aH,h int32
var X,aI,aJ,y,aK,p,aL,aM int64
_=aI
z=0
b=m.G0
c=b+ -64
m.G0=c
if l0==z{goto d
}
A= *_i32(a,uint32(l1-16))
if A==0{goto d
}
Y= *_i32(a,uint32(l1)+16)
B=0
Fn12023(m,A,l1,Y,b+-32,1,l2,B,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn13668(m,b+-32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn13803(m,b+-32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if aa==0{h=z
goto b
}
if l3==0{h=1
goto b
}
C= *_i32(a,uint32(l1-24))
if C==0{goto d
}
if l2==0{goto m
}
D=l2
n:ad= *_i32(a,uint32(l1)+16)
E=0
Fn12023(m,C,l1,ad,b+-32,1,D,E,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(c)+40))
if af!=0{goto o
}
q=28089048
p:ag=Fn13668(m,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
x=q
o=ag
h:if x!=b+-32{h=o
goto b
}
Fn13803(m,b+-32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h=o
b:m.G0=c- -64
return h
d:F=l1-56
ai=Fn8039(m,F)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f= *_i32(a,uint32(ai))
ak=Fn8040(m,b+-56,F,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak== -1{goto q
}
d= *_i32(a,uint32(c)+8)
if d!=0{goto r
}
p= *_i64(a,uint32(c)+16)
N=0
aw=int32(*_u8(a,uint32(f)+8))
if aw&4!=0{goto s
}
P= *_i32(a,uint32(f)+16)
az= *_i32(a,uint32(f)+12)
Q= *_i32(a,uint32(P+(az|base.I32_wrap_i64(p))<<2))
if Q== -1{v=N
goto e
}
R=Q
t:n=R+P
aM= *_i64(a,uint32(n)+16)
if aM!=p{goto i
}
aA= *_i32(a,uint32(n)+24)
if aA!=0{goto i
}
w=n
j:e=w
c:if e==0{goto u
}
if l3==2{goto v
}
if l0==0{g=e
goto f
}
if l3==0{g=e
goto f
}
T= *_i32(a,uint32(l1-24))
if T==0{g=e
goto f
}
if l2==0{goto w
}
U=l2
x:aB= *_i32(a,uint32(l1)+16)
V=0
Fn12023(m,T,l1,aB,b+-32,1,U,V,V)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u8(a,uint32(c)+40))
if aD!=0{goto y
}
W=28089048
z:g=W
f:if l3!=0{goto A
}
aG=int32(*_u8(a,uint32(g)+8))
x=g
o=base.B2i32(aG!=1)
goto h
a:return 0
m: *_i32(a,uint32(c)+16)=0
D=b+ -56
goto n
o:q=b+ -32
goto p
q:am= *_i32(a,uint32(l1)+16)
an= *_i32(a,uint32(am)+4)
Fn13877(m,an,l2,3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=0
goto b
r:X= *_i64(a,uint32(d)+8)
if X==0{goto B
}
y=X
C:r= *_i32(a,uint32(f)+16)
ap= *_i32(a,uint32(f)+12)
G= *_i32(a,uint32(r+(ap|base.I32_wrap_i64(y))<<2))
if G== -1{goto D
}
s=G+r
H= *_i32(a,uint32(s)+24)
if H==d{u=s
goto k
}
j=s
k=H
E:aK= *_i64(a,uint32(j)+16)
if aK!=y{goto g
}
if k==0{goto g
}
I= *_i32(a,uint32(k)+16)
aq= *_i32(a,uint32(d)+16)
if I!=aq{goto g
}
ar=Fn37983(m,k+20,d+20,I)
a=m.M
if ar==0{u=j
goto k
}
g:J= *_i32(a,uint32(j)+12)
if J== -1{goto F
}
t=J+r
K= *_i32(a,uint32(t)+24)
if K!=d{j=t
k=K
goto E
}
u=t
k:i=u
l:as=int32(*_u8(a,uint32(c)+24))
if as!=1{e=i
goto c
}
l= *_i32(a,uint32(c)+8)
at=int32(*_u8(a,uint32(l)+4))
if at&64!=0{e=i
goto c
}
au= *_i32(a,uint32(l))
L=au-1
*_i32(a,uint32(l))=L
if L!=0{e=i
goto c
}
Fn11415(m,l)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=i
goto c
B:aI=Fn13772(m,d)
a=m.M
aJ= *_i64(a,uint32(d)+8)
y=aJ
goto C
D:i=0
goto l
F:i=0
goto l
e:w=v
goto j
s:aL=int64(*_u32(a,uint32(f)+20))
if uint64(p)<uint64(aL){goto G
}
H:w=0
goto j
G:ax= *_i32(a,uint32(f)+16)
O=ax+base.I32_wrap_i64(p)<<4
ay=int32(*_u8(a,uint32(O)+8))
if ay!=0{v=O
goto e
}
goto H
I:v=N
goto e
i:S= *_i32(a,uint32(n)+12)
if S!= -1{R=S
goto t
}
goto I
u:h=0
goto b
v:h=1
goto b
w: *_i32(a,uint32(c)+56)=0
U=b+ -16
goto x
y:W=b+ -32
goto z
A:aE=Fn13668(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
x=g
o=aE
goto h
}
func Fn8049(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ae,c,E,af,p,ag,ah,F,ai,i,aj,ak,al,am,an,ao int32
var ap,b,e,q,aq,G,r,H,l,n,I,ar,as,J,s,K int32
var t,j,at,k,au,av,aw,ax,ay,L,N,az,aA,O,aB,P int32
var Q,d,g,aC,R,aD,u,v,aE,S,aF,w,x,aG,T,f int32
var U,aH,aI,y,z,aJ,V,A,B,aK,W,h,X,Y,C,Z int32
var aa,ab,aL,aM,aN,aO,aP,aQ,aR,aS,o,aT,aU,ac,aV,aW int32
var aX int32
var ad,aY,aZ,D,a0,a1 int64
_,_,_,_=aM,aQ,aW,aY
ae=m.G0
c=ae-48
m.G0=c
if l0==0{goto g
}
E= *_i32(a,uint32(l1-12))
if E==0{goto g
}
af= *_i32(a,uint32(l1)+16)
p=0
Fn12023(m,E,l1,af,p,1,l2,p,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=c+48
return
g:ah=int32(*_u8(a,uint32(l1-28)))
if ah!=0{goto l
}
i=l1-56
aj=Fn8040(m,c+24,i,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto m
}
ao=Fn8039(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b= *_i32(a,uint32(ao))
e= *_i32(a,uint32(c)+24)
if e!=0{goto n
}
a1= *_i64(a,uint32(c)+32)
aW=Fn13312(m,b,a1)
a=m.M
aX=m.ExcPending
if aX==0{goto b
}
a:return
l:F=0
Fn13876(m,F,9035621,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:al= *_i32(a,uint32(l1)+16)
am= *_i32(a,uint32(al)+4)
Fn13877(m,am,l2,5)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
n:ad= *_i64(a,uint32(e)+8)
if ad==0{goto o
}
D=ad
p:q= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(b)+12)
G= *_i32(a,uint32(q+(aq|base.I32_wrap_i64(D))<<2))
if G== -1{goto q
}
r=G+q
H= *_i32(a,uint32(r)+24)
if H==e{t=r
goto h
}
l=r
n=H
r:a0= *_i64(a,uint32(l)+16)
if a0!=D{goto e
}
if n==0{goto e
}
I= *_i32(a,uint32(n)+16)
ar= *_i32(a,uint32(e)+16)
if I!=ar{goto e
}
as=Fn37983(m,n+20,e+20,I)
a=m.M
if as==0{t=l
goto h
}
e:J= *_i32(a,uint32(l)+12)
if J== -1{goto s
}
s=J+q
K= *_i32(a,uint32(s)+24)
if K!=e{l=s
n=K
goto r
}
t=s
h:j=t
i:if j==0{goto f
}
at=int32(*_u8(a,uint32(j)+8))
if at==12{goto t
}
aP= *_i32(a,uint32(c)+24)
aQ=Fn13309(m,b,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f:aS=int32(*_u8(a,uint32(c)+40))
if aS!=1{goto b
}
o= *_i32(a,uint32(c)+24)
aT=int32(*_u8(a,uint32(o)+4))
if aT&64!=0{goto b
}
aU= *_i32(a,uint32(o))
ac=aU-1
*_i32(a,uint32(o))=ac
if ac!=0{goto b
}
Fn11415(m,o)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
o:aY=Fn13772(m,e)
a=m.M
aZ= *_i64(a,uint32(e)+8)
D=aZ
goto p
q:j=0
goto i
s:j=0
goto i
t:k= *_i32(a,uint32(j))
au=int32(*_u8(a,uint32(k)+8))
if au==0{goto f
}
av= *_i32(a,uint32(k))
aw= *_i32(a,uint32(k)+4)
ax= *_i32(a,uint32(k)+8)
*_i32(a,uint32(c)+16)=ax
*_i32(a,uint32(k)+8)=0
ay= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=ay|32
*_i32(a,uint32(c)+12)=aw
*_i32(a,uint32(c)+8)=av
L=l1-36
N= *_i32(a,uint32(L))
if N== -1{goto u
}
O=N
v:aB= *(*int32)(unsafe.Add(a,_consts[23]))
P=4
Q=aB+O*12+P
d= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(Q))
aC= *_i32(a,uint32(b)+8)
R=aC&P
if R!=0{goto w
}
if uint32(d)<=uint32(g){goto c
}
aF= *_i32(a,uint32(b)+16)
w=g
x=aF+g<<5+8
x:aG=int32(*_u8(a,uint32(x)))
if aG!=0{f=w
goto j
}
T=w+1
if d!=T{w=T
x=x+32
goto x
}
c:X= *_i32(a,uint32(l1-32))
if X&33554432!=0{goto y
}
aa=l1
ab=X
z:if ab&16777216==0{goto A
}
k:aM=Fn8051(m,i,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
B:Fn13803(m,c+8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto f
u:Fn8050(m,b,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(L))
O=aA
goto v
j:if uint32(d)<=uint32(f){goto c
}
U=d-1
if R!=0{goto C
}
if f==U{h=d
goto d
}
aI= *_i32(a,uint32(b)+16)
A=aI+f<<5+40
B=f+1
D:aK=int32(*_u8(a,uint32(A)))
if aK==0{goto E
}
h=B
d: *_i32(a,uint32(Q))=h
goto c
w:if uint32(d)<=uint32(g){goto c
}
aD= *_i32(a,uint32(b)+16)
u=g
v=aD+g<<4+8
F:aE=int32(*_u8(a,uint32(v)))
if aE!=0{f=u
goto j
}
S=u+1
if d!=S{u=S
v=v+16
goto F
}
goto c
G:y=aH+f<<4+24
z=f+1
H:aJ=int32(*_u8(a,uint32(y)))
if aJ==0{goto I
}
h=z
goto d
C:if f==U{h=d
goto d
}
aH= *_i32(a,uint32(b)+16)
goto G
I:V=z+1
if V!=d{y=y+16
z=V
goto H
}
h=d
goto d
E:W=B+1
if W!=d{A=A+32
B=W
goto D
}
h=d
goto d
y:Y=i
J:C= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(C-32))
if Z&33554432!=0{Y=C-56
goto J
}
aa=C
ab=Z
goto z
A:aL=int32(*_u8(a,uint32(aa-48)))
if aL!=8{goto B
}
goto k
goto k
}
func Fn8122(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,N,b,h,O,P,Q,p,i,z,R,S,q,T,A,r int32
var s,t,U,j,B,C,D,E,c,V,f,W,F,X,Y,d int32
var u,Z,g,e,v,k,G,H,l,I,w,aa,J,ab,x,ac int32
var n,o,ad,ae,K,af,ag,L int32
y=0
N=m.G0
b=N-32
m.G0=b
h= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+24)=y
*_i32(a,uint32(b)+20)=y
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+20
P=Fn11538(m,O,8527539,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto d
}
p=h-4152
i= *_i32(a,uint32(p))
if i==0{goto h
}
S= *_i32(a,uint32(h-4148))
if S!=1{goto b
}
q= *_i32(a,uint32(h-4128))
if q==0{goto b
}
T= *_i32(a,uint32(q))
if T!=23672768{goto b
}
A=0
*_i32(a,uint32(b)+28)=A
r=b+28
s= *_i32(a,uint32(q)+4)
if s==A{goto e
}
t= *_i32(a,uint32(s)+56)
if t==0{goto e
}
if r==0{D=t
goto i
}
U= *_i32(a,uint32(s)+60)
B=U
C=t
j: *_i32(a,uint32(r))=B
D=C
i:E=D
k:c= *_i32(a,uint32(b)+28)
if c==0{goto l
}
f=Fn11462(m,(c+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(f)+16)=c
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
F=f+20
if c!=0{goto m
}
n:X=0
*_u8(a,uint32(c+F))=uint8(X)
Y= *_i32(a,uint32(p))
g=Y
e=f
v=22
f:k= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(g)+16)
H=base.B2i32(k!=0)&base.B2i32(uint32(k)<uint32(G))
if H!=0{goto o
}
l=g+20
p:if H!=0{goto q
}
I=0
r:w=G+I
if v&64!=0{n=w
o=l
goto c
}
aa= *_i32(a,uint32(e))
J=aa-1
*_i32(a,uint32(e))=J
if J!=0{n=w
o=l
goto c
}
Fn11415(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=w
o=l
c:ad= *_i32(a,uint32(b)+24)
ae= *_i32(a,uint32(b)+20)
K=Fn9274(m,o,n,ad,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1))=K
ag= *_i32(a,uint32(K)+4)
if ag&64!=0{goto s
}
L=262
t: *_i32(a,uint32(l1)+8)=L
d:m.G0=b+32
return
a:return
h:z=0
Fn13876(m,z,9022530,z)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
g:ac= *_i32(a,uint32(x)+16)
n=ac
o=x+20
goto c
b:d= *_i32(a,uint32(h-4160))
if d==0{x=i
goto g
}
u= *_i32(a,uint32(d)+4)
if u&64!=0{g=i
e=d
v=u
goto f
}
Z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Z+1
g=i
e=d
v=u
goto f
e:j=0
if r==j{E=j
goto k
}
B=j
C=j
goto j
l:V= *_i32(a,uint32(p))
x=V
goto g
m:base.MemoryCopy(m,F,E,c)
goto n
o:l=g+k+21
goto p
q:I=k^ -1
goto r
s:L=6
goto t
}
func Fn8178(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,c,w,x,y,z,A,B,C,D,E,e,F,G,k,H int32
var I,J,h,K,L,N,l,O,i,P,Q,R,S,T,U,j int32
var n,o,V,p,q,W,X,Y,r,b,Z,aa,f,ab,ac,ad int32
var s,ae,t,af,ag,g,ah,ai,aj,ak,u,al,am,d int32
var an,ao int64
_=P
v=m.G0
c=v-32
m.G0=c
w=int32(*_u8(a,uint32(l1)+24))
if w&8!=0{goto g
}
C= *_i32(a,uint32(l1)+104)
D= *_i32(a,uint32(C)+12)
E= *(*int32)(unsafe.Add(a,_consts[24]))
if D!=E{goto h
}
ak= *_i32(a,uint32(l1)+72)
u=0
al=Fn8176(m,l1,1,base.I64_extend_i32_u(base.B2i32(ak!=u)),u)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
d=al
c:m.G0=c+32
return d
g:x=int32(*_i8(a,uint32(l1)+108))
y=int32(*_i8(a,uint32(l1)+109))
z= *_i32(a,uint32(l1)+112)
A=Fn8187(m,l1,x,y,z,0)
a=m.M
B=m.ExcPending
if B==0{d=A
goto c
}
b:return 0
h:e= *_i32(a,uint32(l1)+72)
if e!=0{goto i
}
j:I=int32(*_u8(a,uint32(l1)+64))
if I!=0{goto k
}
l:h= -1
K= *_i32(a,uint32(l1)+40)
L=Fn11213(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{d=h
goto c
}
l= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l)+16)
i=0
P=Fn13433(m,l,O,l1+104,8928964,14,c+16,i,i,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R=int32(*_u8(a,uint32(c)+24))
switch R{case 0:d=h
goto c
default:case 6:goto m
}
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(T)+4)
j=c+16
n=int32(*_u8(a,uint32(j)+8))
if n==10{goto n
}
p=j
q=n
o:switch q&255-2{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8,9,13,15:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 14:goto B
case 16:goto C
case 17:goto D
default:r=8793884
}
E:b=r
a: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=U
Fn13878(m,9054778,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
Fn13803(m,c+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
d=h
goto c
i:F=int32(*_u8(a,uint32(e)+4))
if F&64!=0{goto d
}
G= *_i32(a,uint32(e))
k=G-1
*_i32(a,uint32(e))=k
if k!=0{goto d
}
Fn11415(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d: *_i32(a,uint32(l1)+72)=0
goto j
k:Fn13803(m,l1+56)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l1)+64)=0
goto l
m:f= *_i32(a,uint32(l1)+72)
if f==0{goto F
}
ao= *_i64(a,uint32(l1)+80)
*_i64(a,uint32(l1)+80)=ao+1
ac=int32(*_u8(a,uint32(f)+4))
if ac&64!=0{goto e
}
ad= *_i32(a,uint32(f))
s=ad-1
*_i32(a,uint32(f))=s
if s!=0{goto e
}
Fn11415(m,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
e:t=0
*_i32(a,uint32(l1)+72)=t
af=int32(*_u8(a,uint32(l1)+64))
if af==t{goto f
}
G:Fn13803(m,l1+56)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l1)+64)=0
f:g= *_i32(a,uint32(c)+16)
ah=int32(*_u8(a,uint32(g)+4))
if ah&64==0{goto H
}
I: *_i32(a,uint32(l1)+72)=g
Fn13803(m,c+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
d=0
goto c
C:r=8787396
goto E
q:b=8879606
goto a
p:b=8905609
goto a
x:base.Wasm_trap_unreachable()
for{}
D:b=8524527
goto a
B:b=9023364
goto a
A:b=9017202
goto a
u:b=8423666
goto a
z:b=8952703
goto a
y:b=8952984
goto a
w:b=8987399
goto a
t:b=8850815
goto a
s:b=8524692
goto a
r:b=8482294
goto a
v:W= *_i32(a,uint32(p))
X= *_i32(a,uint32(W)+16)
Y= *_i32(a,uint32(X)+4)
b=Y+20
goto a
n:o= *_i32(a,uint32(j))
V=int32(*_u8(a,uint32(o)+16))
p=o+8
q=V
goto o
F:ab=int32(*_u8(a,uint32(l1)+64))
if ab==0{goto f
}
an= *_i64(a,uint32(l1)+80)
*_i64(a,uint32(l1)+80)=an+1
goto G
H:ai= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ai+1
goto I
}
func Fn8260(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,D,E,F,o,j,e,g,G,p,k,q,r,s,t int32
var u,b,c,v,w,H,I,h,x,i,y,J,z,K,l,L int32
var n,A,N,B,C,O int32
var P,Q int64
d= *_i32(a,uint32(l0)+16)
f=Fn13540(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+28)
if E!=0{goto d
}
o=d-32
P= *_i64(a,uint32(o))
if P!=0{goto b
}
j=d-16
Q= *_i64(a,uint32(j))
if 0<=Q{goto b
}
e= *_i32(a,uint32(f)+24)
if 0<e{goto e
}
*_i64(a,uint32(j))= -1
*_i32(a,uint32(d-24))=0
c:w= *_i32(a,uint32(f)+20)
if w!=0{goto f
}
g:Fn13316(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:return
a:return
d:Fn11501(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
e: *_i64(a,uint32(j))= -1
g=Fn11476(m,e,16,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d-24))=g
if g==0{goto b
}
*_i64(a,uint32(o))=base.I64_extend_i32_s(e)
p=e&7
if p!=0{goto h
}
u=g
i:if uint32((e-1)&268435455)<7{goto c
}
b=u
j:c=1
*_i32(a,uint32(b+120))=c
*_i32(a,uint32(b+104))=c
*_i32(a,uint32(b+88))=c
*_i32(a,uint32(b+72))=c
*_i32(a,uint32(b+56))=c
*_i32(a,uint32(b+40))=c
*_i32(a,uint32(b+24))=c
*_i32(a,uint32(b+8))=c
v=b+128
if v!=g+e<<4{b=v
goto j
}
goto c
h:k=g
q=p
k:r=1
*_i32(a,uint32(k+8))=r
s=k+16
t=q-r
if t!=0{k=s
q=t
goto k
}
u=s
goto i
f:H= *_i32(a,uint32(f)+8)
I= *_i32(a,uint32(f)+16)
h=I
x=w
i=0
l:y=h+8
J=int32(*_u8(a,uint32(y)))
if J!=0{goto m
}
B=i
n:C=x-1
if C!=0{h=h+(32-H<<2&16)
x=C
i=B
goto l
}
goto g
m:z=4
K= *_i32(a,uint32(h+z))
l= *_i32(a,uint32(h))
L= *_i32(a,uint32(d-24))
n=L+i<<(uint(z)%32)
A= *_i32(a,uint32(y))
*_i32(a,uint32(n)+8)=A
*_i32(a,uint32(n)+4)=K
*_i32(a,uint32(n))=l
if A&65280!=0{goto o
}
p:B=i+1
goto n
o:N= *_i32(a,uint32(l))
*_i32(a,uint32(l))=N+1
goto p
}
func Fn8391(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,t,u,b,v,j,w,k,x,l,y,z,A,B,C int32
var D,n,o,E,e,F,G,f,H,I,g,J,K,p,L,N int32
var d,q,O,P,h,i,Q,r,R int32
var S,T,U int64
s=m.G0
c=s-48
m.G0=c
t= *_i32(a,uint32(l0)+28)
if t!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(b-56))
if v== -1{goto e
}
k=b-88
x=int32(*_u8(a,uint32(k)))
if x!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=c+48
return
d:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto a
}
b:return
e:j=0
Fn13876(m,j,9057933,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
h:z= *_i32(a,uint32(b-92))
A= *_i32(a,uint32(b-96))
B= *_i32(a,uint32(k))
*_i32(a,uint32(c)+8)=B
*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=A
S= *_i64(a,uint32(b-80))
C= *_i32(a,uint32(l))
*_i32(a,uint32(c)+24)=C
*_i64(a,uint32(c)+16)=S
D= *_i32(a,uint32(b-128))
T= *_i64(a,uint32(b-124))
*_i64(a,uint32(c)+36)=T
*_i32(a,uint32(c)+32)=D
n=b-48
o= *_i32(a,uint32(n))
E=int32(*_u8(a,uint32(o)+6))
if E&4==0{g=o
goto c
}
e=Fn11446(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(n))
base.MemoryCopy(m,e,G,int32(156))
f= *_i32(a,uint32(e)+8)
H=int32(*_u8(a,uint32(f)+4))
if H&64!=0{g=e
goto c
}
I= *_i32(a,uint32(f))
*_i32(a,uint32(f))=I+1
g=e
c:J= *_i32(a,uint32(b-36))
K= *_i32(a,uint32(b-40))
p=0
Fn12023(m,g,J,K,l1,3,c,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N=int32(*_u8(a,uint32(l1)+8))
switch N{case 0:goto i
default:goto a
case 10:goto j
}
f:l=b-72
y=int32(*_u8(a,uint32(l)))
if y!=0{goto h
}
goto g
j:d= *_i32(a,uint32(l1))
q= *_i32(a,uint32(d))
if q==1{goto k
}
*_i32(a,uint32(d))=q-1
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+8)
Q= *_i32(a,uint32(h)+12)
r= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=Q
*_i32(a,uint32(l1))=i
if r&65280==0{goto a
}
R= *_i32(a,uint32(i))
*_i32(a,uint32(i))=R+1
goto a
i: *_i32(a,uint32(l1)+8)=2
goto a
k:U= *_i64(a,uint32(d)+8)
O= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=O
*_i64(a,uint32(l1))=U
Fn11458(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto a
goto a
}
func Fn8686(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,L,e,s,t,b,u,g,v,w,h,i,f,x,y int32
var z,c,A,q,N,B,C,O,D,P,Q,E,R,F,S,T int32
var G,U,V,j,H,I,r,J,k,l,p,K,W,n,X int32
o=0
d=Fn11462(m,(l1+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto g
}
*_i32(a,uint32(d)+16)=l1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if l1==0{n=o
goto a
}
s=l0
t=l1
b=o
u=o
g=o
h:v=s
w=t
h=u
i:i=v
f=1-w
j:x=int32(*_u8(a,uint32(i)))
if x==61{goto k
}
c=int32(*_i16(a,uint32(x<<1)+uint32(_consts[25])))
if l2==0{goto l
}
if c== -1{goto e
}
if c== -2{goto b
}
A=0
if h==A{q=A
goto f
}
b:Fn11415(m,d)
a=m.M
W=m.ExcPending
if W==0{return 0
}
g:return 0
a: *_i32(a,uint32(d)+16)=n
X=0
*_u8(a,uint32(n+e))=uint8(X)
return d
c:if p&3==1{goto m
}
K=0
n:if K!=0{goto b
}
if l2==0{n=k
goto a
}
if l==0{n=k
goto a
}
if 2<uint32(l){goto b
}
if(l+p)&3==0{n=k
goto a
}
goto b
o:k=b
l=h
p=g
goto c
k:y=1
z=h+y
if f!=0{v=i+y
w=0-f
h=z
goto i
}
k=b
l=z
p=g
goto c
e:r=1
J=f+r
if J!=r{i=i+r
f=J
goto j
}
goto o
f:switch g&3-1{case 0:goto p
case 1:goto q
case 2:goto r
default:}
N=c<<2
*_u8(a,uint32(b+e))=uint8(N)
j=b
d:H=1
I=g+H
if f!=0{s=i+H
t=0-f
b=j
u=q
g=I
goto h
}
k=j
l=q
p=I
goto c
s:q=h
goto f
l:if 0<=c{goto s
}
goto e
r:G=b+e
U=int32(*_u8(a,uint32(G)))
V=U|c
*_u8(a,uint32(G))=uint8(V)
j=b+1
goto d
q:E=b+1
R=c<<6
*_u8(a,uint32(e+E))=uint8(R)
F=b+e
S=int32(*_u8(a,uint32(F)))
T=S|int32(uint32(c)>>2)
*_u8(a,uint32(F))=uint8(T)
j=E
goto d
p:B=b+1
C=4
O=c<<(uint(C)%32)
*_u8(a,uint32(e+B))=uint8(O)
D=b+e
P=int32(*_u8(a,uint32(D)))
Q=P|int32(uint32(c)>>(uint(C)%32))
*_u8(a,uint32(D))=uint8(Q)
j=B
goto d
m:K=l2
goto n
}
func Fn8741(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,G,b,H,p,I,g,J,q,K,L,h,N,r,s,O int32
var t,f,P,Q,u,v,w,x,y,z,c,A,B,C,R,D int32
var S,T,i,E,d,e,U,F,V,j,k,l,n,W int32
var X int64
o=0
G=m.G0
b=G-16
m.G0=b
H= *_i32(a,uint32(l0)+28)
if H!=2{goto h
}
g=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==4{goto i
}
q=1
K=Fn11526(m,g,b+8,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto b
}
j=0
k=9
l=g
n=q
c:Fn11503(m,k,n,0,j,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:m.G0=b+16
return
h:p=2
Fn11502(m,p,p)
a=m.M
I=m.ExcPending
if I==0{j=0
k=1
l=o
n=o
goto c
}
a:return
b:h=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N!=6{goto j
}
t= *_i32(a,uint32(h))
if t!=0{f=t
goto e
}
v=0
k:w=int32(*_u16(a,uint32(b)+8))
x=8
y=(w<<(uint(x)%32)|int32(uint32(w)>>(uint(x)%32)))&65535
z=v+20
c= -576
l:A=int32(*_u16(a,uint32(c)+uint32(_consts[26])))
B=8
if(A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32)))&65535==y{goto m
}
n:D=c+12
if D!=0{c=D
goto l
}
i=0
o:if i==0{goto p
}
E= *_i32(a,uint32(i))
d=Fn37997(m,E)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
F=e+20
if d!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
V=0
*_u8(a,uint32(d+F))=uint8(V)
goto d
i:X= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=X
goto b
f:j=16
k=9
l=h
n=u
goto c
e:P= *_i32(a,uint32(f)+16)
Q=Fn37997(m,f+20)
a=m.M
if P==Q{v=f
goto k
}
u=2
goto f
j:r=2
s=Fn11520(m,h,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s==0{u=r
goto f
}
f=s
goto e
g: *(*int32)(unsafe.Add(a,_consts[27]))=C
*(*int32)(unsafe.Add(a,_consts[28]))=y
*(*int32)(unsafe.Add(a,_consts[29]))=28119952
S=28119936
T= *_i32(a,uint32(c)+uint32(_consts[30]))
*(*int32)(unsafe.Add(a,_consts[31]))=T
i=S
goto o
m:C= *_i32(a,uint32(c)+uint32(_consts[32]))
if z==0{goto g
}
R=Fn37990(m,C,z)
a=m.M
if R==0{goto g
}
goto n
p: *_i32(a,uint32(l1)+8)=2
goto d
q:base.MemoryCopy(m,F,E,d)
goto r
}
func Fn8751(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,Z,c,aa,A,ab,d,ac,B,C,ad,D,e,ae,af,b int32
var f,ag,E,F,ah,G,g,ai,aj,q,r,s,ak,H,t,I int32
var h,i,J,al,am,K,u,L,v,w,j,an,ao,x,ap,N int32
var aq,ar,as,O,P,Q,R,S,at,au,av,aw,ax,ay,az,y int32
var T,aA,aB,aC,aD,aE,U,aF,V,W,X,k,l,n,o,aG int32
var Y,aH,aI,z,aJ int64
_,_,_,_=aq,aB,aD,aH
p=0
Z=m.G0
c=Z-32
m.G0=c
aa= *_i32(a,uint32(l0)+28)
if aa!=2{goto k
}
d=l0+48
ac=int32(*_u8(a,uint32(l0)+56))
if ac!=6{goto l
}
D= *_i32(a,uint32(d))
if D!=0{e=D
goto e
}
b=0
m:f=l0- -64
ag=int32(*_u8(a,uint32(l0)+72))
if ag!=6{goto n
}
G= *_i32(a,uint32(f))
if G!=0{g=G
goto f
}
q=0
o:r= *(*int32)(unsafe.Add(a,_consts[33]))
if r==0{goto p
}
Y= *_i64(a,uint32(b)+8)
if Y==0{goto q
}
z=Y
r:s= *_i32(a,uint32(r)+16)
ak= *_i32(a,uint32(r)+12)
H= *_i32(a,uint32(s+(ak|base.I32_wrap_i64(z))<<2))
if H== -1{goto s
}
t=H+s
I= *_i32(a,uint32(t)+24)
if I==b{v=t
goto g
}
h=t
i=I
t:aJ= *_i64(a,uint32(h)+16)
if aJ!=z{goto d
}
if i==0{goto d
}
J= *_i32(a,uint32(i)+16)
al= *_i32(a,uint32(b)+16)
if J!=al{goto d
}
am=Fn37983(m,i+20,b+20,J)
a=m.M
if am==0{v=h
goto g
}
d:K= *_i32(a,uint32(h)+12)
if K== -1{goto u
}
u=K+s
L= *_i32(a,uint32(u)+24)
if L!=b{h=u
i=L
goto t
}
v=u
g:w=v
h:if w==0{goto v
}
j=q+20
an=Fn10881(m,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto w
}
x=b+20
ap=Fn37778(m,x,j)
a=m.M
if ap==0{goto x
}
ax=Fn8840(m,x,j,1024,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto y
}
az=m.G0
y=az-16
m.G0=y
T=Fn14097(m,x,y+12,28254700,28254704,1)
a=m.M
if T== -1{goto z
}
aA= *(*int32)(unsafe.Add(a,_consts[34]))
aB=Fn37760(m,T,aA)
a=m.M
A:m.G0=y+16
i:aC= *(*int32)(unsafe.Add(a,_consts[33]))
aD=Fn13309(m,aC,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
V=3
B: *_i32(a,uint32(l1)+8)=V
b:m.G0=c+32
return
c:Fn11503(m,o,n,0,l,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
k:A=2
Fn11502(m,A,A)
a=m.M
ab=m.ExcPending
if ab==0{k=p
l=p
n=p
o=1
goto c
}
a:return
j:k=W
l=16
n=X
o=9
goto c
e:ae= *_i32(a,uint32(e)+16)
af=Fn37997(m,e+20)
a=m.M
if ae==af{b=e
goto m
}
k=d
l=16
n=1
o=9
goto c
l:B=1
C=Fn11520(m,d,B)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if C!=0{e=C
goto e
}
W=d
X=B
goto j
f:ai= *_i32(a,uint32(g)+16)
aj=Fn37997(m,g+20)
a=m.M
if ai==aj{q=g
goto o
}
k=f
l=16
n=2
o=9
goto c
n:E=2
F=Fn11520(m,f,E)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if F==0{W=f
X=E
goto j
}
g=F
goto f
p: *_i32(a,uint32(l1)+8)=2
goto b
q:aH=Fn13772(m,b)
a=m.M
aI= *_i64(a,uint32(b)+8)
z=aI
goto r
s:w=0
goto h
u:w=0
goto h
v: *_i32(a,uint32(l1)+8)=2
goto b
w: *_i32(a,uint32(l1)+8)=2
goto b
y: *_i32(a,uint32(c)+20)=q
*_i32(a,uint32(c)+16)=b
U=2
Fn10898(m,0,U,9596355,c+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
V=U
goto B
x:N=Fn13998(m,63)
a=m.M
aq=Fn13998(m,N)
a=m.M
ar=Fn14107(m,j,(N^-1)&438)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!= -1{goto i
}
O= *(*int32)(unsafe.Add(a,_consts[35]))
P= *(*int32)(unsafe.Add(a,_consts[36]))
if P==0{goto C
}
R=P
D:if uint32(O)<=76{goto E
}
S=0
F:at=int32(*_u16(a,uint32(S<<1)+uint32(_consts[37])))
au= *_i32(a,uint32(R)+20)
av=Fn37851(m,at+26781896,au)
a=m.M
*_i32(a,uint32(c))=av
Fn10898(m,0,2,8635152,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto i
C:Q=28255024
*(*int32)(unsafe.Add(a,_consts[36]))=Q
R=Q
goto D
E:S=O
goto F
z: *(*int32)(unsafe.Add(a,_consts[35]))=44
goto A
}
func Fn9173(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,P,Q,R,b,v,S,l,T,U,w,x,V,y,e,z int32
var A,B,W,X,Y,n,C,Z,f,g,h,i,aa,ab,D,c int32
var ac,o,ad,E,p,F,j,k,G,ae,af,H,q,I,r,d int32
var ag,J,ah,s,ai,K,aj,ak,L,al,am int32
var an,N,ao,ap,t,aq,O int64
_,_=ac,ao
u=0
P=m.G0
Q=m.G4
if P-Q<65536{goto l
}
R=m.G0
b=R-16
m.G0=b
*_i64(a,uint32(b))=0
v= *_i32(a,uint32(l0)+28)
if v&-2!=2{goto m
}
l=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==6{goto n
}
w=1
x=Fn11520(m,l,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x!=0{y=x
goto f
}
f=4
g=l
h=w
i=9
d:Fn11503(m,i,h,0,f,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b+16
return
l:base.Wasm_trap_unreachable()
for{}
g:if n!=0{s=23613164
goto h
}
c= *_i32(a,uint32(b)+12)
if c!=0{goto o
}
O= *_i64(a,uint32(b))
if 4<=uint64(O){goto c
}
ah= *_i32(a,uint32(base.I32_wrap_i64(O)<<2)+uint32(_consts[38]))
s=ah
h:ai= *_i32(a,uint32(s)+4)
K=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,y,D)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if K==0{goto p
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=K
goto b
q:ab= *_i32(a,uint32(C))
D=ab
goto g
m:Fn11502(m,2,3)
a=m.M
S=m.ExcPending
if S==0{f=0
g=u
h=u
i=1
goto d
}
a:return
f:e=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z!=6{goto r
}
Y= *_i32(a,uint32(e))
*_i32(a,uint32(b)+12)=Y
s:n=0
i:if v==2{D=0
goto g
}
C=l0+80
Z=int32(*_u8(a,uint32(l0)+88))
if Z==7{goto q
}
f=6
g=C
h=3
i=9
goto d
n:U= *_i32(a,uint32(l))
y=U
goto f
r:switch z-1{case 0:goto t
default:case 3:goto u
}
B=2
W=Fn11533(m,e,b+12,b,B)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto s
}
f=29
g=e
h=B
i=9
goto d
t: *_i32(a,uint32(b)+12)=0
n=1
goto i
u:A=0
*_i32(a,uint32(b)+12)=A
an= *_i64(a,uint32(e))
*_i64(a,uint32(b))=an
n=A
goto i
c:Fn11511(m,2,8776501,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
o:ac=28010648
N= *_i64(a,uint32(c)+8)
if N==0{goto v
}
t=N
w:o= *(*int32)(unsafe.Add(a,_consts[39]))
ad= *(*int32)(unsafe.Add(a,_consts[40]))
E= *_i32(a,uint32(o+(ad|base.I32_wrap_i64(t))<<2))
if E== -1{goto x
}
p=E+o
F= *_i32(a,uint32(p)+24)
if F==c{r=p
goto j
}
j=p
k=F
y:aq= *_i64(a,uint32(j)+16)
if aq!=t{goto e
}
if k==0{goto e
}
G= *_i32(a,uint32(k)+16)
ae= *_i32(a,uint32(c)+16)
if G!=ae{goto e
}
af=Fn37983(m,k+20,c+20,G)
a=m.M
if af==0{r=j
goto j
}
e:H= *_i32(a,uint32(j)+12)
if H== -1{goto z
}
q=H+o
I= *_i32(a,uint32(q)+24)
if I!=c{j=q
k=I
goto y
}
r=q
j:d=r
k:if d==0{goto c
}
ag=int32(*_u8(a,uint32(d)+8))
if ag!=13{goto c
}
J= *_i32(a,uint32(d))
if J!=0{s=J
goto h
}
goto c
v:ao=Fn13772(m,c)
a=m.M
ap= *_i64(a,uint32(c)+8)
t=ap
goto w
x:d=0
goto k
z:d=0
goto k
p:ak= *(*int32)(unsafe.Add(a,_consts[17]))
if ak!=0{goto b
}
L=0
Fn13876(m,L,8711481,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
goto b
}
func Fn9331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,F,b,d,G,u,H,I,v,w,J,K,g,k,l,e int32
var L,x,N,O,y,z,P,Q,h,n,o,f,R,A,S,T int32
var B,U,V,p,q,r,W,i,j,C,D,E,X,s,t,Y int32
var Z int32
c=0
F=m.G0
b=F-48
m.G0=b
d= *_i32(a,uint32(l1))
G=int32(*_u8(a,uint32(l1)+8))
switch G-6{case 0:g=l1
k=d
l=c
goto b
case 1:goto g
default:}
*_i32(a,uint32(b)+32)=d
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+40)=u
H= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+36)=H
if u&65280!=0{goto h
}
i:v=b+32
w=Fn11532(m,v,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w!=0{g=v
k=w
l=c
goto b
}
Fn11508(m,1,26,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
C=b+32
D=l2
E=l3
j:Fn13803(m,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
s=D
t=E
k:if b+16==s{goto l
}
m:if t==b{goto n
}
e:m.G0=b+48
return
b:e= *_i32(a,uint32(l2))
L=int32(*_u8(a,uint32(l2)+8))
switch L-6{case 0:h=l2
n=e
o=c
goto c
case 1:goto o
default:}
*_i32(a,uint32(b)+16)=e
x= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=x
N= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=N
if x&65280!=0{goto p
}
q:y=b+16
z=Fn11532(m,y,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if z!=0{h=y
n=z
o=c
goto c
}
Fn11508(m,2,26,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i=b+16
j=l3
f:if g!=b+32{s=i
t=j
goto k
}
C=g
D=i
E=j
goto j
g:g=l1
k=0
l=d
goto b
h:I= *_i32(a,uint32(d))
*_i32(a,uint32(d))=I+1
goto i
a:return
c:f= *_i32(a,uint32(l3))
R=int32(*_u8(a,uint32(l3)+8))
switch R-6{case 0:p=l3
q=f
r=c
goto d
case 1:goto r
default:}
*_i32(a,uint32(b))=f
A= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+8)=A
S= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+4)=S
if A&65280!=0{goto s
}
t:B=Fn11532(m,b,3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if B!=0{p=b
q=B
r=0
goto d
}
Fn11508(m,3,26,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=h
j=b
goto f
o:h=l2
n=0
o=e
goto c
p:O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto q
d:Fn9330(m,l0,l,k,o,n,r,q,0,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=h
j=p
goto f
r:p=l3
q=0
r=f
goto d
s:T= *_i32(a,uint32(f))
*_i32(a,uint32(f))=T+1
goto t
l:Fn13803(m,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto m
n:Fn13803(m,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
goto e
}
func Fn9390(m*base.Module,l0 int32){a:=m.M
var g,b,w,x,l,y,h,n,i,c,z,A,o,B,p,d int32
var C,D,q,E,r,j,e,F,G,s,H,t,k,f,I,J int32
var u,K,v int32
if l0!=0{goto g
}
g=984
h:b= *_i32(a,uint32(g)+uint32(_consts[41]))
if b!=0{goto i
}
j:if l0!=0{goto k
}
h=952
l:if l0!=0{goto m
}
n=28001436
n: *_i32(a,uint32(n))=0
if l0!=0{goto o
}
i=976
p:c= *_i32(a,uint32(i)+uint32(_consts[41]))
if c!=0{goto q
}
r:if l0!=0{goto s
}
p=28001428
t: *_i32(a,uint32(p))=0
d= *_i32(a,uint32(h)+uint32(_consts[41]))
if d!=0{goto u
}
v:if l0!=0{goto w
}
r=28001404
x: *_i32(a,uint32(r))=0
if l0!=0{goto y
}
j=960
z:e= *_i32(a,uint32(j)+uint32(_consts[41]))
if e!=0{goto A
}
B:if l0!=0{goto C
}
t=28001412
D: *_i32(a,uint32(t))=0
if l0!=0{goto E
}
k=1024
F:f= *_i32(a,uint32(k)+uint32(_consts[41]))
if f!=0{goto G
}
H:if l0!=0{goto I
}
v=28001476
J: *_i32(a,uint32(v))=0
return
g:g=832
goto h
i:w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto b
}
x= *_i32(a,uint32(b))
l=x-1
*_i32(a,uint32(b))=l
if l!=0{goto b
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b: *_i32(a,uint32(g)+uint32(_consts[41]))=0
goto j
a:return
k:h=800
goto l
m:n=28001284
goto n
o:i=824
goto p
q:z=int32(*_u8(a,uint32(c)+4))
if z&64!=0{goto c
}
A= *_i32(a,uint32(c))
o=A-1
*_i32(a,uint32(c))=o
if o!=0{goto c
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c: *_i32(a,uint32(i)+uint32(_consts[41]))=0
goto r
s:p=28001276
goto t
u:C=int32(*_u8(a,uint32(d)+4))
if C&64!=0{goto d
}
D= *_i32(a,uint32(d))
q=D-1
*_i32(a,uint32(d))=q
if q!=0{goto d
}
Fn11415(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d: *_i32(a,uint32(h)+uint32(_consts[41]))=0
goto v
w:r=28001252
goto x
y:j=808
goto z
A:F=int32(*_u8(a,uint32(e)+4))
if F&64!=0{goto e
}
G= *_i32(a,uint32(e))
s=G-1
*_i32(a,uint32(e))=s
if s!=0{goto e
}
Fn11415(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e: *_i32(a,uint32(j)+uint32(_consts[41]))=0
goto B
C:t=28001260
goto D
E:k=872
goto F
G:I=int32(*_u8(a,uint32(f)+4))
if I&64!=0{goto f
}
J= *_i32(a,uint32(f))
u=J-1
*_i32(a,uint32(f))=u
if u!=0{goto f
}
Fn11415(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f: *_i32(a,uint32(k)+uint32(_consts[41]))=0
goto H
I:v=28001324
goto J
}
func Fn9422(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,o,F,p,q,G,H,e,I,J,K,L,r,s int32
var t,u,f,g,N,O,v,w,P,h,i,j,k,Q,l,c int32
var R,S,T,U,V,n,x,W,d,X,Y,Z,aa,ab,ac,ad int32
var y,ae,af,z,ag,A,ah,ai,aj,ak,B,al,am,C,an,ao int32
var ap,aq int64
_=ac
D=m.G0
b=D-16
m.G0=b
E= *_i32(a,uint32(l0)+28)
if E!=2{goto e
}
q=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==9{goto f
}
g:r=1
s= *(*int32)(unsafe.Add(a,_consts[17]))
if s!=0{goto h
}
t=9
i:if s!=0{goto j
}
u=14
k:h=r
i=t
j=q
k=u
b:Fn11503(m,i,h,0,k,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l:m.G0=b+16
return
c:c= *_i32(a,uint32(l)+16)
R=int32(*_u8(a,uint32(g)+80))
if R&1!=0{goto m
}
U=Fn11462(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n=U
n:if c!=0{goto o
}
p:x=1
W=int32(*_u16(a,uint32(g)+80))
d=Fn11121(m,g,n,c,x,W&x)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[42]))
Z=Fn13502(m,d,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+8)=265
*_i32(a,uint32(b))=Z
ab= *(*int32)(unsafe.Add(a,_consts[43]))
ac=Fn11547(m,l1,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
y= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(y)+16)
Fn11631(m,ae,y,8511186,6,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
z= *_i32(a,uint32(b))
ag= *_i32(a,uint32(z))
*_i32(a,uint32(z))=ag-1
A= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(A)+16)
ai= *_i32(a,uint32(d)+12)
aj= *_i32(a,uint32(d)+16)
Fn11638(m,ah,A,9147760,4,ai,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B= *_i32(a,uint32(l1))
al= *_i32(a,uint32(B)+16)
ap=int64(*_u32(a,uint32(d)+16))
Fn11635(m,al,B,8762956,7,ap)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
C= *_i32(a,uint32(l1))
an= *_i32(a,uint32(C)+16)
aq=int64(*_u32(a,uint32(d)+16))
Fn11635(m,an,C,8826530,10,aq)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto l
e:o=2
Fn11502(m,o,o)
a=m.M
F=m.ExcPending
if F==0{p=0
h=p
i=1
j=0
k=p
goto b
}
a:return
d:f=l0- -64
g= *_i32(a,uint32(e)+20)
N=int32(*_u8(a,uint32(l0)+72))
if N==6{goto q
}
v=2
w=Fn11520(m,f,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if w!=0{l=w
goto c
}
h=v
i=9
j=f
k=4
goto b
f:H= *(*int32)(unsafe.Add(a,_consts[44]))
e= *_i32(a,uint32(q))
I= *_i32(a,uint32(e)+16)
if H==I{goto d
}
J= *(*int32)(unsafe.Add(a,_consts[45]))
K= *_i32(a,uint32(e)+16)
if J==K{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto g
h:t=r
goto i
j:u=0
goto k
q:O= *_i32(a,uint32(f))
l=O
goto c
m:S=Fn11413(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=S
goto n
o:base.MemoryCopy(m,n,l+20,c)
goto p
}
func Fn9455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,i,v,l,w,j,x,n,K,f,L,N,d,c,O,P int32
var g,Q,R,b,S,e,y,z,A,o,T,h,B,p,C,q int32
var U,r,V,W,D,X,s,E,F,t,Y,u,Z,aa,ab,ac int32
var G,ad int32
var ae,af,ag,k,H,I int64
_=V
J=m.G0
i=J-32
m.G0=i
v= *_i32(a,uint32(l1))
l= *_i32(a,uint32(v)+16)
w= *(*int32)(unsafe.Add(a,_consts[46]))
if l==w{goto e
}
g= *_i32(a,uint32(l)+4)
Q=int32(*_u8(a,uint32(g)+4))
if Q&64!=0{b=g
goto b
}
R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+1
b=g
b:S=0
*_u8(a,uint32(i)+31)=uint8(S)
e= *_i32(a,uint32(b)+16)
y=22
k=base.I64_extend_i32_u(e)
z=i+31
f:A=1
o=z-A
H=10
I=base.I64_div_u_s(k,H)
T=base.I32_wrap_i64(k-I*H)|48
*_u8(a,uint32(o))=uint8(T)
h=y+A
if 9<uint64(k){y=h
k=I
z=o
goto f
}
B=h-22
p= *_i32(a,uint32(l0))
if p==0{goto g
}
C= *_i32(a,uint32(p)+16)
q=e+C+h-16
U= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(U){s=p
E=q
F=C
goto h
}
r=q
i:V=Fn13743(m,l0,r,0)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
D= *_i32(a,uint32(l0))
X= *_i32(a,uint32(D)+16)
s=D
E=r
F=X
h: *_i32(a,uint32(s)+16)=E
t=s+F
Y=14927
*_u16(a,uint32(t)+20)=uint16(Y)
if B!=0{goto j
}
k:u=h+t
Z=8762
*_u16(a,uint32(u))=uint16(Z)
if e!=0{goto l
}
m:aa=14882
*_u16(a,uint32(u+e+2))=uint16(aa)
ab=int32(*_u8(a,uint32(b)+4))
if ab&64!=0{goto d
}
ac= *_i32(a,uint32(b))
G=ac-1
*_i32(a,uint32(b))=G
if G!=0{goto d
}
Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
d:m.G0=i+32
return base.B2i32(l==w)
e:j=0
x= *_i32(a,uint32(v)+24)
if x==j{d=j
goto a
}
n=Fn13251(m,x,8940735,27)
a=m.M
if n==0{d=j
goto a
}
K=int32(*_u8(a,uint32(n)+8))
if K!=6{d=j
goto a
}
f= *_i32(a,uint32(n))
L=int32(*_u8(a,uint32(f)+4))
if L&64!=0{d=f
goto a
}
N= *_i32(a,uint32(f))
*_i32(a,uint32(f))=N+1
d=f
a:if d!=0{b=d
goto b
}
c=Fn11439(m)
a=m.M
O=m.ExcPending
if O==0{*_i32(a,uint32(c)+16)=22
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
P=0
*_u8(a,uint32(c)+42)=uint8(P)
ae= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(c)+20)=ae
af= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(c)+28)=af
ag= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(c)+34)=ag
b=c
goto b
}
c:return 0
g:r=h+e-16
goto i
j:base.MemoryCopy(m,t+22,o,B)
goto k
l:base.MemoryCopy(m,u+2,b+20,e)
goto m
}
func Fn9476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,r,j,ar,as,s,w,at,t,au,av,aw,ax,ay,az,aA int32
var aB,aC,be,c,aD,aE,aF,bf,aG,aH,aI,aJ,aK,aL,aM,aN int32
var d,x,y,z,A,B,C,D,E,aO,F,e,f,b,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,n,bg int32
var bh,X,aP,Y,aQ,o,Z,u,aa,p,ab,aR,ac,k,ad,v int32
var ae,aS,af,l,ag,q,ah,bi,bj,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,ai,h int32
var i,g,aj,ak,al,am,an,ao,ap int32
aq= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(l0)+40)
j=aq+r
*_i32(a,uint32(l0)+32)=j
ar= *_i32(a,uint32(l0)+36)
if uint32(j)<uint32(aq){as=ar+1
*_i32(a,uint32(l0)+36)=as
s=as
}else{s=ar
}
w=l0+44
at=56
if uint32(r)<uint32(at){t=at
}else{t=120
}
au=t-r
if au!=0{base.MemoryCopy(m,w+r,int32(23622128),au)
}else{}
av=w+t
aw=5
ax=65280
ay=11
az=16711680
*_i32(a,uint32(av)+4)=int32(uint32(j)>>21)&255|(int32(uint32(j)>>(uint(aw)%32))&ax|(j<<(uint(ay)%32)&az|j<<27))
aA=s<<3
aB=24
*_i32(a,uint32(av))=int32(uint32(s)>>(uint(aw)%32))&ax|(s<<(uint(ay)%32)&az|(aA|int32(uint32(j)>>29))<<(uint(aB)%32))|int32(uint32(aA)>>(uint(aB)%32))
aC=t+8
be=m.G0
c=be-256
m.G0=c
aD= *_i32(a,uint32(l0)+32)
aE=aD+aC
*_i32(a,uint32(l0)+32)=aE
aF=int32(uint32(aC)>>2)
if uint32(aE)<uint32(aD){bf= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bf+1
}else{}
aG= *_i32(a,uint32(l0)+28)
aH= *_i32(a,uint32(l0)+24)
aI= *_i32(a,uint32(l0)+20)
aJ= *_i32(a,uint32(l0)+16)
aK= *_i32(a,uint32(l0)+12)
aL= *_i32(a,uint32(l0)+8)
aM= *_i32(a,uint32(l0)+4)
aN= *_i32(a,uint32(l0))
if aF!=0{d=w
x=aG
y=aH
z=aI
A=aJ
B=aK
C=aL
D=aM
E=aN
aO=aF
for{F= *_i32(a,uint32(d))
e=16
f= -16711936
b=8
*_i32(a,uint32(c))=int32(uint32((F^base.I32_rotr(F,e))&f)>>(uint(b)%32))^base.I32_rotr(F,b)
G= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+4)=int32(uint32((G^base.I32_rotr(G,e))&f)>>(uint(b)%32))^base.I32_rotr(G,b)
H= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+8)=int32(uint32((H^base.I32_rotr(H,e))&f)>>(uint(b)%32))^base.I32_rotr(H,b)
I= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+12)=int32(uint32((I^base.I32_rotr(I,e))&f)>>(uint(b)%32))^base.I32_rotr(I,b)
J= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+16)=int32(uint32((J^base.I32_rotr(J,e))&f)>>(uint(b)%32))^base.I32_rotr(J,b)
K= *_i32(a,uint32(d)+20)
*_i32(a,uint32(c)+20)=int32(uint32((K^base.I32_rotr(K,e))&f)>>(uint(b)%32))^base.I32_rotr(K,b)
L= *_i32(a,uint32(d)+24)
*_i32(a,uint32(c)+24)=int32(uint32((L^base.I32_rotr(L,e))&f)>>(uint(b)%32))^base.I32_rotr(L,b)
N= *_i32(a,uint32(d)+28)
*_i32(a,uint32(c)+28)=int32(uint32((N^base.I32_rotr(N,e))&f)>>(uint(b)%32))^base.I32_rotr(N,b)
O= *_i32(a,uint32(d)+32)
*_i32(a,uint32(c)+32)=int32(uint32((O^base.I32_rotr(O,e))&f)>>(uint(b)%32))^base.I32_rotr(O,b)
P= *_i32(a,uint32(d)+36)
*_i32(a,uint32(c)+36)=int32(uint32((P^base.I32_rotr(P,e))&f)>>(uint(b)%32))^base.I32_rotr(P,b)
Q= *_i32(a,uint32(d)+40)
*_i32(a,uint32(c)+40)=int32(uint32((Q^base.I32_rotr(Q,e))&f)>>(uint(b)%32))^base.I32_rotr(Q,b)
R= *_i32(a,uint32(d)+44)
*_i32(a,uint32(c)+44)=int32(uint32((R^base.I32_rotr(R,e))&f)>>(uint(b)%32))^base.I32_rotr(R,b)
S= *_i32(a,uint32(d)+48)
*_i32(a,uint32(c)+48)=int32(uint32((S^base.I32_rotr(S,e))&f)>>(uint(b)%32))^base.I32_rotr(S,b)
T= *_i32(a,uint32(d)+52)
*_i32(a,uint32(c)+52)=int32(uint32((T^base.I32_rotr(T,e))&f)>>(uint(b)%32))^base.I32_rotr(T,b)
U= *_i32(a,uint32(d)+56)
*_i32(a,uint32(c)+56)=int32(uint32((U^base.I32_rotr(U,e))&f)>>(uint(b)%32))^base.I32_rotr(U,b)
V= *_i32(a,uint32(d)+60)
*_i32(a,uint32(c)+60)=int32(uint32((V^base.I32_rotr(V,e))&f)>>(uint(b)%32))^base.I32_rotr(V,b)
W=0
for{n=c+W
bg= *_i32(a,uint32(n))
bh= *_i32(a,uint32(n+36))
X= *_i32(a,uint32(n+56))
aP=4
Y= *_i32(a,uint32(n+aP))
*_i32(a,uint32(n- -64))=bg+(bh+(base.I32_rotl(X,int32(15))^base.I32_rotl(X,int32(13))^int32(uint32(X)>>10)))+(base.I32_rotl(Y,int32(25))^base.I32_rotl(Y,int32(14))^int32(uint32(Y)>>3))
aQ=W+aP
if aQ!=192{W=aQ
continue
}
break
break
}
Z=D
aa=z
ab=C
ac=B
ad=A
ae=0
af=x
ag=E
ah=y
o=Z
u=aa
p=ab
aR=ac
k=ad
v=ae
aS=af
l=ag
q=ah
for{bi= *_i32(a,uint32(c+v))
bj= *_i32(a,uint32(v)+uint32(_consts[50]))
aT=bi+(bj+(aS+(q^(q^u)&k)+(base.I32_rotl(k,int32(26))^base.I32_rotl(k,int32(21))^base.I32_rotl(k,int32(7)))))
aU=aT+(base.I32_rotl(l,int32(30))^base.I32_rotl(l,int32(19))^base.I32_rotl(l,int32(10))+(l&(o^p)^o&p))
aV=aT+aR
aW=v+4
if aW!=256{Z=l
aa=k
ab=o
ac=p
ad=aV
ae=aW
af=q
ag=aU
ah=u
o=Z
u=aa
p=ab
aR=ac
k=ad
v=ae
aS=af
l=ag
q=ah
continue
}
break
break
}
aX=x+q
aY=y+u
aZ=k+z
a0=aV+A
a1=p+B
a2=o+C
a3=l+D
a4=E+aU
a5=aO-16
if a5!=0{d=d- -64
x=aX
y=aY
z=aZ
A=a0
B=a1
C=a2
D=a3
E=a4
aO=a5
continue
}
break
break
}
a6=aX
a7=aY
a8=aZ
a9=a0
ba=a1
bb=a2
bc=a3
bd=a4
}else{a6=aG
a7=aH
a8=aI
a9=aJ
ba=aK
bb=aL
bc=aM
bd=aN
}
*_i32(a,uint32(l0)+28)=a6
*_i32(a,uint32(l0)+24)=a7
*_i32(a,uint32(l0)+20)=a8
*_i32(a,uint32(l0)+16)=a9
*_i32(a,uint32(l0)+12)=ba
*_i32(a,uint32(l0)+8)=bb
*_i32(a,uint32(l0)+4)=bc
*_i32(a,uint32(l0))=bd
m.G0=c+256
ai= *_i32(a,uint32(l0))
h=16
i= -16711936
g=8
*_i32(a,uint32(l1))=int32(uint32((ai^base.I32_rotr(ai,h))&i)>>(uint(g)%32))^base.I32_rotr(ai,g)
aj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=int32(uint32((aj^base.I32_rotr(aj,h))&i)>>(uint(g)%32))^base.I32_rotr(aj,g)
ak= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=int32(uint32((ak^base.I32_rotr(ak,h))&i)>>(uint(g)%32))^base.I32_rotr(ak,g)
al= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=int32(uint32((al^base.I32_rotr(al,h))&i)>>(uint(g)%32))^base.I32_rotr(al,g)
am= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=int32(uint32((am^base.I32_rotr(am,h))&i)>>(uint(g)%32))^base.I32_rotr(am,g)
an= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=int32(uint32((an^base.I32_rotr(an,h))&i)>>(uint(g)%32))^base.I32_rotr(an,g)
ao= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=int32(uint32((ao^base.I32_rotr(ao,h))&i)>>(uint(g)%32))^base.I32_rotr(ao,g)
ap= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=int32(uint32((ap^base.I32_rotr(ap,h))&i)>>(uint(g)%32))^base.I32_rotr(ap,g)
return l1
}
func Fn9589(m*base.Module,l0 int32){a:=m.M
var b,i,x,j,y,c,k,z,l,A,d,n,B,o,C,e int32
var p,D,q,E,f,r,F,s,G,g,t,H,u,I,h,v int32
var J,w,K,L,N int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
i= *_i32(a,uint32(b)+4)
if i&64!=0{goto b
}
x= *_i32(a,uint32(b))
j=x-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
if i&128!=0{goto i
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:c= *_i32(a,uint32(l0)+4)
if c==0{goto c
}
k= *_i32(a,uint32(c)+4)
if k&64!=0{goto c
}
z= *_i32(a,uint32(c))
l=z-1
*_i32(a,uint32(c))=l
if l!=0{goto c
}
if k&128!=0{goto j
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:d= *_i32(a,uint32(l0)+8)
if d==0{goto d
}
n= *_i32(a,uint32(d)+4)
if n&64!=0{goto d
}
B= *_i32(a,uint32(d))
o=B-1
*_i32(a,uint32(d))=o
if o!=0{goto d
}
if n&128!=0{goto k
}
Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:e= *_i32(a,uint32(l0)+12)
if e==0{goto e
}
p= *_i32(a,uint32(e)+4)
if p&64!=0{goto e
}
D= *_i32(a,uint32(e))
q=D-1
*_i32(a,uint32(e))=q
if q!=0{goto e
}
if p&128!=0{goto l
}
Fn11415(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e:f= *_i32(a,uint32(l0)+24)
if f==0{goto f
}
r= *_i32(a,uint32(f)+4)
if r&64!=0{goto f
}
F= *_i32(a,uint32(f))
s=F-1
*_i32(a,uint32(f))=s
if s!=0{goto f
}
if r&128!=0{goto m
}
Fn11415(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f:g= *_i32(a,uint32(l0)+28)
if g==0{goto g
}
t= *_i32(a,uint32(g)+4)
if t&64!=0{goto g
}
H= *_i32(a,uint32(g))
u=H-1
*_i32(a,uint32(g))=u
if u!=0{goto g
}
if t&128!=0{goto n
}
Fn11415(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g:h= *_i32(a,uint32(l0)+32)
if h==0{goto h
}
v= *_i32(a,uint32(h)+4)
if v&64!=0{goto h
}
J= *_i32(a,uint32(h))
w=J-1
*_i32(a,uint32(h))=w
if w!=0{goto h
}
if v&128!=0{goto o
}
Fn11415(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h:Fn11415(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
i:Fn38023(m,b)
a=m.M
goto b
a:return
j:Fn38023(m,c)
a=m.M
goto c
k:Fn38023(m,d)
a=m.M
goto d
l:Fn38023(m,e)
a=m.M
goto e
m:Fn38023(m,f)
a=m.M
goto f
n:Fn38023(m,g)
a=m.M
goto g
o:Fn38023(m,h)
a=m.M
Fn11415(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
}
func Fn10140(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,b,f,h,af,ag,s,ah,k,t,u,l,n,v,w,ai int32
var x,y,z,A,B,C,D,c,d,E,F,aj,G,H,ak,I int32
var J,al,K,L,am,N,O,o,an,ao,ap,aq,ar,as,at,i int32
var P,au,av,aw,ax,ay,p,Q,R,S,j,az,e,T,U,q int32
var aA,aB,aC,V,W,aD,X,aE,aF,aG,aH,g,aI,aJ,aK,aL int32
var aM,Y,Z,aN,r,aO,aP,aQ,aR,aS,aT,aa,aU,aV,ab,aW int32
var ac,aX,aY,ad,aZ int32
var a0,a1,a2,a3,a4 int64
_,_=as,aQ
ae=m.G0
b=ae-48
m.G0=b
f= *_i32(a,uint32(l0)+28)
h=Fn11465(m,f,16,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+28)
if ag!=0{goto f
}
g:Fn11415(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn11495(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h:m.G0=b+48
return
a:return
i:ap= *(*int32)(unsafe.Add(a,_consts[51]))
aq= *_i32(a,uint32(ap)+32)
ar=int32(*_u8(a,uint32(aq)+26))
if ar&16==0{goto j
}
k:if 0<f{goto l
}
m:Fn11415(m,h)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto h
f:s= *(*int32)(unsafe.Add(a,_consts[51]))
ah= *_i32(a,uint32(s)+28)
if uint32(ah)<uint32(f){o= -1
goto c
}
k=0
if f==k{o=k
goto c
}
t=s+48
u=f&3
if u==0{goto n
}
l=h
n=t
v=u
o:a0= *_i64(a,uint32(n))
w=8
ai= *_i32(a,uint32(n+w))
*_i32(a,uint32(l+w))=ai
*_i64(a,uint32(l))=a0
x=16
y=n+x
z=l+x
A=v-1
if A!=0{l=z
n=y
v=A
goto o
}
B=z
C=y
D=f& -4
p:if uint32(f)<4{o=k
goto c
}
c=B
d=C
E=D
q:a1= *_i64(a,uint32(d))
F=8
aj= *_i32(a,uint32(d+F))
*_i32(a,uint32(c+F))=aj
*_i64(a,uint32(c))=a1
G=16
a2= *_i64(a,uint32(d+G))
H=24
ak= *_i32(a,uint32(d+H))
*_i32(a,uint32(c+H))=ak
*_i64(a,uint32(c+G))=a2
I=32
a3= *_i64(a,uint32(d+I))
J=40
al= *_i32(a,uint32(d+J))
*_i32(a,uint32(c+J))=al
*_i64(a,uint32(c+I))=a3
K=48
a4= *_i64(a,uint32(d+K))
L=56
am= *_i32(a,uint32(d+L))
*_i32(a,uint32(c+L))=am
*_i64(a,uint32(c+K))=a4
N= -64
O=E-4
if O!=0{c=c-N
d=d-N
E=O
goto q
}
o=k
c:if o!= -1{goto i
}
goto g
n:B=h
C=t
D=f
goto p
j:as=Fn12041(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto k
l:i=h
P=f
r:au=int32(*_u8(a,uint32(i+8)))
if au!=6{goto b
}
av= *(*int32)(unsafe.Add(a,_consts[51]))
aw= *_i32(a,uint32(av)+32)
ax= *_i32(a,uint32(aw)+36)
*(*int32)(unsafe.Add(a,_consts[52]))=ax
ay= *(*int32)(unsafe.Add(a,_consts[51]))
p= *_i32(a,uint32(ay)+32)
*(*int32)(unsafe.Add(a,_consts[53]))=p
if p!=0{goto s
}
Q=0
t: *(*int32)(unsafe.Add(a,_consts[54]))=Q
R= *_i32(a,uint32(i))
S=20
j= *_i32(a,uint32(R)+16)
az=0
e=Fn38022(m,S)
a=m.M
*_u8(a,uint32(e)+16)=uint8(az)
T=1
*_i32(a,uint32(e)+12)=T
U=j+T
*_i32(a,uint32(e)+4)=U
*_i32(a,uint32(e))=j
q=Fn38022(m,U)
a=m.M
*_i32(a,uint32(e)+8)=q
if j!=0{goto u
}
v:aA=0
*_u8(a,uint32(j+q))=uint8(aA)
Fn9966(m,b+32,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(e)+12)
V=aC-1
*_i32(a,uint32(e)+12)=V
if V==0{goto w
}
x:aD=int32(*_u8(a,uint32(b)+41))
if aD!=0{goto y
}
z:aF= *_i32(a,uint32(i))
*_i32(a,uint32(b)+16)=aF+20
Fn37954(m,9612762,b+16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=int32(*_u8(a,uint32(b)+40))
if aH!=0{goto A
}
Fn37955(m,9748156)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
B:aT=int32(*_u8(a,uint32(b)+41))
if aT==0{goto b
}
aa= *_i32(a,uint32(b)+32)
aU= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aU+1
aV=int32(*_u8(a,uint32(b)+41))
if aV==0{goto b
}
ab= *_i32(a,uint32(b)+32)
aW= *_i32(a,uint32(ab))
ac=aW-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto b
}
aX= *_i32(a,uint32(b)+32)
Fn13802(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
b:ad=P-1
if ad!=0{i=i+16
P=ad
goto r
}
goto m
s:Q=p+16
goto t
u:base.MemoryCopy(m,q,R+S,j)
goto v
w:W= *_i32(a,uint32(e)+8)
if W!=0{goto C
}
D:Fn38023(m,e)
a=m.M
goto x
C:Fn38023(m,W)
a=m.M
goto D
y:X= *_i32(a,uint32(b)+32)
aE= *_i32(a,uint32(X))
*_i32(a,uint32(X))=aE-1
goto z
A:g=Fn9978(m,b+32,1,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(g)+8)
aK= *_i32(a,uint32(g))
*_i32(a,uint32(b)+4)=aK
*_i32(a,uint32(b))=aJ
Fn37954(m,9530775,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(g)+12)
Y=aM-1
*_i32(a,uint32(g)+12)=Y
if Y==0{goto E
}
F:aN= *(*int32)(unsafe.Add(a,_consts[55]))
if aN==10{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[56]))
aO= *(*int32)(unsafe.Add(a,_consts[57]))
if r==aO{goto d
}
*(*int32)(unsafe.Add(a,_consts[56]))=r+1
aP=10
*_u8(a,uint32(r))=uint8(aP)
e:goto B
E:Z= *_i32(a,uint32(g)+8)
if Z!=0{goto G
}
H:Fn38023(m,g)
a=m.M
goto F
G:Fn38023(m,Z)
a=m.M
goto H
d:aQ=Fn37941(m,27963360,10)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto e
goto e
}
func Fn10410(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,O,b,P,Q,R,l,n,S,T,o,d,p,f,U,V int32
var W,c,q,r,s,X,g,t,Y,u,v,w,x,y,z,A int32
var B,h,C,D,E,F,G,i,H,Z,I,aa,ab,j,k,ac int32
var J,ad,ae int32
var K,L,N,af,ag int64
e=0
K=0
O=m.G0
b=O-400
m.G0=b
*_i64(a,uint32(b)+384)=K
*_i32(a,uint32(b)+380)=e
*_i32(a,uint32(b)+376)=e
*_i64(a,uint32(b)+16)=K
base.MemoryFill(m,b+40,e,int32(336))
*(*int32)(unsafe.Add(a,_consts[58]))=e
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+396
*_i32(a,uint32(b)+4)=b+384
*_i32(a,uint32(b)+8)=b+380
*_i32(a,uint32(b)+12)=b+376
Q=Fn11538(m,P,9437667,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
l= *_i32(a,uint32(b)+376)
if l!=0{goto c
}
o=8012
d: *_i32(a,uint32(b)+368)=o
d=b+40
Fn14372(m,d)
a=m.M
p= *_i32(a,uint32(b)+396)
f=p+20
U= *_i32(a,uint32(p)+16)
*_i32(a,uint32(d)+60)=f
*_i32(a,uint32(d)+52)=f
*_i32(a,uint32(d)+44)=10120
*_i32(a,uint32(d)+56)=f+U
*_i32(a,uint32(d)+48)=d
L= *_i64(a,uint32(b)+384)
if L<0{goto e
}
Fn10419(m,b+40,L,b+16,b+24)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f:c=b+40
q= *_i32(a,uint32(c)+88)
if q!=0{goto g
}
h: *_i32(a,uint32(c)+96)=0
*_i64(a,uint32(c)+88)=0
r= *_i32(a,uint32(c)+68)
if r!=0{goto i
}
j: *_i32(a,uint32(c)+76)=0
*_i64(a,uint32(c)+68)=0
s= *_i32(a,uint32(c)+144)
X= *_i32(a,uint32(c)+148)
if s!=X{goto k
}
l:u=b+176
v= *_i32(a,uint32(c)+136)
if v!=0{goto m
}
n:N=0
*_i64(a,uint32(u)+8)=N
*_i64(a,uint32(u))=N
w= *_i32(a,uint32(c)+160)
if w!=0{goto o
}
p: *_i32(a,uint32(c)+168)=0
*_i64(a,uint32(c)+160)=0
x= *_i32(a,uint32(c)+180)
if x!=0{goto q
}
r: *_i32(a,uint32(c)+188)=0
*_i64(a,uint32(c)+180)=0
y= *_i32(a,uint32(c)+192)
if y!=0{goto s
}
t: *_i32(a,uint32(c)+200)=0
*_i64(a,uint32(c)+192)=0
z= *_i32(a,uint32(c)+208)
if z!=0{goto u
}
v: *_i32(a,uint32(c)+216)=0
*_i64(a,uint32(c)+208)=0
A= *_i32(a,uint32(c)+220)
B= *_i32(a,uint32(c)+228)
if A!=B{goto w
}
i=A
x:if i!=0{goto y
}
z:base.MemoryFill(m,c,int32(0),int32(248))
H= *_i32(a,uint32(b)+380)
if H!=0{goto A
}
B:aa=int32(*_u8(a,uint32(b)+32))
switch aa{case 0:goto C
default:case 10:goto D
}
ab= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+8)=ab
ag= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l1))=ag
b:m.G0=b+400
return
a:return
E: *_i32(a,uint32(l1)+8)=2
goto b
c:n= *_i32(a,uint32(l))
*_i32(a,uint32(b)+372)=n
S=Fn10411(m,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto E
}
o=8013
goto d
e:Fn10416(m,b+40,b+16,b+24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto f
g:Fn38023(m,q)
a=m.M
goto h
i:Fn38023(m,r)
a=m.M
goto j
k:g=s
F: *_i32(a,uint32(c)+144)=g+40
Fn14374(m,g)
a=m.M
t= *_i32(a,uint32(c)+144)
Y= *_i32(a,uint32(c)+148)
if t!=Y{g=t
goto F
}
goto l
m:Fn38023(m,v)
a=m.M
goto n
o:Fn38023(m,w)
a=m.M
goto p
q:Fn38023(m,x)
a=m.M
goto r
s:Fn38023(m,y)
a=m.M
goto t
u:Fn38023(m,z)
a=m.M
goto v
w:h=B
G:C=h-8
*_i32(a,uint32(c)+228)=C
D= *_i32(a,uint32(h-4))
E= *_i32(a,uint32(C))
if E!=0{goto H
}
I:if D!=0{goto J
}
K:F= *_i32(a,uint32(c)+220)
G= *_i32(a,uint32(c)+228)
if F!=G{h=G
goto G
}
i=F
goto x
H:Fn38023(m,E)
a=m.M
goto I
J:Fn38023(m,D)
a=m.M
goto K
y:Fn38023(m,i)
a=m.M
goto z
A:Fn13803(m,H)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
I= *_i32(a,uint32(b)+380)
*_i32(a,uint32(I)+8)=4
af= *_i64(a,uint32(b)+16)
*_i64(a,uint32(I))=af
goto B
D:j= *_i32(a,uint32(b)+24)
k= *_i32(a,uint32(j)+8)
ac= *_i32(a,uint32(j)+12)
J= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=J
*_i32(a,uint32(l1)+4)=ac
*_i32(a,uint32(l1))=k
if J&65280!=0{goto L
}
M:Fn13803(m,b+24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
C: *_i32(a,uint32(l1)+8)=2
goto b
L:ad= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ad+1
goto M
}
func Fn10490(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,c,C,D,E,F,j,b,G,H,r,I,s,f,k,g int32
var l,J,n,o,K,L,N,h,O,p,d,P,Q,t,u,R int32
var v,e,w,q,i,x int32
var y,z,A int64
B=m.G0
c=B-32
m.G0=c
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+16
*_i32(a,uint32(c))=c+24
D=Fn11538(m,C,8796888,c)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D== -1{goto c
}
F= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(F-32))
if j!=0{goto g
}
h:Fn13880(m,8521288,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c:m.G0=c+32
return
b:return
i:H=int32(*_u8(a,uint32(j)+14))
if H==1{goto j
}
s= *_i32(a,uint32(c)+16)
f= *_i32(a,uint32(c)+24)
if f==4{goto k
}
g= *_i32(a,uint32(b)+24)
if s!=0{goto l
}
l=g&(f^ -1)
m:if l!=g{goto n
}
o:i=0
d:if i!=0{goto p
}
x=3
q: *_i32(a,uint32(l1)+8)=x
goto c
g:b= *_i32(a,uint32(j))
if b!=0{goto i
}
goto h
j:r=0
Fn13876(m,r,9049254,r)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto c
k:k=b+8
if k!=0{goto r
}
s:i= -1
goto d
r: *_i32(a,uint32(k)+4)=0
*_i32(a,uint32(k))=18
goto s
l:l=g|f
goto m
n:J=int32(*_u8(a,uint32(b)+20))
if J&2!=0{goto t
}
if s==0{goto a
}
if f&2==0{goto a
}
if g&2!=0{goto a
}
o=0
K=int32(*_u8(a,uint32(b)+40))
if K==o{goto u
}
v:h=1
f:y= *_i64(a,uint32(b)+48)
if y!=0{goto w
}
w=h
x:if w==0{goto a
}
q=b+8
if q!=0{goto y
}
z:i= -1
goto d
t:n=b+8
if n!=0{goto A
}
B:i= -1
goto d
A: *_i32(a,uint32(n)+4)=0
*_i32(a,uint32(n))=25
goto B
a: *_i32(a,uint32(b)+24)=l
goto o
u:L=int32(*_u8(a,uint32(b)+24))
if L&8==0{h=o
goto f
}
N=int32(*_u8(a,uint32(b)+20))
if N&4!=0{h=o
goto f
}
goto v
w:O= *_i32(a,uint32(b)+64)
p=h
d=O+12
z=y
C:P=int32(*_u8(a,uint32(d)))
Q= *_i32(a,uint32(d-4))
if Q!=0{goto D
}
t=1
if P&t!=0{e=t
goto e
}
u= *_i32(a,uint32(d-8))
if u==0{e=p
goto e
}
R= *_i32(a,uint32(u))
if R!=0{goto E
}
v=p
F:e=v
e:A=z-1
if A!=0{p=e
d=d+16
z=A
goto C
}
w=e
goto x
D:e=1
goto e
E:v=1
goto F
y: *_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q))=15
goto z
p:x=2
goto q
}
func Fn10742(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,d,f,k,l,x,y,z,c,A,n,e,B,g int32
var C,b,D,E,h,F,G,o,i,H,p,I,J,K,q,L int32
var N,r,O,s,P,Q,R,S,T,U,V,t,W,X,Y,Z int32
var j,aa int32
var ab,ac int64
_=U
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
m.G0=w-32
if l0==0{goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto b
}
f= *_i32(a,uint32(d))
if f==0{goto b
}
k= *_i32(a,uint32(d)+32)
if k==0{goto b
}
l= *_i32(a,uint32(d)+28)
if l==0{goto b
}
x= *_i32(a,uint32(l)+20)
if x==0{goto b
}
y= *_i32(a,uint32(f)+864)
z= *_i32(a,uint32(y)+188)
c=m.T0[z].(func(*base.Module,int32)int32)(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c!=0{goto g
}
t= *_i32(a,uint32(f)+136)
W= *(*int32)(unsafe.Add(a,_consts[59]))
X= *_i32(a,uint32(t)+556)
Y= *_i32(a,uint32(X)+4)
m.T0[Y].(func(*base.Module,int32,int32,int32,int32))(m,t,2008,9431854,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:j=0
c:aa=m.G0
m.G0=aa+32
return j
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g: *_i32(a,uint32(c)+4)=1
n= *_i32(a,uint32(d)+32)
e= *_i32(a,uint32(c)+32)
B= *(*int32)(unsafe.Add(a,_consts[60]))
g=B<<2- -64
C= *_i32(a,uint32(e)+8)
b=m.T0[C].(func(*base.Module,int32,int32)int32)(m,e,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g!=0{goto h
}
i: *_i32(a,uint32(b)+60)=d
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+44)=e
E= *(*int32)(unsafe.Add(a,_consts[61]))
h=m.T0[E].(func(*base.Module)int32)(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+16)=G
ab= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+8)=ab
ac= *_i64(a,uint32(h))
*_i64(a,uint32(b))=ac
if d!=0{goto j
}
*_i32(a,uint32(b)+4)=8348
i=n<<2
H= *_i32(a,uint32(e)+8)
p=m.T0[H].(func(*base.Module,int32,int32)int32)(m,e,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+40)=p
if i!=0{goto k
}
d: *_i32(a,uint32(c)+28)=b
if b==0{goto e
}
J=1
*_u8(a,uint32(b)+56)=uint8(J)
K= *_i32(a,uint32(d)+28)
q= *_i32(a,uint32(K)+20)
L= *_i32(a,uint32(q)+4)
N= *_i32(a,uint32(L)+24)
r=m.T0[N].(func(*base.Module,int32,int32)int32)(m,c,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+20)=r
if r==0{goto e
}
j=c
goto c
h:base.MemoryFill(m,b,int32(0),g)
goto i
j:o=0
*_i32(a,uint32(b)+40)=o
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+4)=8347
goto d
k:base.MemoryFill(m,p,int32(0),i)
goto d
e:s= *_i32(a,uint32(f)+136)
P= *(*int32)(unsafe.Add(a,_consts[59]))
Q= *_i32(a,uint32(s)+556)
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32,int32,int32,int32))(m,s,2008,9431854,P)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(c)+108)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,c,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
j=0
goto c
}
func Fn11261(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,g,d,o,h,p,i,c,q,r,s,t,u,v,w int32
var x,j,y,z,A,B,C,D,E,F,G,e,H,I,J,k int32
var K,f int32
var L,l int64
n=m.G0
b=n-80
m.G0=b
g= *_i32(a,uint32(l0)+4)
d=Fn11462(m,(l2+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=l2
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if l2!=0{goto e
}
f:p=0
*_u8(a,uint32(l2+h))=uint8(p)
i= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=i|128
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=d
c=Fn11438(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
r=0
*_u8(a,uint32(c)+32)=uint8(r)
L= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(c)+20)=L
s= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(c)+28)=s
t= *_i32(a,uint32(g)+8)
u=Fn12025(m,t,c,b- -64,1,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(c)+4))
if w&64!=0{goto c
}
x= *_i32(a,uint32(c))
j=x-1
*_i32(a,uint32(c))=j
if j!=0{goto c
}
Fn11415(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:Fn13803(m,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if u== -1{goto g
}
d:E= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=E&-129|i&128
F=int32(*_u8(a,uint32(b)+72))
switch F{case 0,2:f= -1
goto b
default:}
Fn13640(m,b- -64)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l= *_i64(a,uint32(b)+64)
e=base.I32_wrap_i64(l)
if e<=0{f=e
goto b
}
if uint32(e)<=uint32(l2){f=e
goto b
}
H= *_i32(a,uint32(g))
I= *_i32(a,uint32(H)+12)
J= *_i32(a,uint32(I)+4)
*_i64(a,uint32(b+24))=base.I64_extend_i32_u(l2)
*_i64(a,uint32(b+16))=l&2147483647
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(e-l2)
*_i32(a,uint32(b))=J+20
k=0
Fn11193(m,l0,k,2,k,77,9512844,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=l2
b:m.G0=b+80
return f
a:return 0
e:base.MemoryCopy(m,h,l1,l2)
goto f
g:A= *_i32(a,uint32(g))
B= *_i32(a,uint32(A)+12)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+32)=C+20
Fn11193(m,l0,0,2,1,39,9602447,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
goto d
}
func Fn11279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,i,q,r,d,e,s,j,t,f,g,u,k,v,c int32
var w,x,y,z,A,B,C,D,E,l,F,G,H,I,J,K int32
var L,n,h,N,o int32
p=m.G0
b=p-80
m.G0=b
i= *_i32(a,uint32(l0)+4)
Fn11274(m,i,l4,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+24))
if r==0{goto d
}
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto e
}
f:t=0
*_u8(a,uint32(d+j))=uint8(t)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
f=Fn37997(m,l2)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
k=g+20
if f!=0{goto g
}
h:v=0
*_u8(a,uint32(k+f))=uint8(v)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=g
c=Fn11437(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
x=0
*_u8(a,uint32(c)+26)=uint8(x)
y= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(c)+20)=y
z=int32(*(*uint16)(unsafe.Add(a,_consts[65])))
*_u16(a,uint32(c)+24)=uint16(z)
A= *_i32(a,uint32(b)+16)
B=Fn12025(m,A,c,b- -64,2,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(c)+4))
if D&64!=0{goto b
}
E= *_i32(a,uint32(c))
l=E-1
*_i32(a,uint32(c))=l
if l!=0{goto b
}
Fn11415(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:Fn13803(m,b+48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13803(m,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13803(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if B== -1{goto i
}
n=int32(*_u8(a,uint32(b)+72))
if n&254!=2{h=0
goto c
}
h=base.B2i32(n==3)
c:Fn13803(m,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=h
j:m.G0=b+80
return o
a:return 0
d:o=0
goto j
e:base.MemoryCopy(m,j,l1,d)
goto f
g:base.MemoryCopy(m,k,l2,f)
goto h
i:J= *_i32(a,uint32(i)+12)
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(b))=K+20
Fn11192(m,l0,l4,8,2,1,39,9602524,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=0
goto c
}
func Fn11403(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,f,l,c,D,E,F,g,G,h,n,H,o,I,J,K int32
var L,d,i,p,q,e,r,s,N,O,P,Q,j,t,u,R int32
var S,v,w,T,x,b,U,V,y,W,z,X,k,Y,A,Z int32
var B int32
C= *_i32(a,uint32(l0)+40)
f=C+l1<<5
l= *_i32(a,uint32(f)+20)
if l==0{goto a
}
c=l
d:D= *_i32(a,uint32(c)+4)
if D<0{goto e
}
K= *_i32(a,uint32(c)+72)
L= *_i32(a,uint32(K))
d=1
i=L
b:p= *_i32(a,uint32(c)+80)
q=0
if d!=1{goto f
}
t=q
g:u=t<<2
R= *_i32(a,uint32(p+u))
if R!=l1{goto c
}
S= *_i32(a,uint32(c)+72)
*_i32(a,uint32(S+u))=0
c:if i!=0{c=i
goto d
}
a:v=0
*_i32(a,uint32(f)+20)=v
w= *_i32(a,uint32(f)+12)
if v<=w{goto h
}
i: *_i32(a,uint32(f)+12)= -1
return
e:E= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(c)+64)
g= *_i32(a,uint32(E+F*56)+20)
if g==0{goto a
}
G= *_i32(a,uint32(c)+80)
h=0
n=g
j:H= *_i32(a,uint32(h+G))
if H==l1{goto k
}
o=n-1
if o!=0{h=h+4
n=o
goto j
}
d=g
i=0
goto b
k:I= *_i32(a,uint32(c)+72)
J= *_i32(a,uint32(I+h))
d=g
i=J
goto b
f:e=0
r=q
l:s=e+p
N= *_i32(a,uint32(s))
if l1==N{goto m
}
n:P= *_i32(a,uint32(s+4))
if l1==P{goto o
}
p:j=r+2
if d&-2!=j{e=e+8
r=j
goto l
}
if d&1==0{goto c
}
t=j
goto g
m:O= *_i32(a,uint32(c)+72)
*_i32(a,uint32(O+e))=0
goto n
o:Q= *_i32(a,uint32(c)+72)
*_i32(a,uint32(Q+e+4))=0
goto p
h:T= *_i32(a,uint32(l0)+36)
x=w
q:b=T+x*36
U= *_i32(a,uint32(b))
if l1!=U{goto r
}
z= -1
*_i32(a,uint32(b))=z
X= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=z
k=X
s:Y= *_i32(a,uint32(b)+4)
if l1==Y{goto t
}
u:Z= *_i32(a,uint32(b)+8)
if l1==Z{goto v
}
w:if 0<=k{x=k
goto q
}
goto i
r:V= *_i32(a,uint32(b)+4)
if V==l1{goto x
}
y=32
y:W= *_i32(a,uint32(b+y))
k=W
goto s
x:y=28
goto y
t:A= -1
*_i32(a,uint32(b)+28)=A
*_i32(a,uint32(b)+4)=A
goto u
v:B= -1
*_i32(a,uint32(b)+32)=B
*_i32(a,uint32(b)+8)=B
goto w
}
func Fn11425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,h,b,e,f int32
c=l1+4095
d=Fn11455(m,l0,int32(uint32(c)>>12))
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if d!=0{h= *_i32(a,uint32(l0)+8)
b=h+c&4190208
*_i32(a,uint32(l0)+8)=b
e= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(e){f=e
}else{f=b
}
*_i32(a,uint32(l0)+12)=f
}else{}
return d
}
func Fn11585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,H,I,J,K,h,L,N,O,P,r,i,s,j,d,t int32
var u,Q,k,v,w,x,l,y,n,z,A,R,o,S,T,B int32
var U,V,W,C,X,Y,Z,aa,e,ab,b,f,ac,D,E,ad int32
var c,ae,F,G,af,ag,ah,g,ai,aj int32
var p int64
if l2==0{goto d
}
r=0
*_i32(a,uint32(l0))=r
i=r
b:s=0
*_i32(a,uint32(l0)+16)=s
*_i32(a,uint32(l0)+12)=i
p= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=p
j=base.I32_wrap_i64(int64(uint64(p)>>32))
if j&8388608==s{g=j
goto c
}
*_i32(a,uint32(l0)+8)=j& -8388609
d=base.I32_wrap_i64(p)
t=124
u=Fn37989(m,d,t)
a=m.M
Q=int32(*_u8(a,uint32(u)))
if Q==t{goto e
}
k=0
f:if k!=0{goto g
}
h:S=Fn37997(m,d)
a=m.M
T= *(*int32)(unsafe.Add(a,_consts[66]))
B=m.T0[T].(func(*base.Module,int32,int32,int32)int32)(m,d,S,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn13886(m,B)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+4)=B
W= *_i32(a,uint32(l0)+8)
C=W|16777216
*_i32(a,uint32(l0)+8)=C
g=C
c:if g&2097152!=0{goto i
}
j:return
d:q= *_i32(a,uint32(l1))
H=Fn37997(m,q)
a=m.M
I= *(*int32)(unsafe.Add(a,_consts[66]))
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,q,H,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0))=J
h= *_i32(a,uint32(l1)+12)
if h==0{i=0
goto b
}
L=Fn37997(m,h)
a=m.M
N= *(*int32)(unsafe.Add(a,_consts[66]))
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,h,L,l3)
a=m.M
P=m.ExcPending
if P==0{i=O
goto b
}
a:return
k:if l3!=0{goto l
}
Z=Fn11462(m,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=Z
m: *_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e))=n
ab= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ab&-29622273|4456448
b=d
f=e+8
n:ac= *(*int32)(unsafe.Add(a,_consts[66]))
D=124
E=Fn37989(m,b,D)
a=m.M
ad=int32(*_u8(a,uint32(E)))
if ad==D{goto o
}
c=0
p:if c!=0{goto q
}
ae=Fn37997(m,b)
a=m.M
F=ae
r:G=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,b,F,l3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn13886(m,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(f))=16777216
*_i32(a,uint32(f-4))=G
if c!=0{b=c+1
f=f+8
goto n
}
ah= *_i32(a,uint32(l0)+8)
g=ah
goto c
e:k=u
goto f
g:v=1
w=k
x=12
s:l=x+8
y=1
n=v+y
z=124
A=Fn37989(m,w+y,z)
a=m.M
R=int32(*_u8(a,uint32(A)))
if R==z{goto t
}
o=0
u:if o!=0{v=n
w=o
x=l
goto s
}
if n!=1{goto k
}
goto h
t:o=A
goto u
l:X=Fn11413(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=X
goto m
o:c=E
goto p
q:F=c-b
goto r
i: *_i32(a,uint32(l0)+8)=g|16777344
ai= *(*int32)(unsafe.Add(a,_consts[67]))
aj= *_i32(a,uint32(ai)+256)
*_i32(a,uint32(l0)+4)=aj
goto j
}
func Fn11748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,b,F,o,G,H,p,q,I,J,d,r,K,L,c,s int32
var i,j,t,k,u,v,l,N,e,O,w,P,Q,n,x,R int32
var S,f,T,g,y,h,U,z,A,B,V,W,X,Y,Z,aa int32
var ab,ac,C,D int32
_=ab
E=m.G0
b=E-16
m.G0=b
F=int32(*_u8(a,uint32(l1)+19))
if F&2==0{goto d
}
o= *_i32(a,uint32(l1)+216)
if o==0{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[16]))
H= *_i32(a,uint32(G+o))
p=H
i:q= *_i32(a,uint32(l1)+124)
if q==0{goto e
}
I= *_i32(a,uint32(l1)+120)
J= *_i32(a,uint32(p))
d=I
r=q<<5
j:K=int32(*_u8(a,uint32(d+8)))
if K==0{goto a
}
L= *_i32(a,uint32(d+24))
c= *_i32(a,uint32(d))
s= *_i32(a,uint32(c)+4)
if s&2!=0{goto k
}
e=s
l:if e&4!=0{goto m
}
if e&512!=0{goto a
}
n:w=e&16
if l2==0{goto f
}
if w==0{goto f
}
P= *_i32(a,uint32(l1)+36)
Q= *_i32(a,uint32(c))
n=P+Q<<4
x=int32(*_u8(a,uint32(n)+8))
if x!=12{g=n
y=x
goto o
}
R= *_i32(a,uint32(n))
f=R
p:if f==0{goto a
}
T=int32(*_u8(a,uint32(f)+8))
g=f
y=T
o:if y&255==0{goto q
}
h= *_i32(a,uint32(g))
U= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=U
*_i32(a,uint32(b))=h
if z&65280==0{goto b
}
A= *_i32(a,uint32(h)+4)
if A&15!=8{goto r
}
B=0
s:if B==0{goto t
}
Fn13807(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
b:X=int32(*_u8(a,uint32(b)+8))
if X==11{goto u
}
g:aa= *_i32(a,uint32(l3))
ab=Fn13285(m,aa,L,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
a:C=32
D=r-C
if D!=0{d=d+C
r=D
goto j
}
e:m.G0=b+16
return
d:p=l1+32
goto i
k:i= *_i32(a,uint32(c)+20)
if i!=0{goto v
}
w:if l0==0{goto x
}
k=l0
y:u=base.B2i32(i==k)
if u==0{goto z
}
A:l=u
h:if l==0{goto a
}
N= *_i32(a,uint32(c)+4)
e=N
goto l
v:j=i
B:if l0==j{goto C
}
t= *_i32(a,uint32(j)+8)
if t!=0{j=t
goto B
}
goto w
C:l=1
goto h
x:l=0
goto h
z:v= *_i32(a,uint32(k)+8)
if v!=0{k=v
goto y
}
goto A
m:if e&512!=0{goto a
}
O= *_i32(a,uint32(c)+20)
if O==l0{goto n
}
goto a
f:if l2!=0{goto a
}
if w!=0{goto a
}
S= *_i32(a,uint32(c))
f=J+(S-32)&-16
goto p
q: *_i32(a,uint32(b)+8)=1
goto b
r:B=A&128
goto s
t:V= *_i32(a,uint32(h))
*_i32(a,uint32(h))=V+1
goto b
c:return
u:Y=Fn12019(m,b,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y!=0{goto e
}
goto g
goto g
}
func Fn11833(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,c,j,e,z,A,n,B,C,D,E,o,F,p,G int32
var g,q,d,r,H,h,I,s,J,t,K,b,L,N,u,O int32
var P,i,Q,v,R,w,S,f,x,T,y,U int32
k= *_i32(a,uint32(l1))
if k==0{goto g
}
l=l1+4
c=0
j=l
h:e= *_i32(a,uint32(j))
if c==0{goto i
}
n=20
B= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(e)+16)
D=Fn13786(m,c+n,B,9582293,1,e+n,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o= *_i32(a,uint32(c)+4)
if o&64!=0{goto d
}
F= *_i32(a,uint32(c))
p=F-1
*_i32(a,uint32(c))=p
if p!=0{goto d
}
if o&128!=0{goto j
}
Fn11415(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:g=D
e:q=j+8
if uint32(q)<uint32(l+k<<3){c=g
j=q
goto h
}
d=g
k:if l2==0{goto l
}
r=1
H= *_i32(a,uint32(d)+16)
h=Fn13786(m,9560759,r,d+20,H,9560404,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
s= *_i32(a,uint32(d)+4)
if s&64!=0{b=h
goto c
}
J= *_i32(a,uint32(d))
t=J-1
*_i32(a,uint32(d))=t
if t!=0{b=h
goto c
}
if s&128!=0{goto m
}
Fn11415(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=h
c:if l0==0{goto n
}
u=20
O= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(b)+16)
i=Fn13786(m,l0+u,O,8390833,1,b+u,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v= *_i32(a,uint32(l0)+4)
if v&64!=0{f=i
goto b
}
R= *_i32(a,uint32(l0))
w=R-1
*_i32(a,uint32(l0))=w
if w!=0{f=i
goto b
}
if v&128!=0{goto o
}
Fn11415(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=i
b:x= *_i32(a,uint32(b)+4)
if x&64!=0{goto f
}
T= *_i32(a,uint32(b))
y=T-1
*_i32(a,uint32(b))=y
if y!=0{goto f
}
if x&128!=0{goto p
}
Fn11415(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f:return f
g:d=0
goto k
i:z=int32(*_u8(a,uint32(e)+4))
if z&64!=0{g=e
goto e
}
A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
g=e
goto e
a:return 0
j:Fn38023(m,c)
a=m.M
goto d
l:b=d
goto c
m:Fn38023(m,d)
a=m.M
b=h
goto c
n:L=int32(*_u8(a,uint32(b)+4))
if L&64!=0{f=b
goto b
}
N= *_i32(a,uint32(b))
*_i32(a,uint32(b))=N+1
f=b
goto b
o:Fn38023(m,l0)
a=m.M
f=i
goto b
p:Fn38023(m,b)
a=m.M
return f
}
func Fn12321(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,C,k,D,e,E,F,f,G,H,g,I,l,J int32
var n,K,L,N,O,b,o,P,Q,c,R,S,T,p,U,V int32
var q,r,s,W,h,t,X,d,Y,u,Z,aa,i,ab,v,ac int32
var w,ad,ae,af,j,ag,x,ah,y,ai,aj,ak,al int32
var am int64
z=m.G0
A=m.G4
if z-A<65536{goto i
}
B=m.G0
m.G0=B-32
*_i32(a,uint32(l0))=l1
C= *_i32(a,uint32(l1)+32)
k= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l1)+8)
e=l0+D
E=int32(*_u8(a,uint32(e)+8))
if E==6{goto j
}
f=Fn13649(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if f!=0{b=f
o=f
goto d
}
H= *_i32(a,uint32(l1)+32)
g=l0+H
I=int32(*_u8(a,uint32(g)+9))
if I==0{goto e
}
l= *_i32(a,uint32(g))
J= *_i32(a,uint32(l))
n=J-1
*_i32(a,uint32(l))=n
if n!=0{goto e
}
K= *_i32(a,uint32(g))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:N=int32(*_u8(a,uint32(l1)+27))
if N&6==0{goto b
}
O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=0
b:af= *_i32(a,uint32(l1)+8)
j=l0+af
ag=int32(*_u8(a,uint32(j)+9))
if ag==0{goto f
}
x= *_i32(a,uint32(j))
ah= *_i32(a,uint32(x))
y=ah-1
*_i32(a,uint32(x))=y
if y!=0{goto f
}
ai= *_i32(a,uint32(j))
Fn13802(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f:ak= *_i32(a,uint32(l0))
al=m.G0
m.G0=al+32
return ak+56
i:base.Wasm_trap_unreachable()
for{}
d:P= *_i32(a,uint32(k)+20)
Q= *_i32(a,uint32(P)+24)
c=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,o,l0+C,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{goto c
}
S=int32(*_u8(a,uint32(b)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(b))
p=T-1
*_i32(a,uint32(b))=p
if p!=0{goto c
}
Fn11415(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:V=int32(*_u8(a,uint32(l1)+27))
if V==0{goto g
}
if c==0{goto g
}
q= *_i32(a,uint32(c)+8)
if q&65280==0{d=c
goto h
}
if q&255==10{goto k
}
h=c
l:t= *_i32(a,uint32(h))
X= *_i32(a,uint32(t))
*_i32(a,uint32(t))=X+1
d=h
h:am= *_i64(a,uint32(d))
Y= *_i32(a,uint32(l1)+12)
u=l0+Y
Z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(u)+8)=Z
*_i64(a,uint32(u))=am
g:aa= *_i32(a,uint32(l1)+32)
i=l0+aa
ab=int32(*_u8(a,uint32(i)+9))
if ab==0{goto b
}
v= *_i32(a,uint32(i))
ac= *_i32(a,uint32(v))
w=ac-1
*_i32(a,uint32(v))=w
if w!=0{goto b
}
ad= *_i32(a,uint32(i))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
j:F= *_i32(a,uint32(e))
b=0
o=F
goto d
a:return 0
k:r= *_i32(a,uint32(c))
s=r+8
W=int32(*_u8(a,uint32(r)+17))
if W==0{d=s
goto h
}
h=s
goto l
}
func Fn12332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,H,I,d,i,j,J,k,l,n,o,p,K,L int32
var f,q,N,r,s,O,P,t,Q,R,g,S,T,U,b,u int32
var V,W,v,X,Y,Z,w,aa,ab,c,x,y,z,ac,h,A int32
var ad,e,ae,B,C,D,af,ag int32
var ah int64
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
m.G0=G-32
*_i32(a,uint32(l0))=l1
H= *_i32(a,uint32(l1)+32)
I= *_i32(a,uint32(l1)+4)
d=l0+I
i=int32(*_u8(a,uint32(d)+8))
if i!=8{goto g
}
k=d
h:l= *_i32(a,uint32(k))
n= *_i32(a,uint32(l1)+8)
o=l0+n
p=int32(*_u8(a,uint32(o)+8))
if p==0{goto i
}
f=o
q=p
j:if q&255!=6{goto k
}
N= *_i32(a,uint32(f))
b=0
u=N
l:V= *_i32(a,uint32(l)+20)
W= *_i32(a,uint32(V)+24)
v=m.T0[W].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,u,H,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b==0{goto c
}
Y=int32(*_u8(a,uint32(b)+4))
if Y&64!=0{goto c
}
Z= *_i32(a,uint32(b))
w=Z-1
*_i32(a,uint32(b))=w
if w!=0{goto c
}
Fn11415(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:ab=int32(*_u8(a,uint32(l1)+27))
if ab==0{goto b
}
if v==0{goto b
}
c=v
m:x= *_i32(a,uint32(c)+8)
if x&65280==0{e=c
goto d
}
if x&255==10{goto n
}
h=c
o:A= *_i32(a,uint32(h))
ad= *_i32(a,uint32(A))
*_i32(a,uint32(A))=ad+1
e=h
d:ae= *_i32(a,uint32(e)+8)
B= *_i32(a,uint32(l1)+12)
ah= *_i64(a,uint32(e))
*_i64(a,uint32(l0+B))=ah
C=B
D=ae
p: *_i32(a,uint32(l0+C)+8)=D
b:af= *_i32(a,uint32(l0))
ag=m.G0
m.G0=ag+32
return af+56
f:base.Wasm_trap_unreachable()
for{}
k:g=Fn13649(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if g!=0{b=g
u=g
goto l
}
T=int32(*_u8(a,uint32(l1)+27))
if T&6==0{goto b
}
U= *_i32(a,uint32(l1)+12)
C=U
D=0
goto p
e:r= *_i32(a,uint32(l1)+8)
s=l0+r
O=int32(*_u8(a,uint32(s)+8))
if O!=0{goto q
}
Fn12090(m,r,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=28089048
r:Fn12307(m,d,t,l1,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(l1)+27))
if R==0{goto b
}
c=28089048
goto m
g:if i!=10{goto e
}
j= *_i32(a,uint32(d))
J=int32(*_u8(a,uint32(j)+16))
if J!=8{goto e
}
k=j+8
goto h
i:Fn12090(m,n,l0)
a=m.M
K=m.ExcPending
if K==0{L=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
f=28089048
q=L
goto j
}
a:return 0
q:t=s
goto r
n:y= *_i32(a,uint32(c))
z=y+8
ac=int32(*_u8(a,uint32(y)+17))
if ac==0{e=z
goto d
}
h=z
goto o
}
func Fn12346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,s,b,t,u,v,d,e,l,n,w,x,c,y,z,g int32
var A,B,C,D,E,F,G,H,I,J,K,h,o,L,i,N int32
var O,P,f,Q,R,S,T,U,V,W,j,X,p,Y,q,Z int32
var aa,ab,r,ac int32
k=0
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=t+1
if l1==k{goto h
}
u=int32(*_u8(a,uint32(l1)+8))
if u!=0{d=l1
goto d
}
Fn12086(m,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=28089048
d:e= *_i32(a,uint32(l2)+32)
l=int32(*_u8(a,uint32(l2)+53))
if l&6!=0{goto i
}
switch l-1{case 0:goto j
default:c=k
case 7:goto k
}
b:y= *_i32(a,uint32(l0)+20)
z= *_i32(a,uint32(y)+28)
g=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,0,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g!=0{goto l
}
P=m.G0
f=P-16
m.G0=f
Q= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(f))=R
Fn13876(m,0,8422468,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=f+16
T=int32(*_u8(a,uint32(l2)+27))
if T==0{goto e
}
U= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+U)+8)=1
e:V=int32(*_u8(a,uint32(l2)+53))
if V&6==0{goto c
}
W= *_i32(a,uint32(l2)+32)
j=l3+W
X=int32(*_u8(a,uint32(j)+9))
if X==0{goto c
}
p= *_i32(a,uint32(j))
Y= *_i32(a,uint32(p))
q=Y-1
*_i32(a,uint32(p))=q
if q!=0{goto c
}
Z= *_i32(a,uint32(j))
Fn13802(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:ab= *_i32(a,uint32(l0))
r=ab-1
*_i32(a,uint32(l0))=r
if r==0{goto m
}
f:m.G0=b+32
return
h:d=0
goto d
a:return
i:c=l3+e
goto b
k:n=l3+e
w=int32(*_u8(a,uint32(n)+8))
if w!=0{c=n
goto b
}
Fn12090(m,e,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=28089048
goto b
j:c=e
goto b
l:B= *_i32(a,uint32(l2)+16)
C= *_i32(a,uint32(B<<2)+uint32(_consts[69]))
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,b,g,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto n
}
o:if b+16==g{goto p
}
q:J=int32(*_u8(a,uint32(l2)+27))
if J==0{goto g
}
K= *_i32(a,uint32(l2)+12)
h=l3+K
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(h)+8)=o
L= *_i32(a,uint32(b)+4)
*_i32(a,uint32(h)+4)=L
i= *_i32(a,uint32(b))
*_i32(a,uint32(h))=i
if o&65280==0{goto g
}
N= *_i32(a,uint32(i))
*_i32(a,uint32(i))=N+1
g:Fn13803(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
n:F= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(F)+32)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,l0,d,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto o
p:Fn13803(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto q
m:Fn13596(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto f
goto f
}
func Fn12510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,g,u,c,e,i,v,w,x,j,y,k,z,A,B,C int32
var D,E,F,G,H,I,J,l,K,n,L,N,o,O,P,Q int32
var R,S,T,U,V,W,X,p int32
var Y,f,q,Z,d int64
var b,r,h,s float64
_,_=R,V
t=m.G0
g=t-16
m.G0=g
*_i32(a,uint32(l0))=l1
u= *_i32(a,uint32(l1)+4)
c=l0+u
e= *_i32(a,uint32(l1)+8)
i=int32(*_u8(a,uint32(e)+8))
if i==6{o=e
goto d
}
switch i-1{case 0:goto g
case 1:d=0
goto b
case 2:goto h
case 3:goto i
case 4:goto j
default:case 8:goto k
}
Fn12533(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(c)+9))
if J==0{goto c
}
l= *_i32(a,uint32(c))
K= *_i32(a,uint32(l))
n=K-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
L= *_i32(a,uint32(c))
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:X= *_i32(a,uint32(l0))
p=X+28
l:m.G0=g+16
return p
b:T= *_i32(a,uint32(l1)+12)
U= *_i32(a,uint32(l0+T))
V=Fn13303(m,U,d,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
d:O= *_i32(a,uint32(l1)+12)
P= *_i32(a,uint32(l0+O))
Q= *_i32(a,uint32(o))
R=Fn13286(m,P,Q,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
k:F= *_i32(a,uint32(e))
q= *_i64(a,uint32(F)+8)
*_i64(a,uint32(g)+8)=q
*_i64(a,uint32(g))=q
Fn13870(m,2,9531794,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(e))
Z= *_i64(a,uint32(H)+8)
d=Z
goto b
j:b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto m
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto n
}
f=base.I64_trunc_sat_f64_s(b)
e:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{d=f
goto b
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{d=f
goto b
}
if base.F64_eq(b,base.F64_convert_i64_s(f))!=0{d=f
goto b
}
Fn13652(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=f
goto b
g:Fn13870(m,8192,9081252,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[17]))
if w==0{o=28094516
goto d
}
x=int32(*_u8(a,uint32(c)+9))
if x==0{goto f
}
j= *_i32(a,uint32(c))
y= *_i32(a,uint32(j))
k=y-1
*_i32(a,uint32(j))=k
if k!=0{goto f
}
z= *_i32(a,uint32(c))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f:B= *_i32(a,uint32(l0))
p=B
goto l
h:d=1
goto b
i:Y= *_i64(a,uint32(e))
d=Y
goto b
a:return 0
m:Fn13653(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=0
goto e
n:Fn13653(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
r=float64(1.8446744073709552e+19)
h=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),r)),b)
if base.F64_lt(h,float64(0))!=0{goto o
}
s=h
p:f=base.I64_trunc_sat_f64_u(s)
goto e
o:s=base.F64_add(h,r)
goto p
}
func Fn12575(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,g,n,S,o,T,b,e,w,U,V,W,X,Y,Z,x int32
var aa,d,p,ab,y,q,z,h,i,A,ac,ad,B,r,C,s int32
var j,ae,af,ag,D,ah,E,ai,F,G,k,aj,H,t,ak,c int32
var I,J,K,al,u,L,am,l,an,N,ao,ap,v,aq,O,ar int32
var P,as,at,au int32
var av,aw,Q,ax,f,ay,az,aA int64
R=m.G0
g=R-16
m.G0=g
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+8)
S= *_i32(a,uint32(l1)+4)
o=l0+S
T=int32(*_u8(a,uint32(o)+8))
if T==7{goto l
}
Z= *_i32(a,uint32(n)+12)
if Z==1{goto m
}
x=0
n:Fn12576(m,o,n+x,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o:ap= *_i32(a,uint32(l1)+4)
v=l0+ap
aq=int32(*_u8(a,uint32(v)+9))
if aq==0{goto d
}
O= *_i32(a,uint32(v))
ar= *_i32(a,uint32(O))
P=ar-1
*_i32(a,uint32(O))=P
if P!=0{goto d
}
as= *_i32(a,uint32(v))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:au= *_i32(a,uint32(l0))
m.G0=g+16
return au+28
b:I= *_i32(a,uint32(c)+8)
if I&65280==0{l=c
goto e
}
if I&255==10{goto p
}
u=c
q:L= *_i32(a,uint32(u))
am= *_i32(a,uint32(L))
*_i32(a,uint32(L))=am+1
l=u
e:aA= *_i64(a,uint32(l))
an= *_i32(a,uint32(l1)+12)
N=l0+an
ao= *_i32(a,uint32(l)+8)
*_i32(a,uint32(N)+8)=ao
*_i64(a,uint32(N))=aA
goto o
f:af=int32(*_u8(a,uint32(b)+8))
if af&4!=0{goto r
}
E= *_i32(a,uint32(b)+16)
ai= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(E+(ai|base.I32_wrap_i64(f))<<2))
if F!= -1{goto s
}
t:t=0
u:if t!=0{c=t
goto b
}
g:Fn12073(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=28089048
goto b
h:c=28089048
goto b
i:p= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(b)+12)
Q= *_i64(a,uint32(d)+8)
y= *_i32(a,uint32(p+(ab|base.I32_wrap_i64(Q))<<2))
if y== -1{goto v
}
q=y+p
z= *_i32(a,uint32(q)+24)
if z==d{s=q
goto j
}
h=q
i=z
w:ax= *_i64(a,uint32(h)+16)
if ax!=Q{goto c
}
if i==0{goto c
}
A= *_i32(a,uint32(i)+16)
ac= *_i32(a,uint32(d)+16)
if A!=ac{goto c
}
ad=Fn37983(m,i+20,d+20,A)
a=m.M
if ad==0{s=h
goto j
}
c:B= *_i32(a,uint32(h)+12)
if B== -1{goto x
}
r=B+p
C= *_i32(a,uint32(r)+24)
if C!=d{h=r
i=C
goto w
}
s=r
j:j=s
k:if j!=0{c=j
goto b
}
Fn12075(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto h
l:b= *_i32(a,uint32(o))
e=n
y:w=int32(*_u8(a,uint32(e)+8))
if w!=4{goto z
}
av= *_i64(a,uint32(e))
f=av
goto f
A:W=Fn12082(m,b,e,g+8,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
switch W-4{case 0:goto B
default:goto h
case 2:goto C
}
D:goto A
E:V= *_i32(a,uint32(e))
e=V+8
goto y
F:U= *_i32(a,uint32(e))
d=U
goto i
z:switch w-6{case 0:goto F
default:goto D
case 4:goto E
}
B:aw= *_i64(a,uint32(g)+8)
f=aw
goto f
C:Y= *_i32(a,uint32(g)+8)
d=Y
goto i
a:return 0
m:x=16
goto n
v:j=0
goto k
x:j=0
goto k
r:ay=int64(*_u32(a,uint32(b)+20))
if uint64(ay)<=uint64(f){goto g
}
ag= *_i32(a,uint32(b)+16)
D=ag+base.I32_wrap_i64(f)<<4
ah=int32(*_u8(a,uint32(D)+8))
if ah==0{goto g
}
c=D
goto b
s:G=F
G:k=G+E
az= *_i64(a,uint32(k)+16)
if az!=f{goto H
}
aj= *_i32(a,uint32(k)+24)
if aj==0{t=k
goto u
}
H:H= *_i32(a,uint32(k)+12)
if H!= -1{G=H
goto G
}
goto t
p:J= *_i32(a,uint32(c))
K=J+8
al=int32(*_u8(a,uint32(J)+17))
if al==0{l=K
goto e
}
u=K
goto q
}
func Fn12714(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,c,x,i,l,n,y,z,f,A,b,o,p,B int32
var q,g,C,D,E,r,F,d,j,G,H,k,I,J,K,e int32
var L,N,h,O,P,Q,R,S,s,T,U,t,V,W int32
var X int64
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
c=w-16
m.G0=c
*_i32(a,uint32(l0))=l1
x= *_i32(a,uint32(l1)+4)
i=l0+x
l= *_i32(a,uint32(l1)+8)
n=l0+l
y=int32(*_u8(a,uint32(n)+8))
if y==0{goto f
}
f=n
g:A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+A
o=int32(*_u8(a,uint32(i)+8))
if o!=8{goto h
}
q=i
i:g= *_i32(a,uint32(q))
C=int32(*_u8(a,uint32(f)+8))
if C!=6{goto j
}
D= *_i32(a,uint32(f))
d=0
j=D
k:G= *_i32(a,uint32(g)+20)
H= *_i32(a,uint32(G)+36)
k=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,j,5,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{goto l
}
S=int32(*_u8(a,uint32(k)+8))
switch S{case 0:goto m
default:s=k
case 15:goto n
}
o: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=s
b:if d==0{goto c
}
T=int32(*_u8(a,uint32(d)+4))
if T&64!=0{goto c
}
U= *_i32(a,uint32(d))
t=U-1
*_i32(a,uint32(d))=t
if t!=0{goto c
}
Fn11415(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:W= *_i32(a,uint32(l0))
m.G0=c+16
return W+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,l,l0)
a=m.M
z=m.ExcPending
if z==0{f=28089048
goto g
}
a:return 0
j:r=Fn13655(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=r
j=r
goto k
d: *_i32(a,uint32(b)+8)=1
goto c
p:Fn12084(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
h:switch o{case 0:goto p
default:goto d
case 10:}
p= *_i32(a,uint32(i))
B=int32(*_u8(a,uint32(p)+16))
if B!=8{goto d
}
q=p+8
goto i
l:J= *_i32(a,uint32(g)+20)
K= *_i32(a,uint32(J)+20)
e=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,g,j,5,c,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==e{goto q
}
R= *(*int32)(unsafe.Add(a,_consts[17]))
if R==0{s=e
goto o
}
*_i32(a,uint32(b)+8)=15
goto b
q:N=int32(*_u8(a,uint32(e)+8))
if N!=10{goto b
}
h= *_i32(a,uint32(e))
O= *_i32(a,uint32(h))
if O!=1{goto b
}
X= *_i64(a,uint32(h)+8)
P= *_i32(a,uint32(h)+16)
*_i32(a,uint32(e)+8)=P
*_i64(a,uint32(e))=X
Fn11458(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
m: *_i32(a,uint32(b)+8)=1
goto b
n: *_i32(a,uint32(b)+8)=15
goto b
}
func Fn12760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,d,f,g,B,C,o,D,E,i,F,G,H,b int32
var I,J,K,L,N,O,P,Q,R,S,p,T,j,U,V,q int32
var W,c,X,Y,r,k,h,Z,s,aa,ab,t,u,v,l,ac int32
var n,ad,ae,e,w,af,x int32
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
d=A-16
m.G0=d
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+12)=f
g= *_i32(a,uint32(f)+16)
B= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(l1)+12)
o=B+C
D= *_i32(a,uint32(o))
if g==D{goto e
}
i= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(i))
G= *_i32(a,uint32(f)+20)
H= *_i32(a,uint32(G)+60)
b=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,d+12,F,i+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto f
}
P=int32(*_u8(a,uint32(b)+6))
if P&12!=0{goto c
}
Q= *_i32(a,uint32(d)+12)
if Q!=f{goto c
}
R= *_i32(a,uint32(l0)+40)
S= *_i32(a,uint32(l1)+12)
p=R+S
*_i32(a,uint32(p)+4)=b
*_i32(a,uint32(p))=g
c:T=int32(*_u8(a,uint32(b)))
if T!=2{c=b
goto b
}
j= *_i32(a,uint32(b)+36)
if j&1!=0{goto g
}
q=j
h:if q!=0{c=b
goto b
}
Fn12102(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=b
b:X=int32(*_u8(a,uint32(c)+4))
if X&16==0{goto i
}
*_i32(a,uint32(d)+12)=g
r=g
k=0
j:h= *_i32(a,uint32(l1)+16)
Z= *_i32(a,uint32(c)+44)
s=h+Z+3
aa=int32(*_u8(a,uint32(c)))
if aa!=1{goto k
}
v=s
l:l=v<<4
ac= *(*int32)(unsafe.Add(a,_consts[70]))
n= *(*int32)(unsafe.Add(a,_consts[71]))
if uint32(ac-n)<uint32(l){goto m
}
*(*int32)(unsafe.Add(a,_consts[71]))=n+l
e=n
w=k
n: *_i32(a,uint32(e)+28)=h
*_i32(a,uint32(e)+24)=w
*_i32(a,uint32(e)+16)=r
*_i32(a,uint32(e)+12)=c
af= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=af
x=l1+28
o:m.G0=d+16
return x
d:base.Wasm_trap_unreachable()
for{}
e:E= *_i32(a,uint32(o+4))
c=E
goto b
a:return 0
f:J= *(*int32)(unsafe.Add(a,_consts[17]))
if J==0{goto p
}
q:O= *_i32(a,uint32(l0))
x=O
goto o
p:K= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(i))
Fn12076(m,K,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto q
g:U= *(*int32)(unsafe.Add(a,_consts[16]))
V= *_i32(a,uint32(U+j))
q=V
goto h
i:Y= *_i32(a,uint32(d)+12)
r=Y
k=776
goto j
k:ab= *_i32(a,uint32(c)+60)
t= *_i32(a,uint32(c)+20)
if uint32(t)<uint32(h){goto r
}
u=h
s:v=ab+s-u
goto l
r:u=t
goto s
m:ad=Fn12045(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=ad
w=k|262144
goto n
}
func Fn12782(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,e,Y,Z,aa,ab,ac,ad,ae,af,y,ag,z,ah,A,ai int32
var aj,B,ak,C,al,D,E,g,am,F,n,o,an,ao,ap,p int32
var aq,ar,as,G,at,au,f,q,av,H,r,I,h,i,J,aw int32
var ax,K,s,L,t,u,ay,az,aA,N,aB,aC,O,aD,P,aE int32
var Q,R,j,aF,S,v,w,aG,aH,aI,c int32
var b,T,x,U float64
var k,d,aJ,aK,V,aL,W,l,aM,aN int64
X=m.G0
e=X-16
m.G0=e
Y=int32(*_u8(a,uint32(l1)+8))
switch Y{case 0:goto s
case 1:goto h
case 2:d=0
goto c
case 3:goto t
default:case 5:goto u
case 9:goto v
}
aG= *(*int32)(unsafe.Add(a,_consts[67]))
aH= *_i32(a,uint32(aG)+184)
Fn13877(m,aH,l1,3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
w:c=0
b:m.G0=e+16
return c
v:ay= *_i32(a,uint32(l1))
W= *_i64(a,uint32(ay)+8)
*_i64(a,uint32(e)+8)=W
*_i64(a,uint32(e))=W
Fn13870(m,2,9531794,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l1))
l= *_i64(a,uint32(aA)+8)
N=0
aB=int32(*_u8(a,uint32(l0)+8))
if aB&4!=0{goto x
}
P= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P+(aE|base.I32_wrap_i64(l))<<2))
if Q== -1{v=N
goto d
}
R=Q
y:j=R+P
aN= *_i64(a,uint32(j)+16)
if aN!=l{goto i
}
aF= *_i32(a,uint32(j)+24)
if aF!=0{goto i
}
w=j
j:c=w
goto b
h:ao=int32(*_u8(a,uint32(l0)+4))
if ao&64==0{goto z
}
A:p=0
Fn13870(m,8192,9081252,p)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=int32(*_u8(a,uint32(l0)+4))
if ar&64!=0{goto k
}
as= *_i32(a,uint32(l0))
G=as-1
*_i32(a,uint32(l0))=G
if G!=0{goto k
}
Fn13315(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=p
goto b
s:Fn12086(m,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto h
c:A=0
ai=int32(*_u8(a,uint32(l0)+8))
if ai&4!=0{goto B
}
C= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(C+(al|base.I32_wrap_i64(d))<<2))
if D== -1{n=A
goto e
}
E=D
C:g=E+C
aK= *_i64(a,uint32(g)+16)
if aK!=d{goto l
}
am= *_i32(a,uint32(g)+24)
if am!=0{goto l
}
o=g
m:c=o
goto b
t:d=1
goto c
u:Z=int32(*_u8(a,uint32(l0)+4))
if Z&64==0{goto D
}
E:b= *_f64(a,uint32(l1))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto F
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto G
}
k=base.I64_trunc_sat_f64_s(b)
n:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(b,base.F64_convert_i64_s(k))!=0{goto f
}
Fn13652(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:ae=int32(*_u8(a,uint32(l0)+4))
if ae&64!=0{goto o
}
af= *_i32(a,uint32(l0))
y=af-1
*_i32(a,uint32(l0))=y
if y!=0{goto o
}
Fn13315(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto w
D:aa= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aa+1
goto E
F:Fn13653(m,b)
a=m.M
ab=m.ExcPending
if ab==0{k=0
goto n
}
a:return 0
G:Fn13653(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
T=float64(1.8446744073709552e+19)
x=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),T)),b)
if base.F64_lt(x,float64(0))!=0{goto H
}
U=x
I:k=base.I64_trunc_sat_f64_u(U)
goto n
H:U=base.F64_add(x,T)
goto I
o:z=0
ah= *(*int32)(unsafe.Add(a,_consts[17]))
if ah==z{d=k
goto c
}
c=z
goto b
e:o=n
goto m
B:aJ=int64(*_u32(a,uint32(l0)+20))
if uint64(d)<uint64(aJ){goto J
}
K:o=0
goto m
J:aj= *_i32(a,uint32(l0)+16)
B=aj+base.I32_wrap_i64(d)<<4
ak=int32(*_u8(a,uint32(B)+8))
if ak!=0{n=B
goto e
}
goto K
L:n=A
goto e
l:F= *_i32(a,uint32(g)+12)
if F!= -1{E=F
goto C
}
goto L
z:ap= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ap+1
goto A
k:au= *(*int32)(unsafe.Add(a,_consts[17]))
if au!=0{c=p
goto b
}
f= *(*int32)(unsafe.Add(a,_consts[72]))
q= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+12)
V= *_i64(a,uint32(f)+8)
H= *_i32(a,uint32(q+(av|base.I32_wrap_i64(V))<<2))
if H== -1{goto M
}
r=H+q
I= *_i32(a,uint32(r)+24)
if I==f{t=r
goto p
}
h=r
i=I
N:aL= *_i64(a,uint32(h)+16)
if aL!=V{goto g
}
if i==0{goto g
}
J= *_i32(a,uint32(i)+16)
aw= *_i32(a,uint32(f)+16)
if J!=aw{goto g
}
ax=Fn37983(m,i+20,f+20,J)
a=m.M
if ax==0{t=h
goto p
}
g:K= *_i32(a,uint32(h)+12)
if K== -1{goto O
}
s=K+q
L= *_i32(a,uint32(s)+24)
if L!=f{h=s
i=L
goto N
}
t=s
p:u=t
q:c=u
goto b
M:u=0
goto q
O:u=0
goto q
d:w=v
goto j
x:aM=int64(*_u32(a,uint32(l0)+20))
if uint64(l)<uint64(aM){goto P
}
Q:w=0
goto j
P:aC= *_i32(a,uint32(l0)+16)
O=aC+base.I32_wrap_i64(l)<<4
aD=int32(*_u8(a,uint32(O)+8))
if aD!=0{v=O
goto d
}
goto Q
r:v=N
goto d
i:S= *_i32(a,uint32(j)+12)
if S!= -1{R=S
goto y
}
goto r
goto r
}
func Fn12833(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,b,H,q,I,J,r,c,s,t,K,k,u,v,f,L int32
var N,w,O,P,g,h,x,l,Q,R,y,S,T,z,U,i int32
var A,V,B,j,C,W,D,E,n,F,o,X,d,e,Y,p int32
G=m.G0
b=G-16
m.G0=b
H= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(H)+84)
if q==0{goto b
}
I=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b+8,b+12,b+4,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto b
}
r= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(c)+4)
if s&4194304!=0{goto e
}
f= *_i32(a,uint32(b)+4)
if f!=0{goto f
}
g=33554432
h=r
c:x=int32(*_u8(a,uint32(c)))
if x==2{goto g
}
i=c
A=x
h:V= *_i32(a,uint32(i)+44)
B=l1+V+3
if A&255==1{n=i
F=B
goto i
}
j=i
C=B
j:W= *_i32(a,uint32(j)+60)
D= *_i32(a,uint32(j)+20)
if uint32(D)<uint32(l1){goto k
}
E=l1
l:n=j
F=W+C-E
i:o=F<<4
X= *(*int32)(unsafe.Add(a,_consts[70]))
d= *(*int32)(unsafe.Add(a,_consts[71]))
if uint32(X-d)<uint32(o){goto m
}
*(*int32)(unsafe.Add(a,_consts[71]))=d+o
*_i32(a,uint32(d)+12)=n
*_i32(a,uint32(d)+28)=l1
*_i32(a,uint32(d)+24)=g
*_i32(a,uint32(d)+16)=h
p=d
d:m.G0=b+16
return p
f:P= *_i32(a,uint32(f))
*_i32(a,uint32(f))=P+1
g=35652360
h=f
goto c
b:L= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b))=N
w=0
Fn13876(m,w,8952919,b)
a=m.M
O=m.ExcPending
if O==0{p=w
goto d
}
a:return 0
e:t=c-48
K= *_i32(a,uint32(t))
*_i32(a,uint32(t))=K+1
k= *_i32(a,uint32(b)+4)
if k!=0{goto n
}
u=37748736
o:if k!=0{goto p
}
v=r
q:g=s&8388608|u
h=v
goto c
n:u=37749512
goto o
p:v=k
goto q
g:l= *_i32(a,uint32(c)+36)
if l&1!=0{goto r
}
y=l
s:if y!=0{goto t
}
Fn12102(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
z= *_i32(a,uint32(b)+12)
U=int32(*_u8(a,uint32(z)))
i=z
A=U
goto h
r:Q= *(*int32)(unsafe.Add(a,_consts[16]))
R= *_i32(a,uint32(Q+l))
y=R
goto s
t:S= *_i32(a,uint32(c)+44)
j=c
C=l1+S+3
goto j
k:E=D
goto l
m:e=Fn12045(m,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(e)+28)=l1
*_i32(a,uint32(e)+24)=g|262144
*_i32(a,uint32(e)+16)=h
*_i32(a,uint32(e)+12)=n
p=e
goto d
}
func Fn12847(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,b,z,g,A,B,d,n,o,C,D,e,p,q int32
var E,r,h,F,G,i,H,I,J,K,c,j,L,N,f,O int32
var P,Q,R,k,S,T,s,U,V,W,X,t,Y,Z,l,aa int32
var u,ab,v,ac,ad,ae int32
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
b=y-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
z= *_i32(a,uint32(l1)+4)
g=l0+z
A=int32(*_u8(a,uint32(g)+8))
if A==12{goto h
}
d=g
i:n= *_i32(a,uint32(l1)+8)
o=l0+n
C=int32(*_u8(a,uint32(o)+8))
if C==0{goto j
}
e=o
k:p=int32(*_u8(a,uint32(d)+8))
if p!=8{goto l
}
r=d
m:h= *_i32(a,uint32(r))
F=int32(*_u8(a,uint32(e)+8))
if F==6{goto n
}
i=Fn13649(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i!=0{c=i
j=i
goto d
}
I=int32(*_u8(a,uint32(l1)+27))
if I&6==0{goto b
}
J= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+J)+8)=0
b:Z= *_i32(a,uint32(l1)+4)
l=l0+Z
aa=int32(*_u8(a,uint32(l)+9))
if aa==0{goto e
}
u= *_i32(a,uint32(l))
ab= *_i32(a,uint32(u))
v=ab-1
*_i32(a,uint32(u))=v
if v!=0{goto e
}
ac= *_i32(a,uint32(l))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:ae= *_i32(a,uint32(l0))
m.G0=b+16
return ae+28
g:base.Wasm_trap_unreachable()
for{}
h:B= *_i32(a,uint32(g))
d=B
goto i
j:Fn12090(m,n,l0)
a=m.M
D=m.ExcPending
if D==0{e=28089048
goto k
}
a:return 0
d:L= *_i32(a,uint32(h)+20)
N= *_i32(a,uint32(L)+36)
f=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,2,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if f!=0{goto o
}
Fn12845(m,h,j,b,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:if c==0{goto b
}
W=int32(*_u8(a,uint32(c)+4))
if W&64!=0{goto b
}
X= *_i32(a,uint32(c))
t=X-1
*_i32(a,uint32(c))=t
if t!=0{goto b
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
f:Fn12307(m,d,e,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
l:if p!=10{goto f
}
q= *_i32(a,uint32(d))
E=int32(*_u8(a,uint32(q)+16))
if E!=8{goto f
}
r=q+8
goto m
n:G= *_i32(a,uint32(e))
c=0
j=G
goto d
o:P=int32(*_u8(a,uint32(f)+8))
if P==15{goto p
}
k= *_i32(a,uint32(b)+8)
if k==0{goto q
}
T= *_i32(a,uint32(k)+28)
if T&33554431!=0{goto r
}
s=0
s:Fn12419(m,f,s,l1,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
p:Q=int32(*_u8(a,uint32(l1)+27))
if Q==0{goto c
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=1
goto c
q:Fn12419(m,f,0,l1,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
r:s=k
goto s
}
func Fn12905(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,g,t,h,i,d,u,v,w,x,y,z,A,B,C int32
var D,c,E,F,j,G,k,H,I,l,n,J,K,L,o,p int32
var N,q,O,P,e int32
var f,Q,r float64
var R,S int64
_,_=H,K
s= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
b=l0+s
f:g=int32(*_u8(a,uint32(b)+8))
if g!=10{goto g
}
D= *_i32(a,uint32(b))
b=D+8
goto f
a:E= *(*int32)(unsafe.Add(a,_consts[17]))
if E!=0{goto h
}
j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto i
}
if c==0{goto j
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[73]))
l=I-1
*(*int32)(unsafe.Add(a,_consts[73]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto k
}
l:J=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if J==1{q=n
goto c
}
e=n
d:return e
m:S= *_i64(a,uint32(b))
c=base.B2i32(S!=0)
goto a
g:switch g-3{case 0:goto b
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
default:}
s:c=0
goto a
r:C= *_i32(a,uint32(b))
R= *_i64(a,uint32(C)+8)
c=base.B2i32(R!=0)
goto a
q:x= *_i32(a,uint32(b))
y= *_i32(a,uint32(x)+20)
z= *_i32(a,uint32(y)+72)
if z==3658{goto t
}
A=Fn13669(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
c=A
goto a
p:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+24)
c=base.B2i32(w!=0)
goto a
b:c=1
goto a
o:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
if 1<uint32(i){goto b
}
d=0
if i==d{c=d
goto a
}
u=int32(*_u8(a,uint32(h)+20))
if u==48{c=d
goto a
}
goto b
n:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto u
}
r=f
v:if base.F64_ne(r,float64(0))!=0{goto b
}
goto s
u:Fn13644(m,18)
a=m.M
t=m.ExcPending
if t==0{Q= *_f64(a,uint32(b))
r=Q
goto v
}
e:return 0
t:c=1
goto a
h:F= *_i32(a,uint32(l0))
return F
c:O=Fn12112(m,l0,q)
a=m.M
P=m.ExcPending
if P!=0{goto e
}
e=O
goto d
w:if c!=0{goto x
}
K=27830836
L= *(*int32)(unsafe.Add(a,_consts[73]))
o=L-1
*(*int32)(unsafe.Add(a,_consts[73]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto y
}
z:N=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if N!=1{e=p
goto d
}
q=p
goto c
i:if j==34{goto w
}
G= *_i32(a,uint32(l1)+12)
if c!=0{goto A
}
k=3
B: *_i32(a,uint32(l0+G)+8)=k
return l1+28
A:k=2
goto B
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[73]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
x:return l1+56
y: *(*int32)(unsafe.Add(a,_consts[73]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
}
func Fn12938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,n,w,x,y,c,h,i,k,z,o,A,B,e int32
var p,q,r,C,l,s,D,j,E,F,d,G,H,t,I,J int32
var u,K,L,v,N,O,P,Q int32
var R,S,T int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto g
}
switch g-1{case 0:i=f
goto h
default:c=0
h=g
case 7:goto i
}
c:if h&3==0{goto j
}
i=c
h:k= *_i32(a,uint32(i))
z= *_i32(a,uint32(i)+4)
o= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+96)=o
*_i32(a,uint32(b)+92)=z
*_i32(a,uint32(b)+88)=k
A=int32(*_u8(a,uint32(l1)+25))
if A!=1{goto a
}
if o&65280==0{goto a
}
B= *_i32(a,uint32(k))
*_i32(a,uint32(k))=B+1
a:v= *_i32(a,uint32(b)+48)
N= *(*int32)(unsafe.Add(a,_consts[75]))
if v==N{goto k
}
d:P= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[51]))=P
Fn13221(m,b,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
return 1
l:F=int32(*_u8(a,uint32(c)+8))
if F==10{goto m
}
T= *_i64(a,uint32(c))
L= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+96)=L
*_i64(a,uint32(b)+88)=T
goto a
e:p= *_i32(a,uint32(e)+8)
if p&65280==0{j=e
goto f
}
if p&255==10{goto n
}
l=e
o:s= *_i32(a,uint32(l))
D= *_i32(a,uint32(s))
*_i32(a,uint32(s))=D+1
j=l
f:R= *_i64(a,uint32(j))
E= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+96)=E
*_i64(a,uint32(b)+88)=R
goto a
j:if h&255!=8{goto l
}
e=c
goto e
g:c=l0+f
h=g
goto c
i:n=l0+f
w=int32(*_u8(a,uint32(n)+8))
if w!=0{e=n
goto e
}
Fn12090(m,f,l0)
a=m.M
x=m.ExcPending
if x==0{y=int32(*_u8(a,uint32(l1)+25))
c=28089048
h=y
goto c
}
b:return 0
n:q= *_i32(a,uint32(e))
r=q+8
C=int32(*_u8(a,uint32(q)+17))
if C==0{j=r
goto f
}
l=r
goto o
m:d= *_i32(a,uint32(c))
S= *_i64(a,uint32(d)+8)
G= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+96)=G
*_i64(a,uint32(b)+88)=S
H= *_i32(a,uint32(d))
t=H-1
*_i32(a,uint32(d))=t
if t==0{goto p
}
J=int32(*_u8(a,uint32(d)+17))
if J==0{goto a
}
u= *_i32(a,uint32(d)+8)
K= *_i32(a,uint32(u))
*_i32(a,uint32(u))=K+1
goto a
p:Fn11458(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
k:Fn13609(m,v,b+88)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto d
goto d
}
func Fn13221(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,C,D,E,F,i,f,j,G,c,H,k,I,l,J,n int32
var K,o,p,L,q,r,N,O,P,s,e,Q,t,R,S,T int32
var U,V,h,W,u,X,Y,Z,g,v,aa,d,ab,w,ac,x int32
var ad,y,ae,z,A,af,B,ag,ah int32
b= *_i32(a,uint32(l0)+48)
if b!=0{goto f
}
g:return
f: *_i32(a,uint32(l0)+48)=0
C=int32(*_u8(a,uint32(b)+26))
if C&16!=0{goto h
}
i:F= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(F)+60)
if i!=0{goto j
}
k:r= *_i32(a,uint32(b)+24)
if r&134217728!=0{goto l
}
s=r
m:if s&2097152==0{goto d
}
e= *_i32(a,uint32(b)+16)
Q= *_i32(a,uint32(e))
t=Q-1
*_i32(a,uint32(e))=t
if t==0{goto n
}
S= *_i32(a,uint32(e)+4)
if S&-1008!=0{goto d
}
Fn13207(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:U=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if U==1{goto o
}
V=int32(*_u8(a,uint32(b)+26))
if V&8!=0{goto p
}
q:if l1==0{goto r
}
e:Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto g
h:D= *_i32(a,uint32(b)+36)
Fn12098(m,D)
a=m.M
E=m.ExcPending
if E==0{goto i
}
a:return
j:f=b+57
j=i
s:G=int32(*_u8(a,uint32(f)))
if G==0{goto b
}
c= *_i32(a,uint32(f-9))
H= *_i32(a,uint32(c))
k=H-1
*_i32(a,uint32(c))=k
if k==0{goto t
}
l= *_i32(a,uint32(c)+4)
if l==26{goto u
}
o=c
p=l
v:if p&-1008!=0{goto b
}
Fn13207(m,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:q=j-1
if q!=0{f=f+16
j=q
goto s
}
goto k
t:Fn13802(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
u:J=int32(*_u8(a,uint32(c)+17))
if J&2==0{goto b
}
n= *_i32(a,uint32(c)+8)
K= *_i32(a,uint32(n)+4)
o=n
p=K
goto v
l:N= *_i32(a,uint32(b)+44)
Fn12107(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+24)
s=P
goto m
n:Fn13596(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
o: *_i32(a,uint32(l0)+48)=0
return
p:h= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(h)+60)
u=4
X= *_i32(a,uint32(h)+44)
Y= *_i32(a,uint32(h)+20)
Z= *_i32(a,uint32(b)+28)
g=b+W<<(uint(u)%32)+X<<(uint(u)%32)+48
v=Y-Z
w:aa=int32(*_u8(a,uint32(g+9)))
if aa==0{goto c
}
d= *_i32(a,uint32(g))
ab= *_i32(a,uint32(d))
w=ab-1
*_i32(a,uint32(d))=w
if w==0{goto x
}
x= *_i32(a,uint32(d)+4)
if x==26{goto y
}
z=d
A=x
z:if A&-1008!=0{goto c
}
Fn13207(m,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:B=v+1
if B!=0{g=g+16
v=B
goto w
}
goto q
x:Fn13802(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
y:ad=int32(*_u8(a,uint32(d)+17))
if ad&2==0{goto c
}
y= *_i32(a,uint32(d)+8)
ae= *_i32(a,uint32(y)+4)
z=y
A=ae
goto z
r:Fn13222(m,l0,b,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
goto e
}
func Fn13403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,H,b,o,p,q,r,s,h,I,t,J,K,L,u,v int32
var i,w,e,f,N,O,P,Q,R,S,T,x,j,y,z,A int32
var c,U,B,V,C,W,X,D,E,k,F,G,Y,l,Z,aa int32
var ab,ac,g,ad,ae,n int32
var af int64
_=K
d=0
H=m.G0
b=H-192
m.G0=b
o=l0+38
p=d
q=d
r= -1
s=d
h=d
f:if r!=1{goto g
}
i=p
w=q
e=s
f=h
h:if w==0{goto i
}
x=1
j: *(*int32)(unsafe.Add(a,_consts[77]))=f
j=i
y=x
z=e
A=f
k:if l1!=16{goto b
}
if y==0{goto b
}
n= -1
c:m.G0=b+192
return n
l:g=0
*_u8(a,uint32(j))=uint8(g)
ad= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+20)=ad
ae=int32(*_u8(a,uint32(l0)+37))
*_u8(a,uint32(l0)+37)=uint8(g)
*_u8(a,uint32(l0)+36)=uint8(ae)
*_i32(a,uint32(l0)+24)=g
n=g
goto c
a:goto l
d:X=int32(m.ExcTag)
af=int64(m.ExcVals[0])
m.ExcPending=0
if X==0{goto m
}
m.ExcPending=1
n:return 0
g:I=int32(*_u8(a,uint32(l0)+38))
if I!=1{n=0
goto c
}
t=l0+4
J= *_i32(a,uint32(l0)+4)
if J==0{goto o
}
K=28089328
L= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=b+16
u=b+16
v=b+12
if v==0{goto p
}
*_i32(a,uint32(u)+4)=1
*_i32(a,uint32(u))=v
i=o
w=0
e=t
f=L
goto h
o:j=o
y=1
z=t
A=h
goto k
p:base.Wasm_trap_unreachable()
for{}
i:N= *_i32(a,uint32(e))
*_i32(a,uint32(b)+180)=f
*_i32(a,uint32(b)+184)=e
*_i32(a,uint32(b)+188)=i
O= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(l0)+12)
R= *_i32(a,uint32(l0)+16)
S=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,O,P,Q,R,l1)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
x=base.B2i32(S== -1)
goto j
b:c= *_i32(a,uint32(l0)+20)
U= *_i32(a,uint32(l0)+24)
if c==U{goto a
}
B= *_i32(a,uint32(c)+4)
if B&64!=0{goto a
}
V= *_i32(a,uint32(c))
C=V-1
*_i32(a,uint32(c))=C
if C!=0{goto a
}
if B&128!=0{goto q
}
*_i32(a,uint32(b)+184)=z
*_i32(a,uint32(b)+180)=A
*_i32(a,uint32(b)+188)=j
Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
goto a
q:Fn38023(m,c)
a=m.M
goto a
m:D=int32(af)
m.G0=b
E= *_i32(a,uint32(D+4))
k= *_i32(a,uint32(D))
F=b+12
G= *_i32(a,uint32(k)+4)
if G==0{goto e
}
if F==0{goto e
}
Y= *_i32(a,uint32(k))
if Y==F{goto r
}
l=0
s:if l!=0{goto t
}
Fn14365(m,k,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto n
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
r:l=G
goto s
t:Z= *_i32(a,uint32(b)+188)
aa= *_i32(a,uint32(b)+184)
ab= *_i32(a,uint32(b)+180)
p=Z
q=E
r=l
s=aa
h=ab
goto f
}
func Fn13687(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,L,N,v,w int64
var O,b,x,P,Q,y,z,R,S,T,A,l,U,n,e,B int32
var C,D,E,F,f,g,V,o,p,q,r,G,H,I,s,J int32
var h,t,c int32
var W,X,Y,Z,i,u,j,k,K float64
d=0
O=m.G0
b=O-48
m.G0=b
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
x=l0+20
P=int32(*_i8(a,uint32(l0)+20))
if 57<P{goto a
}
Q= *_i32(a,uint32(l0)+16)
y=0
z=Fn13637(m,x,Q,b+32,b+16,y,b+44,y)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
if z==0{goto a
}
S=int32(*_i8(a,uint32(l1)+20))
if 57<S{goto a
}
T= *_i32(a,uint32(l1)+16)
A=0
l=Fn13637(m,l1+20,T,b+24,b+8,A,b+40,A)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
if l==0{goto a
}
n= *_i32(a,uint32(b)+40)
e= *_i32(a,uint32(b)+44)
if e==0{goto e
}
if e!=n{goto e
}
W= *_f64(a,uint32(b)+16)
X= *_f64(a,uint32(b)+8)
if base.F64_eq(base.F64_sub(W,X),float64(0))!=0{goto a
}
e:B=5
C=base.B2i32(z==B)
D=0
if base.B2i32(C==D)&base.B2i32(l!=B)==D{goto h
}
v= *_i64(a,uint32(b)+32)
w= *_i64(a,uint32(b)+24)
c=base.B2i32(w<v)-base.B2i32(v<w)
b:m.G0=b+48
return c
a:if l0==l1{goto f
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l1)+16)
V=base.B2i32(uint32(f)<uint32(g))
if uint32(f)<uint32(g){goto i
}
o=g
j:p=0
if o==p{h=p
goto g
}
q=x
r=l1+20
G=o
k:H=int32(*_u8(a,uint32(q)))
I=int32(*_u8(a,uint32(r)))
if H==I{goto l
}
h=H-I
g:if h!=0{goto m
}
t=base.B2i32(uint32(g)<uint32(f))-V
n:if t==0{goto f
}
c=t>>31|1
goto b
d:return 0
h:if C==0{goto o
}
if l!=5{goto p
}
i= *_f64(a,uint32(b)+16)
u= *_f64(a,uint32(b)+8)
if base.F64_ne(i,u)!=0{j=i
k=u
goto c
}
if 18437736874454810623<uint64(base.I64_reinterpret_f64(i)<<1){goto a
}
j=i
k=u
c:K=base.F64_sub(j,k)
if base.F64_lt(K,float64(0))!=0{goto q
}
E=1
r:if base.F64_ne(K,float64(0))!=0{goto s
}
F=0
t:c=F
goto b
o:if n==0{L= *_i64(a,uint32(b)+32)
Y= *_f64(a,uint32(b)+8)
j=base.F64_convert_i64_s(L)
k=Y
goto c
}
c=0-n
goto b
p:if e!=0{c=e
goto b
}
N= *_i64(a,uint32(b)+24)
Z= *_f64(a,uint32(b)+16)
j=Z
k=base.F64_convert_i64_s(N)
goto c
q:E= -1
goto r
s:F=E
goto t
f:c=0
goto b
i:o=f
goto j
l:s=1
J=G-s
if J!=0{q=q+s
r=r+s
G=J
goto k
}
h=p
goto g
m:t=h
goto n
}
func Fn14090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,Q,c,R,u,v,e,w,b,x,y,z,A,f,g,l int32
var S,B,C,D,h,i,n,E,F,G,H,I,j,J,o,p int32
var q,r,K,L,T,k,U,N,O,V,s,P,W,X,Y,Z int32
var d int32
var aa int64
t=0
Q=m.G0
c=Q-16
m.G0=c
*_i32(a,uint32(l3))=t
if l2!=0{goto c
}
u=0
d:v=8192
e=m.Gophper.User_get(m,l0,l1,l2,u,int32(28124416),v)
a=m.M
if uint32(v)<uint32(e){goto e
}
w=e
f:if e<0{goto g
}
b=w
h:if b<0{goto i
}
z=29
if b==0{d=z
goto a
}
A=28124416
f=A
g=t
l=c
j: *_i32(a,uint32(l))=f
S=Fn37997(m,f)
a=m.M
if 2<uint32(g){goto k
}
B=1
C=S+f+B
if uint32(C)<uint32(b+A){f=C
g=g+B
l=l+4
goto j
}
k:if uint32(g)<3{d=z
goto a
}
D=0
h= *_i32(a,uint32(c)+12)
i=int32(*_u8(a,uint32(h)))
if i!=0{goto l
}
I=D
m:j=(b+28124419)& -4
J=2
if 28140800<uint32(j+I<<(uint(J)%32)+base.B2i32(i!=0)<<(uint(J)%32)+4){d=68
goto a
}
o=0
if i==o{s=o
goto b
}
p=h
q=1
r=j
n: *_i32(a,uint32(r))=p
K=44
L=Fn37989(m,p,K)
a=m.M
T=int32(*_u8(a,uint32(L)))
if T==K{goto o
}
k=0
p:if k==0{s=q
goto b
}
U=0
*_u8(a,uint32(k))=uint8(U)
N=1
O=q+N
V=int32(*_u8(a,uint32(h)))
if V!=0{p=k+N
q=O
r=r+4
goto n
}
s=O-1
b:P=0
*_i32(a,uint32(j+s<<2))=P
aa= *_i64(a,uint32(c))
W= *_i32(a,uint32(c)+8)
X=Fn37980(m,W,P,10)
a=m.M
Y=m.ExcPending
if Y!=0{goto q
}
*(*int32)(unsafe.Add(a,_consts[78]))=j
*(*int32)(unsafe.Add(a,_consts[79]))=X
Z=28124400
*(*int64)(unsafe.Add(a,_consts[80]))=aa
*_i32(a,uint32(l3))=Z
d=o
a:m.G0=c+16
return d
c:R=Fn37997(m,l2)
a=m.M
u=R
goto d
e:w= -68
goto f
g:b=e
goto h
i:x=0
if b!= -44{goto r
}
y=x
s:d=y
goto a
r:y=x-b
goto s
l:n=h+1
E=D
F=i
t:G=E+base.B2i32(F&255==44)
H=int32(*_u8(a,uint32(n)))
if H!=0{n=n+1
E=G
F=H
goto t
}
I=G
goto m
o:k=L
goto p
q:return 0
}
func Fn14185(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var ad,e,w,f,x,y,z,g,h,A,B,i,C,j,c,D int32
var k,l,ae,E,d,F,G,n,H,I,af,J,K,L,o,N int32
var p,O,P,Q,q,r,R,S,s,T int32
var U,V,W,t,X,u,b,Y,Z,aa,v,ab,ac int64
ad= *_i32(a,uint32(l0)+8)
if ad!=1{goto e
}
j=0
c= *_i32(a,uint32(l0))
if c==j{goto f
}
D= *_i32(a,uint32(l0)+12)
if c<=0{d=j
goto a
}
k=D
l=j
g:ae= *_i32(a,uint32(k))
if ae!=0{d=l
goto a
}
E=l+1
if c!=E{k=k+4
l=E
goto g
}
d=c
a:F=d*28
G= *_i32(a,uint32(D+d<<2))
if G&1==0{goto h
}
K=F
i:L=K
j:u=base.I64_extend_i32_s(L)
if uint64(l1)<=uint64(u){goto k
}
b=l1
l:o= *_i32(a,uint32(l0))
Y=base.I64_extend_i32_s(o)*28
if uint64(Y)<=uint64(b){goto m
}
N= *_i32(a,uint32(l0)+12)
aa=base.I64_div_u_s(b,int64(28))
p=base.I32_wrap_i64(aa)
O= *_i32(a,uint32(N+p<<2))
if l2!=0{goto n
}
P=O
o:Q=int32(uint32(P)>>(uint(base.I32_wrap_i64(b-aa*28))%32))
if Q==0{goto p
}
return b+base.I64_extend_i32_u(base.I32_ctz(Q))
e:e= *_i32(a,uint32(l0))
U=base.I64_extend_i32_s(e)*28
if uint64(U)<=uint64(l1){goto q
}
w= *_i32(a,uint32(l0)+12)
W=base.I64_div_u_s(l1,int64(28))
f=base.I32_wrap_i64(W)
x= *_i32(a,uint32(w+f<<2))
if l2!=0{goto r
}
y=(x^ -1)&268435455
s:z=int32(uint32(y)>>(uint(base.I32_wrap_i64(l1-W*28))%32))
if z==0{goto t
}
return l1+base.I64_extend_i32_u(base.I32_ctz(z))
q:if l2!=0{goto u
}
V=l1
v:return V
u:V= -1
goto v
b:if l2!=0{goto w
}
X=U
x:return X
y:h=f<<2+w+4
t=base.I64_extend_i32_s(g)*28
A=g
z:B= *_i32(a,uint32(h))
if l2!=0{goto A
}
i=(B^ -1)&268435455
B:if i==0{goto C
}
return base.I64_extend_i32_u(base.I32_ctz(i))+t
r:y=x
goto s
t:g=f+1
if e<=g{goto b
}
goto y
A:i=B
goto B
C:C=A+1
if C<e{h=h+4
t=t+28
A=C
goto z
}
goto b
w:X= -1
goto x
c:return ac
f:L=0
goto j
h:n=G
H=F
D:I=n&15
af= *_i32(a,uint32(I<<2)+uint32(_consts[81]))
J=af+H
if I==0{n=int32(uint32(n)>>4)
H=J
goto D
}
K=J
goto i
k:if l2!=0{ac=u
goto c
}
if!(uint64(l1)<uint64(u)){b=l1+1
goto l
}
return l1
m:if l2!=0{goto E
}
Z= -1
F:return Z
E:Z=b
goto F
d:if l2!=0{goto G
}
ab= -1
H:ac=ab
goto c
I:r=p<<2+N+4
v=base.I64_extend_i32_s(q)*28
R=q
J:S= *_i32(a,uint32(r))
if l2!=0{goto K
}
s=S
L:if s==0{goto M
}
return base.I64_extend_i32_u(base.I32_ctz(s))+v
n:P=(O^ -1)&268435455
goto o
p:q=p+1
if o<=q{goto d
}
goto I
K:s=(S^ -1)&268435455
goto L
M:T=R+1
if T<o{r=r+4
v=v+28
R=T
goto J
}
goto d
G:ab=Y
goto H
}
func Fn14252(m*base.Module){a:=m.M
var n,B,C,D,h,c,o,p,d,E,F,b,q,i,G,r int32
var j,e,s,H,t,I,u,v,w,k,J,x,y,K,l,f int32
var z,A,g,L,N,O,P,Q,R,S,T,U,V int32
_,_,_,_=J,O,R,U
n= *(*int32)(unsafe.Add(a,_consts[82]))
B= *(*int32)(unsafe.Add(a,_consts[83]))
if n==B{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[84]))
b= *_i32(a,uint32(F+n<<2))
q= *_i32(a,uint32(b))
i= *(*int32)(unsafe.Add(a,_consts[85]))
G=Fn37990(m,q,i)
a=m.M
if G!=0{goto d
}
e:return
f:T= *(*int32)(unsafe.Add(a,_consts[86]))
U=Fn37951(m,9722571,24,1,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Q= *(*int32)(unsafe.Add(a,_consts[86]))
R=Fn37951(m,9722571,24,1,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:N= *(*int32)(unsafe.Add(a,_consts[86]))
O=Fn37951(m,9722571,24,1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:C= *(*int32)(unsafe.Add(a,_consts[87]))
Fn38023(m,C)
a=m.M
D= *(*int32)(unsafe.Add(a,_consts[85]))
h=1
c= *(*int32)(unsafe.Add(a,_consts[88]))
o=c+h
if uint32(o)<=uint32(h){goto i
}
p=o
j:d=Fn38022(m,p)
a=m.M
if d==0{goto h
}
if c!=0{goto k
}
l: *(*int32)(unsafe.Add(a,_consts[87]))=d
E=0
*_u8(a,uint32(c+d))=uint8(E)
return
i:p=h
goto j
k:base.MemoryCopy(m,d,D,c)
goto l
d:r= *(*int32)(unsafe.Add(a,_consts[89]))
j= *(*int32)(unsafe.Add(a,_consts[90]))
if j<=0{goto b
}
e=r
s=j
m:H= *_i32(a,uint32(e))
if b!=H{goto n
}
I= *_i32(a,uint32(e+4))
if I!=0{goto o
}
b:u=1
v=j<<3+8
if uint32(v)<=uint32(u){goto p
}
w=v
q:k=Fn38025(m,r,w)
a=m.M
if k==0{goto g
}
*(*int32)(unsafe.Add(a,_consts[89]))=k
J=28158692
x= *(*int32)(unsafe.Add(a,_consts[90]))
*(*int32)(unsafe.Add(a,_consts[90]))=x+1
y=k+x<<3
K= *_i32(a,uint32(b))
*_i32(a,uint32(y)+4)=K
*_i32(a,uint32(y))=b
r:l=1
f=Fn37997(m,i)
a=m.M
z=f+l
if uint32(z)<=uint32(l){goto s
}
A=z
t:g=Fn38022(m,A)
a=m.M
if g==0{goto f
}
if f!=0{goto u
}
v:L=0
*_u8(a,uint32(f+g))=uint8(L)
*_i32(a,uint32(b))=g
goto e
o:Fn38023(m,q)
a=m.M
goto r
n:t=s-1
if t!=0{e=e+8
s=t
goto m
}
goto b
p:w=u
goto q
s:A=l
goto t
u:base.MemoryCopy(m,g,i,f)
goto v
a:return
}
func Fn14276(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bG,j,aa,aw,ab,l,C,bH,b,ac,n,K,ad,bI,ax,bJ int32
var ay,bK,s,L,az,aA,o,aB,aC,bL,ae,D,N,i,aD,bM int32
var bN,aE,bO,E,aF,aG,aH,p,aI,aJ,bP,aK,t,aL,af,ag int32
var aM,ah,O,aN,v,aO,aP,F,P,aQ,aR,aS,aT,aU,e,aV int32
var k,ai,aj,aW,ak,Q,aX,w,aY,aZ,G,R,a0,a1,a2,a3 int32
var a4,f,c,a5,a6,a7,a8,bQ,a9,bR,bS,bT,ba,bb,x,q int32
var al,bc,y,S,am,an,bU,bd,be,H,bf,T,bg,U,ao,ap int32
var aq,ar,bh,as,V,bi,z,bj,bk,I,W,bl,bm,bn,bo,bp int32
var g,u,at,au,bq,av,X,br,A,bs,bt,J,Y,bu,bv,bw int32
var bx,by,h,d,bz,bA,bB,bC,bV,bD,bW,bX,bY,bE,bF,B int32
var r,Z int32
bG=m.G0
j=bG-16
m.G0=j
aa= *(*int32)(unsafe.Add(a,_consts[91]))
if 0<l0{goto x
}
y:y=aa
S=l0
q:if 0<=S{Z=y
goto j
}
if y<=0{Z=y
goto j
}
am=y
an=S
z:if l1!=0{goto A
}
bd= *(*int32)(unsafe.Add(a,_consts[88]))
be= *(*int32)(unsafe.Add(a,_consts[85]))
H=am
B:if H<=0{r=H
goto h
}
bf=3
T=H-1
if uint32(bf)<=uint32(T){goto C
}
bg=T
D:U=T
ao=0
E:ap=ao+1
aq=U+be
ar=ao+(bd+1-H)
bh=j+12
if ar==0{goto F
}
as=int32(*_u8(a,uint32(aq)))
V=base.I32_extend8_s(as)
if 0<=V{goto G
}
bi=V+62
if uint32(bi&255)<30{z=2
goto r
}
if V&-16== -32{z=3
goto r
}
if uint32((V+11)&255)<251{goto H
}
z=4
r:if ar==1{goto I
}
bj=int32(*_u8(a,uint32(aq)+1))
if bj&192!=128{goto J
}
bk=int32(base.Ui32(int32(127))>>(uint(z)%32))&as
I=bj&63|bk<<6
switch z-3{case 0:goto K
case 1:goto L
default:}
k:if 30<=uint32(bi&255){goto M
}
bp=I
N: *_i32(a,uint32(bh))=bp
g=z
a:if ap==g{u=U
goto O
}
if ap!=bg+1{U=U-1
ao=ap
goto E
}
u=T
O:at=u+be
au=bd-u
bq=j+12
if au==0{goto P
}
av=int32(*_u8(a,uint32(at)))
X=base.I32_extend8_s(av)
if 0<=X{goto Q
}
br=X+62
if uint32(br&255)<30{A=2
goto s
}
if X&-16== -32{A=3
goto s
}
if uint32((X+11)&255)<251{goto R
}
A=4
s:if au==1{goto S
}
bs=int32(*_u8(a,uint32(at)+1))
if bs&192!=128{goto T
}
bt=int32(base.Ui32(int32(127))>>(uint(A)%32))&av
J=bs&63|bt<<6
switch A-3{case 0:goto U
case 1:goto V
default:}
l:if 30<=uint32(br&255){goto W
}
by=J
X: *_i32(a,uint32(bq))=by
h=A
b:if h<=0{r=u
goto h
}
d= *_i32(a,uint32(j)+12)
if d<128{r=u
goto h
}
if uint32(d)<=254{goto Y
}
if uint32(d&-65538)<=65533{goto Z
}
bF=65534
if d&bF==bF{goto aa
}
if d&-131072==131072{goto ab
}
B=base.B2i32(uint32(d-917631)<4294967201)&base.B2i32(uint32(d-917999)<4294967057)&base.B2i32(d!=917505)
f:if B==0{H=u
goto B
}
r=u
h:if-2<an{Z=r
goto j
}
if 0<r{am=r
an=an+1
goto z
}
Z=r
j:m.G0=j+16
return Z
ac:ab=l0
l=aa
C=aw
ad:if l1!=0{goto ae
}
aL= *(*int32)(unsafe.Add(a,_consts[85]))
af=aL+l
ag=C-l
aM=j+8
if ag==0{goto af
}
ah=int32(*_u8(a,uint32(af)))
O=base.I32_extend8_s(ah)
if 0<=O{goto ag
}
aN=O+62
if uint32(aN&255)<30{v=2
goto t
}
if O&-16== -32{v=3
goto t
}
if uint32((O+11)&255)<251{goto ah
}
v=4
t:if ag==1{goto ai
}
aO=int32(*_u8(a,uint32(af)+1))
if aO&192!=128{goto aj
}
aP=int32(base.Ui32(int32(127))>>(uint(v)%32))&ah
F=aO&63|aP<<6
switch v-3{case 0:goto ak
case 1:goto al
default:}
m:if 30<=uint32(aN&255){goto am
}
aU=F
an: *_i32(a,uint32(aM))=aU
e=v
c:if e<=0{goto ao
}
aV=e
ap:k=aV+l
aq:if C<=k{q=k
goto i
}
ai=k+aL
aj=C-k
aW=j+8
if aj==0{goto ar
}
ak=int32(*_u8(a,uint32(ai)))
Q=base.I32_extend8_s(ak)
if 0<=Q{goto as
}
aX=Q+62
if uint32(aX&255)<30{w=2
goto u
}
if Q&-16== -32{w=3
goto u
}
if uint32((Q+11)&255)<251{goto at
}
w=4
u:if aj==1{goto au
}
aY=int32(*_u8(a,uint32(ai)+1))
if aY&192!=128{goto av
}
aZ=int32(base.Ui32(int32(127))>>(uint(w)%32))&ak
G=aY&63|aZ<<6
switch w-3{case 0:goto aw
case 1:goto ax
default:}
n:if 30<=uint32(aX&255){goto ay
}
a4=G
az: *_i32(a,uint32(aW))=a4
f=w
d:if f<=0{q=k
goto i
}
c= *_i32(a,uint32(j)+8)
if c<128{q=k
goto i
}
if uint32(c)<=254{goto aA
}
if uint32(c&-65538)<=65533{goto aB
}
bb=65534
if c&bb==bb{goto aC
}
if c&-131072==131072{goto aD
}
x=base.B2i32(uint32(c-917631)<4294967201)&base.B2i32(uint32(c-917999)<4294967057)&base.B2i32(c!=917505)
g:if x==0{k=k+f
goto aq
}
q=k
i:al=ab-1
if ab<2{y=q
S=al
goto q
}
bc= *(*int32)(unsafe.Add(a,_consts[88]))
if q<bc{ab=al
l=q
C=bc
goto ad
}
y=q
S=al
goto q
x:aw= *(*int32)(unsafe.Add(a,_consts[88]))
if aa<aw{goto ac
}
goto y
ae:bH=m.G0
b=bH-16
m.G0=b
ac= *(*int32)(unsafe.Add(a,_consts[88]))
if ac<=l{D=l
N=ac
goto v
}
n=l
K=ac
aE:ad= *(*int32)(unsafe.Add(a,_consts[85]))
bI=Fn14262(m,ad+n,K-n,b+12)
a=m.M
if bI<=0{s=K
L=ad
goto w
}
ax= *_i32(a,uint32(b)+12)
if ax== -1{s=K
L=ad
goto w
}
bJ=Fn37835(m,ax)
a=m.M
ay= *(*int32)(unsafe.Add(a,_consts[88]))
if bJ!=0{D=n
N=ay
goto v
}
bK= *(*int32)(unsafe.Add(a,_consts[85]))
s=ay
L=bK
w:if s<=n{t=s
goto e
}
az=Fn14262(m,n+L,s-n,b+12)
a=m.M
if az<=0{goto aF
}
aA=az
aG:o=aA+n
aH:if s<=o{goto o
}
aB=Fn14262(m,o+L,s-o,b+12)
a=m.M
if aB<=0{goto o
}
aC= *_i32(a,uint32(b)+12)
if aC<128{goto o
}
bL=Fn37843(m,aC)
a=m.M
if bL==0{o=o+aB
goto aH
}
o:ae= *(*int32)(unsafe.Add(a,_consts[88]))
if o<ae{n=o
K=ae
goto aE
}
D=o
N=ae
v:if N<=D{goto aI
}
i=D
aD=N
aJ:bM= *(*int32)(unsafe.Add(a,_consts[85]))
bN=Fn14262(m,bM+i,aD-i,b+12)
a=m.M
if bN<=0{t=i
goto e
}
aE= *_i32(a,uint32(b)+12)
if aE== -1{t=i
goto e
}
bO=Fn37835(m,aE)
a=m.M
if bO==0{t=i
goto e
}
E= *(*int32)(unsafe.Add(a,_consts[88]))
if E<=i{goto aK
}
aF= *(*int32)(unsafe.Add(a,_consts[85]))
aG=Fn14262(m,aF+i,E-i,b+12)
a=m.M
if aG<=0{goto aL
}
aH=aG
aM:p=aH+i
aN:if E<=p{goto p
}
aI=Fn14262(m,p+aF,E-p,b+12)
a=m.M
if aI<=0{goto p
}
aJ= *_i32(a,uint32(b)+12)
if aJ<128{goto p
}
bP=Fn37843(m,aJ)
a=m.M
if bP==0{p=p+aI
goto aN
}
p:aK= *(*int32)(unsafe.Add(a,_consts[88]))
if p<aK{i=p
aD=aK
goto aJ
}
t=p
e:m.G0=b+16
q=t
goto i
aF: *_i32(a,uint32(b)+12)= -1
aA=1
goto aG
aI:t=D
goto e
aK:t=E
goto e
aL: *_i32(a,uint32(b)+12)= -1
aH=1
goto aM
af:e=0
goto c
ag: *_i32(a,uint32(aM))=ah
e=1
goto c
ah:e=0
goto c
ai:e= -1
goto c
aj:e=0
goto c
ak:if uint32(F)<32{goto aO
}
if 13<uint32(aP){goto m
}
if uint32(F)<=863{goto m
}
e=0
goto c
al:if 4294967040<=uint32(F-272){goto m
}
e=0
goto c
aO:e=0
goto c
am:P=2
aQ=F
aP:if ag==P{goto aQ
}
aR=int32(*_u8(a,uint32(af+P)))
if aR&192!=128{goto aR
}
aS=aR&63|aQ<<6
aT=P+1
if v!=aT{P=aT
aQ=aS
goto aP
}
aU=aS
goto an
aQ:e= -1
goto c
aR:e=0
goto c
ao: *_i32(a,uint32(j)+8)= -1
aV=base.B2i32(l!=C)
goto ap
ar:f=0
goto d
as: *_i32(a,uint32(aW))=ak
f=1
goto d
at:f=0
goto d
au:f= -1
goto d
av:f=0
goto d
aw:if uint32(G)<32{goto aS
}
if 13<uint32(aZ){goto n
}
if uint32(G)<=863{goto n
}
f=0
goto d
ax:if 4294967040<=uint32(G-272){goto n
}
f=0
goto d
aS:f=0
goto d
ay:R=2
a0=G
aT:if aj==R{goto aU
}
a1=int32(*_u8(a,uint32(ai+R)))
if a1&192!=128{goto aV
}
a2=a1&63|a0<<6
a3=R+1
if w!=a3{R=a3
a0=a2
goto aT
}
a4=a2
goto az
aU:f= -1
goto d
aV:f=0
goto d
aA:if c!=0{goto aW
}
a5=0
aX:if 32<uint32((c+1)&127){goto aY
}
a6=a5
aZ:x=a6
goto g
aW:a5= -1
goto aX
aY:a6=1
goto aZ
aB:a7=int32(1)<<(uint(c&7)%32)
a8=c>>8
bQ=int32(*_u8(a,uint32(a8)+uint32(_consts[92])))
a9=int32(uint32(c)>>3)&31
bR=int32(*_u8(a,uint32(bQ<<5|a9)+uint32(_consts[92])))
if a7&bR!=0{goto a0
}
bS=int32(*_u8(a,uint32(a8)+uint32(_consts[93])))
bT=int32(*_u8(a,uint32(bS<<5|a9)+uint32(_consts[93])))
if a7&bT!=0{goto a1
}
ba=1
a2:x=ba
goto g
a0:x=0
goto g
a1:ba=2
goto a2
aC:x= -1
goto g
aD:x=2
goto g
A:bU=Fn14268(m,am)
a=m.M
r=bU
goto h
C:bg=bf
goto D
F:g=0
goto a
G: *_i32(a,uint32(bh))=as
g=1
goto a
H:g=0
goto a
I:g= -1
goto a
J:g=0
goto a
K:if uint32(I)<32{goto a3
}
if 13<uint32(bk){goto k
}
if uint32(I)<=863{goto k
}
g=0
goto a
L:if 4294967040<=uint32(I-272){goto k
}
g=0
goto a
a3:g=0
goto a
M:W=2
bl=I
a4:if ar==W{goto a5
}
bm=int32(*_u8(a,uint32(aq+W)))
if bm&192!=128{goto a6
}
bn=bm&63|bl<<6
bo=W+1
if z!=bo{W=bo
bl=bn
goto a4
}
bp=bn
goto N
a5:g= -1
goto a
a6:g=0
goto a
P:h=0
goto b
Q: *_i32(a,uint32(bq))=av
h=1
goto b
R:h=0
goto b
S:h= -1
goto b
T:h=0
goto b
U:if uint32(J)<32{goto a7
}
if 13<uint32(bt){goto l
}
if uint32(J)<=863{goto l
}
h=0
goto b
V:if 4294967040<=uint32(J-272){goto l
}
h=0
goto b
a7:h=0
goto b
W:Y=2
bu=J
a8:if au==Y{goto a9
}
bv=int32(*_u8(a,uint32(at+Y)))
if bv&192!=128{goto ba
}
bw=bv&63|bu<<6
bx=Y+1
if A!=bx{Y=bx
bu=bw
goto a8
}
by=bw
goto X
a9:h= -1
goto b
ba:h=0
goto b
Y:if d!=0{goto bb
}
bz=0
bc:if 32<uint32((d+1)&127){goto bd
}
bA=bz
be:B=bA
goto f
bb:bz= -1
goto bc
bd:bA=1
goto be
Z:bB=int32(1)<<(uint(d&7)%32)
bC=d>>8
bV=int32(*_u8(a,uint32(bC)+uint32(_consts[92])))
bD=int32(uint32(d)>>3)&31
bW=int32(*_u8(a,uint32(bV<<5|bD)+uint32(_consts[92])))
if bB&bW!=0{goto bf
}
bX=int32(*_u8(a,uint32(bC)+uint32(_consts[93])))
bY=int32(*_u8(a,uint32(bX<<5|bD)+uint32(_consts[93])))
if bB&bY!=0{goto bg
}
bE=1
bh:B=bE
goto f
bf:B=0
goto f
bg:bE=2
goto bh
aa:B= -1
goto f
ab:B=2
goto f
}
func Fn14515(m*base.Module,l0 int32)int32{a:=m.M
var ab,dC,b,ac,g,ad,i,ae,af,e,ag,j,dD,ah,dE,k int32
var dF,h,ai,l,aj,f,n,ak,al,am,o,an,p,dG,ao,ap int32
var d,aq,ar,dH,dI,dJ,as,at,au,av,q,aw,dK,r,dL,dM int32
var ax,ay,dN,dO,az,aA,aB,aC,dP,dQ,dR,aD,aE,aF,aG,s int32
var aH,dS,t,dT,dU,aI,aJ,dV,dW,aK,aL,aM,aN,dX,dY,dZ int32
var aO,aP,aQ,aR,u,aS,d0,v,d1,d2,aT,aU,d3,d4,aV,aW int32
var aX,aY,d5,d6,d7,aZ,a0,a1,a2,w,a3,d8,x,d9,ea,a4 int32
var a5,eb,ec,a6,a7,a8,a9,ed,ee,ef,ba,bb,bc,bd,y,be int32
var eg,z,eh,ei,bf,bg,ej,ek,bh,bi,bj,bk,el,em,en,bl int32
var bm,bn,bo,A,bp,eo,B,ep,eq,bq,br,er,es,bs,bt,bu int32
var bv,et,eu,ev,bw,bx,by,bz,C,bA,ew,D,ex,ey,bB,bC int32
var ez,eA,bD,bE,bF,bG,eB,eC,eD,bH,bI,bJ,bK,E,bL,eE int32
var F,eF,eG,bM,bN,eH,eI,bO,bP,bQ,bR,eJ,eK,eL,bS,bT int32
var bU,bV,G,bW,eM,H,eN,eO,bX,bY,eP,eQ,bZ,b0,b1,b2 int32
var eR,eS,eT,b3,b4,b5,b6,I,b7,eU,J,eV,eW,b8,b9,eX int32
var eY,ca,cb,cc,cd,eZ,e0,e1,ce,cf,cg,ch,K,ci,e2,L int32
var e3,e4,cj,ck,e5,e6,cl,cm,cn,co,e7,e8,e9,cp,cq,cr int32
var cs,N,ct,fa,O,fb,fc,cu,cv,fd,fe,cw,cx,cy,cz,ff int32
var fg,fh,cA,cB,cC,cD,P,cE,fi,Q,fj,fk,cF,cG,fl,fm int32
var cH,cI,cJ,cK,fn,fo,fp,cL,cM,cN,cO,R,cP,fq,S,fr int32
var fs,cQ,cR,ft,fu,cS,cT,cU,cV,fv,fw,fx,cW,cX,cY,cZ int32
var T,c0,fy,U,fz,fA,c1,c2,fB,fC,c3,c4,c5,c6,fD,fE int32
var fF,c7,c8,c9,da,V,db,fG,W,fH,fI,dc,dd,fJ,fK,de int32
var df,dg,dh,fL,fM,fN,di,dj,dk,dl,X,dm,fO,Y,fP,fQ int32
var dn,do,fR,fS,dp,dq,dr,ds,fT,fU,fV,dt,du,dv,dw,Z int32
var dx,fW,aa,fX,fY,dy,dz,fZ,f0,dA,dB,c int32
ab=0
dC=m.G0
b=dC-32
m.G0=b
ac=int32(*_u8(a,uint32(l0)))
if ac==ab{goto c
}
g=ac
ad=ab
i=l0+1
h:switch ad-1{case 0:goto i
case 1:goto j
default:}
e=base.B2i32(g&255==58)
d:if e!=3{goto k
}
l:switch e{case 0,3:goto c
default:c=0
}
a:m.G0=b+32
return c
c:j=0
if l0==j{k=j
goto e
}
dD=int32(*_u8(a,uint32(l0)))
if dD==0{k=j
goto e
}
ah=1
dE=Fn37997(m,l0+ah)
a=m.M
k=dE+ah
e:dF=0
*_u8(a,uint32(b))=uint8(dF)
h=k
m:ai=int32(*_u8(a,uint32(l0-1+h)))
switch ai-46{case 0:goto n
case 1:goto b
default:}
if ai==92{goto b
}
ao=1
ap=h-ao
if ao<ap{h=ap
goto m
}
b:d=1
aq=8836556
ar=int32(*_i8(a,uint32(b)))
dH=Fn14713(m,ar)
a=m.M
dI=int32(*(*int8)(unsafe.Add(a,_consts[94])))
dJ=Fn14713(m,dI)
a=m.M
if dH==dJ{goto o
}
ax=b
ay=aq
p:dN=int32(*_i8(a,uint32(ax)))
dO=int32(*_i8(a,uint32(ay)))
if dO<dN{goto q
}
az= -1
r:aA=az
s:if aA==0{c=d
goto a
}
aB=8437513
aC=int32(*_i8(a,uint32(b)))
dP=Fn14713(m,aC)
a=m.M
dQ=int32(*(*int8)(unsafe.Add(a,_consts[95])))
dR=Fn14713(m,dQ)
a=m.M
if dP==dR{goto t
}
aI=b
aJ=aB
u:dV=int32(*_i8(a,uint32(aI)))
dW=int32(*_i8(a,uint32(aJ)))
if dW<dV{goto v
}
aK= -1
w:aL=aK
x:if aL==0{c=d
goto a
}
aM=8425735
aN=int32(*_i8(a,uint32(b)))
dX=Fn14713(m,aN)
a=m.M
dY=int32(*(*int8)(unsafe.Add(a,_consts[96])))
dZ=Fn14713(m,dY)
a=m.M
if dX==dZ{goto y
}
aT=b
aU=aM
z:d3=int32(*_i8(a,uint32(aT)))
d4=int32(*_i8(a,uint32(aU)))
if d4<d3{goto A
}
aV= -1
B:aW=aV
C:if aW==0{c=d
goto a
}
aX=8813727
aY=int32(*_i8(a,uint32(b)))
d5=Fn14713(m,aY)
a=m.M
d6=int32(*(*int8)(unsafe.Add(a,_consts[97])))
d7=Fn14713(m,d6)
a=m.M
if d5==d7{goto D
}
a4=b
a5=aX
E:eb=int32(*_i8(a,uint32(a4)))
ec=int32(*_i8(a,uint32(a5)))
if ec<eb{goto F
}
a6= -1
G:a7=a6
H:if a7==0{c=d
goto a
}
a8=8863388
a9=int32(*_i8(a,uint32(b)))
ed=Fn14713(m,a9)
a=m.M
ee=int32(*(*int8)(unsafe.Add(a,_consts[98])))
ef=Fn14713(m,ee)
a=m.M
if ed==ef{goto I
}
bf=b
bg=a8
J:ej=int32(*_i8(a,uint32(bf)))
ek=int32(*_i8(a,uint32(bg)))
if ek<ej{goto K
}
bh= -1
L:bi=bh
M:if bi==0{c=d
goto a
}
bj=8438757
bk=int32(*_i8(a,uint32(b)))
el=Fn14713(m,bk)
a=m.M
em=int32(*(*int8)(unsafe.Add(a,_consts[99])))
en=Fn14713(m,em)
a=m.M
if el==en{goto N
}
bq=b
br=bj
O:er=int32(*_i8(a,uint32(bq)))
es=int32(*_i8(a,uint32(br)))
if es<er{goto P
}
bs= -1
Q:bt=bs
R:if bt==0{c=d
goto a
}
bu=8774801
bv=int32(*_i8(a,uint32(b)))
et=Fn14713(m,bv)
a=m.M
eu=int32(*(*int8)(unsafe.Add(a,_consts[100])))
ev=Fn14713(m,eu)
a=m.M
if et==ev{goto S
}
bB=b
bC=bu
T:ez=int32(*_i8(a,uint32(bB)))
eA=int32(*_i8(a,uint32(bC)))
if eA<ez{goto U
}
bD= -1
V:bE=bD
W:if bE==0{c=d
goto a
}
bF=8438747
bG=int32(*_i8(a,uint32(b)))
eB=Fn14713(m,bG)
a=m.M
eC=int32(*(*int8)(unsafe.Add(a,_consts[101])))
eD=Fn14713(m,eC)
a=m.M
if eB==eD{goto X
}
bM=b
bN=bF
Y:eH=int32(*_i8(a,uint32(bM)))
eI=int32(*_i8(a,uint32(bN)))
if eI<eH{goto Z
}
bO= -1
aa:bP=bO
ab:if bP==0{c=d
goto a
}
bQ=9150700
bR=int32(*_i8(a,uint32(b)))
eJ=Fn14713(m,bR)
a=m.M
eK=int32(*(*int8)(unsafe.Add(a,_consts[102])))
eL=Fn14713(m,eK)
a=m.M
if eJ==eL{goto ac
}
bX=b
bY=bQ
ad:eP=int32(*_i8(a,uint32(bX)))
eQ=int32(*_i8(a,uint32(bY)))
if eQ<eP{goto ae
}
bZ= -1
af:b0=bZ
ag:if b0==0{c=d
goto a
}
b1=8925411
b2=int32(*_i8(a,uint32(b)))
eR=Fn14713(m,b2)
a=m.M
eS=int32(*(*int8)(unsafe.Add(a,_consts[103])))
eT=Fn14713(m,eS)
a=m.M
if eR==eT{goto ah
}
b8=b
b9=b1
ai:eX=int32(*_i8(a,uint32(b8)))
eY=int32(*_i8(a,uint32(b9)))
if eY<eX{goto aj
}
ca= -1
ak:cb=ca
al:if cb==0{c=d
goto a
}
cc=8861458
cd=int32(*_i8(a,uint32(b)))
eZ=Fn14713(m,cd)
a=m.M
e0=int32(*(*int8)(unsafe.Add(a,_consts[104])))
e1=Fn14713(m,e0)
a=m.M
if eZ==e1{goto am
}
cj=b
ck=cc
an:e5=int32(*_i8(a,uint32(cj)))
e6=int32(*_i8(a,uint32(ck)))
if e6<e5{goto ao
}
cl= -1
ap:cm=cl
aq:if cm==0{c=d
goto a
}
cn=8781140
co=int32(*_i8(a,uint32(b)))
e7=Fn14713(m,co)
a=m.M
e8=int32(*(*int8)(unsafe.Add(a,_consts[105])))
e9=Fn14713(m,e8)
a=m.M
if e7==e9{goto ar
}
cu=b
cv=cn
as:fd=int32(*_i8(a,uint32(cu)))
fe=int32(*_i8(a,uint32(cv)))
if fe<fd{goto at
}
cw= -1
au:cx=cw
av:if cx==0{c=d
goto a
}
cy=8816671
cz=int32(*_i8(a,uint32(b)))
ff=Fn14713(m,cz)
a=m.M
fg=int32(*(*int8)(unsafe.Add(a,_consts[106])))
fh=Fn14713(m,fg)
a=m.M
if ff==fh{goto aw
}
cF=b
cG=cy
ax:fl=int32(*_i8(a,uint32(cF)))
fm=int32(*_i8(a,uint32(cG)))
if fm<fl{goto ay
}
cH= -1
az:cI=cH
aA:if cI==0{c=d
goto a
}
cJ=8796992
cK=int32(*_i8(a,uint32(b)))
fn=Fn14713(m,cK)
a=m.M
fo=int32(*(*int8)(unsafe.Add(a,_consts[107])))
fp=Fn14713(m,fo)
a=m.M
if fn==fp{goto aB
}
cQ=b
cR=cJ
aC:ft=int32(*_i8(a,uint32(cQ)))
fu=int32(*_i8(a,uint32(cR)))
if fu<ft{goto aD
}
cS= -1
aE:cT=cS
aF:if cT==0{c=d
goto a
}
cU=8863327
cV=int32(*_i8(a,uint32(b)))
fv=Fn14713(m,cV)
a=m.M
fw=int32(*(*int8)(unsafe.Add(a,_consts[108])))
fx=Fn14713(m,fw)
a=m.M
if fv==fx{goto aG
}
c1=b
c2=cU
aH:fB=int32(*_i8(a,uint32(c1)))
fC=int32(*_i8(a,uint32(c2)))
if fC<fB{goto aI
}
c3= -1
aJ:c4=c3
aK:if c4==0{c=d
goto a
}
c5=8769000
c6=int32(*_i8(a,uint32(b)))
fD=Fn14713(m,c6)
a=m.M
fE=int32(*(*int8)(unsafe.Add(a,_consts[109])))
fF=Fn14713(m,fE)
a=m.M
if fD==fF{goto aL
}
dc=b
dd=c5
aM:fJ=int32(*_i8(a,uint32(dc)))
fK=int32(*_i8(a,uint32(dd)))
if fK<fJ{goto aN
}
de= -1
aO:df=de
aP:if df==0{c=d
goto a
}
dg=9151082
dh=int32(*_i8(a,uint32(b)))
fL=Fn14713(m,dh)
a=m.M
fM=int32(*(*int8)(unsafe.Add(a,_consts[110])))
fN=Fn14713(m,fM)
a=m.M
if fL==fN{goto aQ
}
dn=b
do=dg
aR:fR=int32(*_i8(a,uint32(dn)))
fS=int32(*_i8(a,uint32(do)))
if fS<fR{goto aS
}
dp= -1
aT:dq=dp
aU:if dq==0{c=d
goto a
}
dr=8437878
ds=int32(*_i8(a,uint32(b)))
fT=Fn14713(m,ds)
a=m.M
fU=int32(*(*int8)(unsafe.Add(a,_consts[111])))
fV=Fn14713(m,fU)
a=m.M
if fT==fV{goto aV
}
dy=b
dz=dr
aW:fZ=int32(*_i8(a,uint32(dy)))
f0=int32(*_i8(a,uint32(dz)))
if f0<fZ{goto aX
}
dA= -1
aY:dB=dA
aZ:c=base.B2i32(dB==0)
goto a
j:if g&255==47{goto a0
}
af=3
a1:e=af
goto d
i:if g&255==47{goto a2
}
ae=1
a3:e=ae
goto d
a2:ae=2
goto a3
a0:af=1
goto a1
k:ag=int32(*_u8(a,uint32(i)))
if ag&255!=0{g=ag
ad=e
i=i+1
goto h
}
goto l
n:l=l0+h-1
if b==0{goto f
}
if l==0{goto f
}
aj=int32(*_u8(a,uint32(l)))
if aj==0{p=b
goto g
}
f=b
n=l+1
ak=aj
al=19
a4: *_u8(a,uint32(f))=uint8(ak)
am=int32(*_u8(a,uint32(n)))
if am==0{goto a5
}
o=1
an=al-o
if an!=0{f=f+o
n=n+o
ak=am
al=an
goto a4
}
p=f+1
g:dG=0
*_u8(a,uint32(p))=uint8(dG)
f:goto b
a5:p=f+1
goto g
o:as=b
at=aq
au=ar
a6:if au&255==0{goto a7
}
av=1
q=as+av
aw=int32(*_i8(a,uint32(q)))
dK=Fn14713(m,aw)
a=m.M
r=at+av
dL=int32(*_i8(a,uint32(r)))
dM=Fn14713(m,dL)
a=m.M
if dK==dM{as=q
at=r
au=aw
goto a6
}
ax=q
ay=r
goto p
a7:aA=0
goto s
q:az=1
goto r
t:aD=b
aE=aB
aF=aC
a8:if aF&255==0{goto a9
}
aG=1
s=aD+aG
aH=int32(*_i8(a,uint32(s)))
dS=Fn14713(m,aH)
a=m.M
t=aE+aG
dT=int32(*_i8(a,uint32(t)))
dU=Fn14713(m,dT)
a=m.M
if dS==dU{aD=s
aE=t
aF=aH
goto a8
}
aI=s
aJ=t
goto u
a9:aL=0
goto x
v:aK=1
goto w
y:aO=b
aP=aM
aQ=aN
ba:if aQ&255==0{goto bb
}
aR=1
u=aO+aR
aS=int32(*_i8(a,uint32(u)))
d0=Fn14713(m,aS)
a=m.M
v=aP+aR
d1=int32(*_i8(a,uint32(v)))
d2=Fn14713(m,d1)
a=m.M
if d0==d2{aO=u
aP=v
aQ=aS
goto ba
}
aT=u
aU=v
goto z
bb:aW=0
goto C
A:aV=1
goto B
D:aZ=b
a0=aX
a1=aY
bc:if a1&255==0{goto bd
}
a2=1
w=aZ+a2
a3=int32(*_i8(a,uint32(w)))
d8=Fn14713(m,a3)
a=m.M
x=a0+a2
d9=int32(*_i8(a,uint32(x)))
ea=Fn14713(m,d9)
a=m.M
if d8==ea{aZ=w
a0=x
a1=a3
goto bc
}
a4=w
a5=x
goto E
bd:a7=0
goto H
F:a6=1
goto G
I:ba=b
bb=a8
bc=a9
be:if bc&255==0{goto bf
}
bd=1
y=ba+bd
be=int32(*_i8(a,uint32(y)))
eg=Fn14713(m,be)
a=m.M
z=bb+bd
eh=int32(*_i8(a,uint32(z)))
ei=Fn14713(m,eh)
a=m.M
if eg==ei{ba=y
bb=z
bc=be
goto be
}
bf=y
bg=z
goto J
bf:bi=0
goto M
K:bh=1
goto L
N:bl=b
bm=bj
bn=bk
bg:if bn&255==0{goto bh
}
bo=1
A=bl+bo
bp=int32(*_i8(a,uint32(A)))
eo=Fn14713(m,bp)
a=m.M
B=bm+bo
ep=int32(*_i8(a,uint32(B)))
eq=Fn14713(m,ep)
a=m.M
if eo==eq{bl=A
bm=B
bn=bp
goto bg
}
bq=A
br=B
goto O
bh:bt=0
goto R
P:bs=1
goto Q
S:bw=b
bx=bu
by=bv
bi:if by&255==0{goto bj
}
bz=1
C=bw+bz
bA=int32(*_i8(a,uint32(C)))
ew=Fn14713(m,bA)
a=m.M
D=bx+bz
ex=int32(*_i8(a,uint32(D)))
ey=Fn14713(m,ex)
a=m.M
if ew==ey{bw=C
bx=D
by=bA
goto bi
}
bB=C
bC=D
goto T
bj:bE=0
goto W
U:bD=1
goto V
X:bH=b
bI=bF
bJ=bG
bk:if bJ&255==0{goto bl
}
bK=1
E=bH+bK
bL=int32(*_i8(a,uint32(E)))
eE=Fn14713(m,bL)
a=m.M
F=bI+bK
eF=int32(*_i8(a,uint32(F)))
eG=Fn14713(m,eF)
a=m.M
if eE==eG{bH=E
bI=F
bJ=bL
goto bk
}
bM=E
bN=F
goto Y
bl:bP=0
goto ab
Z:bO=1
goto aa
ac:bS=b
bT=bQ
bU=bR
bm:if bU&255==0{goto bn
}
bV=1
G=bS+bV
bW=int32(*_i8(a,uint32(G)))
eM=Fn14713(m,bW)
a=m.M
H=bT+bV
eN=int32(*_i8(a,uint32(H)))
eO=Fn14713(m,eN)
a=m.M
if eM==eO{bS=G
bT=H
bU=bW
goto bm
}
bX=G
bY=H
goto ad
bn:b0=0
goto ag
ae:bZ=1
goto af
ah:b3=b
b4=b1
b5=b2
bo:if b5&255==0{goto bp
}
b6=1
I=b3+b6
b7=int32(*_i8(a,uint32(I)))
eU=Fn14713(m,b7)
a=m.M
J=b4+b6
eV=int32(*_i8(a,uint32(J)))
eW=Fn14713(m,eV)
a=m.M
if eU==eW{b3=I
b4=J
b5=b7
goto bo
}
b8=I
b9=J
goto ai
bp:cb=0
goto al
aj:ca=1
goto ak
am:ce=b
cf=cc
cg=cd
bq:if cg&255==0{goto br
}
ch=1
K=ce+ch
ci=int32(*_i8(a,uint32(K)))
e2=Fn14713(m,ci)
a=m.M
L=cf+ch
e3=int32(*_i8(a,uint32(L)))
e4=Fn14713(m,e3)
a=m.M
if e2==e4{ce=K
cf=L
cg=ci
goto bq
}
cj=K
ck=L
goto an
br:cm=0
goto aq
ao:cl=1
goto ap
ar:cp=b
cq=cn
cr=co
bs:if cr&255==0{goto bt
}
cs=1
N=cp+cs
ct=int32(*_i8(a,uint32(N)))
fa=Fn14713(m,ct)
a=m.M
O=cq+cs
fb=int32(*_i8(a,uint32(O)))
fc=Fn14713(m,fb)
a=m.M
if fa==fc{cp=N
cq=O
cr=ct
goto bs
}
cu=N
cv=O
goto as
bt:cx=0
goto av
at:cw=1
goto au
aw:cA=b
cB=cy
cC=cz
bu:if cC&255==0{goto bv
}
cD=1
P=cA+cD
cE=int32(*_i8(a,uint32(P)))
fi=Fn14713(m,cE)
a=m.M
Q=cB+cD
fj=int32(*_i8(a,uint32(Q)))
fk=Fn14713(m,fj)
a=m.M
if fi==fk{cA=P
cB=Q
cC=cE
goto bu
}
cF=P
cG=Q
goto ax
bv:cI=0
goto aA
ay:cH=1
goto az
aB:cL=b
cM=cJ
cN=cK
bw:if cN&255==0{goto bx
}
cO=1
R=cL+cO
cP=int32(*_i8(a,uint32(R)))
fq=Fn14713(m,cP)
a=m.M
S=cM+cO
fr=int32(*_i8(a,uint32(S)))
fs=Fn14713(m,fr)
a=m.M
if fq==fs{cL=R
cM=S
cN=cP
goto bw
}
cQ=R
cR=S
goto aC
bx:cT=0
goto aF
aD:cS=1
goto aE
aG:cW=b
cX=cU
cY=cV
by:if cY&255==0{goto bz
}
cZ=1
T=cW+cZ
c0=int32(*_i8(a,uint32(T)))
fy=Fn14713(m,c0)
a=m.M
U=cX+cZ
fz=int32(*_i8(a,uint32(U)))
fA=Fn14713(m,fz)
a=m.M
if fy==fA{cW=T
cX=U
cY=c0
goto by
}
c1=T
c2=U
goto aH
bz:c4=0
goto aK
aI:c3=1
goto aJ
aL:c7=b
c8=c5
c9=c6
bA:if c9&255==0{goto bB
}
da=1
V=c7+da
db=int32(*_i8(a,uint32(V)))
fG=Fn14713(m,db)
a=m.M
W=c8+da
fH=int32(*_i8(a,uint32(W)))
fI=Fn14713(m,fH)
a=m.M
if fG==fI{c7=V
c8=W
c9=db
goto bA
}
dc=V
dd=W
goto aM
bB:df=0
goto aP
aN:de=1
goto aO
aQ:di=b
dj=dg
dk=dh
bC:if dk&255==0{goto bD
}
dl=1
X=di+dl
dm=int32(*_i8(a,uint32(X)))
fO=Fn14713(m,dm)
a=m.M
Y=dj+dl
fP=int32(*_i8(a,uint32(Y)))
fQ=Fn14713(m,fP)
a=m.M
if fO==fQ{di=X
dj=Y
dk=dm
goto bC
}
dn=X
do=Y
goto aR
bD:dq=0
goto aU
aS:dp=1
goto aT
aV:dt=b
du=dr
dv=ds
bE:if dv&255==0{goto bF
}
dw=1
Z=dt+dw
dx=int32(*_i8(a,uint32(Z)))
fW=Fn14713(m,dx)
a=m.M
aa=du+dw
fX=int32(*_i8(a,uint32(aa)))
fY=Fn14713(m,fX)
a=m.M
if fW==fY{dt=Z
du=aa
dv=dx
goto bE
}
dy=Z
dz=aa
goto aW
bF:dB=0
goto aZ
aX:dA=1
goto aY
}
func Fn15014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,z,h,i,j,A,k,B,C,l,n,D,o,f,e int32
var p,q,E,r,F,G,s,H,g,I,t,c,J,u,K,v int32
var L,w,N,x,y,O,P,Q,R,S int32
b=l2
d= *_i32(a,uint32(l0)+uint32(_consts[112]))
if 14<=d{z=int32(*_u16(a,uint32(l0)+uint32(_consts[113])))
h=int32(int64(z)|int64(l3<<(uint(d)%32)))
*_u16(a,uint32(l0)+uint32(_consts[113]))=uint16(h)
i= *_i32(a,uint32(l0)+20)
j=1
*_i32(a,uint32(l0)+20)=i+j
A= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(i+A))=uint8(h)
k= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=k+j
B= *_i32(a,uint32(l0)+8)
C=int32(*_u8(a,uint32(l0)+uint32(_consts[114])))
*_u8(a,uint32(k+B))=uint8(C)
l= *_i32(a,uint32(l0)+uint32(_consts[112]))
n=int32(uint32(l3&65535)>>(uint(16-l)%32))
*_u16(a,uint32(l0)+uint32(_consts[113]))=uint16(n)
f=n
e=l-13
}else{D=int32(*_u16(a,uint32(l0)+uint32(_consts[113])))
o=int32(int64(D)|int64(l3<<(uint(d)%32)))
*_u16(a,uint32(l0)+uint32(_consts[113]))=uint16(o)
f=o
e=d+3
}
*_i32(a,uint32(l0)+uint32(_consts[112]))=e
if 9<=e{p= *_i32(a,uint32(l0)+20)
q=1
*_i32(a,uint32(l0)+20)=p+q
E= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(p+E))=uint8(f)
r= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=r+q
F= *_i32(a,uint32(l0)+8)
G=int32(*_u8(a,uint32(l0)+uint32(_consts[114])))
*_u8(a,uint32(r+F))=uint8(G)
}else{if e<=0{}else{s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=s+1
H= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(s+H))=uint8(f)
}
}
g=0
*_u16(a,uint32(l0)+uint32(_consts[113]))=uint16(g)
I= *_i32(a,uint32(l0)+uint32(_consts[112]))
*_i32(a,uint32(l0)+uint32(_consts[112]))=g
t= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=t+c
*_i32(a,uint32(l0)+uint32(_consts[115]))=(I-c)&7+c
J= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(t+J))=uint8(b)
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=u+c
K= *_i32(a,uint32(l0)+8)
v=8
L=int32(uint32(b)>>(uint(v)%32))
*_u8(a,uint32(u+K))=uint8(L)
w= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=w+c
N= *_i32(a,uint32(l0)+8)
x=b^65535
*_u8(a,uint32(w+N))=uint8(x)
y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=y+c
O= *_i32(a,uint32(l0)+8)
P=int32(uint32(x)>>(uint(v)%32))
*_u8(a,uint32(y+O))=uint8(P)
if b==g{}else{if b==0{}else{Q= *_i32(a,uint32(l0)+8)
R= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,Q+R,l1,b)
}
}
S= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=S+b
return
}
func Fn15507(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,af,o,d,ag,J,x,y,K,ah,L,p,ai,N,z,A int32
var B,O,aj,P,q,C,Q,D,E,R,ak,S,r,s,T,al int32
var am,an,U,V,W,ao,F,ap,X,aq,t,Y,Z,aa,ar,as int32
var c,u,at,g,ab,h,G,i,au,v,av,aw,ac,ax,ay,az int32
var aA,e,H,ad,j,I,k,aB,w,aC,aD,ae,aE,aF,aG,aH int32
var l,n,aI,aJ,aK,aL,b int32
f=0
af=m.G0
o=af+ -64
m.G0=o
if l2==f{b=f
goto a
}
d= *_i32(a,uint32(l2)+8)
if d==0{b=f
goto a
}
if l0==0{goto j
}
ag= *_i32(a,uint32(l0)+4)
if ag!=13{goto j
}
J=9021539
if J==d{goto q
}
if d==0{goto r
}
x=J
y=d
s:K=int32(*_u8(a,uint32(x)))
ah=int32(*_u8(a,uint32(y)))
if K!=ah{goto t
}
L=1
if K!=0{x=x+L
y=y+L
goto s
}
p=1
f:if p!=0{goto k
}
if l1==0{b=f
goto a
}
ai= *_i32(a,uint32(l1)+4)
if ai!=1{b=f
goto a
}
N=8939413
z= *_i32(a,uint32(l2)+8)
if N==z{goto u
}
if z==0{goto v
}
A=N
B=z
w:O=int32(*_u8(a,uint32(A)))
aj=int32(*_u8(a,uint32(B)))
if O!=aj{goto x
}
P=1
if O!=0{A=A+P
B=B+P
goto w
}
q=1
g:if q==0{goto b
}
C= *_i32(a,uint32(l1)+8)
Q=9154951
if C==Q{goto y
}
if C==0{goto z
}
D=C
E=Q
A:R=int32(*_u8(a,uint32(D)))
ak=int32(*_u8(a,uint32(E)))
if R!=ak{goto B
}
S=1
if R!=0{D=D+S
E=E+S
goto A
}
r=1
h:if r==0{goto b
}
k:b=1
a:m.G0=o- -64
return b
b:b=0
goto a
j:s= *_i32(a,uint32(l2)+36)
if s==0{goto c
}
T= *_i32(a,uint32(s)+12)
if T==0{goto c
}
al=int32(*_u8(a,uint32(d)))
if al!=105{goto c
}
am=int32(*_u8(a,uint32(d)+1))
if am!=100{goto c
}
an=int32(*_u8(a,uint32(d)+2))
if an!=0{goto c
}
U=Fn37990(m,T,8792038)
a=m.M
V=0
W=base.B2i32(U==V)
if l0==V{b=W
goto a
}
if U!=0{goto l
}
b=W
goto a
q:p=1
goto f
r:p=0
goto f
t:p=0
goto f
u:q=1
goto g
v:q=0
goto g
x:q=0
goto g
y:r=1
goto h
z:r=0
goto h
B:r=0
goto h
l:ao= *_i32(a,uint32(l0)+44)
if ao==0{goto C
}
if l1==0{goto b
}
D:X=0
aq= *_i32(a,uint32(l1)+4)
if aq!=1{b=X
goto a
}
t= *_i32(a,uint32(l1)+8)
if t==0{b=X
goto a
}
Y= *_i32(a,uint32(l1)+36)
if Y==0{c=t
u=s
goto m
}
Z= *_i32(a,uint32(Y)+12)
if Z==0{c=t
u=s
goto m
}
aa=Fn15346(m,t,Z,o,50)
a=m.M
ar=m.ExcPending
if ar!=0{goto n
}
if aa==0{goto E
}
as= *_i32(a,uint32(l2)+36)
c=aa
u=as
m:if u!=0{goto F
}
g=0
G:ab= *_i32(a,uint32(l0)+44)
if ab==0{goto o
}
h= *_i32(a,uint32(ab)+44)
if h==0{goto o
}
G= *_i32(a,uint32(l2)+8)
i=0
au=m.G0
v=au-16
m.G0=v
if h==i{e=i
goto d
}
if G==0{e=i
goto d
}
av= *_i32(a,uint32(h)+4)
if av==0{e=i
goto d
}
aw= *_i32(a,uint32(h)+16)
ac=0
ax=Fn15169(m,aw,G,g,c,ac)
a=m.M
ay=Fn15170(m,h,G,g,c,ax,v+12)
a=m.M
az= *_i32(a,uint32(v)+12)
if az==ac{e=i
goto d
}
aA= *_i32(a,uint32(ay)+16)
e=aA
d:m.G0=v+16
if e!=0{n=e
goto i
}
o:H=0
ad= *_i32(a,uint32(l0)+48)
if ad==H{n=H
goto i
}
j= *_i32(a,uint32(ad)+44)
if j==0{n=H
goto i
}
I= *_i32(a,uint32(l2)+8)
k=0
aB=m.G0
w=aB-16
m.G0=w
if j==k{l=k
goto e
}
if I==0{l=k
goto e
}
aC= *_i32(a,uint32(j)+4)
if aC==0{l=k
goto e
}
aD= *_i32(a,uint32(j)+16)
ae=0
aE=Fn15169(m,aD,I,g,c,ae)
a=m.M
aF=Fn15170(m,j,I,g,c,aE,w+12)
a=m.M
aG= *_i32(a,uint32(w)+12)
if aG==ae{l=k
goto e
}
aH= *_i32(a,uint32(aF)+16)
l=aH
e:m.G0=w+16
n=l
i:if c==o{goto p
}
aI= *_i32(a,uint32(l1)+8)
if c==aI{goto p
}
aJ= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[aJ].(func(*base.Module,int32))(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto n
}
p:if n==0{goto b
}
aL= *_i32(a,uint32(n)+40)
if aL!=2{goto b
}
goto k
c:if l0==0{goto b
}
goto l
C:F=0
if l1==F{b=F
goto a
}
ap= *_i32(a,uint32(l0)+48)
if ap==0{b=F
goto a
}
goto D
n:return 0
E:b= -1
goto a
F:at= *_i32(a,uint32(u)+12)
g=at
goto G
}
func Fn16006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,v,b,J,i,w,j,k,x,K,y,f,z,A,L int32
var N,O,l,P,g,Q,R,S,c,h,B,n,o,C,D,p int32
var q,r,E,d,F,s,G,T,H,U,I,V,W,X,Y,Z int32
var aa,e int32
t=0
u=1
v= *_i32(a,uint32(l1)+44)
if v==t{e=u
goto b
}
b=v
e:J= *_i32(a,uint32(b)+36)
if J==0{goto f
}
g:z= *_i32(a,uint32(b)+24)
if z!=0{b=z
goto e
}
e=u
b:return e
h:A=Fn15408(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if A==0{goto i
}
l=A
j:P= *_i32(a,uint32(l0)+80)
g=Fn15102(m,P,l,-1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[R].(func(*base.Module,int32))(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if g!=0{goto k
}
*_i32(a,uint32(l0)+16)=2
W= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=W+1
X= *_i32(a,uint32(l0)+24)
Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(l0)+4)
Fn15147(m,X,Y,Z,16,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return 1
f:i= *_i32(a,uint32(b)+8)
w=8549618
if i==w{goto l
}
if i==0{goto m
}
j=i
k=w
n:x=int32(*_u8(a,uint32(j)))
K=int32(*_u8(a,uint32(k)))
if x!=K{goto o
}
y=1
if x!=0{j=j+y
k=k+y
goto n
}
f=1
c:if f!=0{goto h
}
goto g
l:f=1
goto c
m:f=0
goto c
o:f=0
goto c
a:return 0
i:N=Fn15578(m,9844351)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=N
goto j
k:c=g
p:h=int32(*_u8(a,uint32(c)))
switch h{case 0:goto q
default:case 9,10,13,32:goto r
}
if uint32((h-48)&255)<=9{goto s
}
E=c
d=0
F=h
t:s=E+1
G=F
u:switch G{case 0:goto v
default:case 9,10,13,32:goto w
}
d:H=0
Fn15914(m,l0,3037,b,H,l3,g,H)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
x:e=1
goto b
r:c=c+1
goto p
q:I=0
Fn15914(m,l0,3037,b,I,l3,g,I)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto x
s:B=c
n=h
o=t
y:if o<=214748364{goto z
}
p=2147483647
A:q=B+1
r=int32(*_u8(a,uint32(q)))
if uint32((r-48)&255)<10{B=q
n=r
o=p
goto y
}
E=q
d=p
F=r
goto t
z:C=o*10
if-2147483601-n<C{goto B
}
D=n+C-48
C:p=D
goto A
B:D=2147483647
goto C
v:if d<0{goto d
}
if l2== -1{e=d
goto b
}
if d<=l2{e=d
goto b
}
goto d
w:T=int32(*_u8(a,uint32(s)))
s=s+1
G=T
goto u
}
func Fn16105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,D,g,c,E,p,n,o,F,G,q,H,r,s,t,u int32
var I,d,J,K,v,L,N,j,O,k,P,w,Q,x,y,R int32
var S,z,T,l,U,h,V,W,e,X,Y,A,Z,aa,f,ab int32
var ac,ad,ae,af,ag,ah,ai,B,aj,ak,al,C,am,an,b int32
_,_,_,_=J,X,ab,ag
i=0
D=m.G0
g=D-48
m.G0=g
c= -1
if l0==i{b=c
goto a
}
if l1==0{b=c
goto a
}
E=int32(*_u8(a,uint32(l1)))
if E==0{b=c
goto a
}
p=8792038
if l1!=p{goto e
}
f:t=0
g:u=t
h:if u==0{goto i
}
v= *_i32(a,uint32(l0)+4)
if v==0{goto j
}
L= *_i32(a,uint32(v))
N= *_i32(a,uint32(L))
j=N
k:if j==0{l=i
goto c
}
if j==0{goto l
}
O= *_i32(a,uint32(j)+8)
k=O
m:if k==0{l=i
goto c
}
P= *_i32(a,uint32(k)+4)
switch P{case 0,3,7:l=i
goto c
case 1:x=i
goto d
case 2:goto n
case 4,5:goto o
default:b=c
}
a:m.G0=g+48
return b
e:if l1==0{goto p
}
n=l1
o=p
q:F=int32(*_u8(a,uint32(n)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[117])))
q=int32(*_u8(a,uint32(o)))
H=int32(*_u8(a,uint32(q)+uint32(_consts[117])))
r=G-H
if r!=0{t=r
goto g
}
s=1
if q!=0{n=n+s
o=o+s
goto q
}
goto f
p:u= -1
goto h
i:I= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g))=9832457
d=0
J=Fn15158(m,d,d,d,I,d,25,1,3,d,d,d,d,d,8635152,g)
a=m.M
K=m.ExcPending
if K==0{b=c
goto a
}
b:return 0
o:Fn16086(m,l0,1,9833165)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
b=c
goto a
c:U= *(*int32)(unsafe.Add(a,_consts[118]))
h=m.T0[U].(func(*base.Module,int32)int32)(m,8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if h==0{goto r
}
A=Fn15578(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(h))=A
if A==0{goto s
}
*_i32(a,uint32(h)+4)=4
af= *_i32(a,uint32(l0)+4)
ag=Fn15480(m,af,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(l0))
B=Fn15573(m,ai,9335456)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if B<0{b=c
goto a
}
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(h))
C=Fn15573(m,ak,al)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if C<0{b=c
goto a
}
b=B+l+C
goto a
j:j=0
goto k
l:k=0
goto m
d:y=Fn16093(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if y<0{b=c
goto a
}
S= *_i32(a,uint32(l0))
z=Fn15573(m,S,9358281)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if z<0{b=c
goto a
}
*_i32(a,uint32(k)+4)=3
l=y+x+z
goto c
n:w=Fn16102(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if w<0{b=c
goto a
}
x=w
goto d
r:W= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g)+16)=9830663
e=0
X=Fn15158(m,e,e,e,W,e,25,2,3,e,e,e,e,e,8635152,g+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
b=c
goto a
s:aa= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g)+32)=9830663
f=0
ab=Fn15158(m,f,f,f,aa,f,25,2,3,f,f,f,f,f,8635152,g+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ad].(func(*base.Module,int32))(m,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=c
goto a
}
func Fn16159(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,J,K,k,l,h,t,L,i,N,O,n,o,p,q int32
var u,P,v,g,Q,e,w,x,f,y,z,A,B,r,R,S int32
var C,T,U,V,W,b,X,D,E,Y,Z,aa,F,G,ab,ac int32
var ad,ae,af,ag,H,I,ah,c int32
var s int64
j=0
d= -1
if l1==j{c=d
goto a
}
if l0==0{c=d
goto a
}
if l2==0{c=d
goto a
}
J= *_i32(a,uint32(l2)+4)
if J!=18{c=d
goto a
}
K= *_i32(a,uint32(l1)+4)
if K!=1{c=d
goto a
}
k= *_i32(a,uint32(l0))
if 0<k{goto i
}
x=k
j:f= *_i32(a,uint32(l0)+4)
if f<=x{goto k
}
l:U= *_i32(a,uint32(l2)+4)
if U!=18{c=d
goto a
}
V= *_i32(a,uint32(l1)+4)
if V==18{goto m
}
W= *(*int32)(unsafe.Add(a,_consts[118]))
b=m.T0[W].(func(*base.Module,int32)int32)(m,24)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if b==0{c=d
goto a
}
s=0
*_i64(a,uint32(b))=s
*_i64(a,uint32(b)+16)=s
*_i64(a,uint32(b)+8)=s
*_i32(a,uint32(b)+4)=18
D= *_i32(a,uint32(l2)+8)
if D==0{goto e
}
E=Fn15578(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(b)+8)=E
if E!=0{goto e
}
Z= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
return-1
a:return c
f:c=0
goto a
i:l=j
h=k
t=j
n:L= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(L+l))
if i==0{e=h
goto d
}
N= *_i32(a,uint32(i)+4)
if N!=18{e=h
goto d
}
O= *_i32(a,uint32(i))
if O!=l1{e=h
goto d
}
n= *_i32(a,uint32(l2)+12)
o= *_i32(a,uint32(i)+12)
if n==o{goto o
}
if n==0{goto p
}
if o==0{goto q
}
p=n
q=o
r:u=int32(*_u8(a,uint32(p)))
P=int32(*_u8(a,uint32(q)))
if u!=P{goto s
}
v=1
if u!=0{p=p+v
q=q+v
goto r
}
g=1
c:if g!=0{goto f
}
Q= *_i32(a,uint32(l0))
e=Q
d:w=t+1
if w<e{l=l+4
h=e
t=w
goto n
}
x=e
goto j
o:g=1
goto c
p:g=0
goto c
q:g=0
goto c
s:g=0
goto c
k:if f<=0{goto t
}
if 9999999<uint32(f){c=d
goto a
}
y=10000000
z=1
A=int32(uint32(f+z)>>(uint(z)%32))
if uint32(y-A)<uint32(f){goto u
}
B=A+f
v:r=B
w:R= *_i32(a,uint32(l0)+8)
S= *(*int32)(unsafe.Add(a,_consts[119]))
C=m.T0[S].(func(*base.Module,int32,int32)int32)(m,R,r<<2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if C==0{c=d
goto a
}
*_i32(a,uint32(l0)+8)=C
*_i32(a,uint32(l0)+4)=r
goto l
t:r=10
goto w
u:B=y
goto v
b:return 0
g:I= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=I+1
ah= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ah+I<<2))=H
goto f
m:H=l2
goto g
e:F= *_i32(a,uint32(l2)+12)
if F==0{goto h
}
G=Fn15578(m,F)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(b)+12)=G
if G!=0{goto h
}
ac= *_i32(a,uint32(b)+8)
ad= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ad].(func(*base.Module,int32))(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[af].(func(*base.Module,int32))(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
return-1
h: *_i32(a,uint32(b))=l1
H=b
goto g
}
func Fn16342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,u,v,j,b,k,c,f,d,w,x,y,h,z,l int32
var A,i,n,o,B,p,C,q,D,E,F,G,H,I,J,r int32
var K,L,N,O,P,g,e,Q,R,S,T int32
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l0)+608)
j= *_i32(a,uint32(v)+16)
if j&456!=0{goto f
}
r= *_i32(a,uint32(l0)+1896)
K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(K)+116)
N= *_i32(a,uint32(L)+4)
O=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,r+72,l1,l2,r+4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=base.B2i32(O!=0)
e=l2
b:if l1==0{goto d
}
if l3!=0{goto g
}
Fn18832(m,l1,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d:S= *_i32(a,uint32(l0)+60)
if S==0{goto h
}
i:T=m.G0
m.G0=T+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:b= *_i32(a,uint32(l0)+712)
k=j&8
if k!=0{goto j
}
c=l2
k:f=b+c+4
d=Fn18826(m,f,9134262,5310)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto l
}
l=8
A=c<<(uint(l)%32)|int32(uint32(c&65280)>>(uint(l)%32))
*_u16(a,uint32(d))=uint16(A)
i=d+2
if k!=0{goto m
}
if l2==0{goto c
}
base.MemoryCopy(m,i,l1,l2)
c:n=c+i
o=8
B=b<<(uint(o)%32)|int32(uint32(b&65280)>>(uint(o)%32))
*_u16(a,uint32(n))=uint16(B)
p= *_i32(a,uint32(l0)+708)
if b!=0{goto n
}
o:Fn18831(m,p,b,9134262,5325)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(l0)+708)=0
q= *_i32(a,uint32(l0)+1896)
D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D)+116)
F= *_i32(a,uint32(E)+4)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q+72,d,f,q+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto p
}
Fn18831(m,d,f,9134262,5335)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=1
e=c
goto b
j:c=b
goto k
a:return 0
l:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9134262,5312,8510491)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn16899(m,l0,80,524303,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=h
e=c
goto b
m:if b==0{goto c
}
base.MemoryFill(m,i,int32(0),b)
goto c
n:base.MemoryCopy(m,n+2,p,b)
goto o
p:Fn18831(m,d,f,9134262,5331)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=0
e=c
goto b
g:Fn18831(m,l1,e,9134262,5354)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
h: *_i64(a,uint32(l0)+700)=0
goto i
}
func Fn16916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,g,t,u,h,i,v,w,x,y,j,z,A,B int32
var C,D,E,k,F,G,H,I,e,J,K,L,N,O,l,P int32
var Q,R,c,n,o,S,p,T,U,V,W,X,Y,Z,aa,ab int32
var ac,f,ad,b,d,ae int32
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
g= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(g)+116)
u=int32(*_u8(a,uint32(t)+40))
if u&8!=0{goto c
}
h= *_i32(a,uint32(g))
if h<772{goto c
}
if h==65536{goto c
}
i= *_i32(a,uint32(l0)+2624)
if i==0{goto h
}
A= *_i32(a,uint32(l0)+2628)
B=Fn18873(m,l1,i,A,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto c
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121391,4241,8897377)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
d:ae=m.G0
m.G0=ae+32
return d
g:base.Wasm_trap_unreachable()
for{}
c:G= *_i32(a,uint32(l0)+644)
if G!=2{goto i
}
e=0
j:J=int32(*_u8(a,uint32(l0)+2280))
switch J{case 0:goto k
default:case 2:goto l
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121391,4261,8897377)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=0
Fn16899(m,l0,80,786691,l,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=0
goto d
h:v=Fn18870(m,l1,0,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto c
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121391,4237,8897377)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
z=m.ExcPending
if z==0{d=0
goto d
}
a:return 0
i:H= *_i32(a,uint32(l0)+1784)
I= *_i32(a,uint32(H))
e=I
goto j
b:d=b
goto d
e:c=1
n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(n)+116)
S=int32(*_u8(a,uint32(o)+40))
if S&8!=0{b=c
goto b
}
p= *_i32(a,uint32(n))
if p<772{b=c
goto b
}
if p==65536{b=c
goto b
}
T=int32(*_u8(a,uint32(l0)+225))
if T&32!=0{b=c
goto b
}
U= *_i32(a,uint32(l0)+464)
if U!=0{goto m
}
n:W= *_i32(a,uint32(l0)+168)
if W==0{goto o
}
f:Y= *_i32(a,uint32(o)+8)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l0,146)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{b=c
goto b
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9121391,4281,8897377)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=0
Fn16899(m,l0,-1,109,f,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=f
goto b
k:Q=Fn16955(m,l0,l1,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{b=0
goto b
}
goto e
l:K=Fn16954(m,l0,l1,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto e
}
d=0
goto d
m:V= *_i32(a,uint32(l0)+596)
if V!=0{b=c
goto b
}
goto n
o:X=int32(*_u8(a,uint32(l0)+2010))
if X&16==0{b=c
goto b
}
goto f
goto f
}
func Fn17333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,F,j,G,c,b,k,H,l,I,n,J,o,K,p,L int32
var q,r,e,d,s,N,t,u,O,v,g,P,w,x,y,Q int32
var z,h,A,B,i,R,C,D,E,S int32
f=0
F= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l1)+4)
G=m.G0
c=G-16
if l0!=0{goto b
}
b=f
c: *_i32(a,uint32(c)+12)=b
k=b&(j^F)
*_i32(a,uint32(l1)+4)=j^k
H= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=H^k
l= *_i32(a,uint32(l1)+12)
I= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(c)+12)=b
n=b&(l^I)
*_i32(a,uint32(l1)+12)=l^n
J= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=J^n
o= *_i32(a,uint32(l1)+16)
K= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(c)+12)=b
p=b&(o^K)&4
*_i32(a,uint32(l1)+16)=o^p
L= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=L^p
if l3<=0{goto a
}
q= *_i32(a,uint32(l2))
r= *_i32(a,uint32(l1))
if l3!=1{goto d
}
A=f
e:B=A<<2
i=q+B
R= *_i32(a,uint32(i))
C=B+r
D= *_i32(a,uint32(C))
*_i32(a,uint32(c)+12)=b
E=b&(D^R)
*_i32(a,uint32(C))=D^E
S= *_i32(a,uint32(i))
*_i32(a,uint32(i))=S^E
a:return
b:b= -1
goto c
d:e=r
d=q
s=f
f:N= *_i32(a,uint32(d))
t= *_i32(a,uint32(e))
*_i32(a,uint32(c)+12)=b
u=b&(t^N)
*_i32(a,uint32(e))=t^u
O= *_i32(a,uint32(d))
*_i32(a,uint32(d))=O^u
v=4
g=d+v
P= *_i32(a,uint32(g))
w=e+v
x= *_i32(a,uint32(w))
*_i32(a,uint32(c)+12)=b
y=b&(x^P)
*_i32(a,uint32(w))=x^y
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q^y
z=8
h=s+2
if l3&2147483646!=h{e=e+z
d=d+z
s=h
goto f
}
if l3&1==0{goto a
}
A=h
goto e
}
func Fn17824(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aS,g,d,aT,b,aU,aV,aW,aX,aY,aZ,v,a0,a1,a2,ad int32
var ae,a3,af,w,a4,j,ag,k,x,y,ah,ai,a5,a6,z,A int32
var B,aj,a7,a8,C,a9,ba,ak,al,bb,bc,bd,am,be,bf,bg int32
var an,ao,bh,ap,D,bi,l,aq,n,E,F,ar,as,bj,bk,G int32
var H,I,at,bl,bm,J,bn,bo,au,av,aw,h,K,ax,bp,bq int32
var br,L,bs,bt,ay,bu,bv,bw,az,bx,o,by,aA,bz,aB,N int32
var bA,c,O,P,Q,e,R,aC,i,S,aD,bB,bC,bD,T,bE int32
var bF,bG,bH,bI,aE,bJ,p,aF,bK,bL,bM,aG,bN,bO,q,bP int32
var bQ,bR,r,bS,bT,aH,bU,s,aI,U,bV,bW,bX,bY,V,aJ int32
var f,aK,bZ,aL,W,b0,t,aM,u,X,Y,aN,aO,b1,b2,Z int32
var aa,ab,aP,b3,b4,ac,b5,b6,aQ,aR int32
Fn17286(m,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g= -2
d=Fn17288(m,l2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b=Fn17288(m,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if b==0{f=g
goto b
}
aV=Fn17312(m,d,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{f=g
goto b
}
aX=Fn17312(m,b,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{f=g
goto b
}
aZ= *_i32(a,uint32(b)+4)
if aZ==0{goto r
}
bb= *_i32(a,uint32(d)+4)
if bb<=0{goto s
}
bc= *_i32(a,uint32(d))
bd= *_i32(a,uint32(bc))
am=bd&1
t:if am!=0{goto d
}
be= *_i32(a,uint32(b)+4)
if be<=0{goto u
}
bf= *_i32(a,uint32(b))
bg= *_i32(a,uint32(bf))
an=bg&1
v:if an!=0{goto d
}
if l2!=0{goto w
}
e:return 0
a:return 0
b:if l2!=0{goto x
}
f:return f
r:v=1
a0= *_i32(a,uint32(d)+4)
if a0==v{goto y
}
z:ad=0
A:if l2!=0{goto B
}
g:return ad
y:a1= *_i32(a,uint32(d))
a2= *_i32(a,uint32(a1))
if a2==v{ad=v
goto A
}
goto z
B:ae= *_i32(a,uint32(l2)+36)
if ae!=0{goto C
}
a3= *_i32(a,uint32(l2)+24)
af=a3-1
*_i32(a,uint32(l2)+24)=af
w= *_i32(a,uint32(l2)+32)
a4= *_i32(a,uint32(l2)+20)
j= *_i32(a,uint32(a4+af<<2))
if uint32(w)<=uint32(j){goto h
}
ag= *_i32(a,uint32(l2)+12)
k=w-j
*_i32(a,uint32(l2)+12)=ag-k
x=1
y=(ag-x)&15
if k&x==0{z=k
A=y
goto i
}
ah=1
ai=k-ah
if y!=0{z=ai
A=y-ah
goto i
}
a5= *_i32(a,uint32(l2)+4)
a6= *_i32(a,uint32(a5)+320)
*_i32(a,uint32(l2)+4)=a6
z=ai
A=15
i:if w==j+x{goto h
}
B=A
aj=z
D:if B==0{goto E
}
C=B-1
F:if C!=0{goto G
}
a9= *_i32(a,uint32(l2)+4)
ba= *_i32(a,uint32(a9)+320)
*_i32(a,uint32(l2)+4)=ba
ak=15
H:al=aj-2
if al!=0{B=ak
aj=al
goto D
}
h: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=j
goto g
C: *_i32(a,uint32(l2)+36)=ae-1
goto g
E:a7= *_i32(a,uint32(l2)+4)
a8= *_i32(a,uint32(a7)+320)
*_i32(a,uint32(l2)+4)=a8
C=15
goto F
G:ak=C-1
goto H
d:aw= -1
I:h=aw+1
K=0
if h<K{L=K
goto j
}
ax=int32(uint32(h)>>5)
bp= *_i32(a,uint32(b)+4)
if bp<=ax{L=K
goto j
}
bq= *_i32(a,uint32(b))
br= *_i32(a,uint32(bq+ax<<2))
L=int32(uint32(br)>>(uint(h)%32))&1
j:if L==0{aw=h
goto I
}
bs=Fn17389(m,b,b,h)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{f=g
goto b
}
ay=1
if h&ay!=0{goto J
}
o=ay
K:by= *_i32(a,uint32(b)+12)
if by!=0{goto L
}
N=o
M:bA= *_i32(a,uint32(d)+4)
if bA==0{goto N
}
O=d
Q=N
R=b
c=O
P=Q
e=R
O:aC= -1
P:i=aC+1
S=0
if i<S{T=S
goto k
}
aD=int32(uint32(i)>>5)
bB= *_i32(a,uint32(c)+4)
if bB<=aD{T=S
goto k
}
bC= *_i32(a,uint32(c))
bD= *_i32(a,uint32(bC+aD<<2))
T=int32(uint32(bD)>>(uint(i)%32))&1
k:if T==0{aC=i
goto P
}
bE=Fn17389(m,c,c,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{f=g
goto b
}
if i&1!=0{goto Q
}
p=P
R:aF= *_i32(a,uint32(c)+4)
bK= *_i32(a,uint32(c)+12)
if bK!=0{goto S
}
aG=0
if aF==aG{q=aG
goto c
}
bN= *_i32(a,uint32(c))
bO= *_i32(a,uint32(bN))
q=bO
c:bP= *_i32(a,uint32(e)+4)
if bP==0{r=p
goto l
}
bQ= *_i32(a,uint32(e))
bR= *_i32(a,uint32(bQ))
if bR&q&2==0{r=p
goto l
}
r=0-p
l:bS=Fn17352(m,e,e,c,l2)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{f=g
goto b
}
aH=0
*_i32(a,uint32(c)+12)=aH
bU= *_i32(a,uint32(e)+4)
if base.B2i32(bU==aH)==0{O=e
Q=r
R=c
c=O
P=Q
e=R
goto O
}
s=c
aI=r
T:U=0
bV= *_i32(a,uint32(s)+4)
if bV!=1{V=U
goto m
}
bW= *_i32(a,uint32(s))
bX= *_i32(a,uint32(bW))
if bX!=1{V=U
goto m
}
bY= *_i32(a,uint32(s)+12)
V=base.B2i32(bY==0)
m:if V!=0{goto U
}
aJ=U
V:f=aJ
goto b
s:am=0
goto t
u:an=0
goto v
w:ao= *_i32(a,uint32(l2)+36)
if ao!=0{goto W
}
bh= *_i32(a,uint32(l2)+24)
ap=bh-1
*_i32(a,uint32(l2)+24)=ap
D= *_i32(a,uint32(l2)+32)
bi= *_i32(a,uint32(l2)+20)
l= *_i32(a,uint32(bi+ap<<2))
if uint32(D)<=uint32(l){goto n
}
aq= *_i32(a,uint32(l2)+12)
n=D-l
*_i32(a,uint32(l2)+12)=aq-n
E=1
F=(aq-E)&15
if n&E==0{G=n
H=F
goto o
}
ar=1
as=n-ar
if F!=0{G=as
H=F-ar
goto o
}
bj= *_i32(a,uint32(l2)+4)
bk= *_i32(a,uint32(bj)+320)
*_i32(a,uint32(l2)+4)=bk
G=as
H=15
o:if D==l+E{goto n
}
I=H
at=G
X:if I==0{goto Y
}
J=I-1
Z:if J!=0{goto aa
}
bn= *_i32(a,uint32(l2)+4)
bo= *_i32(a,uint32(bn)+320)
*_i32(a,uint32(l2)+4)=bo
au=15
ab:av=at-2
if av!=0{I=au
at=av
goto X
}
n: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=l
goto e
W: *_i32(a,uint32(l2)+36)=ao-1
goto e
Y:bl= *_i32(a,uint32(l2)+4)
bm= *_i32(a,uint32(bl)+320)
*_i32(a,uint32(l2)+4)=bm
J=15
goto Z
aa:au=J-1
goto ab
J:bu= *_i32(a,uint32(d)+4)
if bu!=0{goto ac
}
az=0
ad:bx= *_i32(a,uint32(az<<2)+uint32(_consts[120]))
o=bx
goto K
ac:bv= *_i32(a,uint32(d))
bw= *_i32(a,uint32(bv))
az=bw&7
goto ad
L:aA=0
*_i32(a,uint32(b)+12)=aA
bz= *_i32(a,uint32(d)+12)
if bz!=0{goto ae
}
aB=o
af:N=aB
goto M
ae:aB=aA-o
goto af
N:s=b
aI=N
goto T
Q:bG= *_i32(a,uint32(e)+4)
if bG!=0{goto ag
}
aE=0
ah:bJ= *_i32(a,uint32(aE<<2)+uint32(_consts[120]))
p=bJ*P
goto R
ag:bH= *_i32(a,uint32(e))
bI= *_i32(a,uint32(bH))
aE=bI&7
goto ah
S:if aF==0{q= -1
goto c
}
bL= *_i32(a,uint32(c))
bM= *_i32(a,uint32(bL))
q=bM^ -1
goto c
U:aJ=aI
goto V
x:aK= *_i32(a,uint32(l2)+36)
if aK!=0{goto ai
}
bZ= *_i32(a,uint32(l2)+24)
aL=bZ-1
*_i32(a,uint32(l2)+24)=aL
W= *_i32(a,uint32(l2)+32)
b0= *_i32(a,uint32(l2)+20)
t= *_i32(a,uint32(b0+aL<<2))
if uint32(W)<=uint32(t){goto p
}
aM= *_i32(a,uint32(l2)+12)
u=W-t
*_i32(a,uint32(l2)+12)=aM-u
X=1
Y=(aM-X)&15
if u&X==0{Z=u
aa=Y
goto q
}
aN=1
aO=u-aN
if Y!=0{Z=aO
aa=Y-aN
goto q
}
b1= *_i32(a,uint32(l2)+4)
b2= *_i32(a,uint32(b1)+320)
*_i32(a,uint32(l2)+4)=b2
Z=aO
aa=15
q:if W==t+X{goto p
}
ab=aa
aP=Z
aj:if ab==0{goto ak
}
ac=ab-1
al:if ac!=0{goto am
}
b5= *_i32(a,uint32(l2)+4)
b6= *_i32(a,uint32(b5)+320)
*_i32(a,uint32(l2)+4)=b6
aQ=15
an:aR=aP-2
if aR!=0{ab=aQ
aP=aR
goto aj
}
p: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=t
goto f
ai: *_i32(a,uint32(l2)+36)=aK-1
goto f
ak:b3= *_i32(a,uint32(l2)+4)
b4= *_i32(a,uint32(b3)+320)
*_i32(a,uint32(l2)+4)=b4
ac=15
goto al
am:aQ=ac-1
goto an
}
func Fn18023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,t,u,aH,bH,aI,aJ,bI,aK,z,bJ,aL,k,l,aa,aM int32
var e,O,f,P,A,ab,n,aN,aO,ac,B,bK,g,o,v,aP int32
var bL,ad,C,aQ,bM,D,ae,af,Q,aR,R,aS,bN,ag,aT,bO int32
var ah,aU,aV,bP,ai,aW,bQ,aj,ak,aX,bR,aY,bS,bT,aZ,al int32
var p,E,a0,a1,a2,bU,am,a3,bV,an,a4,a5,bW,S,a6,bX int32
var T,a7,a8,a9,ba,bb,ao,bc,ap,bY,bZ,b0,F,w,bd,aq int32
var ar,as,be,bf,G,h,x,j,U,bg,bh,b1,i,q,H,bi int32
var b2,at,I,bj,b3,y,J,au,av,V,bk,W,bl,b4,aw,bm int32
var b5,ax,bn,bo,b6,ay,bp,b7,az,aA,bq,b8,br,b9,ca,bs int32
var aB,r,K,bt,bu,bv,cb,aC,bw,cc,aD,bx,by,cd,X,bz int32
var ce,Y,bA,bB,bC,bD,bE,aE,bF,aF,cf,cg,ch,L,N,Z int32
var aG,bG,b,c,d int32
s=0
t=l0+4
u= *_i32(a,uint32(l0))
if u<=s{z=s
goto d
}
aH=u+t
bH=int32(*_u8(a,uint32(aH-1)))
if bH!=61{z=0
goto d
}
aI=1
if u==aI{z=aI
goto d
}
aJ=2
bI=int32(*_u8(a,uint32(aH-aJ)))
if bI==61{goto r
}
aK=1
s:z=aK
d:if l4==0{goto t
}
if l4<=0{goto u
}
bJ=int32(*_u8(a,uint32(l0)+88))
if bJ&2!=0{goto v
}
aL=24173504
w:k= -1
l=l1
aa=l3
aM=l4
e=u
O=z
f=s
x:P=int32(*_i8(a,uint32(aa)))
if P<0{b=e
c=f
d=k
goto a
}
A=int32(*_u8(a,uint32(P+aL)))
if A==255{b=e
c=f
d=k
goto a
}
if P==61{goto y
}
if O<=0{goto z
}
if A&236!=224{b=e
c=f
d=k
goto a
}
ab=O
A:if 2<ab{b=e
c=f
d=k
goto a
}
n=ab
B:aN=242
aO=base.B2i32(A!=aN)
if A==aN{G=l
h=e
x=n
j=f
U=aO
goto f
}
if A&236!=224{goto C
}
ac=e
D:if ac==64{goto E
}
aq=l
ar=ac
as=f
F:be=1
bf=aM-be
if bf!=0{l=aq
aa=aa+be
aM=bf
e=ar
O=n
f=as
goto x
}
G=aq
h=ar
x=n
j=as
U=aO
f:if h<=0{Z=h
aG=j
goto g
}
if h&3==0{goto G
}
if U==0{b=h
c=j
d= -1
goto a
}
Z=h
aG=j
g:bG=0
b=Z
c=aG
d=U&(base.B2i32(x==bG)|base.B2i32(Z!=bG))
a: *_i32(a,uint32(l2))=c
*_i32(a,uint32(l0))=b
return d
r:aK=aJ
goto s
t:b=u
c=s
d=s
goto a
u:G=l1
h=u
x=z
j=s
U=1
goto f
v:aL=24173376
goto w
y:ab=O+1
goto A
z:n=0
goto B
C:if 63<e{b=e
c=f
d=k
goto a
}
*_u8(a,uint32(e+t))=uint8(P)
ac=e+1
goto D
E:B=0
if l0!=0{goto H
}
I:g=24173504
J:o=64
v=t
K:aP=int32(*_i8(a,uint32(v)))
if aP<0{goto h
}
bL=int32(*_u8(a,uint32(aP+g)))
if bL!=224{goto h
}
ad=1
if ad<o{o=o-ad
v=v+ad
goto K
}
w=0
i:if w<0{b=B
c=f
d=k
goto a
}
bd=0
if base.B2i32(w==bd)&base.B2i32(bd<n)!=0{b=B
c=f
d=k
goto a
}
aq=l+w
ar=B
as=w+f
goto F
H:bK=int32(*_u8(a,uint32(l0)+88))
if bK&2!=0{g=24173376
goto J
}
goto I
b:w=F
goto i
j:ae= -1
if D&3!=0{F=ae
goto b
}
if D==0{goto L
}
if 5<=D{goto M
}
p=l
E=v
a0=3
N:a1=255
a2=int32(*_i8(a,uint32(E)))
if 0<=a2{goto O
}
am=a1
P:a3=int32(*_i8(a,uint32(E)+1))
if 0<=a3{goto Q
}
an=a1
R:a4=255
a5=int32(*_i8(a,uint32(E)+2))
if 0<=a5{goto S
}
S=a4
T:a6=int32(*_i8(a,uint32(E)+3))
if 0<=a6{goto U
}
T=a4
V:if base.I32_extend8_s(am|an|S|T)<0{F=ae
goto b
}
a7=255
a8=an&a7<<12|am&a7<<18
a9=S<<6&16320
if n== -1{goto W
}
ao=n
X:bc=a8|a9
ap=int32(uint32(a8)>>16)
switch ao-1{case 0:goto Y
case 1:goto Z
default:}
*_u8(a,uint32(p))=uint8(ap)
bZ=T|a9
*_u8(a,uint32(p)+2)=uint8(bZ)
b0=int32(uint32(bc)>>8)
*_u8(a,uint32(p)+1)=uint8(b0)
k:F=a0-ao
goto b
h:if uint32(o)<4{goto aa
}
C=0
ab:aQ=int32(*_i8(a,uint32(l0+68-1+C)))
if aQ<0{goto l
}
bM=int32(*_u8(a,uint32(aQ+g)))
if bM&236!=224{goto l
}
if 4<o+C{C=C-1
goto ab
}
F= -1
goto b
aa:D=o
goto j
ac:D=o+C
goto j
l:goto ac
L:w=0
goto i
M:af=B
Q=B
ad:aR=255
R=v+af
aS=int32(*_i8(a,uint32(R)))
if 0<=aS{goto ae
}
ag=aR
af:aT=int32(*_i8(a,uint32(R+1)))
if 0<=aT{goto ag
}
ah=aR
ah:aU=255
aV=int32(*_i8(a,uint32(R+2)))
if 0<=aV{goto ai
}
ai=aU
aj:aW=int32(*_i8(a,uint32(R+3)))
if 0<=aW{goto ak
}
aj=aU
al:if base.I32_extend8_s(ag|ah|ai|aj)<0{F=ae
goto b
}
ak=l+Q
aX=ai<<6
bR=aj|aX
*_u8(a,uint32(ak+2))=uint8(bR)
aY=ah<<12
bS=int32(uint32(aY|aX&16128)>>8)
*_u8(a,uint32(ak+1))=uint8(bS)
bT=int32(uint32(aY&983040|ag<<18)>>16)
*_u8(a,uint32(ak))=uint8(bT)
aZ=Q+3
al=af+4
if al<D-4{af=al
Q=aZ
goto ad
}
p=l+aZ
E=v+al
a0=Q+6
goto N
ae:bN=int32(*_u8(a,uint32(aS+g)))
ag=bN
goto af
ag:bO=int32(*_u8(a,uint32(aT+g)))
ah=bO
goto ah
ai:bP=int32(*_u8(a,uint32(g+aV)))
ai=bP
goto aj
ak:bQ=int32(*_u8(a,uint32(aW+g)))
aj=bQ
goto al
O:bU=int32(*_u8(a,uint32(a2+g)))
am=bU
goto P
Q:bV=int32(*_u8(a,uint32(a3+g)))
an=bV
goto R
S:bW=int32(*_u8(a,uint32(g+a5)))
S=bW
goto T
U:bX=int32(*_u8(a,uint32(a6+g)))
T=bX
goto V
W:ba=255
bb=61
ao=base.B2i32(T&ba==bb)+base.B2i32(S&ba==bb)
goto X
Y: *_u8(a,uint32(p))=uint8(ap)
bY=int32(uint32(bc)>>8)
*_u8(a,uint32(p)+1)=uint8(bY)
goto k
Z: *_u8(a,uint32(p))=uint8(ap)
goto k
G:bg= -1
bh=0
if l0!=0{goto am
}
an:i=24173504
ao:if h<=0{goto ap
}
q=h
H=t
aq:bi=int32(*_i8(a,uint32(H)))
if bi<0{goto m
}
b2=int32(*_u8(a,uint32(bi+i)))
if b2!=224{goto m
}
at=1
if at<q{q=q-at
H=H+at
goto aq
}
N=0
n:if N<0{goto ar
}
if x<=0{goto o
}
if N!=0{goto o
}
b=0
c=j
d=bg
goto a
am:b1=int32(*_u8(a,uint32(l0)+88))
if b1&2!=0{i=24173376
goto ao
}
goto an
c:N=L
goto n
e:au= -1
if y&3!=0{L=au
goto c
}
if y==0{goto as
}
if 5<=y{goto at
}
r=G
K=J
bt=3
au:bu=255
bv=int32(*_i8(a,uint32(K)))
if 0<=bv{goto av
}
aC=bu
aw:bw=int32(*_i8(a,uint32(K)+1))
if 0<=bw{goto ax
}
aD=bu
ay:bx=255
by=int32(*_i8(a,uint32(K)+2))
if 0<=by{goto az
}
X=bx
aA:bz=int32(*_i8(a,uint32(K)+3))
if 0<=bz{goto aB
}
Y=bx
aC:if base.I32_extend8_s(aC|aD|X|Y)<0{L=au
goto c
}
bA=255
bB=aD&bA<<12|aC&bA<<18
bC=X<<6&16320
if x== -1{goto aD
}
aE=x
aE:bF=bB|bC
aF=int32(uint32(bB)>>16)
switch aE-1{case 0:goto aF
case 1:goto aG
default:}
*_u8(a,uint32(r))=uint8(aF)
cg=Y|bC
*_u8(a,uint32(r)+2)=uint8(cg)
ch=int32(uint32(bF)>>8)
*_u8(a,uint32(r)+1)=uint8(ch)
p:L=bt-aE
goto c
ap:y=h
J=t
goto e
m:if uint32(q)<4{goto aH
}
I=0
aI:bj=int32(*_i8(a,uint32(t+h-1+I)))
if bj<0{goto q
}
b3=int32(*_u8(a,uint32(bj+i)))
if b3&236!=224{goto q
}
if 4<q+I{I=I-1
goto aI
}
L= -1
goto c
aH:y=q
J=H
goto e
aJ:y=q+I
J=H
goto e
q:goto aJ
as:N=0
goto n
at:av=bh
V=bh
aK:bk=255
W=J+av
bl=int32(*_i8(a,uint32(W)))
if 0<=bl{goto aL
}
aw=bk
aM:bm=int32(*_i8(a,uint32(W+1)))
if 0<=bm{goto aN
}
ax=bk
aO:bn=255
bo=int32(*_i8(a,uint32(W+2)))
if 0<=bo{goto aP
}
ay=bn
aQ:bp=int32(*_i8(a,uint32(W+3)))
if 0<=bp{goto aR
}
az=bn
aS:if base.I32_extend8_s(aw|ax|ay|az)<0{L=au
goto c
}
aA=G+V
bq=ay<<6
b8=az|bq
*_u8(a,uint32(aA+2))=uint8(b8)
br=ax<<12
b9=int32(uint32(br|bq&16128)>>8)
*_u8(a,uint32(aA+1))=uint8(b9)
ca=int32(uint32(br&983040|aw<<18)>>16)
*_u8(a,uint32(aA))=uint8(ca)
bs=V+3
aB=av+4
if aB<y-4{av=aB
V=bs
goto aK
}
r=G+bs
K=J+aB
bt=V+6
goto au
aL:b4=int32(*_u8(a,uint32(bl+i)))
aw=b4
goto aM
aN:b5=int32(*_u8(a,uint32(bm+i)))
ax=b5
goto aO
aP:b6=int32(*_u8(a,uint32(i+bo)))
ay=b6
goto aQ
aR:b7=int32(*_u8(a,uint32(bp+i)))
az=b7
goto aS
av:cb=int32(*_u8(a,uint32(bv+i)))
aC=cb
goto aw
ax:cc=int32(*_u8(a,uint32(bw+i)))
aD=cc
goto ay
az:cd=int32(*_u8(a,uint32(i+by)))
X=cd
goto aA
aB:ce=int32(*_u8(a,uint32(bz+i)))
Y=ce
goto aC
aD:bD=255
bE=61
aE=base.B2i32(Y&bD==bE)+base.B2i32(X&bD==bE)
goto aE
aF: *_u8(a,uint32(r))=uint8(aF)
cf=int32(uint32(bF)>>8)
*_u8(a,uint32(r)+1)=uint8(cf)
goto p
aG: *_u8(a,uint32(r))=uint8(aF)
goto p
ar:b=0
c=j
d=bg
goto a
o:Z=0
aG=N+j
goto g
}
func Fn18752(m*base.Module,l0 int32)int32{a:=m.M
var b,z,i,A,j,k,l,B,n,C,o,e,p,q,r,s int32
var t,c,D,d,E,u,v,F,f,G,g,w,H,x,I,J int32
var y,K,L,N,O,P,h,Q,R,S,T int32
var U,V,W int64
b=Fn18827(m,52,9131873,186)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto e
}
y=0
f:return y
b:K= *_i32(a,uint32(l0)+24)
if K==0{goto g
}
h:h= *_i32(a,uint32(b)+36)
if h!=0{goto i
}
c:Fn18829(m,h,9131873,245)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn18829(m,b,9131873,246)
a=m.M
T=m.ExcPending
if T==0{return 0
}
a:return 0
e:i= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(l0)+20)
if A!=0{goto j
}
j=l0+24
if i!=0{n=j
goto k
}
k=j
l:l=Fn19029(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+32)=l
if l==0{goto b
}
n=k
k:U= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=U
C= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=C
V= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=V
W= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=W
o= *_i32(a,uint32(b)+12)
if o!=0{goto m
}
c=16
n: *_i32(a,uint32(b)+40)=c
D= *_i32(a,uint32(b)+4)
if D==0{goto o
}
p:d=Fn18827(m,16,9131873,218)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+36)=d
if d==0{goto b
}
u=d+4
v=Fn18722(m,c,u)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if v!=0{g=v
goto d
}
f=Fn18720(m,c,64,9131873,166)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(u))=f
if f!=0{g=f
goto d
}
*_i32(a,uint32(d))=0
goto b
j:if i!=0{goto b
}
k=l0+24
goto l
m:e=1
p=o-e
q=int32(uint32(p)>>(uint(e)%32))|p
r=int32(uint32(q)>>2)|q
s=int32(uint32(r)>>4)|r
t=int32(uint32(s)>>8)|s
c=int32(uint32(t)>>16)|t+e
goto n
o: *_i32(a,uint32(b)+4)=11610
goto p
d:w=c<<6
if w!=0{goto q
}
r: *_i64(a,uint32(d)+8)=base.I64_extend_i32_u(c-1)
*_i32(a,uint32(d))=g
H= *_i32(a,uint32(n))
if H==0{goto s
}
t:J= *_i32(a,uint32(b)+8)
if J==0{goto u
}
v:y=b
goto f
q:base.MemoryFill(m,g,int32(0),w)
goto r
s:x=Fn19023(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+28)=x
if x==0{goto b
}
goto t
u: *_i32(a,uint32(b)+8)=11611
goto v
g:L= *_i32(a,uint32(b)+32)
Fn19031(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+28)
Fn19024(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto h
i:Q= *_i32(a,uint32(h)+4)
Fn18829(m,Q,9131873,244)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
goto c
}
func Fn18755(m*base.Module,l0 int32){a:=m.M
var t,u,h,e,b,v,i,j,w,f,x,k,y,g,l,z int32
var c,A,B,C,D,n,o,E,F,p,G,q,H,r,I,d int32
var J,K,L,N,O,P,Q,R,S,s,T,U,V,W,X,Y int32
if l0!=0{goto f
}
g:return
f:t= *_i32(a,uint32(l0)+24)
if t==0{goto h
}
i:u=m.G0
h=16
e=u-h
m.G0=e
b=Fn18827(m,h,9131873,316)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(e)+12)=b
if b==0{d=0
goto b
}
i=b+4
j=Fn18722(m,16,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j!=0{g=j
goto c
}
f=Fn18720(m,16,64,9131873,166)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(i))=f
if f!=0{g=f
goto c
}
k=0
*_i32(a,uint32(b))=k
Fn18829(m,b,9131873,323)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=k
b:m.G0=e+16
J= *_i32(a,uint32(l0)+24)
if J!=0{goto d
}
K= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=0
if K!=0{goto j
}
k:O= *_i32(a,uint32(l0)+24)
if O!=0{goto d
}
P= *_i32(a,uint32(l0)+32)
Fn19031(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+28)
Fn19024(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:s= *_i32(a,uint32(l0)+36)
if d!=0{goto l
}
Fn18754(m,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e:Fn18829(m,l0,9131873,385)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto g
h: *_i32(a,uint32(l0)+48)=0
goto i
a:return
c:l=0
base.MemoryFill(m,g,l,int32(1024))
*_i64(a,uint32(b)+8)=15
*_i32(a,uint32(b))=g
z= *_i32(a,uint32(l0)+24)
if z==l{goto m
}
*_i64(a,uint32(l0)+40)=16
H= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=b
r=H
n:Fn18754(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=1
goto b
m:c=Fn19026(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto o
}
n=l0+36
o= *_i32(a,uint32(n))
E= *_i32(a,uint32(e+12))
*_i32(a,uint32(n))=E
*_i64(a,uint32(l0)+40)=16
F= *_i32(a,uint32(l0)+24)
if F!=0{r=o
goto n
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=o
*_i32(a,uint32(c))=11612
G= *_i32(a,uint32(p))
*_i32(a,uint32(p))=c
*_i32(a,uint32(c)+8)=G
q=1
*_i32(a,uint32(l0)+48)=q
d=q
goto b
o:B= *_i32(a,uint32(b)+4)
Fn18829(m,B,9131873,332)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18829(m,b,9131873,333)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
goto b
j:L= *_i32(a,uint32(l0)+28)
Fn19025(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
l:T= *_i32(a,uint32(s)+4)
Fn18829(m,T,9131873,380)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+36)
Fn18829(m,V,9131873,381)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
goto e
}
func Fn20178(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,U,V,W,f,t,j,u,X,Y,Z,aa,ab,b,v,w int32
var k,ac,ad,x,c,g,y,z,ae,A,af,B,ag,ah,l,n int32
var o,C,ai,aj,D,E,p,ak int32
var q,F,d,r,e,G,h,H,I,i,J,K,L,N,O,P int64
var Q,R,S,T,al,am,an,ao int64
s=0
U=m.G0
V=m.G4
if U-V<65536{goto d
}
W=m.G0
m.G0=W-32
q= *_i64(a,uint32(l0)+56)
F=3
d=q<<(uint(F)%64)
r= *_i64(a,uint32(l0)+48)
e=r<<(uint(F)%64)
f= *_i32(a,uint32(l0)+364)
if f!=0{goto e
}
Z= *_i32(a,uint32(l0)+368)
if Z==0{b=s
goto a
}
aa= *_i32(a,uint32(l0)+360)
m.T0[aa].(func(*base.Module,int32,int32))(m,l0- -64,l0+96)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b=s
a: *_i64(a,uint32(l0)+56)=d
*_i64(a,uint32(l0)+48)=e
v=l0+380
w=v+b
G=40
h=65280
H=24
I=int64(uint64(d)>>(uint(H)%64))
i=16711680
J=8
K=int64(uint64(d)>>(uint(J)%64))
L=4278190080
N=255
O=11
P=27
Q=32
R=56
*_i64(a,uint32(w)+8)=int64(uint64(d)>>(uint(G)%64))&h|(I&i|K&L|(I&N|(K&h|(q<<(uint(O)%64)&i|q<<(uint(P)%64))))<<(uint(Q)%64))|int64(uint64(d)>>(uint(R)%64))
S=int64(uint64(e)>>(uint(H)%64))
T=int64(uint64(e)>>(uint(J)%64))
*_i64(a,uint32(w))=int64(uint64(e)>>(uint(G)%64))&h|(S&i|T&L|(S&N|(T&h|(r<<(uint(O)%64)&i|r<<(uint(P)%64))))<<(uint(Q)%64))|int64(uint64(e)>>(uint(R)%64))
k=l0- -64
ac= *_i32(a,uint32(l0)+356)
m.T0[ac].(func(*base.Module,int32,int32,int32,int32))(m,k,l0+96,v,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
al= *_i64(a,uint32(l0)+64)
am= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+64)=al^am
an= *_i64(a,uint32(l0)+72)
ao= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+72)=an^ao
x= -1
if l1==0{p=x
goto c
}
if 16<uint32(l2){p=x
goto c
}
c=0
if l2==c{goto f
}
if l2!=1{goto g
}
o=c
C=c
h:ai=int32(*_u8(a,uint32(k+o)))
aj=int32(*_u8(a,uint32(l1+o)))
D=C|(ai^aj)
i:E=D
j:p=E
c:ak=m.G0
m.G0=ak+32
return p
d:base.Wasm_trap_unreachable()
for{}
e:t=l0+380
j=(f+15)& -16
u=j-f
if u!=0{goto k
}
l:if j!=48{b=j
goto a
}
X= *_i32(a,uint32(l0)+356)
m.T0[X].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,t,48)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
b=0
goto a
k:base.MemoryFill(m,t+f,int32(0),u)
goto l
b:return 0
f:E=0
goto j
g:g=c
y=c
m:z=k+g
ae=int32(*_u8(a,uint32(z)))
A=l1+g
af=int32(*_u8(a,uint32(A)))
B=1
ag=int32(*_u8(a,uint32(z+B)))
ah=int32(*_u8(a,uint32(A+B)))
l=y|(ae^af)|(ag^ah)
n=g+2
if l2&-2!=n{g=n
y=l
goto m
}
if l2&1==0{D=l
goto i
}
o=n
C=l
goto h
}
func Fn20645(m*base.Module,l0 int32)int32{a:=m.M
var d,D,b,E,l,F,h,e,G,H,I,J,K,i,n,L int32
var N,f,o,c,g,p,q,r,j,s,t,u,v,O,w,x int32
var P,y,Q,z,R,A,B,S,C,T,U,V,W,X,Y,Z int32
var aa,k int32
_,_=W,Y
d=0
D=m.G0
b=D-48
m.G0=b
*_i32(a,uint32(b)+40)=d
E= *_i32(a,uint32(l0)+160)
l= *_i32(a,uint32(l0)+164)
F= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(F)+52)
e=Fn18826(m,h,9122885,629)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e==0{k=d
goto c
}
H=Fn18862(m,b+12,e,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
J=Fn18872(m,b+12,l0+16,32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
if l!=0{goto d
}
e:B=b+40
if B==0{goto f
}
S= *_i32(a,uint32(b+12)+12)
*_i32(a,uint32(B))=S
C=1
g:if C==0{goto b
}
T= *_i32(a,uint32(b)+40)
if T!=h{goto b
}
U= *_i32(a,uint32(l0)+144)
Fn18829(m,U,9122885,644)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+144)=e
W=Fn18868(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
k=1
c:m.G0=b+48
return k
a:return 0
b:Y=Fn18868(m,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn18829(m,e,9122885,650)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=d
goto c
d:i=E
n=d
h:L=Fn18855(m,b+12,320,b+44)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
f=0
i:o= *_i32(a,uint32(b)+44)
c=1
*_i32(a,uint32(b)+44)=o+c
g=f+i
p= *_i32(a,uint32(g+12))
q=8
r= *_i32(a,uint32(g+q))
j=4
s= *_i32(a,uint32(g+j))
t= *_i32(a,uint32(g))
*_u8(a,uint32(o))=uint8(t)
u= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=u+c
v=2
O=s<<(uint(v)%32)|int32(uint32(t)>>(uint(q)%32))
*_u8(a,uint32(u))=uint8(O)
w= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=w+c
x=6
P=r<<(uint(j)%32)|int32(uint32(s)>>(uint(x)%32))
*_u8(a,uint32(w))=uint8(P)
y= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=y+c
Q=p<<(uint(x)%32)|int32(uint32(r)>>(uint(j)%32))
*_u8(a,uint32(y))=uint8(Q)
z= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=z+c
R=int32(uint32(p)>>(uint(v)%32))
*_u8(a,uint32(z))=uint8(R)
if uint32(f)<1008{f=f+16
goto i
}
A=n+1
if A!=l{i=i+1024
n=A
goto h
}
goto e
f:C=0
goto g
}
func Fn20849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,g,z,h,u,i,v,j,w,x,f,k,A,l,c,d int32
var b,n,o,p,q,r,s,t,y int32
if 32<=uint32(l3){goto a
}
y=0
b:return y
a:e=l0+40
g= *_i32(a,uint32(l0)+104)
z=128
*_u8(a,uint32(e+g))=uint8(z)
h=g+1
if uint32(h)<57{goto c
}
u=63-g
if u!=0{goto d
}
e:Fn20847(m,l0,e,1)
a=m.M
i=0
f:v=56-i
if v!=0{goto g
}
h:j= *_i32(a,uint32(l0)+36)
w=16
x= -16711936
f=8
*_i32(a,uint32(l0)+96)=int32(uint32((j^base.I32_rotr(j,w))&x)>>(uint(f)%32))^base.I32_rotr(j,f)
k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+100)=int32(uint32((k^base.I32_rotr(k,w))&x)>>(uint(f)%32))^base.I32_rotr(k,f)
Fn20847(m,l0,e,1)
a=m.M
*_i32(a,uint32(l0)+104)=0
Fn18832(m,e,64)
a=m.M
A=m.ExcPending
if A!=0{goto i
}
l= *_i32(a,uint32(l0))
c=16
d= -16711936
b=8
*_i32(a,uint32(l1))=int32(uint32((l^base.I32_rotr(l,c))&d)>>(uint(b)%32))^base.I32_rotr(l,b)
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=int32(uint32((n^base.I32_rotr(n,c))&d)>>(uint(b)%32))^base.I32_rotr(n,b)
o= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=int32(uint32((o^base.I32_rotr(o,c))&d)>>(uint(b)%32))^base.I32_rotr(o,b)
p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=int32(uint32((p^base.I32_rotr(p,c))&d)>>(uint(b)%32))^base.I32_rotr(p,b)
q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=int32(uint32((q^base.I32_rotr(q,c))&d)>>(uint(b)%32))^base.I32_rotr(q,b)
r= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=int32(uint32((r^base.I32_rotr(r,c))&d)>>(uint(b)%32))^base.I32_rotr(r,b)
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=int32(uint32((s^base.I32_rotr(s,c))&d)>>(uint(b)%32))^base.I32_rotr(s,b)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=int32(uint32((t^base.I32_rotr(t,c))&d)>>(uint(b)%32))^base.I32_rotr(t,b)
*_i32(a,uint32(l2))=32
y=1
goto b
c:i=h
goto f
d:base.MemoryFill(m,e+h,int32(0),u)
goto e
g:base.MemoryFill(m,i+e,int32(0),v)
goto h
i:return 0
}
func Fn21120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,r,g,s,t,u,h,v,i,w,c,x,y,z,A,B int32
var C,d,D,E,F,G,j,H,k,I,e,J,K,L,N,l int32
var O,P,f,Q,R,S,T,n,U,V,b,W,X,Y,Z,o int32
var aa,ab,ac,ad,ae,af,p,ag int32
_,_,_,_=D,Q,X,ac
if l3!=0{goto d
}
if l4&1!=0{goto e
}
if l4&2!=0{goto f
}
if l4&132!=0{goto g
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9118415,1527,8982422)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p=0
Fn17930(m,57,524550,p,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1527,8982422)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
e:if l2==0{goto h
}
i=0
w= *_i32(a,uint32(l0))
c=Fn20062(m,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{d=i
goto b
}
if l5!=0{goto i
}
j:A= *_i32(a,uint32(l0)+12)
B=Fn19122(m,13350,l0,9171599,c,l2,A,11782,l0+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=base.B2i32(0<B)
b:D=Fn17198(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return d
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
i:y=Fn18940(m,l0+16,l5,l6)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=i
goto b
}
goto j
f:if l2==0{goto k
}
k=0
I= *_i32(a,uint32(l0))
e=Fn20062(m,I,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if e==0{f=k
goto c
}
if l5!=0{goto l
}
m:N= *_i32(a,uint32(l0)+12)
l=0
O=Fn19122(m,13351,l0,9172263,e,l2,N,l,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=base.B2i32(0<O)
c:Q=Fn17198(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return f
k:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=0
Fn17930(m,57,786690,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
l:K=Fn18940(m,l0+16,l5,l6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{f=k
goto c
}
goto m
g:if l2==0{goto n
}
V= *_i32(a,uint32(l0))
b=Fn20062(m,V,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto o
}
Z= *_i32(a,uint32(l0)+12)
o=0
aa=Fn19122(m,13352,l0,9209564,b,l2,Z,o,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn17198(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return base.B2i32(0<aa)
n:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=0
Fn17930(m,57,786690,n,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
o:X=Fn17198(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
}
func Fn21347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,r,g,s,t,u,h,v,i,w,c,x,y,z,A,B int32
var C,d,D,E,F,G,j,H,k,I,e,J,K,L,N,l int32
var O,P,f,Q,R,S,T,n,U,V,b,W,X,Y,Z,o int32
var aa,ab,ac,ad,ae,af,p,ag int32
_,_,_,_=D,Q,X,ac
if l3!=0{goto d
}
if l4&1!=0{goto e
}
if l4&2!=0{goto f
}
if l4&132!=0{goto g
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9118415,1736,8982615)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p=0
Fn17930(m,57,524550,p,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1736,8982615)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
e:if l2==0{goto h
}
i=0
w= *_i32(a,uint32(l0))
c=Fn20062(m,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{d=i
goto b
}
if l5!=0{goto i
}
j:A= *_i32(a,uint32(l0)+12)
B=Fn19122(m,13350,l0,9171599,c,l2,A,11782,l0+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=base.B2i32(0<B)
b:D=Fn17198(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return d
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
i:y=Fn18940(m,l0+16,l5,l6)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=i
goto b
}
goto j
f:if l2==0{goto k
}
k=0
I= *_i32(a,uint32(l0))
e=Fn20062(m,I,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if e==0{f=k
goto c
}
if l5!=0{goto l
}
m:N= *_i32(a,uint32(l0)+12)
l=0
O=Fn19122(m,13351,l0,9172263,e,l2,N,l,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=base.B2i32(0<O)
c:Q=Fn17198(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return f
k:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=0
Fn17930(m,57,786690,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
l:K=Fn18940(m,l0+16,l5,l6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{f=k
goto c
}
goto m
g:if l2==0{goto n
}
V= *_i32(a,uint32(l0))
b=Fn20062(m,V,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto o
}
Z= *_i32(a,uint32(l0)+12)
o=0
aa=Fn19122(m,13352,l0,9209564,b,l2,Z,o,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn17198(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return base.B2i32(0<aa)
n:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=0
Fn17930(m,57,786690,n,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
o:X=Fn17198(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
}
func Fn21557(m*base.Module,l0 int32)int32{a:=m.M
var l,b,n,o,p,d,q,e,f,r,g,h,c,i,s,t int32
var j,u,k,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int64
l= *_i32(a,uint32(l0)+144)
b=Fn18827(m,168,9130928,56)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+144)=l
e= *_i32(a,uint32(l0))
if e!=0{goto d
}
e:g=4
h=b+g
c=l0+g
i= *_i32(a,uint32(c)+4)
if i!=0{goto f
}
j=0
g: *_i32(a,uint32(h)+4)=j
u= *_i32(a,uint32(c))
*_i32(a,uint32(h))=u
k=1
h:if k==0{goto b
}
S= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+72)=S
T= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+64)=T
U= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+56)=U
V= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=V
W= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=W
X= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=X
Y= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=Y
Z= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=Z
aa= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=aa
ab= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+88)=ab
ac= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(b)+96)=ac
ad= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(b)+104)=ad
ae= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(b)+112)=ae
af= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(b)+120)=af
ag= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(b)+128)=ag
ah= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(b)+136)=ah
v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=v
w= *_i32(a,uint32(l0)+148)
x= *_i32(a,uint32(l0)+156)
y=Fn20074(m,w,x,b+148,b+156)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A= *_i32(a,uint32(l0)+152)
B= *_i32(a,uint32(l0)+160)
C=Fn20074(m,A,B,b+152,b+160)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
E= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(b)+164)=E
return b
a:return 0
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9130928,58,8436317)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,57,786688,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
b:F= *_i32(a,uint32(b)+144)
G= *_i32(a,uint32(b))
Fn18459(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn20067(m,b+4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+148)
K= *_i32(a,uint32(b)+156)
Fn18831(m,J,K,9130928,73)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+152)
O= *_i32(a,uint32(b)+160)
Fn18831(m,N,O,9130928,74)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18832(m,b,168)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+144)=F
Fn18829(m,b,9130928,85)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
d:f=Fn18460(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=f
if f==0{goto b
}
goto e
f:s=Fn17989(m,i)
a=m.M
if s!=0{t= *_i32(a,uint32(c)+4)
j=t
goto g
}
k=0
goto h
}
func Fn22122(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,C,c,D,E,F,f,g,e,G,H,I,h,J,K int32
var L int32
var az,N,i,j,k,O,P,l,Q,n,R,S,T,U,V,W int64
var X,Y,o,Z,aa,ab,ac,ad,ae,p,q,r,s,af,t,u int64
var v,ag,ah,w,ai,x,aj,ak,al,am,an,ao,ap,aq,y,ar int64
var as,z,at,A,B,au,av,aw,ax,ay int64
if l2!=0{goto b
}
c:return 1
b:a=l0+8
az= *(*int64)(unsafe.Add(b,uint32(a)))
*(*int64)(unsafe.Add(b,uint32(a)))=az+base.I64_extend_i32_u(l2)
N= *(*int64)(unsafe.Add(b,uint32(a)+32))
i= *(*int64)(unsafe.Add(b,uint32(a)+24))
j= *(*int64)(unsafe.Add(b,uint32(a)+16))
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
d= *(*int32)(unsafe.Add(b,uint32(a)+40))
if d!=0{goto d
}
f=l1
g=l2
p=N
q=k
r=j
s=i
e:e=g&7
G=g& -8
H=f+G
if G!=0{goto f
}
av=p
aw=q
ax=r
ay=s
g:if e==0{goto a
}
if e==0{goto a
}
base.MemoryCopy(m,l0+64,H,e)
a: *(*int64)(unsafe.Add(b,uint32(a)+32))=av
*(*int64)(unsafe.Add(b,uint32(a)+24))=ay
*(*int64)(unsafe.Add(b,uint32(a)+16))=ax
*(*int64)(unsafe.Add(b,uint32(a)+8))=aw
*(*int32)(unsafe.Add(b,uint32(a)+40))=e
h:goto c
d:C=d+a+56
c=8-d
if uint32(l2)<uint32(c){goto i
}
if c!=0{goto j
}
k:O= *(*int64)(unsafe.Add(b,uint32(a)+56))
P=O^N
D= *(*int32)(unsafe.Add(b,uint32(a)+48))
if D!=0{goto l
}
ab=P
ac=k
ad=j
ae=i
m:f=l1+c
g=l2-c
p=ab
q=ac^O
r=ad
s=ae
goto e
i:if l2!=0{goto n
}
o: *(*int32)(unsafe.Add(b,uint32(a)+40))=d+l2
goto h
n:base.MemoryCopy(m,C,l1,l2)
goto o
j:base.MemoryCopy(m,C,l1,c)
goto k
l:E=D
l=P
Q=k
n=j
R=i
p:S=l+R
T=Q+n
U=T^base.I64_rotl(n,int64(13))
V=S+U
W=V^base.I64_rotl(U,int64(17))
X=base.I64_rotl(l,int64(16))^S
Y=32
o=X+base.I64_rotl(T,Y)
Z=base.I64_rotl(X,int64(21))^o
aa=base.I64_rotl(V,Y)
F=E-1
if F!=0{E=F
l=Z
Q=o
n=W
R=aa
goto p
}
ab=Z
ac=o
ad=W
ae=aa
goto m
f:I= *(*int32)(unsafe.Add(b,uint32(a)+48))
h=f
af=p
t=q
u=r
v=s
q:ag= *(*int64)(unsafe.Add(b,uint32(h)))
ah=ag^af
if I!=0{goto r
}
z=ah
at=t
A=u
B=v
s:au=at^ag
L=h+8
if L!=H{h=L
af=z
t=au
u=A
v=B
goto q
}
av=z
aw=au
ax=A
ay=B
goto g
r:J=I
w=ah
ai=t
x=u
aj=v
t:ak=w+aj
al=ai+x
am=al^base.I64_rotl(x,int64(13))
an=ak+am
ao=an^base.I64_rotl(am,int64(17))
ap=base.I64_rotl(w,int64(16))^ak
aq=32
y=ap+base.I64_rotl(al,aq)
ar=base.I64_rotl(ap,int64(21))^y
as=base.I64_rotl(an,aq)
K=J-1
if K!=0{J=K
w=ar
ai=y
x=ao
aj=as
goto t
}
z=ar
at=y
A=ao
B=as
goto s
}
func Fn22363(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,E,b,F,G,r,H,s,I,J,t,K,u,L,N,v int32
var w,O,P,x,g,Q,R,S,T,U,V,h,y,i,W,X int32
var Y,Z,aa,ab,j,z,ac,ad,ae,k,af,d,l,A,B,C int32
var n,ag,ah,ai,aj,o,p,ak,f,q,al,am,D,an,ao,ap int32
var c int32
e=0
E=m.G0
b=E-32
m.G0=b
if l1==e{goto h
}
s= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=s+1
if base.B2i32(0<s)==0{goto i
}
u=0
*_i32(a,uint32(l0)+528)=u
*_i32(a,uint32(l0)+264)=u
*_i32(a,uint32(l0)+4)=l1
L=int32(*_u8(a,uint32(l0)+272))
N=L&226
*_u8(a,uint32(l0)+272)=uint8(N)
v=l0+8
w=Fn18863(m,b+4,v,256)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l1)+76)
switch P-2{case 0:goto j
case 1:goto k
default:}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9129973,312,8498718)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
D=0
Fn17930(m,57,786691,D,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn18343(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
Fn18876(m,b+4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=e
b:m.G0=b+32
return c
h:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9129973,277,8498718)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=0
Fn17930(m,57,114,r,r)
a=m.M
H=m.ExcPending
if H==0{c=e
goto b
}
a:return 0
i:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9129973,282,8498718)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
t=0
Fn17930(m,57,786691,t,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=e
goto b
l:k=l0+264
if k==0{goto m
}
af= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(k))=af
m:d=b+4
l=0
A= *_i32(a,uint32(d)+4)
if A==l{goto n
}
n=A
o:ag=int32(*_u8(a,uint32(d)+24))
if ag&1!=0{goto p
}
aj= *_i32(a,uint32(d)+8)
o=n+aj
d:p=o
q:Fn18876(m,b+4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=1
if p==0{c=f
goto b
}
q= *_i32(a,uint32(k))
if q==0{c=f
goto b
}
if q==0{c=f
goto b
}
base.MemoryCopy(m,v,p,q)
c=f
goto b
c:Fn18876(m,b+4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=1
goto b
e:if z==0{goto c
}
ac=Fn18868(m,b+4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto l
}
goto c
k:if w==0{goto c
}
y=0
i=b+4
W=Fn21668(m,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{j=y
goto f
}
Y=Fn21663(m,i,-1,24557835,5)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{j=y
goto f
}
aa=Fn21669(m,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
j=base.B2i32(aa!=0)
f:z=j
goto e
j:if w==0{goto c
}
x=0
g=b+4
Q=Fn21668(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{h=x
goto g
}
S=Fn21663(m,g,-1,24557830,5)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{h=x
goto g
}
U=Fn21669(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=base.B2i32(U!=0)
g:z=h
goto e
n:B= *_i32(a,uint32(d))
if B==0{o=l
goto d
}
C= *_i32(a,uint32(B)+4)
if C==0{o=l
goto d
}
n=C
goto o
p:ah= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(d)+8)
p=n+ah-ai
goto q
}
func Fn23391(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var b,h,i,j,k,l int64
var n,o,p,g,q,r,c,s,t,u,v,d,w,e,f,x int32
var y int32
b=l2
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
h=int64(*_u32(a,uint32(l0)+8))
g= *_i32(a,uint32(l0)+4)
if uint64(h)<uint64(b+base.I64_extend_i32_u(g)+9){goto d
}
r= *_i32(a,uint32(l0))
c=r+g
if uint64(b)<=11{goto e
}
if uint64(b)<=255{goto f
}
if uint64(b)<=65535{goto g
}
*_u8(a,uint32(c)+4)=uint8(b)
j=int64(uint64(b)>>8)
*_u8(a,uint32(c)+3)=uint8(j)
k=int64(uint64(b)>>16)
*_u8(a,uint32(c)+2)=uint8(k)
l=int64(uint64(b)>>24)
*_u8(a,uint32(c)+1)=uint8(l)
v=l1|224
*_u8(a,uint32(c))=uint8(v)
d=5
a:w= *_i32(a,uint32(l0)+4)
e=d+w
*_i32(a,uint32(l0)+4)=e
if l3==0{goto b
}
f=base.I32_wrap_i64(b)
*_i32(a,uint32(l0)+4)=e+f
if f==0{goto b
}
x= *_i32(a,uint32(l0))
base.MemoryCopy(m,x+e,l3,f)
b:y=m.G0
m.G0=y+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn23397(m,l0,l1,b,l3)
a=m.M
q=m.ExcPending
if q==0{goto b
}
return
e:s=base.I32_wrap_i64(b)<<4|l1
*_u8(a,uint32(c))=uint8(s)
d=1
goto a
f: *_u8(a,uint32(c)+1)=uint8(b)
t=l1|192
*_u8(a,uint32(c))=uint8(t)
d=2
goto a
g: *_u8(a,uint32(c)+2)=uint8(b)
i=int64(uint64(b)>>8)
*_u8(a,uint32(c)+1)=uint8(i)
u=l1|208
*_u8(a,uint32(c))=uint8(u)
d=3
goto a
}
func Fn23397(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var k,h,i,e,d,c,b,l,n,o,p,q,r,s,t,f int32
var u,g,v int32
var j int64
k= *_i32(a,uint32(l0)+4)
h=k+base.I32_wrap_i64(l2)
i= *_i32(a,uint32(l0)+8)
if i!=0{goto d
}
e=100
e:if uint32(e)<uint32(h+9){goto f
}
d=e
g:j=base.I64_extend_i32_u(d)
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0))
if b==0{goto h
}
o= *_i32(a,uint32(c)+356)
if uint32(o)<=uint32(b){goto a
}
p= *_i32(a,uint32(c)+348)
if uint32(p)<=uint32(b){goto i
}
q= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(q){goto a
}
r=int32(*_u16(a,uint32(c)+310))
if uint32(d)<=uint32(r){g=b
goto b
}
a:s=Fn22873(m,c,b,j)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
f=s
j:if f!=0{g=f
goto b
}
u=1
*_u8(a,uint32(l0)+35)=uint8(u)
return
d:e=i<<1
goto e
f:d=h+109
goto g
b: *_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0))=g
Fn23391(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
return
h:l=Fn22872(m,c,j)
a=m.M
n=m.ExcPending
if n==0{f=l
goto j
}
c:return
i:if 129<=uint32(d){goto a
}
g=b
goto b
}
func Fn23548(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,E,b,F,n,G,f,H,c,d,o,g,p,q,r,s int32
var I,J,K,h,t,u,e,v,i,w,x,y,z,L,N,O int32
var j,A,P,Q,B,k,R,S,C,T,U,D int32
_,_,_=I,L,R
l=0
E=m.G0
b=E-32
m.G0=b
F= *_i32(a,uint32(l1)+24)
n=F|131072
*_i32(a,uint32(l1)+24)=n
G= *_i32(a,uint32(l0)+40)
if l<G{goto e
}
D=n
f: *_i32(a,uint32(l1)+24)=D& -131073
m.G0=b+32
return
e:f=l
g:H= *_i32(a,uint32(l0)+36)
c= *_i32(a,uint32(H+f*24))
d= *_i32(a,uint32(c)+20)
if d==0{goto b
}
o= *_i32(a,uint32(d))
if o<=0{goto b
}
g=d+8
p=o
q=0
h:r= *_i32(a,uint32(g))
*_i32(a,uint32(b)+28)=l1
s=0
*_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+16)=15633
*_i32(a,uint32(b)+12)=15632
*_i32(a,uint32(b)+8)=15637
*_i32(a,uint32(b)+4)=s
if r!=0{goto i
}
h=p
j:t=q+1
if t<h{g=g+16
p=h
q=t
goto h
}
b:u= *_i32(a,uint32(c)+12)
if u==0{goto a
}
e= *_i32(a,uint32(u)+20)
if e==0{goto a
}
v= *_i32(a,uint32(e))
if v<=0{goto a
}
i=e+8
w=v
x=0
k:y= *_i32(a,uint32(i))
*_i32(a,uint32(b)+28)=l1
z=0
*_i32(a,uint32(b)+20)=z
*_i32(a,uint32(b)+16)=15633
*_i32(a,uint32(b)+12)=15632
*_i32(a,uint32(b)+8)=15637
*_i32(a,uint32(b)+4)=z
if y!=0{goto l
}
j=w
m:A=x+1
if A<j{i=i+16
w=j
x=A
goto k
}
a:P=int32(*_u8(a,uint32(c)+7))
if P&1==0{goto c
}
Q= *_i32(a,uint32(c)+44)
B= *_i32(a,uint32(Q)+40)
*_i32(a,uint32(b)+28)=l1
k=0
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=15633
*_i32(a,uint32(b)+12)=15632
*_i32(a,uint32(b)+8)=15637
*_i32(a,uint32(b)+4)=k
if B==k{goto c
}
R=Fn23462(m,b+4,B)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
c:C=f+1
T= *_i32(a,uint32(l0)+40)
if C<T{f=C
goto g
}
U= *_i32(a,uint32(l1)+24)
D=U
goto f
i:I=Fn23462(m,b+4,r)
a=m.M
J=m.ExcPending
if J==0{K= *_i32(a,uint32(d))
h=K
goto j
}
d:return
l:L=Fn23462(m,b+4,y)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
O= *_i32(a,uint32(e))
j=O
goto m
}
func Fn23596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,C,k,l,c,D,n,E,v,o,q,f,d,b,e,F int32
var r,G,H,w,x,s,I,J,K,L,g,N,O,P,Q,t int32
var y,R,S,T,z,A,u,p,U,V,W,X,Y,h,i,B int32
_=J
j=0
C=m.G0
k=C-16
m.G0=k
l= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l0)+8)
D=int32(*_u8(a,uint32(l1)+28))
if D&128==j{o=j
goto d
}
if l==0{goto e
}
n=l
g:E=int32(*_u16(a,uint32(n)+55))
if E&3==2{goto h
}
v= *_i32(a,uint32(n)+20)
if v!=0{n=v
goto g
}
o=j
d:if l==0{goto e
}
q=l4
f=l3
d=j
b=l
e= -1
i:if l4!=0{goto j
}
if b==o{h=d
i=e
goto a
}
k:if f==l5{h=d
i=e
goto a
}
r=Fn23620(m,l0,b,l2,0,1,k+12,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=int32(*_u8(a,uint32(b)+55))
if H&8!=0{goto l
}
w=52
m:x=int32(*_u16(a,uint32(b+w)))
s= *_i32(a,uint32(c)+108)
I= *_i32(a,uint32(c)+112)
if I<=s{goto n
}
*_i32(a,uint32(c)+108)=s+1
L= *_i32(a,uint32(c)+104)
g=L+s*20
*_i32(a,uint32(g)+16)=0
*_i32(a,uint32(g)+12)=x
*_i32(a,uint32(g)+8)=r
*_i32(a,uint32(g)+4)=f
*_i32(a,uint32(g))=142
o:N= *_i32(a,uint32(c))
O=int32(*_u8(a,uint32(N)+87))
if O!=0{goto f
}
P= *_i32(a,uint32(c)+104)
Q= *_i32(a,uint32(c)+108)
t=P+Q*20
y=t-19
R=int32(*_u8(a,uint32(y)))
if R!=0{goto p
}
T=250
*_u8(a,uint32(y))=uint8(T)
*_i32(a,uint32(t-4))=b
f:z= *_i32(a,uint32(k)+12)
if z==0{goto c
}
A=z^ -1
u= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(u)+12)
U= *_i32(a,uint32(p)+64)
V= *_i32(a,uint32(p)+68)
if U+V<0{goto q
}
X= *_i32(a,uint32(p)+72)
Y= *_i32(a,uint32(u)+108)
*_i32(a,uint32(X+A<<2))=Y
c:h=b
i=r
a:B= *_i32(a,uint32(b)+20)
if B!=0{q=q+4
f=f+1
d=h
b=B
e=i
goto i
}
e:m.G0=k+16
return
h:o=n
goto d
j:if b==o{h=d
i=e
goto a
}
F= *_i32(a,uint32(q))
if F!=0{goto k
}
h=d
i=e
goto a
b:return
l:w=50
goto m
n:J=Fn23055(m,c,142,f,r,x)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto o
p:Fn23046(m,c,t-20,b,-6)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto f
q:Fn23618(m,p,u,A)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto c
goto c
}
func Fn24091(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,i,S,e,j,o,p,T,U,V,k,W,l,q,n int32
var r,s,c,X,f,g,t,u,h,v,w,x,y,z,A,B int32
var C,b,D,E,F,G,H int32
var I,J,K,Y,Z,L,d,aa,ab,ac,ad,ae,N,O,af,ag int64
var ah,ai,aj,ak,al,P int64
Q= *_i32(a,uint32(l0)+72)
R=int32(*_u16(a,uint32(Q)+4))
i=l0+R*104
S= *_i32(a,uint32(i)+92)
if S==0{goto a
}
e= *_i32(a,uint32(i)+112)
if e==0{goto a
}
j=i+80
I= *_i64(a,uint32(j)+88)
J=int64(*_i32(a,uint32(e)+4))
K=base.I64_rem_u_s(I,J)
o=e+base.I32_wrap_i64(K)<<2+8
p= *_i32(a,uint32(o))
if p==0{goto b
}
l=p
L=J
d=I
c:aa=base.I64_div_u_s(d,L)
q= *_i32(a,uint32(l)+4)
n= *_i32(a,uint32(l))
r=int32(*_u8(a,uint32(n)))
if r==4{goto d
}
s=3
e:if q<=16{goto f
}
c=int32(uint32(q-8)>>(uint(s)%32))
g:ab=base.I64_rem_u_s(aa,base.I64_extend_i32_u(c))
if d==0{goto h
}
f=base.I32_wrap_i64(ab)
g=n+8
if r==4{goto i
}
C=g+f<<3
N= *_i64(a,uint32(C))
if N==0{goto a
}
b=C
D=f
E=c+1
O=N
j:af=int64(*_u8(a,uint32(b)+7))
ag=int64(*_u8(a,uint32(b)+1))
ah=int64(*_u8(a,uint32(b)+2))
ai=int64(*_u8(a,uint32(b)+3))
aj=int64(*_u8(a,uint32(b)+4))
ak=int64(*_u8(a,uint32(b)+5))
al=int64(*_u8(a,uint32(b)+6))
if d==af+(ag<<48|O<<56|ah<<40|ai<<32|aj<<24|ak<<16|al<<8){goto k
}
F=E-1
if F==0{goto a
}
G=base.I32_rem_u_s(D+1,c)
H=g+G<<3
P= *_i64(a,uint32(H))
if P!=0{b=H
D=G
E=F
O=P
goto j
}
a:return 0
b:T= *_i32(a,uint32(l0)+28)
U= *_i32(a,uint32(j))
V= *_i32(a,uint32(U))
k=Fn24094(m,T,base.I64_extend32_s(K)+base.I64_extend_i32_u(V+65536)<<37)
a=m.M
W=m.ExcPending
if W!=0{goto l
}
*_i32(a,uint32(o))=k
if k==0{goto a
}
Y= *_i64(a,uint32(j)+88)
Z=int64(*_i32(a,uint32(e)+4))
l=k
L=Z
d=Y
goto c
l:return 0
d:s=2
goto e
f:c=1
goto g
h:X=int32(*_u8(a,uint32(n)+1))
return X
i:t=g+f<<2
u= *_i32(a,uint32(t))
if u==0{goto a
}
h=t
v=f
w=u
x=c+1
m:ac=int64(*_u8(a,uint32(h)+3))
ad=int64(*_u8(a,uint32(h)+1))
ae=int64(*_u8(a,uint32(h)+2))
if ac|(base.I64_extend_i32_u(w<<24)|ad<<16|ae<<8)==d{goto n
}
y=x-1
if y==0{goto a
}
z=base.I32_rem_u_s(v+1,c)
A=g+z<<2
B= *_i32(a,uint32(A))
if B!=0{h=A
v=z
w=B
x=y
goto m
}
goto a
n:return 1
k:return 1
}
func Fn24348(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,b,L,v,N,p,w,x,c,h,q,O,y,z,A,B int32
var P,Q,R,S,C,r,k,T,U,V,W,X,Y,l,Z,aa int32
var s,ab,ac,ad,ae,D,af,ag,E,F,t,ah,ai,aj,ak,d int32
var n,i,al,am,an,ao,e,ap,G,aq,ar,as,H,I,j,f int32
var u,J,g,o int32
K=m.G0
b=K-288
m.G0=b
L= *_i32(a,uint32(l1)+4)
v=L|8192
*_i32(a,uint32(l1)+4)=v
N= *_i32(a,uint32(l0)+376)
if N!=0{goto k
}
X= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(l1)+8)
l=Fn14016(m,X,v,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l2))=l
if l!= -1{s=l
goto h
}
aa= *(*int32)(unsafe.Add(a,_consts[35]))
if aa==48{o=27
goto g
}
s=l
h:if s== -1{goto l
}
D=0
af= *_i32(a,uint32(l1))
if af!=2{o=D
goto g
}
ag= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(ag)+448)
if E!=0{g=E
goto c
}
F= *_i32(a,uint32(l1)+40)
if F!=0{g=F
goto c
}
t=0
ah=int32(*_u8(a,uint32(l1)+24))
if ah!=254{g=t
goto c
}
ai=int32(*_i8(a,uint32(l1)+25))
if-65<ai{g=t
goto c
}
aj=Fn14051(m,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{g=t
goto c
}
d= *_i32(a,uint32(b)+32)
if d==0{goto m
}
n=d
n:i= *_i32(a,uint32(n)+12)
if i==0{goto b
}
al=int32(*_u16(a,uint32(i)))
if al!=2{goto b
}
am= *_i32(a,uint32(n)+8)
if am&9!=1{goto b
}
an=int32(*_u8(a,uint32(i)+8))
if an!=254{goto b
}
ao=int32(*_i8(a,uint32(i)+9))
if-65<ao{goto b
}
e= *_i32(a,uint32(i)+24)
if e==0{goto b
}
if l0==0{j=e
f=d
goto d
}
ap=int32(*_u8(a,uint32(l0)+1075))
if ap&64==0{j=e
f=d
goto d
}
G= *_i32(a,uint32(l0)+2064)
if G!=0{goto o
}
p: *_i32(a,uint32(b)+16)=e
Fn24489(m,l0,8995603,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+32)
j=e
f=as
d:if f!=0{goto q
}
i:g=j
c: *_i32(a,uint32(l1)+40)=g
o=D
g:m.G0=b+288
return o
k:p=b+32
w=0
x=16392
*_u16(a,uint32(p)+4)=uint16(w)
if l0==0{goto e
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto e
}
h=int32(*_u16(a,uint32(c)+84))
if h==0{goto r
}
q=h<<1
s:O=int32(*_u16(a,uint32(q+(c+84))))
if x==O{goto e
}
y=q-2
if y!=0{q=y
goto s
}
if 14<uint32(h){goto e
}
z=h
t:A=1
*_u16(a,uint32(c+z<<(uint(A)%32))+86)=uint16(x)
*_i32(a,uint32(p))=c
B=h+A
*_u16(a,uint32(c)+84)=uint16(B)
*_u16(a,uint32(p)+4)=uint16(B)
e:P= *_i32(a,uint32(l0)+380)
Q= *_i32(a,uint32(l0)+376)
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,P,0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l2))=R
C=b+32
r=int32(*_u16(a,uint32(C)+4))
if r==0{goto f
}
k= *_i32(a,uint32(C))
if k==0{goto f
}
T= *_i32(a,uint32(k))
if T!=764702{goto f
}
U=int32(*_u16(a,uint32(k)+84))
if uint32(U)<uint32(r){goto f
}
V=r-1
*_u16(a,uint32(k)+84)=uint16(V)
f:W= *_i32(a,uint32(l2))
s=W
goto h
r:z=w
goto t
a:return 0
l:ab= *(*int32)(unsafe.Add(a,_consts[35]))
ac=Fn25408(m,ab,b+32,256)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b))=ac
Fn24486(m,l0,8621829,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
o=7
goto g
j:j=0
f=I
goto d
m:I=0
goto j
u:I=d
goto j
b:H= *_i32(a,uint32(n))
if H!=0{n=H
goto n
}
goto u
o:aq= *_i32(a,uint32(G)+4)
if aq<=0{j=e
f=d
goto d
}
goto p
q:u=f
v:J= *_i32(a,uint32(u))
Fn38023(m,u)
a=m.M
if J!=0{u=J
goto v
}
goto i
goto i
}
func Fn24573(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,s,b,t,h,e,u,v,w,x,i,d,y,j,z,A int32
var B,C,c,D,E,k,F,G,H,I,J,K,l,n,L,o int32
var N,p,O,q,P,Q,R,S,T,U,V int32
var W,r,f int64
g=0
s=m.G0
b=s-32
m.G0=b
W= *_i64(a,uint32(l0)+144)
r=Fn25038(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
h= *_i32(a,uint32(l0)+208)
if h==0{c=g
goto a
}
e=h
g:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+16)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto h
}
d=1
if l0==0{c=d
goto a
}
y=int32(*_u8(a,uint32(l0)+1075))
if y&64==0{c=d
goto a
}
j= *_i32(a,uint32(l0)+2064)
if j!=0{goto i
}
B= *(*int32)(unsafe.Add(a,_consts[121]))
if B<=0{c=d
goto a
}
j:Fn24495(m,l0,8462098,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=d
a:D=int32(*_u16(a,uint32(l0)+277))
if c!=0{goto k
}
l:J=int32(*_u8(a,uint32(l1)+440))
if J&4!=0{goto e
}
if D&256!=0{goto e
}
if r<0{goto m
}
f=r-W
n:if uint64(f)<2000{goto e
}
K= *_i32(a,uint32(l0)+1072)
l=K&1073741824
if 0<=f{goto o
}
if l==0{goto c
}
p= *_i32(a,uint32(l0)+2064)
if p!=0{goto p
}
q:q=9844351
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b)+16)=q
Fn24489(m,l0,8582732,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:if l1==0{goto d
}
switch int32(2){case 0:goto r
case 1:goto s
case 2:goto t
default:}
d: *_i64(a,uint32(l0)+120)=0
U=int32(*_u16(a,uint32(l0)+277))
V=U|2048
*_u16(a,uint32(l0)+277)=uint16(V)
e:m.G0=b+32
return
b:return
h:i= *_i32(a,uint32(e)+4)
if i!=0{e=i
goto g
}
c=g
goto a
i:z= *_i32(a,uint32(j)+4)
if z<=0{c=d
goto a
}
A= *(*int32)(unsafe.Add(a,_consts[121]))
if 0<A{goto j
}
c=d
goto a
k:E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{goto f
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto u
}
v:Fn24489(m,l0,8462059,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
f:H=int32(*_u16(a,uint32(l0)+277))
I=H&65407|128
*_u16(a,uint32(l0)+277)=uint16(I)
goto l
u:F= *_i32(a,uint32(k)+4)
if F<=0{goto f
}
goto v
m:f= -1
goto n
o:if l==0{goto c
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto w
}
x: *_i64(a,uint32(b)+8)=f
o=9844351
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=o
Fn24489(m,l0,8582790,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto c
w:L= *_i32(a,uint32(n)+4)
if L<=0{goto c
}
goto x
p:O= *_i32(a,uint32(p)+4)
if O<=0{goto c
}
goto q
t:S=Fn24323(m,l1)
a=m.M
if S!=0{goto d
}
T= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=T|4
goto d
s:R= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=R|4
goto d
r:Q= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=Q& -5
goto d
}
func Fn24621(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,ar,b,f,as,v,at,K,L,N,au,w,x,av,aw,O int32
var ax,y,ay,az,aA,P,Q,aB,R,S,T,z,U,aC,aD,V int32
var j,aE,aF,A,W,X,aG,Y,Z,B,C,aa,aH,aI,D,ab int32
var aJ,ac,E,aK,ad,ae,af,F,aL,k,l,G,H,n,o,p int32
var aM,aN,c,aO,q,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,ag,a1,a2,a3,h,I,a4,a5,ah,r,a6,a7,a8,a9,ba int32
var ai,bb,d,bc,s,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn int32
var bo,aj,bp,bq,br,i,J,bs,bt,ak,al,g,bu,am,bv,bw int32
var bx,an,by,bz,bA,t,ao,bB,bC,bD,ap,aq,bE,u int32
e=0
ar=m.G0
b=ar-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(f))
if as==e{u=e
goto e
}
v=Fn24334(m,l0,l1)
a=m.M
at=m.ExcPending
if at!=0{goto f
}
K=b+15
L=b+14
N= *_i32(a,uint32(l2)+8)
if N!=0{goto n
}
o:Q=0
*_u8(a,uint32(L))=uint8(Q)
*_u8(a,uint32(K))=uint8(Q)
p:aB=int32(*_u8(a,uint32(b)+15))
R=int32(*_u8(a,uint32(b)+14))
if aB|R&1!=0{goto q
}
a9=int32(*_u8(a,uint32(f)+144))
if a9&16==0{u=e
goto e
}
ba=int32(*_u8(a,uint32(l0)+17))
if ba&2!=0{u=e
goto e
}
ai= *_i32(a,uint32(l0)+8)
bb= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(ai)+4)=l1
d= *_i32(a,uint32(f))
bc=int32(*_u8(a,uint32(d)+1624))
if bc&2!=0{i=0
goto c
}
s=1
bd= *_i32(a,uint32(d)+328)
if bd!=0{i=s
goto c
}
be= *_i32(a,uint32(d)+32)
if be!=0{i=s
goto c
}
bf= *_i32(a,uint32(d)+44)
if bf!=0{i=s
goto c
}
bg=Fn25468(m,d+72)
a=m.M
if bg==0{goto a
}
bh=Fn25468(m,d+104)
a=m.M
if bh==0{goto a
}
bi=Fn25468(m,d+136)
a=m.M
if bi==0{goto a
}
bj=Fn25468(m,d+168)
a=m.M
if bj==0{goto a
}
bk=Fn25468(m,d+200)
a=m.M
if bk==0{goto a
}
bl=Fn25468(m,d+232)
a=m.M
if bl==0{goto a
}
bm=Fn25468(m,d+264)
a=m.M
if bm==0{goto a
}
bn=Fn25468(m,d+296)
a=m.M
if bn!=0{goto r
}
a:bo= *_i32(a,uint32(d)+1516)
if 0<bo{i=s
goto c
}
r:aj=0
bp= *_i32(a,uint32(d)+56)
if bp==aj{i=aj
goto c
}
bq= *_i32(a,uint32(d)+1548)
br= *_i32(a,uint32(d)+1432)
i=base.B2i32(uint32(br)<uint32(bq))
c:if i!=0{goto s
}
J= *_i32(a,uint32(f+40))
if J==0{goto t
}
bs= *_i32(a,uint32(J)+8)
bt= *_i32(a,uint32(J)+12)
ak=base.B2i32(uint32(bt)<=uint32(bs))
u:al=ak^1
v: *_u8(a,uint32(b)+14)=uint8(al)
g= *_i32(a,uint32(f))
bu=int32(*_u8(a,uint32(g)+1624))
if bu&2!=0{t=0
goto g
}
am=1
bv= *_i32(a,uint32(g)+24)
bw= *_i32(a,uint32(g)+1452)
if bv!=bw{t=am
goto g
}
bx=int32(*_u8(a,uint32(g)+1623))
an=int32(*_u8(a,uint32(g)+1624))
if bx|an&8!=0{goto i
}
by= *_i32(a,uint32(g)+56)
if by==0{goto i
}
bz= *_i32(a,uint32(g)+1548)
bA= *_i32(a,uint32(g)+1432)
if uint32(bA)<uint32(bz){t=am
goto g
}
i:t=base.B2i32(an&12==0)
g:ao=base.B2i32(t!=0)
*_u8(a,uint32(b)+15)=uint8(ao)
bB=int32(*_u8(a,uint32(b)+14))
bC=Fn24997(m,l1,l2,v,ao,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto f
}
ap=bb
aq=bC
w:bE= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bE)+4)=ap
u=aq
e:m.G0=b+16
return u
f:return 0
n:au= *_i32(a,uint32(l2))
w=au
x=0
x:av= *_i32(a,uint32(w))
if v==av{goto y
}
P=x+1
if N!=P{w=w+4
x=P
goto x
}
goto o
y:aw= *_i32(a,uint32(l2)+4)
O=aw+x
ax=int32(*_u8(a,uint32(O)))
y=1
ay=ax&y
*_u8(a,uint32(K))=uint8(ay)
az=int32(*_u8(a,uint32(O)))
aA=int32(uint32(az)>>(uint(y)%32))&y
*_u8(a,uint32(L))=uint8(aA)
goto p
q:if l1!=0{goto z
}
Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(Y)+4)=l1
B=0
if R&1==B{G=Z
H=e
n=e
o=B
goto j
}
C=B
aa=Z
A:aH= *_i32(a,uint32(f))
aI= *_i32(a,uint32(aH)+1516)
D=int32(*_u8(a,uint32(b)+14))
if D!=1{k=D
l=e
goto h
}
if C==0{k=D
l=e
goto h
}
ab= *_i32(a,uint32(C)+140)
if ab<0{goto B
}
aJ= *_i32(a,uint32(f))
ac= -1
E=Fn25435(m,aJ,base.I64_extend_i32_s(ab))
a=m.M
if E==0{F=ac
goto k
}
aK=int32(*_u8(a,uint32(E)+92))
if aK&2!=0{F=ac
goto k
}
ad= *_i32(a,uint32(E)+60)
ae=0
if ae<ad{goto C
}
af=ae
D:F=af
k:aL=int32(*_u8(a,uint32(b)+14))
k=aL
l=base.B2i32(F==0)
h:G=aa
H=k
n=l
o=base.B2i32(aI==0)
j:p=1
aM=int32(*_u8(a,uint32(b)+15))
aN=(n|(aM|o))&p
*_u8(a,uint32(b)+15)=uint8(aN)
if base.B2i32(n==0)&(H&p)!=0{r=p
goto l
}
if o==0{goto E
}
F:I= *_i32(a,uint32(f+40))
if I==0{goto G
}
a4= *_i32(a,uint32(I)+8)
a5= *_i32(a,uint32(I)+12)
ah=base.B2i32(uint32(a5)<=uint32(a4))
H:r=ah^1
l: *_u8(a,uint32(b)+14)=uint8(r)
a6=int32(*_u8(a,uint32(b)+15))
a7=Fn24997(m,l1,l2,v,a6,r)
a=m.M
a8=m.ExcPending
if a8!=0{goto f
}
ap=G
aq=a7
goto w
z:S=f+104
T= *_i32(a,uint32(l1)+4)
z=0
U= *_i32(a,uint32(S))
if U==z{A=z
goto m
}
aC= *_i32(a,uint32(S)+8)
aD=base.I32_rem_u_s(T,aC)
V=U+aD<<2
I:j= *_i32(a,uint32(V))
if j==0{A=z
goto m
}
aE= *_i32(a,uint32(j)+8)
if T!=aE{V=j
goto I
}
aF= *_i32(a,uint32(j)+4)
A=aF
m:W= *_i32(a,uint32(l0)+8)
X= *_i32(a,uint32(W)+4)
*_i32(a,uint32(W)+4)=l1
aG=int32(*_u8(a,uint32(b)+14))
if aG!=0{C=A
aa=X
goto A
}
G=X
H=e
n=e
o=0
goto j
B:k=1
l=e
goto h
C:af=ad
goto D
E:c= *_i32(a,uint32(f))
aO=int32(*_u8(a,uint32(c)+1624))
if aO&2!=0{h=0
goto d
}
q=1
aP= *_i32(a,uint32(c)+328)
if aP!=0{h=q
goto d
}
aQ= *_i32(a,uint32(c)+32)
if aQ!=0{h=q
goto d
}
aR= *_i32(a,uint32(c)+44)
if aR!=0{h=q
goto d
}
aS=Fn25468(m,c+72)
a=m.M
if aS==0{goto b
}
aT=Fn25468(m,c+104)
a=m.M
if aT==0{goto b
}
aU=Fn25468(m,c+136)
a=m.M
if aU==0{goto b
}
aV=Fn25468(m,c+168)
a=m.M
if aV==0{goto b
}
aW=Fn25468(m,c+200)
a=m.M
if aW==0{goto b
}
aX=Fn25468(m,c+232)
a=m.M
if aX==0{goto b
}
aY=Fn25468(m,c+264)
a=m.M
if aY==0{goto b
}
aZ=Fn25468(m,c+296)
a=m.M
if aZ!=0{goto J
}
b:a0= *_i32(a,uint32(c)+1516)
if 0<a0{h=q
goto d
}
J:ag=0
a1= *_i32(a,uint32(c)+56)
if a1==ag{h=ag
goto d
}
a2= *_i32(a,uint32(c)+1548)
a3= *_i32(a,uint32(c)+1432)
h=base.B2i32(uint32(a3)<uint32(a2))
d:if h!=0{r=p
goto l
}
goto F
G:ah=1
goto H
s:al=1
goto v
t:ak=1
goto u
}
func Fn24748(m*base.Module,l0 int32){a:=m.M
var aE,b,v,d,w,R,x,e,y,S,T,z,A,U,V,W int32
var h,i,B,j,aF,aG,aH,k,aI,l,aJ,X,aK,aL,aM,aN int32
var aO,Y,Z,aP,aQ,aa,aR,C,ab,D,f,E,ac,ad,F,G int32
var ae,af,ag,n,o,c,p,ah,aS,H,I,J,ai,aj,ak,al int32
var K,q,aT,aU,aV,r,aW,s,aX,am,aY,aZ,a0,a1,a2,an int32
var ao,a3,a4,ap,a5,L,aq,N,g,O,ar,as,P,Q,at,au int32
var av,t,u,aw,a6,a7 int32
var a8,ax,ay,a9,ba,az,aA,aB,bb,bc,aC,aD int64
aE=m.G0
b=aE-32
m.G0=b
v= *_i32(a,uint32(l0)+480)
*_i32(a,uint32(b)+28)=v
if v!=0{goto i
}
j:c=l0+60
p= *_i32(a,uint32(c)+8)
ah= *_i32(a,uint32(c)+4)
if uint32(p)<uint32(ah){goto k
}
l:aj= -1
ak= -1
al=0
m: *_i32(a,uint32(b+28))=ak
*_i32(a,uint32(c)+8)=aj
if al==0{goto g
}
K=l0+16
n:q= *_i32(a,uint32(b)+28)
aT= *_i32(a,uint32(K)+8)
if uint32(q)<uint32(aT){goto o
}
r=0
p:if r!=0{goto q
}
r:s= *_i32(a,uint32(l0)+144)
if s==0{goto a
}
aX=int32(*_u8(a,uint32(s)+1075))
if aX&64==0{goto a
}
am= *_i32(a,uint32(s)+2064)
if am!=0{goto s
}
a0= *(*int32)(unsafe.Add(a,_consts[122]))
if a0<=0{goto a
}
t: *_i32(a,uint32(b))=q
Fn24494(m,s,8443834,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
a:Fn25177(m,K,q)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
an= *_i32(a,uint32(b)+28)
ao=int32(uint32(an)>>6)
a3= *_i32(a,uint32(c)+4)
if uint32(ao)<uint32(a3){goto u
}
v:a5= *_i32(a,uint32(b)+28)
L=0
aq= -1
N=a5+1
g=int32(uint32(N)>>6)
O= *_i32(a,uint32(c)+4)
if uint32(O)<=uint32(g){t=aq
u=L
goto d
}
ar= *_i32(a,uint32(c))
bc= *_i64(a,uint32(ar+g<<3))
aC=int64(uint64(bc)>>(uint(base.I64_extend_i32_u(N))%64))
if aC==0{goto w
}
av=N+base.I32_wrap_i64(base.I64_ctz(aC))
x:t=av
u=1
d: *_i32(a,uint32(b+28))=t
if u!=0{goto n
}
g:m.G0=b+32
return
h:Fn24751(m,l0,aw)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+480)=a7
goto g
i:d=l0+60
w=0
R= -1
x=v+1
e=int32(uint32(x)>>6)
y= *_i32(a,uint32(d)+4)
if uint32(y)<=uint32(e){h=R
i=w
goto e
}
S= *_i32(a,uint32(d))
a8= *_i64(a,uint32(S+e<<3))
ax=int64(uint64(a8)>>(uint(base.I64_extend_i32_u(x))%64))
if ax==0{goto y
}
W=x+base.I32_wrap_i64(base.I64_ctz(ax))
z:h=W
i=1
e: *_i32(a,uint32(b+28))=h
if i!=0{goto A
}
B: *_i32(a,uint32(l0)+480)=0
goto j
C:z=e<<3+S+8
A=T<<6
U=T+y
D:ay= *_i64(a,uint32(z))
if ay==0{goto E
}
W=base.I32_wrap_i64(base.I64_ctz(ay))-A
goto z
y:if e==y-1{h=R
i=w
goto e
}
T=e^ -1
goto C
E:V=U-1
if V!=0{z=z+8
A=A+ -64
U=V
goto D
}
h= -1
i=w
goto e
A:B=l0+16
F:j= *_i32(a,uint32(b)+28)
aF= *_i32(a,uint32(B)+8)
if uint32(j)<uint32(aF){goto G
}
k=0
H:if k!=0{goto I
}
J:l= *_i32(a,uint32(l0)+144)
if l==0{goto c
}
aJ=int32(*_u8(a,uint32(l)+1075))
if aJ&64==0{goto c
}
X= *_i32(a,uint32(l)+2064)
if X!=0{goto K
}
aM= *(*int32)(unsafe.Add(a,_consts[122]))
if aM<=0{goto c
}
L: *_i32(a,uint32(b)+16)=j
Fn24494(m,l,8443834,b+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
c:Fn25177(m,B,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
Y= *_i32(a,uint32(b)+28)
Z=int32(uint32(Y)>>6)
aP= *_i32(a,uint32(d)+4)
if uint32(Z)<uint32(aP){goto M
}
N:aR= *_i32(a,uint32(b)+28)
C=0
ab= -1
D=aR+1
f=int32(uint32(D)>>6)
E= *_i32(a,uint32(d)+4)
if uint32(E)<=uint32(f){n=ab
o=C
goto f
}
ac= *_i32(a,uint32(d))
ba= *_i64(a,uint32(ac+f<<3))
az=int64(uint64(ba)>>(uint(base.I64_extend_i32_u(D))%64))
if az==0{goto O
}
ag=D+base.I32_wrap_i64(base.I64_ctz(az))
P:n=ag
o=1
f: *_i32(a,uint32(b+28))=n
if o!=0{goto F
}
goto B
G:aG= *_i32(a,uint32(B))
aH= *_i32(a,uint32(aG+j<<2))
k=aH
goto H
I:aI= *_i32(a,uint32(k))
if aI== -1059136595{aw=k
goto h
}
goto J
K:aK= *_i32(a,uint32(X)+4)
if aK<=0{goto c
}
aL= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<aL{goto L
}
goto c
b:return
M:aQ= *_i32(a,uint32(d))
aa=aQ+Z<<3
a9= *_i64(a,uint32(aa))
*_i64(a,uint32(aa))=a9&base.I64_rotl(int64(-2),base.I64_extend_i32_u(Y))
goto N
Q:F=f<<3+ac+8
G=ad<<6
ae=ad+E
R:aA= *_i64(a,uint32(F))
if aA==0{goto S
}
ag=base.I32_wrap_i64(base.I64_ctz(aA))-G
goto P
O:if f==E-1{n=ab
o=C
goto f
}
ad=f^ -1
goto Q
S:af=ae-1
if af!=0{F=F+8
G=G+ -64
ae=af
goto R
}
n= -1
o=C
goto f
k:aS= *_i32(a,uint32(c))
H=p
I=aS+p<<3
J=0-p<<6
T:aB= *_i64(a,uint32(I))
if aB!=0{goto U
}
ai=H+1
if ah!=ai{H=ai
I=I+8
J=J+ -64
goto T
}
goto l
U:aj=H
ak=base.I32_wrap_i64(base.I64_ctz(aB))-J
al=1
goto m
o:aU= *_i32(a,uint32(K))
aV= *_i32(a,uint32(aU+q<<2))
r=aV
goto p
q:aW= *_i32(a,uint32(r))
if aW== -1059136595{aw=r
goto h
}
goto r
s:aY= *_i32(a,uint32(am)+4)
if aY<=0{goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[122]))
if 0<aZ{goto t
}
goto a
u:a4= *_i32(a,uint32(c))
ap=a4+ao<<3
bb= *_i64(a,uint32(ap))
*_i64(a,uint32(ap))=bb&base.I64_rotl(int64(-2),base.I64_extend_i32_u(an))
goto v
V:P=g<<3+ar+8
Q=as<<6
at=as+O
W:aD= *_i64(a,uint32(P))
if aD==0{goto X
}
av=base.I32_wrap_i64(base.I64_ctz(aD))-Q
goto x
w:if g==O-1{t=aq
u=L
goto d
}
as=g^ -1
goto V
X:au=at-1
if au!=0{P=P+8
Q=Q+ -64
at=au
goto W
}
t= -1
u=L
goto d
}
func Fn24968(m*base.Module,l0 int32)int32{a:=m.M
var y,b,l,z,d,g,A,B,n,C,D,E,h,o,e,p int32
var F,G,H,i,I,q,J,K,L,j,N,O,r,P,Q,R int32
var S,T,U,s,k,t,V,W,u,X,v,w,Y,Z,aa,f int32
var ab,ac,x,ad,ae,af,ag,ah,c int32
y=m.G0
b=y-16
m.G0=b
l=2
if l0==0{c=l
goto b
}
z= *_i32(a,uint32(l0)+16)
if z==0{c=l
goto b
}
d=l0+212
g= *_i32(a,uint32(d))
if g==0{goto i
}
A= *_i32(a,uint32(g)+8)
B= *_i32(a,uint32(g)+12)
n=base.B2i32(uint32(B)<=uint32(A))
j:if n==0{goto k
}
P=Fn25144(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
R= *_i32(a,uint32(l0)+16)
S=int32(*_i8(a,uint32(R)+457))
T=Fn24336(m,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=T
b:m.G0=b+16
return c
c:ag=Fn24970(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=ag
goto b
e:c=81
goto b
d:s=int32(*_u16(a,uint32(l0)+277))
if s&96==32{goto l
}
u=s
m:if u&352!=96{goto n
}
X=int32(*_u8(a,uint32(l0)+279))
if X&8==0{goto c
}
v=2
if l0==0{f=v
goto f
}
w= *_i32(a,uint32(l0)+16)
if w==0{f=v
goto f
}
Y=int32(*_i8(a,uint32(w)+457))
Z=Fn24301(m,l0,Y,b+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=Z
f:if f!=0{goto o
}
af=int32(*_u8(a,uint32(b)+12))
if af==1{goto c
}
goto e
i:n=1
goto j
k:C=Fn24285(m,d,b+12,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto g
}
p:E= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(b)+8)
o= *_i32(a,uint32(l0)+244)
if uint32(o)<uint32(h){goto q
}
e=h
r:p=Fn24969(m,l0,E,h,e,b+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if p!=0{c=p
goto b
}
G= *_i32(a,uint32(b)+4)
Fn24286(m,d,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i= *_i32(a,uint32(b)+4)
if e!=0{goto s
}
t:J= *_i32(a,uint32(b)+8)
if uint32(i)<uint32(J){goto g
}
K=Fn24285(m,d,b+12,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto p
}
g:j= *_i32(a,uint32(d))
if j==0{goto u
}
N= *_i32(a,uint32(j)+8)
O= *_i32(a,uint32(j)+12)
r=base.B2i32(uint32(O)<=uint32(N))
v:if r==0{goto e
}
goto d
a:return 0
q:e=o
goto r
s:I= *_i32(a,uint32(l0)+244)
if uint32(e)<uint32(i){goto w
}
q=i
x: *_i32(a,uint32(l0)+244)=I-q
goto t
w:q=e
goto x
u:r=1
goto v
l:k=0
*_u8(a,uint32(b)+8)=uint8(k)
t=Fn24969(m,l0,b+8,k,k,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if t!=0{c=t
goto b
}
W=int32(*_u16(a,uint32(l0)+277))
u=W
goto m
n:c=0
goto b
o:ab=int32(*_u8(a,uint32(l0)+279))
if ab&16==0{c=f
goto b
}
ac=int32(*_u8(a,uint32(l0)+1075))
if ac&64==0{goto c
}
x= *_i32(a,uint32(l0)+2064)
if x!=0{goto y
}
h: *_i32(a,uint32(b))=f
Fn24489(m,l0,9464994,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
y:ad= *_i32(a,uint32(x)+4)
if ad<=0{goto c
}
goto h
goto h
}
func Fn25861(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,l,n,C,o,D,E,h,i,F,c,e,G,p,q int32
var H,r,I,J,K,L,N,f,g,s,t,u,O,j,P,v int32
var k,w,x,y,z,Q,R,S,T,d,U,V,W,X,A,Y int32
var Z int32
_,_=L,V
B=m.G0
b=B-1536
m.G0=b
l= *_i32(a,uint32(l0)+216)
if l&2!=0{goto e
}
if l&4!=0{d=8995446
goto b
}
n=int32(*_u8(a,uint32(l0)+439))
if n&2==0{goto f
}
C=base.I32_rem_u_s(l2,int32(3))
o=9018971
if 768<uint32(l2){d=o
goto b
}
if C!=0{d=o
goto b
}
if n!=3{goto g
}
E=int32(*_u8(a,uint32(l0)+440))
h=int32(1)<<(uint(E)%32)
h:i=3
F=base.I32_div_u_s(l2&65535,i)
if uint32(h*i)<uint32(l2){goto i
}
c=F
j:e=c*3
Fn25836(m,l0,b+768,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e==0{goto c
}
p= *_i32(a,uint32(l0)+220)
q=768
H=int32(*_u8(a,uint32(l0)+391))
if H&32!=0{goto k
}
r=base.B2i32(p&2048==0)
l:if r==0{goto c
}
I= *_i32(a,uint32(l0)+416)
J=Fn14991(m,I,b+768,e)
a=m.M
*_i32(a,uint32(l0)+416)=J
c:K=int32(*_u8(a,uint32(l0)+439))
L=Fn25846(m,l0,l2-e,base.B2i32(K!=3))
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto d
}
f=0
if c!=1{goto m
}
w=f
x=f
n:y=b+x*3
z=b+768+w
Q=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(Q)
R=int32(*_u16(a,uint32(z+1)))
*_u16(a,uint32(y)+1)=uint16(R)
d:S= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=S|2
Fn25889(m,l0,l1,b,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
A=i
o:m.G0=b+1536
return A
p:Fn25845(m,l0,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn25812(m,l0,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:U=int32(*_u8(a,uint32(l0)+439))
if U==3{goto p
}
V=Fn25846(m,l0,l2,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn25816(m,l0,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A=0
goto o
e:d=8897367
goto b
f:d=9278332
goto b
g:D= *_i32(a,uint32(l0)+356)
if D&67108896!=0{d=8995446
goto b
}
h=256
goto h
i:c=h
goto j
a:return 0
k:r=base.B2i32(p&q!=q)
goto l
m:g=f
s=f
q:t=g+b
u=b+768+g
O=int32(*_u16(a,uint32(u)))
*_u16(a,uint32(t))=uint16(O)
j=2
P= *_i32(a,uint32(u+j))
*_i32(a,uint32(t+j))=P
v=g+6
k=s+j
if c&-2!=k{g=v
s=k
goto q
}
if c&1==0{goto d
}
w=v
x=k
goto n
}
func Fn27142(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var G,H,I,J,g,K,L,N,O,P,Q,R,S,T,h,i int32
var j,U,k,l,n,o,V,p,q,r,W,X,Y,Z,aa,f int32
var ab,b,ac,ad,ae,s,af,ag,t,ah,u,v,w,x,y,z int32
var A,B,C,D,E,F,c,d,e,ai,aj int32
G=m.G0
H=m.G4
if G-H<65536{goto c
}
I=m.G0
m.G0=I-32
if l4!=0{goto d
}
Q=int32(*_u8(a,uint32(l5)+uint32(_consts[123])))
R=int32(*_u8(a,uint32(l5)+uint32(_consts[124])))
S=int32(*_u8(a,uint32(l5)+uint32(_consts[125])))
T=int32(*_u8(a,uint32(int32(int64(l3+l7>>(uint(Q)%32))+int64(l6>>(uint(R)%32)<<(uint(S)%32)))+134)))
h=T
e:i=int32(*_u8(a,uint32(l5)+uint32(_consts[126])))
j= *_i32(a,uint32(l1)+4092)
if j<0{goto f
}
k=i
g:l=k>>2
n=int32(*_u8(a,uint32(l5)+uint32(_consts[127])))
o= *_i32(a,uint32(l1)+4084)
if o<0{goto h
}
p=n
i:q=p>>2
if l<=l6{goto a
}
if q<=l7{goto a
}
r=0
if base.B2i32(l4==r)&base.B2i32(l9!=h&255)==r{goto j
}
u=l9<<2
v= *_i32(a,uint32(u)+uint32(_consts[128]))
w=q-l7
if v<w{goto k
}
x=w
l:y= *_i32(a,uint32(u)+uint32(_consts[129]))
z=l-l6
if y<z{goto m
}
A=z
n:B=int32(*_u8(a,uint32(l9)+uint32(_consts[130])))
C=B<<2
D= *_i32(a,uint32(C)+uint32(_consts[129]))
E= *_i32(a,uint32(C)+uint32(_consts[128]))
F=l8
c=0
o:if A<=c{goto a
}
d=0
e=F
p:if x<=d{goto q
}
Fn27142(m,l0,l1,l2,l3,0,l5,l6+c,d+l7,e,B,l10)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
d=d+E
e=e+D*E
goto p
c:base.Wasm_trap_unreachable()
for{}
r:aj=m.G0
m.G0=aj+32
return
d:J=int32(*_u8(a,uint32(l3)))
g=l1+l4*1336
K= *_i32(a,uint32(g+20))
L= *_i32(a,uint32(g+24))
N=int32(*_u8(a,uint32(J<<2+24791040+K<<1+L)))
O=int32(*_u8(a,uint32(N)+uint32(_consts[131])))
P=Fn27033(m,O)
a=m.M
h=P
goto e
f:U= *_i32(a,uint32(l1+l4*1336+24))
k=j>>(uint(U+3)%32)+i
goto g
h:V= *_i32(a,uint32(l1+l4*1336+20))
p=o>>(uint(V+3)%32)+n
goto i
a:goto r
j:W= *_i32(a,uint32(l1)+uint32(_consts[132]))
m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l4,l6,l7,l9)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(l1)+uint32(_consts[133]))
m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l4,l6,l7,l9)
a=m.M
Z=m.ExcPending
if Z==0{aa= *_i32(a,uint32(l10))
f=2
ab= *_i32(a,uint32(l1+l4<<(uint(f)%32))+uint32(_consts[134]))
b=l1+l4<<1
ac=int32(*_u16(a,uint32(b)+uint32(_consts[135])))
ad=int32(*_u16(a,uint32(ab+ac<<(uint(f)%32))))
*_i32(a,uint32(l10))=aa+ad
ae=int32(*_u16(a,uint32(b)+uint32(_consts[136])))
s=l9<<(uint(f)%32)
af= *_i32(a,uint32(s)+uint32(_consts[137]))
ag= *_i32(a,uint32(s)+uint32(_consts[138]))
t=ae+af*ag
*_u16(a,uint32(b)+uint32(_consts[136]))=uint16(t)
ah=int32(uint32(t&65520)>>4)
*_u16(a,uint32(b)+uint32(_consts[135]))=uint16(ah)
goto a
}
b:return
k:x=v
goto l
m:A=y
goto n
q:F=e
c=c+D
goto o
}
func Fn29133(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,O,e,r,s,t,u,v,w,x,y,z,A,i,P,Q int32
var B,b,d,f,j,k,l,C,R,S,T,g,U,V,W,X int32
var Y,Z,h,n,aa,o,ab,D,E,F,ac,ad,ae,af,ag,ah int32
var G,H,ai,aj,I,J,p,K,L,ak,q,al,am,N int32
var an int64
c=0
O=m.G0
e=O-16
m.G0=e
r=l0+224
s= -1
t=c
u=c
v=c
w=c
x=c
y=c
z=c
d:if s!=1{goto e
}
b=u
d=v
f=w
j=x
k=y
l=z
C=t
f:if C!=0{N=0
goto g
}
*_i32(a,uint32(l0)+220)=1
R= *_i32(a,uint32(b)+uint32(_consts[139]))
if R!=0{goto h
}
Y= *_i32(a,uint32(d))
*_i32(a,uint32(Y)+uint32(_consts[140]))=0
a:Z= *_i32(a,uint32(l0)+396)
h=Z
i:if h<f*j{goto j
}
ae= *_i32(a,uint32(d))
af= *_i32(a,uint32(ae)+uint32(_consts[140]))
ag= *_i32(a,uint32(b)+uint32(_consts[141]))
ah=int32(*_u8(a,uint32(ag)+77))
if ah!=0{goto k
}
G=3
l:H=0
ai=int32(*_u8(a,uint32(b)+uint32(_consts[142])))
Fn27549(m,af,G,H,H,ai)
a=m.M
am= *_i32(a,uint32(d))
*_i32(a,uint32(am)+uint32(_consts[140]))=0
N=1
g: *_i32(a,uint32(l0)+220)=0
m.G0=e+16
return N
e:A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(A)+uint32(_consts[143]))=l0+12
i= *_i32(a,uint32(l0))
P= *_i32(a,uint32(i)+uint32(_consts[144]))
Q= *_i32(a,uint32(i)+uint32(_consts[145]))
B=e+12
if B!=0{*_i32(a,uint32(r)+4)=1
*_i32(a,uint32(r))=B
b=i
d=l0+4
f=Q
j=P
k=A+7076
l=i+259060
C=0
goto f
}
base.Wasm_trap_unreachable()
for{}
b:aj=int32(m.ExcTag)
an=int64(m.ExcVals[0])
m.ExcPending=0
if aj==0{goto m
}
m.ExcPending=1
n:return 0
h:S= *_i32(a,uint32(b)+uint32(_consts[141]))
T=int32(*_u8(a,uint32(S)+28))
g=Fn26113(m,1,124)
a=m.M
if g!=0{goto o
}
p:V= *_i32(a,uint32(d))
*_i32(a,uint32(V)+uint32(_consts[140]))=g
if g!=0{goto a
}
W= *_i32(a,uint32(k))
Fn26098(m,W,2,9306008,0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
o: *_u8(a,uint32(g)+1)=uint8(T)
U=0
*_u8(a,uint32(g))=uint8(U)
goto p
j:n= *_i32(a,uint32(d))
aa= *_i32(a,uint32(b)+uint32(_consts[146]))
o=base.I32_div_s(h,f)
ab= *_i32(a,uint32(l))
D=23792
E=h-o*f
F=aa+o*ab*D+E*D+32
*_i32(a,uint32(n)+uint32(_consts[147]))=F
*_i32(a,uint32(n)+uint32(_consts[148]))=F
Fn27570(m,b,n,o,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(b)+uint32(_consts[149]))
h=ad+h
goto i
k:G=1
goto l
m:I=int32(an)
m.G0=e
J= *_i32(a,uint32(I+4))
p= *_i32(a,uint32(I))
K=e+12
L= *_i32(a,uint32(p)+4)
if L==0{goto c
}
if K==0{goto c
}
ak= *_i32(a,uint32(p))
if ak==K{goto q
}
q=0
r:if q==0{goto s
}
s=q
t=J
u=b
v=d
w=f
x=j
y=k
z=l
goto d
c:base.Wasm_trap_unreachable()
for{}
q:q=L
goto r
s:Fn14365(m,p,J)
a=m.M
al=m.ExcPending
if al!=0{goto n
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64){a:=m.M
var c,y,b,z,d,A,g,h,B,C,D,E,F,G,H,I int32
var i,J,j,K,k,l,n,o,p,L,q,N,r,O,s,t int32
var u,P,v,Q,w,R,e int32
var f,x,S int64
c=0
y=m.G0
b=y-1248
m.G0=b
z= *_i32(a,uint32(l1)+uint32(_consts[150]))
d= *_i32(a,uint32(z))
*_i64(a,uint32(b)+1240)=l6
A= *_i32(a,uint32(l1)+352)
g= *_i32(a,uint32(l1)+uint32(_consts[151]))
h=b+1080
base.MemoryCopy(m,h,d,int32(160))
*_u16(a,uint32(d)+130)=uint16(c)
B=65280
*_u16(a,uint32(d)+16)=uint16(B)
*_u16(a,uint32(d)+2)=uint16(c)
*_u8(a,uint32(b)+40)=uint8(c)
f=9223372036854775807
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=2147483647
C=int32(*_u8(a,uint32(l2)+uint32(_consts[152])))
D= *_i32(a,uint32(l1+C*52)+uint32(_consts[153]))
Fn29324(m,l0,l1,l2,D,h,g,b+1240,b+8,c,b+16,b+40,c,l4,b+48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+8)
if F!=2147483647{goto b
}
c: *_i64(a,uint32(l5)+16)=9223372036854775807
d:m.G0=b+1248
return
a:return
e:H=int32(*_u8(a,uint32(l2)+uint32(_consts[154])))
I=int32(*_u8(a,uint32(l2)+uint32(_consts[155])))
i= *_i32(a,uint32(l4)+316)
if i!=0{goto f
}
g:j=I*H
if j!=0{goto h
}
i:K= *_i32(a,uint32(b)+8)
k=K+l3
*_i32(a,uint32(b)+8)=k
l=int32(*_u8(a,uint32(b)+40))
if l!=0{goto j
}
s=0
t= *_i32(a,uint32(l1)+uint32(_consts[157]))
u= *_i32(a,uint32(l1)+uint32(_consts[158]))
if u!=0{goto k
}
v=s
l:if t!=0{goto m
}
w=s
n:R= *_i32(a,uint32(l1+(w+v)<<3)+uint32(_consts[160]))
e=R+k
o: *_u8(a,uint32(l5)+32)=uint8(l)
x= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l5)+8)=x
*_i32(a,uint32(l5))=e
S=int64(*_i32(a,uint32(l1)+uint32(_consts[161])))
*_i64(a,uint32(l5)+16)=x<<7+(S*base.I64_extend_i32_s(e)+256)>>9
goto d
b:G=int32(*_u8(a,uint32(d)+130))
if G!=0{goto e
}
goto c
f:J= *_i32(a,uint32(l1)+uint32(_consts[156]))
base.MemoryCopy(m,J,b+48,i)
goto g
h:base.MemoryCopy(m,A,g,j)
goto i
j:n=0
o= *_i32(a,uint32(l1)+uint32(_consts[157]))
p= *_i32(a,uint32(l1)+uint32(_consts[158]))
if p!=0{goto p
}
q=n
q:if o!=0{goto r
}
r=n
s:O= *_i32(a,uint32(l1+(r+q)<<3)+uint32(_consts[159]))
e=O+l3
goto o
p:L=int32(*_u8(a,uint32(p)+132))
q=L
goto q
r:N=int32(*_u8(a,uint32(o)+132))
r=N
goto s
k:P=int32(*_u8(a,uint32(u)+132))
v=P
goto l
m:Q=int32(*_u8(a,uint32(t)+132))
w=Q
goto n
}
func Fn29785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int64{a:=m.M
var E,b,F,G,H,h,f,p,I,q,r,s,g,J,K,L int32
var N,t,O,u,v,w,e,c,d,P,Q,R,x,y,S,z int32
var T,U,V,W,A,i,B,j,k,l,C,D int32
var n,o,X int64
E=m.G0
b=E-16
m.G0=b
F= *_i32(a,uint32(l1)+uint32(_consts[162]))
*_i32(a,uint32(b)+8)=F
G= *_i32(a,uint32(l1)+uint32(_consts[163]))
H= *_i32(a,uint32(G)+140)
*_i32(a,uint32(b)+12)=int32(uint32(H)>>3)&1
h=l1+224
f=int32(*_u8(a,uint32(l3)+uint32(_consts[154])))
p= *_i32(a,uint32(l1)+uint32(_consts[164]))
if p<0{goto b
}
q=f
c:r=int32(*_u8(a,uint32(l3)+uint32(_consts[155])))
s=2
g=l4<<(uint(s)%32)
J= *_i32(a,uint32(g)+uint32(_consts[165]))
K= *_i32(a,uint32(g)+uint32(_consts[166]))
L= *_i32(a,uint32(g)+uint32(_consts[167]))
N= *_i32(a,uint32(g)+uint32(_consts[168]))
t= *_i32(a,uint32(l1)+uint32(_consts[169]))
if t<0{goto d
}
u=r
e:v=2
w=l1+l2*1336
e=l1+l2*72
c=0
n=0
f:if c<u>>(uint(v)%32){goto g
}
m.G0=b+16
return n
b:I= *_i32(a,uint32(h+l2*1336)+20)
q=p>>(uint(I+3)%32)+f
goto c
d:O= *_i32(a,uint32(h+l2*1336)+24)
u=t>>(uint(O+3)%32)+r
goto e
g:d=0
o=n
h:if!(d<q>>(uint(s)%32)){c=c+N
n=o
goto f
}
Fn26779(m,l0,h,l2,d,c,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
R= *_i32(a,uint32(e)+24)
x= *_i32(a,uint32(e)+40)
y=2
S= *_i32(a,uint32(w)+252)
z= *_i32(a,uint32(w)+268)
Fn27598(m,l1,J,K,Q,f,R+(d+c*x)<<(uint(y)%32),x,S+(d+c*z)<<(uint(y)%32),z,l2,l3,d,c,0,l6)
a=m.M
T= *_i32(a,uint32(e)+12)
U= *_i32(a,uint32(e))
X= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=X
Fn29239(m,l5,l4,b,U,f,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(e)+12)
A= *_i32(a,uint32(l4<<(uint(v)%32))+uint32(_consts[170]))
i=0
if i<A{goto i
}
B=i
j:j=W
k=B
l=i
k:if k!=0{goto l
}
d=d+L
o=o+base.I64_extend_i32_s(l)
goto h
a:return 0
i:B=A
goto j
l:C= *_i32(a,uint32(j))
D=C>>31
j=j+4
k=k-1
l=l+(C^D-D)
goto k
}
func Fn30071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,s,b,i,f,L,e,g,t,N,O,P,j,k,l,n int32
var u,Q,v,w,o,x,p,y,c,z,A,R,B,C,D,E int32
var F,S,G,H,q,r,h,I,T,J,K int32
d=0
if l2<=d{goto b
}
if l1<=0{goto a
}
o=3-l2
x= -1
p=int32(int64(x<<(uint(l2)%32))^int64(x))
y= -16777216
if l1!=1{goto c
}
h=d
I=y
d:T=int32(*_u8(a,uint32(l0+h)))
J=h&p
if J!=0{goto e
}
K= -16777216
f: *_i32(a,uint32(l3+int32(uint32(h)>>(uint(l2)%32))<<2))=int32(int64(T<<(uint(int32(int64(J<<(uint(o)%32))+int64(int32(8))))%32))|int64(K))
a:return
b:if l1<=0{goto a
}
s=l1&3
if 4<=uint32(l1){goto g
}
k=d
h:l=l3+k<<2
n=l0+k
u=s
i:Q=int32(*_u8(a,uint32(n)))
*_i32(a,uint32(l))=Q<<8| -16777216
v=1
w=u-v
if w!=0{l=l+4
n=n+v
u=w
goto i
}
goto a
g:b=l3
i=d
j:f=l0+i
L=int32(*_u8(a,uint32(f)))
e=8
g= -16777216
*_i32(a,uint32(b))=L<<(uint(e)%32)|g
t=4
N=int32(*_u8(a,uint32(f+1)))
*_i32(a,uint32(b+t))=N<<(uint(e)%32)|g
O=int32(*_u8(a,uint32(f+2)))
*_i32(a,uint32(b+e))=O<<(uint(e)%32)|g
P=int32(*_u8(a,uint32(f+3)))
*_i32(a,uint32(b+12))=P<<(uint(e)%32)|g
j=i+t
if l1&2147483644!=j{b=b+16
i=j
goto j
}
if s==0{goto a
}
k=j
goto h
c:c=d
z=y
k:A=l0+c
R=int32(*_u8(a,uint32(A)))
B=c&p
if B!=0{goto l
}
C= -16777216
m:D=int32(int64(R<<(uint(int32(int64(B<<(uint(o)%32))+int64(int32(8))))%32))|int64(C))
*_i32(a,uint32(l3+int32(uint32(c)>>(uint(l2)%32))<<2))=D
E=1
F=c+E
S=int32(*_u8(a,uint32(A+E)))
G=p&F
if G!=0{goto n
}
H= -16777216
o:q=int32(int64(S<<(uint(int32(int64(G<<(uint(o)%32))+int64(int32(8))))%32))|int64(H))
*_i32(a,uint32(l3+int32(uint32(F)>>(uint(l2)%32))<<2))=q
r=c+2
if r!=l1&2147483646{c=r
z=q
goto k
}
if l1&1==0{goto a
}
h=r
I=q
goto d
l:C=z
goto m
n:H=D
goto o
e:K=I
goto f
}
func Fn30140(m*base.Module,l0 int32)int32{a:=m.M
var g,u,l,n,v,w,x,y,o,p,z,A,h,B,q,C int32
var D,E,e,r,s,F,G,H,i,t,f,I,U,j,b,V int32
var J,W,k,X,K,Y,L,Z,aa,N,O,ab,P,c,d,Q int32
var R,S,T int32
g=0
u=g
l=l0+1060
n=g
v=g
w=g
for{x=u
y=v
o=n
p=l
z=0
for{A=x
h=o
B=y
q=p
C=0
for{D=h+(l0+4)
E=A
e=0
r=B
s=q
for{F= *_i32(a,uint32(s))
G=int32(uint32(F)>>16)
H=e+h
i=int32(*_u8(a,uint32(H)+uint32(_consts[171])))
t=int32(*_u8(a,uint32(H)+uint32(_consts[172])))
f=F&65535
if f!=0{I=255
U=base.I32_div_u_s(f*I,G)
j=I-U
}else{j=255
}
b=1
V=int32(*_u16(a,uint32(t<<(uint(b)%32))+uint32(_consts[173])))
J=G-f
W=int32(*_u16(a,uint32(i<<(uint(b)%32))+uint32(_consts[173])))
k=255
X=int32(*_u16(a,uint32((i^k)<<(uint(b)%32))+uint32(_consts[173])))
K=V+(J*W+f*X)
Y=int32(*_u16(a,uint32((t^k)<<(uint(b)%32))+uint32(_consts[173])))
L=j&k
Z=int32(*_u16(a,uint32((L^k)<<(uint(b)%32))+uint32(_consts[173])))
aa=int32(*_u16(a,uint32(L<<(uint(b)%32))+uint32(_consts[173])))
N=Y+(f*Z+J*aa)+2048
if N<K{O= -1
}else{O=0
}
ab=int32(*_u16(a,uint32((t^O)&255<<1)+uint32(_consts[173])))
P=E+ab
if N<K{*_u8(a,uint32(e+D))=uint8(j)
c=P+2048
d=r|base.B2i32(i!=j)
}else{*_u8(a,uint32(e+D))=uint8(i)
c=P
d=r
}
Q=e+1
if Q!=11{E=c
e=Q
r=d
s=s+4
continue
}
break
break
}
R=C+1
if R!=3{A=c
h=h+11
B=d
q=q+44
C=R
continue
}
break
break
}
S=z+1
if S!=8{x=c
y=d
o=o+33
p=p+132
z=S
continue
}
break
break
}
T=w+1
if T!=4{u=c
l=l+1056
n=n+264
v=d
w=T
continue
}
break
break
}
*_i32(a,uint32(l0)+uint32(_consts[174]))=d
return c
}
func Fn30142(m*base.Module,l0 int32){a:=m.M
var c,b,e,q,f,g,r,s,t,h,u,v,w,i,x,y int32
var z,A,B,j,C,D,k,E,F,l,G,H,I,J,K,L int32
var N,O,P,Q,R,S,n,o,p,T,d int32
var U,V,W,X,Y,Z int64
c= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(e)+88)
if q!=0{goto c
}
d:l= *_i32(a,uint32(e)+84)
if l!=0{goto e
}
f:return
c:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
r= *(*int32)(unsafe.Add(a,_consts[175]))
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,f,g)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
U= *_i64(a,uint32(b)+uint32(_consts[176]))
*_i64(a,uint32(b)+uint32(_consts[176]))=U+base.I64_extend_i32_s(s)
h=16
u= *(*int32)(unsafe.Add(a,_consts[177]))
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,f+h,g+h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
V= *_i64(a,uint32(b)+uint32(_consts[178]))
*_i64(a,uint32(b)+uint32(_consts[178]))=V+base.I64_extend_i32_s(v)
i=24
x= *(*int32)(unsafe.Add(a,_consts[177]))
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,f+i,g+i)
a=m.M
z=m.ExcPending
if z==0{W= *_i64(a,uint32(b)+uint32(_consts[179]))
*_i64(a,uint32(b)+uint32(_consts[179]))=W+base.I64_extend_i32_s(y)
X= *_i64(a,uint32(b)+uint32(_consts[180]))
*_i64(a,uint32(b)+uint32(_consts[180]))=X+256
A= *_i32(a,uint32(b)+uint32(_consts[181]))
B=int32(*_u8(a,uint32(c)))
j=3
*_i32(a,uint32(b)+uint32(_consts[181]))=A+base.B2i32(B&j==0)
C= *_i32(a,uint32(b)+uint32(_consts[182]))
D=int32(*_u8(a,uint32(c)))
k=1
*_i32(a,uint32(b)+uint32(_consts[182]))=C+base.B2i32(D&j==k)
E= *_i32(a,uint32(b)+uint32(_consts[183]))
F=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(b)+uint32(_consts[183]))=E+int32(uint32(F)>>4)&k
goto d
}
b:return
e:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(b)+40)
I= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(e)+80)
switch J-1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
default:d=0
}
a: *_u8(a,uint32(l+G+H*I))=uint8(d)
goto f
m:T=int32(*_u8(a,uint32(c)+1))
d=T
goto a
l:n=255
Y= *_i64(a,uint32(l0)+264)
Z= *_i64(a,uint32(l0)+272)
o=base.I32_wrap_i64(int64(uint64(Y+Z+7)>>3))
if n<=o{goto n
}
p=o
o:d=p
goto a
k:S=int32(*_u8(a,uint32(c)))
d=int32(uint32(S)>>2)&3
goto a
j:P=int32(*_u8(a,uint32(c)))
if P&3!=1{goto p
}
Q= *_i32(a,uint32(l0)+36)
R=int32(*_u8(a,uint32(Q)))
d=R
goto a
i:N=int32(*_u8(a,uint32(c)))
O= *_i32(a,uint32(b+int32(uint32(N)>>5)&3*744)+1088)
d=O
goto a
h:L=int32(*_u8(a,uint32(c)))
d=int32(uint32(L)>>5)&3
goto a
g:K=int32(*_u8(a,uint32(c)))
d=K&3
goto a
p:d=255
goto a
n:p=n
goto o
}
func Fn30501(m*base.Module,l0 int32){a:=m.M
var v,w,x,b,y,z,A,B,h,C,D,E,d,i,j,k int32
var l,F,G,n,H,I,c,f,o,J,g,e,K,L,N,O int32
var P,p,Q,q,r,s,t,u,R,S,T int32
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
b= *_i32(a,uint32(l0)+444)
y= *_i32(a,uint32(l0)+400)
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+404)
if z!=63{goto a
}
A= *_i32(a,uint32(l0)+408)
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+412)
if B==0{goto d
}
a:h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=122
C= *_i32(a,uint32(h)+4)
m.T0[C].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d:E= *_i32(a,uint32(l0)+328)
if 0<E{goto e
}
f:I= *_i32(a,uint32(l0)+356)
if 0<I{goto g
}
h: *_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
S= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(b)+44)=S
T=m.G0
m.G0=T+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
e:d=332
i=0
i:j= *_i32(a,uint32(l0+d))
k= *_i32(a,uint32(j)+24)
l= *_i32(a,uint32(j)+20)
Fn30497(m,l0,1,l,b+48+l<<2)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
Fn30497(m,l0,0,k,b- -64+k<<2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(d+b-304))=0
n=i+1
H= *_i32(a,uint32(l0)+328)
if n<H{d=d+4
i=n
goto i
}
goto f
g:c=b
f=l0+360
o=0
j:J= *_i32(a,uint32(f))
g=2
e= *_i32(a,uint32(l0+332+J<<(uint(g)%32)))
K= *_i32(a,uint32(e)+20)
L= *_i32(a,uint32(b+48+K<<(uint(g)%32)))
*_i32(a,uint32(c+80))=L
N= *_i32(a,uint32(e)+24)
O= *_i32(a,uint32(b- -64+N<<(uint(g)%32)))
*_i32(a,uint32(c+120))=O
P= *_i32(a,uint32(e)+48)
if P!=0{goto k
}
q=0
*_i32(a,uint32(c+200))=q
r=q
s=160
l: *_i32(a,uint32(s+c))=r
t=4
u=o+1
R= *_i32(a,uint32(l0)+356)
if u<R{c=c+t
f=f+t
o=u
goto j
}
goto h
k:p=1
*_i32(a,uint32(c+160))=p
Q= *_i32(a,uint32(e)+36)
r=base.B2i32(p<Q)
s=200
goto l
}
func Fn30547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,W,p,X,q,Y,r,s,b,c,t,u,v,w,x,y int32
var d,e,j,k,z,Z,f,A,aa,ab,B,ac,C,l,ad,ae int32
var D,af,ag,E,ah,g,n,ai,h,F,aj,G,H,ak,al,am int32
var I,J,K,L,N,O,P,Q,R,o,an,S,T,ao,ap,U int32
var aq,ar,V,as,at,au,av,aw int32
i=l2<<2
W= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(i+W))
X= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(X+i))
Y= *_i32(a,uint32(l1))
r= *_i32(a,uint32(Y+i))
s= *_i32(a,uint32(l3))
b= *_i32(a,uint32(l0)+324)
c= *_i32(a,uint32(l0)+452)
t= *_i32(a,uint32(c)+52)
u= *_i32(a,uint32(c)+48)
v= *_i32(a,uint32(c)+44)
w= *_i32(a,uint32(c)+40)
x= *_i32(a,uint32(l0)+112)
y=int32(uint32(x)>>1)
if y!=0{d=r
e=s
j=p
k=q
z=y
for{Z=int32(*_u8(a,uint32(j)))
f=2
A=Z<<(uint(f)%32)
aa= *_i32(a,uint32(u+A))
ab=int32(*_u8(a,uint32(k)))
B=ab<<(uint(f)%32)
ac= *_i32(a,uint32(t+B))
C=b+(aa+ac)>>16
l=int32(*_u8(a,uint32(d)))
ad=int32(*_u8(a,uint32(C+l)))
ae= *_i32(a,uint32(B+v))
D=b+ae
af=int32(*_u8(a,uint32(D+l)))
ag= *_i32(a,uint32(A+w))
E=b+ag
ah=int32(*_u8(a,uint32(E+l)))
g=1
n=int32(*_u8(a,uint32(d+g)))
ai=int32(*_u8(a,uint32(C+n)))
h=3
F=2016
aj=int32(*_u8(a,uint32(n+E)))
G=8
H=63488
ak=int32(*_u8(a,uint32(n+D)))
al=ai<<(uint(h)%32)&F|aj<<(uint(G)%32)&H|int32(uint32(ak)>>(uint(h)%32))
*_u16(a,uint32(e+f))=uint16(al)
am=ad<<(uint(h)%32)&F|ah<<(uint(G)%32)&H|int32(uint32(af)>>(uint(h)%32))
*_u16(a,uint32(e))=uint16(am)
I=d+f
J=e+4
K=j+g
L=k+g
N=z-g
if N!=0{d=I
e=J
j=K
k=L
z=N
continue
}
break
break
}
O=I
P=J
Q=K
R=L
}else{O=r
P=s
Q=p
R=q
}
if x&1!=0{o=int32(*_u8(a,uint32(O)))
an=int32(*_u8(a,uint32(Q)))
S=2
T=an<<(uint(S)%32)
ao= *_i32(a,uint32(u+T))
ap=int32(*_u8(a,uint32(R)))
U=ap<<(uint(S)%32)
aq= *_i32(a,uint32(t+U))
ar=int32(*_u8(a,uint32(o+(b+(ao+aq)>>16))))
V=3
as= *_i32(a,uint32(T+w))
at=int32(*_u8(a,uint32(b+as+o)))
au= *_i32(a,uint32(U+v))
av=int32(*_u8(a,uint32(b+au+o)))
aw=ar<<(uint(V)%32)&2016|at<<8&63488|int32(uint32(av)>>(uint(V)%32))
*_u16(a,uint32(P))=uint16(aw)
}else{}
return
}
func Fn31084(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,A,B,C,k,D,E,F,f,l,G,n,o,p,H int32
var g,e,q,r,i,s,t,u,I,v,J,b,w,x,K,y int32
var L,h,z,j int32
c= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(c)))
if d!=255{goto d
}
C=int32(*_u8(a,uint32(c)+1))
k=C<<24
D=int32(*_u8(a,uint32(c)+4))
E=int32(*_u8(a,uint32(c)+2))
F=int32(*_u8(a,uint32(c)+3))
f=k|(D|E<<16|F<<8)
if l2==0{j=f
goto b
}
l=l2<<2
G= *_i32(a,uint32(l)+uint32(_consts[184]))
n=0
if k<n{goto e
}
o=f
f:if G<o{goto g
}
H= *_i32(a,uint32(l)+uint32(_consts[185]))
return H*f
b:return j
h:g=c+1
e= *_i32(a,uint32(l0)+8)
switch d-28{case 0:goto i
case 1:goto j
default:}
if uint32(d)<=246{b=d-139
goto a
}
t=base.B2i32(uint32(e)<uint32(g))|base.B2i32(uint32(c+2)<=uint32(e))
if uint32(d)<=250{goto k
}
v=0
if t==v{b=v
goto a
}
J=int32(*_u8(a,uint32(g)))
b=64148-(J|d<<8)
a:if l2!=0{goto l
}
h=b
m:if 32767<h{j=2147483647
goto b
}
if h< -32767{goto n
}
z=h<<16
o:j=z
goto b
d:if d!=30{goto h
}
A= *_i32(a,uint32(l0)+8)
B=Fn31085(m,c,A,l2,0)
a=m.M
return B
e:o=n-f
goto f
g:if 0<f{goto p
}
p= -2147483647
q:return p
p:p=2147483647
goto q
j:if uint32(c+5)<=uint32(e){goto c
}
if uint32(e)<uint32(g){goto c
}
b=0
goto a
i:if uint32(c+3)<=uint32(e){goto r
}
if!(uint32(e)<uint32(g)){b=0
goto a
}
r:q=int32(*_u16(a,uint32(c)+1))
r=8
b=base.I32_extend16_s(q<<(uint(r)%32)|int32(uint32(q)>>(uint(r)%32)))
goto a
c:i= *_i32(a,uint32(c)+1)
s=8
b=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(i,s)
goto a
k:u=0
if t==u{b=u
goto a
}
I=int32(*_u8(a,uint32(g)))
b=I|d<<8-63124
goto a
l:w=b>>31
x=l2<<2
K= *_i32(a,uint32(x)+uint32(_consts[184]))
if!(K<(b^w-w)<<16){L= *_i32(a,uint32(x)+uint32(_consts[185]))
h=L*b
goto m
}
if 0<b{goto s
}
y= -2147483647
t:return y
s:y=2147483647
goto t
n:z= -2147483647
goto o
}
func Fn31145(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,q,r,s,t,u,v,w,x,y,z,c,e,f,g,A int32
var h,B,C,i,D,j,k,l,n,E,F,G,o,H,b,I int32
var J,K,L,N,O,P,Q,R,S,T int32
var d,U,V,W,X,Y,Z,aa,ab,ac int64
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+96)
u= *_i32(a,uint32(t)+28)
v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+428)
x= *_i32(a,uint32(w+l2<<2))
y=Fn37981(m,x,0,10)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c= *_i32(a,uint32(l0)+160)
e= *_i32(a,uint32(c)+156)
if e==0{goto b
}
f= *_i32(a,uint32(e)+4)
if f&1==0{goto b
}
g= *_i32(a,uint32(c)+88)
if g!=0{goto d
}
j=e
k=f
e: *_i32(a,uint32(c)+88)=0
*_i32(a,uint32(j)+4)=k& -2
f:d=0
*_i64(a,uint32(c)+24)=d
l=0
*_i32(a,uint32(c)+152)=l
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+56)=d
n=72
base.MemoryFill(m,c+n,l,n)
E= *_i32(a,uint32(l0)+160)
F= *_i32(a,uint32(l1)+44)
G= *_i32(a,uint32(u)+72)
o=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,E,F,y,l3|8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if o==0{goto g
}
h:T=m.G0
m.G0=T+32
return o
c:base.Wasm_trap_unreachable()
for{}
a:return 0
b: *_i32(a,uint32(c)+88)=0
goto f
d:A= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(A)+100)
B= *_i32(a,uint32(h)+8)
m.T0[B].(func(*base.Module,int32,int32))(m,h,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(c)+156)
D= *_i32(a,uint32(i)+4)
j=i
k=D
goto e
g:b= *_i32(a,uint32(l0)+160)
U= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=U
V= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+32)=V
W= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+40)=W
X= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+48)=X
I= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l0)+56)=I
J= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0)+60)=J
K= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l0)+72)=K
Y= *_i64(a,uint32(b)+116)
*_i64(a,uint32(l0)+116)=Y
Z= *_i64(a,uint32(b)+108)
*_i64(a,uint32(l0)+108)=Z
L= *_i32(a,uint32(b)+124)
*_i32(a,uint32(l0)+124)=L
aa= *_i64(a,uint32(b)+76)
*_i64(a,uint32(l0)+76)=aa
ab= *_i64(a,uint32(b)+84)
*_i64(a,uint32(l0)+84)=ab
ac= *_i64(a,uint32(b)+92)
*_i64(a,uint32(l0)+92)=ac
N= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l0)+100)=N
O= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l0)+104)=O
P= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l0)+128)=P
Q= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+132)=Q
R= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+136)=R
S= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+140)=S
goto h
}
func Fn31176(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,c,o,p,q,G,d,r,H,s,t,u,v,I,J,f int32
var K,w,x,y,z,L,N,O,P,e,A,B,C,D,E,g int32
var h,Q,i,j,k,R,l,n,S,T,U,b int32
var V,W,X,Y int64
F=m.G0
c=F-16
m.G0=c
o=3
p= *_i32(a,uint32(l1)+188)
if p==0{b=o
goto a
}
q=l1+196
G= *_i32(a,uint32(l1)+192)
d=G
r=p
c:H= *_i32(a,uint32(d))
if l2!=H{goto d
}
t=83
u= *_i32(a,uint32(d+12))
v= *_i32(a,uint32(l0)+8)
if uint32(u)<uint32(v){b=t
goto a
}
I=Fn30804(m,l0,u-v)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I!=0{b=t
goto a
}
*_i32(a,uint32(c)+12)=0
f=Fn30830(m,l0,c+12)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
w= *_i32(a,uint32(c)+12)
if w!=0{b=w
goto a
}
x=f& -256
y=256
if x|y==y{goto e
}
f:b=0
a:m.G0=c+16
return b
d:s=r-1
if s!=0{d=d+16
r=s
goto c
}
b=o
goto a
b:return 0
e:z=f&4
if z!=0{goto g
}
O=Fn30831(m,l0,25737696,q)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
e=O
h: *_i32(a,uint32(c)+12)=e
if e!=0{b=e
goto a
}
A= *_i32(a,uint32(l1)+204)
if uint32(A-32768)<=4294901760{goto i
}
j:C= *_i32(a,uint32(l1)+208)
if uint32(C-32768)<=4294901760{goto k
}
l:if z!=0{goto m
}
E=25737792
n:g=l1+216
h=Fn30831(m,l0,E,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(c)+12)=h
if h!=0{b=h
goto a
}
i=f&255
j=l1+232
k=Fn31177(m,l0,i,j)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(c)+12)=k
if k!=0{b=k
goto a
}
l=l1+248
if x==256{goto o
}
V= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l)+8)=V
W= *_i64(a,uint32(g))
*_i64(a,uint32(l))=W
X= *_i64(a,uint32(j))
*_i64(a,uint32(l1)+264)=X
Y= *_i64(a,uint32(j)+8)
*_i64(a,uint32(l1)+272)=Y
goto f
g:L=Fn30831(m,l0,25737632,q)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
e=L
goto h
i:if A<0{goto p
}
B=32767
q: *_i32(a,uint32(l1)+204)=B
goto j
p:B= -32767
goto q
k:if C<0{goto r
}
D=32767
s: *_i32(a,uint32(l1)+208)=D
goto l
r:D= -32767
goto s
m:E=25737760
goto n
o:n=Fn31177(m,l0,i,l)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(c)+12)=n
if n!=0{b=n
goto a
}
T=Fn31177(m,l0,i,l1+264)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
b=T
goto a
}
func Fn31290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,U,V,W,h,X,y,Y,z,A,Z,B,C,j,aa,ab int32
var q,D,r,s,i,c,d,b,ac,ad,E,F,k,ae,af,G int32
var H,t,I,J,ag,ah,ai,K,u,L,v,N,w,O,P,x int32
var Q,R,S,e,f,T,l,n,o,p int32
g=0
U=m.G0
V=m.G4
if U-V<65536{goto f
}
W=m.G0
h=W-16
m.G0=h
X= *_i32(a,uint32(l0)+556)
y=m.T0[X].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1801810542,l1,h+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
if y!=0{p=y
goto b
}
z= *_i32(a,uint32(h)+12)
if uint32(z)<4{p=142
goto b
}
A=Fn30818(m,l1,z,l0+864)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
if A!=0{p=A
goto b
}
B= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l0)+868)=B
C=0
j= *_i32(a,uint32(l0)+864)
aa=int32(*_u8(a,uint32(j)+2))
ab=int32(*_u8(a,uint32(j)+3))
q=aa<<8|ab
if q==C{l=g
n=g
o=g
goto c
}
D=32
if uint32(D)<=uint32(q){goto g
}
r=q
h:s=j+B
i=g
c=g
d=g
b=j+4
i:if uint32(s)<uint32(b+6){l=i
n=c
o=d
goto c
}
ac=int32(*_u8(a,uint32(b)+3))
ad=int32(*_u8(a,uint32(b)+2))
E=ac|ad<<8
if uint32(E)<15{l=i
n=c
o=d
goto c
}
F=b+E
if uint32(s)<uint32(F){goto j
}
k=F
k:ae=int32(*_u8(a,uint32(b)+4))
if ae!=0{e=c
f=d
goto a
}
af=int32(*_u8(a,uint32(b)+5))
if af&3!=1{e=c
f=d
goto a
}
G=b+14
if uint32(k)<uint32(G){e=c
f=d
goto a
}
H=int32(1)<<(uint(i)%32)
t=int32(int64(H)|int64(d))
I=k-G
J=6
ag=base.I32_div_s(I,J)
ah=int32(*_u8(a,uint32(b)+7))
ai=int32(*_u8(a,uint32(b)+6))
K=ah|ai<<8
if I<K*J{goto l
}
u=K
m:if u==0{e=c
f=t
goto a
}
L=u-1
if L!=0{goto n
}
e:e=int32(int64(c)|int64(H))
f=t
a:T=i+1
if T!=r{i=T
c=e
d=f
b=k
goto i
}
l=r
n=e
o=f
c: *_i32(a,uint32(l0)+880)=n
*_i32(a,uint32(l0)+876)=o
*_i32(a,uint32(l0)+872)=l
p=C
b:m.G0=h+16
return p
f:base.Wasm_trap_unreachable()
for{}
d:return 0
g:r=D
goto h
j:k=s
goto k
l:u=ag
goto m
n:v= *_i32(a,uint32(b)+14)
N=8
w=b+20
O=L
P=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(v,N)
o:x= *_i32(a,uint32(w))
Q=8
R=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(Q)%32))^base.I32_rotr(x,Q)
if uint32(R)<uint32(P){e=c
f=t
goto a
}
S=O-1
if S!=0{w=w+6
O=S
P=R
goto o
}
goto e
goto e
}
func Fn31358(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,e,v,c,w,d,U,V,x,b,y,z,f,W,j,A int32
var k,B,C,D,E,g,l,X,n,F,Y,Z,aa,o,G,H int32
var I,p,J,K,ab,q,L int32
var h,N,r,s,t,O,P,Q,i,R,S,ac,T int64
if l2!=0{goto b
}
u=12
c:e= *_i32(a,uint32(l1+u))
v=l0+l2*452
c=v+48
if l2!=0{goto d
}
w=4
e:d= *_i32(a,uint32(l1+w))
U= *_i32(a,uint32(v)+492)
if d==U{goto f
}
g: *_i32(a,uint32(c)+448)=e
*_i32(a,uint32(c)+444)=d
*_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=d
x= *_i32(a,uint32(c)+216)
if x==0{goto a
}
h=base.I64_extend_i32_s(d)
b=l0+l2*452
y=0
z=x
h:f=b+292
W= *_i32(a,uint32(f))
*_i32(a,uint32(f))=W& -2
j=b+276
A= *_i32(a,uint32(b+268))
N=base.I64_extend_i32_s(A)*h
r=63
s=32768
t=16
k=e+base.I32_wrap_i64(int64(uint64(N+N>>(uint(r)%64)+s)>>(uint(t)%64)))
*_i32(a,uint32(j))=k
*_i32(a,uint32(b+272))=k
B=b+288
C=b+280
D= *_i32(a,uint32(C))
O=base.I64_extend_i32_s(D)*h
E=e+base.I32_wrap_i64(int64(uint64(O+O>>(uint(r)%64)+s)>>(uint(t)%64)))
*_i32(a,uint32(B))=E
*_i32(a,uint32(b+284))=E
P=base.I64_extend_i32_s(A-D)*h
if uint32(base.I32_wrap_i64(int64(uint64(P+P>>(uint(r)%64)+s)>>(uint(t)%64)))+48)<=96{goto i
}
q=z
j:L=y+1
if uint32(L)<uint32(q){b=b+28
y=L
z=q
goto h
}
a:return
b:u=16
goto c
d:w=8
goto e
f:V= *_i32(a,uint32(c)+448)
if V==e{goto a
}
goto g
i:g=(k+32)& -64
*_i32(a,uint32(j))=g
l=0
Q=base.I64_extend_i32_s(d)
X=base.B2i32(d<l)
if d<l{goto k
}
i=Q
l:if i==0{goto m
}
R=base.I64_extend_i32_s(g)
if g<0{goto n
}
S=R
o:ac=base.I64_div_u_s(S<<16+int64(uint64(i)>>1),i)
n=base.I32_wrap_i64(ac)
p:if base.B2i32(g<0)^X!=0{goto q
}
F=n
r:Y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Y|1
Z= *_i32(a,uint32(j))
aa= *_i32(a,uint32(C))
o=F-aa
G=o>>31
T=base.I64_extend_i32_u(o^G-G)*h
H=base.I32_wrap_i64(int64(uint64(T+T>>63+32768)>>16))
I=32
if I<=H{goto s
}
p=0
t:J=0
if o<J{goto u
}
K=J-p
v: *_i32(a,uint32(B))=Z+K
ab= *_i32(a,uint32(c)+216)
q=ab
goto j
k:i=0-Q
goto l
m:n=2147483647
goto p
n:S=0-R
goto o
q:F=l-n
goto r
s:p=(H+I)&2147483584
goto t
u:K=p
goto v
}
func Fn31392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,D,d,e,E,f,o,p,q,h,r,s,t,u,F,v int32
var G,H,w,I,i,x,y,z,A,b,c,n,J,K,j,L int32
var B,C,k,l int32
var N,O,P,Q,R int64
g=0
D=m.G0
d=D-16
m.G0=d
*_i32(a,uint32(d)+12)=g
e= *_i32(a,uint32(l0)+12)
if uint32(e)<=11{goto g
}
f= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(f){goto h
}
if 48806445<uint32(f){k=64
l=g
goto a
}
p=48806446
q=f+int32(uint32(f)>>2)+4
if uint32(p)<=uint32(q){goto i
}
h=q
j:r= *_i32(a,uint32(l0)+20)
s=l0+820
if r==s{goto k
}
G=Fn30732(m,l4,44,f,h,r,d+12)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l0)+20)=G
w= *_i32(a,uint32(d)+12)
if w!=0{k=w
l=g
goto a
}
l: *_i32(a,uint32(l0)+16)=h
I= *_i32(a,uint32(l0)+12)
i=I
d:x= *_i32(a,uint32(l0)+20)
y=x+i*44
if i==0{goto m
}
z=x
A=y
n:b=A
o:c=b-44
n=int32(*_i16(a,uint32(c)))
if l3!=0{goto p
}
if l1<=n{goto e
}
j=b
b:L= *_i32(a,uint32(l0)+12)
B=j
C=L+1
q: *_i32(a,uint32(l0)+12)=C
k=0
l=B
a: *_i32(a,uint32(l5))=l
m.G0=d+16
return k
m:B=y
C=1
goto q
g:E= *_i32(a,uint32(l0)+20)
if E!=0{i=e
goto d
}
*_i32(a,uint32(l0)+16)=12
*_i32(a,uint32(l0)+20)=l0+820
i=e
goto d
h:o= *_i32(a,uint32(l0)+20)
z=o
A=o+e*44
goto n
i:h=p
goto j
k:t=0
u=Fn30732(m,l4,44,t,h,t,d+12)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
*_i32(a,uint32(l0)+20)=u
v= *_i32(a,uint32(d)+12)
if v!=0{k=v
l=g
goto a
}
base.MemoryCopy(m,u,s,int32(528))
goto l
c:return 0
e:if l1!=n{goto f
}
J= *_i32(a,uint32(l0)+24)
if l2!=J{goto f
}
j=b
goto b
p:if n<=l1{goto e
}
j=b
goto b
f:K= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+40)=K
N= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+32)=N
O= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=O
P= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=P
Q= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=Q
R= *_i64(a,uint32(c))
*_i64(a,uint32(b))=R
if uint32(z)<uint32(c){b=c
goto o
}
j=c
goto b
}
func Fn31491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,r,k,s,t,l,I,J,K,e,f,u,L,v,n,g int32
var w,h,x,y,d,N,O,P,z,A,Q,R,B,i,o,p int32
var C,c,S,T,q,D,E,U,F,G,j int32
var H int64
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
r=a+4280
k= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))
if uint32(l1)<uint32(k){goto e
}
f=k
f:if uint32(l1)<=uint32(f){goto c
}
u= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))
L= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[186])))
v=L-u
n=l1-f
if uint32(v)<uint32(n){goto g
}
g=n
h: *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))=u+g
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))=g+f
w=n-g
if w!=0{goto i
}
j:if l3!=0{goto d
}
return 0
a:return j
d:A=a+184
Q= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))
R= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[186])))
B=R
i=l3
o=Q
p=0
k:C=B-o
if uint32(C)<uint32(i){goto l
}
c=i
m:if c!=0{goto n
}
o:S= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))=S+c
T= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))=T+c
q=c+p
D=i-c
if D==0{j=q
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))=A
E=Fn31492(m,a+12,A,4096)
b=m.M
U=m.ExcPending
if U!=0{goto b
}
F= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))
G=E+F
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[186])))=G
if E!=0{B=G
i=D
o=F
p=q
goto k
}
j=q
goto a
c:if l3!=0{goto d
}
return 0
e:s=k-l1
t= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))
if uint32(s)<=uint32(t-a-184){goto p
}
l=0
I= *(*int32)(unsafe.Add(b,uint32(a)))
J=Fn30803(m,I,l)
b=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{j=l
goto a
}
e=0
*(*int32)(unsafe.Add(b,uint32(a)+104))=e
*(*int32)(unsafe.Add(b,uint32(a)+48))=e
H=0
*(*int64)(unsafe.Add(b,uint32(a)+12))=H
*(*int64)(unsafe.Add(b,uint32(a)+36))=H
*(*uint8)(unsafe.Add(b,uint32(a)+44))=uint8(e)
*(*int32)(unsafe.Add(b,uint32(a)+64))=9
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[186])))=r
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))=r
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))=e
f=l
goto f
p: *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))=l1
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[158])))=t-s
goto c
b:return 0
g:g=v
goto h
i:h=w
q:x=0
y=4096
if uint32(y)<=uint32(h){goto r
}
d=h
s:N=Fn31492(m,a+12,x,d)
b=m.M
O=m.ExcPending
if O!=0{goto b
}
if uint32(N)<uint32(d){j=x
goto a
}
P= *(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))
*(*int32)(unsafe.Add(b,uint32(a)+uint32(_consts[157])))=P+d
z=h-d
if z!=0{h=z
goto q
}
goto j
r:d=y
goto s
l:c=C
goto m
n:base.MemoryCopy(m,l2+p,o,c)
goto o
}
func Fn32327(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aJ,aK,aL,aM,s,V,t,aN,p,W,aO,u,v,b,aP,aQ int32
var aR,w,X,x,aS,y,i,aT,z,A,Y,Z,aa,ab,ac,B int32
var C,e,ad,ae,aU,D,E,af,ag,f,q,F,c,j,ah,ai int32
var aj,G,g,ak,al,d,am,aV,aW,aX,an,aY,H,I,aZ,J int32
var K,a0,k,ao,L,ap,a1,N,r,aq,ar,O,as,at,au,h int32
var a2,av,P,a3,l,a4,Q,R,aw,ax,S,ay,T,az,aA,aB int32
var aC,aD,n,aE,a5,a6,a7,aF,a8,U,a9,aG,aH,ba,aI,bb int32
var o,bc,bd,be,bf int32
_=aU
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto o
}
aL=m.G0
m.G0=aL-32
aM= *_i32(a,uint32(l3))
if 0<aM{o=l2
goto h
}
s=0
V=int32(*_u16(a,uint32(l1)+4))
t=base.I32_extend16_s(V)
if V&17!=0{p=s
goto i
}
if t&2!=0{p=l1+6
goto i
}
aN= *_i32(a,uint32(l1)+16)
p=aN
i:W= -2
aO= *_i32(a,uint32(l1)+8)
if t<0{goto p
}
u=t>>5
q:if u<=0{x=s
goto j
}
v=p
r:b=int32(*_u16(a,uint32(v)))
if uint32(b)<=255{goto s
}
if uint32(b)<8206{goto k
}
if uint32(b)<=12336{goto t
}
if 264<uint32((b+706)&65535){goto k
}
w=base.B2i32(uint32((b+443)&65535)<65275)
l:if w!=0{x=s
goto j
}
k:X=v+2
if uint32(X)<uint32(p+u<<1){v=X
goto r
}
x=1
j:if x==0{f=W
goto a
}
aS= *_i32(a,uint32(l1)+8)
y=int32(*_i16(a,uint32(l1)+4))
if y<0{goto u
}
i=y>>5
v:if i<=0{f=W
goto a
}
aT= *_i32(a,uint32(l1)+16)
if y&2!=0{goto w
}
z=aT
x:A=int32(*_u16(a,uint32(z)))
if A==48{goto y
}
if 8<uint32((A-49)&65535){f= -1
goto a
}
aa=A-48
if i==1{f=aa
goto a
}
ab=aa
ac=0
z:B=i-1
C=z+2
e=ab
ad=ac
A:if B==0{goto B
}
ae=int32(*_u16(a,uint32(C)))
if 9<uint32((ae-48)&65535){goto C
}
aU=base.B2i32(214748363<e)
if 214748363<e{goto D
}
D=e*10+ae-48
E:if 214748363<e{goto F
}
E=ad
G:af=B-1
if af!=0{B=af
C=C+2
e=D
ad=E
goto A
}
if E&255!=0{goto H
}
ag=D
I:f=ag
a:q=f
m:if-1<=q{goto J
}
*_i32(a,uint32(l3))=1
o=l2
h:if o!=0{goto K
}
e:bf=m.G0
m.G0=bf+32
return
o:base.Wasm_trap_unreachable()
for{}
p:u=aO
goto q
s:aP=int32(*_u8(a,uint32(b)+uint32(_consts[187])))
w=aP&1
goto l
t:aQ=int32(*_u8(a,uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[188])))
aR= *_i32(a,uint32(aQ<<2)+uint32(_consts[189]))
w=int32(uint32(aR)>>(uint(b)%32))&1
goto l
u:i=aS
goto v
w:z=l1+6
goto x
y:Y=1
Z=0
if i!=Y{ab=Z
ac=Y
goto z
}
f=Z
goto a
B:q= -1
goto m
C:q= -1
goto m
D:D=e
goto E
F:E=1
goto G
H:ag= -2
goto I
J:F=l0+120
c=0
j=l2
b:ah= *_i32(a,uint32(l0)+188)
if c!=0{goto L
}
G=0
M:g=ah+G<<4
ak=G
N:al=1
d=ak+al
am=g+16
aV= *_i32(a,uint32(am))
switch aV-al{case 0:goto f
default:g=am
ak=d
goto N
case 4:goto O
}
P:o=j
goto h
L:ai= *_i32(a,uint32(ah+c<<4)+12)
if c<ai{goto Q
}
aj=c
R:G=aj
goto M
Q:aj=ai
goto R
f:goto P
O:if d-1< -1{goto f
}
aW= *_i32(a,uint32(l3))
if 0<aW{goto f
}
aX= *_i32(a,uint32(g+32))
if aX==8{goto S
}
a5=int32(*_i16(a,uint32(g+42)))
if q!=a5{c=d
goto b
}
n:if j!=0{U=j
goto g
}
if l2==0{U=j
goto g
}
a6= *_i32(a,uint32(l2))
a7= *_i32(a,uint32(a6)+16)
aF=m.T0[a7].(func(*base.Module,int32)int32)(m,l2)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
if aF!=0{U=aF
goto g
}
*_i32(a,uint32(l3))=7
goto e
S:an=int32(*_u16(a,uint32(l1)+4))
if an&1!=0{goto T
}
H= *_i32(a,uint32(g+36))
I=int32(*_u16(a,uint32(g+40)))
aZ= *_i32(a,uint32(l1)+16)
J=base.I32_extend16_s(an)
if J&2!=0{goto U
}
K=aZ
V:a0= *_i32(a,uint32(l1)+8)
if J<0{goto W
}
k=J>>5
X:ao=0
if ao<k{goto Y
}
L=ao
Z:ap=int32(*_u16(a,uint32(F)+4))
if ap&1!=0{n=255
goto d
}
a1= *_i32(a,uint32(F)+8)
N=base.I32_extend16_s(ap)
if N<0{goto aa
}
r=N>>5
ab:if H<r{goto ac
}
aq=r
ad:ar=0
if ar<=H{goto ae
}
O=ar
af:as=r-O
if I<as{goto ag
}
at=as
ah:au=0
if au<=I{goto ai
}
h=au
aj:if K==0{goto ak
}
a2= *_i32(a,uint32(F)+16)
av=k&(k>>31)<<1
P=K+av
if L<0{goto al
}
l=L
am:a4=base.B2i32(h<l)
Q=base.B2i32(l<h)-a4
if h<l{goto an
}
R=l
ao:if R<=0{n=Q
goto d
}
if N&2!=0{goto ap
}
aw=a2
aq:ax=O<<1+aw
if ax==P{n=Q
goto d
}
S=ax
ay=R+1
T=P
ar:az=int32(*_u16(a,uint32(S)))
aA=int32(*_u16(a,uint32(T)))
if az==aA{goto as
}
n=int32(uint32(az-aA)>>15)|1
d:aE=base.I32_extend8_s(n)
at:if aE!=0{c=d
goto b
}
goto n
T:aY=int32(*_u8(a,uint32(l0)+124))
if(aY^-1)&1!=0{c=d
goto b
}
goto n
U:K=l1+6
goto V
W:k=a0
goto X
Y:L=k
goto Z
aa:r=a1
goto ab
ac:aq=H
goto ad
ae:O=aq
goto af
ag:at=I
goto ah
ai:h=at
goto aj
ak:aE=base.I32_extend8_s(base.B2i32(h!=0))
goto at
al:a3=Fn35766(m,P+av)
a=m.M
l=a3
goto am
an:R=h
goto ao
ap:aw=l0+126
goto aq
as:aB=2
aC=1
aD=ay-aC
if aC<aD{S=S+aB
ay=aD
T=T+aB
goto ar
}
n=Q
goto d
g:Fn32321(m,l0,d,U,l3)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
aG= *_i32(a,uint32(l0)+248)
if aG==0{goto au
}
aI=aG
av:Fn35257(m,aI,d,1,l3)
a=m.M
bb=m.ExcPending
if bb==0{c=d
j=0
goto b
}
c:return
au:aH=Fn35240(m,20423,20424,0,l3)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
*_i32(a,uint32(l0)+248)=aH
aI=aH
goto av
K:bc= *_i32(a,uint32(o))
bd= *_i32(a,uint32(bc)+4)
m.T0[bd].(func(*base.Module,int32))(m,o)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
goto e
goto e
}
func Fn32428(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,q,r,d,s,t,J,K,u,L,N,i,v,w,x,j int64
var k,y,z,O,A,B,l int64
var c,b,e,n,P,Q,C,R,g,D,o,S,E,F,T,U int32
var G,h,V,W,H,I,p,X int32
f=0
c= *_i32(a,uint32(l1))
b= *_i32(a,uint32(c))
if b<=16{goto e
}
Q=int32(*_u8(a,uint32(l0)+56))
if Q==0{goto f
}
g= *_i32(a,uint32(l0)+52)
if b<=g{goto a
}
D=b<<1
o=Fn34278(m,D)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
E= *_i32(a,uint32(l0)+48)
if g!=0{goto g
}
h:F=b-g
if F!=0{goto i
}
j:Fn34280(m,E)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(l0)+52)=D
*_i32(a,uint32(l0)+48)=o
a:U=1
*_u8(a,uint32(l0)+56)=uint8(U)
G= *_i32(a,uint32(c))
if G<=0{p=G
goto c
}
h=0
k:V= *_i32(a,uint32(l0)+48)
W=int32(*_u8(a,uint32(h+c+9)))
*_u8(a,uint32(V+h))=uint8(W)
H=h+1
I= *_i32(a,uint32(c))
if H<I{h=H
goto k
}
p=I
c: *_i32(a,uint32(l0)+12)=p
X= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+8)=X
return
e:if b<=0{goto l
}
q=base.I64_extend_i32_u(b)
r=q&3
if 4<=uint32(b){goto m
}
x=f
j=f
n:n=base.I32_wrap_i64(j)+c+9
k=j<<2
y=x
z=r
o:O=int64(*_u8(a,uint32(n)))
A=O<<(uint(k)%64)|y
B=z-1
if B!=0{n=n+1
k=k+4
y=A
z=B
goto o
}
l=A
d: *_i64(a,uint32(l0)+48)=l
P= *_i32(a,uint32(c))
p=P
goto c
l:l=f
goto d
m:e=c+12
d=0
s=f
t=f
p:J=int64(*_u8(a,uint32(e-3)))
K=int64(*_u8(a,uint32(e-2)))
u=4
L=int64(*_u8(a,uint32(e-1)))
N=int64(*_u8(a,uint32(e)))
i=J<<(uint(d)%64)|s|K<<(uint(d+u)%64)|L<<(uint(d+8)%64)|N<<(uint(d+12)%64)
v=t+u
w=d+16
if q<<2&8589934576!=w{e=e+4
d=w
s=i
t=v
goto p
}
if r==0{l=i
goto d
}
x=i
j=v
goto n
f:C=Fn34278(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=C
if b==0{goto a
}
base.MemoryFill(m,C,int32(0),b)
goto a
b:return
g:base.MemoryCopy(m,o,E,g)
goto h
i:base.MemoryFill(m,g+o,int32(0),F)
goto j
}
func Fn33448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,w,h,x,y,l,z,A,n,B,b,C,c,d,e,o int32
var j,i,p,D,q,E,F,r,G,H,I,J,K,L,s,N int32
var k,t,O,u,P,f,Q,R,v int32
_,_,_=H,K,Q
g=0
w=m.G0
h=w-128
m.G0=h
x= *_i32(a,uint32(l3))
if x<=g{goto d
}
v=g
e:m.G0=h+128
return v
d:y= *_i32(a,uint32(l1))
l=Fn35512(m,h- -64,y,-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+116)
n=Fn35250(m,A,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l2))=10
b=Fn34278(m,644)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if b!=0{goto f
}
*_i32(a,uint32(l3))=7
f=g
b:Q=Fn35521(m,l)
a=m.M
R=m.ExcPending
if R==0{v=f
goto e
}
a:return 0
g:if o<=0{f=e
goto b
}
k=e
t=0
h:Fn35503(m,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=t+1
P= *_i32(a,uint32(l2))
if u<P{k=k- -64
t=u
goto h
}
f=e
goto b
f:c=2
*_u16(a,uint32(b)+584)=uint16(c)
*_u16(a,uint32(b)+520)=uint16(c)
*_u16(a,uint32(b)+456)=uint16(c)
*_u16(a,uint32(b)+392)=uint16(c)
*_u16(a,uint32(b)+328)=uint16(c)
*_u16(a,uint32(b)+264)=uint16(c)
*_u16(a,uint32(b)+200)=uint16(c)
*_u16(a,uint32(b)+136)=uint16(c)
*_u16(a,uint32(b)+72)=uint16(c)
*_u16(a,uint32(b)+8)=uint16(c)
*_i32(a,uint32(b))=10
d=26254004
*_i32(a,uint32(b)+580)=d
*_i32(a,uint32(b)+516)=d
*_i32(a,uint32(b)+452)=d
*_i32(a,uint32(b)+388)=d
*_i32(a,uint32(b)+324)=d
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+132)=d
*_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+4)=d
e=b+4
o= *_i32(a,uint32(l2))
if n==0{goto g
}
if o<=0{f=e
goto b
}
j=25883328
i=e
p=g
i:D= *_i32(a,uint32(j))
q=Fn35512(m,h,D,-1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(n))
r=Fn35250(m,F,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{goto j
}
Fn35503(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=Fn35521(m,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=p+1
N= *_i32(a,uint32(l2))
if s<N{j=j+4
i=i- -64
p=s
goto i
}
f=e
goto b
j:H=Fn35528(m,i,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn33623(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,w,x,y,z,d,A,i,j,e,B,k,C,D,l int32
var E,n,f,F,G,H,I,J,o,K,L,N,O,P,g,Q int32
var p,h,R,S,c,T,U,V,q,W,X,Y,Z,aa,ab,r int32
var ac,s,t,ad,ae,af,ag,ah int32
var u int64
_=ad
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+12)=0
w= *(*int32)(unsafe.Add(a,_consts[190]))
if w==2{goto b
}
x=Fn35370(m,28248952)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto b
}
Fn33793(m,15,21760)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=Fn34278(m,32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto e
}
u=0
*_i64(a,uint32(d)+8)=u
j=1
*_u8(a,uint32(d)+4)=uint8(j)
*_i64(a,uint32(d)+16)=u
*_i32(a,uint32(d)+28)=0
*_u8(a,uint32(d)+24)=uint8(j)
*_i32(a,uint32(d))=25886556
*(*int32)(unsafe.Add(a,_consts[191]))=d
e=Fn33580(m,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k= *_i32(a,uint32(b)+12)
if 0<k{g=k
goto c
}
C= *_i32(a,uint32(e))
D= *_i32(a,uint32(C)+28)
l=m.T0[D].(func(*base.Module,int32,int32)int32)(m,e,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{goto f
}
g:L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32))(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+12)
g=P
c: *(*int32)(unsafe.Add(a,_consts[192]))=g
Fn35371(m,28248952)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:h= *_i32(a,uint32(l1)+4)
Fn35503(m,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+12)
if S<=0{goto h
}
i: *_i32(a,uint32(l1)+8)=h
j:m.G0=b+16
return l2
b:p= *(*int32)(unsafe.Add(a,_consts[192]))
if p<=0{goto d
}
*_i32(a,uint32(b)+12)=p
goto d
a:return 0
e:i=7
*_i32(a,uint32(b)+12)=i
*(*int32)(unsafe.Add(a,_consts[191]))=0
g=i
goto c
f:n=l
k:f=Fn33584(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f!=0{goto l
}
m:I= *_i32(a,uint32(e))
J= *_i32(a,uint32(I)+28)
o=m.T0[J].(func(*base.Module,int32,int32)int32)(m,e,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o!=0{n=o
goto k
}
goto g
l:G= *(*int32)(unsafe.Add(a,_consts[191]))
Fn33687(m,G,f,f,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto m
n:Z= *_i32(a,uint32(c)+8)
aa=int32(*_u8(a,uint32(l2)+4))
if aa&1!=0{goto o
}
p:r=0
ac= *_i32(a,uint32(l2)+8)
s=int32(*_i16(a,uint32(l2)+4))
if s<r{goto q
}
t=s>>5
r:ad=Fn35518(m,l2,r,t,Z,0,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(af)+8)
m.T0[ag].(func(*base.Module,int32))(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+4)=q+h
goto j
h:c=Fn34278(m,12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if c!=0{goto s
}
t:U= *(*int32)(unsafe.Add(a,_consts[191]))
Fn33690(m,U,l0,h,c,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q= *_i32(a,uint32(c)+4)
if 0<q{goto n
}
W= *_i32(a,uint32(c))
X= *_i32(a,uint32(W)+8)
m.T0[X].(func(*base.Module,int32))(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto i
s: *_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=25885896
goto t
o:ab=2
*_u16(a,uint32(l2)+4)=uint16(ab)
goto p
q:t=ac
goto r
}
func Fn33986(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,t,u,b,f,g,h,v,w,x,y,z,A,d,i,B int32
var C,j,k,D,E,l,n,F,o,p,G,H,I,J,K,c int32
var L,e,N,O,P,Q,R,S,T,U,q,V,W,r,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
_,_,_,_,_=y,J,S,ae,ag
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
b=u-208
m.G0=b
f=2
*_u16(a,uint32(b)+148)=uint16(f)
g=26254004
*_i32(a,uint32(b)+144)=g
*_u16(a,uint32(b)+84)=uint16(f)
*_i32(a,uint32(b)+80)=g
h= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0)+12)
w=int32(*_u8(a,uint32(l0)+100))
if w&1!=0{goto d
}
d=h
e:if d!=0{goto f
}
i=0
g:Fn35842(m,l1,i,l2,b+80)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h|v!=0{goto h
}
l= *_i32(a,uint32(l0)+8)
if l!=0{goto i
}
n=0
j:Fn35842(m,l1,n,l2,b+80)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k:o= *_i32(a,uint32(l0)+12)
if o!=0{goto l
}
p=0
m:Fn35842(m,l1,p,l2,b+80)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(l0)+100))
if H&2!=0{goto n
}
o: *_i32(a,uint32(b)+12)=25890208
c=b+16
L=8
*_u16(a,uint32(c)+4)=uint16(L)
*_i32(a,uint32(c))=26254004
e= *_i32(a,uint32(b+12))
if e==0{goto p
}
O=int32(*_u16(a,uint32(e+6)))
if O!=0{goto q
}
Q=104
*_i32(a,uint32(c)+16)=e
*_u16(a,uint32(c)+4)=uint16(Q)
*_i32(a,uint32(c)+12)=4
b:Fn35841(m,l1,c,l2,b+80)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35521(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=U
q= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(q))
W= *_i32(a,uint32(V)+20)
r=m.T0[W].(func(*base.Module,int32)int32)(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(r))
Z= *_i32(a,uint32(Y)+12)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,r,b+144,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn35841(m,l1,aa,l2,b+80)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn35840(m,l1,59,1,l2,b+80)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn35521(m,b+80)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn35521(m,b+144)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
m.G0=b+208
return l1
c:base.Wasm_trap_unreachable()
for{}
d:x=94
*_u16(a,uint32(b)+16)=uint16(x)
y=Fn35502(m,l1,b+16,0,1)
a=m.M
z=m.ExcPending
if z==0{A= *_i32(a,uint32(l0)+4)
d=A
goto e
}
a:return 0
f:i=d+4
goto g
h:Fn35840(m,l1,123,1,l2,b+80)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
if j!=0{goto r
}
k=0
s:Fn35842(m,l1,k,l2,b+80)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn35840(m,l1,125,1,l2,b+80)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto k
r:k=j+4
goto s
i:n=l+4
goto j
l:p=o+4
goto m
n:I=36
*_u16(a,uint32(b)+16)=uint16(I)
J=Fn35502(m,l1,b+16,0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto o
p:N=2
*_u16(a,uint32(c)+4)=uint16(N)
goto b
q:P=1
*_u16(a,uint32(c)+4)=uint16(P)
*_i64(a,uint32(c)+12)=0
goto b
}
func Fn34105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,z,A,b,j,B,C,D,E,c,F,G,k,H,f,g int32
var I,d,J,K,L,N,O,P,Q,l,R,S,n,T,o,p int32
var U,V,q,r,h,W,X,Y,Z,s,t,aa,u,v,i,e int32
var w,ab,ac int32
var x int64
_=ab
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
b=A-112
m.G0=b
j= *_i32(a,uint32(l2)+8)
B= *_i32(a,uint32(l2)+12)
if j<B{goto e
}
f:m.G0=b+112
return
d:base.Wasm_trap_unreachable()
for{}
e:x=0
*_i64(a,uint32(b)+92)=x
*_i32(a,uint32(b)+108)=0
*_i64(a,uint32(b)+100)=x
*_i32(a,uint32(b)+84)=l1
C= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+88)=C
D= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+96)=D
E=2
*_u16(a,uint32(b)+24)=uint16(E)
*_i32(a,uint32(b)+20)=26254004
c=j
g: *_i32(a,uint32(b)+100)=c
F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(F)+40)
k=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if uint32(k)<65536{goto h
}
f=2
i:g=f+c
*_i32(a,uint32(b)+104)=g
I= *_i32(a,uint32(l0)+76)
d=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k,22136,b+84,b+16,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l3==0{goto b
}
K=int32(*_u8(a,uint32(b)+109))
if K==0{goto b
}
L= *_i32(a,uint32(b)+100)
w=L
j: *_i32(a,uint32(l2)+8)=w
ab=Fn35521(m,b+20)
a=m.M
ac=m.ExcPending
if ac==0{goto f
}
a:return
h:f=1
goto i
b:if d<0{goto k
}
if uint32(d)<=31{goto l
}
l=b+20
R=int32(*_u8(a,uint32(l)+4))
if R&1!=0{goto m
}
n:n=0
T= *_i32(a,uint32(b)+28)
o=int32(*_i16(a,uint32(b)+24))
if o<n{goto o
}
p=o>>5
p:Fn35557(m,b+20,n,p,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+28)
q=int32(*_i16(a,uint32(b)+24))
if q<0{goto q
}
r=q>>5
r:h=r
s:W= *_i32(a,uint32(b)+100)
X= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(X)+16)
m.T0[Y].(func(*base.Module,int32,int32,int32,int32))(m,l1,W,g,b+20)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *_i32(a,uint32(l2)+12)
if h==f{i=s
e=g
goto c
}
t=h-f
aa= *_i32(a,uint32(l2)+4)
u=t+aa
*_i32(a,uint32(l2)+4)=u
v=s+t
*_i32(a,uint32(l2)+12)=v
*_i32(a,uint32(b)+96)=u
i=v
e=h+c
c:if e<i{c=e
goto g
}
w=e
goto j
k:N= *_i32(a,uint32(l2)+12)
i=N
e=g
goto c
l:O= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=O
Fn35513(m,b+20,0,b+12,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=Q
h=d
goto s
m:S=2
*_u16(a,uint32(l)+4)=uint16(S)
goto n
o:p=T
goto p
q:r=V
goto r
}
func Fn34136(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,h,r,c,s,i,t,u,v,w,x,g,y,z,k int32
var f,A,j,B,C,D,E,F,d,G,l,n,H,I,J,K int32
var L,e,N,o,p,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae int32
_,_,_,_,_,_,_,_,_=H,J,O,Q,T,V,Y,aa,ac
q=m.G0
b=q-336
m.G0=b
h=Fn34278(m,220)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h!=0{goto e
}
f:m.G0=b+336
return h
a:return 0
e: *_i32(a,uint32(b)+268)=25893298
c=b+272
s=8
*_u16(a,uint32(c)+4)=uint16(s)
*_i32(a,uint32(c))=26254004
i= *_i32(a,uint32(b+268))
if i==0{goto g
}
u=int32(*_u16(a,uint32(i+4)))
if u!=0{goto h
}
w=72
*_i32(a,uint32(c)+16)=i
*_u16(a,uint32(c)+4)=uint16(w)
*_i32(a,uint32(c)+12)=3
b:x=2
*_u16(a,uint32(b)+208)=uint16(x)
*_i32(a,uint32(b)+204)=26254004
g=Fn34278(m,220)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{goto i
}
j:e=Fn34166(m,h,l0,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=2
*_u16(a,uint32(e)+144)=uint16(o)
p=26254004
*_i32(a,uint32(e)+140)=p
*_u16(a,uint32(e)+80)=uint16(o)
*_i32(a,uint32(e)+76)=p
*_i32(a,uint32(e))=25893180
O=Fn35527(m,e+76,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35527(m,e+140,b+204)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(e)+216)=g
S=1
*_u8(a,uint32(e)+212)=uint8(S)
*_i64(a,uint32(e)+204)=17179869200
if g!=0{goto k
}
c:aa=Fn35521(m,b+204)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn35521(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b))=ae
goto f
g:t=2
*_u16(a,uint32(c)+4)=uint16(t)
goto b
h:v=1
*_u16(a,uint32(c)+4)=uint16(v)
*_i64(a,uint32(c)+12)=0
goto b
i:z=2
*_u16(a,uint32(b)+144)=uint16(z)
k=26254004
*_i32(a,uint32(b)+140)=k
*_i32(a,uint32(b)+72)=25893304
f=b+76
A=8
*_u16(a,uint32(f)+4)=uint16(A)
*_i32(a,uint32(f))=k
j= *_i32(a,uint32(b+72))
if j==0{goto l
}
C=int32(*_u16(a,uint32(j+4)))
if C!=0{goto m
}
E=72
*_i32(a,uint32(f)+16)=j
*_u16(a,uint32(f)+4)=uint16(E)
*_i32(a,uint32(f)+12)=3
d:F=2
*_u16(a,uint32(b)+12)=uint16(F)
*_i32(a,uint32(b)+8)=26254004
d=Fn34166(m,g,b+140,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=2
*_u16(a,uint32(d)+144)=uint16(l)
n=26254004
*_i32(a,uint32(d)+140)=n
*_u16(a,uint32(d)+80)=uint16(l)
*_i32(a,uint32(d)+76)=n
*_i32(a,uint32(d))=25893180
H=Fn35527(m,d+76,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35527(m,d+140,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+216)=0
L=1
*_u8(a,uint32(d)+212)=uint8(L)
*_i64(a,uint32(d)+204)=34359738384
goto j
l:B=2
*_u16(a,uint32(f)+4)=uint16(B)
goto d
m:D=1
*_u16(a,uint32(f)+4)=uint16(D)
*_i64(a,uint32(f)+12)=0
goto d
k:T=Fn35521(m,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn35521(m,b+76)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+4)=X
Y=Fn35521(m,b+140)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
goto c
}
func Fn34555(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,al,p,am,L,N,an,b,q,ao,ap,aq,O,P,ar,as int32
var C,at,au,Q,g,av,aw,ax,ay,az,aA,aB,w,r,aC,D int32
var aD,h,aE,aF,R,i,aG,aH,j,aI,aJ,aK,aL,aM,aN,x int32
var aO,d,S,T,aP,aQ,aR,aS,U,V,W,X,Y,aT,s,E int32
var y,F,G,H,c,aU,aV,Z,k,aW,aX,aY,aZ,a0,a1,a2 int32
var z,t,a3,I,a4,l,a5,a6,aa,n,a7,a8,o,a9,ba,bb int32
var bc,bd,be,A,bf,e,ab,ac,bg,bh,bi,bj,ad,ae,af,ag int32
var ah,bk,u,J,v,bl,bm,bn,ai,bo,K,aj,ak,bp,f,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
B=0
al=m.G0
p=al-16
m.G0=p
am= *_i32(a,uint32(l0)+32)
L=1
N=Fn35194(m,am,B,L,L,B,p+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if 0<=N{goto p
}
q:f=44032
r:bq= *_i32(a,uint32(l1))
br= *_i32(a,uint32(l1)+4)
m.T0[br].(func(*base.Module,int32,int32))(m,bq,f)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l1))
bu= *_i32(a,uint32(l1)+4)
m.T0[bu].(func(*base.Module,int32,int32))(m,bt,f+1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if 55175<uint32(f){goto m
}
bw= *_i32(a,uint32(l1))
bx= *_i32(a,uint32(l1)+4)
m.T0[bx].(func(*base.Module,int32,int32))(m,bw,f+28)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l1))
bA= *_i32(a,uint32(l1)+4)
m.T0[bA].(func(*base.Module,int32,int32))(m,bz,f+29)
a=m.M
bB=m.ExcPending
if bB==0{f=f+56
goto r
}
a:return
p:b=B
q=N
s:ao= *_i32(a,uint32(l1))
ap= *_i32(a,uint32(l1)+4)
m.T0[ap].(func(*base.Module,int32,int32))(m,ao,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if b==q{goto b
}
O= *_i32(a,uint32(p)+12)
P=O&65535
ar=int32(*_u16(a,uint32(l0)+22))
if uint32(P)<uint32(ar){goto b
}
as=int32(*_u16(a,uint32(l0)+26))
if uint32(as)<=uint32(P){goto b
}
if uint32(O&6)<3{goto b
}
C=0
at=int32(*_u16(a,uint32(l0)+4))
if b<at{y=C
goto g
}
if uint32(b)<=65535{goto t
}
u:if b&-1024!=55296{goto v
}
D=1
aD=int32(*_u16(a,uint32(l0)+22))
if uint32(D)<uint32(aD){d=D
goto e
}
h=D
w:aE=int32(*_u16(a,uint32(l0)+30))
if uint32(aE)<=uint32(h){s=0
goto c
}
aF=int32(*_u16(a,uint32(l0)+26))
if uint32(aF)<=uint32(h){d=h
goto e
}
R=h&6
if 3<=uint32(R){goto x
}
E=int32(uint32(R)>>1)
n:y=E
g:if q<=b{goto b
}
F=b
G=y
y:H=0
c=F+1
aU=int32(*_u16(a,uint32(l0)+4))
if c<aU{v=H
goto h
}
if F<=65534{goto z
}
A:if c&-1024!=55296{goto B
}
I=1
a4=int32(*_u16(a,uint32(l0)+22))
if uint32(I)<uint32(a4){e=I
goto f
}
l=I
C:a5=int32(*_u16(a,uint32(l0)+30))
if uint32(a5)<=uint32(l){u=0
goto d
}
a6=int32(*_u16(a,uint32(l0)+26))
if uint32(a6)<=uint32(l){e=l
goto f
}
aa=l&6
if 3<=uint32(aa){goto D
}
J=int32(uint32(aa)>>1)
o:v=J
h:if G&65535!=v{goto E
}
ai=G
F:if c!=q{F=c
G=ai
goto y
}
b:bo= *_i32(a,uint32(l0)+32)
K=1
aj=q+K
ak=Fn35194(m,bo,aj,K,K,0,p+12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if 0<=ak{b=aj
q=ak
goto s
}
goto q
t:au= *_i32(a,uint32(l0)+40)
Q=int32(*_u8(a,uint32(au+int32(uint32(b)>>8))))
if Q==0{y=C
goto g
}
if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&Q==0{y=C
goto g
}
goto u
c:E=s
goto n
e:S=0
T=d&65535
aP=int32(*_u16(a,uint32(l0)+10))
if uint32(T)<=uint32(aP){s=S
goto c
}
aQ=int32(*_u16(a,uint32(l0)+12))
if T==aQ|1{s=S
goto c
}
aR= *_i32(a,uint32(l0)+36)
aS=int32(*_u16(a,uint32(l0)+22))
U=int32(*_u16(a,uint32(l0)+26))
if uint32(d&65535)<uint32(U){goto G
}
V=aS+(d-U)
H:W=aR+V&65534
X=int32(*_u16(a,uint32(W)))
Y=int32(uint32(X)>>8)
if X&128==0{s=Y
goto c
}
aT=int32(*_u8(a,uint32(W-1)))
s=aT<<8|Y
goto c
v:g= *_i32(a,uint32(l0)+32)
av= *_i32(a,uint32(g)+4)
if uint32(b)<=65535{goto I
}
if uint32(b)<=1114111{goto J
}
aB= *_i32(a,uint32(g)+12)
w=aB-1
i:r=int32(*_u16(a,uint32(av+w<<1)))
aC=int32(*_u16(a,uint32(l0)+22))
if uint32(r)<uint32(aC){d=r
goto e
}
if uint32(r)<64512{h=r
goto w
}
E=int32(uint32(r)>>1)&255*257
goto n
I:aw= *_i32(a,uint32(g))
ax=int32(*_u16(a,uint32(aw+int32(uint32(b)>>5)&134217726)))
w=ax+b&63
goto i
J:ay= *_i32(a,uint32(g)+16)
if!(ay<=b){aA=Fn35190(m,g,b)
a=m.M
w=aA
goto i
}
az= *_i32(a,uint32(g)+12)
w=az-2
goto i
x:i= *_i32(a,uint32(l0)+32)
aG= *_i32(a,uint32(i)+4)
aH=int32(*_u16(a,uint32(l0)+24))
j=b+int32(uint32(h)>>3)-aH
if uint32(j)<=65535{goto K
}
if uint32(j)<=1114111{goto L
}
aN= *_i32(a,uint32(i)+12)
x=aN-1
j:aO=int32(*_u16(a,uint32(aG+x<<1)))
d=aO
goto e
K:aI= *_i32(a,uint32(i))
aJ=int32(*_u16(a,uint32(aI+int32(uint32(j)>>5)&134217726)))
x=aJ+j&63
goto j
L:aK= *_i32(a,uint32(i)+16)
if!(aK<=j){aM=Fn35190(m,i,j)
a=m.M
x=aM
goto j
}
aL= *_i32(a,uint32(i)+12)
x=aL-2
goto j
G:V=d
goto H
z:aV= *_i32(a,uint32(l0)+40)
Z=int32(*_u8(a,uint32(aV+int32(uint32(c)>>8))))
if Z==0{v=H
goto h
}
if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&Z==0{v=H
goto h
}
goto A
d:J=u
goto o
f:ab=0
ac=e&65535
bg=int32(*_u16(a,uint32(l0)+10))
if uint32(ac)<=uint32(bg){u=ab
goto d
}
bh=int32(*_u16(a,uint32(l0)+12))
if ac==bh|1{u=ab
goto d
}
bi= *_i32(a,uint32(l0)+36)
bj=int32(*_u16(a,uint32(l0)+22))
ad=int32(*_u16(a,uint32(l0)+26))
if uint32(e&65535)<uint32(ad){goto M
}
ae=bj+(e-ad)
N:af=bi+ae&65534
ag=int32(*_u16(a,uint32(af)))
ah=int32(uint32(ag)>>8)
if ag&128==0{u=ah
goto d
}
bk=int32(*_u8(a,uint32(af-1)))
u=bk<<8|ah
goto d
B:k= *_i32(a,uint32(l0)+32)
aW= *_i32(a,uint32(k)+4)
if uint32(c)<=65535{goto O
}
if uint32(c)<=1114111{goto P
}
a2= *_i32(a,uint32(k)+12)
z=a2-1
k:t=int32(*_u16(a,uint32(aW+z<<1)))
a3=int32(*_u16(a,uint32(l0)+22))
if uint32(t)<uint32(a3){e=t
goto f
}
if uint32(t)<64512{l=t
goto C
}
J=int32(uint32(t)>>1)&255*257
goto o
O:aX= *_i32(a,uint32(k))
aY=int32(*_u16(a,uint32(aX+int32(uint32(c)>>5)&134217726)))
z=aY+c&63
goto k
P:aZ= *_i32(a,uint32(k)+16)
if!(aZ<=c){a1=Fn35190(m,k,c)
a=m.M
z=a1
goto k
}
a0= *_i32(a,uint32(k)+12)
z=a0-2
goto k
D:n= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(n)+4)
a8=int32(*_u16(a,uint32(l0)+24))
o=c+int32(uint32(l)>>3)-a8
if uint32(o)<=65535{goto Q
}
if uint32(o)<=1114111{goto R
}
be= *_i32(a,uint32(n)+12)
A=be-1
l:bf=int32(*_u16(a,uint32(a7+A<<1)))
e=bf
goto f
Q:a9= *_i32(a,uint32(n))
ba=int32(*_u16(a,uint32(a9+int32(uint32(o)>>5)&134217726)))
A=ba+o&63
goto l
R:bb= *_i32(a,uint32(n)+16)
if!(bb<=o){bd=Fn35190(m,n,o)
a=m.M
A=bd
goto l
}
bc= *_i32(a,uint32(n)+12)
A=bc-2
goto l
M:ae=e
goto N
E:bl= *_i32(a,uint32(l1))
bm= *_i32(a,uint32(l1)+4)
m.T0[bm].(func(*base.Module,int32,int32))(m,bl,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ai=v
goto F
m:bC= *_i32(a,uint32(l1))
bD= *_i32(a,uint32(l1)+4)
m.T0[bD].(func(*base.Module,int32,int32))(m,bC,55204)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
m.G0=p+16
return
goto m
}
func Fn34657(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,d,l,z,n,A,o,B,j,C,D,E,p,F int32
var G,e,b,H,I,J,f,g,K,L,N,O,P,Q,q,R int32
var h,S,T,U,r,s,V,t,W,X,k,u,Y,c,i int32
var Z,aa,v int64
_=F
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
d=y-16
m.G0=d
if l0!=l1{goto f
}
g:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
f:if l0!=l1{goto h
}
i:j= *_i32(a,uint32(l0)+248)
if j!=0{goto j
}
k: *_i32(a,uint32(d)+12)=0
p=112
F=Fn35799(m,l0+p,l1+p,d+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e= *_i32(a,uint32(l0)+260)
b=l0+264
if e==b{goto b
}
if e==0{goto b
}
H= *_i32(a,uint32(e))
I= *_i32(a,uint32(H)+4)
m.T0[I].(func(*base.Module,int32))(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b: *_i32(a,uint32(l0)+260)=b
f=l1+264
g= *_i32(a,uint32(l1)+260)
if g==0{goto c
}
if f==g{goto c
}
K= *_i32(a,uint32(g))
L= *_i32(a,uint32(K)+32)
N=m.T0[L].(func(*base.Module,int32)int32)(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+260)=N
c:Z= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+4)=Z
aa= *_i64(a,uint32(f)+12)
*_i64(a,uint32(b)+12)=aa
P= *_i32(a,uint32(f)+20)
*_i32(a,uint32(b)+20)=P
Q= *_i32(a,uint32(l0)+260)
if Q==0{goto l
}
m:q= *_i32(a,uint32(l0)+224)
if q!=0{goto n
}
o:h= *_i32(a,uint32(l1)+224)
if h!=0{goto p
}
q:T= *_i32(a,uint32(l0)+292)
Fn34280(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
r=0
*_i32(a,uint32(l0)+292)=r
s= *_i32(a,uint32(l0)+224)
if s==r{goto d
}
V= *_i32(a,uint32(s)+4)
t= *_i32(a,uint32(V)+12)
if t==0{goto d
}
W=Fn34278(m,t<<2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+292)=W
d:k= *_i32(a,uint32(l1)+232)
*_i32(a,uint32(l0)+232)=k
u= *_i32(a,uint32(l1)+236)
*_i32(a,uint32(l0)+236)=u
Y=int32(*_u8(a,uint32(l1)+288))
*_u8(a,uint32(l0)+288)=uint8(Y)
c= *_i32(a,uint32(l0)+240)
*_u16(a,uint32(c)+536)=uint16(u)
*_i32(a,uint32(c)+24)=k
*_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=k
*_i64(a,uint32(c)+8)=0
i= *_i32(a,uint32(l0)+244)
v=0
*_i64(a,uint32(i)+28)=v
*_i32(a,uint32(i)+24)= -1
*_i64(a,uint32(i)+36)=v
Fn24989(m,i+4)
a=m.M
goto g
h:l=4
Fn34404(m,l0+l,l1+l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=40
Fn34404(m,l0+n,l1+n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=76
Fn34404(m,l0+o,l1+o)
a=m.M
B=m.ExcPending
if B==0{goto i
}
a:return
j:C= *_i32(a,uint32(j))
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+248)=0
goto k
l: *_i32(a,uint32(l0)+260)=b
goto m
n:Fn34698(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+224)=0
goto o
p:S= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=S+1
*_i32(a,uint32(l0)+224)=h
goto q
}
func Fn36209(m*base.Module,l0 int32,l1 int32){a:=m.M
var aK,aL,aM,l,g,b,aN,R,r,aO,aP,aQ,aR,n,h,c int32
var aS,S,s,aT,T,U,t,V,u,aU,v,aV,aW,W,aX,aY int32
var aZ,X,Y,a0,a1,a2,a3,w,Z,aa,a4,a5,a6,a7,a8,ab int32
var ac,x,ad,y,a9,z,ba,bb,ae,bc,bd,be,af,ag,bf,bg int32
var bh,bi,bj,o,i,d,bk,ah,A,bl,ai,aj,B,ak,C,bm int32
var D,bn,bo,al,bp,bq,br,am,an,bs,bt,bu,bv,E,ao,ap int32
var bw,bx,by,bz,bA,bB,bC,F,bD,bE,bF,p,j,e,bG,aq int32
var G,bH,ar,as,H,at,I,bI,J,bJ,bK,au,bL,bM,bN,av int32
var aw,bO,bP,bQ,bR,K,ax,ay,bS,bT,bU,bV,bW,az,bX,bY int32
var bZ,q,k,f,b0,aA,L,b1,aB,aC,N,aD,O,b2,P,b3 int32
var b4,aE,b5,b6,b7,aF,aG,b8,b9,ca,cb,Q,aH,aI,cc,cd int32
var ce,cf,cg,aJ,ch,ci,cj,ck,cl int32
aK=m.G0
aL=m.G4
if aK-aL<65536{goto z
}
aM=m.G0
m.G0=aM-32
l=l0
g=l1
f:b=l
p:aN= *_i32(a,uint32(b))
switch aN-4{case 0:goto A
case 1:goto B
case 2:goto C
case 3:R=g
goto q
case 4:goto D
case 5:goto E
default:}
a:cl=m.G0
m.G0=cl+32
return
z:base.Wasm_trap_unreachable()
for{}
k:ck= *_i32(a,uint32(b)+12)
b=ck
goto p
E:if 256<=uint32(g){goto F
}
G:if g&4==0{goto k
}
ci= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ci|1024
cj= *_i32(a,uint32(b)+12)
b=cj
goto p
B:be= *_i32(a,uint32(b)+16)
switch be{case 0:goto H
default:goto k
case 3:goto I
}
C:ae= *_i32(a,uint32(b)+16)
if base.I32_popcnt(ae)!=1{goto a
}
switch base.I32_ctz(ae){case 0,2:goto J
case 1,3:goto K
default:goto a
}
A:ac=g|4
x= *_i32(a,uint32(b)+20)
if 1<x{goto L
}
ad=g
M:if x== -1{goto N
}
y=ad
O:a9= *_i32(a,uint32(b)+16)
if a9==x{goto P
}
z=y|8
Q:if 256<=uint32(z){goto R
}
S:bb= *_i32(a,uint32(b)+12)
l=bb
g=z
goto f
q:r=b
T:aO= *_i32(a,uint32(r)+12)
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto U
}
aR=m.G0
m.G0=aR-32
n=aO
h=R
g:c=n
r:aS= *_i32(a,uint32(c))
switch aS-4{case 0:goto V
case 1:goto W
case 2:goto X
case 3:S=h
goto s
case 4:goto Y
case 5:goto Z
default:}
b:a8=m.G0
m.G0=a8+32
ab= *_i32(a,uint32(r)+16)
if ab!=0{r=ab
goto T
}
goto a
D:R=g|1
goto q
U:base.Wasm_trap_unreachable()
for{}
l:a7= *_i32(a,uint32(c)+12)
c=a7
goto r
Z:if 256<=uint32(h){goto aa
}
ab:if h&4==0{goto l
}
a5= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a5|1024
a6= *_i32(a,uint32(c)+12)
c=a6
goto r
W:aZ= *_i32(a,uint32(c)+16)
switch aZ{case 0:goto ac
default:goto l
case 3:goto ad
}
X:W= *_i32(a,uint32(c)+16)
if base.I32_popcnt(W)!=1{goto b
}
switch base.I32_ctz(W){case 0,2:goto ae
case 1,3:goto af
default:goto b
}
V:U=h|4
t= *_i32(a,uint32(c)+20)
if 1<t{goto ag
}
V=h
ah:if t== -1{goto ai
}
u=V
aj:aU= *_i32(a,uint32(c)+16)
if aU==t{goto ak
}
v=u|8
al:if 256<=uint32(v){goto am
}
an:aW= *_i32(a,uint32(c)+12)
n=aW
h=v
goto g
s:s=c
ao:aT= *_i32(a,uint32(s)+12)
Fn36209(m,aT,S)
a=m.M
T= *_i32(a,uint32(s)+16)
if T!=0{s=T
goto ao
}
goto b
Y:S=h|1
goto s
ag:V=U
goto ah
ai:u=U
goto aj
ak:v=u
goto al
am:aV= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aV|134217728
goto an
ae:aY= *_i32(a,uint32(c)+12)
n=aY
h=h|256
goto g
af:aX= *_i32(a,uint32(c)+12)
n=aX
h=h|258
goto g
ad:a3= *_i32(a,uint32(c)+12)
w=h|1
Fn36209(m,a3,w)
a=m.M
Z= *_i32(a,uint32(c)+20)
if Z!=0{goto ap
}
aq:aa= *_i32(a,uint32(c)+24)
if aa!=0{n=aa
h=w
goto g
}
goto b
ac:X= *_i32(a,uint32(c)+4)
if X&8==0{*_i32(a,uint32(c)+4)=X|8
a0= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=a0|h
a1= *_i32(a,uint32(c)+12)
Fn36209(m,a1,h)
a=m.M
a2= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a2& -9
goto b
}
Y= *_i32(a,uint32(c)+32)
if h&(Y^-1)==0{goto b
}
*_i32(a,uint32(c)+32)=h|Y
goto l
ap:Fn36209(m,Z,w)
a=m.M
goto aq
aa:a4= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a4|134217728
goto ab
L:ad=ac
goto M
N:y=ac
goto O
P:z=y
goto Q
R:ba= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ba|134217728
goto S
J:bd= *_i32(a,uint32(b)+12)
l=bd
g=g|256
goto f
K:bc= *_i32(a,uint32(b)+12)
l=bc
g=g|258
goto f
I:bC= *_i32(a,uint32(b)+12)
F=g|1
bD=m.G0
bE=m.G4
if bD-bE<65536{goto ar
}
bF=m.G0
m.G0=bF-32
p=bC
j=F
h:e=p
t:bG= *_i32(a,uint32(e))
switch bG-4{case 0:goto as
case 1:goto at
case 2:goto au
case 3:aq=j
goto u
case 4:goto av
case 5:goto aw
default:}
c:bW=m.G0
m.G0=bW+32
az= *_i32(a,uint32(b)+20)
if az!=0{goto ax
}
ay:aJ= *_i32(a,uint32(b)+24)
if aJ!=0{l=aJ
g=F
goto f
}
goto a
H:af= *_i32(a,uint32(b)+4)
if af&8!=0{goto az
}
*_i32(a,uint32(b)+4)=af|8
bf= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=bf|g
bg= *_i32(a,uint32(b)+12)
bh=m.G0
bi=m.G4
if bh-bi<65536{goto aA
}
bj=m.G0
m.G0=bj-32
o=bg
i=g
i:d=o
v:bk= *_i32(a,uint32(d))
switch bk-4{case 0:goto aB
case 1:goto aC
case 2:goto aD
case 3:ah=i
goto w
case 4:goto aE
case 5:goto aF
default:}
d:bA=m.G0
m.G0=bA+32
bB= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bB& -9
goto a
az:ag= *_i32(a,uint32(b)+32)
if g&(ag^-1)==0{goto a
}
*_i32(a,uint32(b)+32)=g|ag
goto k
aA:base.Wasm_trap_unreachable()
for{}
m:bz= *_i32(a,uint32(d)+12)
d=bz
goto v
aF:if 256<=uint32(i){goto aG
}
aH:if i&4==0{goto m
}
bx= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bx|1024
by= *_i32(a,uint32(d)+12)
d=by
goto v
aC:br= *_i32(a,uint32(d)+16)
switch br{case 0:goto aI
default:goto m
case 3:goto aJ
}
aD:al= *_i32(a,uint32(d)+16)
if base.I32_popcnt(al)!=1{goto d
}
switch base.I32_ctz(al){case 0,2:goto aK
case 1,3:goto aL
default:goto d
}
aB:aj=i|4
B= *_i32(a,uint32(d)+20)
if 1<B{goto aM
}
ak=i
aN:if B== -1{goto aO
}
C=ak
aP:bm= *_i32(a,uint32(d)+16)
if bm==B{goto aQ
}
D=C|8
aR:if 256<=uint32(D){goto aS
}
aT:bo= *_i32(a,uint32(d)+12)
o=bo
i=D
goto i
w:A=d
aU:bl= *_i32(a,uint32(A)+12)
Fn36209(m,bl,ah)
a=m.M
ai= *_i32(a,uint32(A)+16)
if ai!=0{A=ai
goto aU
}
goto d
aE:ah=i|1
goto w
aM:ak=aj
goto aN
aO:C=aj
goto aP
aQ:D=C
goto aR
aS:bn= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bn|134217728
goto aT
aK:bq= *_i32(a,uint32(d)+12)
o=bq
i=i|256
goto i
aL:bp= *_i32(a,uint32(d)+12)
o=bp
i=i|258
goto i
aJ:bv= *_i32(a,uint32(d)+12)
E=i|1
Fn36209(m,bv,E)
a=m.M
ao= *_i32(a,uint32(d)+20)
if ao!=0{goto aV
}
aW:ap= *_i32(a,uint32(d)+24)
if ap!=0{o=ap
i=E
goto i
}
goto d
aI:am= *_i32(a,uint32(d)+4)
if am&8==0{*_i32(a,uint32(d)+4)=am|8
bs= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+32)=bs|i
bt= *_i32(a,uint32(d)+12)
Fn36209(m,bt,i)
a=m.M
bu= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bu& -9
goto d
}
an= *_i32(a,uint32(d)+32)
if i&(an^-1)==0{goto d
}
*_i32(a,uint32(d)+32)=i|an
goto m
aV:Fn36209(m,ao,E)
a=m.M
goto aW
aG:bw= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bw|134217728
goto aH
ar:base.Wasm_trap_unreachable()
for{}
n:bV= *_i32(a,uint32(e)+12)
e=bV
goto t
aw:if 256<=uint32(j){goto aX
}
aY:if j&4==0{goto n
}
bT= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bT|1024
bU= *_i32(a,uint32(e)+12)
e=bU
goto t
at:bN= *_i32(a,uint32(e)+16)
switch bN{case 0:goto aZ
default:goto n
case 3:goto a0
}
au:au= *_i32(a,uint32(e)+16)
if base.I32_popcnt(au)!=1{goto c
}
switch base.I32_ctz(au){case 0,2:goto a1
case 1,3:goto a2
default:goto c
}
as:as=j|4
H= *_i32(a,uint32(e)+20)
if 1<H{goto a3
}
at=j
a4:if H== -1{goto a5
}
I=at
a6:bI= *_i32(a,uint32(e)+16)
if bI==H{goto a7
}
J=I|8
a8:if 256<=uint32(J){goto a9
}
ba:bK= *_i32(a,uint32(e)+12)
p=bK
j=J
goto h
u:G=e
bb:bH= *_i32(a,uint32(G)+12)
Fn36209(m,bH,aq)
a=m.M
ar= *_i32(a,uint32(G)+16)
if ar!=0{G=ar
goto bb
}
goto c
av:aq=j|1
goto u
a3:at=as
goto a4
a5:I=as
goto a6
a7:J=I
goto a8
a9:bJ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bJ|134217728
goto ba
a1:bM= *_i32(a,uint32(e)+12)
p=bM
j=j|256
goto h
a2:bL= *_i32(a,uint32(e)+12)
p=bL
j=j|258
goto h
a0:bR= *_i32(a,uint32(e)+12)
K=j|1
Fn36209(m,bR,K)
a=m.M
ax= *_i32(a,uint32(e)+20)
if ax!=0{goto bc
}
bd:ay= *_i32(a,uint32(e)+24)
if ay!=0{p=ay
j=K
goto h
}
goto c
aZ:av= *_i32(a,uint32(e)+4)
if av&8==0{*_i32(a,uint32(e)+4)=av|8
bO= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=bO|j
bP= *_i32(a,uint32(e)+12)
Fn36209(m,bP,j)
a=m.M
bQ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bQ& -9
goto c
}
aw= *_i32(a,uint32(e)+32)
if j&(aw^-1)==0{goto c
}
*_i32(a,uint32(e)+32)=j|aw
goto n
bc:Fn36209(m,ax,K)
a=m.M
goto bd
aX:bS= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bS|134217728
goto aY
ax:bX=m.G0
bY=m.G4
if bX-bY<65536{goto be
}
bZ=m.G0
m.G0=bZ-32
q=az
k=F
j:f=q
x:b0= *_i32(a,uint32(f))
switch b0-4{case 0:goto bf
case 1:goto bg
case 2:goto bh
case 3:aA=k
goto y
case 4:goto bi
case 5:goto bj
default:}
e:cg=m.G0
m.G0=cg+32
goto ay
be:base.Wasm_trap_unreachable()
for{}
o:cf= *_i32(a,uint32(f)+12)
f=cf
goto x
bj:if 256<=uint32(k){goto bk
}
bl:if k&4==0{goto o
}
cd= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=cd|1024
ce= *_i32(a,uint32(f)+12)
f=ce
goto x
bg:b7= *_i32(a,uint32(f)+16)
switch b7{case 0:goto bm
default:goto o
case 3:goto bn
}
bh:aE= *_i32(a,uint32(f)+16)
if base.I32_popcnt(aE)!=1{goto e
}
switch base.I32_ctz(aE){case 0,2:goto bo
case 1,3:goto bp
default:goto e
}
bf:aC=k|4
N= *_i32(a,uint32(f)+20)
if 1<N{goto bq
}
aD=k
br:if N== -1{goto bs
}
O=aD
bt:b2= *_i32(a,uint32(f)+16)
if b2==N{goto bu
}
P=O|8
bv:if 256<=uint32(P){goto bw
}
bx:b4= *_i32(a,uint32(f)+12)
q=b4
k=P
goto j
y:L=f
by:b1= *_i32(a,uint32(L)+12)
Fn36209(m,b1,aA)
a=m.M
aB= *_i32(a,uint32(L)+16)
if aB!=0{L=aB
goto by
}
goto e
bi:aA=k|1
goto y
bq:aD=aC
goto br
bs:O=aC
goto bt
bu:P=O
goto bv
bw:b3= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=b3|134217728
goto bx
bo:b6= *_i32(a,uint32(f)+12)
q=b6
k=k|256
goto j
bp:b5= *_i32(a,uint32(f)+12)
q=b5
k=k|258
goto j
bn:cb= *_i32(a,uint32(f)+12)
Q=k|1
Fn36209(m,cb,Q)
a=m.M
aH= *_i32(a,uint32(f)+20)
if aH!=0{goto bz
}
bA:aI= *_i32(a,uint32(f)+24)
if aI!=0{q=aI
k=Q
goto j
}
goto e
bm:aF= *_i32(a,uint32(f)+4)
if aF&8==0{*_i32(a,uint32(f)+4)=aF|8
b8= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=b8|k
b9= *_i32(a,uint32(f)+12)
Fn36209(m,b9,k)
a=m.M
ca= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=ca& -9
goto e
}
aG= *_i32(a,uint32(f)+32)
if k&(aG^-1)==0{goto e
}
*_i32(a,uint32(f)+32)=k|aG
goto o
bz:Fn36209(m,aH,Q)
a=m.M
goto bA
bk:cc= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=cc|134217728
goto bl
F:ch= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ch|134217728
goto G
}
func Fn36616(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,C,d,p,q,i,r,s,t,c,e,f,u,v,g int32
var j,h,k,w,D,x,l,E,n,y,z,F,G,A,H,I int32
var o int32
B=m.G0
b=B-48
m.G0=b
C=Fn37997(m,l0)
a=m.M
d=Fn38022(m,C+1)
a=m.M
if d!=0{goto h
}
A=0
Fn36718(m,l1,8402340,A)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
o=A
c:m.G0=b+48
return o
a:Fn38023(m,d)
a=m.M
o=0
goto c
d: *_i32(a,uint32(b)+16)=l0
Fn36718(m,l1,9594072,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
h:p=int32(*_u8(a,uint32(l0)))
if p==32{goto i
}
s=l0
t=p
j:c=s
e=t
f=d
k:u=e&255
switch u-32{case 0:goto l
case 1,2,3,4:goto m
case 5:goto n
default:}
if u==0{z=e
goto e
}
m:x=e
l=c+1
o: *_u8(a,uint32(f))=uint8(x)
E=int32(*_u8(a,uint32(l)))
c=l
e=E
f=f+1
goto k
i:q=l0
p:i=q+1
r=int32(*_u8(a,uint32(i)))
if r==32{q=i
goto p
}
s=i
t=r
goto j
e:if z&255!=0{goto q
}
G=0
*_u8(a,uint32(f))=uint8(G)
o=d
goto c
l:n=c+1
r:y=int32(*_u8(a,uint32(n)))
if y==32{n=n+1
goto r
}
z=y
goto e
n:v= -48
g=int32(*_i8(a,uint32(c)+1))
if uint32((g-48)&255)<10{j=v
goto f
}
if uint32((g-65)&255)<6{j= -55
goto f
}
if 5<uint32((g-97)&255){goto d
}
j= -87
f:h=int32(*_i8(a,uint32(c)+2))
if uint32((h-48)&255)<10{k=v
goto g
}
if uint32((h-65)&255)<6{goto s
}
if 6<=uint32((h-97)&255){goto d
}
k= -87
g:w=h+k|(g+j)<<4
if w==0{goto t
}
x=w
l=c+3
goto o
s:k= -55
goto g
t: *_i32(a,uint32(b))=l0
Fn36718(m,l1,9594131,b)
a=m.M
D=m.ExcPending
if D==0{goto a
}
b:return 0
q: *_i32(a,uint32(b)+32)=l0
Fn36718(m,l1,9084132,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
goto a
}
func Fn37100(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,B,b,t,u,C,v,D,j,k,E,l,n,o,w,h int32
var p,q,F,G,H,x,I,y,J,c,d,e,i,f,z,g int32
var r,A,K,L,N,O,P,Q int32
s=0
B=m.G0
b=B-96
m.G0=b
t= *(*int32)(unsafe.Add(a,_consts[193]))
u= *(*int32)(unsafe.Add(a,_consts[194]))
if l0!=0{goto g
}
l=l2
n=u
o=t
h:if l!=0{h=l
p=n
q=o
goto c
}
w=0
c=w
d=n
e=o
i=s
f=w
d:if l1!=0{goto i
}
z=8649546
j:if l0!=0{goto k
}
g=z
l:r=0
A=base.B2i32(c!=r)&base.B2i32(i!=r)
if A==r{goto e
}
if f==0{goto e
}
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9735284,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
a:m.G0=b+96
return
c:F= *_i32(a,uint32(h)+4)
switch F-9{case 0,4:goto m
default:}
H=Fn15417(m,h,0)
a=m.M
x= *_i32(a,uint32(h)+32)
if x!=0{goto n
}
y=0
o:J= *_i32(a,uint32(h)+8)
c=y
d=p
e=q
i=H
f=J
goto d
g:C= *_i32(a,uint32(l0)+92)
if C==0{goto p
}
q:v= *_i32(a,uint32(l0)+156)
if v!=0{goto r
}
j=u
k=t
s:if l2!=0{h=l2
p=j
q=k
goto c
}
E= *_i32(a,uint32(l0)+100)
l=E
n=j
o=k
goto h
p: *_i32(a,uint32(l0)+92)=1
goto q
r:D= *_i32(a,uint32(l0)+160)
j=v
k=D
goto s
m:G= *_i32(a,uint32(h)+72)
c=G
d=p
e=q
i=s
f=0
goto d
n:I= *_i32(a,uint32(x)+72)
y=I
goto o
i:z=8646507
goto j
k:g=8648331
goto l
e:if c==0{goto f
}
if f==0{goto f
}
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9734851,b+16)
a=m.M
L=m.ExcPending
if L==0{goto a
}
b:return
f:if A!=0{goto t
}
if c!=0{goto u
}
if f!=0{goto v
}
*_i32(a,uint32(b)+80)=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9742251,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
t: *_i32(a,uint32(b)+40)=i
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9771802,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
u: *_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9738467,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
v: *_i32(a,uint32(b)+68)=f
*_i32(a,uint32(b)+64)=g
m.T0[d].(func(*base.Module,int32,int32,int32))(m,e,9735369,b- -64)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto a
goto a
}
func Fn37777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,S,l,n,z,o,A,T,U,V,W,c,i,X,Y,B int32
var C,D,Z,h,b,p,E,aa,q,F,G,e,ab,g,f,r int32
var j,s,H,t,I,J,K,k,L,ac,u,v,d,ad,ae,af int32
var ag,ah,w,N,ai,O,P,aj,x,Q,R int32
_,_=X,ag
y=0
S=m.G0
l=S-16
m.G0=l
n=Fn14097(m,l0,l+12,28254700,28254704,1)
a=m.M
z= -1
if n==z{goto i
}
o= *(*int32)(unsafe.Add(a,_consts[34]))
A= -1
if n!= -2{goto j
}
k:U=Fn14064(m,o,67117056,0)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
c=U
l:if c<0{x=A
goto b
}
i=0
X=base.B2i32(c<i)
if c<i{goto e
}
Y= *(*int32)(unsafe.Add(a,_consts[195]))
if Y<=c{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[196]))
if B==0{goto m
}
C=B+c*20
D= *_i32(a,uint32(C))
if 0<=D{h=D
goto a
}
Z=int32(*_u8(a,uint32(C)+8))
if Z!=1{h=c
goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=8
e=0
n:if e==0{x=A
goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[35]))
g=0
f=0
r=y
j=y
s= -4
o:H=0
*(*int32)(unsafe.Add(a,_consts[35]))=H
t=Fn37726(m,e)
a=m.M
if t==H{d=g
goto c
}
if uint32(f)<uint32(j){goto p
}
I=j<<1
if 1073741823<uint32(I){d=g
goto c
}
J=I|1
K=Fn38025(m,g,J<<2)
a=m.M
if K==0{d=g
goto c
}
k=K
L=J
q:ac=Fn37997(m,t+9)
a=m.M
u=ac+17
v=Fn38022(m,u)
a=m.M
*_i32(a,uint32(k+f<<2))=v
if v!=0{goto r
}
d=k
c:ad= *_i32(a,uint32(e))
ae= *_i32(a,uint32(e)+16)
Fn38023(m,ae)
a=m.M
af= *_i32(a,uint32(e)+32)
Fn38023(m,af)
a=m.M
Fn38023(m,e)
a=m.M
ag=Fn14042(m,ad)
a=m.M
ah= *(*int32)(unsafe.Add(a,_consts[35]))
if ah==0{goto s
}
if d==0{goto f
}
if f==0{goto f
}
w=d+s
N=r
t:ai= *_i32(a,uint32(w))
Fn38023(m,ai)
a=m.M
O=N+1
if O!=0{w=w-4
N=O
goto t
}
f:Fn38023(m,d)
a=m.M
Q= -1
u:R=Q
v:m.G0=l+16
return R
i: *(*int32)(unsafe.Add(a,_consts[35]))=44
R=z
goto v
b:Q=x
goto u
w:W=Fn37757(m,n,o,67117056)
a=m.M
c=W
goto l
j:T=int32(*_u8(a,uint32(o)))
if T!=47{goto w
}
goto k
d:return 0
g:e=G
goto n
a:b=Fn38022(m,40)
a=m.M
if b!=0{goto x
}
F=0
y:G=F
goto g
e:if c<i{G=i
goto g
}
h=c
goto a
m:h=c
goto a
x:p=Fn38022(m,4096)
a=m.M
*_i32(a,uint32(b)+16)=p
if p==0{goto z
}
E=Fn37749(m,h,p,4096,0,b+28)
a=m.M
if E!=0{goto A
}
*_i64(a,uint32(b)+32)=4294967296
*_i64(a,uint32(b)+20)=17592186044416
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=h
q=b
h:F=q
goto y
z:Fn38023(m,b)
a=m.M
q=0
goto h
A:aa= *_i32(a,uint32(b)+16)
Fn38023(m,aa)
a=m.M
Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[35]))=E
q=0
goto h
s: *(*int32)(unsafe.Add(a,_consts[35]))=ab
Fn37972(m,d,f,4,530)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
*_i32(a,uint32(l1))=d
x=f
goto b
r:if u!=0{goto B
}
C:P=1
g=k
f=f+P
r=r-P
j=L
s=s+4
goto o
p:k=g
L=j
goto q
B:base.MemoryCopy(m,v,t,u)
goto C
}
func Fn37795(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,d,e,G,f,g,H,c,h,i,I,j,k,x,J,l int32
var y,K,n,o,z,L,p,N,O,A,q,B,P,r,C,D int32
var E,s,t,u,v,w,b int32
F=m.G0
d=F-16
m.G0=d
e=Fn37980(m,l0,d+12,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
f= *_i32(a,uint32(d)+12)
if l0==f{goto d
}
g=int32(*_u8(a,uint32(f)))
if g==46{goto c
}
if g==0{goto c
}
b=0
a:m.G0=d+16
return b
b:return 0
d:b=0
goto a
c:H=int32(*_i8(a,uint32(l0)))
if 9<uint32(H-48){goto e
}
if g!=0{goto f
}
r=e&16777215
C=int32(uint32(e)>>24)
g:D=int32(uint32(r)>>16)
E=C
s=r&65535
h:t=int32(uint32(s)>>8)
u=s&255
v=D
w=E
i:if 255<uint32(w){goto j
}
*_u8(a,uint32(l1))=uint8(w)
if 255<uint32(v){goto k
}
*_u8(a,uint32(l1)+1)=uint8(v)
if 255<uint32(t){goto l
}
*_u8(a,uint32(l1)+2)=uint8(t)
if 255<uint32(u){b=0
goto a
}
*_u8(a,uint32(l1)+3)=uint8(u)
b=1
goto a
e:b=0
goto a
f:c=0
h=f+1
i=Fn37980(m,h,d+12,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
j= *_i32(a,uint32(d)+12)
if j==h{b=c
goto a
}
k=int32(*_u8(a,uint32(j)))
if k!=0{goto m
}
x=0
n:if x!=0{b=c
goto a
}
J=int32(*_i8(a,uint32(h)))
if 9<uint32(J-48){b=c
goto a
}
if k==0{goto o
}
l=j+1
y=Fn37980(m,l,d+12,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
n= *_i32(a,uint32(d)+12)
if n==l{b=c
goto a
}
o=int32(*_u8(a,uint32(n)))
if o!=0{goto p
}
z=0
q:if z!=0{b=c
goto a
}
L=int32(*_i8(a,uint32(l)))
if 9<uint32(L-48){b=c
goto a
}
if o==0{D=i
E=e
s=y
goto h
}
p=n+1
N=Fn37980(m,p,d+12,0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
A= *_i32(a,uint32(d)+12)
if A==p{b=c
goto a
}
q=int32(*_u8(a,uint32(A)))
if q!=0{goto r
}
B=0
s:if B!=0{b=c
goto a
}
P=int32(*_i8(a,uint32(p)))
if 9<uint32(P-48){b=c
goto a
}
if q==0{t=y
u=N
v=i
w=e
goto i
}
b=c
goto a
m:x=base.B2i32(k!=46)
goto n
o:r=i
C=e
goto g
p:z=base.B2i32(o!=46)
goto q
r:B=base.B2i32(q!=46)
goto s
j:b=0
goto a
k:b=0
goto a
l:b=0
goto a
}
func Fn37881(m*base.Module,l0 float64)float64{var a,k,l,d int64
var n,e,f,o int32
var p,q,b,g,h,r,s,t,i,j,c,u,v float64
a=base.I64_reinterpret_f64(l0)
if a<=4503599627370495{goto c
}
if 9218868437227405311<uint64(a){v=l0
goto b
}
n= -1023
k=int64(uint64(a)>>32)
if k!=1072693248{goto d
}
if base.I32_wrap_i64(a)!=0{d=a
e=n
f=1072693248
goto a
}
return float64(0)
b:return v
a:o=f+614242
p=base.F64_convert_i32_s(int32(uint32(o)>>20)+e)
q=base.F64_mul(p,float64(0.30102999566361177))
b=base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32),float64(-1))
g=base.F64_mul(b,base.F64_mul(b,float64(0.5)))
h=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b,g))& -4294967296)
r=float64(0.4342944818781689)
s=base.F64_mul(h,r)
t=base.F64_add(q,s)
i=base.F64_div(b,base.F64_add(b,float64(2)))
j=base.F64_mul(i,i)
c=base.F64_mul(j,j)
u=base.F64_add(base.F64_mul(i,base.F64_add(g,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(j,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(b,h),g))
v=base.F64_add(t,base.F64_add(base.F64_add(s,base.F64_sub(q,t)),base.F64_add(base.F64_mul(u,r),base.F64_add(base.F64_mul(p,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(u,h),float64(2.5082946711645275e-11))))))
goto b
e:l=base.I64_reinterpret_f64(base.F64_mul(l0,float64(1.8014398509481984e+16)))
d=l
e= -1077
f=base.I32_wrap_i64(int64(uint64(l)>>32))
goto a
c:if base.F64_eq(l0,float64(0))!=0{goto f
}
if 0<=a{goto e
}
return base.F64_div(base.F64_sub(l0,l0),float64(0))
f:return math.Float64frombits(uint64(0xfff0000000000000))
d:d=a
e=n
f=base.I32_wrap_i64(k)
goto a
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
