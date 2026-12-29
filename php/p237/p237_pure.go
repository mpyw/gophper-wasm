//go:build !arm64 && !amd64

package p237
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p236"
"math"
"unsafe"
)
func Fn222(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,g,q,r,s,h,d,e,t,u,v int32
var c,w,x,y,i,z,A,B,C,D,j,E,F,G,f,H int32
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=o
p= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if n==8{goto c
}
g=0
d:q=Fn11539(m,l,g,9241041,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!= -1{goto e
}
f:m.G0=b+32
return
c:g=l0+16
goto d
a:return
e:s= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(s))
d=h-8
e= *_i32(a,uint32(d))
if e==0{goto g
}
v= *_i32(a,uint32(b)+24)
c= *_i32(a,uint32(v))
w=int32(*_u8(a,uint32(c-8)))
if w==0{goto h
}
i= *_i32(a,uint32(c-16))
z= *_i32(a,uint32(c-12))
if z==2{goto i
}
C=Fn401(m,e,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=C
j:E= *_i32(a,uint32(d))
Fn369(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d))=j
b:G= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(G))
H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
goto f
g:t= *_i32(a,uint32(h)+16)
Fn195(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:x= *_i32(a,uint32(c)+16)
Fn195(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
i:A=Fn402(m,e,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=A
goto j
}
func Fn232(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,d,c,i,j,k,e,l,n,o,f,b,p,q,r,s int32
var t,g,u,v,w,x int32
var y,z,A int64
h=m.G0
d=16
c=h-d
m.G0=c
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(c)+4)=k
*_i32(a,uint32(c))=c+12
if j==8{goto c
}
e=0
d:l=Fn11539(m,i,e,9242667,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto a
}
o= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(o))
b= *_i32(a,uint32(f-8))
if b==0{goto e
}
r= *_i32(a,uint32(b)+212)
if r!=0{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
a:m.G0=c+16
return
c:e=l0+d
goto d
b:return
e:p= *_i32(a,uint32(f)+16)
Fn195(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
f:s= *_i32(a,uint32(b)+216)
switch s-1{case 0:goto g
case 1:case 2:goto h
default:goto a
}
w= *_i32(a,uint32(b)+56)
x= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(w+x*3600)
goto a
g:A=int64(*_i32(a,uint32(b)+56))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=A
goto a
h:y= *_i64(a,uint32(b)+176)
t= *_i32(a,uint32(b)+64)
g=Fn359(m,y,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
z=int64(*_i32(a,uint32(g)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=z
Fn377(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
goto a
}
func Fn233(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,j,k,l,f,n,o,p,g,h,d,q,r,s,t int32
var u,e,v int32
var i,w,x,y,z int64
c=m.G0
b=c+ -64
m.G0=b
i=0
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(c+-48))=c+ -32
*_i32(a,uint32(c+-44))=c+ -40
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+8)=c+ -16
*_i32(a,uint32(b)+12)=c+ -24
if k==8{goto c
}
f=0
d:n=Fn11539(m,j,f,8792704,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto e
}
f:m.G0=b- -64
return
c:f=l0+16
goto d
a:return
e:p= *_i32(a,uint32(b)+60)
g= *_i32(a,uint32(p))
h=g-8
d= *_i32(a,uint32(h))
if d==0{goto g
}
w= *_i64(a,uint32(b)+24)
*_i64(a,uint32(d)+48)=w
x= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+40)=x
y= *_i64(a,uint32(b)+40)
*_i64(a,uint32(d)+32)=y
z= *_i64(a,uint32(b)+48)
*_i64(a,uint32(d)+24)=z
Fn387(m,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(h))
Fn390(m,t)
a=m.M
b:u= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(u))
v= *_i32(a,uint32(e))
*_i32(a,uint32(e))=v+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
goto f
g:q= *_i32(a,uint32(g)+16)
Fn195(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn245(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,o,b,p,q,e,f,g,r,s,t,h,i,u,v,w int32
var x,j,k,y,z,A,B,C,D,c,E,F,l,G,H,n int32
_=C
d=0
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
e=16
*_i32(a,uint32(b+e))=b+23
*_u8(a,uint32(b)+23)=uint8(d)
f= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
if q==8{goto c
}
g=d
d:r=Fn11539(m,p,g,9136264,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(t))
i=h-8
u= *_i32(a,uint32(i))
if u==0{goto e
}
x= *_i32(a,uint32(b)+24)
j= *_i32(a,uint32(x))
k=j-8
y= *_i32(a,uint32(k))
if y==0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[1]))
C=Fn11547(m,l1,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c= *_i32(a,uint32(l1))
E= *_i32(a,uint32(i))
F= *_i32(a,uint32(k))
l=Fn398(m,E,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c-16))=l
H=int32(*_u8(a,uint32(b)+23))
if H==1{goto g
}
h:n=1
*_i32(a,uint32(c-12))=n
*_u8(a,uint32(c-8))=uint8(n)
b:m.G0=b+32
return
c:g=l0+e
goto d
a:return
e:v= *_i32(a,uint32(h)+16)
Fn195(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:z= *_i32(a,uint32(j)+16)
Fn195(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g: *_i32(a,uint32(l)+68)=0
goto h
}
func Fn316(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,s,t,b,j,c,e,f,u,k,v,d,w int32
var x,y,z,g,A,h,B,C,D,l int32
var i,n,E int64
_,_=s,y
o= *_i32(a,uint32(l0)+28)
if o!=0{goto c
}
q= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[3]))
s=Fn11547(m,l1,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b= *_i32(a,uint32(l1))
j=16
c=b-j
e=q-j
i= *_i64(a,uint32(e))
if 9223372035<uint64(i){d=10
goto b
}
f= *_i32(a,uint32(e)+8)
if 999999999<uint32(f){d=11
goto b
}
u=int32(*_u8(a,uint32(e)+12))
*_i32(a,uint32(c)+8)=f
*_i64(a,uint32(c))=i
k=0
v=(base.B2i32(f!=k)|base.B2i32(i!=0))&(u^1)
*_u8(a,uint32(c)+12)=uint8(v)
d=k
b:if d!=0{goto d
}
n= *_i64(a,uint32(c))
if 9223372036<=uint64(n){goto e
}
g=4
*_i32(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=n
*_i32(a,uint32(b)+56)=g
A= *_i32(a,uint32(b)+44)
h= -4
*_i32(a,uint32(b)+44)=A&h
E=int64(*_u32(a,uint32(b-8)))
*_i64(a,uint32(b)+48)=E
B= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=B&h
C= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=C&h
D=int32(*_u8(a,uint32(b-g)))
if D!=0{goto f
}
l=2
g: *_i32(a,uint32(b)+72)=l
return
c:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
d:Fn307(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
e:x= *(*int32)(unsafe.Add(a,_consts[4]))
y=Fn11970(m,x,9517320,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
f:l=3
goto g
}
func Fn344(m*base.Module,l0 int32)int64{a:=m.M
var r,b,g,s,t,u,d,D,v,w,h,c,E,e,f,i int32
var j,k,l,n,x,F,y,G,z,o,A,p,B,H int32
var C,I,q int64
r= *_i32(a,uint32(l0))
b=r
g=r
d:s=int32(*_u8(a,uint32(b)))
switch s-9{case 0,23,36,37,38:goto e
default:}
if uint32((s&223-65)&255)<=25{goto f
}
w=b
g:h=w-g
c=Fn11470(m,1,h+1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{goto h
}
i:e=9874120
f=8766317
C=0
j:i=Fn37997(m,c)
a=m.M
j=Fn37997(m,f)
a=m.M
if c==f{goto k
}
if uint32(i)<uint32(j){goto l
}
k=j
m:if k==0{goto b
}
l=c
n=f
x=k
n:F=int32(*_u8(a,uint32(l)))
y=int32(*_u8(a,uint32(F)+uint32(_consts[5])))
G=int32(*_u8(a,uint32(n)))
z=int32(*_u8(a,uint32(G)+uint32(_consts[5])))
if y==z{goto o
}
p=y-z
c:if p==0{goto p
}
q=C
q:B= *_i32(a,uint32(e+4))
if B!=0{e=e+12
f=B
C=q
goto j
}
Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return q
e:t=1
u=b+t
*_i32(a,uint32(l0))=u
b=u
g=g+t
goto d
f:d=b+1
r: *_i32(a,uint32(l0))=d
D=int32(*_u8(a,uint32(d)))
v=d+1
if uint32((D&223-65)&255)<26{d=v
goto r
}
w=v-1
goto g
a:return 0
h:base.MemoryCopy(m,c,b,h)
goto i
k:p=0
goto c
b:p=i-j
goto c
l:k=i
goto m
o:o=1
A=x-o
if A!=0{l=l+o
n=n+o
x=A
goto n
}
goto b
p:I=int64(*_i32(a,uint32(e)))
q=I
goto q
}
func Fn657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var J,K,b,g,h,i,p,q,r,s,j,t,u,L,N,O int32
var v,k,w,x,y,c,P,d,e,Q,z,R,S,f,A,T int32
var U,V,B,C,l,n,D,E,F,G,o,H,I,W int32
J=int32(*_u16(a,uint32(l5)+88))
if J!=0{goto c
}
d: *_i32(a,uint32(l4))=153
P= *_i32(a,uint32(l5)+28)
*_i32(a,uint32(l5)+84)=l0-P
return 0
e: *_i32(a,uint32(l2))=c
d=1
e=y
f:Q= *_i32(a,uint32(l5)+136)
z=1
R=int32(*_u8(a,uint32(e)+1))
S=int32(*_u8(a,uint32(e)))
f=R|S<<8
if 32<=uint32(f){goto g
}
A=z<<(uint(f)%32)
h: *_i32(a,uint32(l5)+136)=Q|A
T= *_i32(a,uint32(l5)+132)
if uint32(T)<uint32(f){goto i
}
j:U=int32(*_u16(a,uint32(l5)+88))
if uint32(U)<=uint32(d+c){goto a
}
V=int32(*_u16(a,uint32(l5)+90))
B=e+V
C=B+2
if l1!=0{goto k
}
l:I=0
m:if I!=0{goto a
}
W=int32(*_u8(a,uint32(l1+C)))
if W==0{d=d+1
e=B
goto f
}
a: *_i32(a,uint32(l3))=d
return 1
c:K= *_i32(a,uint32(l5)+36)
b=K
g=0
n:if l1!=0{goto o
}
p:u=0
q:if u!=0{goto b
}
L=int32(*_u8(a,uint32(l1+b+2)))
if L!=0{goto b
}
N=int32(*_u16(a,uint32(l5)+88))
x=N
y=b
c=g
r:if uint32(c)<uint32(x&65535){goto e
}
goto d
b:O=int32(*_u16(a,uint32(l5)+90))
v=b+O
k=g+1
w=int32(*_u16(a,uint32(l5)+88))
if uint32(k)<uint32(w){b=v
g=k
goto n
}
x=w
y=v
c=k
goto r
o:h=l0
i=b+2
p=l1
s:q=int32(*_u8(a,uint32(h)))
r=int32(*_u8(a,uint32(i)))
if q!=r{goto t
}
j=1
t=p-j
if t!=0{h=h+j
i=i+j
p=t
goto s
}
goto p
t:if uint32(r)<uint32(q){goto u
}
s= -1
v:u=s
goto q
u:s=1
goto v
g:A=z
goto h
i: *_i32(a,uint32(l5)+132)=f
goto j
k:l=l0
n=C
D=l1
w:E=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(n)))
if E!=F{goto x
}
o=1
H=D-o
if H!=0{l=l+o
n=n+o
D=H
goto w
}
goto l
x:if uint32(F)<uint32(E){goto y
}
G= -1
z:I=G
goto m
y:G=1
goto z
}
func Fn792(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,b,i,v,f,w,x,j,y,c,k,l,n,g,h int32
var o,z,d,A,B,p,C,D,e,q,E,r,F,s,G,H int32
var I,J,K,L,N,O int32
_=N
t= *_i32(a,uint32(l0)+28)
if t!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
i=b-24
v= *_i32(a,uint32(i))
if v!=0{goto e
}
f:j=0
Fn13876(m,j,9048336,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
d:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
g:c=b-8
k= *_i32(a,uint32(c))
if k!=0{goto h
}
i:s=0
*_i32(a,uint32(c))=s
*_i32(a,uint32(b-12))= -1
G=int32(*_u8(a,uint32(b-16)))
if G==s{goto j
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(K))
N=Fn22903(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b: *_i32(a,uint32(l1)+8)=3
return
e:f=b-20
w= *_i32(a,uint32(f))
x=int32(*_u8(a,uint32(w)+8))
if x!=0{goto g
}
goto f
h:l=b-12
n= *_i32(a,uint32(l))
if 0<n{goto k
}
r=k
l:Fn11415(m,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto i
k:g=0
h=n
o=0
m:z= *_i32(a,uint32(c))
d= *_i32(a,uint32(z+g))
A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{e=h
goto c
}
B= *_i32(a,uint32(d))
p=B-1
*_i32(a,uint32(d))=p
if p!=0{e=h
goto c
}
Fn11415(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l))
e=D
c:q=o+1
if q<e{g=g+4
h=e
o=q
goto m
}
E= *_i32(a,uint32(c))
r=E
goto l
j:H= *_i32(a,uint32(i))
I= *_i32(a,uint32(f))
Fn13517(m,H+40,I,368)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn1051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,q,aQ,P,aR,aS,Q,R,S,aT,z,A,T,U,V,r int32
var s,W,X,Y,Z,aa,f,aU,ab,aV,B,n,aW,i,C,t int32
var aX,ac,ad,ae,u,j,af,D,E,ag,aY,aZ,F,ah,ai,aj int32
var G,ak,b,c,a0,g,a1,al,a2,a3,am,a4,a5,an,a6,a7 int32
var ao,a8,a9,ap,ba,bb,aq,bc,bd,ar,be,bf,as,at,au,o int32
var bg,bh,av,v,k,H,w,bi,aw,ax,ay,x,l,az,I,J int32
var aA,bj,bk,K,aB,aC,aD,L,aE,d,e,bl,h,bm,aF,bn int32
var bo,aG,bp,bq,aH,br,bs,aI,bt,bu,aJ,bv,bw,aK,bx,by int32
var aL,bz,bA,aM,aN,aO,p,aP,N,y,bB int32
O= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(l1){goto e
}
q=l1
f:aQ= *_i32(a,uint32(l0)+16)
if aQ!=0{goto g
}
s=0
h:W= *_i32(a,uint32(l0))
if l1!=0{goto i
}
Y=W+s
Z=Y
aa=Y+28
j:f=Fn11462(m,aa&-8)
a=m.M
aU=m.ExcPending
if aU!=0{goto k
}
*_i32(a,uint32(f)+16)=Z
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
ab=f+20
if s!=0{goto l
}
B=ab
m:n= *_i32(a,uint32(l0)+8)
aW= *_i32(a,uint32(l0))
i=n+aW
if uint32(n+4)<=uint32(i){goto n
}
u=B
j=n
o:if uint32(i)<=uint32(j){o=u
goto b
}
af=(i-j)&7
if af==0{goto p
}
D=u
E=j
ag=af
q:aY=int32(*_u8(a,uint32(E)))
aZ=aY^48
*_u8(a,uint32(D))=uint8(aZ)
F=1
ah=E+F
ai=D+F
aj=ag-F
if aj!=0{D=ai
E=ah
ag=aj
goto q
}
G=ai
ak=ah
r:if 4294967288<uint32(j-i){o=G
goto b
}
b=G
c=ak
s:a0=int32(*_u8(a,uint32(c)))
g=48
a1=a0^g
*_u8(a,uint32(b))=uint8(a1)
al=1
a2=int32(*_u8(a,uint32(c+al)))
a3=a2^g
*_u8(a,uint32(b+al))=uint8(a3)
am=2
a4=int32(*_u8(a,uint32(c+am)))
a5=a4^g
*_u8(a,uint32(b+am))=uint8(a5)
an=3
a6=int32(*_u8(a,uint32(c+an)))
a7=a6^g
*_u8(a,uint32(b+an))=uint8(a7)
ao=4
a8=int32(*_u8(a,uint32(c+ao)))
a9=a8^g
*_u8(a,uint32(b+ao))=uint8(a9)
ap=5
ba=int32(*_u8(a,uint32(c+ap)))
bb=ba^g
*_u8(a,uint32(b+ap))=uint8(bb)
aq=6
bc=int32(*_u8(a,uint32(c+aq)))
bd=bc^g
*_u8(a,uint32(b+aq))=uint8(bd)
ar=7
be=int32(*_u8(a,uint32(c+ar)))
bf=be^g
*_u8(a,uint32(b+ar))=uint8(bf)
as=8
at=b+as
au=c+as
if au!=i{b=at
c=au
goto s
}
o=at
b:if l1==0{y=o
goto c
}
bg= *_i32(a,uint32(l0))
bh=46
*_u8(a,uint32(o))=uint8(bh)
av=o+1
v=n+bg
k=v+q
if uint32(v+4)<=uint32(k){goto t
}
x=av
l=v
u:if uint32(k)<=uint32(l){p=x
goto d
}
az=(k-l)&7
if az==0{goto v
}
I=x
J=l
aA=az
w:bj=int32(*_u8(a,uint32(J)))
bk=bj^48
*_u8(a,uint32(I))=uint8(bk)
K=1
aB=J+K
aC=I+K
aD=aA-K
if aD!=0{I=aC
J=aB
aA=aD
goto w
}
L=aC
aE=aB
x:if 4294967288<uint32(l-k){p=L
goto d
}
d=L
e=aE
y:bl=int32(*_u8(a,uint32(e)))
h=48
bm=bl^h
*_u8(a,uint32(d))=uint8(bm)
aF=1
bn=int32(*_u8(a,uint32(e+aF)))
bo=bn^h
*_u8(a,uint32(d+aF))=uint8(bo)
aG=2
bp=int32(*_u8(a,uint32(e+aG)))
bq=bp^h
*_u8(a,uint32(d+aG))=uint8(bq)
aH=3
br=int32(*_u8(a,uint32(e+aH)))
bs=br^h
*_u8(a,uint32(d+aH))=uint8(bs)
aI=4
bt=int32(*_u8(a,uint32(e+aI)))
bu=bt^h
*_u8(a,uint32(d+aI))=uint8(bu)
aJ=5
bv=int32(*_u8(a,uint32(e+aJ)))
bw=bv^h
*_u8(a,uint32(d+aJ))=uint8(bw)
aK=6
bx=int32(*_u8(a,uint32(e+aK)))
by=bx^h
*_u8(a,uint32(d+aK))=uint8(by)
aL=7
bz=int32(*_u8(a,uint32(e+aL)))
bA=bz^h
*_u8(a,uint32(d+aL))=uint8(bA)
aM=8
aN=d+aM
aO=e+aM
if aO!=k{d=aN
e=aO
goto y
}
p=aN
d:aP= *_i32(a,uint32(l0)+4)
if uint32(l1)<=uint32(aP){y=p
goto c
}
N=l1-aP
if N!=0{goto z
}
A:y=N+p
c:bB=0
*_u8(a,uint32(y))=uint8(bB)
*_i32(a,uint32(f)+16)=y-ab
return f
e:q=O
goto f
g:P=1
aR= *(*int32)(unsafe.Add(a,_consts[6]))
if l0==aR{r=P
goto a
}
aS= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(Q){goto B
}
R=Q
C:S=aS+R
if S==0{r=P
goto a
}
aT= *_i32(a,uint32(l0)+8)
z=aT
A=S-1
D:T=int32(*_u8(a,uint32(z)))
U=base.B2i32(T==0)
if T!=0{r=U
goto a
}
V=1
if A!=0{z=z+V
A=A-V
goto D
}
r=U
a:s=r^1
goto h
B:R=q
goto C
i:X=l1+s+W
Z=X+1
aa=X+29
goto j
k:return 0
l:aV=45
*_u8(a,uint32(f)+20)=uint8(aV)
B=f+21
goto m
n:C=B
t=n
E:aX= *_i32(a,uint32(t))
*_i32(a,uint32(C))=aX^808464432
ac=4
ad=t+ac
ae=C+ac
if uint32(t+8)<=uint32(i){C=ae
t=ad
goto E
}
u=ae
j=ad
goto o
p:G=u
ak=j
goto r
t:H=av
w=v
F:bi= *_i32(a,uint32(w))
*_i32(a,uint32(H))=bi^808464432
aw=4
ax=w+aw
ay=H+aw
if uint32(w+8)<=uint32(k){H=ay
w=ax
goto F
}
x=ay
l=ax
goto u
v:L=x
aE=l
goto x
z:base.MemoryFill(m,p,int32(48),N)
goto A
}
func Fn1204(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,g,t,h,u,f,v,i,w,x,j,k,l,n,y int32
var o,z,e,c,d,A,p,B int32
var q,C,r int64
s=m.G0
b=s-16
m.G0=b
g=1
t= *_i32(a,uint32(l0)+28)
if t!=g{goto d
}
f=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
i=1
w=Fn11526(m,f,b+8,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
j=i
k=f
l=9
g:n=0
Fn11503(m,l,j,n,n,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:o=base.I32_wrap_i64(r)+1
if uint32(o)<=13{goto h
}
e=8646096
i:if e!=0{goto j
}
*_i32(a,uint32(l1)+8)=1
goto b
f:C= *_i64(a,uint32(b)+8)
r=C
goto c
d:h=1
Fn11502(m,h,h)
a=m.M
u=m.ExcPending
if u==0{j=0
k=0
l=g
goto g
}
a:return
e:q= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=q
r=q
goto c
h:z= *_i32(a,uint32(o<<2)+uint32(_consts[7]))
e=z
goto i
j:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
p=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
B=0
*_u8(a,uint32(c+p))=uint8(B)
goto b
k:base.MemoryCopy(m,p,e,c)
goto l
}
func Fn1368(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,c,b,o,p,q,f,e,g,r,s,t,u,h,i,v int32
var w,x,d,y,z,j,A,B,C,D,k,E,F,l,G int32
n=0
c=m.G0
b=c+ -64
m.G0=b
*_u8(a,uint32(b)+59)=uint8(n)
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -5
p=Fn11538(m,o,9136265,c+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
e=f-16
g= *_i32(a,uint32(e))
if g==0{goto d
}
u= *_i32(a,uint32(b)+60)
h= *_i32(a,uint32(u))
i= *_i32(a,uint32(h-16))
if i==0{goto e
}
d= *_i32(a,uint32(i))
y= *_i32(a,uint32(d)+4)
switch y-9{case 0,4:goto f
default:}
j= *_i32(a,uint32(g))
A= *_i32(a,uint32(d)+32)
if j==A{l=d
goto c
}
B= *_i32(a,uint32(e)+4)
C= *_i32(a,uint32(B)+12)
D=int32(*_u8(a,uint32(b)+59))
k=Fn1765(m,C+8,d,j,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{l=k
goto c
}
Fn1428(m,11,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:r= *_i32(a,uint32(f)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9202913,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
e:v= *_i32(a,uint32(h)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9202913,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:Fn1428(m,9,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
c:Fn1735(m,l,l1,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn1482(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,e,d,s,h,t,j,b,u,v,w,x,f,i,k,y int32
var c,z,A,l,B,C,n,D,o,E,F,g,G,p,q,H int32
var I,J,K,L int32
_=K
r=m.G0
e=r-16
m.G0=e
d= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+27))
if s&8!=0{goto e
}
j= *_i32(a,uint32(l0)+16)
b=j-16
u= *_i32(a,uint32(b))
if u==0{goto f
}
if d!=0{goto g
}
f=0
h:i=0
if b==i{c=i
goto c
}
k= *_i32(a,uint32(b))
if k==0{c=i
goto c
}
y= *_i32(a,uint32(k))
c=y
c:z= *_i32(a,uint32(c)+12)
if z==0{goto i
}
l= *_i32(a,uint32(b)+4)
if l==0{goto j
}
C=int32(*_u8(a,uint32(l)+24))
if C&65535==2{goto k
}
n=27972584
l:D= *_i32(a,uint32(n))
o=D
m:E=Fn1721(m,f,d,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
g= *_i32(a,uint32(b)+4)
if g==0{goto d
}
G= *_i32(a,uint32(g)+8)
p=G+1
if p==0{goto d
}
*_i32(a,uint32(g)+8)=p
d:q=Fn1715(m,g,c,f,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q==0{goto b
}
I= *_i32(a,uint32(b)+4)
J= *_i32(a,uint32(c)+12)
K=Fn1717(m,I,q,c,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=e+16
return
e:h=0
Fn11503(m,10,d,h,h,h)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
f:v= *_i32(a,uint32(j)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(e))=w
Fn13876(m,0,9202913,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:f=l0+48
goto h
i:Fn1720(m,b,f,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
j:B= *(*int32)(unsafe.Add(a,_consts[8]))
o=B
goto m
k:n=27972648
goto l
}
func Fn1518(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,z,b,A,c,l,h,n,B,d,C,D,E,F,o int32
var p,q,r,G,H,I,J,i,g,e,j,s,K,L,t,N int32
var f,u,O,v,P,Q,R,S,T,U,w,V,W int32
var k int64
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
b=z-32
m.G0=b
*_i64(a,uint32(l0))=0
A= *_i32(a,uint32(l1)+16)
if A==0{goto b
}
c= *_i32(a,uint32(l2-16))
l= *_i32(a,uint32(c))
h=0
if l==h{d=h
goto d
}
n= *_i32(a,uint32(l))
if n==0{d=h
goto d
}
B= *_i32(a,uint32(n))
d=B
d:if d==0{goto b
}
C= *_i32(a,uint32(d)+12)
if C==0{goto b
}
k=0
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i32(a,uint32(b)+28)=d
D= *_i32(a,uint32(c)+52)
E= *_i32(a,uint32(D)+16)
m.T0[E].(func(*base.Module,int32,int32))(m,c,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i32(a,uint32(b)+24)
if o==0{goto b
}
p=l1+20
q=o
h:r=Fn15437(m,q,9021539,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{goto i
}
j:J= *_i32(a,uint32(b)+24)
i= *(*int32)(unsafe.Add(a,_consts[9]))
g=0
e= *_i32(a,uint32(J)+36)
if e==g{f=g
goto c
}
j= *_i32(a,uint32(e)+16)
if i==j{goto k
}
if j&1!=0{goto l
}
s=j
m:if s!=0{f=g
goto c
}
K= *_i32(a,uint32(e)+8)
L=Fn15581(m,K,i)
a=m.M
if L==0{f=g
goto c
}
t=1
N= *_i32(a,uint32(e)+16)
if N!=0{f=t
goto c
}
*_i32(a,uint32(e)+16)=i
f=t
c:u=f
n:if u==0{goto e
}
O= *_i32(a,uint32(b)+24)
v=Fn15437(m,O,8939413,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v==0{goto e
}
Q=Fn1311(m,v,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
e:S= *_i32(a,uint32(c)+52)
T= *_i32(a,uint32(S)+16)
m.T0[T].(func(*base.Module,int32,int32))(m,c,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
w= *_i32(a,uint32(b)+24)
if w!=0{q=w
goto h
}
b:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
a:return
o:V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+4)=V
W= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=W
goto b
f:goto o
i:H=Fn1311(m,r,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
goto j
k:u=1
goto n
l:s=0
goto m
}
func Fn1643(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,E,c,o,F,p,G,f,H,I,q,r,J,s,t,u int32
var v,K,g,w,x,L,N,O,P,d,Q,y,e,R,z,h int32
var A,B,S,i,j,k,l,C,T,D,b int32
n=0
E=m.G0
c=E-16
m.G0=c
o=1
F= *_i32(a,uint32(l0)+28)
if F!=o{goto g
}
f=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto h
}
q=1
r=Fn11520(m,f,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if r!=0{g=r
goto e
}
s=9
t=f
u=q
v=4
i:Fn11503(m,s,u,0,v,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=c+16
return
e:w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w-16))
if x==0{goto j
}
P= *_i32(a,uint32(g)+16)
if P==0{goto d
}
d= *_i32(a,uint32(x))
Q= *_i32(a,uint32(d)+4)
switch Q-9{case 0,4:goto k
default:A=d
}
l:B=Fn15433(m,A,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if B==0{goto d
}
i= *_i32(a,uint32(B)+8)
j=g+20
if i==j{goto m
}
if i==0{goto n
}
if j==0{goto o
}
k=i
l=j
p:C=int32(*_u8(a,uint32(k)))
T=int32(*_u8(a,uint32(l)))
if C!=T{goto q
}
D=1
if C!=0{k=k+D
l=l+D
goto p
}
b=1
c:if b==0{goto d
}
*_i32(a,uint32(l1)+8)=3
goto b
g:p=1
Fn11502(m,p,p)
a=m.M
G=m.ExcPending
if G==0{s=o
t=n
u=n
v=0
goto i
}
a:return
h:I= *_i32(a,uint32(f))
g=I
goto e
j:L= *_i32(a,uint32(w)+16)
N= *_i32(a,uint32(L)+4)
*_i32(a,uint32(c))=N
Fn13876(m,0,9202913,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
k:if d==0{goto f
}
y= *_i32(a,uint32(d)+12)
if y==0{goto f
}
e=y
r:R= *_i32(a,uint32(e)+4)
if R==1{goto s
}
z= *_i32(a,uint32(e)+24)
if z!=0{e=z
goto r
}
f:h=0
t:if h!=0{A=h
goto l
}
*_i32(a,uint32(l1)+8)=2
goto b
s:h=e
goto t
m:b=1
goto c
n:b=0
goto c
o:b=0
goto c
q:b=0
goto c
}
func Fn1933(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,h,s,t,b,i,j,u,v,k,w,d,x,y,e int32
var l,z,n,A,B,o,p,C,f,D,E,F,G int32
var q,H,I,g,J,K int64
_=D
if l1==0{goto a
}
r=int32(*_u8(a,uint32(l1)+8))
if r==7{goto d
}
A=int32(*_u8(a,uint32(l1)+8))
if A!=8{goto e
}
B= *_i32(a,uint32(l1))
o= *_i32(a,uint32(B)+16)
p= *(*int32)(unsafe.Add(a,_consts[10]))
if o==p{goto f
}
C=Fn13700(m,o,p)
a=m.M
f=C
b:if f!=0{goto g
}
F= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,F,8522245,0)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
a:return
d:c= *_i32(a,uint32(l1))
h= *_i32(a,uint32(c)+20)
if h==0{goto a
}
s= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(c)+16)
b=t
i=h
h:j=b+8
u=int32(*_u8(a,uint32(j)))
if u!=0{goto i
}
j:n=i-1
if n!=0{b=b+(32-s<<2&16)
i=n
goto h
}
goto a
i:q= *_i64(a,uint32(l0)+32)
H= *_i64(a,uint32(l0)+8)
if q==H{goto k
}
l:k=4
w= *_i32(a,uint32(b+k))
d= *_i32(a,uint32(b))
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+24)
e=x+y<<(uint(k)%32)
l= *_i32(a,uint32(j))
*_i32(a,uint32(e)+8)=l
*_i32(a,uint32(e)+4)=w
*_i32(a,uint32(e))=d
if l&65280!=0{goto m
}
n:I= *_i64(a,uint32(l0)+32)
g=1
*_i64(a,uint32(l0)+32)=I+g
J= *_i64(a,uint32(l0)+8)
K= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=(J-g)&(K+g)
goto j
k:Fn1925(m,l0,q<<1)
a=m.M
v=m.ExcPending
if v==0{goto l
}
c:return
m:z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=z+1
goto n
e:f=0
goto b
f:f=1
goto b
g:D=Fn8446(m,l1,1254,l0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
return
}
func Fn2012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,q,d,f,r,s,g,t,u,v,w,x,e,h,y int32
var z,i,A,j,B,C,k,D,E,F,c,G,l,H,n,I int32
var J,o,K int32
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0))
d= *_i32(a,uint32(q-80))
f=Fn9457(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=f
s= *_i32(a,uint32(d)+8)
if s==0{goto c
}
*_i64(a,uint32(b))=0
e=0
h=0
d:y= *_i32(a,uint32(d))
Fn9452(m,b,y+e,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=h+1
A= *_i32(a,uint32(d)+8)
if uint32(i)<uint32(A){e=e+16
h=i
goto d
}
j= *_i32(a,uint32(b))
B= *_i32(a,uint32(j)+16)
C=0
*_u8(a,uint32(j+B)+20)=uint8(C)
k= *_i32(a,uint32(b))
D= *_i32(a,uint32(k)+16)
E=Fn11472(m,k+20,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1))=E
c= *_i32(a,uint32(b))
G= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=G
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto b
}
H= *_i32(a,uint32(c))
n=H-1
*_i32(a,uint32(c))=n
if n!=0{goto b
}
if l&128!=0{goto e
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:J= *_i32(a,uint32(b)+12)
o=J
f:Fn9459(m,o)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+16
return 0
}
a:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[12]))
t= *_i32(a,uint32(g)+16)
u=Fn11472(m,g+20,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1))=u
w= *(*int32)(unsafe.Add(a,_consts[12]))
x= *_i32(a,uint32(w)+16)
*_i32(a,uint32(l2))=x
o=f
goto f
e:Fn38023(m,c)
a=m.M
goto b
}
func Fn2085(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,c,j,k,l,n,d,e,o,p,q,f,r,s int32
var t,g,u,v,w int32
var x,y,z,A int64
h=m.G0
b=h-48
m.G0=b
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-8))
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=0
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+36
k=Fn11538(m,j,8391123,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(l0)+28)
if uint32(n)<2{goto c
}
d= *_i32(a,uint32(b)+36)
e=int32(*_u8(a,uint32(d)+8))
switch e-1{case 0:goto c
default:case 3:goto d
}
o= *(*int32)(unsafe.Add(a,_consts[13]))
p= *_i32(a,uint32(e<<2)+uint32(_consts[14]))
*_i32(a,uint32(b))=p
Fn1920(m,o,8754603,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+48
return
a:return
c:z= *_i64(a,uint32(b)+40)
A= *_i64(a,uint32(c)+32)
g=Fn1937(m,c,z,A)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if g!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
goto b
d:x= *_i64(a,uint32(b)+40)
y= *_i64(a,uint32(d))
f=Fn1937(m,c,x,y)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{*_i32(a,uint32(l1)+8)=1
goto b
}
s=Fn1992(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
goto b
e:v=Fn1992(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
goto b
}
func Fn2096(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,q,b,r,s,t,u,c,v,d,i,w,x,y,e,j int32
var k int32
var l,f,n,o,z,A,g,p,B int64
h=0
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=h
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
s=Fn11538(m,r,9511338,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:u= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(u-8))
v= *_i32(a,uint32(b)+12)
l=int64(*_i32(a,uint32(b)+8))
if l<=0{j=1
goto e
}
d=v
f=l
f:n= *_i64(a,uint32(c)+32)
o=0
i=base.B2i32(o<n)
if n<=o{e=i
goto b
}
z= *_i64(a,uint32(c)+8)
A= *_i64(a,uint32(c)+16)
g=0
g:w= *_i32(a,uint32(c))
x=Fn13691(m,d,w+base.I32_wrap_i64((g+A)&(z+4294967295))<<4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto h
}
p=g+1
B= *_i64(a,uint32(c)+32)
if p<B{g=p
goto g
}
e=0
b:j=e
e:if j!=0{goto i
}
k=2
j: *_i32(a,uint32(l1)+8)=k
goto d
h:if base.B2i32(f<2)==0{d=d+16
f=f-1
goto f
}
e=i
goto b
i:k=3
goto j
}
func Fn2137(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,c,j,k,l,n,d,e,o,p,q,f,r,s int32
var t,u,g,v,w,x int32
var y,z,A,B int64
h=m.G0
b=h-48
m.G0=b
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-8))
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=0
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+36
k=Fn11538(m,j,8391123,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(l0)+28)
if uint32(n)<2{goto c
}
d= *_i32(a,uint32(b)+36)
e=int32(*_u8(a,uint32(d)+8))
switch e-1{case 0:goto c
default:case 3:goto d
}
o= *(*int32)(unsafe.Add(a,_consts[13]))
p= *_i32(a,uint32(e<<2)+uint32(_consts[14]))
*_i32(a,uint32(b))=p
Fn1920(m,o,8754603,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+48
return
a:return
c:A= *_i64(a,uint32(b)+40)
u= *_i32(a,uint32(c))
B=int64(*_u32(a,uint32(u)+12))
g=Fn1967(m,c,A,B)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
goto b
d:y= *_i64(a,uint32(b)+40)
z= *_i64(a,uint32(d))
f=Fn1967(m,c,y,z)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{*_i32(a,uint32(l1)+8)=1
goto b
}
s=Fn2014(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
goto b
e:w=Fn2014(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=w
goto b
}
func Fn2170(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,c,j,k,l,n,d,e,o,p,q,f,r,s int32
var t,u,g,v,w,x int32
var y,z,A,B int64
h=m.G0
b=h-48
m.G0=b
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-8))
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=0
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+36
k=Fn11538(m,j,8391123,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(l0)+28)
if uint32(n)<2{goto c
}
d= *_i32(a,uint32(b)+36)
e=int32(*_u8(a,uint32(d)+8))
switch e-1{case 0:goto c
default:case 3:goto d
}
o= *(*int32)(unsafe.Add(a,_consts[13]))
p= *_i32(a,uint32(e<<2)+uint32(_consts[14]))
*_i32(a,uint32(b))=p
Fn1920(m,o,8754603,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+48
return
a:return
c:A= *_i64(a,uint32(b)+40)
u= *_i32(a,uint32(c))
B=int64(*_u32(a,uint32(u)+12))
g=Fn1967(m,c,A,B)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
goto b
d:y= *_i64(a,uint32(b)+40)
z= *_i64(a,uint32(d))
f=Fn1967(m,c,y,z)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f==0{*_i32(a,uint32(l1)+8)=1
goto b
}
s=Fn1997(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
goto b
e:w=Fn1997(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=w
goto b
}
func Fn2249(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,f,b,c,k,h,d,g,e,i,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_,_,_,_,_,_,_,_,_=l,o,q,s,u,w,y,A,C,E
j=m.G0
f=j-16
m.G0=f
b=l1
c=l2
a:switch c+1{case 0:goto d
case 1:goto c
default:}
k=int32(*_u8(a,uint32(b)))
d=c-1
g=k
e:e=b+1
i=base.I32_extend8_s(g)
if uint32((g-32)&255)<=94{goto f
}
o=Fn37942(m,92,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
switch g-7{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
default:}
*_i32(a,uint32(f))=i&255
E=Fn37939(m,l0,8707454,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=e
c=d
goto a
c:m.G0=f+16
return
d:h=int32(*_u8(a,uint32(b)))
if h!=0{d= -1
g=h
goto e
}
goto c
f:l=Fn37942(m,i,l0)
a=m.M
n=m.ExcPending
if n==0{b=e
c=d
goto a
}
b:return
k:C=Fn37942(m,118,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=e
c=d
goto a
i:A=Fn37942(m,116,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=e
c=d
goto a
m:y=Fn37942(m,114,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=e
c=d
goto a
j:w=Fn37942(m,110,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=e
c=d
goto a
l:u=Fn37942(m,102,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=e
c=d
goto a
h:s=Fn37942(m,98,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=e
c=d
goto a
g:q=Fn37942(m,97,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=e
c=d
goto a
}
func Fn2359(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var d,e,f,l,n,r,o,g,h,s,a,i,c,j,p,q int32
var t,k int32
_=s
d=l0+20
e= *(*int32)(unsafe.Add(b,uint32(l0)+16))
f=d+e
if e!=0{goto e
}
g=f
f:h=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if h==46{goto g
}
s=base.B2i32(l1&1048576==0)
if l1&1048576==0{goto c
}
if base.B2i32(uint32(h-48)<10)|base.B2i32(uint32(h|32-97)<26)!=0{goto c
}
return 0
e:l=f-1
n=int32(*(*uint8)(unsafe.Add(b,uint32(l))))
r=base.B2i32(n==46)
if 253<uint32(e-r){goto h
}
if n==46{goto i
}
o=f
j:g=o
goto f
h:return 0
i:o=l
goto j
g:return 0
c:if uint32(g)<=uint32(d){goto k
}
a=l0+21
i=1
l:c=int32(*(*uint8)(unsafe.Add(b,uint32(a-1))))
if c==46{goto m
}
if 63<uint32(i&255){goto n
}
if l1&1048576==0{goto a
}
if c==45{goto o
}
d:if base.B2i32(uint32(c-48)<10)|base.B2i32(uint32(c|32-97)<26)!=0{goto a
}
return 0
k:return 1
p:return 1
b:if a!=g{a=a+1
i=k
goto l
}
goto p
m:j=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if j==46{goto q
}
p=1
if l1&1048576==0{k=p
goto b
}
q=int32(*(*uint8)(unsafe.Add(b,uint32(a-2))))
if base.B2i32(uint32(q-48)<10)|base.B2i32(uint32(q|32-97)<26)==0{goto r
}
if base.B2i32(uint32(j-48)<10)|base.B2i32(uint32(j|32-97)<26)!=0{k=p
goto b
}
return 0
q:return 0
r:return 0
n:return 0
a:k=i+1
goto b
o:t=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if t!=0{goto a
}
goto d
goto d
}
func Fn2385(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,b,o,p,q,r,s,t,e,u,v,w,f,g,h int32
var x,y,c,z,A,B,i,j,d,C,k,D int32
_=v
l=0
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+35
*_u8(a,uint32(b)+35)=uint8(l)
p= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b)+12)=b+36
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b))=b+44
q=Fn11538(m,o,9136242,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+44)
t= *_i32(a,uint32(s))
e= *_i32(a,uint32(t-8))
if e==0{goto d
}
f=int32(*_u8(a,uint32(b)+35))
if f!=0{goto e
}
g=9183177
f:if f!=0{goto g
}
h=4
h:x= *_i32(a,uint32(b)+40)
y= *_i32(a,uint32(b)+36)
c=Fn2418(m,e,g,h,x,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c==0{goto i
}
A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
i= *_i32(a,uint32(c))
if i!=0{goto j
}
c:Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+48
return
a:return
d:u= *(*int32)(unsafe.Add(a,_consts[16]))
v=Fn11970(m,u,9048492,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:g=9235837
goto f
g:h=7
goto h
i: *_i32(a,uint32(l1)+8)=2
goto b
j:j=i
d=c+4
k:Fn11571(m,l1,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k= *_i32(a,uint32(d))
if k!=0{j=k
d=d+4
goto k
}
goto c
goto c
}
func Fn2691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,z,b,A,l,B,C,D,e,g,n,E,F,G,h,H int32
var o,I,c,J,K,p,q,i,r,s,t,u,v,f,w,L int32
var N,O,P,Q,R,S,T,U,x,j,V,y,d int32
k=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=k
A=int32(*_u8(a,uint32(l1)+32))
*_i32(a,uint32(b)+8)=k
l=int32(uint32(A+7)>>3)
B=Fn2655(m,b+12,l,l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=l{goto e
}
e= -1
g=int32(*_u8(a,uint32(l1)+2))
if 11<uint32(g){d=e
goto a
}
n=int32(1)<<(uint(g)%32)
if n&514==0{goto f
}
F=int32(*_u8(a,uint32(b)+12))
G= *_i32(a,uint32(l1)+4)
h=F-G
if h<0{d=e
goto a
}
H= *_i32(a,uint32(l1)+8)
if H<=h{d=e
goto a
}
o= *_i32(a,uint32(l1)+48)
if o==0{d=e
goto a
}
I= *_i32(a,uint32(o+h<<2))
*_i32(a,uint32(l2))=I
d=1
a:m.G0=b+16
return d
b:return 0
e:Fn2708(m,9774041,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d= -1
goto a
c:d=1
goto a
g:c=b+12
J=int32(*_u8(a,uint32(l1)+32))
K=int32(*_u8(a,uint32(l1)+33))
p=b+8
switch J-15{case 0,1:goto h
default:x=0
case 9:goto i
case 17:goto j
}
k:j=x
d: *_i32(a,uint32(l2))=j
V= *_i32(a,uint32(b)+8)
if V==0{goto c
}
y=1
*_u8(a,uint32(l1)+36)=uint8(y)
d=y
goto a
f:if n&1028!=0{goto g
}
if int32(1)<<(uint(g)%32)&2056==0{d=e
goto a
}
E=int32(*_u8(a,uint32(b)+12))
*_i32(a,uint32(l2))=E*65793
goto c
j: *_i32(a,uint32(p))=1
R=int32(*_u8(a,uint32(c)))
S=int32(*_u8(a,uint32(c)+3))
T=int32(*_u8(a,uint32(c)+2))
U=int32(*_u8(a,uint32(c)+1))
x=R|((S^-1)&254<<23|T<<16|U<<8)
goto k
i:O=int32(*_u8(a,uint32(c)))
P=int32(*_u8(a,uint32(c)+1))
Q=int32(*_u8(a,uint32(c)+2))
j=O|(P<<8|Q<<16)
goto d
h:q=int32(*_u8(a,uint32(c)))
i=int32(*_u8(a,uint32(c)+1))
r=31
s=base.I32_div_u_s(int32(uint32(i)>>2)&r*255,r)
if K!=0{goto l
}
v=s<<16
m:f=31
w=255
L=base.I32_div_u_s(int32(uint32(q|i<<8)>>5)&f*w,f)
N=base.I32_div_u_s(q&f*w,f)
j=v+L<<8+N
goto d
l: *_i32(a,uint32(p))=1
t=0
if t<=base.I32_extend8_s(i){goto n
}
u=t
o:v=s<<16+u
goto m
n:u=2130706432
goto o
}
func Fn2818(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,f,aj,v,ak,g,al,am,w,an,x,y,ao,z,A,ap int32
var aq,ar,B,b,as,q,r,C,at,k,au,D,av,E,F,aw int32
var e,ax,ay,h,az,s,aA,G,l,t,aB,H,aC,aD,I,n int32
var J,aE,i,j,K,aF,u,L,N,aG,O,aH,P,Q,R,o int32
var S,p,T,U,V,W,X,Y,c,d,Z,aa,ab,ac,ad,ae int32
var af,ag,aI,aJ,aK,aL int32
var ah,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int64
ai=m.G0
f=ai-16
m.G0=f
aj= *_i32(a,uint32(l0)+28)
if aj!=1{goto g
}
g=l0+48
al=Fn2785(m,g,f+12,1,0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al!=0{goto h
}
w=1
an= *(*int32)(unsafe.Add(a,_consts[17]))
if an!=0{q=g
r=w
goto d
}
x=int32(*_u8(a,uint32(g)+8))
if x==10{goto i
}
z=g
A=x
j:switch A&255-2{case 0:goto k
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
default:B=8793884
}
z:b=B
a: *_i32(a,uint32(f))=b
Fn11510(m,1,8752155,f)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
q=g
r=w
d:C=0
Fn11503(m,1,r,C,C,q)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
e:m.G0=f+16
return
h:k= *_i32(a,uint32(f)+12)
au= *_i32(a,uint32(k))
if au==0{goto A
}
D=1
av= *_i32(a,uint32(k)+8)
if av==D{goto B
}
E=D
C:F=E
D:if F<0{goto E
}
e= *(*int32)(unsafe.Add(a,_consts[18]))
ax= *_i32(a,uint32(e)+24)
ay= *_i32(a,uint32(e)+16)
h=Fn11462(m,(ax-int32(uint32(ay^-1)>>30)&1)<<4- -64)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
ah=0
*_i64(a,uint32(h)+8)=ah
*_i64(a,uint32(h))=ah
s=h+16
Fn13598(m,s,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
G=0
*_i32(a,uint32(s)+24)=G
l= *_i32(a,uint32(e)+24)
if l==G{goto c
}
t=h+48
aB=int32(*_u8(a,uint32(e)+19))
if aB&2==0{goto f
}
H= *_i32(a,uint32(e)+216)
if H==0{goto f
}
aC= *(*int32)(unsafe.Add(a,_consts[19]))
aD= *_i32(a,uint32(aC+H))
I=aD
F:n= *_i32(a,uint32(I))
J=n+l<<4
aE=int32(*_u8(a,uint32(e)))
if aE!=1{goto G
}
R=l&3
if R!=0{goto H
}
X=t
Y=n
I:if uint32((l-1)&268435455)<3{goto c
}
c=X
d=Y
J:aO= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aO
aP= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aP
Z=24
aQ= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aQ
aa=16
aR= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aR
ab=40
aS= *_i64(a,uint32(d+ab))
*_i64(a,uint32(c+ab))=aS
ac=32
aT= *_i64(a,uint32(d+ac))
*_i64(a,uint32(c+ac))=aT
ad=48
aU= *_i64(a,uint32(d+ad))
*_i64(a,uint32(c+ad))=aU
ae=56
aV= *_i64(a,uint32(d+ae))
*_i64(a,uint32(c+ae))=aV
af= -64
ag=d-af
if ag!=J{c=c-af
d=ag
goto J
}
c:Fn14160(m,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
aJ= *_i32(a,uint32(k)+8)
if aJ==1{goto K
}
Fn14192(m,h,k)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
goto e
g:v=1
Fn11502(m,v,v)
a=m.M
ak=m.ExcPending
if ak==0{q=0
r=0
goto d
}
b:return
x:B=8787396
goto z
l:b=8879606
goto a
k:b=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:b=8524527
goto a
w:b=9023364
goto a
v:b=9017202
goto a
p:b=8423666
goto a
u:b=8952703
goto a
t:b=8952984
goto a
r:b=8987399
goto a
o:b=8850815
goto a
n:b=8524692
goto a
m:b=8482294
goto a
q:ap= *_i32(a,uint32(z))
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(aq)+4)
b=ar+20
goto a
i:y= *_i32(a,uint32(g))
ao=int32(*_u8(a,uint32(y)+16))
z=y+8
A=ao
goto j
A:F=0
goto D
B:E= -1
goto C
E:Fn11511(m,1,9434711,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto e
f:I=e+32
goto F
G:i=t
j=n
L:K=4
aF= *_i32(a,uint32(j+K))
u= *_i32(a,uint32(j))
L=8
N= *_i32(a,uint32(j+L))
*_i32(a,uint32(i+L))=N
*_i32(a,uint32(i+K))=aF
*_i32(a,uint32(i))=u
if N&65280!=0{goto M
}
N:O=12
aH= *_i32(a,uint32(j+O))
*_i32(a,uint32(i+O))=aH
P=16
Q=j+P
if Q!=J{i=i+P
j=Q
goto L
}
goto c
M:aG= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aG+1
goto N
H:o=t
S=R
p=n
O:aM= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=aM
aN= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aN
T=16
U=o+T
V=p+T
W=S-1
if W!=0{o=U
S=W
p=V
goto O
}
X=U
Y=V
goto I
K:Fn14149(m,9743272)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
}
func Fn3074(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,e,p,i,d,f,q,g,r,h,j,k,l,s int32
var n,t,u,v int32
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0))
e=0
d:p=int32(*_u8(a,uint32(e+o)))
if 95<=uint32((p-32)&255){goto e
}
i=e+1
if i!=4{e=i
goto d
}
d=c+ -9
f=0
f:q= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(q+f)))
if base.B2i32(g!=92)&base.B2i32(g!=34)==0{goto g
}
h=d
h: *_u8(a,uint32(h))=uint8(g)
j=1
k=h+j
l=f+j
if l!=4{d=k
f=l
goto f
}
s=0
*_u8(a,uint32(k))=uint8(s)
n=2
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=c+ -9
Fn13870(m,n,9583052,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b- -64
return
e:if l1==0{goto c
}
if l1&16777215!=0{goto c
}
*_i64(a,uint32(b)+20)=8589934593
*_i32(a,uint32(b)+16)=l1
Fn13870(m,2,9543183,c+-48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:r=92
*_u8(a,uint32(d))=uint8(r)
h=d+1
goto h
a:return
c: *_i64(a,uint32(b)+36)=8589934593
*_i32(a,uint32(b)+32)=l1
Fn13870(m,2,8445142,c+-32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn3574(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,s,b,t,u,f,v,c,g,h,w,x,y,e,z,i int32
var A,B,j,k,l,n,o,p,q,C,D,E,F,G,H,I int32
var J,r int32
var K,L,N int64
d=0
s=m.G0
b=s-32
m.G0=b
Fn3096(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(b))=0
u= *_i32(a,uint32(l0)+28)
if u!=2{goto e
}
c=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g!=6{goto f
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=y
b:e=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto g
}
i=2
A=Fn11526(m,e,b+16,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
j=e
k=i
l=0
h:n=l
o=j
p=k
q=9
i:Fn11503(m,q,p,0,n,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:m.G0=b+32
return
a:return
c:D= *_i32(a,uint32(b)+12)
N= *_i64(a,uint32(b))
E=Fn3575(m,b+28,D,N)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto j
}
G= *_i32(a,uint32(b)+28)
H= *_i32(a,uint32(b)+16)
I=Fn35583(m,G,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto k
}
r=2
l: *_i32(a,uint32(l1)+8)=r
goto d
e:f=2
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n=0
o=d
p=d
q=1
goto i
f:if g==4{goto m
}
h=1
w=Fn11533(m,c,b+12,b,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
j=c
k=h
l=28
goto h
m: *_i32(a,uint32(b)+12)=0
K= *_i64(a,uint32(c))
*_i64(a,uint32(b))=K
goto b
g:L= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=L
goto c
j: *_i32(a,uint32(l1)+8)=1
goto d
k:r=3
goto l
}
func Fn3850(m*base.Module,l0 int32)int32{a:=m.M
var f,q,r,s,t,c,g,d,u,k,l,n,h,b,v,w int32
var i,e,j,x,o,y,z,A,B,C,D,p,E,F int32
f=Fn3864(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto c
}
t= *_i32(a,uint32(f)+56)
if t==1{goto d
}
p=12
*_i32(a,uint32(l0)+164)=p
E= *_i32(a,uint32(l0)+20)
F=1
*_u8(a,uint32(E)+51)=uint8(F)
return p
a:return 0
c:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+52)
return s
d:c= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(c)+4)
d= *_i32(a,uint32(g)+24)
u= *_i32(a,uint32(c)+8)
if u==0{h=d&261632+512|d&-261633
goto b
}
k= *_i32(a,uint32(c)+12)
if 262144<=uint32(d){goto e
}
l=512
if k!=1{goto f
}
n=d&511|l
g:h=n
b: *_i32(a,uint32(g)+24)=h
h:b=Fn3826(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto i
}
i= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(i)+4)
if e!=0{goto j
}
*_i32(a,uint32(i))=b
o=i
k: *_i32(a,uint32(o)+4)=b
*_i32(a,uint32(b))=4
y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=y
z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(z)+4)
B=Fn3909(m,f,b+8,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn3865(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return B
e:if k!=1{goto h
}
h=d&-261633|512
goto b
f:n=l
goto g
i:w=0
*_u8(a,uint32(l0)+160)=uint8(w)
*_i32(a,uint32(l0)+164)=2
return 1
j:j= *_i32(a,uint32(e)+40)
if j!=0{goto l
}
m: *_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(e)+40)=b
x= *_i32(a,uint32(c)+4)
o=x
goto k
l: *_i32(a,uint32(j)+44)=b
goto m
}
func Fn3956(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[20]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3958(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[21]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[22]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3960(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[23]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3961(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[24]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3962(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[25]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3963(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[26]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3964(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[27]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3965(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[28]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3966(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[29]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3967(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[30]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3968(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[31]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[32]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3970(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[33]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3971(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[34]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3976(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[35]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3977(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[36]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3978(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[37]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3979(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[38]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3980(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[39]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3981(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[40]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3982(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[41]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3983(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[42]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3984(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[43]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3985(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[44]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3986(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[45]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn3987(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,t,c,d,n,u,o,p,q,v,w,x int32
var r,y,e,s,f,z,g,h int32
i= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(i){goto b
}
b=i
c:j=int32(*_i8(a,uint32(b)))
k=j&255
if 0<=j{goto d
}
c= *_i32(a,uint32(k*12)+uint32(_consts[46]))
*_i32(a,uint32(l0)+24)=c
d=b+1
if c==2097151{goto e
}
r= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(r){g=d
goto a
}
e=d
s=c
f=r
f: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+12)=f+1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z+f<<2))=s
h=e
g:if uint32(h)<uint32(l2){b=h
goto c
}
return 0
b:return 0
a: *_i32(a,uint32(l1))=g
return 15
d:l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if uint32(t)<=uint32(l){g=b
goto a
}
e=b+1
s=k
f=l
goto f
e:n= *_i32(a,uint32(l0)+16)
if n==0{goto h
}
u= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(o+p){g=b
goto a
}
q=o<<2
if q!=0{goto i
}
j:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
h=d
goto g
h:return 1
i:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+p<<2,n,q)
goto j
}
func Fn4271(m*base.Module,l0 int32)int32{a:=m.M
var p,q,E,r,c,s,d,b,e,F,G,h,i,j,t,u int32
var v,k,l,n,w,x,y,f,o,z,H,I,J,A,B,K int32
var L,N,C,O,P,Q,D,g int32
p=0
q= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(q)+100)
r= *_i32(a,uint32(q)+96)
c= *_i32(a,uint32(l0)+4)
if c!=37{goto e
}
s=p
f:if 36<uint32(c){goto g
}
d=c*40+21376448
h:b=p
i:e= *_i32(a,uint32(d)+20)
F= *_i32(a,uint32(b)+uint32(_consts[47]))
if e!=F{goto d
}
if 17<=uint32(e){goto j
}
h=d
k:i= *_i32(a,uint32(b)+uint32(_consts[48]))
j=int32(*_u8(a,uint32(h)))
t=int32(*_u8(a,uint32(i)))
u=base.B2i32(j==t)
if j==0{f=u
goto a
}
if j!=t{f=u
goto a
}
v=1
k=i+v
l=h+v
l:n=int32(*_u8(a,uint32(l)))
w=int32(*_u8(a,uint32(k)))
x=base.B2i32(n==w)
if n==0{f=x
goto a
}
y=1
if n==w{k=k+y
l=l+y
goto l
}
f=x
a:if f==0{goto d
}
if b!=216{goto m
}
n:Q= *_i32(a,uint32(b)+uint32(_consts[49]))
*_i32(a,uint32(l0)+12)=Q
o:g=0
b:return g
e:s=c
goto f
g:d=s
goto h
d:D=b+24
if D!=264{b=D
goto i
}
goto o
j:G= *_i32(a,uint32(d))
h=G
goto k
m:o=1
z=Fn3919(m,r,i,e)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if z==0{g=o
goto b
}
I= *_i32(a,uint32(z)+28)
*_i32(a,uint32(l0)+56)=I
J= *_i32(a,uint32(b)+uint32(_consts[50]))
A= *_i32(a,uint32(b)+uint32(_consts[51]))
B=Fn3921(m,r,J,e+(A^-1))
a=m.M
K=m.ExcPending
if K!=0{goto c
}
if B==0{g=o
goto b
}
L= *_i32(a,uint32(B)+28)
*_i32(a,uint32(l0)+4)=L
N= *_i32(a,uint32(b)+uint32(_consts[52]))
C=Fn4326(m,E,N,A)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if C==0{g=o
goto b
}
P= *_i32(a,uint32(C)+28)
*_i32(a,uint32(l0)+8)=P
goto n
c:return 0
}
func Fn4949(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,c,b,k,l,n,f,o,p,q,d,e,r,s,t int32
var u,v,w,x,y,g,z,A,B,h,C,D,E,F int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto d
}
f=0
e:o=Fn11539(m,k,f,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(e))
g= *_i32(a,uint32(y))
if g==0{goto h
}
h= *_i32(a,uint32(g))
C= *_i32(a,uint32(h)+864)
D= *_i32(a,uint32(C)+68)
E=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(E)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+32)=A
Fn13876(m,0,9022407,c+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn4961(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,c,b,k,l,n,f,o,p,q,d,e,r,s,t int32
var u,v,w,x,y,g,z,A,B,h,C,D,E,F int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto d
}
f=0
e:o=Fn11539(m,k,f,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(e))
g= *_i32(a,uint32(y))
if g==0{goto h
}
h= *_i32(a,uint32(g))
C= *_i32(a,uint32(h)+864)
D= *_i32(a,uint32(C)+132)
E=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(E)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+32)=A
Fn13876(m,0,9022407,c+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn5018(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,c,b,k,l,n,f,o,p,q,d,e,r,s,t int32
var u,v,w,x,y,g,z,A,B,h,C,D,E,F int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto d
}
f=0
e:o=Fn11539(m,k,f,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(e))
g= *_i32(a,uint32(y))
if g==0{goto h
}
h= *_i32(a,uint32(g))
C= *_i32(a,uint32(h)+864)
D= *_i32(a,uint32(C)+128)
E=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(E)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+32)=A
Fn13876(m,0,9022407,c+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn5062(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,d,w,l,n,x,e,y,z,A,B,o,p,q,f int32
var g,c,C,D,E,r,F,G,H,I,J,K,L,N,O,s int32
var h,t,i,u,j,k int32
var P int64
_=J
v=m.G0
b=v-32
m.G0=b
d= *_i32(a,uint32(l0))
if d!=0{goto d
}
e:l= -1
if l2!=0{k=l
goto b
}
n=0
Fn13876(m,n,8505515,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=l
b:m.G0=b+32
return k
f:e= *_i32(a,uint32(d))
if e!=0{goto g
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
c:k=0
goto b
d:w= *_i32(a,uint32(d)+8)
if 1<uint32(w){goto f
}
goto e
a:return 0
g:y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=y
A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A))
o= *_i32(a,uint32(B)+136)
p=b+28
if p!=0{goto h
}
q=o+548
i:f= *_i32(a,uint32(o+524))
*_i32(a,uint32(q))=f
if f!=0{goto j
}
g=0
k:if g==0{goto c
}
c=g
l:C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=C
P=int64(*_u32(a,uint32(c)+12))
Fn11550(m,b+8,8699358,5,P)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r=8
Fn11555(m,b+r,8891539,r,c+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c))
Fn11555(m,b+8,8649546,5,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
J=Fn13301(m,I,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L))
O= *_i32(a,uint32(N)+136)
s=b+28
if s!=0{goto m
}
h=O+548
n:t= *_i32(a,uint32(h))
if t==0{goto o
}
i= *_i32(a,uint32(t))
*_i32(a,uint32(h))=i
if i!=0{goto p
}
u=0
q:j=u
r:if j!=0{c=j
goto l
}
goto c
h:q=p
goto i
j:g=f+8
goto k
m:h=s
goto n
o:j=0
goto r
p:u=i+8
goto q
}
func Fn5164(m*base.Module,l0 int32){a:=m.M
var q,e,g,r,f,b,h,s,i,t,c,j,u,k,v,d int32
var l,w,n,x,o,y,z,A,p int32
q= *_i32(a,uint32(l0)+304)
if q!=0{goto e
}
f:return
e:e=8
g=0
g:r= *_i32(a,uint32(l0)+312)
f=r+e
b= *_i32(a,uint32(f-8))
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto b
}
s= *_i32(a,uint32(b))
i=s-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if h&128!=0{goto h
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:c= *_i32(a,uint32(f-4))
j= *_i32(a,uint32(c)+4)
if j&64!=0{goto c
}
u= *_i32(a,uint32(c))
k=u-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
if j&128!=0{goto i
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:d= *_i32(a,uint32(f))
l= *_i32(a,uint32(d)+4)
if l&64!=0{goto d
}
w= *_i32(a,uint32(d))
n=w-1
*_i32(a,uint32(d))=n
if n!=0{goto d
}
if l&128!=0{goto j
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d:o=g+1
y= *_i32(a,uint32(l0)+304)
if uint32(o)<uint32(y){e=e+16
g=o
goto g
}
z= *_i32(a,uint32(l0)+312)
Fn11415(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=0
*_i32(a,uint32(l0)+304)=p
*_i32(a,uint32(l0)+312)=p
goto f
h:Fn38023(m,b)
a=m.M
goto b
a:return
i:Fn38023(m,c)
a=m.M
goto c
j:Fn38023(m,d)
a=m.M
goto d
}
func Fn5255(m*base.Module,l0 int32)int32{a:=m.M
var y,z,n,o,d,A int64
var B,C,e,D,E,F,G,c,H,p,q,b,f,I,g,h int32
var i,r,s,t,j,u,k,v,l,w,J,x,K int32
y= *_i64(a,uint32(l0)+8)
if y==0{goto e
}
f:C=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if C!=1{goto g
}
e= *(*int32)(unsafe.Add(a,_consts[55]))
D= *_i32(a,uint32(e)+152)
if uint32(D)<=uint32(l0){goto h
}
i:n= *_i64(a,uint32(l0)+8)
if n==0{goto j
}
c=e
d=n
k:H= *_i32(a,uint32(c)+144)
p= *_i32(a,uint32(c+H&base.I32_wrap_i64(d))+168)
if p==0{goto l
}
q=p
m:b=c+144+q<<3
A= *_i64(a,uint32(b)+8)
if A!=d{goto a
}
f= *_i32(a,uint32(b)+16)
I= *_i32(a,uint32(l0)+16)
if f!=I{goto a
}
g=0
if f==g{k=g
goto b
}
h=b+20
i=l0+20
r=f
n:s=int32(*_u8(a,uint32(h)))
t=int32(*_u8(a,uint32(i)))
if s==t{goto o
}
k=s-t
b:if k==0{l=b
goto c
}
a:v= *_i32(a,uint32(b-4))
if v!=0{q=v
goto m
}
return l0
e:B= *_i32(a,uint32(l0)+16)
z=Fn13773(m,l0+20,B)
a=m.M
*_i64(a,uint32(l0)+8)=z
goto f
g:return l0
c:w= *_i32(a,uint32(l0)+4)
if w&64!=0{goto d
}
J= *_i32(a,uint32(l0))
x=J-1
*_i32(a,uint32(l0))=x
if x!=0{goto d
}
if w&128!=0{goto p
}
Fn11415(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto q
}
d:return l
h:E= *_i32(a,uint32(e)+156)
if uint32(l0)<uint32(E){l=l0
goto c
}
goto i
j:F= *_i32(a,uint32(l0)+16)
o=Fn13773(m,l0+20,F)
a=m.M
*_i64(a,uint32(l0)+8)=o
G= *(*int32)(unsafe.Add(a,_consts[55]))
c=G
d=o
goto k
l:return l0
o:j=1
u=r-j
if u!=0{h=h+j
i=i+j
r=u
goto n
}
k=g
goto b
p:Fn38023(m,l0)
a=m.M
return l
q:return 0
}
func Fn5259(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,c,s,t,g,j,u,v,k,h,b,w,x,l int32
var y,d,e,z,n,A,i,B,C,o,D,f,E int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
c=r-4096
m.G0=c
s= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[s].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[57]))
if c==0{goto f
}
u=Fn37997(m,g)
a=m.M
if 4096<uint32(u+1){goto g
}
v=Fn37991(m,c,g)
a=m.M
k=v
h:h=k
d:b= *(*int32)(unsafe.Add(a,_consts[59]))
if h!=0{goto i
}
if b==0{goto j
}
i=0
B=int32(*_u8(a,uint32(b)+4))
if B&64!=0{f=i
goto b
}
C= *_i32(a,uint32(b))
o=C-1
*_i32(a,uint32(b))=o
if o!=0{f=i
goto b
}
Fn11415(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=i
b: *(*int32)(unsafe.Add(a,_consts[59]))=f
j:E=1
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(E)
*(*int32)(unsafe.Add(a,_consts[61]))=0
m.G0=c+4096
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:j=Fn37993(m,g)
a=m.M
if j!=0{k=j
goto h
}
*(*int32)(unsafe.Add(a,_consts[58]))=48
h=0
goto d
g: *(*int32)(unsafe.Add(a,_consts[58]))=68
h=0
goto d
i:if b==0{goto c
}
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto c
}
x= *_i32(a,uint32(b))
l=x-1
*_i32(a,uint32(b))=l
if l!=0{goto c
}
Fn11415(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto k
}
l:A=0
*_u8(a,uint32(d+n))=uint8(A)
f=e
goto b
k:base.MemoryCopy(m,n,c,d)
goto l
}
func Fn5637(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,c,z,o,A,d,B,e,b,C,j,f,D,p,E,k int32
var l,q,r,s,g,t,h,u,F,i,v,w,G,H,n,I int32
var J,K,x,L,N,O,P,Q int32
y=m.G0
c=y-16
m.G0=c
z= *_i32(a,uint32(l0)+28)
if z!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[62]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto f
}
n=b
g:if n==0{goto h
}
J= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,J+20,0,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=c+16
return
e:o=1
Fn11502(m,o,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
i:x=i-4
L= *_i32(a,uint32(x))
N=Fn36689(m,v,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<0{goto j
}
*_i32(a,uint32(l1)+8)=3
goto b
f:j= *_i32(a,uint32(e))
if b==0{i=j
goto d
}
f= *_i32(a,uint32(j)+16)
if f==b{i=j
goto d
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto k
}
s=f
l:g= *_i32(a,uint32(s)+8)
t=base.B2i32(g==b)
if g==b{h=t
goto c
}
if g!=0{s=g
goto l
}
h=t
c:u=h
m:if u==0{goto n
}
F= *_i32(a,uint32(e))
i=F
d:v= *_i32(a,uint32(i-8))
if v!=0{goto i
}
w=0
Fn13876(m,w,9048890,w)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
n:H= *(*int32)(unsafe.Add(a,_consts[62]))
n=H
goto g
k:p= *_i32(a,uint32(f)+312)
if p==0{goto o
}
E= *_i32(a,uint32(f)+328)
k=E
l=p-1
p:q= *_i32(a,uint32(k))
r=base.B2i32(q==b)
if q==b{h=r
goto c
}
if l!=0{k=k+4
l=l-1
goto p
}
h=r
goto c
o:u=0
goto m
h:Fn11503(m,9,1,0,18,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
j:P= *_i32(a,uint32(x))
*_i32(a,uint32(c))=P
Fn10898(m,0,2,9097395,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5921(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,d,q,g,h,r,i,f,j,s,t,u,k,v int32
var e,w,b,c,x,l,y int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
p=m.G0
d=p-16
m.G0=d
q=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if q==0{goto c
}
d:s= *(*int32)(unsafe.Add(a,_consts[65]))
t=Fn14089(m,1,s,0,28120268,28120304,4096,d+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[58]))=t
k= *_i32(a,uint32(d)+12)
if k!=0{goto e
}
e=0
f:m.G0=d+16
if e==0{goto g
}
b=Fn37997(m,e)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if b!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
y=0
*_u8(a,uint32(b+l))=uint8(y)
return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
c:g=64
h=m.Gophper.User_ids(m,int32(28120000),g)
a=m.M
r=1
*(*uint8)(unsafe.Add(a,_consts[63]))=uint8(r)
i=0
if i<h{goto j
}
f=i
k:if 64<=f{goto l
}
j=f
m: *(*int32)(unsafe.Add(a,_consts[64]))=j
goto d
j:f=h
goto k
l:j=g
goto m
e:v= *_i32(a,uint32(k))
e=v
goto f
g: *_i32(a,uint32(l1)+8)=2
w= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[66]))=w
return
h:base.MemoryCopy(m,l,e,b)
goto i
}
func Fn5934(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,v,b,w,j,x,c,y,k,l,z,n,d,A,B,o int32
var f,C,p,D,E,g,h,i,q,r,s,t,F,u,G,H int32
var I,J,K,L int32
var N int64
e=0
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=2{goto f
}
c=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y!=6{goto g
}
n= *_i32(a,uint32(c))
if n!=0{d=n
goto c
}
o=0
h:f=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto i
}
p=2
D=Fn11526(m,f,b+8,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto d
}
g=f
h=p
i=0
e:q=i
r=g
s=h
t=9
j:Fn11503(m,t,s,0,q,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
d:u=o+20
G=Fn10878(m,u,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto k
}
I= *_i32(a,uint32(b)+8)
J=Fn14100(m,u,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{goto l
}
*_i32(a,uint32(l1)+8)=3
goto b
f:j=2
Fn11502(m,j,j)
a=m.M
x=m.ExcPending
if x==0{q=e
r=e
s=e
t=1
goto j
}
a:return
c:A= *_i32(a,uint32(d)+16)
B=Fn37997(m,d+20)
a=m.M
if A==B{o=d
goto h
}
g=c
h=1
i=16
goto e
g:k=1
l=Fn11520(m,c,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l!=0{d=l
goto c
}
g=c
h=k
i=16
goto e
i:N= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=N
goto d
k: *_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(l1)+8)=2
L= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[66]))=L
goto b
}
func Fn5990(m*base.Module)float64{a:=m.M
var p,b,q,r,s,k,t,u,v,w,c,d,l,e,f,n int32
var g,h,i,o int32
var x,y,j int64
p=m.G0
b=p-16
m.G0=b
q=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if q==1{goto b
}
*_i64(a,uint32(b)+8)=0
k=8
t=Fn5951(m,b+k,k,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!= -1{goto c
}
y=Fn5991(m,27992962)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=y
d:w=1
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(w)
c=base.I32_wrap_i64(j)
d=base.I32_wrap_i64(int64(uint64(j)>>32))
e:l=base.I32_div_s(d,int32(52774))
e=(d+l*-52774)*40692+l*-3791
if e<0{goto f
}
f=e
g: *(*int32)(unsafe.Add(a,_consts[69]))=f
n=base.I32_div_s(c,int32(53668))
g=(n*-53668+c)*40014+n*-12211
if g<0{goto h
}
h=g
i: *(*int32)(unsafe.Add(a,_consts[68]))=h
m.G0=b+16
i=h-f
if i<=0{goto j
}
o=i
k:return base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(o)),float64(4.656613e-10))
b:r= *(*int32)(unsafe.Add(a,_consts[68]))
s= *(*int32)(unsafe.Add(a,_consts[69]))
c=r
d=s
goto e
a:return float64(0)
c:x= *_i64(a,uint32(b)+8)
j=x
goto d
f:f=e+2147483399
goto g
h:h=g+2147483563
goto i
j:o=i+2147483562
goto k
}
func Fn6352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,s,b,t,k,u,d,v,w,l,n,x,e,f,y,z int32
var o,A,B,C,D,g,h,i,j,E,p int32
var q,F,r int64
c=0
s=m.G0
b=s-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=3{goto d
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto e
}
l=1
n=Fn11520(m,d,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{e=n
goto b
}
g=9
h=d
i=4
j=l
c:Fn11503(m,g,j,0,i,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p= -1
f:m.G0=b+32
return p
d:k=3
Fn11502(m,k,k)
a=m.M
u=m.ExcPending
if u==0{g=1
h=c
i=c
j=c
goto c
}
a:return 0
b:f=l0- -64
y= *_i32(a,uint32(e)+16)
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto g
}
o=2
A=Fn11526(m,f,b+24,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto h
}
F= *_i64(a,uint32(b)+24)
r=F
i: *_i32(a,uint32(b+16))=l0+80
*_i64(a,uint32(b)+8)=r
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=e+20
C=Fn6514(m,l1,l5,l3,l2,8437953,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l4))=C
p=0
goto f
e:w= *_i32(a,uint32(d))
e=w
goto b
g:q= *_i64(a,uint32(f))
*_i64(a,uint32(b)+24)=q
r=q
goto i
h:g=9
h=f
i=0
j=o
goto c
}
func Fn6546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var C,c,D,E,F,i,G,H,I,j,k,J,l,K,L,e int32
var d,f,n,o,p,N,q,r,s,t,g,u,O,v,P,b int32
var w,x,y,z,h,A,B int64
C=m.G0
c=C-4112
m.G0=c
if l4==0{goto e
}
if l2!=42{goto f
}
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=E
i=0
if l3<=0{b=i
goto a
}
w=l3
g:G=Fn6487(m,l1,c+16,4096,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G<0{goto h
}
x=0
e=c+16|1
c:d=e+1
f=int32(*_i8(a,uint32(e)))
n=f&255
if n==32{e=d
goto c
}
if 4294967290<uint32(f-14){e=d
goto c
}
o=1
switch n-43{case 0:p=o
goto d
default:case 2:goto i
}
q=d-1
r=f
s=o
j:t=r-48
if uint32(t)<=9{goto k
}
h=x
l:if s!=0{goto m
}
A=h
n:Fn11565(m,l0,A)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
B=w-1
if B!=0{w=B
goto g
}
b=i
a:m.G0=c+4112
return b
e:if l2==58{goto o
}
if l2!=36{b= -1
goto a
}
o:if 0<=l3{goto p
}
D=int32(*_u8(a,uint32(l1)+186))
if D==1{goto q
}
*_i32(a,uint32(l0)+8)=2
b=0
goto a
p: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=l3
b=0
goto a
q: *_i32(a,uint32(l0)+8)=1
b=0
goto a
f:b= -1
goto a
b:return 0
h:I=int32(*_u8(a,uint32(l0)+9))
if I==0{goto r
}
j= -1
k= *_i32(a,uint32(l0))
J= *_i32(a,uint32(k))
l=J-1
*_i32(a,uint32(k))=l
if l!=0{b=j
goto a
}
K= *_i32(a,uint32(l0))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
b=j
goto a
r:b= -1
goto a
d:N=int32(*_i8(a,uint32(d)))
q=d
r=N
s=p
goto j
i:p=0
goto d
k:g=q+1
u=t
y=x
s:z=y*10-base.I64_extend_i32_u(u)
O=int32(*_i8(a,uint32(g)))
v=O-48
if uint32(v)<10{g=g+1
u=v
y=z
goto s
}
h=z
goto l
m:A=0-h
goto n
}
func Fn6565(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,b,l,n,o,i,c,p,q,r,e,s,t,u,v int32
var w,x,y,z,A,j,B,C,D,d,h,E,f int32
g=0
k=m.G0
b=k-32
m.G0=b
if l1<=g{goto e
}
l=Fn6499(m,l0,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{d=g
goto b
}
o= *_i32(a,uint32(b)+12)
if o!=2{d=g
goto b
}
i=l1
g:c=Fn6501(m,l0,b+4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{f= -1
goto c
}
q=Fn6499(m,l0,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{h=c
goto d
}
e= *_i32(a,uint32(b)+8)
if base.B2i32(0<e)&(e&1)!=0{h=c
goto d
}
if e<0{goto h
}
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=u
Fn6500(m,l0,b+16,e,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn6551(m,b+16,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+4)
Fn11557(m,l2,c,y,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f:Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=i-1
if j==0{goto e
}
B=Fn6499(m,l0,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{d=c
goto b
}
D= *_i32(a,uint32(b)+12)
if D==2{i=j
goto g
}
d=c
b:if d!=0{h=d
goto d
}
f= -1
c:m.G0=b+32
return f
d:Fn11415(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f= -1
goto c
e:f=0
goto c
a:return 0
h:s= *_i32(a,uint32(b)+4)
Fn11551(m,l2,c,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
goto f
}
func Fn7016(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,e,q,c,r,d,s,f int32
var t,u,v,w,x int32
var g,y int64
_=w
h=m.G0
b=h-16
m.G0=b
g= *_i64(a,uint32(l2)+uint32(_consts[70]))
if g<0{goto c
}
l= *_i32(a,uint32(l2)+uint32(_consts[71]))
n=Fn6576(m,l,b,g,l3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(p)+148))
if n!=0{goto d
}
if e&65535!=1{goto e
}
v= *_i32(a,uint32(l2)+uint32(_consts[72]))
w=Fn13301(m,v,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=b+16
return
c:i= *_i32(a,uint32(l2))
j=int32(*_u16(a,uint32(i)+148))
if j!=1{goto f
}
Fn11567(m,l2+81960,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
f: *_i32(a,uint32(l1)+8)=2
goto a
b:return
d:if e&65535!=1{goto g
}
Fn11567(m,l2+81960,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
g: *_i32(a,uint32(l1)+8)=2
goto a
e:c= *_i32(a,uint32(b))
r=int32(*_u8(a,uint32(b)+8))
if r!=10{goto h
}
d= *_i32(a,uint32(c)+8)
s= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=s
*_i32(a,uint32(l1))=d
if f&65280!=0{goto i
}
j:Fn13803(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
h:y= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=c
goto a
i:t= *_i32(a,uint32(d))
*_i32(a,uint32(d))=t+1
goto j
}
func Fn7017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,e,q,f,r,s,t,u int32
var v,w,x,c,y,d,z,g,A,B,C,D,E int32
var F int64
_=D
h=m.G0
b=h-16
m.G0=b
i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=i
k= *_i32(a,uint32(l2)+uint32(_consts[71]))
l= *_i32(a,uint32(l2)+uint32(_consts[70]))
n=Fn6571(m,k,b,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
w= *_i32(a,uint32(l2))
x=int32(*_u16(a,uint32(w)+148))
if x!=1{goto e
}
C= *_i32(a,uint32(l2)+uint32(_consts[72]))
D=Fn13301(m,C,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+16
return
a:return
d:p=int32(*_u8(a,uint32(b)+9))
if p==0{goto c
}
e= *_i32(a,uint32(b))
q= *_i32(a,uint32(e))
f=q-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
r= *_i32(a,uint32(b))
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:t= *_i32(a,uint32(l2))
u=int32(*_u16(a,uint32(t)+148))
if u!=1{goto f
}
Fn11567(m,l2+81960,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
e:c= *_i32(a,uint32(b))
y=int32(*_u8(a,uint32(b)+8))
if y!=10{goto g
}
d= *_i32(a,uint32(c)+8)
z= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1)+4)=z
*_i32(a,uint32(l1))=d
if g&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:F= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=c
goto b
h:A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A+1
goto i
}
func Fn7019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,l,n,o,e,p,f,q,r,s,t,u int32
var v,w,c,x,d,y,g,z,A,B,C,D int32
var E,F int64
_=C
h=m.G0
b=h-16
m.G0=b
i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=i
k= *_i32(a,uint32(l2)+uint32(_consts[71]))
E= *_i64(a,uint32(l2)+uint32(_consts[70]))
l=Fn6581(m,k,b,E)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
v= *_i32(a,uint32(l2))
w=int32(*_u16(a,uint32(v)+148))
if w!=1{goto e
}
B= *_i32(a,uint32(l2)+uint32(_consts[72]))
C=Fn13301(m,B,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
a:return
d:o=int32(*_u8(a,uint32(b)+9))
if o==0{goto c
}
e= *_i32(a,uint32(b))
p= *_i32(a,uint32(e))
f=p-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:s= *_i32(a,uint32(l2))
t=int32(*_u16(a,uint32(s)+148))
if t!=1{goto f
}
Fn11567(m,l2+81960,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
e:c= *_i32(a,uint32(b))
x=int32(*_u8(a,uint32(b)+8))
if x!=10{goto g
}
d= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=d
if g&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:F= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=c
goto b
h:z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=z+1
goto i
}
func Fn7020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,l,n,o,e,p,f,q,r,s,t,u int32
var v,w,c,x,d,y,g,z,A,B,C,D int32
var E,F int64
_=C
h=m.G0
b=h-16
m.G0=b
i=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=i
k= *_i32(a,uint32(l2)+uint32(_consts[71]))
E= *_i64(a,uint32(l2)+uint32(_consts[70]))
l=Fn6583(m,k,b,E)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
v= *_i32(a,uint32(l2))
w=int32(*_u16(a,uint32(v)+148))
if w!=1{goto e
}
B= *_i32(a,uint32(l2)+uint32(_consts[72]))
C=Fn13301(m,B,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
a:return
d:o=int32(*_u8(a,uint32(b)+9))
if o==0{goto c
}
e= *_i32(a,uint32(b))
p= *_i32(a,uint32(e))
f=p-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
q= *_i32(a,uint32(b))
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:s= *_i32(a,uint32(l2))
t=int32(*_u16(a,uint32(s)+148))
if t!=1{goto f
}
Fn11567(m,l2+81960,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
e:c= *_i32(a,uint32(b))
x=int32(*_u8(a,uint32(b)+8))
if x!=10{goto g
}
d= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=d
if g&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:F= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=c
goto b
h:z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=z+1
goto i
}
func Fn7397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,b,r,K,L,c,k,s,N,e,O,t,P,l,n,u int32
var v,w,f,x,g,y,z,Q,R,S,T,U,A,d,o,B int32
var V,h,W,C,X,p,q,D,E,F,i,G,j,H,I,Y int32
var Z,aa int32
J=m.G0
b=J-32
m.G0=b
r=l1+48
K=Fn13251(m,r,9016946,10)
a=m.M
if K!=0{goto a
}
L= *_i32(a,uint32(l1)+312)
if L!=0{goto f
}
g:R= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=R+20
Fn13870(m,2,9432572,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
a:T=Fn13251(m,r,9019857,10)
a=m.M
if T!=0{goto b
}
U= *_i32(a,uint32(l1)+312)
if U!=0{goto h
}
i:Z= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b))=Z+20
Fn13870(m,2,9432687,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto e
}
b:m.G0=b+32
return 0
f:c= *(*int32)(unsafe.Add(a,_consts[73]))
k=0
s=0
j:N= *_i32(a,uint32(l1)+328)
e= *_i32(a,uint32(N+k))
if e==c{goto a
}
O=int32(*_u8(a,uint32(c)+16))
if O&1!=0{goto k
}
w=e
l:f= *_i32(a,uint32(w)+8)
x=base.B2i32(f==c)
if f==c{g=x
goto c
}
if f!=0{w=f
goto l
}
g=x
c:y=g
m:if y!=0{goto a
}
z=s+1
Q= *_i32(a,uint32(l1)+312)
if uint32(z)<uint32(Q){k=k+4
s=z
goto j
}
goto g
k:t= *_i32(a,uint32(e)+312)
if t==0{goto n
}
P= *_i32(a,uint32(e)+328)
l=P
n=t-1
o:u= *_i32(a,uint32(l))
v=base.B2i32(u==c)
if u==c{g=v
goto c
}
if n!=0{l=l+4
n=n-1
goto o
}
g=v
goto c
n:y=0
goto m
e:return 0
h:A=0
d= *(*int32)(unsafe.Add(a,_consts[74]))
o=A
B=A
p:V= *_i32(a,uint32(l1)+328)
h= *_i32(a,uint32(V+o))
if h==d{goto b
}
W=int32(*_u8(a,uint32(d)+16))
if W&1!=0{goto q
}
F=h
r:i= *_i32(a,uint32(F)+8)
G=base.B2i32(i==d)
if i==d{j=G
goto d
}
if i!=0{F=i
goto r
}
j=G
d:H=j
s:if H!=0{goto b
}
I=B+1
Y= *_i32(a,uint32(l1)+312)
if uint32(I)<uint32(Y){o=o+4
B=I
goto p
}
goto i
q:C= *_i32(a,uint32(h)+312)
if C==0{goto t
}
X= *_i32(a,uint32(h)+328)
p=X
q=C-1
u:D= *_i32(a,uint32(p))
E=base.B2i32(D==d)
if D==d{j=E
goto d
}
if q!=0{p=p+4
q=q-1
goto u
}
j=E
goto d
t:H=0
goto s
}
func Fn7442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var j,b,k,l,e,n,c,o,f,p,q,r,s,t,u,g int32
var v,d,w,x,h,y,i int32
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+16)=l1
k=int32(*_u8(a,uint32(l1)+4))
if k&64!=0{goto c
}
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+1
e=262
d: *_i32(a,uint32(b)+24)=e
n=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if n==1{goto e
}
f=1
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(f)
p=Fn12020(m,0,27997080,b,f,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto f
}
s=int32(*_u8(a,uint32(b)+8))
if s!=0{goto b
}
*_i32(a,uint32(b)+8)=1
b:t=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(t)
g:Fn13803(m,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g= -1
v=int32(*_u8(a,uint32(b)+8))
switch v{case 0:i=g
goto h
default:h=g
case 6:goto i
}
j:Fn13803(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=h
h:m.G0=b+32
return i
c:e=6
goto d
e:c=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
o=m.ExcPending
if o==0{goto g
}
a:return 0
f:Fn13803(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
i:d= *_i32(a,uint32(b))
w=int32(*_u8(a,uint32(d)+4))
if w&64==0{goto k
}
l: *_i32(a,uint32(l2))=d
h=0
goto j
k:x= *_i32(a,uint32(d))
*_i32(a,uint32(d))=x+1
goto l
}
func Fn8011(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,c,K,L,N,O,P,Q,R,S,n,u,T,z,f,U int32
var V,b,v,e,o,W,X,Y,Z,A,w,p,aa,ab,ac,ad int32
var B,x,q,ae,af,ag,ah,C,y,D,d,ai,j,g,aj,r int32
var ak,al,am,E,F,an,k,h,ao,s,ap,aq,ar,G,as,at int32
var au,av,aw,ax,ay,H,az,l,i,aA,t,aB,aC,aD,I int32
var aE,aF,aG,aH,aI,aJ,aK,aL int64
_=at
J=m.G0
c=J-1136
m.G0=c
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
L=Fn11538(m,K,8635180,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L== -1{goto d
}
Q= *_i32(a,uint32(c)+8)
if Q!=1184{goto e
}
n=c+16
u= *_i32(a,uint32(c)+12)
T=m.G0
z=32
f=T-z
m.G0=f
Fn37028(m,f,z)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V=m.G0
b=V-1664
m.G0=b
Fn36937(m,b+128,u)
a=m.M
v=0
f:e= -1
o=b+128+v
W=int32(*_u16(a,uint32(o)))
if 3328<uint32(W){d=e
goto a
}
X=int32(*_u16(a,uint32(o+2)))
if 3328<uint32(X){d=e
goto a
}
Y=int32(*_u16(a,uint32(o+4)))
if 3328<uint32(Y){d=e
goto a
}
Z=int32(*_u16(a,uint32(o+6)))
if 3328<uint32(Z){d=e
goto a
}
A=v+8
if A!=512{v=A
goto f
}
w=0
g:p=b+128+w
aa=int32(*_u16(a,uint32(p+512)))
if 3328<uint32(aa){d=e
goto a
}
ab=int32(*_u16(a,uint32(p+514)))
if 3328<uint32(ab){d=e
goto a
}
ac=int32(*_u16(a,uint32(p+516)))
if 3328<uint32(ac){d=e
goto a
}
ad=int32(*_u16(a,uint32(p+518)))
if 3328<uint32(ad){d=e
goto a
}
B=w+8
if B!=512{w=B
goto g
}
x=0
h:q=b+128+x
ae=int32(*_u16(a,uint32(q+1024)))
if 3328<uint32(ae){d=e
goto a
}
af=int32(*_u16(a,uint32(q+1026)))
if 3328<uint32(af){d=e
goto a
}
ag=int32(*_u16(a,uint32(q+1028)))
if 3328<uint32(ag){d=e
goto a
}
ah=int32(*_u16(a,uint32(q+1030)))
if 3328<uint32(ah){d=e
goto a
}
C=x+8
if C!=512{x=C
goto h
}
aE= *_i64(a,uint32(f)+24)
*_i64(a,uint32(b)+88)=aE
aF= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+80)=aF
aG= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+72)=aG
aH= *_i64(a,uint32(f))
*_i64(a,uint32(b)+64)=aH
Fn36929(m,b+96,u)
a=m.M
y=b- -64
Fn36930(m,b,y,64)
a=m.M
Fn36938(m,c+48,y,u,b+32)
a=m.M
aI= *_i64(a,uint32(b)+24)
*_i64(a,uint32(n)+24)=aI
aJ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(n)+16)=aJ
aK= *_i64(a,uint32(b)+8)
*_i64(a,uint32(n)+8)=aK
aL= *_i64(a,uint32(b))
*_i64(a,uint32(n))=aL
D=64
Fn37037(m,y,D)
a=m.M
Fn37037(m,b,D)
a=m.M
d=0
a:m.G0=b+1664
ai=m.G0
j=ai-16
*_i32(a,uint32(j)+12)=f
g=0
i:aj= *_i32(a,uint32(j)+12)
r=0
*_u8(a,uint32(aj+g))=uint8(r)
ak= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ak+g+1))=uint8(r)
al= *_i32(a,uint32(j)+12)
*_u8(a,uint32(al+g+2))=uint8(r)
am= *_i32(a,uint32(j)+12)
*_u8(a,uint32(am+g+3))=uint8(r)
E=g+4
if 32!=E{g=E
goto i
}
m.G0=f+32
if d!=0{goto j
}
av=Fn13254(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=av
Fn11572(m,l1,c+48,1088)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
Fn11572(m,l1,c+16,32)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
H=16
az=m.G0
l=az-H
*_i32(a,uint32(l)+12)=c+H
i=0
k:aA= *_i32(a,uint32(l)+12)
t=0
*_u8(a,uint32(aA+i))=uint8(t)
aB= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aB+i+1))=uint8(t)
aC= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aC+i+2))=uint8(t)
aD= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aD+i+3))=uint8(t)
I=i+4
if 32!=I{i=I
goto k
}
c:m.G0=c+1136
return
b:return
d:O= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto c
e:R= *(*int32)(unsafe.Add(a,_consts[76]))
Fn11514(m,R,1,8839067,0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto c
j:F=16
an=m.G0
k=an-F
*_i32(a,uint32(k)+12)=c+F
h=0
l:ao= *_i32(a,uint32(k)+12)
s=0
*_u8(a,uint32(ao+h))=uint8(s)
ap= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ap+h+1))=uint8(s)
aq= *_i32(a,uint32(k)+12)
*_u8(a,uint32(aq+h+2))=uint8(s)
ar= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ar+h+3))=uint8(s)
G=h+4
if 32!=G{h=G
goto l
}
as= *(*int32)(unsafe.Add(a,_consts[76]))
at=Fn11970(m,as,8647430,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto c
goto c
}
func Fn8012(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,t,u,c,v,g int32
var w,x,y,z,e,d,A,f,B,C,D,h,E,F,G,H int32
var I int32
_=G
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
k=Fn11538(m,j,8549570,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
p= *_i32(a,uint32(b)+20)
if p!=1088{goto d
}
s= *_i32(a,uint32(b)+16)
if s!=2400{goto e
}
c=Fn11440(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
w= *_i32(a,uint32(b)+28)
x= *_i32(a,uint32(b)+24)
y=Fn36939(m,g,w,x)
a=m.M
if y!=0{goto f
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
I=0
*_u8(a,uint32(c)+52)=uint8(I)
b:m.G0=b+32
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[17]))
Fn7880(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:q= *(*int32)(unsafe.Add(a,_consts[76]))
Fn11514(m,q,1,8839181,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:t= *(*int32)(unsafe.Add(a,_consts[76]))
Fn11514(m,t,2,8838798,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:z=m.G0
e=z-16
*_i32(a,uint32(e)+12)=g
d=0
g:A= *_i32(a,uint32(e)+12)
f=0
*_u8(a,uint32(A+d))=uint8(f)
B= *_i32(a,uint32(e)+12)
*_u8(a,uint32(B+d+1))=uint8(f)
C= *_i32(a,uint32(e)+12)
*_u8(a,uint32(C+d+2))=uint8(f)
D= *_i32(a,uint32(e)+12)
*_u8(a,uint32(D+d+3))=uint8(f)
h=d+4
if 32!=h{d=h
goto g
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[76]))
G=Fn11970(m,F,8647430,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
goto b
}
func Fn8187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,h,i,o,p,c,e,d,q,r,s,t,u,v,w,x int32
var j,y,z,A,b,f,B,C,g int32
var k,l int64
n= *_i32(a,uint32(l0)+72)
h=n
e:i=1
o=Fn8176(m,l0,i,base.I64_extend_i32_u(base.B2i32(h!=0)),i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{g= -1
goto d
}
c= *_i32(a,uint32(l0)+72)
e=c+20
k= *_i64(a,uint32(l0)+24)
d= *_i32(a,uint32(c)+16)
if d==0{goto c
}
l=9
if k&l!=l{goto b
}
switch d-1{case 0:goto f
case 1:goto g
default:}
b:t=Fn11472(m,e,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(l0)+64))
if v!=0{goto h
}
i:x= *_i32(a,uint32(l0)+40)
j=Fn8846(m,x,l1,l2,l3,d,t)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j==0{goto j
}
b=j
k: *_i32(a,uint32(l0)+64)=775
*_i32(a,uint32(l0)+56)=b
f=0
if l4==f{g=f
goto d
}
B= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l4)+8)=775
*_i32(a,uint32(l4)+4)=B
*_i32(a,uint32(l4))=b
C= *_i32(a,uint32(b))
*_i32(a,uint32(b))=C+1
g=f
d:return g
a:return 0
c:if k&4!=0{h=c
goto e
}
goto b
f:s=int32(*_u8(a,uint32(e)))
if s!=10{goto b
}
goto c
g:q=int32(*_u8(a,uint32(e)))
if q!=13{goto b
}
r=int32(*_u8(a,uint32(c)+21))
if r==10{goto c
}
goto b
h:Fn13803(m,l0+56)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+64)=0
goto i
j:z=Fn8847(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z
goto k
}
func Fn8278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,c,n,o,d,g,p,h,q,i,j,r,s,k,e,t int32
var u,v,w,x,y,z,A,b int32
var B,C,f,D int64
_=y
l=m.G0
c=l-16
m.G0=c
if l2!=3{goto c
}
n=Fn8282(m,l0,l1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto c
}
b=28089048
b:m.G0=c+16
return b
c:d= *_i32(a,uint32(l0)+16)
g= *(*int32)(unsafe.Add(a,_consts[77]))
if d==g{goto d
}
p= *_i32(a,uint32(d)+288)
h= *_i32(a,uint32(p))
q= *_i32(a,uint32(h)+12)
if g==q{goto d
}
if l1!=0{goto f
}
*_i32(a,uint32(c)+8)=1
i=c
g:j=0
Fn12023(m,h,l0,d,l3,1,i,j,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l3)+8))
if s!=0{goto h
}
k=28089048
i:b=k
goto b
a:return 0
d:if l1==0{goto j
}
u=int32(*_u8(a,uint32(l1)+8))
if u==4{goto k
}
C=Fn8268(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[17]))
if w==0{f=C
goto e
}
b=0
goto b
f:i=l1
goto g
h:k=l3
goto i
j:e=0
Fn13876(m,e,8423851,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=e
goto b
e:D= *_i64(a,uint32(l0-32))
if uint64(D)<=uint64(f){goto l
}
A= *_i32(a,uint32(l0-24))
b=A+base.I32_wrap_i64(f)<<4
goto b
k:B= *_i64(a,uint32(l1))
f=B
goto e
l:x= *(*int32)(unsafe.Add(a,_consts[78]))
y=Fn11970(m,x,8961318,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
}
func Fn8758(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,o,f,p,q,d,g,r,b,h,s,i,t,u,c,j int32
var v,k,w,l,x,n,y,z int32
e= *_i32(a,uint32(l0))
if e!=0{goto d
}
e:z=0
*_u8(a,uint32(l0)+16)=uint8(z)
return
d:Fn13313(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f= *_i32(a,uint32(l0))
if l1!=0{goto f
}
Fn11415(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g: *_i32(a,uint32(l0))=0
q= *_i32(a,uint32(l0)+8)
if q!=0{goto h
}
i:n= *_i32(a,uint32(l0)+4)
if l1!=0{goto j
}
Fn11415(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k: *_i32(a,uint32(l0)+4)=0
goto e
a:return
f:Fn38023(m,f)
a=m.M
goto g
h:d=4
g=0
l:r= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(r+d-4))
h= *_i32(a,uint32(b)+4)
if h&64!=0{goto b
}
s= *_i32(a,uint32(b))
i=s-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
if h&128!=0{goto m
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(u+d))
j= *_i32(a,uint32(c)+4)
if j&64!=0{goto c
}
v= *_i32(a,uint32(c))
k=v-1
*_i32(a,uint32(c))=k
if k!=0{goto c
}
if j&128!=0{goto n
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:l=g+1
x= *_i32(a,uint32(l0)+8)
if uint32(l)<uint32(x){d=d+8
g=l
goto l
}
goto i
m:Fn38023(m,b)
a=m.M
goto b
n:Fn38023(m,c)
a=m.M
goto c
j:Fn38023(m,n)
a=m.M
goto k
}
func Fn8784(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,w,b,h,x,i,y,d,z,j,k,A,l,c,B,C int32
var n,o,p,q,r,s,D,e,E,t,F,G,H,u,f,I int32
var J,v,K int32
_=J
g=0
w=m.G0
b=w-16
m.G0=b
h=1
x= *_i32(a,uint32(l0)+28)
if x!=h{goto f
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z!=6{goto g
}
l= *_i32(a,uint32(d))
if l!=0{c=l
goto c
}
e=0
h:E=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if E==0{goto i
}
G= *_i32(a,uint32(e)+16)
if 4096<=uint32(G){goto j
}
u=2
f=Fn8785(m,e+20,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=base.B2i32(f== -1)
if f== -1{goto k
}
v=3
l: *_i32(a,uint32(l1)+8)=v
if f== -1{goto b
}
K=1
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(K)
b:m.G0=b+16
return
d:Fn11503(m,r,q,0,s,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
f:i=1
Fn11502(m,i,i)
a=m.M
y=m.ExcPending
if y==0{p=g
q=g
r=h
s=0
goto d
}
a:return
e:p=d
q=n
r=o
s=16
goto d
c:B= *_i32(a,uint32(c)+16)
C=Fn37997(m,c+20)
a=m.M
if B==C{e=c
goto h
}
n=1
o=9
goto e
g:j=1
k=Fn11520(m,d,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{c=k
goto c
}
n=j
o=9
goto e
i:t=0
Fn10898(m,t,2,9066688,t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(b))=4096
Fn10898(m,0,2,8554073,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:v=u
goto l
}
func Fn8848(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,t,b,h,u,i,v,e,w,j,k,x,y,f,z,l int32
var A,n,o,p,q,r,B,C,D,E,F,c,d,G,s,H int32
g=0
t=m.G0
b=t-4096
m.G0=b
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto c
}
e=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w!=6{goto d
}
y= *_i32(a,uint32(e))
f=y
e:z= *_i32(a,uint32(f)+16)
l=f+20
A=Fn37997(m,l)
a=m.M
if z==A{goto f
}
n=1
g:o=e
p=9
q=n
r=16
h:Fn11503(m,p,q,0,r,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+4096
return
f:C=Fn13814(m,l,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
goto b
c:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{o=g
p=h
q=g
r=0
goto h
}
a:return
d:j=1
k=Fn11520(m,e,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{f=k
goto e
}
n=j
goto g
i:E=Fn10881(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto j
}
c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
s=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
H=0
*_u8(a,uint32(c+s))=uint8(H)
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
k:base.MemoryCopy(m,s,b,c)
goto l
}
func Fn9059(m*base.Module,l0 int32){a:=m.M
var f,c,g,p,q,d,h,r,e,i,b,s,t,u,j,v int32
var w,k,x,y,z,l,n,A,o,B,C,D,E int32
_=t
f=l0-12
c= *_i32(a,uint32(f))
if c==0{goto b
}
g= *_i32(a,uint32(c)+20)
if g==0{goto b
}
p= *_i32(a,uint32(c)+8)
q= *_i32(a,uint32(c)+16)
d=q
h=g
e:r=int32(*_u8(a,uint32(d+8)))
if r!=0{goto f
}
g:l=h-1
if l!=0{d=d+(32-p<<2&16)
h=l
goto e
}
b:n= *_i32(a,uint32(l0-16))
if n!=0{goto h
}
i:o= *_i32(a,uint32(f))
if o!=0{goto j
}
c:Fn13600(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
f:e= *_i32(a,uint32(d))
i=e-8
b= *_i32(a,uint32(i))
if b==0{goto d
}
*_i32(a,uint32(i))=0
s= *_i32(a,uint32(b)+164)
t=Fn13312(m,s,base.I64_rotl(base.I64_extend_i32_u(e-56),int64(61)))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j= *_i32(a,uint32(b)+164)
v= *_i32(a,uint32(j)+24)
if v!=0{goto d
}
Fn13313(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k= *_i32(a,uint32(b)+164)
x=int32(*_u8(a,uint32(b)+80))
if x&1!=0{goto k
}
Fn11415(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l: *_i32(a,uint32(b)+164)=0
d: *_i64(a,uint32(e-16))= -4294967296
z=0
*_u8(a,uint32(e-24))=uint8(z)
goto g
a:return
k:Fn38023(m,k)
a=m.M
goto l
h:Fn11104(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto i
j:Fn13313(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f))
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn9122(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,i,t,j,u,f,v,k,w,x,l,n,o,p,y int32
var z,d,b,A,B,g,C int32
var q,D,e,h,r int64
s=m.G0
c=s-16
m.G0=c
i=1
t= *_i32(a,uint32(l0)+28)
if t!=i{goto c
}
f=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto d
}
k=1
w=Fn11526(m,f,c+8,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
l=k
n=f
o=9
f:p=0
Fn11503(m,o,l,p,p,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g:m.G0=c+16
return
b:if e==0{goto h
}
z=base.I32_div_u_s((66-base.I32_wrap_i64(base.I64_clz(e)))&255,int32(3))
d=z
i:b=Fn11462(m,(d+28)&248)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
B=0
*_u8(a,uint32(d+b)+20)=uint8(B)
g=d+19
h=e
j:C=int32(*_u8(a,uint32(base.I32_wrap_i64(h)&7)+uint32(_consts[81])))
*_u8(a,uint32(g+b))=uint8(C)
r=int64(uint64(h)>>3)
if r!=0{g=g-1
h=r
goto j
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
goto g
e:D= *_i64(a,uint32(c)+8)
e=D
goto b
c:j=1
Fn11502(m,j,j)
a=m.M
u=m.ExcPending
if u==0{l=0
n=0
o=i
goto f
}
a:return
d:q= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=q
e=q
goto b
h:d=1
goto i
}
func Fn9243(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,x,k,y,e,z,A,l,n,B,o,p,q,r,C int32
var f,c,b,D,s,d,t,g,u,E,h,F,v,G,H,w int32
i=0
j=1
x= *_i32(a,uint32(l0)+28)
if x!=j{goto c
}
e=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto d
}
l=1
n=Fn11520(m,e,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n!=0{f=n
goto b
}
o=e
p=9
q=l
r=4
e:Fn11503(m,p,q,0,r,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
b:c= *_i32(a,uint32(f)+16)
b=Fn11465(m,c,2,24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
s=c<<1
*_i32(a,uint32(b)+16)=s
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if c!=0{goto f
}
g:G=0
*_u8(a,uint32(b+20+s))=uint8(G)
*_i32(a,uint32(l1))=b
H= *_i32(a,uint32(b)+4)
if H&64!=0{goto h
}
w=262
i: *_i32(a,uint32(l1)+8)=w
return
c:k=1
Fn11502(m,k,k)
a=m.M
y=m.ExcPending
if y==0{o=i
p=j
q=i
r=0
goto e
}
a:return
d:A= *_i32(a,uint32(e))
f=A
goto b
f:d=b+21
t=c
g=f+20
j:u=int32(*_u8(a,uint32(g)))
E=int32(*_u8(a,uint32(u&15)+uint32(_consts[82])))
*_u8(a,uint32(d))=uint8(E)
h=1
F=int32(*_u8(a,uint32(int32(uint32(u)>>4))+uint32(_consts[82])))
*_u8(a,uint32(d-h))=uint8(F)
v=t-h
if v!=0{d=d+2
t=v
g=g+h
goto j
}
goto g
h:w=6
goto i
}
func Fn9321(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,x,g,y,d,z,A,h,i,B,b,e,C,D,j,k int32
var E,l,n,o,p,q,r,F,f,s,G,t,H,I,u,v int32
var J,K,w int32
c=0
x= *_i32(a,uint32(l0)+28)
if x!=2{goto c
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto d
}
h=1
i=Fn11520(m,d,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i==0{l=d
n=h
goto e
}
b=i
f:e=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==6{goto g
}
j=2
k=Fn11520(m,e,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{f=k
goto b
}
l=e
n=j
e:o=4
p=l
q=n
r=9
h:Fn11503(m,r,q,0,o,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
b:s= *_i32(a,uint32(b)+16)
if s==0{goto i
}
t= *_i32(a,uint32(f)+16)
if t==0{goto j
}
u=20
v=Fn9322(m,b+u,s,f+u,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1))=v
K= *_i32(a,uint32(v)+4)
if K&64!=0{goto k
}
w=262
l: *_i32(a,uint32(l1)+8)=w
return
c:g=2
Fn11502(m,g,g)
a=m.M
y=m.ExcPending
if y==0{o=c
p=c
q=c
r=1
goto h
}
a:return
d:A= *_i32(a,uint32(d))
b=A
goto f
g:D= *_i32(a,uint32(e))
f=D
goto b
i: *_i32(a,uint32(l1)+8)=6
G= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l1))=G
return
j: *_i32(a,uint32(l1))=b
H=int32(*_u8(a,uint32(b)+4))
if H&64==0{I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
k:w=6
goto l
}
func Fn9550(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,f,p,q,r,s,t,c,u,v,g,e int32
var w,x,h,y,z,d,A,B,C,i,j int32
k=m.G0
b=k-48
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)=b+32
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if n==8{goto c
}
f=0
d:p=Fn11539(m,l,f,8603560,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto a
}
r= *_i32(a,uint32(b)+32)
s= *_i32(a,uint32(r))
t= *_i32(a,uint32(b)+44)
c= -32
e:u= *_i32(a,uint32(c)+uint32(_consts[84]))
v=Fn14444(m,t,u)
a=m.M
if v==0{goto f
}
g=c+32
if uint32(g)<=3295{c=g
goto e
}
e=0
g:if e==0{goto h
}
z= *_i32(a,uint32(s-4))
d=Fn9541(m,z,e,b+36)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(b)+36)
switch B{case 0:goto i
case 1:goto j
case 2:goto k
default:}
a:m.G0=b+48
return
c:f=l0+16
goto d
b:return
f:e=c+24002336
goto g
h:w=int32(*_u8(a,uint32(l0)+24))
x= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=x
if w==8{goto l
}
h=2
m:Fn11511(m,h,8759936,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
l:h=1
goto m
k:if d!=0{goto n
}
j=2
o: *_i32(a,uint32(l1)+8)=j
goto a
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(d)
goto a
i: *_i32(a,uint32(l1))=d
C= *_i32(a,uint32(d)+4)
if C&64!=0{goto p
}
i=262
q: *_i32(a,uint32(l1)+8)=i
goto a
p:i=6
goto q
n:j=3
goto o
}
func Fn9649(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,C,o,D,i,E,F,p,q,G,r,s,t,u,H int32
var d,v,I,e,f,J,g,b,j,K,L,N,w,x,y,c int32
var h,O,P,Q,z,A,R,S,k,T,B,U int32
_=P
l=0
n=1
C= *_i32(a,uint32(l0)+28)
if C!=n{goto g
}
i=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==6{goto h
}
p=1
q=Fn11520(m,i,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{d=q
goto e
}
r=9
s=i
t=p
u=4
i:Fn11503(m,r,t,0,u,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:return
e:v=0
I=m.G0
e=I-16
m.G0=e
f=d+20
J= *_i32(a,uint32(d)+16)
g=f+J
if f==v{goto j
}
if g==0{goto k
}
if uint32(g)<=uint32(f){c=1
goto b
}
b=f
l:j=0
K=int32(*_u8(a,uint32(b)))
switch K-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:w=b
goto f
default:c=j
case 4:goto m
}
b:h=c
d:if h==0{goto n
}
z=v
o:m.G0=e+16
if z== -1{goto c
}
A= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(A)+16)
Fn11636(m,R,A,8827907,4,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=B
*_i32(a,uint32(l1)+4)=T
*_i32(a,uint32(l1))=k
if B&65280==0{goto c
}
U= *_i32(a,uint32(k))
*_i32(a,uint32(k))=U+1
goto c
g:o=1
Fn11502(m,o,o)
a=m.M
D=m.ExcPending
if D==0{r=n
s=l
t=l
u=0
goto i
}
a:return
h:F= *_i32(a,uint32(i))
d=F
goto e
j:h=0
goto d
k:h=0
goto d
p:c=x
goto b
f:x=1
y=w+x
if uint32(y)<uint32(g){b=y
goto l
}
goto p
m:if g-b<3{goto q
}
L=int32(*_u8(a,uint32(b)+1))
switch L-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto r
default:c=j
goto b
}
q:h=0
goto d
r:N=int32(*_u8(a,uint32(b)+2))
switch N-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:w=b+2
goto f
default:c=j
goto b
}
n: *_i32(a,uint32(e))=8827907
O= *(*int32)(unsafe.Add(a,_consts[85]))
P=Fn11991(m,O,0,9057210,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
z= -1
goto o
}
func Fn9749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,b,q,f,r,s,t,u,h,i,g,v,j,w int32
var d,x,y,z,A,e,B,C,D,E,k,l,c,F int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
b=1
q= *_i32(a,uint32(l0)+72)
if q==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+48)
if f==0{c=b
goto a
}
r= *_i32(a,uint32(l0))
if r!=0{c=b
goto a
}
s= *_i32(a,uint32(l0)+16)
if s!=0{c=b
goto a
}
t= *_i32(a,uint32(l0)+24)
if t!=0{c=b
goto a
}
u= *_i32(a,uint32(l0)+28)
if u!=0{c=b
goto a
}
h= *_i32(a,uint32(f))
i= *_i32(a,uint32(f)+4)
if uint32(i)<=uint32(h){c=b
goto a
}
g=h
d:v=int32(*_u8(a,uint32(g)))
if v!=58{goto e
}
w= *_i32(a,uint32(l1))
d=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l1,16)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if d!=0{goto f
}
l=0
g:c=l
a:F=m.G0
m.G0=F+32
return c
c:base.Wasm_trap_unreachable()
for{}
e:j=g+1
if i!=j{g=j
goto d
}
c=b
goto a
b:return 0
f:y= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+8)=y
z= *_i32(a,uint32(l0)+76)
if z==1{goto h
}
*_i32(a,uint32(d)+4)=9510093
*_i32(a,uint32(d))=9510092
i: *_i32(a,uint32(l0)+48)=d
k=1
j:l=k
goto g
h:A= *_i32(a,uint32(l1))
e=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l1,1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if e!=0{goto k
}
D= *_i32(a,uint32(l1)+16)
m.T0[D].(func(*base.Module,int32,int32))(m,l1,d)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
k=0
goto j
k:C=46
*_u8(a,uint32(e))=uint8(C)
*_i32(a,uint32(d)+4)=e+1
*_i32(a,uint32(d))=e
goto i
}
func Fn9865(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,b,ab,ac,g,n,c,ad,o,p,G,ae,af,H,i,ag int32
var I,J,q,r,ah,ai,K,aj,ak,L,s,d,al,t,u,N int32
var am,an,O,j,ao,P,Q,v,w,ap,aq,R,ar,as,e,h int32
var x,y,at,au,S,k,av,T,U,z,A,aw,ax,ay,az,aA int32
var f,aB,B,C,V,aC,aD,W,l,aE,X,Y,D,E,aF,aG int32
var Z,aH,aI,F,aJ int32
var aK,aL int64
aa=m.G0
b=aa-32
m.G0=b
ab= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+24)=ab
aK= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(b)+16)=aK
aL= *(*int64)(unsafe.Add(a,_consts[88]))
*_i64(a,uint32(b)+8)=aL
ac= *(*int32)(unsafe.Add(a,_consts[89]))
g=ac
a:n=int32(*_u8(a,uint32(g)))
if n!=37{goto l
}
L=g+1
s=int32(*_u8(a,uint32(g)+1))
switch s-102{case 0:goto m
case 1,2,3,4,5:F=L
goto b
case 6:goto n
default:}
if s==0{goto o
}
if s!=37{F=L
goto b
}
d=b+8
al=37
t= *_i32(a,uint32(d)+4)
if t==0{goto c
}
u= *_i32(a,uint32(d))
if u==0{goto c
}
N=1
if uint32(t-N)<uint32(u+N){goto c
}
am= *_i32(a,uint32(d)+8)
v=am
w=u
g: *_u8(a,uint32(v+w))=uint8(al)
ap= *_i32(a,uint32(d)+8)
aq= *_i32(a,uint32(d))
R=1
ar=0
*_u8(a,uint32(ap+aq+R))=uint8(ar)
as= *_i32(a,uint32(d))
*_i32(a,uint32(d))=as+R
g=g+2
goto a
p:aJ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0))=aJ
m.G0=b+32
return
b:g=F+1
goto a
h:F=g
goto b
l:if n==0{goto p
}
c=b+8
ad=base.I32_extend8_s(n)
o= *_i32(a,uint32(c)+4)
if o==0{goto d
}
p= *_i32(a,uint32(c))
if p==0{goto d
}
G=1
if uint32(o-G)<uint32(p+G){goto d
}
ae= *_i32(a,uint32(c)+8)
q=ae
r=p
i: *_u8(a,uint32(q+r))=uint8(ad)
ah= *_i32(a,uint32(c)+8)
ai= *_i32(a,uint32(c))
K=1
aj=0
*_u8(a,uint32(ah+ai+K))=uint8(aj)
ak= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ak+K
goto h
d:af= *_i32(a,uint32(c)+8)
H=1025
i=Fn38025(m,af,o+H)
a=m.M
*_i32(a,uint32(c)+8)=i
ag= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ag+H
I= *_i32(a,uint32(c))
if I!=0{q=i
r=I
goto i
}
J=0
*_u8(a,uint32(i))=uint8(J)
q=i
r=J
goto i
o:f=b+8
aB=37
B= *_i32(a,uint32(f)+4)
if B==0{goto e
}
C= *_i32(a,uint32(f))
if C==0{goto e
}
V=1
if uint32(B-V)<uint32(C+V){goto e
}
aC= *_i32(a,uint32(f)+8)
D=aC
E=C
j: *_u8(a,uint32(D+E))=uint8(aB)
aF= *_i32(a,uint32(f)+8)
aG= *_i32(a,uint32(f))
Z=1
aH=0
*_u8(a,uint32(aF+aG+Z))=uint8(aH)
aI= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aI+Z
goto h
n: *_i32(a,uint32(b))=l2
Fn9948(m,b+8,9106399,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto q
}
g=g+2
goto a
m:e=b+8
h=Fn37997(m,l1)
a=m.M
x= *_i32(a,uint32(e)+4)
if x==0{goto f
}
y= *_i32(a,uint32(e))
if y==0{goto f
}
if uint32(x-1)<uint32(h+y){goto f
}
at= *_i32(a,uint32(e)+8)
z=at
A=y
k:if h!=0{goto r
}
s:aw= *_i32(a,uint32(e)+8)
ax= *_i32(a,uint32(e))
ay=0
*_u8(a,uint32(aw+ax+h))=uint8(ay)
az= *_i32(a,uint32(e))
*_i32(a,uint32(e))=az+h
g=g+2
goto a
c:an= *_i32(a,uint32(d)+8)
O=1025
j=Fn38025(m,an,t+O)
a=m.M
*_i32(a,uint32(d)+8)=j
ao= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=ao+O
P= *_i32(a,uint32(d))
if P!=0{v=j
w=P
goto g
}
Q=0
*_u8(a,uint32(j))=uint8(Q)
v=j
w=Q
goto g
f:au= *_i32(a,uint32(e)+8)
S=h+1024
k=Fn38025(m,au,x+S)
a=m.M
*_i32(a,uint32(e)+8)=k
av= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=av+S
T= *_i32(a,uint32(e))
if T!=0{z=k
A=T
goto k
}
U=0
*_u8(a,uint32(k))=uint8(U)
z=k
A=U
goto k
r:base.MemoryCopy(m,z+A,l1,h)
goto s
q:return
e:aD= *_i32(a,uint32(f)+8)
W=1025
l=Fn38025(m,aD,B+W)
a=m.M
*_i32(a,uint32(f)+8)=l
aE= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aE+W
X= *_i32(a,uint32(f))
if X!=0{D=l
E=X
goto j
}
Y=0
*_u8(a,uint32(l))=uint8(Y)
D=l
E=Y
goto j
}
func Fn10135(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,y,z,A,B,l,C,D,E,d,f,c int32
var n,o,g,F,p,h,q,G,H,e,r,I,s,i,J,K int32
var j,k,L,N,t,O,P int32
_=L
u=m.G0
b=u-16
m.G0=b
v=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if v&1==0{goto e
}
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
y=Fn11538(m,x,9277428,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if A==1{goto f
}
g:l= *(*int32)(unsafe.Add(a,_consts[92]))
if l!=0{goto h
}
i:D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(D)+24)
d=E+1
f=0
c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+16)=f
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=7757
*_i32(a,uint32(c)+12)=d
n=Fn38022(m,d<<2)
a=m.M
*_i32(a,uint32(c))=n
if f<d{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[92]))=c
h= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(h)+20)
if q!=0{goto l
}
m:Fn9900(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=1
*(*uint8)(unsafe.Add(a,_consts[91]))=uint8(P)
b:m.G0=b+16
return
e:Fn13870(m,2,9572076,0)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
f:Fn13870(m,8,9033672,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto g
h:Fn9893(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:o=d
g=n
n:F=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(g))=F
p=o-1
if p!=0{o=p
g=g+4
goto n
}
goto k
l:G= *_i32(a,uint32(h)+8)
H= *_i32(a,uint32(h)+16)
e=H
r=q
o:I=int32(*_u8(a,uint32(e+8)))
if I==6{goto p
}
c:t=r-1
if t!=0{e=e+(32-G<<2&16)
r=t
goto o
}
goto m
p:s= *_i32(a,uint32(e))
i=s+20
J= *_i32(a,uint32(s)+16)
K=Fn37997(m,i)
a=m.M
j=K+1
k=Fn38022(m,j)
a=m.M
if k==0{goto d
}
if j==0{goto d
}
base.MemoryCopy(m,k,i,j)
d:L=Fn9887(m,c,i,J,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
goto c
}
func Fn10169(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,o,b,p,q,r,s,t,f,g,h,j,u,v,c,w int32
var x,y,z,A,k,d,e,B,l,C,D,E,n int32
i=0
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
p=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if p==1{goto e
}
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
s=Fn11538(m,r,8527539,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto f
}
f=0
g= *(*int32)(unsafe.Add(a,_consts[94]))
if g==0{c=f
goto b
}
h= *_i32(a,uint32(g)+4)
if uint32(h)<=uint32(f){c=f
goto b
}
j=h+ -1
if uint32(h)<=uint32(j){c=f
goto b
}
u= *_i32(a,uint32(g)+12)
v= *_i32(a,uint32(g)+8)
c=u+v*j
b:if c==0{goto c
}
w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(c)+72)
y=Fn10170(m,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
A=1
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(A)
k= *(*int32)(unsafe.Add(a,_consts[95]))
d=Fn37997(m,k)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto g
}
h: *_i32(a,uint32(l1))=e
C=0
*_u8(a,uint32(d+l))=uint8(C)
n=262
i: *_i32(a,uint32(l1)+8)=n
f:m.G0=b+16
return
d:n=2
goto i
e:Fn13870(m,8,9477335,0)
a=m.M
q=m.ExcPending
if q==0{goto d
}
a:return
c:Fn13870(m,8,9034215,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=0
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(E)
goto d
g:base.MemoryCopy(m,l,k,d)
goto h
}
func Fn10293(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,o,p,q,r,s,f,t,e,u,d,c int32
var v,w,g,x,h,i,y,z int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=0
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+8
o=Fn11538(m,n,8635180,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
if q==0{goto e
}
s= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(s-16))
if f==0{goto c
}
t= *_i32(a,uint32(b)+8)
e=Fn15718(m,f,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{goto c
}
d=Fn37997(m,e)
a=m.M
c=Fn11476(m,d,1,24)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto f
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if d!=0{goto g
}
h:x=0
*_u8(a,uint32(d+g))=uint8(x)
h=c
i=262
i: *_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+8)=i
y= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[y].(func(*base.Module,int32))(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11516(m,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c: *_i32(a,uint32(l1)+8)=1
goto b
f:w= *(*int32)(unsafe.Add(a,_consts[12]))
h=w
i=6
goto i
g:base.MemoryCopy(m,g,e,d)
goto h
}
func Fn10298(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,n,o,p,q,r,s,f,t,e,u,d,c int32
var v,w,g,x,h,i,y,z int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=0
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+8
o=Fn11538(m,n,8635180,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
if q==0{goto e
}
s= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(s-16))
if f==0{goto c
}
t= *_i32(a,uint32(b)+8)
e=Fn15719(m,f,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{goto c
}
d=Fn37997(m,e)
a=m.M
c=Fn11476(m,d,1,24)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto f
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if d!=0{goto g
}
h:x=0
*_u8(a,uint32(d+g))=uint8(x)
h=c
i=262
i: *_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+8)=i
y= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[y].(func(*base.Module,int32))(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11516(m,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c: *_i32(a,uint32(l1)+8)=1
goto b
f:w= *(*int32)(unsafe.Add(a,_consts[12]))
h=w
i=6
goto i
g:base.MemoryCopy(m,g,e,d)
goto h
}
func Fn10844(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,c,o,p,q,r,s,d int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,e int32
var I int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
b=h-560
m.G0=b
i= *_i32(a,uint32(l0)+32)
m.T0[i].(func(*base.Module,int32))(m,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(l))
c=m.T0[n].(func(*base.Module,int32,int32)int32)(m,k,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==1{goto e
}
s=int32(*_u8(a,uint32(b)+28))
switch s-254{case 0:goto b
case 1:goto f
default:}
C= *_i32(a,uint32(l1)+556)
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,l1,2027,9431854,8514066)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(b)+28))
*_i32(a,uint32(b))=F
Fn10898(m,0,2,9176516,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:H= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(H)+8)
if e!=0{goto g
}
c:m.G0=b+560
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:p= *_i32(a,uint32(l1)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,l1,2027,9431854,8514066)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:d= *_i32(a,uint32(b)+556)
if d!=0{goto h
}
w= *_i32(a,uint32(l1)+556)
x= *_i32(a,uint32(w))
m.T0[x].(func(*base.Module,int32))(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i:z= *_i32(a,uint32(l2)+24)
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:t= *_i32(a,uint32(l1)+556)
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32,int32,int32,int32))(m,l1,d,b+547,b+34)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
g:m.T0[e].(func(*base.Module,int32))(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn11411(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,E,F,q,j,r,k,l,G,s,H,f,t,u,g int32
var n,I,v,h,J,K,L,N,O,w,P,Q,o,i,R,S int32
var T,p,x,U,V,c,y,W,X,d,e,Y,z,A,Z,aa int32
var B int32
var C int64
_=W
D=m.G0
b=D-1024
m.G0=b
E= *(*int32)(unsafe.Add(a,_consts[97]))
if E==0{goto f
}
g:m.G0=b+1024
return
f:F= *(*int32)(unsafe.Add(a,_consts[98]))
if F!=0{goto h
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
if R==0{goto i
}
S= *(*int32)(unsafe.Add(a,_consts[100]))
T= *(*int32)(unsafe.Add(a,_consts[101]))
p=S
x=T
j:if p!=0{c=p
y=x
goto k
}
i:U= *(*int32)(unsafe.Add(a,_consts[102]))
V= *_i32(a,uint32(U)+44)
c=V
y=0
k:W=Fn37964(m,b,1024,l0,l1)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
d=Fn37997(m,b)
a=m.M
e=Fn11413(m,(d+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
z=e+20
if d!=0{goto l
}
m: *(*int32)(unsafe.Add(a,_consts[103]))=e
A=0
*_u8(a,uint32(d+z))=uint8(A)
Z=int32(*_u8(a,uint32(c)+4))
if Z&64==A{goto n
}
o: *(*int32)(unsafe.Add(a,_consts[104]))=y
*(*int32)(unsafe.Add(a,_consts[105]))=c
B=1
*(*int32)(unsafe.Add(a,_consts[97]))=B
*(*uint8)(unsafe.Add(a,_consts[106]))=uint8(B)
goto g
h:q= *(*int32)(unsafe.Add(a,_consts[107]))
if q!=0{f=q
goto b
}
j=0
r= *(*int32)(unsafe.Add(a,_consts[98]))
if r==j{f=j
goto b
}
k=r
p:l= *_i32(a,uint32(k)+12)
if l!=0{goto q
}
r:s= *_i32(a,uint32(k)+32)
if s!=0{k=s
goto p
}
f=j
b:t=0
C= *(*int64)(unsafe.Add(a,_consts[108]))
if C== -1{goto s
}
i=base.I32_wrap_i64(C)
c:p=f
x=i
goto j
t:H= *_i32(a,uint32(l)+104)
f=H
goto b
q:G=int32(*_u8(a,uint32(l)))
if G!=1{goto t
}
goto r
s:u= *(*int32)(unsafe.Add(a,_consts[98]))
if u==0{o=t
goto e
}
g=u
u:n= *_i32(a,uint32(g)+12)
if n!=0{goto v
}
w:v= *_i32(a,uint32(g)+32)
if v!=0{g=v
goto u
}
o=t
e:i=o
goto c
x:h= *_i32(a,uint32(g))
if h==0{goto y
}
L= *(*int32)(unsafe.Add(a,_consts[17]))
if L==0{goto a
}
N=int32(*_u8(a,uint32(h)+24))
if N!=149{goto a
}
O= *_i32(a,uint32(h)+20)
if O!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[109]))
if w==0{goto a
}
P= *_i32(a,uint32(w)+20)
i=P
goto c
v:I=int32(*_u8(a,uint32(n)))
if I!=1{goto x
}
goto w
y:J= *_i32(a,uint32(n)+68)
K= *_i32(a,uint32(J)+20)
i=K
goto c
a:Q= *_i32(a,uint32(h)+20)
o=Q
goto e
d:return
l:base.MemoryCopy(m,z,b,d)
goto m
n:aa= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aa+1
goto o
}
func Fn11837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,s,f,t,u,e,g,l,b,v,w,x,n,o,p int32
var h,q,r,i,j,k int32
c=0
*_i32(a,uint32(l1))=c
d= *_i32(a,uint32(l0)+16)
if d!=0{goto e
}
f: *_i32(a,uint32(l2))=l0+20
if l3!=0{i=d
j=c
goto a
}
k=c
b:return k
a: *_i32(a,uint32(l3))=i
k=j
goto b
g:f=l0+20
if 3<=uint32(d){goto h
}
i:Fn13870(m,8,8938993,0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
*_i32(a,uint32(l2))=f
if l3!=0{goto d
}
return-1
e:s=int32(*_u8(a,uint32(l0)+20))
if s==0{goto g
}
goto f
j: *_i32(a,uint32(l1))=g
n=b+g+1
o=e-b
p=Fn37982(m,n,0,o)
a=m.M
if p!=0{goto k
}
h=o
l:if h+b+2!=d{goto m
}
q=0
n:r=q+b
*_i32(a,uint32(l2))=f+r+2
if l3==0{k=c
goto b
}
i=e-r
j=c
goto a
d:x= *_i32(a,uint32(l0)+16)
i=x
j= -1
goto a
o:e=d-2
g=l0+21
l=Fn37982(m,g,0,e)
a=m.M
if l!=0{goto p
}
b=e
q:if uint32(b)<uint32(e){goto r
}
s:Fn13870(m,8,8938964,0)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
*_i32(a,uint32(l2))=f
if l3!=0{goto d
}
return-1
h:t=int32(*_u8(a,uint32(l0)+21))
if t!=0{goto o
}
goto i
c:return 0
p:b=l-g
goto q
r:v=int32(*_u8(a,uint32(b+f+1)))
if v==0{goto j
}
goto s
k:h=p-n
goto l
m:q=h+1
goto n
}
func Fn11867(m*base.Module,l0 int32){a:=m.M
var h,i,j,d,k,b,e,l,n,f,o,p,c,q,r,s int32
var t,u,v,w,g,x,y,z,A int32
_=q
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l0==0{goto a
}
d=int32(*_u16(a,uint32(l0)))
switch d-68{case 0:goto f
case 1,2:goto d
case 3:goto g
default:}
if d!=132{goto d
}
k= *_i32(a,uint32(l0)+8)
if k==0{goto a
}
b=l0+12
e=0
h:l= *_i32(a,uint32(b))
Fn11867(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f=e+1
o= *_i32(a,uint32(l0)+8)
if uint32(f)<uint32(o){b=b+4
e=f
goto h
}
a:A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
c:g=int32(*_u16(a,uint32(l0)))
if g==281{goto a
}
if g==542{goto a
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if x!=1{goto a
}
y=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if y&1!=0{goto a
}
Fn13872(m,64,8389880,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:Fn11869(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
g:t= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[101]))=t
Fn11868(m,0,l0,1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[101]))=v
goto c
f:p= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[101]))=p
c=0
q=Fn11864(m,c,l0,c,c,-1)
a=m.M
r=m.ExcPending
if r==0{s= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[101]))=s
goto c
}
b:return
}
func Fn11882(m*base.Module,l0 int32)int32{a:=m.M
var b,z,c,A,f,d,e,g,B,h,i,j,o,p,q,k int32
var r,l,s,t,u,v,C,D,E,F,G,H,n int32
var w,x,y,I int64
b= *(*int32)(unsafe.Add(a,_consts[112]))
w= *_i64(a,uint32(l0)+8)
if w==0{goto d
}
y=w
e:c= *_i32(a,uint32(b)+60)
if 0<c{goto f
}
g:t=c+1
*_i32(a,uint32(b)+60)=t
u= *(*int32)(unsafe.Add(a,_consts[113]))
if uint32(u)<uint32(t){goto h
}
i:F=int32(*_u8(a,uint32(l0)+4))
if F&64==0{goto j
}
k:H= *_i32(a,uint32(b)+80)
*_i32(a,uint32(H+c<<2))=l0
n=c
a:return n<<4+48
d:z= *_i32(a,uint32(l0)+16)
x=Fn13773(m,l0+20,z)
a=m.M
*_i64(a,uint32(l0)+8)=x
y=x
goto e
f:A= *_i32(a,uint32(b)+80)
f=A
d=0
l:e= *_i32(a,uint32(f))
I= *_i64(a,uint32(e)+8)
if I!=y{goto b
}
if l0==e{goto m
}
g= *_i32(a,uint32(e)+16)
B= *_i32(a,uint32(l0)+16)
if g!=B{goto b
}
h=0
if g==h{l=h
goto c
}
i=e+20
j=l0+20
o=g
n:p=int32(*_u8(a,uint32(i)))
q=int32(*_u8(a,uint32(j)))
if p==q{goto o
}
l=p-q
c:if l==0{n=d
goto a
}
b:s=d+1
if c!=s{f=f+4
d=s
goto l
}
goto g
m:n=d
goto a
o:k=1
r=o-k
if r!=0{i=i+k
j=j+k
o=r
goto n
}
l=h
goto c
h:v=u+16
*(*int32)(unsafe.Add(a,_consts[113]))=v
C= *_i32(a,uint32(b)+80)
D=Fn11463(m,C,v<<2)
a=m.M
E=m.ExcPending
if E==0{*_i32(a,uint32(b)+80)=D
goto i
}
return 0
j:G= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=G+1
goto k
}
func Fn12793(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,i,p,q,r,s,b,t,u,v,d,e,w,j,k int32
var x,l,y,z,A,B,f,g,C,n,D,h int32
o=m.G0
c=o-16
m.G0=c
*_i32(a,uint32(l0))=l1
i=l0+4
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(p))
r= *_i32(a,uint32(l0)+40)
s= *_i32(a,uint32(l1)+12)
b=Fn12109(m,i,q,c+12,r+s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b==0{goto d
}
v= *_i32(a,uint32(i))
d= *_i32(a,uint32(v)+12)
e= *_i32(a,uint32(c)+12)
if uint32(e)<=12{goto e
}
j=e-1
k= *_i32(a,uint32(d)+20)
if uint32(k)<=uint32(j){goto f
}
l=j
g:y= *_i32(a,uint32(d)+28)
z=int32(*_u8(a,uint32(y+l*20)+11))
if z&2==0{goto a
}
h:A=Fn12794(m,l0,l1,e,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
h=A
c:m.G0=c+16
return h
b:return 0
d:u= *_i32(a,uint32(l0))
h=u
goto c
a:f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(f))
C= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(b))=g
if n&65280!=0{goto i
}
j:h=l1+28
goto c
e:w= *_i32(a,uint32(d))
if int32(uint32(w)>>(uint(e<<1)%32))&64!=0{goto h
}
goto a
f:x=int32(*_u8(a,uint32(d)+5))
if x&64==0{goto a
}
l=k
goto g
i:D= *_i32(a,uint32(g))
*_i32(a,uint32(g))=D+1
goto j
}
func Fn12815(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,r,s,h,t,u,i,b,d,j,v,w,x int32
var k,l,y,z,A,n,o,B,p,q,C,D int32
var E int64
_,_=w,z
c=1
e=2
f= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l1)+4)
r=int32(*_u8(a,uint32(g)+8))
if int32(uint32(f)>>(uint(r)%32))&c==0{b=c
d=e
goto a
}
if f==512{goto c
}
d:b=0
d=3
a:j=int32(*_u8(a,uint32(l1)+27))
if j!=18{goto e
}
if b==0{goto f
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[114]))
k=x-1
*(*int32)(unsafe.Add(a,_consts[114]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto g
}
h:y=int32(*(*uint8)(unsafe.Add(a,_consts[106])))
if y!=1{p=l
goto b
}
q=l
i:C=Fn12112(m,l0,q)
a=m.M
D=m.ExcPending
if D!=0{goto j
}
return C
c:s= *_i32(a,uint32(g))
E=int64(*_i32(a,uint32(s)+16))
h=Fn13327(m,28094152,E)
a=m.M
if h==0{goto k
}
t= *_i32(a,uint32(h))
u= *_i32(a,uint32(t)+8)
i=u
l:if i==0{b=c
d=e
goto a
}
goto d
k:i=0
goto l
b:return p
m:if b!=0{goto n
}
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[114]))
n=A-1
*(*int32)(unsafe.Add(a,_consts[114]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto o
}
p:B=int32(*(*uint8)(unsafe.Add(a,_consts[106])))
if B==1{q=o
goto i
}
p=o
goto b
e:if j==34{goto m
}
v= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+v)+8)=d
return l1+28
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[114]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[114]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
j:return 0
}
func Fn12921(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,n,o,p,q,r,s,f,t,c,d,u,e int32
var v,w,g,x,y,h int32
var z,i,A int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
j=int32(*_u8(a,uint32(b)+204))
if j&2!=0{goto c
}
Fn13803(m,b+56)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13803(m,b+72)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+12)
q=int32(*_u8(a,uint32(p)+5))
if q&16!=0{goto d
}
e:s= *_i32(a,uint32(l1)+4)
f=l0+s
z= *_i64(a,uint32(f))
t= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+64)=t
*_i64(a,uint32(b)+56)=z
c= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(c))
u= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=e
*_i32(a,uint32(b)+76)=u
*_i32(a,uint32(b)+72)=d
if e&65280!=0{goto f
}
g=e
g:if g&255!=4{goto b
}
i= *_i64(a,uint32(b)+72)
A= *_i64(a,uint32(b)+112)
if i<=A{goto b
}
*_i64(a,uint32(b)+112)=i
b:x=int32(*_u8(a,uint32(l1)+27))
if x!=0{goto h
}
*_i32(a,uint32(b)+104)=0
i: *_i32(a,uint32(l0))=l1
return 1
c:k=Fn12917(m,l0,l1)
a=m.M
l=m.ExcPending
if l==0{return k
}
a:return 0
d:Fn13870(m,8,8990232,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
f:v= *_i32(a,uint32(d))
*_i32(a,uint32(d))=v+1
w=int32(*_u8(a,uint32(b)+80))
g=w
goto g
h:y= *_i32(a,uint32(l1)+12)
h=l0+y
*_i32(a,uint32(b)+104)=h
*_i32(a,uint32(h)+8)=1
goto i
}
func Fn13247(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,s,t,u,v,w,x,i,j,c,k,l,n,f,y,z int32
var A,d,B,g,o,p,q,C,h,r,D,e,E int32
var F int64
b= *_i32(a,uint32(l0)+48)
s=int32(*_u8(a,uint32(b)+64))
if s!=0{goto a
}
t= *_i32(a,uint32(b)+48)
if t==0{goto a
}
u= *_i32(a,uint32(b)+136)
if u!=0{goto a
}
Fn13228(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=int32(*_u8(a,uint32(b)+204))
x=w|4
*_u8(a,uint32(b)+204)=uint8(x)
a:i= *_i32(a,uint32(b)+136)
if i==0{goto e
}
j= *_i32(a,uint32(b)+148)
if j==0{goto f
}
f=j
g:y= *_i32(a,uint32(f)+48)
if y!=0{d=f
goto c
}
z=Fn13227(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=z
c:B=int32(*_u8(a,uint32(d)+80))
if B==0{goto h
}
g=d+72
o= *_i32(a,uint32(d)+80)
if o&65280==0{e=g
goto d
}
if o&255==10{goto i
}
h=g
j:r= *_i32(a,uint32(h))
D= *_i32(a,uint32(r))
*_i32(a,uint32(r))=D+1
e=h
d:E= *_i32(a,uint32(e)+8)
F= *_i64(a,uint32(e))
*_i64(a,uint32(l1))=F
*_i32(a,uint32(l1)+8)=E
return
b:return
e:d=b
goto c
f:c=i
k:k= *_i32(a,uint32(c)+136)
if k!=0{c=k
goto k
}
l= *_i32(a,uint32(c)+148)
if l!=0{goto l
}
m: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
f=c
goto g
l:n=0
*_i32(a,uint32(l)+148)=n
*_i32(a,uint32(c)+148)=n
goto m
h: *_i32(a,uint32(l1)+8)=1
return
i:p= *_i32(a,uint32(g))
q=p+8
C=int32(*_u8(a,uint32(p)+17))
if C==0{e=q
goto d
}
h=q
goto j
}
func Fn13455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,d,i,f,j,k,g,b,x,c,h,e,l,y int32
var n,o,z,p,q,A,r,s,B,t int32
u=int32(*_u8(a,uint32(l1)))
if u==1{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[115]))
i= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d))
if 16<=uint32(i-f){goto c
}
j=32
k=i-d
if uint32(k)<=uint32(j){goto d
}
g=k
e:b=Fn11462(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[115]))=b
*_i32(a,uint32(b)+4)=b+g
*_i32(a,uint32(b))=b+32
c=b+16
a: *_i32(a,uint32(l1)+288)=c
h=0
e=l1+48
l=Fn13251(m,e,8514874,9)
a=m.M
if l!=0{goto g
}
n=h
h: *_i32(a,uint32(c))=n
o=Fn13251(m,e,8531966,12)
a=m.M
if o!=0{goto i
}
p=h
j: *_i32(a,uint32(c)+4)=p
q=Fn13251(m,e,8506144,9)
a=m.M
if q!=0{goto k
}
r=0
l: *_i32(a,uint32(c)+8)=r
s=Fn13251(m,e,8506434,11)
a=m.M
if s!=0{goto m
}
t=h
n: *_i32(a,uint32(c)+12)=t
return 0
b:v=Fn11413(m,16)
a=m.M
w=m.ExcPending
if w==0{c=v
goto a
}
f:return 0
c: *_i32(a,uint32(d))=f+16
c=f
goto a
d:g=j
goto e
g:y= *_i32(a,uint32(l))
n=y
goto h
i:z= *_i32(a,uint32(o))
p=z
goto j
k:A= *_i32(a,uint32(q))
r=A
goto l
m:B= *_i32(a,uint32(s))
t=B
goto n
}
func Fn13557(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,e,U,C,p,V,D,q,E,g,h,F,W,X,G,r int32
var H,s,i,Y,Z,aa,f,c,I,J,t,u,v,ab,K,w int32
var b,ac,j,L,k,N,x,ad,ae,d,y,af,ag,z,O,P int32
var l,Q,n,A,R,ah,o,ai,aj int32
var S,ak,al,B,am int64
_=ak
T=m.G0
e=T-16
m.G0=e
U= *_i32(a,uint32(l0)+128)
if U!=0{goto m
}
n:Y=int32(*_u8(a,uint32(l1)+20))
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1)+16)
if Z==0{goto a
}
Fn13545(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
a:m.G0=e+16
return
o:f= *_i32(a,uint32(i))
c= *_i32(a,uint32(f)+4)
if c&14==0{goto e
}
I= *(*int32)(unsafe.Add(a,_consts[116]))
if I==0{goto p
}
b=I
q:ac= *_i32(a,uint32(f)+20)
if ac==b{goto e
}
if c&8!=0{goto r
}
s:if c&4!=0{goto t
}
ag= *_i32(a,uint32(f)+32)
z= *_i32(a,uint32(ag)+20)
if b==0{goto u
}
O=1
if z==b{A=O
goto g
}
P=z
v:l= *_i32(a,uint32(P)+8)
if l!=0{goto w
}
x:if l!=0{A=O
goto g
}
Q=b
y:n= *_i32(a,uint32(Q)+8)
if z!=n{goto z
}
h:A=base.B2i32(n!=0)
g:R=A
A:if R!=0{o=c
goto b
}
B:Fn13548(m,f,l0,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
goto a
m:C=l0+104
S= *_i64(a,uint32(l1)+8)
if S==0{goto C
}
B=S
D:p= *_i32(a,uint32(C)+16)
V= *_i32(a,uint32(C)+12)
D= *_i32(a,uint32(p+(V|base.I32_wrap_i64(B))<<2))
if D== -1{goto E
}
q=D+p
E= *_i32(a,uint32(q)+24)
if E==l1{s=q
goto i
}
g=q
h=E
F:am= *_i64(a,uint32(g)+16)
if am!=B{goto f
}
if h==0{goto f
}
F= *_i32(a,uint32(h)+16)
W= *_i32(a,uint32(l1)+16)
if F!=W{goto f
}
X=Fn37983(m,h+20,l1+20,F)
a=m.M
if X==0{s=g
goto i
}
f:G= *_i32(a,uint32(g)+12)
if G== -1{goto G
}
r=G+p
H= *_i32(a,uint32(r)+24)
if H!=l1{g=r
h=H
goto F
}
s=r
i:i=s
j:if i!=0{goto o
}
goto n
C:ak=Fn13772(m,l1)
a=m.M
al= *_i64(a,uint32(l1)+8)
B=al
goto D
E:i=0
goto j
G:i=0
goto j
d:return
b:if o&16==0{goto a
}
ai= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=ai
Fn13870(m,8,9113486,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
goto a
e:o=c
goto b
p:J= *(*int32)(unsafe.Add(a,_consts[98]))
if J!=0{goto H
}
I:w=0
k:b=w
goto q
H:t=J
J:u= *_i32(a,uint32(t)+12)
if u!=0{goto K
}
L:K= *_i32(a,uint32(t)+32)
if K!=0{t=K
goto J
}
goto I
K:v= *_i32(a,uint32(u)+12)
ab=int32(*_u8(a,uint32(u)))
if ab!=1{w=v
goto k
}
if v!=0{w=v
goto k
}
goto L
r:j=0
if b==j{d=j
goto c
}
if b==l0{d=j
goto c
}
L=l0
M:k= *_i32(a,uint32(L)+8)
if k!=0{goto N
}
O:if k==0{d=j
goto c
}
N=Fn13325(m,b+104,l1)
a=m.M
if N==0{goto l
}
x= *_i32(a,uint32(N))
ad=int32(*_u8(a,uint32(x)+4))
if ad&4==0{goto l
}
ae= *_i32(a,uint32(x)+20)
if ae==b{d=x
goto c
}
l:d=0
c:if d!=0{goto P
}
Q:if c&1!=0{goto e
}
goto s
N:if b!=k{L=k
goto M
}
goto O
P:y= *_i32(a,uint32(d)+4)
if c&16!=0{o=y
goto b
}
if y&16==0{o=y
goto b
}
goto Q
t:af= *_i32(a,uint32(f)+20)
if af!=l0{goto a
}
goto B
u:R=0
goto A
w:if b!=l{P=l
goto v
}
goto x
z:if n!=0{Q=n
goto y
}
goto h
goto h
}
func Fn13576(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,c,q,r,f,s,t,g,u,v,d,w,e,x int32
var h,y,z,b,i,A,j,B,k,l,C int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
c=p-16
m.G0=c
q= *_i32(a,uint32(l0)+28)
if q!=0{goto e
}
f= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(s)+68)
g=0
u= *_i32(a,uint32(f)+20)
v= *_i32(a,uint32(u)+20)
d=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,t,g,g,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e= *_i32(a,uint32(d))
x= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=e
if d==c{goto b
}
if h&65280==0{goto b
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
b:z= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(z)+8)
i= *_i32(a,uint32(b)+4)
if i&64!=0{goto c
}
A= *_i32(a,uint32(b))
j=A-1
*_i32(a,uint32(b))=j
if j!=0{goto c
}
if i&128!=0{goto f
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:k= *_i32(a,uint32(l0)+12)
if k==28090144{goto g
}
Fn11415(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h: *_i32(a,uint32(l0)+12)=0
m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
f:Fn38023(m,b)
a=m.M
goto c
g:l=0
*(*int32)(unsafe.Add(a,_consts[117]))=l
*(*int32)(unsafe.Add(a,_consts[118]))=l
goto h
}
func Fn13609(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,b,c,A,B,f,g,h,C,i,j,k,l,n int32
var D,o,p,d,q,E,r,s,t,F,e,u,v,G,w,H int32
var I,J int32
x=m.G0
y=m.G4
if x-y<65536{goto c
}
z=m.G0
m.G0=z-32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+36)
if c&1!=0{goto d
}
f=c
e:g=int32(*_u8(a,uint32(b)))
if g==1{goto f
}
h=28094504
g:C= *_i32(a,uint32(h))
i=2
j= *(*int32)(unsafe.Add(a,_consts[119]))
k=j<<(uint(i)%32)
l=f+C<<(uint(i)%32)+k
n= *_i32(a,uint32(l))
switch n{case 0,2:e=b
u=g
goto h
default:}
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j==1{goto b
}
o=4
p=k-o
d=l+o
i:q= *_i32(a,uint32(d))
if q==0{goto b
}
m.T0[q].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r=4
s=p-r
if s!=0{p=s
d=d+r
goto i
}
b:t= *_i32(a,uint32(l0)+12)
F=int32(*_u8(a,uint32(t)))
e=t
u=F
h:if u&255==1{goto j
}
v=e+60
k:G= *_i32(a,uint32(v))
w=4
H= *_i32(a,uint32(e)+44)
I= *_i32(a,uint32(l0+G<<(uint(w)%32)+H<<(uint(w)%32)+32))
*(*int32)(unsafe.Add(a,_consts[120]))=I
J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:A= *(*int32)(unsafe.Add(a,_consts[19]))
B= *_i32(a,uint32(A+c))
f=B
goto e
f:h=28094508
goto g
a:return
j:v=l0+28
goto k
}
func Fn13616(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,e,f,h,i,j,c,d,k,l,n,o,p int32
var b int64
g=l1
e=0
*_u8(a,uint32(l0)+3)=uint8(e)
*_u16(a,uint32(l0)+1)=uint16(e)
*_u8(a,uint32(l0))=uint8(g)
f=Fn11434(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(f))=1
*_i32(a,uint32(l0)+84)=f
*_i32(a,uint32(l0)+64)=0
i=Fn11462(m,l2*28)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
*_i32(a,uint32(l0)+80)=c
*_i32(a,uint32(l0)+60)=c
*_i32(a,uint32(l0)+68)=i
*_i32(a,uint32(l0)+44)=c
*_i32(a,uint32(l0)+8)=c
d= *(*int32)(unsafe.Add(a,_consts[100]))
k=int32(*_u8(a,uint32(d)+4))
if k&64==c{goto c
}
d: *_i32(a,uint32(l0)+104)=d
b=0
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+48)=b
*_i32(a,uint32(l0)+4)=0
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+88)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+116)=b
*_i64(a,uint32(l0)+124)=b
*_i64(a,uint32(l0)+148)=b
*_i64(a,uint32(l0)+140)=b
*_i64(a,uint32(l0)+132)=b
n= *(*int32)(unsafe.Add(a,_consts[121]))
*_i32(a,uint32(l0)+56)=n<<2
o=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
if o&1!=0{goto e
}
b:return
a:return
c:l= *_i32(a,uint32(d))
*_i32(a,uint32(d))=l+1
goto d
e:Fn13523(m,28093036,9913,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn13819(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,F,k,G,l,n,H,o,p,q,r,I,J,g,s,K int32
var L,t,N,u,O,v,w,b,P,x,h,c,y,i,z,Q int32
var d,A,R,B,C,D,S,T,U,V,E,W,e,X int32
var f,Y,Z int64
_,_=J,T
j=1
F= *_i32(a,uint32(l0)+28)
if F!=j{goto h
}
n=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto i
}
o=18
p=9
q=n
r=1
j:Fn11503(m,p,r,0,o,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:J=28090328
g= *_i32(a,uint32(n))
f=base.I64_extend_i32_u(int32(uint32(g)>>3))
s=0
K=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
if K&4!=0{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[124]))
O= *(*int32)(unsafe.Add(a,_consts[125]))
v= *_i32(a,uint32(u+(O|base.I32_wrap_i64(f))<<2))
if v== -1{h=s
goto b
}
w=v
l:b=w+u
Z= *_i64(a,uint32(b)+16)
if Z!=f{goto d
}
P= *_i32(a,uint32(b)+24)
if P!=0{goto d
}
c=b
e:if c==0{goto c
}
y= *_i32(a,uint32(c))
i=y& -4
switch y&3{case 0:e=i
goto f
default:case 2:goto m
}
c:S= *(*int32)(unsafe.Add(a,_consts[126]))
T=Fn11547(m,l1,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
E=V-8
*_i32(a,uint32(E))=g
Fn13816(m,g,E)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
h:k=1
Fn11502(m,k,k)
a=m.M
G=m.ExcPending
if G==0{l=0
o=l
p=j
q=0
r=l
goto j
}
a:return
f:X= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=X+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e+8
return
b:c=h
goto e
k:Y=int64(*(*uint32)(unsafe.Add(a,_consts[127])))
if uint64(f)<uint64(Y){goto n
}
o:c=0
goto e
n:L= *(*int32)(unsafe.Add(a,_consts[124]))
t=L+base.I32_wrap_i64(f)<<4
N=int32(*_u8(a,uint32(t)+8))
if N!=0{h=t
goto b
}
goto o
p:h=s
goto b
d:x= *_i32(a,uint32(b)+12)
if x!= -1{w=x
goto l
}
goto p
m:z= *_i32(a,uint32(i)+20)
if z==0{goto c
}
Q= *_i32(a,uint32(i)+16)
d=Q
A=z<<5
q:R=int32(*_u8(a,uint32(d+8)))
if R!=0{goto r
}
g:C=32
D=A-C
if D!=0{d=d+C
A=D
goto q
}
goto c
r:B= *_i32(a,uint32(d))
if B&3==0{e=B
goto f
}
goto g
goto g
}
func Fn13914(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,t,f,i,j,u,d,k,a,l,n,v,w,o,c,p int32
var x,q,e,g,r,s,y,z,A int32
h=m.G0
t= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if t==0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)))
i=58
j=Fn37989(m,f,i)
b=m.M
u=int32(*(*uint8)(unsafe.Add(b,uint32(j))))
if u==i{goto c
}
d=0
d:if d==0{goto a
}
k=d-f
if k<=0{goto a
}
a=k
e:l=int32(*(*uint8)(unsafe.Add(b,uint32(a+(f-1)))))
if base.B2i32(l!=32)&base.B2i32(l!=9)==0{goto f
}
if 32768<=uint32(a){goto g
}
o=h-(a+16)&-16
m.G0=o
c=o
h:p= *(*int32)(unsafe.Add(b,uint32(l0)))
if a!=0{goto i
}
j:x=0
*(*uint8)(unsafe.Add(b,uint32(a+c)))=uint8(x)
q=d+1
e=q
g=q-p
k:r=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if base.B2i32(r!=32)&base.B2i32(r!=9)==0{goto l
}
y= *(*int32)(unsafe.Add(b,uint32(l0)+4))
Fn11556(m,l1,c,a,e,y-g)
b=m.M
z=m.ExcPending
if z!=0{goto b
}
if uint32(a)<32768{goto a
}
Fn11415(m,c)
b=m.M
A=m.ExcPending
if A!=0{goto b
}
a:m.G0=h
return
c:d=j
goto d
f:n=1
if n<a{a=a-n
goto e
}
goto a
g:v=Fn11462(m,a+1)
b=m.M
w=m.ExcPending
if w==0{c=v
goto h
}
b:return
i:base.MemoryCopy(m,c,p,a)
goto j
l:s=1
e=e+s
g=g+s
goto k
}
func Fn13972(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,w,f,j,k,x,d,l,b,n,o,p,g,y,z,q int32
var c,r,s,A,t,h,e,u,v,B,C,D int32
i=m.G0
w= *_i32(a,uint32(l0)+4)
if w==0{goto a
}
f= *_i32(a,uint32(l0))
j=58
k=Fn37989(m,f,j)
a=m.M
x=int32(*_u8(a,uint32(k)))
if x==j{goto c
}
d=0
d:if d==0{goto a
}
l=d-f
if l==0{goto a
}
b=l+1
e:n=int32(*_u8(a,uint32(b+f-2)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto f
}
g=b-1
if 32769<=uint32(b){goto g
}
q=i-(b+15)&-16
m.G0=q
c=q
h:r= *_i32(a,uint32(l0))
if g!=0{goto i
}
j:s=1
A=0
*_u8(a,uint32(b+c-s))=uint8(A)
t=d+s
h=t-r
e=t
k:u=int32(*_u8(a,uint32(e)))
if base.B2i32(u!=32)&base.B2i32(u!=9)==0{goto l
}
B= *_i32(a,uint32(l0)+4)
Fn11556(m,l1,c,g,e,B-h)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if uint32(b)<32769{goto a
}
Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
a:m.G0=i
return
c:d=k
goto d
f:o=1
p=b-o
if p!=o{b=p
goto e
}
goto a
g:y=Fn11462(m,b)
a=m.M
z=m.ExcPending
if z==0{c=y
goto h
}
b:return
i:base.MemoryCopy(m,c,r,g)
goto j
l:v=1
h=h+v
e=e+v
goto k
}
func Fn14089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,s,b,t,j,d,k,c,l,n,o,h,e,f,u,p int32
var q,r,v,w,x,y,z,A,B,g int32
var C,D int64
i=0
s=m.G0
b=s-32
m.G0=b
*_i32(a,uint32(l6))=i
if l2!=0{goto c
}
j=i
d:d=m.Gophper.User_get(m,l0,l1,l2,j,l4,l5)
a=m.M
if uint32(l5)<uint32(d){goto e
}
k=d
f:if d<0{goto g
}
c=k
h:if c<0{goto i
}
o=29
if c==0{g=o
goto a
}
h=b
e=l4
f=0
j: *_i32(a,uint32(h))=e
u=Fn37997(m,e)
a=m.M
if 5<uint32(f){goto k
}
p=1
q=u+e+p
if uint32(q)<uint32(c+l4){h=h+4
e=q
f=f+p
goto j
}
k:if uint32(f)<6{g=o
goto a
}
C= *_i64(a,uint32(b))
r=0
v= *_i32(a,uint32(b)+8)
w=Fn37980(m,v,r,10)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(b)+12)
z=Fn37980(m,y,0,10)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l3)+12)=z
*_i32(a,uint32(l3)+8)=w
*_i64(a,uint32(l3))=C
*_i32(a,uint32(l6))=l3
B= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l3)+24)=B
D= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l3)+16)=D
g=r
a:m.G0=b+32
return g
c:t=Fn37997(m,l2)
a=m.M
j=t
goto d
e:k= -68
goto f
g:c=d
goto h
i:l=0
if c!= -44{goto l
}
n=l
m:g=n
goto a
l:n=l-c
goto m
b:return 0
}
func Fn14347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,k,b,l,n,g,o,h,e,p,c,q,r,i,s,f int32
var t,u,j,v,w,x int32
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l3)+8)=1
k=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if k&4!=0{goto e
}
e=int32(*_u8(a,uint32(d)+12))
if e!=1{goto b
}
if l1== -4{goto f
}
g:c= *_i32(a,uint32(l2))
if c!=0{goto h
}
i:f=0
*_i32(a,uint32(l2)+4)=f
Fn13876(m,f,8560710,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
e:b= *_i32(a,uint32(l2))
if b!=0{goto j
}
k:h=0
*_i32(a,uint32(l2)+4)=h
return h
j:l=int32(*_u8(a,uint32(b)+4))
if l&64!=0{goto c
}
n= *_i32(a,uint32(b))
g=n-1
*_i32(a,uint32(b))=g
if g!=0{goto c
}
Fn11415(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c: *_i32(a,uint32(l2))=0
goto k
a:return 0
b:u=e|base.B2i32(l1!= -4)
*_u8(a,uint32(d)+12)=uint8(u)
j= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=j|128
v=Fn14307(m,l1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_u8(a,uint32(d)+12)=uint8(e)
x= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=x&-129|j&128
return v
f:p=int32(*_u8(a,uint32(d)+8))
if p&4==0{goto b
}
goto g
h:q=int32(*_u8(a,uint32(c)+4))
if q&64!=0{goto d
}
r= *_i32(a,uint32(c))
i=r-1
*_i32(a,uint32(c))=i
if i!=0{goto d
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d: *_i32(a,uint32(l2))=0
goto i
}
func Fn14682(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,c,g,k,d,s,f,h,l,t,i,j,n int32
var u,v,w,o,x,e,y int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
if l1!=0{goto e
}
f:y=m.G0
m.G0=y+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l1
g:c= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b)+28)
if g==0{goto a
}
k= *_i32(a,uint32(g))
if base.B2i32(k!=49)&base.B2i32(k!=8)!=0{goto a
}
d= *_i32(a,uint32(b))
if d==0{goto a
}
s= *_i32(a,uint32(d)+28)
if s!=g{goto a
}
f= *_i32(a,uint32(b)+12)
if f!=0{goto h
}
v=Fn14530(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
e=v
c:if e!=0{b=e
goto g
}
goto f
a:o= *_i32(a,uint32(b)+12)
if o==0{e=c
goto c
}
Fn14682(m,l0,o)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
e=c
goto c
h:h= *_i32(a,uint32(b)+16)
*_i32(a,uint32(h)+8)=c
if c!=0{goto i
}
*_i32(a,uint32(d)+16)=h
j:l= *_i32(a,uint32(b)+4)
if l!=0{goto k
}
*_i32(a,uint32(d)+12)=f
l:i= *_i32(a,uint32(b)+12)
if i!=0{goto m
}
n: *_i64(a,uint32(b)+8)=0
Fn14716(m,l0,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e=i
goto c
i: *_i32(a,uint32(c)+4)=h
goto j
k: *_i32(a,uint32(f)+4)=l
t= *_i32(a,uint32(b)+4)
*_i32(a,uint32(t)+8)=f
goto l
m:j=i
o: *_i32(a,uint32(j))=d
n= *_i32(a,uint32(j)+8)
if n!=0{j=n
goto o
}
goto n
b:return
}
func Fn14695(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,c,h,b,j,C,k,l,i,n,D,f,o,E int32
var p,q,r,F,G,H,d,s,e,I,t,g,u,J,v,K int32
var L,w,x,y,N int32
_=I
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
c=B-16
m.G0=c
if l1!=0{goto e
}
f:m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0)+68)
b=l1
g:j= *_i32(a,uint32(b)+8)
if b==0{goto h
}
C= *_i32(a,uint32(b)+44)
k=base.B2i32(C==4)
i:if k!=0{goto j
}
k:y= *_i32(a,uint32(b)+12)
if y!=0{goto l
}
b:if j!=0{b=j
goto g
}
goto f
h:k=0
goto i
j:l= *_i32(a,uint32(h)+84)
i= *_i32(a,uint32(b)+36)
n=l+i
D= *_i32(a,uint32(b)+40)
if uint32(i)<uint32(D){goto m
}
w=l
x=n
n: *_i32(a,uint32(b)+40)=x-w
goto k
m:f=i
o=n
o:E= *_i32(a,uint32(h)+84)
p=E+f
q=int32(*_i8(a,uint32(p)))
r=q&255
*_i32(a,uint32(c)+12)=r
if q<0{goto p
}
d=r
s=f
q:e=d-8211
I=base.B2i32(11<uint32(e))
if 11<uint32(e){g=d
goto a
}
if 11<uint32(e){g=d
goto a
}
if int32(base.Ui32(int32(3811))>>(uint(e)%32))&1==0{g=d
goto a
}
t=int32(*_u8(a,uint32(e)+uint32(_consts[129])))
*_i32(a,uint32(c)+12)=t
g=t
a:u=Fn14454(m,o,g)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
v=s+1
K= *_i32(a,uint32(b)+40)
if uint32(v)<uint32(K){f=v
o=u
goto o
}
L= *_i32(a,uint32(h)+84)
w=L
x=u
goto n
p:F=Fn14453(m,p,c+12)
a=m.M
G=m.ExcPending
if G==0{H= *_i32(a,uint32(c)+12)
d=H
s=F+f
goto q
}
c:return
l:Fn14695(m,l0,y)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
goto b
goto b
}
func Fn14839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32)int32{a:=m.M
var b,v,o,bz,cP,f2,bA,W,d,cQ,cR,X,i,cS,p,cT int32
var Y,cU,f3,cV,cW,Z,aC,bB,bC,cX,cY,cZ,f4,f5,H,c0 int32
var c1,c2,f6,c3,aD,w,aE,bD,c4,c5,aF,c6,aa,c7,bE,c8 int32
var bF,bG,c9,da,aG,ab,bH,db,dc,dd,bI,de,q,df,dg,dh int32
var bJ,di,dj,dk,dl,aH,bK,dm,f7,f8,dn,do,bL,aI,dp,f9 int32
var x,dq,dr,ga,ds,gb,dt,du,gc,gd,bM,bN,ge,aJ,dv,dw int32
var gf,gg,dx,dy,dz,bO,y,I,dA,bP,dB,aK,dC,bQ,dD,bR int32
var dE,dF,dG,bS,dH,bT,bU,bV,bW,c,gh,dI,dJ,dK,dL,r int32
var bX,dM,j,dN,dO,dP,bY,dQ,bZ,b0,ac,aL,aM,b1,aN,aO int32
var gi,dR,b2,dS,ad,aP,gj,dT,dU,ae,aQ,b3,dV,dW,dX,dY int32
var dZ,b4,aR,J,aS,d0,aT,gk,gl,gm,s,z,d1,aU,b5,gn int32
var b6,af,aV,aW,d2,aX,gp,d3,d4,ag,ah,d5,gq,d6,d7,ai int32
var aj,b7,aY,b8,aZ,d8,gr,d9,ea,a0,ak,b9,eb,al,ec,ed int32
var K,L,ee,am,N,a1,a2,a3,a4,gs,an,gt,ao,gu,ap,gv int32
var ca,ef,eg,eh,a5,cb,cc,ei,ej,cd,ek,aq,ce,el,a6,gw int32
var em,cf,en,eo,ep,eq,gx,gy,a7,cg,er,es,et,gz,ch,eu int32
var a8,ev,ci,gA,gB,ew,gC,a9,ba,ex,O,gD,ey,ar,ez,cj int32
var bb,eA,k,as,bc,eB,P,A,Q,R,ck,cl,gE,eC,l,cm int32
var eD,bd,eE,eF,eG,eH,be,cn,at,co,eI,cp,eJ,eK,eL,eM int32
var eN,eO,au,cq,bf,cr,bg,S,cs,eP,B,eQ,eR,eS,eT,ct int32
var cu,eU,eV,eW,eX,cv,eY,eZ,cw,e0,bh,bi,bj,e1,e2,bk int32
var bl,bm,T,gF,e3,C,av,h,cx,aw,e,e4,e5,ax,n,e6 int32
var t,e7,ay,e8,gG,e9,fa,az,bn,cy,cz,fb,fc,fd,gH,gI int32
var U,fe,ff,fg,gJ,fh,bo,D,bp,cA,fi,fj,bq,fk,aA,fl int32
var cB,fm,cC,cD,fn,fo,br,aB,cE,fp,fq,fr,cF,fs,u,ft int32
var fu,fv,cG,fw,fx,fy,fz,bs,cH,fA,gK,gL,fB,fC,cI,bt int32
var fD,gM,E,fE,fF,gN,fG,gO,fH,fI,gP,gQ,cJ,cK,gR,bu int32
var fJ,fK,gS,gT,fL,fM,fN,cL,F,V,fO,cM,fP,bv,fQ,cN int32
var fR,cO,fS,bw int32
var fT,f,gU,G,fU,bx,gV,fV,fW,gW,by,fX,gX,fY,fZ,f0 int64
var f1,g int64
_,_,_,_,_,_,_=gj,gs,gt,gu,gv,gw,gD
b=l6
v=l10
o=l11
switch l4{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
default:bw= -1
}
c:return bw
D:dF=32-base.I32_clz(l8)
dG=33-base.I32_clz(b)
if uint32(dF)<uint32(dG){goto F
}
bS=dG
G:dH=29-base.I32_clz(l8-1)
if l3!=0{goto H
}
bT=11
I:if uint32(dH)<uint32(bT){goto J
}
bU=bT
K:if uint32(bU)<uint32(bS){goto L
}
bV=bU
M:if uint32(bV)<=5{goto N
}
bW=bV
O:if 12<=uint32(bW){goto P
}
c=bW
Q:gh=int32(*_u8(a,uint32(l7+l8-1)))
dI=2
dJ=l5+gh<<(uint(dI)%32)
dK= *_i32(a,uint32(dJ))
if uint32(dI)<=uint32(dK){goto R
}
r=l8
S:bX=0
dM= -1
if c!=0{goto T
}
j=11
U:if uint32(j)<5{a9=dM
goto d
}
if 12<uint32(j){goto V
}
dN=32-base.I32_clz(r)
dO=33-base.I32_clz(b)
if uint32(dN)<uint32(dO){goto W
}
dP=dO
X:if uint32(j)<uint32(dP){a9=dM
goto d
}
if 2047<uint32(r){goto Y
}
bY=1
Z:dQ=int32(uint32(r)>>(uint(j)%32))
gU=base.I64_div_u_s(int64(4611686018427387904),base.I64_extend_i32_u(r))
G=base.I64_extend_i32_u(62-j)
bZ=int32(1)<<(uint(j)%32)
b0=l5
ac=l14
aL=bZ
aM=bX
b1=bX
aN=bX
aa:aO= *_i32(a,uint32(b0))
if aO==r{a9=0
goto d
}
if aO==0{goto ab
}
if uint32(aO)<=uint32(dQ){goto ac
}
fU=gU*base.I64_extend_i32_u(aO)
bx=int64(uint64(fU)>>(uint(G)%64))
if 7<uint64(bx){goto ad
}
dR=base.I32_wrap_i64(bx)
gV=int64(*_u32(a,uint32(dR<<2)+uint32(_consts[130])))
b2=base.B2i32(uint64(gV<<(uint(G-20)%64))<uint64(fU-bx<<(uint(G)%64)))+dR
ae: *_u16(a,uint32(ac))=uint16(b2)
dS=65535
ad=b2&dS
aP=aN&dS
gj=base.B2i32(uint32(aP)<uint32(ad))
if uint32(aP)<uint32(ad){goto af
}
dT=aP
ag:if uint32(aP)<uint32(ad){goto ah
}
dU=aM
ai:ae=aL-ad
aQ=dU
b3=dT
h:dV=b1+1
if uint32(dV)<=uint32(b){b0=b0+4
ac=ac+2
aL=ae
aM=aQ
b1=dV
aN=b3
goto aa
}
dW=1
dX=l14+aQ<<(uint(dW)%32)
dY=int32(*_i16(a,uint32(dX)))
if dY>>(uint(dW)%32)<=0-ae{goto aj
}
gC=dY+ae
*_u16(a,uint32(dX))=uint16(gC)
b:a9=j
d:ba=a9
i:if 4294967176<uint32(ba){bw=ba
goto c
}
if 12<uint32(c){goto ak
}
if uint32(c)<5{goto al
}
ex=3
if b!=0{goto am
}
O=512
an:gD=base.B2i32(uint32(O)<=uint32(l1))
ey=0
ar=b+1
if ar==ey{C= -1
goto a
}
ez=l0+l1
cj=ez-2
bb=1
eA=bb<<(uint(c)%32)
k=ey
as=int32(int64(eA)|int64(bb))
bc=c+bb
eB=bb
P=c-5
A=4
Q=l0
R=eA
ao:if eB&1!=0{goto ap
}
if uint32(ar)<=uint32(k){l=k
goto j
}
ck=l14+k<<1
cl=k
aq:gE=int32(*_u16(a,uint32(ck)))
if gE!=0{l=cl
goto j
}
eC=cl+1
if ar!=eC{ck=ck+2
cl=eC
goto aq
}
bk=as
bl=P
bm=A
T=Q
e:gF=base.I32_div_s(bm+7,int32(8))
if bk!=1{C= -1
goto a
}
if uint32(O)<=uint32(l1){goto k
}
if uint32(T)<=uint32(ez-2){goto k
}
C= -70
a:av=C
l:if 4294967176<uint32(av){bw=av
goto c
}
h=l14+108
cx=b+2
f1=1
if uint64(base.I64_extend_i32_u(int32(1140)))<uint64((base.I64_extend_i32_u(cx)+f1<<(uint(base.I64_extend_i32_u(c))%64))<<(uint(f1)%64)&-4+8){goto ar
}
aw=1
e=aw<<(uint(c)%32)
e4=3
e5=int32(uint32(e)>>(uint(aw)%32))
ax=int32(uint32(e)>>(uint(e4)%32))+e5+e4
n=e-aw
e6=h+b<<(uint(aw)%32)
t=e6+4
*_u16(a,uint32(l2)+2)=uint16(b)
*_u16(a,uint32(l2))=uint16(c)
e7=0
*_u16(a,uint32(h))=uint16(e7)
ay=b+aw
if ay==e7{goto as
}
e9=2
if uint32(cx)<=uint32(e9){goto at
}
fa=cx
au:az=h
bn=n
cy=l14
cz=0
av:fb=int32(*_u16(a,uint32(az)))
fc=int32(*_u16(a,uint32(cy)))
if fc==65535{goto aw
}
gI=fc+fb
*_u16(a,uint32(az+2))=uint16(gI)
U=bn
ax:fe=2
ff=cz+1
if fa-1!=ff{az=az+fe
bn=U
cy=cy+fe
cz=ff
goto av
}
fg=1
gJ=int32(int64(e)+int64(fg))
*_u16(a,uint32(h+ay<<(uint(fg)%32)))=uint16(gJ)
if U!=n{goto ay
}
fn=h+int32(int64(e)+int64(b<<1))
fo=0
br=fo
g=0
aB=fo
az: *_i64(a,uint32(aB+int32(int64(e)+int64(t))))=g
cE=int32(*_i16(a,uint32(l14+br<<1)))
if cE<9{goto m
}
fp=cE-9
fq=int32(uint32(fp)>>3)+1
fr=fq&7
if 56<=uint32(fp){goto aA
}
fv=8
aB:cG=fn+4+(fv+aB)
fw=fr
aC: *_i64(a,uint32(cG))=g
fx=fw-1
if fx!=0{cG=cG+8
fw=fx
goto aC
}
m:if b!=br{br=br+1
g=g+72340172838076673
aB=aB+cE
goto az
}
aD:fy=1
fz=0
bs=fz
cH=fz
aE:fA=cH+(h+int32(int64(e)+int64(b<<(uint(fy)%32))))
gK=int32(*_u8(a,uint32(fA+4)))
*_u8(a,uint32(t+bs&n))=uint8(gK)
gL=int32(*_u8(a,uint32(fA+5)))
*_u8(a,uint32(t+(bs+ax)&n))=uint8(gL)
fB=cH+2
if uint32(fB)<uint32(e){bs=(bs+ax<<(uint(fy)%32))&n
cH=fB
goto aE
}
aF:if c!=0{goto aG
}
fC=1
aH:cI=l2+4
if n==0{goto aI
}
bt=0
aJ:fD=bt+e6
gM=int32(*_u8(a,uint32(fD+4)))
E=1
fE=h+gM<<(uint(E)%32)
fF=int32(*_u16(a,uint32(fE)))
gN=fF+E
*_u16(a,uint32(fE))=uint16(gN)
fG=int32(int64(bt)+int64(e))
*_u16(a,uint32(cI+fF<<(uint(E)%32)))=uint16(fG)
gO=int32(*_u8(a,uint32(fD+5)))
fH=h+gO<<(uint(E)%32)
fI=int32(*_u16(a,uint32(fH)))
gP=fI+E
*_u16(a,uint32(fH))=uint16(gP)
gQ=fG+E
*_u16(a,uint32(cI+fI<<(uint(E)%32)))=uint16(gQ)
cJ=bt+2
if e&-2!=cJ{bt=cJ
goto aJ
}
if c!=0{goto aK
}
cK=cJ
aL:gR=int32(*_u8(a,uint32(cK+t)))
bu=1
fJ=h+gR<<(uint(bu)%32)
fK=int32(*_u16(a,uint32(fJ)))
gS=fK+bu
*_u16(a,uint32(fJ))=uint16(gS)
gT=cK+bu
*_u16(a,uint32(cI+fK<<(uint(bu)%32)))=uint16(gT)
aK:fL=1
if uint32(ay)<=uint32(fL){goto aM
}
fM=ay
aN:fN=c<<16-e
cL=l14
F=fC<<2+l2+8
V=0
fO=fM
aO:cM=int32(*_u16(a,uint32(cL)))
switch cM{case 0:goto aP
case 1:goto aQ
default:}
if cM!=65535{goto aR
}
aQ: *_i32(a,uint32(F))=fN
fP=1
*_i32(a,uint32(F-4))=V-fP
cN=V+fP
n:fR=fO-1
if fR!=0{cL=cL+2
F=F+8
V=cN
fO=fR
goto aO
}
cO=0
aS:if uint32(cO)<4294967177{goto aT
}
fS=cO
aU:bw=fS
goto c
B:bA=o+2
fT=1
if uint64(base.I64_extend_i32_u(l15))<uint64((base.I64_extend_i32_u(bA)+fT<<(uint(base.I64_extend_i32_u(v))%64))<<(uint(fT)%64)&-4+8){goto aV
}
W=1
d=W<<(uint(v)%32)
cQ=3
cR=int32(uint32(d)>>(uint(W)%32))
X=int32(uint32(d)>>(uint(cQ)%32))+cR+cQ
i=d-W
cS=l14+o<<(uint(W)%32)
p=cS+4
*_u16(a,uint32(l2)+2)=uint16(o)
*_u16(a,uint32(l2))=uint16(v)
cT=0
*_u16(a,uint32(l14))=uint16(cT)
Y=o+W
if Y==cT{goto aW
}
cV=2
if uint32(bA)<=uint32(cV){goto aX
}
cW=bA
aY:Z=l14
aC=i
bB=l9
bC=0
aZ:cX=int32(*_u16(a,uint32(Z)))
cY=int32(*_u16(a,uint32(bB)))
if cY==65535{goto a0
}
f5=cY+cX
*_u16(a,uint32(Z+2))=uint16(f5)
H=aC
a1:c0=2
c1=bC+1
if cW-1!=c1{Z=Z+c0
aC=H
bB=bB+c0
bC=c1
goto aZ
}
c2=1
f6=int32(int64(d)+int64(c2))
*_u16(a,uint32(l14+Y<<(uint(c2)%32)))=uint16(f6)
if H!=i{goto a2
}
c9=l14+int32(int64(d)+int64(o<<1))
da=0
aG=da
f=0
ab=da
a3: *_i64(a,uint32(ab+int32(int64(d)+int64(p))))=f
bH=int32(*_i16(a,uint32(l9+aG<<1)))
if bH<9{goto o
}
db=bH-9
dc=int32(uint32(db)>>3)+1
dd=dc&7
if 56<=uint32(db){goto a4
}
dh=8
a5:bJ=c9+4+(dh+ab)
di=dd
a6: *_i64(a,uint32(bJ))=f
dj=di-1
if dj!=0{bJ=bJ+8
di=dj
goto a6
}
o:if o!=aG{aG=aG+1
f=f+72340172838076673
ab=ab+bH
goto a3
}
a7:dk=1
dl=0
aH=dl
bK=dl
a8:dm=bK+(l14+int32(int64(d)+int64(o<<(uint(dk)%32))))
f7=int32(*_u8(a,uint32(dm+4)))
*_u8(a,uint32(p+aH&i))=uint8(f7)
f8=int32(*_u8(a,uint32(dm+5)))
*_u8(a,uint32(p+(aH+X)&i))=uint8(f8)
dn=bK+2
if uint32(dn)<uint32(d){aH=(aH+X<<(uint(dk)%32))&i
bK=dn
goto a8
}
a9:if v!=0{goto ba
}
do=1
bb:bL=l2+4
if i==0{goto bc
}
aI=0
bd:dp=aI+cS
f9=int32(*_u8(a,uint32(dp+4)))
x=1
dq=l14+f9<<(uint(x)%32)
dr=int32(*_u16(a,uint32(dq)))
ga=dr+x
*_u16(a,uint32(dq))=uint16(ga)
ds=int32(int64(aI)+int64(d))
*_u16(a,uint32(bL+dr<<(uint(x)%32)))=uint16(ds)
gb=int32(*_u8(a,uint32(dp+5)))
dt=l14+gb<<(uint(x)%32)
du=int32(*_u16(a,uint32(dt)))
gc=du+x
*_u16(a,uint32(dt))=uint16(gc)
gd=ds+x
*_u16(a,uint32(bL+du<<(uint(x)%32)))=uint16(gd)
bM=aI+2
if d&-2!=bM{aI=bM
goto bd
}
if v!=0{goto be
}
bN=bM
bf:ge=int32(*_u8(a,uint32(bN+p)))
aJ=1
dv=l14+ge<<(uint(aJ)%32)
dw=int32(*_u16(a,uint32(dv)))
gf=dw+aJ
*_u16(a,uint32(dv))=uint16(gf)
gg=bN+aJ
*_u16(a,uint32(bL+dw<<(uint(aJ)%32)))=uint16(gg)
be:dx=1
if uint32(Y)<=uint32(dx){goto bg
}
dy=Y
bh:dz=v<<16-d
bO=l9
y=do<<2+l2+8
I=0
dA=dy
bi:bP=int32(*_u16(a,uint32(bO)))
switch bP{case 0:goto bj
case 1:goto bk
default:}
if bP!=65535{goto bl
}
bk: *_i32(a,uint32(y))=dz
dB=1
*_i32(a,uint32(y-4))=I-dB
bQ=I+dB
p:dD=dA-1
if dD!=0{bO=bO+2
y=y+8
I=bQ
dA=dD
goto bi
}
bR=0
bm:if 4294967177<=uint32(bR){goto bn
}
dE=0
bo:return dE
E:if l13!=0{goto bp
}
bq:return 0
C:bz=0
*_i32(a,uint32(l2)+4)=bz
cP=b&255
*_u16(a,uint32(l2)+2)=uint16(cP)
*_u16(a,uint32(l2))=uint16(bz)
*_i64(a,uint32(l2+cP<<3)+8)=0
if l1!=bz{f2=int32(*_u8(a,uint32(l7)))
*_u8(a,uint32(l0))=uint8(f2)
return 1
}
return-70
bp:base.MemoryCopy(m,l2,l12,l13)
goto bq
aV:bR= -44
goto bm
aW:cU=1
f3=int32(int64(d)+int64(cU))
*_u16(a,uint32(l14+Y<<(uint(cU)%32)))=uint16(f3)
goto a7
aX:cW=cV
goto aY
a0:cZ=1
f4=cX+cZ
*_u16(a,uint32(Z+2))=uint16(f4)
*_u8(a,uint32(aC+p))=uint8(bC)
H=aC-cZ
goto a1
a2:c3=0
aD=c3
w=c3
br:aE=int32(*_i16(a,uint32(l9+w<<1)))
if aE<=0{bG=aD
goto q
}
if aE!=1{goto bs
}
bE=aD
bt: *_u8(a,uint32(bE+p))=uint8(w)
c8=bE
bu:bF=(c8+X)&i
if uint32(H)<uint32(bF){c8=bF
goto bu
}
bG=bF
q:if o!=w{aD=bG
w=w+1
goto br
}
goto a9
bs:bD=aD
c4=0
bv: *_u8(a,uint32(bD+p))=uint8(w)
c5=bD
bw:aF=(c5+X)&i
if uint32(H)<uint32(aF){c5=aF
goto bw
}
*_u8(a,uint32(aF+p))=uint8(w)
c6=aF
bx:aa=(c6+X)&i
if uint32(H)<uint32(aa){c6=aa
goto bx
}
c7=c4+2
if c7!=aE&32766{bD=aa
c4=c7
goto bv
}
if aE&1==0{bG=aa
goto q
}
bE=aa
goto bt
a4:bI=0
de=dc&1073741816
by:q=bI+(ab+c9)
*_i64(a,uint32(q+68))=f
*_i64(a,uint32(q+60))=f
*_i64(a,uint32(q+52))=f
*_i64(a,uint32(q+44))=f
*_i64(a,uint32(q+36))=f
*_i64(a,uint32(q+28))=f
*_i64(a,uint32(q+20))=f
*_i64(a,uint32(q+12))=f
df=bI- -64
dg=de-8
if dg!=0{bI=df
de=dg
goto by
}
if dd==0{goto o
}
dh=df+8
goto a5
ba:do=cR
goto bb
bc:bN=0
goto bf
bg:dy=dx
goto bh
bl:aK=base.I32_extend16_s(bP)
*_i32(a,uint32(y-4))=I-aK
dC=v-31+base.I32_clz(aK-1)
*_i32(a,uint32(y))=dC<<16-aK<<(uint(dC)%32)
bQ=I+aK
goto p
bj: *_i32(a,uint32(y))=dz+65536
bQ=I
goto p
bn:dE=bR
goto bo
F:bS=dF
goto G
H:bT=l3
goto I
J:bU=dH
goto K
L:bV=bS
goto M
N:bW=5
goto O
P:c=12
goto Q
R:dL=1
*_i32(a,uint32(dJ))=dK-dL
r=l8-dL
goto S
T:j=c
goto U
V:ba= -44
goto i
W:dP=dN
goto X
Y:bY= -1
goto Z
ab:gi=0
*_u16(a,uint32(ac))=uint16(gi)
ae=aL
aQ=aM
b3=aN
goto h
ac: *_u16(a,uint32(ac))=uint16(bY)
ae=aL-1
aQ=aM
b3=aN
goto h
ad:b2=base.I32_wrap_i64(bx)
goto ae
af:dT=ad
goto ag
ah:dU=b1
goto ai
aj:dZ=int32(uint32(r*3)>>(uint(j+1)%32))
b4=l5
aR=r
J=l14
aS=0
d0= -1
bz:aT= *_i32(a,uint32(b4))
if aT==0{goto bA
}
if uint32(aT)<=uint32(dQ){goto bB
}
if uint32(aT)<=uint32(dZ){goto bC
}
gm=65534
*_u16(a,uint32(J))=uint16(gm)
s=aR
z=aS
r:d1=d0+1
if b!=d1{b4=b4+4
aR=s
J=J+2
aS=z
d0=d1
goto bz
}
aU=bZ-z
if aU==0{goto b
}
b5=b+1
gn=base.I32_div_u_s(s,aU)
if uint32(dZ)<uint32(gn){goto bD
}
b9=s
eb=z
al=aU
bE:if eb==b5{goto bF
}
if b9==0{goto bG
}
fV= -1
fW=fV<<(uint(G-1)%64)^fV
gW=base.I64_div_u_s(fW+base.I64_extend_i32_u(al)<<(uint(G)%64),base.I64_extend_i32_u(b9))
a8=l14
ev=0
ci=l5
by=fW
bH:gA=int32(*_u16(a,uint32(a8)))
if gA==65534{goto bI
}
f0=by
bJ:ew=ev+1
if uint32(ew)<=uint32(b){a8=a8+2
ev=ew
ci=ci+4
by=f0
goto bH
}
goto b
bA:gk=0
*_u16(a,uint32(J))=uint16(gk)
s=aR
z=aS
goto r
s:s=aR-aT
z=aS+1
goto r
bB: *_u16(a,uint32(J))=uint16(bY)
goto s
bC:gl=1
*_u16(a,uint32(J))=uint16(gl)
goto s
bD:b6=base.I32_div_u_s(s*3,aU<<1)
if b==0{goto bK
}
af=l14
aV=s
aW=l5
d2=0
aX=z
bL:gp=int32(*_u16(a,uint32(af)))
if gp!=65534{ag=aV
ah=aX
goto t
}
d3= *_i32(a,uint32(aW))
if uint32(b6)<uint32(d3){ag=aV
ah=aX
goto t
}
d4=1
*_u16(a,uint32(af))=uint16(d4)
ag=aV-d3
ah=aX+d4
t:d5=af+2
gq=int32(*_u16(a,uint32(d5)))
if gq!=65534{ai=ag
aj=ah
goto u
}
d6= *_i32(a,uint32(aW+4))
if uint32(b6)<uint32(d6){ai=ag
aj=ah
goto u
}
d7=1
*_u16(a,uint32(d5))=uint16(d7)
ai=ag-d6
aj=ah+d7
u:b7=d2+2
if(b+1)&-2!=b7{af=af+4
aV=ai
aW=aW+8
d2=b7
aX=aj
goto bL
}
if b&1!=0{a0=ai
ak=aj
goto f
}
aY=ai
b8=b7
aZ=aj
bM:d8=l14+b8<<1
gr=int32(*_u16(a,uint32(d8)))
if gr!=65534{a0=aY
ak=aZ
goto f
}
d9= *_i32(a,uint32(l5+b8<<2))
if uint32(b6)<uint32(d9){a0=aY
ak=aZ
goto f
}
ea=1
*_u16(a,uint32(d8))=uint16(ea)
a0=aY-d9
ak=aZ+ea
f:b9=a0
eb=ak
al=bZ-ak
goto bE
bK:aY=s
b8=0
aZ=z
goto bM
bF:ec=3
ed=b5&ec
K=0
if uint32(ec)<=uint32(b){goto bN
}
cc=K
ei=K
ej=K
bO:cd=cc
ek=ei
aq=ej
ce=l5+cc<<2
el=ed
bP:a6= *_i32(a,uint32(ce))
gw=base.B2i32(uint32(aq)<uint32(a6))
if uint32(aq)<uint32(a6){goto bQ
}
em=aq
bR:if uint32(aq)<uint32(a6){goto bS
}
cf=ek
bT:en=1
eo=el-en
if eo!=0{cd=cd+en
ek=cf
aq=em
ce=ce+4
el=eo
goto bP
}
ep=cf
bU:eq=l14+ep<<1
gx=int32(*_u16(a,uint32(eq)))
gy=gx+al
*_u16(a,uint32(eq))=uint16(gy)
goto b
bN:L=K
ee=K
am=K
N=l5
bV:a1= *_i32(a,uint32(N+12))
a2= *_i32(a,uint32(N+8))
a3= *_i32(a,uint32(N+4))
a4= *_i32(a,uint32(N))
gs=base.B2i32(uint32(am)<uint32(a4))
if uint32(am)<uint32(a4){goto bW
}
an=am
bX:gt=base.B2i32(uint32(an)<uint32(a3))
if uint32(an)<uint32(a3){goto bY
}
ao=an
bZ:gu=base.B2i32(uint32(ao)<uint32(a2))
if uint32(ao)<uint32(a2){goto b0
}
ap=ao
b1:gv=base.B2i32(uint32(ap)<uint32(a1))
if uint32(ap)<uint32(a1){goto b2
}
ca=ap
b3:if uint32(am)<uint32(a4){goto b4
}
ef=ee
b5:if uint32(an)<uint32(a3){goto b6
}
eg=ef
b7:if uint32(ao)<uint32(a2){goto b8
}
eh=eg
b9:if uint32(ap)<uint32(a1){goto ca
}
a5=eh
cb:cb=L+4
if cb!=b5&-4{L=cb
ee=a5
am=ca
N=N+16
goto bV
}
if ed==0{ep=a5
goto bU
}
cc=cb
ei=a5
ej=ca
goto bO
bW:an=a4
goto bX
bY:ao=a3
goto bZ
b0:ap=a2
goto b1
b2:ca=a1
goto b3
b4:ef=L
goto b5
b6:eg=L+1
goto b7
b8:eh=L+2
goto b9
ca:a5=L+3
goto cb
bQ:em=a6
goto bR
bS:cf=cd
goto bT
bG:if al==0{goto b
}
a7=0
cg=al
cc:er=l14+a7<<1
es=int32(*_i16(a,uint32(er)))
if 0<es{goto cd
}
ch=cg
ce:if a7!=b{goto cf
}
eu=0
cg:if ch!=0{a7=eu
cg=ch
goto cc
}
goto b
cd:et=1
gz=es+et
*_u16(a,uint32(er))=uint16(gz)
ch=cg-et
goto ce
cf:eu=a7+1
goto cg
bI:fX=int64(uint64(by)>>(uint(G)%64))
gX=int64(*_u32(a,uint32(ci)))
fY=gW*gX+by
fZ=int64(uint64(fY)>>(uint(G)%64))
if fX!=fZ{gB=base.I32_wrap_i64(fZ)-base.I32_wrap_i64(fX)
*_u16(a,uint32(a8))=uint16(gB)
f0=fY
goto bJ
}
ba= -1
goto i
ak:av= -44
goto l
al:av= -1
goto l
am:O=int32(uint32(c*(b+1)+6)>>(uint(ex)%32))+ex
goto an
v:C=e3
goto a
g:cs=int32(*_i16(a,uint32(l14+bf<<1)))
eP=cs>>31
B=as+(eP-(eP^cs))
if B<=0{e3= -1
goto v
}
eQ=1
eR=as^ -1+R<<(uint(eQ)%32)
eS=cs+eQ
if R<=eS{goto ch
}
eT=0
ci:ct=eT+eS
cu=bc+bg-base.B2i32(ct<eR)
if B<R{goto cj
}
eY=bc
eZ=R
ck:cw=int32(int64(cr)+int64(ct<<(uint(bg)%32)))
if cu<17{goto cl
}
if uint32(O)<=uint32(l1){goto w
}
if uint32(S)<=uint32(cj){goto w
}
C= -70
goto a
ap:bf=k
cr=P
bg=A
S=Q
goto g
j:if l==ar{goto cm
}
if uint32(l)<uint32(k+24){goto cn
}
cm=k
eD=P
bd=Q
co:if uint32(O)<=uint32(l1){goto x
}
if uint32(bd)<=uint32(cj){goto x
}
C= -70
goto a
cm:bk=as
bl=P
bm=A
T=Q
goto e
y:if uint32(be+3)<=uint32(l){goto cp
}
eN=be
eO=cn
au=A
cq:cq=int32(int64((l-eN)<<(uint(au)%32))+int64(eO))
if au<15{goto cr
}
if uint32(O)<=uint32(l1){goto z
}
if uint32(at)<=uint32(cj){goto z
}
C= -70
goto a
cn:be=k
cn=P
at=Q
goto y
cs:be=eH
cn=eG
at=eF
goto y
x:eE=int32(int64(eD)+int64(int32(65535)<<(uint(A)%32)))
*_u16(a,uint32(bd))=uint16(eE)
eF=bd+2
eG=int32(uint32(eE)>>16)
eH=cm+24
if uint32(cm+48)<=uint32(l){cm=eH
eD=eG
bd=eF
goto co
}
goto cs
cp:co=be
eI=cn
cp=A
ct:eJ=3
eK=int32(int64(eJ<<(uint(cp)%32))+int64(eI))
eL=co+eJ
eM=cp+2
if uint32(co+6)<=uint32(l){co=eL
eI=eK
cp=eM
goto ct
}
eN=eL
eO=eK
au=eM
goto cq
cr:bf=l
cr=cq
bg=au+2
S=at
goto g
z: *_u16(a,uint32(at))=uint16(cq)
bf=l
cr=int32(uint32(cq)>>16)
bg=au-14
S=at+2
goto g
ch:eT=eR
goto ci
cj:eU=bc
eV=R
cu:eW=1
eX=eU-eW
cv=eV>>(uint(eW)%32)
if B<cv{eU=eX
eV=cv
goto cu
}
eY=eX
eZ=cv
goto ck
cl:bh=cw
bi=S
bj=cu
cv:e1=bf+1
if uint32(ar)<=uint32(e1){bk=B
bl=bh
bm=bj
T=bi
goto e
}
e2=1
if B!=e2{k=e1
as=B
bc=eY
eB=base.B2i32(ct!=e2)
P=bh
A=bj
Q=bi
R=eZ
goto ao
}
bk=B
bl=bh
bm=bj
T=bi
goto e
w: *_u16(a,uint32(S))=uint16(cw)
e0=16
bh=int32(uint32(cw)>>(uint(e0)%32))
bi=S+2
bj=cu-e0
goto cv
k: *_u16(a,uint32(T))=uint16(bl)
e3=T+gF-l0
goto v
ar:cO= -44
goto aS
as:e8=1
gG=int32(int64(e)+int64(e8))
*_u16(a,uint32(h+ay<<(uint(e8)%32)))=uint16(gG)
goto aD
at:fa=e9
goto au
aw:fd=1
gH=fb+fd
*_u16(a,uint32(az+2))=uint16(gH)
*_u8(a,uint32(bn+t))=uint8(cz)
U=bn-fd
goto ax
ay:fh=0
bo=fh
D=fh
cw:bp=int32(*_i16(a,uint32(l14+D<<1)))
if bp<=0{cD=bo
goto A
}
if bp!=1{goto cx
}
cB=bo
cy: *_u8(a,uint32(cB+t))=uint8(D)
fm=cB
cz:cC=(fm+ax)&n
if uint32(U)<uint32(cC){fm=cC
goto cz
}
cD=cC
A:if b!=D{bo=cD
D=D+1
goto cw
}
goto aF
cx:cA=bo
fi=0
cA: *_u8(a,uint32(cA+t))=uint8(D)
fj=cA
cB:bq=(fj+ax)&n
if uint32(U)<uint32(bq){fj=bq
goto cB
}
*_u8(a,uint32(bq+t))=uint8(D)
fk=bq
cC:aA=(fk+ax)&n
if uint32(U)<uint32(aA){fk=aA
goto cC
}
fl=fi+2
if fl!=bp&32766{cA=aA
fi=fl
goto cA
}
if bp&1==0{cD=aA
goto A
}
cB=aA
goto cy
aA:cF=0
fs=fq&1073741816
cD:u=cF+(aB+fn)
*_i64(a,uint32(u+68))=g
*_i64(a,uint32(u+60))=g
*_i64(a,uint32(u+52))=g
*_i64(a,uint32(u+44))=g
*_i64(a,uint32(u+36))=g
*_i64(a,uint32(u+28))=g
*_i64(a,uint32(u+20))=g
*_i64(a,uint32(u+12))=g
ft=cF- -64
fu=fs-8
if fu!=0{cF=ft
fs=fu
goto cD
}
if fr==0{goto m
}
fv=ft+8
goto aB
aG:fC=e5
goto aH
aI:cK=0
goto aL
aM:fM=fL
goto aN
aR:bv=base.I32_extend16_s(cM)
*_i32(a,uint32(F-4))=V-bv
fQ=c-31+base.I32_clz(bv-1)
*_i32(a,uint32(F))=fQ<<16-bv<<(uint(fQ)%32)
cN=V+bv
goto n
aP: *_i32(a,uint32(F))=fN+65536
cN=V
goto n
aT:fS=av
goto aU
}
func Fn15042(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,l,n,d,o,g,e,p,q,r,h,s,f int32
var t int32
var c int64
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-80
m.G0=b
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l1)+4)
if l==n{goto d
}
d=Fn15043(m,l1,27895376,27895388,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{f=0
goto b
}
g= *_i32(a,uint32(l2))
if g==0{goto e
}
c=0
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
e=1
*_u8(a,uint32(b)+75)=uint8(e)
*_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+32)= -1
*_i32(a,uint32(b)+28)=l0
p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+28)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,d,b+20,g,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(b)+44)
if h==1{goto f
}
g:f=base.B2i32(h==1)
b:m.G0=b+80
return f
c:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+4)=486
*_i32(a,uint32(b)+8)=9332945
*_i32(a,uint32(b))=8689443
Fn15040(m,8630820,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:f=1
goto b
a:return 0
f:s= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l2))=s
goto g
}
func Fn15452(m*base.Module,l0 int32){a:=m.M
var b,k,l,c,n,o,d,p,q,e,r,s,f,t,u,g int32
var v,w,h,x,y,i,z,A,j,B,C int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f: *_i32(a,uint32(l0))=0
c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
h: *_i32(a,uint32(l0)+12)=0
d= *_i32(a,uint32(l0)+16)
if d!=0{goto i
}
j: *_i32(a,uint32(l0)+16)=0
e= *_i32(a,uint32(l0)+24)
if e!=0{goto k
}
l: *_i32(a,uint32(l0)+24)=0
f= *_i32(a,uint32(l0)+32)
if f!=0{goto m
}
n: *_i32(a,uint32(l0)+32)=0
g= *_i32(a,uint32(l0)+4)
if g!=0{goto o
}
p: *_i32(a,uint32(l0)+4)=0
h= *_i32(a,uint32(l0)+8)
if h!=0{goto q
}
r: *_i32(a,uint32(l0)+8)=0
i= *_i32(a,uint32(l0)+28)
if i!=0{goto s
}
t: *_i32(a,uint32(l0)+28)=0
j= *_i32(a,uint32(l0)+40)
if j!=0{goto u
}
b: *_i32(a,uint32(l0)+40)=0
goto d
e:k= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
g:n= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
i:p= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[p].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto j
k:r= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[r].(func(*base.Module,int32))(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto l
m:t= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto n
o:v= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[v].(func(*base.Module,int32))(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto p
q:x= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[x].(func(*base.Module,int32))(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto r
s:z= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[z].(func(*base.Module,int32))(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto t
u:B= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[B].(func(*base.Module,int32))(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn15526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,u,c,d,v,e,k,w,l,n,f,x,y,h,o,z int32
var p,q,r,s,g,A,B,i,t,b int32
_,_=x,A
j=0
u=m.G0
c=u-32
m.G0=c
if l0==j{b=j
goto a
}
d=1
if l2<=0{b=d
goto a
}
v= *_i32(a,uint32(l0)+44)
if v<=0{b=d
goto a
}
e= *_i32(a,uint32(l0)+40)
if e==0{b=d
goto a
}
k= *_i32(a,uint32(e))
if k==0{b=d
goto a
}
w= *_i32(a,uint32(k)+36)
switch w{case 0:goto c
case 1:goto d
default:b=d
case 4:goto e
}
a:m.G0=c+32
return b
e:h=l1
o=l2
f:z=int32(*_u8(a,uint32(h)))
p=z-9
if int32(1)<<(uint(p)%32)&8388627!=0{goto g
}
q=0
h:if q==0{goto i
}
i=1
t=o-i
if t!=0{h=h+i
o=t
goto f
}
b=i
goto a
d:l= *_i32(a,uint32(e)+4)
n= *_i32(a,uint32(l)+8)
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=n
f=0
x=Fn15486(m,l0,l,528,2,n,f,f,f,9725673,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=f
goto a
c:b=0
goto a
b:return 0
g:q=base.B2i32(uint32(p)<=23)
goto h
i:r= *_i32(a,uint32(e)+4)
s= *_i32(a,uint32(r)+8)
*_i64(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=s
g=0
A=Fn15486(m,l0,r,504,2,s,g,g,g,9764482,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=g
goto a
}
func Fn15529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,g,b,p,h,e,q,r,f,s,t,u,v,w int32
var x,y,i,z,A,B,j,C,D,E,F,k,d,c,G int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0)+20)
if g<b{goto e
}
if b<=0{goto f
}
if 536870911<uint32(b){goto g
}
h=1
e=int32(uint32(b+h)>>(uint(h)%32))+b
h:q= *_i32(a,uint32(l0)+24)
r= *(*int32)(unsafe.Add(a,_consts[131]))
f=m.T0[r].(func(*base.Module,int32,int32)int32)(m,q,e<<2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f!=0{goto i
}
t=int32(*_u8(a,uint32(l0)+28))
if t&2==0{goto j
}
u= *_i32(a,uint32(l0))
Fn15273(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
b:G=m.G0
m.G0=G+32
return c
d:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(k+d<<2))=l1
*_i32(a,uint32(l0)+16)=d+1
*_i32(a,uint32(l0)+12)=l1
c=d
goto b
e:p= *_i32(a,uint32(l0)+24)
k=p
d=g
goto c
i: *_i32(a,uint32(l0)+20)=e
*_i32(a,uint32(l0)+24)=f
F= *_i32(a,uint32(l0)+16)
k=f
d=F
goto c
j:j=0
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(l0))
Fn15147(m,j,C,D,23,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= -1
goto b
g:w=int32(*_u8(a,uint32(l0)+28))
if w&2!=0{goto k
}
i=0
z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(l0))
Fn15147(m,i,z,A,23,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c= -1
goto b
f:e=4
goto h
a:return 0
k:x= *_i32(a,uint32(l0))
Fn15273(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -1
goto b
}
func Fn16235(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,e,n,o,f,p,q,d int32
var c,g,h float64
i=m.G0
b=i-48
m.G0=b
if l0==0{goto a
}
if l1!=1{goto e
}
k= *_i32(a,uint32(l0)+20)
if k<=0{goto f
}
e= *_i32(a,uint32(l0)+16)
if e==0{goto c
}
n= *_i32(a,uint32(e))
if n==3{d=e
goto d
}
Fn16188(m,l0,1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
if f==0{goto c
}
p= *_i32(a,uint32(f))
if p==3{d=f
goto d
}
c: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
a:m.G0=b+48
return
e: *_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
f: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
d:c= *_f64(a,uint32(d)+16)
if base.F64_ge(c,float64(-0.5))==0{goto g
}
if base.F64_lt(c,float64(0.5))!=0{*_f64(a,uint32(d)+16)=base.F64_copysign(float64(0),c)
goto a
}
g:g=base.F64_floor(c)
if base.F64_ge(base.F64_sub(c,g),float64(0.5))!=0{goto h
}
h=g
i: *_f64(a,uint32(d)+16)=h
goto a
h:h=base.F64_add(g,float64(1))
goto i
}
func Fn16550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var l,w,b,x,h,n,o,f,i,p,y,j,k,q,r,c int32
var e,s,t,z,A,g,B,C,u,v,d int32
l=0
w=m.G0
b=w-16
m.G0=b
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=l
if l0!=0{goto d
}
e: *_i32(a,uint32(l7))=80
d= -1
a:m.G0=b+16
return d
f:h=0
if l6!=0{goto g
}
n=h
h:if n!=0{d=h
goto a
}
o=b+8
f=0
*_i32(a,uint32(o))=f
i= *_i32(a,uint32(l0)+720)
if i==f{j=f
goto c
}
p= *_i32(a,uint32(i)+12)
if p==0{j=f
goto c
}
*_i32(a,uint32(b+12))=p
y= *_i32(a,uint32(i)+16)
*_i32(a,uint32(o))=y
j=1
c:if j==0{d=h
goto a
}
k=0
*_i32(a,uint32(l3))=k
*_i32(a,uint32(l4))=k
q= *_i32(a,uint32(b)+12)
if q==k{goto b
}
r= *_i32(a,uint32(b)+8)
if r<=0{goto b
}
c=q
e=r
i:if e==0{goto j
}
if uint32(e)<6{goto b
}
if e&-2==6{goto b
}
s=8
t=e-s
z=int32(*_u8(a,uint32(c)+7))
A=int32(*_u8(a,uint32(c)+6))
g=z|A<<(uint(s)%32)
if uint32(t)<uint32(g){goto b
}
B=int32(*_u8(a,uint32(c)+4))
C=int32(*_u8(a,uint32(c)+5))
u=8
v=c+u
if C|B<<(uint(u)%32)!=l1{c=v+g
e=t-g
goto i
}
*_i32(a,uint32(l4))=g
*_i32(a,uint32(l3))=v
d=1
goto a
d:x= *_i32(a,uint32(l0))
if x==0{goto f
}
goto e
g:n=l2&4096
goto h
b: *_i32(a,uint32(l7))=80
d= -1
goto a
j:d=0
goto a
}
func Fn16819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,b,j,k,f,l,g,n,o,p,h,q,r,s,c int32
var t,u,v,i,w int32
d= *_i32(a,uint32(l1)+8)
if d!=0{goto c
}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9121362,1721,8543368)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
e: *_i32(a,uint32(l1)+8)=0
g=e+1
*_i32(a,uint32(l1))=g+b
n= *_i32(a,uint32(l0)+952)
if n!=0{goto b
}
if b==0{goto f
}
*_i32(a,uint32(l0)+2148)=0
r= *_i32(a,uint32(l0)+2152)
Fn18829(m,r,9121362,1732)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=Fn18826(m,b,9121362,1733)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+2152)=c
if c==0{goto g
}
*_i32(a,uint32(l0)+2148)=b
if b==0{goto b
}
base.MemoryCopy(m,c,g,b)
b:return 1
c:e= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(e)))
if d-1==b{goto e
}
goto d
a:return 0
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9121362,1727,8543368)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn16899(m,l0,50,271,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
g: *_i32(a,uint32(l0)+2148)=0
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9121362,1736,8543368)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
}
func Fn16940(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,A,n,o,h,p,e,i,c,j,d,q,k,B,r,C int32
var s,D,t,u,v,w,x,f,b,g,y,z int32
l=0
A= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(A))
if n==65536{goto c
}
if n!=131071{goto d
}
h=24124560
e: *_i32(a,uint32(l1))=0
p= *_i32(a,uint32(h))
if p!=0{goto f
}
*_i32(a,uint32(l2))=0
g:z=191
h:return z
c:h=24124496
goto e
d:o= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l2))=o
*_i32(a,uint32(l1))=o
return 0
f:e=h+12
i=p
c=l
j=1
d=l
i:q= *_i32(a,uint32(e-8))
if q==0{goto j
}
k=m.T0[q].(func(*base.Module)int32)(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
r=Fn16939(m,l0,k)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if c!=0{goto k
}
s=j
l:if s==0{goto m
}
if r!=0{f=i
b=d
g=1
goto a
}
t=i
n:u= *_i32(a,uint32(k))
v=u
w=t
x=u
o: *_i32(a,uint32(l1))=v
f=w
b=x
g=0
a:y= *_i32(a,uint32(e))
if y!=0{e=e+12
i=y
c=f
j=g
d=b
goto i
}
*_i32(a,uint32(l2))=b
if b!=0{z=0
goto h
}
goto g
j:f=0
b=d
g=1
goto a
b:return 0
k:s=0
goto l
m:if r!=0{f=c
b=d
g=1
goto a
}
if j==0{D= *_i32(a,uint32(k))
v=D
w=c
x=d
goto o
}
t=c
goto n
}
func Fn16988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,d,q,r,e,s,t,u,f,v,w,g,h,x,y,z int32
var A,B,C,b,D,E,c,F,i int32
var j,k,l,n,o int64
p= *_i32(a,uint32(l0)+1896)
j= *_i64(a,uint32(p)+688)
k=base.I64_div_u_s(j,int64(1000000000))
d= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(d)+116)
r=int32(*_u8(a,uint32(q)+40))
if r&8!=0{goto b
}
e= *_i32(a,uint32(d))
if e<772{goto b
}
if e==65536{goto b
}
if 604800000000000<uint64(j){goto e
}
l=k
f:o=l
g:t=Fn18870(m,l1,o&4294967295,4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto h
}
f= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(f)+116)
w=int32(*_u8(a,uint32(v)+40))
if w&8!=0{goto c
}
g= *_i32(a,uint32(f))
if g<772{goto c
}
if g==65536{goto c
}
h=4258
x=Fn18870(m,l1,base.I64_extend_i32_u(l2),4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=h
goto d
}
z=Fn18873(m,l1,l3,8,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=h
goto d
}
c:B=Fn18859(m,l1,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{i=1
goto i
}
b=4265
d:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123781,b,8798648)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=c
i:return i
b:s= *_i32(a,uint32(l0)+952)
if s!=0{goto j
}
n=k
k:o=n
goto g
e:l=604800
goto f
j:n=0
goto k
a:return 0
h:b=4251
goto d
}
func Fn17007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,q,b,r,c,s,t,u,g,v,w,x,y,h,f int32
var i,z,j,A,k,B,l,C,n,D,o,E,p,F,d int64
_=x
e=0
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l2))
c=Fn16996(m,e,e,r,l3)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if c==0{f=e
goto c
}
if 9<=uint32(c){goto d
}
w= *_i32(a,uint32(l2))
x=Fn16996(m,b+8,l1,w,l3)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
h=1
i=int64(*_u8(a,uint32(b)+8))
if c==h{d=i
goto a
}
z=int64(*_u8(a,uint32(b)+9))
j=z|i<<8
if c==2{d=j
goto a
}
A=int64(*_u8(a,uint32(b)+10))
k=A|j<<8
if c==3{d=k
goto a
}
B=int64(*_u8(a,uint32(b)+11))
l=B|k<<8
if c==4{d=l
goto a
}
C=int64(*_u8(a,uint32(b)+12))
n=C|l<<8
if c==5{d=n
goto a
}
D=int64(*_u8(a,uint32(b)+13))
o=D|n<<8
if c==6{d=o
goto a
}
E=int64(*_u8(a,uint32(b)+14))
p=E|o<<8
if c==7{d=p
goto a
}
F=int64(*_u8(a,uint32(b)+15))
d=F|p<<8
a: *_i64(a,uint32(l0))=d
f=h
c:m.G0=b+16
return f
b:return 0
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn17929(m,9121468,641,8481719)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=0
Fn17930(m,13,223,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f=e
goto c
}
func Fn17813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,s,t,u,v,w,i,x,d,j,c,y,z,A,B,C int32
var k,D,e,E,F,G,l,n,H,I,J,K,L,o,p,q int32
var r,f,g,h,N,O,P int32
b=0
s= *_i32(a,uint32(l0)+80)
Fn17373(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
u= *_i32(a,uint32(l0)+84)
Fn17307(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
if l4!=0{d=l4
j=b
goto c
}
w= *_i32(a,uint32(l0)+104)
i=Fn17281(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{d=i
j=i
goto c
}
return 0
a:return 0
c:c=Fn17372(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c!=0{goto d
}
q=b
r=b
e:f=q
g=r
h=0
b:Fn17307(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17285(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17373(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return h
d:z=Fn17374(m,c,l1,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto f
}
e=Fn17308(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e==0{goto g
}
F=Fn17342(m,e,24142280,c,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto h
}
*_i32(a,uint32(l0)+84)=e
*_i32(a,uint32(l0)+80)=c
l=0
n=Fn17828(m,l0,l1,l2,l3,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n!=0{f=l
g=b
h=n
goto b
}
I= *_i32(a,uint32(l0)+80)
Fn17373(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
K= *_i32(a,uint32(l0)+84)
Fn17307(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
o=l
p=b
i:q=o
r=p
goto e
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9121321,166,8873520)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=0
Fn17930(m,16,524291,k,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o=b
p=c
goto i
g:f=0
g=c
h=b
goto b
h:f=e
g=c
h=b
goto b
}
func Fn17994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n,o,p,c,h,q,i,r,j,s,t,u,d,v,k int32
var w,x,e,y,z,A,B,f,C,D,l,E,F,G,b int32
g=0
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
c=p-16
m.G0=c
h=0
*_i32(a,uint32(c)+12)=h
q= *_i32(a,uint32(l0)+4)
if q==h{b=g
goto b
}
i=Fn18084(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i<0{b=g
goto b
}
j= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(j)+36)
if s==0{goto d
}
k= *_i32(a,uint32(j)+56)
if k==0{goto e
}
z=int32(*_u8(a,uint32(l0)+9))
if z&8!=0{goto f
}
D= *_i32(a,uint32(l0)+16)
l=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,D,l1,c+12,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F|2048
if l2==0{b=l
goto b
}
G= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=G
b=l
b:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121063,310,8430176)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
Fn17930(m,6,188,d,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=d
goto b
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9121063,315,8430176)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=0
Fn17930(m,6,188,e,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=e
goto b
f:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121063,320,8430176)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
Fn17930(m,6,188,f,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=f
goto b
}
func Fn18693(m*base.Module)int32{a:=m.M
var b,n,o,p,q,r,s,t,u,v,w,d,x,e,y,z int32
var f,A,g,B,h,C,D,E,F,G,H,I,J,K,L,i int32
var c,j,N,O,k,P,Q,l,R,S,T,U,V,W int32
_,_,_,_,_,_,_,_,_=p,s,v,E,H,K,N,P,R
b=Fn18827(m,20,9133430,169)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto d
}
o= *_i32(a,uint32(b)+8)
p=Fn17982(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+12)
s=Fn17982(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+4)
v=Fn17982(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
*_i32(a,uint32(b))=d
x= *_i32(a,uint32(b)+8)
if x==d{goto e
}
f:z= *_i32(a,uint32(b)+12)
if z==0{goto g
}
h:g=1
B= *_i32(a,uint32(b)+4)
if B!=0{c=g
goto b
}
h=Fn17984(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+4)=h
if h!=0{c=g
goto b
}
c:D= *_i32(a,uint32(b)+8)
E=Fn17982(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+12)
H=Fn17982(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+4)
K=Fn17982(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=0
*_i32(a,uint32(b))=i
c=i
b:if c!=0{goto i
}
j= *_i32(a,uint32(b)+8)
N=Fn17982(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k= *_i32(a,uint32(b)+12)
P=Fn17982(m,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l= *_i32(a,uint32(b)+4)
R=Fn17982(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=0
Fn17985(m,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17985(m,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17985(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,b,9133430,199)
a=m.M
W=m.ExcPending
if W==0{return 0
}
a:return 0
d:return 0
e:e=Fn17984(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=e
if e==0{goto c
}
goto f
g:f=Fn17984(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f==0{goto c
}
goto h
i:return b
}
func Fn18722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t int64
var N,O,u,P,v,d,Q,i,R,w,e,g,f,l,x,y int32
var z,b,h,n,S,T,j,A,B,U,V,C,W,c,o,p int32
var D,E,F,G,X,k,q,H,I,Y,Z,J,aa,r,ab,K int32
var s,L int32
t=base.I64_extend_i32_u(l0)<<6
if int64(uint64(t)>>32)!=0{goto h
}
d=base.I32_wrap_i64(t)
Q=m.G0
i=Q-16
m.G0=i
*_i32(a,uint32(l1))=0
R= *(*int32)(unsafe.Add(a,_consts[132]))
if R!=11643{goto b
}
if 4294967168<uint32(d){q=48
goto c
}
w=64
if 4294967168<=uint32(d){goto i
}
if uint32(d)<11{goto j
}
e=(d+19)& -16
k:g=Fn38022(m,e+76)
a=m.M
if g==0{goto l
}
f=g-8
if 63&g==0{goto m
}
l=g-4
x= *_i32(a,uint32(l))
y=(w+g-1)&-64-8
if uint32(y-f)<=15{goto n
}
z=0
o:b=y+z
h=b-f
n=x&-8-h
if x&3==0{goto p
}
T= *_i32(a,uint32(b)+4)
j=1
A=2
*_i32(a,uint32(b)+4)=n|T&j|A
B=b+n
U= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=U|j
V= *_i32(a,uint32(l))
*_i32(a,uint32(l))=h|V&j|A
C=h+f
W= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=W|j
Fn38026(m,f,h)
a=m.M
c=b
d:o= *_i32(a,uint32(c)+4)
if o&3==0{goto e
}
p=o& -8
if uint32(p)<=uint32(e+16){goto e
}
D=1
*_i32(a,uint32(c)+4)=e|o&D|2
E=c+e
F=p-e
*_i32(a,uint32(E)+4)=F|3
G=c+p
X= *_i32(a,uint32(G)+4)
*_i32(a,uint32(G)+4)=X|D
Fn38026(m,E,F)
a=m.M
e:k=c+8
f:if k==0{q=48
goto c
}
*_i32(a,uint32(i+12))=k
q=0
c:if q!=0{goto b
}
H= *_i32(a,uint32(i)+12)
*_i32(a,uint32(l1))=H
L=H
q:m.G0=i+16
return L
h:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9131873,160,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=0
Fn17930(m,15,127,u,u)
a=m.M
P=m.ExcPending
if P==0{v=0
*_i32(a,uint32(l1))=v
return v
}
a:return 0
b: *_i32(a,uint32(l1))=0
I=d- -64
if uint32(I)<uint32(d){goto r
}
r=Fn18826(m,I,9131873,160)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1))=r
K=0
if r==K{s=K
goto g
}
s=(r+63)& -64
g:L=s
goto q
i: *(*int32)(unsafe.Add(a,_consts[58]))=48
k=0
goto f
j:e=16
goto k
l:k=0
goto f
m:c=f
goto d
n:z=w
goto o
p: *_i32(a,uint32(b)+4)=n
S= *_i32(a,uint32(f))
*_i32(a,uint32(b))=S+h
c=b
goto d
r:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9131873,160,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
J=0
Fn17930(m,15,127,J,J)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
s=0
goto g
}
func Fn18962(m*base.Module,l0 int32)int32{a:=m.M
var r,c,s,t,u,d,v,w,x,y,z,A,B,C,D,e int32
var f,E,F,G,g,H,h,i,I,J,K,j,L,k,l,N int32
var O,P,n,Q,o,p,R,S,T,q,b int32
r= *_i32(a,uint32(l0)+40)
c=Fn18739(m,r,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto c
}
w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{b=0
goto b
}
y=int32(*_u8(a,uint32(c)+36))
if y&2!=0{b=1
goto b
}
z= *_i32(a,uint32(l0)+96)
A= *_i32(a,uint32(z))
if base.B2i32(A==1)==0{b=0
goto b
}
B= *_i32(a,uint32(l0)+88)
Fn18829(m,B,9131519,1379)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(l0)+88)=0
if l0==0{goto d
}
D= *_i32(a,uint32(l0)+40)
e=D
e:f=Fn18739(m,e,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f!=0{goto f
}
g=1
g:if l0==0{goto h
}
H= *_i32(a,uint32(l0)+40)
h=H
i:i=Fn18739(m,h,10)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if i!=0{goto j
}
j=1
k:if l0==0{goto l
}
L= *_i32(a,uint32(l0)+40)
k=L
m:l=Fn18739(m,k,11)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l!=0{goto n
}
n=1
o:if l0==0{goto p
}
Q= *_i32(a,uint32(l0)+40)
o=Q
q:p=Fn18739(m,o,15)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if p!=0{goto r
}
q=1
s:b=base.B2i32(g+j+n+q==4)
b:return b
a:return 0
c:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
Fn17930(m,15,786691,d,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
d:e=0
goto e
f:F=Fn19224(m,f,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=F
goto g
h:h=0
goto i
j:J=Fn19224(m,i,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=J
goto k
l:k=0
goto m
n:O=Fn19224(m,l,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=O
goto o
p:o=0
goto q
r:S=Fn19224(m,p,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q=S
goto s
}
func Fn19075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,c,l,r,h,s,t,u,v,w,x,y,n,z,i,o int32
var d,A,j,e,B,C,D,f,g,k,E,p,F,b int32
q=m.G0
c=q-16
m.G0=c
if l0==0{goto g
}
*_i32(a,uint32(c)+4)=l0
l=Fn19067(m,c+4,24335552,68,12,11749)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l!=0{k=l
goto d
}
h=0
s=Fn19032(m,28164116,11750)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{b=h
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[133]))
if u==0{b=h
goto b
}
if l3==0{goto e
}
v= *(*int32)(unsafe.Add(a,_consts[134]))
w= *_i32(a,uint32(v))
if w==1{goto e
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9130578,82,8576950)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n=0
Fn17930(m,8,786703,n,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=h
b:m.G0=c+16
return b
g:b=0
goto b
d:if l1!=0{goto h
}
i:p=1
if l2==0{b=p
goto b
}
F= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l2))=F
b=p
goto b
a:return 0
e:i=0
o= *(*int32)(unsafe.Add(a,_consts[135]))
if o==i{g=i
goto f
}
d=Fn19446(m,o,c+4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d<0{g=i
goto f
}
j= *(*int32)(unsafe.Add(a,_consts[135]))
e=0
if j==e{f=e
goto c
}
if d<0{f=e
goto c
}
B= *_i32(a,uint32(j))
if B<=d{f=e
goto c
}
C= *_i32(a,uint32(j)+4)
D= *_i32(a,uint32(C+d<<2))
f=D
c:g=f
f:if l3==0{}
if g!=0{k=g
goto d
}
b=0
goto b
h:E= *_i32(a,uint32(k)+4)
*_i32(a,uint32(l1))=E
goto i
}
func Fn19077(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,i,p,g,q,r,s,t,u,v,w,j,x,k,d int32
var y,h,e,z,A,B,f,l,n,C,D,c int32
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b))=b+4
if l2==0{goto e
}
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
i=Fn19067(m,b,24335360,48,4,11751)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if i==0{goto f
}
l=i
g:n=1
if l0==0{c=n
goto b
}
C= *_i32(a,uint32(l))
D= *_i32(a,uint32(C))
*_i32(a,uint32(l0))=D
c=n
b:m.G0=b+16
return c
e:c=0
goto b
a:return 0
f:g=0
q=Fn19032(m,28164116,11750)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{c=g
goto b
}
s= *(*int32)(unsafe.Add(a,_consts[133]))
if s==0{c=g
goto b
}
t= *(*int32)(unsafe.Add(a,_consts[134]))
u= *_i32(a,uint32(t))
if base.B2i32(u==1)==0{goto h
}
k= *(*int32)(unsafe.Add(a,_consts[136]))
if k!=0{goto i
}
d:c=0
goto b
h:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9130578,127,8576852)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,8,786703,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=g
goto b
j:h= *(*int32)(unsafe.Add(a,_consts[136]))
e=0
if h==e{f=e
goto c
}
if d<0{f=e
goto c
}
z= *_i32(a,uint32(h))
if z<=d{f=e
goto c
}
A= *_i32(a,uint32(h)+4)
B= *_i32(a,uint32(A+d<<2))
f=B
c: *_i32(a,uint32(b))=f
l=b
goto g
i:d=Fn19446(m,k,b+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if 0<=d{goto j
}
goto d
goto d
}
func Fn19368(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,b,n,d,o,p,q,e,r,s,f,t,g,u int32
var v,w,x,h,y,z,A,B,i,C,D,c,E int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
b=Fn18827(m,116,9134176,74)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto e
}
f:c=0
b:E=m.G0
m.G0=E+32
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:d=Fn19029(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+108)=d
if d==0{goto g
}
*_i32(a,uint32(b)+84)=1
f=Fn19013(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+104)=f
if f==0{goto c
}
*_i32(a,uint32(b)+4)=l0
g= *(*int32)(unsafe.Add(a,_consts[137]))
*_i32(a,uint32(b)+12)=g
u= *_i32(a,uint32(g)+36)
*_i32(a,uint32(b)+88)=u& -1025
v=Fn18786(m,9,b,b+76)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto c
}
x= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(x)+28)
if h==0{goto h
}
y=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto i
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9134176,106,8709801)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,4,786693,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:Fn19369(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto f
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9134176,81,8709801)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,4,524303,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,b,9134176,82)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=0
goto b
h:c=b
goto b
i:c=b
goto b
}
func Fn19627(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,O,s,k,f,g,P,Q,R,c,S,t,u,T,U int32
var l,n,V,v,e,h,W,X,Y,d,Z,w,x,aa,ab,o int32
var p,ac,y,q,ad,z,A,B,C,ae,D,r,af,E,F,G int32
var H,I,J,ag,K,L,ah,N,b int32
i=0
j=1
if l1==i{b=j
goto a
}
if l0==l1{b=j
goto a
}
if l0==0{goto b
}
if l1==0{goto g
}
O= *_i32(a,uint32(l1))
s=O
h:if s<=0{b=j
goto a
}
k=i
f=i
i:g=0
if l1==g{c=g
goto c
}
if f<0{c=g
goto c
}
P= *_i32(a,uint32(l1))
if P<=f{c=g
goto c
}
Q= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(Q+f<<2))
c=R
c:if c==0{goto b
}
S= *_i32(a,uint32(c))
switch S{case 0:goto j
case 1:goto k
default:b=0
}
a:return b
b:b=0
goto a
g:s= -1
goto h
e:if l0==0{goto l
}
V= *_i32(a,uint32(l0))
v=V
m:if v<=k{goto b
}
e=k
n:h=0
if l0==h{d=h
goto d
}
if e<0{d=h
goto d
}
W= *_i32(a,uint32(l0))
if W<=e{d=h
goto d
}
X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X+e<<2))
d=Y
d:if d==0{goto b
}
Z= *_i32(a,uint32(d))
switch Z{case 0:goto o
case 1:goto p
default:b=0
goto a
}
k:u= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(u)+4)
U= *_i32(a,uint32(u))
l=U
n=T
goto e
j:t= *_i32(a,uint32(c)+4)
l=t
n=t
goto e
l:v= -1
goto m
f:ac= *_i32(a,uint32(o)+4)
y=256
q=ac&y
ad= *_i32(a,uint32(n)+4)
if q!=ad&y{goto q
}
A=Fn17056(m,o,n)
a=m.M
if q!=0{goto r
}
B=A
s:C=B
t:if 0<=C{goto u
}
L=e+1
if l0==0{goto v
}
ah= *_i32(a,uint32(l0))
N=ah
w:if L<N{e=L
goto n
}
goto b
p:x= *_i32(a,uint32(d)+4)
aa= *_i32(a,uint32(x)+4)
ab= *_i32(a,uint32(x))
o=aa
p=ab
goto f
o:w= *_i32(a,uint32(d)+4)
o=w
p=w
goto f
q:if q!=0{goto x
}
z=1
y:C=z
goto t
x:z= -1
goto y
r:B=0-A
goto s
u:ae= *_i32(a,uint32(p)+4)
D=256
r=ae&D
af= *_i32(a,uint32(l)+4)
if r!=af&D{goto z
}
F=Fn17056(m,p,l)
a=m.M
if r!=0{goto A
}
G=F
B:H=G
C:if 0<H{b=0
goto a
}
I=1
J=f+I
if l1==0{goto D
}
ag= *_i32(a,uint32(l1))
K=ag
E:if K<=J{b=I
goto a
}
k=e
f=J
goto i
z:if r!=0{goto F
}
E=1
G:H=E
goto C
F:E= -1
goto G
A:G=0-F
goto B
D:K= -1
goto E
v:N= -1
goto w
}
func Fn19878(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,r,k,b,s,t,u,d,e,v,l,n,w,x,y int32
var z,A,o,B,C,p,f,g,h,i,D,E,q,F,G,H int32
var I int32
if l0!=0{goto f
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9135135,122,8451472)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=0
Fn17930(m,11,786690,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn19975(m,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=0
g:return p
b:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9135135,i,8451472)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=0
Fn17930(m,11,g,q,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn19975(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0))
if H==0{goto h
}
c:return 0
f:j= *_i32(a,uint32(l0))
if j!=0{b=j
goto d
}
c=Fn19435(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c!=0{goto i
}
j:if c!=0{b=c
goto d
}
k=0
f=k
g=524303
h=k
i=128
goto b
d:s=Fn19681(m,l1,16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
if b==0{goto k
}
u= *_i32(a,uint32(b))
d=u
l:e=Fn17136(m,24362680,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e==0{goto m
}
if l2<d{goto n
}
l=d
o:if l2<0{goto p
}
n=l
q:w=Fn19443(m,b,e,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
f=e
g=524303
h=b
i=148
goto b
a:return 0
i: *_i32(a,uint32(c)+24)=12226
goto j
e:y= *_i32(a,uint32(l0))
if y!=0{p=b
goto g
}
*_i32(a,uint32(l0))=b
return b
k:d= -1
goto l
m:f=0
g=524301
h=b
i=144
goto b
n:l=l2
goto o
p:n=d
goto q
h:Fn19439(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn19881(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,D,o,p,d,q,k,f,E,F,G,g,r,H,s int32
var t,I,u,l,J,v,w,e,x,n,h,K,L,N,i,y int32
var O,z,A,P,B,C,Q,R,S,b int32
c= *_i32(a,uint32(l1)+200)
if c==0{goto e
}
j= *_i32(a,uint32(c)+4)
if j==0{goto f
}
if j==0{goto h
}
D= *_i32(a,uint32(j))
o=D
i:if o<=0{goto f
}
p=0
d=p
j:q=2
k= *_i32(a,uint32(c)+4)
f=0
if k==f{g=f
goto b
}
if d<0{g=f
goto b
}
E= *_i32(a,uint32(k))
if E<=d{g=f
goto b
}
F= *_i32(a,uint32(k)+4)
G= *_i32(a,uint32(F+d<<2))
g=G
b:r=Fn19065(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if r==l0{b=q
goto a
}
if base.B2i32(l2&16==p)|base.B2i32(r!=910)==0{b=q
goto a
}
s=d+1
t= *_i32(a,uint32(c)+4)
if t==0{goto k
}
I= *_i32(a,uint32(t))
u=I
l:if s<u{d=s
goto j
}
f:l= *_i32(a,uint32(c))
if l==0{goto e
}
if l==0{goto m
}
J= *_i32(a,uint32(l))
v=J
n:if v<=0{goto o
}
w=0
e=w
p:x=1
n= *_i32(a,uint32(c))
h=0
if n==h{i=h
goto d
}
if e<0{i=h
goto d
}
K= *_i32(a,uint32(n))
if K<=e{i=h
goto d
}
L= *_i32(a,uint32(n)+4)
N= *_i32(a,uint32(L+e<<2))
i=N
d:y=Fn19065(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if y==l0{b=x
goto a
}
if base.B2i32(l2&16==w)|base.B2i32(y!=910)==0{b=x
goto a
}
z=e+1
A= *_i32(a,uint32(c))
if A==0{goto q
}
P= *_i32(a,uint32(A))
B=P
r:if z<B{e=z
goto p
}
return 2
a:return b
e:C=3
if l2&8==0{b=C
goto a
}
Q=Fn19714(m,l1,-1,0)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
if Q!=1{b=C
goto a
}
if l2&4==0{goto s
}
g:b=3
goto a
h:o= -1
goto i
c:return 0
k:u= -1
goto l
m:v= -1
goto n
o:return 2
q:B= -1
goto r
s:S=int32(*_u8(a,uint32(l1)+133))
if S&32!=0{b=1
goto a
}
goto g
goto g
}
func Fn19949(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,z,c,q,h,A,B,C,i,D,r,s,j,E,F int32
var G,k,H,l,I,J,K,n,L,d,e,o,N,O,P,Q int32
var R,v,S,T,w,U,t,f,p,V,W,X,g,Y,x,y int32
u=0
if l0!=0{goto h
}
i:return 0
j:if d==0{goto g
}
w=c+1
if b==0{goto k
}
U= *_i32(a,uint32(b))
t=U
l:if t<=w{goto g
}
f=w
m:p=0
if b==p{g=p
goto c
}
if f<0{g=p
goto c
}
V= *_i32(a,uint32(b))
if V<=f{g=p
goto c
}
W= *_i32(a,uint32(b)+4)
X= *_i32(a,uint32(W+f<<2))
g=X
c:Y= *_i32(a,uint32(g)+8)
x=1
*_i32(a,uint32(g)+8)=Y+x
y=f+x
if t!=y{f=y
goto m
}
g:return 1
h:b= *_i32(a,uint32(l0))
if b==0{goto n
}
z= *_i32(a,uint32(b))
c=z
o: *_i32(a,uint32(l0)+4)=1
if l2== -1{goto p
}
r=base.B2i32(l2==0)
if c<=c{goto q
}
l=0
if b==l{n=l
goto d
}
if c<0{n=l
goto d
}
I= *_i32(a,uint32(b))
if I<=c{n=l
goto d
}
J= *_i32(a,uint32(b)+4)
K= *_i32(a,uint32(J+c<<2))
n=K
d:L= *_i32(a,uint32(n)+8)
d=r
e=L
b:o=Fn17136(m,24362828,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if o!=0{goto r
}
s:Fn19978(m,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto i
n:c= -1
goto o
p:if c==0{d=1
e=u
goto b
}
q=c-1
h=0
if b==h{i=h
goto e
}
if q<0{i=h
goto e
}
A= *_i32(a,uint32(b))
if A<=q{i=h
goto e
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(B+q<<2))
i=C
e:D= *_i32(a,uint32(i)+8)
d=0
e=D
goto b
q:if c==0{d=r
e=u
goto b
}
s=c-1
j=0
if b==j{k=j
goto f
}
if s<0{k=j
goto f
}
E= *_i32(a,uint32(b))
if E<=s{k=j
goto f
}
F= *_i32(a,uint32(b)+4)
G= *_i32(a,uint32(F+s<<2))
k=G
f:H= *_i32(a,uint32(k)+8)
d=r
e=H+1
goto b
a:return 0
r: *_i32(a,uint32(o)+8)=e
O=Fn19443(m,b,o,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto j
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9131783,233,8399084)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v=0
Fn17930(m,11,524303,v,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto s
k:t= -1
goto l
}
func Fn20224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,g,h,i,b,j,k,l,n,o,p,q,c,r,s,t int32
var u,v,w,x,d,y,z,A,e,B int32
if l4==0{goto d
}
if uint32(l3)<uint32(l5){goto e
}
k=int32(*_u8(a,uint32(l0)+780))
if k&1==0{goto b
}
l= *_i32(a,uint32(l0)+776)
switch l{case 0,3:goto b
case 1:goto f
default:}
g:c=l0+624
r=int32(*_u8(a,uint32(l0)+80))
if r&2!=0{goto h
}
u=Fn20214(m,c,l4,l1,l5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto c
}
i:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134324,523,8667143)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
Fn17930(m,57,102,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
d:f=Fn20223(m,l0,l1,l2,l0)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
e:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9134324,505,8667143)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=0
Fn17930(m,57,106,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
c: *_i32(a,uint32(l2))=l5
return 1
b:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9134324,518,8667143)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=0
Fn17930(m,57,102,e,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
f:n= *_i32(a,uint32(l0)+64)
o= *_i32(a,uint32(l0)+784)
p=Fn20211(m,l0+624,l0+32,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=1{goto b
}
*_i32(a,uint32(l0)+776)=2
goto g
h:s=Fn20213(m,c,l4,l1,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto i
}
goto c
goto c
}
func Fn20504(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var a2,d,a3,i,v,w,z,j,g,b,A,B,k,C,D,E int32
var F,G,l,H,I,n,J,K,L,N,O,P,Q,R,e,S int32
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,a4,a5,al,o,am,an,x,y,ao,p,h,c,ap,aq int32
var q,ar,as,at,au,av,r,aw,ax,s,ay,az,aA,aB,aC,aD int32
var aE,aF,f,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,a6,aZ,a7,t,a0,a1,u int32
var a8,a9,ba,bb int64
a2=m.G0
d=a2-16
m.G0=d
a3= *_i32(a,uint32(l7))
i=a3&7
if l8!=0{if l2==0{u=i
}else{v=l0
w=l1
z=l2
j=i
for{if j==0{a8= *_i64(a,uint32(l6))
*_i64(a,uint32(d)+8)=a8
g=8
b=d+g
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+4)
k=4
C=252645135
D=(A^int32(uint32(B)>>(uint(k)%32)))&C
E=D<<(uint(k)%32)^B
F=65535
G=A^D
l=16
H=E&F^int32(uint32(G)>>(uint(l)%32))
I=H^E
n=2
J=H<<(uint(l)%32)^G
K=858993459
L=(int32(uint32(I)>>(uint(n)%32))^J)&K
N=L^J
O=L<<(uint(n)%32)^I
P=16711935
Q=(int32(uint32(N)>>(uint(g)%32))^O)&P
R=Q^O
e=1
S=Q<<(uint(g)%32)^N
T=1431655765
U=(int32(uint32(R)>>(uint(e)%32))^S)&T
*_i32(a,uint32(b))=U^S
*_i32(a,uint32(b)+4)=U<<(uint(e)%32)^R
Fn20498(m,b,l3,e)
a=m.M
Fn20498(m,b,l4,0)
a=m.M
Fn20498(m,b,l5,e)
a=m.M
V= *_i32(a,uint32(b))
W= *_i32(a,uint32(b)+4)
X=(V^int32(uint32(W)>>(uint(e)%32)))&T
Y=X^V
Z=X<<(uint(e)%32)^W
aa=(int32(uint32(Y)>>(uint(g)%32))^Z)&P
ab=aa^Z
ac=aa<<(uint(g)%32)^Y
ad=(int32(uint32(ab)>>(uint(n)%32))^ac)&K
ae=ad<<(uint(n)%32)^ab
af=ac^ad
ag=ae&F^int32(uint32(af)>>(uint(l)%32))
ah=ag^ae
ai=ag<<(uint(l)%32)^af
aj=(int32(uint32(ah)>>(uint(k)%32))^ai)&C
*_i32(a,uint32(b))=aj^ai
*_i32(a,uint32(b)+4)=aj<<(uint(k)%32)^ah
a9= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l6))=a9
}else{}
ak=l6+j
a4=int32(*_u8(a,uint32(ak)))
a5=int32(*_u8(a,uint32(v)))
al=a4^a5
*_u8(a,uint32(w))=uint8(al)
*_u8(a,uint32(ak))=uint8(al)
o=1
am=(j+o)&7
an=z-o
if an!=0{v=v+o
w=w+o
z=an
j=am
continue
}
break
break
}
u=am
}
}else{if l2==0{u=i
}else{x=l0
y=l1
ao=l2
p=i
for{if p==0{ba= *_i64(a,uint32(l6))
*_i64(a,uint32(d)+8)=ba
h=8
c=d+h
ap= *_i32(a,uint32(c))
aq= *_i32(a,uint32(c)+4)
q=4
ar=252645135
as=(ap^int32(uint32(aq)>>(uint(q)%32)))&ar
at=as<<(uint(q)%32)^aq
au=65535
av=ap^as
r=16
aw=at&au^int32(uint32(av)>>(uint(r)%32))
ax=aw^at
s=2
ay=aw<<(uint(r)%32)^av
az=858993459
aA=(int32(uint32(ax)>>(uint(s)%32))^ay)&az
aB=aA^ay
aC=aA<<(uint(s)%32)^ax
aD=16711935
aE=(int32(uint32(aB)>>(uint(h)%32))^aC)&aD
aF=aE^aC
f=1
aG=aE<<(uint(h)%32)^aB
aH=1431655765
aI=(int32(uint32(aF)>>(uint(f)%32))^aG)&aH
*_i32(a,uint32(c))=aI^aG
*_i32(a,uint32(c)+4)=aI<<(uint(f)%32)^aF
Fn20498(m,c,l3,f)
a=m.M
Fn20498(m,c,l4,0)
a=m.M
Fn20498(m,c,l5,f)
a=m.M
aJ= *_i32(a,uint32(c))
aK= *_i32(a,uint32(c)+4)
aL=(aJ^int32(uint32(aK)>>(uint(f)%32)))&aH
aM=aL^aJ
aN=aL<<(uint(f)%32)^aK
aO=(int32(uint32(aM)>>(uint(h)%32))^aN)&aD
aP=aO^aN
aQ=aO<<(uint(h)%32)^aM
aR=(int32(uint32(aP)>>(uint(s)%32))^aQ)&az
aS=aR<<(uint(s)%32)^aP
aT=aQ^aR
aU=aS&au^int32(uint32(aT)>>(uint(r)%32))
aV=aU^aS
aW=aU<<(uint(r)%32)^aT
aX=(int32(uint32(aV)>>(uint(q)%32))^aW)&ar
*_i32(a,uint32(c))=aX^aW
*_i32(a,uint32(c)+4)=aX<<(uint(q)%32)^aV
bb= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l6))=bb
}else{}
aY=l6+p
a6=int32(*_u8(a,uint32(aY)))
aZ=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(aY))=uint8(aZ)
a7=aZ^a6
*_u8(a,uint32(y))=uint8(a7)
t=1
a0=(p+t)&7
a1=ao-t
if a1!=0{x=x+t
y=y+t
ao=a1
p=a0
continue
}
break
break
}
u=a0
}
}
*_i32(a,uint32(l7))=u
m.G0=d+16
return
}
func Fn21346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,c,h,i,j,k,l,n,o,d,p,q,b,r,s int32
var t,u,v,w,x,y,z,e,A int32
_,_=s,w
if l3!=0{goto b
}
if l4&1!=0{goto c
}
if l4&2!=0{goto d
}
if l4&132!=0{goto e
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118415,1735,8978154)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9118415,1735,8978154)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,57,524550,c,c)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:i=Fn21093(m,l0,l1,l2,116,9171599,0,13345,l5,l6,13349,13350)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return i
d:k=Fn21093(m,l0,l1,l2,116,9172263,0,13345,l5,l6,13349,13351)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
e:if l2==0{goto f
}
q= *_i32(a,uint32(l0))
b=Fn20062(m,q,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto g
}
u=Fn21090(m,b,l2,b,b,b,13352,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn17198(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return u
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
g:s=Fn17198(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
}
func Fn22008(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,C,D,E,t,c,F,G,d,e,f,g,H,I,h,J int32
var b,k,l,u,K,L,N,O,P,v,Q,R,S,T,U,V int32
var W,n,o,p,w,x,y,q,z,r,A,X,i,j,B,Y int32
s=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
if l0==0{j=s
goto b
}
t=l1&3
if t==0{goto g
}
c=0
if l1&3==c{d=c
goto c
}
F= *_i32(a,uint32(l0)+128)
if F==0{d=c
goto c
}
if l1&1!=0{goto h
}
i:d=1
c:if d==0{j=s
goto b
}
if t!=3{j=1
goto b
}
e=0
f=m.G0
g=f+ -64
m.G0=g
H= *_i32(a,uint32(l0)+128)
if H==e{i=e
goto d
}
I= *_i32(a,uint32(l0)+140)
if I==0{i=e
goto d
}
h=Fn20890(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{i=e
goto d
}
b= *_i32(a,uint32(h))
k= *_i32(a,uint32(b)+144)
l= *_i32(a,uint32(k)+12)
u= *_i32(a,uint32(b)+148)
K= *_i32(a,uint32(u)+36)
m.T0[K].(func(*base.Module,int32))(m,f+-32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(k)+20)
O= *_i32(a,uint32(u))
m.T0[O].(func(*base.Module,int32,int32))(m,f+-32,N-1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=0
Q= *_i32(a,uint32(k)+24)
R= *_i32(a,uint32(b)+144)
S= *_i32(a,uint32(R)+12)
T=Fn20893(m,h,b,v,Q,b+S<<1,f+-32,g,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto j
}
A=v
k:Fn20891(m,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i=A
d:m.G0=g- -64
j=i
b:B=j
l:Y=m.G0
m.G0=Y+32
return B
f:base.Wasm_trap_unreachable()
for{}
g:B=1
goto l
h:G= *_i32(a,uint32(l0)+140)
if G==0{d=c
goto c
}
goto i
a:return 0
j:V= *_i32(a,uint32(l0)+144)
W= *_i32(a,uint32(V)+12)
n=0
if l==n{r=n
goto e
}
o=g
p=l0+W*3
w=l
m:x=int32(*_u8(a,uint32(o)))
y=int32(*_u8(a,uint32(p)))
if x==y{goto n
}
r=x-y
e:A=base.B2i32(r==0)
goto k
n:q=1
z=w-q
if z!=0{o=o+q
p=p+q
w=z
goto m
}
r=n
goto e
}
func Fn22045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,i,k,j,f,d,e,q,r,s,l,t,u,v,b int32
var c,n,o,w,x,y,z,A,g int32
h=0
p=m.G0
i=p-16
m.G0=i
if l0==h{g=h
goto b
}
if l1==0{goto c
}
k= *_i32(a,uint32(l1))
if k==0{goto c
}
j=l1
f=k
d=h
e=h
g:q=int32(*_u8(a,uint32(f)))
switch q-98{case 0:goto h
default:b=d
c=e
case 17:goto i
}
d:n=j+20
o= *_i32(a,uint32(n))
if o!=0{j=n
f=o
d=b
e=c
goto g
}
if b==0{goto e
}
w=int32(*_u8(a,uint32(l0)+232))
x=Fn18902(m,b,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto e
}
g=0
b:m.G0=i+16
return g
c:g=1
goto b
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9110245,l,8672016)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(i))=f
Fn17930(m,57,252,9040380,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
goto b
i:s=Fn37990(m,8873217,f+1)
a=m.M
if s!=0{b=d
c=e
goto d
}
if d==0{b=j
c=e
goto d
}
l=57
goto f
h:r=Fn37990(m,8870662,f+1)
a=m.M
if r!=0{b=d
c=e
goto d
}
if e==0{b=d
c=j
goto d
}
l=46
goto f
a:return 0
e:if c==0{goto c
}
z=Fn18902(m,c,128)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
g=0
goto b
}
func Fn22055(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,i,k,j,f,d,e,q,r,s,l,t,u,v,b int32
var c,n,o,w,x,y,z,A,g int32
h=0
p=m.G0
i=p-16
m.G0=i
if l0==h{g=h
goto b
}
if l1==0{goto c
}
k= *_i32(a,uint32(l1))
if k==0{goto c
}
j=l1
f=k
d=h
e=h
g:q=int32(*_u8(a,uint32(f)))
switch q-98{case 0:goto h
default:b=d
c=e
case 17:goto i
}
d:n=j+20
o= *_i32(a,uint32(n))
if o!=0{j=n
f=o
d=b
e=c
goto g
}
if b==0{goto e
}
w=int32(*_u8(a,uint32(l0)+120))
x=Fn18902(m,b,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto e
}
g=0
b:m.G0=i+16
return g
c:g=1
goto b
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9110245,l,8672016)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(i))=f
Fn17930(m,57,252,9040380,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
goto b
i:s=Fn37990(m,8873217,f+1)
a=m.M
if s!=0{b=d
c=e
goto d
}
if d==0{b=j
c=e
goto d
}
l=57
goto f
h:r=Fn37990(m,8870662,f+1)
a=m.M
if r!=0{b=d
c=e
goto d
}
if e==0{b=d
c=j
goto d
}
l=46
goto f
a:return 0
e:if c==0{goto c
}
z=Fn18902(m,c,64)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
g=0
goto b
}
func Fn22109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,v,g,h,o,i,p,j,k,w,e,q,r,s,x,c int32
var y,z,A,l,B,b,t,C,D,E,F,G,H,n,I,J int32
var K,L,N,d int32
var u int64
f=0
v=m.G0
g=v-16
m.G0=g
if l0==f{goto c
}
h=1
if l1==0{d=h
goto a
}
o= *_i32(a,uint32(l1))
if o==0{d=h
goto a
}
i=l1
p=f
j=o
k=f
d:w=Fn37990(m,8418371,j)
a=m.M
if w!=0{goto e
}
if k!=0{goto f
}
e=i
q=i
g:r=i+20
s= *_i32(a,uint32(r))
if s!=0{i=r
p=e
j=s
k=q
goto d
}
if e==0{d=h
goto a
}
x= *_i32(a,uint32(e)+4)
if x!=5{goto h
}
c= *_i32(a,uint32(e)+8)
if c!=0{goto i
}
j:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn17929(m,9120172,90,8411912)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
l=0
Fn17930(m,57,105,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=l
a:m.G0=g+16
return d
c:d=f
goto a
f:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
Fn17929(m,9109233,75,8673988)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(g))=j
Fn17930(m,57,252,9040380,g)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
d=0
goto a
e:e=p
q=k
goto g
h:d=0
goto a
k:b=l0+16
t=0
C= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+192)=C
D= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+196)=D
E= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+200)=E
F= *_i32(a,uint32(c)+28)
u=0
*_i64(a,uint32(b))=u
*_i32(a,uint32(b)+204)=F
*_i64(a,uint32(b)+8)=u
*_i32(a,uint32(b)+16)=t
G= *_i32(a,uint32(c))
*_i32(a,uint32(b)+20)=G&268435455
H= *_i32(a,uint32(c)+4)
n=268435452
*_i32(a,uint32(b)+24)=H&n
I= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+28)=I&n
J= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+224)=t
*_i32(a,uint32(b)+32)=J&n
*_i64(a,uint32(l0)+4)=4294967296
d=h
goto a
i:y= *_i32(a,uint32(e)+12)
if y==32{goto k
}
goto j
b:return 0
}
func Fn22130(m*base.Module,l0 int32)int32{a:=m.M
var q,r,c,b,s,d,e,f,g,t,u,v,w,h,x,y int32
var z,i,A,B,j,k,C,D,E,l,n,F,G,o int32
var p int64
q=m.G0
r=m.G4
if q-r<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+12)=0
d=c+ -48
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=c+ -52
*_i32(a,uint32(d)+4)=2
*_i32(a,uint32(d))=8657132
e=0
*_i32(a,uint32(b)+52)=e
p=0
*_i64(a,uint32(b)+44)=p
*_i64(a,uint32(b)+36)=p
f= *_i32(a,uint32(l0)+24)
if f==e{goto b
}
g= *_i32(a,uint32(l0)+32)
if g==0{goto b
}
t=m.T0[g].(func(*base.Module,int32)int32)(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto b
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9130260,70,8485764)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,57,182,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9130260,117,8478180)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,57,201,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+120)
j=B-2
if j!=0{goto e
}
k= -1
f:o=k
g:m.G0=b- -64
return o
d:base.Wasm_trap_unreachable()
for{}
b:C= *_i32(a,uint32(l0)+40)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,s,c+-48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto h
}
i:l= *_i32(a,uint32(l0)+24)
if l==0{goto c
}
n= *_i32(a,uint32(l0)+36)
if n==0{goto c
}
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(b)+12)
o=G
goto g
a:return 0
e:k=j
goto f
h: *_i32(a,uint32(b)+12)=0
goto i
}
func Fn22774(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a8,d,b,c,a9,ba,t,T,U,V,k,l,W,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,X int32
var Y,u,Z,v,n,aa,ab,ac,o,w,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,x,ap,p,y,z,A,aq,ar,B,i int32
var as,bt,bu,bv,C,at,au,g,bw,D,E,av,e,F,bx,by int32
var bz,aw,ax,ay,bA,az,aA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,aB,aC,G,aD,H,q,aE,aF,aG int32
var r,I,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,J,aT int32
var s,K,L,N,aU,aV,O,j,aW,bR,bS,bT,P,aX,aY,h int32
var bU,Q,R,aZ,f,S,bV,bW,bX,a0,a1,a2,bY,a3,a4,bZ int32
var b0,a5,b1,b2,a6,a7 int32
a8=m.G0
d=a8-144
m.G0=d
b=l0+20
c=l0+12
a9=int32(*_u8(a,uint32(l0)+20))
ba=int32(*_u8(a,uint32(l0)+12))
t=0
T=a9
U=ba
for{V=l1+t
k= *_i32(a,uint32(V+4))
l= *_i32(a,uint32(V))
W=159
bb=U&W|64
*_u8(a,uint32(l0)+12)=uint8(bb)
bc=T&W|32
*_u8(a,uint32(l0)+20)=uint8(bc)
*_i32(a,uint32(d)+128)=l
*_i32(a,uint32(d)+136)=l
*_i32(a,uint32(d)+132)=k
*_i32(a,uint32(d)+140)=k
bd=int32(*_u8(a,uint32(c)))
be=int32(*_u8(a,uint32(bd)+uint32(_consts[138])))
*_u8(a,uint32(c))=uint8(be)
bf=int32(*_u8(a,uint32(c)+1))
bg=int32(*_u8(a,uint32(bf)+uint32(_consts[138])))
*_u8(a,uint32(c)+1)=uint8(bg)
bh=int32(*_u8(a,uint32(c)+2))
bi=int32(*_u8(a,uint32(bh)+uint32(_consts[138])))
*_u8(a,uint32(c)+2)=uint8(bi)
bj=int32(*_u8(a,uint32(c)+3))
bk=int32(*_u8(a,uint32(bj)+uint32(_consts[138])))
*_u8(a,uint32(c)+3)=uint8(bk)
bl=int32(*_u8(a,uint32(c)+4))
bm=int32(*_u8(a,uint32(bl)+uint32(_consts[138])))
*_u8(a,uint32(c)+4)=uint8(bm)
bn=int32(*_u8(a,uint32(c)+5))
bo=int32(*_u8(a,uint32(bn)+uint32(_consts[138])))
*_u8(a,uint32(c)+5)=uint8(bo)
bp=int32(*_u8(a,uint32(c)+6))
bq=int32(*_u8(a,uint32(bp)+uint32(_consts[138])))
*_u8(a,uint32(c)+6)=uint8(bq)
br=int32(*_u8(a,uint32(c)+7))
bs=int32(*_u8(a,uint32(br)+uint32(_consts[138])))
*_u8(a,uint32(c)+7)=uint8(bs)
X= *_i32(a,uint32(c))
Y= *_i32(a,uint32(c)+4)
u=4
Z=(X^int32(uint32(Y)>>(uint(u)%32)))&252645135
v=Z<<(uint(u)%32)^Y
n=18
aa= -859045888
ab=(v<<(uint(n)%32)^v)&aa
ac=int32(uint32(ab)>>(uint(n)%32))|ab^v
o=1
w=X^Z
ad=(w<<(uint(n)%32)^w)&aa
ae=int32(uint32(ad)>>(uint(n)%32))|ad^w
af=1431655765
ag=(int32(uint32(ac)>>(uint(o)%32))^ae)&af
ah=ag^ae
ai=8
aj=ag<<(uint(o)%32)^ac
ak=(int32(uint32(ah)>>(uint(ai)%32))^aj)&16711935
al=ak^aj
am=ak<<(uint(ai)%32)^ah
an=(int32(uint32(al)>>(uint(o)%32))^am)&af
ao=an^am
x=an<<(uint(o)%32)^al
ap=16
p=d
y=int32(uint32(ao)>>(uint(u)%32))&251658240|x&65280|x<<(uint(ap)%32)&16711680|int32(uint32(x)>>(uint(ap)%32))&255
z=ao
A=0
for{aq=1
ar=aq<<(uint(A)%32)&33027
if ar!=0{B=aq
}else{B=2
}
i=int32(uint32(y)>>(uint(B)%32))
as=2
bt= *_i32(a,uint32((int32(uint32(i)>>7)&3|int32(uint32(i)>>8)&60)<<(uint(as)%32))+uint32(_consts[139]))
bu= *_i32(a,uint32(i&63<<(uint(as)%32))+uint32(_consts[140]))
bv= *_i32(a,uint32(int32(uint32(i)>>13)&252)+uint32(_consts[141]))
if ar!=0{C=27
}else{C=26
}
at=int32(int64(i)|int64(y<<(uint(C)%32)))
au=48
g=2
bw= *_i32(a,uint32((int32(uint32(i)>>21)&15|int32(uint32(at)>>22)&au)<<(uint(g)%32))+uint32(_consts[142]))
D=bt|bu|bv|bw
E=16
av=268435455
e=int32(uint32(z&av)>>(uint(B)%32))
F=6
bx= *_i32(a,uint32((int32(uint32(e)>>(uint(F)%32))&3|int32(uint32(e)>>7)&60)<<(uint(g)%32))+uint32(_consts[143]))
by= *_i32(a,uint32(e&63<<(uint(g)%32))+uint32(_consts[144]))
bz= *_i32(a,uint32((int32(uint32(e)>>13)&15|int32(uint32(e)>>14)&au)<<(uint(g)%32))+uint32(_consts[145]))
aw=int32(int64(e)|int64(z<<(uint(C)%32)))
ax=20
ay=1
bA= *_i32(a,uint32(int32(uint32(aw)>>(uint(ax)%32))&224|(int32(uint32(e)>>(uint(ax)%32))&ay|int32(uint32(e)>>21)&F)<<(uint(g)%32))+uint32(_consts[146]))
az=bx|by|bz|bA
*_i32(a,uint32(p))=base.I32_rotl(D<<(uint(E)%32),g)|az&65535<<(uint(g)%32)
*_i32(a,uint32(p+4))=(D&67043328|int32(uint32(az)>>(uint(E)%32)))<<(uint(F)%32)|int32(uint32(D)>>26)
aA=A+ay
if aA!=E{p=p+8
y=at&av
z=aw
A=aA
continue
}
break
break
}
Fn20497(m,d+136,d,1)
a=m.M
bB=int32(*_u8(a,uint32(b)))
bC=int32(*_u8(a,uint32(bB)+uint32(_consts[138])))
*_u8(a,uint32(b))=uint8(bC)
bD=int32(*_u8(a,uint32(b)+1))
bE=int32(*_u8(a,uint32(bD)+uint32(_consts[138])))
*_u8(a,uint32(b)+1)=uint8(bE)
bF=int32(*_u8(a,uint32(b)+2))
bG=int32(*_u8(a,uint32(bF)+uint32(_consts[138])))
*_u8(a,uint32(b)+2)=uint8(bG)
bH=int32(*_u8(a,uint32(b)+3))
bI=int32(*_u8(a,uint32(bH)+uint32(_consts[138])))
*_u8(a,uint32(b)+3)=uint8(bI)
bJ=int32(*_u8(a,uint32(b)+4))
bK=int32(*_u8(a,uint32(bJ)+uint32(_consts[138])))
*_u8(a,uint32(b)+4)=uint8(bK)
bL=int32(*_u8(a,uint32(b)+5))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[138])))
*_u8(a,uint32(b)+5)=uint8(bM)
bN=int32(*_u8(a,uint32(b)+6))
bO=int32(*_u8(a,uint32(bN)+uint32(_consts[138])))
*_u8(a,uint32(b)+6)=uint8(bO)
bP=int32(*_u8(a,uint32(b)+7))
bQ=int32(*_u8(a,uint32(bP)+uint32(_consts[138])))
*_u8(a,uint32(b)+7)=uint8(bQ)
aB= *_i32(a,uint32(b))
aC= *_i32(a,uint32(b)+4)
G=4
aD=(aB^int32(uint32(aC)>>(uint(G)%32)))&252645135
H=aD<<(uint(G)%32)^aC
q=18
aE= -859045888
aF=(H<<(uint(q)%32)^H)&aE
aG=int32(uint32(aF)>>(uint(q)%32))|aF^H
r=1
I=aB^aD
aH=(I<<(uint(q)%32)^I)&aE
aI=int32(uint32(aH)>>(uint(q)%32))|aH^I
aJ=1431655765
aK=(int32(uint32(aG)>>(uint(r)%32))^aI)&aJ
aL=aK^aI
aM=8
aN=aK<<(uint(r)%32)^aG
aO=(int32(uint32(aL)>>(uint(aM)%32))^aN)&16711935
aP=aO^aN
aQ=aO<<(uint(aM)%32)^aL
aR=(int32(uint32(aP)>>(uint(r)%32))^aQ)&aJ
aS=aR^aQ
J=aR<<(uint(r)%32)^aP
aT=16
s=d
K=int32(uint32(aS)>>(uint(G)%32))&251658240|J&65280|J<<(uint(aT)%32)&16711680|int32(uint32(J)>>(uint(aT)%32))&255
L=aS
N=0
for{aU=1
aV=aU<<(uint(N)%32)&33027
if aV!=0{O=aU
}else{O=2
}
j=int32(uint32(K)>>(uint(O)%32))
aW=2
bR= *_i32(a,uint32((int32(uint32(j)>>7)&3|int32(uint32(j)>>8)&60)<<(uint(aW)%32))+uint32(_consts[139]))
bS= *_i32(a,uint32(j&63<<(uint(aW)%32))+uint32(_consts[140]))
bT= *_i32(a,uint32(int32(uint32(j)>>13)&252)+uint32(_consts[141]))
if aV!=0{P=27
}else{P=26
}
aX=int32(int64(j)|int64(K<<(uint(P)%32)))
aY=48
h=2
bU= *_i32(a,uint32((int32(uint32(j)>>21)&15|int32(uint32(aX)>>22)&aY)<<(uint(h)%32))+uint32(_consts[142]))
Q=bR|bS|bT|bU
R=16
aZ=268435455
f=int32(uint32(L&aZ)>>(uint(O)%32))
S=6
bV= *_i32(a,uint32((int32(uint32(f)>>(uint(S)%32))&3|int32(uint32(f)>>7)&60)<<(uint(h)%32))+uint32(_consts[143]))
bW= *_i32(a,uint32(f&63<<(uint(h)%32))+uint32(_consts[144]))
bX= *_i32(a,uint32((int32(uint32(f)>>13)&15|int32(uint32(f)>>14)&aY)<<(uint(h)%32))+uint32(_consts[145]))
a0=int32(int64(f)|int64(L<<(uint(P)%32)))
a1=20
a2=1
bY= *_i32(a,uint32(int32(uint32(a0)>>(uint(a1)%32))&224|(int32(uint32(f)>>(uint(a1)%32))&a2|int32(uint32(f)>>21)&S)<<(uint(h)%32))+uint32(_consts[146]))
a3=bV|bW|bX|bY
*_i32(a,uint32(s))=base.I32_rotl(Q<<(uint(R)%32),h)|a3&65535<<(uint(h)%32)
*_i32(a,uint32(s+4))=(Q&67043328|int32(uint32(a3)>>(uint(R)%32)))<<(uint(S)%32)|int32(uint32(Q)>>26)
a4=N+a2
if a4!=R{s=s+8
K=aX&aZ
L=a0
N=a4
continue
}
break
break
}
Fn20497(m,d+128,d,1)
a=m.M
bZ= *_i32(a,uint32(d)+140)
*_i32(a,uint32(l0)+24)=k^bZ
b0= *_i32(a,uint32(d)+128)
a5=l^b0
*_i32(a,uint32(l0)+20)=a5
b1= *_i32(a,uint32(d)+132)
*_i32(a,uint32(l0)+16)=k^b1
b2= *_i32(a,uint32(d)+136)
a6=l^b2
*_i32(a,uint32(l0)+12)=a6
a7=t+8
if uint32(a7)<uint32(l2){t=a7
T=a5
U=a6
continue
}
break
break
}
m.G0=d+144
return
}
func Fn22978(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,i,b,c,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_=v,x
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
g=int32(*_u8(a,uint32(l0)+17))
if g&144!=0{goto f
}
g:i= *_i32(a,uint32(l0)+24)
if i!=0{goto h
}
i: *_i32(a,uint32(l0)+8)=0
B=m.G0
m.G0=B+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn22918(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto g
}
b:return
h:b= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(l0)+20)
if c==0{goto c
}
j= *_i32(a,uint32(c)+356)
if uint32(j)<=uint32(b){goto d
}
k= *_i32(a,uint32(c)+348)
if uint32(k)<=uint32(b){goto j
}
n= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(n){goto d
}
o= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=o
*_i32(a,uint32(c)+336)=b
a: *_i32(a,uint32(l0)+24)=0
goto i
c:if b==0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[147]))
if r!=0{goto k
}
l:z= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
d:p= *_i32(a,uint32(c)+528)
if p==0{goto c
}
Fn22852(m,c,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
j:l= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=l
*_i32(a,uint32(c)+344)=b
goto a
k:s= *(*int32)(unsafe.Add(a,_consts[148]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=28166848
w= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=y-1
goto l
}
func Fn23239(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,c int32
var B int64
_,_=v,x
if l1!=0{goto c
}
g=Fn22872(m,l0,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:b=Fn22873(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto d
}
c=b
e:return c
c:d= *_i32(a,uint32(l0)+356)
if uint32(d)<=uint32(l1){goto b
}
e= *_i32(a,uint32(l0)+348)
if uint32(e)<=uint32(l1){goto f
}
f= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(f){goto b
}
B=int64(*_u16(a,uint32(l0)+310))
if uint64(B)<uint64(l2){goto b
}
return l1
f:if 129<=uint64(l2){goto b
}
return l1
a:return 0
d:j= *_i32(a,uint32(l0)+356)
if uint32(j)<=uint32(l1){goto g
}
k= *_i32(a,uint32(l0)+348)
if uint32(k)<=uint32(l1){goto h
}
n= *_i32(a,uint32(l0)+352)
if!(uint32(l1)<uint32(n)){o= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=o
*_i32(a,uint32(l0)+336)=l1
return 0
}
g:p= *_i32(a,uint32(l0)+528)
if p!=0{goto i
}
r= *(*int32)(unsafe.Add(a,_consts[147]))
if r!=0{goto j
}
k:z= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[z].(func(*base.Module,int32))(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=0
goto e
h:l= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=l
*_i32(a,uint32(l0)+344)=l1
return 0
i:Fn22852(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
j:s= *(*int32)(unsafe.Add(a,_consts[148]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=28166848
w= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=y-1
goto k
}
func Fn23364(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,n,b,o,p,q,r,s,t int32
var u,v,w,x,c,y,z,A,B,C,D,E,F,G,H,d int32
var I int32
var J int64
_,_,_,_=s,u,C,E
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
J= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=J+1
h= *_i32(a,uint32(l0)+4)
i=Fn22901(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=100{goto c
}
d=0
d:I=m.G0
m.G0=I+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:k= *_i32(a,uint32(l0)+4)
l=Fn22907(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=0
b= *_i32(a,uint32(l0)+16)
if b!=0{goto e
}
f: *_i32(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+20)
if c!=0{goto g
}
h: *_i32(a,uint32(l0)+20)=0
d=l
goto d
e:o= *(*int32)(unsafe.Add(a,_consts[147]))
if o!=0{goto i
}
j:w= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto f
i:p= *(*int32)(unsafe.Add(a,_consts[148]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=v-1
goto j
g:y= *(*int32)(unsafe.Add(a,_consts[147]))
if y!=0{goto k
}
l:G= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
k:z= *(*int32)(unsafe.Add(a,_consts[148]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=F-1
goto l
}
func Fn23478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,b,f,k,l,n,o,c,g,d,i,p,q,r,s,j int32
var e,t,u,v,w int32
h=l1
b=l6
f= *_i32(a,uint32(l0)+108)
k= *_i32(a,uint32(l0)+112)
if k<=f{goto c
}
*_i32(a,uint32(l0)+108)=f+1
o= *_i32(a,uint32(l0)+104)
c=o+f*20
g=0
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+12)=l4
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l2
*_u16(a,uint32(c)+2)=uint16(g)
*_u8(a,uint32(c))=uint8(h)
*_u8(a,uint32(c)+1)=uint8(g)
d=f
d:i= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(i)+87))
if p!=0{goto e
}
r= *_i32(a,uint32(l0)+104)
if d<0{goto f
}
j=d
g:e=r+j*20
if b<0{goto h
}
i:Fn23046(m,l0,e,l5,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return d
c:l=Fn23055(m,l0,h,l2,l3,l4)
a=m.M
n=m.ExcPending
if n==0{d=l
goto d
}
b:return 0
a:return d
e:if b== -12{goto a
}
Fn23059(m,i,b,l5)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return d
f:s= *_i32(a,uint32(l0)+108)
j=s-1
goto g
j:if b== -3{goto k
}
if l5==0{goto a
}
*_u8(a,uint32(e)+1)=uint8(b)
*_i32(a,uint32(e)+16)=l5
if b!= -12{goto a
}
w= *_i32(a,uint32(l5)+12)
*_i32(a,uint32(l5)+12)=w+1
goto a
h:t=int32(*_u8(a,uint32(e)+1))
if t==0{goto j
}
goto i
k:v=253
*_u8(a,uint32(e)+1)=uint8(v)
*_i32(a,uint32(e)+16)=l5
return d
}
func Fn23492(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,n,g,c,o,p,q,r,d,h,b,s,i,j,t,u int32
var v,w,x,y,z,A,k,B,C,e int32
var l int64
f=0
n= *_i32(a,uint32(l0)+60)
g=n+1
*_i32(a,uint32(l0)+60)=g
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+132)
if o<=g{goto d
}
l= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+32)=l&-69|64
Fn23517(m,l0,l1,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(c)+32)=l
r= *_i32(a,uint32(l0)+40)
if r!=0{e=f
goto b
}
d=l1
e:h= *_i32(a,uint32(d)+44)
if h!=0{d=h
goto e
}
b=Fn22872(m,c,80)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{e=f
goto b
}
i=b+4
j=0
base.MemoryFill(m,i,j,int32(76))
t=200
*_u16(a,uint32(b)+38)=uint16(t)
*_i32(a,uint32(b))=j
*_i32(a,uint32(b)+24)=1
u= *_i32(a,uint32(d)+20)
Fn23677(m,l0,u,b+34,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn23678(m,l0,b,d,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=65535
*_u16(a,uint32(b)+32)=uint16(x)
y=int32(*_u8(a,uint32(c)+87))
if y!=0{goto f
}
C= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=C-1
e=b
b:return e
d:Fn22913(m,l0,8693909,0)
a=m.M
p=m.ExcPending
if p==0{return 0
}
a:return 0
f:z= *_i32(a,uint32(c)+528)
if z==0{goto g
}
c:Fn22849(m,c,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
g:A= *_i32(a,uint32(b)+24)
k=A-1
*_i32(a,uint32(b)+24)=k
if k!=0{e=0
goto b
}
goto c
goto c
}
func Fn23618(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,n,o,f,e,b,p,q,g,r,s,d,t,u int32
var h,v,w,i,x,y,z,A,B,C,c,D,E int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+64)
e=10-f
b=Fn23239(m,n,o,base.I64_extend_i32_u(e<<2))
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(l0)+72)=b
if b==0{goto e
}
if-90<f{c=b
goto a
}
q= *_i32(a,uint32(l0)+68)
g=100
r=base.I32_div_s(q,g)
s=base.I32_div_u_s(e,g)
if s<=r{c=b
goto a
}
d= *_i32(a,uint32(l0))
t= *_i32(a,uint32(d)+296)
if t!=0{goto f
}
g:h= *_i32(a,uint32(d)+372)
if h==0{c=b
goto a
}
v= *_i32(a,uint32(l0)+12)
if v==9{goto c
}
w= *_i32(a,uint32(l0)+104)
i=w+1
*_i32(a,uint32(l0)+104)=i
x= *_i32(a,uint32(d)+380)
if uint32(i)<uint32(x){c=b
goto a
}
y= *_i32(a,uint32(d)+376)
z=m.T0[h].(func(*base.Module,int32)int32)(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto c
}
*_i32(a,uint32(l0)+12)=9
B= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=B+1
c: *_i32(a,uint32(l0)+104)=0
C= *_i32(a,uint32(l0)+72)
c=C
a: *_i32(a,uint32(l0)+68)=e
D= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(c+l2<<2))=D
h:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
b:return
e: *_i32(a,uint32(l0)+68)=0
goto h
f: *_i32(a,uint32(l0)+12)=9
u= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=u+1
goto g
}
func Fn23637(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,i,b,j,k,l,n,g,o,p,q,r,s,t,c,u int32
var v,w,e int32
var h,d int64
_,_=k,p
f=0
i=m.G0
b=i-32
m.G0=b
*_i32(a,uint32(b)+12)=15580
*_i32(a,uint32(b)+8)=15581
*_i32(a,uint32(b)+4)=f
j=1
*_u16(a,uint32(b)+24)=uint16(j)
if l1==f{e=f
goto b
}
k=Fn23462(m,b+4,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u16(a,uint32(b)+24))
if n!=0{goto c
}
g=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(g){goto d
}
e:r= *_i32(a,uint32(l0))
Fn22853(m,r,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0))
c=Fn22872(m,t,52)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto f
}
d=0
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+24)=d
*_i32(a,uint32(c)+48)=0
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
v=65535
*_u16(a,uint32(c)+34)=uint16(v)
w=122
*_u8(a,uint32(c))=uint8(w)
*_i32(a,uint32(c)+24)=1
e=c
b:m.G0=b+32
return e
a:return 0
c:e=l1
goto b
d:o=3
*_u8(a,uint32(l0)+220)=uint8(o)
h=0
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=15620
*_i32(a,uint32(b)+8)=15621
*_i32(a,uint32(b)+4)=l0
p=Fn23462(m,b+4,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_u8(a,uint32(l0)+220)=uint8(g)
goto e
f:e=0
goto b
}
func Fn23645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var F,G,H,q,I,J,K,r,L,d,N,O,i,b,P,g int32
var Q,s,j,t,k,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,u,ah,l,ai,aj,f,c,ak,h,al,v int32
var n,w,o,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,x,aC,p,aD,aE,e,y,z,A,B,C,aF,aG int32
var aH,D,E,aI,aJ int32
_=aG
F= *_i32(a,uint32(l0)+40)
if F!=0{goto g
}
if l8!=0{goto r
}
J=int32(*_u8(a,uint32(l1)+5))
if J&2!=0{d=l1
goto a
}
if l2!=0{goto s
}
t:r=Fn23081(m,l0,l1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if r!=0{i=r
goto h
}
d=l2
a:N=Fn23081(m,l0,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
i=N
h:b=l2
c:P=int32(*_u8(a,uint32(b)))
g=P
u:switch g-139{case 0:goto v
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto e
case 29:goto w
case 31:goto x
case 33:goto y
case 38:goto i
case 39:goto z
default:}
if g==36{goto A
}
e:af=int32(*_u16(a,uint32(b)+5))
if af&1056!=0{goto B
}
if g==176{goto C
}
D:ah=int32(*_u8(a,uint32(b)+1))
l=ah
j:f=base.I32_extend8_s(l)
k:c=l1
d:ak=int32(*_u8(a,uint32(c)))
h=ak
E:switch h-139{case 0:goto F
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto f
case 29:goto G
case 31:goto H
case 33:goto I
case 38:goto l
case 39:goto J
default:}
if h==36{goto K
}
f:aA=int32(*_u16(a,uint32(c)+5))
if aA&1056!=0{goto L
}
if h==176{goto M
}
N:aC=int32(*_u8(a,uint32(c)+1))
p=aC
m:e=base.I32_extend8_s(p)
n:if f<65{goto o
}
if e<65{goto o
}
y=67
if 66<uint32(e){goto O
}
z=65
P:if 66<uint32(f){goto Q
}
A=z
R:C=A
S:aF= *_i32(a,uint32(l0)+8)
aG=Fn23478(m,aF,l3,l5,l6,l4,i,-2)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
D= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(D)+108)
if E<=0{goto g
}
aI= *_i32(a,uint32(D)+104)
aJ=(C|l7)&255
*_u16(a,uint32(aI+E*20-18))=uint16(aJ)
g:return
r:G=int32(*_u8(a,uint32(l2)+5))
if G&2!=0{d=l2
goto a
}
if l1!=0{goto T
}
U:q=Fn23081(m,l0,l2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if q==0{d=l1
goto a
}
i=q
goto h
T:H=int32(*_u8(a,uint32(l1)+5))
if H&2!=0{d=l1
goto a
}
goto U
b:return
s:K=int32(*_u8(a,uint32(l2)+5))
if K&2!=0{d=l2
goto a
}
goto t
A:ai= *_i32(a,uint32(b)+8)
aj=Fn23415(m,ai,0)
a=m.M
f=base.I32_extend8_s(aj)
goto k
i:ad= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(ad+8))
b=ae
goto c
y:ac=int32(*_u8(a,uint32(b)+1))
if ac!=88{goto e
}
goto i
z:X= *_i32(a,uint32(b)+12)
Y= *_i32(a,uint32(X)+20)
Z= *_i32(a,uint32(Y)+20)
aa=int32(*_i16(a,uint32(b)+32))
ab= *_i32(a,uint32(Z+aa<<4+8))
b=ab
goto c
v:U= *_i32(a,uint32(b)+20)
V= *_i32(a,uint32(U)+20)
W= *_i32(a,uint32(V+8))
b=W
goto c
p:t=68
k=int32(*_i16(a,uint32(b)+32))
if k<0{l=t
goto j
}
R=int32(*_i16(a,uint32(j)+34))
if R<=k{l=t
goto j
}
S= *_i32(a,uint32(j)+4)
T=int32(*_u8(a,uint32(S+k*12)+5))
f=base.I32_extend8_s(T)
goto k
x:s= *_i32(a,uint32(b)+44)
if s==0{goto e
}
j=s
goto p
w:Q= *_i32(a,uint32(b)+44)
j=Q
goto p
B:ag= *_i32(a,uint32(b+12))
b=ag
goto c
C:u=int32(*_u8(a,uint32(b)+2))
if u!=176{g=u
goto u
}
goto D
K:aD= *_i32(a,uint32(c)+8)
aE=Fn23415(m,aD,0)
a=m.M
e=base.I32_extend8_s(aE)
goto n
l:ay= *_i32(a,uint32(c)+20)
az= *_i32(a,uint32(ay+8))
c=az
goto d
I:ax=int32(*_u8(a,uint32(c)+1))
if ax!=88{goto f
}
goto l
J:as= *_i32(a,uint32(c)+12)
at= *_i32(a,uint32(as)+20)
au= *_i32(a,uint32(at)+20)
av=int32(*_i16(a,uint32(c)+32))
aw= *_i32(a,uint32(au+av<<4+8))
c=aw
goto d
F:ap= *_i32(a,uint32(c)+20)
aq= *_i32(a,uint32(ap)+20)
ar= *_i32(a,uint32(aq+8))
c=ar
goto d
q:w=68
o=int32(*_i16(a,uint32(c)+32))
if o<0{p=w
goto m
}
am=int32(*_i16(a,uint32(n)+34))
if am<=o{p=w
goto m
}
an= *_i32(a,uint32(n)+4)
ao=int32(*_u8(a,uint32(an+o*12)+5))
e=base.I32_extend8_s(ao)
goto n
H:v= *_i32(a,uint32(c)+44)
if v==0{goto f
}
n=v
goto q
G:al= *_i32(a,uint32(c)+44)
n=al
goto q
L:aB= *_i32(a,uint32(c+12))
c=aB
goto d
M:x=int32(*_u8(a,uint32(c)+2))
if x!=176{h=x
goto E
}
goto N
o:if e<65{goto V
}
B=e
W:C=B|64
goto S
O:z=y
goto P
Q:A=y
goto R
V:B=f
goto W
}
func Fn23781(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,e,l,n,o,p,q,r,s,t,u,v,f,g,h int32
var w,x,y,z,A,B,C,c,i,d,D,E,F,G,j,H int32
var I int32
_=F
k=m.G0
b=k-32
m.G0=b
e=int32(*_i16(a,uint32(l2)+32))
if 0<=e{goto c
}
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+16)=t
u=Fn23042(m,s,9016561,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=2579
g=u
d:h= *_i32(a,uint32(l0)+8)
if h==0{goto e
}
c=h
f:if l1==2{goto g
}
h:F=Fn23478(m,c,72,f,l1,0,g,-7)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j= *_i32(a,uint32(c)+108)
if 0<j{goto i
}
j:m.G0=b+32
return
c:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l2))
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(o+e*12))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=n
q=Fn23042(m,l,8610122,b)
a=m.M
r=m.ExcPending
if r==0{f=1555
g=q
goto d
}
a:return
e:w= *_i32(a,uint32(l0)+120)
if w!=0{goto b
}
x= *_i32(a,uint32(l0))
y=int32(*_u8(a,uint32(x)+80))
if y&8!=0{goto b
}
z=int32(*_u16(a,uint32(l0)+27))
A=z|128
*_u16(a,uint32(l0)+27)=uint16(A)
b:B=Fn23043(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto f
g:i= *_i32(a,uint32(l0)+120)
if i!=0{goto k
}
d=l0
l:D=int32(*_u16(a,uint32(d)+27))
E=D|2
*_u16(a,uint32(d)+27)=uint16(E)
goto h
k:d=i
goto l
i:H= *_i32(a,uint32(c)+104)
I=2
*_u16(a,uint32(H+j*20-18))=uint16(I)
goto j
}
func Fn23856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,o,p,i,q,r,d,s,j,e,t,u,v,w,x int32
var y,n,f,z,k,g,A,c,h,B,C,D int32
b= *_i32(a,uint32(l0)+24)
l=int32(*_u8(a,uint32(l1)))
if l!=168{goto c
}
u= *_i32(a,uint32(b)+8)
v=int32(*_i16(a,uint32(l1)+32))
if u!=v{goto a
}
w=int32(*_u8(a,uint32(l1)+7))
if w&3!=0{goto a
}
x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(l1)+44)
if x!=y{goto a
}
n= *_i32(a,uint32(l0))
f= *_i32(a,uint32(n)+280)
if f==0{goto a
}
z= *_i32(a,uint32(f))
if l1==z{c=f
h=n+280
goto b
}
k=f
d:g= *_i32(a,uint32(k)+12)
if g==0{goto a
}
A= *_i32(a,uint32(g))
if A!=l1{k=g
goto d
}
if b==0{goto a
}
c=g
h=k+12
b:B= *_i32(a,uint32(c)+12)
*_i32(a,uint32(h))=B
C= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=C+1
D= *_i32(a,uint32(b))
*_i32(a,uint32(c)+12)=D
*_i32(a,uint32(b))=c
a:return 0
c:if l!=78{goto a
}
o= *_i32(a,uint32(b)+8)
p=int32(*_i16(a,uint32(l1)+32))
if o!=p{goto a
}
i= *_i32(a,uint32(l0))
q= *_i32(a,uint32(i)+124)
r= *_i32(a,uint32(b)+12)
if q!=r{goto a
}
d= *_i32(a,uint32(i)+280)
if d==0{goto a
}
s= *_i32(a,uint32(d))
if l1==s{c=d
h=i+280
goto b
}
j=d
e:e= *_i32(a,uint32(j)+12)
if e==0{goto a
}
t= *_i32(a,uint32(e))
if t!=l1{j=e
goto e
}
if b==0{goto a
}
c=e
h=j+12
goto b
}
func Fn23917(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,b,o,p,i,d,q,j,r,s,t,u,v,k,w,x int32
var y,l,z,e,A,B,C int32
var f,c,D,g,E,h int64
n=m.G0
b=n-128
m.G0=b
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+8)=100
o=91
*_u8(a,uint32(b)+26)=uint8(o)
f=1
*_i64(a,uint32(b)+16)=f
*_i32(a,uint32(b)+4)=b+26
p=1
*_u16(a,uint32(b)+24)=uint16(p)
if l1<=0{h=f
goto c
}
i=l1
d=l2
c=f
d:if c==0{goto a
}
q= *_i32(a,uint32(b)+4)
j=q+base.I32_wrap_i64(c)
r=int32(*_u8(a,uint32(j-1)))
if r&223==91{goto a
}
D= *_i64(a,uint32(b)+8)
if uint64(D)<=uint64(c){goto e
}
*_i64(a,uint32(b)+16)=c+1
t=44
*_u8(a,uint32(j))=uint8(t)
a:u= *_i32(a,uint32(d))
Fn23918(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g= *_i64(a,uint32(b)+16)
k=i-1
if k!=0{i=k
d=d+4
c=g
goto d
}
E= *_i64(a,uint32(b)+8)
if uint64(g)<uint64(E){h=g
goto c
}
Fn23405(m,b,93)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
f:l=0
Fn23403(m,b,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e= *_i32(a,uint32(l0))
A=74
*_u8(a,uint32(e)+19)=uint8(A)
B=int32(*_u16(a,uint32(e)+16))
C=B|2048
*_u16(a,uint32(e)+16)=uint16(C)
m.G0=b+128
return
c: *_i64(a,uint32(b)+16)=h+1
x= *_i32(a,uint32(b)+4)
y=93
*_u8(a,uint32(x+base.I32_wrap_i64(h)))=uint8(y)
goto f
e:Fn23405(m,b,44)
a=m.M
s=m.ExcPending
if s==0{goto a
}
b:return
}
func Fn23998(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,b,c,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,d,y,f,z,g,A,B,C,D,E,e int32
_,_=p,r
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-112
m.G0=b
*_i32(a,uint32(b)+4)=l2
c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
f:v= *_i32(a,uint32(b)+4)
w=Fn22857(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{e=0
goto c
}
d=0
*_u16(a,uint32(b)+28)=uint16(d)
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
z= *_i32(a,uint32(b)+24)
g=0
*_u8(a,uint32(f+z))=uint8(g)
A= *_i32(a,uint32(b)+20)
if A==g{goto b
}
B=int32(*_u8(a,uint32(b)+29))
if B&4!=0{goto b
}
C=Fn22875(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=C
c: *_i32(a,uint32(l0)+8)=e
m.G0=b+112
return
d:base.Wasm_trap_unreachable()
for{}
e:k= *(*int32)(unsafe.Add(a,_consts[147]))
if k!=0{goto g
}
h:t= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto f
g:l= *(*int32)(unsafe.Add(a,_consts[148]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,c)
a=m.M
o=m.ExcPending
if o==0{p=28166848
q= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[150]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[151]))
*(*int32)(unsafe.Add(a,_consts[151]))=s-1
goto h
}
a:return
b:E= *_i32(a,uint32(b)+12)
e=E
goto c
}
func Fn24081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,o,p,q,g,r,b,E,F,s,G,H,I,h,t,u int32
var J,K,L,N,i,v,O,w,P,Q,R,S,x,T,U,V int32
var W,X,j,y,Y,z,Z,k,aa,l,A,ab,B,ac,ad int32
var ae,n,c,C,d,e,f int64
D= *_i32(a,uint32(l1)+36)
ae= *_i64(a,uint32(l1)+24)
o=D
n=ae
e:p=0
*_i32(a,uint32(l1)+8)=p
if o<=p{f=n
goto a
}
c=n
q=1
g=l1+40
r=0
f:b= *_i32(a,uint32(g))
C= *_i64(a,uint32(b)+24)
E= *_i32(a,uint32(l0)+12)
if E==0{goto g
}
if C<=c{goto c
}
h:F= *_i32(a,uint32(b)+16)
s=m.T0[F].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,1,c)
a=m.M
G=m.ExcPending
if G!=0{goto i
}
if s==0{goto c
}
*_i32(a,uint32(l1)+8)=0
return s
a: *_i64(a,uint32(l1)+24)=f
return 0
d:R= *_i32(a,uint32(l1)+8)
if R==0{f=e
goto a
}
S= *_i32(a,uint32(l0)+8)
if l1==S{f=e
goto a
}
x=0
T=m.G0
U=m.G4
if T-U<65536{goto j
}
V=m.G0
m.G0=V-32
W= *_i32(a,uint32(l1))
switch W-4{case 0,5:goto k
default:}
X= *_i32(a,uint32(l1)+36)
if X<=0{goto b
}
j=l1+40
y=x
l:Y= *_i32(a,uint32(j))
Fn24098(m,Y)
a=m.M
z=y+1
Z= *_i32(a,uint32(l1)+36)
if z<Z{j=j+4
y=z
goto l
}
b:ad=m.G0
m.G0=ad+32
f=e
goto a
m:J=m.G0
K=m.G4
if J-K<65536{goto n
}
L=m.G0
m.G0=L-32
*_i64(a,uint32(l1)+4)=1
N= *_i32(a,uint32(l1)+36)
if 0<N{goto o
}
p:Q=m.G0
m.G0=Q+32
e=c
goto d
q:if h==0{o=u
n=d
goto e
}
e=d
goto d
c:H= *_i32(a,uint32(b)+4)
if H!=0{goto m
}
d= *_i64(a,uint32(b)+24)
I= *_i32(a,uint32(b)+8)
if I!=0{goto r
}
s:if c==d{goto t
}
h=0
u:t=r+1
u= *_i32(a,uint32(l1)+36)
if t<u{c=d
q=h
g=g+4
r=t
goto f
}
goto q
g:if C<c{goto h
}
goto c
i:return 0
r: *_i32(a,uint32(l1)+8)=1
goto s
t:h=q
goto u
n:base.Wasm_trap_unreachable()
for{}
o:i=l1+40
v=0
v:O= *_i32(a,uint32(i))
Fn24097(m,O)
a=m.M
w=v+1
P= *_i32(a,uint32(l1)+36)
if w<P{i=i+4
v=w
goto v
}
goto p
j:base.Wasm_trap_unreachable()
for{}
k:k= *_i32(a,uint32(l1)+32)
aa= *_i32(a,uint32(k)+8)
if aa<=0{goto b
}
l=k+12
A=x
w:ab= *_i32(a,uint32(l))
*_i32(a,uint32(ab)+8)=0
B=A+1
ac= *_i32(a,uint32(k)+8)
if B<ac{l=l+4
A=B
goto w
}
goto b
goto b
}
func Fn24198(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var h,z,i,j,a,c,A,k,l,n,o,b,f,p,q,r int32
var s,t,u,g,v,B,w,x,y,d int32
h=0
z=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
i=z-97
if int32(1)<<(uint(i)%32)&1065233!=0{goto f
}
j=h
g:if j!=0{o=h
goto b
}
a=1
if l1==a{b=a
f=a
goto c
}
c=a
h:A=int32(*(*uint8)(unsafe.Add(e,uint32(l0+c))))
k=A-97
if int32(1)<<(uint(k)%32)&17842449!=0{goto i
}
l=0
j:if l!=0{o=c
goto b
}
n=c+1
if l1!=n{c=n
goto h
}
b=l1
f=a
c:p=b+1
if uint32(l1)<=uint32(p){goto d
}
q=int32(*(*uint8)(unsafe.Add(e,uint32(l0+p))))
r=q-97
if int32(1)<<(uint(r)%32)&1065233!=0{goto k
}
s=0
l:if s==0{goto m
}
e:t=b+2
if t==l1{goto d
}
u=1
g=l0+t
v=l1-b-2
n:B=int32(*(*uint8)(unsafe.Add(e,uint32(g))))
w=B-97
if 20<uint32(w){d=u
goto a
}
if int32(1)<<(uint(w)%32)&1065233==0{d=u
goto a
}
x=1
y=v-x
if y!=0{g=g+x
v=y
goto n
}
d:d=0
a:return d
b:b=o
f=0
goto c
f:j=base.B2i32(uint32(i)<=20)
goto g
i:l=base.B2i32(uint32(k)<=24)
goto j
k:s=base.B2i32(uint32(r)<=20)
goto l
m:if base.B2i32(f==0)|base.B2i32(q!=121)!=0{d=1
goto a
}
goto e
goto e
}
func Fn24284(m*base.Module,l0 int32){a:=m.M
var h,i,j,d,b,k,l,e,n,c,f,o,p,q,r,s int32
var t,u,v,w,x,y,z,g,A int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
d= *_i32(a,uint32(l0))
if d==0{goto a
}
b=d
e:k= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+12)
if uint32(k)<uint32(l){goto a
}
e= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=e
n= *_i32(a,uint32(l0)+4)
if b==n{goto f
}
g:c= *_i32(a,uint32(l0)+12)
if c!=0{goto h
}
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+20)
if uint32(t)<=uint32(u){goto i
}
b:w= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto j
}
y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=y-1
c:g= *_i32(a,uint32(l0))
if g!=0{b=g
goto e
}
a:A=m.G0
m.G0=A+32
return
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l0)+4)=e
goto g
h:f= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(c)+12)
if uint32(o)<=uint32(f){goto k
}
*_i64(a,uint32(b)+8)=0
r= *_i32(a,uint32(c))
*_i32(a,uint32(c))=b
*_i32(a,uint32(b))=r
*_i32(a,uint32(c)+8)=f+1
l:s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=s-1
goto c
k:p= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q==0{goto l
}
j:return
m:z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=z
*_i32(a,uint32(l0)+8)=b
goto c
i:v=int32(*_u8(a,uint32(l0)+28))
if v&2==0{goto m
}
goto b
goto b
}
func Fn24462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,g,j,q,b,r,s,h,i,d,t,u,v,w,c,x int32
var y,z,k,A,B,C,l,D,E,F,G,H,I,n,J,K int32
var L,e,o,f int32
p=m.G0
g=p-16
m.G0=g
j=2
if l1==0{f=j
goto b
}
if uint32(l2-20)<4294967286{f=j
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[153]))
b=m.T0[q].(func(*base.Module,int32,int32)int32)(m,1,128)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto c
}
Fn24797(m,b,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+104)=l2
h=b+4
*_i32(a,uint32(h)+12)=16384
*_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
i=b+20
*_i32(a,uint32(i)+12)=1048576
*_i32(a,uint32(i)+8)=0
*_i64(a,uint32(i))=0
d=b+48
*_i64(a,uint32(d)+8)=0
t=0
*_u8(a,uint32(d)+32)=uint8(t)
Fn25391(m,b+64,4096)
a=m.M
u=int32(*_u8(a,uint32(d)+50))
v=u&252|3
*_u8(a,uint32(d)+50)=uint8(v)
w= *(*int32)(unsafe.Add(a,_consts[153]))
c=m.T0[w].(func(*base.Module,int32,int32)int32)(m,1,8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto d
}
*_i32(a,uint32(c))=b
y=int32(*_u8(a,uint32(c)+4))
z=y&254|l3
*_u8(a,uint32(c)+4)=uint8(z)
k=Fn24308(m,g+12,27921120,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k==0{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=k
f:Fn24796(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn25153(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn25153(m,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn24654(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=l
b:m.G0=g+16
return f
a:return 0
c:f=27
goto b
e:n= *_i32(a,uint32(g)+12)
J= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=n
K=int32(*_u8(a,uint32(l0)+16))
L= *_i32(a,uint32(l0)+12)
e=n
g: *_u8(a,uint32(e)+16)=uint8(K)
*_i32(a,uint32(e)+12)=L
o= *_i32(a,uint32(e)+4)
if o!=0{e=o
goto g
}
*_i32(a,uint32(e)+4)=J
f=0
goto b
d:l=27
goto f
}
func Fn24706(m*base.Module,l0 int32)int32{a:=m.M
var h,i,g,c,n,ac,o,p,ad,ba,bb,bc,ae,af,ag,ah int32
var bd,q,r,ai,s,t,aj,be,bf,bg,ak,al,am,an,bh,u int32
var j,v,ao,w,x,ap,bi,bj,bk,aq,ar,as,at,bl,y,d int32
var z,au,A,B,av,bm,bn,bo,aw,ax,ay,az,bp,C,D,aA int32
var E,F,aB,bq,br,bs,aC,aD,aE,aF,bt,G,e,H,aG,I int32
var J,aH,bu,bv,bw,aI,aJ,aK,aL,bx,K,L,aM,N,O,aN int32
var by,bz,bA,aO,aP,aQ,aR,bB,P,k,Q,aS,R,S,aT,bC int32
var bD,bE,aU,aV,aW,aX,bF,T,f,U,aY,V,W,aZ,bG,bH int32
var bI,a0,a1,a2,a3,bJ,X,Y,a4,Z,aa,a5,bK,bL,bM,a6 int32
var a7,a8,a9,bN,ab,b,bO,l int32
h=0
if l0==h{l=h
goto b
}
i=Fn37997(m,l0)
a=m.M
if uint32(i)<4{l=h
goto b
}
g=l0+i
c=g-4
n=8866644
if c==0{goto o
}
ac=int32(*_u8(a,uint32(c)))
if ac!=0{goto p
}
ah=n
q:bd=int32(*_u8(a,uint32(ah)))
q=base.B2i32(bd==0)
c:if q!=0{b=24601184
goto a
}
r=8836561
if c==0{goto r
}
ai=int32(*_u8(a,uint32(c)))
if ai!=0{goto s
}
an=r
t:bh=int32(*_u8(a,uint32(an)))
u=base.B2i32(bh==0)
d:if u!=0{b=24601192
goto a
}
if i==4{goto e
}
j=g-5
v=8861516
if j==0{goto u
}
ao=int32(*_u8(a,uint32(j)))
if ao!=0{goto v
}
at=v
w:bl=int32(*_u8(a,uint32(at)))
y=base.B2i32(bl==0)
f:if y==0{goto e
}
b=24601200
a:bO= *_i32(a,uint32(b)+4)
l=bO
b:return l
o:q=base.B2i32(c|n==0)
goto c
p:o=c+1
p=n
ad=ac
x:ba=int32(*_u8(a,uint32(ad)+uint32(_consts[154])))
bb=int32(*_u8(a,uint32(p)))
bc=int32(*_u8(a,uint32(bb)+uint32(_consts[154])))
if ba!=bc{goto y
}
ae=1
af=p+ae
ag=int32(*_u8(a,uint32(o)))
if ag!=0{o=o+ae
p=af
ad=ag
goto x
}
ah=af
goto q
y:q=0
goto c
r:u=base.B2i32(c|r==0)
goto d
s:s=c+1
t=r
aj=ai
z:be=int32(*_u8(a,uint32(aj)+uint32(_consts[154])))
bf=int32(*_u8(a,uint32(t)))
bg=int32(*_u8(a,uint32(bf)+uint32(_consts[154])))
if be!=bg{goto A
}
ak=1
al=t+ak
am=int32(*_u8(a,uint32(s)))
if am!=0{s=s+ak
t=al
aj=am
goto z
}
an=al
goto t
A:u=0
goto d
e:d=g-4
z=8837055
if d==0{goto B
}
au=int32(*_u8(a,uint32(d)))
if au!=0{goto C
}
az=z
D:bp=int32(*_u8(a,uint32(az)))
C=base.B2i32(bp==0)
g:if C!=0{b=24601208
goto a
}
D=8835562
if d==0{goto E
}
aA=int32(*_u8(a,uint32(d)))
if aA!=0{goto F
}
aF=D
G:bt=int32(*_u8(a,uint32(aF)))
G=base.B2i32(bt==0)
h:if G!=0{b=24601216
goto a
}
e=g-4
H=8447892
if e==0{goto H
}
aG=int32(*_u8(a,uint32(e)))
if aG!=0{goto I
}
aL=H
J:bx=int32(*_u8(a,uint32(aL)))
K=base.B2i32(bx==0)
i:if K!=0{b=24601224
goto a
}
L=8772009
if e==0{goto K
}
aM=int32(*_u8(a,uint32(e)))
if aM!=0{goto L
}
aR=L
M:bB=int32(*_u8(a,uint32(aR)))
P=base.B2i32(bB==0)
j:if P!=0{b=24601232
goto a
}
if i==4{goto k
}
k=g-5
Q=8792269
if k==0{goto N
}
aS=int32(*_u8(a,uint32(k)))
if aS!=0{goto O
}
aX=Q
P:bF=int32(*_u8(a,uint32(aX)))
T=base.B2i32(bF==0)
l:if T==0{goto k
}
b=24601240
goto a
u:y=base.B2i32(j|v==0)
goto f
v:w=j+1
x=v
ap=ao
Q:bi=int32(*_u8(a,uint32(ap)+uint32(_consts[154])))
bj=int32(*_u8(a,uint32(x)))
bk=int32(*_u8(a,uint32(bj)+uint32(_consts[154])))
if bi!=bk{goto R
}
aq=1
ar=x+aq
as=int32(*_u8(a,uint32(w)))
if as!=0{w=w+aq
x=ar
ap=as
goto Q
}
at=ar
goto w
R:y=0
goto f
B:C=base.B2i32(d|z==0)
goto g
C:A=d+1
B=z
av=au
S:bm=int32(*_u8(a,uint32(av)+uint32(_consts[154])))
bn=int32(*_u8(a,uint32(B)))
bo=int32(*_u8(a,uint32(bn)+uint32(_consts[154])))
if bm!=bo{goto T
}
aw=1
ax=B+aw
ay=int32(*_u8(a,uint32(A)))
if ay!=0{A=A+aw
B=ax
av=ay
goto S
}
az=ax
goto D
T:C=0
goto g
E:G=base.B2i32(d|D==0)
goto h
F:E=d+1
F=D
aB=aA
U:bq=int32(*_u8(a,uint32(aB)+uint32(_consts[154])))
br=int32(*_u8(a,uint32(F)))
bs=int32(*_u8(a,uint32(br)+uint32(_consts[154])))
if bq!=bs{goto V
}
aC=1
aD=F+aC
aE=int32(*_u8(a,uint32(E)))
if aE!=0{E=E+aC
F=aD
aB=aE
goto U
}
aF=aD
goto G
V:G=0
goto h
H:K=base.B2i32(e|H==0)
goto i
I:I=e+1
J=H
aH=aG
W:bu=int32(*_u8(a,uint32(aH)+uint32(_consts[154])))
bv=int32(*_u8(a,uint32(J)))
bw=int32(*_u8(a,uint32(bv)+uint32(_consts[154])))
if bu!=bw{goto X
}
aI=1
aJ=J+aI
aK=int32(*_u8(a,uint32(I)))
if aK!=0{I=I+aI
J=aJ
aH=aK
goto W
}
aL=aJ
goto J
X:K=0
goto i
K:P=base.B2i32(e|L==0)
goto j
L:N=e+1
O=L
aN=aM
Y:by=int32(*_u8(a,uint32(aN)+uint32(_consts[154])))
bz=int32(*_u8(a,uint32(O)))
bA=int32(*_u8(a,uint32(bz)+uint32(_consts[154])))
if by!=bA{goto Z
}
aO=1
aP=O+aO
aQ=int32(*_u8(a,uint32(N)))
if aQ!=0{N=N+aO
O=aP
aN=aQ
goto Y
}
aR=aP
goto M
Z:P=0
goto j
k:f=g-4
U=8868146
if f==0{goto aa
}
aY=int32(*_u8(a,uint32(f)))
if aY!=0{goto ab
}
a3=U
ac:bJ=int32(*_u8(a,uint32(a3)))
X=base.B2i32(bJ==0)
m:if X!=0{b=24601248
goto a
}
Y=8788661
if f==0{goto ad
}
a4=int32(*_u8(a,uint32(f)))
if a4!=0{goto ae
}
a9=Y
af:bN=int32(*_u8(a,uint32(a9)))
ab=base.B2i32(bN==0)
n:if ab==0{l=h
goto b
}
b=24601256
goto a
N:T=base.B2i32(k|Q==0)
goto l
O:R=k+1
S=Q
aT=aS
ag:bC=int32(*_u8(a,uint32(aT)+uint32(_consts[154])))
bD=int32(*_u8(a,uint32(S)))
bE=int32(*_u8(a,uint32(bD)+uint32(_consts[154])))
if bC!=bE{goto ah
}
aU=1
aV=S+aU
aW=int32(*_u8(a,uint32(R)))
if aW!=0{R=R+aU
S=aV
aT=aW
goto ag
}
aX=aV
goto P
ah:T=0
goto l
aa:X=base.B2i32(f|U==0)
goto m
ab:V=f+1
W=U
aZ=aY
ai:bG=int32(*_u8(a,uint32(aZ)+uint32(_consts[154])))
bH=int32(*_u8(a,uint32(W)))
bI=int32(*_u8(a,uint32(bH)+uint32(_consts[154])))
if bG!=bI{goto aj
}
a0=1
a1=W+a0
a2=int32(*_u8(a,uint32(V)))
if a2!=0{V=V+a0
W=a1
aZ=a2
goto ai
}
a3=a1
goto ac
aj:X=0
goto m
ad:ab=base.B2i32(f|Y==0)
goto n
ae:Z=f+1
aa=Y
a5=a4
ak:bK=int32(*_u8(a,uint32(a5)+uint32(_consts[154])))
bL=int32(*_u8(a,uint32(aa)))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[154])))
if bK!=bM{goto al
}
a6=1
a7=aa+a6
a8=int32(*_u8(a,uint32(Z)))
if a8!=0{Z=Z+a6
aa=a7
a5=a8
goto ak
}
a9=a7
goto af
al:ab=0
goto n
}
func Fn24832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,s,b,t,c,u,v,w,k,x,l,g,n,y,z,A int32
var e,o,h,i,B,C,p,D,q,r,j,d int32
var E,F int64
f=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=f
t= *_i32(a,uint32(l0)+16)
if t==f{goto c
}
c=l1+32
u= *_i32(a,uint32(c)+4)
if u!=0{goto d
}
e: *_i32(a,uint32(c)+4)=0
k=Fn24726(m,c,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if k==2{goto f
}
l=27
g:if k!=0{goto h
}
g=0
i:if g!=0{d=g
goto a
}
n=Fn25394(m,c,9836296,2)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if n!=0{d=n
goto a
}
z=int32(*_u8(a,uint32(l1)+80))
A=z|2
*_u8(a,uint32(l1)+80)=uint8(A)
e= *_i32(a,uint32(c)+4)
o=0
h= *_i32(a,uint32(c))
i=Fn24341(m,l0,o,h,e,o,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if i!=81{goto j
}
*_i32(a,uint32(b)+12)=0
p=f
k:Fn24485(m,l0,2,h,p)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
q= *_i32(a,uint32(b)+12)
if q!=e{goto l
}
r=0
*_i32(a,uint32(l1)+12)=r
*_i64(a,uint32(l1)+4)=0
j=l0+1096
Fn25425(m,j)
a=m.M
E= *_i64(a,uint32(j)+8)
*_i64(a,uint32(l1)+24)=E
F= *_i64(a,uint32(j))
*_i64(a,uint32(l1)+16)=F
d=r
a:m.G0=b+16
return d
c:d=55
goto a
d:v= *_i32(a,uint32(c))
w=0
*_u8(a,uint32(v))=uint8(w)
goto e
b:return 0
f:l=100
goto g
h:g=l
goto i
j:if i!=0{d=i
goto a
}
C= *_i32(a,uint32(b)+12)
p=C
goto k
l: *_i32(a,uint32(l1)+12)=e
*_i32(a,uint32(l1)+4)=h
*_i32(a,uint32(l1)+8)=e-q
d=0
goto a
}
func Fn24854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,c,e,b,w,l,f,n,o,g,x,h,i,p,d,q int32
var y,j,z,A,r,B,C,s,D,t,E,F,G,H,I,J int32
var u,K,L,N,k int32
var O,P int64
v=m.G0
c=v-16
m.G0=c
e= *_i32(a,uint32(l0)+16)
b=Fn25192(m,e,8746198)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
l=0
*_u8(a,uint32(l1))=uint8(l)
if b==l{goto e
}
*_i32(a,uint32(b)+76)=16308
*_i32(a,uint32(b)+72)=16309
f=0
if e==f{d=f
goto c
}
n=0
o= *_i32(a,uint32(e+n)+192)
if o==n{d=f
goto c
}
g=o
f:x= *_i32(a,uint32(g))
h= *_i32(a,uint32(x)+4)
i=base.B2i32(h&10==2)
if h&10==2{d=i
goto c
}
if h&1!=0{d=i
goto c
}
p= *_i32(a,uint32(g)+4)
if p!=0{g=p
goto f
}
d=i
c:if d!=0{goto g
}
h:j=l0+1096
Fn25425(m,j)
a=m.M
*_i32(a,uint32(b))=0
O= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=O
P= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+24)=P
z=int32(*_u8(a,uint32(b)+80))
A=z|2
*_u8(a,uint32(b)+80)=uint8(A)
r=65536
Fn25391(m,b+32,r)
a=m.M
Fn25391(m,b+48,r)
a=m.M
B=int32(*_u8(a,uint32(b)+80))
C=B|1
*_u8(a,uint32(b)+80)=uint8(C)
s=int32(*_u8(a,uint32(b)+152))
if s==1{goto a
}
D=int32(*_u8(a,uint32(l0)+1075))
if D&64==0{goto a
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto i
}
G= *(*int32)(unsafe.Add(a,_consts[155]))
if G<=0{goto a
}
j: *_i32(a,uint32(c)+4)=9430299
H= *_i32(a,uint32(s<<2)+uint32(_consts[156]))
*_i32(a,uint32(c))=H
Fn24498(m,l0,9158798,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:J=1
*_u8(a,uint32(b)+152)=uint8(J)
u=0
K=Fn24830(m,l0,b,u,u)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N=int32(*_u8(a,uint32(b)+152))
*_u8(a,uint32(l1))=uint8(base.B2i32(N==0))
k=K
d:m.G0=c+16
return k
b:return 0
e:k=2
goto d
g:q=Fn24405(m,l0,0,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if q!=0{k=q
goto d
}
goto h
i:E= *_i32(a,uint32(t)+4)
if E<=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[155]))
if 0<F{goto j
}
goto a
goto a
}
func Fn25098(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,j,b,k,f,g,l,c,n,h,o,p,q,r,s,t int32
var u,i,v,w,x,y,z,A,d int32
e=0
j=m.G0
b=j-32
m.G0=b
k=int32(*_u8(a,uint32(l0)+17))
if k&1!=0{d=e
goto d
}
f= *_i32(a,uint32(l0)+8)
if f==0{d=e
goto d
}
g=Fn24334(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(f))
if 14<uint32(c){goto e
}
if int32(1)<<(uint(c)%32)&17480==0{goto e
}
if l1==0{goto b
}
n=int32(*_u8(a,uint32(l1)+1075))
if n&64==0{goto b
}
h= *_i32(a,uint32(l1)+2064)
if h!=0{goto g
}
h:p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+8)
if q<=0{goto b
}
*_i32(a,uint32(b)+16)=c
Fn24491(m,l1,l0,9535447,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=Fn24996(m,l1,l2,g,2,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
d:m.G0=b+32
return d
a:return 0
e:if l1==0{goto c
}
u=int32(*_u8(a,uint32(l1)+1075))
if u&64==0{goto c
}
i= *_i32(a,uint32(l1)+2064)
if i!=0{goto i
}
f:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+8)
if x<=0{goto c
}
*_i32(a,uint32(b))=c
Fn24491(m,l1,l0,9537121,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z=Fn24996(m,l1,l2,g,1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
goto d
g:o= *_i32(a,uint32(h)+4)
if o<=0{goto b
}
goto h
i:v= *_i32(a,uint32(i)+4)
if v<=0{goto c
}
goto f
goto f
}
func Fn25173(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,u,c,v,f,g,h,i,j,d,b,k,l int32
var n,w,x,o,y,p,z,A,B,e,C int32
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
if l1==0{goto d
}
t= *_i32(a,uint32(l0)+8)
if t!=l1{goto e
}
f:e=0
b:C=m.G0
m.G0=C+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:e=43
goto b
e:u= *(*int32)(unsafe.Add(a,_consts[153]))
c=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l1,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto g
}
f= *_i32(a,uint32(l0))
if f!=0{goto h
}
i: *_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=c
goto f
a:return 0
g:e=27
goto b
h:g= *_i32(a,uint32(l0)+8)
if uint32(l1)<uint32(g){goto j
}
h=g
k:i=h<<2
if i!=0{goto l
}
m:j= *_i32(a,uint32(l0)+8)
if uint32(l1)<uint32(j){goto n
}
o:z= *_i32(a,uint32(l0))
A= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[A].(func(*base.Module,int32))(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto i
j:h=l1
goto k
l:base.MemoryCopy(m,c,f,i)
goto m
n:d=l1
b=l1<<2
p:k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k+b))
if l!=0{goto q
}
r:p=d+1
if j!=p{d=p
b=b+4
goto p
}
goto o
q:n= *_i32(a,uint32(l0)+4)
if n!=0{goto s
}
o=k
t: *_i32(a,uint32(o+b))=0
y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=y-1
goto r
s:m.T0[n].(func(*base.Module,int32,int32))(m,d,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
o=x
goto t
}
func Fn25183(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
_=f
b= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
d= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(d)+44)
if c==0{goto b
}
e=int32(*_u8(a,uint32(l1)+442))
if e&32!=0{goto b
}
f=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:Fn24300(m,l0,l1,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn24300(m,l0,l1,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn24796(m,l1+180)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn24796(m,l1+168)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn24664(m,l1+184)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn24664(m,l1+172)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn24664(m,l1+28)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn24796(m,l1+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+432)
r= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+432)=0
t= *_i32(a,uint32(l1)+436)
u= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+436)=0
Fn25341(m,l1+272)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn25341(m,l1+352)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1)+100)
z= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+100)=0
Fn24536(m,l1+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn24796(m,l1+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn24796(m,l1+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn24796(m,l1+20)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn24796(m,l1+24)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[G].(func(*base.Module,int32))(m,l1)
a=m.M
H=m.ExcPending
if H==0{return
}
a:return
}
func Fn25456(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,l,d,b,n,h,t,u,v,o,w,p,i,j,c,e int32
var q,x,y,z,A,k,f,g,r,B,C,D,E int32
s=int32(*_u8(a,uint32(l1)+8))
l=int32(*_u8(a,uint32(l1)+9))
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+12)
n=b-9
*_i32(a,uint32(d)+12)=n
h= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(d)+16)
v=Fn2322(m,(u-b)<<8)
a=m.M
*_i32(a,uint32(n))=v
if t==d{o=l
}else{o=l&251
}
*_u8(a,uint32(b-5))=uint8(o)
*_u8(a,uint32(b-6))=uint8(s)
w=Fn2322(m,h)
a=m.M
*_i32(a,uint32(b-4))=w
p= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
if p!=i{j= *_i32(a,uint32(p))
if i!=j{c=j
for{e= *_i32(a,uint32(c)+12)
q=e-9
*_i32(a,uint32(c)+12)=q
x= *_i32(a,uint32(c)+16)
y=Fn2322(m,(x-e)<<8)
a=m.M
*_i32(a,uint32(q))=y
z=9
*_u16(a,uint32(e-6))=uint16(z)
A=Fn2322(m,h)
a=m.M
*_i32(a,uint32(e-4))=A
k= *_i32(a,uint32(c))
if k!=i{c=k
continue
}
break
break
}
f=k
}else{f=j
}
g= *_i32(a,uint32(f)+12)
r=g-9
*_i32(a,uint32(f)+12)=r
B= *_i32(a,uint32(f)+16)
C=Fn2322(m,(B-g)<<8)
a=m.M
*_i32(a,uint32(r))=C
D=1033
*_u16(a,uint32(g-6))=uint16(D)
E=Fn2322(m,h)
a=m.M
*_i32(a,uint32(g-4))=E
}else{}
return
}
func Fn25939(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,f,g,h,i,j,e,k,l,n,o,p,q,r,s,t int32
var u,v int32
var b,c,w int64
d=l2&1
if d==0{}else{f= *_i32(a,uint32(l0)+12)
if f==0{}else{g= *_i32(a,uint32(l0)+48)
if g!=0{h= *_i32(a,uint32(l0)+24)
Fn38023(m,h)
a=m.M
i= *_i32(a,uint32(l0)+28)
Fn38023(m,i)
a=m.M
j= *_i32(a,uint32(l0)+32)
Fn38023(m,j)
a=m.M
}else{}
*_i32(a,uint32(l0)+48)=0
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
}
}
e=l2&2
if e!=0{k= *_i32(a,uint32(l0)+60)
if k!=0{l= *_i32(a,uint32(l0)+52)
Fn38023(m,l)
a=m.M
}else{}
*_i32(a,uint32(l0)+60)=0
*_i64(a,uint32(l0)+52)=0
}else{}
if d!=0{n= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=n
o= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+36)=o
p= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=p
q= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+40)=q
r= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+32)=r
s= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+44)=s
c=0
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+24)=c
t= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=t
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=u
*_i32(a,uint32(l1)+48)=0
}else{}
if e!=0{w= *_i64(a,uint32(l1)+52)
*_i64(a,uint32(l0)+52)=w
v= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+60)=v
*_i64(a,uint32(l1)+52)=0
*_i32(a,uint32(l1)+60)=0
}else{}
return
}
func Fn26066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,n,o,b,c,p,d,e,w,q,r,x,y,z,g,h int32
var s,f,i,t,u,A,v,B,j,k,C int32
if l2<2{j=l0
k=l3
goto a
}
l=l2-2
n=int32(uint32(l)>>1)
if n!=0{goto b
}
f=l0
i=l3
c:t=16
u=1
A=int32(*_u16(a,uint32(l1+i>>(uint(t)%32)<<(uint(u)%32))))
*_u16(a,uint32(f))=uint16(A)
v=i+l4
B=int32(*_u16(a,uint32(l1+v>>(uint(t)%32)<<(uint(u)%32))))
*_u16(a,uint32(f)+2)=uint16(B)
j=f+4
k=v+l4
a:if l2&1!=0{goto d
}
e:return
b:o=1
b=l0
c=l3
p=(n+o)& -2
f:d=16
e=1
w=int32(*_u16(a,uint32(l1+c>>(uint(d)%32)<<(uint(e)%32))))
*_u16(a,uint32(b))=uint16(w)
q=2
r=c+l4
x=int32(*_u16(a,uint32(l1+r>>(uint(d)%32)<<(uint(e)%32))))
*_u16(a,uint32(b+q))=uint16(x)
y=int32(*_u16(a,uint32(l1+(c+l4<<(uint(o)%32))>>(uint(d)%32)<<(uint(e)%32))))
*_u16(a,uint32(b+4))=uint16(y)
z=int32(*_u16(a,uint32(l1+(c+l4*3)>>(uint(d)%32)<<(uint(e)%32))))
*_u16(a,uint32(b+6))=uint16(z)
g=b+8
h=l4+r+l4+l4
s=p-q
if s!=0{b=g
c=h
p=s
goto f
}
if l&2!=0{j=g
k=h
goto a
}
f=g
i=h
goto c
d:C=int32(*_u16(a,uint32(l1+k>>16<<1)))
*_u16(a,uint32(j))=uint16(C)
goto e
}
func Fn26125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){n:=m.M
var e,o,p,q,c,r,f,g,h,i,d,j,s,t,k,b int32
var D,E,u,v,a,w,x,y,z,A,B,l,C int32
e=0
if e<l6{o=l6
}else{o=e
}
p=0
if p<l5{q=l5
}else{q=p
}
c=1
r=int32(uint32(l4)>>4)
f=l2<<(uint(c)%32)
g=l0<<(uint(c)%32)-6
h=e
for{if h!=o{i=r
d=0
j=r&15
for{if d==q{break
}
s=4
t=0
k=t
b=t
for{if b!=16{D=int32(*(*int16)(unsafe.Add(n,uint32(l4&-256+i&15<<(uint(s)%32)+b))))
E=int32(*(*uint16)(unsafe.Add(n,uint32(g+j>>(uint(s)%32)<<1+b))))
k=D*E+k
b=b+2
continue
}
break
break
}
u=(k- -64)>>7
v=0
if v<u{a=u
}else{a=v
}
switch l7-10{case 0:y=1023
if uint32(y)<=uint32(a){z=y
}else{z=a
}
l=z
default:w=255
if uint32(w)<=uint32(a){x=w
}else{x=a
}
l=x
case 2:A=4095
if uint32(A)<=uint32(a){B=A
}else{B=a
}
l=B
}
*(*uint16)(unsafe.Add(n,uint32(f+d<<1)))=uint16(l)
C=16
i=i+C
d=d+1
j=j+C
continue
break
}
f=f+l3<<(uint(c)%32)
g=g+l1<<(uint(c)%32)
h=h+1
continue
}
break
break
}
return
}
func Fn26127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){n:=m.M
var d,o,p,q,r,s,t,e,f,g,b,h,i,u,v,w int32
var c,j,k,G,H,x,y,a,z,A,B,C,D,E,l,F int32
d=0
if d<l5{o=l5
}else{o=d
}
p=0
if p<l6{q=l6
}else{q=p
}
r=1
s=l1<<(uint(r)%32)
t=int32(uint32(l4)>>4)
e=l1*-6+l0<<1
f=l2<<(uint(r)%32)
g=d
for{if g!=o{b=0
h=t
i=t&15
for{if b==q{break
}
v=4
w=0
c=w
j=e+s*(i>>(uint(v)%32))
k=w
for{if c!=16{G=int32(*(*int16)(unsafe.Add(n,uint32(c+(l4&-256+h&15<<(uint(v)%32))))))
H=int32(*(*uint16)(unsafe.Add(n,uint32(j))))
c=c+2
j=s+j
k=G*H+k
continue
}
break
break
}
x=(k- -64)>>7
y=0
if y<x{a=x
}else{a=y
}
switch l7-10{case 0:B=1023
if uint32(B)<=uint32(a){C=B
}else{C=a
}
l=C
default:z=255
if uint32(z)<=uint32(a){A=z
}else{A=a
}
l=A
case 2:D=4095
if uint32(D)<=uint32(a){E=D
}else{E=a
}
l=E
}
*(*uint16)(unsafe.Add(n,uint32(f+b*l3<<1)))=uint16(l)
F=16
b=b+1
h=h+F
i=i+F
continue
break
}
u=2
e=e+u
f=f+u
g=g+1
continue
}
break
break
}
return
}
func Fn26369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var e,d,f,x,b,g,y,c,h,i,j,k,l,n,o,p int32
var q,r,s,t,u,z,A,v,w,B,C int32
e=0
*_i32(a,uint32(l0)+uint32(_consts[157]))=e
d=2
f=l5<<(uint(d)%32)
x= *_i32(a,uint32(f)+uint32(_consts[158]))
b= *_i32(a,uint32(l0)+uint32(_consts[159]))
g=x>>(uint(b)%32)
y= *_i32(a,uint32(f)+uint32(_consts[160]))
c= *_i32(a,uint32(l0)+uint32(_consts[161]))
h=y>>(uint(c)%32)
i=l4<<(uint(d-b)%32)
j=l3<<(uint(d-c)%32)
if l3|l4==e{goto b
}
k=int32(int64(g)+int64(i))
l= *_i32(a,uint32(l0)+uint32(_consts[163]))
if l<k{goto c
}
n=l
d: *_i32(a,uint32(l0)+uint32(_consts[163]))=n
o=int32(int64(h)+int64(j))
p= *_i32(a,uint32(l0)+uint32(_consts[162]))
if p<o{goto e
}
q=p
f: *_i32(a,uint32(l0)+uint32(_consts[162]))=q
g:r=l0+j<<6+i<<1
if l6!=0{goto h
}
if c==1{goto i
}
v=24791616
j:if b!=1{goto k
}
w=v
l:B= *_i32(a,uint32(l5<<2+w))
m.T0[B].(func(*base.Module,int32,int32,int32))(m,l1,l2,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
b: *_i32(a,uint32(l0)+uint32(_consts[162]))=h
*_i32(a,uint32(l0)+uint32(_consts[163]))=g
goto g
c:n=k
goto d
e:q=o
goto f
h:s=1
if c==s{goto m
}
t=24791856
n:if b!=1{goto o
}
u=t
p:z= *_i32(a,uint32(l5<<2+u))
m.T0[z].(func(*base.Module,int32,int32,int32))(m,l1<<(uint(s)%32),l2,r)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
m:t=24791776
goto n
o:u=24791936
goto p
a:return
i:v=24791536
goto j
k:w=24791696
goto l
}
func Fn26793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var c,d,k,e,f,l,n,o,b,p,q,g,h int32
var i,r,j,s int64
if l6&1==0{c=l6
}else{if l10==0{c=l6
}else{c=l6-base.B2i32(int32(1)<<(uint(l1)%32)&131077!=0)
}
}
if l7&1==0{d=l7
}else{if l9==0{d=l7
}else{d=l7-base.B2i32(int32(1)<<(uint(l1)%32)&65539!=0)
}
}
k=2
e=c<<(uint(k)%32)>>(uint(l10)%32)
f=d<<(uint(k)%32)>>(uint(l9)%32)
if l8==0{g=e
h=f
}else{l=0
n= *_i32(a,uint32(l8))
if n== -1{b=l
}else{o= *_i32(a,uint32(l8)+4)
if o== -1{b=l
}else{if n!=16384{b=1
}else{b=base.B2i32(o!=16384)
}
}
}
if b==0{g=e
h=f
}else{p= *_i32(a,uint32(l8))
i=base.I64_extend_i32_s(p)*base.I64_extend_i32_s(f)+base.I64_extend_i32_s(p<<3-131072)
if i<0{r=0-int64(uint64(128-i)>>8)
}else{r=int64(uint64(i+128)>>8)
}
q= *_i32(a,uint32(l8)+4)
j=base.I64_extend_i32_s(q)*base.I64_extend_i32_s(e)+base.I64_extend_i32_s(q<<3-131072)
if j<0{s=0-int64(uint64(128-j)>>8)
}else{s=int64(uint64(j+128)>>8)
}
g=base.I32_wrap_i64(s)>>6
h=base.I32_wrap_i64(r)>>6
}
}
*_i32(a,uint32(l0)+16)=l5
*_i32(a,uint32(l0)+12)=l4
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l2+l5*g+h
return
}
func Fn27205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,q,c,h,r,i,s,t,u,j,v,w,x,y,z,A int32
var B,C,k,D,d,b,l,n,E,g,o,F,p,e int32
f=0
q= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(q))
h=int32(*_u16(a,uint32(c)+155))
r= *_i32(a,uint32(l0+h&7<<2)+uint32(_consts[164]))
if r!=0{e=f
goto a
}
i=int32(1)<<(uint(l4)%32)
if i&399376!=0{e=f
goto a
}
if l1==0{goto e
}
j=h&128
if j!=0{goto b
}
v=int32(*_i8(a,uint32(c)+16))
if 0<v{goto b
}
w=int32(*_u8(a,uint32(c)+3))
x=int32(*_u8(a,uint32(w)+uint32(_consts[165])))
y=int32(*_u8(a,uint32(x)+uint32(_consts[166])))
d=y
b=f
c:if i&99848!=0{g=b
goto d
}
if l5!=0{goto f
}
n=1
E=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l4)%32))&n|b<<(uint(n)%32))+uint32(_consts[167])))
g=E
d:o=255
F= *_i32(a,uint32(g&o<<6+d&o<<2)+uint32(_consts[168]))
if F!=0{goto g
}
p=0
h:e=p
a:return e&255
e:s= *_i32(a,uint32(l0)+4072)
t= *_i32(a,uint32(l0)+4076)
u=int32(*_u8(a,uint32(s+t*l2+l3)))
e=u
goto a
b:z= *_i32(a,uint32(l0)+4072)
A= *_i32(a,uint32(l0)+4076)
B= *_i32(a,uint32(l0)+1360)
C= *_i32(a,uint32(l0)+1356)
k=int32(*_u8(a,uint32(int32(int64(z+A*(l2<<(uint(B)%32)))+int64(l3<<(uint(C)%32))))))
if j!=0{d=k
b=1
goto c
}
D=int32(*_i8(a,uint32(c)+16))
d=k
b=base.B2i32(0<D)
goto c
f:if b!=0{goto i
}
l=2
j:g=l
goto d
i:l=1
goto j
g:p=d
goto h
}
func Fn27210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var e,f,g,h,i,x,y,j,p,q,k,b,c,d,r,z int32
var A,l,s,t,n,B,C,o,u,v,w int32
if l6==1{e=2
f=l0
g=l2
h=l4
i=l7
for{if i==0{break
}
x= *_i32(a,uint32(f))
y= *_i32(a,uint32(g))
j=(x*23+y*22+16)>>5
if j<l9{p=j
}else{p=l9
}
if j<l8{q=l8
}else{q=p
}
*_i32(a,uint32(h))=q
f=f+l1<<(uint(e)%32)
g=g+l3<<(uint(e)%32)
h=h+l5<<(uint(e)%32)
i=i-1
continue
break
}
}else{if l7==0{}else{k=2
b=l0
c=l2
d=l4
r=l7
for{z= *_i32(a,uint32(b))
A= *_i32(a,uint32(c))
l=(z*27+A*17+16)>>5
if l<l9{s=l
}else{s=l9
}
if l<l8{t=l8
}else{t=s
}
*_i32(a,uint32(d))=t
n=4
B= *_i32(a,uint32(b+n))
C= *_i32(a,uint32(c+n))
o=(B*17+C*27+16)>>5
if o<l9{u=o
}else{u=l9
}
if o<l8{v=l8
}else{v=u
}
*_i32(a,uint32(d+n))=v
w=r-1
if w!=0{b=b+l1<<(uint(k)%32)
c=c+l3<<(uint(k)%32)
d=d+l5<<(uint(k)%32)
r=w
continue
}
break
break
}
}
}
return
}
func Fn27244(m*base.Module,l0 int32)int32{a:=m.M
var j,d,J,b,s,t,e,o,u,v,f,w,x,K,p,y int32
var L,N,z,A,O,B,C,D,E,g,k,l,F,P,c,h int32
var q,i int32
var n,G,H,r,I int64
j=0
d= *_i32(a,uint32(l0)+2824)
J=m.G0
b=J-528
m.G0=b
if d==j{goto c
}
s=b+16
t=0
base.MemoryFill(m,s,t,int32(512))
e=Fn27494(m,d+49808,s)
a=m.M
if e==t{i=j
goto b
}
n=base.I64_extend_i32_u(e)
G=n
o=0
e:u=o+1
H=int64(uint64(G)>>7)
if H!=0{G=H
o=u
goto e
}
v=o+2
f=v+e
if 512<uint32(f){i=j
goto b
}
if e!=0{goto f
}
g:x= *_i32(a,uint32(d)+228)
K=int32(*_u8(a,uint32(d)+uint32(_consts[169])))
p=0
y=b+16
L= *_i32(a,uint32(d)+uint32(_consts[170]))
if L==p{goto d
}
switch int32(-2){case 0,3:goto h
default:}
d:z=K&p
if z!=0{goto i
}
A=0
j:O=8|A|2
*_u8(a,uint32(y))=uint8(O)
B=1
if z==B{goto k
}
C=B
l:if C!=1{i=j
goto b
}
*_i32(a,uint32(b)+12)=0
D=b+16|1
E=b+12
g= -1
k=Fn26906(m,n)
a=m.M
if 4294967295<uint64(n){c=g
goto a
}
if 8<uint32(k){c=g
goto a
}
if E==0{c=g
goto a
}
if D==0{c=g
goto a
}
if uint32(u)<uint32(k){c=g
goto a
}
r=n
l=0
m:if l==k{goto n
}
I=int64(uint64(r)>>7)
if I==0{goto o
}
F= -128
p:P=base.I32_wrap_i64(r)&127|F
*_u8(a,uint32(D+l))=uint8(P)
r=I
l=l+1
goto m
b:m.G0=b+528
return i
c:i=0
goto b
f:w=b+16
base.MemoryCopy(m,w+v,w,e)
goto g
h:N= *_i32(a,uint32(x)+uint32(_consts[171]))
*_i32(a,uint32(x)+uint32(_consts[171]))=N+1
goto d
i:A=4
goto j
k: *_u8(a,uint32(y)+1)=uint8(p)
C=2
goto l
q:if c!=0{goto c
}
h=Fn38022(m,8)
a=m.M
if h==0{goto c
}
q=Fn38022(m,f)
a=m.M
*_i32(a,uint32(h))=q
if q==0{goto r
}
if f!=0{goto s
}
t: *_i32(a,uint32(h)+4)=f
i=h
goto b
a:goto q
u:c=0
goto a
n: *_i32(a,uint32(E))=k
goto u
o:F=0
goto p
r:Fn38023(m,h)
a=m.M
goto c
s:base.MemoryCopy(m,q,b+16,f)
goto t
}
func Fn27410(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ak,d,c,al,A,B,C,am,o,p,b,D,E,F,G,H int32
var I,J,K,L,N,O,q,P,an,ao,ap,g,Q,R,S,aq int32
var ar,T,U,V,as,r,e,at,f,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,j,k,s,W int32
var X,Y,Z,aa,aN,h,ab,ac,l,ad,aO,aP,t,u,v,aQ int32
var aR,ae,af,aS,aT,i,ag,ah,n,ai,aU,aV,w,x,y,aW int32
var aj,aX,aY,aZ,a0,z int32
var a1,a2,a3,a4 int64
ak=m.G0
d=ak-304
m.G0=d
c= *_i32(a,uint32(l1))
if c==0{goto e
}
al= *_i32(a,uint32(l0)+2824)
A= *_i32(a,uint32(al)+228)
B= -1
C= *_i32(a,uint32(A)+uint32(_consts[172]))
if C==0{o=B
goto b
}
am=int32(*_u8(a,uint32(A)+uint32(_consts[173])))
if am!=0{o=B
goto b
}
base.MemoryCopy(m,d+156,C+1228,int32(148))
o=0
b:if o!=0{z=1
goto c
}
p=8
b=d+p
D= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=D
E= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=E
F= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=F
G= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=G
H= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=H
a1= *_i64(a,uint32(c)+48)
I= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=I
J= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=J
K= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(I+K)>>(uint(K)%32))
L= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(J+L)>>(uint(L)%32))
N= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(G+N)>>(uint(N)%32))
*_i64(a,uint32(b)+128)=a1
O= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(H+O)>>(uint(O)%32))
q= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=q
P= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=P
an= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=an
a2= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=a2
a3= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=a3
ao= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(ao)
ap=int32(*_u8(a,uint32(c)+1))
if ap&p==0{goto f
}
g=1
*_i32(a,uint32(b)+48)=int32(uint32(F)>>(uint(g)%32))
*_i32(a,uint32(b)+44)=int32(uint32(E)>>(uint(g)%32))
*_i32(a,uint32(b)+40)=int32(uint32(D)>>(uint(g)%32))
*_i32(a,uint32(b)+36)=P>>(uint(g)%32)
Q=q>>(uint(g)%32)
*_i32(a,uint32(b)+32)=Q
R=Q
S=p
g: *_i32(a,uint32(b)+140)=S
a4= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=a4
aq= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=aq
ar= *_i32(a,uint32(c)+28)
T=base.I32_div_s(R-(ar+31)&-32,int32(2))
U=0
if U<T{goto h
}
V=U
i: *_i32(a,uint32(b)+84)=V
as= *_i32(a,uint32(l0)+2824)
r= *_i32(a,uint32(as)+228)
e=d+156
at= *_i32(a,uint32(e)+8)
f=d+8
au= *_i32(a,uint32(f)+8)
if at!=au{goto a
}
av= *_i32(a,uint32(e))
aw= *_i32(a,uint32(f))
if av!=aw{goto a
}
ax= *_i32(a,uint32(e)+12)
ay= *_i32(a,uint32(f)+12)
if ax!=ay{goto a
}
az= *_i32(a,uint32(e)+4)
aA= *_i32(a,uint32(f)+4)
if az!=aA{goto a
}
aB= *_i32(a,uint32(e)+32)
aC= *_i32(a,uint32(f)+32)
if aB!=aC{goto a
}
aD= *_i32(a,uint32(e)+36)
aE= *_i32(a,uint32(f)+36)
if aD!=aE{goto a
}
aF= *_i32(a,uint32(e)+84)
aG= *_i32(a,uint32(f)+84)
if aF!=aG{goto a
}
aH= *_i32(a,uint32(f)+140)
aI= *_i32(a,uint32(e)+140)
if(aH^aI)&8==0{goto j
}
a:aJ= *_i32(a,uint32(r)+uint32(_consts[174]))
Fn26098(m,aJ,1,8565110,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto k
}
l:aZ= *_i32(a,uint32(r)+uint32(_consts[174]))
a0= *_i32(a,uint32(aZ))
z=a0
c:m.G0=d+304
return z
e:z=8
goto c
f:R=q
S=0
goto g
h:V=T
goto i
j:aL= *_i32(a,uint32(r)+uint32(_consts[175]))
aM=int32(*_u8(a,uint32(aL)+77))
if aM!=0{goto m
}
j=3
n:k=0
if k<j{goto o
}
s=k
p:W=d+40
X=d+188
Y=d+164
Z=d+48
aa=d+196
aN=int32(*_u8(a,uint32(e)+140))
if aN&8!=0{goto q
}
i=k
r:if i==s{goto d
}
ag=0
ah=2
n=base.B2i32(i!=ag)<<(uint(ah)%32)
ai=i<<(uint(ah)%32)
aU= *_i32(a,uint32(Z+ai))
aV= *_i32(a,uint32(ai+aa))
w=aU
x=aV
y=ag
s:aW= *_i32(a,uint32(n+Y))
if aW<=y{goto t
}
aj= *_i32(a,uint32(e+n))
if aj!=0{goto u
}
v:aX= *_i32(a,uint32(W+n))
aY= *_i32(a,uint32(n+X))
w=w+aX
x=x+aY
y=y+1
goto s
k:return 0
m:j=1
goto n
o:s=j
goto p
d:Fn26132(m,f,j)
a=m.M
goto l
q:h=k
w:if h==s{goto d
}
ab=0
ac=2
l=base.B2i32(h!=ab)<<(uint(ac)%32)
ad=h<<(uint(ac)%32)
aO= *_i32(a,uint32(Z+ad))
aP= *_i32(a,uint32(ad+aa))
t=aO
u=aP
v=ab
x:aQ= *_i32(a,uint32(l+Y))
if aQ<=v{goto y
}
aR= *_i32(a,uint32(e+l))
ae=aR<<1
if ae!=0{goto z
}
A:aS= *_i32(a,uint32(W+l))
aT= *_i32(a,uint32(l+X))
t=t+aS
u=u+aT
v=v+1
goto x
y:h=h+1
goto w
z:af=1
base.MemoryCopy(m,t<<(uint(af)%32),u<<(uint(af)%32),ae)
goto A
t:i=i+1
goto r
u:base.MemoryCopy(m,w,x,aj)
goto v
}
func Fn27436(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,O,l,P,s,t,u,v,w,Q,x,y,R,S,f,g int32
var T,z,U,V,A,W,X,h,B,Y,Z int32
var n,o,b,p,i,C,D,E,c,F,G,q,H,r,d,I float64
var j,J,K,L float64
var e,N int64
k=0
O=m.G0
l=O-16
m.G0=l
P=int32(*_u8(a,uint32(l2)+uint32(_consts[176])))
s=2
t= *_i32(a,uint32(l1)+uint32(_consts[177]))
u=31
v=3
w=P<<(uint(s)%32)-t>>(uint(u)%32)&int32(uint32(k-t)>>(uint(v)%32))
Q=int32(*_u8(a,uint32(l2)+uint32(_consts[178])))
x= *_i32(a,uint32(l1)+uint32(_consts[179]))
y=Q<<(uint(s)%32)-x>>(uint(u)%32)&int32(uint32(k-x)>>(uint(v)%32))
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+uint32(_consts[180]))
f=k
n=float64(0)
e:if f<w{goto f
}
m.G0=l+16
J=float64(7)
B=4
Y=base.I32_div_s(y,B)
Z=base.I32_div_s(Y*w,B)
K=base.F64_div(n,base.F64_convert_i32_s(Z))
if base.F64_gt(K,J)!=0{goto g
}
L=K
h:return base.I32_trunc_sat_f64_s(L)
f:g=0
o=n
i:if!(g<y){f=f+4
n=o
goto e
}
T= *_i32(a,uint32(l1)+24)
z= *_i32(a,uint32(l1)+40)
U= *_i32(a,uint32(l1)+uint32(_consts[181]))
V= *_i32(a,uint32(U)+140)
if V&8!=0{goto j
}
A=25352032
k:W=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,T+f*z+g,z,A,0,l+12)
a=m.M
X=m.ExcPending
if X!=0{goto l
}
b=base.F64_mul(base.F64_convert_i32_u(W),float64(0.0625))
p=float64(0)
e=base.I64_reinterpret_f64(b)
if e<=4601133429810003967{goto m
}
if uint64(e)<=9218868437227405311{goto b
}
j=b
a:g=g+4
o=base.F64_add(o,j)
goto i
j:A=12675888
goto k
l:return 0
c:j=I
goto a
d:q=base.F64_div(c,base.F64_add(c,float64(2)))
H=base.F64_mul(c,base.F64_mul(c,float64(0.5)))
r=base.F64_mul(q,q)
d=base.F64_mul(r,r)
I=base.F64_add(base.F64_mul(F,float64(0.6931471803691238)),base.F64_add(c,base.F64_sub(base.F64_add(base.F64_mul(q,base.F64_add(H,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(r,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),G),H)))
goto c
b:i=base.F64_add(b,float64(1))
N=base.I64_reinterpret_f64(i)
h=base.I32_wrap_i64(int64(uint64(N)>>32))+614242
if uint32(h)<=1129316351{goto n
}
D=p
o:E=base.F64_convert_i32_s(int32(uint32(h)>>20)-1023)
c=base.F64_add(base.F64_reinterpret_i64(N&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32),float64(-1))
F=E
G=base.F64_add(base.F64_mul(E,float64(1.9082149292705877e-10)),D)
goto d
m:if 13830554455654793216<=uint64(e){goto p
}
if uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))<2034237440{goto q
}
if 13822319959671308288<=uint64(e){goto b
}
c=b
F=p
G=p
goto d
p:if base.F64_eq(b,float64(-1))!=0{I=math.Float64frombits(uint64(0xfff0000000000000))
goto c
}
j=base.F64_div(base.F64_sub(b,b),float64(0))
goto a
q:j=b
goto a
n:if 1074790399<uint32(h){goto r
}
C=base.F64_sub(b,base.F64_add(i,float64(-1)))
s:D=base.F64_div(C,i)
goto o
r:C=base.F64_add(base.F64_sub(b,i),float64(1))
goto s
g:L=J
goto h
}
func Fn27559(m*base.Module,l0 int32){a:=m.M
var b,f,c,v,w,g,x,y,h,i,j,k,I,l,J,K int32
var L,z,N,n,A,B,C,o,D,d,O,P,E,F,G,H int32
var p,q,r,s,Q,e int32
var t,u int64
b=0
f= *_i32(a,uint32(l0)+uint32(_consts[182]))
c= *_i32(a,uint32(l0)+uint32(_consts[183]))
v= *_i32(a,uint32(l0)+uint32(_consts[184]))
if b<v{goto b
}
w=b
c:g= *_i32(a,uint32(l0)+uint32(_consts[185]))
x=0
if x<g{goto d
}
y=x
e:h=21276
i=b
f:if i!=w{goto g
}
t=0
*_i64(a,uint32(l0)+uint32(_consts[184]))=t
L= *_i32(a,uint32(l0)+uint32(_consts[188]))
Fn26114(m,L)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[189]))=t
*_i64(a,uint32(l0)+uint32(_consts[188]))=t
z= *_i32(a,uint32(l0)+uint32(_consts[186]))
if z!=0{goto h
}
i:n=0
*_i32(a,uint32(l0)+uint32(_consts[190]))=n
A=c*f
B=A*23792
C=35
if uint64(2147418112-base.I64_extend_i32_u(C))<uint64(base.I64_extend_i32_u(B)){d=n
goto a
}
o=Fn38022(m,B+C)
a=m.M
if o==0{d=n
goto a
}
D=(o+35)& -32
*_i32(a,uint32(D-4))=o
d=D
a: *_i32(a,uint32(l0)+uint32(_consts[186]))=d
if d==0{goto j
}
k: *_i32(a,uint32(l0)+uint32(_consts[190]))=A
E=0
if E<f{goto l
}
F=E
m:G=0
if G<c{goto n
}
H=G
o:p=21276
q=b
p:if q==F{goto q
}
r=H
s=p
r:if r!=0{goto s
}
p=p+c*23792
q=q+1
goto p
b:w=v
goto c
d:y=g
goto e
g:j=y
k=h
t:if j==0{h=h+g*23792
i=i+1
goto f
}
I= *_i32(a,uint32(l0)+uint32(_consts[186]))
l=I+k
Fn29123(m,l+2484)
a=m.M
J=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
if J!=0{goto u
}
v:j=j-1
k=k+23792
goto t
u:K= *_i32(a,uint32(l))
Fn26114(m,K)
a=m.M
*_i32(a,uint32(l))=0
goto v
h:N= *_i32(a,uint32(z-4))
Fn38023(m,N)
a=m.M
goto i
j:O= *_i32(a,uint32(l0)+uint32(_consts[174]))
Fn26098(m,O,2,9143616,0)
a=m.M
P=m.ExcPending
if P==0{goto k
}
return
l:F=f
goto m
n:H=c
goto o
q:return
s:Q= *_i32(a,uint32(l0)+uint32(_consts[186]))
e=Q+s
*_i32(a,uint32(e))=0
u=0
*_i64(a,uint32(e+2500))=u
*_i64(a,uint32(e+2492))=u
*_i64(a,uint32(e+2484))=u
r=r-1
s=s+23792
goto r
}
func Fn29299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var K,n,L,N,c,b,u,O,r,P,v,Q,R,S,w,T int32
var g,U,x,d,V,h,f,y,z,e,W,X,i,o,Y,j int32
var A,Z,aa,ab,ac,p,q,B,C,D,E,F,ad,ae,k,af int32
var ag,l,s,G,t,H,I,ah,J,ai,aj,ak int32
K=m.G0
n=K-16
m.G0=n
L= *_i32(a,uint32(l3)+36)
N= *_i32(a,uint32(l3)+32)
c= *_i32(a,uint32(l3)+44)
b= *_i32(a,uint32(l3)+40)
u=int32(*_u8(a,uint32(l3)+4))
O= *_i32(a,uint32(l3))
r= *_i32(a,uint32(l3)+8)
P= *_i32(a,uint32(l2))
*_i32(a,uint32(n)+12)=P
v=n+12
Q= *_i32(a,uint32(r))
R= *_i32(a,uint32(r)+16)
S=int32(*_i16(a,uint32(v)))
w=3
T=int32(*_i16(a,uint32(v)+2))
g=Q+R*(S>>(uint(w)%32))+T>>(uint(w)%32)
U=int32(*_u16(a,uint32(l2)))
x=7
d=U&x
V=int32(*_u16(a,uint32(l2)+2))
h=V&x
f= *_i32(a,uint32(l0)+uint32(_consts[191]))
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0))
e= *_i32(a,uint32(r)+16)
W= *_i32(a,uint32(l0)+uint32(_consts[192]))
X=int32(*_u8(a,uint32(W)+140))
if X&8!=0{goto c
}
ae=Fn29663(m,l0,l1,z,y,l2,f,b,c)
a=m.M
if ae==0{goto d
}
a:J=f
e:ai= *_i32(a,uint32(O)+48)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,J,b,N,L,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto f
}
m.G0=n+16
return aj
c:i=int32(uint32(f)>>1)
o= *_i32(a,uint32(l0)+uint32(_consts[193]))
Y=Fn29663(m,l0,l1,z,y,l2,i,b,c)
a=m.M
if Y==0{goto g
}
b:J=i
goto e
g:j=Fn29665(m,u)
a=m.M
if h|d==0{goto h
}
if d==0{goto i
}
if h==0{goto j
}
p=1
q=int32(*_u16(a,uint32(j)+4))
B=2147483647
C=128
D= *_i32(a,uint32(j))
E=2
F=3
Fn26125(m,((p-int32(uint32(q)>>(uint(p)%32)))*e+g)&B,e,i&B,C,D+q*h<<(uint(E)%32),b,(c<<(uint(F)%32)+d-8)>>(uint(F)%32)+q,o)
a=m.M
ad=int32(*_u16(a,uint32(j)+4))
Fn26127(m,int32(uint32(ad<<7&8388352+i<<(uint(p)%32)-256)>>(uint(p)%32)),C,i,b,D+q*d<<(uint(E)%32),b,c,o)
a=m.M
goto b
h:A=1
Fn26128(m,g<<(uint(A)%32),e,i<<(uint(A)%32),b,b,c)
a=m.M
goto b
i:Z= *_i32(a,uint32(j))
aa=int32(*_u16(a,uint32(j)+4))
Fn26125(m,g,e,i,b,Z+h*aa<<2,b,c,o)
a=m.M
goto b
j:ab= *_i32(a,uint32(j))
ac=int32(*_u16(a,uint32(j)+4))
Fn26127(m,g,e,i,b,ab+d*ac<<2,b,c,o)
a=m.M
goto b
d:k=Fn29665(m,u)
a=m.M
if h|d==0{goto k
}
if d==0{goto l
}
l=int32(*_u16(a,uint32(k)+4))
s= *_i32(a,uint32(k))
if h==0{goto m
}
G=1
t=128
H=2
I=3
Fn26119(m,g+(G-int32(uint32(l)>>(uint(G)%32)))*e,e,f,t,s+l*h<<(uint(H)%32),b,(c<<(uint(I)%32)+d-8)>>(uint(I)%32)+l)
a=m.M
ah=int32(*_u16(a,uint32(k)+4))
Fn26121(m,f+ah<<6&4194176-t,t,f,b,s+l*d<<(uint(H)%32),b,c)
a=m.M
goto a
k:Fn26124(m,g,e,f,b,b,c)
a=m.M
goto a
l:af= *_i32(a,uint32(k))
ag=int32(*_u16(a,uint32(k)+4))
Fn26119(m,g,e,f,b,af+h*ag<<2,b,c)
a=m.M
goto a
m:Fn26121(m,g,e,f,b,s+l*d<<2,b,c)
a=m.M
goto a
f:return 0
}
func Fn29303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var u,b,v,k,d,w,x,y,l,c,h,e,z,A,B,C int32
var D,n,i,o,E,F,p,G,H,f,I,J,K,L,N,g int32
var O,q,r,s,P,t,Q,j int32
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l0)+44)
if l9<l10{goto d
}
k=l9
e:d=l0+48
w=int32(*_u16(a,uint32(l3)+2))
x=int32(*_u16(a,uint32(l3)))
y= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
c=v+(l7*136+l10<<3)
h=l10<<2+l11+4
e=l10
f:if e!=k{goto g
}
m.G0=b+16
return
d:k=l10
goto e
g:z=int32(*_u16(a,uint32(c)))
A=z+x
*_u16(a,uint32(b)+12)=uint16(A)
B=int32(*_u16(a,uint32(c+2)))
C=B+w
*_u16(a,uint32(b)+14)=uint16(C)
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=D
n=b+8
i=0
o=int32(*_i16(a,uint32(n)+2))
E= *_i32(a,uint32(d))
if o<E{f=i
goto a
}
F= *_i32(a,uint32(d)+4)
if F<o{f=i
goto a
}
p=int32(*_i16(a,uint32(n)))
G= *_i32(a,uint32(d)+8)
if p<G{f=i
goto a
}
H= *_i32(a,uint32(d)+12)
f=base.B2i32(p<=H)
a:if f==0{goto b
}
I= *_i32(a,uint32(l))
J= *_i32(a,uint32(l)+16)
K= *_i32(a,uint32(c+4))
L= *_i32(a,uint32(y)+16)
N= *_i32(a,uint32(l0)+132)
g=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,I,J,l4+K,L)
a=m.M
O=m.ExcPending
if O!=0{goto h
}
if l11!=0{goto i
}
j:q=b+12
r=0
s= *_i32(a,uint32(l5))
if uint32(s)<=uint32(g){j=r
goto c
}
P=Fn29270(m,q,l1)
a=m.M
t=P+g
if uint32(s)<=uint32(t){j=r
goto c
}
if l6!=0{goto k
}
l: *_i32(a,uint32(l5))=t
Q= *_i32(a,uint32(q))
*_i32(a,uint32(l2))=Q
j=1
c:if j==0{goto b
}
*_i32(a,uint32(l8))=e
b:c=c+8
h=h+4
e=e+1
goto f
h:return
i: *_i32(a,uint32(h))=g
goto j
k: *_i32(a,uint32(l6))=g
goto l
}
func Fn29417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var B,b,C,D,E,F,e,i,j,k,l,n,G,o,p,q int32
var r,s,f,H,t,I,J,u,v,w,x,y,z,g,K,A int32
var L,N,d,O,P,Q,c,R,S,T,U,V,W int32
var h,X,Y,Z,aa int64
B=m.G0
b=B-1328
m.G0=b
h=0
*_i64(a,uint32(b)+1296)=h
*_i64(a,uint32(b)+1304)=h
*_i64(a,uint32(b)+1312)=h
C= *_i32(a,uint32(l0)+uint32(_consts[175]))
D=int32(*_u8(a,uint32(C)+28))
*_i64(a,uint32(b)+1320)=h
if l1!=0{Fn29348(m,l0,l1,l2,l4,l5,D)
a=m.M
}else{}
E= *_i32(a,uint32(l2)+uint32(_consts[194]))
F= *_i32(a,uint32(E))
e= *_i32(a,uint32(l0)+uint32(_consts[195]))
if e!=0{i=7
}else{i=1
}
j=l2+4664
Fn26978(m,l0+243744,l2+224,F,i,b+1172,j,l2+6520,0,b+1204,b+1236)
a=m.M
if e!=0{k=28
}else{k=4
}
l=b+1296+k
if e!=0{n=1167
}else{n=1161
}
G=int32(*_u8(a,uint32(b+12+n)))
if G!=0{o=b+8
p=j+i<<6
q=int32(*_i16(a,uint32(p)))
r= -1
s=31
f=3
H=int32(uint32(q+int32(uint32(q^r)>>(uint(s)%32))+f)>>(uint(f)%32))
*_u16(a,uint32(o))=uint16(H)
t=int32(*_i16(a,uint32(p)+2))
I=int32(uint32(t+int32(uint32(t^r)>>(uint(s)%32))+f)>>(uint(f)%32))
*_u16(a,uint32(o)+2)=uint16(I)
J= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l))=J
}else{u=b+8
if e!=0{v=1220
}else{v=1196
}
w=b+12+v
x=int32(*_i16(a,uint32(w)))
y= -1
z=31
g=3
K=int32(uint32(x+int32(uint32(x^y)>>(uint(z)%32))+g)>>(uint(g)%32))
*_u16(a,uint32(u))=uint16(K)
A=int32(*_i16(a,uint32(w)+2))
L=int32(uint32(A+int32(uint32(A^y)>>(uint(z)%32))+g)>>(uint(g)%32))
*_u16(a,uint32(u)+2)=uint16(L)
N= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l))=N
}
d=b+1296
O=m.G0
P=m.G4
if O-P<65536{base.Wasm_trap_unreachable()
for{}
}else{Q=m.G0
m.G0=Q-32
c=l3
for{X= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+44)=X
Y= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+36)=Y
Z= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+28)=Z
aa= *_i64(a,uint32(d))
*_i64(a,uint32(c)+20)=aa
base.MemoryFill(m,c+52,int32(0),int32(48))
R=int32(*_u8(a,uint32(c)))
if uint32(R)<3{break
}
S= *_i32(a,uint32(c)+4)
Fn29418(m,S,d)
a=m.M
T= *_i32(a,uint32(c)+8)
Fn29418(m,T,d)
a=m.M
U= *_i32(a,uint32(c)+12)
Fn29418(m,U,d)
a=m.M
V= *_i32(a,uint32(c)+16)
c=V
continue
break
}
W=m.G0
m.G0=W+32
m.G0=b+1328
return
}
}
func Fn29663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var n,ah,c,ai,aj,ak,g,al,h,x,y,z,i,A,B,f int32
var C,D,E,F,am,an,o,p,G,b,H,I,q,J,K,L int32
var ao,d,ap,e,aq,N,ar,as,O,P,at,au,av,Q,aw,ax int32
var j,ay,R,S,T,U,V,W,r,X,Y,k,Z,s,aa,ab int32
var l,az,t,ac,ad,aA,u int32
var ae,aB,aC,v,af,w,ag,aD int64
n=0
ah=m.G0
c=ah-192
m.G0=c
if l0==n{u=n
}else{ai= *_i32(a,uint32(l0)+4048)
aj= *_i32(a,uint32(ai))
ak=int32(*_u16(a,uint32(aj)+155))
g=int32(uint32(ak)>>7)&1
if g!=0{h=l1+252
}else{al= *_i32(a,uint32(l0)+uint32(_consts[196]))
h=al
}
x=0
y= *_i32(a,uint32(h))
if y== -1{i=x
}else{z= *_i32(a,uint32(h)+4)
if z== -1{i=x
}else{if y!=16384{i=1
}else{i=base.B2i32(z!=16384)
}
}
}
if i==0{u=n
}else{A=0
*_i32(a,uint32(c)+92)=A
ae=0
*_i64(a,uint32(c)+84)=ae
*_i32(a,uint32(c)+72)=A
*_i64(a,uint32(c)+64)=ae
B=11
f= *_i32(a,uint32(l0)+uint32(_consts[193]))
if f<B{C=B
}else{C=21-f
}
*_i32(a,uint32(c)+80)=C
D=10
if f<=D{E=D
}else{E=f
}
*_i32(a,uint32(c)+76)=E-7
F=0
*_i32(a,uint32(c)+16)=F
am= *_i32(a,uint32(l0)+uint32(_consts[192]))
an= *_i32(a,uint32(am)+140)
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+12)=F
G=1
b=c+20
H=2
if g!=0{I=28
}else{I=48
}
q=l0+I
*_i32(a,uint32(b)+160)=g
*_i32(a,uint32(b)+144)=int32(uint32(an)>>3)&G
*_i32(a,uint32(b)+140)=f
*_i32(a,uint32(b)+132)=o
*_i32(a,uint32(b)+128)=p
*_i32(a,uint32(b)+104)=l3<<(uint(H)%32)>>(uint(p)%32)
*_i32(a,uint32(b)+100)=l2<<(uint(H)%32)>>(uint(o)%32)
*_i32(a,uint32(b)+96)=l7
*_i32(a,uint32(b)+92)=l6
*_i64(a,uint32(b))=0
J=4096
K=288
L=10
*_i32(a,uint32(b)+168)=J-int32(uint32(K)>>(uint(p)%32))<<(uint(L)%32)
*_i32(a,uint32(b)+164)=J-int32(uint32(K)>>(uint(o)%32))<<(uint(L)%32)
Fn29653(m,c+104,c+12,l6,l7,g)
a=m.M
*_i32(a,uint32(b)+136)=h
aB= *_i64(a,uint32(q))
*_i64(a,uint32(b)+108)=aB
aC= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+116)=aC
ao= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+124)=ao
d=c+20
ap=m.G0
e=ap-32
m.G0=e
aq=int32(*_i16(a,uint32(l4)+2))
N=1
ar= *_i32(a,uint32(d)+128)
as= *_i32(a,uint32(d)+104)
O=4
P=int32(int64(aq<<(uint(N-ar)%32))+int64(as<<(uint(O)%32)))
at=int32(*_i16(a,uint32(l4)))
au= *_i32(a,uint32(d)+132)
av= *_i32(a,uint32(d)+100)
Q=int32(int64(at<<(uint(N-au)%32))+int64(av<<(uint(O)%32)))
aw= *_i32(a,uint32(d)+120)
ax= *_i32(a,uint32(d)+116)
j= *_i32(a,uint32(d)+136)
ay=Fn26782(m,j)
a=m.M
if ay==0{R=6
U=P<<(uint(R)%32)
V=Q<<(uint(R)%32)
}else{S= *_i32(a,uint32(j)+4)
v=base.I64_extend_i32_s(S)*base.I64_extend_i32_s(Q)+base.I64_extend_i32_s(S<<3-131072)
if v<0{af=0-int64(uint64(128-v)>>8)
}else{af=int64(uint64(v+128)>>8)
}
T= *_i32(a,uint32(j))
w=base.I64_extend_i32_s(T)*base.I64_extend_i32_s(P)+base.I64_extend_i32_s(T<<3-131072)
if w<0{ag=0-int64(uint64(128-w)>>8)
}else{ag=int64(uint64(w+128)>>8)
}
U=base.I32_wrap_i64(ag)
V=base.I32_wrap_i64(af)
}
aD= *_i64(a,uint32(j)+8)
*_i64(a,uint32(e)+8)=aD
W= *_i32(a,uint32(d)+164)
r=V+32
X=aw<<10+4096
if r<X{Y=r
}else{Y=X
}
if r<W{k=W
}else{k=Y
}
*_i32(a,uint32(e)+28)=k
*_i32(a,uint32(e)+20)=k&1023
Z= *_i32(a,uint32(d)+168)
s=U+32
aa=ax<<10+4096
if s<aa{ab=s
}else{ab=aa
}
if s<Z{l=Z
}else{l=ab
}
*_i32(a,uint32(e)+24)=l
*_i32(a,uint32(e)+16)=l&1023
az= *_i32(a,uint32(d)+112)
t= *_i32(a,uint32(d)+124)
ac=10
ad=az+t*(k>>(uint(ac)%32))+l>>(uint(ac)%32)
aA= *_i32(a,uint32(d)+4)
if uint32(aA)<=1{Fn26783(m,ad,t,l5,l6,d,e+8)
a=m.M
}else{Fn26788(m,ad,t,l5,l6,d,e+8)
a=m.M
}
m.G0=e+32
u=G
}
}
m.G0=c+192
return u
}
func Fn29902(m*base.Module,l0 int32){a:=m.M
var f int32
var b,c,d,e int64
f=l0-32
b= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l0)+8)=b
c= *_i64(a,uint32(f))
*_i64(a,uint32(l0))=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+64)=c
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+96)=c
*_i64(a,uint32(l0)+104)=b
*_i64(a,uint32(l0)+128)=c
*_i64(a,uint32(l0)+136)=b
*_i64(a,uint32(l0)+160)=c
*_i64(a,uint32(l0)+168)=b
*_i64(a,uint32(l0)+192)=c
*_i64(a,uint32(l0)+200)=b
*_i64(a,uint32(l0)+224)=c
*_i64(a,uint32(l0)+232)=b
d= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l0)+264)=d
e= *_i64(a,uint32(f))
*_i64(a,uint32(l0)+256)=e
*_i64(a,uint32(l0)+296)=d
*_i64(a,uint32(l0)+288)=e
*_i64(a,uint32(l0)+328)=d
*_i64(a,uint32(l0)+320)=e
*_i64(a,uint32(l0)+360)=d
*_i64(a,uint32(l0)+352)=e
*_i64(a,uint32(l0)+384)=e
*_i64(a,uint32(l0)+392)=d
*_i64(a,uint32(l0)+424)=d
*_i64(a,uint32(l0)+416)=e
*_i64(a,uint32(l0)+448)=e
*_i64(a,uint32(l0)+456)=d
*_i64(a,uint32(l0)+488)=d
*_i64(a,uint32(l0)+480)=e
return
}
func Fn29908(m*base.Module,l0 int32){a:=m.M
var g,h,d,b,e,i,c,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,f int32
g= *(*int32)(unsafe.Add(a,_consts[197]))
h=int32(*_u8(a,uint32(l0-33)))
d=0
for{b=l0+d
e=1
i=int32(*_u8(a,uint32(b-e)))
c=g-h+i
j=int32(*_u8(a,uint32(l0-32)))
k=int32(*_u8(a,uint32(c+j)))
*_u8(a,uint32(b))=uint8(k)
l=int32(*_u8(a,uint32(l0-31)))
n=int32(*_u8(a,uint32(c+l)))
*_u8(a,uint32(b+e))=uint8(n)
o=int32(*_u8(a,uint32(l0-30)))
p=int32(*_u8(a,uint32(c+o)))
*_u8(a,uint32(b+2))=uint8(p)
q=int32(*_u8(a,uint32(l0-29)))
r=int32(*_u8(a,uint32(c+q)))
*_u8(a,uint32(b+3))=uint8(r)
s=int32(*_u8(a,uint32(l0-28)))
t=int32(*_u8(a,uint32(c+s)))
*_u8(a,uint32(b+4))=uint8(t)
u=int32(*_u8(a,uint32(l0-27)))
v=int32(*_u8(a,uint32(c+u)))
*_u8(a,uint32(b+5))=uint8(v)
w=int32(*_u8(a,uint32(l0-26)))
x=int32(*_u8(a,uint32(c+w)))
*_u8(a,uint32(b+6))=uint8(x)
y=int32(*_u8(a,uint32(l0-25)))
z=int32(*_u8(a,uint32(c+y)))
*_u8(a,uint32(b+7))=uint8(z)
f=d+32
if f!=256{d=f
continue
}
break
break
}
return
}
func Fn29963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,n,d,e,g,o,p,b,q,c,r,s,t,h,u,i int32
var j,v,w,x,k,l int32
f=0
if l2<=f{goto a
}
n= *_i32(a,uint32(l3-4))
if l2!=1{goto b
}
j=n
v=f
c:w=v<<2
x= *_i32(a,uint32(l0+w))
k= -16711936
l=16711935
*_i32(a,uint32(l3+w))=(x&k+j&k)&k|(x&l+j&l)&l
a:return
b:d=l0
e=l3
g=n
o=f
d:p= *_i32(a,uint32(d))
b= -16711936
q=(p&b+g&b)&b
c=16711935
r=(p&c+g&c)&c
*_i32(a,uint32(e))=q|r
s=4
t= *_i32(a,uint32(d+s))
h=(t&b+q)&b|(t&c+r)&c
*_i32(a,uint32(e+s))=h
u=8
i=o+2
if l2&2147483646!=i{d=d+u
e=e+u
g=h
o=i
goto d
}
if l2&1==0{goto a
}
j=h
v=i
goto c
}
func Fn30207(m*base.Module,l0 int32)int32{a:=m.M
var C,ab,ac,D,ad,E,F,ae,b,k,p,af,f,G,H,I int32
var d,J,g,l,K,L,q,N,r,n,s,e,t,h,o,u int32
var v,O,P,ag,ah,ai,aj,Q,ak,R,i,w,x,y,z,S int32
var T,A,c,U,al,am,V,W,an,X,Y,Z,ao,j int32
var B,ap,aa,aq int64
C=2
ab= *_i32(a,uint32(l0)+52)
if ab!=0{j=C
goto b
}
ac= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0))
if uint32(ac-D)<8{j=C
goto b
}
ad= *_i32(a,uint32(l0)+4)
if uint32(ad-D)<8{j=1
goto b
}
B=1
E=60
F=0
ap=base.I64_div_u_s(int64(2147418112),B)
aa=base.I64_extend_i32_u(E)
if 4294967295<uint64(B*aa){b=F
goto f
}
if uint64(ap)<uint64(aa){b=F
goto f
}
ae=Fn38024(m,base.I32_wrap_i64(B),E)
a=m.M
b=ae
f:if b==0{j=2
goto b
}
k=1
p=0
af=m.G0
f=af-48
m.G0=f
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0))
I=G-H
if uint32(I)<8{c=k
goto a
}
if uint32(I)<uint32(p){c=k
goto a
}
d=H
J=G
g=p
l=p
k:K= *_i32(a,uint32(l0)+16)
L=K+d
q= *_i32(a,uint32(L))
N=d+4
*_i32(a,uint32(l0))=N
r= *_i32(a,uint32(N+K))
n=d+8
*_i32(a,uint32(l0))=n
s=2
if 4294967286<uint32(r){c=s
goto a
}
e=r&1+r
t= *_i32(a,uint32(l0)+8)
if uint32(t-n)<uint32(e){c=s
goto a
}
h=J-n
if uint32(e)<uint32(h){goto l
}
o=h
m:u=o+8
if q!=540561494{goto n
}
o:if l!=0{goto c
}
P=Fn29854(m,L,u,f+8)
a=m.M
ag=base.B2i32(uint32(e)<=uint32(h))
if uint32(e)<=uint32(h){goto g
}
if P!=7{goto g
}
c=1
a:m.G0=f+48
if c==2{goto h
}
U= *_i32(a,uint32(l0)+28)
if U&16!=0{goto i
}
al= *_i32(a,uint32(b)+52)
if al==0{goto i
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+48)=0
i:am= *_i32(a,uint32(l0)+24)
if am!=0{goto d
}
V= *_i32(a,uint32(b)+8)
if V<=0{goto d
}
W= *_i32(a,uint32(b)+12)
if W<=0{goto d
}
*_i32(a,uint32(l0)+36)=W
*_i32(a,uint32(l0)+32)=V
*_i32(a,uint32(l0)+20)=1
an= *_i32(a,uint32(b)+16)
if an!=0{goto p
}
X=0
q: *_i32(a,uint32(l0)+28)=X|U
d:Y= *_i32(a,uint32(l0)+56)
Z= *_i32(a,uint32(Y))
if Z!=0{goto r
}
j: *_i32(a,uint32(Y))=b
*_i32(a,uint32(l0)+48)=1
*_i32(a,uint32(l0)+56)=b+56
*_i32(a,uint32(b)+56)=0
return c
b:return j
h:Fn38023(m,b)
a=m.M
j=2
goto b
s:c=A
goto a
l:o=e
goto m
e:S=base.B2i32(uint32(h)<uint32(e))
if i==y{c=S
goto a
}
T= *_i32(a,uint32(l0)+4)
if uint32(T-i)<8{goto t
}
A=S
u:if z&base.B2i32(A==0)!=0{d=i
J=T
g=w
l=x
goto k
}
goto s
c: *_i32(a,uint32(l0))=d
i=d
w=g
x=l
y=t
z=0
goto e
n:if q!=1278758998{goto v
}
if g!=0{c=s
goto a
}
goto o
v:if q!=1213221953{goto c
}
if g!=0{goto c
}
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+32)=k
v=1
*_i32(a,uint32(b)+16)=v
O=n+o
*_i32(a,uint32(l0))=O
i=O
w=v
x=l
y=t
z=v
goto e
g:if P==0{*_i32(a,uint32(b)+44)=u
*_i32(a,uint32(b)+40)=d
aq= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+8)=aq
*_i32(a,uint32(b)+32)=k
*_i32(a,uint32(b)+36)=ag
ah= *_i32(a,uint32(b)+16)
ai= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+16)=ah|ai
aj= *_i32(a,uint32(l0))
Q=aj+o
*_i32(a,uint32(l0))=Q
ak= *_i32(a,uint32(l0)+8)
R=1
i=Q
w=g
x=R
y=ak
z=R
goto e
}
c=2
goto a
t:A=1
goto u
p:X=16
goto q
r:ao= *_i32(a,uint32(Z)+36)
if ao==0{goto h
}
goto j
goto j
}
func Fn30217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,b,o,e,f,g,B,p,q,h,i,j,d,C,r,D int32
var s,E,t,F,u,k,v,w,l,n,x,G,y,z,A int32
if l4<=0{goto a
}
c= *_i32(a,uint32(l0)+28)
if c==0{goto a
}
b= *_i32(a,uint32(l0)+36)
o=c&3
e=l1
f=l3
g=l4
b:B= *_i32(a,uint32(l2))
p= *_i32(a,uint32(B+f<<2))
q= *_i32(a,uint32(e))
h=0
if base.B2i32(uint32(c)<4)==h{goto c
}
v=q
w=h
d:l=v
n=w+p
x=o
e:G=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(n))=uint8(G)
y=1
z=x-y
if z!=0{l=b+l
n=n+y
x=z
goto e
}
f:A=1
if 2<=g{e=e+4
f=f+A
g=g-A
goto b
}
a:return
c:i=q
j=h
g:d=j+p
C=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(d))=uint8(C)
r=b+i
D=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(d+1))=uint8(D)
s=b+r
E=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(d+2))=uint8(E)
t=b+s
F=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(d+3))=uint8(F)
u=b+t
k=j+4
if c&-4!=k{i=u
j=k
goto g
}
if o==0{goto f
}
v=u
w=k
goto d
}
func Fn30238(m*base.Module,l0 int32){a:=m.M
var c,p,q,r,s,t,u,n,v,d,e,f,g,h,i,j int32
var k,l,b,o,w int32
c=0
p=m.G0
q=m.G4
if p-q<65536{base.Wasm_trap_unreachable()
for{}
}else{r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+352)
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t))
n=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,131072)
a=m.M
v=m.ExcPending
if v!=0{return
}
*_i32(a,uint32(s)+20)=n
d=c
e=134250495
f=c
g=32768
h=c
i=c
j=c
k=c
l=c
for{b=l+n
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+uint32(_consts[198]))=k
*_i32(a,uint32(b)+uint32(_consts[199]))=j
*_i32(a,uint32(b)+uint32(_consts[200]))=e
*_i32(a,uint32(b)+uint32(_consts[201]))=i
*_i32(a,uint32(b)+uint32(_consts[202]))=h
*_i32(a,uint32(b)+uint32(_consts[203]))=g
*_i32(a,uint32(b)+uint32(_consts[204]))=f
o=l+4
if o!=16384{d=d+19595
e=e+32768
f=f+38470
g=g+7471
h=h-11059
i=i-21709
j=j-27439
k=k-5329
l=o
continue
}
break
break
}
w=m.G0
m.G0=w+32
return
}
}
func Fn30269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var s,t,u,l,f,c,v,g,b,h,i,j,n,o,d,e int32
var w,x,y,z,A,B,p,k,q,r,C,D,E,F int32
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
if l6==0{goto b
}
l=2
f=l2+l4<<(uint(l)%32)
c= *_i32(a,uint32(l0)+360)
v= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(c+v<<(uint(l)%32)+24))
b= *_i32(a,uint32(c)+40)
h= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(c)+12)
n=0
if l6!=1{goto d
}
q=n
r=l5
e:m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,r,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,l3+q<<7,g,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F=m.G0
m.G0=F+32
return
c:base.Wasm_trap_unreachable()
for{}
d:o=n
d=l5
e=l3
f:m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,d,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,e,g,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,d+8,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,e+128,g,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=d+16
k=o+2
if l6&-2!=k{o=k
d=p
e=e+256
goto f
}
if l6&1==0{goto b
}
q=k
r=p
goto e
a:return
}
func Fn30272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var s,t,u,l,f,c,v,g,b,h,i,j,n,o,d,e int32
var w,x,y,z,A,B,p,k,q,r,C,D,E,F int32
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
if l6==0{goto b
}
l=2
f=l2+l4<<(uint(l)%32)
c= *_i32(a,uint32(l0)+360)
v= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(c+v<<(uint(l)%32)+56))
b= *_i32(a,uint32(c)+72)
h= *_i32(a,uint32(c)+52)
i= *_i32(a,uint32(c)+48)
j= *_i32(a,uint32(c)+44)
n=0
if l6!=1{goto d
}
q=n
r=l5
e:m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,r,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,l3+q<<7,g,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F=m.G0
m.G0=F+32
return
c:base.Wasm_trap_unreachable()
for{}
d:o=n
d=l5
e=l3
f:m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,d,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,e,g,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.T0[i].(func(*base.Module,int32,int32,int32))(m,f,d+8,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
m.T0[h].(func(*base.Module,int32,int32,int32))(m,e+128,g,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=d+16
k=o+2
if l6&-2!=k{o=k
d=p
e=e+256
goto f
}
if l6&1==0{goto b
}
q=k
r=p
goto e
a:return
}
func Fn30916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,b,d,f,e,t,u,g,v,h,w,i,j,x int32
var y,z,k,A,B,C,D,E,F,l,G,H,I,J,K,L int32
var n,o,p,N,c int32
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s-16
m.G0=b
d= *_i32(a,uint32(l0)+100)
f= *_i32(a,uint32(l0)+784)
if f==0{goto d
}
g=f
e:v=int32(*_u16(a,uint32(l0)+14))
if uint32(v)<uint32(l1){c=6
goto b
}
if l1!=0{goto f
}
H= *_i32(a,uint32(l0)+24)
Fn30730(m,d,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
J= *_i32(a,uint32(l0)+804)
K=Fn30840(m,d,J,b+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+24)=K
n= *_i32(a,uint32(b)+12)
if n!=0{c=n
goto b
}
o=0
p=Fn30914(m,l0,o,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if uint32(p)<4294967294{c=p
goto b
}
g:c=0
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:e=Fn30911(m,l0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e!=0{c=e
goto b
}
u= *_i32(a,uint32(l0)+784)
g=u
goto e
a:return 0
f:h= *_i32(a,uint32(g)+12)
w= *_i32(a,uint32(h)+16)
i=w+l1*12
j=8
x=int32(*_u16(a,uint32(i-j)))
y= *_i32(a,uint32(l0)+580)
z= *_i32(a,uint32(y)+172)
k=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,l0,x,b+j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{c=k
goto b
}
B= *_i32(a,uint32(l0)+24)
Fn30730(m,d,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=D
E= *_i32(a,uint32(h))
F= *_i32(a,uint32(i-12))
l=Fn30914(m,l0,E,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 4294967293<uint32(l){goto g
}
c=l
goto b
}
func Fn30996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,u,c,j,b,g,v,w,x,y,z,A,B,C,D,E int32
var F,G,H,I,J,K,L,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,d,o,k,l,p,q,n,e,r int32
var s,t,h int32
var i int64
f=0
u=m.G0
c=u-16
m.G0=c
j= *_i32(a,uint32(l0)+532)
if j==f{h=6
}else{b= *_i32(a,uint32(j)+136)
g= *_i32(a,uint32(j)+4)
switch g-1{case 0:v= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c))=v
case 1:w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=w+x
y= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=y+z
case 2:A= *_i32(a,uint32(b)+4)
B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c))=A+(B+(C+D))
E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(b)+12)
G= *_i32(a,uint32(b)+24)
H= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+4)=E+(F+(G+H))
I= *_i32(a,uint32(b)+16)
J= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(b)+24)
L= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+8)=I+(J+(K+L))
default:N= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(b)+12)
P= *_i32(a,uint32(b)+20)
Q= *_i32(a,uint32(b)+28)
R= *_i32(a,uint32(b)+36)
S= *_i32(a,uint32(b)+44)
T= *_i32(a,uint32(b)+52)
U= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c))=N+(O+(P+(Q+(R+(S+(T+U))))))
V= *_i32(a,uint32(b)+8)
W= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(b)+24)
Y= *_i32(a,uint32(b)+28)
Z= *_i32(a,uint32(b)+40)
aa= *_i32(a,uint32(b)+44)
ab= *_i32(a,uint32(b)+56)
ac= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+4)=V+(W+(X+(Y+(Z+(aa+(ab+ac))))))
ad= *_i32(a,uint32(b)+16)
ae= *_i32(a,uint32(b)+20)
af= *_i32(a,uint32(b)+24)
ag= *_i32(a,uint32(b)+28)
ah= *_i32(a,uint32(b)+48)
ai= *_i32(a,uint32(b)+52)
aj= *_i32(a,uint32(b)+56)
ak= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+8)=ad+(ae+(af+(ag+(ah+(ai+(aj+ak))))))
al= *_i32(a,uint32(b)+32)
am= *_i32(a,uint32(b)+36)
an= *_i32(a,uint32(b)+40)
ao= *_i32(a,uint32(b)+44)
ap= *_i32(a,uint32(b)+48)
aq= *_i32(a,uint32(b)+52)
ar= *_i32(a,uint32(b)+56)
as= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+12)=al+(am+(an+(ao+(ap+(aq+(ar+as))))))
}
if uint32(l1)<uint32(g){d=l1
}else{d=g
}
if d==0{}else{o=d<<2
if o==0{}else{base.MemoryCopy(m,l2,c,o)
}
}
if uint32(l1)<=uint32(g){h=f
}else{k=(l1-d)&7
if k!=0{l=l2+d<<2
p=k
for{*_i32(a,uint32(l))=32768
q=p-1
if q!=0{l=l+4
p=q
continue
}
break
break
}
n=k+d
}else{n=d
}
if 4294967288<uint32(d-l1){h=f
}else{e=l2+n<<2
r=l1-n
for{i=140737488388096
*_i64(a,uint32(e))=i
*_i64(a,uint32(e+24))=i
*_i64(a,uint32(e+16))=i
s=8
*_i64(a,uint32(e+s))=i
t=r-s
if t!=0{e=e+32
r=t
continue
}
break
break
}
h=f
}
}
}
m.G0=c+16
return h
}
func Fn31413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,A,b,c,k,l,d,n,h,i,o,p,B,e,q,r int32
var f,s,t,C,D,u,E,g,v,F,G,H,w,I,x,y int32
var z int32
j=0
A=m.G0
b=A-128
m.G0=b
if j<l2{goto b
}
c:m.G0=b+128
return
b:c=l2
k=j
d:l=16
if uint32(l)<=uint32(c){goto e
}
d=c
f:n=d<<1
h=b
i=l3
o=n
p=k
g:B= *_i32(a,uint32(i))
e=B+p
*_i32(a,uint32(h))=(e+e>>31+32768)& -65536>>16
q=4
r=o-1
if r!=0{h=h+q
i=i+q
o=r
p=e
goto g
}
f=b
s=0
h:t=f+4
C= *_i32(a,uint32(t))
D= *_i32(a,uint32(f))
*_i32(a,uint32(t))=C-D
u=s+2
if uint32(u)<uint32(n){f=f+8
s=u
goto h
}
E= *_i32(a,uint32(l0)+4)
if E!=0{goto a
}
g=b
v=d+1
i:F= *_i32(a,uint32(g))
G= *_i32(a,uint32(g+4))
H= *_i32(a,uint32(l0))
w=Fn31422(m,l0+base.B2i32(l1!=0)*36+16,F,G,H,0)
a=m.M
I=m.ExcPending
if I!=0{goto j
}
if w!=0{goto k
}
x=1
y=v-x
if x<y{g=g+8
v=y
goto i
}
a:z=c-d
if 0<z{c=z
k=e
goto d
}
goto c
e:d=l
goto f
j:return
k: *_i32(a,uint32(l0)+4)=w
goto a
}
func Fn31524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,p,b,q,d,r,s,t,h,u,i,v,j,w,x,y int32
var k,e,z,A,B,l,C,c,D,E,F,n,o,G,H,I int32
var f int32
g=3
p= *_i32(a,uint32(l0)+64)
if p!=g{goto c
}
d:f=0
a:return f
c: *_i32(a,uint32(l0)+64)=3
b= *_i32(a,uint32(l0)+20)
if b==0{f=g
goto a
}
q=int32(*_u8(a,uint32(l0)+68))
if q!=0{goto e
}
f:y=int32(*_u16(a,uint32(b)))
k=y+1
g: *_u16(a,uint32(b))=uint16(k)
e= *_i32(a,uint32(l0)+12)
z=int32(*_u16(a,uint32(e)+22))
A=int32(*_u16(a,uint32(e)+58))
B= *_i32(a,uint32(e)+4)
if uint32(B)<uint32(z+A+1){goto h
}
i:c= *_i32(a,uint32(l0)+20)
D=int32(*_u8(a,uint32(l0)+68))
if D!=0{goto j
}
k:H=int32(*_u16(a,uint32(c)+2))
I=H+1
*_u16(a,uint32(c)+2)=uint16(I)
goto d
e:d= *_i32(a,uint32(l0)+12)
r=int32(*_u16(a,uint32(d)+56))
s=int32(*_u16(a,uint32(d)+20))
t= *_i32(a,uint32(d)+8)
if uint32(t)<=uint32(r+s){goto l
}
m:i=int32(*_u16(a,uint32(b)))
if i==0{k=1
goto g
}
v= *_i32(a,uint32(b)+12)
j=1
w=int32(*_u16(a,uint32(b)+2))
x=w-j
*_u16(a,uint32(v+i<<(uint(j)%32)-2))=uint16(x)
goto f
l:h=Fn30733(m,d,0,1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if h!=0{f=h
goto a
}
goto m
b:return 0
h:l=Fn30733(m,e,1,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l!=0{f=l
goto a
}
goto i
j:E= *_i32(a,uint32(c)+8)
F= *_i32(a,uint32(c)+4)
n=int32(*_u16(a,uint32(c)+2))
o=F+n<<3
*_i32(a,uint32(o))=(l1+l1>>31+32768)& -65536>>16
*_i32(a,uint32(o)+4)=(l2+l2>>31+32768)& -65536>>16
G=1
*_u8(a,uint32(E+n))=uint8(G)
goto k
}
func Fn31925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,b,A,B,C,D,n,o,f,E,p,q,r,e,c,g int32
var s,h,t,u,i,j,v,w,x,k,l,F,G,H,I,y int32
var J,d,K,L int32
_,_=C,K
z=m.G0
b=z-48
m.G0=b
if l2!=0{goto c
}
n=l1
d:o=b+42
f= *_i32(a,uint32(l0)+112)
E=int32(*_i8(a,uint32(f)+uint32(_consts[205])))
if E<=0{d=o
goto a
}
p=1
q=int32(*_i8(a,uint32(f)+uint32(_consts[206])))
if q<=p{goto e
}
r=q
f:e=n
c=o
g=0
s=f
h=0
g:if base.B2i32(e==0)&base.B2i32(uint32(r&255)<=uint32(h&255))!=0{d=c
goto a
}
if g&255!=3{i=c
j=g+1
goto b
}
t=int32(*_u16(a,uint32(s)+uint32(_consts[207])))
if t==0{i=c
j=4
goto b
}
u=c-2
*_u16(a,uint32(u))=uint16(t)
i=u
j=1
b:v=b+8
w=10
x=base.I32_div_s(e,w)
*_i32(a,uint32(v))=x
*_i32(a,uint32(v)+4)=e-x*w
k=i-2
l= *_i32(a,uint32(l0)+112)
F=int32(*_u16(a,uint32(l)+uint32(_consts[208])))
G=int32(*_u16(a,uint32(b)+12))
H=F+G
*_u16(a,uint32(k))=uint16(H)
I= *_i32(a,uint32(b)+8)
y=base.I32_extend8_s(h+1)
J=int32(*_i8(a,uint32(l)+uint32(_consts[205])))
if y<J{e=I
c=k
g=j
s=l
h=y
goto g
}
d=k
a:K=Fn35502(m,l3,d,0,13-(d-(b+16))>>1)
a=m.M
L=m.ExcPending
if L!=0{goto h
}
*_i32(a,uint32(b)+4)=d
m.G0=b+48
return
c:A= *_i32(a,uint32(l0)+112)
B=int32(*_u16(a,uint32(A)+uint32(_consts[209])))
*_u16(a,uint32(b)+16)=uint16(B)
C=Fn35502(m,l3,b+16,0,1)
a=m.M
D=m.ExcPending
if D==0{n=0-l1
goto d
}
h:return
e:r=p
goto f
}
func Fn32156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,E,l,n,o,p,d,q,r,s,t,e,c,b,u,F int32
var G,H,I,v,J,f,g,w,x,K,L,h int32
var i,y,z,A,j,B,C,D int64
k=0
E= *_i32(a,uint32(l3))
if k<E{h=k
goto a
}
if l2<0{goto d
}
if uint32(l2)<13{c=l1
b=l2
goto b
}
q=l1
r=l2
j=base.I64_extend_i32_s(l1)*12+17
e:B=base.I64_rem_s(j,int64(19))
s=q+1
C=12
if B<0{goto f
}
D=C
g:if B<D{goto h
}
t= -13
i:e=t+r
if 12<uint32(e){q=s
r=e
j=j+C
goto e
}
c=s
b=e
b:u=1
if uint32(b-u)<=uint32(u){goto j
}
L=int32(*_i8(a,uint32(b*3)+uint32(_consts[210])))
h=L
a:return h
d:l=l1
n=l2
i=base.I64_extend_i32_s(l1)*12+5
k:y=base.I64_rem_s(i,int64(19))
z=12
o=l-1
if y<0{goto l
}
A=z
m:if y<A{goto n
}
p=13
o:d=p+n
if d<0{l=o
n=d
i=i-z
goto k
}
c=o
b=d
goto b
l:A= -7
goto m
n:p=12
goto o
f:D= -7
goto g
h:t= -12
goto i
j:F=Fn32157(m,c+1,l3)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H=Fn32157(m,c,l3)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
v=0
J= *_i32(a,uint32(l3))
if v<J{h=v
goto a
}
f=F-H
if 380<f{goto p
}
g=f
q:if g==355{goto r
}
w=1
s:if g!=353{goto t
}
x=0
u:K=int32(*_i8(a,uint32(b*3+x)+uint32(_consts[210])))
return K
c:return 0
p:g=f-30
goto q
r:w=2
goto s
t:x=w
goto u
}
func Fn32294(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,o,p,d,g,e,q,r,s,b,t,h,i,u,f int32
var j,k,v,w,l int32
var x,y,z int64
n=m.G0
c=n-16
m.G0=c
o=255
*_u8(a,uint32(l0)+10)=uint8(o)
p=65535
*_u16(a,uint32(l0)+8)=uint16(p)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25849780
d=c+8
g= *_i32(a,uint32(l1)+52)
if g!=0{goto c
}
e=9844351
d: *_i32(a,uint32(d))=e
if e==0{goto e
}
q=Fn37997(m,e)
a=m.M
*_i32(a,uint32(d)+4)=q
f:x= *_i64(a,uint32(d))
*_i64(a,uint32(c))=x
r=Fn32295(m,c,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto g
}
h:m.G0=c+16
return
c:e=g
goto d
e: *_i32(a,uint32(d)+4)=0
goto f
a:return
g:b=Fn34278(m,64)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b!=0{goto i
}
j: *_i32(a,uint32(l0)+4)=b
goto h
i:y= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=y
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=h
i= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=i
u=int32(*_u8(a,uint32(l1)+16))
*_u8(a,uint32(b)+16)=uint8(u)
f=l1+20
if f==h{goto k
}
v=0
*_u8(a,uint32(l1)+16)=uint8(v)
*_i32(a,uint32(l1)+12)=8
*_i32(a,uint32(l1)+8)=f
b:w= *_i32(a,uint32(l1)+52)
l=0
*_i32(a,uint32(l1)+52)=l
*_i32(a,uint32(l1)+4)=l
z= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+56)=z
*_i32(a,uint32(b)+52)=w
goto j
k:j=b+20
*_i32(a,uint32(b)+8)=j
k=i<<2
if k==0{goto b
}
base.MemoryCopy(m,j,f,k)
goto b
}
func Fn32326(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,r,s,t,b,i,c,e,j,k,f,l,g,u,n,d int32
var v,o,p,w,q,x,y,z,A int32
h=0
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
b=t-16
m.G0=b
if l1<0{goto b
}
i= *_i32(a,uint32(l0)+188)
c=h
e=h
e:if c!=0{goto f
}
f=0
g:l=f
g=i+16+f<<4
h:u= *_i32(a,uint32(g))
n=1
d=l+n
switch u-n{case 0:goto b
default:l=d
g=g+16
goto h
case 4:goto i
}
d:base.Wasm_trap_unreachable()
for{}
c:m.G0=b+16
return
b:if l2==0{goto c
}
y= *_i32(a,uint32(l2))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
j: *_i32(a,uint32(b)+12)=0
Fn32321(m,l0,d,l2,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
o= *_i32(a,uint32(l0)+248)
if o==0{goto k
}
q=o
l:Fn35257(m,q,d,1,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
f:j= *_i32(a,uint32(i+c<<4)+12)
if c<j{goto m
}
k=c
n:f=k
goto g
m:k=j
goto n
i:if d-1< -1{goto b
}
if l1!=e{c=d
e=e+1
goto e
}
goto j
a:return
k:p=Fn35240(m,20423,20424,0,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+248)=p
q=p
goto l
}
func Fn32388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,j,k,o,l,i,n,g,h,p,d,q,e,r,b int32
_,_=o,q
f= *_i32(a,uint32(l0))
if l1==0{goto g
}
c=int32(*_i8(a,uint32(f)))
j=48
k=l2+j
if base.B2i32(uint32(c-j)<=9)&base.B2i32(uint32(c)<uint32(k))!=0{goto c
}
o=base.B2i32(uint32(l2)<11)
if uint32(l2)<11{goto d
}
if c<97{goto d
}
if uint32(c)<uint32(l2+87){goto c
}
d:if uint32(l2)<11{goto e
}
if c<65{goto e
}
if uint32(c)<uint32(l2+55){goto c
}
e:e=f+1
b: *_i32(a,uint32(l0))=e
r= *_i32(a,uint32(l3))
b=base.B2i32(e==r)
a:return b
g:e=f+1
goto b
c:l=1
i=f+l
*_i32(a,uint32(l0))=i
n= *_i32(a,uint32(l3))
if i==n{b=l
goto a
}
g=0
h=f+2
if h==n{b=g
goto a
}
p=int32(*_i8(a,uint32(i)))
if p!=l1{b=g
goto a
}
d=int32(*_i8(a,uint32(h)))
if base.B2i32(uint32(d-48)<=9)&base.B2i32(uint32(d)<uint32(k))!=0{e=h
goto b
}
q=base.B2i32(uint32(l2)<11)
if uint32(l2)<11{goto f
}
if d<97{goto f
}
if uint32(d)<uint32(l2+87){e=h
goto b
}
f:if uint32(l2)<11{b=g
goto a
}
if d<65{b=g
goto a
}
if uint32(l2+55)<=uint32(d){b=g
goto a
}
e=h
goto b
}
func Fn32465(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,d,e,k,l,n,o,p,q,r,f,s,g,t,h,i int32
var u,b,c int32
var v int64
j= *_i32(a,uint32(l2))
if 0<j{goto e
}
l= *(*int32)(unsafe.Add(a,_consts[211]))
if l==2{goto b
}
n=Fn35370(m,28248028)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
Fn32457(m,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[212]))=q
Fn35371(m,28248028)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f:s= *_i32(a,uint32(l2))
if 0<s{goto c
}
g=0
*_i32(a,uint32(l0))=g
*_i32(a,uint32(l0)+12)=g
v= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+4)=v
t= *(*int32)(unsafe.Add(a,_consts[213]))
b=t
g:c=0
*_i32(a,uint32(l0)+80)=c
*_i32(a,uint32(l0)+32)=40
*_i32(a,uint32(l0)+24)= -1
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+16)=b
*_u16(a,uint32(l0)+84)=uint16(c)
*_u16(a,uint32(l0)+36)=uint16(c)
*_i32(a,uint32(l0)+28)=l0+37
return
d:b=25856018
goto g
e: *_i32(a,uint32(l0))=0
d=l0+4
e=9844351
*_i32(a,uint32(d))=e
k=Fn37997(m,e)
a=m.M
*_i32(a,uint32(d)+4)=k
*_i32(a,uint32(l0)+12)=0
goto d
c: *_i32(a,uint32(l0))=0
h=l0+4
i=9844351
*_i32(a,uint32(h))=i
u=Fn37997(m,i)
a=m.M
*_i32(a,uint32(h)+4)=u
*_i32(a,uint32(l0)+12)=0
goto d
b:f= *(*int32)(unsafe.Add(a,_consts[212]))
if f<=0{goto f
}
*_i32(a,uint32(l2))=f
goto c
a:return
}
func Fn32751(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,f,b,c,n,o,p,q,r,d,s,e,t,u,v,w int32
var g,h,x,j,k,y,z,A int32
var l,B int64
_=n
i=0
f=m.G0
b=f+ -64
m.G0=b
*_i32(a,uint32(b)+60)=i
*_i32(a,uint32(b)+12)=40
*_u16(a,uint32(b)+16)=uint16(i)
*_i32(a,uint32(b)+8)=f+ -47
l= *_i64(a,uint32(l1))
c=base.I32_wrap_i64(int64(uint64(l)>>32))
n=Fn34270(m,f+-56,base.I32_wrap_i64(l),c,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2))
if 0<p{goto b
}
q= *_i32(a,uint32(b)+8)
if c<=34{goto e
}
d=Fn34278(m,c+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= *_i32(a,uint32(l0))
if d==0{goto f
}
t= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+8)=t
B= *_i64(a,uint32(e))
*_i64(a,uint32(d))=B
u=int32(*_u8(a,uint32(l0)+8))
if u!=0{goto g
}
h:w=1
*_u8(a,uint32(l0)+8)=uint8(w)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=d
g=c
h=d
c: *_i32(a,uint32(l0)+60)=g
Fn32738(m,h,q,l0+60)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l0)+80)
if j&1!=0{goto i
}
if j==0{goto b
}
k=16
j: *_i32(a,uint32(l2))=k
b:y=int32(*_u8(a,uint32(b)+16))
if y!=0{goto k
}
d:m.G0=b- -64
return
a:return
e:r= *_i32(a,uint32(l0))
g=34
h=r
goto c
f:g=c
h=e
goto c
g:Fn34280(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto h
i:k=65808
goto j
k:z= *_i32(a,uint32(b)+8)
Fn34280(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
goto d
}
func Fn32850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,q,b,r,s,t,h,u,i,j,v,w,c,x,y,z int32
var d,A,B,C,D,E,F,G,H,I,J,K,k,e,L,N int32
var l,n,f,O,o,P,Q,R,p,S,T,U,V,W int32
_=H
g=0
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l4))
if r<=g{goto d
}
e:m.G0=b+16
return
d:s= *_i32(a,uint32(l0)+4)
t=s&1
h=0
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=l1
u= *_i32(a,uint32(l1)+8)
i=int32(*_i16(a,uint32(l1)+4))
*_u8(a,uint32(b)+12)=uint8(t)
if i<h{goto f
}
j=i>>5
g: *_i32(a,uint32(b)+8)=j
v= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=v+l2
w= *_i32(a,uint32(l0)+8)
if w<=0{goto a
}
c=g
h:x= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(b)+4)
if x-y==0{goto a
}
z= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(z+c<<2))
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto i
}
e=c+1
j:L= *_i32(a,uint32(l0)+8)
if e<L{c=e
goto h
}
a:N= *_i32(a,uint32(l0)+8)
if 0<N{goto k
}
c:T=int32(*_u8(a,uint32(l3)+4))
if T!=0{goto l
}
U=int32(*_u8(a,uint32(l3)+68))
if U&1!=0{V=int32(*_u8(a,uint32(l3)+16))
W=V^1
*_u8(a,uint32(l3)+16)=uint8(W)
}
l:goto e
f:j=u
goto g
b:return
i:E= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(d))
G= *_i32(a,uint32(F)+12)
H=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,b,l3,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l4))
if 0<J{goto a
}
K= *_i32(a,uint32(b)+4)
if E==K{goto m
}
k=0
n:e=k
goto j
m:k=c+1
goto n
k:l=0
n=l
f=l
o:O= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(O+f))
P= *_i32(a,uint32(o))
Q= *_i32(a,uint32(P)+20)
m.T0[Q].(func(*base.Module,int32,int32))(m,o,l3)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
p=n+1
S= *_i32(a,uint32(l0)+8)
if p<S{n=p
f=f+4
goto o
}
goto c
goto c
}
func Fn32928(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,k,b,l,n,o,p,q,r,s,t,e,u int32
var v,w,x,f,c,y,z int32
var A,g int64
var B float64
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
d=Fn34278(m,160)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{goto c
}
d:z=m.G0
m.G0=z+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:b=Fn32918(m,d,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i64(a,uint32(b)+148)=0
*_i32(a,uint32(b)+100)=0
*_i32(a,uint32(b))=25866456
if l0!=b{goto e
}
f:goto d
e:A= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=A
n= *_i32(a,uint32(l0)+70)
*_i32(a,uint32(b)+70)=n
o= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+116)=o
p= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+76)=p
q=int32(*_u16(a,uint32(l0)+68))
*_u16(a,uint32(b)+68)=uint16(q)
r=int32(*_u16(a,uint32(l0)+88))
*_u16(a,uint32(b)+88)=uint16(r)
s= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(b)+92)=s
t= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+96)=t
e= *_i32(a,uint32(l0)+100)
if e!=0{goto g
}
f=0
h: *_i32(a,uint32(b)+100)=f
c=0
*_i32(a,uint32(b)+144)=c
*_u16(a,uint32(b)+140)=uint16(c)
g=0
*_i64(a,uint32(b)+132)=g
*_i64(a,uint32(b)+120)=g
*_u16(a,uint32(b)+128)=uint16(c)
B= *_f64(a,uint32(l0)+104)
y= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(b)+148)=c
*_i32(a,uint32(b)+112)=y
*_f64(a,uint32(b)+104)=B
goto f
g:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+48)
w=m.T0[v].(func(*base.Module,int32)int32)(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=w
goto h
}
func Fn32984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 float64,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var h,i,j,b,k,l,n,e,o,p,q,r,c,s,t,u int32
var v,w,x,y,z,d,A,B,C,D,E,F,G,H,f,I int32
var g int32
var J,K,L float64
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+48)
J=m.T0[l].(func(*base.Module,int32,float64)float64)(m,l0,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e= *_i32(a,uint32(l0)+8)
if e!=0{goto d
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto b
}
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+80)
m.T0[B].(func(*base.Module,int32,int32,int32,int32))(m,d,l1,l8,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:D= *_i32(a,uint32(l2)+4)
if D!=0{goto e
}
f=0
Fn32051(m,l8,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=f
f:m.G0=b+16
return g
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn32972(m,e,l1,l2,J,l6,l7,l8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if l5==0{goto b
}
p= *_i32(a,uint32(l0)+8)
q=int32(*_u8(a,uint32(p)+120))
if q!=0{goto b
}
r= *_i32(a,uint32(l2)+4)
if r!=0{goto b
}
*_i32(a,uint32(b)+12)=0
c=Fn32777(m,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+12)
if t<=0{goto g
}
if c==0{goto b
}
h:x= *_i32(a,uint32(c))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+80)
m.T0[v].(func(*base.Module,int32,int32,int32,int32))(m,c,l1,l8,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
e: *_i32(a,uint32(b)+8)=0
K=Fn32048(m,l8,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+44)
L=m.T0[G].(func(*base.Module,int32,float64,float64)float64)(m,l0,K,l3)
a=m.M
Fn32050(m,l8,L)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=1
goto f
}
func Fn33039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,l,b,n,o,c,p,q,r,s,e,t,u int32
var v,f,w,x,d,y,g,z int32
h=m.G0
i=m.G4
if h-i<65536{base.Wasm_trap_unreachable()
for{}
}else{j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+24)
b=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
*_i32(a,uint32(l1))=b
if b<0{g=192
}else{o= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(o))
p= *_i32(a,uint32(c)+8)
if uint32(b)<=55295{q= *_i32(a,uint32(c))
r=int32(*_u16(a,uint32(q+int32(uint32(b)>>4)&268435454)))
d=b&31+r<<2
}else{if uint32(b)<=65535{s= *_i32(a,uint32(c))
if uint32(b)<56320{e=640
}else{e=0
}
t=int32(*_u16(a,uint32(s+e+int32(uint32(b)>>4)&268435454)))
d=b&31+t<<2
}else{if 1114111<uint32(b){d=128
}else{u= *_i32(a,uint32(c)+32)
if u<=b{v= *_i32(a,uint32(c)+36)
d=v
}else{f= *_i32(a,uint32(c))
w=int32(*_u16(a,uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[214])))
x=int32(*_u16(a,uint32(f+int32(uint32(b)>>4)&126+w<<1)))
d=b&31+x<<2
}
}
}
}
y= *_i32(a,uint32(p+d<<2))
g=y
}
z=m.G0
m.G0=z+32
return g
}
}
func Fn33222(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,G,H,c,b,I,f,J,s,K,L,N,O,P,Q,g int32
var R,t,S,T,U,u,V,W,X,v,Y,Z,h,aa,ab,e int32
var ac,ad,ae,af,ag,ah,w,l,ai,aj,i,ak,x,n,o,al int32
var am,an,d,y,z,ao,ap,A,aq,ar,j,B,C,as,at,D int32
var au,E,k,av,F,aw,p,q int32
r=0
G= *_i32(a,uint32(l2))
if r<G{q=r
goto d
}
if l1&256!=0{goto h
}
ak= *_i32(a,uint32(l0)+376)
x=ak+60
n=int32(uint32(l1)>>13)
o=0
if n<o{d=o
goto e
}
al= *_i32(a,uint32(x)+4)
if al<=n{d=o
goto e
}
am= *_i32(a,uint32(x)+12)
an= *_i32(a,uint32(am+n<<2))
d=an
e:if d==0{goto i
}
y= *_i32(a,uint32(l0)+376)
z= *_i32(a,uint32(d)+76)
if z!=1{goto j
}
k:A=Fn33223(m,y,d,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
*_i32(a,uint32(d)+76)=A
ar= *_i32(a,uint32(l2))
if ar==15{goto l
}
E=A
m:k= *_i32(a,uint32(l0)+376)
av= *_i32(a,uint32(k)+300)
*_i32(a,uint32(d)+80)=av
F=int32(*_u16(a,uint32(k)+240))
if F&17!=0{p=0
goto g
}
if F&2!=0{p=k+242
goto g
}
aw= *_i32(a,uint32(k)+252)
p=aw
g: *_i32(a,uint32(l0)+392)=p
q=E
d:return q
h:H= *_i32(a,uint32(l0)+376)
c= *_i32(a,uint32(H)+16)
b=int32(uint32(l1)>>13)
I= *_i32(a,uint32(c)+4)
if I!=0{goto n
}
t= *_i32(a,uint32(c)+8)
if t!=0{goto o
}
if 1114112<=uint32(b){goto p
}
e= *_i32(a,uint32(c)+52)
ac= *_i32(a,uint32(e)+uint32(_consts[215]))
if ac<=b{goto q
}
ag= *_i32(a,uint32(e)+uint32(_consts[216]))
if b&2096128==55296{goto r
}
ah= *_i32(a,uint32(e+int32(uint32(b)>>9)&8388604))
w=ah+int32(uint32(b)>>5)&63
s:l=2
ai= *_i32(a,uint32(e+w<<(uint(l)%32)+2176))
aj= *_i32(a,uint32(ag+ai<<(uint(l)%32)+b&31<<(uint(l)%32)))
i=aj
a:return i
n:f= *_i32(a,uint32(c))
if uint32(b)<=55295{goto t
}
if uint32(b)<=65535{goto u
}
if 1114112<=uint32(b){goto v
}
N= *_i32(a,uint32(c)+32)
if N<=b{goto w
}
P=int32(*_u16(a,uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[214])))
Q=int32(*_u16(a,uint32(f+int32(uint32(b)>>4)&126+P<<1)))
g=b&31+Q<<2
b:R=int32(*_u16(a,uint32(f+g<<1)))
i=R
goto a
t:J=int32(*_u16(a,uint32(f+int32(uint32(b)>>4)&268435454)))
g=b&31+J<<2
goto b
u:if uint32(b)<56320{goto x
}
s=0
y:K=int32(*_u16(a,uint32(f+s+int32(uint32(b)>>4)&268435454)))
g=b&31+K<<2
goto b
x:s=640
goto y
v:L= *_i32(a,uint32(c)+12)
g=L+128
goto b
w:O= *_i32(a,uint32(c)+36)
g=O
goto b
o:if uint32(b)<=55295{goto z
}
if uint32(b)<=65535{goto A
}
if 1114111<uint32(b){h=128
goto c
}
W= *_i32(a,uint32(c)+32)
if W<=b{goto B
}
v= *_i32(a,uint32(c))
Y=int32(*_u16(a,uint32(v+int32(uint32(b)>>10)&4194302)+uint32(_consts[214])))
Z=int32(*_u16(a,uint32(v+int32(uint32(b)>>4)&126+Y<<1)))
h=b&31+Z<<2
c:aa= *_i32(a,uint32(t+h<<2))
i=aa
goto a
z:S= *_i32(a,uint32(c))
T=int32(*_u16(a,uint32(S+int32(uint32(b)>>4)&268435454)))
h=b&31+T<<2
goto c
A:U= *_i32(a,uint32(c))
if uint32(b)<56320{goto C
}
u=0
D:V=int32(*_u16(a,uint32(U+u+int32(uint32(b)>>4)&268435454)))
h=b&31+V<<2
goto c
C:u=640
goto D
B:X= *_i32(a,uint32(c)+36)
h=X
goto c
p:ab= *_i32(a,uint32(c)+28)
i=ab
goto a
q:ad= *_i32(a,uint32(e)+uint32(_consts[216]))
ae= *_i32(a,uint32(e)+uint32(_consts[217]))
af= *_i32(a,uint32(ad+ae<<2-16))
i=af
goto a
r:w=int32(uint32(b)>>5)+320
goto s
i: *_i32(a,uint32(l2))=5
return 0
j:ao= *_i32(a,uint32(d)+80)
ap= *_i32(a,uint32(y)+300)
if ao==ap{q=z
goto d
}
goto k
f:return 0
l: *_i32(a,uint32(l2))=0
j= *_i32(a,uint32(l0)+376)
B=int32(*_u16(a,uint32(j)+240))
if B&1!=0{goto E
}
C=B&30
F: *_u16(a,uint32(j)+240)=uint16(C)
as= *_i32(a,uint32(j)+300)
*_i32(a,uint32(j)+300)=as+1
at= *_i32(a,uint32(l0)+376)
D=Fn33223(m,at,d,l2)
a=m.M
au=m.ExcPending
if au!=0{goto f
}
*_i32(a,uint32(d)+76)=D
E=D
goto m
E:C=2
goto F
}
func Fn33258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var h,l,c,b,n,o,p,q,d,r,i,s,t,u,v,w int32
var x,y,z,A,e int32
var j,B,f,k,C,g int64
h=0
l= *_i32(a,uint32(l4))
if h<l{e=h
goto a
}
c=l0+472
b= *_i32(a,uint32(l0)+476)
if-1<=b{goto g
}
h:o=Fn35909(m,c,b+1,l4)
a=m.M
p=m.ExcPending
if p!=0{goto i
}
if o==0{goto j
}
q= *_i32(a,uint32(l0)+476)
d=q
k: *_i32(a,uint32(l0)+476)=d+1
r= *_i32(a,uint32(l0)+488)
*_i64(a,uint32(r+d<<3))=base.I64_extend_i32_s(l2<<8)|(l3|base.I64_extend_i32_s(l1)<<28)
j:i=0
s= *_i32(a,uint32(l4))
if i<s{e=i
goto a
}
j=0
if l1<0{f=j
goto b
}
t= *_i32(a,uint32(l0)+476)
if t<=l1{f=j
goto b
}
u= *_i32(a,uint32(l0)+488)
B= *_i64(a,uint32(u+l1<<3))
f=B& -268435201
b:if l1<0{goto c
}
v= *_i32(a,uint32(c)+4)
if v<=l1{goto c
}
w= *_i32(a,uint32(c)+16)
*_i64(a,uint32(w+l1<<3))=f|base.I64_extend_i32_s(b<<8)
c:if l2!=0{goto l
}
d:e=b
a:return e
g:n= *_i32(a,uint32(l0)+480)
if b<n{d=b
goto k
}
goto h
i:return 0
l:k=0
if l2<0{g=k
goto e
}
x= *_i32(a,uint32(l0)+476)
if x<=l2{g=k
goto e
}
y= *_i32(a,uint32(l0)+488)
C= *_i64(a,uint32(y+l2<<3))
g=C& -281474708275201
e:if l2<0{goto f
}
z= *_i32(a,uint32(c)+4)
if z<=l2{goto f
}
A= *_i32(a,uint32(c)+16)
*_i64(a,uint32(A+l2<<3))=g|base.I64_extend_i32_s(b)<<28
f:goto d
goto d
}
func Fn33589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,b,p,q,r,J,h,K,s,e,f,t,L,i,g,j int32
var u,v,w,c,N,x,O,k,l,y,z,n,A,o,B,C int32
var D,E,F,d,P,Q,R,S,T,U,G,H,V,W,X,Y int32
var Z,aa,ab,ac int32
_,_=P,ab
I=m.G0
b=I-32
m.G0=b
p=int32(*_u16(a,uint32(l1)+4))
if p&1!=0{goto d
}
q=p&30
e: *_u16(a,uint32(l1)+4)=uint16(q)
r=0
*_u8(a,uint32(l2))=uint8(r)
J= *_i32(a,uint32(l3))
if r<J{goto a
}
h=0
K= *_i32(a,uint32(l0)+8)
s=int32(*_i16(a,uint32(l0)+4))
if s<h{goto f
}
e=s>>5
g:f=11
t=int32(*_u16(a,uint32(l0)+4))
if t&1!=0{d=255
goto b
}
L= *_i32(a,uint32(l0)+8)
i=base.I32_extend16_s(t)
if i<0{goto h
}
g=i>>5
i:if h<g{goto j
}
j=g
k:u=g-j
if e<u{goto l
}
v=u
m:w=0
if w<=e{goto n
}
c=w
o:N= *_i32(a,uint32(l0)+16)
x=25885264
O=base.B2i32(c<f)
k=base.B2i32(f<c)-O
if c<f{goto p
}
l=f
q:if l<=0{d=k
goto b
}
if i&2!=0{goto r
}
y=N
s:z=j<<1+y
if z==x{d=k
goto b
}
n=z
A=l+1
o=x
t:B=int32(*_u16(a,uint32(n)))
C=int32(*_u16(a,uint32(o)))
if B==C{goto u
}
d=int32(uint32(B-C)>>15)|1
b: *_i32(a,uint32(b)+12)=25885264
if base.I32_extend8_s(d)==0{goto v
}
Fn34196(m,l0,l1,l3)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
T= *_i32(a,uint32(l3))
if T<=0{goto w
}
*_i32(a,uint32(l3))=0
G=int32(*_u16(a,uint32(l1)+4))
if G&1!=0{goto x
}
H=G&30
y: *_u16(a,uint32(l1)+4)=uint16(H)
V= *_i32(a,uint32(l3))
if 0<V{goto a
}
W=Fn33570(m,l0,b+28,b+24,b+20,b+16)
a=m.M
if W!=0{goto z
}
*_i32(a,uint32(l3))=1
a:m.G0=b+32
return l1
d:q=2
goto e
f:e=K
goto g
h:g=L
goto i
j:j=h
goto k
l:v=e
goto m
n:c=v
goto o
p:l=c
goto q
r:y=l0+6
goto s
u:D=2
E=1
F=A-E
if E<F{n=n+D
A=F
o=o+D
goto t
}
d=k
goto b
v:P=Fn35528(m,l1,l0)
a=m.M
Q=m.ExcPending
if Q==0{R=0
*_u8(a,uint32(l2))=uint8(R)
goto a
}
c:return 0
w:U=1
*_u8(a,uint32(l2))=uint8(U)
goto a
x:H=2
goto y
z:X= *_i32(a,uint32(b)+24)
Y= *_i32(a,uint32(b)+20)
Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(b)+28)
ab=Fn33571(m,X,Y,Z,int32(uint32(aa)>>31),l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
goto a
goto a
}
func Fn33601(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,P,c,q,Q,r,d,R,s,h,S,t,e,i,u,T int32
var j,v,w,x,k,y,f,U,z,A,g,B,V,W,C,D int32
var X,l,E,F,G,n,H,Y,I,J,Z,K,aa,ab,L,ac int32
var ad,o,N,ae,p,O int32
_,_,_=V,aa,ac
b=0
P=m.G0
c=P-16
m.G0=c
q=39
Q= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(l0)+4))
if r<b{goto e
}
d=r>>5
f:R= *_i32(a,uint32(l0)+16)
s=int32(*_u16(a,uint32(l0)+4))
if s&2!=0{goto g
}
h=R
h:S= *_i32(a,uint32(l0)+8)
t=base.I32_extend16_s(s)
if t<0{goto i
}
e=t>>5
j:if b<e{goto k
}
i=e
l:u=0
T=m.G0
j=T-16
m.G0=j
*_u16(a,uint32(j)+14)=uint16(q)
v=e-i
if d<v{goto m
}
w=v
n:x=0
if x<=d{goto o
}
k=x
p:if k<=0{g=u
goto a
}
y=k<<1
f=h+i<<1
q:U=int32(*_u16(a,uint32(f)))
if q==U{goto r
}
z=2
A=y-z
if A!=0{y=A
f=f+z
goto q
}
g=u
a:m.G0=j+16
if g!=0{goto s
}
B= -1
t:if B<0{goto u
}
C=int32(*_u16(a,uint32(l1)+4))
if C&1!=0{goto v
}
D=C&30
w: *_u16(a,uint32(l1)+4)=uint16(D)
X= *_i32(a,uint32(l0)+8)
l=int32(*_i16(a,uint32(l0)+4))
if l<0{goto x
}
E=l>>5
y:if E<=0{goto b
}
F=l
G=b
n=b
H=b
z:Y= *_i32(a,uint32(l0)+16)
if F&2!=0{goto A
}
I=Y
B:J=int32(*_u16(a,uint32(I+n)))
if J==39{goto C
}
*_u16(a,uint32(c)+14)=uint16(J)
L=0
ac=Fn35502(m,l1,c+14,L,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
o=L
d:N=H+1
ae= *_i32(a,uint32(l0)+8)
p=int32(*_i16(a,uint32(l0)+4))
if p<0{goto D
}
O=p>>5
E:if N<O{F=p
G=o
n=n+2
H=N
goto z
}
b:m.G0=c+16
return
e:d=Q
goto f
g:h=l0+6
goto h
i:e=S
goto j
k:i=b
goto l
m:w=d
goto n
o:k=w
goto p
r:g=f
goto a
s:B=(g-h)>>1
goto t
u:V=Fn35515(m,l1,l0,0)
a=m.M
W=m.ExcPending
if W==0{goto b
}
c:return
v:D=2
goto w
x:E=X
goto y
A:I=l0+6
goto B
C:if G==0{o=1
goto d
}
Z=39
*_u16(a,uint32(c)+12)=uint16(Z)
K=0
aa=Fn35502(m,l1,c+12,K,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
o=K
goto d
D:O=ae
goto E
}
func Fn33610(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 int32,l6 int32){a:=m.M
var r,b,s,t,u,v,k,w,h,x,y,z,e,c,A,i int32
var B,f,l,n,C,D,E,F,G,H,I,d,J,j,K,g int32
var o,p,L,N,O,P,Q,R,S,T,q int32
_,_,_,_=E,G,O,Q
r=m.G0
b=r-96
m.G0=b
s= *_i32(a,uint32(l0)+116)
if s==0{goto c
}
*_i32(a,uint32(b)+92)=0
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u)+40)
k=m.T0[v].(func(*base.Module,int32,float64,int32)int32)(m,l1,l4,b+92)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=Fn34197(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h!=0{goto d
}
e:Fn35503(m,l5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+96
return
c:Fn35503(m,l5)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
f:e= *_i32(a,uint32(l0)+116)
if k!=0{goto g
}
*_i32(a,uint32(b)+20)=h
d=b+28
J=8
*_u16(a,uint32(d)+4)=uint16(J)
*_i32(a,uint32(d))=26254004
j= *_i32(a,uint32(b+20))
if j==0{goto h
}
g=Fn35766(m,j)
a=m.M
o=int32(*_u16(a,uint32(d)+4))
if g<=1023{goto i
}
*_i32(a,uint32(d)+8)=g
p=o| -32
j: *_i32(a,uint32(d)+16)=j
*_u16(a,uint32(d)+4)=uint16(p)
*_i32(a,uint32(d)+12)=g+1
k:L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L)+48)
O=m.T0[N].(func(*base.Module,int32,int32,int32,float64,int32)int32)(m,e,d,l2,l4,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=S
l:if l6==0{goto b
}
T=int32(*_u16(a,uint32(l5)+4))
if uint32(T)<32{goto b
}
if k!=0{goto m
}
q=1
n: *_i32(a,uint32(l6))=q
goto b
d:y= *_i32(a,uint32(b)+92)
if y<=0{goto f
}
goto e
g: *_i32(a,uint32(b)+24)=h
c=b+28
A=8
*_u16(a,uint32(c)+4)=uint16(A)
*_i32(a,uint32(c))=26254004
i= *_i32(a,uint32(b+24))
if i==0{goto o
}
f=Fn35766(m,i)
a=m.M
l=int32(*_u16(a,uint32(c)+4))
if f<=1023{goto p
}
*_i32(a,uint32(c)+8)=f
n=l| -32
q: *_i32(a,uint32(c)+16)=i
*_u16(a,uint32(c)+4)=uint16(n)
*_i32(a,uint32(c)+12)=f+1
r:C= *_i32(a,uint32(e))
D= *_i32(a,uint32(C)+48)
E=m.T0[D].(func(*base.Module,int32,int32,int32,float64,int32)int32)(m,e,c,l3,l4,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35521(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=I
goto l
o:B=2
*_u16(a,uint32(c)+4)=uint16(B)
goto r
p:n=l&31|f<<5
goto q
h:K=2
*_u16(a,uint32(d)+4)=uint16(K)
goto k
i:p=o&31|g<<5
goto j
m:q=2
goto n
}
func Fn34550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,d,E,F,G,b,H,r,s,c,g,I,t,e,J,f int32
var h,K,k,l,u,i,v,L,n,w,N,O,o,p,x,j int32
var P,y,z,Q,R,A,B,C,S,T,D,U int32
if l1!=l2{goto d
}
e:return 1
d:q=l2-l1
d=q>>1
E= *_i32(a,uint32(l0)+20)
if d<=E{goto f
}
G= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+8)
s=H-r
c=s>>1
if c< -1{goto a
}
g=int32(*_u16(a,uint32(b)+4))
if g&16==0{goto a
}
I= *_i32(a,uint32(b)+12)
t=g&2
if t!=0{goto g
}
e=I
h:if c== -1{goto i
}
if c<e{goto j
}
u=e
k:i=u
l:if i<=1023{goto m
}
*_i32(a,uint32(b)+8)=i
v=g| -32
n:L=v&65519
*_u16(a,uint32(b)+4)=uint16(L)
a:n= *_i32(a,uint32(l0)+4)
w=d+c
N= *_i32(a,uint32(n)+12)
O=int32(*_u16(a,uint32(n)+4))
if O&2!=0{goto o
}
o=N<<1
p:if o<w{goto q
}
p=o
r:if p<=256{goto s
}
x=p
t:j=Fn35525(m,n,x)
a=m.M
P=m.ExcPending
if P!=0{goto u
}
*_i32(a,uint32(l0)+8)=j
if j==0{goto v
}
y=j+s
*_i32(a,uint32(l0)+16)=y
*_i32(a,uint32(l0)+12)=j+(G-r)
z= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(z)+12)
R=int32(*_u16(a,uint32(z)+4))
if R&2!=0{goto w
}
A=Q
x: *_i32(a,uint32(l0)+20)=A-c
B=y
y:if d<=0{goto b
}
C=d<<1
if C==0{goto b
}
base.MemoryCopy(m,B,l1,C)
b:S=0
*_u8(a,uint32(l0)+24)=uint8(S)
T= *_i32(a,uint32(l0)+16)
D=T+q
*_i32(a,uint32(l0)+16)=D
U= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=U-d
*_i32(a,uint32(l0)+12)=D
goto e
f:F= *_i32(a,uint32(l0)+16)
B=F
goto y
g:e=29
goto h
i:J= *_i32(a,uint32(b)+16)
if t!=0{goto z
}
f=J
A:if e<=0{l=f
goto c
}
h=f
B:K=int32(*_u16(a,uint32(h)))
if K==0{l=h
goto c
}
k=h+2
if uint32(k)<uint32(f+e<<1){h=k
goto B
}
l=k
c:i=(l-f)>>1
goto l
z:f=b+6
goto A
j:u=c
goto k
m:v=g&31|i<<5
goto n
o:o=58
goto p
q:p=w
goto r
s:x=256
goto t
u:return 0
v: *_i32(a,uint32(l3))=7
return 0
w:A=29
goto x
}
func Fn34762(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,o,p,q,r,f,g,s,t,b,u,v,h,i,w int32
var x,y,z,A,B,C,D,E,F,G,j,c,k,l,H,I int32
var J,d,K int32
e=0
n=m.G0
o=m.G4
if n-o<65536{goto g
}
p=m.G0
m.G0=p-32
if l1==0{goto c
}
q= *_i32(a,uint32(l2))
if 0<q{goto c
}
Fn35368(m,28250416)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(l0)+76)
if f==0{goto h
}
h=f
i:i=0
Fn35882(m,h,l1,i,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l2))
if x<=0{goto j
}
d:B= *(*int32)(unsafe.Add(a,_consts[218]))
Fn37808(m,B)
a=m.M
C= *_i32(a,uint32(l2))
if 0<C{d=i
goto e
}
c=l0
k=l1
l=16
k:H= *_i32(a,uint32(c))
I= *_i32(a,uint32(H+l))
m.T0[I].(func(*base.Module,int32))(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=k
e:K=m.G0
m.G0=K+32
return d
g:base.Wasm_trap_unreachable()
for{}
f:c=l1
k=j
l=4
goto k
c:if l1==0{d=e
goto e
}
j=e
goto f
a:return 0
b:G= *(*int32)(unsafe.Add(a,_consts[218]))
Fn37808(m,G)
a=m.M
j=0
goto f
l:D= *_i32(a,uint32(b))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:g=Fn34278(m,24)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g==0{goto m
}
b=Fn35873(m,g,20621,0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l2))
if 0<v{goto l
}
*_i32(a,uint32(l0)+76)=b
h=b
goto i
m:t= *_i32(a,uint32(l2))
if 0<t{goto b
}
*_i32(a,uint32(l2))=7
goto b
j:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+72)
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
goto d
}
func Fn35613(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,a int32
if l1<178{goto b
}
b=1
if uint32(l1)<180{a=b
goto a
}
if uint32(l1)<185{goto b
}
if l1==185{a=b
goto a
}
if uint32(l1)<8304{goto b
}
if l1==8304{a=b
goto a
}
if uint32(l1)<8308{goto b
}
if uint32(l1)<8319{a=b
goto a
}
if l1==8319{goto b
}
if uint32(l1)<8335{a=b
goto a
}
if uint32(l1)<8706{goto b
}
if l1<=120596{goto c
}
if l1<=120686{goto d
}
if l1<=120744{goto e
}
if l1==120745{a=b
goto a
}
if l1==120771{a=b
goto a
}
b:a=0
a:return a
c:if l1<=120512{goto f
}
if l1==120513{a=b
goto a
}
if l1==120539{a=b
goto a
}
if l1!=120571{goto b
}
a=b
goto a
f:c=l1-8706
if 28<uint32(c){goto b
}
if int32(1)<<(uint(c)%32)&268435489==0{goto b
}
a=b
goto a
d:if l1==120597{a=b
goto a
}
if l1==120629{a=b
goto a
}
if l1!=120655{goto b
}
a=b
goto a
e:if l1==120687{a=b
goto a
}
if l1!=120713{goto b
}
a=b
goto a
}
func Fn35653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,Z,h,aa,ab,i,n,y,ac,l,j,o,ad,z,ae,af int32
var ag,A,ah,p,B,ai,C,f,D,aj,E,ak,al,am,an,ao int32
var ap,aq,b,g,e,k,F,G,q,H,r,I,s,ar,J,as int32
var at,K,L,N,O,t,au,av,P,Q,u,R,aw,S,T,U int32
var V,W,v,ax,X,Y,ay,d,w,az,aA,aB,aC,aD,aE,c int32
x=0
Z=m.G0
h=Z-16
m.G0=h
*_i32(a,uint32(h)+12)=x
if l3==x{c=l2
goto a
}
aa= *_i32(a,uint32(l3))
if 0<aa{c=l2
goto a
}
if l0==0{goto g
}
if l1<0{goto e
}
ab= *_i32(a,uint32(l0)+108)
if ab<=l1{goto e
}
i= *_i32(a,uint32(l0)+88)
n=int32(uint32(i)>>28)
if 14<uint32(n){c=l2
goto a
}
y=int32(1)<<(uint(n)%32)
if y&16579==0{goto h
}
ao=Fn35642(m,l2,l0,l3)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
c=ao
a:m.G0=h+16
return c
g: *_i32(a,uint32(l3))=1
c=l2
goto a
e: *_i32(a,uint32(l3))=2
c=l2
goto a
i:aq= *_i32(a,uint32(l0)+4)
b=aq+20
g=h+12
e= -1
if l1<0{d=e
goto b
}
k=i&268435455
switch int32(uint32(i)>>28)-2{case 0:goto j
default:d=e
case 2:goto k
case 3:goto l
}
b:w=d
f:az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(h)+12)
aB= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(l0)+16)
aD=Fn35655(m,az,w,aA,l1,aB,aC,0,l2,l3)
a=m.M
aE=m.ExcPending
if aE!=0{goto d
}
c=aD
goto a
h:if y&52!=0{goto i
}
if int32(1)<<(uint(n)%32)&768==0{c=l2
goto a
}
ac= *_i32(a,uint32(l0)+4)
l=ac+20
j= -1
if l1<0{f=j
goto c
}
o=i&268435455
switch int32(uint32(i)>>28)-8{case 0:goto m
case 1:goto n
default:f=j
}
c:D=f
o:aj= *_i32(a,uint32(l0)+4)
E=0
ak= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(l0)+16)
am=Fn35655(m,aj,D,E,l1,ak,al,E,l2,l3)
a=m.M
an=m.ExcPending
if an!=0{goto d
}
c=am
goto a
n:ag= *_i32(a,uint32(l)+8)
A=ag+o<<1
ah=int32(*_u16(a,uint32(A)))
if uint32(ah)<=uint32(l1){f=j
goto c
}
p=int32(*_u16(a,uint32(A+l1<<1)+2))
B= *_i32(a,uint32(l)+32)
if B<=p{goto p
}
C=p
q:f=C|1610612736
goto c
m:if o==0{f=j
goto c
}
ad= *_i32(a,uint32(l)+4)
z=ad+o<<2
ae= *_i32(a,uint32(z))
if ae<=l1{f=j
goto c
}
af= *_i32(a,uint32(z+l1<<2)+4)
D=af
goto o
p:ai= *_i32(a,uint32(l)+28)
C=ai+(p-B)
goto q
d:return 0
k:if k==0{d=e
goto b
}
T= *_i32(a,uint32(b)+4)
U=T+k<<2
V= *_i32(a,uint32(U))
if V<=l1{d=e
goto b
}
W=U+4
if g!=0{goto r
}
s:Y=2
ay= *_i32(a,uint32(W+V<<(uint(Y)%32)+l1<<(uint(Y)%32)))
d=ay
goto b
l:at= *_i32(a,uint32(b)+8)
K=at+k<<1
L=int32(*_u16(a,uint32(K)))
if uint32(L)<=uint32(l1){d=e
goto b
}
N=K+2
if g!=0{goto t
}
u:Q=1
u=int32(*_u16(a,uint32(N+l1<<(uint(Q)%32)+L<<(uint(Q)%32))))
R= *_i32(a,uint32(b)+32)
if R<=u{goto v
}
S=u
w:w=S|1610612736
goto f
j:if k==0{d=e
goto b
}
F= *_i32(a,uint32(b)+4)
G=F+k<<2
q=int32(*_u16(a,uint32(G)))
if uint32(q)<=uint32(l1){d=e
goto b
}
H=G+2
r=1
if g!=0{goto x
}
y:as= *_i32(a,uint32(H+q<<(uint(r)%32)+(q^-1)&r<<(uint(r)%32)+l1<<2))
w=as
goto f
x:I= *_i32(a,uint32(b)+20)
s=int32(*_u16(a,uint32(H+l1<<1)))
if s<I{goto z
}
ar= *_i32(a,uint32(b)+12)
J=ar+s-I
A: *_i32(a,uint32(g))=J
goto y
z:J=s+F
goto A
t:O= *_i32(a,uint32(b)+20)
t=int32(*_u16(a,uint32(N+l1<<1)))
if t<O{goto B
}
av= *_i32(a,uint32(b)+12)
P=av+t-O
C: *_i32(a,uint32(g))=P
goto u
B:au= *_i32(a,uint32(b)+4)
P=au+t
goto C
v:aw= *_i32(a,uint32(b)+28)
S=aw+(u-R)
goto w
r:v= *_i32(a,uint32(W+l1<<2))
if 0<=v{goto D
}
ax= *_i32(a,uint32(b)+12)
X=ax+v&2147483647
E: *_i32(a,uint32(g))=X
goto s
D:X=v+T
goto E
}
func Fn35772(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var g,o,c,h,i,d,e,j,k,p,f,l,n,a int32
if l2<=0{goto b
}
g=int32(*(*uint16)(unsafe.Add(b,uint32(l0))))
o=int32(*(*uint16)(unsafe.Add(b,uint32(l1))))
c=g-o
if g==0{a=c
goto a
}
if c!=0{a=c
goto a
}
h=l2-1
if h==0{goto c
}
i=2
d=l0+i
e=l1+i
j=h
d:k=int32(*(*uint16)(unsafe.Add(b,uint32(d))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(e))))
f=k-p
if k==0{a=f
goto a
}
if f!=0{a=f
goto a
}
l=2
n=j-1
if n!=0{d=d+l
e=e+l
j=n
goto d
}
return 0
b:return 0
a:return a
c:return 0
}
func Fn35803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,b,l,n,g,c,o,p,h,q,f,r,i,d int32
var e int64
j= *_i32(a,uint32(l2))
if 0<j{goto a
}
k=int32(*_u8(a,uint32(l1)+4))
if k&1==0{goto a
}
b=Fn35800(m,l0,0,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l2))
if n<=0{goto d
}
e: *_i32(a,uint32(l2))=1
return l0
a:c=Fn35800(m,l0,0,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l2))
if p<=0{goto f
}
g:return c
b:return 0
d:g=26275188
*_i32(a,uint32(b)+60)=g
*_i32(a,uint32(b)+52)=26275192
e=0
*_i64(a,uint32(b)+80)=e
*_i32(a,uint32(b)+8)=4
*_i32(a,uint32(b)+48)=g
*_i64(a,uint32(b)+28)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+36)=e
*_i32(a,uint32(b)+44)=0
goto e
f: *_i32(a,uint32(c)+60)=l1
*_i32(a,uint32(c)+52)=26275124
*_i32(a,uint32(c)+8)=4
h=int32(*_u16(a,uint32(l1)+4))
if h&17!=0{f=0
goto c
}
if h&2!=0{f=l1+6
goto c
}
q= *_i32(a,uint32(l1)+16)
f=q
c: *_i32(a,uint32(c)+48)=f
r= *_i32(a,uint32(l1)+8)
i=int32(*_i16(a,uint32(l1)+4))
*_i64(a,uint32(c)+32)=0
if i<0{goto h
}
d=i>>5
i: *_i32(a,uint32(c)+44)=d
*_i32(a,uint32(c)+28)=d
*_i64(a,uint32(c)+16)=base.I64_extend_i32_s(d)
goto g
h:d=r
goto i
}
func Fn36196(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ah,ai,aj,b,f,o,j,ak,al,am,an,c,g,p,k,ao int32
var q,r,s,ap,aq,t,ar,u,v,as,at,w,x,y,z,au int32
var A,B,C,av,aw,D,ax,E,ay,az,aA,d,h,F,l,aB int32
var G,H,I,aC,aD,J,aE,K,L,aF,aG,N,O,P,Q,aH int32
var R,aI,aJ,S,T,U,aK,aL,aM,e,i,V,n,aN,W,X int32
var Y,aO,aP,Z,aQ,aa,ab,aR,aS,ac,ad,ae,af,aT,ag,aU int32
ah=m.G0
ai=m.G4
if ah-ai<65536{goto i
}
aj=m.G0
m.G0=aj-32
b=l0
f=l1
e:o= *_i32(a,uint32(b))
if o!=5{goto j
}
E= *_i32(a,uint32(b)+12)
if E!=0{goto k
}
l:R= *_i32(a,uint32(b)+16)
if R!=3{goto m
}
U= *_i32(a,uint32(b)+20)
if U!=0{goto n
}
o:ag= *_i32(a,uint32(b)+24)
if ag!=0{b=ag
goto e
}
a:aU=m.G0
m.G0=aU+32
return
i:base.Wasm_trap_unreachable()
for{}
j:switch o-4{case 0:default:goto a
case 2:goto p
case 3,4:goto q
}
aw= *_i32(a,uint32(b)+28)
if aw!=0{goto r
}
D=f
s:ax= *_i32(a,uint32(b)+12)
b=ax
f=D
goto e
p:B= *_i32(a,uint32(b)+16)
if 15<B{goto a
}
switch B-1{case 0,3:goto t
default:C=f
}
u:av= *_i32(a,uint32(b)+12)
b=av
f=C
goto e
q:j=b
v:ak= *_i32(a,uint32(j)+12)
al=m.G0
am=m.G4
if al-am<65536{goto w
}
an=m.G0
m.G0=an-32
c=ak
g=f
f:p= *_i32(a,uint32(c))
if p!=5{goto x
}
u= *_i32(a,uint32(c)+12)
if u!=0{goto y
}
z:v= *_i32(a,uint32(c)+16)
if v!=3{goto A
}
y= *_i32(a,uint32(c)+20)
if y!=0{goto B
}
C:z= *_i32(a,uint32(c)+24)
if z!=0{c=z
goto f
}
b:au=m.G0
m.G0=au+32
A= *_i32(a,uint32(j)+16)
if A!=0{j=A
goto v
}
goto a
w:base.Wasm_trap_unreachable()
for{}
x:switch p-4{case 0:default:goto b
case 2:goto D
case 3,4:goto E
}
aq= *_i32(a,uint32(c)+28)
if aq!=0{goto F
}
t=g
G:ar= *_i32(a,uint32(c)+12)
c=ar
g=t
goto f
D:r= *_i32(a,uint32(c)+16)
if 15<r{goto b
}
switch r-1{case 0,3:goto H
default:s=g
}
I:ap= *_i32(a,uint32(c)+12)
c=ap
g=s
goto f
E:k=c
J:ao= *_i32(a,uint32(k)+12)
Fn36196(m,ao,g,l2)
a=m.M
q= *_i32(a,uint32(k)+16)
if q!=0{k=q
goto J
}
goto b
H:s=0
goto I
F:t=c
goto G
y:Fn36196(m,u,g,l2)
a=m.M
goto z
A:if v!=0{goto b
}
if g==0{goto b
}
as= *_i32(a,uint32(c)+4)
if as&65536==0{goto b
}
at= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(l2)+128)
if w!=0{goto K
}
x=l2- -64
L: *_i32(a,uint32(at<<3+x)+4)=g
goto b
K:x=w
goto L
B:Fn36196(m,y,g,l2)
a=m.M
goto C
t:C=0
goto u
r:D=b
goto s
k:ay=m.G0
az=m.G4
if ay-az<65536{goto M
}
aA=m.G0
m.G0=aA-32
d=E
h=f
g:F= *_i32(a,uint32(d))
if F!=5{goto N
}
K= *_i32(a,uint32(d)+12)
if K!=0{goto O
}
P:L= *_i32(a,uint32(d)+16)
if L!=3{goto Q
}
P= *_i32(a,uint32(d)+20)
if P!=0{goto R
}
S:Q= *_i32(a,uint32(d)+24)
if Q!=0{d=Q
goto g
}
c:aH=m.G0
m.G0=aH+32
goto l
M:base.Wasm_trap_unreachable()
for{}
N:switch F-4{case 0:default:goto c
case 2:goto T
case 3,4:goto U
}
aD= *_i32(a,uint32(d)+28)
if aD!=0{goto V
}
J=h
W:aE= *_i32(a,uint32(d)+12)
d=aE
h=J
goto g
T:H= *_i32(a,uint32(d)+16)
if 15<H{goto c
}
switch H-1{case 0,3:goto X
default:I=h
}
Y:aC= *_i32(a,uint32(d)+12)
d=aC
h=I
goto g
U:l=d
Z:aB= *_i32(a,uint32(l)+12)
Fn36196(m,aB,h,l2)
a=m.M
G= *_i32(a,uint32(l)+16)
if G!=0{l=G
goto Z
}
goto c
X:I=0
goto Y
V:J=d
goto W
O:Fn36196(m,K,h,l2)
a=m.M
goto P
Q:if L!=0{goto c
}
if h==0{goto c
}
aF= *_i32(a,uint32(d)+4)
if aF&65536==0{goto c
}
aG= *_i32(a,uint32(d)+20)
N= *_i32(a,uint32(l2)+128)
if N!=0{goto aa
}
O=l2- -64
ab: *_i32(a,uint32(aG<<3+O)+4)=h
goto c
aa:O=N
goto ab
R:Fn36196(m,P,h,l2)
a=m.M
goto S
m:if R!=0{goto a
}
if f==0{goto a
}
aI= *_i32(a,uint32(b)+4)
if aI&65536==0{goto a
}
aJ= *_i32(a,uint32(b)+20)
S= *_i32(a,uint32(l2)+128)
if S!=0{goto ac
}
T=l2- -64
ad: *_i32(a,uint32(aJ<<3+T)+4)=f
goto a
ac:T=S
goto ad
n:aK=m.G0
aL=m.G4
if aK-aL<65536{goto ae
}
aM=m.G0
m.G0=aM-32
e=U
i=f
h:V= *_i32(a,uint32(e))
if V!=5{goto af
}
aa= *_i32(a,uint32(e)+12)
if aa!=0{goto ag
}
ah:ab= *_i32(a,uint32(e)+16)
if ab!=3{goto ai
}
ae= *_i32(a,uint32(e)+20)
if ae!=0{goto aj
}
ak:af= *_i32(a,uint32(e)+24)
if af!=0{e=af
goto h
}
d:aT=m.G0
m.G0=aT+32
goto o
ae:base.Wasm_trap_unreachable()
for{}
af:switch V-4{case 0:default:goto d
case 2:goto al
case 3,4:goto am
}
aP= *_i32(a,uint32(e)+28)
if aP!=0{goto an
}
Z=i
ao:aQ= *_i32(a,uint32(e)+12)
e=aQ
i=Z
goto h
al:X= *_i32(a,uint32(e)+16)
if 15<X{goto d
}
switch X-1{case 0,3:goto ap
default:Y=i
}
aq:aO= *_i32(a,uint32(e)+12)
e=aO
i=Y
goto h
am:n=e
ar:aN= *_i32(a,uint32(n)+12)
Fn36196(m,aN,i,l2)
a=m.M
W= *_i32(a,uint32(n)+16)
if W!=0{n=W
goto ar
}
goto d
ap:Y=0
goto aq
an:Z=e
goto ao
ag:Fn36196(m,aa,i,l2)
a=m.M
goto ah
ai:if ab!=0{goto d
}
if i==0{goto d
}
aR= *_i32(a,uint32(e)+4)
if aR&65536==0{goto d
}
aS= *_i32(a,uint32(e)+20)
ac= *_i32(a,uint32(l2)+128)
if ac!=0{goto as
}
ad=l2- -64
at: *_i32(a,uint32(aS<<3+ad)+4)=i
goto d
as:ad=ac
goto at
aj:Fn36196(m,ae,i,l2)
a=m.M
goto ak
}
func Fn36215(m*base.Module,l0 int32)int32{a:=m.M
var ay,az,aA,b,j,o,aB,x,y,aC,aD,aE,aF,c,k,p int32
var aG,z,A,aH,P,B,Q,aI,aJ,R,aK,C,S,T,U,q int32
var V,W,aL,X,f,D,aM,aN,E,Y,aO,aP,Z,aQ,aR,aS int32
var aT,d,l,r,aU,F,G,aV,aa,H,ab,aW,aX,ac,aY,I int32
var ad,ae,af,s,ag,ah,aZ,ai,g,t,a0,a1,aj,a2,a3,a4 int32
var e,n,u,a5,J,K,a6,ak,L,al,a7,a8,am,a9,N,an int32
var ao,ap,v,aq,ar,ba,as,h,O,bb,bc,at,w,au,av,bd int32
var aw,i,ax,be,bf int32
ay=m.G0
az=m.G4
if ay-az<65536{goto m
}
aA=m.G0
m.G0=aA-32
b=l0
j= -2147483648
i:o=1
aB= *_i32(a,uint32(b))
switch aB-4{case 0:goto n
case 1:goto o
default:i=o
case 3,4:goto p
case 5:goto q
}
a:if i<j{goto r
}
ax=i
s:bf=m.G0
m.G0=bf+32
return ax
m:base.Wasm_trap_unreachable()
for{}
e:be= *_i32(a,uint32(b)+12)
b=be
goto i
o:Z= *_i32(a,uint32(b)+16)
if uint32(Z-1)<2{goto e
}
switch Z{case 0:goto t
default:i=o
goto a
case 3:goto u
}
n:aP= *_i32(a,uint32(b)+20)
if aP==0{i=o
goto a
}
goto e
q:aO=int32(*_u8(a,uint32(b)+4))
if aO&64==0{goto e
}
i=3
goto a
p:x=b
y=o
v:aC= *_i32(a,uint32(x)+12)
aD=m.G0
aE=m.G4
if aD-aE<65536{goto w
}
aF=m.G0
m.G0=aF-32
c=aC
k= -2147483648
j:p=1
aG= *_i32(a,uint32(c))
switch aG-4{case 0:goto x
case 1:goto y
default:f=p
case 3,4:goto z
case 5:goto A
}
b:if f<k{goto B
}
D=f
C:aN=m.G0
m.G0=aN+32
if y<D{goto D
}
E=y
E:Y= *_i32(a,uint32(x)+16)
if Y!=0{x=Y
y=E
goto v
}
i=E
goto a
w:base.Wasm_trap_unreachable()
for{}
f:aM= *_i32(a,uint32(c)+12)
c=aM
goto j
y:R= *_i32(a,uint32(c)+16)
if uint32(R-1)<2{goto f
}
switch R{case 0:goto F
default:f=p
goto b
case 3:goto G
}
x:aJ= *_i32(a,uint32(c)+20)
if aJ==0{f=p
goto b
}
goto f
A:aI=int32(*_u8(a,uint32(c)+4))
if aI&64==0{goto f
}
f=3
goto b
z:z=c
A=p
H:aH= *_i32(a,uint32(z)+12)
P=Fn36215(m,aH)
a=m.M
if A<P{goto I
}
B=A
J:Q= *_i32(a,uint32(z)+16)
if Q!=0{z=Q
A=B
goto H
}
f=B
goto b
I:B=P
goto J
F:aL=int32(*_u8(a,uint32(c)+4))
if aL&64!=0{goto K
}
X=2
L:f=X
goto b
G:aK= *_i32(a,uint32(c)+12)
C=Fn36215(m,aK)
a=m.M
S= *_i32(a,uint32(c)+20)
if S!=0{goto M
}
q=C
N:V= *_i32(a,uint32(c)+24)
if V==0{f=q
goto b
}
if q<k{goto O
}
W=q
P:c=V
k=W
goto j
M:T=Fn36215(m,S)
a=m.M
if uint32(C)<uint32(T){goto Q
}
U=C
R:q=U
goto N
Q:U=T
goto R
O:W=k
goto P
K:X=3
goto L
B:D=k
goto C
D:E=D
goto E
t:bd=int32(*_u8(a,uint32(b)+4))
if bd&64!=0{goto S
}
aw=2
T:i=aw
goto a
u:aQ= *_i32(a,uint32(b)+12)
aR=m.G0
aS=m.G4
if aR-aS<65536{goto U
}
aT=m.G0
m.G0=aT-32
d=aQ
l= -2147483648
k:r=1
aU= *_i32(a,uint32(d))
switch aU-4{case 0:goto V
case 1:goto W
default:g=r
case 3,4:goto X
case 5:goto Y
}
c:if g<l{goto Z
}
t=g
aa:a1=m.G0
m.G0=a1+32
aj= *_i32(a,uint32(b)+20)
if aj!=0{goto ab
}
w=t
ac:au= *_i32(a,uint32(b)+24)
if au==0{i=w
goto a
}
if w<j{goto ad
}
av=w
ae:b=au
j=av
goto i
U:base.Wasm_trap_unreachable()
for{}
g:a0= *_i32(a,uint32(d)+12)
d=a0
goto k
W:ac= *_i32(a,uint32(d)+16)
if uint32(ac-1)<2{goto g
}
switch ac{case 0:goto af
default:g=r
goto c
case 3:goto ag
}
V:aX= *_i32(a,uint32(d)+20)
if aX==0{g=r
goto c
}
goto g
Y:aW=int32(*_u8(a,uint32(d)+4))
if aW&64==0{goto g
}
g=3
goto c
X:F=d
G=r
ah:aV= *_i32(a,uint32(F)+12)
aa=Fn36215(m,aV)
a=m.M
if G<aa{goto ai
}
H=G
aj:ab= *_i32(a,uint32(F)+16)
if ab!=0{F=ab
G=H
goto ah
}
g=H
goto c
ai:H=aa
goto aj
af:aZ=int32(*_u8(a,uint32(d)+4))
if aZ&64!=0{goto ak
}
ai=2
al:g=ai
goto c
ag:aY= *_i32(a,uint32(d)+12)
I=Fn36215(m,aY)
a=m.M
ad= *_i32(a,uint32(d)+20)
if ad!=0{goto am
}
s=I
an:ag= *_i32(a,uint32(d)+24)
if ag==0{g=s
goto c
}
if s<l{goto ao
}
ah=s
ap:d=ag
l=ah
goto k
am:ae=Fn36215(m,ad)
a=m.M
if uint32(I)<uint32(ae){goto aq
}
af=I
ar:s=af
goto an
aq:af=ae
goto ar
ao:ah=l
goto ap
ak:ai=3
goto al
Z:t=l
goto aa
ab:a2=m.G0
a3=m.G4
if a2-a3<65536{goto as
}
a4=m.G0
m.G0=a4-32
e=aj
n= -2147483648
l:u=1
a5= *_i32(a,uint32(e))
switch a5-4{case 0:goto at
case 1:goto au
default:h=u
case 3,4:goto av
case 5:goto aw
}
d:if h<n{goto ax
}
O=h
ay:bc=m.G0
m.G0=bc+32
if uint32(t)<uint32(O){goto az
}
at=t
aA:w=at
goto ac
as:base.Wasm_trap_unreachable()
for{}
h:bb= *_i32(a,uint32(e)+12)
e=bb
goto l
au:am= *_i32(a,uint32(e)+16)
if uint32(am-1)<2{goto h
}
switch am{case 0:goto aB
default:h=u
goto d
case 3:goto aC
}
at:a8= *_i32(a,uint32(e)+20)
if a8==0{h=u
goto d
}
goto h
aw:a7=int32(*_u8(a,uint32(e)+4))
if a7&64==0{goto h
}
h=3
goto d
av:J=e
K=u
aD:a6= *_i32(a,uint32(J)+12)
ak=Fn36215(m,a6)
a=m.M
if K<ak{goto aE
}
L=K
aF:al= *_i32(a,uint32(J)+16)
if al!=0{J=al
K=L
goto aD
}
h=L
goto d
aE:L=ak
goto aF
aB:ba=int32(*_u8(a,uint32(e)+4))
if ba&64!=0{goto aG
}
as=2
aH:h=as
goto d
aC:a9= *_i32(a,uint32(e)+12)
N=Fn36215(m,a9)
a=m.M
an= *_i32(a,uint32(e)+20)
if an!=0{goto aI
}
v=N
aJ:aq= *_i32(a,uint32(e)+24)
if aq==0{h=v
goto d
}
if v<n{goto aK
}
ar=v
aL:e=aq
n=ar
goto l
aI:ao=Fn36215(m,an)
a=m.M
if uint32(N)<uint32(ao){goto aM
}
ap=N
aN:v=ap
goto aJ
aM:ap=ao
goto aN
aK:ar=n
goto aL
aG:as=3
goto aH
ax:O=n
goto ay
az:at=O
goto aA
ad:av=j
goto ae
S:aw=3
goto T
r:ax=j
goto s
}
func Fn36273(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,l,n,e,f,v,g,o,b,c,w,x,y,z int32
var A,B,p,h,q,C,i,D,E,d,j,F,k,r,G int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
l= *_i32(a,uint32(l0)+4)
if 0<l{goto e
}
a:G=m.G0
m.G0=G+32
return
d:base.Wasm_trap_unreachable()
for{}
e:n=l
e=0
f:f=e<<2
v= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(f+v))
if g!=0{goto g
}
k=n
h:r=e+1
if r<k{n=k
e=r
goto f
}
i:goto a
g:o=g
b=g
c=0
j:w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(b)+8)
y=m.T0[l1].(func(*base.Module,int32,int32,int32)int32)(m,w,x,l2)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
switch y{case 0:goto b
case 1:goto i
case 2:goto l
case 3:goto m
default:d=o
j=c
}
c:if d!=0{o=d
b=d
c=j
goto j
}
F= *_i32(a,uint32(l0)+4)
k=F
goto h
l:i= *_i32(a,uint32(b)+12)
if c==0{goto n
}
*_i32(a,uint32(c)+12)=i
o:Fn38023(m,b)
a=m.M
E= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=E-1
d=i
j=c
goto c
b:C= *_i32(a,uint32(b)+12)
d=C
j=b
goto c
m:A= *_i32(a,uint32(l0)+4)
if A<=e{goto a
}
B= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(B+f))
if p==0{goto a
}
h=p
p:if h==b{goto b
}
q= *_i32(a,uint32(h)+12)
if q!=0{h=q
goto p
}
goto a
k:return
n:D= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(D+f))=i
goto o
}
func Fn36556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,n,o,p,b,i,q,g,j,k,l,h,r,s,t,u int32
var v,d,w,x,y,z,A,e,B,C,D,E,c int32
f=0
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-1040
m.G0=b
if l1==0{c=f
goto a
}
i= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
j=q-g
k=i-j
if uint32(l1)<=uint32(k){c=f
goto a
}
l=(l1-k)&-1024+1024
h=l+i
if uint32(h)<uint32(l1){goto d
}
d= *_i32(a,uint32(l0)+12)
if d!=0{goto e
}
A=Fn38025(m,g,1)
a=m.M
e=A
f:if e==0{goto g
}
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0))=e+j
E= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=E+l
c=f
a:m.G0=b+1040
return c
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=h
r=Fn37958(m,b+16,1024,9016205,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+12)
u=Fn36456(m,t,17,9386937,b+16,r)
a=m.M
v=m.ExcPending
if v==0{c=u
goto a
}
b:return 0
e:w= *_i32(a,uint32(d)+508)
x= *_i32(a,uint32(d)+504)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,g,h,w)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
e=y
goto f
g:B= *_i32(a,uint32(l0)+12)
C=Fn36462(m,B,17,9406921)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c=C
goto a
}
func Fn36578(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var g,p,d,B,h,q,i,r,j,e,s,t,C,a,u,v int32
var D,w,x,y,z,k,l,b,f,E,n,F,o,A int32
g=l1*-559038737^l1
if uint32(l1)<4{l=l0
b=l1
f=g
}else{p=4
d=l1-p
if d&p==0{B= *(*int32)(unsafe.Add(c,uint32(l0)))
h=1540483477
q=B*h
i=l0+4
r=d
j=(int32(uint32(q)>>24)^q)*h^g*h
}else{i=l0
r=l1
j=g
}
if uint32(d)<4{l=i
b=d
f=j
}else{e=i
s=r
t=j
for{C= *(*int32)(unsafe.Add(c,uint32(e+4)))
a=1540483477
u=C*a
v=24
D= *(*int32)(unsafe.Add(c,uint32(e)))
w=D*a
x=(int32(uint32(u)>>(uint(v)%32))^u)*a^((int32(uint32(w)>>(uint(v)%32))^w)*a^t*a)*a
y=8
z=e+y
k=s-y
if 3<uint32(k){e=z
s=k
t=x
continue
}
break
break
}
l=z
b=k
f=x
}
}
if b!=0{E=m.G0
n=E-16
*(*int32)(unsafe.Add(c,uint32(n)+12))=0
if b!=0{base.MemoryCopy(m,n+12,l,b)
}else{}
F= *(*int32)(unsafe.Add(c,uint32(n)+12))
o=(F^f)*1540483477
}else{o=f
}
A=(int32(uint32(o)>>13)^o)*1540483477
return int32(uint32(A)>>15)^A
}
func Fn36751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,G,c,H,I,b,J,K,L,N,l,n,e,h,i,o int32
var t,u,v,p,f,w,O,P,x,y,q,r,g,j,k,s int32
var z,A,B,C,D,Q,E,d int32
F= *_i32(a,uint32(l0)+312)
G= *_i32(a,uint32(l0)+308)
c= *_i32(a,uint32(F+G*20)+4)
*_i32(a,uint32(l3))=0
if c!=0{goto e
}
f:Fn36713(m,l0,9070323,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
return-1
g:b=Fn38022(m,l2+1)
a=m.M
if b==0{goto h
}
if l2!=0{goto i
}
j:K=0
*_u8(a,uint32(l2+b))=uint8(K)
L=Fn37997(m,b)
a=m.M
if L!=l2{goto k
}
l=b
n=c
l:e=int32(*_u8(a,uint32(l)))
h=int32(*_u8(a,uint32(n)))
if e==h{t=e
goto c
}
if uint32((e-65)&255)<26{goto m
}
i=e
n:if uint32((h-65)&255)<26{goto o
}
o=h
p:if i==o{t=i
goto c
}
v=i-o
q:if v==0{goto r
}
p=Fn37997(m,b)
a=m.M
f=0
w=Fn37997(m,c)
a=m.M
if p<3{d=f
goto a
}
O=int32(*_u8(a,uint32(b)))
if O!=42{d=f
goto a
}
P=int32(*_u8(a,uint32(b)+1))
if P!=46{d=f
goto a
}
if w<p{d=f
goto a
}
x=1
y=w+c-p
q=b+x
r=y+x
s:g=int32(*_u8(a,uint32(q)))
j=int32(*_u8(a,uint32(r)))
if g==j{z=g
goto d
}
if uint32((g-65)&255)<26{goto t
}
k=g
u:if uint32((j-65)&255)<26{goto v
}
s=j
w:if k==s{z=k
goto d
}
B=k-s
x:if B!=0{d=f
goto a
}
C=46
D=Fn37989(m,c,C)
a=m.M
Q=int32(*_u8(a,uint32(D)))
if Q==C{goto y
}
E=0
z:d=base.B2i32(uint32(y)<=uint32(E))
a: *_i32(a,uint32(l3))=b
return d
e:H=int32(*_u8(a,uint32(c)))
if H!=0{goto g
}
goto f
b:return 0
h:Fn36713(m,l0,8402340,0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
return-1
i:base.MemoryCopy(m,b,l1,l2)
goto j
k:Fn38023(m,b)
a=m.M
Fn36713(m,l0,8793843,0)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
return-1
A:v=0
goto q
c:u=1
if t!=0{l=l+u
n=n+u
goto l
}
goto A
m:i=e|32
goto n
o:o=h|32
goto p
r: *_i32(a,uint32(l3))=b
return 1
B:B=0
goto x
d:A=1
if z!=0{q=q+A
r=r+A
goto s
}
goto B
t:k=g|32
goto u
v:s=j|32
goto w
y:E=D
goto z
}
func Fn36766(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,b,e,j,k,h,l,n,o,p,q,r,s,t,u int32
var v,f,g,w,x,y,c int32
d=0
i=m.G0
b=i-48
m.G0=b
e= *_i32(a,uint32(l0)+16)
if e==d{goto d
}
h= *_i32(a,uint32(l0)+24)
if h==0{c=d
goto a
}
if e!=1{goto e
}
o= *_i32(a,uint32(h))
if o!=0{goto f
}
if l2!=1{goto g
}
v=Fn37997(m,l1)
a=m.M
f=v+1
g=Fn38022(m,f)
a=m.M
if g==0{goto c
}
if f==0{goto c
}
base.MemoryCopy(m,g,l1,f)
c:w= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(w))=g
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(x))
if y==0{goto h
}
*_i64(a,uint32(l0)+20)=0
c=d
a:m.G0=b+48
return c
d:Fn36745(m,l0+4,8521806,0)
a=m.M
j=m.ExcPending
if j==0{k= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=k
c=23
goto a
}
b:return 0
e: *_i32(a,uint32(b)+32)=e
Fn36745(m,l0+4,8846217,b+32)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=n
c=23
goto a
f:p= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+16)=p
Fn36745(m,l0+4,9041195,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=r
c=23
goto a
g:s= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=s
Fn36745(m,l0+4,8850325,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=u
c=23
goto a
h:c=16
goto a
}
func Fn36815(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,b,c,e,d,f,v,o,w,p,x,y,q,z,r int32
var A,i,j,k,s,t,u,g,h int32
l=0
if l2<=l{goto c
}
b=l0
c=l1
e=l2
d=l
d:f=int32(*_u8(a,uint32(b)))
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
k=b+1
b: *_i32(a,uint32(c))=i
s=d+1
t=c+4
u=e+j
if 0<u{b=k
c=t
e=u
d=s
goto d
}
g=t
h=s
a: *_i32(a,uint32(g))=0
return h
c:n=0
*_i32(a,uint32(l1))=n
return n
f:if uint32(e)<3{g=c
h=d
goto a
}
y=int32(*_u8(a,uint32(b)+1))
q=y<<8|9371648
*_i32(a,uint32(c))=q
z=int32(*_u8(a,uint32(b)+2))
i=q|z
j= -3
k=b+3
goto b
e:if uint32(e)<4{g=c
h=d
goto a
}
v=int32(*_u8(a,uint32(b)+1))
o=v<<16| -1912602624
*_i32(a,uint32(c))=o
w=int32(*_u8(a,uint32(b)+2))
p=w<<8|o
*_i32(a,uint32(c))=p
x=int32(*_u8(a,uint32(b)+3))
i=p|x
j= -4
k=b+4
goto b
g:if e==1{g=c
h=d
goto a
}
r=f<<8
*_i32(a,uint32(c))=r
A=int32(*_u8(a,uint32(b)+1))
i=r|A
j= -2
k=b+2
goto b
}
func Fn37245(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,c,e,o,f,p,b,i,q,r,g,j,d,s int32
var t,h,u,v,w,x int32
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
c=n-16
m.G0=c
e= *_i32(a,uint32(l0)+244)
if l1!=e{goto g
}
h:m.G0=c+16
return
f:base.Wasm_trap_unreachable()
for{}
g:o= *_i32(a,uint32(e)+28)
if o!=0{goto i
}
j: *_i32(a,uint32(l0)+244)=l1
if l1!=0{goto k
}
l:b=e
m:i= *_i32(a,uint32(b)+24)
q= *_i32(a,uint32(b)+36)
switch q-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
u= *(*int32)(unsafe.Add(a,_consts[219]))
v= *(*int32)(unsafe.Add(a,_consts[220]))
w= *_i32(a,uint32(b)+84)
*_i32(a,uint32(c))=w
m.T0[u].(func(*base.Module,int32,int32,int32))(m,v,9743851,c)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
a:if i!=l1{b=i
goto m
}
goto h
i:f=0
Fn37099(m,l0,f,f,9725394,f)
a=m.M
p=m.ExcPending
if p==0{goto j
}
c:return
k: *_i32(a,uint32(l1)+28)=0
goto l
o:if l0==0{goto b
}
if b==0{goto b
}
*_i32(a,uint32(b)+36)=1
j=0
*_i32(a,uint32(b)+28)=j
d= *_i32(a,uint32(l0)+240)
if d==j{goto d
}
s=int32(*_u8(a,uint32(d)+44))
if s&2==0{goto d
}
t= *_i32(a,uint32(d)+32)
*_i32(a,uint32(b)+24)=t
*_i32(a,uint32(d)+32)=b
b: *_i32(a,uint32(b)+36)=2
goto a
p:if l0==0{goto e
}
if b==0{goto e
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+36)=3
g= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(b)+24)=g
if g!=0{goto q
}
r: *_i32(a,uint32(l0)+172)=b
e:goto a
n:Fn37143(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
goto a
q: *_i32(a,uint32(g)+28)=b
goto r
d:h= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(b)+24)=h
if h!=0{goto s
}
t: *_i32(a,uint32(l0)+244)=b
goto b
s: *_i32(a,uint32(h)+28)=b
goto t
}
func Fn37255(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,c,h,o,p,e,q,b,r,s,t,u,v,i int32
var w,x,f,y,z,A,j,B,C,g,D,E,d int32
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
c=n-176
m.G0=c
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+4)
if h==0{goto b
}
o=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
*_i32(a,uint32(c)+16)=l2
e=0
Fn37099(m,l1,e,e,9766142,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=e
c:m.G0=c+176
return d
f:base.Wasm_trap_unreachable()
for{}
b:b=Fn15575(m,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto d
}
s=Fn14104(m,b,c+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!= -1{goto g
}
if l0==0{goto e
}
i= *_i32(a,uint32(l0)+8)
if i==0{goto e
}
w=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
*_i32(a,uint32(c))=l2
f=0
Fn37099(m,l1,f,f,9766107,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A==0{d=f
goto c
}
a:return 0
d:d=1
goto c
g:u= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
e:j=Fn37255(m,l0,l1,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==1{goto h
}
g=j
i:D= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g<0{d=g
goto c
}
goto d
h:C=Fn13999(m,b,493)
a=m.M
g=C
goto i
}
func Fn37319(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,h,b,t,u,v,i,w,c,x,j,d,k int32
var l,y,z,A,B,C,e,D,E,F,G,H,I int32
var n,o,f,g float64
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
m.G0=r-32
if 2<=uint32(l1){goto h
}
h=1
if l1==h{goto i
}
j:i=Fn37335(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{goto k
}
g=math.Float64frombits(uint64(0x7ff8000000000000))
d:F=Fn16173(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16145(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn16139(m,l0,12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=f
goto d
e:B= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=b
f=n
goto c
f:y= *_i32(a,uint32(d)+8)
z= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[z].(func(*base.Module,int32))(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=base.F64_convert_i32_u(y&15)
if k!=0{g=o
goto d
}
e=l
f=o
goto c
l:n=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{e=b
f=n
goto c
}
j= *_i32(a,uint32(c))
if 15<uint32(j){goto e
}
if int32(1)<<(uint(j)%32)&53328==0{goto e
}
d=c
k=0
l=b
goto f
i:b=Fn16150(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
if u!=0{goto m
}
if b!=0{goto l
}
goto j
m:Fn16139(m,l0,11)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
k:d=i
k=h
l=0
goto f
}
func Fn37581(m*base.Module,l0 int32)int64{a:=m.M
var s,b,h,i,t,f,u,j,v,k,w,l,n,x,e,o int32
var p,y,z int32
var c,A,B,C,D,g,q,r,d int64
s=m.G0
b=s-48
m.G0=b
c= -1
h= *_i32(a,uint32(l0)+12)
if 4<uint32(h){d=c
goto a
}
i= *_i32(a,uint32(l0)+16)
if 4<uint32(i){d=c
goto a
}
if 4<uint32(h+i){d=c
goto a
}
t= *_i32(a,uint32(l0)+20)
if 4<uint32(t){d=c
goto a
}
f= *_i32(a,uint32(l0)+28)
if 271<uint32(f-2){d=c
goto a
}
u= *_i32(a,uint32(l0)+24)
j=1
if uint32(j)<uint32(u-j){d=c
goto a
}
*_i32(a,uint32(b)+12)=4096
*_i64(a,uint32(b)+20)=1172526075905
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=v
k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=k
w= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+36)=w
A= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b)+40)=A
l=k&15
if uint32(f)<uint32(l){goto b
}
n=f
c: *_i32(a,uint32(b)+28)=n
x=m.G0
e=x-96
m.G0=e
o=e+4
p=0
base.MemoryFill(m,o,p,int32(92))
y=Fn37564(m,o,p,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
if y==0{goto e
}
g=c
f:m.G0=e+96
q= -1
if g==q{goto g
}
r=g+249320
h:d=r
a:m.G0=b+48
return d
b:n=l
goto c
d:return 0
e:B=int64(*_u32(a,uint32(e)+8))
C=int64(*_u32(a,uint32(e)+92))
D=int64(*_u32(a,uint32(e)+88))
g=B+(C+D)<<2+160
goto f
g:r=q
goto h
}
func Fn37757(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,e,f,g,h,i,p,q,j,r,c int32
var d,k,l,n int64
o=m.G0
b=o-32
m.G0=b
e=int32(uint32(l2)>>25)&15
if uint32(e)<=10{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[58]))=28
c= -1
a:m.G0=b+32
return c
b:g=Fn37746(m,l0,b+8)
a=m.M
if g!=0{goto e
}
h= -1
i=4095
n= *_i64(a,uint32(b)+24)
p=Fn37997(m,l1)
a=m.M
q=m.Wasi_snapshot_preview1.Path_open(m,l0,int32(uint32(l2^h)>>24)&1,l1,p,int32(uint32(l2)>>12)&i,l&n,n,l2&i,b+4)
a=m.M
j=q&65535
if j!=0{goto f
}
r= *_i32(a,uint32(b)+4)
c=r
goto a
g:if l2&67108864!=0{goto h
}
d= -4211012
i:if l2&268435456!=0{goto j
}
k=d
k:l=k
goto b
c:f=int32(1)<<(uint(e)%32)
if f&1284!=0{goto g
}
if f&18!=0{l= -4211012
goto b
}
goto d
h:d= -4194626
goto i
j:k=d|4194625
goto k
e: *(*int32)(unsafe.Add(a,_consts[58]))=g
c= -1
goto a
f: *(*int32)(unsafe.Add(a,_consts[58]))=j
c=h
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
