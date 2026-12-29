//go:build !arm64 && !amd64

package p187
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p186"
"unsafe"
)
func Fn349(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32){a:=m.M
var b,L,N,g,O,h,P,i,Q,j,R,k,S,l,T,n int32
var U,c,o,V,d,p,W int32
var q,X,r,s,t,Y,u,v,w,Z,x,y,z,aa,A,B int64
var C,ab,D,E,F,ac,G,H,I,ad,J,K,e,ae,f int64
b=Fn351(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if b==0{goto a
}
N= *_i32(a,uint32(b)+4)
switch N-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:}
a:return
b:return
j:d= *_i32(a,uint32(l3)+40)
p=1
*_i32(a,uint32(d)+196)=p
*_i32(a,uint32(d)+172)=p
if l4==0{goto l
}
m: *_i64(a,uint32(d)+160)=l1
W= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+152)=W
goto a
i:c= *_i32(a,uint32(l3)+40)
o=1
*_i32(a,uint32(c)+196)=o
*_i32(a,uint32(c)+168)=o
if l4==0{goto n
}
o: *_i32(a,uint32(c)+132)=l2
V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+128)=V
ae= *_i64(a,uint32(c)+88)
*_i64(a,uint32(c)+88)=ae+(l1-base.I64_extend_i32_u(base.B2i32(0<l1)))*7
return
h:n= *_i32(a,uint32(l3)+40)
I= *_i64(a,uint32(n)+72)
ad=int64(*_i32(a,uint32(b)+8))
J=l1*ad
K=I+J
*_i64(a,uint32(n)+72)=K
if base.B2i32(J<0)==base.B2i32(K<I){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
return
g:l= *_i32(a,uint32(l3)+40)
F= *_i64(a,uint32(l)+80)
ac=int64(*_i32(a,uint32(b)+8))
G=l1*ac
H=F+G
*_i64(a,uint32(l)+80)=H
if base.B2i32(G<0)==base.B2i32(H<F){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
return
f:k= *_i32(a,uint32(l3)+40)
C= *_i64(a,uint32(k)+88)
ab=int64(*_i32(a,uint32(b)+8))
D=l1*ab
E=C+D
*_i64(a,uint32(k)+88)=E
if base.B2i32(D<0)==base.B2i32(E<C){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
return
e:j= *_i32(a,uint32(l3)+40)
z= *_i64(a,uint32(j)+96)
aa=int64(*_i32(a,uint32(b)+8))
A=l1*aa
B=z+A
*_i64(a,uint32(j)+96)=B
if base.B2i32(A<0)==base.B2i32(B<z){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
return
d:i= *_i32(a,uint32(l3)+40)
w= *_i64(a,uint32(i)+104)
Z=int64(*_i32(a,uint32(b)+8))
x=l1*Z
y=w+x
*_i64(a,uint32(i)+104)=y
if base.B2i32(x<0)==base.B2i32(y<w){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
return
c:h= *_i32(a,uint32(l3)+40)
t= *_i64(a,uint32(h)+112)
Y=int64(*_i32(a,uint32(b)+8))
u=l1*Y
v=t+u
*_i64(a,uint32(h)+112)=v
if base.B2i32(u<0)==base.B2i32(v<t){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return
k:g= *_i32(a,uint32(l3)+40)
q= *_i64(a,uint32(g)+120)
X=int64(*_i32(a,uint32(b)+8))
r=l1*X
s=q+r
*_i64(a,uint32(g)+120)=s
if base.B2i32(r<0)==base.B2i32(s<q){goto a
}
Fn338(m,l3,550,8961406)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
return
n:e=0
*_i64(a,uint32(c)+24)=e
*_i32(a,uint32(c)+184)=0
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
goto o
l:f=0
*_i64(a,uint32(d)+24)=f
*_i32(a,uint32(d)+184)=0
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+48)=f
goto m
}
func Fn711(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,Q,b,f,R,g,u,S,v,w,T,U,x,n,o,y int32
var V,W,z,A,B,C,h,X,D,Y,E,F,Z,aa,G,p int32
var q,r,H,ab,ac,ad,s,ae,I,af,ag,J,ah,e,ai,aj int32
var ak,al,am,K,L,N,O,i,j,k,l,an,ao int32
var c,ap,P,aq,t,ar,as int64
_=al
d=0
c=0
Q=m.G0
b=Q-96
m.G0=b
*_i64(a,uint32(b)+88)= -1
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=d
if uint32(f-7)<=4294967291{goto h
}
g=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u!=6{goto i
}
U= *_i32(a,uint32(g))
x=U
j:n=x
o=0
k:y=l0- -64
V=Fn11608(m,y,b+32,b+8,b+4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto l
}
h=l0+80
Fn11603(m,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
D=int32(*_u8(a,uint32(l0)+88))
if D!=6{goto m
}
aa= *_i32(a,uint32(h))
G=aa
n:p=G
q=0
o:if f==3{goto d
}
r=l0+96
H=4
ab=int32(*_u8(a,uint32(l0)+104))
if ab==H{goto p
}
ac=Fn11526(m,r,b+88,4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{K=r
L=H
goto e
}
q:if uint32(f)<5{goto d
}
if f!=6{goto r
}
s=l0+128
ae=int32(*_u8(a,uint32(l0)+136))
if ae==4{goto s
}
I=6
af=Fn11526(m,s,b+80,I)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{K=s
L=I
goto e
}
aq= *_i64(a,uint32(b)+80)
t=aq
f:ar= *_i64(a,uint32(b)+88)
J=Fn712(m,l1,n,o,b+32,b+8,p,q,ar,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e= *_i32(a,uint32(l0)+112)
ai= *_i32(a,uint32(e)+24)
if ai!=0{goto t
}
Fn13804(m,e+8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(e)+16)=4
*_i64(a,uint32(e)+8)=base.I64_extend_i32_u(J)
b:m.G0=b+96
return
c:an= *_i32(a,uint32(b)+4)
Fn11503(m,i,k,an,l,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
h:Fn11502(m,3,6)
a=m.M
R=m.ExcPending
if R==0{i=1
j=d
k=d
l=0
goto c
}
a:return
g:i=9
j=N
k=O
l=26
goto c
i:if u==7{goto u
}
v=1
w=Fn11520(m,g,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if w!=0{x=w
goto j
}
N=g
O=v
goto g
u:S= *_i32(a,uint32(g))
n=d
o=S
goto k
l:z=2
A= *_i32(a,uint32(b)+4)
if A!=0{goto v
}
B=9
w:if A!=0{goto x
}
C=12
y:i=B
j=y
k=z
l=C
goto c
v:B=z
goto w
x:C=0
goto y
m:if D==7{goto z
}
E=3
F=Fn11520(m,h,E)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if F==0{N=h
O=E
goto g
}
G=F
goto n
z:Y= *_i32(a,uint32(h))
p=d
q=Y
goto o
e:i=9
j=K
k=L
l=0
goto c
d:as= *_i64(a,uint32(b)+88)
al=Fn712(m,l1,n,o,b+32,b+8,p,q,as,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
p:ap= *_i64(a,uint32(r))
*_i64(a,uint32(b)+88)=ap
goto q
r:t=c
goto f
s:P= *_i64(a,uint32(s))
*_i64(a,uint32(b)+80)=P
t=P
goto f
t:Fn11616(m,e,base.I64_extend_i32_u(J))
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
goto b
}
func Fn1073(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,B,C,D,E,n,F,G,e,H,o,p,I,q,J int32
var K,L,N,f,O,i,P,r,s,Q,R,h,S,T,t,U int32
var V,u,W,X,Y,Z,aa,j,ab,v,ac,ad,ae,k,af,l int32
var ag,ah,ai,w,x,aj,y,z,ak,al,am,A,c,an,ao,ap int32
var g,aq,ar,as int32
_=ad
d=m.G0
b=d+ -64
m.G0=b
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=d+ -12
*_i32(a,uint32(b)+36)=d+ -8
*_i32(a,uint32(b)+32)=d+ -4
C=Fn11538(m,B,8527592,d+-32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto c
}
E= *_i32(a,uint32(b)+52)
if E!=1{goto h
}
n= *_i32(a,uint32(b)+56)
F=int32(*_u8(a,uint32(n)))
switch F-114{case 0,5:goto i
default:}
h:Fn11511(m,2,9583378,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b- -64
return
a:return
i:e= *_i32(a,uint32(b)+60)
H=int32(*_u8(a,uint32(e)+8))
switch H-6{case 0:goto j
default:case 3:goto k
}
w=int32(*_u8(a,uint32(e)+8))
if w==10{goto l
}
y=e
z=w
m:switch z&255-2{case 0:goto n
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
default:A=8793884
}
C:c=A
b: *_i32(a,uint32(b))=c
Fn11510(m,1,8757076,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
f:if g!=0{goto D
}
*_i32(a,uint32(l1)+8)=2
goto c
E:ao=Fn1071(m,b,q,n,8,0,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=ao
goto f
k:L= *(*int32)(unsafe.Add(a,_consts[0]))
N= *(*int32)(unsafe.Add(a,_consts[1]))
f=Fn13506(m,e,8783558,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if f==0{goto c
}
i=f+82
P=Fn37997(m,i)
a=m.M
switch P-1{case 0:goto F
case 1:goto G
default:}
H: *_i32(a,uint32(b)+16)=i
Fn10898(m,0,2,9569961,d+-48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto c
j:o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+16)
if p==0{goto I
}
q=o+20
J=Fn37997(m,q)
a=m.M
if J==p{goto E
}
Fn11510(m,1,8582618,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
I:Fn11516(m,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
J:ae= *_i32(a,uint32(b)+56)
k=Fn11434(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(k))=v
l= *_i32(a,uint32(f)+104)
*_i32(a,uint32(k)+4)=l
ag= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ag+1
ah=Fn11205(m,10391488,k,0,ae)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=ah
goto f
e:S= *_i32(a,uint32(b)+56)
T=int32(*_u8(a,uint32(S)))
if T==114{goto K
}
V=Fn37982(m,8431148,base.I32_extend8_s(h),4)
a=m.M
if V!=0{goto g
}
u=0
Fn10898(m,u,2,8970532,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
F:R=int32(*_u8(a,uint32(i)))
h=R
goto e
G:r=int32(*_u8(a,uint32(f)+83))
s=int32(*_u8(a,uint32(f)+82))
if s==98{goto L
}
if r&255==98{h=s
goto e
}
goto H
L:h=r
goto e
g:X=Fn11115(m,f,1,d+-16,8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto d
}
Z= *_i32(a,uint32(b)+56)
aa= *_i32(a,uint32(b)+48)
j=Fn14065(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if j== -1{goto d
}
v=Fn15068(m,j,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if v!=0{goto J
}
ad=Fn14042(m,j)
a=m.M
goto d
K:if h&255==114{goto g
}
t=0
Fn10898(m,t,2,8970480,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
A:A=8787396
goto C
o:c=8879606
goto b
n:c=8905609
goto b
v:base.Wasm_trap_unreachable()
for{}
B:c=8524527
goto b
z:c=9023364
goto b
y:c=9017202
goto b
s:c=8423666
goto b
x:c=8952703
goto b
w:c=8952984
goto b
u:c=8987399
goto b
r:c=8850815
goto b
q:c=8524692
goto b
p:c=8482294
goto b
t:ak= *_i32(a,uint32(y))
al= *_i32(a,uint32(ak)+16)
am= *_i32(a,uint32(al)+4)
c=am+20
goto b
l:x= *_i32(a,uint32(e))
aj=int32(*_u8(a,uint32(x)+16))
y=x+8
z=aj
goto m
D:aq= *_i32(a,uint32(g)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=aq
ar=int32(*_u16(a,uint32(g)+80))
as=ar|16
*_u16(a,uint32(g)+80)=uint16(as)
goto c
}
func Fn1735(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ae,h,y,i,af,o,z,ag,c,A,B,ah,C,ai,p,j int32
var e,q,D,aj,ak,E,al,f,F,G,H,am,I,an,J,ao int32
var K,ap,L,aq,N,ar,O,as,P,at,Q,au,R,av,aw,ax int32
var S,ay,b,T,U,V,r,d,s,az,W,t,X,k,l,Y int32
var aA,aB,Z,u,aa,v,n,aC,g,aD,aE,ab,w,ac,aF,aG int32
var aH int32
var ad,aI,aJ,x,aK int64
_,_=aD,aI
ae=m.G0
h=ae-16
m.G0=h
if l0==0{goto e
}
y= *_i32(a,uint32(l0))
if y==0{goto e
}
i= *_i32(a,uint32(y)+8)
if i==0{goto e
}
af= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=af+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=i+16
g:m.G0=h+16
return
e:o=0
if l2==o{c=o
goto h
}
z= *_i32(a,uint32(l2)+4)
if z==0{c=o
goto h
}
ag=int32(*_u8(a,uint32(z)+24))
c=base.B2i32(ag==2)
h:A= *_i32(a,uint32(l0)+4)
switch A-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
default:case 6:goto p
case 7:goto q
case 8:goto r
case 9,13:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14,16:goto w
case 17:goto x
}
*_i32(a,uint32(h))=A
Fn13876(m,0,9105503,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
goto g
a:if l2==0{g=b
goto c
}
T= *_i32(a,uint32(l2)+4)
if T==0{g=b
goto c
}
U= *_i32(a,uint32(T)+4)
if U!=0{goto y
}
V=10401464
z:r= *_i32(a,uint32(V))
if r==0{g=b
goto c
}
d= *_i32(a,uint32(b)+4)
ad= *_i64(a,uint32(d)+8)
if ad==0{goto A
}
x=ad
B:s= *_i32(a,uint32(r)+16)
az= *_i32(a,uint32(r)+12)
W= *_i32(a,uint32(s+(az|base.I32_wrap_i64(x))<<2))
if W== -1{goto C
}
t=W+s
X= *_i32(a,uint32(t)+24)
if X==d{v=t
goto i
}
k=t
l=X
D:aK= *_i64(a,uint32(k)+16)
if aK!=x{goto f
}
if l==0{goto f
}
Y= *_i32(a,uint32(l)+16)
aA= *_i32(a,uint32(d)+16)
if Y!=aA{goto f
}
aB=Fn37983(m,l+20,d+20,Y)
a=m.M
if aB==0{v=k
goto i
}
f:Z= *_i32(a,uint32(k)+12)
if Z== -1{goto E
}
u=Z+s
aa= *_i32(a,uint32(u)+24)
if aa!=d{k=u
l=aa
goto D
}
v=u
i:n=v
j:if n==0{g=b
goto c
}
aC= *_i32(a,uint32(n))
g=aC
c:aD=Fn11547(m,l1,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
ab= *_i32(a,uint32(l1))
w=ab-16
ac= *_i32(a,uint32(l0)+32)
if ac!=0{goto F
}
G:Fn443(m,w,l0,w)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto g
r:if c&1!=0{goto H
}
S=27972968
I:ay= *_i32(a,uint32(S))
b=ay
goto a
x:aw= *(*int32)(unsafe.Add(a,_consts[2]))
b=aw
goto a
u:if c&1!=0{goto J
}
R=27973888
K:av= *_i32(a,uint32(R))
b=av
goto a
t:if c&1!=0{goto L
}
Q=27972780
M:au= *_i32(a,uint32(Q))
b=au
goto a
n:if c&1!=0{goto N
}
P=27973752
O:at= *_i32(a,uint32(P))
b=at
goto a
w:if c&1!=0{goto P
}
O=27974016
Q:as= *_i32(a,uint32(O))
b=as
goto a
o:if c&1!=0{goto R
}
N=27974144
S:ar= *_i32(a,uint32(N))
b=ar
goto a
p:if c&1!=0{goto T
}
L=27974272
U:aq= *_i32(a,uint32(L))
b=aq
goto a
q:if c&1!=0{goto V
}
K=27973744
W:ap= *_i32(a,uint32(K))
b=ap
goto a
m:if c&1!=0{goto X
}
J=27973620
Y:ao= *_i32(a,uint32(J))
b=ao
goto a
l:if c&1!=0{goto Z
}
I=27973360
aa:an= *_i32(a,uint32(I))
b=an
goto a
k:if c!=0{goto ab
}
H=27973488
ac:am= *_i32(a,uint32(H))
b=am
goto a
s:if c&1!=0{goto ad
}
C=27973760
ae:ai= *_i32(a,uint32(C))
b=ai
goto a
v:if c&1!=0{goto af
}
B=27972968
ag:ah= *_i32(a,uint32(B))
b=ah
goto a
af:B=27973032
goto ag
ad:C=27973824
goto ae
ab:p= *(*int32)(unsafe.Add(a,_consts[3]))
j=0
e= *_i32(a,uint32(l0)+36)
if e==j{f=j
goto d
}
q= *_i32(a,uint32(e)+16)
if p==q{goto ah
}
if q&1!=0{goto ai
}
D=q
aj:if D!=0{f=j
goto d
}
aj= *_i32(a,uint32(e)+8)
ak=Fn15581(m,aj,p)
a=m.M
if ak==0{f=j
goto d
}
E=1
al= *_i32(a,uint32(e)+16)
if al!=0{f=E
goto d
}
*_i32(a,uint32(e)+16)=p
f=E
d:F=f
ak:if F!=0{goto al
}
G=27973552
am:H=G
goto ac
ah:F=1
goto ak
ai:D=0
goto aj
al:G=27973616
goto am
Z:I=27973424
goto aa
X:J=27973680
goto Y
V:K=27973748
goto W
T:L=27974336
goto U
R:N=27974208
goto S
P:O=27974080
goto Q
N:P=27973756
goto O
L:Q=27972840
goto M
J:R=27973952
goto K
b:return
H:S=27973036
goto I
y:V=U
goto z
A:aI=Fn13772(m,d)
a=m.M
aJ= *_i64(a,uint32(d)+8)
x=aJ
goto B
C:n=0
goto j
E:n=0
goto j
F:if l2!=0{goto an
}
ao:Fn445(m,w,ac)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
goto G
an:aF= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(ab-12))=aF
goto ao
}
func Fn2380(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,B,c,C,D,E,F,G,H,b,I,J,K,p,f,L int32
var N,O,P,n,q,r,s,Q,R,S,t,u,v,w,T,o int32
var g,U,x,V,y,j,W,k,X,h,i,Y,z,Z,aa,d int32
var l,ab,ac,ad,A int32
_=J
e=0
B=m.G0
c=B-48
m.G0=c
C= *_i32(a,uint32(l0)+28)
D= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(c)+20)=D
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
E=Fn11538(m,C,8603560,c+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto c
}
G= *_i32(a,uint32(c)+44)
H= *_i32(a,uint32(G))
b= *_i32(a,uint32(H-8))
if b==0{goto e
}
p= *_i32(a,uint32(c)+40)
f= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
L=Fn2415(m,b,9312557,3,p,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
O=Fn2408(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{d=e
goto b
}
n=b+148
f:q=int32(*_u8(a,uint32(n)))
if 9<uint32((q-48)&255){goto d
}
r=int32(*_u8(a,uint32(b)+149))
if 9<uint32((r-48)&255){goto d
}
s=int32(*_u8(a,uint32(b)+150))
if 9<uint32((s-48)&255){goto d
}
Q=int32(*_u8(a,uint32(b)+151))
if Q==32{goto g
}
d:R=Fn2408(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto f
}
d=e
b:l=d
h:if l==0{goto i
}
*_i32(a,uint32(l1))=l
ad= *_i32(a,uint32(l)+4)
if ad&64!=0{goto j
}
A=262
k: *_i32(a,uint32(l1)+8)=A
c:m.G0=c+48
return
a:return
e:I= *(*int32)(unsafe.Add(a,_consts[5]))
J=Fn11970(m,I,9048492,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
g:t=q*100+r*10+s-5328
*_i32(a,uint32(b)+144)=t
base.MemoryCopy(m,n,b+152,int32(4092))
u= *_i32(a,uint32(b)+uint32(_consts[6]))
if u!=0{goto l
}
m:if t!=257{d=e
goto b
}
v=34
w=Fn37989(m,n,v)
a=m.M
T=int32(*_u8(a,uint32(w)))
if T==v{goto n
}
o=0
o:if o==0{goto p
}
y=1
j=o+y
W=Fn37997(m,j)
a=m.M
k=Fn37984(m,j,34,W+y)
a=m.M
if k==0{d=e
goto b
}
X=0
*_u8(a,uint32(k))=uint8(X)
h=k-j
i=Fn11462(m,(h+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
z=i+20
if h!=0{goto q
}
r:Z=34
*_u8(a,uint32(k))=uint8(Z)
aa=0
*_u8(a,uint32(h+z))=uint8(aa)
d=i
goto b
l: *_i32(a,uint32(b)+uint32(_consts[6]))=u-4
goto m
n:o=w
goto o
p:g=Fn11462(m,(f+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
x=g+20
if f!=0{goto s
}
t:V=0
*_u8(a,uint32(x+f))=uint8(V)
l=g
goto h
s:base.MemoryCopy(m,x,p,f)
goto t
q:base.MemoryCopy(m,z,j,h)
goto r
i:ab=int32(*_u8(a,uint32(b)+148))
if ab!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=2
goto c
u: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto v
j:A=6
goto k
}
func Fn2400(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,d,T,U,V,W,X,Y,c,Z,aa,ab,ac,ad,ae,b int32
var af,ag,ah,ai,q,r,s,t,aj,ak,al,u,v,w,p,x int32
var am,an,ao,ap,aq,n,ar,o,as,e,j,f,y,z,A,at int32
var B,C,au,av,aw,ax,h,k,g,D,E,F,ay,G,H,az int32
var aA int32
var l,I,aB,aC,aD,aE,aF,J,K,L,aG,aH,aI,aJ,aK,aL int64
var aM,N,aN,O,P,Q,aO,aP,aQ,aR,aS,aT,aU,R,i int64
_,_=aa,ar
S=m.G0
d=S-32
m.G0=d
T= *_i32(a,uint32(l0)+28)
U= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(d)+4)=U
*_i32(a,uint32(d))=d+28
*_i32(a,uint32(d)+8)=d+24
*_i32(a,uint32(d)+12)=d+20
V=Fn11538(m,T,8696296,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V== -1{goto d
}
X= *_i32(a,uint32(d)+28)
Y= *_i32(a,uint32(X))
c= *_i32(a,uint32(Y-8))
if c==0{goto e
}
ac= *_i32(a,uint32(d)+24)
ad= *_i32(a,uint32(d)+20)
ae=m.G0
b=ae-128
m.G0=b
l= -1
if c==0{i=l
goto a
}
af=Fn2415(m,c,9253313,4,ac,ad)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af==0{i=l
goto a
}
*_i32(a,uint32(c)+144)=0
ah=Fn2408(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{i=l
goto a
}
q=c+148
f:r=int32(*_u8(a,uint32(q)))
if 9<uint32((r-48)&255){goto c
}
s=int32(*_u8(a,uint32(c)+149))
if 9<uint32((s-48)&255){goto c
}
t=int32(*_u8(a,uint32(c)+150))
if 9<uint32((t-48)&255){goto c
}
aj=int32(*_u8(a,uint32(c)+151))
if aj==32{goto g
}
c:ak=Fn2408(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak!=0{goto f
}
i=l
a:m.G0=b+128
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
d:m.G0=d+32
return
b:return
e:Z= *(*int32)(unsafe.Add(a,_consts[5]))
aa=Fn11970(m,Z,9048492,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto d
g:u=r*100+s*10+t-5328
*_i32(a,uint32(c)+144)=u
base.MemoryCopy(m,q,c+152,int32(4092))
v= *_i32(a,uint32(c)+uint32(_consts[6]))
if v!=0{goto h
}
i:if u!=213{i=l
goto a
}
w=c+147
j:p=w+1
x=int32(*_u8(a,uint32(p)))
if x!=0{goto k
}
l: *_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b+20))=b+24
*_i32(a,uint32(b)+12)=b+32
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
am=Fn37960(m,p,9091569,b)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am!=6{i=l
goto a
}
ao= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=ao-1900
*_i32(a,uint32(b)+56)= -1
ap= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=ap-1
aq=m.G0
n=aq-16
m.G0=n
*_i64(a,uint32(n)+8)=0
I=1000000000
ar=Fn37745(m,0,I,n+8)
a=m.M
aB= *_i64(a,uint32(n)+8)
aC=base.I64_div_u_s(aB,I)
m.G0=n+16
*_i64(a,uint32(b)+120)=aC
o=b+72
aD= *_i64(a,uint32(b+120))
as=Fn37813(m,aD,o)
a=m.M
if as<0{goto m
}
*_i32(a,uint32(o)+40)=26783640
*_i64(a,uint32(o)+32)=0
e=o
n:if e==0{i=l
goto a
}
*_i32(a,uint32(e)+32)= -1
aE= *_i64(a,uint32(b)+120)
j=m.G0
f=j+ -64
m.G0=f
aF=Fn37818(m,e)
a=m.M
y=j+ -16
z=j+ -12
A=j+ -8
Fn37816(m,y,z,j+-52,A)
a=m.M
at= *_i32(a,uint32(f)+12)
B= *_i32(a,uint32(f)+52)
C= *_i32(a,uint32(e)+32)
au= *_i32(a,uint32(f)+48)
if C!=au{goto o
}
J=0
p:if 0<=C{goto q
}
K=0
r:L=aF-(K+base.I64_extend_i32_s(B))
Fn37816(m,y,z,j+-52,A)
a=m.M
aG=int64(*_i32(a,uint32(f)+52))
av=Fn37813(m,L+aG,j+-48)
a=m.M
if 0<=av{goto s
}
*(*int32)(unsafe.Add(a,_consts[7]))=61
N= -1
t:m.G0=f- -64
aw= *_i32(a,uint32(e)+32)
*_i32(a,uint32(b)+56)=aw
ax= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ax+base.I32_wrap_i64(aE-N)
h=b+24
k=m.G0
g=k+ -64
m.G0=g
aN=Fn37818(m,h)
a=m.M
D=k+ -16
E=k+ -12
F=k+ -8
Fn37816(m,D,E,k+-52,F)
a=m.M
ay= *_i32(a,uint32(g)+12)
G= *_i32(a,uint32(g)+52)
H= *_i32(a,uint32(h)+32)
az= *_i32(a,uint32(g)+48)
if H!=az{goto u
}
O=0
v:if 0<=H{goto w
}
P=0
x:Q=aN-(P+base.I64_extend_i32_s(G))
Fn37816(m,D,E,k+-52,F)
a=m.M
aO=int64(*_i32(a,uint32(g)+52))
aA=Fn37813(m,Q+aO,k+-48)
a=m.M
if 0<=aA{goto y
}
*(*int32)(unsafe.Add(a,_consts[7]))=61
R= -1
z:m.G0=g- -64
i=R
goto a
h: *_i32(a,uint32(c)+uint32(_consts[6]))=v-4
goto i
k:if uint32((x-58)&255)<246{w=p
goto j
}
goto l
m: *(*int32)(unsafe.Add(a,_consts[7]))=61
e=0
goto n
o:J=base.I64_extend_i32_s(at-B)
goto p
q:K=J
goto r
s:aH= *_i64(a,uint32(f)+56)
*_i64(a,uint32(e)+40)=aH
aI= *_i64(a,uint32(f)+48)
*_i64(a,uint32(e)+32)=aI
aJ= *_i64(a,uint32(f)+40)
*_i64(a,uint32(e)+24)=aJ
aK= *_i64(a,uint32(f)+32)
*_i64(a,uint32(e)+16)=aK
aL= *_i64(a,uint32(f)+24)
*_i64(a,uint32(e)+8)=aL
aM= *_i64(a,uint32(f)+16)
*_i64(a,uint32(e))=aM
N=L
goto t
u:O=base.I64_extend_i32_s(ay-G)
goto v
w:P=O
goto x
y:aP= *_i64(a,uint32(g)+56)
*_i64(a,uint32(h)+40)=aP
aQ= *_i64(a,uint32(g)+48)
*_i64(a,uint32(h)+32)=aQ
aR= *_i64(a,uint32(g)+40)
*_i64(a,uint32(h)+24)=aR
aS= *_i64(a,uint32(g)+32)
*_i64(a,uint32(h)+16)=aS
aT= *_i64(a,uint32(g)+24)
*_i64(a,uint32(h)+8)=aT
aU= *_i64(a,uint32(g)+16)
*_i64(a,uint32(h))=aU
R=Q
goto z
}
func Fn2964(m*base.Module,l0 int32,l1 int32){a:=m.M
var cQ,q,i,j,b,V,r,W,s,X,t,Y,u,Z,v,aa int32
var w,ab,x,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,y,az,aA,aB,k,l int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,z,A int32
var aQ,c,d,aR,aS,aT,aU,aV,e,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,B,bh int32
var bi,C,bj,bk,D,bl,bm,E,bn,bo,F,bp,bq,br,G,H int32
var bs,I,bt,bu,bv,bw,cR,cS,cT,cU,cV,cW,cX,cY,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,J,bT,bU,bV,n,o,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,b7,b8,b9,K,L,ca,f,g,cb,cc,cd int32
var ce,cf,h,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,N,cB,cC,O,cD,cE,P,cF int32
var cG,Q,cH,cI,R,cJ,cK,cL,S,T,cM,U,cN,cO,cP,cZ int32
var c0,c1,p,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,dC int32
var dD int64
cQ=int32(*_u8(a,uint32(l1)+72))
if cQ!=0{q= *_i32(a,uint32(l1)+73)
i=16
j= -16711936
b=8
V=int32(uint32((q^base.I32_rotr(q,i))&j)>>(uint(b)%32))^base.I32_rotr(q,b)
*_i32(a,uint32(l1)+32)=V
r= *_i32(a,uint32(l1)+77)
W=int32(uint32((r^base.I32_rotr(r,i))&j)>>(uint(b)%32))^base.I32_rotr(r,b)
*_i32(a,uint32(l1)+36)=W
s= *_i32(a,uint32(l1)+81)
X=int32(uint32((s^base.I32_rotr(s,i))&j)>>(uint(b)%32))^base.I32_rotr(s,b)
*_i32(a,uint32(l1)+40)=X
t= *_i32(a,uint32(l1)+85)
Y=int32(uint32((t^base.I32_rotr(t,i))&j)>>(uint(b)%32))^base.I32_rotr(t,b)
*_i32(a,uint32(l1)+44)=Y
u= *_i32(a,uint32(l1)+89)
Z=int32(uint32((u^base.I32_rotr(u,i))&j)>>(uint(b)%32))^base.I32_rotr(u,b)
*_i32(a,uint32(l1)+48)=Z
v= *_i32(a,uint32(l1)+93)
aa=int32(uint32((v^base.I32_rotr(v,i))&j)>>(uint(b)%32))^base.I32_rotr(v,b)
*_i32(a,uint32(l1)+52)=aa
w= *_i32(a,uint32(l1)+97)
ab=int32(uint32((w^base.I32_rotr(w,i))&j)>>(uint(b)%32))^base.I32_rotr(w,b)
*_i32(a,uint32(l1)+56)=ab
x= *_i32(a,uint32(l1)+101)
ac=int32(uint32((x^base.I32_rotr(x,i))&j)>>(uint(b)%32))^base.I32_rotr(x,b)
*_i32(a,uint32(l1)+60)=ac
ad= *_i32(a,uint32(l1)+28)
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+20)
ag= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(l1)+12)
ai= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(l1)+4)
ak= *_i32(a,uint32(l1))
al=ab
am=aa
an=Z
ao=Y
ap=X
aq=W
ar=V
as=ad
at=ae
au=af
av=ag
aw=ah
ax=ai
ay=ac
y=0
az=ak
aA=aj
for{aB=y<<11
k=aB+21280016
l=aB+21278992
aC=al
aD=am
aE=an
aF=ao
aG=ap
aH=aq
aI=ar
aJ=as
aK=at
aL=au
aM=av
aN=aw
aO=ax
aP=ay
z=az
A= -16
aQ=aA
for{c=255
d=2
aR= *_i32(a,uint32(l+z&c<<(uint(d)%32)))
aS=aR^aQ
aT= *_i32(a,uint32(l+aS&c<<(uint(d)%32)))
aU=aT^aO
aV= *_i32(a,uint32(k+aU&c<<(uint(d)%32)))
e= *_i32(a,uint32(A)+uint32(_consts[8]))
aW=base.I32_rotr(aV^aS,e)
aX=aV^aN
aY= *_i32(a,uint32(k+aX&c<<(uint(d)%32)))
aZ=base.I32_rotr(aY^aU,e)
a0=aY^aM
a1= *_i32(a,uint32(l+a0&c<<(uint(d)%32)))
a2=base.I32_rotr(a1^aX,e)
a3=a1^aL
a4= *_i32(a,uint32(l+a3&c<<(uint(d)%32)))
a5=base.I32_rotr(a4^a0,e)
a6=a4^aK
a7= *_i32(a,uint32(k+a6&c<<(uint(d)%32)))
a8=base.I32_rotr(a7^a3,e)
a9=a7^aJ
ba= *_i32(a,uint32(k+a9&c<<(uint(d)%32)))
bb=base.I32_rotr(ba^a6,e)
bc=ba^aI
bd= *_i32(a,uint32(l+bc&c<<(uint(d)%32)))
be=base.I32_rotr(bd^a9,e)
bf=bd^aH
bg= *_i32(a,uint32(l+bf&c<<(uint(d)%32)))
B=base.I32_rotr(bg^bc,e)
bh=bg^aG
bi= *_i32(a,uint32(k+bh&c<<(uint(d)%32)))
C=base.I32_rotr(bi^bf,e)
bj=bi^aF
bk= *_i32(a,uint32(k+bj&c<<(uint(d)%32)))
D=base.I32_rotr(bk^bh,e)
bl=bk^aE
bm= *_i32(a,uint32(l+bl&c<<(uint(d)%32)))
E=base.I32_rotr(bm^bj,e)
bn=bm^aD
bo= *_i32(a,uint32(l+bn&c<<(uint(d)%32)))
F=base.I32_rotr(bo^bl,e)
bp=bo^aC
bq= *_i32(a,uint32(k+bp&c<<(uint(d)%32)))
br=aR^aP^bq
G=base.I32_rotr(br,e)
H=base.I32_rotr(bn^bq,e)
bs= *_i32(a,uint32(k+br&c<<(uint(d)%32)))
I=base.I32_rotr(bs^bp,e)
bt=base.I32_rotr(z^aT^bs,e)
bu=A+4
if bu!=0{aC=I
aD=H
aE=F
aF=E
aG=D
aH=C
aI=B
aJ=be
aK=bb
aL=a8
aM=a5
aN=a2
aO=aZ
aP=G
z=bt
A=bu
aQ=aW
continue
}
break
break
}
bv=y+1
if bv!=8{al=I
am=H
an=F
ao=E
ap=D
aq=C
ar=B
as=be
at=bb
au=a8
av=a5
aw=a2
ax=aZ
ay=G
y=bv
az=bt
aA=aW
continue
}
break
break
}
*_i32(a,uint32(l1)+28)=B^ad
*_i32(a,uint32(l1)+24)=C^ae
*_i32(a,uint32(l1)+20)=D^af
*_i32(a,uint32(l1)+16)=E^ag
*_i32(a,uint32(l1)+12)=F^ah
*_i32(a,uint32(l1)+8)=H^ai
*_i32(a,uint32(l1)+4)=I^aj
*_i32(a,uint32(l1))=G^ak
bw=32
base.MemoryFill(m,l1+bw,int32(0),bw)
}else{}
dD= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l1)+56)=dD
cR= *_i32(a,uint32(l1)+60)
cS= *_i32(a,uint32(l1)+56)
cT= *_i32(a,uint32(l1)+52)
cU= *_i32(a,uint32(l1)+48)
cV= *_i32(a,uint32(l1)+44)
cW= *_i32(a,uint32(l1)+40)
cX= *_i32(a,uint32(l1)+36)
cY= *_i32(a,uint32(l1)+32)
bx= *_i32(a,uint32(l1)+28)
by= *_i32(a,uint32(l1)+24)
bz= *_i32(a,uint32(l1)+20)
bA= *_i32(a,uint32(l1)+16)
bB= *_i32(a,uint32(l1)+12)
bC= *_i32(a,uint32(l1)+8)
bD= *_i32(a,uint32(l1)+4)
bE= *_i32(a,uint32(l1))
bF=cS
bG=cT
bH=cU
bI=cV
bJ=cW
bK=cX
bL=cY
bM=bx
bN=by
bO=bz
bP=bA
bQ=bB
bR=bC
bS=cR
J=0
bT=bE
bU=bD
for{bV=J<<11
n=bV+21280016
o=bV+21278992
bW=bF
bX=bG
bY=bH
bZ=bI
b0=bJ
b1=bK
b2=bL
b3=bM
b4=bN
b5=bO
b6=bP
b7=bQ
b8=bR
b9=bS
K=bT
L= -16
ca=bU
for{f=255
g=2
cb= *_i32(a,uint32(o+K&f<<(uint(g)%32)))
cc=cb^ca
cd= *_i32(a,uint32(o+cc&f<<(uint(g)%32)))
ce=cd^b8
cf= *_i32(a,uint32(n+ce&f<<(uint(g)%32)))
h= *_i32(a,uint32(L)+uint32(_consts[8]))
cg=base.I32_rotr(cf^cc,h)
ch=cf^b7
ci= *_i32(a,uint32(n+ch&f<<(uint(g)%32)))
cj=base.I32_rotr(ci^ce,h)
ck=ci^b6
cl= *_i32(a,uint32(o+ck&f<<(uint(g)%32)))
cm=base.I32_rotr(cl^ch,h)
cn=cl^b5
co= *_i32(a,uint32(o+cn&f<<(uint(g)%32)))
cp=base.I32_rotr(co^ck,h)
cq=co^b4
cr= *_i32(a,uint32(n+cq&f<<(uint(g)%32)))
cs=base.I32_rotr(cr^cn,h)
ct=cr^b3
cu= *_i32(a,uint32(n+ct&f<<(uint(g)%32)))
cv=base.I32_rotr(cu^cq,h)
cw=cu^b2
cx= *_i32(a,uint32(o+cw&f<<(uint(g)%32)))
cy=base.I32_rotr(cx^ct,h)
cz=cx^b1
cA= *_i32(a,uint32(o+cz&f<<(uint(g)%32)))
N=base.I32_rotr(cA^cw,h)
cB=cA^b0
cC= *_i32(a,uint32(n+cB&f<<(uint(g)%32)))
O=base.I32_rotr(cC^cz,h)
cD=cC^bZ
cE= *_i32(a,uint32(n+cD&f<<(uint(g)%32)))
P=base.I32_rotr(cE^cB,h)
cF=cE^bY
cG= *_i32(a,uint32(o+cF&f<<(uint(g)%32)))
Q=base.I32_rotr(cG^cD,h)
cH=cG^bX
cI= *_i32(a,uint32(o+cH&f<<(uint(g)%32)))
R=base.I32_rotr(cI^cF,h)
cJ=cI^bW
cK= *_i32(a,uint32(n+cJ&f<<(uint(g)%32)))
cL=cb^b9^cK
S=base.I32_rotr(cL,h)
T=base.I32_rotr(cH^cK,h)
cM= *_i32(a,uint32(n+cL&f<<(uint(g)%32)))
U=base.I32_rotr(cM^cJ,h)
cN=base.I32_rotr(K^cd^cM,h)
cO=L+4
if cO!=0{bW=U
bX=T
bY=R
bZ=Q
b0=P
b1=O
b2=N
b3=cy
b4=cv
b5=cs
b6=cp
b7=cm
b8=cj
b9=S
K=cN
L=cO
ca=cg
continue
}
break
break
}
cP=J+1
if cP!=8{bF=U
bG=T
bH=R
bI=Q
bJ=P
bK=O
bL=N
bM=cy
bN=cv
bO=cs
bP=cp
bQ=cm
bR=cj
bS=S
J=cP
bT=cN
bU=cg
continue
}
break
break
}
*_i32(a,uint32(l1)+28)=N^bx
*_i32(a,uint32(l1)+24)=O^by
*_i32(a,uint32(l1)+20)=P^bz
*_i32(a,uint32(l1)+16)=Q^bA
*_i32(a,uint32(l1)+12)=R^bB
*_i32(a,uint32(l1)+8)=T^bC
*_i32(a,uint32(l1)+4)=U^bD
*_i32(a,uint32(l1))=S^bE
cZ=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0))=uint8(cZ)
c0=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(c0)
c1= *_i32(a,uint32(l1))
p=8
c2=int32(uint32(c1)>>(uint(p)%32))
*_u8(a,uint32(l0)+2)=uint8(c2)
c3= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(c3)
c4=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+4)=uint8(c4)
c5=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+5)=uint8(c5)
c6= *_i32(a,uint32(l1)+4)
c7=int32(uint32(c6)>>(uint(p)%32))
*_u8(a,uint32(l0)+6)=uint8(c7)
c8= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+7)=uint8(c8)
c9=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+8)=uint8(c9)
da=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+9)=uint8(da)
db= *_i32(a,uint32(l1)+8)
dc=int32(uint32(db)>>(uint(p)%32))
*_u8(a,uint32(l0)+10)=uint8(dc)
dd= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+11)=uint8(dd)
de=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+12)=uint8(de)
df=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+13)=uint8(df)
dg= *_i32(a,uint32(l1)+12)
dh=int32(uint32(dg)>>(uint(p)%32))
*_u8(a,uint32(l0)+14)=uint8(dh)
di= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+15)=uint8(di)
dj=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+16)=uint8(dj)
dk=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+17)=uint8(dk)
dl= *_i32(a,uint32(l1)+16)
dm=int32(uint32(dl)>>(uint(p)%32))
*_u8(a,uint32(l0)+18)=uint8(dm)
dn= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+19)=uint8(dn)
do=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+20)=uint8(do)
dp=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+21)=uint8(dp)
dq= *_i32(a,uint32(l1)+20)
dr=int32(uint32(dq)>>(uint(p)%32))
*_u8(a,uint32(l0)+22)=uint8(dr)
ds= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+23)=uint8(ds)
dt=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+24)=uint8(dt)
du=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+25)=uint8(du)
dv= *_i32(a,uint32(l1)+24)
dw=int32(uint32(dv)>>(uint(p)%32))
*_u8(a,uint32(l0)+26)=uint8(dw)
dx= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+27)=uint8(dx)
dy=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+28)=uint8(dy)
dz=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+29)=uint8(dz)
dA= *_i32(a,uint32(l1)+28)
dB=int32(uint32(dA)>>(uint(p)%32))
*_u8(a,uint32(l0)+30)=uint8(dB)
dC= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+31)=uint8(dC)
base.MemoryFill(m,l1,int32(0),int32(108))
return
}
func Fn3041(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,H,t,u,I int64
var J,b,K,L,N,O,v,k,P,l,Q,n,R,o,p,S int32
var w,T,x,y,z,U,A,V,W,X,d,q,Y,c,e,Z int32
var aa,ab,h,ac,ad,f,ae,B,C,D,E,af,ag,r,i,ah int32
var F,j,ai,aj,G,ak,g int32
s=0
J=m.G0
b=J-96
m.G0=b
*_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b)+64)=s
K=1
*_u8(a,uint32(b)+63)=uint8(K)
*_i64(a,uint32(b)+48)=s
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b+92
*_i32(a,uint32(b+36))=b+88
*_i32(a,uint32(b)+16)=b+84
*_i32(a,uint32(b)+20)=b+72
*_i32(a,uint32(b)+24)=b- -64
*_i32(a,uint32(b)+28)=b+63
N=Fn11538(m,L,9600394,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!= -1{goto i
}
j:m.G0=b+96
return
a:return
i:v= *_i32(a,uint32(b)+92)
if v==0{goto k
}
S= *_i32(a,uint32(b)+88)
if uint32(S)<64{x=v
goto c
}
*_i32(a,uint32(b))=64
w=2
Fn10898(m,0,w,8553942,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g=w
b: *_i32(a,uint32(l1)+8)=g
goto j
c:y= *_i32(a,uint32(b)+84)
z= *_i32(a,uint32(y)+16)
U=int32(*_u8(a,uint32(b)+63))
if U==0{goto l
}
t=base.I64_extend_i32_u(z)
*_i64(a,uint32(b)+64)=t
u=t
m:I= *_i64(a,uint32(b)+72)
A=Fn3042(m,b+48,y+20,z,I,u,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+92)
Fn3040(m,A,21322912,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d= *_i32(a,uint32(b)+48)
if A!=0{goto d
}
if d==0{goto d
}
q=0
Y= *_i32(a,uint32(d)+16)
*_u8(a,uint32(d+Y)+20)=uint8(q)
c= *_i32(a,uint32(b)+48)
if c==q{i=q
goto e
}
e= *_i32(a,uint32(c)+16)
Z= *_i32(a,uint32(b)+52)
if uint32(Z)<=uint32(e){goto n
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto f
}
ab= *_i32(a,uint32(c))
if ab!=1{goto f
}
h=Fn11467(m,c,1,e,24)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=e
ad= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=ad& -513
r=h
g: *_i32(a,uint32(b)+52)=e
i=r
e: *_i32(a,uint32(l1))=i
ah=int32(*_u8(a,uint32(i)+4))
if ah&64!=0{goto o
}
F=262
p:g=F
goto b
k:k= *(*int32)(unsafe.Add(a,_consts[9]))
if k!=0{goto q
}
r:l= *(*int32)(unsafe.Add(a,_consts[10]))
if l!=0{goto s
}
t:n= *(*int32)(unsafe.Add(a,_consts[11]))
if n!=0{goto u
}
v:o=9370927
h:p=o
w: *_i32(a,uint32(b)+92)=p
x=p
goto c
q:P=int32(*_u8(a,uint32(k)))
if P!=0{p=k
goto w
}
goto r
s:Q=int32(*_u8(a,uint32(l)))
if Q!=0{o=l
goto h
}
goto t
u:R=int32(*_u8(a,uint32(n)))
if R!=0{o=n
goto h
}
goto v
l:H= *_i64(a,uint32(b)+64)
u=H
goto m
d:j=2
if d==0{g=j
goto b
}
ai=int32(*_u8(a,uint32(d)+4))
if ai&64!=0{g=j
goto b
}
aj= *_i32(a,uint32(d))
G=aj-1
*_i32(a,uint32(d))=G
if G!=0{g=j
goto b
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=j
goto b
n:i=c
goto e
f:f=Fn11462(m,(e+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
B= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(B){goto x
}
C=B
y:D=C+1
if D!=0{goto z
}
A:af=int32(*_u8(a,uint32(c)+4))
if af&64!=0{r=f
goto g
}
ag= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ag-1
r=f
goto g
x:C=e
goto y
z:E=20
base.MemoryCopy(m,f+E,c+E,D)
goto A
o:F=6
goto p
}
func Fn3066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,b,g,L,p,N,O,P,h,q,r,Q,R,S,T,d int32
var s,U,t,V,u,v,W,X,Y,Z,aa,ab,i,j,w,k int32
var x,e,ac,ad,y,ae,z,af,A,ag,l,B,c,C,ah,ai int32
var D,aj,ak,E,al,n,F,o,G,am,H,an,I,ao,ap,aq int32
var J,f int64
K=m.G0
b=K-80
m.G0=b
g=Fn11437(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if g==0{goto d
}
p=Fn11435(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p==0{goto i
}
J=17179869184
*_i64(a,uint32(b)+40)=J
*_i32(a,uint32(b)+36)=g
*_i64(a,uint32(b)+28)=J
f=0
*_i64(a,uint32(b)+48)=f
*_i32(a,uint32(b)+24)=p
*_i64(a,uint32(b)+53)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+72)=f
d: *_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+16)=l0+l1
if uint32(l1)<=4{goto j
}
*_i32(a,uint32(b)+20)=l0+4
h= *_i32(a,uint32(l0))
q=8
r=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(h,q)
if 2<=uint32(r-1){goto k
}
R=Fn3075(m,b+12,l2,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{i=1
goto e
}
T=int32(*_u8(a,uint32(l2)+9))
if T==0{goto b
}
d= *_i32(a,uint32(l2))
s= *_i32(a,uint32(d)+4)
if s==26{goto l
}
u=d
v=s
m:if v&-1008!=0{goto b
}
Fn13207(m,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:X= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(b)+16)
if uint32(X)<uint32(Y){goto n
}
aa=Fn3076(m,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{i=0
goto e
}
c:i=1
e:j= *_i32(a,uint32(b)+24)
if j!=0{goto o
}
p:A= *_i32(a,uint32(b)+36)
if A!=0{goto q
}
r:l= *_i32(a,uint32(b)+48)
if l!=0{goto s
}
t:n= *_i32(a,uint32(b)+64)
if n!=0{goto u
}
v:I= *_i32(a,uint32(b)+76)
if I!=0{goto w
}
f:m.G0=b+80
return i
a:return 0
i:Fn11415(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
j: *_i32(a,uint32(b))=l1
Fn13870(m,2,9519213,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
k:Fn3074(m,b+12,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
l:U=int32(*_u8(a,uint32(d)+17))
if U&2==0{goto b
}
t= *_i32(a,uint32(d)+8)
V= *_i32(a,uint32(t)+4)
u=t
v=V
goto m
n:Fn13870(m,2,9038326,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
o:w= *_i32(a,uint32(b)+28)
if w!=0{goto x
}
y:Fn11415(m,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto p
x:k=j
x=w
z:e= *_i32(a,uint32(k))
ac=int32(*_u8(a,uint32(e)+4))
if ac&64!=0{goto g
}
ad= *_i32(a,uint32(e))
y=ad-1
*_i32(a,uint32(e))=y
if y!=0{goto g
}
Fn11415(m,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g:z=x-1
if z!=0{k=k+4
x=z
goto z
}
goto y
q:Fn11415(m,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto r
s:B= *_i32(a,uint32(b)+56)
if B!=0{goto A
}
B:Fn11415(m,l)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto t
A:c=l
C=B
C:ah=int32(*_u8(a,uint32(c+24)))
if ah!=1{goto h
}
ai=int32(*_u8(a,uint32(b)+60))
if ai&1!=0{goto h
}
D= *_i32(a,uint32(c+16))
aj= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=aj|256
Fn13803(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h:E=C-1
if E!=0{c=c+32
C=E
goto C
}
goto B
u:F= *_i32(a,uint32(b)+68)
if F!=0{goto D
}
E:Fn11415(m,n)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto v
D:o=n
G=F
F:Fn13803(m,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
H=G-1
if H!=0{o=o+16
G=H
goto F
}
goto E
w:Fn13313(m,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+76)
Fn11459(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto f
goto f
}
func Fn3642(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,b,J,c,K,d,L,e,N,f,O,g,P,h,Q,i int32
var R,j,S,k,T,l,U,n,V,o,W,p,X,q,Y,r int32
var Z,s,aa,t,ab,u,ac,v,ad,w,ae,x,af,y,ag,z int32
var ah,A,ai,B,aj,C,ak,D,al,E,am,F,an,G,ao,H int32
var ap,aq int32
switch l0-3{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
default:case 16:goto j
case 17:goto k
case 20:goto l
case 21:goto m
case 22:goto n
case 25:goto o
case 26:goto p
case 27:goto q
case 28:goto r
}
a:return
b:ap= *_i32(a,uint32(l1))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto s
}
goto a
r:an=int32(*_u8(a,uint32(l1)+9))
if an==0{goto a
}
G= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(G))
H=ao-1
*_i32(a,uint32(G))=H
if H!=0{goto a
}
goto b
q:al=int32(*_u8(a,uint32(l1)+9))
if al==0{goto a
}
E= *_i32(a,uint32(l1))
am= *_i32(a,uint32(E))
F=am-1
*_i32(a,uint32(E))=F
if F==0{goto b
}
goto a
p:aj=int32(*_u8(a,uint32(l1)+9))
if aj==0{goto a
}
C= *_i32(a,uint32(l1))
ak= *_i32(a,uint32(C))
D=ak-1
*_i32(a,uint32(C))=D
if D==0{goto b
}
goto a
o:ah=int32(*_u8(a,uint32(l1)+9))
if ah==0{goto a
}
A= *_i32(a,uint32(l1))
ai= *_i32(a,uint32(A))
B=ai-1
*_i32(a,uint32(A))=B
if B==0{goto b
}
goto a
n:af=int32(*_u8(a,uint32(l1)+9))
if af==0{goto a
}
y= *_i32(a,uint32(l1))
ag= *_i32(a,uint32(y))
z=ag-1
*_i32(a,uint32(y))=z
if z==0{goto b
}
goto a
m:ad=int32(*_u8(a,uint32(l1)+9))
if ad==0{goto a
}
w= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(w))
x=ae-1
*_i32(a,uint32(w))=x
if x==0{goto b
}
goto a
l:ab=int32(*_u8(a,uint32(l1)+9))
if ab==0{goto a
}
u= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(u))
v=ac-1
*_i32(a,uint32(u))=v
if v==0{goto b
}
goto a
k:Z=int32(*_u8(a,uint32(l1)+9))
if Z==0{goto a
}
s= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(s))
t=aa-1
*_i32(a,uint32(s))=t
if t==0{goto b
}
goto a
j:X=int32(*_u8(a,uint32(l1)+9))
if X==0{goto a
}
q= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(q))
r=Y-1
*_i32(a,uint32(q))=r
if r==0{goto b
}
goto a
i:V=int32(*_u8(a,uint32(l1)+9))
if V==0{goto a
}
o= *_i32(a,uint32(l1))
W= *_i32(a,uint32(o))
p=W-1
*_i32(a,uint32(o))=p
if p==0{goto b
}
goto a
h:T=int32(*_u8(a,uint32(l1)+9))
if T==0{goto a
}
l= *_i32(a,uint32(l1))
U= *_i32(a,uint32(l))
n=U-1
*_i32(a,uint32(l))=n
if n==0{goto b
}
goto a
g:R=int32(*_u8(a,uint32(l1)+9))
if R==0{goto a
}
j= *_i32(a,uint32(l1))
S= *_i32(a,uint32(j))
k=S-1
*_i32(a,uint32(j))=k
if k==0{goto b
}
goto a
f:P=int32(*_u8(a,uint32(l1)+9))
if P==0{goto a
}
h= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(h))
i=Q-1
*_i32(a,uint32(h))=i
if i==0{goto b
}
goto a
e:N=int32(*_u8(a,uint32(l1)+9))
if N==0{goto a
}
f= *_i32(a,uint32(l1))
O= *_i32(a,uint32(f))
g=O-1
*_i32(a,uint32(f))=g
if g==0{goto b
}
goto a
d:K=int32(*_u8(a,uint32(l1)+9))
if K==0{goto a
}
d= *_i32(a,uint32(l1))
L= *_i32(a,uint32(d))
e=L-1
*_i32(a,uint32(d))=e
if e==0{goto b
}
goto a
c:I=int32(*_u8(a,uint32(l1)+9))
if I==0{goto a
}
b= *_i32(a,uint32(l1))
J= *_i32(a,uint32(b))
c=J-1
*_i32(a,uint32(b))=c
if c==0{goto b
}
goto a
s:return
}
func Fn3658(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,T,b,f,z,U,r,V,W,A,B,X,s,C,t,D int32
var Y,u,E,F,G,Z,H,c,d,v,aa,I,ab,ac,w,ad int32
var J,ae,af,g,h,K,L,ag,ah,ai,aj,ak,al,am,N,O int32
var i,j,k,l,an int32
var n,ao,P,ap,o,p,Q,R,q,x,y,S int64
_,_=ai,al
e=0
n=0
T=m.G0
b=T-32
m.G0=b
*_i64(a,uint32(b)+24)=512
*_i64(a,uint32(b)+16)=n
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto h
}
r=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==6{goto i
}
A=1
B=Fn11520(m,r,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if B!=0{s=B
goto e
}
i=9
j=r
k=4
l=A
c:Fn11503(m,i,l,0,k,j)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=b+32
return
h:z=1
Fn11502(m,z,4)
a=m.M
U=m.ExcPending
if U==0{i=z
j=e
k=e
l=e
goto c
}
a:return
e:C=1
t= *_i32(a,uint32(s)+16)
if f==C{p=n
g=C
h=e
goto d
}
D=3
Y=int32(*_u8(a,uint32(l0)+72))
u=(Y-1)&255
if uint32(D)<=uint32(u){goto j
}
c=base.B2i32(u==2)
d=base.B2i32(u==0)
k:if uint32(f)<3{goto l
}
v=l0+80
aa=int32(*_u8(a,uint32(l0)+88))
if aa==4{goto m
}
I=3
ab=Fn11526(m,v,b+24,I)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{N=v
O=I
goto f
}
n:if f!=4{goto o
}
w=l0+96
ad=int32(*_u8(a,uint32(l0)+104))
if ad==4{goto p
}
J=4
ae=Fn11526(m,w,b+16,J)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{N=w
O=J
goto f
}
ap= *_i64(a,uint32(b)+16)
o=ap
q:if o&4194304!=0{goto r
}
p=o
g=d
h=c
d:Q=0
*(*int64)(unsafe.Add(a,_consts[12]))=Q
*(*int32)(unsafe.Add(a,_consts[13]))=0
*(*int64)(unsafe.Add(a,_consts[14]))=Q
if t!=0{q=p
K=g
L=h
goto g
}
R=0
*(*int64)(unsafe.Add(a,_consts[15]))=R
*(*int32)(unsafe.Add(a,_consts[13]))=4
*(*int64)(unsafe.Add(a,_consts[16]))=R
*(*int32)(unsafe.Add(a,_consts[17]))=0
s: *_i32(a,uint32(l1)+8)=1
goto b
i:W= *_i32(a,uint32(r))
s=W
goto e
f:i=9
j=N
k=0
l=O
goto c
t:ak= *(*int32)(unsafe.Add(a,_consts[18]))
al=Fn11970(m,ak,8644753,4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto s
g:x= *_i64(a,uint32(b)+24)
if x<=0{goto u
}
if 2147483648<=uint64(x){goto v
}
if K==0{goto w
}
S=q
x:ai=Fn3655(m,l1,s+20,t,S,x)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
r:if t==0{goto t
}
q=o
K=d
L=c
goto g
j:E=2
F=l0- -64
G=Fn11523(m,F,E)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if G!=2{H=0
c=base.B2i32(G!=H)
d=H
goto k
}
i=9
j=F
k=D
l=E
goto c
l:p=n
g=d
h=c
goto d
m:ao= *_i64(a,uint32(v))
*_i64(a,uint32(b)+24)=ao
goto n
o:p=n
g=d
h=c
goto d
p:P= *_i64(a,uint32(w))
*_i64(a,uint32(b)+16)=P
o=P
goto q
u:Fn11511(m,3,9435437,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
v: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9099411,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
w:if L!=0{goto y
}
y=q& -2
z: *_i64(a,uint32(b)+16)=y
S=y
goto x
y:y=q|1
goto z
}
func Fn3685(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,V,W,X,Y,Z,aa,ab,d,v,ac,ad,ae,w,x int32
var y,af,z,ag,ah,ai,aj,ak,A,al,f,am,an,B,ao,e int32
var g,ap,j,C,D,aq,h,ar,as,at,k,E,au,av,aw,l int32
var F,G,n,ax,o,H,p,I,J,K,q,i,ay,az,L,aA int32
var aB,aC,aD,aE,aF,N,aG,O,aH,aI,r,aJ,aK,aL,aM,aN int32
var aO,aP,P,aQ,aR,aS,aT int32
var s,Q,t,u,R,S,T,U int64
_,_=aB,aO
c=m.G0
b=c+ -64
m.G0=b
V= *_i32(a,uint32(l0)+28)
W= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+4)=W
X= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+12)=X
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+8)=c+ -8
Y=Fn11538(m,V,9241041,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa= *_i32(a,uint32(b)+60)
ab= *_i32(a,uint32(aa))
d= *_i32(a,uint32(ab-24))
if d==0{goto d
}
ad= *_i32(a,uint32(b)+56)
ae= *_i32(a,uint32(ad))
w=ae-8
x= *_i32(a,uint32(w))
if x==0{goto e
}
z=Fn35958(m,d,x)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn13254(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ah
Fn11550(m,l1,8478461,5,base.I64_extend_i32_s(z))
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if z==0{goto b
}
ak= *_i32(a,uint32(w))
A=Fn35956(m,d,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if A!=0{goto f
}
aS= *_i32(a,uint32(l1))
Fn13315(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
a:return
d:v=0
Fn13876(m,v,9048938,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:y=0
Fn13876(m,y,9048812,y)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
f:f=A
s=0
g:am=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=am
Q=0
B=Fn35959(m,d,f,c+-12)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if B!=0{goto h
}
T=Q
i:O= *_i32(a,uint32(b)+52)
if O!=0{goto j
}
k:Fn11550(m,c+-32,8478461,5,T)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
r=Fn35947(m,d,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if r!=0{goto l
}
Fn11551(m,c+-32,8765757,2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c:Fn35945(m,r)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l1))
aO=Fn13303(m,aN,s,c+-32)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
U=s+1
P=Fn35957(m,d,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if P!=0{f=P
s=U
goto g
}
Fn11550(m,l1,8478461,5,U)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
h:e=B
t=Q
m:g=Fn35961(m,d,f,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if g==0{goto n
}
j=g
C= -1
o:D=C+1
aq= *_i32(a,uint32(j))
if aq!=0{j=j+4
C=D
goto o
}
h=D
p:ar=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=ar
Fn11550(m,c+-48,8478461,5,base.I64_extend_i32_s(h))
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if 0<h{goto q
}
r:if g!=0{goto s
}
t:q=Fn37997(m,e)
a=m.M
if q!=0{goto u
}
v:aA= *_i32(a,uint32(b)+32)
aB=Fn13293(m,aA,e,q,c+-48)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11563(m,c+-32,t,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn35945(m,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
S=t+1
aF= *_i32(a,uint32(b)+52)
N=Fn35960(m,d,f,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if N!=0{e=N
t=S
goto m
}
T=S
goto i
n:h=0
goto p
q:k=g
u=0
w:E= *_i32(a,uint32(k))
au= *_i32(a,uint32(E)+4)
av= *_i32(a,uint32(E))
Fn11564(m,c+-48,u,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
R=u+1
if base.I64_extend_i32_u(h)!=R{k=k+4
u=R
goto w
}
goto r
s:l=g-8
F=0
x:G=l+4
n=F+1
ax= *_i32(a,uint32(l+8))
if ax!=0{l=G
F=n
goto x
}
if n!=1{goto y
}
z:Fn38023(m,g)
a=m.M
goto t
y:o=G
H=n
A:p= *_i32(a,uint32(o))
if p!=0{goto B
}
C:J=1
K=H-J
if J<K{o=o-4
H=K
goto A
}
goto z
B:I= *_i32(a,uint32(p)+4)
if I!=0{goto D
}
E:Fn38023(m,p)
a=m.M
goto C
D:Fn38023(m,I)
a=m.M
goto E
u:i=e
F:ay=int32(*_u8(a,uint32(i)))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[21])))
*_u8(a,uint32(i))=uint8(az)
L=i+1
if uint32(L)<uint32(e+q){i=L
goto F
}
goto v
j:Fn36070(m,O,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto k
l:Fn11555(m,c+-32,8765757,2,r)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
goto c
}
func Fn3827(m*base.Module,l0 int32){a:=m.M
var L,N,O,P,b,Q,l,R,S,T,n,U,V,W,o,X int32
var Y,Z,p,aa,ab,ac,q,ad,ae,af,r,ag,ah,ai,s,aj int32
var ak,al,t,am,an,ao,u,ap,aq,ar,as,v,c,w,x,g int32
var y,at,au,av,aw,z,d,A,B,h,C,ax,ay,az,aA,i int32
var D,e,E,F,j,G,aB,aC,aD,aE,aF,aG,aH,H,f,I int32
var J,k,K,aI,aJ,aK,aL,aM,aN,aO int32
_,_,_,_,_,_,_,_,_,_=S,V,Y,ab,ae,ah,ak,an,aq,aG
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
if l0!=0{goto f
}
g:aO=m.G0
m.G0=aO+32
return
e:base.Wasm_trap_unreachable()
for{}
f:P= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(P)+20)
Q= *_i32(a,uint32(l0))
switch Q-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
default:case 6:goto m
}
b:aM= *_i32(a,uint32(b))
Fn3762(m,aM,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto g
m:as= *_i32(a,uint32(l0)+24)
switch as-3{case 0,1:goto n
default:case 4:goto o
case 5,6,7,8,9,10:goto p
case 11:goto q
}
c:goto b
l:s= *_i32(a,uint32(l0)+16)
if s!=0{goto r
}
s:t= *_i32(a,uint32(l0)+8)
if t!=0{goto t
}
u:u= *_i32(a,uint32(l0)+32)
if u==0{goto b
}
ap= *_i32(a,uint32(b)+4)
aq=Fn3782(m,ap,u)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
k:r= *_i32(a,uint32(l0)+8)
if r==0{goto b
}
ag= *_i32(a,uint32(b)+4)
ah=Fn3782(m,ag,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
j:q= *_i32(a,uint32(l0)+8)
if q==0{goto b
}
ad= *_i32(a,uint32(b)+4)
ae=Fn3782(m,ad,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
i:o= *_i32(a,uint32(l0)+16)
if o!=0{goto v
}
w:p= *_i32(a,uint32(l0)+8)
if p==0{goto b
}
aa= *_i32(a,uint32(b)+4)
ab=Fn3782(m,aa,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
h:l= *_i32(a,uint32(l0)+16)
if l!=0{goto x
}
y:n= *_i32(a,uint32(l0)+8)
if n==0{goto b
}
U= *_i32(a,uint32(b)+4)
V=Fn3782(m,U,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
x:R= *_i32(a,uint32(b)+4)
S=Fn3782(m,R,l)
a=m.M
T=m.ExcPending
if T==0{goto y
}
a:return
v:X= *_i32(a,uint32(b)+4)
Y=Fn3782(m,X,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto w
r:aj= *_i32(a,uint32(b)+4)
ak=Fn3782(m,aj,s)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto s
t:am= *_i32(a,uint32(b)+4)
an=Fn3782(m,am,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto u
q:H= *_i32(a,uint32(l0)+28)
if H==0{goto c
}
f=H
z:I= *_i32(a,uint32(f)+12)
J= *_i32(a,uint32(f))
if J!=0{goto A
}
d:aJ= *_i32(a,uint32(f)+20)
aK= *_i32(a,uint32(aJ))
Fn3762(m,aK,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if I!=0{f=I
goto z
}
goto c
p:i= *_i32(a,uint32(l0)+28)
if i==0{goto c
}
D= *_i32(a,uint32(i)+8)
if D!=0{goto B
}
C:aF= *_i32(a,uint32(b)+4)
aG=Fn3782(m,aF,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto c
o:z= *_i32(a,uint32(l0)+28)
if z==0{goto c
}
d=z
D:A= *_i32(a,uint32(d)+12)
B= *_i32(a,uint32(d))
if B!=0{goto E
}
F:ay= *_i32(a,uint32(d)+20)
az= *_i32(a,uint32(ay))
Fn3762(m,az,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if A!=0{d=A
goto D
}
goto c
n:v= *_i32(a,uint32(l0)+28)
if v==0{goto c
}
c=v
G:w= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(c))
if x!=0{goto H
}
I:au= *_i32(a,uint32(c)+20)
av= *_i32(a,uint32(au))
Fn3762(m,av,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if w!=0{c=w
goto G
}
goto c
H:g=x
J:y= *_i32(a,uint32(g)+40)
Fn3827(m,g)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if y!=0{g=y
goto J
}
goto I
E:h=B
K:C= *_i32(a,uint32(h)+40)
Fn3827(m,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if C!=0{h=C
goto K
}
goto F
B:e=D
L:E= *_i32(a,uint32(e)+12)
F= *_i32(a,uint32(e))
if F!=0{goto M
}
N:aC= *_i32(a,uint32(e)+20)
aD= *_i32(a,uint32(aC))
Fn3762(m,aD,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if E!=0{e=E
goto L
}
goto C
M:j=F
O:G= *_i32(a,uint32(j)+40)
Fn3827(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if G!=0{j=G
goto O
}
goto N
A:k=J
P:K= *_i32(a,uint32(k)+40)
Fn3827(m,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if K!=0{k=K
goto P
}
goto d
goto d
}
func Fn4096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,w,x,l,n,o,p,y,z,A,B,S,q,r,T,U int32
var s,c,e,d,f,g,V,h,C,i,j,t,u,W,v,k int32
var D,E,F,X,G,H,I,J,K,L,Y,N,O,P,Q,Z int32
var R,aa int32
b=l3
if uint32(b)<=127{goto f
}
if b==58853{goto g
}
if 65510<uint32(b){goto a
}
if uint32(b)<=40891{goto h
}
if uint32(b)<57344{goto a
}
if b==65510{goto a
}
l= -114688
n=27737152
c:o=int32(*_u16(a,uint32(n+b<<1+l)))
if o==65535{goto a
}
p= *_i32(a,uint32(l1))
if uint32(l2)<uint32(p+2){goto i
}
y=1
*_i32(a,uint32(l1))=p+y
z=65535
A=190
B=base.I32_div_u_s(o&z,A)
S=B-127
*_u8(a,uint32(p))=uint8(S)
q= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=q+y
r=o-B*A
if uint32(r&z)<=62{goto j
}
U=r+65
*_u8(a,uint32(q))=uint8(U)
return 2
f:w= *_i32(a,uint32(l1))
x=1
*_i32(a,uint32(l1))=w+x
*_u8(a,uint32(w))=uint8(b)
return x
g:return-1
a:s= *_i32(a,uint32(l1))
if uint32(l2)<uint32(s+4){goto k
}
if b!=59335{goto l
}
v=7457
m:k=1
*_i32(a,uint32(l1))=s+k
D=12600
E=base.I32_div_u_s(v,D)
F=127
X=E-F
*_u8(a,uint32(s))=uint8(X)
G= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=G+k
H=v-E*D
I=65535
J=1260
K=base.I32_div_u_s(H&I,J)
L=48
Y=K|L
*_u8(a,uint32(G))=uint8(Y)
N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+k
O=H-K*J
P=10
Q=base.I32_div_u_s(O&I,P)
Z=Q-F
*_u8(a,uint32(N))=uint8(Z)
R= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=R+k
aa=O-Q*P|L
*_u8(a,uint32(R))=uint8(aa)
return 4
h:if uint32(b-164)<942{goto n
}
if uint32(b)<=7742{goto a
}
l= -15486
n=27670848
goto c
n:l= -328
n=27668960
goto c
i:return-2
j:T=r|64
*_u8(a,uint32(q))=uint8(T)
return 2
k:return-2
l:c=207
e=0
o:d=int32(uint32(c-e)>>1)+e
f= *_i32(a,uint32(d<<3)+uint32(_consts[22]))
if uint32(f)<uint32(b){goto p
}
if uint32(f)<=uint32(b){goto b
}
h=d-1
if h==0{goto b
}
C= *_i32(a,uint32(h<<3)+uint32(_consts[22]))
if uint32(C)<=uint32(b){t=h
u=C
goto d
}
i=h
j=e
e:if uint32(j)<uint32(i){c=i
e=j
goto o
}
t=d
u=f
d:W= *_i32(a,uint32(t<<3)+uint32(_consts[23]))
v=W+(b-u)
goto m
q:t=d
u=f
goto d
b:goto q
p:g=d+1
if uint32(c)<=uint32(g){i=c
j=g
goto e
}
V= *_i32(a,uint32(g<<3)+uint32(_consts[22]))
if uint32(b)<uint32(V){goto b
}
i=c
j=g
goto e
}
func Fn4191(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,t,u,v,h,w,x,y,i,z,A,c,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T int32
var U,g,V,j,W,X,k,Y,l,n,Z,aa,o,ab,ac,d int32
var ad,ae,af,ag,ah,p,ai,b,aj int32
var e,f int64
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
t=int32(*_u8(a,uint32(l1)))
switch t{case 0:goto d
default:case 9,10,12,13,32:goto e
case 34:goto f
case 39:goto g
case 62:goto h
}
i:ag= *_i32(a,uint32(l0)+44)
Fn3912(m,ag,l1,27)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0))=3109
p= *_i32(a,uint32(l0)+32)
ai= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=ai|4
b=l1
b:aj=m.G0
m.G0=aj+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:R=int32(*_u8(a,uint32(l0)+128))
if R!=1{goto i
}
S= *_i32(a,uint32(l0)+44)
T= *_i32(a,uint32(l0)+80)
Fn3912(m,S,T,14)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(g)+44)
j=V|4
*_i32(a,uint32(g)+44)=j
W=int32(*_u8(a,uint32(l0)+120))
if W&16!=0{goto j
}
Fn4163(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
Y= *_i32(a,uint32(k)+44)
l=k
n=Y
k:if n&1!=0{goto l
}
o=l
m:ab= *_i32(a,uint32(l0)+12)
ac= *_i32(a,uint32(l0)+8)
d=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,l0,o,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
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
af= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=af
b=l2
goto b
g:K=int32(*_u8(a,uint32(l0)+120))
if K&16==0{goto o
}
p:N= *_i32(a,uint32(l0)+32)
O= *_i32(a,uint32(l0)+40)
P=Fn4150(m,N,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto q
}
*_i32(a,uint32(l0))=3115
b=l1+1
goto b
f:E=int32(*_u8(a,uint32(l0)+120))
if E&16==0{goto r
}
s:G= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(l0)+40)
I=Fn4150(m,G,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto t
}
*_i32(a,uint32(l0))=3114
b=l1+1
goto b
h: *_i32(a,uint32(l0))=3087
u=int32(*_u8(a,uint32(l0)+120))
if u&16==0{goto u
}
v:h= *_i32(a,uint32(l0)+32)
w=int32(*_u8(a,uint32(h)+44))
if w&1!=0{goto w
}
i=h
x:z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
c=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto y
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
D= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=D
b=l1+1
goto b
e:b=l1+1
goto b
u:Fn4163(m,l0)
a=m.M
v=m.ExcPending
if v==0{goto v
}
a:return 0
w:Fn4164(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
i=y
goto x
y:C= *_i32(a,uint32(l0)+124)
if C==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
r:Fn4163(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto s
t: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
o:Fn4163(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto p
q: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
j:l=g
n=j
goto k
l:Fn4164(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+32)
o=aa
goto m
n:ae= *_i32(a,uint32(l0)+124)
if ae==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn4565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,C,j,h,b,f,c,D,q,r,O,E,P,Q,g,s int32
var t,u,F,G,v,w,H,I,R,S,x,y,J,z,K,A int32
var B,k,T,L,l,n,N,d,e,i,o int32
p= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l1))
j=p+C
if C==0{goto d
}
if uint32(l3)<2{goto d
}
h=p
b=l2
g:f=h+1
c=int32(*_u8(a,uint32(h)))
D=base.I32_extend8_s(c)
if 0<=D{goto h
}
if uint32((D+95)&255)<=62{goto i
}
if f==j{goto j
}
r=h+2
O=int32(*_u8(a,uint32(h)+1))
E=1
P=int32(*_u16(a,uint32(O<<(uint(E)%32))+uint32(_consts[24])))
Q=int32(*_u16(a,uint32(c<<(uint(E)%32))+uint32(_consts[25])))
g=P+Q
if uint32(g-368)<=641{goto k
}
l:if 11280<=uint32(g){goto e
}
H=int32(*_u16(a,uint32(g<<1)+uint32(_consts[26])))
if H==0{goto e
}
*_i32(a,uint32(b))=H
d=r
e=b+4
a:if uint32(j)<=uint32(d){i=d
o=e
goto b
}
if uint32(e)<uint32(l2+l3<<2-4){h=d
b=e
goto g
}
i=d
o=e
b: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l1))=j-i
return(o-l2)>>2
d:i=p
o=l2
goto b
h:q=b+4
if c!=126{goto m
}
*_i32(a,uint32(b))=8254
d=f
e=q
goto a
n: *_i32(a,uint32(b))=c
d=f
e=q
goto a
m:if c!=92{goto n
}
*_i32(a,uint32(b))=165
d=f
e=q
goto a
f:d=N
e=b+4
goto a
i: *_i32(a,uint32(b))=c+65216
N=f
goto f
j: *_i32(a,uint32(b))= -1
i=j
o=b+4
goto b
e:x=302
y=0
o:J=x+y
z=int32(uint32(J)>>1)
K=int32(*_u16(a,uint32(J&-2)+uint32(_consts[27])))
if uint32(g)<uint32(K){goto p
}
if uint32(g)<=uint32(K){goto q
}
A=x
B=z+1
r:if B<=A{x=A
y=B
goto o
}
k= -1
if uint32(c-253)<3{l=f
n=k
goto c
}
if c==160{l=f
n=k
goto c
}
if c==128{l=f
n=k
goto c
}
L=k
s:l=r
n=L
c: *_i32(a,uint32(b))=n
N=l
goto f
t:I=u<<1& -4
R=int32(*_u16(a,uint32(I)+uint32(_consts[28])))
*_i32(a,uint32(b))=R
S=int32(*_u16(a,uint32(I)+uint32(_consts[29])))
*_i32(a,uint32(b)+4)=S
d=r
e=b+8
goto a
k:s=24
t=0
u:u=s+t
F=int32(uint32(u)>>1)
G=int32(*_u16(a,uint32(u&-2)+uint32(_consts[30])))
if uint32(g)<uint32(G){goto v
}
if uint32(g)<=uint32(G){goto t
}
v=s
w=F+1
w:if w<=v{s=v
t=w
goto u
}
goto l
v:v=F-1
w=t
goto w
q:T=int32(*_u16(a,uint32(z<<1)+uint32(_consts[31])))
L=T|131072
goto s
p:A=z-1
B=y
goto r
}
func Fn4622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,h,f,r,s,t,u,v,w,x,y,z,A,B int32
var C,D,E,F,G,H,i,g,I,J,K,L,N,O,P,b int32
var j,k,c,l,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,n,ae,af,ag,ah,ai,aj,ak,al,am,an,d,e,ao int32
o=m.G0
p=m.G4
if o-p<65536{goto g
}
q=m.G0
m.G0=q-32
h= *_i32(a,uint32(l1)+28)
if h&256==0{goto h
}
g=h
i:if uint32(l0)<=1105{goto j
}
if uint32(l0+-8192)<=1645{goto k
}
if uint32(l0-12032)<=1245{goto l
}
if uint32(l0-19712)<=21148{goto m
}
if uint32(l0-43776)<=11427{goto n
}
if uint32(l0-63488)<=523{goto o
}
if 230<uint32(l0-65280){b=0
goto b
}
P=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[32])))
b=P
b:j=b&65535
if uint32(b&255)<161{goto p
}
k=j-32896
q:if uint32(j)<41216{goto r
}
c=k
s:if c<=0{goto t
}
if 32896<uint32(c){goto e
}
if uint32(c-128)<8353{goto e
}
if 127<uint32(c){goto u
}
l=c
v:if g&16!=0{goto w
}
x:V= *_i32(a,uint32(l1)+24)
W= *_i32(a,uint32(l1)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,l,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto f
}
e= -1
d:ao=m.G0
m.G0=ao+32
return e
g:base.Wasm_trap_unreachable()
for{}
c:e=d
goto d
h:f= -1
r= *_i32(a,uint32(l1)+24)
s= *_i32(a,uint32(l1)+16)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,27,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<0{d=f
goto c
}
v= *_i32(a,uint32(l1)+24)
w= *_i32(a,uint32(l1)+16)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,36,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{d=f
goto c
}
z= *_i32(a,uint32(l1)+24)
A= *_i32(a,uint32(l1)+16)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,41,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{d=f
goto c
}
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,67,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{d=f
goto c
}
H= *_i32(a,uint32(l1)+28)
i=H|256
*_i32(a,uint32(l1)+28)=i
g=i
goto i
a:return 0
f:d=0
goto c
e:am=Fn4752(m,l0,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if 0<=am{goto f
}
e= -1
goto d
u:if g&16==0{goto y
}
z:n= -1
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+16)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8),ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{d=n
goto c
}
ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,c&255,ai)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<0{d=n
goto c
}
goto f
j:I=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[33])))
b=I
goto b
k:J=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[34])))
b=J
goto b
l:K=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[35])))
b=K
goto b
m:L=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[36])))
b=L
goto b
n:N=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[37])))
b=N
goto b
o:O=int32(*_u16(a,uint32(l0<<1)+uint32(_consts[38])))
b=O
goto b
p:k=l0
goto q
r:c=l0
goto s
t:if l0==0{l=0
goto v
}
goto e
w:Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,15,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if!(S<0){U= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=U& -17
goto x
}
e= -1
goto d
y:Z= *_i32(a,uint32(l1)+24)
aa= *_i32(a,uint32(l1)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,14,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if!(ab<0){ad= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=ad|16
goto z
}
e= -1
goto d
}
func Fn4675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,x,y,z,A,B,C,t,aa,ab,D,E,F,G,u int32
var H,d,k,c,b,g,h,ac,ad,ae,af,I,ag,o,p,J int32
var K,L,N,O,P,v,ah,ai,Q,R,q,aj,ak,r,s,S int32
var T,U,V,W,X,w,al,am,Y,Z,e,f,l,n int32
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2))
if uint32(i-j)<uint32(l1){goto f
}
if l1==0{l=j
n=i
goto c
}
F=j
G=i
g:u=l0
H=l1
d=F
k=G
h:c=H-1
b= *_i32(a,uint32(u))
if 256<=uint32(b){goto i
}
if b==157{goto d
}
if b==144{goto d
}
if b&253==141{goto d
}
if b==129{goto d
}
if 4294967263<uint32(b-160){goto j
}
d: *_u8(a,uint32(d))=uint8(b)
e=d+1
f=k
a:if c!=0{u=u+4
H=c
d=e
k=f
goto h
}
l=e
n=f
c: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
f:x= *_i32(a,uint32(l2)+24)
y=1
z=i-x-20
A=int32(uint32(z)>>(uint(y)%32))
if uint32(l1)<uint32(A){goto k
}
B=l1
l:C=B+z
t=Fn11479(m,x,y,C,21)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if t==0{l=j
n=i
goto c
}
ab= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
D=20
E=t+D
F=E+(j-ab)-D
G=E+C
goto g
k:B=A
goto l
b:return
i:g=23245520
h=3
m:ac=int32(*_u16(a,uint32(g)))
if b==ac{goto n
}
ad=int32(*_u16(a,uint32(g+2)))
if b==ad{goto o
}
ae=int32(*_u16(a,uint32(g+4)))
if b==ae{goto p
}
af=int32(*_u16(a,uint32(g+6)))
if b==af{q=h
goto e
}
I=h+4
if I!=35{g=g+8
h=I
goto m
}
*_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=d
Fn4757(m,b,3459,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(c)<=uint32(o-p){e=p
f=o
goto a
}
J= *_i32(a,uint32(l2)+24)
K=1
L=o-J-20
N=int32(uint32(L)>>(uint(K)%32))
if uint32(c)<uint32(N){goto q
}
O=c
r:P=O+L
v=Fn11479(m,J,K,P,21)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if v==0{l=p
n=o
goto c
}
ai= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=v
Q=20
R=v+Q
e=R+(p-ai)-Q
f=R+P
goto a
e:aj=q|128
*_u8(a,uint32(d))=uint8(aj)
e=d+1
f=k
goto a
p:q=h-1
goto e
o:q=h-2
goto e
n:q=h-3
goto e
q:O=N
goto r
j: *_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=d
Fn4757(m,b,3459,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
r= *_i32(a,uint32(l2)+4)
s= *_i32(a,uint32(l2))
if uint32(c)<=uint32(r-s){e=s
f=r
goto a
}
S= *_i32(a,uint32(l2)+24)
T=1
U=r-S-20
V=int32(uint32(U)>>(uint(T)%32))
if uint32(c)<uint32(V){goto s
}
W=c
t:X=W+U
w=Fn11479(m,S,T,X,21)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if w==0{l=s
n=r
goto c
}
am= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=w
Y=20
Z=w+Y
e=Z+(s-am)-Y
f=Z+X
goto a
s:W=V
goto t
}
func Fn4776(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,S,b,f,T,x,o,U,V,y,z,W,A,X,g,B int32
var Y,p,Z,C,aa,ab,q,r,s,t,ac,h,i,D,ad,u int32
var ae,E,af,ag,j,k,l,n,ah,F,G,H,d,e,v,I int32
var J,K,ai,aj,ak,L,w,al,am,N,an,ao,ap,aq,O,P int32
var ar,as,at,au,av,aw,Q,ax,R,ay,az int32
var aA int64
c=0
S=m.G0
b=S-32
m.G0=b
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(l0)+28)
if l2!=0{goto i
}
if uint32(f-3)<=4294967293{goto j
}
g=l0+48
B=9
Y=int32(*_u8(a,uint32(l0)+56))
if Y!=7{goto k
}
if f==1{goto l
}
p=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{F=g
G=p
H=c
goto e
}
C=2
aa=Fn11526(m,p,b,C)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{d=g
e=c
goto c
}
q=p
r=B
s=C
t=c
f:Fn11503(m,r,s,0,t,q)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+32
return
c:v= *_i32(a,uint32(l0)+16)
I=v-16
J= *_i32(a,uint32(I))
if J==0{goto m
}
if J!=0{}
aj=Fn13254(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aj
L=v-4
w=v-8
al= *_i32(a,uint32(d))
am= *_i32(a,uint32(al)+24)
if am==0{goto n
}
N=0
*_i32(a,uint32(L))=N
*_i32(a,uint32(w))=N
an= *_i32(a,uint32(d))
ao= *_i32(a,uint32(b))
Fn4769(m,b+8,an,ao&1,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+28)=l1
aq=int32(*_u8(a,uint32(b)))
O=1
P=int32(uint32(aq)>>(uint(O)%32))&O
*_u8(a,uint32(b)+24)=uint8(P)
ar=Fn4771(m,I,e,b+8,3551,P,b+24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn4772(m,b+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if ar==0{goto o
}
av= *(*int32)(unsafe.Add(a,_consts[39]))
if av==0{goto b
}
p:aw=int32(*_u8(a,uint32(l1)+9))
if aw==0{goto g
}
Q= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(Q))
R=ax-1
*_i32(a,uint32(Q))=R
if R!=0{goto g
}
ay= *_i32(a,uint32(l1))
Fn13802(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto b
e:aA= *_i64(a,uint32(G))
*_i64(a,uint32(b))=aA
d=F
e=H
goto c
d:Fn11503(m,k,l,0,n,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
h:i=l0- -64
D=9
ad=int32(*_u8(a,uint32(l0)+72))
if ad!=7{goto q
}
if f==2{d=i
e=h
goto c
}
u=l0+80
ae=int32(*_u8(a,uint32(l0)+88))
if ae==4{F=i
G=u
H=h
goto e
}
E=3
af=Fn11526(m,u,b,E)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{d=i
e=h
goto c
}
j=u
k=D
l=E
n=0
goto d
i:if f&-2!=2{goto r
}
o=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==6{goto s
}
y=1
z=Fn11520(m,o,y)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if z!=0{h=z
goto h
}
j=o
k=9
l=y
n=4
goto d
r:Fn11502(m,2,3)
a=m.M
T=m.ExcPending
if T==0{x=0
j=x
k=1
l=c
n=x
goto d
}
a:return
s:V= *_i32(a,uint32(o))
h=V
goto h
j:A=1
Fn11502(m,A,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=0
r=A
s=c
t=c
goto f
k:q=g
r=B
s=1
t=6
goto f
l:d=g
e=c
goto c
q:j=i
k=D
l=2
n=6
goto d
m:K=0
Fn13876(m,K,9058008,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
n: *_i32(a,uint32(L))=0
*_i32(a,uint32(w))=16
goto b
o:au= *_i32(a,uint32(w))
switch au-16{case 0,3:goto b
default:goto p
}
}
func Fn4928(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,d,l,y,z,A,B,b,n,C,o,p,h,D,E,F int32
var G,H,I,J,K,L,e,N,O,c,q,P,r,s,i,Q int32
var R,S,T,U,V,W,X,Y,f,Z,t,aa,ab,g int32
var ac,u,ad,ae,af,ag int64
var j,ah,v,k,ai,w float64
x=m.G0
d=x-32
m.G0=d
l= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+4)=d+20
*_i32(a,uint32(d))=d+24
z=Fn11538(m,y,8391719,d)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z!= -1{goto g
}
h:m.G0=d+32
return
c:return
g:ac= *_i64(a,uint32(d)+24)
u=ac+1002
if uint64(u)<=1{goto i
}
t=2
aa=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if aa!=1{g=t
goto f
}
Fn13870(m,2,8714044,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
g=t
f: *_i32(a,uint32(l1)+8)=g
goto h
i:if base.I32_wrap_i64(u)==1{goto j
}
O= *_i32(a,uint32(d)+20)
c=O
k:q=int32(*_u8(a,uint32(c)+8))
if q!=10{goto l
}
Z= *_i32(a,uint32(c))
c=Z+8
goto k
j:B= *_i32(a,uint32(d)+20)
b=B
m:n=int32(*_u8(a,uint32(b)+8))
if n==10{N= *_i32(a,uint32(b))
b=N+8
goto m
}
switch n-3{case 0:goto d
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
t:e=0
a: *_i64(a,uint32(l-16))=base.I64_extend_i32_u(e)
g=3
goto f
s:L= *_i32(a,uint32(b))
ae= *_i64(a,uint32(L)+8)
e=base.B2i32(ae!=0)
goto a
r:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+20)
I= *_i32(a,uint32(H)+72)
if I==3658{goto u
}
J=Fn13669(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
e=J
goto a
q:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+24)
e=base.B2i32(F!=0)
goto a
d:e=1
goto a
p:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+16)
if 1<uint32(p){goto d
}
h=0
if p==h{e=h
goto a
}
D=int32(*_u8(a,uint32(o)+20))
if D==48{e=h
goto a
}
goto d
o:j= *_f64(a,uint32(b))
if base.F64_ne(j,j)!=0{goto v
}
v=j
w:if base.F64_ne(v,float64(0))!=0{goto d
}
goto t
n:ad= *_i64(a,uint32(b))
e=base.B2i32(ad!=0)
goto a
v:Fn13644(m,18)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
ah= *_f64(a,uint32(b))
v=ah
goto w
u:e=1
goto a
l:switch q-3{case 0:goto e
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
default:}
D:f=0
b: *_u8(a,uint32(l-8))=uint8(f)
g=3
goto f
C:Y= *_i32(a,uint32(c))
ag= *_i64(a,uint32(Y)+8)
f=base.B2i32(ag!=0)
goto b
B:T= *_i32(a,uint32(c))
U= *_i32(a,uint32(T)+20)
V= *_i32(a,uint32(U)+72)
if V==3658{goto E
}
W=Fn13669(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
f=W
goto b
A:R= *_i32(a,uint32(c))
S= *_i32(a,uint32(R)+24)
f=base.B2i32(S!=0)
goto b
e:f=1
goto b
z:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+16)
if 1<uint32(s){goto e
}
i=0
if s==i{f=i
goto b
}
Q=int32(*_u8(a,uint32(r)+20))
if Q==48{f=i
goto b
}
goto e
y:k= *_f64(a,uint32(c))
if base.F64_ne(k,k)!=0{goto F
}
w=k
G:if base.F64_ne(w,float64(0))!=0{goto e
}
goto D
x:af= *_i64(a,uint32(c))
f=base.B2i32(af!=0)
goto b
F:Fn13644(m,18)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
ai= *_f64(a,uint32(c))
w=ai
goto G
E:f=1
goto b
}
func Fn5217(m*base.Module,l0 int32)int32{a:=m.M
var d,ad,b,e,f,g,D,ae,af,q,h,E,i,r,F,G int32
var ag,ah,H,I,ai,aj,J,s,j,t,u,K,L,ak,al,N int32
var O,P,am,v,Q,k,an,w,R,ao,ap,x,y,l,S,n int32
var o,z,T,U,aq,ar,V,W,as,at,X,A,p,B,C,Y int32
var Z,au,av,aa,ab,ac,aw,c int32
d=0
ad=m.G0
b=ad-32
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[41]))
f= *_i32(a,uint32(e)+8)
g=(l0+7)& -8
if uint32(g)<=uint32(f){goto f
}
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=l0
Fn5134(m,2,9530191,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[41]))
h= *_i32(a,uint32(q)+4)
if h<=0{goto c
}
E= *_i32(a,uint32(q))
if h!=1{goto g
}
u=d
K=d
h:L= *_i32(a,uint32(E+K<<2))
ak= *_i32(a,uint32(L)+4)
al= *_i32(a,uint32(L)+8)
N=ak-al
if uint32(u)<uint32(N){goto i
}
O=u
j:P=O
k:if uint32(P)<=65535{goto c
}
c=0
a:m.G0=b+32
return c
d: *_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=l0
Fn5134(m,2,9530191,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
x=0
y= *(*int32)(unsafe.Add(a,_consts[41]))
l= *_i32(a,uint32(y)+4)
if l<=x{goto e
}
S= *_i32(a,uint32(y))
n=0
if l!=1{goto l
}
C=n
Y=n
m:Z= *_i32(a,uint32(S+Y<<2))
au= *_i32(a,uint32(Z)+4)
av= *_i32(a,uint32(Z)+8)
aa=au-av
if uint32(C)<uint32(aa){goto n
}
ab=C
o:ac=ab
p:if uint32(ac)<=65535{goto e
}
c=x
goto a
q:v=ae
Q=D
r:k= *_i32(a,uint32(v))
an= *_i32(a,uint32(k)+4)
w= *_i32(a,uint32(k)+8)
if uint32(an-w)<uint32(g){goto s
}
*_i32(a,uint32(k)+8)=g+w
*_i32(a,uint32(e)+8)=f-g
ao= *_i32(a,uint32(k)+12)
c=ao+w
goto a
f:D= *_i32(a,uint32(e)+4)
if D<=0{goto d
}
ae= *_i32(a,uint32(e))
goto q
b:return 0
c:am=1
*_u8(a,uint32(q)+16)=uint8(am)
c=0
goto a
g:i=E
r=d
F=d
t:G= *_i32(a,uint32(i+4))
ag= *_i32(a,uint32(G)+4)
ah= *_i32(a,uint32(G)+8)
H=ag-ah
I= *_i32(a,uint32(i))
ai= *_i32(a,uint32(I)+4)
aj= *_i32(a,uint32(I)+8)
J=ai-aj
if uint32(r)<uint32(J){goto u
}
s=r
v:if uint32(s)<uint32(H){goto w
}
j=s
x:t=F+2
if h&2147483646!=t{i=i+8
r=j
F=t
goto t
}
if h&1==0{P=j
goto k
}
u=j
K=t
goto h
u:s=J
goto v
w:j=H
goto x
i:O=N
goto j
s:R=Q-1
if R!=0{v=v+4
Q=R
goto r
}
goto d
e:aw=1
*_u8(a,uint32(y)+16)=uint8(aw)
c=x
goto a
l:o=S
z=n
T=n
y:U= *_i32(a,uint32(o+4))
aq= *_i32(a,uint32(U)+4)
ar= *_i32(a,uint32(U)+8)
V=aq-ar
W= *_i32(a,uint32(o))
as= *_i32(a,uint32(W)+4)
at= *_i32(a,uint32(W)+8)
X=as-at
if uint32(z)<uint32(X){goto z
}
A=z
A:if uint32(A)<uint32(V){goto B
}
p=A
C:B=T+2
if l&2147483646!=B{o=o+8
z=p
T=B
goto y
}
if l&1==0{ac=p
goto p
}
C=p
Y=B
goto m
z:A=X
goto A
B:p=V
goto C
n:ab=aa
goto o
}
func Fn5713(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,h,i,x,y,z,A,B,C,D,E,F,f int32
var j,G,H,d,I,k,J,K,L,l,e,N,O,P,n,Q int32
var R,S,T,U,V,c,W,X,Y,o,Z,aa,p,ab,ac,g int32
var ad,ae,af,ag int32
var ah,q,ai,r,s,t int64
_,_=U,ad
u=m.G0
v=m.G4
if u-v<65536{goto i
}
w=m.G0
b=w-80
m.G0=b
h=0
*_u8(a,uint32(b)+75)=uint8(h)
*_i64(a,uint32(b)+64)= -1
i=1
*_u8(a,uint32(b)+55)=uint8(i)
*_i32(a,uint32(b)+48)=h
x=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if x!=i{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[44]))
z= *(*int32)(unsafe.Add(a,_consts[45]))
if y|z&8==0{goto j
}
k:B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+36))=b+55
*_i32(a,uint32(b+32))=b+56
*_i32(a,uint32(b)+28)=b- -64
*_i32(a,uint32(b)+24)=b+48
*_i32(a,uint32(b)+20)=b+75
*_i32(a,uint32(b)+16)=b+76
C=Fn11534(m,B,9600737,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E=int32(*_u8(a,uint32(b)+55))
if E==1{goto l
}
ah= *_i64(a,uint32(b)+56)
if 0<=ah{goto d
}
Fn11511(m,5,9434711,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:m.G0=b+80
return
i:base.Wasm_trap_unreachable()
for{}
b:af= *(*int32)(unsafe.Add(a,_consts[43]))
m.T0[af].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
j:A=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if A&8!=0{goto b
}
goto k
a:return
d:f= *_i32(a,uint32(b)+76)
j=int32(*_u8(a,uint32(b)+75))
if j==0{goto m
}
n:d=Fn5714(m,f,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d==0{goto b
}
k= *_i32(a,uint32(b)+48)
if k!=0{goto o
}
l=0
p:e=Fn11241(m,d+20,9137603,8,0,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(d)+4))
if O&64!=0{goto e
}
P= *_i32(a,uint32(d))
n=P-1
*_i32(a,uint32(d))=n
if n!=0{goto e
}
Fn11415(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:if e==0{goto q
}
q= *_i64(a,uint32(b)+64)
if q<=0{goto f
}
R=Fn11225(m,e,q,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<=R{goto f
}
ai= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b))=ai
Fn10898(m,0,2,8782800,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn11207(m,e,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
l: *_i64(a,uint32(b)+56)= -1
goto d
m:G=int32(*_u8(a,uint32(f)+20))
if G==47{goto b
}
H=Fn38006(m,f+20,9439340)
a=m.M
if H!=0{goto b
}
goto n
o:J= *(*int32)(unsafe.Add(a,_consts[47]))
K=Fn13505(m,k,8450230,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=K
goto p
q: *_i32(a,uint32(l1)+8)=2
goto c
f:r=4026531840
s= *_i64(a,uint32(b)+56)
if r<=s{goto r
}
t=s
s:c=Fn11229(m,e,base.I32_wrap_i64(t))
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c==0{g=2
goto g
}
X= *_i32(a,uint32(c)+16)
if X!=0{goto t
}
Z=int32(*_u8(a,uint32(c)+4))
if Z&64!=0{goto h
}
aa= *_i32(a,uint32(c))
p=aa-1
*_i32(a,uint32(c))=p
if p!=0{goto h
}
Fn11415(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h:ac= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(l1))=ac
g=6
g: *_i32(a,uint32(l1)+8)=g
ad=Fn11207(m,e,3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
r:t=r
goto s
t: *_i32(a,uint32(l1))=c
Y=int32(*_u8(a,uint32(c)+4))
if Y&64!=0{goto u
}
o=262
v:g=o
goto g
u:o=6
goto v
}
func Fn6626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var aF,b,u,g,aG,aH,aI,c,d,aJ,aK,Q,v,w,l,aL int32
var R,h,S,e,aM,T,U,n,V,x,y,aN,aO,W,o,X int32
var aP,z,Y,Z,aa,ab,A,aQ,ac,aR,ad,p,ae,B,C,aS int32
var aT,af,q,ag,aU,D,ah,ai,aj,ak,E,aV,al,aW,am,an int32
var F,ao,G,H,aX,ap,r,aq,ar,I,aY,aZ,J,as,at,K int32
var a0,au,a1,f,a2,a3,av,a4,aw,a5,L,N,a6,a7,ax,a8 int32
var a9,ay,az,ba,bb,bc,bd,be,bf,bg,bh,bi,aA,j,bj,bk int32
var bl,s,bm,O,aB,bn,bo,bp,bq,br,aC,i,aD,k,bs,aE int32
var bt,bu,bv,bw,t int32
var bx,P int64
aF=m.G0
b=aF-48
m.G0=b
u= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(g))
aH= *_i32(a,uint32(aG)+136)
aI= *_i32(a,uint32(aH)+16)
c=u+aI
d=Fn11462(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(g))
Q= *_i32(a,uint32(aK)+136)
v= *_i32(a,uint32(Q)+16)
if v!=0{goto i
}
j:if u!=0{goto k
}
l:w=0
if c<=w{h=w
goto e
}
l=w
m:aL=int32(*_u8(a,uint32(d+l)))
if aL==123{h=l
goto e
}
R=l+1
if c!=R{l=R
goto m
}
n:if c<=0{goto o
}
U=0
if c!=1{goto p
}
ab=d
A=U
q:aQ=int32(*_u8(a,uint32(ab)))
ac=8
aR=int32(*_u16(a,uint32((aQ^int32(uint32(A&65280)>>(uint(ac)%32)))<<1)+uint32(_consts[49])))
f=aR^A<<(uint(ac)%32)
b:bx=Fn13411(m,8829071,27)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if bx!=0{goto r
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d
ax=0
a8=Fn6514(m,ax,ax,b+44,9196094,8635180,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ay=1
az=a8
s: *_u16(a,uint32(g)+16)=uint16(ay)
Fn11415(m,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+44)
bc=Fn6974(m,g,base.I32_extend16_s(f&16383),bb,az)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if 0<=bc{goto t
}
u:bf= *_i32(a,uint32(b)+44)
Fn11415(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
t= -1
d:m.G0=b+48
return t
a:return 0
i:base.MemoryCopy(m,d,Q+20,v)
goto j
k:base.MemoryCopy(m,d+v,l1+20,u)
goto l
v:if e<=0{goto w
}
am=d+h
an=0
if e!=1{goto x
}
at=am
K=an
y:a0=int32(*_u8(a,uint32(at)+1))
au=8
a1=int32(*_u16(a,uint32((a0^int32(uint32(K&65280)>>(uint(au)%32)))<<1)+uint32(_consts[49])))
f=a1^K<<(uint(au)%32)
goto b
c:if c<=0{goto z
}
ad=0
if c!=1{goto A
}
ak=d
E=ad
B:aV=int32(*_u8(a,uint32(ak)))
al=8
aW=int32(*_u16(a,uint32((aV^int32(uint32(E&65280)>>(uint(al)%32)))<<1)+uint32(_consts[49])))
f=aW^E<<(uint(al)%32)
goto b
C:if h^-1+c==e{goto c
}
if e!=0{goto v
}
goto c
e:if c==h{goto n
}
S=h+1
if c<=S{goto c
}
e=0
D:aM=int32(*_u8(a,uint32(e+(d+S))))
if aM==125{goto C
}
T=e+1
if h^-1+c!=T{e=T
goto D
}
goto c
o:f=0
goto b
p:n=d
V=c&2147483646
x=U
E:y=1
aN=int32(*_u8(a,uint32(n+y)))
aO=int32(*_u8(a,uint32(n)))
W=65280
o=8
X=int32(*_u16(a,uint32((aO^int32(uint32(x&W)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[49])))
aP=int32(*_u16(a,uint32((aN^int32(uint32((X^x<<(uint(o)%32))&W)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[49])))
z=aP^X<<(uint(o)%32)
Y=2
Z=n+Y
aa=V-Y
if aa!=0{n=Z
V=aa
x=z
goto E
}
if c&1==0{f=z
goto b
}
ab=Z
A=z
goto q
z:f=0
goto b
A:p=d
ae=c&2147483646
B=ad
F:C=1
aS=int32(*_u8(a,uint32(p+C)))
aT=int32(*_u8(a,uint32(p)))
af=65280
q=8
ag=int32(*_u16(a,uint32((aT^int32(uint32(B&af)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[49])))
aU=int32(*_u16(a,uint32((aS^int32(uint32((ag^B<<(uint(q)%32))&af)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[49])))
D=aU^ag<<(uint(q)%32)
ah=2
ai=p+ah
aj=ae-ah
if aj!=0{p=ai
ae=aj
B=D
goto F
}
if c&1==0{f=D
goto b
}
ak=ai
E=D
goto B
w:f=0
goto b
x:F=am
ao=e&2147483646
G=an
G:H=1
aX=int32(*_u8(a,uint32(F+H)))
ap=65280
r=8
aq=int32(*_u16(a,uint32((aX^int32(uint32(G&ap)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[49])))
ar=2
I=F+ar
aY=int32(*_u8(a,uint32(I)))
aZ=int32(*_u16(a,uint32((int32(uint32((aq^G<<(uint(r)%32))&ap)>>(uint(r)%32))^aY)<<(uint(H)%32))+uint32(_consts[49])))
J=aZ^aq<<(uint(r)%32)
as=ao-ar
if as!=0{F=I
ao=as
G=J
goto G
}
if e&1==0{f=J
goto b
}
at=I
K=J
goto y
r:P=Fn13411(m,8929809,22)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if 2147483648<=P{goto H
}
if P<=0{goto I
}
L=base.I32_wrap_i64(P)
f: *_i32(a,uint32(b+32))=L
*_i32(a,uint32(b)+28)=2
*_i32(a,uint32(b)+24)=9175169
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=d
N=0
a6=Fn6514(m,N,N,b+44,9174659,8997804,b+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ay=N
az=a6
goto s
H:av=0
Fn10898(m,av,8,9467125,av)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
L=2147483647
goto f
I:aw=0
Fn10898(m,aw,8,8599835,aw)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
L=1440
goto f
J:bh= *_i32(a,uint32(b)+44)
Fn11415(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aA= -1
j=Fn6953(m,g,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if j==0{t=aA
goto d
}
bk= *_i32(a,uint32(g)+uint32(_consts[50]))
if bk!=0{goto K
}
s= *_i32(a,uint32(j)+16)
if s==0{goto L
}
O= *_i32(a,uint32(j)+8)
aB= *_i32(a,uint32(g))
bn= *_i32(a,uint32(aB)+120)
if bn==0{goto g
}
bo=Fn6597(m,aB,b+40,b+36,s,O)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{goto g
}
bq= *_i32(a,uint32(b)+36)
br= *_i32(a,uint32(b)+40)
aC=br
i=bq
aD=0
M:k=Fn11462(m,(i+28)&-8)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(k)+16)=i
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
aE=k+20
if i!=0{goto N
}
O: *_i32(a,uint32(l2))=k
bt=0
*_u8(a,uint32(i+aE))=uint8(bt)
if aD!=0{goto h
}
bu= *_i32(a,uint32(b)+40)
Fn11415(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
h:Fn6952(m,j,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
t=0
goto d
t:be= *_i32(a,uint32(g)+uint32(_consts[50]))
if be==0{goto J
}
goto u
K:Fn6952(m,j,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
t=aA
goto d
L:bm= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(l2))=bm
goto h
g: *_i32(a,uint32(b)+36)=O
*_i32(a,uint32(b)+40)=s
aC=s
i=O
aD=1
goto M
N:base.MemoryCopy(m,aE,aC,i)
goto O
}
func Fn7113(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,C,e,q,D,E,r,F,j,G,H,I,J int32
var K,L,N,O,d,k,P,f,l,Q,g,R,n,S,s,T int32
var t,U,V,h,o,i,W,X,c,Y,Z,aa,ab,u,v,ac int32
var ad,w,ae,af,ag,p,ah,x,ai,y,aj,ak,al,am,an int32
var ao int64
_=am
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=0{goto h
}
C= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(C-16))
if e==0{goto i
}
j= *_i32(a,uint32(e)+12)
G=int32(*_u8(a,uint32(j)))
if G==1{goto j
}
N= *_i32(a,uint32(e))
O= *_i32(a,uint32(j)+68)
d=O
k:k=int32(*_u8(a,uint32(d+24)))
if base.B2i32(2<=uint32(k-63))&base.B2i32(k!=164)==0{goto l
}
m:d=d+28
goto k
a:m.G0=b+16
return
h:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{goto a
}
b:return
i:q= *(*int32)(unsafe.Add(a,_consts[39]))
if q!=0{goto n
}
o:r=0
Fn13876(m,r,8521472,r)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
n:D= *_i32(a,uint32(q)+16)
E= *(*int32)(unsafe.Add(a,_consts[51]))
if D==E{goto a
}
goto o
c:al= *(*int32)(unsafe.Add(a,_consts[51]))
am=Fn11991(m,al,0,8881320,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
d:if n&255!=11{goto p
}
h= *_i32(a,uint32(b))
o=int32(*_u16(a,uint32(h)+8))
if o!=2{goto q
}
c=Fn11437(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(c)+16)=9
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
Z=0
*_u8(a,uint32(c)+29)=uint8(Z)
*_i32(a,uint32(l1))=c
ao= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(c)+20)=ao
aa=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
*_u8(a,uint32(c)+28)=uint8(aa)
e:p=262
f: *_i32(a,uint32(l1)+8)=p
ah=int32(*_u8(a,uint32(b)+9))
if ah==0{goto a
}
x= *_i32(a,uint32(b))
ai= *_i32(a,uint32(x))
y=ai-1
*_i32(a,uint32(x))=y
if y!=0{goto a
}
aj= *_i32(a,uint32(b))
Fn13802(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
j:H=int32(*_u8(a,uint32(j)+7))
if H&4!=0{goto c
}
I= *_i32(a,uint32(e)+8)
J=Fn11646(m,b,I)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J== -1{goto c
}
L=int32(*_u8(a,uint32(b)+8))
n=L
goto d
r:if k!=64{goto c
}
f= *_i32(a,uint32(d+8))
if f==0{goto c
}
l= *_i32(a,uint32(f))
Q= *_i32(a,uint32(f)+4)
g= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=Q
*_i32(a,uint32(b))=l
if g&65280==0{n=g
goto d
}
R= *_i32(a,uint32(l))
*_i32(a,uint32(l))=R+1
n=g
goto d
l:P= *_i32(a,uint32(d+4))
if P==N+1{goto r
}
goto m
p:S=int32(*_u8(a,uint32(b)+9))
if S==0{goto g
}
s= *_i32(a,uint32(b))
T= *_i32(a,uint32(s))
t=T-1
*_i32(a,uint32(s))=t
if t!=0{goto g
}
U= *_i32(a,uint32(b))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
g: *_i32(a,uint32(l1)+8)=1
goto a
s:ab= *_i32(a,uint32(h)+16)
u= *_i32(a,uint32(ab)+8)
v=20
ac= *_i32(a,uint32(u)+16)
ad= *_i32(a,uint32(h)+20)
w= *_i32(a,uint32(ad)+8)
ae= *_i32(a,uint32(w)+16)
af=Fn13786(m,u+v,ac,9362338,2,w+v,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l1))=af
goto e
q:if o==517{goto s
}
if o!=65{p=1
goto f
}
i= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1))=i
W=int32(*_u8(a,uint32(i)+4))
if W&64!=0{p=6
goto f
}
X= *_i32(a,uint32(i))
*_i32(a,uint32(i))=X+1
goto e
}
func Fn7435(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var z,aj,ak,al,b,A,B,am,q,C,an,r,D,ao,s,c int32
var E,F,G,H,I,ap,aq,ar,as,at,l,au,av,aw,ax,ay int32
var az,J,g,d,aA,K,aB,t,n,L,N,O,P,Q,R,u int32
var h,v,i,S,w,T,U,o,p,V,W,aC,aD,aE,X,aF int32
var j,aG,Y,aH,x,Z,aI,aJ,aK,aL,aM,aN,k,f,aO,aa int32
var aP,ab,aQ,ac,aR,ad,aS,ae,af,e,ag,ah,aT,aU,aV,aW int32
var y int32
var ai,aX,aY,aZ,a0 int64
_,_,_,_,_=ao,ay,aG,aJ,aW
z=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto h
}
al=m.G0
b=al-4272
m.G0=b
A=0
base.MemoryFill(m,b+4128,A,int32(144))
B=l0+20
am=m.G0
q=am-16
m.G0=q
C=Fn14097(m,B,q+12,28254700,28254704,1)
a=m.M
if C== -1{goto i
}
an= *(*int32)(unsafe.Add(a,_consts[54]))
r=Fn37757(m,C,an,67117060)
a=m.M
if r== -1{s=A
goto e
}
D=Fn14072(m,r)
a=m.M
if D!=0{s=D
goto e
}
ao=Fn14042(m,r)
a=m.M
s=0
e:c=s
j:m.G0=q+16
if c==0{goto k
}
l= *_i32(a,uint32(l0)+16)
if 4096<=uint32(l){goto l
}
if l!=0{goto m
}
n:az=47
*_u8(a,uint32(b+32+l))=uint8(az)
J=Fn37726(m,c)
a=m.M
if J!=0{goto o
}
ah=z
p:aT= *_i32(a,uint32(c))
aU= *_i32(a,uint32(c)+16)
Fn38023(m,aU)
a=m.M
aV= *_i32(a,uint32(c)+32)
Fn38023(m,aV)
a=m.M
Fn38023(m,c)
a=m.M
aW=Fn14042(m,aT)
a=m.M
y=ah
f:m.G0=b+4272
return y
h:base.Wasm_trap_unreachable()
for{}
i: *(*int32)(unsafe.Add(a,_consts[7]))=44
c=0
goto j
k:E= *(*int32)(unsafe.Add(a,_consts[7]))
F= *(*int32)(unsafe.Add(a,_consts[55]))
if F==0{goto q
}
H=F
r:if uint32(E)<=76{goto s
}
I=0
t:ap=int32(*_u16(a,uint32(I<<1)+uint32(_consts[56])))
aq= *_i32(a,uint32(H)+20)
ar=Fn37851(m,ap+26781896,aq)
a=m.M
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=ar
as= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(b)+8)=as
Fn10898(m,0,8,9536539,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
y= -1
goto f
q:G=28255024
*(*int32)(unsafe.Add(a,_consts[55]))=G
H=G
goto r
s:I=E
goto t
b:return 0
l: *_i32(a,uint32(b)+16)=l0
Fn10898(m,0,8,8841731,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av= *_i32(a,uint32(c))
aw= *_i32(a,uint32(c)+16)
Fn38023(m,aw)
a=m.M
ax= *_i32(a,uint32(c)+32)
Fn38023(m,ax)
a=m.M
Fn38023(m,c)
a=m.M
ay=Fn14042(m,av)
a=m.M
y= -1
goto f
m:base.MemoryCopy(m,b+32,B,l)
goto n
o:g=J
d=z
u:aA=int32(*_u8(a,uint32(g)+9))
if aA!=46{goto g
}
K=int32(*_u8(a,uint32(g)+10))
if K==0{e=d
goto a
}
if K!=46{goto g
}
aB=int32(*_u8(a,uint32(g)+11))
if aB==0{e=d
goto a
}
g:t=g+9
n=Fn37997(m,t)
a=m.M
L=n+1
N= *_i32(a,uint32(l0)+16)
if 4095<uint32(L+N){e=d
goto a
}
O=b+N+33
if n!=0{goto v
}
w:P=0
*_u8(a,uint32(n+O))=uint8(P)
if l2==P{goto x
}
aK=Fn14104(m,b+32,b+4128)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK!=0{e=d
goto a
}
aM= *_i32(a,uint32(b)+uint32(_consts[57]))
if aM&61440!=16384{e=d
goto a
}
aN= *_i32(a,uint32(l0)+16)
k=L+aN
f=Fn11462(m,(k+28)&-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
aa=f+20
if k!=0{goto y
}
z:aP=0
*_u8(a,uint32(k+aa))=uint8(aP)
ab=Fn7435(m,f,l1,l2-1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
ac= *_i32(a,uint32(f)+4)
if ac&64!=0{goto c
}
aR= *_i32(a,uint32(f))
ad=aR-1
*_i32(a,uint32(f))=ad
if ad!=0{goto c
}
if ac&128!=0{goto A
}
Fn11415(m,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
c:ae=0
if ae<ab{goto B
}
af=ae
C:e=af+d
a:ag=Fn37726(m,c)
a=m.M
if ag!=0{g=ag
d=e
goto u
}
ah=e
goto p
v:base.MemoryCopy(m,O,t,n)
goto w
x:Q=9155316
R=int32(*_u8(a,uint32(t)))
if R==0{goto D
}
u=g+10
h=Q
v=4
i=R
E:S=int32(*_u8(a,uint32(h)))
if i!=S{o=h
p=i
goto d
}
if S==0{o=h
p=i
goto d
}
if v==0{o=h
p=i
goto d
}
w=1
T=h+w
U=int32(*_u8(a,uint32(u)))
if U!=0{u=u+w
h=T
v=v-w
i=U
goto E
}
o=T
p=0
d:V=o
W=p
F:aC=int32(*_u8(a,uint32(V)))
if W-aC!=0{e=d
goto a
}
aD=Fn14104(m,b+32,b+4128)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD!=0{e=d
goto a
}
X=b+24
aF=m.G0
j=aF-16
m.G0=j
*_i64(a,uint32(j)+8)=0
ai=1000000000
aG=Fn37745(m,0,ai,j+8)
a=m.M
aX= *_i64(a,uint32(j)+8)
aY=base.I64_div_u_s(aX,ai)
if X!=0{goto G
}
H:m.G0=j+16
aZ= *_i64(a,uint32(b)+24)
a0= *_i64(a,uint32(b)+uint32(_consts[58]))
if aZ-a0<=l1{e=d
goto a
}
Y=1
aH=m.G0
x=aH-16
m.G0=x
Z=Fn14097(m,b+32,x+12,28254700,28254704,Y)
a=m.M
if Z== -1{goto I
}
aI= *(*int32)(unsafe.Add(a,_consts[54]))
aJ=Fn37760(m,Z,aI)
a=m.M
J:m.G0=x+16
e=d+Y
goto a
D:V=Q
W=0
goto F
G: *_i64(a,uint32(X))=aY
goto H
I: *(*int32)(unsafe.Add(a,_consts[7]))=44
goto J
y:base.MemoryCopy(m,aa,b+32,k)
goto z
A:Fn38023(m,f)
a=m.M
goto c
B:af=ab
goto C
}
func Fn7476(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,J,K,c,b,e,L,N,O,P,Q,q,g,r,s,i int32
var R,t,u,v,S,w,j,x,T,y,U,z,V,W,f,A int32
var X,B,C,D,k,Y,E,Z,h,aa,ab,l,ac,d,ad,n int32
var ae,af,ag,ah,F,ai,aj,ak,al,am,G,an,ao,H,ap,o int32
var aq,ar,as,I,at,au int32
_=ag
p=0
J=m.G0
K=m.G4
if J-K<65536{goto h
}
c=m.G0
b=c+ -64
m.G0=b
e=0
*_i32(a,uint32(b)+56)=e
*_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+36)=e
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -12
*_i32(a,uint32(c+-44))=c+ -24
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -16
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -20
N=Fn11538(m,L,9600326,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto b
}
P= *_i32(a,uint32(b)+48)
if P==0{goto i
}
q= *_i32(a,uint32(l0)+16)
g=q-72
r= *_i32(a,uint32(g))
if r!=0{goto j
}
k:i=0
Fn13876(m,i,9022258,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
t=i
l:u= *_i32(a,uint32(q-44))
switch u{case 0:f=t
goto d
default:case 3:goto m
}
w= *_i32(a,uint32(g))
if w!=0{goto n
}
o:x=0
Fn13876(m,x,9022258,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
p:A=0
Fn10898(m,A,2,8967492,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:Fn11516(m,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
j:s= *_i32(a,uint32(r))
if s!=0{t=s
goto l
}
goto k
q:B= *_i32(a,uint32(f)+32)
if B==0{goto c
}
C= *_i32(a,uint32(B))
if C==0{goto c
}
D= *_i32(a,uint32(C)+8)
if D==0{goto c
}
k= *_i32(a,uint32(D)+4)
if k==0{goto c
}
Y= *_i32(a,uint32(k)+8)
E=Y+1
if E==0{goto c
}
*_i32(a,uint32(k)+8)=E
c:Z= *_i32(a,uint32(b)+60)
h=Fn15347(m,Z,c+-28)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+60)
if h!=0{goto r
}
l=ab
s:ac= *_i32(a,uint32(b)+56)
d=Fn15393(m,f,0,l,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
n= *_i32(a,uint32(b)+52)
if n==0{goto e
}
ae= *_i32(a,uint32(b)+40)
if ae==0{goto t
}
F=Fn15434(m,f,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if F!=0{goto u
}
aj= *_i32(a,uint32(b)+52)
ak= *_i32(a,uint32(b)+36)
al=Fn15353(m,d,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
G=al
v: *_i32(a,uint32(d)+36)=G
e:an= *_i32(a,uint32(b)+36)
ao= *_i32(a,uint32(b)+52)
if an|ao==0{o=p
goto f
}
H= *_i32(a,uint32(d)+36)
if H==0{o=p
goto f
}
ap= *_i32(a,uint32(H)+12)
o=ap
f:Fn7465(m,g,d,l1,0,l,o,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if h!=0{goto w
}
g:I= *_i32(a,uint32(b)+36)
if I==0{goto b
}
at= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[at].(func(*base.Module,int32))(m,I)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
d:if f!=0{goto q
}
goto p
m:v=0
Fn10898(m,v,2,8584404,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
x:y=1
if uint32(u-y)<=uint32(y){goto y
}
z=j
z:V=Fn7461(m,g,z,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=V
goto d
n:j= *_i32(a,uint32(w))
if j!=0{goto x
}
goto o
y:U= *_i32(a,uint32(j)+12)
z=U
goto z
r:l=h
goto s
t: *_i32(a,uint32(d)+36)=0
af= *_i32(a,uint32(b)+36)
ag=Fn15353(m,d,n,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
u:G=F
goto v
w:ar= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ar].(func(*base.Module,int32))(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto g
goto g
}
func Fn7584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ak,d,h,al,C,am,an,D,ao,E,ap,F,G,i,aq,H int32
var x,j,ar,I,as,at,J,au,av,K,aw,L,ax,N,O,k int32
var ay,P,y,l,az,Q,aA,n,e,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,f,aK,aL,R,aM,aN,z,aO,aP,aQ,S,aR,aS,T int32
var aT,U,aU,V,W,o,aV,X,A,p,aW,Y,aX,aY,Z,aZ int32
var a0,aa,a1,ab,a2,ac,ad,q,a3,ae,B,r,a4,af,a5,s int32
var a6,a7,a8,a9,ag,ah,ba,bb,bc,bd,ai,be,c,bf,bg,bh int32
var bi,bj,bk,bl,bm,g,bn,bo,aj,bp,b int32
var t,bq,br,u,bs,bt,v,bu,bv,w,bw,bx int64
_,_,_,_,_,_=al,at,aI,aQ,aY,bl
ak=m.G0
d=ak-16
m.G0=d
h= *_i32(a,uint32(l0)+16)
if h==0{goto t
}
aN= *_i32(a,uint32(h))
switch aN{case 0:goto u
case 1,2:goto v
case 3,4,5:goto w
default:}
ai=0
Fn13870(m,1,8650160,ai)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=ai
c:if l2!=1{b=c
goto b
}
bf= *_i32(a,uint32(l0)+4)
bg= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=0
Fn7537(m,c,bg,bf,d+8)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(d)+8)
bj=Fn7534(m,c,8991167)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn15420(m,c,bj,8922776,bi+20)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
g= *_i32(a,uint32(d)+8)
if g==0{b=c
goto b
}
bn=int32(*_u8(a,uint32(g)+4))
if bn&64!=0{b=c
goto b
}
bo= *_i32(a,uint32(g))
aj=bo-1
*_i32(a,uint32(g))=aj
if aj!=0{b=c
goto b
}
Fn11415(m,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
b=c
b:m.G0=d+16
return b
t:if l1!=0{goto x
}
at=27997584
u=1
J=0
au=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if au&4!=0{goto y
}
L= *(*int32)(unsafe.Add(a,_consts[61]))
ax= *(*int32)(unsafe.Add(a,_consts[62]))
N= *_i32(a,uint32(L+(ax|base.I32_wrap_i64(u))<<2))
if N== -1{y=J
goto d
}
O=N
z:k=O+L
bt= *_i64(a,uint32(k)+16)
if bt!=u{goto j
}
ay= *_i32(a,uint32(k)+24)
if ay!=0{goto j
}
l=k
k:if l!=0{goto A
}
Q=0
Fn13870(m,1,8857045,Q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
n=Q
e:e=Fn7531(m,n,l1,l2,l3,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if l2!=1{b=e
goto b
}
aC= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=0
Fn7537(m,e,aD,aC,d+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(d)+8)
aG=Fn7534(m,e,8991167)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn15420(m,e,aG,8922776,aF+20)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f= *_i32(a,uint32(d)+8)
if f==0{b=e
goto b
}
aK=int32(*_u8(a,uint32(f)+4))
if aK&64!=0{b=e
goto b
}
aL= *_i32(a,uint32(f))
R=aL-1
*_i32(a,uint32(f))=R
if R!=0{b=e
goto b
}
Fn11415(m,f)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b=e
goto b
x:al=27997584
t=int64(*_u8(a,uint32(l1)+8))
C=0
am=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if am&4!=0{goto B
}
E= *(*int32)(unsafe.Add(a,_consts[61]))
ap= *(*int32)(unsafe.Add(a,_consts[62]))
F= *_i32(a,uint32(E+(ap|base.I32_wrap_i64(t))<<2))
if F== -1{x=C
goto f
}
G=F
C:i=G+E
br= *_i64(a,uint32(i)+16)
if br!=t{goto l
}
aq= *_i32(a,uint32(i)+24)
if aq!=0{goto l
}
j=i
m:if j!=0{goto D
}
I=0
Fn13870(m,1,8857045,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
n=I
goto e
f:j=x
goto m
B:bq=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(t)<uint64(bq){goto E
}
F:j=0
goto m
E:an= *(*int32)(unsafe.Add(a,_consts[61]))
D=an+base.I32_wrap_i64(t)<<4
ao=int32(*_u8(a,uint32(D)+8))
if ao!=0{x=D
goto f
}
goto F
G:x=C
goto f
l:H= *_i32(a,uint32(i)+12)
if H!= -1{G=H
goto C
}
goto G
D:ar= *_i32(a,uint32(j))
n=ar
goto e
a:return 0
d:l=y
goto k
y:bs=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(u)<uint64(bs){goto H
}
I:l=0
goto k
H:av= *(*int32)(unsafe.Add(a,_consts[61]))
K=av+base.I32_wrap_i64(u)<<4
aw=int32(*_u8(a,uint32(K)+8))
if aw!=0{y=K
goto d
}
goto I
J:y=J
goto d
j:P= *_i32(a,uint32(k)+12)
if P!= -1{O=P
goto z
}
goto J
A:az= *_i32(a,uint32(l))
n=az
goto e
w:ag= *_i32(a,uint32(h)+28)
if ag==0{goto n
}
ah= *_i32(a,uint32(ag))
if base.B2i32(ah!=300)&base.B2i32(ah!=7)!=0{goto n
}
ba=Fn7575(m,l0,l1,l2,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b=ba
goto b
v:a8=Fn7572(m,l0,l1,l2,l3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=a8
goto c
u:z= *_i32(a,uint32(h)+28)
if z==0{goto o
}
if l0==z{goto o
}
aO=Fn7531(m,z,l1,l2,l3,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=aO
goto c
o:if l1!=0{goto K
}
aY=27997584
w=1
Z=0
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if aZ&4!=0{goto L
}
ab= *(*int32)(unsafe.Add(a,_consts[61]))
a2= *(*int32)(unsafe.Add(a,_consts[62]))
ac= *_i32(a,uint32(ab+(a2|base.I32_wrap_i64(w))<<2))
if ac== -1{B=Z
goto g
}
ad=ac
M:q=ad+ab
bx= *_i64(a,uint32(q)+16)
if bx!=w{goto p
}
a3= *_i32(a,uint32(q)+24)
if a3!=0{goto p
}
r=q
q:if r!=0{goto N
}
af=0
Fn13870(m,1,8857045,af)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
s=af
h:a6=Fn7531(m,s,l1,l2,l3,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=a6
goto c
K:aQ=27997584
v=int64(*_u8(a,uint32(l1)+8))
S=0
aR=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if aR&4!=0{goto O
}
U= *(*int32)(unsafe.Add(a,_consts[61]))
aU= *(*int32)(unsafe.Add(a,_consts[62]))
V= *_i32(a,uint32(U+(aU|base.I32_wrap_i64(v))<<2))
if V== -1{A=S
goto i
}
W=V
P:o=W+U
bv= *_i64(a,uint32(o)+16)
if bv!=v{goto r
}
aV= *_i32(a,uint32(o)+24)
if aV!=0{goto r
}
p=o
s:if p!=0{goto Q
}
Y=0
Fn13870(m,1,8857045,Y)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
s=Y
goto h
i:p=A
goto s
O:bu=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(v)<uint64(bu){goto R
}
S:p=0
goto s
R:aS= *(*int32)(unsafe.Add(a,_consts[61]))
T=aS+base.I32_wrap_i64(v)<<4
aT=int32(*_u8(a,uint32(T)+8))
if aT!=0{A=T
goto i
}
goto S
T:A=S
goto i
r:X= *_i32(a,uint32(o)+12)
if X!= -1{W=X
goto P
}
goto T
Q:aW= *_i32(a,uint32(p))
s=aW
goto h
g:r=B
goto q
L:bw=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(w)<uint64(bw){goto U
}
V:r=0
goto q
U:a0= *(*int32)(unsafe.Add(a,_consts[61]))
aa=a0+base.I32_wrap_i64(w)<<4
a1=int32(*_u8(a,uint32(aa)+8))
if a1!=0{B=aa
goto g
}
goto V
W:B=Z
goto g
p:ae= *_i32(a,uint32(q)+12)
if ae!= -1{ad=ae
goto M
}
goto W
N:a4= *_i32(a,uint32(r))
s=a4
goto h
n:bc=Fn7551(m,l0,l1,l2,l3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
b=bc
goto b
}
func Fn7722(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,c,s,P,t,u,Q,b,v,R,S,T,U,w,V,x int32
var y,n,W,d,z,X,Y,Z,e,aa,ab,A,ac,ad,h,o int32
var B,ae,C,D,p,af,ag,q,r,ah,ai,aj,ak,al,E,F int32
var G,g,am,H,i,an,I,J,f,K,j,k,ao,L,ap,N int32
var O int32
l= *_i32(a,uint32(l1)+8)
c=Fn37997(m,l)
a=m.M
if l0!=0{goto h
}
H=l
i:i=Fn11462(m,(c+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
*_i32(a,uint32(i)+16)=c
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
I=i+20
if c!=0{goto j
}
k:J=0
*_u8(a,uint32(I+c))=uint8(J)
N=i
O=J
l: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=N
return O
b:K= *_i32(a,uint32(f))
j=Fn37997(m,K)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
L=k+20
if j!=0{goto m
}
n:ap=0
*_u8(a,uint32(L+j))=uint8(ap)
N=k
O=f
goto l
h:s=Fn13250(m,l0,l,c)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
if s==0{goto o
}
b=s
p:v= *_i32(a,uint32(b)+20)
if v==0{f=b
goto b
}
R= *_i32(a,uint32(v)+8)
if R!=1{f=b
goto b
}
S= *_i32(a,uint32(b)+24)
T= *_i32(a,uint32(S)+4)
if T!=2{f=b
goto b
}
U= *_i32(a,uint32(l1)+12)
if U!=0{goto e
}
w= *_i32(a,uint32(b)+12)
if w==0{f=b
goto b
}
V= *_i32(a,uint32(w)+24)
if V==0{f=b
goto b
}
e:if l0==0{goto f
}
x= *_i32(a,uint32(l0)+20)
if x==0{goto f
}
y= *_i32(a,uint32(l0)+16)
n=y
q:W=int32(*_u8(a,uint32(n)+8))
if W==0{goto a
}
d= *_i32(a,uint32(n))
z= *_i32(a,uint32(d)+20)
if z==0{goto a
}
X= *_i32(a,uint32(z)+8)
if X!=1{goto a
}
Y= *_i32(a,uint32(d)+24)
Z= *_i32(a,uint32(Y)+4)
if Z!=2{goto a
}
e= *_i32(a,uint32(d)+12)
if l1==0{goto r
}
if e==0{goto a
}
ab= *_i32(a,uint32(e)+24)
if ab==0{goto a
}
A= *_i32(a,uint32(e)+20)
if A==0{g=d
goto d
}
ac= *_i32(a,uint32(e)+8)
ad= *_i32(a,uint32(e)+16)
h=l1
o=ad
B=A
s:ae=int32(*_u8(a,uint32(o+8)))
if ae!=0{goto t
}
E=h
u:F=B-1
if F!=0{h=E
o=o+(32-ac<<2&16)
B=F
goto s
}
g=d
d:if g!=0{f=g
goto b
}
am= *_i32(a,uint32(l1)+8)
H=am
goto i
c:return 0
o:t= *_i32(a,uint32(l0)+72)
if t==0{goto e
}
u=Fn13250(m,t,l,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
if u==0{goto e
}
b=u
goto p
f:g=0
goto d
a:G=n+32
if G!=y+x<<5{n=G
goto q
}
goto f
r:if e==0{g=d
goto d
}
aa= *_i32(a,uint32(e)+24)
if aa!=0{goto a
}
g=d
goto d
t:C= *_i32(a,uint32(h)+8)
D= *_i32(a,uint32(o))
p= *_i32(a,uint32(D)+4)
if p!=0{goto v
}
aj= *_i32(a,uint32(D)+12)
ak=Fn37990(m,aj,C)
a=m.M
if ak!=0{goto a
}
g:al= *_i32(a,uint32(h)+24)
E=al
goto u
w:if q!=r{goto a
}
goto g
v:af= *_i32(a,uint32(p)+8)
ag=Fn37990(m,af,C)
a=m.M
if ag!=0{goto a
}
q= *_i32(a,uint32(h)+36)
r= *_i32(a,uint32(p)+12)
if r==0{goto w
}
if q==0{goto a
}
ah= *_i32(a,uint32(q)+8)
ai=Fn37990(m,r,ah)
a=m.M
if ai==0{goto g
}
goto a
j:base.MemoryCopy(m,I,H,c)
goto k
m:base.MemoryCopy(m,L,K,j)
goto n
}
func Fn7723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,C,af,ag,i,t,D,ah,ai,aj,ak,al,E,u int32
var F,v,am,w,G,an,ao,j,k,H,ap,I,J,aq,K,ar int32
var as,at,L,N,x,y,O,au,b,P,Q,av,aw,ax,R,ay int32
var az,aA,aB,g,aC,l,c,aD,h,S,aE,aF,T,aG,U,aH int32
var V,W,n,aI,X,z,o,aJ,aK,Y,aL,aM,p,Z,aa,A int32
var ab,aN,ac,aO,aP,ad,B,ae,aQ,q,r int32
var s,aR,aS int64
d=0
if l1==d{x=d
goto c
}
e= *_i32(a,uint32(l1)+12)
if e==0{goto k
}
f= *_i32(a,uint32(e)+24)
C= *_i32(a,uint32(e)+20)
if C==0{x=f
goto c
}
af= *_i32(a,uint32(e)+8)
ag= *_i32(a,uint32(e)+16)
i=ag
t=d
D=C
l:ah=int32(*_u8(a,uint32(i+8)))
if ah!=0{goto m
}
u=t
n:F=D-1
if F!=0{i=i+(32-af<<2&16)
t=u
D=F
goto l
}
if u==0{x=f
goto c
}
v=Fn11465(m,f,16,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(w)+20)
if G==0{q=f
r=v
goto d
}
an= *_i32(a,uint32(w)+8)
ao= *_i32(a,uint32(w)+16)
j=ao
k=0
H=G
o:ap=int32(*_u8(a,uint32(j+8)))
if ap!=0{goto p
}
L=k
q:N=H-1
if N!=0{j=j+(32-an<<2&16)
k=L
H=N
goto o
}
q=f
r=v
d: *_i32(a,uint32(l2))=q
*_i32(a,uint32(l3))=r
k:return
c:if l0==0{goto r
}
y=l0
O=0
s:au= *_i32(a,uint32(y)+4)
b=O+base.B2i32(au==1)
P= *_i32(a,uint32(y)+24)
if P!=0{y=P
O=b
goto s
}
if l1==0{goto g
}
if b!=1{goto g
}
Q= *_i32(a,uint32(l1)+20)
if Q==0{goto b
}
av= *_i32(a,uint32(Q)+8)
if av!=1{goto b
}
aw= *_i32(a,uint32(l1)+24)
ax= *_i32(a,uint32(aw)+4)
if ax!=2{goto b
}
R= *_i32(a,uint32(l1)+12)
if R!=0{goto t
}
u:az= *_i32(a,uint32(l0)+8)
aA= *_i32(a,uint32(l1))
aB=Fn37990(m,az,aA)
a=m.M
if aB!=0{goto b
}
e:q=0
r=d
goto d
m:ai= *_i32(a,uint32(i))
aj= *_i32(a,uint32(ai)+12)
ak=Fn7689(m,l0,aj,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto v
}
E=t
w:u=E
goto n
a:return
v:E=1
goto w
p:I=v+k<<4
J= *_i32(a,uint32(j))
aq= *_i32(a,uint32(J)+12)
K=Fn7689(m,l0,aq,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if K==0{goto x
}
as= *_i32(a,uint32(J)+8)
Fn7547(m,I,as,K)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y:L=k+1
goto q
x: *_i32(a,uint32(I)+8)=1
goto y
h:if uint32(B)<=uint32(ad){q=B
r=ae
goto d
}
Fn7721(m,8493748,8659703)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:ad=0
B=x
ae=d
goto h
b:g=Fn11476(m,b,16,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if g==0{goto e
}
l=l0
c=0
z:aD= *_i32(a,uint32(l)+4)
if aD==1{goto A
}
p=c
B:Z= *_i32(a,uint32(l)+24)
if uint32(p)<uint32(b){goto C
}
aa=0
D:if aa!=0{l=Z
c=p
goto z
}
ad=p
B=b
ae=g
goto h
g:if b==0{goto e
}
goto b
t:ay= *_i32(a,uint32(R)+24)
if ay!=0{goto b
}
goto u
E:Fn7721(m,8493748,8659856)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
F:A=g
ab=c+1
G:Fn13803(m,A)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
ac=ab-1
if ac!=0{A=A+16
ab=ac
goto G
}
Fn11415(m,g)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto e
A:if l1!=0{goto H
}
Y=0
I:Fn7547(m,g+c<<4,Y,l)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[64]))
if aM!=0{goto F
}
p=c+1
goto B
H:h= *_i32(a,uint32(l1)+12)
s=base.I64_extend_i32_u(c)
S=0
aE=int32(*_u8(a,uint32(h)+8))
if aE&4!=0{goto J
}
U= *_i32(a,uint32(h)+16)
aH= *_i32(a,uint32(h)+12)
V= *_i32(a,uint32(U+(aH|base.I32_wrap_i64(s))<<2))
if V== -1{z=S
goto f
}
W=V
K:n=W+U
aS= *_i64(a,uint32(n)+16)
if aS!=s{goto i
}
aI= *_i32(a,uint32(n)+24)
if aI!=0{goto i
}
o=n
j:if o==0{goto E
}
aJ= *_i32(a,uint32(o))
aK= *_i32(a,uint32(aJ)+8)
Y=aK
goto I
f:o=z
goto j
J:aR=int64(*_u32(a,uint32(h)+20))
if uint64(s)<uint64(aR){goto L
}
M:o=0
goto j
L:aF= *_i32(a,uint32(h)+16)
T=aF+base.I32_wrap_i64(s)<<4
aG=int32(*_u8(a,uint32(T)+8))
if aG!=0{z=T
goto f
}
goto M
N:z=S
goto f
i:X= *_i32(a,uint32(n)+12)
if X!= -1{W=X
goto K
}
goto N
C:aa=Z
goto D
}
func Fn8674(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,Z,b,B,aa,p,q,ab,r,ac,C,ad,ae,D,E,F int32
var G,H,af,f,ag,ah,s,I,g,ai,J,aj,ak,al,t,K int32
var am,L,c,h,N,O,an,ao,P,i,Q,ap,aq,ar,as,at int32
var au,av,aw,R,ax,ay,az,aA,aB,aC,aD,d,aE,e,u,aF int32
var v,aG,S,aH,w,x,T,j,k,l,n,aI int32
var aJ,y,z,U,aK,o,aL,V,W,aM,X,Y int64
_=av
A=0
Z=m.G0
b=Z-32
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto i
}
p=l0+48
q=9
ab=int32(*_u8(a,uint32(l0)+56))
if ab!=7{goto j
}
r=l0- -64
ac=int32(*_u8(a,uint32(l0)+72))
if ac==4{goto k
}
C=2
ad=Fn11526(m,r,b+24,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto e
}
j=0
k=r
l=q
n=C
c:Fn11503(m,l,n,0,j,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:m.G0=b+32
return
i:Fn11502(m,2,3)
a=m.M
aa=m.ExcPending
if aa==0{j=0
k=A
l=1
n=A
goto c
}
a:return
j:j=6
k=p
l=q
n=1
goto c
e:if B==2{f=0
goto d
}
D=int32(*_u8(a,uint32(l0)+88))
if D==3{f=1
goto d
}
E=2
if D!=E{goto l
}
f=0
d:y= *_i64(a,uint32(b)+24)
if y<=0{goto m
}
ah= *_i32(a,uint32(p))
s= *_i32(a,uint32(ah)+24)
z=base.I64_extend_i32_s(s)
if z<y{goto n
}
U=y
o:I=1
aK=base.I64_div_s(base.I64_extend_i32_s(s-I),U)
g=Fn13258(m,base.I32_wrap_i64(aK)+I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if g==0{goto p
}
J=1
aj=Fn13262(m,g,J,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto q
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
t= *_i32(a,uint32(p))
K= *_i32(a,uint32(t)+20)
if K==0{goto b
}
am= *_i32(a,uint32(t)+16)
L=0
c=am
o=0
h=L
N=L
O=K
r:an=int32(*_u8(a,uint32(t)+8))
if an&4!=0{goto s
}
ao= *_i32(a,uint32(c)+24)
aL= *_i64(a,uint32(c)+16)
P=h
i=ao
V=aL
Q=c+32
t:ap=int32(*_u8(a,uint32(c)+8))
if ap!=0{goto u
}
Y=o
v:T=O-1
if T!=0{c=Q
o=Y
h=P
N=i
O=T
goto r
}
goto b
k:aJ= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=aJ
goto e
l:F=3
G=l0+80
H=Fn11523(m,G,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if H==2{j=E
k=G
l=q
n=F
goto c
}
f=base.B2i32(H!=0)
goto d
m:Fn11511(m,2,9435437,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
n:if s!=0{*_i64(a,uint32(b)+24)=z
U=z
goto o
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
p: *_i32(a,uint32(l1)+8)=1
goto b
q:Fn11415(m,g)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
s:P=h+1
i=N
V=base.I64_extend_i32_u(h)
Q=c+16
goto t
u:if o==0{goto w
}
x:if f!=0{goto y
}
aB= *_i32(a,uint32(b)+8)
aC=Fn13301(m,aB,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d=aC
f:aE=int32(*_u8(a,uint32(d)+9))
if aE==0{goto g
}
e= *_i32(a,uint32(d))
u= *_i32(a,uint32(e))
aF=int32(*_u8(a,uint32(d)+8))
if aF!=10{goto z
}
if u!=1{goto A
}
v= *_i32(a,uint32(e)+8)
aG= *_i32(a,uint32(e)+12)
S= *_i32(a,uint32(e)+16)
*_i32(a,uint32(d)+8)=S
*_i32(a,uint32(d)+4)=aG
*_i32(a,uint32(d))=v
if S&65280==0{goto g
}
aH= *_i32(a,uint32(v))
w=aH
x=v
h: *_i32(a,uint32(x))=w+1
g:W=o+1
aM= *_i64(a,uint32(b)+24)
if W!=aM{goto B
}
X=0
C:Y=X
goto v
w:aq= *(*int32)(unsafe.Add(a,_consts[64]))
if aq!=0{goto b
}
ar= *_i32(a,uint32(b)+24)
as=Fn13257(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=as
au= *_i32(a,uint32(l1))
av=Fn13301(m,au,b+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto x
y:R= *_i32(a,uint32(b)+8)
if i!=0{goto D
}
az=Fn13300(m,R,V,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=az
goto f
D:ax=Fn13285(m,R,i,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=ax
goto f
z:w=u
x=e
goto h
A:w=u
x=e
goto h
B:X=W
goto C
}
func Fn8989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,P,f,Q,R,o,s,S,t,T,U,g,V,W,X,Y int32
var u,v,w,x,y,j,Z,z,aa,ab,p,k,l,b,A,ac int32
var B,ad,C,ae,D,af,ag,E,F,G,ah,H,ai,I,J,K int32
var aj,L,ak,al,am,an,ao,ap,aq,ar,as,at,au,d,N,h int32
var i,O,q,r,av,n,aw,ax,e int32
c=0
P=m.G0
f=P-16
m.G0=f
Q=Fn11211(m,l0,f+12,4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=4{e=c
goto c
}
if l1!=0{goto g
}
S= *_i32(a,uint32(f)+12)
t=S
h:T=Fn11225(m,l0,base.I64_extend_i32_u(t-8),1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{e=c
goto c
}
g=Fn11434(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11211(m,l0,g,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=2{goto i
}
u=0
v=int32(*_u8(a,uint32(g+base.B2i32(l1!=u))))
w=int32(*_u8(a,uint32(g+base.B2i32(l1==u))))
x=v|w<<8
y=x*12
j=Fn11463(m,g,y+6)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z=y+4
aa=Fn11211(m,l0,j+2,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==z{goto j
}
Fn11415(m,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=c
c:m.G0=f+16
return e
a:return 0
g:o= *_i32(a,uint32(f)+12)
s=8
t=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(o,s)
goto h
i:Fn11415(m,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=c
goto c
j:if x!=0{goto k
}
q=c
r=c
l:Fn11415(m,j)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if q==0{e=c
goto c
}
if r==0{e=c
goto c
}
n=Fn11470(m,1,24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i64(a,uint32(n)+16)=0
*_i32(a,uint32(n))=q
*_i32(a,uint32(n)+4)=r
e=n
goto c
k:p=0
k=c
l=c
m:b=p+j
if l1!=0{goto n
}
A=3
o:ac=int32(*_u8(a,uint32(b+A)))
if l1!=0{goto p
}
B=2
q:ad=int32(*_u8(a,uint32(b+B)))
if l1!=0{goto r
}
C=4
s:ae=int32(*_u8(a,uint32(b+C)))
if l1!=0{goto t
}
D=5
u:af=int32(*_u8(a,uint32(b+D)))
switch ae|af<<8-1{case 0,5:goto v
default:h=k
i=l
case 2:goto w
case 3:goto x
case 7:goto y
case 8:goto z
}
d:O=p+12
if w*3072+v*12!=O{p=O
k=h
l=i
goto m
}
q=h
r=i
goto l
n:A=2
goto o
p:B=3
goto q
b:N=(ac<<8|ad)&65535
switch N-256{case 0:goto e
case 1:goto f
default:}
switch N-40962{case 0:goto e
case 1:goto f
default:h=k
i=l
goto d
}
z:if l1!=0{goto A
}
au= *_i32(a,uint32(b+10))
d=au
goto b
x:if l1!=0{goto B
}
ap= *_i32(a,uint32(b+10))
d=ap
goto b
y:I=b+10
J=b+11
if l1!=0{goto C
}
K=J
D:aj=int32(*_u8(a,uint32(K)))
if l1!=0{goto E
}
L=I
F:ak=int32(*_u8(a,uint32(L)))
d=base.I32_extend16_s(aj<<8|ak)
goto b
w:E=b+10
F=b+11
if l1!=0{goto G
}
G=F
H:ah=int32(*_u8(a,uint32(G)))
if l1!=0{goto I
}
H=E
J:ai=int32(*_u8(a,uint32(H)))
d=ah<<8|ai
goto b
v:ag=int32(*_u8(a,uint32(b+10)))
d=ag
goto b
r:C=5
goto s
t:D=4
goto u
G:G=E
goto H
I:H=F
goto J
C:K=I
goto D
E:L=J
goto F
B:al=int32(*_u8(a,uint32(b+13)))
am=int32(*_u8(a,uint32(b+11)))
an=int32(*_u8(a,uint32(b+10)))
ao=int32(*_u8(a,uint32(b+12)))
d=al|(am<<16|an<<24|ao<<8)
goto b
A:aq=int32(*_u8(a,uint32(b+13)))
ar=int32(*_u8(a,uint32(b+11)))
as=int32(*_u8(a,uint32(b+10)))
at=int32(*_u8(a,uint32(b+12)))
d=aq|(ar<<16|as<<24|at<<8)
goto b
f:h=k
i=d
goto d
e:h=d
i=l
goto d
}
func Fn9196(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,F,b,r,G,g,H,s,I,J,h,K,t,L,N,i int32
var O,u,P,Q,v,w,x,y,e,R,S,T,U,V,z,W int32
var X,Y,Z,aa,ab,ac,A,B,ad,c,ae,d,af,ag,ah,ai int32
var aj,ak,C,al,am,f,an,ao,ap,aq,ar,as,D,at,au,av int32
var aw,E,ax,ay,az,aA,aB,aC,aD,aE,j,k,l,n,o,p int32
var aF int32
var aG,aH,aI int64
_,_,_,_=ah,aj,ao,ar
q=0
F=m.G0
b=F-304
m.G0=b
r= *_i32(a,uint32(l0)+28)
if uint32(r-5)<=4294967293{goto g
}
g=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==4{goto h
}
s=1
I=Fn11526(m,g,b+296,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{j=g
k=s
goto c
}
i:h=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==4{goto j
}
t=2
L=Fn11526(m,h,b+288,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{j=h
k=t
goto c
}
k:i=l0+80
O=int32(*_u8(a,uint32(l0)+88))
if O==4{goto l
}
u=3
P=Fn11526(m,i,b+280,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{j=i
k=u
goto c
}
m:v=0
if r==3{e=v
goto d
}
w=l0+96
x=9
y=int32(*_u8(a,uint32(l0)+104))
if y==x{goto n
}
if y==1{e=v
goto d
}
l=w
n=4
o=x
p=15
e:Fn11503(m,o,n,0,p,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b:m.G0=b+304
return
g:Fn11502(m,3,4)
a=m.M
G=m.ExcPending
if G==0{l=q
n=q
o=1
p=0
goto e
}
a:return
c:l=j
n=k
o=9
p=0
goto e
h:aG= *_i64(a,uint32(g))
*_i64(a,uint32(b)+296)=aG
goto i
j:aH= *_i64(a,uint32(h))
*_i64(a,uint32(b)+288)=aH
goto k
l:aI= *_i64(a,uint32(i))
*_i64(a,uint32(b)+280)=aI
goto m
d:R= *_i32(a,uint32(b)+296)
S= *_i32(a,uint32(b)+288)
T= *_i32(a,uint32(b)+280)
U=Fn14017(m,R,S,T,b+272)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto o
}
Fn11185(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if e!=0{goto p
}
A= *(*int32)(unsafe.Add(a,_consts[65]))
if A!=0{c=A
goto f
}
B=Fn11243(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=B
c=B
f:ae= *_i32(a,uint32(b)+272)
d=Fn10950(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d==0{goto q
}
am= *_i32(a,uint32(b)+276)
f=Fn10950(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if f==0{goto r
}
au=Fn13254(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=au
aw=int32(*_u16(a,uint32(d)+80))
E=16
ax=aw|E
*_u16(a,uint32(d)+80)=uint16(ax)
ay=int32(*_u16(a,uint32(f)+80))
az=ay|E
*_u16(a,uint32(f)+80)=uint16(az)
aA= *_i32(a,uint32(d)+104)
Fn11568(m,l1,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(f)+104)
Fn11568(m,l1,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn11186(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
n:e=w
goto d
o:z= *(*int32)(unsafe.Add(a,_consts[7]))
W=Fn10949(m,z,b+16,256)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b))=z
Fn10898(m,0,2,8631766,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:aa= *(*int32)(unsafe.Add(a,_consts[47]))
ab=Fn13505(m,e,8450230,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=ab
goto f
q:ag= *_i32(a,uint32(b)+272)
ah=Fn14042(m,ag)
a=m.M
ai= *_i32(a,uint32(b)+276)
aj=Fn14042(m,ai)
a=m.M
Fn11186(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
C=0
Fn10898(m,C,2,8652340,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:ao=Fn11207(m,d,3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+276)
ar=Fn14042(m,aq)
a=m.M
Fn11186(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
D=0
Fn10898(m,D,2,8652340,D)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn9260(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,b,j,Q,q,R,S,T,w,U,x,y,V,W,k,c int32
var l,X,r,Y,Z,aa,z,ab,A,ac,ad,s,n,B,C,f int32
var g,t,D,ae,o,E,af,F,G,ag,p,H,ah,ai,I,J int32
var d,e,aj,ak,al,am,h,an,K,ao,i,ap,L,u,N,O int32
var aq,v,ar int32
P=m.G0
b=P-288
m.G0=b
j= *_i32(a,uint32(l1))
Q=int32(*_u8(a,uint32(l1)+8))
if Q==6{k=l1
c=j
goto c
}
*_i32(a,uint32(b)+16)=j
q= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=q
R= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=R
if q&65280!=0{goto g
}
w=q
h:if w&255==6{goto i
}
x=b+16
y=Fn11532(m,x,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if y!=0{k=x
c=y
goto c
}
Fn11508(m,1,4,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
N=b+16
O=l2
j:Fn13803(m,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
v=O
k:if v==b{goto l
}
f:m.G0=b+288
return
c:l= *_i32(a,uint32(l2))
X=int32(*_u8(a,uint32(l2)+8))
if X==6{s=l2
n=l
goto d
}
*_i32(a,uint32(b))=l
r= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=r
Y= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=Y
if r&65280!=0{goto m
}
z=r
n:if z&255==6{goto o
}
A=Fn11532(m,b,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A!=0{s=b
n=A
goto d
}
Fn11508(m,2,4,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u=b
p:if k!=b+16{v=u
goto k
}
N=k
O=u
goto j
g:S= *_i32(a,uint32(j))
*_i32(a,uint32(j))=S+1
T=int32(*_u8(a,uint32(b)+24))
w=T
goto h
i:U= *_i32(a,uint32(b)+16)
k=b+16
c=U
goto c
a:return
d:B=20
C=n+B
f=c+B
g= *_i32(a,uint32(c)+16)
t=f+g
D= *_i32(a,uint32(n)+16)
if D==1{goto q
}
Fn9251(m,C,D,b+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if g==0{d=f
goto b
}
p=f
H=g
r:ah=int32(*_u8(a,uint32(p)))
ai=int32(*_u8(a,uint32(ah+(b+32))))
if ai==0{d=p
goto b
}
I=1
J=H-I
if J!=0{p=p+I
H=J
goto r
}
s:d=t
b:e=t-d
aj= *_i32(a,uint32(c)+16)
if e==aj{goto t
}
if d==t{goto u
}
h=Fn11462(m,(e+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(h)+16)=e
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
K=h+20
if e!=0{goto v
}
w:ao=0
*_u8(a,uint32(K+e))=uint8(ao)
i=h
e: *_i32(a,uint32(l0))=i
ap= *_i32(a,uint32(i)+4)
if ap&64!=0{goto x
}
L=262
y: *_i32(a,uint32(l0)+8)=L
u=s
goto p
m:Z= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Z+1
aa=int32(*_u8(a,uint32(b)+8))
z=aa
goto n
o:ab= *_i32(a,uint32(b))
s=b
n=ab
goto d
q:if g==0{d=f
goto b
}
ae=int32(*_u8(a,uint32(C)))
o=f
E=g
z:af=int32(*_u8(a,uint32(o)))
if af!=ae{d=o
goto b
}
F=1
G=E-F
if G!=0{o=o+F
E=G
goto z
}
goto s
t:ak=int32(*_u8(a,uint32(c)+4))
if ak&64!=0{i=c
goto e
}
al= *_i32(a,uint32(c))
*_i32(a,uint32(c))=al+1
i=c
goto e
u:am= *(*int32)(unsafe.Add(a,_consts[48]))
i=am
goto e
v:base.MemoryCopy(m,K,d,e)
goto w
x:L=6
goto y
l:Fn13803(m,v)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto f
goto f
}
func Fn9425(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,E,F,G,b,o,H,p,i,q,I,J,r,e,K,s int32
var j,L,N,O,t,P,u,Q,v,k,R,l,S,T,w,x int32
var f,U,V,d,W,y,z,A,X,Y,Z,aa,ab,ac,B,ad int32
var ae,c,af,n,ag,ah,ai,C,aj,D,ak,al,am,an,ao,ap int32
var g int32
_,_=Z,ah
h=0
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
b=G-32
m.G0=b
if l2!=0{goto h
}
p= *(*int32)(unsafe.Add(a,_consts[66]))
if p==0{g=h
goto b
}
i=Fn37997(m,l0)
a=m.M
q=Fn13251(m,p,l0,i)
a=m.M
if q!=0{goto i
}
J=Fn37997(m,l0)
a=m.M
r=Fn37984(m,l0,46,J+1)
a=m.M
if r==0{goto j
}
e=Fn11465(m,i,1,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
s=i+1
if s!=0{goto k
}
l:if e==0{goto m
}
j=e+(r-l0)
n:L=42
*_u16(a,uint32(j)+1)=uint16(L)
N= *(*int32)(unsafe.Add(a,_consts[66]))
O=Fn37997(m,e)
a=m.M
t=Fn13251(m,N,e,O)
a=m.M
if t!=0{goto o
}
u=0
*_u8(a,uint32(j))=uint8(u)
Q=Fn37997(m,e)
a=m.M
v=Fn37984(m,e,46,Q+1)
a=m.M
if v!=0{j=v
goto n
}
k=u
d:Fn11415(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l=k
e:S=Fn11547(m,b+16,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{g=h
goto b
}
w=0
x=2
f=Fn11127(m,23616096,w,w,x,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn11577(m,b+16,8933844,10,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l1!=0{goto p
}
Fn11575(m,b+16,8570074,6)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
q:c=Fn11437(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n=0
*_u8(a,uint32(c)+28)=uint8(n)
*_i64(a,uint32(c)+20)=7310575183467867759
*_i32(a,uint32(c)+16)=8
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
ag= *_i32(a,uint32(b)+16)
ah=Fn12025(m,ag,c,b,n,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
C= *_i32(a,uint32(c)+4)
if C&64!=0{goto c
}
aj= *_i32(a,uint32(c))
D=aj-1
*_i32(a,uint32(c))=D
if D!=0{goto c
}
if C&128!=0{goto r
}
Fn11415(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:al=int32(*_u8(a,uint32(b)+8))
switch al{case 0:goto s
default:case 2:goto t
}
Fn13803(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s: *_i32(a,uint32(f)+16)=776
ap= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f)+8)=ap
g=f
b:m.G0=b+32
return g
g:base.Wasm_trap_unreachable()
for{}
h:o=0
Fn10898(m,o,2,8782021,o)
a=m.M
H=m.ExcPending
if H==0{g=h
goto b
}
a:return 0
i:I= *_i32(a,uint32(q))
l=I
goto e
j:l=0
goto e
k:base.MemoryCopy(m,e,l0,s)
goto l
m:k=0
goto d
o:P= *_i32(a,uint32(t))
k=P
goto d
p:d=Fn11462(m,32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y=6
*_i32(a,uint32(d)+16)=y
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
base.MemoryCopy(m,d+20,int32(8570074),y)
z=0
*_u8(a,uint32(d+26))=uint8(z)
A= *_i32(a,uint32(b+16))
X= *_i32(a,uint32(A)+20)
Y= *_i32(a,uint32(X)+24)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,A,d,l1,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(d)+4))
if ab&64!=0{goto f
}
ac= *_i32(a,uint32(d))
B=ac-1
*_i32(a,uint32(d))=B
if B!=0{goto f
}
Fn11415(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:goto q
r:Fn38023(m,c)
a=m.M
goto c
t: *_i32(a,uint32(f)+16)=0
Fn11129(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn13803(m,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g=0
goto b
}
func Fn10086(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,O,b,r,l,n,d,s,t,P,g,u,o,v,Q,R int32
var h,S,w,x,c,y,p,z,A,T,U,V,B,q,W,X int32
var Y,C,D,Z,aa,ab,ac,ad,i,E,e,ae,af,ag,F,G int32
var ah,ai,aj,H,ak,j,I,f,al,am,an,J,K,L,ao,ap int32
var aq,ar,N,as int32
var at int64
_=S
k=0
O=m.G0
b=O-128
m.G0=b
r= *_i32(a,uint32(l1))
if r!=0{goto c
}
d:A=0
Fn9927(m,2,10,A,9444169,A)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+128
return
e:U= *_i32(a,uint32(l2)+32)
at= *_i64(a,uint32(c))
*_i64(a,uint32(b)+100)=at
*_i32(a,uint32(b)+96)=U
Fn9927(m,2,10,0,9506233,b+96)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
B= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(l2)+32)
W= *_i32(a,uint32(B))
if uint32(q)<uint32(W){goto f
}
C=0
g:D= *_i32(a,uint32(l2)+32)
if C!=0{goto h
}
*_i32(a,uint32(b)+64)=D
Fn9927(m,2,10,0,9451288,b- -64)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l2)+32)
i=ad
i:E= *_i32(a,uint32(c)+12)
e=i+1
ae= *_i32(a,uint32(E))
if uint32(e)<uint32(ae){goto j
}
F=0
k:if F!=0{goto l
}
*_i32(a,uint32(b)+32)=e
Fn9927(m,2,10,0,9448134,b+32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
H= *_i32(a,uint32(l2)+32)
ak= *_i32(a,uint32(c)+4)
if uint32(e)<uint32(ak){goto m
}
n:j=H+1
o:I= *_i32(a,uint32(c)+12)
f=j-2
al= *_i32(a,uint32(I))
if uint32(f)<uint32(al){goto p
}
J=0
q:if J!=0{goto r
}
*_i32(a,uint32(b))=f
Fn9927(m,2,10,0,9448134,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(c))
if uint32(f)<=uint32(ar){goto b
}
N=j-1
as= *_i32(a,uint32(l2)+32)
if as-4<N{j=N
goto o
}
goto b
c:l=k
n=k
d=2147483647
s=r
t=k
s:P= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(P+l))
u= *_i32(a,uint32(g)+4)
o= *_i32(a,uint32(l2)+32)
v= *_i32(a,uint32(g))
if base.B2i32(uint32(v)<=uint32(o))&base.B2i32(uint32(o)<=uint32(u))==0{goto t
}
h= *_i32(a,uint32(g)+8)
S=base.B2i32(uint32(h)<uint32(d))
if uint32(h)<uint32(d){goto u
}
w=d
v:if uint32(h)<uint32(d){goto w
}
x=n
x:c=x
y=w
p=s
y:z=t+1
if uint32(z)<uint32(p){l=l+4
n=c
d=y
s=p
t=z
goto s
}
if c!=0{goto e
}
goto d
t: *_i32(a,uint32(b)+120)=u
*_i32(a,uint32(b)+116)=v
*_i32(a,uint32(b)+112)=o
Fn9927(m,2,10,0,9506189,b+112)
a=m.M
Q=m.ExcPending
if Q==0{R= *_i32(a,uint32(l1))
c=n
y=d
p=R
goto y
}
a:return
u:w=h
goto v
w:x=g
goto x
f:X= *_i32(a,uint32(B)+4)
Y=int32(*_u8(a,uint32(X+int32(uint32(q)>>3))))
C=Y&(int32(1)<<(uint(q&7)%32))
goto g
h: *_i32(a,uint32(b)+80)=D
Fn9927(m,2,10,0,9451350,b+80)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l2)+8)=1
aa= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l2)+36)=aa
Fn10126(m,l0,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
j:af= *_i32(a,uint32(E)+4)
ag=int32(*_u8(a,uint32(af+int32(uint32(e)>>3))))
F=ag&(int32(1)<<(uint(e&7)%32))
goto k
l:G=i+1
*_i32(a,uint32(b)+48)=G
Fn9927(m,2,10,0,9448161,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l2)+8)=1
*_i32(a,uint32(l2)+36)=G
Fn10126(m,l0,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:if i<H+4{i=e
goto i
}
goto n
p:am= *_i32(a,uint32(I)+4)
an=int32(*_u8(a,uint32(am+int32(uint32(f)>>3))))
J=an&(int32(1)<<(uint(f&7)%32))
goto q
r:K=2
L=j-K
*_i32(a,uint32(b)+16)=L
Fn9927(m,K,10,0,9448161,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l2)+8)=1
*_i32(a,uint32(l2)+36)=L
Fn10126(m,l0,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
goto b
}
func Fn10164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var s,aq,l,ar,b,as,G,at,au,t,av,H,u,I,n,o int32
var J,aw,ax,K,v,L,w,f,N,O,ay,P,Q,az,e,R int32
var aA,S,aB,T,aC,U,g,V,h,c,aD,W,aE,aF,aG,X int32
var aH,Y,Z,aa,d,i,aI,ab,ac,aJ,aK,j,k,x,y,aL int32
var aM,aN,ad,z,aO,ae,A,af,p,q,ag,aP,aQ,ah,B,ai int32
var C,r,aR,aj,aS,aT,ak,al,aU,am,aV int32
var an,aW,aX,D,aY,ao,E,ap,aZ,a0,F,a1 int64
_,_,_=au,aW,aZ
s=0
aq=m.G0
l=aq-16
m.G0=l
ar= *_i32(a,uint32(l0)+12)
if ar==s{goto g
}
b=Fn11437(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
G=b+20
if l2!=0{goto o
}
p:at=0
*_u8(a,uint32(l2+G))=uint8(at)
au=28089216
an= *_i64(a,uint32(b)+8)
if an==0{goto q
}
D=an
r:t= *(*int32)(unsafe.Add(a,_consts[67]))
av= *(*int32)(unsafe.Add(a,_consts[68]))
H= *_i32(a,uint32(t+(av|base.I32_wrap_i64(D))<<2))
if H== -1{goto s
}
u=H+t
I= *_i32(a,uint32(u)+24)
if I==b{w=u
goto h
}
n=u
o=I
t:aY= *_i64(a,uint32(n)+16)
if aY!=D{goto b
}
if o==0{goto b
}
J= *_i32(a,uint32(o)+16)
aw= *_i32(a,uint32(b)+16)
if J!=aw{goto b
}
ax=Fn37983(m,o+20,b+20,J)
a=m.M
if ax==0{w=n
goto h
}
b:K= *_i32(a,uint32(n)+12)
if K== -1{goto u
}
v=K+t
L= *_i32(a,uint32(v)+24)
if L!=b{n=v
o=L
goto t
}
w=v
h:f=w
i:if f==0{e=s
goto j
}
N=int32(*_u8(a,uint32(f)+8))
if N==10{goto v
}
P=f
Q=N
w:if Q&255!=7{e=s
goto j
}
az= *_i32(a,uint32(P))
e=az
j:R= *_i32(a,uint32(b)+4)
if R&64!=0{goto c
}
aA= *_i32(a,uint32(b))
S=aA-1
*_i32(a,uint32(b))=S
if S!=0{goto c
}
if R&128!=0{goto x
}
Fn11415(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c: *_i32(a,uint32(l))=l1
if l3!=0{goto y
}
T=8610968
z:Fn9948(m,l4,T,l)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
U= *_i32(a,uint32(l0))
if U==0{goto g
}
g=U
A:V= *_i32(a,uint32(g))
h=Fn37997(m,V)
a=m.M
c=Fn11462(m,(h+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
W=c+20
if h!=0{goto B
}
C:aE=0
*_u8(a,uint32(W+h))=uint8(aE)
if e!=0{goto D
}
E:aR=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if aR!=1{goto d
}
aj=0
F:aS= *_i32(a,uint32(g))
Fn10165(m,aj,l1,0,aS,l3,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d:ak= *_i32(a,uint32(g)+8)
al= *_i32(a,uint32(c)+4)
if al&64!=0{goto e
}
aU= *_i32(a,uint32(c))
am=aU-1
*_i32(a,uint32(c))=am
if am!=0{goto e
}
if al&128!=0{goto G
}
Fn11415(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:if ak!=0{g=ak
goto A
}
g:m.G0=l+16
return
a:return
o:base.MemoryCopy(m,G,l1,l2)
goto p
q:aW=Fn13772(m,b)
a=m.M
aX= *_i64(a,uint32(b)+8)
D=aX
goto r
s:f=0
goto i
u:f=0
goto i
v:O= *_i32(a,uint32(f))
ay=int32(*_u8(a,uint32(O)+16))
P=O+8
Q=ay
goto w
x:Fn38023(m,b)
a=m.M
goto c
y:T=9778951
goto z
B:base.MemoryCopy(m,W,V,h)
goto C
D:aF= *_i32(a,uint32(g))
aG=int32(*_u8(a,uint32(aF)))
if aG==42{goto H
}
ap= *_i64(a,uint32(c)+8)
if ap==0{goto I
}
F=ap
J:z= *_i32(a,uint32(e)+16)
aO= *_i32(a,uint32(e)+12)
ae= *_i32(a,uint32(z+(aO|base.I32_wrap_i64(F))<<2))
if ae== -1{goto K
}
A=ae+z
af= *_i32(a,uint32(A)+24)
if af==c{C=A
goto k
}
p=A
q=af
L:a1= *_i64(a,uint32(p)+16)
if a1!=F{goto f
}
if q==0{goto f
}
ag= *_i32(a,uint32(q)+16)
aP= *_i32(a,uint32(c)+16)
if ag!=aP{goto f
}
aQ=Fn37983(m,q+20,c+20,ag)
a=m.M
if aQ==0{C=p
goto k
}
f:ah= *_i32(a,uint32(p)+12)
if ah== -1{goto M
}
B=ah+z
ai= *_i32(a,uint32(B)+24)
if ai!=c{p=B
q=ai
goto L
}
C=B
k:r=C
l:if r!=0{aj=r
goto F
}
goto E
H:X= *_i32(a,uint32(e)+20)
if X==0{goto d
}
aH= *_i32(a,uint32(e)+16)
Y=0
Z=X
aa=Y
d=aH
i=Y
N:aI=int32(*_u8(a,uint32(e)+8))
if aI&4!=0{goto O
}
ab=d+32
ac= *_i32(a,uint32(d)+24)
ao= *_i64(a,uint32(d)+16)
aJ=int32(*_u8(a,uint32(d)+8))
if aJ!=12{j=ac
k=d
x=ab
y=i
E=ao
goto m
}
aK= *_i32(a,uint32(d))
j=ac
k=aK
x=ab
y=i
E=ao
m:aL=int32(*_u8(a,uint32(k)+8))
if aL==0{goto n
}
if j==0{goto P
}
Fn10165(m,k,l1,0,j+20,l3,l4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
n:ad=Z-1
if ad!=0{Z=ad
aa=j
d=x
i=y
goto N
}
goto d
O:j=aa
k=d
x=d+16
y=i+1
E=base.I64_extend_i32_u(i)
goto m
P:Fn10165(m,k,l1,E,0,l3,l4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto n
I:aZ=Fn13772(m,c)
a=m.M
a0= *_i64(a,uint32(c)+8)
F=a0
goto J
K:r=0
goto l
M:r=0
goto l
G:Fn38023(m,c)
a=m.M
goto e
}
func Fn10277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var R,s,t,u,c,S,T,U,V,W,X,Y,Z,aa,ab,v int32
var w,ac,x,ad,ae,af,ag,ah,y,ai,z,d,j,h,aj,A int32
var B,ak,C,g,al,D,k,i,E,b,F,am,an,ao,ap,aq int32
var ar,G,H,as,at,au,av,I,l,aw,ax,J,K,L,n,e int32
var o,ay,az,aA,N,p,aB,aC,O,q,aD,aE,f,aF,P,Q int32
var r,aG,aH,aI,aJ,aK,aL,aM,aN int32
if l4<=0{goto b
}
R= *_i32(a,uint32(l0)+52)
if R==0{goto b
}
if l4!=1{goto e
}
w=0
f:ac= *_i32(a,uint32(l0)+8)
x=l5+w<<2
ad= *_i32(a,uint32(x))
ae= *_i32(a,uint32(x)+4)
af= *_i32(a,uint32(l0)+52)
m.T0[af].(func(*base.Module,int32,int32,int32))(m,ac,ad,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:ah= *_i32(a,uint32(l0)+16)
if ah==0{goto g
}
B=Fn10278(m,l0,l1,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l8==0{goto h
}
g=Fn11465(m,l6,8,4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
if D<l6{goto i
}
n=D
j: *_i32(a,uint32(g+n<<2))=0
e=g
o=n
k:ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+16)
m.T0[az].(func(*base.Module,int32,int32,int32))(m,ay,B,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if e==0{goto l
}
if o<=0{q=e
goto d
}
N=o
p=e
m:aB= *_i32(a,uint32(p))
Fn11415(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
O=N-1
if O!=0{N=O
p=p+4
goto m
}
q=e
d:Fn11415(m,q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
l:Fn11415(m,B)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
n:return
e:s=1
t=l4&2147483646
u=t
c=l5
o:S= *_i32(a,uint32(l0)+8)
T= *_i32(a,uint32(c))
U= *_i32(a,uint32(c+4))
V= *_i32(a,uint32(l0)+52)
m.T0[V].(func(*base.Module,int32,int32,int32))(m,S,T,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(c+8))
Z= *_i32(a,uint32(c+12))
aa= *_i32(a,uint32(l0)+52)
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,X,Y,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
v=u-2
if v!=0{u=v
c=c+16
goto o
}
if l4&s==0{goto b
}
w=t<<(uint(s)%32)
goto f
a:return
c:aF=int32(*_u8(a,uint32(d)))
if aF==47{goto p
}
aM= *_i32(a,uint32(l0)+8)
m.T0[y].(func(*base.Module,int32,int32,int32))(m,aM,f,d-f+1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
return
g:y= *_i32(a,uint32(l0)+36)
if y==0{goto n
}
ai= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(ai)+36)
d= *_i32(a,uint32(z)+16)
j= *_i32(a,uint32(z)+12)
if uint32(d)<=uint32(j){f=d
goto c
}
h=d
q:aj=int32(*_u8(a,uint32(h)))
if aj==60{f=h
goto c
}
A=h-1
if uint32(j)<uint32(A){h=A
goto q
}
f=j
goto c
h:C=0
e=C
o=C
goto k
i:k=2
i=g
E=l6
b=l8
r:F= *_i32(a,uint32(b))
am= *_i32(a,uint32(b+4))
if am!=0{goto s
}
aq=Fn11471(m,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G=aq
t: *_i32(a,uint32(i))=G
H= *_i32(a,uint32(b+12))
as= *_i32(a,uint32(b+16))
at=Fn11472(m,H,as-H)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(i+4))=at
av= *(*int32)(unsafe.Add(a,_consts[64]))
if av!=0{goto u
}
K=k+2
L=E-1
if L!=0{k=K
i=i+8
E=L
b=b+20
goto r
}
n=K-2
goto j
s:an= *_i32(a,uint32(b+8))
ao=Fn10278(m,l0,F,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
G=ao
goto t
u:I=k
l=g
v:aw= *_i32(a,uint32(l))
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
J=I-1
if J!=0{I=J
l=l+4
goto v
}
q=g
goto d
p:P=d-f
Q=P+1
r=Fn11472(m,f,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=62
*_u8(a,uint32(r+P))=uint8(aH)
aI= *_i32(a,uint32(l0)+8)
aJ= *_i32(a,uint32(l0)+36)
m.T0[aJ].(func(*base.Module,int32,int32,int32))(m,aI,r,Q)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn11415(m,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return
}
func Fn11304(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,l,n,g,F,G,o,p,H,i,I,J,d,j,K,L int32
var q,r,N,O,s,t,k,h,f,u,P,Q,R,S,T,U int32
var v,w,x,V,e,W,X,y,Y,Z,z,aa,ab,ac,A,ad int32
var ae,B,af,C,ag,ah,D,ai,aj,E,ak,b int32
c=0
l= *_i32(a,uint32(l1)+36)
n=l+l2*36
g= *_i32(a,uint32(n)+20)
if g<c{b=c
goto a
}
F= *_i32(a,uint32(l1)+44)
G=int32(*_u8(a,uint32(F+l3*40)+1))
if G&4!=0{b=c
goto a
}
o= *_i32(a,uint32(l1)+40)
p=o+l3<<5
H=int32(*_u8(a,uint32(p)+28))
if H&12!=0{b=c
goto a
}
i=o+g<<5
I= *_i32(a,uint32(i)+20)
if I!=0{b=c
goto a
}
J= *_i32(a,uint32(i)+24)
if J!=0{b=c
goto a
}
d= *_i32(a,uint32(i)+12)
if d<0{b=c
goto a
}
j=l+d*36
K= *_i32(a,uint32(j))
if g!=K{goto c
}
r=24
d:N= *_i32(a,uint32(j+r))
if 0<=N{b=c
goto a
}
O= *_i32(a,uint32(p))
s= *_i32(a,uint32(l0)+68)
t=s+d*28
k=int32(*_u8(a,uint32(t)+24))
switch k-65{case 0,5:b=c
goto a
case 1,2,3,4:goto b
default:}
switch k-116{case 0,8:b=c
goto a
case 1,2,3,4,5,6,7:goto b
default:}
if k==160{b=c
goto a
}
b:if uint32(d)<=uint32(l2){b=c
goto a
}
h=O<<4+48
f=t
u=d
e:P=int32(*_u8(a,uint32(f+25)))
if P==8{goto f
}
g:R=int32(*_u8(a,uint32(f+26)))
if R==8{goto h
}
i:T=int32(*_u8(a,uint32(f+27)))
if T==8{goto j
}
k:v=u-1
if l2<v{f=f-28
u=v
goto e
}
*_i32(a,uint32(n)+20)= -1
*_i64(a,uint32(i)+8)= -1
w=s+l2*28
x=0
*_i32(a,uint32(w)+12)=x
*_u8(a,uint32(w)+27)=uint8(x)
V= *_i32(a,uint32(l1)+36)
e=V+d*36
W= *_i32(a,uint32(e))
if g==W{goto l
}
ab= *_i32(a,uint32(e)+4)
if g==ab{goto m
}
C=1
ag= *_i32(a,uint32(e)+8)
if ag!=g{b=C
goto a
}
*_i32(a,uint32(e)+8)=l3
ah= *_i32(a,uint32(l1)+40)
D=ah+l3<<5
ai= *_i32(a,uint32(D)+12)
*_i32(a,uint32(D)+12)=d
*_i32(a,uint32(e)+32)=ai
aj= *_i32(a,uint32(l0)+68)
E=aj+d*28
ak=8
*_u8(a,uint32(E)+27)=uint8(ak)
*_i32(a,uint32(E)+12)=h
b=C
a:return b
c:L= *_i32(a,uint32(j)+4)
if L==g{goto n
}
q=32
o:r=q
goto d
n:q=28
goto o
f:Q= *_i32(a,uint32(f+4))
if Q==h{b=c
goto a
}
goto g
h:S= *_i32(a,uint32(f+8))
if S==h{b=c
goto a
}
goto i
j:U= *_i32(a,uint32(f+12))
if U==h{b=c
goto a
}
goto k
l: *_i32(a,uint32(e))=l3
X= *_i32(a,uint32(l1)+40)
y=X+l3<<5
Y= *_i32(a,uint32(y)+12)
*_i32(a,uint32(y)+12)=d
*_i32(a,uint32(e)+24)=Y
Z= *_i32(a,uint32(l0)+68)
z=Z+d*28
aa=8
*_u8(a,uint32(z)+25)=uint8(aa)
*_i32(a,uint32(z)+4)=h
return 1
m: *_i32(a,uint32(e)+4)=l3
ac= *_i32(a,uint32(l1)+40)
A=ac+l3<<5
ad= *_i32(a,uint32(A)+12)
*_i32(a,uint32(A)+12)=d
*_i32(a,uint32(e)+28)=ad
ae= *_i32(a,uint32(l0)+68)
B=ae+d*28
af=8
*_u8(a,uint32(B)+26)=uint8(af)
*_i32(a,uint32(B)+8)=h
return 1
}
func Fn11582(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,r,O,P,i,c,n,s,o,g,Q,R,S,T,U,t int32
var j,V,W,u,X,Y,Z,v,w,aa,h,x,ab,ac,ad,ae int32
var y,e,z,A,p,q,af,ag,B,C,ah,ai,k,aj,b,ak int32
var D,al,am,an,E,ao,F,ap,f,G,H,aq,ar,as,at,I int32
var au,J,av,K,aw,ax,L,ay,N,az,d int32
_=as
l=l1
r=0
O=m.G0
P=m.G4
if O-P<65536{goto h
}
i=m.G0
c=i+ -64
m.G0=c
if l0==0{d=r
goto b
}
n= *_i32(a,uint32(l0)+16)
if n==0{goto c
}
s= *_i32(a,uint32(n))
if s==0{goto c
}
o=s
g=n
i:Q=int32(*_u8(a,uint32(g+12)))
if Q!=2{goto f
}
R=Fn37997(m,o)
a=m.M
S=Fn13250(m,28088176,o,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto j
}
k:X= *_i32(a,uint32(l0)+20)
Y= *_i32(a,uint32(g))
*_i32(a,uint32(c)+36)=Y
*_i32(a,uint32(c)+32)=X
Fn13870(m,32,9075671,i+-32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=r
b:m.G0=c- -64
return d
h:base.Wasm_trap_unreachable()
for{}
c:aa= *_i32(a,uint32(l0)+20)
h=Fn37997(m,aa)
a=m.M
x=(h+28)& -8
if l==1{goto l
}
ad=Fn11462(m,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=22
e=ad
m: *_i32(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=y
*_i32(a,uint32(e))=1
z=e+20
A= *_i32(a,uint32(l0)+20)
if h!=0{goto n
}
o:ah=0
*_u8(a,uint32(z+h))=uint8(ah)
ai= *(*int32)(unsafe.Add(a,_consts[70]))
k=0
aj= *(*int32)(unsafe.Add(a,_consts[71]))
b=m.T0[aj].(func(*base.Module,int32)int32)(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c)+56)=13
*_i32(a,uint32(c)+48)=l0
D=Fn13284(m,28088176,b,i+-16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D==0{goto p
}
f= *_i32(a,uint32(D))
*(*int32)(unsafe.Add(a,_consts[72]))=f
*_i32(a,uint32(f)+84)=ai
*_u8(a,uint32(f)+76)=uint8(l)
G= *_i32(a,uint32(f)+24)
if G==0{goto g
}
H=0
aq=Fn11583(m,H,G,H,l)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!= -1{goto g
}
as=Fn13309(m,28088176,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I= *_i32(a,uint32(b)+4)
if I&64!=0{goto d
}
au= *_i32(a,uint32(b))
J=au-1
*_i32(a,uint32(b))=J
if J!=0{goto d
}
if I&128!=0{goto q
}
Fn11415(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:K=0
*(*int32)(unsafe.Add(a,_consts[72]))=K
aw= *_i32(a,uint32(f)+20)
*_i32(a,uint32(c)+16)=aw
Fn13870(m,32,9077811,i+-48)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=K
goto b
f:v=g+16
w= *_i32(a,uint32(v))
if w!=0{o=w
g=v
goto i
}
goto c
a:return 0
j:U= *_i32(a,uint32(g))
t=28093036
r:j= *_i32(a,uint32(t))
if j==0{goto s
}
V= *_i32(a,uint32(j)+8)
W=Fn37990(m,V,U)
a=m.M
if W!=0{t=j
goto r
}
u=j+8
t:if u==0{goto f
}
goto k
s:u=0
goto t
l:ab=Fn11413(m,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
y=150
e=ab
goto m
n:p=A
q=z
u:af=int32(*_u8(a,uint32(p)))
ag=int32(*_u8(a,uint32(af)+uint32(_consts[21])))
*_u8(a,uint32(q))=uint8(ag)
B=1
C=p+B
if uint32(C)<uint32(A+h){p=C
q=q+B
goto u
}
goto o
p:am= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c))=am
Fn13870(m,32,9075745,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E= *_i32(a,uint32(b)+4)
if E&64!=0{d=k
goto b
}
ao= *_i32(a,uint32(b))
F=ao-1
*_i32(a,uint32(b))=F
if F!=0{d=k
goto b
}
if E&128!=0{goto v
}
Fn11415(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=k
goto b
v:Fn38023(m,b)
a=m.M
d=k
goto b
g: *(*int32)(unsafe.Add(a,_consts[72]))=0
L= *_i32(a,uint32(b)+4)
if L&64!=0{goto e
}
ay= *_i32(a,uint32(b))
N=ay-1
*_i32(a,uint32(b))=N
if N!=0{goto e
}
if L&128!=0{goto w
}
Fn11415(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e:d=f
goto b
q:Fn38023(m,b)
a=m.M
goto d
w:Fn38023(m,b)
a=m.M
goto e
}
func Fn11625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,c,R,u,S,v,d,w,x,y,h,i,z,T,A,U int32
var B,j,C,k,V,D,E,F,l,n,G,W,H,X,I,o int32
var J,p,q,K,r,Y,Z,aa,ab,ac,ad,ae,af,f,L,s int32
var N,O,t,e,ag,b,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,P,at,au,av,Q,aw int32
var ax,ay int64
g=m.G0
c=g+ -64
m.G0=c
if l3&1==0{goto j
}
k:u= *_i32(a,uint32(l1)+16)
S= *(*int32)(unsafe.Add(a,_consts[73]))
v= *_i32(a,uint32(S)+12)
d= *_i32(a,uint32(v)+16)
if u==d{goto l
}
D=u
m:if D!=9{goto c
}
E=l1+20
F=8994363
if E==F{goto n
}
l=E
n=F
G=9
o:W=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(W)+uint32(_consts[21])))
X=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(X)+uint32(_consts[21])))
if H==I{goto p
}
p=H-I
d:if p!=0{goto c
}
q= *_i32(a,uint32(l0)+16)
if q&2!=0{r=8502413
goto e
}
if q&1!=0{r=8995714
goto e
}
if q&268435456!=0{goto q
}
K=8549002
r:r=K
e: *_i32(a,uint32(c)+32)=r
Fn13870(m,8192,9045425,g+-32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:Z=int32(*_u8(a,uint32(l2)+8))
if Z!=6{goto f
}
aa= *_i32(a,uint32(l2))
ab=int32(*_u8(a,uint32(aa)+4))
if ab&64!=0{goto f
}
Fn11823(m,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:ad=int32(*_u8(a,uint32(l0)))
if ad==1{goto s
}
f= *(*int32)(unsafe.Add(a,_consts[74]))
L= *_i32(a,uint32(f)+4)
s= *_i32(a,uint32(f))
if 40<=uint32(L-s){goto t
}
N=56
O=L-f
if uint32(O)<=uint32(N){goto u
}
t=O
v:e=Fn11462(m,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(e)+8)=f
*(*int32)(unsafe.Add(a,_consts[74]))=e
*_i32(a,uint32(e)+4)=e+t
*_i32(a,uint32(e))=e+56
b=e+16
g:ax= *_i64(a,uint32(l2))
ah= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=l0
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=ah
*_i64(a,uint32(b))=ax
ay= *_i64(a,uint32(l5))
*_i64(a,uint32(b)+28)=ay
ai=int32(*_u8(a,uint32(l2)+8))
if ai!=11{goto b
}
aj= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aj&-16781313|16777216
ak=int32(*_u8(a,uint32(l0)))
if ak!=1{goto b
}
al= *_i32(a,uint32(l0)+216)
if al!=0{goto b
}
am=Fn13884(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0)+216)=am
b: *_i32(a,uint32(c)+56)=13
*_i32(a,uint32(c)+48)=b
ao=Fn13284(m,l0+160,l1,g+-16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{m.G0=c- -64
return b
}
au=int32(*_u8(a,uint32(l0)))
av= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+20)=l1
*_i32(a,uint32(c)+16)=av
if au==1{goto w
}
Q=64
x:Fn13872(m,Q,9198742,g+-48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:as=int32(*_u8(a,uint32(l0)))
if as==1{goto z
}
P=64
A:Fn13872(m,P,8855124,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:aq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=aq
Fn13872(m,64,9114288,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:R= *_i32(a,uint32(l0)+16)
if R&1!=0{goto B
}
goto k
l:w=20
x=l1+w
y=v+w
if x==y{goto C
}
if d==0{goto h
}
h=x
i=y
z=d
D:T=int32(*_u8(a,uint32(h)))
A=int32(*_u8(a,uint32(T)+uint32(_consts[21])))
U=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(U)+uint32(_consts[21])))
if A==B{goto E
}
k=A-B
i:if k==0{goto y
}
V= *_i32(a,uint32(l1)+16)
D=V
goto m
C:k=0
goto i
h:k=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto i
E:j=1
C=z-j
if C!=0{h=h+j
i=i+j
z=C
goto D
}
goto h
n:p=0
goto d
F:p=0
goto d
p:o=1
J=G-o
if J!=0{l=l+o
n=n+o
G=J
goto o
}
goto F
q:K=8769402
goto r
a:return 0
s:ae=Fn11413(m,40)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b=ae
goto g
t: *_i32(a,uint32(f))=s+40
b=s
goto g
u:t=N
goto v
z:P=16
goto A
w:Q=16
goto x
}
func Fn11916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var I,J,u,k,e,v,o,l,K,w,c,L,p,f,N,n int32
var x,O,P,g,h,Q,y,R,i,q,r,S,T,z,U,A int32
var b,V,W,X,Y,Z,aa,B,C,ab,j,s,t,ac,ad,D int32
var ae,E,d,af,ag,ah,F,G,H,ai,aj,ak,al int32
_,_=ai,ak
I=int32(*_u8(a,uint32(l1)))
if I!=1{goto b
}
J=int32(*_u8(a,uint32(l1)+16))
if J!=6{goto b
}
u=l1+8
k= *_i32(a,uint32(u))
e=k+20
v= *_i32(a,uint32(k)+16)
o=0
if v==o{c=o
goto c
}
l=v
f:K=int32(*_u8(a,uint32(l+(e-1))))
if 58!=K{goto g
}
c=e+l-1
c:if uint32(c)<=uint32(e){goto d
}
L=int32(*_u8(a,uint32(c-1)))
if L!=58{goto d
}
p=c-e
f=Fn11462(m,(p+27)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=p-1
*_i32(a,uint32(f)+16)=n
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
x=f+20
if n!=0{goto h
}
i:O=0
*_u8(a,uint32(n+x))=uint8(O)
P= *_i32(a,uint32(k)+16)
g=P+(p^ -1)
h=Fn11462(m,(g+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
y=h+20
if g!=0{goto j
}
k:R=0
*_u8(a,uint32(g+y))=uint8(R)
i= *(*int32)(unsafe.Add(a,_consts[75]))
q= *_i32(a,uint32(i)+64)
*_i32(a,uint32(i)+64)=q+1
r= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(q)<uint32(r){goto l
}
*(*int32)(unsafe.Add(a,_consts[76]))=r<<2
T= *_i32(a,uint32(i)+68)
z=Fn11463(m,T,r*112)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(i)+68)=z
A=z
m:b=A+q*28
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
*_i32(a,uint32(b)+24)=369
V= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(b)+20)=V
W=Fn11904(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=1
*_u8(a,uint32(b)+26)=uint8(Y)
*_i32(a,uint32(b)+4)=W
Z=Fn11904(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+8)=Z
B= *(*int32)(unsafe.Add(a,_consts[75]))
C= *_i32(a,uint32(B)+56)
*_i32(a,uint32(B)+56)=C+8
*_i32(a,uint32(b)+12)=C
Fn13803(m,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e:ak=Fn11918(m,l0,l2,0,l3,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return
b:H=0
ai=Fn11847(m,H,128,H,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto e
d:j= *(*int32)(unsafe.Add(a,_consts[75]))
s= *_i32(a,uint32(j)+64)
*_i32(a,uint32(j)+64)=s+1
t= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(s)<uint32(t){goto n
}
*(*int32)(unsafe.Add(a,_consts[76]))=t<<2
ad= *_i32(a,uint32(j)+68)
D=Fn11463(m,ad,t*112)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(j)+68)=D
E=D
o:d=E+s*28
*_i64(a,uint32(d)+4)= -1
*_i32(a,uint32(d)+24)=65595
*_i64(a,uint32(d)+12)=4294967295
af= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(d)+20)=af
ag=Fn11904(m,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(d)+8)=ag
F= *(*int32)(unsafe.Add(a,_consts[75]))
G= *_i32(a,uint32(F)+56)
*_i32(a,uint32(F)+56)=G+4
*_i32(a,uint32(d)+12)=G
goto e
g:w=l-1
if w!=0{l=w
goto f
}
c=o
goto c
a:return
h:base.MemoryCopy(m,x,e,n)
goto i
j:base.MemoryCopy(m,y,c+1,g)
goto k
l:S= *_i32(a,uint32(i)+68)
A=S
goto m
n:ac= *_i32(a,uint32(j)+68)
E=ac
goto o
}
func Fn11990(m*base.Module,l0 int32)int32{a:=m.M
var aG,b,c,aH,J,o,x,aI,K,aJ,aK,L,p,N,aL,g int32
var h,O,aM,y,P,Q,aN,R,aO,S,T,U,q,V,r,W int32
var X,Y,Z,aa,ab,d,e,ac,ad,ae,af,ag,ah,ai,aj,aP int32
var ak,aQ,aR,i,f,aS,al,aT,z,A,am,an,ao,s,ap,t int32
var aq,ar,aU,aV,B,C,aW,as,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var j,at,D,au,E,F,a5,av,a6,k,G,l,n,a7,aw,a8 int32
var ax,a9,ba,bb,bc,bd,be,bf,ay,az,u,H,bg,aA,v,bh int32
var bi,bj,bk,bl,aB,bm,bn,I,w,aC,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,aD,bx,by,bz,bA,aE,bB,bC,bD int32
var bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,aF,bQ int64
aG=m.G0
b=aG-32
m.G0=b
c=Fn13602(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
J=0
*_i32(a,uint32(c)+24)=J
o= *_i32(a,uint32(l0)+24)
if o==J{goto c
}
x=c+32
aI=int32(*_u8(a,uint32(l0)+19))
if aI&2==0{goto g
}
K= *_i32(a,uint32(l0)+216)
if K==0{goto g
}
aJ= *(*int32)(unsafe.Add(a,_consts[78]))
aK= *_i32(a,uint32(aJ+K))
L=aK
j:p= *_i32(a,uint32(L))
N=p+o<<4
aL=int32(*_u8(a,uint32(l0)))
if aL!=1{goto k
}
U=o&3
if U!=0{goto l
}
aa=x
ab=p
m:if uint32((o-1)&268435455)<3{goto c
}
d=aa
e=ab
n:bG= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=bG
bH= *_i64(a,uint32(e))
*_i64(a,uint32(d))=bH
ac=24
bI= *_i64(a,uint32(e+ac))
*_i64(a,uint32(d+ac))=bI
ad=16
bJ= *_i64(a,uint32(e+ad))
*_i64(a,uint32(d+ad))=bJ
ae=40
bK= *_i64(a,uint32(e+ae))
*_i64(a,uint32(d+ae))=bK
af=32
bL= *_i64(a,uint32(e+af))
*_i64(a,uint32(d+af))=bL
ag=48
bM= *_i64(a,uint32(e+ag))
*_i64(a,uint32(d+ag))=bM
ah=56
bN= *_i64(a,uint32(e+ah))
*_i64(a,uint32(d+ah))=bN
ai= -64
aj=e-ai
if aj!=N{d=d-ai
e=aj
goto n
}
c:aP= *(*int32)(unsafe.Add(a,_consts[79]))
if aP!=0{goto o
}
*_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
p:i= *_i32(a,uint32(c)+16)
f= *(*int32)(unsafe.Add(a,_consts[80]))
if i!=f{goto q
}
B=i
C=f
r:aW= *_i32(a,uint32(B)+320)
if aW!=0{goto s
}
Fn13804(m,c+112)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+120)=a2
bO= *_i64(a,uint32(b))
*_i64(a,uint32(c)+112)=bO
t:a3= *(*int32)(unsafe.Add(a,_consts[81]))
if a3!=l0{goto u
}
v:j= *(*int32)(unsafe.Add(a,_consts[82]))
if j!=0{goto w
}
x:at= *(*int32)(unsafe.Add(a,_consts[83]))
if at!=0{k=at
goto d
}
D=0
au= *(*int32)(unsafe.Add(a,_consts[79]))
if au==D{k=D
goto d
}
E=au
y:F= *_i32(a,uint32(E)+12)
if F!=0{goto z
}
A:av= *_i32(a,uint32(E)+32)
if av!=0{E=av
goto y
}
k=D
d:if k!=0{goto B
}
G=9160371
C:l=Fn37997(m,G)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
aw=n+20
if l!=0{goto D
}
E:a8=0
*_u8(a,uint32(l+aw))=uint8(a8)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=n
ax= *_i32(a,uint32(c)+16)
a9= *_i32(a,uint32(ax)+320)
if a9!=0{goto F
}
Fn13804(m,c+80)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+88)=bf
bP= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+80)=bP
G:ay=0
aF= *(*int64)(unsafe.Add(a,_consts[84]))
if aF== -1{goto H
}
w=base.I32_wrap_i64(aF)
e: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(w)
aC= *_i32(a,uint32(c)+16)
bo= *_i32(a,uint32(aC)+320)
if bo!=0{goto I
}
Fn13804(m,c+96)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+104)=bu
bQ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+96)=bQ
h:m.G0=b+32
return c
a:return 0
g:L=l0+32
goto j
k:g=x
h=p
J:O=4
aM= *_i32(a,uint32(h+O))
y= *_i32(a,uint32(h))
P=8
Q= *_i32(a,uint32(h+P))
*_i32(a,uint32(g+P))=Q
*_i32(a,uint32(g+O))=aM
*_i32(a,uint32(g))=y
if Q&65280!=0{goto K
}
L:R=12
aO= *_i32(a,uint32(h+R))
*_i32(a,uint32(g+R))=aO
S=16
T=h+S
if T!=N{g=g+S
h=T
goto J
}
goto c
K:aN= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aN+1
goto L
l:q=x
V=U
r=p
M:bE= *_i64(a,uint32(r)+8)
*_i64(a,uint32(q)+8)=bE
bF= *_i64(a,uint32(r))
*_i64(a,uint32(q))=bF
W=16
X=q+W
Y=r+W
Z=V-1
if Z!=0{q=X
V=Z
r=Y
goto M
}
aa=X
ab=Y
goto m
o:ak=0
aQ=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
Fn11786(m,b,ak,aQ<<1&2,ak)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto p
q:aS=int32(*_u8(a,uint32(f)+16))
if aS&1!=0{goto N
}
ao=i
O:s= *_i32(a,uint32(ao)+8)
ap=base.B2i32(s==f)
if s==f{t=ap
goto f
}
if s!=0{ao=s
goto O
}
t=ap
f:aq=t
P:if aq&1!=0{goto Q
}
ar=28091152
R:aU= *_i32(a,uint32(ar))
aV= *_i32(a,uint32(c)+16)
B=aV
C=aU
goto r
N:al= *_i32(a,uint32(i)+312)
if al==0{goto S
}
aT= *_i32(a,uint32(i)+328)
z=aT
A=al-1
T:am= *_i32(a,uint32(z))
an=base.B2i32(am==f)
if am==f{t=an
goto f
}
if A!=0{z=z+4
A=A-1
goto T
}
t=an
goto f
S:aq=0
goto P
Q:ar=28091028
goto R
s:if C!=0{goto U
}
as=B
V:aX= *(*int32)(unsafe.Add(a,_consts[73]))
aY= *_i32(a,uint32(aX)+124)
Fn11630(m,as,c,aY,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn13803(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto t
U:as=C
goto V
w: *_i32(a,uint32(b)+16)=j
bv=int32(*_u8(a,uint32(j)+4))
if bv&64!=0{goto W
}
bw= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bw+1
aD=262
X: *_i32(a,uint32(b)+24)=aD
bx= *(*int32)(unsafe.Add(a,_consts[73]))
by= *_i32(a,uint32(bx))
Fn11973(m,c,3,by,b+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[77]))
aE=4
*_i32(a,uint32(b)+24)=aE
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(bA)
bB= *(*int32)(unsafe.Add(a,_consts[73]))
bC= *_i32(a,uint32(bB)+4)
Fn11973(m,c,aE,bC,b+16)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto h
u:a4= *(*int32)(unsafe.Add(a,_consts[86]))
if l0!=a4{goto x
}
goto v
Y:a6= *_i32(a,uint32(F)+104)
k=a6
goto d
z:a5=int32(*_u8(a,uint32(F)))
if a5!=1{goto Y
}
goto A
B:G=k+20
goto C
D:base.MemoryCopy(m,aw,G,l)
goto E
F:ba= *(*int32)(unsafe.Add(a,_consts[73]))
bb= *_i32(a,uint32(ba))
Fn11630(m,ax,c,bb,b+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn13803(m,b+16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto G
H:az= *(*int32)(unsafe.Add(a,_consts[79]))
if az==0{I=ay
goto i
}
u=az
Z:H= *_i32(a,uint32(u)+12)
if H!=0{goto aa
}
ab:aA= *_i32(a,uint32(u)+32)
if aA!=0{u=aA
goto Z
}
I=ay
i:w=I
goto e
ac:v= *_i32(a,uint32(u))
if v==0{goto ad
}
bj= *(*int32)(unsafe.Add(a,_consts[39]))
if bj==0{goto b
}
bk=int32(*_u8(a,uint32(v)+24))
if bk!=149{goto b
}
bl= *_i32(a,uint32(v)+20)
if bl!=0{goto b
}
aB= *(*int32)(unsafe.Add(a,_consts[87]))
if aB==0{goto b
}
bm= *_i32(a,uint32(aB)+20)
w=bm
goto e
aa:bg=int32(*_u8(a,uint32(H)))
if bg!=1{goto ac
}
goto ab
ad:bh= *_i32(a,uint32(H)+68)
bi= *_i32(a,uint32(bh)+20)
w=bi
goto e
b:bn= *_i32(a,uint32(v)+20)
I=bn
goto i
I:bp= *(*int32)(unsafe.Add(a,_consts[73]))
bq= *_i32(a,uint32(bp)+4)
Fn11630(m,aC,c,bq,b+16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn13803(m,b+16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto h
W:aD=6
goto X
}
func Fn12058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,t,aY,aZ,Q,R,l,a0,a1,a2,a3,e,a4,a5,S,a6 int32
var T,U,V,W,f,X,Y,Z,u,v,aa,a7,ab,a8,ac,w int32
var ad,x,a9,ba,b,ae,af,bb,ag,ah,ai,y,z,aj,bc,ak int32
var bd,al,A,am,B,be,bf,bg,o,g,an,bh,ao,bi,C,D int32
var ap,aq,ar,p,as,q,at,au,bj,av,aw,E,c,bk,bl,ax int32
var bm,ay,bn,bo,az,aA,aB,h,aC,aD,aE,F,G,aF,bp,aG int32
var bq,aH,H,aI,I,br,bs,d,aJ,aK,bt,aL,aM,aN,J,K int32
var aO,bu,aP,bv,aQ,L,aR,N,bw,bx,by,n,i,bz,aS,bA int32
var O,P,aT,aU,aV,r,aW,s,aX,j int32
k= *_i32(a,uint32(l1)+4)
if k&4194304!=0{goto r
}
if k&32768!=0{goto s
}
aw=0
t:if aw!=0{j=1
goto a
}
E=0
if k&16777216==E{j=E
goto a
}
c= *_i32(a,uint32(l1))
bk=int32(*_u8(a,uint32(c)+4))
if bk&32!=0{goto u
}
az= *_i32(a,uint32(c)+16)
aA= *(*int32)(unsafe.Add(a,_consts[73]))
aB= *_i32(a,uint32(aA)+260)
h= *_i32(a,uint32(aB)+16)
if az==h{goto v
}
d=az
aJ=aA
w:aK= *_i32(a,uint32(aJ)+264)
bt= *_i32(a,uint32(aK)+16)
if bt!=d{goto g
}
aL=20
aM=c+aL
aN=aK+aL
if aM==aN{goto x
}
if d==0{goto h
}
J=aM
K=aN
aO=d
y:bu=int32(*_u8(a,uint32(J)))
aP=int32(*_u8(a,uint32(bu)+uint32(_consts[21])))
bv=int32(*_u8(a,uint32(K)))
aQ=int32(*_u8(a,uint32(bv)+uint32(_consts[21])))
if aP==aQ{goto z
}
N=aP-aQ
i:if N!=0{goto g
}
bw= *_i32(a,uint32(l0)+8)
n=bw
d:if n==0{j=E
goto a
}
i=n
A:if i==l2{j=1
goto a
}
bz=int32(*_u8(a,uint32(i)+16))
if bz&1!=0{goto B
}
aV=l2
C:r= *_i32(a,uint32(aV)+8)
aW=base.B2i32(r==i)
if r==i{s=aW
goto e
}
if r!=0{aV=r
goto C
}
s=aW
e:aX=s
D:j=aX
a:return j
r:t= *_i32(a,uint32(l1))
if k&524288!=0{goto E
}
Q= *_i32(a,uint32(t))
if Q!=0{goto F
}
av=k
G:return int32(uint32(av&32768)>>15)&base.B2i32(l0==l2)
E:aY=Fn13167(m,l0,t,l2)
a=m.M
aZ=m.ExcPending
if aZ==0{return aY
}
b:return 0
F:R=t+4
l=R
H:a0=int32(*_u8(a,uint32(l+6)))
if a0&8!=0{goto I
}
e= *_i32(a,uint32(l))
a4=int32(*_u8(a,uint32(e)+4))
if a4&32!=0{goto J
}
U= *_i32(a,uint32(e)+16)
V= *(*int32)(unsafe.Add(a,_consts[73]))
W= *_i32(a,uint32(V)+260)
f= *_i32(a,uint32(W)+16)
if U==f{goto K
}
b=U
ae=V
L:af= *_i32(a,uint32(ae)+264)
bb= *_i32(a,uint32(af)+16)
if b!=bb{goto c
}
ag=20
ah=e+ag
ai=af+ag
if ah==ai{goto M
}
if b==0{goto j
}
y=ah
z=ai
aj=b
N:bc=int32(*_u8(a,uint32(y)))
ak=int32(*_u8(a,uint32(bc)+uint32(_consts[21])))
bd=int32(*_u8(a,uint32(z)))
al=int32(*_u8(a,uint32(bd)+uint32(_consts[21])))
if ak==al{goto O
}
B=ak-al
k:if B!=0{goto c
}
be= *_i32(a,uint32(l0)+8)
o=be
l:if o==0{goto m
}
g=o
P:an=1
if l2==g{j=an
goto a
}
bh=int32(*_u8(a,uint32(g)+16))
if bh&1!=0{goto Q
}
ar=l2
R:p= *_i32(a,uint32(ar)+8)
as=base.B2i32(p==g)
if p==g{q=as
goto f
}
if p!=0{ar=p
goto R
}
q=as
f:at=q
S:if at!=0{j=an
goto a
}
m:au=l+8
if uint32(au)<uint32(R+Q<<3){l=au
goto H
}
bj= *_i32(a,uint32(l1)+4)
av=bj
goto G
I:a1= *_i32(a,uint32(l))
a2=Fn13167(m,l0,a1,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2==0{goto m
}
return 1
c:bf=Fn12027(m,e,0,128)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
o=bf
goto l
J:a5= *(*int32)(unsafe.Add(a,_consts[88]))
S= *_i32(a,uint32(e))
if uint32(a5)<=uint32(int32(uint32(S-1)>>2)){goto c
}
a6= *(*int32)(unsafe.Add(a,_consts[78]))
T= *_i32(a,uint32(a6+S))
if T!=0{g=T
goto P
}
goto c
K:X=20
Y=e+X
Z=W+X
if Y==Z{goto T
}
if f==0{goto n
}
u=Y
v=Z
aa=f
U:a7=int32(*_u8(a,uint32(u)))
ab=int32(*_u8(a,uint32(a7)+uint32(_consts[21])))
a8=int32(*_u8(a,uint32(v)))
ac=int32(*_u8(a,uint32(a8)+uint32(_consts[21])))
if ab==ac{goto V
}
x=ab-ac
o:if x==0{o=l0
goto l
}
a9= *(*int32)(unsafe.Add(a,_consts[73]))
ba= *_i32(a,uint32(e)+16)
b=ba
ae=a9
goto L
T:x=0
goto o
n:x=base.B2i32(uint32(f)<uint32(f))-base.B2i32(uint32(f)<uint32(f))
goto o
V:w=1
ad=aa-w
if ad!=0{u=u+w
v=v+w
aa=ad
goto U
}
goto n
M:B=0
goto k
j:B=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto k
O:A=1
am=aj-A
if am!=0{y=y+A
z=z+A
aj=am
goto N
}
goto j
Q:ao= *_i32(a,uint32(l2)+312)
if ao==0{goto W
}
bi= *_i32(a,uint32(l2)+328)
C=bi
D=ao-1
X:ap= *_i32(a,uint32(C))
aq=base.B2i32(ap==g)
if ap==g{q=aq
goto f
}
if D!=0{C=C+4
D=D-1
goto X
}
q=aq
goto f
W:at=0
goto S
s:aw=base.B2i32(l0==l2)
goto t
u:bl= *(*int32)(unsafe.Add(a,_consts[88]))
ax= *_i32(a,uint32(c))
if uint32(int32(uint32(ax-1)>>2))<uint32(bl){goto Y
}
Z:bn=Fn12027(m,c,0,128)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
n=bn
goto d
Y:bm= *(*int32)(unsafe.Add(a,_consts[78]))
ay= *_i32(a,uint32(bm+ax))
if ay!=0{i=ay
goto A
}
goto Z
g:bx=Fn12027(m,c,0,128)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
n=bx
goto d
v:aC=20
aD=c+aC
aE=aB+aC
if aD==aE{goto aa
}
if h==0{goto p
}
F=aD
G=aE
aF=h
ab:bp=int32(*_u8(a,uint32(F)))
aG=int32(*_u8(a,uint32(bp)+uint32(_consts[21])))
bq=int32(*_u8(a,uint32(G)))
aH=int32(*_u8(a,uint32(bq)+uint32(_consts[21])))
if aG==aH{goto ac
}
I=aG-aH
q:if I==0{n=l0
goto d
}
br= *_i32(a,uint32(c)+16)
bs= *(*int32)(unsafe.Add(a,_consts[73]))
d=br
aJ=bs
goto w
aa:I=0
goto q
p:I=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto q
ac:H=1
aI=aF-H
if aI!=0{F=F+H
G=G+H
aF=aI
goto ab
}
goto p
x:N=0
goto i
h:N=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto i
z:L=1
aR=aO-L
if aR!=0{J=J+L
K=K+L
aO=aR
goto y
}
goto h
B:aS= *_i32(a,uint32(l2)+312)
if aS==0{goto ad
}
bA= *_i32(a,uint32(l2)+328)
O=bA
P=aS-1
ae:aT= *_i32(a,uint32(O))
aU=base.B2i32(aT==i)
if aT==i{s=aU
goto e
}
if P!=0{O=O+4
P=P-1
goto ae
}
s=aU
goto e
ad:aX=0
goto D
}
func Fn12106(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,U,f,j,V,k,W,g,z,X,l,Y,A,Z,n int32
var b,aa,B,o,ab,C,ac,d,D,ad,E,ae,af,ag,c,ah int32
var p,q,F,ai,aj,ak,r,al,G,s,t,am,H,u,an,I int32
var v,ao,J,ap,aq,e,K,ar,h,as,at,L,au,N,w,O int32
var i,av,aw,P,ax,Q,ay,R,S,az int32
var T int64
x=0
y= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(y)+88)
if U==x{goto e
}
f=y
j=x
i:V= *_i32(a,uint32(f)+96)
k=V+j*12
W= *_i32(a,uint32(k)+4)
if uint32(l1)<uint32(W){goto e
}
g= *_i32(a,uint32(k)+8)
if uint32(g)<=uint32(l1){goto a
}
if base.B2i32(l2!=0)&base.B2i32(uint32(l2)<uint32(g))!=0{goto a
}
z= *_i32(a,uint32(k))
if l2==0{goto c
}
X= *_i32(a,uint32(f)+68)
l=X+g*28
Y=int32(*_u8(a,uint32(l)+16))
if Y&1==0{goto c
}
A=int32(*_u8(a,uint32(l)+24))
if base.B2i32(A!=127)&base.B2i32(A!=70)!=0{goto c
}
Z= *_i32(a,uint32(l)+8)
if uint32(l2)<uint32(Z+g){goto a
}
c:n=z& -8
b=l0+n
switch z&7{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
default:}
a:R=j+1
S= *_i32(a,uint32(l0)+12)
az= *_i32(a,uint32(S)+88)
if uint32(R)<uint32(az){f=S
j=R
goto i
}
e:return
l:ay= *(*int32)(unsafe.Add(a,_consts[89]))
if ay&-4438!=0{goto a
}
T= *_i64(a,uint32(b))
if T&-4438==0{goto a
}
*(*uint32)(unsafe.Add(a,_consts[89]))=uint32(T)
goto a
m:aq= *_i32(a,uint32(f)+68)
e=aq+l1*28
o:K=int32(*_u8(a,uint32(e+24)))
if K&254==54{goto p
}
q:e=e-28
goto o
k:ag=int32(*_u8(a,uint32(b)+8))
if ag==7{goto d
}
c= *_i32(a,uint32(b)+12)
if c== -1{goto d
}
ah= *(*int32)(unsafe.Add(a,_consts[90]))
p=ah+c*12
q= *_i32(a,uint32(p))
if 4294967293<uint32(q-1){goto f
}
F=int32(*_u8(a,uint32(q)+10))
if F==255{goto f
}
ai=F-1
*_u8(a,uint32(q)+10)=uint8(ai)
f: *_i32(a,uint32(p))=0
aj= *_i32(a,uint32(p)+8)
if c!=aj{goto r
}
s:ak= *(*int32)(unsafe.Add(a,_consts[91]))
if ak-1==c{goto t
}
d:an=int32(*_u8(a,uint32(b)+9))
I=0
*_i32(a,uint32(b)+8)=I
if an<<8==I{goto a
}
v= *_i32(a,uint32(b))
ao= *_i32(a,uint32(v))
J=ao-1
*_i32(a,uint32(v))=J
if J!=0{goto a
}
Fn13802(m,v)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto a
n:d= *_i32(a,uint32(b))
D= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=D|256
ad= *_i32(a,uint32(d))
E=ad-1
*_i32(a,uint32(d))=E
if E==0{goto u
}
if D&-1008!=0{goto a
}
Fn13207(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
j:aa=int32(*_u8(a,uint32(b)+9))
B=0
*_i32(a,uint32(b)+8)=B
if aa<<8==B{goto a
}
o= *_i32(a,uint32(b))
ab= *_i32(a,uint32(o))
C=ab-1
*_i32(a,uint32(o))=C
if C!=0{goto a
}
Fn13802(m,o)
a=m.M
ac=m.ExcPending
if ac==0{goto a
}
b:return
u:Fn13596(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
r:Fn13277(m,c)
a=m.M
goto s
t:r=0
if c==r{u=r
goto g
}
al= *(*int32)(unsafe.Add(a,_consts[90]))
G=12
s=c
t=al+c*G-G
v:am= *_i32(a,uint32(t))
if am!=0{goto w
}
H=s-1
if H!=0{s=H
t=t-12
goto v
}
u=r
g: *(*int32)(unsafe.Add(a,_consts[91]))=u
goto d
w:u=s
goto g
x:if K==54{goto y
}
N= *_i32(a,uint32(e+16))
w=l0+(n+N<<2)
O=N+1
z:i= *_i32(a,uint32(w))
av=int32(*_u8(a,uint32(i)+4))
if av&64!=0{goto h
}
aw= *_i32(a,uint32(i))
P=aw-1
*_i32(a,uint32(i))=P
if P!=0{goto h
}
Fn11415(m,i)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
h:Q=O-1
if Q!=0{w=w-4
O=Q
goto z
}
goto a
p:ar= *_i32(a,uint32(e+12))
if ar==n{goto x
}
goto q
y:h= *_i32(a,uint32(b))
as=int32(*_u8(a,uint32(h)+4))
if as&64!=0{goto a
}
at= *_i32(a,uint32(h))
L=at-1
*_i32(a,uint32(h))=L
if L!=0{goto a
}
Fn11415(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
goto a
}
func Fn12364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,c,s,t,u,F,G,g,h,v,w,H,I,b int32
var j,J,K,k,L,N,O,d,l,P,Q,i,R,S,T,U int32
var n,x,V,W,e,o,X,Y,Z,aa,ab,ac,f,ad,p,ae int32
var af,q,y,ag,ah,ai,aj,z,ak,al,am,r,an,A,ao,B int32
var ap,aq,ar int32
_=ab
C=m.G0
D=m.G4
if C-D<65536{goto i
}
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(l0))=l1
s=0
*_i32(a,uint32(c)+8)=s
*_i64(a,uint32(c))=0
t= *_i32(a,uint32(l1)+8)
u=l0+t
F=int32(*_u8(a,uint32(u)+8))
if F==s{goto j
}
g=u
k:h= *_i32(a,uint32(l1)+32)
v=int32(*_u8(a,uint32(l1)+53))
if v&6!=0{goto l
}
switch v-1{case 0:goto m
default:b=0
case 7:goto n
}
d:j= *_i32(a,uint32(l0)+16)
J=int32(*_u8(a,uint32(g)+8))
if J==6{goto o
}
k=Fn13649(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if k!=0{d=k
l=k
goto f
}
N=int32(*_u8(a,uint32(l1)+27))
if N&6==0{goto b
}
O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=0
b:al=int32(*_u8(a,uint32(l1)+53))
if al&6==0{goto e
}
am= *_i32(a,uint32(l1)+32)
r=l0+am
an=int32(*_u8(a,uint32(r)+9))
if an==0{goto e
}
A= *_i32(a,uint32(r))
ao= *_i32(a,uint32(A))
B=ao-1
*_i32(a,uint32(A))=B
if B!=0{goto e
}
ap= *_i32(a,uint32(r))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:ar= *_i32(a,uint32(l0))
m.G0=c+16
return ar+56
i:base.Wasm_trap_unreachable()
for{}
j:Fn12090(m,t,l0)
a=m.M
G=m.ExcPending
if G==0{g=28089048
goto k
}
a:return 0
l:b=l0+h
goto d
n:w=l0+h
H=int32(*_u8(a,uint32(w)+8))
if H!=0{b=w
goto d
}
Fn12090(m,h,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=28089048
goto d
m:b=h
goto d
f:P= *_i32(a,uint32(j)+20)
Q= *_i32(a,uint32(P)+36)
i=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,l,2,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if i!=0{goto p
}
Fn12359(m,j,l,c,b,l1,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:if d==0{goto b
}
ai=int32(*_u8(a,uint32(d)+4))
if ai&64!=0{goto b
}
aj= *_i32(a,uint32(d))
z=aj-1
*_i32(a,uint32(d))=z
if z!=0{goto b
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
o:K= *_i32(a,uint32(g))
d=0
l=K
goto f
p:S=int32(*_u8(a,uint32(i)+8))
switch S-10{case 0:goto q
default:e=i
case 5:goto r
}
s:o= *_i32(a,uint32(c)+8)
if o==0{goto g
}
X= *_i32(a,uint32(o)+28)
if X&33554431==0{goto g
}
Fn12358(m,o,e,b,l1,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=e
h:ad=int32(*_u8(a,uint32(l1)+27))
if ad==0{goto c
}
p= *_i32(a,uint32(f))
ae= *_i32(a,uint32(f)+4)
af= *_i32(a,uint32(l1)+12)
q=l0+af
y= *_i32(a,uint32(f)+8)
*_i32(a,uint32(q)+8)=y
*_i32(a,uint32(q)+4)=ae
*_i32(a,uint32(q))=p
if y&65280==0{goto c
}
ag= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ag+1
goto c
q:n= *_i32(a,uint32(i))
x=n+8
V= *_i32(a,uint32(n)+24)
if V==0{e=x
goto s
}
Fn12339(m,n,b,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=x
goto h
r:T=int32(*_u8(a,uint32(l1)+27))
if T==0{goto c
}
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=1
goto c
g:Z= *_i32(a,uint32(l1)+16)
aa= *_i32(a,uint32(Z<<2)+uint32(_consts[92]))
ab=m.T0[aa].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=e
goto h
}
func Fn12440(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,f,g,B,C,D,E,b,F,G,j,H,q,I,r,J int32
var K,L,N,h,k,O,s,P,l,Q,R,S,T,U,i,t int32
var V,u,W,X,Y,n,Z,aa,ab,o,v,ac,w,ad,ae,d int32
var af,ag,x,ah,ai,aj,p,c,ak,al,am,y,an,ao,z,ap int32
var e int32
var aq,ar,as,at,au int64
A=m.G0
f=A-16
m.G0=f
*_i32(a,uint32(l0))=l1
g=l0+4
B= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(B))
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l1)+12)
b=Fn12109(m,g,C,f+12,D+E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto g
}
N= *_i32(a,uint32(g))
h= *_i32(a,uint32(N)+12)
k= *_i32(a,uint32(f)+12)
if uint32(k)<=12{goto h
}
i=k-1
t= *_i32(a,uint32(h)+20)
if uint32(t)<=uint32(i){goto i
}
u=i
j:W= *_i32(a,uint32(h)+28)
X=int32(*_u8(a,uint32(W+u*20)+11))
if X&6==0{goto d
}
Y= *_i32(a,uint32(l1)+4)
n=l0+Y
ar= *_i64(a,uint32(n))
Z= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+8)=Z
*_i64(a,uint32(b))=ar
aa=int32(*_u8(a,uint32(n)+8))
if aa!=10{goto k
}
l:e=l1+28
b:m.G0=f+16
return e
a:return 0
g:G= *_i32(a,uint32(l1)+4)
j=l0+G
H=int32(*_u8(a,uint32(j)+9))
if H==0{goto f
}
q= *_i32(a,uint32(j))
I= *_i32(a,uint32(q))
r=I-1
*_i32(a,uint32(q))=r
if r!=0{goto f
}
J= *_i32(a,uint32(j))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f:L= *_i32(a,uint32(l0))
e=L
goto b
d:aj= *_i32(a,uint32(l1)+4)
p=l0+aj
c= *_i32(a,uint32(p))
ak=int32(*_u8(a,uint32(p)+8))
if ak==10{goto m
}
au= *_i64(a,uint32(p)+4)
*_i64(a,uint32(b)+4)=au
*_i32(a,uint32(b))=c
c:e=l1+28
goto b
e: *_i32(a,uint32(l0))=l1
d=Fn11437(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(d))=111669149697
as= *_i64(a,uint32(b))
ag= *_i32(a,uint32(b)+8)
x=0
*_i32(a,uint32(d)+24)=x
*_i32(a,uint32(d)+16)=ag
*_i64(a,uint32(d)+8)=as
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=d
Fn13870(m,8,8990083,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0))
e=ai+28
goto b
h:O= *_i32(a,uint32(h))
s=k<<1
if int32(uint32(O)>>(uint(s)%32))&192==0{goto d
}
P= *_i32(a,uint32(l1)+4)
l=l0+P
aq= *_i64(a,uint32(l))
Q= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+8)=Q
*_i64(a,uint32(b))=aq
R=int32(*_u8(a,uint32(l)+8))
if R!=10{goto n
}
o:e=l1+28
goto b
n:S= *_i32(a,uint32(g))
T= *_i32(a,uint32(S)+12)
U= *_i32(a,uint32(T))
if int32(uint32(U)>>(uint(s)%32))&128==0{goto e
}
goto o
i:V=int32(*_u8(a,uint32(h)+5))
if V&64==0{goto d
}
u=t
goto j
k:ab= *_i32(a,uint32(g))
o= *_i32(a,uint32(ab)+12)
v= *_i32(a,uint32(o)+20)
if uint32(v)<=uint32(i){goto p
}
w=i
q:ad= *_i32(a,uint32(o)+28)
ae=int32(*_u8(a,uint32(ad+w*20)+11))
if ae&4==0{goto e
}
goto l
p:ac=int32(*_u8(a,uint32(o)+5))
if ac&64==0{goto e
}
w=v
goto q
m:at= *_i64(a,uint32(c)+8)
al= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=al
*_i64(a,uint32(b))=at
am= *_i32(a,uint32(c))
y=am-1
*_i32(a,uint32(c))=y
if y==0{goto r
}
ao=int32(*_u8(a,uint32(b)+9))
if ao==0{goto c
}
z= *_i32(a,uint32(b))
ap= *_i32(a,uint32(z))
*_i32(a,uint32(z))=ap+1
goto c
r:Fn11458(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
goto c
}
func Fn12497(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,P,Q,r,s,R,S,k,T,U,V,W,X,t int32
var Y,d,Z,aa,ab,u,ac,ad,b,ae,h,af,ag,ah,ai,l int32
var aj,c,f,ak,v,w,n,al,am,x,y,an,ao,ap,aq,z int32
var A,o,ar,B,C,i,D,as,E,F,G,H,I,p,at,q int32
var au,av,e,J,K,aw,j,ax,g,ay int32
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l0)+40)
Q= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(P+Q))
if r==0{goto e
}
t=r
f:Y= *_i32(a,uint32(l1)+12)
d=l0+Y
Z=Fn11547(m,d,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto g
}
u= *_i32(a,uint32(d))
ac= *_i32(a,uint32(u)+20)
ad= *_i32(a,uint32(ac)+64)
b=m.T0[ad].(func(*base.Module,int32)int32)(m,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if b==0{goto h
}
w=int32(*_u8(a,uint32(b)))
if w==2{goto i
}
z=w
j:A= *_i32(a,uint32(d))
o= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(b)+44)
B=o+ar+3
if z&255==1{G=o
H=A
I=B
goto k
}
C=B
i=o
D=A
l:as= *_i32(a,uint32(b)+60)
E= *_i32(a,uint32(b)+20)
if uint32(E)<uint32(i){goto m
}
F=i
n:G=i
H=D
I=as+C-F
k:p=I<<4
at= *(*int32)(unsafe.Add(a,_consts[93]))
q= *(*int32)(unsafe.Add(a,_consts[94]))
if uint32(at-q)<uint32(p){goto o
}
*(*int32)(unsafe.Add(a,_consts[94]))=q+p
e=q
J=2097928
p: *_i32(a,uint32(e)+28)=G
*_i32(a,uint32(e)+24)=J
*_i32(a,uint32(e)+16)=H
*_i32(a,uint32(e)+12)=b
K= *_i32(a,uint32(d))
aw= *_i32(a,uint32(K))
*_i32(a,uint32(K))=aw+1
j=e
c:ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+32)=ax
*_i32(a,uint32(l0)+4)=j
g=l1+28
b:ay=m.G0
m.G0=ay+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:s= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(s))
S= *_i32(a,uint32(s)+16)
k=Fn12039(m,R,S,512)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if k==0{goto q
}
W= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(W+X))=k
t=k
goto f
a:return 0
q:U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=0
V= *_i32(a,uint32(l0))
g=V
goto b
g: *_i32(a,uint32(d)+8)=0
ab= *_i32(a,uint32(l0))
g=ab
goto b
h:h= *_i32(a,uint32(l1)+16)
if h!=0{goto r
}
af=int32(*_u8(a,uint32(l1)+52))
if af==60{ag= *_i32(a,uint32(l0))
g=ag+56
goto b
}
r:ah= *(*int32)(unsafe.Add(a,_consts[39]))
if ah!=0{goto s
}
l=h<<4+48
aj= *(*int32)(unsafe.Add(a,_consts[93]))
c= *(*int32)(unsafe.Add(a,_consts[94]))
if uint32(aj-c)<uint32(l){goto t
}
*(*int32)(unsafe.Add(a,_consts[94]))=c+l
*_i32(a,uint32(c)+12)=23690928
*_i32(a,uint32(c)+28)=h
v=0
*_i32(a,uint32(c)+24)=v
*_i32(a,uint32(c)+16)=v
j=c
goto c
s:ai= *_i32(a,uint32(l0))
g=ai
goto b
t:f=Fn12045(m,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(f)+28)=h
*_i32(a,uint32(f)+24)=262144
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=23690928
j=f
goto c
i:n= *_i32(a,uint32(b)+36)
if n&1!=0{goto u
}
x=n
v:if x!=0{goto w
}
Fn12102(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(b)))
z=aq
goto j
u:al= *(*int32)(unsafe.Add(a,_consts[78]))
am= *_i32(a,uint32(al+n))
x=am
goto v
w:y= *_i32(a,uint32(l1)+16)
an= *_i32(a,uint32(b)+44)
ao= *_i32(a,uint32(d))
C=y+an+3
i=y
D=ao
goto l
m:F=E
goto n
o:au=Fn12045(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=au
J=2360072
goto p
}
func Fn12505(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,e,c,V,x,W,X,g,y,f,o,l,Y,p,q,j int32
var z,r,A,B,C,s,Z,D,E,F,aa,i,ab,ac,ad,G int32
var ae,H,af,ag,ah,ai,k,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,I,av,J,aw,ax,ay,az,aA,aB,aC,t,aD,K int32
var aE,L,aF,aG,aH,N int32
var O,u,P,v,n,aI,aJ,h,Q,aK,d,R int64
var b,S,w,T float64
_,_=al,aA
U=m.G0
e=U-32
m.G0=e
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
V=int32(*_u8(a,uint32(c)+9))
if V!=0{goto i
}
j:X= *_i32(a,uint32(l1)+8)
g=l0+X
y=int32(*_u8(a,uint32(g)+8))
if y!=6{goto k
}
f= *_i32(a,uint32(g))
o=int32(*_i8(a,uint32(f)+20))
if 57<o{k=f
goto c
}
l= *_i32(a,uint32(f)+16)
if o<=47{goto l
}
m:p=f+20
q=e+24
j=0
z=int32(*_u8(a,uint32(p)))
r=base.B2i32(z==45)
A=p+r
O=int64(*_i8(a,uint32(A)))
if base.B2i32(1<uint32(l))&base.B2i32(O==48)!=0{i=j
goto d
}
if 19<l-r{i=j
goto d
}
u=O-48
*_i64(a,uint32(q))=u
if z==45{goto n
}
B=1
o:if l!=B{goto p
}
n=u
q:aa=int32(*_u8(a,uint32(p)))
if aa==45{goto r
}
if n<0{i=j
goto d
}
s:i=1
d:if i==0{k=f
goto c
}
aI= *_i64(a,uint32(e)+24)
R=aI
t:ay= *_i32(a,uint32(l1)+12)
az= *_i32(a,uint32(l0+ay))
aA=Fn13303(m,az,R,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:aC= *_i32(a,uint32(l1)+8)
t=l0+aC
aD=int32(*_u8(a,uint32(t)+9))
if aD==0{goto f
}
K= *_i32(a,uint32(t))
aE= *_i32(a,uint32(K))
L=aE-1
*_i32(a,uint32(K))=L
if L!=0{goto f
}
aF= *_i32(a,uint32(t))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f:aH= *_i32(a,uint32(l0))
N=aH+28
u:m.G0=e+32
return N
i:x= *_i32(a,uint32(c))
W= *_i32(a,uint32(x))
*_i32(a,uint32(x))=W+1
goto j
b: *_i64(a,uint32(e)+24)=d
R=d
goto t
v:Fn12533(m,g)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(c)+9))
if au==0{goto e
}
I= *_i32(a,uint32(c))
av= *_i32(a,uint32(I))
J=av-1
*_i32(a,uint32(I))=J
if J!=0{goto e
}
aw= *_i32(a,uint32(c))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto e
w:aq= *_i32(a,uint32(g))
Q= *_i64(a,uint32(aq)+8)
*_i64(a,uint32(e)+8)=Q
*_i64(a,uint32(e))=Q
Fn13870(m,2,9531794,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(g))
aK= *_i64(a,uint32(as)+8)
d=aK
goto b
x:d=1
goto b
y:d=0
goto b
z:b= *_f64(a,uint32(g))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto A
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto B
}
h=base.I64_trunc_sat_f64_s(b)
g:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{d=h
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
ap=m.ExcPending
if ap!=0{goto a
}
d=h
goto b
c:aj= *_i32(a,uint32(l1)+12)
ak= *_i32(a,uint32(l0+aj))
al=Fn13286(m,ak,k,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
C:Fn13870(m,8192,9081252,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[39]))
if ac!=0{goto D
}
ai= *(*int32)(unsafe.Add(a,_consts[48]))
k=ai
goto c
E:aJ= *_i64(a,uint32(g))
d=aJ
goto b
k:switch y-1{case 0:goto C
case 1:goto y
case 2:goto x
case 3:goto E
case 4:goto z
default:goto v
case 8:goto w
}
l:if o!=45{k=f
goto c
}
Y=int32(*_u8(a,uint32(f)+21))
if uint32((Y-58)&255)<246{k=f
goto c
}
goto m
n:B=2
goto o
p:C=r^ -1+l
P=u
s=A+1
F:Z=int32(*_u8(a,uint32(s)))
D=Z-48
if 9<uint32(D&255){i=j
goto d
}
v=P*10+base.I64_extend_i32_u(D)&255
*_i64(a,uint32(q))=v
E=1
F=C-E
if F!=0{C=F
P=v
s=s+E
goto F
}
n=v
goto q
r:if n-1<0{i=j
goto d
}
*_i64(a,uint32(q))=0-n
goto s
a:return 0
D:ad=int32(*_u8(a,uint32(c)+9))
if ad==0{goto h
}
G= *_i32(a,uint32(c))
ae= *_i32(a,uint32(G))
H=ae-1
*_i32(a,uint32(G))=H
if H!=0{goto h
}
af= *_i32(a,uint32(c))
Fn13802(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
h:ah= *_i32(a,uint32(l0))
N=ah
goto u
A:Fn13653(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
h=0
goto g
B:Fn13653(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
S=float64(1.8446744073709552e+19)
w=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),S)),b)
if base.F64_lt(w,float64(0))!=0{goto G
}
T=w
H:h=base.I64_trunc_sat_f64_u(T)
goto g
G:T=base.F64_add(w,S)
goto H
}
func Fn12608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,c,H,k,I,J,f,t,u,K,L,g,N,O int32
var b,v,w,P,x,i,Q,R,y,S,d,l,T,U,n,V int32
var W,X,e,Y,Z,j,aa,ab,ac,ad,ae,o,z,p,af,ag int32
var ah,ai,A,aj,ak,al,B,am,q,an,C,ao,h,ap,r,s int32
var aq,D,ar,as,at int32
var au int64
E=m.G0
F=m.G4
if E-F<65536{goto h
}
G=m.G0
c=G-16
m.G0=c
*_i32(a,uint32(l0))=l1
H= *_i32(a,uint32(l1)+4)
k=l0+H
I=int32(*_u8(a,uint32(k)+8))
if I==12{goto i
}
f=k
j:t= *_i32(a,uint32(l1)+8)
u=l0+t
K=int32(*_u8(a,uint32(u)+8))
if K==0{goto k
}
g=u
l:N= *_i32(a,uint32(l1)+16)
O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+O
v=int32(*_u8(a,uint32(f)+8))
if v!=8{goto m
}
x=f
n:i= *_i32(a,uint32(x))
Q=int32(*_u8(a,uint32(g)+8))
if Q==6{goto o
}
y=Fn13655(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
d=y
l=y
p:T= *_i32(a,uint32(i)+20)
U= *_i32(a,uint32(T)+36)
n=m.T0[U].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l,1,c)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if n==0{goto q
}
ae=int32(*_u8(a,uint32(n)+8))
if ae!=15{o=n
goto d
}
*_i32(a,uint32(b)+8)=15
a:if d==0{goto c
}
ah=int32(*_u8(a,uint32(d)+4))
if ah&64!=0{goto c
}
ai= *_i32(a,uint32(d))
A=ai-1
*_i32(a,uint32(d))=A
if A!=0{goto c
}
Fn11415(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
c:al= *_i32(a,uint32(l1)+4)
B=l0+al
am=int32(*_u8(a,uint32(B)+9))
if am==0{goto e
}
q= *_i32(a,uint32(B))
an= *_i32(a,uint32(q))
C=an-1
*_i32(a,uint32(q))=C
if C!=0{goto e
}
ao= *_i32(a,uint32(l1)+12)
h=l0+ao
ap=int32(*_u8(a,uint32(h)+8))
if ap!=12{goto f
}
r= *_i32(a,uint32(h))
s= *_i32(a,uint32(r))
aq= *_i32(a,uint32(r)+4)
D= *_i32(a,uint32(r)+8)
*_i32(a,uint32(h)+8)=D
*_i32(a,uint32(h)+4)=aq
*_i32(a,uint32(h))=s
if D&65280==0{goto f
}
ar= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ar+1
f:Fn13802(m,q)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
e:at= *_i32(a,uint32(l0))
m.G0=c+16
return at+28
h:base.Wasm_trap_unreachable()
for{}
i:J= *_i32(a,uint32(k))
f=J
goto j
k:Fn12090(m,t,l0)
a=m.M
L=m.ExcPending
if L==0{g=28089048
goto l
}
b:return 0
g:Fn12307(m,f,g,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=o
z=N&3
if z==0{goto a
}
p= *_i32(a,uint32(c)+8)
if p==0{goto a
}
af= *_i32(a,uint32(p)+28)
if af&33554431==0{goto a
}
Fn12089(m,b,o,p,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
m:if v!=10{goto g
}
w= *_i32(a,uint32(f))
P=int32(*_u8(a,uint32(w)+16))
if P!=8{goto g
}
x=w+8
goto n
o:R= *_i32(a,uint32(g))
d=0
l=R
goto p
q:W= *_i32(a,uint32(i)+20)
X= *_i32(a,uint32(W)+20)
e=m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l,1,c,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if b==e{goto r
}
ad= *(*int32)(unsafe.Add(a,_consts[39]))
if ad==0{o=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto a
r:Z=int32(*_u8(a,uint32(e)+8))
if Z!=10{goto a
}
j= *_i32(a,uint32(e))
aa= *_i32(a,uint32(j))
if aa!=1{goto a
}
au= *_i64(a,uint32(j)+8)
ab= *_i32(a,uint32(j)+16)
*_i32(a,uint32(e)+8)=ab
*_i64(a,uint32(e))=au
Fn11458(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
goto a
}
func Fn12707(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,c,J,i,s,t,K,j,u,L,N,b,v,w int32
var O,x,g,k,P,Q,y,R,d,l,S,T,n,U,V,W int32
var e,X,Y,h,Z,aa,ab,ac,ad,z,ae,af,A,ag,ah,o int32
var ai,B,aj,C,ak,al,am,D,an,p,ao,E,ap,f,aq,q int32
var r,ar,F,as,at,au int32
var av int64
G=m.G0
H=m.G4
if G-H<65536{goto h
}
I=m.G0
c=I-16
m.G0=c
*_i32(a,uint32(l0))=l1
J= *_i32(a,uint32(l1)+4)
i=l0+J
s=int32(*_u8(a,uint32(i)+8))
if s==12{goto i
}
j=i
u=s
j:L= *_i32(a,uint32(l1)+8)
N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+N
v=u&255
if v!=8{goto k
}
x=j
l:g= *_i32(a,uint32(x))
k=l0+L
P=int32(*_u8(a,uint32(k)+8))
if P==6{goto m
}
y=Fn13655(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=y
l=y
n:S= *_i32(a,uint32(g)+20)
T= *_i32(a,uint32(S)+36)
n=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,l,5,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if n==0{goto o
}
ad=int32(*_u8(a,uint32(n)+8))
switch ad{case 0:goto p
default:z=n
case 15:goto q
}
r: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=z
b:if d==0{goto c
}
ae=int32(*_u8(a,uint32(d)+4))
if ae&64!=0{goto c
}
af= *_i32(a,uint32(d))
A=af-1
*_i32(a,uint32(d))=A
if A!=0{goto c
}
Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:ah= *_i32(a,uint32(l1)+8)
o=l0+ah
ai=int32(*_u8(a,uint32(o)+9))
if ai==0{goto d
}
B= *_i32(a,uint32(o))
aj= *_i32(a,uint32(B))
C=aj-1
*_i32(a,uint32(B))=C
if C!=0{goto d
}
ak= *_i32(a,uint32(o))
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:am= *_i32(a,uint32(l1)+4)
D=l0+am
an=int32(*_u8(a,uint32(D)+9))
if an==0{goto e
}
p= *_i32(a,uint32(D))
ao= *_i32(a,uint32(p))
E=ao-1
*_i32(a,uint32(p))=E
if E!=0{goto e
}
ap= *_i32(a,uint32(l1)+12)
f=l0+ap
aq=int32(*_u8(a,uint32(f)+8))
if aq!=12{goto f
}
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q))
ar= *_i32(a,uint32(q)+4)
F= *_i32(a,uint32(q)+8)
*_i32(a,uint32(f)+8)=F
*_i32(a,uint32(f)+4)=ar
*_i32(a,uint32(f))=r
if F&65280==0{goto f
}
as= *_i32(a,uint32(r))
*_i32(a,uint32(r))=as+1
f:Fn13802(m,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e:au= *_i32(a,uint32(l0))
m.G0=c+16
return au+28
h:base.Wasm_trap_unreachable()
for{}
i:t= *_i32(a,uint32(i))
K=int32(*_u8(a,uint32(t)+8))
j=t
u=K
goto j
g: *_i32(a,uint32(b)+8)=1
goto c
k:if v!=10{goto g
}
w= *_i32(a,uint32(j))
O=int32(*_u8(a,uint32(w)+16))
if O!=8{goto g
}
x=w+8
goto l
m:Q= *_i32(a,uint32(k))
d=0
l=Q
goto n
a:return 0
o:V= *_i32(a,uint32(g)+20)
W= *_i32(a,uint32(V)+20)
e=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,g,l,5,c,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b==e{goto s
}
ac= *(*int32)(unsafe.Add(a,_consts[39]))
if ac==0{z=e
goto r
}
*_i32(a,uint32(b)+8)=15
goto b
s:Y=int32(*_u8(a,uint32(e)+8))
if Y!=10{goto b
}
h= *_i32(a,uint32(e))
Z= *_i32(a,uint32(h))
if Z!=1{goto b
}
av= *_i64(a,uint32(h)+8)
aa= *_i32(a,uint32(h)+16)
*_i32(a,uint32(e)+8)=aa
*_i64(a,uint32(e))=av
Fn11458(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
p: *_i32(a,uint32(b)+8)=1
goto b
q: *_i32(a,uint32(b)+8)=15
goto b
}
func Fn13161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,o,c,g,h,H,I,i,p,J,v,K,L,w,N,x int32
var O,P,Q,R,j,q,S,y,T,U,z,V,A,W,X,Y int32
var b,B,Z,d,aa,ab,r,ac,ad,ae,af,C,ag,e,f,ah int32
var ai,k,s,aj,D,ak,al,E,am,an,ao,l,ap,aq,n,t int32
var ar,F,as,at,u int32
_,_=K,T
G= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
o=l0+G
c= *_i32(a,uint32(o)+12)
g= *_i32(a,uint32(o))
h= *_i32(a,uint32(g)+20)
H=int32(*_u8(a,uint32(g)+8))
if H&4!=0{goto f
}
if uint32(c)<uint32(h){goto g
}
h:T=27830836
U= *(*int32)(unsafe.Add(a,_consts[95]))
z=U-1
*(*int32)(unsafe.Add(a,_consts[95]))=z
V= *_i32(a,uint32(l1)+16)
if z==0{goto i
}
j:A=l1+V
W=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if W!=1{u=A
goto c
}
X=Fn12112(m,l0,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return X
c:return u
d: *_i32(a,uint32(o)+12)=B
Z= *_i32(a,uint32(l1)+8)
d=l0+Z
aa=int32(*_u8(a,uint32(d)+9))
if aa==0{l=d
goto e
}
ab=int32(*_u8(a,uint32(d)+8))
if ab==10{goto k
}
e=d
l:f= *_i32(a,uint32(e))
ah=int32(*_u8(a,uint32(b)+8))
if ah==10{goto m
}
k=b
n:s= *_i32(a,uint32(k))
aj= *_i32(a,uint32(k)+4)
D= *_i32(a,uint32(k)+8)
*_i32(a,uint32(e)+8)=D
*_i32(a,uint32(e)+4)=aj
*_i32(a,uint32(e))=s
if D&65280!=0{goto o
}
p:al= *_i32(a,uint32(f))
E=al-1
*_i32(a,uint32(f))=E
if E==0{goto q
}
an= *_i32(a,uint32(f)+4)
if an&-1008!=0{goto b
}
Fn13207(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:at= *_i32(a,uint32(l0))
u=at+28
goto c
r:b=i
B=p+1
goto d
f:if uint32(c)<uint32(h){goto s
}
t:K=27830836
L= *(*int32)(unsafe.Add(a,_consts[95]))
w=L-1
*(*int32)(unsafe.Add(a,_consts[95]))=w
N= *_i32(a,uint32(l1)+16)
if w==0{goto u
}
v:x=l1+N
O=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if O!=1{u=x
goto c
}
P=Fn12112(m,l0,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return P
s:I= *_i32(a,uint32(g)+16)
i=I+c<<4
p=c
w:J= *_i32(a,uint32(i+8))
if J!=0{goto r
}
v=p+1
if h!=v{i=i+16
p=v
goto w
}
goto t
u: *(*int32)(unsafe.Add(a,_consts[95]))=65536
m.Gophper.Yield(m)
a=m.M
goto v
a:return 0
x:b=j
B=q+1
goto d
g:R= *_i32(a,uint32(g)+16)
j=R+c<<5
q=c
y:S= *_i32(a,uint32(j+8))
if S!=0{goto x
}
y=q+1
if h!=y{j=j+32
q=y
goto y
}
goto h
i: *(*int32)(unsafe.Add(a,_consts[95]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:ap=int32(*_u8(a,uint32(b)+8))
if ap==10{goto z
}
n=b
A:t= *_i32(a,uint32(n))
ar= *_i32(a,uint32(n)+4)
F= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l)+8)=F
*_i32(a,uint32(l)+4)=ar
*_i32(a,uint32(l))=t
if F&65280==0{goto b
}
as= *_i32(a,uint32(t))
*_i32(a,uint32(t))=as+1
goto b
k:r= *_i32(a,uint32(d))
ac= *_i32(a,uint32(r)+24)
if ac!=0{goto B
}
C=r+8
ag=int32(*_u8(a,uint32(r)+17))
if ag==0{l=C
goto e
}
e=C
goto l
B:ad= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(ad)+4)
Fn12093(m,d,b,8,int32(uint32(ae)>>31))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
m:ai= *_i32(a,uint32(b))
k=ai+8
goto n
o:ak= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ak+1
goto p
q:Fn13802(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
z:aq= *_i32(a,uint32(b))
n=aq+8
goto A
}
func Fn13777(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,F,am,an,ao,ap,aq,ar,as,at,e,G,c,au,H,av int64
var I,aw,J,ax,K,ay,L,az,N,aA,g,h,aB,aC int64
var O,b,P,Q,R,i,S,d,j,k,l,n,o,T,U,V int32
var aD,W,X,p,q,aE,r,s,t,Y,Z,aa,u,ab,v,ac int32
var ad,aF,ae,af,w,x,aG,y,z,A,ag,ah,ai,B,aj,C int32
var ak,aH,aI,aJ,aK,aL,f,al,aM,D int32
E=5381
if 8<=uint32(l1){goto l
}
S=l1
d=l0
c=E
m:switch S-1{case 0:T=d
N=c
goto a
case 1:o=d
L=c
goto b
case 2:n=d
K=c
goto c
case 3:l=d
J=c
goto d
case 4:k=d
I=c
goto e
case 5:j=d
H=c
goto f
case 6:goto n
default:g=c
}
o:h=g|int64(-9223372036854775807-1)
U= *(*int32)(unsafe.Add(a,_consts[97]))
V=base.I32_wrap_i64(g)
aD= *(*int32)(unsafe.Add(a,_consts[98]))
W= *_i32(a,uint32(U+(V|aD)<<2))
if W!= -1{goto p
}
q:ad= *(*int32)(unsafe.Add(a,_consts[99]))
aF= *(*int32)(unsafe.Add(a,_consts[100]))
ae= *_i32(a,uint32(ad+(aF|V)<<2))
if ae!= -1{goto r
}
s:aH=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if aH==1{goto t
}
aK=Fn11465(m,l1,1,24)
a=m.M
aL=m.ExcPending
if aL!=0{goto u
}
f=aK
v:if f==0{goto w
}
*_i32(a,uint32(f)+16)=l1
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
al=f+20
if l1!=0{goto x
}
y: *_i64(a,uint32(f)+8)=h
aM=0
*_u8(a,uint32(l1+al))=uint8(aM)
D=f
g:return D
l:O=l1
b=l0
F=E
z:P=7
am=int64(*_i8(a,uint32(b+P)))
an=int64(*_i8(a,uint32(b+6)))
ao=int64(*_i8(a,uint32(b+5)))
ap=int64(*_i8(a,uint32(b+4)))
aq=int64(*_i8(a,uint32(b+3)))
ar=int64(*_i8(a,uint32(b+2)))
as=int64(*_i8(a,uint32(b+1)))
at=int64(*_i8(a,uint32(b)))
e=33
G=am+(an+(ao+(ap+(aq+(ar+(as+(at+F*e)*e)*e)*e)*e)*e)*e)*e
Q=8
R=b+Q
i=O-Q
if uint32(P)<uint32(i){O=i
b=R
F=G
goto z
}
S=i
d=R
c=G
goto m
a:aA=int64(*_i8(a,uint32(T)))
g=aA+N*33
goto o
b:az=int64(*_i8(a,uint32(o)))
T=o+1
N=az+L*33
goto a
c:ay=int64(*_i8(a,uint32(n)))
o=n+1
L=ay+K*33
goto b
d:ax=int64(*_i8(a,uint32(l)))
n=l+1
K=ax+J*33
goto c
e:aw=int64(*_i8(a,uint32(k)))
l=k+1
J=aw+I*33
goto d
f:av=int64(*_i8(a,uint32(j)))
k=j+1
I=av+H*33
goto e
n:au=int64(*_i8(a,uint32(d)))
j=d+1
H=au+c*33
goto f
p:X=W
A:p=X+U
aB= *_i64(a,uint32(p)+16)
if aB!=h{goto h
}
q= *_i32(a,uint32(p)+24)
aE= *_i32(a,uint32(q)+16)
if aE!=l1{goto h
}
r=0
if l1==r{v=r
goto i
}
s=q+20
t=l0
Y=l1
B:Z=int32(*_u8(a,uint32(s)))
aa=int32(*_u8(a,uint32(t)))
if Z==aa{goto C
}
v=Z-aa
i:if v==0{D=q
goto g
}
h:ac= *_i32(a,uint32(p)+12)
if ac!= -1{X=ac
goto A
}
goto q
C:u=1
ab=Y-u
if ab!=0{s=s+u
t=t+u
Y=ab
goto B
}
v=r
goto i
r:af=ae
D:w=af+ad
aC= *_i64(a,uint32(w)+16)
if aC!=h{goto j
}
x= *_i32(a,uint32(w)+24)
aG= *_i32(a,uint32(x)+16)
if aG!=l1{goto j
}
y=0
if l1==y{C=y
goto k
}
z=x+20
A=l0
ag=l1
E:ah=int32(*_u8(a,uint32(z)))
ai=int32(*_u8(a,uint32(A)))
if ah==ai{goto F
}
C=ah-ai
k:if C==0{D=x
goto g
}
j:ak= *_i32(a,uint32(w)+12)
if ak!= -1{af=ak
goto D
}
goto s
F:B=1
aj=ag-B
if aj!=0{z=z+B
A=A+B
ag=aj
goto E
}
C=y
goto k
t:aI=Fn11476(m,l1,1,24)
a=m.M
aJ=m.ExcPending
if aJ==0{f=aI
goto v
}
u:return 0
w:return 0
x:base.MemoryCopy(m,al,l0,l1)
goto y
}
func Fn14023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,c,E,F,q,G,H,j,b,I,h,J,r,d,K,i int32
var s,t,u,k,e,v,L,w,N,x,l,O,n,P,Q,R int32
var y,z,A,S,o,f,T,U,B,V,W,p,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,g int32
var C,aj,ak,al int64
_,_,_,_,_,_=Q,X,ac,ad,ag,ai
D=m.G0
c=D-32
m.G0=c
E= *(*int32)(unsafe.Add(a,_consts[102]))
if E<=l0{goto e
}
F= *(*int32)(unsafe.Add(a,_consts[103]))
q=F+l0*12
G=int32(*_u8(a,uint32(q)))
if G!=1{goto e
}
H=int32(*_u8(a,uint32(q)+2))
if H!=1{goto k
}
e: *(*int32)(unsafe.Add(a,_consts[7]))=57
g= -1
b:m.G0=c+32
return g
k:j= -1
b=Fn14064(m,8511363,67108864,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b<0{g=j
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[102]))
if b<h{goto l
}
if h!=0{goto m
}
r=64
n:d=r
o:if d<=b{d=d<<1
goto o
}
K= *(*int32)(unsafe.Add(a,_consts[103]))
i=Fn38025(m,K,d*12)
a=m.M
if i==0{goto p
}
s= *(*int32)(unsafe.Add(a,_consts[102]))
t=(d-s)*12
if t!=0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[102]))=d
*(*int32)(unsafe.Add(a,_consts[103]))=i
u=d
k=i
s:e=k+b*12
*_i64(a,uint32(e))=0
v=0
*_i32(a,uint32(e)+8)=v
L=1
*_u8(a,uint32(e))=uint8(L)
if uint32(l0)<uint32(u){goto t
}
l=v
f:O=int32(*_u8(a,uint32(l)+1))
n=m.Gophper.Sock_accept(m,l0,b,O)
a=m.M
if n!=27{goto u
}
C=0
*_i64(a,uint32(c)+16)=C
*_i64(a,uint32(c)+8)=C
if l0<0{goto v
}
R= *(*int32)(unsafe.Add(a,_consts[104]))
if R<=l0{goto w
}
y= *(*int32)(unsafe.Add(a,_consts[105]))
if y==0{goto x
}
z=y+l0*20
A= *_i32(a,uint32(z))
if 0<=A{o=A
goto g
}
S=int32(*_u8(a,uint32(z)+8))
if S!=1{o=l0
goto g
}
*(*int32)(unsafe.Add(a,_consts[7]))=8
o= -1
g:f=o
d:if f<0{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[102]))
if T<=f{goto h
}
U= *(*int32)(unsafe.Add(a,_consts[103]))
B=U+f*12
V=int32(*_u8(a,uint32(B)))
if V!=1{goto h
}
W=int32(*_u8(a,uint32(B)+2))
if W!=1{goto y
}
h: *(*int32)(unsafe.Add(a,_consts[7]))=57
c:ab=0
*_u8(a,uint32(e))=uint8(ab)
ac=Fn37744(m,b)
a=m.M
ad=Fn14117(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
z: *(*int32)(unsafe.Add(a,_consts[7]))=n
g=j
goto b
a:return 0
p:ai=Fn37744(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[7]))=48
g=j
goto b
l:J= *(*int32)(unsafe.Add(a,_consts[103]))
u=h
k=J
goto s
m:r=h
goto n
q:base.MemoryFill(m,i+s*12,int32(0),t)
goto r
t:w=k+l0*12
N=int32(*_u8(a,uint32(w)))
if N!=0{goto A
}
x=0
B:l=x
goto f
A:x=w
goto B
C:al= *_i64(a,uint32(l)+4)
*_i64(a,uint32(e)+4)=al
af=int32(uint32(l3)>>14)&1
*_u8(a,uint32(e)+1)=uint8(af)
if l1==0{goto i
}
if l2==0{goto i
}
ag=Fn14024(m,b,1,l1,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i:g=b
goto b
u:if n==0{goto C
}
P=0
*_u8(a,uint32(e))=uint8(P)
Q=Fn37744(m,b)
a=m.M
goto z
v:f=l0
goto d
w:f=l0
goto d
x:f=l0
goto d
y: *_i32(a,uint32(c)+28)=0
p=m.Gophper.Sock_getopt(m,f,int32(1),int32(20),c+8,int32(16),c+28)
a=m.M
if p!=0{goto D
}
aj= *_i64(a,uint32(c)+8)
ak= *_i64(a,uint32(c)+16)
if aj|ak!=0{goto c
}
Z=Fn14117(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto f
}
goto c
D:if p==27{goto E
}
j: *(*int32)(unsafe.Add(a,_consts[7]))=p
goto c
E:X=Fn14117(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
goto j
}
func Fn14275(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,S,T,q,k,D,E,l,U,f,n,o,g,F,r,G int32
var H,s,I,b,V,W,X,h,t,u,v,Y,i,J,c,d int32
var w,x,y,K,L,N,z,O,A,p,j,B,Z,P,Q,aa int32
var ab,ac,ad,ae,R,af,ag,ah,ai,aj,ak,al,C,am,an,ao int32
var ap int32
_,_,_,_,_,_=V,ab,ad,af,ah,ao
e= *(*int32)(unsafe.Add(a,_consts[106]))
S= *(*int32)(unsafe.Add(a,_consts[107]))
if l1!=0{goto h
}
f=0
i:n= *(*int32)(unsafe.Add(a,_consts[108]))
if n<0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[109]))
if o<n{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[110]))
F= *(*int32)(unsafe.Add(a,_consts[111]))
if F!=0{goto j
}
r=9844351
k:G= *(*int32)(unsafe.Add(a,_consts[112]))
H= *(*int32)(unsafe.Add(a,_consts[113]))
s= *(*int32)(unsafe.Add(a,_consts[114]))
I=l0
b=n
l:V=base.B2i32(b==s)
if b==s{h=G
goto d
}
if o<=b{h=r
goto d
}
W= *_i32(a,uint32(H+b<<2))
X= *_i32(a,uint32(W))
h=X
d:t=Fn37997(m,h)
a=m.M
u=t-e
if b==n{i=I
goto e
}
v=u&(g>>31)
if f==0{i=v
goto e
}
Y=Fn37990(m,h,f)
a=m.M
if Y==0{j=v
goto b
}
i=v
e:if i<u{goto m
}
J=u
n:if g<0{goto o
}
c=i
p:if c<0{goto q
}
if t<c+e{goto r
}
d=c
s:w=0
if e==w{A=w
goto f
}
x=d+h
y=S
K=e
t:L=int32(*_u8(a,uint32(x)))
N=int32(*_u8(a,uint32(y)))
if L==N{goto u
}
A=L-N
f:if A==0{goto v
}
p=d+g
if p<0{j=p
goto b
}
if d+(g+e)<=t{d=p
goto s
}
j=p
b:B=b+g
if B<0{goto c
}
if B<=o{I=j
b=B
goto l
}
c:Fn38023(m,f)
a=m.M
Z=1
*(*uint8)(unsafe.Add(a,_consts[115]))=uint8(Z)
P= *(*int32)(unsafe.Add(a,_consts[116]))
Q= *(*int32)(unsafe.Add(a,_consts[117]))
if Q!=0{goto w
}
x:ad=Fn37926(m,P)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[118]))
af=Fn37942(m,7,R)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn37926(m,R)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
y:an= *(*int32)(unsafe.Add(a,_consts[118]))
ao=Fn37951(m,9722571,24,1,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:T= *(*int32)(unsafe.Add(a,_consts[119]))
q=1
k= *(*int32)(unsafe.Add(a,_consts[120]))
D=k+q
if uint32(D)<=uint32(q){goto z
}
E=D
A:l=Fn38022(m,E)
a=m.M
if l==0{goto y
}
if k!=0{goto B
}
C:U=0
*_u8(a,uint32(k+l))=uint8(U)
f=l
goto i
z:E=q
goto A
B:base.MemoryCopy(m,l,T,k)
goto C
v:Fn38023(m,f)
a=m.M
*(*int32)(unsafe.Add(a,_consts[121]))=d
*(*int32)(unsafe.Add(a,_consts[108]))=b
aj=0
*(*uint8)(unsafe.Add(a,_consts[115]))=uint8(aj)
if b==s{C=G
goto g
}
if o<=b{C=r
goto g
}
ak= *_i32(a,uint32(H+b<<2))
al= *_i32(a,uint32(ak))
C=al
g:Fn14251(m,C,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
j:r=F
goto k
m:J=i
goto n
o:c=J
goto p
q:j=c
goto b
r:j=c
goto b
u:z=1
O=K-z
if O!=0{x=x+z
y=y+z
K=O
goto t
}
A=w
goto f
w:aa= *(*int32)(unsafe.Add(a,_consts[122]))
ab=Fn37951(m,aa,1,Q,P)
a=m.M
ac=m.ExcPending
if ac==0{*(*int32)(unsafe.Add(a,_consts[117]))=0
goto x
}
a:return
}
func Fn14994(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,A,B,C,d,l,n,o,p,D,q,r,e,s,t,f int32
var E,b,F,u,g,v,h,i,G,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,w,W,X,j,Y,k,Z,aa,ab int32
var ac,ad,ae,af,x,ag,c,y,ah int32
_=ad
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
m.G0=B-32
C=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if C!=49{c= -6
goto a
}
d= -2
if l0==0{c=d
goto a
}
l=0
*_i32(a,uint32(l0)+24)=l
n= *_i32(a,uint32(l0)+32)
if n==l{goto e
}
p=n
f:D= *_i32(a,uint32(l0)+36)
if D==0{goto g
}
h:if l3<0{goto i
}
if uint32(l3)<16{goto j
}
q=2
r=l3-16
k:e=r
s=q
t=1
l:if 4<uint32(l5){c=d
goto a
}
if l1== -1{goto m
}
f=l1
n:if 9<uint32(f){c=d
goto a
}
if l2!=8{c=d
goto a
}
if uint32(l4-10)<4294967287{c=d
goto a
}
if uint32(e-16)<4294967288{c=d
goto a
}
if base.B2i32(e==8)&t!=0{c=d
goto a
}
E= *_i32(a,uint32(l0)+40)
b=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,E,1,5836)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if b==0{c= -4
goto a
}
u=8
base.MemoryFill(m,b+u,int32(0),int32(5828))
if e==u{goto o
}
g=e
p: *_i32(a,uint32(b)+48)=g
*_i32(a,uint32(b)+24)=s
*_i32(a,uint32(b)+4)=42
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(b)+80)=l4+7
v=int32(128)<<(uint(l4)%32)
h=1
*_i32(a,uint32(b)+84)=v-h
*_i32(a,uint32(b)+76)=v
i=h<<(uint(g)%32)
*_i32(a,uint32(b)+44)=i
G=base.I32_div_u_s((l4+9)&255,int32(3))
*_i32(a,uint32(b)+88)=G
*_i32(a,uint32(b)+52)=i-h
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+32)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,H,i,2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(b)+56)=J
L= *_i32(a,uint32(l0)+40)
N= *_i32(a,uint32(b)+44)
O= *_i32(a,uint32(l0)+32)
P=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,L,N,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(b)+64)=P
R= *_i32(a,uint32(l0)+40)
S= *_i32(a,uint32(b)+76)
T= *_i32(a,uint32(l0)+32)
U=m.T0[T].(func(*base.Module,int32,int32,int32)int32)(m,R,S,2)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[124]))=0
*_i32(a,uint32(b)+68)=U
w=int32(64)<<(uint(l4)%32)
*_i32(a,uint32(b)+uint32(_consts[125]))=w
W= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(l0)+32)
j=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,W,w,4)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(b)+8)=j
k= *_i32(a,uint32(b)+uint32(_consts[125]))
*_i32(a,uint32(b)+12)=k<<2
Z= *_i32(a,uint32(b)+56)
if Z==0{goto c
}
aa= *_i32(a,uint32(b)+64)
if aa==0{goto c
}
ab= *_i32(a,uint32(b)+68)
if ab==0{goto c
}
if j!=0{goto q
}
c: *_i32(a,uint32(b)+4)=666
ac= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(l0)+24)=ac
ad=Fn14995(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
y= -4
r:ah=m.G0
m.G0=ah+32
return y
d:base.Wasm_trap_unreachable()
for{}
a:y=c
goto r
e: *_i32(a,uint32(l0)+40)=0
o=10271
*_i32(a,uint32(l0)+32)=o
p=o
goto f
g: *_i32(a,uint32(l0)+36)=10272
goto h
i:if uint32(l3)<4294967281{c=d
goto a
}
q=0
r=0-l3
goto k
j:e=l3
s=1
t=0
goto l
m:f=6
goto n
b:return 0
o:g=9
goto p
q: *_i32(a,uint32(b)+136)=l5
*_i32(a,uint32(b)+132)=f
af=8
*_u8(a,uint32(b)+36)=uint8(af)
*_i32(a,uint32(b)+uint32(_consts[127]))=k+j
x=3
*_i32(a,uint32(b)+uint32(_consts[128]))=k*x-x
ag=Fn14996(m,l0)
a=m.M
c=ag
goto a
}
func Fn15335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,w,x,y,j,z,A,b,B,C,e,f,D,g,E,F int32
var G,k,H,I,J,K,l,n,o,L,p,h,q,N,r,s int32
var t,O,u,P,Q,R,S,i,v,T,U,V,W,X,Y,Z int32
var aa int32
var c int64
d= *_i32(a,uint32(l0)+372)
if d!=0{goto j
}
y= *(*int32)(unsafe.Add(a,_consts[129]))
j=m.T0[y].(func(*base.Module,int32)int32)(m,60)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j!=0{b=j
goto e
}
Fn15273(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
e: *_i32(a,uint32(b)+56)=0
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
B= *_i32(a,uint32(l0)+32)
if B!=0{goto b
}
C= *_i32(a,uint32(l0)+364)
if C==0{goto b
}
e=l2+l3
f=int32(*_u8(a,uint32(e)))
if 7<l3{goto c
}
D=int32(*_u8(a,uint32(l0)+362))
if D&1!=0{goto k
}
if 3<l3{goto c
}
switch f-34{case 0,5:goto f
default:case 26:goto l
}
c:l=int32(*_u8(a,uint32(l2)))
n=l-9
if int32(1)<<(uint(n)%32)&8388611!=0{goto m
}
o=0
n:if o==0{goto o
}
if 59<l3{goto b
}
if f!=60{goto b
}
p:L=int32(*_u8(a,uint32(e+1)))
if L==33{goto b
}
if 2<=l3{goto q
}
g:O= *_i32(a,uint32(l0)+296)
u=Fn15102(m,O,l2,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if u!=0{i=u
goto d
}
Fn15273(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[R].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
j:w= *_i32(a,uint32(d)+24)
*_i32(a,uint32(l0)+372)=w
x= *_i32(a,uint32(l0)+368)
*_i32(a,uint32(l0)+368)=x-1
b=d
goto e
a:return 0
h:X= *(*int32)(unsafe.Add(a,_consts[130]))
if X==0{goto i
}
Y= *(*int32)(unsafe.Add(a,_consts[131]))
if Y==0{goto i
}
Z= *(*int32)(unsafe.Add(a,_consts[131]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i:return b
b: *_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+4)=3
*_i32(a,uint32(b)+8)=24056016
v=Fn15577(m,l2,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+40)=v
if v!=0{goto h
}
Fn15273(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[V].(func(*base.Module,int32))(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 0
d: *_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+4)=3
*_i32(a,uint32(b)+40)=i
*_i32(a,uint32(b)+8)=24056016
goto h
k:g=b+44
if l3!=0{goto r
}
s:E=0
*_u8(a,uint32(l3+g))=uint8(E)
i=g
goto d
r:base.MemoryCopy(m,g,l2,l3)
goto s
f:G= *_i32(a,uint32(l0)+296)
k=Fn15102(m,G,l2,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k!=0{i=k
goto d
}
Fn15273(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[J].(func(*base.Module,int32))(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
l:F=int32(*_u8(a,uint32(e+1)))
if F==33{goto c
}
goto f
m:o=base.B2i32(uint32(n)<=23)
goto n
o:if 59<l3{goto b
}
if l!=13{goto b
}
if f==60{goto p
}
goto b
q:p=1
h=l2+p
q=l3-p
t:N=int32(*_u8(a,uint32(h)))
r=N-9
if 23<uint32(r){goto b
}
if int32(1)<<(uint(r)%32)&8388627==0{goto b
}
s=1
t=q-s
if t!=0{h=h+s
q=t
goto t
}
goto g
goto g
}
func Fn15417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,R,c,n,B,o,C,p,S,g,D,q,r,E,s int32
var T,h,F,t,u,G,v,U,i,H,w,x,I,y,V,z int32
var J,A,d,e,j,k,K,W,L,N,X,O,Y,f,b,l int32
var Z int32
P=m.G0
Q=m.G4
if P-Q<65536{goto k
}
R=m.G0
m.G0=R-32
c= -1
if l0==0{b=c
goto a
}
if 4<uint32(l1){b=c
goto a
}
n= *_i32(a,uint32(l0)+4)
if int32(1)<<(uint(n)%32)&394!=0{goto l
}
B=0
m:if B!=0{d=l0
e=l1
j=n
goto b
}
o= *_i32(a,uint32(l0)+28)
if o==0{goto e
}
C= *_i32(a,uint32(o)+4)
if 8<uint32(C){goto e
}
if int32(1)<<(uint(C)%32)&394!=0{g=o
goto n
}
e:p= *_i32(a,uint32(l0)+20)
if p==0{b=c
goto a
}
S= *_i32(a,uint32(p)+4)
if S!=1{b=c
goto a
}
g=p
n:D=l1+1
if D==5{b=c
goto a
}
q= *_i32(a,uint32(g)+4)
if 8<uint32(q){goto f
}
if int32(1)<<(uint(q)%32)&394==0{goto f
}
d=g
e=D
j=q
b:k=int32(*_u16(a,uint32(d)+56))
if k!=65535{goto o
}
switch j-1{case 0:goto p
default:case 2:goto q
}
g:N= *_i32(a,uint32(d)+24)
if N!=0{goto r
}
O= *_i32(a,uint32(d)+28)
if O==0{goto s
}
Y=Fn15417(m,O,e+1)
a=m.M
f=Y
d:if f==65535{goto t
}
if f!= -1{b=f
goto a
}
l=k
c:Z=m.G0
m.G0=Z+32
return l
k:base.Wasm_trap_unreachable()
for{}
a:l=b
goto c
l:B=base.B2i32(uint32(n)<=8)
goto m
f:r= *_i32(a,uint32(g)+28)
if r==0{goto h
}
E= *_i32(a,uint32(r)+4)
if 8<uint32(E){goto h
}
if int32(1)<<(uint(E)%32)&394!=0{h=r
goto u
}
h:s= *_i32(a,uint32(g)+20)
if s==0{b=c
goto a
}
T= *_i32(a,uint32(s)+4)
if T!=1{b=c
goto a
}
h=s
u:F=l1+2
if F==5{b=c
goto a
}
t= *_i32(a,uint32(h)+4)
if 8<uint32(t){goto v
}
if int32(1)<<(uint(t)%32)&394!=0{d=h
e=F
j=t
goto b
}
v:u= *_i32(a,uint32(h)+28)
if u==0{goto i
}
G= *_i32(a,uint32(u)+4)
if 8<uint32(G){goto i
}
if int32(1)<<(uint(G)%32)&394!=0{i=u
goto w
}
i:v= *_i32(a,uint32(h)+20)
if v==0{b=c
goto a
}
U= *_i32(a,uint32(v)+4)
if U!=1{b=c
goto a
}
i=v
w:H=l1+3
if H==5{b=c
goto a
}
w= *_i32(a,uint32(i)+4)
if 8<uint32(w){goto x
}
if int32(1)<<(uint(w)%32)&394!=0{d=i
e=H
j=w
goto b
}
x:x= *_i32(a,uint32(i)+28)
if x==0{goto j
}
I= *_i32(a,uint32(x)+4)
if 8<uint32(I){goto j
}
if int32(1)<<(uint(I)%32)&394!=0{z=x
goto y
}
j:y= *_i32(a,uint32(i)+20)
if y==0{b=c
goto a
}
V= *_i32(a,uint32(y)+4)
if V!=1{b=c
goto a
}
z=y
y:J=l1+4
if J==5{b=c
goto a
}
A= *_i32(a,uint32(z)+4)
if 8<uint32(A){b=c
goto a
}
if int32(1)<<(uint(A)%32)&394==0{b=c
goto a
}
d=z
e=J
j=A
goto b
o:l=k
goto c
q:L= *_i32(a,uint32(d)+52)
if L!=0{f=L
goto d
}
goto g
p:K= *_i32(a,uint32(d)+12)
if K==0{goto g
}
W=Fn15417(m,K,e+1)
a=m.M
f=W
goto d
r:X=Fn15417(m,N,e+1)
a=m.M
f=X
goto d
s:l=k
goto c
t:l=k
goto c
}
func Fn15519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,as,b,d,at,S,T,au,g,av,U,u,V,l,aw,v int32
var ax,ay,W,az,aA,aB,aC,h,X,w,Y,n,aD,x,aE,aF int32
var Z,aG,aH,aI,aJ,i,y,z,aK,aL,aM,H,aa,A,ab,ac int32
var o,aN,B,aO,aP,ad,aQ,aR,aS,aT,j,ae,C,af,ag,p int32
var aU,D,aV,aW,ah,aX,aY,aZ,a0,k,I,J,a1,e,a2,ai int32
var K,aj,E,q,F,ak,G,L,al,am,a3,N,an,a4,ao,a5 int32
var O,P,ap,a6,aq,r,ar,Q,a7,a8,a9,ba,bb,R,bc,bd int32
var be,s,bf,f,bg,bh,bi,t int32
_=a7
c=0
as=m.G0
b=as-80
m.G0=b
*_i32(a,uint32(b)+76)=c
if l1==c{t=c
goto c
}
if l2==0{t=c
goto c
}
if l3==0{t=c
goto c
}
if l4==0{t=c
goto c
}
d=Fn15349(m,l3,b+76)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if d==0{goto i
}
S= *_i32(a,uint32(l2)+36)
if S==0{H=c
goto j
}
T= *_i32(a,uint32(S)+12)
if T==0{H=c
goto j
}
au= *_i32(a,uint32(l2)+8)
g=Fn15346(m,au,T,b+16,50)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if g==0{goto i
}
U= *_i32(a,uint32(l1)+44)
if U!=0{goto o
}
p:X= *_i32(a,uint32(l1)+48)
if X==0{goto q
}
w= *_i32(a,uint32(X)+44)
Y= *_i32(a,uint32(b)+76)
n=0
aD=m.G0
x=aD-16
m.G0=x
if w==n{i=n
goto d
}
if d==0{i=n
goto d
}
aE= *_i32(a,uint32(w)+4)
if aE==0{i=n
goto d
}
aF= *_i32(a,uint32(w)+16)
Z=0
aG=Fn15169(m,aF,d,Y,g,Z)
a=m.M
aH=Fn15170(m,w,d,Y,g,aG,x+12)
a=m.M
aI= *_i32(a,uint32(x)+12)
if aI==Z{i=n
goto d
}
aJ= *_i32(a,uint32(aH)+16)
i=aJ
d:m.G0=x+16
y=i
z=base.B2i32(i!=0)
k:if g==b+16{goto l
}
aK= *_i32(a,uint32(l2)+8)
if g==aK{goto l
}
aL= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[aL].(func(*base.Module,int32))(m,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
l:if y!=0{I=y
J=z
goto m
}
H=z
j:aa= *_i32(a,uint32(l1)+44)
if aa!=0{goto r
}
s:ae= *_i32(a,uint32(l1)+48)
if ae==0{f=c
goto a
}
C= *_i32(a,uint32(ae)+44)
af= *_i32(a,uint32(b)+76)
ag= *_i32(a,uint32(l2)+8)
p=0
aU=m.G0
D=aU-16
m.G0=D
if C==p{k=p
goto e
}
if d==0{k=p
goto e
}
aV= *_i32(a,uint32(C)+4)
if aV==0{k=p
goto e
}
aW= *_i32(a,uint32(C)+16)
ah=0
aX=Fn15169(m,aW,d,af,ag,ah)
a=m.M
aY=Fn15170(m,C,d,af,ag,aX,D+12)
a=m.M
aZ= *_i32(a,uint32(D)+12)
if aZ==ah{k=p
goto e
}
a0= *_i32(a,uint32(aY)+16)
k=a0
e:m.G0=D+16
if k==0{f=c
goto a
}
I=k
J=1
m:a1= *_i32(a,uint32(I)+40)
if a1==1{f=c
goto a
}
e=Fn15578(m,l4)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if e==0{goto i
}
ai=e-1
t:K=ai+1
aj=int32(*_u8(a,uint32(K)))
if aj==32{ai=K
goto t
}
E=K
q=aj
F=e
n:ak=q&255
if ak!=32{goto u
}
G=E
L=q
v:al=L&255
if base.B2i32(al!=32)==0{goto w
}
if al==0{E=G
q=L
goto n
}
N=G
an=32
x: *_u8(a,uint32(F))=uint8(an)
a4=int32(*_u8(a,uint32(N)))
E=N
q=a4
F=F+1
goto n
c:m.G0=b+80
return t
a:bg= *_i32(a,uint32(b)+76)
bh= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[bh].(func(*base.Module,int32))(m,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
t=f
goto c
i:if l0!=0{goto y
}
s=0
Fn15147(m,s,s,s,23,s)
a=m.M
bf=m.ExcPending
if bf==0{f=s
goto a
}
b:return 0
o:u= *_i32(a,uint32(U)+44)
V= *_i32(a,uint32(b)+76)
l=0
aw=m.G0
v=aw-16
m.G0=v
if u==l{h=l
goto f
}
if d==0{h=l
goto f
}
ax= *_i32(a,uint32(u)+4)
if ax==0{h=l
goto f
}
ay= *_i32(a,uint32(u)+16)
W=0
az=Fn15169(m,ay,d,V,g,W)
a=m.M
aA=Fn15170(m,u,d,V,g,az,v+12)
a=m.M
aB= *_i32(a,uint32(v)+12)
if aB==W{h=l
goto f
}
aC= *_i32(a,uint32(aA)+16)
h=aC
f:m.G0=v+16
if h!=0{y=h
z=c
goto k
}
goto p
q:y=0
z=c
goto k
r:A= *_i32(a,uint32(aa)+44)
ab= *_i32(a,uint32(b)+76)
ac= *_i32(a,uint32(l2)+8)
o=0
aN=m.G0
B=aN-16
m.G0=B
if A==o{j=o
goto g
}
if d==0{j=o
goto g
}
aO= *_i32(a,uint32(A)+4)
if aO==0{j=o
goto g
}
aP= *_i32(a,uint32(A)+16)
ad=0
aQ=Fn15169(m,aP,d,ab,ac,ad)
a=m.M
aR=Fn15170(m,A,d,ab,ac,aQ,B+12)
a=m.M
aS= *_i32(a,uint32(B)+12)
if aS==ad{j=o
goto g
}
aT= *_i32(a,uint32(aR)+16)
j=aT
g:m.G0=B+16
if j!=0{I=j
J=H
goto m
}
goto s
z:ao=0
*_u8(a,uint32(F))=uint8(ao)
if J==ao{f=e
goto a
}
a5= *_i32(a,uint32(l1)+40)
if a5==0{f=e
goto a
}
if l4==e{goto A
}
if l4==0{goto B
}
if e==0{goto C
}
O=l4
P=e
D:ap=int32(*_u8(a,uint32(O)))
a6=int32(*_u8(a,uint32(P)))
if ap!=a6{goto E
}
aq=1
if ap!=0{O=O+aq
P=P+aq
goto D
}
r=1
h:if r!=0{f=e
goto a
}
ar= *_i32(a,uint32(l2)+8)
Q=0
*_i32(a,uint32(b)+8)=Q
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=l3
a7=Fn15486(m,l0,l2,530,2,l3,ar,Q,Q,9745183,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
*_i32(a,uint32(l0)+36)=0
f=e
goto a
u:if ak==0{goto z
}
N=E+1
an=q
goto x
w:am=G+1
a3=int32(*_u8(a,uint32(am)))
G=am
L=a3
goto v
A:r=1
goto h
B:r=0
goto h
C:r=0
goto h
E:r=0
goto h
y:a9=int32(*_u8(a,uint32(l0)+28))
if a9&2!=0{goto F
}
R=0
bc= *_i32(a,uint32(l0)+4)
bd= *_i32(a,uint32(l0))
Fn15147(m,R,bc,bd,23,R)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
f=R
goto a
F:ba= *_i32(a,uint32(l0))
Fn15273(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
f=0
goto a
}
func Fn16692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,I,b,p,u,J,v,K,h,L,N,O,c,f,P,Q int32
var R,g,S,T,w,U,x,V,W,X,y,Y,Z,aa,z,A int32
var ab,ac,B,k,ad,C,ae,af,D,ag,q,ah,E,r,ai,F int32
var s,l,n,t,aj,ak,al,am,o,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,d,e,ay,G int32
var i,az,H,aA,aB int64
j=0
I=m.G0
b=I-96
m.G0=b
p= *_i32(a,uint32(l0)+2488)
u=Fn18084(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<=u{goto g
}
G=j
h:m.G0=b+96
return G
a:return 0
g: *_i32(a,uint32(b)+92)=u
v=0
K= *_i32(a,uint32(l0)+2588)
if K==v{goto i
}
c=p
f=v
j:P= *_i32(a,uint32(l0)+8)
if P==0{goto k
}
Z= *_i32(a,uint32(l0)+2454)
*_i32(a,uint32(b)+74)=Z
aa=int32(*_u16(a,uint32(l0)+2458))
*_u16(a,uint32(b)+78)=uint16(aa)
z=int32(*_u16(a,uint32(l0)+32))
A=8
ab=z<<(uint(A)%32)|int32(uint32(z)>>(uint(A)%32))
*_u16(a,uint32(b)+72)=uint16(ab)
l:ac= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(b)+80)=uint8(ac)
B=int32(*_u16(a,uint32(l0)+12))
k=8
ad=B<<(uint(k)%32)|int32(uint32(B)>>(uint(k)%32))
*_u16(a,uint32(b)+81)=uint16(ad)
C=int32(*_u16(a,uint32(l1)+8))
ae=C<<(uint(k)%32)|int32(uint32(C)>>(uint(k)%32))
*_u16(a,uint32(b)+83)=uint16(ae)
if l3!=0{goto c
}
af= *_i32(a,uint32(l0)+2584)
if af!=0{goto c
}
D= *_i32(a,uint32(l0)+2476)
if D==0{goto m
}
ag= *_i32(a,uint32(D))
q=ag
n:if q==0{goto o
}
ah= *_i32(a,uint32(q)+16)
E=ah&983047
p:if E!=2{goto c
}
r=1
if c==0{goto q
}
ai= *_i32(a,uint32(c))
F=ai
r:s= *_i32(a,uint32(F))
if uint32(s-672)<4{l=r
goto d
}
if s==4{l=r
goto d
}
if s==64{l=r
goto d
}
l=0
d:if l==0{goto c
}
n=b+32
*_i64(a,uint32(n)+12)= -4294967292
*_i32(a,uint32(n)+8)=l1+12
*_i32(a,uint32(n)+4)=2
*_i32(a,uint32(n))=8870716
t=b+12
*_i32(a,uint32(t)+16)=0
H=0
*_i64(a,uint32(t)+8)=H
*_i64(a,uint32(t))=H
aj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=aj
aA= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=aA
aB= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aB
ak= *_i32(a,uint32(c)+12)
al=Fn18629(m,ak,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto c
}
d=0
e=f
b:Fn17985(m,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
G=d
goto h
i:h=Fn17984(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{goto s
}
N=Fn18000(m,h,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{d=j
e=h
goto b
}
c=h
f=h
goto j
s:d=j
e=0
goto b
t:az= *_i64(a,uint32(l0+2452))
*_i64(a,uint32(b)+72)=az
goto l
k:Q= *_i32(a,uint32(l0)+2592)
if Q==0{goto t
}
R=m.G0
g=R-48
m.G0=g
i=0
*_i64(a,uint32(g)+32)=i
*_i64(a,uint32(g)+24)=i
*_i64(a,uint32(g)+16)=i
*_i64(a,uint32(g)+8)=i
*_i64(a,uint32(g))=i
if c==0{goto u
}
x= *_i32(a,uint32(c)+4)
if x==0{goto e
}
V= *_i32(a,uint32(x)+36)
if V!=0{goto e
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9121063,723,8785733)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y=0
Fn17930(m,6,132,y,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e:m.G0=g+48
d=j
e=f
goto b
u:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121063,718,8785733)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
w=0
Fn17930(m,6,786690,w,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
c:o=0
an=Fn18452(m,c,b+72,13)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an<=0{d=o
e=f
goto b
}
ap= *_i32(a,uint32(l1)+24)
aq= *_i32(a,uint32(l1)+8)
ar=Fn18452(m,c,ap,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<=0{d=o
e=f
goto b
}
at=Fn18454(m,c,l2,b+92)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{d=o
e=f
goto b
}
av= *_i32(a,uint32(l0)+8)
if av==0{goto v
}
f:d=1
e=f
goto b
m:q=0
goto n
o:E=0
goto p
q:F=0
goto r
v:aw=Fn16736(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{d=o
e=f
goto b
}
goto f
goto f
}
func Fn16957(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,x,e,y,z,A,B,C,D,E,F,G,f,H,g,I int32
var J,h,K,L,b,N,d,O,P,i,Q,j,R,S,k,l int32
var T,U,V,W,X,Y,n,Z,o,aa,ab,ac,ad,p,q,ae int32
var r,af,s,ag,t,u,ah,ai,v,aj,ak,al,am,w int32
_=V
c= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+140)
if l1!=0{goto i
}
j:g= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(g)+116)
J=int32(*_u8(a,uint32(I)+40))
if J&8!=0{goto b
}
h= *_i32(a,uint32(g))
if h<772{goto b
}
if h==65536{goto b
}
K= *_i32(a,uint32(l0)+60)
if K!=0{goto b
}
L= *_i32(a,uint32(l0)+2616)
if L!=4{goto b
}
*_i32(a,uint32(l0)+2616)=1
b:if e==0{goto e
}
b=0
*_i32(a,uint32(l0)+2132)=b
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+2608)=b
Fn16313(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(d)+116)
P= *_i32(a,uint32(O)+40)
i=P&8
Q= *_i32(a,uint32(l0)+60)
if Q!=0{goto k
}
if i!=0{goto d
}
k= *_i32(a,uint32(d))
if k<772{goto d
}
if k==65536{goto d
}
l= *_i32(a,uint32(l0)+2596)
T=int32(*_u8(a,uint32(l)+40))
if T&1==0{goto f
}
U= *_i32(a,uint32(l0)+1896)
V=Fn16565(m,l,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f:Y= *_i32(a,uint32(l0)+952)
if Y!=0{goto l
}
m: *_i32(a,uint32(l0)+56)=10523
o= *_i32(a,uint32(l0)+2596)
aa= *_i32(a,uint32(o)+76)
*_i32(a,uint32(o)+76)=aa+1
n:ab= *_i32(a,uint32(l0)+12)
ac= *_i32(a,uint32(ab)+116)
ad=int32(*_u8(a,uint32(ac)+40))
if ad&8==0{goto e
}
p= *_i32(a,uint32(l0)+940)
q=0
*_u16(a,uint32(p)+268)=uint16(q)
*_i32(a,uint32(p)+264)=q
Fn16279(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:r= *_i32(a,uint32(l0)+1960)
if r!=0{goto o
}
s= *_i32(a,uint32(c)+176)
Fn16896(m,l0,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if s==0{goto g
}
t=s
p:if e!=0{goto c
}
u= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(u)+116)
ai=int32(*_u8(a,uint32(ah)+40))
if ai&8!=0{goto c
}
v= *_i32(a,uint32(u))
if v<772{goto c
}
if v==65536{goto c
}
aj= *_i32(a,uint32(l0)+464)
if aj==0{goto c
}
ak= *_i32(a,uint32(l0)+596)
if ak!=0{goto g
}
c:m.T0[t].(func(*base.Module,int32,int32,int32))(m,x,32,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g:if l2!=0{goto q
}
Fn16896(m,l0,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w=2
r:return w
i:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+116)
A=int32(*_u8(a,uint32(z)+40))
if A&8==0{goto s
}
t:D=Fn16437(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto u
}
*_i32(a,uint32(l0)+180)=0
goto j
s:B= *_i32(a,uint32(l0)+172)
Fn17401(m,B)
a=m.M
C=m.ExcPending
if C==0{*_i32(a,uint32(l0)+172)=0
goto t
}
a:return 0
u:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133899,1445,8956985)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
k:if i!=0{goto h
}
j= *_i32(a,uint32(d))
if j<772{goto h
}
if j!=65536{goto v
}
h:Fn16478(m,l0,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v:S= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=S+1
*_i32(a,uint32(l0)+56)=10522
goto n
d:Fn16478(m,l0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto f
l:n= *_i32(a,uint32(l0)+2596)
Z= *_i32(a,uint32(n)+104)
*_i32(a,uint32(n)+104)=Z+1
goto m
o:Fn16896(m,l0,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=r
goto p
q:w=1
goto r
}
func Fn17638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d0,e,h,B,d1,d2,bo,d3,c,K,L,d4,d5,v,w,f int32
var as,bp,at,bq,C,D,br,bs,au,bt,bu,av,bv,bw,bx,by int32
var bz,N,d6,bA,aw,bB,ax,bC,ay,bD,bE,bF,bG,bH,O,bI int32
var d7,P,bJ,bK,az,aA,Q,bL,bM,d8,R,bN,bO,d9,S,bP int32
var bQ,bR,bS,E,bT,ea,T,bU,aB,aC,U,bV,bW,eb,V,bX int32
var bY,ec,W,bZ,b0,b1,i,b2,ed,ee,ef,aD,eg,d,b3,X int32
var Y,eh,ei,x,y,g,aE,b4,aF,b5,F,G,b6,b7,aG,b8 int32
var b9,aH,ca,cb,cc,cd,ce,Z,ej,cf,aI,cg,aJ,ch,aK,ci int32
var cj,ck,cl,cm,aa,cn,ek,ab,co,cp,aL,aM,ac,cq,cr,el int32
var ad,cs,ct,em,ae,cu,cv,cw,cx,H,cy,en,af,cz,aN,aO int32
var ag,cA,cB,eo,ah,cC,cD,ep,ai,cE,cF,cG,j,aP,cH,eq int32
var er,es,et,k,eu,ev,ew,ex,ey,ez,b,cI,cJ,cK,cL,cM int32
var cN,cO,l,n,o,cP,aQ,cQ,cR,cS,cT,aj,cU,aR,cV,aS int32
var cW,aT,cX,aU,cY,aV,cZ,I,aW,aX,aY,aZ,p,c0,c1,c2 int32
var c3,c4,c5,a0,c6,ak,al,am,a1,c7,c8,c9,da,a2,db,dc int32
var dd,de,df,a3,dg,a4,dh,di,q,r,s,dj,a5,dk,dl,dm int32
var dn,an,do,a6,dp,a7,dq,a8,dr,a9,ds,ba,dt,J,bb,bc int32
var bd,be,t,du,dv,dw,dx,dy,dz,bf,dA,ao,ap,aq,bg,dB int32
var dC,dD,dE,bh,dF,dG,dH,dI,dJ,bi,dK,bj,u,eA,eB,eC int32
var eD,eE,eF,dL,eG,ar,bk,eH,dM,bl,z,bm,bn int32
var dN,eI,dO,eJ,dP,dQ,eK,dR,eL,A,dS,eM,dT,dU,eN,dV int64
var dW,eO,dX,eP,dY,dZ int64
_=d2
d0=m.G0
e=d0-48
m.G0=e
h= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l1)+4)
d1= *_i32(a,uint32(l1)+12)
if base.B2i32(d1!=0)==0{goto j
}
k:ed=Fn17352(m,l0,l1,24165648,l3)
a=m.M
ee=m.ExcPending
if ee!=0{goto d
}
z=ed
c:m.G0=e+48
return z
l:ef=24165648
aD=0
eg=m.G0
d=eg-16
if l1!=0{goto m
}
b3=aD
n:if b3==0{goto o
}
X= *_i32(a,uint32(l1))
Y= *(*int32)(unsafe.Add(a,_consts[132]))
eh=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if eh&4==0{goto p
}
q:x= *(*int32)(unsafe.Add(a,_consts[134]))
y= *_i32(a,uint32(l1)+4)
if x<y{goto r
}
g=y
s:if g<=0{aa=aD
goto t
}
aE=Y
b4=aD
aF=X
b5=g
u:F= *_i32(a,uint32(aE))
G= *_i32(a,uint32(aF))
b6=F^G
b7=31
aG=(F-G^G|b6^F)>>(uint(b7)%32)
*_i32(a,uint32(d)+12)=aG
b8= -1
b9=aG^b8
*_i32(a,uint32(d)+12)=b9
aH=(G^(F^(G-F)|b6))>>(uint(b7)%32)
*_i32(a,uint32(d)+12)=aH
ca=aH^b8
*_i32(a,uint32(d)+12)=ca
cb=1
cc=ca&(aG|b4&b9)|aH&cb
cd=4
ce=b5-cb
if ce!=0{aE=aE+cd
b4=cc
aF=aF+cd
b5=ce
goto u
}
aa=cc
t:if x<=y{H=aa
goto e
}
cn=x-g
if cn&1!=0{goto v
}
aL=aa
aM=g
w:if cn==1{H=aL
goto e
}
ac=Y+aM<<2
cq=x-aM
cr=aL
x:el= *_i32(a,uint32(ac))
if el!=0{goto y
}
ad= -1
z: *_i32(a,uint32(d)+12)=ad
cs= -1
ct=ad^cs
*_i32(a,uint32(d)+12)=ct
em= *_i32(a,uint32(ac+4))
if em!=0{goto A
}
ae=cs
B: *_i32(a,uint32(d)+12)=ae
cu=ae^ -1
*_i32(a,uint32(d)+12)=cu
cv=1
cw=cu&cv|ae&(ct&cv|cr&ad)
cx=cq-2
if cx!=0{ac=ac+8
cq=cx
cr=cw
goto x
}
H=cw
e:if y<=x{j=H
goto a
}
cy=y-g
if cy&1!=0{goto C
}
aN=H
aO=g
D:if cy==1{j=aN
goto a
}
ag=X+aO<<2
cA=y-aO
cB=aN
E:eo= *_i32(a,uint32(ag))
if eo!=0{goto F
}
ah= -1
G: *_i32(a,uint32(d)+12)=ah
cC= -1
cD=ah^cC
*_i32(a,uint32(d)+12)=cD
ep= *_i32(a,uint32(ag+4))
if ep!=0{goto H
}
ai=cC
I: *_i32(a,uint32(d)+12)=ai
cE=ai^ -1
*_i32(a,uint32(d)+12)=cE
cF=cE|ai&(cD|cB&ah)
cG=cA-2
if cG!=0{ag=ag+8
cA=cG
cB=cF
goto E
}
j=cF
a:aP=j
J:if aP==0{goto K
}
if 0<aP{goto L
}
if l0!=l1{goto M
}
b=h
N:if 7<=B{goto O
}
P:cK=6
if B<=cK{goto Q
}
cL=B
R:cM=cL<<2
cN=48-cM
if cN==0{goto f
}
base.MemoryFill(m,cM+e,int32(0),cN)
f:dN=int64(*_u32(a,uint32(e)+40))
eI=int64(*_u32(a,uint32(e)+24))
dO=dN+eI
eJ=int64(*_u32(a,uint32(b)))
dP=dO+eJ
*_u32(a,uint32(b))=uint32(dP)
dQ=int64(*_u32(a,uint32(e)+44))
eK=int64(*_u32(a,uint32(e)+28))
dR=dQ+eK
eL=int64(*_u32(a,uint32(b)+4))
A=32
dS=dR+eL+int64(uint64(dP)>>(uint(A)%64))
*_u32(a,uint32(b)+4)=uint32(dS)
eM=int64(*_u32(a,uint32(b)+8))
dT=int64(*_u32(a,uint32(e)+32))
dU=dO+eM+int64(uint64(dS)>>(uint(A)%64))+dT
*_u32(a,uint32(b)+8)=uint32(dU)
eN=int64(*_u32(a,uint32(b)+12))
dV=int64(*_u32(a,uint32(e)+36))
dW=dR+eN+dV+int64(uint64(dU)>>(uint(A)%64))
*_u32(a,uint32(b)+12)=uint32(dW)
eO=int64(*_u32(a,uint32(b)+16))
dX=eO+(dN+dT)+int64(uint64(dW)>>(uint(A)%64))
*_u32(a,uint32(b)+16)=uint32(dX)
eP=int64(*_u32(a,uint32(b)+20))
dY=eP+(dV+dQ)+int64(uint64(dX)>>(uint(A)%64))
*_u32(a,uint32(b)+20)=uint32(dY)
cO=1
dZ=int64(uint64(dY)>>(uint(A)%64))
if dZ!=0{goto S
}
dh=cO
T:if dh&1!=0{goto U
}
di=e
V:q=e
r=b
s=24165824
dj=6
a5=0
W:dk= *_i32(a,uint32(r))
dl=dk-a5
dm= *_i32(a,uint32(s))
*_i32(a,uint32(q))=dl-dm
if uint32(dk)<uint32(a5){goto X
}
dn=0
Y:an=4
do= *_i32(a,uint32(r+an))
a6=dn-base.B2i32(uint32(dl)<uint32(dm))+do
dp= *_i32(a,uint32(s+an))
*_i32(a,uint32(q+4))=a6-dp
a7=8
dq= *_i32(a,uint32(r+a7))
a8=dq-base.B2i32(uint32(a6)<uint32(dp))-base.B2i32(uint32(do)<uint32(a6))
dr= *_i32(a,uint32(s+a7))
*_i32(a,uint32(q+a7))=a8-dr
a9=12
ds= *_i32(a,uint32(r+a9))
ba=ds-base.B2i32(uint32(a8)<uint32(dr))-base.B2i32(uint32(dq)<uint32(a8))
dt= *_i32(a,uint32(s+a9))
*_i32(a,uint32(q+a9))=ba-dt
J=base.B2i32(uint32(ba)<uint32(dt))+base.B2i32(uint32(ds)<uint32(ba))
bb=16
bc=q+bb
bd=s+bb
be=r+bb
t=dj-an
if uint32(an)<=uint32(t){q=bc
r=be
s=bd
dj=t
a5=J
goto W
}
if t==0{bj=J
goto g
}
if t&1!=0{goto Z
}
dx=bc
dy=be
dz=bd
bf=J
dA=t
aa:if t==1{bj=bf
goto g
}
ao=dx
ap=dy
aq=dz
bg=bf
dB=dA
ab:dC= *_i32(a,uint32(ap))
dD=dC-bg
dE= *_i32(a,uint32(aq))
*_i32(a,uint32(ao))=dD-dE
bh=4
dF= *_i32(a,uint32(ap+bh))
dG=base.B2i32(uint32(dD)<uint32(dE))+base.B2i32(uint32(dC)<uint32(bg))
dH=dF-dG
dI= *_i32(a,uint32(aq+bh))
*_i32(a,uint32(ao+bh))=dH-dI
dJ=base.B2i32(uint32(dH)<uint32(dI))+base.B2i32(uint32(dF)<uint32(dG))
bi=8
dK=dB-2
if dK!=0{ao=ao+bi
ap=ap+bi
aq=aq+bi
bg=dJ
dB=dK
goto ab
}
bj=dJ
g:if bj!=0{goto ac
}
u=e
ad:eA= *_i32(a,uint32(u))
*_i32(a,uint32(b))=eA
eB= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+4)=eB
eC= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b)+8)=eC
eD= *_i32(a,uint32(u)+12)
*_i32(a,uint32(b)+12)=eD
eE= *_i32(a,uint32(u)+16)
*_i32(a,uint32(b)+16)=eE
eF= *_i32(a,uint32(u)+20)
*_i32(a,uint32(b)+20)=eF
dL=6
*_i32(a,uint32(l0)+4)=dL
eG= *_i32(a,uint32(l0))
ar=dL
bk=eG+24-4
ae:eH= *_i32(a,uint32(bk))
if eH!=0{bl=ar
goto af
}
dM=1
if dM<ar{ar=ar-dM
bk=bk-4
goto ae
}
bl=0
af: *_i32(a,uint32(l0)+4)=bl
if bl==0{goto ag
}
ah:z=cO
goto c
j:d2=24165748
bo=0
d3=m.G0
c=d3-16
if l1==0{goto ai
}
K= *(*int32)(unsafe.Add(a,_consts[135]))
L= *_i32(a,uint32(l1))
d4=int32(*_u8(a,uint32(l1)+16))
if d4&4==0{goto aj
}
ak:v= *_i32(a,uint32(l1)+4)
w= *(*int32)(unsafe.Add(a,_consts[136]))
if v<w{goto al
}
f=w
am:if f<=0{O=bo
goto an
}
as=L
bp=bo
at=K
bq=f
ao:C= *_i32(a,uint32(as))
D= *_i32(a,uint32(at))
br=C^D
bs=31
au=(C-D^D|br^C)>>(uint(bs)%32)
*_i32(a,uint32(c)+12)=au
bt= -1
bu=au^bt
*_i32(a,uint32(c)+12)=bu
av=(D^(C^(D-C)|br))>>(uint(bs)%32)
*_i32(a,uint32(c)+12)=av
bv=av^bt
*_i32(a,uint32(c)+12)=bv
bw=1
bx=bv&(au|bp&bu)|av&bw
by=4
bz=bq-bw
if bz!=0{as=as+by
bp=bx
at=at+by
bq=bz
goto ao
}
O=bx
an:if v<=w{E=O
goto h
}
bI=v-f
if bI&1!=0{goto ap
}
az=O
aA=f
aq:if bI==1{E=az
goto h
}
Q=L+aA<<2
bL=v-aA
bM=az
ar:d8= *_i32(a,uint32(Q))
if d8!=0{goto as
}
R= -1
at: *_i32(a,uint32(c)+12)=R
bN= -1
bO=R^bN
*_i32(a,uint32(c)+12)=bO
d9= *_i32(a,uint32(Q+4))
if d9!=0{goto au
}
S=bN
av: *_i32(a,uint32(c)+12)=S
bP=S^ -1
*_i32(a,uint32(c)+12)=bP
bQ=1
bR=bP&bQ|S&(bO&bQ|bM&R)
bS=bL-2
if bS!=0{Q=Q+8
bL=bS
bM=bR
goto ar
}
E=bR
h:if w<=v{i=E
goto b
}
bT=w-f
if bT&1!=0{goto aw
}
aB=E
aC=f
ax:if bT==1{i=aB
goto b
}
U=K+aC<<2
bV=w-aC
bW=aB
ay:eb= *_i32(a,uint32(U))
if eb!=0{goto az
}
V= -1
aA: *_i32(a,uint32(c)+12)=V
bX= -1
bY=V^bX
*_i32(a,uint32(c)+12)=bY
ec= *_i32(a,uint32(U+4))
if ec!=0{goto aB
}
W=bX
aC: *_i32(a,uint32(c)+12)=W
bZ=W^ -1
*_i32(a,uint32(c)+12)=bZ
b0=bZ|W&(bY|bW&V)
b1=bV-2
if b1!=0{U=U+8
bV=b1
bW=b0
goto ay
}
i=b0
b:b2=i
aD:if b2<0{goto l
}
goto k
ai:b2=0-base.B2i32(l1==0)
goto aD
aE:N= *_i32(a,uint32(l1)+4)
d6= *(*int32)(unsafe.Add(a,_consts[136]))
bA=N-d6
if bA!=0{i=bA
goto b
}
aw=0
if N<=aw{i=aw
goto b
}
bB=N<<2-4
ax=bB+K
bC=N+1
ay=L+bB
aF:bD= *_i32(a,uint32(ay))
bE= *_i32(a,uint32(ax))
if bD==bE{goto aG
}
if uint32(bE)<uint32(bD){goto aH
}
bH= -1
aI:i=bH
goto b
aj:d5=int32(*(*uint8)(unsafe.Add(a,_consts[137])))
if d5&4==0{goto aE
}
goto ak
al:f=v
goto am
aG:bF=4
bG=bC-1
if 2<=bG{ax=ax-bF
bC=bG
ay=ay-bF
goto aF
}
i=aw
goto b
aH:bH=1
goto aI
ap:d7= *_i32(a,uint32(L+f<<2))
if d7!=0{goto aJ
}
P= -1
aK: *_i32(a,uint32(c)+12)=P
bJ=P^ -1
*_i32(a,uint32(c)+12)=bJ
bK=1
az=bJ&bK|P&O
aA=f+bK
goto aq
aJ:P=0
goto aK
as:R=0
goto at
au:S=0
goto av
aw:ea= *_i32(a,uint32(K+f<<2))
if ea!=0{goto aL
}
T= -1
aM: *_i32(a,uint32(c)+12)=T
bU=T^ -1
*_i32(a,uint32(c)+12)=bU
aB=bU|T&E
aC=f+1
goto ax
aL:T=0
goto aM
az:V=0
goto aA
aB:W=0
goto aC
d:return 0
m:b3=ef
goto n
o:aP=base.B2i32(l1==0)-0
goto J
aN:Z= *(*int32)(unsafe.Add(a,_consts[134]))
ej= *_i32(a,uint32(l1)+4)
cf=Z-ej
if cf!=0{j=cf
goto a
}
aI=0
if Z<=aI{j=aI
goto a
}
cg=Z<<2-4
aJ=cg+X
ch=Z+1
aK=Y+cg
aO:ci= *_i32(a,uint32(aK))
cj= *_i32(a,uint32(aJ))
if ci==cj{goto aP
}
if uint32(cj)<uint32(ci){goto aQ
}
cm= -1
aR:j=cm
goto a
p:ei=int32(*_u8(a,uint32(l1)+16))
if ei&4==0{goto aN
}
goto q
r:g=x
goto s
aP:ck=4
cl=ch-1
if 2<=cl{aJ=aJ-ck
ch=cl
aK=aK-ck
goto aO
}
j=aI
goto a
aQ:cm=1
goto aR
v:ek= *_i32(a,uint32(Y+g<<2))
if ek!=0{goto aS
}
ab= -1
aT: *_i32(a,uint32(d)+12)=ab
co=ab^ -1
*_i32(a,uint32(d)+12)=co
cp=1
aL=co&cp|ab&aa
aM=g+cp
goto w
aS:ab=0
goto aT
y:ad=0
goto z
A:ae=0
goto B
C:en= *_i32(a,uint32(X+g<<2))
if en!=0{goto aU
}
af= -1
aV: *_i32(a,uint32(d)+12)=af
cz=af^ -1
*_i32(a,uint32(d)+12)=cz
aN=cz|af&H
aO=g+1
goto D
aU:af=0
goto aV
F:ah=0
goto G
H:ai=0
goto I
K:cH=0
*_i32(a,uint32(l0)+4)=cH
*_i32(a,uint32(l0)+12)=cH
z=1
goto c
L:if l0==l1{z=1
goto c
}
eq=Fn17312(m,l0,l1)
a=m.M
er=m.ExcPending
if er!=0{goto d
}
z=base.B2i32(eq!=0)
goto c
M:es=Fn17313(m,l0,6)
a=m.M
et=m.ExcPending
if et!=0{goto d
}
if es!=0{k= *_i32(a,uint32(l0))
eu= *_i32(a,uint32(h))
*_i32(a,uint32(k))=eu
ev= *_i32(a,uint32(h)+4)
*_i32(a,uint32(k)+4)=ev
ew= *_i32(a,uint32(h)+8)
*_i32(a,uint32(k)+8)=ew
ex= *_i32(a,uint32(h)+12)
*_i32(a,uint32(k)+12)=ex
ey= *_i32(a,uint32(h)+16)
*_i32(a,uint32(k)+16)=ey
ez= *_i32(a,uint32(h)+20)
*_i32(a,uint32(k)+20)=ez
b=k
goto N
}
z=0
goto c
O:cI=B<<2-24
if cI!=0{goto aW
}
aX:if 11<uint32(B){goto f
}
goto P
aW:cJ=24
base.MemoryCopy(m,e+cJ,h+cJ,cI)
goto aX
Q:cL=cK
goto R
S:l=b
n=b
o=base.I32_wrap_i64(dZ)*24+24165800
cP=6
aQ=0
aY:cQ= *_i32(a,uint32(n))
cR=cQ-aQ
cS= *_i32(a,uint32(o))
*_i32(a,uint32(l))=cR-cS
if uint32(cQ)<uint32(aQ){goto aZ
}
cT=0
a0:aj=4
cU= *_i32(a,uint32(n+aj))
aR=cT-base.B2i32(uint32(cR)<uint32(cS))+cU
cV= *_i32(a,uint32(o+aj))
*_i32(a,uint32(l+4))=aR-cV
aS=8
cW= *_i32(a,uint32(n+aS))
aT=cW-base.B2i32(uint32(aR)<uint32(cV))-base.B2i32(uint32(cU)<uint32(aR))
cX= *_i32(a,uint32(o+aS))
*_i32(a,uint32(l+aS))=aT-cX
aU=12
cY= *_i32(a,uint32(n+aU))
aV=cY-base.B2i32(uint32(aT)<uint32(cX))-base.B2i32(uint32(cW)<uint32(aT))
cZ= *_i32(a,uint32(o+aU))
*_i32(a,uint32(l+aU))=aV-cZ
I=base.B2i32(uint32(aV)<uint32(cZ))+base.B2i32(uint32(cY)<uint32(aV))
aW=16
aX=l+aW
aY=o+aW
aZ=n+aW
p=cP-aj
if uint32(aj)<=uint32(p){l=aX
n=aZ
o=aY
cP=p
aQ=I
goto aY
}
if p==0{a4=I
goto i
}
if p&1!=0{goto a1
}
c3=aX
c4=aZ
c5=aY
a0=I
c6=p
a2:if p==1{a4=a0
goto i
}
ak=c3
al=c4
am=c5
a1=a0
c7=c6
a3:c8= *_i32(a,uint32(al))
c9=c8-a1
da= *_i32(a,uint32(am))
*_i32(a,uint32(ak))=c9-da
a2=4
db= *_i32(a,uint32(al+a2))
dc=base.B2i32(uint32(c9)<uint32(da))+base.B2i32(uint32(c8)<uint32(a1))
dd=db-dc
de= *_i32(a,uint32(am+a2))
*_i32(a,uint32(ak+a2))=dd-de
df=base.B2i32(uint32(dd)<uint32(de))+base.B2i32(uint32(db)<uint32(dc))
a3=8
dg=c7-2
if dg!=0{ak=ak+a3
al=al+a3
am=am+a3
a1=df
c7=dg
goto a3
}
a4=df
i:dh=base.B2i32(a4!=0)
goto T
aZ:cT= -1
goto a0
a1:c0= *_i32(a,uint32(aZ))
c1=c0-I
c2= *_i32(a,uint32(aY))
*_i32(a,uint32(aX))=c1-c2
bm=20
c3=l+bm
c4=n+bm
c5=o+bm
a0=base.B2i32(uint32(c1)<uint32(c2))+base.B2i32(uint32(c0)<uint32(I))
c6=p-1
goto a2
U:di=b
goto V
X:dn= -1
goto Y
Z:du= *_i32(a,uint32(be))
dv=du-J
dw= *_i32(a,uint32(bd))
*_i32(a,uint32(bc))=dv-dw
bn=20
dx=q+bn
dy=r+bn
dz=s+bn
bf=base.B2i32(uint32(dv)<uint32(dw))+base.B2i32(uint32(du)<uint32(J))
dA=t-1
goto aa
ac:u=di
goto ad
ag: *_i32(a,uint32(l0)+12)=0
goto ah
}
func Fn17653(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,ak,al,am,an,E,ao,ap,j,F,k,aq,G,H int32
var I,l,ar,J,K,b,n,c,e,f,L,o,N,d,O,P int32
var p,as,Q,at,q,au,r,R,av,S,aw,ax,s,ay,T,U int32
var t,V,az,W,X,u,g,Y,Z,aA,aa,v,w,ab,x,aB int32
var y,ac,ad,aC,ae,af,aD,ag,ah,h,aE,i,z,aF,ai,A int32
var aj int32
B=0
C= *_i32(a,uint32(l2))
if C==B{goto c
}
if l0==l1{goto d
}
al= *_i32(a,uint32(l1)+4)
am=Fn17313(m,l0,al)
a=m.M
an=m.ExcPending
if an!=0{goto e
}
if am==0{goto f
}
E= *_i32(a,uint32(l1)+4)
if 0<E{goto g
}
l=E
h: *_i32(a,uint32(l0)+4)=l
ar= *_i32(a,uint32(l2))
J=ar
K=l
i:b= *_i32(a,uint32(l0))
n=K-1
c=base.I32_div_s(J,int32(32))
if c<n{goto j
}
if n!=c{goto a
}
k:t=b+c<<2
V= *_i32(a,uint32(t))
az= *_i32(a,uint32(l2))
W=base.I32_rem_s(az,int32(32))
X=int32(uint32(V)>>(uint(W)%32))
if X==0{goto a
}
u=W
g=X
Y=V
l:if u!=0{goto m
}
Z=0
n: *_i32(a,uint32(t))=Z
aA= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aA^g
aa= *_i32(a,uint32(l2)+4)
if aa!=0{goto o
}
p:af= *_i32(a,uint32(t))
aD= *_i32(a,uint32(l2))
ag=base.I32_rem_s(aD,int32(32))
ah=int32(uint32(af)>>(uint(ag)%32))
if ah!=0{u=ag
g=ah
Y=af
goto l
}
a:h= *_i32(a,uint32(l0)+4)
if 0<h{goto q
}
aj=h
r:if aj==0{goto s
}
t:return 1
c:D=0
*_i32(a,uint32(l0)+4)=D
*_i32(a,uint32(l0)+12)=D
return 1
d:ak= *_i32(a,uint32(l0)+4)
J=C
K=ak
goto i
e:return 0
f:return 0
g:ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(l1))
j=ao
F=B
k=ap
u:aq= *_i32(a,uint32(k))
*_i32(a,uint32(j))=aq
G=4
H=F+1
I= *_i32(a,uint32(l1)+4)
if H<I{j=j+G
F=H
k=k+G
goto u
}
l=I
goto h
j:e=n
v:f=b+e<<2
L= *_i32(a,uint32(f))
if L!=0{goto w
}
x:U=e-1
if c<U{e=U
goto v
}
goto k
w:o=b+(e-c)<<2
N=o-4
d=L
y: *_i32(a,uint32(f))=0
O= *_i32(a,uint32(l2)+4)
if O!=0{goto z
}
A:aw= *_i32(a,uint32(o))
ax= *_i32(a,uint32(l2))
s=base.I32_rem_s(ax,int32(32))
*_i32(a,uint32(o))=aw^int32(uint32(d)>>(uint(s)%32))
if s!=0{goto B
}
C:T= *_i32(a,uint32(f))
if T!=0{d=T
goto y
}
goto x
z:P=O
p=l2+8
D:as= *_i32(a,uint32(l2))
Q=as-P
at=base.I32_div_s(Q,int32(-32))
q=f+at<<2
au= *_i32(a,uint32(q))
r=base.I32_rem_s(Q,int32(32))
*_i32(a,uint32(q))=au^int32(uint32(d)>>(uint(r)%32))
if r!=0{goto E
}
F:S= *_i32(a,uint32(p))
if S!=0{P=S
p=p+4
goto D
}
goto A
E:R=q-4
av= *_i32(a,uint32(R))
*_i32(a,uint32(R))=int32(int64(av)^int64(d<<(uint(32-r)%32)))
goto F
B:ay= *_i32(a,uint32(N))
*_i32(a,uint32(N))=int32(int64(ay)^int64(d<<(uint(32-s)%32)))
goto C
m:Z=int32(base.Ui32(int32(-1))>>(uint(32-u)%32))&Y
goto n
o:v=aa
w=l2+8
G:ab=base.I32_div_s(v,int32(32))
x=b+ab<<2
aB= *_i32(a,uint32(x))
y=v-ab<<5
*_i32(a,uint32(x))=int32(int64(aB)^int64(g<<(uint(y)%32)))
if y==0{goto b
}
ac=int32(uint32(g)>>(uint(32-y)%32))
if ac==0{goto b
}
ad=x+4
aC= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aC^ac
b:ae= *_i32(a,uint32(w))
if ae!=0{v=ae
w=w+4
goto G
}
goto p
q:aE= *_i32(a,uint32(l0))
i=h
z=aE+h<<2-4
H:aF= *_i32(a,uint32(z))
if aF!=0{A=i
goto I
}
ai=1
if ai<i{i=i-ai
z=z-4
goto H
}
A=0
I: *_i32(a,uint32(l0)+4)=A
aj=A
goto r
s: *_i32(a,uint32(l0)+12)=0
goto t
}
func Fn19509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,x,c,y,z,p,A,b,B,C,D,E,F,q,G,r int32
var H,I,J,h,K,L,N,i,O,P,s,Q,R,S,T,U int32
var V,W,X,t,Y,Z,aa,j,ab,u,ac,ad,ae,af,g,v int32
var ag,w,ah,ai,aj,ak,al,am,k,an,ao,l,ap,aq,ar,n int32
var as,at,au,av,aw,o,ax,ay,az,aA,aB,d,e,aC,aD,aE int32
var aF int32
_,_,_,_,_,_=L,Q,ac,ah,aj,aE
f=0
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(c)+12)=f
if l1==f{goto d
}
b=Fn17197(m,24127332)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b!=0{goto e
}
f:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9131829,107,8430437)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=0
Fn17930(m,11,524320,q,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=f
e=b
b:aC= *_i32(a,uint32(c)+12)
Fn20024(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn17198(m,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
m.G0=c+16
return d
d:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9131829,100,8430437)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=0
Fn17930(m,11,786690,p,p)
a=m.M
A=m.ExcPending
if A==0{d=f
e=f
goto b
}
a:return 0
g:r=Fn20027(m,l3,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+12)=r
if r==0{goto h
}
switch l2-1{case 0:goto i
case 1:goto j
default:}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9131829,160,8430437)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
n=0
Fn17930(m,11,100,n,n)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=n
e=b
goto b
e:C=Fn17205(m,b,108,3,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{goto g
}
goto f
h:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9131829,113,8430437)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
Fn17930(m,11,524301,h,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=h
e=b
goto b
j:at=Fn19954(m,b,c+12)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto k
}
ay= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(c)+12)
aA=Fn19857(m,ay,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=aA
e=b
goto b
i:L=Fn17932(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=0
O=Fn19142(m,b,c+12,i,9844351)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto l
}
g=i
m:v=Fn17921(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if v<0{goto n
}
w=8388607
o:if w&v!=108{goto c
}
if g==0{goto c
}
ah=Fn17933(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=g
e=b
goto b
l:s=i
p:Q=Fn17935(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(c)+12)
U=Fn19857(m,S,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto q
}
W= *_i32(a,uint32(c)+12)
Fn20024(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=Fn20027(m,l3,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(c)+12)=t
if t==0{goto r
}
u=s+1
ac=Fn17932(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn19142(m,b,c+12,0,9844351)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{s=u
goto p
}
g=u
goto m
q:d=0
e=b
goto b
r:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9131829,147,8430437)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j=0
Fn17930(m,11,524301,j,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=j
e=b
goto b
c:aj=Fn17935(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if g==0{goto s
}
Fn17929(m,9131829,129,8430437)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=0
Fn17930(m,11,524297,l,l)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=l
e=b
goto b
n:w=2147483647
goto o
s:Fn17929(m,9131829,127,8430437)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
k=0
Fn17930(m,11,135,k,k)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=k
e=b
goto b
k:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9131829,155,8430437)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
o=0
Fn17930(m,11,135,o,o)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=o
e=b
goto b
}
func Fn19570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,I,l,c,J,h,n,K,L,N,e,O,y,P,b,Q int32
var f,R,S,z,i,o,T,U,V,d,A,W,B,X,Y,Z int32
var aa,ab,ac,C,ad,D,ae,E,af,ag,ah,p,ai,g,aj,ak int32
var al,t,am,an,ao,ap,aq,F,ar,q,as,at,au,u,av,aw int32
var ax,v,ay,az,aA,w,aB,aC,G,aD,aE,H,aF,aG,aH,r int32
var j,k,aI,aJ,aK,x int32
_,_=ag,aw
s=0
if l2==s{goto i
}
I= *_i32(a,uint32(l2))
l=I
j:c=Fn19436(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c!=0{goto k
}
l:if c!=0{goto m
}
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9132534,254,9010127)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
H=0
Fn17930(m,34,524303,H,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
r=s
d:j=0
k=r
b:Fn19549(m,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn19551(m,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn19451(m,c,12009)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
x=0
h:return x
c:Fn17094(m,f,24350756)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn19532(m,l1,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
r=y
goto d
i:l= -1
goto j
a:return 0
k: *_i32(a,uint32(c)+20)=12008
goto l
m:if l<=0{x=c
goto h
}
h=s
n:n=0
if l2==n{e=n
goto e
}
if h<0{e=n
goto e
}
K= *_i32(a,uint32(l2))
if K<=h{e=n
goto e
}
L= *_i32(a,uint32(l2)+4)
N= *_i32(a,uint32(L+h<<2))
e=N
e:O= *_i32(a,uint32(e)+8)
if O==0{goto o
}
p=Fn19746(m,l1,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if p==0{goto p
}
g=Fn17099(m,24349252)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if g==0{goto q
}
an=Fn19448(m,g,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto r
}
q=Fn17099(m,24350756)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if q==0{goto s
}
aw=Fn19448(m,c,q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
v=Fn17099(m,24350660)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(q))=v
if v==0{goto t
}
*_i32(a,uint32(v)+4)=g
aC= *_i32(a,uint32(q))
*_i32(a,uint32(aC))=0
u:G=h+1
if G!=l{h=G
goto n
}
x=c
goto h
o:y=0
P= *_i32(a,uint32(e)+4)
b=Fn19531(m,l1,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{r=y
goto d
}
f=Fn17099(m,24350756)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if f==0{goto c
}
if b==0{goto v
}
S= *_i32(a,uint32(b))
z=S
w:if 0<z{goto x
}
y:Fn19532(m,l1,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn19448(m,c,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto u
v:z= -1
goto w
x:i=0
z:o=0
if b==o{d=o
goto f
}
if i<0{d=o
goto f
}
T= *_i32(a,uint32(b))
if T<=i{d=o
goto f
}
U= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(U+i<<2))
d=V
f:A=Fn19571(m,f,l1,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 0<A{goto g
}
if A<0{goto c
}
B= *_i32(a,uint32(d)+4)
X=Fn37990(m,B,8560987)
a=m.M
if X==0{goto A
}
ab=Fn37990(m,B,8655287)
a=m.M
if ab!=0{goto g
}
ac= *_i32(a,uint32(d)+8)
C=Fn19573(m,l1,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(f)+8)=C
if C==0{goto c
}
g:D=i+1
if b==0{goto B
}
ae= *_i32(a,uint32(b))
E=ae
C:if D<E{i=D
goto z
}
goto y
A:Y= *_i32(a,uint32(d)+8)
Z=Fn19572(m,f+4,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto g
}
goto c
B:E= -1
goto C
p:r=0
goto d
q:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9132534,275,9010127)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t=0
Fn17930(m,34,524301,t,t)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j=t
k=p
goto b
r:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9132534,279,9010127)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
F=0
Fn17930(m,34,524303,F,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=g
k=p
goto b
s:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9132534,284,9010127)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
u=0
Fn17930(m,34,524301,u,u)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j=g
k=u
goto b
t:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9132534,289,9010127)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
w=0
Fn17930(m,34,524301,w,w)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
j=g
k=w
goto b
}
func Fn19929(m*base.Module,l0 int32)int32{a:=m.M
var e,C,b,i,j,D,E,F,d,p,G,q,r,s,H,I int32
var t,J,K,L,N,h,O,P,Q,R,S,T,k,U,u,V int32
var W,X,v,w,x,Y,Z,aa,ab,l,c,ac,ad,ae,af,ag int32
var ah,ai,aj,n,ak,al,am,y,an,z,ao,ap,aq,o,A,ar int32
var as,at,f,g,au,av,aw,B int32
_=V
e=0
C=m.G0
b=C-32
m.G0=b
*_i32(a,uint32(b)+8)=e
i= *_i32(a,uint32(l0)+84)
j= *_i32(a,uint32(l0)+96)
if i==e{d=e
goto c
}
if j<0{d=e
goto c
}
D= *_i32(a,uint32(i))
if D<=j{d=e
goto c
}
E= *_i32(a,uint32(i)+4)
F= *_i32(a,uint32(E+j<<2))
d=F
c: *_i64(a,uint32(l0)+116)=0
p=0
*_i32(a,uint32(l0)+108)=p
*_i32(a,uint32(l0)+104)=d
G=int32(*_u8(a,uint32(d)+133))
if G&36==p{goto h
}
B=1
i:m.G0=b+32
return B
h:q=e
j:r= *_i32(a,uint32(l0)+48)
if r!=0{goto k
}
h=0
*_i32(a,uint32(b)+28)=h
*_i32(a,uint32(b)+24)=h
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=h
O= *_i32(a,uint32(d)+28)
P= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(b)+20)=P
Q= *_i32(a,uint32(l0)+12)
R=Fn19934(m,l0,b+16,b+12,b+28,b+24,b+20,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto l
}
m:v= *_i32(a,uint32(b)+16)
if v!=0{x=v
goto d
}
w=0
l=w
c=w
e:if l==0{goto n
}
ac= *_i32(a,uint32(b)+8)
ad= *_i32(a,uint32(l0)+52)
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,l0,ac)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto o
}
if c==0{goto p
}
ag= *_i32(a,uint32(l0)+52)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto q
}
aj= *_i32(a,uint32(l0)+56)
n=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
switch n{case 0:f=c
g=n
goto b
default:case 2:z=n
goto f
}
p:al= *_i32(a,uint32(b)+8)
am= *_i32(a,uint32(l0)+56)
y=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,l0,al,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if y!=0{z=y
goto f
}
f=c
g=0
b:au= *_i32(a,uint32(b)+8)
Fn19968(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn19968(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+112)=0
B=g
goto i
r:f=0
g=z
goto b
k:s=0
*_i32(a,uint32(b)+28)=s
*_i32(a,uint32(b)+24)=s
H=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+8,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t= *_i32(a,uint32(b)+8)
if t!=0{goto s
}
t:l=H
c=0
goto e
a:return 0
s:J=Fn19933(m,l0,b+28,b+24,t,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+116)=J
L= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+108)=L
N= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+120)=N
goto t
d:Y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+108)=Y
Z= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+116)=Z
aa= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+120)=aa
*_i32(a,uint32(b)+8)=x
ab= *_i32(a,uint32(b)+12)
l=1
c=ab
goto e
l:T= *_i32(a,uint32(l0)+68)
k=m.T0[T].(func(*base.Module,int32,int32)int32)(m,l0,O)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if k==0{goto u
}
v:V=Fn19934(m,l0,b+16,b+12,b+28,b+24,b+20,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn19451(m,k,221)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto m
u:u= *_i32(a,uint32(b)+16)
if u!=0{x=u
goto d
}
goto v
w:if o!=32895{q=o
goto j
}
goto r
g: *_i32(a,uint32(l0)+100)=3
ar= *_i32(a,uint32(l0)+32)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=A
g=as
goto b
n:A=c
goto g
o:f=c
g=0
goto b
f: *_i32(a,uint32(l0)+112)=0
ao= *_i32(a,uint32(b)+8)
Fn19968(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn19968(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+8)=0
o= *_i32(a,uint32(l0)+120)
if q!=o{goto w
}
A=e
goto g
q:f=c
g=0
goto b
}
func Fn20212(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,aj,c,i,k,z,l,A,n,g,o,p,B,ak,C,al int32
var q,D,am,b,an,d,e,E,ao,F,f,ap,G,aq,H,ar int32
var I,as,J,at,K,au,L,av,N,aw,O,ax,P,ay,Q,az int32
var R,aA,S,aB,T,aC,aD,aE,U,aF,aG,V,r,W,X,aH int32
var aI,aJ,Y,Z,h,aa,ab,aK,aL,aM,aN,s int32
var t,ac,u,ad,v,j,w,x,aO,aP,ae,aQ,aR,af,aS,aT int64
var aU,aV,aW,aX,ag,aY,aZ,ah,a0,a1,ai,a2,a3,a4,a5,a6 int64
var a7 int64
y=0
aj=m.G0
c=aj-16
m.G0=c
t= *_i64(a,uint32(l0)+72)
ac=t+1
u=t+base.I64_extend_i32_u(int32(uint32(l2)>>4))
if uint64(ac)<=uint64(u){goto d
}
Z=l1
e:h=l2&15
if h!=0{goto f
}
g: *_i64(a,uint32(l0)+72)=u
s=1
b:m.G0=c+16
return s
d:k=l1
v=t
w=ac
i=k
ad=v
j=w
h:if ad&1==0{r=0
goto c
}
z=0
l= -1
x=j
i:A=1
n=z-A
if x&2==0{z=n
l=l-A
x=int64(uint64(x)>>1)
goto i
}
g=0-n
o= *_i32(a,uint32(l0)+20)
if uint32(g)<=uint32(o){r=g
goto c
}
p= *_i32(a,uint32(l0)+24)
if uint32(p)<=uint32(g){goto j
}
k:q=o<<4
D=l+o
l:am= *_i32(a,uint32(l0)+64)
b=am+q
an=int32(*_i8(a,uint32(b)))
d=1
e=b+16
E=int32(*_u8(a,uint32(b)+15))
ao=E<<(uint(d)%32)
*_u8(a,uint32(e)+15)=uint8(ao)
F=int32(*_u8(a,uint32(b)+14))
f=7
ap=F<<(uint(d)%32)|int32(uint32(E)>>(uint(f)%32))
*_u8(a,uint32(e)+14)=uint8(ap)
G=int32(*_u8(a,uint32(b)+13))
aq=G<<(uint(d)%32)|int32(uint32(F)>>(uint(f)%32))
*_u8(a,uint32(e)+13)=uint8(aq)
H=int32(*_u8(a,uint32(b)+12))
ar=H<<(uint(d)%32)|int32(uint32(G)>>(uint(f)%32))
*_u8(a,uint32(e)+12)=uint8(ar)
I=int32(*_u8(a,uint32(b)+11))
as=I<<(uint(d)%32)|int32(uint32(H)>>(uint(f)%32))
*_u8(a,uint32(e)+11)=uint8(as)
J=int32(*_u8(a,uint32(b)+10))
at=J<<(uint(d)%32)|int32(uint32(I)>>(uint(f)%32))
*_u8(a,uint32(e)+10)=uint8(at)
K=int32(*_u8(a,uint32(b)+9))
au=K<<(uint(d)%32)|int32(uint32(J)>>(uint(f)%32))
*_u8(a,uint32(e)+9)=uint8(au)
L=int32(*_u8(a,uint32(b)+8))
av=L<<(uint(d)%32)|int32(uint32(K)>>(uint(f)%32))
*_u8(a,uint32(e)+8)=uint8(av)
N=int32(*_u8(a,uint32(b)+7))
aw=N<<(uint(d)%32)|int32(uint32(L)>>(uint(f)%32))
*_u8(a,uint32(e)+7)=uint8(aw)
O=int32(*_u8(a,uint32(b)+6))
ax=O<<(uint(d)%32)|int32(uint32(N)>>(uint(f)%32))
*_u8(a,uint32(e)+6)=uint8(ax)
P=int32(*_u8(a,uint32(b)+5))
ay=P<<(uint(d)%32)|int32(uint32(O)>>(uint(f)%32))
*_u8(a,uint32(e)+5)=uint8(ay)
Q=int32(*_u8(a,uint32(b)+4))
az=Q<<(uint(d)%32)|int32(uint32(P)>>(uint(f)%32))
*_u8(a,uint32(e)+4)=uint8(az)
R=int32(*_u8(a,uint32(b)+3))
aA=R<<(uint(d)%32)|int32(uint32(Q)>>(uint(f)%32))
*_u8(a,uint32(e)+3)=uint8(aA)
S=int32(*_u8(a,uint32(b)+2))
aB=S<<(uint(d)%32)|int32(uint32(R)>>(uint(f)%32))
*_u8(a,uint32(e)+2)=uint8(aB)
T=int32(*_u8(a,uint32(b)+1))
aC=T<<(uint(d)%32)|int32(uint32(S)>>(uint(f)%32))
*_u8(a,uint32(e)+1)=uint8(aC)
aD=int32(*_u8(a,uint32(b)))
aE=aD<<(uint(d)%32)|int32(uint32(T)>>(uint(f)%32))
*_u8(a,uint32(e))=uint8(aE)
U=b+31
aF=int32(*_u8(a,uint32(U)))
aG=aF^int32(uint32(an)>>7)&135
*_u8(a,uint32(U))=uint8(aG)
V=D+1
if V!=0{q=q+16
D=V
goto l
}
*_i32(a,uint32(l0)+20)=g
r=g
c:W= *_i32(a,uint32(l0)+64)
if W==0{goto m
}
X=W+r<<4
aO= *_i64(a,uint32(X))
aP= *_i64(a,uint32(l0)+88)
ae=aO^aP
*_i64(a,uint32(l0)+88)=ae
aQ= *_i64(a,uint32(X)+8)
aR= *_i64(a,uint32(l0)+96)
af=aQ^aR
*_i64(a,uint32(l0)+96)=af
aS= *_i64(a,uint32(i))
*_i64(a,uint32(c))=aS^ae
aT= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c)+8)=aT^af
aH= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(l0))
m.T0[aI].(func(*base.Module,int32,int32,int32))(m,c,c,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aU= *_i64(a,uint32(l0)+104)
aV= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+104)=aU^aV
aW= *_i64(a,uint32(l0)+112)
aX= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+112)=aW^aX
Y=i+16
ag=j+1
if uint64(ag)<=uint64(u){k=Y
v=j
w=ag
i=k
ad=v
j=w
goto h
}
Z=Y
goto e
j:B=p+(0-(n+p))&-4+4
*_i32(a,uint32(l0)+24)=B
ak= *_i32(a,uint32(l0)+64)
C=Fn18723(m,ak,B,16,9134719,113)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if C==0{s=y
goto b
}
*_i32(a,uint32(l0)+64)=C
goto k
a:return 0
m:s=y
goto b
f:aY= *_i64(a,uint32(l0)+32)
aZ= *_i64(a,uint32(l0)+88)
ah=aY^aZ
*_i64(a,uint32(l0)+88)=ah
a0= *_i64(a,uint32(l0)+40)
a1= *_i64(a,uint32(l0)+96)
ai=a0^a1
*_i64(a,uint32(l0)+96)=ai
aa=h+c
ab=16-h
if ab!=0{goto n
}
o:if h!=0{goto p
}
q:aK=128
*_u8(a,uint32(aa))=uint8(aK)
a2= *_i64(a,uint32(c))
*_i64(a,uint32(c))=a2^ah
a3= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=a3^ai
aL= *_i32(a,uint32(l0)+8)
aM= *_i32(a,uint32(l0))
m.T0[aM].(func(*base.Module,int32,int32,int32))(m,c,c,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
a4= *_i64(a,uint32(l0)+104)
a5= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+104)=a4^a5
a6= *_i64(a,uint32(l0)+112)
a7= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+112)=a6^a7
goto g
n:base.MemoryFill(m,aa,int32(0),ab)
goto o
p:base.MemoryCopy(m,c,Z,h)
goto q
}
func Fn20619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,L,w,D,E,b,j,c,k,l,n,o,p,q,r,N int32
var O,P,Q,F,G,R,y,x,S,T,U,s,t,u,v,f int32
var g,h,i,H,I,V,W,X,Y,z,Z,aa,ab,ac,ad,A int32
var ae,af,ag,ah,ai,B,aj,J,K,ak,al,am,an,C,ao,d int32
e=0
L=m.G0
w=L-16
m.G0=w
D=1
if l0==e{d=D
goto b
}
E= *_i32(a,uint32(l0))
if E==0{d=D
goto b
}
b=l0
j=0
c=E
k=e
l=e
n=e
o=e
p=e
q=e
r=e
j:N=int32(*_u8(a,uint32(c)))
switch N-97{case 0:goto k
case 1:goto l
default:s=j
t=k
u=l
v=n
f=o
g=p
h=q
i=r
case 18:goto m
case 23:goto n
}
c:H=b+20
I= *_i32(a,uint32(H))
if I!=0{b=H
j=s
c=I
k=t
l=u
n=v
o=f
p=g
q=h
r=i
goto j
}
if g==0{goto f
}
V=Fn18902(m,g,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto f
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9125424,27,8569468)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z=0
Fn17930(m,57,104,z,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=z
b:m.G0=w+16
return d
d:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9110517,x,8676083)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(w))=c
Fn17930(m,57,252,9040380,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=0
goto b
o:if n==0{s=j
t=k
u=l
v=b
f=o
g=p
h=q
i=b
goto c
}
x=81
goto d
e:s=j
t=k
u=l
v=n
f=o
g=p
h=q
i=r
goto c
n:F=int32(*_u8(a,uint32(c)+1))
if F!=111{goto p
}
G=int32(*_u8(a,uint32(c)+2))
if G!=102{goto q
}
R=int32(*_u8(a,uint32(c)+3))
y=0-R
g:if y==0{goto o
}
goto e
m:Q=Fn37990(m,8873217,c+1)
a=m.M
if Q!=0{goto e
}
if k==0{s=j
t=b
u=l
v=n
f=o
g=p
h=b
i=r
goto c
}
x=70
goto d
l:P=Fn37990(m,8869392,c+1)
a=m.M
if P!=0{goto e
}
if l==0{s=j
t=k
u=b
v=n
f=o
g=b
h=q
i=r
goto c
}
x=59
goto d
k:O=Fn37990(m,8484294,c+1)
a=m.M
if O!=0{goto e
}
if j==0{s=b
t=k
u=l
v=n
f=b
g=p
h=q
i=r
goto c
}
x=48
goto d
p:y=111-F
goto g
q:y=102-G
goto g
a:return 0
f:if h==0{goto h
}
aa=Fn18902(m,h,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9125424,31,8569468)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
A=0
Fn17930(m,57,104,A,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=A
goto b
h:if i==0{goto i
}
af=Fn18897(m,i,l3&1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto i
}
Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9125424,36,8569468)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
B=0
Fn17930(m,57,104,B,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=B
goto b
i:J=1
if f==0{d=J
goto b
}
K=1
ak=Fn18897(m,f,int32(uint32(l3)>>(uint(K)%32))&K)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{d=J
goto b
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9125424,41,8569468)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
C=0
Fn17930(m,57,104,C,C)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=C
goto b
}
func Fn22951(m*base.Module,l0 int32){a:=m.M
var p,q,r,j,s,h,i,d,k,l,e,t,c,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,n,f int32
var o,L,b,g,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak int64
_,_,_,_=F,H,Y,aa
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
j=2
s= *_i32(a,uint32(l0)+20)
if s<=j{goto g
}
h=36
i=j
d=2
h:k= *_i32(a,uint32(l0)+16)
l=k+h
e=l-4
t= *_i32(a,uint32(l))
if t==0{goto i
}
if d<i{goto j
}
k:f=d+1
b:o=i+1
L= *_i32(a,uint32(l0)+20)
if o<L{h=h+16
i=o
d=f
goto h
}
*_i32(a,uint32(l0)+20)=f
if 2<f{goto d
}
l:b= *_i32(a,uint32(l0)+16)
g=l0+460
if b==g{goto d
}
ah= *_i64(a,uint32(b)+24)
*_i64(a,uint32(g)+24)=ah
ai= *_i64(a,uint32(b)+16)
*_i64(a,uint32(g)+16)=ai
aj= *_i64(a,uint32(b)+8)
*_i64(a,uint32(g)+8)=aj
ak= *_i64(a,uint32(b))
*_i64(a,uint32(g))=ak
N= *_i32(a,uint32(l0)+356)
if uint32(N)<=uint32(b){goto e
}
O= *_i32(a,uint32(l0)+348)
if uint32(O)<=uint32(b){goto m
}
Q= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(Q){goto e
}
R= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=R
*_i32(a,uint32(l0)+336)=b
c: *_i32(a,uint32(l0)+16)=g
d:ae=m.G0
m.G0=ae+32
return
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l0)+20)=2
goto l
i:c= *_i32(a,uint32(e))
if c!=0{goto n
}
o: *_i32(a,uint32(e))=0
f=d
goto b
n:u= *_i32(a,uint32(l0)+356)
if uint32(u)<=uint32(c){goto p
}
v= *_i32(a,uint32(l0)+348)
if uint32(v)<=uint32(c){goto q
}
x= *_i32(a,uint32(l0)+352)
if!(uint32(c)<uint32(x)){y= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=y
*_i32(a,uint32(l0)+336)=c
*_i32(a,uint32(e))=0
f=d
goto b
}
p:z= *_i32(a,uint32(l0)+528)
if z!=0{goto r
}
B= *(*int32)(unsafe.Add(a,_consts[138]))
if B!=0{goto s
}
t:J= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[J].(func(*base.Module,int32))(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto o
q:w= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=w
*_i32(a,uint32(l0)+344)=c
*_i32(a,uint32(e))=0
f=d
goto b
r:Fn22852(m,l0,c)
a=m.M
A=m.ExcPending
if A==0{*_i32(a,uint32(e))=0
f=d
goto b
}
a:return
s:C= *(*int32)(unsafe.Add(a,_consts[140]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=I-1
goto t
j:n=k+d<<4
af= *_i64(a,uint32(e)+8)
*_i64(a,uint32(n)+8)=af
ag= *_i64(a,uint32(e))
*_i64(a,uint32(n))=ag
goto k
e:S= *_i32(a,uint32(l0)+528)
if S!=0{goto u
}
U= *(*int32)(unsafe.Add(a,_consts[138]))
if U!=0{goto v
}
w:ac= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[ac].(func(*base.Module,int32))(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
m:P= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=P
*_i32(a,uint32(l0)+344)=b
goto c
u:Fn22852(m,l0,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
v:V= *(*int32)(unsafe.Add(a,_consts[140]))
W=m.T0[V].(func(*base.Module,int32)int32)(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=28166848
Z= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=Z-W
aa=28166884
ab= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=ab-1
goto w
}
func Fn23037(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,p,q,L,j,N,O,r,s,t,P,Q,b,u,k,d int32
var f,R,ai,v,w,g,e,l,aj,x,c,n,ak,S,y,z int32
var A,T,U,V,i,B,W,al,am,X,h,Y,o,C,D,E int32
var an,ao,F,Z,aa,G int32
var ab,H,ac,I,ad,J,ae,af,ag,ah int64
K=0
ab=0
p=1
if l3==p{goto i
}
q=3-l3
L=l2& -2
if L<=q{s=q
t=K
goto b
}
j=q
j:N=int32(*_u8(a,uint32(l0+j)))
O=base.B2i32(N!=0)
if N!=0{s=j
t=O
goto b
}
r=j+2
if r<L{j=r
goto j
}
s=r
t=O
b:P=1
Q=s^P
b=2
u=t
k=l0+l3&P
k:d=l0+Q
if uint32(d)<=uint32(k){g=k
e=p
goto c
}
f=k
l:R=int32(*_u8(a,uint32(f)))
ai=int32(*_u8(a,uint32(R)+uint32(_consts[143])))
if ai&1!=0{goto m
}
switch R-43{case 0:goto n
default:w=f
case 2:goto o
}
d:g=w
e=p
c:if uint32(d)<=uint32(g){c=g
goto e
}
l=g
p:aj=int32(*_u8(a,uint32(l)))
if aj!=48{c=l
goto e
}
x=l+b
if uint32(x)<uint32(d){l=x
goto p
}
c=x
e:if uint32(d)<=uint32(c){goto q
}
n=0
H=ab
r:ak=int32(*_i8(a,uint32(n+c)))
S=ak-48
if 9<uint32(S){z=n
I=H
A=u
goto s
}
ac=base.I64_extend_i32_u(S)+H*10
y=n+b
if uint32(c+y)<uint32(d){n=y
H=ac
goto r
}
z=y
I=ac
A=1
s:if 0<=I{T=A
U=z
J=I
goto f
}
if e!=0{goto t
}
ad=int64(-9223372036854775807-1)
u:V=A
i=z
af=ad
v: *_i64(a,uint32(l1))=af
if i!=0{goto g
}
if g!=c{goto g
}
h= -1
a:Y=b*19
if uint32(i)<uint32(Y){G=h
goto h
}
if uint32(Y)<uint32(i){goto w
}
o=0
C=c
x:D=int32(*_u8(a,uint32(C)))
E=int32(*_u8(a,uint32(o)+uint32(_consts[144])))
an=base.B2i32(D!=E)
if an==0{goto y
}
z:if D!=E{goto A
}
ao=int32(*_i8(a,uint32(c+b*18)))
F=ao-56
B:if F<0{G=h
goto h
}
if e!=0{goto C
}
ag=int64(-9223372036854775807-1)
D: *_i64(a,uint32(l1))=ag
if e!=0{goto E
}
Z=h
F:if F!=0{goto G
}
aa=Z
H:G=aa
h:return G
i:Q=l2
b=1
u=K
k=l0
goto k
m:v=f+b
if uint32(v)<uint32(d){f=v
goto l
}
w=v
goto d
n:w=f+b
goto d
o:g=f+b
e=0
goto c
f:if e!=0{goto I
}
ae=0-J
J:V=T
i=U
af=ae
goto v
q:T=1
U=0
J=ab
goto f
t:ad=9223372036854775807
goto u
I:ae=J
goto J
g:if V!=0{h=u
goto a
}
B=i+c
K:W=1
al=int32(*_u8(a,uint32(B)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[143])))
if am&W==0{h=W
goto a
}
X=B+b
if uint32(X)<uint32(d){B=X
goto K
}
h=0
goto a
w:if e!=0{goto L
}
ah=int64(-9223372036854775807-1)
M: *_i64(a,uint32(l1))=ah
return 2
y:if uint32(o)<17{o=o+1
C=C+b
goto x
}
goto z
A:F=(base.I32_extend8_s(D)-base.I32_extend8_s(E))*10
goto B
C:ag=9223372036854775807
goto D
E:Z=3
goto F
G:aa=2
goto H
L:ah=9223372036854775807
goto M
}
func Fn23092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,y,z,A,B,j,C,D,E,e,F,G,H,I,J,f int32
var K,L,N,g,O,P,k,Q,R,S,T,U,l,V,n,W int32
var o,p,c,X,q,Y,b,d,h,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,r,am,i,an,ao,s,ap int32
var t,u,v,w int64
_,_,_=L,ag,ai
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
A= *(*int32)(unsafe.Add(a,_consts[138]))
if A!=0{goto h
}
P= *(*int32)(unsafe.Add(a,_consts[148]))
k=m.T0[P].(func(*base.Module,int32)int32)(m,12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k!=0{b=k
goto c
}
e:R=int32(*_u8(a,uint32(l0)+87))
if R!=0{goto b
}
S=int32(*_u8(a,uint32(l0)+88))
if S!=0{goto b
}
T=1
*_u8(a,uint32(l0)+87)=uint8(T)
U= *_i32(a,uint32(l0)+200)
if 0<U{goto i
}
j:l=0
*_u16(a,uint32(l0)+308)=uint16(l)
V= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=V+1
n= *_i32(a,uint32(l0)+268)
if n==l{goto b
}
Fn22913(m,n,8402340,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(o)+12)=7
p= *_i32(a,uint32(o)+168)
if p==0{goto b
}
c=p
k: *_i32(a,uint32(c)+12)=7
X= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=X+1
q= *_i32(a,uint32(c)+168)
if q!=0{c=q
goto k
}
b:Fn22860(m,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
i=1
f:an=Fn22912(m,l0,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=an
l:ap=m.G0
m.G0=ap+32
return s
g:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=15565
d=0
*_i32(a,uint32(b))=d
h=Fn23091(m,l0,l1,l2,1,l3,15588,d,d,d,d,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b))
if aa==0{goto m
}
n:if h!=0{i=h
goto f
}
r=0
am=int32(*_u8(a,uint32(l0)+87))
if am==r{s=r
goto l
}
i=h
goto f
h:B= *(*int32)(unsafe.Add(a,_consts[145]))
j=m.T0[B].(func(*base.Module,int32)int32)(m,12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[146]))
if uint32(D)<=11{goto o
}
p:t= *(*int64)(unsafe.Add(a,_consts[147]))
if t<=0{goto d
}
u=base.I64_extend_i32_s(j)
v=int64(*(*uint32)(unsafe.Add(a,_consts[141])))
if t-u<=v{goto q
}
*(*int32)(unsafe.Add(a,_consts[149]))=0
d:E= *(*int32)(unsafe.Add(a,_consts[148]))
e=m.T0[E].(func(*base.Module,int32)int32)(m,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e==0{goto e
}
G= *(*int32)(unsafe.Add(a,_consts[140]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[141]))
f=H+J
*(*int32)(unsafe.Add(a,_consts[141]))=f
K= *(*int32)(unsafe.Add(a,_consts[150]))
if uint32(K)<uint32(f){goto r
}
s:L=28166884
N= *(*int32)(unsafe.Add(a,_consts[142]))
g=N+1
*(*int32)(unsafe.Add(a,_consts[142]))=g
O= *(*int32)(unsafe.Add(a,_consts[151]))
if uint32(g)<=uint32(O){b=e
goto c
}
*(*int32)(unsafe.Add(a,_consts[151]))=g
b=e
goto c
a:return 0
o: *(*int32)(unsafe.Add(a,_consts[146]))=12
goto p
q: *(*int32)(unsafe.Add(a,_consts[149]))=1
w= *(*int64)(unsafe.Add(a,_consts[152]))
if w==0{goto d
}
if v<w-u{goto d
}
goto e
r: *(*int32)(unsafe.Add(a,_consts[150]))=f
goto s
i: *_i32(a,uint32(l0)+296)=1
goto j
m:Fn22860(m,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[138]))
if ac!=0{goto t
}
u:ak= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto n
t:ad= *(*int32)(unsafe.Add(a,_consts[140]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=28166848
ah= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=ah-ae
ai=28166884
aj= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=aj-1
goto u
}
func Fn23685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,b,r,i,n,o,f,s,t,u,v,w,x,e,y,j int32
var z,h,A,d,B,C,D,k,E,c,F,G,H,I,p,J int32
var K int32
var l,g,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int64
var aa,ab,ac,ad int64
_,_=w,J
q=m.G0
b=q-96
m.G0=b
r= *_i32(a,uint32(l3)+40)
if r!=0{goto b
}
i= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1+l2<<4+8))
if n!=0{goto f
}
v=int32(*_u8(a,uint32(i)+87))
if v!=0{goto b
}
e=0
d:y=int32(*_u8(a,uint32(l3)))
if y!=114{goto g
}
j= *_i32(a,uint32(l3)+8)
if j==0{goto h
}
z=Fn37997(m,j)
a=m.M
h=z&1073741823
if h==0{goto i
}
A= *_i32(a,uint32(l0))
d=Fn22872(m,A,base.I64_extend_i32_u(h+53))
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d==0{goto j
}
g=0
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d))=g
*_i64(a,uint32(d)+8)=g
*_i32(a,uint32(d)+48)=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
C=65535
*_u16(a,uint32(d)+34)=uint16(C)
D=114
*_u8(a,uint32(d))=uint8(D)
k=d+52
*_i32(a,uint32(d)+8)=k
if h!=0{goto k
}
l: *_i32(a,uint32(d)+24)=1
E=0
*_u8(a,uint32(h+k))=uint8(E)
*_i32(a,uint32(d)+12)=e
*_i32(a,uint32(d)+4)=8704
c=d
c:F= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+56)=F
L= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+48)=L
N= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+40)=N
O= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+32)=O
P= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+24)=P
Q= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+16)=Q
R= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=R
G= *_i32(a,uint32(l3)+48)
*_i32(a,uint32(c)+48)=G
S= *_i64(a,uint32(l3)+40)
*_i64(a,uint32(c)+40)=S
T= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(c)+32)=T
U= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(c)+24)=U
V= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(c)+16)=V
W= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(c)+8)=W
X= *_i64(a,uint32(l3))
*_i64(a,uint32(c))=X
H= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l3)+48)=H
Y= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l3)+40)=Y
Z= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l3)+32)=Z
aa= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l3)+24)=aa
ab= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l3)+16)=ab
ac= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l3)+8)=ac
ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l3))=ad
I=int32(*_u8(a,uint32(l3)+7))
if I&1==0{goto e
}
p= *_i32(a,uint32(l3)+44)
if p==0{goto e
}
*_i32(a,uint32(p)+72)=l3
e:J=Fn23516(m,l0,15642,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+96
return
m:w=Fn23462(m,b- -64,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=f
goto d
f:o=0
f=Fn23499(m,i,n,o,o)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(i)+87))
if t!=0{goto n
}
if l4<=0{e=f
goto d
}
l=0
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+80)=l
*_i64(a,uint32(b)+72)=l
*_i32(a,uint32(b)+88)=l4
*_i32(a,uint32(b)+68)=15670
if f!=0{goto m
}
e=0
goto d
a:return
n:if f==0{goto b
}
Fn22853(m,i,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:c=e
goto c
h:c=e
goto c
i:c=e
goto c
j:c=e
goto c
k:base.MemoryCopy(m,k,j,h)
goto l
}
func Fn23742(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,b,h,z,A,B,C,i,j,D,c,E,k,l,F,G int32
var H,I,d,J,e,f,n,K,o,L,N,O,g,P,p,q int32
var Q,R,S,r,T,U,V,s,W,t,u,X,Y,Z,aa,v int32
var ab,w,ac,ad,ae,af,ag,x,ah,ai,aj,ak int32
_=aj
y=m.G0
b=y-176
m.G0=b
h= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(l1)+4)
A=int32(*_u8(a,uint32(l2)+64))
B= *_i32(a,uint32(l0))
C=256
*_u16(a,uint32(b)+172)=uint16(C)
*_i32(a,uint32(b)+168)=0
*_i64(a,uint32(b)+160)=4294967296000000100
*_i32(a,uint32(b)+152)=B
i=48
j=z+A*i+8
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+156)=b+i
Fn22868(m,b+152,9560728,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c= *_i32(a,uint32(l2)+84)
E=int32(*_u8(a,uint32(c)+41))
if E&1!=0{goto f
}
d=int32(*_u16(a,uint32(c)+46))
J=int32(*_u16(a,uint32(c)+24))
if uint32(J)<=uint32(d){goto b
}
e=d
f=d<<1
g:n= *_i32(a,uint32(c)+32)
K= *_i32(a,uint32(n)+4)
o=int32(*_u16(a,uint32(K+f)))
switch o-65534{case 0:g=9337695
goto d
case 1:goto h
default:}
L= *_i32(a,uint32(n)+12)
N= *_i32(a,uint32(L)+4)
O= *_i32(a,uint32(N+base.I32_extend16_s(o)*12))
g=O
d:P=int32(*_u16(a,uint32(c)+46))
if uint32(e)<=uint32(P){goto e
}
p= *_i32(a,uint32(b)+168)
q=p+5
Q= *_i32(a,uint32(b)+160)
if uint32(Q)<=uint32(q){goto i
}
*_i32(a,uint32(b)+168)=q
S= *_i32(a,uint32(b)+156)
r=S+p
T=int32(*(*uint8)(unsafe.Add(a,_consts[153])))
*_u8(a,uint32(r)+4)=uint8(T)
U= *(*int32)(unsafe.Add(a,_consts[154]))
*_i32(a,uint32(r))=U
e: *_i32(a,uint32(b))=g
Fn22868(m,b+152,9335153,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s=e+1
W=int32(*_u16(a,uint32(c)+24))
if uint32(s)<uint32(W){e=s
f=f+2
goto g
}
b:t= *_i32(a,uint32(b)+168)
u=t+1
X= *_i32(a,uint32(b)+160)
if uint32(X)<=uint32(u){goto j
}
*_i32(a,uint32(b)+168)=u
Z= *_i32(a,uint32(b)+156)
aa=41
*_u8(a,uint32(Z+t))=uint8(aa)
k:v= *_i32(a,uint32(b)+156)
if v==0{goto c
}
ab= *_i32(a,uint32(b)+168)
w=0
*_u8(a,uint32(v+ab))=uint8(w)
ac= *_i32(a,uint32(b)+164)
if ac==w{goto c
}
ad=int32(*_u8(a,uint32(b)+173))
if ad&4!=0{goto c
}
ae=Fn22875(m,b+152)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
x=ae
l:ah= *_i32(a,uint32(h)+108)
ai= *_i32(a,uint32(l0)+232)
aj=Fn23478(m,h,190,ah,ai,0,x,-7)
a=m.M
ak=m.ExcPending
if ak==0{m.G0=b+176
return
}
a:return
f:k= *_i32(a,uint32(j)+8)
l=int32(*_i16(a,uint32(k)+32))
if 0<=l{goto m
}
Fn22868(m,b+152,9335203,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
m:F= *_i32(a,uint32(k)+4)
G= *_i32(a,uint32(F+l*12))
*_i32(a,uint32(b)+16)=G
Fn22868(m,b+152,9335153,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
h:g=9016641
goto d
i:Fn22863(m,b+152,9609263,5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto e
j:Fn22863(m,b+152,9560404,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto k
c:ag= *_i32(a,uint32(b)+156)
x=ag
goto l
}
func Fn24085(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,Z,aa,f,x,n,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var y,z,h,al,am,c,an,o,ao,A,ap,aq,B,p,C,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,q,r,i,aD,b int32
var D,s,E,F,G,d,t,H,I,J,u,K,g,L,j,N int32
var v,O,P,w,k,Q,R,S,T,U,V,aE,W,e,aF,l int32
var aG,X int64
_,_,_,_=af,ah,ax,az
Y=m.G0
Z=m.G4
if Y-Z<65536{goto f
}
aa=m.G0
f=aa-32
m.G0=f
x= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l1)+12)
if n!=0{goto g
}
h:y= *_i32(a,uint32(l1)+8)
z=y+1
*_i32(a,uint32(l1)+8)=z
h= *_i32(a,uint32(l1)+16)
if h!=0{goto i
}
am= *_i32(a,uint32(x)+8)
if am<=y{goto j
}
aG=int64(*_u32(a,uint32(x)))
X=base.I64_extend_i32_s(z)+aG<<37
c=Fn24094(m,l0,X)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+12)=0
c:m.G0=f+32
return
f:base.Wasm_trap_unreachable()
for{}
g:ab= *(*int32)(unsafe.Add(a,_consts[138]))
if ab!=0{goto m
}
n:aj= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[aj].(func(*base.Module,int32))(m,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto h
m:ac= *(*int32)(unsafe.Add(a,_consts[140]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,n)
a=m.M
ae=m.ExcPending
if ae==0{af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=ai-1
goto n
}
b:return
j: *_i32(a,uint32(l1)+12)=0
goto c
e:i= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l1)+48)=i
if r<=i{goto o
}
aD= *_i32(a,uint32(q))
b=aD+i
D=int32(*_i8(a,uint32(b)))
s=D&255
if 0<=D{goto p
}
E=int32(*_i8(a,uint32(b)+1))
F=E&255
if 0<=E{goto q
}
G=int32(*_i8(a,uint32(b)+2))
if 0<=G{goto r
}
d=f+24
t=int32(*_i8(a,uint32(b)))
if 0<=t{goto s
}
H=255
I=t&H
J=int32(*_i8(a,uint32(b)+1))
u=J&H
if 0<=J{goto t
}
K=int32(*_i8(a,uint32(b)+2))
g=(K&127|I<<14)&2080895
if 0<=K{goto u
}
L=int32(*_i8(a,uint32(b)+3))
j=(u<<14|L&127)&2080895
if 0<=L{goto v
}
N=int32(*_u8(a,uint32(b)+4))
v=N|g<<14
O=base.I32_extend8_s(N)
if 0<=O{goto w
}
P=int32(*_i8(a,uint32(b)+5))
w=P&255|j<<14
k=j|g<<7
if 0<=P{goto x
}
Q=int32(*_i8(a,uint32(b)+6))
R=Q&255|v<<14
if 0<=Q{goto y
}
T=int32(*_i8(a,uint32(b)+7))
U=T&255|w<<14
V=R&2080895
if 0<=T{goto z
}
aE=int32(*_u8(a,uint32(b)+8))
W=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(U<<8&532709120|(aE|V<<(uint(W)%32)))|base.I64_extend_i32_u(int32(uint32(O)>>3)&W|k<<4)<<32
e=9
a:aF= *_i32(a,uint32(f)+24)
*_i32(a,uint32(l1)+52)=aF&2147483647
l=e
d: *_i32(a,uint32(l1)+48)=l+i
goto c
i: *_i32(a,uint32(l1)+16)=0
*_i32(a,uint32(l1)+12)=h
al= *_i32(a,uint32(h)+4)
q=h
r=al
goto e
A: *_i32(a,uint32(l1)+12)=c
q=c
r=o
goto e
k:o= *_i32(a,uint32(c)+4)
if o<=3{goto B
}
A= *_i32(a,uint32(c))
ap=int32(*_u8(a,uint32(A)+2))
aq=int32(*_u8(a,uint32(A)+3))
B=ap<<8|aq
*_i32(a,uint32(c)+8)=B
p=B
C:if base.B2i32(p<=o)&base.B2i32(4<=p)!=0{goto A
}
*_i32(a,uint32(l0)+44)=267
C= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(C)+12)
*_i32(a,uint32(f)+8)=ar
*_i64(a,uint32(f))=X
Fn24032(m,C,9593092,f)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
at= *(*int32)(unsafe.Add(a,_consts[138]))
if at!=0{goto D
}
E:aB= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[aB].(func(*base.Module,int32))(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
goto l
B:ao= *_i32(a,uint32(c)+8)
p=ao
goto C
D:au= *(*int32)(unsafe.Add(a,_consts[140]))
av=m.T0[au].(func(*base.Module,int32)int32)(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax=28166848
ay= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=ay-av
az=28166884
aA= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=aA-1
goto E
o: *_i32(a,uint32(l1)+52)=r+1
goto c
p: *_i32(a,uint32(l1)+52)=s
l=1
goto d
q: *_i32(a,uint32(l1)+52)=s<<7&16256|F
l=2
goto d
r: *_i32(a,uint32(l1)+52)=F<<7&16256|s<<14&2080768|G
l=3
goto d
s: *_i64(a,uint32(d))=base.I64_extend_i32_u(t)&255
e=1
goto a
t: *_i64(a,uint32(d))=base.I64_extend_i32_u(I<<7&16256|u)
e=2
goto a
u: *_i64(a,uint32(d))=base.I64_extend_i32_u(g|u<<7&16256)
e=3
goto a
v: *_i64(a,uint32(d))=base.I64_extend_i32_u(j|g<<7)
e=4
goto a
w: *_i64(a,uint32(d))=base.I64_extend_i32_u(v|j<<7)|base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
e=5
goto a
x: *_i64(a,uint32(d))=base.I64_extend_i32_u(w|v<<7&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
e=6
goto a
y:S=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(R&-266354561|w<<(uint(S)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
e=S
goto a
z: *_i64(a,uint32(d))=base.I64_extend_i32_u(U&-266354561|V<<7)|base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
e=8
goto a
}
func Fn24125(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,e,A,B,f,C,D,E,h,F,G,l,n,i,j,o int32
var H,I,J,p,K,k,q,L,N,O,r,P,s,Q,R,b int32
var S,T,U,V,t,u,W,v,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,w,x,aj,ak,g,al,am,an int32
var c,d,ao,y int64
_,_=ab,ad
z=m.G0
e=z-16
m.G0=e
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+120)
base.MemoryFill(m,l1,int32(0),int32(96))
*_i32(a,uint32(l1))=l2
f=B+20
C= *_i32(a,uint32(l0)+44)
if C!=0{goto c
}
D=Fn22857(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto h
}
i: *_i32(a,uint32(l0)+44)=7
c:i=1
*_i32(a,uint32(l1)+88)=i
*_u8(a,uint32(l1)+58)=uint8(i)
*_i32(a,uint32(l1)+4)=i
j= *_i32(a,uint32(l1)+32)
if uint32(f)<=uint32(j){goto d
}
if j!=0{goto j
}
o=64
k:c=base.I64_extend_i32_s(o)
l:if uint64(c)<uint64(base.I64_extend_i32_u(f)){c=c<<1
goto l
}
H= *_i32(a,uint32(l1)+24)
I=Fn22857(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto e
}
p=Fn22861(m,H,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{goto e
}
*_i32(a,uint32(l1)+24)=p
*_u32(a,uint32(l1)+32)=uint32(c)
d:k= *_i32(a,uint32(l1)+20)
if uint32(f)<=uint32(k){goto f
}
if k!=0{goto m
}
q=64
n:d=base.I64_extend_i32_s(q)
o:if uint64(d)<uint64(base.I64_extend_i32_u(f)){d=d<<1
goto o
}
L= *_i32(a,uint32(l1)+12)
N=Fn22857(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto g
}
r=Fn22861(m,L,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r==0{goto g
}
*_i32(a,uint32(l1)+12)=r
*_u32(a,uint32(l1)+20)=uint32(d)
f:s=l0- -64
Q= *_i32(a,uint32(l0)+64)
if Q==0{goto p
}
q:ah= *_i32(a,uint32(l0)+44)
if ah!=0{goto b
}
ai= *_i32(a,uint32(l1)+12)
w=0
*_i32(a,uint32(ai))=w
*_i32(a,uint32(l1)+16)=4
y=int64(*_i32(a,uint32(l1)))
x= *_i32(a,uint32(s))
aj=Fn23021(m,x,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto b
}
g= *_i32(a,uint32(x)+100)
al=int32(*_u8(a,uint32(g)+17))
if al&144!=0{goto r
}
an=4
*_u16(a,uint32(g)+16)=uint16(an)
*_i64(a,uint32(g))=y
b:m.G0=e+16
return
s:G= *_i32(a,uint32(l1)+68)
l=G<<5
n=32-l
if n!=0{goto t
}
u: *_i32(a,uint32(l1)+68)=1
*_i32(a,uint32(l1)+72)=h
goto c
a:return
h:h=Fn22861(m,0,32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h!=0{goto s
}
goto i
t:base.MemoryFill(m,h+l,int32(0),n)
goto u
j:o=j
goto k
e: *_i32(a,uint32(l0)+44)=7
goto d
m:q=k
goto n
g: *_i32(a,uint32(l0)+44)=7
goto f
p:R= *_i32(a,uint32(l0))
ao= *_i64(a,uint32(R)+8)
*_i64(a,uint32(e))=ao
b=Fn22877(m,9543447,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+44)
if T==0{goto v
}
if b==0{goto b
}
w:X= *(*int32)(unsafe.Add(a,_consts[138]))
if X!=0{goto x
}
y:af= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[af].(func(*base.Module,int32))(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto q
v:if b==0{*_i32(a,uint32(l0)+44)=7
goto b
}
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U))
t=0
u=Fn22900(m,V,b,-1,133,t,s,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if u==1{goto z
}
v=u
A: *_i32(a,uint32(l0)+44)=v
goto w
z:v=11
goto A
x:Y= *(*int32)(unsafe.Add(a,_consts[140]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=28166848
ac= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=ac-Z
ad=28166884
ae= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=ae-1
goto y
r:Fn22916(m,g,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
goto b
}
func Fn24129(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,p,q,F,G,H,b,g,r,h,I,s,J,K,L,i int32
var N,O,t,u,P,Q,c,R,v,w,j,S,x,T,U,V int32
var k,W,X,y,z,Y,Z,aa,ab,ac,l,n,ad,A,ae,af int32
var ag,o,ah,ai,B,C,aj,ak,al,D,am int32
var d,e,an,ao,f int64
E= *_i32(a,uint32(l1)+12)
p=int32(*_u16(a,uint32(l1)+16))
q=8
F=p<<(uint(q)%32)|int32(uint32(p)>>(uint(q)%32))
*_u16(a,uint32(E)+2)=uint16(F)
G=int32(*_u8(a,uint32(l1)+58))
if G!=0{goto g
}
c= *_i32(a,uint32(l1)+28)
if c==0{goto c
}
R= *_i32(a,uint32(l1)+24)
v= *_i32(a,uint32(l1)+16)
w=v+c
j= *_i32(a,uint32(l1)+20)
if uint32(w)<=uint32(j){goto h
}
if j!=0{goto i
}
x=64
j:e=base.I64_extend_i32_s(x)
k:if uint64(e)<uint64(base.I64_extend_i32_u(w)){e=e<<1
goto k
}
T= *_i32(a,uint32(l1)+12)
U=Fn22857(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto d
}
k=Fn22861(m,T,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if k==0{goto d
}
*_i32(a,uint32(l1)+12)=k
*_u32(a,uint32(l1)+20)=uint32(e)
X= *_i32(a,uint32(l1)+16)
y=k
z=X
l:if c!=0{goto m
}
n:Y= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=Y+c
c:an=int64(*_i32(a,uint32(l1)+4))
ao=int64(*_u32(a,uint32(l1)))
aa= *_i32(a,uint32(l1)+12)
ab= *_i32(a,uint32(l1)+16)
Fn24056(m,l0,an+ao<<37,aa,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=0
*_i32(a,uint32(l1)+28)=l
*_i32(a,uint32(l1)+16)=l
n= *_i32(a,uint32(l1)+20)
if 4<=uint32(n){goto o
}
if n!=0{goto p
}
A=64
q:f=base.I64_extend_i32_u(A)
r:if uint64(f)<4{f=f<<1
goto r
}
ae= *_i32(a,uint32(l1)+12)
af=Fn22857(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto e
}
o=Fn22861(m,ae,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if o==0{goto e
}
*_i32(a,uint32(l1)+12)=o
*_u32(a,uint32(l1)+20)=uint32(f)
ai= *_i32(a,uint32(l1)+16)
B=o
C=ai
s: *_i32(a,uint32(B+C))=0
aj= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=aj+4
t: *_i32(a,uint32(l1)+8)=0
ak=257
*_u16(a,uint32(l1)+57)=uint16(ak)
al= *_i32(a,uint32(l1)+4)
D=1
*_i32(a,uint32(l1)+4)=al+D
am= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l1)+60)=am+D
return
b:Z= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l1)+64)=Z+1
goto c
d: *_i32(a,uint32(l0)+44)=7
goto c
f: *_i32(a,uint32(l0)+44)=7
goto b
g:H=int32(*_u8(a,uint32(l1)+57))
if H==0{goto b
}
b= *_i32(a,uint32(l1)+72)
g= *_i32(a,uint32(b)+20)
if g<=0{goto b
}
r=g+9
h= *_i32(a,uint32(b)+24)
if uint32(r)<=uint32(h){goto u
}
if h!=0{goto v
}
s=64
w:d=base.I64_extend_i32_s(s)
x:if uint64(d)<uint64(base.I64_extend_i32_u(r)){d=d<<1
goto x
}
J= *_i32(a,uint32(b)+16)
K=Fn22857(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto f
}
i=Fn22861(m,J,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if i==0{goto f
}
*_i32(a,uint32(b)+16)=i
*_u32(a,uint32(b)+24)=uint32(d)
O= *_i32(a,uint32(b)+20)
t=O
u=i
y:P=0
*_u8(a,uint32(t+u))=uint8(P)
Q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=Q+1
goto b
u:I= *_i32(a,uint32(b)+16)
t=g
u=I
goto y
v:s=h
goto w
a:return
h:S= *_i32(a,uint32(l1)+12)
y=S
z=v
goto l
i:x=j
goto j
m:base.MemoryCopy(m,y+z,R,c)
goto n
e: *_i32(a,uint32(l0)+44)=7
goto t
o:ad= *_i32(a,uint32(l1)+12)
B=ad
C=l
goto s
p:A=n
goto q
}
func Fn24387(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,d,b,i,c,j,x,y,k,z,A,l,f,e,B,C int32
var n,D,E,o,p,F,q,G,H,r,s,I,J,K,t,u int32
var L,N,O,g,h,P,v,Q,R,S,T,U,V int32
w=m.G0
d=w-16
m.G0=d
b= *_i32(a,uint32(l0)+8)
i=int32(*_u8(a,uint32(b)+113))
if i&5==1{goto g
}
h:m.G0=d+16
return
g:c= *_i32(a,uint32(b)+52)
j=int32(*_u8(a,uint32(l1)+2107))
x=int32(*_u8(a,uint32(l1)+2106))
if j&x==0{goto b
}
switch j-1{case 0:goto i
case 1:goto j
default:case 3:goto k
}
b:f=int32(*_u8(a,uint32(l1)+2105))
if c==32{goto c
}
if f&4==0{goto c
}
e= *_i32(a,uint32(l0)+8)
B=int32(*_u8(a,uint32(e)+113))
if B&2!=0{goto l
}
n=4
*_i32(a,uint32(e)+28)=n
D=int32(*_u8(a,uint32(e)+113))
E=D|2
*_u8(a,uint32(e)+113)=uint8(E)
o=n
m:if o!=0{goto c
}
p=8564401
n: *_i32(a,uint32(b)+72)= -1
*_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+80)=32
F=5
*_u8(a,uint32(b)+76)=uint8(F)
q=9399037
*_i32(a,uint32(b)+60)=q
G=int32(*_u8(a,uint32(b)+84))
H=G&254
*_u8(a,uint32(b)+84)=uint8(H)
g=p
h=q
d: *_i32(a,uint32(b)+88)=2
P=int32(*_u8(a,uint32(l1)+1075))
if P&64==0{goto a
}
v= *_i32(a,uint32(l1)+2064)
if v!=0{goto o
}
p:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+8)
if S<=0{goto a
}
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=h
Fn24491(m,l1,l0,8616308,d)
a=m.M
T=m.ExcPending
if T!=0{goto q
}
a:U=int32(*_u8(a,uint32(b)+113))
V=U|4
*_u8(a,uint32(b)+113)=uint8(V)
goto h
e: *_i32(a,uint32(b)+80)=8
*_i32(a,uint32(b)+72)= -1
*_i64(a,uint32(b)+64)=0
u=9418164
*_i32(a,uint32(b)+60)=u
L=int32(*_u8(a,uint32(b)+112))
*_u8(a,uint32(b)+76)=uint8(L)
N=int32(*_u8(a,uint32(b)+84))
O=N&254
*_u8(a,uint32(b)+84)=uint8(O)
g=t
h=u
goto d
r:if c==16{goto a
}
if f&1==0{goto a
}
t=8564401
goto e
f: *_i32(a,uint32(b)+80)=16
*_i32(a,uint32(b)+72)= -1
*_i64(a,uint32(b)+64)=0
s=9404147
*_i32(a,uint32(b)+60)=s
I=int32(*_u8(a,uint32(b)+112))
*_u8(a,uint32(b)+76)=uint8(I)
J=int32(*_u8(a,uint32(b)+84))
K=J&254
*_u8(a,uint32(b)+84)=uint8(K)
g=r
h=s
goto d
c:switch c-8{case 0,8:goto a
default:}
if f&2==0{goto r
}
r=8564401
goto f
i:if(c-8)&-9==0{goto b
}
t=8741983
goto e
j:if c==16{goto b
}
r=8741983
goto f
k:if i&2!=0{goto s
}
k=4
*_i32(a,uint32(b)+28)=k
z=int32(*_u8(a,uint32(b)+113))
A=z|2
*_u8(a,uint32(b)+113)=uint8(A)
l=k
t:if c==32{goto b
}
if l!=0{goto b
}
p=8741983
goto n
s:y= *_i32(a,uint32(b)+28)
l=y
goto t
l:C= *_i32(a,uint32(e)+28)
o=C
goto m
o:Q= *_i32(a,uint32(v)+4)
if Q<=0{goto a
}
goto p
q:return
}
func Fn24402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,r,s,t,u,e,v,N,O,w,x,y,P,j int32
var Q,f,R,S,T,U,b,V,z,W,k,X,Y,Z,A,B int32
var C,g,D,aa,ab,ac,l,E,ad,ae,af,c,ag,ah,ai,h int32
var aj,d,ak,F,al,am,an,ao,ap,i,G,H,aq,ar,I,J int32
var K,as,at,au,n int32
var av,aw,L,ax int64
o=0
p= *_i32(a,uint32(l1)+168)
if p!=0{e=p
goto b
}
q= *_i32(a,uint32(l1)+180)
if q!=0{e=q
goto b
}
if l2==1{goto h
}
s= *_i32(a,uint32(l1)+16)
if s!=0{e=s
goto b
}
t=12
i:u= *_i32(a,uint32(t+l1))
if u!=0{e=u
goto b
}
return 2
b:v=l1+l2<<2+192
N= *_i32(a,uint32(v))
if N!=0{goto d
}
O= *_i32(a,uint32(l1)+36)
av= *_i64(a,uint32(O)+8)
if av==2{goto j
}
k:ah=int32(*_u8(a,uint32(l1)+458))
ai=m.G0
h=ai-16
m.G0=h
*_i32(a,uint32(h)+12)=0
aj= *(*int32)(unsafe.Add(a,_consts[155]))
d=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,1,12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if d==0{goto l
}
*_u8(a,uint32(d)+8)=uint8(ah)
*_i32(a,uint32(d)+4)=l3
*_i32(a,uint32(d))=0
F=Fn24308(m,h+12,27920952,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if F!=0{goto m
}
ao= *_i32(a,uint32(h)+12)
Fn24309(m,l0,l1,l2,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=0
e:m.G0=h+16
if i!=0{n=i
goto f
}
d:G=int32(*_u8(a,uint32(l1)+459))
if 2<=uint32((G-1)&255){goto n
}
J=G
o:K=J
p:as=int32(*_u8(a,uint32(l1)+458))
at=Fn25239(m,l0,l1,l2,e,K,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
n=at
f:return n
h:r= *_i32(a,uint32(l1)+24)
if r!=0{e=r
goto b
}
t=20
goto i
j:if l2==1{goto q
}
x= *_i32(a,uint32(l1)+16)
if x!=0{j=x
goto g
}
y=12
r:P= *_i32(a,uint32(y+l1))
j=P
g:Q=m.G0
f=Q-16
m.G0=f
R= *_i32(a,uint32(l1)+36)
aw= *_i64(a,uint32(R)+8)
if aw!=2{c=o
goto c
}
S= *_i32(a,uint32(l1)+440)
if S&65538!=65536{c=o
goto c
}
T=int32(*_u8(a,uint32(l1)+458))
*_i32(a,uint32(f)+12)=0
U= *(*int32)(unsafe.Add(a,_consts[155]))
b=m.T0[U].(func(*base.Module,int32,int32)int32)(m,1,120)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b==0{goto s
}
z=b+4
Fn24797(m,z,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_u8(a,uint32(b)+112)=uint8(T)
L= *_i64(a,uint32(l0)+968)
*_i64(a,uint32(b)+104)=L
ax=base.I64_div_s(L,int64(2))
*_i64(a,uint32(b)+96)=ax
k=Fn24308(m,f+12,27921008,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if k==0{goto t
}
A= *_i32(a,uint32(b)+88)
if A!=0{goto u
}
v:Fn24796(m,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[ae].(func(*base.Module,int32))(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=k
c:m.G0=f+16
if c!=0{n=c
goto f
}
ag= *_i32(a,uint32(v))
if ag!=0{goto d
}
goto k
q:w= *_i32(a,uint32(l1)+24)
if w!=0{j=w
goto g
}
y=20
goto r
a:return 0
s:c=27
goto c
t:Y= *_i32(a,uint32(f)+12)
Fn24309(m,l0,l1,l2,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=0
goto c
u:if k!=0{goto w
}
B=0
x:C=0
g=B+36
D=A
y:aa= *_i32(a,uint32(g))
if aa!=0{goto z
}
l=D
A:E=C+1
if uint32(E)<uint32(l){C=E
g=g+28
D=l
goto y
}
goto v
w:B=b
goto x
z:Fn24299(m,g,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(g))=0
ac= *_i32(a,uint32(b)+88)
l=ac
goto A
l:i=27
goto e
m:am= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[am].(func(*base.Module,int32))(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
i=F
goto e
n:if l0==0{goto B
}
H=1
aq= *_i32(a,uint32(l0)+20)
ar=int32(*_u16(a,uint32(aq)+488))
if ar&H!=0{goto C
}
I=H
D:J=I
goto o
B:K=1
goto p
C:I=3
goto D
}
func Fn24613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var W,c,w,e,r,s,X,Y,b,h,Z,x,aa,ab,ac,ad int32
var ae,af,y,ag,ah,ai,aj,k,t,ak,al,am,z,l,A,B int32
var C,i,an,ao,ap,D,E,F,u,G,aq,ar,H,n,as,at int32
var g,o,au,I,av,aw,ax,ay,J,az,aA,aB,K,aC,aD,aE int32
var aF,L,aG,aH,N,aI,aJ,aK,aL,O,P,f,v,aM,aN,aO int32
var Q,p,R,S,T,j,aP,aQ,aR,U,q,aS,V,aT,aU,d int32
W=m.G0
c=W-96
m.G0=c
w= *_i32(a,uint32(l3)+8)
e= *_i32(a,uint32(w)+4)
if l1!=0{goto s
}
t:h=0
if e==h{d=h
goto a
}
Z=int32(*_u8(a,uint32(e)+1075))
if Z&64==0{d=h
goto a
}
x= *_i32(a,uint32(e)+2064)
if x!=0{goto u
}
v:ab= *_i32(a,uint32(l3))
ac= *_i32(a,uint32(ab)+8)
if ac<=0{d=h
goto a
}
*_i32(a,uint32(c))=l1
Fn24491(m,e,l3,8782374,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
d=h
a:m.G0=c+96
return d
w:ae= *_i32(a,uint32(b))
if ae!= -1059136595{goto x
}
E=w+104
F= *_i32(a,uint32(b)+4)
u=0
G= *_i32(a,uint32(E))
if G==u{g=u
goto k
}
aq= *_i32(a,uint32(E)+8)
ar=base.I32_rem_u_s(F,aq)
H=G+ar<<2
y:n= *_i32(a,uint32(H))
if n==0{g=u
goto k
}
as= *_i32(a,uint32(n)+8)
if F!=as{H=n
goto y
}
at= *_i32(a,uint32(n)+4)
g=at
k:if g==0{goto z
}
*_i32(a,uint32(g)+128)=l2
J=int32(*_u8(a,uint32(g)+144))
az=J|2
*_u8(a,uint32(g)+144)=uint8(az)
if l2!=0{goto A
}
aH=int32(*_u8(a,uint32(b)+1075))
if aH&64==0{goto b
}
N= *_i32(a,uint32(b)+2064)
if N!=0{goto B
}
C:aJ= *_i32(a,uint32(l3))
aK= *_i32(a,uint32(aJ)+8)
if aK<=0{goto b
}
*_i32(a,uint32(c)+48)=l1
Fn24491(m,b,l3,9316435,c+48)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
b:O= *_i32(a,uint32(b)+20)
if O==0{goto l
}
P= *_i32(a,uint32(b)+4)
if P== -1{goto l
}
Fn25155(m,O+48,P)
a=m.M
l:f=0
v=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if v==f{goto m
}
aM=int32(*_u8(a,uint32(v)+92))
if aM&2!=0{goto m
}
*_i32(a,uint32(v)+44)=f
q=0
g:if q==0{d=f
goto a
}
aS=int32(*_u8(a,uint32(b)+1075))
if aS&64==0{d=f
goto a
}
V= *_i32(a,uint32(b)+2064)
if V!=0{goto D
}
n: *_i32(a,uint32(c)+32)=l1
Fn24489(m,b,9099711,c+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
d=f
goto a
s:r=0
s=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if s==r{b=r
goto o
}
X=int32(*_u8(a,uint32(s)+92))
if X&2!=0{b=r
goto o
}
Y= *_i32(a,uint32(s)+44)
b=Y
o:if b!=0{goto w
}
goto t
u:aa= *_i32(a,uint32(x)+4)
if aa<=0{d=h
goto a
}
goto v
c:return 0
x:if e==0{goto f
}
af=int32(*_u8(a,uint32(e)+1075))
if af&64==0{goto f
}
y= *_i32(a,uint32(e)+2064)
if y!=0{goto E
}
F:ah= *_i32(a,uint32(l3))
ai= *_i32(a,uint32(ah)+8)
if ai<=0{goto f
}
*_i32(a,uint32(c)+80)=l1
Fn24491(m,e,l3,8782326,c+80)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
f:k=0
t=Fn25435(m,l0,base.I64_extend_i32_s(l1))
a=m.M
if t==k{goto p
}
ak=int32(*_u8(a,uint32(t)+92))
if ak&2!=0{goto p
}
*_i32(a,uint32(t)+44)=k
h:d= -902
goto a
E:ag= *_i32(a,uint32(y)+4)
if ag<=0{goto f
}
goto F
p:if l1&1==0{goto d
}
al=int32(*_u8(a,uint32(l0)+1623))
if al!=0{goto d
}
am= *_i32(a,uint32(l0)+1488)
if uint32(am)<=uint32(l1){goto d
}
z= *_i32(a,uint32(l0)+56)
if z==0{goto q
}
l=z
G:A= *_i32(a,uint32(l)+4)
if l1<=A{goto H
}
B= *_i32(a,uint32(l)+88)
if B!=0{l=B
goto G
}
q:C= *_i32(a,uint32(l0)+44)
if C==0{goto d
}
i=C
I:an=int32(*_u8(a,uint32(i)+8))
if an!=1{goto i
}
ao= *_i32(a,uint32(i)+36)
if ao!=0{goto i
}
ap= *_i32(a,uint32(i)+4)
if ap!=l1{goto i
}
*_i32(a,uint32(i)+68)=k
goto h
d:goto h
H:if l1<A{goto q
}
*_i32(a,uint32(l)+68)=k
goto h
i:D= *_i32(a,uint32(i)+88)
if D!=0{i=D
goto I
}
goto d
z:o= -902
au=int32(*_u8(a,uint32(b)+1075))
if au&64==0{d=o
goto a
}
I= *_i32(a,uint32(b)+2064)
if I!=0{goto J
}
K:aw= *_i32(a,uint32(l3))
ax= *_i32(a,uint32(aw)+8)
if ax<=0{d=o
goto a
}
*_i32(a,uint32(c)+16)=l1
Fn24491(m,b,l3,8782280,c+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
d=o
goto a
J:av= *_i32(a,uint32(I)+4)
if av<=0{d=o
goto a
}
goto K
A:aA=J|6
*_u8(a,uint32(g)+144)=uint8(aA)
aB=int32(*_u8(a,uint32(b)+1075))
if aB&64==0{goto b
}
K= *_i32(a,uint32(b)+2064)
if K!=0{goto L
}
M:aD= *_i32(a,uint32(l3))
aE= *_i32(a,uint32(aD)+8)
if aE<=0{goto b
}
if uint32(l2)<=13{goto N
}
L=8707918
O: *_i32(a,uint32(c)+72)=l2
*_i32(a,uint32(c)+68)=L
*_i32(a,uint32(c)+64)=l1
Fn24491(m,b,l3,9514858,c- -64)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
goto b
L:aC= *_i32(a,uint32(K)+4)
if aC<=0{goto b
}
goto M
N:aF= *_i32(a,uint32(l2<<2)+uint32(_consts[157]))
L=aF
goto O
B:aI= *_i32(a,uint32(N)+4)
if aI<=0{goto b
}
goto C
m:if l1&1==0{goto e
}
aN=int32(*_u8(a,uint32(l0)+1623))
if aN!=0{goto e
}
aO= *_i32(a,uint32(l0)+1488)
if uint32(aO)<=uint32(l1){goto e
}
Q= *_i32(a,uint32(l0)+56)
if Q==0{goto r
}
p=Q
P:R= *_i32(a,uint32(p)+4)
if l1<=R{goto Q
}
S= *_i32(a,uint32(p)+88)
if S!=0{p=S
goto P
}
r:T= *_i32(a,uint32(l0)+44)
if T==0{goto e
}
j=T
R:aP=int32(*_u8(a,uint32(j)+8))
if aP!=1{goto j
}
aQ= *_i32(a,uint32(j)+36)
if aQ!=0{goto j
}
aR= *_i32(a,uint32(j)+4)
if aR!=l1{goto j
}
*_i32(a,uint32(j)+68)=f
q=0
goto g
e:q= -501
goto g
Q:if l1<R{goto r
}
*_i32(a,uint32(p)+68)=f
q=0
goto g
j:U= *_i32(a,uint32(j)+88)
if U!=0{j=U
goto R
}
goto e
D:aT= *_i32(a,uint32(V)+4)
if aT<=0{d=f
goto a
}
goto n
goto n
}
func Fn24777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,c,b,Q,i,q,r,s,R,t,u,v,w,S,T,x int32
var U,V,W,y,z,A,B,X,j,C,D,E,k,Y,Z,F int32
var aa,ab,ac,G,H,ad,l,n,I,e,o,ae,J,K,L,N int32
var af,ag,ah,ai,aj,O,p,f,ak,al,am,an,ao,P,g,ap int32
var aq,ar,d int32
var as int64
h=0
c=m.G0
b=c+ -64
m.G0=b
Q= *_i32(a,uint32(l0)+148)
if Q==h{d=h
goto a
}
if l4==l5{d=h
goto a
}
i=1
q=l5&i
r=l4&i
if r!=0{goto i
}
if q==0{goto g
}
s=i
j:R= *_i32(a,uint32(l2)+60)
*_i32(a,uint32(l2)+60)=R+s
g:t=2
u=l5&t
v=l4&t
if v!=0{goto k
}
if u==0{goto h
}
w=1
l:S= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(l2)+64)=w+S
h:if l1==0{goto b
}
T=int32(*_u8(a,uint32(l1)+1075))
if T&64==0{goto b
}
x= *_i32(a,uint32(l1)+2064)
if x!=0{goto m
}
W= *(*int32)(unsafe.Add(a,_consts[158]))
if W<=0{goto b
}
n:as= *_i64(a,uint32(l2)+60)
*_i64(a,uint32(c+-28))=as
if l5&2!=0{goto o
}
y=9844351
p: *_i32(a,uint32(c+-32))=y
if r!=0{goto q
}
z=9844351
r: *_i32(a,uint32(b)+20)=z
if v!=0{goto s
}
A=9844351
t: *_i32(a,uint32(b)+24)=A
*_i32(a,uint32(b)+16)=l3
if l5&1!=0{goto u
}
B=9844351
v: *_i32(a,uint32(b)+28)=B
Fn24494(m,l1,9513134,c+-48)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
b:j=0
C= *_i32(a,uint32(l2)+60)
D= *_i32(a,uint32(l2)+64)
if D!=0{goto w
}
E=j
x:k=base.B2i32(C!=j)|E
Y= *_i32(a,uint32(l2)+56)
if k==Y{d=j
goto a
}
if l1==0{goto c
}
Z=int32(*_u8(a,uint32(l1)+1075))
if Z&64==0{goto c
}
F= *_i32(a,uint32(l1)+2064)
if F!=0{goto y
}
ac= *(*int32)(unsafe.Add(a,_consts[158]))
if ac<=0{goto c
}
z: *_i32(a,uint32(b))=l3
if D!=0{goto A
}
G=9844351
B: *_i32(a,uint32(b)+8)=G
if C!=0{goto C
}
H=9844351
D: *_i32(a,uint32(b)+4)=H
Fn24494(m,l1,9519566,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto d
}
c:l=c+ -8
n=0
I=16408
*_u16(a,uint32(l)+4)=uint16(n)
if l0==n{goto e
}
if l0==0{goto e
}
e=int32(*_u16(a,uint32(l0)+84))
if e==0{goto E
}
o=e<<1
F:ae=int32(*_u16(a,uint32(o+(l0+84))))
if I==ae{goto e
}
J=o-2
if J!=0{o=J
goto F
}
if 14<uint32(e){goto e
}
K=e
G:L=1
*_u16(a,uint32(l0+K<<(uint(L)%32))+86)=uint16(I)
*_i32(a,uint32(l))=l0
N=e+L
*_u16(a,uint32(l0)+84)=uint16(N)
*_u16(a,uint32(l)+4)=uint16(N)
e:af= *_i32(a,uint32(l0)+152)
ag= *_i32(a,uint32(l2)+52)
ah= *_i32(a,uint32(l0)+148)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l3,k,af,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
O=c+ -8
p=int32(*_u16(a,uint32(O)+4))
if p==0{goto f
}
f= *_i32(a,uint32(O))
if f==0{goto f
}
ak= *_i32(a,uint32(f))
if ak!=764702{goto f
}
al=int32(*_u16(a,uint32(f)+84))
if uint32(al)<uint32(p){goto f
}
am=p-1
*_u16(a,uint32(f)+84)=uint16(am)
f:if ai== -1{goto H
}
*_i32(a,uint32(b)+56)=l3
if l3== -1{goto I
}
P=0
g=Fn24535(m,l0+256,c+-8,4)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
if g==0{d=P
goto a
}
*_i32(a,uint32(g)+56)=k
aq=int32(*_u8(a,uint32(g)+68))
ar=aq|1
*_u8(a,uint32(g)+68)=uint8(ar)
d=P
a:m.G0=b- -64
return d
i:if q==0{s= -1
goto j
}
goto g
k:if u!=0{goto h
}
w= -1
goto l
m:U= *_i32(a,uint32(x)+4)
if U<=0{goto b
}
V= *(*int32)(unsafe.Add(a,_consts[158]))
if 0<V{goto n
}
goto b
o:y=9181724
goto p
q:z=9249839
goto r
s:A=9181724
goto t
u:B=9249839
goto v
d:return 0
w:E=2
goto x
y:aa= *_i32(a,uint32(F)+4)
if aa<=0{goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[158]))
if 0<ab{goto z
}
goto c
A:G=9181724
goto B
C:H=9249839
goto D
E:K=n
goto G
H:an=int32(*_u16(a,uint32(l0)+488))
ao=an|16
*_u16(a,uint32(l0)+488)=uint16(ao)
d=11
goto a
I:d=0
goto a
}
func Fn25012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,b,v,w,x,k,J,c,l,g,n,y,K,L int32
var N,h,z,o,A,f,p,O,P,Q,R,S,i,T,B,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,C,q,ae,af,ag,ah,ai int32
var e,aj,D,ak,al,am,an,ao,ap,aq,d,ar,r,as,at,E int32
var s,au,av,aw,F,t,u,ax,ay,az,aA,j int32
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
b=I-48
m.G0=b
v= *_i32(a,uint32(l1)+16)
if v!=0{goto f
}
g:u= *_i32(a,uint32(l1)+4)
if u==0{goto h
}
ax= *_i32(a,uint32(u))
ay= *_i32(a,uint32(ax)+20)
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,l0,u)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j=az
d:m.G0=b+48
return j
e:base.Wasm_trap_unreachable()
for{}
f:w=l1+16
x=v
k=0
i:J=int32(*_u8(a,uint32(l0)+204))
if J&1==0{goto j
}
t=k
k:if t!=0{j=t
goto d
}
goto g
j: *_i32(a,uint32(b)+40)=0
l=w
n=x
c=l
g=n
l:y= *_i32(a,uint32(g))
if y!=0{l=g
n=y
c=l
g=n
goto l
}
K=Fn24285(m,g+4,b+40,b+44)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
h= *_i32(a,uint32(N)+36)
if K!=0{goto m
}
if h&128==0{d=k
goto b
}
q= *_i32(a,uint32(l1)+4)
if q!=0{goto n
}
e=23
o:aj=int32(*_u8(a,uint32(l0)+1075))
if aj&64==0{d=e
goto b
}
D= *_i32(a,uint32(l0)+2064)
if D!=0{goto p
}
am= *(*int32)(unsafe.Add(a,_consts[159]))
if am<=0{d=e
goto b
}
q:an= *_i32(a,uint32(l1)+20)
ao= *_i32(a,uint32(c))
ap= *_i32(a,uint32(ao)+36)
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+20)=ap
*_i32(a,uint32(b)+16)=an
Fn24496(m,l0,9102740,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d=e
b:ar= *_i32(a,uint32(c))
r= *_i32(a,uint32(ar+4))
if r==0{goto r
}
as= *_i32(a,uint32(r)+8)
at= *_i32(a,uint32(r)+12)
E=base.B2i32(uint32(at)<=uint32(as))
s:if E!=0{goto t
}
u:F= *_i32(a,uint32(w))
if F!=0{x=F
k=d
goto i
}
t=d
goto k
a:return 0
m:z=4096
o= *_i32(a,uint32(b)+44)
if uint32(z)<=uint32(o){goto v
}
A=o
w:if h&1!=0{goto x
}
f=o
y:p= *_i32(a,uint32(l1)+4)
if p!=0{goto z
}
i=23
A:T=int32(*_u8(a,uint32(l0)+1075))
if T&64==0{goto c
}
B= *_i32(a,uint32(l0)+2064)
if B!=0{goto B
}
W= *(*int32)(unsafe.Add(a,_consts[159]))
if W<=0{goto c
}
C:X= *_i32(a,uint32(l1)+20)
Y= *_i32(a,uint32(c))
Z= *_i32(a,uint32(Y)+36)
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=Z
*_i32(a,uint32(b)+4)=X
*_i32(a,uint32(b))=f
Fn24496(m,l0,9102695,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:ab= *_i32(a,uint32(c))
Fn24286(m,ab+4,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=ad-f
C=0
if i==C{d=C
goto b
}
j=i
goto d
v:A=z
goto w
x:f=A
goto y
z:O= *_i32(a,uint32(b)+40)
P= *_i32(a,uint32(p))
Q= *_i32(a,uint32(P)+16)
R=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,p,h,O,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=R
goto A
B:U= *_i32(a,uint32(B)+4)
if U<=0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[159]))
if 0<V{goto C
}
goto c
n:ae= *_i32(a,uint32(b)+40)
af= *_i32(a,uint32(q))
ag= *_i32(a,uint32(af)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,h,ae,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=ah
goto o
p:ak= *_i32(a,uint32(D)+4)
if ak<=0{d=e
goto b
}
al= *(*int32)(unsafe.Add(a,_consts[159]))
if 0<al{goto q
}
d=e
goto b
r:E=1
goto s
t:s= *_i32(a,uint32(c))
if s!=0{goto D
}
E: *_i32(a,uint32(c))=0
goto u
D:Fn24276(m,s+4)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[av].(func(*base.Module,int32))(m,s)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto E
h:j=23
goto d
}
func Fn25856(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,H,i,o,p,j,q,I,J,c,r,K,L,s,N,O int32
var P,t,u,d,b,k,Q,R,e,S,f,T,v,w,U,x int32
var V,W,X,y,z,l,Y,A,Z,aa,ab,ac,ad,g,B,h int32
var C,ae,D,af,ag,ah,ai,aj,ak,E,al,F,G,am,an,ao int32
var ap int32
_=K
n=0
H=m.G0
i=H-1024
m.G0=i
*_i32(a,uint32(l0)+248)=n
*_i32(a,uint32(l0)+244)=l1
if l1!=0{goto d
}
o=n
e:p=l0+232
j=o
f:q=0
I= *_i32(a,uint32(l0)+236)
if I==q{goto g
}
y=q
h:if l1!=0{goto i
}
*_i32(a,uint32(l0)+244)=i
z=1024
l=j
j: *_i32(a,uint32(l0)+248)=z
Y=int32(*_u8(a,uint32(l0)+448))
A=0
if(base.B2i32(Y==A)|y)&1==A{goto k
}
l:ac=Fn15008(m,p,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=ac
m:B= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+248)=0
if l1!=0{goto n
}
h=l-B+1024
o:if g!=0{goto p
}
if h!=0{j=h
goto f
}
b:m.G0=i+1024
return
d:o=l2
goto e
q:Fn25806(m,l0,9146548)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:Fn25812(m,l0,G)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn25812(m,l0,8402340)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:J= *_i32(a,uint32(l0)+412)
c=J
t:if c!=0{goto u
}
r=0
K=Fn25846(m,l0,r,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=Fn25844(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+412)=s
O= *_i32(a,uint32(l0)+388)
if O==1229209940{c=s
goto t
}
Fn25806(m,l0,9146548)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:t= *_i32(a,uint32(l0)+828)
u= *_i32(a,uint32(l0)+792)
if uint32(t)<uint32(u){goto v
}
d=u
w:if uint32(d)<uint32(c){goto x
}
b=c
y:k= *_i32(a,uint32(l0)+820)
if k!=0{goto z
}
A:e=Fn25827(m,l0,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if e==0{goto s
}
if b!=0{goto B
}
C: *_i32(a,uint32(l0)+824)=b
*_i32(a,uint32(l0)+820)=e
f=e
D:Fn25836(m,l0,f,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto c
}
v= *_i32(a,uint32(l0)+220)
w=768
U=int32(*_u8(a,uint32(l0)+391))
if U&32!=0{goto E
}
x=base.B2i32(v&2048==0)
F:if x==0{goto c
}
V= *_i32(a,uint32(l0)+416)
W=Fn14991(m,V,f,b)
a=m.M
*_i32(a,uint32(l0)+416)=W
c: *_i32(a,uint32(l0)+236)=b
*_i32(a,uint32(l0)+232)=f
X= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(l0)+412)=X-b
y=base.B2i32(d==0)
goto h
a:return
v:d=t
goto w
x:b=d
goto y
z:Q= *_i32(a,uint32(l0)+824)
if uint32(b)<=uint32(Q){f=k
goto D
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto A
B:base.MemoryFill(m,e,int32(0),b)
goto C
E:x=base.B2i32(v&w!=w)
goto F
i:z=j
l=0
goto j
k:Z= *_i32(a,uint32(p))
aa=int32(*_i8(a,uint32(Z)))
if!(aa<0){ab=0
*_u8(a,uint32(l0)+448)=uint8(ab)
goto l
}
*_i32(a,uint32(l0)+256)=9527423
g= -3
goto m
n:h=B+l
goto o
p:if g==1{goto G
}
ak= *_i32(a,uint32(l0)+256)
if ak==0{goto H
}
I:G= *_i32(a,uint32(l0)+256)
if l1!=0{goto r
}
Fn25816(m,l0,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
G:C=0
*_i32(a,uint32(l0)+244)=C
ae= *_i32(a,uint32(l0)+216)
D=8
*_i32(a,uint32(l0)+216)=ae|D
af= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=af|D
ag= *_i32(a,uint32(l0)+236)
if ag==C{goto J
}
K:Fn25816(m,l0,9147117)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
L:if h==0{goto b
}
if l1!=0{goto q
}
Fn25816(m,l0,9146570)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
J:ah= *_i32(a,uint32(l0)+412)
if ah==0{goto L
}
goto K
H:E=g+7
if uint32(E)<=9{goto M
}
F=8984415
N: *_i32(a,uint32(l0)+256)=F
goto I
M:al= *_i32(a,uint32(E<<2)+uint32(_consts[160]))
F=al
goto N
}
func Fn26010(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,b,i,E,f,F,G,H,I,g,j,k,l,J,n,K int32
var L,N,O,P,o,h,p,Q,R,S,T,U,V,q,W,r int32
var X,Y,Z,aa,s,ab,ac,ad,ae,af,t,ag,ah,ai,d int32
var c,u,v,w,x,y,z,A,e,aj,ak,B,C int64
D=m.G0
b=D-96
m.G0=b
i= *_i32(a,uint32(l0))
E= *_i32(a,uint32(i)+4)
f= *_i32(a,uint32(l0)+4)
if uint32(E-f)<=3{goto c
}
I= *_i32(a,uint32(i))
g= *_i32(a,uint32(I+f))
*_i32(a,uint32(l0)+4)=f+4
j=8
k=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(g,j)
l= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l)+4)
n= *_i32(a,uint32(l0)+4)
if uint32(J-n)<=3{goto d
}
O= *_i32(a,uint32(l))
P= *_i32(a,uint32(O+n))
*_i32(a,uint32(l1)+8)=P
o= *_i32(a,uint32(l0)+4)
h=o+4
*_i32(a,uint32(l0)+4)=h
if k!=1{goto e
}
p= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(p)+4)
if uint32(Q-h)<=7{goto f
}
U= *_i32(a,uint32(p))
c= *_i64(a,uint32(U+h))
*_i32(a,uint32(l0)+4)=o+12
u=56
v=65280
w=40
x=16711680
y=24
z=4278190080
A=8
e=c<<(uint(u)%64)|c&v<<(uint(w)%64)|(c&x<<(uint(y)%64)|c&z<<(uint(A)%64))|(int64(uint64(c)>>(uint(A)%64))&z|int64(uint64(c)>>(uint(y)%64))&x|(int64(uint64(c)>>(uint(w)%64))&v|int64(uint64(c)>>(uint(u)%64))))
g:V= *_i32(a,uint32(l1)+8)
if V==1684632949{goto h
}
B=0
*_i64(a,uint32(l1)+20)=B
*_i64(a,uint32(l1)+12)=B
i:if e==0{goto j
}
af= *_i32(a,uint32(l0)+4)
t=af-f
C=base.I64_extend_i32_u(t)
if base.B2i32(uint64(C)<=uint64(e))&base.B2i32(uint64(e-C)<4294967296)==0{goto k
}
*_i32(a,uint32(l1))=0
*_i32(a,uint32(l1)+4)=base.I32_wrap_i64(e)-t
l:d=1
a:m.G0=b+96
return d
c:F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=G
Fn25952(m,F,9334741,b)
a=m.M
H=m.ExcPending
if H==0{d=0
goto a
}
b:return 0
d:K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+20)=4
*_i32(a,uint32(b)+16)=L
Fn25952(m,K,9334741,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
d=0
goto a
e:e=base.I64_extend_i32_u(k)
goto g
f:R= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+36)=8
*_i32(a,uint32(b)+32)=S
Fn25952(m,R,9334741,b+32)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
d=0
goto a
h:q= *_i32(a,uint32(l0))
W= *_i32(a,uint32(q)+4)
r= *_i32(a,uint32(l0)+4)
if!(uint32(W-r)<=15){aa= *_i32(a,uint32(q))
s=aa+r
aj= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l1)+20)=aj
ak= *_i64(a,uint32(s))
*_i64(a,uint32(l1)+12)=ak
ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ab+16
goto i
}
X= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+52)=16
*_i32(a,uint32(b)+48)=Y
Fn25952(m,X,9334741,b+48)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
d=0
goto a
j:if l2!=0{*_i64(a,uint32(l1))=1
goto l
}
ac= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+64)=ad
Fn25952(m,ac,9435546,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
d=0
goto a
k:ag= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+80)=ah
Fn25952(m,ag,8911514,b+80)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
d=0
goto a
}
func Fn26188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var A,a,B,C,D,E,F,G,i,d,j,H,k,l,U,n int32
var o,V,I,J,c,p,q,W,K,L,X,e,N,f,r,s int32
var O,P,t,u,Q,g,v,R,w,x,S,T,h,y,z int32
if l4!=0{A=1
a=l0<<(uint(A)%32)
B=l1<<(uint(A)%32)
C=l1+3
if C<l1{D=l1
}else{D=C
}
E=0
if E<l2{F=l2
}else{F=E
}
G=l3<<1
i=a+B
d=0
j=a-6
for{if d==F{break
}
H=a+l3*d<<1
k=3
l=j
for{if k!=0{U=int32(*(*uint16)(unsafe.Add(b,uint32(H))))
*(*uint16)(unsafe.Add(b,uint32(l)))=uint16(U)
k=k-1
l=l+2
continue
}
break
break
}
n=D-l1
o=i
for{if n!=0{V=int32(*(*uint16)(unsafe.Add(b,uint32(H+B-2))))
*(*uint16)(unsafe.Add(b,uint32(o)))=uint16(V)
n=n-1
o=o+2
continue
}
break
break
}
i=i+G
d=d+1
j=j+G
continue
break
}
Q=1
g=l1<<(uint(Q)%32)+12
v=6
R=a-v
w=3
x=a-(l3*v+v)
for{if w==0{break
}
if g!=0{base.MemoryCopy(m,x,R,g)
}else{}
w=w-1
x=x+l3<<(uint(Q)%32)
continue
break
}
S=l2+3
if S<l2{T=l2
}else{T=S
}
h=1
y=T-l2
z=a+(l2*l3<<(uint(h)%32)-6)
for{if y==0{break
}
if g!=0{base.MemoryCopy(m,z,R+(l2-h)*l3<<(uint(h)%32),g)
}else{}
y=y-1
z=z+l3<<(uint(h)%32)
continue
break
}
}else{I=0
if I<l2{J=l2
}else{J=I
}
c=l0
p=J
for{if p!=0{q=3
W=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
base.MemoryFill(m,c-q,W,q)
K=l1+c
L=1
X=int32(*(*uint8)(unsafe.Add(b,uint32(K-L))))
base.MemoryFill(m,K,X,q)
c=l3+c
p=p-L
continue
}
break
break
}
e=3
N=l0-e
f=l1+6
r=e
s=l0-(l3*e+e)
for{if r==0{break
}
if f!=0{base.MemoryCopy(m,s,N,f)
}else{}
r=r-1
s=l3+s
continue
break
}
O=l2+3
if O<l2{P=l2
}else{P=O
}
t=P-l2
u=l0+(l2*l3-3)
for{if t==0{break
}
if f!=0{base.MemoryCopy(m,u,N+(l2-1)*l3,f)
}else{}
t=t-1
u=l3+u
continue
break
}
}
return
}
func Fn29311(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,H,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,f,I,g int32
var aH,J,aI,p,aJ,q,K,r,e,h,s,t,L,i,N,O int32
var P,Q,aK,aL,j,u,R,S,k,v,T,w,x,y,U,z int32
var A,B,V,W,X,Y,aM,aN,l,C,Z,aa,D,E,F,ab int32
var n,d,aO,ac,ad int32
var c,aP,aQ,aR,aS,aT,G,aU,aV,aW,o,aX,aY,ae,af,aZ float32
_=aH
ag=m.G0
b=ag-96
m.G0=b
H=base.B2i32(l1<128)
ah=int32(*_u8(a,uint32(l0)+uint32(_consts[161])))
switch ah{case 0:goto c
default:case 2:n=0
goto a
}
b:n=H
a:d= *_i32(a,uint32(l0)+uint32(_consts[164]))
if d!=0{goto d
}
e:m.G0=b+96
return
c:ai=int32(*_u8(a,uint32(l0)+uint32(_consts[162])))
if ai&253==0{goto b
}
aj= *_i32(a,uint32(l0))
ak=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
al=int32(*_u8(a,uint32(aj+ak)+256))
if al&-2==4{goto b
}
am= *_i32(a,uint32(l0)+uint32(_consts[165]))
if am==0{n=H
goto a
}
an= *_i32(a,uint32(l0)+uint32(_consts[166]))
ao= *_i32(a,uint32(l0)+uint32(_consts[167]))
ap= *_i32(a,uint32(l0)+uint32(_consts[168]))
aq= *_i32(a,uint32(l0)+uint32(_consts[169]))
*_f32(a,uint32(b)+16)=base.F32_convert_i32_s(l1)
*_f32(a,uint32(b)+24)=base.F32_convert_i32_s(aq-ap)
ar= *_i32(a,uint32(l0)+uint32(_consts[170]))
*_f32(a,uint32(b)+20)=base.F32_convert_i32_s(ar)
as= *_i32(a,uint32(l0)+uint32(_consts[171]))
c=base.F32_convert_i32_s(an*ao)
*_f32(a,uint32(b)+28)=base.F32_div(base.F32_convert_i32_s(as),c)
at= *_i32(a,uint32(l0)+uint32(_consts[172]))
*_f32(a,uint32(b)+32)=base.F32_div(base.F32_convert_i32_s(at),c)
au= *_i32(a,uint32(l0)+uint32(_consts[173]))
*_f32(a,uint32(b)+36)=base.F32_div(base.F32_convert_i32_s(au),c)
av= *_i32(a,uint32(l0)+uint32(_consts[174]))
*_f32(a,uint32(b)+40)=base.F32_div(base.F32_convert_i32_s(av),c)
aw= *_i32(a,uint32(l0)+uint32(_consts[175]))
*_f32(a,uint32(b)+44)=base.F32_div(base.F32_convert_i32_s(aw),c)
ax= *_i32(a,uint32(l0)+uint32(_consts[176]))
*_f32(a,uint32(b)+48)=base.F32_div(base.F32_convert_i32_s(ax),c)
ay= *_i32(a,uint32(l0)+uint32(_consts[177]))
*_f32(a,uint32(b)+52)=base.F32_div(base.F32_convert_i32_s(ay),c)
az= *_i32(a,uint32(l0)+uint32(_consts[178]))
*_f32(a,uint32(b)+56)=base.F32_div(base.F32_convert_i32_s(az),c)
aA= *_i32(a,uint32(l0)+uint32(_consts[179]))
*_f32(a,uint32(b)+60)=base.F32_div(base.F32_convert_i32_s(aA),c)
aB= *_i32(a,uint32(l0)+uint32(_consts[180]))
*_f32(a,uint32(b)+64)=base.F32_div(base.F32_convert_i32_s(aB),c)
aC= *_i32(a,uint32(l0)+uint32(_consts[181]))
*_f32(a,uint32(b)+68)=base.F32_div(base.F32_convert_i32_s(aC),c)
aD= *_i32(a,uint32(l0)+uint32(_consts[182]))
*_f32(a,uint32(b)+72)=base.F32_div(base.F32_convert_i32_s(aD),c)
aE= *_i32(a,uint32(l0)+uint32(_consts[183]))
*_f32(a,uint32(b)+76)=base.F32_div(base.F32_convert_i32_s(aE),c)
aF= *_i32(a,uint32(l0)+uint32(_consts[184]))
*_f32(a,uint32(b)+80)=base.F32_div(base.F32_convert_i32_s(aF),c)
aG= *_i32(a,uint32(l0)+uint32(_consts[185]))
*_f32(a,uint32(b)+84)=base.F32_div(base.F32_convert_i32_s(aG),c)
f=0
f:if base.B2i32(f==72)==0{goto g
}
g=0
*_i32(a,uint32(b)+12)=g
aH=25390164
J=b+12
aI=m.G0
p=aI-1024
m.G0=p
aJ= *(*int32)(unsafe.Add(a,_consts[186]))
q= *(*int32)(unsafe.Add(a,_consts[187]))
if g<q{goto h
}
K=g
i:r=b+16
e=aJ
h=g
s=g
j:if h==K{goto k
}
z=0
A=h<<2
B= *_i32(a,uint32(A)+uint32(_consts[188]))
if z<B{goto l
}
V=z
m:W=0
if W<e{goto n
}
X=W
o:Y=p+s<<9
aM= *_i32(a,uint32(A)+uint32(_consts[189]))
aN= *_i32(a,uint32(A)+uint32(_consts[190]))
l=z
C=aN
p:if l==V{goto q
}
aa=l<<2
aW= *_f32(a,uint32(aM+aa))
D=X
E=r
o=aW
F=C
r:if D!=0{goto s
}
ae=float32(0)
if base.F32_gt(o,ae)!=0{goto t
}
af=ae
u: *_f32(a,uint32(Y+aa))=af
l=l+1
C=C+e<<2
goto p
g:I=b+16+f
aP= *_f32(a,uint32(I))
aQ= *_f32(a,uint32(f)+uint32(_consts[191]))
aR= *_f32(a,uint32(f)+uint32(_consts[192]))
*_f32(a,uint32(I))=base.F32_div(base.F32_sub(aP,aQ),aR)
f=f+4
goto f
v:aZ= *_f32(a,uint32(b)+12)
n=base.F32_ge(aZ,float32(0))
goto a
h:K=q
goto i
k:t=0
if t<e{goto w
}
L=t
x:i= *(*int32)(unsafe.Add(a,_consts[193]))
N=0
if N<i{goto y
}
O=N
z:P=2
Q=q<<(uint(P)%32)
aK= *_i32(a,uint32(Q)+uint32(_consts[189]))
aL= *_i32(a,uint32(Q)+uint32(_consts[190]))
j=t
u=aL
A:if j==O{goto B
}
T=j<<2
aT= *_f32(a,uint32(aK+T))
w=L
x=r
G=aT
y=u
C:if w!=0{goto D
}
*_f32(a,uint32(J+T))=G
j=j+1
u=u+e<<(uint(P)%32)
goto A
w:L=e
goto x
y:O=i
goto z
B:R=0
if R<i{goto E
}
S=R
F:k=J
v=S
G:if v!=0{goto H
}
m.G0=p+1024
goto v
E:S=i
goto F
H:aS= *_f32(a,uint32(k))
*_f32(a,uint32(k))=base.F32_mul(base.F32_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(aS,float32(512))),float64(0.5)))),float32(0.001953125))
k=k+4
v=v-1
goto G
D:aU= *_f32(a,uint32(y))
aV= *_f32(a,uint32(x))
U=4
w=w-1
x=x+U
G=base.F32_add(base.F32_mul(aU,aV),G)
y=y+U
goto C
l:V=B
goto m
n:X=e
goto o
q:Z=1
r=Y
e=B
h=h+Z
s=s^Z
goto j
s:aX= *_f32(a,uint32(F))
aY= *_f32(a,uint32(E))
ab=4
D=D-1
E=E+ab
o=base.F32_add(base.F32_mul(aX,aY),o)
F=F+ab
goto r
t:af=o
goto u
d: *_i32(a,uint32(d)+uint32(_consts[194]))=d+458752
*_i32(a,uint32(d)+uint32(_consts[195]))=d+327684
*_i32(a,uint32(d)+uint32(_consts[196]))=d+196616
*_i32(a,uint32(d)+uint32(_consts[197]))=d+65548
aO=int32(*_u8(a,uint32(l0)+uint32(_consts[198])))
ac=n&base.B2i32(aO==0)
*_u8(a,uint32(l0)+uint32(_consts[199]))=uint8(ac)
if ac!=0{goto I
}
ad=d+524288
J: *_i32(a,uint32(d)+uint32(_consts[200]))=ad
goto e
I:ad=d+524296
goto J
}
func Fn29987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,d,e,f,b,g,n,o,p,az,h,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,aA,i int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,c,ag,aB,ah,j,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
k=l4<<2& -8
if k!=0{l=l3+k
d=l0
e=l1
f=l2
b=l3
for{g=255
*_u8(a,uint32(b))=uint8(g)
*_u8(a,uint32(b+4))=uint8(g)
n=int32(*_u8(a,uint32(e)))
o=8
p=int32(uint32(n*33050)>>(uint(o)%32))
az=int32(*_u8(a,uint32(d)))
h=int32(uint32(az*19077)>>(uint(o)%32))
q=p+h
r=17685
s=q-r
if uint32(r)<=uint32(q){t=g
}else{t=0
}
if uint32(s)<16384{u=int32(uint32(s)>>6)
}else{u=t
}
*_u8(a,uint32(b+3))=uint8(u)
v=int32(*_u8(a,uint32(f)))
w=int32(uint32(v*26149)>>8)
x=w+h
y=14234
z=x-y
if uint32(y)<=uint32(x){A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b+1))=uint8(B)
C=8
D=int32(uint32(v*13320)>>(uint(C)%32))+int32(uint32(n*6419)>>(uint(C)%32))
E=h-D
F=E+8708
if-8708<=E{G=255
}else{G=0
}
if uint32(F)<16384{H=int32(uint32(F)>>6)
}else{H=G
}
*_u8(a,uint32(b+2))=uint8(H)
aA=int32(*_u8(a,uint32(d+1)))
i=int32(uint32(aA*19077)>>8)
I=i+p
J=17685
K=I-J
if uint32(J)<=uint32(I){L=255
}else{L=0
}
if uint32(K)<16384{N=int32(uint32(K)>>6)
}else{N=L
}
*_u8(a,uint32(b+7))=uint8(N)
O=6
P=i-D
Q=P+8708
if-8708<=P{R=255
}else{R=0
}
if uint32(Q)<16384{S=int32(uint32(Q)>>(uint(O)%32))
}else{S=R
}
*_u8(a,uint32(b+O))=uint8(S)
T=i+w
U=14234
V=T-U
if uint32(U)<=uint32(T){W=255
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(b+5))=uint8(X)
Y=1
Z=f+Y
aa=e+Y
ab=d+2
ac=b+8
if ac!=l{d=ab
e=aa
f=Z
b=ac
continue
}
break
break
}
ad=ab
ae=aa
af=Z
c=l
}else{ad=l0
ae=l1
af=l2
c=l3
}
if l4&1!=0{ag=255
*_u8(a,uint32(c))=uint8(ag)
aB=int32(*_u8(a,uint32(ad)))
ah=8
j=int32(uint32(aB*19077)>>(uint(ah)%32))
ai=int32(*_u8(a,uint32(ae)))
aj=j+int32(uint32(ai*33050)>>(uint(ah)%32))
ak=17685
al=aj-ak
if uint32(ak)<=uint32(aj){am=ag
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
*_u8(a,uint32(c)+3)=uint8(an)
ao=int32(*_u8(a,uint32(af)))
ap=int32(uint32(ao*26149)>>8)+j
aq=14234
ar=ap-aq
if uint32(aq)<=uint32(ap){as=255
}else{as=0
}
if uint32(ar)<16384{at=int32(uint32(ar)>>6)
}else{at=as
}
*_u8(a,uint32(c)+1)=uint8(at)
au=8
av=j-(int32(uint32(ai*6419)>>(uint(au)%32))+int32(uint32(ao*13320)>>(uint(au)%32)))
aw=av+8708
if-8708<=av{ax=255
}else{ax=0
}
if uint32(aw)<16384{ay=int32(uint32(aw)>>6)
}else{ay=ax
}
*_u8(a,uint32(c)+2)=uint8(ay)
}else{}
return
}
func Fn29988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,d,e,f,b,g,n,o,p,az,h,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,aA int32
var i,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,c,ag,aB,ah,j,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
k=l4<<2& -8
if k!=0{l=l3+k
d=l0
e=l1
f=l2
b=l3
for{g=255
*_u8(a,uint32(b+3))=uint8(g)
*_u8(a,uint32(b+7))=uint8(g)
n=int32(*_u8(a,uint32(f)))
o=8
p=int32(uint32(n*26149)>>(uint(o)%32))
az=int32(*_u8(a,uint32(d)))
h=int32(uint32(az*19077)>>(uint(o)%32))
q=p+h
r=14234
s=q-r
if uint32(r)<=uint32(q){t=g
}else{t=0
}
if uint32(s)<16384{u=int32(uint32(s)>>6)
}else{u=t
}
*_u8(a,uint32(b+2))=uint8(u)
v=int32(*_u8(a,uint32(e)))
w=int32(uint32(v*33050)>>8)
x=w+h
y=17685
z=x-y
if uint32(y)<=uint32(x){A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b))=uint8(B)
C=8
D=int32(uint32(n*13320)>>(uint(C)%32))+int32(uint32(v*6419)>>(uint(C)%32))
E=h-D
F=E+8708
if-8708<=E{G=255
}else{G=0
}
if uint32(F)<16384{H=int32(uint32(F)>>6)
}else{H=G
}
*_u8(a,uint32(b+1))=uint8(H)
I=6
aA=int32(*_u8(a,uint32(d+1)))
i=int32(uint32(aA*19077)>>8)
J=i+p
K=14234
L=J-K
if uint32(K)<=uint32(J){N=255
}else{N=0
}
if uint32(L)<16384{O=int32(uint32(L)>>(uint(I)%32))
}else{O=N
}
*_u8(a,uint32(b+I))=uint8(O)
P=i-D
Q=P+8708
if-8708<=P{R=255
}else{R=0
}
if uint32(Q)<16384{S=int32(uint32(Q)>>6)
}else{S=R
}
*_u8(a,uint32(b+5))=uint8(S)
T=i+w
U=17685
V=T-U
if uint32(U)<=uint32(T){W=255
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(b+4))=uint8(X)
Y=1
Z=f+Y
aa=e+Y
ab=d+2
ac=b+8
if ac!=l{d=ab
e=aa
f=Z
b=ac
continue
}
break
break
}
ad=ab
ae=aa
af=Z
c=l
}else{ad=l0
ae=l1
af=l2
c=l3
}
if l4&1!=0{ag=255
*_u8(a,uint32(c)+3)=uint8(ag)
aB=int32(*_u8(a,uint32(ad)))
ah=8
j=int32(uint32(aB*19077)>>(uint(ah)%32))
ai=int32(*_u8(a,uint32(af)))
aj=j+int32(uint32(ai*26149)>>(uint(ah)%32))
ak=14234
al=aj-ak
if uint32(ak)<=uint32(aj){am=ag
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
*_u8(a,uint32(c)+2)=uint8(an)
ao=int32(*_u8(a,uint32(ae)))
ap=int32(uint32(ao*33050)>>8)+j
aq=17685
ar=ap-aq
if uint32(aq)<=uint32(ap){as=255
}else{as=0
}
if uint32(ar)<16384{at=int32(uint32(ar)>>6)
}else{at=as
}
*_u8(a,uint32(c))=uint8(at)
au=8
av=j-(int32(uint32(ao*6419)>>(uint(au)%32))+int32(uint32(ai*13320)>>(uint(au)%32)))
aw=av+8708
if-8708<=av{ax=255
}else{ax=0
}
if uint32(aw)<16384{ay=int32(uint32(aw)>>6)
}else{ay=ax
}
*_u8(a,uint32(c)+1)=uint8(ay)
}else{}
return
}
func Fn29989(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,d,e,f,b,g,n,o,p,az,h,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,aA int32
var i,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,c,ag,aB,ah,j,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
k=l4<<2& -8
if k!=0{l=l3+k
d=l0
e=l1
f=l2
b=l3
for{g=255
*_u8(a,uint32(b+3))=uint8(g)
*_u8(a,uint32(b+7))=uint8(g)
n=int32(*_u8(a,uint32(e)))
o=8
p=int32(uint32(n*33050)>>(uint(o)%32))
az=int32(*_u8(a,uint32(d)))
h=int32(uint32(az*19077)>>(uint(o)%32))
q=p+h
r=17685
s=q-r
if uint32(r)<=uint32(q){t=g
}else{t=0
}
if uint32(s)<16384{u=int32(uint32(s)>>6)
}else{u=t
}
*_u8(a,uint32(b+2))=uint8(u)
v=int32(*_u8(a,uint32(f)))
w=int32(uint32(v*26149)>>8)
x=w+h
y=14234
z=x-y
if uint32(y)<=uint32(x){A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b))=uint8(B)
C=8
D=int32(uint32(v*13320)>>(uint(C)%32))+int32(uint32(n*6419)>>(uint(C)%32))
E=h-D
F=E+8708
if-8708<=E{G=255
}else{G=0
}
if uint32(F)<16384{H=int32(uint32(F)>>6)
}else{H=G
}
*_u8(a,uint32(b+1))=uint8(H)
I=6
aA=int32(*_u8(a,uint32(d+1)))
i=int32(uint32(aA*19077)>>8)
J=i+p
K=17685
L=J-K
if uint32(K)<=uint32(J){N=255
}else{N=0
}
if uint32(L)<16384{O=int32(uint32(L)>>(uint(I)%32))
}else{O=N
}
*_u8(a,uint32(b+I))=uint8(O)
P=i-D
Q=P+8708
if-8708<=P{R=255
}else{R=0
}
if uint32(Q)<16384{S=int32(uint32(Q)>>6)
}else{S=R
}
*_u8(a,uint32(b+5))=uint8(S)
T=i+w
U=14234
V=T-U
if uint32(U)<=uint32(T){W=255
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(b+4))=uint8(X)
Y=1
Z=f+Y
aa=e+Y
ab=d+2
ac=b+8
if ac!=l{d=ab
e=aa
f=Z
b=ac
continue
}
break
break
}
ad=ab
ae=aa
af=Z
c=l
}else{ad=l0
ae=l1
af=l2
c=l3
}
if l4&1!=0{ag=255
*_u8(a,uint32(c)+3)=uint8(ag)
aB=int32(*_u8(a,uint32(ad)))
ah=8
j=int32(uint32(aB*19077)>>(uint(ah)%32))
ai=int32(*_u8(a,uint32(ae)))
aj=j+int32(uint32(ai*33050)>>(uint(ah)%32))
ak=17685
al=aj-ak
if uint32(ak)<=uint32(aj){am=ag
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
*_u8(a,uint32(c)+2)=uint8(an)
ao=int32(*_u8(a,uint32(af)))
ap=int32(uint32(ao*26149)>>8)+j
aq=14234
ar=ap-aq
if uint32(aq)<=uint32(ap){as=255
}else{as=0
}
if uint32(ar)<16384{at=int32(uint32(ar)>>6)
}else{at=as
}
*_u8(a,uint32(c))=uint8(at)
au=8
av=j-(int32(uint32(ai*6419)>>(uint(au)%32))+int32(uint32(ao*13320)>>(uint(au)%32)))
aw=av+8708
if-8708<=av{ax=255
}else{ax=0
}
if uint32(aw)<16384{ay=int32(uint32(aw)>>6)
}else{ay=ax
}
*_u8(a,uint32(c)+1)=uint8(ay)
}else{}
return
}
func Fn30406(m*base.Module,l0 int32)int32{a:=m.M
var N,O,P,b,c,q,Q,R,S,T,r,s,U,t,V,W int32
var X,Y,Z,u,i,v,w,x,aa,j,g,y,d,k,z,l int32
var A,ab,ac,ad,ae,af,B,n,ag,h,C,D,E,F,G,o int32
var H,ah,ai,aj,ak,al,am,e,I,an,ao,p,ap,aq,ar,as int32
var at,au,J,av,aw,ax,K,ay,az,aA,L,aB,aC,aD,f int32
N=m.G0
O=m.G4
if N-O<65536{goto e
}
P=m.G0
b=P-16
m.G0=b
c= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(c)+4)
if q==0{goto f
}
r=q
g:s= *_i32(a,uint32(c))
U=int32(*_u8(a,uint32(s)))
t=r-1
if t!=0{goto h
}
V= *_i32(a,uint32(c)+12)
W=m.T0[V].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto i
}
Y= *_i32(a,uint32(c)+4)
Z= *_i32(a,uint32(c))
u=Y
i=Z
j:v=1
w=i+v
x=u-v
aa=int32(*_u8(a,uint32(i)))
j=aa|U<<8
g=j-2
if uint32(g)<=uint32(j){goto k
}
y=0
l:if 15<uint32(j){goto m
}
d=y
n:if d!=0{goto o
}
F=x
G=w
p:o=g-d
H= *_i32(a,uint32(l0)+416)
switch H-224{case 0:goto q
default:case 14:goto r
}
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+24)=H
*_i32(a,uint32(K)+20)=68
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay))
m.T0[az].(func(*base.Module,int32))(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c: *_i32(a,uint32(c)+4)=F
*_i32(a,uint32(c))=G
L=1
if o<=0{f=L
goto d
}
aB= *_i32(a,uint32(l0)+24)
aC= *_i32(a,uint32(aB)+16)
m.T0[aC].(func(*base.Module,int32,int32))(m,l0,o)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=L
d:m.G0=b+16
return f
e:base.Wasm_trap_unreachable()
for{}
f:Q= *_i32(a,uint32(c)+12)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto s
}
T= *_i32(a,uint32(c)+4)
r=T
goto g
a:return 0
s:f=0
goto d
h:u=t
i=s+1
goto j
i:f=0
goto d
k:y=g
goto l
m:d=14
goto n
o:k=x
z=d
l=b+2
A=w
t:if k==0{goto u
}
B=k
n=A
v:ag=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(l))=uint8(ag)
h=1
C=n+h
D=B-h
E=z-h
if E!=0{k=D
z=E
l=l+h
A=C
goto t
}
F=D
G=C
goto p
u:ab= *_i32(a,uint32(c)+12)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(c)+4)
B=af
n=ae
goto v
}
f=0
goto d
r:if uint32(d)<12{goto b
}
ai=int32(*_u8(a,uint32(b)+2))
if ai!=65{goto b
}
aj=int32(*_u8(a,uint32(b)+3))
if aj!=100{goto b
}
ak=int32(*_u8(a,uint32(b)+4))
if ak!=111{goto b
}
al=int32(*_u8(a,uint32(b)+5))
if al!=98{goto b
}
am=int32(*_u8(a,uint32(b)+6))
if am!=101{goto b
}
e= *_i32(a,uint32(l0))
I=int32(*_u8(a,uint32(b)+13))
*_i32(a,uint32(e)+36)=I
*_i32(a,uint32(e)+20)=76
an=int32(*_u8(a,uint32(b)+12))
ao=int32(*_u8(a,uint32(b)+11))
p=8
*_i32(a,uint32(e)+32)=an|ao<<(uint(p)%32)
ap=int32(*_u8(a,uint32(b)+10))
aq=int32(*_u8(a,uint32(b)+9))
*_i32(a,uint32(e)+28)=ap|aq<<(uint(p)%32)
ar=int32(*_u8(a,uint32(b)+8))
as=int32(*_u8(a,uint32(b)+7))
*_i32(a,uint32(e)+24)=ar|as<<(uint(p)%32)
at= *_i32(a,uint32(e)+4)
m.T0[at].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_u8(a,uint32(l0)+296)=uint8(I)
*_i32(a,uint32(l0)+292)=1
goto c
q:Fn30408(m,l0,b+2,d,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto c
b:J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+24)=g
*_i32(a,uint32(J)+20)=78
av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av)+4)
m.T0[aw].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
goto c
}
func Fn30773(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,N,O,P,p,Q,R,q,b,k,e,S,r,T,l,f int32
var U,s,V,W,X,Y,Z,g,t,h,c,u,aa,v,ab,w int32
var ac,x,ad,ae,af,ag,ah,ai,y,n,aj,z,i,A,B,j int32
var ak,C,al,D,am,an,ao,o,E,ap,F,aq,ar,G,as,d int32
var at,H,I,au,av,aw,J,ax,K,ay,az,aA,aB,aC int32
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
P= *_i32(a,uint32(l2)+12)
p= *_i32(a,uint32(l1)+120)
if p!=0{goto e
}
f:q= *_i32(a,uint32(l1)+84)
if q!=0{goto g
}
h:if l0!=0{goto i
}
j:y=0
*_i32(a,uint32(l1)+88)=y
n= *_i32(a,uint32(l1)+40)
aj= *_i32(a,uint32(l1)+36)
if y<aj{goto k
}
if n==0{goto l
}
F=n
m:aq= *_i32(a,uint32(l0)+8)
m.T0[aq].(func(*base.Module,int32,int32))(m,l0,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l: *_i64(a,uint32(l1)+36)=0
G= *_i32(a,uint32(P)+52)
if G!=0{goto n
}
o:d= *_i32(a,uint32(l1)+104)
if d==0{goto b
}
at= *_i32(a,uint32(l1)+8)
H= *_i32(a,uint32(d)+28)
I= *_i32(a,uint32(d)+24)
if I!=0{goto p
}
q:if at&1024!=0{goto b
}
av= *_i32(a,uint32(H)+8)
m.T0[av].(func(*base.Module,int32,int32))(m,H,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b: *_i32(a,uint32(l1)+104)=0
J= *_i32(a,uint32(l1)+48)
if J!=0{goto r
}
s:K= *_i32(a,uint32(l1)+128)
if K!=0{goto t
}
u:aA= *_i32(a,uint32(l0)+8)
m.T0[aA].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=m.G0
m.G0=aC+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Q= *_i32(a,uint32(l1)+116)
m.T0[p].(func(*base.Module,int32))(m,Q)
a=m.M
R=m.ExcPending
if R==0{goto f
}
a:return
g:b=q
v:k= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(k)+84)
if e==0{g=b
goto c
}
S= *_i32(a,uint32(k)+96)
r= *_i32(a,uint32(S)+8)
if e==b{goto w
}
l=e
x:f= *_i32(a,uint32(l)+8)
if f==0{g=b
goto c
}
if f!=b{l=f
goto x
}
U= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l)+8)=U
y:s= *_i32(a,uint32(b)+20)
if s!=0{goto z
}
A:Fn30757(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(r)+8)
m.T0[X].(func(*base.Module,int32,int32))(m,r,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1)+84)
g=Z
c:if g!=0{b=g
goto v
}
goto h
w:T= *_i32(a,uint32(e)+8)
*_i32(a,uint32(k)+84)=T
goto y
z:m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto A
i:t= *_i32(a,uint32(l1)+108)
if t!=0{goto B
}
C: *_i64(a,uint32(l1)+108)=0
goto j
B:h=t
D:c= *_i32(a,uint32(h)+8)
u= *_i32(a,uint32(h)+4)
aa= *_i32(a,uint32(l2)+12)
v= *_i32(a,uint32(aa)+60)
if v!=0{goto E
}
F:w= *_i32(a,uint32(c)+8)
if w!=0{goto G
}
H:x= *_i32(a,uint32(c)+40)
if x!=0{goto I
}
J: *_i32(a,uint32(c)+40)=0
af= *_i32(a,uint32(l0)+8)
m.T0[af].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0)+8)
m.T0[ah].(func(*base.Module,int32,int32))(m,l0,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if u!=0{h=u
goto D
}
goto C
E:m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto F
G:m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto H
I:ad= *_i32(a,uint32(l0)+8)
m.T0[ad].(func(*base.Module,int32,int32))(m,l0,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto J
k:z=0
i=z
A=n
B=z
K:j= *_i32(a,uint32(i+A))
ak= *_i32(a,uint32(j))
C= *_i32(a,uint32(ak)+100)
al= *_i32(a,uint32(j)+12)
D= *_i32(a,uint32(al)+8)
if D!=0{goto L
}
M:an= *_i32(a,uint32(C)+8)
m.T0[an].(func(*base.Module,int32,int32))(m,C,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
o= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(o+i))=0
E=B+1
ap= *_i32(a,uint32(l1)+36)
if E<ap{i=i+4
A=o
B=E
goto K
}
F=o
goto m
L:m.T0[D].(func(*base.Module,int32))(m,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto M
n:m.T0[G].(func(*base.Module,int32))(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto o
p:m.T0[I].(func(*base.Module,int32))(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto q
r:m.T0[J].(func(*base.Module,int32))(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto s
t:ay= *_i32(a,uint32(l0)+8)
m.T0[ay].(func(*base.Module,int32,int32))(m,l0,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+128)=0
goto u
}
func Fn31368(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,ak,h,p,z,i,aW,al,aX,am,j,aY,an,aZ,ao,k int32
var O,e,d,b,a0,c,ap,a1,f,g,a2,aq,ar,as,at,P int32
var Q,a3,R,S,q,au,T,r,l,av,A,B,aw,ax,ay,a4 int32
var C,s,U,az,V,W,X,a5,Y,Z,t,aA,aa,u,n,aB int32
var D,E,aC,aD,aE,a6,F,v,ab,aF,ac,ad,ae,a7,af,ag int32
var w,aG,ah,x,o,aH,G,H,aI,aJ,aK,a8,I,y,ai,aL int32
var J,a9,aM,aN,aO,K,ba,aP,aQ,L,bb,aR,N,bc,aS int32
var aT,aU,aV int64
_,_,_=a3,a5,a7
aj= *_i32(a,uint32(l0)+36)
ak= *_i32(a,uint32(l0)+40)
h= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(l0)+24)
z=h+p*40
if l1!=0{goto l
}
if p<=0{goto m
}
i=h
n:aW= *_i32(a,uint32(i+16))
*_i32(a,uint32(i+24))=aW
al=4
aX= *_i32(a,uint32(i+al))
*_i32(a,uint32(i+28))=aX
am=i+40
if uint32(am)<uint32(z){i=am
goto n
}
k=al
c:if 0<aj{goto o
}
p:if l1!=0{goto q
}
if p<=0{goto b
}
N=h
r:bc= *_i32(a,uint32(N+24))
*_i32(a,uint32(N+16))=bc
aS=N+40
if uint32(aS)<uint32(z){N=aS
goto r
}
b:return
s:j=h
t:aY= *_i32(a,uint32(j+20))
*_i32(a,uint32(j+24))=aY
an=8
aZ= *_i32(a,uint32(j+an))
*_i32(a,uint32(j+28))=aZ
ao=j+40
if uint32(ao)<uint32(z){j=ao
goto t
}
k=an
goto c
l:if 0<p{goto s
}
k=8
goto c
m:k=4
goto c
o:O=ak
u:e= *_i32(a,uint32(O))
d= *_i32(a,uint32(e)+36)
if uint32(d)<uint32(e){goto a
}
b=e
v:a0=int32(*_u16(a,uint32(b)))
if k&a0!=0{goto w
}
aN=b+40
if uint32(aN)<=uint32(d){b=aN
goto v
}
a:aQ=O+4
if uint32(aQ)<uint32(ak+aj<<2){O=aQ
goto u
}
goto p
x:aO=b+40
if uint32(d)<uint32(aO){goto a
}
K=aO
y:ba= *_i32(a,uint32(K+28))
*_i32(a,uint32(K+24))=ba+at
aP=K+40
if uint32(aP)<=uint32(d){K=aP
goto y
}
goto a
d:goto x
w:c=b
e:ap=base.B2i32(uint32(d)<=uint32(c))
if ap==0{goto z
}
A:f=c+40
if uint32(f)<=uint32(d){goto B
}
C:if b==c{goto D
}
if ap==0{goto E
}
F:if uint32(b)<=uint32(h){goto a
}
V=b-40
if uint32(V)<uint32(e){goto f
}
W= *_i32(a,uint32(c)+28)
X= *_i32(a,uint32(b)+28)
a5=base.B2i32(X<W)
if X<W{goto G
}
Y=b
H:Z= *_i32(a,uint32(Y)+24)
t= *_i32(a,uint32(Y)+28)
aA=Z-t
if X<W{goto I
}
aa=c
J:u= *_i32(a,uint32(aa)+24)
n= *_i32(a,uint32(aa)+28)
aB=u-n
if base.B2i32(u!=Z)&base.B2i32(n!=t)==0{goto K
}
a6=Fn30780(m,Z-u,t-n)
a=m.M
F=e
L:v= *_i32(a,uint32(F+28))
if v<=n{goto M
}
if t<=v{ab=v+aA
goto g
}
aU=base.I64_extend_i32_s(v-n)*base.I64_extend_i32_s(a6)
ab=u+base.I32_wrap_i64(int64(uint64(aU+aU>>63+32768)>>16))
g: *_i32(a,uint32(F+24))=ab
aF=F+40
if uint32(aF)<=uint32(V){F=aF
goto L
}
f:goto a
N:J=e
O:a9= *_i32(a,uint32(J+28))
*_i32(a,uint32(J+24))=a9+at
aM=J+40
if uint32(aM)<uint32(b){J=aM
goto O
}
goto d
z:a1=int32(*_u16(a,uint32(c)+40))
if k&a1!=0{c=c+40
goto e
}
goto A
P:ac=g-40
if uint32(ac)<uint32(f){goto h
}
ad= *_i32(a,uint32(c)+28)
ae= *_i32(a,uint32(g)+28)
a7=base.B2i32(ae<ad)
if ae<ad{goto Q
}
af=g
R:ag= *_i32(a,uint32(af)+24)
w= *_i32(a,uint32(af)+28)
aG=ag-w
if ae<ad{goto S
}
ah=c
T:x= *_i32(a,uint32(ah)+24)
o= *_i32(a,uint32(ah)+28)
aH=x-o
if base.B2i32(x!=ag)&base.B2i32(o!=w)==0{goto U
}
a8=Fn30780(m,ag-x,w-o)
a=m.M
I=f
V:y= *_i32(a,uint32(I+28))
if y<=o{goto W
}
if w<=y{ai=y+aG
goto i
}
aV=base.I64_extend_i32_s(y-o)*base.I64_extend_i32_s(a8)
ai=x+base.I32_wrap_i64(int64(uint64(aV+aV>>63+32768)>>16))
i: *_i32(a,uint32(I+24))=ai
aL=I+40
if uint32(aL)<=uint32(ac){I=aL
goto V
}
h:c=g
goto e
B:g=f
X:a2=int32(*_u16(a,uint32(g)))
if k&a2!=0{goto P
}
aq=g+40
if uint32(aq)<=uint32(d){g=aq
goto X
}
goto C
D:ar= *_i32(a,uint32(b+24))
as= *_i32(a,uint32(b+28))
if ar==as{goto a
}
at=ar-as
if uint32(e)<uint32(b){goto N
}
goto d
E:if uint32(d)<uint32(f){goto j
}
P= *_i32(a,uint32(c)+28)
Q= *_i32(a,uint32(b)+28)
a3=base.B2i32(Q<P)
if Q<P{goto Y
}
R=b
Z:S= *_i32(a,uint32(R)+24)
q= *_i32(a,uint32(R)+28)
au=S-q
if Q<P{goto aa
}
T=c
ab:r= *_i32(a,uint32(T)+24)
l= *_i32(a,uint32(T)+28)
av=r-l
if base.B2i32(r!=S)&base.B2i32(l!=q)==0{goto ac
}
a4=Fn30780(m,S-r,q-l)
a=m.M
C=f
ad:s= *_i32(a,uint32(C+28))
if s<=l{goto ae
}
if q<=s{U=s+au
goto k
}
aT=base.I64_extend_i32_s(s-l)*base.I64_extend_i32_s(a4)
U=r+base.I32_wrap_i64(int64(uint64(aT+aT>>63+32768)>>16))
k: *_i32(a,uint32(C+24))=U
az=C+40
if uint32(az)<=uint32(d){C=az
goto ad
}
j:goto F
Y:R=c
goto Z
aa:T=b
goto ab
ac:A=f
af:B= *_i32(a,uint32(A+28))
if B<q{goto ag
}
aw=B+au
ah:if l<B{goto ai
}
ax=B+av
aj: *_i32(a,uint32(A+24))=ax
ay=A+40
if uint32(ay)<=uint32(d){A=ay
goto af
}
goto j
ag:aw=r
goto ah
ai:ax=aw
goto aj
ae:U=s+av
goto k
G:Y=c
goto H
I:aa=b
goto J
K:D=e
ak:E= *_i32(a,uint32(D+28))
if E<t{goto al
}
aC=E+aA
am:if n<E{goto an
}
aD=E+aB
ao: *_i32(a,uint32(D+24))=aD
aE=D+40
if uint32(aE)<=uint32(V){D=aE
goto ak
}
goto f
al:aC=u
goto am
an:aD=aC
goto ao
M:ab=v+aB
goto g
Q:af=c
goto R
S:ah=g
goto T
U:G=f
ap:H= *_i32(a,uint32(G+28))
if H<w{goto aq
}
aI=H+aG
ar:if o<H{goto as
}
aJ=H+aH
at: *_i32(a,uint32(G+24))=aJ
aK=G+40
if uint32(aK)<=uint32(ac){G=aK
goto ap
}
goto h
aq:aI=x
goto ar
as:aJ=aI
goto at
W:ai=y+aH
goto i
q:if p<=0{goto b
}
L=h
au:bb= *_i32(a,uint32(L+24))
*_i32(a,uint32(L+20))=bb
aR=L+40
if uint32(aR)<uint32(z){L=aR
goto au
}
goto b
goto b
}
func Fn33943(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,Q,g,d,l,R,S,T,i,f,t,u,U,v,w,V int32
var x,W,y,z,X,Y,A,Z,aa,B,ab,n,C,ac,ad,D int32
var ae,E,af,ag,b,F,ah,G,o,ai,H,p,aj,I,J,K int32
var ak,q,al,L,am,N,e,r,s,c,an,h,ao,ap,aq,ar int32
var O,as,at,au,P,av,aw,j,ax int32
k= *_i32(a,uint32(l0)+380)
Q= *_i32(a,uint32(l0)+384)
if k==Q{goto e
}
*_i32(a,uint32(l0)+380)=k+1
g= *_i32(a,uint32(l0)+376)
d=int32(*_u8(a,uint32(g+k)))
*_i32(a,uint32(l1))=d
l=base.I32_extend8_s(d)
if 0<=l{goto f
}
i=l0+380
f= *_i32(a,uint32(l0)+384)
if l&-16== -32{goto g
}
if 29<uint32((l+62)&255){goto b
}
B= *_i32(a,uint32(i))
if B==f{goto b
}
ab=int32(*_u8(a,uint32(B+g)))
n=(ab^ -128)&255
if 63<uint32(n){goto b
}
C= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(C)+8)
ad= *_i32(a,uint32(C))
D=1
ae=int32(*_u16(a,uint32(ad+d<<(uint(D)%32))+3776))
E=2
af= *_i32(a,uint32(ac+ae<<(uint(E)%32)+n<<(uint(E)%32)))
*_i32(a,uint32(l1))=d<<6&1984|n
ag= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+380)=ag+D
return af
e: *_i32(a,uint32(l1))= -1
return 192
f:R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(R)+8)
T= *_i32(a,uint32(S+d<<2))
return T
b:b= *_i32(a,uint32(i))
if 244<d{e=b
goto a
}
if f==b{e=b
goto a
}
if 240<=d{goto h
}
if 224<=d{goto i
}
if d<194{e=b
goto a
}
am=int32(*_u8(a,uint32(g+b)))
N=(am^ -128)&255
if 63<uint32(N){e=b
goto a
}
*_i32(a,uint32(i))=b+1
c=d<<6+N-12288
j: *_i32(a,uint32(l1))=c
an= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(an))
ao= *_i32(a,uint32(h)+8)
if uint32(c)<=55295{goto k
}
if uint32(c)<=65535{goto l
}
if 1114111<uint32(c){j=128
goto c
}
at= *_i32(a,uint32(h)+32)
if at<=c{goto m
}
P= *_i32(a,uint32(h))
av=int32(*_u16(a,uint32(P+int32(uint32(c)>>10)&4194302)+uint32(_consts[201])))
aw=int32(*_u16(a,uint32(P+int32(uint32(c)>>4)&126+av<<1)))
j=c&31+aw<<2
c:ax= *_i32(a,uint32(ao+j<<2))
return ax
g:t= *_i32(a,uint32(i))
if base.B2i32(f<=t+1)&base.B2i32(0<=f)!=0{goto b
}
u=d&15
U=int32(*_u8(a,uint32(u)+uint32(_consts[202])))
v=t+g
w=int32(*_u8(a,uint32(v)))
if int32(uint32(U)>>(uint(int32(uint32(w)>>5))%32))&1==0{goto b
}
V=int32(*_u8(a,uint32(v+1)))
x=(V^ -128)&255
if 63<uint32(x){goto b
}
*_i32(a,uint32(l1))=w<<6&4032|u<<12|x
W= *_i32(a,uint32(l0)+380)
y=2
*_i32(a,uint32(l0)+380)=W+y
z= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(z)+8)
Y= *_i32(a,uint32(z))
A= *_i32(a,uint32(l1))
Z=int32(*_u16(a,uint32(Y+A>>5<<1)))
aa= *_i32(a,uint32(X+Z<<4+A&31<<(uint(y)%32)))
return aa
d: *_i32(a,uint32(i))=s
c=r
goto j
n:r=65533
s=e
goto d
a:goto n
h:F=int32(*_u8(a,uint32(g+b)))
ah=int32(*_u8(a,uint32(int32(uint32(F)>>4))+uint32(_consts[203])))
G=d&7
if int32(uint32(ah)>>(uint(G)%32))&1==0{e=b
goto a
}
o=b+1
if f==o{goto o
}
ai=int32(*_u8(a,uint32(g+o)))
H=ai^128
if 63<uint32(H){e=o
goto a
}
p=b+2
if f==p{e=f
goto a
}
aj=int32(*_u8(a,uint32(p+g)))
I=(aj^ -128)&255
if 63<uint32(I){e=p
goto a
}
r=H<<6|I|(F<<12&258048|G<<18)
s=b+3
goto d
o:e=f
goto a
i:J=d&15
K=int32(*_u8(a,uint32(g+b)))
ak=int32(*_u8(a,uint32(J)+uint32(_consts[202])))
if int32(uint32(ak)>>(uint(int32(uint32(K)>>5))%32))&1==0{e=b
goto a
}
q=b+1
if q==f{e=f
goto a
}
al=int32(*_u8(a,uint32(q+g)))
L=(al^ -128)&255
if 63<uint32(L){e=q
goto a
}
r=K<<6&4032|J<<12|L
s=b+2
goto d
k:ap= *_i32(a,uint32(h))
aq=int32(*_u16(a,uint32(ap+int32(uint32(c)>>4)&268435454)))
j=c&31+aq<<2
goto c
l:ar= *_i32(a,uint32(h))
if uint32(c)<56320{goto p
}
O=0
q:as=int32(*_u16(a,uint32(ar+O+int32(uint32(c)>>4)&268435454)))
j=c&31+as<<2
goto c
p:O=640
goto q
m:au= *_i32(a,uint32(h)+36)
j=au
goto c
}
func Fn34112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var V,W,X,b,k,Y,x,p,Z,aa,d,ab,ac,y,ad,ae int32
var af,g,ag,z,ah,q,A,B,C,r,s,D,ai,t,E,F int32
var G,H,aj,ak,h,u,al,am,c,an,l,i,ao,I,ap,aq int32
var ar,j,as,J,at,au,av,aw,e,ax,ay,K,v,az,aA,aB int32
var L,aC,aD,N,aE,O,P,aF,aG,Q,R,n,aH,aI,aJ,aK int32
var S,aL,T,aM,o,f,aN,w,aO,aP int32
var U int64
_=aO
V=m.G0
W=m.G4
if V-W<65536{goto h
}
X=m.G0
b=X-112
m.G0=b
k= *_i32(a,uint32(l2)+8)
Y= *_i32(a,uint32(l2)+12)
if k<Y{goto i
}
j:m.G0=b+112
return
h:base.Wasm_trap_unreachable()
for{}
i:x= *_i32(a,uint32(l2))
if k<=x{goto k
}
p=k-1
l:Z= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(Z)+40)
d=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,l1,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if uint32(d)<=55295{goto m
}
if uint32(d)<=65535{goto n
}
if 1114111<uint32(d){g=3596
goto b
}
if 919551<uint32(d){g=13540
goto b
}
ae=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[204])))
af=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+ae<<1)+uint32(_consts[205])))
g=d&31+af<<2
b:ag=int32(*_u16(a,uint32(g<<1)+uint32(_consts[205])))
z=ag&7
if 0<z{goto o
}
q= *_i32(a,uint32(l2))
A=1
if z==0{r=q
s=A
goto e
}
if uint32(d)<65536{goto p
}
B= -2
q:C=B+p
if q<=C{p=C
goto l
}
r=q
s=A
e:D= *_i32(a,uint32(l2)+8)
ai= *_i32(a,uint32(l2)+12)
t=D
E=r
F=base.B2i32(D<ai)
G=s
r:U=0
*_i64(a,uint32(b)+92)=U
H=0
*_i32(a,uint32(b)+108)=H
*_i64(a,uint32(b)+100)=U
*_i32(a,uint32(b)+88)=E
*_i32(a,uint32(b)+84)=l1
aj= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+96)=aj
ak=2
*_u16(a,uint32(b)+24)=uint16(ak)
*_i32(a,uint32(b)+20)=26254004
if F==H{w=t
goto f
}
h=t
u=G
s: *_i32(a,uint32(b)+100)=h
al= *_i32(a,uint32(l1))
am= *_i32(a,uint32(al)+40)
c=m.T0[am].(func(*base.Module,int32,int32)int32)(m,l1,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if uint32(c)<65536{goto t
}
l=2
u:i=l+h
*_i32(a,uint32(b)+104)=i
if uint32(c)<=55295{goto v
}
if uint32(c)<=65535{goto w
}
if 1114111<uint32(c){j=3596
goto c
}
if 919551<uint32(c){j=13540
goto c
}
aq=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[204])))
ar=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+aq<<1)+uint32(_consts[205])))
j=c&31+ar<<2
c:as=int32(*_u16(a,uint32(j<<1)+uint32(_consts[205])))
J=as&7
if J<0{o=u
f=i
goto d
}
if u!=0{goto x
}
av=Fn34908(m,c,22136,b+84,b+16,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=av
y:if l3==0{goto g
}
ax=int32(*_u8(a,uint32(b)+109))
if ax==0{goto g
}
ay= *_i32(a,uint32(b)+100)
w=ay
f: *_i32(a,uint32(l2)+8)=w
aO=Fn35521(m,b+20)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto j
k:t=k
E=x
F=1
G=1
goto r
a:return
m:ac=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[205])))
g=d&31+ac<<2
goto b
n:if uint32(d)<56320{goto z
}
y=0
A:ad=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+y)+uint32(_consts[205])))
g=d&31+ad<<2
goto b
z:y=640
goto A
o:ah= *_i32(a,uint32(l2))
r=ah
s=0
goto e
p:B= -1
goto q
B:w=f
goto f
t:l=1
goto u
d:aN= *_i32(a,uint32(l2)+12)
if f<aN{h=f
u=o
goto s
}
goto B
v:ao=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[205])))
j=c&31+ao<<2
goto c
w:if uint32(c)<56320{goto C
}
I=0
D:ap=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+I)+uint32(_consts[205])))
j=c&31+ap<<2
goto c
C:I=640
goto D
x:at=Fn34912(m,c,22136,b+84,b+16,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=at
goto y
g:K=0
v=base.B2i32(J==K)
if e<K{o=v
f=i
goto d
}
if uint32(e)<=31{goto E
}
L=b+20
aC=int32(*_u8(a,uint32(L)+4))
if aC&1!=0{goto F
}
G:N=0
aE= *_i32(a,uint32(b)+28)
O=int32(*_i16(a,uint32(b)+24))
if O<N{goto H
}
P=O>>5
I:Fn35557(m,b+20,N,P,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+28)
Q=int32(*_i16(a,uint32(b)+24))
if Q<0{goto J
}
R=Q>>5
K:n=R
L:aH= *_i32(a,uint32(b)+100)
aI= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(aI)+16)
m.T0[aJ].(func(*base.Module,int32,int32,int32,int32))(m,l1,aH,i,b+20)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if n==l{o=v
f=i
goto d
}
S=n-l
aL= *_i32(a,uint32(l2)+4)
T=S+aL
*_i32(a,uint32(l2)+4)=T
aM= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=aM+S
*_i32(a,uint32(b)+96)=T
o=v
f=h+n
goto d
E:az= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=az
Fn35513(m,b+20,0,b+12,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=aB
n=e
goto L
F:aD=2
*_u16(a,uint32(L)+4)=uint16(aD)
goto G
H:P=aE
goto I
J:R=aG
goto K
}
func Fn34649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,T,b,H,U,v,V,q,r,W,X,I,s,i,Y,Z int32
var aa,e,J,K,L,ab,w,t,ac,N,j,O,c,x,u,ad int32
var y,ae,af,ag,ah,k,z,P,ai,aj,ak,al,am,l,d,an int32
var A,ao,ap,aq,ar,n,B,Q,as,at,au,av,aw,ax,ay,az int32
var o,aA,aB,C,D,aC,f,R,aD,aE,S,aF,aG,g,aH,aI int32
var p,aJ,aK,E,h,aL,aM,aN,aO,aP,aQ,F int32
_,_,_,_=ai,ak,as,au
G=0
T=m.G0
b=T-208
m.G0=b
*_i32(a,uint32(b)+204)=G
H=Fn35658(m,8636404,9844351,b+204)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=Fn35660(m,H,8595767,H,b+204)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=0
*_i32(a,uint32(b)+200)=q
if 212<uint32(l1){s=q
goto c
}
r= *_i32(a,uint32(l1<<2)+uint32(_consts[206]))
if r==0{s=q
goto c
}
W=int32(*_i8(a,uint32(r)+uint32(_consts[207])))
if W<=0{s=q
goto c
}
X=int32(*_u8(a,uint32(r)+uint32(_consts[208])))
if X!=0{goto m
}
I=0
n:s=I
c:i=Fn35659(m,v,s,b+200,b+204)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+204)
if 0<Z{goto o
}
e=0
*_i32(a,uint32(b)+196)=e
J=40
*_i32(a,uint32(b)+148)=J
*_u16(a,uint32(b)+152)=uint16(e)
*_i32(a,uint32(b)+144)=b+153
*_i32(a,uint32(b)+140)=e
*_i32(a,uint32(b)+92)=J
*_i32(a,uint32(b)+88)=b+97
*_u16(a,uint32(b)+96)=uint16(e)
K=46
L= *_i32(a,uint32(b)+200)
ab=m.G0
w=ab-16
m.G0=w
*_u16(a,uint32(w)+14)=uint16(K)
if L<=e{j=e
goto d
}
t=L<<1
p:ac=int32(*_u16(a,uint32(t+(i-2))))
if K!=ac{goto q
}
j=i+t-2
d:m.G0=w+16
O= *_i32(a,uint32(b)+200)
if j==0{goto r
}
*_i32(a,uint32(b)+20)=j+2
c=b+24
x=(j-i)>>1
u=O+(x^ -1)
ad=8
*_u16(a,uint32(c)+4)=uint16(ad)
*_i32(a,uint32(c))=26254004
y= *_i32(a,uint32(b+20))
if y==0{goto s
}
if u< -1{goto e
}
if 1&base.B2i32(u== -1)!=0{goto e
}
if u!= -1{k=u
z=8
goto t
}
ag=Fn35766(m,y)
a=m.M
ah=int32(*_u16(a,uint32(c)+4))
k=ag
z=ah
t:if k<=1023{goto u
}
*_i32(a,uint32(c)+8)=k
P=z| -32
v: *_i32(a,uint32(c)+16)=y
*_u16(a,uint32(c)+4)=uint16(P)
*_i32(a,uint32(c)+12)=k+0
f:ai=Fn34276(m,b+88,c,b+204)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn35521(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=am
*_i32(a,uint32(b)+200)=x
l=x
w: *_i32(a,uint32(b)+16)=i
d=b+24
an=8
*_u16(a,uint32(d)+4)=uint16(an)
*_i32(a,uint32(d))=26254004
A= *_i32(a,uint32(b+16))
if A==0{goto x
}
if l< -1{goto g
}
if 1&base.B2i32(l== -1)!=0{goto g
}
if l!= -1{n=l
B=8
goto y
}
aq=Fn35766(m,A)
a=m.M
ar=int32(*_u16(a,uint32(d)+4))
n=aq
B=ar
y:if n<=1023{goto z
}
*_i32(a,uint32(d)+8)=n
Q=B| -32
A: *_i32(a,uint32(d)+16)=A
*_u16(a,uint32(d)+4)=uint16(Q)
*_i32(a,uint32(d)+12)=n+0
h:as=Fn34276(m,b+144,d,b+204)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35521(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+8)=aw
Fn35641(m,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+88)
az= *_i32(a,uint32(b)+144)
o=Fn35220(m,ay,az,b+204)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+204)
if aB<=0{goto B
}
E=0
if i==E{h=E
goto b
}
*_i32(a,uint32(b)+204)=0
h=E
b:aL=int32(*_u8(a,uint32(b)+96))
if aL!=0{goto C
}
i:aO=int32(*_u8(a,uint32(b)+152))
if aO==0{F=h
goto j
}
aP= *_i32(a,uint32(b)+144)
Fn34280(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
F=h
j:m.G0=b+208
return F
a:return 0
m:I=r+25958449
goto n
o:Fn35641(m,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
F=G
goto j
q:N=t-2
if N!=0{t=N
goto p
}
j=e
goto d
r:l=O
goto w
s:ae=2
*_u16(a,uint32(c)+4)=uint16(ae)
goto f
e:af=1
*_u16(a,uint32(c)+4)=uint16(af)
*_i64(a,uint32(c)+12)=0
goto f
u:P=z&31|k<<5
goto v
x:ao=2
*_u16(a,uint32(d)+4)=uint16(ao)
goto h
g:ap=1
*_u16(a,uint32(d)+4)=uint16(ap)
*_i64(a,uint32(d)+12)=0
goto h
z:Q=B&31|n<<5
goto A
B:C=0
if o==C{f=C
goto k
}
D= *_i32(a,uint32(o)+4)
if D==0{f=C
goto k
}
aC=Fn35210(m,D)
a=m.M
f=aC+D
k:R= *_i32(a,uint32(f))
aD= *(*int32)(unsafe.Add(a,_consts[209]))
aE= *_i32(a,uint32(f)+16)
S=aD&aE
aF= *(*int32)(unsafe.Add(a,_consts[210]))
if S==aF{goto D
}
aI= *(*int32)(unsafe.Add(a,_consts[211]))
if S!=aI{goto l
}
p=Fn34278(m,12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if p!=0{*_i32(a,uint32(p)+8)=o
*_i32(a,uint32(p)+4)=f+R
*_i32(a,uint32(p))=25985108
h=p
goto b
}
l:Fn35230(m,o)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
h=0
goto b
D:aG= *_i32(a,uint32(f)+20)
g=Fn34278(m,16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if g==0{goto l
}
*_i32(a,uint32(g)+12)=o
*_i32(a,uint32(g)+8)=aG
*_i32(a,uint32(g)+4)=f+R
*_i32(a,uint32(g))=25985132
h=g
goto b
C:aM= *_i32(a,uint32(b)+88)
Fn34280(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto i
goto i
}
func Fn34914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,z,j,A,B,C,d,e,k,c,l,b,n,o,g,p int32
var q,r,s,D,t,E,F,h,u,v,w,G,x,H,I,f int32
var y int32
i=0
*_i32(a,uint32(l1))=i
if uint32(l0)<=55295{goto e
}
if uint32(l0)<=65535{goto f
}
if 1114111<uint32(l0){d=3596
goto a
}
if 919551<uint32(l0){d=13540
goto a
}
B=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[204])))
C=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+B<<1)+uint32(_consts[205])))
d=l0&31+C<<2
a:e=int32(*_u16(a,uint32(d<<1)+uint32(_consts[205])))
if e&8==0{goto g
}
k=int32(uint32(e)>>3)&8190
c=k+26021906
l=int32(*_i16(a,uint32(k)+uint32(_consts[212])))
b=l&65535
if l<0{goto h
}
if b&128==0{goto b
}
n=int32(*_u8(a,uint32(b&127)+uint32(_consts[213])))
o=2
if b&256!=0{goto i
}
g=c+n<<1
j:p=int32(*_u16(a,uint32(g)))
q=int32(uint32(p)>>4)&15
if q==0{goto b
}
*_i32(a,uint32(l1))=g+p&15<<1+2
return q
k:return l0^ -1
c:if f==l0{goto l
}
y=i
m:return y^f
e:z=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[205])))
d=l0&31+z<<2
goto a
f:if uint32(l0)<56320{goto n
}
j=0
o:A=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+j)+uint32(_consts[205])))
d=l0&31+A<<2
goto a
n:j=640
goto o
g:if e&2==0{f=l0
goto c
}
f=l0+base.I32_extend16_s(e)>>7
goto c
b:if b&512!=0{goto p
}
if e&2==0{goto d
}
if b&16==0{goto d
}
r=int32(*_u8(a,uint32(b&15)+uint32(_consts[213])))
s=0
if b&256==s{goto q
}
t=c+r<<2
E=int32(*_u16(a,uint32(t)))
F=int32(*_u16(a,uint32(t)+2))
h=E<<16|F
r:if b&1024!=0{goto s
}
u=h
t:return u+l0
h:if l2&7==0{goto u
}
if l0==73{goto v
}
if l0!=304{goto b
}
return 105
u:if l0==73{goto w
}
if l0!=304{goto b
}
*_i32(a,uint32(l1))=26020256
return 2
w:return 105
v:return 305
i:g=c+n<<(uint(o)%32)+o
goto j
p:return l0^ -1
d:if b&2!=0{goto x
}
if b&1==0{goto k
}
v=0
y:w=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(v)%32))^int64(int32(-1)))&b)+uint32(_consts[213])))
if b&256==0{goto z
}
x=c+w<<2
H=int32(*_u16(a,uint32(x)))
I=int32(*_u16(a,uint32(x)+2))
f=H<<16|I
goto c
q:D=int32(*_u16(a,uint32(c+r<<1)))
h=D
goto r
s:u=s-h
goto t
x:v=1
goto y
z:G=int32(*_u16(a,uint32(c+w<<1)))
f=G
goto c
l:y= -1
goto m
}
func Fn35054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,af,ag,H,I,J,K,L,N,v,w,j,k,O,x,y int32
var z,P,Q,R,b,c,S,A,B,p,g,ah,C,q,T,ai int32
var U,V,n,h,i,W,aj,X,ak,D,al,Y,E,F,am,s int32
var t,Z,o,l,aa,ab,r,G,ac,ad,ae,d,e,u int32
_=am
f=0
if l0==f{u=f
goto c
}
af= *_i32(a,uint32(l0)+8)
if af<=0{u=f
goto c
}
ag= *_i32(a,uint32(l0)+4)
if l1==0{goto f
}
K=l5
L=l7
g:N=0
v=f
w=f
j=f
k=f
h:O=l0+ag+N<<2
x= *_i32(a,uint32(O))
y=x&16777215
if y==0{b=v
c=w
goto d
}
z=j+k
if l1<0{goto i
}
P=base.B2i32(l1==0)^base.B2i32(z!=1)
if P!=0{goto j
}
Q=v
k:if P!=0{goto l
}
R=w
m:b=Q
c=R
d:if j<l3{goto n
}
if K<=k{goto o
}
S=l4+k
A=j
B=k+1
p:p=int32(*_u8(a,uint32(S)))
g=O+4
ah= *_i32(a,uint32(g))
C=int32(uint32(ah)>>24)
if uint32(p)<uint32(C){d=b
e=c
goto a
}
q=int32(uint32(x)>>24)
T=int32(*_u8(a,uint32(g+q<<2-1)))
if uint32(T)<uint32(p){d=b
e=c
goto a
}
if q!=T-C+1{goto q
}
ai= *_i32(a,uint32(g+(p-C)<<2))
ab=ai
r:r=ab&16777215
if r==0{d=b
e=c
goto a
}
if uint32(r)<2031616{N=r
v=b
w=c
j=A
k=B
goto h
}
G=A+B
if l1<0{goto s
}
ac=base.B2i32(l1==0)^base.B2i32(G!=1)
if ac!=0{goto t
}
ad=b
u:if ac!=0{goto v
}
ae=c
w:d=ad
e=ae
a:if d==0{goto x
}
*_i32(a,uint32(l6))=e& -8388609
u=d
c:return u
f:H=1
if H<l3{u=f
goto c
}
if 0<l5{goto y
}
I=l5
z:if l3!=1{goto A
}
J=0
B:K=J
L=H
goto g
y:I=1
goto z
A:J=I
goto B
i:b=z
c=y
goto d
j:Q=z
goto k
l:R=y
goto m
q:V=0
if uint32(x)<33554432{o=q
l=V
goto b
}
n=p<<24
h=q
i=V
W=q
C:if uint32(W)<=4{goto D
}
Y=2
E=base.I32_div_s(h+i,Y)
F= *_i32(a,uint32(g+E<<(uint(Y)%32)))
am=base.B2i32(uint32(n|16777215)<uint32(F))
if uint32(n|16777215)<uint32(F){goto E
}
s=h
F:if uint32(n|16777215)<uint32(F){goto G
}
t=E
H:Z=s-t
if 1<Z{h=s
i=t
W=Z
goto C
}
o=s
l=t
b:if o<=l{d=b
e=c
goto a
}
aa= *_i32(a,uint32(g+l<<2))
if int32(uint32(aa)>>24)!=p{d=b
e=c
goto a
}
ab=aa
goto r
o:if L!=0{d=b
e=c
goto a
}
U=j+k
if 31<U{d=b
e=c
goto a
}
return 0-U
n:S=l2+j
A=j+1
B=k
goto p
D:aj= *_i32(a,uint32(g+i<<2))
if uint32(n)<=uint32(aj){o=h
l=i
goto b
}
X=i+1
ak= *_i32(a,uint32(g+X<<2))
if uint32(n)<=uint32(ak){goto I
}
D=i+2
if h<=D{goto e
}
al= *_i32(a,uint32(g+D<<2))
if uint32(al)<uint32(n){goto e
}
o=h
l=D
goto b
I:o=h
l=X
goto b
e:o=h
l=i+3
goto b
E:s=E
goto F
G:t=i
goto H
s:d=G
e=r
goto a
t:ad=G
goto u
v:ae=r
goto w
x:return 0
}
func Fn35548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,ab,d,ac,J,u,K,ad,b,ae,e,af,L,N,v,i int32
var ag,f,O,P,w,j,k,l,n,Q,R,o,p,x,q,S int32
var y,ah,z,r,A,B,g,s,C,D,t,T,U,V,E,F int32
var G,H,I,h,W,X,Y,Z,ai,aa int32
c=0
ab=m.G0
d=ab-16
m.G0=d
*_i32(a,uint32(d)+12)=c
ac= *_i32(a,uint32(l3))
if ac<=c{goto i
}
aa=c
j:m.G0=d+16
return aa
i:J=int32(*_u16(a,uint32(l0)+4))
u=base.I32_extend16_s(J)
K=d+12
if J&17!=0{b=0
goto d
}
if u&2!=0{b=l0+6
goto d
}
ad= *_i32(a,uint32(l0)+16)
b=ad
d:ae= *_i32(a,uint32(l0)+8)
if u<0{goto k
}
e=u>>5
l:af= *_i32(a,uint32(l3))
if af<=0{goto m
}
e:ai= *_i32(a,uint32(d)+12)
aa=ai
goto j
k:e=ae
goto l
m:if l2<0{goto a
}
if e< -1{goto a
}
L=0
if base.B2i32(b==L)&base.B2i32(e!=L)!=0{goto a
}
N=0
if base.B2i32(l1==N)&base.B2i32(l2!=N)!=0{goto a
}
if l1!=0{goto n
}
v=0
o:if e<0{goto p
}
if b!=0{goto q
}
R=0
r:z=l1
r=R
A=b
B=c
s:if uint32(r)<=uint32(A){H=z
I=B
goto f
}
g=z
s=A
C=B
t:D=s+2
t=int32(*_u16(a,uint32(s)))
if t&63488==55296{goto u
}
U=t
v:V=U
E=D
w:if uint32(g)<uint32(v){goto x
}
F=g
G=C+1
y:if uint32(E)<uint32(r){g=F
s=E
C=G
goto t
}
H=F
I=G
f:h=(H-l1)>>2+I
if K!=0{goto z
}
A:if l3==0{goto b
}
if h<0{goto b
}
W= *_i32(a,uint32(l3))
if 0<W{goto b
}
if h<l2{goto B
}
if l2==h{goto C
}
Y=15
D:Z=Y
E: *_i32(a,uint32(l3))=Z
b:goto e
a: *_i32(a,uint32(l3))=1
goto e
n:v=l1+l2<<2
goto o
c:if x!=0{H=o
I=q
goto f
}
S=p
F:y=S+2
ah=int32(*_u16(a,uint32(y)))
if ah!=0{S=y
goto F
}
z=o
r=y
A=p
B=q
goto s
g:o=l1
p=b
x=ag
q=c
goto c
p:i=int32(*_u16(a,uint32(b)))
ag=base.B2i32(i==0)
if i==0{goto g
}
if i&63488==55296{goto g
}
f=l1
O=i
P=b
w=c
G:if uint32(f)<uint32(v){goto H
}
j=f
k=w+1
I:l=P+2
n=int32(*_u16(a,uint32(l)))
Q=base.B2i32(n==0)
if n==0{o=j
p=l
x=Q
q=k
goto c
}
if n&63488!=55296{f=j
O=n
P=l
w=k
goto G
}
o=j
p=l
x=Q
q=k
goto c
H: *_i32(a,uint32(f))=O
j=f+4
k=w
goto I
q:R=b+e<<1
goto r
u:if t&1024!=0{goto h
}
if uint32(r)<=uint32(D){goto h
}
T=int32(*_u16(a,uint32(D)))
if T&64512==56320{V=t<<10+T-56613888
E=s+4
goto w
}
h:U=65533
goto v
x: *_i32(a,uint32(g))=V
F=g+4
G=C
goto y
z: *_i32(a,uint32(K))=h
goto A
B:X=0
*_i32(a,uint32(l1+h<<2))=X
if W== -124{Z=X
goto E
}
goto b
C:Y= -124
goto D
}
func Fn35592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,aE,b,aF,j,aG,aH,aI,x,L,aJ,N,aK,aL,aM,k int32
var l,O,g,P,c,Q,R,y,S,T,U,V,aN,W,aO,aP int32
var z,X,Y,Z,aQ,aa,aR,aS,n,ab,d,A,e,aT,aU,aV int32
var aW,aX,p,aY,ac,aZ,ad,ae,B,af,ag,a0,C,ah,ai,a1 int32
var aj,a2,ak,a3,q,a4,al,D,a5,a6,a7,r,am,E,an,ao int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,ap,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,F,s,aq,ar,bq,as,br,at,G,bs,H,au,bt int32
var av,bu,t,u,aw,I,ax,ay,J,az,bv,v,f,bw,h,bx int32
var K,by,w,bz,aA,aB,bA,aC,bB,bC,bD,bE,bF,bG,aD,bH int32
var bI,o int32
_,_,_,_,_,_=bf,bn,bB,bD,bF,bH
i=0
aE=m.G0
b=aE-288
m.G0=b
if l3==i{o=i
goto c
}
aF= *_i32(a,uint32(l3))
if 0<aF{o=i
goto c
}
if 0<=l2{goto r
}
s: *_i32(a,uint32(l3))=1
o=i
c:m.G0=b+288
return o
m:j=Fn34335(m,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l3))
if 0<aH{o=i
goto c
}
aI=2
*_u16(a,uint32(b)+228)=uint16(aI)
*_i32(a,uint32(b)+224)=26254004
x=b+220
L=0
*_i32(a,uint32(x))=L
if uint32(l0)<=55295{goto t
}
if uint32(l0)<=65535{goto u
}
if 1114111<uint32(l0){k=3596
goto d
}
if 919551<uint32(l0){k=13540
goto d
}
aL=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[204])))
aM=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+aL<<1)+uint32(_consts[205])))
k=l0&31+aM<<2
d:l=int32(*_u16(a,uint32(k<<1)+uint32(_consts[205])))
if l&8==0{goto v
}
O=int32(uint32(l)>>3)&8190
g=O+26021906
P=int32(*_i16(a,uint32(O)+uint32(_consts[212])))
c=P&65535
if P<0{goto w
}
if c&128==0{goto f
}
Q=int32(*_u8(a,uint32(c&127)+uint32(_consts[213])))
R=2
if c&256!=0{goto x
}
y=g+Q<<1
y:S=int32(*_u16(a,uint32(y)))
T=int32(uint32(S)>>4)&15
if T==0{goto f
}
*_i32(a,uint32(x))=y+S&15<<1+2
d=T
b:if d<0{goto z
}
if 32<=uint32(d){goto A
}
a9= *_i32(a,uint32(b)+220)
*_i32(a,uint32(b)+216)=a9
Fn35513(m,b+224,0,b+216,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+216)
*_i32(a,uint32(b)+16)=bb
n:bc=2
*_u16(a,uint32(b)+156)=uint16(bc)
*_i32(a,uint32(b)+152)=26254004
bd= *_i32(a,uint32(j))
be= *_i32(a,uint32(bd)+12)
bf=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,b+224,b+152,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ap=Fn35514(m,b+88,b+152)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn35575(m,ap)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=2
*_u16(a,uint32(b)+28)=uint16(bk)
*_i32(a,uint32(b)+24)=26254004
bl= *_i32(a,uint32(j))
bm= *_i32(a,uint32(bl)+12)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,bi,b+24,l3)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l3))
if bp<=0{goto B
}
C:u=0
if l3==u{goto g
}
aw= *_i32(a,uint32(l3))
if 0<aw{goto g
}
if u<l2{goto D
}
if l2==u{goto E
}
ax=15
F:ay=ax
G: *_i32(a,uint32(l3))=ay
g:aC=u
H:bB=Fn35521(m,b+24)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn35521(m,ap)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn35521(m,b+152)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aD=aC
I:bH=Fn35521(m,b+224)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
o=aD
goto c
r:if l1!=0{goto m
}
if l2==0{goto m
}
goto s
a:return 0
J:d=l0^ -1
goto b
e:if n==l0{goto K
}
ab=L
L:d=ab^n
goto b
t:aJ=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[205])))
k=l0&31+aJ<<2
goto d
u:if uint32(l0)<56320{goto M
}
N=0
N:aK=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+N)+uint32(_consts[205])))
k=l0&31+aK<<2
goto d
M:N=640
goto N
v:if l&2==0{n=l0
goto e
}
n=l0+base.I32_extend16_s(l)>>7
goto e
f:if c&512!=0{goto O
}
if l&2==0{goto o
}
if c&16==0{goto o
}
U=int32(*_u8(a,uint32(c&15)+uint32(_consts[213])))
V=0
if c&256==V{goto P
}
W=g+U<<2
aO=int32(*_u16(a,uint32(W)))
aP=int32(*_u16(a,uint32(W)+2))
z=aO<<16|aP
Q:if c&1024!=0{goto R
}
X=z
S:d=X+l0
goto b
w:if l0==73{goto T
}
if l0!=304{goto f
}
*_i32(a,uint32(x))=26020256
d=2
goto b
T:d=105
goto b
x:y=g+Q<<(uint(R)%32)+R
goto y
O:d=l0^ -1
goto b
o:if c&2!=0{goto U
}
if c&1==0{goto J
}
Y=0
V:Z=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(Y)%32))^int64(int32(-1)))&c)+uint32(_consts[213])))
if c&256==0{goto W
}
aa=g+Z<<2
aR=int32(*_u16(a,uint32(aa)))
aS=int32(*_u16(a,uint32(aa)+2))
n=aR<<16|aS
goto e
P:aN=int32(*_u16(a,uint32(g+U<<1)))
z=aN
goto Q
R:X=V-z
goto S
U:Y=1
goto V
W:aQ=int32(*_u16(a,uint32(g+Z<<1)))
n=aQ
goto e
K:ab= -1
goto L
z:A= *_i32(a,uint32(j)+4)
if l0&-1024!=55296{goto X
}
al=1
Y:D=al&65535
if 65025<uint32(D){goto h
}
a5=int32(*_u16(a,uint32(A)+14))
if uint32(D)<uint32(a5){goto h
}
a6=int32(*_u16(a,uint32(A)+26))
if uint32(a6)<=uint32(D){goto h
}
Fn35593(m,b+224,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto n
h:r=0
if l3==r{goto i
}
am= *_i32(a,uint32(l3))
if 0<am{goto i
}
if r<l2{goto Z
}
if l2==r{goto aa
}
an=15
ab:ao=an
ac: *_i32(a,uint32(l3))=ao
i:aD=r
goto I
X:e= *_i32(a,uint32(A)+32)
aT= *_i32(a,uint32(e)+4)
if uint32(l0)<=65535{goto ad
}
if uint32(l0)<=1114111{goto ae
}
a3= *_i32(a,uint32(e)+12)
q=a3-1
j:a4=int32(*_u16(a,uint32(aT+q<<1)))
al=a4
goto Y
ad:aU= *_i32(a,uint32(e))
aV=int32(*_u16(a,uint32(aU+int32(uint32(l0)>>5)&134217726)))
q=aV+l0&63
goto j
ae:aW= *_i32(a,uint32(e)+16)
if aW<=l0{goto af
}
p= *_i32(a,uint32(e))
aY=int32(*_u8(a,uint32(e)+22))
if aY!=0{goto ag
}
ac=2040
ah:aZ=int32(*_u16(a,uint32(p+l0>>14<<1+ac)))
ad=int32(*_i16(a,uint32(p+int32(uint32(l0)>>8)&62+aZ<<1)))
ae=ad&65535
B=int32(uint32(l0)>>4)
af=B&31
if 0<=ad{goto ai
}
C=1
ah=2
ai=p+ae&32767<<(uint(C)%32)+B&24<<(uint(C)%32)+int32(uint32(af)>>(uint(ah)%32))&6
a1=int32(*_u16(a,uint32(ai)))
aj=B&7<<(uint(C)%32)
a2=int32(*_u16(a,uint32(ai+aj)+2))
ak=a1<<(uint(aj+ah)%32)&196608|a2
aj:q=ak+l0&15
goto j
af:aX= *_i32(a,uint32(e)+12)
q=aX-2
goto j
ag:ac=128
goto ah
ai:ag=1
a0=int32(*_u16(a,uint32(p+af<<(uint(ag)%32)+ae<<(uint(ag)%32))))
ak=a0
goto aj
Z:E=0
*_u16(a,uint32(l1+E))=uint16(E)
if am== -124{ao=E
goto ac
}
goto i
aa:an= -124
goto ab
A:Fn35593(m,b+224,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto n
ak: *_i32(a,uint32(b)+20)=l1
J=b+24
az=b+20
bv= *_i32(a,uint32(J)+8)
v=int32(*_i16(a,uint32(J)+4))
if v<0{goto al
}
f=v>>5
am:bw= *_i32(a,uint32(l3))
if bw<=0{goto an
}
aA=f
ao:aB=aA
ap:bA= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bA
aC=aB
goto H
B:F=b+152
s=b+24
aq=0
ar=int32(*_u16(a,uint32(F)+4))
if ar&1!=0{goto aq
}
as=int32(*_u16(a,uint32(s)+4))
if as&1!=0{t=aq
goto k
}
br= *_i32(a,uint32(F)+8)
at=base.I32_extend16_s(ar)
if at<0{goto ar
}
G=at>>5
as:bs= *_i32(a,uint32(s)+8)
H=base.I32_extend16_s(as)
if H<0{goto at
}
au=H>>5
au:if G!=au{t=aq
goto k
}
bt= *_i32(a,uint32(s)+16)
if H&2!=0{goto av
}
av=bt
aw:bu=Fn35533(m,F,av,G)
a=m.M
t=base.B2i32(bu!=0)
k:if t&1==0{goto ak
}
goto C
aq:bq=int32(*_u16(a,uint32(s)+4))
t=bq
goto k
ar:G=br
goto as
at:au=bs
goto au
av:av=b+30
goto aw
D:I=0
*_u16(a,uint32(l1+I))=uint16(I)
if aw== -124{ay=I
goto G
}
goto g
E:ax= -124
goto F
al:f=bv
goto am
an:if l2<0{goto p
}
if v&1!=0{goto p
}
h= *_i32(a,uint32(az))
if l2==0{goto q
}
if h!=0{goto q
}
p: *_i32(a,uint32(l3))=1
aB=f
goto ap
q:if f<=0{w=h
goto l
}
if l2<f{w=h
goto l
}
bx= *_i32(a,uint32(J)+16)
if v&2!=0{goto ax
}
K=bx
ay:if K==h{w=h
goto l
}
Fn35776(m,h,K,f)
a=m.M
by= *_i32(a,uint32(az))
w=by
l:bz=Fn35780(m,w,l2,f,l3)
a=m.M
aA=bz
goto ao
ax:K=b+30
goto ay
}
func Fn35831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,b,l,n,o,C,p,k,g,c,j,D,f,q,r int32
var s,t,u,E,v,w,x,F,y,z,d,A,B,e int32
if l2&192!=128{goto a
}
h= *_i32(a,uint32(l1))
if h<=0{goto a
}
i=h-1
b=int32(*_u8(a,uint32(l0+i)))
if uint32((b+62)&255)<=50{goto d
}
if i<=0{goto a
}
if-65<base.I32_extend8_s(b){goto a
}
k=l2&63
g=h-2
c=int32(*_u8(a,uint32(l0+g)))
if uint32((c+32)&255)<=20{goto e
}
if g<=0{goto a
}
if-65<base.I32_extend8_s(c){goto a
}
w=h-3
x=int32(*_u8(a,uint32(l0+w)))
if 4<uint32((x+16)&255){goto a
}
F=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[203])))
y=x&7
if int32(uint32(F)>>(uint(y)%32))&1==0{goto a
}
*_i32(a,uint32(l1))=w
z=c<<12&258048|y<<18
d=z|(b<<6&4032|k)
if l3<=0{e=d
goto b
}
if uint32(d)<64976{e=d
goto b
}
if 65008<=uint32(d){goto f
}
g:return 1114111
b:return e
c:if l3== -3{goto h
}
B= -1
i:e=B
goto b
a:if l3<0{goto c
}
return 21
d:if uint32(b)<=223{goto j
}
if uint32(b)<=239{goto k
}
n=b&7
o=int32(uint32(l2)>>4)&11+26275337
l:C=int32(*_u8(a,uint32(o)))
if int32(uint32(C)>>(uint(n)%32))&1==0{goto a
}
*_i32(a,uint32(l1))=i
if 0<=l3{goto m
}
if l3== -3{goto n
}
p= -1
o:return p
j: *_i32(a,uint32(l1))=i
return l2&63|b<<6-12288
k:l=5
n=int32(uint32(l2)>>(uint(l)%32))&l
o=b&15+9432376
goto l
m:return 159
n:p=65533
goto o
e:if uint32(c)<=239{goto p
}
E=int32(*_u8(a,uint32(int32(uint32(b)>>4))+uint32(_consts[203])))
if int32(uint32(E)>>(uint(c&7)%32))&1==0{goto a
}
*_i32(a,uint32(l1))=g
if 0<=l3{goto q
}
if l3== -3{goto r
}
v= -1
s:return v
p:j=c&15
if l3!= -2{goto t
}
u=b&63
if base.B2i32(j==0)&base.B2i32(uint32(u)<32)!=0{goto c
}
*_i32(a,uint32(l1))=g
return j<<12|u<<6|k
t:D=int32(*_u8(a,uint32(j)+uint32(_consts[202])))
if int32(uint32(D)>>(uint(int32(uint32(b)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(l1))=g
f=b<<6&4032|j<<12|k
if l3<=0{e=f
goto b
}
if uint32(f)<64976{e=f
goto b
}
q=65535
r=65534
if f&r==r{goto u
}
s=f
v:if uint32(f)<65008{goto w
}
t=s
x:return t
u:s=q
goto v
w:t=q
goto x
q:return 65535
r:v=65533
goto s
f:A=65534
if d&A!=A{e=d
goto b
}
if 1114111<uint32(z){e=d
goto b
}
goto g
h:B=65533
goto i
}
func Fn37656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var H,I,J,g,K,L,N,O,k,P,Q,r,s,R,S,t int32
var b,l,h,i,n,T,o,U,V,W,u,v,w,X,x,Y int32
var f,p,y,q,z,d,Z,aa,c,j,ab int32
var ac,ad,A,B,ae,C,af,e,D,E,F,G int64
H=m.G0
I=m.G4
if H-I<65536{goto h
}
J=m.G0
m.G0=J-32
g= *_i32(a,uint32(l3))
ac= *_i64(a,uint32(l0)+64)
if uint64(ac^9223372036854775807)<uint64(base.I64_extend_i32_u(l4-g)){c=9
goto a
}
K= *_i32(a,uint32(l0)+52)
switch K{case 0:goto i
case 1:goto j
case 2:goto e
default:c=11
}
a:j=c
c:ab=m.G0
m.G0=ab+32
return j
h:base.Wasm_trap_unreachable()
for{}
d:c=1
goto a
e:v=l0+80
w=l0+72
X= *_i32(a,uint32(l0)+48)
x= *_i32(a,uint32(X)+8)
if uint32(x)<=15{goto k
}
f= -1
l:p= *_i32(a,uint32(w))
y=f-p
q= *_i32(a,uint32(l6))
z=l7-q
if uint32(y)<uint32(z){goto m
}
d=z
n:if d==0{goto f
}
if d==0{goto f
}
base.MemoryCopy(m,q+l5,v+p,d)
f: *_i32(a,uint32(l6))=q+d
*_i32(a,uint32(w))=d+p
Z= *_i32(a,uint32(l0)+72)
if uint32(Z)<uint32(f){goto o
}
if f==0{goto d
}
aa= *_i32(a,uint32(l0)+48)
base.MemoryCopy(m,aa+36,v,f)
goto d
g:if e&3==0{goto b
}
b= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(b){goto p
}
l=b+1
*_i32(a,uint32(l6))=l
h=0
*_u8(a,uint32(b+l5))=uint8(h)
D=e+1
*_i64(a,uint32(l0)+56)=D
if D&3==0{goto b
}
if uint32(l7)<uint32(b){goto q
}
i=l7
r:if l==i{c=h
goto a
}
n=b+2
*_i32(a,uint32(l6))=n
T=0
*_u8(a,uint32(l+l5))=uint8(T)
E=e+2
*_i64(a,uint32(l0)+56)=E
if E&3==0{goto b
}
if i==n{c=h
goto a
}
o=b+3
*_i32(a,uint32(l6))=o
U=0
*_u8(a,uint32(l5+n))=uint8(U)
F=3
G=e+F
*_i64(a,uint32(l0)+56)=G
if G&F==0{goto b
}
if o==i{c=h
goto a
}
*_i32(a,uint32(l6))=b+4
V=0
*_u8(a,uint32(o+l5))=uint8(V)
*_i64(a,uint32(l0)+56)=e+4
b:W= *_i32(a,uint32(l0)+48)
u= *_i32(a,uint32(W)+8)
if u==0{goto d
}
Fn37651(m,l0+80,u)
a=m.M
*_i32(a,uint32(l0)+52)=2
goto e
i:L= *_i32(a,uint32(l6))
N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l0)+20)
k=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,N,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
P=m.ExcPending
if P!=0{goto s
}
Q= *_i32(a,uint32(l6))
A=base.I64_extend_i32_u(Q-L)
B= *_i64(a,uint32(l0)+56)
if uint64(9223372036854774716-B)<uint64(A){c=9
goto a
}
r= *_i32(a,uint32(l3))
*_i64(a,uint32(l0)+56)=B+A
ae= *_i64(a,uint32(l0)+64)
s=r-g
*_i64(a,uint32(l0)+64)=ae+base.I64_extend_i32_u(s)
if r!=g{goto t
}
u:if l8==1{goto v
}
if k!=1{c=k
goto a
}
*_i32(a,uint32(l0)+52)=1
t= *_i32(a,uint32(l0)+48)
C= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(t)+16)=C
af= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(t)+24)=af
e=C
goto g
j:ad= *_i64(a,uint32(l0)+56)
e=ad
goto g
s:return 0
t:R= *_i32(a,uint32(l0)+48)
S= *_i32(a,uint32(R)+8)
Fn37650(m,l0+80,S,l2+g,s)
a=m.M
goto u
v:j=k
goto c
p:j=0
goto c
q:i=b
goto r
k:Y=int32(*_u8(a,uint32(x)+uint32(_consts[214])))
f=Y
goto l
m:d=y
goto n
o:j=0
goto c
}
func Fn37917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,X,b,s,C,D,d,E,F,Y,G,H,I,Z,t,c int32
var aa,ab,J,ac,ad,ae,af,i,K,ag,L,u,v,N,O,j int32
var P,Q,k,w,l,x,f,ah,n,g,o,y,R,S,h,ai int32
var z,aj,ak,p,q,al,am,e,T,an,U,V,r,ao,W,ap int32
var A int32
_=aj
B=0
X=m.G0
b=X-16
m.G0=b
*_i32(a,uint32(b))=l1
s= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+12)=s
C= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+8)=C
D=l2-base.B2i32(s!=B)
*_i32(a,uint32(b)+4)=D
d= *_i32(a,uint32(l0)+56)
if D!=0{goto i
}
al=Fn14034(m,d,C,s)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
e=al
j:T=0
if e<=T{goto k
}
V= *_i32(a,uint32(b)+4)
if uint32(e)<=uint32(V){goto l
}
r= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+4)=r
*_i32(a,uint32(l0)+8)=r+(e-V)
ao= *_i32(a,uint32(l0)+44)
if ao!=0{goto m
}
n:A=l2
f:m.G0=b+16
return A
i:E=0
F= -1
if d<E{goto o
}
Y= *(*int32)(unsafe.Add(a,_consts[104]))
if Y<=d{goto p
}
G= *(*int32)(unsafe.Add(a,_consts[105]))
if G==0{goto q
}
H=G+d*20
I= *_i32(a,uint32(H))
if 0<=I{t=I
goto g
}
Z=int32(*_u8(a,uint32(H)+8))
if Z!=1{t=d
goto g
}
*(*int32)(unsafe.Add(a,_consts[7]))=8
t= -1
g:c=t
d:if c<0{p=F
goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[102]))
if c<aa{goto r
}
s:ad=Fn14033(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad==0{p=F
goto a
}
af=m.G0
i=af-16
m.G0=i
K=Fn37748(m,c,b,2,i+12)
a=m.M
if K!=0{goto t
}
ag= *_i32(a,uint32(i)+12)
L=ag
u:m.G0=i+16
q=L
e:e=q
goto j
v: *(*int32)(unsafe.Add(a,_consts[7]))=28
q= -1
goto e
a:q=p
goto e
o:c=d
goto d
p:c=d
goto d
q:c=d
goto d
w:u=0
v=b+4
N=2
x:O= *_i32(a,uint32(v))
if uint32(u^2147483647)<uint32(O){goto v
}
j=u+O
P=N-1
if P!=0{u=j
v=v+8
N=P
goto x
}
if j==0{goto y
}
Q=Fn38022(m,j)
a=m.M
if Q!=0{k=j
w=1
l=Q
goto h
}
q= -1
goto e
r:ab= *(*int32)(unsafe.Add(a,_consts[103]))
J=ab+c*12
ac=int32(*_u8(a,uint32(J)))
if ac!=0{goto w
}
goto s
c:return 0
t: *(*int32)(unsafe.Add(a,_consts[7]))=K
L= -1
goto u
h:x=0
f=Fn14032(m,J,c,l,k,x,x,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if f<0{goto b
}
if w==0{goto b
}
if uint32(f)<uint32(k){goto z
}
n=k
A:if n==0{goto b
}
g=0
o=b
y=1
B:R= *_i32(a,uint32(o+4))
S=n-g
if uint32(R)<uint32(S){goto C
}
h=S
D:if h!=0{goto E
}
z=g
F:if 2<=y{goto b
}
if uint32(z)<uint32(n){g=z
o=o+8
y=y+1
goto B
}
b:if w==0{p=f
goto a
}
aj=28254668
ak= *(*int32)(unsafe.Add(a,_consts[7]))
Fn38023(m,l)
a=m.M
*(*int32)(unsafe.Add(a,_consts[7]))=ak
p=f
goto a
y:k=0
w=E
l=B
goto h
z:n=f
goto A
C:h=R
goto D
E:if h!=0{goto G
}
H:z=g+h
goto F
G:ai= *_i32(a,uint32(o))
base.MemoryCopy(m,ai,g+l,h)
goto H
k:an= *_i32(a,uint32(l0))
if e!=0{goto I
}
U=16
J: *_i32(a,uint32(l0))=an|U
A=T
goto f
I:U=32
goto J
l:A=e
goto f
m:W=1
*_i32(a,uint32(l0)+4)=r+W
ap=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(l1+l2-W))=uint8(ap)
goto n
}
func Fn37939(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn38011(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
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
