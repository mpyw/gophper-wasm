//go:build !arm64 && !amd64

package p188
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p187"
"unsafe"
)
func Fn176(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,N,b,n,o,O,i,P,Q,p,q,R,f,r,j,s int32
var t,u,S,T,v,w,x,y,z,A,B,U,g,V,k,W int32
var c,X,C,l,Y,d,Z,aa,ab,ac,D,E,e,ad,F,ae int32
var af,ag,ah,ai,aj,G,ak,al,am,H,an int32
var ao,ap,I,J,K,aq,L,ar int64
_=Z
h=0
N=m.G0
b=N-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto e
}
i=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto f
}
p=1
q=Fn11520(m,i,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if q!=0{f=q
goto d
}
v=i
w=4
x=p
g:y=9
z=v
A=w
B=x
h:Fn11503(m,y,B,0,A,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=b+32
return
c:V= *_i32(a,uint32(f)+16)
if V==0{goto i
}
k=Fn166(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if k==0{goto b
}
c=Fn368(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+216)=3
*_i32(a,uint32(c)+64)=k
if g==0{goto j
}
C=16
l=b+C
Y=m.G0
d=Y-C
m.G0=d
if l!=0{goto k
}
l:m.G0=d+16
aq= *_i64(a,uint32(b)+16)
L=aq
m:Fn391(m,c,L)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(f)+16)
D= *(*int32)(unsafe.Add(a,_consts[0]))
if D!=0{goto n
}
E=10236884
o:e=Fn337(m,f+20,ac,b+12,E)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
F= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(F)+8)
Fn378(m,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto p
}
Fn355(m,e,c,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn387(m,e,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
G=b+16
if G!=0{goto q
}
r:ar= *_i64(a,uint32(e)+176)
Fn369(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn369(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+16)
if am!=0{goto s
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ar
goto b
t:g=0
goto c
e:o=1
Fn11502(m,o,2)
a=m.M
O=m.ExcPending
if O==0{y=o
z=h
A=h
B=h
goto h
}
a:return
d:r=1
if n==r{g=r
goto c
}
j=l0- -64
s=int32(*_u8(a,uint32(l0)+72))
if s!=4{goto u
}
ao= *_i64(a,uint32(j))
*_i64(a,uint32(b))=ao
g=0
goto c
f:Q= *_i32(a,uint32(i))
f=Q
goto d
v:u=2
S=Fn11526(m,j,b,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto t
}
v=j
w=t
x=u
goto g
u:t=1
if s!=t{goto v
}
*_i64(a,uint32(b))=0
g=1
goto c
i: *_i32(a,uint32(l1)+8)=2
goto b
j:ap= *_i64(a,uint32(b))
L=ap
goto m
k: *_i64(a,uint32(d)+8)=0
Z=Fn37745(m,0,1000,d+8)
a=m.M
I= *_i64(a,uint32(d)+8)
J=1000000000
K=base.I64_div_u_s(I,J)
*_i64(a,uint32(l))=K
aa=base.I32_div_u_s(base.I32_wrap_i64(I-K*J),int32(1000))
*_i64(a,uint32(l)+8)=base.I64_extend_i32_u(aa)
goto l
n:E=D
goto o
p:Fn369(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn369(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q: *_i32(a,uint32(G))=0
goto r
s:H=0
Fn10898(m,H,2,8668918,H)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn527(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,v int64
var w,b,x,y,z,A,B,C,D,E,F,G,H,I,k,g int32
var J,l,K,n,c,L,N,O,P,Q,R,S,o,T,U,V int32
var W,p,X,q,r,Y,d,s,Z,e,aa,ab,t,ac,h,ad int32
var ae,u,af,f,ag int32
i=0
w=m.G0
b=w-80
m.G0=b
*_i64(a,uint32(b)+72)=i
*_i64(a,uint32(b)+64)=i
*_i32(a,uint32(b)+40)=0
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+72
*_i32(a,uint32(b+20))=b- -64
*_i32(a,uint32(b+24))=b+44
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b))=b+60
*_i32(a,uint32(b)+4)=b+56
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+12)=b+48
y=Fn11538(m,x,8527529,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+56)
if A<0{goto d
}
C= *_i32(a,uint32(b)+48)
if C<0{goto e
}
j= *_i64(a,uint32(b)+72)
if uint64(j-2147483648)<=18446744069414584319{goto f
}
v= *_i64(a,uint32(b)+64)
if uint64(v-2147483648)<=18446744069414584319{goto g
}
if j<=0{goto h
}
H= *_i32(a,uint32(b)+44)
I= *_i32(a,uint32(b)+40)
if I!=0{goto i
}
k=9420218
j:g=Fn590(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if g==0{goto k
}
n= *_i32(a,uint32(b)+72)
c=Fn11462(m,(n+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
N= *_i32(a,uint32(b)+60)
O= *_i32(a,uint32(b)+56)
P= *_i32(a,uint32(b)+52)
Q= *_i32(a,uint32(b)+48)
R= *_i32(a,uint32(b)+64)
S= *_i32(a,uint32(b)+72)
o=c+20
T=Fn18485(m,N,O,P,Q,R,g,S,o)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==1{goto l
}
p=Fn17917(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if p!=0{goto m
}
n:h=2
ad=int32(*_u8(a,uint32(c)+4))
if ad&64!=0{f=h
goto c
}
ae= *_i32(a,uint32(c))
u=ae-1
*_i32(a,uint32(c))=u
if u!=0{f=h
goto c
}
Fn11415(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=h
c: *_i32(a,uint32(l1)+8)=f
Fn592(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=b+80
return
a:return
d:Fn11511(m,1,8841610,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:Fn11511(m,2,8841291,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
f:Fn11511(m,3,8841238,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
g:Fn11511(m,4,8841395,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:Fn11511(m,3,9435437,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:k=H
goto j
k:l=0
Fn10898(m,l,2,8775899,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(l1))=c
V= *_i32(a,uint32(b)+72)
W=0
*_u8(a,uint32(o+V))=uint8(W)
f=262
goto c
m:q= *(*int32)(unsafe.Add(a,_consts[1]))
if q==0{goto o
}
d=q
p:s=p
q:Z= *_i32(a,uint32(d)+64)
e=base.I32_rem_s(Z+1,int32(16))
*_i32(a,uint32(d)+64)=e
aa= *_i32(a,uint32(d)+68)
if aa==e{goto r
}
s: *_i32(a,uint32(d+e<<2))=s
t=Fn17917(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if t!=0{s=t
goto q
}
goto n
o:r=Fn11492(m,1,72)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=r
d=r
goto p
r:ab=base.I32_rem_s(base.I32_extend8_s(e+1),int32(16))
*_i32(a,uint32(d)+68)=ab
goto s
}
func Fn893(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,R,S,T,s,U,g,V,h,W,X,Y,Z,aa,t,ab int32
var ac,n,u,ad,ae,d,v,w,x,af,b,y,z,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,A,at,B,C,e,c int32
var au,D,av,o,p,E,F,G,i,H,j,I,aw,f,q,ax int32
var J,ay,az,aA,K,aB,r,k,aC,aD,aE,L,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,N,aS,l,O,P,aT,aU int32
_,_,_=ai,aq,aK
Q=m.G0
R=m.G4
if Q-R<65536{goto h
}
S=m.G0
m.G0=S-32
T= *_i32(a,uint32(l0)+28)
if T!=1{goto i
}
h=l0+48
W=int32(*_u8(a,uint32(l0)+56))
switch W-6{case 0:goto j
case 1:goto k
case 2:goto l
default:}
P=0
Fn10898(m,P,2,8991276,P)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:aU=m.G0
m.G0=aU+32
return
h:base.Wasm_trap_unreachable()
for{}
i:s=1
Fn11502(m,s,s)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
l:C= *_i32(a,uint32(h))
e= *_i32(a,uint32(C)+16)
if e==0{goto f
}
c= *(*int32)(unsafe.Add(a,_consts[2]))
if c!=e{goto m
}
f=C
n:q=f-96
ax=int32(*_u16(a,uint32(q)))
if ax!=0{goto o
}
K=0
Fn13876(m,K,8641966,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l=0
d:if l!=0{goto p
}
O=2
q: *_i32(a,uint32(l1)+8)=O
goto b
k:ab=Fn13254(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ab
n= *_i32(a,uint32(h))
u= *_i32(a,uint32(n)+20)
if u==0{goto b
}
ad= *_i32(a,uint32(n)+8)
ae= *_i32(a,uint32(n)+16)
d=ae
v=u
r:w=int32(*_u8(a,uint32(d+8)))
switch w{case 0:goto c
default:b=d
y=w
case 10:goto s
}
t:if y&255!=6{goto u
}
al= *(*int32)(unsafe.Add(a,_consts[3]))
am= *_i32(a,uint32(b))
an=Fn916(m,al,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto c
}
ap= *_i32(a,uint32(l1))
aq=Fn13301(m,ap,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(b)+9))
if as==0{goto c
}
v:A= *_i32(a,uint32(b))
at= *_i32(a,uint32(A))
*_i32(a,uint32(A))=at+1
c:B=v-1
if B!=0{d=d+(32-ad<<2&16)
v=B
goto r
}
goto b
j:X= *(*int32)(unsafe.Add(a,_consts[3]))
Y= *_i32(a,uint32(h))
Z=Fn916(m,X,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto w
}
t=2
x: *_i32(a,uint32(l1)+8)=t
goto b
w:t=3
goto x
s:x= *_i32(a,uint32(d))
af=int32(*_u8(a,uint32(x)+16))
b=x+8
y=af
goto t
u:z=0
Fn10898(m,z,2,8991276,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l1))
ai=Fn13301(m,ah,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=int32(*_u8(a,uint32(b)+9))
if ak!=0{goto v
}
goto c
f:N=0
Fn10898(m,N,1,9454130,N)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
l=0
goto d
m:au=int32(*_u8(a,uint32(c)+16))
if au&1!=0{goto y
}
G=e
z:i= *_i32(a,uint32(G)+8)
H=base.B2i32(i==c)
if i==c{j=H
goto e
}
if i!=0{G=i
goto z
}
j=H
e:I=j
A:if I==0{goto f
}
aw= *_i32(a,uint32(h))
f=aw
goto n
y:D= *_i32(a,uint32(e)+312)
if D==0{goto B
}
av= *_i32(a,uint32(e)+328)
o=av
p=D-1
C:E= *_i32(a,uint32(o))
F=base.B2i32(E==c)
if E==c{j=F
goto e
}
if p!=0{o=o+4
p=p-1
goto C
}
j=F
goto e
B:I=0
goto A
D:r=f-68
k=f-60
E:aC= *_i32(a,uint32(r))
aD= *_i32(a,uint32(aC)+8)
aE= *_i32(a,uint32(k))
if aE<aD{goto g
}
F:aP= *_i32(a,uint32(J))
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto E
}
l=1
goto d
o:J=f-80
ay= *_i32(a,uint32(J))
az=m.T0[ay].(func(*base.Module,int32)int32)(m,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto D
}
l=1
goto d
g:L= *_i32(a,uint32(k))
*_i32(a,uint32(k))=L+1
aF= *_i32(a,uint32(r))
aG= *_i32(a,uint32(aF))
aH= *_i32(a,uint32(aG+L<<2))
aI= *(*int32)(unsafe.Add(a,_consts[3]))
aJ= *_i32(a,uint32(aH))
aK=Fn916(m,aI,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(r))
aN= *_i32(a,uint32(aM)+8)
aO= *_i32(a,uint32(k))
if aO<aN{goto g
}
goto F
p:O=3
goto q
}
func Fn1096(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,t,u,v,w,x,y,d,z,A,B,C,D,E,F int32
var G,H,I,J,e,K,f,L,N,O,P,g,Q,h,R,i int32
var j,S,k,T,U,l,V,n,W,o,X,p,Y,Z,q,aa int32
var r,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var s,ak,al,am,an,ao,ap,aq,ar int64
c=m.G0
b=c+ -64
m.G0=b
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=c+ -16
*_i32(a,uint32(b)+16)=c+ -8
u=Fn11538(m,t,8796888,c+-48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
s= *_i64(a,uint32(b)+48)
if 4<=uint64(s){goto c
}
x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
ak= *_i64(a,uint32(b)+56)
d=base.I32_wrap_i64(s)<<5
z= *_i32(a,uint32(d)+uint32(_consts[4]))
m.T0[z].(func(*base.Module,int64,int32,int32,int32))(m,ak,c+-28,c+-20,c+-24)
a=m.M
A= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=A
B= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+4)=B
C= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+8)=C
D=Fn13852(m,0,8821570,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn11554(m,l1,8897176,4,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
al=int64(*_i32(a,uint32(b)+44))
Fn11550(m,l1,8823017,5,al)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
am=int64(*_i32(a,uint32(b)+40))
Fn11550(m,l1,8424562,3,am)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
an=int64(*_i32(a,uint32(b)+36))
Fn11550(m,l1,8683995,4,an)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
ao= *_i64(a,uint32(b)+48)
if ao==2{goto d
}
e:ap= *_i64(a,uint32(b)+56)
aq=base.I64_rem_s(ap,int64(7))
e=base.I32_rem_u_s((base.I32_wrap_i64(aq)+8)&255,int32(7))
Fn11550(m,l1,8435992,3,base.I64_extend_i32_s(e))
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=e<<2
L= *_i32(a,uint32(f)+uint32(_consts[5]))
Fn11555(m,l1,8933431,13,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(f)+uint32(_consts[6]))
h=O
f:Fn11555(m,l1,8933437,7,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
ar= *_i64(a,uint32(b)+48)
if ar==2{goto g
}
ac= *_i32(a,uint32(d)+uint32(_consts[7]))
ad= *_i32(a,uint32(b)+44)
ae= *_i32(a,uint32(ac+ad<<2))
Fn11555(m,l1,8822845,11,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(d)+uint32(_consts[8]))
ah= *_i32(a,uint32(b)+44)
ai= *_i32(a,uint32(ag+ah<<2))
Fn11555(m,l1,8934193,9,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:m.G0=b- -64
return
a:return
c:Fn11511(m,2,9314091,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
h:Fn11551(m,l1,8435992,3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=9844351
Fn11555(m,l1,8933431,13,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=g
goto f
d:J= *_i32(a,uint32(b)+36)
if J<=0{goto h
}
goto e
g:i=9844351
j= *_i32(a,uint32(b)+36)
if 0<j{goto i
}
n=i
j:Fn11555(m,l1,8822845,11,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o= *_i32(a,uint32(b)+36)
if 0<o{goto k
}
r=i
l:Fn11555(m,l1,8934193,9,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
i:S= *_i32(a,uint32(b)+44)
k=2
T=base.I32_rem_u_s(j-1,int32(19))
U= *_i32(a,uint32(T<<(uint(k)%32))+uint32(_consts[9]))
if U==13{goto m
}
l=10393792
n:V= *_i32(a,uint32(S<<(uint(k)%32)+l))
n=V
goto j
m:l=10393728
goto n
k:X= *_i32(a,uint32(b)+44)
p=2
Y=base.I32_rem_u_s(o-1,int32(19))
Z= *_i32(a,uint32(Y<<(uint(p)%32))+uint32(_consts[9]))
if Z==13{goto o
}
q=10393792
p:aa= *_i32(a,uint32(X<<(uint(p)%32)+q))
r=aa
goto l
o:q=10393728
goto p
}
func Fn1902(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,R,w,S,x,y,q,z,A,b,r,l,c,s,d,n int32
var B,C,T,U,V,W,D,e,X,Y,Z,E,aa,F,f,ab int32
var ac,ad,G,H,ae,I,af,J,K,g,ag,ah,ai,L,t,aj int32
var ak,h,i,N,al,am,u,an,ao,ap,o,v,aq,ar,j,as int32
var at,au,av,O,aw,p,ax,ay,k,az,P int32
*_i32(a,uint32(l0))=1249
Q= *_i32(a,uint32(l1)+8)
switch Q{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
default:}
*_i32(a,uint32(l0)+20)=1
return 0
c:az= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(az))
*_i32(a,uint32(P)+16)=k
return P
a:h=l1
j:i= *_i32(a,uint32(h)+24)
if i==0{goto k
}
ax= *_i32(a,uint32(i)+8)
switch ax-1{case 0,2:h=i
goto j
default:}
*_i32(a,uint32(l0))=1244
ay= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(ay))=i
return i
f:t= *_i32(a,uint32(l1)+16)
aj=Fn1894(m,l0,l1,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if t==0{goto a
}
if aj!=0{k=t
goto c
}
goto a
g:G= *_i32(a,uint32(l1)+16)
H= *_i32(a,uint32(l1)+24)
if H!=0{goto l
}
ae= *_i32(a,uint32(l0)+12)
I=ae
m:af= *_i32(a,uint32(I)+16)
if G==af{goto n
}
J=24
o:K= *_i32(a,uint32(J+G))
if K==0{goto a
}
g=K
p:ag=int32(*_u8(a,uint32(g)+4))
if ag==1{goto q
}
r:L= *_i32(a,uint32(g)+24)
if L!=0{g=L
goto p
}
goto a
h:aa= *_i32(a,uint32(l1)+16)
F=aa
s:f= *_i32(a,uint32(F)+24)
if f==0{goto a
}
ab=int32(*_u8(a,uint32(f)+4))
if ab!=1{F=f
goto s
}
ac=Fn1894(m,l0,l1,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{goto a
}
k=f
goto c
i:W= *_i32(a,uint32(l1)+16)
D= *_i32(a,uint32(W)+24)
if D==0{goto a
}
e=D
t:X=int32(*_u8(a,uint32(e)+4))
if X==1{goto u
}
v:E= *_i32(a,uint32(e)+24)
if E!=0{e=E
goto t
}
goto a
e:R= *_i32(a,uint32(l1)+16)
w= *_i32(a,uint32(l1)+24)
if w!=0{goto w
}
S= *_i32(a,uint32(l0)+12)
x=S
x:y= *_i32(a,uint32(x)+16)
q=R
y:z= *_i32(a,uint32(q)+12)
if z!=0{goto z
}
A=0
A:r=z
c=q
d=A
b=r
l=c
s=d
d:if s==0{goto B
}
T=int32(*_u8(a,uint32(b)+4))
if T!=1{goto C
}
U=Fn1894(m,l0,l1,b)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U==0{q=b
goto y
}
k=b
goto c
w:x=w
goto x
z:A=1
goto A
D:r=B
c=n
d=1
b=r
l=c
s=d
goto d
B:if l==y{goto a
}
n=l
E:B= *_i32(a,uint32(n)+24)
if B!=0{goto D
}
C= *_i32(a,uint32(n)+20)
if C!=y{n=C
goto E
}
goto a
C:c=b
d=0
l=c
s=d
goto d
b:return 0
u:Y=Fn1894(m,l0,l1,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y!=0{k=e
goto c
}
goto v
l:I=H
goto m
n:J=12
goto o
q:ah=Fn1894(m,l0,l1,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{k=g
goto c
}
goto r
k:N= *_i32(a,uint32(h)+12)
al= *_i32(a,uint32(N)+48)
am= *_i32(a,uint32(al)+12)
if am==0{goto F
}
*_i32(a,uint32(l0))=1244
o= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(h)+28)
if v!=0{goto G
}
ar= *_i32(a,uint32(l0)+4)
j=Fn3761(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(h)+28)=j
at= *_i32(a,uint32(o)+16)
*_i32(a,uint32(j)+16)=at
au= *_i32(a,uint32(N)+48)
av= *_i32(a,uint32(au)+12)
O= *_i32(a,uint32(av))
*_i32(a,uint32(j)+12)=O
aw= *_i32(a,uint32(O)+4)
*_i32(a,uint32(j)+8)=aw
p=j
H: *_i32(a,uint32(o))=p
*_i32(a,uint32(o)+24)=p
return p
F:u= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(u)+20)
if an!=0{ao= *_i32(a,uint32(u)+4)
*_i32(a,uint32(l0))=ao
ap= *_i32(a,uint32(u))
return ap
}
return 0
G:aq= *_i32(a,uint32(o)+16)
*_i32(a,uint32(v)+16)=aq
p=v
goto H
}
func Fn2081(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,z,A,B,C,D,E,F,G,H,q,j,I,k,r,s int64
var J,K,t,l int64
var L,b,N,O,P,Q,u,e,R,i,S,c,h,T,f,U int32
var V,W,X,n,Y,v,Z,aa,o,ab,w,x,ac,ad,g,ae int32
var p,af,ag,y int32
d=0
L=m.G0
b=L-160
m.G0=b
*_i64(a,uint32(b)+152)=d
*_i64(a,uint32(b)+144)=d
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+128)=d
*_i64(a,uint32(b)+120)=d
*_i64(a,uint32(b)+112)=d
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
N= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
O=Fn11538(m,N,8869253,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!= -1{goto b
}
c:m.G0=b+160
return
a:return
b:Q= *_i32(a,uint32(l0)+16)
u=8
e= *_i32(a,uint32(Q-u))
z= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=z
A= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=A
B= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=B
C= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=C
D= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=D
E= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=E
F= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=F
G= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=G
R= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=R
i=b+32
S=m.G0
c=S-16
m.G0=c
H= *_i64(a,uint32(e)+8)
h=Fn1910(m,H)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q= *_i64(a,uint32(e)+8)
j= *_i64(a,uint32(e)+32)
if 0<j{goto d
}
t=q
l=j
e:g=Fn11470(m,1,48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i64(a,uint32(g)+32)=l
*_i64(a,uint32(g)+24)=l
*_i64(a,uint32(g)+16)=0
*_i64(a,uint32(g)+8)=t
*_i32(a,uint32(g))=h
p=g
f:m.G0=c+16
if p!=0{goto g
}
y=1
h: *_i32(a,uint32(l1)+8)=y
goto c
d:I= *_i64(a,uint32(e)+16)
f=h-16
k=I
r=j
i: *_i32(a,uint32(i)+36)=1
U= *_i32(a,uint32(e))
*_i32(a,uint32(i)+28)=U+base.I32_wrap_i64(k&(q+4294967295))<<4
*_i32(a,uint32(i)+24)=c
V=Fn12021(m,i,b+u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!= -1{goto j
}
k:if uint32(h)<uint32(f){goto l
}
m:Fn13803(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn11415(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=0
goto f
n:J= *_i64(a,uint32(e)+32)
K= *_i64(a,uint32(e)+8)
t=K
l=J
goto e
o:o= *_i32(a,uint32(c))
ab= *_i32(a,uint32(c)+4)
w= *_i32(a,uint32(c)+8)
*_i32(a,uint32(f+24))=w
*_i32(a,uint32(f+20))=ab
x=f+16
*_i32(a,uint32(x))=o
if w&65280!=0{goto p
}
q:Fn13803(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
s=r-1
if s!=0{f=x
k=k+1
r=s
goto i
}
goto n
j:X=int32(*_u8(a,uint32(c)+8))
if X!=0{goto o
}
goto k
l:n=f
r:Fn13803(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=n-16
if uint32(h)<uint32(v){n=v
goto r
}
goto m
p:ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
goto q
g:af=Fn1992(m,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1))=af
y=776
goto h
}
func Fn2083(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,z,b,A,B,C,D,n,f,E,g,h,F,c,o,p int32
var G,q,r,j,H,I,s,J,K,L,N,O,P,t,Q,R int32
var S,T,k,i,u,U int32
var d,V,W,X,Y,Z,aa,ab,ac,v,ad,ae,l,w,af,ag int64
var x,y int64
e=0
d=0
z=m.G0
b=z-176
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
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+128
*_i32(a,uint32(b)+84)=b+104
*_i32(a,uint32(b)+88)=b+100
B=Fn11538(m,A,8391127,b+80)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!= -1{goto c
}
d:m.G0=b+176
return
a:return
c:D= *_i32(a,uint32(l0)+16)
n=8
f= *_i32(a,uint32(D-n))
V= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+32)=V
W= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=W
X= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+48)=X
Y= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+56)=Y
Z= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+64)=Z
aa= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+72)=aa
ab= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+8)=ab
ac= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+16)=ac
E= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+24)=E
g= *_i32(a,uint32(b)+100)
h=b+32
F=m.G0
c=F-48
m.G0=c
if g!=0{goto e
}
q=e
r=e
j=1
f: *_i32(a,uint32(c)+40)=j
v= *_i64(a,uint32(f)+32)
if 0<v{goto g
}
k=j
i=q
u=r
h: *_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1)+4)=u
*_i32(a,uint32(l1))=i
if k&65280==0{goto b
}
U= *_i32(a,uint32(i))
*_i32(a,uint32(i))=U+1
b:m.G0=c+48
goto d
e:o= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+36)=o
p= *_i32(a,uint32(g))
*_i32(a,uint32(c)+32)=p
G= *_i32(a,uint32(g)+8)
q=p
r=o
j=G
goto f
g:ad= *_i64(a,uint32(f)+8)
ae= *_i64(a,uint32(f)+16)
l=ae
w=v
i:H= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+8)=H
af= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c))=af
I= *_i32(a,uint32(f))
s=I+base.I32_wrap_i64(l&(ad+4294967295))<<4
ag= *_i64(a,uint32(s))
J= *_i32(a,uint32(s)+8)
*_i32(a,uint32(h)+36)=2
*_i32(a,uint32(c)+24)=J
*_i32(a,uint32(h)+28)=c
*_i32(a,uint32(h)+24)=c+32
*_i64(a,uint32(c)+16)=ag
K=Fn12021(m,h,b+n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!= -1{goto j
}
k:Fn13803(m,c+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
l:R= *_i32(a,uint32(c)+36)
S= *_i32(a,uint32(c)+32)
T= *_i32(a,uint32(c)+40)
k=T
i=S
u=R
goto h
m:P=int32(*_u8(a,uint32(c)+41))
if P!=0{goto n
}
o:x=1
y=w-x
if y!=0{l=l+x
w=y
goto i
}
goto l
j:N=int32(*_u8(a,uint32(c)+40))
if N!=0{goto m
}
goto k
n:t= *_i32(a,uint32(c)+32)
Q= *_i32(a,uint32(t))
*_i32(a,uint32(t))=Q-1
goto o
}
func Fn2383(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,z,b,A,B,C,D,E,F,c,G,H,I,J,k,K int32
var f,l,L,N,O,P,Q,j,n,o,p,R,S,T,q,r int32
var g,h,U,s,V,W,t,e,u,X,i,Y,Z,aa,v,ab int32
var w,x int32
var y int64
_=H
d=0
z=m.G0
b=z-48
m.G0=b
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+28)=d
A= *_i32(a,uint32(l0)+28)
B= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b)+12)=b+40
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b))=b+44
C=Fn11538(m,A,8391122,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto d
}
E= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(E))
c= *_i32(a,uint32(F-8))
if c==0{goto f
}
y= *_i64(a,uint32(b)+32)
J= *_i32(a,uint32(b)+40)
if J!=0{goto g
}
k=0
h:K=m.G0
f=K-80
m.G0=f
if c==0{e=d
goto b
}
if y<=0{e=d
goto b
}
*_i64(a,uint32(f))=y
l=Fn11088(m,f+16,63,9012999,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if l<0{e=d
goto b
}
N=Fn2415(m,c,9241323,4,f+16,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{e=d
goto b
}
*_i32(a,uint32(c)+144)=0
P=Fn2408(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=d
goto b
}
j=c+148
i:n=int32(*_u8(a,uint32(j)))
if 9<uint32((n-48)&255){goto c
}
o=int32(*_u8(a,uint32(c)+149))
if 9<uint32((o-48)&255){goto c
}
p=int32(*_u8(a,uint32(c)+150))
if 9<uint32((p-48)&255){goto c
}
R=int32(*_u8(a,uint32(c)+151))
if R==32{goto j
}
c:S=Fn2408(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto i
}
e=d
b:m.G0=f+80
u= *_i32(a,uint32(b)+28)
if u==0{goto e
}
X= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(X))
Y= *_i32(a,uint32(i)+24)
if Y!=0{goto k
}
Fn13804(m,i+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v= *_i32(a,uint32(b)+28)
*_i32(a,uint32(i)+8)=v
ab= *_i32(a,uint32(v)+4)
if ab&64!=0{goto l
}
w=262
m: *_i32(a,uint32(i)+16)=w
e:if e!=0{goto n
}
x=2
o: *_i32(a,uint32(l1)+8)=x
d:m.G0=b+48
return
a:return
f:G= *(*int32)(unsafe.Add(a,_consts[11]))
H=Fn11970(m,G,9048492,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
g:k=b+28
goto h
j:q=n*100+o*10+p-5328
*_i32(a,uint32(c)+144)=q
base.MemoryCopy(m,j,c+152,int32(4092))
r= *_i32(a,uint32(c)+uint32(_consts[12]))
if r!=0{goto p
}
q:if k!=0{goto r
}
t=q
s:e=base.B2i32(uint32(t-200)<100)
goto b
p: *_i32(a,uint32(c)+uint32(_consts[12]))=r-4
goto q
r:g=Fn37997(m,j)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
s=h+20
if g!=0{goto t
}
u: *_i32(a,uint32(k))=h
V=0
*_u8(a,uint32(g+s))=uint8(V)
W= *_i32(a,uint32(c)+144)
t=W
goto s
t:base.MemoryCopy(m,s,j,g)
goto u
k:Fn11619(m,i,u)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
l:w=6
goto m
n:x=3
goto o
}
func Fn2387(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,d,A,B,C,D,E,F,b,G,H,I,J,e,k,i int32
var l,K,n,L,N,O,P,Q,o,p,q,r,R,S,T,s int32
var t,u,f,U,v,w,V,j,W,X,Y,Z,aa,x,ab,c int32
var ac,ad,g,h,ae,y,af int32
_=H
z=m.G0
d=z-32
m.G0=d
A= *_i32(a,uint32(l0)+28)
B= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(d)+20)=B
*_i32(a,uint32(d)+16)=d+28
C=Fn11538(m,A,9242667,d+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto c
}
E= *_i32(a,uint32(d)+28)
F= *_i32(a,uint32(E))
b= *_i32(a,uint32(F-8))
if b==0{goto e
}
J=m.G0
e=J-4112
m.G0=e
if b==0{c=0
goto b
}
k= *_i32(a,uint32(b)+uint32(_consts[13]))
if k!=0{c=k
goto b
}
*_i32(a,uint32(e))=9181793
i=0
l=Fn11086(m,e+16,4096,9834883,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=0
*_i32(a,uint32(b)+uint32(_consts[12]))=n
*_u8(a,uint32(b)+148)=uint8(n)
L= *_i32(a,uint32(b))
N=Fn2414(m,b,L,e+16,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=l{c=i
goto b
}
*_i32(a,uint32(b)+144)=0
P=Fn2408(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{c=i
goto b
}
o=b+148
f:p=int32(*_u8(a,uint32(o)))
if 9<uint32((p-48)&255){goto d
}
q=int32(*_u8(a,uint32(b)+149))
if 9<uint32((q-48)&255){goto d
}
r=int32(*_u8(a,uint32(b)+150))
if 9<uint32((r-48)&255){goto d
}
R=int32(*_u8(a,uint32(b)+151))
if R==32{goto g
}
d:S=Fn2408(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto f
}
c=i
b:m.G0=e+4112
if c==0{goto h
}
g=Fn37997(m,c)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
y=h+20
if g!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
af=0
*_u8(a,uint32(g+y))=uint8(af)
c:m.G0=d+32
return
a:return
e:G= *(*int32)(unsafe.Add(a,_consts[11]))
H=Fn11970(m,G,9048492,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
g:s=p*100+q*10+r-5328
*_i32(a,uint32(b)+144)=s
base.MemoryCopy(m,o,b+152,int32(4092))
t= *_i32(a,uint32(b)+uint32(_consts[12]))
if t!=0{goto k
}
l:if s!=215{c=i
goto b
}
u=b+147
m:f=u+1
U=int32(*_u8(a,uint32(f)))
if U==32{u=f
goto m
}
v=32
w=Fn37989(m,f,v)
a=m.M
V=int32(*_u8(a,uint32(w)))
if V==v{goto n
}
j=0
o:if j!=0{goto p
}
x=Fn11471(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[13]))=x
c=x
goto b
k: *_i32(a,uint32(b)+uint32(_consts[12]))=t-4
goto l
n:j=w
goto o
p:W=0
*_u8(a,uint32(j))=uint8(W)
X=Fn11471(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[13]))=X
Z=32
*_u8(a,uint32(j))=uint8(Z)
aa= *_i32(a,uint32(b)+uint32(_consts[13]))
c=aa
goto b
h:ac=int32(*_u8(a,uint32(b)+148))
if ac!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto c
q: *_i32(a,uint32(d))=b+148
Fn10898(m,0,2,8635152,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto r
i:base.MemoryCopy(m,y,c,g)
goto j
}
func Fn2454(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,V,x,W,g,X,h,c,Y,Z,i,aa,y,ab,l int32
var n,z,A,B,j,C,k,D,ac,o,ad,ae,af,p,ag,ah int32
var ai,E,aj,q,ak,al,am,F,an,r,ao,ap,aq,G,ar,s int32
var as,at,au,H,av,aw,ax,ay,az,aA,d,I,J,K,L,N int32
var aB,e,t,u,aC,O,v,f,P,w int32
var aD,aE,aF,aG,Q,R,S,T int64
U=m.G0
b=U-96
m.G0=b
V= *_i32(a,uint32(l0)+28)
if V!=5{goto i
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[14]))
Y=int32(*_u8(a,uint32(l0)+56))
if Y==8{goto j
}
o=c
k:if o==0{goto l
}
ae= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,ae+20,0,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=b+96
return
i:x=5
Fn11502(m,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
X=m.ExcPending
if X==0{goto b
}
a:return
c:p=l0- -64
ag=int32(*_u8(a,uint32(l0)+72))
if ag==4{goto m
}
ah=Fn11526(m,p,b+88,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto e
}
E=0
Fn11503(m,9,2,E,E,p)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
j:if c==0{goto c
}
Z= *_i32(a,uint32(h))
i= *_i32(a,uint32(Z)+16)
if i==c{goto c
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto n
}
B=i
o:j= *_i32(a,uint32(B)+8)
C=base.B2i32(j==c)
if j==c{k=C
goto d
}
if j!=0{B=j
goto o
}
k=C
d:D=k
p:if D!=0{goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[14]))
o=ac
goto k
n:y= *_i32(a,uint32(i)+312)
if y==0{goto q
}
ab= *_i32(a,uint32(i)+328)
l=ab
n=y-1
r:z= *_i32(a,uint32(l))
A=base.B2i32(z==c)
if z==c{k=A
goto d
}
if n!=0{l=l+4
n=n-1
goto r
}
k=A
goto d
q:D=0
goto p
l:Fn11503(m,9,1,0,18,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
e:q=l0+80
ak=int32(*_u8(a,uint32(l0)+88))
if ak==4{goto s
}
al=Fn11526(m,q,b+80,3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto f
}
F=0
Fn11503(m,9,3,F,F,q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
m:aD= *_i64(a,uint32(p))
*_i64(a,uint32(b)+88)=aD
goto e
f:r=l0+96
ao=int32(*_u8(a,uint32(l0)+104))
if ao==4{goto t
}
ap=Fn11526(m,r,b+72,4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto g
}
G=0
Fn11503(m,9,4,G,G,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
s:aE= *_i64(a,uint32(q))
*_i64(a,uint32(b)+80)=aE
goto f
g:s=l0+112
as=int32(*_u8(a,uint32(l0)+120))
if as==4{goto u
}
at=Fn11526(m,s,b- -64,5)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto h
}
H=0
Fn11503(m,9,5,H,H,s)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
t:aF= *_i64(a,uint32(r))
*_i64(a,uint32(b)+72)=aF
goto g
h:Q= *_i64(a,uint32(b)+88)
if 256<=uint64(Q){goto v
}
R= *_i64(a,uint32(b)+80)
if 256<=uint64(R){goto w
}
S= *_i64(a,uint32(b)+72)
if 256<=uint64(S){goto x
}
T= *_i64(a,uint32(b)+64)
if 128<=uint64(T){goto y
}
aA= *_i32(a,uint32(h))
d= *_i32(a,uint32(aA-8))
I=base.I32_wrap_i64(Q)
J=base.I32_wrap_i64(R)
K=base.I32_wrap_i64(S)
L=base.I32_wrap_i64(T)
N=0
aB= *_i32(a,uint32(d)+uint32(_consts[15]))
if aB==N{goto z
}
w=J<<8+I<<16+K+L<<24
A:if w<0{goto B
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
goto b
u:aG= *_i64(a,uint32(s))
*_i64(a,uint32(b)+64)=aG
goto h
v: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
w: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,b+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+48)=127
Fn11511(m,5,9528008,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
z:e= *_i32(a,uint32(d)+12)
if 0<e{goto C
}
D: *_i32(a,uint32(d)+12)=e+1
v=e
E:f=d+v<<2
*_i32(a,uint32(f+1040))=J
*_i32(a,uint32(f+16))=I
*_i32(a,uint32(f+2064))=K
*_i32(a,uint32(f)+uint32(_consts[16]))=L
*_i32(a,uint32(f+3088))=0
P=v
F:w=P
goto A
C:t=d+3088
u=N
G:aC= *_i32(a,uint32(t))
if aC!=0{goto H
}
O=u+1
if e!=O{t=t+4
u=O
goto G
}
if e==256{P= -1
goto F
}
goto D
H:v=u
goto E
B: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2769(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,S,b,T,u,U,e,V,W,v,w,X,f,g,Y,Z int32
var x,y,aa,h,i,ab,ac,z,A,ad,j,k,B,ae,af,ag int32
var l,ah,C,ai,aj,D,E,F,ak,al,am,an,ao,ap,aq,n int32
var ar,o,as,at,p,G,q,c,d,au,H,av,r,s,I,J int32
var K,L,N,O,P,aw int32
var ax,ay,Q,R int64
t=0
S=m.G0
b=S-16
m.G0=b
*_i32(a,uint32(l1)+8)=2
T= *_i32(a,uint32(l0)+28)
if T!=5{goto e
}
e=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==6{goto f
}
v=1
w=Fn11520(m,e,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if w==0{r=e
s=v
goto c
}
f=w
g:g=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto h
}
x=2
y=Fn11520(m,g,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if y==0{r=g
s=x
goto c
}
h=y
i:i=l0+80
ab=int32(*_u8(a,uint32(l0)+88))
if ab==6{goto j
}
z=3
A=Fn11520(m,i,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if A==0{r=i
s=z
goto c
}
j=A
k:k=l0+96
B=4
ae=int32(*_u8(a,uint32(l0)+104))
if ae==B{goto l
}
af=Fn11526(m,k,b+8,4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{D=k
E=B
goto m
}
n:l=l0+112
ah=int32(*_u8(a,uint32(l0)+120))
if ah==4{goto o
}
C=5
ai=Fn11526(m,l,b,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto d
}
D=l
E=C
m:I=D
J=E
K=0
p:L=K
N=I
O=J
P=9
q:Fn11503(m,P,O,0,L,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=b+16
return
e:u=5
Fn11502(m,u,u)
a=m.M
U=m.ExcPending
if U==0{L=0
N=t
O=t
P=1
goto q
}
a:return
c:I=r
J=s
K=4
goto p
f:W= *_i32(a,uint32(e))
f=W
goto g
h:Z= *_i32(a,uint32(g))
h=Z
goto i
j:ac= *_i32(a,uint32(i))
j=ac
goto k
d:F= *_i32(a,uint32(f)+16)
if 1025<=uint32(F){goto r
}
if F==0{goto s
}
am= *_i32(a,uint32(h)+16)
if 4097<=uint32(am){goto t
}
ao= *_i32(a,uint32(j)+16)
if 4097<=uint32(ao){goto u
}
Q= *_i64(a,uint32(b))
if Q==6{goto v
}
n=20
R= *_i64(a,uint32(b)+8)
ar= *(*int32)(unsafe.Add(a,_consts[17]))
o=h+n
if o!=0{goto w
}
p=0
x: *(*int32)(unsafe.Add(a,_consts[17]))=ar
if R==1{goto y
}
G=j+n
z:if p!=0{goto A
}
q=G
B:c=Fn37997(m,q)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
H=d+20
if c!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
av=0
*_u8(a,uint32(c+H))=uint8(av)
goto b
l:ax= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=ax
goto n
o:ay= *_i64(a,uint32(l))
*_i64(a,uint32(b))=ay
goto d
r:Fn11511(m,1,8841766,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
s:Fn11516(m,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
t:Fn11511(m,2,8841766,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
u:Fn11511(m,3,8841766,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
v:Fn11511(m,5,9262184,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
w:as=Fn14224(m,f+n,o,1,R,base.I32_wrap_i64(Q))
a=m.M
at=m.ExcPending
if at!=0{goto a
}
p=as
goto x
y:G=o
goto z
A:q=p
goto B
C:base.MemoryCopy(m,H,q,c)
goto D
}
func Fn3251(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,aD,f,x,aE,y,aF,aG,Q,R,aH,z,A,c,aI,aJ int32
var S,T,aK,B,b,U,C,aL,V,aM,aN,D,aO,W,X,aP int32
var Y,k,aQ,aR,Z,aa,E,aS,ab,F,d,G,H,ac,ad,ae int32
var aT,af,g,aU,l,aV,aW,ag,e,aX,n,aY,aZ,ah,ai,h int32
var i,o,p,aj,ak,I,J,a0,al,am,an,ao,a1,K,L,a2 int32
var ap,aq,a3,a4,N,ar,as,at,a5,au,av,aw,a6,ax,ay,q int32
var r,s,t,a7 int32
var a8,j,az,O,aA,aB,u,v,aC,P int64
w=0
aD=m.G0
f=aD-16
m.G0=f
*_i64(a,uint32(f)+8)=0
x= *_i32(a,uint32(l0)+28)
if uint32(x-5)<=4294967292{goto p
}
y=l0+48
aF=int32(*_u8(a,uint32(l0)+56))
if aF==6{goto q
}
Q=1
R=Fn11520(m,y,Q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if R==0{ax=y
ay=Q
goto f
}
z=R
r:A=l0- -64
c= *_i32(a,uint32(z)+16)
aI=int32(*_u8(a,uint32(l0)+72))
if aI==6{goto s
}
S=2
T=Fn11520(m,A,S)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if T==0{ax=A
ay=S
goto f
}
B=T
t:b= *_i32(a,uint32(B)+16)
U=9844351
if x==2{E=U
goto c
}
C=l0+80
aL=int32(*_u8(a,uint32(l0)+88))
if aL==4{goto u
}
V=3
aM=Fn11526(m,C,f+8,V)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto g
}
q=C
r=0
s=V
t=9
d:Fn11503(m,t,s,0,r,q)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b:m.G0=f+16
return
p:Fn11502(m,2,4)
a=m.M
aE=m.ExcPending
if aE==0{q=w
r=w
s=w
t=1
goto d
}
a:return
f:q=ax
r=4
s=ay
t=9
goto d
q:aG= *_i32(a,uint32(y))
z=aG
goto r
s:aJ= *_i32(a,uint32(A))
B=aJ
goto t
c:j= *_i64(a,uint32(f)+8)
if uint64(j-2147483648)<18446744069414584321{goto h
}
if 0<=j{goto v
}
if uint64(0-j)<=uint64(base.I64_extend_i32_u(c)){goto i
}
h:Fn11511(m,3,9526658,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
g:if x!=4{E=U
goto c
}
D=l0+96
aO=int32(*_u8(a,uint32(l0)+104))
if aO!=6{goto w
}
Y= *_i32(a,uint32(D))
if Y!=0{k=Y
goto j
}
Z=0
x:E=Z+20
goto c
u:a8= *_i64(a,uint32(C))
*_i64(a,uint32(f)+8)=a8
goto g
k:q=D
r=16
s=aa
t=9
goto d
j:aQ= *_i32(a,uint32(k)+16)
aR=Fn37997(m,k+20)
a=m.M
if aQ==aR{Z=k
goto x
}
aa=4
goto k
w:W=4
X=Fn11520(m,D,W)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if X!=0{k=X
goto j
}
aa=W
goto k
i:ab=20
F=B+ab
d=base.I32_wrap_i64(j)
G=z+ab
if c!=0{goto y
}
z:O=base.I64_extend_i32_s(c)
l:if O<0{goto m
}
g=Fn11472(m,F,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if b!=0{goto A
}
B:e=Fn11472(m,G,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if c!=0{goto C
}
D:if 0<=d{goto E
}
ai=e+c
if uint32(0-d)<uint32(b){goto F
}
h=e
i=ai+d
G:if b==1{goto H
}
o=h
p=i
I:aA= -1
if uint32(p)<uint32(o){u=aA
goto e
}
aj=0
if aj<d{goto J
}
ak=aj
K:I=p
J=p+ak-o
L:a0=Fn37983(m,I,g,b)
a=m.M
if a0==0{goto M
}
al=1
am=I-al
if uint32(o)<=uint32(am){I=am
J=J-al
goto L
}
u=aA
e:v=u
n:Fn11415(m,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn11415(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<=v{goto N
}
if b!=0{goto O
}
P:P=base.I64_extend_i32_s(b)
o:if P<0{goto m
}
*_i32(a,uint32(l1)+8)=2
goto b
v:if uint64(base.I64_extend_i32_u(c))<uint64(j){goto h
}
goto i
m:av=1
aw=Fn3263(m,G,c,F,b,d,0,av,av,E)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 0<=aw{goto Q
}
*_i32(a,uint32(l1)+8)=2
goto b
y:H=G
ac=c
R:az= -1
ad=int32(*_i8(a,uint32(H)))
if ad<0{O=az
goto l
}
ae=H+1
if ad==13{goto S
}
T:af=ac-1
if af!=0{H=ae
ac=af
goto R
}
goto z
S:aT=int32(*_u8(a,uint32(ae)))
if aT==10{O=az
goto l
}
goto T
A:l=g
U:aV=int32(*_u8(a,uint32(l)))
aW=int32(*_u8(a,uint32(aV)+uint32(_consts[18])))
*_u8(a,uint32(l))=uint8(aW)
ag=l+1
if uint32(ag)<uint32(g+b){l=ag
goto U
}
goto B
C:n=e
V:aY=int32(*_u8(a,uint32(n)))
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[18])))
*_u8(a,uint32(n))=uint8(aZ)
ah=n+1
if uint32(ah)<uint32(e+c){n=ah
goto V
}
goto D
H:aB= -1
if uint32(i)<uint32(h){u=aB
goto e
}
an=0
if an<d{goto W
}
ao=an
X:a1=int32(*_u8(a,uint32(g)))
K=i
L=i+ao-h
Y:a2=int32(*_u8(a,uint32(K)))
if a1==a2{goto Z
}
ap=1
aq=K-ap
if uint32(h)<=uint32(aq){K=aq
L=L-ap
goto Y
}
u=aB
goto e
E:h=e+d
i=e+c-b
goto G
F:o=e
p=ai-b
goto I
J:ak=d
goto K
M:v=base.I64_extend_i32_s(J)
goto n
W:ao=d
goto X
Z:v=base.I64_extend_i32_s(L)
goto n
N: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=v
goto b
O:N=F
ar=b
aa:aC= -1
as=int32(*_i8(a,uint32(N)))
if as<0{P=aC
goto o
}
at=N+1
if as==13{goto ab
}
ac:au=ar-1
if au!=0{N=at
ar=au
goto aa
}
goto P
ab:a5=int32(*_u8(a,uint32(at)))
if a5==10{P=aC
goto o
}
goto ac
Q: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(aw)
goto b
}
func Fn3386(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,b,e,B,C,D,E,n,o,F,G,h,H,I int32
var i,p,J,q,K,r,L,s,N,O,c,P,Q,R,S,t int32
var j,u,T,f,U,k,V,g,W,d,X,Y,Z,aa,ab,l int32
var ac,v,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,w,ao,x int32
var ap,aq int32
_,_,_,_=P,af,ak,ap
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
b=A-112
m.G0=b
e=0
*_i32(a,uint32(b)+100)=e
*_i32(a,uint32(b)+96)=e
*_i32(a,uint32(b)+92)=e
Fn3096(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+28)
D=int32(*_u8(a,uint32(l0)+24))
E= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+4)=E
n=16
*_i32(a,uint32(b+n))=b+96
*_i32(a,uint32(b))=b+92
*_i32(a,uint32(b)+8)=b+104
*_i32(a,uint32(b)+12)=b+100
if D==8{goto g
}
o=0
h:F=Fn11539(m,C,o,8572096,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto c
}
h= *_i32(a,uint32(b)+104)
if 29<=uint32(h){goto i
}
I= *_i32(a,uint32(b)+92)
i= *_i32(a,uint32(I))
p=i-16
Fn3096(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=i-8
K= *_i32(a,uint32(q))
if K==0{goto j
}
s=2
*_u16(a,uint32(b)+32)=uint16(s)
*_i32(a,uint32(b)+28)=26254004
N= *_i32(a,uint32(b)+100)
O= *_i32(a,uint32(b)+96)
c=i-12
P=Fn3115(m,b+28,N,O,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[20]))=R
S= *_i32(a,uint32(c))
if 0<S{goto k
}
t=int32(*_u16(a,uint32(b)+32))
j=base.I32_extend16_s(t)
u= *_i32(a,uint32(q))
if t&17!=0{f=0
goto e
}
if j&2!=0{goto l
}
T= *_i32(a,uint32(b)+44)
f=T
e:U= *_i32(a,uint32(b)+36)
if j<0{goto m
}
k=j>>5
n:V=m.G0
g=V-2512
m.G0=g
if c==0{goto b
}
W= *_i32(a,uint32(c))
if 0<W{goto b
}
if u==0{goto d
}
if 28<uint32(h){goto d
}
if f==0{goto d
}
if-2<k{goto o
}
d: *_i32(a,uint32(c))=1
b:m.G0=g+2512
am= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[20]))=am
an= *_i32(a,uint32(c))
if an<=0{goto p
}
w=8882630
q:Fn3104(m,p,w)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=s
r: *_i32(a,uint32(l1)+8)=x
ap=Fn35521(m,b+28)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:m.G0=b+112
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:o=l0+n
goto h
i:Fn3101(m,1,8882684)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
j:r=0
Fn13876(m,r,8656183,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
p:x=3
goto r
k:w=9382931
goto q
l:f=b+34
goto e
m:k=U
goto n
o:d=Fn15043(m,u,25862280,25838992,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if d==0{goto s
}
Y= *_i32(a,uint32(d))
Z= *_i32(a,uint32(Y)+156)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=Fn31892(m,g+76,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v=Fn35508(m,g+12,f,k)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn31895(m,l,h,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(d))
ai= *_i32(a,uint32(ah)+164)
m.T0[ai].(func(*base.Module,int32,int32))(m,d,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn31890(m,l)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
s: *_i32(a,uint32(c))=16
goto b
}
func Fn3400(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,b,d,A,B,C,D,l,E,F,G,e,g,H int32
var n,I,o,J,K,L,c,N,O,P,Q,h,p,i,q,R int32
var f,S,j,r,T,s,U,V,W,X,Y,t,Z,aa,ab,ac int32
var ad,ae,af,ag,u,v,ah,ai,aj,ak,al,k,w,am,an,ao int32
var ap,aq int64
_,_=X,ab
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
b=z-128
m.G0=b
d=0
*_i32(a,uint32(b)+124)=d
*_i32(a,uint32(b)+120)=d
*_i32(a,uint32(b)+116)=d
*_i32(a,uint32(b)+112)=d
base.MemoryFill(m,b+40,d,int32(72))
*_i32(a,uint32(b)+36)=d
Fn3096(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+28)
C=int32(*_u8(a,uint32(l0)+24))
D= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+20)=D
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+124
*_i32(a,uint32(b)+28)=b+120
if C==8{goto f
}
l=0
g:E=Fn11539(m,B,l,8603560,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto b
}
G= *_i32(a,uint32(b)+36)
e= *_i32(a,uint32(G))
g=e-32
Fn3096(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=e-24
I= *_i32(a,uint32(n))
if I==0{goto h
}
K= *_i32(a,uint32(b)+124)
L= *_i32(a,uint32(b)+120)
c=e-28
Fn3088(m,b+112,b+116,K,L,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[20]))=O
P= *_i32(a,uint32(c))
if 0<P{goto i
}
h= *_i32(a,uint32(n))
p= *_i32(a,uint32(b)+112)
i= *_i32(a,uint32(b)+116)
q=b+40
R=m.G0
f=R-144
m.G0=f
if c==0{goto c
}
S= *_i32(a,uint32(c))
if 0<S{goto c
}
if h==0{goto d
}
if i< -1{goto d
}
j=0
if base.B2i32(p==j)&base.B2i32(i!=j)==j{goto j
}
d: *_i32(a,uint32(c))=1
c:m.G0=f+144
t= *_i32(a,uint32(b)+112)
if t!=0{goto k
}
l:aa= *_i32(a,uint32(c))
if 0<aa{goto m
}
u=e-20
v= *_i32(a,uint32(u))
if v!=0{goto n
}
o:ai= *_i32(a,uint32(b)+124)
aj= *_i32(a,uint32(b)+120)
ak=Fn11472(m,ai,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(u))=ak
aq=int64(*_u32(a,uint32(b)+120))
*_i64(a,uint32(e-16))=aq
k=e-8
w= *_i32(a,uint32(k))
if w!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+128
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:l=l0+16
goto g
h:o=0
Fn13876(m,o,8656438,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
i:Fn3104(m,g,9382739)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:r=Fn35508(m,f+8,p,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if q!=0{goto r
}
s=f+72
s:U= *_i32(a,uint32(h))
V= *_i32(a,uint32(U)+44)
m.T0[V].(func(*base.Module,int32,int32,int32,int32))(m,h,r,s,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn35521(m,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
r:s=q
goto s
k:Fn11415(m,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto l
m:ap= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b))=ap
ab=Fn13850(m,b+32,0,9096992,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+32)
Fn3104(m,g,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+32)
Fn11415(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:Fn11415(m,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto o
p:Fn13313(m,w)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(k))
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(k))=0
goto q
}
func Fn3562(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,W,d,X,z,A,Y,s,Z,aa,B,C,ab,D,E,F int32
var G,ac,t,p,ad,i,H,ae,I,J,K,q,af,e,c,ag int32
var ah,L,ai,N,u,aj,v,ak,h,al,O,j,am,an,ao,ap int32
var aq,f,n,ar,as,P,w,at,au,Q,av,aw,ax,ay,az,r int32
var aA,aB,k,R,b,aC,aD,aE,aF,aG,aH,aI,aJ,S,g,aK int32
var x,aL,aM,T,U,aN,aO,y,aP,aQ,o,aR,aS,aT,V int32
var aU int64
_,_=ay,aA
l=0
W=m.G0
d=W-32
m.G0=d
Fn3096(m,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
z= *_i32(a,uint32(l0)+28)
if uint32(z-3)<=4294967293{goto i
}
s=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==6{goto j
}
B=1
C=Fn11520(m,s,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if C!=0{t=C
goto f
}
D=9
E=4
F=s
G=B
k:Fn11503(m,D,G,0,E,F)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d:m.G0=d+32
return
a:return
f:p= *_i32(a,uint32(l0)+16)
Fn3096(m,p-16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i= *_i32(a,uint32(p-8))
if i==0{goto l
}
I=t+20
J= *_i32(a,uint32(t)+16)
K=p-4
q= *_i32(a,uint32(K))
af=m.G0
e=af-80
m.G0=e
c=p-12
ag= *_i32(a,uint32(c))
if ag<=0{goto m
}
k=l
n:m.G0=e+80
R= *_i32(a,uint32(c))
if 0<R{goto o
}
if z==1{goto g
}
o= *_i32(a,uint32(l0)+64)
aR= *_i32(a,uint32(o)+24)
if aR!=0{goto p
}
Fn13804(m,o+8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(o)+16)=4
*_i64(a,uint32(o)+8)=base.I64_extend_i32_s(k)
g:if k!=0{goto q
}
V=2
r: *_i32(a,uint32(l1)+8)=V
goto d
i:A=1
Fn11502(m,A,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
D=A
E=l
F=l
G=l
goto k
j:aa= *_i32(a,uint32(s))
t=aa
goto f
l:H=0
Fn13876(m,H,8664634,H)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto d
m:if J<0{goto s
}
L=J
t: *_i32(a,uint32(e)+12)=L
*_i32(a,uint32(e)+8)=I
aU= *_i64(a,uint32(e)+8)
*_i64(a,uint32(e))=aU
Fn35523(m,e+16,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
N=e+16
u=0
aj=m.G0
v=aj-176
m.G0=v
ak= *_i32(a,uint32(c))
if ak<=u{goto u
}
v:n=0
h:if n==0{r=u
goto e
}
if q!=0{goto w
}
Q=Fn33915(m,v+8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn33901(m,n,N,Q,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn33917(m,Q)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=aw
e:m.G0=v+176
aA=Fn35521(m,e+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k=r
goto n
s:ah=Fn37997(m,I)
a=m.M
L=ah
goto t
u:if i==0{goto x
}
h=3
al= *_i32(a,uint32(i)+4)
if al!=944111087{f=h
goto b
}
O= *_i32(a,uint32(i)+12)
if O==0{n=i
goto h
}
j= *_i32(a,uint32(O))
if j==0{f=h
goto b
}
am= *_i32(a,uint32(j))
if am!=944111087{f=h
goto b
}
an=int32(*_u8(a,uint32(j)+4))
if an!=2{f=h
goto b
}
ao=int32(*_u8(a,uint32(j)+5))
if ao!=0{f=h
goto b
}
ap=int32(*_u8(a,uint32(j)+6))
if ap!=0{f=h
goto b
}
aq=int32(*_u8(a,uint32(j)+7))
if aq==0{n=i
goto h
}
f=h
b: *_i32(a,uint32(c))=f
goto v
x:f=1
goto b
w:ar= *_i32(a,uint32(c))
if ar<=0{goto y
}
z:w=0
A:if w==0{r=u
goto e
}
at=Fn33901(m,n,N,w,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r=at
goto e
y:if q!=0{goto B
}
P=1
C: *_i32(a,uint32(c))=P
goto z
B:as= *_i32(a,uint32(q)+4)
if as==657779934{w=q
goto A
}
P=3
goto C
o: *(*int32)(unsafe.Add(a,_consts[20]))=R
b= *_i32(a,uint32(c))
if uint32(b)<=31{goto D
}
if uint32(b+128)<=8{goto E
}
if uint32(b-65536)<=34{goto F
}
if uint32(b-65792)<=32{goto G
}
if uint32(b-66048)<=13{goto H
}
if uint32(b-66304)<=21{goto I
}
if uint32(b-66560)<=8{goto J
}
if b&-2==66816{goto K
}
S=9160398
L:g=S
c: *_i32(a,uint32(d)+20)=g
*_i32(a,uint32(d)+16)=b
Fn10898(m,0,2,8634750,d+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
x= *_i32(a,uint32(K))
aL= *_i32(a,uint32(c))
if aL<=0{goto M
}
N:U=0
O:aN= *_i32(a,uint32(c))
if aN<=0{goto P
}
y=0
Q: *_i32(a,uint32(d+28))=y
if y!=k{goto R
}
S: *_i32(a,uint32(l1)+8)=3
goto d
D:aC= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
g=aC
goto c
E:aD= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
g=aD
goto c
F:aE= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
g=aE
goto c
G:aF= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
g=aF
goto c
H:aG= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
g=aG
goto c
I:aH= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
g=aH
goto c
J:aI= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
g=aI
goto c
K:aJ= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
S=aJ
goto L
M:if x!=0{goto T
}
T=1
U: *_i32(a,uint32(c))=T
goto N
T:aM= *_i32(a,uint32(x)+4)
if aM==657779934{U=x
goto O
}
T=3
goto U
P:aO= *_i32(a,uint32(U)+8)
y=aO
goto Q
R: *_i32(a,uint32(d))=k
aP= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+4)=aP
Fn10898(m,0,2,9535530,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto S
p:Fn11616(m,o,base.I64_extend_i32_s(k))
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto g
q:V=3
goto r
}
func Fn4408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,aN,d,aa,w,aO,aP,e,j,x,ab,ac,ad,ae,af,ag int32
var ah,ai,aQ,y,aR,aS,aT,aU,k,f,g,l,z,o,n,p int32
var aj,ak,b,A,q,al,am,B,c,an,ao,C,h,D,i,E int32
var aV,aW,F,ap,aq,ar,r,s,aX,aY,aZ,G,a0,H,as,I int32
var a1,at,J,K,a2,au,L,av,aw,ax,N,O,ay,a3,a4,az int32
var a5,a6,aA,a7,a8,aB,a9,ba,aC,bb,bc,bd,be,aD,aE,aF int32
var aG,bf,bg,P,Q,R,S,bh,bi,aH,T,U,V,aI,W,X int32
var bj,bk,aJ,aK,Y,Z,bl,bm,bn,aL,t,aM,u int32
v=0
aN=m.G0
d=aN-32
m.G0=d
if l1!=0{goto p
}
aa=v
q:if aa==0{goto r
}
aO=int32(*_u8(a,uint32(l0)))
if aO!=34{e=l0
j=l1
goto c
}
if uint32(l1)<3{e=l0
j=l1
goto c
}
aP=int32(*_u8(a,uint32(l0+l1-1)))
if aP!=34{e=l0
j=l1
goto c
}
e=l0+1
j=l1-2
c:x=e+j
ab=Fn37982(m,e,44,j)
a=m.M
if ab==0{goto s
}
ac=1
ad=ab
t:ae=1
af=ac+ae
ag=ad+ae
ah=Fn37982(m,ag,44,x-ag)
a=m.M
if ah!=0{ac=af
ad=ah
goto t
}
ai=af
u:aQ= *(*int32)(unsafe.Add(a,_consts[30]))
y=ai+aQ
if l4!=0{goto v
}
aT=Fn11470(m,y,4)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
k=aT
w:f=e
g=k
l=v
z=v
x:o=Fn37982(m,f,44,x-f)
a=m.M
if o!=0{goto y
}
n=x
z:if uint32(n)<=uint32(f){b=f
goto g
}
p=f
A:aj=int32(*_u8(a,uint32(p)))
if base.B2i32(aj!=32)&base.B2i32(aj!=9)!=0{b=p
goto g
}
ak=p+1
if ak!=n{p=ak
goto A
}
b=n
g:A=n-1
if uint32(A)<=uint32(b){B=A
goto h
}
q=A
B:al=int32(*_u8(a,uint32(q)))
if base.B2i32(al!=32)&base.B2i32(al!=9)!=0{B=q
goto h
}
am=q-1
if uint32(b)<uint32(am){q=am
goto B
}
B=b
h:c=B-b+1
if c!=4{goto i
}
an=8696961
ao=int32(*_u8(a,uint32(b)))
if ao!=0{goto C
}
ar=an
D:r=ar
s=0
d:aX=Fn37838(m,s)
a=m.M
aY=int32(*_u8(a,uint32(r)))
aZ=Fn37838(m,aY)
a=m.M
if aX-aZ!=0{goto i
}
if z!=0{N=g
O=l
goto j
}
G= *(*int32)(unsafe.Add(a,_consts[30]))
if G==0{N=g
O=l
goto j
}
a0= *(*int32)(unsafe.Add(a,_consts[31]))
H=a0
as=G
I=g
E:a1= *_i32(a,uint32(H))
at= *(*int32)(unsafe.Add(a,_consts[32]))
if at==0{goto F
}
J=at
K=27819700
G:a2= *_i32(a,uint32(J))
if a2==a1{goto H
}
au= *_i32(a,uint32(K))
if au!=0{J=au
K=K+4
goto G
}
L=0
k: *_i32(a,uint32(I))=L
av=4
aw=I+av
ax=as-1
if ax!=0{H=H+av
as=ax
I=aw
goto E
}
N=aw
O=G+l
j:aL=N
t=O
aM=1
I:if o!=0{goto J
}
l: *_i32(a,uint32(l3))=t
*_i32(a,uint32(l2))=k
u=0
e:m.G0=d+32
return u
p:aa=l0
goto q
r:w=0
*_i32(a,uint32(l3))=w
*_i32(a,uint32(l2))=w
u=w
goto e
s:ai=1
goto u
v:aR=Fn11492(m,y,4)
a=m.M
aS=m.ExcPending
if aS==0{k=aR
goto w
}
a:return 0
y:n=o
goto z
i:ay=c-2
if 21<uint32(ay){goto b
}
switch ay{case 0:aC=c
goto K
case 1,2:aB=c
goto L
case 3:aA=c
goto M
case 4:az=c
goto N
default:}
a3=int32(*_u8(a,uint32(b)+6))
a4=int32(*_u8(a,uint32(a3)+uint32(_consts[33])))
az=c+a4
N:a5=int32(*_u8(a,uint32(b)+5))
a6=int32(*_u8(a,uint32(a5)+uint32(_consts[33])))
aA=az+a6
M:a7=int32(*_u8(a,uint32(b)+4))
a8=int32(*_u8(a,uint32(a7)+uint32(_consts[33])))
aB=aA+a8
L:a9=int32(*_u8(a,uint32(b)+2))
ba=int32(*_u8(a,uint32(a9)+uint32(_consts[33])))
aC=aB+ba
K:bb=int32(*_u8(a,uint32(b+c-1)))
bc=int32(*_u8(a,uint32(bb)+uint32(_consts[33])))
bd=int32(*_u8(a,uint32(b)))
be=int32(*_u8(a,uint32(bd)+uint32(_consts[33])))
aD=bc+(aC+be)
if 108<uint32(aD){goto b
}
aE=int32(*_i8(a,uint32(aD)+uint32(_consts[34])))
if aE<0{goto b
}
aF= *_i32(a,uint32(aE<<2)+uint32(_consts[32]))
aG= *_i32(a,uint32(aF)+4)
bf=Fn37997(m,aG)
a=m.M
if bf!=c{goto b
}
bg=Fn37998(m,aG,b,c)
a=m.M
if bg==0{Y=aF
goto m
}
b:P= *(*int32)(unsafe.Add(a,_consts[32]))
if P!=0{goto O
}
P:Y=0
m:Z=Y
Q:if Z==0{goto R
}
*_i32(a,uint32(g))=Z
aL=g+4
t=l+1
aM=z
goto I
C:C=b+1
h=an
D=3
i=ao
S:E=int32(*_u8(a,uint32(h)))
if E==0{r=h
s=i
goto d
}
if D==0{r=h
s=i
goto d
}
if i!=E{goto T
}
U:F=1
ap=h+F
aq=int32(*_u8(a,uint32(C)))
if aq!=0{C=C+F
h=ap
D=D-F
i=aq
goto S
}
ar=ap
goto D
T:aV=Fn37838(m,i)
a=m.M
aW=Fn37838(m,E)
a=m.M
if aV!=aW{r=h
s=i
goto d
}
goto U
F:L=0
goto k
H:L=J
goto k
O:Q=P
R=27819700
V:S= *_i32(a,uint32(Q)+8)
if S==0{goto n
}
bh=Fn37997(m,S)
a=m.M
if bh!=c{goto n
}
bi=Fn37998(m,S,b,c)
a=m.M
if bi==0{Y=Q
goto m
}
n:aH= *_i32(a,uint32(R))
if aH!=0{Q=aH
R=R+4
goto V
}
T=27819696
U=P
W:V= *_i32(a,uint32(U)+12)
if V==0{goto f
}
aI= *_i32(a,uint32(V))
if aI==0{goto f
}
W=aI
X=V+4
X:bj=Fn37997(m,W)
a=m.M
if bj!=c{goto o
}
bk=Fn37998(m,b,W,c)
a=m.M
if bk!=0{goto o
}
Z=U
goto Q
f:aK= *_i32(a,uint32(T)+4)
if aK!=0{T=T+4
U=aK
goto W
}
goto P
o:aJ= *_i32(a,uint32(X))
if aJ!=0{W=aJ
X=X+4
goto X
}
goto f
R:if l5==0{goto Y
}
*_i32(a,uint32(d)+20)=b
*_i32(a,uint32(d)+16)=c
Fn11511(m,l5,9584295,d+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Z:if l4!=0{goto aa
}
Fn11415(m,k)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
u= -1
goto e
Y: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=c
Fn10898(m,8846738,2,9584283,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto Z
aa:Fn38023(m,k)
a=m.M
u= -1
goto e
J:if uint32(t)<uint32(y){f=o+1
g=aL
l=t
z=aM
goto x
}
goto l
goto l
}
func Fn4594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,w,x,y,z,A,B,q,ab,ac,C,D,E,F,r int32
var c,d,e,b,f,k,ad,ae,s,o,p,G,H,I,J,K int32
var L,t,af,ag,N,O,P,Q,R,S,T,U,u,ah,ai,V int32
var W,v,X,Y,aj,g,h,Z,aa,l,n int32
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2))
if uint32(i-j)<uint32(l1){goto e
}
if l1==0{l=j
n=i
goto b
}
E=j
F=i
f:r=l0
c=E
d=F
e=l1+1
g:b= *_i32(a,uint32(r))
if uint32(b)<=1105{goto h
}
if uint32(b+-8192)<=1602{f=b<<1+23174784
goto a
}
if uint32(b-12032)<=1237{f=b<<1+23170320
goto a
}
if uint32(b-19712)<=21156{f=b<<1+23157440
goto a
}
if uint32(b-64000)<=13{f=b<<1+23111184
goto a
}
if 485<uint32(b-65024){goto i
}
f=b<<1+23109168
a:k=int32(*_u16(a,uint32(f)))
if k!=0{goto j
}
i:if b==0{goto k
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3359,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
s=e-2
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(s)<=uint32(o-p){g=p
h=o
goto d
}
G= *_i32(a,uint32(l2)+24)
H=1
I=o-G-20
J=int32(uint32(I)>>(uint(H)%32))
if uint32(s)<uint32(J){goto l
}
K=s
m:L=K+I
t=Fn11479(m,G,H,L,21)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if t==0{l=p
n=o
goto b
}
ag= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
N=20
O=t+N
g=O+(p-ag)-N
h=O+L
d:Z=1
aa=e-Z
if aa!=Z{r=r+4
c=g
d=h
e=aa
goto g
}
l=g
n=h
b: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
e:w= *_i32(a,uint32(l2)+24)
x=1
y=i-w-20
z=int32(uint32(y)>>(uint(x)%32))
if uint32(l1)<uint32(z){goto n
}
A=l1
o:B=A+y
q=Fn11479(m,w,x,B,21)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if q==0{l=j
n=i
goto b
}
ac= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
C=20
D=q+C
E=D+(j-ac)-C
F=B+D
goto f
n:A=z
goto o
c:return
j:if uint32(k)<=128{goto p
}
if uint32(d-c)<uint32(e){goto q
}
v=c
X=d
r:Y=8
aj=k<<(uint(Y)%32)|int32(uint32(k)>>(uint(Y)%32))
*_u16(a,uint32(v))=uint16(aj)
g=v+2
h=X
goto d
h:f=b<<1+23188944
goto a
k:ad=0
*_u8(a,uint32(c))=uint8(ad)
g=c+1
h=d
goto d
l:K=J
goto m
p: *_u8(a,uint32(c))=uint8(k)
g=c+1
h=d
goto d
q:P= *_i32(a,uint32(l2)+24)
Q=1
R=d-P-20
S=int32(uint32(R)>>(uint(Q)%32))
if uint32(e)<uint32(S){goto s
}
T=e
t:U=T+R
u=Fn11479(m,P,Q,U,21)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if u==0{l=c
n=d
goto b
}
ai= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
V=20
W=u+V
v=W+(c-ai)-V
X=W+U
goto r
s:T=S
goto t
}
func Fn4824(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,af,g,F,ag,G,ah,k,ai,aj,H,I,ak,J,K,L int32
var N,al,l,n,o,O,P,am,Q,b,an,h,ao,d,ap,R int32
var p,q,aq,ar,r,S,as,s,at,au,e,av,aw,t,T,u int32
var i,v,U,ax,w,x,ay,y,j,z,V,az,aA,aB,aC,aD int32
var aE,W,A,aF,aG,aH,B,aI,aJ,f,X,aK,Y,c,Z,aa int32
var ab,C,ac,aL,D,aM,aN,ad,aO,aP,ae,aQ,aR int32
_=ay
E=0
af=m.G0
g=af-16
m.G0=g
F=1
ag= *_i32(a,uint32(l0)+28)
if ag!=F{goto i
}
k=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==6{goto j
}
H=1
I=Fn11520(m,k,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if I!=0{l=I
goto e
}
J=9
K=k
L=H
N=4
k:Fn11503(m,J,L,0,N,K)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:m.G0=g+16
return
e:n= *_i32(a,uint32(l0)+16)
o=n-16
O= *_i32(a,uint32(o))
if O==0{goto l
}
if O!=0{}
Q=n-8
*_i64(a,uint32(Q))=0
b= *_i32(a,uint32(o))
an= *_i32(a,uint32(l)+16)
h=g+12
ao=m.G0
d=ao-16
m.G0=d
*_i32(a,uint32(d)+8)=an
*_i32(a,uint32(d)+12)=l+20
if b==0{goto m
}
ap=Fn18126(m,b)
a=m.M
if ap!=0{goto n
}
R=20
o:p=R
p:switch p{case 0,15,21,22,23,24,25,32,42:goto q
default:}
q=0
if h==q{c=q
goto b
}
*_i32(a,uint32(h))=p
c=q
b:m.G0=d+16
if c==0{goto r
}
aM=Fn13254(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aM
if c!=0{goto s
}
ad=0
t:Fn11555(m,l1,8455570,4,ad)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if c!=0{goto u
}
ae=0
v:Fn11550(m,l1,8468567,4,base.I64_extend_i32_u(ae&65535))
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn11550(m,l1,8504183,6,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto d
i:G=1
Fn11502(m,G,G)
a=m.M
ah=m.ExcPending
if ah==0{J=F
K=E
L=E
N=0
goto k
}
a:return
j:aj= *_i32(a,uint32(k))
l=aj
goto e
l:P=0
Fn13876(m,P,9058008,P)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto d
q:aq=Fn36506(m,b,d+12,d+8,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
switch aq{case 0,15,21,22,23,24,25,32,42:goto w
default:}
r=0
if b==r{goto x
}
S= *_i32(a,uint32(b)+540)
if S==0{goto y
}
as= *_i32(a,uint32(S)+20)
s=as
f:if h==0{c=r
goto b
}
*_i32(a,uint32(h))=s
c=r
goto b
m:p=38
goto p
n:R=0
goto o
w:at= *_i32(a,uint32(d)+12)
au= *_i32(a,uint32(d)+8)
if b==0{X= -1
goto z
}
e=Fn36479(m,b,at,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+4)
switch aw{case 0:goto A
case 1,2,4,5:goto B
case 3:goto C
case 6:goto D
default:}
aI=Fn18126(m,b)
a=m.M
aJ=base.I32_rem_u_s(e,aI)
f=aJ
c:X=f
z:if b==0{goto E
}
aK= *_i32(a,uint32(b)+40)
Y=aK+X*16800
F:c=Y
goto b
x:s=38
goto f
y:s=0
goto f
D:W=0
if b==W{B=W
goto g
}
A= *_i32(a,uint32(b)+488)
if A!=0{goto G
}
aH= *_i32(a,uint32(b)+36)
B=(aH-1)&e
g:f=B
goto c
C:aC=Fn37906(m)
a=m.M
aD=Fn18126(m,b)
a=m.M
aE=base.I32_rem_u_s(aC,aD)
f=aE
goto c
A:aA=Fn18126(m,b)
a=m.M
aB=base.I32_rem_u_s(e,aA)
f=aB
goto c
B:t= *_i32(a,uint32(b)+480)
T= *_i32(a,uint32(b)+464)
u=t+T<<3
if T!=0{goto H
}
z=u
I:if z==u{goto J
}
V=z
K:az= *_i32(a,uint32(V))
f=az
goto c
H:i=t
v=u
L:U=3
ax=base.I32_div_s((v-i)>>(uint(U)%32),int32(2))
w=i+ax<<(uint(U)%32)
x= *_i32(a,uint32(w)+4)
ay=base.B2i32(uint32(x)<uint32(e))
if uint32(x)<uint32(e){goto M
}
y=i
N:if uint32(x)<uint32(e){goto O
}
j=w
P:if uint32(y)<uint32(j){i=y
v=j
goto L
}
z=j
goto I
M:y=w+8
goto N
O:j=v
goto P
J:V=t
goto K
G:aF= *_i32(a,uint32(A)+4)
aG= *_i32(a,uint32(A+(aF-1)&e<<3)+12)
B=aG
goto g
E:Y=0
goto F
r:Z= *_i32(a,uint32(g)+12)
aa=n-4
*_i32(a,uint32(aa))=0
*_i32(a,uint32(Q))=Z
switch Z{case 0,15,21,22,24,32:goto Q
default:}
ab= *_i32(a,uint32(o))
C=0
if ab==C{D=C
goto h
}
ac= *_i32(a,uint32(ab)+540)
if ac==0{D=C
goto h
}
aL= *_i32(a,uint32(ac)+24)
D=aL
h: *_i32(a,uint32(aa))=D
Q: *_i32(a,uint32(l1)+8)=2
goto d
s:ad=c+16540
goto t
u:aP=int32(*_u16(a,uint32(c)+16))
ae=aP
goto v
}
func Fn5406(m*base.Module,l0 int32){a:=m.M
var F,G,H,b,n,I,J,K,o,L,N,O,p,P,Q,R int32
var q,r,S,T,c,s,U,t,V,d,u,W,v,X,k,w int32
var l,x,j,g,Y,Z,y,aa,ab,h,z,ac,A,ad,ae,e int32
var af,B,ag,ah,ai,i,aj,ak,C,al,f,am,D,an,ao,ap int32
var aq,ar int32
var E int64
_=S
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
m.G0=H-32
b=l0-96
n= *_i32(a,uint32(b)+16)
if n!=0{goto i
}
j:o= *_i32(a,uint32(b)+20)
if o!=0{goto k
}
l:p= *_i32(a,uint32(b)+24)
if p!=0{goto m
}
n:q= *_i32(a,uint32(b))
if q==0{goto g
}
r= *_i32(a,uint32(q))
if r==0{goto g
}
S=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g:c= *_i32(a,uint32(b)+84)
if c==0{goto c
}
s= *_i32(a,uint32(c)+4)
if s&64!=0{goto c
}
U= *_i32(a,uint32(c))
t=U-1
*_i32(a,uint32(c))=t
if t!=0{goto c
}
if s&128!=0{goto o
}
Fn11415(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:d= *_i32(a,uint32(b)+80)
if d==0{goto d
}
u= *_i32(a,uint32(d)+4)
if u&64!=0{goto d
}
W= *_i32(a,uint32(d))
v=W-1
*_i32(a,uint32(d))=v
if v!=0{goto d
}
if u&128!=0{goto p
}
Fn11415(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:k= *_i32(a,uint32(b)+28)
if k!=0{goto q
}
r: *_i64(a,uint32(b)+28)=0
ae= *_i32(a,uint32(b)+36)
switch ae&15-8{case 0:goto s
case 1:goto t
default:}
b: *_i32(a,uint32(b)+56)=0
E=0
*_i64(a,uint32(b)+48)=E
*_i64(a,uint32(b)+40)=E
f= *_i32(a,uint32(b)+68)
if f!=0{goto u
}
v:Fn13600(m,b+96)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=m.G0
m.G0=ar+32
return
h:base.Wasm_trap_unreachable()
for{}
i:Fn13313(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+16)
Fn11459(m,J)
a=m.M
K=m.ExcPending
if K==0{*_i32(a,uint32(b)+16)=0
goto j
}
a:return
k:Fn13313(m,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+20)
Fn11459(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+20)=0
goto l
m:Fn13313(m,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+24)
Fn11459(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+24)=0
goto n
o:Fn38023(m,c)
a=m.M
goto c
p:Fn38023(m,d)
a=m.M
goto d
q:w= *_i32(a,uint32(b)+32)
if 0<w{goto w
}
A=k
x:Fn11415(m,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto r
w:l=k
x=0
j=w
y:g= *_i32(a,uint32(l))
if g==0{h=j
goto e
}
Y=int32(*_u8(a,uint32(g)+4))
if Y&64!=0{h=j
goto e
}
Z= *_i32(a,uint32(g))
y=Z-1
*_i32(a,uint32(g))=y
if y!=0{h=j
goto e
}
Fn11415(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+32)
h=ab
e:z=x+1
if z<h{l=l+24
x=z
j=h
goto y
}
ac= *_i32(a,uint32(b)+28)
A=ac
goto x
s:i= *_i32(a,uint32(b)+40)
if i==0{goto b
}
aj=int32(*_u8(a,uint32(i)+4))
if aj&64!=0{goto b
}
ak= *_i32(a,uint32(i))
C=ak-1
*_i32(a,uint32(i))=C
if C!=0{goto b
}
Fn13315(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
t:e= *_i32(a,uint32(b)+40)
if e==0{goto b
}
af= *_i32(a,uint32(e))
B=af-1
*_i32(a,uint32(e))=B
if B==0{goto z
}
ah= *_i32(a,uint32(e)+4)
if ah&-1008!=0{goto b
}
Fn13207(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
z:Fn13596(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
u:am= *_i32(a,uint32(f))
D=am-1
*_i32(a,uint32(f))=D
if D==0{goto A
}
ao= *_i32(a,uint32(f)+4)
if ao&-1008!=0{goto f
}
Fn13207(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f: *_i32(a,uint32(b)+68)=0
goto v
A:Fn13596(m,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
goto f
}
func Fn5643(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,b,w,S,e,T,f,d,U,V,g,W,x,X,n,o int32
var y,z,A,h,B,i,C,Y,p,Z,q,aa,ab,ac,D,ad int32
var ae,af,r,ag,ah,ai,E,aj,ak,F,G,j,H,al,s,am int32
var an,t,I,k,ao,ap,aq,l,c,ar,as,at,au,u,av,aw int32
var J,ax,ay,K,L int32
var az,N,aA,O,P,aB,v,Q int64
R=m.G0
b=R-16
m.G0=b
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=1
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto h
}
f=l0+48
d= *(*int32)(unsafe.Add(a,_consts[35]))
U=int32(*_u8(a,uint32(l0)+56))
if U==8{goto i
}
p=d
j:if p!=0{goto k
}
Fn11503(m,9,1,0,18,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=b+16
return
h:Fn11502(m,2,3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
T=m.ExcPending
if T==0{goto b
}
a:return
e:if w==2{goto f
}
r=l0+80
ag=int32(*_u8(a,uint32(l0)+88))
if ag==4{goto l
}
ah=Fn11526(m,r,b,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto m
}
aA= *_i64(a,uint32(b))
O=aA
n:if uint64(O)<3{goto f
}
Fn11511(m,3,9311579,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
k:ae= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,ae+20,0,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
c:q=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa==4{goto o
}
ab=Fn11526(m,q,b+8,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto e
}
D=0
Fn11503(m,9,2,D,D,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
i:if d==0{goto c
}
V= *_i32(a,uint32(f))
g= *_i32(a,uint32(V)+16)
if g==d{goto c
}
W=int32(*_u8(a,uint32(d)+16))
if W&1!=0{goto p
}
A=g
q:h= *_i32(a,uint32(A)+8)
B=base.B2i32(h==d)
if h==d{i=B
goto d
}
if h!=0{A=h
goto q
}
i=B
d:C=i
r:if C!=0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[35]))
p=Y
goto j
p:x= *_i32(a,uint32(g)+312)
if x==0{goto s
}
X= *_i32(a,uint32(g)+328)
n=X
o=x-1
t:y= *_i32(a,uint32(n))
z=base.B2i32(y==d)
if y==d{i=z
goto d
}
if o!=0{n=n+4
o=o-1
goto t
}
i=z
goto d
s:C=0
goto r
o:az= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=az
goto e
f:F= *_i32(a,uint32(f))
G=F-8
j= *_i32(a,uint32(G))
if j==0{goto u
}
s=0
if j==s{t=s
goto g
}
am= *_i32(a,uint32(j)+256)
if am==1{t=s
goto g
}
an= *_i32(a,uint32(j)+628)
t=an
g:I= *_i32(a,uint32(F-4))
k= *_i32(a,uint32(G))
P= *_i64(a,uint32(b)+8)
if 90300<=t{goto v
}
aq= *_i32(a,uint32(b))
l=m.G0
c=l+ -64
m.G0=c
ar=Fn36688(m,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<0{goto w
}
*_i32(a,uint32(c)+36)=base.I32_wrap_i64(P)
*_i32(a,uint32(c)+48)=aq
v=4294967300
*_i64(a,uint32(c)+40)=v
*_i32(a,uint32(c)+24)=I
*_i64(a,uint32(c)+16)=v
*_i64(a,uint32(c)+28)=v
at= *_i32(a,uint32(k)+768)
au= *_i32(a,uint32(at)+20)
u=Fn36661(m,k,au,l+-52,l+-56,l+-48,3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if u==0{goto x
}
aw= *_i32(a,uint32(u)+28)
J=aw
y:Fn36628(m,u)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(c)+12)
if J!=1{goto z
}
K=ay
A:L=K
B:m.G0=c- -64
Q=base.I64_extend_i32_s(L)
C:if 0<=Q{goto D
}
*_i32(a,uint32(l1)+8)=2
goto b
l:N= *_i64(a,uint32(r))
*_i64(a,uint32(b))=N
O=N
goto n
m:E=0
Fn11503(m,9,3,E,E,r)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
u:H=0
Fn13876(m,H,9048890,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
v:ao= *_i32(a,uint32(b))
aB=Fn36692(m,k,I,P,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Q=aB
goto C
w:L= -1
goto B
x:J=7
goto y
z:K= -1
goto A
D: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,b,g,z,j,k,h,A,B,l,C,D,E,F,G,e int32
var n,H,d,I,c,J,o,p,K,L,N,O,P,Q,R,S int32
var T,f,U,V,q,W,X,i,Y,Z,aa,ab,ac,ad,ae,af int32
var r,s,ag,ah,ai,aj,t,ak,u,al,v,am,an,ao,ap,aq int32
var w,ar,as,at,au,av int32
var x,aw,ax int64
_,_,_,_,_,_,_,_,_=D,I,K,P,aa,ae,ak,ap,as
y=m.G0
b=y-208
m.G0=b
g= *_i32(a,uint32(l1)+16)
if g==0{goto c
}
z=int32(*_u8(a,uint32(l1)+20))
j=base.B2i32(z==47)
k=g-j
if uint32(k)<5{goto c
}
h=l1+20+j
A= *_i32(a,uint32(h))
B=int32(*_u8(a,uint32(h+4)))
if A^1634234414|(B^114)!=0{goto c
}
if k==5{goto e
}
l=int32(*_u8(a,uint32(h)+5))
if l==92{goto e
}
if l!=47{goto c
}
e:C= *(*int32)(unsafe.Add(a,_consts[36]))
D=Fn11991(m,C,0,8401426,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+208
return
c:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F))
e=l1+20
n=0
H=m.G0
d=H-16
m.G0=d
*_i64(a,uint32(d)+8)=0
x=1000000000
I=Fn37745(m,n,x,d+8)
a=m.M
aw= *_i64(a,uint32(d)+8)
ax=base.I64_div_u_s(aw,x)
m.G0=d+16
c=Fn5901(m,G,e,g,9140521,n,b+204,base.I32_wrap_i64(ax))
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c==0{goto g
}
R= *_i32(a,uint32(c)+24)
S=int32(*_u8(a,uint32(R)+122))
if S&8!=0{goto d
}
*_i32(a,uint32(b)+56)=0
if l2!=0{goto h
}
W= *(*int32)(unsafe.Add(a,_consts[37]))
X= *(*int32)(unsafe.Add(a,_consts[38]))
i=Fn13506(m,l3,8783558,W,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if i!=0{goto i
}
j: *_i32(a,uint32(b)+32)=e
Z= *(*int32)(unsafe.Add(a,_consts[36]))
aa=Fn11991(m,Z,0,8697643,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn5831(m,c)
a=m.M
ac=m.ExcPending
if ac==0{goto b
}
a:return
g:o= *(*int32)(unsafe.Add(a,_consts[36]))
p= *_i32(a,uint32(b)+204)
if p!=0{goto k
}
*_i32(a,uint32(b))=e
P=Fn11991(m,o,0,9040275,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k: *_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=e
K=Fn11991(m,o,0,8628682,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+204)
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
f:v= *_i32(a,uint32(c))
am= *_i32(a,uint32(l0))
if v!=am{goto l
}
m:Fn5831(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0))
ap=Fn5833(m,ao,b+204)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
w= *_i32(a,uint32(b)+204)
if w==0{goto b
}
*_i32(a,uint32(b)+48)=w
ar= *(*int32)(unsafe.Add(a,_consts[39]))
as=Fn11991(m,ar,0,8635152,b+48)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+204)
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
d:t=Fn13998(m,0)
a=m.M
ak=Fn13998(m,t)
a=m.M
u= *_i32(a,uint32(c)+24)
al= *_i32(a,uint32(u)+16)
*_i32(a,uint32(u)+16)=al&(t^ -1)
goto f
i:ad= *_i32(a,uint32(c)+4)
ae=Fn11230(m,i,ad,-1,b+56)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
r= *_i32(a,uint32(c)+24)
s= *_i32(a,uint32(b)+56)
*_i32(a,uint32(r)+8)=s
*_i32(a,uint32(r))=s
ag=Fn11219(m,i,b+56)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag== -1{goto d
}
ai= *_i32(a,uint32(c)+24)
aj= *_i32(a,uint32(b)+80)
*_i32(a,uint32(ai)+16)=aj&511
goto f
h:T= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(l2)+16)
U=Fn11217(m,T,l2+20,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=f{goto j
}
q= *_i32(a,uint32(c)+24)
*_i32(a,uint32(q)+8)=f
*_i32(a,uint32(q))=f
goto d
l: *_i32(a,uint32(l0))=v
goto m
}
func Fn5997(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,b,e,z,A,B,C,D,h,i,E,f,F,j int32
var G,H,g,I,k,J,K,l,n,o,p,q,r,L,s,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,t,ad,c,d,ae,af,u,ag,ah,v int64
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e==0{goto e
}
h=1
if base.B2i32(e!=h)&base.B2i32(uint32(e)<3)==0{goto f
}
f=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==4{goto g
}
j=1
G=Fn11526(m,f,b+8,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{l=f
n=j
goto h
}
i:g=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto j
}
k=2
J=Fn11526(m,g,b,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto k
}
l=g
n=k
h:o=l
p=n
q=9
l:r=0
Fn11503(m,q,p,r,r,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
e:z= *(*int32)(unsafe.Add(a,_consts[40]))
A=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if A==0{goto m
}
n:m.T0[z].(func(*base.Module,int32,int32))(m,b+16,27992992)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
ab= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=int64(uint64(ab)>>1)&2147483647
goto b
m: *(*int32)(unsafe.Add(a,_consts[42]))=0
Fn5958(m)
a=m.M
B=m.ExcPending
if B==0{C=1
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(C)
goto n
}
a:return
c:s=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
d= *_i64(a,uint32(b)+8)
if c<d{goto o
}
if s&1==0{goto p
}
q:W= *(*int32)(unsafe.Add(a,_consts[42]))
if W==0{goto r
}
Z= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[Z].(func(*base.Module,int32,int32))(m,b+16,27992992)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ah= *_i64(a,uint32(b)+16)
v=d+base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i64_s(c),base.F64_convert_i64_s(d)),float64(1)),base.F64_mul(base.F64_convert_i64_u(int64(uint64(ah)>>1)),float64(4.656612873077393e-10))))
s: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=v
goto b
k:ad= *_i64(a,uint32(b))
c=ad
goto c
f:i=2
Fn11502(m,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
p=0
q=h
goto l
g:ac= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=ac
goto i
j:t= *_i64(a,uint32(g))
*_i64(a,uint32(b))=t
c=t
goto c
o:if s&1==0{goto t
}
u:P= *(*int32)(unsafe.Add(a,_consts[42]))
if P==0{goto v
}
S= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[S].(func(*base.Module,int32,int32))(m,b+16,27992992)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
af= *_i64(a,uint32(b)+16)
u=c+base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i64_s(d),base.F64_convert_i64_s(c)),float64(1)),base.F64_mul(base.F64_convert_i64_u(int64(uint64(af)>>1)),float64(4.656612873077393e-10))))
w: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=u
goto b
t: *(*int32)(unsafe.Add(a,_consts[42]))=0
Fn5958(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=1
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(O)
goto u
v:Q= *(*int32)(unsafe.Add(a,_consts[43]))
ae=m.T0[Q].(func(*base.Module,int32,int64,int64)int64)(m,27992992,c,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=ae
goto w
p: *(*int32)(unsafe.Add(a,_consts[42]))=0
Fn5958(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=1
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(V)
goto q
r:X= *(*int32)(unsafe.Add(a,_consts[43]))
ag=m.T0[X].(func(*base.Module,int32,int64,int64)int64)(m,27992992,d,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=ag
goto s
}
func Fn6432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,az,b,aA,H,aB,aC,I,aD,aE,aF,aG,aH,aI,aJ,J int32
var aK,K,L,N,O,P,aL,aM,aN,aO,f,c,s,k,aP,Q int32
var g,R,d,aQ,S,T,l,U,t,u,aR,aS,V,n,W,aT int32
var v,X,Y,Z,aa,w,aU,ab,aV,ac,o,ad,x,y,aW,aX int32
var ae,p,af,aY,z,ag,ah,ai,aj,A,aZ,ak,a0,al,am,B int32
var an,C,D,a1,ao,q,ap,aq,E,a2,a3,F,ar,as,G,a4 int32
var at,a5,e,a6,au,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int32
var bi,bj,h,av,bk,aw,bl,ax,bm,bn,ay,bo,bp,bq,br,bs int32
var r int32
var i,bt int64
var bu float64
j=0
az=m.G0
b=az-128
m.G0=b
*_u16(a,uint32(b)+102)=uint16(j)
i=0
*_i64(a,uint32(b)+80)=i
*_i64(a,uint32(b)+72)=i
*_i64(a,uint32(b)+64)=i
*_i64(a,uint32(b)+56)=i
*_i64(a,uint32(b)+48)=i
*_i32(a,uint32(b)+44)=j
*_i32(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=i
aA= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+44
*_i32(a,uint32(b+24))=b+104
*_i32(a,uint32(b+20))=b+116
*_i32(a,uint32(b+16))=b+88
*_i32(a,uint32(b)+12)=b+108
*_i32(a,uint32(b)+8)=b+120
*_i32(a,uint32(b)+4)=b+112
*_i32(a,uint32(b))=b+124
H= -1
aB=Fn11538(m,aA,9140588,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB== -1{r=H
goto e
}
I= *_i32(a,uint32(b)+44)
if I==0{goto h
}
aD= *_i32(a,uint32(I))
aE=Fn6430(m,aD,b+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE== -1{r=H
goto e
}
aG= *_i32(a,uint32(b)+56)
aH= *_i32(a,uint32(b)+48)
aI= *_i32(a,uint32(b)+52)
aJ= *_i32(a,uint32(b)+76)
J=0
aK=int32(*_u8(a,uint32(b)+72))
bt= *_i64(a,uint32(b)+64)
if bt==0{goto i
}
K=aK|2
j:L= *_i32(a,uint32(b)+80)
if L!=0{goto k
}
N=0
l:O=aG+(aH+aI)+base.B2i32(aJ!=J)+K+N+4
P=base.B2i32(L!=0)
m:aL=Fn37997(m,l2)
a=m.M
Fn6483(m,b+32,O,l2,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn6516(m,l1,b+124,b+112)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if l5!=0{goto n
}
au=0
o:a7= *_i32(a,uint32(b)+124)
a8= *_i32(a,uint32(b)+112)
Fn6484(m,b+32,a7,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+120)
bb= *_i32(a,uint32(b)+108)
Fn6484(m,b+32,ba,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bu= *_f64(a,uint32(b)+88)
Fn6521(m,b+32,base.I64_trunc_sat_f64_s(bu))
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(b)+116)
bf= *_i32(a,uint32(b)+104)
Fn6484(m,b+32,be,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn6428(m,l1,b+32,au,b+48)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if aN!=0{goto p
}
q:h= *_i32(a,uint32(b)+84)
if h==0{goto c
}
av= *_i32(a,uint32(h)+4)
if av&64!=0{goto c
}
bk= *_i32(a,uint32(h))
aw=bk-1
*_i32(a,uint32(h))=aw
if aw!=0{goto c
}
if av&128!=0{goto r
}
Fn11415(m,h)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c:ax=0
if base.B2i32(l5==ax)|base.B2i32(P==ax)!=0{goto f
}
bm=int32(*_u16(a,uint32(l5)))
bn=int32(*_u16(a,uint32(b)+102))
if bm==bn{goto f
}
ay=0
Fn10898(m,ay,2,8476347,ay)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+32)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
r= -1
e:m.G0=b+128
return r
a:return 0
h:O=4
P=j
goto m
i:K=J
goto j
k:N=2
goto l
n:f= *_i32(a,uint32(b)+124)
c= *_i32(a,uint32(b)+112)
s=0
if c<=s{g=s
goto g
}
k=s
s:aP=int32(*_u8(a,uint32(f+k)))
if aP==123{g=k
goto g
}
Q=k+1
if c!=Q{k=Q
goto s
}
t:if c<=0{goto u
}
T=0
if c!=1{goto v
}
aa=f
w=T
w:aU=int32(*_u8(a,uint32(aa)))
ab=8
aV=int32(*_u16(a,uint32((aU^int32(uint32(w&65280)>>(uint(ab)%32)))<<1)+uint32(_consts[44])))
e=aV^w<<(uint(ab)%32)
b:a6=e&16383
*_u16(a,uint32(l5))=uint16(a6)
au=b+102
goto o
x:if d<=0{goto y
}
al=f+g
am=0
if d!=1{goto z
}
as=al
G=am
A:a4=int32(*_u8(a,uint32(as)+1))
at=8
a5=int32(*_u16(a,uint32((a4^int32(uint32(G&65280)>>(uint(at)%32)))<<1)+uint32(_consts[44])))
e=a5^G<<(uint(at)%32)
goto b
d:if c<=0{goto B
}
ac=0
if c!=1{goto C
}
aj=f
A=ac
D:aZ=int32(*_u8(a,uint32(aj)))
ak=8
a0=int32(*_u16(a,uint32((aZ^int32(uint32(A&65280)>>(uint(ak)%32)))<<1)+uint32(_consts[44])))
e=a0^A<<(uint(ak)%32)
goto b
E:if g^-1+c==d{goto d
}
if d!=0{goto x
}
goto d
g:if c==g{goto t
}
R=g+1
if c<=R{goto d
}
d=0
F:aQ=int32(*_u8(a,uint32(d+(f+R))))
if aQ==125{goto E
}
S=d+1
if g^-1+c!=S{d=S
goto F
}
goto d
u:e=0
goto b
v:l=f
U=c&2147483646
t=T
G:u=1
aR=int32(*_u8(a,uint32(l+u)))
aS=int32(*_u8(a,uint32(l)))
V=65280
n=8
W=int32(*_u16(a,uint32((aS^int32(uint32(t&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[44])))
aT=int32(*_u16(a,uint32((aR^int32(uint32((W^t<<(uint(n)%32))&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[44])))
v=aT^W<<(uint(n)%32)
X=2
Y=l+X
Z=U-X
if Z!=0{l=Y
U=Z
t=v
goto G
}
if c&1==0{e=v
goto b
}
aa=Y
w=v
goto w
B:e=0
goto b
C:o=f
ad=c&2147483646
x=ac
H:y=1
aW=int32(*_u8(a,uint32(o+y)))
aX=int32(*_u8(a,uint32(o)))
ae=65280
p=8
af=int32(*_u16(a,uint32((aX^int32(uint32(x&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[44])))
aY=int32(*_u16(a,uint32((aW^int32(uint32((af^x<<(uint(p)%32))&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[44])))
z=aY^af<<(uint(p)%32)
ag=2
ah=o+ag
ai=ad-ag
if ai!=0{o=ah
ad=ai
x=z
goto H
}
if c&1==0{e=z
goto b
}
aj=ah
A=z
goto D
y:e=0
goto b
z:B=al
an=d&2147483646
C=am
I:D=1
a1=int32(*_u8(a,uint32(B+D)))
ao=65280
q=8
ap=int32(*_u16(a,uint32((a1^int32(uint32(C&ao)>>(uint(q)%32)))<<(uint(D)%32))+uint32(_consts[44])))
aq=2
E=B+aq
a2=int32(*_u8(a,uint32(E)))
a3=int32(*_u16(a,uint32((int32(uint32((ap^C<<(uint(q)%32))&ao)>>(uint(q)%32))^a2)<<(uint(D)%32))+uint32(_consts[44])))
F=a3^ap<<(uint(q)%32)
ar=an-aq
if ar!=0{B=E
an=ar
C=F
goto I
}
if d&1==0{e=F
goto b
}
as=E
G=F
goto A
p:bi= *_i32(a,uint32(b)+124)
Fn11415(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto q
r:Fn38023(m,h)
a=m.M
goto c
f:br= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l3))=br
bs= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l4))=bs
r=0
goto e
}
func Fn6517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,v,b,w,x,y,z,A,d,B,l,C,D,E,F,G int32
var H,i,n,I,o,J,K,L,N,p,O,P,Q,f,R,S int32
var T,q,U,V,W,X,r,Y,Z,aa,g,ab,k,ac,ad,s int32
var ae,af,ag,ah,ai,j,aj,t,ak,al,am,h,an,ao,ap,u int32
var aq,c int32
e=0
v=m.G0
b=v-32
m.G0=b
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(l3))=e
*_i32(a,uint32(l2))=9844351
w= *_i32(a,uint32(l0)+112)
switch w-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
x=int32(*_u8(a,uint32(l1)+8))
switch x-6{case 0:goto h
case 1:goto i
case 2:goto j
default:}
d=Fn13655(m,l1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
l=d+20
C=int32(*_u8(a,uint32(d)+4))
if C&64!=0{goto k
}
E= *_i32(a,uint32(d)+16)
F=Fn11472(m,l,E)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(l2))=F
H= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l3))=H
i=1
n= *_i32(a,uint32(d)+4)
if n&64!=0{c=i
goto a
}
I= *_i32(a,uint32(d))
o=I-1
*_i32(a,uint32(d))=o
if o!=0{c=i
goto a
}
if n&128!=0{goto l
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=i
a:m.G0=b+32
return c
g:j=1
Fn3654(m,b+16,l1,j)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
t= *_i32(a,uint32(b)+16)
ak= *_i32(a,uint32(t)+16)
al=Fn11472(m,t+20,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(l2))=al
h= *_i32(a,uint32(b)+16)
an= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l3))=an
ao=int32(*_u8(a,uint32(h)+4))
if ao&64!=0{c=j
goto a
}
ap= *_i32(a,uint32(h))
u=ap-1
*_i32(a,uint32(h))=u
if u!=0{c=j
goto a
}
Fn11415(m,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
c=j
goto a
e:af=Fn3064(m,b+12,b+28,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af!=0{c=e
goto a
}
ah= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=ah
ai= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l3))=ai
c=1
goto a
f:Fn4885(m,b+16,l1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
r= *_i32(a,uint32(b)+16)
Y= *_i32(a,uint32(r)+16)
Z=Fn11472(m,r+20,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(l2))=Z
g= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l3))=ab
k=1
ac=int32(*_u8(a,uint32(g)+4))
if ac&64!=0{c=k
goto a
}
ad= *_i32(a,uint32(g))
s=ad-1
*_i32(a,uint32(g))=s
if s!=0{c=k
goto a
}
Fn11415(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
c=k
goto a
d:K=Fn9457(m)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(b)+28)=K
Fn9452(m,b+16,l1,b+28)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
p= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(p)+16)
P=Fn11472(m,p+20,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(l2))=P
f= *_i32(a,uint32(b)+16)
R= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l3))=R
S=int32(*_u8(a,uint32(f)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(f))
q=T-1
*_i32(a,uint32(f))=q
if q!=0{goto c
}
Fn11415(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c: *_i64(a,uint32(b)+16)=0
V= *_i32(a,uint32(b)+28)
Fn9459(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
c=1
goto a
i: *_i32(a,uint32(l3))=5
*_i32(a,uint32(l2))=8423907
c=e
goto a
j: *_i32(a,uint32(l3))=6
*_i32(a,uint32(l2))=8522968
c=e
goto a
h:y= *_i32(a,uint32(l1))
*_i32(a,uint32(l2))=y+20
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(z)+16)
*_i32(a,uint32(l3))=A
c=e
goto a
b:return 0
k: *_i32(a,uint32(l2))=l
D= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l3))=D
c=e
goto a
l:Fn38023(m,d)
a=m.M
c=i
goto a
}
func Fn7503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ah,b,p,L,i,N,ai,q,r,aj,O,s,ak,al,t,c int32
var am,j,an,u,ao,P,v,k,w,x,Q,ap,R,d,y,z int32
var A,S,aq,T,e,U,ar,B,V,C,f,as,l,at,D,au int32
var W,E,n,F,G,X,av,Y,g,H,I,J,Z,aw,aa,h int32
var ab,ax,ac,ad,ay,az,ae,aA,af,aB,aC,aD,K,ag,aE,aF int32
var aG,aH,aI,o int32
ah=m.G0
b=ah-48
m.G0=b
if l3!=0{goto n
}
o:p=l0-72
L= *_i32(a,uint32(p))
if L!=0{goto p
}
q:N=0
Fn13876(m,N,9022258,N)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o=28089064
h:m.G0=b+48
return o
n: *_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto o
r:q=l0-44
r= *_i32(a,uint32(q))
switch r{case 0:goto s
case 1,2:goto j
case 3:V=i
goto t
default:O=i
}
u:s=Fn7461(m,p,O,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(q))=r
if r==1{goto v
}
B=s
w:if B==0{goto b
}
V=B
t:C=l1+20
f=V
x:as= *_i32(a,uint32(f)+4)
if as!=1{goto c
}
l= *_i32(a,uint32(f)+36)
at= *_i32(a,uint32(l0-48))
D= *_i32(a,uint32(l0-52))
if D==0{goto y
}
if l==0{goto c
}
z:if at!=0{goto A
}
W=8
B:E= *_i32(a,uint32(l+W))
if D!=0{goto C
}
n=0
D:if E==n{goto E
}
if E==0{goto F
}
if n==0{goto G
}
F=E
G=n
H:X=int32(*_u8(a,uint32(F)))
av=int32(*_u8(a,uint32(G)))
if X!=av{goto I
}
Y=1
if X!=0{F=F+Y
G=G+Y
goto H
}
g=1
d:if g==0{goto c
}
k:H= *_i32(a,uint32(f)+8)
if H==C{goto J
}
if H==0{goto K
}
if C==0{goto L
}
I=H
J=C
M:Z=int32(*_u8(a,uint32(I)))
aw=int32(*_u8(a,uint32(J)))
if Z!=aw{goto N
}
aa=1
if Z!=0{I=I+aa
J=J+aa
goto M
}
h=1
e:if h==0{goto c
}
o=0
goto h
p:i= *_i32(a,uint32(L))
if i!=0{goto r
}
goto q
a:return 0
b: *_i32(a,uint32(b)+44)=0
*_i32(a,uint32(b)+8)=l1
ax= *_i32(a,uint32(l1)+4)
if ax&64!=0{goto O
}
ac=262
P: *_i32(a,uint32(b)+16)=ac
ad=0
ay=Fn7516(m,l0,b+8,ad,ad,b+44)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
ae=28089064
if ay==ae{o=ae
goto h
}
aA= *_i32(a,uint32(b)+44)
af=0
aB= *_i32(a,uint32(l0-52))
aC= *_i32(a,uint32(l0-48))
Fn7466(m,p,aA,b+24,af,af,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
K=l0-24
ag=l0-16
aE=int32(*_u8(a,uint32(ag)))
if aE!=0{goto Q
}
l:aG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(K))=aG
aH= *_i32(a,uint32(b)+32)
*_i32(a,uint32(ag))=aH
aI= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0-20))=aI
o=K
goto h
j:aj= *_i32(a,uint32(i)+12)
O=aj
goto u
s: *_i32(a,uint32(q))=2
goto j
v:if s==0{goto b
}
al= *_i32(a,uint32(l0-56))
t=al+20
c=s
R:am= *_i32(a,uint32(c)+4)
if am!=1{goto i
}
j= *_i32(a,uint32(c)+36)
an= *_i32(a,uint32(l0-48))
u= *_i32(a,uint32(l0-52))
if u==0{goto S
}
if j==0{goto i
}
T:if an!=0{goto U
}
P=8
V:v= *_i32(a,uint32(j+P))
if u!=0{goto W
}
k=0
X:if v==k{goto Y
}
if v==0{goto Z
}
if k==0{goto aa
}
w=v
x=k
ab:Q=int32(*_u8(a,uint32(w)))
ap=int32(*_u8(a,uint32(x)))
if Q!=ap{goto ac
}
R=1
if Q!=0{w=w+R
x=x+R
goto ab
}
d=1
f:if d==0{goto i
}
m:y= *_i32(a,uint32(c)+8)
if y==t{goto ad
}
if y==0{goto ae
}
if t==0{goto af
}
z=y
A=t
ag:S=int32(*_u8(a,uint32(z)))
aq=int32(*_u8(a,uint32(A)))
if S!=aq{goto ah
}
T=1
if S!=0{z=z+T
A=A+T
goto ag
}
e=1
g:if e!=0{goto ai
}
i:U= *_i32(a,uint32(c)+24)
if U!=0{c=U
goto R
}
goto b
ai:ar= *_i32(a,uint32(c)+12)
B=ar
goto w
S:if j==0{goto m
}
ao= *_i32(a,uint32(j)+12)
if ao!=0{goto T
}
goto m
U:P=12
goto V
W:k=u+20
goto X
Y:d=1
goto f
Z:d=0
goto f
aa:d=0
goto f
ac:d=0
goto f
ad:e=1
goto g
ae:e=0
goto g
af:e=0
goto g
ah:e=0
goto g
c:ab= *_i32(a,uint32(f)+24)
if ab!=0{f=ab
goto x
}
goto b
y:if l==0{goto k
}
au= *_i32(a,uint32(l)+12)
if au!=0{goto z
}
goto k
A:W=12
goto B
C:n=D+20
goto D
E:g=1
goto d
F:g=0
goto d
G:g=0
goto d
I:g=0
goto d
J:h=1
goto e
K:h=0
goto e
L:h=0
goto e
N:h=0
goto e
O:ac=6
goto P
Q:Fn13803(m,K)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto l
goto l
}
func Fn8369(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,G,H,I,g,n,o,p,J,K,L,q,N,O,c int32
var P,r,s,t,Q,i,u,R,h,S,v,w,T,j,x,U int32
var V,f,W,X,Y,Z,k,d,e,aa,b,ab,ac,l,ad,ae int32
var af,ag,ah,y,ai,z,aj,A,ak,B,al,C,am,D,an,ao int32
var ap int64
E=m.G0
F=m.G4
if E-F<65536{goto h
}
G=m.G0
m.G0=G-32
H= *_i32(a,uint32(l0)+28)
if H!=0{goto i
}
g= *_i32(a,uint32(l0)+16)
n=g-88
o= *_i32(a,uint32(n))
if o==0{goto j
}
K= *_i32(a,uint32(g-76))
L= *_i32(a,uint32(g-84))
q= *_i32(a,uint32(o+L*40))
N= *_i32(a,uint32(q)+64)
O= *_i32(a,uint32(N)+8)
c=m.T0[O].(func(*base.Module,int32)int32)(m,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if K&4!=0{goto k
}
if c!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=1
b:ao=m.G0
m.G0=ao+32
return
h:base.Wasm_trap_unreachable()
for{}
i:Fn11501(m)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
j:p=0
Fn13876(m,p,9057933,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:if c==0{*_i32(a,uint32(l1)+8)=1
goto b
}
r= *_i32(a,uint32(c)+8)
if r&65280==0{h=c
goto g
}
if r&255==10{goto n
}
i=c
o:u= *_i32(a,uint32(i))
R= *_i32(a,uint32(u))
*_i32(a,uint32(u))=R+1
h=i
g:ap= *_i64(a,uint32(h))
S= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l1)+8)=S
*_i64(a,uint32(l1))=ap
goto b
n:s= *_i32(a,uint32(c))
t=s+8
Q=int32(*_u8(a,uint32(s)+17))
if Q==0{h=t
goto g
}
i=t
goto o
c:e=Fn8365(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b= *_i32(a,uint32(g-8))
ab=int32(*_u8(a,uint32(b)+4))
if ab&64==0{goto p
}
q:l=20
ad= *_i32(a,uint32(e)+16)
ae= *_i32(a,uint32(d)+16)
af= *_i32(a,uint32(b)+16)
ag=Fn13786(m,e+l,ad,d+l,ae,b+l,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto d
}
ai= *_i32(a,uint32(d))
z=ai-1
*_i32(a,uint32(d))=z
if z!=0{goto d
}
if y&128!=0{goto r
}
Fn11415(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:A= *_i32(a,uint32(e)+4)
if A&64!=0{goto e
}
ak= *_i32(a,uint32(e))
B=ak-1
*_i32(a,uint32(e))=B
if B!=0{goto e
}
if A&128!=0{goto s
}
Fn11415(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e:C= *_i32(a,uint32(b)+4)
if C&64!=0{goto f
}
am= *_i32(a,uint32(b))
D=am-1
*_i32(a,uint32(b))=D
if D!=0{goto f
}
if C&128!=0{goto t
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ag
goto b
l:v=int32(*_u8(a,uint32(c)+8))
if v==10{goto u
}
j=c
x=v
v:switch x&255-6{case 0:goto w
case 1:goto x
default:}
Y=Fn13655(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k=Y
y:if k!=0{d=k
goto c
}
goto m
w:f= *_i32(a,uint32(j))
W=int32(*_u8(a,uint32(f)+4))
if W&64!=0{d=f
goto c
}
X= *_i32(a,uint32(f))
*_i32(a,uint32(f))=X+1
d=f
goto c
x:U= *(*int32)(unsafe.Add(a,_consts[45]))
V= *_i32(a,uint32(U)+208)
k=V
goto y
u:w= *_i32(a,uint32(c))
T=int32(*_u8(a,uint32(w)+16))
j=w+8
x=T
goto v
p:ac= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ac+1
goto q
r:Fn38023(m,d)
a=m.M
goto d
s:Fn38023(m,e)
a=m.M
goto e
t:Fn38023(m,b)
a=m.M
goto f
}
func Fn8921(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,S,y,T,z,U,V,s,W,X,Y,Z,A,B,C,D int32
var t,aa,ab,ac,E,F,ad,u,G,ae,e,f,g,h,af,ag int32
var i,j,ah,b,ai,k,H,aj,I,J,l,c,K,L,ak,N int32
var al,n,v,O,am,an,ao,w,ap,o,P,Q,p,q,aq,R int32
var ar,r,d,as,at,au,av,aw,ax int32
var ay,az,aA int64
_=av
x=0
S= *_i32(a,uint32(l0)+28)
if S!=3{goto g
}
z=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==9{goto h
}
i:A=1
B= *(*int32)(unsafe.Add(a,_consts[46]))
if B!=0{goto j
}
C=9
k:if B!=0{goto l
}
D=14
m:e=C
f=z
g=A
h=D
b:Fn11503(m,e,g,0,h,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
n:ag= *_i32(a,uint32(u)+16)
i=0
j= *_i32(a,uint32(G))
ah= *_i32(a,uint32(j)+24)
b=Fn11465(m,ah,16,i)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k= *_i32(a,uint32(j)+20)
if k==0{r=i
goto c
}
H= *_i32(a,uint32(j)+16)
if k!=1{goto o
}
p=i
q=H
p:aq=int32(*_u8(a,uint32(q)+8))
if aq==0{r=p
goto c
}
az= *_i64(a,uint32(q))
R=b+p<<4
ar= *_i32(a,uint32(q)+8)
*_i32(a,uint32(R)+8)=ar
*_i64(a,uint32(R))=az
r=p+1
c:d=Fn8915(m,u+20,ag,b,r,-1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if d!=0{goto q
}
d:return
g:y=3
Fn11502(m,y,y)
a=m.M
T=m.ExcPending
if T==0{e=1
f=x
g=x
h=0
goto b
}
a:return
e:t=l0- -64
aa= *_i32(a,uint32(s)+20)
ab=int32(*_u8(a,uint32(l0)+72))
if ab==6{goto r
}
E=2
F=Fn11520(m,t,E)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if F!=0{u=F
goto f
}
e=9
f=t
g=E
h=4
goto b
h:V= *(*int32)(unsafe.Add(a,_consts[37]))
s= *_i32(a,uint32(z))
W= *_i32(a,uint32(s)+16)
if V==W{goto e
}
X= *(*int32)(unsafe.Add(a,_consts[38]))
Y= *_i32(a,uint32(s)+16)
if X==Y{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto i
j:C=A
goto k
l:D=0
goto m
f:G=l0+80
ae=int32(*_u8(a,uint32(l0)+88))
if ae==7{goto n
}
e=9
f=G
g=3
h=6
goto b
r:ac= *_i32(a,uint32(t))
u=ac
goto f
o:aj= *_i32(a,uint32(j)+8)
I=aj<<2&16
J=32-I
l=i
c=H
K=k& -2
s:L=c+8
ak=int32(*_u8(a,uint32(L)))
if ak!=0{goto t
}
n=l
u:v=c+(0-I)
O=v+40
am=int32(*_u8(a,uint32(O)))
if am!=0{goto v
}
o=n
w:P=c+J+J
Q=K-2
if Q!=0{l=o
c=P
K=Q
goto s
}
if k&1==0{r=o
goto c
}
p=o
q=P
goto p
t:ay= *_i64(a,uint32(c))
N=b+l<<4
al= *_i32(a,uint32(L))
*_i32(a,uint32(N)+8)=al
*_i64(a,uint32(N))=ay
n=l+1
goto u
v:an= *_i32(a,uint32(v+32))
ao= *_i32(a,uint32(v+36))
w=b+n<<4
ap= *_i32(a,uint32(O))
*_i32(a,uint32(w)+8)=ap
*_i32(a,uint32(w)+4)=ao
*_i32(a,uint32(w))=an
o=n+1
goto w
q:au= *_i32(a,uint32(d)+16)
av=Fn11217(m,aa,d+20,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
aA=int64(*_u32(a,uint32(d)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aA
Fn11415(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
goto d
}
func Fn9190(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,D,b,s,t,E,j,F,G,u,v,H,g,w,x,y int32
var z,A,I,k,l,n,o,J,h,e,c,p,q,i,B,d int32
var K,L,N,f,O,C,P int32
var Q,R,S,T,U,V,W,X,Y,Z int64
r=0
D=m.G0
b=D-112
m.G0=b
s= *_i32(a,uint32(l0)+28)
if uint32(s-3)<=4294967293{goto g
}
j=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto h
}
u=1
v=Fn11520(m,j,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if v!=0{g=v
goto c
}
k=9
l=4
n=j
o=u
d:Fn11503(m,k,o,0,l,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e:m.G0=b+112
return
b: *_i32(a,uint32(b)+36)= -1009589776
*_i64(a,uint32(b)+28)=1167088121787636990
*_i64(a,uint32(b)+20)= -1167088121787636991
e= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+44)=int32(uint32(e)>>29)
*_i32(a,uint32(b)+40)=e<<3
c=g+20
if uint32(e)<64{i=w
goto f
}
Q= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+104)=Q
R= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+96)=R
S= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+88)=S
T= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+80)=T
U= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+72)=U
V= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+64)=V
W= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+56)=W
X= *_i64(a,uint32(c))
*_i64(a,uint32(b)+48)=X
Fn9191(m,b+20,b+48)
a=m.M
if uint32(e)<128{i=64
goto f
}
p=127
i:Fn9191(m,b+20,p+g-43)
a=m.M
q=p- -64
if uint32(q)<uint32(e){p=q
goto i
}
i=q-63
f:B=e-i
if B!=0{goto j
}
k:Fn9192(m,b,b+20)
a=m.M
if h!=0{goto l
}
f=Fn11441(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(f)+16)=40
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
C=20
Fn13774(m,f+C,b,C)
a=m.M
P=0
*_u8(a,uint32(f+60))=uint8(P)
goto e
m:h=base.B2i32(A!=0)
goto b
n:h=0
goto b
g:t=1
Fn11502(m,t,2)
a=m.M
E=m.ExcPending
if E==0{k=t
l=0
n=r
o=r
goto d
}
a:return
c:w=0
if s==1{h=w
goto b
}
x=int32(*_u8(a,uint32(l0)+72))
if x==3{h=1
goto b
}
y=2
if x==y{goto n
}
z=l0- -64
A=Fn11523(m,z,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if A!=2{goto m
}
k=9
l=y
n=z
o=2
goto d
h:G= *_i32(a,uint32(j))
g=G
goto c
j:base.MemoryCopy(m,b+48,c+i,B)
goto k
l:d=Fn11439(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+16)=20
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
L=0
*_u8(a,uint32(d)+40)=uint8(L)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
Y= *_i64(a,uint32(b))
*_i64(a,uint32(d)+20)=Y
Z= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+28)=Z
N= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+36)=N
goto e
}
func Fn9192(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,r,e,c,s,d,t,u,h,v,w,i,f,x,j int32
var y,z,n,A,k,B,o,F,l,p,q,C,D,G,H,I int32
var g,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af int32
E=m.G0
b=E-16
m.G0=b
r=56
e= *_i32(a,uint32(l1)+20)
c=int32(uint32(e)>>3)&63
if uint32(c)<uint32(r){s=r
}else{s=120
}
d=s-c
t=d<<3
u=t+e
*_i32(a,uint32(l1)+20)=u
h= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=h+int32(uint32(d)>>29)+base.B2i32(uint32(u)<uint32(t))
v=16
w= -16711936
i=8
*_i32(a,uint32(b)+12)=int32(uint32((e^base.I32_rotr(e,v))&w)>>(uint(i)%32))^base.I32_rotr(e,i)
*_i32(a,uint32(b)+8)=int32(uint32((h^base.I32_rotr(h,v))&w)>>(uint(i)%32))^base.I32_rotr(h,i)
f=64-c
if uint32(f)<=uint32(d){x=l1+28
if f!=0{base.MemoryCopy(m,x+c,int32(23614416),f)
}else{}
Fn9191(m,l1,x)
a=m.M
if uint32(c^127)<uint32(d){j=f
for{Fn9191(m,l1,j+23614416)
a=m.M
y=j- -64
if uint32(j+127)<uint32(d){j=y
continue
}
break
break
}
z=y
}else{z=f
}
n=z
A=0
}else{n=0
A=c
}
k=l1+28
B=d-n
if B!=0{base.MemoryCopy(m,A+k,n+23614416,B)
}else{}
o= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=o- -64
F= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=F+base.B2i32(4294967231<uint32(o))
l=int32(uint32(o)>>3)&63
if 56<=uint32(l){p=64-l
if p!=0{base.MemoryCopy(m,l+k,b+8,p)
}else{}
Fn9191(m,l1,k)
a=m.M
q=p
C=0
}else{q=0
C=l
}
D=8-q
if D!=0{base.MemoryCopy(m,C+k,b+8+q,D)
}else{}
G=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0))=uint8(G)
H=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(H)
I= *_i32(a,uint32(l1))
g=8
J=int32(uint32(I)>>(uint(g)%32))
*_u8(a,uint32(l0)+2)=uint8(J)
K= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(K)
L=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+4)=uint8(L)
N=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+5)=uint8(N)
O= *_i32(a,uint32(l1)+4)
P=int32(uint32(O)>>(uint(g)%32))
*_u8(a,uint32(l0)+6)=uint8(P)
Q= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+7)=uint8(Q)
R=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+8)=uint8(R)
S=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+9)=uint8(S)
T= *_i32(a,uint32(l1)+8)
U=int32(uint32(T)>>(uint(g)%32))
*_u8(a,uint32(l0)+10)=uint8(U)
V= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+11)=uint8(V)
W=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+12)=uint8(W)
X=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+13)=uint8(X)
Y= *_i32(a,uint32(l1)+12)
Z=int32(uint32(Y)>>(uint(g)%32))
*_u8(a,uint32(l0)+14)=uint8(Z)
aa= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+15)=uint8(aa)
ab=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+16)=uint8(ab)
ac=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+17)=uint8(ac)
ad= *_i32(a,uint32(l1)+16)
ae=int32(uint32(ad)>>(uint(g)%32))
*_u8(a,uint32(l0)+18)=uint8(ae)
af= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+19)=uint8(af)
base.MemoryFill(m,l1,int32(0),int32(92))
m.G0=b+16
return
}
func Fn9335(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,T,o,U,V,C,D,W,c,p,E,F,G,H int32
var X,q,r,s,t,Y,h,n,u,I,e,v,J,Z,K,aa int32
var L,N,i,O,ab,ac,w,f,ad,d,b,P,ae,af,ag,j int32
var ah,x,y,ai,aj,ak,g,k,l,Q,R,S,al int32
z=0
A= *_i32(a,uint32(l0)+28)
if uint32(A-3)<=4294967293{goto h
}
o=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==6{goto i
}
C=1
D=Fn11520(m,o,C)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if D!=0{c=D
goto d
}
q=9
r=o
s=4
t=C
e:Fn11503(m,q,t,0,s,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
b:n= *_i32(a,uint32(c)+16)
if n!=0{goto j
}
k: *_i32(a,uint32(l1))=c
ab=int32(*_u8(a,uint32(c)+4))
if ab&64!=0{goto l
}
ac= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ac+1
*_i32(a,uint32(l1)+8)=262
return
m:h=base.B2i32(H!=0)
goto b
n:h=0
goto b
h:B=1
Fn11502(m,B,2)
a=m.M
T=m.ExcPending
if T==0{q=B
r=z
s=0
t=z
goto e
}
a:return
d:p=1
if A==p{h=p
goto b
}
E=int32(*_u8(a,uint32(l0)+72))
if E==3{h=p
goto b
}
F=2
if E==F{goto n
}
G=l0- -64
H=Fn11523(m,G,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if H!=2{goto m
}
q=9
r=G
s=F
t=2
goto e
i:V= *_i32(a,uint32(o))
c=V
goto d
o:if h!=0{goto p
}
w=4
q:f=Fn11476(m,i,w,(n+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if f!=0{goto r
}
s:return
j:u=c+20
I=u+n
e=u
v=0
t:J=10
Z=int32(*_u8(a,uint32(e)))
switch Z-J{case 0:goto u
default:N=e
i=v
case 3:K=J
goto f
}
v:O=N+1
if uint32(O)<uint32(I){e=O
v=i
goto t
}
if i!=0{goto o
}
goto k
f:aa=int32(*_u8(a,uint32(e)+1))
if aa==K{goto w
}
L=e
x:N=L
i=v+1
goto v
u:K=13
goto f
w:L=e+1
goto x
l: *_i32(a,uint32(l1)+8)=6
return
p:w=6
goto q
r: *_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(f)+16)=w*i+n
d=f+20
b=u
y:P=int32(*_u8(a,uint32(b)))
switch P-10{case 0,3:goto z
default:g=d
k=b
l=P
}
c: *_u8(a,uint32(g))=uint8(l)
Q=1
R=g+Q
S=k+Q
if uint32(S)<uint32(I){d=R
b=S
goto y
}
al=0
*_u8(a,uint32(R))=uint8(al)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
goto s
z:ae=114
*_u8(a,uint32(d)+2)=uint8(ae)
af=25148
*_u16(a,uint32(d))=uint16(af)
if h!=0{goto A
}
j=d+3
B:ah=62
*_u8(a,uint32(j))=uint8(ah)
x=j+1
y=int32(*_u8(a,uint32(b)))
switch y-10{case 0:goto C
default:g=x
k=b
l=y
goto c
case 3:goto D
}
A:ag=12064
*_u16(a,uint32(d)+3)=uint16(ag)
j=d+5
goto B
g: *_u8(a,uint32(j)+1)=uint8(y)
ak=int32(*_u8(a,uint32(b)+1))
g=j+2
k=b+1
l=ak
goto c
C:aj=int32(*_u8(a,uint32(b)+1))
if aj==13{goto g
}
g=x
k=b
l=10
goto c
D:ai=int32(*_u8(a,uint32(b)+1))
if ai==10{goto g
}
g=x
k=b
l=13
goto c
}
func Fn9662(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,W,d,l,X,f,Y,g,r,c,Z,h,aa,s,ab,n int32
var o,t,u,v,i,w,j,x,ac,y,z,ad,ae,af,A,B int32
var p,k,b,C,ag,ah,D,E,ai,aj,F,G,ak,al,H,I int32
var am,an,J,K,ao,ap,L,N,aq,ar,O,P,as,at,Q,R int32
var au,av,S,aw,ax,T,U,ay,az,e,aA,aB,aC,aD,aE,aF int32
var V int32
_=aE
q=0
W=m.G0
d=W-16
m.G0=d
l= *_i32(a,uint32(l0)+28)
if 3<=uint32(l){goto g
}
if l==0{goto h
}
g=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==8{goto i
}
y=r
j:if y&255==1{A=q
goto e
}
z= *(*int32)(unsafe.Add(a,_consts[47]))
if z==0{goto k
}
ae= *_i32(a,uint32(z)+4)
Fn11503(m,4,1,ae+20,0,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=d+16
return
g:Fn11502(m,0,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
Y=m.ExcPending
if Y==0{goto b
}
a:return
f:b= *_i32(a,uint32(l0)+16)
C=b+32
ag=int32(*_u8(a,uint32(b)+40))
if ag==10{goto l
}
D=C
m:E=b+48
ai=int32(*_u8(a,uint32(b)+56))
if ai==10{goto n
}
F=E
o:G=b- -64
ak=int32(*_u8(a,uint32(b)+72))
if ak==10{goto p
}
H=G
q:I=b+80
am=int32(*_u8(a,uint32(b)+88))
if am==10{goto r
}
J=I
s:K=b+96
ao=int32(*_u8(a,uint32(b)+104))
if ao==10{goto t
}
L=K
u:N=b+112
aq=int32(*_u8(a,uint32(b)+120))
if aq==10{goto v
}
O=N
w:P=b+128
as=int32(*_u8(a,uint32(b)+136))
if as==10{goto x
}
Q=P
y:R=b+144
au=int32(*_u8(a,uint32(b)+152))
if au==10{goto z
}
S=R
A:if p!=0{goto B
}
T=0
C:U=Fn9703(m,T,D,F,H,J,L,O,Q,S,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if U==0{goto D
}
aD= *(*int32)(unsafe.Add(a,_consts[47]))
aE=Fn11547(m,l1,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
V= *_i32(a,uint32(l1))
*_i32(a,uint32(V-4))=U
*_i32(a,uint32(V-8))=23633284
goto b
h:p=q
k=0
goto f
e:if l==2{goto E
}
B=0
F:p=A
k=B
goto f
c:A=g
goto e
i:c= *(*int32)(unsafe.Add(a,_consts[47]))
if c==0{goto c
}
Z= *_i32(a,uint32(g))
h= *_i32(a,uint32(Z)+16)
if h==c{goto c
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto G
}
v=h
H:i= *_i32(a,uint32(v)+8)
w=base.B2i32(i==c)
if i==c{j=w
goto d
}
if i!=0{v=i
goto H
}
j=w
d:x=j
I:if x!=0{goto c
}
ac=int32(*_u8(a,uint32(l0)+56))
y=ac
goto j
G:s= *_i32(a,uint32(h)+312)
if s==0{goto J
}
ab= *_i32(a,uint32(h)+328)
n=ab
o=s-1
K:t= *_i32(a,uint32(n))
u=base.B2i32(t==c)
if t==c{j=u
goto d
}
if o!=0{n=n+4
o=o-1
goto K
}
j=u
goto d
J:x=0
goto I
k:Fn11503(m,9,1,0,19,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
E:B=l0- -64
goto F
l:ah= *_i32(a,uint32(C))
D=ah+8
goto m
n:aj= *_i32(a,uint32(E))
F=aj+8
goto o
p:al= *_i32(a,uint32(G))
H=al+8
goto q
r:an= *_i32(a,uint32(I))
J=an+8
goto s
t:ap= *_i32(a,uint32(K))
L=ap+8
goto u
v:ar= *_i32(a,uint32(N))
O=ar+8
goto w
x:at= *_i32(a,uint32(P))
Q=at+8
goto y
z:av= *_i32(a,uint32(R))
S=av+8
goto A
B:aw= *_i32(a,uint32(p))
ax= *_i32(a,uint32(aw-4))
T=ax
goto C
D: *_i32(a,uint32(d)+8)=7
*_i32(a,uint32(d))=23707240
if k==0{goto L
}
e= *_i32(a,uint32(k))
aA= *_i32(a,uint32(e)+24)
if aA!=0{goto M
}
Fn13804(m,e+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(e)+16)=7
*_i32(a,uint32(e)+8)=23707240
goto b
L:Fn13803(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
M:Fn11613(m,e,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
goto b
}
func Fn9929(m*base.Module){a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,c,A,d,B,e,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,f,T,U,V,g,h,W,X int32
_,_,_,_=l,o,q,s
i=m.G0
b=i-160
m.G0=b
Fn9005(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[48]))
if k==0{goto b
}
s=Fn10962(m,8783862,325)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c: *_i32(a,uint32(b)+148)=8438485
*_i32(a,uint32(b)+144)=8743810
Fn9007(m,2,b+144)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[48]))
if v==0{goto d
}
Fn9004(m,9725474,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e:Fn9008(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn9005(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[49]))
A= *(*int32)(unsafe.Add(a,_consts[48]))
if A==0{goto f
}
if c!=0{goto g
}
e=9527513
h:Fn9019(m,2,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i:D= *(*int32)(unsafe.Add(a,_consts[48]))
if D==0{goto j
}
*_i32(a,uint32(b)+116)=9065914
*_i32(a,uint32(b)+112)=8910180
Fn9006(m,2,b+112)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k:Fn9930(m,8554613,1,8690115)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn9930(m,8965902,2,8965888)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn9930(m,8543122,8,8724407)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn9930(m,8663127,16,8663118)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn9930(m,8667924,4,8889246)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn9930(m,8859572,32,8993585)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn9008(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn9005(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn9019(m,2,8587818)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+84)=9524246
*_i32(a,uint32(b)+80)=8467503
Fn9007(m,2,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+68)=8929447
*_i32(a,uint32(b)+64)=8987741
Fn9007(m,2,b- -64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+48)=8987737
S= *(*int32)(unsafe.Add(a,_consts[50]))
if S!=0{goto l
}
f=8953219
m: *_i32(a,uint32(b)+52)=f
Fn9007(m,2,b+48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+36)=8699616
*_i32(a,uint32(b)+32)=8466222
Fn9007(m,2,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+20)=8699616
*_i32(a,uint32(b)+16)=8466261
Fn9007(m,2,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b))=8401673
g= *(*int32)(unsafe.Add(a,_consts[51]))
if g!=0{goto n
}
h=9066676
o: *_i32(a,uint32(b)+4)=h
Fn9007(m,2,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn9008(m)
a=m.M
X=m.ExcPending
if X==0{m.G0=b+160
return
}
a:return
b:l=Fn10962(m,9358203,30)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn10962(m,9339159,2609)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn10962(m,9782698,11)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d: *_i32(a,uint32(b)+128)=9342883
Fn9004(m,9779594,b+128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:if c!=0{goto p
}
d=9527460
q:Fn9019(m,3,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto i
p:d=9529692
goto q
g:e=9529750
goto h
j: *_i32(a,uint32(b)+104)=8600595
*_i32(a,uint32(b)+100)=9065914
*_i32(a,uint32(b)+96)=8910180
Fn9006(m,3,b+96)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto k
l:f=8954454
goto m
n:h=g
goto o
}
func Fn10315(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,D,E,F,G,H,I,b,q,r,d,J,K,s,L,n int32
var N,t,o,O,P,Q,R,S,T,U,V,j,W,c,X,Y int32
var Z,aa,u,p,v,w,x,ab,y,ac,k,ad,ae,e,z,af int32
var l,ag,f,i,g,ah,ai,A,aj,B,C,ak,al,am,an int32
_=Z
h=0
D=m.G0
E=m.G4
if D-E<65536{goto k
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+28)
if G!=0{goto l
}
I= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(I-16))
if b==0{goto d
}
if b==0{e=h
goto b
}
q= *_i32(a,uint32(b)+64)
if q==0{e=h
goto b
}
r= *_i32(a,uint32(b)+68)
if r!=0{goto m
}
d=q
n:J= *_i32(a,uint32(d)+4)
switch J-1{case 0:goto o
default:e=h
case 2,3:goto e
}
b:f=e
f:if f==0{goto d
}
i=Fn37997(m,f)
a=m.M
g=Fn11476(m,i,1,24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto p
}
*_i32(a,uint32(g)+16)=i
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
A=g+20
if i!=0{goto q
}
r:aj=0
*_u8(a,uint32(i+A))=uint8(aj)
B=g
C=262
s: *_i32(a,uint32(l1))=B
*_i32(a,uint32(l1)+8)=C
ak= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[ak].(func(*base.Module,int32))(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g:an=m.G0
m.G0=an+32
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn11501(m)
a=m.M
H=m.ExcPending
if H==0{goto g
}
a:return
d: *_i32(a,uint32(l1)+8)=6
am= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l1))=am
goto g
t:z= *_i32(a,uint32(b)+20)
if z!=0{goto u
}
l=0
Fn15147(m,l,l,l,1,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v: *_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
f=0
goto f
e:j=Fn15070(m,50)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if j==0{goto t
}
c=d
h:X= *_i32(a,uint32(c)+4)
switch X-1{case 0:goto w
default:case 2,3:goto x
}
i:if c!=d{goto y
}
z:x=Fn15072(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if x==0{goto A
}
B:Fn15073(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=x
goto b
o:K= *_i32(a,uint32(b)+20)
if K==0{e=h
goto b
}
C:s= *_i32(a,uint32(b)+20)
L= *_i32(a,uint32(s)+212)
if 1<L{goto c
}
n= *_i32(a,uint32(b)+64)
if n==0{goto j
}
N= *_i32(a,uint32(n)+24)
if N!=0{goto c
}
t=n
D:o= *_i32(a,uint32(t)+20)
if o==0{goto j
}
O= *_i32(a,uint32(o)+24)
if O==0{t=o
goto D
}
c:V= *_i32(a,uint32(d)+12)
if V==0{e=h
goto b
}
goto e
m:d=r
goto n
j:P= *_i32(a,uint32(s)+56)
Q= *_i32(a,uint32(b)+72)
if P<Q{goto c
}
R= *_i32(a,uint32(b))
if R==3{goto c
}
S=Fn15695(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<0{goto E
}
U= *_i32(a,uint32(b))
if U!=3{goto C
}
goto c
E: *_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
f=0
goto f
w:u= *_i32(a,uint32(c)+12)
if u!=0{c=u
goto h
}
goto i
x:Y= *_i32(a,uint32(c)+40)
Z=Fn15084(m,j,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto i
y:p=c
F:v= *_i32(a,uint32(p)+24)
if v!=0{c=v
goto h
}
w= *_i32(a,uint32(p)+20)
if w!=d{p=w
goto F
}
goto z
A:y= *_i32(a,uint32(b)+20)
if y!=0{goto G
}
k=0
Fn15147(m,k,k,k,1,k)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
H: *_i32(a,uint32(b)+16)=6
*_i32(a,uint32(b))=2
goto B
G:Fn15273(m,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto H
u:Fn15273(m,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto v
p:ai= *(*int32)(unsafe.Add(a,_consts[53]))
B=ai
C=6
goto s
q:base.MemoryCopy(m,A,f,i)
goto r
}
func Fn10859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,c,D,E,F,G,g,H,I,i,p,d,q,r,j,k int32
var J,s,K,L,b,N,O,P,Q,R,S,T,U,V,W,t int32
var u,l,X,Y,v,Z,aa,n,w,o,x,e,f,y,ab,ac int32
var ad,ae,af,ag,ah,ai,z,A,B,aj,h int32
var ak,al,am,an int64
C=m.G0
c=C-16
m.G0=c
D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(D)+56)
F=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,c+12,4,l3,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==1{h=1
goto c
}
g=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(l2)+4)=uint8(g)
H=int32(*_u16(a,uint32(c)+12))
I=int32(*_u8(a,uint32(c)+14))
i=H|I<<16
*_i32(a,uint32(l2))=i
p=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if p!=1{goto d
}
d= *(*int32)(unsafe.Add(a,_consts[55]))
if d==0{goto d
}
q= *_i32(a,uint32(d))
if q!=4{goto g
}
h:al= *_i64(a,uint32(d)+32)
*_i64(a,uint32(d)+32)=al+1
d:if l3==0{goto e
}
if p==0{goto e
}
r= *_i32(a,uint32(l3))
if r!=4{goto i
}
j:an= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(l3)+32)=an+1
e:j= *_i32(a,uint32(l0)+8)
k=int32(*_u8(a,uint32(j)+24))
J=int32(*_u8(a,uint32(j)+4))
if J!=0{goto k
}
if k&255!=g{goto l
}
s=g
m:K=s+1
*_u8(a,uint32(j)+24)=uint8(K)
h=0
c:m.G0=c+16
return h
a:return 0
g:ak= *_i64(a,uint32(d)+40)
*_i64(a,uint32(d)+40)=ak+4
if q==3{goto d
}
goto h
i:am= *_i64(a,uint32(l3)+40)
*_i64(a,uint32(l3)+40)=am+4
if r==3{goto e
}
goto j
l:if i!=0{goto n
}
z=k
A=g
B=0
o: *_i32(a,uint32(c)+8)=B
*_i32(a,uint32(c)+4)=A
*_i32(a,uint32(c))=z&255
Fn13870(m,2,8439238,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
h=1
goto c
k:s=k
goto m
n:L= *(*int32)(unsafe.Add(a,_consts[56]))
b=m.T0[L].(func(*base.Module,int32)int32)(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l2))
P= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(P)+56)
R=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,O,l3,l4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto f
}
T=int32(*_u8(a,uint32(b)))
if T!=255{goto f
}
*_i32(a,uint32(l4)+520)=2000
U= *_i32(a,uint32(l2))
V= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(l4)+513)=V
W=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
*_u8(a,uint32(l4)+517)=uint8(W)
t=1
u=0
l=U-t
if uint32(l)<3{f=u
goto b
}
X=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l4)+520)=X
Y=int32(*_u8(a,uint32(b)+3))
if Y!=35{goto p
}
if uint32(l)<8{f=u
goto b
}
v=l4+513
Z=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(v)+4)=uint8(Z)
aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(v))=aa
n=b+9
q:w=0
o=b+1-n+l
if o==w{f=w
goto b
}
x=512
if x<=o{goto r
}
e=o
s:if e==0{f=e
goto b
}
base.MemoryCopy(m,l4,n,e)
f=e
b:y=0
*_u8(a,uint32(l4)+518)=uint8(y)
*_u8(a,uint32(f+l4))=uint8(y)
ab= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ab].(func(*base.Module,int32))(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=t
goto c
f:ad= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ad].(func(*base.Module,int32))(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l2)+4))
ag= *_i32(a,uint32(l0)+8)
ah=int32(*_u8(a,uint32(ag)+24))
ai= *_i32(a,uint32(l2))
z=ah
A=af
B=ai
goto o
p:n=b+3
goto q
r:e=x
goto s
}
func Fn11277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,b,h,l,u,n,v,c,w,o,x,i,y,z,e,f int32
var A,p,B,d,C,D,E,F,G,H,I,J,q,K,L,N int32
var O,P,Q,R,S,T,g,U,j,V,r,W,X,Y,Z,aa int32
var ab,ac,s,ad,ae,af,ag,ah,k int32
var ai int64
t=m.G0
b=t-80
m.G0=b
h= *_i32(a,uint32(l0)+4)
l= *(*int32)(unsafe.Add(a,_consts[60]))
if l==0{goto c
}
u=Fn37990(m,l1,l)
a=m.M
if u!=0{goto c
}
n=0
Fn11194(m,l0,l5,l3,38,9034971,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=n
d:m.G0=b+80
return k
c: *(*int32)(unsafe.Add(a,_consts[60]))=l1
c=Fn11436(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c))=h
o= *_i32(a,uint32(h)+16)
x= *_i32(a,uint32(o))
*_i32(a,uint32(o))=x+1
i=c+8
Fn11274(m,h,l5,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(c)+16))
if z==0{goto b
}
e=Fn37997(m,l1)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if e!=0{goto f
}
g:B=0
*_u8(a,uint32(e+p))=uint8(B)
*_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l3)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=f
d=Fn11437(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d)+16)=11
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
D=0
*_u8(a,uint32(d)+31)=uint8(D)
ai= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(d)+20)=ai
E= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(d)+27)=E
F= *_i32(a,uint32(i))
G=Fn12025(m,F,d,b- -64,2,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(d)+4))
if I&64!=0{goto e
}
J= *_i32(a,uint32(d))
q=J-1
*_i32(a,uint32(d))=q
if q!=0{goto e
}
Fn11415(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:Fn13803(m,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if G== -1{goto h
}
R=int32(*_u8(a,uint32(b)+72))
if R==0{goto b
}
S=Fn13668(m,b- -64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto i
}
Y= *_i32(a,uint32(c))
Z= *_i32(a,uint32(Y)+12)
aa= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(b)+16)=aa+20
Fn11194(m,l0,l5,l3,78,9061498,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:s=0
*(*int32)(unsafe.Add(a,_consts[60]))=s
Fn13803(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(ae)+16)
Fn13499(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11415(m,c)
a=m.M
ah=m.ExcPending
if ah==0{k=s
goto d
}
a:return 0
f:base.MemoryCopy(m,p,l1,e)
goto g
h:N= *_i32(a,uint32(c))
O= *_i32(a,uint32(N)+12)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b))=P+20
Fn11194(m,l0,l5,l3,39,9035218,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:g=Fn11205(m,23673584,c,0,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j= *_i32(a,uint32(c)+8)
V= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(c)+16)
*_i32(a,uint32(g)+72)=r
*_i32(a,uint32(g)+68)=V
*_i32(a,uint32(g)+64)=j
if r&65280!=0{goto j
}
k:Fn13803(m,b- -64)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=0
k=g
goto d
j:W= *_i32(a,uint32(j))
*_i32(a,uint32(j))=W+1
goto k
}
func Fn11878(m*base.Module,l0 int32){a:=m.M
var u,i,v,w,b,e,x,y,z,A,B,j,C,k,D,E int32
var l,g,F,n,c,f,G,H,I,J,K,o,L,N,d,h int32
var O,P,Q,p,R,S,T,U,V,q,W,X,r,Y,s,Z int32
var t,aa,ab int32
_,_,_,_=D,L,R,W
u=int32(*_u8(a,uint32(l0)))
switch u-1{case 0:goto i
case 1:goto j
default:case 3:goto k
}
a:return
i:Y=int32(*_u8(a,uint32(l0)+17))
if Y==0{goto a
}
s= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(s))
t=Z-1
*_i32(a,uint32(s))=t
if t!=0{goto a
}
aa= *_i32(a,uint32(l0)+8)
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto a
k:l= *(*int32)(unsafe.Add(a,_consts[63]))
g= *_i32(a,uint32(l)+68)
F= *_i32(a,uint32(l)+64)
n=28
c=g+F*n-n
l:f=int32(*_u8(a,uint32(c+24)))
if f==58{goto e
}
if f==137{goto e
}
if f!=103{goto m
}
e:c=c-28
goto l
j:i= *(*int32)(unsafe.Add(a,_consts[63]))
v= *_i32(a,uint32(i)+64)
w= *_i32(a,uint32(i)+68)
b=v*28+w-16
n:e=int32(*_u8(a,uint32(b+12)))
if base.B2i32(e!=137)&base.B2i32(e!=58)==0{goto o
}
x=int32(*_u8(a,uint32(b+15)))
if x!=2{goto d
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(l0)+8)
if y!=z{goto d
}
switch e-14{case 0,38:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,24,25,28,29,30,31,32,33,34,35,36,37:goto f
case 22,23,26,27:goto p
default:}
if 2<=uint32(e-134){goto f
}
p: *_i32(a,uint32(b))= -1
A=0
*_u8(a,uint32(b+15))=uint8(A)
B=e-2
*_u8(a,uint32(b+12))=uint8(B)
return
o:b=b-28
goto n
d:k=0
D=Fn11847(m,k,70,l0,k)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
f:switch e-22{case 0,1,2,3,4,5,6,7,12,13,16,17,38,51,107,108,109,110,111,138,144:j=1
goto q
default:}
j=0
q:if j==0{goto d
}
*_i32(a,uint32(b))= -1
C=0
*_u8(a,uint32(b+15))=uint8(C)
return
b:return
m:G=int32(*_u8(a,uint32(c+27)))
if G!=4{goto g
}
H= *_i32(a,uint32(c+12))
I= *_i32(a,uint32(l0)+8)
if H!=I{goto g
}
if f==184{goto r
}
if f&252==204{goto s
}
t: *_i32(a,uint32(c+12))= -1
K=0
*_u8(a,uint32(c+27))=uint8(K)
return
g:if uint32(c)<uint32(g){goto a
}
d=c
u:h=int32(*_u8(a,uint32(d+24)))
switch h-98{case 0,3:goto v
case 1,2:goto c
default:}
if h!=155{goto c
}
v:O=int32(*_u8(a,uint32(d+25)))
if O!=4{goto c
}
P= *_i32(a,uint32(d+4))
Q= *_i32(a,uint32(l0)+8)
if P!=Q{goto c
}
p=0
R=Fn11847(m,p,70,l0,p)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
return
s:o=0
L=Fn11847(m,o,70,l0,o)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
return
r:J=0
*_u8(a,uint32(c+24))=uint8(J)
goto t
c:T=int32(*_u8(a,uint32(d+27)))
if T!=4{goto h
}
U= *_i32(a,uint32(d+12))
V= *_i32(a,uint32(l0)+8)
if U!=V{goto h
}
if h!=68{goto a
}
q=0
W=Fn11847(m,q,70,l0,q)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
return
h:r=d-28
if uint32(g)<=uint32(r){d=r
goto u
}
goto a
goto a
}
func Fn11908(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,O,P,b,Q,s,c,d,i,t,u,v,j,R,w,S int32
var T,U,x,y,V,W,g,X,Y,Z,k,l,z,A,e,f int32
var n,B,C,D,o,aa,E,ab,ac,ad,F,G,ae,af,h,ag int32
var ah,ai,p,q,H,I,r,J,aj,ak,al,K,am,an,L int32
var ao,ap int64
_=ak
N=l1
O=0
P=m.G0
b=P-32
m.G0=b
*_i32(a,uint32(b)+12)= -1
*_u16(a,uint32(b)+30)=uint16(O)
*_i64(a,uint32(b)+16)=4294967295
*_u8(a,uint32(b)+28)=uint8(N)
Q= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+24)=Q
s=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(b)+29)=uint8(s)
if s==1{goto f
}
T= *_i32(a,uint32(l2)+8)
z=T
g: *_i32(a,uint32(b)+8)=z
if l3!=0{goto h
}
i:if l0!=0{goto j
}
k:aj=28088900
ak=Fn13753(m,aj,b+4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[66]))
if K<=0{goto l
}
am= *(*int32)(unsafe.Add(a,_consts[67]))
an= *(*int32)(unsafe.Add(a,_consts[68]))
L=am+an*(K-1)
m:m.G0=b+32
return L
b:y= *_i32(a,uint32(l2)+8)
V=int32(*_u8(a,uint32(l2)+16))
if V!=6{k=y
goto c
}
W= *(*int32)(unsafe.Add(a,_consts[69]))
g=m.T0[W].(func(*base.Module,int32)int32)(m,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l2)+8)=g
Y=int32(*_u8(a,uint32(g)+4))
if Y&64==0{k=g
goto c
}
Z=0
*_u8(a,uint32(l2)+17)=uint8(Z)
k=g
c:ao= *_i64(a,uint32(l2)+12)
l=x+d<<4
*_i32(a,uint32(l)+12)=0
*_i64(a,uint32(l)+4)=ao
*_i32(a,uint32(l))=k
z=d
goto g
n:U= *_i32(a,uint32(c)+124)
x=U
goto b
f:c= *(*int32)(unsafe.Add(a,_consts[63]))
d= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=d+1
i= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(d)<uint32(i){goto n
}
t=i
u=i<<4
o:v=u+256
j=t+16
if uint32(j)<=uint32(d){t=j
u=v
goto o
}
*(*int32)(unsafe.Add(a,_consts[65]))=j
R= *_i32(a,uint32(c)+124)
w=Fn11463(m,R,v)
a=m.M
S=m.ExcPending
if S==0{*_i32(a,uint32(c)+124)=w
x=w
goto b
}
a:return 0
h:A=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(b)+30)=uint8(A)
if A==1{goto p
}
ac= *_i32(a,uint32(l3)+8)
H=ac
q: *_i32(a,uint32(b)+12)=H
goto i
d:G= *_i32(a,uint32(l3)+8)
ae=int32(*_u8(a,uint32(l3)+16))
if ae!=6{p=G
goto e
}
af= *(*int32)(unsafe.Add(a,_consts[69]))
h=m.T0[af].(func(*base.Module,int32)int32)(m,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l3)+8)=h
ah=int32(*_u8(a,uint32(h)+4))
if ah&64==0{p=h
goto e
}
ai=0
*_u8(a,uint32(l3)+17)=uint8(ai)
p=h
e:ap= *_i64(a,uint32(l3)+12)
q=F+f<<4
*_i32(a,uint32(q)+12)=0
*_i64(a,uint32(q)+4)=ap
*_i32(a,uint32(q))=p
H=f
goto q
r:ad= *_i32(a,uint32(e)+124)
F=ad
goto d
p:e= *(*int32)(unsafe.Add(a,_consts[63]))
f= *_i32(a,uint32(e)+116)
*_i32(a,uint32(e)+116)=f+1
n= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(f)<uint32(n){goto r
}
B=n
C=n<<4
s:D=C+256
o=B+16
if uint32(o)<=uint32(f){B=o
C=D
goto s
}
*(*int32)(unsafe.Add(a,_consts[65]))=o
aa= *_i32(a,uint32(e)+124)
E=Fn11463(m,aa,D)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(e)+124)=E
F=E
goto d
j:I= *(*int32)(unsafe.Add(a,_consts[63]))
r= *_i32(a,uint32(I)+44)
*_i32(a,uint32(I)+44)=r+1
J=4
*_u8(a,uint32(l0))=uint8(J)
*_i32(a,uint32(l0)+8)=r
*_u8(a,uint32(b)+31)=uint8(J)
*_i32(a,uint32(b)+16)=r
goto k
l:L=0
goto m
}
func Fn11920(m*base.Module,l0 int32)int32{a:=m.M
var ac,c,d,n,C,D,E,o,ad,F,ae,af,G,ag,e,ah int32
var ai,p,H,I,aj,ak,f,i,q,J,K,L,r,al,N,am int32
var an,O,ao,P,ap,aq,s,Q,t,u,v,j,ar,R,k,w int32
var g,b,as,S,x,y,at,au,T,U,av,aw,h,l,z,V int32
var W,X,A,ax,Y,ay,az,Z,aA,aa,aB,aC,B,ab int32
ac= *_i32(a,uint32(l0)+4)
c= *(*int32)(unsafe.Add(a,_consts[63]))
d= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=d+1
n= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(n)<=uint32(d){goto c
}
af= *_i32(a,uint32(c)+124)
G=af
d:ag= *(*int32)(unsafe.Add(a,_consts[69]))
e=m.T0[ag].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e)+4)
p=G+d<<4
*_i32(a,uint32(p)+12)=0
*_i32(a,uint32(p))=e
if(ai|ac)&64!=0{goto e
}
H=262
f: *_i32(a,uint32(p)+8)=H
I=Fn13712(m,e,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(I)+4)
f= *(*int32)(unsafe.Add(a,_consts[63]))
i= *_i32(a,uint32(f)+116)
*_i32(a,uint32(f)+116)=i+1
q= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(q)<=uint32(i){goto g
}
an= *_i32(a,uint32(f)+124)
O=an
h:ao= *(*int32)(unsafe.Add(a,_consts[69]))
P=m.T0[ao].(func(*base.Module,int32)int32)(m,I)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(P)+4)
s=O+i<<4
*_i32(a,uint32(s)+12)=0
*_i32(a,uint32(s))=P
if(aq|ak)&64!=0{goto i
}
Q=262
j: *_i32(a,uint32(s)+8)=Q
t=e+20
u= *_i32(a,uint32(e)+16)
v=0
if u==v{k=v
goto b
}
j=u
k:ar=int32(*_u8(a,uint32(j+(t-1))))
if 92!=ar{goto l
}
k=t+j-1
b:if k!=0{goto m
}
n:return d
c:C=n
D=n<<4
o:E=D+256
o=C+16
if uint32(o)<=uint32(d){C=o
D=E
goto o
}
*(*int32)(unsafe.Add(a,_consts[65]))=o
ad= *_i32(a,uint32(c)+124)
F=Fn11463(m,ad,E)
a=m.M
ae=m.ExcPending
if ae==0{*_i32(a,uint32(c)+124)=F
G=F
goto d
}
a:return 0
e:H=6
goto f
g:J=q
K=q<<4
p:L=K+256
r=J+16
if uint32(r)<=uint32(i){J=r
K=L
goto p
}
*(*int32)(unsafe.Add(a,_consts[65]))=r
al= *_i32(a,uint32(f)+124)
N=Fn11463(m,al,L)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+124)=N
O=N
goto h
i:Q=6
goto j
l:R=j-1
if R!=0{j=R
goto k
}
k=v
goto b
m:w=k+1
g=t+u-w
b=Fn11462(m,(g+28)&-8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
S=b+20
if g!=0{goto q
}
r:av=0
*_u8(a,uint32(S+g))=uint8(av)
aw= *_i32(a,uint32(b)+4)
h= *(*int32)(unsafe.Add(a,_consts[63]))
l= *_i32(a,uint32(h)+116)
*_i32(a,uint32(h)+116)=l+1
z= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(z)<=uint32(l){goto s
}
az= *_i32(a,uint32(h)+124)
Z=az
t:aA= *(*int32)(unsafe.Add(a,_consts[69]))
aa=m.T0[aA].(func(*base.Module,int32)int32)(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(aa)+4)
B=Z+l<<4
*_i32(a,uint32(B)+12)=0
*_i32(a,uint32(B))=aa
if(aC|aw)&64!=0{goto u
}
ab=262
v: *_i32(a,uint32(B)+8)=ab
goto n
q:x=w
y=S
w:at=int32(*_u8(a,uint32(x)))
au=int32(*_u8(a,uint32(at)+uint32(_consts[18])))
*_u8(a,uint32(y))=uint8(au)
T=1
U=x+T
if uint32(U)<uint32(w+g){x=U
y=y+T
goto w
}
goto r
s:V=z
W=z<<4
x:X=W+256
A=V+16
if uint32(A)<=uint32(l){V=A
W=X
goto x
}
*(*int32)(unsafe.Add(a,_consts[65]))=A
ax= *_i32(a,uint32(h)+124)
Y=Fn11463(m,ax,X)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(h)+124)=Y
Z=Y
goto t
u:ab=6
goto v
}
func Fn11976(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,l,b,n,o,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,c,C,D,h,d,i,E,F,G,H,I,J,K,L int32
var N,e,j,O,P,Q,R,S,T,U,V,f,k,W,X,Y int32
var Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai int64
g=0
l=m.G0
b=l-96
m.G0=b
*_i32(a,uint32(b)+92)=g
*_i32(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=0
*_i64(a,uint32(b)+72)=1
n=1
*_u8(a,uint32(b)+63)=uint8(n)
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(b+28))=p
*_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b+24))=b+36
*_i32(a,uint32(b+20))=b+63
*_i32(a,uint32(b+16))=b- -64
*_i32(a,uint32(b)+12)=b+88
*_i32(a,uint32(b)+8)=b+72
*_i32(a,uint32(b)+4)=b+80
*_i32(a,uint32(b))=b+92
q=Fn11538(m,o,9602969,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+92)
ad= *_i64(a,uint32(b)+80)
t= *_i32(a,uint32(b)+36)
u=Fn11972(m,l0,s,ad,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
*_i32(a,uint32(b)+48)=4
ae= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+40)=ae
w= *(*int32)(unsafe.Add(a,_consts[71]))
x= *_i32(a,uint32(l0)+16)
y= *(*int32)(unsafe.Add(a,_consts[45]))
z= *_i32(a,uint32(y)+116)
Fn11630(m,w,x,z,b+40)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[46]))
if B!=0{goto b
}
c= *_i32(a,uint32(b)+88)
if c!=0{goto c
}
d:N=int32(*_u8(a,uint32(b)+63))
if N==0{goto e
}
V= *_i32(a,uint32(b)+88)
if V==0{goto b
}
*_i32(a,uint32(b)+48)=4
*_i64(a,uint32(b)+40)=0
f= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(f)+16)
W= *_i32(a,uint32(k)+320)
if W!=0{goto f
}
Fn13804(m,f+96)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+48)
*_i32(a,uint32(f)+104)=ac
ai= *_i64(a,uint32(b)+40)
*_i64(a,uint32(f)+96)=ai
b:m.G0=b+96
return
a:return
c: *_i32(a,uint32(b)+40)=c
C=int32(*_u8(a,uint32(c)+4))
if C&64!=0{goto g
}
D= *_i32(a,uint32(c))
*_i32(a,uint32(c))=D+1
h=262
h: *_i32(a,uint32(b)+48)=h
d= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(i)+320)
if E!=0{goto i
}
Fn13804(m,d+80)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+48)
*_i32(a,uint32(d)+88)=K
af= *_i64(a,uint32(b)+40)
*_i64(a,uint32(d)+80)=af
j:L= *(*int32)(unsafe.Add(a,_consts[46]))
if L!=0{goto b
}
goto d
g:h=6
goto h
i:F= *(*int32)(unsafe.Add(a,_consts[45]))
G= *_i32(a,uint32(F))
Fn11630(m,i,d,G,b+40)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13803(m,b+40)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto j
e: *_i32(a,uint32(b)+48)=4
ag= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+40)=ag
e= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(e)+16)
O= *_i32(a,uint32(j)+320)
if O!=0{goto k
}
Fn13804(m,e+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+48)
*_i32(a,uint32(e)+104)=U
ah= *_i64(a,uint32(b)+40)
*_i64(a,uint32(e)+96)=ah
goto b
k:P= *(*int32)(unsafe.Add(a,_consts[45]))
Q= *_i32(a,uint32(P)+4)
Fn11630(m,j,e,Q,b+40)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13803(m,b+40)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
f:X= *(*int32)(unsafe.Add(a,_consts[45]))
Y= *_i32(a,uint32(X)+4)
Fn11630(m,k,f,Y,b+40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn13803(m,b+40)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
goto b
}
func Fn12312(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,P,Q,f,o,p,R,d,q,r,s,S,t,u int32
var T,g,U,V,h,W,X,i,Y,v,Z,w,aa,ab,ac,ad int32
var ae,af,ag,b,x,ah,ai,y,aj,ak,al,z,am,an,c,A int32
var B,C,ao,j,D,ap,e,aq,E,ar,as,k,at,F,au,G int32
var av,aw,ax,l,ay,H,az,I,aA,aB,aC,n,aD,J,aE,K int32
var aF,aG,aH,aI int32
var aJ int64
L=m.G0
N=m.G4
if L-N<65536{goto l
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l1)+32)
Q= *_i32(a,uint32(l1)+4)
f=l0+Q
o=int32(*_u8(a,uint32(f)+8))
if o==12{goto m
}
d=f
q=o
n:r=q&255
if r!=8{goto o
}
t=d
p:u= *_i32(a,uint32(t))
T= *_i32(a,uint32(l1)+8)
g=l0+T
U=int32(*_u8(a,uint32(g)+8))
if U==6{goto q
}
h=Fn13649(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if h!=0{b=h
x=h
goto e
}
X= *_i32(a,uint32(l1)+32)
i=l0+X
Y=int32(*_u8(a,uint32(i)+9))
if Y==0{goto f
}
v= *_i32(a,uint32(i))
Z= *_i32(a,uint32(v))
w=Z-1
*_i32(a,uint32(v))=w
if w!=0{goto f
}
aa= *_i32(a,uint32(i))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:ac=int32(*_u8(a,uint32(l1)+27))
if ac&6==0{goto b
}
ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ad)+8)=0
b:ax= *_i32(a,uint32(l1)+8)
l=l0+ax
ay=int32(*_u8(a,uint32(l)+9))
if ay==0{goto g
}
H= *_i32(a,uint32(l))
az= *_i32(a,uint32(H))
I=az-1
*_i32(a,uint32(H))=I
if I!=0{goto g
}
aA= *_i32(a,uint32(l))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g:aC= *_i32(a,uint32(l1)+4)
n=l0+aC
aD=int32(*_u8(a,uint32(n)+9))
if aD==0{goto h
}
J= *_i32(a,uint32(n))
aE= *_i32(a,uint32(J))
K=aE-1
*_i32(a,uint32(J))=K
if K!=0{goto h
}
aF= *_i32(a,uint32(n))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
h:aH= *_i32(a,uint32(l0))
aI=m.G0
m.G0=aI+32
return aH+56
l:base.Wasm_trap_unreachable()
for{}
c:as= *_i32(a,uint32(l1)+32)
k=l0+as
at=int32(*_u8(a,uint32(k)+9))
if at==0{goto b
}
F= *_i32(a,uint32(k))
au= *_i32(a,uint32(F))
G=au-1
*_i32(a,uint32(F))=G
if G!=0{goto b
}
av= *_i32(a,uint32(k))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
i:A= *_i32(a,uint32(c)+8)
if A&65280==0{e=c
goto j
}
if A&255==10{goto r
}
j=c
s:D= *_i32(a,uint32(j))
ap= *_i32(a,uint32(D))
*_i32(a,uint32(D))=ap+1
e=j
j:aJ= *_i64(a,uint32(e))
aq= *_i32(a,uint32(l1)+12)
E=l0+aq
ar= *_i32(a,uint32(e)+8)
*_i32(a,uint32(E)+8)=ar
*_i64(a,uint32(E))=aJ
goto c
e:ah= *_i32(a,uint32(u)+20)
ai= *_i32(a,uint32(ah)+24)
y=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,u,x,l0+P,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if b==0{goto d
}
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{goto d
}
al= *_i32(a,uint32(b))
z=al-1
*_i32(a,uint32(b))=z
if z!=0{goto d
}
Fn11415(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d:an=int32(*_u8(a,uint32(l1)+27))
if an==0{goto c
}
if y==0{goto c
}
c=y
goto i
k:ae= *_i32(a,uint32(l1)+8)
Fn12307(m,d,l0+ae,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(l1)+27))
if ag==0{goto c
}
c=28089048
goto i
m:p= *_i32(a,uint32(f))
R=int32(*_u8(a,uint32(p)+8))
d=p
q=R
goto n
o:if r!=10{goto k
}
s= *_i32(a,uint32(d))
S=int32(*_u8(a,uint32(s)+16))
if S!=8{goto k
}
t=s+8
goto p
q:V= *_i32(a,uint32(g))
b=0
x=V
goto e
a:return 0
r:B= *_i32(a,uint32(c))
C=B+8
ao=int32(*_u8(a,uint32(B)+17))
if ao==0{e=C
goto j
}
j=C
goto s
}
func Fn12357(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,H,h,I,J,d,f,r,s,t,K,L,b,u int32
var v,N,w,i,x,O,P,j,Q,R,g,S,T,U,V,k int32
var y,W,X,c,l,Y,Z,aa,ab,ac,ad,e,ae,n,af,ag int32
var o,z,ah,ai,aj,ak,al,p,am,A,an,B,ao,ap,aq,q int32
var ar,C,as,D,at,au,av,aw int32
_=ac
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
m.G0=G-32
*_i32(a,uint32(l0))=l1
H= *_i32(a,uint32(l1)+4)
h=l0+H
I=int32(*_u8(a,uint32(h)+8))
if I==12{goto j
}
d=h
k:f= *_i32(a,uint32(l1)+32)
r= *_i32(a,uint32(l1)+8)
s=int32(*_u8(a,uint32(l1)+53))
if s&6!=0{goto l
}
switch s-1{case 0:goto m
default:b=0
case 7:goto n
}
c:u=int32(*_u8(a,uint32(d)+8))
if u!=8{goto o
}
w=d
p:i= *_i32(a,uint32(w))
x= *_i32(a,uint32(r))
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l1)+44)
j=O+P
Q= *_i32(a,uint32(i)+20)
R= *_i32(a,uint32(Q)+36)
g=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,x,2,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if g!=0{goto q
}
Fn12359(m,i,x,j,b,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:ak=int32(*_u8(a,uint32(l1)+53))
if ak&6==0{goto d
}
al= *_i32(a,uint32(l1)+32)
p=l0+al
am=int32(*_u8(a,uint32(p)+9))
if am==0{goto d
}
A= *_i32(a,uint32(p))
an= *_i32(a,uint32(A))
B=an-1
*_i32(a,uint32(A))=B
if B!=0{goto d
}
ao= *_i32(a,uint32(p))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d:aq= *_i32(a,uint32(l1)+4)
q=l0+aq
ar=int32(*_u8(a,uint32(q)+9))
if ar==0{goto e
}
C= *_i32(a,uint32(q))
as= *_i32(a,uint32(C))
D=as-1
*_i32(a,uint32(C))=D
if D!=0{goto e
}
at= *_i32(a,uint32(q))
Fn13802(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e:av= *_i32(a,uint32(l0))
aw=m.G0
m.G0=aw+32
return av+56
i:base.Wasm_trap_unreachable()
for{}
j:J= *_i32(a,uint32(h))
d=J
goto k
l:b=l0+f
goto c
n:t=l0+f
K=int32(*_u8(a,uint32(t)+8))
if K!=0{b=t
goto c
}
Fn12090(m,f,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=28089048
goto c
m:b=f
goto c
a:return 0
f:Fn12307(m,d,r,l1,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
o:if u!=10{goto f
}
v= *_i32(a,uint32(d))
N=int32(*_u8(a,uint32(v)+16))
if N!=8{goto f
}
w=v+8
goto p
q:T=int32(*_u8(a,uint32(g)+8))
switch T-10{case 0:goto r
default:c=g
case 5:goto s
}
t:l= *_i32(a,uint32(j)+8)
if l==0{goto g
}
Y= *_i32(a,uint32(l)+28)
if Y&33554431==0{goto g
}
Fn12358(m,l,c,b,l1,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=c
h:ae=int32(*_u8(a,uint32(l1)+27))
if ae==0{goto b
}
n= *_i32(a,uint32(e))
af= *_i32(a,uint32(e)+4)
ag= *_i32(a,uint32(l1)+12)
o=l0+ag
z= *_i32(a,uint32(e)+8)
*_i32(a,uint32(o)+8)=z
*_i32(a,uint32(o)+4)=af
*_i32(a,uint32(o))=n
if z&65280==0{goto b
}
ah= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ah+1
goto b
r:k= *_i32(a,uint32(g))
y=k+8
W= *_i32(a,uint32(k)+24)
if W==0{c=y
goto t
}
Fn12339(m,k,b,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=y
goto h
s:U=int32(*_u8(a,uint32(l1)+27))
if U==0{goto b
}
V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=1
goto b
g:aa= *_i32(a,uint32(l1)+16)
ab= *_i32(a,uint32(aa<<2)+uint32(_consts[72]))
ac=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,c,c,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=c
goto h
}
func Fn12508(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,f,c,S,w,T,U,d,x,g,o,l,V,p,q,k int32
var y,r,z,A,B,s,W,C,D,E,X,i,Y,Z,aa,ab int32
var F,ac,G,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,j int32
var ap,aq,ar,as,at,au,H,av,I,aw,ax,ay,az,aA,aB,aC int32
var J int32
var K,t,L,u,n,aD,aE,h,N,aF,e,O int64
var b,P,v,Q float64
_,_=ar,aA
R=m.G0
f=R-32
m.G0=f
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
S=int32(*_u8(a,uint32(c)+9))
if S!=0{goto h
}
i:U= *_i32(a,uint32(l1)+8)
d=l0+U
j:x=int32(*_u8(a,uint32(d)+8))
if x!=6{goto k
}
g= *_i32(a,uint32(d))
o=int32(*_i8(a,uint32(g)+20))
if 57<o{j=g
goto c
}
l= *_i32(a,uint32(g)+16)
if o<=47{goto l
}
m:p=g+20
q=f+24
k=0
y=int32(*_u8(a,uint32(p)))
r=base.B2i32(y==45)
z=p+r
K=int64(*_i8(a,uint32(z)))
if base.B2i32(1<uint32(l))&base.B2i32(K==48)!=0{i=k
goto d
}
if 19<l-r{i=k
goto d
}
t=K-48
*_i64(a,uint32(q))=t
if y==45{goto n
}
A=1
o:if l!=A{goto p
}
n=t
q:X=int32(*_u8(a,uint32(p)))
if X==45{goto r
}
if n<0{i=k
goto d
}
s:i=1
d:if i==0{j=g
goto c
}
aD= *_i64(a,uint32(f)+24)
O=aD
t:ay= *_i32(a,uint32(l1)+12)
az= *_i32(a,uint32(l0+ay))
aA=Fn13303(m,az,O,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:aC= *_i32(a,uint32(l0))
J=aC+28
u:m.G0=f+32
return J
h:w= *_i32(a,uint32(c))
T= *_i32(a,uint32(w))
*_i32(a,uint32(w))=T+1
goto i
b: *_i64(a,uint32(f)+24)=e
O=e
goto t
v:Fn12533(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(c)+9))
if au==0{goto e
}
H= *_i32(a,uint32(c))
av= *_i32(a,uint32(H))
I=av-1
*_i32(a,uint32(H))=I
if I!=0{goto e
}
aw= *_i32(a,uint32(c))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto e
c:ap= *_i32(a,uint32(l1)+12)
aq= *_i32(a,uint32(l0+ap))
ar=Fn13286(m,aq,j,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto e
w:Fn12086(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[53]))
j=ao
goto c
x:ak= *_i32(a,uint32(d))
N= *_i64(a,uint32(ak)+8)
*_i64(a,uint32(f)+8)=N
*_i64(a,uint32(f))=N
Fn13870(m,2,9531794,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(d))
aF= *_i64(a,uint32(am)+8)
e=aF
goto b
y:e=1
goto b
z:e=0
goto b
A:b= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto B
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto C
}
h=base.I64_trunc_sat_f64_s(b)
f:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{e=h
goto b
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{e=h
goto b
}
if base.F64_eq(b,base.F64_convert_i64_s(h))!=0{e=h
goto b
}
Fn13652(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=h
goto b
D:Fn13870(m,8192,9081252,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[46]))
if aa!=0{goto E
}
ag= *(*int32)(unsafe.Add(a,_consts[53]))
j=ag
goto c
F:Y= *_i32(a,uint32(d))
d=Y+8
goto j
G:aE= *_i64(a,uint32(d))
e=aE
goto b
k:switch x{case 0:goto w
case 1:goto D
case 2:goto z
case 3:goto y
case 4:goto G
case 5:goto A
default:goto v
case 9:goto x
case 10:goto F
}
l:if o!=45{j=g
goto c
}
V=int32(*_u8(a,uint32(g)+21))
if uint32((V-58)&255)<246{j=g
goto c
}
goto m
n:A=2
goto o
p:B=r^ -1+l
L=t
s=z+1
H:W=int32(*_u8(a,uint32(s)))
C=W-48
if 9<uint32(C&255){i=k
goto d
}
u=L*10+base.I64_extend_i32_u(C)&255
*_i64(a,uint32(q))=u
D=1
E=B-D
if E!=0{B=E
L=u
s=s+D
goto H
}
n=u
goto q
r:if n-1<0{i=k
goto d
}
*_i64(a,uint32(q))=0-n
goto s
a:return 0
E:ab=int32(*_u8(a,uint32(c)+9))
if ab==0{goto g
}
F= *_i32(a,uint32(c))
ac= *_i32(a,uint32(F))
G=ac-1
*_i32(a,uint32(F))=G
if G!=0{goto g
}
ad= *_i32(a,uint32(c))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g:af= *_i32(a,uint32(l0))
J=af
goto u
B:Fn13653(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=0
goto f
C:Fn13653(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
P=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),P)),b)
if base.F64_lt(v,float64(0))!=0{goto I
}
Q=v
J:h=base.I64_trunc_sat_f64_u(Q)
goto f
I:Q=base.F64_add(v,P)
goto J
}
func Fn12566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var af,d,ag,b,ah,ai,aj,ak,al,g,l,am,H,n,I,i int32
var j,J,an,ao,K,o,L,p,e,ap,q,r,aq,N,s,t int32
var u,O,P,Q,v,R,w,x,ar,S,as,at,au,av,aw,f int32
var ax,ay,y,z,az,T,A,B,C,U,V,W,D,X,E,F int32
var aA,Y,aB,aC,aD,aE,c,Z,aa,ab,aF,G,ac,aG,k,aH int32
var ad,aI,h,aJ,aK,aL,aM int32
var ae,aN,aO int64
_=aj
af=m.G0
d=af-32
m.G0=d
*_i32(a,uint32(l0))=l1
ag= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(ag))
ah=int32(*_u8(a,uint32(l1)+16))
if ah&10!=0{goto l
}
ai=int32(*_u8(a,uint32(l0)+26))
if ai&16==0{goto m
}
n:al= *_i32(a,uint32(l0)+36)
g=al
o:l= *_i32(a,uint32(g)+16)
am= *_i32(a,uint32(g)+12)
ae= *_i64(a,uint32(b)+8)
H= *_i32(a,uint32(l+(am|base.I32_wrap_i64(ae))<<2))
if H== -1{goto p
}
n=H+l
I= *_i32(a,uint32(n)+24)
if I==b{p=n
goto f
}
i=n
j=I
q:aN= *_i64(a,uint32(i)+16)
if aN!=ae{goto e
}
if j==0{goto e
}
J= *_i32(a,uint32(j)+16)
an= *_i32(a,uint32(b)+16)
if J!=an{goto e
}
ao=Fn37983(m,j+20,b+20,J)
a=m.M
if ao==0{p=i
goto f
}
e:K= *_i32(a,uint32(i)+12)
if K== -1{goto r
}
o=K+l
L= *_i32(a,uint32(o)+24)
if L!=b{i=o
j=L
goto q
}
p=o
f:e=p
g:if e==0{goto s
}
aw=int32(*_u8(a,uint32(e)+8))
if aw!=12{c=e
goto a
}
f= *_i32(a,uint32(e))
ax=int32(*_u8(a,uint32(f)+8))
if ax!=0{goto t
}
ay= *(*int32)(unsafe.Add(a,_consts[45]))
y= *_i32(a,uint32(ay)+88)
if b==y{goto c
}
z= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(y)+16)
if z==az{goto u
}
v:F=28089048
switch l2-1{case 0:goto w
default:case 2,4:c=F
goto a
}
aA= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+20)=b
if aA&2!=0{goto x
}
Y=9844351
y: *_i32(a,uint32(d)+16)=Y
Fn13870(m,2,9200675,d+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if l2!=2{c=F
goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[46]))
if aC!=0{c=F
goto a
}
*_i32(a,uint32(f)+8)=1
h=f
d:aJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aJ))=h
aK= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aK)+8)=12
h:aM= *_i32(a,uint32(l0))
m.G0=d+32
return aM+28
c:Fn13172(m,l2,l1,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
goto h
a:switch l2{case 0,3:goto z
default:h=c
goto d
}
A:aD=Fn13285(m,g,b,28089048)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
h=aD
goto d
l:g=28089216
goto o
m:aj=Fn12041(m)
a=m.M
ak=m.ExcPending
if ak==0{goto n
}
b:return 0
p:e=0
goto g
r:e=0
goto g
s:ap= *(*int32)(unsafe.Add(a,_consts[45]))
q= *_i32(a,uint32(ap)+88)
if b==q{goto c
}
r= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(q)+16)
if r==aq{goto B
}
C:x=28089048
switch l2-1{case 0:goto A
default:case 2,4:c=x
goto a
}
ar= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+4)=b
if ar&2!=0{goto D
}
S=9844351
E: *_i32(a,uint32(d))=S
Fn13870(m,2,9200675,d)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if l2!=2{c=x
goto a
}
at= *(*int32)(unsafe.Add(a,_consts[46]))
if at!=0{c=x
goto a
}
au=Fn13286(m,g,b,28089048)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
h=au
goto d
B:N=20
s=0
if r==s{w=s
goto i
}
t=b+N
u=q+N
O=r
F:P=int32(*_u8(a,uint32(t)))
Q=int32(*_u8(a,uint32(u)))
if P==Q{goto G
}
w=P-Q
i:if w==0{goto c
}
goto C
G:v=1
R=O-v
if R!=0{t=t+v
u=u+v
O=R
goto F
}
w=s
goto i
D:S=9605829
goto E
t:c=f
goto a
u:T=20
A=0
if z==A{E=A
goto j
}
B=b+T
C=y+T
U=z
H:V=int32(*_u8(a,uint32(B)))
W=int32(*_u8(a,uint32(C)))
if V==W{goto I
}
E=V-W
j:if E==0{goto c
}
goto v
I:D=1
X=U-D
if X!=0{B=B+D
C=C+D
U=X
goto H
}
E=A
goto j
w: *_i32(a,uint32(f)+8)=1
h=f
goto d
x:Y=9605829
goto y
z:Z= *_i32(a,uint32(c)+8)
if Z&65280==0{k=c
goto k
}
if Z&255==10{goto J
}
G=c
K:ac= *_i32(a,uint32(G))
aG= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=aG+1
k=G
k:aO= *_i64(a,uint32(k))
aH= *_i32(a,uint32(l1)+12)
ad=l0+aH
aI= *_i32(a,uint32(k)+8)
*_i32(a,uint32(ad)+8)=aI
*_i64(a,uint32(ad))=aO
goto h
J:aa= *_i32(a,uint32(c))
ab=aa+8
aF=int32(*_u8(a,uint32(aa)+17))
if aF==0{k=ab
goto k
}
G=ab
goto K
}
func Fn12873(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,x,y,z,f,n,o,p,A,B,C,D,E,F,q,G int32
var H,h,c,I,J,b,g,e,K,r,L,i,s,j,k,N int32
var O,d,t,P,u,v,Q,R,S,w,T,U,V,W,X,Y int32
var Z int32
var aa int64
_,_,_,_=y,O,Q,U
l= *_i32(a,uint32(l0)+8)
if l!=0{goto e
}
Y=Fn12476(m,l0,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return Y
e: *_i32(a,uint32(l0))=l1
x= *(*int32)(unsafe.Add(a,_consts[73]))
y=Fn11547(m,l,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(f)+44)
o= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(f)+20)
if uint32(o)<=uint32(p){goto f
}
F= *_i32(a,uint32(f)+60)
q=(F+(o-p)+n)<<4+48
G=Fn11462(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h=q
c=G
g:if h!=0{goto h
}
i:I= *_i32(a,uint32(c)+12)
J= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(J))
*_i32(a,uint32(b)+176)=776
g=0
*_i32(a,uint32(b)+152)=g
*_i32(a,uint32(b)+200)=I
*_i32(a,uint32(b)+52)=g
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+184)=g
*_i32(a,uint32(b)+164)=g
*_i32(a,uint32(b)+168)=b
*_i32(a,uint32(c))=l1
*_i32(a,uint32(c)+8)=b
e= *_i32(a,uint32(l0)+24)
if e&255!=8{i=e
goto c
}
if e&6291456!=0{goto j
}
k:r= *_i32(a,uint32(c)+16)
L= *_i32(a,uint32(r))
*_i32(a,uint32(r))=L+1
i=e|2097152
c:s=0
*_i32(a,uint32(c)+32)=s
*_i32(a,uint32(c)+24)=i|17170432
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[74]))=k
if j&393216==s{goto l
}
if j&131072!=0{goto m
}
if j&262144!=0{goto n
}
*(*int32)(unsafe.Add(a,_consts[75]))=l0
b:X= *_i32(a,uint32(k))
return X+28|1
a:return 0
f:A= *_i32(a,uint32(f)+60)
B=Fn11462(m,(A+n)<<4+48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D)+60)
h=E<<4+48
c=B
goto g
h:base.MemoryCopy(m,c,l0,h)
goto i
j:K= *(*int32)(unsafe.Add(a,_consts[76]))
if K==8755{i=e
goto c
}
goto k
l: *(*int32)(unsafe.Add(a,_consts[75]))=l0
N= *_i32(a,uint32(k))
return N+28|1
m:return 1
n:O=28089384
d= *(*int32)(unsafe.Add(a,_consts[77]))
t= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[77]))=t
aa= *_i64(a,uint32(t))
*(*int64)(unsafe.Add(a,_consts[75]))=aa
P= *_i32(a,uint32(d)+4)
u=P-d
if u==16384{goto o
}
w= *(*int32)(unsafe.Add(a,_consts[78]))
if 31<uint32(w){goto d
}
T= *(*int32)(unsafe.Add(a,_consts[79]))
if u!=T{goto d
}
U=28090640
V= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(d)+8)=V
*(*int32)(unsafe.Add(a,_consts[78]))=w+1
*(*int32)(unsafe.Add(a,_consts[80]))=d
goto b
o:v= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(v)<=31{goto p
}
Fn11415(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
p:Q=28090648
R= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(d)+8)=R
*(*int32)(unsafe.Add(a,_consts[81]))=v+1
*(*int32)(unsafe.Add(a,_consts[82]))=d
goto b
d:Fn11415(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
goto b
}
func Fn12964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,ac,b,ad,e,w,o,c,ae,af,x,ag,y,z,ah,h int32
var i,j,A,p,B,q,C,D,ai,f,r,E,aj,ak,F,al int32
var am,G,H,I,J,K,L,N,an,O,ao,P,Q,k,R,s int32
var S,g,l,T,U,t,V,ap,u,n,W,aq,ar,X,Y,Z int32
var aa,v,as,ab int32
var at int64
d= *_i32(a,uint32(l0)+28)
ac= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(ac))
if uint32(b)<uint32(d){goto b
}
as= *_i32(a,uint32(l1)+12)
ab=l0+as
*_i32(a,uint32(ab)+8)=7
*_i32(a,uint32(ab))=23707240
c:return l1+28
b: *_i32(a,uint32(l0))=l1
ad= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(ad)+20)
w=d-b
if uint32(w)<=uint32(d){goto d
}
o=0
e:c=Fn13257(m,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l1)+12)
x=l0+af
*_i32(a,uint32(x)+8)=775
*_i32(a,uint32(x))=c
Fn13263(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
y=4
z=l0+b<<(uint(y)%32)
ah= *_i32(a,uint32(c)+16)
h= *_i32(a,uint32(c)+20)
i=ah+h<<(uint(y)%32)
if uint32(d)<=uint32(e){goto f
}
if uint32(e)<=uint32(b){goto g
}
j=0
A=e-b
h:p=j+i
B=j+z
q= *_i32(a,uint32(B+56))
if q!=0{goto i
}
G=1
j: *_i32(a,uint32(p+8))=G
H=j+16
I=A-1
if I!=0{j=H
A=I
goto h
}
J=H+i
K=e+h-b
L=e
k:N= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(N)+60)
O=4
ao= *_i32(a,uint32(N)+44)
P=b-e
if uint32(P)<=uint32(b){goto l
}
Q=0
m:k=L
R=J
s=K
S=l0+an<<(uint(O)%32)+ao<<(uint(O)%32)+Q<<4+48
n:if uint32(k)<uint32(d){goto o
}
v=s
p: *_i32(a,uint32(c)+20)=v
*_i32(a,uint32(c)+32)=0
*_i32(a,uint32(c)+24)=o
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(v)
goto c
d:o=w
goto e
a:return 0
f:k=b
R=i
s=h
S=z+48
goto n
g:J=i
K=h
L=b
goto k
i:C=B+48
if q&255!=10{goto q
}
D= *_i32(a,uint32(C))
ai= *_i32(a,uint32(D)+16)
f=D+8
r=ai
r:if r&65280!=0{goto s
}
F=r
t:al= *_i32(a,uint32(f)+4)
am= *_i32(a,uint32(f))
*_i32(a,uint32(p))=am
*_i32(a,uint32(p+4))=al
G=F
goto j
q:f=C
r=q
goto r
s:E= *_i32(a,uint32(f))
aj= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aj+1
ak= *_i32(a,uint32(f)+8)
F=ak
goto t
l:Q=P
goto m
o:g=S
l=R
T=d-k
u:U=8
t= *_i32(a,uint32(g+U))
if t!=0{goto v
}
Y=1
w: *_i32(a,uint32(l+U))=Y
Z=16
aa=T-1
if aa!=0{g=g+Z
l=l+Z
T=aa
goto u
}
v=d+s-k
goto p
v:if t&255==10{goto x
}
u=t
n=g
y:if u&65280!=0{goto z
}
X=u
A:at= *_i64(a,uint32(n))
*_i64(a,uint32(l))=at
Y=X
goto w
x:V= *_i32(a,uint32(g))
ap= *_i32(a,uint32(V)+16)
u=ap
n=V+8
goto y
z:W= *_i32(a,uint32(n))
aq= *_i32(a,uint32(W))
*_i32(a,uint32(W))=aq+1
ar= *_i32(a,uint32(n)+8)
X=ar
goto A
}
func Fn13362(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,b,t,n,I,u,o,v,g,h,w,J,K,x,p,y int32
var q,d,i,c,j,L,z,e,A,B,C,N,O,P,Q,R int32
var S,T,U,V,f,W,X,Y,Z,aa,ab,r,k,ac,ad,ae int32
var af,ag,ah,ai,s,l,aj,ak,al,D,E,F,am int32
var G,an,ao,ap int64
_=X
H=m.G0
b=H-112
m.G0=b
t=l0+160
n= *_i32(a,uint32(t)+16)
I= *_i32(a,uint32(t)+12)
G= *_i64(a,uint32(l2)+8)
u= *_i32(a,uint32(n+(I|base.I32_wrap_i64(G))<<2))
if u== -1{goto i
}
o=u+n
v= *_i32(a,uint32(o)+24)
if v==l2{q=o
goto f
}
g=o
h=v
j:an= *_i64(a,uint32(g)+16)
if an!=G{goto c
}
if h==0{goto c
}
w= *_i32(a,uint32(h)+16)
J= *_i32(a,uint32(l2)+16)
if w!=J{goto c
}
K=Fn37983(m,h+20,l2+20,w)
a=m.M
if K==0{q=g
goto f
}
c:x= *_i32(a,uint32(g)+12)
if x== -1{goto k
}
p=x+n
y= *_i32(a,uint32(p)+24)
if y!=l2{g=p
h=y
goto j
}
q=p
f:d=q
g:if d==0{goto b
}
i= *_i32(a,uint32(l1)+24)
c= *_i32(a,uint32(d))
j= *_i32(a,uint32(c)+24)
if i==j{goto l
}
z= *_i32(a,uint32(l1)+12)
if z&32!=0{goto m
}
if l0!=j{goto n
}
e=z
A=0
o:B= *_i32(a,uint32(c)+12)
C=7
if uint32(e&C)<uint32(B&C){goto p
}
if A|int32(uint32(e&4)>>2)==0{goto q
}
r:N=int32(*_u8(a,uint32(l1)+12))
if N&4!=0{goto b
}
O= *_i32(a,uint32(l1)+32)
if O&33554431==0{goto b
}
P= *_i32(a,uint32(c)+32)
if P&33554431==0{goto h
}
Q= *_i32(a,uint32(l1)+24)
ao= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b)+40)=ao
ap= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+32)=ap
R=Fn13354(m,j,b+40,Q,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
switch R+1{case 0:goto s
case 1:goto h
default:}
b:m.G0=b+112
return base.B2i32(d==0)
p:ai= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(i)+16)
if s&2!=0{goto t
}
if s&1!=0{goto u
}
if s&268435456!=0{goto v
}
l=8549002
d:aj= *_i32(a,uint32(l1)+12)
ak= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(ak)+4)
*_i32(a,uint32(b+16))=al
if aj&1!=0{goto w
}
D=8664871
x: *_i32(a,uint32(b+20))=D
*_i32(a,uint32(b)+12)=l
if e&4!=0{goto y
}
E=9037322
z:if e&1!=0{goto A
}
F=E
B: *_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=ai
Fn13872(m,64,8610513,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:r= *_i32(a,uint32(l0)+16)
if r&2!=0{goto C
}
if r&1!=0{goto D
}
if r&268435456!=0{goto E
}
k=8549520
e:ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(c)+24)
ae= *_i32(a,uint32(ad)+4)
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(af)+4)
*_i32(a,uint32(b+68))=l2
*_i32(a,uint32(b- -64))=ag
*_i32(a,uint32(b)+60)=l2
*_i32(a,uint32(b)+56)=ae
*_i32(a,uint32(b)+52)=ac
*_i32(a,uint32(b)+48)=k
Fn13872(m,64,8530512,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:Z= *_i32(a,uint32(j)+4)
aa= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b)+92)=l2
*_i32(a,uint32(b)+88)=aa
*_i32(a,uint32(b)+84)=l2
*_i32(a,uint32(b)+80)=Z
Fn13872(m,64,9198817,b+80)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:d=0
goto g
k:d=0
goto g
l:L= *_i32(a,uint32(l1)+12)
e=L
A=base.B2i32(l0!=i)
goto o
q: *_i32(a,uint32(c)+12)=B& -268435457
goto r
s:U=Fn13372(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=Fn11451(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(f)+12)=c
*_i32(a,uint32(f)+4)=l2
*_i32(a,uint32(f))=3
*_i32(a,uint32(f)+8)=l1
*_i32(a,uint32(b)+104)=13
*_i32(a,uint32(b)+96)=f
X=Fn13301(m,U,b+96)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
h:Fn13371(m,c,l1,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
C:k=8502995
goto e
D:k=8996001
goto e
E:k=8771524
goto e
t:l=8502413
goto d
u:l=8995714
goto d
v:l=8769402
goto d
w:D=9844351
goto x
y:E=8891405
goto z
A:F=9114399
goto B
}
func Fn13374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aL,b,j,P,Q,k,c,l,aM,aN,aO,d,R,aP,S,n int32
var o,T,aQ,U,aR,V,p,W,q,r,X,Y,Z,aa,ab,aS int32
var ac,ad,s,t,ae,aT,af,aU,ag,u,ah,v,aV,aW,f,aX int32
var aY,aZ,a0,a1,ai,a2,aj,ak,w,a3,al,x,am,h,i,an int32
var a4,a5,ao,y,ap,z,A,a6,B,C,aq,ar,D,E,g,a7 int32
var a8,a9,ba,e,as,bb,at,F,G,au,bc,av,bd,aw,H,ax int32
var I,ay,az,aA,aB,aC,be,bf,aD,bg,aE,aF,J,K,aG,bh int32
var aH,bi,aI,L,aJ,N,bj,bk,bl int32
var aK,bm,bn,O,bo int64
_=bm
aL=m.G0
b=aL-160
m.G0=b
j= *_i32(a,uint32(l2)+336)
if j==0{goto g
}
P= *_i32(a,uint32(j))
if P==0{goto g
}
Q=l0+20
k=j+4
c=P
l=l4
r:aM= *_i32(a,uint32(c)+8)
if aM==0{goto a
}
aN= *_i32(a,uint32(l1)+12)
aO= *_i32(a,uint32(l))
if aN!=aO{goto a
}
d= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(c))
aP= *_i32(a,uint32(R)+16)
if d!=aP{goto a
}
S=R+20
if S==Q{goto s
}
if d==0{goto h
}
n=S
o=Q
T=d
t:aQ=int32(*_u8(a,uint32(n)))
U=int32(*_u8(a,uint32(aQ)+uint32(_consts[18])))
aR=int32(*_u8(a,uint32(o)))
V=int32(*_u8(a,uint32(aR)+uint32(_consts[18])))
if U==V{goto u
}
q=U-V
i:if q!=0{goto a
}
base.MemoryCopy(m,b+4,l1,int32(156))
r= *_i32(a,uint32(l1)+4)
X= *_i32(a,uint32(c)+12)
if X&7!=0{goto v
}
Y=r
w:Z=Y|X
*_i32(a,uint32(b)+8)=Z
if r&32!=0{goto d
}
aa=36
if Z&aa!=aa{goto d
}
ab= *_i32(a,uint32(c)+8)
aS= *_i32(a,uint32(ab)+16)
if aS==11{goto x
}
y:Fn13870(m,128,8587093,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
d:aW= *_i32(a,uint32(c)+8)
f=Fn13712(m,aW,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(c)+8)
Fn13389(m,l2,aY,f,b+4)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
a0=int32(*_u8(a,uint32(f)+4))
if a0&64!=0{goto a
}
a1= *_i32(a,uint32(f))
ai=a1-1
*_i32(a,uint32(f))=ai
if ai!=0{goto a
}
Fn11415(m,f)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
a:aj=4
ak= *_i32(a,uint32(k))
if ak!=0{k=k+aj
c=ak
l=l+aj
goto r
}
g:if l3!=0{goto z
}
A:a6=int32(*_u8(a,uint32(l1)))
if a6==2{goto B
}
B=92
C:if B!=0{goto D
}
E:C= *_i32(a,uint32(l2)+336)
if C==0{goto j
}
aq= *_i32(a,uint32(C))
if aq==0{goto j
}
ar=l0+20
D=l4
E=C+4
g=aq
F:a7= *_i32(a,uint32(g)+8)
if a7!=0{goto c
}
a8= *_i32(a,uint32(g)+12)
if a8==0{goto c
}
a9= *_i32(a,uint32(l1)+12)
ba= *_i32(a,uint32(D))
if a9!=ba{goto c
}
e= *_i32(a,uint32(l0)+16)
as= *_i32(a,uint32(g))
bb= *_i32(a,uint32(as)+16)
if e!=bb{goto c
}
at=as+20
if at==ar{goto G
}
if e==0{goto k
}
F=at
G=ar
au=e
H:bc=int32(*_u8(a,uint32(F)))
av=int32(*_u8(a,uint32(bc)+uint32(_consts[18])))
bd=int32(*_u8(a,uint32(G)))
aw=int32(*_u8(a,uint32(bd)+uint32(_consts[18])))
if av==aw{goto I
}
I=av-aw
l:if I!=0{goto c
}
ay= *_i32(a,uint32(l1)+4)
az= *_i32(a,uint32(g)+12)
if az&7!=0{goto J
}
aA=ay
K: *_i32(a,uint32(b)+8)=aA|az
c:aB=4
aC= *_i32(a,uint32(E))
if aC!=0{D=D+aB
E=E+aB
g=aC
goto F
}
j:be=int32(*_u8(a,uint32(l1)+4))
if be&32!=0{goto e
}
bf= *_i32(a,uint32(b)+8)
aD=36
if bf&aD!=aD{goto e
}
bg= *_i32(a,uint32(l0)+16)
if bg==11{goto L
}
M:Fn13870(m,128,8587093,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
e:bk= *_i32(a,uint32(l1)+8)
Fn13389(m,l2,bk,l0,b+4)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
N:m.G0=b+160
return
s:q=0
goto i
h:q=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto i
u:p=1
W=T-p
if W!=0{n=n+p
o=o+p
T=W
goto t
}
goto h
v:Y=r& -8
goto w
x:ac=ab+20
ad=8517445
if ac==ad{goto O
}
s=ac
t=ad
ae=11
P:aT=int32(*_u8(a,uint32(s)))
af=int32(*_u8(a,uint32(aT)+uint32(_consts[18])))
aU=int32(*_u8(a,uint32(t)))
ag=int32(*_u8(a,uint32(aU)+uint32(_consts[18])))
if af==ag{goto Q
}
v=af-ag
m:if v==0{goto d
}
goto y
O:v=0
goto m
R:v=0
goto m
Q:u=1
ah=ae-u
if ah!=0{s=s+u
t=t+u
ae=ah
goto P
}
goto R
b:return
z:aK= *_i64(a,uint32(l0)+8)
if aK==0{goto S
}
O=aK
T:w= *_i32(a,uint32(l3)+16)
a3= *_i32(a,uint32(l3)+12)
al= *_i32(a,uint32(w+(a3|base.I32_wrap_i64(O))<<2))
if al== -1{goto U
}
x=al+w
am= *_i32(a,uint32(x)+24)
if am==l0{z=x
goto n
}
h=x
i=am
V:bo= *_i64(a,uint32(h)+16)
if bo!=O{goto f
}
if i==0{goto f
}
an= *_i32(a,uint32(i)+16)
a4= *_i32(a,uint32(l0)+16)
if an!=a4{goto f
}
a5=Fn37983(m,i+20,l0+20,an)
a=m.M
if a5==0{z=h
goto n
}
f:ao= *_i32(a,uint32(h)+12)
if ao== -1{goto W
}
y=ao+w
ap= *_i32(a,uint32(y)+24)
if ap!=l0{h=y
i=ap
goto V
}
z=y
n:A=z
o:if A!=0{goto N
}
goto A
S:bm=Fn13772(m,l0)
a=m.M
bn= *_i64(a,uint32(l0)+8)
O=bn
goto T
U:A=0
goto o
W:A=0
goto o
B:B=156
goto C
D:base.MemoryCopy(m,b+4,l1,B)
goto E
G:I=0
goto l
k:I=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto l
I:H=1
ax=au-H
if ax!=0{F=F+H
G=G+H
au=ax
goto H
}
goto k
J:aA=ay& -8
goto K
L:aE=l0+20
aF=8517445
if aE==aF{goto X
}
J=aE
K=aF
aG=11
Y:bh=int32(*_u8(a,uint32(J)))
aH=int32(*_u8(a,uint32(bh)+uint32(_consts[18])))
bi=int32(*_u8(a,uint32(K)))
aI=int32(*_u8(a,uint32(bi)+uint32(_consts[18])))
if aH==aI{goto Z
}
N=aH-aI
p:if N==0{goto e
}
goto M
X:N=0
goto p
q:N=0
goto p
Z:L=1
aJ=aG-L
if aJ!=0{J=J+L
K=K+L
aG=aJ
goto Y
}
goto q
goto q
}
func Fn13542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,P,Q,R,S,t,u,T,U,V,W,v,X,Y,w,Z int32
var x,aa,y,z,e,ab,A,j,f,ac,b,c,ad,ae,af,B int32
var ag,ah,ai,k,aj,C,D,ak,al,am,l,an,E,F,ao,ap int32
var aq,n,ar,as,G,at,au,av,o,aw,ax,p,ay,q,az,H int32
var I,d,aA,J,aB,aC,aD,r,aE,aF,K,g,L,aG,N,O int32
var aH,aI,h,aJ int32
var i,aK,aL,aM,aN int64
_=W
s=0
P=m.G0
Q=m.G4
if P-Q<65536{goto g
}
R=m.G0
m.G0=R-32
S= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(S)+56)
if t!=2583{goto h
}
V= *_i32(a,uint32(l0)+12)
if 1073741824<=uint32(V){goto i
}
N= *_i32(a,uint32(l0)+24)
if N!=0{goto j
}
*_i32(a,uint32(l1))=l0+32
aH= *_i32(a,uint32(l0)+16)
aI= *_i32(a,uint32(aH)+24)
*_i32(a,uint32(l2))=aI
h=0
b:aJ=m.G0
m.G0=aJ+32
return h
g:base.Wasm_trap_unreachable()
for{}
h:u=0
*_i32(a,uint32(l2))=u
*_i32(a,uint32(l1))=u
T=m.T0[t].(func(*base.Module,int32)int32)(m,l0)
a=m.M
U=m.ExcPending
if U==0{h=T
goto b
}
a:return 0
i:W=28089768
i=int64(*_u32(a,uint32(l0)+8))
v=0
X=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if X&4!=0{goto k
}
x= *(*int32)(unsafe.Add(a,_consts[84]))
aa= *(*int32)(unsafe.Add(a,_consts[85]))
y= *_i32(a,uint32(x+(aa|base.I32_wrap_i64(i))<<2))
if y== -1{j=v
goto c
}
z=y
l:e=z+x
aL= *_i64(a,uint32(e)+16)
if aL!=i{goto e
}
ab= *_i32(a,uint32(e)+24)
if ab!=0{goto e
}
f=e
f:if f!=0{goto m
}
b=s
n:c=28090392
ad= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[87]))=ad
ae= *_i32(a,uint32(l0)+12)
if 0<=ae{goto o
}
C= *_i32(a,uint32(b)+12)
if C!=0{goto p
}
q:E= *_i32(a,uint32(b)+16)
if E!=0{goto r
}
s:as=int32(*_u8(a,uint32(b)+33))
if as!=0{goto t
}
u:p= *_i32(a,uint32(l0)+24)
if p!=0{goto v
}
w:q=0
az= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(az)+24)
if H<=q{g=q
goto d
}
I=l0+32
d=I
x:aA=int32(*_u8(a,uint32(d+9)))
if aA!=0{goto y
}
z:K=d+16
if uint32(K)<uint32(I+H<<4){d=K
goto x
}
g=q
d:L= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(l1))=L
aG= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(l2))=(aG-L)>>4
h=g
goto b
c:f=j
goto f
k:aK=int64(*(*uint32)(unsafe.Add(a,_consts[88])))
if uint64(i)<uint64(aK){goto A
}
B:f=0
goto f
A:Y= *(*int32)(unsafe.Add(a,_consts[84]))
w=Y+base.I32_wrap_i64(i)<<4
Z=int32(*_u8(a,uint32(w)+8))
if Z!=0{j=w
goto c
}
goto B
C:j=v
goto c
e:A= *_i32(a,uint32(e)+12)
if A!= -1{z=A
goto l
}
goto C
m:ac= *_i32(a,uint32(f))
b=ac
goto n
o:af= *_i32(a,uint32(b))
B= *(*int32)(unsafe.Add(a,_consts[87]))
ag= *(*int32)(unsafe.Add(a,_consts[89]))
if B==ag{goto D
}
k=B
E: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=af
aj= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=aj+16
g=s
goto d
D:Fn13218(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[87]))
k=ai
goto E
p:D= *(*int32)(unsafe.Add(a,_consts[87]))
ak= *(*int32)(unsafe.Add(a,_consts[89]))
if D==ak{goto F
}
l=D
G: *_i32(a,uint32(l)+8)=776
*_i32(a,uint32(l))=C
an= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=an+16
goto q
F:Fn13218(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[87]))
l=am
goto G
r:F= *(*int32)(unsafe.Add(a,_consts[87]))
ao= *(*int32)(unsafe.Add(a,_consts[89]))
if F==ao{goto H
}
n=F
I: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=E
ar= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=ar+16
goto s
H:Fn13218(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[87]))
n=aq
goto I
t:G= *(*int32)(unsafe.Add(a,_consts[87]))
at= *(*int32)(unsafe.Add(a,_consts[89]))
if G==at{goto J
}
o=G
K:aM= *_i64(a,uint32(b)+24)
aw= *_i32(a,uint32(b)+32)
*_i32(a,uint32(o)+8)=aw
*_i64(a,uint32(o))=aM
ax= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=ax+16
goto u
J:Fn13218(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[87]))
o=av
goto K
v:ay= *_i32(a,uint32(p)+24)
if ay!=0{g=p
goto d
}
goto w
y:J= *(*int32)(unsafe.Add(a,_consts[87]))
aB= *(*int32)(unsafe.Add(a,_consts[89]))
if J==aB{goto L
}
r=J
M:aN= *_i64(a,uint32(d))
aE= *_i32(a,uint32(d+8))
*_i32(a,uint32(r)+8)=aE
*_i64(a,uint32(r))=aN
aF= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=aF+16
goto z
L:Fn13218(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[87]))
r=aD
goto M
j:O=0
*_i32(a,uint32(l2))=O
*_i32(a,uint32(l1))=O
h=N
goto b
}
func Fn14286(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,Y,l,p,A,g,Z,B,q,h,aa,b,ab,d,ac,ad int32
var r,i,ae,af,C,D,ag,ah,ai,E,aj,s,t,F,G,H int32
var u,I,J,K,L,N,O,P,n,ak,c,v,j,e,al,am int32
var w,k,an,ao,Q,R,ap,S,aq,ar,T,U,x,V,o,as int32
var W,y,at,X,au,f int32
var av,aw,ax,ay,az int64
_,_=ae,an
z=0
Y=m.G0
l=Y-96
m.G0=l
p=1
A= *(*int32)(unsafe.Add(a,_consts[90]))
if A==z{f=p
goto a
}
g=A
k:Z= *_i32(a,uint32(g)+4)
if l0==Z{goto l
}
B= *_i32(a,uint32(g))
if B!=0{g=B
goto k
}
f=p
a:m.G0=l+96
return f
c:ab= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,l,ab,int32(96))
d=z
m:if 119<uint32(d){goto d
}
ac= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(b)+20)
r=120-d
ax= *_i64(a,uint32(b)+8)
i=Fn37739(m,ac,ad+d,r,ax+base.I64_extend_i32_u(d))
a=m.M
ae=base.B2i32(i<0)
if i<0{goto n
}
if i!=0{goto o
}
if r==0{goto d
}
ag= *_i32(a,uint32(b)+20)
base.MemoryFill(m,ag+d,int32(0),r)
d:ah= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,ah,ai,int32(120))
if l1!=0{goto p
}
E=1
aj= *_i32(a,uint32(b)+24)
s=l
t=aj
F=96
q:G=int32(*_u8(a,uint32(s)))
H=int32(*_u8(a,uint32(t)))
if G==H{goto r
}
J=G-H
s:if J==0{f=E
goto a
}
K= *(*int32)(unsafe.Add(a,_consts[90]))
if K==0{f=E
goto a
}
P=K
t:n=P
u:ak= *_i32(a,uint32(n)+4)
if l0==ak{goto v
}
W= *_i32(a,uint32(n))
if W!=0{n=W
goto u
}
e:f=1
goto a
w:q=g
f:h= *_i32(a,uint32(q))
if h==0{f=p
goto a
}
aa= *_i32(a,uint32(h)+4)
if aa!=l0{q=h
goto f
}
aw= *_i64(a,uint32(h)+8)
if aw!=0{q=h
goto f
}
b=h
goto c
l:av= *_i64(a,uint32(g)+8)
if av!=0{goto w
}
b=g
goto c
b:y=0
at= *_i32(a,uint32(b)+20)
X=96
base.MemoryFill(m,at,y,X)
au= *_i32(a,uint32(b)+24)
base.MemoryFill(m,au,y,X)
f=y
goto a
p:O= *(*int32)(unsafe.Add(a,_consts[90]))
if O==0{goto e
}
P=O
goto t
g:if N!=1{d=L
goto m
}
goto b
o:L=d+i
N=0
goto g
n:af= *(*int32)(unsafe.Add(a,_consts[17]))
if af==27{goto x
}
C=1
y:if i<0{goto z
}
D=1
A:L=d
N=D
goto g
x:C=2
goto y
z:D=C
goto A
r:u=1
I=F-u
if I!=0{s=s+u
t=t+u
F=I
goto q
}
J=0
goto s
v:c=n
B:v= *_i32(a,uint32(c)+16)
ay= *_i64(a,uint32(c)+8)
if ay==0{goto C
}
j=0
D:e=j
E:if uint32(v)<=uint32(e){goto h
}
al= *_i32(a,uint32(c)+4)
am= *_i32(a,uint32(c)+20)
w=v-e
az= *_i64(a,uint32(c)+8)
k=Fn37739(m,al,am+e,w,az+base.I64_extend_i32_u(e))
a=m.M
an=base.B2i32(k<0)
if k<0{goto F
}
if k!=0{goto G
}
if w==0{goto h
}
ap= *_i32(a,uint32(c)+20)
base.MemoryFill(m,ap+e,int32(0),w)
h:S=v-j
if S!=0{goto H
}
I:x=1
J:V=c
K:o= *_i32(a,uint32(V))
if o==0{goto i
}
as= *_i32(a,uint32(o)+4)
if as!=l0{V=o
goto K
}
if x!=0{c=o
goto B
}
goto b
i:if x==0{goto b
}
goto e
C:j=128
goto D
L:x=0
goto J
j:if U!=1{e=T
goto E
}
goto L
G:T=e+k
U=0
goto j
F:ao= *(*int32)(unsafe.Add(a,_consts[17]))
if ao==27{goto M
}
Q=1
N:if k<0{goto O
}
R=1
P:T=e
U=R
goto j
M:Q=2
goto N
O:R=Q
goto P
H:aq= *_i32(a,uint32(c)+24)
ar= *_i32(a,uint32(c)+20)
base.MemoryCopy(m,aq+j,ar+j,S)
goto I
goto i
}
func Fn14813(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var a3,c,d,g,w,S,E,T,F,U,V,e,h,r,G,H int32
var x,W,I,X,s,i,Y,Z,a4,aa,ab,j,J,t,a5,a6 int32
var K,ac,ad,ae,af,ag,L,ah,ai,aj,N,O,ak,al,am,an int32
var ao,a7,a8,a9,ap,aq,ar,ba,bb,as,at,k,bc,au,l,y int32
var z,u,av,P,aw,v,n,ax,ay,bd,az,aA,f,o,Q,be int32
var bf,A,bg,aB,aC,aD,aE,aF,aG,aH,R,aI,aJ,aK,B,C int32
var aL,aM,aN,aO int32
var aP,aQ,b,aR,aS,D,aT,aU,p,aV,aW,aX,aY,aZ,q,a0 int64
var a1,a2 int64
a3=m.G0
c=a3-32
m.G0=c
if l2== -1{goto k
}
b=l2
l:d=c+4
g= *_i32(a,uint32(l1)+44)
if l4!=1{goto m
}
w=0
n:S=0
if base.B2i32(w==S)&base.B2i32(b== -1)==S{goto o
}
D= -1
p:E=644
T=0
if T<g{goto q
}
F=T
r:if 22<=F{goto s
}
U=F
t:if g!=0{goto u
}
V=3
v:e=base.B2i32(uint64(D)<262145)*E+24030032+base.B2i32(uint64(D)<131073)*E+base.B2i32(uint64(D)<16385)*E+V*28
switch l4-1{case 0:goto w
case 1:goto x
default:p=b
h=l3
}
d:r= *_i32(a,uint32(e)+24)
G= *_i32(a,uint32(e)+8)
H= *_i32(a,uint32(e)+4)
x= *_i32(a,uint32(e))
if 536870912<uint32(h){goto e
}
if 536870912<uint64(p){goto e
}
W=h+base.I32_wrap_i64(p)
if uint32(W)<64{goto y
}
I=32-base.I32_clz(W-1)
z:if uint32(x)<uint32(I){goto A
}
X=I
B:s=X
C:if h==0{i=s
goto a
}
aV=int64(1)<<(uint(base.I64_extend_i32_u(s))%64)
aW=base.I64_extend_i32_u(h)
if uint64(p+aW)<=uint64(aV){i=s
goto a
}
aX=aV+aW
if 1073741823<uint64(aX){i=30
goto a
}
i=32-base.I32_clz(base.I32_wrap_i64(aX)-1)
a:Y=i+1
if uint32(G)<uint32(Y){goto D
}
Z=Y
E:a4=base.B2i32(5<uint32(r))
if 5<uint32(r){goto F
}
aa=0
G:if uint32(i)<uint32(H-a4){goto H
}
ab=H
I:j=Z
J=s
t=ab
J:a5= *_i32(a,uint32(e)+20)
a6= *_i32(a,uint32(e)+16)
K= *_i32(a,uint32(e)+12)
if l4!=2{goto f
}
if uint32(r-3)<4294967294{goto f
}
ac=24
if uint32(ac)<=uint32(t){goto K
}
ad=t
L:ae=24
if uint32(ae)<=uint32(j){goto M
}
af=j
N:N=af
O=ad
g: *_i32(a,uint32(d)+24)=r
*_i32(a,uint32(d)+16)=a6
*_i32(a,uint32(d)+12)=K
*_i32(a,uint32(d)+8)=N
*_i32(a,uint32(d)+4)=O
ak=10
if uint32(J)<=uint32(ak){goto O
}
al=J
P: *_i32(a,uint32(d))=al
am= -131072
if uint32(g)<=uint32(am){goto Q
}
an=g
R:if g<0{goto S
}
ao=a5
T: *_i32(a,uint32(d)+20)=ao
a7= *_i32(a,uint32(c)+12)
a8= *_i32(a,uint32(c)+8)
a9= *_i32(a,uint32(c)+28)
ap= *_i32(a,uint32(l1)+28)
aq= *_i32(a,uint32(l1)+8)
ar= *_i32(a,uint32(l1)+12)
ba= *_i32(a,uint32(c)+4)
bb= *_i32(a,uint32(l1)+84)
if bb==1{goto U
}
as=ba
V:at= *_i32(a,uint32(l1)+4)
switch l4-1{case 0:goto W
case 1:goto X
default:q=b
k=l3
}
h:bc= *_i32(a,uint32(c)+16)
au= *_i32(a,uint32(l1)+16)
if ap!=0{goto Y
}
l=a9
Z:if aq!=0{goto aa
}
y=a8
ab:if ar!=0{goto ac
}
z=a7
ad:if at!=0{goto ae
}
u=as
af:if 536870912<uint32(k){goto i
}
if 536870912<uint64(q){goto i
}
av=k+base.I32_wrap_i64(q)
if uint32(av)<64{goto ag
}
P=32-base.I32_clz(av-1)
ah:if uint32(u)<uint32(P){goto ai
}
aw=P
aj:v=aw
ak:if k==0{n=v
goto b
}
a0=int64(1)<<(uint(base.I64_extend_i32_u(v))%64)
a1=base.I64_extend_i32_u(k)
if uint64(q+a1)<=uint64(a0){n=v
goto b
}
a2=a0+a1
if 1073741823<uint64(a2){n=30
goto b
}
n=32-base.I32_clz(base.I32_wrap_i64(a2)-1)
b:ax=n+1
if uint32(z)<uint32(ax){goto al
}
ay=ax
am:bd=base.B2i32(5<uint32(l))
if 5<uint32(l){goto an
}
az=0
ao:if uint32(n)<uint32(y-bd){goto ap
}
aA=y
aq:f=ay
o=aA
Q=v
ar:be= *_i32(a,uint32(c)+24)
bf= *_i32(a,uint32(c)+20)
if au!=0{goto as
}
A=bc
at:bg= *_i32(a,uint32(l1)+140)
aB= *_i32(a,uint32(l1)+24)
aC= *_i32(a,uint32(l1)+20)
if l4!=2{goto j
}
if uint32(l-3)<4294967294{goto j
}
aD=24
if uint32(aD)<=uint32(o){goto au
}
aE=o
av:aF=24
if uint32(aF)<=uint32(f){goto aw
}
aG=f
ax:B=aG
C=aE
c: *_i32(a,uint32(l0)+24)=l
*_i32(a,uint32(l0)+12)=A
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+4)=C
if aB!=0{goto ay
}
aL=be
az: *_i32(a,uint32(l0)+20)=aL
if aC!=0{goto aA
}
aM=bf
aB: *_i32(a,uint32(l0)+16)=aM
aN=10
if uint32(Q)<=uint32(aN){goto aC
}
aO=Q
aD: *_i32(a,uint32(l0))=aO
m.G0=c+32
return
k:aP=int64(*_i32(a,uint32(l1)+56))
if aP<=0{goto aE
}
aQ=aP
aF:b=aQ
goto l
aE:aQ= -1
goto aF
m:w=l3
goto n
o:if w!=0{goto aG
}
aR=0
aH:if b== -1{goto aI
}
aS=0
aJ:D=b+base.I64_extend_i32_u(w)+aS
goto p
aG:aR=500
goto aH
aI:aS=aR
goto aJ
q:F=g
goto r
s:U=22
goto t
u:V=U
goto v
w:p=b
h=0
goto d
x:if l3!=0{goto aK
}
aT=b
aL:if b== -1{goto aM
}
aU=b
aN:p=aU
h=l3
goto d
aK:aT=513
goto aL
aM:aU=aT
goto aN
e:if p== -1{j=G
J=x
t=H
goto J
}
s=x
goto C
y:I=6
goto z
A:X=x
goto B
D:Z=G
goto E
F:aa= -1
goto G
H:ab=i-aa
goto I
f:if uint32(r-6)<4294967293{N=j
O=t
goto g
}
ag=4
if uint32(K)<=uint32(ag){goto aO
}
L=K
aP:if 6<=uint32(L){goto aQ
}
ah=L
aR:ai=ah|24
if uint32(j)<uint32(ai){goto aS
}
aj=ai
aT:N=aj
O=t
goto g
K:ad=ac
goto L
M:af=ae
goto N
aO:L=ag
goto aP
aQ:ah=6
goto aR
aS:aj=j
goto aT
O:al=ak
goto P
Q:an=am
goto R
S:ao=0-an
goto T
U:as=27
goto V
W:q=b
k=0
goto h
X:if b== -1{goto aU
}
aY=b
aV:if l3!=0{goto aW
}
aZ=b
aX:q=aZ
k=l3
goto h
aU:aY=513
goto aV
aW:aZ=aY
goto aX
Y:l=ap
goto Z
aa:y=aq
goto ab
ac:z=ar
goto ad
ae:u=at
goto af
i:if q== -1{f=z
o=y
Q=u
goto ar
}
v=u
goto ak
ag:P=6
goto ah
ai:aw=u
goto aj
al:ay=z
goto am
an:az= -1
goto ao
ap:aA=n-az
goto aq
as:A=au
goto at
j:if 1<uint32(bg){B=f
C=o
goto c
}
if uint32(l-6)<4294967293{B=f
C=o
goto c
}
aH=4
if uint32(A)<=uint32(aH){goto aY
}
R=A
aZ:if 6<=uint32(R){goto a0
}
aI=R
a1:aJ=aI|24
if uint32(f)<uint32(aJ){goto a2
}
aK=aJ
a3:B=aK
C=o
goto c
au:aE=aD
goto av
aw:aG=aF
goto ax
aY:R=aH
goto aZ
a0:aI=6
goto a1
a2:aK=f
goto a3
ay:aL=aB
goto az
aA:aM=aC
goto aB
aC:aO=aN
goto aD
}
func Fn15066(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,e,I,J,K,o,j,L,p,q,r,b,s,N,O,t int32
var u,v,P,Q,R,S,T,w,U,V,W,x,i,y,z,X int32
var Y,Z,f,aa,ab,ac,A,k,c,ad,d,ae,af,ag,B,l int32
var ah,ai,g,aj,ak,al,C,n,D,h,am,E,an,ao,ap,F int32
var aq,ar,as,G,at,au,av,aw,ax,ay,az int32
_=ah
if l1==0{goto n
}
H=int32(*_u8(a,uint32(l1)+uint32(_consts[91])))
if H==0{goto o
}
e= *_i32(a,uint32(l1))
I= *_i32(a,uint32(e)+68)
if I<0{goto p
}
K=Fn37920(m,e)
a=m.M
o= *_i32(a,uint32(e))
if K==0{j=o
goto e
}
Fn37921(m,e)
a=m.M
j=o
e:if int32(uint32(j)>>5)&1!=0{goto q
}
if l2!=0{goto c
}
L= *_i32(a,uint32(l1)+uint32(_consts[92]))
if L==0{goto r
}
d=e
s:ae= *_i32(a,uint32(d)+68)
if ae<0{goto t
}
ag=Fn37920(m,d)
a=m.M
B= *_i32(a,uint32(d))
if ag==0{l=B
goto f
}
Fn37921(m,d)
a=m.M
l=B
f:if int32(uint32(l)>>5)&1!=0{goto c
}
ah=Fn37926(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(g)+68)
if aj<0{goto u
}
al=Fn37920(m,g)
a=m.M
C= *_i32(a,uint32(g))
if al==0{n=C
goto g
}
Fn37921(m,g)
a=m.M
n=C
g:if int32(uint32(n)>>5)&1==0{goto c
}
if l0!=0{goto v
}
w: *_i32(a,uint32(l1)+uint32(_consts[92]))= -6
return
h:return
n:if l0==0{goto h
}
*_i32(a,uint32(l0))=0
return
o:if l0!=0{goto x
}
y: *_i32(a,uint32(l1)+uint32(_consts[92]))= -1
return
x: *_i32(a,uint32(l0))= -1
goto y
p:J= *_i32(a,uint32(e))
j=J
goto e
q:if l0!=0{goto z
}
A: *_i32(a,uint32(l1)+uint32(_consts[92]))= -6
return
z: *_i32(a,uint32(l0))= -6
goto A
c:if l0!=0{goto B
}
C:D=0
*_i32(a,uint32(l1)+uint32(_consts[92]))=D
h= *_i32(a,uint32(l1)+uint32(_consts[93]))
if h==D{goto i
}
am= *_i32(a,uint32(h))
if am!=l1+5012{goto i
}
E= *_i32(a,uint32(h)+16)
if E!=0{goto D
}
E:F= *_i32(a,uint32(h)+20)
if F!=0{goto F
}
G:G= *_i32(a,uint32(h)+24)
if G!=0{goto H
}
j:aw= *_i32(a,uint32(l1)+uint32(_consts[94]))
ax= *_i32(a,uint32(l1)+uint32(_consts[93]))
ay= *_i32(a,uint32(l1)+uint32(_consts[95]))
m.T0[ay].(func(*base.Module,int32,int32))(m,aw,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i:Fn38023(m,l1)
a=m.M
goto h
r:p=l1+4
q=l1+5012
I: *_i32(a,uint32(l1)+uint32(_consts[96]))=p
*_i32(a,uint32(l1)+uint32(_consts[97]))=5000
r= -2
b= *_i32(a,uint32(l1)+uint32(_consts[93]))
if b==0{c=r
goto b
}
s= *_i32(a,uint32(b))
if s!=q{c=r
goto b
}
N= *_i32(a,uint32(b)+4)
switch N-1{case 0,2:goto J
case 1:goto K
case 3:goto L
default:c=0
}
b:if l0!=0{goto M
}
N: *_i32(a,uint32(l1)+uint32(_consts[92]))=c
return
O:ad= *_i32(a,uint32(l1))
d=ad
goto s
k:if i==0{goto I
}
goto O
J:c= -1
goto b
l:v= -1
P= *_i32(a,uint32(s)+4)
if u!=P{c=v
goto b
}
Q=Fn15059(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{c=v
goto b
}
S= *_i32(a,uint32(b)+12)
if S!=0{i=0
goto d
}
T= *_i32(a,uint32(b)+52)
if uint32(T)<=255{goto P
}
Q:V= *_i32(a,uint32(b)+80)
W= *_i32(a,uint32(b)+76)
if V<W{i=0
goto d
}
x=1
*_i32(a,uint32(b)+4)=x
i=x
d:y= *_i32(a,uint32(l1)+uint32(_consts[97]))
if 4999<uint32(y){goto k
}
z=5000-y
X= *_i32(a,uint32(l1))
Y=Fn37951(m,p,1,z,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==z{goto R
}
S:if l0!=0{goto T
}
U: *_i32(a,uint32(l1)+uint32(_consts[92]))= -6
return
K: *_i32(a,uint32(b)+4)=4
t= *_i32(a,uint32(l1)+uint32(_consts[98]))
*_i32(a,uint32(b)+12)=t
u=t
goto l
L:O= *_i32(a,uint32(b)+12)
u=O
goto l
a:return
P:w=0
U= *_i32(a,uint32(b)+56)
if w<U{i=w
goto d
}
goto Q
R:f= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(f)+68)
if aa<0{goto V
}
ac=Fn37920(m,f)
a=m.M
A= *_i32(a,uint32(f))
if ac==0{k=A
goto m
}
Fn37921(m,f)
a=m.M
k=A
m:if int32(uint32(k)>>5)&1==0{goto k
}
goto S
V:ab= *_i32(a,uint32(f))
k=ab
goto m
T: *_i32(a,uint32(l0))= -6
goto U
M: *_i32(a,uint32(l0))=c
goto N
t:af= *_i32(a,uint32(d))
l=af
goto f
u:ak= *_i32(a,uint32(g))
n=ak
goto g
v: *_i32(a,uint32(l0))= -6
goto w
B: *_i32(a,uint32(l0))=0
goto C
D:an= *_i32(a,uint32(l1)+uint32(_consts[94]))
ao= *_i32(a,uint32(l1)+uint32(_consts[95]))
m.T0[ao].(func(*base.Module,int32,int32))(m,an,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto E
F:aq= *_i32(a,uint32(l1)+uint32(_consts[94]))
ar= *_i32(a,uint32(l1)+uint32(_consts[95]))
m.T0[ar].(func(*base.Module,int32,int32))(m,aq,F)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto G
H:at= *_i32(a,uint32(l1)+uint32(_consts[94]))
au= *_i32(a,uint32(l1)+uint32(_consts[95]))
m.T0[au].(func(*base.Module,int32,int32))(m,at,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto j
goto j
}
func Fn15396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aG,aH,aI,o,aJ,A,h,aK,B,C,D,Z,aL,aa,i int32
var ab,f,aM,E,F,G,ac,aN,ad,j,aO,p,H,I,ae,aP int32
var af,k,ag,e,aQ,ah,ai,aj,aR,ak,aS,aT,J,aU,aV,g int32
var l,al,q,am,aW,r,an,K,s,ao,aX,L,ap,N,O,aq int32
var aY,ar,t,as,P,at,aZ,u,Q,R,au,a0,S,a1,a2,v int32
var av,aw,w,ax,T,U,V,ay,a3,az,n,aA,a4,a5,W,aB int32
var a6,x,X,a7,a8,Y,aC,a9,y,aD,aE,z,ba,bb,bc,bd int32
var d,be,bf,bg,aF,b int32
_=a1
c=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto u
}
aI=m.G0
o=aI-16
m.G0=o
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
aJ= *_i32(a,uint32(l0)+4)
if aJ!=1{b=c
goto a
}
A= *_i32(a,uint32(l0)+44)
if A==0{goto h
}
if l2==0{goto v
}
f=A
w:aM= *_i32(a,uint32(f)+36)
if aM==0{goto i
}
E= *_i32(a,uint32(f)+8)
if E==l1{goto x
}
if E==0{goto y
}
if l1==0{goto z
}
F=E
G=l1
A:ac=int32(*_u8(a,uint32(F)))
aN=int32(*_u8(a,uint32(G)))
if ac!=aN{goto B
}
ad=1
if ac!=0{F=F+ad
G=G+ad
goto A
}
j=1
d:if j==0{goto i
}
aO= *_i32(a,uint32(f)+36)
p= *_i32(a,uint32(aO)+8)
if l2==p{goto C
}
if p==l2{goto D
}
if p==0{goto E
}
if l2==0{goto F
}
H=p
I=l2
G:ae=int32(*_u8(a,uint32(H)))
aP=int32(*_u8(a,uint32(I)))
if ae!=aP{goto H
}
af=1
if ae!=0{H=H+af
I=I+af
goto G
}
k=1
e:if k==0{goto i
}
b=f
a:m.G0=o+16
return b
u:base.Wasm_trap_unreachable()
for{}
h:if l3==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+32)
if e==0{b=c
goto a
}
aQ= *_i32(a,uint32(e)+44)
if aQ==0{b=c
goto a
}
ah= *_i32(a,uint32(l0)+36)
if ah==0{goto l
}
ai= *_i32(a,uint32(ah)+12)
if ai==0{goto l
}
aj=Fn15578(m,ai)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aj==0{b=c
goto a
}
ak=Fn15592(m,aj,9362624)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if ak==0{b=c
goto a
}
aT= *_i32(a,uint32(l0)+8)
J=Fn15592(m,ak,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if J!=0{g=J
l=J
goto m
}
b=c
goto a
v:h=A
I:aK= *_i32(a,uint32(h)+36)
if aK!=0{goto J
}
B= *_i32(a,uint32(h)+8)
if B==l1{goto K
}
if B==0{goto L
}
if l1==0{goto M
}
C=B
D=l1
N:Z=int32(*_u8(a,uint32(C)))
aL=int32(*_u8(a,uint32(D)))
if Z!=aL{goto O
}
aa=1
if Z!=0{C=C+aa
D=D+aa
goto N
}
i=1
f:if i!=0{b=h
goto a
}
J:ab= *_i32(a,uint32(h)+24)
if ab!=0{h=ab
goto I
}
goto h
K:i=1
goto f
L:i=0
goto f
M:i=0
goto f
O:i=0
goto f
i:ag= *_i32(a,uint32(f)+24)
if ag!=0{f=ag
goto w
}
goto h
x:j=1
goto d
y:j=0
goto d
z:j=0
goto d
B:j=0
goto d
C:b=f
goto a
D:k=1
goto e
E:k=0
goto e
F:k=0
goto e
H:k=0
goto e
m:if l2==0{goto P
}
ap=8994066
if l2==ap{goto Q
}
if l2==0{goto R
}
N=l2
O=ap
S:aq=int32(*_u8(a,uint32(N)))
aY=int32(*_u8(a,uint32(O)))
if aq!=aY{goto T
}
ar=1
if aq!=0{N=N+ar
O=O+ar
goto S
}
t=1
j:if t!=0{goto U
}
a1=Fn15431(m,l0,o+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
v= *_i32(a,uint32(o)+12)
if v!=0{goto V
}
if l==0{b=c
goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[bc].(func(*base.Module,int32))(m,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
b=c
goto a
l:aV= *_i32(a,uint32(l0)+8)
g=aV
l=c
goto m
b:return 0
c:if l!=0{goto W
}
X:if d==0{b=c
goto a
}
bg= *_i32(a,uint32(d)+48)
if bg!=0{goto Y
}
aF=0
Z:b=aF
goto a
P:al= *_i32(a,uint32(e)+44)
q=0
if al==q{r=q
goto n
}
am= *_i32(a,uint32(al)+44)
if am==0{r=q
goto n
}
aW=Fn15178(m,am,l1,q,g)
a=m.M
r=aW
n:if r!=0{d=r
goto c
}
an=0
K= *_i32(a,uint32(e)+48)
if K==an{d=an
goto c
}
s=0
if K==s{L=s
goto o
}
ao= *_i32(a,uint32(K)+44)
if ao==0{L=s
goto o
}
aX=Fn15178(m,ao,l1,s,g)
a=m.M
L=aX
o:d=L
goto c
Q:t=1
goto j
R:t=0
goto j
T:t=0
goto j
U:as= *_i32(a,uint32(e)+44)
P=0
if as==P{u=P
goto p
}
at= *_i32(a,uint32(as)+44)
if at==0{u=P
goto p
}
aZ=Fn15178(m,at,l1,8792038,g)
a=m.M
u=aZ
p:if u!=0{d=u
goto c
}
Q= *_i32(a,uint32(e)+48)
if Q==0{goto aa
}
R=0
if Q==R{S=R
goto q
}
au= *_i32(a,uint32(Q)+44)
if au==0{S=R
goto q
}
a0=Fn15178(m,au,l1,8792038,g)
a=m.M
S=a0
q:d=S
goto c
aa:d=0
goto c
V:av=0
aw= *_i32(a,uint32(v))
if aw==av{z=av
goto k
}
w=v
ax=aw
ab:T= *_i32(a,uint32(ax)+8)
if T==l2{goto ac
}
if T==0{goto ad
}
if l2==0{goto ae
}
U=T
V=l2
af:ay=int32(*_u8(a,uint32(U)))
a3=int32(*_u8(a,uint32(V)))
if ay!=a3{goto ag
}
az=1
if ay!=0{U=U+az
V=V+az
goto af
}
n=1
g:if n==0{goto r
}
aA= *_i32(a,uint32(e)+44)
a4= *_i32(a,uint32(w))
a5= *_i32(a,uint32(a4)+12)
W=0
if aA==W{x=W
goto s
}
aB= *_i32(a,uint32(aA)+44)
if aB==0{x=W
goto s
}
a6=Fn15178(m,aB,l1,a5,g)
a=m.M
x=a6
s:if x!=0{z=x
goto k
}
X= *_i32(a,uint32(e)+48)
if X==0{goto r
}
a7= *_i32(a,uint32(w))
a8= *_i32(a,uint32(a7)+12)
Y=0
if X==Y{y=Y
goto t
}
aC= *_i32(a,uint32(X)+44)
if aC==0{y=Y
goto t
}
a9=Fn15178(m,aC,l1,a8,g)
a=m.M
y=a9
t:if y!=0{z=y
goto k
}
r:aD=w+4
aE= *_i32(a,uint32(aD))
if aE!=0{w=aD
ax=aE
goto ab
}
z=0
k:ba= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[ba].(func(*base.Module,int32))(m,v)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
d=z
goto c
ac:n=1
goto g
ad:n=0
goto g
ae:n=0
goto g
ag:n=0
goto g
W:be= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[be].(func(*base.Module,int32))(m,l)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
goto X
Y:aF=d
goto Z
}
func Fn15894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var c,P,Q,R,b,S,r,T,s,t,u,k,j,v,w,U int32
var V,W,x,X,y,z,Y,A,B,C,Z,f,g,D,h,d int32
var e,i,E,F,G,aa,ab,ac,ad,H,ae,I,l,n,af,o int32
var p,ag,q,ah,ai,J,K,L,aj,N,O,ak,al,am,an,ao int32
var ap,aq,ar int32
_=ab
c=0
P=m.G0
Q=m.G4
if P-Q<65536{goto h
}
R=m.G0
b=R-48
m.G0=b
if l0==0{goto d
}
S= *_i32(a,uint32(l0))
switch S-1{case 0:goto i
case 1:goto j
default:}
d:m.G0=b+48
return
h:base.Wasm_trap_unreachable()
for{}
a:E= *_i32(a,uint32(l0)+196)
if E!=0{goto k
}
l=d
n=e
l:if n!=0{o=l
p=n
goto e
}
af= *_i32(a,uint32(l0)+48)
o=l
p=af
e: *_i32(a,uint32(b)+12)=l9
*_i32(a,uint32(b)+8)=l8
*_i32(a,uint32(b)+4)=l7
*_i32(a,uint32(b))=l6
ag=m.G0
q=ag-16
m.G0=q
ah= *_i32(a,uint32(l0)+52)
if ah==2{goto f
}
if l1!=1{goto m
}
J=12
n:K= *_i32(a,uint32(J+l0))
L= *_i32(a,uint32(l0)+16)
if K|L!=0{goto o
}
aj= *(*int32)(unsafe.Add(a,_consts[99]))
N=aj
O=28160032
p:ak= *_i32(a,uint32(O))
*_i32(a,uint32(q)+12)=b
al=Fn15150(m,L,N,ak,l0,h,17,l2,l1,p,o,l6,l7,l8,0,i,l5,b)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
if 0<=al{goto f
}
*_i32(a,uint32(l0)+52)=2
an= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=an+1
ao= *_i32(a,uint32(l0)+16)
ap= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(l0)+4)
Fn15147(m,ao,ap,aq,17,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
f:m.G0=q+16
goto d
b:D=0
h=D
d=f
e=g
i=D
goto a
i: *_i32(a,uint32(b)+28)=l9
*_i32(a,uint32(b)+24)=l8
*_i32(a,uint32(b)+20)=l7
*_i32(a,uint32(b)+16)=l6
Fn15910(m,l0,l3,l2,l1,l6,l7,l8,l5,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
goto d
j:if l4==0{goto q
}
x= *_i32(a,uint32(l0)+24)
if x!=0{goto r
}
y= *_i32(a,uint32(l0)+40)
if y==0{f=l4
g=c
goto b
}
z= *_i32(a,uint32(y)+36)
if z==0{f=l4
g=c
goto b
}
Y= *_i32(a,uint32(z)+4)
A=0
B=l4
C=Y
s:h=A
d=B
e=C
i=c
goto a
q:r=0
if l3!=0{h=l3
d=r
e=c
i=c
goto a
}
T= *_i32(a,uint32(l0)+96)
if T<0{goto g
}
s= *_i32(a,uint32(l0)+108)
if s==0{goto g
}
t= *_i32(a,uint32(s)+4)
if t!=0{h=t
d=r
e=c
i=c
goto a
}
g:u= *_i32(a,uint32(l0)+40)
if u==0{goto t
}
k=0
j= *_i32(a,uint32(u)+36)
if j==k{goto u
}
v= *_i32(a,uint32(j)+4)
w= *_i32(a,uint32(l0)+108)
if w!=0{goto v
}
V= *_i32(a,uint32(j)+32)
W= *_i32(a,uint32(j)+28)
h=k
d=W
e=v
i=V
goto a
t:f=0
g=c
goto b
u:A=k
B=0
C=c
goto s
v:U= *_i32(a,uint32(w)+8)
f=U
g=v
goto b
r:X= *_i32(a,uint32(x)+72)
f=l4
g=X
goto b
c:return
k:if d!=0{goto w
}
F=0
x:if F!=0{o=d
p=e
goto e
}
G=0
*_i32(a,uint32(b)+44)=G
*_i32(a,uint32(b)+40)=G
aa= *_i32(a,uint32(l0)+200)
ab=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,aa,b+40,b+44)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
ad= *_i32(a,uint32(b)+40)
if e!=0{goto y
}
H=ad
z:ae= *_i32(a,uint32(b)+44)
if d!=0{goto A
}
I=ae
B:l=I
n=H
goto l
w:F=e
goto x
y:H=e
goto z
A:I=d
goto B
m: *_i32(a,uint32(l0)+52)=l2
ai= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ai+1
J=8
goto n
o:N=K
O=l0+4
goto p
}
func Fn15956(m*base.Module,l0 int32)int32{a:=m.M
var g,b,u,v,w,x,h,y,z,o,c,A,B,C,p,f int32
var D,q,E,i,F,G,H,I,J,K,r,s,L,j,N,k int32
var O,P,Q,R,S,T,U,V,W,X,Y,l,Z,aa,t,d int32
var ab,ac,ad,ae,af,e,n,ag,ah,ai,aj,ak,al,am int32
g= *_i32(a,uint32(l0)+96)
b= *_i32(a,uint32(l0)+104)
if b<g{goto g
}
if b<=g{goto h
}
L= *_i32(a,uint32(l0)+100)
j= *_i32(a,uint32(L+g<<2))
if j!=0{goto i
}
c:N= *(*int32)(unsafe.Add(a,_consts[100]))
k=m.T0[N].(func(*base.Module,int32)int32)(m,84)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k!=0{goto j
}
*_i32(a,uint32(l0)+52)=2
P= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=P+1
Q= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0)+4)
Fn15147(m,Q,R,S,17,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b: *_i32(a,uint32(l0)+108)=0
Fn15891(m,l0,8779725,9554927)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return-1
g:u=Fn15578(m,9716496)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn15592(m,u,9052525)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=Fn15592(m,w,9822789)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0))
switch z-1{case 0:goto k
case 1:o=1818
goto d
default:}
l:if h==0{goto b
}
B= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[B].(func(*base.Module,int32))(m,h)
a=m.M
C=m.ExcPending
if C==0{goto b
}
a:return 0
d:c=0
Fn15894(m,l0,2,o,c,c,h,8705741,c,c,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto l
k:o=3069
goto d
m: *_i32(a,uint32(l0)+52)=2
ah= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ah+1
ai= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+4)
Fn15147(m,ai,aj,ak,17,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
e:n=0
base.MemoryFill(m,e+4,n,int32(80))
*_i32(a,uint32(e))=1
*_i32(a,uint32(l0)+168)=n
*_i32(a,uint32(l0)+108)=e
ag= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(e)+48)=ag
return n
j:ae= *_i32(a,uint32(l0)+100)
af= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(ae+af<<2))=k
e=k
goto e
i:U= *_i32(a,uint32(j)+12)
if U==0{e=j
goto e
}
V=Fn15578(m,9716496)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn15592(m,V,9053197)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=Fn15592(m,X,9822789)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0))
switch aa-1{case 0:goto n
case 1:t=1818
goto f
default:}
o:if l==0{goto b
}
ac= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[ac].(func(*base.Module,int32))(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
h:if b<=0{goto p
}
if 536870911<uint32(b){goto m
}
p=1
f=int32(uint32(b+p)>>(uint(p)%32))+b
q:D= *_i32(a,uint32(l0)+100)
q=f<<2
E= *(*int32)(unsafe.Add(a,_consts[101]))
i=m.T0[E].(func(*base.Module,int32,int32)int32)(m,D,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if i==0{goto r
}
*_i32(a,uint32(l0)+104)=f
*_i32(a,uint32(l0)+100)=i
if f<=b{goto c
}
r=b<<2
s=q-r
if s==0{goto c
}
base.MemoryFill(m,r+i,int32(0),s)
goto c
p:f=10
goto q
r: *_i32(a,uint32(l0)+52)=2
G= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=G+1
H= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0)+4)
Fn15147(m,H,I,J,17,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
f:d=0
Fn15894(m,l0,2,t,d,d,l,8705741,d,d,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto o
n:t=3069
goto f
}
func Fn16652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32)int32{a:=m.M
var d,w,x,y,k,z,A,B,C,D,E,F,G,e,H,I int32
var J,K,L,l,n,N,o,p,q,O,P,f,Q,r,R,c int32
var S,T,U,V,g,s,W,X,Y,t,Z,aa,h,ab,ac,ad int32
var ae,af,u,ag,ah,i,ai,aj,ak,al,am,an,b,j,ao,v int32
d=Fn18082(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d<=0{goto i
}
k= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(k))
A= *_i32(a,uint32(k)+672)
B=Fn16642(m,z,A,l1,l5,l7,l8,l6,d,l9,d,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto j
}
F=Fn18072(m,l2,9260975)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l3!=855{goto d
}
if l4==0{goto d
}
if F==0{goto d
}
e=Fn18082(m,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<e{goto k
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133211,388,8438239)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:b=786691
c:j=0
Fn16899(m,l0,80,b,j,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v=j
l:return v
a:return 0
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9133211,370,8438239)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=524294
goto c
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
f:if uint32(g)<17{goto g
}
s=Fn18826(m,g,9133211,437)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l12))=s
if s!=0{goto g
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133211,439,8438239)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=786688
goto c
h:V= *_i32(a,uint32(l13))
g=V
goto f
k: *_i32(a,uint32(l14))=e
*_i32(a,uint32(l13))=e
U= *_i32(a,uint32(l0)+680)
*_i32(a,uint32(l11))=U
goto h
d:K= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l11))=K
if l2==0{goto m
}
L= *_i32(a,uint32(l2)+16)
l=L&983047
n:if l==7{goto o
}
*_i32(a,uint32(l14))=16
if l2==0{goto p
}
R= *_i32(a,uint32(l2)+12)
c=R
q:if 0<=c{goto r
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9133211,429,8438239)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=524294
goto c
m:l=0
goto n
o: *_i32(a,uint32(l13))=12
n= *_i32(a,uint32(l0)+608)
if n!=0{f=n
goto e
}
N= *_i32(a,uint32(l0)+1896)
o= *_i32(a,uint32(N)+716)
if o!=0{f=o
goto e
}
p= *_i32(a,uint32(l0)+1900)
if p!=0{goto s
}
t:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9133211,411,8438239)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=524294
goto c
e:Q= *_i32(a,uint32(f)+24)
if Q&196608!=0{goto u
}
r=16
v: *_i32(a,uint32(l14))=r
goto h
s:q= *_i32(a,uint32(p)+716)
if q!=0{f=q
goto e
}
goto t
u:r=8
goto v
p:c=0
goto q
r: *_i32(a,uint32(l13))=c
g=c
goto f
g:t= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(t))
aa= *_i32(a,uint32(t)+672)
h=0
ab= *_i32(a,uint32(l11))
ac=Fn16642(m,Z,aa,l1,l9,24122142,3,h,h,l10,ab,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto w
}
u= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(u))
ah= *_i32(a,uint32(u)+672)
i=0
ai= *_i32(a,uint32(l12))
aj= *_i32(a,uint32(l13))
ak=Fn16642(m,ag,ah,l1,l9,24122153,2,i,i,ai,aj,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{v=1
goto l
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
w:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
goto b
}
func Fn16700(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,H,I,s,J,K,i,L,N,j,O,t,P,k,Q,R int32
var e,S,c,u,l,f,T,U,v,V,w,x,b,g,n,o int32
var W,X,y,Y,Z,z,A,B,h,p,d,C,D,aa,ab,ac int32
var E,ad,ae,af,F,ag int32
var q,r int64
G=m.G0
H=m.G4
if G-H<65536{goto h
}
I=m.G0
m.G0=I-32
if uint32(l1)<2{goto i
}
s=0
j:if s!=0{c=0
goto c
}
J= *_i32(a,uint32(l0)+2500)
K= *_i32(a,uint32(l0)+8)
if K!=0{goto k
}
i=12
l:L= *_i32(a,uint32(l0)+2484)
N= *_i32(a,uint32(l0)+12)
j=J+(i+L)+base.B2i32(N==772)
O=int32(*_u8(a,uint32(l0)+50))
if O&2!=0{goto d
}
t= *_i32(a,uint32(l0)+2672)
if t==0{e=j+1104
goto e
}
P= *_i32(a,uint32(l0)+2660)
k=0
Q=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,P,15,k,k,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto d
}
e=j+1104
e:S=int32(*_u8(a,uint32(l0)+49))
if S&8!=0{c=e
goto c
}
c=e+i+80
c:u=0
if l1==u{h=u
goto b
}
l= *_i32(a,uint32(l0)+60)
if l2!=0{goto m
}
f=c
n:T= *_i32(a,uint32(l0)+68)
if f!=T{goto o
}
if l!=0{w=l
goto p
}
q:v=Fn18826(m,f,9125522,196)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if v==0{goto f
}
w=v
p:q=0
*_i64(a,uint32(l0)+64)=q
*_i64(a,uint32(l0)+80)=q
*_i64(a,uint32(l0)+72)=q
*_i32(a,uint32(l0)+60)=w
*_i32(a,uint32(l0)+68)=f
x=1
if l1==x{h=x
goto b
}
b=l0+96
g=1
r:n=b-8
o= *_i32(a,uint32(n))
W= *_i32(a,uint32(b))
if c!=W{goto s
}
if o!=0{z=o
goto g
}
t:y=Fn18826(m,c,9125522,196)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if y!=0{z=y
goto g
}
Z= *_i32(a,uint32(l0)+988)
if uint32(g)<=uint32(Z){goto f
}
*_i32(a,uint32(l0)+988)=g
f:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9125522,205,8669558)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn16699(m,l0,-1,524303)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
F=0
u:ag=m.G0
m.G0=ag+32
return F
h:base.Wasm_trap_unreachable()
for{}
i:s=l2
goto j
k:i=21
goto l
d:e=j+80
goto e
a:return 0
b:p= *_i32(a,uint32(l0)+988)
if uint32(h)<uint32(p){goto v
}
w: *_i32(a,uint32(l0)+988)=l1
F=1
goto u
m:f=l2
goto n
o:Fn18829(m,l,9125522,190)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+60)=0
goto q
x:h=l1
goto b
g:A=4
r=0
*_i64(a,uint32(b-A))=r
*_i32(a,uint32(n))=z
*_i64(a,uint32(b+12))=r
*_i64(a,uint32(b+A))=r
*_i32(a,uint32(b))=c
B=g+1
if l1!=B{b=b+28
g=B
goto r
}
goto x
s:Fn18829(m,o,9125522,190)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(n))=0
goto t
v:d=p*28+l0+32
C=p
y:D=d+20
aa= *_i32(a,uint32(D))
if aa!=0{goto z
}
ab= *_i32(a,uint32(d))
Fn18829(m,ab,9125522,136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
A: *_i32(a,uint32(d))=0
E=C-1
if uint32(h)<uint32(E){d=d-28
C=E
goto y
}
goto w
z: *_i32(a,uint32(D))=0
goto A
}
func Fn16935(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,ak,k,al,am,Q,I,R,an,ao,J,l,S,T,U,K int32
var ap,h,aq,V,b,ar,W,as,at,L,n,au,av,N,o,aw int32
var X,Y,ax,ay,az,Z,aa,ab,aA,c,aB,aC,aD,aE,aF,aG int32
var aH,O,p,ac,q,ad,r,ae,P,af,i,aI,aJ,aK,aL,aM int32
var aN,aO,s,j int32
var d,t,u,v,w,x,y,z,ag,e,ah,f,A,B,C,D int64
var E,F,G,ai,g,aj int64
H=0
ak=m.G0
k=ak-16
m.G0=k
if l2==257{goto f
}
al=Fn18860(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto f
}
j=H
b:m.G0=k+16
return j
f:Q=k+12
I=0
if Q==I{J=I
goto g
}
R= *_i32(a,uint32(l1)+20)
if R==0{J=I
goto g
}
an= *_i32(a,uint32(l1)+12)
ao= *_i32(a,uint32(R)+12)
*_i32(a,uint32(Q))=an-ao
J=1
g:if J==0{j=H
goto b
}
l= *_i32(a,uint32(k)+12)
if l<0{j=H
goto b
}
if l2==257{goto l
}
*_i32(a,uint32(l0)+184)=0
*_i32(a,uint32(l0)+180)=l
S= *_i32(a,uint32(l0)+940)
T=l-12
*_i32(a,uint32(S)+304)=T
*_i32(a,uint32(S)+292)=T
if l2==3{goto h
}
m:U=base.B2i32(l2==257)
K=0
ap=m.G0
h=ap-16
m.G0=h
aq= *_i32(a,uint32(l0)+184)
if aq!=0{s=K
goto d
}
V= *_i32(a,uint32(l0)+180)
b=Fn18827(m,40,9123273,76)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if b==0{s=K
goto d
}
if V==0{L=K
goto i
}
W=Fn18826(m,V,9123273,80)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if W!=0{L=W
goto i
}
Fn18829(m,b,9123273,81)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e:s=0
d:m.G0=h+16
if s!=0{goto h
}
j=0
goto b
a:return 0
h:j=1
goto b
l: *_i32(a,uint32(l0)+184)=0
*_i32(a,uint32(l0)+180)=l
goto m
i: *_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+32)=L
n= *_i32(a,uint32(l0)+180)
if n!=0{goto n
}
o:N= *_i32(a,uint32(l0)+940)
o= *_i32(a,uint32(N)+292)
if l2==257{goto p
}
if o+12!=n{goto j
}
q: *_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+20)=U
*_i32(a,uint32(b)+16)=o
*_i32(a,uint32(b)+12)=0
Y=int32(*_u16(a,uint32(N)+296))
*_u16(a,uint32(b)+8)=uint16(Y)
ax=int32(*_u8(a,uint32(N)+288))
*_u8(a,uint32(b))=uint8(ax)
ay= *_i32(a,uint32(l0)+2724)
*_i32(a,uint32(b)+24)=ay
az= *_i32(a,uint32(l0)+2732)
*_i32(a,uint32(b)+28)=az
*_i64(a,uint32(h)+8)=0
Z=1
aa=Y<<(uint(Z)%32)-U
*_u8(a,uint32(h)+15)=uint8(aa)
ab=8
aA=int32(uint32(aa)>>(uint(ab)%32))
*_u8(a,uint32(h)+14)=uint8(aA)
c=Fn16304(m,h+ab,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if c==0{goto r
}
aH= *_i32(a,uint32(l0)+940)
O= *_i32(a,uint32(aH)+276)
p= *_i32(a,uint32(O))
if p!=0{goto s
}
*_i32(a,uint32(O))=c
i=c
c:if i!=0{s=Z
goto d
}
aI= *_i32(a,uint32(b)+32)
Fn18829(m,aI,9123273,109)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+36)
Fn18829(m,aK,9123273,110)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn18829(m,b,9123273,111)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn16305(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto e
n:au= *_i32(a,uint32(l0)+172)
av= *_i32(a,uint32(au)+4)
base.MemoryCopy(m,L,av,n)
goto o
j:Fn16928(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto e
p:aw= *_i32(a,uint32(l0)+36)
if aw==256{goto t
}
X=1
u:if X+o==n{goto q
}
goto j
t:X=3
goto u
r:aC= *_i32(a,uint32(b)+32)
Fn18829(m,aC,9123273,109)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+36)
Fn18829(m,aE,9123273,110)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn18829(m,b,9123273,111)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto e
v: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(q)+12)=c
i=c
goto c
k: *_i32(a,uint32(c)+12)=af
if P==0{goto w
}
*_i32(a,uint32(P)+12)=c
i=c
goto c
x:q=p
ad=ac
y:if ad==0{goto z
}
r= *_i32(a,uint32(q)+12)
if r==0{goto v
}
f= *_i64(a,uint32(r))
A=56
B=65280
C=40
D=16711680
E=24
F=4278190080
G=8
ai=f<<(uint(A)%64)|f&B<<(uint(C)%64)|(f&D<<(uint(E)%64)|f&F<<(uint(G)%64))|(int64(uint64(f)>>(uint(G)%64))&F|int64(uint64(f)>>(uint(E)%64))&D|(int64(uint64(f)>>(uint(C)%64))&B|int64(uint64(f)>>(uint(A)%64))))
g= *_i64(a,uint32(c))
aj=g<<(uint(A)%64)|g&B<<(uint(C)%64)|(g&D<<(uint(E)%64)|g&F<<(uint(G)%64))|(int64(uint64(g)>>(uint(G)%64))&F|int64(uint64(g)>>(uint(E)%64))&D|(int64(uint64(g)>>(uint(C)%64))&B|int64(uint64(g)>>(uint(A)%64))))
ae=base.B2i32(uint64(aj)<uint64(ai))-base.B2i32(uint64(ai)<uint64(aj))
if ae<=0{q=r
ad=ae
goto y
}
P=q
af=r
goto k
s:d= *_i64(a,uint32(p))
t=56
u=65280
v=40
w=16711680
x=24
y=4278190080
z=8
ag=d<<(uint(t)%64)|d&u<<(uint(v)%64)|(d&w<<(uint(x)%64)|d&y<<(uint(z)%64))|(int64(uint64(d)>>(uint(z)%64))&y|int64(uint64(d)>>(uint(x)%64))&w|(int64(uint64(d)>>(uint(v)%64))&u|int64(uint64(d)>>(uint(t)%64))))
e= *_i64(a,uint32(c))
ah=e<<(uint(t)%64)|e&u<<(uint(v)%64)|(e&w<<(uint(x)%64)|e&y<<(uint(z)%64))|(int64(uint64(e)>>(uint(z)%64))&y|int64(uint64(e)>>(uint(x)%64))&w|(int64(uint64(e)>>(uint(v)%64))&u|int64(uint64(e)>>(uint(t)%64))))
ac=base.B2i32(uint64(ah)<uint64(ag))-base.B2i32(uint64(ag)<uint64(ah))
if ac<=0{goto x
}
P=0
af=p
goto k
z:i=0
goto c
w: *_i32(a,uint32(O))=c
i=c
goto c
}
func Fn16976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,c,y,e,z,A,B,C,f,D,E,F,G,H int32
var I,J,g,K,L,h,N,O,i,P,Q,j,k,R,l,n int32
var o,p,S,T,q,U,r,s,V,W,X,Y,Z,aa,ab,ac int32
var t,ad,u,ae,af,ag,ah,ai,aj,ak,al,b,d,am int32
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
c=2
y= *_i32(a,uint32(l0)+116)
switch y-1{case 0:goto d
default:b=c
case 20:goto h
case 22:goto i
case 23:goto j
case 36:goto k
case 38:goto l
case 49:goto m
}
a:d=b
c:am=m.G0
m.G0=am+32
return d
g:base.Wasm_trap_unreachable()
for{}
e:ag= *_i32(a,uint32(k))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{goto n
}
aj= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(aj)+116)
al=int32(*_u8(a,uint32(ak)+40))
if al&8==0{b=c
goto a
}
*_i32(a,uint32(l0)+148)=0
d=2
goto c
d:u=1
ae=Fn16957(m,l0,u,u)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
b=ae
goto a
m:r= *_i32(a,uint32(l0)+224)
s= *_i32(a,uint32(l0)+168)
if base.B2i32(r&2048==0)&base.B2i32(s!=9)!=0{b=c
goto a
}
if r&8192==0{goto d
}
if s==12{goto d
}
V= *_i32(a,uint32(l0)+2232)
if V!=2{goto d
}
*_i32(a,uint32(l0)+168)=12
W= *_i32(a,uint32(l0)+12)
X= *_i32(a,uint32(W)+116)
Y= *_i32(a,uint32(X)+8)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l0,161)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z!=0{goto o
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
Fn17929(m,9123781,977,8806218)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
d=0
goto c
l:j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(j)+116)
R=int32(*_u8(a,uint32(k)+40))
if R&8!=0{goto f
}
l= *_i32(a,uint32(j))
if l<772{goto f
}
if l!=65536{b=c
goto a
}
f:n= *_i32(a,uint32(l0)+608)
o= *_i32(a,uint32(l0)+1896)
p= *_i32(a,uint32(o)+716)
if p==0{goto p
}
if n==p{goto e
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
Fn17929(m,9123781,946,8806218)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
q=0
Fn16899(m,l0,80,786691,q,q)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d=0
goto c
k:g= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(g)+116)
L=int32(*_u8(a,uint32(K)+40))
if L&8==0{goto q
}
*_i32(a,uint32(l0)+148)=0
d=2
goto c
j:H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H)+116)
J=int32(*_u8(a,uint32(I)+40))
if J&8==0{b=c
goto a
}
*_i32(a,uint32(l0)+148)=1
d=2
goto c
i:f=0
*_i32(a,uint32(l0)+72)=f
D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D)+116)
F=int32(*_u8(a,uint32(E)+40))
if F&8==f{b=c
goto a
}
Fn16280(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(l0)+148)=0
d=2
goto c
h:e=0
*_i32(a,uint32(l0)+72)=e
z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(z)+116)
B=int32(*_u8(a,uint32(A)+40))
if B&8==e{b=c
goto a
}
Fn16280(m,l0)
a=m.M
C=m.ExcPending
if C==0{d=2
goto c
}
b:return 0
q:h= *_i32(a,uint32(g))
if h<772{b=c
goto a
}
if h==65536{b=c
goto a
}
N= *_i32(a,uint32(l0)+uint32(_consts[102]))
if N!=0{b=c
goto a
}
O= *_i32(a,uint32(l0)+2136)
if O!=0{b=c
goto a
}
i=0
P=Fn16957(m,l0,i,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
d=P
goto c
p: *_i32(a,uint32(o)+716)=n
goto e
o:d=3
goto c
n:d=0
goto c
}
func Fn17013(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,c,d,x,y,z,f,A,n,o,B,C,g,p,q,D int32
var E,r,h,F,i,G,b,j,s,H,I,t,J,K,k,L int32
var N,O,P,Q,R,S,T,u,U,V,W,v,X,Y,Z,aa int32
var ab,ac,l,ad,e int32
w=m.G0
c=w-32
m.G0=c
if l1==0{goto c
}
if l2<=0{goto c
}
d= *_i32(a,uint32(l1))
if d==0{goto c
}
x=int32(*_i8(a,uint32(l2+d-1)))
if 0<=x{goto g
}
c:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122547,260,9197174)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn17930(m,13,216,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=f
b:m.G0=c+32
return e
g: *_i32(a,uint32(c)+24)=d
n=0
*_i32(a,uint32(c)+16)=n
*_i32(a,uint32(c)+28)=n
*_i32(a,uint32(c)+20)=l2
o=Fn19065(m,c+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o==0{goto h
}
v=Fn19055(m,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if l0!=0{goto i
}
j:aa= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aa+l2
e=v
goto b
a:return 0
e:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9122547,290,9197174)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=0
Fn17930(m,13,216,l,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=l
goto b
h:C=int32(*_u8(a,uint32(d)))
if C==128{goto e
}
if l2!=1{goto k
}
l:if l0==0{goto f
}
h= *_i32(a,uint32(l0))
if h==0{goto f
}
F=int32(*_u8(a,uint32(h)+20))
if F&1!=0{b=h
goto m
}
f:i=Fn18827(m,24,9122547,352)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if i==0{goto d
}
*_i32(a,uint32(i)+20)=1
b=i
m:j= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=0
if j!=0{goto n
}
o: *_i32(a,uint32(b)+12)=0
Fn18829(m,j,9122547,309)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t=Fn18826(m,l2,9122547,310)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t==0{goto p
}
K= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=K|8
k=t
q:if l2!=0{goto r
}
s:L=int32(*_u8(a,uint32(b)+20))
if L&4!=0{goto t
}
u: *_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+16)=k
*_i64(a,uint32(b))=0
if l0!=0{goto v
}
w: *_i32(a,uint32(l1))=l2+s
e=b
goto b
k:g=d
p=l2-1
x:q=g+1
D=int32(*_u8(a,uint32(q)))
if D==128{goto y
}
z:r=p-1
if r!=0{g=q
p=r
goto x
}
goto l
y:E=int32(*_i8(a,uint32(g)))
if 0<=E{goto e
}
goto z
d:e=0
goto b
p:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9122547,335,9197174)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=0
Fn17930(m,13,l2,u,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l0!=0{goto A
}
B:Fn17014(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
n:H= *_i32(a,uint32(b)+12)
if l2<=H{k=j
goto q
}
goto o
r:base.MemoryCopy(m,k,s,l2)
goto s
t:N= *_i32(a,uint32(b))
Fn18829(m,N,9122547,318)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+4)
Fn18829(m,P,9122547,319)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=R& -5
goto u
v: *_i32(a,uint32(l0))=b
goto w
A:V= *_i32(a,uint32(l0))
if V==b{goto d
}
goto B
i:Y= *_i32(a,uint32(l0))
Fn17014(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0))=v
goto j
}
func Fn17522(m*base.Module,l0 int32){a:=m.M
var p,S,T,r,s,t,U,V,W,X,Y,Z,aa,u,ab,v int32
var ac,d,ad,ae,af,w,f,k,ag,ah,ai,g,x,aj,y,z int32
var c,ak,A,al,B,C,am,an,D,ao,ap,aq,ar,as,e,at int32
var E,h,l,au,av,aw,b,ax,ay,az,aA,aB,aC,F,aD,G int32
var aE,aF,aG,aH,aI,aJ,H,aK,I,aL,J,aM,aN,aO,K,n int32
var L,aP,N,i,q,o,aQ,aR,aS,j,aT,aU,aV,aW,O,P int32
var aX,Q,aY,aZ,R,a0 int32
_,_,_,_=U,ad,aE,aV
p=0
if l0!=0{goto i
}
r=p
s=0
j:if l0!=0{goto k
}
t=0
l:U=Fn17932(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0))
X=Fn19065(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=22{goto m
}
v= *_i32(a,uint32(l0)+4)
if v==0{d=p
goto f
}
ac= *_i32(a,uint32(v)+20)
d=ac
f:ad=Fn17933(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d==0{goto n
}
af= *_i32(a,uint32(d))
w=af
o:if 0<w{goto p
}
q:z=0
if l0!=0{goto r
}
c=z
s:ak= *_i32(a,uint32(l0))
A=Fn19065(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if A==1059{goto t
}
B=0
u:if A==23{goto v
}
C=B
w:switch C-1{case 0:goto x
case 1:goto y
default:}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D=0
Fn17930(m,46,107,D,D)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=z
g:if e==0{goto z
}
at= *_i32(a,uint32(e))
E=at
A:if 0<E{goto B
}
C:aL= *_i32(a,uint32(l0))
J=Fn19065(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
switch J-22{case 0:goto D
case 1:goto E
default:}
if J!=1059{goto F
}
E:aO= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(aO)+4)
if K==0{goto h
}
n=K
G:L= *_i32(a,uint32(n))
if L==0{goto H
}
aP= *_i32(a,uint32(L))
N=aP
I:if N<=0{goto h
}
i=0
J:q= *_i32(a,uint32(n))
o=0
if q==o{j=o
goto c
}
if i<0{j=o
goto c
}
aQ= *_i32(a,uint32(q))
if aQ<=i{j=o
goto c
}
aR= *_i32(a,uint32(q)+4)
aS= *_i32(a,uint32(aR+i<<2))
j=aS
c:aT= *_i32(a,uint32(j))
if aT==0{goto K
}
L:O=i+1
P= *_i32(a,uint32(n))
if P==0{goto M
}
aX= *_i32(a,uint32(P))
Q=aX
N:if O<Q{i=O
goto J
}
h:return
i:S= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+8)
r=S
s=T
goto j
k:t=l0+8
goto l
a:return
m:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9132289,30,9056823)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u=0
Fn17930(m,46,108,u,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=p
goto f
n:w= -1
goto o
p:f=0
O:k=0
if d==k{g=k
goto d
}
if f<0{g=k
goto d
}
ag= *_i32(a,uint32(d))
if ag<=f{g=k
goto d
}
ah= *_i32(a,uint32(d)+4)
ai= *_i32(a,uint32(ah+f<<2))
g=ai
d:if g!=0{goto P
}
Q:x=f+1
if d==0{goto R
}
aj= *_i32(a,uint32(d))
y=aj
S:if x<y{f=x
goto O
}
goto q
P: *_i32(a,uint32(g)+44)=t
goto Q
R:y= -1
goto S
r:c=l0+8
goto s
y:ar= *_i32(a,uint32(l0)+4)
as= *_i32(a,uint32(ar)+8)
e=as
goto g
x:ap= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(ap)+8)
e=aq
goto g
t:B=2
goto u
v:C=1
goto w
z:E= -1
goto A
B:h=0
T:l=0
if e==l{b=l
goto e
}
if h<0{b=l
goto e
}
au= *_i32(a,uint32(e))
if au<=h{b=l
goto e
}
av= *_i32(a,uint32(e)+4)
aw= *_i32(a,uint32(av+h<<2))
b=aw
e:if b==0{goto b
}
ax= *_i32(a,uint32(b)+8)
switch ax{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
default:case 5:goto Y
}
b:H=h+1
if e==0{goto Z
}
aK= *_i32(a,uint32(e))
I=aK
aa:if H<I{h=H
goto T
}
goto C
Y:aI= *_i32(a,uint32(b)+4)
aJ= *_i32(a,uint32(aI)+4)
*_i32(a,uint32(aJ)+44)=c
goto b
X:aH= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aH)+24)=c
goto b
W:aG= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aG)+24)=c
goto b
U:az= *_i32(a,uint32(b)+4)
*_i32(a,uint32(az)+28)=c
aA= *_i32(a,uint32(b)+4)
aB= *_i32(a,uint32(aA)+16)
if c==0{goto ab
}
aC= *_i32(a,uint32(c))
F=aC
ac:if c==0{goto ad
}
aD= *_i32(a,uint32(c)+4)
G=aD
ae:aE=Fn20026(m,aB,F,G)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
V:ay= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ay)+28)=c
goto b
ab:F=0
goto ac
ad:G=0
goto ae
Z:I= -1
goto aa
F:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9133598,507,8598288)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
R=0
Fn17930(m,46,152,R,R)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return
D:aN= *_i32(a,uint32(l0)+4)
n=aN+12
goto G
H:N= -1
goto I
K:aU= *_i32(a,uint32(j)+4)
aV=Fn20026(m,aU,s,r)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto L
M:Q= -1
goto N
}
func Fn17651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aU,cz,d,j,cA,L,N,O,cB,aV,cC,P,u,aW,aX,aY int32
var Q,aZ,a0,R,S,a1,a2,T,U,a3,V,W,a4,X,Y,a5 int32
var a6,a7,a8,a9,ba,bb,bc,cD,Z,bd,be,aa,bf,ab,ac,bg int32
var ad,ae,bh,af,ag,bi,bj,ah,cE,n,cF,ai,bk,b,cG,aj int32
var cH,cI,cJ,cK,ak,cL,h,cM,bl,bm,v,k,cN,cO,cP,cQ int32
var cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,bn,bo,w,c1,c2,bp int32
var c3,c4,c5,al,am,an,c6,bq,c7,ao,x,br,bs,bt,ap,bu int32
var bv,aq,ar,bw,bx,as,at,by,au,av,bz,aw,ax,bA,bB,bC int32
var bD,bE,bF,bG,bH,c8,ay,bI,bJ,az,bK,aA,aB,bL,aC,aD int32
var bM,aE,aF,bN,bO,q,y,c9,bP,da,bQ,db,bR,aG,dc,c int32
var bS,bT,z,A,dd,de,o,p,i,aH,bU,aI,bV,r,s,bW int32
var bX,aJ,bY,bZ,aK,b0,b1,b2,b3,b4,B,df,b5,aL,b6,aM int32
var b7,aN,b8,b9,ca,cb,cc,C,cd,dg,D,ce,cf,aO,aP,E int32
var cg,ch,dh,F,ci,cj,di,G,ck,cl,cm,cn,t,co,dj,H int32
var cp,aQ,aR,I,cq,cr,dk,J,cs,ct,dl,K,cu,cv,cw,l int32
var cx,cy,dm,dn,aS,do,dp,dq,aT,dr,e,f,g,ds,dt,du int32
var dv,dw,dx int32
aU=0
cz=m.G0
d=cz-240
m.G0=d
j=Fn17984(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
L=0
N= *_i32(a,uint32(l1)+4)
O=N-1
cB=int32(*_u8(a,uint32(l1)+16))
if cB&4!=0{goto h
}
if N==0{goto i
}
cD= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(cD+O<<2))
bd=0
be=16
aa=int32(uint32(Z)>>(uint(be)%32))
if aa!=0{goto j
}
bf=bd
k:if aa!=0{goto l
}
ab=Z
m:ac=int32(uint32(ab)>>8)
if ac!=0{goto n
}
bg=0
o:if ac!=0{goto p
}
ad=ab
q:ae=int32(uint32(ad)>>4)
if ae!=0{goto r
}
bh=0
s:if ae!=0{goto t
}
af=ad
u:ag=int32(uint32(af)>>2)
if ag!=0{goto v
}
bi=0
w:if ag!=0{goto x
}
bj=af
y:ah=O<<5|base.B2i32(Z!=bd)|bf|bg|bh|bi+base.B2i32(1<uint32(bj))
e:cE=base.I32_div_s(ah+7,int32(8))
n=cE+1
if l5==0{goto z
}
cF= *_i32(a,uint32(l5)+48)
ai=cF
A:if j==0{goto B
}
b=Fn18826(m,n,9132514,319)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if b==0{goto C
}
cH=255
*_u8(a,uint32(b))=uint8(cH)
cI=Fn17320(m,l2,d+16,96,0,1)
a=m.M
if cI<0{goto D
}
h=Fn18003(m,ai,9409721,0)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if h!=0{goto E
}
Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9132514,338,8689774)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aT=0
Fn17930(m,3,120,aT,aT)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
e=0
f=aT
g=b
b:Fn17985(m,j)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17981(m,e)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
Fn18831(m,g,n,9132514,390)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn18832(m,d+112,64)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn18832(m,d+176,64)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn18832(m,d+16,96)
a=m.M
dx=m.ExcPending
if dx==0{m.G0=d+240
return f
}
a:return 0
h:aV= *_i32(a,uint32(l1)+8)
if 0<aV{goto F
}
bb=L
G:if N!=0{goto H
}
bc=0
I:ah=bc
goto e
F:cC= *_i32(a,uint32(l1))
P=cC
u=O
aW=L
aX=aV
aY=L
J:if u!=0{goto K
}
Q= -1
L:aZ=0
a0=16
R= *_i32(a,uint32(P))
S=int32(uint32(R)>>(uint(a0)%32))
if S!=0{goto M
}
a1=aZ
N:a2=0
if S!=0{goto O
}
T=R
P:U=int32(uint32(T)>>8)
if U!=0{goto Q
}
a3=a2
R:if U!=0{goto S
}
V=T
T:W=int32(uint32(V)>>4)
if W!=0{goto U
}
a4=0
V:if W!=0{goto W
}
X=V
X:Y=int32(uint32(X)>>2)
if Y!=0{goto Y
}
a5=0
Z:if Y!=0{goto aa
}
a6=X
ab:if u!=0{goto ac
}
a7=a1|base.B2i32(R!=a2)|a3|a4|a5+base.B2i32(1<uint32(a6))
ad:a8=(Q^-1)&32+aW+a7
a9=1
ba=aX-a9
if ba!=0{P=P+4
u=u-a9
aW=a8
aX=ba
aY=Q
goto J
}
bb=a8
goto G
K:Q=aY
goto L
M:a1=a0
goto N
O:T=S
goto P
Q:a3=8
goto R
S:V=U
goto T
U:a4=4
goto V
W:X=W
goto X
Y:a5=2
goto Z
aa:a6=Y
goto ab
ac:a7=aZ
goto ad
H:bc=bb
goto I
i:ah=0
goto e
j:bf=be
goto k
l:ab=aa
goto m
n:bg=8
goto o
p:ad=ac
goto q
r:bh=4
goto s
t:af=ae
goto u
v:bi=2
goto w
x:bj=ag
goto y
z:ai=0
goto A
B:bk=0
e=bk
f=bk
g=aU
goto b
C:aj=0
e=aj
f=aj
g=aj
goto b
D:Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9132514,332,8689774)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
ak=0
Fn17930(m,3,117,ak,ak)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
e=0
f=ak
g=b
goto b
E:bl=aU
ae:bm=0
*_u8(a,uint32(d)+15)=uint8(bm)
if base.B2i32(uint32(n)<2)==bm{goto af
}
ag:c3=Fn17317(m,b,n,l0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto ah
}
c5= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=c5|4
al=0
am= *_i32(a,uint32(l1)+4)
an=am-1
c6=int32(*_u8(a,uint32(l1)+16))
if c6&4!=0{goto ai
}
if am==0{goto aj
}
c8= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(c8+an<<2))
bI=0
bJ=16
az=int32(uint32(ay)>>(uint(bJ)%32))
if az!=0{goto ak
}
bK=bI
al:if az!=0{goto am
}
aA=ay
an:aB=int32(uint32(aA)>>8)
if aB!=0{goto ao
}
bL=0
ap:if aB!=0{goto aq
}
aC=aA
ar:aD=int32(uint32(aC)>>4)
if aD!=0{goto as
}
bM=0
at:if aD!=0{goto au
}
aE=aC
av:aF=int32(uint32(aE)>>2)
if aF!=0{goto aw
}
bN=0
ax:if aF!=0{goto ay
}
bO=aE
az:q=an<<5|base.B2i32(ay!=bI)|bK|bL|bM|bN+base.B2i32(1<uint32(bO))
f:if q<0{goto d
}
y=int32(uint32(q)>>5)
c9= *_i32(a,uint32(l0)+4)
if c9<=y{goto d
}
bP=q&31
if bP==0{goto aA
}
*_i32(a,uint32(l0)+4)=y+1
da= *_i32(a,uint32(l0))
bQ=da+y<<2
db= *_i32(a,uint32(bQ))
bR= -1
*_i32(a,uint32(bQ))=db&int32(int64(bR<<(uint(bP)%32))^int64(bR))
d:aG=0
dc=m.G0
c=dc-16
if l1!=0{goto aB
}
bS=aG
aC:if bS==0{goto aD
}
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(l0))
dd=int32(*_u8(a,uint32(l0)+16))
if dd&4==0{goto aE
}
aF:o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l1)+4)
if o<p{goto aG
}
i=p
aH:if i<=0{C=aG
goto aI
}
aH=A
bU=aG
aI=z
bV=i
aJ:r= *_i32(a,uint32(aH))
s= *_i32(a,uint32(aI))
bW=r^s
bX=31
aJ=(r-s^s|bW^r)>>(uint(bX)%32)
*_i32(a,uint32(c)+12)=aJ
bY= -1
bZ=aJ^bY
*_i32(a,uint32(c)+12)=bZ
aK=(s^(r^(s-r)|bW))>>(uint(bX)%32)
*_i32(a,uint32(c)+12)=aK
b0=aK^bY
*_i32(a,uint32(c)+12)=b0
b1=1
b2=b0&(aJ|bU&bZ)|aK&b1
b3=4
b4=bV-b1
if b4!=0{aH=aH+b3
bU=b2
aI=aI+b3
bV=b4
goto aJ
}
C=b2
aI:if o<=p{t=C
goto g
}
cd=o-i
if cd&1!=0{goto aK
}
aO=C
aP=i
aL:if cd==1{t=aO
goto g
}
E=A+aP<<2
cg=o-aP
ch=aO
aM:dh= *_i32(a,uint32(E))
if dh!=0{goto aN
}
F= -1
aO: *_i32(a,uint32(c)+12)=F
ci= -1
cj=F^ci
*_i32(a,uint32(c)+12)=cj
di= *_i32(a,uint32(E+4))
if di!=0{goto aP
}
G=ci
aQ: *_i32(a,uint32(c)+12)=G
ck=G^ -1
*_i32(a,uint32(c)+12)=ck
cl=1
cm=ck&cl|G&(cj&cl|ch&F)
cn=cg-2
if cn!=0{E=E+8
cg=cn
ch=cm
goto aM
}
t=cm
g:if p<=o{l=t
goto c
}
co=p-i
if co&1!=0{goto aR
}
aQ=t
aR=i
aS:if co==1{l=aQ
goto c
}
I=z+aR<<2
cq=p-aR
cr=aQ
aT:dk= *_i32(a,uint32(I))
if dk!=0{goto aU
}
J= -1
aV: *_i32(a,uint32(c)+12)=J
cs= -1
ct=J^cs
*_i32(a,uint32(c)+12)=ct
dl= *_i32(a,uint32(I+4))
if dl!=0{goto aW
}
K=cs
aX: *_i32(a,uint32(c)+12)=K
cu=K^ -1
*_i32(a,uint32(c)+12)=cu
cv=cu|K&(ct|cr&J)
cw=cq-2
if cw!=0{I=I+8
cq=cw
cr=cv
goto aT
}
l=cv
c:cx=l
aY:if cx<0{goto aZ
}
cy=bl+1
if cy!=64{bl=cy
goto ae
}
Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9132514,385,8689774)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
aS=0
Fn17930(m,3,786691,aS,aS)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
e=h
f=aS
g=b
goto b
af:v=1
a0:k=0
cN=Fn19278(m,ai,d+176,64,k)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN<=0{e=h
f=k
g=b
goto b
}
cP=Fn17991(m,j,h)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP==0{e=h
f=k
g=b
goto b
}
cR=Fn17992(m,j,d+15,1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{e=h
f=k
g=b
goto b
}
cT=Fn17992(m,j,d+16,96)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==0{e=h
f=k
g=b
goto b
}
cV=Fn17992(m,j,l3,l4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{e=h
f=k
g=b
goto b
}
cX=Fn17992(m,j,d+176,64)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{e=h
f=k
g=b
goto b
}
cZ=Fn17994(m,j,d+112,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ==0{e=h
f=k
g=b
goto b
}
bn=64
bo=n-v
if uint32(bn)<=uint32(bo){goto a1
}
w=bo
a2:if w!=0{goto a3
}
a4:c1=int32(*_u8(a,uint32(d)+15))
c2=c1+1
*_u8(a,uint32(d)+15)=uint8(c2)
bp=w+v
if uint32(bp)<uint32(n){v=bp
goto a0
}
goto ag
a1:w=bn
goto a2
a3:base.MemoryCopy(m,b+v,d+112,w)
goto a4
ah:e=h
f=0
g=b
goto b
ai:bq= *_i32(a,uint32(l1)+8)
if 0<bq{goto a5
}
bG=al
a6:if am!=0{goto a7
}
bH=0
a8:q=bH
goto f
a5:c7= *_i32(a,uint32(l1))
ao=c7
x=an
br=al
bs=bq
bt=al
a9:if x!=0{goto ba
}
ap= -1
bb:bu=0
bv=16
aq= *_i32(a,uint32(ao))
ar=int32(uint32(aq)>>(uint(bv)%32))
if ar!=0{goto bc
}
bw=bu
bd:bx=0
if ar!=0{goto be
}
as=aq
bf:at=int32(uint32(as)>>8)
if at!=0{goto bg
}
by=bx
bh:if at!=0{goto bi
}
au=as
bj:av=int32(uint32(au)>>4)
if av!=0{goto bk
}
bz=0
bl:if av!=0{goto bm
}
aw=au
bn:ax=int32(uint32(aw)>>2)
if ax!=0{goto bo
}
bA=0
bp:if ax!=0{goto bq
}
bB=aw
br:if x!=0{goto bs
}
bC=bw|base.B2i32(aq!=bx)|by|bz|bA+base.B2i32(1<uint32(bB))
bt:bD=(ap^-1)&32+br+bC
bE=1
bF=bs-bE
if bF!=0{ao=ao+4
x=x-bE
br=bD
bs=bF
bt=ap
goto a9
}
bG=bD
goto a6
ba:ap=bt
goto bb
bc:bw=bv
goto bd
be:as=ar
goto bf
bg:by=8
goto bh
bi:au=at
goto bj
bk:bz=4
goto bl
bm:aw=av
goto bn
bo:bA=2
goto bp
bq:bB=ax
goto br
bs:bC=bu
goto bt
a7:bH=bG
goto a8
aj:q=0
goto f
ak:bK=bJ
goto al
am:aA=az
goto an
ao:bL=8
goto ap
aq:aC=aB
goto ar
as:bM=4
goto at
au:aE=aD
goto av
aw:bN=2
goto ax
ay:bO=aF
goto az
aA: *_i32(a,uint32(l0)+4)=y
goto d
aB:bS=l0
goto aC
aD:bT=0
cx=base.B2i32(l1==bT)-base.B2i32(l0==bT)
goto aY
bu:B= *_i32(a,uint32(l0)+4)
df= *_i32(a,uint32(l1)+4)
b5=B-df
if b5!=0{l=b5
goto c
}
aL=0
if B<=aL{l=aL
goto c
}
b6=B<<2-4
aM=b6+z
b7=B+1
aN=A+b6
bv:b8= *_i32(a,uint32(aN))
b9= *_i32(a,uint32(aM))
if b8==b9{goto bw
}
if uint32(b9)<uint32(b8){goto bx
}
cc= -1
by:l=cc
goto c
aE:de=int32(*_u8(a,uint32(l1)+16))
if de&4==0{goto bu
}
goto aF
aG:i=o
goto aH
bw:ca=4
cb=b7-1
if 2<=cb{aM=aM-ca
b7=cb
aN=aN-ca
goto bv
}
l=aL
goto c
bx:cc=1
goto by
aK:dg= *_i32(a,uint32(A+i<<2))
if dg!=0{goto bz
}
D= -1
bA: *_i32(a,uint32(c)+12)=D
ce=D^ -1
*_i32(a,uint32(c)+12)=ce
cf=1
aO=ce&cf|D&C
aP=i+cf
goto aL
bz:D=0
goto bA
aN:F=0
goto aO
aP:G=0
goto aQ
aR:dj= *_i32(a,uint32(z+i<<2))
if dj!=0{goto bB
}
H= -1
bC: *_i32(a,uint32(c)+12)=H
cp=H^ -1
*_i32(a,uint32(c)+12)=cp
aQ=cp|H&t
aR=i+1
goto aS
bB:H=0
goto bC
aU:J=0
goto aV
aW:K=0
goto aX
aZ:e=h
f=1
g=b
goto b
}
func Fn17961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,I,c,q,g,r,J,K,L,N,O,s,t,P,Q int32
var u,R,v,w,S,T,x,U,j,V,W,X,Y,Z,y,z int32
var aa,ab,A,ac,B,ad,ae,af,k,ag,ah,ai,aj,C,l,ak int32
var D,al,am,an,ao,ap,aq,e,f,ar,h,E,i,as,at,n int32
var F,o,au,av,aw,G,ax,ay,az,aA,aB,d,aC,aD,aE,H int32
var aF,aG,aH int32
p=0
b= *_i32(a,uint32(l0)+40)
if l0==p{goto g
}
I= *_i32(a,uint32(l0)+44)
c=I
h:if c!=0{goto i
}
q=p
j:if q==0{goto k
}
g=1
switch l1-g{case 0:goto l
case 1:goto m
case 2,3,4,5,6,7,8:goto n
case 9:goto o
case 10:goto p
case 11:d=g
goto b
case 12:goto q
default:}
if l1==101{goto r
}
n:aA=Fn17205(m,c,l1,l2,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=aA
b:return d
g:c=0
goto h
i:q=b
goto j
k:return base.B2i32(l1==2)
r:aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aC& -16
aD=Fn17205(m,c,101,l2,l3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
H= *_i32(a,uint32(l0)+44)
aF= *_i32(a,uint32(H)+32)
*_i32(a,uint32(l0)+32)=aF
aG= *_i32(a,uint32(l0)+28)
aH= *_i32(a,uint32(H)+28)
*_i32(a,uint32(l0)+28)=aG|aH&15
return aD
p:af= *_i32(a,uint32(b)+16)
if af!=1{goto d
}
k=b+32
c:ag= *_i32(a,uint32(b)+2568)
ah= *_i32(a,uint32(b)+2572)
if ag==ah{goto s
}
t:C=0
l=Fn17957(m,l0,C,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l<0{d=l
goto b
}
if l!=0{goto c
}
D=0
al= *_i32(a,uint32(b)+2568)
am= *_i32(a,uint32(b)+2572)
if al!=am{d=D
goto b
}
an= *_i32(a,uint32(b))
ao= *_i32(a,uint32(b)+4)
if an==ao{goto c
}
d=D
goto b
o:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+4)
if y<z{goto u
}
B=y-z
if 0<B{d=B
goto b
}
ad=Fn17205(m,c,10,l2,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return ad
q:s= *_i32(a,uint32(b)+2568)
t= *_i32(a,uint32(b)+2572)
if uint32(s)<uint32(t){goto v
}
v= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
if v<w{goto w
}
j=v-w+(s-t)
if j==0{goto x
}
if 0<j{d=j
goto b
}
e:Y=Fn17205(m,c,13,l2,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return Y
m:L= *_i32(a,uint32(b)+24)
if L<=0{d=g
goto b
}
N=Fn17205(m,c,2,l2,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return N
l:r=1
*_i32(a,uint32(b)+24)=r
*_i64(a,uint32(b)+2568)=0
*_i64(a,uint32(b)+16)=4294967296
J=Fn17205(m,c,r,l2,l3)
a=m.M
K=m.ExcPending
if K==0{return J
}
a:return 0
v:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9135073,543,8785778)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u=0
Fn17930(m,32,786691,u,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return-1
w:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9135073,547,8785778)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
x=0
Fn17930(m,32,786691,x,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return-1
x:V= *_i32(a,uint32(b)+16)
if V==0{goto e
}
W= *_i32(a,uint32(b)+28)
X= *_i32(a,uint32(W))
if X==0{goto e
}
d=g
goto b
u:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9135073,560,8785778)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
A=0
Fn17930(m,32,786691,A,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return-1
d:au= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=au& -16
av=Fn17205(m,c,11,l2,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G= *_i32(a,uint32(l0)+44)
ax= *_i32(a,uint32(G)+32)
*_i32(a,uint32(l0)+32)=ax
ay= *_i32(a,uint32(l0)+28)
az= *_i32(a,uint32(G)+28)
*_i32(a,uint32(l0)+28)=ay|az&15
return av
y:ap= *_i32(a,uint32(b)+28)
aq= *_i32(a,uint32(ap))
if aq==0{goto d
}
e=0
*_i32(a,uint32(b)+4)=e
f= *_i32(a,uint32(b)+28)
ar=m.G0
h=ar-16
m.G0=h
*_i32(a,uint32(h)+12)=e
E= *_i32(a,uint32(f))
if E==e{o=e
goto f
}
i=Fn18017(m,f,k,f+4,E,h+12)
a=m.M
if i==0{o=e
goto f
}
as=int32(*_u8(a,uint32(f)+88))
if as&1!=0{goto z
}
at=10
*_u8(a,uint32(k+i))=uint8(at)
n=i+1
A:F=0
*_u8(a,uint32(n+k))=uint8(F)
*_i32(a,uint32(f))=F
o=n
f: *_i32(a,uint32(b))=o
m.G0=h+16
goto c
s:ai= *_i32(a,uint32(b))
aj= *_i32(a,uint32(b)+4)
if ai==aj{goto y
}
goto t
z:n=i
goto A
}
func Fn18218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,ca,k,v,cb,cc,cd,ce,g,b,cf,cg,ch,aM,ci,cj int32
var ck,c,cl,aN,cm,h,cn,p,co,j,cp,q,aO,cq,cr,l int32
var w,x,y,cs,aP,ct,z,r,aQ,aR,aS,A,aT,aU,B,C int32
var aV,aW,D,E,aX,F,G,aY,H,I,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,cu,J,a7,a8,K,a9,L,N,ba,O,P,bb,Q,R int32
var bc,bd,S,cv,n,T,U,V,cw,be,cx,W,s,bf,bg,bh int32
var X,bi,bj,Y,Z,bk,bl,aa,ab,bm,ac,ad,bn,ae,af,bo int32
var bp,bq,br,bs,bt,bu,bv,cy,ag,bw,bx,ah,by,ai,aj,bz int32
var ak,al,bA,am,an,bB,bC,ao,cz,ap,cA,cB,o,aq,ar,as int32
var cC,bD,cD,at,t,bE,bF,bG,au,bH,bI,av,aw,bJ,bK,ax int32
var ay,bL,az,aA,bM,aB,aC,bN,bO,bP,bQ,bR,bS,bT,bU,cE int32
var aD,bV,bW,aE,bX,aF,aG,bY,aH,aI,bZ,aJ,aK,b0,b1,aL int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,cZ,b2,b3,c0,c1,c2,c3,c4,c5,b4,c6,c7 int32
var c8,c9,da,db,dc,b5,u,d,e,f,dd,de,b6,df,dg,dh int32
var b7,b8,b9,di,dj int32
i=0
ca=m.G0
k=ca-16
m.G0=k
*_i32(a,uint32(k)+12)=i
v=101
cb= *_i32(a,uint32(l2)+8)
if cb==i{u=v
goto c
}
cc= *_i32(a,uint32(l2)+12)
if cc==0{u=v
goto c
}
cd= *_i32(a,uint32(l2)+16)
if cd==0{d=i
e=i
f=v
goto b
}
ce= *_i32(a,uint32(l2)+68)
if ce==0{goto i
}
g=524291
b=Fn18827(m,8,9125948,36)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if b==0{u=g
goto c
}
cg=Fn17308(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b))=cg
aM=Fn17308(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(b)+4)=aM
cj= *_i32(a,uint32(b))
if cj==0{goto j
}
if aM==0{goto k
}
ck= *_i32(a,uint32(l2)+100)
c=Fn17281(m,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if c==0{goto l
}
aN=Fn17288(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
h=Fn17288(m,c)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
p=Fn17288(m,c)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
j=Fn17288(m,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if j==0{d=c
e=b
f=g
goto b
}
q=l1
aO=i
m:cq=Fn18219(m,l2,c,k+12,b,l0,q,l3,l4,l5,l6)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq==0{d=c
e=b
f=g
goto b
}
l= *_i32(a,uint32(l2)+12)
w=0
x= *_i32(a,uint32(l)+4)
y=x-1
cs=int32(*_u8(a,uint32(l)+16))
if cs&4!=0{goto n
}
if x==0{goto o
}
cu= *_i32(a,uint32(l))
J= *_i32(a,uint32(cu+y<<2))
a7=0
a8=16
K=int32(uint32(J)>>(uint(a8)%32))
if K!=0{goto p
}
a9=a7
q:if K!=0{goto r
}
L=J
s:N=int32(uint32(L)>>8)
if N!=0{goto t
}
ba=0
u:if N!=0{goto v
}
O=L
w:P=int32(uint32(O)>>4)
if P!=0{goto x
}
bb=0
y:if P!=0{goto z
}
Q=O
A:R=int32(uint32(Q)>>2)
if R!=0{goto B
}
bc=0
C:if R!=0{goto D
}
bd=Q
E:S=y<<5|base.B2i32(J!=a7)|a9|ba|bb|bc+base.B2i32(1<uint32(bd))
d:cv=base.I32_div_s(S+7,int32(8))
if cv<q{goto F
}
ap=q
G:cA=Fn17317(m,l0,ap,aN)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{d=c
e=b
f=g
goto b
}
H:o= *_i32(a,uint32(l2)+12)
aq=0
ar= *_i32(a,uint32(o)+4)
as=ar-1
cC=int32(*_u8(a,uint32(o)+16))
if cC&4!=0{goto I
}
if ar==0{goto J
}
cE= *_i32(a,uint32(o))
aD= *_i32(a,uint32(cE+as<<2))
bV=0
bW=16
aE=int32(uint32(aD)>>(uint(bW)%32))
if aE!=0{goto K
}
bX=bV
L:if aE!=0{goto M
}
aF=aD
N:aG=int32(uint32(aF)>>8)
if aG!=0{goto O
}
bY=0
P:if aG!=0{goto Q
}
aH=aF
R:aI=int32(uint32(aH)>>4)
if aI!=0{goto S
}
bZ=0
T:if aI!=0{goto U
}
aJ=aH
V:aK=int32(uint32(aJ)>>2)
if aK!=0{goto W
}
b0=0
X:if aK!=0{goto Y
}
b1=aJ
Z:aL=as<<5|base.B2i32(aD!=bV)|bX|bY|bZ|b0+base.B2i32(1<uint32(b1))
e:cF=Fn17648(m,h,aL-1,-1,0,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{d=c
e=b
f=g
goto b
}
cH= *_i32(a,uint32(h)+4)
if cH==0{goto H
}
cI= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=cI|4
cJ= *_i32(a,uint32(p)+16)
*_i32(a,uint32(p)+16)=cJ|4
cK= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=cK|4
cL= *_i32(a,uint32(l2)+68)
cM= *_i32(a,uint32(l2)+12)
cN=Fn17359(m,j,h,cL,cM,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{d=c
e=b
f=g
goto b
}
cP= *_i32(a,uint32(b))
cQ= *_i32(a,uint32(l2)+12)
cR=Fn17359(m,j,j,cP,cQ,c)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{d=c
e=b
f=g
goto b
}
cT= *_i32(a,uint32(l2)+12)
cU=Fn17359(m,p,h,aN,cT,c)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU==0{d=c
e=b
f=g
goto b
}
cW= *_i32(a,uint32(b)+4)
cX= *_i32(a,uint32(l2)+12)
cY=Fn17355(m,cW,j,p,cX)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY==0{d=c
e=b
f=g
goto b
}
b2= *_i32(a,uint32(b)+4)
b3= *_i32(a,uint32(k)+12)
c0= *_i32(a,uint32(l2)+12)
c1=Fn17359(m,b2,b2,b3,c0,c)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{d=c
e=b
f=g
goto b
}
c3= *_i32(a,uint32(l2)+12)
c4=Fn17364(m,h,h,c3,c)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4==0{d=c
e=b
f=g
goto b
}
b4= *_i32(a,uint32(b)+4)
c6= *_i32(a,uint32(l2)+12)
c7=Fn17359(m,b4,b4,h,c6,c)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7==0{d=c
e=b
f=g
goto b
}
c9= *_i32(a,uint32(b))
da= *_i32(a,uint32(c9)+4)
if da==0{goto f
}
db= *_i32(a,uint32(b)+4)
dc= *_i32(a,uint32(db)+4)
if dc==0{goto f
}
b7=c
b8=b3
b9=b
aa:Fn17285(m,b7)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn17305(m,b8)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
m.G0=k+16
return b9
b:Fn17928(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn17929(m,9127238,195,8481390)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
b6=0
Fn17930(m,10,f,b6,b6)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
Fn18214(m,e)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(k)+12)
b7=d
b8=dh
b9=i
goto aa
c:d=i
e=0
f=u
goto b
i:u=111
goto c
a:return 0
j:d=0
e=b
f=g
goto b
k:d=0
e=b
f=g
goto b
l:d=0
e=b
f=g
goto b
g:d=c
e=b
f=116
goto b
n:aP= *_i32(a,uint32(l)+8)
if 0<aP{goto ab
}
a5=w
ac:if x!=0{goto ad
}
a6=0
ae:S=a6
goto d
ab:ct= *_i32(a,uint32(l))
z=ct
r=y
aQ=w
aR=aP
aS=w
af:if r!=0{goto ag
}
A= -1
ah:aT=0
aU=16
B= *_i32(a,uint32(z))
C=int32(uint32(B)>>(uint(aU)%32))
if C!=0{goto ai
}
aV=aT
aj:aW=0
if C!=0{goto ak
}
D=B
al:E=int32(uint32(D)>>8)
if E!=0{goto am
}
aX=aW
an:if E!=0{goto ao
}
F=D
ap:G=int32(uint32(F)>>4)
if G!=0{goto aq
}
aY=0
ar:if G!=0{goto as
}
H=F
at:I=int32(uint32(H)>>2)
if I!=0{goto au
}
aZ=0
av:if I!=0{goto aw
}
a0=H
ax:if r!=0{goto ay
}
a1=aV|base.B2i32(B!=aW)|aX|aY|aZ+base.B2i32(1<uint32(a0))
az:a2=(A^-1)&32+aQ+a1
a3=1
a4=aR-a3
if a4!=0{z=z+4
r=r-a3
aQ=a2
aR=a4
aS=A
goto af
}
a5=a2
goto ac
ag:A=aS
goto ah
ai:aV=aU
goto aj
ak:D=C
goto al
am:aX=8
goto an
ao:F=E
goto ap
aq:aY=4
goto ar
as:H=G
goto at
au:aZ=2
goto av
aw:a0=I
goto ax
ay:a1=aT
goto az
ad:a6=a5
goto ae
o:S=0
goto d
p:a9=a8
goto q
r:L=K
goto s
t:ba=8
goto u
v:O=N
goto w
x:bb=4
goto y
z:Q=P
goto A
B:bc=2
goto C
D:bd=R
goto E
F:n= *_i32(a,uint32(l2)+12)
T=0
U= *_i32(a,uint32(n)+4)
V=U-1
cw=int32(*_u8(a,uint32(n)+16))
if cw&4!=0{goto aA
}
if U==0{goto aB
}
cy= *_i32(a,uint32(n))
ag= *_i32(a,uint32(cy+V<<2))
bw=0
bx=16
ah=int32(uint32(ag)>>(uint(bx)%32))
if ah!=0{goto aC
}
by=bw
aD:if ah!=0{goto aE
}
ai=ag
aF:aj=int32(uint32(ai)>>8)
if aj!=0{goto aG
}
bz=0
aH:if aj!=0{goto aI
}
ak=ai
aJ:al=int32(uint32(ak)>>4)
if al!=0{goto aK
}
bA=0
aL:if al!=0{goto aM
}
am=ak
aN:an=int32(uint32(am)>>2)
if an!=0{goto aO
}
bB=0
aP:if an!=0{goto aQ
}
bC=am
aR:ao=V<<5|base.B2i32(ag!=bw)|by|bz|bA|bB+base.B2i32(1<uint32(bC))
h:cz=base.I32_div_s(ao+7,int32(8))
ap=cz
goto G
aA:be= *_i32(a,uint32(n)+8)
if 0<be{goto aS
}
bu=T
aT:if U!=0{goto aU
}
bv=0
aV:ao=bv
goto h
aS:cx= *_i32(a,uint32(n))
W=cx
s=V
bf=T
bg=be
bh=T
aW:if s!=0{goto aX
}
X= -1
aY:bi=0
bj=16
Y= *_i32(a,uint32(W))
Z=int32(uint32(Y)>>(uint(bj)%32))
if Z!=0{goto aZ
}
bk=bi
a0:bl=0
if Z!=0{goto a1
}
aa=Y
a2:ab=int32(uint32(aa)>>8)
if ab!=0{goto a3
}
bm=bl
a4:if ab!=0{goto a5
}
ac=aa
a6:ad=int32(uint32(ac)>>4)
if ad!=0{goto a7
}
bn=0
a8:if ad!=0{goto a9
}
ae=ac
ba:af=int32(uint32(ae)>>2)
if af!=0{goto bb
}
bo=0
bc:if af!=0{goto bd
}
bp=ae
be:if s!=0{goto bf
}
bq=bk|base.B2i32(Y!=bl)|bm|bn|bo+base.B2i32(1<uint32(bp))
bg:br=(X^-1)&32+bf+bq
bs=1
bt=bg-bs
if bt!=0{W=W+4
s=s-bs
bf=br
bg=bt
bh=X
goto aW
}
bu=br
goto aT
aX:X=bh
goto aY
aZ:bk=bj
goto a0
a1:aa=Z
goto a2
a3:bm=8
goto a4
a5:ac=ab
goto a6
a7:bn=4
goto a8
a9:ae=ad
goto ba
bb:bo=2
goto bc
bd:bp=af
goto be
bf:bq=bi
goto bg
aU:bv=bu
goto aV
aB:ao=0
goto h
aC:by=bx
goto aD
aE:ai=ah
goto aF
aG:bz=8
goto aH
aI:ak=aj
goto aJ
aK:bA=4
goto aL
aM:am=al
goto aN
aO:bB=2
goto aP
aQ:bC=an
goto aR
I:bD= *_i32(a,uint32(o)+8)
if 0<bD{goto bh
}
bT=aq
bi:if ar!=0{goto bj
}
bU=0
bk:aL=bU
goto e
bh:cD= *_i32(a,uint32(o))
at=cD
t=as
bE=aq
bF=bD
bG=aq
bl:if t!=0{goto bm
}
au= -1
bn:bH=0
bI=16
av= *_i32(a,uint32(at))
aw=int32(uint32(av)>>(uint(bI)%32))
if aw!=0{goto bo
}
bJ=bH
bp:bK=0
if aw!=0{goto bq
}
ax=av
br:ay=int32(uint32(ax)>>8)
if ay!=0{goto bs
}
bL=bK
bt:if ay!=0{goto bu
}
az=ax
bv:aA=int32(uint32(az)>>4)
if aA!=0{goto bw
}
bM=0
bx:if aA!=0{goto by
}
aB=az
bz:aC=int32(uint32(aB)>>2)
if aC!=0{goto bA
}
bN=0
bB:if aC!=0{goto bC
}
bO=aB
bD:if t!=0{goto bE
}
bP=bJ|base.B2i32(av!=bK)|bL|bM|bN+base.B2i32(1<uint32(bO))
bF:bQ=(au^-1)&32+bE+bP
bR=1
bS=bF-bR
if bS!=0{at=at+4
t=t-bR
bE=bQ
bF=bS
bG=au
goto bl
}
bT=bQ
goto bi
bm:au=bG
goto bn
bo:bJ=bI
goto bp
bq:ax=aw
goto br
bs:bL=8
goto bt
bu:az=ay
goto bv
bw:bM=4
goto bx
by:aB=aA
goto bz
bA:bN=2
goto bB
bC:bO=aC
goto bD
bE:bP=bH
goto bF
bj:bU=bT
goto bk
J:aL=0
goto e
K:bX=bW
goto L
M:aF=aE
goto N
O:bY=8
goto P
Q:aH=aG
goto R
S:bZ=4
goto T
U:aJ=aI
goto V
W:b0=2
goto X
Y:b1=aK
goto Z
f:b5=aO+1
if b5!=10{q=ap
aO=b5
goto m
}
goto g
goto g
}
func Fn18300(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,dZ,n,r,b,t,q,c,d0,u,d1,v,d2,w,d3,x int32
var d4,y,d5,z,d6,A,d7,B,d8,C,d9,D,ea,E,eb,F int32
var ec,G,ed,H,ee,I,ef,J,eg,K,eh,L,ei,ej,N,ek int32
var O,el,P,em,Q,en,R,eo,S,ep,T,eq,U,er,V,es int32
var et,W,d,X,eu,Y,ev,Z,ew,aa,ex,ab,ey,ac,ez,ad int32
var eA,ae,eB,af,eC,ag,eD,ah,eE,ai,eF,aj,eG,ak,eH,al int32
var eI,am,eJ,an,eK,ao,eL,ap,eM,aq,eN,ar,eO,as,eP,at int32
var eQ,au,eR,av,eS,aw,eT,ax,eU,ay,eV,az,eW,eX,aA,e int32
var aB,eY,aC,eZ,aD,e0,aE,e1,aF,e2,aG,e3,aH,e4,aI,e5 int32
var aJ,e6,aK,e7,aL,e8,aM,e9,aN,fa,aO,fb,aP,fc,aQ,fd int32
var aR,fe,aS,ff,aT,fg,aU,fh,aV,fi,aW,fj,aX,fk,aY,fl int32
var aZ,fm,a0,fn,a1,fo,a2,fp,a3,fq,fr,a4,f,a5,fs,a6 int32
var ft,a7,fu,a8,fv,a9,fw,ba,fx,bb,fy,bc,fz,bd,fA,be int32
var fB,bf,fC,bg,fD,bh,fE,bi,fF,bj,fG,bk,fH,bl,fI,bm int32
var fJ,bn,fK,bo,fL,bp,fM,bq,fN,br,fO,bs,fP,bt,fQ,bu int32
var fR,bv,fS,bw,fT,bx,fU,fV,by,g,bz,fW,bA,fX,bB,fY int32
var bC,fZ,bD,f0,bE,f1,bF,f2,bG,f3,bH,f4,bI,f5,bJ,f6 int32
var bK,f7,bL,f8,bM,f9,bN,ga,bO,gb,bP,gc,bQ,gd,bR,ge int32
var bS,gf,bT,gg,bU,gh,bV,gi,bW,gj,bX,gk,bY,gl,bZ,gm int32
var b0,gn,b1,gp,gq,b2,h,b3,gr,b4,gs,b5,gt,b6,gu,b7 int32
var gv,b8,gw,b9,gx,ca,gy,cb,gz,cc,gA,cd,gB,ce,gC,cf int32
var gD,cg,gE,ch,gF,ci,gG,cj,gH,ck,gI,cl,gJ,cm,gK,cn int32
var gL,co,gM,cp,gN,cq,gO,cr,gP,cs,gQ,ct,gR,cu,gS,cv int32
var gT,gU,cw,i,cx,gV,cy,gW,cz,gX,cA,gY,cB,gZ,cC,g0 int32
var cD,g1,cE,g2,cF,g3,cG,g4,cH,g5,cI,g6,cJ,g7,cK,g8 int32
var cL,g9,cM,ha,cN,hb,cO,hc,cP,hd,cQ,he,cR,hf,cS,hg int32
var cT,hh,cU,hi,cV,hj,cW,hk,cX,hl,cY,hm,cZ,hn,ho,c0 int32
var j,c1,hp,c2,hq,c3,hr,c4,hs,c5,ht,c6,hu,c7,hv,c8 int32
var hw,c9,hx,da,hy,db,hz,dc,hA,dd,hB,de,hC,df,hD,dg int32
var hE,dh,hF,di,hG,dj,hH,dk,hI,dl,hJ,dm,hK,dn,hL,do int32
var hM,dp,hN,dq,hO,dr,hP,ds,hQ,dt,hR,hS,du,p,hT,hU int32
var hV,hW,hX,hY,hZ,h0,h1,h2,k,l,dv,h3,dw,h4,dx,h5 int32
var dy,h6,dz,h7,dA,h8,dB,h9,dC,ia,dD,ib,dE,ic,dF,id int32
var dG,ie,dH,ig,dI,ih,dJ,ii,dK,ij,dL,ik,dM,il,dN,im int32
var dO,in,dP,io,dQ,ip,dR,iq,dS,ir,dT,is,dU,it,dV,iu int32
var dW,iv,dX,iw,ix,dY int32
var o,iy,iz,iA,iB,iC,iD,iE,iF,iG,iH int64
s=0
dZ=m.G0
n=dZ-128
m.G0=n
*_i64(a,uint32(l0)+36)=4294967296
o=0
*_i64(a,uint32(l0)+28)=o
*_i64(a,uint32(l0)+20)=o
*_i64(a,uint32(l0)+12)=o
*_i64(a,uint32(l0)+4)=o
*_i64(a,uint32(l0)+44)=o
r=1
*_i32(a,uint32(l0))=r
*_i64(a,uint32(l0)+52)=o
*_i64(a,uint32(l0)+60)=o
*_i64(a,uint32(l0)+68)=o
*_i32(a,uint32(l0)+76)=s
*_i64(a,uint32(l0)+80)=o
*_i64(a,uint32(l0)+88)=o
*_i64(a,uint32(l0)+96)=o
*_i64(a,uint32(l0)+104)=o
*_i64(a,uint32(l0)+112)=o
b=l1*960
t=31
q=l2-l2&(l2>>(uint(t)%32))<<(uint(r)%32)
c=s-int32(uint32((q^r)&255-r)>>(uint(t)%32))
d0= *_i32(a,uint32(b)+uint32(_consts[103]))
*_i32(a,uint32(l0))=c&(r^d0)^r
u= *_i32(a,uint32(l0)+4)
d1= *_i32(a,uint32(b)+uint32(_consts[104]))
*_i32(a,uint32(l0)+4)=(u^d1)&c^u
v= *_i32(a,uint32(l0)+8)
d2= *_i32(a,uint32(b)+uint32(_consts[105]))
*_i32(a,uint32(l0)+8)=(v^d2)&c^v
w= *_i32(a,uint32(l0)+12)
d3= *_i32(a,uint32(b)+uint32(_consts[106]))
*_i32(a,uint32(l0)+12)=(w^d3)&c^w
x= *_i32(a,uint32(l0)+16)
d4= *_i32(a,uint32(b)+uint32(_consts[107]))
*_i32(a,uint32(l0)+16)=(x^d4)&c^x
y= *_i32(a,uint32(l0)+20)
d5= *_i32(a,uint32(b)+uint32(_consts[108]))
*_i32(a,uint32(l0)+20)=(y^d5)&c^y
z= *_i32(a,uint32(l0)+24)
d6= *_i32(a,uint32(b)+uint32(_consts[109]))
*_i32(a,uint32(l0)+24)=(z^d6)&c^z
A= *_i32(a,uint32(l0)+28)
d7= *_i32(a,uint32(b)+uint32(_consts[110]))
*_i32(a,uint32(l0)+28)=(A^d7)&c^A
B= *_i32(a,uint32(l0)+32)
d8= *_i32(a,uint32(b)+uint32(_consts[111]))
*_i32(a,uint32(l0)+32)=(B^d8)&c^B
C= *_i32(a,uint32(l0)+36)
d9= *_i32(a,uint32(b)+uint32(_consts[112]))
*_i32(a,uint32(l0)+36)=(C^d9)&c^C
D= *_i32(a,uint32(l0)+40)
ea= *_i32(a,uint32(b)+uint32(_consts[113]))
*_i32(a,uint32(l0)+40)=(D^ea)&c^D
E= *_i32(a,uint32(l0)+44)
eb= *_i32(a,uint32(b)+uint32(_consts[114]))
*_i32(a,uint32(l0)+44)=(E^eb)&c^E
F= *_i32(a,uint32(l0)+48)
ec= *_i32(a,uint32(b)+uint32(_consts[115]))
*_i32(a,uint32(l0)+48)=(F^ec)&c^F
G= *_i32(a,uint32(l0)+52)
ed= *_i32(a,uint32(b)+uint32(_consts[116]))
*_i32(a,uint32(l0)+52)=(G^ed)&c^G
H= *_i32(a,uint32(l0)+56)
ee= *_i32(a,uint32(b)+uint32(_consts[117]))
*_i32(a,uint32(l0)+56)=(H^ee)&c^H
I= *_i32(a,uint32(l0)+60)
ef= *_i32(a,uint32(b)+uint32(_consts[118]))
*_i32(a,uint32(l0)+60)=(I^ef)&c^I
J= *_i32(a,uint32(l0)+64)
eg= *_i32(a,uint32(b)+uint32(_consts[119]))
*_i32(a,uint32(l0)+64)=(J^eg)&c^J
K= *_i32(a,uint32(l0)+68)
eh= *_i32(a,uint32(b)+uint32(_consts[120]))
*_i32(a,uint32(l0)+68)=(K^eh)&c^K
L= *_i32(a,uint32(l0)+72)
ei= *_i32(a,uint32(b)+uint32(_consts[121]))
*_i32(a,uint32(l0)+72)=(L^ei)&c^L
ej= *_i32(a,uint32(b)+uint32(_consts[122]))
*_i32(a,uint32(l0)+76)=(s^ej)&c^s
N= *_i32(a,uint32(l0)+80)
ek= *_i32(a,uint32(b)+uint32(_consts[123]))
*_i32(a,uint32(l0)+80)=(N^ek)&c^N
O= *_i32(a,uint32(l0)+84)
el= *_i32(a,uint32(b)+uint32(_consts[124]))
*_i32(a,uint32(l0)+84)=(O^el)&c^O
P= *_i32(a,uint32(l0)+88)
em= *_i32(a,uint32(b)+uint32(_consts[125]))
*_i32(a,uint32(l0)+88)=(P^em)&c^P
Q= *_i32(a,uint32(l0)+92)
en= *_i32(a,uint32(b)+uint32(_consts[126]))
*_i32(a,uint32(l0)+92)=(Q^en)&c^Q
R= *_i32(a,uint32(l0)+96)
eo= *_i32(a,uint32(b)+uint32(_consts[127]))
*_i32(a,uint32(l0)+96)=(R^eo)&c^R
S= *_i32(a,uint32(l0)+100)
ep= *_i32(a,uint32(b)+uint32(_consts[128]))
*_i32(a,uint32(l0)+100)=(S^ep)&c^S
T= *_i32(a,uint32(l0)+104)
eq= *_i32(a,uint32(b)+uint32(_consts[129]))
*_i32(a,uint32(l0)+104)=(T^eq)&c^T
U= *_i32(a,uint32(l0)+108)
er= *_i32(a,uint32(b)+uint32(_consts[130]))
*_i32(a,uint32(l0)+108)=(U^er)&c^U
V= *_i32(a,uint32(l0)+112)
es= *_i32(a,uint32(b)+uint32(_consts[131]))
*_i32(a,uint32(l0)+112)=(V^es)&c^V
et= *_i32(a,uint32(b)+uint32(_consts[132]))
W= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(et^W)&c^W
d=0-int32(uint32((q^2)&255-1)>>31)
X= *_i32(a,uint32(l0))
eu= *_i32(a,uint32(b)+uint32(_consts[133]))
*_i32(a,uint32(l0))=d&(X^eu)^X
Y= *_i32(a,uint32(l0)+4)
ev= *_i32(a,uint32(b)+uint32(_consts[134]))
*_i32(a,uint32(l0)+4)=(Y^ev)&d^Y
Z= *_i32(a,uint32(l0)+8)
ew= *_i32(a,uint32(b)+uint32(_consts[135]))
*_i32(a,uint32(l0)+8)=(Z^ew)&d^Z
aa= *_i32(a,uint32(l0)+12)
ex= *_i32(a,uint32(b)+uint32(_consts[136]))
*_i32(a,uint32(l0)+12)=(aa^ex)&d^aa
ab= *_i32(a,uint32(l0)+16)
ey= *_i32(a,uint32(b)+uint32(_consts[137]))
*_i32(a,uint32(l0)+16)=(ab^ey)&d^ab
ac= *_i32(a,uint32(l0)+20)
ez= *_i32(a,uint32(b)+uint32(_consts[138]))
*_i32(a,uint32(l0)+20)=(ac^ez)&d^ac
ad= *_i32(a,uint32(l0)+24)
eA= *_i32(a,uint32(b)+uint32(_consts[139]))
*_i32(a,uint32(l0)+24)=(ad^eA)&d^ad
ae= *_i32(a,uint32(l0)+28)
eB= *_i32(a,uint32(b)+uint32(_consts[140]))
*_i32(a,uint32(l0)+28)=(ae^eB)&d^ae
af= *_i32(a,uint32(l0)+32)
eC= *_i32(a,uint32(b)+uint32(_consts[141]))
*_i32(a,uint32(l0)+32)=(af^eC)&d^af
ag= *_i32(a,uint32(l0)+36)
eD= *_i32(a,uint32(b)+uint32(_consts[142]))
*_i32(a,uint32(l0)+36)=(ag^eD)&d^ag
ah= *_i32(a,uint32(l0)+40)
eE= *_i32(a,uint32(b)+uint32(_consts[143]))
*_i32(a,uint32(l0)+40)=(ah^eE)&d^ah
ai= *_i32(a,uint32(l0)+44)
eF= *_i32(a,uint32(b)+uint32(_consts[144]))
*_i32(a,uint32(l0)+44)=(ai^eF)&d^ai
aj= *_i32(a,uint32(l0)+48)
eG= *_i32(a,uint32(b)+uint32(_consts[145]))
*_i32(a,uint32(l0)+48)=(aj^eG)&d^aj
ak= *_i32(a,uint32(l0)+52)
eH= *_i32(a,uint32(b)+uint32(_consts[146]))
*_i32(a,uint32(l0)+52)=(ak^eH)&d^ak
al= *_i32(a,uint32(l0)+56)
eI= *_i32(a,uint32(b)+uint32(_consts[147]))
*_i32(a,uint32(l0)+56)=(al^eI)&d^al
am= *_i32(a,uint32(l0)+60)
eJ= *_i32(a,uint32(b)+uint32(_consts[148]))
*_i32(a,uint32(l0)+60)=(am^eJ)&d^am
an= *_i32(a,uint32(l0)+64)
eK= *_i32(a,uint32(b)+uint32(_consts[149]))
*_i32(a,uint32(l0)+64)=(an^eK)&d^an
ao= *_i32(a,uint32(l0)+68)
eL= *_i32(a,uint32(b)+uint32(_consts[150]))
*_i32(a,uint32(l0)+68)=(ao^eL)&d^ao
ap= *_i32(a,uint32(l0)+72)
eM= *_i32(a,uint32(b)+uint32(_consts[151]))
*_i32(a,uint32(l0)+72)=(ap^eM)&d^ap
aq= *_i32(a,uint32(l0)+76)
eN= *_i32(a,uint32(b)+uint32(_consts[152]))
*_i32(a,uint32(l0)+76)=(aq^eN)&d^aq
ar= *_i32(a,uint32(l0)+80)
eO= *_i32(a,uint32(b)+uint32(_consts[153]))
*_i32(a,uint32(l0)+80)=(ar^eO)&d^ar
as= *_i32(a,uint32(l0)+84)
eP= *_i32(a,uint32(b)+uint32(_consts[154]))
*_i32(a,uint32(l0)+84)=(as^eP)&d^as
at= *_i32(a,uint32(l0)+88)
eQ= *_i32(a,uint32(b)+uint32(_consts[155]))
*_i32(a,uint32(l0)+88)=(at^eQ)&d^at
au= *_i32(a,uint32(l0)+92)
eR= *_i32(a,uint32(b)+uint32(_consts[156]))
*_i32(a,uint32(l0)+92)=(au^eR)&d^au
av= *_i32(a,uint32(l0)+96)
eS= *_i32(a,uint32(b)+uint32(_consts[157]))
*_i32(a,uint32(l0)+96)=(av^eS)&d^av
aw= *_i32(a,uint32(l0)+100)
eT= *_i32(a,uint32(b)+uint32(_consts[158]))
*_i32(a,uint32(l0)+100)=(aw^eT)&d^aw
ax= *_i32(a,uint32(l0)+104)
eU= *_i32(a,uint32(b)+uint32(_consts[159]))
*_i32(a,uint32(l0)+104)=(ax^eU)&d^ax
ay= *_i32(a,uint32(l0)+108)
eV= *_i32(a,uint32(b)+uint32(_consts[160]))
*_i32(a,uint32(l0)+108)=(ay^eV)&d^ay
az= *_i32(a,uint32(l0)+112)
eW= *_i32(a,uint32(b)+uint32(_consts[161]))
*_i32(a,uint32(l0)+112)=(az^eW)&d^az
eX= *_i32(a,uint32(b)+uint32(_consts[162]))
aA= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(eX^aA)&d^aA
e=0-int32(uint32((q^3)&255-1)>>31)
aB= *_i32(a,uint32(l0))
eY= *_i32(a,uint32(b)+uint32(_consts[163]))
*_i32(a,uint32(l0))=e&(aB^eY)^aB
aC= *_i32(a,uint32(l0)+4)
eZ= *_i32(a,uint32(b)+uint32(_consts[164]))
*_i32(a,uint32(l0)+4)=(aC^eZ)&e^aC
aD= *_i32(a,uint32(l0)+8)
e0= *_i32(a,uint32(b)+uint32(_consts[165]))
*_i32(a,uint32(l0)+8)=(aD^e0)&e^aD
aE= *_i32(a,uint32(l0)+12)
e1= *_i32(a,uint32(b)+uint32(_consts[166]))
*_i32(a,uint32(l0)+12)=(aE^e1)&e^aE
aF= *_i32(a,uint32(l0)+16)
e2= *_i32(a,uint32(b)+uint32(_consts[167]))
*_i32(a,uint32(l0)+16)=(aF^e2)&e^aF
aG= *_i32(a,uint32(l0)+20)
e3= *_i32(a,uint32(b)+uint32(_consts[168]))
*_i32(a,uint32(l0)+20)=(aG^e3)&e^aG
aH= *_i32(a,uint32(l0)+24)
e4= *_i32(a,uint32(b)+uint32(_consts[169]))
*_i32(a,uint32(l0)+24)=(aH^e4)&e^aH
aI= *_i32(a,uint32(l0)+28)
e5= *_i32(a,uint32(b)+uint32(_consts[170]))
*_i32(a,uint32(l0)+28)=(aI^e5)&e^aI
aJ= *_i32(a,uint32(l0)+32)
e6= *_i32(a,uint32(b)+uint32(_consts[171]))
*_i32(a,uint32(l0)+32)=(aJ^e6)&e^aJ
aK= *_i32(a,uint32(l0)+36)
e7= *_i32(a,uint32(b)+uint32(_consts[172]))
*_i32(a,uint32(l0)+36)=(aK^e7)&e^aK
aL= *_i32(a,uint32(l0)+40)
e8= *_i32(a,uint32(b)+uint32(_consts[173]))
*_i32(a,uint32(l0)+40)=(aL^e8)&e^aL
aM= *_i32(a,uint32(l0)+44)
e9= *_i32(a,uint32(b)+uint32(_consts[174]))
*_i32(a,uint32(l0)+44)=(aM^e9)&e^aM
aN= *_i32(a,uint32(l0)+48)
fa= *_i32(a,uint32(b)+uint32(_consts[175]))
*_i32(a,uint32(l0)+48)=(aN^fa)&e^aN
aO= *_i32(a,uint32(l0)+52)
fb= *_i32(a,uint32(b)+uint32(_consts[176]))
*_i32(a,uint32(l0)+52)=(aO^fb)&e^aO
aP= *_i32(a,uint32(l0)+56)
fc= *_i32(a,uint32(b)+uint32(_consts[177]))
*_i32(a,uint32(l0)+56)=(aP^fc)&e^aP
aQ= *_i32(a,uint32(l0)+60)
fd= *_i32(a,uint32(b)+uint32(_consts[178]))
*_i32(a,uint32(l0)+60)=(aQ^fd)&e^aQ
aR= *_i32(a,uint32(l0)+64)
fe= *_i32(a,uint32(b)+uint32(_consts[179]))
*_i32(a,uint32(l0)+64)=(aR^fe)&e^aR
aS= *_i32(a,uint32(l0)+68)
ff= *_i32(a,uint32(b)+uint32(_consts[180]))
*_i32(a,uint32(l0)+68)=(aS^ff)&e^aS
aT= *_i32(a,uint32(l0)+72)
fg= *_i32(a,uint32(b)+uint32(_consts[181]))
*_i32(a,uint32(l0)+72)=(aT^fg)&e^aT
aU= *_i32(a,uint32(l0)+76)
fh= *_i32(a,uint32(b)+uint32(_consts[182]))
*_i32(a,uint32(l0)+76)=(aU^fh)&e^aU
aV= *_i32(a,uint32(l0)+80)
fi= *_i32(a,uint32(b)+uint32(_consts[183]))
*_i32(a,uint32(l0)+80)=(aV^fi)&e^aV
aW= *_i32(a,uint32(l0)+84)
fj= *_i32(a,uint32(b)+uint32(_consts[184]))
*_i32(a,uint32(l0)+84)=(aW^fj)&e^aW
aX= *_i32(a,uint32(l0)+88)
fk= *_i32(a,uint32(b)+uint32(_consts[185]))
*_i32(a,uint32(l0)+88)=(aX^fk)&e^aX
aY= *_i32(a,uint32(l0)+92)
fl= *_i32(a,uint32(b)+uint32(_consts[186]))
*_i32(a,uint32(l0)+92)=(aY^fl)&e^aY
aZ= *_i32(a,uint32(l0)+96)
fm= *_i32(a,uint32(b)+uint32(_consts[187]))
*_i32(a,uint32(l0)+96)=(aZ^fm)&e^aZ
a0= *_i32(a,uint32(l0)+100)
fn= *_i32(a,uint32(b)+uint32(_consts[188]))
*_i32(a,uint32(l0)+100)=(a0^fn)&e^a0
a1= *_i32(a,uint32(l0)+104)
fo= *_i32(a,uint32(b)+uint32(_consts[189]))
*_i32(a,uint32(l0)+104)=(a1^fo)&e^a1
a2= *_i32(a,uint32(l0)+108)
fp= *_i32(a,uint32(b)+uint32(_consts[190]))
*_i32(a,uint32(l0)+108)=(a2^fp)&e^a2
a3= *_i32(a,uint32(l0)+112)
fq= *_i32(a,uint32(b)+uint32(_consts[191]))
*_i32(a,uint32(l0)+112)=(a3^fq)&e^a3
fr= *_i32(a,uint32(b)+uint32(_consts[192]))
a4= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(fr^a4)&e^a4
f=0-int32(uint32((q^4)&255-1)>>31)
a5= *_i32(a,uint32(l0))
fs= *_i32(a,uint32(b)+uint32(_consts[193]))
*_i32(a,uint32(l0))=f&(a5^fs)^a5
a6= *_i32(a,uint32(l0)+4)
ft= *_i32(a,uint32(b)+uint32(_consts[194]))
*_i32(a,uint32(l0)+4)=(a6^ft)&f^a6
a7= *_i32(a,uint32(l0)+8)
fu= *_i32(a,uint32(b)+uint32(_consts[195]))
*_i32(a,uint32(l0)+8)=(a7^fu)&f^a7
a8= *_i32(a,uint32(l0)+12)
fv= *_i32(a,uint32(b)+uint32(_consts[196]))
*_i32(a,uint32(l0)+12)=(a8^fv)&f^a8
a9= *_i32(a,uint32(l0)+16)
fw= *_i32(a,uint32(b)+uint32(_consts[197]))
*_i32(a,uint32(l0)+16)=(a9^fw)&f^a9
ba= *_i32(a,uint32(l0)+20)
fx= *_i32(a,uint32(b)+uint32(_consts[198]))
*_i32(a,uint32(l0)+20)=(ba^fx)&f^ba
bb= *_i32(a,uint32(l0)+24)
fy= *_i32(a,uint32(b)+uint32(_consts[199]))
*_i32(a,uint32(l0)+24)=(bb^fy)&f^bb
bc= *_i32(a,uint32(l0)+28)
fz= *_i32(a,uint32(b)+uint32(_consts[200]))
*_i32(a,uint32(l0)+28)=(bc^fz)&f^bc
bd= *_i32(a,uint32(l0)+32)
fA= *_i32(a,uint32(b)+uint32(_consts[201]))
*_i32(a,uint32(l0)+32)=(bd^fA)&f^bd
be= *_i32(a,uint32(l0)+36)
fB= *_i32(a,uint32(b)+uint32(_consts[202]))
*_i32(a,uint32(l0)+36)=(be^fB)&f^be
bf= *_i32(a,uint32(l0)+40)
fC= *_i32(a,uint32(b)+uint32(_consts[203]))
*_i32(a,uint32(l0)+40)=(bf^fC)&f^bf
bg= *_i32(a,uint32(l0)+44)
fD= *_i32(a,uint32(b)+uint32(_consts[204]))
*_i32(a,uint32(l0)+44)=(bg^fD)&f^bg
bh= *_i32(a,uint32(l0)+48)
fE= *_i32(a,uint32(b)+uint32(_consts[205]))
*_i32(a,uint32(l0)+48)=(bh^fE)&f^bh
bi= *_i32(a,uint32(l0)+52)
fF= *_i32(a,uint32(b)+uint32(_consts[206]))
*_i32(a,uint32(l0)+52)=(bi^fF)&f^bi
bj= *_i32(a,uint32(l0)+56)
fG= *_i32(a,uint32(b)+uint32(_consts[207]))
*_i32(a,uint32(l0)+56)=(bj^fG)&f^bj
bk= *_i32(a,uint32(l0)+60)
fH= *_i32(a,uint32(b)+uint32(_consts[208]))
*_i32(a,uint32(l0)+60)=(bk^fH)&f^bk
bl= *_i32(a,uint32(l0)+64)
fI= *_i32(a,uint32(b)+uint32(_consts[209]))
*_i32(a,uint32(l0)+64)=(bl^fI)&f^bl
bm= *_i32(a,uint32(l0)+68)
fJ= *_i32(a,uint32(b)+uint32(_consts[210]))
*_i32(a,uint32(l0)+68)=(bm^fJ)&f^bm
bn= *_i32(a,uint32(l0)+72)
fK= *_i32(a,uint32(b)+uint32(_consts[211]))
*_i32(a,uint32(l0)+72)=(bn^fK)&f^bn
bo= *_i32(a,uint32(l0)+76)
fL= *_i32(a,uint32(b)+uint32(_consts[212]))
*_i32(a,uint32(l0)+76)=(bo^fL)&f^bo
bp= *_i32(a,uint32(l0)+80)
fM= *_i32(a,uint32(b)+uint32(_consts[213]))
*_i32(a,uint32(l0)+80)=(bp^fM)&f^bp
bq= *_i32(a,uint32(l0)+84)
fN= *_i32(a,uint32(b)+uint32(_consts[214]))
*_i32(a,uint32(l0)+84)=(bq^fN)&f^bq
br= *_i32(a,uint32(l0)+88)
fO= *_i32(a,uint32(b)+uint32(_consts[215]))
*_i32(a,uint32(l0)+88)=(br^fO)&f^br
bs= *_i32(a,uint32(l0)+92)
fP= *_i32(a,uint32(b)+uint32(_consts[216]))
*_i32(a,uint32(l0)+92)=(bs^fP)&f^bs
bt= *_i32(a,uint32(l0)+96)
fQ= *_i32(a,uint32(b)+uint32(_consts[217]))
*_i32(a,uint32(l0)+96)=(bt^fQ)&f^bt
bu= *_i32(a,uint32(l0)+100)
fR= *_i32(a,uint32(b)+uint32(_consts[218]))
*_i32(a,uint32(l0)+100)=(bu^fR)&f^bu
bv= *_i32(a,uint32(l0)+104)
fS= *_i32(a,uint32(b)+uint32(_consts[219]))
*_i32(a,uint32(l0)+104)=(bv^fS)&f^bv
bw= *_i32(a,uint32(l0)+108)
fT= *_i32(a,uint32(b)+uint32(_consts[220]))
*_i32(a,uint32(l0)+108)=(bw^fT)&f^bw
bx= *_i32(a,uint32(l0)+112)
fU= *_i32(a,uint32(b)+uint32(_consts[221]))
*_i32(a,uint32(l0)+112)=(bx^fU)&f^bx
fV= *_i32(a,uint32(b)+uint32(_consts[222]))
by= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(fV^by)&f^by
g=0-int32(uint32((q^5)&255-1)>>31)
bz= *_i32(a,uint32(l0))
fW= *_i32(a,uint32(b)+uint32(_consts[223]))
*_i32(a,uint32(l0))=g&(bz^fW)^bz
bA= *_i32(a,uint32(l0)+4)
fX= *_i32(a,uint32(b)+uint32(_consts[224]))
*_i32(a,uint32(l0)+4)=(bA^fX)&g^bA
bB= *_i32(a,uint32(l0)+8)
fY= *_i32(a,uint32(b)+uint32(_consts[225]))
*_i32(a,uint32(l0)+8)=(bB^fY)&g^bB
bC= *_i32(a,uint32(l0)+12)
fZ= *_i32(a,uint32(b)+uint32(_consts[226]))
*_i32(a,uint32(l0)+12)=(bC^fZ)&g^bC
bD= *_i32(a,uint32(l0)+16)
f0= *_i32(a,uint32(b)+uint32(_consts[227]))
*_i32(a,uint32(l0)+16)=(bD^f0)&g^bD
bE= *_i32(a,uint32(l0)+20)
f1= *_i32(a,uint32(b)+uint32(_consts[228]))
*_i32(a,uint32(l0)+20)=(bE^f1)&g^bE
bF= *_i32(a,uint32(l0)+24)
f2= *_i32(a,uint32(b)+uint32(_consts[229]))
*_i32(a,uint32(l0)+24)=(bF^f2)&g^bF
bG= *_i32(a,uint32(l0)+28)
f3= *_i32(a,uint32(b)+uint32(_consts[230]))
*_i32(a,uint32(l0)+28)=(bG^f3)&g^bG
bH= *_i32(a,uint32(l0)+32)
f4= *_i32(a,uint32(b)+uint32(_consts[231]))
*_i32(a,uint32(l0)+32)=(bH^f4)&g^bH
bI= *_i32(a,uint32(l0)+36)
f5= *_i32(a,uint32(b)+uint32(_consts[232]))
*_i32(a,uint32(l0)+36)=(bI^f5)&g^bI
bJ= *_i32(a,uint32(l0)+40)
f6= *_i32(a,uint32(b)+uint32(_consts[233]))
*_i32(a,uint32(l0)+40)=(bJ^f6)&g^bJ
bK= *_i32(a,uint32(l0)+44)
f7= *_i32(a,uint32(b)+uint32(_consts[234]))
*_i32(a,uint32(l0)+44)=(bK^f7)&g^bK
bL= *_i32(a,uint32(l0)+48)
f8= *_i32(a,uint32(b)+uint32(_consts[235]))
*_i32(a,uint32(l0)+48)=(bL^f8)&g^bL
bM= *_i32(a,uint32(l0)+52)
f9= *_i32(a,uint32(b)+uint32(_consts[236]))
*_i32(a,uint32(l0)+52)=(bM^f9)&g^bM
bN= *_i32(a,uint32(l0)+56)
ga= *_i32(a,uint32(b)+uint32(_consts[237]))
*_i32(a,uint32(l0)+56)=(bN^ga)&g^bN
bO= *_i32(a,uint32(l0)+60)
gb= *_i32(a,uint32(b)+uint32(_consts[238]))
*_i32(a,uint32(l0)+60)=(bO^gb)&g^bO
bP= *_i32(a,uint32(l0)+64)
gc= *_i32(a,uint32(b)+uint32(_consts[239]))
*_i32(a,uint32(l0)+64)=(bP^gc)&g^bP
bQ= *_i32(a,uint32(l0)+68)
gd= *_i32(a,uint32(b)+uint32(_consts[240]))
*_i32(a,uint32(l0)+68)=(bQ^gd)&g^bQ
bR= *_i32(a,uint32(l0)+72)
ge= *_i32(a,uint32(b)+uint32(_consts[241]))
*_i32(a,uint32(l0)+72)=(bR^ge)&g^bR
bS= *_i32(a,uint32(l0)+76)
gf= *_i32(a,uint32(b)+uint32(_consts[242]))
*_i32(a,uint32(l0)+76)=(bS^gf)&g^bS
bT= *_i32(a,uint32(l0)+80)
gg= *_i32(a,uint32(b)+uint32(_consts[243]))
*_i32(a,uint32(l0)+80)=(bT^gg)&g^bT
bU= *_i32(a,uint32(l0)+84)
gh= *_i32(a,uint32(b)+uint32(_consts[244]))
*_i32(a,uint32(l0)+84)=(bU^gh)&g^bU
bV= *_i32(a,uint32(l0)+88)
gi= *_i32(a,uint32(b)+uint32(_consts[245]))
*_i32(a,uint32(l0)+88)=(bV^gi)&g^bV
bW= *_i32(a,uint32(l0)+92)
gj= *_i32(a,uint32(b)+uint32(_consts[246]))
*_i32(a,uint32(l0)+92)=(bW^gj)&g^bW
bX= *_i32(a,uint32(l0)+96)
gk= *_i32(a,uint32(b)+uint32(_consts[247]))
*_i32(a,uint32(l0)+96)=(bX^gk)&g^bX
bY= *_i32(a,uint32(l0)+100)
gl= *_i32(a,uint32(b)+uint32(_consts[248]))
*_i32(a,uint32(l0)+100)=(bY^gl)&g^bY
bZ= *_i32(a,uint32(l0)+104)
gm= *_i32(a,uint32(b)+uint32(_consts[249]))
*_i32(a,uint32(l0)+104)=(bZ^gm)&g^bZ
b0= *_i32(a,uint32(l0)+108)
gn= *_i32(a,uint32(b)+uint32(_consts[250]))
*_i32(a,uint32(l0)+108)=(b0^gn)&g^b0
b1= *_i32(a,uint32(l0)+112)
gp= *_i32(a,uint32(b)+uint32(_consts[251]))
*_i32(a,uint32(l0)+112)=(b1^gp)&g^b1
gq= *_i32(a,uint32(b)+uint32(_consts[252]))
b2= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(gq^b2)&g^b2
h=0-int32(uint32((q^6)&255-1)>>31)
b3= *_i32(a,uint32(l0))
gr= *_i32(a,uint32(b)+uint32(_consts[253]))
*_i32(a,uint32(l0))=h&(b3^gr)^b3
b4= *_i32(a,uint32(l0)+4)
gs= *_i32(a,uint32(b)+uint32(_consts[254]))
*_i32(a,uint32(l0)+4)=(b4^gs)&h^b4
b5= *_i32(a,uint32(l0)+8)
gt= *_i32(a,uint32(b)+uint32(_consts[255]))
*_i32(a,uint32(l0)+8)=(b5^gt)&h^b5
b6= *_i32(a,uint32(l0)+12)
gu= *_i32(a,uint32(b)+uint32(_consts[256]))
*_i32(a,uint32(l0)+12)=(b6^gu)&h^b6
b7= *_i32(a,uint32(l0)+16)
gv= *_i32(a,uint32(b)+uint32(_consts[257]))
*_i32(a,uint32(l0)+16)=(b7^gv)&h^b7
b8= *_i32(a,uint32(l0)+20)
gw= *_i32(a,uint32(b)+uint32(_consts[258]))
*_i32(a,uint32(l0)+20)=(b8^gw)&h^b8
b9= *_i32(a,uint32(l0)+24)
gx= *_i32(a,uint32(b)+uint32(_consts[259]))
*_i32(a,uint32(l0)+24)=(b9^gx)&h^b9
ca= *_i32(a,uint32(l0)+28)
gy= *_i32(a,uint32(b)+uint32(_consts[260]))
*_i32(a,uint32(l0)+28)=(ca^gy)&h^ca
cb= *_i32(a,uint32(l0)+32)
gz= *_i32(a,uint32(b)+uint32(_consts[261]))
*_i32(a,uint32(l0)+32)=(cb^gz)&h^cb
cc= *_i32(a,uint32(l0)+36)
gA= *_i32(a,uint32(b)+uint32(_consts[262]))
*_i32(a,uint32(l0)+36)=(cc^gA)&h^cc
cd= *_i32(a,uint32(l0)+40)
gB= *_i32(a,uint32(b)+uint32(_consts[263]))
*_i32(a,uint32(l0)+40)=(cd^gB)&h^cd
ce= *_i32(a,uint32(l0)+44)
gC= *_i32(a,uint32(b)+uint32(_consts[264]))
*_i32(a,uint32(l0)+44)=(ce^gC)&h^ce
cf= *_i32(a,uint32(l0)+48)
gD= *_i32(a,uint32(b)+uint32(_consts[265]))
*_i32(a,uint32(l0)+48)=(cf^gD)&h^cf
cg= *_i32(a,uint32(l0)+52)
gE= *_i32(a,uint32(b)+uint32(_consts[266]))
*_i32(a,uint32(l0)+52)=(cg^gE)&h^cg
ch= *_i32(a,uint32(l0)+56)
gF= *_i32(a,uint32(b)+uint32(_consts[267]))
*_i32(a,uint32(l0)+56)=(ch^gF)&h^ch
ci= *_i32(a,uint32(l0)+60)
gG= *_i32(a,uint32(b)+uint32(_consts[268]))
*_i32(a,uint32(l0)+60)=(ci^gG)&h^ci
cj= *_i32(a,uint32(l0)+64)
gH= *_i32(a,uint32(b)+uint32(_consts[269]))
*_i32(a,uint32(l0)+64)=(cj^gH)&h^cj
ck= *_i32(a,uint32(l0)+68)
gI= *_i32(a,uint32(b)+uint32(_consts[270]))
*_i32(a,uint32(l0)+68)=(ck^gI)&h^ck
cl= *_i32(a,uint32(l0)+72)
gJ= *_i32(a,uint32(b)+uint32(_consts[271]))
*_i32(a,uint32(l0)+72)=(cl^gJ)&h^cl
cm= *_i32(a,uint32(l0)+76)
gK= *_i32(a,uint32(b)+uint32(_consts[272]))
*_i32(a,uint32(l0)+76)=(cm^gK)&h^cm
cn= *_i32(a,uint32(l0)+80)
gL= *_i32(a,uint32(b)+uint32(_consts[273]))
*_i32(a,uint32(l0)+80)=(cn^gL)&h^cn
co= *_i32(a,uint32(l0)+84)
gM= *_i32(a,uint32(b)+uint32(_consts[274]))
*_i32(a,uint32(l0)+84)=(co^gM)&h^co
cp= *_i32(a,uint32(l0)+88)
gN= *_i32(a,uint32(b)+uint32(_consts[275]))
*_i32(a,uint32(l0)+88)=(cp^gN)&h^cp
cq= *_i32(a,uint32(l0)+92)
gO= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(l0)+92)=(cq^gO)&h^cq
cr= *_i32(a,uint32(l0)+96)
gP= *_i32(a,uint32(b)+uint32(_consts[277]))
*_i32(a,uint32(l0)+96)=(cr^gP)&h^cr
cs= *_i32(a,uint32(l0)+100)
gQ= *_i32(a,uint32(b)+uint32(_consts[278]))
*_i32(a,uint32(l0)+100)=(cs^gQ)&h^cs
ct= *_i32(a,uint32(l0)+104)
gR= *_i32(a,uint32(b)+uint32(_consts[279]))
*_i32(a,uint32(l0)+104)=(ct^gR)&h^ct
cu= *_i32(a,uint32(l0)+108)
gS= *_i32(a,uint32(b)+uint32(_consts[280]))
*_i32(a,uint32(l0)+108)=(cu^gS)&h^cu
cv= *_i32(a,uint32(l0)+112)
gT= *_i32(a,uint32(b)+uint32(_consts[281]))
*_i32(a,uint32(l0)+112)=(cv^gT)&h^cv
gU= *_i32(a,uint32(b)+uint32(_consts[282]))
cw= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(gU^cw)&h^cw
i=0-int32(uint32((q^7)&255-1)>>31)
cx= *_i32(a,uint32(l0))
gV= *_i32(a,uint32(b)+uint32(_consts[283]))
*_i32(a,uint32(l0))=i&(cx^gV)^cx
cy= *_i32(a,uint32(l0)+4)
gW= *_i32(a,uint32(b)+uint32(_consts[284]))
*_i32(a,uint32(l0)+4)=(cy^gW)&i^cy
cz= *_i32(a,uint32(l0)+8)
gX= *_i32(a,uint32(b)+uint32(_consts[285]))
*_i32(a,uint32(l0)+8)=(cz^gX)&i^cz
cA= *_i32(a,uint32(l0)+12)
gY= *_i32(a,uint32(b)+uint32(_consts[286]))
*_i32(a,uint32(l0)+12)=(cA^gY)&i^cA
cB= *_i32(a,uint32(l0)+16)
gZ= *_i32(a,uint32(b)+uint32(_consts[287]))
*_i32(a,uint32(l0)+16)=(cB^gZ)&i^cB
cC= *_i32(a,uint32(l0)+20)
g0= *_i32(a,uint32(b)+uint32(_consts[288]))
*_i32(a,uint32(l0)+20)=(cC^g0)&i^cC
cD= *_i32(a,uint32(l0)+24)
g1= *_i32(a,uint32(b)+uint32(_consts[289]))
*_i32(a,uint32(l0)+24)=(cD^g1)&i^cD
cE= *_i32(a,uint32(l0)+28)
g2= *_i32(a,uint32(b)+uint32(_consts[290]))
*_i32(a,uint32(l0)+28)=(cE^g2)&i^cE
cF= *_i32(a,uint32(l0)+32)
g3= *_i32(a,uint32(b)+uint32(_consts[291]))
*_i32(a,uint32(l0)+32)=(cF^g3)&i^cF
cG= *_i32(a,uint32(l0)+36)
g4= *_i32(a,uint32(b)+uint32(_consts[292]))
*_i32(a,uint32(l0)+36)=(cG^g4)&i^cG
cH= *_i32(a,uint32(l0)+40)
g5= *_i32(a,uint32(b)+uint32(_consts[293]))
*_i32(a,uint32(l0)+40)=(cH^g5)&i^cH
cI= *_i32(a,uint32(l0)+44)
g6= *_i32(a,uint32(b)+uint32(_consts[294]))
*_i32(a,uint32(l0)+44)=(cI^g6)&i^cI
cJ= *_i32(a,uint32(l0)+48)
g7= *_i32(a,uint32(b)+uint32(_consts[295]))
*_i32(a,uint32(l0)+48)=(cJ^g7)&i^cJ
cK= *_i32(a,uint32(l0)+52)
g8= *_i32(a,uint32(b)+uint32(_consts[296]))
*_i32(a,uint32(l0)+52)=(cK^g8)&i^cK
cL= *_i32(a,uint32(l0)+56)
g9= *_i32(a,uint32(b)+uint32(_consts[297]))
*_i32(a,uint32(l0)+56)=(cL^g9)&i^cL
cM= *_i32(a,uint32(l0)+60)
ha= *_i32(a,uint32(b)+uint32(_consts[298]))
*_i32(a,uint32(l0)+60)=(cM^ha)&i^cM
cN= *_i32(a,uint32(l0)+64)
hb= *_i32(a,uint32(b)+uint32(_consts[299]))
*_i32(a,uint32(l0)+64)=(cN^hb)&i^cN
cO= *_i32(a,uint32(l0)+68)
hc= *_i32(a,uint32(b)+uint32(_consts[300]))
*_i32(a,uint32(l0)+68)=(cO^hc)&i^cO
cP= *_i32(a,uint32(l0)+72)
hd= *_i32(a,uint32(b)+uint32(_consts[301]))
*_i32(a,uint32(l0)+72)=(cP^hd)&i^cP
cQ= *_i32(a,uint32(l0)+76)
he= *_i32(a,uint32(b)+uint32(_consts[302]))
*_i32(a,uint32(l0)+76)=(cQ^he)&i^cQ
cR= *_i32(a,uint32(l0)+80)
hf= *_i32(a,uint32(b)+uint32(_consts[303]))
*_i32(a,uint32(l0)+80)=(cR^hf)&i^cR
cS= *_i32(a,uint32(l0)+84)
hg= *_i32(a,uint32(b)+uint32(_consts[304]))
*_i32(a,uint32(l0)+84)=(cS^hg)&i^cS
cT= *_i32(a,uint32(l0)+88)
hh= *_i32(a,uint32(b)+uint32(_consts[305]))
*_i32(a,uint32(l0)+88)=(cT^hh)&i^cT
cU= *_i32(a,uint32(l0)+92)
hi= *_i32(a,uint32(b)+uint32(_consts[306]))
*_i32(a,uint32(l0)+92)=(cU^hi)&i^cU
cV= *_i32(a,uint32(l0)+96)
hj= *_i32(a,uint32(b)+uint32(_consts[307]))
*_i32(a,uint32(l0)+96)=(cV^hj)&i^cV
cW= *_i32(a,uint32(l0)+100)
hk= *_i32(a,uint32(b)+uint32(_consts[308]))
*_i32(a,uint32(l0)+100)=(cW^hk)&i^cW
cX= *_i32(a,uint32(l0)+104)
hl= *_i32(a,uint32(b)+uint32(_consts[309]))
*_i32(a,uint32(l0)+104)=(cX^hl)&i^cX
cY= *_i32(a,uint32(l0)+108)
hm= *_i32(a,uint32(b)+uint32(_consts[310]))
*_i32(a,uint32(l0)+108)=(cY^hm)&i^cY
cZ= *_i32(a,uint32(l0)+112)
hn= *_i32(a,uint32(b)+uint32(_consts[311]))
*_i32(a,uint32(l0)+112)=(cZ^hn)&i^cZ
ho= *_i32(a,uint32(b)+uint32(_consts[312]))
c0= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(ho^c0)&i^c0
j=0-int32(uint32((q^8)&255-1)>>31)
c1= *_i32(a,uint32(l0))
hp= *_i32(a,uint32(b)+uint32(_consts[313]))
*_i32(a,uint32(l0))=j&(c1^hp)^c1
c2= *_i32(a,uint32(l0)+4)
hq= *_i32(a,uint32(b)+uint32(_consts[314]))
*_i32(a,uint32(l0)+4)=(c2^hq)&j^c2
c3= *_i32(a,uint32(l0)+8)
hr= *_i32(a,uint32(b)+uint32(_consts[315]))
*_i32(a,uint32(l0)+8)=(c3^hr)&j^c3
c4= *_i32(a,uint32(l0)+12)
hs= *_i32(a,uint32(b)+uint32(_consts[316]))
*_i32(a,uint32(l0)+12)=(c4^hs)&j^c4
c5= *_i32(a,uint32(l0)+16)
ht= *_i32(a,uint32(b)+uint32(_consts[317]))
*_i32(a,uint32(l0)+16)=(c5^ht)&j^c5
c6= *_i32(a,uint32(l0)+20)
hu= *_i32(a,uint32(b)+uint32(_consts[318]))
*_i32(a,uint32(l0)+20)=(c6^hu)&j^c6
c7= *_i32(a,uint32(l0)+24)
hv= *_i32(a,uint32(b)+uint32(_consts[319]))
*_i32(a,uint32(l0)+24)=(c7^hv)&j^c7
c8= *_i32(a,uint32(l0)+28)
hw= *_i32(a,uint32(b)+uint32(_consts[320]))
*_i32(a,uint32(l0)+28)=(c8^hw)&j^c8
c9= *_i32(a,uint32(l0)+32)
hx= *_i32(a,uint32(b)+uint32(_consts[321]))
*_i32(a,uint32(l0)+32)=(c9^hx)&j^c9
da= *_i32(a,uint32(l0)+36)
hy= *_i32(a,uint32(b)+uint32(_consts[322]))
*_i32(a,uint32(l0)+36)=(da^hy)&j^da
db= *_i32(a,uint32(l0)+40)
hz= *_i32(a,uint32(b)+uint32(_consts[323]))
*_i32(a,uint32(l0)+40)=(db^hz)&j^db
dc= *_i32(a,uint32(l0)+44)
hA= *_i32(a,uint32(b)+uint32(_consts[324]))
*_i32(a,uint32(l0)+44)=(dc^hA)&j^dc
dd= *_i32(a,uint32(l0)+48)
hB= *_i32(a,uint32(b)+uint32(_consts[325]))
*_i32(a,uint32(l0)+48)=(dd^hB)&j^dd
de= *_i32(a,uint32(l0)+52)
hC= *_i32(a,uint32(b)+uint32(_consts[326]))
*_i32(a,uint32(l0)+52)=(de^hC)&j^de
df= *_i32(a,uint32(l0)+56)
hD= *_i32(a,uint32(b)+uint32(_consts[327]))
*_i32(a,uint32(l0)+56)=(df^hD)&j^df
dg= *_i32(a,uint32(l0)+60)
hE= *_i32(a,uint32(b)+uint32(_consts[328]))
*_i32(a,uint32(l0)+60)=(dg^hE)&j^dg
dh= *_i32(a,uint32(l0)+64)
hF= *_i32(a,uint32(b)+uint32(_consts[329]))
*_i32(a,uint32(l0)+64)=(dh^hF)&j^dh
di= *_i32(a,uint32(l0)+68)
hG= *_i32(a,uint32(b)+uint32(_consts[330]))
*_i32(a,uint32(l0)+68)=(di^hG)&j^di
dj= *_i32(a,uint32(l0)+72)
hH= *_i32(a,uint32(b)+uint32(_consts[331]))
*_i32(a,uint32(l0)+72)=(dj^hH)&j^dj
dk= *_i32(a,uint32(l0)+76)
hI= *_i32(a,uint32(b)+uint32(_consts[332]))
*_i32(a,uint32(l0)+76)=(dk^hI)&j^dk
dl= *_i32(a,uint32(l0)+80)
hJ= *_i32(a,uint32(b)+uint32(_consts[333]))
*_i32(a,uint32(l0)+80)=(dl^hJ)&j^dl
dm= *_i32(a,uint32(l0)+84)
hK= *_i32(a,uint32(b)+uint32(_consts[334]))
*_i32(a,uint32(l0)+84)=(dm^hK)&j^dm
dn= *_i32(a,uint32(l0)+88)
hL= *_i32(a,uint32(b)+uint32(_consts[335]))
*_i32(a,uint32(l0)+88)=(dn^hL)&j^dn
do= *_i32(a,uint32(l0)+92)
hM= *_i32(a,uint32(b)+uint32(_consts[336]))
*_i32(a,uint32(l0)+92)=(do^hM)&j^do
dp= *_i32(a,uint32(l0)+96)
hN= *_i32(a,uint32(b)+uint32(_consts[337]))
*_i32(a,uint32(l0)+96)=(dp^hN)&j^dp
dq= *_i32(a,uint32(l0)+100)
hO= *_i32(a,uint32(b)+uint32(_consts[338]))
*_i32(a,uint32(l0)+100)=(dq^hO)&j^dq
dr= *_i32(a,uint32(l0)+104)
hP= *_i32(a,uint32(b)+uint32(_consts[339]))
*_i32(a,uint32(l0)+104)=(dr^hP)&j^dr
ds= *_i32(a,uint32(l0)+108)
hQ= *_i32(a,uint32(b)+uint32(_consts[340]))
*_i32(a,uint32(l0)+108)=(ds^hQ)&j^ds
dt= *_i32(a,uint32(l0)+112)
hR= *_i32(a,uint32(b)+uint32(_consts[341]))
*_i32(a,uint32(l0)+112)=(dt^hR)&j^dt
hS= *_i32(a,uint32(b)+uint32(_consts[342]))
du= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(hS^du)&j^du
iy= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(n)+40)=iy
iz= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(n)+32)=iz
iA= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(n)+24)=iA
iB= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(n)+16)=iB
iC= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(n)+8)=iC
iD= *_i64(a,uint32(l0))
*_i64(a,uint32(n)+48)=iD
iE= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(n)+56)=iE
iF= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(n)+64)=iF
iG= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(n)+72)=iG
iH= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(n)+80)=iH
p=0
hT= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(n)+88)=p-hT
hU= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(n)+92)=p-hU
hV= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(n)+96)=p-hV
hW= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(n)+100)=p-hW
hX= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(n)+104)=p-hX
hY= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(n)+108)=p-hY
hZ= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(n)+112)=p-hZ
h0= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(n)+116)=p-h0
h1= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(n)+120)=p-h1
h2= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(n)+124)=p-h2
k=n+8
l=p-int32(uint32(l2&128)>>7)
dv= *_i32(a,uint32(l0))
h3= *_i32(a,uint32(k))
*_i32(a,uint32(l0))=l&(dv^h3)^dv
dw= *_i32(a,uint32(l0)+4)
h4= *_i32(a,uint32(k)+4)
*_i32(a,uint32(l0)+4)=(dw^h4)&l^dw
dx= *_i32(a,uint32(l0)+8)
h5= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+8)=(dx^h5)&l^dx
dy= *_i32(a,uint32(l0)+12)
h6= *_i32(a,uint32(k)+12)
*_i32(a,uint32(l0)+12)=(dy^h6)&l^dy
dz= *_i32(a,uint32(l0)+16)
h7= *_i32(a,uint32(k)+16)
*_i32(a,uint32(l0)+16)=(dz^h7)&l^dz
dA= *_i32(a,uint32(l0)+20)
h8= *_i32(a,uint32(k)+20)
*_i32(a,uint32(l0)+20)=(dA^h8)&l^dA
dB= *_i32(a,uint32(l0)+24)
h9= *_i32(a,uint32(k)+24)
*_i32(a,uint32(l0)+24)=(dB^h9)&l^dB
dC= *_i32(a,uint32(l0)+28)
ia= *_i32(a,uint32(k)+28)
*_i32(a,uint32(l0)+28)=(dC^ia)&l^dC
dD= *_i32(a,uint32(l0)+32)
ib= *_i32(a,uint32(k)+32)
*_i32(a,uint32(l0)+32)=(dD^ib)&l^dD
dE= *_i32(a,uint32(l0)+36)
ic= *_i32(a,uint32(k)+36)
*_i32(a,uint32(l0)+36)=(dE^ic)&l^dE
dF= *_i32(a,uint32(l0)+40)
id= *_i32(a,uint32(k)+40)
*_i32(a,uint32(l0)+40)=(dF^id)&l^dF
dG= *_i32(a,uint32(l0)+44)
ie= *_i32(a,uint32(k)+44)
*_i32(a,uint32(l0)+44)=(dG^ie)&l^dG
dH= *_i32(a,uint32(l0)+48)
ig= *_i32(a,uint32(k)+48)
*_i32(a,uint32(l0)+48)=(dH^ig)&l^dH
dI= *_i32(a,uint32(l0)+52)
ih= *_i32(a,uint32(k)+52)
*_i32(a,uint32(l0)+52)=(dI^ih)&l^dI
dJ= *_i32(a,uint32(l0)+56)
ii= *_i32(a,uint32(k)+56)
*_i32(a,uint32(l0)+56)=(dJ^ii)&l^dJ
dK= *_i32(a,uint32(l0)+60)
ij= *_i32(a,uint32(k)+60)
*_i32(a,uint32(l0)+60)=(dK^ij)&l^dK
dL= *_i32(a,uint32(l0)+64)
ik= *_i32(a,uint32(k)+64)
*_i32(a,uint32(l0)+64)=(dL^ik)&l^dL
dM= *_i32(a,uint32(l0)+68)
il= *_i32(a,uint32(k)+68)
*_i32(a,uint32(l0)+68)=(dM^il)&l^dM
dN= *_i32(a,uint32(l0)+72)
im= *_i32(a,uint32(k)+72)
*_i32(a,uint32(l0)+72)=(dN^im)&l^dN
dO= *_i32(a,uint32(l0)+76)
in= *_i32(a,uint32(k)+76)
*_i32(a,uint32(l0)+76)=(dO^in)&l^dO
dP= *_i32(a,uint32(l0)+80)
io= *_i32(a,uint32(k)+80)
*_i32(a,uint32(l0)+80)=(dP^io)&l^dP
dQ= *_i32(a,uint32(l0)+84)
ip= *_i32(a,uint32(k)+84)
*_i32(a,uint32(l0)+84)=(dQ^ip)&l^dQ
dR= *_i32(a,uint32(l0)+88)
iq= *_i32(a,uint32(k)+88)
*_i32(a,uint32(l0)+88)=(dR^iq)&l^dR
dS= *_i32(a,uint32(l0)+92)
ir= *_i32(a,uint32(k)+92)
*_i32(a,uint32(l0)+92)=(dS^ir)&l^dS
dT= *_i32(a,uint32(l0)+96)
is= *_i32(a,uint32(k)+96)
*_i32(a,uint32(l0)+96)=(dT^is)&l^dT
dU= *_i32(a,uint32(l0)+100)
it= *_i32(a,uint32(k)+100)
*_i32(a,uint32(l0)+100)=(dU^it)&l^dU
dV= *_i32(a,uint32(l0)+104)
iu= *_i32(a,uint32(k)+104)
*_i32(a,uint32(l0)+104)=(dV^iu)&l^dV
dW= *_i32(a,uint32(l0)+108)
iv= *_i32(a,uint32(k)+108)
*_i32(a,uint32(l0)+108)=(dW^iv)&l^dW
dX= *_i32(a,uint32(l0)+112)
iw= *_i32(a,uint32(k)+112)
*_i32(a,uint32(l0)+112)=(dX^iw)&l^dX
ix= *_i32(a,uint32(k)+116)
dY= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(ix^dY)&l^dY
m.G0=n+128
return
}
func Fn18908(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var c int64
var r,d,s,t,e,u,f,g,v,w,x,h,y,o,z,A int32
var i,B,C,D,j,E,p,F,G,q,H,I,J,k,K,L int32
var N,l,O,P,Q,n,R,b int32
c=l1
r=m.G0
d=r-16
m.G0=d
*_i64(a,uint32(d)+8)=c
if l0==0{goto d
}
*_i32(a,uint32(l0)+16)=0
f= *_i32(a,uint32(l0)+4)
if f==1{goto e
}
if c<0{goto c
}
if f!=2{goto c
}
i= *_i32(a,uint32(l0)+8)
if i==0{goto f
}
B= *_i32(a,uint32(l0)+12)
switch B-4{case 0:goto g
default:case 4:goto h
}
p=8
F=Fn18898(m,l0,d+p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=F
b:m.G0=d+16
return b
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123201,780,9392907)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
u=m.ExcPending
if u==0{b=e
goto b
}
a:return 0
e:g= *_i32(a,uint32(l0)+8)
if g==0{goto i
}
v= *_i32(a,uint32(l0)+12)
switch v-4{case 0:goto j
default:case 4:goto k
}
o=8
z=Fn18898(m,l0,d+o,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z
goto b
i: *_i32(a,uint32(l0)+16)=8
b=1
goto b
k: *_i64(a,uint32(g))=c
*_i32(a,uint32(l0)+16)=8
b=1
goto b
j:if uint64(c+2147483648)<=4294967295{goto l
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,797,9392907)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,15,126,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=h
goto b
l: *_u32(a,uint32(g))=uint32(c)
*_i32(a,uint32(l0)+16)=4
b=1
goto b
c:if f==3{goto m
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9123201,851,9392907)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
Fn17930(m,15,129,n,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=n
goto b
f: *_i32(a,uint32(l0)+16)=8
b=1
goto b
h: *_i64(a,uint32(i))=c
*_i32(a,uint32(l0)+16)=8
b=1
goto b
g:if uint64(c)<=4294967295{goto n
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9123201,819,9392907)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=0
Fn17930(m,15,126,j,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=j
goto b
n: *_u32(a,uint32(i))=uint32(c)
*_i32(a,uint32(l0)+16)=4
b=1
goto b
m:q= *_i32(a,uint32(l0)+8)
if q==0{goto o
}
H= *_i32(a,uint32(l0)+12)
if H==8{goto p
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9123201,847,9392907)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,15,130,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=l
goto b
o: *_i32(a,uint32(l0)+16)=8
b=1
goto b
p:if uint64(c+9007199254740991)<=18014398509481982{goto q
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123201,844,9392907)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
Fn17930(m,15,123,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=k
goto b
q: *_i32(a,uint32(l0)+16)=8
*_f64(a,uint32(q))=base.F64_convert_i64_s(c)
b=1
goto b
}
func Fn18977(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,U,V,W,d,h,X,Y,Z,A,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,b,ak,al,i,q,r,j,c,am,an,ao,e int32
var ap,aq,ar,as,B,C,D,at,E,s,au,F,G,H,I,J int32
var av,f,K,t,k,u,aw,ax,ay,v,az,aA,L,N,O,P int32
var l,w,n,o,x,aB,aC,aD,g,y,aE,Q,aF,aG,R,aH int32
var aI,aJ,S,T,aK,p int32
_,_=ad,aH
z=0
U=m.G0
V=m.G4
if U-V<65536{goto j
}
W=m.G0
d=W-16
m.G0=d
*_i32(a,uint32(d)+12)=0
h=Fn18739(m,l0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h==0{goto k
}
l:ab=Fn18738(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto m
}
n:if h==0{goto o
}
af=Fn18976(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{p=z
goto b
}
ah= *_i32(a,uint32(h)+16)
ai= *_i32(a,uint32(ah))
if base.B2i32(ai==1)==0{p=z
goto b
}
aj= *_i32(a,uint32(h)+4)
b=Fn19434(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if b==0{goto p
}
if b==0{goto q
}
al= *_i32(a,uint32(b))
i=al
r:if i<=0{goto s
}
q=i
r=i
t:j=0
c=q-1
if b==j{e=j
goto c
}
if c<0{e=j
goto c
}
am= *_i32(a,uint32(b))
if am<=c{e=j
goto c
}
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(an+c<<2))
e=ao
c:ap= *_i32(a,uint32(e)+4)
aq= *_i32(a,uint32(ap))
if base.B2i32(aq==1)==0{N=q
O=j
P=r
goto h
}
ar=int32(*_u8(a,uint32(e)))
if ar&2!=0{goto u
}
if b==0{goto d
}
if c<0{goto d
}
s= *_i32(a,uint32(b))
if s<=c{goto d
}
au= *_i32(a,uint32(b)+4)
F=au+c<<2
if s-1!=c{goto v
}
I=s
J=c
w: *_i32(a,uint32(b))=J
av= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(av!=0)|base.B2i32(I<3)
d:f=r-1
x:if 1<uint32(q){q=c
r=f
goto t
}
K=1
t=0
if f<=t{l=t
w=K
n=f
goto e
}
k=0
y:u=0
if b==u{v=u
goto f
}
if k<0{v=u
goto f
}
aw= *_i32(a,uint32(b))
if aw<=k{v=u
goto f
}
ax= *_i32(a,uint32(b)+4)
ay= *_i32(a,uint32(ax+k<<2))
v=ay
f:az=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,v,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto z
}
L=k+1
if f!=L{k=L
goto y
}
l=t
w=K
n=f
e:if n<=l{goto A
}
o=l
B:x=0
if b==x{g=x
goto g
}
if o<0{g=x
goto g
}
aB= *_i32(a,uint32(b))
if aB<=o{g=x
goto g
}
aC= *_i32(a,uint32(b)+4)
aD= *_i32(a,uint32(aC+o<<2))
g=aD
g:y=g+16
aE= *_i32(a,uint32(y))
Q=aE+ -1
*_i32(a,uint32(y))=Q
*_i32(a,uint32(d+12))=Q
aF= *_i32(a,uint32(d)+12)
if aF<=0{goto C
}
i:aJ= *_i32(a,uint32(g)+8)
S=aJ-1
*_i32(a,uint32(g)+8)=S
*_i32(a,uint32(d)+12)=S
T=o+1
if n!=T{o=T
goto B
}
A:Fn19439(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
p=w
b:m.G0=d+16
return p
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A=0
Fn17930(m,15,786691,A,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto l
m:ad=Fn18804(m,64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto n
o:p=1
goto b
p:p=z
goto b
h:l=N
w=O
n=P
goto e
q:i= -1
goto r
s:N=0
O=1
P=i
goto h
u:as= *_i32(a,uint32(e)+8)
B=1
C=as+B
*_i32(a,uint32(e)+8)=C
*_i32(a,uint32(d)+12)=C
D=e+16
at= *_i32(a,uint32(D))
E=at+B
*_i32(a,uint32(D))=E
*_i32(a,uint32(d+12))=E
f=r
goto x
v:G=(s+(c^ -1))<<2
if G!=0{goto D
}
E:H= *_i32(a,uint32(b))
I=H
J=H-1
goto w
D:base.MemoryCopy(m,F,F+4,G)
goto E
z:l=t
w=0
n=f
goto e
C:aG= *_i32(a,uint32(y))
R=aG+1
*_i32(a,uint32(y))=R
*_i32(a,uint32(d+12))=R
aH=Fn18961(m,g,0,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto i
goto i
}
func Fn19229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,aG,aH,aI,aJ,r,aK,aL,aM,aN,aO,ae,af,aP,aQ,s int32
var t,aR,B,ag,ah,C,u,aS,c,aT,aU,aV,h,aW,ai,aX int32
var O,P,aY,aZ,aj,a0,ak,v,Q,D,a1,a2,a3,i,R,a4 int32
var al,am,a5,an,ao,w,l,a6,ap,a7,aq,x,e,E,F,S int32
var G,a8,a9,ba,f,bb,ar,H,I,as,at,J,T,U,g,b int32
var y,K,au,bc,av,aw,bd,be,ax,bf,bg,bh,bi,bj,bk,L int32
var ay,az,V,W,X,d,Y,bl,Z,aa,N,z,A,aA,aB,bm int32
var aC,j,n,bn,bo,bp,bq,br,aD,bs,o,p,bt,aE,k,bu int32
var ab,bv,aF,ac,ad,bw,bx int64
_=bl
q=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto u
}
aI=m.G0
m.G0=aI-32
if l3!=0{goto v
}
r=q
w:if l0==0{goto x
}
if l1<=0{goto y
}
if l4==0{goto z
}
aK= *_i32(a,uint32(l0))
aL=Fn18738(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto A
}
B:ae= *_i32(a,uint32(l0)+4)
if ae==0{goto C
}
af=ae+l1&3<<4
aP= *_i32(a,uint32(af)+4)
aQ= *_i32(a,uint32(aP))
if base.B2i32(aQ==1)==0{goto D
}
s= *_i32(a,uint32(af))
ab=base.I64_extend_i32_u(l1)
t=0
if s==t{c=t
goto d
}
aR= *_i32(a,uint32(s)+16)
if aR==0{c=t
goto d
}
bv= *_i64(a,uint32(s)+8)
if uint64(bv)<uint64(ab){c=t
goto d
}
B= *_i32(a,uint32(s)+20)
if B==0{u=B
goto h
}
ag= *_i32(a,uint32(s))
if ag<2{u=B
goto h
}
aF=base.I64_extend_i32_u(ag)
ah=B
ac=aF
ad=aF<<2-4
E:C= *_i32(a,uint32(ah+base.I32_wrap_i64(int64(uint64(ab)>>(uint(ad)%64)))&15<<2))
if C==0{u=C
goto h
}
if 2<uint64(ac){ah=C
ac=ac-1
ad=ad-4
goto E
}
u=C
h:if u==0{c=t
goto d
}
aS= *_i32(a,uint32(u+base.I32_wrap_i64(ab)&15<<2))
c=aS
d:if c==0{goto F
}
if l2!=0{goto G
}
h=0
H:aW= *_i32(a,uint32(l0))
ai=Fn18739(m,aW,14)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if ai==0{goto o
}
O= *_i32(a,uint32(ai))
if O==0{goto o
}
if h==0{goto I
}
P=Fn19246(m,h,O)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn19245(m,h)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if P!=0{w=P
l=P
goto i
}
p:ao=0
o=ao
p=ao
c:Fn19245(m,p)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aE=o
J:k=aE
b:bu=m.G0
m.G0=bu+32
return k
u:base.Wasm_trap_unreachable()
for{}
v:aJ= *_i32(a,uint32(l3))
r=aJ
goto w
x:k=0
goto b
y:k=0
goto b
z:k=0
goto b
a:return 0
A:aN=Fn18804(m,64)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{aE=q
goto J
}
goto B
C:k=0
goto b
D:k=0
goto b
F:k=0
goto b
G:aT= *_i32(a,uint32(l0))
aU=Fn19243(m,aT,l2,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
h=aU
goto H
K:o=0
p=l
goto c
e:bn= *_i32(a,uint32(j)+8)
bo= *_i32(a,uint32(j)+12)
bp=m.T0[bo].(func(*base.Module,int32)int32)(m,bn)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto L
}
br= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l4))=br
aD=1
if l3==0{o=aD
p=n
goto c
}
bs= *_i32(a,uint32(j))
*_i32(a,uint32(l3))=bs
o=aD
p=n
goto c
i:a6=int32(*_u8(a,uint32(w)+4))
ap= *_i32(a,uint32(c)+4)
if ap==0{goto M
}
a7= *_i32(a,uint32(ap))
aq=a7
N:if aq<=0{goto O
}
x=0
e= -1
E=q
F=q
P:S= *_i32(a,uint32(c)+4)
G=0
if S==G{f=G
goto j
}
if x<0{f=G
goto j
}
a8= *_i32(a,uint32(S))
if a8<=x{f=G
goto j
}
a9= *_i32(a,uint32(S)+4)
ba= *_i32(a,uint32(a9+x<<2))
f=ba
j:if f==0{N=e
z=E
A=F
goto k
}
if r!=0{goto Q
}
R:ar= *_i32(a,uint32(f)+4)
H=0
I= *_i32(a,uint32(w))
if I<=H{goto S
}
as=H
at=H
J=H
T:T=ar+8+J*24
U=as
g=at
U:b=w+U*24
y=U
V:K= *_i32(a,uint32(b+16))
if K==2{goto W
}
bc= *_i32(a,uint32(ar))
if bc<=J{goto q
}
av= *_i32(a,uint32(b+8))
aw= *_i32(a,uint32(T))
if aw<av{V=y
W=g
goto r
}
if av!=aw{goto q
}
bd= *_i32(a,uint32(b+12))
be= *_i32(a,uint32(T)+4)
if bd==be{goto X
}
ax=1
Y:if ax==K{goto Z
}
bf=int32(*_u8(a,uint32(b+20)))
if bf&1!=0{az=g
goto s
}
d= -1
f:if e<d{goto aa
}
Y=e
ab:bl=base.B2i32(d<=e)
if d<=e{goto ac
}
Z=f
ad:if d<=e{goto ae
}
aa=1
af:if d<=e{goto ag
}
if a6&1==0{j=f
n=l
goto e
}
N=Y
z=Z
A=aa
k:aA=x+1
aB= *_i32(a,uint32(c)+4)
if aB==0{goto ah
}
bm= *_i32(a,uint32(aB))
aC=bm
ai:if aA<aC{x=aA
e=N
E=z
F=A
goto P
}
if A==0{goto K
}
j=z
n=l
goto e
o:if h!=0{w=h
l=h
goto i
}
aj= *_i32(a,uint32(c)+4)
if aj==0{goto aj
}
a0= *_i32(a,uint32(aj))
ak=a0
ak:if ak<=0{goto p
}
v=0
al:Q= *_i32(a,uint32(c)+4)
D=0
if Q==D{i=D
goto l
}
if v<0{i=D
goto l
}
a1= *_i32(a,uint32(Q))
if a1<=v{i=D
goto l
}
a2= *_i32(a,uint32(Q)+4)
a3= *_i32(a,uint32(a2+v<<2))
i=a3
l:if i!=0{goto am
}
an:al=v+1
am= *_i32(a,uint32(c)+4)
if am==0{goto ao
}
a5= *_i32(a,uint32(am))
an=a5
ap:if al<an{v=al
goto al
}
goto p
I:w=O
l=q
goto i
aj:ak= -1
goto ak
am:R=0
if r==R{j=i
n=R
goto e
}
a4= *_i32(a,uint32(i))
if a4==r{j=i
n=R
goto e
}
goto an
ao:an= -1
goto ap
M:aq= -1
goto N
O:o=0
p=l
goto c
Q:bb= *_i32(a,uint32(f))
if bb!=r{N=e
z=E
A=F
goto k
}
goto R
S:d=0
goto f
aq:d=X
goto f
m:goto aq
r:if V<I{as=V
at=W
J=J+1
goto T
}
X=W
goto m
ar:V=y+1
W=az
goto r
W:au=y+1
if au<I{b=b+24
y=au
goto V
}
X=g
goto m
s:goto ar
q:bg= *_i32(a,uint32(b+12))
switch bg{case 0:goto as
default:case 2:goto at
}
t:bk=int32(*_u8(a,uint32(b+20)))
if bk&1!=0{L=g
goto n
}
d= -1
goto f
X:bw= *_i64(a,uint32(b+24))
bx= *_i64(a,uint32(T)+16)
ax=base.B2i32(bw!=bx)
goto Y
Z:az=g+1
goto s
n:ay=y+1
if ay<I{U=ay
g=L
goto U
}
X=L
goto m
g:L=g+1
goto n
as:switch K{case 0:goto au
case 1:goto av
default:goto g
}
at:if K==1{goto g
}
bh=int32(*_u8(a,uint32(b+20)))
if bh&1!=0{L=g
goto n
}
d= -1
goto f
au:bj= *_i32(a,uint32(b+24))
if bj!=2{goto t
}
goto g
av:bi= *_i32(a,uint32(b+24))
if bi!=2{goto g
}
goto t
aa:Y=d
goto ab
ac:Z=E
goto ad
ae:aa=F
goto af
ag:N=Y
z=Z
A=aa
goto k
ah:aC= -1
goto ai
L:o=0
p=n
goto c
}
func Fn19777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,N,O,P,v,r,g,k,Q,R,S,f,e,w,T int32
var U,d,V,W,x,X,y,z,A,Y,Z,B,aa,C,s,l int32
var ab,ac,ad,n,ae,af,o,ag,ah,ai,aj,D,ak,E,h,t int32
var p,al,am,an,i,ao,ap,aq,ar,q,as,at,au,av,F,G int32
var aw,H,ax,ay,az,u,aA,aB,aC,aD,aE,aF,I,J,aG,K int32
var L,aH,c int32
j=m.G0
b=j+ -64
m.G0=b
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l3
N=Fn17237(m,l2,9792129,j+-16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<=0{goto j
}
if l1==0{goto k
}
P= *_i32(a,uint32(l1))
v=P
l:if v<=0{c=1
goto b
}
r=l3+4
g=0
m:k=0
if l1==k{f=k
goto c
}
if g<0{f=k
goto c
}
Q= *_i32(a,uint32(l1))
if Q<=g{f=k
goto c
}
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(R+g<<2))
f=S
c:e= *_i32(a,uint32(f))
if e==0{goto d
}
w= *_i32(a,uint32(e))
T= *_i32(a,uint32(w))
U= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b)+44)=U
*_i32(a,uint32(b)+40)=T
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=r
d=0
V=Fn17237(m,l2,9732402,j+-32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<=0{c=d
goto b
}
x= *_i32(a,uint32(e)+4)
if x==0{goto n
}
X= *_i32(a,uint32(x))
y=X
o: *_i32(a,uint32(b)+16)=r
z=9844351
*_i32(a,uint32(b)+20)=z
if 1<y{goto p
}
A=z
q: *_i32(a,uint32(b)+24)=A
Y=Fn17237(m,l2,9612740,j+-48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<=0{c=d
goto b
}
B= *_i32(a,uint32(e)+4)
if B==0{goto r
}
aa= *_i32(a,uint32(B))
C=aa
s:if C<=0{goto e
}
s= *_i32(a,uint32(e)+4)
l=0
if s==l{n=l
goto g
}
ab= *_i32(a,uint32(s))
if ab<=l{n=l
goto g
}
ac= *_i32(a,uint32(s)+4)
ad= *_i32(a,uint32(ac+0))
n=ad
g:if n==0{goto t
}
u:o=Fn19785(m,0,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if o==0{goto v
}
ah=Fn17213(m,l2,o)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{L=o
goto h
}
Fn18829(m,o,9132186,53)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
D= *_i32(a,uint32(e)+4)
if D==0{goto w
}
ak= *_i32(a,uint32(D))
E=ak
x:if E<2{goto e
}
h=1
y:t= *_i32(a,uint32(e)+4)
p=0
if t==p{i=p
goto f
}
if h<0{i=p
goto f
}
al= *_i32(a,uint32(t))
if al<=h{i=p
goto f
}
am= *_i32(a,uint32(t)+4)
an= *_i32(a,uint32(am+h<<2))
i=an
f:ao=Fn17213(m,l2,9716809)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<=0{goto z
}
if i!=0{goto i
}
aq=Fn17213(m,l2,9526282)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<aq{goto i
}
c=d
b:m.G0=b- -64
return c
a:return 0
j:c=0
goto b
k:v= -1
goto l
A:Fn18829(m,L,9132186,50)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=d
goto b
h:goto A
d:u= *_i32(a,uint32(f)+4)
if u!=0{goto B
}
C:aE=Fn17213(m,l2,9843593)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<=0{c=0
goto b
}
I=1
J=g+I
if l1==0{goto D
}
aG= *_i32(a,uint32(l1))
K=aG
E:if J<K{g=J
goto m
}
c=I
goto b
n:y= -1
goto o
p:A=8635180
goto q
e:ax= *_i32(a,uint32(f)+4)
if ax==0{goto d
}
ay=Fn17213(m,l2,9843598)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<=0{c=d
goto b
}
goto d
r:C= -1
goto s
t:ae=Fn17213(m,l2,9526282)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{c=d
goto b
}
goto u
v:c=d
goto b
w:E= -1
goto x
z:c=d
goto b
i:q=Fn19785(m,0,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if q==0{c=d
goto b
}
at=Fn17213(m,l2,q)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{L=q
goto h
}
Fn18829(m,q,9132186,53)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
F=h+1
G= *_i32(a,uint32(e)+4)
if G==0{goto F
}
aw= *_i32(a,uint32(G))
H=aw
G:if F<H{h=F
goto y
}
goto e
F:H= -1
goto G
B:aA= *_i32(a,uint32(u))
aB= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b)+12)=aB
*_i32(a,uint32(b)+8)=aA
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=r
aC=Fn17237(m,l2,8604913,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<0{c=0
goto b
}
goto C
D:K= -1
goto E
}
func Fn19932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,A,U,i,V,B,W,t,l,X,Y,Z,j,C,aa,e int32
var u,n,ab,ac,ad,g,ae,af,ag,ah,D,ai,aj,E,v,F int32
var ak,al,w,o,am,an,ao,h,ap,aq,ar,as,b,at,au,av int32
var aw,G,k,p,ax,ay,az,c,aA,aB,H,aC,I,J,aD,K int32
var aE,aF,aG,aH,aI,L,aJ,aK,aL,aM,aN,aO,N,x,O,q int32
var y,z,r,aP,aQ,aR,s,P,aS,aT,aU,Q,R,aV,S,aW int32
var aX,T,f int32
_,_,_=ap,au,aL
d= *_i32(a,uint32(l0)+136)
A= *_i32(a,uint32(l0)+84)
if A==0{goto n
}
U= *_i32(a,uint32(A))
i=U
o:if d==0{goto b
}
if l1<=0{goto b
}
V= *_i32(a,uint32(d)+20)
if V&5==0{goto b
}
if i<=l1{goto b
}
B= *_i32(a,uint32(l0)+136)
if B==0{goto b
}
W=int32(*_u8(a,uint32(B)+20))
if W&5==0{goto b
}
t= *_i32(a,uint32(l0)+84)
l=0
if t==l{j=l
goto d
}
if l1<0{j=l
goto d
}
X= *_i32(a,uint32(t))
if X<=l1{j=l
goto d
}
Y= *_i32(a,uint32(t)+4)
Z= *_i32(a,uint32(Y+l1<<2))
j=Z
d:if j==0{goto b
}
C=Fn19902(m,l0,j,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if C<0{goto p
}
if C==0{goto b
}
*_i32(a,uint32(l0)+80)=l1-1
q:f=1
c:return f
n:i= -1
goto o
i:R= *_i32(a,uint32(d)+4)
if R==0{goto r
}
aV= *_i32(a,uint32(R))
S=aV
s:if S<=0{f=1
goto c
}
aW= *_i32(a,uint32(d)+28)
if aW<0{goto t
}
u:aX= *_i32(a,uint32(d)+24)
if 0<=aX{goto v
}
T=3
w:return T
j:if y==0{goto x
}
P=y
y: *_i32(a,uint32(l0)+100)=28
*_i32(a,uint32(l0)+104)=P
aS= *_i32(a,uint32(l0)+32)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto z
}
Q=2
A:return Q
k: *_i32(a,uint32(N))=x
q=x
y=O
goto j
e:Fn19522(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
return 3
b:if l1<i{goto B
}
F=3
if l1!=i{f=F
goto c
}
ak= *_i32(a,uint32(l0)+20)
al=int32(*_u8(a,uint32(ak)+22))
if al&8==0{f=F
goto c
}
w= *_i32(a,uint32(l0)+84)
o=0
if w==o{h=o
goto l
}
am= *_i32(a,uint32(w))
if am<=o{h=o
goto l
}
an= *_i32(a,uint32(w)+4)
ao= *_i32(a,uint32(an+0))
h=ao
l:ap=Fn17932(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(h)+40)
as= *_i32(a,uint32(l0)+64)
b=m.T0[as].(func(*base.Module,int32,int32)int32)(m,l0,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn17933(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if b==0{goto C
}
if b==0{goto D
}
aw= *_i32(a,uint32(b))
G=aw
E:if G<=0{goto e
}
k=0
F:p=0
if b==p{c=p
goto f
}
if k<0{c=p
goto f
}
ax= *_i32(a,uint32(b))
if ax<=k{c=p
goto f
}
ay= *_i32(a,uint32(b)+4)
az= *_i32(a,uint32(ay+k<<2))
c=az
f:aA=Fn19822(m,c,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto G
}
if c==0{goto e
}
J= *_i32(a,uint32(c)+112)
*_i32(a,uint32(c)+112)=J+1
Fn19522(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if base.B2i32(0<J)==0{f= -1
goto c
}
K=0
aE= *_i32(a,uint32(l0)+20)
aF= *_i32(a,uint32(aE)+28)
aG=Fn19880(m,c,aF,K)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=2{goto H
}
Fn20024(m,c)
a=m.M
aI=m.ExcPending
if aI==0{N=l0+96
x=K
O=h
goto k
}
a:return 0
p:return-1
m:if d!=0{goto i
}
goto q
H:aK= *_i32(a,uint32(l0)+84)
aL=Fn19454(m,aK,0,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn20024(m,h)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
goto m
I:L=l0+96
if 0<=e{N=L
x=e
O=g
goto k
}
aJ= *_i32(a,uint32(L))
q=aJ
y=g
goto j
B:e=l1
J:u= *_i32(a,uint32(l0)+84)
n=0
if u==n{g=n
goto g
}
if e<0{g=n
goto g
}
ab= *_i32(a,uint32(u))
if ab<=e{g=n
goto g
}
ac= *_i32(a,uint32(u)+4)
ad= *_i32(a,uint32(ac+e<<2))
g=ad
g:ae= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(ae)+28)
ag=Fn19880(m,g,af,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
switch ag-1{case 0:goto m
case 1:goto I
default:}
D=e+1
if i!=D{e=D
goto J
}
ai= *_i32(a,uint32(l0)+20)
aj= *_i32(a,uint32(ai)+20)
E=aj&524288
if E!=0{goto K
}
v=3
L:if d==0{f=v
goto c
}
if E==0{f=v
goto c
}
goto i
K:v=1
goto L
C:return-1
D:G= -1
goto E
G:H=k+1
if b==0{goto M
}
aC= *_i32(a,uint32(b))
I=aC
N:if H<I{k=H
goto F
}
goto e
M:I= -1
goto N
x:z= *_i32(a,uint32(l0)+84)
r=0
if z==r{s=r
goto h
}
if q<0{s=r
goto h
}
aP= *_i32(a,uint32(z))
if aP<=q{s=r
goto h
}
aQ= *_i32(a,uint32(z)+4)
aR= *_i32(a,uint32(aQ+q<<2))
s=aR
h:P=s
goto y
z:Q=3
goto A
r:S= -1
goto s
t: *_i32(a,uint32(d)+28)=l1
goto u
v:T=1
goto w
}
func Fn20223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,G,H,j,I,J,K,L,N,O,l,s,t,P,Q,R int32
var S,T,U,u,V,W,X,d,n,Y,c,Z,aa,ab,v,o int32
var f,e,w,ac,b,ad,ae,af,h,k,x,y,ag,z,ah,A int32
var ai,aj,p,q,r,B,ak,al,C,D,E,g,i,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int64
var aD,aE,aF,aG int64
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
m.G0=H-32
j=0
I=int32(*_u8(a,uint32(l0)+780))
if I&1==j{g=j
goto b
}
J= *_i32(a,uint32(l0)+776)
switch J{case 0,3:g=j
goto b
case 1:goto e
default:}
f: *_i32(a,uint32(l2))=0
l= *_i32(a,uint32(l0)+788)
if l!=0{goto g
}
h:u= *_i32(a,uint32(l0)+792)
if u!=0{goto i
}
j:X=int32(*_u8(a,uint32(l0)+80))
if X&2!=0{goto k
}
o=0
f= *_i32(a,uint32(l0)+784)
if f==o{g=o
goto b
}
e=l0+624
w=l0+796
ac=m.G0
b=ac-16
m.G0=b
if 4294967280<=uint32(f-17){goto l
}
E= -1
m:m.G0=b+16
if E!=0{g=o
goto b
}
n: *_i32(a,uint32(l0)+776)=3
g=1
b:i=g
c:am=m.G0
m.G0=am+32
return i
d:base.Wasm_trap_unreachable()
for{}
e:K= *_i32(a,uint32(l0)+64)
L= *_i32(a,uint32(l0)+784)
N=Fn20211(m,l0+624,l0+32,K,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=1{g=j
goto b
}
*_i32(a,uint32(l0)+776)=2
goto f
a:return 0
g:s=l0+624
t=l0+812
P=int32(*_u8(a,uint32(l0)+80))
if P&2!=0{goto o
}
S=Fn20214(m,s,t,l1,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{i=0
goto c
}
p:U= *_i32(a,uint32(l0)+788)
*_i32(a,uint32(l2))=U
*_i32(a,uint32(l0)+788)=0
goto h
o:Q=Fn20213(m,s,t,l1,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto p
}
i=0
goto c
i:V=Fn20212(m,l0+624,l0+828,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==1{*_i32(a,uint32(l0)+792)=0
goto j
}
i=0
goto c
k:d=l0+624
n= *_i32(a,uint32(l0)+784)
Y=m.G0
c=Y-16
m.G0=c
if 4294967280<=uint32(n-17){goto q
}
v= -1
r:m.G0=c+16
if 0<v{goto n
}
i=0
goto c
q:an= *_i64(a,uint32(d)+48)
ao= *_i64(a,uint32(d)+120)
ap= *_i64(a,uint32(d)+136)
*_i64(a,uint32(c))=an^(ao^ap)
aq= *_i64(a,uint32(d)+56)
ar= *_i64(a,uint32(d)+128)
as= *_i64(a,uint32(d)+144)
*_i64(a,uint32(c)+8)=aq^(ar^as)
Z= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(d))
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,c,c,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
at= *_i64(a,uint32(d)+104)
au= *_i64(a,uint32(c))
*_i64(a,uint32(c))=at^au
av= *_i64(a,uint32(d)+112)
aw= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=av^aw
if n!=0{goto s
}
t:v=1
goto r
s:base.MemoryCopy(m,l0+796,c,n)
goto t
l:ax= *_i64(a,uint32(e)+48)
ay= *_i64(a,uint32(e)+120)
az= *_i64(a,uint32(e)+136)
*_i64(a,uint32(b))=ax^(ay^az)
aA= *_i64(a,uint32(e)+56)
aB= *_i64(a,uint32(e)+128)
aC= *_i64(a,uint32(e)+144)
*_i64(a,uint32(b)+8)=aA^(aB^aC)
ad= *_i32(a,uint32(e)+8)
ae= *_i32(a,uint32(e))
m.T0[ae].(func(*base.Module,int32,int32,int32))(m,b,b,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
aD= *_i64(a,uint32(e)+104)
aE= *_i64(a,uint32(b))
*_i64(a,uint32(b))=aD^aE
aF= *_i64(a,uint32(e)+112)
aG= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=aF^aG
h=0
if f==h{goto u
}
if f!=1{goto v
}
r=h
B=h
w:ak=int32(*_u8(a,uint32(b+r)))
al=int32(*_u8(a,uint32(w+r)))
C=B|(ak^al)
x:D=C
y:E=D
goto m
u:D=0
goto y
v:k=h
x=h
z:y=b+k
ag=int32(*_u8(a,uint32(y)))
z=w+k
ah=int32(*_u8(a,uint32(z)))
A=1
ai=int32(*_u8(a,uint32(y+A)))
aj=int32(*_u8(a,uint32(z+A)))
p=x|(ag^ah)|(ai^aj)
q=k+2
if f&-2!=q{k=q
x=p
goto z
}
if f&1==0{C=p
goto x
}
r=q
B=p
goto w
}
func Fn20241(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,F,G,H,b,y,z,d,e,j,n,k,l,o,p,I int32
var J,K,A,B,L,t,u,N,O,P,q,c,r,s,h,i int32
var C,D,E,Q,R,S,T,U,V,W,X,Y,Z,v,aa,ab int32
var ac,ad,ae,w,af,ag,ah,ai,aj,ak,al,am,an,x,ao,ap int32
var aq,f int32
g=0
F=m.G0
G=m.G4
if F-G<65536{goto i
}
H=m.G0
b=H-16
m.G0=b
y=0
*_i32(a,uint32(b)+12)=y
if l0==y{f=g
goto b
}
if l1==0{goto c
}
z= *_i32(a,uint32(l1))
if z==0{goto c
}
d=l1
e=z
j=g
n=g
k=g
l=g
o=g
p=g
j:I=int32(*_u8(a,uint32(e)))
switch I-107{case 0:goto k
default:q=j
c=n
r=k
s=l
h=o
i=p
case 8:goto l
case 9:goto m
}
d:C=d+20
D= *_i32(a,uint32(C))
if D!=0{d=C
e=D
j=q
n=c
k=r
l=s
o=h
p=i
goto j
}
if c==0{goto g
}
E=1
Q=int32(*_u8(a,uint32(l0)+4))
if Q&E!=0{f=E
goto b
}
R= *_i32(a,uint32(c)+4)
if R==5{goto n
}
o:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9120612,206,8567591)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=0
Fn17930(m,57,103,v,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=v
b:m.G0=b+16
return f
i:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+60)= -1
f=1
goto b
e:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9109476,u,8672323)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,252,9040380,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
goto b
p:if l==0{q=j
c=d
r=k
s=d
h=o
i=p
goto d
}
u=148
goto e
f:q=j
c=n
r=k
s=l
h=o
i=p
goto d
m:A=int32(*_u8(a,uint32(e)+1))
if A!=97{goto q
}
B=int32(*_u8(a,uint32(e)+2))
if B!=103{goto r
}
L=int32(*_u8(a,uint32(e)+3))
t=0-L
h:if t==0{goto p
}
goto f
l:K=Fn37990(m,9072660,e+1)
a=m.M
if K!=0{goto f
}
if k==0{q=j
c=n
r=d
s=l
h=o
i=d
goto d
}
u=137
goto e
k:J=Fn37990(m,8762351,e+1)
a=m.M
if J!=0{goto f
}
if j==0{q=d
c=n
r=k
s=l
h=d
i=p
goto d
}
u=126
goto e
q:t=97-A
goto h
r:t=103-B
goto h
a:return 0
g:if i!=0{goto s
}
t:if h==0{goto c
}
ak=Fn18900(m,h,b+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto u
}
ap= *_i32(a,uint32(b)+8)
aq= *_i32(a,uint32(l0)+8)
if ap!=aq{f=0
goto b
}
goto c
n:S= *_i32(a,uint32(c)+8)
T= *_i32(a,uint32(c)+12)
U= *_i32(a,uint32(l0)+80)
V= *_i32(a,uint32(U)+12)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,l0,S,T)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto g
}
goto o
s:ab=Fn18900(m,i,b+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto v
}
ag= *_i32(a,uint32(b)+12)
ah= *_i32(a,uint32(l0)+80)
ai= *_i32(a,uint32(ah)+8)
m.T0[ai].(func(*base.Module,int32,int32))(m,l0,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto t
v:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9120612,213,8567591)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
w=0
Fn17930(m,57,103,w,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=w
goto b
u:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9120612,223,8567591)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
x=0
Fn17930(m,57,103,x,x)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=x
goto b
}
func Fn20444(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,j,k,e,w,x,y,g,h,l,z,F,G,n,K,o int32
var c,b,L,f,N,d,O,P,A,p,q,i,H,Q,r,R int32
var S,T,U,B,s,V,t,W,X,Y,Z,C,D,aa,u,ab int32
var ac,ad,ae,E,I,J int32
v= *_i32(a,uint32(l0)+12)
j=16
k= -16711936
e=8
w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(l0))
g=0
h=int32(uint32((v^base.I32_rotr(v,j))&k)>>(uint(e)%32))^base.I32_rotr(v,e)^ -1301273892
l=int32(uint32((w^base.I32_rotr(w,j))&k)>>(uint(e)%32))^base.I32_rotr(w,e)^1736282519
z=int32(uint32((x^base.I32_rotr(x,j))&k)>>(uint(e)%32))^base.I32_rotr(x,e)^1453994832
F=int32(uint32((y^base.I32_rotr(y,j))&k)>>(uint(e)%32))^base.I32_rotr(y,e)^ -1548633402
G= -4
for{n=g+l1
K= *_i32(a,uint32(g)+uint32(_consts[343]))
o=h^K^l^z
c=16
b=255
L=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[344])))
f=24
N=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[344])))
d=8
O=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[344])))
P=int32(*_u8(a,uint32(o&b)+uint32(_consts[344])))
A=L<<(uint(c)%32)|N<<(uint(f)%32)|O<<(uint(d)%32)|P
p=13
q=23
i=F^base.I32_rotl(A,p)^base.I32_rotl(A,q)^A
*_i32(a,uint32(n))=i
H=4
Q= *_i32(a,uint32(g)+uint32(_consts[345]))
r=h^Q^l^i
R=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[344])))
S=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[344])))
T=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[344])))
U=int32(*_u8(a,uint32(r&b)+uint32(_consts[344])))
B=R<<(uint(c)%32)|S<<(uint(f)%32)|T<<(uint(d)%32)|U
s=base.I32_rotl(B,p)^base.I32_rotl(B,q)^z^B
*_i32(a,uint32(n+H))=s
V= *_i32(a,uint32(g)+uint32(_consts[346]))
t=h^V^i^s
W=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[344])))
X=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[344])))
Y=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[344])))
Z=int32(*_u8(a,uint32(t&b)+uint32(_consts[344])))
C=W<<(uint(c)%32)|X<<(uint(f)%32)|Y<<(uint(d)%32)|Z
D=base.I32_rotl(C,p)^base.I32_rotl(C,q)^l^C
*_i32(a,uint32(n+d))=D
aa= *_i32(a,uint32(g)+uint32(_consts[347]))
u=i^aa^s^D
ab=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[344])))
ac=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[344])))
ad=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[344])))
ae=int32(*_u8(a,uint32(u&b)+uint32(_consts[344])))
E=ab<<(uint(c)%32)|ac<<(uint(f)%32)|ad<<(uint(d)%32)|ae
I=base.I32_rotl(E,p)^base.I32_rotl(E,q)^h^E
*_i32(a,uint32(n+12))=I
J=G+H
if uint32(J)<28{g=g+c
h=I
l=D
z=s
F=i
G=J
continue
}
break
break
}
return
}
func Fn20909(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,K,e,X,L,q,r,s,N,c,g,h,O,P,t,u int32
var Q,Y,v,R,w,S,Z,x,y,z,T,d,i,j,U,V int32
var A,B,W,aa,ab,f,k,C,ac,l,ad,b,n,o,D int32
var E,F,G,H,I,J,ae,af,ag,ah,ai,aj,ak,al,am,an int64
var ao,ap int64
p=0
K= *_i32(a,uint32(l2)+40)
if K==p{D=p
}else{e= *_i32(a,uint32(l2))
X= *_i32(a,uint32(e)+4)
if l1!=X{D=p
}else{L= *_i32(a,uint32(e)+40)
if 0<L{q=K
r=L
s=l0
for{N=0
c=N
E=0
g=s
h=N
for{O=c+12
F=int64(*_u16(a,uint32(q+h)))
if c<=51{G=F<<(uint(base.I64_extend_i32_u(c))%64)|E
t=g
u=O
}else{*_i64(a,uint32(g))=F<<(uint(base.I64_extend_i32_u(c))%64)|E
P=g+8
if O==64{G=0
t=P
u=0
}else{G=int64(uint64(F)>>(uint(base.I64_extend_i32_u(64-c))%64))
t=P
u=c-52
}
}
if uint32(h)<510{c=u
E=G
g=t
h=h+2
continue
}
break
break
}
Q=1
if Q<r{q=q+512
r=r-Q
s=s+384
continue
}
break
break
}
Y= *_i32(a,uint32(e)+24)
v=l0+Y
R= *_i32(a,uint32(l2)+24)
w= *_i32(a,uint32(l2))
S= *_i32(a,uint32(w)+40)
if S<=0{f=R
k=v
C=w
}else{Z= *_i32(a,uint32(l2)+32)
x=Z
y=S
z=v
for{T=0
d=T
H=0
i=z
j=T
for{U=d+12
I=int64(*_u16(a,uint32(x+j)))
if d<=51{J=I<<(uint(base.I64_extend_i32_u(d))%64)|H
A=i
B=U
}else{*_i64(a,uint32(i))=I<<(uint(base.I64_extend_i32_u(d))%64)|H
V=i+8
if U==64{J=0
A=V
B=0
}else{J=int64(uint64(I)>>(uint(base.I64_extend_i32_u(64-d))%64))
A=V
B=d-52
}
}
if uint32(j)<510{d=B
H=J
i=A
j=j+2
continue
}
break
break
}
W=1
if W<y{x=x+512
y=y-W
z=z+384
continue
}
break
break
}
f=R
k=v
C=w
}
}else{aa= *_i32(a,uint32(e)+24)
ab= *_i32(a,uint32(l2)+24)
f=ab
k=l0+aa
C=e
}
ac= *_i32(a,uint32(C)+24)
l=k+ac
ae= *_i64(a,uint32(f)+24)
*_i64(a,uint32(l)+24)=ae
af= *_i64(a,uint32(f)+16)
*_i64(a,uint32(l)+16)=af
ag= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l)+8)=ag
ah= *_i64(a,uint32(f))
*_i64(a,uint32(l))=ah
ad= *_i32(a,uint32(e)+12)
b=k+ad
n= *_i32(a,uint32(l2)+28)
ai= *_i64(a,uint32(n)+24)
*_i64(a,uint32(b)+24)=ai
aj= *_i64(a,uint32(n)+16)
*_i64(a,uint32(b)+16)=aj
ak= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+8)=ak
al= *_i64(a,uint32(n))
*_i64(a,uint32(b))=al
o= *_i32(a,uint32(l2)+44)
am= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+40)=am
an= *_i64(a,uint32(o)+16)
*_i64(a,uint32(b)+48)=an
ao= *_i64(a,uint32(o)+24)
*_i64(a,uint32(b)+56)=ao
ap= *_i64(a,uint32(o))
*_i64(a,uint32(b)+32)=ap
D=1
}
}
return D
}
func Fn23376(m*base.Module,l0 int32)int32{b:=m.M
var a,c,h,r,s,e,i,j,t,u,v,w,x,y,k,l int32
var n,z,A,B,C,d,g,f,D,o,p,q int32
a=0
b:c=l0+a
h=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
switch h-9{case 0,1,2,3,4,23:goto e
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto a
case 38:goto f
default:}
switch h-194{case 0:goto g
default:case 31:goto h
case 32:goto i
case 33:goto j
case 45:goto k
}
a:return a
l:d=a+2
m:g=l0+d
f=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if f!=226{goto n
}
D=int32(*(*uint8)(unsafe.Add(b,uint32(g+1))))
if D!=128{goto c
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(g+2))))
if o&254==168{goto o
}
c:d=d+1
goto m
g:C=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
if C!=160{goto a
}
a=a+2
goto b
h:A=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
if A!=154{goto a
}
B=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if B!=128{goto a
}
a=a+3
goto b
i:y=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
switch y-128{case 0:goto p
case 1:goto q
default:goto a
}
j:w=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
if w!=128{goto a
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if x!=128{goto a
}
a=a+3
goto b
k:u=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
if u!=187{goto a
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if v!=191{goto a
}
a=a+3
goto b
f:r=int32(*(*uint8)(unsafe.Add(b,uint32(c+1))))
switch r-42{case 0:goto r
default:goto a
case 5:goto l
}
e:a=a+1
goto b
r:s=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if s==0{goto a
}
e=a+4
s:i=l0+e
j=int32(*(*uint8)(unsafe.Add(b,uint32(i-1))))
if j!=47{goto t
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(i-2))))
if t==42{a=e
goto b
}
u:e=e+1
goto s
t:if j==0{goto a
}
goto u
q:z=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if z!=159{goto a
}
a=a+3
goto b
p:k=int32(*(*uint8)(unsafe.Add(b,uint32(c+2))))
if 0<=base.I32_extend8_s(k){goto a
}
l=k&255
if 139<=uint32(l){goto v
}
w:a=a+3
goto b
v:n=l-168
if 7<uint32(n){goto a
}
if int32(1)<<(uint(n)%32)&131==0{goto a
}
goto w
d:a=p+base.B2i32(q!=0)
goto b
o:p=d+2
q=o
goto d
n:if 13<uint32(f){goto c
}
if int32(1)<<(uint(f)%32)&9217==0{goto c
}
p=d
q=f
goto d
}
func Fn23390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var V,b,c,d,f,e,F,G,r,s,t,u,H,I,k,v int32
var J,w,K,j,g,L,N,l,n,O,o,x,y,z,P,Q int32
var p,A,R,B,S,h,i,T,U,W,C,D,q,X,Y,E int32
V=m.G0
b=V-16
m.G0=b
c=l0
d=l1
f=l3
e=l4
f:if d==0{goto g
}
G=0
r=int32(*_u8(a,uint32(c)))
if base.B2i32(l2==G)&base.B2i32(r==92)==G{goto h
}
N=Fn23395(m,c,d,b+12)
a=m.M
l=c+N
n=d-N
c:if e!=0{goto i
}
Y= *_i32(a,uint32(b)+12)
E=base.B2i32(Y==0)
d:m.G0=b+16
return E
j:E=1
goto d
g:F=0
*_i32(a,uint32(b)+12)=F
l=c
n=F
goto c
h: *_i32(a,uint32(b)+12)=r
if!(192<=uint32(r)){L=1
l=c+L
n=d-L
goto c
}
s=1
t=int32(*_u8(a,uint32(c)))
if uint32(t)<192{j=t
g=s
goto a
}
u=int32(*_u8(a,uint32(t)+uint32(_consts[348])))
if d<2{j=u
g=s
goto a
}
H=int32(*_u8(a,uint32(c)+1))
if H&192!=128{j=u
g=s
goto a
}
I=4
if I<=d{goto k
}
k=d
l:v=H&63|u<<6
if d==2{j=v
g=k
goto a
}
J=int32(*_u8(a,uint32(c)+2))
if J&192!=128{goto m
}
w=J&63|v<<6
if d==3{j=w
g=k
goto a
}
K=int32(*_u8(a,uint32(c)+3))
if K&192!=128{goto n
}
j=K&63|w<<6
g=k
a: *_i32(a,uint32(b)+12)=j
l=c+g
n=d-g
goto c
k:k=I
goto l
m:j=v
g=2
goto a
n:j=w
g=3
goto a
o:if q!=0{c=l
d=n
f=C
e=D
goto f
}
goto j
i:O=0
o=int32(*_u8(a,uint32(f)))
if base.B2i32(l5==O)&base.B2i32(o==92)==O{goto p
}
U=Fn23395(m,f,e,b+8)
a=m.M
W= *_i32(a,uint32(b)+8)
C=f+U
D=e-U
q=W
e:X= *_i32(a,uint32(b)+12)
if X==q{goto o
}
E=0
goto d
p: *_i32(a,uint32(b)+8)=o
if!(192<=uint32(o)){T=1
C=f+T
D=e-T
q=o
goto e
}
x=1
y=int32(*_u8(a,uint32(f)))
if uint32(y)<192{h=y
i=x
goto b
}
z=int32(*_u8(a,uint32(y)+uint32(_consts[348])))
if e<2{h=z
i=x
goto b
}
P=int32(*_u8(a,uint32(f)+1))
if P&192!=128{h=z
i=x
goto b
}
Q=4
if Q<=e{goto q
}
p=e
r:A=P&63|z<<6
if e==2{h=A
i=p
goto b
}
R=int32(*_u8(a,uint32(f)+2))
if R&192!=128{goto s
}
B=R&63|A<<6
if e==3{h=B
i=p
goto b
}
S=int32(*_u8(a,uint32(f)+3))
if S&192!=128{goto t
}
h=S&63|B<<6
i=p
b: *_i32(a,uint32(b)+8)=h
C=f+i
D=e-i
q=h
goto e
q:p=Q
goto r
s:h=A
i=2
goto b
t:h=B
i=3
goto b
}
func Fn23550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var E,f,w,x,l,b,F,n,c,o,d,p,y,z,A,B int32
var t,G,H,I,J,h,q,K,L,N,O,P,Q,k,r,R int32
var S,T,U,V,C,i,W,X,u,Y,Z,aa,v,ab,ac,ad int32
var ae,j,s,g,e,D int32
_,_,_,_=H,L,P,ac
E=m.G0
f=E-32
m.G0=f
w= *_i32(a,uint32(l1))
if 0<w{goto f
}
g:m.G0=f+32
return
f:x=l4&1
l=x^83
b= *_i32(a,uint32(l0)+8)
F=int32(*_u8(a,uint32(l0)+27))
if F&128!=0{goto h
}
n=l4&253
i:c=0
o=l1+20
d=w
j:p= *_i32(a,uint32(o-12))
if n&4==0{goto d
}
y=int32(*_u16(a,uint32(o)))
if y==0{goto d
}
if n&8!=0{goto k
}
A=c+l2
B=y+(l3-1)
t= *_i32(a,uint32(b)+108)
G= *_i32(a,uint32(b)+112)
if G<=t{goto l
}
*_i32(a,uint32(b)+108)=t+1
J= *_i32(a,uint32(b)+104)
h=J+t*20
q=0
*_i32(a,uint32(h)+16)=q
*_i32(a,uint32(h)+12)=q
*_i32(a,uint32(h)+8)=A
*_i32(a,uint32(h)+4)=B
*_u16(a,uint32(h)+2)=uint16(q)
*_u8(a,uint32(h))=uint8(l)
*_u8(a,uint32(h)+1)=uint8(q)
g=c
e=d
a:D=g+1
if D<e{c=D
o=o+16
d=e
goto j
}
goto g
h:n=l4
goto i
d:if n&2==0{goto e
}
*_i32(a,uint32(f)+12)=15580
*_i32(a,uint32(f)+8)=15581
*_i32(a,uint32(f)+4)=l0
K=2
*_u16(a,uint32(f)+24)=uint16(K)
if p!=0{goto m
}
n:P=Fn23647(m,l0,p,c+l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
g=c
e=d
goto a
k:z=1
g=c-z
e=d-z
goto a
l:H=Fn23055(m,b,l,B,A,0)
a=m.M
I=m.ExcPending
if I==0{g=c
e=d
goto a
}
c:return
e:k=c+l2
r=Fn23601(m,l0,p,k)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
if r==k{g=c
e=d
goto a
}
if x==0{goto b
}
S= *_i32(a,uint32(b))
T=int32(*_u8(a,uint32(S)+87))
if T==0{goto o
}
i=28167352
p:W=int32(*_u8(a,uint32(i)))
if W!=82{goto b
}
X= *_i32(a,uint32(i)+12)
u=X+1
Y= *_i32(a,uint32(i)+4)
if u+Y!=r{goto b
}
Z= *_i32(a,uint32(i)+8)
if u+Z!=k{goto b
}
aa=int32(*_u16(a,uint32(i)+2))
if aa!=0{goto b
}
*_i32(a,uint32(i)+12)=u
g=c
e=d
goto a
m:L=Fn23462(m,f+4,p)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O=int32(*_u16(a,uint32(f)+24))
if O==0{goto e
}
goto n
b:v= *_i32(a,uint32(b)+108)
ab= *_i32(a,uint32(b)+112)
if ab<=v{goto q
}
*_i32(a,uint32(b)+108)=v+1
ae= *_i32(a,uint32(b)+104)
j=ae+v*20
s=0
*_i32(a,uint32(j)+16)=s
*_i32(a,uint32(j)+12)=s
*_i32(a,uint32(j)+8)=k
*_i32(a,uint32(j)+4)=r
*_u16(a,uint32(j)+2)=uint16(s)
*_u8(a,uint32(j))=uint8(l)
*_u8(a,uint32(j)+1)=uint8(s)
g=c
e=d
goto a
o:U= *_i32(a,uint32(b)+104)
V= *_i32(a,uint32(b)+108)
C=20
i=U+V*C-C
goto p
q:ac=Fn23055(m,b,l,r,k,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
g=c
e=d
goto a
}
func Fn23769(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,I,h,b,d,j,c,f,k,J,K,L,N,O,v,w int32
var P,Q,R,S,T,U,V,l,i,n,x,W,X,Y,y,o int32
var e,Z,z,A,p,aa,B,q,r,s,ab,ac,ad,C,D,E int32
var ae,F,G,af int32
var t,g,ag,H int64
u=0
I=m.G0
h=I-16
m.G0=h
b= *_i32(a,uint32(l1)+24)
d= *_i32(a,uint32(l0))
j= *_i32(a,uint32(d)+128)
c= *_i32(a,uint32(l1)+28)
if u<c{goto j
}
k:t=base.I64_extend_i32_s(c)
if t&(t-1)!=0{goto a
}
if c!=0{goto l
}
g=20
m:if b==0{goto n
}
R= *_i32(a,uint32(d)+356)
if uint32(R)<=uint32(b){goto b
}
S= *_i32(a,uint32(d)+348)
if uint32(S)<=uint32(b){goto o
}
T= *_i32(a,uint32(d)+352)
if uint32(b)<uint32(T){goto b
}
ag=int64(*_u16(a,uint32(d)+310))
if uint64(g)<=uint64(ag){goto a
}
b:U=Fn22873(m,d,b,g)
a=m.M
V=m.ExcPending
if V!=0{goto e
}
l=U
p:if l!=0{i=l
goto f
}
*_i32(a,uint32(l1)+24)=b
c:m.G0=h+16
return
g: *_i32(a,uint32(l2)+40)=l1
if G&255==168{goto q
}
r: *_u16(a,uint32(l2)+34)=uint16(F)
goto c
j:f=b+12
k=u
s:J= *_i32(a,uint32(f-8))
if J==l2{goto c
}
K= *_i32(a,uint32(f-4))
L= *_i32(a,uint32(l2)+28)
if K!=L{goto h
}
N= *_i32(a,uint32(f))
O=int32(*_i16(a,uint32(l2)+32))
if N!=O{goto h
}
v=int32(*_u8(a,uint32(l2)))
if v!=179{F=k
G=v
goto g
}
h:w=k+1
if c!=w{f=f+20
k=w
goto s
}
goto k
f:n=i+c*20
x=0
*_i32(a,uint32(n)+16)=x
H=0
*_i64(a,uint32(n)+8)=H
*_i64(a,uint32(n))=H
*_i32(a,uint32(l1)+24)=i
W= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=W+1
if c<x{goto c
}
if j<c{goto t
}
y=i
o=c
u:e=y+o*20
Z= *_i32(a,uint32(l2)+44)
*_i32(a,uint32(e))=Z
z= *_i32(a,uint32(l2)+28)
*_i32(a,uint32(e)+8)=z
*_i32(a,uint32(e)+16)= -1
A=int32(*_i16(a,uint32(l2)+32))
*_i32(a,uint32(e)+12)=A
*_i32(a,uint32(e)+4)=l2
p= *_i32(a,uint32(l1)+20)
if p==0{goto d
}
aa=int32(*_u8(a,uint32(l2)))
if aa==179{goto d
}
B= *_i32(a,uint32(p))
if B<=0{goto d
}
q=p+8
r=0
v:s= *_i32(a,uint32(q))
ab=int32(*_u8(a,uint32(s)))
if ab!=168{goto i
}
ac= *_i32(a,uint32(s)+28)
if ac!=z{goto i
}
ad=int32(*_u16(a,uint32(s)+32))
if ad==A&65535{E=r
goto w
}
i:C=r+1
if B!=C{q=q+16
r=C
goto v
}
d:D= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=D+1
E=D
w: *_i32(a,uint32(e)+16)=E
ae=int32(*_u8(a,uint32(l2)))
F=o
G=ae
goto g
a:i=b
goto f
l:g=t*40
goto m
n:P=Fn22872(m,d,g)
a=m.M
Q=m.ExcPending
if Q==0{l=P
goto p
}
e:return
o:if uint64(g)<129{goto a
}
goto b
t: *_i32(a,uint32(h))=j
Fn22913(m,l0,8566598,h)
a=m.M
X=m.ExcPending
if X!=0{goto e
}
Y= *_i32(a,uint32(l1)+24)
y=Y
o=j
goto u
q:af=170
*_u8(a,uint32(l2))=uint8(af)
goto r
}
func Fn24202(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,E,F,G,b,H,I,J,K,p,n,L,r,s,N,t int32
var u,O,P,Q,R,S,T,U,V,W,X,Y,v,i,f,Z int32
var aa,ab,ac,w,o,x,ad,g,c,d,j,ae,af,y,ag,ah int32
var ai,z,aj,ak,A,al,am,an,ao,ap,B,aq,ar,as,at,q int32
var e,au,av,aw,C,ax,ay,k,l,D int32
var az,aA,aB,aC int64
_,_,_,_,_,_,_=T,V,ae,aj,am,as,av
h=0
E=m.G0
F=m.G4
if E-F<65536{goto d
}
G=m.G0
b=G-48
m.G0=b
*_i32(a,uint32(b)+44)=0
H= *_i32(a,uint32(l0)+32)
if H!=0{goto e
}
K= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+28)=p
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+20)=K
*_i32(a,uint32(b)+16)=p
n=Fn23994(m,b+44,9574698,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if n==0{goto f
}
N= *_i32(a,uint32(l0)+20)
t=0
u=Fn22900(m,N,n,-1,128,t,b+40,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[349]))
if P!=0{goto g
}
h:X= *(*int32)(unsafe.Add(a,_consts[350]))
m.T0[X].(func(*base.Module,int32))(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=1
*_i32(a,uint32(l0)+32)=v
if u!=v{goto i
}
i=0
j:f= *_i32(a,uint32(b)+40)
if f==0{goto k
}
Z=Fn22901(m,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=100{g=i
c=f
d=h
goto b
}
aA=Fn22902(m,f,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(ac)+52)
if w==0{g=i
c=f
d=h
goto b
}
o=w
l:aB= *_i64(a,uint32(o)+16)
if aA!=aB{goto m
}
ad= *_i32(a,uint32(o))
g=i
c=f
d=ad
b:j=0
*_i32(a,uint32(l0)+32)=j
if g!=0{goto n
}
if d==0{goto o
}
A=Fn24012(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if A!=0{goto p
}
ao= *_i32(a,uint32(d)+12)
ap= *_i32(a,uint32(ao)+16)
B=7
aq=Fn22857(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto q
}
q=ap<<4+88
e=Fn22859(m,base.I64_extend_i32_u(q))
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if e==0{goto r
}
if q!=0{goto s
}
t:C=e+88
*_i32(a,uint32(e)+40)=C
*_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e)+8)=d
ax= *_i32(a,uint32(d)+12)
ay= *_i32(a,uint32(ax)+16)
*_i32(a,uint32(e)+44)=C+ay<<3
k=0
l=e
c: *_i32(a,uint32(l1))=l
D=k
u:m.G0=b+48
return D
d:base.Wasm_trap_unreachable()
for{}
e:az= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+32)=base.I64_rotl(az,int64(32))
I=Fn22877(m,8609802,b+32)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(l0)+8)=I
D=1
goto u
}
a:return 0
f:r= *_i32(a,uint32(b)+44)
if r!=1{goto v
}
s=0
w:g=s
c=h
d=h
goto b
v:s=r
goto w
g:Q= *(*int32)(unsafe.Add(a,_consts[351]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[352]))
*(*int32)(unsafe.Add(a,_consts[352]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[353]))
*(*int32)(unsafe.Add(a,_consts[353]))=W-1
goto h
i:i=u
goto j
k:g=i
c=0
d=h
goto b
m:x= *_i32(a,uint32(o)+4)
if x!=0{o=x
goto l
}
g=i
c=f
d=h
goto b
n:ae=Fn22907(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=g
l=j
goto c
o:y=Fn22907(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if y==0{goto x
}
z=y
y:aj=Fn22907(m,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k=z
l=j
goto c
x:aC= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b))=base.I64_rotl(aC,int64(32))
ah=Fn22877(m,8610070,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+8)=ah
z=1
goto y
p:am=Fn22907(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
k=A
l=j
goto c
q:as=Fn22907(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=B
l=j
goto c
r:av=Fn22907(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=B
l=j
goto c
s:base.MemoryFill(m,e,int32(0),q)
goto t
}
func Fn25047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,O,P,Q,b,g,R,S,l,u,v,d,h,n,T,w int32
var x,y,z,U,V,o,W,A,p,j,X,Y,Z,aa,B,ab int32
var ac,ad,ae,af,ag,q,C,D,e,i,r,ah,E,F,G,H int32
var ai,aj,s,ak,I,t,k,al,am,an,ao,J,ap,aq,ar,as int32
var at,au,av,K,L,aw,ax,N,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,c int32
f=0
O=m.G0
P=m.G4
if O-P<65536{goto k
}
Q=m.G0
b=Q-80
m.G0=b
g= *_i32(a,uint32(l1)+8)
switch l2{case 0:goto l
case 1:goto m
case 2:goto n
default:c=f
}
b:m.G0=b+80
return c
k:base.Wasm_trap_unreachable()
for{}
n:aG=int32(*_u8(a,uint32(g)+44))
aH=aG&254
*_u8(a,uint32(g)+44)=uint8(aH)
c=f
goto b
m:aE=int32(*_u8(a,uint32(g)+44))
aF=aE&247
*_u8(a,uint32(g)+44)=uint8(aF)
c=f
goto b
l:R=int32(*_u8(a,uint32(g)+44))
if R&4==0{c=f
goto b
}
S= *_i32(a,uint32(l0)+320)
if S!=0{goto o
}
ag= *_i32(a,uint32(l0)+364)
if ag!=0{goto p
}
au= *_i32(a,uint32(l0)+1936)
if au==16193{goto q
}
r:Fn24486(m,l0,8950151,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=65
goto b
j:c=0
goto b
o:l=b+72
u=0
v=16402
*_u16(a,uint32(l)+4)=uint16(u)
if l0==0{goto d
}
d= *_i32(a,uint32(l0)+20)
if d==0{goto d
}
h=int32(*_u16(a,uint32(d)+84))
if h==0{goto s
}
n=h<<1
t:T=int32(*_u16(a,uint32(n+(d+84))))
if v==T{goto d
}
w=n-2
if w!=0{n=w
goto t
}
if 14<uint32(h){goto d
}
x=h
u:y=1
*_u16(a,uint32(d+x<<(uint(y)%32))+86)=uint16(v)
*_i32(a,uint32(l))=d
z=h+y
*_u16(a,uint32(d)+84)=uint16(z)
*_u16(a,uint32(l)+4)=uint16(z)
d:U= *_i32(a,uint32(l0)+400)
V= *_i32(a,uint32(l0)+320)
o=m.T0[V].(func(*base.Module,int32,int64,int32)int32)(m,U,0,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
A=b+72
p=int32(*_u16(a,uint32(A)+4))
if p==0{goto e
}
j= *_i32(a,uint32(A))
if j==0{goto e
}
X= *_i32(a,uint32(j))
if X!=764702{goto e
}
Y=int32(*_u16(a,uint32(j)+84))
if uint32(Y)<uint32(p){goto e
}
Z=p-1
*_u16(a,uint32(j)+84)=uint16(Z)
e:aa=int32(*_u8(a,uint32(l0)+1075))
if aa&64==0{goto f
}
B= *_i32(a,uint32(l0)+2064)
if B!=0{goto v
}
ad= *(*int32)(unsafe.Add(a,_consts[354]))
if ad<=0{goto f
}
w: *_i32(a,uint32(b)+64)=o
Fn24495(m,l0,9103783,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:if o==0{goto j
}
*_i32(a,uint32(b)+48)=o
Fn24486(m,l0,9097622,b+48)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=65
goto b
s:x=u
goto u
a:return 0
v:ab= *_i32(a,uint32(B)+4)
if ab<=0{goto f
}
ac= *(*int32)(unsafe.Add(a,_consts[354]))
if 0<ac{goto w
}
goto f
p:q=b+72
C=0
D=16400
*_u16(a,uint32(q)+4)=uint16(C)
if l0==0{goto g
}
e= *_i32(a,uint32(l0)+20)
if e==0{goto g
}
i=int32(*_u16(a,uint32(e)+84))
if i==0{goto x
}
r=i<<1
y:ah=int32(*_u16(a,uint32(r+(e+84))))
if D==ah{goto g
}
E=r-2
if E!=0{r=E
goto y
}
if 14<uint32(i){goto g
}
F=i
z:G=1
*_u16(a,uint32(e+F<<(uint(G)%32))+86)=uint16(D)
*_i32(a,uint32(q))=e
H=i+G
*_u16(a,uint32(e)+84)=uint16(H)
*_u16(a,uint32(q)+4)=uint16(H)
g:ai= *_i32(a,uint32(l0)+424)
aj= *_i32(a,uint32(l0)+364)
s=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
I=b+72
t=int32(*_u16(a,uint32(I)+4))
if t==0{goto h
}
k= *_i32(a,uint32(I))
if k==0{goto h
}
al= *_i32(a,uint32(k))
if al!=764702{goto h
}
am=int32(*_u16(a,uint32(k)+84))
if uint32(am)<uint32(t){goto h
}
an=t-1
*_u16(a,uint32(k)+84)=uint16(an)
h:ao=int32(*_u8(a,uint32(l0)+1075))
if ao&64==0{goto i
}
J= *_i32(a,uint32(l0)+2064)
if J!=0{goto A
}
ar= *(*int32)(unsafe.Add(a,_consts[354]))
if ar<=0{goto i
}
B: *_i32(a,uint32(b)+32)=s
Fn24495(m,l0,9103744,b+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
i:if s==0{goto j
}
*_i32(a,uint32(b)+16)=s
Fn24486(m,l0,9097589,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=65
goto b
x:F=C
goto z
A:ap= *_i32(a,uint32(J)+4)
if ap<=0{goto i
}
aq= *(*int32)(unsafe.Add(a,_consts[354]))
if 0<aq{goto B
}
goto i
q:av= *_i32(a,uint32(l0)+1940)
K=0
L=Fn37948(m,av,K,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*_u8(a,uint32(l0)+1075))
if ax&64==0{goto c
}
N= *_i32(a,uint32(l0)+2064)
if N!=0{goto C
}
aA= *(*int32)(unsafe.Add(a,_consts[354]))
if aA<=0{goto c
}
D: *_i32(a,uint32(b))=L
aB= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=aB
Fn24495(m,l0,9535302,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c:if L!= -1{c=f
goto b
}
goto r
C:ay= *_i32(a,uint32(N)+4)
if ay<=0{goto c
}
az= *(*int32)(unsafe.Add(a,_consts[354]))
if 0<az{goto D
}
goto c
goto c
}
func Fn25896(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,g,p,d,q,aj,h,ak,r,al,am,s,an,ao,t,ap int32
var aq,u,v,w,x,y,i,ar,as,z,A,at,l,n,B,C int32
var e,D,au,j,av,E,aw,ax,F,G,ay,az,H,aA,aB,I int32
var J,K,L,k,aC,aD,N,o,O,P,Q,b,R,aE,c,aF int32
var S,aG,aH,T,U,aI,aJ,V,aK,aL,W,aM,aN,X,aO,aP int32
var Y,aQ,aR,Z,aS,aT,aa,ab,ac,ad,f,aU,ae,aV,af,ag int32
var aW,aX,ah int32
ai=int32(*_u8(a,uint32(l0)+8))
switch ai{case 0:goto b
default:case 4:goto c
}
a:return
c:at=int32(*_u8(a,uint32(l0)+9))
switch at-8{case 0:goto d
default:goto a
case 8:goto e
}
b:g= *_i32(a,uint32(l0)+4)
if g==0{goto a
}
p=g&3
if 4<=uint32(g){goto f
}
x=l1
g:y=p
i=x
h:ar=int32(*_u8(a,uint32(i)))
as=ar^ -1
*_u8(a,uint32(i))=uint8(as)
z=1
A=y-z
if A!=0{y=A
i=i+z
goto h
}
goto a
f:d=l1
q=g& -4
i:aj=int32(*_u8(a,uint32(d)))
h= -1
ak=aj^h
*_u8(a,uint32(d))=uint8(ak)
r=d+1
al=int32(*_u8(a,uint32(r)))
am=al^h
*_u8(a,uint32(r))=uint8(am)
s=d+2
an=int32(*_u8(a,uint32(s)))
ao=an^h
*_u8(a,uint32(s))=uint8(ao)
t=d+3
ap=int32(*_u8(a,uint32(t)))
aq=ap^h
*_u8(a,uint32(t))=uint8(aq)
u=4
v=d+u
w=q-u
if w!=0{d=v
q=w
goto i
}
if p==0{goto a
}
x=v
goto g
e:o= *_i32(a,uint32(l0)+4)
if o==0{goto a
}
O=1
P=int32(uint32(o-O)>>2)+O
Q=P&3
if 13<=uint32(o){goto j
}
ac=l1
k:ad=Q
f=ac
l:aU=int32(*_u8(a,uint32(f)))
ae= -1
aV=aU^ae
*_u8(a,uint32(f))=uint8(aV)
af=1
ag=f+af
aW=int32(*_u8(a,uint32(ag)))
aX=aW^ae
*_u8(a,uint32(ag))=uint8(aX)
ah=ad-af
if ah!=0{ad=ah
f=f+4
goto l
}
goto a
d:l= *_i32(a,uint32(l0)+4)
if l==0{goto a
}
n=1
B=int32(uint32(l-n)>>(uint(n)%32))+n
C=B&3
if 7<=uint32(l){goto m
}
K=l1
n:L=C
k=K
o:aC=int32(*_u8(a,uint32(k)))
aD=aC^ -1
*_u8(a,uint32(k))=uint8(aD)
N=L-1
if N!=0{L=N
k=k+2
goto o
}
goto a
m:e=l1
D=B& -4
p:au=int32(*_u8(a,uint32(e)))
j= -1
av=au^j
*_u8(a,uint32(e))=uint8(av)
E=e+2
aw=int32(*_u8(a,uint32(E)))
ax=aw^j
*_u8(a,uint32(E))=uint8(ax)
F=4
G=e+F
ay=int32(*_u8(a,uint32(G)))
az=ay^j
*_u8(a,uint32(G))=uint8(az)
H=e+6
aA=int32(*_u8(a,uint32(H)))
aB=aA^j
*_u8(a,uint32(H))=uint8(aB)
I=e+8
J=D-F
if J!=0{e=I
D=J
goto p
}
if C==0{goto a
}
K=I
goto n
j:b=l1
R=P&2147483644
q:aE=int32(*_u8(a,uint32(b)))
c= -1
aF=aE^c
*_u8(a,uint32(b))=uint8(aF)
S=b+1
aG=int32(*_u8(a,uint32(S)))
aH=aG^c
*_u8(a,uint32(S))=uint8(aH)
T=4
U=b+T
aI=int32(*_u8(a,uint32(U)))
aJ=aI^c
*_u8(a,uint32(U))=uint8(aJ)
V=b+5
aK=int32(*_u8(a,uint32(V)))
aL=aK^c
*_u8(a,uint32(V))=uint8(aL)
W=b+8
aM=int32(*_u8(a,uint32(W)))
aN=aM^c
*_u8(a,uint32(W))=uint8(aN)
X=b+9
aO=int32(*_u8(a,uint32(X)))
aP=aO^c
*_u8(a,uint32(X))=uint8(aP)
Y=b+12
aQ=int32(*_u8(a,uint32(Y)))
aR=aQ^c
*_u8(a,uint32(Y))=uint8(aR)
Z=b+13
aS=int32(*_u8(a,uint32(Z)))
aT=aS^c
*_u8(a,uint32(Z))=uint8(aT)
aa=b+16
ab=R-T
if ab!=0{b=aa
R=ab
goto q
}
if Q==0{goto a
}
ac=aa
goto k
}
func Fn27146(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,ag,ah,H,r,I,ai,s,d,t,J,aj,u,K,L,N int32
var v,O,i,j,P,b,e,c,w,Q,k,l,ak,R,al,S int32
var x,T,U,V,f,y,W,n,X,z,o,A,Y,Z,am,g int32
var aa,B,p,ab,q,C,D,ac,ad,an,E,F,G,ae,af int32
h=0
ag= *_i32(a,uint32(l0)+4088)
if(h-ag)&504==h{goto d
}
H= *_i32(a,uint32(l0)+4056)
r= *_i32(a,uint32(l0)+4060)
if r!=0{goto e
}
I=H
f:s=h
d=I
t=0
g:J=0
if d!=0{goto h
}
u=h
i:if t|u==0{af=J
goto a
}
K=82
L=l1<<3
N=J
v=L
O=t
i=u
j=L
j:P=1
b=N
e=v
c=O
w=s+K+v<<(uint(P)%32)
k:if i!=0{goto l
}
Q=0
m:if Q==0{goto n
}
k=int32(*_u16(a,uint32(d+K+j<<(uint(P)%32))))
l=int32(*_u16(a,uint32(w)))
if uint32(k)<uint32(l){goto o
}
if 0<b{goto p
}
q:S=1
*_u16(a,uint32(l2+b<<(uint(S)%32)))=uint16(l)
x=b+S
r:T=1
U=c-T
V=e+T
if l!=k{b=x
e=V
c=U
w=w+2
goto k
}
E=x
F=V
G=U
b:ae=1
N=E
v=F
O=G
i=i-ae
j=j+ae
goto j
e:ai=int32(*_u8(a,uint32(r+base.B2i32(l1!=0))+130))
s=r
d=H
t=ai
goto g
d:ah= *_i32(a,uint32(l0)+4056)
I=ah
goto f
h:aj=int32(*_u8(a,uint32(d+base.B2i32(l1!=0))+130))
u=aj
goto i
a:return af
n:f=b
y=e
W=c
s:n=1
X=l2+f<<(uint(n)%32)
z=s+82+y<<(uint(n)%32)
o=W-n
A=y+n
t:if o+1<=0{goto u
}
Y=int32(*_u16(a,uint32(z)))
if 0<f{goto v
}
w: *_u16(a,uint32(X))=uint16(Y)
f=f+1
y=A
W=o
goto s
l:Q=c
goto m
o:if 0<b{goto x
}
y:R=1
*_u16(a,uint32(l2+b<<(uint(R)%32)))=uint16(k)
E=b+R
F=e
G=c
goto b
x:ak=int32(*_u16(a,uint32(l2+b<<1-2)))
if k==ak{E=b
F=e
G=c
goto b
}
goto y
p:al=int32(*_u16(a,uint32(l2+b<<1-2)))
if l==al{x=b
goto r
}
goto q
u:g=f
aa=i
B=j
z:p=1
ab=l2+g<<(uint(p)%32)
q=aa-p
C=d+82+B<<(uint(p)%32)
D=B+p
A:if q+1<=0{af=g
goto a
}
ac=int32(*_u16(a,uint32(C)))
if 0<g{goto B
}
c: *_u16(a,uint32(ab))=uint16(ac)
g=g+1
aa=q
B=D
goto z
v:Z=1
am=int32(*_u16(a,uint32(X-2)))
if am==Y&65535{z=z+2
o=o-Z
A=A+Z
goto t
}
goto w
B:ad=1
an=int32(*_u16(a,uint32(ab-2)))
if an==ac&65535{q=q-ad
C=C+2
D=D+ad
goto A
}
goto c
goto c
}
func Fn27464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var h,s,b,e,k,Q,R,S,t,l,u,v,w,x,y,n int32
var z,T,A,B,o,C,c,d,p,f,q,i,D,U,V,r int32
var g,j,W,X,Y,Z,E,aa,ab,ac,ad,ae,af,ag,F int32
var G,H int64
var I,J,K,L,N,O,P float64
h=0
*_i32(a,uint32(l0)+540)=h
s= *_i32(a,uint32(l0)+uint32(_consts[355]))
if l3<s{goto g
}
b=l3
h: *_i32(a,uint32(l0)+532)=b
if l3==0{goto d
}
if l4==0{goto d
}
if l7&-2==10{goto i
}
G=8589934594
*_i64(a,uint32(l0)+544)=G
*_i64(a,uint32(l0)+552)=G
e:if l3==0{goto f
}
if l5==0{goto f
}
I=float64(0.5)
J=base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(b),I),float64(-0.46)),float64(9.26)),float64(1.04))
K=base.F64_add(J,J)
if base.F64_lt(K,float64(0))!=0{goto j
}
L=I
k:p=base.I32_trunc_sat_f64_s(base.F64_add(K,L))
if-24<=p{goto l
}
f= -24
m: *_i32(a,uint32(l0)+556)=f
*_i32(a,uint32(l0)+544)=f
*_i32(a,uint32(l0)+552)=f
*_i32(a,uint32(l0)+548)=f
f:if l7&-2==10{goto n
}
if l6!=0{goto o
}
r=17517
p:g=r
j=r
b:W=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,l1,l2)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[356]))=W
Y= *_i32(a,uint32(l0)+552)
Z= *_i32(a,uint32(l0)+532)
E=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,Y+Z,l1,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[357]))=E
ab= *_i32(a,uint32(l0)+uint32(_consts[358]))
ac=int32(*_u8(a,uint32(ab)+108))
if ac!=0{goto q
}
F=E
r: *_i32(a,uint32(l0)+uint32(_consts[359]))=F
return
g:b=s
goto h
d:H=0
*_i64(a,uint32(l0)+552)=H
*_i64(a,uint32(l0)+544)=H
goto e
i:e=0
k= *_i32(a,uint32(l0)+uint32(_consts[358]))
Q= *_i32(a,uint32(k)+96)
switch Q{case 0:goto s
case 1:goto t
default:c=e
d=h
}
a: *_i32(a,uint32(l0)+552)=d
*_i32(a,uint32(l0)+544)=c
*_i32(a,uint32(l0)+556)=d
*_i32(a,uint32(l0)+548)=c
goto e
s:T= *_i32(a,uint32(k)+100)
if T!=0{c=e
d=h
goto a
}
A=base.I32_div_s(b,int32(2))
B=0
if B<A{goto u
}
o=B
v:if 24<=o{goto w
}
C=o
x:c=e
d=C
goto a
t:R= *_i32(a,uint32(k)+100)
switch R{case 0:case 1:goto y
default:c=e
d=h
goto a
}
x=base.I32_div_s(b,int32(2))
y=0
if y<x{goto z
}
n=y
A:if 6<=n{goto B
}
z=n
C:c=e
d=z
goto a
y:S=base.I32_div_s(b,int32(2))
t=S-14
if l7==11{goto D
}
l=16
E:if t<l{goto F
}
u=l
G:if 28<=b{goto H
}
v=0
I:w=0-v
c=w
d=w
goto a
D:l=20
goto E
F:u=t
goto G
H:v=u
goto I
z:n=x
goto A
B:z=6
goto C
u:o=A
goto v
w:C=24
goto x
j:L=float64(-0.5)
goto k
l:N=float64(24)
O=base.F64_convert_i32_s(p&(p>>31))
if base.F64_gt(O,N)!=0{goto J
}
P=O
K:f=base.I32_trunc_sat_f64_s(P)
goto m
J:P=N
goto K
n:q=17514
if l7==11{goto L
}
i=q
M:D= *_i32(a,uint32(l0)+uint32(_consts[358]))
U= *_i32(a,uint32(D)+96)
if U!=0{g=q
j=i
goto b
}
V= *_i32(a,uint32(D)+100)
if V!=0{g=q
j=i
goto b
}
g=17516
j=i
goto b
L:i=17515
goto M
o:r=17514
goto p
c:return
q:ad= *_i32(a,uint32(l0)+556)
ae= *_i32(a,uint32(l0)+532)
af=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,ad+ae,l1,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
F=af
goto r
}
func Fn27569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var c,aG,aH,aI,aJ,aK,aL,aM,aN,b,aO,aP,aQ,aR,d,i int32
var G,H,I,J,aS,aT,K,aU,L,aV,j,N,O,P,k,Q int32
var aW,R,S,T,U,l,aX,n,aY,o,aZ,V,a0,W,a1,a2 int32
var X,Y,a3,Z,aa,p,ab,ac,q,ad,ae,r,af,ag,s,t int32
var u,v,w,x,ah,ai,aj,ak,y,a4,al,a5,am,a6,an,a7 int32
var ao,a8,ap,aq,a9,ba,ar,z,A,as,bb,at,e,f,B,bc int32
var au,av,C,g,bd,aw,ax,ay,be,az,aA,D,E,bf,aB,aC int32
var aD,aE,aF int32
var h,F int64
c= *_i32(a,uint32(l0)+uint32(_consts[360]))
aG= *_i32(a,uint32(l0)+uint32(_consts[361]))
aH=int32(*_u8(a,uint32(aG)+28))
aI= *_i32(a,uint32(l0)+uint32(_consts[362]))
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+uint32(_consts[366]))
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+uint32(_consts[367]))
if aK!=0{goto a
}
aL= *_i32(a,uint32(l0)+uint32(_consts[368]))
if aL==0{goto b
}
a:aM=int32(*_u8(a,uint32(l0)+uint32(_consts[363])))
if aM&253==0{goto b
}
aN=m.G0
b=aN-1328
m.G0=b
h=0
*_i64(a,uint32(b)+1296)=h
*_i64(a,uint32(b)+1304)=h
*_i64(a,uint32(b)+1312)=h
aO= *_i32(a,uint32(l0)+uint32(_consts[361]))
aP=int32(*_u8(a,uint32(aO)+28))
*_i64(a,uint32(b)+1320)=h
if l2!=0{goto d
}
e:aQ= *_i32(a,uint32(l1)+uint32(_consts[364]))
aR= *_i32(a,uint32(aQ))
d= *_i32(a,uint32(l0)+uint32(_consts[365]))
if d!=0{goto f
}
i=1
g:G=l1+4664
Fn26978(m,l0+243744,l1+224,aR,i,b+1172,G,l1+6520,0,b+1204,b+1236)
a=m.M
if d!=0{goto h
}
H=4
i:I=b+1296+H
if d!=0{goto j
}
J=1161
k:aS=int32(*_u8(a,uint32(b+12+J)))
if aS!=0{goto l
}
if d!=0{goto m
}
K=1196
n:Fn29337(m,b+8,b+12+K)
a=m.M
aU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I))=aU
o:Fn29418(m,l3,b+1296)
a=m.M
m.G0=b+1328
b:L= *_i32(a,uint32(l1)+uint32(_consts[369]))
aV= *_i32(a,uint32(l1)+uint32(_consts[370]))
j=aV+l7
N=256-c
if j<N{goto p
}
O=N
q:if j<c{goto r
}
P=O
s:k=P-L
Q=k>>31
aW=base.I32_div_s(c,int32(4))
R=0
S=(k^Q-Q+aW)&(R-c)
if k<R{goto t
}
T=S
u:U=T+L
if U<=1{goto v
}
l=U
w:aX= *_i32(a,uint32(l0)+uint32(_consts[371]))
*_i32(a,uint32(l1)+uint32(_consts[372]))=l-aX
n=aH&255
Fn29348(m,l0,l2,l1,l5,l6,n)
a=m.M
aY= *_i32(a,uint32(l1)+uint32(_consts[364]))
o= *_i32(a,uint32(aY))
aZ=int32(*_u16(a,uint32(o)+155))
V=aZ& -8
*_u16(a,uint32(o)+155)=uint16(V)
a0=int32(*_u8(a,uint32(l0)+uint32(_consts[373])))
if a0!=0{goto x
}
y:a5= *_i32(a,uint32(l1)+uint32(_consts[364]))
am= *_i32(a,uint32(a5))
*_i32(a,uint32(am)+4)=l
a6=int32(*_u16(a,uint32(am)+155))
an=0
Fn27462(m,l0,l1,a6&7,an)
a=m.M
a7= *_i32(a,uint32(l1)+uint32(_consts[374]))
ao= *_i32(a,uint32(l1)+uint32(_consts[372]))
*_i32(a,uint32(l1)+uint32(_consts[374]))=a7|base.B2i32(ao!=an)
a8=int32(*_u8(a,uint32(l0)+uint32(_consts[375])))
if a8!=1{goto c
}
ap= -63
aq= *_i32(a,uint32(l0)+uint32(_consts[376]))
a9=base.I32_div_s(aq,int32(2))
ba=base.I32_div_s(ao,int32(4))
ar=(a9+ba)&(0-aq)
if ar<=ap{goto z
}
z=ar
A:if 63<=z{goto B
}
A=z
C:as= *_i32(a,uint32(l0)+uint32(_consts[361]))
bb=int32(*_u8(a,uint32(as)+77))
if bb!=0{goto D
}
at=4
E:e= *_i32(a,uint32(as)+32)
f=0
B=l5
F:bc= *_i32(a,uint32(l0)+uint32(_consts[377]))
au=bc-l5
if e<au{goto G
}
av=au
H:if av<=f{goto c
}
C=l6
g=0
I:bd= *_i32(a,uint32(l0)+uint32(_consts[378]))
aw=bd-l6
if e<aw{goto J
}
ax=aw
K:if ax<=g{goto L
}
be= *_i32(a,uint32(l0)+uint32(_consts[379]))
az= *_i32(a,uint32(l0)+uint32(_consts[380]))
aA=160
*_u8(a,uint32(be+(l6+g+az*(l5+f))*aA)+150)=uint8(A)
D=at
E=(C+az*B)*aA+151
M:if D!=0{goto N
}
aC=1
C=C+aC
g=g+aC
goto I
d:Fn29348(m,l0,l2,l1,l5,l6,aP)
a=m.M
goto e
f:i=7
goto g
h:H=28
goto i
j:J=1167
goto k
l:Fn29337(m,b+8,G+i<<6)
a=m.M
aT= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I))=aT
goto o
m:K=1220
goto n
p:O=j
goto q
r:P=c
goto s
t:T=0-S
goto u
v:l=1
goto w
x:W=0
a1= *_i32(a,uint32(l0)+uint32(_consts[381]))
if a1==W{goto O
}
al=W
P:Fn27462(m,l0,l1,al,0)
a=m.M
goto y
O:a2=int32(*_u8(a,uint32(l0)+uint32(_consts[382])))
if a2!=0{goto Q
}
X=253708
R:Y= *_i32(a,uint32(l0+X))
if Y!=0{goto S
}
y=0
T:a4=V|y
*_u16(a,uint32(o)+155)=uint16(a4)
al=y
goto P
Q:X=442776
goto R
S:a3= *_i32(a,uint32(l0)+uint32(_consts[377]))
Z=a3-l5
aa=int32(*_u8(a,uint32(n)+uint32(_consts[383])))
if Z<aa{goto U
}
p=aa
V:ab=0
if ab<p{goto W
}
ac=ab
X:q= *_i32(a,uint32(l0)+uint32(_consts[378]))
ad=q-l6
ae=int32(*_u8(a,uint32(n)+uint32(_consts[384])))
if ad<ae{goto Y
}
r=ae
Z:af=0
if af<r{goto aa
}
ag=af
ab:s=8
t=Y+l5*q+l6
u=0
ac:if u!=ac{goto ad
}
y=s&7
goto T
U:p=Z
goto V
W:ac=p
goto X
Y:r=ad
goto Z
aa:ag=r
goto ab
ad:v=s
w=t
x=ag
ae:if x==0{s=v
t=t+q
u=u+1
goto ac
}
ah=v&255
ai=int32(*_u8(a,uint32(w)))
if uint32(ah)<uint32(ai){goto af
}
aj=ai
ag:ak=1
v=aj
w=w+ak
x=x-ak
goto ae
af:aj=ah
goto ag
c:aD=0
*_i32(a,uint32(l1)+uint32(_consts[385]))=aD
*_u8(a,uint32(l1)+uint32(_consts[386]))=uint8(aD)
aE= *_i32(a,uint32(l1)+uint32(_consts[387]))
if aE!=0{goto ah
}
ai:aF=0
base.MemoryFill(m,l1+86440,aF,int32(4096))
*_u8(a,uint32(l4)+32)=uint8(aF)
F=9223372036854775807
*_i64(a,uint32(l4)+24)=F
*_i64(a,uint32(l4)+16)=F
*_i64(a,uint32(l4)+8)=F
*_i64(a,uint32(l4))=2147483647
return
z:z=ap
goto A
B:A=63
goto C
D:at=2
goto E
G:av=e
goto H
J:ax=e
goto K
L:ay=1
f=f+ay
B=B+ay
goto F
N:bf= *_i32(a,uint32(l0)+uint32(_consts[379]))
*_u8(a,uint32(bf+E))=uint8(A)
aB=1
D=D-aB
E=E+aB
goto M
ah: *_i64(a,uint32(aE)+uint32(_consts[388]))=0
goto ai
}
func Fn29467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ac,e,ad,ae,af,y,n,ag,ah,z,ai,aj,ak,i,al,am int32
var t,u,A,B,f,an,C,D,E,ao,F,c,G,H,ap,g int32
var j,v,aq,ar,I,as,J,K,L,o,N,at,au,O,p,P int32
var q,Q,av,aw,R,h,ax,S int32
var T,U,b,w,ay,x,k,V,W,l,X,Y,d,Z,aa,r int64
var ab,s,az int64
_,_=au,aw
ac=m.G0
e=ac-512
m.G0=e
ad= *_i32(a,uint32(l1)+uint32(_consts[389]))
if 2<=uint32(ad){goto g
}
n=63
h:switch l4-1{case 0:goto i
case 1:goto j
default:}
if l5==2{goto k
}
ai= *_i32(a,uint32(l3+l5<<2))
i=ai
a:al= *_i32(a,uint32(l1)+uint32(_consts[390]))
base.MemoryFill(m,e,int32(255),int32(512))
am= *_i32(a,uint32(l1)+uint32(_consts[391]))
t=am+1228
u=l1+261992
switch l4-1{case 0:goto l
case 1:goto m
default:}
Fn26134(m,t,u,0)
a=m.M
c:if uint32(i)<uint32(n){goto n
}
A=n
o:B=0
if B<=i{goto p
}
f=B
q:T=Fn29469(m,l0,l1,f,l2,l4,l5)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i64(a,uint32(e+f<<3))=T
C=16
if uint32(f)<=uint32(C){goto r
}
D=f
s:E=2
ao= *_i32(a,uint32(al<<(uint(E)%32))+uint32(_consts[392]))
F=int32(uint32(D)>>(uint(E)%32))
c=f
G=f
H=0
U=T
t:ap=base.I32_div_s(c,int32(-8))
g=F
j=G
v=H
b=U
u:if g<=ao{goto v
}
w=base.I64_extend_i32_s(g)*(b>>(uint(base.I64_extend_i32_u(ap+15))%64))
aq= *_i32(a,uint32(l1)+uint32(_consts[389]))
if uint32(aq)<2{x=w
goto d
}
ar= *_i32(a,uint32(l1))
I= *_i32(a,uint32(ar)+uint32(_consts[393]))
if 19<uint32(I){x=w
goto d
}
ay=base.I64_div_s(w*base.I64_extend_i32_u(I),int64(20))
x=ay
d:as=int32(*_u8(a,uint32(l1)+uint32(_consts[394])))
J=0
k=x>>(uint(base.I64_extend_i32_u(base.B2i32(as!=J)))%64)
if J<v{p=j
d=b
goto e
}
K=c-g
L=0
if L<K{goto w
}
o=L
x:if o==c{p=j
d=b
goto e
}
N=e+o<<3
V= *_i64(a,uint32(N))
if V<0{goto y
}
l=V
z:if l<b{goto A
}
X=b
B:au=base.B2i32(l<b+k)
if l<b+k{goto C
}
Y=b
D:if l<b+k{goto E
}
O=j
F:p=O
d=Y
e:if v<0{h=p
s=d
goto f
}
P=g+c
if P<n{goto G
}
q=n
H:if q==c{h=p
s=d
goto f
}
Q=e+q<<3
Z= *_i64(a,uint32(Q))
if Z<0{goto I
}
r=Z
J:aw=base.B2i32(r<d-k)
if r<d-k{goto K
}
ab=d
L:if r<d-k{goto M
}
R=p
N:h=R
s=ab
f:if c==h{goto O
}
if h<c{goto P
}
S=1
Q:F=g
c=h
G=h
H=S
U=s
goto t
g:ae= *_i32(a,uint32(l1))
af= *_i32(a,uint32(ae)+uint32(_consts[393]))
if 8<uint32(af){goto R
}
y=63
S:n=y
goto h
R:y=47
goto S
j:ak= *_i32(a,uint32(l3)+12)
i=ak
goto a
i:aj= *_i32(a,uint32(l3)+8)
i=aj
goto a
k:ag= *_i32(a,uint32(l3))
ah= *_i32(a,uint32(l3)+4)
z=1
i=(ag+ah+z)>>(uint(z)%32)
goto a
m:Fn26136(m,t,u,0)
a=m.M
goto c
l:Fn26135(m,t,u,0)
a=m.M
goto c
n:A=i
goto o
p:f=A
goto q
b:return 0
r:D=C
goto s
v:az= *_i64(a,uint32(e+j<<3))
*_i64(a,uint32(l6))=az
m.G0=e+512
return j
w:o=K
goto x
y:W=Fn29469(m,l0,l1,o,l2,l4,l5)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i64(a,uint32(N))=W
l=W
goto z
A:X=l
goto B
C:Y=X
goto D
E:O=o
goto F
G:q=P
goto H
I:aa=Fn29469(m,l0,l1,q,l2,l4,l5)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i64(a,uint32(Q))=aa
r=aa
goto J
K:ab=r
goto L
M:R=q
goto N
O:ax=base.I32_div_s(g,int32(2))
g=ax
j=h
v=0
b=s
goto u
P:S= -1
goto Q
}
func Fn29537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var u,h,az,b,aA,C,c,d,n,aB,D,E,e,aC,aD,F int32
var G,aE,H,I,f,o,aF,J,K,g,aG,aH,L,N,aI,O int32
var P,Q,R,S,aJ,i,j,p,v,w,T,U,aK,V,W,x int32
var aL,X,Y,q,Z,aM,aa,ab,y,aN,ac,ad,r,k,ae,s int32
var af,l,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aO,aP,aQ,t,aR,z,aw,ax,A,B,ay int32
u=l4
h=0
az=m.G0
b=az-32
m.G0=b
aA=255
*_u8(a,uint32(b)+31)=uint8(aA)
*_u8(a,uint32(b)+30)=uint8(u)
C=b+30
c=l1+11376
d=int32(*_i8(a,uint32(C)))
n=int32(*_i8(a,uint32(C)+1))
if n<=h{goto i
}
E=5
if base.B2i32(d<E)&base.B2i32(uint32(E)<=uint32(n))!=0{goto a
}
e=0
j:if e==9{goto a
}
aC=int32(*_u8(a,uint32(e)+uint32(_consts[395])))
if aC==d&255{goto k
}
l:e=e+1
goto j
m:H=1
I=b+30
f=int32(*_i8(a,uint32(I)))
o=int32(*_i8(a,uint32(I)+1))
if o<=0{goto n
}
K=5
if base.B2i32(f<K)&base.B2i32(uint32(K)<=uint32(o))!=0{goto b
}
g=0
o:if g==9{goto b
}
aG=int32(*_u8(a,uint32(g)+uint32(_consts[395])))
if aG==f&255{goto p
}
q:g=g+1
goto o
c:aE= *_i32(a,uint32(G))
*_i32(a,uint32(b+24))=aE
goto m
i:aB=int32(*_u8(a,uint32(c+d+1160)))
if h<aB{goto r
}
D=c+d<<2+1192
s:G=D
goto c
r:D=c+d<<5+0
goto s
d:G=c+base.I32_extend8_s(F)<<5+0
goto c
a:F=n<<2+d-13
goto d
t:F=e+20
goto d
k:aD=int32(*_u8(a,uint32(e)+uint32(_consts[396])))
if aD==n&255{goto t
}
goto l
u:O= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+8)=O
P= *_i32(a,uint32(b)+20)
if P!=O{goto v
}
Q=H
w:R=2
S=l1+u<<(uint(R)%32)
aJ= *_i32(a,uint32(l1)+24)
i=h
j=2147483647
p=h
v=h
x:if i!=Q<<(uint(R)%32){goto y
}
ay=l1+u<<2
*_i32(a,uint32(ay)+uint32(_consts[397]))=j
*_i32(a,uint32(ay)+uint32(_consts[398]))=p
m.G0=b+32
return
e:aI= *_i32(a,uint32(N))
*_i32(a,uint32(b+20))=aI
goto u
n:aF=int32(*_u8(a,uint32(c+f+1160)))
if H<aF{goto z
}
J=c+f<<2+1192
A:N=J
goto e
z:J=c+f<<5+8
goto A
f:N=c+base.I32_extend8_s(L)<<5+8
goto e
b:L=o<<2+f-13
goto f
B:L=g+20
goto f
p:aH=int32(*_u8(a,uint32(g)+uint32(_consts[396])))
if aH==o&255{goto B
}
goto q
v: *_i32(a,uint32(b)+12)=P
Q=2
goto w
y:w=b+8+i
T=w+2
U= *_i32(a,uint32(l1)+228)
aK=int32(*_u8(a,uint32(l1)+uint32(_consts[399])))
V=5
W=(U+aK^ -1)<<(uint(V)%32)
x=int32(*_i16(a,uint32(T)))
aL= *_i32(a,uint32(l0)+uint32(_consts[378]))
X=(aL-U)<<(uint(V)%32)+32
if x<X{goto C
}
Y=X
D:if x<W{goto E
}
q=Y
F: *_u16(a,uint32(T))=uint16(q)
Z= *_i32(a,uint32(l1)+224)
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[400])))
aa=5
ab=(Z+aM^ -1)<<(uint(aa)%32)
y=int32(*_i16(a,uint32(w)))
aN= *_i32(a,uint32(l0)+uint32(_consts[377]))
ac=(aN-Z)<<(uint(aa)%32)+32
if y<ac{goto G
}
ad=ac
H:if y<ab{goto I
}
r=ad
J: *_u16(a,uint32(w))=uint16(r)
k=base.I32_extend16_s(q)
ae=0
s=3
af=(k+base.B2i32(ae<=k)+s)>>(uint(s)%32)
l=base.I32_extend16_s(r)
ag=(l+base.B2i32(ae<=l)+s)>>(uint(s)%32)
ah=31
ai=l>>(uint(ah)%32)
aj=l^ai-ai
ak=k>>(uint(ah)%32)
al=k^ak-ak
if uint32(al)<uint32(aj){goto K
}
am=al
L:if uint32(p)<=uint32(int32(uint32(am)>>3)){goto M
}
au=p
N:av=af|ag
if av!=0{goto g
}
if v==0{goto g
}
A=j
B=1
h:i=i+4
j=A
p=au
v=B
goto x
C:Y=x
goto D
E:q=W
goto F
G:ad=y
goto H
I:r=ab
goto J
K:am=aj
goto L
M:an=15
ao=l>>(uint(an)%32)
ap=65535
aq=(r^ao-ao)&ap
ar=k>>(uint(an)%32)
as=(q^ar-ar)&ap
if uint32(as)<uint32(aq){goto O
}
at=as
P:au=int32(uint32(at)>>3)
goto N
O:at=aq
goto P
g:aO= *_i32(a,uint32(l1)+40)
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP+l5*56)+uint32(_consts[401]))
t=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,aJ,aO,l2+l3*ag+af,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto Q
}
if t<j{goto R
}
z=j
S:aw=0
ax=v|base.B2i32(av==aw)
if i==aw{goto T
}
*_i32(a,uint32(S)+uint32(_consts[402]))=t
A=z
B=ax
goto h
Q:return
R:z=t
goto S
T: *_i32(a,uint32(S)+uint32(_consts[403]))=t
A=z
B=ax
goto h
}
func Fn29564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int64{a:=m.M
var e,q,f,A,B,C,D,E,F,G,H,I,J,r,K,s int64
var L,N,O,k int64
var P,b,Q,R,S,l,t,T,U,u,V,W,X,Y,v,w int32
var x,Z,aa,y,ab,ac,ad,c,n,ae,o,af,d,ag,ah,ai int32
var aj,z,ak,g,al,am,h,i,p,j,an,ao int32
e=0
P=m.G0
b=P-96
m.G0=b
Q= *_i32(a,uint32(l1)+uint32(_consts[361]))
R=int32(*_u8(a,uint32(Q)+77))
S= *_i32(a,uint32(l0)+uint32(_consts[364]))
l= *_i32(a,uint32(S))
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+56)=e
t=1
*_u8(a,uint32(b)+88)=uint8(t)
base.MemoryCopy(m,b+16,l5,int32(40))
T= *_i32(a,uint32(l)+20)
U= *_i32(a,uint32(l9<<2)+uint32(_consts[404]))
*_i32(a,uint32(l)+20)=U
u=l+20
if t<<(uint(l9)%32)&292==0{goto e
}
f:V= *_i32(a,uint32(l1)+uint32(_consts[405]))
if V!=0{goto g
}
q=100
h:f=q
i:W= *_i32(a,uint32(l1)+uint32(_consts[361]))
X=int32(*_u8(a,uint32(W)+64))
Y= *_i32(a,uint32(u))
*_i32(a,uint32(b)+12)=Y
A=int64(*_i32(a,uint32(l0)+uint32(_consts[406])))
v=12
w=b+v
x=l0+31608
Z= *_i32(a,uint32(l10))
aa=int32(*_u8(a,uint32(w)))
y= *_i32(a,uint32(x+Z*v+aa<<2))
if X!=0{goto j
}
c=y
k:B=base.I64_div_s((A*base.I64_extend_i32_s(c)+256)>>9*f,int64(100))
C= *_i64(a,uint32(l4))
if C<B{goto a
}
if R!=0{goto l
}
n=3
m:if l11!=3{goto n
}
o:base.MemoryCopy(m,b+16,l6,int32(40))
b:H= *_i64(a,uint32(l4))
I= *_i64(a,uint32(b)+24)
J=int64(*_i32(a,uint32(l0)+uint32(_consts[406])))
ai= *_i32(a,uint32(b)+16)
r=I<<7+(J*base.I64_extend_i32_s(ai+c)+256)>>9
K=base.I64_div_s(f*r,int64(100))
if H<=K{goto a
}
*_i32(a,uint32(l7))=c
*_i64(a,uint32(l4))=r
s=1
aj= *_i32(a,uint32(l1)+uint32(_consts[407]))
if l11==aj{k=s
goto c
}
switch l11{case 0:goto p
case 1:goto q
default:}
d:g= *_i32(a,uint32(l8)+4)
al= *_i32(a,uint32(l8))
*_i32(a,uint32(l8)+4)=al
*_i32(a,uint32(l8))=g
am=m.G0
h=am-32
L= *_i64(a,uint32(g)+16)
*_i64(a,uint32(h)+24)=L
N= *_i64(a,uint32(g)+8)
*_i64(a,uint32(h)+16)=N
O= *_i64(a,uint32(g))
*_i64(a,uint32(h)+8)=O
i=l0+268
p=n
j=h+8
r:if p!=0{goto s
}
k=s
c:m.G0=b+96
return k
e:if 2<uint32(l9-6){f=100
goto i
}
goto f
g:q=90
goto h
a: *_i32(a,uint32(u))=T
k=0
goto c
j:ab= *_i32(a,uint32(l10)+4)
ac=int32(*_u8(a,uint32(w)+2))
ad= *_i32(a,uint32(x+ab*12+ac<<2))
c=ad+y
goto k
l:n=1
goto m
t:if l11&-3==0{goto u
}
v:if 1<uint32(l11){goto b
}
d=1
w:if n==d{goto b
}
D= *_i64(a,uint32(l4))
E= *_i64(a,uint32(b)+24)
F=int64(*_i32(a,uint32(l0)+uint32(_consts[406])))
ag= *_i32(a,uint32(b)+16)
G=base.I64_div_s((E<<7+(F*base.I64_extend_i32_s(ag+c)+256)>>9)*f,int64(100))
if D<=G{goto a
}
Fn29560(m,l0,l1,l2,l3,d,d,b+16,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto x
}
d=d+1
goto w
n:ae= *_i32(a,uint32(l1)+uint32(_consts[407]))
if l11!=ae{goto t
}
goto o
u:o=0
Fn29560(m,l0,l1,l2,l3,o,o,b+56,o)
a=m.M
af=m.ExcPending
if af==0{base.MemoryCopy(m,b+16,b+56,int32(40))
goto v
}
x:return 0
q:base.MemoryCopy(m,l6,b+16,int32(40))
ak= *_i32(a,uint32(l0)+uint32(_consts[408]))
*_i32(a,uint32(l0)+uint32(_consts[408]))=ak^1
goto d
p:z=40
base.MemoryCopy(m,l5,b+56,z)
base.MemoryCopy(m,l6,b+16,z)
*_i32(a,uint32(l0)+uint32(_consts[408]))=0
goto d
s:an= *_i32(a,uint32(j))
*_i32(a,uint32(i-16))=an
ao= *_i32(a,uint32(j+12))
*_i32(a,uint32(i))=ao
i=i+1336
p=p-1
j=j+4
goto r
}
func Fn30058(m*base.Module,l0 int32){a:=m.M
var b,g,h,d,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,c,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var e,f int32
var aH,aI,aJ,aK int64
b= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(d)+40)
if h<i-1{j= *_i32(a,uint32(l0)+308)
k=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(j))=uint8(k)
l= *_i32(a,uint32(l0)+308)
n=int32(*_u8(a,uint32(b)+47))
*_u8(a,uint32(l)+1)=uint8(n)
o= *_i32(a,uint32(l0)+308)
p=int32(*_u8(a,uint32(b)+79))
*_u8(a,uint32(o)+2)=uint8(p)
q= *_i32(a,uint32(l0)+308)
r=int32(*_u8(a,uint32(b)+111))
*_u8(a,uint32(q)+3)=uint8(r)
s= *_i32(a,uint32(l0)+308)
t=int32(*_u8(a,uint32(b)+143))
*_u8(a,uint32(s)+4)=uint8(t)
u= *_i32(a,uint32(l0)+308)
v=int32(*_u8(a,uint32(b)+175))
*_u8(a,uint32(u)+5)=uint8(v)
w= *_i32(a,uint32(l0)+308)
x=int32(*_u8(a,uint32(b)+207))
*_u8(a,uint32(w)+6)=uint8(x)
y= *_i32(a,uint32(l0)+308)
z=int32(*_u8(a,uint32(b)+239))
*_u8(a,uint32(y)+7)=uint8(z)
A= *_i32(a,uint32(l0)+308)
B=int32(*_u8(a,uint32(b)+271))
*_u8(a,uint32(A)+8)=uint8(B)
C= *_i32(a,uint32(l0)+308)
D=int32(*_u8(a,uint32(b)+303))
*_u8(a,uint32(C)+9)=uint8(D)
E= *_i32(a,uint32(l0)+308)
F=int32(*_u8(a,uint32(b)+335))
*_u8(a,uint32(E)+10)=uint8(F)
G= *_i32(a,uint32(l0)+308)
H=int32(*_u8(a,uint32(b)+367))
*_u8(a,uint32(G)+11)=uint8(H)
I= *_i32(a,uint32(l0)+308)
J=int32(*_u8(a,uint32(b)+399))
*_u8(a,uint32(I)+12)=uint8(J)
K= *_i32(a,uint32(l0)+308)
L=int32(*_u8(a,uint32(b)+431))
*_u8(a,uint32(K)+13)=uint8(L)
N= *_i32(a,uint32(l0)+308)
O=int32(*_u8(a,uint32(b)+463))
*_u8(a,uint32(N)+14)=uint8(O)
P= *_i32(a,uint32(l0)+308)
Q=int32(*_u8(a,uint32(b)+495))
*_u8(a,uint32(P)+15)=uint8(Q)
R= *_i32(a,uint32(l0)+312)
S=int32(*_u8(a,uint32(b)+23))
*_u8(a,uint32(R))=uint8(S)
T= *_i32(a,uint32(l0)+316)
U=int32(*_u8(a,uint32(b)+31))
*_u8(a,uint32(T))=uint8(U)
V= *_i32(a,uint32(l0)+312)
W=int32(*_u8(a,uint32(b)+55))
*_u8(a,uint32(V)+1)=uint8(W)
X= *_i32(a,uint32(l0)+316)
Y=int32(*_u8(a,uint32(b)+63))
*_u8(a,uint32(X)+1)=uint8(Y)
Z= *_i32(a,uint32(l0)+312)
aa=int32(*_u8(a,uint32(b)+87))
*_u8(a,uint32(Z)+2)=uint8(aa)
ab= *_i32(a,uint32(l0)+316)
ac=int32(*_u8(a,uint32(b)+95))
*_u8(a,uint32(ab)+2)=uint8(ac)
ad= *_i32(a,uint32(l0)+312)
ae=int32(*_u8(a,uint32(b)+119))
*_u8(a,uint32(ad)+3)=uint8(ae)
af= *_i32(a,uint32(l0)+316)
ag=int32(*_u8(a,uint32(b)+127))
*_u8(a,uint32(af)+3)=uint8(ag)
ah= *_i32(a,uint32(l0)+312)
ai=int32(*_u8(a,uint32(b)+151))
*_u8(a,uint32(ah)+4)=uint8(ai)
aj= *_i32(a,uint32(l0)+316)
ak=int32(*_u8(a,uint32(b)+159))
*_u8(a,uint32(aj)+4)=uint8(ak)
al= *_i32(a,uint32(l0)+312)
am=int32(*_u8(a,uint32(b)+183))
*_u8(a,uint32(al)+5)=uint8(am)
an= *_i32(a,uint32(l0)+316)
ao=int32(*_u8(a,uint32(b)+191))
*_u8(a,uint32(an)+5)=uint8(ao)
ap= *_i32(a,uint32(l0)+312)
aq=int32(*_u8(a,uint32(b)+215))
*_u8(a,uint32(ap)+6)=uint8(aq)
ar= *_i32(a,uint32(l0)+316)
as=int32(*_u8(a,uint32(b)+223))
*_u8(a,uint32(ar)+6)=uint8(as)
at= *_i32(a,uint32(l0)+312)
au=int32(*_u8(a,uint32(b)+247))
*_u8(a,uint32(at)+7)=uint8(au)
av= *_i32(a,uint32(l0)+316)
aw=int32(*_u8(a,uint32(b)+255))
*_u8(a,uint32(av)+7)=uint8(aw)
ax= *_i32(a,uint32(l0)+308)
c=1
ay= *_i32(a,uint32(l0)+320)
az=int32(*_u8(a,uint32(ay)+15))
*_u8(a,uint32(ax-c))=uint8(az)
aA= *_i32(a,uint32(l0)+312)
aB= *_i32(a,uint32(l0)+324)
aC=int32(*_u8(a,uint32(aB)+7))
*_u8(a,uint32(aA-c))=uint8(aC)
aD= *_i32(a,uint32(l0)+316)
aE= *_i32(a,uint32(l0)+324)
aF=int32(*_u8(a,uint32(aE)+15))
*_u8(a,uint32(aD-c))=uint8(aF)
}else{}
aG= *_i32(a,uint32(d)+44)
if g<aG-1{e= *_i32(a,uint32(l0)+320)
aH= *_i64(a,uint32(b)+488)
*_i64(a,uint32(e)+8)=aH
aI= *_i64(a,uint32(b)+480)
*_i64(a,uint32(e))=aI
f= *_i32(a,uint32(l0)+324)
aJ= *_i64(a,uint32(b)+248)
*_i64(a,uint32(f)+8)=aJ
aK= *_i64(a,uint32(b)+240)
*_i64(a,uint32(f))=aK
}else{}
return
}
func Fn31456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aj,q,z,r,ak,h,al,e,am,d,s,t,A,u,B,C int32
var D,v,E,c,F,G,H,w,I,b,J,f,K,L,an,x int32
var N,i,O,j,k,l,ao,P,Q,R,S,T,U,y,V,W int32
var n,X,o,ap,Y,Z,aa,ab,p,aq,ac,ad,ae,af,ag,g int32
var ah,ai,ar,as int64
_,_,_,_=an,ao,ap,aq
if l4<l5{goto b
}
if l6<l2{goto b
}
if l4<=l6{goto c
}
q=l6
d:if l5<=l2{goto e
}
r=l5
f:if l2==r{goto g
}
h=r
h:if q<h{goto b
}
al= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+32)
am= *_i32(a,uint32(l0))
d=int32(uint32(q-h)>>(uint(am)%32))
s=d+1
if uint32(al)<=uint32(e+s<<2){goto i
}
if l1==l3{goto j
}
w=l3-l1
ah=base.I64_extend_i32_s(w)
I=h-l2
b=l4-l2
ai=base.I64_extend_i32_s(b)
ar=base.I64_div_s(ah*base.I64_extend_i32_s(I),ai)
J=base.I32_wrap_i64(ar)
f=l1+J
*_i32(a,uint32(e))=f
K=e+4
if d==0{goto k
}
L=w*I-J*b
an=base.B2i32(l3<f)
if l3<f{goto l
}
x=L
m:N= *_i32(a,uint32(l0)+4)
as=base.I64_div_s(base.I64_extend_i32_s(N)*ah,ai)
i=base.I32_wrap_i64(as)
O=N*w-b*i
if l3<f{goto n
}
j=O
o:if l3<f{goto p
}
k=1
q:if d&1==0{goto r
}
l=x+j
ao=base.B2i32(l<b)
if l<b{goto s
}
P=k
t:Q=f+i+P
*_i32(a,uint32(e)+4)=Q
if l<b{goto u
}
R=b
v:S=Q
T=l-R
U=d-1
y=e+8
w:if d==1{g=y
goto a
}
V=S
W=T
n=y
X=U
x:o=W+j
ap=base.B2i32(o<b)
if o<b{goto y
}
Y=k
z:Z=V+i+Y
*_i32(a,uint32(n))=Z
aa=0
if o<b{goto A
}
ab=b
B:p=o-ab+j
aq=base.B2i32(p<b)
if p<b{goto C
}
ac=k
D:ad=i+Z+ac
*_i32(a,uint32(n+4))=ad
if p<b{goto E
}
ae=b
F:af=n+8
ag=X-2
if ag!=0{V=ad
W=p-ae
n=af
X=ag
goto x
}
g=af
a: *_i32(a,uint32(l0)+32)=g
b:return 0
c:aj= *_i32(a,uint32(l0)+4)
q=l4&(0-aj)
goto d
e:z= *_i32(a,uint32(l0)+4)
r=(l2+z-1)&(0-z)
goto f
g:ak= *_i32(a,uint32(l0)+4)
h=ak+l2
goto h
i: *_i32(a,uint32(l0)+36)=98
return 1
j:t=s&7
if t!=0{goto G
}
D=s
v=e
H:if uint32(d)<7{g=v
goto a
}
E=D
c=v
I: *_i32(a,uint32(c))=l3
*_i32(a,uint32(c+28))=l3
*_i32(a,uint32(c+24))=l3
*_i32(a,uint32(c+20))=l3
*_i32(a,uint32(c+16))=l3
*_i32(a,uint32(c+12))=l3
F=8
*_i32(a,uint32(c+F))=l3
*_i32(a,uint32(c+4))=l3
G=c+32
H=E-F
if H!=0{E=H
c=G
goto I
}
g=G
goto a
G:A=t
u=e
J: *_i32(a,uint32(u))=l3
B=u+4
C=A-1
if C!=0{A=C
u=B
goto J
}
D=d-t+1
v=B
goto H
k:g=K
goto a
l:x=0-L
goto m
n:j=0-O
goto o
p:k= -1
goto q
r:S=f
T=x
U=d
y=K
goto w
s:P=0
goto t
u:R=0
goto v
y:Y=0
goto z
A:ab=aa
goto B
C:ac=aa
goto D
E:ae=0
goto F
}
func Fn32405(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,h,i,F,w,G int64
var H,c,e,I,J,K,x,L,N,O,P,Q,R,j,k,l int32
var y,S,T,U,V,n,z,o,b,A,p,W,f,X,q,Y int32
var Z,aa,ab,r,s,d,B,ac,C,t,u,ad,D,E,ae,g int32
var af,ag,ah int32
v=0
H=m.G0
c=H-32
m.G0=c
e= *_i32(a,uint32(l0)+12)
if e==0{goto h
}
J=0
*_u8(a,uint32(c)+8)=uint8(J)
*_i32(a,uint32(c)+4)=20
*_i32(a,uint32(c))=c+9
if e<21{goto b
}
K= *_i32(a,uint32(l2))
if 0<K{goto b
}
x=Fn34278(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if x==0{goto b
}
N=int32(*_u8(a,uint32(c)+8))
if N!=0{goto i
}
j:Q=1
*_u8(a,uint32(c)+8)=uint8(Q)
*_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=x
b:R= *_i32(a,uint32(l2))
if R<=0{goto k
}
l:af=int32(*_u8(a,uint32(c)+8))
if af==0{goto d
}
ag= *_i32(a,uint32(c))
Fn34280(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:m.G0=c+32
return l1
h:Fn32752(m,l1,9436744,l2)
a=m.M
I=m.ExcPending
if I==0{goto d
}
a:return 0
i:O= *_i32(a,uint32(c))
Fn34280(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto j
k:j= *_i32(a,uint32(l0)+12)
if 0<j{goto m
}
b=j
n:A= *_i32(a,uint32(c))
p= *_i32(a,uint32(l0)+8)
W=int32(*_u8(a,uint32(l0)+16))
if b<35{r=34
goto e
}
f=Fn34278(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if f==0{r=b
goto e
}
q= *_i32(a,uint32(l1))
G= *_i64(a,uint32(q))
*_i64(a,uint32(f))=G
Y= *_i32(a,uint32(q)+8)
*_i32(a,uint32(f)+8)=Y
Z=int32(*_u8(a,uint32(l1)+8))
if Z!=0{goto o
}
p:ab=1
*_u8(a,uint32(l1)+8)=uint8(ab)
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l1))=f
r=b
e: *_i32(a,uint32(l1)+60)=r
s=16
if uint32(b-1000000000)<3294967297{g=s
goto c
}
if 1000000000-b<p{g=s
goto c
}
if p< -999999998-b{g=s
goto c
}
d= *_i32(a,uint32(l1))
if W&1!=0{goto q
}
B=0
r: *_u8(a,uint32(d)+8)=uint8(B)
*_i32(a,uint32(d)+4)=p
*_i32(a,uint32(d))=b
if b<=49{goto s
}
C=b
t:if b!=0{goto u
}
f: *_i32(a,uint32(d))=b
ae= *_i32(a,uint32(l1)+80)
if ae==0{goto v
}
g=5
c: *_i32(a,uint32(l2))=g
v:goto l
m:k= -1
l=0
y=j
h=v
i=v
w:S= *_i32(a,uint32(c))
T=int32(*_u8(a,uint32(l0)+56))
if T==1{goto x
}
if 15<uint64(h){n=0
goto g
}
F= *_i64(a,uint32(l0)+48)
n=base.I32_wrap_i64(int64(uint64(F)>>(uint(i)%64)))&15
g: *_u8(a,uint32(S+y+k))=uint8(n)
z=1
w=h+1
o= *_i32(a,uint32(l0)+12)
if w<base.I64_extend_i32_s(o){k=k-z
l=l+z
y=o
h=w
i=i+4
goto w
}
b=o
goto n
x:U= *_i32(a,uint32(l0)+48)
V=int32(*_u8(a,uint32(U+l)))
n=V
goto g
o:Fn34280(m,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto p
q:B= -128
goto r
s:ac=int32(*_u8(a,uint32(b)+uint32(_consts[409])))
C=ac
goto t
u:t=d+C+8
u=A
y:ad=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(ad)
D=1
E=u+D
if uint32(E)<uint32(b+A){t=t-D
u=E
goto y
}
goto f
goto f
}
func Fn32746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var I,J,e,K,v,l,w,ao,L,N,O,x,P,f,n,b int32
var ap,g,Q,y,z,h,A,R,aq,ar,c,S,as,T,U,at int32
var o,B,V,W,C,X,p,Y,D,q,i,j,Z,au,av,aa int32
var ab,ac,d,ad,aw,ae,af,ax,r,E,s,k,ag,ah,t,ay int32
var F,G,ai,aj,H,ak,u,al,am,an int32
_=ap
I=0
J=l3+l5
e=l1+l5
if l4==I{P=J
goto a
}
K=l4+l5
v=l4+J
if base.B2i32(l0==l5)&base.B2i32(l4<=l1)==0{goto e
}
f=K
n=l0+l4
b=v
b:ap=base.B2i32(uint32(e)<uint32(b))
if uint32(e)<uint32(b){goto f
}
g=e
g:Q=0
if uint32(e)<uint32(b){goto h
}
y=b
i:if uint32(f)<uint32(y){goto j
}
X=l2
p=f
Y=n
D=Q
k:if uint32(p)<uint32(g){goto l
}
s=p
k=D
m:if k!=0{goto n
}
am=s
an=l5
o:return am-an
a:f=l5
n=l0
b=P
goto b
e:if l4<=0{P=v
goto a
}
l=l0
w=l5
p:if uint32(l)<uint32(l0+l1){goto q
}
L=I
r: *_u8(a,uint32(w))=uint8(L)
N=1
O=l+N
x=w+N
if uint32(x)<uint32(K){l=O
w=x
goto p
}
f=x
n=O
b=v
goto b
q:ao=int32(*_u8(a,uint32(l)))
L=ao
goto r
f:g=b
goto g
h:y=e
goto i
j:z=l2
h=f
A=n
R=Q
s:aq=int32(*_u8(a,uint32(A)))
ar=int32(*_u8(a,uint32(z)))
c=R+aq+l6*ar
if uint32(c)<=9{goto t
}
if 0<=c{goto u
}
T=c+100
U=int32(uint32(int32(uint32(T)>>1)*26215)>>17)
at=U*246+T
*_u8(a,uint32(h))=uint8(at)
o=U-10
c:B=1
V=z+B
W=A+B
C=h+B
if uint32(C)<uint32(y){z=V
h=C
A=W
R=o
goto s
}
X=V
p=C
Y=W
D=o
goto k
t: *_u8(a,uint32(h))=uint8(c)
o=0
goto c
u:S=int32(uint32(int32(uint32(c)>>1)*26215)>>17)
as=S*246+c
*_u8(a,uint32(h))=uint8(as)
o=S
goto c
l:q=X
i=p
j=Y
Z=D
v:if uint32(j)<uint32(l0+l1){goto w
}
av=int32(*_u8(a,uint32(q)))
aa=q+1
ab=j
ac=l6*av
x:d=Z+ac
if uint32(d)<=9{goto y
}
if 0<=d{goto z
}
ae=d+100
af=int32(uint32(int32(uint32(ae)>>1)*26215)>>17)
ax=af*246+ae
*_u8(a,uint32(i))=uint8(ax)
r=af-10
d:E=i+1
if uint32(E)<uint32(g){q=aa
i=E
j=ab
Z=r
goto v
}
s=E
k=r
goto m
w:au=int32(*_u8(a,uint32(j)))
aa=q
ab=j+1
ac=au
goto x
y: *_u8(a,uint32(i))=uint8(d)
r=0
goto d
z:ad=int32(uint32(int32(uint32(d)>>1)*26215)>>17)
aw=ad*246+d
*_u8(a,uint32(i))=uint8(aw)
r=ad
goto d
A: *_u8(a,uint32(s))=uint8(k)
return s+1-l5
n:if 0<k{goto A
}
ag=1
if uint32(l5)<uint32(g){goto B
}
ak=ag
u=l5
C:al=ak+(k^ -1)
if al==0{goto D
}
*_u8(a,uint32(u))=uint8(al)
am=l5
an=u+1
goto o
B:ah=ag
t=l5
E:ay=int32(*_u8(a,uint32(t)))
F=9
G=ah-ay+F
ai=base.B2i32(F<G)
if F<G{goto F
}
aj=G
G: *_u8(a,uint32(t))=uint8(aj)
H=t+1
if uint32(H)<uint32(g){ah=ai
t=H
goto E
}
ak=ai
u=H
goto C
F:aj=0
goto G
D:return l5-u
}
func Fn32806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,d,y,z,b,c,n,A,o,B,C,D,p,E,F,e int32
var G,H,I,q,r,s,t,u,J,K,L,N,v,O,P,w int32
var Q,R,S,T,f,U,V,W,X,g,Y,Z,aa,ab,h,ac int32
var ad,ae,af,i,ag,ah,ai,aj,j,ak,al,am,an,k,ao,ap int32
var aq,ar,l,as,at,au,av,aw,ax int32
_,_,_,_,_,_,_,_,_,_,_,_,_=B,E,J,L,S,W,aa,ae,ai,am,aq,au,aw
x=m.G0
d=x+ -64
m.G0=d
*_i32(a,uint32(l0))=25862760
Fn32543(m,l0+12,l1,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn32544(m,l0+76,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=2
*_u16(a,uint32(l0)+596)=uint16(b)
c=26254004
*_i32(a,uint32(l0)+592)=c
*_u16(a,uint32(l0)+532)=uint16(b)
*_i32(a,uint32(l0)+528)=c
*_u16(a,uint32(l0)+468)=uint16(b)
*_i32(a,uint32(l0)+464)=c
*_u16(a,uint32(l0)+404)=uint16(b)
*_i32(a,uint32(l0)+400)=c
*_u16(a,uint32(l0)+340)=uint16(b)
*_i32(a,uint32(l0)+336)=c
*_u16(a,uint32(l0)+276)=uint16(b)
*_i32(a,uint32(l0)+272)=c
*_u16(a,uint32(l0)+212)=uint16(b)
*_i32(a,uint32(l0)+208)=c
*_u16(a,uint32(l0)+148)=uint16(b)
*_i32(a,uint32(l0)+144)=c
n=0
*_u8(a,uint32(l0)+140)=uint8(base.B2i32(l3&8192==n))
A= *_i32(a,uint32(l4))
if n<A{goto e
}
o=l2+2360
f:B=Fn35514(m,l0+656,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l4))
if 0<D{goto g
}
p=l2+2168
h:E=Fn35514(m,l0+720,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=Fn34402(m,d,l2+1928)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(e)+4))
switch H{case 0:s=9844351
goto b
case 1:goto i
case 2:goto j
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
e:o=l2+1860
goto f
g:p=l2+1860
goto h
c:u=0
*_i32(a,uint32(l0)+836)=u
*_i32(a,uint32(l0)+788)=40
*_i32(a,uint32(l0)+784)=l0+793
*_u16(a,uint32(l0)+792)=uint16(u)
J=Fn34270(m,l0+784,t,-1,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn34397(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v=l1+16
O=int32(*_u16(a,uint32(v)+4))
*_u16(a,uint32(l0)+8)=uint16(O)
P= *_i32(a,uint32(v))
*_i32(a,uint32(l0)+4)=P
w=0
*_u16(a,uint32(l0)+10)=uint16(w)
Q=int32(*_u8(a,uint32(l0)+140))
if Q==w{goto k
}
d:m.G0=d- -64
return l0
b:t=s
goto c
i:s=e+19
goto b
j:I= *_i32(a,uint32(e)+28)
q= *_i32(a,uint32(I)+4)
if q!=0{goto l
}
r=9844351
m:t=r
goto c
l:r=q
goto m
k:Fn32545(m,d,l1,0,l4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35529(m,l0+144,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=Fn35521(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn32545(m,f,l1,1,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn35529(m,l0+208,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=Fn35521(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn32545(m,g,l1,2,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn35529(m,l0+272,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=Fn35521(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn32545(m,h,l1,3,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn35529(m,l0+336,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
i=Fn35521(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn32545(m,i,l1,4,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35529(m,l0+400,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j=Fn35521(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn32545(m,j,l1,5,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn35529(m,l0+464,j)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
k=Fn35521(m,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn32545(m,k,l1,6,l4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn35529(m,l0+528,k)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=Fn35521(m,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn32545(m,l,l1,7,l4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35529(m,l0+592,l)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn35521(m,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
goto d
}
func Fn33388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,E,o,p,q,r,f,F,G,H,I,J,s,t,u int32
var j,K,b,g,L,N,O,P,Q,v,w,x,k,R,c,y int32
var z,S,h,l,T,d,U,i,n,V,e,A,B,W int32
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
m.G0=E-32
o=8
p=20
q=l2+p
r=l1+p
c:f= *_i32(a,uint32(l1)+16)
if 0<=f{goto h
}
i:G= *_i32(a,uint32(l1))
H= *_i32(a,uint32(G)+12)
I=m.T0[H].(func(*base.Module,int32)int32)(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
b=I
e:g= *_i32(a,uint32(l2)+16)
if 0<=g{goto j
}
k:N= *_i32(a,uint32(l2))
O= *_i32(a,uint32(N)+12)
P=m.T0[O].(func(*base.Module,int32)int32)(m,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
c=P
f:if c==b{goto l
}
z= -2
if b<0{d=z
goto a
}
if b==65534{d= -1
goto a
}
S= *_i32(a,uint32(l1)+16)
if 0<=S{goto m
}
h=Fn34566(m,l0,b,l1+o,r)
a=m.M
*_i32(a,uint32(l1)+4)=h
if h==0{d=b
goto a
}
*_i32(a,uint32(l1)+16)=1
l=int32(*_u16(a,uint32(h)))
if l&64512!=55296{d=l
goto a
}
*_i32(a,uint32(l1)+16)=2
T=int32(*_u16(a,uint32(h)+2))
d=T+l<<10-56613888
a:if c<0{e=z
goto b
}
if c==65534{e= -1
goto b
}
U= *_i32(a,uint32(l2)+16)
if 0<=U{goto n
}
i=Fn34566(m,l0,c,l2+o,q)
a=m.M
*_i32(a,uint32(l2)+4)=i
if i==0{e=c
goto b
}
*_i32(a,uint32(l2)+16)=1
n=int32(*_u16(a,uint32(i)))
if n&64512!=55296{e=n
goto b
}
*_i32(a,uint32(l2)+16)=2
V=int32(*_u16(a,uint32(i)+2))
e=V+n<<10-56613888
b:if d<e{goto o
}
if d<=e{goto c
}
A=1
p:B=A
q:W=m.G0
m.G0=W+32
return B
g:base.Wasm_trap_unreachable()
for{}
r:s=1
t=f+s
*_i32(a,uint32(l1)+16)=t
u= *_i32(a,uint32(l1)+4)
j=int32(*_u16(a,uint32(u+f<<(uint(s)%32))))
if j&64512!=55296{b=j
goto e
}
*_i32(a,uint32(l1)+16)=f+2
K=int32(*_u16(a,uint32(u+t<<1)))
b=K+j<<10-56613888
goto e
h:F= *_i32(a,uint32(r))
if f!=F{goto r
}
*_i32(a,uint32(l1)+16)= -1
goto i
d:return 0
s:v=1
w=g+v
*_i32(a,uint32(l2)+16)=w
x= *_i32(a,uint32(l2)+4)
k=int32(*_u16(a,uint32(x+g<<(uint(v)%32))))
if k&64512!=55296{c=k
goto f
}
*_i32(a,uint32(l2)+16)=g+2
R=int32(*_u16(a,uint32(x+w<<1)))
c=R+k<<10-56613888
goto f
j:L= *_i32(a,uint32(q))
if g!=L{goto s
}
*_i32(a,uint32(l2)+16)= -1
goto k
l:y=0
if y<=b{goto c
}
A=y
goto p
m:d=b
goto a
n:e=c
goto b
o:B= -1
goto q
}
func Fn33496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,X,Y,Z,e,aa,o,ab,E,ac,ad,F,ae,af,ag,b int32
var ah,ai,aj,G,H,ak,al,y,am,an,ao,ap,p,j,aq,ar int32
var I,as,at,J,q,K,c,f,g,k,h,au,av,z,L,aw int32
var N,ax,r,O,s,A,ay,i,t,u,az,B,P,aA,Q,aB int32
var aC,aD,aE,aF,aG,aH,v,l,w,n,R,aI,C,S,T,U int32
var aJ,aK,aL,aM int32
var x,V,W,D float64
_,_=aD,aG
d=0
X=m.G0
Y=m.G4
if X-Y<65536{goto k
}
Z=m.G0
e=Z-16
m.G0=e
aa= *_i32(a,uint32(l4))
if 0<aa{goto c
}
o= *_i32(a,uint32(l0)+76)
if l1==o{p=l1
j=d
goto g
}
if o==0{goto l
}
ab= *_i32(a,uint32(l1))
E=4
ac= *_i32(a,uint32(ab-E))
ad= *_i32(a,uint32(ac)+4)
F= *_i32(a,uint32(o))
ae= *_i32(a,uint32(F-E))
af= *_i32(a,uint32(ae)+4)
if ad==af{p=l1
j=d
goto g
}
ag= *_i32(a,uint32(F)+12)
b=m.T0[ag].(func(*base.Module,int32)int32)(m,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if b==0{goto m
}
x=Fn31681(m,l1,l4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l4))
if aj<=0{goto n
}
b:ao= *_i32(a,uint32(l1)+136)
Fn31678(m,b,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
p=b
j=b
g:aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+104)
I=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,l4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+100)
J=int32(*_i16(a,uint32(l0)+96))
if J<0{goto o
}
q=J>>5
p:if q<=0{goto h
}
K=l0+98
c=0
f=d
g=d
k=d
h=d
q:au= *_i32(a,uint32(l4))
if 0<au{C=f
S=g
T=h
goto r
}
av= *_i32(a,uint32(l0)+100)
z=int32(*_i16(a,uint32(l0)+96))
if z<0{goto s
}
L=z>>5
t:if uint32(c)<uint32(L){goto u
}
r=65535
v:O=65535
s=r&O
A=h&O
if s==A{i=f
t=g
goto i
}
if f<=0{i=f
t=g
goto i
}
Fn33497(m,l0,l2,A,f,I,g,A,l3,p,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
i=0
t=g+1
i:if s==39{goto w
}
if k!=0{goto d
}
if 127<uint32(s){goto d
}
aF=int32(*_u8(a,uint32(s)+uint32(_consts[410])))
if aF==0{goto d
}
v=c
l=i+1
w=0
n=r
e:R=v+1
if R<q{c=R
f=l
g=t
k=w
h=n
goto q
}
C=l
S=t
T=n
r:if C<=0{goto h
}
U=T&65535
Fn33497(m,l0,l2,U,C,I,S,U,l3,p,l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
h:if j==0{goto c
}
aK= *_i32(a,uint32(j))
aL= *_i32(a,uint32(aK)+4)
m.T0[aL].(func(*base.Module,int32))(m,j)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c:m.G0=e+16
return l2
k:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(l4))=7
goto c
l:Fn33479(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
x: *_i32(a,uint32(l4))=1
goto b
n:V=float64(1.838821689216e+17)
if base.F64_gt(x,V)!=0{goto y
}
W=float64(-1.84303902528e+17)
if base.F64_lt(x,W)!=0{goto z
}
ak=Fn34592(m,x)
a=m.M
if ak!=0{goto x
}
al=int32(*_u8(a,uint32(b)+140))
D=x
y=al
j: *_f64(a,uint32(b)+128)=D
am=y&240|9
*_u8(a,uint32(b)+140)=uint8(am)
base.MemoryFill(m,b+4,int32(0),int32(120))
an=2
*_u8(a,uint32(b)+124)=uint8(an)
goto b
y:G=int32(*_u8(a,uint32(b)+140))
if G&16!=0{D=V
y=G
goto j
}
*_i32(a,uint32(l4))=1
goto b
z:H=int32(*_u8(a,uint32(b)+140))
if H&16!=0{D=W
y=H
goto j
}
*_i32(a,uint32(l4))=1
goto b
o:q=at
goto p
s:L=av
goto t
u:aw= *_i32(a,uint32(l0)+108)
if z&2!=0{goto A
}
N=aw
B:ax=int32(*_u16(a,uint32(c<<1+N)))
r=ax
goto v
A:N=K
goto B
w:u=c+1
if q<=u{goto f
}
az= *_i32(a,uint32(l0)+100)
B=int32(*_i16(a,uint32(l0)+96))
if B<0{goto C
}
P=B>>5
D:if uint32(P)<=uint32(u){goto f
}
aA= *_i32(a,uint32(l0)+108)
if B&2!=0{goto E
}
Q=aA
F:aB=int32(*_u16(a,uint32(u<<1+Q)))
if aB!=39{goto f
}
aC=39
*_u16(a,uint32(e)+12)=uint16(aC)
aD=Fn35502(m,l2,e+12,0,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
v=u
l=i
w=k
n=h
goto e
f:v=c
l=i
w=base.B2i32(k==0)
n=h
goto e
C:P=az
goto D
E:Q=K
goto F
d: *_u16(a,uint32(e)+14)=uint16(r)
aG=Fn35502(m,l2,e+14,0,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
v=c
l=i
w=k
n=h
goto e
}
func Fn33967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aF,b,w,aG,O,P,x,aH,h,i,aI,Q,aJ,R,j,aK int32
var y,z,aL,S,aM,A,aN,T,U,V,W,X,B,aO,k,l int32
var aP,Y,aQ,Z,n,aR,C,D,aS,aa,aT,E,aU,ab,ac,ad int32
var ae,F,aV,o,af,aW,ag,aX,d,e,aY,p,c,ah,aZ,ai int32
var a0,aj,a1,q,a2,ak,a3,al,f,am,a4,an,a5,g,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,ao,ap,G,bj,r int32
var s,bk,aq,bl,ar,t,bm,H,I,bn,as,bo,J,bp,at,au int32
var av,bq,br,bs,aw,bt,K,bu,bv,bw,bx,by,ax,bz,ay,az int32
var bA,bB,bC,bD,bE,bF,L,bG,bH,bI,bJ,bK,u,bL,aA,aB int32
var bM,bN,bO,aC,bP,aD,aE,bQ,bR,v,bS,bT,N int32
_,_,_,_,_,_,_,_=bu,bx,bD,bG,bJ,bM,bQ,bS
aF=m.G0
b=aF-96
m.G0=b
w= *_i32(a,uint32(l1))
aG= *_i32(a,uint32(l3))
switch aG+1{case 0:goto m
default:case 2:goto n
}
e:ae=int32(*_u16(a,uint32(l0)+4))
F=base.I32_extend16_s(ae)
if ae&17!=0{o=0
goto f
}
if F&2!=0{o=l0+6
goto f
}
aV= *_i32(a,uint32(l0)+16)
o=aV
f:af= *_i32(a,uint32(l1))
aW= *_i32(a,uint32(l0)+8)
if F<0{goto o
}
ag=F>>5
p:aX=Fn34581(m,o+af<<1,ag-af)
a=m.M
*_i32(a,uint32(l1))=(aX-o)>>1
d= *_i32(a,uint32(l1))
e=d+1
aY= *_i32(a,uint32(l0)+8)
p=int32(*_i16(a,uint32(l0)+4))
if p<0{goto q
}
c=p>>5
r:if c<=e{goto g
}
if uint32(c)<=uint32(d){goto g
}
ah=1
aZ= *_i32(a,uint32(l0)+16)
if p&2!=0{goto s
}
ai=aZ
t:a0=int32(*_u16(a,uint32(d<<(uint(ah)%32)+ai)))
if a0==91{f=ah
goto b
}
g:if c<d+5{goto c
}
if uint32(c)<=uint32(d){goto c
}
aj=0
a1= *_i32(a,uint32(l0)+16)
if p&2!=0{goto u
}
q=a1
v:a2=int32(*_u16(a,uint32(q+d<<1)))
switch a2-91{case 0:goto w
case 1:goto x
default:f=aj
}
b:am=f
y:if am!=0{goto z
}
A:N=0
h:m.G0=b+96
return N
m:W=0
X=int32(*_u16(a,uint32(l0)+4))
B=base.I32_extend16_s(X)
if X&17!=0{k=W
goto i
}
if B&2!=0{k=l0+6
goto i
}
aO= *_i32(a,uint32(l0)+16)
k=aO
i:l= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(l0)+8)
if B<0{goto B
}
Y=B>>5
C:aQ=Fn34581(m,k+l<<1,Y-l)
a=m.M
Z=aQ-k
n=Z>>1
*_i32(a,uint32(l1))=n
aR= *_i32(a,uint32(l0)+8)
C=int32(*_i16(a,uint32(l0)+4))
if C<0{goto D
}
D=C>>5
E:if D!=n{goto F
}
ac=W
ad=l
G: *_i32(a,uint32(l1))=ad
*_i32(a,uint32(l3))=base.B2i32(ac!=0)
goto e
n:O=0
P=int32(*_u16(a,uint32(l0)+4))
x=base.I32_extend16_s(P)
if P&17!=0{h=O
goto j
}
if x&2!=0{h=l0+6
goto j
}
aH= *_i32(a,uint32(l0)+16)
h=aH
j:i= *_i32(a,uint32(l1))
aI= *_i32(a,uint32(l0)+8)
if x<0{goto H
}
Q=x>>5
I:aJ=Fn34581(m,h+i<<1,Q-i)
a=m.M
R=aJ-h
j=R>>1
*_i32(a,uint32(l1))=j
aK= *_i32(a,uint32(l0)+8)
y=int32(*_i16(a,uint32(l0)+4))
if y<0{goto J
}
z=y>>5
K:if z!=j{goto L
}
U=O
V=i
M: *_i32(a,uint32(l1))=V
if U!=0{goto e
}
*_i32(a,uint32(l1))=w
N=0
goto h
H:Q=aI
goto I
J:z=aK
goto K
L:if uint32(j)<uint32(z){goto N
}
A=65535
O:aN=base.B2i32(A==40)
if A==40{goto P
}
T=i
Q:U=aN
V=T
goto M
N:aL= *_i32(a,uint32(l0)+16)
if y&2!=0{goto R
}
S=aL
S:aM=int32(*_u16(a,uint32(S+R)))
A=aM
goto O
R:S=l0+6
goto S
P:T=j+1
goto Q
B:Y=aP
goto C
D:D=aR
goto E
F:if uint32(n)<uint32(D){goto T
}
E=65535
U:aU=base.B2i32(E==40)
if E==40{goto V
}
ab=l
W:ac=aU
ad=ab
goto G
T:aS= *_i32(a,uint32(l0)+16)
if C&2!=0{goto X
}
aa=aS
Y:aT=int32(*_u16(a,uint32(aa+Z)))
E=aT
goto U
X:aa=l0+6
goto Y
V:ab=n+1
goto W
o:ag=aW
goto p
Z:bb=2
*_u16(a,uint32(b)+16)=uint16(bb)
*_i32(a,uint32(b)+12)=26254004
bc= *_i32(a,uint32(l1))
bd= *_i32(a,uint32(b)+84)
be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+12)
m.T0[bf].(func(*base.Module,int32,int32,int32,int32))(m,l0,bc,bd,b+12)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l1))=bh
bi= *_i32(a,uint32(l3))
if bi!=1{goto k
}
ao=0
ap=int32(*_u16(a,uint32(l0)+4))
G=base.I32_extend16_s(ap)
if ap&17!=0{r=ao
goto l
}
if G&2!=0{r=l0+6
goto l
}
bj= *_i32(a,uint32(l0)+16)
r=bj
l:s= *_i32(a,uint32(l1))
bk= *_i32(a,uint32(l0)+8)
if G<0{goto aa
}
aq=G>>5
ab:bl=Fn34581(m,r+s<<1,aq-s)
a=m.M
ar=bl-r
t=ar>>1
*_i32(a,uint32(l1))=t
bm= *_i32(a,uint32(l0)+8)
H=int32(*_i16(a,uint32(l0)+4))
if H<0{goto ac
}
I=H>>5
ad:if I!=t{goto ae
}
au=ao
av=s
af: *_i32(a,uint32(l1))=av
if au!=0{goto k
}
bq=Fn35414(m,g)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn33742(m,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l1))=w
v=0
d:bS=Fn35521(m,b+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
N=v
goto h
q:c=aY
goto r
s:ai=l0+6
goto t
x:if uint32(c)<=uint32(e){f=aj
goto b
}
al=int32(*_u16(a,uint32(q+e<<1)))
f=base.B2i32(al&65503==80)|base.B2i32(al==78)
goto b
c:am=0
goto y
w:if uint32(c)<=uint32(e){goto c
}
ak=1
a3=int32(*_u16(a,uint32(q+e<<(uint(ak)%32))))
if a3==58{f=ak
goto b
}
goto c
u:q=l0+6
goto v
z: *_i32(a,uint32(b)+88)= -1
a4= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+84)=a4
*_i32(a,uint32(b)+80)=25935596
*_i32(a,uint32(b)+76)=0
an=Fn34278(m,152)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if an!=0{goto ag
}
ah: *_i32(a,uint32(l1))=w
goto A
a:return 0
ag:g=Fn35476(m,an,l0,b+80,0,b+76)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+76)
if a7<=0{goto Z
}
a8=Fn35414(m,g)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn33742(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto ah
k:if l4==0{v=g
goto d
}
aw= *_i32(a,uint32(l3))
if l2==0{goto ai
}
if aw==0{goto aj
}
ak:u=0
bL= *_i32(a,uint32(b)+20)
aA=int32(*_i16(a,uint32(b)+16))
if aA<u{goto al
}
aB=aA>>5
am:bM=Fn35558(m,l4,u,u,b+12,u,aB)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(b)+20)
aC=int32(*_i16(a,uint32(b)+16))
bP=59
*_u16(a,uint32(b)+94)=uint16(bP)
if aC<0{goto an
}
aD=aC>>5
ao:aE=0
bQ=Fn35518(m,l4,aD,aE,b+94,aE,1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
v=g
goto d
aa:aq=bk
goto ab
ac:I=bm
goto ad
ae:if uint32(t)<uint32(I){goto ap
}
J=65535
aq:bp=base.B2i32(J==41)
if J==41{goto ar
}
at=s
as:au=bp
av=at
goto af
ap:bn= *_i32(a,uint32(l0)+16)
if H&2!=0{goto at
}
as=bn
au:bo=int32(*_u16(a,uint32(as+ar)))
J=bo
goto aq
at:as=l0+6
goto au
ar:at=t+1
goto as
ai:if aw==1{goto av
}
aw:ax=0
bz= *_i32(a,uint32(b)+20)
ay=int32(*_i16(a,uint32(b)+16))
if ay<ax{goto ax
}
az=ay>>5
ay:bA=Fn35560(m,l4,b+12,ax,az)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=59
*_u16(a,uint32(b)+94)=uint16(bC)
bD=Fn35502(m,bA,b+94,0,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
v=g
goto d
av:bt=40
*_u16(a,uint32(b)+94)=uint16(bt)
K=0
bu=Fn35518(m,b+12,K,K,b+94,K,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=41
*_u16(a,uint32(b)+94)=uint16(bw)
bx=Fn35502(m,b+12,b+94,0,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto aw
ax:az=bz
goto ay
aj:bF=40
*_u16(a,uint32(b)+94)=uint16(bF)
L=0
bG=Fn35518(m,b+12,L,L,b+94,L,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=41
*_u16(a,uint32(b)+94)=uint16(bI)
bJ=Fn35502(m,b+12,b+94,0,1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto ak
al:aB=bL
goto am
an:aD=bO
goto ao
}
func Fn34729(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,aF,b,e,i,x,X,Y,y,aG,aH,aI,aJ,aK,aL,c int32
var Z,aM,aa,z,aN,aO,aP,aQ,aR,d,ab,A,r,ac,f,ad int32
var s,aS,aT,B,aU,aV,ae,aW,aX,af,aY,aZ,ag,C,ah,ai int32
var D,E,aj,a0,a1,ak,al,F,t,am,g,an,u,a2,a3,G int32
var a4,a5,ao,a6,a7,ap,a8,a9,aq,H,ar,as,I,J,at,ba int32
var bb,au,av,bc,bd,v,be,bf,K,L,j,k,h,aw,N,bg int32
var O,ax,ay,w,P,bh,bi,az,l,n,Q,o,p,q,R,S int32
var bj,bk,aA,aB,T,U,V,bl,bm,aC,aD,aE,bn,bo,bp,bq int32
var br,bs,bt,bu int32
W=0
aF=m.G0
b=aF-160
m.G0=b
e= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(b)+92)=uint8(W)
x=16
*_i32(a,uint32(b)+88)=x
X=b+96
*_i32(a,uint32(b)+84)=X
*_u8(a,uint32(b)+16)=uint8(W)
*_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+8)=b+20
Y=i<<2
if 17<=i{goto g
}
c=X
Z=x
h:if e<=Z{goto i
}
if e<=0{goto b
}
aa=e<<2
z=Fn34278(m,aa)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if z==0{goto b
}
aO=int32(*_u8(a,uint32(b)+16))
if aO!=0{goto j
}
k:aR=1
*_u8(a,uint32(b)+16)=uint8(aR)
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=z
d=z
ab=aa
l:A=0
r= *_i32(a,uint32(l1)+4)
if r<=A{goto d
}
ac=r&3
if 4<=uint32(r){goto m
}
ah=c
ai=A
n:D=ah
E=ai<<2
aj=ac
o:a0= *_i32(a,uint32(l1)+12)
a1= *_i32(a,uint32(a0+E))
*_i32(a,uint32(D))=a1
ak=4
al=aj-1
if al!=0{D=D+ak
E=E+ak
aj=al
goto o
}
d:F=0
t= *_i32(a,uint32(l2)+4)
if t<=F{goto e
}
am=t&3
if 4<=uint32(t){goto p
}
ar=d
as=F
q:I=ar
J=as<<2
at=am
r:ba= *_i32(a,uint32(l2)+12)
bb= *_i32(a,uint32(ba+J))
*_i32(a,uint32(I))=bb
au=4
av=at-1
if av!=0{I=I+au
J=J+au
at=av
goto r
}
e:bc= *_i32(a,uint32(l0)+8)
Fn35877(m,l1,i+e,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
v=0
be= *_i32(a,uint32(l0)+8)
bf= *_i32(a,uint32(be))
if v<bf{goto b
}
K=c+Y
L=d+ab
if e<=0{o=v
p=d
q=c
goto c
}
if i<=0{o=v
p=d
q=c
goto c
}
j=v
k=d
h=c
s:aw= *_i32(a,uint32(h))
N= *_i32(a,uint32(k))
if aw==N{goto t
}
O= *_i32(a,uint32(h))
ax=16
ay= -16711936
w=8
P= *_i32(a,uint32(k))
if uint32(int32(uint32((O^base.I32_rotr(O,ax))&ay)>>(uint(w)%32))^base.I32_rotr(O,w))<uint32(int32(uint32((P^base.I32_rotr(P,ax))&ay)>>(uint(w)%32))^base.I32_rotr(P,w)){goto u
}
Fn35881(m,l1,N,j)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
az=h
v:l=k+4
n=az
w:Q=j+1
if uint32(L)<=uint32(l){o=Q
p=l
q=n
goto c
}
if uint32(n)<uint32(K){j=Q
k=l
h=n
goto s
}
o=Q
p=l
q=n
c:if uint32(q)<uint32(K){goto x
}
T=o
y:if uint32(p)<uint32(L){goto z
}
aE=T
A:bn= *_i32(a,uint32(l0)+8)
Fn35877(m,l1,aE,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b:bp=int32(*_u8(a,uint32(b)+16))
if bp!=0{goto B
}
C:bs=int32(*_u8(a,uint32(b)+92))
if bs!=0{goto D
}
f:m.G0=b+160
return
g:y=Fn34278(m,Y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if y==0{goto b
}
aH=int32(*_u8(a,uint32(b)+92))
if aH!=0{goto E
}
F:aK=1
*_u8(a,uint32(b)+92)=uint8(aK)
*_i32(a,uint32(b)+88)=i
*_i32(a,uint32(b)+84)=y
aL= *_i32(a,uint32(b)+12)
c=y
Z=aL
goto h
a:return
E:aI= *_i32(a,uint32(b)+84)
Fn34280(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto F
i:aM= *_i32(a,uint32(b)+8)
d=aM
ab=e<<2
goto l
j:aP= *_i32(a,uint32(b)+8)
Fn34280(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto k
m:f=0
ad=A
G:s=c+f
aS= *_i32(a,uint32(l1)+12)
aT= *_i32(a,uint32(aS+f))
*_i32(a,uint32(s))=aT
B=4
aU= *_i32(a,uint32(l1)+12)
aV= *_i32(a,uint32(aU+f+B))
*_i32(a,uint32(s+B))=aV
ae=8
aW= *_i32(a,uint32(l1)+12)
aX= *_i32(a,uint32(aW+f+ae))
*_i32(a,uint32(s+ae))=aX
af=12
aY= *_i32(a,uint32(l1)+12)
aZ= *_i32(a,uint32(aY+f+af))
*_i32(a,uint32(s+af))=aZ
ag=f+16
C=ad+B
if r&2147483644!=C{f=ag
ad=C
goto G
}
if ac==0{goto d
}
ah=c+ag
ai=C
goto n
p:g=0
an=F
H:u=d+g
a2= *_i32(a,uint32(l2)+12)
a3= *_i32(a,uint32(a2+g))
*_i32(a,uint32(u))=a3
G=4
a4= *_i32(a,uint32(l2)+12)
a5= *_i32(a,uint32(a4+g+G))
*_i32(a,uint32(u+G))=a5
ao=8
a6= *_i32(a,uint32(l2)+12)
a7= *_i32(a,uint32(a6+g+ao))
*_i32(a,uint32(u+ao))=a7
ap=12
a8= *_i32(a,uint32(l2)+12)
a9= *_i32(a,uint32(a8+g+ap))
*_i32(a,uint32(u+ap))=a9
aq=g+16
H=an+G
if t&2147483644!=H{g=aq
an=H
goto H
}
if am==0{goto e
}
ar=d+aq
as=H
goto q
t:Fn35881(m,l1,N,j)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
az=h+4
goto v
u:Fn35881(m,l1,aw,j)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
l=k
n=h+4
goto w
x:R=o
S=q
I:bj= *_i32(a,uint32(S))
Fn35881(m,l1,bj,R)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aA=R+1
aB=S+4
if uint32(aB)<uint32(K){R=aA
S=aB
goto I
}
T=aA
goto y
z:U=T
V=p
J:bl= *_i32(a,uint32(V))
Fn35881(m,l1,bl,U)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
aC=U+1
aD=V+4
if uint32(aD)<uint32(L){U=aC
V=aD
goto J
}
aE=aC
goto A
B:bq= *_i32(a,uint32(b)+8)
Fn34280(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto C
D:bt= *_i32(a,uint32(b)+84)
Fn34280(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto f
goto f
}
func Fn35045(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,e,d,f int32
var aa,g,ab,ac int32
var ad,ae,af int64
h=m.G0
b=h-256
m.G0=b
c=Fn34278(m,84)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+8)=c
if c!=0{goto d
}
*_i32(a,uint32(l2))=7
b:m.G0=b+256
return
a:return
d: *_i32(a,uint32(c))=0
j= *(*int32)(unsafe.Add(a,_consts[411]))
*_i32(a,uint32(b)+24)=j
ad= *(*int64)(unsafe.Add(a,_consts[412]))
*_i64(a,uint32(b)+16)=ad
ae= *(*int64)(unsafe.Add(a,_consts[413]))
*_i64(a,uint32(b)+8)=ae
af= *(*int64)(unsafe.Add(a,_consts[414]))
*_i64(a,uint32(b))=af
k=Fn35033(m,9417536,b+32,b,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+4)=k
n=Fn35033(m,9403639,b+32,b,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+8)=n
p=Fn35033(m,9397388,b+32,b,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+12)=p
r=Fn35033(m,9418759,b+32,b,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=r
t=Fn35033(m,9404458,b+32,b,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+20)=t
v=Fn35033(m,9399126,b+32,b,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+24)=v
x=Fn35033(m,9389335,b+32,b,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+28)=x
z=Fn35033(m,9384813,b+32,b,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+32)=z
B=Fn35033(m,9374366,b+32,b,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(c)+36)=B
D=Fn35033(m,9371473,b+32,b,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+40)=D
F=Fn35033(m,8527448,b+32,b,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+44)=F
H=Fn35033(m,9385561,b+32,b,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+48)=H
J=Fn35033(m,9385543,b+32,b,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(c)+52)=J
L=Fn35033(m,9385597,b+32,b,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+56)=L
O=Fn35033(m,9385579,b+32,b,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+60)=O
Q=Fn35033(m,9385615,b+32,b,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+64)=Q
S=Fn35033(m,9432014,b+32,b,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(c)+68)=S
U=Fn35033(m,9367417,b+32,b,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+72)=U
W=Fn35033(m,9367434,b+32,b,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+76)=W
Y= *_i32(a,uint32(l2))
if Y<=0{goto e
}
f:e= *_i32(a,uint32(l0)+8)
if e==0{goto b
}
d=0
g:f= *_i32(a,uint32(e+d))
if f!=0{goto h
}
c:g=d+4
if g!=80{d=g
goto g
}
ab= *_i32(a,uint32(l0)+8)
Fn34280(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto b
i: *_i32(a,uint32(c)+80)=0
goto b
e:Z=int32(*_u8(a,uint32(l1)+8))
if Z==0{goto i
}
goto f
h:Fn35031(m,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
goto c
}
func Fn35059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,s,t,u,v,h,j,H,I,aa,w,x,ab,J,y,K int32
var o,p,k,L,z,ac,N,ad,A,O,b,d,e,i,P,l int32
var Q,R,ae,B,C,af,S,D,T,q,r,n,U,E,ag,V int32
var ah,F,W,c,f,g,X,Y,Z int32
G=0
s=l0
t=l1
u=G
v=G
m:h=s+1
j=int32(*_i8(a,uint32(s)))
if j==0{goto n
}
if j<0{goto c
}
H=1
I=int32(*_u8(a,uint32(j)+uint32(_consts[415])))
switch I{case 0:goto c
case 1:goto o
case 2:b=j
d=h
e=H
goto a
default:}
b=I
d=h
e=0
a:i=t+1
P=0
l=int32(*_i8(a,uint32(t)))
if l==P{goto p
}
if l<0{goto d
}
Q=1
R=int32(*_u8(a,uint32(l)+uint32(_consts[415])))
switch R{case 0:goto d
case 1:goto q
case 2:c=l
f=i
g=Q
goto b
default:}
c=R
f=i
g=0
b:if(c|b)&255!=0{goto r
}
Z=P
s:return Z
n:b=0
d=h
e=u
goto a
e:b=p
d=k
e=o
goto a
t:b=p
d=k
e=1
goto a
f:K=s+2
o=0
if y&255==o{goto u
}
p=y
k=K
v:if base.I32_extend8_s(p)<0{goto g
}
L=int32(*_u8(a,uint32(p&255)+uint32(_consts[415])))
switch L{case 0:goto g
case 1:goto w
case 2:goto t
default:b=L
d=k
e=o
goto a
}
o:if u&255!=0{b=j
d=h
e=H
goto a
}
w=0
x=int32(*_i8(a,uint32(h)))
if x<w{b=j
d=h
e=w
goto a
}
ab=int32(*_u8(a,uint32(x)+uint32(_consts[415])))
J=1
if uint32(J)<uint32((ab-J)&255){b=j
d=h
e=w
goto a
}
y=x
goto f
c:aa=int32(*_u8(a,uint32(h)))
y=aa
goto f
u:b=0
d=K
e=o
goto a
x:b=0
d=O
e=o
goto a
h:O=k+1
if A&255!=0{p=A
k=O
goto v
}
goto x
g:ad=int32(*_u8(a,uint32(k)))
A=ad
goto h
w:z=int32(*_i8(a,uint32(k)))
if z<0{goto e
}
ac=int32(*_u8(a,uint32(z)+uint32(_consts[415])))
N=1
if uint32(N)<uint32((ac-N)&255){goto e
}
A=z
goto h
p:c=0
f=i
g=v
goto b
i:c=r
f=n
g=q
goto b
y:c=r
f=n
g=1
goto b
j:T=t+2
q=0
if D&255==q{goto z
}
r=D
n=T
A:if base.I32_extend8_s(r)<0{goto k
}
U=int32(*_u8(a,uint32(r&255)+uint32(_consts[415])))
switch U{case 0:goto k
case 1:goto B
case 2:goto y
default:c=U
f=n
g=q
goto b
}
q:if v&255!=0{c=l
f=i
g=Q
goto b
}
B=0
C=int32(*_i8(a,uint32(i)))
if C<B{c=l
f=i
g=B
goto b
}
af=int32(*_u8(a,uint32(C)+uint32(_consts[415])))
S=1
if uint32(S)<uint32((af-S)&255){c=l
f=i
g=B
goto b
}
D=C
goto j
d:ae=int32(*_u8(a,uint32(i)))
D=ae
goto j
z:c=0
f=T
g=q
goto b
C:c=0
f=W
g=q
goto b
l:W=n+1
if F&255!=0{r=F
n=W
goto A
}
goto C
k:ah=int32(*_u8(a,uint32(n)))
F=ah
goto l
B:E=int32(*_i8(a,uint32(n)))
if E<0{goto i
}
ag=int32(*_u8(a,uint32(E)+uint32(_consts[415])))
V=1
if uint32(V)<uint32((ag-V)&255){goto i
}
F=E
goto l
r:X=255
Y=b&X-c&X
if Y==0{s=d
t=f
u=e
v=g
goto m
}
Z=Y
goto s
}
func Fn35830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,s,F,t,n,G,u,o,H,v,w,f,g,x,k,p int32
var I,q,J,y,h,j,z,A,B,r,K,C,L,D,c,i int32
var N,l,E,d,e int32
a= *(*int32)(unsafe.Add(b,uint32(l1)))
if 244<l3{c=a
goto a
}
if l2==a{c=a
goto a
}
if 240<=l3{goto f
}
if 224<=l3{goto g
}
if l3<194{c=a
goto a
}
L=int32(*(*uint8)(unsafe.Add(b,uint32(l0+a))))
D=(L^ -128)&255
if 63<uint32(D){c=a
goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=a+1
return l3<<6+D-12288
b: *(*int32)(unsafe.Add(b,uint32(l1)))=e
return d
d:if l4== -3{goto h
}
E= -1
i:d=E
e=l
goto b
c:N= *(*int32)(unsafe.Add(b,uint32((i-a)<<2)+uint32(_consts[416])))
*(*int32)(unsafe.Add(b,uint32(l1)))=i
return N
a:if l4<0{l=c
goto d
}
i=c
goto c
f:s=int32(*(*uint8)(unsafe.Add(b,uint32(l0+a))))
F=int32(*(*uint8)(unsafe.Add(b,uint32(int32(uint32(s)>>4))+uint32(_consts[417]))))
t=l3&7
if int32(uint32(F)>>(uint(t)%32))&1==0{c=a
goto a
}
n=a+1
if l2==n{goto j
}
G=int32(*(*uint8)(unsafe.Add(b,uint32(l0+n))))
u=G^128
if 63<uint32(u){c=n
goto a
}
o=a+2
if l2==o{c=l2
goto a
}
H=int32(*(*uint8)(unsafe.Add(b,uint32(o+l0))))
v=(H^ -128)&255
if 63<uint32(v){c=o
goto a
}
w=s<<12&258048|t<<18
f=u<<6|v|w
g=a+3
if l4<=0{d=f
e=g
goto b
}
if uint32(f)<64976{d=f
e=g
goto b
}
if uint32(f)<65008{i=g
goto c
}
x=65534
if f&x!=x{d=f
e=g
goto b
}
if uint32(w)<1114112{i=g
goto c
}
d=f
e=g
goto b
j:c=l2
goto a
e:l=a
goto d
g:k=l3&15
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0+a))))
if l4!= -2{goto k
}
A=p^ -128
B=A&255
if 63<uint32(B){goto e
}
if base.B2i32(k==0)&base.B2i32(uint32(A&255)<32)!=0{goto e
}
r=a+1
if r==l2{l=l2
goto d
}
K=int32(*(*uint8)(unsafe.Add(b,uint32(r+l0))))
C=(K^ -128)&255
if 63<uint32(C){l=r
goto d
}
*(*int32)(unsafe.Add(b,uint32(l1)))=a+2
return B<<6|k<<12|C
k:I=int32(*(*uint8)(unsafe.Add(b,uint32(k)+uint32(_consts[418]))))
if int32(uint32(I)>>(uint(int32(uint32(p)>>5))%32))&1==0{c=a
goto a
}
q=a+1
if q==l2{c=l2
goto a
}
J=int32(*(*uint8)(unsafe.Add(b,uint32(q+l0))))
y=(J^ -128)&255
if 63<uint32(y){c=q
goto a
}
h=p<<6&4032|k<<12|y
j=a+2
if l4<=0{d=h
e=j
goto b
}
if uint32(h)<64976{d=h
e=j
goto b
}
if uint32(h)<65008{i=j
goto c
}
z=65534
if h&z==z{i=j
goto c
}
d=h
e=j
goto b
h:E=65533
goto i
}
func Fn36894(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,aj,K,ak,L,al,am,an,ao,ap,aq,ar,as,at,au,r int32
var s,f,g,h,i,N,t,O,P,Q,R,u,S,T,U,V int32
var b,j,c,v,d,W,k,w,X,e,x,l,y,n,z,A int32
var Y,Z,B,aa,C,D,o,E,ab,ac,F,p,q,ad,ae,G int32
var H,I,af,ag,ah,ai int32
J=12
aj= *_i32(a,uint32(l1+J))
K=8
ak= *_i32(a,uint32(l1+K))
L=4
al= *_i32(a,uint32(l1+L))
am= *_i32(a,uint32(l2+28))
an= *_i32(a,uint32(l2+24))
ao= *_i32(a,uint32(l2+20))
ap= *_i32(a,uint32(l2+16))
aq= *_i32(a,uint32(l2+J))
ar= *_i32(a,uint32(l2+K))
as= *_i32(a,uint32(l2+L))
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(l2))
r=at
s=au
f=1797285236
g=2036477234
h=857760878
i=1634760805
N=al
t=ap
O=ak
P=aq
Q=ar
R=as
u=ao
S=aj
T=an
U=am
V=22
for{b=7
j=base.I32_rotl(i+u,b)^P
c=9
v=base.I32_rotl(j+i,c)^O
d=13
W=base.I32_rotl(v+j,d)^u
k=base.I32_rotl(f+t,b)^Q
w=base.I32_rotl(k+f,c)^N
X=base.I32_rotl(w+k,d)^t
e=18
x=base.I32_rotl(X+w,e)^f
l=U^base.I32_rotl(r+g,b)
y=W^base.I32_rotl(x+l,b)
n=S^base.I32_rotl(s+h,b)
z=T^base.I32_rotl(n+h,c)
A=base.I32_rotl(y+x,c)^z
Y=base.I32_rotl(A+y,d)^l
Z=base.I32_rotl(Y+A,e)^x
B=base.I32_rotl(g+l,c)^R
aa=base.I32_rotl(l+B,d)^r
C=base.I32_rotl(aa+B,e)^g
D=base.I32_rotl(C+n,b)^X
o=base.I32_rotl(D+C,c)^v
E=base.I32_rotl(o+D,d)^n
ab=base.I32_rotl(E+o,e)^C
ac=base.I32_rotl(n+z,d)^s
F=base.I32_rotl(z+ac,e)^h
p=base.I32_rotl(F+j,b)^aa
q=base.I32_rotl(p+F,c)^w
ad=base.I32_rotl(q+p,d)^j
ae=base.I32_rotl(ad+q,e)^F
G=base.I32_rotl(v+W,e)^i
H=base.I32_rotl(G+k,b)^ac
I=base.I32_rotl(H+G,c)^B
af=base.I32_rotl(I+H,d)^k
ag=base.I32_rotl(af+I,e)^G
ah=2
ai=V-ah
if uint32(ah)<uint32(ai){r=p
s=H
f=Z
g=ab
h=ae
i=ag
N=q
t=D
O=o
P=ad
Q=af
R=I
u=y
S=E
T=A
U=Y
V=ai
continue
}
break
break
}
*_i32(a,uint32(l0))=ag
*_i32(a,uint32(l0+28))=E
*_i32(a,uint32(l0+24))=o
*_i32(a,uint32(l0+20))=q
*_i32(a,uint32(l0+16))=p
*_i32(a,uint32(l0+12))=Z
*_i32(a,uint32(l0+8))=ab
*_i32(a,uint32(l0+4))=ae
return
}
func Fn36951(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var S,r,T,U,V,W,X,s,t,u,v,k,c,w,x,y int32
var z,A,Y,b,Z,B,aa,ab,ac,C,D,E,F,G,H int32
var I,p,l,J,q,n,d,K,e,f,g,h,i,L,j,o int64
var N,O,P,Q,R int64
S=int32(*_u8(a,uint32(l0+80)))
if S!=0{r=0
}else{r=16777216
}
T= *_i32(a,uint32(l0+36))
U= *_i32(a,uint32(l0+32))
V= *_i32(a,uint32(l0+28))
W= *_i32(a,uint32(l0+24))
X= *_i32(a,uint32(l0+20))
s= *_i32(a,uint32(l0+16))
t= *_i32(a,uint32(l0+12))
I=base.I64_extend_i32_u(t)
u= *_i32(a,uint32(l0+8))
p=base.I64_extend_i32_u(u)
v= *_i32(a,uint32(l0+4))
l=base.I64_extend_i32_u(v)
k=5
J=base.I64_extend_i32_u(u*k)
q=base.I64_extend_i32_u(t*k)
n=base.I64_extend_i32_u(s*k)
d=int64(*_u32(a,uint32(l0)))
c=l1
K=l2
w=X
x=T
y=U
z=V
A=W
for{Y= *_i32(a,uint32(c+3))
b=67108863
e=base.I64_extend_i32_u(int32(uint32(Y)>>2)&b+A)
Z= *_i32(a,uint32(c))
f=base.I64_extend_i32_u(Z&b+w)
B=6
aa= *_i32(a,uint32(c+B))
g=base.I64_extend_i32_u(int32(uint32(aa)>>4)&b+z)
ab= *_i32(a,uint32(c+9))
h=base.I64_extend_i32_u(int32(uint32(ab)>>(uint(B)%32))+y)
ac= *_i32(a,uint32(c+12))
i=base.I64_extend_i32_u(x+r+int32(uint32(ac)>>8))
L=e*n+f*d+g*q+h*J+i*base.I64_extend_i32_u(v*k)
j=26
o=4294967295
N=e*d+f*l+g*n+h*q+i*J+int64(uint64(L)>>(uint(j)%64))&o
O=e*l+f*p+g*d+h*n+i*q+int64(uint64(N)>>(uint(j)%64))&o
P=e*p+f*I+g*l+h*d+i*n+int64(uint64(O)>>(uint(j)%64))&o
Q=e*I+f*base.I64_extend_i32_u(s)+g*p+h*l+i*d+int64(uint64(P)>>(uint(j)%64))&o
C=base.I32_wrap_i64(int64(uint64(Q)>>(uint(j)%64)))*5+base.I32_wrap_i64(L)&b
D=int32(uint32(C)>>26)+base.I32_wrap_i64(N)&b
E=base.I32_wrap_i64(O)&b
F=base.I32_wrap_i64(P)&b
G=base.I32_wrap_i64(Q)&b
H=C&b
R=K-16
if 15<uint64(R){c=c+16
K=R
w=H
x=G
y=F
z=E
A=D
continue
}
break
break
}
*_i32(a,uint32(l0+36))=G
*_i32(a,uint32(l0+32))=F
*_i32(a,uint32(l0+28))=E
*_i32(a,uint32(l0+24))=D
*_i32(a,uint32(l0+20))=H
return
}
func Fn37049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,ae,c,af,ag,ah,ai,aj,C,D,ak,E,al,F,am,G int32
var an,H,ao,I,l,J,f,K,ap,L,aq,N,ar,O,as,P int32
var at,Q,n,R,g,au,S,av,r,o,T,aw,ax,ay,az,U int32
var aA,p,v,h,w,e,x,y,V,W,z,s,X,Y,aB,Z int32
var aa,ab,aC,i,A,B,aD,aE,aF,aG,j,t,ac,aH,q,k int32
var aI,u,aJ,aK,aL,ad,aM,b int32
d=0
ae=m.G0
c=ae-48
m.G0=c
if l4!=0{goto h
}
i:ag=int32(*_u8(a,uint32(l3)))
if ag!=36{b=d
goto a
}
ah=int32(*_u8(a,uint32(l3+1)))
if ah!=55{b=d
goto a
}
ai=int32(*_u8(a,uint32(l3+2)))
if ai!=36{b=d
goto a
}
aj=int32(*_u8(a,uint32(l3+3)))
C=Fn37982(m,8391206,aj,65)
a=m.M
if C==0{b=d
goto a
}
D=c+12
ak=int32(*_u8(a,uint32(l3+4)))
E=Fn37982(m,8391206,ak,65)
a=m.M
if E==0{goto b
}
al=int32(*_u8(a,uint32(l3+5)))
F=Fn37982(m,8391206,al,65)
a=m.M
if F==0{goto b
}
am=int32(*_u8(a,uint32(l3+6)))
G=Fn37982(m,8391206,am,65)
a=m.M
if G==0{goto b
}
an=int32(*_u8(a,uint32(l3+7)))
H=Fn37982(m,8391206,an,65)
a=m.M
if H==0{goto b
}
ao=int32(*_u8(a,uint32(l3+8)))
I=Fn37982(m,8391206,ao,65)
a=m.M
if I==0{goto b
}
l=8391206
*_i32(a,uint32(D))=(I-l)<<24|(E-l|(F-l)<<6|(G-l)<<12|(H-l)<<18)
f=l3+9
j:if f==0{b=d
goto a
}
K=c+8
ap=int32(*_u8(a,uint32(f)))
L=Fn37982(m,8391206,ap,65)
a=m.M
if L==0{goto c
}
aq=int32(*_u8(a,uint32(f+1)))
N=Fn37982(m,8391206,aq,65)
a=m.M
if N==0{goto c
}
ar=int32(*_u8(a,uint32(f+2)))
O=Fn37982(m,8391206,ar,65)
a=m.M
if O==0{goto c
}
as=int32(*_u8(a,uint32(f+3)))
P=Fn37982(m,8391206,as,65)
a=m.M
if P==0{goto c
}
at=int32(*_u8(a,uint32(f+4)))
Q=Fn37982(m,8391206,at,65)
a=m.M
if Q==0{goto c
}
n=8391206
*_i32(a,uint32(K))=(Q-n)<<24|(L-n|(N-n)<<6|(O-n)<<12|(P-n)<<18)
g=f+5
k:if g==0{b=d
goto a
}
au=Fn37997(m,g)
a=m.M
S=Fn37984(m,g,36,au+1)
a=m.M
if S!=0{goto l
}
av=Fn37997(m,g)
a=m.M
r=av
m:if l4==0{b=d
goto a
}
o=r+(g-l3)
T=o+45
if 102<uint32(T){b=d
goto a
}
if uint32(T)<uint32(r){b=d
goto a
}
aw= *_i32(a,uint32(c)+12)
ax= *_i32(a,uint32(c)+8)
ay=Fn37055(m,l0,l1,l2,g,r,int64(1)<<(uint(base.I64_extend_i32_u(C-8391206))%64),aw,ax,c+16,32)
a=m.M
az=m.ExcPending
if az!=0{goto n
}
if ay!=0{b=d
goto a
}
if o!=0{goto o
}
p:U=l4+o
aA=36
*_u8(a,uint32(U))=uint8(aA)
v=0
w=o^ -1+102
x=U+1
p=v
h=w
e=x
q:y=p+1
V=2
W=p^31
if uint32(V)<=uint32(W){goto r
}
z=W
s:s=y+z
X=int32(*_u8(a,uint32(c+16+p)))
Y=0
if z==Y{i=X
A=Y
goto e
}
aB=int32(*_u8(a,uint32(c+16+y)))
Z=aB<<8|X
aa=p+2
if s==aa{i=Z
A=0
goto e
}
ab=16
aC=int32(*_u8(a,uint32(c+ab+aa)))
i=aC<<(uint(ab)%32)|Z
A=1
e:B=0
if h==B{goto d
}
aD=int32(*_u8(a,uint32(i&63)+uint32(_consts[419])))
*_u8(a,uint32(e))=uint8(aD)
if h==1{goto d
}
aE=int32(*_u8(a,uint32(int32(uint32(i)>>6)&63)+uint32(_consts[419])))
*_u8(a,uint32(e+1))=uint8(aE)
if s==y{j=e+2
goto f
}
if h==2{goto d
}
aF=int32(*_u8(a,uint32(int32(uint32(i)>>12)&63)+uint32(_consts[419])))
*_u8(a,uint32(e+2))=uint8(aF)
if A==0{j=e+3
goto f
}
if h==3{goto d
}
aG=int32(*_u8(a,uint32(int32(uint32(i)>>18))+uint32(_consts[419])))
*_u8(a,uint32(e+3))=uint8(aG)
j=e+4
f:if j==0{goto d
}
if 31<uint32(s){t=j
goto g
}
v=s
w=h+e-j
x=j
p=v
h=w
e=x
goto q
h:Fn37028(m,l4,102)
a=m.M
af=m.ExcPending
if af==0{goto i
}
n:return 0
a:m.G0=c+48
return b
b:J=0
*_i32(a,uint32(D))=J
f=J
goto j
c:R=0
*_i32(a,uint32(K))=R
g=R
goto k
l:r=S-g
goto m
o:base.MemoryCopy(m,l4,l3,o)
goto p
g:ac=16
aH=m.G0
q=aH-ac
*_i32(a,uint32(q)+12)=c+ac
k=0
t:aI= *_i32(a,uint32(q)+12)
u=0
*_u8(a,uint32(aI+k))=uint8(u)
aJ= *_i32(a,uint32(q)+12)
*_u8(a,uint32(aJ+k+1))=uint8(u)
aK= *_i32(a,uint32(q)+12)
*_u8(a,uint32(aK+k+2))=uint8(u)
aL= *_i32(a,uint32(q)+12)
*_u8(a,uint32(aL+k+3))=uint8(u)
ad=k+4
if 32!=ad{k=ad
goto t
}
if t==0{b=B
goto a
}
if uint32(l4+102)<=uint32(t){b=B
goto a
}
aM=0
*_u8(a,uint32(t))=uint8(aM)
b=l4
goto a
u:t=0
goto g
r:z=V
goto s
d:goto u
}
func Fn37559(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,ay,h,w,az,H,aA,i,aB,aC,c,aD,aE,I,J int32
var aF,x,K,y,j,z,L,N,A,O,e,B,k,l,n,o int32
var P,Q,f,R,b,S,T,U,g,V,C,p,aG,aH,W,X int32
var d,aI,aJ,D,Y,Z,aa,ab,ac,q,r,ad,ae,af,ag,ah int32
var s,t,ai,aK,aL,aM,aj,ak,aN,al,aO,am,aP,aQ,E,aR int32
var aS,u,an,ao,ap,aq,ar,aT,aU,aV,v,as,at,au,av,aw int32
var aW,aX,ax int32
F=l1
e:G= *_i32(a,uint32(l0)+72)
ay= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+20)
w=ay-h
if uint32(G)<=uint32(w){i=G
goto b
}
if 2<=uint32(w){goto f
}
g:H=1
*_i32(a,uint32(l0)+20)=h+H
aA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aA+H
c:ax=F-1
if ax!=0{F=ax
goto e
}
return
b:aB= *_i32(a,uint32(l0)+48)
aC= *_i32(a,uint32(l0))
c=aC+h
aD=int32(*_u8(a,uint32(c)+1))
aE=int32(*_u8(a,uint32(c)))
I=aB+aD<<10+aE<<2
J= *_i32(a,uint32(I))
aF= *_i32(a,uint32(l0)+16)
x=aF+h
*_i32(a,uint32(I))=x
K= *_i32(a,uint32(l0)+52)
y= *_i32(a,uint32(l0)+56)
j=K+y<<3
z=j+4
L= *_i32(a,uint32(l0)+68)
if L==0{s=j
t=z
goto a
}
N=x-J
A= *_i32(a,uint32(l0)+60)
if uint32(A)<=uint32(N){s=j
t=z
goto a
}
O=0
e=N
B=J
k=j
l=z
n=O
o=O
P=L
h:if uint32(y)<uint32(e){goto i
}
Q=0
j:f=K+(y-e+Q)<<3
R=c-e
if uint32(o)<uint32(n){goto k
}
b=n
l:S=int32(*_u8(a,uint32(R+b)))
T=int32(*_u8(a,uint32(b+c)))
if S!=T{goto m
}
U=b+1
if uint32(U)<uint32(i){goto n
}
g=U
o:if b==g-1{d=g
goto d
}
V=0
C=b^ -1
p=b+(c+1)
p:aG=int32(*_u8(a,uint32(p+(V-e))))
aH=int32(*_u8(a,uint32(p)))
if aG==aH{goto q
}
d=0-C
d:if d==i{goto r
}
aI=int32(*_u8(a,uint32(d+c)))
aJ=int32(*_u8(a,uint32(d+R)))
D=d
Y=aJ
Z=aI
s:aa=255
if uint32(Y&aa)<uint32(Z&aa){goto t
}
*_i32(a,uint32(l))=B
ac=f
q=k
r=f
ad=n
ae=D
u:af=P-1
if af==0{s=q
t=r
goto a
}
ag= *_i32(a,uint32(ac))
ah=x-ag
if uint32(ah)<uint32(A){e=ah
B=ag
k=q
l=r
n=ad
o=ae
P=af
goto h
}
s=q
t=r
a:ai=0
*_i32(a,uint32(t))=ai
*_i32(a,uint32(s))=ai
v:aM= *_i32(a,uint32(l0)+20)
aj=1
ak=aM+aj
*_i32(a,uint32(l0)+20)=ak
aN= *_i32(a,uint32(l0)+56)
al=aN+aj
aO= *_i32(a,uint32(l0)+60)
if al!=aO{goto w
}
am=0
x: *_i32(a,uint32(l0)+56)=am
aP= *_i32(a,uint32(l0)+16)
if aP+ak!= -1{goto c
}
aQ= *_i32(a,uint32(l0)+60)
E=aQ^ -1
aR= *_i32(a,uint32(l0)+84)
if aR!=0{goto y
}
z:aU= *_i32(a,uint32(l0)+88)
if aU!=0{goto A
}
B:aX= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aX-E
goto c
f:az= *_i32(a,uint32(l0)+80)
if az!=1{i=w
goto b
}
goto g
r:aK= *_i32(a,uint32(f))
*_i32(a,uint32(k))=aK
aL= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l))=aL
goto v
i:Q=A
goto j
k:b=o
goto l
m:D=b
Y=S
Z=T
goto s
n:g=i
goto o
q:W=1
X=C-W
if X!=V-g{C=X
p=p+W
goto p
}
d=g
goto d
t: *_i32(a,uint32(k))=B
ab=f+4
ac=ab
q=ab
r=l
ad=D
ae=o
goto u
w:am=al
goto x
y:aS= *_i32(a,uint32(l0)+48)
u=aS
an=0
C:ao= *_i32(a,uint32(u))
ap=ao-E
if uint32(ap)<=uint32(ao){goto D
}
aq=0
E: *_i32(a,uint32(u))=aq
ar=an+1
aT= *_i32(a,uint32(l0)+84)
if uint32(ar)<uint32(aT){u=u+4
an=ar
goto C
}
goto z
D:aq=ap
goto E
A:aV= *_i32(a,uint32(l0)+52)
v=aV
as=0
F:at= *_i32(a,uint32(v))
au=at-E
if uint32(au)<=uint32(at){goto G
}
av=0
H: *_i32(a,uint32(v))=av
aw=as+1
aW= *_i32(a,uint32(l0)+88)
if uint32(aw)<uint32(aW){v=v+4
as=aw
goto F
}
goto B
G:av=au
goto H
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
