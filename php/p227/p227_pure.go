//go:build !arm64 && !amd64

package p227
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p226"
"unsafe"
)
func Fn300(m*base.Module,l0 int32){a:=m.M
var q,b,g,h,r,s,i,j,d,t,e,k,l,n,o,u int32
var v,w,c,x,f,y,z,p,A,B,C,D,E,F int32
q=m.G0
b=q-48
m.G0=b
*_i32(a,uint32(l0)+100)=0
g= *_i32(a,uint32(l0)+96)
h= *_i32(a,uint32(g)+8)
if h!=0{goto c
}
i=g
d:j= *_i32(a,uint32(i))
if j==0{goto e
}
c=Fn371(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(f)+8)=c
y=int32(*_u8(a,uint32(f)+25))
if y==0{goto f
}
g:B=int32(*_u8(a,uint32(l0)+88))
if B==0{goto b
}
Fn13803(m,l0+80)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
b:m.G0=b+48
return
h:D= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b))=D
E= *(*int32)(unsafe.Add(a,_consts[0]))
Fn13876(m,E,8638581,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
c:Fn369(m,h)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(l0)+96)
i=s
goto d
}
a:return
e:d= *(*int32)(unsafe.Add(a,_consts[1]))
t=int32(*_u8(a,uint32(d)))
if t==1{goto h
}
e=d
i:k=int32(*_u8(a,uint32(e)))
l= *_i32(a,uint32(e)+8)
if l==0{goto j
}
if k&255==2{e=l
goto i
}
j:n= *_i32(a,uint32(d)+4)
o= *(*int32)(unsafe.Add(a,_consts[0]))
if k&255!=1{goto k
}
v= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+20)=v
*_i32(a,uint32(b)+16)=n
Fn13876(m,o,8638687,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
k: *_i32(a,uint32(b)+32)=n
Fn13876(m,o,8638810,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f: *_i32(a,uint32(c)+196)=1
z= *_i32(a,uint32(f)+16)
base.MemoryCopy(m,c+72,z,int32(104))
p=0
*_i32(a,uint32(c)+204)=p
Fn387(m,c,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn390(m,c)
a=m.M
goto g
}
func Fn322(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,D,aq,g,ar,h,b,as,r,i,at,E,au,s,t,F int32
var G,H,j,I,k,J,av,aw,c,l,n,ax,u,o,ay,K int32
var az,v,w,L,N,O,p,P,q,Q,aA,x,R,aB,aC,y int32
var S,T,U,aD,V,aE,W,X,Y,aF,Z,aa,aG,z,A,ab int32
var e,f,B,ac,aH,ad,ae,af,ag,ah,d,C,ai,aj,ak,aI int32
var al,am,an,ao int64
ap= *_i32(a,uint32(l0)+28)
if ap!=2{goto i
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
as=int32(*_u8(a,uint32(l0)+56))
if as==8{goto j
}
y=b
k:S=1
if y!=0{goto l
}
T=S
U=h
m:W=T
X=U
Y=9
n:Fn11503(m,Y,W,0,18,X)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
return
i:D=2
Fn11502(m,D,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
ar=m.ExcPending
if ar==0{return
}
b:return
f:Fn11503(m,3,ai,aj,0,ak)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
return
c:ab=16
e=A-ab
f=z-ab
B=1
ac=int32(*_u8(a,uint32(f)+12))
aH=int32(*_u8(a,uint32(e)+12))
if aH==B{goto o
}
if ac&1!=0{d=B
goto a
}
an= *_i64(a,uint32(e))
ao= *_i64(a,uint32(f))
if uint64(an)<uint64(ao){goto p
}
if uint64(ao)<uint64(an){d=B
goto a
}
ag= *_i32(a,uint32(e)+8)
ah= *_i32(a,uint32(f)+8)
if uint32(ag)<uint32(ah){d= -1
goto a
}
d=base.B2i32(uint32(ah)<uint32(ag))
a:C=d
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
return
h:aG= *_i32(a,uint32(Z))
z=aG
A=aa
goto c
q:V=l0- -64
aE=int32(*_u8(a,uint32(l0)+72))
if aE==8{Z=V
aa=r
goto h
}
W=2
X=V
Y=9
goto n
l:aD= *_i32(a,uint32(y)+4)
ai=S
aj=aD+20
ak=h
goto f
j:r= *_i32(a,uint32(h))
if b==0{goto q
}
i= *_i32(a,uint32(r)+16)
if b!=i{goto r
}
c=b
l=r
s:n=l0- -64
ax=int32(*_u8(a,uint32(l0)+72))
if ax==8{goto t
}
x=c
u:R=2
if x==0{T=R
U=n
goto m
}
aB= *_i32(a,uint32(x)+4)
ai=R
aj=aB+20
ak=n
goto f
v:aC= *(*int32)(unsafe.Add(a,_consts[2]))
y=aC
goto k
r:at=int32(*_u8(a,uint32(b)+16))
if at&1!=0{goto w
}
H=i
x:j= *_i32(a,uint32(H)+8)
I=base.B2i32(j==b)
if j==b{k=I
goto d
}
if j!=0{H=j
goto x
}
k=I
d:J=k
y:if J==0{goto v
}
av= *_i32(a,uint32(h))
aw= *(*int32)(unsafe.Add(a,_consts[2]))
c=aw
l=av
goto s
w:E= *_i32(a,uint32(i)+312)
if E==0{goto z
}
au= *_i32(a,uint32(i)+328)
s=au
t=E-1
A:F= *_i32(a,uint32(s))
G=base.B2i32(F==b)
if F==b{k=G
goto d
}
if t!=0{s=s+4
t=t-1
goto A
}
k=G
goto d
z:J=0
goto y
t:u= *_i32(a,uint32(n))
if c==0{z=u
A=l
goto c
}
o= *_i32(a,uint32(u)+16)
if o==c{z=u
A=l
goto c
}
ay=int32(*_u8(a,uint32(c)+16))
if ay&1!=0{goto B
}
O=o
C:p= *_i32(a,uint32(O)+8)
P=base.B2i32(p==c)
if p==c{q=P
goto e
}
if p!=0{O=p
goto C
}
q=P
e:Q=q
D:if Q!=0{Z=n
aa=l
goto h
}
aA= *(*int32)(unsafe.Add(a,_consts[2]))
x=aA
goto u
B:K= *_i32(a,uint32(o)+312)
if K==0{goto E
}
az= *_i32(a,uint32(o)+328)
v=az
w=K-1
F:L= *_i32(a,uint32(v))
N=base.B2i32(L==c)
if L==c{q=N
goto e
}
if w!=0{v=v+4
w=w-1
goto F
}
q=N
goto e
E:Q=0
goto D
o:ad= -1
if ac&1==0{d=ad
goto a
}
al= *_i64(a,uint32(f))
am= *_i64(a,uint32(e))
if uint64(al)<uint64(am){d=ad
goto a
}
if uint64(am)<uint64(al){d=1
goto a
}
ae= *_i32(a,uint32(f)+8)
af= *_i32(a,uint32(e)+8)
if uint32(ae)<uint32(af){d= -1
goto a
}
C=base.B2i32(uint32(af)<uint32(ae))
goto g
p:C= -1
goto g
}
func Fn342(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var e,n,d,o,p,q,b,f,t,g,u,h,v,i,w,j int32
var x,r,c,s,k,l,y,z,A int32
var B int64
e= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(e)))
if uint32((n-58)&255)<=245{goto c
}
b=e
d:f=b+1
*_i32(a,uint32(l0))=f
t=int32(*_u8(a,uint32(b)+1))
if 9<uint32((t-48)&255){c=f
goto a
}
if uint32(l1)<2{c=f
goto a
}
g=b+2
*_i32(a,uint32(l0))=g
u=int32(*_u8(a,uint32(b)+2))
if 9<uint32((u-48)&255){c=g
goto a
}
if uint32(l1)<3{c=g
goto a
}
h=b+3
*_i32(a,uint32(l0))=h
v=int32(*_u8(a,uint32(b)+3))
if 9<uint32((v-48)&255){c=h
goto a
}
if uint32(l1)<4{c=h
goto a
}
i=b+4
*_i32(a,uint32(l0))=i
w=int32(*_u8(a,uint32(b)+4))
if 9<uint32((w-48)&255){c=i
goto a
}
if uint32(l1)<5{c=i
goto a
}
j=b+5
*_i32(a,uint32(l0))=j
x=int32(*_u8(a,uint32(b)+5))
if 9<uint32((x-48)&255){c=j
goto a
}
if uint32(l1)<6{c=j
goto a
}
r=b+6
*_i32(a,uint32(l0))=r
c=r
a:s=1
k=c-b
l=Fn11470(m,s,k+s)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if k!=0{goto e
}
f:B=Fn37979(m,l,0,10)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn11415(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return B
c:d=e+1
o=n
g:if o&255==0{goto h
}
*_i32(a,uint32(l0))=d
p=int32(*_u8(a,uint32(d)))
q=d+1
if uint32((p-58)&255)<246{d=q
o=p
goto g
}
b=q-1
goto d
h:return-9999999
b:return 0
e:base.MemoryCopy(m,l,b,k)
goto f
}
func Fn430(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,h,l,d,i,n,o,p,q,r,s,t,u,v,w int32
var x,y,j,k,z,A,f,g,B,C,D,E int32
var c int64
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
if l1!=0{goto c
}
g=0
*_i32(a,uint32(b)+48)=g
*_i32(a,uint32(b)+28)=g
*_i32(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=1
B=Fn15578(m,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=B
d:D= *(*int32)(unsafe.Add(a,_consts[3]))
Fn13516(m,D,e+-56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e:m.G0=b- -64
return
c:h=e+ -56
l=m.G0
d=l-16
m.G0=d
i= -1
if l1==0{f=i
goto b
}
if h==0{f=i
goto b
}
n= *_i32(a,uint32(l1)+40)
o= *_i32(a,uint32(l1)+36)
p= *_i32(a,uint32(l1)+32)
q= *_i32(a,uint32(l1)+28)
r= *_i32(a,uint32(l1)+24)
s= *_i32(a,uint32(l1)+20)
t= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(l1)+48)
y= *_i32(a,uint32(l1)+44)
j= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(d))=j
if j!=0{goto f
}
k=0
g:z=Fn15152(m,h,y,x,w,v,u,t,s,r,q,p,o,n,k,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=z
b:m.G0=d+16
if f==0{goto d
}
goto e
f:k=8635152
goto g
a:return
}
func Fn569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,b,g,y,j,p,z,k,A,B,C,D,E,l,F,n int32
var G,c,d,H,q,I,r,e,J,s,t,h,i,u,K,L int32
var o,N,O,v,P,Q,w,R,f int32
x=m.G0
b=x-80
m.G0=b
g=Fn590(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g==0{goto d
}
B=Fn19956(m,l0,g,b+16,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto e
}
c= *_i32(a,uint32(b)+12)
if l2!=0{goto f
}
r=c<<1
e=Fn11462(m,(r+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
s=e+20
t= *_i32(a,uint32(b)+12)
if t!=0{goto g
}
c:P= *_i32(a,uint32(b)+12)
Q=0
*_u8(a,uint32(s+P<<1))=uint8(Q)
w=e
h:Fn592(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=w
b:m.G0=b+80
return f
a:return 0
d:if l3!=0{goto i
}
k=0
Fn10898(m,k,2,8775899,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=k
goto b
i:j=0
p=2
Fn11193(m,l3,j,p,1,p,8775899,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=j
goto b
e:Fn592(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn492(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l3!=0{goto j
}
n=0
Fn10898(m,n,2,8909709,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=n
goto b
j:l=0
Fn11193(m,l3,l,2,1,69,8909709,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=l
goto b
f:d=Fn11462(m,(c+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto k
}
l:I=0
*_u8(a,uint32(q+c))=uint8(I)
w=d
goto h
k:base.MemoryCopy(m,q,b+16,c)
goto l
g:h=s
i=b+16
u=t
m:K=int32(*_u8(a,uint32(i)))
L=int32(*_u8(a,uint32(int32(uint32(K)>>4))+uint32(_consts[4])))
*_u8(a,uint32(h))=uint8(L)
o=1
N=int32(*_u8(a,uint32(i)))
O=int32(*_u8(a,uint32(N&15)+uint32(_consts[4])))
*_u8(a,uint32(h+o))=uint8(O)
v=u-o
if v!=0{h=h+2
i=i+o
u=v
goto m
}
goto c
goto c
}
func Fn784(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,c,q,r,e,f,s,t,g,u,b,v,w,x,y,z int32
var A,B,h,C,D,E,F,G,H,i,I,j,J,K,k,L int32
var l,N,O,P,Q,R,S,T,U,V,W,d,X,n,o,Y int32
_,_,_,_=w,E,S,V
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l0)+28)
if q!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f=e-12
s= *_i32(a,uint32(f))
if s!=0{goto d
}
e:g=0
Fn13876(m,g,9048417,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=c+16
return
c:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
f:b=e-16
v= *_i32(a,uint32(b))
w=Fn22903(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn781(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto g
}
h: *_i32(a,uint32(l1)+8)=2
goto b
d:t=int32(*_u8(a,uint32(e-8)))
if t!=0{goto f
}
goto e
i:B= *_i32(a,uint32(b))
h=Fn22901(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 2<=uint32(h-100){goto j
}
R= *_i32(a,uint32(b))
S=Fn22903(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[5]))
V=Fn11547(m,l1,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-20))=b
X= *_i32(a,uint32(f))
*_i32(a,uint32(d-24))=X
n=1
*_u8(a,uint32(d-16))=uint8(n)
*_i64(a,uint32(d-12))=4294967295
o= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(o))
*_i32(a,uint32(o))=Y+n
goto b
g:A= *(*int32)(unsafe.Add(a,_consts[6]))
if A==0{goto i
}
goto h
j:if h==1{goto k
}
l:G= *(*int32)(unsafe.Add(a,_consts[6]))
if G==0{goto m
}
n:Fn13803(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:D= *_i32(a,uint32(b))
E=Fn22903(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto l
m:H= *_i32(a,uint32(f))
i= *_i32(a,uint32(b))
if i==0{goto o
}
I= *_i32(a,uint32(i))
j=I
p:J=Fn23098(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k= *_i32(a,uint32(b))
if k==0{goto q
}
L= *_i32(a,uint32(k))
l=L
r:N=Fn22924(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c))=N
Fn743(m,H,J,8621674,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto n
o:j=0
goto p
q:l=0
goto r
}
func Fn915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var i,ah,e,ai,B,aj,ak,al,am,an,ao,C,ap,D,b,l int32
var aq,n,o,p,E,F,G,q,H,r,ar,as,at,s,au,c int32
var t,j,I,J,av,aw,ax,K,L,N,O,u,P,v,w,Q int32
var f,R,S,ay,d,x,k,T,U,az,aA,aB,V,W,X,Y int32
var y,Z,z,A,aa,g,ab,aC,aD,h int32
var ac,ad,ae,af,aE,aF,aG,aH,ag,aI int64
_=aC
i=0
ah=m.G0
e=ah-16
m.G0=e
ac=Fn934(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if l0==0{h=i
goto b
}
B=l4
n:aj= *(*int32)(unsafe.Add(a,_consts[7]))
if aj==0{goto o
}
p:ad= *_i64(a,uint32(l1)+8)
if ad==0{goto q
}
af=ad
r:ao= *_i32(a,uint32(l0)+4)
aE=int64(*_u32(a,uint32(l0)+16))
aF=base.I64_rem_u_s(af,aE)
C= *_i32(a,uint32(ao+base.I32_wrap_i64(aF)<<2))
if C==0{goto c
}
aG= *_i64(a,uint32(l1)+8)
ap= *_i32(a,uint32(l0))
D=C
s:b=D+ap
aH= *_i64(a,uint32(b)+96)
if aH!=aG{goto d
}
l= *_i32(a,uint32(b)+104)
aq= *_i32(a,uint32(l1)+16)
if l!=aq{goto d
}
n=0
if l==n{r=n
goto g
}
o=b+108
p=l1+20
E=l
t:F=int32(*_u8(a,uint32(o)))
G=int32(*_u8(a,uint32(p)))
if F==G{goto u
}
r=F-G
g:if r!=0{goto d
}
ag= *_i64(a,uint32(b)+8)
if ag!=0{goto v
}
w:ar=int32(*_u8(a,uint32(b)+80))
if ar==4{goto x
}
s=i
y:au= *(*int32)(unsafe.Add(a,_consts[7]))
if au!=0{h=s
goto b
}
c= *_i32(a,uint32(l0))
t=0
j= *_i32(a,uint32(c))
I=j&128
J=j&15
if J==t{v=t
w=t
goto e
}
av=28255056
aw= *(*int32)(unsafe.Add(a,_consts[8]))
if aw!=av{goto z
}
A:ax= *(*int32)(unsafe.Add(a,_consts[9]))
K= *_i32(a,uint32(c)+4)
if ax!=K&1073741823{goto h
}
if j&3!=1{goto i
}
L= *_i32(a,uint32(c)+20)
if L==0{goto i
}
*_i32(a,uint32(c)+20)=L-1
B:h=s
b:m.G0=e+16
return h
a:return 0
o:ak= *_i32(a,uint32(l0))
al=Fn877(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{h=i
goto b
}
goto p
q:an= *_i32(a,uint32(l1)+16)
ae=Fn13773(m,l1+20,an)
a=m.M
*_i64(a,uint32(l1)+8)=ae
af=ae
goto r
c:ay= *(*int32)(unsafe.Add(a,_consts[7]))
if ay==0{goto C
}
D:if B&1==0{h=i
goto b
}
*_i32(a,uint32(e)+8)=4
*_i64(a,uint32(e))=0
aC=Fn904(m,l0,l1,e,l5,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
B=0
goto n
d:S= *_i32(a,uint32(b))
if S!=0{D=S
goto s
}
goto c
u:q=1
H=E-q
if H!=0{o=o+q
p=p+q
E=H
goto t
}
r=n
goto g
v:aI= *_i64(a,uint32(b)+32)
if aI+ag<ac{goto c
}
goto w
x:as=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+72,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i64(a,uint32(b)+40)=ac
s=as
goto y
h:goto B
e:Q=c+4
E:f= *_i32(a,uint32(Q))
if f==f{goto F
}
R=f
G: *_i32(a,uint32(Q))=R
if f!=f{goto E
}
if J==0{goto j
}
if I==0{goto j
}
*_i32(a,uint32(w)+80)=0
j:goto h
z:Fn37797(m)
a=m.M
goto A
i:if I!=0{goto H
}
I:N=K<<1&(j<<29)>>31&2147483647
O= *_i32(a,uint32(c)+12)
u= *_i32(a,uint32(c)+16)
*_i32(a,uint32(O))=u
P=28255056
if u==28255128{v=N
w=P
goto e
}
*_i32(a,uint32(u-4))=O
v=N
w=P
goto e
H: *(*int32)(unsafe.Add(a,_consts[10]))=c+16
goto I
F:R=v
goto G
C:d= *_i32(a,uint32(l0))
x=0
k= *_i32(a,uint32(d))
T=k&128
U=k&15
if U==x{z=x
A=x
goto f
}
az=28255056
aA= *(*int32)(unsafe.Add(a,_consts[8]))
if aA!=az{goto J
}
K:aB= *(*int32)(unsafe.Add(a,_consts[9]))
V= *_i32(a,uint32(d)+4)
if aB!=V&1073741823{goto k
}
if k&3!=1{goto l
}
W= *_i32(a,uint32(d)+20)
if W==0{goto l
}
*_i32(a,uint32(d)+20)=W-1
L:goto D
k:goto L
f:aa=d+4
M:g= *_i32(a,uint32(aa))
if g==g{goto N
}
ab=g
O: *_i32(a,uint32(aa))=ab
if g!=g{goto M
}
if U==0{goto m
}
if T==0{goto m
}
*_i32(a,uint32(A)+80)=0
m:goto k
J:Fn37797(m)
a=m.M
goto K
l:if T!=0{goto P
}
Q:X=V<<1&(k<<29)>>31&2147483647
Y= *_i32(a,uint32(d)+12)
y= *_i32(a,uint32(d)+16)
*_i32(a,uint32(Y))=y
Z=28255056
if y==28255128{z=X
A=Z
goto f
}
*_i32(a,uint32(y-4))=Y
z=X
A=Z
goto f
P: *(*int32)(unsafe.Add(a,_consts[10]))=d+16
goto Q
N:ab=z
goto O
}
func Fn1236(m*base.Module,l0 int32)int32{a:=m.M
var f,q,b,c,r,k,s,t,u,v,w,x,y,l,z,A int32
var B,C,D,E,F,n,d,G,H,o,I,J,K,g,j,L int32
var N,p,O,P,Q,h,i,R,e int32
var S,T int64
_,_=s,z
f=0
q=m.G0
b=q-16
m.G0=b
c= *_i32(a,uint32(l0))
r= *_i32(a,uint32(c)+uint32(_consts[11]))
if r!=0{e=f
goto b
}
*_i32(a,uint32(c)+uint32(_consts[12]))= -1
k= *_i32(a,uint32(c)+uint32(_consts[13]))
s=Fn11225(m,k,0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
S= *_i64(a,uint32(k)+120)
if S!=0{e=f
goto b
}
u= *_i32(a,uint32(c)+uint32(_consts[13]))
v=Fn11211(m,u,b,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<4{e=f
goto b
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(c)+uint32(_consts[12]))=x
y= *_i32(a,uint32(c)+uint32(_consts[12]))
if uint32(y)<2049{e=f
goto b
}
l= *_i32(a,uint32(c)+uint32(_consts[13]))
z=Fn11225(m,l,2048,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
T= *_i64(a,uint32(l)+120)
if T!=2048{e=f
goto b
}
B= *_i32(a,uint32(c)+uint32(_consts[13]))
C=Fn11211(m,B,b,8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<8{e=f
goto b
}
E= *_i32(a,uint32(b))
*_i32(a,uint32(b+12))=E
F= *_i32(a,uint32(b+4))
*_i32(a,uint32(b+8))=F
n= *_i32(a,uint32(b)+12)
d=Fn11462(m,(n+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=n
*_i64(a,uint32(d)+8)=0
H= *_i32(a,uint32(c)+uint32(_consts[13]))
o=d+20
I= *_i32(a,uint32(b)+12)
J=Fn11211(m,H,o,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if uint32(J)<uint32(g){goto d
}
Q=0
*_u8(a,uint32(o+g))=uint8(Q)
h=d
i=g
c:R= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+uint32(_consts[14]))=i+R+2056
e=h
b:m.G0=b+16
return e
a:return 0
d:j=0
L=int32(*_u8(a,uint32(d)+4))
if L&64!=0{h=j
i=g
goto c
}
N= *_i32(a,uint32(d))
p=N-1
*_i32(a,uint32(d))=p
if p!=0{h=j
i=g
goto c
}
Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+12)
h=j
i=P
goto c
}
func Fn1434(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,s,b,t,u,v,c,w,x,y,z,i,A,B,d,C int32
var j,e,D,f,E,F,G,g,H,I,J,k,l,K,L,N int32
var n,o,O,P,Q,R,p,S,T,U,V,q,W,r,X,Y int32
_,_,_,_=F,I,L,P
h=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=h
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
u=Fn11538(m,t,9600470,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto c
}
c=Fn1792(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto d
}
y=Fn15578(m,9370927)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+60)=y
i=0
A=Fn15361(m,c,8792282,i,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=Fn1795(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto e
}
j=0
f:e=Fn1570(m,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=Fn15380(m,c,e,8792282,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn15399(m,c,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=Fn15380(m,c,e,9090332,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn15399(m,f,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k= *_i32(a,uint32(b)+12)
if k!=0{goto g
}
n=1
h:o=Fn15380(m,c,e,8419902,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn15399(m,f,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if A==0{goto b
}
if f==0{goto b
}
if g==0{goto b
}
if o==0{goto b
}
R= *_i32(a,uint32(b)+12)
p=0
if n&base.B2i32(R!=p)==p{goto i
}
b:Fn1428(m,11,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn15366(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn1798(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:m.G0=b+16
return
a:return
d:Fn1428(m,11,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
e:j=d+8
goto f
g:l=Fn15380(m,c,e,8941779,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn15399(m,g,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=base.B2i32(l==0)
goto h
i:V= *(*int32)(unsafe.Add(a,_consts[15]))
q=Fn1769(m,l1,V,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(r)+16)=10420576
X=2
*_u8(a,uint32(r)+24)=uint8(X)
Y= *_i32(a,uint32(q)+4)
*_i32(a,uint32(Y)+12)=d
goto c
}
func Fn1456(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,b,C,n,D,d,E,e,F,G,f,H,o,I,i,j int32
var p,q,r,g,s,h,t,J,k,u,v,K,L,N,w,x int32
var O,P,Q,c,l,R,S,y,z,T,U,V,A,W,X,Y int32
var Z int32
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=1{goto h
}
e=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto i
}
if l2!=0{goto e
}
Fn11503(m,9,1,0,18,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+32
return
h:n=1
Fn11502(m,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
e:Y= *_i32(a,uint32(l2)+4)
Fn11503(m,3,1,Y+20,0,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
c:k= *_i32(a,uint32(l0)+16)
u=k-16
v= *_i32(a,uint32(u))
if v==0{goto j
}
w= *_i32(a,uint32(e))
x= *_i32(a,uint32(w-16))
if x==0{goto k
}
c= *_i32(a,uint32(k-12))
l= *_i32(a,uint32(x))
R= *_i32(a,uint32(l)+20)
S= *_i32(a,uint32(v))
if R!=S{goto l
}
if c==0{goto f
}
V= *_i32(a,uint32(c)+8)
A=V+1
if A==0{goto f
}
*_i32(a,uint32(c)+8)=A
f:Fn15401(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn1735(m,l,l1,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
i:if l2==0{goto c
}
G= *_i32(a,uint32(e))
f= *_i32(a,uint32(G)+16)
if f==l2{goto c
}
H=int32(*_u8(a,uint32(l2)+16))
if H&1!=0{goto m
}
r=f
n:g= *_i32(a,uint32(r)+8)
s=base.B2i32(g==l2)
if g==l2{h=s
goto d
}
if g!=0{r=g
goto n
}
h=s
d:t=h
o:if t!=0{goto c
}
goto e
m:o= *_i32(a,uint32(f)+312)
if o==0{goto p
}
I= *_i32(a,uint32(f)+328)
i=I
j=o-1
q:p= *_i32(a,uint32(i))
q=base.B2i32(p==l2)
if p==l2{h=q
goto d
}
if j!=0{i=i+4
j=j-1
goto q
}
h=q
goto d
p:t=0
goto o
j:K= *_i32(a,uint32(k)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b))=L
Fn13876(m,0,9202913,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
k:O= *_i32(a,uint32(w)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b)+16)=P
Fn13876(m,0,9202913,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:if c!=0{goto r
}
g:z=10401464
s:T=int32(*_u8(a,uint32(z)+9))
Fn1428(m,8,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:y= *_i32(a,uint32(c)+4)
if y!=0{z=y
goto s
}
goto g
goto g
}
func Fn1870(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,n,o,p,q,c,r,s,t,u,v,h,i,w,x int32
var y,j,e,z,A,f,g,k,B,C,D,E,F,G,l,H int32
var I,J int32
_=B
d=m.G0
b=d+ -64
m.G0=b
n=1
*_u8(a,uint32(b)+59)=uint8(n)
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=d+ -4
*_i32(a,uint32(b)+40)=d+ -5
p=Fn11538(m,o,9136265,d+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(c-28))
if r!=0{goto d
}
v= *_i32(a,uint32(b)+60)
h= *_i32(a,uint32(v))
i= *_i32(a,uint32(h-16))
if i==0{goto e
}
j= *_i32(a,uint32(i))
e=Fn16179(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{goto f
}
f=c-40
g=c-16
k= *_i32(a,uint32(g))
if k!=0{goto g
}
c:Fn16167(m,e,8851011,8826988,1234)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn16167(m,e,8721985,8826988,1235)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(e)+128)=f
*_i32(a,uint32(g))=e
l=12
H= *_i32(a,uint32(h-l))
*_i32(a,uint32(c-l))=H
I=int32(*_u8(a,uint32(b)+59))
*_u8(a,uint32(c-24))=uint8(I)
Fn445(m,g,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b)+16)=t+20
Fn13876(m,0,8544831,d+-48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
e:w= *_i32(a,uint32(h)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9202913,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:Fn1428(m,11,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:B=Fn446(m,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16180(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn1857(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
goto c
goto c
}
func Fn2043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,b,y,g,z,A,h,B,i,C,D,j,k,l,d,e int32
var E,F,G,n,H,o,p,q,r,c,I,J,K,L,s,N int32
var t,u,v,O,w,f int32
_,_,_=z,F,J
x=m.G0
b=x-16
m.G0=b
switch l2-6{case 0:goto c
default:f= -1
case 12:goto d
}
b:m.G0=b+16
return f
d: *_i32(a,uint32(l1)+8)=3
f=0
goto b
c:y= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=0
g=7
z=Fn13743(m,b+8,g,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(h)+16)
i=h+B
C= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(i)+23)=C
D= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(i)+20)=D
j= *_i32(a,uint32(b)+8)
k=7
*_i32(a,uint32(j)+16)=k
l= *_i32(a,uint32(y)+4)
d= *_i32(a,uint32(l)+16)
e=d+k
E= *_i32(a,uint32(b)+12)
if uint32(E)<=uint32(e){goto e
}
o=g
p=j
f:if d!=0{goto g
}
h:r= *_i32(a,uint32(b)+8)
*_i32(a,uint32(r)+16)=e
c=d+8
I= *_i32(a,uint32(b)+12)
if uint32(I)<=uint32(c){goto i
}
s=r
j:N=41
*_u8(a,uint32(s+c+19))=uint8(N)
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(t)+16)=c
u=0
*_u8(a,uint32(t+c)+20)=uint8(u)
v= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=v
O= *_i32(a,uint32(v)+4)
if O&64!=0{goto k
}
w=262
l: *_i32(a,uint32(l1)+8)=w
f=u
goto b
a:return 0
e:F=Fn13743(m,b+8,e,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n= *_i32(a,uint32(b)+8)
H= *_i32(a,uint32(n)+16)
o=H
p=n
goto f
g:q=20
base.MemoryCopy(m,o+p+q,l+q,d)
goto h
i:J=Fn13743(m,b+8,c,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+8)
s=L
goto j
k:w=6
goto l
}
func Fn2408(m*base.Module,l0 int32)int32{a:=m.M
var l,n,w,o,b,e,p,c,d,x,y,q,r,g,z,h int32
var s,A,i,t,f,j,B,u,C,v,k int32
l= *_i32(a,uint32(l0)+uint32(_consts[18]))
if l!=0{goto c
}
o=0
d:b=o
e=l0+148
p=4096
e:if b!=0{goto f
}
f=e
g:j=p-b
if 2<=j{goto h
}
i:v=0
*_u8(a,uint32(f))=uint8(v)
k=v
a:return k
c:n= *_i32(a,uint32(l0)+uint32(_consts[19]))
if n!=0{goto j
}
k:w= *_i32(a,uint32(l0)+uint32(_consts[19]))
o=w
goto d
j:base.MemoryCopy(m,l0+148,l,n)
goto k
f:c=0
l:d=c+e
x=int32(*_u8(a,uint32(d)))
switch x-10{case 0:goto m
default:case 3:goto n
}
t=c+1
if b!=t{c=t
goto l
}
f=b+e
goto g
m:A=0
*_u8(a,uint32(d))=uint8(A)
*_i32(a,uint32(l0)+uint32(_consts[19]))=c^ -1+b
i=1
*_i32(a,uint32(l0)+uint32(_consts[18]))=d+i
if b-i!=c{k=i
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[18]))=0
return 1
n:y=0
*_u8(a,uint32(d))=uint8(y)
q=1
r=d+q
*_i32(a,uint32(l0)+uint32(_consts[18]))=r
g=b-c
if g<2{h=g
goto b
}
z=int32(*_u8(a,uint32(r)))
if z!=10{h=g
goto b
}
*_i32(a,uint32(l0)+uint32(_consts[18]))=d+2
h=c^ -1+b
b:s=h-1
*_i32(a,uint32(l0)+uint32(_consts[19]))=s
if s!=0{k=q
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[18]))=0
return 1
h:B= *_i32(a,uint32(l0))
u=Fn2417(m,l0,B,f,j-1)
a=m.M
C=m.ExcPending
if C!=0{goto o
}
if 0<u{b=u
e=f
p=j
goto e
}
goto i
o:return 0
}
func Fn2499(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,Q,a0,j,a1,k,c,a2,a3,l,a4,R,a5,y,z,S int32
var T,U,n,V,o,W,X,A,a6,a7,a8,d,B,a9,C,p int32
var ba,Y,bb,D,E,Z,aa,ab,q,ac,r,ad,bc,ae,bd,be int32
var bf,F,bg,af,ag,ah,bh,bi,s,bj,ai,b,e,bk,t,bl int32
var bm,aj,ak,bn,G,al,H,I,bo,am,bp,an,bq,g,ao,ap int32
var aq,ar,as,at,br,au,av,aw,f,J,K,u,L,bs,bt,ax int32
var bu,ay,bv,az,bw,aA,aB,aC,aD,aE,N,aF,aG,aH,v,aI int32
var aJ,aK,bx,aL,O,aM,aN,aO,w,aP,h,aQ,x,by,aR,bz int32
var aS,bA,bB,aT,aU,i,bC,aV,P,aW,aX,bD,bE,aY int32
aZ= *_i32(a,uint32(l0)+28)
if aZ!=2{goto i
}
k=l0+48
c= *(*int32)(unsafe.Add(a,_consts[20]))
a2=int32(*_u8(a,uint32(l0)+56))
if a2==8{goto j
}
A=c
k:if A==0{goto l
}
a7= *_i32(a,uint32(A)+4)
Fn11503(m,3,1,a7+20,0,k)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return
i:Q=2
Fn11502(m,Q,Q)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
a1=m.ExcPending
if a1==0{return
}
a:return
b:bj= *_i32(a,uint32(k))
ai=8
b= *_i32(a,uint32(bj-ai))
e= *_i32(a,uint32(s-ai))
bk=m.G0
t=bk-1024
m.G0=t
bl= *_i32(a,uint32(b)+uint32(_consts[21]))
if bl!=0{goto e
}
bm= *_i32(a,uint32(e)+uint32(_consts[21]))
if bm!=0{goto e
}
base.MemoryFill(m,t,int32(255),int32(1024))
aj= *_i32(a,uint32(b)+8)
if 0<aj{goto m
}
n:aN= *_i32(a,uint32(e)+12)
if 0<aN{goto o
}
i=aN
p:bC= *_i32(a,uint32(b)+12)
if i<bC{goto q
}
aY=i
r: *_i32(a,uint32(b)+12)=aY
e:m.G0=t+1024
return
s:bi= *_i32(a,uint32(ae))
s=bi
goto b
f:if F==0{goto t
}
bg= *_i32(a,uint32(F)+4)
af=0
ag=bg+20
ah=3
u:Fn11503(m,ah,2,ag,af,B)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
return
v:bf= *(*int32)(unsafe.Add(a,_consts[20]))
F=bf
goto f
w:ae=l0- -64
bd=int32(*_u8(a,uint32(l0)+72))
if bd==8{goto s
}
Fn11503(m,9,2,0,18,ae)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
return
g:B=l0- -64
a9=int32(*_u8(a,uint32(l0)+72))
if a9!=8{F=d
goto f
}
C= *_i32(a,uint32(B))
if d==0{s=C
goto b
}
p= *_i32(a,uint32(C)+16)
if p==d{s=C
goto b
}
ba=int32(*_u8(a,uint32(d)+16))
if ba&1!=0{goto x
}
ab=p
y:q= *_i32(a,uint32(ab)+8)
ac=base.B2i32(q==d)
if q==d{r=ac
goto c
}
if q!=0{ab=q
goto y
}
r=ac
c:ad=r
z:if ad==0{goto v
}
bc= *_i32(a,uint32(B))
s=bc
goto b
j:if c==0{goto w
}
a3= *_i32(a,uint32(k))
l= *_i32(a,uint32(a3)+16)
if l==c{d=c
goto g
}
a4=int32(*_u8(a,uint32(c)+16))
if a4&1!=0{goto A
}
U=l
B:n= *_i32(a,uint32(U)+8)
V=base.B2i32(n==c)
if n==c{o=V
goto d
}
if n!=0{U=n
goto B
}
o=V
d:W=o
C:X= *(*int32)(unsafe.Add(a,_consts[20]))
if W!=0{d=X
goto g
}
A=X
goto k
A:R= *_i32(a,uint32(l)+312)
if R==0{goto D
}
a5= *_i32(a,uint32(l)+328)
y=a5
z=R-1
E:S= *_i32(a,uint32(y))
T=base.B2i32(S==c)
if S==c{o=T
goto d
}
if z!=0{y=y+4
z=z-1
goto E
}
o=T
goto d
D:W=0
goto C
l:Fn11503(m,9,1,0,18,k)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
return
x:Y= *_i32(a,uint32(p)+312)
if Y==0{goto F
}
bb= *_i32(a,uint32(p)+328)
D=bb
E=Y-1
G:Z= *_i32(a,uint32(D))
aa=base.B2i32(Z==d)
if Z==d{r=aa
goto c
}
if E!=0{D=D+4
E=E-1
goto G
}
r=aa
goto c
F:ad=0
goto z
t:af=18
ag=0
ah=9
goto u
m:ak=6200
bn= *_i32(a,uint32(b)+4)
G=bn
al=aj
H=0
H:if 0<G{goto I
}
aL=G
O=al
J:aM=H+1
if aM<O{G=aL
al=O
H=aM
goto H
}
goto n
I:I=0
K:bo= *_i32(a,uint32(b))
am=2
bp= *_i32(a,uint32(bo+H<<(uint(am)%32)))
an=bp+I
bq=int32(*_u8(a,uint32(an)))
g=bq<<(uint(am)%32)
ao=t+g
ap= *_i32(a,uint32(ao))
if ap== -1{goto L
}
aI=ap
M: *_u8(a,uint32(an))=uint8(aI)
aJ=I+1
aK= *_i32(a,uint32(b)+4)
if aJ<aK{I=aJ
goto K
}
bx= *_i32(a,uint32(b)+8)
aL=aK
O=bx
goto J
L:aq= *_i32(a,uint32(g+(b+ak)))
ar= *_i32(a,uint32(g+(b+2064)))
as= *_i32(a,uint32(g+(b+1040)))
at= *_i32(a,uint32(g+(b+16)))
br= *_i32(a,uint32(e)+uint32(_consts[21]))
if br==0{goto N
}
v=as<<8+at<<16+ar+aq<<24
h: *_i32(a,uint32(ao))=v
aI=v
goto M
N:au= -1
av= *_i32(a,uint32(e)+12)
if av<=0{v=au
goto h
}
aw=0
f=e+ak
J=aw
K=au
u=aw
L=1
O:bs= *_i32(a,uint32(f-3112))
if bs==0{goto P
}
N=K
aF=u
aG=L
Q:aH=J+1
if av!=aH{f=f+4
J=aH
K=N
u=aF
L=aG
goto O
}
v=N
goto h
P:bt= *_i32(a,uint32(f-5160))
ax=bt-as
bu= *_i32(a,uint32(f-6184))
ay=bu-at
bv= *_i32(a,uint32(f-4136))
az=bv-ar
bw= *_i32(a,uint32(f))
aA=bw-aq
aB=ax*ax+ay*ay+az*az+aA*aA
aC=L|base.B2i32(aB<u)
if aC!=0{goto R
}
aD=u
S:if aC!=0{goto T
}
aE=K
U:N=aE
aF=aD
aG=0
goto Q
R:aD=aB
goto S
T:aE=J
goto U
o:aO=0
w=aO
aP=aO
V:h=b+w
aQ=16
x=e+w
by= *_i32(a,uint32(x+aQ))
*_i32(a,uint32(h+aQ))=by
aR=2064
bz= *_i32(a,uint32(x+aR))
*_i32(a,uint32(h+aR))=bz
aS=1040
bA= *_i32(a,uint32(x+aS))
*_i32(a,uint32(h+aS))=bA
bB= *_i32(a,uint32(x)+uint32(_consts[22]))
*_i32(a,uint32(h+3088))=0
*_i32(a,uint32(h)+uint32(_consts[22]))=bB
aT=aP+1
aU= *_i32(a,uint32(e)+12)
if aT<aU{w=w+4
aP=aT
goto V
}
i=aU
goto p
q:aV=i
P=i<<2+b+3088
W:aW=1
*_i32(a,uint32(P))=aW
aX=aV+aW
bD= *_i32(a,uint32(b)+12)
if aX<bD{aV=aX
P=P+4
goto W
}
bE= *_i32(a,uint32(e)+12)
aY=bE
goto r
}
func Fn2519(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,d,q,A,g,B,e,b,C,D,h,E,r,F,k,l int32
var s,t,u,i,v,j,w,G,n,H,I,J,K,L,o,x int32
var N,O,P,Q,R,S,c,f,T,y,p int32
var U,V int64
z=m.G0
d=z-16
m.G0=d
*_i64(a,uint32(d)+8)=0
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto g
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[20]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto h
}
n=b
i:if n==0{goto j
}
I= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,I+20,0,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=d+16
return
g:Fn11502(m,1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
d:if q==1{goto k
}
o=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x!=4{goto l
}
U= *_i64(a,uint32(o))
*_i64(a,uint32(d)+8)=U
m:S= *_i32(a,uint32(e))
c= *_i32(a,uint32(S-8))
f= *_i32(a,uint32(d)+8)
if f== -1{goto n
}
if f< -1{goto c
}
T= *_i32(a,uint32(c)+uint32(_consts[21]))
if T!=0{goto o
}
if 255<uint32(f){goto c
}
y= *_i32(a,uint32(c)+uint32(_consts[23]))
if y!= -1{goto p
}
q: *_i32(a,uint32(c)+uint32(_consts[23]))=f
*_i32(a,uint32(c+f<<2)+uint32(_consts[22]))=127
c:p=c
f:V=int64(*_i32(a,uint32(p)+uint32(_consts[23])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=V
goto b
h:if b==0{goto d
}
D= *_i32(a,uint32(e))
h= *_i32(a,uint32(D)+16)
if h==b{goto d
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto r
}
u=h
s:i= *_i32(a,uint32(u)+8)
v=base.B2i32(i==b)
if i==b{j=v
goto e
}
if i!=0{u=i
goto s
}
j=v
e:w=j
t:if w!=0{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[20]))
n=G
goto i
r:r= *_i32(a,uint32(h)+312)
if r==0{goto u
}
F= *_i32(a,uint32(h)+328)
k=F
l=r-1
v:s= *_i32(a,uint32(k))
t=base.B2i32(s==b)
if s==b{j=t
goto e
}
if l!=0{k=k+4
l=l-1
goto v
}
j=t
goto e
u:w=0
goto t
j:Fn11503(m,9,1,0,18,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
k:K= *_i32(a,uint32(e))
L= *_i32(a,uint32(K-8))
p=L
goto f
l:if x==1{goto w
}
P=Fn11526(m,o,d+8,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto m
}
Fn11503(m,9,2,0,1,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
w:N= *_i32(a,uint32(e))
O= *_i32(a,uint32(N-8))
p=O
goto f
n: *_i32(a,uint32(c)+uint32(_consts[23]))= -1
goto c
o: *_i32(a,uint32(c)+uint32(_consts[23]))=f
goto c
p: *_i32(a,uint32(c+y<<2)+uint32(_consts[22]))=0
goto q
}
func Fn2568(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,t,G,f,H,d,b,I,J,g,K,u,L,j,k int32
var v,w,x,h,y,i,z,N,l,O,P,Q,n,R,S,T int32
var A,U,V,W,X,B,e,o,p,Y,Z,q,C int32
var D,aa,r,E,s int64
F=m.G0
c=F-16
m.G0=c
*_i64(a,uint32(c)+8)=3
t= *_i32(a,uint32(l0)+28)
if uint32(t-3)<=4294967293{goto h
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[20]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto i
}
l=b
j:if l!=0{goto k
}
Fn11503(m,9,1,0,18,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=c+16
return
h:Fn11502(m,1,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
c:o=base.I32_wrap_i64(s)
p=0
if e==p{q=p
goto f
}
if 30<uint32(o){q=p
goto f
}
Y=int32(*_u8(a,uint32(o)+uint32(_consts[24])))
*_i32(a,uint32(e)+uint32(_consts[25]))=Y
Z= *_i32(a,uint32(o<<2)+uint32(_consts[26]))
*_i32(a,uint32(e)+uint32(_consts[27]))=Z
q=1
f:if q!=0{goto l
}
C=2
m: *_i32(a,uint32(l1)+8)=C
goto b
g:X= *_i32(a,uint32(d))
B= *_i32(a,uint32(X-8))
if r!= -1{e=B
s=r
goto c
}
E=3
*_i64(a,uint32(c)+8)=E
e=B
s=E
goto c
n:aa= *_i64(a,uint32(c)+8)
r=aa
goto g
k:V= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,V+20,0,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
d:if t==1{goto o
}
n=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==4{goto p
}
S=Fn11526(m,n,c+8,2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto n
}
A=0
Fn11503(m,9,2,A,A,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
i:if b==0{goto d
}
J= *_i32(a,uint32(d))
g= *_i32(a,uint32(J)+16)
if g==b{goto d
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto q
}
x=g
r:h= *_i32(a,uint32(x)+8)
y=base.B2i32(h==b)
if h==b{i=y
goto e
}
if h!=0{x=h
goto r
}
i=y
e:z=i
s:if z!=0{goto d
}
N= *(*int32)(unsafe.Add(a,_consts[20]))
l=N
goto j
q:u= *_i32(a,uint32(g)+312)
if u==0{goto t
}
L= *_i32(a,uint32(g)+328)
j=L
k=u-1
u:v= *_i32(a,uint32(j))
w=base.B2i32(v==b)
if v==b{i=w
goto e
}
if k!=0{j=j+4
k=k-1
goto u
}
i=w
goto e
t:z=0
goto s
o:P= *_i32(a,uint32(d))
Q= *_i32(a,uint32(P-8))
e=Q
s=3
goto c
p:D= *_i64(a,uint32(n))
*_i64(a,uint32(c)+8)=D
r=D
goto g
l:C=3
goto m
}
func Fn2737(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,an,s,t,ao,u,ap,aq,ar,as,at,au,T,av,aw,ax int32
var ay,az,c,aA,aB,U,aC,v,V,aD,aE,aF,aG,D,E,F int32
var G,H,W,aH,j,X,d,f,w,x,k,aI,aJ,aK,Y,aL int32
var Z,aM,aa,aN,ab,I,g,l,y,ac,J,n,ad,K,z,L int32
var N,O,P,ae,aO,o,af,e,h,A,B,p,aP,aQ,aR,ag int32
var aS,ah,aT,ai,aU,aj,Q,i,q,C,ak,R,r,al,S,am int32
b= *_i32(a,uint32(l0)+uint32(_consts[28]))
if b==0{goto h
}
an= *_i32(a,uint32(b)+4)
s=base.I32_rem_s(l1,an)
t=0
ao= *_i32(a,uint32(b)+8)
u=base.I32_rem_s(l2,ao)
ap= *_i32(a,uint32(b)+uint32(_consts[29]))
if u<ap{c=t
goto a
}
aq= *_i32(a,uint32(b)+uint32(_consts[30]))
if aq<u{c=t
goto a
}
ar= *_i32(a,uint32(b)+uint32(_consts[31]))
if s<ar{c=t
goto a
}
as= *_i32(a,uint32(b)+uint32(_consts[32]))
if as<s{c=t
goto a
}
at= *_i32(a,uint32(b)+uint32(_consts[21]))
if at!=0{goto i
}
ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(ax+u<<2))
az=int32(*_u8(a,uint32(ay+s)))
c=az
a:aA= *_i32(a,uint32(b)+uint32(_consts[23]))
if aA==c{goto j
}
U= *_i32(a,uint32(b)+uint32(_consts[21]))
aC= *_i32(a,uint32(l0)+uint32(_consts[21]))
if aC!=0{goto k
}
if U!=0{goto l
}
z=b+c<<2
L= *_i32(a,uint32(z+16))
N= *_i32(a,uint32(z+1040))
O= *_i32(a,uint32(z+2064))
P= *_i32(a,uint32(z)+uint32(_consts[22]))
ae=0
aO= *_i32(a,uint32(l0)+uint32(_consts[21]))
if aO==ae{goto m
}
S=N<<8+L<<16+O+P<<24
d:am=S
n:return am
h:return-1
i:au= *_i32(a,uint32(b)+uint32(_consts[33]))
T=2
av= *_i32(a,uint32(au+u<<(uint(T)%32)))
aw= *_i32(a,uint32(av+s<<(uint(T)%32)))
c=aw
goto a
j:aB= *_i32(a,uint32(l0)+uint32(_consts[23]))
return aB
k:if U!=0{am=c
goto n
}
v=b+c<<2
V=16
aD= *_i32(a,uint32(v+V))
aE= *_i32(a,uint32(v)+uint32(_consts[22]))
aF= *_i32(a,uint32(v+1040))
aG= *_i32(a,uint32(v+2064))
return aD<<(uint(V)%32)+aE<<24+aF<<8+aG
l:D=255
E=int32(uint32(c)>>16)&D
F=int32(uint32(c)>>8)&D
G=c&D
H=int32(uint32(c)>>24)&127
W=0
aH= *_i32(a,uint32(l0)+uint32(_consts[21]))
if aH==W{goto o
}
K=F<<8+E<<16+G+H<<24
e:return K
o:j= *_i32(a,uint32(l0)+12)
if 0<j{goto p
}
q: *_i32(a,uint32(l0)+12)=j+1
J=j
r:n=l0+J<<2
*_i32(a,uint32(n+1040))=F
*_i32(a,uint32(n+16))=E
*_i32(a,uint32(n+2064))=G
*_i32(a,uint32(n)+uint32(_consts[22]))=H
*_i32(a,uint32(n+3088))=0
K=J
goto e
f:K=ad
goto e
p:X= -1
d=l0+6200
f=W
w=X
x=X
k=260100
s:aI= *_i32(a,uint32(d-3112))
if aI!=0{goto t
}
aJ= *_i32(a,uint32(l0)+uint32(_consts[23]))
if f==aJ{g=w
l=x
y=k
goto b
}
aK= *_i32(a,uint32(d-5160))
Y=aK-F
aL= *_i32(a,uint32(d-6184))
Z=aL-E
aM= *_i32(a,uint32(d-4136))
aa=aM-G
aN= *_i32(a,uint32(d))
ab=aN-H
I=Y*Y+Z*Z+aa*aa+ab*ab
if k<=I{g=w
l=x
y=k
goto b
}
if I!=0{g=w
l=f
y=I
goto b
}
ad=f
goto f
u:if g!= -1{J=g
goto r
}
if j==256{ad=l
goto f
}
goto q
b:ac=f+1
if j!=ac{d=d+4
f=ac
w=g
x=l
k=y
goto s
}
goto u
t:g=f
l=x
y=k
goto b
m:o= *_i32(a,uint32(l0)+12)
if 0<o{goto v
}
w: *_i32(a,uint32(l0)+12)=o+1
R=o
x:r=l0+R<<2
*_i32(a,uint32(r+1040))=N
*_i32(a,uint32(r+16))=L
*_i32(a,uint32(r+2064))=O
*_i32(a,uint32(r)+uint32(_consts[22]))=P
*_i32(a,uint32(r+3088))=0
S=R
goto d
g:S=al
goto d
v:af= -1
e=l0+6200
h=ae
A=af
B=af
p=260100
y:aP= *_i32(a,uint32(e-3112))
if aP!=0{goto z
}
aQ= *_i32(a,uint32(l0)+uint32(_consts[23]))
if h==aQ{i=A
q=B
C=p
goto c
}
aR= *_i32(a,uint32(e-5160))
ag=aR-N
aS= *_i32(a,uint32(e-6184))
ah=aS-L
aT= *_i32(a,uint32(e-4136))
ai=aT-O
aU= *_i32(a,uint32(e))
aj=aU-P
Q=ag*ag+ah*ah+ai*ai+aj*aj
if p<=Q{i=A
q=B
C=p
goto c
}
if Q!=0{i=A
q=h
C=Q
goto c
}
al=h
goto g
A:if i!= -1{R=i
goto x
}
if o==256{al=q
goto g
}
goto w
c:ak=h+1
if o!=ak{e=e+4
h=ak
A=i
B=q
p=C
goto y
}
goto A
z:i=h
q=B
C=p
goto c
}
func Fn2787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,d,z,au,av,A,aw,B,C,ax,D,E,ay,az,aA,F int32
var b,aB,aC,aD,G,aE,H,I,aF,J,K,aG,aH,aI,L,c int32
var aJ,N,aK,e,o,O,aL,aM,aN,aO,u,aP,f,p,P,aQ int32
var aR,aS,aT,v,i,aU,aV,k,aW,w,aX,Q,q,x,aY,R int32
var aZ,a0,S,r,T,a1,l,n,U,a2,y,V,W,a3,X,a4 int32
var Y,Z,aa,s,ab,t,ac,ad,ae,af,ag,ah,g,h,ai,aj int32
var ak,al,am,an,ao,ap,a5,a6,a7,j int32
var aq,ar,as,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int64
_,_=aN,aS
at=m.G0
d=at-32
m.G0=d
z=1
au=Fn2785(m,l2,d+28,z,z)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
if au==0{goto h
}
aC=Fn2785(m,l3,d+24,2,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if aC==0{goto i
}
if l0==1838{goto j
}
u= *_i32(a,uint32(d)+24)
if l0!=1839{v=u
goto e
}
ar=0
aP=m.G0
f=aP-32
m.G0=f
*_i64(a,uint32(f)+8)=3
p=base.I32_wrap_i64(ar)&268435455
*_i32(a,uint32(f)+20)=p
*_i32(a,uint32(f)+24)=p
*_u32(a,uint32(f)+28)=uint32(ar)
if p!=0{goto k
}
P=base.B2i32(p!=0)
l: *_i32(a,uint32(f)+4)=P
*_i32(a,uint32(f)+16)=f+20
aQ=Fn31598(m,u,f+4)
a=m.M
m.G0=f+32
if aQ!=0{v=u
goto e
}
aR= *(*int32)(unsafe.Add(a,_consts[34]))
aS=Fn11991(m,aR,0,8698476,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
j= -1
d:m.G0=d+32
return j
c:return 0
h:A= -1
aw= *(*int32)(unsafe.Add(a,_consts[6]))
if aw!=0{j=A
goto d
}
B=int32(*_u8(a,uint32(l2)+8))
if B==10{goto m
}
D=l2
E=B
n:switch E&255-2{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8,9,13,15:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 14:goto A
case 16:goto B
case 17:goto C
default:F=8793884
}
D:b=F
a: *_i32(a,uint32(d)+16)=b
Fn13878(m,8752148,d+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
j=A
goto d
B:F=8787396
goto D
p:b=8879606
goto a
o:b=8905609
goto a
w:base.Wasm_trap_unreachable()
for{}
C:b=8524527
goto a
A:b=9023364
goto a
z:b=9017202
goto a
t:b=8423666
goto a
y:b=8952703
goto a
x:b=8952984
goto a
v:b=8987399
goto a
s:b=8850815
goto a
r:b=8524692
goto a
q:b=8482294
goto a
u:ay= *_i32(a,uint32(D))
az= *_i32(a,uint32(ay)+16)
aA= *_i32(a,uint32(az)+4)
b=aA+20
goto a
m:C= *_i32(a,uint32(l2))
ax=int32(*_u8(a,uint32(C)+16))
D=C+8
E=ax
goto n
i:G= -1
aE= *(*int32)(unsafe.Add(a,_consts[6]))
if aE!=0{j=G
goto d
}
H=int32(*_u8(a,uint32(l3)+8))
if H==10{goto E
}
J=l3
K=H
F:switch K&255-2{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8,9,13,15:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 14:goto S
case 16:goto T
case 17:goto U
default:L=8793884
}
V:c=L
b: *_i32(a,uint32(d))=c
Fn13878(m,8752148,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
j=G
goto d
T:L=8787396
goto V
H:c=8879606
goto b
G:c=8905609
goto b
O:base.Wasm_trap_unreachable()
for{}
U:c=8524527
goto b
S:c=9023364
goto b
R:c=9017202
goto b
L:c=8423666
goto b
Q:c=8952703
goto b
P:c=8952984
goto b
N:c=8987399
goto b
K:c=8850815
goto b
J:c=8524692
goto b
I:c=8482294
goto b
M:aG= *_i32(a,uint32(J))
aH= *_i32(a,uint32(aG)+16)
aI= *_i32(a,uint32(aH)+4)
c=aI+20
goto b
E:I= *_i32(a,uint32(l3))
aF=int32(*_u8(a,uint32(I)+16))
J=I+8
K=aF
goto F
e:i= *(*int32)(unsafe.Add(a,_consts[35]))
aU= *_i32(a,uint32(i)+24)
aV= *_i32(a,uint32(i)+16)
k=Fn11462(m,(aU-int32(uint32(aV^-1)>>30)&1)<<4- -64)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
as=0
*_i64(a,uint32(k)+8)=as
*_i64(a,uint32(k))=as
w=k+16
Fn13598(m,w,i)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
Q=0
*_i32(a,uint32(w)+24)=Q
q= *_i32(a,uint32(i)+24)
if q==Q{goto f
}
x=k+48
aY=int32(*_u8(a,uint32(i)+19))
if aY&2==0{goto g
}
R= *_i32(a,uint32(i)+216)
if R==0{goto g
}
aZ= *(*int32)(unsafe.Add(a,_consts[36]))
a0= *_i32(a,uint32(aZ+R))
S=a0
W:r= *_i32(a,uint32(S))
T=r+q<<4
a1=int32(*_u8(a,uint32(i)))
if a1!=1{goto X
}
aa=q&3
if aa!=0{goto Y
}
ag=x
ah=r
Z:if uint32((q-1)&268435455)<3{goto f
}
g=ag
h=ah
aa:ba= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=ba
bb= *_i64(a,uint32(h))
*_i64(a,uint32(g))=bb
ai=24
bc= *_i64(a,uint32(h+ai))
*_i64(a,uint32(g+ai))=bc
aj=16
bd= *_i64(a,uint32(h+aj))
*_i64(a,uint32(g+aj))=bd
ak=40
be= *_i64(a,uint32(h+ak))
*_i64(a,uint32(g+ak))=be
al=32
bf= *_i64(a,uint32(h+al))
*_i64(a,uint32(g+al))=bf
am=48
bg= *_i64(a,uint32(h+am))
*_i64(a,uint32(g+am))=bg
an=56
bh= *_i64(a,uint32(h+an))
*_i64(a,uint32(g+an))=bh
ao= -64
ap=h-ao
if ap!=T{g=g-ao
h=ap
goto aa
}
f:Fn14160(m,k)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=w
a6= *_i32(a,uint32(d)+28)
m.T0[l0].(func(*base.Module,int32,int32,int32))(m,k,a6,v)
a=m.M
a7=m.ExcPending
if a7!=0{goto c
}
j=0
goto d
j:N= *_i32(a,uint32(d)+24)
aq=0
aK=m.G0
e=aK-32
m.G0=e
*_i64(a,uint32(e)+8)=3
o=base.I32_wrap_i64(aq)&268435455
*_i32(a,uint32(e)+20)=o
*_i32(a,uint32(e)+24)=o
*_u32(a,uint32(e)+28)=uint32(aq)
if o!=0{goto ab
}
O=base.B2i32(o!=0)
ac: *_i32(a,uint32(e)+4)=O
*_i32(a,uint32(e)+16)=e+20
aL=Fn31598(m,N,e+4)
a=m.M
m.G0=e+32
if aL!=0{v=N
goto e
}
aM= *(*int32)(unsafe.Add(a,_consts[34]))
aN=Fn11991(m,aM,0,8698491,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
j= -1
goto d
ab:O=2
goto ac
k:P=2
goto l
g:S=i+32
goto W
X:l=x
n=r
ad:U=4
a2= *_i32(a,uint32(n+U))
y= *_i32(a,uint32(n))
V=8
W= *_i32(a,uint32(n+V))
*_i32(a,uint32(l+V))=W
*_i32(a,uint32(l+U))=a2
*_i32(a,uint32(l))=y
if W&65280!=0{goto ae
}
af:X=12
a4= *_i32(a,uint32(n+X))
*_i32(a,uint32(l+X))=a4
Y=16
Z=n+Y
if Z!=T{l=l+Y
n=Z
goto ad
}
goto f
ae:a3= *_i32(a,uint32(y))
*_i32(a,uint32(y))=a3+1
goto af
Y:s=x
ab=aa
t=r
ag:a8= *_i64(a,uint32(t)+8)
*_i64(a,uint32(s)+8)=a8
a9= *_i64(a,uint32(t))
*_i64(a,uint32(s))=a9
ac=16
ad=s+ac
ae=t+ac
af=ab-1
if af!=0{s=ad
ab=af
t=ae
goto ag
}
ag=ad
ah=ae
goto Z
}
func Fn2826(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,as,d,at,B,au,v,i,av,aw,ax,C,D,ay,E,F int32
var az,aA,aB,G,b,aC,w,j,aD,aE,aF,H,I,aG,J,K int32
var aH,aI,aJ,L,c,aK,o,p,N,aL,O,aM,e,q,P,aN int32
var aO,aP,aQ,h,aR,aS,k,aT,x,aU,Q,r,y,aV,R,aW int32
var aX,S,s,T,aY,l,n,U,aZ,z,V,W,a0,X,a1,Y int32
var Z,aa,t,ab,u,ac,ad,ae,af,ag,ah,f,g,ai,aj,ak int32
var al,am,an,ao,ap,a2,a3,a4,a5,a6 int32
var aq,ar,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int64
_=aP
A=0
as=m.G0
d=as-32
m.G0=d
at= *_i32(a,uint32(l0)+28)
if at!=2{goto h
}
v=1
i=l0+48
av=Fn2785(m,i,d+28,v,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
if av==0{goto i
}
w=2
j=l0- -64
aD=Fn2785(m,j,d+24,w,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
if aD!=0{goto j
}
aF= *(*int32)(unsafe.Add(a,_consts[6]))
if aF!=0{o=j
p=w
goto d
}
H=int32(*_u8(a,uint32(j)+8))
if H==10{goto k
}
J=j
K=H
l:switch K&255-2{case 0:goto m
case 1:goto n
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
case 16:goto z
case 17:goto A
default:L=8793884
}
B:c=L
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
o=j
p=w
d:N=0
Fn11503(m,1,p,N,N,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
e:m.G0=d+32
return
j:O= *_i32(a,uint32(d)+24)
aq=0
aM=m.G0
e=aM-32
m.G0=e
*_i64(a,uint32(e)+8)=3
q=base.I32_wrap_i64(aq)&268435455
*_i32(a,uint32(e)+20)=q
*_i32(a,uint32(e)+24)=q
*_u32(a,uint32(e)+28)=uint32(aq)
if q!=0{goto C
}
P=base.B2i32(q!=0)
D: *_i32(a,uint32(e)+4)=P
*_i32(a,uint32(e)+16)=e+20
aN=Fn31598(m,O,e+4)
a=m.M
m.G0=e+32
if aN==0{goto E
}
h= *(*int32)(unsafe.Add(a,_consts[35]))
aR= *_i32(a,uint32(h)+24)
aS= *_i32(a,uint32(h)+16)
k=Fn11462(m,(aR-int32(uint32(aS^-1)>>30)&1)<<4- -64)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
ar=0
*_i64(a,uint32(k)+8)=ar
*_i64(a,uint32(k))=ar
x=k+16
Fn13598(m,x,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
Q=0
*_i32(a,uint32(x)+24)=Q
r= *_i32(a,uint32(h)+24)
if r==Q{goto f
}
y=k+48
aV=int32(*_u8(a,uint32(h)+19))
if aV&2==0{goto g
}
R= *_i32(a,uint32(h)+216)
if R==0{goto g
}
aW= *(*int32)(unsafe.Add(a,_consts[36]))
aX= *_i32(a,uint32(aW+R))
S=aX
F:s= *_i32(a,uint32(S))
T=s+r<<4
aY=int32(*_u8(a,uint32(h)))
if aY!=1{goto G
}
aa=r&3
if aa!=0{goto H
}
ag=y
ah=s
I:if uint32((r-1)&268435455)<3{goto f
}
f=ag
g=ah
J:a9= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=a9
ba= *_i64(a,uint32(g))
*_i64(a,uint32(f))=ba
ai=24
bb= *_i64(a,uint32(g+ai))
*_i64(a,uint32(f+ai))=bb
aj=16
bc= *_i64(a,uint32(g+aj))
*_i64(a,uint32(f+aj))=bc
ak=40
bd= *_i64(a,uint32(g+ak))
*_i64(a,uint32(f+ak))=bd
al=32
be= *_i64(a,uint32(g+al))
*_i64(a,uint32(f+al))=be
am=48
bf= *_i64(a,uint32(g+am))
*_i64(a,uint32(f+am))=bf
an=56
bg= *_i64(a,uint32(g+an))
*_i64(a,uint32(f+an))=bg
ao= -64
ap=g-ao
if ap!=T{f=f-ao
g=ap
goto J
}
f:Fn14160(m,k)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
a3= *_i32(a,uint32(d)+28)
a4=Fn14188(m,k,a3,O)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if a4!=0{goto e
}
Fn13803(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto e
h:B=2
Fn11502(m,B,B)
a=m.M
au=m.ExcPending
if au==0{o=A
p=A
goto d
}
c:return
i:ax= *(*int32)(unsafe.Add(a,_consts[6]))
if ax!=0{o=i
p=v
goto d
}
C=int32(*_u8(a,uint32(i)+8))
if C==10{goto K
}
E=i
F=C
L:switch F&255-2{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5:goto R
case 6:goto S
case 7:goto T
case 8,9,13,15:goto U
case 10:goto V
case 11:goto W
case 12:goto X
case 14:goto Y
case 16:goto Z
case 17:goto aa
default:G=8793884
}
ab:b=G
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
o=i
p=v
goto d
Z:G=8787396
goto ab
N:b=8879606
goto b
M:b=8905609
goto b
U:base.Wasm_trap_unreachable()
for{}
aa:b=8524527
goto b
Y:b=9023364
goto b
X:b=9017202
goto b
R:b=8423666
goto b
W:b=8952703
goto b
V:b=8952984
goto b
T:b=8987399
goto b
Q:b=8850815
goto b
P:b=8524692
goto b
O:b=8482294
goto b
S:az= *_i32(a,uint32(E))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
b=aB+20
goto b
K:D= *_i32(a,uint32(i))
ay=int32(*_u8(a,uint32(D)+16))
E=D+8
F=ay
goto L
z:L=8787396
goto B
n:c=8879606
goto a
m:c=8905609
goto a
u:base.Wasm_trap_unreachable()
for{}
A:c=8524527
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
s:aH= *_i32(a,uint32(J))
aI= *_i32(a,uint32(aH)+16)
aJ= *_i32(a,uint32(aI)+4)
c=aJ+20
goto a
k:I= *_i32(a,uint32(j))
aG=int32(*_u8(a,uint32(I)+16))
J=I+8
K=aG
goto l
C:P=2
goto D
E:aO= *(*int32)(unsafe.Add(a,_consts[34]))
aP=Fn11991(m,aO,0,8698491,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
goto e
g:S=h+32
goto F
G:l=y
n=s
ac:U=4
aZ= *_i32(a,uint32(n+U))
z= *_i32(a,uint32(n))
V=8
W= *_i32(a,uint32(n+V))
*_i32(a,uint32(l+V))=W
*_i32(a,uint32(l+U))=aZ
*_i32(a,uint32(l))=z
if W&65280!=0{goto ad
}
ae:X=12
a1= *_i32(a,uint32(n+X))
*_i32(a,uint32(l+X))=a1
Y=16
Z=n+Y
if Z!=T{l=l+Y
n=Z
goto ac
}
goto f
ad:a0= *_i32(a,uint32(z))
*_i32(a,uint32(z))=a0+1
goto ae
H:t=y
ab=aa
u=s
af:a7= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=a7
a8= *_i64(a,uint32(u))
*_i64(a,uint32(t))=a8
ac=16
ad=t+ac
ae=u+ac
af=ab-1
if af!=0{t=ad
ab=af
u=ae
goto af
}
ag=ad
ah=ae
goto I
}
func Fn2840(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,x,b,h,y,d,j,k,z,A,B,i,C,l,D,E int32
var n,o,p,q,r,s,t,F,G,H,u,v,I,J,K int32
var e,L,w,N,c,f,O int64
_=I
g=0
e=0
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+28)=g
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
h= *_i32(a,uint32(l0)+28)
if 3<=uint32(h){goto f
}
if h==0{f=e
goto b
}
d=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j!=6{goto g
}
B= *_i32(a,uint32(d))
*_i32(a,uint32(b)+28)=B
d:if h!=2{f=e
goto b
}
i=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto h
}
l=2
D=Fn11526(m,i,b+8,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
n=i
o=l
p=0
j:q=n
r=o
s=p
t=9
k:Fn11503(m,t,r,0,s,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:m.G0=b+32
return
b:H= *_i32(a,uint32(l0)+16)
u=H-16
v= *_i32(a,uint32(b)+28)
if v!=0{goto l
}
O= *_i64(a,uint32(b)+16)
Fn14161(m,u,O)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
e:if c==0{f=c
goto b
}
if uint64(c-2)<61{f=c
goto b
}
*_i32(a,uint32(b))=62
Fn11511(m,2,9101520,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
i:N= *_i64(a,uint32(b)+8)
c=N
goto e
f:Fn11502(m,0,2)
a=m.M
y=m.ExcPending
if y==0{q=g
r=g
s=0
t=1
goto k
}
a:return
g:if j==4{goto m
}
k=1
z=Fn11533(m,d,b+28,b+16,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
n=d
o=k
p=28
goto j
m: *_i32(a,uint32(b)+28)=0
L= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=L
goto d
h:w= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=w
c=w
goto e
l:I=Fn2789(m,u,v,f,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
goto c
}
func Fn2976(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,d,i,o,p,q,e,j,k,h,l,f,b,c,n int32
var r,s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int64
g=l1+104
d= *_i32(a,uint32(l1)+96)
i=g+d
o=int32(*_u8(a,uint32(i)))
p= *_i32(a,uint32(l1)+100)
q=o|int32(base.Ui32(int32(128))>>(uint(p&7)%32))
*_u8(a,uint32(i))=uint8(q)
e=l1- -64
j=d+1
if 32<=d{goto c
}
if d==31{goto a
}
h=j
d:l=32-h
if l==0{goto a
}
base.MemoryFill(m,h+g,int32(0),l)
a:r= *_i64(a,uint32(e)+24)
*_i64(a,uint32(l1)+160)=r
s= *_i64(a,uint32(e)+16)
*_i64(a,uint32(l1)+152)=s
t= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l1)+144)=t
u= *_i64(a,uint32(e))
*_i64(a,uint32(l1)+136)=u
Fn2975(m,l1)
a=m.M
f=0
e:b=l0+f
c=l1+f
v=int64(*_u8(a,uint32(c)+7))
*_u8(a,uint32(b))=uint8(v)
w=int64(*_u16(a,uint32(c)+6))
*_u8(a,uint32(b+1))=uint8(w)
x= *_i64(a,uint32(c))
y=int64(uint64(x)>>40)
*_u8(a,uint32(b+2))=uint8(y)
z=int64(*_u32(a,uint32(c)+4))
*_u8(a,uint32(b+3))=uint8(z)
A= *_i64(a,uint32(c))
B=int64(uint64(A)>>24)
*_u8(a,uint32(b+4))=uint8(B)
C= *_i64(a,uint32(c))
D=int64(uint64(C)>>16)
*_u8(a,uint32(b+5))=uint8(D)
E= *_i64(a,uint32(c))
F=int64(uint64(E)>>8)
*_u8(a,uint32(b+6))=uint8(F)
G= *_i64(a,uint32(c))
*_u8(a,uint32(b+7))=uint8(G)
n=f+8
if n!=64{f=n
goto e
}
base.MemoryFill(m,l1,int32(0),int32(168))
return
c:if 62<uint32(d){goto b
}
k=d^63
if k==0{goto b
}
base.MemoryFill(m,j+g,int32(0),k)
b:Fn2975(m,l1)
a=m.M
h=0
goto d
}
func Fn3212(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,b,l,n,o,p,g,q,r,s,e,f,t,h,u int32
var i,v,w,x,d,y,z,A,B,C,D,E,F,j,G,H int32
var I,J int32
c=0
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+28)=c
Fn3096(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+12)=b+40
if o==8{goto c
}
g=0
d:q=Fn11539(m,n,g,8603560,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(s))
f=e-32
Fn3096(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=e-24
u= *_i32(a,uint32(h))
if u==0{goto e
}
w= *_i32(a,uint32(b)+44)
x= *_i32(a,uint32(b)+40)
d=e-28
Fn3088(m,b+32,b+36,w,x,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[38]))=z
A= *_i32(a,uint32(d))
if 0<A{goto f
}
C= *_i32(a,uint32(h))
D= *_i32(a,uint32(b)+32)
E= *_i32(a,uint32(b)+36)
Fn33819(m,C,0,D,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j= *_i32(a,uint32(b)+32)
if j!=0{goto g
}
h:H= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[38]))=H
I= *_i32(a,uint32(d))
if 0<I{goto i
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
c:g=l0+16
goto d
e:i=0
Fn13876(m,i,8656298,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:Fn3104(m,f,9382739)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto h
i:Fn3104(m,f,8882630)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3592(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,D,c,E,j,k,F,e,l,n,G,H,I,h,J,o int32
var K,L,p,q,r,s,t,u,v,N,O,P,Q,b,w,x int32
var R,y,S,T,U,f,z,A,B,d,C,i,V int32
var W,X,Y int64
g=0
D=m.G0
c=D-32
m.G0=c
Fn3096(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(c)+16)=10
*_i64(a,uint32(c))=0
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto h
}
e=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l!=6{goto i
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(c)+12)=I
f:if j==1{goto c
}
h=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==4{goto j
}
o=2
K=Fn11526(m,h,c+16,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto c
}
p=h
q=o
r=0
k:s=9
t=r
u=p
v=q
l:Fn11503(m,s,v,0,t,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d:m.G0=c+32
return
a:return
c:O= *_i32(a,uint32(c)+12)
Y= *_i64(a,uint32(c))
P=Fn3575(m,c+28,O,Y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto m
}
b= *_i32(a,uint32(c)+28)
w=int32(*_i8(a,uint32(c)+16))
x= -1
if 34<uint32((w-2)&255){d=x
goto b
}
if uint32(b)<=55295{goto n
}
if uint32(b)<=65535{goto o
}
if 1114111<uint32(b){f=4756
goto e
}
T=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[39])))
U=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+T<<1)+uint32(_consts[40])))
f=b&31+U<<2
e:z=int32(*_u16(a,uint32(f<<1)+uint32(_consts[40])))
if 703<uint32(z){goto g
}
A=int32(uint32(z)>>6)
if A==0{goto g
}
d=A-1
b:C=base.I32_extend8_s(d)
if w<=C{goto p
}
i=C
q:if i<0{goto r
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(i)
goto d
h:k=1
Fn11502(m,k,2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
s=k
t=0
u=g
v=g
goto l
i:if l==4{goto s
}
n=1
G=Fn11533(m,e,c+12,c,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto f
}
p=e
q=n
r=28
goto k
s: *_i32(a,uint32(c)+12)=0
W= *_i64(a,uint32(e))
*_i64(a,uint32(c))=W
goto f
j:X= *_i64(a,uint32(h))
*_i64(a,uint32(c)+16)=X
goto c
m: *_i32(a,uint32(l1)+8)=1
goto d
g:if uint32(b-97)<=25{d=b-87
goto b
}
if uint32(b-65)<=25{d=b-55
goto b
}
if uint32(b-65345)<=25{d=b-55
goto b
}
if 26<=uint32(b-65313){goto t
}
B=b-23
u:d=B
goto b
n:R=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[40])))
f=b&31+R<<2
goto e
o:if uint32(b)<56320{goto v
}
y=0
w:S=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+y)+uint32(_consts[40])))
f=b&31+S<<2
goto e
v:y=640
goto w
t:B= -1
goto u
p:i=x
goto q
r: *(*int32)(unsafe.Add(a,_consts[38]))=1
Fn3097(m,0,8501524)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
}
func Fn3647(m*base.Module,l0 int32)int32{e:=m.M
var f,a,k,l,g,b,n,o,h,c,p,q,i,d,r,s int32
var j int32
f= *(*int32)(unsafe.Add(e,uint32(l0)))
a=int32(*(*uint8)(unsafe.Add(e,uint32(f-1))))
k=a-48
if uint32(k&255)<=9{g=k
}else{if uint32((a-65)&255)<=5{g=a-55
}else{if 6<=uint32((a-97)&255){l= -1
}else{l=a-87
}
g=l
}
}
b=int32(*(*uint8)(unsafe.Add(e,uint32(f-2))))
n=b-48
if uint32(n&255)<10{h=n
}else{if 6<=uint32((b-65)&255){if 6<=uint32((b-97)&255){o= -1
}else{o=b-87
}
h=o
}else{h=b-55
}
}
c=int32(*(*uint8)(unsafe.Add(e,uint32(f-3))))
p=c-48
if uint32(p&255)<10{i=p
}else{if 6<=uint32((c-65)&255){if 6<=uint32((c-97)&255){q= -1
}else{q=c-87
}
i=q
}else{i=c-55
}
}
d=int32(*(*uint8)(unsafe.Add(e,uint32(f-4))))
r=d-48
if uint32(r&255)<10{j=r
}else{if 6<=uint32((d-65)&255){if 6<=uint32((d-97)&255){s= -1
}else{s=d-87
}
j=s
}else{j=d-55
}
}
return j<<12|(i<<8|(h<<4|g))
}
func Fn3648(m*base.Module,l0 int32)int32{e:=m.M
var t,f,a,k,l,g,b,n,o,h,c,p,q,i,d,r int32
var s,j int32
t= *(*int32)(unsafe.Add(e,uint32(l0)))
f=t-7
a=int32(*(*uint8)(unsafe.Add(e,uint32(f))))
k=a-48
if uint32(k&255)<=9{g=k
}else{if uint32((a-65)&255)<=5{g=a-55
}else{if 6<=uint32((a-97)&255){l= -1
}else{l=a-87
}
g=l
}
}
b=int32(*(*uint8)(unsafe.Add(e,uint32(f-1))))
n=b-48
if uint32(n&255)<10{h=n
}else{if 6<=uint32((b-65)&255){if 6<=uint32((b-97)&255){o= -1
}else{o=b-87
}
h=o
}else{h=b-55
}
}
c=int32(*(*uint8)(unsafe.Add(e,uint32(f-2))))
p=c-48
if uint32(p&255)<10{i=p
}else{if 6<=uint32((c-65)&255){if 6<=uint32((c-97)&255){q= -1
}else{q=c-87
}
i=q
}else{i=c-55
}
}
d=int32(*(*uint8)(unsafe.Add(e,uint32(f-3))))
r=d-48
if uint32(r&255)<10{j=r
}else{if 6<=uint32((d-65)&255){if 6<=uint32((d-97)&255){s= -1
}else{s=d-87
}
j=s
}else{j=d-55
}
}
return j<<12|(i<<8|(h<<4|g))
}
func Fn3756(m*base.Module,l0 int64,l1 int32,l2 int32)int32{a:=m.M
var c,l,d,n,o,b,D,E,p,F,q,G,h,r,e,H int32
var I,s,t,u int32
var i,J,v,j,w,x,y,f,z,A,B,g,k,C,K,L int64
if l0!=0{c=base.I32_wrap_i64(int64(uint64(l0)>>63))
l=c
i=l0
for{d=l+1
J=base.I64_div_s(i,int64(10))
if 19<=uint64(i+9){l=d
i=J
continue
}
break
break
}
v=l0>>63
j=l0^v-v
if uint32(l2)<uint32(d){if l2!=d{w=j
n=l2
for{x=base.I64_div_u_s(w,int64(10))
o=n+1
if d!=o{w=x
n=o
continue
}
break
break
}
y=x
}else{y=j
}
b=l2
f=y
}else{b=d
f=j
}
if l0<0{D=45
*_u8(a,uint32(l1))=uint8(D)
}else{}
E=0
*_u8(a,uint32(l1+b))=uint8(E)
if b==c{u=c
}else{p=1
if(b-c)&p!=0{q=b-1
z=10
A=base.I64_div_u_s(f,z)
G=int32(*_u8(a,uint32(base.I32_wrap_i64(f-A*z))+uint32(_consts[41])))
*_u8(a,uint32(l1+q))=uint8(G)
h=q
B=A
}else{h=b
B=f
}
if b!=c+p{g=B
r=c-h
e=l1+h-2
for{k=10
C=base.I64_div_u_s(g,k)
K=base.I64_rem_u_s(C,k)
H=int32(*_u8(a,uint32(base.I32_wrap_i64(K))+uint32(_consts[41])))
*_u8(a,uint32(e))=uint8(H)
I=int32(*_u8(a,uint32(base.I32_wrap_i64(g-C*k))+uint32(_consts[41])))
*_u8(a,uint32(e+1))=uint8(I)
s=2
L=base.I64_div_u_s(g,int64(100))
t=r+s
if t!=0{g=L
r=t
e=e-s
continue
}
break
break
}
}else{}
u=b
}
return u
}
if l2==0{return 0
}
F=48
*_u8(a,uint32(l1))=uint8(F)
return 1
}
func Fn3903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var ab,h,B,f,d,r,C,D,l,E,s,F,G,i,H,n int32
var I,J,K,L,t,u,v,a,k,ac,ad,N,O,g,e,w int32
var P,Q,o,R,x,S,T,j,U,p,V,W,X,Y,y,z int32
var A,c,ae,Z,aa,q int32
ab=m.G0
h=ab-16
m.G0=h
*(*int32)(unsafe.Add(b,uint32(h)+8))=l2
B=h+8
f= *(*int32)(unsafe.Add(b,uint32(B)))
d=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if uint32(d)<=223{goto k
}
if uint32(d)<=239{goto l
}
i=2097151
if 244<uint32(d){a=i
goto a
}
H=f+3
if uint32(l3)<=uint32(H){a=i
goto a
}
n=int32(*(*int8)(unsafe.Add(b,uint32(f)+1)))
switch d-240{case 0:goto m
default:case 4:goto n
}
if-65<n{a=i
goto a
}
f:I=int32(*(*int8)(unsafe.Add(b,uint32(f)+2)))
if-65<I{a=i
goto a
}
J=int32(*(*int8)(unsafe.Add(b,uint32(H))))
if-65<J{a=i
goto a
}
K=6
L=63
t=J
u=4
v=(d<<(uint(K)%32)&448|n&L)<<12|I&L<<(uint(K)%32)
g: *(*int32)(unsafe.Add(b,uint32(B)))=u+f
a=v|t&63
a:if a==2097151{goto c
}
if uint32(a)<=12271{goto o
}
if uint32(a)<12289{goto d
}
if uint32(a)<=64975{goto p
}
if uint32(a)<65008{goto d
}
if uint32(a)<65534{goto c
}
if uint32(a-65536)<1048576{goto c
}
d:if uint32(a-8255)<2{goto c
}
if 1<uint32(a-8204){goto q
}
c:k=Fn3881(m,l0,l1,l2,l3)
b=m.M
ac=m.ExcPending
if ac!=0{goto r
}
if k==0{goto s
}
if uint32(l3)<=uint32(k){goto h
}
ad=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if ad!=40{goto h
}
*(*int32)(unsafe.Add(b,uint32(l1)+56))=2
q=k+1
e:m.G0=h+16
return q
q: *(*int32)(unsafe.Add(b,uint32(h)+12))=l2
N=int32(*(*int8)(unsafe.Add(b,uint32(l2))))
if 0<=N{goto t
}
O=h+12
g= *(*int32)(unsafe.Add(b,uint32(O)))
e=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if uint32(e)<=223{goto u
}
if uint32(e)<=239{goto v
}
j=2097151
if 244<uint32(e){c=j
goto b
}
U=g+3
if uint32(l3)<=uint32(U){c=j
goto b
}
p=int32(*(*int8)(unsafe.Add(b,uint32(g)+1)))
switch e-240{case 0:goto w
default:case 4:goto x
}
if-65<p{c=j
goto b
}
i:V=int32(*(*int8)(unsafe.Add(b,uint32(g)+2)))
if-65<V{c=j
goto b
}
W=int32(*(*int8)(unsafe.Add(b,uint32(U))))
if-65<W{c=j
goto b
}
X=6
Y=63
y=W
z=4
A=(e<<(uint(X)%32)&448|p&Y)<<12|V&Y<<(uint(X)%32)
j: *(*int32)(unsafe.Add(b,uint32(O)))=z+g
c=A|y&63
b:ae= *(*int32)(unsafe.Add(b,uint32(h)+12))
Z=c
aa=ae
y: *(*int32)(unsafe.Add(b,uint32(l1)+12))=Z
*(*int32)(unsafe.Add(b,uint32(l1)+56))=12
q=aa
goto e
k:r=2097151
if uint32(d)<194{a=r
goto a
}
C=f+1
if uint32(l3)<=uint32(C){a=r
goto a
}
D=int32(*(*int8)(unsafe.Add(b,uint32(C))))
if-65<D{a=r
goto a
}
t=D
u=2
v=d<<6&1984
goto g
l:l=2097151
E=f+2
if uint32(l3)<=uint32(E){a=l
goto a
}
s=int32(*(*int8)(unsafe.Add(b,uint32(f)+1)))
if d==224{goto z
}
if-65<s{a=l
goto a
}
A:F=int32(*(*int8)(unsafe.Add(b,uint32(E))))
if-65<F{a=l
goto a
}
G=6
t=F
u=3
v=(d<<(uint(G)%32)&960|s&63)<<(uint(G)%32)
goto g
z:if 224<=uint32((s- -64)&255){goto A
}
a=l
goto a
n:if n<= -113{goto f
}
a=i
goto a
m:if 208<=uint32((n- -64)&255){goto f
}
a=i
goto a
o:if uint32(a)<=8191{goto B
}
if uint32(a)<8304{goto d
}
if 4294964624<=uint32(a-11264){goto d
}
goto c
B:if 894<uint32(a){goto c
}
if 645<=uint32(a-248){goto d
}
goto c
p:if 4294960896<=uint32(a-63744){goto d
}
goto c
r:return 0
s:q=0
goto e
h: *(*int32)(unsafe.Add(b,uint32(l1)+56))=1
q=k
goto e
t:Z=N
aa=l2+1
goto y
u:w=2097151
if uint32(e)<194{c=w
goto b
}
P=g+1
if uint32(l3)<=uint32(P){c=w
goto b
}
Q=int32(*(*int8)(unsafe.Add(b,uint32(P))))
if-65<Q{c=w
goto b
}
y=Q
z=2
A=e<<6&1984
goto j
v:o=2097151
R=g+2
if uint32(l3)<=uint32(R){c=o
goto b
}
x=int32(*(*int8)(unsafe.Add(b,uint32(g)+1)))
if e==224{goto C
}
if-65<x{c=o
goto b
}
D:S=int32(*(*int8)(unsafe.Add(b,uint32(R))))
if-65<S{c=o
goto b
}
T=6
y=S
z=3
A=(e<<(uint(T)%32)&960|x&63)<<(uint(T)%32)
goto j
C:if 224<=uint32((x- -64)&255){goto D
}
c=o
goto b
x:if p<= -113{goto i
}
c=j
goto b
w:if 208<=uint32((p- -64)&255){goto i
}
c=j
goto b
}
func Fn4491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,v,a,w,r,x,f,d,g,h,s,i,y,z,j,k int32
var l,n,t,o,A,B,p,q,u,C,e int32
c=0
v=m.G0
a=v-272
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+264))=l1
*(*int32)(unsafe.Add(b,uint32(a)+268))=l0
*(*int32)(unsafe.Add(b,uint32(a)+260))=l2
if l1==c{e=c
goto a
}
b:w= *(*int32)(unsafe.Add(b,uint32(l3)+32))
r=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,a+268,a+264,a,64,a+260)
b=m.M
x=m.ExcPending
if x!=0{goto c
}
if r!=0{goto d
}
e:C= *(*int32)(unsafe.Add(b,uint32(a)+264))
if C!=0{goto b
}
e=c
a:m.G0=a+272
return e
c:return 0
d:f=0
f:d= *(*int32)(unsafe.Add(b,uint32(a+f<<2)))
g=9684
h=10009
g:s=int32(uint32(g+h)>>1)
i=s&2147483646
y= *(*int32)(unsafe.Add(b,uint32(s<<2|4)+uint32(_consts[42])))
if uint32(y)<uint32(d){goto h
}
z= *(*int32)(unsafe.Add(b,uint32(i<<2)+uint32(_consts[42])))
if uint32(z)<=uint32(d){goto i
}
j=g
k=i-2
j:if j<=k{g=j
h=k
goto g
}
l=10010
n=10945
k:t=int32(uint32(l+n)>>1)
o=t&2147483646
A= *(*int32)(unsafe.Add(b,uint32(t<<2|4)+uint32(_consts[42])))
if uint32(A)<uint32(d){goto l
}
B= *(*int32)(unsafe.Add(b,uint32(o<<2)+uint32(_consts[42])))
if uint32(B)<=uint32(d){goto m
}
p=l
q=o-2
n:if p<=q{l=p
n=q
goto k
}
e=c
goto a
h:j=i+2
k=h
goto j
i:e=1
goto a
m:u=f+1
if u!=r{f=u
goto f
}
goto e
l:p=o+2
q=n
goto n
}
func Fn4528(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,d,f,e,g,h,o,p,q,r,s,t,u,v int32
var c,w,x,y,z,A,B,C,D,E,F,i,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,j,W,X,Y,b int32
var Z int32
_=X
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
d= *_i32(a,uint32(l0)+32)
f=0
*_i32(a,uint32(l0)+32)=f
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=e& -65536
g=e&255
if g==f{goto c
}
if 18433<=uint32(e&65280){goto f
}
g:c= -1
w=int32(*_u8(a,uint32(int32(uint32(d)>>18)&63)+uint32(_consts[43])))
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+16)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,w,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{b=c
goto b
}
B=int32(*_u8(a,uint32(int32(uint32(d)>>12)&63)+uint32(_consts[43])))
C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l0)+16)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,B,C)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<0{b=c
goto b
}
i= *_i32(a,uint32(l0)+16)
if g==1{goto h
}
O=int32(*_u8(a,uint32(int32(uint32(d)>>6)&63)+uint32(_consts[43])))
P= *_i32(a,uint32(l0)+24)
Q=m.T0[i].(func(*base.Module,int32,int32)int32)(m,O,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{b=c
goto b
}
S= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+16)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,61,S)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<0{b=c
goto b
}
c:j= *_i32(a,uint32(l0)+20)
if j!=0{goto i
}
d:b=0
b:Z=m.G0
m.G0=Z+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:h= -1
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+16)
q=m.T0[p].(func(*base.Module,int32,int32)int32)(m,13,o)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{b=h
goto b
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(l0)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,10,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{b=h
goto b
}
goto g
a:return 0
h:G= *_i32(a,uint32(l0)+24)
H=m.T0[i].(func(*base.Module,int32,int32)int32)(m,61,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<0{b=c
goto b
}
J= *_i32(a,uint32(l0)+24)
K= *_i32(a,uint32(l0)+16)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,61,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto c
}
b=c
goto b
i:W= *_i32(a,uint32(l0)+24)
X=m.T0[j].(func(*base.Module,int32)int32)(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
goto d
}
func Fn4578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{d:=m.M
var j,s,k,l,e,g,n,o,t,a,u,p,q,v,w,b int32
var c,f,h,r,i int32
j= *(*int32)(unsafe.Add(d,uint32(l0)))
s= *(*int32)(unsafe.Add(d,uint32(l1)))
k=j+s
if s==0{goto c
}
if l3==0{goto c
}
l=l2
e=j
e:g=e+1
n=int32(*(*uint8)(unsafe.Add(d,uint32(e))))
o=base.I32_extend8_s(n)
if 0<=o{c=g
f=n
goto b
}
t=255
if base.B2i32(uint32((o+95)&t)<9)|base.B2i32(uint32((o+80)&t)<72)==0{b=g
goto a
}
if uint32(k)<=uint32(g){b=g
goto a
}
a=e+2
u=int32(*(*uint8)(unsafe.Add(d,uint32(e)+1)))
if 93<uint32((u+95)&255){b=a
goto a
}
p=u+n*192
switch p-31076{case 0:c=a
f=12539
goto b
default:case 6:goto f
}
q=p-24768
if uint32(q-6497)<10{b=a
goto a
}
v=p-24832
if v==6499{b=a
goto a
}
if uint32(q-7321)<38{b=a
goto a
}
if uint32(q-7675)<10{b=a
goto a
}
w=int32(*(*uint16)(unsafe.Add(d,uint32(v<<1)+uint32(_consts[44]))))
if w!=0{c=a
f=w
goto b
}
b=a
a:c=b
f= -1
b: *(*int32)(unsafe.Add(d,uint32(l)))=f
h=l+4
if uint32(k)<=uint32(c){r=h
i=c
goto d
}
if uint32(h)<uint32(l2+l3<<2){l=h
e=c
goto e
}
r=h
i=c
d: *(*int32)(unsafe.Add(d,uint32(l0)))=i
*(*int32)(unsafe.Add(d,uint32(l1)))=k-i
return(r-l2)>>2
c:r=l2
i=j
goto d
f:c=a
f=8213
goto b
}
func Fn4967(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,b,o,p,q,j,r,s,t,f,g,u,v,w,x int32
var y,z,A,B,k,C,D,E,F,l,h,d,e,G,n,H int32
i=0
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+60)=i
q= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+52)=q
*_i32(a,uint32(b)+48)=c+ -4
if p==8{goto c
}
j=i
d:r=Fn11539(m,o,j,9242667,c+-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(t))
g= *_i32(a,uint32(f-8))
if g==0{goto e
}
x= *_i32(a,uint32(g)+8)
if uint32(x)<=1{goto f
}
B= *_i32(a,uint32(g))
k= *_i32(a,uint32(B))
if k==0{goto g
}
F= *_i32(a,uint32(k))
l= *_i32(a,uint32(F)+36)
if l!=0{goto h
}
h=9844351
i:d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
H=0
*_u8(a,uint32(d+n))=uint8(H)
b:m.G0=b- -64
return
c:j=l0+16
goto d
a:return
e:u= *_i32(a,uint32(f)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:y= *_i32(a,uint32(f)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:C= *_i32(a,uint32(f)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+32)=D
Fn13876(m,0,9022407,c+-32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:h=l
goto i
j:base.MemoryCopy(m,n,h,d)
goto k
}
func Fn5154(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,f,w,U,x,V,y,l,W,X,z,A,Y,B,C,D int32
var E,Z,b,i,aa,n,o,ab,p,q,r,F,G,H,s,I int32
var t,ac,ad,j,c,ae,af,J,K,ag,L,d,u,N,ah,ai int32
var O,aj,ak,P,v,k,al,am,e,an,ao,ap,aq,ar,g int32
var Q,as,R,at,S,au,av,aw,h int64
T=m.G0
f=T-48
m.G0=f
w=1
U= *_i32(a,uint32(l0)+28)
if U!=w{goto j
}
l=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W==6{goto k
}
z=1
A=Fn11520(m,l,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if A!=0{b=A
goto g
}
B=z
C=l
D=9
E=4
l:Fn11503(m,D,B,0,E,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c:m.G0=f+48
return
g:i= *(*int32)(unsafe.Add(a,_consts[46]))
if i==0{goto d
}
aa=int32(*_u8(a,uint32(i)))
if aa==0{goto d
}
n=Fn37997(m,i)
a=m.M
o= *(*int32)(unsafe.Add(a,_consts[47]))
if o==0{goto h
}
ab=Fn37997(m,o)
a=m.M
if uint32(ab)<uint32(n){goto h
}
p=0
if n==p{t=p
goto i
}
q=o
r=i
F=n
m:G=int32(*_u8(a,uint32(q)))
H=int32(*_u8(a,uint32(r)))
if G==H{goto n
}
t=G-H
i:if t==0{goto d
}
h:Fn13870(m,2,8874591,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
j:x=1
Fn11502(m,x,x)
a=m.M
V=m.ExcPending
if V==0{y=0
B=y
C=0
D=w
E=y
goto l
}
a:return
k:X= *_i32(a,uint32(l))
b=X
goto g
d:ad=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if ad==0{goto o
}
j=2
c=Fn5238(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{g=j
goto b
}
af= *(*int32)(unsafe.Add(a,_consts[49]))
J=af+48
K=0
Q= *_i64(a,uint32(c)+8)
if Q==0{goto p
}
R=Q
q:ag= *_i32(a,uint32(J))
at= *(*int64)(unsafe.Add(a,_consts[50]))
S=at^R
au=int64(*_u32(a,uint32(J)+12))
av=base.I64_rem_u_s(S,au)
L= *_i32(a,uint32(ag+base.I32_wrap_i64(av)<<2))
if L==0{v=K
goto e
}
d=L
r:aw= *_i64(a,uint32(d))
if aw!=S{goto f
}
u= *_i32(a,uint32(d)+8)
if c!=u{goto s
}
t:O= *_i32(a,uint32(d)+16)
aj=int32(*_u8(a,uint32(d)+20))
if aj!=1{v=O
goto e
}
ak= *_i32(a,uint32(O)+16)
k=ak
u:if k==0{g=j
goto b
}
al=int32(*_u8(a,uint32(k)+296))
if al!=0{g=j
goto b
}
am=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if am==1{goto v
}
w:g=3
b: *_i32(a,uint32(l1)+8)=g
goto c
n:s=1
I=F-s
if I!=0{q=q+s
r=r+s
F=I
goto m
}
t=p
goto i
o: *_i32(a,uint32(l1)+8)=2
goto c
p:as=Fn13772(m,c)
a=m.M
R=as
goto q
e:k=v
goto u
x:v=K
goto e
f:P= *_i32(a,uint32(d)+12)
if P!=0{d=P
goto r
}
goto x
s:N= *_i32(a,uint32(u)+16)
ah= *_i32(a,uint32(c)+16)
if N!=ah{goto f
}
ai=Fn37983(m,u+20,c+20,N)
a=m.M
if ai!=0{goto f
}
goto t
v:e=f+8
h=0
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
an=int32(*_u8(a,uint32(b)+4))
if an&64==0{goto y
}
z: *_i32(a,uint32(e)+20)=b
ap=Fn5237(m,k,f+8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn13768(m,f+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if ap!=0{g=j
goto b
}
goto w
y:ao= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ao+1
goto z
}
func Fn5171(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,w,h,x,y,k,z,l,f,n,b,A,o,d,B,C int32
var e,D,E,c,F,p,q,r,s,G,H,g,I,t,u,i int32
var J,K,v int32
j=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if j==0{goto d
}
w= *_i32(a,uint32(j))
h=w
e:if h==0{goto f
}
v=h
g:return v
d:h=0
goto e
f:x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l1)+44)
k=y|1
Fn5226(m,l0,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l= *_i32(a,uint32(l1)+44)
f=(x+28)& -8
n=l+f
b= *(*int32)(unsafe.Add(a,_consts[52]))
A= *_i32(a,uint32(b)+16)
if uint32(n)<=uint32(A){goto h
}
o=(n+4116)& -4096
d=o-21
B=int32(*_u8(a,uint32(b)+4))
if B&64!=0{goto b
}
C= *_i32(a,uint32(b))
if C!=1{goto b
}
e=Fn11467(m,b,1,d,24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=d
E= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=E& -513
g=e
c: *(*int32)(unsafe.Add(a,_consts[52]))=g
I= *_i32(a,uint32(l1)+44)
t=g
u=I
i:i=t+u
if f!=0{goto j
}
k:J= *_i32(a,uint32(i)+24)
*_i32(a,uint32(i)+24)=J&-353|64
K= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l1)+44)=K+f
v=k
goto g
a:return 0
h:t=b
u=l
goto i
b:c=Fn11462(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(p){goto l
}
q=p
m:r=q+1
if r!=0{goto n
}
o:G=int32(*_u8(a,uint32(b)+4))
if G&64!=0{g=c
goto c
}
H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H-1
g=c
goto c
l:q=d
goto m
n:s=20
base.MemoryCopy(m,c+s,b+s,r)
goto o
j:base.MemoryCopy(m,i+20,l0,f)
goto k
}
func Fn5318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ap,aq,ar,as,at,au,av,aw,ax,l,n,L,u,ay,v,N int32
var w,x,az,O,aA,P,j,b,aB,Q,R,S,y,d,z,e int32
var A,aC,aD,B,T,U,V,o,p,aE,aF,aG,W,X,C,f int32
var D,g,E,aH,aI,F,Y,Z,aa,q,r,aJ,aK,aL,aM,ab int32
var aN,ac,aO,ad,c,ae,af,aP,aQ,G,ag,aR,aS,ah,ai,aT int32
var aU,k,aj,ak,al,H,h,I,i,J,aV,aW,K,am,an,ao int32
var s,t,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7 int64
_,_,_,_,_,_,_,_=ap,ar,at,av,a0,a2,a3,a4
ap=Fn11936(m,8796646,8,0,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
ar=Fn11936(m,8877286,14,1,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
at=Fn11936(m,8876902,14,2,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av=Fn11939(m,8740774,12,8438474,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
Fn13406(m,23278048,l1,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
l=9317794
n=0
Fn37763(m)
a=m.M
L=Fn37989(m,l,61)
a=m.M
if l==L{goto k
}
u=L-l
ay=int32(*_u8(a,uint32(u)+uint32(_consts[53])))
if ay!=0{j=n
goto d
}
v= *(*int32)(unsafe.Add(a,_consts[54]))
if v==0{j=n
goto d
}
N= *_i32(a,uint32(v))
if N==0{j=n
goto d
}
w=N
x=v+4
l:az=Fn38000(m,l,w,u)
a=m.M
if az==0{goto m
}
n:P= *_i32(a,uint32(x))
if P!=0{w=P
x=x+4
goto l
}
j=n
d:b=j
o:if b!=0{goto p
}
aM= *(*int32)(unsafe.Add(a,_consts[55]))
ab=Fn13251(m,aM,9066081,12)
a=m.M
if ab==0{goto q
}
aN= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(20+aN))
aO= *(*int32)(unsafe.Add(a,_consts[56]))
if ac!=0{goto r
}
ad=aO
s:c=ad
t:if c==0{goto u
}
ae= *_i32(a,uint32(c)+16)
if ae==4{goto v
}
G=ae
w:if G==3{goto x
}
ah=G
y:if ah!=2{goto i
}
ai=2
aT=Fn13678(m,c+20,ai,8746113,ai)
a=m.M
if aT!=0{goto i
}
k=1
e:if k!=0{goto c
}
a: *(*int32)(unsafe.Add(a,_consts[57]))=4
*(*int64)(unsafe.Add(a,_consts[58]))= -1
a2=27990960
a5= *(*int64)(unsafe.Add(a,_consts[59]))
*(*int64)(unsafe.Add(a,_consts[59]))=a5| -9223372036854775807
a3=27990976
a6= *(*int64)(unsafe.Add(a,_consts[60]))
*(*int64)(unsafe.Add(a,_consts[60]))=a6|1357218554368
a4=27990968
a7= *(*int64)(unsafe.Add(a,_consts[61]))
*(*int64)(unsafe.Add(a,_consts[61]))=a7| -8070446271640371121
return 0
b:return 0
c:a0=28091928
a1= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[63]))=a1
*(*int32)(unsafe.Add(a,_consts[62]))=3951
goto a
z:aj=8746113
ak=int32(*_u8(a,uint32(b)))
if ak!=0{goto A
}
ao=aj
B:s=ao
t=0
f:aX=Fn37838(m,t)
a=m.M
aY=int32(*_u8(a,uint32(s)))
aZ=Fn37838(m,aY)
a=m.M
if aX-aZ!=0{goto a
}
goto c
k:b=0
goto o
C:j=O+1
goto d
m:O=w+u
aA=int32(*_u8(a,uint32(O)))
if aA==61{goto C
}
goto n
p:aB=Fn37997(m,b)
a=m.M
switch aB-1{case 0:goto D
case 1:goto z
case 2:default:goto a
}
R=8866974
S=int32(*_u8(a,uint32(b)))
if S!=0{goto E
}
V=R
F:o=V
p=0
g:aE=Fn37838(m,p)
a=m.M
aF=int32(*_u8(a,uint32(o)))
aG=Fn37838(m,aF)
a=m.M
if aE-aG==0{goto a
}
W=8578816
X=int32(*_u8(a,uint32(b)))
if X!=0{goto G
}
aa=W
H:q=aa
r=0
h:aJ=Fn37838(m,r)
a=m.M
aK=int32(*_u8(a,uint32(q)))
aL=Fn37838(m,aK)
a=m.M
if aJ-aL==0{goto c
}
goto a
D:Q=int32(*_u8(a,uint32(b)))
if Q==49{goto c
}
if Q==121{goto c
}
goto a
E:y=b+1
d=R
z=2
e=S
I:A=int32(*_u8(a,uint32(d)))
if A==0{o=d
p=e
goto g
}
if z==0{o=d
p=e
goto g
}
if e!=A{goto J
}
K:B=1
T=d+B
U=int32(*_u8(a,uint32(y)))
if U!=0{y=y+B
d=T
z=z-B
e=U
goto I
}
V=T
goto F
J:aC=Fn37838(m,e)
a=m.M
aD=Fn37838(m,A)
a=m.M
if aC!=aD{o=d
p=e
goto g
}
goto K
G:C=b+1
f=W
D=2
g=X
L:E=int32(*_u8(a,uint32(f)))
if E==0{q=f
r=g
goto h
}
if D==0{q=f
r=g
goto h
}
if g!=E{goto M
}
N:F=1
Y=f+F
Z=int32(*_u8(a,uint32(C)))
if Z!=0{C=C+F
f=Y
D=D-F
g=Z
goto L
}
aa=Y
goto H
M:aH=Fn37838(m,g)
a=m.M
aI=Fn37838(m,E)
a=m.M
if aH!=aI{q=f
r=g
goto h
}
goto N
q:c=0
goto t
r:ad=ac
goto s
u:k=0
goto e
v:af=4
aP=Fn13678(m,c+20,af,8879606,af)
a=m.M
if aP!=0{aQ= *_i32(a,uint32(c)+16)
G=aQ
goto w
}
k=1
goto e
i:aU=Fn37968(m,c+20)
a=m.M
k=base.B2i32(aU!=0)
goto e
x:ag=3
aR=Fn13678(m,c+20,ag,8578816,ag)
a=m.M
if aR!=0{aS= *_i32(a,uint32(c)+16)
ah=aS
goto y
}
k=1
goto e
A:al=1
H=b+al
h=aj
I=al
i=ak
O:J=int32(*_u8(a,uint32(h)))
if J==0{s=h
t=i
goto f
}
if I==0{s=h
t=i
goto f
}
if i!=J{goto P
}
j:K=1
am=h+K
an=int32(*_u8(a,uint32(H)))
if an!=0{H=H+K
h=am
I=I-K
i=an
goto O
}
ao=am
goto B
P:aV=Fn37838(m,i)
a=m.M
aW=Fn37838(m,J)
a=m.M
if aV!=aW{s=h
t=i
goto f
}
goto j
goto j
}
func Fn5481(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,g,h,q,r,s,t,u,i,v,w,c int32
var x,y,z,j,A,k,e,B,f,C int32
var d,D,E int64
l=m.G0
b=l-96
m.G0=b
d=0
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+48
*_i32(a,uint32(b)+20)=b+24
o=Fn11538(m,n,9602992,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g-8))
q= *_i32(a,uint32(h)+60)
if q==0{goto c
}
i= *_i32(a,uint32(h)+4)
Fn5483(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+24)
if w==0{goto b
}
c=Fn11436(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(i)+44)=c
D= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c))=D
y= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+16)=y
E= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+8)=E
z= *_i32(a,uint32(c))
if z==28090144{goto d
}
e:e= *_i32(a,uint32(c)+12)
if e!=0{goto f
}
g:f= *_i32(a,uint32(c)+16)
if f==0{goto b
}
C= *_i32(a,uint32(f))
*_i32(a,uint32(f))=C+1
b:m.G0=b+96
return
a:return
c:r= *_i32(a,uint32(g)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s+20
Fn13876(m,0,9022203,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn11603(m,b+24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
d:j=Fn11446(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k= *_i32(a,uint32(c))
base.MemoryCopy(m,j,k,int32(156))
*_i32(a,uint32(k)+8)=0
*_i32(a,uint32(c))=j
goto e
f:B= *_i32(a,uint32(e))
*_i32(a,uint32(e))=B+1
goto g
}
func Fn5699(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,f,G,r,H,g,I,h,b,J,K,i,L,s,N,l int32
var n,t,u,v,j,w,k,x,O,o,P,p,Q,R,S,y int32
var T,U,V,W,X,c,z,Y,A,d,Z,B,aa,ab,ac,C int32
var e,D int32
var E,ad,q int64
F=m.G0
f=F-16
m.G0=f
G= *_i32(a,uint32(l0)+28)
if G!=2{goto g
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[64]))
J=int32(*_u8(a,uint32(l0)+56))
if J==8{goto h
}
o=b
i:if o!=0{goto j
}
Fn11503(m,9,1,0,18,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:m.G0=f+16
return
g:r=2
Fn11502(m,r,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
I=m.ExcPending
if I==0{goto c
}
a:return
f:if uint64(q-2147483648)<=18446744071562067968{goto k
}
X= *_i32(a,uint32(h))
c= *_i32(a,uint32(X-16))
if c==0{goto l
}
A=base.I32_wrap_i64(q)
d=0
if c==d{e=d
goto b
}
if A<=0{e=d
goto b
}
Z= *_i32(a,uint32(c)+260)
if Z!=1{e=d
goto b
}
B= *_i32(a,uint32(c)+320)
if B==0{e=d
goto b
}
aa= *_i32(a,uint32(B))
if 1<uint32(aa){e=d
goto b
}
ab= *_i32(a,uint32(c)+840)
if ab!=0{e=d
goto b
}
ac=int32(*_u8(a,uint32(c)+844))
if ac!=0{e=d
goto b
}
*_i32(a,uint32(c)+284)=A
C=1
*_u16(a,uint32(c)+280)=uint16(C)
e=C
b:if e==1{goto m
}
D=2
n: *_i32(a,uint32(l1)+8)=D
goto c
o:ad= *_i64(a,uint32(f)+8)
q=ad
goto f
j:U= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,U+20,0,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
d:p=l0- -64
Q=int32(*_u8(a,uint32(l0)+72))
if Q==4{goto p
}
R=Fn11526(m,p,f+8,2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto o
}
y=0
Fn11503(m,9,2,y,y,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
h:if b==0{goto d
}
K= *_i32(a,uint32(h))
i= *_i32(a,uint32(K)+16)
if i==b{goto d
}
L=int32(*_u8(a,uint32(b)+16))
if L&1!=0{goto q
}
v=i
r:j= *_i32(a,uint32(v)+8)
w=base.B2i32(j==b)
if j==b{k=w
goto e
}
if j!=0{v=j
goto r
}
k=w
e:x=k
s:if x!=0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[64]))
o=O
goto i
q:s= *_i32(a,uint32(i)+312)
if s==0{goto t
}
N= *_i32(a,uint32(i)+328)
l=N
n=s-1
u:t= *_i32(a,uint32(l))
u=base.B2i32(t==b)
if t==b{k=u
goto e
}
if n!=0{l=l+4
n=n-1
goto u
}
k=u
goto e
t:x=0
goto s
p:E= *_i64(a,uint32(p))
*_i64(a,uint32(f)+8)=E
q=E
goto f
k: *_i32(a,uint32(f))=2147483647
Fn11511(m,2,9101694,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
l:z=0
Fn13876(m,z,9048978,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
m:D=3
goto n
}
func Fn5736(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,c,I,J,K,L,t,k,u,l,n,N,v,O,d,P int32
var w,o,x,y,p,e,q,f,r,Q,R,s,z,A,B,h int32
var i,S,T,U,C,b,V,W,D,g,X,j,E,Y,Z,aa int32
var F,ab,ac,G,ad int32
H=m.G0
c=H-16
m.G0=c
I=1
*_u8(a,uint32(c)+15)=uint8(I)
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+15
K=Fn11538(m,J,9136266,c)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K== -1{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[65]))
if t!=0{d=t
goto c
}
k=0
u= *(*int32)(unsafe.Add(a,_consts[66]))
if u==k{d=k
goto c
}
l=u
f:n= *_i32(a,uint32(l)+12)
if n!=0{goto g
}
h:v= *_i32(a,uint32(l)+32)
if v!=0{l=v
goto f
}
d=k
c:if d==0{goto i
}
w= *_i32(a,uint32(d)+16)
if uint32(w)<7{goto d
}
o=d+20
x=9439202
y=int32(*_u8(a,uint32(o)))
if y!=0{goto j
}
B=x
k:h=B
i=0
e:S=Fn37838(m,i)
a=m.M
T=int32(*_u8(a,uint32(h)))
U=Fn37838(m,T)
a=m.M
if S-U!=0{goto d
}
C=0
b=Fn5851(m,o,w,C,2,C)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if b==0{goto d
}
W=int32(*_u8(a,uint32(c)+15))
if W==1{goto l
}
*_i32(a,uint32(l1))=b
ac= *_i32(a,uint32(b)+4)
if ac&64!=0{goto m
}
G=262
n: *_i32(a,uint32(l1)+8)=G
a:m.G0=c+16
return
b:return
o:O= *_i32(a,uint32(n)+104)
d=O
goto c
g:N=int32(*_u8(a,uint32(n)))
if N!=1{goto o
}
goto h
i: *_i32(a,uint32(l1)+8)=6
P= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(l1))=P
goto a
d: *_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(l1))=ad
goto a
j:p=d+21
e=x
q=6
f=y
p:r=int32(*_u8(a,uint32(e)))
if r==0{h=e
i=f
goto e
}
if q==0{h=e
i=f
goto e
}
if f!=r{goto q
}
r:s=1
z=e+s
A=int32(*_u8(a,uint32(p)))
if A!=0{p=p+s
e=z
q=q-s
f=A
goto p
}
B=z
goto k
q:Q=Fn37838(m,f)
a=m.M
R=Fn37838(m,r)
a=m.M
if Q!=R{h=e
i=f
goto e
}
goto r
l:D= *_i32(a,uint32(b)+16)
g=Fn11462(m,(D+35)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
j=D+7
*_i32(a,uint32(g)+16)=j
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
E=g+20
if j!=0{goto s
}
t: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
Y=0
*_u8(a,uint32(j+E))=uint8(Y)
Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{goto a
}
aa= *_i32(a,uint32(b))
F=aa-1
*_i32(a,uint32(b))=F
if F!=0{goto a
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto a
s:base.MemoryCopy(m,E,o,j)
goto t
m:G=6
goto n
}
func Fn5792(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,p,q,g,r,s,h,t,u,v,w,i,j,x int32
var y,z,k,A,B,C,l,e,d,D,E,F,G,H,f,I int32
var n,J,K,L,N,O int32
_,_,_=v,B,G
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=c+ -8
*_i32(a,uint32(b)+32)=c+ -4
p=Fn11538(m,o,9602884,c+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(g)+20)
s= *_i32(a,uint32(r))
h=g-s
t= *_i32(a,uint32(h))
if t==0{goto d
}
i= *_i32(a,uint32(b)+60)
j=i+20
x=Fn38006(m,j,9439340)
a=m.M
if x!=0{l=i
goto c
}
y=Fn10881(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(b)+60)
if y==0{l=k
goto c
}
*_i32(a,uint32(b)+16)=k
A= *(*int32)(unsafe.Add(a,_consts[68]))
B=Fn11991(m,A,0,8574061,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:u= *(*int32)(unsafe.Add(a,_consts[67]))
v=Fn11991(m,u,0,8520894,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
c:e=0
d=Fn11241(m,l+20,9137603,e,e,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==0{goto e
}
f= *_i32(a,uint32(b)+56)
if f==0{goto f
}
*_i32(a,uint32(b)+60)=f
n=f
g:J=int32(*_u16(a,uint32(d)+80))
K=J|16
*_u16(a,uint32(d)+80)=uint16(K)
*_i32(a,uint32(b)+48)=265
L= *_i32(a,uint32(d)+104)
*_i32(a,uint32(b)+40)=L
Fn5789(m,h,n,0,c+-24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,c+-24)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
e:E= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=E
F= *(*int32)(unsafe.Add(a,_consts[68]))
G=Fn11991(m,F,0,8878526,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
f:I= *_i32(a,uint32(b)+60)
n=I
goto g
}
func Fn7009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,b,z,A,h,B,C,D,E,F,c,r,i,s,l,G int32
var d,H,t,I,n,J,K,e,L,N,u,O,P,Q,R,v int32
var j,o,S,f,T,w,U,p,V,W,g,X,Y,Z,k,aa int32
var q,ab,x,ac,ad,ae,af,ag int32
var ah int64
_,_=Q,af
y=m.G0
b=y-16
m.G0=b
z= *_i32(a,uint32(l2)+uint32(_consts[69]))
A= *_i32(a,uint32(l2)+uint32(_consts[70]))
h=Fn6495(m,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h==0{goto f
}
F=m.G0
c=F-32
m.G0=c
*_i32(a,uint32(b)+8)=2
*_i32(a,uint32(c)+28)=0
r=9836296
i=c+28
if h!=0{l=h
goto e
}
s= *_i32(a,uint32(i))
if s!=0{l=s
goto e
}
e=0
c:if e!=0{goto g
}
h:m.G0=c+32
Fn11415(m,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l2))
Z=int32(*_u16(a,uint32(Y)+148))
if Z!=1{goto i
}
ae= *_i32(a,uint32(l2)+uint32(_consts[71]))
af=Fn13301(m,ae,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=b+16
return
a:return
f:C= *_i32(a,uint32(l2))
D=int32(*_u16(a,uint32(C)+148))
if D!=1{goto j
}
Fn11567(m,l2+81960,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
e:G=Fn38005(m,l,r)
a=m.M
d=G+l
H=int32(*_u8(a,uint32(d)))
if H==0{goto k
}
I=Fn37992(m,d,r)
a=m.M
n=I+d
J=int32(*_u8(a,uint32(n)))
if J!=0{goto l
}
*_i32(a,uint32(i))=0
e=d
goto c
k:t=0
*_i32(a,uint32(i))=t
e=t
goto c
l:K=0
*_u8(a,uint32(n))=uint8(K)
*_i32(a,uint32(i))=n+1
e=d
goto c
g:L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=L
u=e
m:Fn6538(m,u,c+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b))
Q=Fn13301(m,P,c+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v=9836296
j=c+28
o= *_i32(a,uint32(j))
if o!=0{goto n
}
g=0
d:if g!=0{u=g
goto m
}
goto h
n:S=Fn38005(m,o,v)
a=m.M
f=S+o
T=int32(*_u8(a,uint32(f)))
if T==0{goto o
}
U=Fn37992(m,f,v)
a=m.M
p=U+f
V=int32(*_u8(a,uint32(p)))
if V!=0{goto p
}
*_i32(a,uint32(j))=0
g=f
goto d
o:w=0
*_i32(a,uint32(j))=w
g=w
goto d
p:W=0
*_u8(a,uint32(p))=uint8(W)
*_i32(a,uint32(j))=p+1
g=f
goto d
i:k= *_i32(a,uint32(b))
aa=int32(*_u8(a,uint32(b)+8))
if aa!=10{goto q
}
q= *_i32(a,uint32(k)+8)
ab= *_i32(a,uint32(k)+12)
x= *_i32(a,uint32(k)+16)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=ab
*_i32(a,uint32(l1))=q
if x&65280!=0{goto r
}
s:Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
q:ah= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=ah
*_i32(a,uint32(l1))=k
goto b
r:ac= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ac+1
goto s
}
func Fn7014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,f,t,g,u,v int32
var w,x,y,z,A,c,B,d,C,h,D,E,F,G,H int32
var e,I,J int64
_=G
i=m.G0
b=i-16
m.G0=b
e= *_i64(a,uint32(l2)+uint32(_consts[70]))
if base.B2i32(2<=e)&base.B2i32(e&1==0)==0{goto d
}
n=Fn13257(m,base.I32_wrap_i64(int64(uint64(e)>>1)))
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=n
p= *_i32(a,uint32(l2)+uint32(_consts[69]))
I= *_i64(a,uint32(l2)+uint32(_consts[70]))
q=Fn6572(m,p,b,I)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto e
}
z= *_i32(a,uint32(l2))
A=int32(*_u16(a,uint32(z)+148))
if A!=1{goto f
}
F= *_i32(a,uint32(l2)+uint32(_consts[71]))
G=Fn13301(m,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
d:j= *_i32(a,uint32(l2))
k=int32(*_u16(a,uint32(j)+148))
if k!=1{goto g
}
Fn11567(m,l2+81960,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
a:return
e:s=int32(*_u8(a,uint32(b)+9))
if s==0{goto c
}
f= *_i32(a,uint32(b))
t= *_i32(a,uint32(f))
g=t-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
u= *_i32(a,uint32(b))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *_i32(a,uint32(l2))
x=int32(*_u16(a,uint32(w)+148))
if x!=1{goto h
}
Fn11567(m,l2+81960,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
f:c= *_i32(a,uint32(b))
B=int32(*_u8(a,uint32(b)+8))
if B!=10{goto i
}
d= *_i32(a,uint32(c)+8)
C= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=C
*_i32(a,uint32(l1))=d
if h&65280!=0{goto j
}
k:Fn13803(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:J= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=J
*_i32(a,uint32(l1))=c
goto b
j:D= *_i32(a,uint32(d))
*_i32(a,uint32(d))=D+1
goto k
}
func Fn7454(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,i,s,t,f,c,u,v,w,j int32
var x,y,z int32
var d,g,e,h,k,A int64
l=m.G0
b=l-48
m.G0=b
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+24
p=Fn11538(m,n,8796769,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
d= *_i64(a,uint32(b)+32)
if 0<=d{goto d
}
e:Fn11511(m,2,8871166,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+48
return
a:return
f:e= *_i64(a,uint32(b)+24)
if e<0{goto c
}
if uint64(e^9223372036854775807)<uint64(d){goto c
}
if d+e<=g{goto g
}
c:Fn11511(m,3,8961243,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:r= *_i32(a,uint32(b)+44)
i= *_i32(a,uint32(r))
g= *_i64(a,uint32(i-8))
if d<=g{goto f
}
goto e
g:if e==0{goto h
}
h=e
i:if 4026531840<=h{goto j
}
k=h
k:f=base.I32_wrap_i64(k)
c=Fn11476(m,f,1,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto b
}
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
v= *_i32(a,uint32(i-16))
w= *_i32(a,uint32(v-12))
A= *_i64(a,uint32(b)+32)
j=c+20
x=m.Gophper.Shm_read(m,w,A,j,f)
a=m.M
if x!=0{goto l
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
y= *_i32(a,uint32(c)+16)
z=0
*_u8(a,uint32(j+y))=uint8(z)
goto b
h:h=g-d
goto i
j:k=4026531840
goto k
l:base.Wasm_trap_unreachable()
for{}
}
func Fn7474(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,j,e,k,l,f,C,n,g,o,h,p,D,E,F int32
var q,G,H,d,r,s,t,u,b,v,c,I,w,J,K,x int32
var y,i,L,z,N int32
A= *_i32(a,uint32(l0)+28)
if A!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
e=j-72
k= *_i32(a,uint32(e))
if k!=0{goto e
}
f:f=0
Fn13876(m,f,9022258,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=f
g:g= *_i32(a,uint32(j-44))
if g!=0{goto h
}
d=n
i:if d==0{goto b
}
r= *_i32(a,uint32(d)+8)
if r==0{goto j
}
s=Fn37997(m,r)
a=m.M
t=0
if t<s{goto k
}
u=t
l:b=u
m:v= *_i32(a,uint32(d)+8)
if 2<=uint32(b){goto n
}
if b!=0{goto o
}
x=28094516
p:y= *_i32(a,uint32(x))
if y==0{goto c
}
i=y
q: *_i32(a,uint32(l1))=i
L= *_i32(a,uint32(i)+4)
if L&64!=0{goto r
}
z=262
s: *_i32(a,uint32(l1)+8)=z
c:return
d:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{return
}
a:return
e:l= *_i32(a,uint32(k))
if l!=0{n=l
goto g
}
goto f
b: *_i32(a,uint32(l1)+8)=6
N= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(l1))=N
return
h:o= *_i32(a,uint32(e))
if o!=0{goto t
}
u:p=0
Fn13876(m,p,9022258,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
v:if uint32(g)<=3{goto w
}
q=h
x:G=Fn7461(m,e,q,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=G
goto i
t:h= *_i32(a,uint32(o))
if h!=0{goto v
}
goto u
w:E=int32(*_u8(a,uint32(g)+uint32(_consts[73])))
F= *_i32(a,uint32(h+E))
q=F
goto x
j:b=0
goto m
k:u=s
goto l
n:c=Fn11476(m,b,1,24)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
w=c+20
if b!=0{goto y
}
z:J=0
*_u8(a,uint32(b+w))=uint8(J)
i=c
goto q
y:base.MemoryCopy(m,w,v,b)
goto z
o:K=int32(*_u8(a,uint32(v)))
x=K<<2+28094608
goto p
r:z=6
goto s
}
func Fn7548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,d,x,e,ab,y,f,ac,ad,g,ae,af,h,ag,ah int64
var ai,b,z,aj,s,ak,t,A,al,B,C,D,am,c,E,an int32
var ao,F,G,ap,H,aq,ar,I,as,J,at,K,L,i,au,N int32
var u,j,av,aw,O,ax,ay,P,az,Q,aA,R,S,k,aB,T int32
var v,l,aC,aD,aE,U,aF,aG,V,aH,W,aI,X,Y,n,aJ int32
var Z,w,o,aK,aa,aL,p,aM,aN int32
_,_,_=ap,aw,aE
q=0
if l1==0{goto b
}
ai=int32(*_u8(a,uint32(l1)+8))
if ai!=7{goto b
}
b= *_i32(a,uint32(l1))
z= *_i32(a,uint32(b)+24)
if z==0{goto a
}
aj=int32(*_u8(a,uint32(b)+8))
if aj&4!=0{goto p
}
D= *_i32(a,uint32(b)+20)
if D==0{goto a
}
am= *_i32(a,uint32(b)+16)
c=am+24
E=D<<5
e=q
q:an=int32(*_u8(a,uint32(c-16)))
if an!=0{goto r
}
y=e
s:F=32
G=E-F
if G!=0{c=c+F
E=G
e=y
goto q
}
a:aw=27997584
g=300
O=0
ax=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if ax&4!=0{goto t
}
Q= *(*int32)(unsafe.Add(a,_consts[75]))
aA= *(*int32)(unsafe.Add(a,_consts[76]))
R= *_i32(a,uint32(Q+(aA|base.I32_wrap_i64(g))<<2))
if R== -1{v=O
goto c
}
S=R
u:k=S+Q
af= *_i64(a,uint32(k)+16)
if af!=g{goto i
}
aB= *_i32(a,uint32(k)+24)
if aB!=0{goto i
}
l=k
j:if l==0{goto k
}
aC= *_i32(a,uint32(l))
p=aC
d:aM=Fn7531(m,p,l1,l2,l3,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto e
}
return aM
b:aE=27997584
h=1
U=0
aF=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if aF&4!=0{goto v
}
W= *(*int32)(unsafe.Add(a,_consts[75]))
aI= *(*int32)(unsafe.Add(a,_consts[76]))
X= *_i32(a,uint32(W+(aI|base.I32_wrap_i64(h))<<2))
if X== -1{w=U
goto f
}
Y=X
w:n=Y+W
ah= *_i64(a,uint32(n)+16)
if ah!=h{goto l
}
aJ= *_i32(a,uint32(n)+24)
if aJ!=0{goto l
}
o=n
m:if o!=0{goto x
}
aa=0
Fn13870(m,1,8857045,aa)
a=m.M
aL=m.ExcPending
if aL!=0{goto e
}
p=aa
goto d
k:Fn13870(m,1,8857045,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto e
}
goto b
g:ap=27997584
f=200
H=0
aq=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if aq&4!=0{goto y
}
J= *(*int32)(unsafe.Add(a,_consts[75]))
at= *(*int32)(unsafe.Add(a,_consts[76]))
K= *_i32(a,uint32(J+(at|base.I32_wrap_i64(f))<<2))
if K== -1{u=H
goto h
}
L=K
z:i=L+J
ad= *_i64(a,uint32(i)+16)
if ad!=f{goto n
}
au= *_i32(a,uint32(i)+24)
if au!=0{goto n
}
j=i
o:if j==0{goto k
}
av= *_i32(a,uint32(j))
p=av
goto d
p:s= *_i32(a,uint32(b)+20)
if z==s{goto a
}
if s==0{goto a
}
ak= *_i32(a,uint32(b)+16)
t=ak+8
A=s<<4
r=q
d=q
A:al=int32(*_u8(a,uint32(t)))
if al!=0{goto B
}
x=d
C:B=16
C=A-B
if C!=0{t=t+B
A=C
r=r+1
d=x
goto A
}
goto a
B:if r!=d{goto g
}
x=d+1
goto C
r:ao= *_i32(a,uint32(c))
if ao!=0{goto g
}
ab= *_i64(a,uint32(c-8))
if ab!=e{goto g
}
y=e+1
goto s
h:j=u
goto o
y:ac=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
if uint64(f)<uint64(ac){goto D
}
E:j=0
goto o
D:ar= *(*int32)(unsafe.Add(a,_consts[75]))
I=ar+base.I32_wrap_i64(f)<<4
as=int32(*_u8(a,uint32(I)+8))
if as!=0{u=I
goto h
}
goto E
F:u=H
goto h
n:N= *_i32(a,uint32(i)+12)
if N!= -1{L=N
goto z
}
goto F
c:l=v
goto j
t:ae=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
if uint64(g)<uint64(ae){goto G
}
H:l=0
goto j
G:ay= *(*int32)(unsafe.Add(a,_consts[75]))
P=ay+base.I32_wrap_i64(g)<<4
az=int32(*_u8(a,uint32(P)+8))
if az!=0{v=P
goto c
}
goto H
I:v=O
goto c
i:T= *_i32(a,uint32(k)+12)
if T!= -1{S=T
goto u
}
goto I
e:return 0
f:o=w
goto m
v:ag=int64(*(*uint32)(unsafe.Add(a,_consts[77])))
if uint64(h)<uint64(ag){goto J
}
K:o=0
goto m
J:aG= *(*int32)(unsafe.Add(a,_consts[75]))
V=aG+base.I32_wrap_i64(h)<<4
aH=int32(*_u8(a,uint32(V)+8))
if aH!=0{w=V
goto f
}
goto K
L:w=U
goto f
l:Z= *_i32(a,uint32(n)+12)
if Z!= -1{Y=Z
goto w
}
goto L
x:aK= *_i32(a,uint32(o))
p=aK
goto d
}
func Fn7899(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,d,e,c int32
var t,f,u,v,w,x,y,z,A int32
var B int64
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+28
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+44
i=Fn11538(m,h,8543686,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
n= *_i32(a,uint32(b)+24)
if n!=24{goto d
}
q= *_i32(a,uint32(b)+28)
if q!=64{goto e
}
d= *_i32(a,uint32(b)+32)
if uint32(d)<=15{goto f
}
e= *_i32(a,uint32(b)+40)
c=Fn11462(m,(d+12)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+16)=d-16
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
u= *_i32(a,uint32(b)+44)
B=int64(*_u32(a,uint32(b)+32))
v= *_i32(a,uint32(b)+36)
w=Fn36891(m,f,u,B,v,e+32,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
z= *_i32(a,uint32(b)+32)
A=0
*_u8(a,uint32(f+z-16))=uint8(A)
b:m.G0=b+48
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11514(m,o,2,8840071,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11514(m,r,3,8839414,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn8021(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,d,w,x,g,h,i,j,k,y,l int32
var z,A,B,e,n,C,D,f,o,E,F,c,G,H,p,I int32
var J,q,K int32
_=I
r=m.G0
b=r-48
m.G0=b
s=1
*_u8(a,uint32(b)+27)=uint8(s)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+20)=b+27
u=Fn11538(m,t,9136227,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
d= *_i32(a,uint32(b)+28)
w=int32(*_u8(a,uint32(d)+8))
switch w-6{case 0:goto d
default:case 2:goto e
}
Fn11508(m,1,34,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+48
return
a:return
c:n=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
D= *_i32(a,uint32(e)+312)
if D==0{goto b
}
f=0
o=0
f:E= *_i32(a,uint32(e)+328)
F= *_i32(a,uint32(E+f))
c= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+32)=c
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto g
}
H= *_i32(a,uint32(c))
*_i32(a,uint32(c))=H+1
p=262
h: *_i32(a,uint32(b)+40)=p
I=Fn13284(m,n,c,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=o+1
K= *_i32(a,uint32(e)+312)
if uint32(q)<uint32(K){f=f+4
o=q
goto f
}
goto b
e:A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+16)
e=B
goto c
d:g= *_i32(a,uint32(d))
h=0
i=int32(*_u8(a,uint32(b)+27))
if i!=0{goto i
}
j=128
j:k=Fn12027(m,g,h,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k!=0{e=k
goto c
}
*_i32(a,uint32(b))=g
if i!=0{goto k
}
l=9844351
l: *_i32(a,uint32(b)+4)=l
Fn10898(m,0,2,8605433,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:j=h
goto j
k:l=9075974
goto l
g:p=6
goto h
}
func Fn8022(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,d,w,x,g,h,i,j,k,y,l int32
var z,A,B,e,n,C,D,f,o,E,c,F,G,p,H,I int32
var q,J int32
_=H
r=m.G0
b=r-48
m.G0=b
s=1
*_u8(a,uint32(b)+27)=uint8(s)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+20)=b+27
u=Fn11538(m,t,9136227,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
d= *_i32(a,uint32(b)+28)
w=int32(*_u8(a,uint32(d)+8))
switch w-6{case 0:goto d
default:case 2:goto e
}
Fn11508(m,1,34,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+48
return
a:return
c:n=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
D= *_i32(a,uint32(e)+316)
if D==0{goto b
}
f=0
o=0
f:E= *_i32(a,uint32(e)+332)
c= *_i32(a,uint32(E+f))
*_i32(a,uint32(b)+32)=c
F=int32(*_u8(a,uint32(c)+4))
if F&64!=0{goto g
}
G= *_i32(a,uint32(c))
*_i32(a,uint32(c))=G+1
p=262
h: *_i32(a,uint32(b)+40)=p
H=Fn13284(m,n,c,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q=o+1
J= *_i32(a,uint32(e)+316)
if uint32(q)<uint32(J){f=f+8
o=q
goto f
}
goto b
e:A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+16)
e=B
goto c
d:g= *_i32(a,uint32(d))
h=0
i=int32(*_u8(a,uint32(b)+27))
if i!=0{goto i
}
j=128
j:k=Fn12027(m,g,h,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k!=0{e=k
goto c
}
*_i32(a,uint32(b))=g
if i!=0{goto k
}
l=9844351
l: *_i32(a,uint32(b)+4)=l
Fn10898(m,0,2,8605433,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:j=h
goto j
k:l=9075974
goto l
g:p=6
goto h
}
func Fn8073(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,c,g,o,h,p,q,r,s,e,i,t,u int32
var v,w,x,y,z,A,B,C,D,j,E,d,F,G,f,H int32
var I,J int32
var K int64
_,_,_,_=p,v,C,I
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
g=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
h=c-32
K=int64(*_u32(a,uint32(h)))
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=K&16842751
p=Fn13301(m,g,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(h)+3))
if r&1!=0{goto e
}
s= *_i32(a,uint32(c-52))
e= *_i32(a,uint32(c-56))
i= *_i32(a,uint32(c-48))
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=e
if i&65280==0{goto b
}
t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
b:u= *_i32(a,uint32(l1))
v=Fn13301(m,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn13540(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn13345(m,x,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=z
B= *_i32(a,uint32(l1))
C=Fn13301(m,B,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j= *_i32(a,uint32(c-4))
E= *(*int32)(unsafe.Add(a,_consts[79]))
if j==E{f=1
goto c
}
d= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=d
F=int32(*_u8(a,uint32(d)+4))
if F&64!=0{f=6
goto c
}
G= *_i32(a,uint32(d))
*_i32(a,uint32(d))=G+1
f=262
c: *_i32(a,uint32(b)+8)=f
H= *_i32(a,uint32(l1))
I=Fn13301(m,H,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f:m.G0=b+16
return
d:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto f
}
a:return
e: *_i32(a,uint32(b)+8)=1
goto b
}
func Fn8114(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,b,g,s,h,t,i,e,f,c,j,u,k,v,l int32
var w,x,y,z,n,A,d,o,B,p,C int32
var D,E int64
q= *_i32(a,uint32(l0)+28)
if q!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
g=b-4128
s= *_i32(a,uint32(g))
if s==0{goto g
}
D= *_i64(a,uint32(b-4144))
i=b-4120
E= *_i64(a,uint32(i))
*_i64(a,uint32(i))=E+1
e=b-4152
f=b-4100
e:c= *_i32(a,uint32(e))
if c!=0{goto h
}
i:l= *_i32(a,uint32(g))
if l!=0{goto j
}
k:y=0
*_u8(a,uint32(f))=uint8(y)
l:if D&4096==0{goto b
}
z=int32(*_u8(a,uint32(f)))
if z!=46{goto b
}
n=int32(*_u8(a,uint32(b-4099)))
if n==0{goto e
}
if n!=46{goto b
}
A=int32(*_u8(a,uint32(b-4098)))
if A==0{goto e
}
b:d= *_i32(a,uint32(e))
if d!=0{goto m
}
n:return
f:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
g:h=0
Fn13876(m,h,9022530,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
h:j= *_i32(a,uint32(c)+4)
if j&64!=0{goto c
}
u= *_i32(a,uint32(c))
k=u-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
if j&128!=0{goto o
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c: *_i32(a,uint32(e))=0
goto i
o:Fn38023(m,c)
a=m.M
goto c
j:w=Fn11240(m,l,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto l
}
goto k
m:o= *_i32(a,uint32(d)+4)
if o&64!=0{goto d
}
B= *_i32(a,uint32(d))
p=B-1
*_i32(a,uint32(d))=p
if p!=0{goto d
}
if o&128!=0{goto p
}
Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d: *_i32(a,uint32(e))=0
goto n
p:Fn38023(m,d)
a=m.M
goto d
}
func Fn8489(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,e,j,aB,aC,aD,aE,aF,aG,b,v,s,aH,aI,w,x int32
var aJ,ac,aK,y,z,aL,ad,A,f,ae,c,n,aM,af,aN,B int32
var C,aO,ag,aP,D,E,aQ,ah,g,ai,aR,aS,F,G,aT,aj int32
var H,I,aU,ak,o,k,l,t,aV,aW,aX,J,K,aY,al,am int32
var L,N,aZ,an,ao,p,u,a0,a1,O,P,a2,ap,a3,Q,R int32
var a4,aq,S,d,q,a5,ar,a6,T,U,a7,as,a8,V,W,a9 int32
var at,h,au,ba,bb,X,Y,bc,av,Z,aa,bd,aw,r int32
var i,be,ab,bf,ax,bg,bh,ay,bi,bj,az,bk int64
_=aF
aA=m.G0
e=aA-32
m.G0=e
j= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e)+16)=e+24
aC=Fn11538(m,aB,8805266,e+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto i
}
if aC== -1{goto a
}
i= *_i64(a,uint32(e)+24)
if 0<=i{goto q
}
r: *_i64(a,uint32(e))=i
aE= *(*int32)(unsafe.Add(a,_consts[80]))
aF=Fn11991(m,aE,0,8961224,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto i
}
a:m.G0=e+32
return
i:return
s:b=j-88
if i==0{goto t
}
f=j-32
ab= *_i64(a,uint32(f))
if ab<i{goto u
}
if uint64(ab)<=uint64(i){goto a
}
k=j-24
if uint64(ab-i)<=uint64(i){goto j
}
u= *_i32(a,uint32(b)+20)
a0=int32(*_u8(a,uint32(b)+8))
if a0&4!=0{goto v
}
if u!=0{goto w
}
*_i32(a,uint32(k))=0
k: *_i64(a,uint32(f))=0
x:d= *_i32(a,uint32(b)+20)
q= *_i32(a,uint32(k))
a5= *_i32(a,uint32(b)+8)
ar=a5&4
if ar!=0{goto y
}
if uint32(d)<=uint32(q){goto b
}
a8= *_i32(a,uint32(b)+16)
V=q
W=a8+q<<5+8
z:a9=int32(*_u8(a,uint32(W)))
if a9!=0{h=V
goto l
}
at=V+1
if d!=at{V=at
W=W+32
goto z
}
b:bj= *_i64(a,uint32(f))
az=bj+1
*_i64(a,uint32(f))=az
bk= *_i64(a,uint32(e)+24)
if az<bk{goto x
}
goto a
q:be=int64(*_u32(a,uint32(j+-64)))
if uint64(i)<uint64(be){goto s
}
goto r
t:v=j-24
s= *_i32(a,uint32(b)+20)
aH=int32(*_u8(a,uint32(b)+8))
if aH&4!=0{goto A
}
if s!=0{goto B
}
*_i32(a,uint32(v))=0
m: *_i64(a,uint32(j-32))=0
goto a
g: *_i32(a,uint32(v))=A
goto m
n:A=s
goto g
B:aK= *_i32(a,uint32(b)+16)
y=0
z=aK+8
C:aL=int32(*_u8(a,uint32(z)))
if aL!=0{A=y
goto g
}
ad=y+1
if s!=ad{y=ad
z=z+32
goto C
}
goto n
D:aI= *_i32(a,uint32(b)+16)
w=0
x=aI+8
E:aJ=int32(*_u8(a,uint32(x)))
if aJ!=0{A=w
goto g
}
ac=w+1
if s!=ac{w=ac
x=x+16
goto E
}
goto n
A:if s!=0{goto D
}
*_i32(a,uint32(v))=0
goto m
u:ae=j-24
F:c= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(ae))
aM= *_i32(a,uint32(b)+8)
af=aM&4
if af!=0{goto G
}
if uint32(c)<=uint32(n){goto c
}
aP= *_i32(a,uint32(b)+16)
D=n
E=aP+n<<5+8
H:aQ=int32(*_u8(a,uint32(E)))
if aQ!=0{g=D
goto o
}
ah=D+1
if c!=ah{D=ah
E=E+32
goto H
}
c:bf= *_i64(a,uint32(f))
ax=bf+1
*_i64(a,uint32(f))=ax
bg= *_i64(a,uint32(e)+24)
if ax<bg{goto F
}
goto a
o:if uint32(c)<=uint32(g){goto c
}
ai=c-1
if af!=0{goto I
}
if g==ai{o=c
goto d
}
aS= *_i32(a,uint32(b)+16)
H=aS+g<<5+40
I=g+1
J:aU=int32(*_u8(a,uint32(H)))
if aU==0{goto K
}
o=I
d: *_i32(a,uint32(ae))=o
goto c
G:if uint32(c)<=uint32(n){goto c
}
aN= *_i32(a,uint32(b)+16)
B=n
C=aN+n<<4+8
L:aO=int32(*_u8(a,uint32(C)))
if aO!=0{g=B
goto o
}
ag=B+1
if c!=ag{B=ag
C=C+16
goto L
}
goto c
M:F=aR+g<<4+24
G=g+1
N:aT=int32(*_u8(a,uint32(F)))
if aT==0{goto O
}
o=G
goto d
I:if g==ai{o=c
goto d
}
aR= *_i32(a,uint32(b)+16)
goto M
O:aj=G+1
if aj!=c{F=F+16
G=aj
goto N
}
o=c
goto d
K:ak=I+1
if ak!=c{H=H+32
I=ak
goto J
}
o=c
goto d
j:l= *_i32(a,uint32(k))
t= *_i32(a,uint32(b)+20)
if uint32(l)<uint32(t){goto P
}
Q:bh= *_i64(a,uint32(f))
ay=bh-1
*_i64(a,uint32(f))=ay
bi= *_i64(a,uint32(e)+24)
if bi<ay{goto j
}
goto a
P:aV=int32(*_u8(a,uint32(b)+8))
if aV&4!=0{goto R
}
if l==0{p=t
goto e
}
aX= *_i32(a,uint32(b)+16)
L=aX+l<<5-24
N=1-l
S:aZ=int32(*_u8(a,uint32(L)))
if aZ==0{goto T
}
p=0-N
e: *_i32(a,uint32(k))=p
goto Q
U:J=aW+l<<4-8
K=1-l
V:aY=int32(*_u8(a,uint32(J)))
if aY==0{goto W
}
p=0-K
goto e
R:if l==0{p=t
goto e
}
aW= *_i32(a,uint32(b)+16)
goto U
W:al=1
am=K+al
if am!=al{J=J-16
K=am
goto V
}
p=t
goto e
T:an=1
ao=N+an
if ao!=an{L=L-32
N=ao
goto S
}
p=t
goto e
h: *_i32(a,uint32(k))=S
goto k
p:S=u
goto h
w:a3= *_i32(a,uint32(b)+16)
Q=0
R=a3+8
X:a4=int32(*_u8(a,uint32(R)))
if a4!=0{S=Q
goto h
}
aq=Q+1
if u!=aq{Q=aq
R=R+32
goto X
}
goto p
Y:a1= *_i32(a,uint32(b)+16)
O=0
P=a1+8
Z:a2=int32(*_u8(a,uint32(P)))
if a2!=0{S=O
goto h
}
ap=O+1
if u!=ap{O=ap
P=P+16
goto Z
}
goto p
v:if u!=0{goto Y
}
*_i32(a,uint32(k))=0
goto k
l:if uint32(d)<=uint32(h){goto b
}
au=d-1
if ar!=0{goto aa
}
if h==au{r=d
goto f
}
bb= *_i32(a,uint32(b)+16)
Z=bb+h<<5+40
aa=h+1
ab:bd=int32(*_u8(a,uint32(Z)))
if bd==0{goto ac
}
r=aa
f: *_i32(a,uint32(k))=r
goto b
y:if uint32(d)<=uint32(q){goto b
}
a6= *_i32(a,uint32(b)+16)
T=q
U=a6+q<<4+8
ad:a7=int32(*_u8(a,uint32(U)))
if a7!=0{h=T
goto l
}
as=T+1
if d!=as{T=as
U=U+16
goto ad
}
goto b
ae:X=ba+h<<4+24
Y=h+1
af:bc=int32(*_u8(a,uint32(X)))
if bc==0{goto ag
}
r=Y
goto f
aa:if h==au{r=d
goto f
}
ba= *_i32(a,uint32(b)+16)
goto ae
ag:av=Y+1
if av!=d{X=X+16
Y=av
goto af
}
r=d
goto f
ac:aw=aa+1
if aw!=d{Z=Z+32
aa=aw
goto ab
}
r=d
goto f
}
func Fn8504(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,n,av,aw,t,ax,b,f,o,ay,az,x,y,aA,V,aB int32
var z,A,aC,W,B,X,p,q,g,aD,Y,aE,C,D,aF,Z int32
var aG,E,F,aH,aa,u,ab,h,G,aI,ac,aJ,d,aK,ad,aL int32
var aM,v,aN,aO,ae,aP,aQ,aR,af,aS,ag,c,i,aT,ah,aU int32
var H,I,aV,ai,aW,J,K,aX,aj,e,ak,aY,aZ,L,N,a0 int32
var al,O,P,a1,am,j,r,s,k,a2,an,a3,Q,R,a4,ao int32
var a5,S,T,a6,ap,w,aq,l,U,a7,ar int32
var as,at int64
au=m.G0
n=au-16
m.G0=n
av= *_i32(a,uint32(l0)+28)
if av!=0{goto o
}
t= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(t+-64))
if ax==0{goto p
}
as= *_i64(a,uint32(t-16))
b=t-88
f=t-24
o= *_i32(a,uint32(b)+20)
ay=int32(*_u8(a,uint32(b)+8))
if ay&4!=0{goto q
}
if o!=0{goto r
}
*_i32(a,uint32(f))=0
i:X=base.I32_wrap_i64(as)
p=0
q= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
aD= *_i32(a,uint32(b)+8)
Y=aD&4
if Y!=0{goto s
}
if uint32(q)<=uint32(g){h=p
goto a
}
aG= *_i32(a,uint32(b)+16)
E=g
F=aG+g<<5+8
t:aH=int32(*_u8(a,uint32(F)))
if aH!=0{u=E
goto j
}
aa=E+1
if q!=aa{E=aa
F=F+32
goto t
}
h=p
a:G=h
u:if G==0{goto f
}
aI= *(*int32)(unsafe.Add(a,_consts[6]))
if aI!=0{goto f
}
ac=G
v:aJ= *_i32(a,uint32(ac))
d= *_i32(a,uint32(aJ))
aK= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aK+1
ad= *_i32(a,uint32(d)+16)
aL= *_i32(a,uint32(ad)+284)
aM= *_i32(a,uint32(aL)+4)
v=0
Fn12023(m,aM,d,ad,n,v,v,v,v)
a=m.M
aN=m.ExcPending
if aN!=0{goto e
}
aO= *_i32(a,uint32(d))
ae=aO-1
*_i32(a,uint32(d))=ae
if ae==0{goto w
}
aQ= *_i32(a,uint32(d)+4)
if aQ&-1008!=0{goto k
}
Fn13207(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto e
}
k:af=int32(*_u8(a,uint32(n)+8))
if af==0{goto x
}
Fn13803(m,n)
a=m.M
aS=m.ExcPending
if aS!=0{goto e
}
at=base.I64_extend_i32_u(base.B2i32(af==3))
y:if at!=as&1{goto z
}
c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(f))
aT= *_i32(a,uint32(b)+8)
ah=aT&4
if ah!=0{goto A
}
if uint32(c)<=uint32(i){goto b
}
aW= *_i32(a,uint32(b)+16)
J=i
K=aW+i<<5+8
B:aX=int32(*_u8(a,uint32(K)))
if aX!=0{e=J
goto l
}
aj=J+1
if c!=aj{J=aj
K=K+32
goto B
}
b:r=0
s= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(f))
a2= *_i32(a,uint32(b)+8)
an=a2&4
if an!=0{goto C
}
if uint32(s)<=uint32(k){l=r
goto c
}
a5= *_i32(a,uint32(b)+16)
S=k
T=a5+k<<5+8
D:a6=int32(*_u8(a,uint32(T)))
if a6!=0{w=S
goto m
}
ap=S+1
if s!=ap{S=ap
T=T+32
goto D
}
l=r
c:U=l
E:if U==0{goto f
}
a7= *(*int32)(unsafe.Add(a,_consts[6]))
if a7==0{ac=U
goto v
}
f:if X&1!=0{goto F
}
ar=2
G: *_i32(a,uint32(l1)+8)=ar
g:m.G0=n+16
return
o:Fn11501(m)
a=m.M
aw=m.ExcPending
if aw==0{goto g
}
e:return
p: *_i32(a,uint32(l1)+8)=2
goto g
h: *_i32(a,uint32(f))=B
goto i
n:B=o
goto h
r:aB= *_i32(a,uint32(b)+16)
z=0
A=aB+8
H:aC=int32(*_u8(a,uint32(A)))
if aC!=0{B=z
goto h
}
W=z+1
if o!=W{z=W
A=A+32
goto H
}
goto n
I:az= *_i32(a,uint32(b)+16)
x=0
y=az+8
J:aA=int32(*_u8(a,uint32(y)))
if aA!=0{B=x
goto h
}
V=x+1
if o!=V{x=V
y=y+16
goto J
}
goto n
q:if o!=0{goto I
}
*_i32(a,uint32(f))=0
goto i
j:if uint32(q)<=uint32(u){h=p
goto a
}
ab= *_i32(a,uint32(b)+16)
if Y!=0{goto K
}
h=ab+u<<5
goto a
s:if uint32(q)<=uint32(g){h=p
goto a
}
aE= *_i32(a,uint32(b)+16)
C=g
D=aE+g<<4+8
L:aF=int32(*_u8(a,uint32(D)))
if aF!=0{u=C
goto j
}
Z=C+1
if q!=Z{C=Z
D=D+16
goto L
}
h=p
goto a
K:G=ab+u<<4
goto u
w:Fn13596(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto e
}
goto k
x:at=0
goto y
z:if X&1!=0{goto M
}
ag=3
N: *_i32(a,uint32(l1)+8)=ag
goto g
M:ag=2
goto N
l:if uint32(c)<=uint32(e){goto b
}
ak=c-1
if ah!=0{goto O
}
if e==ak{j=c
goto d
}
aZ= *_i32(a,uint32(b)+16)
O=aZ+e<<5+40
P=e+1
P:a1=int32(*_u8(a,uint32(O)))
if a1==0{goto Q
}
j=P
d: *_i32(a,uint32(f))=j
goto b
A:if uint32(c)<=uint32(i){goto b
}
aU= *_i32(a,uint32(b)+16)
H=i
I=aU+i<<4+8
R:aV=int32(*_u8(a,uint32(I)))
if aV!=0{e=H
goto l
}
ai=H+1
if c!=ai{H=ai
I=I+16
goto R
}
goto b
S:L=aY+e<<4+24
N=e+1
T:a0=int32(*_u8(a,uint32(L)))
if a0==0{goto U
}
j=N
goto d
O:if e==ak{j=c
goto d
}
aY= *_i32(a,uint32(b)+16)
goto S
U:al=N+1
if al!=c{L=L+16
N=al
goto T
}
j=c
goto d
Q:am=P+1
if am!=c{O=O+32
P=am
goto P
}
j=c
goto d
m:if uint32(s)<=uint32(w){l=r
goto c
}
aq= *_i32(a,uint32(b)+16)
if an!=0{goto V
}
l=aq+w<<5
goto c
C:if uint32(s)<=uint32(k){l=r
goto c
}
a3= *_i32(a,uint32(b)+16)
Q=k
R=a3+k<<4+8
W:a4=int32(*_u8(a,uint32(R)))
if a4!=0{w=Q
goto m
}
ao=Q+1
if s!=ao{Q=ao
R=R+16
goto W
}
l=r
goto c
V:U=aq+w<<4
goto E
F:ar=3
goto G
}
func Fn8836(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,j,z,k,l,A,B,d,C,D,E,F,n,o int32
var p,q,e,c,G,r,H,I,f,g,h,i,J,K,L,s int32
var N,O,P,t,Q,R,S,u,T int32
var v,U,w,V int64
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
if y!=2{goto f
}
l=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==9{goto g
}
h:n=1
o= *(*int32)(unsafe.Add(a,_consts[6]))
if o!=0{goto i
}
p=9
j:if o!=0{goto k
}
q=14
l:f=n
g=p
h=l
i=q
c:Fn11503(m,g,f,0,i,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+16
return
d:if w<0{goto m
}
Fn11185(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=0
N=Fn11214(m,c,10,s,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto n
}
V= *_i64(a,uint32(b)+8)
R=Fn11227(m,c,V)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto o
}
u=3
p: *_i32(a,uint32(l1)+8)=u
Fn11188(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
q:U= *_i64(a,uint32(b)+8)
w=U
goto d
f:j=2
Fn11502(m,j,j)
a=m.M
z=m.ExcPending
if z==0{k=0
f=k
g=1
h=0
i=k
goto c
}
a:return
e:e=l0- -64
c= *_i32(a,uint32(d)+20)
G=int32(*_u8(a,uint32(l0)+72))
if G==4{goto r
}
r=2
H=Fn11526(m,e,b+8,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto q
}
f=r
g=9
h=e
i=0
goto c
g:B= *(*int32)(unsafe.Add(a,_consts[81]))
d= *_i32(a,uint32(l))
C= *_i32(a,uint32(d)+16)
if B==C{goto e
}
D= *(*int32)(unsafe.Add(a,_consts[82]))
E= *_i32(a,uint32(d)+16)
if D==E{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto h
i:p=n
goto j
k:q=0
goto l
r:v= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=v
w=v
goto d
m:Fn11511(m,2,9434711,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
n:Fn11188(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=0
Fn10898(m,t,2,9600659,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:u=2
goto p
}
func Fn9136(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,cH,cI,cC,c6,cJ,b8,cK,c7,c8,c9,da,b,cL,f,h int32
var aq,cD,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,b9,i,j,ca,k,cb,l,n,o,p int32
var q,r,s,t,u,v,aL,w,x,cc,y,cd,z,ce,A,B int32
var C,D,E,F,G,H,I,J,K,aM,cf,cM,aN,aO,cg,aP int32
var aQ,ch,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,d int32
var ci,a4,cj,a5,ck,a6,cl,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,cm,cE,cN,cO,cP,cQ,cR,cS,db,cT,cU,cV,cW,cX,dc int32
var dd,de,df,dg,c,cY,g,L,bh,cF,bi,bj,bk,bl,bm,bn int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,cn,N int32
var O,co,P,cp,Q,R,S,T,U,V,W,X,Y,Z,bC,aa int32
var ab,cq,ac,cr,ad,cs,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,bD,ct,cZ,bE,bF,cu,bG,bH,cv,bI,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,bU,e,cw,bV,cx,bW,cy,bX,cz,bY int32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,cA,cG,c0,c1,c2,c3,c4 int32
var c5,dh,di,cB,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA int32
ap=l1+24
cH= *_i32(a,uint32(l1))
cI=63
cC=cH&cI
c6=128
*_u8(a,uint32(ap+cC))=uint8(c6)
cJ=cC+1
b8=cC^cI
if 7<uint32(b8){cT=b8
cU=cH
cV=cJ
}else{if b8!=0{base.MemoryFill(m,ap+cJ,int32(0),b8)
}else{}
cK=64
c7= *_i32(a,uint32(l1)+20)
c8= *_i32(a,uint32(l1)+16)
c9= *_i32(a,uint32(l1)+12)
da= *_i32(a,uint32(l1)+8)
b=ap
cL=cK
f=c9
h=c8
aq=c7
cD=da
for{ar= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+88)=ar
as=4
at= *_i32(a,uint32(b+as))
*_i32(a,uint32(l1)+92)=at
au= *_i32(a,uint32(b+8))
*_i32(a,uint32(l1)+96)=au
av=12
aw= *_i32(a,uint32(b+av))
*_i32(a,uint32(l1)+100)=aw
ax=16
ay= *_i32(a,uint32(b+ax))
*_i32(a,uint32(l1)+104)=ay
az=20
aA= *_i32(a,uint32(b+az))
*_i32(a,uint32(l1)+108)=aA
aB= *_i32(a,uint32(b+24))
*_i32(a,uint32(l1)+112)=aB
aC= *_i32(a,uint32(b+28))
*_i32(a,uint32(l1)+116)=aC
aD= *_i32(a,uint32(b+32))
*_i32(a,uint32(l1)+120)=aD
aE= *_i32(a,uint32(b+36))
*_i32(a,uint32(l1)+124)=aE
aF= *_i32(a,uint32(b+40))
*_i32(a,uint32(l1)+128)=aF
aG= *_i32(a,uint32(b+44))
*_i32(a,uint32(l1)+132)=aG
aH= *_i32(a,uint32(b+48))
*_i32(a,uint32(l1)+136)=aH
aI= *_i32(a,uint32(b+52))
*_i32(a,uint32(l1)+140)=aI
aJ= *_i32(a,uint32(b+56))
*_i32(a,uint32(l1)+144)=aJ
aK= *_i32(a,uint32(b+60))
*_i32(a,uint32(l1)+148)=aK
b9=7
i=base.I32_rotl(ar+(cD+(f&(h^aq)^aq))-680876936,b9)+f
j=base.I32_rotl(aq+at+(i&(f^h)^h)-389564586,av)+i
ca=17
k=base.I32_rotl(h+au+(j&(i^f)^f)+606105819,ca)+j
cb=22
l=base.I32_rotl(f+aw+(k&(i^j)^i)-1044525330,cb)+k
n=base.I32_rotl(i+ay+(l&(j^k)^j)-176418897,b9)+l
o=base.I32_rotl(j+aA+(n&(l^k)^k)+1200080426,av)+n
p=base.I32_rotl(aB+k+(o&(l^n)^l)-1473231341,ca)+o
q=base.I32_rotl(l+aC+(p&(n^o)^n)-45705983,cb)+p
r=base.I32_rotl(n+aD+(q&(o^p)^o)+1770035416,b9)+q
s=base.I32_rotl(o+aE+(r&(q^p)^p)-1958414417,av)+r
t=base.I32_rotl(aF+p+(s&(q^r)^q)-42063,ca)+s
u=base.I32_rotl(q+aG+(t&(r^s)^r)-1990404162,cb)+t
v=base.I32_rotl(r+aH+(u&(s^t)^s)+1804603682,b9)+u
aL=base.I32_rotl(s+aI+(v&(u^t)^t)-40341101,av)+v
w=base.I32_rotl(aJ+t+(aL&(u^v)^u)-1502002290,ca)+aL
x=base.I32_rotl(u+aK+(w&(v^aL)^v)+1236535329,cb)+w
cc=5
y=base.I32_rotl(v+at+((x^w)&aL^w)-165796510,cc)+x
cd=9
z=base.I32_rotl(aL+aB+((y^x)&w^x)-1069501632,cd)+y
ce=14
A=base.I32_rotl(aG+w+((z^y)&x^y)+643717713,ce)+z
B=base.I32_rotl(x+ar+((z^A)&y^z)-373897302,az)+A
C=base.I32_rotl(y+aA+((B^A)&z^A)-701558691,cc)+B
D=base.I32_rotl(z+aF+((C^B)&A^B)+38016083,cd)+C
E=base.I32_rotl(aK+A+((D^C)&B^C)-660478335,ce)+D
F=base.I32_rotl(B+ay+((D^E)&C^D)-405537848,az)+E
G=base.I32_rotl(C+aE+((F^E)&D^E)+568446438,cc)+F
H=base.I32_rotl(D+aJ+((G^F)&E^F)-1019803690,cd)+G
I=base.I32_rotl(aw+E+((H^G)&F^G)-187363961,ce)+H
J=base.I32_rotl(F+aD+((H^I)&G^H)+1163531501,az)+I
K=base.I32_rotl(G+aI+((J^I)&H^I)-1444681467,cc)+J
aM=base.I32_rotl(H+au+((K^J)&I^J)-51403784,cd)+K
cf=base.I32_rotl(aC+I+((aM^K)&J^K)+1735328473,ce)+aM
cM=aM^cf
aN=base.I32_rotl(J+aH+(K&cM^aM)-1926607734,az)+cf
aO=base.I32_rotl(K+aA+(cM^aN)-378558,as)+aN
cg=11
aP=base.I32_rotl(aM+aD+(aN^cf^aO)-2022574463,cg)+aO
aQ=base.I32_rotl(aG+cf+(aO^aN^aP)+1839030562,ax)+aP
ch=23
aR=base.I32_rotl(aN+aJ+(aO^aP^aQ)-35309556,ch)+aQ
aS=base.I32_rotl(aO+at+(aR^(aP^aQ))-1530992060,as)+aR
aT=base.I32_rotl(aP+ay+(aR^aQ^aS)+1272893353,cg)+aS
aU=base.I32_rotl(aC+aQ+(aS^aR^aT)-155497632,ax)+aT
aV=base.I32_rotl(aR+aF+(aS^aT^aU)-1094730640,ch)+aU
aW=base.I32_rotl(aS+aI+(aV^(aT^aU))+681279174,as)+aV
aX=base.I32_rotl(aT+ar+(aV^aU^aW)-358537222,cg)+aW
aY=base.I32_rotl(aw+aU+(aW^aV^aX)-722521979,ax)+aX
aZ=base.I32_rotl(aV+aB+(aW^aX^aY)+76029189,ch)+aY
a0=base.I32_rotl(aW+aE+(aZ^(aX^aY))-640364487,as)+aZ
a1=base.I32_rotl(aX+aH+(aZ^aY^a0)-421815835,cg)+a0
a2=base.I32_rotl(aK+aY+(a0^aZ^a1)+530742520,ax)+a1
a3=base.I32_rotl(aZ+au+(a0^a1^a2)-995338651,ch)+a2
d= -1
ci=6
a4=base.I32_rotl(a0+ar+(a3|(a1^d)^a2)-198630844,ci)+a3
cj=10
a5=base.I32_rotl(a1+aC+(a4|(a2^d)^a3)+1126891415,cj)+a4
ck=15
a6=base.I32_rotl(aJ+a2+(a5|(a3^d)^a4)-1416354905,ck)+a5
cl=21
a7=base.I32_rotl(a3+aA+(a6|(a4^d)^a5)-57434055,cl)+a6
a8=base.I32_rotl(a4+aH+(a7|(a5^d)^a6)+1700485571,ci)+a7
a9=base.I32_rotl(a5+aw+(a8|(a6^d)^a7)-1894986606,cj)+a8
ba=base.I32_rotl(aF+a6+(a9|(a7^d)^a8)-1051523,ck)+a9
bb=base.I32_rotl(a7+at+(ba|(a8^d)^a9)-2054922799,cl)+ba
bc=base.I32_rotl(a8+aD+(bb|(a9^d)^ba)+1873313359,ci)+bb
bd=base.I32_rotl(a9+aK+(bc|(ba^d)^bb)-30611744,cj)+bc
be=base.I32_rotl(aB+ba+(bd|(bb^d)^bc)-1560198380,ck)+bd
bf=base.I32_rotl(bb+aI+(be|(bc^d)^bd)+1309151649,cl)+be
bg=base.I32_rotl(bc+ay+(bf|(bd^d)^be)-145523070,ci)+bf
cm=base.I32_rotl(bd+aG+(bg|(be^d)^bf)-1120210379,cj)+bg
cE=base.I32_rotl(au+be+(cm|(bf^d)^bg)+718787259,ck)+cm
cN=f+cE+base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551,cl)
cO=cE+h
cP=cm+aq
cQ=bg+cD
cR= -64
cS=cL+cR
if cS!=0{b=b-cR
cL=cS
f=cN
h=cO
aq=cP
cD=cQ
continue
}
break
break
}
*_i32(a,uint32(l1)+20)=cP
*_i32(a,uint32(l1)+16)=cO
*_i32(a,uint32(l1)+12)=cN
*_i32(a,uint32(l1)+8)=cQ
db= *_i32(a,uint32(l1))
cT=cK
cU=db
cV=0
}
cW=cT-8
if cW!=0{base.MemoryFill(m,ap+cV,int32(0),cW)
}else{}
cX=cU<<3
*_i32(a,uint32(l1)+80)=cX
*_i32(a,uint32(l1))=cX
dc= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+84)=dc
dd= *_i32(a,uint32(l1)+20)
de= *_i32(a,uint32(l1)+16)
df= *_i32(a,uint32(l1)+12)
dg= *_i32(a,uint32(l1)+8)
c=ap
cY=64
g=df
L=de
bh=dd
cF=dg
for{bi= *_i32(a,uint32(c))
*_i32(a,uint32(l1)+88)=bi
bj=4
bk= *_i32(a,uint32(c+bj))
*_i32(a,uint32(l1)+92)=bk
bl= *_i32(a,uint32(c+8))
*_i32(a,uint32(l1)+96)=bl
bm=12
bn= *_i32(a,uint32(c+bm))
*_i32(a,uint32(l1)+100)=bn
bo=16
bp= *_i32(a,uint32(c+bo))
*_i32(a,uint32(l1)+104)=bp
bq=20
br= *_i32(a,uint32(c+bq))
*_i32(a,uint32(l1)+108)=br
bs= *_i32(a,uint32(c+24))
*_i32(a,uint32(l1)+112)=bs
bt= *_i32(a,uint32(c+28))
*_i32(a,uint32(l1)+116)=bt
bu= *_i32(a,uint32(c+32))
*_i32(a,uint32(l1)+120)=bu
bv= *_i32(a,uint32(c+36))
*_i32(a,uint32(l1)+124)=bv
bw= *_i32(a,uint32(c+40))
*_i32(a,uint32(l1)+128)=bw
bx= *_i32(a,uint32(c+44))
*_i32(a,uint32(l1)+132)=bx
by= *_i32(a,uint32(c+48))
*_i32(a,uint32(l1)+136)=by
bz= *_i32(a,uint32(c+52))
*_i32(a,uint32(l1)+140)=bz
bA= *_i32(a,uint32(c+56))
*_i32(a,uint32(l1)+144)=bA
bB= *_i32(a,uint32(c+60))
*_i32(a,uint32(l1)+148)=bB
cn=7
N=base.I32_rotl(bi+(cF+(g&(L^bh)^bh))-680876936,cn)+g
O=base.I32_rotl(bh+bk+(N&(g^L)^L)-389564586,bm)+N
co=17
P=base.I32_rotl(L+bl+(O&(N^g)^g)+606105819,co)+O
cp=22
Q=base.I32_rotl(g+bn+(P&(N^O)^N)-1044525330,cp)+P
R=base.I32_rotl(N+bp+(Q&(O^P)^O)-176418897,cn)+Q
S=base.I32_rotl(O+br+(R&(Q^P)^P)+1200080426,bm)+R
T=base.I32_rotl(bs+P+(S&(Q^R)^Q)-1473231341,co)+S
U=base.I32_rotl(Q+bt+(T&(R^S)^R)-45705983,cp)+T
V=base.I32_rotl(R+bu+(U&(S^T)^S)+1770035416,cn)+U
W=base.I32_rotl(S+bv+(V&(U^T)^T)-1958414417,bm)+V
X=base.I32_rotl(bw+T+(W&(U^V)^U)-42063,co)+W
Y=base.I32_rotl(U+bx+(X&(V^W)^V)-1990404162,cp)+X
Z=base.I32_rotl(V+by+(Y&(W^X)^W)+1804603682,cn)+Y
bC=base.I32_rotl(W+bz+(Z&(Y^X)^X)-40341101,bm)+Z
aa=base.I32_rotl(bA+X+(bC&(Y^Z)^Y)-1502002290,co)+bC
ab=base.I32_rotl(Y+bB+(aa&(Z^bC)^Z)+1236535329,cp)+aa
cq=5
ac=base.I32_rotl(Z+bk+((ab^aa)&bC^aa)-165796510,cq)+ab
cr=9
ad=base.I32_rotl(bC+bs+((ac^ab)&aa^ab)-1069501632,cr)+ac
cs=14
ae=base.I32_rotl(bx+aa+((ad^ac)&ab^ac)+643717713,cs)+ad
af=base.I32_rotl(ab+bi+((ad^ae)&ac^ad)-373897302,bq)+ae
ag=base.I32_rotl(ac+br+((af^ae)&ad^ae)-701558691,cq)+af
ah=base.I32_rotl(ad+bw+((ag^af)&ae^af)+38016083,cr)+ag
ai=base.I32_rotl(bB+ae+((ah^ag)&af^ag)-660478335,cs)+ah
aj=base.I32_rotl(af+bp+((ah^ai)&ag^ah)-405537848,bq)+ai
ak=base.I32_rotl(ag+bv+((aj^ai)&ah^ai)+568446438,cq)+aj
al=base.I32_rotl(ah+bA+((ak^aj)&ai^aj)-1019803690,cr)+ak
am=base.I32_rotl(bn+ai+((al^ak)&aj^ak)-187363961,cs)+al
an=base.I32_rotl(aj+bu+((al^am)&ak^al)+1163531501,bq)+am
ao=base.I32_rotl(ak+bz+((an^am)&al^am)-1444681467,cq)+an
bD=base.I32_rotl(al+bl+((ao^an)&am^an)-51403784,cr)+ao
ct=base.I32_rotl(bt+am+((bD^ao)&an^ao)+1735328473,cs)+bD
cZ=bD^ct
bE=base.I32_rotl(an+by+(ao&cZ^bD)-1926607734,bq)+ct
bF=base.I32_rotl(ao+br+(cZ^bE)-378558,bj)+bE
cu=11
bG=base.I32_rotl(bD+bu+(bE^ct^bF)-2022574463,cu)+bF
bH=base.I32_rotl(bx+ct+(bF^bE^bG)+1839030562,bo)+bG
cv=23
bI=base.I32_rotl(bE+bA+(bF^bG^bH)-35309556,cv)+bH
bJ=base.I32_rotl(bF+bk+(bI^(bG^bH))-1530992060,bj)+bI
bK=base.I32_rotl(bG+bp+(bI^bH^bJ)+1272893353,cu)+bJ
bL=base.I32_rotl(bt+bH+(bJ^bI^bK)-155497632,bo)+bK
bM=base.I32_rotl(bI+bw+(bJ^bK^bL)-1094730640,cv)+bL
bN=base.I32_rotl(bJ+bz+(bM^(bK^bL))+681279174,bj)+bM
bO=base.I32_rotl(bK+bi+(bM^bL^bN)-358537222,cu)+bN
bP=base.I32_rotl(bn+bL+(bN^bM^bO)-722521979,bo)+bO
bQ=base.I32_rotl(bM+bs+(bN^bO^bP)+76029189,cv)+bP
bR=base.I32_rotl(bN+bv+(bQ^(bO^bP))-640364487,bj)+bQ
bS=base.I32_rotl(bO+by+(bQ^bP^bR)-421815835,cu)+bR
bT=base.I32_rotl(bB+bP+(bR^bQ^bS)+530742520,bo)+bS
bU=base.I32_rotl(bQ+bl+(bR^bS^bT)-995338651,cv)+bT
e= -1
cw=6
bV=base.I32_rotl(bR+bi+(bU|(bS^e)^bT)-198630844,cw)+bU
cx=10
bW=base.I32_rotl(bS+bt+(bV|(bT^e)^bU)+1126891415,cx)+bV
cy=15
bX=base.I32_rotl(bA+bT+(bW|(bU^e)^bV)-1416354905,cy)+bW
cz=21
bY=base.I32_rotl(bU+br+(bX|(bV^e)^bW)-57434055,cz)+bX
bZ=base.I32_rotl(bV+by+(bY|(bW^e)^bX)+1700485571,cw)+bY
b0=base.I32_rotl(bW+bn+(bZ|(bX^e)^bY)-1894986606,cx)+bZ
b1=base.I32_rotl(bw+bX+(b0|(bY^e)^bZ)-1051523,cy)+b0
b2=base.I32_rotl(bY+bk+(b1|(bZ^e)^b0)-2054922799,cz)+b1
b3=base.I32_rotl(bZ+bu+(b2|(b0^e)^b1)+1873313359,cw)+b2
b4=base.I32_rotl(b0+bB+(b3|(b1^e)^b2)-30611744,cx)+b3
b5=base.I32_rotl(bs+b1+(b4|(b2^e)^b3)-1560198380,cy)+b4
b6=base.I32_rotl(b2+bz+(b5|(b3^e)^b4)+1309151649,cz)+b5
b7=base.I32_rotl(b3+bp+(b6|(b4^e)^b5)-145523070,cw)+b6
cA=base.I32_rotl(b4+bx+(b7|(b5^e)^b6)-1120210379,cx)+b7
cG=base.I32_rotl(bl+b5+(cA|(b6^e)^b7)+718787259,cy)+cA
c0=g+cG+base.I32_rotl(b6+bv+(cG|(b7^e)^cA)-343485551,cz)
c1=cG+L
c2=cA+bh
c3=b7+cF
c4= -64
c5=cY+c4
if c5!=0{c=c-c4
cY=c5
g=c0
L=c1
bh=c2
cF=c3
continue
}
break
break
}
*_i32(a,uint32(l1)+20)=c2
*_i32(a,uint32(l1)+16)=c1
*_i32(a,uint32(l1)+12)=c0
*_i32(a,uint32(l1)+8)=c3
dh= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0))=uint8(dh)
di= *_i32(a,uint32(l1)+8)
cB=8
dj=int32(uint32(di)>>(uint(cB)%32))
*_u8(a,uint32(l0)+1)=uint8(dj)
dk=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+2)=uint8(dk)
dl=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+3)=uint8(dl)
dm= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+4)=uint8(dm)
dn= *_i32(a,uint32(l1)+12)
do=int32(uint32(dn)>>(uint(cB)%32))
*_u8(a,uint32(l0)+5)=uint8(do)
dp=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+6)=uint8(dp)
dq=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+7)=uint8(dq)
dr= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+8)=uint8(dr)
ds= *_i32(a,uint32(l1)+16)
dt=int32(uint32(ds)>>(uint(cB)%32))
*_u8(a,uint32(l0)+9)=uint8(dt)
du=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+10)=uint8(du)
dv=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+11)=uint8(dv)
dw= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+12)=uint8(dw)
dx= *_i32(a,uint32(l1)+20)
dy=int32(uint32(dx)>>(uint(cB)%32))
*_u8(a,uint32(l0)+13)=uint8(dy)
dz=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+14)=uint8(dz)
dA=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+15)=uint8(dA)
base.MemoryFill(m,l1,int32(0),int32(152))
return
}
func Fn9233(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,B,k,C,l,n,D,E,c,F,G,H,I,o,p int32
var q,r,d,e,J,s,K,L,f,g,h,i,N,t,O,u int32
var P,Q,R,S,v,T int32
var w,U,j,x,y,z int64
A=m.G0
b=A-16
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B!=2{goto e
}
n=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==9{goto f
}
g:o=1
p= *(*int32)(unsafe.Add(a,_consts[6]))
if p!=0{goto h
}
q=9
i:if p!=0{goto j
}
r=14
k:f=o
g=q
h=n
i=r
b:Fn11503(m,g,f,0,i,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l:m.G0=b+16
return
c:x=4026531840
if x<=j{goto m
}
y=j
n:t=base.I32_wrap_i64(y)
*_i32(a,uint32(b)+4)=t
Fn11185(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if t==0{goto o
}
R=Fn11214(m,e,3,2,b+4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
v=R
p:Fn11188(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
if v!=0{goto q
}
z=0
r: *_i64(a,uint32(l1))=z
goto l
s:U= *_i64(a,uint32(b)+8)
j=U
goto c
e:k=2
Fn11502(m,k,k)
a=m.M
C=m.ExcPending
if C==0{l=0
f=l
g=1
h=0
i=l
goto b
}
a:return
d:d=l0- -64
e= *_i32(a,uint32(c)+20)
J=int32(*_u8(a,uint32(l0)+72))
if J==4{goto t
}
s=2
K=Fn11526(m,d,b+8,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto s
}
f=s
g=9
h=d
i=0
goto b
f:E= *(*int32)(unsafe.Add(a,_consts[81]))
c= *_i32(a,uint32(n))
F= *_i32(a,uint32(c)+16)
if E==F{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[82]))
H= *_i32(a,uint32(c)+16)
if G==H{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto g
h:q=o
goto i
j:r=0
goto k
t:w= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=w
j=w
goto c
m:y=x
goto n
o:u=0
P=Fn11214(m,e,3,u,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v=P
goto p
q:z= -1
goto r
}
func Fn9234(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,x,j,y,k,l,z,A,c,B,C,D,E,n,o int32
var p,q,d,r,F,s,G,H,e,f,g,h,I,J,K,L int32
var N,t,O,P,u int32
var v,Q,i int64
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x!=2{goto f
}
l=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==9{goto g
}
h:n=1
o= *(*int32)(unsafe.Add(a,_consts[6]))
if o!=0{goto i
}
p=9
j:if o!=0{goto k
}
q=14
l:e=n
f=p
g=l
h=q
c:Fn11503(m,f,e,0,h,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+16
return
d:if i<=0{goto m
}
if 2147483648<=uint64(i){goto n
}
Fn11185(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+8)
t=Fn11214(m,r,5,N,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11188(m,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
if t<=0{goto o
}
u=t
p: *_i64(a,uint32(l1))=base.I64_extend_i32_s(u)
goto b
q:Q= *_i64(a,uint32(b)+8)
i=Q
goto d
f:j=2
Fn11502(m,j,j)
a=m.M
y=m.ExcPending
if y==0{k=0
e=k
f=1
g=0
h=k
goto c
}
a:return
e:d=l0- -64
r= *_i32(a,uint32(c)+20)
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto r
}
s=2
G=Fn11526(m,d,b+8,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto q
}
e=s
f=9
g=d
h=0
goto c
g:A= *(*int32)(unsafe.Add(a,_consts[81]))
c= *_i32(a,uint32(l))
B= *_i32(a,uint32(c)+16)
if A==B{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[82]))
D= *_i32(a,uint32(c)+16)
if C==D{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto h
i:p=n
goto j
k:q=0
goto l
r:v= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=v
i=v
goto d
m:Fn11511(m,2,9435437,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
n:Fn11511(m,2,8959646,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
o:u= -1
goto p
}
func Fn9235(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,k,D,l,n,E,F,c,G,H,I,J,o,p int32
var q,r,d,e,K,s,L,N,f,g,h,i,O,t,P,u int32
var Q,R,v,S,T,w,U int32
var x,V,j,y,z,A int64
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=2{goto e
}
n=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==9{goto f
}
g:o=1
p= *(*int32)(unsafe.Add(a,_consts[6]))
if p!=0{goto h
}
q=9
i:if p!=0{goto j
}
r=14
k:f=o
g=q
h=n
i=r
b:Fn11503(m,g,f,0,i,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l:m.G0=b+16
return
c:y=4026531840
if y<=j{goto m
}
z=j
n:t=base.I32_wrap_i64(z)
*_i32(a,uint32(b)+4)=t
Fn11185(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if t==0{goto o
}
v=2
S=Fn11214(m,e,v,v,b+4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
w=S
p:Fn11188(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
if w!=0{goto q
}
A=0
r: *_i64(a,uint32(l1))=A
goto l
s:V= *_i64(a,uint32(b)+8)
j=V
goto c
e:k=2
Fn11502(m,k,k)
a=m.M
D=m.ExcPending
if D==0{l=0
f=l
g=1
h=0
i=l
goto b
}
a:return
d:d=l0- -64
e= *_i32(a,uint32(c)+20)
K=int32(*_u8(a,uint32(l0)+72))
if K==4{goto t
}
s=2
L=Fn11526(m,d,b+8,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto s
}
f=s
g=9
h=d
i=0
goto b
f:F= *(*int32)(unsafe.Add(a,_consts[81]))
c= *_i32(a,uint32(n))
G= *_i32(a,uint32(c)+16)
if F==G{goto d
}
H= *(*int32)(unsafe.Add(a,_consts[82]))
I= *_i32(a,uint32(c)+16)
if H==I{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto g
h:q=o
goto i
j:r=0
goto k
t:x= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=x
j=x
goto c
m:z=y
goto n
o:u=0
Q=Fn11214(m,e,2,u,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=Q
goto p
q:A= -1
goto r
}
func Fn9326(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,E,n,F,h,G,H,o,p,I,q,r,s,t,J int32
var i,b,c,K,d,u,e,f,j,v,w,x,y,z,A,B int32
var C,L,D,g,N int32
k=0
l=1
E= *_i32(a,uint32(l0)+28)
if E!=l{goto c
}
h=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto d
}
o=1
p=Fn11520(m,h,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{i=p
goto b
}
q=h
r=9
s=o
t=4
e:Fn11503(m,r,s,0,t,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:b= *_i32(a,uint32(i)+16)
c=Fn11462(m,(b+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
u=0
*_u8(a,uint32(b+d))=uint8(u)
if b!=0{goto h
}
D=u
g=d
i:if D+d!=g{goto j
}
k:return
c:n=1
Fn11502(m,n,n)
a=m.M
F=m.ExcPending
if F==0{q=k
r=l
s=k
t=0
goto e
}
a:return
d:H= *_i32(a,uint32(h))
i=H
goto b
f:base.MemoryCopy(m,d,i+20,b)
goto g
h:e=d
f=d
j=b
l:v=int32(*_u8(a,uint32(e)))
if v==92{goto m
}
*_u8(a,uint32(f))=uint8(v)
y= -1
z=e+1
n:A=f+1
B=j+y
if B!=0{e=z
f=A
j=B
goto l
}
C=A
o:L= *_i32(a,uint32(c)+16)
D=L
g=C
goto i
m:if j==1{C=f
goto o
}
w=int32(*_u8(a,uint32(e)+1))
if w!=48{goto p
}
x=0
q: *_u8(a,uint32(f))=uint8(x)
y= -2
z=e+2
goto n
p:x=w
goto q
j:N=0
*_u8(a,uint32(g))=uint8(N)
*_i32(a,uint32(c)+16)=g-d
goto k
}
func Fn9400(m*base.Module,l0 int32){a:=m.M
var b,q,r,i,s,c,t,u,j,v,d,w,x,k,y,e int32
var z,A,l,B,f,C,D,n,E,g,F,G,o,H,h,I int32
var J,p,K,L int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto b
}
r= *_i32(a,uint32(b))
i=r-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:c= *_i32(a,uint32(l0)+4)
if c==0{goto c
}
t=int32(*_u8(a,uint32(c)+4))
if t&64!=0{goto c
}
u= *_i32(a,uint32(c))
j=u-1
*_i32(a,uint32(c))=j
if j!=0{goto c
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:d= *_i32(a,uint32(l0)+8)
if d==0{goto d
}
w=int32(*_u8(a,uint32(d)+4))
if w&64!=0{goto d
}
x= *_i32(a,uint32(d))
k=x-1
*_i32(a,uint32(d))=k
if k!=0{goto d
}
Fn11415(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:e= *_i32(a,uint32(l0)+12)
if e==0{goto e
}
z=int32(*_u8(a,uint32(e)+4))
if z&64!=0{goto e
}
A= *_i32(a,uint32(e))
l=A-1
*_i32(a,uint32(e))=l
if l!=0{goto e
}
Fn11415(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e:f= *_i32(a,uint32(l0)+20)
if f==0{goto f
}
C=int32(*_u8(a,uint32(f)+4))
if C&64!=0{goto f
}
D= *_i32(a,uint32(f))
n=D-1
*_i32(a,uint32(f))=n
if n!=0{goto f
}
Fn11415(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f:g= *_i32(a,uint32(l0)+24)
if g==0{goto g
}
F=int32(*_u8(a,uint32(g)+4))
if F&64!=0{goto g
}
G= *_i32(a,uint32(g))
o=G-1
*_i32(a,uint32(g))=o
if o!=0{goto g
}
Fn11415(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g:h= *_i32(a,uint32(l0)+28)
if h==0{goto h
}
I=int32(*_u8(a,uint32(h)+4))
if I&64!=0{goto h
}
J= *_i32(a,uint32(h))
p=J-1
*_i32(a,uint32(h))=p
if p!=0{goto h
}
Fn11415(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h:Fn11415(m,l0)
a=m.M
L=m.ExcPending
if L==0{return
}
a:return
}
func Fn9540(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,j,v,w,x,y,g,z,A,h,B,C int32
var d,D,E,e,k,l,n,o,p,q,f,F,c,G,i,H int32
var I,J,K,L,N,O,P,Q int32
r=m.G0
b=r-32
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=b+20
if t==8{goto d
}
j=0
e:v=Fn11539(m,s,j,9242667,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto c
}
x= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(x))
g=y-4
z= *_i32(a,uint32(g))
A= *_i32(a,uint32(z))
if A!=0{goto f
}
h= -1
g: *_i32(a,uint32(b)+28)=h
B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
if h==0{goto c
}
h:d=b+28
D= *_i32(a,uint32(g))
E= *_i32(a,uint32(D))
if E!=0{goto i
}
if d!=0{goto j
}
k:f=0
l:if f==0{goto m
}
F= *_i32(a,uint32(f)+8)
c=F
n:G= *_i32(a,uint32(g))
i=Fn9541(m,G,f,b+24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+24)
switch I{case 0:goto o
case 1:goto p
case 2:goto q
default:}
b:Q= *_i32(a,uint32(b)+28)
if Q!=0{goto h
}
c:m.G0=b+32
return
d:j=l0+16
goto e
a:return
f:h=1
goto g
i:e= *_i32(a,uint32(d))
k=0
l=104
n=base.B2i32(e!=k)&base.B2i32(uint32(e)<uint32(l))
o=n+e
if uint32(o)<uint32(l){goto r
}
p=k
s: *_i32(a,uint32(d))=p
if n!=0{goto t
}
q=0
u:f=q
goto l
r:p=o
goto s
t:q=e<<5+24002304
goto u
j: *_i32(a,uint32(d))=0
goto k
m:c=0
goto n
q:O=Fn37997(m,c)
a=m.M
Fn11552(m,l1,c,O,base.B2i32(i!=0))
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
p:L=Fn37997(m,c)
a=m.M
Fn11550(m,l1,c,L,base.I64_extend_i32_u(i))
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
o:J=Fn37997(m,c)
a=m.M
Fn11554(m,l1,c,J,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn9810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,t,e,u,h,i,v,j,w,x,y,z,A,f,b int32
var c,g,B,C,D,k,E,l,F,G,H,n,o,p,q,r int32
var I,J,K,L,N,O,P,Q,R,S int32
_,_=x,z
d= *(*int32)(unsafe.Add(a,_consts[84]))
if d==0{goto c
}
if d&8!=0{goto d
}
e=d
e:if e&16!=0{goto f
}
h=e
g:if h&4==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[87]))
if i!=0{goto h
}
j=0
i:if j==0{goto b
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if w!=0{goto j
}
b:b=0
c=28083592
k:g= *_i32(a,uint32(c))
if g!=0{goto l
}
m:l= *(*int32)(unsafe.Add(a,_consts[93]))
F= *_i32(a,uint32(l))
if uint32(b)<uint32(F){goto n
}
n=0
o:if n!=0{goto p
}
q:q=b+1
if q!=256{b=q
c=c+4
goto k
}
r= *(*int32)(unsafe.Add(a,_consts[93]))
I= *_i32(a,uint32(r)+4)
Fn38023(m,I)
a=m.M
Fn38023(m,r)
a=m.M
J=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if J&1==0{goto c
}
Fn9925(m,28082188,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn9925(m,28082204,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn9925(m,28082220,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn9925(m,28082236,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn9925(m,28082252,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn9925(m,28082268,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn9925(m,28082284,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn9925(m,28082300,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:return 0
d:s= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[86]))=s
t= *(*int32)(unsafe.Add(a,_consts[84]))
e=t
goto e
f:u= *(*int32)(unsafe.Add(a,_consts[84]))
h=u
goto g
h:v=Fn37990(m,i,8693342)
a=m.M
j=base.B2i32(v==0)
goto i
j:x=28084964
y= *(*int32)(unsafe.Add(a,_consts[89]))
*(*int32)(unsafe.Add(a,_consts[90]))=y
z=28084968
A= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[92]))=A
f=0
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(f)
*(*int32)(unsafe.Add(a,_consts[91]))=f
*(*int32)(unsafe.Add(a,_consts[89]))=f
goto b
l:B=m.G0
C=m.G4
if B-C<65536{goto r
}
D=m.G0
m.G0=D-32
k= *_i32(a,uint32(g)+4)
if k!=0{goto s
}
t:Fn38023(m,g)
a=m.M
E=m.G0
m.G0=E+32
goto m
r:base.Wasm_trap_unreachable()
for{}
s:Fn9897(m,k)
a=m.M
goto t
n:G= *_i32(a,uint32(l)+4)
H=int32(*_u8(a,uint32(G+int32(uint32(b)>>3))))
n=H&(int32(1)<<(uint(b&7)%32))
goto o
p:o= *_i32(a,uint32(c-1024))
if b!=150{goto u
}
v:goto q
u: *_i32(a,uint32(b<<2)+uint32(_consts[94]))=o
if o!=0{goto w
}
p=b
x: *_u8(a,uint32(b)+uint32(_consts[95]))=uint8(p)
goto v
w:p= -106
goto x
a:return 0
}
func Fn9871(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,A,f,d,p,c,q,e,B,r,g,s,C,h,t int32
var D,E,u,v,i,j,k,b,w,x,F,y,G,z,H,I int32
var J,K,l,L int32
n=2
o=3
A=base.I32_div_u_s(l1+n,o)
f=Fn38022(m,A<<(uint(n)%32)+4)
a=m.M
if uint32(l1)<uint32(o){j=l0
k=l1
b=f
}else{d=l0
p=l1
c=f
for{q=int32(*_u8(a,uint32(d)))
e=2
B=int32(*_u8(a,uint32(int32(uint32(q)>>(uint(e)%32)))+uint32(_consts[96])))
*_u8(a,uint32(c))=uint8(B)
r=1
g=4
s=int32(*_u8(a,uint32(d+r)))
C=int32(*_u8(a,uint32(q<<(uint(g)%32)&48|int32(uint32(s)>>(uint(g)%32)))+uint32(_consts[96])))
*_u8(a,uint32(c+r))=uint8(C)
h=3
t=int32(*_u8(a,uint32(d+e)))
D=int32(*_u8(a,uint32(t&63)+uint32(_consts[96])))
*_u8(a,uint32(c+h))=uint8(D)
E=int32(*_u8(a,uint32(s<<(uint(e)%32)&60|int32(uint32(t)>>6))+uint32(_consts[96])))
*_u8(a,uint32(c+e))=uint8(E)
u=d+h
v=c+g
i=p-h
if uint32(e)<uint32(i){d=u
p=i
c=v
continue
}
break
break
}
j=u
k=i
b=v
}
if k!=0{w=int32(*_u8(a,uint32(j)))
x=2
F=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(x)%32)))+uint32(_consts[96])))
*_u8(a,uint32(b))=uint8(F)
y=w<<4&48
if k==x{G=61
*_u8(a,uint32(b)+3)=uint8(G)
z=int32(*_u8(a,uint32(j)+1))
H=int32(*_u8(a,uint32(int32(uint32(z)>>4)|y)+uint32(_consts[96])))
*_u8(a,uint32(b)+1)=uint8(H)
I=int32(*_u8(a,uint32(z<<2&60)+uint32(_consts[96])))
*_u8(a,uint32(b)+2)=uint8(I)
}else{J=15677
*_u16(a,uint32(b)+2)=uint16(J)
K=int32(*_u8(a,uint32(y)+uint32(_consts[96])))
*_u8(a,uint32(b)+1)=uint8(K)
}
l=b+4
}else{l=b
}
L=0
*_u8(a,uint32(l))=uint8(L)
*_i32(a,uint32(l2))=l-f
return f
}
func Fn9972(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,p,h,q,d,F,G,H,I,J,K,L,N,i,j,r int32
var s,k,t,u,O,P,v,w,x,e,Q,R,f,S,l,y int32
var g,n,z,A,B,b,T,o,C,D,E,U,V,W int32
c=0
if l1!=0{goto c
}
*_i32(a,uint32(l2))=0
V=Fn11471(m,9844351)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return V
c:p=l1&3
if 4<=uint32(l1){goto d
}
r=c
s=c
e:k=l0+r
t=p
u=s
f:O=int32(*_u8(a,uint32(k)))
P=int32(*_i8(a,uint32(O)+uint32(_consts[97])))
v=u+P
w=1
x=t-w
if x!=0{k=k+w
t=x
u=v
goto f
}
e=v
g:if l1==e{goto h
}
f=Fn11462(m,e+1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=l0
y=l1
g=0
i:n=int32(*_u8(a,uint32(l)))
z=int32(*_u8(a,uint32(n)+uint32(_consts[97])))
if z!=1{goto j
}
*_u8(a,uint32(g+f))=uint8(n)
o=1
b:C=1
D=g+o
E=y-C
if E!=0{l=l+C
y=E
g=D
goto i
}
*_i32(a,uint32(l2))=e
U=0
*_u8(a,uint32(D+f))=uint8(U)
return f
d:h=c
q=c
k:d=l0+h
F=int32(*_u8(a,uint32(d)))
G=int32(*_i8(a,uint32(F)+uint32(_consts[97])))
H=int32(*_u8(a,uint32(d+1)))
I=int32(*_i8(a,uint32(H)+uint32(_consts[97])))
J=int32(*_u8(a,uint32(d+2)))
K=int32(*_i8(a,uint32(J)+uint32(_consts[97])))
L=int32(*_u8(a,uint32(d+3)))
N=int32(*_i8(a,uint32(L)+uint32(_consts[97])))
i=q+G+I+K+N
j=h+4
if l1&-4!=j{h=j
q=i
goto k
}
if p==0{e=i
goto g
}
r=j
s=i
goto e
h: *_i32(a,uint32(l2))=l1
Q=Fn11471(m,l0)
a=m.M
R=m.ExcPending
if R==0{return Q
}
a:return 0
j:A=1
B=base.I32_extend8_s(z)
if B<=A{goto l
}
b=B
m:if b==0{o=b
goto b
}
T= *_i32(a,uint32(n<<2)+uint32(_consts[98]))
base.MemoryCopy(m,g+f,T,b)
o=b
goto b
l:b=A
goto m
}
func Fn10101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,j,b,k,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,c,E,d,h,i,g,F,G,H int32
_=G
e= *_i32(a,uint32(l3)+8)
if e==0{goto a
}
f=int32(*_u8(a,uint32(e)+20))
if f==0{goto a
}
j= *_i32(a,uint32(l2))
b=e+20
k=Fn37990(m,9115598,b)
a=m.M
if k==0{goto a
}
l=Fn37990(m,8438369,b)
a=m.M
if l==0{goto a
}
if f!=72{goto c
}
v=Fn37990(m,9210273,b)
a=m.M
if v==0{goto a
}
w=Fn37990(m,9210195,b)
a=m.M
if w==0{goto a
}
x=Fn37990(m,9210224,b)
a=m.M
if x==0{goto a
}
y=Fn37990(m,9210209,b)
a=m.M
if y==0{goto a
}
z=Fn37990(m,9220517,b)
a=m.M
if z==0{goto a
}
A=Fn37990(m,9328000,b)
a=m.M
if A==0{goto a
}
B=Fn37990(m,9210238,b)
a=m.M
if B==0{goto a
}
C=Fn37990(m,9210255,b)
a=m.M
if C==0{goto a
}
b:D=Fn37990(m,9214356,b)
a=m.M
if D==0{goto a
}
c= *_i32(a,uint32(e)+16)
E=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(E)
h=1
*_i32(a,uint32(d)+12)=h
i=c+h
*_i32(a,uint32(d)+4)=i
*_i32(a,uint32(d))=c
g=Fn38022(m,i)
a=m.M
*_i32(a,uint32(d)+8)=g
if c!=0{goto d
}
e:F=0
*_u8(a,uint32(c+g))=uint8(F)
G=Fn9887(m,j,b,c,d)
a=m.M
H=m.ExcPending
if H!=0{goto f
}
a:return 0
c:if f!=95{goto b
}
n=Fn37990(m,9304530,b)
a=m.M
if n==0{goto a
}
o=Fn37990(m,9178821,b)
a=m.M
if o==0{goto a
}
p=Fn37990(m,9220544,b)
a=m.M
if p==0{goto a
}
q=Fn37990(m,9195895,b)
a=m.M
if q==0{goto a
}
r=Fn37990(m,9182097,b)
a=m.M
if r==0{goto a
}
s=Fn37990(m,9183299,b)
a=m.M
if s==0{goto a
}
t=Fn37990(m,9230287,b)
a=m.M
if t==0{goto a
}
u=Fn37990(m,9247156,b)
a=m.M
if u!=0{goto b
}
goto a
d:base.MemoryCopy(m,g,b,c)
goto e
f:return 0
}
func Fn10165(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32){a:=m.M
var an,b,ao,Q,c,ap,aq,ar,d,as,r,s,at,au,R,g int32
var av,S,T,t,u,aw,ax,ay,az,aA,U,V,aB,aC,aD,e int32
var aE,h,v,w,aF,aG,W,i,aH,X,Y,x,y,aI,aJ,aK int32
var aL,f,aM,z,A,aN,aO,Z,j,aP,aa,ab,B,C,aQ,aR int32
var aS,aT,k,D,E,aU,aV,ac,l,aW,ad,ae,F,G,aX,aY int32
var aZ,a0,a1,af,ag,n,H,I,a2,a3,ah,o,a4,ai,aj,J int32
var K,a5,a6,a7,a8,p,L,N,a9,ba,ak,q,bb,al,am,O int32
var P,bc,bd,be,bf int32
an=m.G0
b=an-96
m.G0=b
if l4!=0{goto r
}
if l0!=0{goto s
}
if l3!=0{goto t
}
*_i64(a,uint32(b)+8)=l2
*_i32(a,uint32(b))=l1
Fn9948(m,l5,9055208,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:m.G0=b+96
return
i:p=6
L= *_i32(a,uint32(l5)+4)
if L==0{goto c
}
N= *_i32(a,uint32(l5))
if N==0{goto c
}
if uint32(L-1)<uint32(p+N){goto c
}
a9= *_i32(a,uint32(l5)+8)
O=a9
P=N
j:base.MemoryCopy(m,O+P,int32(9782703),p)
bc= *_i32(a,uint32(l5)+8)
bd= *_i32(a,uint32(l5))
be=0
*_u8(a,uint32(bc+bd+p))=uint8(be)
bf= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bf+p
goto b
k:n=55
H= *_i32(a,uint32(l5)+4)
if H==0{goto d
}
I= *_i32(a,uint32(l5))
if I==0{goto d
}
if uint32(H-1)<uint32(n+I){goto d
}
a2= *_i32(a,uint32(l5)+8)
J=a2
K=I
l:base.MemoryCopy(m,J+K,int32(9342355),n)
a5= *_i32(a,uint32(l5)+8)
a6= *_i32(a,uint32(l5))
a7=0
*_u8(a,uint32(a5+a6+n))=uint8(a7)
a8= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a8+n
goto i
m:e=Fn9976(m,l0,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
h=34
v= *_i32(a,uint32(l5)+4)
if v==0{goto e
}
w= *_i32(a,uint32(l5))
if w==0{goto e
}
if uint32(v-1)<uint32(h+w){goto e
}
aF= *_i32(a,uint32(l5)+8)
x=aF
y=w
n:base.MemoryCopy(m,x+y,int32(9357996),h)
aI= *_i32(a,uint32(l5)+8)
aJ= *_i32(a,uint32(l5))
aK=0
*_u8(a,uint32(aI+aJ+h))=uint8(aK)
aL= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aL+h
f= *_i32(a,uint32(e))
aM= *_i32(a,uint32(e)+8)
z= *_i32(a,uint32(l5)+4)
if z==0{goto f
}
A= *_i32(a,uint32(l5))
if A==0{goto f
}
if uint32(z-1)<uint32(A+f){goto f
}
aN= *_i32(a,uint32(l5)+8)
B=A
C=aN
o:if f!=0{goto u
}
v:aQ= *_i32(a,uint32(l5)+8)
aR= *_i32(a,uint32(l5))
aS=0
*_u8(a,uint32(aQ+aR+f))=uint8(aS)
aT= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aT+f
k=5
D= *_i32(a,uint32(l5)+4)
if D==0{goto g
}
E= *_i32(a,uint32(l5))
if E==0{goto g
}
if uint32(D-1)<uint32(k+E){goto g
}
aU= *_i32(a,uint32(l5)+8)
F=aU
G=E
p:base.MemoryCopy(m,F+G,int32(9342619),k)
aX= *_i32(a,uint32(l5)+8)
aY= *_i32(a,uint32(l5))
aZ=0
*_u8(a,uint32(aX+aY+k))=uint8(aZ)
a0= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a0+k
a1= *_i32(a,uint32(e)+12)
af=a1-1
*_i32(a,uint32(e)+12)=af
if af==0{goto w
}
x:goto i
y: *_i64(a,uint32(b)+72)=l2
*_i32(a,uint32(b)+64)=l1
Fn9948(m,l5,9342411,b- -64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if l0==0{goto k
}
goto m
r:if l3==0{goto y
}
*_i32(a,uint32(b)+84)=l3
*_i32(a,uint32(b)+80)=l1
Fn9948(m,l5,9342509,b+80)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if l0!=0{goto m
}
goto k
a:return
s:Q=0
c=Fn9978(m,l0,Q,Q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if l3!=0{goto z
}
*_i64(a,uint32(b)+40)=l2
*_i32(a,uint32(b)+32)=l1
Fn9948(m,l5,9611172,b+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
A:d= *_i32(a,uint32(c))
as= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(l5)+4)
if r==0{goto h
}
s= *_i32(a,uint32(l5))
if s==0{goto h
}
if uint32(r-1)<uint32(s+d){goto h
}
at= *_i32(a,uint32(l5)+8)
t=s
u=at
q:if d!=0{goto B
}
C:aw= *_i32(a,uint32(l5)+8)
ax= *_i32(a,uint32(l5))
ay=0
*_u8(a,uint32(aw+ax+d))=uint8(ay)
az= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=az+d
aA= *_i32(a,uint32(c)+12)
U=aA-1
*_i32(a,uint32(c)+12)=U
if U==0{goto D
}
E:goto b
z: *_i32(a,uint32(b)+52)=l3
*_i32(a,uint32(b)+48)=l1
Fn9948(m,l5,9611189,b+48)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto A
h:au= *_i32(a,uint32(l5)+8)
R=d+1024
g=Fn38025(m,au,r+R)
a=m.M
*_i32(a,uint32(l5)+8)=g
av= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=av+R
S= *_i32(a,uint32(l5))
if S!=0{t=S
u=g
goto q
}
T=0
*_u8(a,uint32(g))=uint8(T)
t=T
u=g
goto q
B:base.MemoryCopy(m,t+u,as,d)
goto C
D:V= *_i32(a,uint32(c)+8)
if V!=0{goto F
}
G:Fn38023(m,c)
a=m.M
goto E
F:Fn38023(m,V)
a=m.M
goto G
t: *_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=l1
Fn9948(m,l5,9055235,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
e:aG= *_i32(a,uint32(l5)+8)
W=1058
i=Fn38025(m,aG,v+W)
a=m.M
*_i32(a,uint32(l5)+8)=i
aH= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aH+W
X= *_i32(a,uint32(l5))
if X!=0{x=i
y=X
goto n
}
Y=0
*_u8(a,uint32(i))=uint8(Y)
x=i
y=Y
goto n
f:aO= *_i32(a,uint32(l5)+8)
Z=f+1024
j=Fn38025(m,aO,z+Z)
a=m.M
*_i32(a,uint32(l5)+8)=j
aP= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aP+Z
aa= *_i32(a,uint32(l5))
if aa!=0{B=aa
C=j
goto o
}
ab=0
*_u8(a,uint32(j))=uint8(ab)
B=ab
C=j
goto o
u:base.MemoryCopy(m,B+C,aM,f)
goto v
g:aV= *_i32(a,uint32(l5)+8)
ac=1029
l=Fn38025(m,aV,D+ac)
a=m.M
*_i32(a,uint32(l5)+8)=l
aW= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aW+ac
ad= *_i32(a,uint32(l5))
if ad!=0{F=l
G=ad
goto p
}
ae=0
*_u8(a,uint32(l))=uint8(ae)
F=l
G=ae
goto p
w:ag= *_i32(a,uint32(e)+8)
if ag!=0{goto H
}
I:Fn38023(m,e)
a=m.M
goto x
H:Fn38023(m,ag)
a=m.M
goto I
d:a3= *_i32(a,uint32(l5)+8)
ah=1079
o=Fn38025(m,a3,H+ah)
a=m.M
*_i32(a,uint32(l5)+8)=o
a4= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=a4+ah
ai= *_i32(a,uint32(l5))
if ai!=0{J=o
K=ai
goto l
}
aj=0
*_u8(a,uint32(o))=uint8(aj)
J=o
K=aj
goto l
c:ba= *_i32(a,uint32(l5)+8)
ak=1030
q=Fn38025(m,ba,L+ak)
a=m.M
*_i32(a,uint32(l5)+8)=q
bb= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=bb+ak
al= *_i32(a,uint32(l5))
if al!=0{O=q
P=al
goto j
}
am=0
*_u8(a,uint32(q))=uint8(am)
O=q
P=am
goto j
}
func Fn10492(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,b,ak,al,am,an,ao,ap,y,c,aq,ar,N,as,at,au int32
var av,aw,f,z,O,P,o,ax,p,Q,ay,R,az,q,aA,A int32
var B,C,S,T,U,D,V,E,r,W,aB,X,Y,Z,k,aC int32
var g,aD,d,aa,aE,s,aF,ab,ac,ad,aG,aH,F,aI,G,t int32
var aJ,u,H,aK,l,i,h,aL,ae,aM,e,af,aN,I,aO,ag int32
var ah,aP,ai,aQ,J,v,aR,w,K,aS,x,n,L int32
var j int64
aj=m.G0
b=aj-48
m.G0=b
ak= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+40
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b))=b+28
al=Fn11538(m,ak,8549570,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto b
}
an= *_i32(a,uint32(b)+36)
if an==0{goto t
}
ap= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(ap-32))
if y!=0{goto u
}
v:Fn13880(m,8521288,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+48
return
a:return
t:Fn11516(m,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
w:ar=int32(*_u8(a,uint32(y)+14))
if ar==1{goto x
}
at= *_i32(a,uint32(b)+40)
if 65536<=uint32(at){goto y
}
av= *_i32(a,uint32(b)+28)
j=Fn37439(m,c,av,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if j<0{goto z
}
f= *_i32(a,uint32(b)+40)
z= *_i32(a,uint32(b)+32)
O=b+44
P=64
o=0
ax=m.G0
p=ax-16
m.G0=p
Q=Fn37387(m,c,j,P,o)
a=m.M
if Q==o{q=o
goto h
}
ay= *_i32(a,uint32(Q)+56)
R=Fn37517(m,ay,p+12,P,c+8)
a=m.M
if R==0{q=o
goto h
}
if O!=0{goto A
}
B:q=R
h:m.G0=p+16
if q==0{goto i
}
aA= *_i32(a,uint32(b)+44)
if aA!=f{goto i
}
A=0
if f==A{E=A
goto j
}
B=q
C=z
S=f
C:T=int32(*_u8(a,uint32(B)))
U=int32(*_u8(a,uint32(C)))
if T==U{goto D
}
E=T-U
j:if E==0{goto g
}
i:if f!=0{goto E
}
h=0
aL=Fn37387(m,c,j,h,h)
a=m.M
if aL==h{x= -1
goto e
}
ae= *_i32(a,uint32(c)+24)
if ae&2!=0{goto F
}
if ae&8!=0{goto G
}
aM= *_i32(a,uint32(c)+64)
e=aM+base.I32_wrap_i64(j)<<4
af= *_i32(a,uint32(e)+4)
if af!=0{goto H
}
I:ag= *_i32(a,uint32(e))
if ag==0{goto k
}
ah= *_i32(a,uint32(ag)+56)
if ah==0{goto k
}
aP=Fn37515(m,ah,h)
a=m.M
if aP!=0{goto l
}
ai= *_i32(a,uint32(e)+4)
if ai!=0{v=ai
goto m
}
aQ= *_i32(a,uint32(e))
J=Fn37381(m,aQ)
a=m.M
*_i32(a,uint32(e)+4)=J
if J!=0{v=J
goto m
}
Fn37398(m,c+8,14,0)
a=m.M
Fn37516(m,h)
a=m.M
n= -1
f:if n==0{goto g
}
L=2
n: *_i32(a,uint32(l1)+8)=L
goto b
u:c= *_i32(a,uint32(y))
if c!=0{goto w
}
goto v
x:N=0
Fn13876(m,N,9049254,N)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
y:Fn11511(m,2,8583778,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
z: *_i32(a,uint32(l1)+8)=2
goto b
g:L=3
goto n
A:az= *_i32(a,uint32(p)+12)
*_i32(a,uint32(O))=az
goto B
D:D=1
V=S-D
if V!=0{B=B+D
C=C+D
S=V
goto C
}
E=A
goto j
E:r=0
W= -1
aB=Fn37387(m,c,j,r,r)
a=m.M
if aB==r{l=W
goto c
}
X= *_i32(a,uint32(c)+24)
if X&2!=0{goto J
}
if X&8!=0{goto K
}
if z!=0{goto o
}
if f==0{goto o
}
Fn37398(m,c+8,18,0)
a=m.M
i= -1
d:if i==0{goto g
}
L=2
goto n
c:i=l
goto d
J:Fn37398(m,c+8,25,0)
a=m.M
i= -1
goto d
K:Fn37398(m,c+8,34,0)
a=m.M
i= -1
goto d
o:Y=0
if f==Y{g=r
goto p
}
Z=0
k=Fn37519(m,z,f,Z,c+8)
a=m.M
if k==Z{l=W
goto c
}
aC=Fn37525(m,k,0)
a=m.M
if aC!=3{g=k
goto p
}
*_i32(a,uint32(k)+8)=2
g=k
p:aD= *_i32(a,uint32(c)+64)
d=aD+base.I32_wrap_i64(j)<<4
aa= *_i32(a,uint32(d)+4)
if aa!=0{goto L
}
ab=Y
M:ac= *_i32(a,uint32(d))
if ac==0{goto q
}
ad= *_i32(a,uint32(ac)+56)
if ad==0{goto q
}
aG=Fn37515(m,ad,g)
a=m.M
if aG!=0{goto r
}
aH= *_i32(a,uint32(d)+4)
F=aH
N:if F!=0{t=F
goto s
}
aI= *_i32(a,uint32(d))
G=Fn37381(m,aI)
a=m.M
*_i32(a,uint32(d)+4)=G
if G!=0{t=G
goto s
}
Fn37398(m,c+8,14,0)
a=m.M
Fn37516(m,g)
a=m.M
i= -1
goto d
L:aE= *_i32(a,uint32(aa)+56)
Fn37516(m,aE)
a=m.M
s= *_i32(a,uint32(d)+4)
*_i32(a,uint32(s)+56)=0
aF= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aF& -5
ab=s
goto M
r:Fn37516(m,g)
a=m.M
u=0
H= *_i32(a,uint32(d)+4)
if H==u{l=u
goto c
}
aK= *_i32(a,uint32(H))
if aK!=0{l=u
goto c
}
Fn37383(m,H)
a=m.M
*_i32(a,uint32(d)+4)=0
l=u
goto c
q:if g==0{goto r
}
F=ab
goto N
s: *_i32(a,uint32(t)+56)=g
aJ= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aJ|4
i=0
goto d
e:n=x
goto f
F:Fn37398(m,c+8,25,0)
a=m.M
n= -1
goto f
G:Fn37398(m,c+8,34,0)
a=m.M
n= -1
goto f
H:aN= *_i32(a,uint32(af)+56)
Fn37516(m,aN)
a=m.M
I= *_i32(a,uint32(e)+4)
*_i32(a,uint32(I)+56)=0
aO= *_i32(a,uint32(I))
*_i32(a,uint32(I))=aO& -5
goto I
l:Fn37516(m,h)
a=m.M
w=0
K= *_i32(a,uint32(e)+4)
if K==w{x=w
goto e
}
aS= *_i32(a,uint32(K))
if aS!=0{x=w
goto e
}
Fn37383(m,K)
a=m.M
*_i32(a,uint32(e)+4)=0
x=w
goto e
k:goto l
m: *_i32(a,uint32(v)+56)=h
aR= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aR|4
n=0
goto f
}
func Fn10496(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,p,q,r,h,f,s,t,u,v,w,x,i,j int32
var k,g,y,z,l,A,d,B,C,D,E,e,F,G,H int32
var n,I,J,K,L int64
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+40)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -24
*_i32(a,uint32(b)+12)=c+ -8
*_i32(a,uint32(b)+8)=c+ -4
*_i32(a,uint32(b)+4)=c+ -12
*_i32(a,uint32(b))=c+ -16
p=Fn11538(m,o,8784282,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(r-32))
if h!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b- -64
return
a:return
f:t= *_i32(a,uint32(b)+52)
if t==0{goto g
}
v= *_i32(a,uint32(b)+48)
n=Fn37439(m,f,v,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=n{goto h
}
i: *_i32(a,uint32(l1)+8)=2
goto b
d:f= *_i32(a,uint32(h))
if f!=0{goto f
}
goto e
g:Fn11516(m,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
j:A= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(A))
B= *_i32(a,uint32(d)+24)
if B!=0{goto k
}
Fn13804(m,d+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=4
J=int64(*_u8(a,uint32(b)+39))
*_i64(a,uint32(d)+8)=J
l:E= *_i32(a,uint32(b)+56)
e= *_i32(a,uint32(E))
F= *_i32(a,uint32(e)+24)
if F!=0{goto m
}
Fn13804(m,e+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e)+16)=4
L=int64(*_u32(a,uint32(b)+32))
*_i64(a,uint32(e)+8)=L
c: *_i32(a,uint32(l1)+8)=3
goto b
h:x= *_i32(a,uint32(b)+40)
i=c+ -25
j=c+ -32
k=0
g=Fn37387(m,f,n,x,k)
a=m.M
if g==k{goto n
}
if i!=0{goto o
}
p:if j!=0{goto q
}
r:l=0
s:if 0<=l{goto j
}
goto i
n:l= -1
goto s
o:y=int32(*_u8(a,uint32(g)+9))
*_u8(a,uint32(i))=uint8(y)
goto p
q:z= *_i32(a,uint32(g)+68)
*_i32(a,uint32(j))=z
goto r
k:I=int64(*_u8(a,uint32(b)+39))
Fn11616(m,d,I)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto l
m:K=int64(*_u32(a,uint32(b)+32))
Fn11616(m,e,K)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
goto c
}
func Fn10592(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,d,g,q,r,s,h,t,u,v,w,i,x,y int32
var z,c,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,j,k,e,R,f,S,b int32
var l,T,U,V int64
_=O
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
d=p-16
m.G0=d
g= *_i32(a,uint32(l0)+136)
q= *_i32(a,uint32(g)+556)
r= *_i32(a,uint32(q))
m.T0[r].(func(*base.Module,int32))(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
h=l0+700
t= *_i32(a,uint32(l0)+704)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32)int32)(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=5{b=1
goto a
}
i= *_i32(a,uint32(l0)+88)
x= *_i32(a,uint32(i)+24)
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=0
A= *_i32(a,uint32(l0)+864)
B= *_i32(a,uint32(A)+160)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==1{goto e
}
Q= *_i32(a,uint32(l0)+708)
if Q!=0{b=c
goto a
}
j= *_i32(a,uint32(l0)+88)
l= *_i64(a,uint32(j)+8)
if l==0{b=c
goto a
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
if k!=1{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[100]))
if e==0{goto c
}
R= *_i32(a,uint32(e))
if R==43{goto c
}
T= *_i64(a,uint32(e)+352)
*_i64(a,uint32(e)+352)=T+l
c:if k==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+788)
if f==0{b=c
goto a
}
S= *_i32(a,uint32(f))
if S==43{b=c
goto a
}
U= *_i64(a,uint32(f)+352)
V= *_i64(a,uint32(j)+8)
*_i64(a,uint32(f)+352)=U+V
b=c
a:m.G0=d+16
return b
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e:E= *_i32(a,uint32(l0)+136)
F= *_i32(a,uint32(E)+520)
if F!=0{goto f
}
G=Fn14000(m)
a=m.M
*_i32(a,uint32(d))=G
Fn10898(m,0,2,9094442,d)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+704)
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32,int32))(m,h,6)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l0)+864)
N= *_i32(a,uint32(L)+180)
O=m.T0[N].(func(*base.Module,int32)int32)(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=1
goto a
f:b=1
goto a
}
func Fn11067(m*base.Module){a:=m.M
var k,B,d,l,g,b,C,e,n,o,p,c,q,r,f,h int32
var s,t,u,v,w,i,x,y,D,z,E,F,G,H,j,I int32
var A,J int32
k=0
B=m.G0
d=B-16
m.G0=d
l= *(*int32)(unsafe.Add(a,_consts[101]))
g=Fn37997(m,l)
a=m.M
b=Fn11472(m,l,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g==0{goto f
}
e=0
n=g
o=k
g:p=e+b
c=int32(*_u8(a,uint32(p)))
q=c-32
if 27<uint32(q){goto b
}
if int32(1)<<(uint(q)%32)&134221825==0{goto b
}
f=e
h=c
s=0
h: *_u8(a,uint32(p))=uint8(s)
t=e+1
u=b+t
if uint32(u)<uint32(b+f){e=t
n=f
o=h
goto g
}
v=f
w=u
i=h
i:x=Fn13251(m,28087456,b,v)
a=m.M
if x!=0{goto j
}
z=0
*(*int32)(unsafe.Add(a,_consts[102]))=z
E= *(*int32)(unsafe.Add(a,_consts[103]))
if E!=0{j=z
goto c
}
*(*int32)(unsafe.Add(a,_consts[104]))=0
*_i32(a,uint32(d))=b
F= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[F].(func(*base.Module,int32,int32,int32))(m,2,9571747,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:m.G0=d+16
return
a:return
f:v=0
w=b
i=k
goto i
b:if uint32(c-65)<26{goto k
}
r=c
l:f=n
h=o
s=r
goto h
k:r=c|32
goto l
c:if i&255!=0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[104]))=b
if j!=0{goto o
}
e:A= *(*int32)(unsafe.Add(a,_consts[103]))
if A==0{goto d
}
m.T0[A].(func(*base.Module))(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
j:y= *_i32(a,uint32(x))
*(*int32)(unsafe.Add(a,_consts[102]))=y
D= *_i32(a,uint32(y)+8)
j=D
goto c
m: *_u8(a,uint32(w-1))=uint8(i)
goto n
o:m.T0[j].(func(*base.Module))(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto e
goto e
}
func Fn11216(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,c,n,y,o,z,A,B,d,C,i,D,j,e int32
var f,p,E,F,b,G,q,r,s,k,H,t,l,g,h,I int32
var J,K,L,N int32
var O,P,u,Q,R int64
_=z
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
c= *_i32(a,uint32(l0))
n= *_i32(a,uint32(c)+20)
if n==0{d=c
goto b
}
y=int32(*_u8(a,uint32(l0)+100))
if y&1!=0{d=c
goto b
}
O= *_i64(a,uint32(l0)+136)
P= *_i64(a,uint32(l0)+144)
if O==P{d=c
goto b
}
o=l0+136
u=0
*_i64(a,uint32(o)+8)=u
*_i64(a,uint32(o))=u
Q= *_i64(a,uint32(l0)+120)
z=m.T0[n].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,Q,0,l0+120)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
B= *_i32(a,uint32(l0))
d=B
b:if d==23673548{goto f
}
i=l2
g:D=int32(*_u16(a,uint32(l0)+80))
if l2==0{goto h
}
j=l1
e=l2
f=0
i:if uint32(i)<uint32(e){goto j
}
p=e
k:E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E))
b=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l0,j,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if b<=0{goto l
}
R= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=R+base.I64_extend_i32_u(b)
r=b+f
s=e-b
if s!=0{j=j+b
e=s
f=r
goto i
}
k=r
d:H=int32(*_u16(a,uint32(l0)+80))
if(H^D)&8==0{goto a
}
t= *_i32(a,uint32(l0)+116)
if t==0{goto a
}
l= *_i32(a,uint32(t)+20)
if l==0{goto a
}
g= *_i32(a,uint32(l))
if g==0{goto a
}
h=0
I= *_i32(a,uint32(g)+16)
J= *_i32(a,uint32(g)+20)
K= *_i32(a,uint32(g))
m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l,8,h,h,h,I,J,h)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
a:N=m.G0
m.G0=N+32
return k
e:base.Wasm_trap_unreachable()
for{}
c:return 0
f:C= *_i32(a,uint32(l0)+152)
i=C
goto g
h:k=0
goto d
j:p=i
goto k
l:if f!=0{goto m
}
q=b
n:k=q
goto d
m:q=f
goto n
}
func Fn11258(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,y,z,A,B,C,D,c,E,F,G,H,p,I,J int32
var K,L,q,h,d,i,N,r,j,s,f,g,t,O,P,u int32
var k,v,l,n,Q,R,S,T,U,w,V,W int32
var x,X,Y,o,Z int64
_=X
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=e+ -4
*_i32(a,uint32(b)+36)=e+ -8
*_i32(a,uint32(b)+40)=e+ -16
z=Fn11538(m,y,8784401,e+-32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+56)
C= *_i32(a,uint32(B)+16)
if C&268435539!=0{goto g
}
c=Fn11470(m,1,20)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c))=23673504
F= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+12)=F
G= *_i32(a,uint32(b)+48)
*_i32(a,uint32(c)+8)=G&1
*_i32(a,uint32(c)+4)=c
H= *(*int32)(unsafe.Add(a,_consts[106]))
p=Fn13502(m,c,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+60)
K=Fn11234(m,J,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto h
}
q= *(*int32)(unsafe.Add(a,_consts[107]))
if q!=0{goto i
}
h=28087856
j:d= *_i32(a,uint32(b)+60)
x= *_i64(a,uint32(d)+8)
if x==0{goto k
}
o=x
l:i= *_i32(a,uint32(h)+16)
N= *_i32(a,uint32(h)+12)
r= *_i32(a,uint32(i+(N|base.I32_wrap_i64(o))<<2))
if r== -1{goto m
}
j=r+i
s= *_i32(a,uint32(j)+24)
if s==d{l=j
goto d
}
f=j
g=s
n:Z= *_i64(a,uint32(f)+16)
if Z!=o{goto c
}
if g==0{goto c
}
t= *_i32(a,uint32(g)+16)
O= *_i32(a,uint32(d)+16)
if t!=O{goto c
}
P=Fn37983(m,g+20,d+20,t)
a=m.M
if P==0{l=f
goto d
}
c:u= *_i32(a,uint32(f)+12)
if u== -1{goto o
}
k=u+i
v= *_i32(a,uint32(k)+24)
if v!=d{f=k
g=v
goto n
}
l=k
d:n=l
e:if n!=0{goto p
}
S= *_i32(a,uint32(c)+12)
T= *_i32(a,uint32(S)+4)
U= *_i32(a,uint32(b)+60)
w=20
*_i32(a,uint32(b)+4)=U+w
*_i32(a,uint32(b))=T+w
Fn11192(m,c,0,8,2,1,45,9439086,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f:Fn13499(m,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
a:return
g:Fn11511(m,2,8548699,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=3
*_i32(a,uint32(c)+16)=p
goto b
i:h=q
goto j
k:X=Fn13772(m,d)
a=m.M
Y= *_i64(a,uint32(d)+8)
o=Y
goto l
m:n=0
goto e
o:n=0
goto e
p:Q= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+16)=Q+20
Fn11192(m,c,0,8,2,1,45,9478170,e+-48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto f
goto f
}
func Fn11301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,P,Q,j,t,k,u,v,R,w,x,f,y,S,T,U int32
var b,V,z,W,X,o,Y,A,e,Z,aa,ab,ac,ad,ae,B int32
var g,C,D,af,p,E,ag,ah,c,d,F,ai,G,aj,h,ak int32
var al,H,am,q,r,I,J,K,l,L,n,s,N,i int32
var an int64
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
j=Q-16
m.G0=j
t= *_i32(a,uint32(l3)+4)
k=t&524288
if t&4194304!=0{goto j
}
w=l3
x=l3+8
k:f=w
l:y= *_i32(a,uint32(f+4))
if y&4194304!=0{goto m
}
if y&16777216==0{goto b
}
U= *_i32(a,uint32(f))
b=Fn13712(m,U,0)
a=m.M
V=m.ExcPending
if V!=0{goto g
}
if l0==0{goto h
}
z=Fn13325(m,l0+216,b)
a=m.M
if z==0{goto h
}
W= *_i32(a,uint32(z))
d=W
n:F= *_i32(a,uint32(b)+4)
if F&64!=0{goto d
}
ai= *_i32(a,uint32(b))
G=ai-1
*_i32(a,uint32(b))=G
if G!=0{goto d
}
if F&128!=0{goto o
}
Fn11415(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto g
}
d:if d!=0{goto p
}
q:if k==0{goto b
}
i=0
c:m.G0=j+16
return i
i:base.Wasm_trap_unreachable()
for{}
j:u= *_i32(a,uint32(l3))
v=u+4
R= *_i32(a,uint32(u))
w=v
x=v+R<<3
goto k
r:i=int32(uint32(k)>>19)
goto c
m:an= *_i64(a,uint32(f))
*_i64(a,uint32(j)+8)=an
S=Fn11301(m,l0,l1,l2,j+8)
a=m.M
T=m.ExcPending
if T==0{i=S
goto c
}
g:return 0
b:N=f+8
if uint32(N)<uint32(x){f=N
goto l
}
goto r
h:X= *(*int32)(unsafe.Add(a,_consts[108]))
o=Fn13325(m,X,b)
a=m.M
if o==0{goto e
}
if l1!=0{goto s
}
A=0
t:e= *_i32(a,uint32(o))
Z=int32(*_u8(a,uint32(e)+17))
if Z&4!=0{goto u
}
v:ae=int32(*_u8(a,uint32(e)))
if ae!=2{c=e
goto a
}
B= *_i32(a,uint32(e)+360)
if B==0{goto e
}
if B==A{c=e
goto a
}
e:g=0
if l1==g{c=g
goto a
}
C= *_i32(a,uint32(l1)+12)
if C==0{c=g
goto a
}
D= *_i32(a,uint32(C)+4)
af= *_i32(a,uint32(D)+16)
p= *_i32(a,uint32(b)+16)
if af!=p{c=g
goto a
}
E=20
ag=Fn13678(m,D+E,p,b+E,p)
a=m.M
if ag!=0{c=g
goto a
}
ah= *_i32(a,uint32(l1)+12)
c=ah
a:d=c
goto n
s:Y= *_i32(a,uint32(l1)+104)
A=Y
goto t
u:aa=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if aa&16!=0{goto e
}
ab= *(*int32)(unsafe.Add(a,_consts[110]))
ac= *(*int32)(unsafe.Add(a,_consts[111]))
ad= *_i32(a,uint32(ac)+16)
if uint32((o-ad)>>5)<uint32(ab){c=e
goto a
}
goto v
o:Fn38023(m,b)
a=m.M
goto d
w:al=int32(*_u8(a,uint32(d)+16))
if al&1!=0{goto x
}
K=h
y:l= *_i32(a,uint32(K)+8)
L=base.B2i32(l==d)
if l==d{n=L
goto f
}
if l!=0{K=l
goto y
}
n=L
f:s=n
z:if s^base.B2i32(k!=0)!=0{i=s
goto c
}
goto b
p:h= *_i32(a,uint32(l2)+32)
if d==h{goto A
}
ak=int32(*_u8(a,uint32(h)+16))
if ak&8!=0{goto w
}
goto q
A:if k!=0{goto b
}
i=1
goto c
x:H= *_i32(a,uint32(h)+312)
if H==0{goto B
}
am= *_i32(a,uint32(h)+328)
q=am
r=H-1
C:I= *_i32(a,uint32(q))
J=base.B2i32(I==d)
if I==d{n=J
goto f
}
if r!=0{q=q+4
r=r-1
goto C
}
n=J
goto f
B:s=0
goto z
}
func Fn11318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,f,u,I,J,K,L,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,v,d,k,g,aa,l,n,e,w,o,x,y int32
var z,p,ab,A,B,C,ac,c,ad,ae,af,ag,h int32
var ah,i,D,q,E,r,j,ai int64
var b,F,s,G,aj,t float64
_,_,_,_,_,_,_=L,P,S,V,Y,ad,af
H=m.G0
f=H-16
m.G0=f
u= -1
I=int32(*_u8(a,uint32(l1)+8))
switch I-1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
default:h=u
}
e:m.G0=f+16
return h
a:h=0
goto e
l:v= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
k=int32(*_i8(a,uint32(d)+20))
if 57<k{goto d
}
g= *_i32(a,uint32(d)+16)
if k<=47{goto m
}
n:l=d+20
n=f+8
e=0
w=int32(*_u8(a,uint32(l)))
o=base.B2i32(w==45)
x=l+o
D=int64(*_i8(a,uint32(x)))
if base.B2i32(1<uint32(g))&base.B2i32(D==48)!=0{c=e
goto c
}
if 19<g-o{c=e
goto c
}
q=D-48
*_i64(a,uint32(n))=q
if w==45{goto o
}
y=1
p:if g!=y{goto q
}
j=q
r:ac=int32(*_u8(a,uint32(l)))
if ac==45{goto s
}
if j<0{c=e
goto c
}
t:c=1
c:if c==0{goto d
}
ai= *_i64(a,uint32(f)+8)
ad=Fn13312(m,v,ai)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
k:b= *_f64(a,uint32(l1))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(b)<<1){goto u
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto v
}
t=b
i=base.I64_trunc_sat_f64_s(b)
f:if base.F64_ne(t,base.F64_convert_i64_s(i))!=0{h=u
goto e
}
X= *_i32(a,uint32(l0))
Y=Fn13312(m,X,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
goto a
j:U= *_i32(a,uint32(l0))
ah= *_i64(a,uint32(l1))
V=Fn13312(m,U,ah)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
i:R= *_i32(a,uint32(l0))
S=Fn13312(m,R,1)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto a
h:O= *_i32(a,uint32(l0))
P=Fn13312(m,O,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
g:J= *_i32(a,uint32(l0))
K= *(*int32)(unsafe.Add(a,_consts[56]))
L=Fn13309(m,J,K)
a=m.M
N=m.ExcPending
if N==0{h=0
goto e
}
b:return 0
u:t=b
i=0
goto f
v:F=float64(1.8446744073709552e+19)
s=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),F)),b)
if base.F64_lt(s,float64(0))!=0{goto w
}
G=s
x:aj= *_f64(a,uint32(l1))
t=aj
i=base.I64_trunc_sat_f64_u(G)
goto f
w:G=base.F64_add(s,F)
goto x
d:af=Fn13309(m,v,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
m:if k!=45{goto d
}
aa=int32(*_u8(a,uint32(d)+21))
if uint32((aa-58)&255)<246{goto d
}
goto n
o:y=2
goto p
q:z=o^ -1+g
E=q
p=x+1
y:ab=int32(*_u8(a,uint32(p)))
A=ab-48
if 9<uint32(A&255){c=e
goto c
}
r=E*10+base.I64_extend_i32_u(A)&255
*_i64(a,uint32(n))=r
B=1
C=z-B
if C!=0{z=C
E=r
p=p+B
goto y
}
j=r
goto r
s:if j-1<0{c=e
goto c
}
*_i64(a,uint32(n))=0-j
goto t
}
func Fn11609(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,c,o,h,p,i,q,d,r,s,t,u,v,e,w int32
var x,y,j,k,z,A,B,f,C,D,l,E,F,G,g,H int32
var I int32
_,_,_=t,z,F
n=m.G0
b=n-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
if c!=0{goto c
}
h= *_i32(a,uint32(l0))
p= *_i32(a,uint32(h)+12)
if p!=0{goto d
}
g= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l1))=g
H=int32(*_u8(a,uint32(g)+4))
if H&64!=0{goto e
}
I= *_i32(a,uint32(g))
*_i32(a,uint32(g))=I+1
*_i32(a,uint32(l1)+8)=262
a:m.G0=b+16
return
c:o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto a
d:i=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=i
d= *_i32(a,uint32(l0)+12)
if d!=0{goto f
}
v= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(v)+4)
w=int32(*_u8(a,uint32(e)+4))
if w&64==0{goto g
}
j=i
k=6
h: *_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b))=e
z=Fn13301(m,j,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
i:B= *_i32(a,uint32(l0))
f= *_i32(a,uint32(B)+8)
C=int32(*_u8(a,uint32(f)+4))
if C&64!=0{goto j
}
D= *_i32(a,uint32(f))
*_i32(a,uint32(f))=D+1
l=262
k: *_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b))=f
E= *_i32(a,uint32(l1))
F=Fn13301(m,E,b)
a=m.M
G=m.ExcPending
if G==0{goto a
}
b:return
f:r= *_i32(a,uint32(d))
*_i32(a,uint32(d))=r+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=d
s= *_i32(a,uint32(l1))
t=Fn13301(m,s,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto i
g:x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
y= *_i32(a,uint32(l1))
j=y
k=262
goto h
j:l=6
goto k
e: *_i32(a,uint32(l1)+8)=6
goto a
}
func Fn11692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,l,b,n,o,i,d,p,j,q,r,k,c,t,s,f int32
var u,e,g int32
h=int32(*_u16(a,uint32(l0)))
if uint32(h)<=773{goto b
}
switch h-774{case 0:goto c
case 1:goto d
case 2:goto e
default:}
*_i32(a,uint32(l0)+20)=l1
return l0
d:base.Wasm_trap_unreachable()
for{}
f:b= *_i32(a,uint32(l0)+8)
if uint32(b)<4{goto g
}
if 1<uint32(base.I32_popcnt(b)){goto h
}
n=b<<2+12
o=b<<3
i=o+16
d= *(*int32)(unsafe.Add(a,_consts[112]))
p= *_i32(a,uint32(d)+4)
j= *_i32(a,uint32(d))
if uint32(i)<=uint32(p-j){goto i
}
q=o+32
r=p-d
if uint32(r)<uint32(q){goto j
}
k=r
k:c=Fn11462(m,k)
a=m.M
t=m.ExcPending
if t!=0{goto l
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[112]))=c
*_i32(a,uint32(c)+4)=k+c
s=c+16
*_i32(a,uint32(c))=s+i
f=s
m:if n!=0{goto n
}
o:u= *_i32(a,uint32(f)+8)
e=f
g=u
a: *_i32(a,uint32(e)+8)=g+1
*_i32(a,uint32(e+g<<2)+12)=l1
return e
e: *_i32(a,uint32(l0)+12)=l1
return l0
c: *_i32(a,uint32(l0)+16)=l1
return l0
p: *_i32(a,uint32(l0)+36)=l1
return l0
b:l=h-68
if 5<uint32(l){goto f
}
if l==3{goto p
}
*_i32(a,uint32(l0)+40)=l1
return l0
g:e=l0
g=b
goto a
h:e=l0
g=b
goto a
i: *_i32(a,uint32(d))=j+i
f=j
goto m
j:k=q
goto k
l:return 0
n:base.MemoryCopy(m,f,l0,n)
goto o
}
func Fn11710(m*base.Module,l0 int32)int32{a:=m.M
var A,c,B,f,p,C,D,E,e,q,F,r,g,h,i,G int32
var s,j,k,l,t,u,v,n,w,o,d,H,I,b,J,K int32
var L,x,N,y,z,O,P,Q int32
var R int64
_=K
A=m.G0
c=A-16
m.G0=c
B=int32(*_u8(a,uint32(l0)))
if B==1{goto e
}
Fn13872(m,1,8887257,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:f= *_i32(a,uint32(l0)+344)
p= *_i32(a,uint32(f)+20)
if p!=0{goto f
}
g:Fn13872(m,1,8548594,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+16
return d
h:Fn11415(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
f:C= *_i32(a,uint32(f)+8)
D= *(*int32)(unsafe.Add(a,_consts[113]))
E= *_i32(a,uint32(f)+16)
e=E
q=p
i:F=int32(*_u8(a,uint32(e+8)))
if F==0{goto c
}
r= *_i32(a,uint32(e))
g= *_i32(a,uint32(r))
h= *_i32(a,uint32(D)+4)
if g!=h{goto j
}
k:d=Fn11413(m,12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d))=l0
R= *_i64(a,uint32(r)+40)
*_i32(a,uint32(d)+8)=0
*_u32(a,uint32(d)+4)=uint32(R)
I= *_i32(a,uint32(l0)+4)
b=Fn13712(m,I,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=d
K=Fn13286(m,28088272,b,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x= *_i32(a,uint32(b)+4)
if x&64!=0{goto b
}
N= *_i32(a,uint32(b))
y=N-1
*_i32(a,uint32(b))=y
if y!=0{goto b
}
if x&128==0{goto h
}
Fn38023(m,b)
a=m.M
goto b
c:z=q-1
if z!=0{e=e+(32-C<<2&16)
q=z
goto i
}
goto g
j:i= *_i32(a,uint32(g)+16)
G= *_i32(a,uint32(h)+16)
if i!=G{goto c
}
s=20
j=0
if i==j{o=j
goto d
}
k=g+s
l=h+s
t=i
l:u=int32(*_u8(a,uint32(k)))
v=int32(*_u8(a,uint32(l)))
if u==v{goto m
}
o=u-v
d:if o!=0{goto c
}
goto k
m:n=1
w=t-n
if w!=0{k=k+n
l=l+n
t=w
goto l
}
o=j
goto d
a:return 0
}
func Fn11764(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,C,b,o,D,f,E,F,p,q,G,g,h,H,I,r int32
var s,J,c,t,u,v,w,x,y,K,z,d,i,L,N,O int32
var P,Q,R,A,B,j,k,l,n,S int32
e=0
C=m.G0
b=C-16
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o&-2!=2{goto f
}
f=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==6{goto g
}
p=1
q=Fn11520(m,f,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q==0{A=f
B=p
goto e
}
g=q
h:h=l0- -64
H=int32(*_u8(a,uint32(l0)+72))
if H==6{goto i
}
r=2
s=Fn11520(m,h,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if s==0{A=h
B=r
goto e
}
c=s
j:t=0
if o==2{d=t
goto b
}
u=int32(*_u8(a,uint32(l0)+88))
if u==3{d=0
goto b
}
v=2
if u!=v{goto k
}
d=128
b:i=Fn12027(m,g,t,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if i!=0{goto l
}
*_i32(a,uint32(b))=g
Fn13870(m,2,9003118,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+16
return
d:Fn11503(m,n,k,0,l,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
f:Fn11502(m,2,3)
a=m.M
D=m.ExcPending
if D==0{j=e
k=e
l=e
n=1
goto d
}
a:return
e:j=A
k=B
l=4
n=9
goto d
g:F= *_i32(a,uint32(f))
g=F
goto h
i:I= *_i32(a,uint32(h))
c=I
goto j
m:if y!=0{goto n
}
z=128
o:d=z
goto b
k:w=3
x=l0+80
y=Fn11523(m,x,w)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if y!=2{goto m
}
j=x
k=w
l=v
n=9
goto d
n:z=0
goto o
l:N= *_i32(a,uint32(c)+16)
O=Fn11601(m,c+20,N,i,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto p
}
Fn11517(m,2,c,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
p: *_i32(a,uint32(l1)+8)=3
goto c
}
func Fn11950(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,b,k,s,t,u,l,v,w,x,y,g,e,d,n,h int32
var o,p,i,c,z,q,f,j,A,B,C,D int32
r=m.G0
b=r-32
m.G0=b
k=1
*_u8(a,uint32(l2))=uint8(k)
*_i32(a,uint32(l2)+12)=l0
s= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(l2)+60)=s
t= *(*int32)(unsafe.Add(a,_consts[115]))
*_i32(a,uint32(l2)+44)=base.B2i32(t!= -1)
u= *(*int32)(unsafe.Add(a,_consts[116]))
l= *_i32(a,uint32(u+l1<<2))
v=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if v!=k{j=0
goto b
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if w&128!=0{goto c
}
d:y= *(*int32)(unsafe.Add(a,_consts[118]))
g=y<<2
e=(g+7)& -8
d= *(*int32)(unsafe.Add(a,_consts[119]))
n= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d))
if uint32(e)<=uint32(n-h){goto e
}
o=e+16
p=n-d
if uint32(p)<uint32(o){goto f
}
i=p
g:c=Fn11462(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[119]))=c
*_i32(a,uint32(c)+4)=i+c
q=c+16
*_i32(a,uint32(c))=q+e
f=q
h:if g==0{j=f
goto b
}
base.MemoryFill(m,f,int32(0),g)
j=f
b: *_i32(a,uint32(l2)+36)=j
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=l2
A=Fn13284(m,l0+48,l,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto i
}
m.G0=b+32
return
c:x= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=x|1024
goto d
e: *_i32(a,uint32(d))=h+e
f=h
goto h
f:i=o
goto g
a:return
i:C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=C
Fn13872(m,64,9557336,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12189(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,g,d,o,p,q,b,h,r,i,j,k,s,t,u,v int32
var w,x,y,z,A,B,c,C,D,e int32
var E,F int64
var f,G,l float64
n= *_i32(a,uint32(l1)+4)
g=l0+n
d= *_i32(a,uint32(g)+8)
if d==3{goto g
}
if uint32(d)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=g
i:h=int32(*_u8(a,uint32(b)+8))
if h!=10{goto j
}
z= *_i32(a,uint32(b))
b=z+8
goto i
d:return e+28
g:o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+o)+8)=2
e=l1
goto d
e:D= *_i32(a,uint32(l0))
e=D
goto d
h:p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+p)+8)=3
if d!=0{e=l1
goto d
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
q=m.ExcPending
if q==0{goto e
}
f:return 0
c:C= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+C)+8)=c
goto e
b:c=3
goto c
a:c=2
goto c
k:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+24)
if B==0{goto b
}
goto a
j:switch h-3{case 0:goto a
case 1:goto l
case 2:goto m
case 3:goto n
case 4:case 5:goto o
case 6:goto p
default:goto b
}
goto k
p:y= *_i32(a,uint32(b))
F= *_i64(a,uint32(y)+8)
if F==0{goto b
}
goto a
o:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+20)
v= *_i32(a,uint32(u)+72)
if v==3658{goto a
}
w=Fn13669(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
if w==0{goto b
}
goto a
n:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
if 1<uint32(j){goto a
}
k=3
if j==0{c=k
goto c
}
s=int32(*_u8(a,uint32(i)+20))
if s!=48{goto a
}
c=k
goto c
m:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto q
}
l=f
r:if base.F64_eq(l,float64(0))!=0{goto b
}
goto a
l:E= *_i64(a,uint32(b))
if E!=0{goto a
}
goto b
q:Fn13644(m,18)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
G= *_f64(a,uint32(b))
l=G
goto r
}
func Fn12448(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,g,d,o,p,q,b,h,r,i,j,k,s,t,u,v int32
var w,x,y,z,A,B,c,C,D,e int32
var E,F int64
var f,G,l float64
n= *_i32(a,uint32(l1)+4)
g=l0+n
d= *_i32(a,uint32(g)+8)
if d==3{goto g
}
if uint32(d)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=g
i:h=int32(*_u8(a,uint32(b)+8))
if h!=10{goto j
}
z= *_i32(a,uint32(b))
b=z+8
goto i
d:return e+28
g:o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+o)+8)=3
e=l1
goto d
e:D= *_i32(a,uint32(l0))
e=D
goto d
h:p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+p)+8)=2
if d!=0{e=l1
goto d
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
q=m.ExcPending
if q==0{goto e
}
f:return 0
c:C= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+C)+8)=c
goto e
b:c=2
goto c
a:c=3
goto c
k:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+24)
if B==0{goto b
}
goto a
j:switch h-3{case 0:goto a
case 1:goto l
case 2:goto m
case 3:goto n
case 4:case 5:goto o
case 6:goto p
default:goto b
}
goto k
p:y= *_i32(a,uint32(b))
F= *_i64(a,uint32(y)+8)
if F==0{goto b
}
goto a
o:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+20)
v= *_i32(a,uint32(u)+72)
if v==3658{goto a
}
w=Fn13669(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
if w==0{goto b
}
goto a
n:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
if 1<uint32(j){goto a
}
k=2
if j==0{c=k
goto c
}
s=int32(*_u8(a,uint32(i)+20))
if s!=48{goto a
}
c=k
goto c
m:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto q
}
l=f
r:if base.F64_eq(l,float64(0))!=0{goto b
}
goto a
l:E= *_i64(a,uint32(b))
if E!=0{goto a
}
goto b
q:Fn13644(m,18)
a=m.M
r=m.ExcPending
if r!=0{goto f
}
G= *_f64(a,uint32(b))
l=G
goto r
}
func Fn12493(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,d,u,v,w,x,e,y,z,f,A,i,B,j,C,D int32
var E,F,g,k,l,G,b,n,o,H,I,c,J,K,p,L int32
var h,N,q,O,r,P,Q,s int32
var R int64
t=m.G0
d=t-16
m.G0=d
*_i32(a,uint32(l0))=l1
u= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(u))
w= *_i32(a,uint32(l0)+40)
x= *_i32(a,uint32(l1)+12)
e=Fn12109(m,l0+4,v,d+12,w+x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto d
}
F= *_i32(a,uint32(l1)+4)
g=l0+F
k=int32(*_u8(a,uint32(g)+8))
if k==12{goto e
}
b=g
n=k
f:if n&255==10{goto g
}
c=Fn11437(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(c))=111669149698
R= *_i64(a,uint32(b))
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+16)=K
*_i64(a,uint32(c)+8)=R
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
p=c
h: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=p
L= *_i32(a,uint32(l1)+4)
h=l0+L
N=int32(*_u8(a,uint32(h)+9))
if N==0{goto b
}
q= *_i32(a,uint32(h))
O= *_i32(a,uint32(q))
r=O-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
P= *_i32(a,uint32(h))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:s=l1+28
i:m.G0=d+16
return s
a:return 0
d:z= *_i32(a,uint32(l1)+4)
f=l0+z
A=int32(*_u8(a,uint32(f)+9))
if A==0{goto c
}
i= *_i32(a,uint32(f))
B= *_i32(a,uint32(i))
j=B-1
*_i32(a,uint32(i))=j
if j!=0{goto c
}
C= *_i32(a,uint32(f))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:E= *_i32(a,uint32(l0))
s=E
goto i
e:l= *_i32(a,uint32(g))
G=int32(*_u8(a,uint32(l)+8))
b=l
n=G
goto f
g:o= *_i32(a,uint32(b))
H= *_i32(a,uint32(o))
*_i32(a,uint32(o))=H+1
I= *_i32(a,uint32(b))
p=I
goto h
}
func Fn12552(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,z,A,c,i,j,B,d,k,l,n,C,o,e int32
var D,E,f,F,b,p,q,G,H,I,J,K,r,L,N,g int32
var O,s,P,t,Q,R,S,h,T,u,U,v,V,W,X,Y int32
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
m.G0=y-32
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
c=l0+A
i=int32(*_u8(a,uint32(c)+8))
if i==12{goto f
}
d=c
k=i
g:l=k&255
if l!=8{goto h
}
o=d
i:e=l0+z
D=int32(*_u8(a,uint32(e)+8))
if D==6{goto j
}
f=Fn13649(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if f==0{goto a
}
b=f
p=f
k:q= *_i32(a,uint32(o))
G= *_i32(a,uint32(q)+20)
H= *_i32(a,uint32(G)+44)
m.T0[H].(func(*base.Module,int32,int32,int32))(m,q,p,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if b==0{goto a
}
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{goto a
}
K= *_i32(a,uint32(b))
r=K-1
*_i32(a,uint32(b))=r
if r!=0{goto a
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
a:N= *_i32(a,uint32(l1)+8)
g=l0+N
O=int32(*_u8(a,uint32(g)+9))
if O==0{goto c
}
s= *_i32(a,uint32(g))
P= *_i32(a,uint32(s))
t=P-1
*_i32(a,uint32(s))=t
if t!=0{goto c
}
Q= *_i32(a,uint32(g))
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c:S= *_i32(a,uint32(l1)+4)
h=l0+S
T=int32(*_u8(a,uint32(h)+9))
if T==0{goto d
}
u= *_i32(a,uint32(h))
U= *_i32(a,uint32(u))
v=U-1
*_i32(a,uint32(u))=v
if v!=0{goto d
}
V= *_i32(a,uint32(h))
Fn13802(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
d:X= *_i32(a,uint32(l0))
Y=m.G0
m.G0=Y+32
return X+28
e:base.Wasm_trap_unreachable()
for{}
f:j= *_i32(a,uint32(c))
B=int32(*_u8(a,uint32(j)+8))
d=j
k=B
goto g
h:if l!=10{goto a
}
n= *_i32(a,uint32(d))
C=int32(*_u8(a,uint32(n)+16))
if C!=8{goto a
}
o=n+8
goto i
j:E= *_i32(a,uint32(e))
b=0
p=E
goto k
b:return 0
}
func Fn12844(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,i,x,d,j,k,y,b,l,n,o,z,p,e int32
var q,A,B,f,C,D,c,E,F,G,H,g,I,J,r,K int32
var L,N,O,h,P,s,Q,t,R,S,T,U int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
d=l0+x
j=int32(*_u8(a,uint32(d)+8))
if j==12{goto f
}
b=d
l=j
g:n=l&255
if n!=8{goto h
}
p=b
i:e= *_i32(a,uint32(p))
q= *_i32(a,uint32(i))
A= *_i32(a,uint32(l0)+40)
B= *_i32(a,uint32(l1)+16)
f=A+B
C= *_i32(a,uint32(e)+20)
D= *_i32(a,uint32(C)+36)
c=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,q,2,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{goto j
}
Fn12845(m,e,q,f,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:O= *_i32(a,uint32(l1)+4)
h=l0+O
P=int32(*_u8(a,uint32(h)+9))
if P==0{goto c
}
s= *_i32(a,uint32(h))
Q= *_i32(a,uint32(s))
t=Q-1
*_i32(a,uint32(s))=t
if t!=0{goto c
}
R= *_i32(a,uint32(h))
Fn13802(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:T= *_i32(a,uint32(l0))
U=m.G0
m.G0=U+32
return T+28
e:base.Wasm_trap_unreachable()
for{}
d:Fn12307(m,b,i,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
f:k= *_i32(a,uint32(d))
y=int32(*_u8(a,uint32(k)+8))
b=k
l=y
goto g
h:if n!=10{goto d
}
o= *_i32(a,uint32(b))
z=int32(*_u8(a,uint32(o)+16))
if z!=8{goto d
}
p=o+8
goto i
a:return 0
j:F=int32(*_u8(a,uint32(c)+8))
if F==15{goto k
}
g= *_i32(a,uint32(f)+8)
if g==0{goto l
}
J= *_i32(a,uint32(g)+28)
if J&33554431!=0{goto m
}
r=0
n:Fn12419(m,c,r,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
k:G=int32(*_u8(a,uint32(l1)+27))
if G==0{goto b
}
H= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+H)+8)=1
goto b
l:Fn12419(m,c,0,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
m:r=g
goto n
}
func Fn13007(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,c,r,s,t,u,v,b,w,d,x,g,y,h,z int32
var A,B,C,i,D,j,E,F,k,l,G,H,I,n,o,J int32
var p,K,L,e int32
_,_=E,H
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(l1)+8)
c=l0+q
r=int32(*_u8(a,uint32(c)+8))
if r==7{goto e
}
Fn13006(m,c,f,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=0
f:w= *_i32(a,uint32(l1)+8)
d=l0+w
x=int32(*_u8(a,uint32(d)+9))
if x==0{goto b
}
g= *_i32(a,uint32(d))
y= *_i32(a,uint32(g))
h=y-1
*_i32(a,uint32(g))=h
if h!=0{goto b
}
z= *_i32(a,uint32(d))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B= *(*int32)(unsafe.Add(a,_consts[6]))
if B!=0{goto g
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto h
}
if b!=0{goto i
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[120]))
k=F-1
*(*int32)(unsafe.Add(a,_consts[120]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:G=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if G==1{p=l
goto c
}
e=l
d:return e
e:s= *_i32(a,uint32(c))
t=Fn13005(m,s,f,l0)
a=m.M
u=m.ExcPending
if u==0{b=t
goto f
}
a:return 0
g:C= *_i32(a,uint32(l0))
return C
c:K=Fn12112(m,l0,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=K
goto d
l:if b==0{goto m
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[120]))
n=I-1
*(*int32)(unsafe.Add(a,_consts[120]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto n
}
o:J=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if J!=1{e=o
goto d
}
p=o
goto c
h:if i==34{goto l
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto p
}
j=2
q: *_i32(a,uint32(l0+D)+8)=j
return l1+28
p:j=3
goto q
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[120]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[120]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn13009(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,f,c,r,s,t,u,v,b,w,d,x,g,y,h,z int32
var A,B,C,i,D,j,E,F,k,l,G,H,I,n,o,J int32
var p,K,L,e int32
_,_=E,H
*_i32(a,uint32(l0))=l1
q= *_i32(a,uint32(l1)+4)
f=l0+q
c= *_i32(a,uint32(l1)+8)
r=int32(*_u8(a,uint32(c)+8))
if r==7{goto e
}
Fn13006(m,c,f,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=0
f:w= *_i32(a,uint32(l1)+4)
d=l0+w
x=int32(*_u8(a,uint32(d)+9))
if x==0{goto b
}
g= *_i32(a,uint32(d))
y= *_i32(a,uint32(g))
h=y-1
*_i32(a,uint32(g))=h
if h!=0{goto b
}
z= *_i32(a,uint32(d))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B= *(*int32)(unsafe.Add(a,_consts[6]))
if B!=0{goto g
}
i=int32(*_u8(a,uint32(l1)+27))
if i!=18{goto h
}
if b!=0{goto i
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[120]))
k=F-1
*(*int32)(unsafe.Add(a,_consts[120]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:G=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if G==1{p=l
goto c
}
e=l
d:return e
e:s= *_i32(a,uint32(c))
t=Fn13005(m,s,f,l0)
a=m.M
u=m.ExcPending
if u==0{b=t
goto f
}
a:return 0
g:C= *_i32(a,uint32(l0))
return C
c:K=Fn12112(m,l0,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=K
goto d
l:if b==0{goto m
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[120]))
n=I-1
*(*int32)(unsafe.Add(a,_consts[120]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto n
}
o:J=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
if J!=1{e=o
goto d
}
p=o
goto c
h:if i==34{goto l
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto p
}
j=2
q: *_i32(a,uint32(l0+D)+8)=j
return l1+28
p:j=3
goto q
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[120]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[120]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn13155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,e,C,f,l,n,o,D,i,E,b,F,G,p,H,q int32
var I,r,s,g,J,t,j,c,u,v,w,K,k,x,L,h int32
var N,y,O,z,P,Q,R,S,T,A int32
var d,U,V,W int64
B= *_i32(a,uint32(l1)+8)
e=l0+B
C= *_i32(a,uint32(l1)+4)
f=l0+C
l=int32(*_u8(a,uint32(f)+8))
if l!=7{goto f
}
i=f
g:E=int32(*_u8(a,uint32(e)+8))
if E!=4{goto h
}
d= *_i64(a,uint32(e))
b= *_i32(a,uint32(i))
F=int32(*_u8(a,uint32(b)+8))
if F&4!=0{goto i
}
q= *_i32(a,uint32(b)+16)
I= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(q+(I|base.I32_wrap_i64(d))<<2))
if r!= -1{goto j
}
k:j=0
l:if j==0{goto a
}
c=j
m:u= *_i32(a,uint32(c)+8)
if u&65280==0{h=c
goto d
}
if u&255==10{goto n
}
k=c
o:x= *_i32(a,uint32(k))
L= *_i32(a,uint32(x))
*_i32(a,uint32(x))=L+1
h=k
d:W= *_i64(a,uint32(h))
N= *_i32(a,uint32(l1)+12)
y=l0+N
O= *_i32(a,uint32(h)+8)
*_i32(a,uint32(y)+8)=O
*_i64(a,uint32(y))=W
A=l1
p:return A+28
b:T= *_i32(a,uint32(l0))
A=T
goto p
a:R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=1
*_i32(a,uint32(l0))=l1
Fn12073(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
goto b
h: *_i32(a,uint32(l0))=l1
Fn12572(m,i,e,14,l1,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
goto b
e: *_i32(a,uint32(l0))=l1
Fn12576(m,z,e,l1,l0)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
goto b
f:if l!=10{z=f
goto e
}
n= *_i32(a,uint32(f))
o=n+8
D=int32(*_u8(a,uint32(n)+16))
if D!=7{z=o
goto e
}
i=o
goto g
i:U=int64(*_u32(a,uint32(b)+20))
if uint64(U)<=uint64(d){goto a
}
G= *_i32(a,uint32(b)+16)
p=G+base.I32_wrap_i64(d)<<4
H=int32(*_u8(a,uint32(p)+8))
if H!=0{c=p
goto m
}
goto a
j:s=r
q:g=s+q
V= *_i64(a,uint32(g)+16)
if V!=d{goto r
}
J= *_i32(a,uint32(g)+24)
if J==0{j=g
goto l
}
r:t= *_i32(a,uint32(g)+12)
if t!= -1{s=t
goto q
}
goto k
n:v= *_i32(a,uint32(c))
w=v+8
K=int32(*_u8(a,uint32(v)+17))
if K==0{h=w
goto d
}
k=w
goto o
c:return 0
}
func Fn13881(m*base.Module){a:=m.M
var j,b,k,l,n,c,o,p,q,f,r,s,t,d,u,g int32
var v,w,x,y,h,z,A,B,C,D,i,E,F,e,G,H int32
var I,J int64
_,_,_=n,p,D
j=m.G0
b=j-48
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[6]))
l= *_i32(a,uint32(k)+16)
if l==28091176{goto c
}
n=28089824
c= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=0
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=c
o= *(*int32)(unsafe.Add(a,_consts[122]))
*_i32(a,uint32(b)+40)=o
I= *(*int64)(unsafe.Add(a,_consts[123]))
*_i64(a,uint32(b)+32)=I
p=Fn13753(m,28089696,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
*(*int32)(unsafe.Add(a,_consts[122]))=f
r=Fn12020(m,f,b+32,b,1,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
*(*int32)(unsafe.Add(a,_consts[6]))=c
b:C=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
if C!=0{goto c
}
D=28089696
i= *(*int32)(unsafe.Add(a,_consts[124]))
if i<=0{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[125]))
F= *(*int32)(unsafe.Add(a,_consts[126]))
e=E+F*(i-1)
g:if e!=0{J= *_i64(a,uint32(e))
G= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[122]))=G
*(*int64)(unsafe.Add(a,_consts[123]))=J
H= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=H-1
}
c:m.G0=b+48
return
a:return
e:Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[6]))
if d!=0{goto h
}
i:y= *_i32(a,uint32(c))
h=y-1
*_i32(a,uint32(c))=h
if h==0{goto j
}
A= *_i32(a,uint32(c)+4)
if A&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:u= *_i32(a,uint32(d))
g=u-1
*_i32(a,uint32(d))=g
if g==0{goto k
}
w= *_i32(a,uint32(d)+4)
if w&-1008!=0{goto d
}
Fn13207(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[6]))=0
goto i
k:Fn13596(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
j:Fn13596(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:e=0
goto g
}
func Fn13944(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,o,p,e,q,i,r,b,j,f,s,t,g,u,v,d int32
var w,x,k,l,y,z,h,n,A int32
c= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(c)+56)
switch o{case 0:goto b
case 1:goto f
case 2:goto g
default:}
c: *_i32(a,uint32(c)+56)=1
return 0
f:b= *_i32(a,uint32(c)+48)
j= *_i32(a,uint32(b)+16)
f=j+l2
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto d
}
t= *_i32(a,uint32(b))
if t!=1{goto d
}
g=Fn11468(m,b,1,f,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=f
v= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=v& -513
h=g
e:n=h+20
if l2!=0{goto h
}
i:A=0
*_u8(a,uint32(n+f))=uint8(A)
*_i32(a,uint32(c)+48)=h
goto c
b:e=Fn11413(m,(l2+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(e)+16)=l2
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
i=e+20
if l2!=0{goto j
}
k:r=0
*_u8(a,uint32(l2+i))=uint8(r)
*_i32(a,uint32(c)+48)=e
goto c
g:Fn13945(m,c)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return 0
j:base.MemoryCopy(m,i,l1,l2)
goto k
d:d=Fn11413(m,(f+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d))=644245094401
*_i64(a,uint32(d)+8)=0
x= *_i32(a,uint32(b)+16)
k=x+1
if k!=0{goto l
}
m:y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{h=d
goto e
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=z-1
h=d
goto e
l:l=20
base.MemoryCopy(m,d+l,b+l,k)
goto m
h:base.MemoryCopy(m,n+j,l1,l2)
goto i
}
func Fn14175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,p,O,q,r,s,P,t,u,v,w,Q,b,R,S,T int32
var x,y,z,f,A,B,d,g,h,i,e,C,c,U,V,D int32
var j,E,k,F,G,H,I,W int32
var J,K,l,X,L,n,Y,N int64
o=0
p=l3<<3
O= *_i32(a,uint32(l5))
if O!=0{goto b
}
b=0
c:if l1!=0{goto d
}
e:if b==0{goto a
}
if l0==0{goto f
}
x=l0
g:if l3==0{goto a
}
y=0
z=y
K=0
f=o
A=o
h:if 0<l2{goto i
}
B=f
j:d=z
l=K
g=p
h=l3-1
i=0
e=A
k:C=8
if uint32(C)<=uint32(g){goto l
}
c=g
m:if d<c{goto n
}
D=d
n=l
j=e
o:if y<l4{goto p
}
E=i
q:k= -1
Y=n&base.I64_extend_i32_u(int32(int64(k<<(uint(c)%32))^int64(k)))
*_u8(a,uint32(x+B*l3+E))=uint8(Y)
F=1
G=D-c
N=int64(uint64(n)>>(uint(base.I64_extend_i32_u(c))%64))
H=h-F
if H!=k{d=G
l=N
g=g-c
h=H
i=i+F
e=j
goto k
}
I=f+1
if I!=b{z=G
K=N
f=I
A=j
goto h
}
a:return
b:q= *_i32(a,uint32(l5))
if q==0{goto r
}
r=q-1
s=r*28
P= *_i32(a,uint32(l5)+12)
t= *_i32(a,uint32(P+r<<2))
if t!=0{goto s
}
u=s
t:v=u
u:w=1
Q=base.I32_div_u_s(v-w,p)
b=Q+w
goto c
r:v=0
goto u
s:u=s-base.I32_clz(t)+32
goto t
d: *_i32(a,uint32(l1))=b
goto e
v:Fn14151(m)
a=m.M
W=m.ExcPending
if W!=0{goto w
}
base.Wasm_trap_unreachable()
for{}
f:J=base.I64_extend_i32_u(b)*base.I64_extend_i32_u(l3)
if base.I32_wrap_i64(int64(uint64(J)>>32))!=0{goto v
}
R= *(*int32)(unsafe.Add(a,_consts[127]))
S=m.T0[R].(func(*base.Module,int32)int32)(m,base.I32_wrap_i64(J))
a=m.M
T=m.ExcPending
if T==0{x=S
goto g
}
w:return
i:B=b+(f^ -1)
goto j
l:c=C
goto m
n:U= *_i32(a,uint32(l5))
if e<U{goto x
}
L=0
y:D=d+28
n=L<<(uint(base.I64_extend_i32_u(d))%64)|l
j=e+1
goto o
x:V= *_i32(a,uint32(l5)+12)
X=int64(*_u32(a,uint32(V+e<<2)))
L=X
goto y
p:E=h
goto q
}
func Fn14206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,G,H,I,J,k,l,n,o,p,q,r int64
var K,L,b,c,s,t,u,v,N,O,d,w,x,P,y,Q int32
var e,f,R,z,A,S,T,g,B,C,U,D,V,h,i,W int32
var E,F int32
j=0
if 0<l2{goto d
}
e:N= *_i32(a,uint32(l0))
if l2<N{goto f
}
g:y=0
*_i32(a,uint32(l0)+8)=y
*_i32(a,uint32(l0))=l2
if y<l2{goto h
}
if l2!=0{goto a
}
i: *_i32(a,uint32(l0)+8)=0
a:S= *_i32(a,uint32(l1))
if l2<S{goto j
}
k:D=0
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1))=l2
if D<l2{goto l
}
if l2!=0{goto b
}
c: *_i32(a,uint32(l1)+8)=0
b:return
d:G= *_i64(a,uint32(l3)+24)
H= *_i64(a,uint32(l3)+16)
I= *_i64(a,uint32(l3)+8)
J= *_i64(a,uint32(l3))
K= *_i32(a,uint32(l1)+12)
L= *_i32(a,uint32(l0)+12)
b=K
c=L
k=j
s=l2
l=j
m:n=int64(*_u32(a,uint32(c)))
o=int64(*_u32(a,uint32(b)))
p=J*n+k+I*o
t=268435455
*_i32(a,uint32(c))=base.I32_wrap_i64(p)&t
q=H*n+l+o*G
*_i32(a,uint32(b))=base.I32_wrap_i64(q)&t
r=28
u=4
v=s-1
if v!=0{b=b+u
c=c+u
k=p>>(uint(r)%64)
s=v
l=q>>(uint(r)%64)
goto m
}
goto e
f:O= *_i32(a,uint32(l0)+12)
d=O+l2<<2
w=l2
n: *_i32(a,uint32(d))=0
x=w+1
P= *_i32(a,uint32(l0))
if x<P{d=d+4
w=x
goto n
}
goto g
h:Q= *_i32(a,uint32(l0)+12)
e=Q+l2<<2-4
f=l2+1
o:R= *_i32(a,uint32(e))
if R!=0{goto a
}
*_i32(a,uint32(l0))=f-2
z=1
A=f-z
if z<A{e=e-4
f=A
goto o
}
goto i
j:T= *_i32(a,uint32(l1)+12)
g=T+l2<<2
B=l2
p: *_i32(a,uint32(g))=0
C=B+1
U= *_i32(a,uint32(l1))
if C<U{g=g+4
B=C
goto p
}
goto k
l:V= *_i32(a,uint32(l1)+12)
h=V+l2<<2-4
i=l2+1
q:W= *_i32(a,uint32(h))
if W!=0{goto b
}
*_i32(a,uint32(l1))=i-2
E=1
F=i-E
if E<F{h=h-4
i=F
goto q
}
goto c
goto c
}
func Fn14310(m*base.Module){a:=m.M
var H,b,I,J,c,q,r,s,t,u,v,K,w,x,d,L int32
var N,O,P,y,z,e,Q,R,l,S,T,j,U,A,f,V int32
var W,n,X,g,Y,Z,o,aa,ab,B,ac,C,ad,ae,h,k int32
var i,p,D,E int32
var F,af,G int64
_,_=N,P
H=m.G0
b=H-16
m.G0=b
I= *(*int32)(unsafe.Add(a,_consts[128]))
J= *_i32(a,uint32(I+8))
F= *(*int64)(unsafe.Add(a,_consts[129]))
if F<=0{goto c
}
c=base.I32_wrap_i64(F)
d:q= *(*int32)(unsafe.Add(a,_consts[130]))
if q==0{goto e
}
u=q
f:if uint32(J)<uint32(u){goto b
}
v= *(*int32)(unsafe.Add(a,_consts[131]))
if v!=0{goto g
}
w=0
h:if w==0{goto b
}
x=m.Gophper.Fn_collect(m)
a=m.M
d=Fn11474(m,x)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto i
}
P=m.Gophper.Fn_take(m,d,x)
a=m.M
y=0
*_i32(a,uint32(b)+12)=y
z=4
*_i32(a,uint32(b)+8)=d+z
*_i32(a,uint32(b)+4)=d
e=b+z
Q=int32(*_u8(a,uint32(e)+8))
if Q==y{goto j
}
k:S=1
*_u8(a,uint32(e)+8)=uint8(S)
j=0
l:U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=U+j*12
if j!=0{goto m
}
n:Fn11415(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[128]))
h= *_i32(a,uint32(ae+8))
if uint32(h)<=8388608{goto o
}
k=h
p:if uint32(h)<uint32(c){goto q
}
i=0
r:if uint32(k)<uint32(i){goto s
}
p=i
t:if uint32(i)<1048576{goto u
}
D=p
v:if uint32(i)<=uint32(k){goto w
}
E=p
x: *(*int32)(unsafe.Add(a,_consts[130]))=E+h
b:m.G0=b+16
return
c:c= -1
goto d
e:r=16777217
if uint32(r)<=uint32(c){goto y
}
s=c
z:t=int32(uint32(s)>>1)
*(*int32)(unsafe.Add(a,_consts[130]))=t
u=t
goto f
y:s=r
goto z
g:K= *_i32(a,uint32(v)+24)
w=base.B2i32(K!=0)
goto h
a:return
i:N=m.Gophper.Fn_take(m,b+3,int32(0))
a=m.M
Fn14318(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
A:T= *_i32(a,uint32(l))
*_i32(a,uint32(e))=l+4
j=T
goto l
j:R= *_i32(a,uint32(e)+4)
l= *_i32(a,uint32(e))
if 3<uint32(R-l){goto A
}
goto k
m:A=j
B:f=b+4
V=int32(*_u8(a,uint32(f)+8))
if V==0{goto C
}
D:X=1
*_u8(a,uint32(f)+8)=uint8(X)
G=0
E:g=b+4
Y=int32(*_u8(a,uint32(g)+8))
if Y==0{goto F
}
G:aa=1
*_u8(a,uint32(g)+8)=uint8(aa)
B=0
H:Fn14331(m,G,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
C=A-1
if C!=0{A=C
goto B
}
goto n
I:af= *_i64(a,uint32(n))
*_i32(a,uint32(f))=n+8
G=af
goto E
C:W= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f))
if 7<uint32(W-n){goto I
}
goto D
J:ab= *_i32(a,uint32(o))
*_i32(a,uint32(g))=o+4
B=ab
goto H
F:Z= *_i32(a,uint32(g)+4)
o= *_i32(a,uint32(g))
if 3<uint32(Z-o){goto J
}
goto G
o:k=8388608
goto p
q:i=int32(uint32(c-h)>>1)
goto r
s:p=k
goto t
u:D=1048576
goto v
w:E=D
goto x
}
func Fn14396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,P,w,x,Q,d,f,g,y,R,h,z,i,A,j,S int32
var T,b,U,V,B,W,X,k,Y,l,n,C,Z,D,aa,ab int32
var E,F,ac,ad,G,ae,af,ag,H,ah,ai,I,aj,e,o,p int32
var J,ak,q,K,r,L,s,al,am,c,an,ao,N,ap,aq,t int32
var ar,u,v,as,at int32
if l2==0{goto b
}
O= *_i32(a,uint32(l0)+156)
if O!=0{goto e
}
w=1
f:x= *_i32(a,uint32(l0)+124)
Q= *_i32(a,uint32(l0)+120)
if x==Q{goto g
}
l=x
h: *_i32(a,uint32(l0)+124)=l+4
n= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l))=n
C=0
if C<=n{goto i
}
D=C
j: *_i32(a,uint32(l0)+140)=D
b:aa= *_i32(a,uint32(l1))
if aa==8{goto k
}
af=Fn14392(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto l
}
H=1
ah=Fn14393(m,l0,9510599,H,0,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto m
}
n:return 0
o: *_i32(a,uint32(l0))=1
return 0
e:P= *_i32(a,uint32(l0)+176)
w=base.B2i32(P!=0)
goto f
g:d=l0+116
f=l0+124
g=l0+120
y=0
R= *_i32(a,uint32(g))
h= *_i32(a,uint32(d))
z=R-h
if 1073741822<z{k=y
goto c
}
i=1
A=z<<(uint(i)%32)
if uint32(A)<=uint32(i){goto p
}
j=A
q:if h!=0{goto r
}
T=Fn38022(m,j)
a=m.M
b=T
s:if b==0{k=y
goto c
}
U= *_i32(a,uint32(f))
V= *_i32(a,uint32(d))
*_i32(a,uint32(f))=b+(U-V)
B=1
W= *_i32(a,uint32(g))
X= *_i32(a,uint32(d))
*_i32(a,uint32(g))=b+(W-X)<<(uint(B)%32)
*_i32(a,uint32(d))=b
k=B
c:if k==0{goto o
}
Y= *_i32(a,uint32(f))
l=Y
goto h
p:j=i
goto q
r:S=Fn38025(m,h,j)
a=m.M
b=S
goto s
i:if w==0{goto b
}
Z= *_i32(a,uint32(l0)+68)
D=Z+n
goto j
k:ab= *_i32(a,uint32(l0)+124)
E=4
F=ab-E
ac= *_i32(a,uint32(F))
*_i32(a,uint32(l0)+140)=ac
*_i32(a,uint32(l0)+124)=F
ad= *_i32(a,uint32(l0)+92)
G=ad-E
*_i32(a,uint32(l0)+92)=G
ae= *_i32(a,uint32(G))
*_i32(a,uint32(l0)+96)=ae
return 1
a:return 0
l:return 0
m:I= *_i32(a,uint32(l0)+92)
aj= *_i32(a,uint32(l0)+88)
if I==aj{goto t
}
u=I
u: *_i32(a,uint32(u))=12
*_i32(a,uint32(l0)+92)=u+4
v=0
as=Fn14391(m,l0,l1,v,1,v,v)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return as
v: *_i32(a,uint32(l0))=1
goto n
t:e=l0+84
o=l0+92
p=l0+88
J=0
ak= *_i32(a,uint32(p))
q= *_i32(a,uint32(e))
K=ak-q
if 1073741822<K{t=J
goto d
}
r=1
L=K<<(uint(r)%32)
if uint32(L)<=uint32(r){goto w
}
s=L
x:if q!=0{goto y
}
am=Fn38022(m,s)
a=m.M
c=am
z:if c==0{t=J
goto d
}
an= *_i32(a,uint32(o))
ao= *_i32(a,uint32(e))
*_i32(a,uint32(o))=c+(an-ao)
N=1
ap= *_i32(a,uint32(p))
aq= *_i32(a,uint32(e))
*_i32(a,uint32(p))=c+(ap-aq)<<(uint(N)%32)
*_i32(a,uint32(e))=c
t=N
d:if t==0{goto v
}
ar= *_i32(a,uint32(o))
u=ar
goto u
w:s=r
goto x
y:al=Fn38025(m,q,s)
a=m.M
c=al
goto z
}
func Fn15281(m*base.Module,l0 int32,l1 int32){c:=m.M
var w,e,x,d,n,y,o,a,p,q,r,s,t,i,z,f int32
var A,B,C,D,j,k,E,g,F,u,l,v,b,h,G,H int32
var I,J int32
w=m.G0
e=w-32
m.G0=e
x= *(*int32)(unsafe.Add(c,uint32(l0)+84))
if x!=0{goto c
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+36))
n= *(*int32)(unsafe.Add(c,uint32(d)+16))
y= *(*int32)(unsafe.Add(c,uint32(d)+20))
if uint32(n)<uint32(y){goto j
}
f= *(*int32)(unsafe.Add(c,uint32(d)))
if f==0{goto c
}
A= *(*int32)(unsafe.Add(c,uint32(f)+12))
if A==0{goto c
}
B= *(*int32)(unsafe.Add(c,uint32(d)+12))
*(*int32)(unsafe.Add(c,uint32(e)+28))=64
C=Fn15126(m,f,e+28,1)
c=m.M
D=m.ExcPending
if D!=0{goto d
}
j= *(*int32)(unsafe.Add(c,uint32(f)+16))
if j==0{goto e
}
if d==0{goto e
}
k= *(*int32)(unsafe.Add(c,uint32(j)))
*(*int32)(unsafe.Add(c,uint32(d)+12))=k
*(*int32)(unsafe.Add(c,uint32(d)+16))=n-B+k
E= *(*int32)(unsafe.Add(c,uint32(j)+8))
*(*int32)(unsafe.Add(c,uint32(d)+20))=k+E
e:if C!=0{goto k
}
H= *(*int32)(unsafe.Add(c,uint32(d)+16))
I= *(*int32)(unsafe.Add(c,uint32(d)+20))
if uint32(I)<=uint32(H){goto c
}
Fn15278(m,l0,1,9285026)
c=m.M
J=m.ExcPending
if J!=0{goto d
}
c:m.G0=e+32
return
j:switch l1-1{case 0:goto l
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto m
case 3:goto n
case 4:goto o
case 5:o=8883099
goto p
case 6:goto q
case 7:goto r
case 8:goto s
case 17:goto t
case 18:goto u
case 19:goto v
case 20:goto w
case 22:goto x
case 23:goto y
case 24:goto z
case 31:goto A
case 32:goto B
case 33:goto C
case 35,36:goto D
case 37:goto E
case 38:goto F
case 42:goto G
case 43:goto H
case 45:goto I
case 47:goto J
case 48:goto K
case 49:goto L
case 50:goto M
case 51:goto N
case 53:goto O
case 54:goto P
case 55:goto Q
case 56:goto R
case 58:goto S
case 59:goto T
case 60:goto U
case 61:goto V
case 63:goto W
case 66:goto X
case 68:goto Y
case 69:goto Z
case 70:goto aa
case 72:goto ab
case 73:goto ac
case 74:goto ad
case 77:goto ae
case 78:goto af
case 79:goto ag
case 80:goto ah
case 81:goto ai
case 82:goto aj
case 83:goto ak
case 84:goto al
case 85:goto am
case 87:goto an
case 88:goto ao
case 91:goto ap
case 94:goto aq
case 95:goto ar
case 109:goto as
case 113:goto at
case 114:goto f
case 115:goto au
case 116:goto av
case 117:goto aw
default:}
switch l1-1500{case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8:goto aF
case 9:goto aG
case 10:goto aH
case 11:goto aI
case 12:goto aJ
case 13:goto aK
case 14:goto aL
case 15:goto f
case 16:goto aM
case 17:goto aN
case 18:goto aO
case 19:goto aP
case 20:goto aQ
case 21:goto aR
case 22:goto aS
case 23:goto aT
case 24:goto aU
case 25:goto aV
case 26:goto aW
case 27:goto aX
case 28:goto aY
case 29:goto aZ
case 30:goto a0
case 31:goto a1
case 32:goto a2
case 33:goto a3
case 34:goto a4
case 35:goto a5
case 36:goto a6
case 37:goto a7
case 38:goto a8
case 39:goto a9
case 40:goto ba
case 41:goto bb
case 42:goto bc
case 43:goto bd
case 44:goto be
case 45:goto bf
case 46:goto bg
case 47:goto bh
case 48:goto bi
case 49:goto bj
case 50:goto bk
case 51:goto bl
case 52:goto bm
case 53:goto bn
case 54:goto bo
case 55:goto bp
case 56:goto bq
case 57:goto br
default:}
m:o=8965022
p:a=o
a:p= *(*int32)(unsafe.Add(c,uint32(l0)+32))
*(*int32)(unsafe.Add(c,uint32(e)))=a
if p!=0{goto bs
}
q=1
bt:r=3
if p!=0{goto bu
}
s=r
bv:if l1!=32{goto bw
}
t=s
bx:i=0
Fn15275(m,l0,q,l1,t,i,i,i,i,9742251,e)
c=m.M
z=m.ExcPending
if z!=0{goto d
}
goto c
br:a=8787806
goto a
bq:a=8409473
goto a
bp:a=8901728
goto a
bo:a=8901802
goto a
bn:a=8806164
goto a
bm:a=9045684
goto a
bl:a=9039155
goto a
bk:a=8512433
goto a
bj:a=8647886
goto a
bi:a=8794115
goto a
bh:a=8452425
goto a
bg:a=8647964
goto a
bf:a=8647644
goto a
be:a=8645848
goto a
bd:a=8396465
goto a
bc:a=8807967
goto a
bb:a=8453898
goto a
ba:a=8546509
goto a
a9:a=8808976
goto a
a8:a=8778283
goto a
a7:a=8959337
goto a
a6:a=8925436
goto a
a5:a=9027454
goto a
a4:a=8545182
goto a
a3:a=8730351
goto a
a2:a=9032687
goto a
a1:a=8394202
goto a
a0:a=8400999
goto a
aZ:a=9035292
goto a
aY:a=8992767
goto a
aX:a=8994910
goto a
aW:a=8954023
goto a
aV:a=8645244
goto a
aU:a=8400506
goto a
aT:a=8992791
goto a
aS:a=8778210
goto a
aR:a=8842196
goto a
aQ:a=8825046
goto a
aP:a=8572677
goto a
aO:a=8592207
goto a
aN:a=8401125
goto a
aM:a=8644837
goto a
aL:a=8796114
goto a
aK:a=8544986
goto a
aJ:a=8959873
goto a
aI:a=8545393
goto a
aH:a=8533453
goto a
aG:a=8646801
goto a
aF:a=9074315
goto a
aE:a=8586881
goto a
aD:a=9065352
goto a
aC:a=8398486
goto a
aB:a=8965354
goto a
aA:a=8638062
goto a
az:a=8953029
goto a
ay:a=9067831
goto a
ax:a=8649245
goto a
s:a=8661031
goto a
A:a=8857146
goto a
av:a=8396496
goto a
au:a=8597662
goto a
f:a=8487519
goto a
at:a=9074777
goto a
ah:a=8856671
goto a
as:a=8842295
goto a
ar:a=8741849
goto a
am:a=8807405
goto a
al:a=9076110
goto a
o:a=8488001
goto a
n:a=8394469
goto a
ae:a=9572346
goto a
af:a=8938641
goto a
B:a=9599145
goto a
C:a=9581444
goto a
ad:a=9576886
goto a
ac:a=9002826
goto a
U:a=9039574
goto a
x:a=9577189
goto a
ai:a=8926623
goto a
R:a=9038780
goto a
Q:a=9051539
goto a
S:a=9048598
goto a
aq:a=9038396
goto a
T:a=8507841
goto a
aw:a=8507981
goto a
aj:a=9038705
goto a
ab:a=9576873
goto a
w:a=8507920
goto a
P:a=9038859
goto a
O:a=9038897
goto a
Y:a=9038742
goto a
N:a=9038819
goto a
M:a=8730860
goto a
X:a=8730820
goto a
L:a=8730778
goto a
ap:a=9023870
goto a
ak:a=9051353
goto a
K:a=8731552
goto a
J:a=8913724
goto a
W:a=8939402
goto a
I:a=8937370
goto a
ag:a=9525911
goto a
aa:a=8845089
goto a
Z:a=8845402
goto a
V:a=8482982
goto a
H:a=9038962
goto a
G:a=9038932
goto a
E:a=8580054
goto a
F:a=9039038
goto a
an:a=8507878
goto a
D:a=9039009
goto a
ao:a=8690002
goto a
z:a=9577214
goto a
y:a=8938179
goto a
v:a=8836639
goto a
u:a=8836601
goto a
t:a=8487946
goto a
l:a=8647430
goto a
r:a=8884539
goto a
q:a=8883134
goto a
bs:q=5
goto bt
bu:s=2
goto bv
bw:t=r
goto bx
d:return
k:g= *(*int32)(unsafe.Add(c,uint32(f)+28))
switch g-1524{case 0:goto by
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto g
case 19:l=2
goto h
default:}
if g!=1500{goto g
}
by:F= *(*int32)(unsafe.Add(c,uint32(l0)+104))
if F!=0{goto bz
}
u=1
bA:l=u
h:switch g-1{case 0:goto bB
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto bC
case 3:goto bD
case 4:goto bE
case 5:v=8883099
goto bF
case 6:goto bG
case 7:goto bH
case 8:goto bI
case 17:goto bJ
case 18:goto bK
case 19:goto bL
case 20:goto bM
case 22:goto bN
case 23:goto bO
case 24:goto bP
case 31:goto bQ
case 32:goto bR
case 33:goto bS
case 35,36:goto bT
case 37:goto bU
case 38:goto bV
case 42:goto bW
case 43:goto bX
case 45:goto bY
case 47:goto bZ
case 48:goto b0
case 49:goto b1
case 50:goto b2
case 51:goto b3
case 53:goto b4
case 54:goto b5
case 55:goto b6
case 56:goto b7
case 58:goto b8
case 59:goto b9
case 60:goto ca
case 61:goto cb
case 63:goto cc
case 66:goto cd
case 68:goto ce
case 69:goto cf
case 70:goto cg
case 72:goto ch
case 73:goto ci
case 74:goto cj
case 77:goto ck
case 78:goto cl
case 79:goto cm
case 80:goto cn
case 81:goto co
case 82:goto cp
case 83:goto cq
case 84:goto cr
case 85:goto cs
case 87:goto ct
case 88:goto cu
case 91:goto cv
case 94:goto cw
case 95:goto cx
case 109:goto cy
case 113:goto cz
case 114:goto i
case 115:goto cA
case 116:goto cB
case 117:goto cC
default:}
switch g-1500{case 0:goto cD
case 1:goto cE
case 2:goto cF
case 3:goto cG
case 4:goto cH
case 5:goto cI
case 6:goto cJ
case 7:goto cK
case 8:goto cL
case 9:goto cM
case 10:goto cN
case 11:goto cO
case 12:goto cP
case 13:goto cQ
case 14:goto cR
case 15:goto i
case 16:goto cS
case 17:goto cT
case 18:goto cU
case 19:goto cV
case 20:goto cW
case 21:goto cX
case 22:goto cY
case 23:goto cZ
case 24:goto c0
case 25:goto c1
case 26:goto c2
case 27:goto c3
case 28:goto c4
case 29:goto c5
case 30:goto c6
case 31:goto c7
case 32:goto c8
case 33:goto c9
case 34:goto da
case 35:goto db
case 36:goto dc
case 37:goto dd
case 38:goto de
case 39:goto df
case 40:goto dg
case 41:goto dh
case 42:goto di
case 43:goto dj
case 44:goto dk
case 45:goto dl
case 46:goto dm
case 47:goto dn
case 48:goto do
case 49:goto dp
case 50:goto dq
case 51:goto dr
case 52:goto ds
case 53:goto dt
case 54:goto du
case 55:goto dv
case 56:goto dw
case 57:goto dx
default:}
bC:v=8965022
bF:b=v
b:h=0
*(*int32)(unsafe.Add(c,uint32(e)+20))=h
*(*int32)(unsafe.Add(c,uint32(e)+16))=b
Fn15275(m,l0,8,g,l,h,h,h,h,9742251,e+16)
c=m.M
G=m.ExcPending
if G!=0{goto d
}
goto c
g:l=3
goto h
bz:u=2
goto bA
dx:b=8787806
goto b
dw:b=8409473
goto b
dv:b=8901728
goto b
du:b=8901802
goto b
dt:b=8806164
goto b
ds:b=9045684
goto b
dr:b=9039155
goto b
dq:b=8512433
goto b
dp:b=8647886
goto b
do:b=8794115
goto b
dn:b=8452425
goto b
dm:b=8647964
goto b
dl:b=8647644
goto b
dk:b=8645848
goto b
dj:b=8396465
goto b
di:b=8807967
goto b
dh:b=8453898
goto b
dg:b=8546509
goto b
df:b=8808976
goto b
de:b=8778283
goto b
dd:b=8959337
goto b
dc:b=8925436
goto b
db:b=9027454
goto b
da:b=8545182
goto b
c9:b=8730351
goto b
c8:b=9032687
goto b
c7:b=8394202
goto b
c6:b=8400999
goto b
c5:b=9035292
goto b
c4:b=8992767
goto b
c3:b=8994910
goto b
c2:b=8954023
goto b
c1:b=8645244
goto b
c0:b=8400506
goto b
cZ:b=8992791
goto b
cY:b=8778210
goto b
cX:b=8842196
goto b
cW:b=8825046
goto b
cV:b=8572677
goto b
cU:b=8592207
goto b
cT:b=8401125
goto b
cS:b=8644837
goto b
cR:b=8796114
goto b
cQ:b=8544986
goto b
cP:b=8959873
goto b
cO:b=8545393
goto b
cN:b=8533453
goto b
cM:b=8646801
goto b
cL:b=9074315
goto b
cK:b=8586881
goto b
cJ:b=9065352
goto b
cI:b=8398486
goto b
cH:b=8965354
goto b
cG:b=8638062
goto b
cF:b=8953029
goto b
cE:b=9067831
goto b
cD:b=8649245
goto b
bI:b=8661031
goto b
bQ:b=8857146
goto b
cB:b=8396496
goto b
cA:b=8597662
goto b
i:b=8487519
goto b
cz:b=9074777
goto b
cn:b=8856671
goto b
cy:b=8842295
goto b
cx:b=8741849
goto b
cs:b=8807405
goto b
cr:b=9076110
goto b
bE:b=8488001
goto b
bD:b=8394469
goto b
ck:b=9572346
goto b
cl:b=8938641
goto b
bR:b=9599145
goto b
bS:b=9581444
goto b
cj:b=9576886
goto b
ci:b=9002826
goto b
ca:b=9039574
goto b
bN:b=9577189
goto b
co:b=8926623
goto b
b7:b=9038780
goto b
b6:b=9051539
goto b
b8:b=9048598
goto b
cw:b=9038396
goto b
b9:b=8507841
goto b
cC:b=8507981
goto b
cp:b=9038705
goto b
ch:b=9576873
goto b
bM:b=8507920
goto b
b5:b=9038859
goto b
b4:b=9038897
goto b
ce:b=9038742
goto b
b3:b=9038819
goto b
b2:b=8730860
goto b
cd:b=8730820
goto b
b1:b=8730778
goto b
cv:b=9023870
goto b
cq:b=9051353
goto b
b0:b=8731552
goto b
bZ:b=8913724
goto b
cc:b=8939402
goto b
bY:b=8937370
goto b
cm:b=9525911
goto b
cg:b=8845089
goto b
cf:b=8845402
goto b
cb:b=8482982
goto b
bX:b=9038962
goto b
bW:b=9038932
goto b
bU:b=8580054
goto b
bV:b=9039038
goto b
ct:b=8507878
goto b
bT:b=9039009
goto b
cu:b=8690002
goto b
bP:b=9577214
goto b
bO:b=8938179
goto b
bL:b=8836639
goto b
bK:b=8836601
goto b
bJ:b=8487946
goto b
bB:b=8647430
goto b
bH:b=8884539
goto b
bG:b=8883134
goto b
}
func Fn15329(m*base.Module,l0 int32){a:=m.M
var p,q,d,r,s,t,u,b,v,e,f,w,g,h,x,c int32
var i,y,z,A,B,C,j,D,E,F,k,l,G,n,o,H int32
var I,J int32
if l0==0{goto a
}
p= *_i32(a,uint32(l0)+104)
if p==0{goto c
}
q= *_i32(a,uint32(l0)+12)
if q==0{goto c
}
d= *_i32(a,uint32(l0)+8)
if d==0{goto c
}
r= *_i32(a,uint32(d)+44)
if r==0{goto c
}
s=Fn15531(m,l0+108,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=s&u
c:b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
v= *_i32(a,uint32(b)+60)
if v!=0{goto d
}
e= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(e)+52)
if f&30!=0{goto h
}
g= *_i32(a,uint32(e))
if g==0{goto e
}
h= *_i32(a,uint32(g)+12)
if h==0{goto e
}
x= *_i32(a,uint32(h))
c=x
f:if c==0{goto d
}
i=Fn15578(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(b)+60)=i
if i!=0{goto d
}
Fn15273(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d:A= *_i32(a,uint32(l0)+32)
if A!=0{goto i
}
F= *_i32(a,uint32(l0)+12)
if F==0{goto g
}
k= *_i32(a,uint32(b)+92)
l=k|1
*_i32(a,uint32(b)+92)=l
G= *_i32(a,uint32(l0)+100)
if G!=0{goto j
}
o=l
k:H= *_i32(a,uint32(l0)+356)
if H==0{goto g
}
*_i32(a,uint32(b)+92)=o|2
g:I=int32(*_u8(a,uint32(l0)+362))
if I&2==0{goto a
}
J= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=J|4
a:return
b:return
h:w= *_i32(a,uint32(l0)+24)
c=w
goto f
e:c=(0-f&1)&9370927
goto f
i:B=int32(*_u8(a,uint32(l0)+360))
if B&4!=0{goto a
}
C= *_i32(a,uint32(b)+44)
if C!=0{goto a
}
j=Fn15361(m,b,8792282,9251110,8997520)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(b)+44)=j
if j!=0{goto a
}
Fn15273(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
j:n=k|9
*_i32(a,uint32(b)+92)=n
o=n
goto k
}
func Fn15656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,S,p,T,t,C,u,v,U,V,D,W,E,F,G,H int32
var q,X,Y,I,b,d,w,Z,aa,ab,ac,ad,g,ae,af,r int32
var ag,ah,ai,aj,J,e,c,K,x,L,N,f,s,ak,al,O int32
var h,am,i,j,y,P,k,l,z,Q,R,A,B,an,n int32
o=0
S=m.G0
p=S-16
m.G0=p
T= *_i32(a,uint32(l0)+4)
if T!=1{n=o
goto b
}
t= *_i32(a,uint32(l0)+8)
C=9141379
if t!=C{goto h
}
i:G=0
j:H=G
k:if H!=0{n=o
goto b
}
q=0
X= *_i32(a,uint32(l0)+8)
Y=Fn15584(m,X,9141379)
a=m.M
if Y!=0{f=q
goto c
}
I= *_i32(a,uint32(l0)+44)
if I==0{f=q
goto c
}
b=I
d=q
w=q
l:Z= *_i32(a,uint32(b)+36)
if Z!=0{e=d
c=w
goto a
}
aa= *_i32(a,uint32(b)+8)
ab=Fn15584(m,aa,8506380)
a=m.M
if ab==0{goto m
}
ac= *_i32(a,uint32(b)+8)
ad=Fn15584(m,ac,8483064)
a=m.M
if ad!=0{goto n
}
g=b
o:ae= *_i32(a,uint32(b)+8)
af=Fn15584(m,ae,8438028)
a=m.M
if af!=0{e=d
c=g
goto a
}
r= *_i32(a,uint32(b)+12)
if r==0{e=d
c=g
goto a
}
ag= *_i32(a,uint32(r)+4)
if ag!=3{e=d
c=g
goto a
}
ah= *_i32(a,uint32(r)+24)
if ah!=0{e=d
c=g
goto a
}
ai= *_i32(a,uint32(r)+40)
aj=Fn15584(m,ai,8924402)
a=m.M
if aj!=0{goto p
}
J=1
q:e=J
c=g
a:K= *_i32(a,uint32(b)+24)
if K!=0{b=K
d=e
w=c
goto l
}
x=0
if e==x{f=x
goto c
}
if c==0{f=x
goto c
}
L=1
N=c
r: *_i32(a,uint32(p+12))=L
f=N
c:if f==0{n=o
goto b
}
s= *_i32(a,uint32(f)+12)
if s==0{goto d
}
ak= *_i32(a,uint32(s)+4)
if ak!=3{goto d
}
al= *_i32(a,uint32(s)+24)
if al!=0{goto d
}
O= *_i32(a,uint32(s)+40)
if O!=0{h=O
goto s
}
d:h=9844351
s:am= *_i32(a,uint32(p)+12)
if am==0{goto t
}
an=Fn15655(m,h,l1+8)
a=m.M
if an==0{n=o
goto b
}
u: *_i32(a,uint32(l1)+4)=h
*_i32(a,uint32(l1))=f
n=1
b:m.G0=p+16
return n
h:if t==0{goto v
}
u=t
v=C
w:U=int32(*_u8(a,uint32(u)))
V=int32(*_u8(a,uint32(U)+uint32(_consts[132])))
D=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(D)+uint32(_consts[132])))
E=V-W
if E!=0{G=E
goto j
}
F=1
if D!=0{u=u+F
v=v+F
goto w
}
goto i
v:H= -1
goto k
m:L=0
N=b
goto r
n:g=w
goto o
p:J=d
goto q
t:i=Fn37997(m,h)
a=m.M
if i==0{goto x
}
j=0
y:y=int32(*_u8(a,uint32(j+h)))
if y!=32{goto z
}
A:P=j+1
if i!=P{j=P
goto y
}
k=i
e:l=i
B:z=int32(*_u8(a,uint32(l+(h-1))))
if z!=32{goto C
}
f:Q=l-1
if Q!=0{l=Q
goto B
}
R=k
D:A=R
B=0
g: *_i32(a,uint32(l1)+16)=i
*_i32(a,uint32(l1)+12)=B
*_i32(a,uint32(l1)+8)=A
goto u
x:R=0
goto D
z:if y==11{k=j
goto e
}
if uint32((y-14)&255)<251{k=j
goto e
}
goto A
C:if z==11{A=k
B=l
goto g
}
if uint32((z-14)&255)<251{A=k
B=l
goto g
}
goto f
goto f
}
func Fn15659(m*base.Module,l0 int32)int32{c:=m.M
var d,s,l,t,u,n,v,w,f,x,g,a,b,h,i,j int32
var y,z,o,A,p,q,r,k,e int32
d=0
if l0==d{e=d
goto b
}
s=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
switch s|32-99{case 0:goto e
case 1:goto f
default:e=d
case 6:a=8694900
b=l0
goto a
case 10:goto g
case 11:goto h
case 15:goto i
case 16:goto j
}
b:return e
a:h=b+1
if h!=a{goto k
}
l:r=0
m:k=r
d:e=base.B2i32(k==0)
goto b
c:a=g
b=l0
goto a
j:g=9039433
goto c
i:g=8407496
goto c
h:w=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if w&223!=79{e=d
goto b
}
f=l0+2
x=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
switch x|32-104{case 0:a=8867817
b=f
goto a
default:e=d
goto b
case 10:goto n
case 11:goto o
case 15:goto p
}
g:g=8941984
goto c
f:u=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
switch u|32-101{case 0:goto q
default:e=d
goto b
case 4:a=9065924
b=l0+1
goto a
}
e:l=l0+1
t=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
switch t|32-104{case 0:a=9067655
b=l
goto a
default:e=d
goto b
case 7:}
a=8524069
b=l
goto a
q:n=l0+2
v=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
switch v|32-99{case 0:a=8914195
b=n
goto a
default:e=d
goto b
case 3:}
a=8681444
b=n
goto a
p:a=8694675
b=f
goto a
o:a=8986696
b=f
goto a
n:a=8869634
b=f
goto a
k:if h==0{goto r
}
if a==0{goto s
}
i=h
j=a
t:y=int32(*(*uint8)(unsafe.Add(c,uint32(i))))
z=int32(*(*uint8)(unsafe.Add(c,uint32(y)+uint32(_consts[132]))))
o=int32(*(*uint8)(unsafe.Add(c,uint32(j))))
A=int32(*(*uint8)(unsafe.Add(c,uint32(o)+uint32(_consts[132]))))
p=z-A
if p!=0{r=p
goto m
}
q=1
if o!=0{i=i+q
j=j+q
goto t
}
goto l
r:k= -1
goto d
s:k=1
goto d
}
func Fn16080(m*base.Module,l0 int32)int32{d:=m.M
var i,e,l,a,f,j,g,h,v,n,o,w,p,x,q,k int32
var r,s,y,b,t,u,c int32
i=0
if l0==i{goto d
}
e=l0
e:l=int32(*(*uint8)(unsafe.Add(d,uint32(e))))
switch l{case 0:goto f
default:case 9,10,13,32:goto g
}
a=e
f=l
j=i
h:g=f&255
if base.I32_extend8_s(f)<0{goto i
}
q=g-9
if 23<uint32(q){goto c
}
if int32(1)<<(uint(q)%32)&8388627==0{goto c
}
k=a
r=f
j:switch r&255{case 0:goto k
default:b=k
case 9,10,13,32:goto l
}
b:t=j+1
u=int32(*(*uint8)(unsafe.Add(d,uint32(b))))
if u!=0{a=b
f=u
j=t
goto h
}
c=t
a:return c
d:return-1
f:c=i
goto a
g:e=e+1
goto e
k:return j
i:h= -1
v=int32(*(*int8)(unsafe.Add(d,uint32(a)+1)))
if-65<v{c=h
goto a
}
n=a+2
o=224
if g&o!=o{goto m
}
w=int32(*(*int8)(unsafe.Add(d,uint32(n))))
if-65<w{c=h
goto a
}
p=240
if g&p==p{goto n
}
b=a+3
goto b
m:b=n
goto b
n:if g&248!=240{c=h
goto a
}
x=int32(*(*int8)(unsafe.Add(d,uint32(a)+3)))
if-65<x{c=h
goto a
}
b=a+4
goto b
c:b=a+1
goto b
l:s=k+1
y=int32(*(*uint8)(unsafe.Add(d,uint32(s))))
k=s
r=y
goto j
}
func Fn16181(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,n,o,p,c,q,r,f,s,t,u,v,w int32
var x,y,z,A,B,C,D,g,d,E,h int32
var e,i int64
j= *(*int32)(unsafe.Add(a,_consts[133]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto d
}
e=0
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+12)=l1
p= *(*int32)(unsafe.Add(a,_consts[133]))
c=m.T0[p].(func(*base.Module,int32)int32)(m,24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto e
}
f: *_i32(a,uint32(b)+32)=0
if l1!=0{goto g
}
h:y= *_i32(a,uint32(b)+28)
z= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
c:return h
a:return 0
d:if l1==0{h=0
goto c
}
l= *_i32(a,uint32(l1)+132)
n= *_i32(a,uint32(l1)+128)
Fn15147(m,l,0,n,12,l1+136)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
i:D= *_i32(a,uint32(c)+4)
g=D*40
if g!=0{goto j
}
k: *_i32(a,uint32(b)+32)=c
*_i32(a,uint32(c)+12)= -1
if l1==0{goto b
}
d= *_i32(a,uint32(l1)+192)
if d==0{goto b
}
*_i32(a,uint32(c)+20)=d
if d==0{goto b
}
E= *_i32(a,uint32(d))
*_i32(a,uint32(d))=E+1
b:h=b
goto c
e:i=0
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=42949672960
r= *(*int32)(unsafe.Add(a,_consts[133]))
f=m.T0[r].(func(*base.Module,int32)int32)(m,400)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+8)=f
if f!=0{goto i
}
t= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto f
g:v= *_i32(a,uint32(l1)+132)
w= *_i32(a,uint32(l1)+128)
Fn15147(m,v,0,w,12,l1+136)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto h
j:base.MemoryFill(m,f,int32(0),g)
goto k
goto b
}
func Fn16616(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,e,B,C,p,q,r,D,i,j,s,t,k,l,n,b int32
var u,f,v,E,F,d,w,G,x,H,g,I,J,y,h,K int32
var L,N,O,c,z,A,P int32
o=24119700
e= *_i32(a,uint32(l1)+1784)
B=int32(*_u16(a,uint32(e)+18))
switch B&3-1{case 0:t=o
goto c
case 1:goto f
case 2:k=o
l=2
goto b
default:}
C= *_i32(a,uint32(l1)+60)
if C!=1{goto d
}
p= *_i32(a,uint32(e)+44)
if p==0{goto d
}
i=e+48
j=p
e:s= *_i32(a,uint32(i))
if s!=0{k=j
l=s
goto b
}
A=11
g:P= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=P|A
return
b:n=k
b=11
u=0
h:f= *_i32(a,uint32(l1)+4)
v= *_i32(a,uint32(f)+960)
if v==0{c=b
goto a
}
E= *_i32(a,uint32(f)+968)
F=int32(*_u16(a,uint32(n)))
d=E
w=v
i:G=int32(*_u16(a,uint32(d+8)))
if F!=G{goto j
}
H= *_i32(a,uint32(d+36))
if H==0{c=b
goto a
}
g= *_i32(a,uint32(d+24))
I= *_i32(a,uint32(f)+992)
if uint32(g)<uint32(I+9){goto k
}
y=0
l:h=y
m:if h==0{c=b
goto a
}
K= *_i32(a,uint32(h)+4)
if K&b==0{c=b
goto a
}
L=Fn16609(m,l1,327694,d)
a=m.M
N=m.ExcPending
if N!=0{goto n
}
if L==0{c=b
goto a
}
O= *_i32(a,uint32(h)+4)
c=b&(O^ -1)
a:z=u+1
if z!=l{n=n+2
b=c
u=z
goto h
}
A=c
goto g
c:k=t
l=1
goto b
f:t=24119702
goto c
d:q= *_i32(a,uint32(e)+36)
if q==0{r= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(r)+972)
i=r+964
j=D
goto e
}
i=e+40
j=q
goto e
j:x=w-1
if x!=0{d=d+60
w=x
goto i
}
c=b
goto a
k:if!(9<=uint32(g)){y=g<<3+24110704
goto l
}
J= *_i32(a,uint32(f)+220)
h=J+g<<3-72
goto m
n:return
}
func Fn16838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,q,f,r,g,h,e,i,j,b,s,t,k,u,l int32
var v,w,n,c,x,y,z,o,A int32
var B int64
d= *_i32(a,uint32(l1)+8)
if l2==2048{goto b
}
if 2<=uint32(d){goto c
}
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,2801,8835102)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=0
Fn16899(m,l0,50,159,k,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
b:if d==8{g= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+2500)=g
B= *_i64(a,uint32(g))
*_i64(a,uint32(l0)+2504)=B
return 1
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121362,2791,8835102)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn16899(m,l0,50,159,f,f)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
e:l=e+2
*_i32(a,uint32(l1))=l+b
*_i32(a,uint32(l1)+8)=h-b
v= *_i32(a,uint32(l0)+2452)
Fn18829(m,v,9121362,2806)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+2452)=0
n=b+2
c=Fn18826(m,n,9121362,2808)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto f
}
*_u8(a,uint32(c)+1)=uint8(j)
*_u8(a,uint32(c))=uint8(i)
if b!=0{goto g
}
h: *_i32(a,uint32(l0)+2456)=n
*_i32(a,uint32(l0)+2452)=c
return 1
c:h=d-2
e= *_i32(a,uint32(l1))
i=int32(*_u8(a,uint32(e)))
j=int32(*_u8(a,uint32(e)+1))
b=i<<8|j
if uint32(b)<=uint32(h){goto e
}
goto d
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9121362,2810,8835102)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
g:base.MemoryCopy(m,c+2,l,b)
goto h
}
func Fn17162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,n,e,f int64
var t,b,d,o,g,u,p,v,w,q,x,h,y,z,i,A int32
var B,C,j,D,k,r,E,F,s,G,c int32
l=0
t=m.G0
b=t-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+16)=l
d=0
*_i32(a,uint32(b)+12)=d
o= *_i32(a,uint32(l0))
if o==d{goto f
}
p=o
g:if l2==0{f=l
goto c
}
v=Fn17007(m,b+16,b+12,b+28,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto h
}
q= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(l5)+20)
h=x&2
if h!=0{goto d
}
if q==0{goto d
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9135051,196,8821508)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,13,226,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=i
b:m.G0=b+32
return c
f:g=Fn18827(m,8,9135051,31)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0))=g
if g==0{c=d
goto b
}
p=g
goto g
a:return 0
c: *_u32(a,uint32(p))=uint32(f)
c=1
goto b
h:c=d
goto b
d:if q!=0{goto i
}
k=0
e= *_i64(a,uint32(b)+16)
if base.B2i32(h!=k)&base.B2i32(2147483647<uint64(e))==k{goto j
}
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9135051,208,8821508)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
s=0
Fn17930(m,13,223,s,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=k
goto b
k:f=0-n
goto c
i:n= *_i64(a,uint32(b)+16)
if uint64(n)<2147483649{goto k
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9135051,201,8821508)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
Fn17930(m,13,224,j,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=j
goto b
j:r=0
if base.B2i32(h==r)&base.B2i32(4294967295<uint64(e))==r{f=e
goto c
}
goto e
goto e
}
func Fn17277(m*base.Module,l0 int32)int32{a:=m.M
var o,B,C,D,E,e,F,G,H,j,k,b,c,p,q,I int32
var g,l,J,K,L,N,h,r,s,O,P,Q,R,d,f,t int32
var u,S,T,U,V,i,v,w,W,X,n,x,y,z,A,Y int32
o=0
B= *_i32(a,uint32(l0)+4)
if B==o{goto b
}
E= *_i32(a,uint32(l0)+4)
e=Fn18826(m,E<<3|2,9120571,23)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if e==0{goto d
}
G= *_i32(a,uint32(l0)+12)
if G!=0{goto e
}
j=e
f:k= *_i32(a,uint32(l0)+4)
if 0<k{goto g
}
A=j
h:Y=0
*_u8(a,uint32(A))=uint8(Y)
return e
b:C=Fn18840(m,9436744,9120571,22)
a=m.M
D=m.ExcPending
if D==0{return C
}
c:return 0
d:return 0
e:H=45
*_u8(a,uint32(e))=uint8(H)
j=e+1
goto f
g:b=j
c=k<<2-4
p=k+1
q=o
i:I= *_i32(a,uint32(l0))
g= *_i32(a,uint32(I+c))
l=int32(uint32(g)>>24)
if q|l!=0{goto j
}
if uint32(g)<65536{d=b
f=g
t=0
goto k
}
h=b
r=g
l:s=int32(uint32(r)>>16)&255
O=int32(*_u8(a,uint32(s&15)+uint32(_consts[135])))
*_u8(a,uint32(h)+1)=uint8(O)
P=int32(*_u8(a,uint32(int32(uint32(s)>>4))+uint32(_consts[135])))
*_u8(a,uint32(h))=uint8(P)
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q+c))
d=2+h
f=R
t=1
k:if t|f&65280!=0{goto m
}
if f&255!=0{i=d
v=f
goto a
}
n=d
x=0
n:y=1
z=p-y
if uint32(y)<uint32(z){b=n
c=c-4
p=z
q=x
goto i
}
A=n
goto h
a:w=v&255
W=int32(*_u8(a,uint32(w&15)+uint32(_consts[135])))
*_u8(a,uint32(i)+1)=uint8(W)
X=int32(*_u8(a,uint32(int32(uint32(w)>>4))+uint32(_consts[135])))
*_u8(a,uint32(i))=uint8(X)
n=2+i
x=1
goto n
j:J=int32(*_u8(a,uint32(l&15)+uint32(_consts[135])))
*_u8(a,uint32(b)+1)=uint8(J)
K=int32(*_u8(a,uint32(int32(uint32(l)>>4))+uint32(_consts[135])))
*_u8(a,uint32(b))=uint8(K)
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L+c))
h=2+b
r=N
goto l
m:u=int32(uint32(f)>>8)&255
S=int32(*_u8(a,uint32(u&15)+uint32(_consts[135])))
*_u8(a,uint32(d)+1)=uint8(S)
T=int32(*_u8(a,uint32(int32(uint32(u)>>4))+uint32(_consts[135])))
*_u8(a,uint32(d))=uint8(T)
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U+c))
i=2+d
v=V
goto a
}
func Fn17392(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,dG,r,i,aM,dH,dI,dJ,h,o,dK,s,dL,dM,k,e int32
var aN,aO,aP,t,u,aQ,aR,v,w,x,aS,aT,y,z,aU,aV int32
var A,aW,f,b,aX,aY,aZ,B,C,a0,a1,D,E,F,a2,a3 int32
var G,H,I,J,a4,a5,K,L,N,O,P,a6,a7,Q,R,S int32
var T,U,V,a8,a9,W,X,Y,Z,aa,ab,ac,ba,bb,ad,ae int32
var af,ag,ah,ai,bc,bd,aj,ak,al,am,an,be,bf,ao,ap,aq int32
var ar,bg,bh,as,at,au,bi,bj,av,aw,bk,bl,ax,bm,dN,dO int32
var bn,bo,ay,bp,az,aA,bq,aB,aC,br,aD,aE,bs,bt,bu,dP int32
var dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,n,bv,d1,bw,aF int32
var d2,p,bx,q,aG,aH,by,bz,d3,d4,aI,aJ,aK,bA,d5,d6 int32
var aL,d7,d8,bB,bC,bD int32
var bE,bF,d9,ea,bG,g,bH,j,bI,bJ,bK,eb,ec,bL,bM,bN int64
var ed,ee,bO,bP,bQ,ef,eg,bR,bS,bT,bU,bV,eh,ei,bW,bX int64
var bY,ej,ek,bZ,b0,b1,b2,b3,b4,b5,el,em,b6,c,b7,d int64
var b8,b9,ca,en,eo,cb,cc,cd,ep,eq,ce,cf,cg,er,es,ch int64
var ci,cj,ck,cl,et,eu,cm,cn,co,ev,ew,cp,cq,cr,ex,ey int64
var cs,ct,cu,ez,eA,cv,cw,cx,eB,eC,cy,cz,cA,cB,cC,eD int64
var eE,cD,cE,cF,eF,eG,cG,cH,cI,eH,eI,cJ,cK,cL,eJ,eK int64
var cM,cN,cO,eL,eM,cP,cQ,cR,eN,eO,cS,cT,cU,eP,eQ,cV int64
var cW,cX,cY,cZ,eR,eS,c0,c1,c2,eT,eU,c3,c4,c5,eV,eW int64
var c6,c7,c8,eX,eY,c9,da,db,eZ,e0,dc,dd,de,e1,e2,df int64
var dg,dh,di,dj,e3,e4,dk,dl,dm,e5,e6,dn,do,dp,e7,e8 int64
var dq,dr,ds,e9,fa,dt,du,dv,dw,dx,fb,fc,dy,dz,dA,fd int64
var fe,dB,dC,dD,dE,dF int64
l=0
dG=m.G0
r=dG-128
m.G0=r
i= *_i32(a,uint32(l1)+4)
if i<=l{goto g
}
Fn17286(m,l2)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if l1==l0{goto h
}
h=l0
i:o=Fn17288(m,l2)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if h==0{n=l
goto b
}
if o==0{n=l
goto b
}
s=i<<1
dL=Fn17313(m,h,s)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL==0{n=l
goto b
}
switch i-4{case 0:goto j
default:case 4:goto k
}
if uint32(i)<=15{goto l
}
bn=0
bo=16
ay=int32(uint32(i)>>(uint(bo)%32))
if ay!=0{goto m
}
bp=bn
n:if ay!=0{goto o
}
az=i
p:aA=int32(uint32(az)>>8)
if aA!=0{goto q
}
bq=0
r:if aA!=0{goto s
}
aB=az
t:aC=int32(uint32(aB)>>4)
if aC!=0{goto u
}
br=0
v:if aC!=0{goto w
}
aD=aB
x:aE=int32(uint32(aD)>>2)
if aE!=0{goto y
}
bs=0
z:if aE!=0{goto A
}
bt=aD
B:bu=base.B2i32(i!=bn)|bp|bq|br|bs+base.B2i32(1<uint32(bt))-1
if int32(1)<<(uint(bu)%32)==i{goto C
}
dU=Fn17313(m,o,s)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU==0{n=l
goto b
}
dW= *_i32(a,uint32(h))
dX= *_i32(a,uint32(l1))
dY= *_i32(a,uint32(o))
Fn17393(m,dW,dX,i,dY)
a=m.M
c: *_i32(a,uint32(h)+4)=s
*_i32(a,uint32(h)+12)=0
if l0!=h{goto D
}
E:n=1
b:if l2!=0{goto F
}
d:bD=n
G:m.G0=r+128
return bD
g:aM=0
*_i32(a,uint32(l0)+12)=aM
*_i32(a,uint32(l0)+4)=aM
bD=1
goto G
a:return 0
h:dI=Fn17288(m,l2)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
h=dI
goto i
k:f= *_i32(a,uint32(h))
b= *_i32(a,uint32(l1))
b4=int64(*_u32(a,uint32(b)))
b5=b4*b4
*_u32(a,uint32(f))=uint32(b5)
el=int64(*_u32(a,uint32(b)))
em=int64(*_u32(a,uint32(b)+4))
b6=el*em
c=32
b7=b6+int64(uint64(b5)>>(uint(c)%64))
d=4294967295
b8=b7&d+b6
*_u32(a,uint32(f)+4)=uint32(b8)
aX=base.I32_wrap_i64(int64(uint64(b8)>>(uint(c)%64)))
aY=aX+base.I32_wrap_i64(int64(uint64(b7)>>(uint(c)%64)))
b9=int64(*_u32(a,uint32(b)+4))
ca=base.I64_extend_i32_u(aY)+b9*b9
en=int64(*_u32(a,uint32(b)))
eo=int64(*_u32(a,uint32(b)+8))
cb=en*eo
cc=ca&d+cb
cd=cc&d+cb
*_u32(a,uint32(f)+8)=uint32(cd)
ep=int64(*_u32(a,uint32(b)))
eq=int64(*_u32(a,uint32(b)+12))
ce=ep*eq
aZ=base.I32_wrap_i64(int64(uint64(ca)>>(uint(c)%64)))
B=aZ+base.B2i32(uint32(aY)<uint32(aX))
C=B+base.I32_wrap_i64(int64(uint64(cc)>>(uint(c)%64)))
a0=C+base.I32_wrap_i64(int64(uint64(cd)>>(uint(c)%64)))
cf=ce+base.I64_extend_i32_u(a0)
cg=cf&d+ce
er=int64(*_u32(a,uint32(b)+4))
es=int64(*_u32(a,uint32(b)+8))
ch=er*es
ci=cg&d+ch
cj=ci&d+ch
*_u32(a,uint32(f)+12)=uint32(cj)
a1=base.B2i32(uint32(B)<uint32(aZ))+base.B2i32(uint32(C)<uint32(B))+base.B2i32(uint32(a0)<uint32(C))
D=a1+base.I32_wrap_i64(int64(uint64(cf)>>(uint(c)%64)))
E=D+base.I32_wrap_i64(int64(uint64(cg)>>(uint(c)%64)))
F=E+base.I32_wrap_i64(int64(uint64(ci)>>(uint(c)%64)))
a2=F+base.I32_wrap_i64(int64(uint64(cj)>>(uint(c)%64)))
ck=int64(*_u32(a,uint32(b)+8))
cl=base.I64_extend_i32_u(a2)+ck*ck
et=int64(*_u32(a,uint32(b)+4))
eu=int64(*_u32(a,uint32(b)+12))
cm=et*eu
cn=cl&d+cm
co=cn&d+cm
ev=int64(*_u32(a,uint32(b)))
ew=int64(*_u32(a,uint32(b)+16))
cp=ev*ew
cq=co&d+cp
cr=cq&d+cp
*_u32(a,uint32(f)+16)=uint32(cr)
ex=int64(*_u32(a,uint32(b)))
ey=int64(*_u32(a,uint32(b)+20))
cs=ex*ey
a3=base.B2i32(uint32(D)<uint32(a1))+base.B2i32(uint32(E)<uint32(D))+base.B2i32(uint32(F)<uint32(E))+base.B2i32(uint32(a2)<uint32(F))
G=a3+base.I32_wrap_i64(int64(uint64(cl)>>(uint(c)%64)))
H=G+base.I32_wrap_i64(int64(uint64(cn)>>(uint(c)%64)))
I=H+base.I32_wrap_i64(int64(uint64(co)>>(uint(c)%64)))
J=I+base.I32_wrap_i64(int64(uint64(cq)>>(uint(c)%64)))
a4=J+base.I32_wrap_i64(int64(uint64(cr)>>(uint(c)%64)))
ct=cs+base.I64_extend_i32_u(a4)
cu=ct&d+cs
ez=int64(*_u32(a,uint32(b)+4))
eA=int64(*_u32(a,uint32(b)+16))
cv=ez*eA
cw=cu&d+cv
cx=cw&d+cv
eB=int64(*_u32(a,uint32(b)+8))
eC=int64(*_u32(a,uint32(b)+12))
cy=eB*eC
cz=cx&d+cy
cA=cz&d+cy
*_u32(a,uint32(f)+20)=uint32(cA)
a5=base.B2i32(uint32(G)<uint32(a3))+base.B2i32(uint32(H)<uint32(G))+base.B2i32(uint32(I)<uint32(H))+base.B2i32(uint32(J)<uint32(I))+base.B2i32(uint32(a4)<uint32(J))
K=a5+base.I32_wrap_i64(int64(uint64(ct)>>(uint(c)%64)))
L=K+base.I32_wrap_i64(int64(uint64(cu)>>(uint(c)%64)))
N=L+base.I32_wrap_i64(int64(uint64(cw)>>(uint(c)%64)))
O=N+base.I32_wrap_i64(int64(uint64(cx)>>(uint(c)%64)))
P=O+base.I32_wrap_i64(int64(uint64(cz)>>(uint(c)%64)))
a6=P+base.I32_wrap_i64(int64(uint64(cA)>>(uint(c)%64)))
cB=int64(*_u32(a,uint32(b)+12))
cC=base.I64_extend_i32_u(a6)+cB*cB
eD=int64(*_u32(a,uint32(b)+8))
eE=int64(*_u32(a,uint32(b)+16))
cD=eD*eE
cE=cC&d+cD
cF=cE&d+cD
eF=int64(*_u32(a,uint32(b)+4))
eG=int64(*_u32(a,uint32(b)+20))
cG=eF*eG
cH=cF&d+cG
cI=cH&d+cG
eH=int64(*_u32(a,uint32(b)))
eI=int64(*_u32(a,uint32(b)+24))
cJ=eH*eI
cK=cI&d+cJ
cL=cK&d+cJ
*_u32(a,uint32(f)+24)=uint32(cL)
eJ=int64(*_u32(a,uint32(b)))
eK=int64(*_u32(a,uint32(b)+28))
cM=eJ*eK
a7=base.B2i32(uint32(K)<uint32(a5))+base.B2i32(uint32(L)<uint32(K))+base.B2i32(uint32(N)<uint32(L))+base.B2i32(uint32(O)<uint32(N))+base.B2i32(uint32(P)<uint32(O))+base.B2i32(uint32(a6)<uint32(P))
Q=a7+base.I32_wrap_i64(int64(uint64(cC)>>(uint(c)%64)))
R=Q+base.I32_wrap_i64(int64(uint64(cE)>>(uint(c)%64)))
S=R+base.I32_wrap_i64(int64(uint64(cF)>>(uint(c)%64)))
T=S+base.I32_wrap_i64(int64(uint64(cH)>>(uint(c)%64)))
U=T+base.I32_wrap_i64(int64(uint64(cI)>>(uint(c)%64)))
V=U+base.I32_wrap_i64(int64(uint64(cK)>>(uint(c)%64)))
a8=V+base.I32_wrap_i64(int64(uint64(cL)>>(uint(c)%64)))
cN=cM+base.I64_extend_i32_u(a8)
cO=cN&d+cM
eL=int64(*_u32(a,uint32(b)+4))
eM=int64(*_u32(a,uint32(b)+24))
cP=eL*eM
cQ=cO&d+cP
cR=cQ&d+cP
eN=int64(*_u32(a,uint32(b)+8))
eO=int64(*_u32(a,uint32(b)+20))
cS=eN*eO
cT=cR&d+cS
cU=cT&d+cS
eP=int64(*_u32(a,uint32(b)+12))
eQ=int64(*_u32(a,uint32(b)+16))
cV=eP*eQ
cW=cU&d+cV
cX=cW&d+cV
*_u32(a,uint32(f)+28)=uint32(cX)
a9=base.B2i32(uint32(Q)<uint32(a7))+base.B2i32(uint32(R)<uint32(Q))+base.B2i32(uint32(S)<uint32(R))+base.B2i32(uint32(T)<uint32(S))+base.B2i32(uint32(U)<uint32(T))+base.B2i32(uint32(V)<uint32(U))+base.B2i32(uint32(a8)<uint32(V))
W=a9+base.I32_wrap_i64(int64(uint64(cN)>>(uint(c)%64)))
X=W+base.I32_wrap_i64(int64(uint64(cO)>>(uint(c)%64)))
Y=X+base.I32_wrap_i64(int64(uint64(cQ)>>(uint(c)%64)))
Z=Y+base.I32_wrap_i64(int64(uint64(cR)>>(uint(c)%64)))
aa=Z+base.I32_wrap_i64(int64(uint64(cT)>>(uint(c)%64)))
ab=aa+base.I32_wrap_i64(int64(uint64(cU)>>(uint(c)%64)))
ac=ab+base.I32_wrap_i64(int64(uint64(cW)>>(uint(c)%64)))
ba=ac+base.I32_wrap_i64(int64(uint64(cX)>>(uint(c)%64)))
cY=int64(*_u32(a,uint32(b)+16))
cZ=base.I64_extend_i32_u(ba)+cY*cY
eR=int64(*_u32(a,uint32(b)+12))
eS=int64(*_u32(a,uint32(b)+20))
c0=eR*eS
c1=cZ&d+c0
c2=c1&d+c0
eT=int64(*_u32(a,uint32(b)+8))
eU=int64(*_u32(a,uint32(b)+24))
c3=eT*eU
c4=c2&d+c3
c5=c4&d+c3
eV=int64(*_u32(a,uint32(b)+4))
eW=int64(*_u32(a,uint32(b)+28))
c6=eV*eW
c7=c5&d+c6
c8=c7&d+c6
*_u32(a,uint32(f)+32)=uint32(c8)
eX=int64(*_u32(a,uint32(b)+8))
eY=int64(*_u32(a,uint32(b)+28))
c9=eX*eY
bb=base.B2i32(uint32(W)<uint32(a9))+base.B2i32(uint32(X)<uint32(W))+base.B2i32(uint32(Y)<uint32(X))+base.B2i32(uint32(Z)<uint32(Y))+base.B2i32(uint32(aa)<uint32(Z))+base.B2i32(uint32(ab)<uint32(aa))+base.B2i32(uint32(ac)<uint32(ab))+base.B2i32(uint32(ba)<uint32(ac))
ad=bb+base.I32_wrap_i64(int64(uint64(cZ)>>(uint(c)%64)))
ae=ad+base.I32_wrap_i64(int64(uint64(c1)>>(uint(c)%64)))
af=ae+base.I32_wrap_i64(int64(uint64(c2)>>(uint(c)%64)))
ag=af+base.I32_wrap_i64(int64(uint64(c4)>>(uint(c)%64)))
ah=ag+base.I32_wrap_i64(int64(uint64(c5)>>(uint(c)%64)))
ai=ah+base.I32_wrap_i64(int64(uint64(c7)>>(uint(c)%64)))
bc=ai+base.I32_wrap_i64(int64(uint64(c8)>>(uint(c)%64)))
da=c9+base.I64_extend_i32_u(bc)
db=da&d+c9
eZ=int64(*_u32(a,uint32(b)+12))
e0=int64(*_u32(a,uint32(b)+24))
dc=eZ*e0
dd=db&d+dc
de=dd&d+dc
e1=int64(*_u32(a,uint32(b)+16))
e2=int64(*_u32(a,uint32(b)+20))
df=e1*e2
dg=de&d+df
dh=dg&d+df
*_u32(a,uint32(f)+36)=uint32(dh)
bd=base.B2i32(uint32(ad)<uint32(bb))+base.B2i32(uint32(ae)<uint32(ad))+base.B2i32(uint32(af)<uint32(ae))+base.B2i32(uint32(ag)<uint32(af))+base.B2i32(uint32(ah)<uint32(ag))+base.B2i32(uint32(ai)<uint32(ah))+base.B2i32(uint32(bc)<uint32(ai))
aj=bd+base.I32_wrap_i64(int64(uint64(da)>>(uint(c)%64)))
ak=aj+base.I32_wrap_i64(int64(uint64(db)>>(uint(c)%64)))
al=ak+base.I32_wrap_i64(int64(uint64(dd)>>(uint(c)%64)))
am=al+base.I32_wrap_i64(int64(uint64(de)>>(uint(c)%64)))
an=am+base.I32_wrap_i64(int64(uint64(dg)>>(uint(c)%64)))
be=an+base.I32_wrap_i64(int64(uint64(dh)>>(uint(c)%64)))
di=int64(*_u32(a,uint32(b)+20))
dj=base.I64_extend_i32_u(be)+di*di
e3=int64(*_u32(a,uint32(b)+16))
e4=int64(*_u32(a,uint32(b)+24))
dk=e3*e4
dl=dj&d+dk
dm=dl&d+dk
e5=int64(*_u32(a,uint32(b)+12))
e6=int64(*_u32(a,uint32(b)+28))
dn=e5*e6
do=dm&d+dn
dp=do&d+dn
*_u32(a,uint32(f)+40)=uint32(dp)
e7=int64(*_u32(a,uint32(b)+16))
e8=int64(*_u32(a,uint32(b)+28))
dq=e7*e8
bf=base.B2i32(uint32(aj)<uint32(bd))+base.B2i32(uint32(ak)<uint32(aj))+base.B2i32(uint32(al)<uint32(ak))+base.B2i32(uint32(am)<uint32(al))+base.B2i32(uint32(an)<uint32(am))+base.B2i32(uint32(be)<uint32(an))
ao=bf+base.I32_wrap_i64(int64(uint64(dj)>>(uint(c)%64)))
ap=ao+base.I32_wrap_i64(int64(uint64(dl)>>(uint(c)%64)))
aq=ap+base.I32_wrap_i64(int64(uint64(dm)>>(uint(c)%64)))
ar=aq+base.I32_wrap_i64(int64(uint64(do)>>(uint(c)%64)))
bg=ar+base.I32_wrap_i64(int64(uint64(dp)>>(uint(c)%64)))
dr=dq+base.I64_extend_i32_u(bg)
ds=dr&d+dq
e9=int64(*_u32(a,uint32(b)+20))
fa=int64(*_u32(a,uint32(b)+24))
dt=e9*fa
du=ds&d+dt
dv=du&d+dt
*_u32(a,uint32(f)+44)=uint32(dv)
bh=base.B2i32(uint32(ao)<uint32(bf))+base.B2i32(uint32(ap)<uint32(ao))+base.B2i32(uint32(aq)<uint32(ap))+base.B2i32(uint32(ar)<uint32(aq))+base.B2i32(uint32(bg)<uint32(ar))
as=bh+base.I32_wrap_i64(int64(uint64(dr)>>(uint(c)%64)))
at=as+base.I32_wrap_i64(int64(uint64(ds)>>(uint(c)%64)))
au=at+base.I32_wrap_i64(int64(uint64(du)>>(uint(c)%64)))
bi=au+base.I32_wrap_i64(int64(uint64(dv)>>(uint(c)%64)))
dw=int64(*_u32(a,uint32(b)+24))
dx=base.I64_extend_i32_u(bi)+dw*dw
fb=int64(*_u32(a,uint32(b)+20))
fc=int64(*_u32(a,uint32(b)+28))
dy=fb*fc
dz=dx&d+dy
dA=dz&d+dy
*_u32(a,uint32(f)+48)=uint32(dA)
fd=int64(*_u32(a,uint32(b)+24))
fe=int64(*_u32(a,uint32(b)+28))
dB=fd*fe
bj=base.B2i32(uint32(as)<uint32(bh))+base.B2i32(uint32(at)<uint32(as))+base.B2i32(uint32(au)<uint32(at))+base.B2i32(uint32(bi)<uint32(au))
av=bj+base.I32_wrap_i64(int64(uint64(dx)>>(uint(c)%64)))
aw=av+base.I32_wrap_i64(int64(uint64(dz)>>(uint(c)%64)))
bk=aw+base.I32_wrap_i64(int64(uint64(dA)>>(uint(c)%64)))
dC=dB+base.I64_extend_i32_u(bk)
dD=dC&d+dB
*_u32(a,uint32(f)+52)=uint32(dD)
dE=int64(*_u32(a,uint32(b)+28))
bl=base.B2i32(uint32(av)<uint32(bj))+base.B2i32(uint32(aw)<uint32(av))+base.B2i32(uint32(bk)<uint32(aw))
ax=bl+base.I32_wrap_i64(int64(uint64(dC)>>(uint(c)%64)))
bm=ax+base.I32_wrap_i64(int64(uint64(dD)>>(uint(c)%64)))
dF=dE*dE+base.I64_extend_i32_u(bm)
*_u32(a,uint32(f)+56)=uint32(dF)
*_i32(a,uint32(f)+60)=base.I32_wrap_i64(int64(uint64(dF)>>(uint(c)%64)))+(base.B2i32(uint32(ax)<uint32(bl))+base.B2i32(uint32(bm)<uint32(ax)))
goto c
j:k= *_i32(a,uint32(h))
e= *_i32(a,uint32(l1))
bE=int64(*_u32(a,uint32(e)))
bF=bE*bE
*_u32(a,uint32(k))=uint32(bF)
d9=int64(*_u32(a,uint32(e)))
ea=int64(*_u32(a,uint32(e)+4))
bG=d9*ea
g=32
bH=bG+int64(uint64(bF)>>(uint(g)%64))
j=4294967295
bI=bH&j+bG
*_u32(a,uint32(k)+4)=uint32(bI)
aN=base.I32_wrap_i64(int64(uint64(bI)>>(uint(g)%64)))
aO=aN+base.I32_wrap_i64(int64(uint64(bH)>>(uint(g)%64)))
bJ=int64(*_u32(a,uint32(e)+4))
bK=base.I64_extend_i32_u(aO)+bJ*bJ
eb=int64(*_u32(a,uint32(e)))
ec=int64(*_u32(a,uint32(e)+8))
bL=eb*ec
bM=bK&j+bL
bN=bM&j+bL
*_u32(a,uint32(k)+8)=uint32(bN)
ed=int64(*_u32(a,uint32(e)))
ee=int64(*_u32(a,uint32(e)+12))
bO=ed*ee
aP=base.I32_wrap_i64(int64(uint64(bK)>>(uint(g)%64)))
t=aP+base.B2i32(uint32(aO)<uint32(aN))
u=t+base.I32_wrap_i64(int64(uint64(bM)>>(uint(g)%64)))
aQ=u+base.I32_wrap_i64(int64(uint64(bN)>>(uint(g)%64)))
bP=bO+base.I64_extend_i32_u(aQ)
bQ=bP&j+bO
ef=int64(*_u32(a,uint32(e)+4))
eg=int64(*_u32(a,uint32(e)+8))
bR=ef*eg
bS=bQ&j+bR
bT=bS&j+bR
*_u32(a,uint32(k)+12)=uint32(bT)
aR=base.B2i32(uint32(t)<uint32(aP))+base.B2i32(uint32(u)<uint32(t))+base.B2i32(uint32(aQ)<uint32(u))
v=aR+base.I32_wrap_i64(int64(uint64(bP)>>(uint(g)%64)))
w=v+base.I32_wrap_i64(int64(uint64(bQ)>>(uint(g)%64)))
x=w+base.I32_wrap_i64(int64(uint64(bS)>>(uint(g)%64)))
aS=x+base.I32_wrap_i64(int64(uint64(bT)>>(uint(g)%64)))
bU=int64(*_u32(a,uint32(e)+8))
bV=base.I64_extend_i32_u(aS)+bU*bU
eh=int64(*_u32(a,uint32(e)+4))
ei=int64(*_u32(a,uint32(e)+12))
bW=eh*ei
bX=bV&j+bW
bY=bX&j+bW
*_u32(a,uint32(k)+16)=uint32(bY)
ej=int64(*_u32(a,uint32(e)+8))
ek=int64(*_u32(a,uint32(e)+12))
bZ=ej*ek
aT=base.B2i32(uint32(v)<uint32(aR))+base.B2i32(uint32(w)<uint32(v))+base.B2i32(uint32(x)<uint32(w))+base.B2i32(uint32(aS)<uint32(x))
y=aT+base.I32_wrap_i64(int64(uint64(bV)>>(uint(g)%64)))
z=y+base.I32_wrap_i64(int64(uint64(bX)>>(uint(g)%64)))
aU=z+base.I32_wrap_i64(int64(uint64(bY)>>(uint(g)%64)))
b0=bZ+base.I64_extend_i32_u(aU)
b1=b0&j+bZ
*_u32(a,uint32(k)+20)=uint32(b1)
b2=int64(*_u32(a,uint32(e)+12))
aV=base.B2i32(uint32(y)<uint32(aT))+base.B2i32(uint32(z)<uint32(y))+base.B2i32(uint32(aU)<uint32(z))
A=aV+base.I32_wrap_i64(int64(uint64(b0)>>(uint(g)%64)))
aW=A+base.I32_wrap_i64(int64(uint64(b1)>>(uint(g)%64)))
b3=b2*b2+base.I64_extend_i32_u(aW)
*_u32(a,uint32(k)+24)=uint32(b3)
*_i32(a,uint32(k)+28)=base.I32_wrap_i64(int64(uint64(b3)>>(uint(g)%64)))+(base.B2i32(uint32(A)<uint32(aV))+base.B2i32(uint32(aW)<uint32(A)))
goto c
l:dN= *_i32(a,uint32(h))
dO= *_i32(a,uint32(l1))
Fn17393(m,dN,dO,i,r)
a=m.M
goto c
m:bp=bo
goto n
o:az=ay
goto p
q:bq=8
goto r
s:aB=aA
goto t
u:br=4
goto v
w:aD=aC
goto x
y:bs=2
goto z
A:bt=aE
goto B
C:dP=Fn17313(m,o,int32(4)<<(uint(bu)%32))
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP==0{n=l
goto b
}
dR= *_i32(a,uint32(h))
dS= *_i32(a,uint32(l1))
dT= *_i32(a,uint32(o))
Fn17394(m,dR,dS,i,dT)
a=m.M
goto c
D:dZ=Fn17312(m,l0,h)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{n=l
goto b
}
goto E
F:bv= *_i32(a,uint32(l2)+36)
if bv!=0{goto H
}
d1= *_i32(a,uint32(l2)+24)
bw=d1-1
*_i32(a,uint32(l2)+24)=bw
aF= *_i32(a,uint32(l2)+32)
d2= *_i32(a,uint32(l2)+20)
p= *_i32(a,uint32(d2+bw<<2))
if uint32(aF)<=uint32(p){goto e
}
bx= *_i32(a,uint32(l2)+12)
q=aF-p
*_i32(a,uint32(l2)+12)=bx-q
aG=1
aH=(bx-aG)&15
if q&aG==0{aI=q
aJ=aH
goto f
}
by=1
bz=q-by
if aH!=0{aI=bz
aJ=aH-by
goto f
}
d3= *_i32(a,uint32(l2)+4)
d4= *_i32(a,uint32(d3)+320)
*_i32(a,uint32(l2)+4)=d4
aI=bz
aJ=15
f:if aF==p+aG{goto e
}
aK=aJ
bA=aI
I:if aK==0{goto J
}
aL=aK-1
K:if aL!=0{goto L
}
d7= *_i32(a,uint32(l2)+4)
d8= *_i32(a,uint32(d7)+320)
*_i32(a,uint32(l2)+4)=d8
bB=15
M:bC=bA-2
if bC!=0{aK=bB
bA=bC
goto I
}
e: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=p
goto d
H: *_i32(a,uint32(l2)+36)=bv-1
goto d
J:d5= *_i32(a,uint32(l2)+4)
d6= *_i32(a,uint32(d5)+320)
*_i32(a,uint32(l2)+4)=d6
aL=15
goto K
L:bB=aL-1
goto M
}
func Fn17403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,k,l,r,s,t,n,u,o,v,e,w,b,x int32
var f,g,y,z,A,B,d,h,p,q int32
c= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(c){goto e
}
k= *_i32(a,uint32(l0)+8)
if uint32(l1)<=uint32(k){goto f
}
if 1610612733<=uint32(l1){goto g
}
o=3
v=base.I32_div_u_s(l1+o,o)
e=v<<2
w=int32(*_u8(a,uint32(l0)+12))
if w&1!=0{goto h
}
z= *_i32(a,uint32(l0)+4)
A=Fn18830(m,z,k,e,9124351,132)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
c:if d!=0{h=d
goto d
}
return 0
b: *_i32(a,uint32(l0))=l1
return l1
e:i= *_i32(a,uint32(l0)+4)
if i==0{goto b
}
j=c-l1
if j==0{goto b
}
base.MemoryFill(m,l1+i,int32(0),j)
*_i32(a,uint32(l0))=l1
return l1
f:l=l1-c
if l==0{goto b
}
r= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,r+c,int32(0),l)
*_i32(a,uint32(l0))=l1
return l1
g:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9124351,125,8767437)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
n=0
Fn17930(m,7,524550,n,n)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
d: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=h
p= *_i32(a,uint32(l0))
q=l1-p
if q==0{goto b
}
base.MemoryFill(m,h+p,int32(0),q)
goto b
h:b=Fn18826(m,e,9124351,60)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{d=b
goto c
}
if b==0{d=b
goto c
}
g= *_i32(a,uint32(l0))
if g!=0{goto i
}
j:Fn18836(m,f,g,9124351,64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=b
goto d
i:base.MemoryCopy(m,b,f,g)
goto j
}
func Fn17493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,b,A,B,aH,l,aI,C,aJ,D,aK,E,aL,n,aM,F int32
var aN,G,aO,g,c,aP,h,H,i,I,J,u,K,L,N,O int32
var aQ,aR,P,Q,aS,aT,R,aU,aV,d,f,S,T,v,U,V int32
var W,X,aW,aX,Y,Z,aY,aZ,aa,a0,a1,e,ab,p,o int32
var ac,a2,a3,j,a4,ad,a5,a6,k,a7,w,q,ae,af,ag,ah int64
var ai,x,aj,ak,al,am,an,r,ao,ap,aq,y,s,ar,as,at int64
var au,av,z,aw,ax,ay,az,aA,t,aB,aC,aD,a8,a9,aE,aF int64
var ba int64
_,_=aI,aM
aG=m.G0
b=aG-112
m.G0=b
if l2==0{goto i
}
aK=Fn17490(m,b+56,l2)
a=m.M
if aK!=0{goto e
}
o=0
c:m.G0=b+112
return o
e:if l3==0{goto j
}
aO=Fn17490(m,b+8,l3)
a=m.M
if aO!=0{goto f
}
o=0
goto c
i:A=8
B=b+A
aH=m.G0
l=aH-16
m.G0=l
*_i64(a,uint32(l)+8)=0
ac=1000000000
aI=Fn37745(m,0,ac,l+A)
a=m.M
a2= *_i64(a,uint32(l)+8)
a3=base.I64_div_u_s(a2,ac)
if B!=0{goto k
}
l:m.G0=l+16
j=0
*_i64(a,uint32(b)+96)=j
*_i64(a,uint32(b)+88)=j
*_i64(a,uint32(b)+80)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+56)=j
C=b+56
a4= *_i64(a,uint32(b+8))
aJ=Fn17482(m,a4,C)
a=m.M
if aJ!=0{goto m
}
D=0
n:if D!=0{goto e
}
o=0
goto c
k: *_i64(a,uint32(B))=a3
goto l
m:D=C
goto n
f:g=b+56
c=0
aP=m.G0
h=aP-16
m.G0=h
H=8
i=b+H
I= *_i32(a,uint32(i)+20)
w=base.I64_extend_i32_s(I)+1900
if 9999<uint64(w){d=c
goto a
}
J= *_i32(a,uint32(i)+12)
if J<=0{d=c
goto a
}
u= *_i32(a,uint32(i)+16)
q=base.I64_extend_i32_s(u)+1
if 12<uint64(q){d=c
goto a
}
K= *_i32(a,uint32(i))
L= *_i32(a,uint32(i)+4)
N= *_i32(a,uint32(i)+8)
ae=int64(1)<<(uint(q)%64)
if ae&5546!=0{x=31
goto g
}
if ae&2640==0{goto o
}
x=30
g:aj=base.I64_extend_i32_s(J)
if uint64(x)<uint64(aj){d=c
goto a
}
if 59<K{d=c
goto a
}
if 59<L{d=c
goto a
}
if 23<N{d=c
goto a
}
ak=base.I64_extend_i32_s(K)
al=base.I64_extend_i32_s(L)
am=base.I64_extend_i32_s(N)
if ak|(al|am)<0{d=c
goto a
}
P=1
if P<u{goto p
}
an=9
q:Q=2
aS=base.I32_div_u_s((base.I32_wrap_i64(an+q)*153+Q)&65535,int32(5))
r=w-base.I64_extend_i32_u(base.B2i32(u<Q))
if r<0{goto r
}
ao=r
s:aT=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ao)),int32(400))
ap=base.I64_extend16_s(base.I64_extend_i32_u(aT))
aq=ap*-400+r
R=base.I32_extend16_s(base.I32_wrap_i64(aq))
aU=base.I32_div_s(R,int32(4))
aV=base.I32_div_s(R,int32(-100))
*_i64(a,uint32(h+H))=am*3600+al*60+ak+(aj+base.I64_extend_i32_u(aS)+ap*146097+aq*365+base.I64_extend16_s(base.I64_extend_i32_u(aU))+base.I64_extend16_s(base.I64_extend_i32_u(aV)))*86400-62162121600
d=P
a:if d==0{p=c
goto d
}
f=0
S= *_i32(a,uint32(g)+20)
y=base.I64_extend_i32_s(S)+1900
if 9999<uint64(y){e=f
goto b
}
T= *_i32(a,uint32(g)+12)
if T<=0{e=f
goto b
}
v= *_i32(a,uint32(g)+16)
s=base.I64_extend_i32_s(v)+1
if 12<uint64(s){e=f
goto b
}
U= *_i32(a,uint32(g))
V= *_i32(a,uint32(g)+4)
W= *_i32(a,uint32(g)+8)
ar=int64(1)<<(uint(s)%64)
if ar&5546!=0{z=31
goto h
}
if ar&2640==0{goto t
}
z=30
h:aw=base.I64_extend_i32_s(T)
if uint64(z)<uint64(aw){e=f
goto b
}
if 59<U{e=f
goto b
}
if 59<V{e=f
goto b
}
if 23<W{e=f
goto b
}
ax=base.I64_extend_i32_s(U)
ay=base.I64_extend_i32_s(V)
az=base.I64_extend_i32_s(W)
if ax|(ay|az)<0{e=f
goto b
}
Y=1
if Y<v{goto u
}
aA=9
v:Z=2
aY=base.I32_div_u_s((base.I32_wrap_i64(aA+s)*153+Z)&65535,int32(5))
t=y-base.I64_extend_i32_u(base.B2i32(v<Z))
if t<0{goto w
}
aB=t
x:aZ=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(aB)),int32(400))
aC=base.I64_extend16_s(base.I64_extend_i32_u(aZ))
aD=aC*-400+t
aa=base.I32_extend16_s(base.I32_wrap_i64(aD))
a0=base.I32_div_s(aa,int32(4))
a1=base.I32_div_s(aa,int32(-100))
*_i64(a,uint32(h))=az*3600+ay*60+ax+(aw+base.I64_extend_i32_u(aY)+aC*146097+aD*365+base.I64_extend16_s(base.I64_extend_i32_u(a0))+base.I64_extend16_s(base.I64_extend_i32_u(a1)))*86400-62162121600
e=Y
b:if e==0{p=c
goto d
}
a8= *_i64(a,uint32(h)+8)
a9= *_i64(a,uint32(h))
aE=a8-a9
aF=base.I64_div_s(aE,int64(86400))
if l1!=0{goto y
}
z:ab=1
if l0==0{p=ab
goto d
}
*_u32(a,uint32(l0))=uint32(aF)
p=ab
d:m.G0=h+16
o=p
goto c
j:E=b+104
aL=m.G0
n=aL-16
m.G0=n
*_i64(a,uint32(n)+8)=0
ad=1000000000
aM=Fn37745(m,0,ad,n+8)
a=m.M
a5= *_i64(a,uint32(n)+8)
a6=base.I64_div_u_s(a5,ad)
if E!=0{goto A
}
B:m.G0=n+16
k=0
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
F=b+8
a7= *_i64(a,uint32(b+104))
aN=Fn17482(m,a7,F)
a=m.M
if aN!=0{goto C
}
G=0
D:if G!=0{goto f
}
o=0
goto c
A: *_i64(a,uint32(E))=a6
goto B
C:G=F
goto D
o:if q!=2{d=c
goto a
}
af=28
O=base.I32_wrap_i64(w)&65535
aQ=base.I32_rem_u_s(O,int32(100))
if aQ!=0{goto E
}
ag=af
F:if I&3!=0{goto G
}
ah=ag
H:aR=base.I32_rem_u_s(O,int32(400))
if aR!=0{goto I
}
ai=29
J:x=ai
goto g
E:ag=29
goto F
G:ah=af
goto H
I:ai=ah
goto J
p:an=65533
goto q
r:ao=r+65137
goto s
t:if s!=2{e=f
goto b
}
as=28
X=base.I32_wrap_i64(y)&65535
aW=base.I32_rem_u_s(X,int32(100))
if aW!=0{goto K
}
at=as
L:if S&3!=0{goto M
}
au=at
N:aX=base.I32_rem_u_s(X,int32(400))
if aX!=0{goto O
}
av=29
P:z=av
goto h
K:at=29
goto L
M:au=as
goto N
O:av=au
goto P
u:aA=65533
goto v
w:aB=t+65137
goto x
y:ba=aE-aF*86400
*_u32(a,uint32(l1))=uint32(ba)
goto z
}
func Fn18084(m*base.Module,l0 int32)int32{a:=m.M
var h,E,F,d,b,e,l,n,o,p,G,H,i,I,q,J int32
var r,K,L,N,O,P,f,c,s,j,t,Q,u,v,w,g int32
var R,S,x,y,z,A,B,T,U,C,V,W,k int32
var D int64
h=0
E=m.G0
F=m.G4
if E-F<65536{goto h
}
d=m.G0
b=d+ -64
m.G0=b
if l0==0{f=h
goto c
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto a
}
l= *_i32(a,uint32(e))
if base.B2i32(l!=256)&base.B2i32(l!=128)!=0{goto a
}
n= *_i32(a,uint32(e)+20)
if n==0{goto a
}
o= *_i32(a,uint32(n)+132)
if o==0{goto a
}
p= *_i32(a,uint32(e)+24)
if p==0{goto a
}
G=m.T0[o].(func(*base.Module,int32)int32)(m,p)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=G
i:if c==0{goto d
}
if c==0{goto e
}
s= *_i32(a,uint32(c))
if s==0{goto e
}
j=c
t=s
j:Q=Fn37990(m,8872313,t)
a=m.M
if Q==0{goto k
}
u=j+20
v= *_i32(a,uint32(u))
if v!=0{j=u
t=v
goto j
}
e:w=0
l:if w==0{goto d
}
*_i32(a,uint32(b)+12)=0
g=d+ -48
*_i64(a,uint32(g)+12)= -4294967292
*_i32(a,uint32(g)+8)=d+ -52
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8872313
*_i32(a,uint32(b)+52)=0
D=0
*_i64(a,uint32(b)+44)=D
*_i64(a,uint32(b)+36)=D
R=Fn18005(m,l0,d+-48)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
x= -1
y= *_i32(a,uint32(b)+12)
if y<=0{goto m
}
z=y
n:if R!=1{goto o
}
A=z
p:k=A
f:m.G0=b- -64
return k
h:base.Wasm_trap_unreachable()
for{}
d:if l0!=0{goto q
}
g:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Fn17929(m,9133708,796,8869861)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
C=0
Fn17930(m,6,159,C,C)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
k= -1
goto f
c:c=f
goto i
a:i= *_i32(a,uint32(l0)+4)
if i==0{f=h
goto c
}
I= *_i32(a,uint32(i)+100)
if I==0{f=h
goto c
}
q= *_i32(a,uint32(i)+36)
if q==0{goto r
}
J= *_i32(a,uint32(q)+108)
r=J
s:K= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(L)+100)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,K,r)
a=m.M
P=m.ExcPending
if P==0{f=O
goto c
}
b:return 0
r:r=0
goto s
k:w=j
goto l
m:z=x
goto n
o:A=x
goto p
t:W= *_i32(a,uint32(B)+8)
k=W
goto f
q:B= *_i32(a,uint32(l0))
if B!=0{goto t
}
goto g
goto g
}
func Fn18386(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,o,p,b,f,q,r,c,s,t,u,g,v,w,x int32
var y,z,A,B,C,D,E,F,G,h,i,H,I,j,J,K int32
var L,N,k,O,P,Q,l,R,S,d int32
_=C
e=0
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
b=p-112
m.G0=b
f=b+108
if f!=0{goto e
}
f:c=Fn18566(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto g
}
w= *_i32(a,uint32(b)+108)
x=Fn19065(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn18567(m,c,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto h
}
h= *_i32(a,uint32(c)+8)
i= *_i32(a,uint32(h)+160)
if i!=0{goto i
}
j= *_i32(a,uint32(h)+36)
if j!=0{goto j
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9118696,56,8420797)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l=0
Fn17930(m,6,144,l,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:Fn18570(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=e
c:m.G0=b+112
return d
d:base.Wasm_trap_unreachable()
for{}
e:q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q))
*_i32(a,uint32(f))=r
goto f
a:return 0
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9118696,36,8420797)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,6,524294,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=e
goto c
h:B= *_i32(a,uint32(b)+108)
C=Fn17010(m,b+16,80,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9118696,42,8420797)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b))=b+16
Fn17930(m,6,118,8607934,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:H=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l0,l1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
d=c
goto c
j:J=m.T0[j].(func(*base.Module,int32,int32)int32)(m,c,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto k
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9118696,52,8420797)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=0
Fn17930(m,6,145,k,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
k:d=c
goto c
}
func Fn18822(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,b,w,x,l,y,n,e,i,g,z,A,B,c int32
var o,d,f,j,k,C,h,D,p,E,q,r,F,s,G,H int32
var I,J,K int32
t=Fn19032(m,28161988,11641)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[136]))
if v==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[137]))
if b==0{goto a
}
if l1==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[137]))=0
g:l= *_i32(a,uint32(b))
if l==0{goto h
}
y= *_i32(a,uint32(l))
n=y
i:if 0<n{goto j
}
k:G= *_i32(a,uint32(b)+4)
if l1!=0{goto l
}
a:return
b:return
f:w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(w))
if x==1{goto g
}
goto a
h:n= -1
goto i
j:e=0
m:i= *_i32(a,uint32(b))
g=0
if i==g{c=g
goto c
}
if e<0{c=g
goto c
}
z= *_i32(a,uint32(i))
if z<=e{c=g
goto c
}
A= *_i32(a,uint32(i)+4)
B= *_i32(a,uint32(A+e<<2))
c=B
c:if c==0{goto n
}
o= *_i32(a,uint32(c))
if o==0{goto o
}
f=o
k=0
d=f
j=k
d:if l1==0{goto p
}
q:h= *_i32(a,uint32(d)+12)
if j!=0{goto r
}
*_i32(a,uint32(c))=h
s:Fn18829(m,d,9132944,472)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if h!=0{f=h
d=f
goto d
}
o:if l1==0{goto e
}
Fn18829(m,c,9132944,479)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
e:q=e+1
r= *_i32(a,uint32(b))
if r==0{goto t
}
F= *_i32(a,uint32(r))
s=F
u:if q<s{e=q
goto m
}
goto k
n:if l1!=0{goto a
}
return
v:p= *_i32(a,uint32(d)+12)
if p!=0{f=p
k=d
d=f
j=k
goto d
}
goto e
p:C= *_i32(a,uint32(d))
if C!=l0{goto v
}
goto q
r: *_i32(a,uint32(j)+12)=h
goto s
t:s= -1
goto u
l:Fn19031(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(b))
Fn19439(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
Fn18829(m,b,9132944,484)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto a
goto a
}
func Fn18883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ai,aj,ak,al,e,f,g,am,D,an,h,c,E,F,G,i int32
var H,I,j,k,J,K,l,n,L,o,p,N,q,r,O,P int32
var Q,R,S,T,U,V,ao,s,W,X,t,Y,u,v,Z,w int32
var x,aa,y,z,ab,ac,d,ap,aq,ad,ar,as,at,au,ae,av int32
var af,ag,aw,A,B,b,ax,C,ay,az,aA,aB,aC,aD,ah int32
if l2!=0{goto d
}
A=l3
B=0
e:b=Fn18827(m,40,9132556,55)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if b!=0{goto f
}
ah=0
g:return ah
d:if l4!=2{goto b
}
ai= *_i32(a,uint32(l2)+12)
if base.B2i32(ai!=0)==0{goto b
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9132556,265,9251707)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17930(m,15,524556,9232642,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return 0
b:e=0
f= *_i32(a,uint32(l2)+4)
g=f-1
am=int32(*_u8(a,uint32(l2)+16))
if am&4!=0{goto h
}
if f==0{goto i
}
ao= *_i32(a,uint32(l2))
s= *_i32(a,uint32(ao+g<<2))
W=0
X=16
t=int32(uint32(s)>>(uint(X)%32))
if t!=0{goto j
}
Y=W
k:if t!=0{goto l
}
u=s
m:v=int32(uint32(u)>>8)
if v!=0{goto n
}
Z=0
o:if v!=0{goto p
}
w=u
q:x=int32(uint32(w)>>4)
if x!=0{goto r
}
aa=0
s:if x!=0{goto t
}
y=w
u:z=int32(uint32(y)>>2)
if z!=0{goto v
}
ab=0
w:if z!=0{goto x
}
ac=y
y:d=g<<5|base.B2i32(s!=W)|Y|Z|aa|ab+base.B2i32(1<uint32(ac))
c:if d<= -15{goto z
}
as=base.I32_div_s(d+7,int32(8))
if uint32(l3)<uint32(as){goto A
}
af=1
if uint32(l3)<=uint32(af){goto B
}
ag=l3
C:aw= *_i32(a,uint32(l2)+16)
A=ag
B=base.B2i32(aw&8==8)
goto e
a:return 0
h:D= *_i32(a,uint32(l2)+8)
if 0<D{goto D
}
U=e
E:if f!=0{goto F
}
V=0
G:d=V
goto c
D:an= *_i32(a,uint32(l2))
h=an
c=g
E=e
F=D
G=e
H:if c!=0{goto I
}
i= -1
J:H=0
I=16
j= *_i32(a,uint32(h))
k=int32(uint32(j)>>(uint(I)%32))
if k!=0{goto K
}
J=H
L:K=0
if k!=0{goto M
}
l=j
N:n=int32(uint32(l)>>8)
if n!=0{goto O
}
L=K
P:if n!=0{goto Q
}
o=l
R:p=int32(uint32(o)>>4)
if p!=0{goto S
}
N=0
T:if p!=0{goto U
}
q=o
V:r=int32(uint32(q)>>2)
if r!=0{goto W
}
O=0
X:if r!=0{goto Y
}
P=q
Z:if c!=0{goto aa
}
Q=J|base.B2i32(j!=K)|L|N|O+base.B2i32(1<uint32(P))
ab:R=(i^-1)&32+E+Q
S=1
T=F-S
if T!=0{h=h+4
c=c-S
E=R
F=T
G=i
goto H
}
U=R
goto E
I:i=G
goto J
K:J=I
goto L
M:l=k
goto N
O:L=8
goto P
Q:o=n
goto R
S:N=4
goto T
U:q=p
goto V
W:O=2
goto X
Y:P=r
goto Z
aa:Q=H
goto ab
F:V=U
goto G
i:d=0
goto c
j:Y=X
goto k
l:u=t
goto m
n:Z=8
goto o
p:w=v
goto q
r:aa=4
goto s
t:y=x
goto u
v:ab=2
goto w
x:ac=z
goto y
z:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9132556,272,9251707)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ad=0
Fn17930(m,15,115,ad,ad)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
A:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9132556,276,9251707)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
ae=0
Fn17930(m,15,116,ae,ae)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return 0
B:ag=af
goto C
f: *_i32(a,uint32(b)+12)=A
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l1
C=int32(uint32(A+7)>>3)
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+16)=C
if B!=0{goto ac
}
az= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=az+C
ad:aA= *_i32(a,uint32(l0)+8)
aB=Fn19448(m,aA,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB<=0{goto ae
}
*_i32(a,uint32(b)+20)=l2
ah=1
goto g
ac:ay= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ay+C
goto ad
ae:Fn18829(m,b,9132556,68)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return 0
}
func Fn18898(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,p,q,d,b,g,h,e,i,r,j,k,s,t,u,l int32
var v,w,x,n,y,z,A,B,o,f,C int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto d
}
o=1
e: *_i32(a,uint32(l0)+16)=l2
return o
b:C= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=C
return 1
c:if f==0{goto b
}
base.MemoryCopy(m,c,l1,f)
goto b
d:p= *_i32(a,uint32(l0)+4)
switch p-1{case 0:goto f
case 1:goto g
default:}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,227,8481222)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=0
Fn17930(m,15,124,n,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+16)=l2
return 0
g:z= *_i32(a,uint32(l0)+12)
A=Fn18905(m,c,z,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto b
}
o=0
goto e
f:q=int32(*_i8(a,uint32(l1+l2-1)))
d=q>>7
b= *_i32(a,uint32(l0)+12)
if uint32(l2)<uint32(b){goto h
}
h=l1+b
if l2!=b{goto i
}
j:s=int32(*_u8(a,uint32(h-1)))
if 0<=base.I32_extend8_s(s^d){f=b
goto c
}
k:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=0
Fn17930(m,15,126,l,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+16)=l2
return 0
h:g=b-l2
if g!=0{goto l
}
m:f=l2
goto c
l:base.MemoryFill(m,l2+c,d,g)
goto m
i:e=h
i=l2-b
n:r=int32(*_u8(a,uint32(e)))
if r!=d&255{goto k
}
j=1
k=i-j
if k!=0{e=e+j
i=k
goto n
}
goto j
a:return 0
}
func Fn19972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,H,e,k,I,s,J,K,L,N,O,l,P,t,Q,n int32
var f,o,i,R,S,T,b,U,u,p,V,v,w,x,y,z int32
var W,X,Y,Z,aa,A,q,ab,B,g,r,j,ac,ad,ae,h int32
var af,ag,ah,ai,C,D,aj,E,F,ak,G,d int32
var al,am int64
c=0
H=m.G0
e=H-48
m.G0=e
k= *_i32(a,uint32(l0)+24)
if k==c{d=c
goto a
}
if k==0{goto g
}
I= *_i32(a,uint32(k)+8)
s=I
h:if s==0{goto i
}
j:al= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(e)+16)=al
am= *_i64(a,uint32(l2))
*_i64(a,uint32(e)+8)=am
O= *_i32(a,uint32(l0)+24)
l=Fn19446(m,O,e+8)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if l<0{d=c
goto a
}
t= *_i32(a,uint32(l0)+24)
if t==0{goto k
}
Q= *_i32(a,uint32(t))
n=Q
l:if n<=l{d=c
goto a
}
f=l
m:o= *_i32(a,uint32(l0)+24)
i=0
if o==i{b=i
goto c
}
if f<0{b=i
goto c
}
R= *_i32(a,uint32(o))
if R<=f{b=i
goto c
}
S= *_i32(a,uint32(o)+4)
T= *_i32(a,uint32(S+f<<2))
b=T
c:U= *_i32(a,uint32(b)+4)
u=256
p=U&u
V= *_i32(a,uint32(l2)+4)
if p!=V&u{goto n
}
w=Fn17056(m,b,l2)
a=m.M
if p!=0{goto o
}
x=w
p:y=x
q:if y!=0{d=c
goto a
}
z= *_i32(a,uint32(b)+24)
if z==0{goto r
}
if l3!=0{goto s
}
Z= *_i32(a,uint32(l0)+12)
aa= *_i32(a,uint32(b)+24)
A=Z
q=aa
t:if q==0{goto u
}
ab= *_i32(a,uint32(q))
B=ab
v:if B<=0{goto f
}
g=0
w:r= *_i32(a,uint32(b)+24)
j=0
if r==j{h=j
goto d
}
if g<0{h=j
goto d
}
ac= *_i32(a,uint32(r))
if ac<=g{h=j
goto d
}
ad= *_i32(a,uint32(r)+4)
ae= *_i32(a,uint32(ad+g<<2))
h=ae
d:af= *_i32(a,uint32(h))
if af==4{goto x
}
y:C=g+1
D= *_i32(a,uint32(b)+24)
if D==0{goto z
}
aj= *_i32(a,uint32(D))
E=aj
A:if C<E{g=C
goto w
}
f:F=f+1
if F!=n{f=F
goto m
}
d=c
a:m.G0=e+48
return d
g:s=1
goto h
i:J= *_i32(a,uint32(l0)+132)
K= *_i32(a,uint32(J))
if base.B2i32(K==1)==0{d=c
goto a
}
L= *_i32(a,uint32(l0)+24)
Fn19455(m,L)
a=m.M
N=m.ExcPending
if N==0{goto j
}
b:return 0
k:n= -1
goto l
B:if l1!=0{goto C
}
D:ak= *_i32(a,uint32(b)+28)
if ak==8{goto E
}
G=1
F:d=G
goto a
n:if p!=0{goto G
}
v=1
H:y=v
goto q
G:v= -1
goto H
o:x=0-w
goto p
e:goto B
r:if l3==0{goto e
}
W= *_i32(a,uint32(l0)+12)
X=Fn19817(m,l3,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X!=0{goto f
}
goto e
s:A=l3
q=z
goto t
u:B= -1
goto v
x:ag= *_i32(a,uint32(h)+4)
ah=Fn19817(m,A,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{goto e
}
goto y
z:E= -1
goto A
C: *_i32(a,uint32(l1))=b
goto D
E:G=2
goto F
}
func Fn20503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aw,j,b,ax,t,u,v,w,x,y,z,A,B,C,D,E int32
var F,k,l,G,d,n,H,I,J,K,e,L,N,O,P,Q int32
var f,R,S,g,T,U,V,W,h,X,Y,Z,aa,c,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,o,p,q,ay,az,aA,i,r,av,s int32
aw=m.G0
j=16
b=aw-j
m.G0=b
ax= *_i32(a,uint32(l7))
t=int32(*_u8(a,uint32(l6)+7))
*_u8(a,uint32(b)+15)=uint8(t)
u=int32(*_u8(a,uint32(l6)+6))
*_u8(a,uint32(b)+14)=uint8(u)
v=int32(*_u8(a,uint32(l6)+5))
*_u8(a,uint32(b)+13)=uint8(v)
w=int32(*_u8(a,uint32(l6)+4))
*_u8(a,uint32(b)+12)=uint8(w)
x=int32(*_u8(a,uint32(l6)+3))
*_u8(a,uint32(b)+11)=uint8(x)
y=int32(*_u8(a,uint32(l6)+2))
*_u8(a,uint32(b)+10)=uint8(y)
z=int32(*_u8(a,uint32(l6)+1))
*_u8(a,uint32(b)+9)=uint8(z)
A=int32(*_u8(a,uint32(l6)))
*_u8(a,uint32(b)+8)=uint8(A)
B=8
C=24
D=w|v<<(uint(B)%32)|u<<(uint(j)%32)|t<<(uint(C)%32)
*_i32(a,uint32(b)+4)=D
E=A|z<<(uint(B)%32)|y<<(uint(j)%32)|x<<(uint(C)%32)
*_i32(a,uint32(b))=E
F=ax&7
if l2==0{s=F
}else{k=l0
l=l1
G=l2
d=F
n=0
H=D
I=E
for{if d==0{J= *_i32(a,uint32(b))
K= *_i32(a,uint32(b)+4)
e=4
L=252645135
N=(J^int32(uint32(K)>>(uint(e)%32)))&L
O=N<<(uint(e)%32)^K
P=65535
Q=J^N
f=16
R=O&P^int32(uint32(Q)>>(uint(f)%32))
S=R^O
g=2
T=R<<(uint(f)%32)^Q
U=858993459
V=(int32(uint32(S)>>(uint(g)%32))^T)&U
W=V^T
h=8
X=V<<(uint(g)%32)^S
Y=16711935
Z=(int32(uint32(W)>>(uint(h)%32))^X)&Y
aa=Z^X
c=1
ab=Z<<(uint(h)%32)^W
ac=1431655765
ad=(int32(uint32(aa)>>(uint(c)%32))^ab)&ac
*_i32(a,uint32(b))=ad^ab
*_i32(a,uint32(b)+4)=ad<<(uint(c)%32)^aa
Fn20498(m,b,l3,c)
a=m.M
Fn20498(m,b,l4,0)
a=m.M
Fn20498(m,b,l5,c)
a=m.M
ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(b)+4)
ag=(ae^int32(uint32(af)>>(uint(c)%32)))&ac
ah=ag^ae
ai=ag<<(uint(c)%32)^af
aj=(int32(uint32(ah)>>(uint(h)%32))^ai)&Y
ak=aj^ai
al=aj<<(uint(h)%32)^ah
am=(int32(uint32(ak)>>(uint(g)%32))^al)&U
an=am<<(uint(g)%32)^ak
ao=al^am
ap=an&P^int32(uint32(ao)>>(uint(f)%32))
aq=ap^an
ar=ap<<(uint(f)%32)^ao
as=(int32(uint32(aq)>>(uint(e)%32))^ar)&L
*_i32(a,uint32(b))=as^ar
*_i32(a,uint32(b)+4)=as<<(uint(e)%32)^aq
at= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=at
au= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=au
o=n+1
p=at
q=au
}else{o=n
p=H
q=I
}
ay=int32(*_u8(a,uint32(b+8+d)))
az=int32(*_u8(a,uint32(k)))
aA=ay^az
*_u8(a,uint32(l))=uint8(aA)
i=1
r=(d+i)&7
av=G-i
if av!=0{k=k+i
l=l+i
G=av
d=r
n=o
H=p
I=q
continue
}
break
break
}
if o==0{s=r
}else{*_i32(a,uint32(l6)+4)=p
*_i32(a,uint32(l6))=q
s=r
}
}
*_i32(a,uint32(l7))=s
m.G0=b+16
return
}
func Fn20776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,f,k,c,d,l,g,n,o,p,q,r,s,t,u,v int32
var w,x,y,h,z,A,B,C,D,E,e,F,G,H,I,J int32
var K,L,P,N,b,i,O int32
var Q int64
if uint32(l3)<=uint32(l2){j=int32(uint32(l3)>>3)
f=l1
k=l2
for{if j!=0{c=f
d=l0
l=j
for{Q= *_i64(a,uint32(d))
g=4
n= *_i32(a,uint32(c+g))
o= -1431655766
p=3
q= -858993460
r=5
s= -252645136
t=n&o*p&q*r&s
u=17
v= *_i32(a,uint32(c))
w=16
x=1431655765
y=n&x
h=1
z=858993459
A=(int32(uint32(y)>>(uint(h)%32))|y)&z
B=2
C=252645135
D=(int32(uint32(A)>>(uint(B)%32))|A)&C
E=(int32(uint32(D)>>(uint(g)%32))|D)&16711935
e=8
F=v&x
G=(int32(uint32(F)>>(uint(h)%32))|F)&z
H=(int32(uint32(G)>>(uint(B)%32))|G)&C
I=int32(uint32(H)>>(uint(g)%32))|H
*_i64(a,uint32(d))=Q^(base.I64_extend_i32_u(t*u&-16777216|int32(uint32(v&o*p&q*r&s*u&-16711936*257)>>(uint(w)%32))|t*4352&16711680)<<32|base.I64_extend_i32_u((int32(uint32(E)>>(uint(e)%32))|E)<<(uint(w)%32)|(I&255|int32(uint32(I)>>(uint(e)%32))&65280)))
J=c+e
K=l-h
if K!=0{c=J
d=d+e
l=K
continue
}
break
break
}
L=J
}else{L=f
}
P=m.G0
N=208
b=P-N
m.G0=b
Fn20778(m,b,l0,0)
a=m.M
Fn20778(m,l0,b,1)
a=m.M
Fn20778(m,b,l0,2)
a=m.M
Fn20778(m,l0,b,3)
a=m.M
Fn20778(m,b,l0,4)
a=m.M
Fn20778(m,l0,b,5)
a=m.M
Fn20778(m,b,l0,6)
a=m.M
Fn20778(m,l0,b,7)
a=m.M
Fn20778(m,b,l0,8)
a=m.M
Fn20778(m,l0,b,9)
a=m.M
Fn20778(m,b,l0,10)
a=m.M
Fn20778(m,l0,b,11)
a=m.M
Fn20778(m,b,l0,12)
a=m.M
Fn20778(m,l0,b,13)
a=m.M
Fn20778(m,b,l0,14)
a=m.M
Fn20778(m,l0,b,15)
a=m.M
Fn20778(m,b,l0,16)
a=m.M
Fn20778(m,l0,b,17)
a=m.M
Fn20778(m,b,l0,18)
a=m.M
Fn20778(m,l0,b,19)
a=m.M
Fn20778(m,b,l0,20)
a=m.M
Fn20778(m,l0,b,21)
a=m.M
Fn20778(m,b,l0,22)
a=m.M
Fn20778(m,l0,b,23)
a=m.M
m.G0=b+N
i=k-l3
if uint32(l3)<=uint32(i){f=L
k=i
continue
}
break
break
}
O=i
}else{O=l2
}
return O
}
func Fn20886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,p,e,d,j,q,c,b,k,f,r,l,s,t,u,v int32
var w,x,g,h,y,z,A,B,C,D,i,E,F,G,H,I int32
var n,J int32
_,_,_,_,_,_=z,A,B,F,G,H
o=m.G0
p=m.G4
if o-p<65536{goto b
}
e=m.G0
d=e+ -64
m.G0=d
j= *_i32(a,uint32(l0))
q= *_i32(a,uint32(j)+144)
c= *_i32(a,uint32(q)+12)
b= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(j)+148)
r= *_i32(a,uint32(f)+28)
l= *_i32(a,uint32(f)+20)
s= *_i32(a,uint32(f)+40)
m.T0[s].(func(*base.Module,int32,int32))(m,d,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(f)+8)
m.T0[u].(func(*base.Module,int32,int32))(m,d,5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(f)+16)
m.T0[w].(func(*base.Module,int32,int32))(m,d,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
h=l4
c:m.T0[l].(func(*base.Module,int32,int32))(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.MemoryCopy(m,b,k,int32(112))
z=Fn20708(m,b,d,22)
a=m.M
A=Fn20708(m,b,l1,c)
a=m.M
*_i32(a,uint32(b)+108)=c
B=Fn20710(m,e+-32,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m.T0[l].(func(*base.Module,int32,int32))(m,l3,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
d:m.T0[r].(func(*base.Module,int32,int32))(m,l3,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.MemoryCopy(m,b,k,int32(112))
F=Fn20708(m,b,l3,22)
a=m.M
G=Fn20708(m,b,e+-32,c)
a=m.M
*_i32(a,uint32(b)+108)=c
H=Fn20710(m,e+-32,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=i+1
if n!=15{i=n
goto d
}
if c!=0{goto e
}
f:if g!=c<<1+2{g=g+1
h=h+c
goto c
}
Fn18832(m,e+-32,32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
m.G0=d- -64
return 1
b:base.Wasm_trap_unreachable()
for{}
a:return 0
e:base.MemoryCopy(m,h,e+-32,c)
goto f
}
func Fn21121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,e,n,o,p,f,q,g,r,c,s,t,u,v,w int32
var x,d,y,z,A,B,h,C,D,b,E,F,G,H,i,I int32
var J,K,L,N,O,j,P int32
_,_,_=y,F,K
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9118415,1530,8982454)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn17930(m,57,524550,j,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1530,8982454)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:if l2==0{goto f
}
g=0
r= *_i32(a,uint32(l0))
c=Fn20062(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{d=g
goto b
}
if l5!=0{goto g
}
h:v= *_i32(a,uint32(l0)+12)
w=Fn19122(m,13354,l0,9171568,c,l2,v,11782,l0+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=base.B2i32(0<w)
b:y=Fn17198(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return d
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g:t=Fn18940(m,l0+16,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=g
goto b
}
goto h
e:if l2==0{goto i
}
D= *_i32(a,uint32(l0))
b=Fn20062(m,D,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto j
}
H= *_i32(a,uint32(l0)+12)
i=0
I=Fn19122(m,13356,l0,9209550,b,l2,H,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17198(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.B2i32(0<I)
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
j:F=Fn17198(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
}
func Fn21123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,e,n,o,p,f,q,g,r,c,s,t,u,v,w int32
var x,d,y,z,A,B,h,C,D,b,E,F,G,H,i,I int32
var J,K,L,N,O,j,P int32
_,_,_=y,F,K
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9118415,1532,8982492)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn17930(m,57,524550,j,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1532,8982492)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:if l2==0{goto f
}
g=0
r= *_i32(a,uint32(l0))
c=Fn20062(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{d=g
goto b
}
if l5!=0{goto g
}
h:v= *_i32(a,uint32(l0)+12)
w=Fn19122(m,13354,l0,9171802,c,l2,v,11782,l0+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=base.B2i32(0<w)
b:y=Fn17198(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return d
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g:t=Fn18940(m,l0+16,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=g
goto b
}
goto h
e:if l2==0{goto i
}
D= *_i32(a,uint32(l0))
b=Fn20062(m,D,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto j
}
H= *_i32(a,uint32(l0)+12)
i=0
I=Fn19122(m,13356,l0,9209579,b,l2,H,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17198(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.B2i32(0<I)
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
j:F=Fn17198(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
}
func Fn21349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,e,n,o,p,f,q,g,r,c,s,t,u,v,w int32
var x,d,y,z,A,B,h,C,D,b,E,F,G,H,i,I int32
var J,K,L,N,O,j,P int32
_,_,_=y,F,K
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9118415,1740,8982573)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn17930(m,57,524550,j,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1740,8982573)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:if l2==0{goto f
}
g=0
r= *_i32(a,uint32(l0))
c=Fn20062(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{d=g
goto b
}
if l5!=0{goto g
}
h:v= *_i32(a,uint32(l0)+12)
w=Fn19122(m,13354,l0,9171568,c,l2,v,11782,l0+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=base.B2i32(0<w)
b:y=Fn17198(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return d
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g:t=Fn18940(m,l0+16,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=g
goto b
}
goto h
e:if l2==0{goto i
}
D= *_i32(a,uint32(l0))
b=Fn20062(m,D,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto j
}
H= *_i32(a,uint32(l0)+12)
i=0
I=Fn19122(m,13356,l0,9209550,b,l2,H,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17198(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.B2i32(0<I)
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
j:F=Fn17198(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
}
func Fn21359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,e,n,o,p,f,q,g,r,c,s,t,u,v,w int32
var x,d,y,z,A,B,h,C,D,b,E,F,G,H,i,I int32
var J,K,L,N,O,j,P int32
_,_,_=y,F,K
if l3!=0{goto c
}
if l4&1!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9118415,1760,8982660)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn17930(m,57,524550,j,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118415,1760,8982660)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
d:if l2==0{goto f
}
g=0
r= *_i32(a,uint32(l0))
c=Fn20062(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{d=g
goto b
}
if l5!=0{goto g
}
h:v= *_i32(a,uint32(l0)+12)
w=Fn19122(m,13354,l0,9171568,c,l2,v,11782,l0+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=base.B2i32(0<w)
b:y=Fn17198(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return d
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g:t=Fn18940(m,l0+16,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=g
goto b
}
goto h
e:if l2==0{goto i
}
D= *_i32(a,uint32(l0))
b=Fn20062(m,D,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto j
}
H= *_i32(a,uint32(l0)+12)
i=0
I=Fn19122(m,13356,l0,9209550,b,l2,H,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17198(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.B2i32(0<I)
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,57,786690,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
j:F=Fn17198(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
}
func Fn21904(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,w,b,q,c,g,h,i,k,l,x,y,z,r,A,B int32
var C,n,o,d,e,s,t,u,D,E,v,F,G,p,H,I int32
var j int32
f=0
w=m.G0
b=w-16
m.G0=b
if l0==f{goto h
}
if l1==0{goto b
}
q= *_i32(a,uint32(l1))
if q==0{goto b
}
c=l1
g=q
h=f
i=f
k=f
l=f
i:x=int32(*_u8(a,uint32(g)))
switch x-112{case 0:goto j
default:n=h
o=i
d=k
e=l
case 3:goto k
}
d:s=c+20
t= *_i32(a,uint32(s))
if t!=0{c=s
g=t
h=n
i=o
k=d
l=e
goto i
}
if d==0{goto e
}
*_i32(a,uint32(b)+12)=l0+8
u=l0+40
D=Fn18914(m,d,b+12,32,u)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto e
}
v=0
*_i32(a,uint32(u))=v
j=v
c:m.G0=b+16
return j
h:j=0
goto c
b:j=1
goto c
f:n=h
o=i
d=k
e=l
goto d
g:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9109877,r,8675878)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
goto c
k:z=Fn37990(m,9072677,g+1)
a=m.M
if z!=0{goto f
}
if i==0{n=h
o=c
d=c
e=l
goto d
}
r=321
goto g
j:y=Fn37990(m,8594314,g+1)
a=m.M
if y!=0{goto f
}
if h==0{n=c
o=i
d=k
e=c
goto d
}
r=310
goto g
a:return 0
e:if e==0{goto b
}
F= *_i32(a,uint32(l0)+4)
Fn18829(m,F,9121993,526)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=0
*_i32(a,uint32(l0)+4)=p
H=Fn18912(m,e,l0+4,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{j=p
goto c
}
goto b
goto b
}
func Fn22092(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,v,i,b,w,n,j,h,d,e,x,y,z,o,A,B int32
var C,f,g,p,q,k,l,r,D,s,E,F,G,t,H,I int32
var J,K,L,N,O,P,Q,u int32
c=0
v=m.G0
i=v-16
m.G0=i
b=Fn22094(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b!=0{goto f
}
g:u=0
h:m.G0=i+16
return u
a:return 0
f:if l1==0{k=c
l=c
goto c
}
n= *_i32(a,uint32(l1))
if n==0{k=c
l=c
goto c
}
j=l1
h=n
d=c
e=c
i:x=int32(*_u8(a,uint32(h)))
switch x-100{case 0:goto j
default:f=d
g=e
case 12:goto k
}
b:p=j+20
q= *_i32(a,uint32(p))
if q!=0{j=p
h=q
d=f
e=g
goto i
}
k=f
l=g
c:r=b+8
if l0==0{goto l
}
D= *_i32(a,uint32(l0)+4)
s=D
m:E=Fn20070(m,r,l,k,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto d
}
G= *_i32(a,uint32(r))
t=Fn18082(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if!(t<=0){*_i32(a,uint32(b)+16)=t
u=b
goto h
}
d:I= *_i32(a,uint32(b)+4)
Fn17985(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn20067(m,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+20)
Fn18832(m,b+32,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+24)
Fn18832(m,b+704,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18829(m,b,9119955,155)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto g
e:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9109053,o,8672039)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(i))=h
Fn17930(m,57,252,9040380,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
k:z=Fn37990(m,8594314,h+1)
a=m.M
if z!=0{f=d
g=e
goto b
}
if d==0{f=j
g=e
goto b
}
o=55
goto e
j:y=Fn37990(m,8464904,h+1)
a=m.M
if y!=0{f=d
g=e
goto b
}
if e==0{f=d
g=j
goto b
}
o=44
goto e
l:s=0
goto m
}
func Fn22611(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R int32
c=int32(*_u8(a,uint32(l0)+3))
*_u8(a,uint32(l1))=uint8(c)
d=int32(*_u16(a,uint32(l0)+2))
*_u8(a,uint32(l1)+1)=uint8(d)
e= *_i32(a,uint32(l0))
b=8
f=int32(uint32(e)>>(uint(b)%32))
*_u8(a,uint32(l1)+2)=uint8(f)
g= *_i32(a,uint32(l0))
*_u8(a,uint32(l1)+3)=uint8(g)
h=int32(*_u8(a,uint32(l0)+7))
*_u8(a,uint32(l1)+4)=uint8(h)
i=int32(*_u16(a,uint32(l0)+6))
*_u8(a,uint32(l1)+5)=uint8(i)
j= *_i32(a,uint32(l0)+4)
k=int32(uint32(j)>>(uint(b)%32))
*_u8(a,uint32(l1)+6)=uint8(k)
l= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(l1)+7)=uint8(l)
n=int32(*_u8(a,uint32(l0)+11))
*_u8(a,uint32(l1)+8)=uint8(n)
o=int32(*_u16(a,uint32(l0)+10))
*_u8(a,uint32(l1)+9)=uint8(o)
p= *_i32(a,uint32(l0)+8)
q=int32(uint32(p)>>(uint(b)%32))
*_u8(a,uint32(l1)+10)=uint8(q)
r= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(l1)+11)=uint8(r)
s=int32(*_u8(a,uint32(l0)+15))
*_u8(a,uint32(l1)+12)=uint8(s)
t=int32(*_u16(a,uint32(l0)+14))
*_u8(a,uint32(l1)+13)=uint8(t)
u= *_i32(a,uint32(l0)+12)
v=int32(uint32(u)>>(uint(b)%32))
*_u8(a,uint32(l1)+14)=uint8(v)
w= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(l1)+15)=uint8(w)
x=int32(*_u8(a,uint32(l0)+19))
*_u8(a,uint32(l1)+16)=uint8(x)
y=int32(*_u16(a,uint32(l0)+18))
*_u8(a,uint32(l1)+17)=uint8(y)
z= *_i32(a,uint32(l0)+16)
A=int32(uint32(z)>>(uint(b)%32))
*_u8(a,uint32(l1)+18)=uint8(A)
B= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(l1)+19)=uint8(B)
C=int32(*_u8(a,uint32(l0)+23))
*_u8(a,uint32(l1)+20)=uint8(C)
D=int32(*_u16(a,uint32(l0)+22))
*_u8(a,uint32(l1)+21)=uint8(D)
E= *_i32(a,uint32(l0)+20)
F=int32(uint32(E)>>(uint(b)%32))
*_u8(a,uint32(l1)+22)=uint8(F)
G= *_i32(a,uint32(l0)+20)
*_u8(a,uint32(l1)+23)=uint8(G)
H=int32(*_u8(a,uint32(l0)+27))
*_u8(a,uint32(l1)+24)=uint8(H)
I=int32(*_u16(a,uint32(l0)+26))
*_u8(a,uint32(l1)+25)=uint8(I)
J= *_i32(a,uint32(l0)+24)
K=int32(uint32(J)>>(uint(b)%32))
*_u8(a,uint32(l1)+26)=uint8(K)
L= *_i32(a,uint32(l0)+24)
*_u8(a,uint32(l1)+27)=uint8(L)
N=int32(*_u8(a,uint32(l0)+31))
*_u8(a,uint32(l1)+28)=uint8(N)
O=int32(*_u16(a,uint32(l0)+30))
*_u8(a,uint32(l1)+29)=uint8(O)
P= *_i32(a,uint32(l0)+28)
Q=int32(uint32(P)>>(uint(b)%32))
*_u8(a,uint32(l1)+30)=uint8(Q)
R= *_i32(a,uint32(l0)+28)
*_u8(a,uint32(l1)+31)=uint8(R)
return
}
func Fn22664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var I,e,b,J,o,p,q,r,s,t,u,v,w,x,y,z int32
var A,f,g,B,c,h,C,D,E,F,G,i,j,k,K,L int32
var N,d,l,H,n int32
I=m.G0
e=16
b=I-e
m.G0=b
J= *_i32(a,uint32(l5))
o=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(b)+15)=uint8(o)
p=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(b)+14)=uint8(p)
q=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(b)+13)=uint8(q)
r=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(b)+12)=uint8(r)
s=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(b)+11)=uint8(s)
t=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(b)+10)=uint8(t)
u=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(b)+9)=uint8(u)
v=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(b)+8)=uint8(v)
w=8
x=24
y=r|q<<(uint(w)%32)|p<<(uint(e)%32)|o<<(uint(x)%32)
*_i32(a,uint32(b)+4)=y
z=v|u<<(uint(w)%32)|t<<(uint(e)%32)|s<<(uint(x)%32)
*_i32(a,uint32(b))=z
A=J&7
if l2==0{n=A
}else{f=l0
g=l1
B=l2
c=A
h=0
C=y
D=z
for{if c==0{E=1
Fn20497(m,b,l3,E)
a=m.M
F= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=F
G= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=G
i=h+E
j=G
k=F
}else{i=h
j=C
k=D
}
K=int32(*_u8(a,uint32(b+8+c)))
L=int32(*_u8(a,uint32(f)))
N=K^L
*_u8(a,uint32(g))=uint8(N)
d=1
l=(c+d)&7
H=B-d
if H!=0{f=f+d
g=g+d
B=H
c=l
h=i
C=j
D=k
continue
}
break
break
}
if i==0{n=l
}else{*_i32(a,uint32(l4)+4)=j
*_i32(a,uint32(l4))=k
n=l
}
}
*_i32(a,uint32(l5))=n
m.G0=b+16
return
}
func Fn22809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,q,r,f,s,t,u,v,g,w,d,x,y,h int32
var z,i,A,B,C,j,D,E,F,k,G,b,H,e,I,J int32
var K,L,N,O,P,Q,R,S,T,U,c,V,l int32
n=Fn22810(m,l0,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto c
}
l=0
d:return l
a:return 0
c:p= *_i32(a,uint32(l0)+4)
if p==0{goto e
}
t= *_i32(a,uint32(l0)+12)
if t==0{goto f
}
d= *_i32(a,uint32(l0+20))
if d==0{goto g
}
i=Fn18082(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i<=0{goto h
}
if uint32(l2)<uint32(i){goto i
}
b=Fn17984(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto j
}
e=0
I=Fn17991(m,b,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{c=e
goto b
}
K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l0)+16)
N=Fn17992(m,b,K,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{c=e
goto b
}
P= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(l0)+8)
R=Fn17992(m,b,P,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{c=e
goto b
}
T=Fn17994(m,b,l1,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=base.B2i32(T!=0)
b:Fn17985(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=c
goto d
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9130771,148,8877512)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,130,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9130771,153,8877512)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
Fn17930(m,57,131,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9130771,159,8877512)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn17930(m,57,122,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
h:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9130771,164,8877512)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
Fn17930(m,57,142,j,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
i:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9130771,168,8877512)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=0
Fn17930(m,57,202,k,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
j:c=0
goto b
}
func Fn22941(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,s,n,t,u,v,o,p,w,i,g,x,y,z,A int32
var B,C,D,q,E,j,F,G,H,I,k,J,l,c,f,K int32
var L,N,O,P,Q,r,R,S,T,U,V,W,h,d,X,Y int32
e=l1
b= *_i32(a,uint32(l0)+4)
s=int32(*_u16(a,uint32(b)+24))
if e==1{goto f
}
n=0
g:t=s&65503|n
*_u16(a,uint32(b)+24)=uint16(t)
u=int32(*_u8(a,uint32(l0)+9))
if u==0{goto h
}
i:o=0
p=Fn22934(m,l0,o,o)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if p!=0{d=p
goto b
}
j:i= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(i)+56)
x=int32(*_u8(a,uint32(g)+18))
if x==e{goto k
}
l:z=int32(*_u8(a,uint32(l0)+9))
if z==0{goto m
}
n:B=Fn22934(m,l0,2,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=B
o:if k!=0{d=k
goto b
}
J= *_i32(a,uint32(b)+12)
l=J
c:c= *_i32(a,uint32(l)+72)
f= *_i32(a,uint32(c)+20)
K=int32(*_u8(a,uint32(c)+28))
if K&4==0{goto d
}
L= *_i32(a,uint32(f)+28)
N= *_i32(a,uint32(c)+24)
if uint32(L)<uint32(N){goto d
}
O= *_i32(a,uint32(f)+104)
if O==0{goto p
}
P=Fn22942(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=P
e:if h!=0{d=h
goto b
}
p: *_u8(a,uint32(g)+19)=uint8(e)
*_u8(a,uint32(g)+18)=uint8(e)
d=0
b:X=int32(*_u16(a,uint32(b)+24))
Y=X&65503
*_u16(a,uint32(b)+24)=uint16(Y)
return d
f:n=32
goto g
h:v=int32(*_u8(a,uint32(l0)+8))
if v!=0{goto j
}
goto i
a:return 0
k:y=int32(*_u8(a,uint32(g)+19))
if e==y{d=0
goto b
}
goto l
q:D= *_i32(a,uint32(l0))
q= *_i32(a,uint32(D)+504)
E= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(E))
F= *_i32(a,uint32(j)+104)
if q<=F{l=i
goto c
}
G=int32(*_u8(a,uint32(j)+6))
if G==0{l=i
goto c
}
H=Fn22936(m,j,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=H
goto o
m:A=int32(*_u8(a,uint32(l0)+8))
if 1<uint32(A){goto q
}
goto n
d:r= *_i32(a,uint32(f)+44)
if r!=0{d=r
goto b
}
R= *_i32(a,uint32(f)+156)
S= *_i32(a,uint32(f)+168)
if uint32(S)<uint32(R){goto r
}
V=Fn22944(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=V
goto e
r:T=Fn22943(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=T
goto e
}
func Fn23041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o,p,e,F,q,r,c,G,s,t,u,v,H,I int32
var f,g,h,w,J,K,x,y,z,A,d,B,L,N,i,j int32
var k,C,O,P,D,E,l int32
b=0
if l1==b{c=b
goto b
}
n=int32(*_u8(a,uint32(l1)))
if n==0{c=b
goto b
}
o=n
p=b
e=l1+1
e:F=int32(*_u8(a,uint32(o&255)+uint32(_consts[138])))
q=F+p
r=int32(*_u8(a,uint32(e)))
if r!=0{o=r
p=q
e=e+1
goto e
}
c=q
b:G=int32(*_u16(a,uint32(l0)+34))
s=c&255
t= *_i32(a,uint32(l0)+4)
u=int32(*_u8(a,uint32(l0+c&15)+64))
v=t+u*12
H=int32(*_u8(a,uint32(v)+7))
if s!=H{goto c
}
I= *_i32(a,uint32(v))
f=I
g=l1
f:h=int32(*_u8(a,uint32(f)))
w=int32(*_u8(a,uint32(g)))
if h==w{goto g
}
J=int32(*_u8(a,uint32(h)+uint32(_consts[138])))
K=int32(*_u8(a,uint32(w)+uint32(_consts[138])))
if J!=K{goto c
}
h:x=1
f=f+x
g=g+x
goto f
a:return l
c:y=1
z=base.I32_extend16_s(G)
if z<=y{goto i
}
A=z
j:d=0
k:B=t+d*12
L=int32(*_u8(a,uint32(B)+7))
if L!=s{goto d
}
N= *_i32(a,uint32(B))
i=N
j=l1
l:k=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(j)))
if k==C{goto m
}
O=int32(*_u8(a,uint32(k)+uint32(_consts[138])))
P=int32(*_u8(a,uint32(C)+uint32(_consts[138])))
if O!=P{goto d
}
n:D=1
i=i+D
j=j+D
goto l
g:if h!=0{goto h
}
l=u
goto a
i:A=y
goto j
o:l= -1
goto a
d:E=d+1
if E!=A{d=E
goto k
}
goto o
m:if k!=0{goto n
}
l=d
goto a
}
func Fn23113(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,o,g,b,d,p,e,c,q,r,s,t,u,v int32
var w,x,y,h,z,A,i,B,j,C,f,D,E,F,G int32
var H,I int64
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+52)
if o!=0{goto g
}
h:G=m.G0
m.G0=G+32
return
f:base.Wasm_trap_unreachable()
for{}
g:g= *_i32(a,uint32(l0))
if g!=0{goto i
}
j:if l1!=0{f=l1
goto a
}
I= *_i64(a,uint32(l0)+16)
if I==0{goto k
}
h=0
z= *_i32(a,uint32(l0)+52)
A= *(*int32)(unsafe.Add(a,_consts[139]))
i=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,z,1,h)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if i==0{f=h
goto a
}
j= *_i32(a,uint32(l0)+32)
if j!=0{goto l
}
m:f=1
a:D= *_i32(a,uint32(l0)+52)
E= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[E].(func(*base.Module,int32,int32))(m,D,f+1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto h
i:b=g
n:d= *_i32(a,uint32(b)+40)
p= *_i32(a,uint32(b)+24)
if uint32(p)<=uint32(l1){goto c
}
e= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(c)+8)
if b==q{goto o
}
p:if d==0{goto q
}
*_i32(a,uint32(d)+44)=e
if e!=0{goto d
}
*_i32(a,uint32(c))=d
e:s=int32(*_u16(a,uint32(b)+28))
t=s&65520|1
*_u16(a,uint32(b)+28)=uint16(t)
H= *_i64(a,uint32(b)+32)
if H!=0{goto c
}
u=int32(*_u8(a,uint32(c)+40))
if u==0{goto c
}
v= *_i32(a,uint32(c)+52)
w= *_i32(a,uint32(b))
x= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[x].(func(*base.Module,int32,int32,int32))(m,v,w,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:if d!=0{b=d
goto n
}
goto j
o: *_i32(a,uint32(c)+8)=e
goto p
d: *_i32(a,uint32(e)+40)=d
goto e
r:r=2
*_u8(a,uint32(c)+41)=uint8(r)
*_i32(a,uint32(c))=0
goto e
q: *_i32(a,uint32(c)+4)=e
if e==0{goto r
}
goto d
b:return
k:f=0
goto a
l:C= *_i32(a,uint32(i))
base.MemoryFill(m,C,int32(0),j)
goto m
}
func Fn23333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,e,A,f,b,d,l,n,o,g,h,p,B,C,q,i int32
var r,s,D,t,j,k,E,u,F,G,H,v,I,J,K,L int32
var N,w,c,O,P,Q,R,x,y int32
z=int32(*_u8(a,uint32(l4)))
e=l4+z
A=int32(*_u8(a,uint32(l2)))
f=l2+A
b=int32(*_u8(a,uint32(l2)+1))
d=int32(*_u8(a,uint32(l4)+1))
if b==d{goto c
}
t=b-d
if base.B2i32(7<uint32(d))&base.B2i32(8<=uint32(b))!=0{c=t
goto a
}
if 7<uint32(b){goto d
}
j=t
e:if 7<uint32(d){goto f
}
k=j
g:if k<=0{goto h
}
E=int32(*_i8(a,uint32(f)))
if E<0{goto i
}
u=k
j:c=u
a:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O)+28)
Q= *_i32(a,uint32(P)+16)
R=int32(*_u8(a,uint32(Q)))
if R!=0{goto k
}
x=c
l:y=x
m:return y
h:N=int32(*_i8(a,uint32(e)))
if N<0{goto n
}
w=j
o:c=w
goto a
b:F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(F)+28)
H=int32(*_u16(a,uint32(G)+6))
if uint32(H)<2{y=0
goto m
}
v= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(l1))
if I==0{goto p
}
q:K=Fn23267(m,l3,l2,v,1)
a=m.M
L=m.ExcPending
if L!=0{goto r
}
return K
c:if uint32((b-7)&255)<250{goto b
}
l=1
n=int32(*_u8(a,uint32(b)+uint32(_consts[142])))
if uint32(n)<=uint32(l){goto s
}
o=n
t:g=f
h=e
p=o
u:B=int32(*_u8(a,uint32(g)))
C=int32(*_u8(a,uint32(h)))
q=B-C
if q==0{goto v
}
s=int32(*_i8(a,uint32(f)))
D=int32(*_u8(a,uint32(e)))
if 0<=base.I32_extend8_s(s^D){c=q
goto a
}
c=s>>7|1
goto a
s:o=l
goto t
v:i=1
r=p-i
if r!=0{g=g+i
h=h+i
p=r
goto u
}
goto b
d:j= -1
goto e
f:k=1
goto g
i:u= -1
goto j
p:Fn23281(m,l5,l4,v)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(l1))=1
goto q
}
r:return 0
n:w=1
goto o
k:x=0-c
goto l
}
func Fn23755(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,g,b,e,h,i,f,j,k,c,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N int32
_,_,_,_=q,s,H,J
d=0
g= *_i32(a,uint32(l1))
if d<g{goto d
}
e:k= *_i32(a,uint32(l1)+28)
if k!=0{goto f
}
g:if l0==0{goto b
}
w= *_i32(a,uint32(l0)+356)
if uint32(w)<=uint32(l1){goto c
}
x= *_i32(a,uint32(l0)+348)
if uint32(x)<=uint32(l1){goto h
}
z= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(z){goto c
}
A= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=A
*_i32(a,uint32(l0)+336)=l1
return
d:b=l1+92
e=d
i:h= *_i32(a,uint32(b))
Fn22976(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=0
f=e+1
j= *_i32(a,uint32(l1))
if f<j{b=b+4
e=f
goto i
}
goto e
a:return
f:c= *_i32(a,uint32(l1)+24)
if c!=0{goto j
}
k: *_i64(a,uint32(l1)+24)=0
goto g
j:l= *(*int32)(unsafe.Add(a,_consts[143]))
if l!=0{goto l
}
m:u= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto k
l:n= *(*int32)(unsafe.Add(a,_consts[145]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=28166848
r= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=r-o
s=28166884
t= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=t-1
goto m
b:D= *(*int32)(unsafe.Add(a,_consts[143]))
if D!=0{goto n
}
o:L= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[L].(func(*base.Module,int32))(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
c:B= *_i32(a,uint32(l0)+528)
if B==0{goto b
}
Fn22852(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
h:y= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=y
*_i32(a,uint32(l0)+344)=l1
return
n:E= *(*int32)(unsafe.Add(a,_consts[145]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=28166848
I= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=I-F
J=28166884
K= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=K-1
goto o
}
func Fn24117(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,d,g,V,W,A,B,X,Y,Z,k,e,C,r,D,aa int32
var b,ab,l,n,s,o,ac,t,E,ad,ae,F,G,h,u,p int32
var H,af,I,J,ag,ah,ai,K,q,L,N,v,w,O,aj,x int32
var P,y,f,ak,al,am,an,ao,ap,aq,ar,Q,as,R,at,au int32
var S,i,av,T int32
var c,z,U int64
j= *_i32(a,uint32(l1)+12)
if j==0{goto b
}
if l2!=0{goto c
}
d=l1
d:g= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(l0))
if V==1{goto e
}
Z=int32(*_u8(a,uint32(l1)+24))
k=g+(j^ -1)
e=Z+k<<1
if e<=127{goto f
}
if 16384<=uint32(e){goto g
}
if k!=0{goto h
}
i:as= *_i32(a,uint32(l1)+12)
R=d+as
at=e&127
*_u8(a,uint32(R)+1)=uint8(at)
au=int32(uint32(e)>>7)|128
*_u8(a,uint32(R))=uint8(au)
S=2
j:i=g+S-1
a:av= *_i32(a,uint32(l1)+16)
if l2==0{goto k
}
l:return i-av
b:return 0
c:d=l2
goto d
e:W=int32(*_u8(a,uint32(l1)+24))
if W==0{i=g
goto a
}
A=0
*_u8(a,uint32(g+d))=uint8(A)
B=g+1
X=int32(*_u8(a,uint32(l1)+25))
if X!=A{Y=0
*_u8(a,uint32(B+d))=uint8(Y)
i=g+2
goto a
}
i=B
goto a
f: *_u8(a,uint32(j+d))=uint8(e)
i=g
goto a
g:if uint32(e)<268435456{goto m
}
C=5
n:if uint32(e)<2097152{goto o
}
r=C
p:if k!=0{goto q
}
r:aa= *_i32(a,uint32(l1)+12)
b=d+aa
c=base.I64_extend_i32_u(e)
if uint64(c)<=72057594037927935{goto s
}
*_u8(a,uint32(b)+8)=uint8(c)
y=base.I32_wrap_i64(c)
f=128
ak=int32(uint32(y)>>8)|f
*_u8(a,uint32(b)+7)=uint8(ak)
al=int32(uint32(y)>>15)|f
*_u8(a,uint32(b)+6)=uint8(al)
am=int32(uint32(y)>>22)|f
*_u8(a,uint32(b)+5)=uint8(am)
an=base.I32_wrap_i64(int64(uint64(c)>>29))|f
*_u8(a,uint32(b)+4)=uint8(an)
ao=base.I32_wrap_i64(int64(uint64(c)>>36))|f
*_u8(a,uint32(b)+3)=uint8(ao)
ap=base.I32_wrap_i64(int64(uint64(c)>>43))|f
*_u8(a,uint32(b)+2)=uint8(ap)
aq=base.I32_wrap_i64(int64(uint64(c)>>50))|f
*_u8(a,uint32(b)+1)=uint8(aq)
ar=base.I32_wrap_i64(int64(uint64(c)>>57))|f
*_u8(a,uint32(b))=uint8(ar)
t:S=r
goto j
m:C=4
goto n
o:r=3
goto p
q:D=j+d
base.MemoryCopy(m,D+r,D+1,k)
goto r
s:ab=m.G0
l=ab-16
z=c
n=1
s=l+3
o=0
u:ac=base.I32_wrap_i64(z)|128
*_u8(a,uint32(o+(l+6)))=uint8(ac)
t=1
E=o+t
U=int64(uint64(z)>>7)
if U!=0{z=U
n=n+t
s=s+t
o=E
goto u
}
ad=int32(*_u8(a,uint32(l)+6))
ae=ad&127
*_u8(a,uint32(l)+6)=uint8(ae)
F=n&3
G=0
if 4<=uint32(n){goto v
}
L=o
N=G
w:v=b+N
w=l+6+L
O=F
x:aj=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(aj)
x=1
P=O-x
if P!=0{v=v+x
w=w-x
O=P
goto x
}
y:goto t
v:h=s
u=G
z:p=b+u
H=3
af=int32(*_u8(a,uint32(h+H)))
*_u8(a,uint32(p))=uint8(af)
I=1
J=2
ag=int32(*_u8(a,uint32(h+J)))
*_u8(a,uint32(p+I))=uint8(ag)
ah=int32(*_u8(a,uint32(h+I)))
*_u8(a,uint32(p+J))=uint8(ah)
ai=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(p+H))=uint8(ai)
K=4
q=u+K
if n&-4!=q{h=h-K
u=q
goto z
}
if F==0{goto y
}
L=q^ -1+E
N=q
goto w
h:Q=j+d
base.MemoryCopy(m,Q+2,Q+1,k)
goto i
k:T=0
*_u16(a,uint32(l1)+24)=uint16(T)
*_i32(a,uint32(l1)+12)=T
*_i32(a,uint32(l1)+16)=i
goto l
}
func Fn24239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,c,l,n,g,h,o,p,q,r,s,t,u int32
var v,w,x,y,z,d,A,B,C,D,E,F,G,H,I,J int32
var K,L,e,f,N,O int32
var P int64
_,_,_=t,v,N
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-48
m.G0=b
P= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=P
c=Fn22877(m,9236208,b+32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto d
}
n= *_i32(a,uint32(l0)+12)
g=0
h=Fn22900(m,n,c,-1,128,g,b+44,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[143]))
if p!=0{goto e
}
f:x= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[x].(func(*base.Module,int32))(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h!=0{goto g
}
d= *_i32(a,uint32(b)+44)
if l1==0{goto h
}
F=Fn22922(m,d,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn22922(m,d,l1+1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+24)=H
*_i32(a,uint32(b)+20)=F
*_i32(a,uint32(b)+16)=J
K=Fn22877(m,9519699,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+8)=K
i:e=d
f=19
b:N=Fn22907(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
m.G0=b+48
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=0
f=7
goto b
e:q= *(*int32)(unsafe.Add(a,_consts[145]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=w-1
goto f
g:z= *_i32(a,uint32(b)+44)
e=z
f=h
goto b
h:A=Fn22922(m,d,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=C
D=Fn22877(m,8610096,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+8)=D
goto i
}
func Fn24547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,z,I,J,K,L,A,N,B,O,C,P int64
var Q,b,R,i,S,T,U,V,e,W,r,j,f,X,D,c int32
var s,g,Y,Z,aa,h,ab,k,t,u,v,E,ac,ad,ae,F int32
var w,x,l,G,n,o,p,af,ag,ah,H,q,ai,aj,d int32
_,_=S,U
y=0
Q=m.G0
b=Q-48
m.G0=b
*_i64(a,uint32(b)+8)=y
R=m.G0
i=R-16
m.G0=i
*_i64(a,uint32(i)+8)=y
z=1000000000
S=Fn37745(m,0,z,i+8)
a=m.M
I= *_i64(a,uint32(i)+8)
J=base.I64_div_u_s(I,z)
m.G0=i+16
if 17<uint32(l4){d=43
goto a
}
if l4!=0{goto f
}
g:T=0
*_u8(a,uint32(b+16+l4))=uint8(T)
K= *_i64(a,uint32(b)+16)
L=int64(*_u16(a,uint32(b)+24))
if K^7310584013770223221|(L^100)==0{goto h
}
U=Fn24792(m,b+16,b+8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
N= *_i64(a,uint32(b)+8)
B=N
i:e=0
if B<=J{d=e
goto a
}
W=int32(*_u8(a,uint32(l1)))
r=base.B2i32(W==46)
j=l2-r
if j==0{d=e
goto a
}
f=l1+r
X=int32(*_u8(a,uint32(f+j-1)))
if X==46{goto j
}
c=j
k:s=r|l5
g=Fn24545(m,l0,f,c,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if g==0{goto l
}
h=g+25
ab=Fn37997(m,h)
a=m.M
if ab!=c{d=e
goto a
}
if f==0{goto e
}
if h==0{goto e
}
k=int32(*_u8(a,uint32(f)))
if c==0{goto m
}
if k==0{goto n
}
t=f+1
u=h
v=c
E=k
o:ac=int32(*_u8(a,uint32(E)+uint32(_consts[148])))
ad=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(ad)+uint32(_consts[148])))
if ac!=ae{goto p
}
F=1
w=u+F
x=v-F
l=int32(*_u8(a,uint32(t)))
if l==0{n=w
o=l
p=x
goto c
}
G=1
if v!=G{t=t+G
u=w
v=x
E=l
goto o
}
n=w
o=l
p=x
c:if p==0{goto q
}
af=int32(*_u8(a,uint32(o)+uint32(_consts[148])))
ag=int32(*_u8(a,uint32(n)))
ah=int32(*_u8(a,uint32(ag)+uint32(_consts[148])))
q=base.B2i32(af==ah)
d:if q==0{d=e
goto a
}
C= *_i64(a,uint32(b)+8)
P= *_i64(a,uint32(g)+16)
if P<C{goto r
}
s:if s==0{d=e
goto a
}
ai=int32(*_u8(a,uint32(g)+24))
aj=ai|1
*_u8(a,uint32(g)+24)=uint8(aj)
d=e
a:m.G0=b+48
return d
f:base.MemoryCopy(m,b+16,l3,l4)
goto g
h:A=9223372036854775807
*_i64(a,uint32(b)+8)=A
B=A
goto i
b:return 0
j:D=j-1
if D==0{d=e
goto a
}
c=D
goto k
l:O= *_i64(a,uint32(b)+8)
Z=Fn24544(m,l0,f,c,s,O)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
d=Z
goto a
e:H=0
q=base.B2i32(f|h==H)&base.B2i32(c!=H)
goto d
m:n=h
o=k
p=c
goto c
n:n=h
o=k
p=c
goto c
p:q=0
goto d
q:q=1
goto d
r: *_i64(a,uint32(g)+16)=C
goto s
}
func Fn24635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,N,O,d,P,b,f,Q,R,v,S,g,T,U,V,l int32
var W,X,Y,Z,c,aa,w,ab,x,y,z,n,A,B,o,C int32
var ac,ad,D,h,ae,af,i,ag,p,E,F,q,G,ah,ai,H int32
var j,aj,ak,k,r,al,am,I,s,an,ao,J,t,ap,aq,K int32
var u,ar,as,at,au,e,av int32
L=m.G0
N=m.G4
if L-N<65536{goto j
}
O=m.G0
m.G0=O-32
d= *_i32(a,uint32(l0)+8)
switch l2-1{case 0:goto k
default:case 5:goto l
case 6:goto m
case 8:goto n
}
c:u= *_i32(a,uint32(l0)+4)
if u==0{goto o
}
ar= *_i32(a,uint32(u))
as= *_i32(a,uint32(ar)+52)
at=m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,u,l1,l2,l3,l4)
a=m.M
au=m.ExcPending
if au!=0{goto p
}
e=at
b:av=m.G0
m.G0=av+32
return e
j:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l3))=1
e=0
goto b
q:t= *_i32(a,uint32(d+40))
if t==0{goto r
}
ap= *_i32(a,uint32(t)+8)
aq= *_i32(a,uint32(t)+12)
K=base.B2i32(uint32(aq)<=uint32(ap))
s:if K==0{goto d
}
goto c
n: *_i32(a,uint32(l3))=20
e=0
goto b
m:if l1==0{goto q
}
E=d+104
F= *_i32(a,uint32(l1)+4)
q=0
G= *_i32(a,uint32(E))
if G==q{k=q
goto f
}
ah= *_i32(a,uint32(E)+8)
ai=base.I32_rem_u_s(F,ah)
H=G+ai<<2
t:j= *_i32(a,uint32(H))
if j==0{k=q
goto f
}
aj= *_i32(a,uint32(j)+8)
if F!=aj{H=j
goto t
}
ak= *_i32(a,uint32(j)+4)
k=ak
f:r= *_i32(a,uint32(d+40))
if r==0{goto u
}
al= *_i32(a,uint32(r)+8)
am= *_i32(a,uint32(r)+12)
I=base.B2i32(uint32(am)<=uint32(al))
v:if I==0{goto d
}
if k==0{goto c
}
s= *_i32(a,uint32(k))
if s==0{goto w
}
an= *_i32(a,uint32(s)+8)
ao= *_i32(a,uint32(s)+12)
J=base.B2i32(uint32(ao)<=uint32(an))
x:if J!=0{goto c
}
goto d
l:n=0
if l1==n{p=n
goto g
}
A=d+104
B= *_i32(a,uint32(l1)+4)
o=0
C= *_i32(a,uint32(A))
if C==o{i=o
goto h
}
ac= *_i32(a,uint32(A)+8)
ad=base.I32_rem_u_s(B,ac)
D=C+ad<<2
y:h= *_i32(a,uint32(D))
if h==0{i=o
goto h
}
ae= *_i32(a,uint32(h)+8)
if B!=ae{D=h
goto y
}
af= *_i32(a,uint32(h)+4)
i=af
h:if i==0{p=n
goto g
}
ag= *_i32(a,uint32(i)+128)
p=ag
g: *_i32(a,uint32(l3))=p
e=0
goto b
k:P= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=l1
b= *_i32(a,uint32(d))
if b!=0{goto z
}
A:aa= *_i32(a,uint32(l0)+12)
w=aa+444
B:ab= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ab)+4)=P
x=2147483647
y= *_i32(a,uint32(w))
if uint32(x)<=uint32(y){goto C
}
z=y
D: *_i32(a,uint32(l3))=z
e=0
goto b
E:w=d+128
goto B
z:f=0
Q=int32(*_u8(a,uint32(b)+1623))
if Q!=0{c=f
goto a
}
R= *_i32(a,uint32(b)+1488)
if R<0{c=f
goto a
}
v=int32(*_u8(a,uint32(b)+1624))
if v&9!=0{c=f
goto a
}
S= *_i32(a,uint32(b)+492)
if S==15{c=f
goto a
}
if v&2!=0{goto e
}
g=1
T= *_i32(a,uint32(b)+24)
U= *_i32(a,uint32(b)+1452)
if T!=U{c=g
goto a
}
V=int32(*_u8(a,uint32(b)+1623))
l=int32(*_u8(a,uint32(b)+1624))
if V|l&8!=0{goto i
}
W= *_i32(a,uint32(b)+56)
if W==0{goto i
}
X= *_i32(a,uint32(b)+1548)
Y= *_i32(a,uint32(b)+1432)
if uint32(Y)<uint32(X){c=g
goto a
}
if l&4!=0{goto e
}
c=g
a:if c!=0{goto E
}
goto A
e:Z=Fn25489(m,b)
a=m.M
c=Z
goto a
i:if l&12==0{c=g
goto a
}
goto e
C:z=x
goto D
u:I=1
goto v
w:J=1
goto x
r:K=1
goto s
o:e=48
goto b
p:return 0
}
func Fn24711(m*base.Module,l0 int32)int64{a:=m.M
var z,Y,Z,aa,ab,A,B,h,ac,C,D,ad,ae,af,E,i int32
var F,ag,ah,G,H,I,c,j,d,k,J,l,n,o,p,K int32
var ai,aj,ak,L,q,r,e,N,s,t,u,al,am,an,f,O int32
var ao,ap,v,P,aq int32
var Q,ar,R,w,S,x,T,U,g,V,as,b,W,X,y int64
z=0
Q=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto g
}
aa=m.G0
m.G0=aa-32
ab= *_i32(a,uint32(l0)+8)
if ab!=4{goto h
}
A= *_i32(a,uint32(l0)+32)
if A==0{goto i
}
B= *_i32(a,uint32(A)+4)
if B==0{goto j
}
h=B
R=52
k:w=Fn24711(m,h)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
S=0
if w<S{goto l
}
x=R
m:if 0<=x{goto n
}
T=S
o:U=T+x
C= *_i32(a,uint32(h)+4)
if C!=0{h=C
R=U
goto k
}
g=U
c: *_i64(a,uint32(l0)+64)=g
V=g
p:D= *_i32(a,uint32(l0)+88)
if D!=0{goto q
}
b=V
r:if b<0{y=b
goto d
}
af=int32(*_u8(a,uint32(l0)+12))
if af&2!=0{y=b
goto d
}
E= *_i32(a,uint32(l0)+40)
if E!=0{goto s
}
W=Q
t:I= *_i32(a,uint32(l0)+44)
if I!=0{goto u
}
X=0
v:y=X+(b+W)+2
d:aq=m.G0
m.G0=aq+32
return y
g:base.Wasm_trap_unreachable()
for{}
h:ar= *_i64(a,uint32(l0)+64)
V=ar
goto p
i:g=Q
goto c
j:g=52
goto c
b:return 0
l:x=w
goto m
n:T=w+52
goto o
q:ad= *_i32(a,uint32(D)+8)
as=m.T0[ad].(func(*base.Module,int32)int64)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=as
goto r
s:i=E
F=z
w:ag= *_i32(a,uint32(i))
ah=Fn37997(m,ag)
a=m.M
G=ah+F+2
H= *_i32(a,uint32(i)+4)
if H!=0{i=H
F=G
goto w
}
W=base.I64_extend_i32_u(G)
goto t
u:c=I
j=z
x:d= *_i32(a,uint32(c))
k=8924402
J=12
if d==0{goto y
}
l=int32(*_u8(a,uint32(d)))
if l==0{goto z
}
n=d+1
o=k
p=J
K=l
A:ai=int32(*_u8(a,uint32(K)+uint32(_consts[148])))
aj=int32(*_u8(a,uint32(o)))
ak=int32(*_u8(a,uint32(aj)+uint32(_consts[148])))
if ai!=ak{goto B
}
L=1
q=o+L
r=p-L
e=int32(*_u8(a,uint32(n)))
if e==0{s=q
t=e
u=r
goto e
}
N=1
if p!=N{n=n+N
o=q
p=r
K=e
goto A
}
s=q
t=e
u=r
e:if u==0{goto C
}
al=int32(*_u8(a,uint32(t)+uint32(_consts[148])))
am=int32(*_u8(a,uint32(s)))
an=int32(*_u8(a,uint32(am)+uint32(_consts[148])))
f=base.B2i32(al==an)
a:O= *_i32(a,uint32(c))
if f!=0{goto D
}
f:ap=Fn37997(m,O)
a=m.M
v=ap+j+2
E:P= *_i32(a,uint32(c)+4)
if P!=0{c=P
j=v
goto x
}
X=base.I64_extend_i32_u(v)
goto v
y:f=base.B2i32(d|k==0)&1
goto a
z:s=k
t=l
u=J
goto e
B:f=0
goto a
C:f=1
goto a
D:ao=int32(*_u8(a,uint32(O)+12))
if ao==58{v=j
goto E
}
goto f
goto f
}
func Fn24738(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,d,e,n,u,f,V,v,w,x,y,z,W,A,B,X int32
var C,D,E,o,F,G,g,h,p,Y,H,I,J,K,Z,aa int32
var ab,L,ac,ad,ae,N,af,O,q,i,ag,ah,ai,P,r,j int32
var aj,ak,al,c,b,Q,k,s,R,am,S,an,T,t,l,ao int32
var ap,aq,ar,as int32
U=m.G0
d=U-16
m.G0=d
e= *_i32(a,uint32(l1+96))
n= *_i32(a,uint32(l0)+2168)
u= *_i32(a,uint32(n)+24)
f= *_i32(a,uint32(u))
V= *_i32(a,uint32(f)+28)
*_i32(a,uint32(l1))=e+V
v= *_i32(a,uint32(f)+36)
if v!=0{goto i
}
w=0
j: *_i32(a,uint32(l1)+56)=w
x= *_i32(a,uint32(f)+44)
if x!=0{goto k
}
y=0
l: *_i32(a,uint32(l1)+48)=y
z= *_i32(a,uint32(f)+48)
if z!=0{goto m
}
B=0
n: *_i32(a,uint32(l1)+60)=B
X= *_i32(a,uint32(f)+40)
*_i32(a,uint32(l1)+44)=e+X
C= *_i32(a,uint32(f)+32)
if C!=0{goto o
}
D=0
p: *_i32(a,uint32(l1)+52)=D
E= *_i32(a,uint32(l0)+940)
o=d+8
F=0
G=16391
*_u16(a,uint32(o)+4)=uint16(F)
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto b
}
h=int32(*_u16(a,uint32(g)+84))
if h==0{goto q
}
p=h<<1
r:Y=int32(*_u16(a,uint32(p+(g+84))))
if G==Y{goto b
}
H=p-2
if H!=0{p=H
goto r
}
if 14<uint32(h){goto b
}
I=h
s:J=1
*_u16(a,uint32(g+I<<(uint(J)%32))+86)=uint16(G)
*_i32(a,uint32(o))=g
K=h+J
*_u16(a,uint32(g)+84)=uint16(K)
*_u16(a,uint32(o)+4)=uint16(K)
b:Z= *_i32(a,uint32(l0)+944)
aa= *_i32(a,uint32(n)+4)
ab= *_i32(a,uint32(l1))
if E!=0{goto t
}
L=16285
u:ac=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,Z,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto e
}
if ac==0{goto v
}
T=d+8
t=int32(*_u16(a,uint32(T)+4))
if t==0{goto a
}
l= *_i32(a,uint32(T))
if l==0{goto a
}
ao= *_i32(a,uint32(l))
if ao!=764702{goto a
}
ap=int32(*_u16(a,uint32(l)+84))
if uint32(ap)<uint32(t){goto a
}
aq=t-1
*_u16(a,uint32(l)+84)=uint16(aq)
a:Fn24732(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto e
}
w:as= *_i32(a,uint32(u))
*_i32(a,uint32(as)+16)=0
m.G0=d+16
return
i:w=e+v
goto j
k:y=e+x
goto l
m:W= *_i32(a,uint32(l1)+4)
if W==2{goto x
}
A=0
y:B=A
goto n
x:A=e+z
goto y
o:D=e+C
goto p
q:I=F
goto s
t:L=E
goto u
e:return
v:ae= *_i32(a,uint32(l1)+4)
if ae!=2{goto f
}
N= *_i32(a,uint32(l1)+60)
if N==0{goto f
}
af=Fn38006(m,N,9611029)
a=m.M
O=d+8
q=int32(*_u16(a,uint32(O)+4))
if q==0{goto c
}
i= *_i32(a,uint32(O))
if i==0{goto c
}
ag= *_i32(a,uint32(i))
if ag!=764702{goto c
}
ah=int32(*_u16(a,uint32(i)+84))
if uint32(ah)<uint32(q){goto c
}
ai=q-1
*_u16(a,uint32(i)+84)=uint16(ai)
c:if af!=0{goto a
}
z:c=n+8
b=l1+80
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=c
Q= *_i32(a,uint32(c)+12)
if Q==0{goto A
}
k= *_i32(a,uint32(c)+4)
s=k+12
if k!=0{goto B
}
R=c
C:am= *_i32(a,uint32(R))
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+12)=am
if k!=0{goto D
}
an= *_i32(a,uint32(c))
*_i32(a,uint32(an)+8)=b
*_i32(a,uint32(c))=b
g: *_i32(a,uint32(c)+12)=Q+1
goto w
f:P=d+8
r=int32(*_u16(a,uint32(P)+4))
if r==0{goto d
}
j= *_i32(a,uint32(P))
if j==0{goto d
}
aj= *_i32(a,uint32(j))
if aj!=764702{goto d
}
ak=int32(*_u16(a,uint32(j)+84))
if uint32(ak)<uint32(r){goto d
}
al=r-1
*_u16(a,uint32(j)+84)=uint16(al)
d:goto z
A: *_i64(a,uint32(b)+8)=0
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+4)=b
goto g
B:R=s
goto C
h: *_i32(a,uint32(s))=b
goto g
E: *_i32(a,uint32(c)+4)=b
goto h
D:S= *_i32(a,uint32(s))
if S==0{goto E
}
*_i32(a,uint32(S)+8)=b
goto h
}
func Fn24971(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var g,k,O,h,i,l,j,n,P,f,Q,R,S,o,T,U int32
var c,p,V,q,d,r,s,W,t int32
var u,v,e,X,Y,w,Z,aa,ab,ac,ad,x,ae,af,ag int64
y=m.G0
b=y-16
m.G0=b
u=0
*_i64(a,uint32(b)+8)=u
*_i64(a,uint32(b))=u
z= *_i32(a,uint32(l0)+140)
A= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[A].(func(*base.Module,int32))(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
C= *_i32(a,uint32(l0)+144)
D= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[D].(func(*base.Module,int32))(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
F= *_i32(a,uint32(l0)+148)
G= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[G].(func(*base.Module,int32))(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+148)=0
I= *_i32(a,uint32(l0)+152)
J= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[J].(func(*base.Module,int32))(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
Fn25014(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(l0)+159))
if N&4!=0{goto b
}
c:Fn25269(m,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v= -1
*_i64(a,uint32(l0)+8)=v
*_i64(a,uint32(l0))=v
f=0
*_u8(a,uint32(l0)+156)=uint8(f)
*_u16(a,uint32(l0)+78)=uint16(f)
e=0
*_i64(a,uint32(l0)+124)=e
*_i64(a,uint32(l0)+132)=e
*_i32(a,uint32(l0)+140)=f
*_i64(a,uint32(l0)+16)=e
*_i64(a,uint32(l0)+24)=e
*_i64(a,uint32(l0)+32)=e
*_i64(a,uint32(l0)+40)=e
*_i64(a,uint32(l0)+48)=e
*_i64(a,uint32(l0)+56)=e
*_i64(a,uint32(l0)+64)=e
*_i32(a,uint32(l0)+72)=f
Q=int32(*_u16(a,uint32(l0)+157))
R=Q&2
*_u16(a,uint32(l0)+157)=uint16(R)
S= *_i32(a,uint32(l1)+1072)
o=1
T=int32(*_u8(a,uint32(l0)+159))
U=int32(uint32(S)>>29)&o|T&244
*_u8(a,uint32(l0)+159)=uint8(U)
c=l1+1256
p=int32(*_u8(a,uint32(c)+72))
if p&o!=f{goto d
}
e:d=l1+1152
r=0
s=int32(*_u8(a,uint32(d)+72))
if s&1!=r{goto f
}
g:m.G0=b+16
return
a:return
b:g=l0+92
k= *_i32(a,uint32(g))
if k!=0{goto h
}
i: *_i32(a,uint32(g)+4)=0
goto c
h:O= *_i32(a,uint32(g)+8)
i=k
j=O
h=i
l=j
j:n= *_i32(a,uint32(h))
*_i32(a,uint32(h))=l
if n!=0{i=n
j=h
h=i
l=j
goto j
}
*_i32(a,uint32(g)+8)=h
*_i32(a,uint32(g))=0
goto i
d:X= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+64)=X
Y= *_i64(a,uint32(b))
*_i64(a,uint32(c)+56)=Y
V=p&254|f
*_u8(a,uint32(c)+72)=uint8(V)
*_i64(a,uint32(c)+48)=0
*_i64(a,uint32(c)+32)=1000000
w= *_i64(a,uint32(c))
*_i64(a,uint32(c)+16)=w
Z= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+24)=Z
*_i64(a,uint32(c)+40)=w
q=l1+1312
aa= *_i64(a,uint32(b))
*_i64(a,uint32(q))=aa
ab= *_i64(a,uint32(b)+8)
*_i64(a,uint32(q)+8)=ab
goto e
f:ac= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+64)=ac
ad= *_i64(a,uint32(b))
*_i64(a,uint32(d)+56)=ad
W=s&254|r
*_u8(a,uint32(d)+72)=uint8(W)
*_i64(a,uint32(d)+48)=0
*_i64(a,uint32(d)+32)=1000000
x= *_i64(a,uint32(d))
*_i64(a,uint32(d)+16)=x
ae= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d)+24)=ae
*_i64(a,uint32(d)+40)=x
t=l1+1208
af= *_i64(a,uint32(b))
*_i64(a,uint32(t))=af
ag= *_i64(a,uint32(b)+8)
*_i64(a,uint32(t)+8)=ag
goto g
}
func Fn25035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,J,f,K,x,L,N,c,k,O,P,b,Q,y,R,d int32
var S,T,U,l,i,n,o,V,W,X,Y,Z,p,e,aa,z int32
var ab,ac,ad,ae,af,ag,g int32
var ah,A,ai,aj,ak,al,am,an,ao,B,ap,q,r,aq,ar,s int64
var C,D,as,t,E,u,j,v,F,G,at,h,H,I int64
w=0
J=m.G0
f=J-16
m.G0=f
*_i32(a,uint32(l3))=w
K= *_i32(a,uint32(l0)+208)
if K==w{goto f
}
g:N=int32(*_u8(a,uint32(l0)+279))
if N&32==0{goto h
}
i:b=l0+1152
al= *_i64(a,uint32(b)+16)
if al<=0{goto j
}
y=1
k:if y&1!=0{goto l
}
i=l2
m:n=0
*_i32(a,uint32(l3))=n
*_u8(a,uint32(l4))=uint8(n)
o= *_i32(a,uint32(l0)+208)
if o==n{goto n
}
V= *_i32(a,uint32(o))
W= *_i32(a,uint32(V)+8)
X=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,o,l1,i,l3,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
p=i
e=X
d:aa=int32(*_u8(a,uint32(l0)+1075))
if aa&64==0{g=e
goto a
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto o
}
ad= *(*int32)(unsafe.Add(a,_consts[150]))
if ad<=0{g=e
goto a
}
p:ae= *_i32(a,uint32(l3))
af=int32(*_u8(a,uint32(l4)))
*_i32(a,uint32(f)+12)=af
*_i32(a,uint32(f)+8)=ae
*_i32(a,uint32(f)+4)=e
*_i32(a,uint32(f))=p
Fn24495(m,l0,9092451,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
g=e
a:m.G0=f+16
return g
f:ah= *_i64(a,uint32(l0)+1928)
x=Fn25032(m,l0,ah)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if x!=0{g=x
goto a
}
goto g
b:return 0
h:c=l0+1152
k=l0+1096
Fn25425(m,k)
a=m.M
*_i64(a,uint32(c)+48)=0
*_i64(a,uint32(c)+32)=1000000
A= *_i64(a,uint32(c))
*_i64(a,uint32(c)+16)=A
ai= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+24)=ai
*_i64(a,uint32(c)+40)=A
aj= *_i64(a,uint32(k))
*_i64(a,uint32(c)+56)=aj
ak= *_i64(a,uint32(k)+8)
*_i64(a,uint32(c)+64)=ak
O=int32(*_u8(a,uint32(l0)+279))
P=O|32
*_u8(a,uint32(l0)+279)=uint8(P)
goto i
q:Z=0
*_u8(a,uint32(l4))=uint8(Z)
p=l2
e=0
goto d
j:Q=int32(*_u8(a,uint32(b)+72))
y=Q
goto k
l:R=m.G0
d=R-16
m.G0=d
S=int32(*_u8(a,uint32(b)+72))
if S&1!=0{h=0
goto e
}
am= *_i64(a,uint32(b)+16)
if am==0{h=9223372036854775807
goto e
}
Fn25425(m,d)
a=m.M
an= *_i64(a,uint32(b)+56)
ao= *_i64(a,uint32(d))
if an==ao{goto r
}
s:l=l0+1208
B=Fn25427(m,d,l)
a=m.M
if B<0{goto c
}
ap= *_i64(a,uint32(b)+48)
q=ap+B
r= *_i64(a,uint32(b)+32)
if q<r{goto c
}
aq= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l)+8)=aq
ar= *_i64(a,uint32(d))
*_i64(a,uint32(l))=ar
s=base.I64_div_s(q,r)
*_i64(a,uint32(b)+48)=q-s*r
C=9223372036854775807
D= *_i64(a,uint32(b)+16)
as=base.I64_div_s(C,s)
if as<D{goto t
}
t=D*s
u:E= *_i64(a,uint32(b)+40)
u=t+E
if base.B2i32(E<0)^base.B2i32(u<t)!=0{goto v
}
j=u
w:v= *_i64(a,uint32(b)+24)
if j<v{goto x
}
F=v
y:if v==0{goto z
}
G=F
A: *_i64(a,uint32(b)+40)=G
c:at= *_i64(a,uint32(b)+40)
h=at
e:m.G0=d+16
if h<=0{goto q
}
H=base.I64_extend_i32_u(l2)
if uint64(h)<uint64(H){goto B
}
I=H
C:i=base.I32_wrap_i64(I)
goto m
r:T= *_i32(a,uint32(b)+64)
U= *_i32(a,uint32(d)+8)
if T==U{goto c
}
goto s
t:t=C
goto u
v:j=u>>63^int64(-9223372036854775807-1)
goto w
x:F=j
goto y
z:G=j
goto A
B:I=h
goto C
n:p=i
e=26
goto d
o:ab= *_i32(a,uint32(z)+4)
if ab<=0{g=e
goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[150]))
if 0<ac{goto p
}
g=e
goto a
}
func Fn25088(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,n,o,f,p,g,c,h,q,r,s,t,d,u,v int32
var i,w,j,x,y,z,A,B,e int32
var k int64
l=m.G0
b=l-80
m.G0=b
*_i32(a,uint32(b)+76)=0
k=0
*_i64(a,uint32(b)+64)=k
*_i64(a,uint32(b)+56)=k
*_i32(a,uint32(b)+52)=9844351
n= *_i32(a,uint32(l2)+8)
o= *_i32(a,uint32(n))
f=Fn25075(m,l0,o,b+76,b+56,b+52)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if f!=0{e=f
goto c
}
g= *_i32(a,uint32(b)+52)
c= *_i32(a,uint32(b)+76)
h= *_i32(a,uint32(b)+64)
if h!=0{goto d
}
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=c
s=Fn24833(m,l0,l1,8607245,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d=s
e:u= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if d!=0{e=d
goto c
}
if l0==0{goto a
}
i= *_i32(a,uint32(l1)+108)
if i==9{goto a
}
w=int32(*_u8(a,uint32(l0)+1075))
if w&64==0{goto a
}
j= *_i32(a,uint32(l0)+2064)
if j!=0{goto f
}
z= *(*int32)(unsafe.Add(a,_consts[151]))
if z<=0{goto a
}
g: *_i32(a,uint32(b)+4)=9186798
A= *_i32(a,uint32(i<<2)+uint32(_consts[152]))
*_i32(a,uint32(b))=A
Fn24499(m,l0,8614281,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a: *_i32(a,uint32(l1)+108)=9
e=0
c:m.G0=b+80
return e
b:return 0
d: *_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=c
q=Fn24833(m,l0,l1,8607227,b+32)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
d=q
goto e
f:x= *_i32(a,uint32(j)+4)
if x<=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[151]))
if 0<y{goto g
}
goto a
goto a
}
func Fn25798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{g:=m.M
var i,h,a,b,o,j,k,f,l,d,n,c,e int32
i= *(*int32)(unsafe.Add(g,uint32(l2)))
h= *(*int32)(unsafe.Add(g,uint32(l3)))
if uint32(l1)<=uint32(h){c=i
e=h
goto a
}
a=i
b=h
c:o=int32(*(*uint8)(unsafe.Add(g,uint32(l0+b))))
j=o-43
k=j&255
if 58<uint32(k){c=a
e=b
goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(j))%64)))&1==0{c=a
e=b
goto a
}
f=int32(*(*uint16)(unsafe.Add(g,uint32(k<<1)+uint32(_consts[153]))))
switch f&60|a&3-4{case 0:goto d
default:c=a
e=b
case 2:goto e
case 4:goto f
case 5:goto g
case 6:goto h
case 12:goto i
case 28:goto j
case 29:goto k
}
a: *(*int32)(unsafe.Add(g,uint32(l3)))=e
*(*int32)(unsafe.Add(g,uint32(l2)))=c
return int32(uint32(c)>>3)&1
l:c=d
e=l1
goto a
b:n=b+1
if l1!=n{a=d
b=n
goto c
}
goto l
h:d=a|72
goto b
e:if a&60!=0{c=a
e=b
goto a
}
d=a|4
goto b
k:if a&8==0{c=a
e=b
goto a
}
d=a&448|2
goto b
g:d=a|f|64
goto b
j:if a&8==0{c=a
e=b
goto a
}
d=a&448|2
goto b
f:if a&16!=0{goto m
}
l=a
n:d=l|f|64
goto b
i:if a&16!=0{c=a
e=b
goto a
}
if a&8!=0{d=a|f
goto b
}
d=a&448|f|1
goto b
d:if a&60!=0{c=a
e=b
goto a
}
d=a|f
goto b
m:l=a&384|17
goto n
}
func Fn25916(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,b,f,x,g,y,j,c,d,e,k,z,A,B,C,h int32
var D,l,n,E,o,F,G,H,p,q,I,r,J,K,L,s int32
var t,N,u,O,P,i,v,Q,R,S int32
w=m.G0
b=w-96
m.G0=b
f=Fn25893(m,l0,l1,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f!=0{goto e
}
Fn25806(m,l0,8998173)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn25806(m,l0,8841066)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
e:g=0
if l2==g{c=g
goto c
}
y=int32(*_u8(a,uint32(l2)))
if y==0{c=g
goto c
}
j=Fn37997(m,l2)
a=m.M
if uint32(2147483646-f)<uint32(j){goto f
}
c=j
c:if l0!=0{goto g
}
h:m.G0=b+96
return
g: *_i32(a,uint32(l0)+832)=34
*_i32(a,uint32(b)+92)=1951942004
d=f+1
e=d+c
*_u8(a,uint32(b)+91)=uint8(e)
k=8
z=int32(uint32(e)>>(uint(k)%32))
*_u8(a,uint32(b)+90)=uint8(z)
A=int32(uint32(e)>>16)
*_u8(a,uint32(b)+89)=uint8(A)
B=int32(uint32(e)>>24)
*_u8(a,uint32(b)+88)=uint8(B)
Fn25902(m,l0,b+88,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+388)=1950701684
h=0
D=Fn14991(m,h,h,h)
a=m.M
*_i32(a,uint32(l0)+416)=D
l= *_i32(a,uint32(l0)+220)
n=768
E=int32(*_u8(a,uint32(l0)+391))
if E&32!=0{goto i
}
o=base.B2i32(l&2048==0)
j:if o==0{goto k
}
F= *_i32(a,uint32(l0)+416)
G=Fn14991(m,F,b+92,4)
a=m.M
*_i32(a,uint32(l0)+416)=G
k: *_i32(a,uint32(l0)+832)=66
if d!=0{goto l
}
m:if l2==0{goto b
}
if c==0{goto b
}
Fn25902(m,l0,l2,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if c==0{goto b
}
s= *_i32(a,uint32(l0)+220)
t=768
N=int32(*_u8(a,uint32(l0)+391))
if N&32!=0{goto n
}
u=base.B2i32(s&2048==0)
o:if u==0{goto b
}
O= *_i32(a,uint32(l0)+416)
P=Fn14991(m,O,l2,c)
a=m.M
*_i32(a,uint32(l0)+416)=P
b: *_i32(a,uint32(l0)+832)=130
i= *_i32(a,uint32(l0)+416)
v=8
*_i32(a,uint32(b)+88)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(i,v)
Fn25902(m,l0,b+88,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto h
i:o=base.B2i32(l&n!=n)
goto j
l:Fn25902(m,l0,b,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if d==0{goto d
}
p= *_i32(a,uint32(l0)+220)
q=768
I=int32(*_u8(a,uint32(l0)+391))
if I&32!=0{goto p
}
r=base.B2i32(p&2048==0)
q:if r==0{goto d
}
J= *_i32(a,uint32(l0)+416)
K=Fn14991(m,J,b,d)
a=m.M
*_i32(a,uint32(l0)+416)=K
d:goto m
p:r=base.B2i32(p&q!=q)
goto q
n:u=base.B2i32(s&t!=t)
goto o
}
func Fn25972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,D,e,v,o,p,w,h,E,i,F,G,H,I,x,J int32
var K,b,L,N,j,q,r,O,P,y,Q,k,R,d,s,z int32
var S,A,c,t,l,B,T,U,V,W,X,Y,Z,n,u,C int32
var f int32
var aa int64
g=0
D=m.G0
e=D-16
m.G0=e
v= *_i32(a,uint32(l1)+8)
if v==g{goto b
}
o=g
p=v
w=g
h=g
g:E= *_i32(a,uint32(l1))
i=E+o
F= *_i32(a,uint32(i))
if F!=1919709027{d=p
s=h
goto c
}
G= *_i32(a,uint32(i+8))
if G==0{d=p
s=h
goto c
}
if h!=0{goto h
}
aa= *_i64(a,uint32(i+16))
H= *_i32(a,uint32(i+24))
I= *_i32(a,uint32(l0)+4)
x=m.T0[I].(func(*base.Module,int32,int32,int64,int32,int32)int32)(m,l0,0,aa,H,e+8)
a=m.M
J=m.ExcPending
if J!=0{goto i
}
if x!=0{f=x
goto a
}
K= *_i32(a,uint32(e)+8)
b= *_i32(a,uint32(e)+12)
if b!=0{goto j
}
Q= *_i32(a,uint32(l2))
Fn38023(m,Q)
a=m.M
*_i64(a,uint32(l2))=0
k:k=0
d:if k!=0{f=k
goto a
}
R= *_i32(a,uint32(l1)+8)
d=R
s=1
c:z=w+1
if uint32(z)<uint32(d){o=o+72
p=d
w=z
h=s
goto g
}
if d==0{goto b
}
S= *_i32(a,uint32(l1))
A=0
c=S
t=d
l=A
B=A
l:T= *_i32(a,uint32(c))
if T!=1919709027{n=t
u=l
goto e
}
U= *_i32(a,uint32(c+28))
if U==0{n=t
u=l
goto e
}
if l!=0{goto m
}
if l7!=0{goto n
}
o:V=int32(*_u16(a,uint32(c+32)))
*_u16(a,uint32(l3))=uint16(V)
W=int32(*_u16(a,uint32(c+34)))
*_u16(a,uint32(l4))=uint16(W)
X=int32(*_u16(a,uint32(c+36)))
*_u16(a,uint32(l5))=uint16(X)
Y= *_i32(a,uint32(c+40))
*_i32(a,uint32(l6))=Y
Z= *_i32(a,uint32(l1)+8)
n=Z
u=1
e:C=B+1
if uint32(C)<uint32(n){c=c+72
t=n
l=u
B=C
goto l
}
b:f=0
a:m.G0=e+16
return f
h:f=9
goto a
i:return 0
j:L= *_i32(a,uint32(l2)+4)
if b==L{goto p
}
j=Fn25953(m,b)
a=m.M
if j==0{goto q
}
q= *_i32(a,uint32(l2)+4)
if q==0{goto f
}
if uint32(q)<uint32(b){goto r
}
r=b
s:if r==0{goto f
}
O= *_i32(a,uint32(l2))
base.MemoryCopy(m,j,O,r)
f:P= *_i32(a,uint32(l2))
Fn38023(m,P)
a=m.M
*_i32(a,uint32(l2)+4)=b
*_i32(a,uint32(l2))=j
y=j
t:if b==0{goto k
}
base.MemoryCopy(m,y,K,b)
k=0
goto d
p:N= *_i32(a,uint32(l2))
y=N
goto t
q:k=26
goto d
r:r=q
goto s
m:f=9
goto a
n: *_i32(a,uint32(l7))=1
goto o
}
func Fn25973(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var V,c,W,X,k,u,b,i,Y,f,e,v,w,Z,l,x int32
var y,aa,z,A,n,B,C,ab,D,ac,h,E,F,G,o,H int32
var ad,I,ae,af,p,J,ag,K,g,L,ah,N,ai,O,aj,q int32
var ak,P,al,am,an,ao,Q,ap,aq,ar,j,r,s,as,at,R int32
var au,t,d int32
var S,av,T,U,aw int64
V=m.G0
c=V-16
m.G0=c
W= *_i32(a,uint32(l1)+4)
if W==0{goto c
}
X= *_i32(a,uint32(l1)+12)
if X!=0{goto c
}
d=0
a:m.G0=c+16
return d
c:k= *_i32(a,uint32(l1)+32)
if uint32(k)<uint32(l2){goto i
}
u=l2
j:if l2!=0{goto k
}
b=k
l:i= *_i32(a,uint32(l1)+16)
if i!=0{goto m
}
T= *_i64(a,uint32(l1)+24)
q= *_i32(a,uint32(l0)+400)
U= *_i64(a,uint32(q)+16)
if U==0{goto d
}
if uint64(T)<=uint64(U){goto d
}
d=9
goto a
i:u=k
goto j
k:b=u
goto l
m:Y= *_i32(a,uint32(l0)+404)
f= *_i32(a,uint32(Y))
e=c+12
v=0
*_i32(a,uint32(e))=v
if i==v{goto n
}
w= *_i32(a,uint32(f)+8)
if w==0{goto e
}
Z= *_i32(a,uint32(f))
l=Z
x=w
o:y= *_i32(a,uint32(l))
aa= *_i32(a,uint32(y))
if i!=aa{goto p
}
*_i32(a,uint32(e))=y
q:K=0
r:g=K
b:if g!=0{d=g
goto a
}
S= *_i64(a,uint32(l1)+24)
if 4294967295<uint64(S){d=9
goto a
}
L= *_i32(a,uint32(c)+12)
ah= *_i32(a,uint32(l0)+400)
N=Fn25966(m,L,ah,c,base.I32_wrap_i64(S),b,l0+144)
a=m.M
ai=m.ExcPending
if ai!=0{goto f
}
if N!=0{d=N
goto a
}
av= *_i64(a,uint32(c))
*_i64(a,uint32(l1))=av
O=0
*_i32(a,uint32(l1)+8)=O
aj= *_i32(a,uint32(L)+136)
*_i32(a,uint32(l1)+12)=aj
d=O
goto a
n:g=29
goto b
e:A=Fn26029(m,f)
a=m.M
if A==0{K=26
goto r
}
n=Fn25953(m,180)
a=m.M
*_i32(a,uint32(e))=n
if n==0{goto s
}
B=0
base.MemoryFill(m,n,B,int32(180))
C= *_i32(a,uint32(e))
*_i32(a,uint32(A))=C
ab=Fn26028(m,C+92,72,16)
a=m.M
D= *_i32(a,uint32(e))
if ab==B{goto t
}
ac=Fn26028(m,D+108,16,1)
a=m.M
h= *_i32(a,uint32(e))
if ac==0{goto u
}
*_i32(a,uint32(h)+4)=f
*_i32(a,uint32(h))=i
goto q
p:z=x-1
if z!=0{l=l+4
x=z
goto o
}
goto e
s:Fn26030(m,f)
a=m.M
g=26
goto b
t:Fn38023(m,D)
a=m.M
*_i32(a,uint32(e))=0
Fn26030(m,f)
a=m.M
g=26
goto b
u:E=h+92
F= *_i32(a,uint32(h)+100)
if F!=0{goto v
}
w:Fn26031(m,E)
a=m.M
ag= *_i32(a,uint32(e))
Fn38023(m,ag)
a=m.M
*_i32(a,uint32(e))=0
Fn26030(m,f)
a=m.M
g=26
goto b
v:G=F
o=24
H=0
x:ad= *_i32(a,uint32(E))
I=ad+o
ae= *_i32(a,uint32(I-20))
if ae!=0{goto y
}
p=G
z:J=H+1
if uint32(J)<uint32(p){G=p
o=o+72
H=J
goto x
}
goto w
y:Fn25955(m,I)
a=m.M
af= *_i32(a,uint32(h)+100)
p=af
goto z
f:return 0
d:ak= *_i32(a,uint32(q)+4)
P=m.T0[ak].(func(*base.Module,int32,int32,int64,int32,int32)int32)(m,q,0,T,b,c)
a=m.M
al=m.ExcPending
if al!=0{goto f
}
if P!=0{d=P
goto a
}
am= *_i32(a,uint32(c)+4)
if b!=am{goto A
}
an= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+12)=base.B2i32(b!=an)
ao= *_i32(a,uint32(l0)+400)
Q= *_i32(a,uint32(ao)+24)
*_i32(a,uint32(l1)+8)=base.B2i32(Q==0)
if Q!=0{goto B
}
ap= *_i32(a,uint32(c))
if b!=0{goto C
}
au= *_i32(a,uint32(l1))
Fn38023(m,au)
a=m.M
*_i64(a,uint32(l1))=0
D:t=0
g:d=t
goto a
A:d=20
goto a
B:aw= *_i64(a,uint32(c))
*_i64(a,uint32(l1))=aw
d=0
goto a
C:aq= *_i32(a,uint32(l1)+4)
if b==aq{goto E
}
j=Fn25953(m,b)
a=m.M
if j==0{goto F
}
r= *_i32(a,uint32(l1)+4)
if r==0{goto h
}
if uint32(r)<uint32(b){goto G
}
s=b
H:if s==0{goto h
}
as= *_i32(a,uint32(l1))
base.MemoryCopy(m,j,as,s)
h:at= *_i32(a,uint32(l1))
Fn38023(m,at)
a=m.M
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l1))=j
R=j
I:if b==0{goto D
}
base.MemoryCopy(m,R,ap,b)
t=0
goto g
E:ar= *_i32(a,uint32(l1))
R=ar
goto I
F:t=26
goto g
G:s=r
goto H
}
func Fn26042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,h,ai,aj,g,B,i,C,D,ak,al,am,j,an,ao,c int32
var ap,E,aq,F,b,G,H,k,I,l,J,n,ar,o,K,as int32
var L,at,N,au,O,p,e,q,r,P,s,Q,t,f,R,S int32
var u,T,v,U,w,d,av,V,W,x,aw,X,ax,Y,ay,Z int32
var y,aa,az,ab,aA,aB,ac,z,aC int32
var ad,ae,af,ag,ah int64
A=0
h= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(l0)+12)
if h==ai{goto g
}
j=h
h: *_i32(a,uint32(l0)+8)=j+1
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+4)
c=an+ao*j
b:if c!=0{goto i
}
j:return 0
g:aj= *_i32(a,uint32(l0)+4)
g=aj*h
if g|h<0{c=A
goto b
}
B= *_i32(a,uint32(l0))
i=Fn25953(m,g<<1)
a=m.M
if i==0{c=A
goto b
}
*_i32(a,uint32(l0))=i
C=0
D=base.B2i32(g==C)
if D==C{goto k
}
l:if D==0{goto m
}
n:al= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=al<<1
Fn38023(m,B)
a=m.M
am= *_i32(a,uint32(l0)+8)
j=am
goto h
k:base.MemoryFill(m,g+i,int32(0),g)
goto l
m:ak= *_i32(a,uint32(l0))
base.MemoryCopy(m,ak,B,g)
goto n
i:ap=int32(*_u16(a,uint32(l0)+472))
E=ap+1
*_u16(a,uint32(c))=uint16(E)
*_u16(a,uint32(l0)+472)=uint16(E)
aq= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+52)=l3
*_i32(a,uint32(c)+48)=l2
*_i32(a,uint32(c)+2)=aq
F=0
b=Fn38022(m,16)
a=m.M
if b!=0{goto o
}
p:p=0
q: *_i32(a,uint32(c)+12)=p
if p==0{goto a
}
*_i32(a,uint32(c)+36)=l4
e=c- -64
q=4
*_i32(a,uint32(e)+12)=q
*_i32(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=q
af=base.I64_extend_i32_u(q)
if int64(uint64(af*af)>>32)!=0{goto r
}
P=16
s=Fn25953(m,P)
a=m.M
*_i32(a,uint32(e))=s
if s==0{goto s
}
base.MemoryFill(m,s,int32(0),P)
t=1
c:if t==0{goto d
}
f=c+112
R=8
S=4
*_i32(a,uint32(f)+12)=S
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=R
if int64(uint64(base.I64_extend_i32_u(R)*base.I64_extend_i32_u(S))>>32)!=0{goto t
}
T=32
v=Fn25953(m,T)
a=m.M
*_i32(a,uint32(f))=v
if v==0{goto u
}
base.MemoryFill(m,v,int32(0),T)
w=1
e:if w==0{goto d
}
return c
o:ad=0
*_i64(a,uint32(b)+8)=ad
*_i64(a,uint32(b))=ad
G=12
H=1
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=G
if int64(uint64(base.I64_extend_i32_u(G)*base.I64_extend_i32_u(H))>>32)!=0{goto v
}
I=12
l=Fn25953(m,I)
a=m.M
*_i32(a,uint32(b))=l
if l==0{goto w
}
base.MemoryFill(m,l,int32(0),I)
n=1
f:if n!=0{p=b
goto q
}
ar= *_i32(a,uint32(b)+8)
if ar!=0{goto x
}
y:O= *_i32(a,uint32(b))
if O!=0{goto z
}
A:ae=0
*_i64(a,uint32(b)+8)=ae
*_i64(a,uint32(b))=ae
Fn38023(m,b)
a=m.M
goto p
v:k=0
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b))=k
n=k
goto f
w:J=0
*_i32(a,uint32(b)+12)=J
n=J
goto f
x:o=F
K=F
B:as= *_i32(a,uint32(b))
L=as+o
at= *_i32(a,uint32(L))
Fn38023(m,at)
a=m.M
*_i64(a,uint32(L))=0
N=K+1
au= *_i32(a,uint32(b)+8)
if uint32(N)<uint32(au){o=o+12
K=N
goto B
}
goto y
z:Fn38023(m,O)
a=m.M
goto A
a:y=c- -64
aa= *_i32(a,uint32(y))
if aa!=0{goto C
}
D:ah=0
*_i64(a,uint32(y)+8)=ah
*_i64(a,uint32(y))=ah
az=int32(*_u16(a,uint32(l0)+472))
ab=1
aA=az-ab
*_u16(a,uint32(l0)+472)=uint16(aA)
aB= *_i32(a,uint32(l0)+8)
ac=aB-ab
*_i32(a,uint32(l0)+8)=ac
z= *_i32(a,uint32(l0)+4)
if z!=0{goto E
}
F:goto j
d:d= *_i32(a,uint32(c)+12)
if d==0{goto a
}
av= *_i32(a,uint32(d)+8)
if av!=0{goto G
}
H:Z= *_i32(a,uint32(d))
if Z!=0{goto I
}
J:ag=0
*_i64(a,uint32(d)+8)=ag
*_i64(a,uint32(d))=ag
Fn38023(m,d)
a=m.M
goto a
r:r=0
*_i32(a,uint32(e)+12)=r
*_i32(a,uint32(e))=r
t=r
goto c
s:Q=0
*_i32(a,uint32(e)+12)=Q
t=Q
goto c
t:u=0
*_i32(a,uint32(f)+12)=u
*_i32(a,uint32(f))=u
w=u
goto e
u:U=0
*_i32(a,uint32(f)+12)=U
w=U
goto e
G:V=0
W=V
x=V
K:aw= *_i32(a,uint32(d))
X=aw+x
ax= *_i32(a,uint32(X))
Fn38023(m,ax)
a=m.M
*_i64(a,uint32(X))=0
Y=W+1
ay= *_i32(a,uint32(d)+8)
if uint32(Y)<uint32(ay){W=Y
x=x+12
goto K
}
goto H
I:Fn38023(m,Z)
a=m.M
goto J
C:Fn38023(m,aa)
a=m.M
goto D
E:aC= *_i32(a,uint32(l0))
base.MemoryFill(m,aC+z*ac,int32(0),z)
goto F
}
func Fn26167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var B,g,C,h,O,P,j,r,Q,R,S,T,k,U,V,W int32
var X,s,t,d,D,E,Y,Z,aa,ab,b,F,u,v,l,n int32
var e,G,H,ac,ad,ae,af,c,w,x,ag,I,ah,ai,aj,f int32
var o,ak,al,am,y,p,z,J,K,an,ao,q,ap,aq,ar,as int32
var L,A,at,au,i,N,av,aw int32
if l6!=0{goto j
}
B=52
k:g= *_i32(a,uint32(l0+B))
if l6!=0{goto l
}
C=48
m:h= *_i32(a,uint32(l0+C))
O= *_i32(a,uint32(l1)+16)
if h!=O{goto f
}
P= *_i32(a,uint32(l1)+24)
if g!=P{goto f
}
return l1
j:B=68
goto k
f:j= *_i32(a,uint32(l0)+uint32(_consts[154]))
r=int32(*_u8(a,uint32(j)+77))
Q= *_i32(a,uint32(j)+96)
R= *_i32(a,uint32(j)+100)
S=int32(*_u8(a,uint32(j)+76))
T= *_i32(a,uint32(l0)+460)
k=0
U=Fn26183(m,l2,h,g,Q,R,S,l7,T,k,k,k,l8,k)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
if U!=0{goto n
}
o:s= *_i32(a,uint32(l1)+16)
t= *_i32(a,uint32(l1)+24)
d=0
if h<<2<s{b=d
goto a
}
if g<<2<t{b=d
goto a
}
D=s<<4
if D<h{b=d
goto a
}
E=t<<4
if E<g{b=d
goto a
}
Y=base.I32_rem_s(h<<4,s)
if Y!=0{b=d
goto a
}
Z=base.I32_rem_s(D,h)
if Z!=0{b=d
goto a
}
aa=base.I32_rem_s(g<<4,t)
if aa!=0{b=d
goto a
}
ab=base.I32_rem_s(E,g)
b=base.B2i32(ab==0)
a:F=b&base.B2i32(r!=0)
if r!=0{w=F
goto g
}
if b&1==0{w=F
goto g
}
u= *_i32(a,uint32(l1)+20)
v= *_i32(a,uint32(l1)+28)
l= *_i32(a,uint32(l2)+20)
n= *_i32(a,uint32(l2)+28)
e=0
if l<<2<u{c=e
goto b
}
if n<<2<v{c=e
goto b
}
G=u<<4
if G<l{c=e
goto b
}
H=v<<4
if H<n{c=e
goto b
}
ac=base.I32_rem_s(l<<4,u)
if ac!=0{c=e
goto b
}
ad=base.I32_rem_s(G,l)
if ad!=0{c=e
goto b
}
ae=base.I32_rem_s(n<<4,v)
if ae!=0{c=e
goto b
}
af=base.I32_rem_s(H,n)
c=base.B2i32(af==0)
b:w=c
g:if r!=0{goto p
}
x=3
q:ag= *_i32(a,uint32(l0)+uint32(_consts[154]))
I= *_i32(a,uint32(ag)+72)
if l5==0{goto e
}
if w==0{goto e
}
if I!=8{goto e
}
Fn26163(m,l1,l2,l3,l4,x)
a=m.M
h:f= *_i32(a,uint32(l1)+144)
if f==0{goto i
}
o= -1
if l2==0{i=o
goto d
}
if f==0{i=o
goto d
}
ak= *_i32(a,uint32(f)+4)
if ak==0{i=o
goto d
}
al= *_i32(a,uint32(l2)+144)
if f!=al{goto r
}
s:i=0
d:N=i
t:if N==0{goto i
}
av= *_i32(a,uint32(l0)+44)
Fn26098(m,av,2,8933117,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
i:return l2
l:C=64
goto m
c:return 0
n:W= *_i32(a,uint32(l0)+44)
Fn26098(m,W,2,8671061,0)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
goto o
p:x=1
goto q
e:ah=Fn26164(m,l1,l2,I,x)
a=m.M
if ah!=0{goto h
}
ai= *_i32(a,uint32(l0)+44)
Fn26098(m,ai,2,8869482,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
goto h
r:Fn26182(m,l2)
a=m.M
am= *_i32(a,uint32(f))
y=Fn26110(m,am)
a=m.M
*_i32(a,uint32(l2)+144)=y
if y==0{i=o
goto d
}
p=0
z=y
J= -1
u:K=J+1
an= *_i32(a,uint32(z))
if uint32(an)<=uint32(K){goto v
}
ao= *_i32(a,uint32(f)+4)
q= *_i32(a,uint32(ao+p))
ap= *_i32(a,uint32(q))
aq= *_i32(a,uint32(q)+4)
ar= *_i32(a,uint32(q)+8)
as= *_i32(a,uint32(q)+12)
L=Fn26108(m,ap,aq,ar,as)
a=m.M
A= *_i32(a,uint32(l2)+144)
at= *_i32(a,uint32(A)+4)
*_i32(a,uint32(at+p))=L
if L!=0{p=p+4
z=A
J=K
goto u
}
Fn26107(m,A)
a=m.M
*_i32(a,uint32(l2)+144)=0
N= -1
goto t
v:au= *_i32(a,uint32(f))
*_i32(a,uint32(z))=au
goto s
}
func Fn26199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var y,j,k,O,l,d,z,P,n,e,A,c,o,B,C,D int32
var p,E,Q,R,S,q,r,F,G,T,H,I,J,s,t,u int32
var v,U,f,g,K,b,w,x,V,h,W,i,X,L,N,Y int32
y=0
j=2
k=l0+base.B2i32(y<l2)<<(uint(j)%32)
O= *_i32(a,uint32(k)+24)
l=O-l3
if j<=l{goto d
}
d=l
e:if l6!=0{goto f
}
z=4
g:P= *_i32(a,uint32(l7+z))
n= *_i32(a,uint32(l7)+8)
e=n<<(uint(l5)%32)
A=1
c=int32(int64(P)+int64(int32(4)<<(uint(l5)%32)))+l4*e<<(uint(A)%32)
o= *_i32(a,uint32(k)+32)
B=o<<(uint(l5)%32)
C= *_i32(a,uint32(l0+l2<<2+40))
if l5!=0{goto h
}
D=C
i:p=B*l3+D
E= *_i32(a,uint32(l1)+64)
Q= *_i32(a,uint32(l1)+48)
if E!=Q{goto j
}
H=0
if H<d{goto k
}
I=H
l:J= *_i32(a,uint32(k)+16)
s=J<<(uint(l5)%32)
t=p
u=c
v=I
m:if v==0{f=s
g=J
goto a
}
if s!=0{goto n
}
o:t=int32(int64(t)+int64(B))
u=int32(int64(u)+int64(e))
v=v-1
goto m
d:d=j
goto e
f:z=0
goto g
h:D=C<<(uint(A)%32)
goto i
a:if l!=1{goto b
}
if f==0{goto b
}
base.MemoryCopy(m,int32(int64(c)+int64(e)),c,f)
b:K=g<<1
b=c
w=c+K
x=0
p:if base.B2i32(x==2)==0{goto q
}
return
r:Fn26166(m,l1,p,o,c,n,l2,d)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
f=F
g=r
goto a
j:if 0<l2{goto s
}
q=y
t:r=(E+q)>>(uint(q)%32)
F=r<<(uint(l5)%32)
if l5==0{goto r
}
G=1
Fn26166(m,l1,int32(uint32(p)>>(uint(G)%32)),o,int32(uint32(c)>>(uint(G)%32)),n,l2,d)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
f=F
g=r
goto a
s:R= *_i32(a,uint32(l1)+uint32(_consts[154]))
S= *_i32(a,uint32(R)+96)
q=base.B2i32(S!=0)
goto t
c:return
k:I=d
goto l
n:base.MemoryCopy(m,u,t,s)
goto o
q:if l5!=0{goto u
}
X=int32(*_u8(a,uint32(b)))
L=16843009
*_i32(a,uint32(b-4))=X*L
N=b+g
Y=int32(*_u8(a,uint32(N-1)))
*_i32(a,uint32(N))=Y*L
v:b=int32(int64(b)+int64(e))
w=int32(int64(e)+int64(w))
x=x+1
goto p
u:V=int32(*_u16(a,uint32(b)))
h= -8
w:if h!=0{goto x
}
W=int32(*_u16(a,uint32(b+K-2)))
i=0
y:if i==8{goto v
}
*_u16(a,uint32(i+w))=uint16(W)
i=i+2
goto y
x: *_u16(a,uint32(b+h))=uint16(V)
h=h+2
goto w
}
func Fn26981(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var D,n,c,f,o,p,E,F,G,q,g,r,d,e,s,t int32
var h,b,u,v,w,x,y,i,j,z,A,k,B,C,l int32
_=G
D= *_i32(a,uint32(l0)+484)
n=D-l2
c=int32(*_u8(a,uint32(l1)+uint32(_consts[155])))
if n<c{f=n
}else{f=c
}
o=16
if f<o{p=f
}else{p=o
}
E= *_i32(a,uint32(l1)+4048)
F= *_i32(a,uint32(l1)+8)
G=base.B2i32(l4== -1)
if l4== -1{g=0
}else{q=1
if l2&q==0{g=q
}else{g=base.B2i32(1<uint32(c))
}
}
r=l4-l11+1
d=0
for{if d<p{e=int32(*_u8(a,uint32(l1)+uint32(_consts[155])))
s= *_i32(a,uint32(E+F*l4<<2+g<<2+d<<2))
t=int32(*_u8(a,uint32(s)))
h=int32(*_u8(a,uint32(t)+uint32(_consts[156])))
if uint32(e)<uint32(h){b=e
}else{b=h
}
if uint32(c)<16{u=2
if uint32(b)<=uint32(u){v=u
}else{v=b
}
if l4== -1{w=b
}else{w=v
}
i=w
}else{x=4
if uint32(b)<=uint32(x){y=x
}else{y=b
}
i=y
}
j=2
if uint32(e)<uint32(j){l=j
}else{if uint32(h)<uint32(e){l=j
}else{z=int32(*_u8(a,uint32(t)+uint32(_consts[157])))
if r<z{A=r
}else{A=z
}
k=A&65535
*_i32(a,uint32(l12))=k+(l4^ -1)
B=2
if uint32(k)<=uint32(B){C=B
}else{C=k
}
l=C
}
}
Fn27004(m,s,l3,l7,l8,l9,l5,l6,l10,l0+15016,i*l&65535)
a=m.M
d=i+d
continue
}
break
break
}
return
}
func Fn26986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var o,b,p,d,e,c,f,g,h,q,i,r,z,A,j,s int32
var t,k,u,v,l,n,B,w,x,C,y int32
_=B
o=l1+15984
b=0
c:if b==2{return
}
p=2
d=l0+8+b<<(uint(p)%32)
e=int32(*_i8(a,uint32(b+(l0+16))))
c=0
f=l2
g=l5
h=l3
d:if c==8{goto e
}
q=int32(*_u8(a,uint32(f)))
if e&255!=q{goto b
}
i=c+l4
r= *_i32(a,uint32(i))
if 1<r{goto b
}
z= *_i32(a,uint32(d))
*_i32(a,uint32(h+r<<2))=z
A= *_i32(a,uint32(i))
*_i32(a,uint32(i))=A+1
a:y=8
c=c+4
f=f+1
g=g+y
h=h+y
goto d
e:b=b+1
goto c
b:if e<=0{goto a
}
j=c+l6
s= *_i32(a,uint32(j))
if 1<s{goto a
}
t=int32(*_u16(a,uint32(d)))
k=2
u=g+s<<(uint(k)%32)
v=int32(*_u16(a,uint32(d)+2))
l= *_i32(a,uint32(o+e<<(uint(p)%32)))
n= *_i32(a,uint32(o+base.I32_extend8_s(q)<<(uint(k)%32)))
B=base.B2i32(l==n)
if l==n{goto f
}
w=0-v
g: *_u16(a,uint32(u+k))=uint16(w)
if l==n{goto h
}
x=0-t
i: *_u16(a,uint32(u))=uint16(x)
C= *_i32(a,uint32(j))
*_i32(a,uint32(j))=C+1
goto a
f:w=v
goto g
h:x=t
goto i
}
func Fn27092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,c,n,h,o,d,y,z,p,i,q,e,A,B,f,r int32
var j,s,g,C,D,t,u,k,v,b,E,F,w,G,H,I int32
var x int32
l=l1+252900
c=0
g:if c==8{goto h
}
t=0
u=19
if uint64(2147418112-base.I64_extend_i32_u(u))<uint64(base.I64_extend_i32_u(l2)){b=t
goto b
}
k=Fn38022(m,l2+u)
a=m.M
if k==0{b=t
goto b
}
v=(k+19)& -16
*_i32(a,uint32(v-4))=k
b=v
b:if l3!=0{goto i
}
w=c+l
*_i32(a,uint32(w))=b
if b==0{goto j
}
x=b
k:if l2==0{goto c
}
base.MemoryFill(m,x,int32(0),l2)
c:c=c+4
goto g
l:return
h: *_i32(a,uint32(l1)+uint32(_consts[158]))=l3
*_i32(a,uint32(l1)+uint32(_consts[159]))=l2
n=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){d=n
goto d
}
h=Fn38022(m,32803)
a=m.M
if h==0{d=n
goto d
}
o=(h+35)& -32
*_i32(a,uint32(o-4))=h
d=o
d: *_i32(a,uint32(l1)+uint32(_consts[160]))=d
if d==0{goto m
}
n:p=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){e=p
goto e
}
i=Fn38022(m,32787)
a=m.M
if i==0{e=p
goto e
}
q=(i+19)& -16
*_i32(a,uint32(q-4))=i
e=q
e: *_i32(a,uint32(l1)+uint32(_consts[161]))=e
if e==0{goto o
}
p:f=0
q:if f==8{goto l
}
r=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(98304))){g=r
goto f
}
j=Fn38022(m,98323)
a=m.M
if j==0{g=r
goto f
}
s=(j+19)& -16
*_i32(a,uint32(s-4))=j
g=s
f: *_i32(a,uint32(l1+252924+f))=g
if g==0{goto r
}
s:f=f+4
goto q
m:y= *_i32(a,uint32(l0)+44)
Fn26098(m,y,2,8465307,0)
a=m.M
z=m.ExcPending
if z==0{goto n
}
a:return
o:A= *_i32(a,uint32(l0)+44)
Fn26098(m,A,2,8805903,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto p
r:C= *_i32(a,uint32(l0)+44)
Fn26098(m,C,2,9159637,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto s
i:if b==0{goto t
}
u:if l2!=0{goto v
}
w: *_i32(a,uint32(c+l))=int32(uint32(b)>>1)
goto c
t:E= *_i32(a,uint32(l0)+44)
Fn26098(m,E,2,8863766,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto u
v:base.MemoryFill(m,b,int32(0),l2)
goto w
j:G= *_i32(a,uint32(l0)+44)
Fn26098(m,G,2,9160093,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(w))
x=I
goto k
}
func Fn28554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var J,p,q,r,s,t,u,c,v,w,K,x,y,L,z,A int32
var B,C,i,j,f,N,O int32
var b,g,k,D,E,d,h,l,F,G,e,P,H,n,Q,R float64
var I,S,o float64
J= *_i32(a,uint32(l1)+4)
p=J-1
if l4<p{q=l4
}else{q=p
}
r=1
if l3<=r{s=r
}else{s=l3
}
t= *_i32(a,uint32(l0)+32)
u=t-1
c=s
for{if c<q{v= *_i32(a,uint32(l1))
w=v+c<<4
b= *_f64(a,uint32(w-16))
g= *_f64(a,uint32(l0)+16)
k= *_f64(a,uint32(l0)+24)
if base.F64_gt(b,k)!=0{D=k
}else{D=b
}
if base.F64_lt(b,g)!=0{E=g
}else{E=D
}
K= *_i32(a,uint32(l0)+32)
x=c+1
y=v+x<<4
d= *_f64(a,uint32(y))
h= *_f64(a,uint32(l0)+16)
l= *_f64(a,uint32(l0)+24)
if base.F64_gt(d,l)!=0{F=l
}else{F=d
}
if base.F64_lt(d,h)!=0{G=h
}else{G=F
}
L= *_i32(a,uint32(l0)+32)
z=base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_div(base.F64_mul(base.F64_sub(G,h),base.F64_convert_i32_s(L-1)),base.F64_sub(l,h))))
if z<u{A=z
}else{A=u
}
B=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_mul(base.F64_sub(E,g),base.F64_convert_i32_s(K-1)),base.F64_sub(k,g))))
C=0
if C<B{i=B
}else{i=C
}
j=i<<3
f=i
e=float64(0)
for{if A<f{break
}
N= *_i32(a,uint32(l0)+32)
P= *_f64(a,uint32(l0)+24)
H= *_f64(a,uint32(l0)+16)
n=base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_s(f),base.F64_convert_i32_s(N-1)),base.F64_sub(P,H)),H)
if base.F64_lt(n,b)!=0{o=e
}else{if base.F64_ge(n,d)!=0{o=e
}else{O= *_i32(a,uint32(l0)+8)
Q= *_f64(a,uint32(O+j))
R= *_f64(a,uint32(w-8))
I=base.F64_div(base.F64_sub(n,b),base.F64_sub(d,b))
S= *_f64(a,uint32(y)+8)
o=base.F64_add(e,base.F64_abs(base.F64_sub(Q,base.F64_add(base.F64_mul(R,base.F64_sub(float64(1),I)),base.F64_mul(I,S)))))
}
}
j=j+8
f=f+1
e=o
continue
break
}
*_f64(a,uint32(l2+c<<3))=base.F64_mul(base.F64_div(float64(255),base.F64_convert_i32_s(t)),e)
c=x
continue
}
break
break
}
return
}
func Fn29076(m*base.Module,l0 int32){a:=m.M
var v,b,w,x,i,j,c,e,k,l,y,n,o,z,A,d int32
var f,p,q,B,r,s,t,C,g,h,D,u int32
var E,F float64
var G,H int64
v=m.G0
b=v-336
m.G0=b
w= *_i32(a,uint32(l0)+uint32(_consts[162]))
x= *_i32(a,uint32(l0)+uint32(_consts[163]))
i= *_i32(a,uint32(l0)+uint32(_consts[164]))
j= *_i32(a,uint32(l0)+uint32(_consts[165]))
Fn28594(m,w,x+1228,b+8,i,j)
a=m.M
c= -32
e=64
for{if c!=0{k=8
l=b+k
y= *_i32(a,uint32(l+e))
*_i32(a,uint32(b+e+112))=y
n=b+168+c
o=l+c
E= *_f64(a,uint32(o+32))
*_f64(a,uint32(n+88))=E
G= *_i64(a,uint32(o- -64))
*_i64(a,uint32(n+56))=G
c=c+k
e=e+4
continue
}
break
break
}
if uint32(i)<=uint32(j){}else{z= *_i32(a,uint32(l0)+uint32(_consts[162]))
A= *_i32(a,uint32(z)+140)
if A&8==0{}else{d= -32
f=88
for{if d==0{break
}
p=168
q=b+p
B= *_i32(a,uint32(b+f- -64))
*_i32(a,uint32(q+f))=B
r=q+d
s=8
t=b+s+d
F= *_f64(a,uint32(t+112))
*_f64(a,uint32(r+p))=F
H= *_i64(a,uint32(t+144))
*_i64(a,uint32(r+136))=H
d=d+s
f=f+4
continue
break
}
}
}
*_i32(a,uint32(b)+168)=3
C= *_i32(a,uint32(l0))
g= *_i32(a,uint32(C)+244)
h= *_i32(a,uint32(g))
D= *_i32(a,uint32(g)+4)
if uint32(h)<uint32(D){*_i32(a,uint32(g))=h+1
u=168
base.MemoryCopy(m,g+h*u+8,b+168,u)
}else{}
m.G0=b+336
return
}
func Fn29556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32,l6 int32){a:=m.M
var G,b,H,I,J,i,K,L,j,N,k,l,c,O,n,o int32
var e,f,p,q,r,s,g,t,u,v,w,x,P,Q,y,R float64
var z,A,B,S,C,D float64
var d,h,E,F int64
_=O
G=m.G0
b=G-16
m.G0=b
H= *_i32(a,uint32(l0)+uint32(_consts[166]))
I=int32(*_u8(a,uint32(H)+140))
if I&8!=0{J= *_i32(a,uint32(l0)+uint32(_consts[167]))
i=J-5
}else{i=3
}
if l3==0{if l5!=0{*_i32(a,uint32(l5))=0
}else{}
if l6==0{}else{*_i64(a,uint32(l6))=0
}
}else{e=base.F64_convert_i32_s(l4)
f=base.F64_div(base.F64_convert_i64_s(l3),e)
K= *_i32(a,uint32(l0+l2*72)+68)
L=int32(*_i16(a,uint32(K)+2))
j=L>>(uint(i)%32)
p=base.F64_convert_i32_u(j)
if 1<j{q=base.F64_mul(p,p)
}else{q=float64(1)
}
r=Fn37884(m,base.F64_div(f,q))
a=m.M
N=int32(*_u8(a,uint32(l1)+uint32(_consts[168])))
s=float64(-14.999999)
if base.F64_gt(r,s)!=0{g=r
}else{g=s
}
t=float64(15.999999)
if base.F64_lt(g,t)!=0{u=g
}else{u=t
}
v=base.F64_add(u,float64(15.5))
w=base.F64_add(v,v)
k=base.I32_trunc_sat_f64_s(base.F64_floor(w))
l=k<<3-8
x=base.F64_sub(w,base.F64_convert_i32_s(k))
P=Fn29534(m,N*520+l+25559136,x)
a=m.M
*_f64(a,uint32(b))=P
Q=Fn29534(m,base.F64_gt(f,float64(16))*520+l+25561216,x)
a=m.M
*_f64(a,uint32(b)+8)=Q
y=float64(0)
R= *_f64(a,uint32(b))
z=base.F64_mul(R,e)
if base.F64_lt(z,y)!=0{A=y
}else{A=z
}
c=base.I32_trunc_sat_f64_s(base.F64_add(A,float64(0.5)))
if c==0{F=l3<<4
o=0
}else{B=float64(0)
S= *_f64(a,uint32(b)+8)
C=base.F64_mul(base.F64_mul(f,S),e)
if base.F64_lt(C,B)!=0{D=B
}else{D=C
}
d=base.I64_trunc_sat_f64_s(base.F64_add(D,float64(0.5)))
h=int64(*_i32(a,uint32(l0)+uint32(_consts[169])))
O=base.B2i32(d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l3<<11)
if d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l3<<11{E=d
}else{E=l3<<4
}
if d<<7+(h*base.I64_extend_i32_s(c)+256)>>9<l3<<11{n=c
}else{n=0
}
F=E
o=n
}
if l5!=0{*_i32(a,uint32(l5))=o
}else{}
if l6==0{}else{*_i64(a,uint32(l6))=F
}
}
m.G0=b+16
return
}
func Fn29637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,E,j,F,G,k,l,H,I,J,n,o,p,b,q,r int32
var s,t,u,v,c,w,x,d,y,e,z,A,f,B int32
var g,C,h,D,K int64
i=0
*_i32(a,uint32(l1)+136)=l3
E=int32(*_i16(a,uint32(l0)+2))
j=1
F= *_i32(a,uint32(l1)+128)
G= *_i32(a,uint32(l1)+104)
k=4
l=int32(int64(E<<(uint(j-F)%32))+int64(G<<(uint(k)%32)))
H=int32(*_i16(a,uint32(l0)))
I= *_i32(a,uint32(l1)+132)
J= *_i32(a,uint32(l1)+100)
n=int32(int64(H<<(uint(j-I)%32))+int64(J<<(uint(k)%32)))
o= *_i32(a,uint32(l3))
if o== -1{b=i
}else{p= *_i32(a,uint32(l3)+4)
if p== -1{b=i
}else{if o!=16384{b=1
}else{b=base.B2i32(p!=16384)
}
}
}
if b==0{q=6
t=l<<(uint(q)%32)
u=n<<(uint(q)%32)
}else{r= *_i32(a,uint32(l3)+4)
g=base.I64_extend_i32_s(r)*base.I64_extend_i32_s(n)+base.I64_extend_i32_s(r<<3-131072)
if g<0{C=0-int64(uint64(128-g)>>8)
}else{C=int64(uint64(g+128)>>8)
}
s= *_i32(a,uint32(l3))
h=base.I64_extend_i32_s(s)*base.I64_extend_i32_s(l)+base.I64_extend_i32_s(s<<3-131072)
if h<0{D=0-int64(uint64(128-h)>>8)
}else{D=int64(uint64(h+128)>>8)
}
t=base.I32_wrap_i64(D)
u=base.I32_wrap_i64(C)
}
K= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(l2))=K
v= *_i32(a,uint32(l1)+164)
c=u+32
w=l5<<10+4096
if c<w{x=c
}else{x=w
}
if c<v{d=v
}else{d=x
}
*_i32(a,uint32(l2)+20)=d
y= *_i32(a,uint32(l1)+168)
e=t+32
z=l4<<10+4096
if e<z{A=e
}else{A=z
}
if e<y{f=y
}else{f=A
}
*_i32(a,uint32(l2)+16)=f
B=1023
*_i32(a,uint32(l2)+12)=d&B
*_i32(a,uint32(l2)+8)=f&B
return
}
func Fn29920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,q,r,G,s,H,I,h,J,K,L,i,d,N,O int32
var P,t,u,e,f,g,Q,v,w,R,x,y,S,z,A,T int32
var j,k,B,l,C,n,D,o,U,E,p,F int32
b=0
if l0!=0{goto b
}
if l3<=0{goto a
}
t=l3&3
if 4<=uint32(l3){goto c
}
B=b
l=b
d:C=t
n=l1+l
D=B
o=l2+l
e:U=int32(*_u8(a,uint32(n)))
E=U+D
*_u8(a,uint32(o))=uint8(E)
p=1
F=C-p
if F!=0{C=F
n=n+p
D=E
o=o+p
goto e
}
a:return
b:if l3<=0{goto a
}
if l3!=1{goto f
}
d=b
g:N=int32(*_u8(a,uint32(l1+d)))
O=int32(*_u8(a,uint32(l0+d)))
P=N+O
*_u8(a,uint32(l2+d))=uint8(P)
return
f:c=b
h:q=l2+c
r=l1+c
G=int32(*_u8(a,uint32(r)))
s=l0+c
H=int32(*_u8(a,uint32(s)))
I=G+H
*_u8(a,uint32(q))=uint8(I)
h=1
J=int32(*_u8(a,uint32(r+h)))
K=int32(*_u8(a,uint32(s+h)))
L=J+K
*_u8(a,uint32(q+h))=uint8(L)
i=c+2
if l3&2147483646!=i{c=i
goto h
}
if l3&1==0{goto a
}
d=i
goto g
c:u=b
e=b
i:f=l2+e
g=l1+e
Q=int32(*_u8(a,uint32(g)))
v=Q+u
*_u8(a,uint32(f))=uint8(v)
w=1
R=int32(*_u8(a,uint32(g+w)))
x=R+v
*_u8(a,uint32(f+w))=uint8(x)
y=2
S=int32(*_u8(a,uint32(g+y)))
z=S+x
*_u8(a,uint32(f+y))=uint8(z)
A=3
T=int32(*_u8(a,uint32(g+A)))
j=T+z
*_u8(a,uint32(f+A))=uint8(j)
k=e+4
if l3&2147483644!=k{u=j
e=k
goto i
}
if t==0{goto a
}
B=j
l=k
goto d
}
func Fn30009(m*base.Module,l0 int32)int32{a:=m.M
var h,i,c,j,k,l,E,F,d,n,G,o,p,q,H,b int32
var I,r,s,t int32
var f,u,v,w,g,x,y,z,A,B,C,e,J,D int64
h=0
i= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
k=base.B2i32(c<=h)|base.B2i32(j<=h)
if k!=0{goto b
}
switch i{case 0,4:goto c
default:l=4
}
d:E= *_i32(a,uint32(l0)+92)
if E==0{goto e
}
f:return 0
c:F= *_i32(a,uint32(l0)+156)
Fn38023(m,F)
a=m.M
f=0
*_i64(a,uint32(l0)+16)=f
d=0
*_i32(a,uint32(l0)+156)=d
*_i64(a,uint32(l0)+24)=f
*_i64(a,uint32(l0)+32)=f
*_i32(a,uint32(l0)+40)=d
u=base.I64_extend_i32_s(c)
v=1
w=int64(uint64(u+v)>>(uint(v)%64))
n=base.I32_wrap_i64(w)
if k|base.B2i32(n<=d)==d{goto g
}
h:G= *_i32(a,uint32(l0)+92)
if G==0{goto i
}
j:return 0
b:l=5
goto d
e: *_i32(a,uint32(l0)+92)=l
goto f
k:o=i<<29>>31&c
z=base.I64_extend_i32_s(o)*g
A=g*u
B=1
C=base.I64_extend32_s(w)*(y>>(uint(B)%64))
e=z+A+C<<(uint(B)%64)
p=1
q=0
if e!=0{goto l
}
m:H=Fn38022(m,p*base.I32_wrap_i64(e))
a=m.M
b=H
a:if b==0{goto n
}
*_i32(a,uint32(l0)+40)=o
*_i32(a,uint32(l0)+32)=n
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+156)=b
*_i32(a,uint32(l0)+16)=b
r=b+base.I32_wrap_i64(A)
*_i32(a,uint32(l0)+20)=r
s=base.I32_wrap_i64(C)
t=r+s
*_i32(a,uint32(l0)+24)=t
if z!=0{goto o
}
p:return 1
g:g=base.I64_extend_i32_s(j)
x=1
y=g+x
if 0<base.I32_wrap_i64(int64(uint64(y)>>(uint(x)%64))){goto k
}
goto h
i: *_i32(a,uint32(l0)+92)=5
goto j
l:J=base.I64_div_u_s(int64(2147418112),e)
D=base.I64_extend_i32_u(p)
if 4294967295<uint64(e*D){b=q
goto a
}
if uint64(J)<uint64(D){b=q
goto a
}
goto m
n:I= *_i32(a,uint32(l0)+92)
if I==0{goto q
}
r:return 0
q: *_i32(a,uint32(l0)+92)=1
goto r
o: *_i32(a,uint32(l0)+36)=s+t
goto p
}
func Fn30355(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,E,F,G,l,n,H,b,c,d,o,I,p,q,e int32
var r,s,t,u,v,J,K,L,w,x,N,f,g,h,y,O int32
var z,A,i,B,C,D int32
j= *_i32(a,uint32(l0)+20)
if j!=100{goto b
}
c:l= *_i32(a,uint32(l0)+72)
if l==0{goto d
}
b=l
e:c= -256
d=b
f:o=1
I= *_i32(a,uint32(c)+uint32(_consts[170]))
p=I*l1
q=base.I32_div_s(p+50,int32(100))
if q<=o{goto g
}
e=q
h:if 32767<=e{goto i
}
r=e
j:if 25549<p{goto k
}
s=r
l: *_u16(a,uint32(d))=uint16(s)
t=c+4
if t!=0{c=t
d=d+2
goto f
}
*_i32(a,uint32(b)+128)=0
u= *_i32(a,uint32(l0)+20)
if u!=100{goto m
}
n:w= *_i32(a,uint32(l0)+76)
if w==0{goto o
}
f=w
p:g= -256
h=f
q:y=1
O= *_i32(a,uint32(g)+uint32(_consts[171]))
z=O*l1
A=base.I32_div_s(z+50,int32(100))
if A<=y{goto r
}
i=A
s:if 32767<=i{goto t
}
B=i
u:if 25549<z{goto v
}
C=B
w: *_u16(a,uint32(h))=uint16(C)
D=g+4
if D!=0{g=D
h=h+2
goto q
}
*_i32(a,uint32(f)+128)=0
return
b:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=j
*_i32(a,uint32(k)+20)=20
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G==0{goto c
}
a:return
d:n=Fn30353(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+72)=n
b=n
goto e
g:e=o
goto h
i:r=32767
goto j
k:s=255
goto l
m:v= *_i32(a,uint32(l0))
*_i32(a,uint32(v)+24)=u
*_i32(a,uint32(v)+20)=20
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J))
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto n
o:x=Fn30353(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+76)=x
f=x
goto p
r:i=y
goto s
t:B=32767
goto u
v:C=255
goto w
}
func Fn30486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var n,D,e,q,r,b,s,f,t,E,u,c,v,w,x,y int32
var z,A,d,B,g,h,F,i,j,G,k,o,H,I,p,J int32
var K,l,L,N,C int32
n= *_i32(a,uint32(l3))
D= *_i32(a,uint32(l2))
*_i32(a,uint32(l4))=(n+D)&65535
e=l5-1
if e==0{}else{q=e&3
if q!=0{r=n
b=0
s=e
for{f=4
t= *_i32(a,uint32(l3+b+f))
E= *_i32(a,uint32(l2+b+f))
*_i32(a,uint32(l4+b+f))=(r+E)&65535
u=s-1
c=b+f
if q<<2!=c{r=t
b=c
s=u
continue
}
break
break
}
v=t
w=l2+c
x=l3+c
y=l4+c
z=u
}else{v=n
w=l2
x=l3
y=l4
z=e
}
if uint32(l5-2)<3{}else{A=v
d=0
B=z
for{g=x+d
h=4
F= *_i32(a,uint32(g+h))
i=y+d
j=w+d
G= *_i32(a,uint32(j+h))
k=65535
*_i32(a,uint32(i+h))=(G+A)&k
o=8
H= *_i32(a,uint32(g+o))
I= *_i32(a,uint32(j+o))
*_i32(a,uint32(i+o))=(F+I)&k
p=12
J= *_i32(a,uint32(g+p))
K= *_i32(a,uint32(j+p))
*_i32(a,uint32(i+p))=(H+K)&k
l=16
L= *_i32(a,uint32(g+l))
N= *_i32(a,uint32(j+l))
*_i32(a,uint32(i+l))=(J+N)&k
C=B-h
if C!=0{A=L
d=d+l
B=C
continue
}
break
break
}
}
}
return
}
func Fn30680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,d,z,g,h,i,j,q,k,r,l,e,A,n,B,C int32
var D,E,F,G,s,t,u,b,f,v,w,H,c,I,o,J int32
var K,L,N,O,P,Q,R,S,T,U,V,x,y int32
p=0
if l3<=p{}else{d= *_i32(a,uint32(l0)+112)
if d==0{}else{z= *_i32(a,uint32(l0)+460)
g= *_i32(a,uint32(z)+28)
h= *_i32(a,uint32(g)+8)
i= *_i32(a,uint32(g)+4)
j= *_i32(a,uint32(g))
q=1
k=p
for{r=k<<2
l= *_i32(a,uint32(l2+r))
e= *_i32(a,uint32(r+l1))
if d&q!=0{A=int32(*_i16(a,uint32(e)+4))
n=1
B=int32(*_u16(a,uint32(h+A<<(uint(n)%32))))
C=int32(*_i16(a,uint32(e)+2))
D=int32(*_u16(a,uint32(i+C<<(uint(n)%32))))
E=int32(*_i16(a,uint32(e)))
F=int32(*_u16(a,uint32(j+E<<(uint(n)%32))))
G=B+(D+F)
*_u16(a,uint32(l))=uint16(G)
s=e+6
t=l+2
u=d-q
}else{s=e
t=l
u=d
}
if d!=1{b=s
f=t
v=u
for{w=4
H=int32(*_i16(a,uint32(b+w)))
c=1
I=int32(*_u16(a,uint32(h+H<<(uint(c)%32))))
o=2
J=int32(*_i16(a,uint32(b+o)))
K=int32(*_u16(a,uint32(i+J<<(uint(c)%32))))
L=int32(*_i16(a,uint32(b)))
N=int32(*_u16(a,uint32(j+L<<(uint(c)%32))))
O=I+(K+N)
*_u16(a,uint32(f))=uint16(O)
P=int32(*_i16(a,uint32(b+10)))
Q=int32(*_u16(a,uint32(h+P<<(uint(c)%32))))
R=int32(*_i16(a,uint32(b+8)))
S=int32(*_u16(a,uint32(i+R<<(uint(c)%32))))
T=int32(*_i16(a,uint32(b+6)))
U=int32(*_u16(a,uint32(j+T<<(uint(c)%32))))
V=Q+(S+U)
*_u16(a,uint32(f+o))=uint16(V)
x=v-o
if x!=0{b=b+12
f=f+w
v=x
continue
}
break
break
}
}else{}
y=k+1
if y!=l3{k=y
continue
}
break
break
}
}
}
return
}
func Fn30934(m*base.Module,l0 int32){a:=m.M
var f,F,v,w,p,x,g,k,l,n,c,e,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var d,b,ab,y,ac,ad,o,ae,af,ag,q,h,i,j,z,r int32
var s,t,A,B,C,D,E,ah,ai,aj,ak,al,u,am,an int32
f=0
F=int32(*_u8(a,uint32(l0)+789))
if F&1==f{goto d
}
v= *_i32(a,uint32(l0)+784)
w= *_i32(a,uint32(v)+56)
p= *_i32(a,uint32(w)+32)
if p==0{goto g
}
x=int32(*_u16(a,uint32(w)))
if x==0{r=f
s=f
t=f
goto e
}
g=p
k=f
l=f
n=f
h:c= *_i32(a,uint32(g))
e=0
if c<=1935833198{goto i
}
if c<=1970168942{goto j
}
if c<=1986228845{goto k
}
if c<=1986815855{goto l
}
if c==1986815856{goto m
}
if c!=2020108148{d=e
goto b
}
b=l0+476
a:ab= *_i32(a,uint32(v)+56)
y=4
ac=int32(*_u16(a,uint32(g+y)))
ad=int32(*_u16(a,uint32(g+6)))
o=Fn30888(m,l0,ab+y,ac,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
if b==0{h=k
i=l
j=n
goto c
}
if o==0{h=k
i=l
j=n
goto c
}
af=int32(*_u16(a,uint32(g+8)))
ag=af+o
*_u16(a,uint32(b))=uint16(ag)
q= *_i32(a,uint32(g))
if q==1751216995{goto n
}
if q!=1751934832{goto o
}
h=k
i=l
j=o
c:z=g+12
if uint32(z)<uint32(p+x*12){g=z
k=h
l=i
n=j
goto h
}
r=h
s=i
t=j
e:A=int32(*_i16(a,uint32(l0)+502))
*_u16(a,uint32(l0)+82)=uint16(A)
B=int32(*_u16(a,uint32(l0)+72))
C=B+r
*_u16(a,uint32(l0)+72)=uint16(C)
D=int32(*_u16(a,uint32(l0)+70))
E=D+s
*_u16(a,uint32(l0)+70)=uint16(E)
ah=int32(*_u16(a,uint32(l0)+500))
ai=base.I32_div_s(A,int32(-2))
aj=ah+ai
*_u16(a,uint32(l0)+80)=uint16(aj)
ak=int32(*_u16(a,uint32(l0)+74))
al=B+(ak+t-D)+E-C
*_u16(a,uint32(l0)+74)=uint16(al)
u= *_i32(a,uint32(l0)+596)
if u==0{goto d
}
am= *_i32(a,uint32(u)+32)
if am==0{goto d
}
Fn30842(m,l0+108,19693,u)
a=m.M
an=m.ExcPending
if an!=0{goto f
}
d:return
g:r=f
s=f
t=f
goto e
b:b=d
goto a
m:d=l0+316
goto b
p:if c!=1986294627{d=e
goto b
}
b=l0+314
goto a
q:b=l0+326
goto a
r:b=l0+328
goto a
s:b=l0+312
goto a
t:b=l0+502
goto a
u:b=l0+500
goto a
v:b=l0+414
goto a
w:b=l0+416
goto a
x:b=l0+408
goto a
y:b=l0+412
goto a
z:b=l0+406
goto a
A:b=l0+410
goto a
B:b=l0+400
goto a
C:b=l0+404
goto a
D:b=l0+398
goto a
E:b=l0+402
goto a
F:b=l0+460
goto a
G:b=l0+234
goto a
H:b=l0+236
goto a
I:if c!=1751347046{d=e
goto b
}
b=l0+238
goto a
J:b=l0+466
goto a
K:b=l0+464
goto a
L:b=l0+478
goto a
M:Z=int32(*_u16(a,uint32(l0)+614))
if uint32(Z)<11{d=e
goto b
}
aa= *_i32(a,uint32(l0)+616)
b=aa+36
goto a
N:X=int32(*_u16(a,uint32(l0)+614))
if uint32(X)<10{d=e
goto b
}
Y= *_i32(a,uint32(l0)+616)
b=Y+32
goto a
O:V=int32(*_u16(a,uint32(l0)+614))
if uint32(V)<9{d=e
goto b
}
W= *_i32(a,uint32(l0)+616)
b=W+28
goto a
P:T=int32(*_u16(a,uint32(l0)+614))
if uint32(T)<8{d=e
goto b
}
U= *_i32(a,uint32(l0)+616)
b=U+24
goto a
Q:R=int32(*_u16(a,uint32(l0)+614))
if uint32(R)<7{d=e
goto b
}
S= *_i32(a,uint32(l0)+616)
b=S+20
goto a
R:P=int32(*_u16(a,uint32(l0)+614))
if uint32(P)<6{d=e
goto b
}
Q= *_i32(a,uint32(l0)+616)
b=Q+16
goto a
S:N=int32(*_u16(a,uint32(l0)+614))
if uint32(N)<5{d=e
goto b
}
O= *_i32(a,uint32(l0)+616)
b=O+12
goto a
T:K=int32(*_u16(a,uint32(l0)+614))
if uint32(K)<4{d=e
goto b
}
L= *_i32(a,uint32(l0)+616)
b=L+8
goto a
U:I=int32(*_u16(a,uint32(l0)+614))
if uint32(I)<3{d=e
goto b
}
J= *_i32(a,uint32(l0)+616)
b=J+4
goto a
V:G=int32(*_u16(a,uint32(l0)+614))
if uint32(G)<2{d=e
goto b
}
H= *_i32(a,uint32(l0)+616)
b=H
goto a
i:if c<=1751346272{goto W
}
if c<=1751347821{goto X
}
switch c-1751347822{case 0:goto H
case 1,2,3,4:d=e
goto b
case 5:goto G
default:}
if c==1751413603{goto F
}
if c!=1751934832{d=e
goto b
}
b=l0+462
goto a
W:switch c-1735618608{case 0:goto V
case 1:goto U
case 2:goto T
case 3:goto S
case 4:goto R
case 5:goto Q
case 6:goto P
case 7:goto O
case 8:goto N
case 9:goto M
default:}
if c==1668311156{goto L
}
if c!=1751216995{d=e
goto b
}
b=l0+458
goto a
X:switch c-1751346273{case 0:goto K
case 1,2:d=e
goto b
case 3:goto J
default:goto I
}
j:if c<=1936750702{goto Y
}
switch c-1936750703{case 0:goto A
case 1,2,3:d=e
goto b
case 4:goto z
default:}
switch c-1936750959{case 0:goto y
case 1,2,3:d=e
goto b
case 4:goto x
default:}
switch c-1937011311{case 0:goto w
default:d=e
goto b
case 4:goto v
}
Y:switch c-1935833199{case 0:goto E
case 1,2,3:d=e
goto b
case 4:goto D
default:}
switch c-1935833455{case 0:goto C
default:d=e
goto b
case 4:goto B
}
k:switch c-1970168943{case 0:goto u
case 1,2,3:d=e
goto b
case 4:goto t
default:}
if c==1986098019{goto s
}
if c!=1986228070{d=e
goto b
}
b=l0+330
goto a
l:switch c-1986228846{case 0:goto r
case 1,2,3,4:d=e
goto b
case 5:goto q
default:goto p
}
f:return
n:h=k
i=o
j=n
goto c
o:if q!=1751413603{h=k
i=l
j=n
goto c
}
h=o
i=l
j=n
goto c
}
func Fn31249(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,d,w,k,c,h,x,y,l,z,A,e,n,o,b,p int32
var f,q,B,C,i,D,r,E,F,G,s,j,g,t,H,I int32
var J,u int32
v=m.G0
d=v-16
m.G0=d
w= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+36)
c= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d)+12)=0
h=c+1
if uint32(h)<=uint32(k){goto b
}
*_i32(a,uint32(l0)+44)=l1
y= *_i32(a,uint32(l0)+40)
l=Fn30786(m,l1,4,k,h,y,d+12)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(l0)+40)=l
A= *_i32(a,uint32(d)+12)
if A!=0{goto d
}
*_i32(a,uint32(l0)+36)=h
e=l
e:if c==0{goto a
}
n=w+10
o=0
if c!=1{goto f
}
g=n
t=o
g:H=int32(*_u8(a,uint32(g)+2))
I=int32(*_u8(a,uint32(g)+1))
J=int32(*_u8(a,uint32(g)))
*_i32(a,uint32(e+t<<2))=H|(I<<8|J<<16)
a: *_i32(a,uint32(e+c<<2))=0
u=e
h:m.G0=d+16
return u
d:u=0
goto h
b:x= *_i32(a,uint32(l0)+40)
e=x
goto e
c:return 0
f:b=n
p=o
f=e
i:q=2
B=int32(*_u8(a,uint32(b+q)))
C=int32(*_u8(a,uint32(b+1)))
i=8
D=int32(*_u8(a,uint32(b)))
r=16
*_i32(a,uint32(f))=B|(C<<(uint(i)%32)|D<<(uint(r)%32))
E=int32(*_u8(a,uint32(b+13)))
F=int32(*_u8(a,uint32(b+12)))
G=int32(*_u8(a,uint32(b+11)))
*_i32(a,uint32(f+4))=E|(F<<(uint(i)%32)|G<<(uint(r)%32))
s=b+22
j=p+q
if c&-2!=j{b=s
p=j
f=f+i
goto i
}
if c&1==0{goto a
}
g=s
t=j
goto g
}
func Fn31463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,h,d,o,p,q,j,c,O,P int32
var Q,R,S,T,r,s,t,e,f,g,u,v,w,x,y,z int64
var A,B,C,D,E,F,G,U,V,W,X,Y,Z,H,I,k int64
var l,n,J,K,L,N int64
i=m.G0
b=i+ -64
m.G0=b
if l2==0{*_i64(a,uint32(b)+56)=281474976710656
*_i64(a,uint32(b)+48)=65536
h=i+ -16
}else{h=l2
}
d= *_i32(a,uint32(l1)+152)
if l3!=0{p=l3
q=l3+4
}else{o=0
*_i32(a,uint32(b)+40)=o
*_i32(a,uint32(b)+44)=o
p=i+ -20
q=i+ -24
}
Q= *_i64(a,uint32(d)+52)
*_i64(a,uint32(b)+32)=Q
R= *_i64(a,uint32(d)+44)
*_i64(a,uint32(b)+24)=R
S= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=S
T= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+16)=T
j=i+ -56
c=i+ -40
if j==0{}else{if c==0{}else{r=int64(*_i32(a,uint32(j)+12))
s=int64(*_i32(a,uint32(c)+12))
t=r*s
e=63
f=32768
g=16
u=int64(*_i32(a,uint32(j)+8))
v=int64(*_i32(a,uint32(c)+4))
w=u*v
*_i32(a,uint32(c)+12)=base.I32_wrap_i64(int64(uint64(t+t>>(uint(e)%64)+f)>>(uint(g)%64)))+base.I32_wrap_i64(int64(uint64(w+w>>(uint(e)%64)+f)>>(uint(g)%64)))
x=int64(*_i32(a,uint32(c)+8))
y=r*x
z=int64(*_i32(a,uint32(c)))
A=u*z
*_i32(a,uint32(c)+8)=base.I32_wrap_i64(int64(uint64(y+y>>(uint(e)%64)+f)>>(uint(g)%64)))+base.I32_wrap_i64(int64(uint64(A+A>>(uint(e)%64)+f)>>(uint(g)%64)))
B=int64(*_i32(a,uint32(j)+4))
C=s*B
D=int64(*_i32(a,uint32(j)))
E=v*D
*_i32(a,uint32(c)+4)=base.I32_wrap_i64(int64(uint64(C+C>>(uint(e)%64)+f)>>(uint(g)%64)))+base.I32_wrap_i64(int64(uint64(E+E>>(uint(e)%64)+f)>>(uint(g)%64)))
F=B*x
G=z*D
*_i32(a,uint32(c))=base.I32_wrap_i64(int64(uint64(F+F>>(uint(e)%64)+f)>>(uint(g)%64)))+base.I32_wrap_i64(int64(uint64(G+G>>(uint(e)%64)+f)>>(uint(g)%64)))
}
}
U=int64(*_i32(a,uint32(h)+4))
O= *_i32(a,uint32(p))
V=int64(*_i32(a,uint32(h)))
W=int64(*_i32(a,uint32(h)+12))
P= *_i32(a,uint32(q))
X=int64(*_i32(a,uint32(h)+8))
Y= *_i64(a,uint32(b)+24)
*_i64(a,uint32(d)+44)=Y
Z= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+52)=Z
H=int64(*_i32(a,uint32(d)+60))
I=X*H
k=63
l=32768
n=16
J=int64(*_i32(a,uint32(d)+64))
K=W*J
*_i32(a,uint32(d)+64)=P+base.I32_wrap_i64(int64(uint64(I+I>>(uint(k)%64)+l)>>(uint(n)%64)))+base.I32_wrap_i64(int64(uint64(K+K>>(uint(k)%64)+l)>>(uint(n)%64)))
L=J*U
N=V*H
*_i32(a,uint32(d)+60)=base.I32_wrap_i64(int64(uint64(L+L>>(uint(k)%64)+l)>>(uint(n)%64)))+(O+base.I32_wrap_i64(int64(uint64(N+N>>(uint(k)%64)+l)>>(uint(n)%64))))
m.G0=b- -64
return 0
}
func Fn31725(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,J,K,t,f,g,u,v,b,e,h,i,c,w,x,j int32
var y,k,l,n,z,o,p,A,B,C,D,q,E,d,r,F int32
var G,H,I int32
s= *_i32(a,uint32(l1))
if s== -1{goto c
}
J=int32(*_i8(a,uint32(l0)+104))
K=int32(*_i8(a,uint32(l0)+105))
t=s
f=l1+4
g=0
d:u=l1+g*384
v=0
b=t
e=24
h=f
i=v
c=v
e:w=base.B2i32(31<b)<<2
x= *_i32(a,uint32(w+(u+i<<5)))
if x== -1{goto f
}
j=0
y=x
k=w+h
g:l=int32(*_i8(a,uint32(y+(l0+100))))
if l==0{d=e
r=c
goto a
}
if l<j{goto h
}
n=l
i:z= *_i32(a,uint32(k))
if z!= -1{j=n
y=z
k=k+4
goto g
}
o=n
j:if o<=c{d=e
r=c
goto a
}
if b<32{goto k
}
p=b&31
A=base.B2i32(p!=5)|base.B2i32(base.I32_extend8_s(J)<base.I32_extend8_s(K))
if A!=0{goto l
}
B=e
m:if A!=0{goto n
}
C=5
o:D=C
q=B
p:if D==q{goto q
}
E=c
r:d=q
r=E
a:F=i+1
G= *_i32(a,uint32(u+F<<5))
if G!= -1{b=G
e=d
h=h+32
i=F
c=r
goto e
}
H=g+1
I= *_i32(a,uint32(l1+H*384))
if I!= -1{goto s
}
b:return d
c:return 24
f:o=0
goto j
h:n=j
goto i
k:D=b
q=b
goto p
l:B=p
goto m
n:C=p
goto o
q:E=o
goto r
s:if d==24{t=I
f=f+384
g=H
goto d
}
goto b
goto b
}
func Fn31772(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,q,c,r,b,s,i,t,u,j,v,w,x,y,z,k int32
var g,A,d,B,C,D,E,F,G,H,I,J,K,e,L,N int32
var O,l,P,n,f int32
var Q,o,p float64
h=0
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l2))
if h<r{f=h
goto c
}
b= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+8)
i=Fn31756(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l2))
if 0<u{goto b
}
if i!=0{f=i
goto c
}
j=l1+ -1
*_i32(a,uint32(c+12))=j
if 1^base.B2i32(j<l1)!=0{goto e
}
v= *_i32(a,uint32(c)+12)
w=Fn31776(m,l0,v,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn31776(m,l0,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=1
g=Fn31771(m,b,base.F64_convert_i32_s(w+k),k,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=Fn31771(m,b,base.F64_convert_i32_s(g+25),1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn31771(m,b,base.F64_convert_i32_s(y+1),0,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l2))
if 0<E{goto b
}
Q= *(*float64)(unsafe.Add(a,_consts[172]))
o=base.F64_div(base.F64_convert_i32_s(C-g),Q)
if base.F64_ge(o,float64(0))!=0{goto f
}
p=float64(-0.5)
g:if base.I32_trunc_sat_f64_s(base.F64_add(o,p))!=12{e=d
goto d
}
F=Fn31777(m,b,g,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto h
}
i:J=Fn31771(m,b,base.F64_convert_i32_s(d+25),1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=J
d:L= *_i32(a,uint32(l2))
if 0<L{goto b
}
N= *_i32(a,uint32(l0)+8)
Fn31757(m,N,l1,e,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=0
P= *_i32(a,uint32(l2))
if P<=l{goto j
}
n=l
k:f=n
c:m.G0=c+16
return f
a:return 0
b:f=0
goto c
e: *_i32(a,uint32(l2))=1
goto b
f:p=float64(0.5)
goto g
h:H=Fn31777(m,b,d,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{e=d
goto d
}
goto i
j:n=e
goto k
}
func Fn31982(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,E,F,b,G,H,c,I,J,K,j,L,d,N,O,k int32
var P,Q,R,S,T,l,n,o,p,q,r,U,f,V,s,t int32
var u,v,w,x,y,W,g,X,z,Y,h,Z,aa,ab,A,ac int32
var ad,B,ae,af,e,ag,ah,ai,aj,ak,al,am,an,ao,ap,C int32
var i,aq,ar,as,at,au,av,aw,ax,ay int32
_,_,_=Z,al,ax
D=m.G0
E=m.G4
if D-E<65536{goto j
}
F=m.G0
b=F-48
m.G0=b
G= *_i32(a,uint32(l2))
if 0<G{goto b
}
H= *_i32(a,uint32(l0)+112)
if H==0{goto k
}
*_i32(a,uint32(b)+24)=l1
c=Fn31827(m,b+28,b+24,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b))=J
K= *_i32(a,uint32(l2))
if 0<K{goto c
}
j= *_i32(a,uint32(l0)+112)
L=int32(*_u8(a,uint32(j)+16))
if L==0{goto l
}
m:ab= *_i32(a,uint32(l2))
if ab<=0{goto n
}
d:B= *_i32(a,uint32(l0)+112)
Fn31831(m,B+20,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=0
*_u8(a,uint32(B)+16)=uint8(af)
e=Fn34278(m,2436)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if e!=0{goto o
}
an= *_i32(a,uint32(l2))
if 0<an{goto e
}
*_i32(a,uint32(l2))=7
e:Fn31888(m,e,c+12,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l2))
if ap<=0{goto p
}
at= *_i32(a,uint32(e))
au= *_i32(a,uint32(at)+4)
m.T0[au].(func(*base.Module,int32))(m,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q:Fn31908(m,l0,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:ax=Fn32298(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:m.G0=b+48
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l2))=7
goto b
a:return
l:d=Fn31828(m,b+4,j+20)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d==c{goto r
}
O= *_i32(a,uint32(d))
k=4
P= *_i32(a,uint32(O-k))
Q= *_i32(a,uint32(P)+4)
R= *_i32(a,uint32(c))
S= *_i32(a,uint32(R-k))
T= *_i32(a,uint32(S)+4)
if Q!=T{goto s
}
l= *_i32(a,uint32(d)+4)
if l!=0{goto t
}
p= -1
q=int32(*_i8(a,uint32(d)+10))
if q<0{f=p
goto f
}
r=int32(*_i16(a,uint32(d)+8))
if r<0{f=p
goto f
}
U= *_i32(a,uint32(q<<2)+uint32(_consts[173]))
f=U+r
f:V= *_i32(a,uint32(f<<2)+uint32(_consts[174]))
s=V
u:t= *_i32(a,uint32(c)+4)
if t!=0{goto v
}
w= -1
x=int32(*_i8(a,uint32(c)+10))
if x<0{g=w
goto g
}
y=int32(*_i16(a,uint32(c)+8))
if y<0{g=w
goto g
}
W= *_i32(a,uint32(x<<2)+uint32(_consts[173]))
g=W+y
g:X= *_i32(a,uint32(g<<2)+uint32(_consts[174]))
z=X
w:Y=Fn37990(m,s,z)
a=m.M
h=base.B2i32(Y==0)
h:Z=Fn32298(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if h!=0{goto c
}
goto m
r:h=1
goto h
s:h=0
goto h
t:n= *_i32(a,uint32(l)+52)
if n!=0{goto x
}
o=9844351
y:s=o
goto u
x:o=n
goto y
v:u= *_i32(a,uint32(t)+52)
if u!=0{goto z
}
v=9844351
A:z=v
goto w
z:v=u
goto A
n:A=l0+98
if l1==0{ad=0
*_u16(a,uint32(A))=uint16(ad)
goto d
}
Fn35774(m,A,l1,3)
a=m.M
ac=0
*_u16(a,uint32(l0)+104)=uint16(ac)
goto d
o:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+156)
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn31892(m,e,aj)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
p:C= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(C)+744)
if i!=0{goto B
}
i: *_i32(a,uint32(C)+744)=e
goto q
B:aq= *_i32(a,uint32(i))
ar= *_i32(a,uint32(aq)+4)
m.T0[ar].(func(*base.Module,int32))(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto i
goto i
}
func Fn32078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,d,z,e,A,B,C,D,l,E,n,F,G,H,c int32
var f,o,g,h,i,j,I,k,p,J,q,K,r,L,s,t int32
var N,u,v,w,x int32
y=l5
b=l4-l3
d= *_i32(a,uint32(l6))
if 0<d{goto a
}
if l1!=0{goto b
}
z= *_i32(a,uint32(l0)+124)
e=z-b
if e<0{goto b
}
*_i32(a,uint32(l0)+124)=e
A= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=A+b
c=e
f=d
c:if 0<f{goto a
}
if b<=0{goto a
}
o=1
g=l3<<(uint(o)%32)
h=l3
i=c<<(uint(o)%32)
j=c
d:I= *_i32(a,uint32(l2)+8)
k=int32(*_i16(a,uint32(l2)+4))
if k<0{goto e
}
p=k>>5
f:if uint32(h)<uint32(p){goto g
}
r=65535
h:L= *_i32(a,uint32(l0)+4)
s=int32(*_u8(a,uint32(l0)))
if s!=0{goto i
}
t=l0+4
j: *_u16(a,uint32(t+i))=uint16(r)
N= *_i32(a,uint32(l0)+84)
if s!=0{goto k
}
u=l0+84
l: *_u8(a,uint32(u+j))=uint8(y)
v=2
w=1
x=h+w
if l4!=x{g=g+v
h=x
i=i+v
j=j+w
goto d
}
a:return b
b:B= *_i32(a,uint32(l0)+128)
if l1!=B{goto m
}
C= *_i32(a,uint32(l0)+8)
D=int32(*_u8(a,uint32(l0)))
if D!=0{goto n
}
l=40
o:E= *_i32(a,uint32(l0)+124)
n=E+l1
if!(l-n<b){*_i32(a,uint32(l0)+128)=l1+b
c=n
f=d
goto c
}
m:F=Fn32076(m,l0,l1,b,l6)
a=m.M
G=m.ExcPending
if G!=0{goto p
}
H= *_i32(a,uint32(l6))
c=F
f=H
goto c
n:l=C
goto o
p:return 0
e:p=I
goto f
g:J= *_i32(a,uint32(l2)+16)
if k&2!=0{goto q
}
q=J
r:K=int32(*_u16(a,uint32(q+g)))
r=K
goto h
q:q=l2+6
goto r
i:t=L
goto j
k:u=N
goto l
}
func Fn32359(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,v,b,w,k,l,f,c,g,n,o,x,h,i,y,p int32
var z,A,q,r,B,s,t,j,C,D,E,F,u,d int32
var G,H int64
e=0
v=m.G0
b=v-48
m.G0=b
w= *_i32(a,uint32(l0)+8)
k=int32(*_i16(a,uint32(l0)+4))
if k<e{goto c
}
l=k>>5
d:if l==0{d=e
goto a
}
f=e
c=0
g=e
n=e
o=e
e:if c<0{goto f
}
if c!=0{goto g
}
B= *_i32(a,uint32(l0)+8)
s=int32(*_i16(a,uint32(l0)+4))
if s<0{goto h
}
t=s>>5
i:if t<=0{d=f
goto a
}
b: *_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=g
G= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=G
H= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=H
Fn32357(m,b+32,b,l0,l2)
a=m.M
j=0
C= *_i32(a,uint32(l2))
if j<C{d=j
goto a
}
D= *_i32(a,uint32(b)+40)
E= *_i32(a,uint32(b)+36)
F= *_i32(a,uint32(b)+32)
u= *_i32(a,uint32(b)+44)
if u!=l1{f=j
c=F
g=D
n=E
o=u
goto e
}
d=1
a:m.G0=b+48
return d
c:l=w
goto d
f:d=f
goto a
g:switch g{case 0:default:goto b
case 2:goto j
}
A= *_i32(a,uint32(l0)+8)
q=int32(*_i16(a,uint32(l0)+4))
if q<0{goto k
}
r=q>>5
l:if c<r{goto b
}
d=f
goto a
j:x= *_i32(a,uint32(l0)+8)
h=int32(*_i16(a,uint32(l0)+4))
if h<0{goto m
}
i=h>>5
n:if uint32(i)<=uint32(c){goto b
}
if c!=i-1{goto b
}
y= *_i32(a,uint32(l0)+16)
if h&2!=0{goto o
}
p=y
p:z=int32(*_u16(a,uint32(c<<1+p)))
if z!=39{goto b
}
d=0
goto a
m:i=x
goto n
o:p=l0+6
goto p
k:r=A
goto l
h:t=B
goto i
}
func Fn32387(m*base.Module,l0 int32)int32{var b,a int32
if 128<=l0{goto c
}
if uint32(l0)<33{goto d
}
b:a=0
a:return a&1
d:a=base.I32_wrap_i64(int64(base.Ui64(int64(4294983168))>>(uint(base.I64_extend_i32_u(l0))%64)))
goto a
c:b=1
if l0<=8191{goto e
}
switch l0+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,40,41,47,95:a=b
goto a
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto b
default:}
if l0==12288{a=b
goto a
}
if l0!=65279{goto b
}
a=b
goto a
e:if l0==160{a=b
goto a
}
if l0==5760{a=b
goto a
}
if l0!=6158{goto b
}
a=b
goto a
}
func Fn32492(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,n,o,p,g,q,r,i,d,s,j,b,t,u,e,v int32
var k,h,w,x int32
var l,c int64
_=u
f=0
n=2
*_u16(a,uint32(l0)+40)=uint16(n)
*_i32(a,uint32(l0)+32)=f
*_u8(a,uint32(l0)+28)=uint8(f)
o=65533
*_u16(a,uint32(l0)+16)=uint16(o)
*_i32(a,uint32(l0)+8)=25855404
*_i32(a,uint32(l0))=f
*_i32(a,uint32(l0)+36)=26254004
Fn35503(m,l0+36)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
*_u8(a,uint32(l0)+164)=uint8(g)
*_i32(a,uint32(l0)+144)= -2
q=1
*_u8(a,uint32(l0)+140)=uint8(q)
*_i32(a,uint32(l0)+128)=g
l=0
*_i64(a,uint32(l0)+100)=l
*_i32(a,uint32(l0)+192)=g
r=65535
*_u16(a,uint32(l0)+156)=uint16(r)
i=l0+200
*_i64(a,uint32(i)+4)=l
*_i32(a,uint32(i))=25859152
d=0
*_i32(a,uint32(l0)+240)=d
*_i64(a,uint32(l0)+232)=0
*_i32(a,uint32(l0)+228)=25857888
s=1
*_u8(a,uint32(l0)+224)=uint8(s)
j=25856312
*_i32(a,uint32(l0)+220)=j
*_u8(a,uint32(l0)+216)=uint8(d)
*_i32(a,uint32(l0)+212)=j
b=l0+248
*_i32(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)= -4294967296
*_u16(a,uint32(b)+68)=uint16(d)
t=2
*_u16(a,uint32(b)+8)=uint16(t)
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=25857368
u=Fn32571(m,l0+332)
a=m.M
e=l0+344
v=17
*_u8(a,uint32(e)+10)=uint8(v)
k=0
*_u16(a,uint32(e)+8)=uint16(k)
*_i32(a,uint32(e)+4)=k
*_i32(a,uint32(e))=25849780
c=0
*_i64(a,uint32(l0)+416)=c
h=0
*_u8(a,uint32(l0)+408)=uint8(h)
*_i64(a,uint32(l0)+400)=4294967295
*_i32(a,uint32(l0)+392)=h
*_u8(a,uint32(l0)+368)=uint8(h)
*_i32(a,uint32(l0)+364)=2
*_i32(a,uint32(l0)+360)=l0+376
*_i64(a,uint32(l0)+424)=c
*_i64(a,uint32(l0)+432)=c
*_i64(a,uint32(l0)+440)=c
*_i64(a,uint32(l0)+448)=c
*_i64(a,uint32(l0)+456)=c
w=Fn32493(m,l0,l1,1,l2)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l0))=w
return l0
}
a:return 0
}
func Fn32553(m*base.Module,l0 int32)int32{a:=m.M
var t,c,b,u,P,v,Q,w,h,R,i,x,y,S,z,T int32
var U,A,V,j,B,C,W,d,X,D,k,g,l,E,n,F int32
var o,p,Y,Z,G,aa,H,ab,I,q,ac,r,J,ad,K,ae int32
var af,L,ag,ah,s,N,ai,O,aj,e,ak,al,f int32
_,_=Y,ak
t=m.G0
c=t+ -64
m.G0=c
b=1
u=int32(*_u16(a,uint32(l0)+200))
if u&b!=0{goto d
}
v=int32(*_u16(a,uint32(l0)+72))
if v&1!=0{f=b
goto b
}
Q= *_i32(a,uint32(l0)+204)
w=base.I32_extend16_s(u)
if w<0{goto e
}
h=w>>5
f:R= *_i32(a,uint32(l0)+76)
i=base.I32_extend16_s(v)
if i<0{goto g
}
x=i>>5
h:if h!=x{f=b
goto b
}
y=l0+196
S= *_i32(a,uint32(l0)+84)
if i&2!=0{goto i
}
z=S
j:T= *_i32(a,uint32(y)+16)
U=int32(*_u16(a,uint32(y)+4))
if U&2!=0{goto k
}
A=T
l:V=Fn37983(m,A,z,h<<1)
a=m.M
if base.B2i32(V==0)==0{f=b
goto b
}
m:j=l0+132
B=1
C=2147483647
W=m.G0
d=W-16
m.G0=d
X= *_i32(a,uint32(j)+8)
D=int32(*_u16(a,uint32(j)+4))
k=base.I32_extend16_s(D)
if k<0{goto n
}
g=k>>5
o:if B<g{goto p
}
l=g
q:if D&17==0{goto r
}
s:o= -2
p=l0+138
c: *_i32(a,uint32(d)+12)=p+l<<1
Y=Fn35510(m,c,0,d+12,o)
a=m.M
Z= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=Z
m.G0=d+16
G=int32(*_u16(a,uint32(c)+4))
if G&1!=0{goto t
}
H=int32(*_u16(a,uint32(l0)+8))
if H&1!=0{e=b
goto a
}
ab= *_i32(a,uint32(c)+8)
I=base.I32_extend16_s(G)
if I<0{goto u
}
q=I>>5
v:ac= *_i32(a,uint32(l0)+12)
r=base.I32_extend16_s(H)
if r<0{goto w
}
J=r>>5
x:if q!=J{e=b
goto a
}
ad= *_i32(a,uint32(l0)+20)
if r&2!=0{goto y
}
K=ad
z:ae= *_i32(a,uint32(c)+16)
af=int32(*_u16(a,uint32(c)+4))
if af&2!=0{goto A
}
L=ae
B:ag=Fn37983(m,L,K,q<<1)
a=m.M
if base.B2i32(ag==0)==0{e=b
goto a
}
C:ah= *_i32(a,uint32(l0)+140)
s=int32(*_i16(a,uint32(l0)+136))
if s<0{goto D
}
N=s>>5
E:if N==0{e=b
goto a
}
ai= *_i32(a,uint32(l0)+148)
if s&2!=0{goto F
}
O=ai
G:aj=int32(*_u16(a,uint32(O)))
e=base.B2i32(aj!=45)
a:ak=Fn35521(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto H
}
f=e
b:m.G0=c- -64
return f
d:P=int32(*_u16(a,uint32(l0)+72))
if P&1!=0{goto m
}
f=b
goto b
e:h=Q
goto f
g:x=R
goto h
i:z=l0+74
goto j
k:A=l0+202
goto l
n:g=X
goto o
p:l=B
goto q
r:E=g-l
if C<E{goto I
}
n=E
J:if k&2!=0{goto K
}
F= *_i32(a,uint32(j)+16)
if F!=0{o=n
p=F
goto c
}
goto s
I:n=C
goto J
K:o=n
p=l0+138
goto c
t:aa=int32(*_u16(a,uint32(l0)+8))
if aa&1!=0{goto C
}
e=b
goto a
u:q=ab
goto v
w:J=ac
goto x
y:K=l0+10
goto z
A:L=t+ -58
goto B
D:N=ah
goto E
F:O=l0+138
goto G
H:return 0
}
func Fn32664(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ak,al,am,an,ao,q,l,ap,E,F,aq,s,t,ar,u,G int32
var b,H,I,J,f,K,n,g,as,L,N,at,v,w,au,x int32
var O,c,P,Q,R,h,S,T,av,aw,i,U,V,o,ax,W int32
var X,ay,y,z,az,A,Y,d,Z,aa,ab,j,ac,aA,aB,aC int32
var r,p,aD,ad,ae,aE,B,C,aF,D,af,e,ag,ah,ai,k int32
var aj int32
_=al
ak= *_i32(a,uint32(l2))
if 0<ak{goto e
}
al=Fn35527(m,l0+4,l1)
a=m.M
am=m.ExcPending
if am!=0{goto g
}
*_i32(a,uint32(l0)+400)=l0+72
Fn32665(m,l0,l2)
a=m.M
an=m.ExcPending
if an!=0{goto g
}
ao= *_i32(a,uint32(l2))
if 0<ao{goto e
}
q= *_i32(a,uint32(l0)+396)
l= *_i32(a,uint32(l0)+392)
ap= *_i32(a,uint32(l)+8)
E=int32(*_i16(a,uint32(l)+4))
if E<0{goto h
}
F=E>>5
i:if q==F{goto f
}
aq= *_i32(a,uint32(l)+8)
s=int32(*_i16(a,uint32(l)+4))
if s<0{goto j
}
t=s>>5
k:if uint32(t)<=uint32(q){f=65535
goto a
}
ar= *_i32(a,uint32(l)+16)
if s&2!=0{goto l
}
u=ar
m:G=u+q<<1
b=int32(*_u16(a,uint32(G)))
if b&63488!=55296{f=b
goto a
}
if b&1024==0{goto n
}
if q<=0{f=b
goto a
}
J=int32(*_u16(a,uint32(G-2)))
if J&64512!=55296{f=b
goto a
}
f=b+J<<10-56613888
a:K=f
o:if K!=59{goto f
}
n= *_i32(a,uint32(l0)+396)
g= *_i32(a,uint32(l0)+392)
as= *_i32(a,uint32(g)+8)
L=int32(*_i16(a,uint32(g)+4))
if L<0{goto p
}
N=L>>5
q:if n!=N{goto r
}
i=g
U=n
V=2
s:o=U+V
*_i32(a,uint32(l0)+396)=o
ax= *_i32(a,uint32(i)+8)
W=int32(*_i16(a,uint32(i)+4))
if W<0{goto t
}
X=W>>5
u:if o==X{goto f
}
ay= *_i32(a,uint32(i)+8)
y=int32(*_i16(a,uint32(i)+4))
if y<0{goto v
}
z=y>>5
w:if uint32(z)<=uint32(o){j=65535
goto b
}
az= *_i32(a,uint32(i)+16)
if y&2!=0{goto x
}
A=az
y:Y=A+o<<1
d=int32(*_u16(a,uint32(Y)))
if d&63488!=55296{j=d
goto b
}
if d&1024==0{goto z
}
if o<=0{j=d
goto b
}
ab=int32(*_u16(a,uint32(Y-2)))
if ab&64512!=55296{j=d
goto b
}
j=d+ab<<10-56613888
b:ac=j
A:if ac== -1{goto f
}
aA=1
*_u8(a,uint32(l0)+404)=uint8(aA)
*_i32(a,uint32(l0)+400)=l0+232
Fn32665(m,l0,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto g
}
aC= *_i32(a,uint32(l2))
if 0<aC{goto e
}
f:r= *_i32(a,uint32(l0)+396)
p= *_i32(a,uint32(l0)+392)
aD= *_i32(a,uint32(p)+8)
ad=int32(*_i16(a,uint32(p)+4))
if ad<0{goto B
}
ae=ad>>5
C:if r==ae{goto e
}
aE= *_i32(a,uint32(p)+8)
B=int32(*_i16(a,uint32(p)+4))
if B<0{goto D
}
C=B>>5
E:if uint32(C)<=uint32(r){k=65535
goto c
}
aF= *_i32(a,uint32(p)+16)
if B&2!=0{goto F
}
D=aF
G:af=D+r<<1
e=int32(*_u16(a,uint32(af)))
if e&63488!=55296{k=e
goto c
}
if e&1024==0{goto H
}
if r<=0{k=e
goto c
}
ai=int32(*_u16(a,uint32(af-2)))
if ai&64512!=55296{k=e
goto c
}
k=e+ai<<10-56613888
c:aj=k
I:if aj== -1{goto e
}
*_i32(a,uint32(l2))=65555
e:return
g:return
h:F=ap
goto i
j:t=aq
goto k
l:u=l+6
goto m
n:H=q+1
if H==t{f=b
goto a
}
I=int32(*_u16(a,uint32(u+H<<1)))
if I&64512!=56320{f=b
goto a
}
K=b<<10+I-56613888
goto o
p:N=as
goto q
r:at= *_i32(a,uint32(g)+8)
v=int32(*_i16(a,uint32(g)+4))
if v<0{goto J
}
w=v>>5
K:if uint32(w)<=uint32(n){h=65535
goto d
}
au= *_i32(a,uint32(g)+16)
if v&2!=0{goto L
}
x=au
M:O=x+n<<1
c=int32(*_u16(a,uint32(O)))
if c&63488!=55296{h=c
goto d
}
if c&1024==0{goto N
}
if n<=0{h=c
goto d
}
R=int32(*_u16(a,uint32(O-2)))
if R&64512!=55296{h=c
goto d
}
h=c+R<<10-56613888
d:S=h
O:if uint32(S)<65536{goto P
}
T=2
Q:av= *_i32(a,uint32(l0)+396)
aw= *_i32(a,uint32(l0)+392)
i=aw
U=av
V=T
goto s
J:w=at
goto K
L:x=g+6
goto M
N:P=n+1
if P==w{h=c
goto d
}
Q=int32(*_u16(a,uint32(x+P<<1)))
if Q&64512!=56320{h=c
goto d
}
S=c<<10+Q-56613888
goto O
P:T=1
goto Q
t:X=ax
goto u
v:z=ay
goto w
x:A=i+6
goto y
z:Z=o+1
if Z==z{j=d
goto b
}
aa=int32(*_u16(a,uint32(A+Z<<1)))
if aa&64512!=56320{j=d
goto b
}
ac=d<<10+aa-56613888
goto A
B:ae=aD
goto C
D:C=aE
goto E
F:D=p+6
goto G
H:ag=r+1
if ag==C{k=e
goto c
}
ah=int32(*_u16(a,uint32(D+ag<<1)))
if ah&64512!=56320{k=e
goto c
}
aj=e<<10+ah-56613888
goto I
}
func Fn32944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,v,w,c,x,y,k,z,A,B,C,D,l,d,E,F int32
var n,o,p,f,e,q,r,g,h,s,b,i,t,G,H,I int32
var J,K,j int32
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
c=w-16
m.G0=c
x= *_i32(a,uint32(l4))
if 0<x{goto a
}
y= *_i32(a,uint32(l0)+148)
if y==2{goto d
}
k=l0+148
z=Fn35370(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto d
}
Fn32940(m,l0,l4)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(l4))
*_i32(a,uint32(l0)+152)=C
Fn35371(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
g:d=0
E= *_i32(a,uint32(l4))
if d<E{goto a
}
F= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l1))=F
n= *_i32(a,uint32(l0)+136)
if n==0{b=d
goto c
}
o= *_i32(a,uint32(l3))
if o<=0{b=d
goto c
}
p=int32(*_i16(a,uint32(l0)+140))
if p<=0{b=d
goto c
}
f=n
e=d
q=p
h:r= *_i32(a,uint32(f))
if r!=0{goto i
}
h=e
j:s=q-1
if s!=0{f=f+4
e=h
q=s
goto h
}
b=h
c:i= *_i32(a,uint32(l0)+144)
if i==0{j=b
goto e
}
t= *_i32(a,uint32(l3))
if t<=b{j=b
goto e
}
*_i32(a,uint32(c)+8)=t-b
G= *_i32(a,uint32(i))
H= *_i32(a,uint32(G)+72)
m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32))(m,i,c+12,l2+b<<2,c+8,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l4))
if 0<J{goto a
}
K= *_i32(a,uint32(c)+8)
j=K+b
e: *_i32(a,uint32(l3))=j
a:m.G0=c+16
return
f:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(l0)+152)
if l<=0{goto g
}
*_i32(a,uint32(l4))=l
goto a
b:return
i: *_i32(a,uint32(l2+e<<2))=r
g=e+1
if o<=g{b=g
goto c
}
h=g
goto j
}
func Fn33145(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,c,i,s,t,u,v,d,e,j,k,w,f,g,x,l int32
var y,z,A,b,n,o,h,p,q,B,C int32
var D,E int64
r= *_i32(a,uint32(l2))
if r<=0{goto b
}
c:return
b:c= *_i32(a,uint32(l1)+24)
if c==0{goto d
}
s= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=s
t= *_i32(a,uint32(l1)+48)
if t==0{goto e
}
u= *_i32(a,uint32(l1)+32)
v= *_i32(a,uint32(l1)+40)
d= *_i32(a,uint32(l1)+36)
e= *_i32(a,uint32(l1)+44)
j=d+e
k= *_i32(a,uint32(l0)+48)
if j<=k{goto f
}
f=(j+3)& -4
g=Fn34278(m,f<<2+256)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{goto g
}
y= *_i32(a,uint32(l0)+48)
if y!=0{goto h
}
i: *_i32(a,uint32(l0)+48)=f
*_i32(a,uint32(l0)+40)=g
b=g
n=f
j:o=2
base.MemoryCopy(m,b+n<<(uint(o)%32),c,int32(256))
h=e<<(uint(o)%32)
if h!=0{goto k
}
l:p=b+h
q=d<<2
if q!=0{goto m
}
n: *_i32(a,uint32(l0)+44)=e
*_i32(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+32)=p
B= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+24)=B+C<<2
goto c
d:i=0
*_i32(a,uint32(l0)+44)=i
*_i32(a,uint32(l0)+36)=i
*_i64(a,uint32(l0)+24)=0
return
e: *_i32(a,uint32(l0)+24)=c
D= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=D
E= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=E
return
f:w= *_i32(a,uint32(l0)+40)
b=w
n=k
goto j
a:return
g:l=0
*_i32(a,uint32(l0)+44)=l
*_i32(a,uint32(l0)+36)=l
*_i64(a,uint32(l0)+24)=0
*_i32(a,uint32(l2))=7
return
h:z= *_i32(a,uint32(l0)+40)
Fn34280(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto i
k:base.MemoryCopy(m,b,v,h)
goto l
m:base.MemoryCopy(m,p,u,q)
goto n
}
func Fn33196(m*base.Module,l0 int32){a:=m.M
var ab,h,i,f,b,j,ac,o,x,ad,y,ae,z,d,k,p int32
var af,A,B,ag,C,l,D,E,q,F,G,H,I,r,J,K int32
var L,c,ah,s,t,g,N,O,ai,P,aj,Q,e,u,ak,R int32
var S,al,T,n,U,V,v,W,X,Y,Z,w,aa,am,an int32
ab=m.G0
h=ab-16
m.G0=h
i= *_i32(a,uint32(l0)+20)
if i!=0{*_i32(a,uint32(i))=0
f= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(i)+4)=f
b= *_i32(a,uint32(l0)+8)
if f<16{d=0
}else{j=f-15
ac= *_i32(a,uint32(b)+8)
o=int32(*_i16(a,uint32(b)+4))
if o<0{x=ac
}else{x=o>>5
}
if uint32(x)<=uint32(j){d=j
}else{ad= *_i32(a,uint32(b)+16)
if o&2!=0{y=b+6
}else{y=ad
}
ae=int32(*_u16(a,uint32(j<<1+y)))
if ae&64512==56320{z=f-14
}else{z=j
}
d=z
}
}
k=f-d
p=i+8
af= *_i32(a,uint32(b)+16)
A=int32(*_u16(a,uint32(b)+4))
if A&2!=0{B=b+6
}else{B=af
}
ag= *_i32(a,uint32(b)+8)
C=base.I32_extend16_s(A)
if C<0{l=ag
}else{l=C>>5
}
if d<l{D=d
}else{D=l
}
E=0
if E<=d{q=D
}else{q=E
}
F=B+q<<1
if p==F{}else{G=l-q
if k<G{H=k
}else{H=G
}
I=0
if I<=k{r=H
}else{r=I
}
if r<=0{}else{J=r<<1
if J==0{}else{base.MemoryCopy(m,p,F,J)
}
}
}
*_i32(a,uint32(h)+12)=p
K= *_i32(a,uint32(l0)+20)
L=0
*_u16(a,uint32(K+k<<1+8))=uint16(L)
c= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(c)+8)
s=int32(*_i16(a,uint32(c)+4))
if s<L{t=ah
}else{t=s>>5
}
g= *_i32(a,uint32(l0)+36)
N=t-g
if N<16{e=N
}else{O=g+14
if uint32(t)<=uint32(O){e=15
}else{ai= *_i32(a,uint32(c)+16)
if s&2!=0{P=c+6
}else{P=ai
}
aj=int32(*_u16(a,uint32(O<<1+P)))
if aj&64512==55296{Q=14
}else{Q=15
}
e=Q
}
}
u=K+40
ak= *_i32(a,uint32(c)+16)
R=int32(*_u16(a,uint32(c)+4))
if R&2!=0{S=c+6
}else{S=ak
}
al= *_i32(a,uint32(c)+8)
T=base.I32_extend16_s(R)
if T<0{n=al
}else{n=T>>5
}
if g<n{U=g
}else{U=n
}
V=0
if V<=g{v=U
}else{v=V
}
W=S+v<<1
if u==W{}else{X=n-v
if e<X{Y=e
}else{Y=X
}
Z=0
if Z<=e{w=Y
}else{w=Z
}
if w<=0{}else{aa=w<<1
if aa==0{}else{base.MemoryCopy(m,u,W,aa)
}
}
}
*_i32(a,uint32(h)+8)=u
am= *_i32(a,uint32(l0)+20)
an=0
*_u16(a,uint32(am+e<<1+40))=uint16(an)
}else{}
m.G0=h+16
return
}
func Fn33256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,z,h,e,i,q,j,A,r,b,f,s,t,k,l,u int32
var n,B,v,c,w,C,x,d,D,E,F,G,H,y,o,I int32
var p int32
g=0
z= *_i32(a,uint32(l2))
if g<z{p=g
goto a
}
h= *_i32(a,uint32(l0)+488)
e= *_i32(a,uint32(l0)+456)
if e==0{x= -1
goto c
}
i= *_i32(a,uint32(l0)+468)
q=2
j=base.I32_div_s(e,q)
A= *_i32(a,uint32(i+j<<(uint(q)%32)))
r= *_i32(a,uint32(h+A<<3)+4)
if l1==r{c=j
goto b
}
b=j
f=g
s=r
t=e
e:if uint32(l1)<uint32(s){goto f
}
if b==f{goto g
}
k=b
l=t
h:u=2
n=base.I32_div_s(k+l,u)
B= *_i32(a,uint32(i+n<<(uint(u)%32)))
v= *_i32(a,uint32(h+B<<3)+4)
if l1!=v{b=n
f=k
s=v
t=l
goto e
}
c=n
b:w=0
if c<w{x=c
goto c
}
if e<=c{p=w
goto a
}
C= *_i32(a,uint32(i+c<<2))
return C
a:return p
c:d= *_i32(a,uint32(l0)+476)
if-1<=d{goto i
}
j:E=Fn35909(m,l0+472,d+1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E==0{goto k
}
G= *_i32(a,uint32(l0)+488)
H= *_i32(a,uint32(l0)+476)
y=G
o=H
l: *_i32(a,uint32(l0)+476)=o+1
*_i64(a,uint32(y+o<<3))=base.I64_extend_i32_u(l1)<<32
k:Fn35900(m,l0+452,d,x^-1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
p=d
goto a
g:c= -2-b
goto b
f:if b==f{c=b^ -1
goto b
}
k=f
l=b
goto h
i:D= *_i32(a,uint32(l0)+480)
if d<D{y=h
o=d
goto l
}
goto j
d:return 0
}
func Fn33427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var ah,bg,ai,n,bh,bi,v,w,x,aj,b,ak,c,d,al,bj int32
var H,bk,y,am,an,o,ao,ap,bl,aq,I,bm,ar,bn,J,K int32
var L,N,as,z,at,O,P,au,bo,A,bp,Q,av,aw,ax,bq int32
var ay,br,az,aA,aB,aC,R,S,bs,T,aD,aE,bt,aF,B,e int32
var i,r,aG,aH,f,aI,aJ,bu,aK,aL,bv,bw,bx,j,aM,s int32
var aN,U,by,bz,C,bA,D,aO,aP,p,aQ,aR,bB,aS,V,bC int32
var aT,bD,W,X,Y,Z,aU,E,aV,aa,ab,aW,bE,F,bF,ac int32
var aX,aY,aZ,bG,a0,bH,a1,a2,a3,a4,ad,ae,bI,af,a5,a6 int32
var bJ,a7,G,g,k,t,a8,a9,h,ba,bb,bK,bc,bd,bL,bM int32
var bN,l,be,u,bf,ag,bO,q int32
ah=0
bg= *_i32(a,uint32(l9))
if ah<bg{q=ah
goto a
}
if 1<uint32(l1){goto b
}
if 11<uint32(l3){goto b
}
if l4<=0{goto b
}
if 86399999<uint32(l6){goto b
}
if uint32((l5-8)&255)<249{goto b
}
if l7<l4{goto b
}
ai=31
if uint32(ai-l8|(ai-l7))<4{goto j
}
b: *_i32(a,uint32(l9))=1
return-1
a:return q
j:n= *_i32(a,uint32(l0)+96)
bh=int32(*_u8(a,uint32(l0)+100))
if bh==0{q=n
goto a
}
if l1!=1{q=n
goto a
}
bi= *_i32(a,uint32(l0)+92)
if l2<bi{q=n
goto a
}
v=0
w=int32(*_i8(a,uint32(l0)+68))
x=int32(*_i8(a,uint32(l0)+84))
aj=base.B2i32(x<w)
b=base.I32_extend8_s(l7)
ak=base.I32_extend8_s(l8)
c=base.I32_extend8_s(l4)
d=base.I32_extend8_s(l5)
al=v-n
bj= *_i32(a,uint32(l0)+76)
if bj==2{goto k
}
H=v
l:bk= *_i32(a,uint32(l0)+104)
y=int32(*_i8(a,uint32(l0)+70))
am=int32(*_i8(a,uint32(l0)+69))
an= *_i32(a,uint32(l0)+72)
o=l6+H
if 86400000<=o{goto m
}
if 0<=o{B=l3
e=c
i=d
r=o
goto g
}
aA=l3
aB=c
aC=d
R=o
n:S=aB-1
bs=base.B2i32(base.I32_extend8_s(S)<=0)
if base.I32_extend8_s(S)<=0{goto o
}
T=S
p:aD=R+86400000
aE=aA-bs
bt=base.I32_rem_s(base.I32_extend8_s(aC)+5,int32(7))
aF=bt+1
if uint32(R)<4208567296{aA=aE
aB=T
aC=aF
R=aD
goto n
}
B=aE
e=T
i=aF
r=aD
g:aG=base.I32_extend8_s(B)
if aG<w{s= -1
goto e
}
aH=1
if w<aG{s=aH
goto e
}
if am<b{goto q
}
f=b
r:switch bk-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:j=0
}
c:aM=base.I32_extend8_s(e)
if aM<j{goto w
}
if j<aM{s=aH
goto e
}
if r<an{s= -1
goto e
}
s=base.B2i32(an<r)
e:aN=s
x:U=base.B2i32(0<=aN)
if aj!=U{goto y
}
ag=v
z:if U&base.B2i32(w<=x)&ag|aj&(U|ag)==0{q=n
goto a
}
bO= *_i32(a,uint32(l0)+112)
q=bO+n
goto a
k:H=al
goto l
m:ao=86400000
ap=l6+H-ao
bl=base.I32_div_u_s(ap,ao)
if bl&1==0{goto A
}
J=l3
K=c
L=d
N=o
B:if uint32(ap)<86400000{B=J
e=K
i=L
r=N
goto g
}
as=J
z=K
at=L
O=N
C:P=1
au=2
bo=base.B2i32(b<base.I32_extend8_s(z+P))
if b<base.I32_extend8_s(z+P){goto D
}
A=z+au
E:bp=base.B2i32(b<base.I32_extend8_s(A))
if b<base.I32_extend8_s(A){goto F
}
Q=A
G:av=as+bo+bp
aw=O-172800000
ax=7
bq=base.I32_rem_s(base.I32_extend8_s(at),ax)
ay=1
br=base.I32_rem_s(base.I32_extend8_s(bq+ay),ax)
az=br+ay
if 259199999<O{as=av
z=Q
at=az
O=aw
goto C
}
B=av
e=Q
i=az
r=aw
goto g
A:aq=1
I=c+aq
bm=base.B2i32(b<base.I32_extend8_s(I))
if b<base.I32_extend8_s(I){goto H
}
ar=I
I:bn=base.I32_rem_s(d,int32(7))
J=l3+bm
K=ar
L=bn+1
N=o-86400000
goto B
H:ar=aq
goto I
D:A=au
goto E
F:Q=P
goto G
o:T=ak
goto p
q:f=am
goto r
v:bx=base.I32_rem_s(base.I32_extend8_s(i)+(f-y)-base.I32_extend8_s(e)+49,int32(7))
j=f-bx
goto c
u:bw=base.I32_rem_s(base.I32_extend8_s(e)+(y-(f+base.I32_extend8_s(i)))+49,int32(7))
j=bw+f
goto c
t:aI=f*7
if 0<f{goto J
}
aK=7
aL=b+aK
bv=base.I32_rem_s(aL+base.I32_extend8_s(i)-(y+base.I32_extend8_s(e)),aK)
j=aL+aI-bv
goto c
s:j=f
goto c
J:aJ=7
bu=base.I32_rem_s(base.I32_extend8_s(e)+(y+base.I32_extend8_s(i^-1))+aJ,aJ)
j=aI+bu-6
goto c
w:aN= -1
goto x
y:by= *_i32(a,uint32(l0)+80)
switch by{case 0:goto K
default:C=v
case 2:goto L
}
i:bA= *_i32(a,uint32(l0)+108)
D=int32(*_i8(a,uint32(l0)+86))
aO=int32(*_i8(a,uint32(l0)+85))
aP= *_i32(a,uint32(l0)+88)
p=l6+C
if 86400000<=p{goto M
}
if 0<=p{G=l3
g=c
k=d
t=p
goto h
}
a2=l3
a3=c
a4=d
ad=p
N:ae=a3-1
bI=base.B2i32(base.I32_extend8_s(ae)<=0)
if base.I32_extend8_s(ae)<=0{goto O
}
af=ae
P:a5=ad+86400000
a6=a2-bI
bJ=base.I32_rem_s(base.I32_extend8_s(a4)+5,int32(7))
a7=bJ+1
if uint32(ad)<4208567296{a2=a6
a3=af
a4=a7
ad=a5
goto N
}
G=a6
g=af
k=a7
t=a5
h:a8=base.I32_extend8_s(G)
if a8<x{u= -1
goto f
}
a9=1
if x<a8{u=a9
goto f
}
if aO<b{goto Q
}
h=b
R:switch bA-1{case 0:goto S
case 1:goto T
case 2:goto U
case 3:goto V
default:l=0
}
d:be=base.I32_extend8_s(g)
if be<l{goto W
}
if l<be{u=a9
goto f
}
if t<aP{u= -1
goto f
}
u=base.B2i32(aP<t)
f:bf=u
X:ag=int32(uint32(bf)>>31)
goto z
L:C=al
goto i
K:bz= *_i32(a,uint32(l0)+112)
C=bz
goto i
M:aQ=86400000
aR=l6+C-aQ
bB=base.I32_div_u_s(aR,aQ)
if bB&1==0{goto Y
}
W=l3
X=c
Y=d
Z=p
Z:if uint32(aR)<86400000{G=W
g=X
k=Y
t=Z
goto h
}
aU=W
E=X
aV=Y
aa=Z
aa:ab=1
aW=2
bE=base.B2i32(b<base.I32_extend8_s(E+ab))
if b<base.I32_extend8_s(E+ab){goto ab
}
F=E+aW
ac:bF=base.B2i32(b<base.I32_extend8_s(F))
if b<base.I32_extend8_s(F){goto ad
}
ac=F
ae:aX=aU+bE+bF
aY=aa-172800000
aZ=7
bG=base.I32_rem_s(base.I32_extend8_s(aV),aZ)
a0=1
bH=base.I32_rem_s(base.I32_extend8_s(bG+a0),aZ)
a1=bH+a0
if 259199999<aa{aU=aX
E=ac
aV=a1
aa=aY
goto aa
}
G=aX
g=ac
k=a1
t=aY
goto h
Y:aS=1
V=c+aS
bC=base.B2i32(b<base.I32_extend8_s(V))
if b<base.I32_extend8_s(V){goto af
}
aT=V
ag:bD=base.I32_rem_s(d,int32(7))
W=l3+bC
X=aT
Y=bD+1
Z=p-86400000
goto Z
af:aT=aS
goto ag
ab:F=aW
goto ac
ad:ac=ab
goto ae
O:af=ak
goto P
Q:h=aO
goto R
V:bN=base.I32_rem_s(base.I32_extend8_s(k)+(h-D)-base.I32_extend8_s(g)+49,int32(7))
l=h-bN
goto d
U:bM=base.I32_rem_s(base.I32_extend8_s(g)+(D-(h+base.I32_extend8_s(k)))+49,int32(7))
l=bM+h
goto d
T:ba=h*7
if 0<h{goto ah
}
bc=7
bd=b+bc
bL=base.I32_rem_s(bd+base.I32_extend8_s(k)-(D+base.I32_extend8_s(g)),bc)
l=bd+ba-bL
goto d
S:l=h
goto d
ah:bb=7
bK=base.I32_rem_s(base.I32_extend8_s(g)+(D+base.I32_extend8_s(k^-1))+bb,bb)
l=ba+bK-6
goto d
W:bf= -1
goto X
}
func Fn33528(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,d,r,s,t,e,u,f,h,v,c,w,x int32
var y,z,A,B,C,D,E,i,F,G,H,g,I,J,j,K int32
var k,L,N,O,l,P,Q,R,S,n,T,U int32
var V,W int64
var X float64
_=T
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-80
m.G0=b
*_i32(a,uint32(b)+60)=0
d=Fn34402(m,b+24,l0+284)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s)+92)
e=m.T0[t].(func(*base.Module,int32)int32)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=b+72
h=8684522
*_i32(a,uint32(f))=h
v=Fn37997(m,h)
a=m.M
*_i32(a,uint32(f)+4)=v
c=b- -64
*_i32(a,uint32(c))=e
if e==0{goto d
}
w=Fn37997(m,e)
a=m.M
*_i32(a,uint32(c)+4)=w
e:V= *_i64(a,uint32(f))
*_i64(a,uint32(b)+16)=V
W= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=W
Fn34422(m,d,b+16,b+8,b+60)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn33445(m,d,b+60)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+60)
if 0<A{goto f
}
Fn31860(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i= *_i32(a,uint32(l0)+320)
if i!=0{goto g
}
h: *_i32(a,uint32(l0)+320)=y
g= *_i32(a,uint32(l0)+76)
if g==0{goto b
}
I= *_i32(a,uint32(g))
J= *_i32(a,uint32(I)+208)
j=m.T0[J].(func(*base.Module,int32)int32)(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_u8(a,uint32(l0)+352)=uint8(j)
if j!=0{goto i
}
*_i64(a,uint32(l0)+328)=4503599627370496
n= -1
j: *_i32(a,uint32(l0)+340)=n
b:T=Fn34397(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(c)+4)=0
goto e
f:B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(B)+4)
m.T0[C].(func(*base.Module,int32))(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:F=Fn33454(m,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn33742(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
i:k= *_i32(a,uint32(l0)+76)
L= *_i32(a,uint32(k))
N= *_i32(a,uint32(L)+212)
X=m.T0[N].(func(*base.Module,int32)float64)(m,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_f64(a,uint32(l0)+328)=X
l= *_i32(a,uint32(l0)+76)
P= *_i32(a,uint32(l))
Q= *_i32(a,uint32(P)+216)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
n=R
goto j
}
func Fn34378(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,p,g,h,q,i,j,r,s,t,u,v,w,x,y int32
var z,A,d,B,C,D,E,F,k,l,n,e,G,H,I,J int32
var K,L,N,O,P,Q,R,S,o,T,U,V,W,X,Y,Z int32
var c int32
_,_,_,_,_=u,L,P,U,W
f=m.G0
b=f+ -64
m.G0=b
p=Fn37990(m,8476035,l1)
a=m.M
if p!=0{goto h
}
i:j=Fn35512(m,b,l1,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35529(m,l2,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=s
c:m.G0=b- -64
return c
j:w= *_i32(a,uint32(l0)+592)
if w!=513{goto d
}
Fn34369(m,l0+44,8468716,0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(l2)+4))
if y&1!=0{goto d
}
z=Fn34373(m,l0,0,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
goto c
h:g=95
h=Fn37989(m,l1,g)
a=m.M
q=int32(*_u8(a,uint32(h)))
if q==g{goto k
}
i=0
l:if i==0{goto j
}
goto i
k:i=h
goto l
a:return 0
d:d=l0+44
Fn34369(m,d,8596734,0,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l2)+4))
if C&1==0{goto b
}
Fn34413(m,b,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+4))
switch E{case 0:n=9844351
goto e
case 1:goto m
case 2:goto n
default:}
base.Wasm_trap_unreachable()
for{}
b:Y=Fn34373(m,l0,0,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto c
f:G= *_i32(a,uint32(l0)+592)
if G!=513{goto g
}
Fn34369(m,d,8468716,0,e,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(l2)+4))
if I&1!=0{goto g
}
J=Fn34373(m,l0,0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn34397(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=J
goto c
e:e=n
goto f
m:n=f+ -45
goto e
n:F= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(F)+4)
if k!=0{goto o
}
l=9844351
p:e=l
goto f
o:l=k
goto p
g:Fn34369(m,d,8596734,0,e,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn34397(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(l2)+4))
if R&1==0{goto b
}
S= *_i32(a,uint32(l0)+596)
if S!=768{goto b
}
o=Fn35512(m,b,l1,-1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn35515(m,l2,o,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn35521(m,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn34483(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,A,B,k,C,l,D,n,g,E,h,o,p,F,q,G int32
var H,r,I,i,J,j,K,s,L,t,f,u,d,N,e,O int32
var v,P,Q,w,R,S,x,T,U,y,V,W,z,b int32
c=0
if l0==l1{goto b
}
A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l1)+4)
if A!=B{b=c
goto a
}
k=int32(*_u16(a,uint32(l0)+12))
if k&1!=0{goto c
}
l=int32(*_u16(a,uint32(l1)+12))
if l&1!=0{b=c
goto a
}
D= *_i32(a,uint32(l0)+16)
n=base.I32_extend16_s(k)
if n<0{goto d
}
g=n>>5
e:E= *_i32(a,uint32(l1)+16)
h=base.I32_extend16_s(l)
if h<0{goto f
}
o=h>>5
g:if g!=o{b=c
goto a
}
p=l0+8
F= *_i32(a,uint32(l1)+24)
if h&2!=0{goto h
}
q=F
i:G= *_i32(a,uint32(p)+16)
H=int32(*_u16(a,uint32(p)+4))
if H&2!=0{goto j
}
r=G
k:I=Fn37983(m,r,q,g<<1)
a=m.M
if base.B2i32(I==0)==0{b=c
goto a
}
l:i= *_i32(a,uint32(l0)+80)
J= *_i32(a,uint32(l1)+80)
if i!=J{b=c
goto a
}
j=1
if i<=0{b=j
goto a
}
K= *_i32(a,uint32(l0)+72)
s= *_i32(a,uint32(K))
L= *_i32(a,uint32(l1)+72)
t= *_i32(a,uint32(L))
if s==t{b=j
goto a
}
f=0
u=i
m:d=f+s
N= *_i32(a,uint32(d))
e=f+t
O= *_i32(a,uint32(e))
if N!=O{goto n
}
v=4
P= *_i32(a,uint32(d+v))
Q= *_i32(a,uint32(e+v))
if P!=Q{goto o
}
w=8
R=int32(*_u16(a,uint32(d+w)))
S=int32(*_u16(a,uint32(e+w)))
if R!=S{goto p
}
x=10
T=int32(*_u16(a,uint32(d+x)))
U=int32(*_u16(a,uint32(e+x)))
if T!=U{goto q
}
y=12
V= *_i32(a,uint32(d+y))
W= *_i32(a,uint32(e+y))
if V!=W{goto r
}
z=u-1
if z!=0{f=f+16
u=z
goto m
}
b=j
a:return b
b:return 1
c:C=int32(*_u16(a,uint32(l1)+12))
if C&1!=0{goto l
}
b=c
goto a
d:g=D
goto e
f:o=E
goto g
h:q=l1+14
goto i
j:r=l0+14
goto k
n:return 0
o:return 0
p:return 0
q:return 0
r:return 0
}
func Fn35218(m*base.Module)int32{a:=m.M
var b,x,c,d,y,e,f,z,g,h,A,i,j,B,k,l int32
var C,n,o,D,p,q,E,r,s,F,t,u,G,v,w,H int32
b= *(*int32)(unsafe.Add(a,_consts[175]))
if b!=0{goto c
}
d:c=0
*(*int32)(unsafe.Add(a,_consts[176]))=c
d= *(*int32)(unsafe.Add(a,_consts[177]))
if d==c{goto a
}
Fn35230(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=0
*(*int32)(unsafe.Add(a,_consts[177]))=e
f= *(*int32)(unsafe.Add(a,_consts[179]))
if f==e{goto a
}
Fn35230(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
g=0
*(*int32)(unsafe.Add(a,_consts[179]))=g
h= *(*int32)(unsafe.Add(a,_consts[180]))
if h==g{goto a
}
Fn35230(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
i=0
*(*int32)(unsafe.Add(a,_consts[180]))=i
j= *(*int32)(unsafe.Add(a,_consts[181]))
if j==i{goto a
}
Fn35230(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
k=0
*(*int32)(unsafe.Add(a,_consts[181]))=k
l= *(*int32)(unsafe.Add(a,_consts[182]))
if l==k{goto a
}
Fn35230(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
n=0
*(*int32)(unsafe.Add(a,_consts[182]))=n
o= *(*int32)(unsafe.Add(a,_consts[183]))
if o==n{goto a
}
Fn35230(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
p=0
*(*int32)(unsafe.Add(a,_consts[183]))=p
q= *(*int32)(unsafe.Add(a,_consts[184]))
if q==p{goto a
}
Fn35230(m,q)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
r=0
*(*int32)(unsafe.Add(a,_consts[184]))=r
s= *(*int32)(unsafe.Add(a,_consts[185]))
if s==r{goto a
}
Fn35230(m,s)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
t=0
*(*int32)(unsafe.Add(a,_consts[185]))=t
u= *(*int32)(unsafe.Add(a,_consts[186]))
if u==t{goto a
}
Fn35230(m,u)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
v=0
*(*int32)(unsafe.Add(a,_consts[186]))=v
w= *(*int32)(unsafe.Add(a,_consts[187]))
if w==v{goto a
}
Fn35230(m,w)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[187]))=0
a: *(*int32)(unsafe.Add(a,_consts[178]))=0
return 1
c:Fn35245(m,b)
a=m.M
x=m.ExcPending
if x==0{*(*int32)(unsafe.Add(a,_consts[175]))=0
goto d
}
b:return 0
}
func Fn35251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,b,z,A,B,r,h,s,i,f,c,j,k,l int32
var g,C,t,D,E,F,n,d,e,u,G,o,v,p,q,H int32
var I int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+20)=l1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=l1
A=m.T0[z].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
r= *_i32(a,uint32(l0))
h=A&2147483647
s= *_i32(a,uint32(l0)+28)
i=base.I32_rem_s(h^67108864,s)
f=i
c= -1
j=s
k=0
e:l=r+f*12
g= *_i32(a,uint32(l))
if h==g{goto f
}
if 0<=g{d=c
e=j
goto b
}
if c<0{goto g
}
n=c
h:if g== -2147483647{p=n
goto c
}
d=n
e=j
b:if k==0{goto i
}
o=k
j:v=base.I32_rem_s(f+o,e)
if v!=i{f=v
c=d
j=e
k=o
goto e
}
if 0<=d{p=d
goto c
}
if g!= -2147483647{goto k
}
p=i
c:q=r+p*12
l:H= *_i32(a,uint32(q))
*_u8(a,uint32(l2))=uint8(base.B2i32(0<=H))
I= *_i32(a,uint32(q)+4)
m.G0=b+32
return I
d:base.Wasm_trap_unreachable()
for{}
a:return 0
k:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+28)=l1
C= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+24)=t
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,b+12,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{q=l
goto l
}
F= *_i32(a,uint32(l0)+28)
d=c
e=F
goto b
g:n=f
goto h
i:u=1
G=base.I32_rem_s(h,e-u)
o=G+u
goto j
}
func Fn36276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,A,b,f,g,k,e,l,h,n,d,o,B,p,C,D int32
var q,E,i,r,s,F,t,G,H,u,I,v,w,J,x,y int32
var z,c int32
j=0
A=m.G0
b=A-16
m.G0=b
if uint32(l2)<=uint32(l1){c=j
goto a
}
f=l0&1
g=l1
k=j
f:e=g<<2
l= *_i32(a,uint32(e)+uint32(_consts[188]))
*_i32(a,uint32(b)+12)=l
if f==0{goto c
}
if uint32(l)<=127{goto c
}
c=k
a:m.G0=b+16
return c
g:c=y
goto a
c:h= *_i32(a,uint32(e)+uint32(_consts[189]))
if 0<h{goto h
}
x=h
i:y=0
z=g+x+2
if z<l2{g=z
k=y
goto f
}
goto g
h:n=e+27934120
d=0
j:o= *_i32(a,uint32(n+d<<2))
*_i32(a,uint32(b)+8)=o
if base.B2i32(127<uint32(o))&f!=0{goto d
}
B= *_i32(a,uint32(b)+12)
p=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,B,b+8,1,l4)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if p!=0{c=p
goto a
}
D= *_i32(a,uint32(b)+8)
q=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,D,b+12,1,l4)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if q!=0{c=q
goto a
}
if d==0{goto d
}
i=n
r=d
k:s= *_i32(a,uint32(i))
*_i32(a,uint32(b)+4)=s
if base.B2i32(127<uint32(s))&f==0{goto l
}
e:v=r-1
if v!=0{i=i+4
r=v
goto k
}
d:w=d+1
if w!=h{d=w
goto j
}
J= *_i32(a,uint32(e)+uint32(_consts[189]))
x=J
goto i
b:return 0
l:F= *_i32(a,uint32(b)+8)
t=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,F,b+4,1,l4)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if t!=0{c=t
goto a
}
H= *_i32(a,uint32(b)+4)
u=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,H,b+8,1,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if u!=0{c=u
goto a
}
goto e
goto e
}
func Fn36442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64,l7 int64,l8 int64,l9 int32)int32{a:=m.M
var k,b,f,l,n,o,p,q,r,g,s,e,h,t,u,v int32
var c,w,x,i,y,z,A,B,C,D,E,j,F,G,d int32
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+28)=l4
f=Fn36487(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
switch f{case 0,15,21,22,23,24,25,32,42:goto d
default:d=f
}
b:m.G0=b+32
return d
d:n= *_i32(a,uint32(l1)+28)
if n!=0{goto e
}
q=Fn36506(m,l1,b+28,b+24,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
switch q{case 0,15,21,22,23,24,25,32,42:goto f
default:}
if l1==0{goto g
}
g= *_i32(a,uint32(l1)+540)
if g==0{goto h
}
s= *_i32(a,uint32(g)+20)
e=s
c:d=e
goto b
a:return 0
e:o=Fn36456(m,l1,28,9386069,9066733,49)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
goto b
f:if l9!=0{goto i
}
h=b+16
j:t=Fn36478(m,l1,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l1==0{goto k
}
v= *_i32(a,uint32(l1)+40)
c=v+t*16800
l:w= *_i32(a,uint32(c)+128)
x=int32(*_u16(a,uint32(w)+1))
i=x&32
y=int32(*_u8(a,uint32(l1)+1))
if y&2!=0{goto m
}
D=Fn36456(m,l1,38,9385687,8787909,81)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=D
n: *_i32(a,uint32(b)+12)=j
Fn36441(m,c,base.B2i32(i!=0),b+12,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+12)
d=G
goto b
g:e=38
goto c
h:e=0
goto c
i:h=l9
goto j
k:c=0
goto l
m:z= *_i32(a,uint32(b)+28)
A= *_i32(a,uint32(b)+24)
B=Fn36440(m,c,l0,z,A,l6,l7,base.I32_wrap_i64(l8),base.B2i32(i!=0))
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
goto n
}
func Fn36515(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,n,e,o,p,q,r,s,f,t,d,u int32
var v,w,x,y,z,A,g,B,C,D,E,F,h,c int32
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+12)=l1
if l1==0{goto c
}
if l2!=0{goto c
}
j=Fn36456(m,l0,38,9400908,9434273,62)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
b:m.G0=b+16
return c
c:if l1!=0{goto d
}
if l2==0{goto d
}
l=Fn36456(m,l0,38,9368666,9605686,81)
a=m.M
n=m.ExcPending
if n==0{c=l
goto b
}
a:return 0
d:if l1==0{goto e
}
if l2==0{goto e
}
e=int32(*_u16(a,uint32(l0)+1))
o=e|2048
*_u16(a,uint32(l0)+1)=uint16(o)
p=Fn36506(m,l0,b+12,b+8,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u16(a,uint32(l0)+1))
s=r&63487|e&2048
*_u16(a,uint32(l0)+1)=uint16(s)
switch p{case 0,15,21,22,23,24,25,32,42:goto g
default:}
if l0==0{goto h
}
f= *_i32(a,uint32(l0)+540)
if f==0{goto i
}
t= *_i32(a,uint32(f)+20)
d=t
f:c=d
goto b
e:E= *_i32(a,uint32(l0)+544)
Fn36436(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
*_i32(a,uint32(l0)+544)=h
c=h
goto b
g:u= *_i32(a,uint32(b)+8)
if 128<=uint32(u){goto j
}
x= *_i32(a,uint32(l0)+544)
Fn36436(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b)+8)
g=Fn36435(m,l0,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+544)=g
if g!=0{c=0
goto b
}
C=Fn36462(m,l0,17,9368347)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=C
goto b
h:d=38
goto f
i:d=0
goto f
j:v=Fn36462(m,l0,39,9422405)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
}
func Fn36517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,g,h,d,i,j,k,l,n,o,p,q,r,e,s int32
var t,u,v,w,f,x int32
_=n
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(g))=43
if l1==0{goto c
}
j=Fn37990(m,l1,9027713)
a=m.M
if j==0{goto d
}
p=Fn37990(m,l1,8644740)
a=m.M
if p!=0{goto e
}
switch l2-270{case 0:goto f
case 1:goto g
default:}
h:w= *_i32(a,uint32(l0)+24)
if l3!=0{goto i
}
f=9718121
j: *_i32(a,uint32(b)+16)=f
Fn36460(m,w,9372265,9521289,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b- -64
return
c:h= *_i32(a,uint32(l0)+24)
if l3!=0{goto k
}
d=9718121
l: *_i32(a,uint32(b))=d
Fn36460(m,h,9422271,9521247,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
k:d=l3
goto l
a:return
d:k= *_i32(a,uint32(l0)+24)
l=Fn37997(m,l1)
a=m.M
n=Fn36456(m,k,17,9372515,l1,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b)+52)=l3
*_i32(a,uint32(b)+48)=l1
Fn36460(m,q,9386345,9534790,c+-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
g:u= *_i32(a,uint32(l0)+24)
Fn36460(m,u,9393437,9475813,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:e= *_i32(a,uint32(l0)+12)
if e==0{goto h
}
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+32)=e
Fn36460(m,s,9406423,8624681,c+-32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
i:f=l3
goto j
}
func Fn36594(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,d,s,t,u,v,e,f,w,g,x,h,b int32
var i,y,j,c,k,z,l,A,n,B,C,D,E int32
_,_=s,x
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
r=int32(*_u8(a,uint32(l0)+867))
if r!=1{goto b
}
d= *_i32(a,uint32(l0)+872)
if d!=0{goto d
}
e:f= *_i32(a,uint32(l0)+876)
if f==0{goto b
}
Fn20024(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+876)=0
b:g= *_i32(a,uint32(l0)+332)
if g!= -1{goto f
}
g: *_i32(a,uint32(l0)+332)= -1
if l1!=0{goto h
}
i: *_i32(a,uint32(l0)+820)=0
h= *_i32(a,uint32(l0)+320)
if h!=0{goto j
}
k: *_i64(a,uint32(l0)+320)=0
j= *_i32(a,uint32(l0)+328)
if j!=0{goto l
}
m: *_i32(a,uint32(l0)+328)=0
l= *_i32(a,uint32(l0)+668)
if l!=0{goto n
}
o: *_i32(a,uint32(l0)+672)= -1
*_i32(a,uint32(l0)+664)=0
n= *_i32(a,uint32(l0)+856)
if n!=0{goto p
}
q:E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
d:s=Fn16462(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+872)
Fn16430(m,u)
a=m.M
v=m.ExcPending
if v==0{e=0
*_u16(a,uint32(l0)+867)=uint16(e)
*_i32(a,uint32(l0)+872)=e
goto e
}
a:return
f:x=Fn14042(m,g)
a=m.M
goto g
h: *_i32(a,uint32(l0)+808)=0
*_i64(a,uint32(l0)+800)=0
goto i
j:b=h
r:i= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(b)+4)
Fn38023(m,y)
a=m.M
Fn38023(m,b)
a=m.M
if i!=0{b=i
goto r
}
goto k
l:c=j
s:k= *_i32(a,uint32(c)+8)
z= *_i32(a,uint32(c)+4)
Fn38023(m,z)
a=m.M
Fn38023(m,c)
a=m.M
if k!=0{c=k
goto s
}
goto m
n:m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+668)=0
goto o
p:B= *_i32(a,uint32(l0)+852)
C= *_i32(a,uint32(B)+12)
m.T0[C].(func(*base.Module,int32))(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+856)=0
goto q
}
func Fn36712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var u,b,j,g,v,w,x,h,k,l,y,n,i,z,d,A int32
var B,e,f,C,o,D,E,F,c int32
var p,q,r,s,G,H,t,I int64
_=A
u=m.G0
b=u-288
m.G0=b
if l0==0{goto e
}
j= *_i32(a,uint32(l0)+672)
if j!= -1{h=j
goto c
}
g= *_i32(a,uint32(l0)+332)
if g== -1{goto f
}
if l1==0{h=g
goto c
}
w=Fn36730(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{h=g
goto c
}
c=1
a:m.G0=b+288
return c
e:c= -1
goto a
c:if l1!=0{goto g
}
k=4098
h:if l2!=0{goto i
}
l=4097
j:p=l3+1
k:if l1|l2==0{goto l
}
y=0
*_u16(a,uint32(b)+286)=uint16(y)
*_i32(a,uint32(b)+280)=h
*_u16(a,uint32(b)+284)=uint16(l)
if uint64(p)<=1{goto m
}
n=16
i=b+n
z=m.G0
d=z-n
m.G0=d
if i!=0{goto n
}
o:m.G0=d+16
G= *_i64(a,uint32(b)+24)
H= *_i64(a,uint32(b)+16)
t=G+H*1000000
if l3<=t{e=0
goto d
}
I=base.I64_div_s(l3-t,int64(1000))
e=base.I32_wrap_i64(I)
d:f=Fn14047(m,b+280,1,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[190]))
if base.B2i32(f<0)&base.B2i32(o==27)!=0{goto k
}
if 0<=f{c=f
goto a
}
D=Fn36871(m,o,b+16,256)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=8519769
Fn36713(m,l0,8629685,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c=f
goto a
f:Fn36713(m,l0,8512324,0)
a=m.M
v=m.ExcPending
if v==0{c= -1
goto a
}
b:return 0
g:k=4099
goto h
i:l=k
goto j
l:c=0
goto a
m:if base.I32_wrap_i64(p)-1!=0{e= -1
goto d
}
e=0
goto d
n: *_i64(a,uint32(d)+8)=0
A=Fn37745(m,0,1000,d+8)
a=m.M
q= *_i64(a,uint32(d)+8)
r=1000000000
s=base.I64_div_u_s(q,r)
*_i64(a,uint32(i))=s
B=base.I32_div_u_s(base.I32_wrap_i64(q-s*r),int32(1000))
*_i64(a,uint32(i)+8)=base.I64_extend_i32_u(B)
goto o
}
func Fn37239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,w,x,d,y,e,l,z,f,g,n,h,i,A,b,B int32
var o,C,D,p,q,E,r,F,G,H,I,j,s,t,u,k int32
var c,J int32
_=H
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
if l1==0{goto a
}
if l2==0{goto a
}
if l3<=0{goto a
}
d= *_i32(a,uint32(l1)+40)
y= *_i32(a,uint32(l0)+180)
if d==y{goto e
}
H=Fn15430(m,l1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
j= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+180)=j
if j==0{goto f
}
s=Fn37997(m,j)
a=m.M
t=0
if t<s{goto g
}
u=t
h:k=u
i: *_i32(a,uint32(l0)+188)=k
*_i32(a,uint32(l0)+184)=k
a:c=l1
c:J=m.G0
m.G0=J+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:e= *_i32(a,uint32(l0)+188)
if uint32(e^2147483647)<=uint32(l3){goto j
}
f= *_i32(a,uint32(l0)+184)
g=l3+e
if f<=g{goto k
}
p=e
q=d
l:if l3!=0{goto m
}
n:E= *_i32(a,uint32(l0)+188)
r=E+l3
*_i32(a,uint32(l0)+188)=r
F= *_i32(a,uint32(l1)+40)
G=0
*_u8(a,uint32(F+r))=uint8(G)
c=l1
goto c
j:l=0
Fn37099(m,l0,l,l1,9767878,l)
a=m.M
z=m.ExcPending
if z==0{c=0
goto c
}
b:return 0
k:n=99
if g<=n{goto o
}
h=g
p:if uint32(f^2147483647)<=uint32(h){goto q
}
i=h+f+1
r:A= *(*int32)(unsafe.Add(a,_consts[191]))
b=m.T0[A].(func(*base.Module,int32,int32)int32)(m,d,i)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if b==0{goto s
}
*_i32(a,uint32(l0)+180)=b
*_i32(a,uint32(l0)+184)=i
*_i32(a,uint32(l1)+40)=b
D= *_i32(a,uint32(l0)+188)
p=D
q=b
goto l
o:h=n
goto p
q:i=2147483647
goto r
s:o=0
Fn37099(m,l0,o,l1,9767878,o)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=0
goto c
m:base.MemoryCopy(m,p+q,l2,l3)
goto n
f:k=0
goto i
g:u=s
goto h
}
func Fn37421(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var P,d,k,v,l,n,c,w,Q,x,y,z,R,A,S,T int32
var U,V,W,X,o,Y,Z,B,C,D,E,F,G,H,aa,p int32
var q,I,r,s,ab,h,j,ac,J,ad,ae,t,K,b,f,af int32
var ag,u,e,L,ah,N,i,O int32
var ai,g,aj int64
P=m.G0
d=P-16
m.G0=d
*_i64(a,uint32(d)+8)=l2
k=d+4
v=l0+8
l=m.G0
n=l+ -64
m.G0=n
*_i64(a,uint32(n)+56)=l2
c=Fn37817(m,l+-8,l+-56)
a=m.M
if c==0{goto g
}
x= *_i32(a,uint32(c)+20)
if x<=79{goto h
}
z=x
i:R= *_i32(a,uint32(c)+4)
A=5
S= *_i32(a,uint32(c)+8)
T= *_i32(a,uint32(c))
U=R<<(uint(A)%32)+S<<11+int32(uint32(T)>>1)
*_u16(a,uint32(k))=uint16(U)
V= *_i32(a,uint32(c)+12)
W= *_i32(a,uint32(c)+16)
X=V+(z<<9+W<<(uint(A)%32))+24608
*_u16(a,uint32(k)+2)=uint16(X)
o=0
c:m.G0=n- -64
if o<0{goto j
}
Y=int32(*_u16(a,uint32(d)+4))
Z=int32(*_u16(a,uint32(d)+6))
B=d+8
C=18
ai= *_i64(a,uint32(l0)+48)
if uint64(ai)<=uint64(l1){p=C
goto d
}
D=base.I32_wrap_i64(l1)
E= *_i32(a,uint32(l0)+64)
F= *_i32(a,uint32(E+D<<4)+4)
if F!=0{q=F
goto e
}
G=E+D<<4
H= *_i32(a,uint32(G))
if H==0{p=C
goto d
}
aa=int32(*_u8(a,uint32(G)+12))
if aa&1==0{q=H
goto e
}
p=23
d:Fn37398(m,l0+8,p,0)
a=m.M
q=0
e:if q!=0{goto k
}
N= -1
l:i=N
a:O=i
m:m.G0=d+16
return O
g: *_i32(a,uint32(k))=2162688
w= -1
if v==0{o=w
goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[190]))
Fn37398(m,v,18,Q)
a=m.M
o=w
goto c
h:y=80
*_i32(a,uint32(c)+20)=y
z=y
goto i
j:O= -1
goto m
k:I= *_i32(a,uint32(l0)+24)
if I&2!=0{goto n
}
if I&8!=0{goto o
}
ab= *_i32(a,uint32(l0)+64)
h=ab+base.I32_wrap_i64(l1)<<4
j= *_i32(a,uint32(h))
if j==0{goto b
}
ac=int32(*_u16(a,uint32(j)+84))
if ac!=1{goto b
}
J= *_i32(a,uint32(h)+4)
if J!=0{goto p
}
q:ae= *_i32(a,uint32(h)+8)
if ae!=0{goto b
}
t=l0+8
if t!=0{goto r
}
s:i= -1
goto a
n:r=l0+8
if r!=0{goto t
}
u:i= -1
goto a
t: *_i32(a,uint32(r)+4)=0
*_i32(a,uint32(r))=25
goto u
o:s=l0+8
if s!=0{goto v
}
w:i= -1
goto a
v: *_i32(a,uint32(s)+4)=0
*_i32(a,uint32(s))=34
goto w
b:K= *_i32(a,uint32(h)+4)
if K!=0{e=K
goto f
}
b=Fn38022(m,104)
a=m.M
if b!=0{goto x
}
y: *_i32(a,uint32(h)+4)=b
if b!=0{e=b
goto f
}
u=l0+8
if u!=0{goto z
}
A:i= -1
goto a
p:ad=int32(*_u8(a,uint32(J)))
if ad&64!=0{goto b
}
goto q
r: *_i32(a,uint32(t)+4)=0
*_i32(a,uint32(t))=28
goto s
f: *_u16(a,uint32(e)+22)=uint16(Z)
*_u16(a,uint32(e)+20)=uint16(Y)
if B!=0{goto B
}
L=0
C: *_u8(a,uint32(e)+7)=uint8(L)
ah= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ah|32
N=0
goto l
x:if j!=0{goto D
}
g=0
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)= -1
f=0
*_u16(a,uint32(b)+12)=uint16(f)
*_i32(a,uint32(b)+8)=656191
af=1
*_u16(a,uint32(b)+6)=uint16(af)
*_u8(a,uint32(b)+4)=uint8(f)
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+56)=g
*_u16(a,uint32(b)+64)=uint16(f)
*_i32(a,uint32(b)+88)=f
*_u16(a,uint32(b)+84)=uint16(f)
*_i32(a,uint32(b)+80)=f
*_i64(a,uint32(b)+72)=g
*_i32(a,uint32(b)+68)= -2118778880
E:ag=1
*_u8(a,uint32(b)+5)=uint8(ag)
*_i32(a,uint32(b))=0
goto y
D:base.MemoryCopy(m,b,j,int32(104))
goto E
z: *_i32(a,uint32(u)+4)=0
*_i32(a,uint32(u))=14
goto A
B:aj= *_i64(a,uint32(B))
*_i64(a,uint32(e)+96)=aj
L=1
goto C
}
func Fn37596(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,i,j,f,k,l,c,a,g,s,n,t,u,b int32
var o,h,p,q,r int64
e=0
i=11
if l0==e{b=i
goto b
}
o= *(*int64)(unsafe.Add(d,uint32(l0)))
if o== -1{b=i
goto b
}
h=o
j=e
f=l0+16
k=e
l=1
c:c=8
p=h-3
if 30<uint64(p){goto d
}
switch base.I32_wrap_i64(p)-1{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
case 6:goto k
case 7:goto l
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:b=c
goto b
case 29:goto m
default:}
a=26772384
a:if l&1==0{b=c
goto b
}
g=j+1
s=int32(*(*uint8)(unsafe.Add(d,uint32(a)+14)))
n=k+s
r= *(*int64)(unsafe.Add(d,uint32(f)))
t=int32(*(*uint8)(unsafe.Add(d,uint32(a)+12)))
if r!= -1{h=r
j=g
f=f+16
k=n
l=t
goto c
}
if 4<uint32(g){b=c
goto b
}
u=int32(*(*uint8)(unsafe.Add(d,uint32(a)+13)))
if u&1==0{b=c
goto b
}
if 3<uint32(n){b=c
goto b
}
*(*int32)(unsafe.Add(d,uint32(l1)))=g
b=0
b:return b
d:q=h-4611686018427387905
if 1<uint64(q){b=c
goto b
}
if base.I32_wrap_i64(q)-1!=0{a=26772208
goto a
}
a=26772224
goto a
m:a=26772240
goto a
e:a=26772256
goto a
f:a=26772272
goto a
g:a=26772288
goto a
h:a=26772304
goto a
i:a=26772320
goto a
k:a=26772336
goto a
j:a=26772352
goto a
l:a=26772368
goto a
}
func Fn37653(m*base.Module,l0 int32)int32{a:=m.M
var I,c,J,k,l,n,o,f,g,p,q,r,h,s,t,i int32
var u,K,L,v,w,x,N,O,y,z,A,P,Q,B,C,D int32
var R,S,T,d,b int32
var e,E,F,j,G,H,U,V,W,X,Y int64
I=m.G0
c=I-16
m.G0=c
J= *_i32(a,uint32(l0))
if 1<uint32(J){goto d
}
e= *_i64(a,uint32(l0)+16)
if e== -1{goto e
}
k=11
l=0
if 0<=e{goto f
}
f=l
g:if e==0{b=k
goto a
}
if f==0{b=k
goto a
}
g=f+6
h:j= *_i64(a,uint32(l0)+24)
if j!= -1{goto i
}
s=g
j:t=11
i= *_i32(a,uint32(l0)+32)
if i==0{b=t
goto a
}
U= *_i64(a,uint32(i))
if U== -1{b=t
goto a
}
u=Fn37644(m,c+12,i)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if u!=0{b=u
goto a
}
L= *_i32(a,uint32(c)+12)
v=L+s
w= *_i32(a,uint32(l0)+32)
V= *_i64(a,uint32(w)+16)
if V== -1{d=v
goto c
}
x=Fn37644(m,c+12,w+16)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if x!=0{b=x
goto a
}
O= *_i32(a,uint32(c)+12)
y=O+v
z= *_i32(a,uint32(l0)+32)
W= *_i64(a,uint32(z)+32)
if W== -1{d=y
goto c
}
A=Fn37644(m,c+12,z+32)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if A!=0{b=A
goto a
}
Q= *_i32(a,uint32(c)+12)
B=Q+y
C= *_i32(a,uint32(l0)+32)
X= *_i64(a,uint32(C)+48)
if X== -1{d=B
goto c
}
D=Fn37644(m,c+12,C+48)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if D!=0{b=D
goto a
}
S= *_i32(a,uint32(l0)+32)
Y= *_i64(a,uint32(S)+64)
if Y!= -1{b=11
goto a
}
T= *_i32(a,uint32(c)+12)
d=T+B
c: *_i32(a,uint32(l0)+4)=(d+3)& -4
b=0
a:m.G0=c+16
return b
d:b=8
goto a
e:g=6
goto h
f:E=e
n=l
k:o=n+1
F=int64(uint64(E)>>7)
if F!=0{E=F
n=o
goto k
}
f=o
goto g
l:b=11
goto a
i:p=0
if 0<=j{goto m
}
h=p
n:if h==0{goto l
}
s=h+g
goto j
m:G=j
q=p
o:r=q+1
H=int64(uint64(G)>>7)
if H!=0{G=H
q=r
goto o
}
h=r
goto n
b:return 0
}
func Fn37687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var B,C,D,d,E,F,G,H,g,b,n,o,h,p,i,c int32
var e,j,I,J,q,r,s,t,K,L,u,v,k,l,w,f int32
var x,N,y,O,z,A,P int32
B=m.G0
C=m.G4
if B-C<65536{goto a
}
D=m.G0
m.G0=D-32
d= *_i32(a,uint32(l6))
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+20)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,E,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
g= *_i32(a,uint32(l6))
if g!=d{goto c
}
d:P=m.G0
m.G0=P+32
return G
a:base.Wasm_trap_unreachable()
for{}
b:return 0
c:b=l0+53
n=l5+d
o=int32(*_u8(a,uint32(l0)+52))
h= *_i32(a,uint32(l0)+48)
if d+1!=g{goto e
}
w=0
f=o
f:x=n+w
N=int32(*_u8(a,uint32(x)))
y=255
O=int32(*_u8(a,uint32(b+(f+h)&y)))
z=N+O
*_u8(a,uint32(x))=uint8(z)
*_u8(a,uint32(b+f&y))=uint8(z)
A=f-1
g: *_u8(a,uint32(l0)+52)=uint8(A)
goto d
e:p=g-d
i=0
c=o
h:e=255
j=n+i
I=int32(*_u8(a,uint32(j)))
J=int32(*_u8(a,uint32(b+(c+h)&e)))
q=I+J
*_u8(a,uint32(b+c&e))=uint8(q)
*_u8(a,uint32(j))=uint8(q)
r=1
s=c-r
t=j+r
K=int32(*_u8(a,uint32(t)))
L=int32(*_u8(a,uint32(b+(s+h)&e)))
u=K+L
*_u8(a,uint32(b+s&e))=uint8(u)
*_u8(a,uint32(t))=uint8(u)
v=2
k=c-v
l=i+v
if p&-2!=l{i=l
c=k
goto h
}
if p&1==0{A=k
goto g
}
w=l
f=k
goto f
}
func Fn37690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,o,C,i,j,D,p,c,E,b,F,k,G,q,r int32
var e,H,I,s,J,K,L,l int32
var f,h,n,t,u,d,N,g,v,w,O,x,y,z,P,Q int64
var R,S int64
A= *_i32(a,uint32(l0)+16)
if A!=23769{goto e
}
f: *_i32(a,uint32(l0)+16)=23769
o=11
f=0
if l2==0{d=f
goto a
}
C= *_i32(a,uint32(l2))
if 1<uint32(C){d=f
goto a
}
i= *_i32(a,uint32(l2)+4)
if 1016<uint32(i-8){d=f
goto a
}
if i&3!=0{d=f
goto a
}
h= *_i64(a,uint32(l2)+16)
if h< -1{d=f
goto a
}
if h==0{d=f
goto a
}
j= *_i32(a,uint32(l2)+8)
if uint32(j)<16{goto g
}
n=0
h:if h== -1{d=n
goto a
}
if 15<uint32(j){d=n
goto a
}
D=Fn37648(m,j)
a=m.M
t=base.I64_extend_i32_u(D)+(h+base.I64_extend_i32_u(i))
if uint64(t)<=9223372036854775804{goto i
}
u=0
j:d=u
a:if d==0{l=o
goto c
}
N= *_i64(a,uint32(l2)+24)
if N< -1{l=o
goto c
}
p= *_i32(a,uint32(l0))
if p==0{goto k
}
b=p
l:v=0
*_i64(a,uint32(b)+64)=v
*_i64(a,uint32(b)+72)=v
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b))=0
w= *_i64(a,uint32(l2)+16)
if w!= -1{goto m
}
O=int64(*_u32(a,uint32(l2)+4))
k= *_i32(a,uint32(l2)+8)
if uint32(k)<=15{goto n
}
q= -1
o:r=k
x=9223372036854775804-(O+base.I64_extend_i32_u(q))
p: *_i64(a,uint32(b)+80)=x
*_i32(a,uint32(b)+96)=0
y= *_i64(a,uint32(l2)+24)
if y== -1{goto q
}
z=y
r: *_i64(a,uint32(b)+88)=z
e=b+104
switch r-1{case 0:goto s
default:case 3:goto t
case 9:goto u
}
b:H= *_i32(a,uint32(l2))
if H!=0{goto v
}
s=0
w: *_u8(a,uint32(b)+208)=uint8(s)
J= *_i32(a,uint32(l2)+32)
K=Fn37597(m,b+8,l1,J,23752,0)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
l=K
c:return l
e:Fn37545(m,l0,l1)
a=m.M
B=m.ExcPending
if B==0{goto f
}
d:return 0
g:n= -1
goto h
i:u=t
goto j
k:c=Fn37541(m,216,l1)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
if c!=0{*_i32(a,uint32(l0)+24)=23770
*_i32(a,uint32(l0)+20)=23771
*_i32(a,uint32(l0))=c
*_i64(a,uint32(c)+16)= -1
g=0
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+48)=g
b=c
goto l
}
return 5
m:F= *_i32(a,uint32(l2)+8)
r=F
x=w
goto p
n:G=int32(*_u8(a,uint32(k)+uint32(_consts[192])))
q=G
goto o
q:z=9223372036854775807
goto r
u: *_i64(a,uint32(e)+96)=0
P= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(e)+88)=P
Q= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(e)+80)=Q
R= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(e)+72)=R
S= *(*int64)(unsafe.Add(a,_consts[196]))
*_i64(a,uint32(e)+64)=S
goto b
t: *_i64(a,uint32(e)+64)=0
goto b
s: *_i32(a,uint32(e)+64)=0
goto b
v:I=int32(*_u8(a,uint32(l2)+184))
s=base.B2i32(I!=0)
goto w
}
func Fn37901(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,g,h,i,s,j,e,k,l,n,f,t,o,p,q int32
var u,r,b int32
if l1==0{goto c
}
if l2==0{goto a
}
c=int32(*_u8(a,uint32(l1)))
d=base.I32_extend8_s(c)
if 0<=d{goto d
}
g= *(*int32)(unsafe.Add(a,_consts[197]))
if g!=0{goto e
}
h=28255024
*(*int32)(unsafe.Add(a,_consts[197]))=h
i=h
f:s= *_i32(a,uint32(i))
if s==0{goto g
}
j=c-194
if 50<uint32(j){goto a
}
e= *_i32(a,uint32(j<<2)+uint32(_consts[198]))
if uint32(l2)<=3{goto h
}
i:l=int32(*_u8(a,uint32(l1)+1))
n=int32(uint32(l)>>3)
if 7<uint32(n-16|(n+e>>26)){goto a
}
f=l-128|e<<6
if 0<=f{goto j
}
t=int32(*_u8(a,uint32(l1)+2))
o=t-128
if 63<uint32(o){goto a
}
p=f<<6
q=o|p
if 0<=p{goto k
}
u=int32(*_u8(a,uint32(l1)+3))
r=u-128
if 63<uint32(r){goto a
}
if l0==0{b=4
goto b
}
*_i32(a,uint32(l0))=r|q<<6
return 4
c:return 0
b:return b
a: *(*int32)(unsafe.Add(a,_consts[190]))=25
b= -1
goto b
d:if l0!=0{goto l
}
m:return base.B2i32(d!=0)
l: *_i32(a,uint32(l0))=c
goto m
e:i=g
goto f
g:if l0==0{b=1
goto b
}
*_i32(a,uint32(l0))=d&57343
return 1
h:k=6
if e<<(uint(l2*k-k)%32)<0{goto a
}
goto i
j:if l0==0{b=2
goto b
}
*_i32(a,uint32(l0))=f
return 2
k:if l0==0{b=3
goto b
}
*_i32(a,uint32(l0))=q
return 3
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
