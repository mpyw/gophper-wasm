//go:build !arm64 && !amd64

package p242
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p241"
"unsafe"
)
func Fn139(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,b,k,l,c,n,o,p,q,r,s,t,u,d,e int32
var v,w,x,f,g,y,z,A,h,B,C,D,E,F int32
var G,H int64
i=int32(*_u8(a,uint32(l0)+8))
if i!=8{goto a
}
j=int32(*_u8(a,uint32(l1)+8))
if j!=8{goto a
}
b= *_i32(a,uint32(l0))
k= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(k)+96)
c= *_i32(a,uint32(l1))
n= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(n)+96)
if l==o{goto c
}
a:p=Fn13586(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return p
c:r=int32(*_u8(a,uint32(b-24)))
if r==1{goto d
}
e:t= *(*int32)(unsafe.Add(a,_consts[0]))
Fn13876(m,t,8542709,0)
a=m.M
u=m.ExcPending
if u==0{return 1
}
b:return 0
f:d=20
e= *_i32(a,uint32(b-d))
v= *_i32(a,uint32(c-d))
if e!=v{goto g
}
switch e-2{case 0:goto h
case 1:goto i
default:}
f=16
G= *_i64(a,uint32(b-f))
H= *_i64(a,uint32(c-f))
return base.B2i32(G!=H)
d:s=int32(*_u8(a,uint32(c-24)))
if s!=0{goto f
}
goto e
g:w= *(*int32)(unsafe.Add(a,_consts[1]))
Fn13876(m,w,8542650,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return 1
i:h=16
B= *_i32(a,uint32(b-h))
C= *_i32(a,uint32(B))
D= *_i32(a,uint32(c-h))
E= *_i32(a,uint32(D))
F=Fn37990(m,C,E)
a=m.M
return base.B2i32(F!=0)
h:g=8
y= *_i32(a,uint32(b-g))
z= *_i32(a,uint32(c-g))
A=Fn37990(m,y,z)
a=m.M
return base.B2i32(A!=0)
}
func Fn242(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,r,b,g,s,h,t,d,u,i,v,w,j,k,l,n int32
var x,y,z,o,p,A,B,e,C int32
var q,D,c int64
f=0
r=m.G0
b=r-16
m.G0=b
g=1
s= *_i32(a,uint32(l0)+28)
if s!=g{goto d
}
d=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==4{goto e
}
i=1
v=Fn11526(m,d,b+8,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto f
}
j=d
k=9
l=i
g:n=0
Fn11503(m,k,l,n,n,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+16
return
c:if 1000000<=uint64(c){goto h
}
o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o-8))
if p==0{goto i
}
*_i64(a,uint32(p)+48)=c
e= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(e))
*_i32(a,uint32(e))=C+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
goto b
f:D= *_i64(a,uint32(b)+8)
c=D
goto c
d:h=1
Fn11502(m,h,h)
a=m.M
t=m.ExcPending
if t==0{j=f
k=g
l=f
goto g
}
a:return
e:q= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=q
c=q
goto c
h: *_i64(a,uint32(b))=c
y= *(*int32)(unsafe.Add(a,_consts[2]))
Fn11514(m,y,1,8758357,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i:A= *_i32(a,uint32(o)+16)
Fn195(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn338(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,i,t,j,u,k,f,v,w,x,l,y,b,d,n,o int32
var p,z,A,g,q,e,h,r,B,C,s,D,E int32
c= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(c)+8)
if i==16{goto b
}
b=i
d=c
c:if b<=15{goto d
}
e:return
b:t= *_i32(a,uint32(c))
j=Fn11463(m,t,512)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c))=j
k= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=k+1
f=j+k<<4
v=0
*_u8(a,uint32(f)+8)=uint8(v)
*_i64(a,uint32(f))= -4294966529
w=Fn11471(m,9054088)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(f)+12)=w
l= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(l)+8)
b=y
d=l
goto c
}
a:return
d:n= *_i32(a,uint32(d))
if b&(b-1)==0{goto f
}
g=b
q=n
g: *_i32(a,uint32(d)+8)=g+1
e=q+g<<4
*_i32(a,uint32(e))=l1
h= *_i32(a,uint32(l0)+20)
if h==0{goto h
}
B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+4)=h-B
C=int32(*_u8(a,uint32(h)))
s=C
i: *_u8(a,uint32(e)+8)=uint8(s)
D=Fn11471(m,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e)+12)=D
goto e
f:if b!=0{goto j
}
o=16
k:p=Fn11463(m,n,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d))=p
A= *_i32(a,uint32(d)+8)
g=A
q=p
goto g
j:o=b<<5
goto k
h:r=0
*_i32(a,uint32(e)+4)=r
s=r
goto i
}
func Fn339(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,i,t,j,u,k,f,v,w,x,l,y,b,d,n,o int32
var p,z,A,g,q,e,h,r,B,C,s,D,E int32
c= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(c)+12)
if i==16{goto b
}
b=i
d=c
c:if b<=15{goto d
}
e:return
b:t= *_i32(a,uint32(c)+4)
j=Fn11463(m,t,512)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+4)=j
k= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=k+1
f=j+k<<4
v=0
*_u8(a,uint32(f)+8)=uint8(v)
*_i64(a,uint32(f))= -4294966785
w=Fn11471(m,9054142)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(f)+12)=w
l= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(l)+12)
b=y
d=l
goto c
}
a:return
d:n= *_i32(a,uint32(d)+4)
if b&(b-1)==0{goto f
}
g=b
q=n
g: *_i32(a,uint32(d)+12)=g+1
e=q+g<<4
*_i32(a,uint32(e))=l1
h= *_i32(a,uint32(l0)+20)
if h==0{goto h
}
B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+4)=h-B
C=int32(*_u8(a,uint32(h)))
s=C
i: *_u8(a,uint32(e)+8)=uint8(s)
D=Fn11471(m,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e)+12)=D
goto e
f:if b!=0{goto j
}
o=16
k:p=Fn11463(m,n,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d)+4)=p
A= *_i32(a,uint32(d)+12)
g=A
q=p
goto g
j:o=b<<5
goto k
h:r=0
*_i32(a,uint32(e)+4)=r
s=r
goto i
}
func Fn345(m*base.Module,l0 int32)int64{a:=m.M
var i,b,d,e,c,g,j,f,k,h,l,n int32
var o,p float64
i= *_i32(a,uint32(l0))
b=i+1
c:d=int32(*_u8(a,uint32(b-1)))
switch d-46{case 0,12:goto a
default:}
if 245<uint32((d-58)&255){goto a
}
if d!=0{goto d
}
return-9999999
e:e=d
c=0
f:switch e&255-46{case 0,12:goto g
default:}
if 9<uint32((e-48)&255){goto h
}
g:g=b+c
*_i32(a,uint32(l0))=g
j=int32(*_u8(a,uint32(g)))
e=j
c=c+1
goto f
a:goto e
d: *_i32(a,uint32(l0))=b
b=b+1
goto c
h:f=Fn11470(m,1,c)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
h=c-1
if h!=0{goto i
}
j:o=Fn38019(m,f,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn11415(m,f)
a=m.M
n=m.ExcPending
if n==0{p=Fn37887(m,float64(10),base.F64_convert_i32_s(7-c))
a=m.M
return base.I64_trunc_sat_f64_s(base.F64_mul(o,p))
}
b:return 0
i:base.MemoryCopy(m,f,b,h)
goto j
}
func Fn359(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var I,h,c,J,d,t,e,K,L,N,O,k,l,n,o,P int32
var p,f,u,Q,R,S,T,U,V,W,X,Y,v,b,Z,aa int32
var ab,ac,ad,q,w,x,i,y,r,j,z,A,ae,g,B,af int32
var ag int32
var C,ah,D,E,s,ai,F,aj,G,H,ak int64
_=P
I=m.G0
h=I-16
m.G0=h
c=Fn376(m)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
d=h+8
t=0
C= *_i64(a,uint32(l1)+56)
if C!=0{goto e
}
f:K= *_i32(a,uint32(l1)+140)
if K!=0{goto g
}
ah= *_i64(a,uint32(l1)+64)
if ah!=1{v=0
goto c
}
*_i64(a,uint32(d))=int64(-9223372036854775807-1)
N= *_i32(a,uint32(l1)+88)
b=N
a:if b!=0{goto h
}
ad= *_i32(a,uint32(l1)+92)
G=0
q=ad
w=0
x=0
i: *_i64(a,uint32(c)+16)=G
*_i32(a,uint32(c)+8)=x
i=0
H= *_i64(a,uint32(l1)+48)
if H==0{g=i
goto b
}
y= *_i32(a,uint32(l1)+96)
if y==0{g=i
goto b
}
r=base.I32_wrap_i64(H)
if r-1<=0{g=i
goto b
}
j=r<<4+y-16
z=r
j:ak= *_i64(a,uint32(j))
if l0<=ak{goto k
}
ae= *_i32(a,uint32(j+8))
g=0-ae
b: *_i32(a,uint32(c)+4)=g
*_i32(a,uint32(c))=w
if q!=0{goto l
}
B=9190804
m:af=Fn11471(m,B)
a=m.M
ag=m.ExcPending
if ag==0{*_i32(a,uint32(c)+12)=af
m.G0=h+16
return c
}
d:return 0
c:b=v
goto a
n:D= *_i64(a,uint32(e))
if l0<D{goto o
}
k=base.I32_wrap_i64(C)-1
E= *_i64(a,uint32(e+k<<3))
if l0<E{goto p
}
T= *_i32(a,uint32(l1)+140)
if T!=0{goto q
}
*_i64(a,uint32(d))=E
V= *_i32(a,uint32(l1)+88)
W= *_i32(a,uint32(l1)+84)
X= *_i32(a,uint32(l1)+56)
Y=int32(*_u8(a,uint32(W+X-1)))
v=V+Y*20
goto c
e:e= *_i32(a,uint32(l1)+80)
if e!=0{goto n
}
goto f
g: *_i64(a,uint32(d))=int64(-9223372036854775807-1)
L=Fn366(m,l1,l0,0)
a=m.M
b=L
goto a
o: *_i64(a,uint32(d))=int64(-9223372036854775807-1)
O= *_i32(a,uint32(l1)+88)
b=O
goto a
p:if 2<=uint32(k){goto r
}
u=t
F=D
s: *_i64(a,uint32(d))=F
Q= *_i32(a,uint32(l1)+88)
R= *_i32(a,uint32(l1)+84)
S=int32(*_u8(a,uint32(R+u)))
b=Q+S*20
goto a
r:l=t
n=k
t:o=int32(uint32(l+n)>>1)
s= *_i64(a,uint32(e+o<<3))
P=base.B2i32(l0<s)
if l0<s{goto u
}
p=n
v:if l0<s{goto w
}
f=o
x:if 1<uint32(p-f){l=f
n=p
goto t
}
ai= *_i64(a,uint32(e+f<<3))
u=f
F=ai
goto s
u:p=o
goto v
w:f=l
goto x
q:U=Fn366(m,l1,l0,d)
a=m.M
b=U
goto a
h:Z= *_i32(a,uint32(l1)+92)
aa= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(b))
aj= *_i64(a,uint32(h)+8)
ac= *_i32(a,uint32(b)+4)
G=aj
q=Z+aa
w=ab
x=ac
goto i
k:A=z-1
if 2<=A{j=j-16
z=A
goto j
}
g=i
goto b
l:B=q
goto m
}
func Fn364(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var U,aS,aT,s,V,t,W,X,Y,l,u,v,aU,aV,aW,Z int64
var aX,aY,w,aa,aZ,a0,x,ab,y,ac,ad,ae,n,z,a1,a2 int64
var A,a3,a4,a5,a6 int64
var af,e,ag,ah,b,c,h,a7,ai,a8,a9,i,B,ba,aj,bb int32
var ak,bc,bd,be,al,C,am,D,o,E,bf,an,ao,F,ap,aq int32
var G,H,ar,as,at,au,f,av,bg,p,bh,aw,bi,bj,I,ax int32
var ay,J,bk,az,d,j,bl,aA,bm,bn,k,K,bo,aB,bp,aC int32
var bq,br,bs,aD,L,aE,N,q,O,bt,aF,aG,P,aH,aI,Q int32
var R,aJ,aK,aL,aM,g,aN,bu,r,bv,aO,bw,bx,S,aP,aQ int32
var T,by,aR int32
U=0
af= *_i32(a,uint32(l2))
e=l2+af<<3
ag=e+56
ah=e+8
b= *_i32(a,uint32(l0)+140)
c= *_i32(a,uint32(b)+32)
if l1&3!=U{h=0
goto c
}
aS=base.I64_rem_s(l1,int64(100))
if aS!=0{h=1
goto c
}
aT=base.I64_rem_s(l1,int64(400))
h=base.B2i32(aT==0)
c:a7= *_i32(a,uint32(c))
switch a7-1{case 0:goto i
case 1:goto j
case 2:goto k
default:l=U
}
a:u=l
d:v=l1-1
aU=base.I64_div_s(v,int64(4))
aV=base.I64_div_s(v,int64(-100))
aW=base.I64_div_s(v,int64(400))
Z=(l1*365+aU+aV+aW)*86400-62167132800
aX=int64(*_i32(a,uint32(c)+16))
aY= *_i64(a,uint32(b)+8)
w=u+Z+aX-aY
d= *_i32(a,uint32(b)+36)
aa=0
if l1&3!=aa{j=0
goto e
}
aZ=base.I64_rem_s(l1,int64(100))
if aZ!=0{j=1
goto e
}
a0=base.I64_rem_s(l1,int64(400))
j=base.B2i32(a0==0)
e:bl= *_i32(a,uint32(d))
switch bl-1{case 0:goto l
case 1:goto m
case 2:goto n
default:n=aa
}
b:z=n
f:a1=int64(*_i32(a,uint32(d)+16))
a2= *_i64(a,uint32(b)+24)
A=z+Z+a1-a2
if w<A{goto o
}
*_i64(a,uint32(ah))=A
*_i64(a,uint32(e+16))=w
a5=int64(*_i32(a,uint32(b)+44))
*_i64(a,uint32(e+64))=a5
a6=int64(*_i32(a,uint32(b)+40))
*_i64(a,uint32(ag))=a6
p: *_i32(a,uint32(l2))=af+2
return
k:a9= *_i32(a,uint32(c)+12)
i= *_i32(a,uint32(c)+4)
B=base.I32_wrap_i64(l1-base.I64_extend_i32_u(base.B2i32(i<3)))
ba=base.I32_div_s(B,int32(400))
aj=base.I32_rem_s(B,int32(100))
bb=base.I32_div_s(B,int32(-100))
ak=1
bc=base.I32_rem_s(i+9,int32(12))
bd=base.I32_div_s(base.I32_extend16_s(bc*26+24),int32(10))
be=base.I32_div_s(base.I32_extend8_s(aj),int32(4))
al=7
C=base.I32_rem_s(ba+aj+bb<<(uint(ak)%32)+base.I32_extend16_s(bd+ak)+base.I32_extend8_s(be),al)
if C<0{goto q
}
am=C
r:D=a9-am
if D<0{goto s
}
o=D
t:E= *_i32(a,uint32(c)+8)
if E<2{G=o
goto g
}
bf= *_i32(a,uint32(h*48+i<<2)+uint32(_consts[3]))
an=7
ao=E-1
F=o
u:ap=F+7
if bf<=ap{G=F
goto g
}
aq=ao-1
if aq!=0{ao=aq
F=ap
goto u
}
G=o+E*an-an
g:s=base.I64_extend_i32_s(G*86400)
H=i-1
if H<=0{l=s
goto a
}
ar=3
as=H&ar
at=h*48
au=0
if uint32(ar)<=uint32(i-2){goto v
}
ax=au
W=s
w:ay=as
J=at+ax<<2+10236912
X=W
x:bk= *_i32(a,uint32(J))
Y=X+base.I64_extend_i32_s(bk*86400)
az=ay-1
if az!=0{ay=az
J=J+4
X=Y
goto x
}
l=Y
goto a
j:a8= *_i32(a,uint32(c)+4)
u=base.I64_extend_i32_s(a8*86400)
goto d
i:ai= *_i32(a,uint32(c)+4)
u=(base.I64_extend_i32_u(h&base.B2i32(59<ai))+base.I64_extend_i32_s(ai-1))*86400
goto d
q:am=C+al
goto r
s:o=D+7
goto t
v:f=at+10236912
av=au
V=s
y:bg= *_i32(a,uint32(f+12))
p=86400
bh= *_i32(a,uint32(f+8))
aw=4
bi= *_i32(a,uint32(f+aw))
bj= *_i32(a,uint32(f))
t=base.I64_extend_i32_s(bg*p)+(base.I64_extend_i32_s(bh*p)+(base.I64_extend_i32_s(bi*p)+(V+base.I64_extend_i32_s(bj*p))))
I=av+aw
if H&2147483644!=I{f=f+16
av=I
V=t
goto y
}
if as==0{l=t
goto a
}
ax=I
W=t
goto w
n:bn= *_i32(a,uint32(d)+12)
k= *_i32(a,uint32(d)+4)
K=base.I32_wrap_i64(l1-base.I64_extend_i32_u(base.B2i32(k<3)))
bo=base.I32_div_s(K,int32(400))
aB=base.I32_rem_s(K,int32(100))
bp=base.I32_div_s(K,int32(-100))
aC=1
bq=base.I32_rem_s(k+9,int32(12))
br=base.I32_div_s(base.I32_extend16_s(bq*26+24),int32(10))
bs=base.I32_div_s(base.I32_extend8_s(aB),int32(4))
aD=7
L=base.I32_rem_s(bo+aB+bp<<(uint(aC)%32)+base.I32_extend16_s(br+aC)+base.I32_extend8_s(bs),aD)
if L<0{goto z
}
aE=L
A:N=bn-aE
if N<0{goto B
}
q=N
C:O= *_i32(a,uint32(d)+8)
if O<2{Q=q
goto h
}
bt= *_i32(a,uint32(j*48+k<<2)+uint32(_consts[3]))
aF=7
aG=O-1
P=q
D:aH=P+7
if bt<=aH{Q=P
goto h
}
aI=aG-1
if aI!=0{aG=aI
P=aH
goto D
}
Q=q+O*aF-aF
h:x=base.I64_extend_i32_s(Q*86400)
R=k-1
if R<=0{n=x
goto b
}
aJ=3
aK=R&aJ
aL=j*48
aM=0
if uint32(aJ)<=uint32(k-2){goto E
}
aP=aM
ac=x
F:aQ=aK
T=aL+aP<<2+10236912
ad=ac
G:by= *_i32(a,uint32(T))
ae=ad+base.I64_extend_i32_s(by*86400)
aR=aQ-1
if aR!=0{aQ=aR
T=T+4
ad=ae
goto G
}
n=ae
goto b
m:bm= *_i32(a,uint32(d)+4)
z=base.I64_extend_i32_s(bm*86400)
goto f
l:aA= *_i32(a,uint32(d)+4)
z=(base.I64_extend_i32_u(j&base.B2i32(59<aA))+base.I64_extend_i32_s(aA-1))*86400
goto f
z:aE=L+aD
goto A
B:q=N+7
goto C
E:g=aL+10236912
aN=aM
ab=x
H:bu= *_i32(a,uint32(g+12))
r=86400
bv= *_i32(a,uint32(g+8))
aO=4
bw= *_i32(a,uint32(g+aO))
bx= *_i32(a,uint32(g))
y=base.I64_extend_i32_s(bu*r)+(base.I64_extend_i32_s(bv*r)+(base.I64_extend_i32_s(bw*r)+(ab+base.I64_extend_i32_s(bx*r))))
S=aN+aO
if R&2147483644!=S{g=g+16
aN=S
ab=y
goto H
}
if aK==0{n=y
goto b
}
aP=S
ac=y
goto F
o: *_i64(a,uint32(ah))=w
*_i64(a,uint32(e+16))=A
a3=int64(*_i32(a,uint32(b)+44))
*_i64(a,uint32(ag))=a3
a4=int64(*_i32(a,uint32(b)+40))
*_i64(a,uint32(e+64))=a4
goto p
}
func Fn727(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,p,d,e,j,f,k,b,q,r,l,s,n,t int32
var o,u,v,w,x,g int32
h= *(*int32)(unsafe.Add(a,_consts[4]))
if h!=0{goto d
}
e:u= *(*int32)(unsafe.Add(a,_consts[5]))
Fn668(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=0
Fn13803(m,27969008)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13803(m,27969024)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
*(*int32)(unsafe.Add(a,_consts[6]))=g
*(*int32)(unsafe.Add(a,_consts[7]))=g
return g
d:i= *(*int32)(unsafe.Add(a,_consts[8]))
c=i
f:p=int32(*_u8(a,uint32(c)+8))
if p==0{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d)+4)
if e==0{goto c
}
j= *_i32(a,uint32(d)+16)
if j!= -1{goto g
}
h:Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+4)=0
c:o=c+32
if o!=i+h<<5{c=o
goto f
}
goto e
g:f=e
k=j+1
i:b= *_i32(a,uint32(f))
if b==0{goto b
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(b))
l=r-1
*_i32(a,uint32(b))=l
if l!=0{goto b
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:n=k-1
if n!=0{f=f+4
k=n
goto i
}
goto h
a:return 0
}
func Fn754(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,f,l,e,n,c,d,o,g,p,q,r int32
var s,t,u int32
_=s
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
j=Fn11538(m,i,9240643,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
f= *_i32(a,uint32(b)+28)
l= *_i32(a,uint32(f)+16)
if l!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
u= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=u
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(b))=f+20
e=Fn22877(m,8686612,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[10]))
s=Fn11991(m,r,0,8849183,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
p=0
*_u8(a,uint32(c+g))=uint8(p)
Fn22860(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:base.MemoryCopy(m,g,e,c)
goto f
}
func Fn1230(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,e,f,c,k,l,n,o,p,b,g,q,r,h,s int32
var i int64
d=1
j= *_i32(a,uint32(l0)+8)
switch j-d{case 0:e=d
f=0
goto c
case 1,3:goto d
case 2:goto e
default:}
*_i32(a,uint32(l1))=9028859
return-1
c:c= *_i32(a,uint32(l0)+12)
k=int32(*_u8(a,uint32(l0)+40))
if k&32!=0{goto f
}
o=Fn11454(m,4168)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
g:g=0
base.MemoryFill(m,b,g,int32(4168))
if e==g{goto h
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
b: *_i32(a,uint32(b)+uint32(_consts[15]))=c
*_i32(a,uint32(b)+uint32(_consts[16]))=f
*_i32(a,uint32(l0))=b
return 0
e:e=0
f=1
goto c
d: *_i32(a,uint32(l1))=9031646
return-1
f:l=Fn11413(m,4168)
a=m.M
n=m.ExcPending
if n==0{b=l
goto g
}
a:return 0
h:i=0
*_i64(a,uint32(b)+uint32(_consts[11]))=i
*_i64(a,uint32(b)+uint32(_consts[12]))=i
*_i32(a,uint32(b)+uint32(_consts[13]))=c
*_i32(a,uint32(b)+uint32(_consts[14]))=2048
q=Fn11225(m,c,2048,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!= -1{goto b
}
h=0
Fn10898(m,h,8,9061611,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn1269(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,h,d,e,i,s,t,f,u,g int32
var j,v,w,c,x,y,k,z,A,B int32
_=v
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
p=Fn11538(m,n,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(r))
d=h-8
e= *_i32(a,uint32(d))
if e==0{goto d
}
t= *_i32(a,uint32(e)+40)
f=t&32
if f==0{goto e
}
f: *_i32(a,uint32(d))=0
g=h-4
j= *_i32(a,uint32(g))
if j!=0{goto g
}
h:if f==0{goto b
}
A= *_i32(a,uint32(d))
Fn13319(m,28089568,770,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
a:return
d:i=0
Fn13876(m,i,9049024,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
e:Fn1264(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto f
g:v=Fn13309(m,27971168,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= *_i32(a,uint32(g))
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{goto c
}
y= *_i32(a,uint32(c))
k=y-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
if f!=0{goto i
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c: *_i32(a,uint32(g))=0
goto h
i:Fn38023(m,c)
a=m.M
goto c
}
func Fn1426(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,p,d,f,g,q,c,h,r,s,e,t,i int32
var u,v,j,w,x,y int32
var z,k,A int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-16
m.G0=b
p=int32(*_u8(a,uint32(l0)+88))
if p!=1{goto e
}
f:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
e:z= *_i64(a,uint32(l0)+96)
k=z+1
*_i64(a,uint32(l0)+96)=k
A= *_i64(a,uint32(l0)+84)
*_i32(a,uint32(l0)+88)=1
*_i64(a,uint32(b)+4)=A
d= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(b))=d
f= *_i32(a,uint32(d-16))
if f==0{goto a
}
g=l0+80
q= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(q-16))
h= *_i32(a,uint32(d-12))
if h==0{goto b
}
r=int32(*_u8(a,uint32(h)+24))
if r!=2{goto b
}
s= *_i32(a,uint32(c)+52)
j=s
g:w= *_i32(a,uint32(j)+4)
m.T0[w].(func(*base.Module,int32,int64,int32))(m,c,k,g)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
a:Fn13803(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
goto f
b:e= *_i32(a,uint32(c)+52)
if base.B2i32(e!=10399656)&base.B2i32(e!=10399728)!=0{j=e
goto g
}
t= *_i32(a,uint32(f))
i= *_i32(a,uint32(t)+24)
if i==0{goto a
}
u= *_i32(a,uint32(c))
Fn1735(m,i,g,u)
a=m.M
v=m.ExcPending
if v==0{goto a
}
c:return
}
func Fn1538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ab,ac,ad,j,ae,C,g,D,p,b,c,s,E,t,F,u int32
var af,G,ag,ah,ai,k,f,l,h,v,w,aj,ak,H,I,J int32
var K,x,y,al,am,L,N,O,P,Q,R,d,e,z,n,S int32
var an,T,U,A,V,W,i,X,Y,q,ao,Z,ap,aq,ar,as int32
var at,au,av,aw,ax,aa,B,o,ay,az,aA,aB,r int32
ab=m.G0
ac=m.G4
if ab-ac<65536{goto i
}
ad=m.G0
j=ad-16
m.G0=j
ae= *_i32(a,uint32(l0)+12)
C=0
*_i32(a,uint32(ae)+36)=C
*_i32(a,uint32(j)+12)=l1
if l2==C{goto d
}
g=l1+l2
D=l1
p=l1
j:b= *_i32(a,uint32(l0)+12)
c=j+12
s= *_i32(a,uint32(b)+40)
if s!=0{goto k
}
k= *_i32(a,uint32(c))
f=k+1
*_i32(a,uint32(c))=f
l=int32(*_i8(a,uint32(k)))
h=l&255
if 0<=l{X=h
goto l
}
if uint32(l)<=4294967263{goto m
}
if uint32(l)<=4294967279{goto n
}
if 4294967284<uint32(l){goto e
}
x=h&7
*_i32(a,uint32(b)+24)=x
if g==f{goto o
}
switch h-240{case 0:goto p
default:d=f
e=3
case 4:goto q
}
a:if uint32(d)<uint32(g){goto r
}
V=d
W=e
s: *_i32(a,uint32(c))=V
i=W
c: *_i32(a,uint32(b)+40)=i
X=3145727
l:q=X
h:if uint32(q)<=1114111{goto t
}
Z= -1
ap= *_i32(a,uint32(l0)+24)
aq= *_i32(a,uint32(l0)+28)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,ap,p,D-p)
a=m.M
as=m.ExcPending
if as!=0{goto f
}
if ar!=0{r=Z
goto g
}
if q==3145727{goto u
}
au= *_i32(a,uint32(l0)+24)
av= *_i32(a,uint32(l0)+28)
aw=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,au,8388691,3)
a=m.M
ax=m.ExcPending
if ax!=0{goto f
}
if aw!=0{r=Z
goto g
}
aa= *_i32(a,uint32(j)+12)
B=aa
o=aa
v:if B!=g{D=B
p=o
goto j
}
if g==o{goto d
}
ay= *_i32(a,uint32(l0)+24)
az= *_i32(a,uint32(l0)+28)
aA=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,ay,o,g-o)
a=m.M
aB=m.ExcPending
if aB!=0{goto f
}
if aA==0{goto d
}
r= -1
g:m.G0=j+16
return r
i:base.Wasm_trap_unreachable()
for{}
d:r=0
goto g
e:q=2097151
goto h
b:Y=0
*_i32(a,uint32(b)+40)=Y
*_u8(a,uint32(b)+44)=uint8(Y)
goto e
k:E=0
*_i32(a,uint32(b)+40)=E
t= *_i32(a,uint32(c))
F=int32(*_u8(a,uint32(b)+44))
if F==E{d=t
e=s
goto a
}
u=int32(*_u8(a,uint32(t)))
if uint32(u)<uint32(F){goto b
}
af=int32(*_u8(a,uint32(b)+45))
if uint32(af)<uint32(u){goto b
}
G=1
*_i32(a,uint32(c))=t+G
ag=0
*_u8(a,uint32(b)+44)=uint8(ag)
ah= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=u&63|ah<<6
ai= *_i32(a,uint32(c))
d=ai
e=s-G
goto a
m:if uint32(l)<4294967234{goto e
}
*_i32(a,uint32(b)+24)=h&31
d=f
e=1
goto a
n:v=h&15
*_i32(a,uint32(b)+24)=v
if g==f{goto w
}
switch h-224{case 0:goto x
default:d=f
e=2
goto a
case 13:goto y
}
w:w=2
switch h-224{case 0:goto z
default:i=w
goto c
case 13:}
ak=40832
*_u16(a,uint32(b)+44)=uint16(ak)
i=w
goto c
z:aj=49056
*_u16(a,uint32(b)+44)=uint16(aj)
i=w
goto c
y:J=int32(*_i8(a,uint32(f)))
if-97<J{goto b
}
K=k+2
*_i32(a,uint32(c))=K
*_i32(a,uint32(b)+24)=J&31|v<<6
d=K
e=1
goto a
x:H=int32(*_u8(a,uint32(f)))
if uint32((H- -64)&255)<224{goto b
}
I=k+2
*_i32(a,uint32(c))=I
*_i32(a,uint32(b)+24)=H&63|v<<6
d=I
e=1
goto a
o:y=3
switch h-240{case 0:goto A
default:i=y
goto c
case 4:}
am=36736
*_u16(a,uint32(b)+44)=uint16(am)
i=y
goto c
A:al=49040
*_u16(a,uint32(b)+44)=uint16(al)
i=y
goto c
q:P=int32(*_i8(a,uint32(f)))
if-113<P{goto b
}
Q=2
R=k+Q
*_i32(a,uint32(c))=R
*_i32(a,uint32(b)+24)=P&15|x<<6
d=R
e=Q
goto a
p:L=int32(*_u8(a,uint32(f)))
if uint32((L- -64)&255)<208{goto b
}
N=2
O=k+N
*_i32(a,uint32(c))=O
*_i32(a,uint32(b)+24)=L&63|x<<6
d=O
e=N
goto a
r:z=e-1
n=d
B:S=int32(*_i8(a,uint32(n)))
if-64<=S{goto C
}
an= *_i32(a,uint32(b)+24)
T=S&63|an<<6
*_i32(a,uint32(b)+24)=T
if z==0{goto D
}
U=1
A=n+U
if A!=g{z=z-U
n=A
goto B
}
V=A
W=d+e-g
goto s
C: *_i32(a,uint32(c))=n
goto b
D: *_i32(a,uint32(c))=n+1
q=T
goto h
t:ao= *_i32(a,uint32(j)+12)
B=ao
o=p
goto v
f:return 0
u:at= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(at)+36)=14
goto d
}
func Fn1571(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,d,B,c,b,U,V,n,o,W,C,p,D,g,h,E int32
var X,Y,F,q,G,r,f,s,Z,H,aa,ab,ac,ad,ae,I int32
var i,t,af,J,u,K,j,k,L,ag,ah,N,v,O,w,l int32
var ai,e,aj,P,ak,Q,al,am,x int32
var R,an,ao,y,ap,S,aq,ar,z,as,A int64
_,_,_,_=ab,al,an,aq
T=m.G0
d=T-16
m.G0=d
B= *(*int32)(unsafe.Add(a,_consts[9]))
if l2!=0{goto i
}
c=B
j:if l1!=0{goto k
}
b=B
l:U= *_i32(a,uint32(b)+16)
if U==0{goto m
}
n:n=l0+8
R= *_i64(a,uint32(c)+8)
if R==0{goto o
}
y=R
p:o= *_i32(a,uint32(n)+16)
W= *_i32(a,uint32(n)+12)
C= *_i32(a,uint32(o+(W|base.I32_wrap_i64(y))<<2))
if C== -1{goto q
}
p=C+o
D= *_i32(a,uint32(p)+24)
if D==c{r=p
goto d
}
g=p
h=D
r:ap= *_i64(a,uint32(g)+16)
if ap!=y{goto b
}
if h==0{goto b
}
E= *_i32(a,uint32(h)+16)
X= *_i32(a,uint32(c)+16)
if E!=X{goto b
}
Y=Fn37983(m,h+20,c+20,E)
a=m.M
if Y==0{r=g
goto d
}
b:F= *_i32(a,uint32(g)+12)
if F== -1{goto s
}
q=F+o
G= *_i32(a,uint32(q)+24)
if G!=c{g=q
h=G
goto r
}
r=q
d:f=r
e:if f==0{goto t
}
ad= *_i32(a,uint32(f))
ae= *_i32(a,uint32(f)+24)
I=ae
i=ad
u:S= *_i64(a,uint32(b)+8)
if S==0{goto v
}
z=S
w:t= *_i32(a,uint32(i)+16)
af= *_i32(a,uint32(i)+12)
J= *_i32(a,uint32(t+(af|base.I32_wrap_i64(z))<<2))
if J== -1{goto x
}
u=J+t
K= *_i32(a,uint32(u)+24)
if K==b{w=u
goto f
}
j=u
k=K
y:as= *_i64(a,uint32(j)+16)
if as!=z{goto c
}
if k==0{goto c
}
L= *_i32(a,uint32(k)+16)
ag= *_i32(a,uint32(b)+16)
if L!=ag{goto c
}
ah=Fn37983(m,k+20,b+20,L)
a=m.M
if ah==0{w=j
goto f
}
c:N= *_i32(a,uint32(j)+12)
if N== -1{goto z
}
v=N+t
O= *_i32(a,uint32(v)+24)
if O!=b{j=v
k=O
goto y
}
w=v
f:l=w
g:if l!=0{goto A
}
e=Fn11436(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
A=0
*_i64(a,uint32(e))=A
*_i64(a,uint32(e)+8)=A
*_i64(a,uint32(e)+16)=A
*_i32(a,uint32(e)+4)=18
P=20
*_i32(a,uint32(e)+8)=I+P
ak= *_i32(a,uint32(b)+16)
if ak!=0{goto B
}
Q=0
C: *_i32(a,uint32(e)+12)=Q
*_i32(a,uint32(d)+8)=13
*_i32(a,uint32(d))=e
al=Fn13285(m,i,b,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
x=e
h:m.G0=d+16
return x
i:c=l2
goto j
k:b=l1
goto l
m:V= *_i32(a,uint32(c)+16)
if V==0{x=0
goto h
}
goto n
o:an=Fn13772(m,c)
a=m.M
ao= *_i64(a,uint32(c)+8)
y=ao
goto p
q:f=0
goto e
s:f=0
goto e
t:s=Fn11440(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
H=0
Fn13253(m,s,H,844,H)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=s
ab=Fn13285(m,n,c,d)
a=m.M
ac=m.ExcPending
if ac==0{I=c
i=s
goto u
}
a:return 0
v:aq=Fn13772(m,b)
a=m.M
ar= *_i64(a,uint32(b)+8)
z=ar
goto w
x:l=0
goto g
z:l=0
goto g
A:ai= *_i32(a,uint32(l))
x=ai
goto h
B:Q=b+P
goto C
}
func Fn1619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,f,g,t,h,c,u,i,j,v,k,w,x,y,z,d int32
var l,e,A,n,B,C,D,E,o,F,p,q,G,r,H,I int32
var b int32
s= *_i32(a,uint32(l0)+4)
f=s-5
if uint32(f)<=13{goto i
}
j:t= *_i32(a,uint32(l0)+32)
h=base.B2i32(t==0)
k:if h==0{goto l
}
m:Fn1428(m,7,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:b=0
c:return b
f:if l0==0{goto d
}
if l1==0{goto d
}
x= *_i32(a,uint32(l1)+32)
y= *_i32(a,uint32(l0)+32)
if x!=y{goto d
}
z= *_i32(a,uint32(l1)+4)
if z==9{goto n
}
d=l0
o:if d==l1{goto p
}
l= *_i32(a,uint32(d)+20)
if l!=0{d=l
goto o
}
d:e=0
g:if e== -1{goto q
}
n= *_i32(a,uint32(l1)+32)
if n==0{goto h
}
B= *_i32(a,uint32(l0)+32)
if n==B{goto h
}
Fn1428(m,4,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:g=1
if int32(base.Ui32(int32(16035))>>(uint(f)%32))&g!=0{h=g
goto k
}
goto j
l:c= *_i32(a,uint32(l1)+20)
if c==0{goto f
}
u= *_i32(a,uint32(c)+4)
i=u-5
if uint32(i)<=13{goto r
}
s:v= *_i32(a,uint32(c)+32)
k=base.B2i32(v==0)
t:if k==0{goto f
}
goto m
r:j=1
if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j!=0{k=j
goto t
}
goto s
a:return 0
n:e= -1
goto g
p:e= -1
goto g
q:Fn1428(m,3,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:if l3==0{goto e
}
D= *_i32(a,uint32(l1)+4)
if D!=11{goto e
}
E= *_i32(a,uint32(l1)+12)
if E!=0{goto e
}
o=0
Fn10898(m,o,2,8394487,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
e:p= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(l0)+4)
if q==2{goto u
}
r=1
switch p-2{case 0:goto v
default:b=r
goto c
case 7,11:goto w
}
u:switch p-3{case 0,2:b=1
goto c
default:}
Fn1428(m,3,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
w:Fn1428(m,3,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
v:if q==1{b=r
goto c
}
Fn1428(m,3,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
goto b
}
func Fn1721(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,e,d,f,F,G,g,H,n,I,k,l,o,p,q,h int32
var r,i,s,J,t,u,K,v,w,L,N,O,x,b,P,Q int32
var R,S,T,y,z,U,A,B,V,W,X,C,c,Y,D,j int32
E=m.G0
e=E-48
m.G0=e
if l1!=0{goto g
}
h:j=0
c:m.G0=e+48
return j
g:d=l0
f=0
i:F=int32(*_u8(a,uint32(d+8)))
switch F-6{case 0:goto j
default:case 2:goto k
}
T= *_i32(a,uint32(l2)+4)
y=int32(*_u8(a,uint32(d)+8))
if y==10{goto l
}
A=d
B=y
m:switch B&255-2{case 0,1,16:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8,9,13,15:goto u
case 10:goto v
case 11:goto w
case 12:goto x
case 14:goto y
case 17:goto z
default:C=8793884
}
A:c=C
a: *_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e))=T
Fn11510(m,f+1,8756317,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
j= -1
goto c
e:D=f+1
if l1!=D{d=d+16
f=D
goto i
}
goto h
j:Q= *_i32(a,uint32(d))
R= *_i32(a,uint32(Q)+16)
if 0<=R{goto e
}
*_i32(a,uint32(e)+32)=2147483647
Fn11511(m,f+1,8837345,e+32)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
j= -1
goto c
k:G= *_i32(a,uint32(d))
g= *_i32(a,uint32(G)+16)
if g==l2{goto e
}
H=int32(*_u8(a,uint32(l2)+16))
if H&1!=0{goto B
}
q=g
C:h= *_i32(a,uint32(q)+8)
r=base.B2i32(h==l2)
if h==l2{i=r
goto f
}
if h!=0{q=h
goto C
}
i=r
f:s=i
D:if s!=0{goto e
}
J= *_i32(a,uint32(l2)+4)
t=int32(*_u8(a,uint32(d)+8))
if t==10{goto E
}
v=d
w=t
F:switch w&255-2{case 0,1,16:goto G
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
case 17:goto S
default:x=8793884
}
T:b=x
b: *_i32(a,uint32(e)+20)=b
*_i32(a,uint32(e)+16)=J
Fn11510(m,f+1,8756317,e+16)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
j= -1
goto c
B:n= *_i32(a,uint32(g)+312)
if n==0{goto U
}
I= *_i32(a,uint32(g)+328)
k=I
l=n-1
V:o= *_i32(a,uint32(k))
p=base.B2i32(o==l2)
if o==l2{i=p
goto f
}
if l!=0{k=k+4
l=l-1
goto V
}
i=p
goto f
U:s=0
goto D
G:x=8787396
goto T
N:base.Wasm_trap_unreachable()
for{}
S:b=8524527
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
L:L= *_i32(a,uint32(v))
N= *_i32(a,uint32(L)+16)
O= *_i32(a,uint32(N)+4)
b=O+20
goto b
E:u= *_i32(a,uint32(d))
K=int32(*_u8(a,uint32(u)+16))
v=u+8
w=K
goto F
d:return 0
n:C=8787396
goto A
u:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
y:c=9023364
goto a
x:c=9017202
goto a
r:c=8423666
goto a
w:c=8952703
goto a
v:c=8952984
goto a
t:c=8987399
goto a
q:c=8850815
goto a
p:c=8524692
goto a
o:c=8482294
goto a
s:V= *_i32(a,uint32(A))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
l:z= *_i32(a,uint32(d))
U=int32(*_u8(a,uint32(z)+16))
A=z+8
B=U
goto m
}
func Fn1897(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,n,e,z,i,c,b,o,p,L,A,B,q,r,s int32
var N,C,O,D,t,E,P,F,j,k,u,G,l,d,H,v int32
var w,x,Q,I,R,J,y,K,S,f int32
g=0
h= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l1)+4)
if uint32(h)<uint32(n){f=g
goto a
}
e= *_i32(a,uint32(l0))
z=e+h
if h!=0{goto d
}
l=e
d=n
e:if z-l!=d{f=g
goto a
}
if d==0{f=g
goto a
}
H= *_i32(a,uint32(l1))
if l2!=0{goto f
}
S=Fn37983(m,l,H,d)
a=m.M
f=base.B2i32(S==0)
a:return f
d:i=e
c=e
b=n
o=h
p=e
g:L=int32(*_u8(a,uint32(i)))
A=L-9
if 23<uint32(A){j=c
k=b
goto b
}
if int32(1)<<(uint(A)%32)&8388635==0{j=c
k=b
goto b
}
if p-c!=b{goto c
}
B= *_i32(a,uint32(l1))
if l2!=0{goto h
}
P=Fn37983(m,c,B,b)
a=m.M
if base.B2i32(P==0)==0{goto c
}
return 1
i:l=j
d=k
goto e
b:u=1
G=i+u
if uint32(G)<uint32(z){i=G
c=j
b=k
o=o-u
p=p+u
goto g
}
goto i
c:F= *_i32(a,uint32(l1)+4)
if uint32(o)<uint32(F){f=g
goto a
}
j=i+1
k=F
goto b
h:if b==0{goto j
}
q=c
r=B
s=b-1
k:N=int32(*_u8(a,uint32(q)))
C=int32(*_u8(a,uint32(N)+uint32(_consts[18])))
O=int32(*_u8(a,uint32(r)))
D=int32(*_u8(a,uint32(O)+uint32(_consts[18])))
if C!=D{goto l
}
t=1
if s!=0{q=q+t
r=r+t
s=s-t
goto k
}
l:E=base.B2i32(C==D)
m:if E==0{goto c
}
return 1
j:E=1
goto m
f:if d==0{goto n
}
v=l
w=H
x=d-1
o:Q=int32(*_u8(a,uint32(v)))
I=int32(*_u8(a,uint32(Q)+uint32(_consts[18])))
R=int32(*_u8(a,uint32(w)))
J=int32(*_u8(a,uint32(R)+uint32(_consts[18])))
if I!=J{goto p
}
y=1
if x!=0{v=v+y
w=w+y
x=x-y
goto o
}
p:K=base.B2i32(I==J)
q:return K
n:K=1
goto q
}
func Fn1980(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,u,c,v,g,i,w,b,e,j,k,x,y,z,l,d int32
var n,o,A,B,p,q,C,D,r,E,F,s,t,G,h,H int32
var I,J,K int32
_=H
f=0
u=m.G0
c=u-16
m.G0=c
if l1==f{goto a
}
v=int32(*_u8(a,uint32(l1)+8))
if v==7{goto d
}
E=int32(*_u8(a,uint32(l1)+8))
if E!=8{goto e
}
F= *_i32(a,uint32(l1))
s= *_i32(a,uint32(F)+16)
t= *(*int32)(unsafe.Add(a,_consts[19]))
if s==t{goto f
}
G=Fn13700(m,s,t)
a=m.M
h=G
c:if h!=0{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[20]))
Fn1920(m,J,8522245,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
a:m.G0=c+16
return
d:g= *_i32(a,uint32(l1))
i= *_i32(a,uint32(g)+20)
if i==0{goto a
}
w= *_i32(a,uint32(g)+16)
b=w
e=f
j=f
k=i
h:x=int32(*_u8(a,uint32(g)+8))
if x&4!=0{goto i
}
y= *_i32(a,uint32(b)+24)
z= *_i32(a,uint32(b)+16)
l=z
d=y
n=e
o=b+32
j:A=int32(*_u8(a,uint32(b)+8))
if A!=0{goto k
}
l:r=k-1
if r!=0{b=o
e=n
j=d
k=r
goto h
}
goto a
i:l=e
d=j
n=e+1
o=b+16
goto j
k:if d!=0{goto m
}
*_i64(a,uint32(c))=base.I64_extend_i32_u(l)
q=4
n: *_i32(a,uint32(c)+8)=q
C= *_i32(a,uint32(l0))
Fn1955(m,C,c,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto l
m: *_i32(a,uint32(c))=d
B=int32(*_u8(a,uint32(d)+4))
if B&64!=0{goto o
}
p=262
p:q=p
goto n
o:p=6
goto p
b:return
e:h=0
goto c
f:h=1
goto c
g:H=Fn8446(m,l1,1260,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
goto a
}
func Fn2097(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,d,r,b,s,g,c,t,u,v,e,w,h,x int32
var y,z,A int32
var i,j,B,C,f,k,l,n int64
_,_=u,z
o= *_i32(a,uint32(l0)+28)
if o!=0{goto b
}
q= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(q-8))
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(l1)+8)=4
i=0
*_i64(a,uint32(l1))=i
j= *_i64(a,uint32(d)+32)
if i<j{goto c
}
d:m.G0=b+16
return
b:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
c:B= *_i64(a,uint32(d)+8)
C= *_i64(a,uint32(d)+16)
f=C
k=j
e:s= *_i32(a,uint32(d))
g=4
c=s+base.I32_wrap_i64(f&(B+4294967295))<<(uint(g)%32)
t=int32(*_u8(a,uint32(c)+8))
if t&254==g{goto f
}
e= *_i32(a,uint32(c))
w= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=e
if h&65280!=0{goto g
}
h:Fn13636(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn13656(m,l1,l1,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i:l=1
n=k-l
if n!=0{f=f+l
k=n
goto e
}
goto d
f:u=Fn13656(m,l1,l1,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
g:x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
goto h
}
func Fn2283(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,r,d,e,c,f,g,h int32
var s,t int32
_=s
i=m.G0
b=i-48
m.G0=b
j=int32(*_u8(a,uint32(l2)+8))
k=int32(*_u8(a,uint32(l2)+9))
l=int32(*_u8(a,uint32(l2)+10))
n=int32(*_u8(a,uint32(l2)+11))
o=int32(*_u8(a,uint32(l2)+12))
p=int32(*_u8(a,uint32(l2)+13))
q=int32(*_u8(a,uint32(l2)+14))
r=int32(*_u8(a,uint32(l2)+15))
d=int32(*_u16(a,uint32(l2)+6))
e=int32(*_u16(a,uint32(l2)+4))
c= *_i32(a,uint32(l2))
f=8
g=8
h=8
*_i32(a,uint32(b+40))=r
*_i32(a,uint32(b+36))=q
*_i32(a,uint32(b+32))=p
*_i32(a,uint32(b+28))=o
*_i32(a,uint32(b+24))=n
*_i32(a,uint32(b+20))=l
*_i32(a,uint32(b+16))=k
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+8)=(d<<(uint(h)%32)|int32(uint32(d)>>(uint(h)%32)))&65535
*_i32(a,uint32(b)+4)=(e<<(uint(g)%32)|int32(uint32(e)>>(uint(g)%32)))&65535
*_i32(a,uint32(b))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c,f)
s=Fn11088(m,l0,l1,9173665,b)
a=m.M
t=m.ExcPending
if t!=0{return
}
m.G0=b+48
return
}
func Fn2440(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn11555(m,l1,8743724,10,9529653)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11552(m,l1,8467451,16,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11555(m,l1,8966750,16,8914838)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11552(m,l1,8467564,16,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11552(m,l1,8467432,18,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn11552(m,l1,8467822,12,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn11552(m,l1,8467810,11,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11552(m,l1,8467656,12,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn11552(m,l1,8467695,11,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11552(m,l1,8467707,11,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11552(m,l1,8467643,12,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11552(m,l1,8467657,11,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn11552(m,l1,8467848,12,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11552(m,l1,8467581,16,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11552(m,l1,8467223,32,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn2451(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,l,y,c,z,d,b,A,B,e,C,n,D,h,i,o int32
var p,q,f,r,g,s,E,j,F,t,u,v,G,w,H,I int32
var J,k,K,L int32
x= *_i32(a,uint32(l0)+28)
if x!=2{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[21]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto f
}
j=b
g:if j!=0{goto h
}
Fn11503(m,9,1,0,18,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
e:l=2
Fn11502(m,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
b:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(K-8))
*_i32(a,uint32(L)+uint32(_consts[22]))=k
*_i32(a,uint32(l1)+8)=3
return
i:k=0
goto b
h:I= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
c:t=int32(*_u8(a,uint32(l0)+72))
if t==3{k=1
goto b
}
if t==2{goto i
}
u=l0- -64
v=Fn11523(m,u,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v==2{goto j
}
k=base.B2i32(v!=0)
goto b
f:if b==0{goto c
}
B= *_i32(a,uint32(d))
e= *_i32(a,uint32(B)+16)
if e==b{goto c
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto k
}
q=e
l:f= *_i32(a,uint32(q)+8)
r=base.B2i32(f==b)
if f==b{g=r
goto d
}
if f!=0{q=f
goto l
}
g=r
d:s=g
m:if s!=0{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[21]))
j=E
goto g
k:n= *_i32(a,uint32(e)+312)
if n==0{goto n
}
D= *_i32(a,uint32(e)+328)
h=D
i=n-1
o:o= *_i32(a,uint32(h))
p=base.B2i32(o==b)
if o==b{g=p
goto d
}
if i!=0{h=h+4
i=i-1
goto o
}
g=p
goto d
n:s=0
goto m
j:w=2
Fn11503(m,9,w,0,w,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn2452(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,l,y,c,z,d,b,A,B,e,C,n,D,h,i,o int32
var p,q,f,r,g,s,E,j,F,t,u,v,G,w,H,I int32
var J,k,K,L int32
x= *_i32(a,uint32(l0)+28)
if x!=2{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[21]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto f
}
j=b
g:if j!=0{goto h
}
Fn11503(m,9,1,0,18,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
e:l=2
Fn11502(m,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
b:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(K-8))
*_i32(a,uint32(L)+uint32(_consts[23]))=k
*_i32(a,uint32(l1)+8)=3
return
i:k=0
goto b
h:I= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
c:t=int32(*_u8(a,uint32(l0)+72))
if t==3{k=1
goto b
}
if t==2{goto i
}
u=l0- -64
v=Fn11523(m,u,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v==2{goto j
}
k=base.B2i32(v!=0)
goto b
f:if b==0{goto c
}
B= *_i32(a,uint32(d))
e= *_i32(a,uint32(B)+16)
if e==b{goto c
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto k
}
q=e
l:f= *_i32(a,uint32(q)+8)
r=base.B2i32(f==b)
if f==b{g=r
goto d
}
if f!=0{q=f
goto l
}
g=r
d:s=g
m:if s!=0{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[21]))
j=E
goto g
k:n= *_i32(a,uint32(e)+312)
if n==0{goto n
}
D= *_i32(a,uint32(e)+328)
h=D
i=n-1
o:o= *_i32(a,uint32(h))
p=base.B2i32(o==b)
if o==b{g=p
goto d
}
if i!=0{h=h+4
i=i-1
goto o
}
g=p
goto d
n:s=0
goto m
j:w=2
Fn11503(m,9,w,0,w,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
}
func Fn2598(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,e,f,q,r,s,t,u,v,h,w,x,y,z,A int32
var b,i,B,j,C,k,D,E,F,G,l,H,I,n,J,o int32
var K,p,L,N,c int32
g= *_i32(a,uint32(l1)+16)
if g==0{goto d
}
*_i32(a,uint32(l1)+16)=g-1
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l1)+12)
f=0
q= *_i32(a,uint32(l0)+uint32(_consts[24]))
if e<q{b=f
goto c
}
r= *_i32(a,uint32(l0)+uint32(_consts[25]))
if r<e{b=f
goto c
}
s= *_i32(a,uint32(l0)+uint32(_consts[26]))
if d<s{b=f
goto c
}
t= *_i32(a,uint32(l0)+uint32(_consts[27]))
if t<d{b=f
goto c
}
u= *_i32(a,uint32(l0)+uint32(_consts[28]))
if u!=0{goto e
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y+e<<2))
A=int32(*_u8(a,uint32(z+d)))
b=A
c:i=b
f:B= *_i32(a,uint32(l1)+8)
j=B+1
*_i32(a,uint32(l1)+8)=j
C= *_i32(a,uint32(l1))
if j!=C{goto a
}
k=0
*_i32(a,uint32(l1)+8)=k
D= *_i32(a,uint32(l1)+24)
if D==k{goto g
}
F= *_i32(a,uint32(l1)+20)
switch F{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:}
a:return i
d:return-1
e:v= *_i32(a,uint32(l0)+uint32(_consts[29]))
h=2
w= *_i32(a,uint32(v+e<<(uint(h)%32)))
x= *_i32(a,uint32(w+d<<(uint(h)%32)))
i=x
goto f
b: *_i32(a,uint32(l1)+12)=c
goto a
g:E= *_i32(a,uint32(l1)+12)
c=E+1
goto b
k:N= *_i32(a,uint32(l1)+12)
c=N+2
goto b
j:K= *_i32(a,uint32(l1)+12)
p=K+4
*_i32(a,uint32(l1)+12)=p
L= *_i32(a,uint32(l1)+4)
if p<L{goto a
}
*_i32(a,uint32(l1)+20)=3
c=1
goto b
i:I= *_i32(a,uint32(l1)+12)
n=I+8
*_i32(a,uint32(l1)+12)=n
J= *_i32(a,uint32(l1)+4)
if n<J{goto a
}
o=2
*_i32(a,uint32(l1)+20)=o
c=o
goto b
h:G= *_i32(a,uint32(l1)+12)
l=G+8
*_i32(a,uint32(l1)+12)=l
H= *_i32(a,uint32(l1)+4)
if l<H{goto a
}
*_i32(a,uint32(l1)+20)=1
c=4
goto b
}
func Fn2749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,g,h,b,i,j,k,v,w,x,y,z,A,B,o int32
var p,e,l,q,C,d,D,E,r,F,G,H,s,t,u,I int32
var J,K,f,L int32
c=0
n= *_i32(a,uint32(l0))
if n==c{goto b
}
h=c
i=n
k=c
g=h
b=i
j=k
c:v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(l0)+12)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,v,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto d
}
o=j-1
p= *_i32(a,uint32(b))
if p!=0{h=b
i=p
k=o
g=h
b=i
j=k
goto c
}
e=b
l=g
q=0-o
e:C= *_i32(a,uint32(l0)+16)
d=m.T0[C].(func(*base.Module,int32,int32)int32)(m,l0+8,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==0{goto f
}
E= *_i32(a,uint32(l0)+4)
if q<E{goto g
}
if l!=0{goto h
}
s=l0
i:t=0
*_i32(a,uint32(s))=t
u= *_i32(a,uint32(l0)+20)
if e==t{goto j
}
J= *_i32(a,uint32(e)+4)
m.T0[u].(func(*base.Module,int32))(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=e
k: *_i32(a,uint32(f)+4)=d
L= *_i32(a,uint32(l0))
*_i32(a,uint32(f))=L
*_i32(a,uint32(l0))=f
return d
b:e=c
l=c
q=0
goto e
a:return 0
d:if j!=0{goto l
}
m:B= *_i32(a,uint32(b)+4)
return B
l:z= *_i32(a,uint32(b))
*_i32(a,uint32(g))=z
A= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b))=A
goto m
f:return 0
g:r=Fn11474(m,8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if r!=0{f=r
goto k
}
G= *_i32(a,uint32(l0)+20)
m.T0[G].(func(*base.Module,int32))(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
h:s=l
goto i
j:m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
}
func Fn3038(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,i,c,s,d,t,e,u,f,g,v,j int32
var w,k,l,x,n,y,z,A,h int32
var B int64
o=m.G0
b=o-48
m.G0=b
*_i32(a,uint32(b)+44)=0
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+40
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+36
q=Fn11538(m,p,9599887,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!= -1{goto f
}
g:m.G0=b+48
return
a:return
f:i= *_i32(a,uint32(b)+44)
if i==0{goto h
}
v= *_i32(a,uint32(b)+40)
if uint32(v)<64{k=i
goto b
}
*_i32(a,uint32(b))=64
j=2
Fn10898(m,0,j,8553942,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=j
c: *_i32(a,uint32(l1)+8)=h
goto g
b:l= *_i32(a,uint32(b)+36)
x= *_i32(a,uint32(l)+16)
n=Fn3039(m,b+32,l+20,x,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+44)
Fn3040(m,n,21322912,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{h=2
goto c
}
B=int64(*_u32(a,uint32(b)+32))
*_i64(a,uint32(l1))=B
h=4
goto c
h:c= *(*int32)(unsafe.Add(a,_consts[30]))
if c!=0{goto i
}
j:d= *(*int32)(unsafe.Add(a,_consts[31]))
if d!=0{goto k
}
l:e= *(*int32)(unsafe.Add(a,_consts[32]))
if e!=0{goto m
}
d:f=9370927
e:g=f
n: *_i32(a,uint32(b)+44)=g
k=g
goto b
i:s=int32(*_u8(a,uint32(c)))
if s!=0{g=c
goto n
}
goto j
k:t=int32(*_u8(a,uint32(d)))
if t!=0{f=d
goto e
}
goto l
m:u=int32(*_u8(a,uint32(e)))
if u!=0{f=e
goto e
}
goto d
goto d
}
func Fn3126(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,d,e,o,f,p,q,g,r,h,i,c,s int32
var t int32
var j,u int64
var v float64
k=m.G0
b=k-16
m.G0=b
j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
l=int32(*_u8(a,uint32(l0)+8))
if l!=6{goto e
}
d=b+8
e= *_i32(a,uint32(l0))
o= *_i32(a,uint32(e)+16)
f=Fn3134(m,e+20,int32(uint32(o)>>1),d,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
switch f{case 0:goto f
default:case 4:h=f
i=d
goto c
case 5:goto g
}
h:if l0!=l1{goto i
}
c=l1
a:Fn13803(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
i:m.G0=b+16
t=int32(*_u8(a,uint32(l1)+8))
if t==4{goto j
}
k:return l1
c: *_i32(a,uint32(l1)+8)=h
v= *_f64(a,uint32(i))
*_f64(a,uint32(l1))=v
goto h
g:h=5
i=b
goto c
d:g= *_i32(a,uint32(l0))
r= *_i32(a,uint32(g))
*_i32(a,uint32(g))=r+1
c=l0
goto a
e:n=int32(*_u8(a,uint32(l0)+9))
if n!=0{goto d
}
c=l0
goto a
f:q=int32(*_u8(a,uint32(l0)+9))
if q==0{c=l0
goto a
}
goto d
b:return 0
j: *_i32(a,uint32(l1)+8)=5
u= *_i64(a,uint32(l1))
*_f64(a,uint32(l1))=base.F64_convert_i64_s(u)
goto k
}
func Fn3173(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,c,r,s,t,b,u,v,g,h,w,i,x,y int32
var d,e,j,z,A,B,k,C,f,D,l,E,n,F int32
var G int64
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0)+16)
s= *(*int32)(unsafe.Add(a,_consts[33]))
t= *_i32(a,uint32(s)+292)
b=m.T0[t].(func(*base.Module,int32)int32)(m,r)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13604(m,b,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=20
G= *_i64(a,uint32(l0-g))
*_i64(a,uint32(b-g))=G
h=12
w= *_i32(a,uint32(l0-h))
*_i32(a,uint32(b-h))=w
i= *_i32(a,uint32(l0-8))
if i!=0{goto e
}
f:d= *_i32(a,uint32(l0-24))
if d!=0{goto g
}
n=0
Fn13876(m,n,8656253,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=c+16
return b
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:x=Fn11471(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b-8))=x
goto f
g:e=0
*_i32(a,uint32(c)+12)=e
j=c+12
z= *_i32(a,uint32(j))
if e<z{f=e
goto c
}
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+16)
k=m.T0[B].(func(*base.Module,int32)int32)(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k!=0{f=k
goto c
}
*_i32(a,uint32(j))=7
f=0
c: *_i32(a,uint32(b-24))=f
D= *_i32(a,uint32(c)+12)
if D<=0{goto b
}
l=0
Fn13876(m,l,8656219,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn3331(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,v,g,w,h,x,e,f,i,y,j,k,z,l,n,o int32
var p,A,B,c,d,q,r,C,s,D,t,E,u,F,G,H int32
b=0
Fn3096(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=1
w= *_i32(a,uint32(l0)+28)
if w!=g{goto c
}
e=l0+48
f=0
i=int32(*_u8(a,uint32(l0)+56))
if i==8{goto d
}
switch i-1{case 0:c=f
d=b
goto b
default:case 5:goto e
}
j=1
k=Fn11520(m,e,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k!=0{c=f
d=k
goto b
}
l=9
n=e
o=j
p=35
f:Fn11503(m,l,o,0,p,n)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
b:q= *_i32(a,uint32(l0)+16)
r=q-16
Fn3096(m,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s=q-8
D= *_i32(a,uint32(s))
if D==0{goto g
}
if c|d==0{goto h
}
u=Fn3284(m,c,d,r,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if u==0{goto i
}
G= *_i32(a,uint32(s))
Fn31676(m,G,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
d:B= *_i32(a,uint32(e))
c=B
d=b
goto b
c:h=1
Fn11502(m,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=g
n=b
o=b
p=0
goto f
e:y= *_i32(a,uint32(e))
c=f
d=y
goto b
g:t=0
Fn13876(m,t,8684739,t)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
h: *_i32(a,uint32(l1)+8)=3
return
i: *_i32(a,uint32(l1)+8)=2
return
}
func Fn3491(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,b,q,r,s,c,t,u,d,f,v,w,x,g int32
var y,h,e,z,i,j,A,B,k,C,l,D int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[34]))
s= *_i32(a,uint32(r)+292)
c=m.T0[s].(func(*base.Module,int32)int32)(m,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13604(m,c,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l0-8))
if d!=0{goto e
}
l=0
Fn13876(m,l,8640451,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(b)+12)=0
f=b+12
if f!=0{goto f
}
g:e=0
c:z= *_i32(a,uint32(b)+12)
if 0<z{goto h
}
*_i32(a,uint32(c-8))=e
goto b
f:v= *_i32(a,uint32(f))
if 0<v{e=0
goto c
}
if d!=0{goto i
}
h=1
j: *_i32(a,uint32(f))=h
goto g
i:w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+12)
g=m.T0[x].(func(*base.Module,int32)int32)(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{e=g
goto c
}
h=7
goto j
h:if e!=0{goto k
}
l:k=0
Fn13876(m,k,8640420,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
k:i=c-8
j= *_i32(a,uint32(i))
if j!=0{goto m
}
n:Fn3096(m,c-16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto l
m:Fn32794(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(i))=0
goto n
}
func Fn3578(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,t,u,b,v,f,w,g,x,d,y,h,z,A,i int32
var j,k,l,B,c,n,C,D,E,o,p int32
var q,F,r int64
e=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
b=u-16
m.G0=b
Fn3096(m,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=1
w= *_i32(a,uint32(l0)+28)
if w!=f{goto e
}
d=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==4{goto f
}
h=1
z=Fn11526(m,d,b+8,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto g
}
i=d
j=9
k=h
h:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c:c=base.I32_wrap_i64(r)
if c<=4095{goto j
}
if 4122<uint32(c){goto b
}
n=c*20
C= *_i32(a,uint32(n)+uint32(_consts[35]))
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,n+26173248,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=D
k:p=o
l: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
goto i
g:F= *_i64(a,uint32(b)+8)
r=F
goto c
e:g=1
Fn11502(m,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=e
j=f
k=e
goto h
f:q= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=q
r=q
goto c
b:p= -1
goto l
j:if uint32(c)<76{o=1
goto k
}
goto b
goto b
}
func Fn3994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,o,j,d,e,f,k,b,l,n,g,h,c int32
i= *_i32(a,uint32(l0)+40)
if i!=0{goto d
}
j= *_i32(a,uint32(l1))
d=j+1
*_i32(a,uint32(l1))=d
e=int32(*_u8(a,uint32(j)))
f=base.I32_extend8_s(e)
if 0<=f{goto e
}
if uint32((f+1)&255)<130{c=2097151
goto a
}
if l2!=d{k=f
b=d
goto b
}
*_i32(a,uint32(l0)+40)=e
c=3145727
a:return c
b: *_i32(a,uint32(l1))=b+1
l=int32(*_u8(a,uint32(b)))
n=l-65
if 189<uint32(n){goto c
}
g=k&255*190+n-24510
*_i32(a,uint32(l0)+24)=g
if 23749<uint32(g){goto c
}
h= *_i32(a,uint32(g<<2)+uint32(_consts[36]))
*_i32(a,uint32(l0)+24)=h
if h!=2097151{c=h
goto a
}
c:if base.I32_extend8_s(l)<0{c=2097151
goto a
}
*_i32(a,uint32(l1))=b
return 2097151
d: *_i32(a,uint32(l0)+40)=0
o= *_i32(a,uint32(l1))
k=i
b=o
goto b
e:return e
}
func Fn4246(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,h,i,c,q,r,B,C,D,j,s,t,b,E,F,G int32
var d,k,u,l,v,w,H,x,y,I,e,J,z,n,o,A int32
var f,K,g,L,N,O,P int32
p= *_i32(a,uint32(l0)+52)
h=l2-l1
if h!=0{goto c
}
d:t=p+h
e:b=t
f:if b==0{goto g
}
G=int32(*_u8(a,uint32(b)))
if G==0{goto h
}
*_i32(a,uint32(l0)+52)=b
return l2
c:i=l1
c=p
q=h
i:r=int32(*_u8(a,uint32(c)))
if r==0{t=c
goto e
}
B=int32(*_u8(a,uint32(r)+uint32(_consts[18])))
C=int32(*_u8(a,uint32(i)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[18])))
if B!=D{goto j
}
j=1
s=q-j
if s!=0{i=i+j
c=c+j
q=s
goto i
}
goto d
j:b=0
goto f
g:E= *_i32(a,uint32(l0)+44)
Fn3912(m,E,l1,18)
a=m.M
F=m.ExcPending
if F==0{*_i32(a,uint32(l0))=3153
return l1
}
b:return 0
k: *_i32(a,uint32(l0)+124)=2
return l2
h:d=0
k= *_i32(a,uint32(l0)+48)
if k==d{e=d
goto a
}
u= *_i32(a,uint32(k)+16)
l= *_i32(a,uint32(u)+8)
v= *_i32(a,uint32(k)+8)
if l==1{goto l
}
w=0
m:if w==0{goto n
}
y=v
o:I= *_i32(a,uint32(y)+12)
e=I
a:if e&-3!=0{goto p
}
z= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l0)+68)
if uint32(z)<uint32(n+6){goto q
}
g=n
r:L=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(g)+4)=uint16(L)
N= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(g))=N
*_i32(a,uint32(l0)+68)=g+6
O= *_i32(a,uint32(l0)+44)
Fn3912(m,O,l1,4)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0))=3153
return l1
l:w=v
goto m
n:if l==0{e=d
goto a
}
H= *_i32(a,uint32(u))
x= *_i32(a,uint32(H+l<<2-4))
if x==0{e=d
goto a
}
y=x
goto o
p: *_i32(a,uint32(l0))=3175
J= *_i32(a,uint32(l0)+52)
return l1+(b-J)
q:o= *_i32(a,uint32(l0)+64)
A=z-o+4102
f=Fn4328(m,o,A)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto k
}
*_i32(a,uint32(l0)+72)=f+A
g=f+(n-o)
goto r
}
func Fn4398(m*base.Module,l0 int32){a:=m.M
var d,f,b,j,e,g int32
var c,h,i int64
d=0
c=0
*_i64(a,uint32(l0)+20)=c
f=23254548
*_i32(a,uint32(l0)+16)=f
*_i32(a,uint32(l0)+12)=f
*_i64(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+92)=1
*_i64(a,uint32(l0)+28)=c
*_i64(a,uint32(l0)+36)=c
*_i64(a,uint32(l0)+44)=c
*_i64(a,uint32(l0)+52)=c
*_i32(a,uint32(l0)+60)=d
*_i32(a,uint32(l0)+100)=d
h=270582939649
*_i64(a,uint32(l0)+84)=h
*_i64(a,uint32(l0)+76)=h
*_i32(a,uint32(l0)+68)=2
*_i32(a,uint32(l0)+64)=22470592
*_u8(a,uint32(l0)+104)=uint8(d)
*_i64(a,uint32(l0)+108)=c
*_u16(a,uint32(l0)+96)=uint16(d)
b=Fn11413(m,112)
a=m.M
j=m.ExcPending
if j!=0{return
}
e=0
*_i32(a,uint32(b)+80)=e
*_i32(a,uint32(b)+8)=23248256
g=27952760
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=g
*_i32(a,uint32(b)+108)=27933704
*_i64(a,uint32(b)+100)=51539607552
i=0
*_i64(a,uint32(b)+92)=i
*_i64(a,uint32(l0)+128)=i
*_i32(a,uint32(l0)+72)=e
*_i32(a,uint32(l0)+116)=b
*_i32(a,uint32(l0)+135)=e
return
}
func Fn4869(m*base.Module,l0 int32)int32{a:=m.M
var b,g,l,n,f,o,p,c,q,h,r,s,t,u,d,i int32
var v,j,w,x,y,e,z,A,B,C,D,k int32
_=s
b= *_i32(a,uint32(l0))
if b==0{goto d
}
if b==0{goto e
}
n= *_i32(a,uint32(b)+104)
f=n
f:o=int32(*_u8(a,uint32(f)+2))
if o!=1{goto a
}
if b==0{goto g
}
p= *_i32(a,uint32(b)+104)
c=p
h:q=int32(*_u8(a,uint32(c)+2))
if q!=1{goto a
}
h= *_i32(a,uint32(c)+4)
r= *_i32(a,uint32(h)+16)
s=Fn36453(m,b,h+20,r,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=0
*_u8(a,uint32(c)+2)=uint8(u)
d= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(d)+4)
if i&64!=0{goto a
}
v= *_i32(a,uint32(d))
j=v-1
*_i32(a,uint32(d))=j
if j!=0{goto a
}
if i&128!=0{goto i
}
Fn11415(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
a:x=int32(*_u8(a,uint32(f)))
if x!=0{goto c
}
if b==0{goto j
}
y= *_i32(a,uint32(b)+104)
e=y
k:Fn36509(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=int32(*_u8(a,uint32(e)))
if A==1{goto l
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
m:C=int32(*_u8(a,uint32(e)))
if C==1{goto n
}
Fn11415(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:k=0
*_i32(a,uint32(l0))=k
return k
d:g=0
Fn10898(m,g,2,8883298,g)
a=m.M
l=m.ExcPending
if l==0{return-1
}
b:return 0
e:f=0
goto f
g:c=0
goto h
i:Fn38023(m,d)
a=m.M
goto a
j:e=0
goto k
l:Fn38023(m,b)
a=m.M
goto m
n:Fn38023(m,e)
a=m.M
goto c
}
func Fn5275(m*base.Module,l0 int32){a:=m.M
var i,s,b,j,t,g,u,v,w,k,l,x,n,y,c,o int32
var z,p,d,e,A,B,C,D,h,f,E,F,G,q,r int32
i= *_i32(a,uint32(l0)+68)
if i!=0{goto f
}
g:x= *_i32(a,uint32(l0)+320)
if x==0{goto c
}
n= *_i32(a,uint32(l0)+124)
if n==0{goto c
}
y= *_i32(a,uint32(l0)+120)
c=y
o=n<<5
h:z=int32(*_u8(a,uint32(c+8)))
if z==0{goto a
}
p= *_i32(a,uint32(c))
d= *_i32(a,uint32(p)+36)
if d==0{goto a
}
e= *_i32(a,uint32(d))
if e==0{h=d
goto d
}
A=int32(*_u8(a,uint32(e)+6))
if A&16!=0{h=d
goto d
}
B= *_i32(a,uint32(e)+84)
Fn5226(m,B,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(p)+36)
h=D
d:f= *_i32(a,uint32(h)+4)
if f==0{goto a
}
E=int32(*_u8(a,uint32(f)+6))
if E&16!=0{goto a
}
F= *_i32(a,uint32(f)+84)
Fn5226(m,F,f)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
a:q=32
r=o-q
if r!=0{c=c+q
o=r
goto h
}
c:return
f:s= *_i32(a,uint32(l0)+64)
b=s
j=i<<5
i:t=int32(*_u8(a,uint32(b+8)))
if t==0{goto e
}
g= *_i32(a,uint32(b))
u=int32(*_u8(a,uint32(g)+6))
if u&16!=0{goto e
}
v= *_i32(a,uint32(g)+84)
Fn5226(m,v,g)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
e:k=32
l=j-k
if l!=0{b=b+k
j=l
goto i
}
goto g
b:return
}
func Fn5285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,r,s,d,j,e,c,t,k,l,n,u,v,b,w,x int32
var y,f,o,z,g,p,h,A,B,q,C,D int32
var E int64
_,_=w,x
i= *(*int32)(unsafe.Add(a,_consts[39]))
if i!=0{goto d
}
e:Fn13313(m,27990432)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f:g= *(*int32)(unsafe.Add(a,_consts[40]))
if g==0{goto g
}
C= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[40]))=C
Fn11415(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto f
d:r= *(*int32)(unsafe.Add(a,_consts[41]))
s= *(*int32)(unsafe.Add(a,_consts[42]))
d=0
j=i
e=r
c=s
h:if e&4!=0{goto i
}
t= *_i32(a,uint32(c)+16)
k=d
l=t
n=c+32
j:u=int32(*_u8(a,uint32(c)+8))
switch u{case 0:f=e
goto b
default:case 4:goto k
}
l:v=m.G0
b=v-272
m.G0=b
*_i32(a,uint32(b)+136)=0
w=Fn14123(m,b+140)
a=m.M
*_i32(a,uint32(b)+268)=134217732
x=Fn14121(m,l,b+136,b)
a=m.M
m.G0=b+272
y= *(*int32)(unsafe.Add(a,_consts[41]))
f=y
b:o=j-1
if o!=0{d=k
j=o
e=f
c=n
goto h
}
goto e
i:k=d+1
l=d
n=c+16
goto j
k:E= *_i64(a,uint32(c))
if E==0{f=e
goto b
}
goto l
a:return 0
g:p= *(*int32)(unsafe.Add(a,_consts[43]))
if p!=0{goto m
}
c:return 0
m:h=p
n:A= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[43]))=A
Fn11415(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[43]))
if q!=0{h=q
goto n
}
goto c
goto c
}
func Fn5351(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,k,l,d,b,n,o,p,q,e,f,r,s int32
var t,u,v,w,x,g,y,z,A,B,C,D,E int32
_=w
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0)+28)
if k!=0{goto f
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
n= *_i32(a,uint32(b)+60)
if n==0{goto g
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+56)
if f!=0{goto h
}
u=int32(*_u8(a,uint32(b)+16))
if u&16!=0{g=e
goto c
}
i:v= *(*int32)(unsafe.Add(a,_consts[44]))
w=Fn11991(m,v,0,8725150,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
g:o= *_i32(a,uint32(d)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(c))=p+20
Fn13876(m,0,9022203,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
c:y= *_i32(a,uint32(g)+20)
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto j
}
D=Fn37990(m,b+32,9432357)
a=m.M
if D!=0{goto k
}
d: *_i32(a,uint32(l1)+8)=2
goto b
h:r=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto i
}
t= *_i32(a,uint32(b))
g=t
goto c
j:B=int32(*_u8(a,uint32(b)+16))
C=B&239
*_u8(a,uint32(b)+16)=uint8(C)
*_i32(a,uint32(l1)+8)=3
goto b
k:Fn5343(m,b,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
goto d
}
func Fn5352(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,k,l,d,b,n,o,p,q,e,f,r,s int32
var t,u,v,w,x,g,y,z,A,B,C,D,E int32
_=w
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0)+28)
if k!=0{goto f
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
n= *_i32(a,uint32(b)+60)
if n==0{goto g
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e)+56)
if f!=0{goto h
}
u=int32(*_u8(a,uint32(b)+16))
if u&16!=0{g=e
goto c
}
i:v= *(*int32)(unsafe.Add(a,_consts[44]))
w=Fn11991(m,v,0,8725150,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
g:o= *_i32(a,uint32(d)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(c))=p+20
Fn13876(m,0,9022203,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
c:y= *_i32(a,uint32(g)+24)
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto j
}
D=Fn37990(m,b+32,9432357)
a=m.M
if D!=0{goto k
}
d: *_i32(a,uint32(l1)+8)=2
goto b
h:r=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto i
}
t= *_i32(a,uint32(b))
g=t
goto c
j:B=int32(*_u8(a,uint32(b)+16))
C=B&239
*_u8(a,uint32(b)+16)=uint8(C)
*_i32(a,uint32(l1)+8)=3
goto b
k:Fn5343(m,b,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
goto d
}
func Fn5543(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,l,f,h,i,n,o,p,q,r,j,s,g,t,u,v int32
var w,b,c,x,k,y,z,d int32
_,_=q,v
e=0
l=m.G0
f=l-16
m.G0=f
h= *_i32(a,uint32(l1)+16)
if 1073741822<uint32(h){d=e
goto b
}
i=l1+20
n=Fn37997(m,i)
a=m.M
if n!=h{goto c
}
g=Fn11465(m,2,h,3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(f))=i
v=Fn22878(m,u<<1+3,g,9572071,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=Fn37997(m,g)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto d
}
e:y=0
*_u8(a,uint32(k+b))=uint8(y)
Fn11415(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=c
b:m.G0=f+16
return d
c:o=int32(*_u8(a,uint32(l0)+18))
switch o-1{case 0:case 1:goto f
default:d=e
goto b
}
j=0
Fn10898(m,j,2,8582302,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=e
goto b
f:p= *(*int32)(unsafe.Add(a,_consts[44]))
q=Fn11991(m,p,0,8582302,0)
a=m.M
r=m.ExcPending
if r==0{d=e
goto b
}
a:return 0
d:base.MemoryCopy(m,k,g,b)
goto e
}
func Fn5939(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,e,q,f,r,d,s,g,t,u,h,i,j,k,v int32
var w,c,x,y,l,z,A,B,C int32
var n,D,o int64
p=m.G0
b=p-16
m.G0=b
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto d
}
d=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto e
}
g=1
t=Fn11526(m,d,b+8,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
h=g
i=d
j=9
g:k=0
Fn11503(m,j,h,k,k,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
c:w=m.G0
c=w-16
m.G0=c
x=Fn14090(m,3,base.I32_wrap_i64(o),0,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[45]))=x
l= *_i32(a,uint32(c)+12)
m.G0=c+16
if l==0{goto h
}
A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
Fn5938(m,l,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:D= *_i64(a,uint32(b)+8)
o=D
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{h=0
i=0
j=e
goto g
}
a:return
e:n= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=n
o=n
goto c
h: *_i32(a,uint32(l1)+8)=2
z= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[46]))=z
goto b
}
func Fn5999(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,b,t,g,u,c,v,h,w,x,d,y,i,z,A int32
var j,k,l,n,o,p,B,C,D,E int32
var F,q,G,e,r,H int64
f=0
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto d
}
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
h=1
w=Fn11526(m,c,b+24,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{j=c
k=h
goto f
}
g:d=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==4{goto h
}
i=2
z=Fn11526(m,d,b+16,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto i
}
j=d
k=i
f:l=j
n=k
o=9
j:p=0
Fn11503(m,o,n,p,p,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
return
c:r= *_i64(a,uint32(b)+24)
if e<r{goto k
}
D=Fn5952(m,r,e,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
*_i32(a,uint32(l1)+8)=4
H= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=H
goto b
i:G= *_i64(a,uint32(b)+16)
e=G
goto c
d:g=2
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{l=f
n=f
o=1
goto j
}
a:return
e:F= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=F
goto g
h:q= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=q
e=q
goto c
k:Fn11511(m,1,9512659,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn6289(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,f,b,n,o,p,g,q,r,h,s,t,e,u,v,w int32
var i,c,d,x,j,y,k int32
l=m.G0
f=16
b=l-f
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+12
if o==8{goto c
}
g=0
d:q=Fn11539(m,n,g,9242667,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto a
}
h= *_i32(a,uint32(b)+12)
s=int32(*_u8(a,uint32(h)+8))
if s!=8{goto a
}
t= *_i32(a,uint32(h))
e= *_i32(a,uint32(t-8))
if e==0{goto a
}
u=Fn6590(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u<0{goto a
}
w= *_i32(a,uint32(e)+88)
if w<=0{goto a
}
i= *_i32(a,uint32(e)+8)
c= *_i32(a,uint32(i)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1))=d
y=0
*_u8(a,uint32(c+j))=uint8(y)
k=262
g: *_i32(a,uint32(l1)+8)=k
m.G0=b+16
return
a:k=2
goto g
c:g=l0+f
goto d
b:return
e:base.MemoryCopy(m,j,i+20,c)
goto f
}
func Fn6359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,b,u,f,v,c,w,g,x,y,d,z,h,A,B int32
var i,j,k,l,n,o,C,D,E,p int32
var q,F,r,G,s,H int64
e=0
q=0
t=m.G0
b=t-32
m.G0=b
*_i64(a,uint32(b)+24)=q
*_i64(a,uint32(b)+16)=q
u= *_i32(a,uint32(l0)+28)
if u!=2{goto c
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto d
}
g=1
x=Fn11526(m,c,b+24,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{i=c
j=g
goto e
}
f:d=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto g
}
h=2
A=Fn11526(m,d,b+16,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto h
}
i=d
j=h
e:k=i
l=j
n=9
i:o=0
Fn11503(m,n,l,o,o,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p= -1
j:m.G0=b+32
return p
b:H= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=H
*_i64(a,uint32(b)+8)=s
D=Fn6514(m,l1,0,l3,l2,8796888,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l4))=D
p=0
goto j
h:G= *_i64(a,uint32(b)+16)
s=G
goto b
c:f=2
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v==0{k=e
l=e
n=1
goto i
}
a:return 0
d:F= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=F
goto f
g:r= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=r
s=r
goto b
}
func Fn6515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,d,n,o,b,p,f,q,r,s,t,u,v,e,g,w int32
var h,x,i,y,j,z,A,B,k,C,c int32
l=m.G0
d=l-16
m.G0=d
n=int32(*_u8(a,uint32(l0)+116))
if n!=1{goto c
}
o=int32(*_u8(a,uint32(l1)+8))
if o&254!=4{goto c
}
b=Fn13655(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f=b+20
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto d
}
s= *_i32(a,uint32(b)+16)
t=Fn11472(m,f,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l2))=t
v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=v
e=1
g= *_i32(a,uint32(b)+4)
if g&64!=0{c=e
goto a
}
w= *_i32(a,uint32(b))
h=w-1
*_i32(a,uint32(b))=h
if h!=0{c=e
goto a
}
if g&128!=0{goto e
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=e
a:m.G0=d+16
return c
c:i=Fn6517(m,l0,l1,d+8,d+12)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
j= *_i32(a,uint32(d)+8)
z= *_i32(a,uint32(d)+12)
A=Fn6518(m,l0,l2,l3,j,z)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A==0{goto f
}
k=1
if i==0{c=k
goto a
}
Fn11415(m,j)
a=m.M
C=m.ExcPending
if C==0{c=k
goto a
}
b:return 0
d: *_i32(a,uint32(l2))=f
r= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=r
c=0
goto a
e:Fn38023(m,b)
a=m.M
c=e
goto a
f:c=i
goto a
}
func Fn6537(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,c,r,i,s,k,z,e,A,t,B,l,C,D,f,E int32
var F,b,G,u,v,H,d,n,I,J,o,K,L,N,O,P int32
var Q,w,j,p,R,g,S,x,T,q,U,V,h int32
var W int64
var X float64
y=m.G0
c=y-32
m.G0=c
*_i32(a,uint32(l1)+8)=2
*_i32(a,uint32(c)+28)=0
r=9836296
i=c+28
if l0!=0{k=l0
goto e
}
s= *_i32(a,uint32(i))
if s!=0{k=s
goto e
}
f=0
c:if f!=0{goto f
}
g:m.G0=c+32
return
e:z=Fn38005(m,k,r)
a=m.M
e=z+k
A=int32(*_u8(a,uint32(e)))
if A==0{goto h
}
B=Fn37992(m,e,r)
a=m.M
l=B+e
C=int32(*_u8(a,uint32(l)))
if C!=0{goto i
}
*_i32(a,uint32(i))=0
f=e
goto c
h:t=0
*_i32(a,uint32(i))=t
f=t
goto c
i:D=0
*_u8(a,uint32(l))=uint8(D)
*_i32(a,uint32(i))=l+1
f=e
goto c
f:E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
b=f
j:G=int32(*_u8(a,uint32(b)))
if G==35{goto b
}
u=58
v=Fn37989(m,b,u)
a=m.M
H=int32(*_u8(a,uint32(v)))
if H==u{goto k
}
d=0
l:if d!=0{goto m
}
Fn11571(m,l1,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:w=9836296
j=c+28
p= *_i32(a,uint32(j))
if p!=0{goto n
}
h=0
d:if h!=0{b=h
goto j
}
goto g
a:return
k:d=v
goto l
m:n=d+1
I=int32(*_i8(a,uint32(d)+1))
if 57<I{goto o
}
J=Fn37997(m,n)
a=m.M
o=0
K=Fn13637(m,n,J,c+16,c+8,o,o,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
switch K-4{case 0:goto p
case 1:goto q
default:}
o:Fn11555(m,l1,b,d-b,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
q:X= *_f64(a,uint32(c)+8)
Fn11553(m,l1,b,d-b,X)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
p:W= *_i64(a,uint32(c)+16)
Fn11550(m,l1,b,d-b,W)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
n:R=Fn38005(m,p,w)
a=m.M
g=R+p
S=int32(*_u8(a,uint32(g)))
if S==0{goto r
}
T=Fn37992(m,g,w)
a=m.M
q=T+g
U=int32(*_u8(a,uint32(q)))
if U!=0{goto s
}
*_i32(a,uint32(j))=0
h=g
goto d
r:x=0
*_i32(a,uint32(j))=x
h=x
goto d
s:V=0
*_u8(a,uint32(q))=uint8(V)
*_i32(a,uint32(j))=q+1
h=g
goto d
}
func Fn6568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,h,i,d,j,k,l,n,o,p,q,r,s,t,u int32
var e,v,f,w,x,y,z,c int32
var A int64
_=s
g=m.G0
b=g-32
m.G0=b
h=Fn6499(m,l2,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto b
}
d= *_i32(a,uint32(b)+12)
if d!= -1{goto c
}
j=int32(*_u8(a,uint32(l2)+186))
if j!=1{goto c
}
*_i32(a,uint32(b)+24)=1
e:p=int32(*_u16(a,uint32(l2)+148))
if p==0{goto f
}
r= *_i32(a,uint32(l3))
s=Fn13302(m,r,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
d:m.G0=b+32
return c
b:y=int32(*_u16(a,uint32(l2)+148))
if y==0{goto g
}
Fn11567(m,l3,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h:c= -1
goto d
a:return 0
i:u=int32(*_u8(a,uint32(b)+25))
if u==0{goto b
}
e= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(e))
f=v-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
w= *_i32(a,uint32(b)+16)
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
c:k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=k
n=Fn6567(m,l2,d,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<0{goto i
}
goto e
f:q= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=q
A= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=A
c=0
goto d
g: *_i32(a,uint32(l1)+8)=2
goto h
}
func Fn6577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,h,i,d,j,k,l,n,o,p,q,r,s,t,u int32
var v,e,w,f,x,y,z,A,c int32
var B int64
_,_=l,t
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+16)=2
h=Fn6499(m,l2,b+28)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h<0{goto c
}
d= *_i32(a,uint32(b)+28)
if d<0{goto d
}
o=Fn6576(m,l2,b+8,base.I64_extend_i32_u(d),l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto e
}
v=int32(*_u8(a,uint32(b)+17))
if v==0{goto c
}
e= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(e))
f=w-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
x= *_i32(a,uint32(b)+8)
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z=int32(*_u16(a,uint32(l2)+148))
if z==0{goto f
}
Fn11567(m,l3,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g:c= -1
b:m.G0=b+32
return c
a:return 0
d:j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto h
}
k= *_i32(a,uint32(l3))
l=Fn13302(m,k,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
goto b
h: *_i32(a,uint32(l1)+8)=2
c=0
goto b
e:q=int32(*_u16(a,uint32(l2)+148))
if q==0{goto i
}
s= *_i32(a,uint32(l3))
t=Fn13302(m,s,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
goto b
i:r= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=r
B= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=B
c=0
goto b
f: *_i32(a,uint32(l1)+8)=2
goto g
}
func Fn6598(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,n,o,p,q,b,e,r,s,f,c,t,g,h,i int32
var u,j,v,k,w int32
l=int32(*_u8(a,uint32(l1)+8))
if l==6{goto d
}
p=Fn13655(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
b:e= *_i32(a,uint32(l0)+136)
if e==0{goto e
}
r= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(e)+16)
f=r+s
c=Fn11462(m,(f+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
h= *_i32(a,uint32(e)+16)
if h!=0{goto f
}
g:i= *_i32(a,uint32(b)+16)
if i!=0{goto h
}
i:u=0
*_u8(a,uint32(f+g))=uint8(u)
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto c
}
v= *_i32(a,uint32(b))
k=v-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
if j&128!=0{goto j
}
Fn11415(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:return c
d:d= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(d)+4))
if n&64!=0{b=d
goto b
}
o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
b=d
goto b
a:return 0
e:return b
f:base.MemoryCopy(m,g,e+20,h)
goto g
h:base.MemoryCopy(m,g+h,b+20,i)
goto i
j:Fn38023(m,b)
a=m.M
return c
}
func Fn7018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,e,i,j,k,l,n,o,f,p,c,q,d,r,g int32
var s,t,u,v,w int32
var x int64
_=v
h=m.G0
b=h-16
m.G0=b
e= *_i32(a,uint32(l2)+uint32(_consts[48]))
i= *_i32(a,uint32(l2))
j=int32(*_u8(a,uint32(i)+186))
*_u8(a,uint32(e)+186)=uint8(j)
k= *_i32(a,uint32(l2)+uint32(_consts[49]))
l=Fn6550(m,e,b,k,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l2))
f=int32(*_u16(a,uint32(o)+148))
if l== -1{goto c
}
if f&65535!=1{goto d
}
u= *_i32(a,uint32(l2)+uint32(_consts[50]))
v=Fn13301(m,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
a:return
c:if f&65535!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
d:c= *_i32(a,uint32(b))
q=int32(*_u8(a,uint32(b)+8))
if q!=10{goto f
}
d= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1)+4)=r
*_i32(a,uint32(l1))=d
if g&65280!=0{goto g
}
h:Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:x= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=c
goto b
g:s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
goto h
}
func Fn7218(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,C,b,l,D,E,n,F,o,G,p,H,q,h,I,r int32
var d,J,s,K,i,j,t,u,v,e,w,f,x,L,c,N int32
var O,P,Q,R,S,T,U,g,V,W,y,z,A,B,X int32
var Y int64
_=O
k=0
C= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(C-16))
if b==k{goto f
}
o=1
G= *_i32(a,uint32(l0)+28)
if G!=o{goto g
}
h=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I!=8{goto d
}
r= *_i32(a,uint32(h))
d= *_i32(a,uint32(r)+16)
if b!=d{goto h
}
c=r
i:N= *_i32(a,uint32(c)+12)
if N<0{goto j
}
k:R=int32(*_u8(a,uint32(c)+15))
if R&64!=0{goto l
}
g=c
m:V= *_i32(a,uint32(g))
*_i32(a,uint32(g))=V+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=g
return
b:return
f:l= *(*int32)(unsafe.Add(a,_consts[51]))
if l!=0{goto n
}
o:n=0
Fn13876(m,n,8521472,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
n:D= *_i32(a,uint32(l)+16)
E= *(*int32)(unsafe.Add(a,_consts[52]))
if D==E{goto b
}
goto o
a:return
e:Fn11503(m,z,B,y,0,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
g:p=1
Fn11502(m,p,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
q=0
y=q
z=o
A=k
B=q
goto e
d:W= *_i32(a,uint32(b)+4)
y=W+20
z=3
A=h
B=1
goto e
h:J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto p
}
v=d
q:e= *_i32(a,uint32(v)+8)
w=base.B2i32(e==b)
if e==b{f=w
goto c
}
if e!=0{v=e
goto q
}
f=w
c:x=f
r:if x==0{goto d
}
L= *_i32(a,uint32(h))
c=L
goto i
p:s= *_i32(a,uint32(d)+312)
if s==0{goto s
}
K= *_i32(a,uint32(d)+328)
i=K
j=s-1
t:t= *_i32(a,uint32(i))
u=base.B2i32(t==b)
if t==b{f=u
goto c
}
if j!=0{i=i+4
j=j-1
goto t
}
f=u
goto c
s:x=0
goto r
j:O=Fn13494(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+12)
if Q<0{goto b
}
goto k
l:Y=int64(*_u32(a,uint32(c)+8))
S=Fn13327(m,28089768,Y)
a=m.M
T= *_i32(a,uint32(S))
U= *_i32(a,uint32(T))
g=U
goto m
}
func Fn7290(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,g,q,h,e,r,s,f,t,u,v,w int32
var i,j,c,d,x,k,y int32
_=v
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
o=Fn11538(m,n,9223099,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(b)+28)
h=28093036
c:e= *_i32(a,uint32(h))
if e==0{goto d
}
r= *_i32(a,uint32(e)+8)
s=Fn37990(m,r,q+20)
a=m.M
if s!=0{h=e
goto c
}
f=e+8
e:if f==0{goto f
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(f))
c=Fn37997(m,j)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto g
}
h:y=0
*_u8(a,uint32(c+k))=uint8(y)
*_i32(a,uint32(i)+40)=262
*_i32(a,uint32(i)+32)=d
*_i32(a,uint32(g-16))=f
*_i64(a,uint32(g-12))=0
b:m.G0=b+32
return
a:return
d:f=0
goto e
f:t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=t
u= *(*int32)(unsafe.Add(a,_consts[52]))
v=Fn11991(m,u,0,8457323,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:base.MemoryCopy(m,k,j,c)
goto h
}
func Fn7299(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,N,O,v,P,Q,R,S,T,U,V,W,h,d,w int32
var p,i,x,q,y,X,j,f,z,k,A,B,C,r,D,e int32
var s,l,E,t,F,Y,n,g,G,o,H,I,J,u,K,c int32
var Z,aa,ab int32
var ac,ad int64
_=R
L=m.G0
b=L-112
m.G0=b
N= *_i32(a,uint32(l0)+28)
if N!=0{goto c
}
v= *_i32(a,uint32(l0)+16)
P=int32(*_u8(a,uint32(v-24)))
if P!=10{goto d
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if T==0{goto e
}
f:h=b+20
*_i32(a,uint32(h)+24)=0
*_i64(a,uint32(h)+16)=3285377520
*_i64(a,uint32(h)+8)=1167088121787636990
*_i64(a,uint32(h))= -1167088121787636991
d=b+20
w=32
p=v-w
i=4
x=0
q= *_i32(a,uint32(d)+20)
y=q+w
*_i32(a,uint32(d)+20)=y
X= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=X+base.B2i32(uint32(y)<uint32(q))+x
j=int32(uint32(q)>>3)&63
f=64-j
if uint32(f)<=uint32(i){goto g
}
C=j
r=x
h:D=i-r
if D!=0{goto i
}
j:e=b+20
s=27996681
l=16
E=0
t= *_i32(a,uint32(e)+20)
F=t+128
*_i32(a,uint32(e)+20)=F
Y= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=Y+base.B2i32(uint32(F)<uint32(t))+E
n=int32(uint32(t)>>3)&63
g=64-n
if uint32(g)<=uint32(l){goto k
}
J=n
u=E
l:K=l-u
if K!=0{goto m
}
n:Fn9192(m,b,b+20)
a=m.M
c=Fn11439(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+16)=20
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
aa=0
*_u8(a,uint32(c)+40)=uint8(aa)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
ac= *_i64(a,uint32(b))
*_i64(a,uint32(c)+20)=ac
ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+28)=ad
ab= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+36)=ab
b:m.G0=b+112
return
c:Fn11501(m)
a=m.M
O=m.ExcPending
if O==0{goto b
}
a:return
d:Q= *(*int32)(unsafe.Add(a,_consts[52]))
R=Fn11970(m,Q,8522370,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
e:U=Fn5951(m,27996681,16,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto b
}
W=1
*(*uint8)(unsafe.Add(a,_consts[53]))=uint8(W)
goto f
g:z=b+48
if f!=0{goto o
}
p:Fn9191(m,d,z)
a=m.M
if uint32(j^127)<uint32(i){goto q
}
B=f
r:C=0
r=B
goto h
o:base.MemoryCopy(m,z+j,p,f)
goto p
q:k=f
s:Fn9191(m,d,p+k)
a=m.M
A=k- -64
if uint32(k+127)<uint32(i){k=A
goto s
}
B=A
goto r
i:base.MemoryCopy(m,d+C+28,p+r,D)
goto j
k:G=b+48
if g!=0{goto t
}
u:Fn9191(m,e,G)
a=m.M
if uint32(n^127)<uint32(l){goto v
}
I=g
w:J=0
u=I
goto l
t:base.MemoryCopy(m,G+n,s,g)
goto u
v:o=g
x:Fn9191(m,e,s+o)
a=m.M
H=o- -64
if uint32(o+127)<uint32(l){o=H
goto x
}
I=H
goto w
m:base.MemoryCopy(m,e+J+28,s+u,K)
goto n
}
func Fn7424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,e,b,j,f,k,l,n,o,p,q,r,g,s,h,t int32
var c int32
var d int64
i=m.G0
e=16
b=i-e
m.G0=b
*_i32(a,uint32(b)+12)=0
if l5!=e{goto c
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if j&1==0{goto c
}
f=0
Fn13876(m,f,8767830,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= -1
b:m.G0=b+16
return c
c:l= *(*int32)(unsafe.Add(a,_consts[54]))
if l==2{goto f
}
if l5==8{goto d
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if o&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
p=m.ExcPending
if p==0{c= -1
goto b
}
a:return 0
f:Fn7367(m,2,8875545)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c= -1
goto b
d:d=Fn37979(m,l1+20,b+12,10)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d!=32{goto g
}
h:g= *_i32(a,uint32(b)+12)
if g==0{goto e
}
if uint64(d-257)<18446744073709551381{goto e
}
s=int32(*_u8(a,uint32(g)))
if s==0{goto i
}
e:h=0
Fn10898(m,h,2,9380947,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
goto b
g:Fn10898(m,8729643,8192,9043641,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto h
i: *(*int64)(unsafe.Add(a,_consts[57]))=d
c=0
goto b
}
func Fn7471(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,b,r,s,t,u,d,v,f,g,w,h,i,j,x int32
var k,l,c,y,n,e,o,z,A,B,C,D,E int32
p=0
q=m.G0
b=q-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(p)
r=1
*_u8(a,uint32(b)+14)=uint8(r)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
*_i32(a,uint32(b)+4)=b+14
t=Fn11538(m,s,9140253,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
d= *_i32(a,uint32(l0)+16)
v=int32(*_u8(a,uint32(b)+14))
if v==1{goto e
}
h= *_i32(a,uint32(d-72))
if h!=0{goto f
}
g:j=0
Fn13876(m,j,9022258,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c:z= *_i32(a,uint32(d-68))
A=int32(*_u8(a,uint32(z)+24))
B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
D=int32(*_u8(a,uint32(b)+15))
Fn7472(m,o,D,base.B2i32(A==2),l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:k= *_i32(a,uint32(f))
if k==0{goto d
}
l= *_i32(a,uint32(k)+12)
if l==0{goto d
}
c=l
j:y= *_i32(a,uint32(c)+4)
if y==1{goto k
}
n= *_i32(a,uint32(c)+24)
if n!=0{c=n
goto j
}
d:e=0
l:if e!=0{o=e
goto c
}
goto h
e:f= *_i32(a,uint32(d-68))
if f!=0{goto i
}
g=0
Fn13876(m,g,9022258,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:i= *_i32(a,uint32(h))
if i!=0{o=i
goto c
}
goto g
k:e=c
goto l
}
func Fn7543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,h,c,i,b,j,k,l,n,o,p,q,r,s,t,f int32
var u,v,w,x,y,z,A,B,C,d,D,E,g,F int32
_,_,_=k,q,B
e=0
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l3)+32)
b=Fn15378(m,i,e,9205761,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn15399(m,l3,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l1!=0{goto c
}
d:if l2!=1{goto b
}
o=Fn7534(m,b,8991167)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn15420(m,b,o,8796988,8879606)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=c+16
return b
a:return 0
e:s=Fn13668(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
f=8905609
g:Fn15427(m,b,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l2!=1{goto b
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=0
Fn7537(m,b,w,v,c+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+8)
z=Fn7534(m,b,8991167)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn15420(m,b,z,8922776,y+20)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d= *_i32(a,uint32(c)+8)
if d==0{goto b
}
D=int32(*_u8(a,uint32(d)+4))
if D&64!=0{goto b
}
E= *_i32(a,uint32(d))
g=E-1
*_i32(a,uint32(d))=g
if g!=0{goto b
}
Fn11415(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
c:n=int32(*_u8(a,uint32(l1)+8))
if n!=1{goto e
}
goto d
f:f=8879606
goto g
}
func Fn7705(m*base.Module,l0 int32){a:=m.M
var d,o,p,q,e,r,s,t,u,c,f,v,w,g,x,y int32
var z,h,A,i,B,j,C,k,D,l,E,F,G,b,H,I int32
var n,J,K,L int32
d= *_i32(a,uint32(l0)+4)
if d!=0{goto d
}
e:e= *_i32(a,uint32(l0)+48)
if e!=0{goto f
}
g:u= *_i32(a,uint32(l0)+20)
if u!=0{goto h
}
i:h= *_i32(a,uint32(l0)+60)
if h!=0{goto j
}
k:i= *_i32(a,uint32(l0)+64)
if i!=0{goto l
}
m:j= *_i32(a,uint32(l0))
if j!=0{goto n
}
o:k= *_i32(a,uint32(l0)+68)
if k!=0{goto p
}
q:l= *_i32(a,uint32(l0)+72)
if l!=0{goto r
}
c:b= *_i32(a,uint32(l0)+92)
if b==0{goto b
}
H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{goto b
}
I= *_i32(a,uint32(b))
n=I-1
*_i32(a,uint32(b))=n
if n!=0{goto b
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:Fn13803(m,l0+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11415(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
d:Fn13313(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+4)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q==0{goto e
}
a:return
f:Fn13313(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+48)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto g
h:c=0
f=0
s:v= *_i32(a,uint32(l0)+16)
Fn13803(m,v+c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=f+1
x= *_i32(a,uint32(l0)+20)
if uint32(g)<uint32(x){c=c+16
f=g
goto s
}
y= *_i32(a,uint32(l0)+16)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto i
j:Fn11415(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto k
l:Fn11415(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto m
n:Fn7666(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto o
p:Fn15129(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto q
r:Fn13313(m,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+72)
Fn11459(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
goto c
}
func Fn7731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,r,b,e,h,i,n,o,s,l,f,g,t,p,u,c int32
var d,j,v,w,q,x,y int32
k=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+8)=k
if l1==k{c=l0
d=k
goto a
}
e= *_i32(a,uint32(l1)+8)
if l0!=0{c=l0
d=e
goto a
}
h=0
i= *_i32(a,uint32(l1)+4)
if i==h{c=h
d=e
goto a
}
n= *_i32(a,uint32(i)+40)
if n==0{goto e
}
l=n
f:f=Fn37997(m,l)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
p=g+20
if f!=0{goto g
}
h:u=0
*_u8(a,uint32(f+p))=uint8(u)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=g
c=b
d=e
a:j=Fn7580(m,d,c,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn13803(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if j==0{goto c
}
q= *_i32(a,uint32(j)+8)
if q!=0{goto i
}
d:Fn15424(m,j,l2)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:m.G0=b+16
return j
e:o= *_i32(a,uint32(i)+36)
if o==0{c=h
d=e
goto a
}
s=int32(*_u8(a,uint32(i)+4))
if s!=0{c=h
d=e
goto a
}
l=o
goto f
b:return 0
g:base.MemoryCopy(m,p,l,f)
goto h
i:x=Fn37990(m,q,9205761)
a=m.M
if x!=0{goto c
}
goto d
goto d
}
func Fn7864(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,ck,ay,j,k,d,cl,h,az,W,aA,cm,aB,A,r,aC int32
var cn,X,aD,aE,aF,B,co,aG,aH,Y,aI,cp,aJ,C,s,aK int32
var cq,Z,aL,aM,aN,D,cr,aO,aP,aa,aQ,cs,aR,E,t,aS int32
var ct,ab,aT,aU,aV,F,cu,aW,aX,ac,aY,cv,aZ,G,u,a0 int32
var cw,ad,a1,a2,a3,cx,a4,cy,a5,g,i,ae,l,a6,a7,a8 int32
var a9,af,ba,bb,bc,ag,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,bq,br,H,I,ah,J,ai,bs,bt,cz,aj,bu,bv int32
var v,K,L,ak,bw,al,bx,by,bz,bA,bB,n,N,bC,e,cA int32
var bD,cB,bE,cC,bF,cD,bG,cE,bH,cF,bI,cG,bJ,cH,cI,bK int32
var bL,bM,f,bN,am,bO,cJ,bP,O,w,bQ,cK,an,bR,bS,bT int32
var P,cL,bU,bV,ao,bW,cM,bX,Q,x,bY,cN,ap,bZ,b0,b1 int32
var R,cO,b2,b3,aq,b4,cP,b5,S,y,b6,cQ,ar,b7,b8,b9 int32
var T,cR,ca,cb,as,cc,cS,cd,U,z,ce,cT,at,cf,cg,ch int32
var cU,b,o,cV,cW,V,cX,au,av,p,cY,cZ,aw,ci,c0,c1 int32
var ax,c2,cj,c3,c4,q int32
_,_,_,_,_,_,_,_=cn,cq,ct,cw,cK,cN,cQ,cT
c=0
ck=m.G0
ay=16
j=ck-ay
m.G0=j
k=l1+20
d=j+12
cl=m.G0
h=cl-ay
switch c{case 0:goto k
case 1:goto l
default:}
*(*int32)(unsafe.Add(a,_consts[45]))=5
o= -1
b:if o!=0{goto m
}
cW= *_i32(a,uint32(l1)+16)
if uint32(cW)<=255{goto n
}
o:au=0
av= *(*int32)(unsafe.Add(a,_consts[58]))
p= -10000-av
*_i32(a,uint32(l2)+8)=p
*(*int32)(unsafe.Add(a,_consts[59]))=p
if av== -10026{q=au
goto c
}
if av== -10006{q=au
goto c
}
if p<= -10001{goto p
}
cZ=Fn37789(m,p)
a=m.M
aw=cZ
q:if aw!=0{goto r
}
ci=9844351
s: *_i32(a,uint32(j)+8)=ci
*_i32(a,uint32(j)+4)=p
*_i32(a,uint32(j))=9060030
Fn10898(m,0,2,8631619,j)
a=m.M
c0=m.ExcPending
if c0!=0{goto f
}
q=au
c:m.G0=j+16
return q
a:o=b
goto b
l:a4=int32(*_u8(a,uint32(k)))
if a4==58{goto t
}
a5=k
u:g=0
i=a5
ae=a4
l= -1
v:a6=0
if base.B2i32(ae&255==58)&base.B2i32(l<a6)==a6{goto w
}
ag=1
bd=0
*_u16(a,uint32(h|g&7<<(uint(ag)%32)))=uint16(bd)
be=i+ag
bf=int32(*_u8(a,uint32(i)+1))
if bf==bd{goto x
}
if g!=7{bK=bf
bL=be
bM=g
goto g
}
y:o=0
goto b
k:az=int32(*_i8(a,uint32(k)))
W=az-48
if 9<uint32(W){b=c
goto a
}
aA=int32(*_i8(a,uint32(k)+1))
if 9<uint32(aA-48){goto z
}
if az==48{b=c
goto a
}
cm=int32(*_i8(a,uint32(k)+2))
aB=48
A=cm-aB
r=10
aC=W*r+aA-aB
cn=base.B2i32(uint32(A)<uint32(r))
if uint32(A)<uint32(r){goto A
}
X=aC
B:if 255<uint32(X){b=c
goto a
}
if uint32(A)<uint32(r){goto C
}
aD=2
D:aE=X
aF=aD
E: *_u8(a,uint32(d))=uint8(aE)
B=k+aF
co=int32(*_u8(a,uint32(B)))
if co!=46{b=c
goto a
}
aG=B+1
aH=int32(*_i8(a,uint32(aG)))
Y=aH-48
if 9<uint32(Y){b=c
goto a
}
aI=int32(*_i8(a,uint32(B)+2))
if 9<uint32(aI-48){goto F
}
if aH==48{b=c
goto a
}
cp=int32(*_i8(a,uint32(B)+3))
aJ=48
C=cp-aJ
s=10
aK=Y*s+aI-aJ
cq=base.B2i32(uint32(C)<uint32(s))
if uint32(C)<uint32(s){goto G
}
Z=aK
H:if 255<uint32(Z){b=c
goto a
}
if uint32(C)<uint32(s){goto I
}
aL=2
J:aM=Z
aN=aL
K: *_u8(a,uint32(d)+1)=uint8(aM)
D=aN+aG
cr=int32(*_u8(a,uint32(D)))
if cr!=46{b=c
goto a
}
aO=D+1
aP=int32(*_i8(a,uint32(aO)))
aa=aP-48
if 9<uint32(aa){b=c
goto a
}
aQ=int32(*_i8(a,uint32(D)+2))
if 9<uint32(aQ-48){goto L
}
if aP==48{b=c
goto a
}
cs=int32(*_i8(a,uint32(D)+3))
aR=48
E=cs-aR
t=10
aS=aa*t+aQ-aR
ct=base.B2i32(uint32(E)<uint32(t))
if uint32(E)<uint32(t){goto M
}
ab=aS
N:if 255<uint32(ab){b=c
goto a
}
if uint32(E)<uint32(t){goto O
}
aT=2
P:aU=ab
aV=aT
Q: *_u8(a,uint32(d)+2)=uint8(aU)
F=aV+aO
cu=int32(*_u8(a,uint32(F)))
if cu!=46{b=c
goto a
}
aW=F+1
aX=int32(*_i8(a,uint32(aW)))
ac=aX-48
if 9<uint32(ac){b=c
goto a
}
aY=int32(*_i8(a,uint32(F)+2))
if uint32(aY-48)<=9{goto R
}
a2=ac
a3=1
S: *_u8(a,uint32(d)+3)=uint8(a2)
cx=int32(*_u8(a,uint32(aW+a3)))
o=base.B2i32(cx==0)
goto b
z:aE=W
aF=1
goto E
A:X=A+aC*r
goto B
C:aD=3
goto D
F:aM=Y
aN=1
goto K
G:Z=C+aK*s
goto H
I:aL=3
goto J
L:aU=aa
aV=1
goto Q
M:ab=E+aS*t
goto N
O:aT=3
goto P
R:if aX==48{b=c
goto a
}
cv=int32(*_i8(a,uint32(F)+3))
aZ=48
G=cv-aZ
u=10
a0=ac*u+aY-aZ
cw=base.B2i32(uint32(G)<uint32(u))
if uint32(G)<uint32(u){goto T
}
ad=a0
U:if 255<uint32(ad){b=c
goto a
}
if uint32(G)<uint32(u){goto V
}
a1=2
W:a2=ad
a3=a1
goto S
T:ad=G+a0*u
goto U
V:a1=3
goto W
t:cy=int32(*_u8(a,uint32(k)+1))
if cy==58{a5=l1+21
goto u
}
o=0
goto b
X:f=0
bN=int32(*_i8(a,uint32(n)))
am=bN-48
if 9<uint32(am){b=f
goto a
}
bO=int32(*_i8(a,uint32(n)+1))
if 9<uint32(bO-48){goto Y
}
if bN==48{b=f
goto a
}
cJ=int32(*_i8(a,uint32(n)+2))
bP=48
O=cJ-bP
w=10
bQ=am*w+bO-bP
cK=base.B2i32(uint32(O)<uint32(w))
if uint32(O)<uint32(w){goto Z
}
an=bQ
aa:if 255<uint32(an){b=f
goto a
}
if uint32(O)<uint32(w){goto ab
}
bR=2
ac:bS=an
bT=bR
ad: *_u8(a,uint32(d)+12)=uint8(bS)
P=n+bT
cL=int32(*_u8(a,uint32(P)))
if cL!=46{b=f
goto a
}
bU=P+1
bV=int32(*_i8(a,uint32(bU)))
ao=bV-48
if 9<uint32(ao){b=f
goto a
}
bW=int32(*_i8(a,uint32(P)+2))
if 9<uint32(bW-48){goto ae
}
if bV==48{b=f
goto a
}
cM=int32(*_i8(a,uint32(P)+3))
bX=48
Q=cM-bX
x=10
bY=ao*x+bW-bX
cN=base.B2i32(uint32(Q)<uint32(x))
if uint32(Q)<uint32(x){goto af
}
ap=bY
ag:if 255<uint32(ap){b=f
goto a
}
if uint32(Q)<uint32(x){goto ah
}
bZ=2
ai:b0=ap
b1=bZ
aj: *_u8(a,uint32(d)+13)=uint8(b0)
R=b1+bU
cO=int32(*_u8(a,uint32(R)))
if cO!=46{b=f
goto a
}
b2=R+1
b3=int32(*_i8(a,uint32(b2)))
aq=b3-48
if 9<uint32(aq){b=f
goto a
}
b4=int32(*_i8(a,uint32(R)+2))
if 9<uint32(b4-48){goto ak
}
if b3==48{b=f
goto a
}
cP=int32(*_i8(a,uint32(R)+3))
b5=48
S=cP-b5
y=10
b6=aq*y+b4-b5
cQ=base.B2i32(uint32(S)<uint32(y))
if uint32(S)<uint32(y){goto al
}
ar=b6
am:if 255<uint32(ar){b=f
goto a
}
if uint32(S)<uint32(y){goto an
}
b7=2
ao:b8=ar
b9=b7
ap: *_u8(a,uint32(d)+14)=uint8(b8)
T=b9+b2
cR=int32(*_u8(a,uint32(T)))
if cR!=46{b=f
goto a
}
ca=T+1
cb=int32(*_i8(a,uint32(ca)))
as=cb-48
if 9<uint32(as){b=f
goto a
}
cc=int32(*_i8(a,uint32(T)+2))
if uint32(cc-48)<=9{goto aq
}
cg=as
ch=1
ar: *_u8(a,uint32(d)+15)=uint8(cg)
cU=int32(*_u8(a,uint32(ca+ch)))
b=base.B2i32(cU==0)
goto a
g:g=g+1
i=bL
ae=bK
l=bM
goto v
as:cI=int32(*_u8(a,uint32(ah)+1))
bK=cI
bL=ah+1
bM=l
goto g
d:bC=int32(*_u16(a,uint32(h)))
e=8
cA=bC<<(uint(e)%32)|int32(uint32(bC)>>(uint(e)%32))
*_u16(a,uint32(d))=uint16(cA)
bD=int32(*_u16(a,uint32(h)+2))
cB=bD<<(uint(e)%32)|int32(uint32(bD)>>(uint(e)%32))
*_u16(a,uint32(d)+2)=uint16(cB)
bE=int32(*_u16(a,uint32(h)+4))
cC=bE<<(uint(e)%32)|int32(uint32(bE)>>(uint(e)%32))
*_u16(a,uint32(d)+4)=uint16(cC)
bF=int32(*_u16(a,uint32(h)+6))
cD=bF<<(uint(e)%32)|int32(uint32(bF)>>(uint(e)%32))
*_u16(a,uint32(d)+6)=uint16(cD)
bG=int32(*_u16(a,uint32(h)+8))
cE=bG<<(uint(e)%32)|int32(uint32(bG)>>(uint(e)%32))
*_u16(a,uint32(d)+8)=uint16(cE)
bH=int32(*_u16(a,uint32(h)+10))
cF=bH<<(uint(e)%32)|int32(uint32(bH)>>(uint(e)%32))
*_u16(a,uint32(d)+10)=uint16(cF)
bI=int32(*_u16(a,uint32(h)+12))
cG=bI<<(uint(e)%32)|int32(uint32(bI)>>(uint(e)%32))
*_u16(a,uint32(d)+12)=uint16(cG)
bJ=int32(*_u16(a,uint32(h)+14))
cH=bJ<<(uint(e)%32)|int32(uint32(bJ)>>(uint(e)%32))
*_u16(a,uint32(d)+14)=uint16(cH)
if N==0{goto X
}
o=1
goto b
h:bw=1
al=h+ak<<(uint(bw)%32)
bx=(v-ak)<<(uint(bw)%32)+2
if bx!=0{goto at
}
au:if 6<v{n=K
N=L
goto d
}
by=1
bz=7-v
if bz<=by{goto av
}
bA=bz
aw:bB=bA<<1
if bB==0{n=K
N=L
goto d
}
base.MemoryFill(m,al,int32(0),bB)
n=K
N=L
goto d
e: *_u16(a,uint32(h|g&7<<1))=uint16(H)
ah=i+I
J=int32(*_u8(a,uint32(ah)))
if J==0{goto ax
}
ai=0
if g==7{b=ai
goto a
}
if J==58{goto as
}
if J!=46{b=ai
goto a
}
if base.B2i32(l<0)&base.B2i32(uint32(g)<=5)!=0{b=ai
goto a
}
bs=1
bt=g+bs
cz=0
*_u16(a,uint32(h|bt&7<<(uint(bs)%32)))=uint16(cz)
aj=bt
i:bu=0
bv=base.B2i32(J==bu)
if l<bu{n=i
N=bv
goto d
}
v=aj
K=i
L=bv
ak=l
goto h
j:bh=4
bi=bg+af<<(uint(bh)%32)
bj=int32(*_i8(a,uint32(i)+2))
bk=bj-48
if 10<=uint32(bk){goto ay
}
bm=bk
az:bn=bi<<(uint(bh)%32)+bm
bo=int32(*_i8(a,uint32(i)+3))
bp=bo-48
if 10<=uint32(bp){goto aA
}
br=bp
aB:H=bn<<4+br
I=4
goto e
aC:bg=bc-87
goto j
w:a7=base.I32_extend8_s(ae)
a8=a7-48
if 10<=uint32(a8){goto aD
}
af=a8
aE:ba=int32(*_i8(a,uint32(i)+1))
bb=ba-48
if uint32(bb)<10{bg=bb
goto j
}
bc=ba|32
if uint32(bc-97)<=5{goto aC
}
H=af
I=1
goto e
aD:a9=a7|32
if 5<uint32(a9-97){goto y
}
af=a9-87
goto aE
x:v=g
K=be
L=ag
ak=g
goto h
aF:H=bn
I=3
goto e
aG:H=bi
I=2
goto e
ay:bl=bj|32
if 5<uint32(bl-97){goto aG
}
bm=bl-87
goto az
aA:bq=bo|32
if 5<uint32(bq-97){goto aF
}
br=bq-87
goto aB
ax:if 0<=l{aj=g
goto i
}
if g==7{aj=g
goto i
}
o=0
goto b
at:base.MemoryCopy(m,al-v<<1+14,al,bx)
goto au
av:bA=by
goto aw
Y:bS=am
bT=1
goto ad
Z:an=O+bQ*w
goto aa
ab:bR=3
goto ac
ae:b0=ao
b1=1
goto aj
af:ap=Q+bY*x
goto ag
ah:bZ=3
goto ai
ak:b8=aq
b9=1
goto ap
al:ar=S+b6*y
goto am
an:b7=3
goto ao
aq:if cb==48{b=f
goto a
}
cS=int32(*_i8(a,uint32(T)+3))
cd=48
U=cS-cd
z=10
ce=as*z+cc-cd
cT=base.B2i32(uint32(U)<uint32(z))
if uint32(U)<uint32(z){goto aH
}
at=ce
aI:if 255<uint32(at){b=f
goto a
}
if uint32(U)<uint32(z){goto aJ
}
cf=2
aK:cg=at
ch=cf
goto ar
aH:at=U+ce*z
goto aI
aJ:cf=3
goto aK
m:cV= *_i32(a,uint32(j)+12)
*_i32(a,uint32(l0)+4)=cV
q=1
goto c
aL:c1= *_i32(a,uint32(V)+8)
if c1!=1{goto aM
}
cj= *_i32(a,uint32(V)+12)
if cj!=0{goto aN
}
aO:q=1
goto c
n:V=Fn14058(m,k)
a=m.M
cX=m.ExcPending
if cX!=0{goto f
}
if V!=0{goto aL
}
goto o
f:return 0
p:cY=Fn14059(m,-10000-p)
a=m.M
aw=cY
goto q
r:ci=aw
goto s
aM:ax=0
Fn10898(m,ax,2,8512472,ax)
a=m.M
c2=m.ExcPending
if c2!=0{goto f
}
q=ax
goto c
aN:c3= *_i32(a,uint32(V)+16)
c4= *_i32(a,uint32(c3))
base.MemoryCopy(m,l0+4,c4,cj)
goto aO
}
func Fn8063(m*base.Module,l0 int32)int64{a:=m.M
var u,v,g,h,i,j,k,l,n,e,w,o,x,y,b,p int32
var q,z,f,r,A,B,C,D,s int32
var c,d,E,t int64
u=Fn8039(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
g= *_i32(a,uint32(l0)+24)
if g&33554432!=0{goto d
}
l=l0
n=g
e:e= *_i32(a,uint32(u))
if n&16777216==0{goto f
}
g:o= *_i32(a,uint32(e)+20)
if o==0{goto h
}
x= *_i32(a,uint32(e)+8)
y= *_i32(a,uint32(e)+16)
b=y
p=o
c=0
q=0
i:if x&4!=0{goto j
}
z= *_i32(a,uint32(b)+24)
f=z
r=b+32
k:A=int32(*_u8(a,uint32(b)+8))
switch A{case 0:d=c
goto a
default:case 12:goto l
}
b:d=c+1
a:s=p-1
if s!=0{b=r
p=s
c=d
q=f
goto i
}
t=d
m:return t
c:return 0
d:h=l0
n:i= *_i32(a,uint32(h))
j=i-56
k= *_i32(a,uint32(i-32))
if k&33554432!=0{h=j
goto n
}
l=j
n=k
goto e
o:E=int64(*_u32(a,uint32(e)+24))
t=E
goto m
f:w=int32(*_u8(a,uint32(l)+8))
if w!=8{goto o
}
goto g
h:return 0
j:f=q
r=b+16
goto k
l:B= *_i32(a,uint32(b))
C=int32(*_u8(a,uint32(B)+8))
if C==0{d=c
goto a
}
if f==0{goto b
}
D=int32(*_u8(a,uint32(f)+20))
if D==0{d=c
goto a
}
goto b
goto b
}
func Fn8195(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,b,d,p,e,q,f,c,r,s,g,t,h,u,v int32
var w,i,x,j,k,y,l int32
var z int64
n= *_i32(a,uint32(l0)+28)
if n!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
d=b-4128
p= *_i32(a,uint32(d))
if p==0{goto d
}
f=b-4096
c= *_i32(a,uint32(f))
if c!=0{goto e
}
f:h=b-4104
u=int32(*_u8(a,uint32(h)))
if u!=0{goto g
}
h:w= *_i32(a,uint32(d))
i=Fn11218(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
switch i+1{case 0:goto i
default:case 11:goto j
}
k:k= *_i32(a,uint32(i&255<<2)+uint32(_consts[60]))
*_i32(a,uint32(l1))=k
y= *_i32(a,uint32(k)+4)
if y&64!=0{goto l
}
l=262
m: *_i32(a,uint32(l1)+8)=l
return
c:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
d:e=0
Fn13876(m,e,9022530,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
e:r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b: *_i32(a,uint32(f))=0
goto f
g:Fn13803(m,b-4112)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(h))=0
goto h
j:j=b-4088
z= *_i64(a,uint32(j))
*_i64(a,uint32(j))=z+1
goto k
i: *_i32(a,uint32(l1)+8)=2
return
l:l=6
goto m
}
func Fn8243(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,d,e,o,f,g,p,q,r,s,t,u,v int32
var c,w,h,x,y,z,i,A,j,B,C,D,E,F,G,H int32
var I,J,K int32
var L int64
_,_,_,_=q,x,C,J
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e=d-24
o= *_i32(a,uint32(e))
f= *_i32(a,uint32(o))
g=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
L=int64(*_i32(a,uint32(d-12)))
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=L
q=Fn13301(m,g,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+8)
u=Fn13257(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
if f!=0{goto c
}
d:B= *_i32(a,uint32(l1))
C=Fn13301(m,B,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn13540(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn13345(m,E,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=G
I= *_i32(a,uint32(l1))
J=Fn13301(m,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:m.G0=b+16
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return
c:c=f
f:w= *_i32(a,uint32(b))
h=c+8
x=Fn13301(m,w,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(c)+17))
if z!=0{goto g
}
h:j= *_i32(a,uint32(c)+4)
if j!=0{c=j
goto f
}
goto d
g:i= *_i32(a,uint32(h))
A= *_i32(a,uint32(i))
*_i32(a,uint32(i))=A+1
goto h
}
func Fn8612(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,v,g,w,h,i,x,j,k,l,n,y,d,o,z,A int32
var b,p,B,q,r,s,C,e,t,D,c,E,u int32
var F int64
f=1
v= *_i32(a,uint32(l0)+28)
if v!=f{goto b
}
i=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==7{goto c
}
j=6
k=i
l=9
n=1
d:Fn11503(m,l,n,0,j,k)
a=m.M
y=m.ExcPending
if y!=0{goto e
}
return
c:d= *_i32(a,uint32(i))
o= *_i32(a,uint32(d)+20)
if o!=0{goto f
}
g:return
b:g=1
Fn11502(m,g,g)
a=m.M
w=m.ExcPending
if w==0{h=0
j=h
k=0
l=f
n=h
goto d
}
e:return
f:z= *_i32(a,uint32(d)+8)
A= *_i32(a,uint32(d)+16)
b=A
p=o
h:B=int32(*_u8(a,uint32(b+8)))
if B!=0{goto i
}
u=p-1
if u!=0{b=b+(32-z<<2&16)
p=u
goto h
}
goto g
i:q= *_i32(a,uint32(b+8))
if q&65280==0{c=b
goto a
}
if q&255==10{goto j
}
e=b
k:t= *_i32(a,uint32(e))
D= *_i32(a,uint32(t))
*_i32(a,uint32(t))=D+1
c=e
a:F= *_i64(a,uint32(c))
E= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=E
*_i64(a,uint32(l1))=F
return
j:r= *_i32(a,uint32(b))
s=r+8
C=int32(*_u8(a,uint32(r)+17))
if C==0{c=s
goto a
}
e=s
goto k
}
func Fn9083(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,f,q,g,r,h,d,s,i,t,u,j,k,l,n int32
var v,w,c,x int32
var e,o int64
var y float64
p=m.G0
b=p-16
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto d
}
d=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s&254==4{c=d
goto b
}
i=1
t=Fn11530(m,d,b+12,i)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if t!=0{goto e
}
j=i
k=d
l=9
n=22
f:Fn11503(m,l,j,0,n,k)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
a:m.G0=b+16
return
b:x=int32(*_u8(a,uint32(c)+8))
if x==4{goto g
}
y= *_f64(a,uint32(c))
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_abs(y)
goto a
e:w= *_i32(a,uint32(b)+12)
c=w
goto b
d:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{h=0
j=h
k=0
l=f
n=h
goto f
}
c:return
g:e= *_i64(a,uint32(c))
if e!=int64(-9223372036854775807-1){*_i32(a,uint32(l1)+8)=4
o=e>>63
*_i64(a,uint32(l1))=e^o-o
goto a
}
*_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=4890909195324358656
goto a
}
func Fn9169(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,i,r,s,E,j,d,b,F,t,k,G,l,H,u,n int32
var v,g,h,w,I,J,x,o,y,p,e,K,L,f,z,N int32
var A,O,B,P,Q,c int32
var C,R,S,q,T int64
_,_=G,R
if l0==0{c=l1
goto a
}
D= *_i32(a,uint32(l0)+16)
if uint32(D)<3{c=l1
goto a
}
i=l0+21
r=36
s=Fn37989(m,i,r)
a=m.M
E=int32(*_u8(a,uint32(s)))
if E==r{goto i
}
j=0
j:if j==0{c=l1
goto a
}
d=j-i
b=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
t=b+20
if d!=0{goto k
}
l:k=0
*_u8(a,uint32(d+t))=uint8(k)
G=28010648
C= *_i64(a,uint32(b)+8)
if C==0{goto m
}
q=C
n:l= *(*int32)(unsafe.Add(a,_consts[61]))
H= *(*int32)(unsafe.Add(a,_consts[62]))
u= *_i32(a,uint32(l+(H|base.I32_wrap_i64(q))<<2))
if u== -1{goto o
}
n=u+l
v= *_i32(a,uint32(n)+24)
if v==b{p=n
goto e
}
g=n
h=v
p:T= *_i64(a,uint32(g)+16)
if T!=q{goto c
}
if h==0{goto c
}
w= *_i32(a,uint32(h)+16)
I= *_i32(a,uint32(b)+16)
if w!=I{goto c
}
J=Fn37983(m,h+20,b+20,w)
a=m.M
if J==0{p=g
goto e
}
c:x= *_i32(a,uint32(g)+12)
if x== -1{goto q
}
o=x+l
y= *_i32(a,uint32(o)+24)
if y!=b{g=o
h=y
goto p
}
p=o
e:e=p
f:if e==0{f=k
goto g
}
K=int32(*_u8(a,uint32(e)+8))
if K!=13{f=k
goto g
}
L= *_i32(a,uint32(e))
f=L
g:z= *_i32(a,uint32(b)+4)
if z&64!=0{goto d
}
N= *_i32(a,uint32(b))
A=N-1
*_i32(a,uint32(b))=A
if A!=0{goto d
}
if z&128!=0{goto r
}
Fn11415(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
d:if f==0{c=l1
goto a
}
B= *_i32(a,uint32(f)+20)
if B!=0{goto s
}
h:c=f
a:return c
i:j=s
goto j
b:return 0
k:base.MemoryCopy(m,t,i,d)
goto l
m:R=Fn13772(m,b)
a=m.M
S= *_i64(a,uint32(b)+8)
q=S
goto n
o:e=0
goto f
q:e=0
goto f
r:Fn38023(m,b)
a=m.M
goto d
s:P=m.T0[B].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{c=l1
goto a
}
goto h
goto h
}
func Fn9222(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,e,r,f,s,g,h,i,t,j,k,l,n,u,c int32
var v,w,x,y,d,z,A,B,C,o,D,p,E,F int32
q=m.G0
b=q-16
m.G0=b
e=1
r= *_i32(a,uint32(l0)+28)
if r!=e{goto d
}
h=l0+48
i=9
t=int32(*_u8(a,uint32(l0)+56))
if t==i{goto e
}
j=14
k=i
l=h
n=1
f:Fn11503(m,k,n,0,j,l)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
e:c=Fn9214(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto g
}
x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
d= *_i32(a,uint32(c))
if d==0{goto c
}
z= *_i32(a,uint32(d))
if z!=7327{goto c
}
A= *_i32(a,uint32(d)+8)
Fn11609(m,A,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11557(m,l1,8735694,12,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:o=c+8
D=int32(*_u8(a,uint32(c)+17))
if D!=0{goto h
}
i:Fn11557(m,l1,8561775,7,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
d:f=1
Fn11502(m,f,f)
a=m.M
s=m.ExcPending
if s==0{g=0
j=g
k=e
l=0
n=g
goto f
}
a:return
g:Fn11510(m,1,8448226,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
h:p= *_i32(a,uint32(o))
E= *_i32(a,uint32(p))
*_i32(a,uint32(p))=E+1
goto i
}
func Fn9225(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,u,v,w,n,f,o,p,x,g,q,r,s,t,h int32
var i,j,k,y,z,b,c,A,B,C,D,E,l,F int32
d=0
e= *_i32(a,uint32(l0)+28)
if 3<=uint32(e){goto g
}
if e==0{goto h
}
n=l0+48
f=7
o=9
p=int32(*_u8(a,uint32(l0)+56))
if p!=f{goto i
}
x= *_i32(a,uint32(n))
g=x
j:q=2
r=0
if e!=q{b=r
goto b
}
s=l0- -64
t=int32(*_u8(a,uint32(l0)+72))
if t==7{goto k
}
if t==1{b=r
goto b
}
h=s
i=f
j=q
k=o
e:Fn11503(m,k,j,0,i,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
c:return
d:F= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=F
goto c
b:c=Fn11243(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g!=0{goto l
}
f:if b==0{l=c
goto d
}
D=Fn9219(m,c,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
l=c
goto d
k:z= *_i32(a,uint32(s))
b=z
goto b
g:Fn11502(m,0,2)
a=m.M
u=m.ExcPending
if u==0{h=d
i=d
j=d
k=1
goto e
}
a:return
h:v=Fn11243(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=v
goto d
i:if p==1{g=0
goto j
}
h=n
i=f
j=1
k=o
goto e
l:B=Fn9216(m,c,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto c
}
goto f
goto f
}
func Fn9443(m*base.Module,l0 int32)int64{d:=m.M
var i,j,e,k,l,a,n,o int64
var b,f,p,q,r,s,t,c,g,u,v,h,w,x,y,z int32
i=0
b=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
if b==45{f=l0+1
e=int64(-9223372036854775807-1)
}else{j=9223372036854775807
if b!=43{f=l0
e=j
}else{f=l0+1
e=j
}
}
p=f-1
q=p
r=p
for{s=1
t=r+s
c=q+s
g=int32(*(*uint8)(unsafe.Add(d,uint32(c))))
if g==48{q=c
r=t
continue
}
break
break
}
if uint32((g-48)&255)<=9{u=c
k=i
v=g
for{l=k*10+base.I64_extend_i32_u(v)&255-48
h=u+1
w=int32(*(*uint8)(unsafe.Add(d,uint32(h))))
if uint32((w-48)&255)<10{u=h
k=l
v=w
continue
}
break
break
}
x=h
a=l
}else{x=c
a=i
}
if base.B2i32(x-t<=19)&base.B2i32(uint64(a)<=uint64(e))==0{y=0
Fn10898(m,y,2,8961042,y)
d=m.M
z=m.ExcPending
if z!=0{return 0
}
if b==45{n=int64(-9223372036854775807-1)
}else{n=9223372036854775807
}
return n
}
if b==45{o=0-a
}else{o=a
}
return o
}
func Fn9584(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,h,u,i,v,e,w,j,x,y,k,l,n,o,z int32
var p,A,f,g,c,d,B,q,C int32
var r,D,s int64
t=m.G0
b=t-16
m.G0=b
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto c
}
e=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto d
}
j=1
x=Fn11526(m,e,b+8,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto e
}
k=j
l=e
n=9
f:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g:m.G0=b+16
return
b:p=base.I32_wrap_i64(s)-260
if uint32(p)<=151{goto h
}
f=0
i:if f!=0{goto j
}
g=9242865
k:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
C=0
*_u8(a,uint32(c+q))=uint8(C)
goto g
e:D= *_i64(a,uint32(b)+8)
s=D
goto b
c:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{k=0
l=0
n=h
goto f
}
a:return
d:r= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=r
s=r
goto b
h:A= *_i32(a,uint32(p<<2)+uint32(_consts[63]))
f=A
goto i
j:g=f
goto k
l:base.MemoryCopy(m,q,g,c)
goto m
}
func Fn9750(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,g,l,n,o,d,p,e,q,r,s,t,c,u int32
var v,w,x,f,y,z,A,B,b,h,C int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
if l0!=0{goto d
}
e:d=1
p= *_i32(a,uint32(l0)+72)
if p==0{b=d
goto a
}
e= *_i32(a,uint32(l0)+48)
if e==0{b=d
goto a
}
q= *_i32(a,uint32(l0)+52)
if e==q{b=d
goto a
}
r= *_i32(a,uint32(e))
s= *_i32(a,uint32(e)+4)
if r!=s{b=d
goto a
}
t= *_i32(a,uint32(l1))
c=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l1,16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if c==0{b=0
goto a
}
v= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(c)+8)=v
w= *_i32(a,uint32(l0)+76)
if w==1{goto f
}
*_i32(a,uint32(c)+4)=9510093
*_i32(a,uint32(c))=9510092
g: *_i32(a,uint32(l0)+48)=c
b=1
a:h=b
h:C=m.G0
m.G0=C+32
return h
c:base.Wasm_trap_unreachable()
for{}
d:g=1
l= *_i32(a,uint32(l0)+16)
if l!=0{b=g
goto a
}
n= *_i32(a,uint32(l0)+24)
if n!=0{b=g
goto a
}
o= *_i32(a,uint32(l0)+28)
if o!=0{b=g
goto a
}
goto e
b:return 0
f:x= *_i32(a,uint32(l1))
f=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l1,1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if f!=0{goto i
}
A= *_i32(a,uint32(l1)+16)
m.T0[A].(func(*base.Module,int32,int32))(m,l1,c)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
h=0
goto h
i:z=46
*_u8(a,uint32(f))=uint8(z)
*_i32(a,uint32(c)+4)=f+1
*_i32(a,uint32(c))=f
goto g
}
func Fn10239(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,h,p,q,i,r,s,t,j,d,k,u,c,v,w int32
var e,x,y,f,z,A,g,B,C,l,D,n,E,F int32
o=m.G0
b=o-32
m.G0=b
if l0==0{goto a
}
h= *_i32(a,uint32(l0)+192)
if h==0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
if l1!=0{goto d
}
d=h
k=2
e: *_i32(a,uint32(b)+24)=k
u=int32(*_u8(a,uint32(d)+6))
if u&4==0{f=d
goto c
}
c=Fn11446(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l0)+192)
base.MemoryCopy(m,c,w,int32(156))
e= *_i32(a,uint32(c)+8)
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{f=c
goto c
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
f=c
c:z= *_i32(a,uint32(l0)+204)
A= *_i32(a,uint32(l0)+200)
g=0
Fn12023(m,f,z,A,g,2,b,g,g)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C=int32(*_u8(a,uint32(b)+25))
if C==0{goto a
}
l= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(l))
n=D-1
*_i32(a,uint32(l))=n
if n!=0{goto a
}
E= *_i32(a,uint32(b)+16)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
a:m.G0=b+32
return
d:p=Fn37997(m,l1)
a=m.M
q= *_i32(a,uint32(l0)+4)
i=Fn10228(m,l1,p,q)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(b)+16)=i
s= *_i32(a,uint32(l0)+192)
t=int32(*_u8(a,uint32(i)+4))
if t&64!=0{goto f
}
j=262
g:d=s
k=j
goto e
b:return
f:j=6
goto g
}
func Fn10355(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,b,i,j,k,e,l,n,o,p,f,g,q,r,s int32
var t,u,v,h int32
d=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=d
*_i32(a,uint32(b)+52)=d
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(c+-48))=c+ -8
*_i32(a,uint32(c+-44))=c+ -20
*_i32(a,uint32(c+-40))=c+ -12
*_i32(a,uint32(c+-36))=c+ -24
*_i32(a,uint32(b))=c+ -28
*_i32(a,uint32(b)+8)=c+ -4
*_i32(a,uint32(b)+12)=c+ -16
if j==8{goto c
}
e=d
d:l=Fn11539(m,i,e,9600325,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+36)
p= *_i32(a,uint32(o))
f= *_i32(a,uint32(p-8))
if f==0{goto e
}
r= *_i32(a,uint32(b)+60)
s= *_i32(a,uint32(b)+56)
t= *_i32(a,uint32(b)+52)
u=Fn16107(m,f,r,s,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto f
}
h=3
g: *_i32(a,uint32(l1)+8)=h
b:m.G0=b- -64
return
c:e=l0+16
goto d
a:return
e:g=0
Fn13876(m,g,8520852,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:h=2
goto g
}
func Fn10370(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,X,t,Y,i,g,Z,o,aa,ab,p,ac,ad,ae,u,af int32
var d,ag,ah,h,ai,q,aj,v,j,r,ak,w,al,am,x,k int32
var y,an,e,f,z,ao,s,A,B,ap,C,aq,D,E,F,l int32
var G,n,H,I,J,K,L,N,b,c,O,P,Q,R,S,T int32
var U,V int32
var ar,as,at,au,av,aw,ax,ay,az,aA int64
_=ad
W= *_i32(a,uint32(l0)+28)
if W!=0{goto d
}
t=int32(*_u8(a,uint32(l0)+24))
if t==8{goto e
}
i=0
f:g=Fn11434(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i64(a,uint32(g))=0
o=Fn15561(m,7931,7932,g,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if o==0{goto g
}
p=Fn16081(m,o)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if p!=0{goto h
}
ad=Fn15550(m,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
return
d:Fn11501(m)
a=m.M
X=m.ExcPending
if X==0{return
}
a:return
e:Y= *_i32(a,uint32(l0)+16)
i=Y-8
goto f
h:if t&255==8{goto j
}
d= *(*int32)(unsafe.Add(a,_consts[64]))
ag= *_i32(a,uint32(d)+24)
ah= *_i32(a,uint32(d)+16)
h=Fn11462(m,(ag-int32(uint32(ah^-1)>>30)&1)<<4+56)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i64(a,uint32(h))=0
q=h+8
Fn13598(m,q,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
v=0
*_i32(a,uint32(q)+24)=v
j= *_i32(a,uint32(d)+24)
if j==v{goto b
}
r=h+40
ak=int32(*_u8(a,uint32(d)+19))
if ak&2==0{goto c
}
w= *_i32(a,uint32(d)+216)
if w==0{goto c
}
al= *(*int32)(unsafe.Add(a,_consts[65]))
am= *_i32(a,uint32(al+w))
x=am
k:k= *_i32(a,uint32(x))
y=k+j<<4
an=int32(*_u8(a,uint32(d)))
if an!=1{goto l
}
F=j&3
if F!=0{goto m
}
L=r
N=k
n:if uint32((j-1)&268435455)<3{goto b
}
b=L
c=N
o:at= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=at
au= *_i64(a,uint32(c))
*_i64(a,uint32(b))=au
O=24
av= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=av
P=16
aw= *_i64(a,uint32(c+P))
*_i64(a,uint32(b+P))=aw
Q=40
ax= *_i64(a,uint32(c+Q))
*_i64(a,uint32(b+Q))=ax
R=32
ay= *_i64(a,uint32(c+R))
*_i64(a,uint32(b+R))=ay
S=48
az= *_i64(a,uint32(c+S))
*_i64(a,uint32(b+S))=az
T=56
aA= *_i64(a,uint32(c+T))
*_i64(a,uint32(b+T))=aA
U= -64
V=c-U
if V!=y{b=b-U
c=V
goto o
}
b: *_i32(a,uint32(h)+4)=g
*_i32(a,uint32(h))=p
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=q
return
g:Fn11415(m,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto i
j:u= *_i32(a,uint32(i))
if u!=0{goto p
}
q: *_i32(a,uint32(i)+4)=g
*_i32(a,uint32(i))=p
*_i32(a,uint32(l1)+8)=3
return
p:Fn16088(m,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto q
c:x=d+32
goto k
l:e=r
f=k
r:z=4
ao= *_i32(a,uint32(f+z))
s= *_i32(a,uint32(f))
A=8
B= *_i32(a,uint32(f+A))
*_i32(a,uint32(e+A))=B
*_i32(a,uint32(e+z))=ao
*_i32(a,uint32(e))=s
if B&65280!=0{goto s
}
t:C=12
aq= *_i32(a,uint32(f+C))
*_i32(a,uint32(e+C))=aq
D=16
E=f+D
if E!=y{e=e+D
f=E
goto r
}
goto b
s:ap= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ap+1
goto t
m:l=r
G=F
n=k
u:ar= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=ar
as= *_i64(a,uint32(n))
*_i64(a,uint32(l))=as
H=16
I=l+H
J=n+H
K=G-1
if K!=0{l=I
G=K
n=J
goto u
}
L=I
N=J
goto n
}
func Fn10487(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,g,f,s,h,i,j,t,u,e,c int32
var d,v,k,w int32
var l,x int64
n=m.G0
b=n-32
m.G0=b
l=0
*_i64(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=l
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+16
*_i32(a,uint32(b)+4)=b+24
p=Fn11538(m,o,8784366,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(r-32))
if g!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+32
return
a:return
e:x= *_i64(a,uint32(b)+16)
h= *_i32(a,uint32(b)+24)
i=f+8
j=Fn37387(m,f,x,h,i)
a=m.M
if j==0{goto f
}
t= *_i32(a,uint32(j)+48)
u=Fn37517(m,t,0,h,i)
a=m.M
e=u
g:if e!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
goto b
c:f= *_i32(a,uint32(g))
if f!=0{goto e
}
goto d
f:e=0
goto g
h:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
w=0
*_u8(a,uint32(c+k))=uint8(w)
goto b
i:base.MemoryCopy(m,k,e,c)
goto j
}
func Fn10502(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,C,D,h,c,E,F,l,G,H,I int32
var J,d,K,L,N,n,o,O,p,P,f,i,Q,q,R,S int32
var r,j,e,s,T,t,g,u,v int32
var k,w,U int64
x=m.G0
b=x-48
m.G0=b
*_i64(a,uint32(b)+24)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+44
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+24
z=Fn11538(m,y,8784325,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+44)
if B==0{goto f
}
D= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(D-32))
if h!=0{goto g
}
h:Fn13880(m,8521288,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+48
return
a:return
f:Fn11516(m,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:F=int32(*_u8(a,uint32(h)+14))
if F==1{goto j
}
H= *_i32(a,uint32(b)+40)
k=Fn37439(m,c,H,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k<0{goto k
}
w= *_i64(a,uint32(b)+32)
J=m.G0
d=J-16
m.G0=d
*_i64(a,uint32(d)+8)=w
K=Fn37388(m,w,d+4,c+8)
a=m.M
if K<0{goto l
}
L=int32(*_u16(a,uint32(d)+4))
N=int32(*_u16(a,uint32(d)+6))
n=d+8
o=0
O=Fn37387(m,c,k,o,o)
a=m.M
if O!=0{goto m
}
t= -1
n:g=t
c:u=g
o:m.G0=d+16
if u!=0{goto p
}
v=3
q: *_i32(a,uint32(l1)+8)=v
goto b
g:c= *_i32(a,uint32(h))
if c!=0{goto i
}
goto h
j:l=0
Fn13876(m,l,9049254,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k: *_i32(a,uint32(l1)+8)=2
goto b
l:u= -1
goto o
m:p= *_i32(a,uint32(c)+24)
if p&2!=0{goto r
}
if p&8!=0{goto s
}
P= *_i32(a,uint32(c)+64)
f=P+base.I32_wrap_i64(k)<<4
i= *_i32(a,uint32(f))
if i==0{goto d
}
Q=int32(*_u16(a,uint32(i)+84))
if Q!=1{goto d
}
q= *_i32(a,uint32(f)+4)
if q!=0{goto t
}
u:S= *_i32(a,uint32(f)+8)
if S!=0{goto d
}
Fn37398(m,c+8,28,0)
a=m.M
g= -1
goto c
r:Fn37398(m,c+8,25,0)
a=m.M
g= -1
goto c
s:Fn37398(m,c+8,34,0)
a=m.M
g= -1
goto c
d:r= *_i32(a,uint32(f)+4)
if r!=0{e=r
goto e
}
j=Fn37381(m,i)
a=m.M
*_i32(a,uint32(f)+4)=j
if j!=0{e=j
goto e
}
Fn37398(m,c+8,14,0)
a=m.M
g= -1
goto c
t:R=int32(*_u8(a,uint32(q)))
if R&64!=0{goto d
}
goto u
e: *_u16(a,uint32(e)+22)=uint16(N)
*_u16(a,uint32(e)+20)=uint16(L)
if n!=0{goto v
}
s=0
w: *_u8(a,uint32(e)+7)=uint8(s)
T= *_i32(a,uint32(e))
*_i32(a,uint32(e))=T|32
t=0
goto n
v:U= *_i64(a,uint32(n))
*_i64(a,uint32(e)+96)=U
s=1
goto w
p:v=2
goto q
}
func Fn10819(m*base.Module,l0 int32){a:=m.M
var r,s,t,b,f,g,u,v,h,c,i,w,x,j,d,k int32
var y,z,l,e,n,A,B,o,p,q,C,D,E,F int32
r=m.G0
s=m.G4
if r-s<65536{goto b
}
t=m.G0
m.G0=t-32
b=int32(*_u8(a,uint32(l0)+4))
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+24)
if g!=0{goto c
}
c=f
d:i= *_i32(a,uint32(c)+28)
if i!=0{goto e
}
d=c
f:k= *_i32(a,uint32(d)+32)
if k!=0{goto g
}
e=d
h:n= *_i32(a,uint32(e)+36)
if n!=0{goto i
}
p=e
j:q= *_i32(a,uint32(p)+40)
if q!=0{goto k
}
l:F=m.G0
m.G0=F+32
return
b:base.Wasm_trap_unreachable()
for{}
c:u= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[u].(func(*base.Module,int32,int32))(m,g,b&1)
a=m.M
v=m.ExcPending
if v==0{h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+24)=0
c=h
goto d
}
a:return
e:w= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[w].(func(*base.Module,int32,int32))(m,i,b&1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+28)=0
d=j
goto f
g:y= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[y].(func(*base.Module,int32,int32))(m,k,b&1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l= *_i32(a,uint32(l0))
*_i32(a,uint32(l)+32)=0
e=l
goto h
i:A= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[A].(func(*base.Module,int32,int32))(m,n,b&1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+36)=0
p=o
goto j
k:C= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[C].(func(*base.Module,int32,int32))(m,q,b&1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+40)=0
goto l
}
func Fn10851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,o,p,f,g,c,q,r,s,t,u,v,d int32
var b,e,w,h,x,y,i,z,A,B,C,D,E,F,G int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+788)
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0)+136)
f= *_i32(a,uint32(l1)+16)
g=f+4
c= *_i32(a,uint32(l0))
q= *_i32(a,uint32(c)+4)
if uint32(g)<=uint32(q){goto d
}
s= *(*int32)(unsafe.Add(a,_consts[68]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+16)
d=v
b=t
e:e=b+4
if d!=0{goto f
}
h=e
g:x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(x)+52)
i=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c,o,b,h-b-4,n,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c))
if A!=b{goto h
}
i:if i==0{goto j
}
b:G=m.G0
m.G0=G+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:r= *_i32(a,uint32(c))
d=f
b=r
goto e
a:return 0
f:if d!=0{goto k
}
l:h=d+e
goto g
k:w= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,e,w,d)
goto l
h:B= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:D= *_i32(a,uint32(l0)+704)
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn10921(m*base.Module,l0 int32){a:=m.M
var b,u,c,g,h,i,j,v,Q,w,R,x,k,y,z,A int32
var B,l,C,e,S,D,E,F,T,f,U,V,W,X,Y,Z int32
var aa,G,ab,H,d,n,o,p,q,I,ac,J,ad,K,r,L int32
var N,O,P,s,ae,af,t int32
if l0==0{goto b
}
b=Fn37997(m,l0)
a=m.M
if b==0{goto b
}
u=9607171
c=6
if l0==u{goto l
}
if uint32(b)<uint32(c){goto m
}
g=c
n:if uint32(c)<uint32(g){goto o
}
h=g
p:if h==0{goto c
}
i=l0
j=u
v=h
q:Q=int32(*_u8(a,uint32(i)))
w=int32(*_u8(a,uint32(Q)+uint32(_consts[69])))
R=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(R)+uint32(_consts[69])))
if w==x{goto r
}
l=w-x
d:if l!=0{goto e
}
C=6
e=Fn8686(m,l0+C,b-C,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if e==0{goto e
}
D=e+20
E=58
F=Fn37989(m,D,E)
a=m.M
T=int32(*_u8(a,uint32(F)))
if T==E{goto s
}
f=0
t:if f==0{goto f
}
U=0
*_u8(a,uint32(f))=uint8(U)
V= *_i32(a,uint32(e)+16)
W=Fn11472(m,D,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[70]))=W
Y=int32(*_u8(a,uint32(f)+1))
if Y==0{goto f
}
Z=Fn11471(m,f+1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[71]))=Z
f:G= *_i32(a,uint32(e)+4)
if G&64!=0{goto g
}
if G&128!=0{goto u
}
Fn11415(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g:if f!=0{t=0
goto h
}
e: *(*int64)(unsafe.Add(a,_consts[70]))=0
H=9604236
d=7
if l0==H{goto v
}
if uint32(b)<uint32(d){goto w
}
n=d
x:if uint32(d)<uint32(n){goto y
}
o=n
z:if o==0{goto i
}
p=l0
q=H
I=o
A:ac=int32(*_u8(a,uint32(p)))
J=int32(*_u8(a,uint32(ac)+uint32(_consts[69])))
ad=int32(*_u8(a,uint32(q)))
K=int32(*_u8(a,uint32(ad)+uint32(_consts[69])))
if J==K{goto B
}
s=J-K
j:if s!=0{goto k
}
ae=Fn11471(m,l0+7)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=ae
h: *(*int32)(unsafe.Add(a,_consts[72]))=t
return
k:t=0
goto h
b: *(*int64)(unsafe.Add(a,_consts[70]))=0
goto k
l:l=0
goto d
c:if uint32(b)<uint32(c){goto C
}
z=1
D:if uint32(c)<uint32(b){goto E
}
A=b
F:if A!=c{goto G
}
B=0
H:l=B
goto d
m:g=b
goto n
o:h=c
goto p
r:k=1
y=v-k
if y!=0{i=i+k
j=j+k
v=y
goto q
}
goto c
C:z= -1
goto D
E:A=c
goto F
G:B=z
goto H
a:return
s:f=F
goto t
u:Fn38023(m,e)
a=m.M
goto g
v:s=0
goto j
i:if uint32(b)<uint32(d){goto I
}
N=1
J:if uint32(d)<uint32(b){goto K
}
O=b
L:if O!=d{goto M
}
P=0
N:s=P
goto j
w:n=b
goto x
y:o=d
goto z
B:r=1
L=I-r
if L!=0{p=p+r
q=q+r
I=L
goto A
}
goto i
I:N= -1
goto J
K:O=d
goto L
M:P=N
goto N
}
func Fn11012(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,o,c,h,p,q,f,r,d,e,s,i,t,b,u,v int32
var j,w,k,x,l,n int32
_=u
g= *_i32(a,uint32(l0)+20)
if g!=0{goto c
}
d:return
c:o= *_i32(a,uint32(l0)+16)
c=o
h=g<<5
e:p=int32(*_u8(a,uint32(c+8)))
if p==0{goto a
}
q= *_i32(a,uint32(c+24))
f= *_i32(a,uint32(c))
r=int32(*_u8(a,uint32(f)+4))
if r&64!=0{goto f
}
d= *_i32(a,uint32(f)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
i=e+20
if d!=0{goto g
}
h:t=0
*_u8(a,uint32(d+i))=uint8(t)
b=e
i:u=Fn13409(m,q,b,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto a
}
w= *_i32(a,uint32(b))
k=w-1
*_i32(a,uint32(b))=k
if k!=0{goto a
}
if j&128!=0{goto j
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:l=32
n=h-l
if n!=0{c=c+l
h=n
goto e
}
goto d
f:b=f
goto i
b:return
g:base.MemoryCopy(m,i,f+20,d)
goto h
j:Fn38023(m,b)
a=m.M
goto a
}
func Fn11321(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ae,h,i,af,ag,c,b,q,j,ah,r,s,g,H,t,I int32
var J,K,u,ai,L,N,O,aj,d,P,ak,al,Q,am,R,an int32
var S,T,k,ao,U,v,w,x,ap,V,y,W,l,n,X,aq int32
var ar,Y,z,Z,A,B,e,as,C,at,aa,D,au,f int32
var ab,E,ac,F,o,p,av,aw,ad,ax,ay,G,az int64
_=ax
ae=m.G0
h=ae-16
m.G0=h
i= -1
af=int32(*_u8(a,uint32(l1)+8))
if af!=252{f=i
goto a
}
ag=int32(*_u8(a,uint32(l2)+8))
if ag!=6{f=i
goto a
}
c= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l2))
q=int32(*_i8(a,uint32(b)+20))
if 57<q{goto c
}
j= *_i32(a,uint32(b)+16)
if q<=47{goto j
}
k:r=b+20
s=h+8
g=0
H=int32(*_u8(a,uint32(r)))
t=base.B2i32(H==45)
I=r+t
ab=int64(*_i8(a,uint32(I)))
if base.B2i32(1<uint32(j))&base.B2i32(ab==48)!=0{d=g
goto b
}
if 19<j-t{d=g
goto b
}
E=ab-48
*_i64(a,uint32(s))=E
if H==45{goto l
}
J=1
m:if j!=J{goto n
}
o=E
o:aj=int32(*_u8(a,uint32(r)))
if aj==45{goto p
}
if o<0{d=g
goto b
}
q:d=1
b:if d==0{goto c
}
p= *_i64(a,uint32(h)+8)
P=0
ak=int32(*_u8(a,uint32(c)+8))
if ak&4!=0{goto r
}
R= *_i32(a,uint32(c)+16)
an= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(R+(an|base.I32_wrap_i64(p))<<2))
if S== -1{v=P
goto d
}
T=S
s:k=T+R
aw= *_i64(a,uint32(k)+16)
if aw!=p{goto f
}
ao= *_i32(a,uint32(k)+24)
if ao!=0{goto f
}
w=k
g:e=w
t:if e==0{f=i
goto a
}
as=int32(*_u8(a,uint32(e)+8))
if as==254{f=i
goto a
}
C= *_i32(a,uint32(e))
at= *_i32(a,uint32(e)+4)
aa= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+8)=aa
*_i32(a,uint32(l0)+4)=at
*_i32(a,uint32(l0))=C
D=0
if aa&65280==D{f=D
goto a
}
au= *_i32(a,uint32(C))
*_i32(a,uint32(C))=au+1
f=D
a:m.G0=h+16
return f
c:ad= *_i64(a,uint32(b)+8)
if ad==0{goto u
}
G=ad
v:x= *_i32(a,uint32(c)+16)
ap= *_i32(a,uint32(c)+12)
V= *_i32(a,uint32(x+(ap|base.I32_wrap_i64(G))<<2))
if V== -1{goto w
}
y=V+x
W= *_i32(a,uint32(y)+24)
if W==b{A=y
goto h
}
l=y
n=W
x:az= *_i64(a,uint32(l)+16)
if az!=G{goto e
}
if n==0{goto e
}
X= *_i32(a,uint32(n)+16)
aq= *_i32(a,uint32(b)+16)
if X!=aq{goto e
}
ar=Fn37983(m,n+20,b+20,X)
a=m.M
if ar==0{A=l
goto h
}
e:Y= *_i32(a,uint32(l)+12)
if Y== -1{goto y
}
z=Y+x
Z= *_i32(a,uint32(z)+24)
if Z!=b{l=z
n=Z
goto x
}
A=z
h:B=A
i:e=B
goto t
j:if q!=45{goto c
}
ah=int32(*_u8(a,uint32(b)+21))
if uint32((ah-58)&255)<246{goto c
}
goto k
l:J=2
goto m
n:K=t^ -1+j
ac=E
u=I+1
z:ai=int32(*_u8(a,uint32(u)))
L=ai-48
if 9<uint32(L&255){d=g
goto b
}
F=ac*10+base.I64_extend_i32_u(L)&255
*_i64(a,uint32(s))=F
N=1
O=K-N
if O!=0{K=O
ac=F
u=u+N
goto z
}
o=F
goto o
p:if o-1<0{d=g
goto b
}
*_i64(a,uint32(s))=0-o
goto q
d:w=v
goto g
r:av=int64(*_u32(a,uint32(c)+20))
if uint64(p)<uint64(av){goto A
}
B:w=0
goto g
A:al= *_i32(a,uint32(c)+16)
Q=al+base.I32_wrap_i64(p)<<4
am=int32(*_u8(a,uint32(Q)+8))
if am!=0{v=Q
goto d
}
goto B
C:v=P
goto d
f:U= *_i32(a,uint32(k)+12)
if U!= -1{T=U
goto s
}
goto C
u:ax=Fn13772(m,b)
a=m.M
ay= *_i64(a,uint32(b)+8)
G=ay
goto v
w:B=0
goto i
y:B=0
goto i
}
func Fn11339(m*base.Module,l0 int32){a:=m.M
var h,r,c,i,d,s,b,e,g,j,k,t,u,l,f,n int32
var v,w,x,y,z,A,B,C,D,E,o,p int32
var F,q int64
_,_,_,_=w,y,A,C
h=0
r=m.G0
c=r-32
m.G0=c
i= *_i32(a,uint32(l0)+20)
if i!=0{goto c
}
d:m.G0=c+32
return
c:d= *(*int32)(unsafe.Add(a,_consts[73]))
s= *_i32(a,uint32(l0)+16)
b=s
e=h
g=1
j=h
k=i
e:t=int32(*_u8(a,uint32(l0)+8))
if t&4!=0{goto f
}
u= *_i32(a,uint32(b)+24)
F= *_i64(a,uint32(b)+16)
l=e
f=u
q=F
n=b+32
g:v=int32(*_u8(a,uint32(b)+8))
if v!=0{goto h
}
o=g
i:p=k-1
if p!=0{b=n
e=l
g=o
j=f
k=p
goto e
}
goto d
f:l=e+1
f=j
q=base.I64_extend_i32_u(e)
n=b+16
goto g
h:if g==0{goto j
}
k:if f!=0{goto l
}
*_i64(a,uint32(c))=q
A=Fn37939(m,d,9012999,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=Fn37951(m,9357783,3,1,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn11340(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
goto i
j:w=Fn37951(m,9716809,2,1,d)
a=m.M
x=m.ExcPending
if x==0{goto k
}
a:return
l: *_i32(a,uint32(c)+16)=f+20
y=Fn37939(m,d,9594495,c+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn11407(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,F,i,b,G,H,I,j,J,K,L,k,f,N int32
var l,O,P,d,n,o,p,g,q,r,Q,R,S,T,s,c int32
var U,V,W,t,X,Y,Z,u,h,aa,v,ab,ac,e,w,x int32
var y,z,A,B,ad,ae int32
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
m.G0=E-32
F= *_i32(a,uint32(l0)+40)
i= *_i32(a,uint32(F+l1<<5)+20)
if i!=0{goto d
}
e:ae=m.G0
m.G0=ae+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=i
f:G= *_i32(a,uint32(b)+4)
if G<0{goto g
}
J= *_i32(a,uint32(b)+72)
K= *_i32(a,uint32(J))
d=K
a:n= *_i32(a,uint32(l0)+44)
o=40
p= *_i32(a,uint32(n+l1*o))
g= *_i32(a,uint32(b)+60)
q=n+g*o
r= *_i32(a,uint32(q))
if p&(r^-1)!=0{goto h
}
i:if d!=0{b=d
goto f
}
goto e
j:L= *_i32(a,uint32(b)+80)
k=j
f=0
k:N= *_i32(a,uint32(f+L))
if N==l1{goto l
}
l=k-1
if l!=0{k=l
f=f+4
goto k
}
d=0
goto a
g:H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(b)+64)
j= *_i32(a,uint32(H+I*56)+20)
if j!=0{goto j
}
d=0
goto a
l:O= *_i32(a,uint32(b)+72)
P= *_i32(a,uint32(O+f))
d=P
goto a
h: *_i32(a,uint32(q))=p|r
Q=m.G0
R=m.G4
if Q-R<65536{goto m
}
S=m.G0
m.G0=S-32
T= *_i32(a,uint32(l0)+40)
s= *_i32(a,uint32(T+g<<5)+20)
if s!=0{goto n
}
o:ad=m.G0
m.G0=ad+32
goto i
m:base.Wasm_trap_unreachable()
for{}
n:c=s
p:U= *_i32(a,uint32(c)+4)
if U<0{goto q
}
X= *_i32(a,uint32(c)+72)
Y= *_i32(a,uint32(X))
e=Y
b:w= *_i32(a,uint32(l0)+44)
x=40
y= *_i32(a,uint32(w+g*x))
z= *_i32(a,uint32(c)+60)
A=w+z*x
B= *_i32(a,uint32(A))
if y&(B^-1)!=0{goto r
}
s:if e!=0{c=e
goto p
}
goto o
t:Z= *_i32(a,uint32(c)+80)
u=t
h=0
u:aa= *_i32(a,uint32(h+Z))
if aa==g{goto v
}
v=u-1
if v!=0{u=v
h=h+4
goto u
}
e=0
goto b
q:V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(c)+64)
t= *_i32(a,uint32(V+W*56)+20)
if t!=0{goto t
}
e=0
goto b
v:ab= *_i32(a,uint32(c)+72)
ac= *_i32(a,uint32(ab+h))
e=ac
goto b
r: *_i32(a,uint32(A))=y|B
Fn11407(m,l0,z)
a=m.M
goto s
}
func Fn11695(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,f,b,g,r,h,s,i,t,u,v,c,n,w,o,j int32
var x,y,k,z,d,A,B,C,e,l,D,p,E int32
_,_=t,A
q= *_i32(a,uint32(l1)+16)
if q!=0{goto d
}
e:return
d:f=0
f:b= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(f+(l1+20))))
if base.B2i32(g!=92)&base.B2i32(g!=39)==0{goto g
}
if b==0{goto h
}
y= *_i32(a,uint32(b)+16)
k=y+1
z= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(z){e=k
l=b
goto a
}
d=k
b:A=Fn13743(m,l0,d,0)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l0))
e=d
l=C
a: *_u8(a,uint32(e+l+19))=uint8(g)
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+16)=e
p=f+1
E= *_i32(a,uint32(l1)+16)
if uint32(p)<uint32(E){f=p
goto f
}
goto e
g:if b==0{goto i
}
r= *_i32(a,uint32(b)+16)
h=r+1
s= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(s){c=h
n=b
goto j
}
i=h
k:t=Fn13743(m,l0,i,0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *_i32(a,uint32(l0))
c=i
n=v
j:w=92
*_u8(a,uint32(c+n+19))=uint8(w)
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=c
j=c+1
x= *_i32(a,uint32(l0)+4)
if uint32(x)<=uint32(j){d=j
goto b
}
e=j
l=o
goto a
i:i=1
goto k
c:return
h:d=1
goto b
}
func Fn11768(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,e,f,g,r,s,c,t int32
var u,v,h,w,x,d,y,z,A int32
var B,C int64
_,_,_,_=n,t,v,z
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto b
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if l!=0{goto c
}
d:q= *(*int32)(unsafe.Add(a,_consts[76]))
if q==0{goto e
}
e= -1
f= *(*int32)(unsafe.Add(a,_consts[77]))
if f<=0{c=e
goto a
}
g= *(*int32)(unsafe.Add(a,_consts[78]))
if g==0{c=e
goto a
}
r= *(*int32)(unsafe.Add(a,_consts[79]))
s= *_i32(a,uint32(g+r*(f-1)))
c=s
a: *(*int32)(unsafe.Add(a,_consts[80]))=c
t=28089664
u= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=u-1
v=28089680
h= *(*int32)(unsafe.Add(a,_consts[76]))
if h<=0{goto f
}
w= *(*int32)(unsafe.Add(a,_consts[81]))
x= *(*int32)(unsafe.Add(a,_consts[82]))
d=w+x*(h-1)
g:C= *_i64(a,uint32(d))
y= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[74]))=y
*(*int64)(unsafe.Add(a,_consts[75]))=C
z=28089680
A= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=A-1
h: *_i32(a,uint32(l1)+8)=3
i:m.G0=b+16
return
b:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto i
}
j:return
c:n=28089640
o= *(*int32)(unsafe.Add(a,_consts[74]))
*(*int32)(unsafe.Add(a,_consts[74]))=0
*_i32(a,uint32(b)+8)=o
B= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b))=B
Fn13803(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto j
}
goto d
e: *(*int32)(unsafe.Add(a,_consts[74]))=0
goto h
f:d=0
goto g
}
func Fn11808(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,h,i,d,e,j,u,k,v,l,f,n,g,c,b,w int32
var o,p,q,r,x,s,y,z,A,B,C int32
var D,E,F,G,H,I,J int64
t= *_i32(a,uint32(l1)+16)
if t!=8{goto a
}
h=l1+20
i=8956833
if h==i{goto d
}
d=h
e=i
j=8
e:u=int32(*_u8(a,uint32(d)))
k=int32(*_u8(a,uint32(u)+uint32(_consts[69])))
v=int32(*_u8(a,uint32(e)))
l=int32(*_u8(a,uint32(v)+uint32(_consts[69])))
if k==l{goto f
}
g=k-l
b:if g!=0{goto a
}
c= *_i32(a,uint32(l0))
b=Fn11446(m)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
D= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b))=D
E= *_i64(a,uint32(c)+96)
*_i64(a,uint32(b)+48)=E
F= *_i64(a,uint32(c)+88)
*_i64(a,uint32(b)+40)=F
G= *_i64(a,uint32(c)+80)
*_i64(a,uint32(b)+32)=G
H= *_i64(a,uint32(c)+72)
*_i64(a,uint32(b)+24)=H
I= *_i64(a,uint32(c)+64)
*_i64(a,uint32(b)+16)=I
J= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+8)=J
o=1
*_u8(a,uint32(b))=uint8(o)
p= *_i32(a,uint32(c)+52)
q=p&30720
*_i32(a,uint32(b)+4)=q|786433
r=0
x=int32(*_u8(a,uint32(c)+48))
if base.B2i32(p&67108864==r)&base.B2i32(x==o)==r{goto g
}
h:s=0
*_i32(a,uint32(b)+60)=s
*_i32(a,uint32(b)+40)=s
*_i32(a,uint32(b)+56)=8739
y= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+12)=y
z= *(*int32)(unsafe.Add(a,_consts[84]))
A= *_i32(a,uint32(z)+100)
*_i32(a,uint32(b)+8)=A
return b
a:B=Fn13579(m,l0,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
return B
d:g=0
goto b
i:g=0
goto b
f:f=1
n=j-f
if n!=0{d=d+f
e=e+f
j=n
goto e
}
goto i
c:return 0
g: *_i32(a,uint32(b)+4)=q|67895297
goto h
}
func Fn11818(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,g,c,h,i int32
d=0
*(*uint8)(unsafe.Add(a,_consts[85]))=uint8(d)
Fn11819(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[86]))
if b!=0{goto c
}
d:Fn13313(m,28088760)
a=m.M
i=m.ExcPending
if i==0{base.MemoryCopy(m,int32(28088728),l0,int32(88))
return
}
a:return
c:f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{goto b
}
g= *_i32(a,uint32(b))
c=g-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[86]))=0
goto d
}
func Fn12348(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,f,c,q,D,E,F,G,H,b,k,I,r,l,s,g int32
var h,t,J,K,u,n,v,o,i,L,N,O,P,w,Q,x int32
var R,y,z,j,S,A,p,T,U,d int32
var V,W,B,X,e,Y,Z int64
C=m.G0
f=C-16
m.G0=f
c=l1
i:q=int32(*_u8(a,uint32(c)+8))
if q!=4{goto j
}
V= *_i64(a,uint32(c))
e=V
k:O=int32(*_u8(a,uint32(l0)+8))
if O&4!=0{goto l
}
x= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x+(R|base.I32_wrap_i64(e))<<2))
if y!= -1{goto m
}
d:p=0
n:if p!=0{d=p
goto a
}
e:T=Fn12072(m,l0,e)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d=T
a:m.G0=f+16
return d
f:k= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(l0)+12)
B= *_i64(a,uint32(b)+8)
r= *_i32(a,uint32(k+(I|base.I32_wrap_i64(B))<<2))
if r== -1{goto o
}
l=r+k
s= *_i32(a,uint32(l)+24)
if s==b{o=l
goto g
}
g=l
h=s
p:X= *_i64(a,uint32(g)+16)
if X!=B{goto c
}
if h==0{goto c
}
t= *_i32(a,uint32(h)+16)
J= *_i32(a,uint32(b)+16)
if t!=J{goto c
}
K=Fn37983(m,h+20,b+20,t)
a=m.M
if K==0{o=g
goto g
}
c:u= *_i32(a,uint32(g)+12)
if u== -1{goto q
}
n=u+k
v= *_i32(a,uint32(n)+24)
if v!=b{g=n
h=v
goto p
}
o=n
g:i=o
h:if i!=0{d=i
goto a
}
L=Fn12074(m,l0,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
d=L
goto a
r:F=Fn12083(m,l0,c,f+8,l2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
switch F-4{case 0:goto s
default:case 2:goto t
}
d=0
goto a
u:E= *_i32(a,uint32(c))
c=E+8
goto i
v:D= *_i32(a,uint32(c))
b=D
goto f
j:switch q-6{case 0:goto v
default:goto r
case 4:goto u
}
s:W= *_i64(a,uint32(f)+8)
e=W
goto k
t:H= *_i32(a,uint32(f)+8)
b=H
goto f
b:return 0
o:i=0
goto h
q:i=0
goto h
l:Y=int64(*_u32(a,uint32(l0)+20))
if uint64(Y)<=uint64(e){goto e
}
P= *_i32(a,uint32(l0)+16)
w=P+base.I32_wrap_i64(e)<<4
Q=int32(*_u8(a,uint32(w)+8))
if Q==0{goto e
}
d=w
goto a
m:z=y
w:j=z+x
Z= *_i64(a,uint32(j)+16)
if Z!=e{goto x
}
S= *_i32(a,uint32(j)+24)
if S==0{p=j
goto n
}
x:A= *_i32(a,uint32(j)+12)
if A!= -1{z=A
goto w
}
goto d
goto d
}
func Fn12474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,B,C,q,r,D,c,g,E,s,h,t,e,f,u,F int32
var G,v,i,w,j,k,d,H,l,I,J,x,K,L,N,y int32
var O,n,P,o,Q,R,b,z,S int32
var A,T int64
p=0
B= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(B+C))
if q==p{goto f
}
y=q
g:O= *_i32(a,uint32(l1)+16)
n= *_i32(a,uint32(l1)+4)
P= *(*int32)(unsafe.Add(a,_consts[87]))
o= *(*int32)(unsafe.Add(a,_consts[88]))
if uint32(P-o)<uint32(n){goto h
}
*(*int32)(unsafe.Add(a,_consts[88]))=o+n
b=o
z=p
i: *_i32(a,uint32(b)+28)=O
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=y
S= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(b)+32)=S
return l1+28
f:r= *(*int32)(unsafe.Add(a,_consts[89]))
D= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(D))
g= *_i32(a,uint32(r)+16)
E= *_i32(a,uint32(r)+12)
A= *_i64(a,uint32(c)+8)
s= *_i32(a,uint32(g+(E|base.I32_wrap_i64(A))<<2))
if s== -1{goto j
}
h=s+g
t= *_i32(a,uint32(h)+24)
if t==c{j=h
goto b
}
e=h
f=t
k:T= *_i64(a,uint32(e)+16)
if T!=A{goto a
}
if f==0{goto a
}
u= *_i32(a,uint32(f)+16)
F= *_i32(a,uint32(c)+16)
if u!=F{goto a
}
G=Fn37983(m,f+20,c+20,u)
a=m.M
if G==0{j=e
goto b
}
a:v= *_i32(a,uint32(e)+12)
if v== -1{goto l
}
i=v+g
w= *_i32(a,uint32(i)+24)
if w!=c{e=i
f=w
goto k
}
j=i
b:k=j
c:d= *_i32(a,uint32(k))
H=int32(*_u8(a,uint32(d)))
if H!=2{goto d
}
l= *_i32(a,uint32(d)+36)
if l&1!=0{goto m
}
x=l
n:if x!=0{goto d
}
Fn12102(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
d:L= *_i32(a,uint32(l0)+40)
N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(L+N))=d
y=d
goto g
j:k=0
goto c
l:k=0
goto c
m:I= *(*int32)(unsafe.Add(a,_consts[65]))
J= *_i32(a,uint32(I+l))
x=J
goto n
e:return 0
h: *_i32(a,uint32(l0))=l1
Q=Fn12045(m,n)
a=m.M
R=m.ExcPending
if R!=0{goto e
}
b=Q
z=262144
goto i
}
func Fn12494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,d,f,g,r,b,h,i,s,t,c,u,v,j int32
var k,w,e,x,l,y,n,z,A int32
var B int64
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l1)+12)
q= *_i32(a,uint32(l1)+4)
d=l0+q
f=int32(*_u8(a,uint32(d)+8))
if f==12{goto c
}
b=d
h=f
d:if h&255==10{goto e
}
c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(c))=111669149698
B= *_i64(a,uint32(b))
v= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+16)=v
*_i64(a,uint32(c)+8)=B
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
j=c
f:k=o+p
*_i32(a,uint32(k)+8)=778
*_i32(a,uint32(k))=j
w= *_i32(a,uint32(l1)+4)
e=l0+w
x=int32(*_u8(a,uint32(e)+9))
if x==0{goto b
}
l= *_i32(a,uint32(e))
y= *_i32(a,uint32(l))
n=y-1
*_i32(a,uint32(l))=n
if n!=0{goto b
}
z= *_i32(a,uint32(e))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:return l1+28
c:g= *_i32(a,uint32(d))
r=int32(*_u8(a,uint32(g)+8))
b=g
h=r
goto d
e:i= *_i32(a,uint32(b))
s= *_i32(a,uint32(i))
*_i32(a,uint32(i))=s+1
t= *_i32(a,uint32(b))
j=t
goto f
a:return 0
}
func Fn12834(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,e,p,c,h,q,r,s,t,u,v,w,x,y,z,A int32
var B,f,i,j,C,k,l,D,E,F,n,b,G,H,I,J int32
var K,L,d,N,O,P,g int32
o=m.G0
e=o-16
m.G0=e
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+8)
c=l0+p
e:h=int32(*_u8(a,uint32(c)+8))
if h==6{goto f
}
switch h{case 0:goto g
default:f=c
case 7:goto h
case 8:goto i
case 10:goto j
}
k:i=int32(*_u8(a,uint32(f)+8))
if i==10{goto l
}
k=f
l=i
m:switch l&255-2{case 0,1,16:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8,9,13,15:goto u
case 10:goto v
case 11:goto w
case 12:goto x
case 14:goto y
case 17:goto z
default:n=8793884
}
A:b=n
a: *_i32(a,uint32(e))=b
Fn13876(m,0,8952886,e)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l0))
g=H
c:m.G0=e+16
return g
d:if d==0{goto B
}
O= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+32)=O
*_i32(a,uint32(l0)+4)=d
P= *_i32(a,uint32(l0))
g=P+28
goto c
f:I= *_i32(a,uint32(c))
J= *_i32(a,uint32(l1)+16)
K=Fn12832(m,I,J)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
d=K
goto d
g:Fn12086(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[51]))
if A==0{f=28089048
goto k
}
B= *_i32(a,uint32(l0))
g=B
goto c
j:y= *_i32(a,uint32(c))
c=y+8
goto e
h:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(l1)+16)
w=Fn12830(m,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=w
goto d
i:q= *_i32(a,uint32(c))
r= *_i32(a,uint32(l1)+16)
s=Fn12833(m,q,r)
a=m.M
t=m.ExcPending
if t==0{d=s
goto d
}
b:return 0
n:n=8787396
goto A
u:base.Wasm_trap_unreachable()
for{}
z:b=8524527
goto a
y:b=9023364
goto a
x:b=9017202
goto a
r:b=8423666
goto a
w:b=8952703
goto a
v:b=8952984
goto a
t:b=8987399
goto a
q:b=8850815
goto a
p:b=8524692
goto a
o:b=8482294
goto a
s:D= *_i32(a,uint32(k))
E= *_i32(a,uint32(D)+16)
F= *_i32(a,uint32(E)+4)
b=F+20
goto a
l:j= *_i32(a,uint32(f))
C=int32(*_u8(a,uint32(j)+16))
k=j+8
l=C
goto m
B:N= *_i32(a,uint32(l0))
g=N
goto c
}
func Fn12912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,d,h,i,j,y,z,g,e,k,l,A,c,n,o,p int32
var B,q,r,C,D,E,s,b,F,G,H,t,I,u,J,K int32
var f,L,N,v,O,w int32
x=m.G0
d=x-16
m.G0=d
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
i=l0+h
j=int32(*_u8(a,uint32(i)+8))
if j==0{goto c
}
g=j
e=i
d:k=g&255
if k==8{t=e
goto b
}
if k==10{goto e
}
c=e
n=g
f:if n&255==8{t=c
goto b
}
o=int32(*_u8(a,uint32(c)+8))
if o==10{goto g
}
q=c
r=o
h:switch r&255-2{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
case 7:goto p
case 8,9,13,15:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 14:goto u
case 16:goto v
case 17:goto w
default:s=8793884
}
x:b=s
a: *_i32(a,uint32(d))=b
Fn13878(m,8615657,d)
a=m.M
F=m.ExcPending
if F!=0{goto y
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=0
H= *_i32(a,uint32(l0))
w=H
z:m.G0=d+16
return w
c:Fn12090(m,h,l0)
a=m.M
y=m.ExcPending
if y==0{z=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
g=z
e=28089048
goto d
}
y:return 0
b:I= *_i32(a,uint32(l1)+12)
u=l0+I
J= *_i32(a,uint32(t))
K= *_i32(a,uint32(J)+16)
f= *_i32(a,uint32(K)+4)
*_i32(a,uint32(u))=f
L=int32(*_u8(a,uint32(f)+4))
if L&64!=0{goto A
}
N= *_i32(a,uint32(f))
*_i32(a,uint32(f))=N+1
v=262
B: *_i32(a,uint32(u)+8)=v
O= *_i32(a,uint32(l0))
w=O+28
goto z
e:l= *_i32(a,uint32(e))
A=int32(*_u8(a,uint32(l)+16))
c=l+8
n=A
goto f
v:s=8787396
goto x
j:b=8879606
goto a
i:b=8905609
goto a
q:base.Wasm_trap_unreachable()
for{}
w:b=8524527
goto a
u:b=9023364
goto a
t:b=9017202
goto a
n:b=8423666
goto a
s:b=8952703
goto a
r:b=8952984
goto a
p:b=8987399
goto a
m:b=8850815
goto a
l:b=8524692
goto a
k:b=8482294
goto a
o:C= *_i32(a,uint32(q))
D= *_i32(a,uint32(C)+16)
E= *_i32(a,uint32(D)+4)
b=E+20
goto a
g:p= *_i32(a,uint32(c))
B=int32(*_u8(a,uint32(p)+16))
q=p+8
r=B
goto h
A:v=6
goto B
}
func Fn12969(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,d,r,f,s,t,u,g,v,h,i,w,j,b,k,l int32
var n,x,e,o,y,c,z,p,A,B int32
var C int64
q=m.G0
d=q-16
m.G0=d
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l1)+16)
f=r& -4
s=int32(*_u8(a,uint32(l1)+25))
if s!=1{goto a
}
t=int32(*_u8(a,uint32(l1)+26))
switch t{case 0:goto d
case 1:goto b
default:}
a:i=Fn12088(m,d+12,f,3,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto e
}
if i!=0{goto f
}
j=28089048
g:b=j
h:k= *_i32(a,uint32(b)+8)
if k&65280==0{c=b
goto c
}
if k&255==10{goto i
}
e=b
j:o= *_i32(a,uint32(e))
y= *_i32(a,uint32(o))
*_i32(a,uint32(o))=y+1
c=e
c:C= *_i64(a,uint32(c))
z= *_i32(a,uint32(l1)+12)
p=l0+z
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(p)+8)=A
*_i64(a,uint32(p))=C
B= *_i32(a,uint32(l0))
m.G0=d+16
return B+28
b:v= *_i32(a,uint32(l0)+40)
h= *_i32(a,uint32(v+f+4))
if h!=0{b=h
goto h
}
goto a
d:u= *_i32(a,uint32(l1)+8)
g=1
if uint32(g)<uint32(u&15-g){goto a
}
goto b
e:return 0
f:j=i
goto g
i:l= *_i32(a,uint32(b))
n=l+8
x=int32(*_u8(a,uint32(l)+17))
if x==0{c=n
goto c
}
e=n
goto j
}
func Fn12987(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,c,j,k,z,l,n,o,A,b,p,B,C,q,D,r int32
var E,s,t,d,F,u,h,e,G,f,H,v,I,J,w,K int32
var x,L,N,i int32
var g,O,P int64
y= *_i32(a,uint32(l1)+4)
c=l0+y
j=int32(*_u8(a,uint32(c)+8))
switch j-4{case 0:o=c
goto b
default:l=j
n=c
case 6:goto f
}
g:if l&255==4{o=n
goto b
}
return l1+28
b:A= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(A))
g= *_i64(a,uint32(o))
p=0
B=int32(*_u8(a,uint32(b)+8))
if B&4!=0{goto h
}
r= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(r+(E|base.I32_wrap_i64(g))<<2))
if s== -1{h=p
goto a
}
t=s
i:d=t+r
P= *_i64(a,uint32(d)+16)
if P!=g{goto c
}
F= *_i32(a,uint32(d)+24)
if F!=0{goto c
}
e=d
d:G= *(*int32)(unsafe.Add(a,_consts[91]))
f=G-1
if e!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[91]))=f
J= *_i32(a,uint32(l1)+16)
if f==0{goto k
}
l:w=l1+J
K=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if K!=1{i=w
goto e
}
x=w
m:L=Fn12112(m,l0,x)
a=m.M
N=m.ExcPending
if N!=0{goto n
}
i=L
e:return i
f:k= *_i32(a,uint32(c))
z=int32(*_u8(a,uint32(k)+16))
l=z
n=k+8
goto g
a:e=h
goto d
h:O=int64(*_u32(a,uint32(b)+20))
if uint64(g)<uint64(O){goto o
}
p:e=0
goto d
o:C= *_i32(a,uint32(b)+16)
q=C+base.I32_wrap_i64(g)<<4
D=int32(*_u8(a,uint32(q)+8))
if D!=0{h=q
goto a
}
goto p
q:h=p
goto a
c:u= *_i32(a,uint32(d)+12)
if u!= -1{t=u
goto i
}
goto q
j: *(*int32)(unsafe.Add(a,_consts[91]))=f
H= *_i32(a,uint32(e))
if f==0{goto r
}
s:v=l1+H
I=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if I==1{x=v
goto m
}
i=v
goto e
r: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
k: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return 0
}
func Fn12989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,c,o,p,E,q,r,s,F,t,b,h,G,u,i,v int32
var d,e,w,H,I,x,j,y,k,f,J,g,K,z,L,N int32
var A,O,B,P,Q,l int32
var C,R,S,n,T int64
_=R
D= *_i32(a,uint32(l1)+4)
c=l0+D
o=int32(*_u8(a,uint32(c)+8))
switch o-6{case 0:s=c
goto b
default:q=o
r=c
case 4:goto f
}
g:if q&255==6{s=r
goto b
}
return l1+28
b:F= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(F))
b= *_i32(a,uint32(s))
C= *_i64(a,uint32(b)+8)
if C==0{goto h
}
n=C
i:h= *_i32(a,uint32(t)+16)
G= *_i32(a,uint32(t)+12)
u= *_i32(a,uint32(h+(G|base.I32_wrap_i64(n))<<2))
if u== -1{goto j
}
i=u+h
v= *_i32(a,uint32(i)+24)
if v==b{k=i
goto c
}
d=i
e=v
k:T= *_i64(a,uint32(d)+16)
if T!=n{goto a
}
if e==0{goto a
}
w= *_i32(a,uint32(e)+16)
H= *_i32(a,uint32(b)+16)
if w!=H{goto a
}
I=Fn37983(m,e+20,b+20,w)
a=m.M
if I==0{k=d
goto c
}
a:x= *_i32(a,uint32(d)+12)
if x== -1{goto l
}
j=x+h
y= *_i32(a,uint32(j)+24)
if y!=b{d=j
e=y
goto k
}
k=j
c:f=k
d:J= *(*int32)(unsafe.Add(a,_consts[91]))
g=J-1
if f!=0{goto m
}
*(*int32)(unsafe.Add(a,_consts[91]))=g
N= *_i32(a,uint32(l1)+16)
if g==0{goto n
}
o:A=l1+N
O=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if O!=1{l=A
goto e
}
B=A
p:P=Fn12112(m,l0,B)
a=m.M
Q=m.ExcPending
if Q!=0{goto q
}
l=P
e:return l
f:p= *_i32(a,uint32(c))
E=int32(*_u8(a,uint32(p)+16))
q=E
r=p+8
goto g
h:R=Fn13772(m,b)
a=m.M
S= *_i64(a,uint32(b)+8)
n=S
goto i
j:f=0
goto d
l:f=0
goto d
m: *(*int32)(unsafe.Add(a,_consts[91]))=g
K= *_i32(a,uint32(f))
if g==0{goto r
}
s:z=l1+K
L=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if L==1{B=z
goto p
}
l=z
goto e
r: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
n: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
q:return 0
}
func Fn13024(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,n,b,d,e,o,f,p,g,q,h,i,r,s,t,u int32
var v,w,x,j,k,y,z,A,l int32
_=w
c=2
n= *_i32(a,uint32(l1)+4)
b=l0+n
d=int32(*_u8(a,uint32(b)+8))
if uint32(c)<=uint32(d){goto d
}
f=b
e:p= *_i32(a,uint32(l1)+12)
g=l0+p
q= *_i32(a,uint32(l1)+16)
h=q&3
if h!=0{goto f
}
*_i32(a,uint32(g)+8)=1
r=int32(*_u8(a,uint32(f)+8))
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l1)+16))
if s&4!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[51]))
if u==0{goto a
}
v= *_i32(a,uint32(l0))
l=v
g:return l
a:w=27830836
x= *(*int32)(unsafe.Add(a,_consts[91]))
j=x-1
*(*int32)(unsafe.Add(a,_consts[91]))=j
k= *_i32(a,uint32(l1)+8)
if j==0{goto h
}
i:y=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if y!=1{l=k
goto g
}
z=Fn12112(m,l0,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return z
c:return l1+28
d:if d!=10{goto c
}
e= *_i32(a,uint32(b))
o=int32(*_u8(a,uint32(e)+16))
if 2<=uint32(o){goto c
}
f=e+8
goto e
f:if h!=1{goto j
}
i=c
k: *_i32(a,uint32(g)+8)=i
goto a
j:i=3
goto k
b:return 0
h: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
}
func Fn13031(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,c,d,o,e,f,b,p,q,g,r,h,s int32
var t,u,v,w,x,y,z,i,A,B,C,D int32
_=y
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+12)
c=l0+n
d=1
*_i32(a,uint32(c)+8)=d
o= *(*int32)(unsafe.Add(a,_consts[93]))
e= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(o+e<<2))
b= *_i32(a,uint32(f)+36)
if b&d!=0{goto d
}
g=b
e:r=int32(*_u8(a,uint32(f)))
if r==1{goto f
}
h=28094504
g:s= *_i32(a,uint32(h))
t= *_i32(a,uint32(g+s<<2))
if t!=3{goto h
}
v= *(*int32)(unsafe.Add(a,_consts[94]))
w= *_i32(a,uint32(v+e<<2))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i:y=27830836
z= *(*int32)(unsafe.Add(a,_consts[91]))
i=z-1
*(*int32)(unsafe.Add(a,_consts[91]))=i
if i==0{goto j
}
k:A=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if A==1{goto l
}
b:C= *_i32(a,uint32(l0))
D=m.G0
m.G0=D+32
return C+28
c:base.Wasm_trap_unreachable()
for{}
d:p= *(*int32)(unsafe.Add(a,_consts[65]))
q= *_i32(a,uint32(p+b))
g=q
goto e
f:h=28094508
goto g
h:Fn12064(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto i
}
a:return 0
j: *(*int32)(unsafe.Add(a,_consts[91]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
l:Fn12099(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn13225(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,c,f,k,l,n,o,d,p,e,q,g,r,s,h int32
var t,u,v,i,w,x int32
_,_=r,t
j=m.G0
b=j-16
m.G0=b
c= *_i32(a,uint32(l0)+148)
if c==0{goto b
}
f=0
*_i32(a,uint32(c)+148)=f
*_i32(a,uint32(l0)+148)=f
k= *_i32(a,uint32(l1)+136)
if k!=0{goto b
}
l= *_i32(a,uint32(l1)+148)
if l!=0{goto b
}
*_i32(a,uint32(l1)+148)=c
*_i32(a,uint32(c)+148)=l1
b: *_i32(a,uint32(l0)+136)=l1
n= *_i32(a,uint32(l1)+140)
switch n{case 0:goto c
case 1:goto d
default:}
o= *_i32(a,uint32(l1)+144)
h=o
e: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l0
t=Fn13300(m,h,base.I64_extend_i32_u(l0),b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+140)
i=v+1
f: *_i32(a,uint32(l1)+140)=i
w=int32(*_u8(a,uint32(l0)+204))
x=w|8
*_u8(a,uint32(l0)+204)=uint8(x)
m.G0=b+16
return
d:d=Fn11440(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn13253(m,d,e,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g= *_i32(a,uint32(l1)+144)
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=g
r=Fn13300(m,d,base.I64_extend_i32_u(g),b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+144)=d
h=d
goto e
c: *_i32(a,uint32(l1)+144)=l0
i=1
goto f
a:return
}
func Fn13285(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,c,l int64
var n,d,o,p,q,r,s,t,u,v,w,x,y,e,f,z int32
var g,h,b,A,i,B,C int32
_,_,_=o,q,u
j= *_i64(a,uint32(l1)+8)
if j==0{goto c
}
d:d= *_i32(a,uint32(l0)+8)
if d&12!=0{goto e
}
f:s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(l0)+28)
if uint32(s)<uint32(t){goto a
}
u=Fn13288(m,l0,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:w=int32(*_u8(a,uint32(l1)+4))
if w&64==0{goto g
}
h:e= *_i32(a,uint32(l0)+20)
f=1
*_i32(a,uint32(l0)+20)=e+f
z= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=z+f
g= *_i32(a,uint32(l0)+16)
h=e<<5
b=g+h
A= *_i32(a,uint32(l0)+12)
c= *_i64(a,uint32(l1)+8)
i=g+(A|base.I32_wrap_i64(c))<<2
B= *_i32(a,uint32(i))
*_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(i))=h
l= *_i64(a,uint32(l2))
C= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=C
*_i64(a,uint32(b))=l
return b
c:n= *_i32(a,uint32(l1)+16)
k=Fn13773(m,l1+20,n)
a=m.M
*_i64(a,uint32(l1)+8)=k
goto d
e:if d&8!=0{goto i
}
q=Fn13267(m,l0,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto f
i:o=Fn13266(m,l0,0)
a=m.M
p=m.ExcPending
if p==0{goto a
}
b:return 0
g:x= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=x+1
y= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=y& -17
goto h
}
func Fn13446(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,s,d,b,h,t,u,v,w,i,x,y,z int32
var e,A,B,c,C,j,k,l,D,g,n,E,f,F,G int32
var H int64
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l0)+28)
if r!=0{goto f
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d)+48)
if b==0{goto g
}
u=int32(*_u8(a,uint32(d)+52))
if u!=0{e=b
goto c
}
v=1
*_u8(a,uint32(d)+52)=uint8(v)
w= *_i32(a,uint32(b)+64)
i= *_i32(a,uint32(w)+20)
if i==0{e=b
goto c
}
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[51]))
if y!=0{goto a
}
z= *_i32(a,uint32(d)+48)
e=z
c:A= *_i32(a,uint32(e)+64)
B= *_i32(a,uint32(A)+8)
c=m.T0[B].(func(*base.Module,int32)int32)(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if c==0{goto a
}
j= *_i32(a,uint32(c)+8)
if j&65280==0{f=c
goto d
}
if j&255==10{goto h
}
g=c
i:n= *_i32(a,uint32(g))
E= *_i32(a,uint32(n))
*_i32(a,uint32(n))=E+1
f=g
d:H= *_i64(a,uint32(f))
F= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l1)+8)=F
*_i64(a,uint32(l1))=H
a:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto a
}
b:return
g:h=0
Fn13876(m,h,9022345,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
h:k= *_i32(a,uint32(c))
l=k+8
D=int32(*_u8(a,uint32(k)+17))
if D==0{f=l
goto d
}
g=l
goto i
}
func Fn13566(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,b,e,f,g,h,i,o,d,j,p,c,q,r,s,k int32
var t,u,v,w,l,x,y,z,A,B,C int32
n=m.G0
b=n-16
m.G0=b
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e)+288)
if f!=0{goto e
}
Fn13565(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
e:if l1!=0{goto f
}
k=1
g:t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=t+1
*_i32(a,uint32(b)+8)=k
u= *_i32(a,uint32(f)+8)
Fn12024(m,u,l0,b,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0))
l=w-1
*_i32(a,uint32(l0))=l
if l==0{goto h
}
z= *_i32(a,uint32(l0)+4)
if z&-1008==0{goto i
}
c:Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
f:g= *_i32(a,uint32(l1)+8)
if g&65280==0{c=l1
goto d
}
if g&255==10{goto j
}
d=l1
k:j= *_i32(a,uint32(d))
p= *_i32(a,uint32(j))
*_i32(a,uint32(j))=p+1
c=d
d:q= *_i32(a,uint32(c))
r= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=q
s= *_i32(a,uint32(c)+8)
k=s
goto g
j:h= *_i32(a,uint32(l1))
i=h+8
o=int32(*_u8(a,uint32(h)+17))
if o==0{c=i
goto d
}
d=i
goto k
a:return
h:Fn13596(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13803(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
i:Fn13207(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
goto c
}
func Fn13746(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32){a:=m.M
var w,b,i,j,x,y,c,e,k,f,z,g,A,B,l,C int32
var d,n,o,p,q,r,D,s,h,E,F,G,t,H,u,v int32
var I,J int32
_,_,_=x,A,F
w=m.G0
b=w-1088
m.G0=b
i=1
if uint32(l2)<=uint32(i){goto c
}
j=l2
d:x=Fn13800(m,l1,j,46,69,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn37997(m,b)
a=m.M
e= *_i32(a,uint32(l0))
if e!=0{goto e
}
g=c
f:A=Fn13743(m,l0,g,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l)+16)
d=g
n=l
o=C
g:if c!=0{goto h
}
i:p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+16)=d
if 18437736874454810623<uint64(base.I64_reinterpret_f64(l1)<<1){goto b
}
if l3==0{goto b
}
q=46
r=Fn37989(m,b,q)
a=m.M
D=int32(*_u8(a,uint32(r)))
if D==q{goto j
}
s=0
k:if s!=0{goto b
}
h=d+2
E= *_i32(a,uint32(l0)+4)
if uint32(E)<=uint32(h){goto l
}
u=p
v=d
m:I=12334
*_u16(a,uint32(u+v)+20)=uint16(I)
J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+16)=h
b:m.G0=b+1088
return
c:j=i
goto d
a:return
e:k= *_i32(a,uint32(e)+16)
f=k+c
z= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(z){d=f
n=e
o=k
goto g
}
g=f
goto f
h:base.MemoryCopy(m,n+o+20,b,c)
goto i
j:s=r
goto k
l:F=Fn13743(m,l0,h,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
t= *_i32(a,uint32(l0))
H= *_i32(a,uint32(t)+16)
u=t
v=H
goto m
}
func Fn13828(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,d,h,w,i,j,x,k,l,y,c,n,z,o,A,p int32
var B,C,q,D,r,E,s,t,f,F,u,g,b,G,H,I int32
var J,K,L,N,O int32
var e,P,Q,R int64
_=N
v=m.G0
d=v-16
m.G0=d
if l1==0{goto f
}
i=int32(*_u8(a,uint32(l1)+8))
if i==10{goto g
}
k=l1
l=i
h:if l&255!=8{goto i
}
c=l0-56
n= *_i32(a,uint32(k))
e=base.I64_extend_i32_u(int32(uint32(n)>>3))
z=int32(*_u8(a,uint32(l2)+9))
if z!=0{goto j
}
k:p=0
B=int32(*_u8(a,uint32(c)+8))
if B&4!=0{goto l
}
r= *_i32(a,uint32(c)+16)
E= *_i32(a,uint32(c)+12)
s= *_i32(a,uint32(r+(E|base.I32_wrap_i64(e))<<2))
if s== -1{g=p
goto c
}
t=s
m:f=t+r
Q= *_i64(a,uint32(f)+16)
if Q!=e{goto d
}
F= *_i32(a,uint32(f)+24)
if F!=0{goto d
}
b=f
e:if b!=0{goto n
}
Fn13816(m,n,c|1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn13300(m,c,e,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=d+16
return
f:h=0
Fn13876(m,h,8696090,h)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
g:j= *_i32(a,uint32(l1))
x=int32(*_u8(a,uint32(j)+16))
k=j+8
l=x
goto h
i:Fn13878(m,8521776,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:o= *_i32(a,uint32(l2))
A= *_i32(a,uint32(o))
*_i32(a,uint32(o))=A+1
goto k
c:b=g
goto e
l:P=int64(*_u32(a,uint32(c)+20))
if uint64(e)<uint64(P){goto o
}
p:b=0
goto e
o:C= *_i32(a,uint32(c)+16)
q=C+base.I32_wrap_i64(e)<<4
D=int32(*_u8(a,uint32(q)+8))
if D!=0{g=q
goto c
}
goto p
q:g=p
goto c
d:u= *_i32(a,uint32(f)+12)
if u!= -1{t=u
goto m
}
goto q
n:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(b)+4)
I= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=I
R= *_i64(a,uint32(l2))
J= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(d)+4)=H
*_i32(a,uint32(d))=G
*_i64(a,uint32(b))=R
Fn13803(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn13952(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,j,b,k,l,e,n,o,f,p,h,q,r,c,d,s int32
var i,t int32
_=n
g=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=g
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[95]))
n=base.B2i32(e==0)
if e==0{f=2
goto d
}
*_i32(a,uint32(b+8))=28116896
o= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b+12))=o
f=0
d:if e==0{goto e
}
r= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+12)
d=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
t=0
*_u8(a,uint32(c+i))=uint8(t)
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:if uint32(f)<=5{goto h
}
h=8984268
i: *_i32(a,uint32(b))=h
Fn10898(m,0,2,8623463,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
h:p= *_i32(a,uint32(f<<2)+uint32(_consts[97]))
h=p
goto i
f:base.MemoryCopy(m,i,r,c)
goto g
}
func Fn14223(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,w,l,d,x,y,n,o,p,q,r,g,b,z,s,A int32
var B,i,h,C,D,j,e,t,E,F,k,u,f int32
var v int64
_,_=A,E
c=0
if l0==c{f=c
goto a
}
w=int32(*_u8(a,uint32(l0)))
if w==0{f=c
goto a
}
l=28158228
f:d= *_i32(a,uint32(l))
if d==0{goto g
}
x=Fn37990(m,d+12,l0)
a=m.M
if x!=0{l=d
goto f
}
if l1!=0{i=d
goto c
}
y= *_i32(a,uint32(d)+4)
k=y
h:if k!=0{goto i
}
u=27832144
j:f=u
a:return f
c:h= *_i32(a,uint32(i)+4)
if h==0{goto d
}
C=Fn37990(m,h,l1)
a=m.M
if C!=0{goto d
}
t=h
k:E=27832128
F= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=F+1
k=t
goto h
g:if l1==0{goto l
}
n=1
o=Fn37997(m,l0)
a=m.M
p=o+13
v=base.I64_extend_i32_u(n)*base.I64_extend_i32_u(p)
q=base.I32_wrap_i64(v)
if uint32(n|p)<65536{g=q
goto m
}
if base.I32_wrap_i64(int64(uint64(v)>>32))!=0{goto n
}
r=q
o:g=r
m:b=Fn38022(m,g)
a=m.M
if b==0{goto b
}
z=int32(*_u8(a,uint32(b-4)))
if z&3==0{goto b
}
if g==0{goto b
}
base.MemoryFill(m,b,int32(0),g)
b:if b==0{f=c
goto a
}
s=o+1
if s!=0{goto p
}
q:A=28158228
B= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(b))=B
*(*int32)(unsafe.Add(a,_consts[99]))=b
i=b
goto c
l:return 27832144
n:r= -1
goto o
p:base.MemoryCopy(m,b+12,l0,s)
goto q
d:D=Fn37997(m,l1)
a=m.M
j=D+1
e=Fn38022(m,j)
a=m.M
if e==0{goto e
}
if j==0{goto e
}
base.MemoryCopy(m,e,l1,j)
e:if e==0{f=c
goto a
}
Fn38023(m,h)
a=m.M
*_i32(a,uint32(i)+4)=e
t=e
goto k
i:u=k
goto j
}
func Fn14238(m*base.Module)int32{a:=m.M
var aM,b,aN,aO,i,aP,R,S,T,aQ,r,s,aR,j,aS,U int32
var V,W,X,aT,t,u,aU,v,Y,k,l,Z,w,aV,x,aa int32
var y,z,aW,ab,aX,ac,c,A,n,d,B,ad,ae,af,aY,ag int32
var ah,ai,aj,ak,C,al,am,an,ao,aZ,ap,D,E,e,F,o int32
var p,aq,G,a0,H,ar,I,J,a1,as,a2,at,f,K,q,g int32
var L,au,av,aw,a3,ax,ay,az,aA,aB,N,aC,aD,aE,aF,a4 int32
var aG,O,aH,h,aI,aJ,P,aK,aL,Q int32
aM=m.G0
b=aM-16
m.G0=b
*_i64(a,uint32(b)+8)=0
aN= *(*int32)(unsafe.Add(a,_consts[100]))
aO= *(*int32)(unsafe.Add(a,_consts[101]))
i=1
aP= *(*int32)(unsafe.Add(a,_consts[102]))
if aP<=i{goto n
}
R= *(*int32)(unsafe.Add(a,_consts[103]))
if R==0{goto o
}
S=R+20
T= *_i32(a,uint32(S))
if 0<=T{r=T
goto c
}
aQ=int32(*_u8(a,uint32(S)+8))
if aQ!=1{r=i
goto c
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
r= -1
c:s=r
d:aR=m.Gophper.Tty_size(m,s,b+8)
a=m.M
if aR==0{goto e
}
j=0
aS= *(*int32)(unsafe.Add(a,_consts[102]))
if aS<=j{goto p
}
U= *(*int32)(unsafe.Add(a,_consts[103]))
if U==0{goto q
}
V=0
W=U+V
X= *_i32(a,uint32(W))
if V<=X{t=X
goto f
}
aT=int32(*_u8(a,uint32(W)+8))
if aT!=1{t=j
goto f
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
t= -1
f:u=t
g:aU=m.Gophper.Tty_size(m,u,b+8)
a=m.M
if aU==0{goto e
}
*_i64(a,uint32(b)+8)=0
Y=0
r:k=9212096
l=0
Fn37763(m)
a=m.M
Z=Fn37989(m,k,61)
a=m.M
if k==Z{goto s
}
w=Z-k
aV=int32(*_u8(a,uint32(w)+uint32(_consts[104])))
if aV!=0{c=l
goto a
}
x= *(*int32)(unsafe.Add(a,_consts[105]))
if x==0{c=l
goto a
}
aa= *_i32(a,uint32(x))
if aa==0{c=l
goto a
}
y=aa
z=x+4
t:aW=Fn38000(m,k,y,w)
a=m.M
if aW==0{goto u
}
v:ac= *_i32(a,uint32(z))
if ac!=0{y=ac
z=z+4
goto t
}
c=l
a:A=c
w:if A==0{e=Y
goto h
}
n=A
i:d=n+1
B=int32(*_i8(a,uint32(n)))
ad=B&255
if ad==32{n=d
goto i
}
if 4294967290<uint32(B-14){n=d
goto i
}
ae=1
switch ad-43{case 0:af=ae
goto j
default:case 2:goto x
}
ag=d-1
ah=B
ai=ae
y:aj=0
ak=ah-48
if uint32(ak)<=9{goto z
}
D=aj
A:if ai!=0{goto B
}
E=D
C: *_i32(a,uint32(b)+8)=E
e=E
h:F= *_i32(a,uint32(b)+12)
if 0<F{h=F
goto k
}
o=9220226
p=0
Fn37763(m)
a=m.M
aq=Fn37989(m,o,61)
a=m.M
if o==aq{goto D
}
G=aq-o
a0=int32(*_u8(a,uint32(G)+uint32(_consts[106])))
if a0!=0{f=p
goto b
}
H= *(*int32)(unsafe.Add(a,_consts[105]))
if H==0{f=p
goto b
}
ar= *_i32(a,uint32(H))
if ar==0{f=p
goto b
}
I=ar
J=H+4
E:a1=Fn38000(m,o,I,G)
a=m.M
if a1==0{goto F
}
G:at= *_i32(a,uint32(J))
if at!=0{I=at
J=J+4
goto E
}
f=p
b:K=f
H:if K==0{h=F
goto k
}
q=K
l:g=q+1
L=int32(*_i8(a,uint32(q)))
au=L&255
if au==32{q=g
goto l
}
if 4294967290<uint32(L-14){q=g
goto l
}
av=1
switch au-43{case 0:aw=av
goto m
default:case 2:goto I
}
ax=g-1
ay=L
az=av
J:aA=0
aB=ay-48
if uint32(aB)<=9{goto K
}
O=aA
L:if az!=0{goto M
}
aH=O
N:h=aH
k:aI=2
if h<=aI{goto O
}
aJ=h
P:if h<=0{goto Q
}
P=aJ
R: *(*int32)(unsafe.Add(a,_consts[100]))=P
aK=4
if e<=aK{goto S
}
aL=e
T:if e<=0{goto U
}
Q=aL
V: *(*int32)(unsafe.Add(a,_consts[101]))=Q
m.G0=b+16
return base.B2i32(Q!=aO)|base.B2i32(P!=aN)
e:v= *_i32(a,uint32(b)+8)
if 0<v{e=v
goto h
}
Y=v
goto r
n:s=i
goto d
o:s=i
goto d
p:u=j
goto g
q:u=j
goto g
s:A=0
goto w
W:c=ab+1
goto a
u:ab=y+w
aX=int32(*_u8(a,uint32(ab)))
if aX==61{goto W
}
goto v
j:aY=int32(*_i8(a,uint32(d)))
ag=d
ah=aY
ai=af
goto y
x:af=0
goto j
z:C=ag+1
al=ak
am=aj
X:an=10
ao=am*an-al
aZ=int32(*_i8(a,uint32(C)))
ap=aZ-48
if uint32(ap)<uint32(an){C=C+1
al=ap
am=ao
goto X
}
D=ao
goto A
B:E=0-D
goto C
D:K=0
goto H
Y:f=as+1
goto b
F:as=I+G
a2=int32(*_u8(a,uint32(as)))
if a2==61{goto Y
}
goto G
m:a3=int32(*_i8(a,uint32(g)))
ax=g
ay=a3
az=aw
goto J
I:aw=0
goto m
K:N=ax+1
aC=aB
aD=aA
Z:aE=10
aF=aD*aE-aC
a4=int32(*_i8(a,uint32(N)))
aG=a4-48
if uint32(aG)<uint32(aE){N=N+1
aC=aG
aD=aF
goto Z
}
O=aF
goto L
M:aH=0-O
goto N
O:aJ=aI
goto P
Q:P=24
goto R
S:aL=aK
goto T
U:Q=80
goto V
}
func Fn14261(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,o,f,p,q,r,g,h,i,s,b,c,j,d,t,k int32
var l,u,v,n,w,x,y,z,A int32
_,_,_=q,u,z
e= *(*int32)(unsafe.Add(a,_consts[107]))
if e!=0{goto a
}
q=28158372
r= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=r+l1
b:g= *(*int32)(unsafe.Add(a,_consts[110]))
h= *(*int32)(unsafe.Add(a,_consts[111]))
i=l1+h+1
s= *(*int32)(unsafe.Add(a,_consts[112]))
if uint32(s)<uint32(i){goto c
}
k=g
l=h
d:if l1!=0{goto e
}
f:u=28158364
v= *(*int32)(unsafe.Add(a,_consts[111]))
n=v+l1
*(*int32)(unsafe.Add(a,_consts[111]))=n
w= *(*int32)(unsafe.Add(a,_consts[110]))
x=0
*_u8(a,uint32(w+n))=uint8(x)
return
a:o= *(*int32)(unsafe.Add(a,_consts[108]))
f=o+e*20-4
p= *_i32(a,uint32(f))
*_i32(a,uint32(f))=p+l1
goto b
g:y= *(*int32)(unsafe.Add(a,_consts[73]))
z=Fn37951(m,9722571,24,1,y)
a=m.M
A=m.ExcPending
if A!=0{goto h
}
base.Wasm_trap_unreachable()
for{}
c:b=1
c=i<<(uint(b)%32)
*(*int32)(unsafe.Add(a,_consts[112]))=c
if uint32(c)<=uint32(b){goto i
}
j=c
j:d=Fn38025(m,g,j)
a=m.M
if d==0{goto g
}
*(*int32)(unsafe.Add(a,_consts[110]))=d
t= *(*int32)(unsafe.Add(a,_consts[111]))
k=d
l=t
goto d
i:j=b
goto j
e:base.MemoryCopy(m,k+l,l0,l1)
goto f
h:return
}
func Fn14411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,p,q,i,z,A,r,B,C,b,s,D,c,e,t,E int32
var f,j,u,F,k,v,l,w,n,G,H,d,I,J,x,K int32
var L,o,N,g,y int32
var O int64
h= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l0)+220)
q= *_i32(a,uint32(l0)+228)
if p==q{goto b
}
i=p
d:z= *_i32(a,uint32(i))
A=Fn37990(m,h,z)
a=m.M
if A!=0{goto e
}
if l2!=0{y=1
goto f
}
*_i32(a,uint32(l0)+4)=8874880
*_i32(a,uint32(l0))=4
O= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+16)=O
B= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+24)=B
g:y=0
f:return y
b:if h==0{goto h
}
C=Fn37993(m,h)
a=m.M
b=C
i:s= *_i32(a,uint32(l1)+4)
if s==0{goto j
}
D=Fn37993(m,s)
a=m.M
c=D
k:if b==0{goto a
}
if c==0{goto a
}
e=l0+228
t= *_i32(a,uint32(l0)+228)
E= *_i32(a,uint32(l0)+224)
if t==E{goto l
}
g=t
m: *_i32(a,uint32(g)+4)=c
*_i32(a,uint32(g))=b
*_i32(a,uint32(e))=g+8
return 1
e:r=i+8
if q!=r{i=r
goto d
}
goto b
h:b=0
goto i
j:c=0
goto k
a: *_i32(a,uint32(l0))=1
if b!=0{goto n
}
o:if c!=0{goto p
}
q:goto g
l:f=l0+220
j=l0+224
u=0
F= *_i32(a,uint32(j))
k= *_i32(a,uint32(f))
v=F-k
if 1073741822<v{o=u
goto c
}
l=1
w=v<<(uint(l)%32)
if uint32(w)<=uint32(l){goto r
}
n=w
s:if k!=0{goto t
}
H=Fn38022(m,n)
a=m.M
d=H
u:if d==0{o=u
goto c
}
I= *_i32(a,uint32(e))
J= *_i32(a,uint32(f))
*_i32(a,uint32(e))=d+(I-J)
x=1
K= *_i32(a,uint32(j))
L= *_i32(a,uint32(f))
*_i32(a,uint32(j))=d+(K-L)<<(uint(x)%32)
*_i32(a,uint32(f))=d
o=x
c:if o==0{goto a
}
N= *_i32(a,uint32(e))
g=N
goto m
r:n=l
goto s
t:G=Fn38025(m,k,n)
a=m.M
d=G
goto u
n:Fn38023(m,b)
a=m.M
goto o
p:Fn38023(m,c)
a=m.M
goto q
}
func Fn14589(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,F,k,l,n,c,o,G,p,q,r,d,s,H int32
var t,u,v,e,w,I,x,y,z,f,A,J,B,C,D,g int32
var E,K,h,L,N,O,P,Q,R,S,T,U,V int32
i= *_i32(a,uint32(l1)+20)
if i!=0{goto f
}
g:l=0
h:n= *_i32(a,uint32(l1)+20)
if n!=0{goto i
}
j:q=0
k:r= *_i32(a,uint32(l1)+20)
if r!=0{goto l
}
m:u=0
n:v= *_i32(a,uint32(l1)+20)
if v!=0{goto o
}
p:y=0
q:z= *_i32(a,uint32(l1)+20)
if z!=0{goto r
}
s:C=0
t:D= *_i32(a,uint32(l1)+20)
if D!=0{goto u
}
v:if l!=0{goto b
}
h= *_i32(a,uint32(l0)+80)
L= *_i32(a,uint32(l0)+76)
if L!=0{goto d
}
if h!=0{goto d
}
N= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l0)+uint32(_consts[113]))=N|1
Fn14615(m,l0,l1,8498094)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:if q|C==0{goto w
}
e:T= *_i32(a,uint32(l0)+76)
if T!=0{goto c
}
if y==0{goto c
}
if u!=0{goto c
}
Fn14611(m,l0,l1,0,604)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l0)+uint32(_consts[113]))=V|8
c:return
f:b=i
x:j= *_i32(a,uint32(b)+4)
if j==0{goto y
}
F= *_i32(a,uint32(j))
if F==10{l=b
goto h
}
y:k= *_i32(a,uint32(b))
if k!=0{b=k
goto x
}
goto g
i:c=n
z:o= *_i32(a,uint32(c)+4)
if o==0{goto A
}
G= *_i32(a,uint32(o))
if G==141{q=c
goto k
}
A:p= *_i32(a,uint32(c))
if p!=0{c=p
goto z
}
goto j
l:d=r
B:s= *_i32(a,uint32(d)+4)
if s==0{goto C
}
H= *_i32(a,uint32(s))
if H==154{u=d
goto n
}
C:t= *_i32(a,uint32(d))
if t!=0{d=t
goto B
}
goto m
o:e=v
D:w= *_i32(a,uint32(e)+4)
if w==0{goto E
}
I= *_i32(a,uint32(w))
if I==66{y=e
goto q
}
E:x= *_i32(a,uint32(e))
if x!=0{e=x
goto D
}
goto p
r:f=z
F:A= *_i32(a,uint32(f)+4)
if A==0{goto G
}
J= *_i32(a,uint32(A))
if J==39{C=f
goto t
}
G:B= *_i32(a,uint32(f))
if B!=0{f=B
goto F
}
goto s
u:g=D
H:E= *_i32(a,uint32(g))
Fn14639(m,l0,l1,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if E!=0{g=E
goto H
}
goto v
a:return
d:if h==0{goto b
}
P=Fn14630(m,l0,l1,8498094,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn14611(m,l0,l1,P,582)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
w:Fn14615(m,l0,l1,9107078)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
goto e
}
func Fn15428(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,h,i,v,w,x,y,z,A,B,e,j,b,k int32
var l,n,c,o,d,C,p,q,f,r,D,g,E,F,G int32
s=m.G0
t=m.G4
if s-t<65536{goto i
}
u=m.G0
m.G0=u-32
if l0==0{goto j
}
h= *_i32(a,uint32(l0)+4)
if 11<uint32(h){goto a
}
i=int32(1)<<(uint(h)%32)
if i&408==0{goto k
}
if l1==0{goto l
}
if l2<0{goto m
}
A=Fn15577(m,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
e=A
n:if e!=0{j=e
goto e
}
c:G=m.G0
m.G0=G+32
return
i:base.Wasm_trap_unreachable()
for{}
j:goto c
a:goto c
e:b= *_i32(a,uint32(l0)+40)
if b==0{goto d
}
if b==l0+44{goto d
}
k= *_i32(a,uint32(l0)+32)
if k==0{g=b
goto f
}
l= *_i32(a,uint32(k)+80)
if l==0{g=b
goto f
}
n= -1
if b==0{f=n
goto g
}
c=l
o:if c==0{f=n
goto g
}
o= *_i32(a,uint32(c)+16)
if o!=0{goto p
}
h:q= *_i32(a,uint32(c)+20)
if q!=0{c=q
goto o
}
f=0
g:r=f
q:if r!=0{goto d
}
D= *_i32(a,uint32(l0)+40)
g=D
f:E= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[E].(func(*base.Module,int32))(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d: *_i32(a,uint32(l0)+44)=0
*_i32(a,uint32(l0)+40)=j
goto a
k:if i&2054==0{goto a
}
v= *_i32(a,uint32(l0)+32)
w=Fn15367(m,v,l0,l1,l2|l2>>31)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if 0<=w{goto a
}
goto c
b:return
l:j=0
goto e
m:y=Fn15578(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e=y
goto n
p:d=o
r:if uint32(b)<uint32(d+20){goto s
}
C= *_i32(a,uint32(d)+4)
if!(uint32(C)<uint32(b)){r=1
goto q
}
s:p= *_i32(a,uint32(d))
if p!=0{d=p
goto r
}
goto h
goto h
}
func Fn15469(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,Q,aH,c,aI,R,ai,S,aj,ak,al,aJ,f,am,q,an int32
var aK,ao,r,aL,b,aM,ap,T,aN,aO,A,U,i,d,B,k int32
var aP,aq,C,ar,V,W,D,aQ,E,aR,as,X,l,s,Y,at int32
var au,aS,aT,t,u,F,av,g,aU,aw,aV,aW,Z,aX,aa,aY int32
var ax,aZ,h,ay,ab,a0,a1,G,ac,j,e,H,n,a2,az,I int32
var aA,ad,ae,J,a3,K,a4,aB,af,o,v,ag,aC,aD,a5,a6 int32
var w,x,L,aE,y,a7,ah,aF,aG,N,O,P,a8,a9,ba int32
var z int64
p=0
*_i32(a,uint32(l1))=p
*_i32(a,uint32(l2))=p
Q= -1
aH= *(*int32)(unsafe.Add(a,_consts[115]))
c=m.T0[aH].(func(*base.Module,int32)int32)(m,44)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if c==0{goto u
}
R=0
*_i32(a,uint32(c)+40)=R
z=0
*_i64(a,uint32(c)+32)=z
*_i64(a,uint32(c)+24)=z
*_i64(a,uint32(c)+16)=z
*_i64(a,uint32(c)+8)=z
*_i64(a,uint32(c))=z
ai=9439340
if l0==R{goto e
}
S=Fn37997(m,ai)
a=m.M
if S<=0{goto v
}
aj=int32(*_u8(a,uint32(l0)))
if aj==0{goto e
}
ak=0
if ak<S{goto w
}
al=ak
x:aJ=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
f=l0
am=aj
y:if am&255!=aJ{goto i
}
if f==ai{goto z
}
q=0
A:an=int32(*_u8(a,uint32(f+q)))
aK=int32(*_u8(a,uint32(q)+uint32(_consts[116])))
if an!=aK{goto i
}
if q==al-1{goto B
}
if an!=0{q=q+1
goto A
}
r=f
b:if r==0{goto C
}
ax=Fn15449(m,c,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ax!=0{N=c
O=p
P=ax
goto f
}
h= *_i32(a,uint32(c)+24)
ay=0
if h==ay{goto j
}
ab=int32(*_u8(a,uint32(h)))
if ab!=0{goto D
}
j:ah=p
k: *_i32(a,uint32(l1))=c
aF=ah
aG=0
E:N=0
O=aF
P=aG
f:Fn15450(m,N)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[a9].(func(*base.Module,int32))(m,O)
a=m.M
ba=m.ExcPending
if ba==0{return P
}
a:return 0
u:aF=p
aG=Q
goto E
e:r=R
goto b
v:r=l0
goto b
w:al=S
goto x
i:ao=int32(*_u8(a,uint32(f)+1))
if ao!=0{f=f+1
am=ao
goto y
}
goto e
z:r=f
goto b
B:r=f
goto b
C:aL= *(*int32)(unsafe.Add(a,_consts[117]))
b=m.T0[aL].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if b==0{goto F
}
ap=0
if b==ap{goto l
}
T=int32(*_u8(a,uint32(b)))
if T!=0{goto G
}
l:aW=Fn37997(m,b)
a=m.M
Z=aW+1
aX= *(*int32)(unsafe.Add(a,_consts[115]))
aa=m.T0[aX].(func(*base.Module,int32)int32)(m,Z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(c)+24)=aa
if aa==0{N=c
O=b
P=Q
goto f
}
if Z==0{ah=b
goto k
}
base.MemoryCopy(m,aa,b,Z)
ah=b
goto k
F:N=c
O=0
P=Q
goto f
G:if T==47{goto H
}
A=b
U=T
I:if U&255==0{g=A
goto c
}
i=A
d=A
B=U
k=ap
m:switch B&255-46{case 0:goto J
case 1:goto K
default:}
n:X=k+1
L:l=i
s=d+1
Y=B
M:at=Y&255
if at!=0{goto N
}
t=l
u=s-1
F=X
g:av=int32(*_u8(a,uint32(u)))
if av!=0{i=t
d=u
B=av
k=F
goto m
}
g=t
c:if uint32(b)<uint32(g){aw=g
goto O
}
aU=46
*_u8(a,uint32(g))=uint8(aU)
aw=g+1
O:aV=0
*_u8(a,uint32(aw))=uint8(aV)
goto l
H:aN=47
*_u8(a,uint32(b))=uint8(aN)
aO=int32(*_u8(a,uint32(b)+1))
A=b+1
U=aO
goto I
J:aq=int32(*_u8(a,uint32(d)+1))
switch aq-46{case 0:goto P
case 1:as=2
goto o
default:}
if aq==0{g=i
goto c
}
goto n
K:aP=int32(*_u8(a,uint32(d)+1))
d=d+1
B=aP
goto m
o:t=i
u=d+as
F=k
goto g
P:C=int32(*_u8(a,uint32(d)+2))
if C!=0{goto Q
}
ar=0
R:if ar!=0{goto n
}
if 0<k{goto S
}
aR=int32(*_u8(a,uint32(i)))
if aR!=47{X=k
goto L
}
if C==0{g=i
goto c
}
as=3
goto o
Q:ar=base.B2i32(C!=47)
goto R
S:V=i-1
if uint32(V)<=uint32(b){E=V
goto p
}
W=V
T:D=W-1
aQ=int32(*_u8(a,uint32(D)))
if aQ==47{E=W
goto p
}
if uint32(b)<uint32(D){W=D
goto T
}
E=D
p:if C==0{g=E
goto c
}
t=E
u=d+3
F=k-1
goto g
U:aT=47
*_u8(a,uint32(l))=uint8(aT)
t=l+1
u=s
F=X
goto g
N:if at==47{goto U
}
*_u8(a,uint32(l))=uint8(Y)
au=1
aS=int32(*_u8(a,uint32(s)))
l=l+au
s=s+au
Y=aS
goto M
D:if ab==47{goto V
}
G=h
ac=ab
W:if ac&255==0{y=G
goto d
}
j=G
e=G
H=ac
n=ay
q:switch H&255-46{case 0:goto X
case 1:goto Y
default:}
r:af=n+1
Z:o=j
v=e+1
ag=H
aa:aC=ag&255
if aC!=0{goto ab
}
w=o
x=v-1
L=af
h:aE=int32(*_u8(a,uint32(x)))
if aE!=0{j=w
e=x
H=aE
n=L
goto q
}
y=w
d:a7=0
*_u8(a,uint32(y))=uint8(a7)
goto j
V:a0=47
*_u8(a,uint32(h))=uint8(a0)
a1=int32(*_u8(a,uint32(h)+1))
G=h+1
ac=a1
goto W
X:az=int32(*_u8(a,uint32(e)+1))
switch az-46{case 0:goto ac
case 1:aB=2
goto s
default:}
if az==0{y=j
goto d
}
goto r
Y:a2=int32(*_u8(a,uint32(e)+1))
e=e+1
H=a2
goto q
s:w=j
x=e+aB
L=n
goto h
ac:I=int32(*_u8(a,uint32(e)+2))
if I!=0{goto ad
}
aA=0
ae:if aA!=0{goto r
}
if 0<n{goto af
}
a4=int32(*_u8(a,uint32(j)))
if a4!=47{af=n
goto Z
}
if I==0{y=j
goto d
}
aB=3
goto s
ad:aA=base.B2i32(I!=47)
goto ae
af:ad=j-1
if uint32(ad)<=uint32(h){K=ad
goto t
}
ae=ad
ag:J=ae-1
a3=int32(*_u8(a,uint32(J)))
if a3==47{K=ae
goto t
}
if uint32(h)<uint32(J){ae=J
goto ag
}
K=J
t:if I==0{y=K
goto d
}
w=K
x=e+3
L=n-1
goto h
ah:a6=47
*_u8(a,uint32(o))=uint8(a6)
w=o+1
x=v
L=af
goto h
ab:if aC==47{goto ah
}
*_u8(a,uint32(o))=uint8(ag)
aD=1
a5=int32(*_u8(a,uint32(v)))
o=o+aD
v=v+aD
ag=a5
goto aa
}
func Fn15501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,r,b,s,d,e,t,f,g,u,h,i,v,j int32
var w,x,k,y,z,l,A,B,C,D,n,c,E int32
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
r= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto g
}
n=0
h:c=n
c:E=m.G0
m.G0=E+32
return c
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
d= *_i32(a,uint32(l0))
if d!=0{goto i
}
j:f= *_i32(a,uint32(l0)+4)
if f!=0{goto k
}
l:h= *_i32(a,uint32(l0)+8)
if h==0{goto m
}
i=Fn15578(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=i
if i==0{goto d
}
c=b
goto c
b:k= *_i32(a,uint32(b)+4)
if k!=0{goto n
}
o:l= *_i32(a,uint32(b)+8)
if l!=0{goto p
}
e:C= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=0
goto h
i:e=Fn15578(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=e
if e==0{goto b
}
goto j
d:j= *_i32(a,uint32(b))
if j==0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
k:g=Fn15578(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+4)=g
if g==0{goto d
}
goto l
m:c=b
goto c
n:y= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[y].(func(*base.Module,int32))(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto o
p:A= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[A].(func(*base.Module,int32))(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
goto e
}
func Fn15642(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,e,f,o,x,p,c,y,q,r,g,h,s,z,t int32
var d,u,b,A,v,i,B,C,j,D,E,F,k,w,G int32
l= *_i32(a,uint32(l0)+32)
if l<=2{goto e
}
q=l
f:if 9<q{goto d
}
g:r=8419902
if l1==r{goto h
}
if l1==0{goto i
}
g=l1
h=r
j:s=int32(*_u8(a,uint32(g)))
z=int32(*_u8(a,uint32(h)))
if s!=z{goto k
}
t=1
if s!=0{g=g+t
h=h+t
goto j
}
d=1
a:if d==0{goto d
}
*_i32(a,uint32(l0)+32)=10
d:u= *_i32(a,uint32(l0)+188)
b= *_i32(a,uint32(l0)+192)
if u<b{goto l
}
if b<=0{goto m
}
if 536870911<uint32(b){goto n
}
v=1
i=int32(uint32(b+v)>>(uint(v)%32))+b
o:B= *_i32(a,uint32(l0)+196)
C= *(*int32)(unsafe.Add(a,_consts[118]))
j=m.T0[C].(func(*base.Module,int32,int32)int32)(m,B,i<<2)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if j==0{goto p
}
*_i32(a,uint32(l0)+192)=i
*_i32(a,uint32(l0)+196)=j
F= *_i32(a,uint32(l0)+188)
k=F
w=j
q: *_i32(a,uint32(w+k<<2))=l1
*_i32(a,uint32(l0)+188)=k+1
*_i32(a,uint32(l0)+184)=l1
return
e:n=9090332
if l1==n{goto r
}
if l1==0{goto s
}
e=l1
f=n
t:o=int32(*_u8(a,uint32(e)))
x=int32(*_u8(a,uint32(f)))
if o!=x{goto u
}
p=1
if o!=0{e=e+p
f=f+p
goto t
}
c=1
c:if c!=0{goto v
}
y= *_i32(a,uint32(l0)+32)
q=y
goto f
r:c=1
goto c
s:c=0
goto c
u:c=0
goto c
v: *_i32(a,uint32(l0)+32)=3
goto g
h:d=1
goto a
i:d=0
goto a
k:d=0
goto a
n:Fn15273(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
return
l:A= *_i32(a,uint32(l0)+196)
k=u
w=A
goto q
m:i=10
goto o
b:return
p:Fn15273(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
}
func Fn15654(m*base.Module,l0 int32)int32{a:=m.M
var J,n,o,K,as,L,b,at,N,p,q,O,au,P,c,av int32
var Q,r,s,R,aw,S,d,ax,T,t,u,U,ay,V,e,az int32
var W,v,w,X,aA,Y,f,aB,Z,x,y,aa,aC,ab,g,aD int32
var ac,z,A,ad,aE,ae,h,aF,af,B,C,ag,aG,ah,i,aH int32
var ai,D,E,aj,aI,ak,j,aJ,al,F,G,am,aK,an,k,aL int32
var ao,H,I,ap,aM,aq,l,ar,aN int32
J=8438235
if J==l0{goto l
}
if l0==0{goto m
}
n=J
o=l0
n:K=int32(*_u8(a,uint32(n)))
as=int32(*_u8(a,uint32(o)))
if K!=as{goto o
}
L=1
if K!=0{n=n+L
o=o+L
goto n
}
b=1
a:if b!=0{goto p
}
N=8997757
if N==l0{goto q
}
if l0==0{goto r
}
p=N
q=l0
s:O=int32(*_u8(a,uint32(p)))
au=int32(*_u8(a,uint32(q)))
if O!=au{goto t
}
P=1
if O!=0{p=p+P
q=q+P
goto s
}
c=1
b:if c!=0{goto u
}
Q=8828291
if Q==l0{goto v
}
if l0==0{goto w
}
r=Q
s=l0
x:R=int32(*_u8(a,uint32(r)))
aw=int32(*_u8(a,uint32(s)))
if R!=aw{goto y
}
S=1
if R!=0{r=r+S
s=s+S
goto x
}
d=1
c:if d!=0{goto z
}
T=8636729
if T==l0{goto A
}
if l0==0{goto B
}
t=T
u=l0
C:U=int32(*_u8(a,uint32(t)))
ay=int32(*_u8(a,uint32(u)))
if U!=ay{goto D
}
V=1
if U!=0{t=t+V
u=u+V
goto C
}
e=1
d:if e!=0{goto E
}
W=9090276
if W==l0{goto F
}
if l0==0{goto G
}
v=W
w=l0
H:X=int32(*_u8(a,uint32(v)))
aA=int32(*_u8(a,uint32(w)))
if X!=aA{goto I
}
Y=1
if X!=0{v=v+Y
w=w+Y
goto H
}
f=1
e:if f!=0{goto J
}
Z=8419216
if Z==l0{goto K
}
if l0==0{goto L
}
x=Z
y=l0
M:aa=int32(*_u8(a,uint32(x)))
aC=int32(*_u8(a,uint32(y)))
if aa!=aC{goto N
}
ab=1
if aa!=0{x=x+ab
y=y+ab
goto M
}
g=1
f:if g!=0{goto O
}
ac=8476040
if ac==l0{goto P
}
if l0==0{goto Q
}
z=ac
A=l0
R:ad=int32(*_u8(a,uint32(z)))
aE=int32(*_u8(a,uint32(A)))
if ad!=aE{goto S
}
ae=1
if ad!=0{z=z+ae
A=A+ae
goto R
}
h=1
g:if h!=0{goto T
}
af=8952291
if af==l0{goto U
}
if l0==0{goto V
}
B=af
C=l0
W:ag=int32(*_u8(a,uint32(B)))
aG=int32(*_u8(a,uint32(C)))
if ag!=aG{goto X
}
ah=1
if ag!=0{B=B+ah
C=C+ah
goto W
}
i=1
h:if i!=0{goto Y
}
ai=9090332
if ai==l0{goto Z
}
if l0==0{goto aa
}
D=ai
E=l0
ab:aj=int32(*_u8(a,uint32(D)))
aI=int32(*_u8(a,uint32(E)))
if aj!=aI{goto ac
}
ak=1
if aj!=0{D=D+ak
E=E+ak
goto ab
}
j=1
i:if j!=0{goto ad
}
al=8419902
if al==l0{goto ae
}
if l0==0{goto af
}
F=al
G=l0
ag:am=int32(*_u8(a,uint32(F)))
aK=int32(*_u8(a,uint32(G)))
if am!=aK{goto ah
}
an=1
if am!=0{F=F+an
G=G+an
goto ag
}
k=1
j:if k!=0{goto ai
}
ao=8792282
if ao==l0{goto aj
}
if l0==0{goto ak
}
H=ao
I=l0
al:ap=int32(*_u8(a,uint32(H)))
aM=int32(*_u8(a,uint32(I)))
if ap!=aM{goto am
}
aq=1
if ap!=0{H=H+aq
I=I+aq
goto al
}
l=1
k:if l!=0{goto an
}
ar=24091576
ao:aN= *_i32(a,uint32(ar)+4)
return aN
l:b=1
goto a
m:b=0
goto a
o:b=0
goto a
p:at= *(*int32)(unsafe.Add(a,_consts[119]))
return at
q:c=1
goto b
r:c=0
goto b
t:c=0
goto b
u:av= *(*int32)(unsafe.Add(a,_consts[120]))
return av
v:d=1
goto c
w:d=0
goto c
y:d=0
goto c
z:ax= *(*int32)(unsafe.Add(a,_consts[121]))
return ax
A:e=1
goto d
B:e=0
goto d
D:e=0
goto d
E:az= *(*int32)(unsafe.Add(a,_consts[122]))
return az
F:f=1
goto e
G:f=0
goto e
I:f=0
goto e
J:aB= *(*int32)(unsafe.Add(a,_consts[123]))
return aB
K:g=1
goto f
L:g=0
goto f
N:g=0
goto f
O:aD= *(*int32)(unsafe.Add(a,_consts[124]))
return aD
P:h=1
goto g
Q:h=0
goto g
S:h=0
goto g
T:aF= *(*int32)(unsafe.Add(a,_consts[125]))
return aF
U:i=1
goto h
V:i=0
goto h
X:i=0
goto h
Y:aH= *(*int32)(unsafe.Add(a,_consts[126]))
return aH
Z:j=1
goto i
aa:j=0
goto i
ac:j=0
goto i
ad:aJ= *(*int32)(unsafe.Add(a,_consts[127]))
return aJ
ae:k=1
goto j
af:k=0
goto j
ah:k=0
goto j
ai:aL= *(*int32)(unsafe.Add(a,_consts[128]))
return aL
aj:l=1
goto k
ak:l=0
goto k
am:l=0
goto k
an:ar=24091568
goto ao
}
func Fn15837(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,g,c,s,h,t,u,v,w,b,i,j,x,d int32
var e,y,k,l,z,n,A,B,C,D,o,f,E int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
if l1!=0{goto e
}
b:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
e:if l0!=0{goto f
}
g:h= *_i32(a,uint32(l1)+28)
if h!=0{goto h
}
i:v= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[v].(func(*base.Module,int32))(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
c:i= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b))
x= *_i32(a,uint32(b)+4)
if x<=j{goto j
}
o=i
f=j
k: *_i32(a,uint32(b))=f+1
*_i32(a,uint32(o+f<<2))=l1
goto b
f:g= *_i32(a,uint32(l0)+68)
if g!=0{b=g
goto c
}
c=Fn15844(m,l0,40)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+68)=c
if c!=0{b=c
goto c
}
goto g
a:return
h:t= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[t].(func(*base.Module,int32))(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto i
j:d=4
e=Fn15576(m,i,d,b+d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e!=0{*_i32(a,uint32(b)+8)=e
D= *_i32(a,uint32(b))
o=e
f=D
goto k
}
k=0
l= *_i32(a,uint32(l0)+12)
if l==k{goto l
}
n=k
m:A= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=A+1
B= *_i32(a,uint32(l0))
Fn15147(m,l,n,B,19,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
l:z= *_i32(a,uint32(l0)+4)
n=z
goto m
}
func Fn15910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var c,o,d,p,q,g,r,s,t,e,h,f,u,v,i,j int32
var b,w,x,y,z,A,B,k,l,n,C int32
c=0
o=m.G0
d=o-16
m.G0=d
if l0!=0{goto c
}
e=c
h=c
f=0
d:if f|e==0{goto e
}
i=f
j=h
f: *_i32(a,uint32(d)+12)=l8
b=0
w=Fn15150(m,e,i,j,l0,l1,16,l2,l3,b,b,l4,l5,l6,b,b,l7,l8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<=w{goto b
}
if l0!=0{goto g
}
k=0
l=c
n=0
h:Fn15147(m,n,l,k,16,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=d+16
return
c:p= *_i32(a,uint32(l0)+16)
if p==2{goto b
}
if l3!=1{goto i
}
g=12
j:r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0+g))
e=r
h=s
f=t
goto d
i: *_i32(a,uint32(l0)+16)=l2
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=q+1
g=8
goto j
e:u= *(*int32)(unsafe.Add(a,_consts[129]))
v= *(*int32)(unsafe.Add(a,_consts[130]))
i=v
j=u
goto f
a:return
g: *_i32(a,uint32(l0)+16)=2
y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=y+1
z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l0)+24)
k=z
l=A
n=B
goto h
}
func Fn15917(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,p,b,q,r,c,s,i,j,k,t,u,v,w,l,x int32
var y,z,A,B,n,C,D,d,e,f,g,E,o,F,G,H int32
var I int32
h=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=h
q= *_i32(a,uint32(l1)+20)
Fn15903(m,b+12,l0,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(l1)+36)
if i!=0{goto f
}
if c!=0{e=h
f=c
goto b
}
A=Fn15592(m,0,9542285)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
c:e=d
f=d
b:g=0
Fn15894(m,l0,2,3035,l1,g,9814584,s,f,g,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o= *_i32(a,uint32(b)+12)
if o!=0{goto g
}
h:if e!=0{goto i
}
d:m.G0=b+16
return
a:return
e:C=Fn15592(m,n,9542285)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto c
f:j= *_i32(a,uint32(i)+8)
if j==0{goto j
}
t=Fn15578(m,8391101)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn15592(m,t,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=Fn15592(m,v,8390771)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{n=l
goto e
}
y=Fn15592(m,l,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=y
goto c
j:k=0
if c!=0{e=k
f=c
goto b
}
n=k
goto e
g:F= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[F].(func(*base.Module,int32))(m,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto h
i:H= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[H].(func(*base.Module,int32))(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn15939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var o,c,p,q,g,b,h,r,i,s,t,u,v,j,w,x int32
var y,k,z,A,e,l,f,d,B,n,C,D,E,F int32
_=p
o=m.G0
c=o-32
m.G0=c
*_i32(a,uint32(c)+28)=0
p=Fn15902(m,c+28,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if l7==0{goto e
}
h=l7
f:r= *_i32(a,uint32(c)+28)
if l5==0{goto g
}
s=Fn15578(m,8391101)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=Fn15592(m,s,l5)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
j=Fn15592(m,u,8390771)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if l4==0{k=j
goto c
}
x=Fn15592(m,j,l4)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=x
h:l=e
f=e
i:d=0
*_i32(a,uint32(c+16))=d
*_i32(a,uint32(c)+12)=h
*_i32(a,uint32(c)+8)=l
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=r
Fn15910(m,l0,l2,3004,2,d,d,d,9801973,c)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
n= *_i32(a,uint32(c)+28)
if n!=0{goto j
}
k:if f!=0{goto l
}
d:m.G0=c+32
return
b:return
e:switch l6-1{case 0,3:g=8718872
goto m
case 1:goto n
case 2,8,9,10,11,12,18,19,20:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 13:goto t
case 14:goto u
case 15:goto v
case 16:goto w
case 17:goto x
case 21:goto y
case 22:goto z
case 23:goto A
case 24:goto B
case 25:goto C
default:}
switch l6-2000{case 0:goto D
case 1:goto E
default:}
o:g=8486425
m:b=g
a:h=b
goto f
E:b=8719903
goto a
D:b=8990488
goto a
n:b=9512072
goto a
A:b=8480609
goto a
z:b=8480585
goto a
y:b=8480636
goto a
B:b=8949671
goto a
s:b=9526375
goto a
r:b=9530713
goto a
q:b=9530657
goto a
x:b=8731458
goto a
v:b=8718477
goto a
w:b=8718454
goto a
u:b=8731494
goto a
C:b=8901933
goto a
t:b=8731438
goto a
p:b=8718586
goto a
c:z=Fn15592(m,k,9542285)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
e=z
goto h
g:i=0
if l4!=0{l=l4
f=i
goto i
}
k=i
goto c
j:C= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[C].(func(*base.Module,int32))(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(c)+28)=0
goto k
l:E= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[E].(func(*base.Module,int32))(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto d
goto d
}
func Fn16030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,o,p,f,q,g,r,s,b,t,u,v,w,x,h,y int32
var z,c,A,B,i,C,D,E,j,F,k,G,H,l,d,I int32
var e,J,K,L int32
n=Fn15578(m,9582284)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l1))
f=p-1000
if uint32(f)<=11{goto c
}
g=8650182
d:r=Fn15592(m,n,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=Fn15592(m,r,8996270)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
switch l3{case 0:goto e
case 1:goto f
default:h=b
}
g:y=Fn15592(m,h,8767013)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=y
h:if l4!=0{goto i
}
i=c
j:C=Fn15592(m,i,9582283)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l2))
j=E-1000
if uint32(j)<=11{goto k
}
k=8650182
l:G=Fn15592(m,C,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l5!=0{goto m
}
l=9582284
n:d=Fn15592(m,G,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=0
Fn15919(m,l0,1717,l1,0,d,e,e,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d!=0{goto o
}
b:return
a:return
c:q= *_i32(a,uint32(f<<2)+uint32(_consts[131]))
g=q
goto d
e:w=Fn15592(m,b,8697679)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=w
goto g
f:u=Fn15592(m,b,8767024)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
goto h
i:A=Fn15592(m,c,8697676)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=A
goto j
k:F= *_i32(a,uint32(j<<2)+uint32(_consts[131]))
k=F
goto l
m:l=8920888
goto n
o:K= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[K].(func(*base.Module,int32))(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn16274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,c,s,b,t,f,g,u,v,h,w,x,i,j,e,k int32
var y,z,l,n,o,p,q,d,A,B,C int32
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+8)
if s!=0{goto b
}
*_i32(a,uint32(l0)+8)=l1
b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
Fn15149(m,b+136)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+148)=2
*_i32(a,uint32(b)+140)=l1
*_i32(a,uint32(b)+136)=13
v= *_i32(a,uint32(l0)+4)
h=Fn15578(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+160)=h
if h==0{goto d
}
x= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
j=x-i
*_i32(a,uint32(b)+172)=j
e= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(e)+188)
*_i32(a,uint32(b)+184)=k
y= *_i32(a,uint32(e)+128)
z= *_i32(a,uint32(e)+132)
l=y
n=i
o=j
p=k
q=z
e: *_i32(a,uint32(c))=l3
d=0
A=Fn15158(m,q,d,l,d,p,13,l1,2,d,l3,n,d,o,l2,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if 0<=A{goto b
}
d:Fn16138(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=c+16
return
c:t= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
g=0
l=g
n=f
o=t-f
p=0
q=g
goto e
a:return
}
func Fn16329(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
switch l1-6{case 0:goto b
default:b=0
case 47:goto c
case 57:goto d
case 66:goto e
case 69:goto f
case 70:goto g
case 71:goto h
case 73:goto i
}
j:return b
a:b=1
goto j
i: *_i32(a,uint32(l0)+600)=l2
goto a
h: *_i32(a,uint32(l0)+528)=l2
f= *_i32(a,uint32(l0)+576)
*_i32(a,uint32(l0)+576)=f|32
goto a
f: *_i32(a,uint32(l0)+520)=l2
e= *_i32(a,uint32(l0)+576)
*_i32(a,uint32(l0)+576)=e|32
goto a
g: *_i32(a,uint32(l0)+524)=l2
d= *_i32(a,uint32(l0)+576)
*_i32(a,uint32(l0)+576)=d|32
goto a
e: *_i32(a,uint32(l0)+364)=l2
goto a
d: *_i32(a,uint32(l0)+372)=l2
goto a
c: *_i32(a,uint32(l0)+336)=l2
goto a
b:c= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(c)+8)=l2
goto a
}
func Fn16379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,c,s,k,t,u,d,v,w,b,x,y,z,A int32
var l,B,C,D,E,h,n,e,F,G,H,I,J,K,L,f int32
var N,i,O,P,j,Q,R,g,S,T,o,U int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
c=Fn19460(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{g=0
goto b
}
k=1
t=Fn19462(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{j=k
goto d
}
d=k
f:v=Fn19463(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{j=d
goto d
}
b=Fn19461(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto g
}
i=d
h:O=Fn19462(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{d=i
goto f
}
j=i
d:Fn17914(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn19464(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=j
i:U=m.G0
m.G0=U+32
return o
e:base.Wasm_trap_unreachable()
for{}
b:Fn19459(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn19464(m,c)
a=m.M
T=m.ExcPending
if T==0{o=0
goto i
}
a:return 0
g:y= *_i32(a,uint32(b))
switch y-1{case 0:goto j
default:f=d
case 4:goto k
}
c:Fn19459(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=f
goto h
k:D= *_i32(a,uint32(b))
if D==5{goto l
}
h=0
m:if h==0{g=b
goto b
}
n= *_i32(a,uint32(h)+40)
if n==0{g=b
goto b
}
e=Fn19983(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e==0{g=b
goto b
}
G=Fn19446(m,l0,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<=G{goto n
}
J=Fn19448(m,l0,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{f=d
goto c
}
Fn19982(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=b
goto b
j:if l2==0{f=d
goto c
}
z= *_i32(a,uint32(b))
if z==1{goto o
}
l=0
p:B=Fn16379(m,l0,l,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=B
goto c
o:A= *_i32(a,uint32(b)+4)
l=A
goto p
l:E= *_i32(a,uint32(b)+4)
h=E
goto m
n:Fn19982(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=d
goto c
}
func Fn16521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,p,j,q,r,s,t,u,v,w,x,c,k,b int32
var l,n,f,e,d,o int32
g= *_i32(a,uint32(l0)+12)
if g!=0{goto e
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto f
}
i=h+8
g:p= *_i32(a,uint32(i))
j= *_i32(a,uint32(p))
q=Fn37990(m,8927351,l1)
a=m.M
if q==0{c=24117552
goto a
}
r=Fn37990(m,9396827,l1)
a=m.M
if r==0{c=24117560
goto a
}
s=Fn37990(m,9413518,l1)
a=m.M
if s==0{c=24117568
goto a
}
t=Fn37990(m,9425258,l1)
a=m.M
if t==0{c=24117576
goto a
}
u=Fn37990(m,9412260,l1)
a=m.M
if u==0{c=24117584
goto a
}
v=Fn37990(m,9402257,l1)
a=m.M
if v==0{c=24117592
goto a
}
w=Fn37990(m,9413517,l1)
a=m.M
if w==0{c=24117600
goto a
}
x=Fn37990(m,9412259,l1)
a=m.M
if x!=0{goto h
}
c=24117608
a:k=0
b= *_i32(a,uint32(c)+4)
if k<=b{goto i
}
o=k
j:return o
e:i=g+4
goto g
f:return 0
h:return 0
i:l=0
if b==l{goto k
}
n=b-769
if uint32(b-65277)<3{goto d
}
if uint32(n)<4{goto d
}
if b!=256{d=l
goto b
}
d:f=1
if j!=131071{goto l
}
if uint32(b-65277)<3{e=b
goto c
}
if b!=256{d=f
goto b
}
e=b
c: *_i32(a,uint32(l2))=e
d=1
b:o=d
goto j
k:e=0
goto c
l:if j!=65536{d=f
goto b
}
if uint32(n)<4{e=b
goto c
}
d=f
goto b
}
func Fn16556(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+800)
c=1
*_i32(a,uint32(l0)+800)=b-c
if c<b{goto b
}
Fn18789(m,2,l0,l0+728)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18832(m,l0+72,512)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18832(m,l0+588,32)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+672)
Fn20024(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+668)
Fn18570(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+676)
Fn19522(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+736)
Fn18829(m,n,9122809,916)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+740)
Fn18829(m,p,9122809,917)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+656)
Fn18829(m,r,9122809,919)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+660)
Fn18829(m,t,9122809,920)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+772)
Fn18829(m,v,9122809,923)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+760)
Fn18829(m,x,9122809,925)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+776)
Fn18829(m,z,9122809,926)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18831(m,l0,808,9122809,928)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:return
a:return
}
func Fn16629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,n,b,o,p,e,q,r,s,f,t,g,h,i,j,u int32
var k,v,l,c int32
d=0
n=m.G0
b=n-144
m.G0=b
*_i32(a,uint32(b)+12)=d
if l0!=0{goto c
}
d:o=Fn17613(m,l2,58,1,10659,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{c=d
goto b
}
e= *_i32(a,uint32(b)+12)
if e==0{goto e
}
if l1==0{goto f
}
f=Fn18720(m,e,2,9134275,4035)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f==0{c=d
goto b
}
g=1
h=e<<(uint(g)%32)
if h!=0{goto g
}
h:if l3!=0{goto i
}
i=36
j:j=l1+i
u= *_i32(a,uint32(j))
if l3!=0{goto k
}
k=4044
l:Fn18829(m,u,9134275,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l3!=0{goto m
}
l=40
n: *_i32(a,uint32(l1+l))=e
*_i32(a,uint32(j))=f
c=g
b:m.G0=b+144
return c
c: *_i32(a,uint32(b)+140)=l0
goto d
a:return 0
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134275,4021,8458784)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))=l2
Fn17930(m,20,524550,9566661,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=d
goto b
f:c=1
goto b
g:base.MemoryCopy(m,f,b+16,h)
goto h
i:i=44
goto j
k:k=4040
goto l
m:l=48
goto n
}
func Fn16666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,k,d,l,n,o,p,q,e,r,s,t,u,f,v int32
var w,x,g,y,z,b,h,i int32
if l2==0{goto e
}
*_i32(a,uint32(l0)+52)=1
switch l2+3{case 0:goto f
case 1:goto g
default:b=l2
}
b:h= -3
if b&h!=h{goto h
}
i=0
i:return i
e:if l1!=0{goto j
}
c=3
k: *_i32(a,uint32(l0)+52)=c
return-1
j:c=2
goto k
c:b= -2
goto b
g:s= *_i32(a,uint32(l0)+2728)
t= *_i32(a,uint32(l0)+2720)
u= *_i32(a,uint32(t)+40)
f=m.T0[u].(func(*base.Module,int32)int32)(m,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f!= -1{goto l
}
Fn16898(m,l0,-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
f:if l1!=0{goto m
}
n=int32(*_u8(a,uint32(l0)+2008))
if n&128!=0{goto n
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,l3,l4,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn16899(m,l0,50,294,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b= -3
goto b
m:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,l3,l4,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
l=m.ExcPending
if l==0{goto c
}
a:return 0
n:if l0==0{goto d
}
o= *_i32(a,uint32(l0))
if o!=0{goto d
}
*_i32(a,uint32(l0)+72)=2
d: *_i32(a,uint32(l0)+304)=0
b= -3
goto b
l:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,l3,l4,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn16899(m,l0,f,313,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
h:i=b|b>>31
goto i
}
func Fn16722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,s,t,u,b,v,w,x,y,z,A,B,C,D,E,F int32
var G,H,j,c,k,I,J,d,K,L,N,e,l,n,o,f int32
var O,P,Q,R,g,p,q,r,h int32
i=0
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
b=u-16
m.G0=b
if l1==0{goto b
}
v= *_i32(a,uint32(l0)+2584)
if v!=0{goto b
}
w=Fn18855(m,l2,l1,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
h:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9125522,1604,8496881)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=i
c:m.G0=b+16
return h
f:base.Wasm_trap_unreachable()
for{}
b:G=Fn18856(m,l2,80-l1,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto i
}
j:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9125522,1621,8496881)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
N=m.ExcPending
if N==0{h=i
goto c
}
a:return 0
g:y= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(l0)+2684)
A= *_i32(a,uint32(z)+8)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l3,y,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto b
}
goto h
k:e=0
l= *_i32(a,uint32(l2)+4)
if l==e{goto l
}
f=l
m:O=int32(*_u8(a,uint32(l2)+24))
if O&1!=0{goto n
}
R= *_i32(a,uint32(l2)+8)
g=f+R
d:p=g
o:q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l3)+8)=q
r=p-q
*_i32(a,uint32(l3)+24)=r
*_i32(a,uint32(l3)+20)=r
h=1
goto c
i:j=b+12
c=0
if j==c{d=c
goto e
}
k= *_i32(a,uint32(l2)+20)
if k==0{d=c
goto e
}
I= *_i32(a,uint32(l2)+12)
J= *_i32(a,uint32(k)+12)
*_i32(a,uint32(j))=I-J
d=1
e:if d!=0{goto k
}
goto j
l:n= *_i32(a,uint32(l2))
if n==0{g=e
goto d
}
o= *_i32(a,uint32(n)+4)
if o==0{g=e
goto d
}
f=o
goto m
n:P= *_i32(a,uint32(l2)+16)
Q= *_i32(a,uint32(l2)+8)
p=f+P-Q
goto o
}
func Fn16834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,n,c,d,e,o,p,q,f,r,g,s,t int32
var h,u,v,w,x,y,i,z int32
j= *_i32(a,uint32(l1)+8)
if j!=1{goto b
}
c= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l1)+8)=0
e=1
*_i32(a,uint32(l1))=c+e
o=int32(*_u8(a,uint32(l0)+2281))
if o!=e{goto c
}
g= *_i32(a,uint32(l0)+uint32(_consts[132]))
if g==0{goto d
}
v= *_i32(a,uint32(l0)+uint32(_consts[133]))
w=Fn37982(m,g,d,v)
a=m.M
if w==0{goto e
}
*_u8(a,uint32(l0)+2280)=uint8(d)
return 1
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9121362,2480,8915667)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn16899(m,l0,50,110,b,b)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121362,2489,8915667)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,2494,8915667)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn16899(m,l0,50,110,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121362,2499,8915667)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn16899(m,l0,50,384,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
}
func Fn16836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,n,c,d,e,o,p,q,f,r,g,s,t int32
var h,u,v,w,x,y,i,z int32
j= *_i32(a,uint32(l1)+8)
if j!=1{goto b
}
c= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l1)+8)=0
e=1
*_i32(a,uint32(l1))=c+e
o=int32(*_u8(a,uint32(l0)+2283))
if o!=e{goto c
}
g= *_i32(a,uint32(l0)+uint32(_consts[134]))
if g==0{goto d
}
v= *_i32(a,uint32(l0)+uint32(_consts[135]))
w=Fn37982(m,g,d,v)
a=m.M
if w==0{goto e
}
*_u8(a,uint32(l0)+2282)=uint8(d)
return 1
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9121362,2535,8915803)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn16899(m,l0,50,110,b,b)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121362,2544,8915803)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,2549,8915803)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn16899(m,l0,50,110,h,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121362,2554,8915803)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn16899(m,l0,50,384,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
}
func Fn16851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,h,e,l,n,c,o,i,p,q,f,r,s,t,j int32
var u,v,w,x,g,y,d int32
k=m.G0
b=k-16
m.G0=b
h= *_i32(a,uint32(l1)+8)
if uint32(h)<2{goto c
}
e= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(e)))
n=int32(*_u8(a,uint32(e)+1))
c=l<<8|n
if h-2!=c{goto c
}
o= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=0
i=e+2
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(l1))=i+c
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=o
if c!=0{goto e
}
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123752,292,8470439)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=f
b:m.G0=b+16
return d
e:s= *_i32(a,uint32(l0)+60)
if s!=0{goto f
}
d:j=1
u=Fn16628(m,l0,b+4,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{d=j
goto b
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,303,8470439)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn16899(m,l0,50,110,g,g)
a=m.M
y=m.ExcPending
if y==0{d=g
goto b
}
a:return 0
f:t= *_i32(a,uint32(l0)+952)
if t!=0{d=1
goto b
}
goto d
goto d
}
func Fn17002(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,aB,b,aC,aD,aE,e,L,i,j,aF,N,aG,k,f,O int32
var P,Q,l,R,S,n,o,T,U,p,q,V,r,s,W,t int32
var u,X,Y,Z,aa,ab,ac,ad,ae,aH,v,af,ag,w,ah,x int32
var y,ai,z,A,aj,B,C,ak,al,g,aI,D,aJ,aK,E,am int32
var an,aL,aM,ao,aN,aO,aP,F,aQ,ap,G,c,aq,ar,as,aR int32
var at,H,d,I,au,av,aS,aT,aw,ax,ay,az,aA,h,J int32
if l1!=0{goto g
}
K=Fn17054(m,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if K!=0{b=K
goto c
}
E=0
am=488
an=524554
h:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9121468,am,8847586)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ao=0
Fn17930(m,13,an,ao,ao)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l1!=E{goto i
}
j:J=0
d:return J
k:aP= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(b)+8)
if aP==0{goto l
}
ap=0
G=Fn17304(m,l0)
a=m.M
c=base.I32_div_s(G+7,int32(8))
aq= *_i32(a,uint32(l0)+8)
if aq==ap{goto m
}
if uint32(G+14)<15{goto n
}
ar=1
as=0
aR= *_i32(a,uint32(l0)+4)
at=2
H=as-aR<<(uint(at)%32)
d=as
I=c
au=ap
o:av=31
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS+d&-4))
aw=255
ax=H>>(uint(av)%32)&int32(uint32(aT)>>(uint(d<<3)%32))&aw
ay=ax+au
*_u8(a,uint32(I+(F-ar)))=uint8(ay)
az=1
aA=I-az
if aA!=0{H=H+az
d=int32(uint32(d+(ar-aq<<(uint(at)%32)))>>(uint(av)%32))+d
I=aA
au=base.B2i32(uint32(ay&aw)<uint32(ax))
goto o
}
p:h=c
b: *_i32(a,uint32(b))=h
J=b
goto d
c:aC= *_i32(a,uint32(l0)+12)
if base.B2i32(aC!=0)==0{goto e
}
aD= *_i32(a,uint32(l0)+4)
if aD==0{goto e
}
aE= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aE|258
e:e=0
L=1
i= *_i32(a,uint32(l0)+4)
j=i-L
aF=int32(*_u8(a,uint32(l0)+16))
if aF&4!=0{goto q
}
if i==0{goto r
}
aH= *_i32(a,uint32(l0))
v= *_i32(a,uint32(aH+j<<2))
af=0
ag=16
w=int32(uint32(v)>>(uint(ag)%32))
if w!=0{goto s
}
ah=af
t:if w!=0{goto u
}
x=v
v:y=int32(uint32(x)>>8)
if y!=0{goto w
}
ai=0
x:if y!=0{goto y
}
z=x
z:A=int32(uint32(z)>>4)
if A!=0{goto A
}
aj=0
B:if A!=0{goto C
}
B=z
D:C=int32(uint32(B)>>2)
if C!=0{goto E
}
ak=0
F:if C!=0{goto G
}
al=B
H:g=j<<5|base.B2i32(v!=af)|ah|ai|aj|ak+base.B2i32(1<uint32(al))
f:aI=base.I32_div_s(g+7,int32(8))
if uint32(g+14)<15{goto I
}
D=aI
J:aJ=Fn17049(m,b,e,D)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto k
}
E=b
am=501
an=524301
goto h
g: *_i32(a,uint32(l1)+4)=2
b=l1
goto c
a:return 0
q:N= *_i32(a,uint32(l0)+8)
if 0<N{goto K
}
ad=e
L:if i!=0{goto M
}
ae=0
N:g=ae
goto f
K:aG= *_i32(a,uint32(l0))
k=aG
f=j
O=e
P=N
Q=e
O:if f!=0{goto P
}
l= -1
Q:R=0
S=16
n= *_i32(a,uint32(k))
o=int32(uint32(n)>>(uint(S)%32))
if o!=0{goto R
}
T=R
S:U=0
if o!=0{goto T
}
p=n
U:q=int32(uint32(p)>>8)
if q!=0{goto V
}
V=U
W:if q!=0{goto X
}
r=p
Y:s=int32(uint32(r)>>4)
if s!=0{goto Z
}
W=0
aa:if s!=0{goto ab
}
t=r
ac:u=int32(uint32(t)>>2)
if u!=0{goto ad
}
X=0
ae:if u!=0{goto af
}
Y=t
ag:if f!=0{goto ah
}
Z=T|base.B2i32(n!=U)|V|W|X+base.B2i32(1<uint32(Y))
ai:aa=(l^-1)&32+O+Z
ab=1
ac=P-ab
if ac!=0{k=k+4
f=f-ab
O=aa
P=ac
Q=l
goto O
}
ad=aa
goto L
P:l=Q
goto Q
R:T=S
goto S
T:p=o
goto U
V:V=8
goto W
X:r=q
goto Y
Z:W=4
goto aa
ab:t=s
goto ac
ad:X=2
goto ae
af:Y=u
goto ag
ah:Z=R
goto ai
M:ae=ad
goto N
r:g=0
goto f
s:ah=ag
goto t
u:x=w
goto v
w:ai=8
goto x
y:z=y
goto z
A:aj=4
goto B
C:B=A
goto D
E:ak=2
goto F
G:al=C
goto H
I:D=L
goto J
i:Fn17052(m,E)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto j
l:aQ=0
*_u8(a,uint32(F))=uint8(aQ)
*_i32(a,uint32(b))=D
J=b
goto d
m:if uint32(G+14)<15{goto aj
}
if c==0{goto p
}
base.MemoryFill(m,F,int32(0),c)
h=c
goto b
aj:h=0
goto b
n:h=0
goto b
}
func Fn17581(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var az,H,I,aA,J,s,K,aB,aC,L,N,O,aD,P,aE,aF int32
var e,d,j,k,t,aG,u,aH,Q,R,aI,S,l,v,aJ,w int32
var aK,T,U,aL,V,b,c,aM,aN,n,W,X,Y,o,x,y int32
var aO,Z,aP,p,aa,f,ab,aQ,ac,ad,g,ae,af,z,A,B int32
var aR,C,aS,ag,h,ah,aT,ai,aj,q,ak,al,am,r,D,E int32
var aU,F,aV,an,aW,aX,ao,ap,aY,aq,G,ar,aZ,a0,as,at int32
var au,a1,av,a2,a3,i,aw,a4,a5,a6,ax,ay int32
_,_,_,_,_,_,_=aB,aE,aP,aS,aV,aZ,a2
az=Fn37997(m,l0)
a=m.M
if l0!=0{goto o
}
H=0
p:if H==0{goto q
}
*(*int32)(unsafe.Add(a,_consts[45]))=0
I= *_i32(a,uint32(l1))
if I!=0{goto r
}
J=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(l1))=J
if J==0{goto s
}
s=Fn37776(m,l0)
a=m.M
K= *_i32(a,uint32(l1))
*_i32(a,uint32(K))=s
if s!=0{N=s
goto e
}
aB=28254668
aC= *(*int32)(unsafe.Add(a,_consts[45]))
Fn38023(m,K)
a=m.M
*(*int32)(unsafe.Add(a,_consts[45]))=aC
L=0
*_i32(a,uint32(l1))=L
e=L
a:if e==0{goto f
}
d=e
t:j=Fn37997(m,d)
a=m.M
if 6<=uint32(j){goto u
}
if j!=5{goto g
}
v:l=j+d-4
v=8865310
w:aJ=int32(*_i8(a,uint32(l)))
w=Fn18778(m,aJ)
a=m.M
aK=int32(*_i8(a,uint32(v)))
T=Fn18778(m,aK)
a=m.M
if w!=T{V=T
goto x
}
U=1
aL=int32(*_u8(a,uint32(l)))
if aL!=0{l=l+U
v=v+U
goto w
}
V=w
x:if w-V!=0{goto g
}
y:b=j+(az+2)
c=Fn18827(m,b,9130627,851)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
if c==0{goto f
}
aN=int32(*_u8(a,uint32(c)))
if aN==0{goto z
}
A:ag=0
if b==ag{goto B
}
h=ag
C:ah=c+h
aT=int32(*_u8(a,uint32(ah)))
if aT==0{goto D
}
ai=h+1
if b!=ai{h=ai
goto C
}
F=d
h:aV=Fn37997(m,F)
a=m.M
an=Fn17250(m,c,8685424)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
Fn18829(m,c,9130627,873)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
if an!=0{ay=an
goto E
}
g:if l0!=0{goto F
}
ao=0
G:if ao==0{goto H
}
*(*int32)(unsafe.Add(a,_consts[45]))=0
ap= *_i32(a,uint32(l1))
if ap!=0{goto I
}
aq=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(l1))=aq
if aq==0{goto J
}
G=Fn37776(m,l0)
a=m.M
ar= *_i32(a,uint32(l1))
*_i32(a,uint32(ar))=G
if G!=0{at=G
goto i
}
aZ=28254668
a0= *(*int32)(unsafe.Add(a,_consts[45]))
Fn38023(m,ar)
a=m.M
*(*int32)(unsafe.Add(a,_consts[45]))=a0
as=0
*_i32(a,uint32(l1))=as
i=as
b:if i!=0{d=i
goto t
}
f:if l1==0{goto j
}
aw= *_i32(a,uint32(l1))
if aw==0{goto j
}
a4= *_i32(a,uint32(aw))
a5=Fn37725(m,a4)
a=m.M
a6= *_i32(a,uint32(l1))
Fn38023(m,a6)
a=m.M
switch a5+1{case 0:goto d
case 1:goto d
default:}
j: *(*int32)(unsafe.Add(a,_consts[45]))=28
d:ax=0
*_i32(a,uint32(l1))=ax
ay=ax
E:return ay
o:H=l1
goto p
q: *(*int32)(unsafe.Add(a,_consts[45]))=28
e=0
goto a
e:O=Fn37726(m,N)
a=m.M
if O==0{goto K
}
aD= *_i32(a,uint32(l1))
P=4
aE=Fn18844(m,aD+P,O+9,4097)
a=m.M
aF= *_i32(a,uint32(l1))
e=aF+P
goto a
r:aA= *_i32(a,uint32(I))
N=aA
goto e
s: *(*int32)(unsafe.Add(a,_consts[45]))=48
e=0
goto a
K:e=0
goto a
u:k=j+d-5
t=8865220
L:aG=int32(*_i8(a,uint32(k)))
u=Fn18778(m,aG)
a=m.M
aH=int32(*_i8(a,uint32(t)))
Q=Fn18778(m,aH)
a=m.M
if u!=Q{S=Q
goto M
}
R=1
aI=int32(*_u8(a,uint32(k)))
if aI!=0{k=k+R
t=t+R
goto L
}
S=u
M:if u-S!=0{goto v
}
goto y
c:return 0
z:if 2<=uint32(b){goto N
}
if b==0{Z=l0
goto O
}
x=c
y=l0
k:aO=0
*_u8(a,uint32(x))=uint8(aO)
Z=y
O:aP=Fn37997(m,Z)
a=m.M
p=9440401
aa=0
if b==aa{goto P
}
f=aa
Q:ab=c+f
aQ=int32(*_u8(a,uint32(ab)))
if aQ==0{goto R
}
ac=f+1
if b!=ac{f=ac
goto Q
}
C=p
l:aS=Fn37997(m,C)
a=m.M
goto A
N:n=0
S:W=c+n
X=l0+n
Y=int32(*_u8(a,uint32(X)))
if Y==0{goto T
}
*_u8(a,uint32(W))=uint8(Y)
o=n+1
if b-1!=o{n=o
goto S
}
x=c+o
y=l0+o
goto k
T:x=W
y=X
goto k
P:C=p
goto l
R:if f==b-1{goto U
}
ad=c+f
g=0
V:ae=g+ad
af=int32(*_u8(a,uint32(g)+uint32(_consts[136])))
if af==0{goto W
}
*_u8(a,uint32(ae))=uint8(af)
z=g+1
if f^-1+b!=z{g=z
goto V
}
A=g+9440402
B=z+ad
m:aR=0
*_u8(a,uint32(B))=uint8(aR)
C=A
goto l
U:A=p
B=ab
goto m
W:A=p+g
B=ae
goto m
B:F=d
goto h
D:if h==b-1{goto X
}
aj=c+h
q=0
Y:ak=q+aj
al=d+q
am=int32(*_u8(a,uint32(al)))
if am==0{goto Z
}
*_u8(a,uint32(ak))=uint8(am)
r=q+1
if h^-1+b!=r{q=r
goto Y
}
D=d+r
E=r+aj
n:aU=0
*_u8(a,uint32(E))=uint8(aU)
F=D
goto h
X:D=d
E=ah
goto n
Z:D=al
E=ak
goto n
F:ao=l1
goto G
H: *(*int32)(unsafe.Add(a,_consts[45]))=28
i=0
goto b
i:au=Fn37726(m,at)
a=m.M
if au==0{goto aa
}
a1= *_i32(a,uint32(l1))
av=4
a2=Fn18844(m,a1+av,au+9,4097)
a=m.M
a3= *_i32(a,uint32(l1))
i=a3+av
goto b
I:aY= *_i32(a,uint32(ap))
at=aY
goto i
J: *(*int32)(unsafe.Add(a,_consts[45]))=48
i=0
goto b
aa:i=0
goto b
goto d
}
func Fn17652(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,B,b,C,D,E,d,F,G,H,I,i,s,j,k int32
var J,K,l,n,L,e,t,u,N,O,o,v,p,P,w,x int32
var y,c,Q,f,q,R,z,r,A int32
_=B
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l2)+4)
B=base.B2i32(g<h)
if g<h{goto a
}
b=l1
b:C= *_i32(a,uint32(b)+4)
D=Fn17313(m,l0,C)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
if D==0{goto d
}
if g<h{goto e
}
d=l2
f:F= *_i32(a,uint32(d)+4)
if F<=0{goto g
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(d))
I= *_i32(a,uint32(b))
i=G
s=0
j=H
k=I
h:J= *_i32(a,uint32(j))
K= *_i32(a,uint32(k))
*_i32(a,uint32(i))=J^K
l=4
n=s+1
L= *_i32(a,uint32(d)+4)
if n<L{i=i+l
s=n
j=j+l
k=k+l
goto h
}
e=n
i:t= *_i32(a,uint32(b)+4)
if e<t{goto j
}
c=t
k: *_i32(a,uint32(l0)+4)=c
if 0<c{goto l
}
A=c
m:if A==0{goto n
}
o:return 1
a:b=l2
goto b
c:return 0
d:return 0
e:d=l1
goto f
g:e=0
goto i
j:u=e<<2
N= *_i32(a,uint32(b))
O= *_i32(a,uint32(l0))
o=u+N
v=e
p=O+u
p:P= *_i32(a,uint32(o))
*_i32(a,uint32(p))=P
w=4
x=v+1
y= *_i32(a,uint32(b)+4)
if x<y{o=o+w
v=x
p=p+w
goto p
}
c=y
goto k
l:Q= *_i32(a,uint32(l0))
f=c
q=Q+c<<2-4
q:R= *_i32(a,uint32(q))
if R!=0{r=f
goto r
}
z=1
if z<f{f=f-z
q=q-4
goto q
}
r=0
r: *_i32(a,uint32(l0)+4)=r
A=r
goto m
n: *_i32(a,uint32(l0)+12)=0
goto o
}
func Fn17978(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,n,o,f,p,q,g,c,d,r,h,s,t,u int32
var i,v,e int32
var j,w,x int64
k=m.G0
b=k-80
m.G0=b
*_i32(a,uint32(b)+76)=l1
if l0!=0{goto e
}
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9127447,37,8810271)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
Fn17930(m,6,147,f,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:e= -2
d:m.G0=b+80
return e
g:q= *_i32(a,uint32(l0)+16)
if q!=0{goto c
}
g= *_i32(a,uint32(l0)+60)
if g==920{goto c
}
if g==28{goto c
}
e= -1
goto d
e:l=int32(*_u8(a,uint32(l0)+1))
if l&8!=0{goto g
}
goto f
a:return 0
c:if l1<=0{goto b
}
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+76
*_i32(a,uint32(c)+4)=2
*_i32(a,uint32(c))=8762434
d=b+12
*_i32(a,uint32(d)+16)=0
j=0
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
r= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=r
w= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=w
x= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=x
h=Fn18632(m,l0,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!= -2{e=h
goto d
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127447,261,8762403)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,6,147,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn18008(m*base.Module,l0 int32)int32{e:=m.M
var c,a,d,b int32
c=0
if l0<=987{goto c
}
switch l0-1102{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
switch l0-988{case 0:goto h
case 1:goto i
default:}
switch l0-1193{case 0:goto j
case 1:goto k
default:b=c
}
b:return b
a:d= *(*int32)(unsafe.Add(e,uint32(a)))
b=d
goto b
k:a=24170192
goto a
j:a=24170184
goto a
g:a=24170176
goto a
f:a=24170168
goto a
e:a=24170160
goto a
d:a=24170152
goto a
i:a=24170144
goto a
h:a=24170136
goto a
l:a=24170128
goto a
m:a=24170120
goto a
n:a=24170112
goto a
o:a=24170104
goto a
p:a=24170096
goto a
q:a=24170088
goto a
c:switch l0-797{case 0:goto q
case 1:goto p
case 2:goto o
case 3:goto n
case 4:goto m
case 5,6,7,8,9,10,11,12:b=c
goto b
case 13:goto l
default:}
if l0==163{a=24170080
goto a
}
b=c
goto b
}
func Fn18070(m*base.Module,l0 int32)int32{a:=m.M
var f,n,b,e,g,h,o,p,q,i,r,s,j,t,u,v int32
var w,x,k,l,c int32
var d int64
f=0
n=m.G0
b=n-48
m.G0=b
e= *_i32(a,uint32(l0))
if e==f{c=f
goto a
}
g= *_i32(a,uint32(l0)+88)
if 0<=g{c=g
goto a
}
h= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+44)=h
*_i32(a,uint32(b)+40)=h
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
o= *_i32(a,uint32(e)+96)
if o!=0{goto d
}
v=int32(*_u8(a,uint32(e)+17))
if v&8==0{goto b
}
w=Fn18045(m,l0,37,0,b+44)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if 0<w{goto b
}
c= -1
a:m.G0=b+48
return c
b:l= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l0)+88)=l
c=l
goto a
e:k= -1
if i!=k{c=k
goto a
}
goto b
d: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8762364
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+144)
i=Fn18393(m,p,q,b)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if i<=0{goto e
}
if b==0{goto f
}
s= *_i32(a,uint32(b)+16)
j=base.B2i32(s!= -1)
g:if j==0{goto b
}
t=Fn18895(m,b,b+44)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if t!=0{goto b
}
c= -1
goto a
c:return 0
f:j=0
goto g
}
func Fn18217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,b,p,y,e,z,A,c,q,B,f,i,j,k int32
var r,s,t,l,u,n,C,D,E,F,g,d,h,G,H,I int32
var J,K,L,o int32
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
b=x-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=0
p=Fn18827(m,8,9125948,36)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+12)=p
e= -1
if p==0{o=e
goto c
}
z=Fn18215(m,b+12,b+8,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if z==0{goto f
}
q=Fn17707(m,c,b+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if l3!=q{goto g
}
i=0
if l3==i{n=i
goto d
}
j=l2
k=f
r=l3
h:s=int32(*_u8(a,uint32(j)))
t=int32(*_u8(a,uint32(k)))
if s==t{goto i
}
n=s-t
d:if n!=0{g=l3
d=e
h=f
goto b
}
C= *_i32(a,uint32(l4)+92)
D= *_i32(a,uint32(C)+12)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,c,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=l3
d=E
h=f
b:Fn18831(m,h,g,9125948,214)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{o=d
goto c
}
H= *_i32(a,uint32(c))
Fn17305(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(c)+4)
Fn17305(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,c,9125948,47)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=d
c:m.G0=b+16
return o
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:g= -1
d=e
h=0
goto b
g:g=q
d=e
h=f
goto b
i:l=1
u=r-l
if u!=0{j=j+l
k=k+l
r=u
goto h
}
n=i
goto d
}
func Fn18269(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,l,e,n,o,f,c,p,q,g,r,s,h,t,b int32
var u,i,v,w,x,y,j,z int32
if l2!=0{goto c
}
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9128758,35,8916592)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,16,124,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
e:o= *_i32(a,uint32(d)+20)
if o==0{goto b
}
f= *_i32(a,uint32(d)+16)
if f==0{goto b
}
c=Fn19055(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto f
}
g:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128758,45,8916592)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
Fn17930(m,16,167,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
c:d= *_i32(a,uint32(l2)+8)
if d!=0{goto e
}
goto d
a:return 0
b:b=Fn17051(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto h
}
i=Fn17701(m,l2,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=i
if i<=0{goto i
}
*_i32(a,uint32(l0))=16
*_i32(a,uint32(l1))=b
return 1
j: *_i32(a,uint32(l0))=6
*_i32(a,uint32(l1))=c
return 1
f:if c==0{goto k
}
q= *_i32(a,uint32(c)+12)
g=q
l:if g!=0{goto j
}
goto g
k:g=0
goto l
h:return 0
i:Fn17052(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9128758,59,8916592)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,16,524304,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
}
func Fn18316(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,aQ,d,h,aa,ab,ac,ad,ae,f,i,q,r,s,af int32
var ag,aR,aS,aT,aU,aV,aW,aX,aY,ah,c,ai,aj,b,ak,t int64
var al,g,am,e,an,ao,u,v,ap,aq,ar,w,x,as,at,au int64
var y,z,av,aw,aZ,ax,A,ay,B,az,aA,aB,C,D,aC,aD int64
var aE,E,F,aF,aG,G,H,I,j,J,aH,K,L,aI,N,O int64
var aJ,P,Q,aK,R,S,aL,T,U,aM,V,W,k,l,n,aN int64
var aO,X,Y,a0,a1,o,p,aP int64
Z=0
ag=0
aQ=m.G0
d=aQ-80
m.G0=d
aR= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(d)+72)=aR
aS= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(d)+64)=aS
aT= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(d)+56)=aT
aU= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(d)+48)=aU
aV= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(d)+40)=aV
aW= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(d)+32)=aW
aX= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+24)=aX
aY= *_i64(a,uint32(l1))
*_i64(a,uint32(d)+16)=aY
h=d+16
ah= *_i64(a,uint32(h)+56)
c=56
ai=int64(uint64(ah)>>(uint(c)%64))
aj= *_i64(a,uint32(h))
b=72057594037927935
ak=ai+aj&b
t=ak-b
al=t&b
g=1
am=base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(ak)))-g
e=8
an=am<<(uint(e)%64)|int64(uint64(t)>>(uint(c)%64))
aa=d+24
ao= *_i64(a,uint32(aa))
u=an+(ao&b+int64(uint64(aj)>>(uint(c)%64)))
v=u-b
ap=am+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(v)<uint64(u)))-g
aq=ap<<(uint(e)%64)|int64(uint64(v)>>(uint(c)%64))
ab=d+32
ar= *_i64(a,uint32(ab))
w=aq+(int64(uint64(ao)>>(uint(c)%64))+ar&b)
x=w-b
as=ap>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w)<uint64(aq)))+base.I64_extend_i32_u(base.B2i32(uint64(x)<uint64(w)))-g
at=as<<(uint(e)%64)|int64(uint64(x)>>(uint(c)%64))
ac=d+40
au= *_i64(a,uint32(ac))
y=at+(au&b+int64(uint64(ar)>>(uint(c)%64)))
z=y-b
av=as>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(y)<uint64(at)))+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(y)))-g
aw=av<<(uint(e)%64)|int64(uint64(z)>>(uint(c)%64))
aZ= *_i64(a,uint32(h)+32)
ax=aZ+ai
A=aw+(int64(uint64(au)>>(uint(c)%64))+ax&b)
ay=72057594037927934
B=A-ay
az=av>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(A)<uint64(aw)))+base.I64_extend_i32_u(base.B2i32(uint64(B)<uint64(A)))-g
aA=az<<(uint(e)%64)|int64(uint64(B)>>(uint(c)%64))
ad=d+56
aB= *_i64(a,uint32(ad))
C=aA+(int64(uint64(ax)>>(uint(c)%64))+aB&b)
D=C-b
aC=az>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(C)<uint64(aA)))+base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(C)))-g
aD=aC<<(uint(e)%64)|int64(uint64(D)>>(uint(c)%64))
ae=d+64
aE= *_i64(a,uint32(ae))
E=aD+(aE&b+int64(uint64(aB)>>(uint(c)%64)))
F=E-b
aF=aC>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(E)<uint64(aD)))+base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(E)))-g
aG=aF<<(uint(e)%64)|int64(uint64(F)>>(uint(c)%64))
G=aG+(ah&b+int64(uint64(aE)>>(uint(c)%64)))
H=G-b
I=(aF>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(aG)))+base.I64_extend_i32_u(base.B2i32(uint64(H)<uint64(G))))<<(uint(e)%64)|int64(uint64(H)>>(uint(c)%64))-256
j=I&b
J=al+j
*_i64(a,uint32(h))=J&b
aH=base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(al)))<<(uint(e)%64)|int64(uint64(J)>>(uint(c)%64))
K=aH+v&b
L=K+j
*_i64(a,uint32(aa))=L&b
aI=(base.I64_extend_i32_u(base.B2i32(uint64(K)<uint64(aH)))+base.I64_extend_i32_u(base.B2i32(uint64(L)<uint64(K))))<<(uint(e)%64)|int64(uint64(L)>>(uint(c)%64))
N=aI+x&b
O=N+j
*_i64(a,uint32(ab))=O&b
aJ=(base.I64_extend_i32_u(base.B2i32(uint64(N)<uint64(aI)))+base.I64_extend_i32_u(base.B2i32(uint64(O)<uint64(N))))<<(uint(e)%64)|int64(uint64(O)>>(uint(c)%64))
P=aJ+z&b
Q=P+j
*_i64(a,uint32(ac))=Q&b
aK=(base.I64_extend_i32_u(base.B2i32(uint64(P)<uint64(aJ)))+base.I64_extend_i32_u(base.B2i32(uint64(Q)<uint64(P))))<<(uint(e)%64)|int64(uint64(Q)>>(uint(c)%64))
R=aK+B&b
S=R+I&ay
*_i64(a,uint32(h)+32)=S&b
aL=(base.I64_extend_i32_u(base.B2i32(uint64(R)<uint64(aK)))+base.I64_extend_i32_u(base.B2i32(uint64(S)<uint64(R))))<<(uint(e)%64)|int64(uint64(S)>>(uint(c)%64))
T=aL+D&b
U=T+j
*_i64(a,uint32(ad))=U&b
aM=(base.I64_extend_i32_u(base.B2i32(uint64(T)<uint64(aL)))+base.I64_extend_i32_u(base.B2i32(uint64(U)<uint64(T))))<<(uint(e)%64)|int64(uint64(U)>>(uint(c)%64))
V=aM+F&b
W=V+j
*_i64(a,uint32(ae))=W&b
*_i64(a,uint32(h)+56)=((base.I64_extend_i32_u(base.B2i32(uint64(V)<uint64(aM)))+base.I64_extend_i32_u(base.B2i32(uint64(W)<uint64(V))))<<(uint(e)%64)|int64(uint64(W)>>(uint(c)%64))+H+I)&b
f=0
k=ag
l=ag
i=Z
q=Z
for{if 7<uint32(f){r=f
o=k
p=l
s=i
}else{if 7<uint32(i){r=f
o=k
p=l
s=i
}else{n= *_i64(a,uint32(d+16+i<<3))
aN=0
if f&64!=0{X=0
Y=n<<(uint(base.I64_extend_i32_u(f+-64))%64)
}else{if f==0{X=n
Y=aN
}else{aO=base.I64_extend_i32_u(f)
X=n<<(uint(aO)%64)
Y=aN<<(uint(aO)%64)|int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-f))%64))
}
}
*_i64(a,uint32(d))=X
*_i64(a,uint32(d)+8)=Y
a0= *_i64(a,uint32(d)+8)
a1= *_i64(a,uint32(d))
r=f|56
o=a0|k
p=a1|l
s=i+1
}
}
*_u8(a,uint32(l0+q))=uint8(p)
aP=8
af=q+1
if af!=56{f=r-8
k=int64(uint64(o)>>(uint(aP)%64))
l=o<<56|int64(uint64(p)>>(uint(aP)%64))
i=s
q=af
continue
}
break
break
}
m.G0=d+80
return
}
func Fn18578(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,g,l,n,h,o,p,d,q,i,r,s,e,t int32
var u,v,w,x,f,y,c int32
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
k= *_i32(a,uint32(l0)+48)
if k!=0{goto c
}
h= *_i32(a,uint32(l0)+8)
if h==0{goto d
}
i= *_i32(a,uint32(h)+140)
if i==0{goto e
}
u=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{c=1
goto b
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9133819,625,8413969)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=0
Fn17930(m,6,182,f,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=f
b:m.G0=b+16
return c
c: *_i32(a,uint32(b)+8)=2
*_i32(a,uint32(b)+4)=l2
if l1!=0{goto f
}
g=0
g: *_i32(a,uint32(b))=g
l=Fn18420(m,l0,2,11587,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=l
goto b
f:g=b+12
goto g
a:return 0
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133819,615,8413969)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,6,150,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=d
goto b
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133819,620,8413969)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,6,150,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=e
goto b
}
func Fn18741(m*base.Module,l0 int32)int32{a:=m.M
var d,e,s,t,u,v,w,x,f,y,g,c,h,i,z,j int32
var k,l,A,B,C,D,E,F,n,G,o,b,H,p,q,r int32
d=0
if l0==d{goto d
}
if l0==28160908{goto e
}
A=Fn19032(m,28161076,11602)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{b=d
goto b
}
C= *(*int32)(unsafe.Add(a,_consts[138]))
if C==0{b=d
goto b
}
D=Fn19032(m,28161084,11603)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{b=d
goto b
}
F= *(*int32)(unsafe.Add(a,_consts[139]))
if F==0{b=d
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[140]))
if uint32(n)<=255{goto f
}
o=0
g:b=o
b:H=int32(*(*uint8)(unsafe.Add(a,_consts[137])))
if H&1!=0{goto h
}
p=b
i:if b!=0{goto j
}
q=p
k:if l0==q{goto l
}
r=8448310
m:return r
d:e=0
s=Fn19032(m,28161076,11602)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{c=e
goto c
}
u= *(*int32)(unsafe.Add(a,_consts[138]))
if u==0{c=e
goto c
}
v=Fn19032(m,28161084,11603)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{c=e
goto c
}
x= *(*int32)(unsafe.Add(a,_consts[139]))
if x==0{c=e
goto c
}
f= *(*int32)(unsafe.Add(a,_consts[140]))
if uint32(f)<=255{goto n
}
g=0
o:c=g
c:h=8448375
i=8448338
z=int32(*(*uint8)(unsafe.Add(a,_consts[137])))
if z&1!=0{goto p
}
j=i
q:if c!=0{goto r
}
k=j
s:if c==28160908{goto t
}
l=k
u:return l
a:return 0
n:y= *_i32(a,uint32(f<<3)+uint32(_consts[141]))
g=y
goto o
p:j=h
goto q
r:k=i
goto s
t:l=h
goto u
e:return 8448375
f:G= *_i32(a,uint32(n<<3)+uint32(_consts[141]))
o=G
goto g
h:p=28160908
goto i
j:q=b
goto k
l:r=8448338
goto m
}
func Fn18970(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,k,c,l,n,o,p,d,q,e,r,f,s,g,t,u int32
var v,w,h,x,i,y,z,j int32
b=Fn18827(m,116,9131519,453)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
j=0
d:return j
a:return 0
c: *_i32(a,uint32(b)+8)=1
c=Fn19029(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+12)=c
if c==0{goto e
}
e=Fn19029(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+96)=e
if e==0{goto b
}
f=Fn19029(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f==0{goto b
}
g=Fn19433(m,l2,11665,11658)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+36)=g
if g!=0{goto f
}
b:Fn18963(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131519,472,8436252)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,15,524303,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
e:Fn18963(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9131519,461,8436252)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
Fn17930(m,15,524303,d,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
f:i=Fn18840(m,l0,9131519,475)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+20)=i
if i!=0{*_i32(a,uint32(b)+32)=l1
j=b
goto d
}
Fn18963(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
}
func Fn18983(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,e,r,P,s,t,f,Q,R,u,g,v,S,w,x,h int32
var T,U,V,y,i,z,W,A,B,j,C,X,Y,D,Z,aa int32
var E,ab,ac,k,ad,F,b,l,d,ae,af,ag,c,G,H,n int32
var I,ah,J,K,o,ai,aj,ak,L,N,al,O,p int32
_,_,_=Q,U,ab
if l1==0{goto d
}
q= *_i32(a,uint32(l1))
if q==0{goto d
}
e=l1
r=q
h:P=Fn37990(m,8740838,r)
a=m.M
if P==0{goto i
}
s=e+20
t= *_i32(a,uint32(s))
if t!=0{e=s
r=t
goto h
}
d:f=0
j:if f!=0{goto k
}
l:if l1==0{goto e
}
u= *_i32(a,uint32(l1))
if u==0{goto e
}
g=l1
v=u
m:S=Fn37990(m,8936371,v)
a=m.M
if S==0{goto n
}
w=g+20
x= *_i32(a,uint32(w))
if x!=0{g=w
v=x
goto m
}
e:h=0
o:if h!=0{goto p
}
q:if l1==0{goto f
}
y= *_i32(a,uint32(l1))
if y==0{goto f
}
i=l1
z=y
r:W=Fn37990(m,8934745,z)
a=m.M
if W==0{goto s
}
A=i+20
B= *_i32(a,uint32(A))
if B!=0{i=A
z=B
goto r
}
f:j=0
t:if j!=0{goto u
}
v:k= *_i32(a,uint32(l0)+36)
if k==0{p=1
goto g
}
if k==0{goto w
}
ad= *_i32(a,uint32(k))
F=ad
x:if 0<F{goto y
}
z:p=1
g:return p
i:f=e
goto j
k:Q=Fn18923(m,f,9402502)
a=m.M
R=m.ExcPending
if R==0{goto l
}
a:return 0
n:h=g
goto o
p:T= *_i32(a,uint32(l0)+20)
U=Fn18923(m,h,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto q
s:j=i
goto t
u:C= *_i32(a,uint32(l0)+28)
if C==0{goto A
}
aa= *_i32(a,uint32(C)+32)
E=aa
B:ab=Fn18923(m,j,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto v
A:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133838,219,8934494)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
D=0
Fn17930(m,37,786690,D,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
E=0
goto B
w:F= -1
goto x
y:b=0
C:l= *_i32(a,uint32(l0)+36)
d=0
if l==d{c=d
goto b
}
if b<0{c=d
goto b
}
ae= *_i32(a,uint32(l))
if ae<=b{c=d
goto b
}
af= *_i32(a,uint32(l)+4)
ag= *_i32(a,uint32(af+b<<2))
c=ag
b:G= *_i32(a,uint32(c))
if l1==0{goto c
}
if G==0{goto c
}
H= *_i32(a,uint32(l1))
if H==0{goto c
}
n=l1
I=H
D:ah=Fn37990(m,G,I)
a=m.M
if ah==0{goto E
}
J=n+20
K= *_i32(a,uint32(J))
if K!=0{n=J
I=K
goto D
}
c:o=0
F:if o==0{goto G
}
ai= *_i32(a,uint32(c)+4)
aj=Fn18923(m,o,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{p=0
goto g
}
G:L=b+1
N= *_i32(a,uint32(l0)+36)
if N==0{goto H
}
al= *_i32(a,uint32(N))
O=al
I:if L<O{b=L
goto C
}
goto z
E:o=n
goto F
H:O= -1
goto I
}
func Fn19349(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,r,s,l,t,e,u,f,v,g,w,n,b,x,o,h int32
var c,y,p,i,d,z,q,j,A,B,C,D,E,F,G,H int32
var I,J,K,L int64
k=0
if l0==k{goto h
}
r= *_i32(a,uint32(l0+16))
s= *(*int32)(unsafe.Add(a,_consts[142]))
I= *_i64(a,uint32(l0))
J= *(*int64)(unsafe.Add(a,_consts[143]))
K= *_i64(a,uint32(l0+8))
L= *(*int64)(unsafe.Add(a,_consts[144]))
l=base.B2i32(base.I64_extend_i32_u(r^s)|(I^J|(K^L))==0)
i:if l!=0{goto e
}
if l0==0{goto j
}
t= *_i32(a,uint32(l0))
e=t
k:if l0==0{goto l
}
u= *_i32(a,uint32(l0)+4)
f=u
m:if l0==0{goto n
}
v= *_i32(a,uint32(l0)+8)
g=v
o:if l0==0{goto p
}
w= *_i32(a,uint32(l0)+12)
n=w
q:if e!=64{goto r
}
h=0
s:if f!=911{goto t
}
i=k
u:if g!=64{goto v
}
j=0
w:if h==0{goto f
}
A=Fn18889(m,l1,l2,8464842,h)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
if A!=0{goto f
}
return 0
e:return 1
h:l=1
goto i
j:e=64
goto k
l:f=911
goto m
n:g=64
goto o
p:n=20
goto q
r:switch e-672{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
default:}
switch e-1094{case 0:goto B
case 1:goto C
default:}
if e==64{b=24343680
goto a
}
o=0
D:h=o
goto s
a:x= *_i32(a,uint32(b)+4)
o=x
goto D
C:b=24343728
goto a
B:b=24343720
goto a
z:b=24343712
goto a
y:b=24343704
goto a
x:b=24343696
goto a
A:b=24343688
goto a
t:switch f-672{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
default:}
switch f-1094{case 0:goto I
case 1:goto J
default:}
if f==64{c=24343680
goto b
}
p=0
K:i=p
goto u
b:y= *_i32(a,uint32(c)+4)
p=y
goto K
J:c=24343728
goto b
I:c=24343720
goto b
G:c=24343712
goto b
F:c=24343704
goto b
E:c=24343696
goto b
H:c=24343688
goto b
v:switch g-672{case 0:goto L
case 1:goto M
case 2:goto N
case 3:goto O
default:}
switch g-1094{case 0:goto P
case 1:goto Q
default:}
if g==64{d=24343680
goto c
}
q=0
R:j=q
goto w
c:z= *_i32(a,uint32(d)+4)
q=z
goto R
Q:d=24343728
goto c
P:d=24343720
goto c
N:d=24343712
goto c
M:d=24343704
goto c
L:d=24343696
goto c
O:d=24343688
goto c
f:if i==0{goto g
}
C=Fn18889(m,l1,l2,8866704,i)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
if C!=0{goto g
}
return 0
d:return 0
g:if j==0{goto S
}
E=Fn18889(m,l1,l2,8464513,j)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E==0{return 0
}
S:G=Fn18888(m,l1,l2,8762679,n)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if G!=0{goto e
}
return 0
}
func Fn19397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,n,c,d,e,o,j,p,f,g,k,q,r,s,t,u int32
var v,h,w,x,y,z,l,b,A,B int32
i=0
n=m.G0
c=n-80
m.G0=c
d= -1
e=Fn17984(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{b=d
goto b
}
j=Fn18082(m,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if j<=0{b=d
goto b
}
if l1<=0{goto c
}
f=i
g=i
d:k=8
*_i32(a,uint32(c)+76)=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(f,k)
q=Fn17991(m,e,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{b=d
goto b
}
s=Fn17992(m,e,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{b=d
goto b
}
u=Fn17992(m,e,c+76,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=d
goto b
}
h=g+j
if h<=l1{goto e
}
y=Fn17994(m,e,c,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{b=d
goto b
}
l=l1-g
if l==0{goto c
}
base.MemoryCopy(m,l0+g,c,l)
c:b=0
b:Fn18832(m,c,64)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17985(m,e)
a=m.M
B=m.ExcPending
if B==0{m.G0=c+80
return b
}
a:return 0
e:w=Fn17994(m,e,l0+g,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{b=d
goto b
}
if h<l1{f=f+1
g=h
goto d
}
goto c
goto c
}
func Fn20088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var o,b,f,p,i,q,g,r,c,j,s,k,d,t,e,u int32
var h,v,w,x,y,l,z int32
var A,B,C,D,n,E,F int64
o=m.G0
b=o-112
m.G0=b
f=Fn18080(m,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
i=Fn18405(m,l7,9286588,l8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=Fn18401(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{goto b
}
l=0
c:Fn18407(m,i)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+112
return l
}
a:return 0
b:c=b+32
j=0
if f==j{k=j
goto d
}
s=Fn37997(m,f)
a=m.M
k=s
d: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
d=b+12
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l3
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8418371
t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=t
A= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=A
B= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=B
e=b+12
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l5
*_i32(a,uint32(e)+8)=l4
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8702808
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=u
C= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=C
D= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=D
h=b+12
*_i32(a,uint32(h)+16)=0
n=0
*_i64(a,uint32(h)+8)=n
*_i64(a,uint32(h))=n
v= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=v
E= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=E
F= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=F
w=Fn18403(m,g,l0,l1,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18402(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=base.B2i32(0<w)
goto c
}
func Fn20266(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var V,W,aE,X,Y,Z,aF,aG,aH,b,d,aa,ab,t,l,n int32
var e,o,u,v,w,x,y,z,A,ac,B,f,aI,k,C,aJ int32
var aK,ad,aL,aM,D,aN,ae,aO,af,ag,E,ah,ai,p,F,aj int32
var q,h,ak,al,am,an,G,g,aP,H,aQ,aR,aS,aT,I,J int32
var K,L,aU,ao,ap,N,aq,ar,r,O,as,s,i,at,au,av int32
var aw,P,c,aV,Q,aW,aX,aY,aZ,R,S,T,j,a0,a1,U int32
var a2,a3,a4,ax,a5,ay,a6,az,aA,a7,aB,a8,a9,ba,bb,aC int32
var bc,bd,aD,be int32
_=a7
V=0
*_i32(a,uint32(l0)+380)=V
W=int32(*_u8(a,uint32(l0)+80))
aE=W&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(aE)
if l6!=0{goto f
}
X=12543
g:if l6!=0{goto h
}
Y=12545
i:if W&1!=0{goto j
}
Z=Y
k: *_i32(a,uint32(l0)+376)=Z
if l3!=0{goto l
}
m:if l1!=0{goto n
}
o:ba=Fn20273(m,l0,l5)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aC=ba
p:return aC
f:X=12542
goto g
h:Y=12544
goto i
j:Z=X
goto k
q:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9124718,124,8499080)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
aD=0
Fn17930(m,57,105,aD,aD)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
return 0
l:aF=Fn20546(m,l0,l3,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{aC=V
goto p
}
goto m
a:return 0
n:aH= *_i32(a,uint32(l0)+60)
if l2!=aH{goto q
}
b=l0+128
d=l2<<3
aa=int32(*_u8(a,uint32(l0)+80))
ab=0
if base.B2i32(aa&64==ab)^int32(uint32(aa&2)>>1)==ab{goto r
}
a7=Fn20155(m,l1,d,b)
a=m.M
aB=12492
s: *_i32(a,uint32(l0)+48)=aB
a8=int32(*_u8(a,uint32(l0)+80))
a9=a8|8
*_u8(a,uint32(l0)+80)=uint8(a9)
goto o
r:if l1==0{goto b
}
if b==0{goto b
}
if d==128{goto c
}
if d==256{goto c
}
if d==192{goto c
}
t:aB=12432
goto s
b:goto t
c:if d==128{goto u
}
if d==192{goto v
}
*_i32(a,uint32(b)+240)=14
d:t= *_i32(a,uint32(l1))
l=16
n= -16711936
e=8
o=int32(uint32((t^base.I32_rotr(t,l))&n)>>(uint(e)%32))^base.I32_rotr(t,e)
*_i32(a,uint32(b))=o
u= *_i32(a,uint32(l1)+4)
v=int32(uint32((u^base.I32_rotr(u,l))&n)>>(uint(e)%32))^base.I32_rotr(u,e)
*_i32(a,uint32(b)+4)=v
w= *_i32(a,uint32(l1)+8)
x=int32(uint32((w^base.I32_rotr(w,l))&n)>>(uint(e)%32))^base.I32_rotr(w,e)
*_i32(a,uint32(b)+8)=x
y= *_i32(a,uint32(l1)+12)
z=int32(uint32((y^base.I32_rotr(y,l))&n)>>(uint(e)%32))^base.I32_rotr(y,e)
*_i32(a,uint32(b)+12)=z
if d==128{goto w
}
E= *_i32(a,uint32(l1)+16)
ah=16
ai= -16711936
p=8
*_i32(a,uint32(b)+16)=int32(uint32((E^base.I32_rotr(E,ah))&ai)>>(uint(p)%32))^base.I32_rotr(E,p)
F= *_i32(a,uint32(l1)+20)
aj=int32(uint32((F^base.I32_rotr(F,ah))&ai)>>(uint(p)%32))^base.I32_rotr(F,p)
*_i32(a,uint32(b)+20)=aj
if d==192{goto x
}
N= *_i32(a,uint32(l1)+24)
aq=16
ar= -16711936
r=8
*_i32(a,uint32(b)+24)=int32(uint32((N^base.I32_rotr(N,aq))&ar)>>(uint(r)%32))^base.I32_rotr(N,r)
O= *_i32(a,uint32(l1)+28)
as=int32(uint32((O^base.I32_rotr(O,aq))&ar)>>(uint(r)%32))^base.I32_rotr(O,r)
*_i32(a,uint32(b)+28)=as
if d!=256{goto b
}
s= -192
i=as
at=z
au=o
av=v
aw=x
P=24399120
y:c=s+b
aV= *_i32(a,uint32(P))
Q=1020
aW=int32(*_u8(a,uint32(int32(uint32(i)>>22)&Q)+uint32(_consts[145])))
aX=int32(*_u8(a,uint32(int32(uint32(i)>>14)&Q)+uint32(_consts[146])))
aY=int32(*_u8(a,uint32(int32(uint32(i)>>6)&Q)+uint32(_consts[147])))
aZ=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[148])))
R=aV^(aW^(aX<<24^au^aY<<16^aZ<<8))
*_i32(a,uint32(c+224))=R
S=R^av
*_i32(a,uint32(c+228))=S
T=S^aw
*_i32(a,uint32(c+232))=T
j=at^T
*_i32(a,uint32(c+236))=j
if s==0{goto b
}
a0=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[145])))
a1= *_i32(a,uint32(c+208))
U=1020
a2=int32(*_u8(a,uint32(int32(uint32(j)>>22)&U)+uint32(_consts[146])))
a3=int32(*_u8(a,uint32(int32(uint32(j)>>14)&U)+uint32(_consts[147])))
a4=int32(*_u8(a,uint32(int32(uint32(j)>>6)&U)+uint32(_consts[148])))
ax=a0^(a1^a2<<24^a3<<16^a4<<8)
*_i32(a,uint32(c+240))=ax
a5= *_i32(a,uint32(c+212))
ay=a5^ax
*_i32(a,uint32(c+244))=ay
a6= *_i32(a,uint32(c+216))
az=a6^ay
*_i32(a,uint32(c+248))=az
aA=i^az
*_i32(a,uint32(c+252))=aA
s=s+32
i=aA
at=j
au=R
av=S
aw=T
P=P+4
goto y
u: *_i32(a,uint32(b)+240)=10
goto d
v: *_i32(a,uint32(b)+240)=12
goto d
e:goto b
w:A= -160
ac=o
B=24399120
z:f=b+A
aI= *_i32(a,uint32(B))
k= *_i32(a,uint32(f+172))
C=1020
aJ=int32(*_u8(a,uint32(int32(uint32(k)>>14)&C)+uint32(_consts[146])))
aK=int32(*_u8(a,uint32(int32(uint32(k)>>6)&C)+uint32(_consts[147])))
ad=16
aL=int32(*_u8(a,uint32(k&255<<2)+uint32(_consts[148])))
aM=int32(*_u8(a,uint32(int32(uint32(k)>>22)&C)+uint32(_consts[145])))
D=aI^(aJ<<24^ac^aK<<(uint(ad)%32)^aL<<8^aM)
*_i32(a,uint32(f+176))=D
aN= *_i32(a,uint32(f+164))
ae=aN^D
*_i32(a,uint32(f+180))=ae
aO= *_i32(a,uint32(f+168))
af=aO^ae
*_i32(a,uint32(f+184))=af
*_i32(a,uint32(f+188))=k^af
ag=A+ad
if ag!=0{A=ag
ac=D
B=B+4
goto z
}
goto e
x:q= -168
h=aj
ak=z
al=o
am=v
an=x
G=24399120
A:g=q+b
aP= *_i32(a,uint32(G))
H=1020
aQ=int32(*_u8(a,uint32(int32(uint32(h)>>22)&H)+uint32(_consts[145])))
aR=int32(*_u8(a,uint32(int32(uint32(h)>>14)&H)+uint32(_consts[146])))
aS=int32(*_u8(a,uint32(int32(uint32(h)>>6)&H)+uint32(_consts[147])))
aT=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[148])))
I=aP^(aQ^(aR<<24^al^aS<<16^aT<<8))
*_i32(a,uint32(g+192))=I
J=I^am
*_i32(a,uint32(g+196))=J
K=J^an
*_i32(a,uint32(g+200))=K
L=ak^K
*_i32(a,uint32(g+204))=L
if q==0{goto e
}
aU= *_i32(a,uint32(g+184))
ao=aU^L
*_i32(a,uint32(g+208))=ao
ap=h^ao
*_i32(a,uint32(g+212))=ap
q=q+24
h=ap
ak=L
al=I
am=J
an=K
G=G+4
goto A
}
func Fn20562(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,h,i,j,c,k,l,d,n,o,p,q,r,e,s,t int32
var u,v,w,x,y,f,b,z int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j=int32(*_u8(a,uint32(l0)+52))
c=j&-2|l6
*_u8(a,uint32(l0)+52)=uint8(c)
if l3!=0{goto d
}
e:if l1!=0{goto f
}
g:x=Fn20563(m,l0,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=x
h:b=f
b:z=m.G0
m.G0=z+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:if uint32(l4-129)<=4294967167{goto i
}
*_i32(a,uint32(l0)+8)=l4
o=c&247
*_u8(a,uint32(l0)+52)=uint8(o)
if l4!=0{goto j
}
k: *_i32(a,uint32(l0)+48)=1
goto e
i:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9126649,73,8499236)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,109,d,d)
a=m.M
n=m.ExcPending
if n==0{b=0
goto b
}
a:return 0
j:base.MemoryCopy(m,l0+53,l3,l4)
goto k
f:p= *_i32(a,uint32(l0)+4)
if p!=l2{goto l
}
t= *_i32(a,uint32(l0)+204)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{f=0
goto h
}
*_i64(a,uint32(l0)+24)=0
goto g
l:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9126649,84,8499236)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,57,105,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
goto b
}
func Fn20601(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,b,e,k,l,f,n,g,h,o,i,p,j,q int32
if l2==0{goto d
}
c=l3<<3
if c==0{b=1
goto a
}
if uint32(c)<256{b=1
goto a
}
if uint32(c)<65536{b=2
goto a
}
if uint32(c)<16777216{goto e
}
d=4
f:b=d
a:e=b+l3+1
if 516<uint32(e){goto g
}
*_u8(a,uint32(l0))=uint8(b)
g=l0+b
*_u8(a,uint32(g))=uint8(c)
h=b-1
if h==0{goto b
}
o=int32(uint32(c)>>8)
*_u8(a,uint32(l0+h))=uint8(o)
i=b-2
if i==0{goto b
}
p=int32(uint32(c)>>16)
*_u8(a,uint32(l0+i))=uint8(p)
j=b-3
if j==0{goto b
}
q=int32(uint32(c)>>24)
*_u8(a,uint32(l0+j))=uint8(q)
b:if l3!=0{goto h
}
i: *_i32(a,uint32(l1))=e
return 1
d: *_i32(a,uint32(l1))=0
return 1
e:d=3
goto f
g:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
Fn17929(m,9132071,92,8847343)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
f=0
Fn17930(m,57,202,f,f)
a=m.M
n=m.ExcPending
if n==0{return 0
}
c:return 0
h:base.MemoryCopy(m,g+1,l2,l3)
goto i
}
func Fn20668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,i,j,k,l,f,n,d,o,g,e,p,q,h,r,s int32
var t,u,c int32
b=0
if l0==b{c=b
goto a
}
i= *_i32(a,uint32(l0)+144)
if i!=0{c=b
goto a
}
j= *_i32(a,uint32(l0)+148)
if j!=0{c=b
goto a
}
if l5!=0{goto e
}
f:if l4!=32{goto g
}
f=0
h:if f!=0{c=b
goto a
}
n= *_i32(a,uint32(l0)+152)
if n!=0{c=b
goto a
}
if l5==0{goto d
}
d=Fn18826(m,l6,9118877,52)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(l0)+148)=d
g=0
if d==g{h=g
goto i
}
if l6==0{goto d
}
base.MemoryCopy(m,d,l5,l6)
d:if l3==0{goto c
}
e=Fn18826(m,l4,9118877,59)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+152)=e
if e!=0{goto j
}
q= *_i32(a,uint32(l0)+148)
h=q
i:Fn18836(m,h,l6,9118877,69)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(l0)+152)
Fn18836(m,s,l4,9118877,70)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i64(a,uint32(l0)+148)=0
return 0
a:return c
e:k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+48)
if l6!=l{c=b
goto a
}
goto f
g:f=l3
goto h
c:u= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=(u|l1)&(l2^ -1)
c=1
goto a
j:if l4==0{goto c
}
base.MemoryCopy(m,e,l3,l4)
goto c
b:return 0
}
func Fn21119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,i,c,j,k,l,d,n,o,p,b,q,r,s,t,e int32
var u,v,w,x,y,z,f,A,B,C,g,D int32
_,_=r,w
if l3!=0{goto b
}
if l4&132!=0{goto c
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9118415,1524,8978324)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9118415,1524,8978324)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,57,524550,c,c)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:if l2==0{goto d
}
o= *_i32(a,uint32(l2)+76)
if o&4096!=0{goto e
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
e:p= *_i32(a,uint32(l0))
b=Fn20062(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto f
}
t= *_i32(a,uint32(l0)+12)
e=0
u=Fn19122(m,13355,l0,9209530,b,l2,t,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return base.B2i32(0<u)
f:r=Fn17198(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn21345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,i,c,j,k,l,d,n,o,p,b,q,r,s,t,e int32
var u,v,w,x,y,z,f,A,B,C,g,D int32
_,_=r,w
if l3!=0{goto b
}
if l4&132!=0{goto c
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9118415,1732,8982531)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9118415,1732,8982531)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,57,524550,c,c)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:if l2==0{goto d
}
o= *_i32(a,uint32(l2)+76)
if o&4096!=0{goto e
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
e:p= *_i32(a,uint32(l0))
b=Fn20062(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto f
}
t= *_i32(a,uint32(l0)+12)
e=0
u=Fn19122(m,13355,l0,9209530,b,l2,t,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return base.B2i32(0<u)
f:r=Fn17198(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn21357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,i,c,j,k,l,d,n,o,p,b,q,r,s,t,e int32
var u,v,w,x,y,z,f,A,B,C,g,D int32
_,_=r,w
if l3!=0{goto b
}
if l4&132!=0{goto c
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9118415,1756,8982683)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn17930(m,57,524550,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9118415,1756,8982683)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,57,524550,c,c)
a=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:if l2==0{goto d
}
o= *_i32(a,uint32(l2)+76)
if o&4096!=0{goto e
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
Fn17930(m,57,524550,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
e:p= *_i32(a,uint32(l0))
b=Fn20062(m,p,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto f
}
t= *_i32(a,uint32(l0)+12)
e=0
u=Fn19122(m,13355,l0,9209530,b,l2,t,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return base.B2i32(0<u)
f:r=Fn17198(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn21868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,d,k,e,f,l,g,u,h,n,o,p,i,q,r int32
var v,w,x,s,j,y,z,A,B,C,D,E,c int32
b=0
t=m.G0
d=t-16
m.G0=d
if l0==b{goto e
}
if l1==0{i=b
goto c
}
k= *_i32(a,uint32(l1))
if k==0{i=b
goto c
}
e=l1
f=k
l=b
g=b
f:u=Fn37990(m,8438167,f)
a=m.M
if u!=0{goto g
}
if g!=0{goto h
}
h=e
n=e
i:o=e+20
p= *_i32(a,uint32(o))
if p!=0{e=o
f=p
l=h
g=n
goto f
}
i=h
c:q= *_i32(a,uint32(l0)+8)
if q!=0{goto j
}
k:s= *_i32(a,uint32(l0)+16)
if s!=0{goto l
}
d:c=1
b:m.G0=d+16
return c
e:c=0
goto b
h:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9109628,181,8676251)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d))=f
Fn17930(m,57,252,9040380,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
goto b
g:h=l
n=g
goto i
j:r=0
v= *_i32(a,uint32(l0)+12)
w=Fn18890(m,r,i,8438167,q,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{c=r
goto b
}
goto k
a:return 0
l:j=0
y=Fn18079(m,s)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn18889(m,j,j,8667458,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=j
goto b
}
goto d
goto d
}
func Fn22120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,p,q,b,i,c,j,d,k,l,n,e,f int32
var r,s,t,u,v,w,x,y,o,g,z,A,B,C,D,E int64
var F,G int64
h=0
p=Fn22121(m,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{f=h
goto a
}
if l1==0{goto c
}
if l2!=16{f=h
goto a
}
b=l0+8
i= *_i32(a,uint32(l0)+136)
if i!=0{goto d
}
c=2
e:j= *_i32(a,uint32(l0)+140)
if j!=0{goto f
}
d=4
g:o= *_i64(a,uint32(l1))
g= *_i64(a,uint32(l1)+8)
if d!=0{goto h
}
k=4
i: *_i32(a,uint32(b)+52)=k
if c!=0{goto j
}
l=2
k: *_i32(a,uint32(b)+48)=l
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b))=0
n= *_i32(a,uint32(b)+44)
if n!=0{goto l
}
e=16
m: *_i32(a,uint32(b)+44)=e
*_i64(a,uint32(b)+32)=g^8387220255154660723
*_i64(a,uint32(b)+24)=o^7816392313619706465
*_i64(a,uint32(b)+16)=g^7237128888997146477
*_i64(a,uint32(b)+8)=o^8317987319222330741
if e==16{goto n
}
o:z= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+128)=z
A= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+120)=A
B= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+112)=B
C= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+104)=C
D= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+96)=D
E= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+88)=E
F= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+80)=F
G= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+72)=G
f=1
a:return f
b:return 0
c:r= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(l0)+64)=r
s= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+56)=s
t= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+48)=t
u= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l0)+40)=u
v= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l0)+32)=v
w= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(l0)+24)=w
x= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+16)=x
y= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+8)=y
return 1
d:c=i
goto e
f:d=j
goto g
h:k=d
goto i
j:l=c
goto k
l:e=n
goto m
n: *_i64(a,uint32(b)+16)=g^7237128888997146499
goto o
}
func Fn22179(m*base.Module,l0 int32)int32{a:=m.M
var c,d,k,p,e,f,q,r,s,l,g,h,t,u,v,n int32
var i,j,w,x,y,o,b,z int32
c=0
d= *_i32(a,uint32(l0)+140)
k= *_i32(a,uint32(l0))
if k==c{goto c
}
p= *_i32(a,uint32(k))
if p!=1{return 0
}
c:e=0
d:f=e+d
q=int32(*_u8(a,uint32(f+16)))
if q!=0{b=c
goto a
}
r=int32(*_u8(a,uint32(f+17)))
if r!=0{b=c
goto a
}
s=int32(*_u8(a,uint32(f+18)))
if s!=0{b=c
goto a
}
l=e+3
if l!=111{e=l
goto d
}
g=0
e:h=g+d
t=int32(*_u8(a,uint32(h+127)))
if t!=0{b=c
goto a
}
u=int32(*_u8(a,uint32(h+128)))
if u!=0{b=c
goto a
}
v=int32(*_u8(a,uint32(h+129)))
if v!=0{b=c
goto a
}
n=g+3
if n!=111{g=n
goto e
}
i=0
f:j=i+d
w=int32(*_u8(a,uint32(j+238)))
if w!=0{goto b
}
x=int32(*_u8(a,uint32(j+239)))
if x!=0{goto b
}
y=int32(*_u8(a,uint32(j+240)))
if y!=0{goto b
}
o=i+3
if o!=111{i=o
goto f
}
b=1
a:z= *_i32(a,uint32(l0))
if z==0{}
g:return b
h:b=0
goto a
b:goto h
goto g
}
func Fn22183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var i,b,j,h,e,c,f,k,l,n,g,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var d int32
i=l1
b=0
j=m.G0
h=16
e=j-h
m.G0=e
*_u8(a,uint32(e)+15)=uint8(i)
c= *_i32(a,uint32(l0))
f=l0+h
k= *_i32(a,uint32(l0)+12)
l=Fn18462(m,c,f,k,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{d=b
goto b
}
g=l0+80
o= *_i32(a,uint32(l0)+12)
p=Fn18463(m,c,g,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{d=b
goto b
}
r=Fn18463(m,c,e+15,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{d=b
goto b
}
if l2==0{goto c
}
if l3==0{goto c
}
t=Fn18463(m,c,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=b
goto b
}
c:if l4==0{goto d
}
if l5==0{goto d
}
v=Fn18463(m,c,l4,l5)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{d=b
goto b
}
d:if l6==0{goto e
}
if l7==0{goto e
}
x=Fn18463(m,c,l6,l7)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{d=b
goto b
}
e:z=Fn18464(m,c,f,0,64)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=b
goto b
}
B= *_i32(a,uint32(l0)+12)
C=Fn18462(m,c,f,B,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{d=b
goto b
}
E= *_i32(a,uint32(l0)+12)
F=Fn18463(m,c,g,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{d=b
goto b
}
H=Fn18464(m,c,g,0,64)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=base.B2i32(H!=0)
b:m.G0=e+16
return d
a:return 0
}
func Fn22441(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,p,b,i,c,g,j,h,q,d,k,l,n,r,s,t int32
var o,u,v,w,x,y,e int32
f=0
p=m.G0
b=p-16
m.G0=b
if l0==f{goto d
}
if l1==0{goto b
}
i= *_i32(a,uint32(l1))
if i==0{goto b
}
c=l1
g=i
j=f
h=f
e:q=Fn37990(m,8909969,g)
a=m.M
if q!=0{goto f
}
if h!=0{goto g
}
d=c
k=c
h:l=c+20
n= *_i32(a,uint32(l))
if n!=0{c=l
g=n
j=d
h=k
goto e
}
r= *_i32(a,uint32(l0)+12)
if r!=32768{goto b
}
if d==0{goto b
}
s= *_i32(a,uint32(l0)+156)
Fn18829(m,s,9129927,1968)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(l0)+156)=0
o=0
u=Fn18914(m,d,l0+156,o,l0+160)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{e=o
goto c
}
b:e=1
c:m.G0=b+16
return e
d:e=0
goto c
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9111320,633,8673236)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=0
goto c
f:d=j
k=h
goto h
a:return 0
}
func Fn22672(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var w,x,c,o,p,g,h,i,j,q,k,a,l,e,r,y int32
var n,s,z,d,A,t,B,C,D,u,f,v int32
w=0
x=m.G0
c=x-16
m.G0=c
*(*uint8)(unsafe.Add(b,uint32(c)+14))=uint8(w)
if l3!=0{o=134217728
if uint32(o)<=uint32(l3){p=o
}else{p=l3
}
h=l1
j=l2
k=l3
l=p
g=h
i=j
q=k
a=l
for{if a!=0{e=0
for{r=int32(uint32(e)>>3)
y=int32(*(*uint8)(unsafe.Add(b,uint32(i+r))))
n=e&7
s=128
z=y<<(uint(n)%32)&s
*(*uint8)(unsafe.Add(b,uint32(c)+15))=uint8(z)
d=1
A=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+80)))
Fn22665(m,c+15,c+14,d,d,l0+128,l0+32,int32(uint32(A)>>(uint(d)%32))&d)
b=m.M
t=g+r
B=int32(*(*uint8)(unsafe.Add(b,uint32(t))))
C=int32(*(*uint8)(unsafe.Add(b,uint32(c)+14)))
D=B&(int32(-129)>>(uint(n)%32))|int32(uint32(C&s)>>(uint(n)%32))
*(*uint8)(unsafe.Add(b,uint32(t)))=uint8(D)
u=e+d
if a<<3!=u{e=u
continue
}
break
break
}
}else{}
f=q-a
if uint32(f)<uint32(a){v=f
}else{v=a
}
if f!=0{h=g+a
j=i+a
k=f
l=v
g=h
i=j
q=k
a=l
continue
}
break
break
}
}else{}
m.G0=c+16
return 1
}
func Fn22915(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,d,b,c,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_=r,t
e=m.G0
d=e-16
m.G0=d
b= *_i32(a,uint32(l0)+124)
if b==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto c
}
f= *_i32(a,uint32(c)+356)
if uint32(f)<=uint32(b){goto d
}
g= *_i32(a,uint32(c)+348)
if uint32(g)<=uint32(b){goto e
}
i= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(i){goto d
}
j= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=j
*_i32(a,uint32(c)+336)=b
a: *_i32(a,uint32(d)+12)=l2
x= *_i32(a,uint32(l0))
y=Fn22929(m,x,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+124)=y
m.G0=d+16
return
c:n= *(*int32)(unsafe.Add(a,_consts[149]))
if n!=0{goto f
}
g:v= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
d:k= *_i32(a,uint32(c)+528)
if k==0{goto c
}
Fn22852(m,c,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
e:h= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=h
*_i32(a,uint32(c)+344)=b
goto a
b:return
f:o= *(*int32)(unsafe.Add(a,_consts[150]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[152]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=u-1
goto g
}
func Fn23057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,r,h,s,t,u,i,j,v,k,c,d,b,l,n,w int32
var o,e,x,y,z,f,p,A,q int32
g=0
r= *_i32(a,uint32(l0)+112)
h= *_i32(a,uint32(l0)+108)
if r<h+l1{goto b
}
i=h
c:j=20
v= *_i32(a,uint32(l0)+104)
k=v+i*j
c=l2
d=g
d:b=k+d
l=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(l)
n=1
w=int32(*_i8(a,uint32(c+n)))
*_i32(a,uint32(b+4))=w
o=b+8
e=int32(*_i8(a,uint32(c+2)))
*_i32(a,uint32(o))=e
x=int32(*_u8(a,uint32(l)+uint32(_consts[154])))
if x&n==0{goto a
}
if e<=0{goto a
}
y= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(o))=y+e
a:z=int32(*_i8(a,uint32(c+3)))
*_i32(a,uint32(b+12))=z
f=0
*_i32(a,uint32(b+16))=f
*_u8(a,uint32(b+1))=uint8(f)
*_u16(a,uint32(b+2))=uint16(f)
p=d+20
if l1*j!=p{c=c+4
d=p
goto d
}
A= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=A+l1
q=k
e:return q
b:s=Fn23045(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
if s!=0{q=g
goto e
}
u= *_i32(a,uint32(l0)+108)
i=u
goto c
f:return 0
}
func Fn23118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,X,Y,Z,l,aa,q,ab,r,ac,s,ad,ae,af,ag int64
var aF,aG,t,ah,j,u,aH,v,w,x,y,ai,aI,aj,ak,aJ int32
var aK,aL,f,z,aM,A,B,al,aN,am,an,ao,C,D,aO,E int32
var ap,F,G,aq,aP,H,ar,aQ,I,as,c,d,g,at,aR,J int32
var K,h,e,n,aS,L,b,o,aT,au,N,O,P,av,aw,ax int32
var k,Q,ay,aU,aV,az,i,aA,p,R,S,T,aW,aX,U,aB int32
var aC,V,aD,aE int32
_=aK
W=0
aF=int32(*_u8(a,uint32(l0)))
if aF!=48{goto b
}
aG=int32(*_u8(a,uint32(l0)+1))
if aG|32!=120{goto b
}
t=1
l:ah=1
j=t+ah
u=int32(*_u8(a,uint32(l0+t+ah)))
if u==48{t=j
goto l
}
aH=int32(*_u8(a,uint32(u)+uint32(_consts[155])))
if aH&8==0{goto m
}
v=u
w=j
X=W
n:x=1
Y=base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(v<<(uint(x)%32)))>>7)&9+v)&15)|X<<4
y=w+x
ai=int32(*_u8(a,uint32(l0+w+x)))
aI=int32(*_u8(a,uint32(ai)+uint32(_consts[155])))
if aI&8!=0{v=ai
w=y
X=Y
goto n
}
aj=y
Z=Y
ak=l0+y
o: *_i64(a,uint32(l1))=Z
if 16<aj-j{aE=2
goto c
}
aJ=int32(*_u8(a,uint32(ak)))
return base.B2i32(aJ!=0)
c:return aE
b:aK=9363044
aL=m.G0
f=aL-32
l=0
*_i64(a,uint32(f)+24)=l
*_i64(a,uint32(f)+16)=l
*_i64(a,uint32(f)+8)=l
*_i64(a,uint32(f))=l
z=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
if z==0{goto p
}
aM=int32(*(*uint8)(unsafe.Add(a,_consts[157])))
if aM!=0{goto q
}
G=0
r:aq=G+1
aP=int32(*_u8(a,uint32(l0+G)))
if aP==z{G=aq
goto r
}
H=aq-1
d:ar=H&1073741823
aQ=int32(*_u8(a,uint32(l0+ar)))
I=0
as=1
aa=0
c=1
d=l0+(ar+base.B2i32(aQ!=I))
if uint32(d)<=uint32(l0){h=l0
e=as
goto e
}
g=l0
s:at=int32(*_u8(a,uint32(g)))
aR=int32(*_u8(a,uint32(at)+uint32(_consts[155])))
if aR&1!=0{goto t
}
switch at-43{case 0:goto u
default:K=g
case 2:goto v
}
f:h=K
e=as
e:if uint32(d)<=uint32(h){b=h
goto g
}
n=h
w:aS=int32(*_u8(a,uint32(n)))
if aS!=48{b=n
goto g
}
L=n+c
if uint32(L)<uint32(d){n=L
goto w
}
b=L
g:if uint32(d)<=uint32(b){goto x
}
o=0
q=aa
y:aT=int32(*_i8(a,uint32(o+b)))
au=aT-48
if 9<uint32(au){O=o
r=q
P=I
goto z
}
ab=base.I64_extend_i32_u(au)+q*10
N=o+c
if uint32(b+N)<uint32(d){o=N
q=ab
goto y
}
O=N
r=ab
P=1
z:if 0<=r{av=P
aw=O
s=r
goto h
}
if e!=0{goto A
}
ac=int64(-9223372036854775807-1)
B:ax=P
k=O
ae=ac
C: *_i64(a,uint32(l1))=ae
if k!=0{goto i
}
if h!=b{goto i
}
i= -1
a:aA=19
if uint32(k)<uint32(aA){V=i
goto j
}
if uint32(aA)<uint32(k){goto D
}
p=0
R=b
E:S=int32(*_u8(a,uint32(R)))
T=int32(*_u8(a,uint32(p)+uint32(_consts[158])))
aW=base.B2i32(S!=T)
if aW==0{goto F
}
G:if S!=T{goto H
}
aX=int32(*_i8(a,uint32(b+18)))
U=aX-56
I:if U<0{V=i
goto j
}
if e!=0{goto J
}
af=int64(-9223372036854775807-1)
K: *_i64(a,uint32(l1))=af
if e!=0{goto L
}
aB=i
M:if U!=0{goto N
}
aC=aB
O:V=aC
j:aD=V
P:aE=aD
goto c
m:aj=j
Z=W
ak=l0+j
goto o
p:H=0
goto d
q:A=9363045
B=z
Q:al=f+int32(uint32(B)>>3)&28
aN= *_i32(a,uint32(al))
am=1
*_i32(a,uint32(al))=int32(int64(aN)|int64(am<<(uint(B)%32)))
an=int32(*_u8(a,uint32(A)))
if an!=0{A=A+am
B=an
goto Q
}
ao=int32(*_u8(a,uint32(l0)))
if ao==0{F=l0
goto k
}
C=l0
D=ao
R:aO= *_i32(a,uint32(f+int32(uint32(D)>>3)&28))
if int32(uint32(aO)>>(uint(D)%32))&1==0{F=C
goto k
}
E=C+1
ap=int32(*_u8(a,uint32(E)))
if ap!=0{C=E
D=ap
goto R
}
F=E
k:H=F-l0
goto d
t:J=g+c
if uint32(J)<uint32(d){g=J
goto s
}
K=J
goto f
u:K=g+c
goto f
v:h=g+c
e=0
goto e
h:if e!=0{goto S
}
ad=0-s
T:ax=av
k=aw
ae=ad
goto C
x:av=1
aw=0
s=aa
goto h
A:ac=9223372036854775807
goto B
S:ad=s
goto T
i:if ax!=0{i=I
goto a
}
Q=k+b
U:ay=1
aU=int32(*_u8(a,uint32(Q)))
aV=int32(*_u8(a,uint32(aU)+uint32(_consts[155])))
if aV&ay==0{i=ay
goto a
}
az=Q+c
if uint32(az)<uint32(d){Q=az
goto U
}
i=0
goto a
D:if e!=0{goto V
}
ag=int64(-9223372036854775807-1)
W: *_i64(a,uint32(l1))=ag
aD=2
goto P
F:if uint32(p)<17{p=p+1
R=R+c
goto E
}
goto G
H:U=(base.I32_extend8_s(S)-base.I32_extend8_s(T))*10
goto I
J:af=9223372036854775807
goto K
L:aB=3
goto M
N:aC=2
goto O
V:ag=9223372036854775807
goto W
}
func Fn23141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,c,d,e,j,k,l,n,o,p,q,r,s int32
var t,u,v,f,w,x,y,z,A,B,C int32
_,_,_=p,r,z
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+36)
if b==0{goto b
}
c= *_i32(a,uint32(b))
d=c+32
e:e= *_i32(a,uint32(d))
if b!=e{d=e+4
goto e
}
j= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d))=j
k= *(*int32)(unsafe.Add(a,_consts[149]))
if k!=0{goto f
}
g:t= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
v= *_i32(a,uint32(c)+28)
f=v-1
*_i32(a,uint32(c)+28)=f
if f!=0{goto b
}
if l1==0{goto c
}
w= *_i32(a,uint32(c)+12)
if w<0{goto c
}
x= *_i32(a,uint32(c)+8)
y= *(*int32)(unsafe.Add(a,_consts[159]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:Fn23138(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=m.G0
m.G0=C+32
return 0
d:base.Wasm_trap_unreachable()
for{}
f:l= *(*int32)(unsafe.Add(a,_consts[150]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
o=m.ExcPending
if o==0{p=28166848
q= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[152]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=s-1
goto g
}
a:return 0
}
func Fn23317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,e,b,g,d,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,c int32
_,_=u,w
f=m.G0
e=f-16
m.G0=e
*_i32(a,uint32(e)+12)=l3
b=Fn22929(m,l0,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto e
}
d=Fn23318(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+356)
if uint32(i)<=uint32(b){goto d
}
j= *_i32(a,uint32(l0)+348)
if uint32(j)<=uint32(b){goto f
}
l= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(l){goto d
}
n= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+336)=b
c=d
b:m.G0=e+16
return c
a:return 0
e:c=7
goto b
c:q= *(*int32)(unsafe.Add(a,_consts[149]))
if q!=0{goto g
}
h:y= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=d
goto b
d:o= *_i32(a,uint32(l0)+528)
if o==0{goto c
}
Fn22852(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=d
goto b
f:k= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=k
*_i32(a,uint32(l0)+344)=b
c=d
goto b
g:r= *(*int32)(unsafe.Add(a,_consts[150]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=28166848
v= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[152]))=v-s
w=28166884
x= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=x-1
goto h
}
func Fn23318(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,c,g,h,q,d,i,r,b,s,t,u,v,w int32
var x,j,y,k,z,e,f,A,B,C,D,E,l int32
_=D
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
c=p-16
m.G0=c
g=0
h=Fn22900(m,l0,l2,-1,128,g,c+12,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h==0{goto g
}
l=h
h:m.G0=c+16
return l
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:d= *_i32(a,uint32(c)+12)
i=Fn22901(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i!=100{e=i
goto c
}
i:b=Fn22923(m,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto b
}
t=int32(*_u8(a,uint32(b)))
switch t-67{case 0:goto j
default:case 6:goto k
}
b:k=Fn22901(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k==100{goto i
}
e=k
c:if e!=101{goto l
}
f=0
m:if f!=0{goto n
}
d:D=Fn22907(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l=f
goto h
e:j=Fn23318(m,l0,l1,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j!=0{e=j
goto c
}
goto b
k:w=int32(*_u8(a,uint32(b)+1))
if w!=78{goto b
}
x=int32(*_u8(a,uint32(b)+2))
if x!=83{goto b
}
goto e
j:u=int32(*_u8(a,uint32(b)+1))
if u!=82{goto b
}
v=int32(*_u8(a,uint32(b)+2))
if v==69{goto e
}
goto b
l:f=e
goto m
n:A=Fn22924(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn23309(m,l1,l0,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
goto d
}
func Fn23510(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,i,c,j,k,g,l,d,n,o,p,q,r,s,t,h int32
var e,u,v int32
var f,w int64
b= *_i32(a,uint32(l1))
if b!=0{goto c
}
c=1
d:j=int32(*_u8(a,uint32(l1)+10))
if j&4!=0{goto e
}
g=c
f:if l2!=0{goto g
}
d=1
h:f=base.I64_extend_i32_u(g)+base.I64_extend_i32_u(d)
if b==0{goto i
}
p= *_i32(a,uint32(l0)+356)
if uint32(p)<=uint32(b){goto a
}
q= *_i32(a,uint32(l0)+348)
if uint32(q)<=uint32(b){goto j
}
r= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(r){goto a
}
w=int64(*_u16(a,uint32(l0)+310))
if uint64(f)<=uint64(w){e=b
goto b
}
a:s=Fn22873(m,l0,b,f)
a=m.M
t=m.ExcPending
if t!=0{goto k
}
h=s
l:if h==0{goto m
}
e=h
b: *_i32(a,uint32(l1))=e
if d!=0{goto n
}
o:u=int32(*_u16(a,uint32(l1)+10))
v=u|512
*_u16(a,uint32(l1)+10)=uint16(v)
m:return
c:i=Fn37997(m,b)
a=m.M
c=i&1073741823+1
goto d
e:k=Fn37997(m,b+c)
a=m.M
g=c+k&1073741823+1
goto f
g:l=Fn37997(m,l2)
a=m.M
d=l&1073741823+1
goto h
i:n=Fn22872(m,l0,f)
a=m.M
o=m.ExcPending
if o==0{h=n
goto l
}
k:return
j:if 129<=uint64(f){goto a
}
e=b
goto b
n:base.MemoryCopy(m,e+g,l2,d)
goto o
}
func Fn23517(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
_,_,_,_=h,k,o,r
c=m.G0
b=c-32
m.G0=b
d= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(d)+87))
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l1)+4))
if f&128!=0{goto a
}
*_i32(a,uint32(b)+8)=15648
*_i32(a,uint32(b)+4)=l0
g=int32(*_u8(a,uint32(l0)+27))
if g&4!=0{goto c
}
d:j=0
*_u16(a,uint32(b)+24)=uint16(j)
*_i32(a,uint32(b)+16)=15650
*_i32(a,uint32(b)+12)=15651
k=Fn23505(m,b+4,l1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l0)+40)
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=15643
*_i32(a,uint32(b)+8)=15644
*_i32(a,uint32(b)+28)=l2
*_i32(a,uint32(b)+4)=l0
o=Fn23505(m,b+4,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l0)+40)
if q!=0{goto a
}
*_i32(a,uint32(b)+16)=15652
*_i32(a,uint32(b)+12)=15626
*_i32(a,uint32(b)+8)=15648
*_i32(a,uint32(b)+4)=l0
r=Fn23505(m,b+4,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:m.G0=b+32
return
c: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=15649
h=Fn23505(m,b+4,l1)
a=m.M
i=m.ExcPending
if i==0{goto d
}
b:return
}
func Fn23586(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C int32
_,_,_=h,w,y
c=m.G0
d=m.G4
if c-d<65536{goto d
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f)+28)
h=Fn23095(m,g+40,l1+100,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b= *_i32(a,uint32(l1)+4)
if b!=0{goto e
}
f:k= *_i32(a,uint32(l0)+356)
if uint32(k)<=uint32(l1){goto c
}
l= *_i32(a,uint32(l0)+348)
if uint32(l)<=uint32(l1){goto g
}
o= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(o){goto c
}
p= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=p
*_i32(a,uint32(l0)+336)=l1
b:C=m.G0
m.G0=C+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn23061(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto f
c:q= *_i32(a,uint32(l0)+528)
if q!=0{goto h
}
s= *(*int32)(unsafe.Add(a,_consts[149]))
if s!=0{goto i
}
j:A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:n= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=n
*_i32(a,uint32(l0)+344)=l1
goto b
h:Fn22852(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
i:t= *(*int32)(unsafe.Add(a,_consts[150]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[152]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=z-1
goto j
}
func Fn23729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var F,G,H,I,b,d,i,j,k,l,n,o,J,K,L,p int32
var q,N,r,e,f,O,P,Q,R,c,g,s,t,u,v,w int32
var x,S,T,U,y,z,V,A,h,W,B,C,X,Y,D,E int32
var Z,aa int32
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
m.G0=H-32
I= *_i32(a,uint32(l2))
if 0<I{goto e
}
f:aa=m.G0
m.G0=aa+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l2+8
d=0
g:if l3==d{goto a
}
i= *_i32(a,uint32(b)+16)
j=int32(*_u16(a,uint32(b)+13))
if j&128!=0{goto h
}
i:l= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=l+1
n=2
o=4
*_i32(a,uint32(l1+i<<(uint(n)%32)+o))=l
J= *_i32(a,uint32(b)+16)
K= *_i32(a,uint32(l1+J<<(uint(n)%32)+o))
L=int32(*_u16(a,uint32(b)+13))
p=L
q=K
j: *_i32(a,uint32(b)+16)=q
if p&4==0{goto a
}
N= *_i32(a,uint32(b)+44)
r= *_i32(a,uint32(N))
if r==0{goto a
}
e=r
k:f= *_i32(a,uint32(e)+24)
O=m.G0
P=m.G4
if O-P<65536{goto l
}
Q=m.G0
m.G0=Q-32
R= *_i32(a,uint32(f))
if 0<R{goto m
}
n:Y=m.G0
m.G0=Y+32
D= *_i32(a,uint32(e)+44)
if D!=0{e=D
goto k
}
a:E=d+1
Z= *_i32(a,uint32(l2))
if E<Z{b=b+48
d=E
goto g
}
goto f
h:k= *_i32(a,uint32(l1+i<<2+4))
if k!=0{p=j
q=k
goto j
}
goto i
l:base.Wasm_trap_unreachable()
for{}
m:c=f+8
g=0
o:if-1==g{goto b
}
s= *_i32(a,uint32(c)+16)
t=int32(*_u16(a,uint32(c)+13))
if t&128!=0{goto p
}
c:v= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=v+1
w=2
x=4
*_i32(a,uint32(l1+s<<(uint(w)%32)+x))=v
S= *_i32(a,uint32(c)+16)
T= *_i32(a,uint32(l1+S<<(uint(w)%32)+x))
U=int32(*_u16(a,uint32(c)+13))
y=U
z=T
q: *_i32(a,uint32(c)+16)=z
if y&4==0{goto b
}
V= *_i32(a,uint32(c)+44)
A= *_i32(a,uint32(V))
if A==0{goto b
}
h=A
r:W= *_i32(a,uint32(h)+24)
Fn23729(m,l0,l1,W,-1)
a=m.M
B= *_i32(a,uint32(h)+44)
if B!=0{h=B
goto r
}
b:C=g+1
X= *_i32(a,uint32(f))
if C<X{c=c+48
g=C
goto o
}
goto n
p:u= *_i32(a,uint32(l1+s<<2+4))
if u!=0{y=t
z=u
goto q
}
goto c
goto c
}
func Fn23758(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,n,o,p,q,i,r,f,s,t,u,g,v,h,w,x int32
var c,j,d,y,z,A,B,C,D,E,k,F,e,l,G int32
b=0
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l1&64!=0{e=b
goto b
}
q= *_i32(a,uint32(l2))
i= *_i32(a,uint32(q))
r=int32(*_u8(a,uint32(l3)))
if r==44{goto e
}
h=l3
f:w= *_i32(a,uint32(l2)+12)
if w<=0{e=b
goto b
}
x= *_i32(a,uint32(l2)+24)
c=x
j=b
g:d= *_i32(a,uint32(c))
y=int32(*_u8(a,uint32(d)+4))
if y&1!=0{goto h
}
if l1&32!=0{goto a
}
i:A=Fn23655(m,i,d,h,l0)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if A==0{goto a
}
C=Fn23655(m,i,d,h,-1)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
if C!=0{goto a
}
E=int32(*_u8(a,uint32(c+10)))
if E&128!=0{goto a
}
e=1
b:l=e
j:G=m.G0
m.G0=G+32
return l
d:base.Wasm_trap_unreachable()
for{}
e:f=l3
k:s= *_i32(a,uint32(f)+12)
t=Fn23758(m,l0,l1,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if t==0{e=b
goto b
}
g= *_i32(a,uint32(f)+16)
v=int32(*_u8(a,uint32(g)))
if v==44{f=g
goto k
}
h=g
goto f
c:return 0
l:l=0
goto j
a:k=j+1
F= *_i32(a,uint32(l2)+12)
if k<F{c=c+48
j=k
goto g
}
goto l
h:z= *_i32(a,uint32(d)+36)
if z==l0{goto i
}
goto a
goto a
}
func Fn23790(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,s,b,t,c,u,d,v,g,w,h,x,y,e,i,z int32
var A,j,B,C int32
var D,k,l,n,o,p,q,r int64
f=0
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l2))
c=Fn22979(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
*_u16(a,uint32(b)+44)=uint16(d)
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=0
v= *_i32(a,uint32(c)+32)
g=100
*_i32(a,uint32(b)+36)=v*g+g
w=int32(*_u8(a,uint32(c)+36))
if w!=0{goto b
}
h=16
c:D= *_i64(a,uint32(c+h))
*_i64(a,uint32(b)+16)=D
Fn22868(m,b+24,8442292,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+32)
if 0<y{goto d
}
e:Fn23791(m,l0,b+24)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+48
return
}
a:return
b:h=8
goto c
d:e=f
i=f
f:k=1
l= *_i64(a,uint32(c)+16)
z= *_i32(a,uint32(c)+40)
n= *_i64(a,uint32(z+e))
o=n+k
if uint64(o*11)<uint64(l*10){goto g
}
p=k
h:q=base.I64_div_u_s(l+n,o)
if q==2{goto i
}
r=q
j: *_i64(a,uint32(b))=r
Fn22868(m,b+24,8442291,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=i+1
B= *_i32(a,uint32(c)+32)
if j<B{e=e+8
i=j
goto f
}
goto e
g:p=2
goto h
i:r=p
goto j
}
func Fn23848(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,n,o,p,c,g,q,d,h,r,s,t,b,u int32
var v,w,x int32
var y,z,e,A,B,f,i float64
var C,D int64
j= *_i32(a,uint32(l2))
k=Fn23035(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if uint32(k-3)<4294967294{goto b
}
n= *_i32(a,uint32(l2)+4)
o=Fn23035(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if uint32(o-3)<4294967294{goto b
}
c= *_i32(a,uint32(l2))
g=int32(*_u16(a,uint32(c)+16))
if g&8!=0{goto f
}
if g&36!=0{goto g
}
if g&18==0{e=float64(0)
goto c
}
z=Fn22865(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=z
c:d= *_i32(a,uint32(l2)+4)
h=int32(*_u16(a,uint32(d)+16))
if h&8!=0{goto h
}
if h&36!=0{goto i
}
if h&18==0{f=float64(0)
goto d
}
B=Fn22865(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=B
d:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+8)
i=m.T0[t].(func(*base.Module,float64,float64)float64)(m,e,f)
a=m.M
b= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(b)+17))
if u&144!=0{goto j
}
w=1
*_u16(a,uint32(b)+16)=uint16(w)
e:if base.F64_ne(i,i)!=0{goto b
}
x=8
*_u16(a,uint32(b)+16)=uint16(x)
*_f64(a,uint32(b))=i
b:return
a:return
f:y= *_f64(a,uint32(c))
e=y
goto c
g:C= *_i64(a,uint32(c))
e=base.F64_convert_i64_s(C)
goto c
h:A= *_f64(a,uint32(d))
f=A
goto d
i:D= *_i64(a,uint32(d))
f=base.F64_convert_i64_s(D)
goto d
j:Fn22918(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
goto e
}
func Fn23948(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,b,k,l,c,n,o,e,p,f,g,q,h,r,s int32
var i int32
j= *(*int32)(unsafe.Add(a,_consts[160]))
d=j*52+68
b=Fn22859(m,base.I64_extend_i32_u(d))
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto b
}
i=0
c:return i
a:return 0
b:if d!=0{goto d
}
e:l= *(*int32)(unsafe.Add(a,_consts[160]))
if l!=0{goto f
}
c=28167216
g:n=int32(*_u16(a,uint32(c)+34))
if n==0{goto h
}
i: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+20)=base.B2i32(l2!=0)
*_i32(a,uint32(b)+16)=l0+l1+32
Fn23949(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l2!=0{goto j
}
h=b+40
k: *_i32(a,uint32(b)+4)=h
r= *_i32(a,uint32(b)+52)
if r!=0{goto l
}
Fn23950(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=0
goto c
d:base.MemoryFill(m,b,int32(0),d)
goto e
f: *_i32(a,uint32(b)+80)=10
c=b+68
goto g
h:o=1
*_u16(a,uint32(c)+34)=uint16(o)
e=c+20
*_i32(a,uint32(c)+48)=e
*_i32(a,uint32(c)+44)=e
goto i
j:f=10
*_i32(a,uint32(b)+24)=f
g= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=g+f
q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=q-g
h=c+16
goto k
l:return b
}
func Fn23996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,n,b,i,o,f,p,q,r,s,t,d,u,v,g,w int32
var x,e,y,z,A,B int32
var j,h,k,l int64
c= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(c)+12)=l2
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c))=n
j= *_i64(a,uint32(l1)+40)
h= *_i64(a,uint32(l1)+32)
b= *_i32(a,uint32(c)+8)
i=Fn24002(m,c,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if i!=0{e=i
goto a
}
f=0
p= *_i32(a,uint32(b)+4)
if p!=0{d=f
goto c
}
k= *_i64(a,uint32(b)+24)
q= *_i32(a,uint32(c)+12)
if q==0{goto e
}
if k<=h{d=f
goto c
}
f:r= *_i32(a,uint32(b)+16)
s=m.T0[r].(func(*base.Module,int32,int32,int32,int64)int32)(m,c,b,1,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d=s
c:u= *_i32(a,uint32(b)+8)
if u==0{e=d
goto a
}
if d!=0{e=d
goto a
}
g:v= *_i32(a,uint32(b)+16)
g=m.T0[v].(func(*base.Module,int32,int32,int32,int64)int32)(m,c,b,0,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(b)+8)
if x==0{e=g
goto a
}
if g==0{goto g
}
e=g
a:l= *_i64(a,uint32(b)+24)
y= *_i32(a,uint32(c)+12)
if y==0{goto h
}
if j<=l{goto d
}
i: *_i32(a,uint32(b)+4)=1
d:z= *_i32(a,uint32(l1)+60)
A= *_i32(a,uint32(c)+8)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(l1)+60)=z|base.B2i32(B!=0)|78
return e
b:return 0
e:if k<h{goto f
}
d=f
goto c
h:if j<l{goto i
}
goto d
goto d
}
func Fn24483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,c,g,p,q,d,r,s,h,e,t,u,i,v int32
var j,w,x,y,z,k,f,A,B,C,D,b,E int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0)+8)
switch l2-7{case 0:goto e
default:case 4:goto f
case 8:goto g
}
h:f= *_i32(a,uint32(l0)+4)
if f==0{goto i
}
A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A)+52)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,l1,l2,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b=C
a:E=m.G0
m.G0=E+32
return b
d:base.Wasm_trap_unreachable()
for{}
g:k=0
*_i32(a,uint32(l4))=k
b=k
goto a
e:d= *_i32(a,uint32(c+40))
if d==0{goto j
}
r= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(d)+12)
h=base.B2i32(uint32(s)<=uint32(r))
k:if h!=0{goto l
}
m:if l1==0{goto b
}
v=int32(*_u8(a,uint32(l1)+1075))
if v&64==0{goto b
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto n
}
o:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+8)
if y<=0{goto b
}
Fn24491(m,l1,l0,8828650,0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
b: *_i32(a,uint32(l3))=1
b=0
goto a
f:g= *_i32(a,uint32(c)+72)
p=int32(*_u16(a,uint32(g)+20))
*_i32(a,uint32(l3))=p
q= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l4))=q
b=0
goto a
j:h=1
goto k
l:e= *_i32(a,uint32(c+112))
if e==0{goto p
}
t= *_i32(a,uint32(e)+8)
u= *_i32(a,uint32(e)+12)
i=base.B2i32(uint32(u)<=uint32(t))
q:if i!=0{goto h
}
goto m
p:i=1
goto q
n:w= *_i32(a,uint32(j)+4)
if w<=0{goto b
}
goto o
c:return 0
i:b=48
goto a
}
func Fn24536(m*base.Module,l0 int32){a:=m.M
var p,q,r,g,h,i,c,s,d,j,b,t,u,e,k,v int32
var w,x,y,z,A,l,B,f,n,C,o,D,E,F int32
p=m.G0
q=m.G4
if p-q<65536{goto b
}
r=m.G0
m.G0=r-32
g= *_i32(a,uint32(l0))
if g!=0{goto c
}
d: *_i32(a,uint32(l0)+16)=0
F=m.G0
m.G0=F+32
return
b:base.Wasm_trap_unreachable()
for{}
c:h= *_i32(a,uint32(l0)+16)
if h!=0{goto e
}
o=g
f:D= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[D].(func(*base.Module,int32))(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0))=0
goto d
e:i=h
c=0
g:s= *_i32(a,uint32(l0))
d=s+c<<2
j= *_i32(a,uint32(d))
if j!=0{goto h
}
f=i
i:n=c+1
if uint32(n)<uint32(f){i=f
c=n
goto g
}
C= *_i32(a,uint32(l0))
o=C
goto f
h:b=j
j:t= *_i32(a,uint32(b))
*_i32(a,uint32(d))=t
u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=u-1
e= *_i32(a,uint32(b)+4)
if e!=0{goto k
}
l:z= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l= *_i32(a,uint32(d))
if l!=0{b=l
goto j
}
B= *_i32(a,uint32(l0)+16)
f=B
goto i
k:k= *_i32(a,uint32(b)+8)
if k!=0{goto m
}
x= *_i32(a,uint32(l0)+12)
m.T0[x].(func(*base.Module,int32))(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n: *_i32(a,uint32(b)+4)=0
goto l
m:v= *_i32(a,uint32(b)+12)
m.T0[k].(func(*base.Module,int32,int32,int32))(m,b+16,v,e)
a=m.M
w=m.ExcPending
if w==0{goto n
}
a:return
}
func Fn24596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var k,b,l,f,n,g,o,h,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,d,c,e,i,j int32
k= *(*int32)(unsafe.Add(a,_consts[162]))
b=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,l2+72)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto e
}
i=27
j=0
f: *_i32(a,uint32(l0))=j
return i
a:return 0
e:if l2!=0{goto g
}
h:if l3!=0{goto i
}
j:if l5!=0{goto k
}
b:if l7==0{goto c
}
h=Fn25405(m,l7,l8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+64)=h
if h!=0{goto c
}
d:q= *_i32(a,uint32(b)+56)
r= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+60)
u= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+64)
x= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn24504(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn24504(m,b+28)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0))=0
return 27
g:base.MemoryCopy(m,b+68,l1,l2)
goto h
c:d=0
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=1048576
*_i32(a,uint32(b)+12)=d
c=b+28
e=0
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+24)=e
*_i32(a,uint32(c)+20)=1048576
*_i32(a,uint32(c)+12)=e
i=d
j=b
goto f
i:f=Fn25405(m,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+56)=f
if f==0{goto d
}
goto j
k:g=Fn25405(m,l5,l6)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+60)=g
if g==0{goto d
}
goto b
goto b
}
func Fn24894(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,b,E,F,G,H int32
var I int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2)+4)
g= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l2)+4)=0
i= *_i32(a,uint32(l2)+8)
j= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l2)+8)=0
l= *_i32(a,uint32(l2)+12)
n= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l2)+12)=0
p= *_i32(a,uint32(l2)+16)
q= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l2)+16)=0
s= *_i32(a,uint32(l2)+20)
t= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l2)+20)=0
v= *_i32(a,uint32(l2)+24)
w= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l2)+24)=0
y= *_i32(a,uint32(l2)+28)
z= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l2)+28)=0
B= *_i32(a,uint32(l2)+32)
C= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[C].(func(*base.Module,int32))(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=0
*_i32(a,uint32(l2)+32)=b
*_i32(a,uint32(l2))=b
E=int32(*_u8(a,uint32(l2)+40))
F=E&254
*_u8(a,uint32(l2)+40)=uint8(F)
G= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[G].(func(*base.Module,int32))(m,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=m.G0
m.G0=I+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24940(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,c,b,l,n,o,e,p,q,r,s,f,t,d int32
var u,v,g,w,x,y,z,A,B,C,h int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
c=k-16
m.G0=c
b=Fn25192(m,l1,8746280)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto d
}
if l2!=0{goto b
}
n=int32(*_u8(a,uint32(l1)+440))
if n&128==0{goto b
}
o= *_i32(a,uint32(b)+8)
if o!=0{goto b
}
e=Fn25192(m,l1,8746280)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(c))=9191912
q=Fn24833(m,l0,e,8635152,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto b
}
s= *_i32(a,uint32(l0)+16)
f=Fn25192(m,s,8746280)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f!=0{goto e
}
f:d=Fn25192(m,l1,8746280)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d==0{goto b
}
v= *_i32(a,uint32(d)+88)
if v==0{goto b
}
g:g=1
w=Fn24830(m,l0,d,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d)+88)
if y==0{goto b
}
if w==0{goto g
}
b:Fn24838(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+120)
B= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[B].(func(*base.Module,int32))(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+120)=0
h=0
h:m.G0=c+16
return h
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:h=2
goto h
e: *_i32(a,uint32(f)+88)=10
goto f
}
func Fn25272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,V,an,W,ao,X,f,ap,b,aq,i,D,E,F,Y,ar int32
var as,at,Z,G,H,j,aa,k,l,n,au,av,aw,ab,o,ax int32
var p,ac,ay,az,ad,aA,e,I,q,aB,ae,J,r,K,L,N int32
var af,aC,aD,aE,ag,O,P,s,ah,t,u,v,aF,aG,aH,ai int32
var w,g,h,x,Q,R,S,aj,aI,aJ,aK,ak,T,U,y,al int32
var z,A,B,aL,aM,aN,am,C,d int32
c=0
if l0==c{d=c
goto a
}
if l2==0{d=c
goto a
}
V=int32(*_u8(a,uint32(l0)))
if V==0{d=c
goto a
}
an=int32(*_u8(a,uint32(l2)))
if an==0{d=c
goto a
}
W=1
ao=int32(*_u8(a,uint32(l0+l1-W)))
X=46
f=l1-base.B2i32(ao==X)
ap=int32(*_u8(a,uint32(l2+l3-W)))
b=l3-base.B2i32(ap==X)
if V&255==42{goto l
}
m:if f!=b{d=c
goto a
}
if l2==0{goto h
}
if l0==0{goto h
}
i=int32(*_u8(a,uint32(l2)))
if b==0{goto n
}
if i==0{goto o
}
D=l2+1
E=l0
F=b
Y=i
p:ar=int32(*_u8(a,uint32(Y)+uint32(_consts[163])))
as=int32(*_u8(a,uint32(E)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[163])))
if ar!=at{goto q
}
Z=1
G=E+Z
H=F-Z
j=int32(*_u8(a,uint32(D)))
if j==0{k=G
l=j
n=H
goto b
}
aa=1
if F!=aa{D=D+aa
E=G
F=H
Y=j
goto p
}
k=G
l=j
n=H
b:if n==0{goto r
}
au=int32(*_u8(a,uint32(l)+uint32(_consts[163])))
av=int32(*_u8(a,uint32(k)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[163])))
o=base.B2i32(au==aw)
c:return base.B2i32(o!=0)
a:return d
s:ax=m.G0
p=ax-32
m.G0=p
ac=1
ay=Fn25401(m,ac,l2,p+28)
a=m.M
if ay<=0{goto t
}
ad=ac
u:m.G0=p+32
if ad!=0{d=c
goto a
}
aA=int32(*_u8(a,uint32(l2)))
if aA==46{d=c
goto a
}
e=Fn37982(m,l0,46,f)
a=m.M
if e!=0{goto v
}
w:if f!=b{d=c
goto a
}
if l2==0{goto i
}
if l0==0{goto i
}
r=int32(*_u8(a,uint32(l2)))
if b==0{goto x
}
if r==0{goto y
}
K=l2+1
L=l0
N=b
af=r
z:aC=int32(*_u8(a,uint32(af)+uint32(_consts[163])))
aD=int32(*_u8(a,uint32(L)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[163])))
if aC!=aE{goto A
}
ag=1
O=L+ag
P=N-ag
s=int32(*_u8(a,uint32(K)))
if s==0{t=O
u=s
v=P
goto d
}
ah=1
if N!=ah{K=K+ah
L=O
N=P
af=s
goto z
}
t=O
u=s
v=P
d:if v==0{goto B
}
aF=int32(*_u8(a,uint32(u)+uint32(_consts[163])))
aG=int32(*_u8(a,uint32(t)))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[163])))
w=base.B2i32(aF==aH)
e:return base.B2i32(w!=0)
l:aq=int32(*_u8(a,uint32(l0)+1))
if aq==46{goto s
}
goto m
h:ab=0
o=base.B2i32(l2|l0==ab)&base.B2i32(b!=ab)
goto c
n:k=l0
l=i
n=b
goto b
o:k=l0
l=i
n=b
goto b
q:o=0
goto c
r:o=1
goto c
t:az=Fn25401(m,2,l2,p+12)
a=m.M
ad=base.B2i32(0<az)
goto u
C:g=Fn37982(m,l2,46,b)
a=m.M
if g==0{d=c
goto a
}
h=l2-g+b
if h!=l0+f-e{d=c
goto a
}
if g==0{goto j
}
if e==0{goto j
}
x=int32(*_u8(a,uint32(g)))
if h==0{goto D
}
if x==0{goto E
}
Q=g+1
R=e
S=h
aj=x
F:aI=int32(*_u8(a,uint32(aj)+uint32(_consts[163])))
aJ=int32(*_u8(a,uint32(R)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[163])))
if aI!=aK{goto G
}
ak=1
T=R+ak
U=S-ak
y=int32(*_u8(a,uint32(Q)))
if y==0{z=T
A=y
B=U
goto f
}
al=1
if S!=al{Q=Q+al
R=T
S=U
aj=y
goto F
}
z=T
A=y
B=U
f:if B==0{goto H
}
aL=int32(*_u8(a,uint32(A)+uint32(_consts[163])))
aM=int32(*_u8(a,uint32(z)))
aN=int32(*_u8(a,uint32(aM)+uint32(_consts[163])))
C=base.B2i32(aL==aN)
g:d=base.B2i32(C!=0)
goto a
v:I=0
if f==I{J=I
goto k
}
q=l0+f-1
I:if uint32(q)<uint32(l0){J=I
goto k
}
aB=int32(*_u8(a,uint32(q)))
ae=q-1
if aB!=46{q=ae
goto I
}
J=ae+1
k:if J!=e{goto C
}
goto w
i:ai=0
w=base.B2i32(l2|l0==ai)&base.B2i32(b!=ai)
goto e
x:t=l0
u=r
v=b
goto d
y:t=l0
u=r
v=b
goto d
A:w=0
goto e
B:w=1
goto e
j:am=0
C=base.B2i32(g|e==am)&base.B2i32(h!=am)
goto g
D:z=e
A=x
B=h
goto f
E:z=e
A=x
B=h
goto f
G:C=0
goto g
H:C=1
goto g
}
func Fn25517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,h,r,s,i,j,t,u,v,k,l,n,c,o,p,b int32
var w,g,x,q,y,z,A,B,d int32
var e int64
f=0
if f<=l6{goto c
}
d:r=int32(*_u8(a,uint32(l0)+1624))
if r&1!=0{d=f
goto a
}
*_i32(a,uint32(l0)+492)=15
s= *_i32(a,uint32(l0)+1500)
i=0
j=Fn25474(m,l0,s,3,i,i,1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if j!=0{d=j
goto a
}
u=int32(*_u8(a,uint32(l0)+1624))
v=u|1
*_u8(a,uint32(l0)+1624)=uint8(v)
e:d=0
a:return d
f:k=l6+h
*_i32(a,uint32(l1))=k
if l4!=0{d=f
goto a
}
l=k-l3
n= *_i32(a,uint32(l2))
if l<n{goto g
}
c=n
h:o=0
if base.B2i32(o<l7)&base.B2i32(o<c)&base.B2i32(uint32(int32(uint32(l7)>>1))<=uint32(c))==0{d=f
goto a
}
p=l0+1332
b=Fn25565(m,p,96)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if b==0{goto i
}
e=0
*_i64(a,uint32(b)+85)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+56)=e
g=0
*_u8(a,uint32(b)+16)=uint8(g)
*_i32(a,uint32(b)+12)=c
*_u16(a,uint32(b)+10)=uint16(g)
*_u8(a,uint32(b)+9)=uint8(g)
x=8
*_u8(a,uint32(b)+8)=uint8(x)
*_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b))=4
q=Fn25482(m,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if q!=0{goto j
}
A= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=A-c
B= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=B-c
goto e
c:h= *_i32(a,uint32(l1))
if uint32(h)<=uint32(l6^2147483647){goto f
}
goto d
b:return 0
g:c=l
goto h
i:return-901
j:Fn25566(m,p,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
return q
}
func Fn25909(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,h,i,j,d,e,c,f,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
_=i
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
Fn25790(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=0
h=int32(*_u8(a,uint32(b)+220))
if h&2!=0{goto d
}
e:d=b+288
e= *_i32(a,uint32(d))
if e!=0{goto f
}
c:l= *_i32(a,uint32(b)+396)
Fn25824(m,b,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+396)=0
o= *_i32(a,uint32(b)+392)
Fn25824(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+400)
Fn25824(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+404)
Fn25824(m,b,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(b)+400)=0
*_i32(a,uint32(b)+392)=0
u= *_i32(a,uint32(b)+728)
Fn25824(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+728)=0
w= *_i32(a,uint32(b)+580)
Fn25824(m,b,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+580)=0
y= *_i32(a,uint32(b)+420)
Fn25824(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+420)=0
Fn25823(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:return
a:return
d:i=Fn14995(m,b+232)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto e
f: *_i32(a,uint32(d))=0
c=e
g:f= *_i32(a,uint32(c))
Fn25824(m,b,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!=0{c=f
goto g
}
goto c
goto c
}
func Fn25983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,c,j,s,k,t,l,n,o,u,b,g,p,h,q,i int32
var e,v,w,x,d int32
var f int64
r=m.G0
c=r-32
m.G0=c
j=base.B2i32(uint32(l0)<2)&1
if j==0{goto d
}
if l0==0{goto b
}
l= *_i32(a,uint32(l1)+4)
if j==l{goto b
}
if uint32(l0)<2{goto e
}
n=0
f: *_i32(a,uint32(c)+20)=n
if l==1{goto g
}
o=24779699
h: *_i32(a,uint32(c)+16)=0+o
Fn25952(m,l2,8727942,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
d=11
a:m.G0=c+32
return d
d:s= *_i32(a,uint32(l1)+4)
if s==1{goto i
}
k=24779699
j: *_i32(a,uint32(c))=0+k
Fn25952(m,l2,8503722,c)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
d=15
goto a
i:k=9324513
goto j
c:return 0
b: *_i32(a,uint32(l3))=0
if 1<uint32(l0){i=15
goto k
}
b=Fn25953(m,48)
a=m.M
if b!=0{goto l
}
h=0
m: *_i32(a,uint32(l3))=h
if h!=0{goto n
}
q=26
o:i=q
k:if i!=0{d=i
goto a
}
e= *_i32(a,uint32(l3))
if e==0{goto p
}
*_i32(a,uint32(e)+8)=l2
v=int32(*_u8(a,uint32(l1)+24))
*_u8(a,uint32(e)+24)=uint8(v)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w)+16)
*_i32(a,uint32(e)+28)=x
d=0
goto a
e:n=8774759
goto f
g:o=9324513
goto h
l:f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
*_i32(a,uint32(b)+44)=16704
*_i32(a,uint32(b)+40)=16705
*_i32(a,uint32(b)+36)=16706
*_i32(a,uint32(b)+32)=16707
g=Fn25953(m,984)
a=m.M
*_i32(a,uint32(b)+4)=g
if g==0{goto q
}
base.MemoryFill(m,g,int32(0),int32(984))
p=b
r:h=p
goto m
q:Fn38023(m,b)
a=m.M
p=0
goto r
n:q=0
goto o
p:d=26
goto a
}
func Fn25986(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,aa,ab,ac,ad,k,ae,A,af,ag,ah,ai,B,l,d,aj int32
var b,ak,al,n,am,e,f,o,p,C,q,h,an,D,E,F int32
var r,G,H,I,J,ao,K,s,L,ap,N,aq,O,i,ar,P int32
var c,Q,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,t,aR,aS,aT,j int32
var R,aU,aV,aW,aX,aY,aZ,a0,S,a1,u,T,a2,U,a3,a4 int32
var a5,V,a6,a7,W,a8,g,v,a9 int32
var X,ba,Y,bb,w,x,y,bc,z int64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto l
}
ab=m.G0
m.G0=ab-32
ac= *_i32(a,uint32(l0)+404)
ad= *_i32(a,uint32(ac))
k= *_i32(a,uint32(ad)+80)
ae= *_i32(a,uint32(l1)+8)
if k!=ae{goto m
}
V=Fn25987(m,l0,1,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto d
}
if V!=0{g=V
goto b
}
a7= *_i32(a,uint32(l0)+132)
if a7!=0{goto n
}
g:g=0
b:v=g
h:a9=m.G0
m.G0=a9+32
return v
l:base.Wasm_trap_unreachable()
for{}
m:A=29
af= *_i32(a,uint32(l1)+24)
if af==0{g=A
goto b
}
ag= *_i32(a,uint32(l1)+48)
if ag==0{g=A
goto b
}
ah= *_i32(a,uint32(l1))
ai= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(l1)+12)
l=0
if 16<uint32(k){b=l
goto e
}
if 4<uint32(B){b=l
goto e
}
d=Fn25953(m,164)
a=m.M
if d==0{b=l
goto e
}
base.MemoryFill(m,d+20,int32(0),int32(144))
aj=2
*_u16(a,uint32(d)+80)=uint16(aj)
*_i32(a,uint32(d)+76)=131074
*_i32(a,uint32(d)+16)=1
*_i32(a,uint32(d)+12)=B
*_i32(a,uint32(d)+8)=k
*_i32(a,uint32(d)+4)=ai
*_i32(a,uint32(d))=ah
b=d
e:if b==0{goto o
}
ak= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=ak
al= *_i32(a,uint32(l1)+52)
if al!=0{goto p
}
n=1
q:am=m.G0
e=am-16
m.G0=e
f=24
o= *_i32(a,uint32(b))
if o==0{c=f
goto a
}
p= *_i32(a,uint32(b)+4)
if p==0{c=f
goto a
}
C= *_i32(a,uint32(b)+8)
if uint32(C-17)<4294967280{c=f
goto a
}
q=base.B2i32(8<uint32(C))
if q&base.B2i32(o<0)!=0{c=f
goto a
}
h=o<<(uint(q)%32)
an=base.I32_div_u_s(int32(2147483647),h)
if uint32(an)<uint32(p){c=f
goto a
}
D=h*p
if n&1==0{goto c
}
E= *_i32(a,uint32(b)+12)
if E==0{goto c
}
F=0
*_i32(a,uint32(e)+12)=F
*_i32(a,uint32(e)+8)=F
r=1
switch E-2{case 0:H=r
I=e+12
goto i
case 1:G=r
goto j
case 2:goto r
default:J=r
}
s: *_i32(a,uint32(b)+48)=1
ao= *_i32(a,uint32(b)+24)
if ao==0{goto t
}
u:if J==0{goto c
}
X=int64(*_i32(a,uint32(e)+12))
ba=int64(*_u32(a,uint32(b)))
s=base.I32_wrap_i64(int64(uint64(X+ba)>>(uint(X)%64)))<<(uint(q)%32)
Y=int64(*_i32(a,uint32(e)+8))
bb=int64(*_u32(a,uint32(b)+4))
L=s*base.I32_wrap_i64(int64(uint64(Y+bb)>>(uint(Y)%64)))
ap= *_i32(a,uint32(b)+28)
if ap==0{goto v
}
w:aq= *_i32(a,uint32(b)+32)
if aq!=0{goto c
}
O=Fn25953(m,L)
a=m.M
*_i32(a,uint32(b)+32)=O
if O==0{goto f
}
*_i32(a,uint32(b)+44)=s
c:i=0
if n&2==i{c=i
goto a
}
*_i32(a,uint32(b)+60)=1
ar= *_i32(a,uint32(b)+52)
if ar!=0{c=i
goto a
}
P=Fn25953(m,D)
a=m.M
*_i32(a,uint32(b)+52)=P
if P==0{goto x
}
*_i32(a,uint32(b)+56)=h
c=i
a:m.G0=e+16
if c!=0{t=c
goto k
}
Q=Fn25986(m,l0,b)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
if Q!=0{t=Q
goto k
}
at= *_i32(a,uint32(l1)+12)
if at==0{goto y
}
au= *_i32(a,uint32(l1)+48)
if au!=0{goto z
}
A: *_i32(a,uint32(l1)+48)=0
w=0
*_i64(a,uint32(l1)+40)=w
*_i64(a,uint32(l1)+32)=w
*_i64(a,uint32(l1)+24)=w
y:ay= *_i32(a,uint32(l1)+60)
if ay!=0{goto B
}
C: *_i32(a,uint32(l1)+60)=0
*_i64(a,uint32(l1)+52)=0
aA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=aA
aB= *_i32(a,uint32(l1)+12)
if aB==0{goto D
}
aC= *_i32(a,uint32(l1)+48)
if aC!=0{goto E
}
F: *_i32(a,uint32(l1)+48)=0
x=0
*_i64(a,uint32(l1)+40)=x
*_i64(a,uint32(l1)+32)=x
*_i64(a,uint32(l1)+24)=x
D:aG= *_i32(a,uint32(l1)+60)
if aG!=0{goto G
}
H: *_i32(a,uint32(l1)+60)=0
*_i64(a,uint32(l1)+52)=0
aI= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+24)=aI
aJ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+36)=aJ
aK= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=aK
aL= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+40)=aL
aM= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+32)=aM
aN= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+44)=aN
y=0
*_i64(a,uint32(b)+40)=y
*_i64(a,uint32(b)+32)=y
*_i64(a,uint32(b)+24)=y
aO= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+48)=aO
aP= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=aP
*_i32(a,uint32(b)+48)=0
bc= *_i64(a,uint32(b)+52)
*_i64(a,uint32(l1)+52)=bc
aQ= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=aQ
*_i64(a,uint32(b)+52)=0
*_i32(a,uint32(b)+60)=0
t=0
k:aR=m.G0
aS=m.G4
if aR-aS<65536{goto I
}
aT=m.G0
m.G0=aT-32
j= *_i32(a,uint32(b)+160)
if j!=0{goto J
}
K:aU= *_i32(a,uint32(b)+12)
if aU!=0{goto L
}
M:aZ= *_i32(a,uint32(b)+60)
if aZ!=0{goto N
}
O:S=0
*_i32(a,uint32(b)+60)=S
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
a1= *_i32(a,uint32(b)+156)
if a1!=0{goto P
}
Q:a4= *_i32(a,uint32(b)+152)
Fn38023(m,a4)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
a5=m.G0
m.G0=a5+32
v=t
goto h
o:v=26
goto h
p:n=255
goto q
f:c=26
goto a
i: *_i32(a,uint32(I))=1
J=H
goto s
j: *_i32(a,uint32(e)+12)=1
H=G
I=e+8
goto i
r:G=0
goto j
t:K=Fn25953(m,D)
a=m.M
*_i32(a,uint32(b)+24)=K
if K==0{goto f
}
*_i32(a,uint32(b)+36)=h
goto u
v:N=Fn25953(m,L)
a=m.M
*_i32(a,uint32(b)+28)=N
if N==0{goto f
}
*_i32(a,uint32(b)+40)=s
goto w
x:c=26
goto a
d:return 0
z:av= *_i32(a,uint32(l1)+24)
Fn38023(m,av)
a=m.M
aw= *_i32(a,uint32(l1)+28)
Fn38023(m,aw)
a=m.M
ax= *_i32(a,uint32(l1)+32)
Fn38023(m,ax)
a=m.M
goto A
B:az= *_i32(a,uint32(l1)+52)
Fn38023(m,az)
a=m.M
goto C
E:aD= *_i32(a,uint32(l1)+24)
Fn38023(m,aD)
a=m.M
aE= *_i32(a,uint32(l1)+28)
Fn38023(m,aE)
a=m.M
aF= *_i32(a,uint32(l1)+32)
Fn38023(m,aF)
a=m.M
goto F
G:aH= *_i32(a,uint32(l1)+52)
Fn38023(m,aH)
a=m.M
goto H
I:base.Wasm_trap_unreachable()
for{}
J:R= *_i32(a,uint32(j))
if R!=0{goto R
}
S:Fn25955(m,j+144)
a=m.M
Fn38023(m,j)
a=m.M
goto K
R:Fn25935(m,R)
a=m.M
goto S
L:aV= *_i32(a,uint32(b)+48)
if aV!=0{goto T
}
U: *_i32(a,uint32(b)+48)=0
z=0
*_i64(a,uint32(b)+40)=z
*_i64(a,uint32(b)+32)=z
*_i64(a,uint32(b)+24)=z
goto M
T:aW= *_i32(a,uint32(b)+24)
Fn38023(m,aW)
a=m.M
aX= *_i32(a,uint32(b)+28)
Fn38023(m,aX)
a=m.M
aY= *_i32(a,uint32(b)+32)
Fn38023(m,aY)
a=m.M
goto U
N:a0= *_i32(a,uint32(b)+52)
Fn38023(m,a0)
a=m.M
goto O
P:u=20
T=S
V:a2= *_i32(a,uint32(b)+152)
Fn25955(m,a2+u)
a=m.M
U=T+1
a3= *_i32(a,uint32(b)+156)
if uint32(U)<uint32(a3){u=u+28
T=U
goto V
}
goto Q
n:W=Fn25987(m,l0,2,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto d
}
if W!=0{g=W
goto b
}
goto g
goto g
}
func Fn26008(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,v,b,w,k,x,c,d,e,l,y,n,h,o,f,g int32
var p,z,A,q,i,r,s,t,B,C,D,u int32
j=16
v=m.G0
b=v-j
m.G0=b
w= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+8)
c=x
d=j
e=w
l=0
a:if c==0{goto b
}
h=e
c:o=8-c
if uint32(d)<uint32(o){goto d
}
f=o
e:g=f+c
*_i32(a,uint32(l0)+8)=g
p= -1
z= *_i32(a,uint32(k))
A=int32(*_u8(a,uint32(z+h-1)))
q=8
i=d-f
if g==q{goto f
}
s=g
g:t=int32(int64(int32(int64(p<<(uint(f)%32))^int64(p))&int32(uint32(A)>>(uint(q-g)%32))<<(uint(i)%32))|int64(l))
if i!=0{c=s
d=i
e=h
l=t
goto a
}
*_u16(a,uint32(l1))=uint16(t)
u=1
h:m.G0=b+16
return u
i:B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=C
Fn25952(m,B,9334695,b)
a=m.M
D=m.ExcPending
if D!=0{goto j
}
u=0
goto h
b:y= *_i32(a,uint32(k)+4)
if y==e{goto i
}
n=e+1
*_i32(a,uint32(l0)+4)=n
h=n
goto c
d:f=d
goto e
f:r=0
*_i32(a,uint32(l0)+8)=r
s=r
goto g
j:return 0
}
func Fn26062(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,o,b,f,c,d,g,r,e,s,h,t,i,u,j,k int32
var l,v,w,x,y,z,A,p,B,C,D,E,F,G,H,I int32
var J,K,q int32
n=0
o=l4>>1
if n<o{b=l2
f=n
for{c=f+(l0+l1)
d=1
g=c+d
r=int32(*_u8(a,uint32(g)))
e=l0+f
s=int32(*_u8(a,uint32(e)))
h=9
t=int32(*_u8(a,uint32(c)))
i=e+d
u=int32(*_u8(a,uint32(i)))
j=3
k=8
l=4
v=int32(uint32(r+s*h+(t+u)*j+k)>>(uint(l)%32))
*_u8(a,uint32(b))=uint8(v)
w=int32(*_u8(a,uint32(c)))
x=int32(*_u8(a,uint32(i)))
y=int32(*_u8(a,uint32(g)))
z=int32(*_u8(a,uint32(e)))
A=int32(uint32(w+x*h+(y+z)*j+k)>>(uint(l)%32))
*_u8(a,uint32(b+d))=uint8(A)
p=b+l3
B=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(c)))
D=int32(*_u8(a,uint32(g)))
E=int32(*_u8(a,uint32(e)))
F=int32(uint32(B+C*h+(D+E)*j+k)>>(uint(l)%32))
*_u8(a,uint32(p))=uint8(F)
G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(g)))
I=int32(*_u8(a,uint32(c)))
J=int32(*_u8(a,uint32(i)))
K=int32(uint32(G+H*h+(I+J)*j+k)>>(uint(l)%32))
*_u8(a,uint32(p+d))=uint8(K)
q=f+d
if o!=q{b=b+2
f=q
continue
}
break
break
}
}else{}
return
}
func Fn26064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,n,b,c,o,d,g,h,r,s,i,t,e,u,j,k int32
var f,v,w,x,y,z,A,p,B,C,D,E,F,G,H,I int32
var J,K,q int32
l=l4>>1
if 0<l{n=1
b=l0
c=l2
o=l
for{d=b+l1<<(uint(n)%32)
g=2
h=d+g
r=int32(*_u16(a,uint32(h)))
s=int32(*_u16(a,uint32(b)))
i=9
t=int32(*_u16(a,uint32(d)))
e=b+g
u=int32(*_u16(a,uint32(e)))
j=3
k=8
f=4
v=int32(uint32(r+s*i+(t+u)*j+k)>>(uint(f)%32))
*_u16(a,uint32(c))=uint16(v)
w=int32(*_u16(a,uint32(d)))
x=int32(*_u16(a,uint32(e)))
y=int32(*_u16(a,uint32(h)))
z=int32(*_u16(a,uint32(b)))
A=int32(uint32(w+x*i+(y+z)*j+k)>>(uint(f)%32))
*_u16(a,uint32(c+g))=uint16(A)
p=c+l3<<(uint(n)%32)
B=int32(*_u16(a,uint32(e)))
C=int32(*_u16(a,uint32(d)))
D=int32(*_u16(a,uint32(h)))
E=int32(*_u16(a,uint32(b)))
F=int32(uint32(B+C*i+(D+E)*j+k)>>(uint(f)%32))
*_u16(a,uint32(p))=uint16(F)
G=int32(*_u16(a,uint32(b)))
H=int32(*_u16(a,uint32(h)))
I=int32(*_u16(a,uint32(d)))
J=int32(*_u16(a,uint32(e)))
K=int32(uint32(G+H*i+(I+J)*j+k)>>(uint(f)%32))
*_u16(a,uint32(p+g))=uint16(K)
q=o-1
if q!=0{b=e
c=c+f
o=q
continue
}
break
break
}
}else{}
return
}
func Fn26067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,n,o,p,b,c,q,r,s,t,u,v,w,e,x,f int32
var g,y,z,A,d,h,B,i,C,D,E,F,j,k,G int32
if l2<2{j=l0
k=l1
goto a
}
l=l2-2
n=1
o=int32(uint32(l)>>(uint(n)%32))+n
p=o&3
if 6<=uint32(l){goto b
}
z=l0
A=l1
c:d=z
h=A
B=p
d:i=1
C=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(d+i))=uint8(C)
*_u8(a,uint32(d))=uint8(C)
D=d+2
E=h+i
F=B-i
if F!=0{d=D
h=E
B=F
goto d
}
j=D
k=E
a:if l2&1!=0{goto e
}
f:return
b:b=l0
c=l1
q=o& -4
g:r=1
s=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b+r))=uint8(s)
*_u8(a,uint32(b))=uint8(s)
t=3
u=int32(*_u8(a,uint32(c+r)))
*_u8(a,uint32(b+t))=uint8(u)
v=2
*_u8(a,uint32(b+v))=uint8(u)
w=int32(*_u8(a,uint32(c+v)))
*_u8(a,uint32(b+5))=uint8(w)
e=4
*_u8(a,uint32(b+e))=uint8(w)
x=int32(*_u8(a,uint32(c+t)))
*_u8(a,uint32(b+7))=uint8(x)
*_u8(a,uint32(b+6))=uint8(x)
f=b+8
g=c+e
y=q-e
if y!=0{b=f
c=g
q=y
goto g
}
if p==0{j=f
k=g
goto a
}
z=f
A=g
goto c
e:G=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(j))=uint8(G)
goto f
}
func Fn26068(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,n,o,b,c,p,q,r,s,t,e,u,v,w,f int32
var g,x,y,z,d,h,A,B,C,D,E,F,i,j,G int32
if l2<2{i=l0
j=l1
goto a
}
k=l2-2
l=1
n=int32(uint32(k)>>(uint(l)%32))+l
o=n&3
if 6<=uint32(k){goto b
}
y=l0
z=l1
c:d=y
h=z
A=o
d:B=2
C=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(d+B))=uint16(C)
*_u16(a,uint32(d))=uint16(C)
D=d+4
E=h+B
F=A-1
if F!=0{d=D
h=E
A=F
goto d
}
i=D
j=E
a:if l2&1!=0{goto e
}
f:return
b:b=l0
c=l1
p=n& -4
g:q=2
r=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+q))=uint16(r)
*_u16(a,uint32(b))=uint16(r)
s=6
t=int32(*_u16(a,uint32(c+q)))
*_u16(a,uint32(b+s))=uint16(t)
e=4
*_u16(a,uint32(b+e))=uint16(t)
u=int32(*_u16(a,uint32(c+e)))
*_u16(a,uint32(b+10))=uint16(u)
v=8
*_u16(a,uint32(b+v))=uint16(u)
w=int32(*_u16(a,uint32(c+s)))
*_u16(a,uint32(b+14))=uint16(w)
*_u16(a,uint32(b+12))=uint16(w)
f=b+16
g=c+v
x=p-e
if x!=0{b=f
c=g
p=x
goto g
}
if o==0{i=f
j=g
goto a
}
y=f
z=g
goto c
e:G=int32(*_u16(a,uint32(j)))
*_u16(a,uint32(i))=uint16(G)
goto f
}
func Fn26137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var q,r,i,j,s,k,l,n,t,b,c,d,e,u,v,o int32
var p,w,f,g,h,x,y int32
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+32)
i=q+r*l3+l1
j= *_i32(a,uint32(l5)+40)
s=int32(*_u8(a,uint32(l0)+140))
if s&8!=0{k=1
l=(l2-l1)<<(uint(k)%32)
if l3<l4{n=l4
}else{n=l3
}
t= *_i32(a,uint32(l5)+32)
b=(j+t*l7+l6)<<1
c=n-l3
d=i<<(uint(k)%32)
for{if c==0{break
}
if l!=0{base.MemoryCopy(m,b,d,l)
}else{}
e=1
u= *_i32(a,uint32(l5)+32)
v= *_i32(a,uint32(l0)+32)
b=b+u<<(uint(e)%32)
c=c-e
d=d+v<<(uint(e)%32)
continue
break
}
}else{o=l2-l1
if l3<l4{p=l4
}else{p=l3
}
w= *_i32(a,uint32(l5)+32)
f=j+w*l7+l6
g=p-l3
h=i
for{if g==0{break
}
if o!=0{base.MemoryCopy(m,f,h,o)
}else{}
x= *_i32(a,uint32(l5)+32)
y= *_i32(a,uint32(l0)+32)
f=f+x
g=g-1
h=h+y
continue
break
}
}
return
}
func Fn26139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var q,r,i,j,s,k,l,n,t,b,c,d,e,u,v,o int32
var p,w,f,g,h,x,y int32
q= *_i32(a,uint32(l0)+44)
r= *_i32(a,uint32(l0)+36)
i=q+r*l3+l1
j= *_i32(a,uint32(l5)+44)
s=int32(*_u8(a,uint32(l0)+140))
if s&8!=0{k=1
l=(l2-l1)<<(uint(k)%32)
if l3<l4{n=l4
}else{n=l3
}
t= *_i32(a,uint32(l5)+36)
b=(j+t*l7+l6)<<1
c=n-l3
d=i<<(uint(k)%32)
for{if c==0{break
}
if l!=0{base.MemoryCopy(m,b,d,l)
}else{}
e=1
u= *_i32(a,uint32(l5)+36)
v= *_i32(a,uint32(l0)+36)
b=b+u<<(uint(e)%32)
c=c-e
d=d+v<<(uint(e)%32)
continue
break
}
}else{o=l2-l1
if l3<l4{p=l4
}else{p=l3
}
w= *_i32(a,uint32(l5)+36)
f=j+w*l7+l6
g=p-l3
h=i
for{if g==0{break
}
if o!=0{base.MemoryCopy(m,f,h,o)
}else{}
x= *_i32(a,uint32(l5)+36)
y= *_i32(a,uint32(l0)+36)
f=f+x
g=g-1
h=h+y
continue
break
}
}
return
}
func Fn26141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var q,r,i,j,s,k,l,n,t,b,c,d,e,u,v,o int32
var p,w,f,g,h,x,y int32
q= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(l0)+36)
i=q+r*l3+l1
j= *_i32(a,uint32(l5)+48)
s=int32(*_u8(a,uint32(l0)+140))
if s&8!=0{k=1
l=(l2-l1)<<(uint(k)%32)
if l3<l4{n=l4
}else{n=l3
}
t= *_i32(a,uint32(l5)+36)
b=(j+t*l7+l6)<<1
c=n-l3
d=i<<(uint(k)%32)
for{if c==0{break
}
if l!=0{base.MemoryCopy(m,b,d,l)
}else{}
e=1
u= *_i32(a,uint32(l5)+36)
v= *_i32(a,uint32(l0)+36)
b=b+u<<(uint(e)%32)
c=c-e
d=d+v<<(uint(e)%32)
continue
break
}
}else{o=l2-l1
if l3<l4{p=l4
}else{p=l3
}
w= *_i32(a,uint32(l5)+36)
f=j+w*l7+l6
g=p-l3
h=i
for{if g==0{break
}
if o!=0{base.MemoryCopy(m,f,h,o)
}else{}
x= *_i32(a,uint32(l5)+36)
y= *_i32(a,uint32(l0)+36)
f=f+x
g=g-1
h=h+y
continue
break
}
}
return
}
func Fn27063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var n,e,o,b,p,q,r,f,g,s,h,i,t,u,c,j int32
var k,l,v,d,w,x int32
n=l2
e=l3
o=m.G0
b=o-32
m.G0=b
if l6==0{goto b
}
*_i32(a,uint32(b)+28)=l6
*_u8(a,uint32(b)+9)=uint8(e)
*_u8(a,uint32(b)+8)=uint8(n)
p= *_i32(a,uint32(l0)+uint32(_consts[164]))
*_i32(a,uint32(b)+16)=p
q= *_i32(a,uint32(l0)+uint32(_consts[165]))
r= *_i32(a,uint32(q)+140)
f=1
g=int32(uint32(r)>>3)&f
*_i32(a,uint32(b)+20)=g
s= *_i32(a,uint32(l0)+4048)
h= *_i32(a,uint32(s))
i=int32(*_u16(a,uint32(h)+155))
t= *_i32(a,uint32(l0+i&7<<2)+uint32(_consts[166]))
*_i32(a,uint32(b)+12)=t
if i&128==0{goto c
}
c=f
d:j=int32(1)<<(uint(e)%32)
if j&399376!=0{d=0
goto a
}
if j&99848!=0{d=c
goto a
}
if c!=0{goto e
}
k=2
f:if l7!=0{d=k
goto a
}
l=1
v=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(e)%32))&l|c<<(uint(l)%32))+uint32(_consts[167])))
d=v
a: *_u8(a,uint32(b)+24)=uint8(d)
if g!=0{goto g
}
Fn27062(m,l1,l4,l5,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto h
}
b:m.G0=b+32
return
c:u=int32(*_i8(a,uint32(h)+16))
c=base.B2i32(0<u)
goto d
e:k=1
goto f
g:Fn27061(m,l1,l4,l5,b+8)
a=m.M
w=m.ExcPending
if w==0{goto b
}
h:return
}
func Fn27184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,O,P,aG,Q,s,R,S,d,t,e,T,U,aH,aI,b int32
var aJ,u,V,W,f,v,g,X,Y,aK,aL,Z,aa,h,w,c int32
var x,y,z,ab,ac,aM,A,B,ad,ae,i,C,j,af,ag,aN int32
var aO,ah,ai,aP,aj,D,ak,al,k,E,l,am,an,aQ,aR,ao int32
var F,ap,n,aq,aS,G,ar,as,o,H,p,at,au,aT,aU,av int32
var I,aw,aV,J,K,ax,ay,q,L,r,az,aA,aW,aX,aB,aC int32
var aD,aE,aF int32
N=0
O=l1+54
P=Fn27039(m,l0+8,O,2)
a=m.M
aG=int32(*_u8(a,uint32(l0)+32))
if aG!=0{Q=4
s=l1+58
R=int32(*_u16(a,uint32(s)))
S=int32(uint32(R)>>(uint(Q)%32))+Q
d=O
t=0
for{e=int32(*_u16(a,uint32(d)))
if t<base.I32_extend8_s(P){T=e+(32768-e)>>(uint(S)%32)
}else{T=e-int32(uint32(e)>>(uint(S)%32))
}
*_u16(a,uint32(d))=uint16(T)
U=t+1
if 1!=U{d=d+2
t=U
continue
}
break
break
}
aH=int32(*_u16(a,uint32(s)))
aI=aH+base.B2i32(uint32(R)<32)
*_u16(a,uint32(s))=uint16(aI)
}else{}
b=Fn27039(m,l0+8,l1,11)
a=m.M
aJ=int32(*_u8(a,uint32(l0)+32))
if aJ!=0{u=l1+22
V=int32(*_u16(a,uint32(u)))
W=int32(uint32(V)>>4)+5
f=l1
v=0
for{g=int32(*_u16(a,uint32(f)))
if v<base.I32_extend8_s(b){X=g+(32768-g)>>(uint(W)%32)
}else{X=g-int32(uint32(g)>>(uint(W)%32))
}
*_u16(a,uint32(f))=uint16(X)
Y=v+1
if 10!=Y{f=f+2
v=Y
continue
}
break
break
}
aK=int32(*_u16(a,uint32(u)))
aL=aK+base.B2i32(uint32(V)<32)
*_u16(a,uint32(u))=uint16(aL)
}else{}
if b!=0{Z=0
if Z<b{aa=b
}else{aa=Z
}
w=N
x=l1+78
z=N
h=w
c=x
y=z
for{if h==aa{break
}
ac=Fn27039(m,l0+8,c,2)
a=m.M
aM=int32(*_u8(a,uint32(l0)+32))
if aM!=0{A=4
B=c+A
ad=int32(*_u16(a,uint32(B)))
ae=int32(uint32(ad)>>(uint(A)%32))+A
i=c
C=0
for{j=int32(*_u16(a,uint32(i)))
if C<base.I32_extend8_s(ac){af=j+(32768-j)>>(uint(ae)%32)
}else{af=j-int32(uint32(j)>>(uint(ae)%32))
}
*_u16(a,uint32(i))=uint16(af)
ag=C+1
if 1!=ag{i=i+2
C=ag
continue
}
break
break
}
aN=int32(*_u16(a,uint32(B)))
aO=aN+base.B2i32(uint32(ad)<32)
*_u16(a,uint32(B))=uint16(aO)
}else{}
w=h+1
x=c+6
z=int32(int64(ac<<(uint(h)%32))|int64(y))
h=w
c=x
y=z
continue
break
}
ab=2
ao=int32(int64(ab<<(uint(b+ab)%32))|int64(int32(1)))
F=y
}else{ah=l1+72
ai=Fn27039(m,l0+8,ah,2)
a=m.M
aP=int32(*_u8(a,uint32(l0)+32))
if aP!=0{aj=4
D=l1+76
ak=int32(*_u16(a,uint32(D)))
al=int32(uint32(ak)>>(uint(aj)%32))+aj
k=ah
E=0
for{l=int32(*_u16(a,uint32(k)))
if E<base.I32_extend8_s(ai){am=l+(32768-l)>>(uint(al)%32)
}else{am=l-int32(uint32(l)>>(uint(al)%32))
}
*_u16(a,uint32(k))=uint16(am)
an=E+1
if 1!=an{k=k+2
E=an
continue
}
break
break
}
aQ=int32(*_u16(a,uint32(D)))
aR=aQ+base.B2i32(uint32(ak)<32)
*_u16(a,uint32(D))=uint16(aR)
}else{}
ao=1
F=ai
}
ap=0
if l2==ap{aC=1
aD=6
}else{if b!=0{n=l1+44
}else{n=l1+F*10+24
}
aq=Fn27039(m,l0+8,n,4)
a=m.M
aS=int32(*_u8(a,uint32(l0)+32))
if aS!=0{G=n+8
ar=int32(*_u16(a,uint32(G)))
as=int32(uint32(ar)>>4)+5
o=n
H=0
for{p=int32(*_u16(a,uint32(o)))
if H<base.I32_extend8_s(aq){at=p+(32768-p)>>(uint(as)%32)
}else{at=p-int32(uint32(p)>>(uint(as)%32))
}
*_u16(a,uint32(o))=uint16(at)
au=H+1
if 3!=au{o=o+2
H=au
continue
}
break
break
}
aT=int32(*_u16(a,uint32(G)))
aU=aT+base.B2i32(uint32(ar)<32)
*_u16(a,uint32(G))=uint16(aU)
}else{}
if l3!=0{if b!=0{av=66
}else{av=60
}
I=l1+av
aw=Fn27039(m,l0+8,I,2)
a=m.M
aV=int32(*_u8(a,uint32(l0)+32))
if aV!=0{J=4
K=I+J
ax=int32(*_u16(a,uint32(K)))
ay=int32(uint32(ax)>>(uint(J)%32))+J
q=I
L=0
for{r=int32(*_u16(a,uint32(q)))
if L<base.I32_extend8_s(aw){az=r+(32768-r)>>(uint(ay)%32)
}else{az=r-int32(uint32(r)>>(uint(ay)%32))
}
*_u16(a,uint32(q))=uint16(az)
aA=L+1
if 1!=aA{q=q+2
L=aA
continue
}
break
break
}
aW=int32(*_u16(a,uint32(K)))
aX=aW+base.B2i32(uint32(ax)<32)
*_u16(a,uint32(K))=uint16(aX)
}else{}
aB=aw
}else{aB=1
}
aC=aB
aD=aq<<1
}
aE=ao+(aD|(aC|F<<3))
if P!=0{aF=ap-aE
}else{aF=aE
}
return aF
}
func Fn27228(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,p,e,f,d,q,r,s,g,t,u,v,h,i int32
var k,l,j,w,x,y,c int32
_,_=u,x
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l0)+8)
if l2!=0{goto c
}
d:e=l1
f=o
d=0
e:q=int32(*_u8(a,uint32(f)))
if q==0{c=d
goto a
}
r=Fn37981(m,f,b+28,10)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if d==64{goto f
}
h= *_i32(a,uint32(b)+28)
i=int32(*_u8(a,uint32(h)))
if i!=0{goto g
}
l=h
h: *_i32(a,uint32(e))=r
e=e+4
f=l
d=d+1
goto e
c:p=0
*_u8(a,uint32(l2))=uint8(p)
goto d
a:m.G0=b+32
return c
i:j=0
if l2==j{c=j
goto a
}
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+20)=base.I32_extend8_s(i)
*_i32(a,uint32(b)+16)=w
x=Fn37958(m,l2,200,9828170,b+16)
a=m.M
y=m.ExcPending
if y==0{c=j
goto a
}
b:return 0
f:g=0
if l2==g{c=g
goto a
}
t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=64
*_i32(a,uint32(b))=t
u=Fn37958(m,l2,200,9731580,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=g
goto a
g:if i!=44{goto i
}
k=h+1
*_i32(a,uint32(b)+28)=k
l=k
goto h
}
func Fn27453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var c,d,l,n,o,e,f,b,y,p,q,g,h,r,i,s int32
var j,z,t,k,u,A,v,w,B,C,x int32
c=0
d=l1<<1
l=base.B2i32(d==c)
if l==c{base.MemoryFill(m,l4,int32(0),d)
}else{}
if l==0{base.MemoryFill(m,l5,int32(0),d)
}else{}
n=0
if n<l1{o=l1
}else{o=n
}
e=l8
f= -1
b=c
for{if b==o{break
}
p=int32(*_i16(a,uint32(e)))
q=1
g=p<<(uint(q)%32)
h=int32(*_i16(a,uint32(l0+g)))
r=15
i=h>>(uint(r)%32)
s= -32768
j=base.B2i32(p!=0)<<(uint(q)%32)
z=int32(*_i16(a,uint32(l2+j)))
t=z+int32(uint32(h&32768)>>(uint(r)%32))+(h^i)
if t<=s{k=s
}else{k=t
}
if 32767<=k{u=32767
}else{u=k
}
A=int32(*_i16(a,uint32(l3+j)))
v=u*A>>16
w=i^v-i
*_u16(a,uint32(l4+g))=uint16(w)
B=int32(*_u16(a,uint32(l6+j)))
C=w*B
*_u16(a,uint32(g+l5))=uint16(C)
if v!=0{x=b
}else{x=f
}
e=e+2
f=x
b=b+1
continue
break
}
y=f+1
*_u16(a,uint32(l7))=uint16(y)
return
}
func Fn27590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,p,g,q,h,r,c,d,i,s,j,t,u,v int32
var w,k,x,y,z,l,n,o int32
e=0
b=int32(*_u8(a,uint32(l1)+uint32(_consts[168])))
f=b<<2
p=int32(*_u8(a,uint32(l0)+32))
g=int32(*_u8(a,uint32(p)+uint32(_consts[168])))
q=base.I32_div_u_s(b,g)
h=q*160
r=int32(*_u8(a,uint32(l1)+uint32(_consts[169])))
c=e
d=e
for{if c!=r{i=c+l2
s= *_i32(a,uint32(l0)+44)
j=i*s+l3
t= *_i32(a,uint32(l0)+28)
u=int32(*_u8(a,uint32(l0)+32))
if f!=0{v= *_i32(a,uint32(l0)+36)
base.MemoryFill(m,v+j<<2,int32(0),f)
}else{}
if b!=0{w= *_i32(a,uint32(l0)+48)
base.MemoryFill(m,w+j,int32(0),b)
}else{}
if d!=0{}else{k=int32(*_u8(a,uint32(u)+uint32(_consts[168])))
x=base.I32_div_s(l3,k)
y=base.I32_div_s(i,k)
if h==0{}else{z= *_i32(a,uint32(l0)+20)
l=160
base.MemoryFill(m,z+y*t*l+x*l,int32(0),h)
}
}
n=d+1
if n!=g{o=n
}else{o=0
}
c=c+1
d=o
continue
}
break
break
}
return
}
func Fn29157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,C,b,D,i,j,k,l,n,o,p,c,d,e,f,q int32
var r,E,F,G,s,t,u,H,I,J,v,w,x,y,z,K int32
var L,A,B,g int32
h=0
C=m.G0
b=C-32
m.G0=b
if l1<2{g=1
}else{D=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
if D==1{i= *_i32(a,uint32(l0)+uint32(_consts[171]))
j=0
if j<i{k=i
}else{k=j
}
l= *_i32(a,uint32(l0)+uint32(_consts[172]))
n=0
if n<l{o=l
}else{o=n
}
p=l0+243744
c=h
d=h
for{if d!=k{e=0
f=c
for{if e==o{break
}
q=b+8
Fn26144(m,q,p,d)
a=m.M
Fn26145(m,q,p,e)
a=m.M
r=b+8
E= *_i32(a,uint32(r)+4)
F= *_i32(a,uint32(r))
G= *_i32(a,uint32(l0)+uint32(_consts[173]))
s= *_i32(a,uint32(G)+36)
t=int32(int64(E+(F^-1))+int64(int32(1)<<(uint(s)%32)))>>(uint(s)%32)
u=b+8
H= *_i32(a,uint32(u)+12)
I= *_i32(a,uint32(u)+8)
J= *_i32(a,uint32(l0)+uint32(_consts[173]))
v= *_i32(a,uint32(J)+36)
w=1
x=(int32(int64(H+(I^-1))+int64(int32(1)<<(uint(v)%32)))>>(uint(v)%32)+w)>>(uint(w)%32)
if x<t{y=x
}else{y=t
}
e=e+1
f=f+y
continue
break
}
c=f
d=d+1
continue
}
break
break
}
if l1<c{z=l1
}else{z=c
}
g=z
}else{K= *_i32(a,uint32(l0)+uint32(_consts[171]))
L= *_i32(a,uint32(l0)+uint32(_consts[172]))
A=K*L
if l1<A{B=l1
}else{B=A
}
g=B
}
}
m.G0=b+32
return g
}
func Fn29174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,b,c,j,k,l,n,e,o,d,p,q,r,s,t,u int32
var v,f,w,g,x,y,z,h int32
_,_=p,x
i=m.G0
b=i-16
m.G0=b
c=l2-3
if l0!=0{goto d
}
s= *_i32(a,uint32(l3))
t= *_i32(a,uint32(l3)+16)
u= *_i32(a,uint32(l4))
v= *_i32(a,uint32(l4)+16)
f=c&255
if uint32(f)<=2{goto e
}
g=18728
f:x=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,s,t,u,v,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *_i32(a,uint32(b)+12)
h=z
g:m.G0=b+16
return h
d:j= *_i32(a,uint32(l3))
k= *_i32(a,uint32(l3)+16)
l= *_i32(a,uint32(l4))
n= *_i32(a,uint32(l4)+16)
switch l1-10{case 0:goto h
default:case 2:goto i
}
if 3<=uint32(c&255){d=18725
goto a
}
e=25382624
c:o= *_i32(a,uint32(e+c&255<<2))
d=o
a:p=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,j,k,l,n,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(b)+8)
h=r
goto g
i:if 2<uint32(c&255){d=18727
goto a
}
e=25382648
goto c
h:if 3<=uint32(c&255){d=18726
goto a
}
e=25382636
goto c
b:return 0
e:w= *_i32(a,uint32(f<<2)+uint32(_consts[174]))
g=w
goto f
}
func Fn29327(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32,l21 int32,l22 int32,l23 int32,l24 int32)int32{b:=m.M
var j,a,f,c,d,e,g,h,k,l,n,o,i int32
j=m.G0
a=j-32
m.G0=a
f=1
c=l7
d=l7<<(uint(f)%32)
e=l8
b:if 0<l9{goto c
}
g=base.B2i32(l8<c)
d:if g!=1{goto a
}
h=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=h
*(*uint8)(unsafe.Add(b,uint32(a)+11))=uint8(h)
if d!=0{goto e
}
f:Fn29329(m,l0,l1,l2,l3,l4,l5,a+16,c,l12,l13,l10,l14,l15,l16,l17,l18,l19,l20,l21,l22,l23,a+12,a+11,l24)
b=m.M
k=m.ExcPending
if k!=0{goto g
}
*(*int32)(unsafe.Add(b,uint32(l11)))=c
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+11)))
if l==0{goto h
}
*(*int32)(unsafe.Add(b,uint32(l11)))=l8
a:m.G0=a+32
return e
c:g=base.B2i32(c<l8)
goto d
e:base.MemoryCopy(m,a+16,l6,d)
goto f
g:return 0
h:n= *(*int32)(unsafe.Add(b,uint32(a)+12))
if n==0{goto i
}
i=c
j:c=c+l9
d=d+l9<<(uint(f)%32)
e=i
goto b
i:o= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[175])))
if o==2{goto a
}
i=e
goto j
}
func Fn29452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,b,k,d,f,c,s,l,t,u,g,v,n,o,w int32
var p,q,e,h,r,x int32
i= *_i32(a,uint32(l2))
if i==1{*_i32(a,uint32(l2))=0
}else{j=1
b= *_i32(a,uint32(l3))
if b!=i-j{k=l0
}else{k=0
}
if b!=0{d=k
}else{d=1
}
if d==2{f=2
}else{f=j
}
c=l1+b*56
switch d-1{case 0:l=b+1
t= *_i32(a,uint32(c))
*_i32(a,uint32(l1+l*56))=t
g=l
case 1:u= *_i32(a,uint32(c+60))
*_i32(a,uint32(c-52))=u
g=b
default:s= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c-52))=s
g=b
}
*_i32(a,uint32(l3))=g
v= *_i32(a,uint32(l2))
n=v-f
*_i32(a,uint32(l2))=n
o=56
w= *_i32(a,uint32(l3))
p=w-base.B2i32(d==1)
q=n
e=l1+p*o
h=p
for{if q<=h{break
}
r=56
base.MemoryCopy(m,e,e+f*o,r)
x= *_i32(a,uint32(l2))
q=x
e=e+r
h=h+1
continue
break
}
}
return
}
func Fn29477(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var e,r,f,s,b,g,d,h,t,c,u,i,v,j,k,l int32
var n,w,o,p,x,q,y,z,A,B,C,D int32
var E int64
e=0
r=m.G0
f=r-4704
m.G0=f
s= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(b)+216)
d= *_i32(a,uint32(b)+uint32(_consts[176]))
h=int32(*_u8(a,uint32(d)+76))
t= *_i32(a,uint32(d)+72)
c= *_i32(a,uint32(l0)+16)
if e<c{u= *_i32(a,uint32(d)+100)
i=0
v= *_i32(a,uint32(d)+96)
j=base.B2i32(v!=i)
k=base.B2i32(u!=i)
}else{j=e
k=e
}
l=2
n=c<<(uint(l)%32)
w= *_i32(a,uint32(g+n+1268))
o=0
p=base.B2i32(o<c)<<(uint(l)%32)
x= *_i32(a,uint32(g+p)+1260)
q= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(q+n+40))
z= *_i32(a,uint32(p+q)+32)
A= *_i32(a,uint32(b)+uint32(_consts[177]))
B= *_i32(a,uint32(b)+44)
Fn26193(m,l1,l2,b+c*44+13880,f,s,j,k,h,t,w,x,y,z,A,o,B)
a=m.M
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+4)
E=Fn29472(m,l1,C,D,c,h)
a=m.M
m.G0=f+4704
return E
}
func Fn29561(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,j,k,l,n,o,p int32
var b,e,f,g,q,r,h,i int64
c= *_i32(a,uint32(l0))
if c!=2147483647{goto b
}
c:j=0
*_u8(a,uint32(l0)+32)=uint8(j)
b=9223372036854775807
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=2147483647
return
d:e=2147483647
f=base.I64_extend_i32_s(d)+base.I64_extend_i32_s(c)
if e<=f{goto e
}
g=f
f: *_u32(a,uint32(l0))=uint32(g)
k= *_i32(a,uint32(l0)+4)
if k==0{goto g
}
h:q= *_i64(a,uint32(l0)+8)
r= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=q+r
h= *_i64(a,uint32(l0)+24)
if h==9223372036854775807{goto a
}
i= *_i64(a,uint32(l1)+24)
if i==9223372036854775807{goto a
}
*_i64(a,uint32(l0)+24)=h+i
a:n=int32(*_u8(a,uint32(l0)+32))
o=int32(*_u8(a,uint32(l1)+32))
p=n&o
*_u8(a,uint32(l0)+32)=uint8(p)
return
b:d= *_i32(a,uint32(l1))
if d!=2147483647{goto d
}
goto c
e:g=e
goto f
g:l= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=l
goto h
}
func Fn29664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var f,I,b,J,K,L,g,N,h,O,o,p,d,q,r,s int32
var t,P,Q,u,v,w,x,y,i,z,R,c,j,k,l,S int32
var T,A,e,n,B,C,D,E,U,F,G int32
var H int64
f=0
I=m.G0
b=I-192
m.G0=b
if l0==f{i=f
goto a
}
J= *_i32(a,uint32(l0)+4048)
K= *_i32(a,uint32(J))
L=int32(*_u16(a,uint32(K)+155))
g=int32(uint32(L)>>7)&1
if g!=0{goto b
}
N= *_i32(a,uint32(l0)+uint32(_consts[178]))
h=N
c:O=Fn26782(m,h)
a=m.M
if O==0{i=f
goto a
}
o=0
*_i32(a,uint32(b)+92)=o
H=0
*_i64(a,uint32(b)+84)=H
*_i32(a,uint32(b)+72)=o
*_i64(a,uint32(b)+64)=H
p=11
d= *_i32(a,uint32(l0)+uint32(_consts[164]))
if d<p{goto d
}
q=21-d
e: *_i32(a,uint32(b)+80)=q
r=10
if d<=r{goto f
}
s=d
g: *_i32(a,uint32(b)+76)=s-7
t=0
*_i32(a,uint32(b)+16)=t
P= *_i32(a,uint32(l0)+uint32(_consts[165]))
Q= *_i32(a,uint32(P)+140)
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+12)=t
w=1
x=2
if g!=0{goto h
}
y=48
i:Fn29652(m,b+20,l6,l7,l2<<(uint(x)%32)>>(uint(u)%32),l3<<(uint(x)%32)>>(uint(v)%32),v,u,d,int32(uint32(Q)>>3)&w,g,h,l0+y,b+12)
a=m.M
Fn29651(m,l5,l6,l4,b+20)
a=m.M
i=w
a:m.G0=b+192
if i==0{goto j
}
k:return
b:h=l1+252
goto c
d:q=p
goto e
f:s=r
goto g
h:y=28
goto i
j:z=l12-1
if uint32(z)<=2{goto l
}
c=0
m:if l8|l9==0{goto n
}
if l9==0{goto o
}
e=int32(*_u16(a,uint32(c)+4))
n= *_i32(a,uint32(c))
if l8==0{goto p
}
C=1
D=n+e*l8<<2
E=3
Fn26120(m,l10+(C-int32(uint32(e)>>(uint(C)%32)))*l11,l11,l5,128,D&-256,int32(uint32(D)>>4)&15,16,l6,(l7<<(uint(E)%32)+l9-8)>>(uint(E)%32)+e)
a=m.M
U=int32(*_u16(a,uint32(c)+4))
F=128
G=n+e*l9<<2
Fn26122(m,l5+U<<6&4194176-F,F,l5,l6,G&-256,int32(uint32(G)>>4)&15,16,l6,l7)
a=m.M
goto k
l:R= *_i32(a,uint32(z<<2)+uint32(_consts[179]))
c=R
goto m
n:j=l10
k=l5
l=l7
q:if!(0<l){return
}
if l6!=0{goto r
}
s:j=j+l11
k=k+l6
l=l-1
goto q
r:base.MemoryCopy(m,k,j,l6)
goto s
o:S= *_i32(a,uint32(c))
T=int32(*_u16(a,uint32(c)+4))
A=S+l8*T<<2
Fn26120(m,l10,l11,l5,l6,A&-256,int32(uint32(A)>>4)&15,16,l6,l7)
a=m.M
return
p:B=n+e*l9<<2
Fn26122(m,l10,l11,l5,l6,B&-256,int32(uint32(B)>>4)&15,16,l6,l7)
a=m.M
return
}
func Fn29683(m*base.Module,l0 int32){a:=m.M
var b,j,f,g,k,c,e,l,n,d,h,i,o,p int32
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(b)+uint32(_consts[180]))
if j!=0{f=590000
}else{f=243760
}
g= *_i32(a,uint32(l0+f))
k=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
if k==0{c=0
e=b+80348
for{if c==8{break
}
*_i32(a,uint32(e))=g
l= *_i32(a,uint32(l0)+uint32(_consts[182]))
*_u8(a,uint32(c+(b+80380)))=uint8(l)
c=c+1
e=e+4
continue
break
}
}else{n= *_i32(a,uint32(b)+uint32(_consts[183]))
if n==0{}else{d=0
for{if d==28{break
}
h= *_i32(a,uint32(d+(b+80264)))
i=h<<2
o= *_i32(a,uint32(b+80292+i))
if o!=0{*_i32(a,uint32(i+(b+80348)))=g
p= *_i32(a,uint32(l0)+uint32(_consts[182]))
*_u8(a,uint32(h+(b+80380)))=uint8(p)
}else{}
d=d+4
continue
break
}
}
}
return
}
func Fn29964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,e,f,l,b,c,n,B,d,C,o,D,E,F,G,H int32
var I,p,g,h,q,r,s,i,j,t,J,K,u,v,w,x int32
var y,z,A int32
if l4<=l3{goto a
}
if l5<=0{goto a
}
k=l5&3
e=l0
f=l2
l=l3
b:if base.B2i32(uint32(l5)<4)==0{goto c
}
r=e
s=f
d:i=r
j=s
t=k
e:J=int32(*_u8(a,uint32(i)+1))
K= *_i32(a,uint32(l1+J<<2))
*_i32(a,uint32(j))=K
u=4
v=j+u
w=i+u
x=t-1
if x!=0{i=w
j=v
t=x
goto e
}
y=w
z=v
f:A=l+1
if A!=l4{e=y
f=z
l=A
goto b
}
a:return
c:b=e
c=f
n=l5&2147483644
g:B=int32(*_u8(a,uint32(b)+1))
d=2
C= *_i32(a,uint32(l1+B<<(uint(d)%32)))
*_i32(a,uint32(c))=C
o=4
D=int32(*_u8(a,uint32(b+5)))
E= *_i32(a,uint32(l1+D<<(uint(d)%32)))
*_i32(a,uint32(c+o))=E
F=int32(*_u8(a,uint32(b+9)))
G= *_i32(a,uint32(l1+F<<(uint(d)%32)))
*_i32(a,uint32(c+8))=G
H=int32(*_u8(a,uint32(b+13)))
I= *_i32(a,uint32(l1+H<<(uint(d)%32)))
*_i32(a,uint32(c+12))=I
p=16
g=c+p
h=b+p
q=n-o
if q!=0{b=h
c=g
n=q
goto g
}
if k==0{y=h
z=g
goto f
}
r=h
s=g
goto d
}
func Fn29981(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,C,i,g,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,c,B int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{C=int32(*_u8(a,uint32(d)))
i=8
g=int32(uint32(C*19077)>>(uint(i)%32))
j=int32(*_u8(a,uint32(e)))
k=g+int32(uint32(j*33050)>>(uint(i)%32))
l=17685
n=k-l
if uint32(l)<=uint32(k){o=255
}else{o=0
}
if uint32(n)<16384{p=int32(uint32(n)>>6)
}else{p=o
}
*_u8(a,uint32(b+2))=uint8(p)
q=int32(*_u8(a,uint32(f)))
r=int32(uint32(q*26149)>>8)+g
s=14234
t=r-s
if uint32(s)<=uint32(r){u=255
}else{u=0
}
if uint32(t)<16384{v=int32(uint32(t)>>6)
}else{v=u
}
*_u8(a,uint32(b))=uint8(v)
w=8
x=g-(int32(uint32(j*6419)>>(uint(w)%32))+int32(uint32(q*13320)>>(uint(w)%32)))
y=x+8708
if-8708<=x{z=255
}else{z=0
}
if uint32(y)<16384{A=int32(uint32(y)>>6)
}else{A=z
}
*_u8(a,uint32(b+1))=uint8(A)
c=1
B=h-c
if B!=0{d=d+c
e=e+c
f=f+c
b=b+3
h=B
continue
}
break
break
}
}else{}
return
}
func Fn29982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,C,i,g,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,c,B int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{C=int32(*_u8(a,uint32(d)))
i=8
g=int32(uint32(C*19077)>>(uint(i)%32))
j=int32(*_u8(a,uint32(f)))
k=g+int32(uint32(j*26149)>>(uint(i)%32))
l=14234
n=k-l
if uint32(l)<=uint32(k){o=255
}else{o=0
}
if uint32(n)<16384{p=int32(uint32(n)>>6)
}else{p=o
}
*_u8(a,uint32(b+2))=uint8(p)
q=int32(*_u8(a,uint32(e)))
r=int32(uint32(q*33050)>>8)+g
s=17685
t=r-s
if uint32(s)<=uint32(r){u=255
}else{u=0
}
if uint32(t)<16384{v=int32(uint32(t)>>6)
}else{v=u
}
*_u8(a,uint32(b))=uint8(v)
w=8
x=g-(int32(uint32(q*6419)>>(uint(w)%32))+int32(uint32(j*13320)>>(uint(w)%32)))
y=x+8708
if-8708<=x{z=255
}else{z=0
}
if uint32(y)<16384{A=int32(uint32(y)>>6)
}else{A=z
}
*_u8(a,uint32(b+1))=uint8(A)
c=1
B=h-c
if B!=0{d=d+c
e=e+c
f=f+c
b=b+3
h=B
continue
}
break
break
}
}else{}
return
}
func Fn30155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,u,k,g,v,b,c,h,l,e,f,n,w,o,p,i int32
var d int32
var q,r,s,x,t int64
j=0
if 24<l1{i=j
goto b
}
u= *_i32(a,uint32(l0)+24)
if u!=0{i=j
goto b
}
k= *_i32(a,uint32(l0)+20)
g=k+l1
*_i32(a,uint32(l0)+20)=g
v= *_i32(a,uint32(l1<<2)+uint32(_consts[184]))
q= *_i64(a,uint32(l0))
b=v&base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(k))%64)))
if g<8{d=b
goto a
}
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+12)
if uint32(h)<uint32(c){goto c
}
l=h
d:e=0
f=g
r=q
e:if e+(c-l)!=0{goto f
}
if uint32(f)<65{d=b
goto a
}
if uint32(h)<uint32(c){d=b
goto a
}
i=b
b: *_i64(a,uint32(l0)+20)=4294967296
d=i
a:return d
c:l=c
goto d
f:s=int64(uint64(r)>>8)
*_i64(a,uint32(l0))=s
n=e+c
w= *_i32(a,uint32(l0)+8)
x=int64(*_u8(a,uint32(n+w)))
o=f-8
*_i32(a,uint32(l0)+20)=o
p=1
*_i32(a,uint32(l0)+16)=n+p
t=x<<56|s
*_i64(a,uint32(l0))=t
if 15<f{e=e+p
f=o
r=t
goto e
}
d=b
goto a
}
func Fn30484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var K,L,g,b,n,o,p,q,r,s,t,h,i,N,j,u int32
var v,w,x,y,z,A,B,C,c,d,k,e,O,D,f,E int32
var P,F,G,Q,H,l,R,I,J int32
K= *_i32(a,uint32(l3))
L= *_i32(a,uint32(l2))
g=(K+L)&65535
*_i32(a,uint32(l4))=g
b=l5-1
if b==0{}else{n=b&3
if n!=0{o=g
p=l2
q=b
r=l4
s=n
for{t=4
h=r+t
i=p+t
N= *_i32(a,uint32(i))
j=(N+o)&65535
*_i32(a,uint32(h))=j
u=1
v=q-u
w=s-u
if w!=0{o=j
p=i
q=v
r=h
s=w
continue
}
break
break
}
x=j
y=i
z=v
A=h
}else{x=g
y=l2
z=b
A=l4
}
if uint32(l5-2)<3{}else{B=x
C=z
c=0
for{d=A+c
k=4
e=y+c
O= *_i32(a,uint32(e+k))
D=O+B
f=65535
*_i32(a,uint32(d+k))=D&f
E=8
P= *_i32(a,uint32(e+E))
F=P+D
*_i32(a,uint32(d+E))=F&f
G=12
Q= *_i32(a,uint32(e+G))
H=Q+F
*_i32(a,uint32(d+G))=H&f
l=16
R= *_i32(a,uint32(e+l))
I=(R+H)&f
*_i32(a,uint32(d+l))=I
J=C-k
if J!=0{B=I
C=J
c=c+l
continue
}
break
break
}
}
}
return
}
func Fn30506(m*base.Module,l0 int32){a:=m.M
var j,k,l,n,o,p,q,c,d,r,e,s,t,u,v,w int32
var x,y,f,g,z,b,A,h,B,C,D,i,E int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+428)
o= *_i32(a,uint32(l0)+448)
p= *_i32(a,uint32(o))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(l0)+276)
d= *_i32(a,uint32(l0)+348)
r=base.I32_rem_u_s(c,d)
if r!=0{goto d
}
f=c
g=d
e: *_i32(a,uint32(l0)+148)=0
z=base.I32_div_u_s(f,g)
*_i32(a,uint32(n)+44)=z
b= *_i32(a,uint32(l0)+428)
A= *_i32(a,uint32(l0)+328)
if 2<=A{goto f
}
h= *_i32(a,uint32(l0)+332)
B= *_i32(a,uint32(l0)+320)
if B!=1{goto g
}
D= *_i32(a,uint32(h)+72)
*_i32(a,uint32(b)+52)=D
b:i=0
*_i32(a,uint32(b)+48)=i
*_i32(a,uint32(b)+40)=i
E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=c
*_i32(a,uint32(e)+20)=129
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(s)+28)=t
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+348)
y= *_i32(a,uint32(l0)+276)
f=y
g=x
goto e
f: *_i32(a,uint32(b)+52)=1
goto b
g:C= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+52)=C
goto b
}
func Fn30510(m*base.Module,l0 int32){a:=m.M
var j,k,l,n,o,p,q,c,d,r,e,s,t,u,v,w int32
var x,y,f,g,z,b,A,h,B,C,D,i,E int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0)+428)
o= *_i32(a,uint32(l0)+448)
p= *_i32(a,uint32(o))
m.T0[p].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(l0)+276)
d= *_i32(a,uint32(l0)+348)
r=base.I32_rem_u_s(c,d)
if r!=0{goto d
}
f=c
g=d
e: *_i32(a,uint32(l0)+148)=0
z=base.I32_div_u_s(f,g)
*_i32(a,uint32(n)+44)=z
b= *_i32(a,uint32(l0)+428)
A= *_i32(a,uint32(l0)+328)
if 2<=A{goto f
}
h= *_i32(a,uint32(l0)+332)
B= *_i32(a,uint32(l0)+320)
if B!=1{goto g
}
D= *_i32(a,uint32(h)+72)
*_i32(a,uint32(b)+52)=D
b:i=0
*_i32(a,uint32(b)+48)=i
*_i32(a,uint32(b)+40)=i
E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=c
*_i32(a,uint32(e)+20)=127
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(s)+28)=t
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+348)
y= *_i32(a,uint32(l0)+276)
f=y
g=x
goto e
f: *_i32(a,uint32(b)+52)=1
goto b
g:C= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+52)=C
goto b
}
func Fn30583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,r,s,b,f,t,u,v,w,x,y,g,z,A,d,h int32
var i,j,B,k,l,e,C,D,n,c,E,F,G,H,I,o int32
var p,J,K int32
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
m.G0=s-32
b= *_i32(a,uint32(l0)+432)
f= *_i32(a,uint32(b)+32)
if f!=0{goto c
}
u= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x)+28)
g=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,u,v,w,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+20)=g
A= *_i32(a,uint32(b)+32)
d=A
h=g
d:i=2
j= *_i32(a,uint32(l5))
B= *_i32(a,uint32(b)+24)
k=B-d
l=l6-j
if uint32(k)<uint32(l){goto e
}
e=l
f:C= *_i32(a,uint32(l0)+116)
D= *_i32(a,uint32(b)+28)
n=C-D
if uint32(e)<uint32(n){goto g
}
c=n
h:E= *_i32(a,uint32(l0)+460)
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,l0,h+d<<(uint(i)%32),l4+j<<(uint(i)%32),c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=H+c
I= *_i32(a,uint32(b)+32)
o=I+c
*_i32(a,uint32(b)+32)=o
p= *_i32(a,uint32(b)+24)
if uint32(p)<=uint32(o){goto i
}
j:K=m.G0
m.G0=K+32
return
b:base.Wasm_trap_unreachable()
for{}
c:t= *_i32(a,uint32(b)+20)
d=f
h=t
goto d
a:return
e:e=k
goto f
g:c=e
goto h
i: *_i32(a,uint32(b)+32)=0
J= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=J+p
goto j
}
func Fn30587(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,r,s,b,f,t,u,v,w,x,y,g,z,A,d,h int32
var i,j,B,k,l,e,C,D,n,c,E,F,G,H,I,o int32
var p,J,K int32
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
m.G0=s-32
b= *_i32(a,uint32(l0)+432)
f= *_i32(a,uint32(b)+32)
if f!=0{goto c
}
u= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x)+28)
g=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,u,v,w,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+20)=g
A= *_i32(a,uint32(b)+32)
d=A
h=g
d:i=2
j= *_i32(a,uint32(l5))
B= *_i32(a,uint32(b)+24)
k=B-d
l=l6-j
if uint32(k)<uint32(l){goto e
}
e=l
f:C= *_i32(a,uint32(l0)+116)
D= *_i32(a,uint32(b)+28)
n=C-D
if uint32(e)<uint32(n){goto g
}
c=n
h:E= *_i32(a,uint32(l0)+460)
F= *_i32(a,uint32(E)+8)
m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,l0,h+d<<(uint(i)%32),l4+j<<(uint(i)%32),c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=H+c
I= *_i32(a,uint32(b)+32)
o=I+c
*_i32(a,uint32(b)+32)=o
p= *_i32(a,uint32(b)+24)
if uint32(p)<=uint32(o){goto i
}
j:K=m.G0
m.G0=K+32
return
b:base.Wasm_trap_unreachable()
for{}
c:t= *_i32(a,uint32(b)+20)
d=f
h=t
goto d
a:return
e:e=k
goto f
g:c=e
goto h
i: *_i32(a,uint32(b)+32)=0
J= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=J+p
goto j
}
func Fn30861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,j,f,b,d,k,l,g,n,h,o,p,q,r,s int32
var t,e int32
var u,v,w,x,y,z int64
i=m.G0
c=i-16
m.G0=c
*_i32(a,uint32(c)+12)=0
j= *_i32(a,uint32(l1)+72)
if j!=1398163232{e=18
goto a
}
f=37
b= *_i32(a,uint32(l1)+152)
if b==0{e=f
goto a
}
d= *_i32(a,uint32(b)+4)
if d==0{e=f
goto a
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k))
g=Fn30775(m,l,d,c+12)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+20)=g
h= *_i32(a,uint32(c)+12)
if h!=0{e=h
goto a
}
*_i32(a,uint32(l0)+24)=d
o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+28)=o
u= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+32)=u
v= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+40)=v
w= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+48)=w
p= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+56)=p
q= *_i32(a,uint32(b)+38)
*_i32(a,uint32(l0)+62)=q
r=int32(*_u16(a,uint32(b)+36))
*_u16(a,uint32(l0)+60)=uint16(r)
x= *_i64(a,uint32(b)+52)
*_i64(a,uint32(l0)+76)=x
y= *_i64(a,uint32(b)+44)
*_i64(a,uint32(l0)+68)=y
z= *_i64(a,uint32(b)+60)
*_i64(a,uint32(l0)+84)=z
if d!=0{goto c
}
d:t= *_i32(a,uint32(c)+12)
e=t
a:m.G0=c+16
return e
b:return 0
c:s= *_i32(a,uint32(b))
base.MemoryCopy(m,g,s,d)
goto d
}
func Fn31313(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,p,v,q,g,w,e,h,i,j,x,y,r,k,l int32
var f,n,s,o,t,u,b int32
c=0
d= *_i32(a,uint32(l0)+928)
if d==c{b=c
goto a
}
p= *_i32(a,uint32(d)+80)
if p==0{b=c
goto a
}
v=int32(*_u16(a,uint32(d)))
if v==0{b=c
goto a
}
q= *_i32(a,uint32(d)+16)
if q==0{b=c
goto a
}
g= *_i32(a,uint32(d)+20)
if g==0{b=c
goto a
}
w= *_i32(a,uint32(l3))
if w!=0{b=c
goto a
}
e=0
h=q
b:i=int32(uint32(h-e)>>1)+e
j=g+i*6
x=int32(*_u8(a,uint32(j)+4))
y=int32(*_u8(a,uint32(j)+5))
r=x<<8|y
if uint32(r)<uint32(l1){goto c
}
if uint32(r)<=uint32(l1){goto d
}
k=e
l=i
e:if uint32(k)<uint32(l){e=k
h=l
goto b
}
b=0
a:return b
d:f=0
n= *_i32(a,uint32(j)+6)
s=8
o=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(n,s)
if o==f{b=f
goto a
}
t= *_i32(a,uint32(d)+84)
if uint32(t)<uint32(o){b=f
goto a
}
u=o+g
if uint32(t+p)<=uint32(u){b=f
goto a
}
*_i32(a,uint32(l3))=u
*_u8(a,uint32(l3)+4)=uint8(base.B2i32(l2==0))
b=1
goto a
c:k=i+1
l=h
goto e
}
func Fn31371(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,o,b,p,q,r,s,t,u,h,c,d,i,v,w,x int32
var y,j,z,k,l,e,f,A,n int32
var B,C int64
g=0
o=m.G0
b=o-48
m.G0=b
p=int32(*_u16(a,uint32(l1)+68))
*_i32(a,uint32(l0)+44)=p
q= *_i32(a,uint32(l1)+92)
r=Fn30785(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto c
}
d: *_i32(a,uint32(l1)+92)=q
m.G0=b+48
return 0
a:return 0
c:Fn31355(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+44)=0
u= *(*int32)(unsafe.Add(a,_consts[185]))
*_i32(a,uint32(b)+32)=u
B= *(*int64)(unsafe.Add(a,_consts[186]))
*_i64(a,uint32(b)+24)=B
C= *(*int64)(unsafe.Add(a,_consts[187]))
*_i64(a,uint32(b)+16)=C
h=b+16
c=g
d=g
e:i=Fn31356(m,h,l0,b+40,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
if 1<uint32(w){e=c
f=d
goto b
}
x= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(x))
j= *_i32(a,uint32(b)+40)
Fn30726(m,y,j,b+44)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j==0{e=c
f=d
goto b
}
k=1
l= *_i32(a,uint32(b)+44)
if d==0{goto f
}
if c==l{e=c
f=k
goto b
}
n=0
g: *_u8(a,uint32(l0)+32)=uint8(n)
goto d
h:n=1
goto g
b:A=int32(*_u8(a,uint32(i)))
if A!=0{h=i
c=e
d=f
goto e
}
goto h
f:e=l
f=k
goto b
}
func Fn31510(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var l,f,q,r,g,d,a,b,n,s,t,u,h,i,v,j int32
var e,k,x,o,p,w int32
l=0
f= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(f)<uint32(l1){goto d
}
w=l
e:return w
d:q=l3<<1
r=l1-f
if uint32(q)<uint32(r){goto f
}
g=r
g:if g==0{goto h
}
d=0
a=l
b=1
i:n=int32(*(*uint8)(unsafe.Add(c,uint32(d+f))))
switch n{case 0,9,10,12,13,32:h=a
i=b
goto a
default:}
if base.I32_extend8_s(n)<0{j=d
e=a
k=b
goto b
}
s=int32(*(*uint8)(unsafe.Add(c,uint32(n)+uint32(_consts[188]))))
if 15<uint32(s){j=d
e=a
k=b
goto b
}
t=b<<4|s
if b&16==0{goto j
}
*(*uint8)(unsafe.Add(c,uint32(l2+a)))=uint8(t)
u=1
h=a+u
i=u
a:v=d+1
if g!=v{d=v
a=h
b=i
goto i
}
j=g
e=h
k=i
b:if k==1{o=j
p=e
goto c
}
x=k<<4
*(*uint8)(unsafe.Add(c,uint32(l2+e)))=uint8(x)
o=j
p=e+1
c: *(*int32)(unsafe.Add(c,uint32(l0)))=o+f
w=p
goto e
f:g=q
goto g
h:o=0
p=l
goto c
j:h=a
i=t
goto a
}
func Fn31827(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,E,b,F,G,c,H,u,I,J,e,d,v,K,w,f int32
var L,l,n,N,o,x,O,P,p,y,Q,R,q,z,S,T int32
var g,h,A,i,U,B,j,V,C,r,D,k,s,W,X int32
var Y int64
t=0
E=m.G0
b=E-32
m.G0=b
F=17
*_u8(a,uint32(l0)+10)=uint8(F)
*_u16(a,uint32(l0)+8)=uint16(t)
*_i32(a,uint32(l0)+4)=t
*_i32(a,uint32(l0))=25849780
*_i32(a,uint32(l0))=25837036
G= *_i32(a,uint32(l2))
if 0<G{goto a
}
c= *_i32(a,uint32(l1))
if c==0{goto a
}
H=int32(*_u16(a,uint32(c)))
if H==0{goto a
}
u=1
I=int32(*_u16(a,uint32(c)+2))
if I==0{n=u
goto b
}
J=int32(*_u16(a,uint32(c)+4))
if J==0{n=u
goto b
}
e=c
d=3
d:if d<0{goto e
}
if d==0{goto f
}
K=int32(*_u16(a,uint32(e)))
w=d-1
f=K
g:if uint32(f)<=127{goto h
}
i:l=0
c:if l!=0{goto j
}
n=26
b: *_i32(a,uint32(l2))=n
a: *_i64(a,uint32(l0)+12)=377962889304
k:g=l0+12
h=b+28
A=6
l:i=int32(*_u16(a,uint32(g)))
if uint32(i)<=127{goto m
}
n:B=0
o: *_u8(a,uint32(h))=uint8(B)
j=int32(*_u16(a,uint32(g+2)))
if uint32(j)<=127{goto p
}
q:C=0
r: *_u8(a,uint32(h+1))=uint8(C)
r=2
D=A-r
if r<D{g=g+4
h=h+r
A=D
goto l
}
k=b+20
s=b+28
*_i32(a,uint32(k))=s
if s==0{goto s
}
W=Fn37997(m,s)
a=m.M
*_i32(a,uint32(k)+4)=W
t:Y= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=Y
Fn32303(m,l0,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto u
}
m.G0=b+32
return l0
j:N= *_i32(a,uint32(l1))
o=int32(*_u16(a,uint32(N)))
if uint32((o-97)&65535)<26{goto v
}
x=o
w:O=x&65535
*_u16(a,uint32(l0)+12)=uint16(O)
P= *_i32(a,uint32(l1))
p=int32(*_u16(a,uint32(P)+2))
if uint32((p-97)&65535)<26{goto x
}
y=p
y:Q=y&65535
*_u16(a,uint32(l0)+14)=uint16(Q)
R= *_i32(a,uint32(l1))
q=int32(*_u16(a,uint32(R)+4))
if uint32((q-97)&65535)<26{goto z
}
z=q
A:S=z&65535
T=0
*_u16(a,uint32(l0)+18)=uint16(T)
*_u16(a,uint32(l0)+16)=uint16(S)
goto k
e:v=int32(*_u16(a,uint32(e)))
if v!=0{w=d
f=v
goto g
}
l=1
goto c
f:l=1
goto c
h:L= *_i32(a,uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(L)>>(uint(f)%32))&1!=0{e=e+2
d=w
goto d
}
goto i
v:x=o-32
goto w
x:y=p-32
goto y
z:z=q-32
goto A
m:U= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(U)>>(uint(i)%32))&1!=0{B=i
goto o
}
goto n
p:V= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(V)>>(uint(j)%32))&1!=0{C=j
goto r
}
goto q
s: *_i32(a,uint32(k)+4)=0
goto t
u:return 0
}
func Fn31993(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,o,b,p,q,r,s,e,f,t,u,g,h,i,j,v int32
var w,k,l,n,x,y,z,A,B,C,c int32
var D int64
_,_=q,v
d=0
o=m.G0
b=o-352
m.G0=b
*_i32(a,uint32(l1)+52)=d
p= *_i32(a,uint32(l1))
*_u8(a,uint32(p))=uint8(d)
q=Fn34270(m,l1,25839056,-1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l2))
if 0<s{goto b
}
e=0
*_i32(a,uint32(b)+348)=e
f=25839089
t=int32(*_u8(a,uint32(l0)+4))
switch t{case 0:i=9844351
goto c
case 1:goto f
case 2:goto g
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:m.G0=b+352
return
d:v=Fn35682(m,b+80,258,e,f,f,j,0,b+348)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
*_u8(a,uint32(b)+337)=uint8(k)
l= *_i32(a,uint32(b)+348)
if l<=k{goto h
}
c=l
i:if c<=0{goto b
}
if c==2{goto b
}
*_i32(a,uint32(l2))=c
goto b
c:j=i
goto d
f:i=l0+19
goto c
g:u= *_i32(a,uint32(l0)+28)
g= *_i32(a,uint32(u)+4)
if g!=0{goto j
}
h=9844351
k:j=h
goto d
j:h=g
goto k
h:n=8
*_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=25839089
D= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=D
Fn35300(m,b+24,b+80,b+n,b+348)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn34265(m,l1,b+24)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+32))
if z!=0{goto l
}
e:C= *_i32(a,uint32(b)+348)
c=C
goto i
l:A= *_i32(a,uint32(b)+24)
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
goto e
}
func Fn32119(m*base.Module,l0 int32,l1 float64,l2 int32){a:=m.M
var k,c,b,l,n,o,p,q,r,g,h,s,t,d,u,v int32
var w,x,y,z,A,B,C,D int32
var e,i,j,f float64
_=o
k= *_i32(a,uint32(l2))
if 0<k{goto c
}
e=base.F64_floor(base.F64_div(l1,float64(8.64e+07)))
if base.F64_le(e,float64(-2.147483648e+09))!=0{goto f
}
if base.F64_ge(e,float64(2.147483647e+09))!=0{goto g
}
*_f64(a,uint32(l0)+232)=l1
c=base.I32_trunc_sat_f64_s(e)
d:b=Fn34278(m,256)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto h
}
n= *_i32(a,uint32(l0)+136)
o=Fn32111(m,b,n,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l2))
if 0<q{goto c
}
r= *_i32(a,uint32(l2))
if r<=0{goto i
}
b:w=Fn31686(m,b,1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+244)=w
y=Fn31686(m,b,0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto j
}
k: *_i32(a,uint32(l0)+240)=c
B= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+4)
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:return
f: *_i64(a,uint32(l0)+232)= -4358189833072410624
c= -2147483648
goto d
g: *_i64(a,uint32(l0)+232)=4865182203779665184
c=2147483647
goto d
a:return
h: *_i32(a,uint32(l2))=7
return
l: *_i32(a,uint32(l2))=1
goto b
i:i=float64(1.838821689216e+17)
if base.F64_gt(l1,i)!=0{goto m
}
j=float64(-1.84303902528e+17)
if base.F64_lt(l1,j)!=0{goto n
}
s=Fn34592(m,l1)
a=m.M
if s!=0{goto l
}
t=int32(*_u8(a,uint32(b)+140))
f=l1
d=t
e: *_f64(a,uint32(b)+128)=f
u=d&240|9
*_u8(a,uint32(b)+140)=uint8(u)
base.MemoryFill(m,b+4,int32(0),int32(120))
v=2
*_u8(a,uint32(b)+124)=uint8(v)
goto b
m:g=int32(*_u8(a,uint32(b)+140))
if g&16!=0{f=i
d=g
goto e
}
*_i32(a,uint32(l2))=1
goto b
n:h=int32(*_u8(a,uint32(b)+140))
if h&16!=0{f=j
d=h
goto e
}
*_i32(a,uint32(l2))=1
goto b
j:A= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(l0)+244)=1-A
goto k
}
func Fn32131(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,l,w,x,y,b,z,A,B,C,D,E,f,g int32
var n,c,F,G,H,I,J,K,o,p,L,N,h,O,P,d int32
var i,Q,R,S,T,U,q,j,V int32
var e,r,s,k float64
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
if l1==1{goto g
}
T=Fn31733(m,l0,l1,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q=T
h:j=q
c:V=m.G0
m.G0=V+32
return j
f:base.Wasm_trap_unreachable()
for{}
g:l=0
w= *_i32(a,uint32(l2))
if l<w{q=l
goto h
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+12)
b=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto i
}
A=int32(*_u8(a,uint32(b)+140))
B=A&239|16
*_u8(a,uint32(b)+140)=uint8(B)
C=Fn31686(m,b,0,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=Fn31681(m,b,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=1
g=140743
j:n=1
c=int32(uint32(f+g)>>(uint(n)%32))
Fn31688(m,b,n,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn31686(m,b,1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=c{goto d
}
I=Fn31686(m,b,0,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=C{goto d
}
d=c
i=g
k:if uint32(d+1)<uint32(i){f=d
g=i
goto j
}
Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S==0{j=d
goto c
}
a:return 0
i: *_i32(a,uint32(l2))=7
j=0
goto c
d:K= *_i32(a,uint32(l2))
if K<=0{goto l
}
b:d=f
i=c
goto k
m: *_i32(a,uint32(l2))=1
goto b
l:r=float64(1.838821689216e+17)
if base.F64_gt(e,r)!=0{goto n
}
s=float64(-1.84303902528e+17)
if base.F64_lt(e,s)!=0{goto o
}
L=Fn34592(m,e)
a=m.M
if L!=0{goto m
}
N=int32(*_u8(a,uint32(b)+140))
k=e
h=N
e: *_f64(a,uint32(b)+128)=k
O=h&240|9
*_u8(a,uint32(b)+140)=uint8(O)
base.MemoryFill(m,b+4,int32(0),int32(120))
P=2
*_u8(a,uint32(b)+124)=uint8(P)
goto b
n:o=int32(*_u8(a,uint32(b)+140))
if o&16!=0{k=r
h=o
goto e
}
*_i32(a,uint32(l2))=1
goto b
o:p=int32(*_u8(a,uint32(b)+140))
if p&16!=0{k=s
h=p
goto e
}
*_i32(a,uint32(l2))=1
goto b
}
func Fn32427(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,c,t,u,e,b,f,g,h,i,j,k,l int32
var v int32
var d,n,o int64
p=int32(*_u8(a,uint32(l0)+56))
if p==1{goto a
}
b:c=0
*_i32(a,uint32(l0)+44)=c
*_i32(a,uint32(l0)+32)=c
d=0
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+48)=d
*_i64(a,uint32(l0)+8)=d
*_u16(a,uint32(l0)+16)=uint16(c)
if l1== -2147483648{goto c
}
if l1<0{goto d
}
if l1==0{goto e
}
e=l1
f:b=e
f=0
g=64
n=0
g:h=10
i=base.I32_div_u_s(b,h)
o=base.I64_extend_i32_u(b-i*h)<<60|int64(uint64(n)>>4)
j=g-4
k=f+1
if 9<uint32(b){b=i
f=k
g=j
n=o
goto g
}
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0)+48)=int64(uint64(o)>>(uint(base.I64_extend_i32_u(j))%64))
l=k
h: *_i32(a,uint32(l0)+12)=l
Fn32402(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto i
}
e:return
a:q= *_i32(a,uint32(l0)+48)
Fn34280(m,q)
a=m.M
r=m.ExcPending
if r==0{s=0
*_u8(a,uint32(l0)+56)=uint8(s)
goto b
}
i:return
c: *_i64(a,uint32(l0)+48)=142929835592
t=1
*_u8(a,uint32(l0)+16)=uint8(t)
l=10
goto h
d:u=1
*_u8(a,uint32(l0)+16)=uint8(u)
e=0-l1
goto f
}
func Fn32748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,l,b,h,e,i,n,o,p,q,r,c,s,t,u,v int32
var w,f,j,x,y,z,A,B,d,C,D,E,F,G,H,I int32
var J,K,k,L,N,O int32
_,_,_,_=q,v,A,F
g=0
l=m.G0
b=l-96
m.G0=b
*_i32(a,uint32(b)+92)=g
h=40
*_i32(a,uint32(b)+44)=h
*_u16(a,uint32(b)+48)=uint16(g)
*_i32(a,uint32(b)+40)=b+49
e=b+32
i=9437044
*_i32(a,uint32(e))=i
n=Fn37997(m,i)
a=m.M
*_i32(a,uint32(e)+4)=n
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(e)+4)
q=Fn34270(m,b+h,o,p,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=b+24
*_i32(a,uint32(c))=l1
if l1==0{goto c
}
s=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(c)+4)=s
d:t= *_i32(a,uint32(c))
u= *_i32(a,uint32(c)+4)
v=Fn34270(m,b+40,t,u,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=b+16
j=9437067
*_i32(a,uint32(f))=j
x=Fn37997(m,j)
a=m.M
*_i32(a,uint32(f)+4)=x
y= *_i32(a,uint32(f))
z= *_i32(a,uint32(f)+4)
A=Fn34270(m,b+40,y,z,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=b+8
*_i32(a,uint32(d))=l2
if l2==0{goto e
}
C=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(d)+4)=C
f:D= *_i32(a,uint32(d))
E= *_i32(a,uint32(d)+4)
F=Fn34270(m,b+40,D,E,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l3))
if H<=0{goto g
}
k=25861920
h:L=int32(*_u8(a,uint32(b)+48))
if L!=0{goto i
}
b:m.G0=b+96
return k
a:return 0
c: *_i32(a,uint32(c)+4)=0
goto d
e: *_i32(a,uint32(d)+4)=0
goto f
g:I= *_i32(a,uint32(b)+40)
J=Fn35659(m,l0,I,0,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=J
goto h
i:N= *_i32(a,uint32(b)+40)
Fn34280(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn32826(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,y,c,z,h,A,e,l,n,B,C,d,D,i,E int32
var f,o,p,F,q,G,r,s,H,t,j,I,k,u,J,v int32
var K,L,w,N,g,O,P,Q,R int32
_,_=O,Q
x=m.G0
b=x-144
m.G0=b
y= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=y
c=b+76
z=8
*_u16(a,uint32(c)+4)=uint16(z)
*_i32(a,uint32(c))=26254004
h= *_i32(a,uint32(b+12))
if h==0{goto c
}
e=Fn35766(m,h)
a=m.M
l=int32(*_u16(a,uint32(c)+4))
if e<=1023{goto d
}
*_i32(a,uint32(c)+8)=e
n=l| -32
e: *_i32(a,uint32(c)+16)=h
*_u16(a,uint32(c)+4)=uint16(n)
*_i32(a,uint32(c)+12)=e+1
f:B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=B
C= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+140)=C
d=b+12
D=8
*_u16(a,uint32(d)+4)=uint16(D)
*_i32(a,uint32(d))=26254004
i= *_i32(a,uint32(b+140))
if i==0{goto g
}
f=Fn35766(m,i)
a=m.M
o=int32(*_u16(a,uint32(d)+4))
if f<=1023{goto h
}
*_i32(a,uint32(d)+8)=f
p=o| -32
i: *_i32(a,uint32(d)+16)=i
*_u16(a,uint32(d)+4)=uint16(p)
*_i32(a,uint32(d)+12)=f+1
j:F= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+4)=F
q=int32(*_u16(a,uint32(c)+4))
if q&1!=0{goto k
}
r=0
s=int32(*_u16(a,uint32(d)+4))
if s&1!=0{g=r
goto a
}
H= *_i32(a,uint32(c)+8)
t=base.I32_extend16_s(q)
if t<0{goto l
}
j=t>>5
m:I= *_i32(a,uint32(d)+8)
k=base.I32_extend16_s(s)
if k<0{goto n
}
u=k>>5
o:if j!=u{g=r
goto a
}
J= *_i32(a,uint32(d)+16)
if k&2!=0{goto p
}
v=J
q:K= *_i32(a,uint32(c)+16)
L=int32(*_u16(a,uint32(c)+4))
if L&2!=0{goto r
}
w=K
s:N=Fn37983(m,w,v,j<<1)
a=m.M
g=base.B2i32(base.B2i32(N==0)!=0)
a:O=Fn35521(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q=Fn35521(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
m.G0=b+144
return g&1
c:A=2
*_u16(a,uint32(c)+4)=uint16(A)
goto f
d:n=l&31|e<<5
goto e
g:E=2
*_u16(a,uint32(d)+4)=uint16(E)
goto j
h:p=o&31|f<<5
goto i
k:G=int32(*_u16(a,uint32(d)+4))
g=G
goto a
l:j=H
goto m
n:u=I
goto o
p:v=b+18
goto q
r:w=b+82
goto s
b:return 0
}
func Fn32842(m*base.Module,l0 int32){a:=m.M
var e,j,k,l,f,g,b,h,n,c,o,p,q,r,d,i int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
_,_,_,_,_,_=v,x,z,B,D,F
e=0
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
f= *_i32(a,uint32(l0)+1216)
if 0<f{goto d
}
e:s=int32(*_u8(a,uint32(l0)+1228))
if s!=0{goto f
}
b:v=Fn32845(m,l0+376)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+304)=25864188
x=Fn35521(m,l0+308)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+232)=25864188
z=Fn35521(m,l0+236)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+156)=25864188
B=Fn35521(m,l0+160)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+80)=25864188
D=Fn35521(m,l0+84)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+4)=25864188
F=Fn35521(m,l0+8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=m.G0
m.G0=H+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g=f
b=e
h=e
g:n= *_i32(a,uint32(l0)+1220)
c= *_i32(a,uint32(n+b))
if c!=0{goto h
}
d=g
i:i=h+1
if i<d{g=d
b=b+4
h=i
goto g
}
goto e
h:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,c)
a=m.M
q=m.ExcPending
if q==0{r= *_i32(a,uint32(l0)+1216)
d=r
goto i
}
a:return
f:t= *_i32(a,uint32(l0)+1220)
Fn34280(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn33155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,c int64
var j,f,k,l,h,b,n,o,e,p,q,r,i int32
_,_=k,q
g=0
*_i64(a,uint32(l0)+4)=g
j=2
*_u16(a,uint32(l0)+28)=uint16(j)
*_i32(a,uint32(l0)+20)=l1
*_i64(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+24)=26254004
*_i32(a,uint32(l0))=25875180
f=0
k=Fn34401(m,l0+88,9844351,f,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
h=0
*_i32(a,uint32(l0)+160)=h
d=0
*_i64(a,uint32(l0)+152)=d
*_i64(a,uint32(l0)+144)=d
*_i64(a,uint32(l0)+136)=d
*_i64(a,uint32(l0)+128)=d
if l1==h{goto c
}
o= *_i32(a,uint32(l0)+20)
e=o
d:if e!=0{goto e
}
b:q=Fn35554(m,l0+24)
a=m.M
r=m.ExcPending
if r==0{i=0
*_i32(a,uint32(l0)+156)=i
*_i32(a,uint32(l0)+124)=i
return l0
}
a:return 0
c:b=Fn34278(m,824)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto f
}
g: *_i32(a,uint32(l0)+20)=b
e=b
goto d
f:c=0
*_i64(a,uint32(b)+4)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=35253091565568
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+44)=c
*_i32(a,uint32(b)+52)= -1
*_i32(a,uint32(b))=25875116
goto g
e:p= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=p+1
goto b
goto b
}
func Fn33331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,z,A,i,t,u,j,d,v,k,B,C,D,l,e,n int32
var f,b,w,x,o,g,y,p,E,F,G,q,r,s,H,h int32
c=0
z= *_i32(a,uint32(l4))
if z<=c{goto e
}
f:return
e:A= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1))=A
i= *_i32(a,uint32(l3))
t= *_i32(a,uint32(l0)+72)
if t==0{f=i
b=c
goto a
}
if i<=0{f=i
b=c
goto a
}
u= *_i32(a,uint32(t)+4)
if u<=0{f=i
b=c
goto a
}
j=l2
d=c
g:v= *_i32(a,uint32(l0)+72)
k=0
if d<k{l=k
goto c
}
B= *_i32(a,uint32(v)+4)
if B<=d{l=k
goto c
}
C= *_i32(a,uint32(v)+12)
D= *_i32(a,uint32(C+d<<2))
l=D
c: *_i32(a,uint32(j))=l
e=d+1
n= *_i32(a,uint32(l3))
if n<=e{f=n
b=e
goto a
}
if e<u{j=j+4
d=e
goto g
}
f=n
b=e
a:w= *_i32(a,uint32(l0)+76)
if w==0{goto h
}
if f<=b{goto i
}
x= *_i32(a,uint32(w)+4)
if x<=0{goto j
}
o=l2+b<<2
g=0
k:y= *_i32(a,uint32(l0)+76)
p=0
if g<p{q=p
goto d
}
E= *_i32(a,uint32(y)+4)
if E<=g{q=p
goto d
}
F= *_i32(a,uint32(y)+12)
G= *_i32(a,uint32(F+g<<2))
q=G
d: *_i32(a,uint32(o))=q
r=g+1
s=r+b
H= *_i32(a,uint32(l3))
if H<=s{h=s
goto b
}
if r<x{o=o+4
g=r
goto k
}
h=s
b: *_i32(a,uint32(l3))=h
goto f
h:h=b
goto b
i:h=b
goto b
j:h=b
goto b
}
func Fn33718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,n,e,o,f,p,q,g,r,h,s,t,u int32
var v,i,w,x,y,c,z,d,A,B,C int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=25886628
Fn35368(m,28249164)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=Fn33719(m,l0,b,l1,l2,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
p= *_i32(a,uint32(l4))
if f<p{c=f
goto b
}
if e!=0{c=e
goto b
}
Fn33720(m,l0,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=Fn33719(m,l0,b,l1,l2,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
s= *_i32(a,uint32(l4))
if h<s{c=h
goto b
}
if g!=0{c=g
goto b
}
Fn33721(m,l0,l4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn33720(m,l0,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=1
*_u8(a,uint32(l0)+52)=uint8(v)
i=0
w= *_i32(a,uint32(l4))
if i<w{c=i
goto b
}
x=Fn33719(m,l0,b,l1,l2,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
b:z= *(*int32)(unsafe.Add(a,_consts[190]))
Fn37808(m,z)
a=m.M
*_i32(a,uint32(b))=25886628
d= *_i32(a,uint32(b)+12)
if d!=0{goto e
}
c:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn33914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,b,i,r,s,e,f,j,g,t,d,u,c,h,k,v int32
var w,x,l,n,y,z,A,o,p,B,C int32
_,_,_=v,y,B
q=m.G0
b=q-16
m.G0=b
i= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+16)
e=0
f=s
c:j=2
g=base.I32_div_s(e+f,j)
t= *_i32(a,uint32(i+g<<(uint(j)%32)))
d=t&16777215
u=base.B2i32(l1<d)
if l1<d{goto d
}
c=g
e:if u|base.B2i32(uint32(d)<uint32(l1))==0{goto f
}
if l1<d{goto g
}
h=f
h:if 1<h-c{e=c
f=h
goto c
}
f:k= *_i32(a,uint32(i+c<<2))
if l1!=k&16777215{goto i
}
x= *_i32(a,uint32(l0)+24)
l=int32(*_u16(a,uint32(x+c<<1)))
n=int32(uint32(k)>>24)
if n==0{goto j
}
A= *_i32(a,uint32(l0)+28)
o=1
p=A+l<<(uint(o)%32)
B=Fn35502(m,l2,p,0,n+o)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(b)+8)=p
a:m.G0=b+16
return
d:c=e
goto e
g:h=g
goto h
i:v=Fn35532(m,l2,l1)
a=m.M
w=m.ExcPending
if w==0{goto a
}
b:return
j: *_u16(a,uint32(b)+14)=uint16(l)
y=Fn35502(m,l2,b+14,0,1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
goto a
}
func Fn34086(m*base.Module,l0 int32){a:=m.M
var y,z,c,A,B,g,C,l,d,n,D,h,i,E,e,j int32
var o,p,q,r,s,t,b,F,f,u,G,H,I,J,K,v int32
var w,L,N,O,k,x,P int32
_,_=A,J
y=0
*_u8(a,uint32(l0)+261)=uint8(y)
z=int32(*_u8(a,uint32(l0)+260))
if z!=0{goto b
}
v=int32(*_u16(a,uint32(l0)+136))
if v&1!=0{goto c
}
O= *_i32(a,uint32(l0)+140)
k=base.I32_extend16_s(v)
if k<0{goto d
}
x=k>>5
e:if x!=0{goto f
}
g:return
b:c=l0+132
A=Fn35527(m,c,l0+68)
a=m.M
B=m.ExcPending
if B!=0{goto h
}
g=0
C= *_i32(a,uint32(l0)+140)
l=int32(*_i16(a,uint32(l0)+136))
if l<g{goto i
}
d=l>>5
j:n=int32(*_u16(a,uint32(c)+4))
if n&1!=0{goto k
}
D= *_i32(a,uint32(c)+16)
h=base.I32_extend16_s(n)
if h&2!=0{goto l
}
i=D
m:E= *_i32(a,uint32(c)+8)
if h<0{goto n
}
e=h>>5
o:if g<e{goto p
}
j=e
q:o=e-j
if d<o{goto r
}
p=o
s:q=0
if q<=d{goto t
}
r=q
u:s=Fn35769(m,i+j<<1,95,r)
a=m.M
if s!=0{goto v
}
t= -1
w:b=t
x:if 0<b{goto y
}
J=Fn35527(m,c,l0+196)
a=m.M
K=m.ExcPending
if K==0{return
}
h:return
i:d=C
goto j
k:b= -1
goto x
l:i=l0+138
goto m
n:e=E
goto o
p:j=g
goto q
r:p=d
goto s
t:r=p
goto u
v:t=(s-i)>>1
goto w
y:F= *_i32(a,uint32(l0)+140)
f=int32(*_i16(a,uint32(l0)+136))
if f<0{goto z
}
u=f>>5
A:if uint32(u)<=uint32(b){goto a
}
if uint32(b)<=1023{goto B
}
*_i32(a,uint32(l0)+140)=b
H=f|65504
*_u16(a,uint32(l0)+136)=uint16(H)
a:I=1
*_u8(a,uint32(l0)+261)=uint8(I)
return
z:u=F
goto A
B:G=f&31|b<<5
*_u16(a,uint32(l0)+136)=uint16(G)
goto a
c:w=l0+132
L=int32(*_u8(a,uint32(w)+4))
if L&1!=0{goto C
}
D:return
C:N=2
*_u16(a,uint32(w)+4)=uint16(N)
goto D
d:x=O
goto e
f:P=k&30
*_u16(a,uint32(l0)+136)=uint16(P)
goto g
}
func Fn34487(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,l,f,d,n,e,o,g,p,h,q,i,r,j,s,k int32
var t,b int32
a=0
l= *(*int32)(unsafe.Add(c,uint32(l0)+16))
f=int32(*(*int16)(unsafe.Add(c,uint32(l0)+12)))
if f<a{d=l
}else{d=f>>5
}
if uint32(d)<=uint32(l1){b=a
}else{n= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if f&2!=0{e=l0+14
}else{e=n
}
o=int32(*(*uint16)(unsafe.Add(c,uint32(e+l1<<1))))
if o&65503!=83{b=a
}else{g=l1+1
if uint32(d)<=uint32(g){b=a
}else{p=int32(*(*uint16)(unsafe.Add(c,uint32(e+g<<1))))
if p&65503!=69{b=a
}else{h=l1+2
if uint32(d)<=uint32(h){b=a
}else{q=int32(*(*uint16)(unsafe.Add(c,uint32(e+h<<1))))
if q&65503!=76{b=a
}else{i=l1+3
if uint32(d)<=uint32(i){b=a
}else{r=int32(*(*uint16)(unsafe.Add(c,uint32(e+i<<1))))
if r&65503!=69{b=a
}else{j=l1+4
if uint32(d)<=uint32(j){b=a
}else{s=int32(*(*uint16)(unsafe.Add(c,uint32(e+j<<1))))
if s&65503!=67{b=a
}else{k=l1+5
if uint32(d)<=uint32(k){b=a
}else{t=int32(*(*uint16)(unsafe.Add(c,uint32(e+k<<1))))
b=base.B2i32(t&65503==84)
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
}
return b
}
func Fn34495(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,d,i,j,k,l,n,o,p,q,r,s,t,e int32
var u,v,w,x,y,z,A,c,B,C,f,D,E,F,G int32
_=i
g= *_i32(a,uint32(l0))
if g<=0{goto b
}
c:return 0
b:b=Fn34278(m,56)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto d
}
*_i64(a,uint32(b)+44)=0
d=0
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b))=25935516
i=25898560
j= *(*int32)(unsafe.Add(a,_consts[191]))
*_u16(a,uint32(b)+4)=uint16(j)
k= *(*int32)(unsafe.Add(a,_consts[192]))
*_u16(a,uint32(b)+6)=uint16(k)
l= *(*int32)(unsafe.Add(a,_consts[193]))
*_u16(a,uint32(b)+8)=uint16(l)
n= *(*int32)(unsafe.Add(a,_consts[194]))
*_u16(a,uint32(b)+10)=uint16(n)
o= *(*int32)(unsafe.Add(a,_consts[195]))
*_u16(a,uint32(b)+12)=uint16(o)
p= *(*int32)(unsafe.Add(a,_consts[196]))
*_u16(a,uint32(b)+14)=uint16(p)
q= *(*int32)(unsafe.Add(a,_consts[197]))
*_u16(a,uint32(b)+16)=uint16(q)
r= *(*int32)(unsafe.Add(a,_consts[198]))
*_u16(a,uint32(b)+18)=uint16(r)
s= *(*int32)(unsafe.Add(a,_consts[199]))
*_u16(a,uint32(b)+20)=uint16(s)
t= *(*int32)(unsafe.Add(a,_consts[200]))
*_u16(a,uint32(b)+22)=uint16(t)
*_i32(a,uint32(b)+32)=25898648
*_i32(a,uint32(b)+36)=25898688
*_i32(a,uint32(b)+40)=25914528
e=int32(*(*uint16)(unsafe.Add(a,_consts[201])))
*_u16(a,uint32(b)+26)=uint16(e)
u= *(*int32)(unsafe.Add(a,_consts[202]))
*_u16(a,uint32(b)+28)=uint16(u)
v= *(*int32)(unsafe.Add(a,_consts[203]))
*_u16(a,uint32(b)+30)=uint16(v)
w=int32(uint32(e)>>3)-65
*_u16(a,uint32(b)+24)=uint16(w)
x= *_i32(a,uint32(l0))
if 0<x{goto e
}
c=Fn34278(m,44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c!=0{goto f
}
*_i32(a,uint32(l0))=7
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G==0{goto c
}
a:return 0
d: *_i32(a,uint32(l0))=7
return 0
e:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
f: *_i32(a,uint32(c)+8)=b
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+20)=b
C=0
*_u8(a,uint32(c)+12)=uint8(C)
f=25915012
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c)+28)=b
*_i32(a,uint32(c)+16)=25914872
*_i32(a,uint32(c)+36)=b
*_i32(a,uint32(c)+24)=25915152
D=1
*_u8(a,uint32(c)+40)=uint8(D)
*_i32(a,uint32(c)+32)=f
return c
}
func Fn34932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,f,j,c,k,l,g,h,d,n,b int32
e= -1
if l1==0{b=e
goto a
}
i= *_i32(a,uint32(l1))
if 0<i{b=e
goto a
}
if 1114112<=uint32(l0){goto c
}
if uint32(l0)<=55295{c=int32(uint32(l0)>>4)&268435454+26129888
goto b
}
if uint32(l0)<56320{goto d
}
f=0
e:if uint32(l0)<=65535{c=int32(uint32(l0)>>4)&268435454+f+26129888
goto b
}
j=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[204])))
c=int32(uint32(l0)>>4)&126+j<<1+26129888
b:k=int32(*_u16(a,uint32(c)))
l=int32(*_u16(a,uint32(k<<3+l0&31<<1)+uint32(_consts[205])))
g= *_i32(a,uint32(l<<2)+uint32(_consts[206]))
h=g&1023
d=g&4095
if uint32(d)<1024{b=h
goto a
}
if uint32(d)<2048{goto f
}
if uint32(d)<3072{goto g
}
n=int32(*_u16(a,uint32(h<<1)+uint32(_consts[207])))
b=n
a:return b
c: *_i32(a,uint32(l1))=1
return-1
d:f=640
goto e
f:return 0
g:return 1
}
func Fn35211(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int32
c= *_i32(a,uint32(l1))
if c<=0{goto b
}
c:return
b:if l0==0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
d=int32(*_u8(a,uint32(b)+2))
if d!=218{goto a
}
e=int32(*_u8(a,uint32(b)+3))
if e!=39{goto a
}
f=int32(*_u8(a,uint32(b)+8))
if f!=0{goto a
}
g=int32(*_u8(a,uint32(b)+9))
if g!=0{goto a
}
h=int32(*_u8(a,uint32(b)+12))
switch h-67{case 0:goto d
default:case 17:goto e
}
a: *_i32(a,uint32(l1))=3
Fn35230(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
goto c
e:o=int32(*_u8(a,uint32(b)+13))
if o!=111{goto a
}
p=int32(*_u8(a,uint32(b)+14))
if p!=67{goto a
}
q=int32(*_u8(a,uint32(b)+15))
if q!=80{goto a
}
r=int32(*_u8(a,uint32(b)+16))
if r!=1{goto a
}
*_i32(a,uint32(l0))=26244400
s=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+s
return
d:i=int32(*_u8(a,uint32(b)+13))
if i!=109{goto a
}
j=int32(*_u8(a,uint32(b)+14))
if j!=110{goto a
}
k=int32(*_u8(a,uint32(b)+15))
if k!=68{goto a
}
l=int32(*_u8(a,uint32(b)+16))
if l!=1{goto a
}
*_i32(a,uint32(l0))=26244392
n=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(l0)+8)=b+n
return
f:return
}
func Fn35272(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,r,h,i,j,k,l,c,d,n,e,s,o,f,t,p int32
var g,q int32
if l2<=0{goto a
}
if l2&1!=0{goto c
}
j=l0
k=l1
l=l2
d:if l2==1{goto a
}
c=j
d=k
n=l+2
e:e=int32(*_u16(a,uint32(c)))
if uint32(e)<=127{goto f
}
g:o=0
h: *_u8(a,uint32(d))=uint8(o)
f=int32(*_u16(a,uint32(c+2)))
if uint32(f)<=127{goto i
}
b:p=0
j: *_u8(a,uint32(d+1))=uint8(p)
g=2
q=n-g
if g<q{c=c+4
d=d+g
n=q
goto e
}
a:return
c:b=int32(*_u16(a,uint32(l0)))
if uint32(b)<=127{goto k
}
l:h=0
m: *_u8(a,uint32(l1))=uint8(h)
i=1
j=l0+2
k=l1+i
l=l2-i
goto d
k:r= *_i32(a,uint32(int32(uint32(b)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(r)>>(uint(b)%32))&1!=0{h=b
goto m
}
goto l
f:s= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(s)>>(uint(e)%32))&1!=0{o=e
goto h
}
goto g
i:t= *_i32(a,uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[189]))
if int32(uint32(t)>>(uint(f)%32))&1!=0{p=f
goto j
}
goto b
goto b
}
func Fn35345(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,o,d,e,p,i,f,j,k,q,r,s,t,u,b int32
var v,l,w,x,y,z,n,A,g int32
_=y
h=0
c= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
if c==o{goto e
}
f:b=Fn34278(m,56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto g
}
b:n= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=n+1
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(A+n<<2))=b
g=b
c:return g
e:if c==8{goto h
}
d=c<<1
i:if d<=0{g=h
goto c
}
e=Fn34278(m,d<<2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{g=h
goto c
}
if c<=0{goto d
}
i= *_i32(a,uint32(l0)+8)
if c<i{goto j
}
f=i
k:if f<d{goto l
}
j=d
m:k=j<<2
if k==0{goto d
}
q= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,q,k)
d:r=int32(*_u8(a,uint32(l0)+12))
if r!=0{goto n
}
o:u=1
*_u8(a,uint32(l0)+12)=uint8(u)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=e
goto f
h:d=32
goto i
a:return 0
j:f=c
goto k
l:j=f
goto m
n:s= *_i32(a,uint32(l0)+4)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto o
g:l=0
*_i32(a,uint32(b)+52)=l
*_u16(a,uint32(b)+8)=uint16(l)
*_i32(a,uint32(b))=b+9
*_i32(a,uint32(b)+4)=40
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(l1)+52)
y=Fn34270(m,b,w,x,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn35392(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,I,q,f,r,d,s,t,u,v,J,w,g,l,K,x int32
var h,y,z,A,B,L,C,i,n,N,D,j,e,o,E,O int32
var P,Q,R,S,c,T,U,V,k,F,W,X,Y,Z,aa,b int32
var G,H int32
p=0
I= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(I)+24)
if q<=p{goto f
}
f=l0+8
r=q
d=p
g:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(f))
u=t+1
v= *_i32(a,uint32(s)+28)
if v<=u{goto h
}
J= *_i32(a,uint32(s))
w=12
g=J+t*w+w
l=u
i:K= *_i32(a,uint32(g))
if 0<=K{goto j
}
x=l+1
if x<v{g=g+12
l=x
goto i
}
h=0
b:if h==0{goto k
}
e=h
l:if l1!=0{goto c
}
o= *_i32(a,uint32(e)+4)
E= *_i32(a,uint32(e)+8)
O= *_i32(a,uint32(E)+4)
if O==0{goto m
}
n:Q=int32(*_u8(a,uint32(E)+8))
if Q==0{goto c
}
R= *_i32(a,uint32(o)+4)
if R!=1{b=d
goto a
}
S= *_i32(a,uint32(o)+8)
if S!=0{b=d
goto a
}
c:c= *_i32(a,uint32(e)+4)
T= *_i32(a,uint32(l0)+4)
Fn35261(m,T,e)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
V= *_i32(a,uint32(c)+4)
k=1
F=V-k
*_i32(a,uint32(c)+4)=F
if F!=0{b=k
goto a
}
W= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=W-1
X= *_i32(a,uint32(c)+8)
if X==0{goto o
}
*_i32(a,uint32(c)+12)=0
b=k
a:G=r-1
if G!=0{r=G
d=b
goto g
}
H=b
p:return base.I32_extend8_s(H)
f:return 0
h:h=0
goto b
j: *_i32(a,uint32(f))=l
h=g
goto b
k: *_i32(a,uint32(l0)+8)= -1
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(f))
A=z+1
B= *_i32(a,uint32(y)+28)
if B<=A{goto q
}
L= *_i32(a,uint32(y))
C=12
i=L+z*C+C
n=A
r:N= *_i32(a,uint32(i))
if 0<=N{goto s
}
D=n+1
if D<B{i=i+12
n=D
goto r
}
j=0
e:if j==0{H=d
goto p
}
e=j
goto l
q:j=0
goto e
s: *_i32(a,uint32(f))=n
j=i
goto e
m:P= *_i32(a,uint32(l0)+40)
if o==P{b=d
goto a
}
goto n
d:return 0
o:Y= *_i32(a,uint32(c))
Z= *_i32(a,uint32(Y)+4)
m.T0[Z].(func(*base.Module,int32))(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
b=k
goto a
}
func Fn35405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,n,g,h,i,c,d,o,p,q,r,j,s,k,t int32
var u,e,v,l,w int32
f=1114113
if f<=l1{goto e
}
b=l1
f:n= *_i32(a,uint32(l0)+12)
if n<b{goto g
}
h:return 1
e:b=f
goto f
g:if l1<=24{c=b+25
goto b
}
if uint32(l1)<=2500{c=b*5
goto b
}
g=1114113
h=b<<1
if uint32(g)<=uint32(h){goto i
}
i=h
j:c=i
b:d=Fn34278(m,c<<2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto k
}
e= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+16)
l=v<<2
if l!=0{goto l
}
m:if l0+52!=e{goto n
}
c: *_i32(a,uint32(l0)+12)=c
*_i32(a,uint32(l0)+8)=d
goto h
i:i=g
goto j
a:return 0
k:p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+48)
if p|q!=0{goto d
}
r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(r))=1114112
*_i32(a,uint32(l0)+16)=1
j= *_i32(a,uint32(l0)+36)
if j!=0{goto o
}
p:k= *_i32(a,uint32(l0)+44)
if k==0{goto d
}
Fn35875(m,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d:u=1
*_u8(a,uint32(l0)+20)=uint8(u)
return 0
o:Fn34280(m,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto p
l:base.MemoryCopy(m,d,e,l)
goto m
n:Fn34280(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn35420(m*base.Module,l0 int32)int32{a:=m.M
var c,i,j,e,k,l,n,b,o,p,z,A,B,q,C,D int32
var E,F,G,f,g,r,s,d,t,u,H,I,v,w,h,x int32
var J,y int32
c=0
i= *_i32(a,uint32(l0)+16)
j=2
e=base.I32_div_s(i,j)
if i<j{h=c
goto a
}
k=3
l=e&k
n= *_i32(a,uint32(l0)+8)
if uint32(k)<=uint32(e-1){goto b
}
r=c
s=c
c:d=n+s<<3
t=r
u=l
d:H= *_i32(a,uint32(d+4))
I= *_i32(a,uint32(d))
v=H+t-I
w=u-1
if w!=0{d=d+8
t=v
u=w
goto d
}
h=v
a:x= *_i32(a,uint32(l0)+44)
if x!=0{goto e
}
y=c
f:return y+h
b:b=n
o=c
p=c
g:z= *_i32(a,uint32(b+28))
A= *_i32(a,uint32(b+20))
B= *_i32(a,uint32(b+12))
q=4
C= *_i32(a,uint32(b+q))
D= *_i32(a,uint32(b+24))
E= *_i32(a,uint32(b+16))
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b+8))
f=z+(A+(B+(C+o)))-(D+(E+(F+G)))
g=p+q
if e&1073741820!=g{b=b+32
o=f
p=g
goto g
}
if l==0{h=f
goto a
}
r=f
s=g
goto c
e:J= *_i32(a,uint32(x)+4)
y=J
goto f
}
func Fn35449(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,l,n,o,f,b,p,c,d,g,q,r,h,s int32
var t,e,u,v,w,x,y int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+48)
if l|n!=0{goto a
}
o=int32(*_u8(a,uint32(l0)+20))
if o&1!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
b=l0+52
if f!=b{goto e
}
f:c= *_i32(a,uint32(l0)+8)
if c==b{goto b
}
d= *_i32(a,uint32(l0)+16)
if d<=25{goto g
}
r= *_i32(a,uint32(l0)+12)
if r<=d+7{goto b
}
h=Fn34279(m,c,d<<2)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if h==0{goto b
}
*_i32(a,uint32(l0)+8)=h
t= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+12)=t
b:e= *_i32(a,uint32(l0)+44)
if e==0{goto a
}
u= *_i32(a,uint32(e)+4)
if u!=0{goto a
}
v= *_i32(a,uint32(e))
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32))(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(l0)+44)=0
a:y=m.G0
m.G0=y+32
return l0
d:base.Wasm_trap_unreachable()
for{}
e:Fn34280(m,f)
a=m.M
p=m.ExcPending
if p==0{*_i64(a,uint32(l0)+28)=0
goto f
}
c:return 0
g:g=d<<2
if g!=0{goto h
}
i:Fn34280(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(l0)+12)=25
*_i32(a,uint32(l0)+8)=b
goto b
h:base.MemoryCopy(m,b,c,g)
goto i
}
func Fn35795(m*base.Module,l0 int32)int32{a:=m.M
var e,l,n,o,p,q,r,c,f,b,g,s,t,u,v,w int32
var x,y,z,A,h,B,C,D,E,F,d,i,j int32
var G,k int64
e= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l0)+44)
if e==l{goto b
}
c=e
c:f= *_i32(a,uint32(l0)+48)
b=int32(*_u16(a,uint32(f+c<<1)))
if b&64512!=55296{goto d
}
g=c+1
s= *_i32(a,uint32(l0)+44)
if g<s{goto e
}
k= *_i64(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+52)
v= *_i32(a,uint32(u)+24)
w=m.T0[v].(func(*base.Module,int32,int64,int32)int32)(m,l0,k,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
h=0
g:B= *_i32(a,uint32(l0)+52)
C= *_i32(a,uint32(B)+24)
D=m.T0[C].(func(*base.Module,int32,int64,int32)int32)(m,l0,k,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+40)=F-1
if D==0{j= -1
goto h
}
d=h
i:if d&64512==56320{goto j
}
i=b
k:j=i
h:return j
b:G= *_i64(a,uint32(l0)+16)
n= *_i32(a,uint32(l0)+52)
o= *_i32(a,uint32(n)+24)
p=m.T0[o].(func(*base.Module,int32,int64,int32)int32)(m,l0,G,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto l
}
r= *_i32(a,uint32(l0)+40)
c=r
goto c
a:return 0
l:return-1
d:return b
e:t=int32(*_u16(a,uint32(f+g<<1)))
d=t
goto i
f:y= *_i32(a,uint32(l0)+48)
z= *_i32(a,uint32(l0)+40)
A=int32(*_u16(a,uint32(y+z<<1)))
h=A
goto g
j:i=b<<10+d-56613888
goto k
}
func Fn35817(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,W,j,X,b,u,Y,h,e,v,Z,k,w,aa,x,y int32
var ab,ac,z,l,c,f,A,ad,n,B,ae,C,D,af,ag,E int32
var o,F,d,g,ah,G,H,ai,I,i,J,K,p,L,N,O int32
var P,q,Q,r,R,S,T,U,s int32
var V int64
t=0
W=m.G0
j=W-16
m.G0=j
X= *_i32(a,uint32(l5))
if t<X{s=t
goto c
}
b= *_i32(a,uint32(l0)+60)
u=int32(*_i16(a,uint32(b)+4))
Y= *_i32(a,uint32(b)+8)
if 0<=l4{goto h
}
i: *_i32(a,uint32(l5))=1
d:if base.B2i32(l1<=l2)&base.B2i32(0<=l1)==0{goto j
}
if u<0{goto k
}
h=u>>5
l:V=base.I64_extend_i32_s(h)
if l1<V{goto m
}
c=h
n:if l2<V{goto o
}
F=h
p:d=F-c
if l3==0{r=c
goto e
}
if l4<=0{r=c
goto e
}
if d<l4{goto q
}
g=l4
r:ah= *_i32(a,uint32(b)+16)
G=int32(*_u16(a,uint32(b)+4))
if G&2!=0{goto s
}
H=ah
t:ai= *_i32(a,uint32(b)+8)
I=base.I32_extend16_s(G)
if I<0{goto u
}
i=I>>5
v:if c<i{goto w
}
J=i
x:K=0
if K<=c{goto y
}
p=K
z:L=H+p<<1
if l3==L{goto b
}
N=i-p
if g<N{goto A
}
O=N
B:P=0
if P<=g{goto C
}
q=P
D:if q<=0{goto b
}
Q=q<<1
if Q==0{goto b
}
base.MemoryCopy(m,l3,L,Q)
b: *_i32(a,uint32(j)+12)=l3
r=c+g
e: *_i32(a,uint32(l0)+40)=r
if l5==0{goto a
}
if d<0{goto a
}
R= *_i32(a,uint32(l5))
if 0<R{goto a
}
if d<l4{goto E
}
if l4==d{goto F
}
T=15
G:U=T
H: *_i32(a,uint32(l5))=U
a:s=d
c:m.G0=j+16
return s
h:if l3!=0{goto d
}
if l4==0{goto d
}
goto i
j: *_i32(a,uint32(l5))=8
s=0
goto c
k:h=Y
goto l
m:e=base.I32_wrap_i64(l1)
v=0
Z= *_i32(a,uint32(b)+8)
k=int32(*_i16(a,uint32(b)+4))
if k<v{goto I
}
w=k>>5
J:if uint32(e)<uint32(w){goto K
}
z=v
L:l=z
f:c=l
goto n
I:w=Z
goto J
K:if e<=0{goto M
}
aa= *_i32(a,uint32(b)+16)
if k&2!=0{goto N
}
x=aa
O:y=e<<1+x
ab=int32(*_u16(a,uint32(y)))
if ab&-1024!=56320{goto P
}
ac=int32(*_u16(a,uint32(y-2)))
z=e-base.B2i32(ac&64512==55296)
goto L
M:l=e
goto f
N:x=b+6
goto O
P:l=e
goto f
o:f=base.I32_wrap_i64(l2)
A=0
ad= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<A{goto Q
}
B=n>>5
R:if uint32(f)<uint32(B){goto S
}
E=A
T:o=E
g:F=o
goto p
Q:B=ad
goto R
S:if f<=0{goto U
}
ae= *_i32(a,uint32(b)+16)
if n&2!=0{goto V
}
C=ae
W:D=f<<1+C
af=int32(*_u16(a,uint32(D)))
if af&-1024!=56320{goto X
}
ag=int32(*_u16(a,uint32(D-2)))
E=f-base.B2i32(ag&64512==55296)
goto T
U:o=f
goto g
V:C=b+6
goto W
X:o=f
goto g
q:g=d
goto r
s:H=b+6
goto t
u:i=ai
goto v
w:J=c
goto x
y:p=J
goto z
A:O=g
goto B
C:q=O
goto D
E:S=0
*_u16(a,uint32(l3+d<<1))=uint16(S)
if R== -124{U=S
goto H
}
goto a
F:T= -124
goto G
}
func Fn35921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,b,j,c,k,d,l,n,o,e,p,q,f,r,g,s int32
var t,h,u,v int32
var w int64
i=l1
if l0!=0{goto d
}
Fn37790(m,9260954,9123318,487,8895272)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9260532,9123318,488,8895272)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if l4==0{goto e
}
b=Fn36087(m,16,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto f
}
h= -10
g:return h
a:return 0
f: *_u8(a,uint32(b)+12)=uint8(i)
c=Fn36095(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b))=c
if c==0{goto h
}
if l2==0{goto b
}
o= *_i32(a,uint32(l2)+4)
if o==0{goto b
}
e=b+4
if l3!=0{goto i
}
w= *_i64(a,uint32(l2))
*_i64(a,uint32(e))=w
b: *_i32(a,uint32(l4))=b
h=0
goto g
h:d= *_i32(a,uint32(b)+8)
if d!=0{goto j
}
k:Fn36083(m,b,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return-10
j:Fn36083(m,d,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto k
i:Fn36093(m,e,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+8)
if q!=0{goto b
}
f= *_i32(a,uint32(b))
if f==0{goto c
}
Fn36083(m,f,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g= *_i32(a,uint32(b)+8)
if g==0{goto c
}
Fn36083(m,g,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:Fn36083(m,b,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return-10
}
func Fn35983(m*base.Module,l0 int32,l1 int32)int32{j:=m.M
var b,f,g,c,d,e,h,a,i int32
b=0
if l0==b{goto c
}
f=1
if l1&f!=0{goto d
}
g=f
e:c=l0
d=b
f:e=int32(*(*uint8)(unsafe.Add(j,uint32(c))))
switch e{case 0:i=d
goto b
default:case 33,36,38,39,40,41,42,43,45,46,58,59,61,64,95,126:goto g
case 44:goto h
case 47:goto i
case 63:a=3
goto a
}
if base.B2i32(uint32(e-48)<10)|base.B2i32(uint32(e|32-97)<26)!=0{goto j
}
h=3
k:a=h
a:c=c+1
d=a+d
goto f
b:return i
c:i=b
goto b
d:g=3
goto e
g:a=1
goto a
i:a=l1|1
goto a
h:a=g
goto a
j:h=1
goto k
}
func Fn36089(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,g,n,o,p,q,b,r,s,c,d,h,i,t int32
var u,v,w,x,e,y,z,f,A,B int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
if l0==0{goto e
}
c=0
d= *(*int32)(unsafe.Add(a,_consts[208]))
h=base.B2i32(l2==c)|base.B2i32(d==c)
if l1==c{goto f
}
if h!=0{goto g
}
v= *_i32(a,uint32(d)+8)
w=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=w
h:if e!=0{f=e
goto c
}
y=Fn36077(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(y))=2
b:f=0
c:B=m.G0
m.G0=B+32
return f
d:base.Wasm_trap_unreachable()
for{}
i:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:if l1==0{goto b
}
if l2!=0{goto j
}
k:n=Fn38022(m,l1)
a=m.M
b=n
l:if b!=0{f=b
goto c
}
r=Fn36077(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(r))=2
goto b
m:o= *_i32(a,uint32(g))
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto l
j:g= *(*int32)(unsafe.Add(a,_consts[208]))
if g!=0{goto m
}
goto k
a:return 0
f:if h!=0{goto n
}
i= *_i32(a,uint32(d)+12)
if i==0{goto i
}
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
n:Fn38023(m,l0)
a=m.M
goto b
g:u=Fn38025(m,l0,l1)
a=m.M
e=u
goto h
}
func Fn36117(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,b,f,r,s,c,t,u,d,g,h,i,e,j int32
var v,k,l,n,w,x,y,z,A int32
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
b=q-160
m.G0=b
f= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(f)+8)
s= *_i32(a,uint32(r)+12)
c=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(u)+4)
if d&2!=0{goto c
}
d:m.G0=b+160
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:g= *_i32(a,uint32(l0)+12)
h= *(*int32)(unsafe.Add(a,_consts[45]))
if c<0{goto e
}
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=g
Fn36079(m,2,d,9763937,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+4)
Fn36080(m,2,z,l1,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[45]))=h
goto d
e:i=b+32
e=Fn37789(m,h)
a=m.M
j=Fn37997(m,e)
a=m.M
if 128<=uint32(j){goto g
}
k=j+1
if k!=0{goto h
}
i:l=0
j: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=g
if l!=0{goto k
}
n=b+32
l: *_i32(a,uint32(b)+8)=n
Fn36079(m,2,d,9733033,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
g:base.MemoryCopy(m,i,e,int32(127))
v=0
*_u8(a,uint32(b+159))=uint8(v)
l=68
goto j
h:base.MemoryCopy(m,i,e,k)
goto i
k:n=8646096
goto l
}
func Fn36118(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,b,f,r,s,c,t,u,d,g,h,i,e,j int32
var v,k,l,n,w,x,y,z,A int32
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
b=q-160
m.G0=b
f= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(f)+8)
s= *_i32(a,uint32(r)+16)
c=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(u)+4)
if d&2!=0{goto c
}
d:m.G0=b+160
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:g= *_i32(a,uint32(l0)+12)
h= *(*int32)(unsafe.Add(a,_consts[45]))
if c<0{goto e
}
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=g
Fn36079(m,2,d,9763964,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+4)
Fn36080(m,2,z,l1,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[45]))=h
goto d
e:i=b+32
e=Fn37789(m,h)
a=m.M
j=Fn37997(m,e)
a=m.M
if 128<=uint32(j){goto g
}
k=j+1
if k!=0{goto h
}
i:l=0
j: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=g
if l!=0{goto k
}
n=b+32
l: *_i32(a,uint32(b)+8)=n
Fn36079(m,2,d,9733005,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
g:base.MemoryCopy(m,i,e,int32(127))
v=0
*_u8(a,uint32(b+159))=uint8(v)
l=68
goto j
h:base.MemoryCopy(m,i,e,k)
goto i
k:n=8646096
goto l
}
func Fn36259(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,s,t,u,e,h,i,v,w,x,j,f,b,k,l,c int32
var d,n,y,z,A,B,C,D,E,F,o,p,G,q,r,H int32
g=0
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
if uint32(l1)<uint32(l2){goto e
}
f=g
f:b=26280688
k=8769213
g:l=int32(*_i16(a,uint32(b)+8))
if f!=l{goto a
}
if l<=0{goto c
}
c=l1
d=k
n=f+1
h:if uint32(l2)<=uint32(c){goto i
}
z= *_i32(a,uint32(l0)+20)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,c,l2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C=int32(*_u8(a,uint32(d)))
if A!=C{goto a
}
D= *_i32(a,uint32(l0))
E=m.T0[D].(func(*base.Module,int32)int32)(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
o=1
p=n-o
if uint32(o)<uint32(p){c=E+c
d=d+1
n=p
goto h
}
c:G= *_i32(a,uint32(b)+4)
r=G
j:H=m.G0
m.G0=H+32
return r
d:base.Wasm_trap_unreachable()
for{}
e:e=l1
h=g
k:i=h+1
v= *_i32(a,uint32(l0))
w=m.T0[v].(func(*base.Module,int32)int32)(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
j=w+e
if uint32(j)<uint32(l2){e=j
h=i
goto k
}
f=i
goto f
b:return 0
l:r= -223
goto j
a:q= *_i32(a,uint32(b)+12)
if q!=0{b=b+12
k=q
goto g
}
goto l
i:y=int32(*_u8(a,uint32(d)))
if y==0{goto c
}
goto a
goto a
}
func Fn36579(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,f,g,c,h,i,s,j,k,l,t,d,n,u,o int32
var e,p,q,v int32
r=m.G0
b=r-16
m.G0=b
f=l1* -559038737
g=base.I32_div_s(l1,int32(4))
if 7<=uint32(l1+3){c=l0
h=g
i=f
for{s= *_i32(a,uint32(c))
j=base.I32_rotl(base.I32_rotl(s*-862048943,int32(15))*461845907^i,int32(13))*5-430675100
k=h-1
if k!=0{c=c+4
h=k
i=j
continue
}
break
break
}
l=j
}else{l=f
}
t=m.G0
d=t-16
*_i32(a,uint32(d)+12)=0
n=l1&3
if n!=0{base.MemoryCopy(m,d+12,l0+g<<2,n)
}else{}
u= *_i32(a,uint32(d)+12)
o=l^base.I32_rotl(u*-862048943,int32(15))*461845907^l1
e=16
p=(int32(uint32(o)>>(uint(e)%32))^o)* -2048144789
q=(int32(uint32(p)>>13)^p)* -1028477387
*_i32(a,uint32(b+12))=int32(uint32(q)>>(uint(e)%32))^q
v= *_i32(a,uint32(b)+12)
m.G0=b+e
return v
}
func Fn36612(m*base.Module,l0 int32){a:=m.M
var e,c,f,g,d,h,i,b,l,n,o,j int32
var k int64
e= *_i32(a,uint32(l0)+296)
if e!=0{c=e
for{f= *_i32(a,uint32(c)+12)
Fn38023(m,c)
a=m.M
if f!=0{c=f
continue
}
break
break
}
}else{}
*_i64(a,uint32(l0)+296)=0
g= *_i32(a,uint32(l0)+740)
if g!=0{d=g
for{h= *_i32(a,uint32(d))
Fn38023(m,d)
a=m.M
if h!=0{d=h
continue
}
break
break
}
}else{}
i=l0+740
k=0
*_i64(a,uint32(i))=k
*_i64(a,uint32(l0)+752)=k
b=0
*_u8(a,uint32(i)+8)=uint8(b)
*_i32(a,uint32(l0)+860)=4096
*_i32(a,uint32(l0)+628)=b
l= *_i32(a,uint32(l0)+768)
Fn38023(m,l)
a=m.M
*_u8(a,uint32(l0)+660)=uint8(b)
*_u8(a,uint32(l0)+268)=uint8(b)
*_i32(a,uint32(l0)+768)=b
*_u8(a,uint32(l0)+638)=uint8(b)
*_i32(a,uint32(l0)+632)=b
n= *_i32(a,uint32(l0)+640)
Fn38023(m,n)
a=m.M
*_u8(a,uint32(l0)+216)=uint8(b)
*_i32(a,uint32(l0)+640)=b
o=int32(*_u8(a,uint32(l0)+184))
if o==b{*_i32(a,uint32(l0)+728)=0
j= *_i32(a,uint32(l0)+736)
if j!=0{Fn38023(m,j)
a=m.M
*_i32(a,uint32(l0)+736)=0
}else{}
*_i32(a,uint32(l0)+732)=0
}else{}
return
}
func Fn36643(m*base.Module,l0 int32){a:=m.M
var d,n,e,f,o,b,g,h,i,c,p,j,q,r,k,s int32
var t,u,v,w,l,x,y,z int32
d= *_i32(a,uint32(l0)+260)
if uint32(d-1)<6{goto b
}
if d==0{goto e
}
f=0
*_i32(a,uint32(l0)+284)=f
*_u16(a,uint32(l0)+280)=uint16(f)
o= *_i32(a,uint32(l0)+320)
if o!=0{goto c
}
*_i32(a,uint32(l0)+260)=0
return
b:return
c:b=l0+884
if b!=0{goto f
}
d: *_i32(a,uint32(l0)+896)=0
q= *_i32(a,uint32(l0)+840)
Fn36628(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
k=0
*_u8(a,uint32(l0)+844)=uint8(k)
*_i32(a,uint32(l0)+840)=k
s= *_i32(a,uint32(l0)+848)
Fn36628(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+848)=0
u= *_i32(a,uint32(l0)+276)
if u==2{goto g
}
h: *_i32(a,uint32(l0)+260)=1
return
e:n= *_i32(a,uint32(l0)+320)
if n==0{goto b
}
e=0
*_i32(a,uint32(l0)+284)=e
*_u16(a,uint32(l0)+280)=uint16(e)
*_i32(a,uint32(l0)+260)=7
goto c
f:g= *_i32(a,uint32(b))
if g!=26626304{goto i
}
i=256
c=Fn38022(m,i)
a=m.M
*_i32(a,uint32(b))=c
if c==0{goto j
}
p=0
*_u8(a,uint32(c))=uint8(p)
j=i
k: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=j
goto d
i:h=0
*_i32(a,uint32(b)+4)=h
*_u8(a,uint32(g))=uint8(h)
goto d
j: *_i32(a,uint32(b))=26626304
j=0
goto k
a:return
l:l=Fn36625(m,l0,11)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+840)=l
if l==0{goto m
}
*_i32(a,uint32(l0)+260)=2
goto b
g:v= *_i32(a,uint32(l0)+320)
w= *_i32(a,uint32(v))
if w!=4{goto l
}
goto h
m:Fn36713(m,l0,8402340,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn36633(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
}
func Fn36660(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,f,o,b,i,p,q,r,s,d,t,j,c,u,v int32
var w,x,y,g,z,e,h,k int32
*_i32(a,uint32(l1))=0
if l0!=0{goto d
}
k= -2
e:return k
d:l= *_i32(a,uint32(l0)+260)
if 2<=uint32(l-5){goto f
}
f=Fn36726(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f<0{e=f
goto b
}
b=f
g:if b==0{goto h
}
if 5<=uint32(b){goto i
}
x= *_i32(a,uint32(l0)+804)
Fn36707(m,l0,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j:g=Fn36726(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<=g{b=g
goto g
}
e=g
b:h=e
c:k=h
goto e
f:Fn36713(m,l0,8545051,0)
a=m.M
n=m.ExcPending
if n==0{return-2
}
a:return 0
h:i= -2
p=Fn36715(m,1,0,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{e=i
goto b
}
r=Fn36711(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if 0<=r{goto j
}
e=i
goto b
i:d=Fn38022(m,b-3)
a=m.M
*_i32(a,uint32(l1))=d
if d==0{goto k
}
j= *_i32(a,uint32(l0)+804)
c=b-4
if c!=0{goto l
}
m:v=0
*_u8(a,uint32(c+d))=uint8(v)
Fn36707(m,l0,j+c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=c
goto c
k:Fn36713(m,l0,8402340,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= -2
goto c
l:u= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,d,u+j,c)
goto m
}
func Fn36776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,g,q,r,h,s,e,b,t,f,c,u,i,j,k,v int32
var w,l,x,y,n,o,z,A,d int32
_=v
*_i32(a,uint32(l3))=0
p= *_i32(a,uint32(l2)+4)
if p==3{goto d
}
if l0!=0{goto e
}
o=0
f:z=Fn14053(m,o,l1,l2,l3)
a=m.M
A=m.ExcPending
if A!=0{goto g
}
d=z
a:return d
d:g= -4
q=Fn37997(m,l1)
a=m.M
if 107<uint32(q){d=g
goto a
}
r= *_i32(a,uint32(l2)+4)
if r!=3{d=g
goto a
}
h= *_i32(a,uint32(l2)+8)
s= *_i32(a,uint32(l2)+12)
e=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(32)))
b=Fn38022(m,e)
a=m.M
if b==0{goto b
}
t=int32(*_u8(a,uint32(b-4)))
if t&3==0{goto b
}
if e==0{goto b
}
base.MemoryFill(m,b,int32(0),e)
b:if b==0{d= -10
goto a
}
f=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(112)))
c=Fn38022(m,f)
a=m.M
if c==0{goto c
}
u=int32(*_u8(a,uint32(c-4)))
if u&3==0{goto c
}
if f==0{goto c
}
base.MemoryFill(m,c,int32(0),f)
c:if c==0{goto h
}
*_i32(a,uint32(b)+12)=s
if h!=0{goto i
}
i=6
j: *_i32(a,uint32(b)+8)=i
j=3
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(l3))=b
*_u16(a,uint32(c))=uint16(j)
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=112
k=c+2
v=Fn37985(m,k,l1)
a=m.M
w=int32(*_u8(a,uint32(l1)))
if w!=64{d=0
goto a
}
l=0
*_u8(a,uint32(k))=uint8(l)
x=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(b)+16)=x+2
return l
h:Fn38023(m,b)
a=m.M
return-10
i:i=h
goto j
e:y=int32(*_u8(a,uint32(l0)))
if y!=0{goto k
}
n=0
l:o=n
goto f
k:n=l0
goto l
g:return 0
}
func Fn36779(m*base.Module,l0 int32){a:=m.M
var f,n,c,g,b,h,o,p,d,i,q,r,s,t,j,u int32
var e,k,v,w,x,l,y,z,A,B,C,D,E,F,G int32
f=0
if l0==f{goto a
}
if l0==28253452{goto a
}
n=int32(*_u8(a,uint32(l0)+36))
if n&2!=0{goto c
}
d:b= *_i32(a,uint32(l0)+64)
if b!=0{goto e
}
f:o=int32(*_u8(a,uint32(l0)+24))
if o==1{goto g
}
h:G=int32(*_u8(a,uint32(l0)+36))
if G&1!=0{goto i
}
base.MemoryFill(m,l0,int32(0),int32(68))
a:return
c:c= *_i32(a,uint32(l0)+60)
if c!=0{goto j
}
k:goto d
j:g= *_i32(a,uint32(c))
if g!=26626304{goto l
}
m:Fn38023(m,c)
a=m.M
goto k
l:Fn38023(m,g)
a=m.M
goto m
e:if b!=0{goto n
}
o:goto f
n:h= *_i32(a,uint32(b))
if h!=26626304{goto p
}
q:Fn38023(m,b)
a=m.M
goto o
p:Fn38023(m,h)
a=m.M
goto q
g:p= *_i32(a,uint32(l0)+52)
d=p+4
i= *_i32(a,uint32(d))
if i!=26626304{goto r
}
s: *_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d))=26626304
q= *_i32(a,uint32(l0)+52)
Fn38023(m,q)
a=m.M
r= *_i32(a,uint32(l0)+48)
s= *_i32(a,uint32(r)+4)
Fn38023(m,s)
a=m.M
t=int32(*_u8(a,uint32(l0)+36))
if t&4==0{goto b
}
j=0
u= *_i32(a,uint32(l0)+32)
if u<j{goto b
}
e=j
k=f
t:v= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(v)+12)
x= *_i32(a,uint32(w+e))
Fn38023(m,x)
a=m.M
l=k+1
y= *_i32(a,uint32(l0)+32)
if l<=y{e=e+4
k=l
goto t
}
b:z= *_i32(a,uint32(l0)+48)
A= *_i32(a,uint32(z)+12)
Fn38023(m,A)
a=m.M
B= *_i32(a,uint32(l0)+48)
C= *_i32(a,uint32(B)+16)
Fn38023(m,C)
a=m.M
D= *_i32(a,uint32(l0)+48)
E= *_i32(a,uint32(D)+24)
Fn38023(m,E)
a=m.M
F= *_i32(a,uint32(l0)+48)
Fn38023(m,F)
a=m.M
goto h
r:Fn38023(m,i)
a=m.M
goto s
i:Fn38023(m,l0)
a=m.M
return
}
func Fn36804(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var l,n,a,c,e,d,f,t,u,o,v,p,w,i,j,k int32
var q,r,s,g,h int32
l=0
if l2<=l{goto c
}
a=l0
c=l1
e=l2
d=l
d:f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch f-142{case 0:goto e
case 1:goto f
default:}
if f==0{g=c
h=d
goto a
}
if base.I32_extend8_s(f)<0{goto g
}
i=f
j= -1
k=a+1
b: *(*int32)(unsafe.Add(b,uint32(c)))=i
q=d+1
r=c+4
s=e+j
if 0<s{a=k
c=r
e=s
d=q
goto d
}
g=r
h=q
a: *(*int32)(unsafe.Add(b,uint32(g)))=0
return h
c:n=0
*(*int32)(unsafe.Add(b,uint32(l1)))=n
return n
f:if uint32(e)<3{g=c
h=d
goto a
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
o=u<<8|9371648
*(*int32)(unsafe.Add(b,uint32(c)))=o
v=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
i=o|v
j= -3
k=a+3
goto b
e:if e==1{g=c
h=d
goto a
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
i=t|36352
j= -2
k=a+2
goto b
g:if e==1{g=c
h=d
goto a
}
p=f<<8
*(*int32)(unsafe.Add(b,uint32(c)))=p
w=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
i=p|w
j= -2
k=a+2
goto b
}
func Fn36805(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,c,b,g,j,d,k,x,y,z,A,l,n,B,C int32
var D,o,p,E,q,r,f,e,s,t,u,v,w,F int32
h=0
if l2<=h{goto b
}
c=l0
b=l1
g=h
j=l2+1
c:d= *_i32(a,uint32(c))
if d!=0{goto d
}
v=b
w=g
e:F=0
*_u8(a,uint32(v))=uint8(F)
return w
b:i=0
*_u8(a,uint32(l1))=uint8(i)
return i
d:k=int32(uint32(d)>>24)
if k!=0{goto f
}
n=int32(uint32(d)>>16)
if n!=0{goto g
}
p=int32(uint32(d)>>8)
if p!=0{goto h
}
*_u8(a,uint32(b))=uint8(d)
r=1
f=r
e=b+r
a:s=f+g
t=1
u=j-t
if t<u{c=c+4
b=e
g=s
j=u
goto c
}
v=e
w=s
goto e
f: *_u8(a,uint32(b))=uint8(k)
x=int32(*_u16(a,uint32(c)+2))
*_u8(a,uint32(b)+1)=uint8(x)
y= *_i32(a,uint32(c))
z=int32(uint32(y)>>8)
*_u8(a,uint32(b)+2)=uint8(z)
A= *_i32(a,uint32(c))
*_u8(a,uint32(b)+3)=uint8(A)
l=4
f=l
e=b+l
goto a
g: *_u8(a,uint32(b))=uint8(n)
B= *_i32(a,uint32(c))
C=int32(uint32(B)>>8)
*_u8(a,uint32(b)+1)=uint8(C)
D= *_i32(a,uint32(c))
*_u8(a,uint32(b)+2)=uint8(D)
o=3
f=o
e=b+o
goto a
h: *_u8(a,uint32(b))=uint8(p)
E= *_i32(a,uint32(c))
*_u8(a,uint32(b)+1)=uint8(E)
q=2
f=q
e=b+q
goto a
}
func Fn37120(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,e,h,b,c,i,j,r,k,s,l,t,n,u,o,v int32
var p,w,g,q,d,x,y,z int32
f=0
e= *_i32(a,uint32(l0)+32)
if e<=f{goto a
}
h= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(l1)+176)
if e!=1{goto b
}
q=f
c:d=h+q<<5
x= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=x+b
y= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=y+b
z= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=z+b
a:return
b:c=h
i=f
d:j=c+20
r= *_i32(a,uint32(j))
*_i32(a,uint32(j))=r+b
k=c+24
s= *_i32(a,uint32(k))
*_i32(a,uint32(k))=s+b
l=c+28
t= *_i32(a,uint32(l))
*_i32(a,uint32(l))=t+b
n=c+52
u= *_i32(a,uint32(n))
*_i32(a,uint32(n))=u+b
o=c+56
v= *_i32(a,uint32(o))
*_i32(a,uint32(o))=v+b
p=c+60
w= *_i32(a,uint32(p))
*_i32(a,uint32(p))=w+b
g=i+2
if e&2147483646!=g{c=c- -64
i=g
goto d
}
if e&1==0{goto a
}
q=g
goto c
}
func Fn37200(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ar,k,n,as,e,K,at,o,p,q,r,s,L,au,N,f int32
var t,u,v,O,av,P,g,w,x,y,Q,aw,R,h,ax,l int32
var ay,S,i,j,c,T,U,V,W,X,Y,z,Z,aa,A,ab int32
var ac,B,ad,ae,af,ag,C,D,E,F,ah,ai,G,aj,ak,al int32
var b,am,H,an,az,aA,aB,aC,aD,aE,ao,I,J,ap,aF,d int32
var aq,aG,aH,aI int32
ar=m.G0
k=ar-16
m.G0=k
if l0==0{goto a
}
n= *_i32(a,uint32(l1)+36)
if n==0{goto a
}
as= *_i32(a,uint32(l0)+204)
if as!=0{goto a
}
e= *_i32(a,uint32(l1)+20)
if e==0{goto k
}
o= *_i32(a,uint32(e)+36)
if n!=o{goto l
}
m:t= *_i32(a,uint32(e)+8)
if t==l2{goto n
}
if t==0{goto o
}
if l2==0{goto p
}
u=t
v=l2
q:O=int32(*_u8(a,uint32(u)))
av=int32(*_u8(a,uint32(v)))
if O!=av{goto r
}
P=1
if O!=0{u=u+P
v=v+P
goto q
}
g=1
c:if g!=0{goto a
}
w= *_i32(a,uint32(e)+8)
if w==l3{goto s
}
if w==0{goto t
}
if l3==0{goto u
}
x=w
y=l3
v:Q=int32(*_u8(a,uint32(x)))
aw=int32(*_u8(a,uint32(y)))
if Q!=aw{goto w
}
R=1
if Q!=0{x=x+R
y=y+R
goto v
}
h=1
d:if h!=0{goto a
}
h:ax= *_i32(a,uint32(l0)+172)
if ax==0{goto i
}
l=e
x:ay= *_i32(a,uint32(l)+4)
if ay==9{goto i
}
S= *_i32(a,uint32(l)+36)
if S!=0{goto y
}
z:aq= *_i32(a,uint32(l)+20)
if aq!=0{l=aq
goto x
}
i:aG= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(k))=aG
Fn37099(m,0,l0,l1,9724441,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto A
}
B:aI= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=aI+1
a:m.G0=k+16
return
k:K=0
Fn37099(m,K,l0,l1,9726195,K)
a=m.M
at=m.ExcPending
if at==0{goto B
}
A:return
l:if o==0{goto h
}
p= *_i32(a,uint32(o)+8)
q= *_i32(a,uint32(n)+8)
if p==q{goto C
}
if p==0{goto D
}
if q==0{goto E
}
r=p
s=q
F:L=int32(*_u8(a,uint32(r)))
au=int32(*_u8(a,uint32(s)))
if L!=au{goto G
}
N=1
if L!=0{r=r+N
s=s+N
goto F
}
f=1
e:if f==0{goto h
}
goto m
C:f=1
goto e
D:f=0
goto e
E:f=0
goto e
G:f=0
goto e
n:g=1
goto c
o:g=0
goto c
p:g=0
goto c
r:g=0
goto c
s:h=1
goto d
t:h=0
goto d
u:h=0
goto d
w:h=0
goto d
y:i= *_i32(a,uint32(l0)+172)
j= *_i32(a,uint32(S)+8)
c=0
if i==c{d=c
goto b
}
if j==0{d=c
goto b
}
T= *_i32(a,uint32(i)+4)
if T==0{d=c
goto b
}
U= *_i32(a,uint32(i)+16)
V=base.I32_rotl(U,int32(15))
W=U^15104
X=int32(*_u8(a,uint32(j)))
if X!=0{goto H
}
B=W
ad=V
I:ae= *_i32(a,uint32(i))
af=B*81
ag=7
C=5
D=base.I32_rotl(af+base.I32_rotl(ad+B*9,ag)*C,ag)*C
E=D^af+base.I32_rotl(D,int32(14))
F=E^D+base.I32_rotl(E,int32(26))
ah=F^E+base.I32_rotl(F,C)
ai=ah^F+base.I32_rotl(ah,int32(24))
G=T-1
aj=ai&G
ak=ae+aj*20
al= *_i32(a,uint32(ak))
if al==0{d=c
goto b
}
b=ak
am=al
H=0
J:if am!=ai|-2147483648{goto f
}
an= *_i32(a,uint32(b)+4)
az= *_i32(a,uint32(i)+12)
if az==0{goto g
}
if j!=an{goto g
}
aA= *_i32(a,uint32(b)+8)
if aA!=0{goto g
}
aB= *_i32(a,uint32(b)+12)
if aB==0{goto j
}
g:aC=Fn37990(m,an,j)
a=m.M
if aC!=0{goto f
}
aD= *_i32(a,uint32(b)+8)
if aD!=0{goto f
}
aE= *_i32(a,uint32(b)+12)
if aE==0{goto j
}
f:ao=H+(aj+1)
if ao&G!=0{goto K
}
I=ae
L:J= *_i32(a,uint32(I))
if J==0{d=c
goto b
}
ap=H+1
if uint32(ap)<=uint32((ao-J)&G){b=I
am=J
H=ap
goto J
}
d=c
b:if d!=0{goto a
}
goto z
H:Y=X
z=j+1
Z=W
aa=V
M:A=(Z+Y&255)*9
ab=base.I32_rotl(A+aa,int32(7))*5
ac=int32(*_u8(a,uint32(z)))
if ac!=0{Y=ac
z=z+1
Z=A
aa=ab
goto M
}
B=A
ad=ab
goto I
N:aF= *_i32(a,uint32(b)+16)
d=aF
goto b
j:goto N
K:I=b+20
goto L
}
func Fn37249(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,l,d,n,o,e,p,q,r,f,s,g,t,u,h int32
var v,w,x,y,z,i,A,j,B,C,D,c int32
k=m.G0
b=k-16
m.G0=b
if l3==0{goto d
}
l= *_i32(a,uint32(l2)+4)
if l!=1{goto e
}
o= *_i32(a,uint32(l2)+12)
if o!=0{goto f
}
q= *_i32(a,uint32(l3)+32)
r= *_i32(a,uint32(l3)+12)
f=Fn15371(m,q,r,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(l3)+36)
if g==0{goto g
}
t= *_i32(a,uint32(g)+8)
u= *_i32(a,uint32(g)+12)
h=Fn37183(m,l0,l1,t,u,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h!=0{i=h
goto c
}
w= *_i32(a,uint32(l3)+36)
x= *_i32(a,uint32(w)+8)
y= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=x
Fn37099(m,l0,0,l1,9821176,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=h
c:A= *_i32(a,uint32(l3)+8)
j=Fn15420(m,l2,i,A,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f==0{c=j
goto b
}
C= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[C].(func(*base.Module,int32))(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=j
b:m.G0=b+16
return c
d:c=0
goto b
e:d=0
Fn37099(m,l0,d,l1,9812562,d)
a=m.M
n=m.ExcPending
if n==0{c=d
goto b
}
a:return 0
f:e=0
Fn37099(m,l0,e,l1,9795347,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=e
goto b
g:i=0
goto c
}
func Fn37442(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,b,k,c,r,s,d,e,g,t,u,h,v,l,w,x int32
var f,i,y,z,j,A,n,o,p,B int32
q=m.G0
b=q-16
m.G0=b
k=b+4
*_i32(a,uint32(k)+8)=0
*_i64(a,uint32(k))=0
c=b+4
if l0==0{goto e
}
r=Fn37472(m,l0,0,0,-1,27962640,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
f:if d==0{goto g
}
l=Fn37443(m,d,l1,b+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l!=0{o=l
goto h
}
Fn37479(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f= *_i32(a,uint32(b+4))
i=0
if f<i{j=i
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[209]))
if y<=f{j=i
goto b
}
z= *_i32(a,uint32(f<<3)+uint32(_consts[210]))
j=z
b:switch j-1{case 0,2:goto i
default:}
j:if l2==0{goto c
}
n=f
k: *_i32(a,uint32(l2))=n
c:o=0
h:p=b+4
B= *_i32(a,uint32(p)+8)
Fn38023(m,B)
a=m.M
*_i32(a,uint32(p)+8)=0
m.G0=b+16
return o
e:if c!=0{goto l
}
m:d=0
goto f
l: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=18
goto m
a:return 0
g:e= *_i32(a,uint32(b+4))
g=0
if e<g{h=g
goto d
}
t= *(*int32)(unsafe.Add(a,_consts[209]))
if t<=e{h=g
goto d
}
u= *_i32(a,uint32(e<<3)+uint32(_consts[210]))
h=u
d:switch h-1{case 0,2:goto n
default:}
o:if l2!=0{n=e
goto k
}
goto c
n:v= *_i32(a,uint32(b+4)+4)
*(*int32)(unsafe.Add(a,_consts[45]))=v
goto o
i:A= *_i32(a,uint32(b+4)+4)
*(*int32)(unsafe.Add(a,_consts[45]))=A
goto j
}
func Fn37554(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,D,b,i,E,j,F,G,f,H,I,c,J,K,k,l int32
var L,N,n,O,P,Q,o,p,R,q,S,r,T,U,g,V int32
var W,d,s,t,u,v,w,X,Y,Z,e,x,y,z,A,B int32
var aa,ab,C int32
h=l1
for{D= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(l0)+20)
if uint32(D-b)<=2{i=1
*_i32(a,uint32(l0)+20)=b+i
E= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=E+i
}else{j= *_i32(a,uint32(l0)+48)
F= *_i32(a,uint32(l0)+64)
G= *_i32(a,uint32(l0))
f=G+b
H=int32(*_u8(a,uint32(f)+2))
I=int32(*_u8(a,uint32(f)))
c=2
J= *_i32(a,uint32(I<<(uint(c)%32))+uint32(_consts[211]))
K=int32(*_u8(a,uint32(f)+1))
k=J^K
l=j+F&(H<<8^k)<<(uint(c)%32)
L= *_i32(a,uint32(l)+uint32(_consts[178]))
N= *_i32(a,uint32(l0)+16)
n=N+b
*_i32(a,uint32(j+k&1023<<(uint(c)%32)))=n
*_i32(a,uint32(l)+uint32(_consts[178]))=n
O= *_i32(a,uint32(l0)+52)
P= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(O+P<<(uint(c)%32)))=L
Q= *_i32(a,uint32(l0)+20)
o=1
p=Q+o
*_i32(a,uint32(l0)+20)=p
R= *_i32(a,uint32(l0)+56)
q=R+o
S= *_i32(a,uint32(l0)+60)
if q!=S{r=q
}else{r=0
}
*_i32(a,uint32(l0)+56)=r
T= *_i32(a,uint32(l0)+16)
if T+p!= -1{}else{U= *_i32(a,uint32(l0)+60)
g=U^ -1
V= *_i32(a,uint32(l0)+84)
if V!=0{W= *_i32(a,uint32(l0)+48)
d=W
s=0
for{t= *_i32(a,uint32(d))
u=t-g
if uint32(u)<=uint32(t){v=u
}else{v=0
}
*_i32(a,uint32(d))=v
w=s+1
X= *_i32(a,uint32(l0)+84)
if uint32(w)<uint32(X){d=d+4
s=w
continue
}
break
break
}
}else{}
Y= *_i32(a,uint32(l0)+88)
if Y!=0{Z= *_i32(a,uint32(l0)+52)
e=Z
x=0
for{y= *_i32(a,uint32(e))
z=y-g
if uint32(z)<=uint32(y){A=z
}else{A=0
}
*_i32(a,uint32(e))=A
B=x+1
aa= *_i32(a,uint32(l0)+88)
if uint32(B)<uint32(aa){e=e+4
x=B
continue
}
break
break
}
}else{}
ab= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ab-g
}
}
C=h-1
if C!=0{h=C
continue
}
break
break
}
return
}
func Fn37557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,av,l,B,aw,N,ax,d,ay,az,c,aA,aB,O,P,aC int32
var C,Q,R,D,E,F,n,G,S,H,T,e,o,f,p,q int32
var r,s,U,h,V,i,aD,aE,t,I,j,aF,aG,W,b,X int32
var k,J,g,aH,aI,Y,Z,u,v,aa,ab,ac,ad,ae,w,x int32
var y,af,aJ,aK,ag,aL,ah,ai,aM,aj,aN,ak,aO,aP,K,aQ int32
var aR,z,al,am,an,ao,ap,aS,aT,aU,A,aq,ar,as,at,au int32
var aV,aW int32
L= *_i32(a,uint32(l0)+72)
av= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+20)
B=av-l
if uint32(L)<=uint32(B){d=L
goto b
}
if 2<=uint32(B){goto e
}
f:N=1
*_i32(a,uint32(l0)+20)=l+N
ax= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ax+N
return 0
b:ay= *_i32(a,uint32(l0)+48)
az= *_i32(a,uint32(l0))
c=az+l
aA=int32(*_u8(a,uint32(c)+1))
aB=int32(*_u8(a,uint32(c)))
O=ay+aA<<10+aB<<2
P= *_i32(a,uint32(O))
aC= *_i32(a,uint32(l0)+16)
C=aC+l
*_i32(a,uint32(O))=C
Q= *_i32(a,uint32(l0)+68)
R= *_i32(a,uint32(l0)+52)
D= *_i32(a,uint32(l0)+56)
E= *_i32(a,uint32(l0)+60)
F=0
n=R+D<<3
G=n+4
if Q==F{w=l1
x=n
y=G
goto a
}
S=C-P
if uint32(E)<=uint32(S){w=l1
x=n
y=G
goto a
}
H=P
T=Q
e=l1
o=1
f=S
p=n
q=G
r=F
s=F
g:if uint32(D)<uint32(f){goto h
}
U=0
i:h=R+(D-f+U)<<3
V=c-f
if uint32(s)<uint32(r){goto j
}
i=r
k:aD=int32(*_u8(a,uint32(V+i)))
aE=int32(*_u8(a,uint32(c+i)))
if aD!=aE{k=e
J=o
g=i
goto c
}
t=i+1
if uint32(t)<uint32(d){goto l
}
I=t
m:if uint32(d)<=uint32(t){b=I
goto d
}
j=t
n:aF=int32(*_u8(a,uint32(j+(c-f))))
aG=int32(*_u8(a,uint32(c+j)))
if aF==aG{goto o
}
b=j
d:if uint32(b)<=uint32(o){k=e
J=o
g=b
goto c
}
*_i32(a,uint32(e))=b
*_i32(a,uint32(e)+4)=f-1
X=e+8
if d==b{goto p
}
k=X
J=b
g=b
c:aH=int32(*_u8(a,uint32(g+V)))
aI=int32(*_u8(a,uint32(c+g)))
if uint32(aH)<uint32(aI){goto q
}
*_i32(a,uint32(q))=H
Z=h
u=p
v=h
aa=r
ab=g
r:ac=T-1
if ac==0{w=k
x=u
y=v
goto a
}
ad= *_i32(a,uint32(Z))
ae=C-ad
if uint32(ae)<uint32(E){H=ad
T=ac
e=k
o=J
f=ae
p=u
q=v
r=aa
s=ab
goto g
}
w=k
x=u
y=v
a:af=0
*_i32(a,uint32(y))=af
*_i32(a,uint32(x))=af
ag=w
s:aL= *_i32(a,uint32(l0)+20)
ah=1
ai=aL+ah
*_i32(a,uint32(l0)+20)=ai
aM= *_i32(a,uint32(l0)+56)
aj=aM+ah
aN= *_i32(a,uint32(l0)+60)
if aj!=aN{goto t
}
ak=0
u: *_i32(a,uint32(l0)+56)=ak
aO= *_i32(a,uint32(l0)+16)
if aO+ai== -1{goto v
}
w:return(ag-l1)>>3
e:aw= *_i32(a,uint32(l0)+80)
if aw!=1{d=B
goto b
}
goto f
p:aJ= *_i32(a,uint32(h))
*_i32(a,uint32(p))=aJ
aK= *_i32(a,uint32(h)+4)
*_i32(a,uint32(q))=aK
ag=X
goto s
h:U=E
goto i
j:i=s
goto k
l:I=d
goto m
o:W=j+1
if uint32(W)<uint32(d){j=W
goto n
}
b=I
goto d
q: *_i32(a,uint32(p))=H
Y=h+4
Z=Y
u=Y
v=q
aa=g
ab=s
goto r
t:ak=aj
goto u
v:aP= *_i32(a,uint32(l0)+60)
K=aP^ -1
aQ= *_i32(a,uint32(l0)+84)
if aQ!=0{goto x
}
y:aT= *_i32(a,uint32(l0)+88)
if aT!=0{goto z
}
A:aW= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aW-K
goto w
x:aR= *_i32(a,uint32(l0)+48)
z=aR
al=0
B:am= *_i32(a,uint32(z))
an=am-K
if uint32(an)<=uint32(am){goto C
}
ao=0
D: *_i32(a,uint32(z))=ao
ap=al+1
aS= *_i32(a,uint32(l0)+84)
if uint32(ap)<uint32(aS){z=z+4
al=ap
goto B
}
goto y
C:ao=an
goto D
z:aU= *_i32(a,uint32(l0)+52)
A=aU
aq=0
E:ar= *_i32(a,uint32(A))
as=ar-K
if uint32(as)<=uint32(ar){goto F
}
at=0
G: *_i32(a,uint32(A))=at
au=aq+1
aV= *_i32(a,uint32(l0)+88)
if uint32(au)<uint32(aV){A=A+4
aq=au
goto E
}
goto A
F:at=as
goto G
}
func Fn37850(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var s,j,e,k,b,l,n,c,f,h,o,t,p,q,r,i int32
var g,u,v,w,a int32
if l0==14{goto e
}
e=l0>>16
k=65535
b=l0&k
if b!=k{goto c
}
if 5<e{goto c
}
l= *(*int32)(unsafe.Add(d,uint32(l1+e<<2)))
if l!=0{goto f
}
n=9324597
g:return n
e:s= *(*int32)(unsafe.Add(d,uint32(l1)))
if s!=0{goto h
}
j=9272088
i:return j
h:j=9370927
goto i
c:c=9844351
switch e-1{case 0:goto j
case 1:goto k
default:a=c
case 3:goto l
case 4:goto m
}
a:return a
f:n=l+8
goto g
d:u=int32(*(*uint8)(unsafe.Add(d,uint32(g))))
if u==0{a=g
goto a
}
v= *(*int32)(unsafe.Add(d,uint32(l1+e<<2)))
w=Fn37851(m,g,v)
d=m.M
a=w
goto a
b:if b!=0{goto n
}
i=f
o:if e==1{a=i
goto a
}
g=i
goto d
m:if 3<uint32(b){a=c
goto a
}
f=26937136
goto b
l:if b==0{g=c
goto d
}
a=c
goto a
k:if 49<uint32(b){a=c
goto a
}
f=26936816
goto b
j:if 1<uint32(b){a=c
goto a
}
f=26936804
goto b
n:h=f
o=b
p:t=Fn37997(m,h)
d=m.M
p=1
q=t+h+p
r=o-p
if r!=0{h=q
o=r
goto p
}
i=q
goto o
}
func Fn37909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,j,G,H,k,l,d,e,n,o,p,I,q,r,f,s int32
var b,t,u,J,g,v,c,w,K,L,x,y,h,i,z,A int32
var B,N,C,D,O,E int32
switch l1-1{case 0:goto c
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
default:E=0
}
o:return E
n:E=base.B2i32(uint32(l0-48)<10)|base.B2i32(uint32(l0|32-97)<6)
goto o
m:O=Fn37841(m,l0,0)
a=m.M
return base.B2i32(O!=l0)
l:if l0==0{goto p
}
if l0!=0{goto q
}
B=26953888
N=Fn38009(m,B)
a=m.M
C=N<<2+B
r:D=base.B2i32(C!=0)
s:return D
k:if uint32(l0)<=131071{goto t
}
x=0
u:return x
j:if uint32(l0)<=254{goto v
}
g=1
if uint32(l0-57344)<8185{c=g
goto a
}
if uint32(l0)<8232{c=g
goto a
}
if uint32(l0-8234)<47062{c=g
goto a
}
v=65534
c=base.B2i32(l0&v!=v)&base.B2i32(uint32(l0-65532)<1048580)
a:w=c
w:return w
i:J=Fn37841(m,l0,1)
a=m.M
return base.B2i32(J!=l0)
h:if l0==0{goto x
}
if l0!=0{goto y
}
p=26953888
I=Fn38009(m,p)
a=m.M
q=I<<2+p
z:r=base.B2i32(q!=0)
A:if r!=0{goto B
}
if uint32(l0)<=254{goto C
}
f=1
if uint32(l0-57344)<8185{b=f
goto b
}
if uint32(l0)<8232{b=f
goto b
}
if uint32(l0-8234)<47062{b=f
goto b
}
s=65534
b=base.B2i32(l0&s!=s)&base.B2i32(uint32(l0-65532)<1048580)
b:t=b
D:u=base.B2i32(t!=0)
E:return u
g:return base.B2i32(uint32(l0-48)<10)
f:return base.B2i32(uint32(l0)<32)|base.B2i32(uint32(l0-127)<33)|base.B2i32(l0&-2==8232)|base.B2i32(uint32(l0-65529)<3)
e:return base.B2i32(l0==32)|base.B2i32(l0==9)
d:if uint32(l0)<=131071{goto F
}
k=base.B2i32(uint32(l0)<196606)
G:return k
c:if 10<=uint32(l0-48){goto H
}
j=1
I:return j
H:F=Fn37836(m,l0)
a=m.M
j=base.B2i32(F!=0)
goto I
F:G=int32(*_u8(a,uint32(int32(uint32(l0)>>8))+uint32(_consts[212])))
H=int32(*_u8(a,uint32(int32(uint32(l0)>>3)&31|G<<5)+uint32(_consts[212])))
k=int32(uint32(H)>>(uint(l0&7)%32))&1
goto G
x:r=0
goto A
y:l=26953884
J:d=l+4
e= *_i32(a,uint32(d))
if l0!=e{goto K
}
n=0
L:if n!=0{l=d
goto J
}
if e!=0{goto M
}
o=0
N:q=o
goto z
K:n=e
goto L
M:o=d
goto N
B:u=0
goto E
C:t=base.B2i32(32<uint32((l0+1)&127))
goto D
v:w=base.B2i32(32<uint32((l0+1)&127))
goto w
t:K=int32(*_u8(a,uint32(int32(uint32(l0)>>8))+uint32(_consts[213])))
L=int32(*_u8(a,uint32(int32(uint32(l0)>>3)&31|K<<5)+uint32(_consts[213])))
x=int32(uint32(L)>>(uint(l0&7)%32))&1
goto u
p:D=0
goto s
q:y=26953884
O:h=y+4
i= *_i32(a,uint32(h))
if l0!=i{goto P
}
z=0
Q:if z!=0{y=h
goto O
}
if i!=0{goto R
}
A=0
S:C=A
goto r
P:z=i
goto Q
R:A=h
goto S
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
