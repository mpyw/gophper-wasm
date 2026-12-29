//go:build !arm64 && !amd64

package p246
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p245"
"math"
"unsafe"
)
func Fn137(m*base.Module,l0 int32)int32{a:=m.M
var e,T,U,b,V,f,W,q,i,n,X,r,Y,Z,s,j int32
var t,aa,g,h,u,ab,o,v,w,ac,x,ad,y,z,A,k int32
var B,l,C,D,E,F,G,H,c,d,I,J,K,L,N,O int32
var P,Q,ae,af,R,S,ag,ah,ai,aj,ak int32
var p,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int64
e= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(e)+24)
U= *_i32(a,uint32(e)+16)
b=Fn11462(m,(T-int32(uint32(U^-1)>>30)&1)<<4+72)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
p=0
*_i64(a,uint32(b)+16)=p
*_i64(a,uint32(b)+8)=p
*_i64(a,uint32(b))=p
f=b+24
Fn13598(m,f,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=0
*_i32(a,uint32(f)+24)=q
i= *_i32(a,uint32(e)+24)
if i==q{goto b
}
n=b+56
X=int32(*_u8(a,uint32(e)+19))
if X&2==0{goto c
}
r= *_i32(a,uint32(e)+216)
if r==0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[0]))
Z= *_i32(a,uint32(Y+r))
s=Z
e:j= *_i32(a,uint32(s))
t=j+i<<4
aa=int32(*_u8(a,uint32(e)))
if aa!=1{goto f
}
A=i&3
if A!=0{goto g
}
G=n
H=j
h:if uint32((i-1)&268435455)<3{goto b
}
c=G
d=H
i:an= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=an
ao= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ao
I=24
ap= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ap
J=16
aq= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=aq
K=40
ar= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=ar
L=32
as= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=as
N=48
at= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=at
O=56
au= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=au
P= -64
Q=d-P
if Q!=t{c=c-P
d=Q
goto i
}
b:Fn13604(m,f,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l0-24)))
if af!=1{goto d
}
R=1
*_u8(a,uint32(b))=uint8(R)
S= *_i32(a,uint32(l0-20))
*_i32(a,uint32(b)+4)=S
switch S-R{case 0:goto j
case 1:goto k
case 2:goto l
default:}
d:return f
a:return 0
c:s=e+32
goto e
f:g=n
h=j
m:u=4
ab= *_i32(a,uint32(h+u))
o= *_i32(a,uint32(h))
v=8
w= *_i32(a,uint32(h+v))
*_i32(a,uint32(g+v))=w
*_i32(a,uint32(g+u))=ab
*_i32(a,uint32(g))=o
if w&65280!=0{goto n
}
o:x=12
ad= *_i32(a,uint32(h+x))
*_i32(a,uint32(g+x))=ad
y=16
z=h+y
if z!=t{g=g+y
h=z
goto m
}
goto b
n:ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
goto o
g:k=n
B=A
l=j
p:al= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=al
am= *_i64(a,uint32(l))
*_i64(a,uint32(k))=am
C=16
D=k+C
E=l+C
F=B-1
if F!=0{k=D
B=F
l=E
goto p
}
G=D
H=E
goto h
k:aw= *_i64(a,uint32(l0-16))
*_i64(a,uint32(b)+8)=aw
ah= *_i32(a,uint32(l0-4))
*_i32(a,uint32(b)+20)=ah
ai= *_i32(a,uint32(l0-8))
aj=Fn11471(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+16)=aj
goto d
j:av= *_i64(a,uint32(l0-16))
*_i64(a,uint32(b)+8)=av
return f
l:ag= *_i32(a,uint32(l0-16))
*_i32(a,uint32(b)+8)=ag
return f
}
func Fn204(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,e,i,t,u,v,f,w,x,g,y,j,z,k,b int32
var l,A,n,o,B,C,c,h,d,D,E,F,G,p,H,q int32
r= *_i32(a,uint32(l0)+28)
if r!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
i=e-8
t= *_i32(a,uint32(i))
if t==0{goto e
}
f=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn205(m,i,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=Fn13540(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(g)+20)
if j!=0{goto f
}
g:return
d:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
e:u= *_i32(a,uint32(e)+16)
Fn195(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
f:z= *_i32(a,uint32(g)+16)
k=j
b=z
l=0
h:A=int32(*_u8(a,uint32(g)+8))
if A&4!=0{goto i
}
n=b+32
o= *_i32(a,uint32(b)+24)
B=int32(*_u8(a,uint32(b)+8))
if B!=12{c=b
h=n
d=o
goto c
}
C= *_i32(a,uint32(b))
c=C
h=n
d=o
c:D=int32(*_u8(a,uint32(c)+8))
if D==0{goto b
}
E=Fn13284(m,f,d,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G=int32(*_u8(a,uint32(c)+9))
if G==0{goto b
}
p= *_i32(a,uint32(c))
H= *_i32(a,uint32(p))
*_i32(a,uint32(p))=H+1
b:q=k-1
if q!=0{k=q
b=h
l=d
goto h
}
goto g
i:c=b
h=b+16
d=l
goto c
}
func Fn227(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,v,l,w,d,x,e,b,y,z,f,A,n,B,i int32
var j,o,p,q,g,r,h,s,C,k,D,E,F,G,t,H int32
var I int32
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
if v!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[1]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto f
}
k=b
g:if k==0{goto h
}
E= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,E+20,0,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=c+16
return
e:l=1
Fn11502(m,l,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
c:G= *_i32(a,uint32(l0)+16)
t=Fn132(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=t
Fn225(m,c,e,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=t
goto b
f:if b==0{goto c
}
z= *_i32(a,uint32(e))
f= *_i32(a,uint32(z)+16)
if f==b{goto c
}
A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto i
}
q=f
j:g= *_i32(a,uint32(q)+8)
r=base.B2i32(g==b)
if g==b{h=r
goto d
}
if g!=0{q=g
goto j
}
h=r
d:s=h
k:if s!=0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[1]))
k=C
goto g
i:n= *_i32(a,uint32(f)+312)
if n==0{goto l
}
B= *_i32(a,uint32(f)+328)
i=B
j=n-1
m:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{h=p
goto d
}
if j!=0{i=i+4
j=j-1
goto m
}
h=p
goto d
l:s=0
goto k
h:Fn11503(m,9,1,0,18,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn231(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,v,l,w,d,x,e,b,y,z,f,A,n,B,i int32
var j,o,p,q,g,r,h,s,C,k,D,E,F,G,t,H int32
var I int32
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
if v!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
y=int32(*_u8(a,uint32(l0)+56))
if y==8{goto f
}
k=b
g:if k==0{goto h
}
E= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,E+20,0,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=c+16
return
e:l=1
Fn11502(m,l,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
c:G= *_i32(a,uint32(l0)+16)
t=Fn132(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=t
Fn230(m,c,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=t
goto b
f:if b==0{goto c
}
z= *_i32(a,uint32(e))
f= *_i32(a,uint32(z)+16)
if f==b{goto c
}
A=int32(*_u8(a,uint32(b)+16))
if A&1!=0{goto i
}
q=f
j:g= *_i32(a,uint32(q)+8)
r=base.B2i32(g==b)
if g==b{h=r
goto d
}
if g!=0{q=g
goto j
}
h=r
d:s=h
k:if s!=0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[2]))
k=C
goto g
i:n= *_i32(a,uint32(f)+312)
if n==0{goto l
}
B= *_i32(a,uint32(f)+328)
i=B
j=n-1
m:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{h=p
goto d
}
if j!=0{i=i+4
j=j-1
goto m
}
h=p
goto d
l:s=0
goto k
h:Fn11503(m,9,1,0,18,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn248(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,f,t,g,u,d,v,h,i,w,j,c,x,y int32
var k,l,n,o,p,q,z,r,A,B,C,D,E,F,G,H int32
var I int32
_=F
e=0
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto f
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v!=6{goto g
}
j= *_i32(a,uint32(d))
if j!=0{c=j
goto b
}
r=0
h:A= *_i32(a,uint32(l0)+16)
B=Fn247(m,A-24,r,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto c
}
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=D
E= *(*int32)(unsafe.Add(a,_consts[3]))
F=Fn11991(m,E,0,8632486,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+12)
Fn11415(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:m.G0=b+16
return
d:Fn11503(m,n,p,0,q,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
f:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{n=f
o=e
p=e
q=0
goto d
}
a:return
e:n=l
o=d
p=k
q=16
goto d
b:x= *_i32(a,uint32(c)+16)
y=Fn37997(m,c+20)
a=m.M
if x==y{r=c
goto h
}
k=1
l=9
goto e
g:h=1
i=Fn11520(m,d,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{c=i
goto b
}
k=h
l=9
goto e
}
func Fn262(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,d,s,t,u,f,v,w,g,x,i,y,j,b,k int32
var z,l,n,A,B,c,h,e,C,D,E,F,o,G,p int32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto d
}
d= *_i32(a,uint32(l0)+16)
s=int32(*_u8(a,uint32(d-8)))
if s==0{goto e
}
f=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn263(m,d-16,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=Fn13540(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i= *_i32(a,uint32(g)+20)
if i!=0{goto f
}
g:return
d:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
e:t= *_i32(a,uint32(d)+16)
Fn195(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
f:y= *_i32(a,uint32(g)+16)
j=i
b=y
k=0
h:z=int32(*_u8(a,uint32(g)+8))
if z&4!=0{goto i
}
l=b+32
n= *_i32(a,uint32(b)+24)
A=int32(*_u8(a,uint32(b)+8))
if A!=12{c=b
h=l
e=n
goto c
}
B= *_i32(a,uint32(b))
c=B
h=l
e=n
c:C=int32(*_u8(a,uint32(c)+8))
if C==0{goto b
}
D=Fn13284(m,f,e,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
F=int32(*_u8(a,uint32(c)+9))
if F==0{goto b
}
o= *_i32(a,uint32(c))
G= *_i32(a,uint32(o))
*_i32(a,uint32(o))=G+1
b:p=j-1
if p!=0{j=p
b=h
k=e
goto h
}
goto g
i:c=b
h=b+16
e=k
goto c
}
func Fn289(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,e,i,t,u,v,f,w,x,g,y,j,z,k,b int32
var l,A,n,o,B,C,c,h,d,D,E,F,G,p,H,q int32
r= *_i32(a,uint32(l0)+28)
if r!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
i=e-32
t= *_i32(a,uint32(i))
if t==0{goto e
}
f=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn290(m,i,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=Fn13540(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(g)+20)
if j!=0{goto f
}
g:return
d:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{return
}
a:return
e:u= *_i32(a,uint32(e)+16)
Fn195(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
f:z= *_i32(a,uint32(g)+16)
k=j
b=z
l=0
h:A=int32(*_u8(a,uint32(g)+8))
if A&4!=0{goto i
}
n=b+32
o= *_i32(a,uint32(b)+24)
B=int32(*_u8(a,uint32(b)+8))
if B!=12{c=b
h=n
d=o
goto c
}
C= *_i32(a,uint32(b))
c=C
h=n
d=o
c:D=int32(*_u8(a,uint32(c)+8))
if D==0{goto b
}
E=Fn13284(m,f,d,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G=int32(*_u8(a,uint32(c)+9))
if G==0{goto b
}
p= *_i32(a,uint32(c))
H= *_i32(a,uint32(p))
*_i32(a,uint32(p))=H+1
b:q=k-1
if q!=0{k=q
b=h
l=d
goto h
}
goto g
i:c=b
h=b+16
d=l
goto c
}
func Fn299(m*base.Module,l0 int32){a:=m.M
var e,i,f,c,b,g,d,j,k,l,n,o,p,q,r,h int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_=n,q,t
e=0
i=m.G0
f=16
c=i-f
m.G0=c
b= *_i32(a,uint32(l0)+48)
g=b-24
d= *_i32(a,uint32(g))
*_i32(a,uint32(d)+196)=1
j= *_i32(a,uint32(b-f))
base.MemoryCopy(m,d+72,j,int32(104))
*_i32(a,uint32(d)+204)=e
Fn387(m,d,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn390(m,d)
a=m.M
l= *_i32(a,uint32(b)+12)
if 1073741824<=uint32(l){goto c
}
p= *_i32(a,uint32(b)+24)
if p!=0{goto b
}
q=Fn13538(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:h= *_i32(a,uint32(g))
if h!=0{goto d
}
*_i32(a,uint32(c)+8)=1
e:Fn13803(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=z+1
A=int32(*_u8(a,uint32(l0)+88))
if A!=0{goto f
}
g:m.G0=c+16
return
a:return
c:n=Fn13497(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:s= *_i32(a,uint32(b-28))
t=Fn11547(m,c,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c))
w=Fn371(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(v-8))=w
goto e
f:Fn13803(m,l0+80)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
goto g
}
func Fn353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,h,q,i,r,j,f,s,t,u,k,v,b,d,l,n int32
var o,w,x,p,g,e,y,z,A int32
c= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(c)+8)
if h==16{goto b
}
b=h
d=c
c:if b<=15{goto d
}
e:return
b:q= *_i32(a,uint32(c))
i=Fn11463(m,q,512)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=i
j= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=j+1
f=i+j<<4
s=0
*_u8(a,uint32(f)+8)=uint8(s)
*_i64(a,uint32(f))= -4294966529
t=Fn11471(m,9054088)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(f)+12)=t
k= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(k)+8)
b=v
d=k
goto c
}
a:return
d:l= *_i32(a,uint32(d))
if b&(b-1)==0{goto f
}
p=l
g=b
g: *_i32(a,uint32(d)+8)=g+1
e=p+g<<4
*_i32(a,uint32(e)+4)=l4-l3
*_i32(a,uint32(e))=l1
y=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(e)+8)=uint8(y)
z=Fn11471(m,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+12)=z
goto e
f:if b!=0{goto h
}
n=16
i:o=Fn11463(m,l,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d))=o
x= *_i32(a,uint32(d)+8)
p=o
g=x
goto g
h:n=b<<5
goto i
}
func Fn354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,h,q,i,r,j,f,s,t,u,k,v,b,d,l,n int32
var o,w,x,p,g,e,y,z,A int32
c= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(c)+12)
if h==16{goto b
}
b=h
d=c
c:if b<=15{goto d
}
e:return
b:q= *_i32(a,uint32(c)+4)
i=Fn11463(m,q,512)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+4)=i
j= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=j+1
f=i+j<<4
s=0
*_u8(a,uint32(f)+8)=uint8(s)
*_i64(a,uint32(f))= -4294966785
t=Fn11471(m,9054142)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(f)+12)=t
k= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(k)+12)
b=v
d=k
goto c
}
a:return
d:l= *_i32(a,uint32(d)+4)
if b&(b-1)==0{goto f
}
p=l
g=b
g: *_i32(a,uint32(d)+12)=g+1
e=p+g<<4
*_i32(a,uint32(e)+4)=l4-l3
*_i32(a,uint32(e))=l1
y=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(e)+8)=uint8(y)
z=Fn11471(m,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+12)=z
goto e
f:if b!=0{goto h
}
n=16
i:o=Fn11463(m,l,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+4)=o
x= *_i32(a,uint32(d)+12)
p=o
g=x
goto g
h:n=b<<5
goto i
}
func Fn397(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,h,b,i,j,k,e,c,l,f,o,g,p,n,q,r int32
var s int64
d= *_i32(a,uint32(l0))
h=int32(*_u8(a,uint32(d)))
if uint32((h-58)&255)<=245{goto b
}
e=d
c:c=1
d:l=c+e
*_i32(a,uint32(l0))=l
f=c+1
o=int32(*_u8(a,uint32(l)))
if 9<uint32((o-48)&255){goto e
}
if uint32(c)<uint32(l1){c=f
goto d
}
e:g=Fn11470(m,1,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
n=f-1
if n!=0{goto f
}
g:s=Fn37979(m,g,0,10)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11415(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return s
b:b=d+1
i=h
h:if i&255==0{goto i
}
*_i32(a,uint32(l0))=b
j=int32(*_u8(a,uint32(b)))
k=b+1
if uint32((j-58)&255)<246{b=k
i=j
goto h
}
e=k-1
goto c
i:return-9999999
a:return 0
f:base.MemoryCopy(m,g,e,n)
goto g
}
func Fn545(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var e,q,r,s,g,t,u,h,i,v,j,k,w,b,l,x int32
var d,y,z,n,A,c,f,o,B int32
var p int64
e=0
q= *_i32(a,uint32(l1))
r=Fn18392(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l2==0{c=e
goto b
}
if r!=6{goto d
}
g=8920201
p=l2-1
if 5<uint64(p){f=g
goto c
}
switch base.I32_wrap_i64(p)-1{case 0,1,2,3:f=g
goto c
case 4:goto e
default:c=e
}
b:return c
a:return 0
c:o=0
Fn10898(m,o,2,f,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return-1
d:f=8528639
goto c
e:t=Fn19386(m,l0,6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<t{c=e
goto b
}
h= -1
i=Fn17917(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i==0{c=h
goto b
}
j= *(*int32)(unsafe.Add(a,_consts[4]))
if j==0{goto f
}
b=j
g:l=i
h:x= *_i32(a,uint32(b)+64)
d=base.I32_rem_s(x+1,int32(16))
*_i32(a,uint32(b)+64)=d
y= *_i32(a,uint32(b)+68)
if y==d{goto i
}
j: *_i32(a,uint32(b+d<<2))=l
n=Fn17917(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{l=n
goto h
}
c=h
goto b
f:k=Fn11492(m,1,72)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=k
b=k
goto g
i:z=base.I32_rem_s(base.I32_extend8_s(d+1),int32(16))
*_i32(a,uint32(b)+68)=z
goto j
}
func Fn632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,n,d,o,f,g,l,p,h,q,r,i,s,t,u,v int32
var w,e,x,j,y,z,k,A,c int32
b=0
n=m.G0
d=n-32
m.G0=d
o= *(*int32)(unsafe.Add(a,_consts[5]))
f=Fn18785(m,l0+24,o)
a=m.M
if f==0{c=b
goto a
}
g= *_i32(a,uint32(f)+4)
if g==0{c=b
goto a
}
l= *_i32(a,uint32(g)+100)
if l==0{c=b
goto a
}
p= *_i32(a,uint32(l)+24)
if p==0{c=b
goto a
}
h=0
if l0==h{i=h
goto c
}
q= *_i32(a,uint32(l0))
if q!=0{i=h
goto c
}
r= *_i32(a,uint32(l0)+36)
i=r
c:if l1==0{c=b
goto a
}
if 771<i{c=b
goto a
}
s= *_i32(a,uint32(g)+100)
t=Fn37997(m,l1)
a=m.M
u=Fn636(m,f,s+24,l1,t,d+16)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{c=b
goto a
}
w=int32(*_u8(a,uint32(d)+24))
if w==1{c=b
goto a
}
e=Fn464(m,d+16)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if e==0{k=b
goto d
}
j= *_i32(a,uint32(e)+16)
if uint32(l3)<uint32(j){goto e
}
if j!=0{goto f
}
g:z= *_i32(a,uint32(e)+16)
k=z
d:Fn13803(m,d+16)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=k
a:m.G0=d+32
return c
b:return 0
e: *_i32(a,uint32(d))=l3
Fn13880(m,8582003,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
k=b
goto d
f:base.MemoryCopy(m,l2,e+20,j)
goto g
}
func Fn985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,K,b,c,L,v,i,j,k,w,x,y,l,z,n,d int32
var A,N,O,P,B,Q,o,p,C,D,E,e,R,S,T,f int32
var U,F,q,r,s,G,H,I,t,J,u,V,W,g int32
h=1
K= *(*int32)(unsafe.Add(a,_consts[6]))
b= *_i32(a,uint32(K)+92)
if l2!=h{goto a
}
if l1!=b{goto g
}
h:d= *_i32(a,uint32(l0-8))
A=1
N= *(*int32)(unsafe.Add(a,_consts[7]))
if d==N{e=A
goto b
}
O= *_i32(a,uint32(d))
P= *_i32(a,uint32(d)+4)
B=O+P
if B==0{e=A
goto b
}
Q= *_i32(a,uint32(d)+8)
o=Q
p=B-1
i:C=int32(*_u8(a,uint32(o)))
D=base.B2i32(C==0)
if C!=0{e=D
goto b
}
E=1
if p!=0{o=o+E
p=p-E
goto i
}
e=D
b:return e^1
a:if l1==b{g=h
goto c
}
f= *_i32(a,uint32(l1)+16)
U= *_i32(a,uint32(b)+16)
if f==U{goto j
}
k:if f!=5{g=0
goto c
}
V= *_i32(a,uint32(l1)+20)
W=int32(*_u8(a,uint32(l1+24)))
g=base.B2i32(V^1818321779|(W^101)==0)
c:return g
d:if c!=5{goto a
}
R= *_i32(a,uint32(l1)+20)
S=int32(*_u8(a,uint32(l1+24)))
if R^1818321779|(S^101)!=0{goto a
}
T= *_i32(a,uint32(l0-12))
return base.B2i32(T!=0)
g:c= *_i32(a,uint32(l1)+16)
L= *_i32(a,uint32(b)+16)
if c!=L{goto d
}
v=20
i=0
if c==i{n=i
goto e
}
j=l1+v
k=b+v
w=c
l:x=int32(*_u8(a,uint32(j)))
y=int32(*_u8(a,uint32(k)))
if x==y{goto m
}
n=x-y
e:if n!=0{goto d
}
goto h
m:l=1
z=w-l
if z!=0{j=j+l
k=k+l
w=z
goto l
}
n=i
goto e
j:F=20
q=0
if f==q{u=q
goto f
}
r=l1+F
s=b+F
G=f
n:H=int32(*_u8(a,uint32(r)))
I=int32(*_u8(a,uint32(s)))
if H==I{goto o
}
u=H-I
f:if u==0{g=h
goto c
}
goto k
o:t=1
J=G-t
if J!=0{r=r+t
s=s+t
G=J
goto n
}
u=q
goto f
}
func Fn1048(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,l,d,n,w,o,e,f,p,q,x,g,h,r,y int32
var i,z,s,A,j,k,t,B,c,u int32
v=m.G0
b=v-32
m.G0=b
l=l1>>31
d=l1^l-l
n=10
w=base.I32_rem_u_s(d,n)
*_u8(a,uint32(b))=uint8(w)
if uint32(d)<uint32(n){goto b
}
e=d
f=1
c:p=10
q=base.I32_div_u_s(e,p)
x=base.I32_rem_u_s(q,p)
*_u8(a,uint32(f+b))=uint8(x)
g=f+1
if 99<uint32(e){e=q
f=g
goto c
}
h=g
r=g+b
d:Fn1045(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=Fn1043(m,h,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=i
if l1<0{goto e
}
f:s=1
A= *_i32(a,uint32(i)+8)
j=r-s
k=A
t=h+s
g:B=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(k))=uint8(B)
c=1
u=t-c
if c<u{j=j-c
k=k+c
t=u
goto g
}
m.G0=b+32
return
b:o=1
h=o
r=b|o
goto d
a:return
e: *_i32(a,uint32(i)+16)=1
goto f
}
func Fn1111(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32){h:=m.M
var a,i,b,c,u,j,k,l,n,o,p,q,r,v,d,e int32
var f int32
var s,t,g int64
a=0
if uint64(l0-78435229598420)<18446665638479953197{d=a
e=a
f=0
}else{s=l0<<2+128179
t=146097
g=base.I64_div_u_s(s,t)
i=base.I32_wrap_i64(s-g*t)|3
b=base.I32_div_u_s(i,int32(1461))
if uint64(base.I64_extend_i32_u(21474836-b))<uint64(g){d=a
e=a
f=0
}else{c=i-b*1461
u=base.B2i32(1223<uint32(c))
j=u+(b+base.I32_wrap_i64(g)*100)
if j<4801{k= -4801
}else{k= -4800
}
if 1223<uint32(c){l= -9
}else{l=3
}
n=2
o=5
p=int32(uint32(c)>>(uint(n)%32))*o+n
q=153
r=base.I32_div_u_s(p&65535,q)
v=base.I32_div_u_s((p-r*q)&255,o)
d=l+r
e=k+j
f=v+1
}
}
*(*int32)(unsafe.Add(h,uint32(l1)))=e
*(*int32)(unsafe.Add(h,uint32(l2)))=d
*(*int32)(unsafe.Add(h,uint32(l3)))=f
return
}
func Fn1173(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int64,l4 int64)int32{a:=m.M
var d,i,b,j,e,k,c,l,n,o,p,q,r,f,s,g int32
var t,u,h int64
d=0
i=m.G0
b=i-96
m.G0=b
j= *_i32(a,uint32(l0)+80)
if j==d{goto b
}
e=1
k= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=k+e
c=4
*_i32(a,uint32(b)+88)=c
*_i64(a,uint32(b)+80)=l4
*_i32(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=l3
*_i32(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=l2
*_i32(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l0+504
Fn1191(m,l0,l0+80,b,5,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+8))
if n!=0{goto c
}
f=e
d:Fn13803(m,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=f
e:m.G0=b+96
return g
b:g=d
goto e
a:return 0
c:Fn1136(m,l0,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+8))
if p==4{goto f
}
u=Fn13641(m,b,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn13803(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=u
g:f=base.B2i32(h!=0)
goto d
f:t= *_i64(a,uint32(b))
h=t
goto g
}
func Fn1488(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,b int32
c= -1
switch l0-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
b:b=l3
c:return b
g:z= *_i32(a,uint32(l1)+20)
if z==0{goto h
}
A= *_i32(a,uint32(l1)+32)
B=Fn1374(m,l3,l2,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto i
}
D= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(l1)+20)
F= *_i32(a,uint32(l1)+24)
G=Fn1717(m,D,l3,E,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto b
}
return-2
f:t= *_i32(a,uint32(l1)+32)
u=Fn1374(m,l3,l2,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{b=c
goto c
}
w= *_i32(a,uint32(l2)+4)
x=Fn1717(m,w,l3,l1,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto b
}
return-2
e:l= *_i32(a,uint32(l1)+32)
n=Fn1374(m,l3,l2,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{b=c
goto c
}
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l1)+12)
r=Fn1717(m,p,l3,l1,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
return-2
d:d= *_i32(a,uint32(l1)+20)
if d==0{goto j
}
e= *_i32(a,uint32(l1)+32)
f=Fn1374(m,l3,l2,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto c
}
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l1)+20)
j=Fn1717(m,h,l3,i,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
return-2
j:return 0
a:return 0
h:return 0
i:return-1
}
func Fn1539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bf,bg,bh,n,j,bi,b,f,y,J,o,bj,K,L,bk,N int32
var O,bl,P,bm,bn,bo,v,Q,r,w,R,S,z,bp,A,T int32
var U,bq,V,br,bs,bt,W,X,bu,bv,Y,Z,aa,ab,ac,ad int32
var ae,af,B,C,s,p,ag,bw,d,e,g,h,q,i,ah,bx int32
var ai,aj,ak,by,bz,bA,al,am,an,ao,ap,aq,D,ar,as,at int32
var au,bB,bC,bD,av,aw,E,ax,ay,az,aA,bE,bF,bG,aB,aC int32
var aD,aE,aF,F,aG,aH,aI,aJ,bH,bI,bJ,aK,aL,G,aM,aN int32
var aO,aP,bK,bL,bM,aQ,aR,aS,aT,aU,bN,bO,bP,aV,aW,t int32
var u,k,aX,x,l,aY,aZ,a0,a1,a2,bQ,a3,bR,bS,bT,bU int32
var a4,a5,a6,H,bV,a7,a8,I,c,a9,bW,bX,bY,ba,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,bb,bc,bd,be int32
bf=m.G0
bg=m.G4
if bf-bg<65536{goto n
}
bh=m.G0
n=bh-16
m.G0=n
*_i32(a,uint32(n)+12)=l1
j=l1+l2
bi= *_i32(a,uint32(l0)+12)
b=bi
o:f=n+12
y=0
*_i32(a,uint32(b)+36)=y
J=1
o= *_i32(a,uint32(f))
bj=int32(*_u8(a,uint32(b)+33))
if bj==J{goto p
}
q:v= *_i32(a,uint32(b)+40)
if v!=0{goto r
}
W=y
X=y
s:ab=v
ac=W
ad=o
ae=X
af=0
t:B=af
C=ab
s=ac
p=ad
ag=ae
f:if B==0{goto u
}
x=C
l=p
v:if uint32(j)<=uint32(l){goto w
}
aZ=int32(*_i8(a,uint32(l)))
if-64<=aZ{goto x
}
bU= *_i32(a,uint32(b)+24)
a4=aZ&63|bU<<6
*_i32(a,uint32(b)+24)=a4
a5=1
a6=l+a5
H=x-a5
if H!=0{x=H
l=a6
goto v
}
*_i32(a,uint32(b)+12)=s+1
bV= *_i32(a,uint32(b)+4)
*_i32(a,uint32(bV+s<<2))=a4
a7=H
a8=a6
y:B=0
C=a7
p=a8
goto f
n:base.Wasm_trap_unreachable()
for{}
g:m.G0=n+16
return be
z:be= -1
goto g
a:a9= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(n)+8)=a9
bW= *_i32(a,uint32(l0)+12)
bX= *_i32(a,uint32(bW)+12)
bY= *_i32(a,uint32(l0)+8)
ba=bY
A:bZ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(bZ)+4)
b1=m.T0[b0].(func(*base.Module,int32,int32,int32)int32)(m,ba,n+8,a9+bX<<2)
a=m.M
b2=m.ExcPending
if b2!=0{goto h
}
b3= *_i32(a,uint32(l0)+24)
b4= *_i32(a,uint32(l0)+20)
b5= *_i32(a,uint32(l0)+8)
b6= *_i32(a,uint32(b5)+12)
b7= *_i32(a,uint32(l0)+28)
b8=m.T0[b7].(func(*base.Module,int32,int32,int32)int32)(m,b3,b4,b6)
a=m.M
b9=m.ExcPending
if b9!=0{goto h
}
if b8!=0{goto z
}
bb= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bb)+12)=0
if b1==15{ba=bb
goto A
}
bc=0
bd= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(bd)+12)=bc
if c==15{b=bd
goto o
}
be=bc
goto g
d:c=I
goto a
p:K=0
*_u8(a,uint32(b)+33)=uint8(K)
L= *_i32(a,uint32(b)+16)
if L==K{I=J
goto d
}
bk= *_i32(a,uint32(b)+8)
N= *_i32(a,uint32(b)+20)
O= *_i32(a,uint32(b)+12)
if uint32(bk)<uint32(N+O){goto B
}
P=N<<2
if P!=0{goto C
}
D:bn= *_i32(a,uint32(b)+12)
bo= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bn+bo
goto q
B:bl=1
*_u8(a,uint32(b)+33)=uint8(bl)
c=15
goto a
C:bm= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bm+O<<2,L,P)
goto D
i:ab=Z
ac=r
ad=aa
ae=w
af=1
goto t
E:bu=0
*_u8(a,uint32(b)+44)=uint8(bu)
bv= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=z&63|bv<<6
Y=1
Z=v-Y
aa=o+Y
goto i
r:if uint32(j)<=uint32(o){goto F
}
r= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(b)+8)
if uint32(w)<=uint32(r){I=15
goto d
}
R=0
*_i32(a,uint32(b)+40)=R
S=int32(*_u8(a,uint32(b)+44))
if S==R{Z=v
aa=o
goto i
}
z=int32(*_u8(a,uint32(o)))
if uint32(S)<=uint32(z){goto G
}
H:A=0
*_i32(a,uint32(b)+40)=A
*_u8(a,uint32(b)+44)=uint8(A)
T= *_i32(a,uint32(b)+16)
if T==A{goto I
}
U= *_i32(a,uint32(b)+20)
if uint32(w)<uint32(U+r){goto J
}
V=U<<2
if V!=0{goto K
}
L:bs= *_i32(a,uint32(b)+12)
bt= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bs+bt
W=r
X=w
goto s
F:Q=14
*_i32(a,uint32(b)+36)=Q
I=Q
goto d
G:bp=int32(*_u8(a,uint32(b)+45))
if uint32(z)<=uint32(bp){goto E
}
goto H
I:c=1
goto a
J:bq=1
*_u8(a,uint32(b)+33)=uint8(bq)
*_i32(a,uint32(f))=o
c=15
goto a
K:br= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,br+r<<2,T,V)
goto L
M: *_i32(a,uint32(f))=e
c=15
goto a
e:goto M
u:if uint32(p)<uint32(j){goto N
}
aX=p
O: *_i32(a,uint32(f))=aX
c=0
goto a
N:bw= *_i32(a,uint32(b)+12)
d=bw
e=p
P:g= *_i32(a,uint32(b)+8)
if uint32(g)<=uint32(d){goto e
}
h=e+1
q=int32(*_i8(a,uint32(e)))
i=q&255
if 0<=q{goto Q
}
if uint32(q)<=4294967263{goto R
}
if uint32(q)<=4294967279{goto S
}
if uint32(q)<=4294967284{goto T
}
aS= *_i32(a,uint32(b)+16)
if aS==0{goto U
}
aT= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(aT+d){goto e
}
aU=aT<<2
if aU!=0{goto V
}
W:bO= *_i32(a,uint32(b)+12)
bP= *_i32(a,uint32(b)+20)
aV=bO+bP
*_i32(a,uint32(b)+12)=aV
k=aV
b:if j!=h{d=k
e=h
goto P
}
aX=j
goto O
Q:ah=d+1
*_i32(a,uint32(b)+12)=ah
bx= *_i32(a,uint32(b)+4)
*_i32(a,uint32(bx+d<<2))=i
k=ah
goto b
c:B=1
C=t
s=d
p=u
ag=g
goto f
R:if!(uint32(q)<=4294967233){*_i32(a,uint32(b)+24)=i&31
am=1
t=am
u=e+am
goto c
}
ai= *_i32(a,uint32(b)+16)
if ai==0{goto X
}
aj= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(aj+d){goto e
}
ak=aj<<2
if ak!=0{goto Y
}
Z:bz= *_i32(a,uint32(b)+12)
bA= *_i32(a,uint32(b)+20)
al=bz+bA
*_i32(a,uint32(b)+12)=al
k=al
goto b
X:c=1
goto a
Y:by= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,by+d<<2,ai,ak)
goto Z
j:t=aW
u=e+1
goto c
S: *_i32(a,uint32(b)+24)=i&15
if j==h{goto aa
}
switch i-224{case 0:goto ab
default:aW=2
goto j
case 13:goto ac
}
aa:switch i-224{case 0:an=160
ao=191
goto k
default:case 13:goto ad
}
ae: *_i32(a,uint32(f))=e+1
ap=14
*_i32(a,uint32(b)+36)=ap
*_i32(a,uint32(b)+40)=2
c=ap
goto a
k: *_u8(a,uint32(b)+45)=uint8(ao)
*_u8(a,uint32(b)+44)=uint8(an)
goto ae
ad:an=128
ao=159
goto k
ac:aw=int32(*_i8(a,uint32(h)))
if-96<=aw{goto af
}
*_i32(a,uint32(b)+24)=aw&31|832
t=1
u=e+2
goto c
ab:aq=int32(*_u8(a,uint32(h)))
if!(uint32((aq- -64)&255)<=223){*_i32(a,uint32(b)+24)=aq&63
t=1
u=e+2
goto c
}
D=0
*_i32(a,uint32(b)+40)=D
*_u8(a,uint32(b)+44)=uint8(D)
ar= *_i32(a,uint32(b)+16)
if ar==D{goto ag
}
as= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(as+d){goto ah
}
au=as<<2
if au!=0{goto ai
}
aj:bC= *_i32(a,uint32(b)+12)
bD= *_i32(a,uint32(b)+20)
av=bC+bD
*_i32(a,uint32(b)+12)=av
k=av
goto b
ag:c=1
goto a
ah:at=1
*_u8(a,uint32(b)+33)=uint8(at)
*_i32(a,uint32(f))=e+at
c=15
goto a
ai:bB= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bB+d<<2,ar,au)
goto aj
af:E=0
*_i32(a,uint32(b)+40)=E
*_u8(a,uint32(b)+44)=uint8(E)
ax= *_i32(a,uint32(b)+16)
if ax==E{goto ak
}
ay= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(ay+d){goto al
}
aA=ay<<2
if aA!=0{goto am
}
an:bF= *_i32(a,uint32(b)+12)
bG= *_i32(a,uint32(b)+20)
aB=bF+bG
*_i32(a,uint32(b)+12)=aB
k=aB
goto b
ak:c=1
goto a
al:az=1
*_u8(a,uint32(b)+33)=uint8(az)
*_i32(a,uint32(f))=e+az
c=15
goto a
am:bE= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bE+d<<2,ax,aA)
goto an
T: *_i32(a,uint32(b)+24)=i&7
if j==h{goto ao
}
switch i-240{case 0:goto ap
default:aW=3
goto j
case 4:goto aq
}
ao:switch i-240{case 0:aC=144
aD=191
goto l
default:case 4:goto ar
}
as: *_i32(a,uint32(f))=e+1
aE=14
*_i32(a,uint32(b)+36)=aE
*_i32(a,uint32(b)+40)=3
c=aE
goto a
l: *_u8(a,uint32(b)+45)=uint8(aD)
*_u8(a,uint32(b)+44)=uint8(aC)
goto as
ar:aC=128
aD=143
goto l
m:aR=2
t=aR
u=e+aR
goto c
aq:aL=int32(*_i8(a,uint32(h)))
if-112<=aL{goto at
}
*_i32(a,uint32(b)+24)=aL&15|256
goto m
ap:aF=int32(*_u8(a,uint32(h)))
if!(uint32((aF- -64)&255)<=207){*_i32(a,uint32(b)+24)=aF&63
goto m
}
F=0
*_i32(a,uint32(b)+40)=F
*_u8(a,uint32(b)+44)=uint8(F)
aG= *_i32(a,uint32(b)+16)
if aG==F{goto au
}
aH= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(aH+d){goto av
}
aJ=aH<<2
if aJ!=0{goto aw
}
ax:bI= *_i32(a,uint32(b)+12)
bJ= *_i32(a,uint32(b)+20)
aK=bI+bJ
*_i32(a,uint32(b)+12)=aK
k=aK
goto b
au:c=1
goto a
av:aI=1
*_u8(a,uint32(b)+33)=uint8(aI)
*_i32(a,uint32(f))=e+aI
c=15
goto a
aw:bH= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bH+d<<2,aG,aJ)
goto ax
at:G=0
*_i32(a,uint32(b)+40)=G
*_u8(a,uint32(b)+44)=uint8(G)
aM= *_i32(a,uint32(b)+16)
if aM==G{goto ay
}
aN= *_i32(a,uint32(b)+20)
if uint32(g)<uint32(aN+d){goto az
}
aP=aN<<2
if aP!=0{goto aA
}
aB:bL= *_i32(a,uint32(b)+12)
bM= *_i32(a,uint32(b)+20)
aQ=bL+bM
*_i32(a,uint32(b)+12)=aQ
k=aQ
goto b
ay:c=1
goto a
az:aO=1
*_u8(a,uint32(b)+33)=uint8(aO)
*_i32(a,uint32(f))=e+aO
c=15
goto a
aA:bK= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bK+d<<2,aM,aP)
goto aB
U:c=1
goto a
V:bN= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bN+d<<2,aS,aU)
goto W
w: *_i32(a,uint32(f))=l
aY=14
*_i32(a,uint32(b)+36)=aY
*_i32(a,uint32(b)+40)=x
c=aY
goto a
x:a0=0
*_i32(a,uint32(b)+40)=a0
a1= *_i32(a,uint32(b)+16)
if a1==a0{goto aC
}
a2= *_i32(a,uint32(b)+20)
if uint32(ag)<uint32(a2+s){goto aD
}
a3=a2<<2
if a3!=0{goto aE
}
aF:bS= *_i32(a,uint32(b)+12)
bT= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bS+bT
a7=x
a8=l
goto y
aC:c=1
goto a
aD:bQ=1
*_u8(a,uint32(b)+33)=uint8(bQ)
*_i32(a,uint32(f))=l
c=15
goto a
aE:bR= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bR+s<<2,a1,a3)
goto aF
h:return 0
}
func Fn1562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,b,h,l,c,n,i,o,f,p,q,j,g int32
var d,r int64
e=0
k=m.G0
b=k+ -64
m.G0=b
if l0==e{c=e
goto a
}
h= *_i32(a,uint32(l0))
if h==0{c=e
goto a
}
l= *_i32(a,uint32(h))
c=l
a:if c==0{goto c
}
i=0
*_i32(a,uint32(b)+56)=i
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
o= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+32)=o
r= *_i64(a,uint32(c)+20)
*_i32(a,uint32(c)+24)=i
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+4)=11
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(c)+20)=b
f=Fn1557(m,l0,b)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
*_i64(a,uint32(c)+20)=r
if f==0{goto e
}
*_i32(a,uint32(l1))=f
q= *_i32(a,uint32(f)+4)
if q&64!=0{goto f
}
j=262
g: *_i32(a,uint32(l1)+8)=j
g=e
b:m.G0=b- -64
return g
c:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{g= -1
goto b
}
d:return 0
e:g= -1
goto b
f:j=6
goto g
}
func Fn1611(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,h,l,c,n,i,g,b,d,o,j,p,q,r,s,e int32
var t,k int32
f=0
if l0==f{c=f
goto a
}
h= *_i32(a,uint32(l0))
if h==0{c=f
goto a
}
l= *_i32(a,uint32(h))
c=l
a:if c==0{goto d
}
i= *_i32(a,uint32(c)+4)
if 18<uint32(i){goto b
}
if int32(1)<<(uint(i)%32)&262150==0{goto b
}
g= *_i32(a,uint32(c)+8)
b=Fn37997(m,g)
a=m.M
if 2<=uint32(b){goto e
}
if b==0{goto f
}
r=int32(*_u8(a,uint32(g)))
s= *_i32(a,uint32(r<<2)+uint32(_consts[8]))
e=s
c: *_i32(a,uint32(l1))=e
t= *_i32(a,uint32(e)+4)
if t&64!=0{goto g
}
k=262
h: *_i32(a,uint32(l1)+8)=k
return 0
d:Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n==0{return-1
}
i:return 0
b: *_i32(a,uint32(l1)+8)=1
return 0
e:d=Fn11465(m,b,1,24)
a=m.M
o=m.ExcPending
if o!=0{goto i
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if b!=0{goto j
}
k:p=0
*_u8(a,uint32(b+j))=uint8(p)
e=d
goto c
j:base.MemoryCopy(m,j,g,b)
goto k
f:q= *(*int32)(unsafe.Add(a,_consts[9]))
e=q
goto c
g:k=6
goto h
}
func Fn1984(m*base.Module,l0 int32){a:=m.M
var b,i,j,c,q,k,r,s,l,d,n,t,f,e,g,u int32
var h,o,v,p,w int32
var x int64
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+12)
if i!=0{goto b
}
c:return
b:j=1
*_i32(a,uint32(b)+12)=i-j
c=Fn11470(m,j,16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
x=int64(*_u32(a,uint32(b)+4))
k=Fn1910(m,x)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c))=k
s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=s
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=l
if l!=0{goto d
}
e: *_i32(a,uint32(l0))=c
goto c
a:return
d:d=4
n=0
f:t= *_i32(a,uint32(b))
f=t+d
e=4
g= *_i32(a,uint32(f-e))
u= *_i32(a,uint32(f))
h=d+k
o= *_i32(a,uint32(f+e))
*_i32(a,uint32(h+e))=o
*_i32(a,uint32(h))=u
*_i32(a,uint32(h-e))=g
if o&65280!=0{goto g
}
h:p=n+1
w= *_i32(a,uint32(b)+8)
if uint32(p)<uint32(w){d=d+16
n=p
goto f
}
goto e
g:v= *_i32(a,uint32(g))
*_i32(a,uint32(g))=v+1
goto h
}
func Fn2168(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,x,y,z,A,l,B,c,d,f,n,j,g,C,o int32
var p,h,i,D,q,r,e,E,F,s,G,H,I,k,t int32
var u,v int64
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=0
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
y=Fn11538(m,x,8805266,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto d
}
e:m.G0=b+16
return
a:return
d:A= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(A-8))
u= *_i64(a,uint32(b)+8)
B=m.G0
c=B-16
m.G0=c
d= *_i32(a,uint32(l))
f=base.I32_wrap_i64(u)
n= *_i32(a,uint32(d)+12)
if uint32(n)<=uint32(f){goto b
}
j= *_i32(a,uint32(d)+8)
if j!=n{goto f
}
g:C= *_i32(a,uint32(d))
e=C+f<<5
c:if e==0{goto h
}
H=Fn2003(m,e,e+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=H
i:m.G0=c+16
if k!=0{goto j
}
t=1
k: *_i32(a,uint32(l1)+8)=t
goto e
b:e=0
goto c
l:if uint32(j)<=uint32(g){goto b
}
o= *_i32(a,uint32(d))
p=5
h=o+g<<(uint(p)%32)
i=g
m:D=int32(*_u8(a,uint32(h+8)))
if D!=0{goto n
}
q=i
o:r=h+32
if uint32(r)<uint32(o+j<<(uint(p)%32)){h=r
i=q
goto m
}
goto b
f:g= *_i32(a,uint32(d)+20)
if uint32(g)<=uint32(f){goto l
}
goto g
n:if f!=i{q=i+1
goto o
}
e=h
goto c
h:E= *_i32(a,uint32(l))
v=int64(*_u32(a,uint32(E)+12))
*_i64(a,uint32(c))=u
*_i64(a,uint32(c)+8)=v-1
F= *(*int32)(unsafe.Add(a,_consts[10]))
if v==0{goto p
}
s=9012659
q:Fn1920(m,F,s,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=0
goto i
p:s=9012897
goto q
j: *_i32(a,uint32(l1))=k
t=776
goto k
}
func Fn2215(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,b,n,o,p,g,c,q,r,s,h,d,i,t,u,e int32
var j,f,v,w,x,y,z,A,k,B int32
_=o
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+8)=l3
if l2!=0{goto b
}
c:m.G0=b+16
return
b:n= *_i32(a,uint32(b)+8)
o=Fn13849(m,b+12,l2,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if g!=0{goto d
}
k=0
e:Fn11415(m,k)
a=m.M
B=m.ExcPending
if B==0{goto c
}
a:return
d:c= *_i32(a,uint32(l0)+192)
q= *_i32(a,uint32(l0)+196)
if c!=q{goto f
}
s= *_i32(a,uint32(l0)+200)
h=1
if c!=0{goto g
}
d=h
h:i=Fn11467(m,s,d,24,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+196)=d
*_i32(a,uint32(l0)+200)=i
u= *_i32(a,uint32(l0)+192)
e=u
j=i
i: *_i32(a,uint32(l0)+192)=e+1
f=j+e*24
*_i64(a,uint32(f))=4295163903
v=Fn11471(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(f)+12)=v
x=Fn11471(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(f)+16)=x
z= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=z|2
A= *_i32(a,uint32(b)+12)
k=A
goto e
f:r= *_i32(a,uint32(l0)+200)
e=c
j=r
goto i
g:d=c<<(uint(h)%32)
goto h
}
func Fn2660(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,g,n,d,o,p,q,c,h,r,s,i,t int32
var e,f,u,v int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-240
m.G0=b
g= *_i32(a,uint32(l0)+12)
if g!=0{goto e
}
d=0
f:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+12)
m.T0[p].(func(*base.Module,int32,int32))(m,l0,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(l0))
if l1<0{goto g
}
u= *_i32(a,uint32(c)+104)
if d|base.B2i32(u<l1)!=0{goto b
}
*_i32(a,uint32(b)+16)=b+32
Fn2708(m,9740844,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+240
return
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(g)+164)
d=base.B2i32(n!=0)
goto f
a:return
g:h= *_i32(a,uint32(c)+108)
if h!=0{goto h
}
if d!=0{e=0
f=c
goto c
}
i: *_i32(a,uint32(b))=b+32
Fn2708(m,9740334,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i= *_i32(a,uint32(l0))
t= *_i32(a,uint32(i)+108)
e=t
f=i
c: *_i32(a,uint32(f)+108)=e+1
goto b
h:r= *_i32(a,uint32(c)+104)
if d|base.B2i32(r<3)==0{goto i
}
e=h
f=c
goto c
}
func Fn3040(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,i,j,d,k,e,l,f,n,g,o,p,q,r int32
h=m.G0
b=h-32
m.G0=b
if l0==0{goto a
}
switch l0-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
default:case 6:goto h
case 8:goto i
}
q= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b))=q
Fn10898(m,0,8,9537060,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
a:m.G0=b+32
return
i:Fn11511(m,3,9526658,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
h:g=0
Fn10898(m,g,2,8849462,g)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
e:f=0
Fn10898(m,f,2,9075260,f)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
f:e=0
Fn10898(m,e,8,8847873,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
g:d=0
Fn10898(m,d,8,8847919,d)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
d: *_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l2
Fn10898(m,0,2,9024425,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
c:c=0
Fn10898(m,c,2,8657051,c)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
}
func Fn3089(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,c,g,h,f,d,n,i,j,k,o,p,q,r,e int32
b=0
l=m.G0
c=l-16
m.G0=c
*_i32(a,uint32(l2))=b
*_i32(a,uint32(c)+12)=b
if l1<b{goto c
}
g=0
Fn35784(m,g,g,c+12,l0,l1,-1,l2)
a=m.M
h= *_i32(a,uint32(l2))
if base.B2i32(h!=15)&base.B2i32(h!= -124)!=0{e=b
goto a
}
f= *_i32(a,uint32(c)+12)
d=Fn11465(m,2,f,24)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
i=1
*_i32(a,uint32(d)+16)=f<<(uint(i)%32)
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=0
*_i32(a,uint32(l2))=j
k=d+20
Fn35784(m,k,f&2147483647+i,j,l0,l1,-1,l2)
a=m.M
o= *_i32(a,uint32(l2))
if 0<o{goto d
}
q= *_i32(a,uint32(c)+12)
r=0
*_u16(a,uint32(k+q<<1))=uint16(r)
e=d
a:m.G0=c+16
return e
c: *_i32(a,uint32(l2))=15
e=b
goto a
b:return 0
d:Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
e=b
goto a
}
func Fn3112(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-80
m.G0=b
*_i32(a,uint32(b)+76)=0
Fn9005(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8466513
Fn9007(m,2,b- -64)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+52)=9401800
*_i32(a,uint32(b)+48)=8742284
Fn9007(m,2,b+48)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+36)=9401800
*_i32(a,uint32(b)+32)=8742229
Fn9007(m,2,b+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn33588(m,b+76)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+76)
if l==0{goto d
}
b: *_i32(a,uint32(b)+4)=9432921
*_i32(a,uint32(b))=8741939
Fn9007(m,2,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn9008(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11006(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=8742210
Fn9007(m,2,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn3174(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,r,b,s,i,t,c,u,j,v,w,x,k,l,y,z int32
var A,n,o,B,C,D,p,q,d,e,f,g,E int32
var F,G int64
h=0
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=4{goto f
}
c=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==4{goto g
}
j=1
v=Fn11526(m,c,b+8,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
d=0
e=c
f=j
g=9
c:Fn11503(m,g,f,0,d,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h:m.G0=b+16
return
f:i=4
Fn11502(m,i,i)
a=m.M
t=m.ExcPending
if t==0{d=0
e=h
f=h
g=1
goto c
}
a:return
b:x=int32(*_u8(a,uint32(l0)+72))
if x!=6{goto i
}
j:A=int32(*_u8(a,uint32(l0)+88))
if A!=6{goto k
}
d:G= *_i64(a,uint32(b)+8)
Fn3175(m,l1,l0+16,G,l0+96)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
g:F= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=F
goto b
e:d=4
e=p
f=q
g=9
goto c
i:k=2
l=l0- -64
y=Fn11520(m,l,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{p=l
q=k
goto e
}
goto j
k:n=3
o=l0+80
B=Fn11520(m,o,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{p=o
q=n
goto e
}
goto d
goto d
}
func Fn3183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,d,k,l,n,g,o,b,p,q,r,s,t,u,v,w int32
var h,c,x,e,f,y,i,z int32
j=m.G0
d=j-16
m.G0=d
k= *_i32(a,uint32(l2)+28)
if k!=0{goto d
}
Fn3105(m,l0+48)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l1==0{goto e
}
g=Fn35008(m,l1,l0+52)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b= *_i32(a,uint32(l0)+52)
if 0<b{goto f
}
e=Fn37997(m,g)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
i=f+20
if e!=0{goto g
}
h: *_i32(a,uint32(l3)+8)=262
*_i32(a,uint32(l3))=f
z=0
*_u8(a,uint32(e+i))=uint8(z)
c:m.G0=d+16
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto c
}
b:return
e: *_i32(a,uint32(l3)+8)=1
goto c
f:if uint32(b)<=31{goto i
}
if uint32(b+128)<=8{goto j
}
if uint32(b-65536)<=34{goto k
}
if uint32(b-65792)<=32{goto l
}
if uint32(b-66048)<=13{goto m
}
if uint32(b-66304)<=21{goto n
}
if uint32(b-66560)<=8{goto o
}
if b&-2==66816{goto p
}
h=9160398
q:c=h
a: *_i32(a,uint32(d)+8)=c
*_i64(a,uint32(d))=base.I64_extend_i32_u(b)
Fn3176(m,l0,b,8628445,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l3)+8)=2
goto c
i:p= *_i32(a,uint32(b<<2)+uint32(_consts[12]))
c=p
goto a
j:q= *_i32(a,uint32(b<<2)+uint32(_consts[13]))
c=q
goto a
k:r= *_i32(a,uint32(b<<2)+uint32(_consts[14]))
c=r
goto a
l:s= *_i32(a,uint32(b<<2)+uint32(_consts[15]))
c=s
goto a
m:t= *_i32(a,uint32(b<<2)+uint32(_consts[16]))
c=t
goto a
n:u= *_i32(a,uint32(b<<2)+uint32(_consts[17]))
c=u
goto a
o:v= *_i32(a,uint32(b<<2)+uint32(_consts[18]))
c=v
goto a
p:w= *_i32(a,uint32(b<<2)+uint32(_consts[19]))
h=w
goto q
g:base.MemoryCopy(m,i,g,e)
goto h
}
func Fn3200(m*base.Module,l0 int32)int32{a:=m.M
var aD,aE,b,aF,h,aG,A,n,v,aH,B,aI,aJ,C,o,D int32
var aK,i,j,E,aL,w,F,G,aM,H,aN,I,J,K,p,L int32
var q,N,O,P,Q,R,S,c,d,T,U,V,W,X,Y,Z int32
var aa,ab,ac,aO,aP,aQ,ad,aR,aS,x,aT,r,y,aU,ae,aV int32
var aW,af,s,ag,aX,k,l,ah,aY,z,ai,aj,aZ,ak,a0,al int32
var am,an,t,ao,u,ap,aq,ar,as,at,au,e,f,av,aw,ax int32
var ay,az,aA,aB,aC int32
var g,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int64
var bg,bh,bi,bj,bk int64
aD= *_i32(a,uint32(l0)+24)
aE= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(aD-int32(uint32(aE^-1)>>30)&1)<<4+104)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=0
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
h=b+56
Fn13598(m,h,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
A=0
*_i32(a,uint32(h)+24)=A
n= *_i32(a,uint32(l0)+24)
if n==A{goto b
}
v=b+88
aH=int32(*_u8(a,uint32(l0)+19))
if aH&2==0{goto d
}
B= *_i32(a,uint32(l0)+216)
if B==0{goto d
}
aI= *(*int32)(unsafe.Add(a,_consts[0]))
aJ= *_i32(a,uint32(aI+B))
C=aJ
f:o= *_i32(a,uint32(C))
D=o+n<<4
aK=int32(*_u8(a,uint32(l0)))
if aK!=1{goto g
}
K=n&3
if K!=0{goto h
}
R=v
S=o
i:if uint32((n-1)&268435455)<3{goto b
}
c=R
d=S
j:a3= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=a3
a4= *_i64(a,uint32(d))
*_i64(a,uint32(c))=a4
T=24
a5= *_i64(a,uint32(d+T))
*_i64(a,uint32(c+T))=a5
U=16
a6= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=a6
V=40
a7= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=a7
W=32
a8= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=a8
X=48
a9= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=a9
Y=56
ba= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=ba
Z= -64
aa=d-Z
if aa!=D{c=c-Z
d=aa
goto j
}
b:ab=b+48
if ab!=0{goto k
}
ac=27981276
l: *_i64(a,uint32(ac))=0
aO= *_i32(a,uint32(b)+72)
aP=Fn13250(m,aO+48,8812772,11)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+8)=aP
*_i32(a,uint32(b)+24)=0
ad= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+16)=ad
aR=Fn13250(m,ad+48,8812784,13)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+28)=aR
x=0
*_i32(a,uint32(b)+44)=x
aT= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+36)=aT
*_i32(a,uint32(h)+24)=x
r= *_i32(a,uint32(l0)+24)
if r==x{goto c
}
y=b+88
aU=int32(*_u8(a,uint32(l0)+19))
if aU&2==0{goto e
}
ae= *_i32(a,uint32(l0)+216)
if ae==0{goto e
}
aV= *(*int32)(unsafe.Add(a,_consts[0]))
aW= *_i32(a,uint32(aV+ae))
af=aW
m:s= *_i32(a,uint32(af))
ag=s+r<<4
aX=int32(*_u8(a,uint32(l0)))
if aX!=1{goto n
}
an=r&3
if an!=0{goto o
}
at=y
au=s
p:if uint32((r-1)&268435455)<3{goto c
}
e=at
f=au
q:bd= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=bd
be= *_i64(a,uint32(f))
*_i64(a,uint32(e))=be
av=24
bf= *_i64(a,uint32(f+av))
*_i64(a,uint32(e+av))=bf
aw=16
bg= *_i64(a,uint32(f+aw))
*_i64(a,uint32(e+aw))=bg
ax=40
bh= *_i64(a,uint32(f+ax))
*_i64(a,uint32(e+ax))=bh
ay=32
bi= *_i64(a,uint32(f+ay))
*_i64(a,uint32(e+ay))=bi
az=48
bj= *_i64(a,uint32(f+az))
*_i64(a,uint32(e+az))=bj
aA=56
bk= *_i64(a,uint32(f+aA))
*_i64(a,uint32(e+aA))=bk
aB= -64
aC=f-aB
if aC!=ag{e=e-aB
f=aC
goto q
}
c:return h
a:return 0
d:C=l0+32
goto f
g:i=v
j=o
r:E=4
aL= *_i32(a,uint32(j+E))
w= *_i32(a,uint32(j))
F=8
G= *_i32(a,uint32(j+F))
*_i32(a,uint32(i+F))=G
*_i32(a,uint32(i+E))=aL
*_i32(a,uint32(i))=w
if G&65280!=0{goto s
}
t:H=12
aN= *_i32(a,uint32(j+H))
*_i32(a,uint32(i+H))=aN
I=16
J=j+I
if J!=D{i=i+I
j=J
goto r
}
goto b
s:aM= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aM+1
goto t
h:p=v
L=K
q=o
u:a1= *_i64(a,uint32(q)+8)
*_i64(a,uint32(p)+8)=a1
a2= *_i64(a,uint32(q))
*_i64(a,uint32(p))=a2
N=16
O=p+N
P=q+N
Q=L-1
if Q!=0{p=O
L=Q
q=P
goto u
}
R=O
S=P
goto i
k:ac=ab
goto l
e:af=l0+32
goto m
n:k=y
l=s
v:ah=4
aY= *_i32(a,uint32(l+ah))
z= *_i32(a,uint32(l))
ai=8
aj= *_i32(a,uint32(l+ai))
*_i32(a,uint32(k+ai))=aj
*_i32(a,uint32(k+ah))=aY
*_i32(a,uint32(k))=z
if aj&65280!=0{goto w
}
x:ak=12
a0= *_i32(a,uint32(l+ak))
*_i32(a,uint32(k+ak))=a0
al=16
am=l+al
if am!=ag{k=k+al
l=am
goto v
}
goto c
w:aZ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aZ+1
goto x
o:t=y
ao=an
u=s
y:bb= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=bb
bc= *_i64(a,uint32(u))
*_i64(a,uint32(t))=bc
ap=16
aq=t+ap
ar=u+ap
as=ao-1
if as!=0{t=aq
ao=as
u=ar
goto y
}
at=aq
au=ar
goto p
}
func Fn3209(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,c,f,r,s,g int32
var t,h,u,v,w int32
var x int64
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
n= *(*int32)(unsafe.Add(a,_consts[20]))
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
f=c-32
Fn3096(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c-24))
if s==0{goto e
}
h=c-28
u= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[21]))=u
v= *_i32(a,uint32(h))
if 0<v{goto f
}
x=int64(*_i32(a,uint32(c-20)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=x
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:g=0
Fn13876(m,g,8656298,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,f,9472967)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3210(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,c,f,r,s,g int32
var t,h,u,v,w int32
var x int64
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
n= *(*int32)(unsafe.Add(a,_consts[20]))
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
f=c-32
Fn3096(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c-24))
if s==0{goto e
}
h=c-28
u= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[21]))=u
v= *_i32(a,uint32(h))
if 0<v{goto f
}
x=int64(*_i32(a,uint32(c-16)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=x
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:g=0
Fn13876(m,g,8656298,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,f,9473001)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3327(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,j,b,k,l,n,o,f,p,q,r,c,g,s,h,i int32
var t,d,u,v,w,x int32
var y float64
e=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=e
Fn3096(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto c
}
f=0
d:p=Fn11539(m,l,f,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(r))
g=c-16
Fn3096(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(c-8))
if h==0{goto e
}
d=c-12
y=Fn31681(m,h,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[21]))=v
w= *_i32(a,uint32(d))
if 0<w{goto f
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=y
b:m.G0=b+16
return
a:return
c:f=l0+16
goto d
e:i=0
Fn13876(m,i,8684739,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,g,8931425)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3344(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,b,k,l,n,o,e,p,q,r,c,f,s,g,h int32
var t,u,i,v,w,x int32
d=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto c
}
e=0
d:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(r))
f=c-16
Fn3096(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(c-8))
if g==0{goto e
}
u=int32(*_u16(a,uint32(g)+141))
i=c-12
v= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[21]))=v
w= *_i32(a,uint32(i))
if 0<w{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(int32(uint32(u)>>3)&15)
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:h=0
Fn13876(m,h,8684739,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,f,9059163)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3350(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,b,k,l,n,o,e,p,q,r,c,f,s,g,h int32
var t,u,i,v,w,x int32
d=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto c
}
e=0
d:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(r))
f=c-16
Fn3096(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(c-8))
if g==0{goto e
}
u=int32(*_u8(a,uint32(g)+143))
i=c-12
v= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[21]))=v
w= *_i32(a,uint32(i))
if 0<w{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(u)
b:m.G0=b+16
return
a:return
c:e=l0+16
goto d
e:h=0
Fn13876(m,h,8684739,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,f,9059163)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3352(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,c,o,p,q,r,d,s,t,u,e,f,v int32
var g,h,w,i,x,y,j,z,A,B int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
c=0
*_i32(a,uint32(b)+12)=c
Fn3096(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+12
if q==8{goto d
}
d=0
e:s=Fn11539(m,p,d,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(u))
f=e-16
Fn3096(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g= *_i32(a,uint32(e-8))
if g==0{goto f
}
i= *_i32(a,uint32(g)+136)
x= *_i32(a,uint32(i))
y= *_i32(a,uint32(x)+48)
j=m.T0[y].(func(*base.Module,int32)int32)(m,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j==0{goto g
}
Fn3282(m,j,l1,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:d=l0+16
goto e
f:h=0
Fn13876(m,h,8684739,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn3102(m,f,7,8927279)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3448(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,e,n,f,o,p,q,g,r,d,h,s,t int32
var u,v,w,x,y,c,z int32
var i int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-16
m.G0=b
e= *_i32(a,uint32(l0)+28)
if uint32(e)<=1{goto d
}
Fn11502(m,0,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:if e!=0{goto e
}
f:f=0
*_i32(a,uint32(l0)+28)=f
Fn3096(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
if p!=0{goto g
}
g= *_i32(a,uint32(l0)+16)
Fn3096(m,g-40)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= *_i32(a,uint32(g-32))
if d==0{goto h
}
t= *_i32(a,uint32(d))
u= *_i32(a,uint32(t+52))
v=m.T0[u].(func(*base.Module,int32)int32)(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(v)
goto b
i:i=4294967368
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+8)=i
Fn3449(m,b,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
e:n=int32(*_u8(a,uint32(l0)+56))
if n!=1{goto i
}
goto f
a:return
g:Fn11501(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
h:h=0
Fn13876(m,h,8641601,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn3709(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,e,f,q,r,s,t,g,u int32
var c,d,v,h,w int32
_=r
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
k= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+8
l=Fn11538(m,j,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto b
}
o= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(o))
e= *_i32(a,uint32(p-24))
if e==0{goto c
}
r=Fn35998(m,e,49,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+12)
g=Fn35913(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
w=0
*_u8(a,uint32(c+h))=uint8(w)
b:m.G0=b+16
return
a:return
c:f=0
Fn13876(m,f,9048938,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
d:base.MemoryCopy(m,h,g,c)
goto e
}
func Fn3763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,l,f,c,A,d,n,e,B,o,C,p,D,q,g int32
var h,r,s,i,t,u,E,v,w,x,y,z,j int32
b=0
if l1!=0{goto a
}
j=0
b:return(j^int32(uint32(j)>>11))*32769
a:k=l1&3
if 4<=uint32(l1){goto c
}
r=b
s=b
d:i=l0+s
t=r
u=k
e:E=int32(*_u8(a,uint32(i)))
v=(t+E)*1025
w=int32(uint32(v)>>6)^v
x=1
y=u-x
if y!=0{i=i+x
t=w
u=y
goto e
}
z=w
f:j=z*9
goto b
c:l=b
f=b
g:c=l0+f
A=int32(*_u8(a,uint32(c)))
d=1025
n=(l+A)*d
e=6
B=int32(*_u8(a,uint32(c+1)))
o=(int32(uint32(n)>>(uint(e)%32))^n+B)*d
C=int32(*_u8(a,uint32(c+2)))
p=(int32(uint32(o)>>(uint(e)%32))^o+C)*d
D=int32(*_u8(a,uint32(c+3)))
q=(int32(uint32(p)>>(uint(e)%32))^p+D)*d
g=int32(uint32(q)>>(uint(e)%32))^q
h=f+4
if l1&-4!=h{l=g
f=h
goto g
}
if k==0{z=g
goto f
}
r=g
s=h
goto d
}
func Fn3867(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,j,k,l,n,o,p,q,f,r,s,t,u,v int32
var c,w,x,y,d,e,z,A,B,C,b,D int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j=1
*_u8(a,uint32(l2)+49)=uint8(j)
k= *_i32(a,uint32(l2)+4)
if k!=2682{goto d
}
n= *_i32(a,uint32(l2)+16)
o=int32(*_u8(a,uint32(l2)+51))
p= *_i32(a,uint32(l2)+28)
q= *_i32(a,uint32(p)+4)
f=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,n,o)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f!=0{goto e
}
s=0
*_u8(a,uint32(l2)+49)=uint8(s)
t= *_i32(a,uint32(l0))
Fn3908(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
c=Fn3907(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto f
}
d= *_i32(a,uint32(l0)+20)
e=d-52
*_i32(a,uint32(l0)+20)=e
z= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(z){goto g
}
A= *_i32(a,uint32(d-44))
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=B
b:D=m.G0
m.G0=D+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+108)=l
b=l0+48
goto b
a:return 0
e: *_i32(a,uint32(l0)+164)=f
b=0
goto b
f:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+52)
*_i32(a,uint32(l0)+164)=y
b=0
goto b
g: *_i32(a,uint32(d-48))=2718
b=c
goto b
}
func Fn4245(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,f,d,l,n,t,u,v,g,o,p,c,w,x,y int32
var z,q,h,i,r,e,A,s,j int32
k= *_i32(a,uint32(l0)+52)
b=l2-l1
if b!=0{goto a
}
b:p=k+b
c:c=p
d:if c==0{goto e
}
y=int32(*_u8(a,uint32(c)))
if y==0{goto f
}
q= *_i32(a,uint32(l0)+72)
h= *_i32(a,uint32(l0)+68)
if uint32(q)<uint32(h+b){goto g
}
j=h
h:if b!=0{goto i
}
j: *_i32(a,uint32(l0)+52)=c
*_i32(a,uint32(l0)+68)=b+j
return l2
a:f=l1
d=k
l=b
k:n=int32(*_u8(a,uint32(d)))
if n==0{p=d
goto c
}
t=int32(*_u8(a,uint32(n)+uint32(_consts[24])))
u=int32(*_u8(a,uint32(f)))
v=int32(*_u8(a,uint32(u)+uint32(_consts[24])))
if t!=v{goto l
}
g=1
o=l-g
if o!=0{f=f+g
d=d+g
l=o
goto k
}
goto b
l:c=0
goto d
e:w= *_i32(a,uint32(l0)+44)
Fn3912(m,w,l1,18)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l0))=3153
return l1
}
m:return 0
f: *_i32(a,uint32(l0))=3173
z= *_i32(a,uint32(l0)+52)
return l1+(c-z)
n: *_i32(a,uint32(l0)+124)=2
return l2
g:i= *_i32(a,uint32(l0)+64)
r=b+q-i+4096
e=Fn4328(m,i,r)
a=m.M
A=m.ExcPending
if A!=0{goto m
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto n
}
*_i32(a,uint32(l0)+72)=e+r
s=e+(h-i)
*_i32(a,uint32(l0)+68)=s
j=s
goto h
i:base.MemoryCopy(m,j,l1,b)
goto j
}
func Fn4615(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,c,k,f,l,n,o,d,p,q,r,s,t,u int32
var v,w,x,y,z,A,e,g,B,C,D,b,E int32
_=l
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
c= *_i32(a,uint32(l0)+32)
if c!=0{goto e
}
f:o=int32(*_u8(a,uint32(l0)+29))
if o!=0{goto g
}
c:e=0
*_i32(a,uint32(l0)+28)=e
g= *_i32(a,uint32(l0)+20)
if g==e{b=e
goto b
}
B= *_i32(a,uint32(l0)+24)
C=m.T0[g].(func(*base.Module,int32)int32)(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=C
b:E=m.G0
m.G0=E+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:if uint32(c-65377)<=62{goto h
}
f=c
i: *_i32(a,uint32(l0)+8)=3361
l=Fn4614(m,f,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+8)=3362
goto f
h:k=int32(*_u8(a,uint32(c)+uint32(_consts[25])))
f=k|12288
goto i
a:return 0
g:d= -1
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+16)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,27,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<0{b=d
goto b
}
t= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(l0)+16)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,40,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<0{b=d
goto b
}
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+16)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,66,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{b=d
goto b
}
goto c
goto c
}
func Fn4770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,i,d,j,k,e,l,f,n,o,p,q,r,s,t,u int32
var b,v,c,g,w int32
h=int32(*_u8(a,uint32(l5)))
if h==1{goto b
}
b= *_i32(a,uint32(l2))
v= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l5)+4)
g= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+8)=g
*_i32(a,uint32(c)+4)=v
*_i32(a,uint32(c))=b
if g&65280!=0{goto c
}
d:return 0
b:i=int32(*_u8(a,uint32(l2)+9))
if i!=0{goto e
}
f:k=int32(*_u8(a,uint32(l3)+9))
if k!=0{goto g
}
h:f= *_i32(a,uint32(l5)+4)
n=Fn13254(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=n
p= *_i32(a,uint32(l5)+4)
Fn11557(m,p,8884994,5,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l5)+4)
Fn11557(m,r,8603347,3,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l5)+4)
Fn11550(m,t,8577833,5,base.I64_extend_i32_u(int32(uint32(l4)>>16)))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:d= *_i32(a,uint32(l2))
j= *_i32(a,uint32(d))
*_i32(a,uint32(d))=j+1
goto f
g:e= *_i32(a,uint32(l3))
l= *_i32(a,uint32(e))
*_i32(a,uint32(e))=l+1
goto h
a:return 0
c:w= *_i32(a,uint32(b))
*_i32(a,uint32(b))=w+1
goto d
}
func Fn4835(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,o,d,p,e,q,f,g,r,h,s,i,c,t,u int32
var j,v,w,x,k,y,l,z int32
_=w
n=m.G0
b=n-48
m.G0=b
if l1!=0{goto c
}
d=255
d:if l1!=0{goto e
}
e=255
f:if l1!=0{goto g
}
f=255
h: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=d
g=Fn13852(m,0,9095149,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l1!=0{goto i
}
h=0
j:if l1!=0{goto k
}
i=0
l: *_i32(a,uint32(b)+4)=i&65535
*_i32(a,uint32(b))=h
c=Fn13852(m,0,9094969,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+32)=g
u= *_i32(a,uint32(g)+4)
if u&64!=0{goto m
}
j=262
n: *_i32(a,uint32(b)+40)=j
v= *_i32(a,uint32(l2))
w=Fn13284(m,v,c,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k= *_i32(a,uint32(c)+4)
if k&64!=0{goto b
}
y= *_i32(a,uint32(c))
l=y-1
*_i32(a,uint32(c))=l
if l!=0{goto b
}
if k&128!=0{goto o
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+48
return 0
c:o=int32(*_u8(a,uint32(l1)+92))
d=o
goto d
e:p=int32(*_u8(a,uint32(l1)+94))
e=p
goto f
g:q=int32(*_u8(a,uint32(l1)+93))
f=q
goto h
a:return 0
i:h=l1+16540
goto j
k:s=int32(*_u16(a,uint32(l1)+16))
i=s
goto l
m:j=6
goto n
o:Fn38023(m,c)
a=m.M
goto b
}
func Fn4965(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,e,q,c,d,r,f int32
var s int32
g=m.G0
b=g-16
m.G0=b
h=int32(*_u8(a,uint32(l0)+24))
if h==8{goto d
}
k= *_i32(a,uint32(l0)+28)
l= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+12
n=Fn11538(m,k,9602952,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(l0)+28)
if p==0{goto c
}
e=0
Fn10898(m,e,8192,9041570,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c:c=Fn37997(m,9432956)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
s=0
*_u8(a,uint32(c+f))=uint8(s)
b:m.G0=b+16
return
d:i= *_i32(a,uint32(l0)+28)
if i==0{goto c
}
Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:base.MemoryCopy(m,f,int32(9432956),c)
goto f
}
func Fn4995(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,e,n,o,p,c,d,q,r,s int32
var t,u,v,w,x,f,y,z,A,B int32
_=A
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+32)=b+44
if k==8{goto d
}
e=0
e:n=Fn11539(m,j,e,9242667,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(p))
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
t= *_i32(a,uint32(d)+8)
if uint32(t)<=1{goto g
}
x= *_i32(a,uint32(d))
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(f)+4)
z= *_i32(a,uint32(y)+32)
A=m.T0[z].(func(*base.Module,int32)int32)(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:e=l0+16
goto e
a:return
f:q= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b))=r
Fn13876(m,0,9048228,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:u= *_i32(a,uint32(c)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+16)=v
Fn13876(m,0,9022407,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn5060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,d,e,f,p,q,r,s,g,h,t,i,j int32
var u,v,w,k,x,y,z,A,b int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
c=o-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto d
}
e:f= -1
if l2!=0{b=f
goto a
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c))=q
Fn13876(m,0,9048228,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=f
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:s= *_i32(a,uint32(d)+8)
if s==0{goto g
}
i= *_i32(a,uint32(e))
if i==0{goto h
}
k= *_i32(a,uint32(i))
x= *_i32(a,uint32(k)+864)
y= *_i32(a,uint32(x)+68)
z=m.T0[y].(func(*base.Module,int32)int32)(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(z)
b=0
goto a
d:e= *_i32(a,uint32(d))
if e!=0{goto f
}
goto e
b:return 0
g:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=g
goto a
h:j= -1
if l2!=0{b=j
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c)+16)=v
Fn13876(m,0,9022407,c+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=j
goto a
}
func Fn5063(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,d,e,f,p,q,r,s,g,h,t,i,j int32
var u,v,w,k,x,y,z,A,b int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
c=o-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto d
}
e:f= -1
if l2!=0{b=f
goto a
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c))=q
Fn13876(m,0,9048228,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=f
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:s= *_i32(a,uint32(d)+8)
if uint32(s)<=1{goto g
}
i= *_i32(a,uint32(e))
if i==0{goto h
}
k= *_i32(a,uint32(i))
x= *_i32(a,uint32(k)+864)
y= *_i32(a,uint32(x)+132)
z=m.T0[y].(func(*base.Module,int32)int32)(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(z)
b=0
goto a
d:e= *_i32(a,uint32(d))
if e!=0{goto f
}
goto e
b:return 0
g:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=g
goto a
h:j= -1
if l2!=0{b=j
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c)+16)=v
Fn13876(m,0,9022407,c+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=j
goto a
}
func Fn5070(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,d,e,f,p,q,r,s,g,h,t,i,j int32
var u,v,w,k,x,y,z,A,b int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
c=o-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto d
}
e:f= -1
if l2!=0{b=f
goto a
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c))=q
Fn13876(m,0,9048228,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=f
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:s= *_i32(a,uint32(d)+8)
if uint32(s)<=1{goto g
}
i= *_i32(a,uint32(e))
if i==0{goto h
}
k= *_i32(a,uint32(i))
x= *_i32(a,uint32(k)+864)
y= *_i32(a,uint32(x)+104)
z=m.T0[y].(func(*base.Module,int32)int32)(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(z)
b=0
goto a
d:e= *_i32(a,uint32(d))
if e!=0{goto f
}
goto e
b:return 0
g:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=g
goto a
h:j= -1
if l2!=0{b=j
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c)+16)=v
Fn13876(m,0,9022407,c+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=j
goto a
}
func Fn5072(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,d,e,f,p,q,r,s,g,h,t,i,j int32
var u,v,w,k,x,y,z,A,b int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
c=o-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto d
}
e:f= -1
if l2!=0{b=f
goto a
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c))=q
Fn13876(m,0,9048228,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=f
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:s= *_i32(a,uint32(d)+8)
if uint32(s)<=1{goto g
}
i= *_i32(a,uint32(e))
if i==0{goto h
}
k= *_i32(a,uint32(i))
x= *_i32(a,uint32(k)+864)
y= *_i32(a,uint32(x)+128)
z=m.T0[y].(func(*base.Module,int32)int32)(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(z)
b=0
goto a
d:e= *_i32(a,uint32(d))
if e!=0{goto f
}
goto e
b:return 0
g:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=g
goto a
h:j= -1
if l2!=0{b=j
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c)+16)=v
Fn13876(m,0,9022407,c+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=j
goto a
}
func Fn5383(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var d,k,l,n,o,p,q,r,s,t,u,v,w,g,e,h int32
var x,y,f,i,z,c,A,B,C,D,E,F,j,b int32
var G int64
d=0
k=int32(*_u16(a,uint32(l0)+14))
if k&33!=1{b=d
goto a
}
l=Fn5377(m,l0,4)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{b=d
goto a
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+8)
q=m.T0[p].(func(*base.Module,int32,int32,int64)int32)(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{b=d
goto a
}
s= *_i32(a,uint32(l0)+28)
if s==0{goto e
}
d:v=Fn5377(m,l0,5)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{b=d
goto a
}
g=1
e= *_i32(a,uint32(l0)+24)
if e==0{b=g
goto a
}
h= *_i32(a,uint32(e)+20)
if h==0{b=g
goto a
}
x= *_i32(a,uint32(e)+8)
y= *_i32(a,uint32(e)+16)
f=y
i=h
f:z=int32(*_u8(a,uint32(f+8)))
if z==0{goto c
}
c= *_i32(a,uint32(f))
G= *_i64(a,uint32(c)+32)
if G<0{goto c
}
A=int32(*_u8(a,uint32(c)+8))
if A!=10{goto c
}
B= *_i32(a,uint32(c))
Fn13803(m,B+8)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(c)+32)
Fn5384(m,l0,D+8,E,c- -64)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c:j=i-1
if j!=0{f=f+(32-x<<2&16)
i=j
goto f
}
b=g
a:return b
b:return 0
e:t=Fn5373(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{b=d
goto a
}
goto d
goto d
}
func Fn5402(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,c,f,g,k,l,n,d,o,p,q,e,r int32
var s,t,u,v,w,x int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
f=c-32
g= *_i32(a,uint32(f))
if g==0{goto e
}
d=c-96
o= *_i32(a,uint32(d))
p= *_i32(a,uint32(o)+36)
if p==0{goto f
}
e=c-88
r=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(e)+4)=uint16(r)
s= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(e))=s
t=Fn5403(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto g
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
e:k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l+20
Fn13876(m,0,9022203,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:Fn5342(m,g,d,9424061,8541701)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:v=Fn37990(m,e,9432357)
a=m.M
if v!=0{goto h
}
c: *_i32(a,uint32(l1)+8)=2
goto b
h:w= *_i32(a,uint32(f))
Fn5343(m,w,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn5541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,f,g,k,h,w,x,y,c,l,z,A,n,B,o,C int32
var p,q,d,D,r,i,b,E,F,s,G,H,I,J,K,t int32
var L,j int32
var e,N,O,P,Q,u int64
v=m.G0
f=v-16
m.G0=f
g= *_i32(a,uint32(l0)+4)
k=1
h=Fn11470(m,k,12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(h))=g
*_i32(a,uint32(l2))=23287516
x=int32(*_u16(a,uint32(l2)+14))
y=x|12
*_u16(a,uint32(l2)+14)=uint16(y)
if l3==0{goto b
}
c= *_i32(a,uint32(l3))
e=10
l=0
z=int32(*_u8(a,uint32(c)+8))
if z&4!=0{goto g
}
o= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(o+(C|base.I32_wrap_i64(e))<<2))
if p== -1{i=l
goto c
}
q=p
h:d=q+o
O= *_i64(a,uint32(d)+16)
if O!=e{goto d
}
D= *_i32(a,uint32(d)+24)
if D!=0{goto d
}
b=d
e:if b==0{goto b
}
E=int32(*_u8(a,uint32(b)+8))
if E==4{goto i
}
Q=Fn13641(m,b,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
u=Q
j:if u==0{goto b
}
*_i32(a,uint32(g)+12)=1
s=0
Fn5529(m,l0,s,9124219,187)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=s
f:m.G0=f+16
return j
a:return 0
b:H= *_i32(a,uint32(g))
I= *_i32(a,uint32(l1)+16)
J=Fn22908(m,H,l1+20,I,h+4,f+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{j=k
goto f
}
t=0
Fn5529(m,l0,t,9124219,196)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=t
goto f
c:b=i
goto e
g:N=int64(*_u32(a,uint32(c)+20))
if uint64(e)<uint64(N){goto k
}
l:b=0
goto e
k:A= *_i32(a,uint32(c)+16)
n=A+base.I32_wrap_i64(e)<<4
B=int32(*_u8(a,uint32(n)+8))
if B!=0{i=n
goto c
}
goto l
m:i=l
goto c
d:r= *_i32(a,uint32(d)+12)
if r!= -1{q=r
goto h
}
goto m
i:P= *_i64(a,uint32(b))
u=P
goto j
}
func Fn5666(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,o,z,c,A,d,b,B,i,e,C,p,D,j,k,q int32
var r,s,f,t,g,u,E,l,h,v,F,G,n,H,I,J int32
var K,L,w,x int32
y= *_i32(a,uint32(l0)+28)
if y!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[30]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto e
}
n=b
f:if n==0{goto g
}
I= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
d:o=1
Fn11502(m,o,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
h:Fn36614(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if h==0{goto i
}
L= *_i32(a,uint32(h)+256)
w=L
j:if w==1{goto k
}
x=3
l: *_i32(a,uint32(l1)+8)=x
return
e:i= *_i32(a,uint32(d))
if b==0{l=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{l=i
goto c
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto m
}
s=e
n:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto b
}
if f!=0{s=f
goto n
}
g=t
b:u=g
o:if u==0{goto p
}
E= *_i32(a,uint32(d))
l=E
c:h= *_i32(a,uint32(l-16))
if h!=0{goto h
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
p:G= *(*int32)(unsafe.Add(a,_consts[30]))
n=G
goto f
m:p= *_i32(a,uint32(e)+312)
if p==0{goto q
}
D= *_i32(a,uint32(e)+328)
j=D
k=p-1
r:q= *_i32(a,uint32(j))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if k!=0{j=j+4
k=k-1
goto r
}
g=r
goto b
q:u=0
goto o
g:Fn11503(m,9,1,0,18,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
i:w=1
goto j
k:x=2
goto l
}
func Fn5938(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,d,k,l,e,n,o,f,p,q,r,g,c,h,s int32
var t,i,u,v,w,x int32
var y int64
_=v
j=m.G0
b=j-16
m.G0=b
d=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=d
Fn13263(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= *_i32(a,uint32(l0))
if e!=0{goto c
}
Fn11551(m,l1,8939413,4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d:f= *_i32(a,uint32(l0)+4)
if f!=0{goto e
}
Fn11551(m,l1,8996763,6)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f:r= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(r))
if g!=0{goto g
}
b:u= *_i32(a,uint32(l1))
v=Fn13293(m,u,8557807,7,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
y=int64(*_u32(a,uint32(l0)+8))
Fn11550(m,l1,9019853,3,y)
a=m.M
x=m.ExcPending
if x==0{m.G0=b+16
return
}
a:return
c:Fn11555(m,l1,8939413,4,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto d
e:Fn11555(m,l1,8996763,6,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto f
g:c=4
h=g
h:Fn11571(m,b,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(t+c))
if i!=0{c=c+4
h=i
goto h
}
goto b
goto b
}
func Fn5946(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,f,u,d,v,w,g,h,x,i,e,y,z int32
var j,A,B,k,l,n,o,p,q,r,C int32
var D int64
c=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto f
}
g=1
h=Fn11520(m,d,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h!=0{i=h
goto b
}
k=d
l=g
n=4
g:o=k
p=n
q=l
r=9
h:Fn11503(m,r,q,0,p,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:m.G0=b+16
return
d:if y==0{goto i
}
*(*int32)(unsafe.Add(a,_consts[11]))=63
*_i32(a,uint32(l1)+8)=2
goto c
e:f=2
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{o=c
p=c
q=c
r=1
goto h
}
a:return
b:e=l0- -64
y= *_i32(a,uint32(i)+16)
z=int32(*_u8(a,uint32(l0)+72))
if z==4{goto j
}
j=2
A=Fn11526(m,e,b+8,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto d
}
k=e
l=j
n=0
goto g
f:w= *_i32(a,uint32(d))
i=w
goto b
j:D= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=D
goto d
i: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn5963(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,c,e,l,n,o,f,p,q,d,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
_,_=y,G
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto e
}
c= *_i32(a,uint32(l0)+16)
e=c-8
l= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(l){goto f
}
f= *_i32(a,uint32(c)+24)
if f!=0{d=f
goto c
}
p=Fn13538(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=p
c:r=Fn13279(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
t= *_i32(a,uint32(e))
u= *_i32(a,uint32(t)+12)
if u==0{goto b
}
v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=v
x= *_i32(a,uint32(l1))
y=Fn13291(m,x,8585909,8,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c-4))
B= *_i32(a,uint32(b))
C= *_i32(a,uint32(e))
D= *_i32(a,uint32(C)+12)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,A,B)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
G=Fn11970(m,0,9062412,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
f:n=Fn13497(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
goto c
}
func Fn6044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,i,e,r,f,s,t,j,u,k,l,n,v,g,h int32
var w,o,x,y,c,p,q,z,A int32
_=s
b= *(*int32)(unsafe.Add(a,_consts[31]))
if b!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[32]))
if g!=0{goto d
}
y= *(*int32)(unsafe.Add(a,_consts[33]))
c=y
a:if c==0{goto e
}
p=16384
if uint32(p)<=uint32(l1){goto f
}
q=l1
g:z=Fn37951(m,l0,1,q,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return z
c:d= *_i32(a,uint32(b))
if d!=0{goto h
}
f=l1
i:s=Fn13743(m,b,f,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
j= *_i32(a,uint32(b))
u= *_i32(a,uint32(j)+16)
k=f
l=j
n=u
j:if l1!=0{goto k
}
l:v= *_i32(a,uint32(b))
*_i32(a,uint32(v)+16)=k
return l1
h:i= *_i32(a,uint32(d)+16)
e=i+l1
r= *_i32(a,uint32(b)+4)
if uint32(e)<uint32(r){k=e
l=d
n=i
goto j
}
f=e
goto i
b:return 0
k:base.MemoryCopy(m,l+n+20,l0,l1)
goto l
d:h= *(*int32)(unsafe.Add(a,_consts[33]))
w=int32(*_u8(a,uint32(g)))
if w==0{c=h
goto a
}
if h!=0{c=h
goto a
}
o=Fn14082(m,g,8437053)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[33]))=o
c=o
goto a
e:return-1
f:q=p
goto g
}
func Fn6048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a8,f,a9,E,u,ba,bb,F,G,bc,au,bd,H,I,be,av int32
var J,bf,bg,g,h,i,bh,aw,bi,K,L,bj,ax,ay,bk,N int32
var O,bl,az,j,bm,P,bn,bo,aA,v,aB,w,k,bp,aC,bq int32
var Q,R,br,aD,bs,S,T,bt,aE,A,bu,aF,aG,aH,aI,U int32
var l,V,x,aJ,W,aK,aL,B,C,aM,aN,bv,aO,y,z,n int32
var bw,aP,bx,X,Y,by,aQ,bz,Z,aa,bA,aR,D,aS,o,ab int32
var bB,aT,b,p,bC,aU,bD,ac,ad,bE,aV,bF,ae,af,bG,aW int32
var d,aX,bH,bI,ag,ah,bJ,aY,ai,aj,bK,aZ,q,bL,c,r int32
var bM,a0,ak,bN,al,am,bO,a1,an,bP,ao,ap,bQ,a2,e,a3 int32
var a4,bR,bS,aq,ar,bT,a5,as,at,bU,a6,s,t,bV,bW,a7 int32
var bX int64
_,_,_=bf,bm,bV
a8=m.G0
f=a8-16
m.G0=f
a9=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if a9&1==0{goto q
}
r:g=l2+32
s:h= *_i32(a,uint32(l2)+20)
i= *_i32(a,uint32(g))
bh= *_i32(a,uint32(l2)+8)
aw=bh&4
if aw==0{goto t
}
ay=3
if uint32(h)<=uint32(i){v=ay
goto g
}
bk= *_i32(a,uint32(l2)+16)
N=i
O=bk+i<<4+8
u:bl=int32(*_u8(a,uint32(O)))
if bl!=0{j=N
goto h
}
az=N+1
if h!=az{N=az
O=O+16
goto u
}
v=ay
g:aB=v
v:if aB!=3{goto w
}
x:bV=27996132
bW= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bW+1
a7=0
y:m.G0=f+16
return a7
q:E=l2+32
u= *_i32(a,uint32(l2)+20)
ba=int32(*_u8(a,uint32(l2)+8))
if ba&4!=0{goto z
}
if u!=0{goto A
}
*_i32(a,uint32(E))=0
k:bf=27996132
bg= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bg+1
goto r
i: *_i32(a,uint32(E))=J
goto k
l:J=u
goto i
A:bd= *_i32(a,uint32(l2)+16)
H=0
I=bd+8
B:be=int32(*_u8(a,uint32(I)))
if be!=0{J=H
goto i
}
av=H+1
if u!=av{H=av
I=I+32
goto B
}
goto l
C:bb= *_i32(a,uint32(l2)+16)
F=0
G=bb+8
D:bc=int32(*_u8(a,uint32(G)))
if bc!=0{J=F
goto i
}
au=F+1
if u!=au{F=au
G=G+16
goto D
}
goto l
z:if u!=0{goto C
}
*_i32(a,uint32(E))=0
goto k
h:bm=base.B2i32(uint32(h)<=uint32(j))
if uint32(h)<=uint32(j){goto E
}
P=2
F:if aw!=0{v=P
goto g
}
if uint32(h)<=uint32(j){v=P
goto g
}
bn= *_i32(a,uint32(l2)+16)
bo= *_i32(a,uint32(bn+j<<5)+24)
if bo!=0{goto G
}
aA=2
H:v=aA
goto g
t:if uint32(h)<=uint32(i){j=i
goto h
}
bi= *_i32(a,uint32(l2)+16)
K=i
L=bi+i<<5+8
I:bj=int32(*_u8(a,uint32(L)))
if bj!=0{j=K
goto h
}
ax=K+1
if h!=ax{K=ax
L=L+32
goto I
}
aB=3
goto v
E:P=3
goto F
G:aA=1
goto H
w:w= *_i32(a,uint32(l2)+20)
k= *_i32(a,uint32(g))
bp= *_i32(a,uint32(l2)+8)
aC=bp&4
if aC!=0{goto J
}
if uint32(w)<=uint32(k){goto a
}
bs= *_i32(a,uint32(l2)+16)
S=k
T=bs+k<<5+8
K:bt=int32(*_u8(a,uint32(T)))
if bt!=0{A=S
goto m
}
aE=S+1
if w!=aE{S=aE
T=T+32
goto K
}
a:if l1!=0{goto L
}
M:if l3!=0{goto N
}
O:b= *_i32(a,uint32(l2)+20)
p= *_i32(a,uint32(g))
bC= *_i32(a,uint32(l2)+8)
aU=bC&4
if aU!=0{goto P
}
if uint32(b)<=uint32(p){goto b
}
bF= *_i32(a,uint32(l2)+16)
ae=p
af=bF+p<<5+8
Q:bG=int32(*_u8(a,uint32(af)))
if bG!=0{d=ae
goto n
}
aW=ae+1
if b!=aW{ae=aW
af=af+32
goto Q
}
b:bL= *_i32(a,uint32(f)+12)
a7=bL+20
goto y
m:if uint32(w)<=uint32(A){goto a
}
if aC!=0{goto R
}
bu= *_i32(a,uint32(l2)+16)
aF=bu+A<<5
aG= *_i32(a,uint32(aF)+24)
if aG!=0{goto S
}
bX= *_i64(a,uint32(aF)+16)
*_i64(a,uint32(f))=bX
T:goto a
J:if uint32(w)<=uint32(k){goto a
}
bq= *_i32(a,uint32(l2)+16)
Q=k
R=bq+k<<4+8
U:br=int32(*_u8(a,uint32(R)))
if br!=0{A=Q
goto m
}
aD=Q+1
if w!=aD{Q=aD
R=R+16
goto U
}
goto a
R: *_i64(a,uint32(f))=base.I64_extend_i32_u(A)
goto T
S: *_i32(a,uint32(f+12))=aG
goto a
V:c= *_i32(a,uint32(l2)+20)
r= *_i32(a,uint32(g))
bM= *_i32(a,uint32(l2)+8)
a0=bM&4
if a0!=0{goto W
}
an= -1
if uint32(c)<=uint32(r){t=an
goto c
}
bP= *_i32(a,uint32(l2)+16)
ao=r
ap=bP+r<<5+8
X:bQ=int32(*_u8(a,uint32(ap)))
if bQ!=0{e=ao
a3=an
goto o
}
a2=ao+1
if c!=a2{ao=a2
ap=ap+32
goto X
}
t=an
c:if t!= -1{goto s
}
goto x
L:aH= *_i32(a,uint32(f)+12)
if l1==0{goto Y
}
aI=int32(*_u8(a,uint32(aH+20)))
if aI==0{goto Z
}
U=aH+21
l=l0
V=l1-1
x=aI
aa:aJ=int32(*_u8(a,uint32(l)))
if x!=aJ{B=l
C=x
goto j
}
if aJ==0{B=l
C=x
goto j
}
if V==0{B=l
C=x
goto j
}
W=1
aK=l+W
aL=int32(*_u8(a,uint32(U)))
if aL!=0{U=U+W
l=aK
V=V-W
x=aL
goto aa
}
B=aK
C=0
j:aM=B
aN=C
ab:bv=int32(*_u8(a,uint32(aM)))
aO=aN-bv
ac:if aO!=0{goto V
}
goto M
Y:aO=0
goto ac
Z:aM=l0
aN=0
goto ab
N:y=0
z= *_i32(a,uint32(l2)+20)
n= *_i32(a,uint32(g))
bw= *_i32(a,uint32(l2)+8)
aP=bw&4
if aP!=0{goto ad
}
if uint32(z)<=uint32(n){o=y
goto d
}
bz= *_i32(a,uint32(l2)+16)
Z=n
aa=bz+n<<5+8
ae:bA=int32(*_u8(a,uint32(aa)))
if bA!=0{D=Z
goto p
}
aR=Z+1
if z!=aR{Z=aR
aa=aa+32
goto ae
}
o=y
d:ab=o
af:if ab!=0{goto ag
}
aT=0
ah: *_i32(a,uint32(l3))=aT
goto O
p:if uint32(z)<=uint32(D){o=y
goto d
}
aS= *_i32(a,uint32(l2)+16)
if aP!=0{goto ai
}
o=aS+D<<5
goto d
ad:if uint32(z)<=uint32(n){o=y
goto d
}
bx= *_i32(a,uint32(l2)+16)
X=n
Y=bx+n<<4+8
aj:by=int32(*_u8(a,uint32(Y)))
if by!=0{D=X
goto p
}
aQ=X+1
if z!=aQ{X=aQ
Y=Y+16
goto aj
}
o=y
goto d
ai:ab=aS+D<<4
goto af
ag:bB= *_i32(a,uint32(ab))
aT=bB
goto ah
n:if uint32(b)<=uint32(d){goto b
}
aX=b-1
if aU!=0{goto ak
}
if d==aX{q=b
goto e
}
bI= *_i32(a,uint32(l2)+16)
ai=bI+d<<5+40
aj=d+1
al:bK=int32(*_u8(a,uint32(ai)))
if bK==0{goto am
}
q=aj
e: *_i32(a,uint32(g))=q
goto b
P:if uint32(b)<=uint32(p){goto b
}
bD= *_i32(a,uint32(l2)+16)
ac=p
ad=bD+p<<4+8
an:bE=int32(*_u8(a,uint32(ad)))
if bE!=0{d=ac
goto n
}
aV=ac+1
if b!=aV{ac=aV
ad=ad+16
goto an
}
goto b
ao:ag=bH+d<<4+24
ah=d+1
ap:bJ=int32(*_u8(a,uint32(ag)))
if bJ==0{goto aq
}
q=ah
goto e
ak:if d==aX{q=b
goto e
}
bH= *_i32(a,uint32(l2)+16)
goto ao
aq:aY=ah+1
if aY!=b{ag=ag+16
ah=aY
goto ap
}
q=b
goto e
am:aZ=aj+1
if aZ!=b{ai=ai+32
aj=aZ
goto al
}
q=b
goto e
o:if uint32(c)<=uint32(e){t=a3
goto c
}
a4=c-1
if a0!=0{goto ar
}
if e==a4{s=c
goto f
}
bS= *_i32(a,uint32(l2)+16)
as=bS+e<<5+40
at=e+1
as:bU=int32(*_u8(a,uint32(as)))
if bU==0{goto at
}
s=at
f: *_i32(a,uint32(g))=s
t=0
goto c
W:ak= -1
if uint32(c)<=uint32(r){t=ak
goto c
}
bN= *_i32(a,uint32(l2)+16)
al=r
am=bN+r<<4+8
au:bO=int32(*_u8(a,uint32(am)))
if bO!=0{e=al
a3=ak
goto o
}
a1=al+1
if c!=a1{al=a1
am=am+16
goto au
}
t=ak
goto c
av:aq=bR+e<<4+24
ar=e+1
aw:bT=int32(*_u8(a,uint32(aq)))
if bT==0{goto ax
}
s=ar
goto f
ar:if e==a4{s=c
goto f
}
bR= *_i32(a,uint32(l2)+16)
goto av
ax:a5=ar+1
if a5!=c{aq=aq+16
ar=a5
goto aw
}
s=c
goto f
at:a6=at+1
if a6!=c{as=as+32
at=a6
goto as
}
s=c
goto f
}
func Fn6356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var d,a,e,f,g,h,i,j,k,l,n,o,p,c int32
d=m.G0
a=d-80
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+52)))=a+56
*(*int32)(unsafe.Add(b,uint32(a+48)))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+60
*(*int32)(unsafe.Add(b,uint32(a)+40))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+36))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
f=Fn11538(m,e,8543686,a+32)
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
b:h= *(*int32)(unsafe.Add(b,uint32(a)+68))
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+56))
*(*int32)(unsafe.Add(b,uint32(a+20)))=i
j= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=j
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
*(*int32)(unsafe.Add(b,uint32(a)+4))=k
l= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+8))=l
n= *(*int32)(unsafe.Add(b,uint32(a)+60))
*(*int32)(unsafe.Add(b,uint32(a)+12))=n
o=Fn6514(m,l1,l5,l3,l2,8543748,a)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l4)))=o
c=0
goto c
}
func Fn6675(m*base.Module,l0 int32,l1 int64){a:=m.M
var h,b,c,i,j,k,l,n,o,p,d,q,e,r,s,t int32
var f,u,g,v,w int32
_=n
h=m.G0
b=h-48
m.G0=b
c=Fn11437(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=0
*_u8(a,uint32(c)+25)=uint8(j)
k= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(c)+20)=k
l=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
*_u8(a,uint32(c)+24)=uint8(l)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l1
n=Fn12020(m,l0,b+32,b+16,1,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+41))
if p==0{goto b
}
d= *_i32(a,uint32(b)+32)
q= *_i32(a,uint32(d))
e=q-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
r= *_i32(a,uint32(b)+32)
Fn13802(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:t=int32(*_u8(a,uint32(b)+25))
if t==0{goto c
}
f= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(f))
g=u-1
*_i32(a,uint32(f))=g
if g!=0{goto c
}
v= *_i32(a,uint32(b)+16)
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:m.G0=b+48
return
a:return
}
func Fn6956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,c,i,j,k,l,n,o,p,f,q,d,r,s,g int32
var t,u,v,w,b,x,y,z int32
_=y
e=l1
*_u16(a,uint32(l0)+uint32(_consts[37]))=uint16(e)
h= *_i32(a,uint32(l0+e<<2+24))
c= *_i32(a,uint32(h))
*_i32(a,uint32(l0)+uint32(_consts[38]))=c
i= *_i32(a,uint32(l0))
j=int32(*_u16(a,uint32(i)+148))
if j!=1{goto c
}
k=int32(*_u16(a,uint32(c)+148))
if k==1{goto c
}
l=Fn6957(m,c,9835830,15)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto e
}
o= *_i32(a,uint32(l0)+uint32(_consts[38]))
p=1
*_u16(a,uint32(o)+148)=uint16(p)
f= *_i32(a,uint32(l0))
q= *_i32(a,uint32(f)+192)
*_i32(a,uint32(f)+192)=q+15
c:d= -1
r=Fn6958(m,l0,l2,l3,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{b=d
goto b
}
g= *_i32(a,uint32(l0))
t= *_i32(a,uint32(g)+192)
*_i32(a,uint32(g)+192)=t+l3
u=Fn6959(m,l0,l0+83032)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{b=d
goto b
}
if l4!= -1{goto f
}
d:b=0
b:return b
e:x= *(*int32)(unsafe.Add(a,_consts[39]))
y=Fn11970(m,x,8476623,0)
a=m.M
z=m.ExcPending
if z==0{return-1
}
a:return 0
f:w= *_i32(a,uint32(l0)+uint32(_consts[40]))
if l4!=w{b=d
goto b
}
goto d
goto d
}
func Fn7110(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,c,e,o,p,f,q,g,r,s,t,h,u,v int32
var b,d,w,x,i,j int32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(n-16))
if c==0{goto c
}
g= *_i32(a,uint32(c)+12)
r=int32(*_u8(a,uint32(g)))
if r==1{goto d
}
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(g)+68)
b=v
e:d=int32(*_u8(a,uint32(b+24)))
if base.B2i32(2<=uint32(d-63))&base.B2i32(d!=164)==0{goto f
}
g:b=b+28
goto e
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
h:return
a:return
c:e= *(*int32)(unsafe.Add(a,_consts[41]))
if e!=0{goto i
}
j:f=0
Fn13876(m,f,8521472,f)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
return
i:o= *_i32(a,uint32(e)+16)
p= *(*int32)(unsafe.Add(a,_consts[42]))
if o==p{goto a
}
goto j
d:s= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(s)+12)
if t!=0{goto k
}
h=2
l: *_i32(a,uint32(l1)+8)=h
return
k:h=3
goto l
m:if d==64{goto n
}
j=2
o: *_i32(a,uint32(l1)+8)=j
goto a
f:w= *_i32(a,uint32(b+4))
if w==u+1{goto m
}
goto g
n:x= *_i32(a,uint32(b+8))
if x!=0{goto p
}
i=2
q:j=i
goto o
p:i=3
goto q
}
func Fn7187(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,e,j,C,D,k,E,F,G,H,l int32
var I,J,n,c,o,K,p,q,r,f,g,s,L,t,N,u int32
var h,v,i,w,d int32
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
z=Fn11538(m,y,9223099,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(B-16))
if e==0{goto f
}
F= *_i32(a,uint32(b)+12)
G=Fn13252(m,e+48,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{d=3
goto c
}
l=2
I= *(*int32)(unsafe.Add(a,_consts[43]))
if e!=I{d=l
goto c
}
J= *(*int32)(unsafe.Add(a,_consts[6]))
n= *_i32(a,uint32(J)+100)
c= *_i32(a,uint32(n)+16)
o= *_i32(a,uint32(b)+12)
K= *_i32(a,uint32(o)+16)
if c!=K{d=l
goto c
}
p=20
q=o+p
r=n+p
if q==r{goto g
}
if c==0{goto d
}
f=q
g=r
s=c
h:L=int32(*_u8(a,uint32(f)))
t=int32(*_u8(a,uint32(L)+uint32(_consts[44])))
N=int32(*_u8(a,uint32(g)))
u=int32(*_u8(a,uint32(N)+uint32(_consts[44])))
if t==u{goto i
}
i=t-u
e:if i!=0{goto j
}
w=3
k:d=w
c: *_i32(a,uint32(l1)+8)=d
b:m.G0=b+16
return
a:return
f:j= *(*int32)(unsafe.Add(a,_consts[41]))
if j!=0{goto l
}
m:k=0
Fn13876(m,k,8521472,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:C= *_i32(a,uint32(j)+16)
D= *(*int32)(unsafe.Add(a,_consts[42]))
if C==D{goto b
}
goto m
g:i=0
goto e
d:i=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto e
i:h=1
v=s-h
if v!=0{f=f+h
g=g+h
s=v
goto h
}
goto d
j:w=2
goto k
}
func Fn7226(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,e,f,o,p,g,q,b,r,h,s,t,u,d int32
var i,c,v,w,j int32
_=t
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-16))
if e==0{goto c
}
b= *_i32(a,uint32(e)+8)
if b!=0{goto d
}
*_i32(a,uint32(l1)+8)=2
e:return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[41]))
if f!=0{goto f
}
g:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
f:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[42]))
if o==p{goto e
}
goto g
d:r= *_i32(a,uint32(b)+16)
if r&268435456!=0{goto h
}
h=27996664
i:s= *_i32(a,uint32(h))
t=Fn11547(m,l1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-16))=b
*_i32(a,uint32(d-12))=b
i= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(i)+32)=c
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto j
}
w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+1
j=262
k: *_i32(a,uint32(i)+40)=j
return
h:h=27996660
goto i
j:j=6
goto k
}
func Fn7233(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,h,i,s,t,j,u,k,d,l,g,e,v,n int32
var f,b,c,w,o,x,y int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(r-16))
if h==0{goto d
}
k= *_i32(a,uint32(h)+4)
d=k+20
l= *_i32(a,uint32(k)+16)
g=0
if l==g{f=g
goto a
}
e=l
e:v=int32(*_u8(a,uint32(e+(d-1))))
if 92!=v{goto f
}
f=d+e-1
a:if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=6
y= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=y
h:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:i= *(*int32)(unsafe.Add(a,_consts[41]))
if i!=0{goto i
}
j:j=0
Fn13876(m,j,8521472,j)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
i:s= *_i32(a,uint32(i)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto h
}
goto j
f:n=e-1
if n!=0{e=n
goto e
}
f=g
goto a
g:b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=c+20
if b!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
x=0
*_u8(a,uint32(b+o))=uint8(x)
return
k:base.MemoryCopy(m,o,d,b)
goto l
}
func Fn7267(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,e,f,r,s,g,t,b,h,i,u,v,j,k int32
var w,x,y,c,z,l,n,d int32
o= *_i32(a,uint32(l0)+28)
if o!=0{goto b
}
q= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(q-16))
if e==0{goto c
}
b= *_i32(a,uint32(e))
if b==0{goto d
}
h= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(b)+4)
if i&16!=0{goto e
}
if i&512!=0{d=2
goto a
}
x= *_i32(a,uint32(h)+32)
y= *_i32(a,uint32(b))
c=x+(y-32)&-16
f:if c==0{d=2
goto a
}
z=int32(*_u8(a,uint32(c)+8))
l=z
g:if l&255!=0{goto h
}
n=2
i:d=n
a: *_i32(a,uint32(l1)+8)=d
j:return
b:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
k:return
c:f= *(*int32)(unsafe.Add(a,_consts[41]))
if f!=0{goto l
}
m:g=0
Fn13876(m,g,8521472,g)
a=m.M
t=m.ExcPending
if t!=0{goto k
}
return
l:r= *_i32(a,uint32(f)+16)
s= *(*int32)(unsafe.Add(a,_consts[42]))
if r==s{goto j
}
goto m
d: *_i32(a,uint32(l1)+8)=2
return
e:u= *_i32(a,uint32(h)+36)
v= *_i32(a,uint32(b))
j=u+v<<4
k=int32(*_u8(a,uint32(j)+8))
if k!=12{l=k
goto g
}
w= *_i32(a,uint32(j))
c=w
goto f
h:n=3
goto i
}
func Fn7304(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,h,i,s,t,j,u,v,k,d,l,g,e,w int32
var n,f,b,c,x,o,y,z int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(r-16))
if h==0{goto d
}
v= *_i32(a,uint32(h)+4)
k= *_i32(a,uint32(v))
d=k+20
l= *_i32(a,uint32(k)+16)
g=0
if l==g{f=g
goto a
}
e=l
e:w=int32(*_u8(a,uint32(e+(d-1))))
if 92!=w{goto f
}
f=d+e-1
a:if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=6
z= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=z
h:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:i= *(*int32)(unsafe.Add(a,_consts[41]))
if i!=0{goto i
}
j:j=0
Fn13876(m,j,8521472,j)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
i:s= *_i32(a,uint32(i)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto h
}
goto j
f:n=e-1
if n!=0{e=n
goto e
}
f=g
goto a
g:b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=c+20
if b!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
y=0
*_u8(a,uint32(b+o))=uint8(y)
return
k:base.MemoryCopy(m,o,d,b)
goto l
}
func Fn7328(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,h,i,s,t,j,u,k,d,l,g,e,v,n int32
var f,b,c,w,o,x,y int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(r-16))
if h==0{goto d
}
k= *_i32(a,uint32(h)+16)
d=k+20
l= *_i32(a,uint32(k)+16)
g=0
if l==g{f=g
goto a
}
e=l
e:v=int32(*_u8(a,uint32(e+(d-1))))
if 92!=v{goto f
}
f=d+e-1
a:if f!=0{goto g
}
*_i32(a,uint32(l1)+8)=6
y= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=y
h:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:i= *(*int32)(unsafe.Add(a,_consts[41]))
if i!=0{goto i
}
j:j=0
Fn13876(m,j,8521472,j)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
i:s= *_i32(a,uint32(i)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto h
}
goto j
f:n=e-1
if n!=0{e=n
goto e
}
f=g
goto a
g:b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=c+20
if b!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
x=0
*_u8(a,uint32(b+o))=uint8(x)
return
k:base.MemoryCopy(m,o,d,b)
goto l
}
func Fn7350(m*base.Module)int32{a:=m.M
var d,h,e,i,f,j,k,l,n,o,g,p,c,q,b,r int32
var s int32
d=0
h= *(*int32)(unsafe.Add(a,_consts[45]))
if h!=2{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[46]))
if f==0{c=d
goto b
}
j= *(*int32)(unsafe.Add(a,_consts[47]))
k= *_i32(a,uint32(j)+20)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,27996956,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{c=d
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[41]))
if o==0{goto e
}
c:c= -1
b:Fn7351(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=0
*(*uint16)(unsafe.Add(a,_consts[48]))=uint16(b)
*(*int32)(unsafe.Add(a,_consts[46]))=b
*(*uint16)(unsafe.Add(a,_consts[49]))=uint16(b)
*(*int64)(unsafe.Add(a,_consts[50]))=4294967296
*(*int32)(unsafe.Add(a,_consts[51]))=b
r=1
*(*uint8)(unsafe.Add(a,_consts[52]))=uint8(r)
*(*uint8)(unsafe.Add(a,_consts[53]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[54]))=b
*(*int64)(unsafe.Add(a,_consts[55]))=0
s= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[57]))=s
return c
d:e=0
Fn10898(m,e,2,8737439,e)
a=m.M
i=m.ExcPending
if i==0{return-1
}
a:return 0
e:g=0
Fn10898(m,g,2,9060233,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn7370(m*base.Module,l0 int32)int32{a:=m.M
var g,s,b,h,i,j,t,u,d,k,l,c,v,w,x,y int32
var z,A,n,B,C,D,o,p,e,q,r,E,f,F int32
var G int64
_=t
g=0
s=m.G0
b=s-192
m.G0=b
h= -1
i=g
j=g
c:if h!=1{goto d
}
l=i
c=j
e:if l==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[58]))=c
Fn7385(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13860(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:t=28089328
u= *(*int32)(unsafe.Add(a,_consts[58]))
d=b+16
*(*int32)(unsafe.Add(a,_consts[58]))=d
k=b+12
if k!=0{*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=k
l=0
c=u
goto e
}
base.Wasm_trap_unreachable()
for{}
a:D=int32(m.ExcTag)
G=int64(m.ExcVals[0])
m.ExcPending=0
if D==0{goto g
}
m.ExcPending=1
h:return 0
f:v= *_i32(a,uint32(l0)+16)
w= *(*int32)(unsafe.Add(a,_consts[59]))
x= *_i32(a,uint32(w)+8)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,l0+20,v)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto i
}
Fn7385(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= -1
j: *(*int32)(unsafe.Add(a,_consts[58]))=c
m.G0=b+192
return n
i:n=0
goto j
g:o=int32(G)
m.G0=b
p= *_i32(a,uint32(o+4))
e= *_i32(a,uint32(o))
q=b+12
r= *_i32(a,uint32(e)+4)
if r==0{goto b
}
if q==0{goto b
}
E= *_i32(a,uint32(e))
if E==q{goto k
}
f=0
l:if f==0{goto m
}
h=f
i=p
j=c
goto c
b:base.Wasm_trap_unreachable()
for{}
k:f=r
goto l
m:Fn14365(m,e,p)
a=m.M
F=m.ExcPending
if F!=0{goto h
}
base.Wasm_trap_unreachable()
for{}
}
func Fn8084(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,p,E,F,G,H,b,q,r,I,J,s,K,t,e,f int32
var c,L,u,N,j,k,O,v,P,l,n,Q,w,h,x,d int32
var g,y,z,R,A,o,S,T,B,U,C,D int32
i= *_i32(a,uint32(l0)+16)
p=i-56
E=Fn8039(m,p)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(l0)+28)
if G!=0{goto d
}
b= *_i32(a,uint32(E))
q=i-36
r= *_i32(a,uint32(q))
if r== -1{goto e
}
s=r
f:K= *(*int32)(unsafe.Add(a,_consts[60]))
t=4
e=0
f= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(K+s*12+t))
L= *_i32(a,uint32(b)+8)
u=L&t
if u!=0{goto g
}
if uint32(f)<=uint32(c){d=e
goto a
}
P= *_i32(a,uint32(b)+16)
l=c
n=P+c<<5+8
h:Q=int32(*_u8(a,uint32(n)))
if Q!=0{h=l
goto c
}
w=l+1
if f!=w{l=w
n=n+32
goto h
}
d=e
a:g=d
i:if g==0{goto j
}
y=int32(*_u8(a,uint32(g)+8))
if y==12{goto k
}
A=g
o=y
l:if o&255==10{goto m
}
B=o
n:switch B&255-7{case 0:D=3
goto o
case 1:goto p
default:}
D=2
o: *_i32(a,uint32(l1)+8)=D
return
b:return
d:Fn11501(m)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
return
e:Fn8050(m,b,p)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(q))
s=J
goto f
c:if uint32(f)<=uint32(h){d=e
goto a
}
x= *_i32(a,uint32(b)+16)
if u!=0{goto q
}
d=x+h<<5
goto a
g:if uint32(f)<=uint32(c){d=e
goto a
}
N= *_i32(a,uint32(b)+16)
j=c
k=N+c<<4+8
r:O=int32(*_u8(a,uint32(k)))
if O!=0{h=j
goto c
}
v=j+1
if f!=v{j=v
k=k+16
goto r
}
d=e
goto a
q:g=x+h<<4
goto i
j: *_i32(a,uint32(l1)+8)=2
return
k:z= *_i32(a,uint32(g))
R=int32(*_u8(a,uint32(z)+8))
A=z
o=R
goto l
m:S= *_i32(a,uint32(A))
T=int32(*_u8(a,uint32(S)+16))
B=T
goto n
p:U=int32(*_u8(a,uint32(i-32)))
if U&4!=0{goto s
}
C=3
t: *_i32(a,uint32(l1)+8)=C
return
s:C=2
goto t
}
func Fn8219(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,j,k,l,n,d,e,b,o,f,g,p,h,q,r int32
i=m.G0
c=i-16
m.G0=c
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
k=Fn11538(m,j,8391991,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!= -1{goto b
}
c:m.G0=c+16
return
a:return
b:n= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(n-24))
e= *_i32(a,uint32(c)+12)
b=Fn11436(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+4)=0
f= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b))=f
g= *_i32(a,uint32(e))
p= *_i32(a,uint32(e)+4)
h= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=g
if h&65280!=0{goto d
}
e: *_i32(a,uint32(b)+20)=1
if f!=0{goto f
}
*_i32(a,uint32(d))=b
g: *_i32(a,uint32(d)+4)=b
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=r+1
goto c
d:q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=q+1
goto e
f: *_i32(a,uint32(f)+4)=b
goto g
}
func Fn8220(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,j,k,l,n,d,e,b,o,f,g,p,h,q,r int32
i=m.G0
c=i-16
m.G0=c
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
k=Fn11538(m,j,8391991,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!= -1{goto b
}
c:m.G0=c+16
return
a:return
b:n= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(n-24))
e= *_i32(a,uint32(c)+12)
b=Fn11436(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b))=0
f= *_i32(a,uint32(d))
*_i32(a,uint32(b)+4)=f
g= *_i32(a,uint32(e))
p= *_i32(a,uint32(e)+4)
h= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=g
if h&65280!=0{goto d
}
e: *_i32(a,uint32(b)+20)=1
if f!=0{goto f
}
*_i32(a,uint32(d)+4)=b
g: *_i32(a,uint32(d))=b
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=r+1
goto c
d:q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=q+1
goto e
f: *_i32(a,uint32(f))=b
goto g
}
func Fn8463(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,f,p,d,e,g,q,h,r,s,t,u,i int32
var j,v,w,x,c,y,z,k,A int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
b= *_i32(a,uint32(l0)+48)
f=b-88
p= *_i32(a,uint32(f))
if p!=0{goto e
}
f:k= -1
g:A=m.G0
m.G0=A+32
return k
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(b-84))
if d<0{goto a
}
e=d*40
g=d+1
h:q= *_i32(a,uint32(f))
h= *_i32(a,uint32(q+e))
r= *_i32(a,uint32(h)+64)
s= *_i32(a,uint32(r)+4)
t=m.T0[s].(func(*base.Module,int32)int32)(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto i
}
k=0
goto g
a:j= *_i32(a,uint32(b-60))
if j==0{goto c
}
v=int32(*_u8(a,uint32(b-68)))
if v!=1{goto c
}
w= *_i32(a,uint32(l0)+48)
x= *_i32(a,uint32(b-36))
c=0
Fn12023(m,j,w,x,c,c,c,c,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c:z=0
*_u8(a,uint32(b-68))=uint8(z)
goto f
b:return 0
i:i=g-1
if 0<i{e=e-40
g=i
goto h
}
goto a
goto a
}
func Fn8515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,x,y,z,b,A,j,B,C,k,D,l,E,n,o,c int32
var F,p,g,d,G,H,I,q,h,r,s,t,J,i,u,K int32
var e,L,v int32
var f,N,O,P int64
_=H
if l1==0{goto b
}
w=int32(*_u8(a,uint32(l1)+8))
if w!=8{goto b
}
x= *_i32(a,uint32(l0-16))
if x&1==0{goto g
}
b:y=Fn13563(m,l0,l1,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
return y
g:b=l0-88
A= *_i32(a,uint32(l1))
f=int64(*_u32(a,uint32(A)+8))
j=0
B=int32(*_u8(a,uint32(b)+8))
if B&4!=0{goto h
}
l= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l+(E|base.I32_wrap_i64(f))<<2))
if n== -1{g=j
goto a
}
o=n
i:c=o+l
O= *_i64(a,uint32(c)+16)
if O!=f{goto d
}
F= *_i32(a,uint32(c)+24)
if F!=0{goto d
}
d=c
e:if d==0{goto j
}
q= *_i32(a,uint32(d))
h=q+8
r= *_i32(a,uint32(q)+16)
if r&65280==0{e=h
goto f
}
if r&255==10{goto k
}
i=h
l:u= *_i32(a,uint32(i))
K= *_i32(a,uint32(u))
*_i32(a,uint32(u))=K+1
e=i
f:P= *_i64(a,uint32(e))
L= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l3)+8)=L
*_i64(a,uint32(l3))=P
v=l3
m:return v
c:return 0
a:d=g
goto e
h:N=int64(*_u32(a,uint32(b)+20))
if uint64(f)<uint64(N){goto n
}
o:d=0
goto e
n:C= *_i32(a,uint32(b)+16)
k=C+base.I32_wrap_i64(f)<<4
D=int32(*_u8(a,uint32(k)+8))
if D!=0{g=k
goto a
}
goto o
p:g=j
goto a
d:p= *_i32(a,uint32(c)+12)
if p!= -1{o=p
goto i
}
goto p
j:if l2==3{v=28089048
goto m
}
G= *(*int32)(unsafe.Add(a,_consts[61]))
H=Fn11991(m,G,0,9002047,0)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
return 0
k:s= *_i32(a,uint32(h))
t=s+8
J=int32(*_u8(a,uint32(s)+17))
if J==0{e=t
goto f
}
i=t
goto l
}
func Fn8820(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,d,r,e,f,s,t,b,u,v,w,x,g,h,i int32
var j,k,l,n,y,o,z,p,A,B,C int32
c=1
q= *_i32(a,uint32(l0)+28)
if q!=c{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[41]))
if g!=0{goto f
}
h=14
g:if g!=0{goto h
}
i=9
i:j=h
k=f
l=i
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
p=Fn11218(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11188(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p== -1{goto k
}
C= *_i32(a,uint32(p&255<<2)+uint32(_consts[8]))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=C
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
d:t= *(*int32)(unsafe.Add(a,_consts[62]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[63]))
w= *_i32(a,uint32(b)+16)
if v==w{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
f:h=0
goto g
h:i=1
goto i
k: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9032(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,s,f,t,g,u,v,b,w,x,y,z,h,i,j int32
var k,l,n,o,A,B,p,C,q,D,E,r,F,c,G int32
d=0
e=1
s= *_i32(a,uint32(l0)+28)
if s!=e{goto c
}
g=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==9{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[41]))
if h!=0{goto f
}
i=9
g:if h!=0{goto h
}
j=14
i:k=i
l=g
n=j
o=1
j:Fn11503(m,k,o,0,n,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:B= *_i32(a,uint32(l0)+16)
p=B-4
C= *_i32(a,uint32(p))
if C!=0{goto k
}
E= *_i32(a,uint32(b)+20)
r=Fn11434(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(p))=r
c= *_i32(a,uint32(E)+104)
*_i32(a,uint32(r))=c
G= *_i32(a,uint32(c))
*_i32(a,uint32(c))=G+1
return
c:f=1
Fn11502(m,f,f)
a=m.M
t=m.ExcPending
if t==0{k=e
l=d
n=d
o=0
goto j
}
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[62]))
b= *_i32(a,uint32(g))
w= *_i32(a,uint32(b)+16)
if v==w{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[63]))
y= *_i32(a,uint32(b)+16)
if x==y{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
f:i=1
goto g
h:j=0
goto i
k:q=0
Fn13876(m,q,9037095,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
}
func Fn9930(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,b,v,w,x,y,z,A,B,C,D,E,F,l,n,o int32
var G,H,I,J,d,e,p,f,K,g,q,h,i,L,r,N int32
var s,c,j,k,O,P,Q,R,S,T,U,V,W,t,X int32
_,_,_,_,_,_,_,_,_=w,y,B,D,G,I,P,S,U
u=m.G0
b=u-16
m.G0=b
v= *(*int32)(unsafe.Add(a,_consts[64]))
if v==0{goto c
}
*_i32(a,uint32(b))=l0
W= *(*int32)(unsafe.Add(a,_consts[65]))
if W&l1!=0{goto d
}
t=9065446
e: *_i32(a,uint32(b)+4)=t
Fn9007(m,2,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f:m.G0=b+16
return
c:w=Fn10962(m,9337670,4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn10962(m,9358268,14)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn37997(m,l0)
a=m.M
B=Fn10962(m,l0,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn10962(m,9358068,19)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[65]))
l=F&l1
if l!=0{goto g
}
n=9065446
h:if l!=0{goto i
}
o=12
j:G=Fn10962(m,n,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn10962(m,9596707,28)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=9294394
e=0
Fn37763(m)
a=m.M
p=Fn37989(m,d,61)
a=m.M
if d==p{goto k
}
f=p-d
K=int32(*_u8(a,uint32(f)+uint32(_consts[66])))
if K!=0{c=e
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[67]))
if g==0{c=e
goto b
}
q= *_i32(a,uint32(g))
if q==0{c=e
goto b
}
h=q
i=g+4
l:L=Fn38000(m,d,h,f)
a=m.M
if L==0{goto m
}
n:s= *_i32(a,uint32(i))
if s!=0{h=s
i=i+4
goto l
}
c=e
b:j=c
o:if j!=0{goto p
}
k=9437124
q:O=Fn37997(m,k)
a=m.M
P=Fn10962(m,k,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn37997(m,l2)
a=m.M
S=Fn10962(m,l2,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn10962(m,9781015,20)
a=m.M
V=m.ExcPending
if V==0{goto f
}
a:return
g:n=9066138
goto h
i:o=11
goto j
k:j=0
goto o
r:c=r+1
goto b
m:r=h+f
N=int32(*_u8(a,uint32(r)))
if N==61{goto r
}
goto n
p:k=j
goto q
d:t=9066138
goto e
}
func Fn9968(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,F,g,G,H,v,l,w,I,J,h,K,d,L,N,b int32
var O,i,n,o,P,Q,x,j,R,y,z,p,q,S,T,U int32
var V,e,r,s,W,X,A,k,Y,B,C,t,u,Z,aa,ab int32
var ac,D,ad,E,ae,c int32
var af int64
f=0
F=m.G0
g=F-16
m.G0=g
G=int32(*_u8(a,uint32(l1)+8))
if G!=12{c=f
goto a
}
H= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l0))
l=(H-v-32)>>4
if l<0{c=f
goto a
}
w= *_i32(a,uint32(v)+16)
I= *_i32(a,uint32(w)+24)
if I<=l{c=f
goto a
}
J= *_i32(a,uint32(w)+224)
h= *_i32(a,uint32(J+l<<2))
if h==0{c=f
goto a
}
K= *_i32(a,uint32(h)+28)
if K&33554431==0{c=f
goto a
}
af= *_i64(a,uint32(h)+24)
*_i64(a,uint32(g)+8)=af
d=Fn11835(m,g+8)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
N=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(N)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
O=int32(*_u8(a,uint32(h)+4))
if O&128!=0{goto g
}
h:e= *_i32(a,uint32(d)+16)
r= *_i32(a,uint32(b)+4)
if r==0{goto b
}
s= *_i32(a,uint32(b))
if s==0{goto b
}
if uint32(r-1)<uint32(e+s){goto b
}
W= *_i32(a,uint32(b)+8)
t=W
u=s
e:if e!=0{goto i
}
j:Z= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(b))
ab=0
*_u8(a,uint32(Z+aa+e))=uint8(ab)
ac= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ac+e
D= *_i32(a,uint32(d)+4)
if D&64!=0{c=b
goto a
}
ad= *_i32(a,uint32(d))
E=ad-1
*_i32(a,uint32(d))=E
if E!=0{c=b
goto a
}
if D&128!=0{goto k
}
Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
c=b
a:m.G0=g+16
return c
d:return 0
g:i=9
n= *_i32(a,uint32(b)+4)
if n==0{goto c
}
o= *_i32(a,uint32(b))
if o==0{goto c
}
if uint32(n-1)<uint32(i+o){goto c
}
P= *_i32(a,uint32(b)+8)
p=P
q=o
f:base.MemoryCopy(m,p+q,int32(9603618),i)
S= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(b))
U=0
*_u8(a,uint32(S+T+i))=uint8(U)
V= *_i32(a,uint32(b))
*_i32(a,uint32(b))=V+i
goto h
c:Q= *_i32(a,uint32(b)+8)
x=1033
j=Fn38025(m,Q,n+x)
a=m.M
*_i32(a,uint32(b)+8)=j
R= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=R+x
y= *_i32(a,uint32(b))
if y!=0{p=j
q=y
goto f
}
z=0
*_u8(a,uint32(j))=uint8(z)
p=j
q=z
goto f
b:X= *_i32(a,uint32(b)+8)
A=e+1024
k=Fn38025(m,X,r+A)
a=m.M
*_i32(a,uint32(b)+8)=k
Y= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=Y+A
B= *_i32(a,uint32(b))
if B!=0{t=k
u=B
goto e
}
C=0
*_u8(a,uint32(k))=uint8(C)
t=k
u=C
goto e
i:base.MemoryCopy(m,t+u,d+20,e)
goto j
k:Fn38023(m,d)
a=m.M
c=b
goto a
}
func Fn10084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,k,h,i,e,b,l,d,n,o,p,q,f,r,s int32
var t,u,v,w,g,x,y,z,A,B,C int32
_,_=u,A
j=m.G0
c=j-32
m.G0=c
k= *_i32(a,uint32(l0)+36)
h=1
i=k+h
*_i32(a,uint32(l0)+36)=i
e=base.I32_wrap_i64(base.I64_extend_i32_u(h)*base.I64_extend_i32_u(int32(12)))
b=Fn38022(m,e)
a=m.M
if b==0{goto b
}
l=int32(*_u8(a,uint32(b-4)))
if l&3==0{goto b
}
if e==0{goto b
}
base.MemoryFill(m,b,int32(0),e)
b: *_i32(a,uint32(b))=i
d= *_i32(a,uint32(l1)+12)
n=int32(*_u8(a,uint32(d)+4))
if n&64==0{goto c
}
d: *_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b)+8)=d
p= *_i32(a,uint32(l1)+72)
q= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(c)+20)=q
*_i32(a,uint32(c)+16)=p+20
f=Fn9949(m,8984761,c+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+32)
t=Fn37997(m,f)
a=m.M
u=Fn9887(m,s,f,t,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn38023(m,f)
a=m.M
w= *_i32(a,uint32(b))
*_i32(a,uint32(c))=w
g=Fn9949(m,8432137,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
z=Fn37997(m,g)
a=m.M
A=Fn9887(m,y,g,z,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn38023(m,g)
a=m.M
C= *_i32(a,uint32(b))
m.G0=c+32
return C
c:o= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+1
goto d
a:return 0
}
func Fn10146(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,n,o,p,q,r,e,f,g,i,s,t,d,u int32
var j,k,v,w,x,l,y,z,A int32
_=z
h=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=h
*_i64(a,uint32(b)+48)=0
n=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if n&1==h{goto d
}
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=c+ -16
*_i32(a,uint32(b)+36)=c+ -8
*_i32(a,uint32(b)+32)=c+ -4
q=Fn11538(m,p,8785018,c+-32)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
e=0
f= *(*int32)(unsafe.Add(a,_consts[68]))
if f==0{d=e
goto b
}
g= *_i32(a,uint32(f)+4)
if uint32(g)<=uint32(e){d=e
goto b
}
i=g+ -1
if uint32(g)<=uint32(i){d=e
goto b
}
s= *_i32(a,uint32(f)+12)
t= *_i32(a,uint32(f)+8)
d=s+t*i
b:u=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
j= *_i32(a,uint32(b)+60)
if j!=0{goto e
}
k=9052774
f:v= *_i32(a,uint32(d)+72)
w= *_i32(a,uint32(d)+68)
x= *_i32(a,uint32(b)+48)
l=Fn10158(m,u,0,k,v+20,w,(x^-1)&1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+16)=l
z=Fn10895(m,8635152,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn38023(m,l)
a=m.M
c:m.G0=b- -64
return
d: *_i32(a,uint32(b))=8690115
Fn13870(m,2,9565637,b)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
e:k=j
goto f
}
func Fn10272(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,p,g,h,q,i,b,e,d,r,j,s,t,c,u int32
var k,l,f,v,w,x,y,z,A,B,C,D int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
g= *_i32(a,uint32(l0)+16)
if g==0{goto e
}
s= *_i32(a,uint32(l0)+8)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
c:u=int32(*_u8(a,uint32(b)))
if u==47{goto f
}
B= *_i32(a,uint32(l0)+8)
m.T0[h].(func(*base.Module,int32,int32,int32))(m,B,c,b-c+1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:h= *_i32(a,uint32(l0)+36)
if h==0{goto b
}
q= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(q)+36)
b= *_i32(a,uint32(i)+16)
e= *_i32(a,uint32(i)+12)
if uint32(b)<=uint32(e){c=b
goto c
}
d=b
g:r=int32(*_u8(a,uint32(d)))
if r==60{c=d
goto c
}
j=d-1
if uint32(e)<uint32(j){d=j
goto g
}
c=e
goto c
a:return
f:k=b-c
l=k+1
f=Fn11472(m,c,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=62
*_u8(a,uint32(f+k))=uint8(w)
x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l0)+36)
m.T0[y].(func(*base.Module,int32,int32,int32))(m,x,f,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11415(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn10346(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,h,b,p,q,r,i,s,t,u,v,d,j,w,e,k int32
var x,y,f,z,g,A,B,l,C,D,E,c,n int32
o=m.G0
h=16
b=o-h
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+12
if q==8{goto d
}
i=0
e:s=Fn11539(m,p,i,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s== -1{goto c
}
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(u))
d= *_i32(a,uint32(v-8))
if d==0{goto f
}
e= -1
if d==0{c=e
goto a
}
k= *_i32(a,uint32(d)+4)
if k==0{goto g
}
x= *_i32(a,uint32(k))
y= *_i32(a,uint32(x))
f=y
h:if f==0{c=e
goto a
}
if f==0{goto i
}
z= *_i32(a,uint32(f)+8)
g=z
j:if g==0{c=e
goto a
}
A= *_i32(a,uint32(g)+4)
if A!=6{c=e
goto a
}
B= *_i32(a,uint32(d))
l=Fn15573(m,B,9357596)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l<0{c=e
goto a
}
D= *_i32(a,uint32(d)+4)
Fn15479(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=l
a:if c== -1{goto k
}
n=3
l: *_i32(a,uint32(l1)+8)=n
c:m.G0=b+16
return
d:i=l0+h
goto e
b:return
f:j=0
Fn13876(m,j,8520852,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
g:f=0
goto h
i:g=0
goto j
k:n=2
goto l
}
func Fn10582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,c,q,r,s,t int32
var u,v,w,x,y,d,e,z int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
b=h-48
m.G0=b
*_i32(a,uint32(b)+44)=0
if l3!=0{goto e
}
if l2!=0{goto f
}
*_i32(a,uint32(b)+44)=l1
p=Fn37997(m,l1)
a=m.M
c=p
b:q= *_i32(a,uint32(b)+44)
r= *_i32(a,uint32(l0)+864)
s= *_i32(a,uint32(r)+12)
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,l0,q,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto g
}
d=0
h:e= *_i32(a,uint32(b)+44)
if l1!=e{goto i
}
c:m.G0=b+48
return d
d:base.Wasm_trap_unreachable()
for{}
e:if l2!=0{goto j
}
*_i32(a,uint32(b)+16)=l3
k=Fn13850(m,b+44,0,l1,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
goto b
j: *_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=l3
i=Fn13850(m,b+44,0,l1,b+32)
a=m.M
j=m.ExcPending
if j==0{c=i
goto b
}
a:return 0
f: *_i32(a,uint32(b))=l2
n=Fn13850(m,b+44,0,l1,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto b
g:v= *_i32(a,uint32(l0)+864)
w= *_i32(a,uint32(v)+28)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
goto h
i:Fn11415(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn10647(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,l,n,o,p,c,f,d,q,g,e,r,h int32
var s,t,u,v,w,x,y,z int32
var A,B int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0))
l= *_i32(a,uint32(b)+704)
n= *_i32(a,uint32(l))
o=m.T0[n].(func(*base.Module,int32)int32)(m,b+700)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto a
}
c= *_i32(a,uint32(l1<<2)+uint32(_consts[71]))
f=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if f!=1{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[73]))
if d==0{goto c
}
q= *_i32(a,uint32(d))
if c==q{goto c
}
g=d+c<<3
A= *_i64(a,uint32(g)+8)
*_i64(a,uint32(g)+8)=A+1
c:if f==0{goto a
}
e= *_i32(a,uint32(b)+788)
if e==0{goto a
}
r= *_i32(a,uint32(e))
if c==r{goto a
}
h=e+c<<3
B= *_i64(a,uint32(h)+8)
*_i64(a,uint32(h)+8)=B+1
a:s= *_i32(a,uint32(b)+864)
t= *_i32(a,uint32(s)+180)
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(w)+8)
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z=m.G0
m.G0=z+32
return u
d:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn10815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,i,b,j,k,c,l,n,d,o,p,e,q,r,s int32
var t,f,u,v,w,x,y,z,A,B,C int32
_,_,_=o,u,y
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+80)
c=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto d
}
e:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:n= *_i32(a,uint32(l0))
d= *_i32(a,uint32(n)+12)
if d!=0{goto f
}
g:e= *_i32(a,uint32(l1))
q= *_i32(a,uint32(e))
r=int32(*_u16(a,uint32(e+4)))
if q^980444020|(r^12079)==0{goto h
}
b:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+20)
*_i32(a,uint32(c)+152)=B
C= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=C|256
goto e
f: *_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=base.I64_extend_i32_u(d)
o=Fn11214(m,c,4,0,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
h:s= *_i32(a,uint32(c)+4)
t= *_i32(a,uint32(s))
f=1
*_i32(a,uint32(b))=f
u=Fn14030(m,t,6,f,b,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(w))
*_i32(a,uint32(b))=1
y=Fn14030(m,x,2147483647,9,b,4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn10872(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
b=m.G0
c=m.G4
if b-c<65536{goto c
}
d=m.G0
m.G0=d-32
Fn13406(m,23668416,l1,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if f==0{goto d
}
b:y=m.G0
m.G0=y+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g=1
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(g)
h= *(*int32)(unsafe.Add(a,_consts[75]))
m.T0[h].(func(*base.Module,int32))(m,27829516)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[76]))
m.T0[j].(func(*base.Module,int32))(m,27829260)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[l].(func(*base.Module,int32))(m,27829816)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn10802(m,28085896,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13253(m,28085920,4,0,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[73]))
*(*int32)(unsafe.Add(a,_consts[78]))=q
Fn10694(m,27829616)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn10694(m,27829568)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn10694(m,27828968)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn10694(m,27829016)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn10694(m,27829064)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn10694(m,27829112)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13253(m,28085984,3,0,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn10922(m*base.Module,l0 int32)int32{a:=m.M
var i,v,b,j,k,l,w,x,c,n,o,d,p,y,e,z int32
var A,B,f,q,C,D,E,r,s,g,t,u,F,h,G int32
var H int64
_,_=w,C
i=0
v=m.G0
b=v-192
m.G0=b
j=i
k= -1
l=i
d:if k!=1{goto e
}
o=j
d=l
f:p= -1
if o!=0{f=p
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[79]))
e=m.T0[y].(func(*base.Module,int32,int32)int32)(m,l0,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{f=p
goto b
}
Fn13619(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11415(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
b: *(*int32)(unsafe.Add(a,_consts[58]))=d
q= *(*int32)(unsafe.Add(a,_consts[41]))
if q==0{goto g
}
C=Fn11966(m,q,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g:m.G0=b+192
return f
e:w=28089328
x= *(*int32)(unsafe.Add(a,_consts[58]))
c=b+16
*(*int32)(unsafe.Add(a,_consts[58]))=c
n=b+12
if n!=0{*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=n
o=0
d=x
goto f
}
base.Wasm_trap_unreachable()
for{}
a:E=int32(m.ExcTag)
H=int64(m.ExcVals[0])
m.ExcPending=0
if E==0{goto h
}
m.ExcPending=1
i:return 0
h:r=int32(H)
m.G0=b
s= *_i32(a,uint32(r+4))
g= *_i32(a,uint32(r))
t=b+12
u= *_i32(a,uint32(g)+4)
if u==0{goto c
}
if t==0{goto c
}
F= *_i32(a,uint32(g))
if F==t{goto j
}
h=0
k:if h==0{goto l
}
j=s
k=h
l=d
goto d
c:base.Wasm_trap_unreachable()
for{}
j:h=u
goto k
l:Fn14365(m,g,s)
a=m.M
G=m.ExcPending
if G!=0{goto i
}
base.Wasm_trap_unreachable()
for{}
}
func Fn10981(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,C,b,D,e,E,r,f,F,s,G,g,h,i,t,u int32
var v,j,w,k,x,l,n,o,y,z,A,p,B,q,H,I int32
var d int32
c=0
C=m.G0
b=C-32
m.G0=b
D= *(*int32)(unsafe.Add(a,_consts[80]))
if D==c{d=c
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[81]))
if e==0{d=c
goto a
}
E= *(*int32)(unsafe.Add(a,_consts[82]))
if e<=0{d=c
goto a
}
r=e
f=E
e:F= *_i32(a,uint32(f))
s= *_i32(a,uint32(F))
G= *_i32(a,uint32(s)+16)
if l3==G{goto f
}
g:x=r-1
if x!=0{r=x
f=f+4
goto e
}
d=c
a:m.G0=b+32
return d
h:if l1==l3{goto i
}
j: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l0
Fn10898(m,8786758,2,9567102,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
k:d=1
goto a
f:g=0
if l3==g{k=g
goto c
}
h=s+20
i=l2
t=l3
l:u=int32(*_u8(a,uint32(h)))
v=int32(*_u8(a,uint32(i)))
if u==v{goto m
}
k=u-v
c:if k==0{goto h
}
goto g
m:j=1
w=t-j
if w!=0{h=h+j
i=i+j
t=w
goto l
}
k=g
goto c
n: *_i32(a,uint32(b))=l0
Fn10898(m,8786758,2,8992112,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto k
i:l=0
if l3==l{q=l
goto d
}
n=l0
o=l2
y=l3
o:z=int32(*_u8(a,uint32(n)))
A=int32(*_u8(a,uint32(o)))
if z==A{goto p
}
q=z-A
d:if q==0{goto n
}
goto j
p:p=1
B=y-p
if B!=0{n=n+p
o=o+p
y=B
goto o
}
q=l
goto d
b:return 0
}
func Fn11355(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,j,k,l,h,f,s,d,t,n,u,v,i,e,w,x int32
var y,z,A,B,o,g,p,C,D,q,E,c,r int32
if l2!=0{goto f
}
g:b= *_i32(a,uint32(l1)+4)
if b&33554431==0{goto h
}
j=int32(uint32(b)>>13)&2|b&1022
if b&4096!=0{goto i
}
k=j
j:l=int32(uint32(b)>>7)&256|k
if b&128!=0{goto k
}
h=l
l:if b&29360128==0{c=h
goto a
}
f=h|256
if l2==0{c=f
goto a
}
if b&16777216==0{c=f
goto a
}
s= *_i32(a,uint32(l1))
d=Fn13712(m,s,0)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
if l0==0{goto e
}
n=Fn13325(m,l0+216,d)
a=m.M
if n==0{goto e
}
u= *_i32(a,uint32(n))
p=u
m: *_i32(a,uint32(l2))=p
C=int32(*_u8(a,uint32(d)+4))
if C&64!=0{c=f
goto a
}
D= *_i32(a,uint32(d))
q=D-1
*_i32(a,uint32(d))=q
if q!=0{c=f
goto a
}
Fn11415(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
c=f
a:if c&960!=0{goto n
}
r=c
o:return r
f: *_i32(a,uint32(l2))=0
goto g
h:return-520094722
i:k=j|553646528
goto j
k:h=l|553646080
goto l
d:return 0
e:v= *(*int32)(unsafe.Add(a,_consts[83]))
i=Fn13325(m,v,d)
a=m.M
if i==0{goto b
}
e= *_i32(a,uint32(i))
w=int32(*_u8(a,uint32(e)+17))
if w&4!=0{goto p
}
q:B=int32(*_u8(a,uint32(e)))
if B!=2{g=e
goto c
}
o= *_i32(a,uint32(e)+360)
if o==0{goto b
}
if o==0{g=e
goto c
}
b:g=0
c:p=g
goto m
p:x=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if x&16!=0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[85]))
z= *(*int32)(unsafe.Add(a,_consts[86]))
A= *_i32(a,uint32(z)+16)
if uint32((i-A)>>5)<uint32(y){g=e
goto c
}
goto q
n:r=c| -1073741824
goto o
}
func Fn11497(m*base.Module,l0 int32)int32{a:=m.M
var b,c,g,d,e,h,i,j,f int32
b=int32(*_u8(a,uint32(l0)+8))
if b==10{goto a
}
d=l0
e=b
b:switch e&255-2{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8,9,13,15:goto k
case 10:goto l
case 11:goto m
case 12:goto n
case 14:goto o
case 16:goto p
case 17:goto q
default:f=8793884
}
r:return f
p:f=8787396
goto r
d:return 8879606
c:return 8905609
k:base.Wasm_trap_unreachable()
for{}
q:return 8524527
o:return 9023364
n:return 9017202
h:return 8423666
m:return 8952703
l:return 8952984
j:return 8987399
g:return 8850815
f:return 8524692
e:return 8482294
i:h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+16)
j= *_i32(a,uint32(i)+4)
return j+20
a:c= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(c)+16))
d=c+8
e=g
goto b
}
func Fn11555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,b,d,e,A,o,B,p,h,C,i,f,q,j,r,s int32
var t,k,D,u,v,w,E,c,F,G,H,I int32
var x,l,y,n,g,J int64
_,_=F,H
z=m.G0
b=z-32
m.G0=b
d=Fn37997(m,l3)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto d
}
e:B=0
*_u8(a,uint32(d+o))=uint8(B)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=e
p= *_i32(a,uint32(l0))
h=int32(*_i8(a,uint32(l1)))
if 57<h{goto b
}
if h<=47{goto f
}
g:i=b+24
f=0
q=int32(*_u8(a,uint32(l1)))
j=base.B2i32(q==45)
r=l1+j
x=int64(*_i8(a,uint32(r)))
if base.B2i32(1<uint32(l2))&base.B2i32(x==48)!=0{c=f
goto a
}
if 19<l2-j{c=f
goto a
}
l=x-48
*_i64(a,uint32(i))=l
if q==45{goto h
}
s=1
i:if l2!=s{goto j
}
g=l
k:E=int32(*_u8(a,uint32(l1)))
if E==45{goto l
}
if g<0{c=f
goto a
}
m:c=1
a:if c==0{goto b
}
J= *_i64(a,uint32(b)+24)
F=Fn13303(m,p,J,b+8)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n:m.G0=b+32
return
c:return
d:base.MemoryCopy(m,o,l3,d)
goto e
b:H=Fn13293(m,p,l1,l2,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
goto n
f:if h!=45{goto b
}
C=int32(*_u8(a,uint32(l1)+1))
if uint32((C-58)&255)<246{goto b
}
goto g
h:s=2
goto i
j:t=j^ -1+l2
y=l
k=r+1
o:D=int32(*_u8(a,uint32(k)))
u=D-48
if 9<uint32(u&255){c=f
goto a
}
n=y*10+base.I64_extend_i32_u(u)&255
*_i64(a,uint32(i))=n
v=1
w=t-v
if w!=0{t=w
y=n
k=k+v
goto o
}
g=n
goto k
l:if g-1<0{c=f
goto a
}
*_i64(a,uint32(i))=0-g
goto m
}
func Fn11636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,i,j,c,k,l,n,d,b,o,e,f,p,q,r,s int32
var t,u,g,v int32
_,_=k,r
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
c=j-16
m.G0=c
k=28089396
l= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(c))=l4
n= *_i32(a,uint32(l4)+4)
*(*int32)(unsafe.Add(a,_consts[87]))=l0
if n&64!=0{goto d
}
d=262
e: *_i32(a,uint32(c)+8)=d
b=Fn11462(m,(l3+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
if l3!=0{goto f
}
g:f=0
*_u8(a,uint32(e+l3))=uint8(f)
p= *_i32(a,uint32(l1)+20)
q= *_i32(a,uint32(p)+24)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,c,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(b)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(b))
g=u-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[87]))=l
m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d=6
goto e
a:return
f:base.MemoryCopy(m,e,l2,l3)
goto g
}
func Fn11673(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,b,c,r,s,i,t,u,j,v,d,e,k,f,w,g int32
var x,y,l,z,n,h,o,p,A,B int32
_,_=r,x
q=m.G0
b=q-16
m.G0=b
*_i64(a,uint32(b)+8)=0
c=Fn37997(m,l0)
a=m.M
r=Fn13743(m,b+8,c,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto b
}
c:u= *_i32(a,uint32(b)+8)
*_i32(a,uint32(u)+16)=c
j=0
Fn11674(m,b+8,l1,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=Fn37997(m,l2)
a=m.M
e= *_i32(a,uint32(b)+8)
if e!=0{goto d
}
g=d
e:x=Fn13743(m,b+8,g,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(l)+16)
n=l
h=g
o=z
f:if d!=0{goto g
}
h:p= *_i32(a,uint32(b)+8)
A=0
*_u8(a,uint32(p+h)+20)=uint8(A)
*_i32(a,uint32(p)+16)=h
B= *_i32(a,uint32(b)+8)
m.G0=b+16
return B
a:return 0
b:i= *_i32(a,uint32(b)+8)
t= *_i32(a,uint32(i)+16)
base.MemoryCopy(m,i+t+20,l0,c)
goto c
d:k= *_i32(a,uint32(e)+16)
f=k+d
w= *_i32(a,uint32(b)+12)
if uint32(f)<uint32(w){n=e
h=f
o=k
goto f
}
g=f
goto e
g:base.MemoryCopy(m,n+o+20,l2,d)
goto h
}
func Fn11883(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,o,v,c,w,d,x,y,z,p,A,B,e,f,g int32
var C,q,h,i,j,r,s,t,k,u,l,D,E int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
n=int32(*_u16(a,uint32(b)))
if 1<uint32((n-513)&65535){goto a
}
o= *_i32(a,uint32(b)+8)
v=int32(*_u16(a,uint32(o)))
if v!=256{goto a
}
c= *_i32(a,uint32(o)+8)
w=int32(*_u16(a,uint32(c)))
if w!=64{goto a
}
d= *_i32(a,uint32(b)+12)
x=int32(*_u16(a,uint32(d)))
if x!=64{goto a
}
y=int32(*_u8(a,uint32(c)+16))
if y!=6{goto a
}
z=int32(*_u8(a,uint32(d)+16))
if z!=6{goto a
}
p= *_i32(a,uint32(c)+8)
A= *_i32(a,uint32(p)+16)
if A!=4{goto a
}
B= *_i32(a,uint32(p)+20)
if B!=1936287860{goto a
}
e= *_i32(a,uint32(d)+8)
f= *_i32(a,uint32(l1))
if e!=f{goto d
}
e:D=1
*_u8(a,uint32(l1)+4)=uint8(D)
return
b:return
a:if n&64!=0{goto b
}
Fn11672(m,b,8759,l1)
a=m.M
E=m.ExcPending
if E!=0{goto f
}
goto b
d:g= *_i32(a,uint32(e)+16)
C= *_i32(a,uint32(f)+16)
if g!=C{goto a
}
q=20
h=0
if g==h{l=h
goto c
}
i=e+q
j=f+q
r=g
g:s=int32(*_u8(a,uint32(i)))
t=int32(*_u8(a,uint32(j)))
if s==t{goto h
}
l=s-t
c:if l!=0{goto a
}
goto e
h:k=1
u=r-k
if u!=0{i=i+k
j=j+k
r=u
goto g
}
l=h
goto c
f:return
}
func Fn12067(m*base.Module,l0 int32){a:=m.M
var j,b,k,l,n,o,p,d,e,q,r,f,s,t,g,u int32
var c,h,v,i,w int32
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(l0)+12)
n=Fn12068(m,k,l,b+28)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p=int32(*_u8(a,uint32(l0)))
if p==1{goto c
}
d=16384
d:e= *_i32(a,uint32(l0)+12)
if e!=0{goto e
}
t= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=t
g= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+4)=g
Fn13870(m,d,9198677,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=g
f:h= *_i32(a,uint32(c)+4)
if h&64!=0{goto b
}
v= *_i32(a,uint32(c))
i=v-1
*_i32(a,uint32(c))=i
if i!=0{goto b
}
if h&128!=0{goto g
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d=8192
goto d
e:q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+16)=r
*_i32(a,uint32(b)+20)=q
f= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=f
Fn13870(m,d,9198642,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto f
g:Fn38023(m,c)
a=m.M
goto b
}
func Fn12280(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,b,f,i,j,k,l,n,o,p,q,r,s,t,g int32
var u,v,w,d int32
var x,y,e,z int64
h=m.G0
c=h-16
m.G0=c
b=l1
d:f=int32(*_u8(a,uint32(b)+8))
if f!=4{goto e
}
x= *_i64(a,uint32(b))
e=x
f:s=int32(*_u8(a,uint32(l0)+8))
if s&4==0{goto c
}
z=int64(*_u32(a,uint32(l0)+20))
if uint64(z)<=uint64(e){goto c
}
t= *_i32(a,uint32(l0)+16)
g=t+base.I32_wrap_i64(e)<<4
u=int32(*_u8(a,uint32(g)+8))
if u!=0{d=g
goto a
}
c:v=Fn13305(m,l0,e)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
d=v
a:m.G0=c+16
return d
g:n=Fn12083(m,l0,b,c+8,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
switch n-4{case 0:goto h
default:case 2:goto i
}
d=0
goto a
j:l= *_i32(a,uint32(b))
b=l+8
goto d
k:i= *_i32(a,uint32(b))
j=Fn13290(m,l0,i)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
goto a
e:switch f-6{case 0:goto k
default:goto g
case 4:goto j
}
b:return 0
h:y= *_i64(a,uint32(c)+8)
e=y
goto f
i:p= *_i32(a,uint32(c)+8)
q=Fn13290(m,l0,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
d=q
goto a
}
func Fn12555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,o,c,p,q,d,r,b,f,g,s,t,u,v int32
var w,h,x,y,e,z,i,A,j,B,C,D,E int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+8)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==6{goto e
}
d=Fn13649(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{goto b
}
b=d
f=d
f:g= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(g)+20)
t= *_i32(a,uint32(s)+44)
m.T0[t].(func(*base.Module,int32,int32,int32))(m,g,f,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto b
}
v=int32(*_u8(a,uint32(b)+4))
if v&64!=0{goto b
}
w= *_i32(a,uint32(b))
h=w-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l1)+8)
e=l0+y
z=int32(*_u8(a,uint32(e)+9))
if z==0{goto c
}
i= *_i32(a,uint32(e))
A= *_i32(a,uint32(i))
j=A-1
*_i32(a,uint32(i))=j
if j!=0{goto c
}
B= *_i32(a,uint32(e))
Fn13802(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:D= *_i32(a,uint32(l0))
E=m.G0
m.G0=E+32
return D+28
d:base.Wasm_trap_unreachable()
for{}
e:q= *_i32(a,uint32(c))
b=0
f=q
goto f
a:return 0
}
func Fn12748(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,f,l,g,n,h,b,i,o,p,d,e,q,j,r int32
var s int64
if l1==0{goto a
}
k=int32(*_u8(a,uint32(l1)+8))
if k!=10{goto a
}
c= *_i32(a,uint32(l0)+32)
if c==0{goto a
}
f= *_i32(a,uint32(c)+12)
if f==0{goto a
}
l=int32(*_u8(a,uint32(f)))
if l==1{goto a
}
g= *_i32(a,uint32(c))
n=int32(*_u8(a,uint32(g)+27))
if n!=2{goto a
}
h=int32(*_u8(a,uint32(g)+24))
if base.B2i32(3<=uint32(h-129))&base.B2i32(h!=60)!=0{goto a
}
b= *_i32(a,uint32(l1))
i= *_i32(a,uint32(b))
if i==1{goto b
}
*_i32(a,uint32(b))=i-1
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d)+8)
q= *_i32(a,uint32(d)+12)
j= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=q
*_i32(a,uint32(l1))=e
if j&65280==0{goto a
}
r= *_i32(a,uint32(e))
*_i32(a,uint32(e))=r+1
a:return
b:s= *_i64(a,uint32(b)+8)
o= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=o
*_i64(a,uint32(l1))=s
Fn11458(m,b)
a=m.M
p=m.ExcPending
if p==0{return
}
return
}
func Fn12953(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,f,g,o,b,h,d,p,q,e,i,r,s,t,j int32
var k,u,v,w,l int32
_=s
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+4)
c=l0+n
f=int32(*_u8(a,uint32(c)+8))
if f==10{goto a
}
b=c
h=f
b:if 2<=uint32(h&255){goto c
}
l=l1+28
d:return l
a:g= *_i32(a,uint32(c))
o=int32(*_u8(a,uint32(g)+16))
b=g+8
h=o
goto b
c:d= *_i32(a,uint32(b))
p= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(l1)+12)
e=l0+q
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=i
*_i32(a,uint32(e)+4)=p
*_i32(a,uint32(e))=d
if i&65280!=0{goto e
}
f:s=27830836
t= *(*int32)(unsafe.Add(a,_consts[88]))
j=t-1
*(*int32)(unsafe.Add(a,_consts[88]))=j
k= *_i32(a,uint32(l1)+8)
if j==0{goto g
}
h:u=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if u!=1{l=k
goto d
}
v=Fn12112(m,l0,k)
a=m.M
w=m.ExcPending
if w!=0{goto i
}
return v
e:r= *_i32(a,uint32(d))
*_i32(a,uint32(d))=r+1
goto f
g: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
i:return 0
}
func Fn13186(m*base.Module,l0 int32){a:=m.M
var n,o,p,c,e,d,q,r,s,g,t,u,h,v,f,i int32
var b,j,w,x,k,y,z,A int32
var l,B,C,D int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
c=p-32
m.G0=c
e= *_i32(a,uint32(l0)+4)
l= *_i64(a,uint32(e))
*_i64(a,uint32(c))=l
B= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+8)=B
C= *_i64(a,uint32(e)+24)
*_i64(a,uint32(c)+24)=C
D= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c)+16)=D
d=base.I32_wrap_i64(l)
q= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=q
r= *_i32(a,uint32(d)+20)
if r==3{goto d
}
e:k= *(*int32)(unsafe.Add(a,_consts[90]))
y= *_i32(a,uint32(k)+8)
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(k)+20)=3
Fn13187(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
d:Fn13615(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
g= *_i32(a,uint32(d)+12)
if g!=0{goto f
}
g:u= *_i32(a,uint32(d))
Fn14133(m,u)
a=m.M
h= *_i32(a,uint32(d)+16)
v= *(*int32)(unsafe.Add(a,_consts[91]))
if v==0{goto h
}
i:w= *_i32(a,uint32(h))
Fn38023(m,w)
a=m.M
Fn11415(m,h)
a=m.M
x=m.ExcPending
if x==0{goto e
}
b:return
f:m.T0[g].(func(*base.Module,int32))(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto g
h:f=int32(*(*int16)(unsafe.Add(a,_consts[92])))
if f!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[11]))=28
b= -1
a:if base.I32_popcnt(b)!=1{goto k
}
j=b
l: *(*int32)(unsafe.Add(a,_consts[91]))=j
goto i
j:if-2<f{goto m
}
switch f&255-1{case 0:i=200809
goto n
case 1:goto o
default:case 3:goto p
case 5,6:goto q
case 9:goto r
case 10:goto s
}
m:i=f
n:b=i
goto a
r:b=0
goto a
q:b=1
goto a
s:b=2147483647
goto a
p:b=65536
goto a
o:b=131072
goto a
k:j=4096
goto l
}
func Fn13282(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,d,g,p,q,A,B,h,r,s,t,i,u,e,c int32
var C,j,v,w,f,D,k,x,y,l,z,n int32
b= *_i32(a,uint32(l0)+20)
o= *(*int32)(unsafe.Add(a,_consts[93]))
if o==0{n=b
}else{d= *(*int32)(unsafe.Add(a,_consts[60]))
g=12
p=o*g
q=p-g
A=base.I32_div_u_s(q,g)
if A&1!=0{i=b
u=d
}else{B= *_i32(a,uint32(d))
if l0==B{h= *_i32(a,uint32(d)+4)
if uint32(h)<uint32(b){r=h
}else{r=b
}
if uint32(h)<uint32(l1){s=b
}else{s=r
}
t=s
}else{t=b
}
i=t
u=d+12
}
if uint32(q)<12{n=i
}else{e=i
c=u
for{C= *_i32(a,uint32(c))
if l0==C{j= *_i32(a,uint32(c+4))
if uint32(j)<uint32(e){v=j
}else{v=e
}
if uint32(j)<uint32(l1){w=e
}else{w=v
}
f=w
}else{f=e
}
D= *_i32(a,uint32(c+12))
if l0==D{k= *_i32(a,uint32(c+16))
if uint32(k)<uint32(f){x=k
}else{x=f
}
if uint32(k)<uint32(l1){y=f
}else{y=x
}
l=y
}else{l=f
}
z=c+24
if z!=d+p{e=l
c=z
continue
}
break
break
}
n=l
}
}
return n
}
func Fn13368(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,i,o,c,j,f,k,l,g,b,p,d,q,h,e,r int32
var s int32
n=int32(*_u8(a,uint32(l1)))
if n==1{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[94]))
j= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c))
if 96<=uint32(j-f){goto c
}
k=112
l=j-c
if uint32(l)<=uint32(k){goto d
}
g=l
e:b=Fn11462(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
*_i32(a,uint32(b)+8)=c
*(*int32)(unsafe.Add(a,_consts[94]))=b
*_i32(a,uint32(b)+4)=b+g
*_i32(a,uint32(b))=b+112
d=b+16
g:base.MemoryCopy(m,d,l0,int32(92))
q= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=q|33554432
h=d
h:e= *_i32(a,uint32(h)+8)
if e==0{goto a
}
r=int32(*_u8(a,uint32(e)+4))
if r&64!=0{goto a
}
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s+1
a:return h
b:i=Fn11413(m,92)
a=m.M
o=m.ExcPending
if o==0{base.MemoryCopy(m,i,l0,int32(92))
h=i
goto h
}
f:return 0
c: *_i32(a,uint32(c))=f+96
d=f
goto g
d:g=k
goto e
}
func Fn13470(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,g,h,i,e,j,k,c,l,f int32
_=h
b=0
c:d=int32(*_u8(a,uint32(l1+b)))
if uint32((d-97)&255)<26{goto a
}
if d&255==95{goto a
}
if 25<uint32((d-65)&255){goto d
}
a:b=b+1
goto c
d:if b==0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[95]))
if e!=0{goto f
}
g:c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
if b!=0{goto h
}
i: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=c
f=0
*_u8(a,uint32(b+c+20))=uint8(f)
return f
e:g= *(*int32)(unsafe.Add(a,_consts[96]))
h=Fn11970(m,g,8665385,0)
a=m.M
i=m.ExcPending
if i==0{return-1
}
b:return 0
f:j= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,1,262,0,l1,b,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto g
h:base.MemoryCopy(m,c+20,l1,b)
goto i
}
func Fn13621(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,c,e,d,g,h,f,p,i,q,b,j,r,k int32
var s int32
var t int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
c=o-16
m.G0=c
e= *_i32(a,uint32(l0)+4)
if e&4194304!=0{goto d
}
if e&16777216==0{goto a
}
b= *_i32(a,uint32(l0))
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto a
}
r= *_i32(a,uint32(b))
k=r-1
*_i32(a,uint32(b))=k
if k!=0{goto a
}
if j&128!=0{goto e
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(d))
if g!=0{goto f
}
g:if e&1048576!=0{goto a
}
if l1!=0{goto h
}
Fn11415(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
f:h=d+4
f=h
i:t= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=t
Fn13621(m,c+8,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
i=f+8
if uint32(i)<uint32(h+g<<3){f=i
goto i
}
goto g
b:return
h:Fn38023(m,d)
a=m.M
goto a
e:Fn38023(m,b)
a=m.M
goto a
}
func Fn13668(m*base.Module,l0 int32)int32{a:=m.M
var b,f,j,g,h,c,k,l,n,o,p,q,r,s,t,d int32
var u int32
var v,w int64
var e,x,i float64
b=l0
c:f=int32(*_u8(a,uint32(b)+8))
if f!=10{goto d
}
u= *_i32(a,uint32(b))
b=u+8
goto c
e:return d
d:switch f-3{case 0:goto a
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
case 6:goto k
default:}
l:return 0
b:goto e
k:t= *_i32(a,uint32(b))
w= *_i64(a,uint32(t)+8)
d=base.B2i32(w!=0)
goto b
j:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+20)
q= *_i32(a,uint32(p)+72)
if q==3658{goto m
}
r=Fn13669(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto n
}
return r
i:l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+24)
return base.B2i32(n!=0)
a:return 1
h:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+16)
if 1<uint32(h){goto a
}
c=0
if h==c{d=c
goto b
}
k=int32(*_u8(a,uint32(g)+20))
if k==48{d=c
goto b
}
goto a
g:e= *_f64(a,uint32(b))
if base.F64_ne(e,e)!=0{goto o
}
i=e
p:if base.F64_ne(i,float64(0))!=0{goto a
}
goto l
f:v= *_i64(a,uint32(b))
return base.B2i32(v!=0)
o:Fn13644(m,18)
a=m.M
j=m.ExcPending
if j==0{x= *_f64(a,uint32(b))
i=x
goto p
}
n:return 0
m:return 1
}
func Fn13727(m*base.Module,l0 int32)int32{a:=m.M
var e,q,g,r,s,b,h,i,j,t,k,u,l,v,c,w int32
var x,y,z,A,B,n,o,C,p,D,f,d,E,F,G,H int32
var I,J int32
e=0
q= *_i32(a,uint32(l0)+24)
if q==e{goto c
}
g=Fn11660(m,128)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+24)
if s==0{f=g
goto b
}
b=l0+49
h=g
i=e
d:j=b-9
t=int32(*_u8(a,uint32(b)))
if t!=0{goto e
}
f:l=Fn11648(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(b-17))
if c!=0{goto g
}
n=l
h:o=Fn11664(m,h,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=i+1
D= *_i32(a,uint32(l0)+24)
if uint32(p)<uint32(D){b=b+24
h=o
i=p
goto d
}
f=o
b:d= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(d)+4))
if E&64==0{goto i
}
j:G=Fn11649(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11653(m,546,G,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return I
c:f=e
goto b
a:return 0
e:k= *_i32(a,uint32(j))
u= *_i32(a,uint32(k))
*_i32(a,uint32(k))=u+1
goto f
g:w=int32(*_u8(a,uint32(c)+4))
if w&64==0{goto k
}
l:y=Fn11649(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn11653(m,549,y,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=A
goto h
k:x= *_i32(a,uint32(c))
*_i32(a,uint32(c))=x+1
goto l
i:F= *_i32(a,uint32(d))
*_i32(a,uint32(d))=F+1
goto j
}
func Fn13907(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,g,h,v,b,c,d,i,w,x,j,k,e,y int32
var z,A,B,l,f,C,n,o,p,q,r,D int32
_=w
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
if l1==0{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[98]))
if g!=0{goto f
}
g:b= *(*int32)(unsafe.Add(a,_consts[99]))
c=l1
d=l0
h:i= *(*int32)(unsafe.Add(a,_consts[100]))
if i!=0{goto i
}
j:j=16384
if uint32(j)<=uint32(c){goto k
}
k=c
l:e=Fn37951(m,d,1,k,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto m
}
if 0<=e{goto b
}
n: *(*int32)(unsafe.Add(a,_consts[101]))=255
Fn10920(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=d
o:q=p-l0
p:r=q
q:D=m.G0
m.G0=D+32
return r
d:base.Wasm_trap_unreachable()
for{}
e:r=0
goto q
f:h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h!= -1{q=h
goto p
}
goto g
a:return 0
i:w=m.T0[i].(func(*base.Module,int32,int32)int32)(m,d,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto j
b:n=d+e
o=c-e
if o!=0{c=o
d=n
goto h
}
p=n
goto o
k:k=j
goto l
m:z= *_i32(a,uint32(b)+68)
if z<0{goto r
}
B=Fn37920(m,b)
a=m.M
l= *_i32(a,uint32(b))
if B==0{f=l
goto c
}
Fn37921(m,b)
a=m.M
f=l
c:if int32(uint32(f)>>5)&1!=0{goto n
}
goto b
r:A= *_i32(a,uint32(b))
f=A
goto c
}
func Fn14094(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,h,A,n,o,p,B,i,b,c,q,C,r,s,t,D int32
var e,u,v,w,E,f,g,F,j,k,x,l,y,G,H,I int32
var J,d int32
_=C
z=m.G0
h=z-16
m.G0=h
if l0<0{goto h
}
A= *(*int32)(unsafe.Add(a,_consts[102]))
if A<=l0{goto i
}
n= *(*int32)(unsafe.Add(a,_consts[103]))
if n==0{goto j
}
o=n+l0*20
p= *_i32(a,uint32(o))
if 0<=p{i=p
goto e
}
B=int32(*_u8(a,uint32(o)+8))
if B!=1{i=l0
goto e
}
*(*int32)(unsafe.Add(a,_consts[11]))=8
i= -1
e:b=i
d:if b<0{goto k
}
c=0
q= *(*int32)(unsafe.Add(a,_consts[102]))
C=base.B2i32(b<c)
if b<c{goto f
}
if q<=b{goto f
}
r= *(*int32)(unsafe.Add(a,_consts[103]))
if r==0{goto l
}
s=r+b*20
t= *_i32(a,uint32(s))
if 0<=t{e=t
goto c
}
D=int32(*_u8(a,uint32(s)+8))
if D!=1{e=b
goto c
}
*(*int32)(unsafe.Add(a,_consts[11]))=8
g=0
m:if g!=0{goto g
}
*(*int32)(unsafe.Add(a,_consts[11]))=28
d= -1
a:m.G0=h+16
return d
h:b=l0
goto d
i:b=l0
goto d
j:b=l0
goto d
k:d= -1
goto a
b:g=f
goto m
c:if q<=e{f=c
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[103]))
if u==0{f=c
goto b
}
v=u+e*20
w= *_i32(a,uint32(v)+12)
if w==0{f=c
goto b
}
E= *_i32(a,uint32(v)+16)
*_i32(a,uint32(h+12))=E
f=w
goto b
f:if b<c{f=c
goto b
}
e=b
goto c
l:e=b
goto c
g:F=Fn37997(m,g)
a=m.M
j=m.Gophper.File_lock(m,b,g,F,l1)
a=m.M
if j!=27{goto n
}
H=Fn14117(m)
a=m.M
I=m.ExcPending
if I!=0{goto o
}
if H!=0{goto g
}
p: *(*int32)(unsafe.Add(a,_consts[11]))=j
d= -1
goto a
q:J=int32(int64(x)|int64(y))
*_u8(a,uint32(l)+uint32(_consts[104]))=uint8(J)
d=k
goto a
n:if j!=0{goto p
}
k=0
if 1023<b{d=k
goto a
}
x=int32(1)<<(uint(b&7)%32)
l=int32(uint32(b)>>3)
y=int32(*_u8(a,uint32(l)+uint32(_consts[104])))
if l1&8==0{goto q
}
G=y&int32(int64(x)^int64(int32(-1)))
*_u8(a,uint32(l)+uint32(_consts[104]))=uint8(G)
d=k
goto a
o:return 0
}
func Fn14106(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,b,f,H,g,q,I,J,h,r,s,t,u,v,w,i int32
var x,K,L,y,j,N,O,k,P,e,Q,l,n,z,R,S int32
var c,A,o,B,T,p,C,d int32
var D,E,F,U int64
G=m.G0
b=G-8208
m.G0=b
f= -1
H=m.G0
g=H-16
m.G0=g
q=Fn14097(m,l0,g+12,28254700,28254704,1)
a=m.M
if q==f{goto f
}
I= *(*int32)(unsafe.Add(a,_consts[105]))
J=m.G0
h=J-96
m.G0=h
r=Fn37751(m,q,1,I,h+32)
a=m.M
if r!=0{goto g
}
s=0
h:m.G0=h+96
t=s
i:m.G0=g+16
if t!=0{d=f
goto a
}
u=0
if l1==u{d=u
goto a
}
v=int32(*_u8(a,uint32(l0)))
if v!=47{goto j
}
k=l0
k:P=Fn37997(m,k)
a=m.M
e=m.Gophper.Path_access(m,k,P,l1)
a=m.M
if e==0{d=e
goto a
}
if e==44{goto l
}
*(*int32)(unsafe.Add(a,_consts[11]))=e
b:d= -1
a:m.G0=b+8208
return d
f: *(*int32)(unsafe.Add(a,_consts[11]))=44
t=f
goto i
m:s= -1
goto h
g: *(*int32)(unsafe.Add(a,_consts[11]))=r
goto m
j:if v==0{goto n
}
w=b+4112
i= *(*int32)(unsafe.Add(a,_consts[106]))
if w==0{goto o
}
K=Fn37997(m,i)
a=m.M
if 4096<uint32(K+1){goto p
}
L=Fn37991(m,w,i)
a=m.M
y=L
q:j=y
d:if j==0{goto b
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
N=Fn37958(m,b+16,4096,8609615,b)
a=m.M
O=m.ExcPending
if O!=0{goto r
}
if 4096<=uint32(N){goto s
}
k=b+16
goto k
n: *(*int32)(unsafe.Add(a,_consts[11]))=44
goto b
o:x=Fn37993(m,i)
a=m.M
if x!=0{y=x
goto q
}
*(*int32)(unsafe.Add(a,_consts[11]))=48
j=0
goto d
p: *(*int32)(unsafe.Add(a,_consts[11]))=68
j=0
goto d
r:return 0
s: *(*int32)(unsafe.Add(a,_consts[11]))=37
goto b
l:Q=m.G0
l=Q-16
m.G0=l
n=Fn14097(m,l0,l+12,28254700,28254704,1)
a=m.M
z= -1
if n==z{goto t
}
R= *(*int32)(unsafe.Add(a,_consts[105]))
S=m.G0
c=S-96
m.G0=c
if 7<uint32(l1){goto u
}
A=Fn37751(m,n,1,R,c+32)
a=m.M
if A!=0{goto v
}
o=0
if l1==o{p=o
goto e
}
B=Fn37746(m,n,c+8)
a=m.M
if B!=0{goto w
}
T=int32(*_u8(a,uint32(c)+48))
if T==3{goto x
}
D=2
y:if 4<=uint32(l1){goto z
}
E=0
A:F=base.I64_extend_i32_u(l1<<5&64)|E
U= *_i64(a,uint32(c)+24)
if F&U==F{p=o
goto e
}
*(*int32)(unsafe.Add(a,_consts[11]))=2
c:p= -1
e:m.G0=c+96
C=p
B:m.G0=l+16
d=C
goto a
t: *(*int32)(unsafe.Add(a,_consts[11]))=44
C=z
goto B
u: *(*int32)(unsafe.Add(a,_consts[11]))=28
goto c
v: *(*int32)(unsafe.Add(a,_consts[11]))=A
goto c
w: *(*int32)(unsafe.Add(a,_consts[11]))=B
goto c
x:D=16384
goto y
z:E=D
goto A
}
func Fn14211(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,r,h,s,t,u,i,j,c,k,v,w,x,y,z int32
var A,l,d,n,B,o,C,e,f,D,p,q,E int32
g= *_i32(a,uint32(l1))
b=g+l3
if b<76695843{goto e
}
f:Fn14151(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn14149(m,9722699)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:j=2
c=l3<<(uint(j)%32)
k=i<<(uint(j)%32)
if k!=0{goto h
}
i:if c!=0{goto j
}
k:z= *_i32(a,uint32(l0))
if b<z{goto l
}
m:o=0
*_i32(a,uint32(l0)+8)=o
*_i32(a,uint32(l0))=b
if o<b{goto n
}
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+8)=0
c:return
o:u= *_i32(a,uint32(l1))
i=u
goto b
e:r= *_i32(a,uint32(l0)+4)
if b<=r{i=g
goto b
}
h=Fn31607(m,l0,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h==0{goto o
}
if h== -2{goto g
}
goto f
a:return
h:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,v+c,w,k)
goto i
j:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l2)+12)
base.MemoryCopy(m,x,y,c)
goto k
l:A= *_i32(a,uint32(l0)+12)
l=b
d=A+b<<2
p: *_i32(a,uint32(d))=0
n=l+1
B= *_i32(a,uint32(l0))
if n<B{l=n
d=d+4
goto p
}
goto m
n:C= *_i32(a,uint32(l0)+12)
e=C+b<<2-4
f=b+1
q:D= *_i32(a,uint32(e))
if D!=0{goto c
}
*_i32(a,uint32(l0))=f-2
p=1
q=f-p
if p<q{e=e-4
f=q
goto q
}
goto d
goto d
}
func Fn14348(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,d,n,e,o,p,q,r,s,t,u,f,g,h,c int32
var i,v,w,j,x,k int32
var y int64
l=m.G0
b=l-32
m.G0=b
d= *_i32(a,uint32(l0)+4)
n=int32(*_u8(a,uint32(d)+8))
if n&1==0{goto b
}
*_i64(a,uint32(b)+24)=0
y= *_i64(a,uint32(d))
Fn14317(m,b+24,y)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn14316(m,b+24,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn14347(m,l0,-3,b+24,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto c
}
d:u= *(*int32)(unsafe.Add(a,_consts[41]))
if u!=0{goto e
}
f=0
f:i=f
g:v=int32(*_u16(a,uint32(l0)+80))
w=v|8
*_u16(a,uint32(l0)+80)=uint16(w)
j=i
h:Fn13803(m,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=j
i:m.G0=b+32
return k
b:e=0
Fn10898(m,e,8,8955991,e)
a=m.M
o=m.ExcPending
if o==0{k= -1
goto i
}
a:return 0
j:g= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(g)+16)
if uint32(h)<uint32(l2){goto k
}
c=l2
l:if c!=0{goto m
}
n:if 0<c{j=c
goto h
}
i=c
goto g
c:t=int32(*_u8(a,uint32(b)+16))
if t==6{goto j
}
goto d
e:f= -1
goto f
k:c=h
goto l
m:base.MemoryCopy(m,l1,g+20,c)
goto n
}
func Fn14432(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,r,f,g,c,h,d,i,b,s,t,u,e int32
var v,j,k,l,w,x int32
n=l1
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0))
if f==0{goto c
}
c=f
d:h=r+2
d= *_i32(a,uint32(l0)+12)
if uint32(h)<=uint32(d){goto a
}
if d!=0{goto e
}
i=256
f:b=i
g:if uint32(b)<uint32(h){b=b<<1
goto g
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+4)
e=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,c,s,b)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
if e==0{goto a
}
j= *_i32(a,uint32(l0)+12)
k=b-j
if k!=0{goto i
}
j: *_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+4)=e
a:l= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=l+1
w= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(l+w))=uint8(n)
x=m.G0
m.G0=x+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g=27832196
*_i32(a,uint32(l0))=g
c=g
goto d
e:i=d
goto f
h:return
i:base.MemoryFill(m,e+j,int32(0),k)
goto j
}
func Fn14469(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,p,g,h,q,r,s,i,t,j,k,l,n int32
var u,b,v,o,w int32
if l0!= -1{goto a
}
b:return
a:c=1
*_i32(a,uint32(l1)+4)=c
d= *_i32(a,uint32(l1)+16)
e=d+c
f= *_i32(a,uint32(l1)+20)
if uint32(e)<uint32(f){goto c
}
g=f+1
*_i32(a,uint32(l1)+20)=g
h= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+12)
r= *_i32(a,uint32(h))
s= *_i32(a,uint32(r)+4)
i=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,h,q,g<<2)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
*_i32(a,uint32(l1)+12)=i
j= *_i32(a,uint32(l1)+16)
k=j
l=j+1
n=i
e: *_i32(a,uint32(l1)+16)=l
*_i32(a,uint32(n+k<<2))=l0
if l0==10{goto f
}
g:b=int32(*_u16(a,uint32(l1)+284))
v=int32(*_u16(a,uint32(l1)+286))
if b==v{goto h
}
if b!=0{goto i
}
o=63
j: *_u16(a,uint32(l1)+284)=uint16(o)
w= *_i32(a,uint32(l1+b<<2)+28)
*_i32(a,uint32(l1)+288)=w
goto b
c:p= *_i32(a,uint32(l1)+12)
k=d
l=e
n=p
goto e
d:return
f:u= *_i32(a,uint32(l1)+292)
*_i32(a,uint32(l1)+292)=u-1
goto g
h: *_i32(a,uint32(l1)+288)=0
return
i:o=b-1
goto j
}
func Fn14575(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,h,i,j,k,c int32
a=27832384
b:d= *(*int32)(unsafe.Add(b,uint32(a-96)))
if d==l0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+-64)))
if e==l0{goto d
}
f= *(*int32)(unsafe.Add(b,uint32(a-32)))
if f==l0{goto e
}
g= *(*int32)(unsafe.Add(b,uint32(a)))
if g==l0{c=a
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a+32)))
if h==l0{goto f
}
i= *(*int32)(unsafe.Add(b,uint32(a- -64)))
if i==l0{goto g
}
j= *(*int32)(unsafe.Add(b,uint32(a+96)))
if j==l0{goto h
}
k= *(*int32)(unsafe.Add(b,uint32(a+128)))
if k==l0{goto i
}
if uint32(a+160)<27837152{a=a+256
goto b
}
return 0
a:return c
c:c=a-96
goto a
d:return a+ -64
e:return a-32
f:return a+32
g:return a- -64
h:return a+96
i:return a+128
}
func Fn14654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,e,n,f,o,p,K,q,r,s,L,N,O,P,g,t int32
var h,u,Q,v,w,x,y,b,i,c,z,R,S,T,A,B int32
var C,D,j,E,U,k,V,W,F,G,X,Y,H,I,J,d int32
var Z int32
l=598
if l2==0{d=l
goto a
}
e= *_i32(a,uint32(l2)+24)
if e==0{d=l
goto a
}
n=int32(*_u8(a,uint32(e)))
if n==0{goto b
}
f=e+1
o=n
d:p=base.I32_extend8_s(o)
if uint32(p)<=127{goto e
}
q=0
f:if q==0{goto g
}
s= *_i32(a,uint32(l0)+68)
L= *_i32(a,uint32(s)+28)
if L!=0{goto h
}
i:P= *_i32(a,uint32(l0)+256)
if P==0{goto b
}
j:g= *_i32(a,uint32(l2)+24)
t=int32(*_u8(a,uint32(g)))
if t!=0{goto k
}
l: *_i32(a,uint32(l2)+24)=g
b:x=555
y= *_i32(a,uint32(l3))
if y==0{d=x
goto a
}
b=y
i=l3+4
m:c= *_i32(a,uint32(l2)+24)
if c!=0{goto n
}
o:J= *_i32(a,uint32(i))
if J!=0{b=J
i=i+4
goto m
}
d=x
a:Fn14611(m,l0,l1,l2,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
p:return
e:K= *_i32(a,uint32(p<<2)+uint32(_consts[107]))
q=int32(uint32(K)>>6)&1
goto f
g:r=int32(*_u8(a,uint32(f)))
if r!=0{f=f+1
o=r
goto d
}
goto b
h:Fn14611(m,l0,l1,l2,550)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O= *_i32(a,uint32(s)+28)
if O!=0{goto j
}
goto i
c:return
k:h=g
u=t
q:Q=Fn14713(m,base.I32_extend8_s(u))
a=m.M
*_u8(a,uint32(h))=uint8(Q)
v=h+1
w=int32(*_u8(a,uint32(v)))
if w!=0{h=v
u=w
goto q
}
goto l
n:z=int32(*_i8(a,uint32(c)))
R=Fn14713(m,z)
a=m.M
S=int32(*_i8(a,uint32(b)))
T=Fn14713(m,S)
a=m.M
if R==T{goto r
}
F=c
G=b
s:X=int32(*_i8(a,uint32(F)))
Y=int32(*_i8(a,uint32(G)))
if Y<X{goto t
}
H= -1
u:I=H
v:if I==0{goto p
}
goto o
r:A=c
B=b
C=z
w:if C&255==0{goto x
}
D=1
j=A+D
E=int32(*_i8(a,uint32(j)))
U=Fn14713(m,E)
a=m.M
k=B+D
V=int32(*_i8(a,uint32(k)))
W=Fn14713(m,V)
a=m.M
if U==W{A=j
B=k
C=E
goto w
}
F=j
G=k
goto s
x:I=0
goto v
t:H=1
goto u
}
func Fn14965(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,c,j,d,k,l,n,o,e,f,g int32
h= *_i32(a,uint32(l1)+uint32(_consts[108]))
*_i32(a,uint32(l0)+uint32(_consts[109]))=h
b= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l1)+12)
c=b+i
*_i32(a,uint32(l0)+uint32(_consts[110]))=c
*_i32(a,uint32(l0)+uint32(_consts[111]))=c
j= *_i32(a,uint32(l1)+8)
d=b+j
*_i32(a,uint32(l0)+uint32(_consts[112]))=d
*_i32(a,uint32(l0)+uint32(_consts[113]))=d
k= *_i32(a,uint32(l1)+uint32(_consts[114]))
if k!=0{*_i64(a,uint32(l0)+uint32(_consts[115]))=4294967297
l= *_i32(a,uint32(l1)+uint32(_consts[116]))
*_i32(a,uint32(l0)+uint32(_consts[116]))=l
n= *_i32(a,uint32(l1)+uint32(_consts[117]))
*_i32(a,uint32(l0)+uint32(_consts[117]))=n
*_i32(a,uint32(l0)+12)=l1+10280
*_i32(a,uint32(l0)+8)=l1+4120
*_i32(a,uint32(l0)+4)=l1+6176
*_i32(a,uint32(l0))=l1+16
o= *_i32(a,uint32(l1)+uint32(_consts[118]))
f=26676
g=o
}else{e=0
*_i32(a,uint32(l0)+uint32(_consts[115]))=e
f=29964
g=e
}
*_i32(a,uint32(l0+f))=g
return
}
func Fn15004(m*base.Module,l0 int32)int32{a:=m.M
var d,i,j,b,k,l,e,g,f,c int32
var h int64
d= -2
if l0==0{c=d
}else{i= *_i32(a,uint32(l0)+32)
if i==0{c=d
}else{j= *_i32(a,uint32(l0)+36)
if j==0{c=d
}else{b= *_i32(a,uint32(l0)+28)
if b==0{c=d
}else{k= *_i32(a,uint32(b))
if k!=l0{c=d
}else{l= *_i32(a,uint32(b)+4)
if 31<uint32(l-16180){c=d
}else{e=0
*_i32(a,uint32(b)+52)=e
h=0
*_i64(a,uint32(b)+44)=h
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(l0)+44)=e
*_i64(a,uint32(l0)+20)=h
*_i32(a,uint32(l0)+8)=e
g= *_i32(a,uint32(b)+12)
if g!=0{*_i32(a,uint32(l0)+48)=g&1
}else{}
*_i64(a,uint32(b)+60)=0
*_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+24)=32768
*_i64(a,uint32(b)+16)= -4294967296
*_i64(a,uint32(b)+4)=16180
*_i64(a,uint32(b)+uint32(_consts[119]))= -4294967295
f=b+1332
*_i32(a,uint32(b)+112)=f
*_i32(a,uint32(b)+84)=f
*_i32(a,uint32(b)+80)=f
c=e
}
}
}
}
}
}
return c
}
func Fn15027(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,e,g,h,c,i,j,d,k,l,n,o int32
_=n
f=m.G0
b=f-16
m.G0=b
e= *_i32(a,uint32(l0)+108)
if e!=0{goto c
}
d:switch l1+5{case 0,5:goto b
default:}
h= *_i32(a,uint32(l0)+56)
if h!=0{goto b
}
*_i32(a,uint32(l0))=0
b: *_i32(a,uint32(l0)+104)=l1
if l1== -4{goto a
}
if l2==0{goto a
}
c= *_i32(a,uint32(l0)+24)
i=Fn37997(m,c)
a=m.M
j=Fn37997(m,l2)
a=m.M
d=Fn38022(m,i+j+3)
a=m.M
*_i32(a,uint32(l0)+108)=d
if d==0{goto e
}
k=Fn37997(m,c)
a=m.M
l=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=9614983
*_i32(a,uint32(b))=c
n=Fn37958(m,d,k+l+3,8606163,b)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
a:m.G0=b+16
return
c:g= *_i32(a,uint32(l0)+104)
if g!= -4{goto g
}
h: *_i32(a,uint32(l0)+108)=0
goto d
g:Fn38023(m,e)
a=m.M
goto h
e: *_i32(a,uint32(l0)+104)= -4
goto a
f:return
}
func Fn15062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,l,n,o,g,h,i,j,p,q,b,r,c,e,k,s int32
var d int64
f=l1
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
m.G0=o-32
g= -2
if l0==0{e=g
goto a
}
if 1<uint32(f){e=g
goto a
}
h= *_i32(a,uint32(l0)+36)
if h==0{goto c
}
j=h
d:p= *_i32(a,uint32(l0)+40)
if p==0{goto e
}
f:q= *_i32(a,uint32(l0)+44)
b=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,q,64116,1)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
if b==0{goto h
}
*_i32(a,uint32(l0)+32)=b
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=10
c=0
*_i32(a,uint32(b)+3172)=c
d=0
*_i64(a,uint32(b)+28)=d
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+8)=d
*_i32(a,uint32(b)+3156)=c
*_u8(a,uint32(b)+40)=uint8(f)
*_i64(a,uint32(b)+3148)=d
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+44)=c
e=c
a:k=e
i:s=m.G0
m.G0=s+32
return k
b:base.Wasm_trap_unreachable()
for{}
c:i=10293
*_i32(a,uint32(l0)+36)=i
j=i
goto d
e: *_i32(a,uint32(l0)+40)=10294
goto f
g:return 0
h:k= -3
goto i
}
func Fn15183(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,o,p,q,c,r,g,h,b,s,t,i,u,f,v int32
var w,x,y,j,z,A,B,C,D,k,d,l,E int32
e=0
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
m.G0=p-32
if l0==0{d=e
goto b
}
if l1==0{d=e
goto b
}
q= *_i32(a,uint32(l0)+4)
c=Fn15163(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{d=e
goto b
}
g= *_i32(a,uint32(l0)+4)
if g!=0{goto g
}
c:d=c
b:l=d
h:E=m.G0
m.G0=E+32
return l
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:h= *_i32(a,uint32(l0))
b=h
i:s= *_i32(a,uint32(b))
if s==0{goto d
}
t= *_i32(a,uint32(b+16))
i=b+4
u= *_i32(a,uint32(i))
f=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,t,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto e
}
w= *_i32(a,uint32(i))
x= *_i32(a,uint32(b+8))
y= *_i32(a,uint32(b+12))
j=0
z=Fn15168(m,c,w,x,y,f,j,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if 0<z{goto d
}
if l2==0{goto e
}
B= *_i32(a,uint32(b+4))
m.T0[l2].(func(*base.Module,int32,int32))(m,f,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e:Fn15165(m,c,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=0
goto h
d:k=b+20
if uint32(k)<uint32(h+g*20){b=k
goto i
}
goto c
goto c
}
func Fn15239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,x,y,z,A,B,C,b,d,k,e,f,g,l,n,o int32
var h,p,q,r,D,i,j,s,t,u,v,E,w,F int32
_=A
c= *_i32(a,uint32(l0)+36)
x=int32(*_u8(a,uint32(c)+52))
if x&64!=0{b=c
goto a
}
y= *_i32(a,uint32(c)+20)
z= *_i32(a,uint32(c)+16)
if 249<y-z{b=c
goto a
}
A=Fn15280(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(l0)+36)
b=C
a:d= *_i32(a,uint32(b)+16)
k=int32(*_u8(a,uint32(d)))
if k!=0{goto d
}
q=l1
r=d
e:D=int32(*_u8(a,uint32(q)))
i=r
j=0
s=D
f:if s==0{goto g
}
h:v=Fn15199(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if l1==v{goto i
}
w=v
j:return w
b:return 0
d:e=l1
f=d
g=k
k:l=int32(*_u8(a,uint32(e)))
if g!=l{i=f
j=g
s=l
goto f
}
n=1
o=e+n
h=f+n
p=int32(*_u8(a,uint32(h)))
if p!=0{e=o
f=h
g=p
goto k
}
q=o
r=h
goto e
c: *_i32(a,uint32(b)+16)=i
F= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=F+(i-d)
return 1
g:t=j-9
if int32(1)<<(uint(t)%32)&8388627!=0{goto l
}
u=0
m:if u!=0{goto c
}
if j==62{goto c
}
goto h
l:u=base.B2i32(uint32(t)<=23)
goto m
i:w=1
goto j
}
func Fn15379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,b,u,j,v,w,n,k,o,d,p,e,x,q,r,l int32
var s,f,g,h,y,z,i int32
var c int64
if l2==0{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[t].(func(*base.Module,int32)int32)(m,60)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if b!=0{goto g
}
j=27899024
if l0!=0{goto h
}
f=j
g=l2
h=0
a:y= *_i32(a,uint32(f))
m.T0[y].(func(*base.Module,int32))(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
i=h
b:return i
f:return 0
h:n= *_i32(a,uint32(l0)+80)
if n==0{goto i
}
k=0
o= -1
if l2==k{l=o
goto d
}
d=n
j:if d==0{l=o
goto d
}
p= *_i32(a,uint32(d)+16)
if p!=0{goto k
}
e:r= *_i32(a,uint32(d)+20)
if r!=0{d=r
goto j
}
l=0
d:s=l
l:if s!=0{i=k
goto b
}
f=j
g=l2
h=k
goto a
m:v= *(*int32)(unsafe.Add(a,_consts[121]))
if v==0{i=b
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[122]))
if w==0{i=b
goto b
}
f=28160044
g=b
h=b
goto a
c:return 0
g:c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+8)=l2
goto m
i:f=j
g=l2
h=0
goto a
k:e=p
n:if uint32(l2)<uint32(e+20){goto o
}
x= *_i32(a,uint32(e)+4)
if!(uint32(x)<uint32(l2)){s=1
goto l
}
o:q= *_i32(a,uint32(e))
if q!=0{e=q
goto n
}
goto e
goto e
}
func Fn15392(m*base.Module,l0 int32){a:=m.M
var y,o,p,bW,q,r,f,as,at,au,av,aw,ax,z,ay,az int32
var A,aA,aB,B,aC,aD,aE,aF,C,D,E,F,aG,aH,G,aI int32
var aJ,aK,b,aL,H,aM,bX,bY,bZ,b0,b1,b2,aN,I,J,aO int32
var b3,g,b4,b5,b6,b7,s,t,h,aP,aQ,aR,aS,aT,aU,K int32
var aV,aW,L,aX,aY,N,aZ,a0,a1,a2,O,P,Q,R,a3,a4 int32
var S,a5,a6,a7,c,a8,T,a9,b8,b9,ca,cb,cc,cd,ba,U int32
var V,bb,ce,i,cf,cg,ch,ci,u,v,j,bc,bd,be,bf,bg int32
var bh,W,bi,bj,X,bk,bl,Y,bm,bn,bo,bp,Z,aa,ab,ac int32
var bq,br,ad,bs,bt,bu,d,bv,ae,bw,cj,ck,cl,cm,cn,co int32
var bx,af,ag,by,cp,k,cq,cr,cs,ct,w,x,l,bz,bA,bB int32
var bC,bD,bE,ah,bF,bG,ai,bH,bI,aj,bJ,bK,bL,bM,ak,al int32
var am,an,bN,bO,ao,bP,bQ,bR,e,bS,ap,bT,cu,cv,cw,cx int32
var cy,cz,bU,aq,ar,bV,cA,n,cB,cC,cD,cE int32
_,_,_,_=b6,ch,cs,cD
y= *_i32(a,uint32(l0)+32)
if y==0{goto a
}
o= *_i32(a,uint32(y)+48)
p= *_i32(a,uint32(y)+44)
bW= *_i32(a,uint32(l0)+48)
switch bW-1{case 0,1,2:goto u
case 3,4:goto v
default:}
a:return
v:if p==0{goto o
}
u= *_i32(a,uint32(p)+60)
v= *_i32(a,uint32(l0)+8)
j=0
if u==j{k=j
goto b
}
if v==0{k=j
goto b
}
bc= *_i32(a,uint32(u)+4)
if bc==0{k=j
goto b
}
bd= *_i32(a,uint32(u)+16)
be=base.I32_rotl(bd,int32(15))
bf=bd^15104
bg=int32(*_u8(a,uint32(v)))
if bg!=0{goto w
}
Y=bf
bm=be
x:bn= *_i32(a,uint32(u))
bo=Y*81
bp=7
Z=5
aa=base.I32_rotl(bo+base.I32_rotl(bm+Y*9,bp)*Z,bp)*Z
ab=aa^bo+base.I32_rotl(aa,int32(14))
ac=ab^aa+base.I32_rotl(ab,int32(26))
bq=ac^ab+base.I32_rotl(ac,Z)
br=bq^ac+base.I32_rotl(bq,int32(24))
ad=bc-1
bs=br&ad
bt=bn+bs*20
bu= *_i32(a,uint32(bt))
if bu==0{k=j
goto b
}
d=bt
bv=bu
ae=0
y:if bv!=br|-2147483648{goto g
}
bw= *_i32(a,uint32(d)+4)
cj= *_i32(a,uint32(u)+12)
if cj==0{goto h
}
if v!=bw{goto h
}
ck= *_i32(a,uint32(d)+8)
if ck!=0{goto h
}
cl= *_i32(a,uint32(d)+12)
if cl==0{goto p
}
h:cm=Fn37990(m,bw,v)
a=m.M
if cm!=0{goto g
}
cn= *_i32(a,uint32(d)+8)
if cn!=0{goto g
}
co= *_i32(a,uint32(d)+12)
if co==0{goto p
}
g:bx=ae+(bs+1)
if bx&ad!=0{goto z
}
af=bn
A:ag= *_i32(a,uint32(af))
if ag==0{k=j
goto b
}
by=ae+1
if uint32(by)<=uint32((bx-ag)&ad){d=af
bv=ag
ae=by
goto y
}
k=j
b:if k!=l0{goto o
}
cq= *_i32(a,uint32(p)+60)
cr= *_i32(a,uint32(l0)+8)
cs=Fn15185(m,cq,cr,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto f
}
o:if o==0{goto a
}
w= *_i32(a,uint32(o)+60)
x= *_i32(a,uint32(l0)+8)
l=0
if w==l{n=l
goto c
}
if x==0{n=l
goto c
}
bz= *_i32(a,uint32(w)+4)
if bz==0{n=l
goto c
}
bA= *_i32(a,uint32(w)+16)
bB=base.I32_rotl(bA,int32(15))
bC=bA^15104
bD=int32(*_u8(a,uint32(x)))
if bD!=0{goto B
}
aj=bC
bJ=bB
C:bK= *_i32(a,uint32(w))
bL=aj*81
bM=7
ak=5
al=base.I32_rotl(bL+base.I32_rotl(bJ+aj*9,bM)*ak,bM)*ak
am=al^bL+base.I32_rotl(al,int32(14))
an=am^al+base.I32_rotl(am,int32(26))
bN=an^am+base.I32_rotl(an,ak)
bO=bN^an+base.I32_rotl(bN,int32(24))
ao=bz-1
bP=bO&ao
bQ=bK+bP*20
bR= *_i32(a,uint32(bQ))
if bR==0{n=l
goto c
}
e=bQ
bS=bR
ap=0
D:if bS!=bO|-2147483648{goto i
}
bT= *_i32(a,uint32(e)+4)
cu= *_i32(a,uint32(w)+12)
if cu==0{goto j
}
if x!=bT{goto j
}
cv= *_i32(a,uint32(e)+8)
if cv!=0{goto j
}
cw= *_i32(a,uint32(e)+12)
if cw==0{goto q
}
j:cx=Fn37990(m,bT,x)
a=m.M
if cx!=0{goto i
}
cy= *_i32(a,uint32(e)+8)
if cy!=0{goto i
}
cz= *_i32(a,uint32(e)+12)
if cz==0{goto q
}
i:bU=ap+(bP+1)
if bU&ao!=0{goto E
}
aq=bK
F:ar= *_i32(a,uint32(aq))
if ar==0{n=l
goto c
}
bV=ap+1
if uint32(bV)<=uint32((bU-ar)&ao){e=aq
bS=ar
ap=bV
goto D
}
n=l
c:if n!=l0{goto a
}
cB= *_i32(a,uint32(o)+60)
cC= *_i32(a,uint32(l0)+8)
cD=Fn15185(m,cB,cC,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto f
}
goto a
u:if p==0{goto r
}
q= *_i32(a,uint32(p)+48)
r= *_i32(a,uint32(l0)+8)
f=0
if q==f{g=f
goto d
}
if r==0{g=f
goto d
}
as= *_i32(a,uint32(q)+4)
if as==0{g=f
goto d
}
at= *_i32(a,uint32(q)+16)
au=base.I32_rotl(at,int32(15))
av=at^15104
aw=int32(*_u8(a,uint32(r)))
if aw!=0{goto G
}
B=av
aC=au
H:aD= *_i32(a,uint32(q))
aE=B*81
aF=7
C=5
D=base.I32_rotl(aE+base.I32_rotl(aC+B*9,aF)*C,aF)*C
E=D^aE+base.I32_rotl(D,int32(14))
F=E^D+base.I32_rotl(E,int32(26))
aG=F^E+base.I32_rotl(F,C)
aH=aG^F+base.I32_rotl(aG,int32(24))
G=as-1
aI=aH&G
aJ=aD+aI*20
aK= *_i32(a,uint32(aJ))
if aK==0{g=f
goto d
}
b=aJ
aL=aK
H=0
I:if aL!=aH|-2147483648{goto k
}
aM= *_i32(a,uint32(b)+4)
bX= *_i32(a,uint32(q)+12)
if bX==0{goto l
}
if r!=aM{goto l
}
bY= *_i32(a,uint32(b)+8)
if bY!=0{goto l
}
bZ= *_i32(a,uint32(b)+12)
if bZ==0{goto s
}
l:b0=Fn37990(m,aM,r)
a=m.M
if b0!=0{goto k
}
b1= *_i32(a,uint32(b)+8)
if b1!=0{goto k
}
b2= *_i32(a,uint32(b)+12)
if b2==0{goto s
}
k:aN=H+(aI+1)
if aN&G!=0{goto J
}
I=aD
K:J= *_i32(a,uint32(I))
if J==0{g=f
goto d
}
aO=H+1
if uint32(aO)<=uint32((aN-J)&G){b=I
aL=J
H=aO
goto I
}
g=f
d:if g!=l0{goto r
}
b4= *_i32(a,uint32(p)+48)
b5= *_i32(a,uint32(l0)+8)
b6=Fn15185(m,b4,b5,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto f
}
r:if o==0{goto a
}
s= *_i32(a,uint32(o)+48)
t= *_i32(a,uint32(l0)+8)
h=0
if s==h{i=h
goto e
}
if t==0{i=h
goto e
}
aP= *_i32(a,uint32(s)+4)
if aP==0{i=h
goto e
}
aQ= *_i32(a,uint32(s)+16)
aR=base.I32_rotl(aQ,int32(15))
aS=aQ^15104
aT=int32(*_u8(a,uint32(t)))
if aT!=0{goto L
}
N=aS
aZ=aR
M:a0= *_i32(a,uint32(s))
a1=N*81
a2=7
O=5
P=base.I32_rotl(a1+base.I32_rotl(aZ+N*9,a2)*O,a2)*O
Q=P^a1+base.I32_rotl(P,int32(14))
R=Q^P+base.I32_rotl(Q,int32(26))
a3=R^Q+base.I32_rotl(R,O)
a4=a3^R+base.I32_rotl(a3,int32(24))
S=aP-1
a5=a4&S
a6=a0+a5*20
a7= *_i32(a,uint32(a6))
if a7==0{i=h
goto e
}
c=a6
a8=a7
T=0
N:if a8!=a4|-2147483648{goto m
}
a9= *_i32(a,uint32(c)+4)
b8= *_i32(a,uint32(s)+12)
if b8==0{goto n
}
if t!=a9{goto n
}
b9= *_i32(a,uint32(c)+8)
if b9!=0{goto n
}
ca= *_i32(a,uint32(c)+12)
if ca==0{goto t
}
n:cb=Fn37990(m,a9,t)
a=m.M
if cb!=0{goto m
}
cc= *_i32(a,uint32(c)+8)
if cc!=0{goto m
}
cd= *_i32(a,uint32(c)+12)
if cd==0{goto t
}
m:ba=T+(a5+1)
if ba&S!=0{goto O
}
U=a0
P:V= *_i32(a,uint32(U))
if V==0{i=h
goto e
}
bb=T+1
if uint32(bb)<=uint32((ba-V)&S){c=U
a8=V
T=bb
goto N
}
i=h
e:if i!=l0{goto a
}
cf= *_i32(a,uint32(o)+48)
cg= *_i32(a,uint32(l0)+8)
ch=Fn15185(m,cf,cg,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto f
}
return
G:ax=aw
z=r+1
ay=av
az=au
Q:A=(ay+ax&255)*9
aA=base.I32_rotl(A+az,int32(7))*5
aB=int32(*_u8(a,uint32(z)))
if aB!=0{ax=aB
z=z+1
ay=A
az=aA
goto Q
}
B=A
aC=aA
goto H
R:b3= *_i32(a,uint32(b)+16)
g=b3
goto d
s:goto R
J:I=b+20
goto K
f:return
L:aU=aT
K=t+1
aV=aS
aW=aR
S:L=(aV+aU&255)*9
aX=base.I32_rotl(L+aW,int32(7))*5
aY=int32(*_u8(a,uint32(K)))
if aY!=0{aU=aY
K=K+1
aV=L
aW=aX
goto S
}
N=L
aZ=aX
goto M
T:ce= *_i32(a,uint32(c)+16)
i=ce
goto e
t:goto T
O:U=c+20
goto P
w:bh=bg
W=v+1
bi=bf
bj=be
U:X=(bi+bh&255)*9
bk=base.I32_rotl(X+bj,int32(7))*5
bl=int32(*_u8(a,uint32(W)))
if bl!=0{bh=bl
W=W+1
bi=X
bj=bk
goto U
}
Y=X
bm=bk
goto x
V:cp= *_i32(a,uint32(d)+16)
k=cp
goto b
p:goto V
z:af=d+20
goto A
B:bE=bD
ah=x+1
bF=bC
bG=bB
W:ai=(bF+bE&255)*9
bH=base.I32_rotl(ai+bG,int32(7))*5
bI=int32(*_u8(a,uint32(ah)))
if bI!=0{bE=bI
ah=ah+1
bF=ai
bG=bH
goto W
}
aj=ai
bJ=bH
goto C
X:cA= *_i32(a,uint32(e)+16)
n=cA
goto c
q:goto X
E:aq=e+20
goto F
}
func Fn15412(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,e,o,b,p,f,q,g,r,h,s,t,i,u int32
var v,w,x,c,j,y int32
var d int64
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
e= *_i32(a,uint32(l0)+52)
if e==0{goto e
}
j=e
f:y=m.G0
m.G0=y+32
return j
d:base.Wasm_trap_unreachable()
for{}
e:o= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[o].(func(*base.Module,int32)int32)(m,24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{c=0
goto b
}
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=18
f=Fn15578(m,8994066)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=f
if f!=0{goto g
}
h:i= *_i32(a,uint32(b)+12)
if i==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[u].(func(*base.Module,int32))(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
b: *_i32(a,uint32(l0)+52)=c
j=c
goto f
a:return 0
g:g=Fn15578(m,8792038)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=g
if g!=0{goto i
}
h= *_i32(a,uint32(b)+8)
if h==0{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[s].(func(*base.Module,int32))(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:c=b
goto b
}
func Fn15442(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,d,n,g,e,h,i,o,j,p,f,q,r,s,t int32
var u,k,v,w,x,y,c int32
b=0
l=m.G0
d=l-16
m.G0=d
*_i32(a,uint32(d)+12)=b
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
n= *_i32(a,uint32(l0)+4)
if n!=1{c=b
goto a
}
g=int32(*_u8(a,uint32(l1)))
if g==58{goto c
}
e=1
h=g
d:i=h&255
if i==0{goto c
}
if i!=58{goto e
}
j=l1+e
p=int32(*_u8(a,uint32(j)))
if p==0{goto c
}
f=Fn15577(m,l1,e-1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if f==0{c=b
goto a
}
r=Fn15405(m,l0,f,d+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if r<0{c=b
goto a
}
k= *_i32(a,uint32(d)+12)
if k==0{goto c
}
v=Fn15420(m,l0,k,j,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=v
a:m.G0=d+16
return c
c:x=Fn15420(m,l0,0,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=x
goto a
e:o=int32(*_u8(a,uint32(l1+e)))
e=e+1
h=o
goto d
b:return 0
}
func Fn15486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var h,b,i,d,j,k,l,f,c,n,o,p,q,r,s,t int32
var u,g,v,w,x,e int32
h=m.G0
b=h-16
m.G0=b
if l0==0{goto a
}
i=int32(*_u8(a,uint32(l0)+28))
if i&2==0{goto e
}
*_i32(a,uint32(b)+12)=l9
d= *_i32(a,uint32(l0))
if d==0{goto c
}
j= *_i32(a,uint32(b)+12)
Fn15276(m,d,l1,23,l2,l3,l4,l5,l6,l7,l8,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(d)+84)
if l==2{goto f
}
f=0
g:e=f
d:m.G0=b+16
return e
a:e= -1
goto d
c:c=0
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(b)+12)
q=Fn15150(m,c,n,o,c,l1,23,l2,l3,c,c,l4,l5,l5,l7,c,l8,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if 0<=q{e=c
goto d
}
s=int32(*_u8(a,uint32(l0)+28))
if s&2!=0{goto h
}
g=0
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0))
Fn15147(m,g,v,w,23,g)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
e: *_i32(a,uint32(b)+12)=l9
goto c
b:return 0
f:f= -1
goto g
h:t= *_i32(a,uint32(l0))
Fn15273(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
goto a
}
func Fn15549(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,e,n,b,o,f,p,q,r,g,s,t,u,v int32
var w,x,y,h,i,d,z int32
var c int64
_=x
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
e=32
m.G0=l-e
n= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[n].(func(*base.Module,int32)int32)(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto d
}
i=0
e:d=i
b:z=m.G0
m.G0=z+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
f=Fn15070(m,4000)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=f
if f==0{goto f
}
*_i32(a,uint32(b)+12)=l0
if l0!=0{goto g
}
*_i32(a,uint32(b)+20)=0
h:h=0
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+24)=h
i=b
goto e
f:q= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
goto b
g:g=Fn15070(m,4000)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+20)=g
if g==0{goto i
}
x=Fn15127(m,b,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto h
i:t= *_i32(a,uint32(b)+16)
Fn15073(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
goto b
}
func Fn15550(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,r,s,t,f,u,b,v,c,d,e,g,h,w int32
var i,j,x,k,y,l,z,A,B,n,C int32
_=s
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
if l0==0{goto e
}
r= *_i32(a,uint32(l0)+4)
if r!=0{goto f
}
g:f= *_i32(a,uint32(l0)+8)
if f==0{goto b
}
u= *_i32(a,uint32(l0))
b=m.T0[f].(func(*base.Module,int32)int32)(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto b
}
c= *_i32(a,uint32(l0)+28)
d=1
if uint32(c-d)<2{e=d
goto c
}
if uint32(c-115)<2{e=d
goto c
}
e=base.B2i32(uint32(c-1500)<100)
c:if e!=0{goto b
}
if b<0{goto h
}
g=b
i: *_i32(a,uint32(l0)+28)=g
b:h= *_i32(a,uint32(l0)+28)
if h!=0{goto j
}
w= *_i32(a,uint32(l0)+24)
i=w
k:j= *_i32(a,uint32(l0)+20)
if j!=0{goto l
}
m:k= *_i32(a,uint32(l0)+12)
if k!=0{goto n
}
o:l= *_i32(a,uint32(l0)+16)
if l!=0{goto p
}
q:A= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[A].(func(*base.Module,int32))(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=i
r:C=m.G0
m.G0=C+32
return n
d:base.Wasm_trap_unreachable()
for{}
e:n= -1
goto r
f:s=Fn15551(m,l0)
a=m.M
t=m.ExcPending
if t==0{goto g
}
a:return 0
h:g=1500
goto i
j:i=0-h
goto k
l:Fn15073(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
goto m
n:Fn15129(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto o
p:Fn15073(m,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto q
}
func Fn15617(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,c,n,d,o,p,e,q,r,f,s int32
var t,g,u,v,w,x int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
b=j-32
m.G0=b
if l0==0{goto c
}
k= *_i32(a,uint32(l0)+32)
if k==1{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[124]))
if l==0{goto b
}
c= *_i32(a,uint32(l0)+16)
if c!=0{goto f
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto g
}
Fn15618(m,9722212,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:e= *_i32(a,uint32(l0)+16)
if e!=0{goto h
}
i:f= *_i32(a,uint32(l0)+20)
if f!=0{goto j
}
k:g= *_i32(a,uint32(l0)+24)
if g!=0{goto l
}
d:w= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:m.G0=b+32
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+16)=c
Fn15618(m,9734183,b+16)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
g: *_i32(a,uint32(b))=d
Fn15618(m,9734183,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
h:q= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[q].(func(*base.Module,int32))(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto i
j:s= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[s].(func(*base.Module,int32))(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto k
l:u= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[u].(func(*base.Module,int32))(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
goto d
}
func Fn15635(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,i,j,k,l,a,n,c,o,p,q,r,f,g,s,t int32
var h,d,u int32
e=0
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
l= *(*int32)(unsafe.Add(b,_consts[120]))
a=m.T0[l].(func(*base.Module,int32)int32)(m,96)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if a!=0{goto e
}
h=e
f:d=h
b:u=m.G0
m.G0=u+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=0
base.MemoryFill(m,a+16,c,int32(76))
*(*int64)(unsafe.Add(b,uint32(a)))=55834574848
*(*int32)(unsafe.Add(b,uint32(a)+52))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=1
*(*int32)(unsafe.Add(b,uint32(a)+92))=160
*(*int32)(unsafe.Add(b,uint32(a)+76))=1
*(*int32)(unsafe.Add(b,uint32(a)+32))=a
if l0|l1==c{goto c
}
o=Fn15361(m,a,8792282,l1,l0)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
f=e
g=27899024
g:s= *(*int32)(unsafe.Add(b,uint32(g)))
m.T0[s].(func(*base.Module,int32))(m,a)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
h=f
goto f
c:q= *(*int32)(unsafe.Add(b,_consts[121]))
if q==0{goto h
}
r= *(*int32)(unsafe.Add(b,_consts[122]))
if r==0{goto i
}
f=a
g=28160044
goto g
h:d=a
goto b
i:d=a
goto b
}
func Fn15726(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,d,p,q,r,i,s,j,t,e,u,k,l,v int32
var n,w,o,x,f,y,b int32
c=0
if l0==c{b=c
goto a
}
g= *_i32(a,uint32(l0)+64)
if g==0{b=c
goto a
}
h= *_i32(a,uint32(l0)+68)
if h!=0{goto d
}
d=g
e:p= *_i32(a,uint32(d)+4)
switch p-1{case 0,1:goto f
default:b=c
case 17:goto g
}
a:return b
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
b=0
goto a
f:k= *_i32(a,uint32(d)+36)
if k==0{b=c
goto a
}
l= *_i32(a,uint32(k)+12)
if l==0{b=c
goto a
}
v= *_i32(a,uint32(l0)+88)
n=Fn15102(m,v,l,-1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if n!=0{b=n
goto a
}
o= *_i32(a,uint32(l0)+20)
if o!=0{goto h
}
f=0
Fn15147(m,f,f,f,1,f)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto c
g:q= *_i32(a,uint32(d)+12)
if q==0{b=c
goto a
}
r= *_i32(a,uint32(l0)+88)
i=Fn15102(m,r,8565601,-1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if i!=0{b=i
goto a
}
j= *_i32(a,uint32(l0)+20)
if j!=0{goto i
}
e=0
Fn15147(m,e,e,e,1,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto c
d:d=h
goto e
b:return 0
i:Fn15273(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto c
h:Fn15273(m,o)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn15799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var f,d,u,v,w,x,y,z,h,A,B,i,C,D,j,E int32
var F,G,H,k,l,n,o,I,J,p,K,L,N,c,O,q int32
var P,T,U,V,W,X,Y,Q,r,s,R,Z,e,aa,b,ab int32
var g,ac,ad,ae,af,ag,ah,S,ai,aj,ak,al int32
var t int64
if l3==0{goto a
}
if l2==0{goto a
}
if l0==0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[125]))
if f==0{goto a
}
d=0
if f==d{e=d
goto b
}
if l0==0{e=d
goto b
}
u= *_i32(a,uint32(f)+4)
if u==0{e=d
goto b
}
v= *_i32(a,uint32(f)+16)
w=base.I32_rotl(v,int32(15))
x=v^15104
y=int32(*_u8(a,uint32(l0)))
if y!=0{goto h
}
j=x
E=w
i:F= *_i32(a,uint32(f))
G=j*81
H=7
k=5
l=base.I32_rotl(G+base.I32_rotl(E+j*9,H)*k,H)*k
n=l^G+base.I32_rotl(l,int32(14))
o=n^l+base.I32_rotl(n,int32(26))
I=o^n+base.I32_rotl(o,k)
J=I^o+base.I32_rotl(I,int32(24))
p=u-1
K=J&p
L=F+K*20
N= *_i32(a,uint32(L))
if N==0{e=d
goto b
}
c=L
O=N
q=0
j:if O!=J|-2147483648{goto d
}
P= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(f)+12)
if T==0{goto e
}
if l0!=P{goto e
}
U= *_i32(a,uint32(c)+8)
if U!=0{goto e
}
V= *_i32(a,uint32(c)+12)
if V==0{goto f
}
e:W=Fn37990(m,P,l0)
a=m.M
if W!=0{goto d
}
X= *_i32(a,uint32(c)+8)
if X!=0{goto d
}
Y= *_i32(a,uint32(c)+12)
if Y==0{goto f
}
d:Q=q+(K+1)
if Q&p!=0{goto k
}
r=F
l:s= *_i32(a,uint32(r))
if s==0{e=d
goto b
}
R=q+1
if uint32(R)<=uint32((Q-s)&p){c=r
O=s
q=R
goto j
}
e=d
b:if e!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[aa].(func(*base.Module,int32)int32)(m,28)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if b==0{goto m
}
*_i32(a,uint32(b)+24)=0
t=0
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i64(a,uint32(b))=t
ad=Fn15578(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=ad
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+12)=l2
af= *(*int32)(unsafe.Add(a,_consts[125]))
ag=Fn15172(m,af,l0,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if 0<=ag{goto a
}
S= *_i32(a,uint32(b))
if S!=0{goto n
}
g:ak= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
a:return
h:z=y
h=l0+1
A=x
B=w
o:i=(A+z&255)*9
C=base.I32_rotl(i+B,int32(7))*5
D=int32(*_u8(a,uint32(h)))
if D!=0{z=D
h=h+1
A=i
B=C
goto o
}
j=i
E=C
goto i
p:Z= *_i32(a,uint32(c)+16)
e=Z
goto b
f:goto p
k:r=c+20
goto l
c:return
m:g=0
Fn15147(m,g,g,g,19,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
return
n:ai= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ai].(func(*base.Module,int32))(m,S)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
goto g
goto g
}
func Fn15809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,s,b,h,t,i,u,v,e,f,j,w,x,k,l,d int32
var y,z,g,n,A,o,B,C,p,q,r,D int32
c=0
s=m.G0
b=s-16
m.G0=b
if l0!=0{goto b
}
e=c
f=c
j=0
c:if e|f==0{goto d
}
k=e
l=j
e: *_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b))=l4
d=0
y=Fn15158(m,f,k,l,d,l1,18,l2,2,d,l4,l5,d,d,l3,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{goto f
}
g:m.G0=b+16
return
b:h= *_i32(a,uint32(l0)+12)
if h==0{goto h
}
i=c
i:u= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=u+1
v= *_i32(a,uint32(l0))
e=i
f=h
j=v
goto c
h:t= *_i32(a,uint32(l0)+4)
i=t
goto i
d:w= *(*int32)(unsafe.Add(a,_consts[126]))
x= *(*int32)(unsafe.Add(a,_consts[127]))
k=x
l=w
goto e
a:return
f:g=0
if l0!=0{goto j
}
p=g
q=g
r=c
k:Fn15147(m,r,q,p,18,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
j:n= *_i32(a,uint32(l0)+12)
if n==0{goto l
}
o=g
m:B= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=B+1
C= *_i32(a,uint32(l0))
p=C
q=o
r=n
goto k
l:A= *_i32(a,uint32(l0)+4)
o=A
goto m
}
func Fn15818(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,b,k,f,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,d,g,e,z int32
c=l2
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l1==0{goto f
}
b=l1
g:k= *_i32(a,uint32(b))
switch k-4{case 0:goto h
default:case 7,9:goto i
}
w= *_i32(a,uint32(b)+24)
x=Fn15818(m,l0,w,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
b:if d==0{goto j
}
c:e=d
d:z=m.G0
m.G0=z+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:e=0
goto d
h:t= *_i32(a,uint32(b)+24)
u=Fn15818(m,l0,t,c+1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
goto b
i:f=int32(*_i16(a,uint32(b)+48))
if f== -1{goto k
}
if c!=f{d=0
goto b
}
q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(b)+8)
Fn15809(m,l0,q,1099,9731948,r,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= -1
goto d
k: *_u16(a,uint32(b)+48)=uint16(c)
l= *_i32(a,uint32(b)+24)
n=Fn15818(m,l0,l,c)
a=m.M
o=m.ExcPending
if o==0{p=65534
*_u16(a,uint32(b)+48)=uint16(p)
d=n
goto b
}
a:return 0
j:g= *_i32(a,uint32(b)+32)
if g!=0{b=g
goto g
}
goto c
goto c
}
func Fn15833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,s,b,h,t,i,u,v,e,f,j,w,x,k,l,d int32
var y,z,g,n,A,o,B,C,p,q,r,D int32
c=0
s=m.G0
b=s-16
m.G0=b
if l0!=0{goto b
}
e=c
f=c
j=0
c:if e|f==0{goto d
}
k=e
l=j
e: *_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b))=l4
d=0
y=Fn15158(m,f,k,l,d,l1,19,l2,2,d,l4,l5,d,d,l3,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{goto f
}
g:m.G0=b+16
return
b:h= *_i32(a,uint32(l0)+12)
if h==0{goto h
}
i=c
i:u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=u+1
v= *_i32(a,uint32(l0))
e=i
f=h
j=v
goto c
h:t= *_i32(a,uint32(l0)+4)
i=t
goto i
d:w= *(*int32)(unsafe.Add(a,_consts[126]))
x= *(*int32)(unsafe.Add(a,_consts[127]))
k=x
l=w
goto e
a:return
f:g=0
if l0!=0{goto j
}
p=g
q=g
r=c
k:Fn15147(m,r,q,p,19,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
j:n= *_i32(a,uint32(l0)+12)
if n==0{goto l
}
o=g
m:B= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=B+1
C= *_i32(a,uint32(l0))
p=C
q=o
r=n
goto k
l:A= *_i32(a,uint32(l0)+4)
o=A
goto m
}
func Fn16114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,b,k,l,f,n,o,p,q,g,r,h,i,s,c,t int32
var u,d,e int32
j=m.G0
b=j-16
m.G0=b
if l2==2{goto c
}
p= *_i32(a,uint32(l0)+44)
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=q+1
g= *_i32(a,uint32(l0)+76)
if g!=0{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[127]))
h=r
i=28160032
e:s= *_i32(a,uint32(i))
*_i32(a,uint32(b))=l4
c=0
t=Fn15158(m,g,h,s,l0,l1,11,l2,2,c,l4,c,c,c,l3,b)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
if t<0{goto g
}
*_i32(a,uint32(l0)+48)=l2
d=1
if uint32(l2-d)<2{e=d
goto b
}
if uint32(l2-115)<2{e=d
goto b
}
e=base.B2i32(uint32(l2-1500)<100)
b:if e==0{goto a
}
*_i32(a,uint32(l0)+44)=1
a:m.G0=b+16
return
c: *_i64(a,uint32(l0)+44)=8589934593
k= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=k+1
l= *_i32(a,uint32(l0)+76)
f=0
n= *_i32(a,uint32(l0)+80)
Fn15147(m,l,f,n,11,f)
a=m.M
o=m.ExcPending
if o==0{goto a
}
f:return
d:h=0
i=l0+80
goto e
g: *_i64(a,uint32(l0)+44)=8589934593
goto a
}
func Fn16216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,e,h,i,j,b,k,l,n,f,o,p,q int32
var c int64
g= *_i32(a,uint32(l0)+12)
if g==0{goto b
}
d= *_i32(a,uint32(g)+200)
if d==0{goto b
}
e= *_i32(a,uint32(d)+4)
if e!=0{*_i32(a,uint32(e))=4
h= *_i32(a,uint32(e)+24)
*_i32(a,uint32(d)+4)=h
*_i32(a,uint32(e)+24)=l1
i= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=i-1
return e
}
b:j= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto d
}
l= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[l].(func(*base.Module,int32))(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
f= *_i32(a,uint32(l0)+12)
if f!=0{goto e
}
c:return 0
a:return 0
d:c=0
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b))=4
return b
e:o= *_i32(a,uint32(f)+132)
p= *_i32(a,uint32(f)+128)
Fn15147(m,o,0,p,12,f+136)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
goto c
}
func Fn16220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,e,c,i,h,j,k,b,l,f,n,o,p int32
var d int64
g= *_i32(a,uint32(l0)+12)
if g==0{goto a
}
e= *_i32(a,uint32(g)+200)
if e==0{goto a
}
c= *_i32(a,uint32(e)+4)
if c!=0{*_i32(a,uint32(c))=2
i= *_i32(a,uint32(c)+24)
*_i32(a,uint32(e)+4)=i
h=0
*_i32(a,uint32(c)+24)=h
*_i32(a,uint32(c)+8)=base.B2i32(l1!=h)
j= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=j-1
return c
}
a:k= *(*int32)(unsafe.Add(a,_consts[120]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,48)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if b!=0{goto d
}
*_i32(a,uint32(l0)+8)=15
f= *_i32(a,uint32(l0)+12)
if f!=0{goto e
}
c:return 0
b:return 0
d:d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+8)=base.B2i32(l1!=0)
*_i32(a,uint32(b))=2
return b
e:n= *_i32(a,uint32(f)+132)
o= *_i32(a,uint32(f)+128)
Fn15147(m,n,0,o,12,f+136)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
goto c
}
func Fn16290(m*base.Module,l0 int32)int32{a:=m.M
var e,k,l,n,b,o,p,d,q,r,f,s,t,g,u,v int32
var w,h,x,i,j,y,z,A,c int32
_=s
e=0
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
if l0==0{c=e
goto a
}
o= *_i32(a,uint32(l0))
if o!=0{c=e
goto a
}
*_i32(a,uint32(l0)+312)=0
p=int32(*_u16(a,uint32(l0)+316))
*_u16(a,uint32(b)+14)=uint16(p)
d=Fn16662(m,l0,21,b+14,2,b+8)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if d<=0{goto d
}
r= *_i32(a,uint32(l0)+44)
f=0
s=Fn17205(m,r,11,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
g= *_i32(a,uint32(l0)+944)
if g!=0{goto e
}
f:h= *_i32(a,uint32(l0)+1960)
if h==0{goto g
}
j=h
h:y=int32(*_u8(a,uint32(l0)+317))
z=int32(*_u8(a,uint32(l0)+316))
m.T0[j].(func(*base.Module,int32,int32,int32))(m,l0,16392,y|z<<8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=d
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
d: *_i32(a,uint32(l0)+312)=1
c=d
goto a
e:u= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(l0)+948)
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,1,u,21,l0+316,2,l0,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto f
g:x= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(x)+176)
if i==0{c=d
goto a
}
j=i
goto h
}
func Fn16385(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,k,l,n,o,p,q,r,s,g,t,c,d,u int32
var h,v,w,x,y,z,A,B,C,D,E,F,i,G,j int32
b=24110704
e=0
c:f= *_i32(a,uint32(b))
k=Fn19057(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn18588(m,l0,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
e:if l1==0{j=b
goto b
}
*_i32(a,uint32(l1))=e
return b
b:return j
f:t= *_i32(a,uint32(l2)+992)
if t!=0{goto g
}
h:j=0
goto b
i:g=e+1
if g!=9{b=b+8
e=g
goto c
}
goto f
a:return 0
d:p=Fn19058(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn18588(m,l0,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto i
}
goto e
g:c=0
d=9
j:u= *_i32(a,uint32(l2)+220)
h=u+c
v= *_i32(a,uint32(h))
w=Fn19057(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn18588(m,l0,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto k
}
l:if l1!=0{goto m
}
n:F= *_i32(a,uint32(l2)+220)
return F+c
o:i=8
G= *_i32(a,uint32(l2)+992)
if uint32(d-i)<uint32(G){c=c+i
d=d+1
goto j
}
goto h
k:A= *_i32(a,uint32(h))
B=Fn19058(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn18588(m,l0,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto o
}
goto l
m: *_i32(a,uint32(l1))=d
goto n
}
func Fn16672(m*base.Module,l0 int32)int32{a:=m.M
var b,y,z,A,c,B,C,D,E,F,G,H,i,j,k,I int32
var d,q,r,J,K,s,l,n,o,L,e,f,t,g,p,u int32
var N,O,v,w,x,P,Q,R,S,T,h int32
b=0
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
c=A-16
m.G0=c
if l0==0{h=b
goto a
}
B= *_i32(a,uint32(l0))
if B!=0{h=b
goto a
}
C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(C)+116)
E=int32(*_u8(a,uint32(D)+40))
if E&8==0{f=b
goto b
}
F= *_i32(a,uint32(l0)+2776)
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(G))
*_i32(a,uint32(c)+12)=H
i=c+12
j=0
if i==j{d=j
goto c
}
k= *_i32(a,uint32(i))
if k==0{d=j
goto c
}
I= *_i32(a,uint32(k)+12)
*_i32(a,uint32(i))=I
d=k
c:if d==0{f=b
goto b
}
q=d
r=b
f:J= *_i32(a,uint32(q)+8)
K= *_i32(a,uint32(J)+20)
s=K+r
l=c+12
n=0
if l==n{e=n
goto d
}
o= *_i32(a,uint32(l))
if o==0{e=n
goto d
}
L= *_i32(a,uint32(o)+12)
*_i32(a,uint32(l))=L
e=o
d:if e!=0{q=e
r=s
goto f
}
f=s
b:t= *_i32(a,uint32(l0)+2796)
if t!=0{goto g
}
x=f
h:P= *_i32(a,uint32(l0)+2728)
Q= *_i32(a,uint32(l0)+2720)
R= *_i32(a,uint32(Q)+16)
S=m.T0[R].(func(*base.Module,int32)int32)(m,P)
a=m.M
T=m.ExcPending
if T!=0{goto i
}
h=S+x
a:m.G0=c+16
return h
e:base.Wasm_trap_unreachable()
for{}
g:g=l0+2824
p=f
u=t
j:N=int32(*_u8(a,uint32(g-12)))
if N!=23{h=p
goto a
}
O= *_i32(a,uint32(g))
v=O+p
w=u-1
if w!=0{g=g+40
p=v
u=w
goto j
}
x=v
goto h
i:return 0
}
func Fn16808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b int64
var g,h,i,c,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,d,C,e,f int32
b= *_i64(a,uint32(l0)+2008)
if l2!=128{goto c
}
g= *_i32(a,uint32(l0)+60)
if g!=0{goto c
}
h= *_i32(a,uint32(l0)+2284)
if h==0{goto c
}
i= *_i32(a,uint32(l0)+2436)
if i!=0{goto c
}
c=Fn16749(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if uint32(c)<2{f=c
goto d
}
c:k=Fn18870(m,l1,45,2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto b
}
n=Fn18859(m,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p=Fn18859(m,l1,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r=Fn18870(m,l1,1,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t=base.B2i32(b&1024==0)
if t==0{goto e
}
f:w=Fn18860(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
y=Fn18860(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto g
}
b:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121362,778,8597141)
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
return 0
d:return f
a:return 0
g:if b&1024==0{goto h
}
e=3
i: *_i32(a,uint32(l0)+2224)=e
f=1
goto d
e:u=Fn18870(m,l1,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
goto f
h:e=2
goto i
}
func Fn16820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,k,c,l,n,o,p,q,r,s,t,d,u,v,w int32
var x,y,e,f,z,A,B,C,g,D,h,b,E int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c= *_i32(a,uint32(l0)+2192)
if c==0{goto c
}
l= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l0)+2196)
q=m.T0[c].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,n,o,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto c
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,1760,8512892)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=0
Fn16899(m,l0,40,110,d,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=0
b:E=m.G0
m.G0=E+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:v=Fn16618(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto e
}
A= *_i32(a,uint32(l1)+8)
if A!=0{goto f
}
h=1
*_i32(a,uint32(l0)+2132)=h
b=h
goto b
a:return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121362,1765,8512892)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=110
f=0
Fn16899(m,l0,e,e,f,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9121362,1769,8512892)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
Fn16899(m,l0,50,110,g,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=0
goto b
}
func Fn16920(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,k,c,d,e,l,n,f,g,b int32
h= *_i32(a,uint32(l0)+116)
switch h-2{case 0:goto b
case 1:goto c
case 2,3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
default:b=0
case 8:goto h
case 9:goto i
case 10:goto j
case 40:goto k
case 41:goto l
case 47:goto m
}
a:return b
m:b=1
goto a
k:return 20000
j:return 64
h:d=65541
e= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(e)+116)
n=int32(*_u8(a,uint32(l)+40))
if n&8!=0{b=d
goto a
}
f= *_i32(a,uint32(e))
if f<772{b=d
goto a
}
if f==65536{goto n
}
g=131338
o:return g
i:k= *_i32(a,uint32(l0)+36)
if k==256{goto p
}
c=1
q:return c
g:j= *_i32(a,uint32(l0)+2028)
return j
f:return 102400
e:return 16384
l:return 65539
d:i= *_i32(a,uint32(l0)+2028)
return i
b:return 258
c:return 65607
p:c=3
goto q
n:g=65541
goto o
}
func Fn17133(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,d,p,h,q,c,r,f,i,j,s,t,u,k,v int32
var w,l,x,g,y,z,n,b int32
e=0
o=int32(*_u8(a,uint32(l2)))
switch o-1{case 0,5:goto c
default:b=e
}
a:return b
c:d= *_i32(a,uint32(l2)+16)
if d==0{b=e
goto a
}
p=int32(*_u8(a,uint32(d)+4))
if p&1==0{b=e
goto a
}
h= *_i32(a,uint32(l0))
q= *_i32(a,uint32(d)+8)
c=h+q
r= *_i32(a,uint32(d)+12)
f=h+r
switch l1+1{case 0:case 1:goto d
case 2:goto e
default:b= -1
goto a
}
x= *_i32(a,uint32(c))
g=x-1
*_i32(a,uint32(c))=g
if g!=0{b=g
goto a
}
y= *_i32(a,uint32(f))
Fn19031(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
n=0
*_i32(a,uint32(f))=n
b=n
goto a
e:w= *_i32(a,uint32(c))
l=w+1
*_i32(a,uint32(c))=l
return l
d:i=1
*_i32(a,uint32(c))=i
j=Fn19029(m)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(f))=j
if j!=0{b=i
goto a
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
Fn17929(m,9127103,91,8809609)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
k=0
Fn17930(m,13,524303,k,k)
a=m.M
v=m.ExcPending
if v==0{return-1
}
b:return 0
}
func Fn17198(m*base.Module,l0 int32)int32{a:=m.M
var f,p,q,r,g,h,c,i,j,b,s,t,k,d,u,v int32
var l,n,o,w,x,y,z,e,A int32
_=w
f=0
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
if l0==0{e=f
goto b
}
g= *_i32(a,uint32(l0)+52)
h=1
*_i32(a,uint32(l0)+52)=g-h
if g<=h{goto e
}
f:e=1
b:A=m.G0
m.G0=A+32
return e
d:base.Wasm_trap_unreachable()
for{}
e:c= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
if i==0{goto g
}
if c==0{goto h
}
i:j=1
b=0
s=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,j,b,b,b,b,j,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
l=s
j:if l<=0{e=f
goto b
}
k:n= *_i32(a,uint32(l0)+4)
if n==0{goto c
}
o= *_i32(a,uint32(n)+40)
if o==0{goto c
}
w=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:Fn18789(m,12,l0,l0+72)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18829(m,l0,9133859,147)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto f
h:k=1
d=0
u=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,k,d,d,d,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=u
goto j
g:if c!=0{goto i
}
goto k
a:return 0
}
func Fn17321(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,h,ao,D,ap,i,f,E,F,G,j,H,I,k,l int32
var J,K,n,o,L,p,q,N,r,s,O,P,Q,R,S,T int32
var U,V,aq,t,W,X,u,Y,v,w,Z,x,y,aa,z,A int32
var ab,ac,b,c,ad,ae,af,ar,ag,B,d,C,ah,ai,as,at int32
var aj,ak,al,am,an int32
e=0
g= *_i32(a,uint32(l0)+4)
h=g-1
ao=int32(*_u8(a,uint32(l0)+16))
if ao&4!=0{goto b
}
if g==0{goto c
}
aq= *_i32(a,uint32(l0))
t= *_i32(a,uint32(aq+h<<2))
W=0
X=16
u=int32(uint32(t)>>(uint(X)%32))
if u!=0{goto d
}
Y=W
e:if u!=0{goto f
}
v=t
g:w=int32(uint32(v)>>8)
if w!=0{goto h
}
Z=0
i:if w!=0{goto j
}
x=v
k:y=int32(uint32(x)>>4)
if y!=0{goto l
}
aa=0
m:if y!=0{goto n
}
z=x
o:A=int32(uint32(z)>>2)
if A!=0{goto p
}
ab=0
q:if A!=0{goto r
}
ac=z
s:b=h<<5|base.B2i32(t!=W)|Y|Z|aa|ab+base.B2i32(1<uint32(ac))
a:c=base.I32_div_s(b+7,int32(8))
ad= *_i32(a,uint32(l0)+8)
if ad==0{goto t
}
if uint32(b+14)<15{goto u
}
ae=1
af=0
ar= *_i32(a,uint32(l0)+4)
ag=2
B=af-ar<<(uint(ag)%32)
d=af
C=c
ah=e
v:ai=31
as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(as+d&-4))
aj=255
ak=B>>(uint(ai)%32)&int32(uint32(at)>>(uint(d<<3)%32))&aj
al=ak+ah
*_u8(a,uint32(C+(l1-ae)))=uint8(al)
am=1
an=C-am
if an!=0{B=B+am
d=int32(uint32(d+(ae-ad<<(uint(ag)%32)))>>(uint(ai)%32))+d
C=an
ah=base.B2i32(uint32(al&aj)<uint32(ak))
goto v
}
w:return c
b:D= *_i32(a,uint32(l0)+8)
if 0<D{goto x
}
U=e
y:if g!=0{goto z
}
V=0
A:b=V
goto a
x:ap= *_i32(a,uint32(l0))
i=ap
f=h
E=e
F=D
G=e
B:if f!=0{goto C
}
j= -1
D:H=0
I=16
k= *_i32(a,uint32(i))
l=int32(uint32(k)>>(uint(I)%32))
if l!=0{goto E
}
J=H
F:K=0
if l!=0{goto G
}
n=k
H:o=int32(uint32(n)>>8)
if o!=0{goto I
}
L=K
J:if o!=0{goto K
}
p=n
L:q=int32(uint32(p)>>4)
if q!=0{goto M
}
N=0
N:if q!=0{goto O
}
r=p
P:s=int32(uint32(r)>>2)
if s!=0{goto Q
}
O=0
R:if s!=0{goto S
}
P=r
T:if f!=0{goto U
}
Q=J|base.B2i32(k!=K)|L|N|O+base.B2i32(1<uint32(P))
V:R=(j^-1)&32+E+Q
S=1
T=F-S
if T!=0{i=i+4
f=f-S
E=R
F=T
G=j
goto B
}
U=R
goto y
C:j=G
goto D
E:J=I
goto F
G:n=l
goto H
I:L=8
goto J
K:p=o
goto L
M:N=4
goto N
O:r=q
goto P
Q:O=2
goto R
S:P=s
goto T
U:Q=H
goto V
z:V=U
goto A
c:b=0
goto a
d:Y=X
goto e
f:v=u
goto g
h:Z=8
goto i
j:x=w
goto k
l:aa=4
goto m
n:z=y
goto o
p:ab=2
goto q
r:ac=A
goto s
t:if uint32(b+14)<15{goto W
}
if c==0{goto w
}
base.MemoryFill(m,l1,int32(0),c)
return c
W:return 0
u:return 0
}
func Fn17558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,b,f,j,g,n,o,v,p,w,q,x,d,r,y,s int32
var k,z,h,l,A,e,B,C,D,E,i,F,G,H,t,I int32
var J,K,L,c int32
u=m.G0
b=u-80
m.G0=b
if l1!=0{c=1
goto b
}
f= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(f))
g= -1
n= *_i32(a,uint32(l0)+8)
if n==0{c=g
goto b
}
o= *_i32(a,uint32(n))
if o==0{c=g
goto b
}
v= *_i32(a,uint32(l0)+16)
p=Fn19065(m,o)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if p==0{c=g
goto b
}
if j<=0{goto e
}
e=j
f:B=Fn18591(m,f,b,80)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=2{i=e
goto c
}
D= *_i32(a,uint32(b))
E=int32(*_u16(a,uint32(b)+4))
if D^1162104405|(E^70)!=0{i=e
goto c
}
*_i32(a,uint32(b))=e
t=e
g:I=Fn19055(m,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17141(m,v,I,-1,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
b:m.G0=b+80
return c
a:return 0
c:F=Fn19077(m,b,p,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{c=g
goto b
}
H= *_i32(a,uint32(b))
t=H
goto g
e:q=0
x=m.G0
d=x-16
m.G0=d
*_i32(a,uint32(d)+12)=q
r= *_i32(a,uint32(f)+48)
if r!=0{goto h
}
s= *_i32(a,uint32(f)+8)
if s==0{h=q
goto d
}
k=0
Fn18385(m,k,k,k,d+12,s)
a=m.M
z= *_i32(a,uint32(d)+12)
h=z
d:m.G0=d+16
if h==0{i=j
goto c
}
l=Fn19066(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l<=0{i=l
goto c
}
e=l
goto f
h:y= *_i32(a,uint32(r)+12)
h=y
goto d
}
func Fn17738(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,k,l,d,n,b,o,p,q,r,e,s,t,u int32
var v,w,x,f,g,y,z,h,A,B,C int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+16)
if j!=0{goto c
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9118823,558,8810346)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,16,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
c:b=Fn17759(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto d
}
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+16)
e=0
s=Fn17781(m,q,b,r,e,e,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto e
}
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+12)
w=Fn17772(m,u,b,v,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto f
}
f=571
g=123
g:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9118823,f,8810346)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h=0
Fn17930(m,16,g,h,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17756(m,b)
a=m.M
B=m.ExcPending
if B==0{return 0
}
a:return 0
d:Fn17756(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
f:Fn17756(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 1
e:f=567
g=524304
goto g
}
func Fn17997(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,d,l,n,e,o,p,q,r,f,s,h,t int32
var u,g,v,w,x,y,c int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
d= *_i32(a,uint32(l0)+4)
if d==0{goto d
}
p= *_i32(a,uint32(d)+36)
if p==0{goto e
}
h= *_i32(a,uint32(d)+60)
if h==0{goto f
}
w= *_i32(a,uint32(l0)+16)
x=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,l1,b+12,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9121063,387,8873371)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,6,218,e,e)
a=m.M
o=m.ExcPending
if o==0{c=e
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9121063,392,8873371)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,6,148,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121063,397,8873371)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,6,144,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=g
goto b
}
func Fn18075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,n,o,p,b,d,q,h,e,i,r,j,s,t,u,k int32
var g,l,v,w,x,y,z,A,c int32
f=0
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-16
m.G0=b
if l0==0{c=f
goto a
}
d= *_i32(a,uint32(l0))
if d==0{c=f
goto a
}
q= *_i32(a,uint32(d)+36)
if q==0{c=f
goto a
}
h=0
*_i32(a,uint32(b)+12)=h
e= *_i32(a,uint32(d)+4)
if e==h{c=f
goto a
}
i= *_i32(a,uint32(d)+64)
if i!=0{goto d
}
if e!=1{goto e
}
g=0
f:l= *_i32(a,uint32(l0)+144)
if l2!=0{goto g
}
y= *_i32(a,uint32(d)+60)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,l1,b+12,g)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=z
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:r= *_i32(a,uint32(l0)+144)
if e!=1{goto h
}
j=0
i:s=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,r,l1,b+12,j+l3,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(b)+12)
if s!=0{goto j
}
k= -1
k:c=k
goto a
h:j=e
goto i
b:return 0
j:k=u
goto k
e:g=e
goto f
g:v= *_i32(a,uint32(d)+56)
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l,l1,b+12,l3+g,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=w
goto a
}
func Fn18505(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,I,o,J,p,q,b,K,g,L,N,r,O,s,e,d int32
var h,t,u,v,P,w,x,y,z,A,i,B,C,D,E,Q int32
var F,j,k,G,c,R,l,S,T,H,U,V,W,f int32
n=Fn18496(m,l0,l1)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if n<=0{f=n
goto d
}
o=0
J= *_i32(a,uint32(l2)+4)
if J!=2{f=o
goto d
}
switch l0-1{case 0:goto j
default:case 3:goto k
}
e:V=Fn18495(m,l0,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
f=V
d:return f
c:return 0
k:s= *_i32(a,uint32(l2)+24)
if s==0{f=o
goto d
}
e=s
f:d=e+1
h=int32(*_i8(a,uint32(e)))
t=h&255
if t==32{e=d
goto f
}
if 4294967290<uint32(h-14){e=d
goto f
}
u=1
switch t-43{case 0:v=u
goto g
default:case 2:goto l
}
w=d-1
x=h
y=u
m:z=0
A=x-48
if uint32(A)<=9{goto n
}
j=z
o:if y!=0{goto p
}
k=j
q:switch k-1126{case 0:G=24243360
goto h
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto v
case 86:goto w
case 87:goto x
case 88:goto y
case 89:goto z
case 90:goto A
case 91:goto B
default:}
switch k-1{case 0:goto C
case 1:goto D
case 2:goto E
default:}
v:c=0
a:if c==0{goto F
}
R= *_i32(a,uint32(c))
l=R
G: *_i32(a,uint32(l2)+24)=l
if l==0{goto H
}
*_i32(a,uint32(l2)+20)=0
goto e
j:p= *_i32(a,uint32(l2)+20)
switch p-1126{case 0:q=24243360
goto i
case 1:goto I
case 2:goto J
case 3:goto K
case 4:goto L
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto M
case 86:goto N
case 87:goto O
case 88:goto P
case 89:goto Q
case 90:goto R
case 91:goto S
default:}
switch p-1{case 0:goto T
case 1:goto U
case 2:goto V
default:}
M:b=0
b:if b==0{goto W
}
K= *_i32(a,uint32(b))
g=K
X: *_i32(a,uint32(l2)+24)=g
if g==0{goto Y
}
*_i32(a,uint32(l2)+20)=0
goto e
i:b=q
goto b
V:q=24243724
goto i
U:b=24243696
goto b
T:b=24243668
goto b
S:b=24243640
goto b
R:b=24243612
goto b
Q:b=24243584
goto b
P:b=24243556
goto b
O:b=24243528
goto b
N:b=24243500
goto b
L:b=24243472
goto b
K:b=24243444
goto b
J:b=24243416
goto b
I:b=24243388
goto b
W:g=0
goto X
Y:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
Fn17929(m,9131175,1039,9395212)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
r=0
Fn17930(m,6,222,r,r)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
return 0
g:P=int32(*_i8(a,uint32(d)))
w=d
x=P
y=v
goto m
l:v=0
goto g
n:i=w+1
B=A
C=z
Z:D=10
E=C*D-B
Q=int32(*_i8(a,uint32(i)))
F=Q-48
if uint32(F)<uint32(D){i=i+1
B=F
C=E
goto Z
}
j=E
goto o
p:k=0-j
goto q
h:c=G
goto a
E:G=24243724
goto h
D:c=24243696
goto a
C:c=24243668
goto a
B:c=24243640
goto a
A:c=24243612
goto a
z:c=24243584
goto a
y:c=24243556
goto a
x:c=24243528
goto a
w:c=24243500
goto a
u:c=24243472
goto a
t:c=24243444
goto a
s:c=24243416
goto a
r:c=24243388
goto a
F:l=0
goto G
H:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
Fn17929(m,9131175,1050,9395212)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
H=0
Fn17930(m,6,222,H,H)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
return 0
}
func Fn18571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,l,n,o,p,q,r,s,t,f,u,v,w,x,d int32
var g,h,y,z,i,j,A,B,b,c,C int32
e=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l0==l1{goto e
}
if l0==0{b=e
goto a
}
if l1==0{b=e
goto a
}
o= *_i32(a,uint32(l0)+48)
if o==0{goto f
}
g:q=Fn18426(m,l0,2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto h
}
i:f=7
j:u=Fn18563(m,l0,l1,f)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=u
c:C=m.G0
m.G0=C+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:c=1
goto c
a:c=b
goto c
k:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l1))
if w!=x{goto l
}
d= *_i32(a,uint32(l0)+8)
if d==0{b= -2
goto a
}
g= *_i32(a,uint32(d)+76)
if g!=0{goto m
}
i=d
n:j= *_i32(a,uint32(i)+28)
if j==0{b= -2
goto a
}
A=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=A
goto a
f:p= *_i32(a,uint32(l1)+48)
if p==0{goto k
}
goto g
b:return 0
h:s=Fn18426(m,l1,2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{f=6
goto j
}
goto i
l:c= -1
goto c
m:h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if h<=0{b=h
goto a
}
z= *_i32(a,uint32(l0)+8)
i=z
goto n
}
func Fn18697(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+32)
Fn18028(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9131902,867)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+72)
g= *_i32(a,uint32(l0)+76)
Fn18831(m,f,g,9131902,868)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+80)
Fn18829(m,i,9131902,869)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+84)
l= *_i32(a,uint32(l0)+88)
Fn18831(m,k,l,9131902,870)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+56)
p= *_i32(a,uint32(l0)+60)
Fn18831(m,o,p,9131902,871)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+64)
s= *_i32(a,uint32(l0)+68)
Fn18831(m,r,s,9131902,872)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+48)
v= *_i32(a,uint32(l0)+52)
Fn18831(m,u,v,9131902,873)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+104)
y= *_i32(a,uint32(l0)+108)
Fn18831(m,x,y,9131902,874)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+92)
Fn18570(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+96)
Fn18829(m,C,9131902,876)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,l0,9131902,878)
a=m.M
E=m.ExcPending
if E==0{goto c
}
a:return
}
func Fn18725(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,af,f,ag,h,i,j,ah,D,ai,k,g,E,F,G,l int32
var H,I,n,o,J,K,p,q,L,r,s,N,t,u,O,P int32
var Q,R,S,T,U,V,aj,v,W,X,w,Y,x,y,Z,z int32
var A,aa,B,C,ab,ac,e,ak,al,am,an,ao,d,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,ad,aB,ae,c int32
b=0
af=m.G0
f=af-16
m.G0=f
ag= *_i32(a,uint32(l1)+12)
if ag!=b{c=b
goto a
}
h=0
i= *_i32(a,uint32(l1)+4)
j=i-1
ah=int32(*_u8(a,uint32(l1)+16))
if ah&4!=0{goto d
}
if i==0{goto e
}
aj= *_i32(a,uint32(l1))
v= *_i32(a,uint32(aj+j<<2))
W=0
X=16
w=int32(uint32(v)>>(uint(X)%32))
if w!=0{goto f
}
Y=W
g:if w!=0{goto h
}
x=v
i:y=int32(uint32(x)>>8)
if y!=0{goto j
}
Z=0
k:if y!=0{goto l
}
z=x
m:A=int32(uint32(z)>>4)
if A!=0{goto n
}
aa=0
o:if A!=0{goto p
}
B=z
q:C=int32(uint32(B)>>2)
if C!=0{goto r
}
ab=0
s:if C!=0{goto t
}
ac=B
u:e=j<<5|base.B2i32(v!=W)|Y|Z|aa|ab+base.B2i32(1<uint32(ac))
c:ak=base.I32_div_s(e,int32(8))
al=Fn18869(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al==0{c=b
goto a
}
an=Fn18870(m,l0,2,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{c=b
goto a
}
d=ak+1
if 65535<uint32(d){c=b
goto a
}
if 2040<=e{goto v
}
if 1016<=e{goto w
}
x:av=Fn18870(m,l0,base.I64_extend_i32_u(d),1)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av==0{c=b
goto a
}
y:ax=Fn18855(m,l0,d,f+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax==0{c=b
goto a
}
az=Fn18860(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az==0{c=b
goto a
}
ad= *_i32(a,uint32(f)+12)
if ad!=0{goto z
}
A:c=1
a:m.G0=f+16
return c
d:D= *_i32(a,uint32(l1)+8)
if 0<D{goto B
}
U=h
C:if i!=0{goto D
}
V=0
E:e=V
goto c
B:ai= *_i32(a,uint32(l1))
k=ai
g=j
E=h
F=D
G=h
F:if g!=0{goto G
}
l= -1
H:H=0
I=16
n= *_i32(a,uint32(k))
o=int32(uint32(n)>>(uint(I)%32))
if o!=0{goto I
}
J=H
J:K=0
if o!=0{goto K
}
p=n
L:q=int32(uint32(p)>>8)
if q!=0{goto M
}
L=K
N:if q!=0{goto O
}
r=p
P:s=int32(uint32(r)>>4)
if s!=0{goto Q
}
N=0
R:if s!=0{goto S
}
t=r
T:u=int32(uint32(t)>>2)
if u!=0{goto U
}
O=0
V:if u!=0{goto W
}
P=t
X:if g!=0{goto Y
}
Q=J|base.B2i32(n!=K)|L|N|O+base.B2i32(1<uint32(P))
Z:R=(l^-1)&32+E+Q
S=1
T=F-S
if T!=0{k=k+4
g=g-S
E=R
F=T
G=l
goto F
}
U=R
goto C
G:l=G
goto H
I:J=I
goto J
K:p=o
goto L
M:L=8
goto N
O:r=q
goto P
Q:N=4
goto R
S:t=s
goto T
U:O=2
goto V
W:P=u
goto X
Y:Q=H
goto Z
D:V=U
goto E
e:e=0
goto c
f:Y=X
goto g
h:x=w
goto i
j:Z=8
goto k
l:z=y
goto m
n:aa=4
goto o
p:B=A
goto q
r:ab=2
goto s
t:ac=C
goto u
b:return 0
v:ap=Fn18870(m,l0,130,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap==0{c=b
goto a
}
ar=Fn18870(m,l0,base.I64_extend_i32_u(d),2)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar!=0{goto y
}
c=b
goto a
w:at=Fn18870(m,l0,129,1)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{c=b
goto a
}
goto x
z:if d<0{goto aa
}
aB=Fn17320(m,l1,ad,d,0,1)
a=m.M
ae=aB
ab:if ae!=d{c=b
goto a
}
goto A
aa:ae= -1
goto ab
}
func Fn18735(m*base.Module,l0 int32){a:=m.M
var d,k,l,n,o,p,q,e,r,f,b,s,g,h,t,c int32
var u,v,w,x,i,j,y,z,A,B,C,D,E int32
d=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l0==0{goto b
}
o=Fn19032(m,28161076,11602)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{b=d
goto c
}
q= *(*int32)(unsafe.Add(a,_consts[128]))
if q==0{b=d
goto c
}
e= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(e)<=255{goto e
}
f=0
f:b=f
c:s=int32(*(*uint8)(unsafe.Add(a,_consts[131])))
if s&1!=0{goto g
}
g=b
h:if b!=0{goto i
}
h=g
j:if l0==h{goto b
}
t= *_i32(a,uint32(l0)+156)
if t!=0{goto k
}
l:i= *_i32(a,uint32(l0)+80)
if i!=0{goto m
}
n:Fn18824(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18733(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18781(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
Fn19031(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn18829(m,l0,9120782,545)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:r= *_i32(a,uint32(e<<3)+uint32(_consts[130]))
f=r
goto f
g:g=28160908
goto h
i:h=b
goto j
k:c=Fn18739(m,l0,18)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c!=0{goto o
}
p:goto l
o:v= *_i32(a,uint32(c))
w= *_i32(a,uint32(c)+20)
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto p
m:j=0
*_i32(a,uint32(l0)+80)=j
*_i32(a,uint32(i)+4)=j
goto n
}
func Fn18746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,k,l,c,n,d,o,p,q,e,r,s,t,f,u,v int32
var w,g,h,x,i,j int32
b=0
if l4==b{goto c
}
d=0
*_i32(a,uint32(l4))=d
if l2==d{goto b
}
o= *_i32(a,uint32(l3)+12)
if o!=0{goto b
}
i=1
d: *_i32(a,uint32(l4))=i
j=1
e:return j
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9129582,65,8719800)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
b:if l4==0{goto f
}
*_i32(a,uint32(l4))=0
s= *_i32(a,uint32(l0)+96)
t= *_i32(a,uint32(s))
if t==1{goto g
}
g=0
h:h=g
i:if h==0{j=b
goto e
}
x= *_i32(a,uint32(l4))
i=base.B2i32(x==0)
goto d
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9131519,2065,8501717)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
goto i
g:f=int32(uint32(l1)>>3)
u= *_i32(a,uint32(l0)+92)
if uint32(f)<uint32(u){goto j
}
k:g=1
goto h
j:v= *_i32(a,uint32(l0)+88)
w=int32(*_u8(a,uint32(v+f)))
*_i32(a,uint32(l4))=int32(uint32(w)>>(uint(l1&7)%32))&1
goto k
}
func Fn18751(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,i,e,b,f,j,g,k,l,n int32
var o,t,c,u,v,w,h,p,q,x,r,s int64
d=0
if l1==d{goto a
}
i=l1&3
if uint32(l1)<4{goto b
}
o= -3750763034362895579
e=d
c:b=l0+e
t=int64(*_u8(a,uint32(b)))
c=1099511628211
u=int64(*_u8(a,uint32(b+1)))
v=int64(*_u8(a,uint32(b+2)))
w=int64(*_u8(a,uint32(b+3)))
h=((((o^t)*c^u)*c^v)*c^w)*c
f=e+4
if l1&-4!=f{o=h
e=f
goto c
}
if i==0{s=h
goto d
}
p=h
j=f
e:g=l0+j
q=p
k=i
f:x=int64(*_u8(a,uint32(g)))
r=(q^x)*1099511628211
l=1
n=k-l
if n!=0{g=g+l
q=r
k=n
goto f
}
s=r
d:return s
a:return-3750763034362895579
b:p= -3750763034362895579
j=d
goto e
}
func Fn18909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,d,i,j,k,l,n,o,p,q,e,r,s,t int32
var u,v,c,w,x,f,y int32
if l0==0{goto b
}
if l1==0{goto b
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9123201,1088,9251674)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn17930(m,15,786690,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
d:j= *_i32(a,uint32(l0)+4)
switch j-1{case 0:goto e
case 1:goto f
default:}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123201,1100,9251674)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,15,129,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,1105,9251674)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=0
Fn17930(m,15,524291,f,f)
a=m.M
y=m.ExcPending
if y==0{return 0
}
a:return 0
h: *_i32(a,uint32(l1))=c
return 1
c:if c!=0{goto h
}
goto g
f:s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l1))
u=Fn17322(m,b,s,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=u
goto c
e:k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l1))
n=Fn17318(m,b,k,l,1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
goto c
}
func Fn18948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,k,l,d,n,o,p,q,h,r,f,s,t,u,v int32
var b,w,i,x,y,z,A,B,C,D,E,F,e,g,G int32
_=D
c=0
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
m.G0=l-32
d=Fn18739(m,l1,18)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{g=c
goto c
}
o= *_i32(a,uint32(d)+8)
p= *_i32(a,uint32(o))
if base.B2i32(p==1)==0{g=c
goto c
}
q= *_i32(a,uint32(d)+24)
h=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+4)=l0
f=Fn18965(m,l1,h,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f!=0{goto g
}
b=Fn18967(m,l1,h,11652)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{e=c
goto b
}
i=0
x=Fn18973(m,b,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto h
}
d:Fn18963(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=c
b:g=e
c:G=m.G0
m.G0=G+32
return g
f:base.Wasm_trap_unreachable()
for{}
a:return 0
e:e=1
goto b
g:Fn18963(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn18973(m,f,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{e=c
goto b
}
goto e
h: *_i32(a,uint32(b)+100)=l0
z=int32(*_u8(a,uint32(b)+104))
A=z|1
*_u8(a,uint32(b)+104)=uint8(A)
B=Fn18971(m,b,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto e
}
D=Fn18972(m,b,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
goto d
}
func Fn19014(m*base.Module,l0 int32){a:=m.M
var l,b,n,c,g,e,h,f,o,i,p,j,k,d,q int32
l=m.G0
b=l-128
m.G0=b
if l0!=0{goto b
}
c:m.G0=b+128
return
b: *_i32(a,uint32(b)+64)=0
n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=n
c=0
d:g=c<<2
e= *_i32(a,uint32(b+g))
h=b- -64+g
f= *_i32(a,uint32(h))
if 16<=f{goto e
}
*_i32(a,uint32(h))=f+1
if e==0{d=c
goto a
}
i= *_i32(a,uint32(e+f<<2))
if i==0{d=c
goto a
}
p= *_i32(a,uint32(l0))
if p-1<=c{d=c
goto a
}
j=c+1
k=j<<2
*_i32(a,uint32(b+k))=i
*_i32(a,uint32(b- -64+k))=0
d=j
a:if 0<=d{c=d
goto d
}
Fn18829(m,l0,9119206,114)
a=m.M
q=m.ExcPending
if q!=0{goto f
}
goto c
e:if e!=0{goto g
}
h:d=c-1
goto a
g:Fn18829(m,e,9119206,102)
a=m.M
o=m.ExcPending
if o==0{goto h
}
f:return
}
func Fn19158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,j,b,k,l,f,n,o,p,q,r,d,g,h,s,t int32
var u,v,i,w,x,e int32
c=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=c
if l4==c{goto d
}
o= *_i32(a,uint32(l4)+8)
p= *_i32(a,uint32(l4))
q=Fn19157(m,l0,l2,l3,o,p,b+12,b+4,0,l5,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{e=c
goto b
}
d= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=d
g= *_i32(a,uint32(b)+4)
h=Fn17080(m,0,b+8,g,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18832(m,d,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h==0{goto e
}
c:Fn18829(m,d,9124475,173)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=h
b:m.G0=b+16
return e
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9124475,153,8430306)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
Fn17930(m,35,786690,f,f)
a=m.M
n=m.ExcPending
if n==0{e=c
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9124475,172,8430306)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,35,101,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn19273(m*base.Module){a:=m.M
var i,j,k,c,l,b,n,o,p,d,q,r,s,t,u,v int32
var e,w,f,x,y,g,z,h,A,B,C,D int32
_,_,_=t,x,B
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
m.G0=k-32
c=Fn19274(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto b
}
if c!=27910808{goto g
}
e=Fn19274(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if e==0{goto c
}
f= *_i32(a,uint32(e))
if f==0{goto c
}
x=m.T0[f].(func(*base.Module,int32,int32)int32)(m,24341648,8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:D=m.G0
m.G0=D+32
return
f:base.Wasm_trap_unreachable()
for{}
b:goto d
a:return
g:b=Fn19292(m,256,1,32,12288)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto b
}
o=Fn22225(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto e
}
d= *_i32(a,uint32(c)+12)
if d==0{goto e
}
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(b)+28)
t=m.T0[d].(func(*base.Module,int32,int32,float64)int32)(m,q,r,base.F64_mul(base.F64_convert_i32_u(s),float64(0.125)))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e:Fn19293(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto d
c:g=Fn18739(m,0,5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g==0{goto b
}
h=Fn19275(m,0,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h==0{goto b
}
B=Fn19267(m,h,24341648,8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn19730(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,o,i,p,j,b,q,g,h,r,k,l,n,e,s,d int32
var f int32
_=q
a= *(*int32)(unsafe.Add(c,uint32(l1)+132))
if a&4!=0{goto e
}
f:if l2!=0{goto g
}
k=1
if a&8==0{e=k
goto d
}
l= *(*int32)(unsafe.Add(c,uint32(l1)+144))
if l&32!=0{e=k
goto d
}
n=int32(uint32(l)>>6)&2
if n==0{goto a
}
e=n
d:if a&2==0{d=e
goto b
}
s=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if s&192!=0{d=e
goto b
}
a:d=0
b:return d
c:return f
e:o=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+140)))
if o&4==0{goto a
}
goto f
g:i=a&2
if i!=0{goto h
}
i:j=1
if a&j==0{goto j
}
if a&16!=0{f=j
goto c
}
goto a
h:p=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+136)))
if p&4==0{goto a
}
goto i
j:b=8256
q=base.B2i32(a&b==b)
if a&b==b{goto k
}
g=4
l:if a&b==b{f=g
goto c
}
if i!=0{f=g
goto c
}
h=0
if a&8==h{d=h
goto b
}
r=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+144)))
if r&2==0{d=h
goto b
}
f=5
goto c
k:g=3
goto l
}
func Fn19735(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,l,e,n,g,o,d,p,h,q,r,i,s,j,t int32
var k,b int32
_=n
c= *_i32(a,uint32(l1)+132)
f=c&2
if l2!=0{goto c
}
d=0
if f==d{b=d
goto a
}
p= *_i32(a,uint32(l1)+136)
if p&134!=128{b=d
goto a
}
h=Fn19840(m,l1,83,-1)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if h<0{b=d
goto a
}
r= *_i32(a,uint32(l1)+56)
i=Fn19877(m,r,h)
a=m.M
if i==0{goto e
}
s= *_i32(a,uint32(i)+4)
j=base.B2i32(0<s)
f:if j==0{b=d
goto a
}
t=int32(*_u8(a,uint32(l1)+132))
if t&4==0{b=d
goto a
}
k= *_i32(a,uint32(l1)+140)
if k&8==0{b=d
goto a
}
b=base.B2i32(k&257==0)
a:return b
c:if f==0{goto g
}
l=int32(*_u8(a,uint32(l1)+136))
if l&4==0{return 0
}
g:if c&1!=0{goto h
}
e=8256
n=base.B2i32(c&e==e)
if c&e==e{goto i
}
g=4
j:if c&e==e{b=g
goto a
}
if f!=0{b=g
goto a
}
if c&8==0{goto b
}
o=int32(*_u8(a,uint32(l1)+144))
if o&7==0{goto b
}
return 5
h:return int32(uint32(c)>>4)&1
i:g=3
goto j
b:return 0
d:return 0
e:j=0
goto f
}
func Fn19809(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,p,q,f,r,g,c,s,h,b,d,t,u,v,w,i int32
var j,k,x,y,l,z,n,o,A,B,C int32
if l1!=0{goto d
}
e=0
e:if e==0{goto f
}
g= *_i32(a,uint32(l0))
if g!=0{b=g
goto b
}
c=Fn19435(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto g
}
h:if c!=0{b=c
goto b
}
h=0
i=h
j=h
k=95
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9120913,k,8635660)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn17930(m,11,524303,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=i
o=j
j:Fn19961(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
if B==0{goto k
}
c:return 0
d:e=l0
goto e
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9120913,89,8635660)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,11,786690,f,f)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
b:d=Fn17136(m,24362176,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d==0{goto l
}
u=Fn19448(m,b,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto m
}
w= *_i32(a,uint32(l0))
if w==0{goto n
}
o:return b
g: *_i32(a,uint32(c)+24)=12215
goto h
l:n=0
o=b
goto j
m:i=d
j=b
k=105
goto i
n: *_i32(a,uint32(l0))=b
goto o
k:Fn19439(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn20432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,d,e,k,f,h,i,l,r,n,g,o,p,s,t int32
var u,v,j,w,x,y,z,b int32
c=0
q=m.G0
d=q-16
m.G0=d
if l0==c{b=c
goto b
}
e=1
if l1==0{b=e
goto b
}
k= *_i32(a,uint32(l1))
if k==0{b=e
goto b
}
f=l1
h=k
i=c
l=c
c:r=Fn37990(m,8870686,h)
a=m.M
if r!=0{goto d
}
if i!=0{goto e
}
n=f
g=f
f:o=f+20
p= *_i32(a,uint32(o))
if p!=0{f=o
h=p
i=n
l=g
goto c
}
if g==0{b=e
goto b
}
s=Fn18900(m,g,l0+4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{b=e
goto b
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9127680,161,8568018)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,57,103,j,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=j
b:m.G0=d+16
return b
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9110899,106,8672944)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d))=h
Fn17930(m,57,252,9040380,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
d:n=i
g=l
goto f
a:return 0
}
func Fn20572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,d,e,k,f,h,i,l,r,n,g,o,p,s,t int32
var u,v,w,j,x,y,z,A,b int32
c=0
q=m.G0
d=q-16
m.G0=d
if l0==c{b=c
goto b
}
e=1
if l1==0{b=e
goto b
}
k= *_i32(a,uint32(l1))
if k==0{b=e
goto b
}
f=l1
h=k
i=c
l=c
c:r=Fn37990(m,8872313,h)
a=m.M
if r!=0{goto d
}
if i!=0{goto e
}
n=f
g=f
f:o=f+20
p= *_i32(a,uint32(o))
if p!=0{f=o
h=p
i=n
l=g
goto c
}
if g==0{b=e
goto b
}
s=int32(*_u8(a,uint32(l0)+120))
t=Fn18902(m,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{b=e
goto b
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9120355,192,8568765)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,57,104,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=j
b:m.G0=d+16
return b
e:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9109330,38,8675016)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d))=h
Fn17930(m,57,252,9040380,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=0
goto b
d:n=i
g=l
goto f
a:return 0
}
func Fn20583(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,d,e,k,f,h,i,l,r,n,g,o,p,s,t int32
var u,v,w,j,x,y,z,A,b int32
c=0
q=m.G0
d=q-16
m.G0=d
if l0==c{b=c
goto b
}
e=1
if l1==0{b=e
goto b
}
k= *_i32(a,uint32(l1))
if k==0{b=e
goto b
}
f=l1
h=k
i=c
l=c
c:r=Fn37990(m,8872313,h)
a=m.M
if r!=0{goto d
}
if i!=0{goto e
}
n=f
g=f
f:o=f+20
p= *_i32(a,uint32(o))
if p!=0{f=o
h=p
i=n
l=g
goto c
}
if g==0{b=e
goto b
}
s=int32(*_u8(a,uint32(l0)+232))
t=Fn18902(m,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{b=e
goto b
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9120355,193,8568940)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,57,104,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=j
b:m.G0=d+16
return b
e:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9109330,38,8675016)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d))=h
Fn17930(m,57,252,9040380,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=0
goto b
d:n=i
g=l
goto f
a:return 0
}
func Fn21135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,n,o,b,g,p,q,r,s,t,h,i,d,u,e,v int32
var w,f,j,x,y,z,c,A,k int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=0
g= -1
*_i32(a,uint32(b)+8)=g
if l4!=0{goto d
}
h=g
i=0
e:d=Fn21388(m,l1,l2,i,h,l5,l6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
f=0
j= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(b)+8)
switch x-6{case 0:goto g
default:c=f
case 10:goto h
}
b:Fn19998(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=c
i:m.G0=b+16
return k
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l6)+4)
q=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,p,b+12,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto j
}
s= *_i32(a,uint32(b)+8)
t= *_i32(a,uint32(b)+12)
h=s
i=t
goto e
a:return 0
j:k=0
goto i
f:e=0
v=Fn19121(m,11772,9172482,l0,d,e,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
h:Fn17052(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=f
goto b
g:Fn17014(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=f
goto b
}
func Fn21553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{b:=m.M
var g,a,h,i,j,k,l,n,o,p,q,r,s,t,c,u int32
var v,d,w,e,x,y,z,A,B,C,f int32
g=m.G0
a=g-2096
m.G0=a
h=Fn18862(m,a+4,a+32,2048)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j=Fn18870(m,a+4,base.I64_extend_i32_u(l10),2)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l=Fn18859(m,a+4,1)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o=Fn18872(m,a+4,l3,l4)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=Fn18872(m,a+4,l5,l6)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s=Fn18860(m,a+4)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
if l7!=0{goto c
}
c=0
d:u=Fn18873(m,a+4,l7,c,1)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
d=a+2092
if d==0{goto e
}
w= *(*int32)(unsafe.Add(b,uint32(a+4)+12))
*(*int32)(unsafe.Add(b,uint32(d)))=w
e=1
f:if e==0{goto b
}
x=Fn18868(m,a+4)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto g
}
b:Fn18876(m,a+4)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
f=0
h:m.G0=a+2096
return f
g:A= *(*int32)(unsafe.Add(b,uint32(a)+2092))
B=Fn21540(m,l0,l1,l2,a+32,A,l9,l10)
b=m.M
C=m.ExcPending
if C==0{f=B
goto h
}
a:return 0
c:c=l8
goto d
e:e=0
goto f
}
func Fn21574(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,e,f,c,g,u int32
var v,h,w,i,x,y,z,A,B,C,D,E,F int32
var d int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,28,9130974,68)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=j
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+16)
o=Fn20074(m,l,n,b+12,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
s=Fn20074(m,q,r,b+20,b+24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
e=4
f=b+e
c=l0+e
g= *_i32(a,uint32(c)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
w= *_i32(a,uint32(c))
*_i32(a,uint32(f))=w
i=1
g:if i!=0{return b
}
b:x= *_i32(a,uint32(b))
Fn20064(m,b+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b)+16)
Fn18831(m,z,A,9130974,90)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(b)+24)
Fn18831(m,C,D,9130974,91)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
*_i64(a,uint32(b)+20)=d
*_i64(a,uint32(b)+12)=d
*_i64(a,uint32(b)+4)=d
*_i32(a,uint32(b))=x
Fn18829(m,b,9130974,80)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
e:u=Fn18033(m,g)
a=m.M
if u!=0{v= *_i32(a,uint32(c)+4)
h=v
goto f
}
i=0
goto g
}
func Fn21611(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,e,f,c,g,u int32
var v,h,w,i,x,y,z,A,B,C,D,E,F int32
var d int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,28,9130730,71)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=j
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+16)
o=Fn20074(m,l,n,b+12,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
s=Fn20074(m,q,r,b+20,b+24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
e=4
f=b+e
c=l0+e
g= *_i32(a,uint32(c)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
w= *_i32(a,uint32(c))
*_i32(a,uint32(f))=w
i=1
g:if i!=0{return b
}
b:x= *_i32(a,uint32(b))
Fn20067(m,b+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b)+16)
Fn18831(m,z,A,9130730,113)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(b)+24)
Fn18831(m,C,D,9130730,114)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
*_i64(a,uint32(b)+20)=d
*_i64(a,uint32(b)+12)=d
*_i64(a,uint32(b)+4)=d
*_i32(a,uint32(b))=x
Fn18829(m,b,9130730,103)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
e:u=Fn17989(m,g)
a=m.M
if u!=0{v= *_i32(a,uint32(c)+4)
h=v
goto f
}
i=0
goto g
}
func Fn21645(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,c,f,g,p,q,r,h,s,i,j,t,u,e,v,d int32
var w,x,y,z,k,A,B,l,C,D,n,b int32
o=m.G0
c=o-16
m.G0=c
f= *_i32(a,uint32(l1)+8)
if f==0{goto c
}
g=l0+8
p= *_i32(a,uint32(l1)+4)
q=Fn20070(m,g,f,p,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto d
}
h= *_i32(a,uint32(g))
if h==0{goto e
}
s= *_i32(a,uint32(h)+12)
i=1
j=int32(uint32(s)>>(uint(i)%32))&i
f:if j==0{goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9130650,614,8567855)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn17930(m,57,183,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=e
b:m.G0=c+16
return b
c:d=0
w= *_i32(a,uint32(l1))
x=Fn18926(m,w,l0+16,l0+20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=d
goto b
}
z= *_i32(a,uint32(l1)+44)
k=24
A=Fn18927(m,z,l1+k,l0+k,l0+28)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{b=d
goto b
}
l= *_i32(a,uint32(l1)+20)
if l!=0{goto g
}
h:b=1
goto b
a:return 0
d:b=0
goto b
e:j=0
goto f
g:C=Fn18900(m,l,c+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{b=d
goto b
}
n= *_i32(a,uint32(c)+12)
if n==0{b=d
goto b
}
*_i32(a,uint32(l0)+40)=n
goto h
}
func Fn21817(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,l,n,o,f,p,q,r,s,d,t,e,u,v int32
var w,x,y,z,c,A,g,h,B,C,D,E,F,G,i,H int32
var I int32
if l0==0{goto f
}
j= *_i32(a,uint32(l0))
b=Fn17752(m,j,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto g
}
h:return 0
f:return 0
a:return 0
g:l= *_i32(a,uint32(l0)+68)
if l==0{goto i
}
f= *_i32(a,uint32(l0)+8)
if f!=0{goto j
}
k:e= *_i32(a,uint32(l0)+12)
if e==0{goto e
}
if e==0{goto l
}
u=Fn18852(m,e,9046385)
a=m.M
if u==0{goto m
}
w=Fn18852(m,e,9046869)
a=m.M
if w==0{goto n
}
y=Fn18852(m,e,9017062)
a=m.M
if y!=0{goto o
}
z= *(*int32)(unsafe.Add(a,_consts[132]))
c=z
c:if c<0{goto b
}
A= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(A)+28)=c
e:g= *_i32(a,uint32(l0)+68)
if g!=0{goto p
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9121902,1255,8687397)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
Fn17930(m,57,177,i,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:Fn17726(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto h
i:n=Fn21796(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto e
}
goto b
j:if f==0{goto q
}
p=Fn18852(m,f,8501600)
a=m.M
if p==0{goto r
}
r=Fn18852(m,f,8873764)
a=m.M
if r!=0{goto s
}
s= *(*int32)(unsafe.Add(a,_consts[133]))
d=s
d:if d<0{goto b
}
t= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(t)+20)=d
goto k
q:d=1
goto d
r:q= *(*int32)(unsafe.Add(a,_consts[134]))
d=q
goto d
s:d= -1
goto d
l:c=4
goto c
m:v= *(*int32)(unsafe.Add(a,_consts[135]))
c=v
goto c
n:x= *(*int32)(unsafe.Add(a,_consts[136]))
c=x
goto c
o:c= -1
goto c
p:h=Fn17742(m,b,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l0)+60))
if C&3!=0{goto t
}
if h<=0{goto b
}
return b
t:if h<=0{goto b
}
D=Fn17729(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
return b
}
func Fn21899(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,b,e,i,f,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,g,x,c int32
h=m.G0
d=h-16
m.G0=d
if l1!=4{g=0
goto c
}
b= *_i32(a,uint32(l0))
e=0
*_i32(a,uint32(l0))=e
if b==e{c=e
goto b
}
i= *_i32(a,uint32(b)+144)
if i!=0{goto e
}
f= *_i32(a,uint32(b)+148)
j= *_i32(a,uint32(b)+152)
if j!=0{goto f
}
if f!=0{goto d
}
c=b
b:m.G0=d+16
return c
c:Fn20671(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
e:c=b
goto b
d:o= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(o)+48)
q=Fn20649(m,b,f,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto g
}
s= *_i32(a,uint32(b)+4)
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121993,448,9077770)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(s))
*_i32(a,uint32(d))=v
Fn17930(m,57,158,8415130,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=b
goto c
f:if f!=0{goto h
}
i:l=Fn20674(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{g=b
goto c
}
c=b
goto b
h:k= *_i32(a,uint32(b)+156)
if k&1==0{goto d
}
goto i
a:return 0
g:c=b
goto b
}
func Fn22374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,r,c,k,d,e,i,f,s,t,b,j,l,n,o,p int32
var q,u,v,w,x,y,g int32
h=0
r=m.G0
c=r-16
m.G0=c
if l0==h{goto e
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
d=l1
e=k
i=h
f=h
f:s=int32(*_u8(a,uint32(e)))
if s!=97{b=i
j=f
goto d
}
t=Fn37990(m,9021161,e+1)
a=m.M
if t!=0{goto g
}
if f!=0{goto h
}
b=d
j=d
d:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
e=n
i=b
f=j
goto f
}
if b==0{goto b
}
o=0
p= *_i32(a,uint32(l0)+264)
if p!=0{goto i
}
q=o
j:u=Fn18917(m,b,q,p)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{g=o
goto c
}
b:g=1
c:m.G0=c+16
return g
e:g=0
goto c
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9111368,45,8675292)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=e
Fn17930(m,57,252,9040380,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
goto c
g:b=i
j=f
goto d
i:q=l0+8
goto j
a:return 0
}
func Fn22424(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,r,c,k,d,e,i,f,s,t,b,j,l,n,o,p int32
var q,u,v,w,x,y,g int32
h=0
r=m.G0
c=r-16
m.G0=c
if l0==h{goto e
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
d=l1
e=k
i=h
f=h
f:s=int32(*_u8(a,uint32(e)))
if s!=97{b=i
j=f
goto d
}
t=Fn37990(m,9021161,e+1)
a=m.M
if t!=0{goto g
}
if f!=0{goto h
}
b=d
j=d
d:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
e=n
i=b
f=j
goto f
}
if b==0{goto b
}
o=0
p= *_i32(a,uint32(l0)+572)
if p!=0{goto i
}
q=o
j:u=Fn18917(m,b,q,p)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{g=o
goto c
}
b:g=1
c:m.G0=c+16
return g
e:g=0
goto c
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9111468,263,8675350)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=e
Fn17930(m,57,252,9040380,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
goto c
g:b=i
j=f
goto d
i:q=l0+316
goto j
a:return 0
}
func Fn22550(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,r,c,k,d,e,i,f,s,t,b,j,l,n,o,p int32
var q,u,v,w,x,y,g int32
h=0
r=m.G0
c=r-16
m.G0=c
if l0==h{goto e
}
if l1==0{goto b
}
k= *_i32(a,uint32(l1))
if k==0{goto b
}
d=l1
e=k
i=h
f=h
f:s=int32(*_u8(a,uint32(e)))
if s!=97{b=i
j=f
goto d
}
t=Fn37990(m,9021161,e+1)
a=m.M
if t!=0{goto g
}
if f!=0{goto h
}
b=d
j=d
d:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
e=n
i=b
f=j
goto f
}
if b==0{goto b
}
o=0
p= *_i32(a,uint32(l0)+580)
if p!=0{goto i
}
q=o
j:u=Fn18917(m,b,q,p)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{g=o
goto c
}
b:g=1
c:m.G0=c+16
return g
e:g=0
goto c
h:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9111519,129,8675380)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=e
Fn17930(m,57,252,9040380,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
goto c
g:b=i
j=f
goto d
i:q=l0+324
goto j
a:return 0
}
func Fn22782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,d,e,k,f,h,i,l,r,n,g,o,p,s,t int32
var u,v,j,w,x,y,z,b int32
c=0
q=m.G0
d=q-16
m.G0=d
if l0==c{b=c
goto b
}
e=1
if l1==0{b=e
goto b
}
k= *_i32(a,uint32(l1))
if k==0{b=e
goto b
}
f=l1
h=k
i=c
l=c
c:r=Fn37990(m,8916771,h)
a=m.M
if r!=0{goto d
}
if i!=0{goto e
}
n=f
g=f
f:o=f+20
p= *_i32(a,uint32(o))
if p!=0{f=o
h=p
i=n
l=g
goto c
}
if g==0{b=e
goto b
}
s=Fn18900(m,g,l0+28)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{b=e
goto b
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9120403,46,8568564)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,57,103,j,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=j
b:m.G0=d+16
return b
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9109380,38,8674141)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d))=h
Fn17930(m,57,252,9040380,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
d:n=i
g=l
goto f
a:return 0
}
func Fn22795(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,e,f,d,g,u int32
var v,h,w,i,x,y,z,A,B,C,D int32
var E,c int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,40,9135620,110)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=j
l= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+24)
o=Fn20074(m,l,n,b+20,b+24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+16)
s=Fn20074(m,q,r,b+12,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
e=4
f=b+e
d=l0+e
g= *_i32(a,uint32(d)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
w= *_i32(a,uint32(d))
*_i32(a,uint32(f))=w
i=1
g:if i!=0{E= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=E
return b
}
b:Fn20067(m,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+20)
Fn18829(m,y,9135620,120)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(b)+16)
Fn18831(m,A,B,9135620,121)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
Fn18829(m,b,9135620,131)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
e:u=Fn17989(m,g)
a=m.M
if u!=0{v= *_i32(a,uint32(d)+4)
h=v
goto f
}
i=0
goto g
}
func Fn22874(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_=q,s
b=m.G0
c=m.G4
if b-c<65536{goto e
}
d=m.G0
m.G0=d-32
if l1!=0{goto f
}
a:w=m.G0
m.G0=w+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if l0==0{goto c
}
e= *_i32(a,uint32(l0)+356)
if uint32(e)<=uint32(l1){goto d
}
f= *_i32(a,uint32(l0)+348)
if uint32(f)<=uint32(l1){goto g
}
h= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(h){goto d
}
i= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=i
*_i32(a,uint32(l0)+336)=l1
goto a
c:l= *(*int32)(unsafe.Add(a,_consts[137]))
if l!=0{goto h
}
i:u= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[u].(func(*base.Module,int32))(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
d:j= *_i32(a,uint32(l0)+528)
if j==0{goto c
}
Fn22852(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
g:g= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=g
*_i32(a,uint32(l0)+344)=l1
goto a
b:return
h:n= *(*int32)(unsafe.Add(a,_consts[138]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q=28166848
r= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=r-o
s=28166884
t= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=t-1
goto i
}
func Fn22979(m*base.Module,l0 int32)int32{a:=m.M
var b,c,l,f,g,n,o,h,p,q,r,s,i,t,d,e int32
var u,v,j,w,x,y,z,k int32
b=int32(*_u16(a,uint32(l0)+16))
if b&18!=0{goto e
}
j=514
if b&j!=j{goto a
}
w=int32(*_u8(a,uint32(l0)+18))
if w!=1{goto a
}
x= *_i32(a,uint32(l0)+8)
return x
b:return k
e:c= *_i32(a,uint32(l0)+12)
if b&1024==0{d=b
e=c
goto c
}
l= *_i32(a,uint32(l0))
f=l+c
if f<=0{goto f
}
g=f
g:n=Fn22914(m,l0,g,1)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
if n!=0{k=0
goto b
}
h= *_i32(a,uint32(l0))
if h!=0{goto h
}
i:r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0))
i=r+s
*_i32(a,uint32(l0)+12)=i
t=int32(*_u16(a,uint32(l0)+16))
d=t& -1537
e=i
c:u=d|16
*_u16(a,uint32(l0)+16)=uint16(u)
if e==0{goto j
}
v= *_i32(a,uint32(l0)+8)
return v
f:if b&16==0{d=b
e=c
goto c
}
g=1
goto g
d:return 0
h:p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,p+q,int32(0),h)
goto i
j:return 0
a:if b&1!=0{goto k
}
y=Fn22866(m,l0,1)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
k=y
goto b
k:return 0
}
func Fn23017(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,o,g,h,p,b,d,q,r,i,s,t,u,c,j int32
var k,l,v,w,x,n int32
e=24564760
if l0==0{b=e
goto b
}
f= *_i32(a,uint32(l0)+120)
if f==0{goto c
}
o=int32(*_u16(a,uint32(l0)+144))
if uint32(o)<=uint32(l1){goto c
}
b=f+l1*40
b:d=int32(*_u16(a,uint32(b)+16))
if d&2==0{goto d
}
q=int32(*_u8(a,uint32(b)+18))
if q!=1{goto d
}
r= *_i32(a,uint32(b)+12)
c=r
a:if l0!=0{goto g
}
h:return c
c:g= *_i32(a,uint32(l0))
h=25
*_i32(a,uint32(g)+64)=h
Fn22921(m,g,h)
a=m.M
p=m.ExcPending
if p==0{b=e
goto b
}
e:return 0
d:if d&16!=0{goto i
}
if d&1!=0{c=0
goto a
}
t=Fn22983(m,b,1)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
c=t
goto a
i:i= *_i32(a,uint32(b)+12)
if d&1024==0{c=i
goto a
}
s= *_i32(a,uint32(b))
c=s+i
goto a
g:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+36)
if k==0{goto j
}
f:w=Fn22912(m,j,k)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
n=w
k: *_i32(a,uint32(l0)+36)=n
goto h
j:l=0
v=int32(*_u8(a,uint32(j)+87))
if v==l{n=l
goto k
}
goto f
goto f
}
func Fn23030(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,j,k,l,n,o,p,q,g,h,e,c,d,i,r int32
var s int32
b=int32(*_u16(a,uint32(l0)+152))
if int32(uint32(b)>>2)&3==l1{goto c
}
f=1
if 2<uint32(l1){c=f
d=b
goto a
}
j=int32(*_i8(a,uint32(l0)+150))
if 0<=j{c=f
d=b
goto a
}
k=int32(*_u8(a,uint32(l0)+151))
if k!=1{goto d
}
l= *_i32(a,uint32(l0)+20)
if l<10{goto b
}
if base.B2i32(b&256==0)&base.B2i32(l1==2)!=0{goto b
}
h=0
e=b&-13|l1<<2
e: *_u16(a,uint32(l0)+152)=uint16(e)
c=h
d=e
a:i=int32(uint32(d)>>2)&3
if i!=0{goto f
}
s=int32(*_u16(a,uint32(l0)+146))
*_u16(a,uint32(l0)+144)=uint16(s)
return c
c:c=0
d=b
goto a
d:c=5
d=b
goto a
b:n=b&65523|l1<<2
*_u16(a,uint32(l0)+152)=uint16(n)
o=Fn22920(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
q=int32(*_u16(a,uint32(l0)+152))
if l1==2{goto h
}
g=0
i:h=o
e=q&-257|g
goto e
g:return 0
h:g=256
goto i
f:r=i<<2^12
*_u16(a,uint32(l0)+144)=uint16(r)
return c
}
func Fn23077(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var f,q,r,s,t,g,h,i,j,u,d,b,v,w,x,y int32
var k,z,l,A,n,o,e,B,p,c int32
f= *(*int32)(unsafe.Add(a,_consts[142]))
if f!=0{goto d
}
e:s=Fn22857(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{goto c
}
g=base.I32_wrap_i64(l1)
h=0
if h<g{goto f
}
i=h
g:j=Fn22861(m,l0,base.I64_extend_i32_u(i))
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if j!=0{c=j
goto a
}
c:d=0
b= *_i32(a,uint32(l2))
v=int32(*_u8(a,uint32(b)+87))
if v!=0{c=d
goto a
}
w=int32(*_u8(a,uint32(b)+88))
if w!=0{c=d
goto a
}
x=1
*_u8(a,uint32(b)+87)=uint8(x)
y= *_i32(a,uint32(b)+200)
if 0<y{goto h
}
i:k=0
*_u16(a,uint32(b)+308)=uint16(k)
z= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=z+1
l= *_i32(a,uint32(b)+268)
if l==k{c=d
goto a
}
Fn22913(m,l,8402340,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
n= *_i32(a,uint32(b)+268)
*_i32(a,uint32(n)+12)=7
o= *_i32(a,uint32(n)+168)
if o==0{c=d
goto a
}
e=o
j: *_i32(a,uint32(e)+12)=7
B= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=B+1
p= *_i32(a,uint32(e)+168)
if p!=0{e=p
goto j
}
c=d
a:return c
d:q=m.T0[f].(func(*base.Module,int32)int32)(m,700)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto c
}
goto e
b:return 0
f:i=g
goto g
h: *_i32(a,uint32(b)+296)=1
goto i
}
func Fn23215(m*base.Module,l0 int32){a:=m.M
var i,f,g,j,k,n,b,o,d,p,q,r,s,h,l,t int32
var c,u,e,v,w,x,y int32
i=0
f=int32(*_i8(a,uint32(l0)+68))
if i<=f{goto b
}
c:return
b:if f!=0{goto d
}
e:t= *_i32(a,uint32(l0)+116)
c= *_i32(a,uint32(t)+72)
u=int32(*_u8(a,uint32(c)+28))
if u&32!=0{goto f
}
Fn22906(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g:y=255
*_u8(a,uint32(l0)+68)=uint8(y)
goto c
d:g=l0+120
j=i
k=f
h:n= *_i32(a,uint32(g))
b= *_i32(a,uint32(n)+72)
o=int32(*_u8(a,uint32(b)+28))
if o&32!=0{goto i
}
Fn22906(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l0)+68))
h=s
j:l=j+1
if l<base.I32_extend8_s(h){g=g+4
j=l
k=h
goto h
}
goto e
i:d= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(d)+144)
*_i32(a,uint32(d)+144)=b
*_i32(a,uint32(b)+16)=p
q= *_i32(a,uint32(d)+128)
*_i32(a,uint32(d)+128)=q-1
h=k
goto j
a:return
f:e= *_i32(a,uint32(c)+20)
v= *_i32(a,uint32(e)+144)
*_i32(a,uint32(e)+144)=c
*_i32(a,uint32(c)+16)=v
w= *_i32(a,uint32(e)+128)
*_i32(a,uint32(e)+128)=w-1
goto g
}
func Fn23339(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aC,g,E,b,r,F,s,G,H,h,I,k,J,t,K,L int32
var u,l,N,O,P,Q,R,S,aD,T,c,U,V,aE,d,v int32
var W,w,X,Y,i,Z,n,aa,x,ab,ac,y,o,ad,ae,af int32
var ag,ah,ai,aF,aj,e,z,ak,aG,aH,al,f,A,am,B,an int32
var ao,j,ap,p,aq,C,ar,as,D,q,at,au,av,aw,ax,aI int32
var ay,az int32
var aA,aJ,aB,aK int64
aC=m.G0
g=aC-32
m.G0=g
aA= *_i64(a,uint32(l0))
E= *_i32(a,uint32(l0)+44)
if E!=0{goto f
}
U= *_i32(a,uint32(l0)+40)
aB=base.I64_rem_s(aA,base.I64_extend_i32_s(U))
if aB==0{goto d
}
V=base.I32_wrap_i64(aB)
if U-V<9{goto d
}
aE= *_i32(a,uint32(l0)+36)
d=aE+V
v=int32(*_u8(a,uint32(d)))
W=base.I32_extend8_s(v)
if 0<=W{goto g
}
w=int32(*_i8(a,uint32(d)+1))
if 0<=w{goto h
}
X=w&255
Y=int32(*_i8(a,uint32(d)+2))
i=(Y&127|v<<14)&2080895
if 0<=Y{goto i
}
Z=int32(*_i8(a,uint32(d)+3))
n=(Z&127|X<<14)&2080895
if 0<=Z{goto j
}
aa=int32(*_u8(a,uint32(d)+4))
x=aa|i<<14
ab=base.I32_extend8_s(aa)
if 0<=ab{goto k
}
ac=int32(*_i8(a,uint32(d)+5))
y=ac&255|n<<14
o=n|i<<7
if 0<=ac{goto l
}
ad=int32(*_i8(a,uint32(d)+6))
ae=ad&255|x<<14
if 0<=ad{goto m
}
ag=int32(*_i8(a,uint32(d)+7))
ah=ag&255|y<<14
ai=ae&2080895
if 0<=ag{goto n
}
aF=int32(*_u8(a,uint32(d)+8))
aj=15
*_i64(a,uint32(l1))=base.I64_extend_i32_u(ah<<8&532709120|(aF|ai<<(uint(aj)%32)))|base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|o<<4)<<32
e=9
a:aK= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=aK+base.I64_extend_i32_u(e)
e:az=0
o:m.G0=g+32
return az
f:b=E+base.I32_wrap_i64(aA)
r=int32(*_u8(a,uint32(b)))
F=base.I32_extend8_s(r)
if 0<=F{goto p
}
s=int32(*_i8(a,uint32(b)+1))
if 0<=s{goto q
}
G=s&255
H=int32(*_i8(a,uint32(b)+2))
h=(H&127|r<<14)&2080895
if 0<=H{goto r
}
I=int32(*_i8(a,uint32(b)+3))
k=(I&127|G<<14)&2080895
if 0<=I{goto s
}
J=int32(*_u8(a,uint32(b)+4))
t=J|h<<14
K=base.I32_extend8_s(J)
if 0<=K{goto t
}
L=int32(*_i8(a,uint32(b)+5))
u=L&255|k<<14
l=k|h<<7
if 0<=L{goto u
}
N=int32(*_i8(a,uint32(b)+6))
O=N&255|t<<14
if 0<=N{goto v
}
Q=int32(*_i8(a,uint32(b)+7))
R=Q&255|u<<14
S=O&2080895
if 0<=Q{goto w
}
aD=int32(*_u8(a,uint32(b)+8))
T=15
*_i64(a,uint32(l1))=base.I64_extend_i32_u(R<<8&532709120|(aD|S<<(uint(T)%32)))|base.I64_extend_i32_u(int32(uint32(K)>>3)&T|l<<4)<<32
c=9
b:aJ= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=aJ+base.I64_extend_i32_u(c)
goto e
p: *_i64(a,uint32(l1))=base.I64_extend_i32_u(r)
c=1
goto b
q: *_i64(a,uint32(l1))=base.I64_extend_i32_u(s)&255|base.I64_extend_i32_u(F)&127<<7
c=2
goto b
r: *_i64(a,uint32(l1))=base.I64_extend_i32_u(h|G<<7&16256)
c=3
goto b
s: *_i64(a,uint32(l1))=base.I64_extend_i32_u(k|h<<7)
c=4
goto b
t: *_i64(a,uint32(l1))=base.I64_extend_i32_u(t|k<<7)|base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
c=5
goto b
u: *_i64(a,uint32(l1))=base.I64_extend_i32_u(u|t<<7&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
c=6
goto b
v:P=7
*_i64(a,uint32(l1))=base.I64_extend_i32_u(O&-266354561|u<<(uint(P)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
c=P
goto b
w: *_i64(a,uint32(l1))=base.I64_extend_i32_u(R&-266354561|S<<7)|base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
c=8
goto b
d:z=0
x:ak=Fn23340(m,l0,1,g+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto y
}
if ak!=0{az=ak
goto o
}
aH= *_i32(a,uint32(g)+12)
al=int32(*_i8(a,uint32(aH)))
*_u8(a,uint32(g+16|z&15))=uint8(al)
if al<0{z=z+1
goto x
}
f=g+16
A=int32(*_u8(a,uint32(f)))
am=base.I32_extend8_s(A)
if 0<=am{goto z
}
B=int32(*_i8(a,uint32(f)+1))
if 0<=B{goto A
}
an=B&255
ao=int32(*_i8(a,uint32(f)+2))
j=(ao&127|A<<14)&2080895
if 0<=ao{goto B
}
ap=int32(*_i8(a,uint32(f)+3))
p=(ap&127|an<<14)&2080895
if 0<=ap{goto C
}
aq=int32(*_u8(a,uint32(f)+4))
C=aq|j<<14
ar=base.I32_extend8_s(aq)
if 0<=ar{goto D
}
as=int32(*_i8(a,uint32(f)+5))
D=as&255|p<<14
q=p|j<<7
if 0<=as{goto E
}
at=int32(*_i8(a,uint32(f)+6))
au=at&255|C<<14
if 0<=at{goto F
}
av=int32(*_i8(a,uint32(f)+7))
aw=av&255|D<<14
ax=au&2080895
if 0<=av{goto G
}
aI=int32(*_u8(a,uint32(f)+8))
ay=15
*_i64(a,uint32(l1))=base.I64_extend_i32_u(aw<<8&532709120|(aI|ax<<(uint(ay)%32)))|base.I64_extend_i32_u(int32(uint32(ar)>>3)&ay|q<<4)<<32
c:goto e
g: *_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
e=1
goto a
h: *_i64(a,uint32(l1))=base.I64_extend_i32_u(w)&255|base.I64_extend_i32_u(W)&127<<7
e=2
goto a
i: *_i64(a,uint32(l1))=base.I64_extend_i32_u(i|X<<7&16256)
e=3
goto a
j: *_i64(a,uint32(l1))=base.I64_extend_i32_u(n|i<<7)
e=4
goto a
k: *_i64(a,uint32(l1))=base.I64_extend_i32_u(x|n<<7)|base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
e=5
goto a
l: *_i64(a,uint32(l1))=base.I64_extend_i32_u(y|x<<7&266354560)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
e=6
goto a
m:af=7
*_i64(a,uint32(l1))=base.I64_extend_i32_u(ae&-266354561|y<<(uint(af)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(o)>>11))<<32
e=af
goto a
n: *_i64(a,uint32(l1))=base.I64_extend_i32_u(ah&-266354561|ai<<7)|base.I64_extend_i32_u(int32(uint32(o)>>4))<<32
e=8
goto a
y:return 0
z: *_i64(a,uint32(l1))=base.I64_extend_i32_u(A)
goto c
A: *_i64(a,uint32(l1))=base.I64_extend_i32_u(B)&255|base.I64_extend_i32_u(am)&127<<7
goto c
B: *_i64(a,uint32(l1))=base.I64_extend_i32_u(j|an<<7&16256)
goto c
C: *_i64(a,uint32(l1))=base.I64_extend_i32_u(p|j<<7)
goto c
D: *_i64(a,uint32(l1))=base.I64_extend_i32_u(C|p<<7)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
goto c
E: *_i64(a,uint32(l1))=base.I64_extend_i32_u(D|C<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
goto c
F: *_i64(a,uint32(l1))=base.I64_extend_i32_u(au&-266354561|D<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
goto c
G: *_i64(a,uint32(l1))=base.I64_extend_i32_u(aw&-266354561|ax<<7)|base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
goto c
}
func Fn23365(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,d,e,b,f,q,g,h,r,c,i,s,j,k,l,t int32
var u,v,n,w,x,o,y int32
p= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(p)+21))
if l2<d{goto e
}
x= *_i32(a,uint32(l0+(l2-d)<<2)+16)
o= -1
Fn22991(m,l1,x,o,1,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
e:e=24564760
b= *_i32(a,uint32(l0)+4)
if b==0{c=e
goto b
}
f= *_i32(a,uint32(b)+120)
if f==0{goto c
}
q=int32(*_u16(a,uint32(b)+144))
if uint32(q)<=uint32(l2){goto c
}
c=f+l2*40
b:i=int32(*_u16(a,uint32(c)+16))
if i&8192!=0{goto f
}
g:if b!=0{goto h
}
i:Fn23002(m,l1,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
c:g= *_i32(a,uint32(b))
h=25
*_i32(a,uint32(g)+64)=h
Fn22921(m,g,h)
a=m.M
r=m.ExcPending
if r==0{c=e
goto b
}
a:return 0
f:s=i&40959|16384
*_u16(a,uint32(c)+16)=uint16(s)
goto g
h:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(b)+36)
if k==0{goto j
}
d:u=Fn22912(m,j,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n=u
k: *_i32(a,uint32(b)+36)=n
goto i
j:l=0
t=int32(*_u8(a,uint32(j)+87))
if t==l{n=l
goto k
}
goto d
goto d
}
func Fn23520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,c,d,g,k,l,n,o,h,e,p,q,r,s,t int32
var u,v,i,f,w,x,y,z int32
j=int32(*_u16(a,uint32(l1)+5))
if j&320!=0{goto a
}
b= *_i32(a,uint32(l1)+40)
if b==0{goto a
}
c=int32(*_i16(a,uint32(l1)+34))
d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(d))
k=int32(*_u8(a,uint32(l1)))
if k!=169{goto c
}
t= *_i32(a,uint32(b)+40)
if t<=c{goto a
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u+c*24))
if v!=l1{goto a
}
i=0
f=Fn23499(m,g,l1,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if f==0{goto a
}
x=Fn23516(m,d,15642,f)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto a
}
z= *_i32(a,uint32(b)+36)
*_i32(a,uint32(z+c*24))=f
a:return 0
c:l= *_i32(a,uint32(b)+28)
if l<=c{goto a
}
n= *_i32(a,uint32(b)+24)
o= *_i32(a,uint32(n+c*20)+4)
if o!=l1{goto a
}
h=0
e=Fn23499(m,g,l1,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if e==0{goto a
}
q=Fn23516(m,d,15642,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{goto a
}
s= *_i32(a,uint32(b)+24)
*_i32(a,uint32(s+c*20)+4)=e
return 0
b:return 0
}
func Fn23608(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,j,g,k,l,n,c,d,o,p,q,r,h,s,e,t int32
var i,u,v,w,f int32
_=u
if l1!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+108)
j= *_i32(a,uint32(l0)+112)
if j<=b{goto d
}
*_i32(a,uint32(l0)+108)=b+1
n= *_i32(a,uint32(l0)+104)
c=n+b*20
*_i32(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=1
*_i64(a,uint32(c))=118
d=b
e:o= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(o)+87))
if p==0{goto f
}
g:e= *_i32(a,uint32(l0)+108)
t= *_i32(a,uint32(l0)+112)
if t<=e{goto h
}
*_i32(a,uint32(l0)+108)=e+1
w= *_i32(a,uint32(l0)+104)
f=w+e*20
*_i32(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=1
*_i64(a,uint32(f))=4294967382
goto c
d:g=0
k=Fn23055(m,l0,118,g,1,g)
a=m.M
l=m.ExcPending
if l==0{d=k
goto e
}
a:return
f:q= *_i32(a,uint32(l0)+104)
if d<0{goto i
}
h=d
j:Fn23046(m,l0,q+h*20,l1,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto g
i:r= *_i32(a,uint32(l0)+108)
h=r-1
goto j
h:i=1
u=Fn23055(m,l0,86,i,i,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
}
func Fn23754(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,b,I,h,J,v,l,w,n,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,x,ab,o,ac,ad,e,y int32
var c,ae,i,af,z,p,A,q,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,at,au,av,B,aw,r,ax,ay,f,az,aA int32
var aB,aC,d,aD,j,aE,C,s,D,t,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,E,aV,u,aW,aX,g int32
var F,G,k int32
H= *_i32(a,uint32(l0)+12)
b=H
b:I=int32(*_u8(a,uint32(b)))
h=I
w:switch h-139{case 0:goto x
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto e
case 29:goto y
case 31:goto z
case 33:goto A
case 38:goto i
case 39:goto B
default:}
if h==36{goto C
}
e:Z=int32(*_u16(a,uint32(b)+5))
if Z&1056!=0{goto D
}
if h==176{goto E
}
F:ab=int32(*_u8(a,uint32(b)+1))
o=ab
j:e=base.I32_extend8_s(o)
k:y= *_i32(a,uint32(l0)+16)
if y!=0{goto G
}
az=int32(*_u8(a,uint32(l0)+5))
if az&16!=0{goto H
}
if e!=0{k=e
goto f
}
return 1
C:ac= *_i32(a,uint32(b)+8)
ad=Fn23415(m,ac,0)
a=m.M
e=base.I32_extend8_s(ad)
goto k
i:X= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(X+8))
b=Y
goto b
A:W=int32(*_u8(a,uint32(b)+1))
if W!=88{goto e
}
goto i
B:R= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(R)+20)
T= *_i32(a,uint32(S)+20)
U=int32(*_i16(a,uint32(b)+32))
V= *_i32(a,uint32(T+U<<4+8))
b=V
goto b
x:O= *_i32(a,uint32(b)+20)
P= *_i32(a,uint32(O)+20)
Q= *_i32(a,uint32(P+8))
b=Q
goto b
l:w=68
n=int32(*_i16(a,uint32(b)+32))
if n<0{o=w
goto j
}
K=int32(*_i16(a,uint32(l)+34))
if K<=n{o=w
goto j
}
L= *_i32(a,uint32(l)+4)
N=int32(*_u8(a,uint32(L+n*12)+5))
e=base.I32_extend8_s(N)
goto k
z:v= *_i32(a,uint32(b)+44)
if v==0{goto e
}
l=v
goto l
y:J= *_i32(a,uint32(b)+44)
l=J
goto l
D:aa= *_i32(a,uint32(b+12))
b=aa
goto b
E:x=int32(*_u8(a,uint32(b)+2))
if x!=176{h=x
goto w
}
goto F
a:return base.B2i32(66<l1)
f:if k<66{goto I
}
if k!=66{goto a
}
return base.B2i32(l1==66)
m:if f<65{goto J
}
G=f
K:k=G|64
goto f
G:c=y
c:ae=int32(*_u8(a,uint32(c)))
i=ae
L:switch i-139{case 0:goto M
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto g
case 29:goto N
case 31:goto O
case 33:goto P
case 38:goto n
case 39:goto Q
default:}
if i==36{goto R
}
g:au=int32(*_u16(a,uint32(c)+5))
if au&1056!=0{goto S
}
if i==176{goto T
}
U:aw=int32(*_u8(a,uint32(c)+1))
r=aw
o:f=base.I32_extend8_s(r)
p:if e<65{goto m
}
if f<65{goto m
}
if 66<uint32(e){goto a
}
if 66<uint32(f){goto a
}
return 1
R:ax= *_i32(a,uint32(c)+8)
ay=Fn23415(m,ax,0)
a=m.M
f=base.I32_extend8_s(ay)
goto p
n:as= *_i32(a,uint32(c)+20)
at= *_i32(a,uint32(as+8))
c=at
goto c
P:ar=int32(*_u8(a,uint32(c)+1))
if ar!=88{goto g
}
goto n
Q:am= *_i32(a,uint32(c)+12)
an= *_i32(a,uint32(am)+20)
ao= *_i32(a,uint32(an)+20)
ap=int32(*_i16(a,uint32(c)+32))
aq= *_i32(a,uint32(ao+ap<<4+8))
c=aq
goto c
M:aj= *_i32(a,uint32(c)+20)
ak= *_i32(a,uint32(aj)+20)
al= *_i32(a,uint32(ak+8))
c=al
goto c
q:A=68
q=int32(*_i16(a,uint32(c)+32))
if q<0{r=A
goto o
}
ag=int32(*_i16(a,uint32(p)+34))
if ag<=q{r=A
goto o
}
ah= *_i32(a,uint32(p)+4)
ai=int32(*_u8(a,uint32(ah+q*12)+5))
f=base.I32_extend8_s(ai)
goto p
O:z= *_i32(a,uint32(c)+44)
if z==0{goto g
}
p=z
goto q
N:af= *_i32(a,uint32(c)+44)
p=af
goto q
S:av= *_i32(a,uint32(c+12))
c=av
goto c
T:B=int32(*_u8(a,uint32(c)+2))
if B!=176{i=B
goto L
}
goto U
H:aA= *_i32(a,uint32(l0)+20)
aB= *_i32(a,uint32(aA)+20)
aC= *_i32(a,uint32(aB)+8)
d=aC
d:aD=int32(*_u8(a,uint32(d)))
j=aD
V:switch j-139{case 0:goto W
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto h
case 29:goto X
case 31:goto Y
case 33:goto Z
case 38:goto r
case 39:goto aa
default:}
if j==36{goto ab
}
h:aT=int32(*_u16(a,uint32(d)+5))
if aT&1056!=0{goto ac
}
if j==176{goto ad
}
ae:aV=int32(*_u8(a,uint32(d)+1))
u=aV
s:g=base.I32_extend8_s(u)
t:if e<65{goto u
}
if g<65{goto u
}
if 66<uint32(e){goto a
}
if 66<uint32(g){goto a
}
return 1
ab:aW= *_i32(a,uint32(d)+8)
aX=Fn23415(m,aW,0)
a=m.M
g=base.I32_extend8_s(aX)
goto t
r:aR= *_i32(a,uint32(d)+20)
aS= *_i32(a,uint32(aR+8))
d=aS
goto d
Z:aQ=int32(*_u8(a,uint32(d)+1))
if aQ!=88{goto h
}
goto r
aa:aL= *_i32(a,uint32(d)+12)
aM= *_i32(a,uint32(aL)+20)
aN= *_i32(a,uint32(aM)+20)
aO=int32(*_i16(a,uint32(d)+32))
aP= *_i32(a,uint32(aN+aO<<4+8))
d=aP
goto d
W:aI= *_i32(a,uint32(d)+20)
aJ= *_i32(a,uint32(aI)+20)
aK= *_i32(a,uint32(aJ+8))
d=aK
goto d
v:D=68
t=int32(*_i16(a,uint32(d)+32))
if t<0{u=D
goto s
}
aF=int32(*_i16(a,uint32(s)+34))
if aF<=t{u=D
goto s
}
aG= *_i32(a,uint32(s)+4)
aH=int32(*_u8(a,uint32(aG+t*12)+5))
g=base.I32_extend8_s(aH)
goto t
Y:C= *_i32(a,uint32(d)+44)
if C==0{goto h
}
s=C
goto v
X:aE= *_i32(a,uint32(d)+44)
s=aE
goto v
ac:aU= *_i32(a,uint32(d+12))
d=aU
goto d
ad:E=int32(*_u8(a,uint32(d)+2))
if E!=176{j=E
goto V
}
goto ae
u:if g<65{goto af
}
F=g
ag:k=F|64
goto f
af:F=e
goto ag
J:G=e
goto K
I:return 1
}
func Fn23788(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_=r,t
c=m.G0
d=m.G4
if c-d<65536{goto e
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
if b==0{goto c
}
f= *_i32(a,uint32(b)+356)
if uint32(f)<=uint32(l0){goto d
}
g= *_i32(a,uint32(b)+348)
if uint32(g)<=uint32(l0){goto f
}
i= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(i){goto d
}
j= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=j
*_i32(a,uint32(b)+336)=l0
a:x=m.G0
m.G0=x+32
return
e:base.Wasm_trap_unreachable()
for{}
c:n= *(*int32)(unsafe.Add(a,_consts[137]))
if n!=0{goto g
}
h:v= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
d:k= *_i32(a,uint32(b)+528)
if k==0{goto c
}
Fn22852(m,b,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:h= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=h
*_i32(a,uint32(b)+344)=l0
goto a
b:return
g:o= *(*int32)(unsafe.Add(a,_consts[138]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=u-1
goto h
}
func Fn23916(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,p,q,r,d,s int32
var t,u,v,c,w,x,y int32
_=t
e=m.G0
b=e-128
m.G0=b
f=int32(*_u8(a,uint32(l1)+35))
if f!=0{goto d
}
h= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(h)+8))
if i&16!=0{goto e
}
d=0
*_i32(a,uint32(l1)+40)=d
*_i32(a,uint32(b))=l0
s=1
*_u16(a,uint32(b)+24)=uint16(s)
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=100
*_i32(a,uint32(b)+4)=b+26
t=Fn23402(m,l1,d,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn23403(m,b,l1,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(l0))
w=74
*_u8(a,uint32(c)+19)=uint8(w)
x=int32(*_u16(a,uint32(c)+16))
y=x|2048
*_u16(a,uint32(c)+16)=uint16(y)
b:m.G0=b+128
return
d:Fn22993(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
e:j= *_i32(a,uint32(l1)+8)
if j==0{goto c
}
k=int32(*_u8(a,uint32(l1)+38))
if k!=0{goto c
}
l= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l1)+4)
Fn22991(m,l0,l,n,0,15567)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto b
c:p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l1)+4)
Fn22991(m,l0,p,q,0,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn23961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,e,l,n,d,b,o,f,g,h,c int32
var i,p,q int64
j= *_i32(a,uint32(l3))
if 2<j{c=1
goto a
}
k=Fn37997(m,l1)
a=m.M
e=7
l=Fn22857(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{c=e
goto a
}
d=k+1
i=base.I64_extend_i32_u(d)+48
b=Fn22859(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if b==0{c=e
goto a
}
f=base.I32_wrap_i64(i)
if f!=0{goto c
}
d:g=b+48
*_i32(a,uint32(b))=g
if d!=0{goto e
}
f: *_i32(a,uint32(b)+40)=l4
*_i32(a,uint32(b)+4)=l2
h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=b
*_i32(a,uint32(b)+44)=h
if h==0{goto g
}
h:p= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+32)=p
q= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+24)=q
*_i32(a,uint32(b)+20)=15686
*_i32(a,uint32(b)+12)=15687
*_i32(a,uint32(b)+8)=1
*_i32(a,uint32(b)+16)=15688
c=0
a:return c
b:return 0
c:base.MemoryFill(m,b,int32(0),f)
goto d
e:base.MemoryCopy(m,g,l1,d)
goto f
g: *_i32(a,uint32(l0)+48)=b
goto h
}
func Fn24177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,e,c,k,l,f,g,n,d,o,p,q,r,s,h int32
var t,u,v,w,x,y,z,A,B,C,i int32
var D,E int64
_,_=x,z
j=m.G0
b=j-16
m.G0=b
e= *_i32(a,uint32(l0))
D= *_i64(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=l1
*_i64(a,uint32(b))=D
c=Fn22877(m,9562833,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if c==0{goto b
}
l= *_i32(a,uint32(e))
f=0
g=Fn22900(m,l,c,-1,128,f,b+12,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g==0{goto c
}
h=g
d:t= *(*int32)(unsafe.Add(a,_consts[137]))
if t!=0{goto e
}
f:B= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=h
g:m.G0=b+16
return i
a:return 0
b:i=7
goto g
c:d= *_i32(a,uint32(b)+12)
o=Fn22901(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==100{goto h
}
i:r=Fn22907(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=r
goto d
h:E=Fn22902(m,d,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(l2))=E
goto i
e:u= *(*int32)(unsafe.Add(a,_consts[138]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=A-1
goto f
}
func Fn24397(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,e,f,c,k,l,n,g,o,p,q,h,r int32
var s,t,i,d int64
j=m.G0
b=j-16
m.G0=b
e= *_i32(a,uint32(l0)+16)
f=e+l1<<4
c=l0+1096
Fn25425(m,c)
a=m.M
s= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f+232))=s
t= *_i64(a,uint32(c))
*_i64(a,uint32(f+224))=t
i= *_i64(a,uint32(l0)+984)
if i<=0{goto b
}
d=i
c: *_i64(a,uint32(e)+256)=d
k= *_i32(a,uint32(l0)+4)
if k!=0{goto d
}
e:n=int32(*_u8(a,uint32(l0)+1075))
if n&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto f
}
q= *(*int32)(unsafe.Add(a,_consts[143]))
if q<=0{goto a
}
g:if l1!=0{goto h
}
h=9844351
i: *_i32(a,uint32(b))=h
Fn24494(m,l0,8723577,b)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
a:m.G0=b+16
return
b:d=2000
goto c
d:Fn24764(m,l0,11,d,c)
a=m.M
l=m.ExcPending
if l==0{goto e
}
j:return
f:o= *_i32(a,uint32(g)+4)
if o<=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[143]))
if 0<p{goto g
}
goto a
h:h=8405750
goto i
}
func Fn24684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,g,h,b,i,j,d,f,k,l int32
var c int64
if l0==0{goto a
}
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c:c=0
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c
b=0
*_i32(a,uint32(l0)+100)=b
*_i64(a,uint32(l0)+92)=c
*_i64(a,uint32(l0)+64)=c
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+360)=1
*_i32(a,uint32(l0)+72)=b
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=i& -5
*_i32(a,uint32(l0)+32)=l0
if l1!=0{goto d
}
e:return 0
a:return 43
b:g= *_i32(a,uint32(l0)+32)
m.T0[e].(func(*base.Module,int32))(m,g)
a=m.M
h=m.ExcPending
if h==0{goto c
}
f:return 0
d:if l2== -1{goto g
}
d=l2
h:f=Fn25405(m,l1,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
*_i32(a,uint32(l0)+16)=f
if f==0{goto i
}
*_i32(a,uint32(l0)+28)=16264
*_i32(a,uint32(l0)+24)=16265
*_i32(a,uint32(l0)+20)=16266
*_i32(a,uint32(l0)+8)=1
*_i64(a,uint32(l0)+64)=base.I64_extend_i32_u(d)
l= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=l|4
goto e
g:j=Fn37997(m,l1)
a=m.M
d=j
goto h
i:return 27
}
func Fn24842(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l2)+108)
g= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
*_u16(a,uint32(l2)+148)=uint16(b)
*_i32(a,uint32(l2)+108)=b
i= *_i32(a,uint32(l2)+104)
j= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(l2)+100)=0
l= *_i32(a,uint32(l2)+88)
n= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l2)+88)=0
p= *_i32(a,uint32(l2)+92)
q= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l2)+92)=0
s= *_i32(a,uint32(l2)+96)
t= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l2)+96)=0
v= *_i32(a,uint32(l2)+112)
w= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l2)+112)=0
y= *_i32(a,uint32(l2)+120)
z= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l2)+120)=0
Fn24838(m,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[C].(func(*base.Module,int32))(m,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=m.G0
m.G0=E+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24875(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,i,d,e,j,k,l,f,n,g,o,p,q,r int32
var s,t int32
h=m.G0
b=h-32
m.G0=b
c= *_i32(a,uint32(l2)+28)
if c!=0{goto c
}
d=9844351
d: *_i32(a,uint32(b)+16)=d
e=Fn24833(m,l0,l1,8620258,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if e==0{goto e
}
f:m.G0=b+32
return e
c:i= *_i32(a,uint32(c))
d=i
goto d
b:return 0
e:k=int32(*_u8(a,uint32(l1)+155))
l=k&254
*_u8(a,uint32(l1)+155)=uint8(l)
if l0==0{goto a
}
f=int32(*_u8(a,uint32(l1)+152))
if f==3{goto a
}
n=int32(*_u8(a,uint32(l0)+1075))
if n&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto g
}
q= *(*int32)(unsafe.Add(a,_consts[145]))
if q<=0{goto a
}
h: *_i32(a,uint32(b)+4)=9231825
r= *_i32(a,uint32(f<<2)+uint32(_consts[146]))
*_i32(a,uint32(b))=r
Fn24498(m,l0,9158798,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:t=3
*_u8(a,uint32(l1)+152)=uint8(t)
goto f
g:o= *_i32(a,uint32(g)+4)
if o<=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[145]))
if 0<p{goto h
}
goto a
goto a
}
func Fn24987(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var e,f,r,g,b,s,c,h,t,i,d,j,u,k,v,w int32
var x,l,n int32
var o,p,q int64
if l0==0{goto a
}
if l1==0{goto a
}
e=l0
f=l1
d:r= *_i32(a,uint32(e))
if r== -1{goto e
}
o=2147483647
if uint64(o)<=uint64(l2){goto f
}
p=l2
g:if 0<l2{goto h
}
q=l2>>63
i:b=Fn14047(m,l0,l1,base.I32_wrap_i64(q))
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if b<=0{goto j
}
c=l0
h=l1
k:t= *_i32(a,uint32(c))
if t== -1{goto c
}
i=c+6
d=int32(*_u16(a,uint32(i)))
if d&12288==0{goto c
}
if d&4096!=0{goto l
}
j=int32(uint32(d)>>13)&1
m:u=d|j
*_u16(a,uint32(i))=uint16(u)
c:k=h-1
if k!=0{c=c+8
h=k
goto k
}
return b
j:x= *(*int32)(unsafe.Add(a,_consts[11]))
if x!=27{goto n
}
l=0
o:if b== -1{goto p
}
n=b
q:return n
a:v=Fn25429(m,l2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return v
e:g=f-1
if g!=0{e=e+8
f=g
goto d
}
goto a
f:p=o
goto g
h:q=p
goto i
b:return 0
l:j=3
goto m
n:l=b
goto o
p:n=l
goto q
}
func Fn25036(m*base.Module,l0 int32)int32{a:=m.M
var h,b,i,j,k,l,n,d,c,o,p,q,r,s,t,e int32
var u,v,w,x,y,f,z,g int32
var A int64
h= *(*int32)(unsafe.Add(a,_consts[147]))
b=m.T0[h].(func(*base.Module,int32,int32)int32)(m,1,16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+12)=4
*_i32(a,uint32(b))=24605044
*_i32(a,uint32(b)+8)=b
l=int32(*_u8(a,uint32(l0)+279))
n=l&223
*_u8(a,uint32(l0)+279)=uint8(n)
d= *_i32(a,uint32(l0)+208)
if d!=0{goto e
}
f: *_i32(a,uint32(l0)+208)=b
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+20)
A=m.T0[v].(func(*base.Module,int32,int32)int64)(m,l0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if A==0{goto b
}
x=int32(*_u8(a,uint32(l0)+1073))
if x&1==0{goto g
}
c:f=Fn25033(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f!=0{g=f
goto h
}
b:g=0
h:return g
a:return 0
d:j= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[j].(func(*base.Module,int32))(m,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 27
e:c=d
i:o= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+208)=o
p= *_i32(a,uint32(c))
q= *_i32(a,uint32(p)+12)
m.T0[q].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+208)
if e!=0{c=e
goto i
}
goto f
g:y=int32(*_u8(a,uint32(l0)+2165))
if y&32==0{goto b
}
goto c
goto c
}
func Fn25176(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,c,n,h,e,s,f,i,t,o,u,g,j,v,p int32
var q,k,r,d int32
b=0
if l1==b{d=b
goto a
}
if l2==0{d=b
goto a
}
*_i32(a,uint32(l2))= -1
l= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+8)
if l==c{d=b
goto a
}
n= *_i32(a,uint32(l0)+16)
if uint32(n)<uint32(c){goto d
}
h=c
e:e=h+1
if uint32(e)<uint32(c){goto f
}
b:if e==0{d=b
goto a
}
u= *_i32(a,uint32(l0))
g=u
j=0
g:v= *_i32(a,uint32(g))
if v==0{q=g
k=j
goto c
}
p=j+1
if e!=p{g=g+4
j=p
goto g
}
return 0
a:return d
c: *_i32(a,uint32(l0)+16)=k
r=1
*_i32(a,uint32(l0)+12)=l+r
*_i32(a,uint32(q))=l1
*_i32(a,uint32(l2))=k
d=r
goto a
d:h=n
goto e
f:s= *_i32(a,uint32(l0))
f=s+h<<2+4
i=e
h:t= *_i32(a,uint32(f))
if t==0{q=f
k=i
goto c
}
o=i+1
if c!=o{f=f+4
i=o
goto h
}
goto b
goto b
}
func Fn25230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,d,e,n,o,f,g,p,q,h,r,s,i,j,t int32
var u,c,v,w,k int32
l=m.G0
b=l-32
m.G0=b
if l2!=0{goto b
}
d=0
c:if d==0{goto d
}
if l0==0{goto e
}
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0))
i=r
j=s
f: *_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=j
t=Fn24729(m,9844310,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
g:if c!=0{goto h
}
k=27
i:m.G0=b+32
return k
b:d=base.B2i32(l2!=80)
goto c
d:if l0==0{goto j
}
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
f=n
g=o
k: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=g
p=Fn24729(m,9844252,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=p
goto g
j:e=9844351
f=e
g=e
goto k
a:return 0
e:h=9844351
i=h
j=h
goto f
h:v=Fn37997(m,c)
a=m.M
Fn24513(m,l3,c,v,16188)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
goto i
}
func Fn25331(m*base.Module)int32{a:=m.M
var w,x,y,g,z,A,b,B,c,l,h,d,n,i,j,o int32
var C,D,E,p,q,r,s,F,k,t,u,G,H,e,I,J int32
var K,v,L,N,f,O int32
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
m.G0=y-32
g=1
z= *(*int32)(unsafe.Add(a,_consts[148]))
if z!=24609188{f=g
goto a
}
A= *(*int32)(unsafe.Add(a,_consts[149]))
if A==0{f=g
goto a
}
b=Fn24786(m,9311892)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[149]))
if b==0{e=c
goto c
}
if c==0{e=c
goto c
}
l=c
h=27921684
h:d= *_i32(a,uint32(l)+4)
if b==0{goto d
}
if d==0{goto d
}
n=int32(*_u8(a,uint32(b)))
if n!=0{goto i
}
s=d
j:F=int32(*_u8(a,uint32(s)))
k=base.B2i32(F==0)
e:if k==0{goto k
}
G= *_i32(a,uint32(h))
e=G
c: *(*int32)(unsafe.Add(a,_consts[148]))=e
I= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[148]))
v= *_i32(a,uint32(K)+16)
if v==0{f=g
goto a
}
L=m.T0[v].(func(*base.Module)int32)(m)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f=L
a:O=m.G0
m.G0=O+32
return f
g:base.Wasm_trap_unreachable()
for{}
b:return 0
f:H= *(*int32)(unsafe.Add(a,_consts[149]))
e=H
goto c
d:k=base.B2i32(b|d==0)
goto e
i:i=b+1
j=d
o=n
l:C=int32(*_u8(a,uint32(o)+uint32(_consts[150])))
D=int32(*_u8(a,uint32(j)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[150])))
if C!=E{goto m
}
p=1
q=j+p
r=int32(*_u8(a,uint32(i)))
if r!=0{i=i+p
j=q
o=r
goto l
}
s=q
goto j
m:k=0
goto e
k:t=h+4
u= *_i32(a,uint32(t))
if u!=0{l=u
h=t
goto h
}
goto f
goto f
}
func Fn25338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,k,y,z,b,A,c,l,f,d,n,g,h,o int32
var B,C,D,p,q,r,s,E,i,t,u,F,G,e,H,I int32
var J,K,L,N,j,O int32
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
k=2
y= *(*int32)(unsafe.Add(a,_consts[148]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[149]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[149]))
if b==0{e=c
goto b
}
if c==0{e=c
goto b
}
l=c
f=27921684
h:d= *_i32(a,uint32(l)+4)
if b==0{goto d
}
if d==0{goto d
}
n=int32(*_u8(a,uint32(b)))
if n!=0{goto i
}
s=d
j:E=int32(*_u8(a,uint32(s)))
i=base.B2i32(E==0)
e:if i==0{goto k
}
F= *_i32(a,uint32(f))
e=F
b: *(*int32)(unsafe.Add(a,_consts[148]))=e
H= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[148]))
K= *_i32(a,uint32(J)+80)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
j=L
c:O=m.G0
m.G0=O+32
return j
g:base.Wasm_trap_unreachable()
for{}
a:return 0
f:G= *(*int32)(unsafe.Add(a,_consts[149]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[150])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[150])))
if B!=D{goto m
}
p=1
q=h+p
r=int32(*_u8(a,uint32(g)))
if r!=0{g=g+p
h=q
o=r
goto l
}
s=q
goto j
m:i=0
goto e
k:t=f+4
u= *_i32(a,uint32(t))
if u!=0{l=u
f=t
goto h
}
goto f
goto f
}
func Fn25339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,w,x,k,y,z,b,A,c,l,f,d,n,g,h,o int32
var B,C,D,p,q,r,s,E,i,t,u,F,G,e,H,I int32
var J,K,L,N,j,O int32
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
k=2
y= *(*int32)(unsafe.Add(a,_consts[148]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[149]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[149]))
if b==0{e=c
goto b
}
if c==0{e=c
goto b
}
l=c
f=27921684
h:d= *_i32(a,uint32(l)+4)
if b==0{goto d
}
if d==0{goto d
}
n=int32(*_u8(a,uint32(b)))
if n!=0{goto i
}
s=d
j:E=int32(*_u8(a,uint32(s)))
i=base.B2i32(E==0)
e:if i==0{goto k
}
F= *_i32(a,uint32(f))
e=F
b: *(*int32)(unsafe.Add(a,_consts[148]))=e
H= *(*int32)(unsafe.Add(a,_consts[144]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[148]))
K= *_i32(a,uint32(J)+84)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
j=L
c:O=m.G0
m.G0=O+32
return j
g:base.Wasm_trap_unreachable()
for{}
a:return 0
f:G= *(*int32)(unsafe.Add(a,_consts[149]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[150])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[150])))
if B!=D{goto m
}
p=1
q=h+p
r=int32(*_u8(a,uint32(g)))
if r!=0{g=g+p
h=q
o=r
goto l
}
s=q
goto j
m:i=0
goto e
k:t=f+4
u= *_i32(a,uint32(t))
if u!=0{l=u
f=t
goto h
}
goto f
goto f
}
func Fn25387(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,g,h,f,p,i,j,k,l,b,q,n,r,s,t int32
var u,v,c,w,x,e int32
o=m.G0
d=o-16
m.G0=d
g=2
h= *_i32(a,uint32(l0)+16)
f=Fn25192(m,h,8746260)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if f==0{e=g
goto c
}
i= *_i32(a,uint32(h)+216)
if i== -1{e=g
goto c
}
j= *_i32(a,uint32(f)+44)
if j==0{goto d
}
l=j
e:b=l&3
q=int32(*_u8(a,uint32(l0)+1075))
if q&64==0{c=b
goto a
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto f
}
t= *(*int32)(unsafe.Add(a,_consts[151]))
if t<=0{c=b
goto a
}
g: *_i32(a,uint32(d))=b
Fn24501(m,l0,8432914,d)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c=b
a:w=Fn24996(m,l0,l1,i,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
e=w
c:m.G0=d+16
return e
b:return 0
h:v= *_i32(a,uint32(f)+52)
if v!=0{c=1
goto a
}
e=0
goto c
d:k=int32(*_u8(a,uint32(l0)+199))
if k==0{goto h
}
l=k
goto e
f:r= *_i32(a,uint32(n)+4)
if r<=0{c=b
goto a
}
s= *(*int32)(unsafe.Add(a,_consts[151]))
if 0<s{goto g
}
c=b
goto a
}
func Fn25418(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,f,g,h,i,j,k,c,l,n,d int32
var e,o,r,p int64
q= *_i32(a,uint32(l0))
b=q
c:f=int32(*_u8(a,uint32(b)))
if base.B2i32(f!=32)&base.B2i32(f!=9)==0{goto d
}
*_i64(a,uint32(l1))=0
h=8
i=int32(*_u8(a,uint32(b)))
if uint32((i-58)&255)<246{d=h
goto a
}
j=int32(*_u8(a,uint32(i)+uint32(_consts[152])))
if j==0{d=h
goto a
}
k=j
c=b+1
e=0
e:o=base.I64_extend_i32_u(k)&15
r=base.I64_div_u_s(o^9223372036854775806,int64(10))
if r<e{goto f
}
p=e*10+o
l=int32(*_u8(a,uint32(c)))
if 246<=uint32((l-58)&255){goto g
}
b: *_i32(a,uint32(l0))=c
*_i64(a,uint32(l1))=p
d=0
a:return d
d:g=b+1
*_i32(a,uint32(l0))=g
b=g
goto c
f:return 7
g:n=int32(*_u8(a,uint32(l)+uint32(_consts[152])))
if n!=0{k=n
c=c+1
e=p
goto e
}
goto b
goto b
}
func Fn25557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,v,b,g,h,i,j,c,w,x,k,y,l,d,n,o int32
var p,z,q,r,s,e,t,u int32
f=int32(*_u16(a,uint32(l0)))
if l3==0{v=int32(*_u8(a,uint32(l0)+2))
s=f
e=v
}else{b=l2
g=f
h=l3
for{i=int32(*_u8(a,uint32(b)))
j=2
c=g<<6+24618704+int32(uint32(i)>>(uint(j)%32))&60
w=int32(*_u16(a,uint32(c)))
x=int32(*_u8(a,uint32(c)+2))
if x&j!=0{k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=k+1
y=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(k))=uint8(y)
}else{}
l=2
d=w<<6+24618704+i&15<<(uint(l)%32)
n=int32(*_u16(a,uint32(d)))
o=int32(*_u8(a,uint32(d)+2))
if o&l!=0{p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=p+1
z=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(p))=uint8(z)
}else{}
q=1
r=h-q
if r!=0{b=b+q
g=n
h=r
continue
}
break
break
}
s=n
e=o
}
*_u8(a,uint32(l0)+2)=uint8(e)
*_u16(a,uint32(l0))=uint16(s)
if e&1!=0{t=l3
}else{t= -523
}
if l4!=0{u=t
}else{u=l3
}
return u
}
func Fn25645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,l,b,i,n,j,k,o,p,q,e,r,c,s,t,u int32
var v,w,x,y,z,A,d,f,B,g int32
_,_=p,t
h=0
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=h
if l4==h{goto b
}
i= *_i32(a,uint32(l4))
if i==0{goto b
}
Fn18570(m,i)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l4))=0
b:j=0
k=b+12
o= *(*int32)(unsafe.Add(a,_consts[153]))
if o==j{goto f
}
g:e=Fn17258(m,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if e==0{goto c
}
c=Fn19137(m,e,16573,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn17198(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto c
}
v= *_i32(a,uint32(c))
if v!=1087{goto h
}
*_i32(a,uint32(k))=c
d=0
d:if d!=0{goto i
}
f=j
j:if l4==0{g=f
goto e
}
if d!=0{g=f
goto e
}
B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=B
g=0
e:m.G0=b+16
return g
a:return 0
f:p=28167996
q= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=q+1
goto g
c:z=Fn25617(m,l0,k,9364121,l1,l2,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
goto d
h:Fn18570(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn25714(m,l0,-14,8417758)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
goto d
i:f= -1
goto j
}
func Fn25686(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,c,l,n,o,d,p,q,r,s int32
var t,e,u,v,w int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l1)+480)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l1)+484)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l1)+456)
if d!=0{goto g
}
h: *_i32(a,uint32(l1))=0
r= *_i32(a,uint32(l1)+24)
if r!=0{goto i
}
j:w=m.G0
m.G0=w+32
return
b:base.Wasm_trap_unreachable()
for{}
c:base.MemoryFill(m,b,int32(0),int32(32))
i= *_i32(a,uint32(l1)+480)
j= *_i32(a,uint32(l0)+12)
m.T0[j].(func(*base.Module,int32,int32))(m,i,l0)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l1)+480)=0
goto d
}
a:return
e:base.MemoryFill(m,c,int32(0),int32(32))
l= *_i32(a,uint32(l1)+484)
n= *_i32(a,uint32(l0)+12)
m.T0[n].(func(*base.Module,int32,int32))(m,l,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+484)=0
goto f
g:p= *_i32(a,uint32(l0)+12)
m.T0[p].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto h
i:s= *_i32(a,uint32(l1)+136)
Fn17305(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+136)=0
e= *_i32(a,uint32(l1)+144)
if e!=0{goto k
}
l: *_i32(a,uint32(l1)+24)=0
goto j
k:u= *_i32(a,uint32(l0)+12)
m.T0[u].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+144)=0
goto l
}
func Fn25752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,b,d,u,e,N,f,O,v,P,w,g,Q,R,S,h int32
var i,j,T,x,U,k,l,V,y,W,X,n,o,p,Y,z int32
var Z,aa,A,q,r,ab,B,ac,s,t,ad,C,ae,af,D int32
var c,E,F,G,H,I,J,K int64
L=m.G0
b=L-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
if l1==0{d=0
u=8
*_i32(a,uint32(l0))=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(d,u)
D=4
}else{e=b+12
N= *_i32(a,uint32(l1))
f=N&15
O= *_i32(a,uint32(e))
v=8
*_i32(a,uint32(O))=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(f,v)
P= *_i32(a,uint32(e))
*_i32(a,uint32(e))=P+4
w= *_i32(a,uint32(l1))
if w&1!=0{g=b+12
c= *_i64(a,uint32(l1)+8)
Q= *_i32(a,uint32(g))
E=56
F=65280
G=40
H=16711680
I=24
J=4278190080
K=8
*_i64(a,uint32(Q))=c<<(uint(E)%64)|c&F<<(uint(G)%64)|(c&H<<(uint(I)%64)|c&J<<(uint(K)%64))|(int64(uint64(c)>>(uint(K)%64))&J|int64(uint64(c)>>(uint(I)%64))&H|(int64(uint64(c)>>(uint(G)%64))&F|int64(uint64(c)>>(uint(E)%64))))
R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+8
S= *_i32(a,uint32(l1))
h=S
}else{h=w
}
if h&2!=0{i=b+12
j= *_i32(a,uint32(l1)+16)
T= *_i32(a,uint32(i))
x=8
*_i32(a,uint32(T))=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(j,x)
U= *_i32(a,uint32(i))
*_i32(a,uint32(i))=U+4
k=b+12
l= *_i32(a,uint32(l1)+20)
V= *_i32(a,uint32(k))
y=8
*_i32(a,uint32(V))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(l,y)
W= *_i32(a,uint32(k))
*_i32(a,uint32(k))=W+4
X= *_i32(a,uint32(l1))
n=X
}else{n=h
}
if n&4!=0{o=b+12
p= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(o))
z=8
*_i32(a,uint32(Y))=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(z)%32))^base.I32_rotr(p,z)
Z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=Z+4
aa= *_i32(a,uint32(l1))
A=aa
}else{A=n
}
if A&8!=0{q=b+12
r= *_i32(a,uint32(l1)+28)
ab= *_i32(a,uint32(q))
B=8
*_i32(a,uint32(ab))=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(r,B)
ac= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ac+4
s=b+12
t= *_i32(a,uint32(l1)+32)
ad= *_i32(a,uint32(s))
C=8
*_i32(a,uint32(ad))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(C)%32))^base.I32_rotr(t,C)
ae= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ae+4
}else{}
af= *_i32(a,uint32(b)+12)
D=af-l0
}
m.G0=b+16
return D
}
func Fn25848(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,k,e,b,l,n,o,p,c,q,r,s,t,u,f int32
var g,v,h,w,x,i,y,z int32
_,_=r,y
j= *_i32(a,uint32(l0)+792)
d= *_i32(a,uint32(l0)+804)
if d!=0{goto d
}
e:if uint32(l1)<=uint32(j){goto f
}
g:r=Fn25846(m,l0,l1,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn25816(m,l0,8540855)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
d:Fn25824(m,l0,d)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+804)=0
goto e
}
a:return 0
b:i=0
y=Fn25846(m,l0,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 1
h:Fn25836(m,l0,c,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l1==0{goto c
}
f= *_i32(a,uint32(l0)+220)
g=768
v=int32(*_u8(a,uint32(l0)+391))
if v&32!=0{goto i
}
h=base.B2i32(f&2048==0)
j:if h==0{goto c
}
w= *_i32(a,uint32(l0)+416)
x=Fn14991(m,w,c,l1)
a=m.M
*_i32(a,uint32(l0)+416)=x
c:goto b
f: *_i32(a,uint32(l0)+808)=l1
e=0
*_u8(a,uint32(l0)+800)=uint8(e)
b= *_i32(a,uint32(l0)+388)
*_u8(a,uint32(l0)+799)=uint8(b)
l= *_i32(a,uint32(l0)+216)
*_u8(a,uint32(l0)+812)=uint8(l)
n=int32(uint32(b)>>8)
*_u8(a,uint32(l0)+798)=uint8(n)
o=int32(uint32(b)>>16)
*_u8(a,uint32(l0)+797)=uint8(o)
p=int32(uint32(b)>>24)
*_u8(a,uint32(l0)+796)=uint8(p)
if l1==e{goto k
}
c=Fn25829(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+804)=c
if c!=0{goto h
}
goto g
k: *_i32(a,uint32(l0)+804)=0
goto b
i:h=base.B2i32(f&g!=g)
goto j
}
func Fn25979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,b,e,j,s,t,u,v,w,k,x,y,z,A,l,f int32
var B,C,c,n,h,o,p,D,E,F,i,G,H,g,q,I int32
var d int32
var J,K int64
r=m.G0
b=r-48
m.G0=b
*_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+20)=l2
e=b+28
if l1!=0{goto d
}
j=9159252
e: *_i32(a,uint32(e)+16)=j
*_i32(a,uint32(e)+12)=l4
*_i64(a,uint32(e)+4)=0
*_i32(a,uint32(e))=b+20
s=Fn26013(m,b+28,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{d=9
goto a
}
u=Fn26004(m,b+28,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{d=9
goto a
}
w= *_i32(a,uint32(b)+16)
if w!=0{goto f
}
g:d=0
a:m.G0=b+48
return d
d:j=9162744
goto e
b:return 0
f:k=0
h:if l1!=0{goto i
}
z=Fn26004(m,b+28,b+4)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{d=9
goto a
}
J=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(b)+8)=J
j:l=0
f= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l0)+12)
if f==B{goto k
}
i=f
l: *_i32(a,uint32(l0)+8)=i+1
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+4)
g=G+H*i
c:if g==0{d=26
goto a
}
K= *_i64(a,uint32(b)+8)
*_i64(a,uint32(g))=K
q=k+1
I= *_i32(a,uint32(b)+16)
if uint32(q)<uint32(I){k=q
goto h
}
goto g
i:x=Fn26005(m,b+28,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto j
}
d=9
goto a
k:C= *_i32(a,uint32(l0)+4)
c=C*f
if c|f<0{g=l
goto c
}
n= *_i32(a,uint32(l0))
h=Fn25953(m,c<<1)
a=m.M
if h==0{g=l
goto c
}
*_i32(a,uint32(l0))=h
o=0
p=base.B2i32(c==o)
if p==o{goto m
}
n:if p==0{goto o
}
p:E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=E<<1
Fn38023(m,n)
a=m.M
F= *_i32(a,uint32(l0)+8)
i=F
goto l
m:base.MemoryFill(m,c+h,int32(0),c)
goto n
o:D= *_i32(a,uint32(l0))
base.MemoryCopy(m,D,n,c)
goto p
}
func Fn26069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,h,i,j,k,d,w,l,n,o,p,x,e,q,r int32
var y,z,s,f,t,g,u,v,A,B int32
if 2<=l2{b=l3
c=0
for{h=l0+c
i=16
j=l1+b>>(uint(i)%32)
k=int32(*_u8(a,uint32(j)))
d=1
w=int32(*_u8(a,uint32(j+d)))
l=9
n=127
o= -64
p=7
x=k+int32(uint32((w-k)*(int32(uint32(b)>>(uint(l)%32))&n)-o)>>(uint(p)%32))
*_u8(a,uint32(h))=uint8(x)
e=b+l4
q=l1+e>>(uint(i)%32)
r=int32(*_u8(a,uint32(q)))
y=int32(*_u8(a,uint32(q+d)))
z=r+int32(uint32((y-r)*(int32(uint32(e)>>(uint(l)%32))&n)-o)>>(uint(p)%32))
*_u8(a,uint32(h+d))=uint8(z)
s=e+l4
f=c+2
if f<l2-1{b=s
c=f
continue
}
break
break
}
t=l0+f
g=s
}else{t=l0
g=l3
}
if l2&1!=0{u=l1+g>>16
v=int32(*_u8(a,uint32(u)))
A=int32(*_u8(a,uint32(u+1)))
B=v+int32(uint32((A-v)*(int32(uint32(g)>>9)&127)- -64)>>7)
*_u8(a,uint32(t))=uint8(B)
}else{}
return
}
func Fn26071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,h,d,i,j,k,e,x,l,n,y,f,o,p,z int32
var A,q,r,s,t,g,u,v,w,B,C int32
if 2<=l2{b=l0
c=l3
h=0
for{d=16
i=1
j=l1+c>>(uint(d)%32)<<(uint(i)%32)
k=int32(*_u16(a,uint32(j)))
e=2
x=int32(*_u16(a,uint32(j+e)))
l=65535
n=32768
y=k+int32(uint32((x-k)*(c&l)+n)>>(uint(d)%32))
*_u16(a,uint32(b))=uint16(y)
f=c+l4
o=l1+f>>(uint(d)%32)<<(uint(i)%32)
p=int32(*_u16(a,uint32(o)))
z=int32(*_u16(a,uint32(o+e)))
A=p+int32(uint32((z-p)*(f&l)+n)>>(uint(d)%32))
*_u16(a,uint32(b+e))=uint16(A)
q=b+4
r=f+l4
s=h+e
if s<l2-1{b=q
c=r
h=s
continue
}
break
break
}
t=q
g=r
}else{t=l0
g=l3
}
if l2&1!=0{u=16
v=l1+g>>(uint(u)%32)<<1
w=int32(*_u16(a,uint32(v)))
B=int32(*_u16(a,uint32(v+2)))
C=w+int32(uint32((B-w)*(g&65535)+32768)>>(uint(u)%32))
*_u16(a,uint32(t))=uint16(C)
}else{}
return
}
func Fn26220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,u,v,w,p,x,b,y,z,A,B,c,C,D,E,F int32
var q,G,e,f,g,r,H,h,i,j,s,I,k,l,n,o int32
var J,K,L,t int32
d=l0+468
u= *_i32(a,uint32(l0)+528)
m.T0[u].(func(*base.Module,int32,int32,int32,int32))(m,d,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+480)
p=(w+31)& -32
x= *_i32(a,uint32(l0)+512)
b=p*x
y= *_i32(a,uint32(l0)+496)
z=int32(*_u8(a,uint32(l0)+500))
A=int32(*_u8(a,uint32(z)+uint32(_consts[154])))
B=base.I32_div_s(p,A)
c=y*B
C= *_i32(a,uint32(l0)+492)
if c<=C{goto g
}
h:E= *_i32(a,uint32(l0)+520)
m.T0[E].(func(*base.Module,int32))(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=160
if c!=0{goto i
}
j:e=c*q
f=Fn26112(m,e)
a=m.M
if f==0{goto c
}
if e!=0{goto k
}
l:g=f
m: *_i32(a,uint32(l0)+488)=g
if g==0{goto b
}
*_i32(a,uint32(l0)+492)=c
r=4
if b!=0{goto n
}
o:h=b*r
i=Fn26112(m,h)
a=m.M
if i==0{goto d
}
if h!=0{goto p
}
q:j=i
r: *_i32(a,uint32(l0)+504)=j
if j==0{goto b
}
s=1
if b!=0{goto s
}
t:k=b*s
l=Fn26112(m,k)
a=m.M
if l==0{goto e
}
if k!=0{goto u
}
v:n=l
w: *_i32(a,uint32(l0)+516)=n
if n==0{goto b
}
*_i32(a,uint32(l0)+508)=b
return 0
a:return 0
f:return t
g:D= *_i32(a,uint32(l0)+508)
if b<=D{t=0
goto f
}
goto h
c:g=0
goto m
i:G=base.I32_div_u_s(int32(2147418101),c)
if uint32(G)<uint32(q){goto c
}
goto j
k:base.MemoryFill(m,f,int32(0),e)
goto l
b:o=0
J= *_i32(a,uint32(l0)+528)
m.T0[J].(func(*base.Module,int32,int32,int32,int32))(m,d,o,o,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn26218(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=1
goto f
d:j=0
goto r
n:H=base.I32_div_u_s(int32(2147418101),b)
if uint32(H)<uint32(r){goto d
}
goto o
p:base.MemoryFill(m,i,int32(0),h)
goto q
e:n=0
goto w
s:I=base.I32_div_u_s(int32(2147418101),b)
if uint32(I)<uint32(s){goto e
}
goto t
u:base.MemoryFill(m,l,int32(0),k)
goto v
}
func Fn26770(m*base.Module,l0 int32,l1 int32,l2 int32){h:=m.M
var q,a,i,j,k,l,b,e,c,d,f,r,n,g,o,s int32
var t,p int32
q=m.G0
a=q-144
m.G0=a
if l2==0{}else{if l1!=0{base.MemoryCopy(m,a,l0,l1)
}else{}
i=1
if l1<=i{j=i
}else{j=l1
}
k=1
l=l1-k
b=k
e= -1
for{if b==j{break
}
c= -20
d=e
f=0
for{if c!=0{r= *(*int32)(unsafe.Add(h,uint32(c+(l2*20+24792848))))
n=0
if n<d{g=d
}else{g=n
}
if g<l{o=g
}else{o=l
}
s=int32(*(*uint8)(unsafe.Add(h,uint32(a+o))))
c=c+4
d=d+1
f=f+r*s
continue
}
break
break
}
t=int32(uint32(f+8)>>4)
*(*uint8)(unsafe.Add(h,uint32(l0+b)))=uint8(t)
p=1
b=b+p
e=e+p
continue
break
}
}
m.G0=a+144
return
}
func Fn26830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,b,w,e,af,G,x,y,z,o,p,q,i,r,j,s int32
var t,A,B,H,I,J,c,K,L,N,O,P,Q,R,S,T int32
var U,V,W,X,Y,Z,aa,ag,f,g,u,v,k,l,ab,ac int32
var C,D,d,E,h,n,ah,ad,ai,aj,ak,ae,al,am int32
F=4
b=l0-F
w=F
b:if w==0{return
}
e=int32(*_u8(a,uint32(l3)))
af=int32(*_u8(a,uint32(l2)))
G=int32(*_u8(a,uint32(b)))
x=1
y=b+x
z=int32(*_u8(a,uint32(y)))
o=b+2
p=int32(*_u8(a,uint32(o)))
q=b+3
i=int32(*_u8(a,uint32(q)))
r=b+4
j=int32(*_u8(a,uint32(r)))
s=b+5
t=int32(*_u8(a,uint32(s)))
A=b+6
B=int32(*_u8(a,uint32(A)))
H=b+7
I=int32(*_u8(a,uint32(H)))
J=p-t
c=31
K=J>>(uint(c)%32)
L=i-j
N=L>>(uint(c)%32)
O=G-z
P=O>>(uint(c)%32)
Q=z-p
R=Q>>(uint(c)%32)
S=p-i
T=S>>(uint(c)%32)
U=t-j
V=U>>(uint(c)%32)
W=B-t
X=W>>(uint(c)%32)
Y=I-B
Z=Y>>(uint(c)%32)
aa=0-base.B2i32(uint32(int32(uint32(J^K-K)>>(uint(x)%32))+(L^N-N)<<(uint(x)%32))<=uint32(af))&(base.B2i32(uint32(O^P-P)<=uint32(e))&base.B2i32(uint32(Q^R-R)<=uint32(e))&base.B2i32(uint32(S^T-T)<=uint32(e))&base.B2i32(uint32(U^V-V)<=uint32(e))&base.B2i32(uint32(W^X-X)<=uint32(e))&base.B2i32(uint32(Y^Z-Z)<=uint32(e)))
ag=int32(*_u8(a,uint32(l4)))
f=1
g=3
if aa==0{goto a
}
if 0-base.B2i32(uint32(p-i+f)<uint32(g))&base.B2i32(uint32(t-j+f)<uint32(g))&base.B2i32(uint32(z-i+f)<uint32(g))&base.B2i32(uint32(B-j+f)<uint32(g))&base.B2i32(uint32(G-i+f)<uint32(g))&base.B2i32(uint32(I-j+f)<uint32(g))==0{goto a
}
u=int32(*_u8(a,uint32(H)))
v=int32(*_u8(a,uint32(A)))
k=int32(*_u8(a,uint32(s)))
l=int32(*_u8(a,uint32(r)))
ab=int32(*_u8(a,uint32(q)))
ac=4
C=ab+ac
D=int32(*_u8(a,uint32(b)))
d=3
E=int32(*_u8(a,uint32(y)))
h=1
n=int32(*_u8(a,uint32(o)))
ah=int32(uint32(l+(C+D*d+E<<(uint(h)%32)+n))>>(uint(d)%32))
*_u8(a,uint32(y))=uint8(ah)
ad=C+E
ai=int32(uint32(k+(l+(ad+(n+D)<<(uint(h)%32))))>>(uint(d)%32))
*_u8(a,uint32(o))=uint8(ai)
aj=int32(uint32(v+(k+(n+(E+(l+D))+ab<<(uint(h)%32)))+ac)>>(uint(d)%32))
*_u8(a,uint32(q))=uint8(aj)
ak=int32(uint32(u+(v+(k+(n+ad+l<<(uint(h)%32)))))>>(uint(d)%32))
*_u8(a,uint32(r))=uint8(ak)
ae=l+C
al=int32(uint32(v+(n+ae)+(k+u)<<(uint(h)%32))>>(uint(d)%32))
*_u8(a,uint32(s))=uint8(al)
am=int32(uint32(u+(k+ae)+(u+v)<<(uint(h)%32))>>(uint(d)%32))
*_u8(a,uint32(A))=uint8(am)
c:b=b+l1
w=w-1
goto b
a:Fn26811(m,aa,ag,o,q,r,s)
a=m.M
goto c
}
func Fn26845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var v,b,e,ak,al,s,w,x,f,y,g,z,h,A,i,B int32
var C,D,E,c,F,G,H,I,j,J,K,L,N,O,P,Q int32
var R,S,am,k,T,l,U,V,W,X,Y,Z,aa,n,o,p int32
var q,ab,ac,ad,ae,r,af,ag,ah,t,ai,d,an,u,ao,aj int32
var ap,aq int32
v=0
b=l1<<1
e=v
b:if e==8{return
}
ak=int32(*_u8(a,uint32(l3)))
al=int32(*_u8(a,uint32(l2)))
s=e+(l0+l1*-6)
w=int32(*_u16(a,uint32(s)))
x=s+b
f=int32(*_u16(a,uint32(x)))
y=b+x
g=int32(*_u16(a,uint32(y)))
z=b+y
h=int32(*_u16(a,uint32(z)))
A=b+z
i=int32(*_u16(a,uint32(A)))
B=b+A
C=int32(*_u16(a,uint32(B)))
D=l5-8
E=f-i
c=31
F=E>>(uint(c)%32)
G=1
H=g-h
I=H>>(uint(c)%32)
j=base.I32_extend16_s(ak<<(uint(D)%32))
J=C-i
K=J>>(uint(c)%32)
L=i-h
N=L>>(uint(c)%32)
O=w-f
P=O>>(uint(c)%32)
Q=f-g
R=Q>>(uint(c)%32)
S=0-base.B2i32(int32(uint32(E^F-F)>>(uint(G)%32))+(H^I-I)<<(uint(G)%32)<=base.I32_extend16_s(al<<(uint(D)%32)))&(base.B2i32(J^K-K<=j)&(base.B2i32(L^N-N<=j)&(base.B2i32(O^P-P<=j)&base.B2i32(Q^R-R<=j))))
am=int32(*_u8(a,uint32(l4)))
k=int32(65536)<<(uint(l5-8)%32)>>16
T=C-h
l=31
U=T>>(uint(l)%32)
V=w-g
W=V>>(uint(l)%32)
X=f-g
Y=X>>(uint(l)%32)
Z=i-h
aa=Z>>(uint(l)%32)
n=B+(v-l1<<3)
o=n+b
p=o+b
q=p+b
if S==0{goto a
}
if 0-base.B2i32(T^U-U<=k)&(base.B2i32(V^W-W<=k)&(base.B2i32(X^Y-Y<=k)&base.B2i32(Z^aa-aa<=k)))==0{goto a
}
ab=int32(*_u16(a,uint32(q+b)))
ac=int32(*_u16(a,uint32(q)))
ad=int32(*_u16(a,uint32(p)))
ae=int32(*_u16(a,uint32(n)))
r=1
af=ae<<(uint(r)%32)
ag=int32(*_u16(a,uint32(o)))
ah=4
t=ag<<(uint(r)%32)+ah
ai=int32(*_u16(a,uint32(s)))
d=3
an=int32(uint32(ad+(af+(t+ai*d)))>>(uint(d)%32))
*_u16(a,uint32(n))=uint16(an)
u=ad<<(uint(r)%32)
ao=int32(uint32(ac+(u+(ai+t+af)))>>(uint(d)%32))
*_u16(a,uint32(o))=uint16(ao)
aj=ac<<(uint(r)%32)
ap=int32(uint32(ab+(aj+(ae+t+u)))>>(uint(d)%32))
*_u16(a,uint32(p))=uint16(ap)
aq=int32(uint32(u+ag+aj+ab*d+ah)>>(uint(d)%32))
*_u16(a,uint32(q))=uint16(aq)
c:e=e+2
goto b
a:Fn26836(m,S,am,n,o,p,q,l5)
a=m.M
goto c
}
func Fn26980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,k,l,d,n,e,b,c,o,f,g,h,t,i,u int32
var j,v,w,x,p,q int32
if uint32(l4)<=16{goto c
}
q=0
d:return q
c:r= *_i32(a,uint32(l0)+uint32(_consts[155]))
s=int32(*_u8(a,uint32(r)+28))
k=int32(*_u8(a,uint32(s)+uint32(_consts[156])))
l=k-1
d=l&l2
n=0
e=l3&l
b=l4
a:if k<=b{goto b
}
if e&b==0{goto b
}
c=b<<1
o=0
if e&c==o{b=c
goto a
}
if c&d==0{b=c
goto a
}
f=o
e:g=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
h=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
if uint32(g)<uint32(h){goto f
}
i=f
g:if uint32(h)<uint32(g){goto h
}
j=i
i:v= *_i32(a,uint32(l1)+4048)
w= *_i32(a,uint32(v))
x=int32(*_u8(a,uint32(w)+1))
if x==6{goto j
}
p=j
k:q=p&1
goto d
l:f=base.B2i32(d&l4==n)|base.B2i32(e&l4==n)
goto e
b:goto l
f:t=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
i=t^1|f
goto g
h:u=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
j=u&i
goto i
j:p=(base.B2i32(b&d==0)|base.B2i32(h!=g))&j
goto k
}
func Fn27100(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,i,f,g,c,j,k,h,l,b,n,d,o,p,q,r int32
var s,t int64
_=q
e=0
if e<l2{goto a
}
i=e
b:f=i
g=20
c=e
c:if f!=0{goto d
}
return
a:i=l2
goto b
d:j= *_i32(a,uint32(l0)+uint32(_consts[161]))
k= *_i32(a,uint32(l0)+uint32(_consts[162]))
h=k+c
l= *_i32(a,uint32(h))
base.MemoryCopy(m,l,l0,int32(11232))
b= *_i32(a,uint32(h))
*_i32(a,uint32(b)+uint32(_consts[163]))=0
s= *_i64(a,uint32(b)+uint32(_consts[164]))
*_i64(a,uint32(b)+uint32(_consts[165]))=s
n= *_i32(a,uint32(b)+uint32(_consts[166]))
*_i32(a,uint32(b)+uint32(_consts[167]))=n
d=j+g
if c!=0{goto e
}
f:t= *_i64(a,uint32(b)+uint32(_consts[168]))
*_i64(a,uint32(b)+uint32(_consts[169]))=t
p= *(*int32)(unsafe.Add(a,_consts[170]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,d-20)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
*_i32(a,uint32(d))=l0
*_i32(a,uint32(d-4))=h
*_i32(a,uint32(d-8))=l1
f=f-1
g=g+28
c=c+384
goto c
e:o= *_i32(a,uint32(b)+uint32(_consts[171]))
*_i32(a,uint32(b)+uint32(_consts[172]))=o
goto f
g:return
}
func Fn27161(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,s,b,f,t,g,c,u,h,i,v,w,x int32
var j,k,l,y,d,e,z,n,A,B,C int32
o=int32(*_u8(a,uint32(l0)+447))
if o!=0{}else{p=int32(*_u8(a,uint32(l0)+444))
if p!=0{}else{q= *_i32(a,uint32(l2)+4048)
r= *_i32(a,uint32(q))
s=int32(*_u8(a,uint32(r)+132))
b= *_i32(a,uint32(l2))
f= *_i32(a,uint32(l0)+uint32(_consts[155]))
t= *_i32(a,uint32(f)+32)
g=t-1
c= *_i32(a,uint32(l2)+4)
if b&g|g&c==0{*_i32(a,uint32(l2)+uint32(_consts[173]))=0
}else{}
u=int32(*_u8(a,uint32(f)+28))
if u==15{h=int32(uint32(c)>>4)&1|int32(uint32(b)>>3)&2
}else{h=0
}
i=l2+h
v=int32(*_u8(a,uint32(i)+uint32(_consts[173])))
if v!=0{}else{if s!=0{}else{w= *_i32(a,uint32(l0)+504)
x= *_i32(a,uint32(l0)+512)
j=1073741808
k=2
l= *_i32(a,uint32(w+x*(b&j)<<(uint(k)%32)+c&j<<(uint(k)%32)))
y= *_i32(a,uint32(l0)+uint32(_consts[174]))
d=y
e=0
for{if 0<d{z=Fn27066(m,l1)
a=m.M
n=d-1
d=n
e=int32(int64(z<<(uint(n)%32))|int64(e))
continue
}
break
break
}
A=int32(*_u16(a,uint32(l)+155))
B=e<<11&30720|A&34815
*_u16(a,uint32(l)+155)=uint16(B)
C=1
*_u8(a,uint32(i)+uint32(_consts[173]))=uint8(C)
}
}
}
}
return
}
func Fn27425(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var al,f,g,b,h,c,j,k,l,i,n,am,d,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,an,C,D,E,F int32
var G,H,ao,I,J,ap,K,L,aq,ar,as,at,au,e,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,av,ab,ac,ad int32
var ae,af,ag,aw,ah,ai,ax,aj,ak,ay,az,aA,aB,aC int32
al=m.G0
f=al-256
m.G0=f
g=0
b=f+128
for{if g==16{break
}
e=l0+g
N=int32(*_u16(a,uint32(e+l1*12)))
O=int32(*_u16(a,uint32(e+l1*14)))
P=N-O
Q=int32(*_u16(a,uint32(e+l1<<3)))
R=int32(*_u16(a,uint32(e+l1*10)))
S=Q-R
T=P+S
U=int32(*_u16(a,uint32(e+l1<<2)))
V=int32(*_u16(a,uint32(e+l1*6)))
W=U-V
X=int32(*_u16(a,uint32(e)))
Y=int32(*_u16(a,uint32(e+l1<<1)))
Z=X-Y
aa=W+Z
av=T+aa
*_u16(a,uint32(b)+14)=uint16(av)
ab=N+O
ac=Q+R
ad=ab+ac
ae=U+V
af=Y+X
ag=ae+af
aw=ad+ag
*_u16(a,uint32(b))=uint16(aw)
ah=S-P
ai=Z-W
ax=ah+ai
*_u16(a,uint32(b)+8)=uint16(ax)
aj=ac-ab
ak=af-ae
ay=aj+ak
*_u16(a,uint32(b)+6)=uint16(ay)
az=aa-T
*_u16(a,uint32(b)+12)=uint16(az)
aA=ag-ad
*_u16(a,uint32(b)+4)=uint16(aA)
aB=ai-ah
*_u16(a,uint32(b)+10)=uint16(aB)
aC=ak-aj
*_u16(a,uint32(b)+2)=uint16(aC)
g=g+2
b=b+16
continue
break
}
h=0
c=f
for{if h==16{break
}
d=f+128+h
o=int32(*_u16(a,uint32(d+96)))
p=int32(*_u16(a,uint32(d+112)))
q=o-p
r=int32(*_u16(a,uint32(d+64)))
s=int32(*_u16(a,uint32(d+80)))
t=r-s
u=q+t
v=int32(*_u16(a,uint32(d+32)))
w=int32(*_u16(a,uint32(d+48)))
x=v-w
y=int32(*_u16(a,uint32(d)))
z=int32(*_u16(a,uint32(d+16)))
A=y-z
B=x+A
an=u+B
*_u16(a,uint32(c)+14)=uint16(an)
C=o+p
D=r+s
E=C+D
F=v+w
G=z+y
H=F+G
ao=E+H
*_u16(a,uint32(c))=uint16(ao)
I=t-q
J=A-x
ap=I+J
*_u16(a,uint32(c)+8)=uint16(ap)
K=D-C
L=G-F
aq=K+L
*_u16(a,uint32(c)+6)=uint16(aq)
ar=B-u
*_u16(a,uint32(c)+12)=uint16(ar)
as=H-E
*_u16(a,uint32(c)+4)=uint16(as)
at=J-I
*_u16(a,uint32(c)+10)=uint16(at)
au=L-K
*_u16(a,uint32(c)+2)=uint16(au)
h=h+2
c=c+16
continue
break
}
j=f
k=0
l=l2
for{if k==8{break
}
i=0
n=j
for{if i==32{break
}
am=int32(*_i16(a,uint32(n)))
*_i32(a,uint32(l+i))=am
i=i+4
n=n+16
continue
break
}
j=j+2
k=k+1
l=l+32
continue
break
}
m.G0=f+256
return
}
func Fn27589(m*base.Module,l0 int32,l1 int32){a:=m.M
var ar,as,x,y,z,A,e,B,aJ,aK,f,aL,d,b,at,c int32
var au,C,D,E,F,g,G,aM,aN,h,aO,av,aw,H,I,J int32
var K,i,L,aP,aQ,j,aR,ax,ay,N,O,P,Q,k,R,aS int32
var aT,l,aU,az,aA,S,T,U,V,n,W,aV,aW,o,aX,aB int32
var aC,X,Y,Z,aa,p,ab,aY,aZ,q,a0,aD,aE,ac,ad,ae int32
var af,r,ag,a1,a2,s,a3,aF,aG,ah,ai,aj,ak,t,al,a4 int32
var a5,u,a6,aH,aI,am,an,ao,ap,v,aq,a7,a8,w,a9 int32
ar=0
as=10
x=l0
y=l1
z=ar
for{if 1==z{break
}
A=5
e=x
B=y
for{if A!=0{aJ=int32(*_u16(a,uint32(B)))
aK=int32(*_u16(a,uint32(e)))
f=2
aL=int32(uint32(aJ+(aK*3+f))>>(uint(f)%32))
*_u16(a,uint32(e))=uint16(aL)
A=A-1
e=e+f
B=B+f
continue
}
break
break
}
x=x+as
y=y+as
z=z+1
continue
break
}
d=ar
for{if d==276{break
}
b=l0+d
at=10
c=l1+d
au=24
C=b+at
D=c+at
E=0
for{if 1==E{break
}
F=12
g=C
G=D
for{if F!=0{aM=int32(*_u16(a,uint32(G)))
aN=int32(*_u16(a,uint32(g)))
h=2
aO=int32(uint32(aM+(aN*3+h))>>(uint(h)%32))
*_u16(a,uint32(g))=uint16(aO)
F=F-1
g=g+h
G=G+h
continue
}
break
break
}
C=C+au
D=D+au
E=E+1
continue
break
}
av=34
aw=10
H=b+av
I=c+av
J=0
for{if 2==J{break
}
K=5
i=H
L=I
for{if K!=0{aP=int32(*_u16(a,uint32(L)))
aQ=int32(*_u16(a,uint32(i)))
j=2
aR=int32(uint32(aP+(aQ*3+j))>>(uint(j)%32))
*_u16(a,uint32(i))=uint16(aR)
K=K-1
i=i+j
L=L+j
continue
}
break
break
}
H=H+aw
I=I+aw
J=J+1
continue
break
}
ax=54
ay=10
N=b+ax
O=c+ax
P=0
for{if 1==P{break
}
Q=5
k=N
R=O
for{if Q!=0{aS=int32(*_u16(a,uint32(R)))
aT=int32(*_u16(a,uint32(k)))
l=2
aU=int32(uint32(aS+(aT*3+l))>>(uint(l)%32))
*_u16(a,uint32(k))=uint16(aU)
Q=Q-1
k=k+l
R=R+l
continue
}
break
break
}
N=N+ay
O=O+ay
P=P+1
continue
break
}
az= -64
aA=6
S=b-az
T=c-az
U=0
for{if 1==U{break
}
V=3
n=S
W=T
for{if V!=0{aV=int32(*_u16(a,uint32(W)))
aW=int32(*_u16(a,uint32(n)))
o=2
aX=int32(uint32(aV+(aW*3+o))>>(uint(o)%32))
*_u16(a,uint32(n))=uint16(aX)
V=V-1
n=n+o
W=W+o
continue
}
break
break
}
S=S+aA
T=T+aA
U=U+1
continue
break
}
aB=70
aC=6
X=b+aB
Y=c+aB
Z=0
for{if 1==Z{break
}
aa=3
p=X
ab=Y
for{if aa!=0{aY=int32(*_u16(a,uint32(ab)))
aZ=int32(*_u16(a,uint32(p)))
q=2
a0=int32(uint32(aY+(aZ*3+q))>>(uint(q)%32))
*_u16(a,uint32(p))=uint16(a0)
aa=aa-1
p=p+q
ab=ab+q
continue
}
break
break
}
X=X+aC
Y=Y+aC
Z=Z+1
continue
break
}
aD=76
aE=6
ac=b+aD
ad=c+aD
ae=0
for{if 1==ae{break
}
af=3
r=ac
ag=ad
for{if af!=0{a1=int32(*_u16(a,uint32(ag)))
a2=int32(*_u16(a,uint32(r)))
s=2
a3=int32(uint32(a1+(a2*3+s))>>(uint(s)%32))
*_u16(a,uint32(r))=uint16(a3)
af=af-1
r=r+s
ag=ag+s
continue
}
break
break
}
ac=ac+aE
ad=ad+aE
ae=ae+1
continue
break
}
aF=82
aG=6
ah=b+aF
ai=c+aF
aj=0
for{if 1==aj{break
}
ak=3
t=ah
al=ai
for{if ak!=0{a4=int32(*_u16(a,uint32(al)))
a5=int32(*_u16(a,uint32(t)))
u=2
a6=int32(uint32(a4+(a5*3+u))>>(uint(u)%32))
*_u16(a,uint32(t))=uint16(a6)
ak=ak-1
t=t+u
al=al+u
continue
}
break
break
}
ah=ah+aG
ai=ai+aG
aj=aj+1
continue
break
}
aH=88
aI=6
am=b+aH
an=c+aH
ao=0
for{if 10==ao{break
}
ap=3
v=am
aq=an
for{if ap!=0{a7=int32(*_u16(a,uint32(aq)))
a8=int32(*_u16(a,uint32(v)))
w=2
a9=int32(uint32(a7+(a8*3+w))>>(uint(w)%32))
*_u16(a,uint32(v))=uint16(a9)
ap=ap-1
v=v+w
aq=aq+w
continue
}
break
break
}
am=am+aI
an=an+aI
ao=ao+1
continue
break
}
d=d+138
continue
break
}
return
}
func Fn28452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{c:=m.M
var l,a,d,e,f,g,h,i,j,k,b,n,q,r,s,o int32
var p int32
l=0
a=1
d=l0<<(uint(a)%32)
e=l2<<(uint(a)%32)
f=l4<<(uint(a)%32)
g=l
h=l6
i=l
for{if base.B2i32(l9==i)==0{j=h
k=g
b=0
for{if base.B2i32(b==l8<<(uint(a)%32))==0{n=int32(*(*uint8)(unsafe.Add(c,uint32(j))))
q=int32(*(*uint16)(unsafe.Add(c,uint32(e+b))))
r=int32(*(*uint16)(unsafe.Add(c,uint32(f+b))))
s=int32(*(*uint16)(unsafe.Add(c,uint32(d+b))))
o=int32(uint32(n*q+r*(64-n)+32)>>6)&65535-s
p=o>>31
j=j+1
k=o^p-p+k
b=b+2
continue
}
break
break
}
d=d+l1<<(uint(a)%32)
e=e+l3<<(uint(a)%32)
f=f+l5<<(uint(a)%32)
g=k
h=h+l7
i=i+1
continue
}
break
break
}
return g
}
func Fn29131(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,d,b,q,r,s,l,n,t,e,f,g,u,o,p int32
var h,v,w,x,y,i,z,j int32
var A int64
k=0
c=k
d=k
for{if c<l1{b= *_i32(a,uint32(l0+d<<2))
q= *_i32(a,uint32(l0)+uint32(_consts[175]))
if q==0{}else{r= *_i32(a,uint32(b)+uint32(_consts[176]))
s=int32(*_u8(a,uint32(r)+77))
if s!=0{l=1
}else{l=3
}
n= *_i32(a,uint32(b)+uint32(_consts[177]))
t= *_i32(a,uint32(b)+uint32(_consts[178]))
*_i32(a,uint32(n)+20)=t
e=l
f=n+8
g=b+589684
for{if e==0{break
}
u= *_i32(a,uint32(g))
*_i32(a,uint32(f))=u
o=4
e=e-1
f=f+o
g=g+o
continue
break
}
}
p= *_i32(a,uint32(b)+uint32(_consts[179]))
h=0
v= *_i32(a,uint32(b)+uint32(_consts[176]))
w=int32(*_u8(a,uint32(v)+68))
if w==h{i=h
}else{x=int32(*_u8(a,uint32(b)+uint32(_consts[180])))
if x!=0{i=h
}else{y= *_i32(a,uint32(b)+uint32(_consts[181]))
i=base.B2i32(y==0)
}
}
if i!=0{z= *_i32(a,uint32(b)+uint32(_consts[182]))
j=392
A= *_i64(a,uint32(b)+uint32(_consts[183]))
*_i64(a,uint32(z+c*j+p*j-j))=A
}else{}
c=p+c
d=d+1
continue
}
break
break
}
return
}
func Fn29309(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,g,h,s,i,j,k,l,c,n,t,u int32
var C,d,v,w,o,D,E,b,F,G,x,e,p float32
var H,I,y,z,A,f,J,K float64
var B,L int64
q=1
if l2<=q{goto d
}
r=l2
e:C= *_f32(a,uint32(l0))
g=l0+4
h=r-1
d=C
f:if h!=0{goto g
}
s=0
if s<l2{goto h
}
i=s
i:j=l0
k=l1
l=i
o=float32(0)
j:if l==0{goto k
}
E= *_f32(a,uint32(j))
b=base.F32_sub(E,d)
t=int32(uint32(base.I32_reinterpret_f32(b))>>20)&2047
if uint32(t)<1067{goto b
}
if base.F32_eq(b,math.Float32frombits(uint32(0xff800000)))!=0{x=float32(0)
goto c
}
if 2040<=uint32(t){goto l
}
if base.F32_gt(b,float32(88.72283))!=0{goto m
}
if base.F32_lt(b,float32(-103.97208))==0{goto b
}
G=Fn37874(m,float32(2.524355e-29))
a=m.M
e=G
a:if base.F32_gt(b,float32(-10))!=0{goto n
}
p=float32(4.539993e-05)
o: *_f32(a,uint32(k))=p
u=4
j=j+u
k=k+u
l=l-1
o=base.F32_add(o,p)
goto j
d:r=q
goto e
p:return
g:v= *_f32(a,uint32(g))
if base.F32_lt(v,d)!=0{goto q
}
w=v
r:g=g+4
h=h-1
d=w
goto f
q:w=d
goto r
h:i=l2
goto i
k:c=l1
n=i
s:if n==0{goto p
}
D= *_f32(a,uint32(c))
*_f32(a,uint32(c))=base.F32_div(D,o)
c=c+4
n=n-1
goto s
c:e=x
goto a
b:H= *(*float64)(unsafe.Add(a,_consts[184]))
I= *(*float64)(unsafe.Add(a,_consts[185]))
y=base.F64_mul(I,base.F64_promote_f32(b))
z= *(*float64)(unsafe.Add(a,_consts[186]))
A=base.F64_add(y,z)
f=base.F64_sub(y,base.F64_sub(A,z))
J= *(*float64)(unsafe.Add(a,_consts[187]))
K= *(*float64)(unsafe.Add(a,_consts[188]))
B=base.I64_reinterpret_f64(A)
L= *_i64(a,uint32(base.I32_wrap_i64(B)&31<<3)+uint32(_consts[189]))
x=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(H,f),J),base.F64_mul(f,f)),base.F64_add(base.F64_mul(K,f),float64(1))),base.F64_reinterpret_i64(B<<47+L)))
goto c
l:e=base.F32_add(b,b)
goto a
m:F=Fn37874(m,float32(1.5845633e+29))
a=m.M
e=F
goto a
n:p=e
goto o
}
func Fn29330(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var h,c,i,j,k,s,l,n,a,d,f,g,t,u,o,p int32
var e,v,q,r int32
_=v
h=0
if l1<=h{}else{c=h
for{if l2*l3<=c{break
}
i=1
j=l4+c<<(uint(i)%32)
k=int32(*(*int16)(unsafe.Add(b,uint32(j))))
s=int32(*(*uint16)(unsafe.Add(b,uint32(l0))))
l=k-s
n=l>>31
a=l^n-n
d=i
f=0
g=l0+2
for{if l1==d{break
}
u=int32(*(*uint16)(unsafe.Add(b,uint32(g))))
o=k-u
p=o>>31
e=o^p-p
v=base.B2i32(uint32(e)<uint32(a))
if uint32(e)<uint32(a){q=e
}else{q=a
}
if uint32(e)<uint32(a){r=d
}else{r=f
}
a=q
d=d+1
f=r
g=g+2
continue
break
}
if a<=int32(4)<<(uint(l5-8)%32){t=int32(*(*uint16)(unsafe.Add(b,uint32(l0+f<<1))))
*(*uint16)(unsafe.Add(b,uint32(j)))=uint16(t)
}else{}
c=l3+c
continue
break
}
}
return
}
func Fn29371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var G,c,d,H,b,e,f,I,J,g,K,h,i,L,N,j int32
var O,k,l,P,Q,n,R,o,p,S,T,q,U,r,s,V int32
var W,t,X,u,v,Y,Z,w,aa,x,y,ab,ac,z,ad,A int32
var B,ae,af,C,ag,D,E,ah,ai,F,aj int32
if uint32(l4)<3{goto a
}
G=int32(*_u8(a,uint32(l4)+uint32(_consts[190])))
c=int32(uint32(G)>>1)
d=Fn29358(m,l4)
a=m.M
if 5<uint32(d){b=255
goto c
}
H=int32(*_u8(a,uint32(d)+uint32(_consts[191])))
b=H
c:switch l5{case 0,1,2,8,9:goto b
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
default:}
a:return
h:A=l3<<1
B=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if B!=0{goto i
}
j:C=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if C!=0{goto k
}
l:D=b<<1
E=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if E!=0{goto m
}
n:F=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if F!=0{goto o
}
p:goto a
g:u=b<<1
v=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if v!=0{goto q
}
r:w=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if w!=0{goto s
}
t:x=l3<<1
y=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if y!=0{goto u
}
v:z=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if z!=0{goto w
}
x:return
f:o=l3<<1
p=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if p!=0{goto y
}
z:q=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if q!=0{goto A
}
B:r=b<<1
s=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if s!=0{goto C
}
D:t=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if t!=0{goto E
}
F:return
e:h=b<<1
i=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if i!=0{goto G
}
H:j=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if j!=0{goto I
}
J:k=l3<<1
l=int32(*_u8(a,uint32(l3)+uint32(_consts[190])))
if l!=0{goto K
}
L:n=int32(*_u8(a,uint32(l3)+uint32(_consts[194])))
if n!=0{goto M
}
N:return
b:e=l3<<1
f=int32(*_u8(a,uint32(l4)+uint32(_consts[190])))
if f!=0{goto O
}
P:g=int32(*_u8(a,uint32(l4)+uint32(_consts[194])))
if g!=0{goto Q
}
R:return
d:if l4!=3{goto a
}
goto b
O:I= *_i32(a,uint32(l0)+uint32(_consts[192]))
J=int32(*_u8(a,uint32(e)+uint32(_consts[193])))
base.MemoryFill(m,I+l2,J,f)
goto P
Q:K=int32(*_u8(a,uint32(e)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,K,g)
goto R
G:L= *_i32(a,uint32(l0)+uint32(_consts[192]))
N=int32(*_u8(a,uint32(h)+uint32(_consts[193])))
base.MemoryFill(m,L+l2,N,i)
goto H
I:O=int32(*_u8(a,uint32(h)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,O,j)
goto J
K:P= *_i32(a,uint32(l0)+uint32(_consts[192]))
Q=int32(*_u8(a,uint32(k)+uint32(_consts[193])))
base.MemoryFill(m,P+l2,Q,l)
goto L
M:R=int32(*_u8(a,uint32(k)+uint32(_consts[195])))
base.MemoryFill(m,l0+(l1+c)&31+4220,R,n)
goto N
y:S= *_i32(a,uint32(l0)+uint32(_consts[192]))
T=int32(*_u8(a,uint32(o)+uint32(_consts[193])))
base.MemoryFill(m,S+l2,T,p)
goto z
A:U=int32(*_u8(a,uint32(o)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,U,q)
goto B
C:V= *_i32(a,uint32(l0)+uint32(_consts[192]))
W=int32(*_u8(a,uint32(r)+uint32(_consts[193])))
base.MemoryFill(m,V+l2,W,s)
goto D
E:X=int32(*_u8(a,uint32(r)+uint32(_consts[195])))
base.MemoryFill(m,l0+(l1+c)&31+4220,X,t)
goto F
q:Y= *_i32(a,uint32(l0)+uint32(_consts[192]))
Z=int32(*_u8(a,uint32(u)+uint32(_consts[193])))
base.MemoryFill(m,Y+l2,Z,v)
goto r
s:aa=int32(*_u8(a,uint32(u)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,aa,w)
goto t
u:ab= *_i32(a,uint32(l0)+uint32(_consts[192]))
ac=int32(*_u8(a,uint32(x)+uint32(_consts[193])))
base.MemoryFill(m,ab+(l2+c),ac,y)
goto v
w:ad=int32(*_u8(a,uint32(x)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,ad,z)
goto x
i:ae= *_i32(a,uint32(l0)+uint32(_consts[192]))
af=int32(*_u8(a,uint32(A)+uint32(_consts[193])))
base.MemoryFill(m,ae+l2,af,B)
goto j
k:ag=int32(*_u8(a,uint32(A)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,ag,C)
goto l
m:ah= *_i32(a,uint32(l0)+uint32(_consts[192]))
ai=int32(*_u8(a,uint32(D)+uint32(_consts[193])))
base.MemoryFill(m,ah+(l2+c),ai,E)
goto n
o:aj=int32(*_u8(a,uint32(D)+uint32(_consts[195])))
base.MemoryFill(m,l0+l1&31+4220,aj,F)
goto p
}
func Fn29376(m*base.Module,l0 int32){a:=m.M
var b,p,q,c,e,r,f,g,s,t,h,i,u,v,d,j int32
var w,k,l,x,y,n,o,z,A int32
*_i64(a,uint32(l0)+uint32(_consts[196]))=0
b=l0+6762
p=int32(*_u8(a,uint32(l0)+4053))
q=int32(*_u8(a,uint32(l0)+4052))
if q!=1{}else{c= *_i32(a,uint32(l0)+4060)
e=int32(*_i8(a,uint32(c)+16))
r=int32(*_u8(a,uint32(c)+155))
f=0
if base.B2i32(r&128==f)&base.B2i32(e<=f)!=0{}else{g=b+e
s=int32(*_u8(a,uint32(g)))
t=s+1
*_u8(a,uint32(g))=uint8(t)
h=int32(*_i8(a,uint32(c)+17))
if h<=0{}else{i=h+b
u=int32(*_u8(a,uint32(i)))
v=u+1
*_u8(a,uint32(i))=uint8(v)
}
}
}
if p&1==0{}else{d= *_i32(a,uint32(l0)+4056)
j=int32(*_i8(a,uint32(d)+16))
w=int32(*_u8(a,uint32(d)+155))
k=0
if base.B2i32(w&128==k)&base.B2i32(j<=k)!=0{}else{l=j+b
x=int32(*_u8(a,uint32(l)))
y=x+1
*_u8(a,uint32(l))=uint8(y)
n=int32(*_i8(a,uint32(d)+17))
if n<=0{}else{o=n+b
z=int32(*_u8(a,uint32(o)))
A=z+1
*_u8(a,uint32(o))=uint8(A)
}
}
}
return
}
func Fn29412(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,G,H,d,n,e,f,g,I,J,K,o,p,h,i,L int32
var q,k,r,s,t,u,v,w,x,N,l,j,b,O,c,y int32
var z,A,B,C,D,E,P int32
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
m.G0=H-32
if l0==0{goto b
}
d=int32(*_u8(a,uint32(l0)))
if d==0{goto f
}
e=int32(*_u8(a,uint32(l0)+1))
if e==255{goto b
}
if e==3{goto g
}
if e&252==4{goto h
}
l=e
i:j=255
if l==j{c=j
goto d
}
switch d{case 0:b=d
goto a
case 1,2,4,5,7,8:c=j
goto d
case 3:goto j
case 6:goto k
case 9:goto l
default:}
switch d-12{case 0:goto m
default:c=j
case 3:goto n
}
d:if c==255{goto b
}
y= *_i32(a,uint32(l1))
z=int32(*_u8(a,uint32(c)+uint32(_consts[197])))
if y<z{goto o
}
A=z
p: *_i32(a,uint32(l1))=A
B= *_i32(a,uint32(l2))
C=int32(*_u8(a,uint32(c)+uint32(_consts[198])))
if B<C{goto q
}
D=C
r:E=D
s: *_i32(a,uint32(l2))=E
b:P=m.G0
m.G0=P+32
return
e:base.Wasm_trap_unreachable()
for{}
f:n=0
*_i32(a,uint32(l1))=n
E=n
goto s
g:f=0
t:if f==16{goto b
}
g= *_i32(a,uint32(f+(l0+4)))
I=m.G0
J=m.G4
if I-J<65536{goto u
}
K=m.G0
m.G0=K-32
if g==0{goto c
}
o=int32(*_u8(a,uint32(g)))
if o==0{goto v
}
h=int32(*_u8(a,uint32(g)+1))
if h==255{goto c
}
if h==3{goto w
}
if h&252==4{goto x
}
q=h
y:k=Fn29409(m,o,q)
a=m.M
if k==255{goto c
}
r= *_i32(a,uint32(l1))
s=int32(*_u8(a,uint32(k)+uint32(_consts[197])))
if r<s{goto z
}
t=s
A: *_i32(a,uint32(l1))=t
u= *_i32(a,uint32(l2))
v=int32(*_u8(a,uint32(k)+uint32(_consts[198])))
if u<v{goto B
}
w=v
C:x=w
D: *_i32(a,uint32(l2))=x
c:N=m.G0
m.G0=N+32
f=f+4
goto t
u:base.Wasm_trap_unreachable()
for{}
v:p=0
*_i32(a,uint32(l1))=p
x=p
goto D
w:i=0
E:if i==16{goto c
}
L= *_i32(a,uint32(i+(g+4)))
Fn29412(m,L,l1,l2)
a=m.M
i=i+4
goto E
x:q=3
goto y
z:t=r
goto A
B:w=u
goto C
h:l=3
goto i
a:O=int32(*_u8(a,uint32(l*6+b)+uint32(_consts[199])))
c=O
goto d
n:b=5
goto a
m:b=4
goto a
l:b=3
goto a
k:b=2
goto a
j:b=1
goto a
o:A=y
goto p
q:D=B
goto r
}
func Fn29493(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32)int32{a:=m.M
var h,F,ax,ay,az,aA,aB,aC,aD,aE,G,aF,aG,H,aH,I int32
var aI,aJ,J,i,K,L,N,aK,b,aL,O,P,aM,Q,R,S int32
var t,T,aN,aO,aP,u,j,aQ,aR,v,c,k,U,V,aS,d int32
var aT,W,X,aU,Y,Z,aa,w,ab,aV,aW,aX,x,l,aY,aZ int32
var y,e,ac,n,a0,ad,ae,a1,f,a2,af,ag,a3,ah,ai,aj int32
var z,ak,a4,a5,a6,A,o,a7,a8,B,g int32
var a9,al,ba,am,bb,an,p,q,r,ao,s,ap,aq,ar,bc,as float64
var at,C,bd,be,au,D,bf,bg,av,aw,E,bh,bi int64
if l1!=0{goto n
}
n=int32(*_u8(a,uint32(l0)+uint32(_consts[205])))
a0= *_i32(a,uint32(l0)+uint32(_consts[206]))
if n!=0{goto o
}
ad=1000000
p:if n!=0{goto q
}
ae=2000000
r:a1= *_i32(a,uint32(l0)+uint32(_consts[207]))
if a1!=0{goto s
}
f=ae
t:a2= *_i32(a,uint32(l0)+uint32(_consts[176]))
af= *_i32(a,uint32(a2)+72)
bc=Fn29485(m,l3,af)
a=m.M
ag= *_i32(a,uint32(l0)+uint32(_consts[208]))
if n==0{goto d
}
if a0==0{goto d
}
if ag!=1{goto d
}
aw= *_i64(a,uint32(l0)+uint32(_consts[218]))
if aw== -1{g=f
goto a
}
a3= *_i32(a,uint32(l0)+uint32(_consts[201]))
as=base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_sqrt(base.F64_convert_i64_u(aw)))<<9),base.F64_convert_i32_s(a3))
ah= *_i32(a,uint32(l0)+uint32(_consts[219]))
if ah!=0{goto u
}
ai=base.I32_trunc_sat_f64_s(base.F64_div(float64(300000),as))
v:aj=base.I32_trunc_sat_f64_s(base.F64_mul(as,base.F64_convert_i32_s(ai)))
if aj<=20000{goto w
}
z=aj
x:if 170000<=z{goto y
}
ak=z
z:g=ak
a:return base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(l2,base.F64_convert_i32_u(g)),bc))
n:h= *_i32(a,uint32(l0)+uint32(_consts[200]))
F= *_i32(a,uint32(h)+24)
ax= *_i32(a,uint32(l0)+uint32(_consts[201]))
ay= *_i32(a,uint32(l0)+uint32(_consts[202]))
if ay==0{goto A
}
aB= *_i32(a,uint32(l0)+uint32(_consts[203]))
aC= *_i32(a,uint32(l0)+uint32(_consts[204]))
aD= *_i32(a,uint32(h))
aE=base.I32_div_s(aB*(aC*aD),int32(100))
G=aE+F
B:a9= *_f64(a,uint32(h)+72)
aF= *_i32(a,uint32(l0)+uint32(_consts[200]))
aG=int32(*_u8(a,uint32(l0)+uint32(_consts[205])))
H=Fn29499(m,l0,aG,l3,a9)
a=m.M
aH= *_i32(a,uint32(aF)+8)
I=aH*l3
aI=base.I32_div_s(I,int32(100))
if aI<0-H{goto C
}
J=H
D:al=base.F64_div(base.F64_convert_i32_s(G>>1),base.F64_convert_i32_s(ax<<4))
i=int32(*_u8(a,uint32(l0)+uint32(_consts[205])))
K= *_i32(a,uint32(l0)+uint32(_consts[206]))
if i!=0{goto E
}
L=1000000
F:if i!=0{goto G
}
N=2000000
H:aK= *_i32(a,uint32(l0)+uint32(_consts[207]))
if aK!=0{goto I
}
b=N
J:aL= *_i32(a,uint32(l0)+uint32(_consts[176]))
O= *_i32(a,uint32(aL)+72)
ba=Fn29485(m,l3,O)
a=m.M
P= *_i32(a,uint32(l0)+uint32(_consts[208]))
if i==0{goto e
}
if K==0{goto e
}
if P!=1{goto e
}
at= *_i64(a,uint32(l0)+uint32(_consts[218]))
if at== -1{c=b
goto b
}
aM= *_i32(a,uint32(l0)+uint32(_consts[201]))
am=base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_sqrt(base.F64_convert_i64_u(at)))<<9),base.F64_convert_i32_s(aM))
Q= *_i32(a,uint32(l0)+uint32(_consts[219]))
if Q!=0{goto K
}
R=base.I32_trunc_sat_f64_s(base.F64_div(float64(300000),am))
L:S=base.I32_trunc_sat_f64_s(base.F64_mul(am,base.F64_convert_i32_s(R)))
if S<=20000{goto M
}
t=S
N:if 170000<=t{goto O
}
T=t
P:c=T
b:k=int32(*_u8(a,uint32(l0)+uint32(_consts[205])))
if k!=0{goto Q
}
U=1000000
R:if k!=0{goto S
}
V=2000000
T:aS= *_i32(a,uint32(l0)+uint32(_consts[207]))
if aS!=0{goto U
}
d=V
V:aT= *_i32(a,uint32(l0)+uint32(_consts[176]))
W= *_i32(a,uint32(aT)+72)
bb=Fn29485(m,J+l3,W)
a=m.M
X= *_i32(a,uint32(l0)+uint32(_consts[208]))
if k==0{goto f
}
if K==0{goto f
}
if X!=1{goto f
}
au= *_i64(a,uint32(l0)+uint32(_consts[218]))
if au== -1{e=d
goto c
}
aU= *_i32(a,uint32(l0)+uint32(_consts[201]))
an=base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_sqrt(base.F64_convert_i64_u(au)))<<9),base.F64_convert_i32_s(aU))
Y= *_i32(a,uint32(l0)+uint32(_consts[219]))
if Y!=0{goto W
}
Z=base.I32_trunc_sat_f64_s(base.F64_div(float64(300000),an))
X:aa=base.I32_trunc_sat_f64_s(base.F64_mul(an,base.F64_convert_i32_s(Z)))
if aa<=20000{goto Y
}
w=aa
Z:if 170000<=w{goto aa
}
ab=w
ab:e=ab
c:p=base.F64_add(base.F64_mul(base.F64_sub(float64(1),al),base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(l2,base.F64_convert_i32_u(c)),ba)))),base.F64_mul(al,base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(l2,base.F64_convert_i32_u(e)),bb)))))
av=base.I64_reinterpret_f64(p)
ac=base.I32_wrap_i64(int64(uint64(av)>>52))&2047
if uint32(ac)<=1074{goto ac
}
aq=p
ad:ar=aq
ae:return base.I32_trunc_sat_f64_s(ar)
A:az= *_i32(a,uint32(h)+32)
aA= *_i32(a,uint32(h)+28)
G=az+(aA+F)
goto B
C:aJ=base.I32_div_s(0-I,int32(100))
J=aJ
goto D
E:L=750000
goto F
G:N=1500000
goto H
I:b=L
goto J
e:if i!=0{c=b
goto b
}
if P!=1{c=b
goto b
}
if O!=8{c=b
goto b
}
aN= *_i32(a,uint32(l0)+uint32(_consts[209]))
if aN==0{c=b
goto b
}
aO= *_i32(a,uint32(l0)+uint32(_consts[210]))
if aO==0{c=b
goto b
}
aP= *_i32(a,uint32(l0)+uint32(_consts[211]))
if aP!=0{c=b
goto b
}
u= *_i32(a,uint32(l0)+uint32(_consts[212]))
if 70<u{c=b
goto b
}
j= *_i32(a,uint32(l0)+uint32(_consts[213]))
if j!=0{goto af
}
ag:C= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(C)<=1000{goto ah
}
ai:c=b<<3
goto b
K:R=Q
goto L
M:t=20000
goto N
O:T=170000
goto P
aj:v= *_i32(a,uint32(l0)+uint32(_consts[216]))
if j<=v<<2{goto g
}
bd= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(bd)<501{goto g
}
c=b<<3
goto b
af:aQ= *_i32(a,uint32(l0)+uint32(_consts[214]))
aR= *_i32(a,uint32(l0)+uint32(_consts[215]))
if aR<=aQ{goto aj
}
goto ag
h:c=b<<(uint(base.B2i32(400<uint64(C)))%32)
goto b
ak:if 9<u{goto h
}
c=b<<2
goto b
ah:if uint64(C)<501{goto h
}
if u!=0{goto ak
}
goto ai
g:if j<=v<<1{goto al
}
be= *_i64(a,uint32(l0)+uint32(_consts[217]))
if!(uint64(be)<201){c=b<<2
goto b
}
al:c=b<<(uint(base.B2i32(v<j))%32)
goto b
Q:U=750000
goto R
S:V=1500000
goto T
U:d=U
goto V
f:if k!=0{e=d
goto c
}
if X!=1{e=d
goto c
}
if W!=8{e=d
goto c
}
aV= *_i32(a,uint32(l0)+uint32(_consts[209]))
if aV==0{e=d
goto c
}
aW= *_i32(a,uint32(l0)+uint32(_consts[210]))
if aW==0{e=d
goto c
}
aX= *_i32(a,uint32(l0)+uint32(_consts[211]))
if aX!=0{e=d
goto c
}
x= *_i32(a,uint32(l0)+uint32(_consts[212]))
if 70<x{e=d
goto c
}
l= *_i32(a,uint32(l0)+uint32(_consts[213]))
if l!=0{goto am
}
an:D= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(D)<=1000{goto ao
}
ap:e=d<<3
goto c
W:Z=Y
goto X
Y:w=20000
goto Z
aa:ab=170000
goto ab
aq:y= *_i32(a,uint32(l0)+uint32(_consts[216]))
if l<=y<<2{goto i
}
bf= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(bf)<501{goto i
}
e=d<<3
goto c
am:aY= *_i32(a,uint32(l0)+uint32(_consts[214]))
aZ= *_i32(a,uint32(l0)+uint32(_consts[215]))
if aZ<=aY{goto aq
}
goto an
j:e=d<<(uint(base.B2i32(400<uint64(D)))%32)
goto c
ar:if 9<x{goto j
}
e=d<<2
goto c
ao:if uint64(D)<501{goto j
}
if x!=0{goto ar
}
goto ap
i:if l<=y<<1{goto as
}
bg= *_i64(a,uint32(l0)+uint32(_consts[217]))
if!(uint64(bg)<201){e=d<<2
goto c
}
as:e=d<<(uint(base.B2i32(y<l))%32)
goto c
ac:if uint32(ac)<=1021{goto at
}
q=base.F64_abs(p)
r=base.F64_sub(base.F64_add(base.F64_add(q,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),q)
if base.F64_gt(r,float64(0.5))!=0{goto au
}
ao=base.F64_add(q,r)
if base.F64_le(r,float64(-0.5))==0{s=ao
goto k
}
s=base.F64_add(ao,float64(1))
k:if av<0{goto av
}
ap=s
aw:aq=ap
goto ad
at:ar=base.F64_mul(p,float64(0))
goto ae
au:s=base.F64_add(base.F64_add(q,r),float64(-1))
goto k
av:ap=base.F64_neg(s)
goto aw
o:ad=750000
goto p
q:ae=1500000
goto r
s:f=ad
goto t
d:if n!=0{g=f
goto a
}
if ag!=1{g=f
goto a
}
if af!=8{g=f
goto a
}
a4= *_i32(a,uint32(l0)+uint32(_consts[209]))
if a4==0{g=f
goto a
}
a5= *_i32(a,uint32(l0)+uint32(_consts[210]))
if a5==0{g=f
goto a
}
a6= *_i32(a,uint32(l0)+uint32(_consts[211]))
if a6!=0{g=f
goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[212]))
if 70<A{g=f
goto a
}
o= *_i32(a,uint32(l0)+uint32(_consts[213]))
if o!=0{goto ax
}
ay:E= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(E)<=1000{goto az
}
aA:g=f<<3
goto a
u:ai=ah
goto v
w:z=20000
goto x
y:ak=170000
goto z
aB:B= *_i32(a,uint32(l0)+uint32(_consts[216]))
if o<=B<<2{goto l
}
bh= *_i64(a,uint32(l0)+uint32(_consts[217]))
if uint64(bh)<501{goto l
}
g=f<<3
goto a
ax:a7= *_i32(a,uint32(l0)+uint32(_consts[214]))
a8= *_i32(a,uint32(l0)+uint32(_consts[215]))
if a8<=a7{goto aB
}
goto ay
m:g=f<<(uint(base.B2i32(400<uint64(E)))%32)
goto a
aC:if 9<A{goto m
}
g=f<<2
goto a
az:if uint64(E)<501{goto m
}
if A!=0{goto aC
}
goto aA
l:if o<=B<<1{goto aD
}
bi= *_i64(a,uint32(l0)+uint32(_consts[217]))
if!(uint64(bi)<201){g=f<<2
goto a
}
aD:g=f<<(uint(base.B2i32(B<o))%32)
goto a
}
func Fn29614(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bV,bW,aI,c,b,bX,bY,bZ,b0,h,b1,b2,i,aJ,aK,aL int32
var aM,aN,j,G,H,aO,aP,aQ,aR,aS,aT,aU,aV,f,I,aW int32
var aX,aY,b3,s,J,K,t,aZ,L,N,O,P,u,Q,R,b4 int32
var b5,a0,b6,b7,k,b8,b9,l,a1,a2,a3,a4,a5,n,S,T int32
var a6,a7,a8,a9,ba,bb,bc,bd,g,U,be,bf,bg,ca,v,V int32
var W,w,bh,X,Y,Z,aa,x,ab,ac,cb,cc,bi,cd,ad,bj int32
var ce,cf,cg,o,ae,y,bk,bl,bm,bn,p,af,ag,bo,bp,bq int32
var br,bs,bt,bu,d,bv,bw,ch,z,ah,ai,A,bx,aj,ak,al int32
var am,B,an,ao,ci,cj,ck,by,cl,cm,cn,q,ap,C,bz,bA int32
var bB,bC,r,aq,ar,bD,bE,bF,bG,bH,bI,bJ,e,bK,bL,co int32
var D,as,at,E,bM,au,av,aw,ax,F,ay,az,cp,cq,cr,bN int32
var aA,aB,bO,aC,aD,bP,bQ,cs,bR,ct,aE,aF,bS,aG,aH,bT int64
var bU int64
bV= *_i32(a,uint32(l0)+uint32(_consts[220]))
bW= *_i32(a,uint32(bV))
aI=int32(*_u8(a,uint32(bW)))
c=int32(*_u8(a,uint32(aI)+uint32(_consts[221])))
b=int32(*_u8(a,uint32(aI)+uint32(_consts[222])))
bX= *_i32(a,uint32(l0)+uint32(_consts[223]))
bY=int32(*_u8(a,uint32(bX)+140))
if bY&8!=0{bZ= *_i32(a,uint32(l0)+uint32(_consts[224]))
b0= *_i32(a,uint32(l0)+252)
h=1
b1= *_i32(a,uint32(l0)+268)
b2=m.G0
i=b2-33808
m.G0=i
aJ=b<<(uint(h)%32)
aK= -2
if b<=aK{aL=aK
}else{aL=b
}
aM= -2
if c<=aM{aN=aM
}else{aN=c
}
j= -1
G=i
for{if j==aN+1{break
}
aS=0
aT=j+1
if aT!=0{aU=j
}else{aU=aS
}
if c==j{aV=c-h
}else{aV=aU
}
f=aS
I=G
for{if f==aL+2{break
}
if f!=0{aW=f-1
}else{aW=0
}
if f==b+h{aX=b-h
}else{aX=aW
}
aY=1
b3=int32(*_u16(a,uint32(b0<<(uint(h)%32)+aV*b1<<1+aX<<(uint(aY)%32))))
*_u16(a,uint32(I))=uint16(b3)
f=f+aY
I=I+2
continue
break
}
j=aT
G=G+(aJ+4)
continue
break
}
H=0
if H<c{aO=c
}else{aO=H
}
aP=0
if aP<b{aQ=b
}else{aQ=aP
}
aR=b<<1+4
s=H
J=i
aA=0
for{if s!=aO{K=J
t=0
aB=aA
for{if t==aQ{break
}
aZ=0
L=aZ
N=25358080
O=aZ
P=K
for{if L!=3{u=0
Q=N
R=O
for{if u==6{break
}
b4= *_i32(a,uint32(Q))
b5=int32(*_u16(a,uint32(u+P)))
u=u+2
Q=Q+4
R=b4*b5+R
continue
break
}
L=L+1
N=N+12
O=R
P=aR+P
continue
}
break
break
}
a0=1
b6=int32(*_u16(a,uint32(aJ+i+6+s*(b+2)<<1+t<<(uint(a0)%32))))
bO=base.I64_extend_i32_s(b6-O>>4)
K=K+2
t=t+a0
aB=aB+bO*bO
continue
break
}
s=s+1
J=aR+J
aA=aB
continue
}
break
break
}
m.G0=i+33808
*_i64(a,uint32(l2))=aA<<4
b7= *_i32(a,uint32(l0)+24)
k=1
b8= *_i32(a,uint32(l0)+40)
b9=m.G0
l=b9-33808
m.G0=l
a1=b<<(uint(k)%32)
a2= -2
if b<=a2{a3=a2
}else{a3=b
}
a4= -2
if c<=a4{a5=a4
}else{a5=c
}
n= -1
S=l
for{if n==a5+1{break
}
ba=0
bb=n+1
if bb!=0{bc=n
}else{bc=ba
}
if c==n{bd=c-k
}else{bd=bc
}
g=ba
U=S
for{if g==a3+2{break
}
if g!=0{be=g-1
}else{be=0
}
if g==b+k{bf=b-k
}else{bf=be
}
bg=1
ca=int32(*_u16(a,uint32(b7<<(uint(k)%32)+bd*b8<<1+bf<<(uint(bg)%32))))
*_u16(a,uint32(U))=uint16(ca)
g=g+bg
U=U+2
continue
break
}
n=bb
S=S+(a1+4)
continue
break
}
T=0
if T<c{a6=c
}else{a6=T
}
a7=0
if a7<b{a8=b
}else{a8=a7
}
a9=b<<1+4
v=T
V=l
aC=0
for{if v!=a6{W=V
w=0
aD=aC
for{if w==a8{break
}
bh=0
X=bh
Y=25358080
Z=bh
aa=W
for{if X!=3{x=0
ab=Y
ac=Z
for{if x==6{break
}
cb= *_i32(a,uint32(ab))
cc=int32(*_u16(a,uint32(x+aa)))
x=x+2
ab=ab+4
ac=cb*cc+ac
continue
break
}
X=X+1
Y=Y+12
Z=ac
aa=a9+aa
continue
}
break
break
}
bi=1
cd=int32(*_u16(a,uint32(a1+l+6+v*(b+2)<<1+w<<(uint(bi)%32))))
bP=base.I64_extend_i32_s(cd-Z>>4)
W=W+2
w=w+bi
aD=aD+bP*bP
continue
break
}
v=v+1
V=a9+V
aC=aD
continue
}
break
break
}
m.G0=l+33808
*_i64(a,uint32(l1))=aC<<4
ad=1
bj=bZ<<(uint(ad)%32)-16
bQ=base.I64_extend_i32_u(int32(uint32(ad<<(uint(bj)%32))>>(uint(ad)%32)))
cs= *_i64(a,uint32(l2))
bR=base.I64_extend_i32_u(bj)
*_i64(a,uint32(l2))=(bQ+cs)>>(uint(bR)%64)
ct= *_i64(a,uint32(l1))
bU=(ct+bQ)>>(uint(bR)%64)
}else{ce= *_i32(a,uint32(l0)+252)
cf= *_i32(a,uint32(l0)+268)
cg=m.G0
o=cg-16912
m.G0=o
ae=1
y=b+2
bk= -2
if b<=bk{bl=bk
}else{bl=b
}
bm= -2
if c<=bm{bn=bm
}else{bn=c
}
p= -1
af=o
for{if p==bn+1{break
}
br=0
bs=p+1
if bs!=0{bt=p
}else{bt=br
}
if c==p{bu=c-ae
}else{bu=bt
}
d=br
for{if d==bl+2{break
}
if d!=0{bv=d-1
}else{bv=0
}
if d==b+ae{bw=b-ae
}else{bw=bv
}
ch=int32(*_u8(a,uint32(ce+bu*cf+bw)))
*_u8(a,uint32(d+af))=uint8(ch)
d=d+1
continue
break
}
p=bs
af=af+y
continue
break
}
ag=0
if ag<c{bo=c
}else{bo=ag
}
bp=0
if bp<b{bq=b
}else{bq=bp
}
z=ag
ah=o
aE=0
for{if z!=bo{ai=ah
A=0
aF=aE
for{if A==bq{break
}
bx=0
aj=ai
ak=bx
al=25358080
am=bx
for{if ak!=3{B=0
an=al
ao=am
for{if B==3{break
}
ci= *_i32(a,uint32(an))
cj=int32(*_u8(a,uint32(B+aj)))
B=B+1
an=an+4
ao=ci*cj+ao
continue
break
}
aj=aj+y
ak=ak+1
al=al+12
am=ao
continue
}
break
break
}
ck=int32(*_u8(a,uint32(b+o+3+z*y+A)))
bS=base.I64_extend_i32_s(ck-am>>4)
by=1
ai=ai+by
A=A+by
aF=aF+bS*bS
continue
break
}
z=z+1
ah=ah+y
aE=aF
continue
}
break
break
}
m.G0=o+16912
*_i64(a,uint32(l2))=aE<<4
cl= *_i32(a,uint32(l0)+24)
cm= *_i32(a,uint32(l0)+40)
cn=m.G0
q=cn-16912
m.G0=q
ap=1
C=b+2
bz= -2
if b<=bz{bA=bz
}else{bA=b
}
bB= -2
if c<=bB{bC=bB
}else{bC=c
}
r= -1
aq=q
for{if r==bC+1{break
}
bG=0
bH=r+1
if bH!=0{bI=r
}else{bI=bG
}
if c==r{bJ=c-ap
}else{bJ=bI
}
e=bG
for{if e==bA+2{break
}
if e!=0{bK=e-1
}else{bK=0
}
if e==b+ap{bL=b-ap
}else{bL=bK
}
co=int32(*_u8(a,uint32(cl+bJ*cm+bL)))
*_u8(a,uint32(e+aq))=uint8(co)
e=e+1
continue
break
}
r=bH
aq=aq+C
continue
break
}
ar=0
if ar<c{bD=c
}else{bD=ar
}
bE=0
if bE<b{bF=b
}else{bF=bE
}
D=ar
as=q
aG=0
for{if D!=bD{at=as
E=0
aH=aG
for{if E==bF{break
}
bM=0
au=at
av=bM
aw=25358080
ax=bM
for{if av!=3{F=0
ay=aw
az=ax
for{if F==3{break
}
cp= *_i32(a,uint32(ay))
cq=int32(*_u8(a,uint32(F+au)))
F=F+1
ay=ay+4
az=cp*cq+az
continue
break
}
au=au+C
av=av+1
aw=aw+12
ax=az
continue
}
break
break
}
cr=int32(*_u8(a,uint32(b+q+3+D*C+E)))
bT=base.I64_extend_i32_s(cr-ax>>4)
bN=1
at=at+bN
E=E+bN
aH=aH+bT*bT
continue
break
}
D=D+1
as=as+C
aG=aH
continue
}
break
break
}
m.G0=q+16912
bU=aG<<4
}
*_i64(a,uint32(l1))=bU
return
}
func Fn29921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,A,e,n,o,b,c,d,B,p,q,C,r,s,D,t int32
var u,E,f,g,v,h,w,i,j,x,F,y,k,z int32
l=0
if l0!=0{goto b
}
e=0
c:if l3<=0{goto a
}
n=l3&3
if 4<=uint32(l3){goto d
}
v=e
h=l
e:w=v
i=l1+h
j=l2+h
x=n
f:F=int32(*_u8(a,uint32(i)))
y=F+w
*_u8(a,uint32(j))=uint8(y)
k=1
z=x-k
if z!=0{w=y
i=i+k
j=j+k
x=z
goto f
}
a:return
b:A=int32(*_u8(a,uint32(l0)))
e=A
goto c
d:o=e
b=l
g:c=l2+b
d=l1+b
B=int32(*_u8(a,uint32(d)))
p=B+o
*_u8(a,uint32(c))=uint8(p)
q=1
C=int32(*_u8(a,uint32(d+q)))
r=C+p
*_u8(a,uint32(c+q))=uint8(r)
s=2
D=int32(*_u8(a,uint32(d+s)))
t=D+r
*_u8(a,uint32(c+s))=uint8(t)
u=3
E=int32(*_u8(a,uint32(d+u)))
f=E+t
*_u8(a,uint32(c+u))=uint8(f)
g=b+4
if l3&2147483644!=g{o=f
b=g
goto g
}
if n==0{goto a
}
v=f
h=g
goto e
}
func Fn29936(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var i,j,a,c,k,b,z,d,l,n,o,p,A,e,q,r int32
var s,t,B,f,u,v,w,x,C,g,y int32
i= *(*int32)(unsafe.Add(h,uint32(l1)))
j= *(*int32)(unsafe.Add(h,uint32(l0)))
a=int32(uint32(i^j)>>1)&2139062143+j&i
c=24
k=int32(uint32(a)>>(uint(c)%32))
b= *(*int32)(unsafe.Add(h,uint32(l1-4)))
z=base.I32_div_s(k-int32(uint32(b)>>(uint(c)%32)),int32(2))
d=k+base.I32_extend16_s(z)
if uint32(d)<256{l=d
}else{l=int32(uint32(d^-1)>>(uint(c)%32))
}
n=24
o=255
p=a&o
A=base.I32_div_s(p-b&o,int32(2))
e=p+base.I32_extend16_s(A)
if uint32(e)<256{q=e
}else{q=int32(uint32(e^-1)>>(uint(n)%32))
}
r=16
s=255
t=int32(uint32(a)>>(uint(r)%32))&s
B=base.I32_div_s(t-int32(uint32(b)>>(uint(r)%32))&s,int32(2))
f=t+base.I32_extend16_s(B)
if uint32(f)<256{u=f
}else{u=int32(uint32(f^-1)>>24)
}
v=8
w=255
x=int32(uint32(a)>>(uint(v)%32))&w
C=base.I32_div_s(x-int32(uint32(b)>>(uint(v)%32))&w,int32(2))
g=x+base.I32_extend16_s(C)
if uint32(g)<256{y=g
}else{y=int32(uint32(g^-1)>>24)
}
return l<<(uint(n)%32)+q+u<<16+y<<8
}
func Fn30027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,f,b,g,y,c,z,h,i,A,B,j,k,C,D int32
var l,n,E,F,o,p,G,H,q,r,I,J,s,t,K,L int32
var u,N,O,v,w,x int32
e=0
d=e
f=e
for{b=l0+d
g=7
y=int32(*_u8(a,uint32(b+g)))
c=l1+d
z=int32(*_u8(a,uint32(c+g)))
h=y-z
i=6
A=int32(*_u8(a,uint32(b+i)))
B=int32(*_u8(a,uint32(c+i)))
j=A-B
k=5
C=int32(*_u8(a,uint32(b+k)))
D=int32(*_u8(a,uint32(c+k)))
l=C-D
n=4
E=int32(*_u8(a,uint32(b+n)))
F=int32(*_u8(a,uint32(c+n)))
o=E-F
p=3
G=int32(*_u8(a,uint32(b+p)))
H=int32(*_u8(a,uint32(c+p)))
q=G-H
r=2
I=int32(*_u8(a,uint32(b+r)))
J=int32(*_u8(a,uint32(c+r)))
s=I-J
t=1
K=int32(*_u8(a,uint32(b+t)))
L=int32(*_u8(a,uint32(c+t)))
u=K-L
N=int32(*_u8(a,uint32(b)))
O=int32(*_u8(a,uint32(c)))
v=N-O
w=h*h+(j*j+(l*l+(o*o+(q*q+(s*s+(u*u+(v*v+f)))))))
x=d+32
if x!=256{d=x
f=w
continue
}
break
break
}
return w
}
func Fn30203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,i,j,g,k,b,c,l,r,d,s,t,u,v,w,n int32
var o,e,f,x,p,y,q,z int32
h=1
if l3<=h{i=h
}else{i=l3
}
j=1
g=l3+j
k=g& -2
b=l4
c=0
l=i
for{r=int32(*_u8(a,uint32(l0+c)))
d=2
s=r<<(uint(d)%32)
*_u16(a,uint32(b))=uint16(s)
t=int32(*_u8(a,uint32(l1+c)))
u=t<<(uint(d)%32)
*_u16(a,uint32(b+g<<(uint(j)%32)&-4))=uint16(u)
v=int32(*_u8(a,uint32(l2+c)))
w=v<<(uint(d)%32)
*_u16(a,uint32(b+k<<2))=uint16(w)
n=l-1
if n!=0{b=b+d
c=c+4
l=n
continue
}
break
break
}
if l3&1!=0{o=1
e=l4+l3<<(uint(o)%32)
f=2
x=int32(*_u16(a,uint32(e-f)))
*_u16(a,uint32(e))=uint16(x)
p=e+k<<(uint(o)%32)
y=int32(*_u16(a,uint32(p-f)))
*_u16(a,uint32(p))=uint16(y)
q=e+g<<(uint(f)%32)
z=int32(*_u16(a,uint32(q-f)))
*_u16(a,uint32(q))=uint16(z)
}else{}
return
}
func Fn30483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,d,e,t,i,j,k,l,n,o,p,b,c,q,u int32
var r,v,f,w,x,y,z,A,B,s int32
g=l3&7
if g!=0{h=g
d=l1
e=l2
for{t= *_i32(a,uint32(d))
*_u8(a,uint32(e))=uint8(t)
i=1
j=e+i
k=d+4
l=h-i
if l!=0{h=l
d=k
e=j
continue
}
break
break
}
n=k
o=j
p=l3& -8
}else{n=l1
o=l2
p=l3
}
if 7<=uint32(l3-1){b=n
c=o
q=p
for{u= *_i32(a,uint32(b))
*_u8(a,uint32(c))=uint8(u)
r=4
v= *_i32(a,uint32(b+r))
*_u8(a,uint32(c+1))=uint8(v)
f=8
w= *_i32(a,uint32(b+f))
*_u8(a,uint32(c+2))=uint8(w)
x= *_i32(a,uint32(b+12))
*_u8(a,uint32(c+3))=uint8(x)
y= *_i32(a,uint32(b+16))
*_u8(a,uint32(c+r))=uint8(y)
z= *_i32(a,uint32(b+20))
*_u8(a,uint32(c+5))=uint8(z)
A= *_i32(a,uint32(b+24))
*_u8(a,uint32(c+6))=uint8(A)
B= *_i32(a,uint32(b+28))
*_u8(a,uint32(c+7))=uint8(B)
s=q-f
if s!=0{b=b+32
c=c+f
q=s
continue
}
break
break
}
}else{}
return
}
func Fn30494(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,d,e,u,i,j,k,l,n,o,b,c,p,v,q int32
var w,f,x,r,y,s,z,A,B,C,t int32
g=l3&7
if g!=0{h=g
d=l1
e=l2
for{u= *_i32(a,uint32(d))
*_u16(a,uint32(e))=uint16(u)
i=e+2
j=d+4
k=h-1
if k!=0{h=k
d=j
e=i
continue
}
break
break
}
l=j
n=i
o=l3& -8
}else{l=l1
n=l2
o=l3
}
if 7<=uint32(l3-1){b=l
c=n
p=o
for{v= *_i32(a,uint32(b))
*_u16(a,uint32(c))=uint16(v)
q=4
w= *_i32(a,uint32(b+q))
*_u16(a,uint32(c+2))=uint16(w)
f=8
x= *_i32(a,uint32(b+f))
*_u16(a,uint32(c+q))=uint16(x)
r=12
y= *_i32(a,uint32(b+r))
*_u16(a,uint32(c+6))=uint16(y)
s=16
z= *_i32(a,uint32(b+s))
*_u16(a,uint32(c+f))=uint16(z)
A= *_i32(a,uint32(b+20))
*_u16(a,uint32(c+10))=uint16(A)
B= *_i32(a,uint32(b+24))
*_u16(a,uint32(c+r))=uint16(B)
C= *_i32(a,uint32(b+28))
*_u16(a,uint32(c+14))=uint16(C)
t=p-f
if t!=0{b=b+32
c=c+s
p=t
continue
}
break
break
}
}else{}
return
}
func Fn30760(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,i int32
var q,r,s,t,j,k,c,d,e,l,n,o,p int64
if l0==0{}else{if l1==0{}else{f= *_i32(a,uint32(l0)+4)
if f==0{}else{g=int32(*_u16(a,uint32(l0)+2))
if g==0{}else{q=int64(*_i32(a,uint32(l1)+12))
r=int64(*_i32(a,uint32(l1)+8))
s=int64(*_i32(a,uint32(l1)+4))
t=int64(*_i32(a,uint32(l1)))
b=f
for{h=b+4
j=int64(*_i32(a,uint32(h)))
k=q*j
c=63
d=32768
e=16
l=int64(*_i32(a,uint32(b)))
n=r*l
*_i32(a,uint32(h))=base.I32_wrap_i64(int64(uint64(k+k>>(uint(c)%64)+d)>>(uint(e)%64)))+base.I32_wrap_i64(int64(uint64(n+n>>(uint(c)%64)+d)>>(uint(e)%64)))
o=j*s
p=l*t
*_i32(a,uint32(b))=base.I32_wrap_i64(int64(uint64(o+o>>(uint(c)%64)+d)>>(uint(e)%64)))+base.I32_wrap_i64(int64(uint64(p+p>>(uint(c)%64)+d)>>(uint(e)%64)))
i=b+8
if uint32(i)<uint32(f+g<<3){b=i
continue
}
break
break
}
}
}
}
}
return
}
func Fn30772(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,g,h,i,j,f,c,p,k,d,e,q,r int32
var s,t int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
if l0==0{goto d
}
b= *_i32(a,uint32(l0)+96)
if b==0{goto a
}
g= *_i32(a,uint32(l0)+128)
h= *_i32(a,uint32(g)+64)
i=1
*_i32(a,uint32(g)+64)=h-i
if h<=i{goto e
}
a:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
d:goto a
e:j= *_i32(a,uint32(b)+16)
if j==0{goto a
}
f= *_i32(a,uint32(b)+8)
c=j
f:p= *_i32(a,uint32(c)+8)
if p==l0{goto g
}
k= *_i32(a,uint32(c)+4)
if k!=0{c=k
goto f
}
goto a
g:d= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c))
if e!=0{goto h
}
*_i32(a,uint32(b)+16)=d
i:if d!=0{goto j
}
*_i32(a,uint32(b)+20)=e
k:q= *_i32(a,uint32(f)+8)
m.T0[q].(func(*base.Module,int32,int32))(m,f,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn30773(m,f,l0,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
h: *_i32(a,uint32(e)+4)=d
goto i
j: *_i32(a,uint32(d))=e
goto k
b:return
}
func Fn30881(m*base.Module,l0 int32){a:=m.M
var h,d,b,i,j,k,l,e,c,n,o,p,q,f,r,s int32
var t,u,v,w,x int32
var g int64
h= *_i32(a,uint32(l0))
d= *_i32(a,uint32(h)+100)
b= *_i32(a,uint32(l0)+212)
if b!=0{goto b
}
c:w= *_i32(a,uint32(l0)+188)
Fn30730(m,d,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(l0)+184)=0
return
b:i= *_i32(a,uint32(b)+28)
Fn30730(m,d,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+28)=0
k= *_i32(a,uint32(b)+368)
Fn30730(m,d,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
*_i32(a,uint32(b)+368)=e
*_i32(a,uint32(b)+404)=e
c= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b)+348)
Fn30730(m,c,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(b)+344)=0
p= *_i32(a,uint32(b)+444)
Fn30730(m,c,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
*_u16(a,uint32(b)+440)=uint16(f)
*_i32(a,uint32(b)+444)=f
r= *_i32(a,uint32(b)+400)
Fn30730(m,c,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+400)=0
*_i64(a,uint32(b)+392)=0
t= *_i32(a,uint32(b)+356)
Fn30730(m,c,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
*_i64(a,uint32(b)+352)=g
*_i64(a,uint32(b))=g
Fn30730(m,c,b)
a=m.M
v=m.ExcPending
if v==0{*_i32(a,uint32(l0)+212)=0
goto c
}
a:return
}
func Fn31031(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,s,k,c,l,t,u,f,n,v,g,w,o,h,x int32
var p,d,q,y,z,i,r,A,j,B int32
b=0
e= *_i32(a,uint32(l0)+16)
if e==b{g=b
goto b
}
s= *_i32(a,uint32(l0)+12)
if s==0{goto d
}
k=e
c=b
l=0
e:t= *_i32(a,uint32(k+c))
Fn30730(m,l1,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(f+c))=0
n=l+1
v= *_i32(a,uint32(l0)+12)
if uint32(n)<uint32(v){k=f
c=c+4
l=n
goto e
}
g=f
b:Fn30730(m,l1,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
o=0
*_i32(a,uint32(l0)+16)=o
h= *_i32(a,uint32(l0)+4)
if h==o{j=b
goto c
}
x= *_i32(a,uint32(l0))
if x==0{goto f
}
p=0
d=4
q=h
g:y= *_i32(a,uint32(d+q))
Fn30730(m,l1,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(i+d))=0
r=p+1
A= *_i32(a,uint32(l0))
if uint32(r)<uint32(A){p=r
d=d+8
q=i
goto g
}
j=i
c:Fn30730(m,l1,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
return
d:g=e
goto b
a:return
f:j=h
goto c
}
func Fn31324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,i,b,d,j,k,l,n,o,p,q,r,s,c,g int32
var t,u,h int32
e= -1
*_i32(a,uint32(l2))=e
*_i32(a,uint32(l3))=e
f=int32(*_u16(a,uint32(l0)+358))
if f!=0{goto c
}
d:t= *_i32(a,uint32(l2))
if t<0{goto e
}
h=1
f:return h
c:i= *_i32(a,uint32(l0)+372)
b=i
d=0
g:j=int32(*_u16(a,uint32(b+6)))
if j!=l1{goto a
}
k=int32(*_u16(a,uint32(b+8)))
if k==0{goto a
}
l=int32(*_u16(a,uint32(b)))
switch l-1{case 0:goto h
default:case 2:goto i
}
a:g=d+1
if f!=g{b=b+20
d=g
goto g
}
goto d
b: *_i32(a,uint32(c))=d
goto a
h:q=int32(*_u16(a,uint32(b+2)))
if q!=0{goto a
}
r=int32(*_u16(a,uint32(b+4)))
if r==0{c=l3
goto b
}
s= *_i32(a,uint32(l3))
if s!= -1{goto a
}
c=l3
goto b
i:n=int32(*_u16(a,uint32(b+2)))
if 1<uint32(n){goto a
}
o=int32(*_u16(a,uint32(b+4)))
if o==1033{c=l2
goto b
}
p= *_i32(a,uint32(l2))
if p== -1{c=l2
goto b
}
goto a
e:u= *_i32(a,uint32(l3))
h=base.B2i32(0<=u)
goto f
}
func Fn31416(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,s,t,h,u,i,v,j,k,c,l,n int32
var w,x,o,y,p,z,A,B int32
var q,r int64
d= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
i=d
c:Fn30730(m,l1,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i64(a,uint32(l0)+24)=0
*_i32(a,uint32(l0)+32)=0
j= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+16)
if k!=0{goto d
}
p=j
e:Fn30730(m,l1,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+20)=0
A= *_i32(a,uint32(l0)+8)
Fn30730(m,l1,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=0
return
b:b=d
f=e
f:g=b+8
s= *_i32(a,uint32(g))
Fn30730(m,l1,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
q=0
*_i64(a,uint32(g))=q
*_i64(a,uint32(b))=q
h=f-1
if h!=0{b=b+16
f=h
goto f
}
u= *_i32(a,uint32(l0)+32)
i=u
goto c
a:return
d:c=j
l=k
g:n=c+8
w= *_i32(a,uint32(n))
Fn30730(m,l1,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
r=0
*_i64(a,uint32(n))=r
*_i64(a,uint32(c))=r
o=l-1
if o!=0{c=c+16
l=o
goto g
}
y= *_i32(a,uint32(l0)+20)
p=y
goto e
}
func Fn31457(m*base.Module,l0 int32){a:=m.M
var d,e,f,v,g,b,h,i,j,k,l,w,n,o,p,c int32
var q,r,s,t,u int32
d= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+48)=d
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+52)=e
f= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0))
g=f+v
b=1
*_i32(a,uint32(l0)+8)=g>>(uint(b)%32)
h= *_i32(a,uint32(l0)+16)
i=d+h
*_i32(a,uint32(l0)+40)=i>>(uint(b)%32)
j= *_i32(a,uint32(l0)+20)
k=e+j
*_i32(a,uint32(l0)+44)=k>>(uint(b)%32)
l= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(l0)+4)
n=l+w
*_i32(a,uint32(l0)+12)=n>>(uint(b)%32)
o=f+h
p=o+g
c=2
*_i32(a,uint32(l0)+16)=p>>(uint(c)%32)
q=o+i
*_i32(a,uint32(l0)+32)=q>>(uint(c)%32)
r=j+l
s=k+r
*_i32(a,uint32(l0)+36)=s>>(uint(c)%32)
t=r+n
*_i32(a,uint32(l0)+20)=t>>(uint(c)%32)
u=3
*_i32(a,uint32(l0)+24)=(q+p)>>(uint(u)%32)
*_i32(a,uint32(l0)+28)=(t+s)>>(uint(u)%32)
return
}
func Fn31531(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,n,o,e,p,f,q,r,s,d,t,u,v,g,w int32
var c,x,y,h,i,j,z,A,B,C,k,D int32
b= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(b)+44))
if l!=0{goto a
}
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l1)+4)
e=Fn31566(m,b,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if e==0{goto a
}
f= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(f))
if q==0{*_i32(a,uint32(f))=e
return
}
c:return
a:r= *_i32(a,uint32(l1)+12)
s= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(b)+12)
t=int32(*_u16(a,uint32(d)+22))
u=int32(*_u16(a,uint32(d)+58))
v= *_i32(a,uint32(d)+4)
if uint32(v)<uint32(t+u+1){goto d
}
e:c= *_i32(a,uint32(b)+20)
x=int32(*_u8(a,uint32(b)+45))
if x!=0{goto f
}
g:B=int32(*_u16(a,uint32(c)+2))
C=B+1
*_u16(a,uint32(c)+2)=uint16(C)
return
b:return
h:k= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(k))
if D!=0{goto c
}
*_i32(a,uint32(k))=g
goto c
d:g=Fn30733(m,d,1,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if g!=0{goto h
}
goto e
f:y= *_i32(a,uint32(c)+4)
h=int32(*_u16(a,uint32(c)+2))
i=y+h<<3
j=10
*_i32(a,uint32(i)+4)=r>>(uint(j)%32)
*_i32(a,uint32(i))=s>>(uint(j)%32)
z= *_i32(a,uint32(c)+8)
A=1
*_u8(a,uint32(h+z))=uint8(A)
goto g
}
func Fn31552(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,g,b,r,s,t,h,u,i,v,c,d,e int32
var w,x,y,j,f,k,l,z int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l1))
g=q+1
if 255<uint32(g){goto a
}
b=g
d:r= *_i32(a,uint32(l0)+16)
s=int32(*_u16(a,uint32(r+b<<1)))
t= *_i32(a,uint32(l0)+20)
h=m.T0[t].(func(*base.Module,int32)int32)(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
i= *_i32(a,uint32(l0)+24)
if i!=0{goto f
}
g:f=0
h:if f==0{goto i
}
*_i32(a,uint32(l1))=b
l=f
j:z=m.G0
m.G0=z+32
return l
c:base.Wasm_trap_unreachable()
for{}
a:k=0
*_i32(a,uint32(l1))=k
l=k
goto j
e:return 0
f:v= *_i32(a,uint32(l0)+28)
c=v
d=0
k:e= *_i32(a,uint32(c))
if e==0{goto b
}
w=int32(*_u8(a,uint32(e)))
x=int32(*_u8(a,uint32(h)))
if w!=x{goto b
}
y=Fn37990(m,e,h)
a=m.M
if y==0{f=d
goto h
}
b:j=d+1
if i!=j{c=c+4
d=j
goto k
}
goto g
i:if 254<uint32(b){goto a
}
b=b+1
goto d
}
func Fn31720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,c,q,d,r,s,t,e,u,f,g,h,i,v int32
var j,w,x,y,k,z,A,B,l,C,D,E,b,F int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
c=0
q= *_i32(a,uint32(l1))
if c<q{b=c
goto a
}
d=int32(*_u8(a,uint32(l0)+140))
if d&1==0{goto e
}
j=d
f:if j&2==0{goto g
}
b:D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(D<<2)+uint32(_consts[225]))
b=E
a:F=m.G0
m.G0=F+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+124)
m.T0[s].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
e=0
u= *_i32(a,uint32(l1))
if e<u{b=e
goto a
}
f=int32(*_u8(a,uint32(l0)+140))
if f&20==4{goto h
}
g= -12
i:h=g&f|1
*_u8(a,uint32(l0)+140)=uint8(h)
i=0
v= *_i32(a,uint32(l1))
if i<v{b=i
goto a
}
j=h
goto f
c:return 0
h:g= -10
goto i
g:w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+128)
m.T0[x].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
k=0
z= *_i32(a,uint32(l1))
if k<z{b=k
goto a
}
A=int32(*_u8(a,uint32(l0)+140))
B=A|6
*_u8(a,uint32(l0)+140)=uint8(B)
l=0
C= *_i32(a,uint32(l1))
if l<C{b=l
goto a
}
goto b
goto b
}
func Fn32296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,n,c,e,o,i,f,j,k,p,q,r,s,t,d int32
var u,v,l,w,g int32
var x int64
h=0
b= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0))
if b==n{goto d
}
e:d=Fn34278(m,12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
g:l= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l+1
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(w+l<<2))=d
g=d
b:return g
d:if b==8{goto h
}
c=b<<1
i:if c<=0{g=h
goto b
}
e=Fn34278(m,c<<2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{g=h
goto b
}
if b<=0{goto c
}
i= *_i32(a,uint32(l0)+8)
if b<i{goto j
}
f=i
k:if f<c{goto l
}
j=c
m:k=j<<2
if k==0{goto c
}
p= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,p,k)
c:q=int32(*_u8(a,uint32(l0)+12))
if q!=0{goto n
}
o:t=1
*_u8(a,uint32(l0)+12)=uint8(t)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=e
goto e
h:c=32
goto i
a:return 0
j:f=b
goto k
l:j=f
goto m
n:r= *_i32(a,uint32(l0)+4)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto o
f:v= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(d)+8)=v
x= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=x
goto g
}
func Fn32368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,d,p,b,q,g,c,h,f,r,i,s,t,u,v,j int32
var w,k,l,x,y,z,A,n,B,C,D,E,F,G int32
var e int64
_,_,_,_,_=q,x,z,D,F
o=m.G0
d=o-432
m.G0=d
p= *_i32(a,uint32(l4))
if p<=0{goto c
}
d:m.G0=d+432
return l2
c:b=d- -64
*_i32(a,uint32(b))=25842336
q=Fn32068(m,b+4)
a=m.M
g=0
*_i32(a,uint32(b)+280)=g
*_u8(a,uint32(b)+148)=uint8(g)
*_i32(a,uint32(b)+144)=8
*_i32(a,uint32(b)+140)=b+152
*_u8(a,uint32(b)+136)=uint8(g)
*_i32(a,uint32(b))=25858020
c=b+288
e=0
*_i64(a,uint32(c)+8)=e
h=0
*_u8(a,uint32(c)+4)=uint8(h)
*_u16(a,uint32(c)+16)=uint16(h)
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
*_u16(a,uint32(c)+56)=uint16(h)
*_i32(a,uint32(c))=25855028
f=b+352
r=17
*_u8(a,uint32(f)+10)=uint8(r)
i=0
*_u16(a,uint32(f)+8)=uint16(i)
*_i32(a,uint32(f)+4)=i
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32057(m,l1,c,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l4))
if 0<t{goto b
}
Fn32450(m,l0+80,b,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l4))
if 0<v{goto b
}
Fn32083(m,d,b+4)
a=m.M
j=0
w= *_i32(a,uint32(d)+8)
k=int32(*_i16(a,uint32(d)+4))
if k<j{goto e
}
l=k>>5
f:x=Fn35560(m,l2,d,j,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l3==0{goto b
}
n=Fn32104(m,d,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn32095(m,b,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn32105(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F=Fn32623(m,b)
a=m.M
G=m.ExcPending
if G==0{goto d
}
a:return 0
e:l=w
goto f
}
func Fn32401(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,f,p,q,r,s,c,g,h,i,t,j,d,u,v,w int32
var k,l,n,x int32
var e,y,o int64
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
f= *_i32(a,uint32(l0)+8)
if l1<=f{goto b
}
g=f+b-1
if g<l1{goto a
}
h=1
i=g-l1+h
t=int32(*_u8(a,uint32(l0)+56))
if t==h{goto c
}
y= *_i64(a,uint32(l0)+48)
o= -1
l=b-i
*_i64(a,uint32(l0)+48)=y&(o<<(uint(base.I64_extend_i32_u(l<<2))%64)^o)
n=l
d: *_i32(a,uint32(l0)+12)=n
Fn32402(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
a:return
b:p=int32(*_u8(a,uint32(l0)+56))
if p==1{goto f
}
g:c=0
*_i32(a,uint32(l0)+44)=c
*_i32(a,uint32(l0)+32)=c
e=0
*_i64(a,uint32(l0)+24)=e
*_u8(a,uint32(l0)+17)=uint8(c)
*_i64(a,uint32(l0)+8)=e
*_i64(a,uint32(l0)+48)=e
return
f:q= *_i32(a,uint32(l0)+48)
Fn34280(m,q)
a=m.M
r=m.ExcPending
if r==0{s=0
*_u8(a,uint32(l0)+56)=uint8(s)
goto g
}
e:return
c:j=b
h:d=j-1
u= *_i32(a,uint32(l0)+48)
v=0
*_u8(a,uint32(d+u))=uint8(v)
w= *_i32(a,uint32(l0)+12)
k=w-i
if k<d{j=d
goto h
}
n=k
goto d
}
func Fn32729(m*base.Module,l0 int32){a:=m.M
var f,s,t,u,v,w,x,g,h,b,i,y,j,z,A,c int32
var k,B,C,D,E,F,l,n,o,d,p,G,q,H,I,e int32
var r,J,K,L int32
f=0
s= *_i32(a,uint32(l0)+140)
Fn33742(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+136)
Fn33742(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+124)
Fn33742(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= *_i32(a,uint32(l0)+76)
if 0<g{goto c
}
d:B=int32(*_u8(a,uint32(l0)+88))
if B!=0{goto e
}
f:E= *_i32(a,uint32(l0)+60)
Fn33742(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l= *_i32(a,uint32(l0)+12)
if 0<l{goto g
}
h:J=int32(*_u8(a,uint32(l0)+24))
if J!=0{goto i
}
b:return
a:return
c:h=g
b=f
i=f
j:y= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(y+b))
if j!=0{goto k
}
c=h
l:k=i+1
if k<c{h=c
b=b+4
i=k
goto j
}
goto d
k:Fn33742(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+76)
c=A
goto l
e:C= *_i32(a,uint32(l0)+80)
Fn34280(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto f
g:n=0
o=l
d=n
p=n
m:G= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(G+d))
if q!=0{goto n
}
e=o
o:r=p+1
if r<e{o=e
d=d+4
p=r
goto m
}
goto h
n:Fn33742(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+12)
e=I
goto o
i:K= *_i32(a,uint32(l0)+16)
Fn34280(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn33061(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,g,h,r,b,s,t,i,u,d,j,k,l,n,o int32
var p,c int32
var e int64
f= -1
q= *_i32(a,uint32(l1))
if 0<q{c=f
goto a
}
g=int32(*_i8(a,uint32(l0)+16))
if 2<=g{goto b
}
if 2<=uint32(g){goto c
}
r=2
*_u8(a,uint32(l0)+16)=uint8(r)
d:b= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(b)+360)
t= *_i32(a,uint32(b)+16)
if s==t{goto e
}
f:e=Fn33062(m,b,l1)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
if e==4311744768{c=f
goto a
}
d=base.I32_wrap_i64(e)
j=16
k=65280
l=base.I32_wrap_i64(int64(uint64(e)>>32))
n=int32(uint32(d)>>8)
o=int32(uint32(d)>>(uint(j)%32))&k|l&-65536|n&255
p=d&63|(n&k|l<<(uint(j)%32))
if p==0{c=o
goto a
}
*_i32(a,uint32(l0)+12)=p|192
c=o
a:return c
b:h= *_i32(a,uint32(l0)+12)
if h==0{goto d
}
*_i32(a,uint32(l0)+12)=0
return h
c: *_i32(a,uint32(l1))=27
return-1
e:i=0
*_i32(a,uint32(b)+360)=i
*_i32(a,uint32(b)+16)=i
goto f
g:return 0
}
func Fn33309(m*base.Module,l0 int32)int32{a:=m.M
var f,n,b,h,j,o,c,p,q,d,i,r,s,t,g,u int32
var v,k,w,x,y,z,l,A,B,C,e int32
f=0
n=m.G0
b=n-16
m.G0=b
if l0==f{e=f
goto b
}
*_i32(a,uint32(b)+12)=0
h= *_i32(a,uint32(l0)+4)
j=Fn34278(m,24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if j==0{e=f
goto b
}
c=Fn35871(m,j,20621,0,h,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+12)
if 0<q{goto c
}
if h<=0{goto f
}
d=0
g:i=0
if d<i{g=i
goto d
}
r= *_i32(a,uint32(l0)+4)
if r<=d{g=i
goto d
}
s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(s+d<<2))
g=t
d:u= *_i32(a,uint32(g))
v= *_i32(a,uint32(u)+12)
k=m.T0[v].(func(*base.Module,int32)int32)(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k!=0{goto e
}
x= *_i32(a,uint32(b)+12)
if 0<x{goto e
}
*_i32(a,uint32(b)+12)=7
e:Fn35879(m,c,k,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
if 0<z{goto c
}
l=d+1
if h!=l{d=l
goto g
}
e=c
b:m.G0=b+16
return e
a:return 0
c:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=f
goto b
f:e=c
goto b
}
func Fn33814(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,j,p,q,r,s,t,g,k,u,e,c,v,d,w int32
var h,x,f,y,l,n,z,A,B,i int32
_=A
o=m.G0
b=o-96
m.G0=b
j= -1
p= *_i32(a,uint32(l4))
if 0<p{i=j
goto c
}
if l2==0{goto g
}
if 0<=l3{goto h
}
i: *_i32(a,uint32(l4))=1
i=j
c:m.G0=b+96
return i
d: *_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+20)=4294967295
*_i32(a,uint32(b)+16)=25842244
Fn31851(m,l0,l1,b+32,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=l2
g=b+32
k=b+12
u= *_i32(a,uint32(g)+8)
e=int32(*_i16(a,uint32(g)+4))
if e<0{goto j
}
c=e>>5
k:v= *_i32(a,uint32(l4))
if v<=0{goto l
}
l=c
m:n=l
n:z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=z
A=Fn35521(m,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=n
goto c
h:r=2
*_u16(a,uint32(b)+36)=uint16(r)
*_i32(a,uint32(b)+32)=26254004
Fn35555(m,b+32,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
g:if l3!=0{goto i
}
q=2
*_u16(a,uint32(b)+36)=uint16(q)
*_i32(a,uint32(b)+32)=26254004
goto d
a:return 0
j:c=u
goto k
l:if l3<0{goto e
}
if e&1!=0{goto e
}
d= *_i32(a,uint32(k))
if l3==0{goto f
}
if d!=0{goto f
}
e: *_i32(a,uint32(l4))=1
n=c
goto n
f:if c<=0{f=d
goto b
}
if l3<c{f=d
goto b
}
w= *_i32(a,uint32(g)+16)
if e&2!=0{goto o
}
h=w
p:if h==d{f=d
goto b
}
Fn35776(m,d,h,c)
a=m.M
x= *_i32(a,uint32(k))
f=x
b:y=Fn35780(m,f,l3,c,l4)
a=m.M
l=y
goto m
o:h=b+38
goto p
}
func Fn33850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,o,b,p,e,q,r,s,t,f,g,c,d,u,h int32
var v,i,w,x,y,j,k int32
l= *_i32(a,uint32(l0)+56)
n= *_i32(a,uint32(l0)+52)
Fn34868(m,l,n,4,21952,l2,0,l3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b= *_i32(a,uint32(l0)+52)
if b<=0{goto a
}
p= *_i32(a,uint32(l3))
if 0<p{goto a
}
e=l0+4
q= *_i32(a,uint32(l0)+56)
r= *_i32(a,uint32(q))
s=Fn33852(m,e,l1,r+8,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
f=0
g= *_i32(a,uint32(l3))
if base.B2i32(s==f)&base.B2i32(g<=f)!=0{goto c
}
if 0<g{goto a
}
if b==1{goto a
}
c=0
d=b-2
d:u= *_i32(a,uint32(l0)+56)
h=u+c
v= *_i32(a,uint32(h))
i=8
w= *_i32(a,uint32(h+4))
x=Fn33852(m,e,v+i,w+i,l2,l3)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
j=0
k= *_i32(a,uint32(l3))
if base.B2i32(x==j)&base.B2i32(k<=j)!=0{goto c
}
if 0<k{goto a
}
if d!=0{c=c+4
d=d-1
goto d
}
a:return
b:return
c: *_i32(a,uint32(l3))=7
goto a
}
func Fn33866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,c,i,j,k,l,n,o,p,q,r,s,t,u int32
var e,d,v,w,x,y,z,b int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
c=h-16
m.G0=c
switch l1-3{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4,5:goto g
default:case 8:goto h
case 16:goto i
}
e= -1
if l0==0{b=e
goto a
}
d=Fn15043(m,l0,25862280,25838992,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if d==0{b=e
goto a
}
*_i32(a,uint32(c)+12)=0
w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+152)
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,d,l1,c+12)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=y
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
h:r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+136)
t=m.T0[s].(func(*base.Module,int32)int32)(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=t
goto a
g:q= *_i32(a,uint32(l0)+92)
b=q
goto a
f:p= *_i32(a,uint32(l0)+88)
b=p
goto a
e:o= *_i32(a,uint32(l0)+84)
b=o
goto a
d:n= *_i32(a,uint32(l0)+80)
b=n
goto a
i:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+100)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l==0{b=k
goto a
}
b:return 0
}
func Fn33992(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,c,s,e,i,t,u,v,f,j,w,k,l,x int32
var y,z,g,A,B,C,D,b,E,F,G,n,h,H,I,J int32
var d,K,L,N,O,o int32
_,_,_=C,F,N
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
c=r-16
m.G0=c
s= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(s)+4)
i=int32(*_u16(a,uint32(l1)+4))
if i&1!=0{goto f
}
v= *_i32(a,uint32(l1)+8)
f=base.I32_extend16_s(i)
if f<0{goto g
}
j=f>>5
h:if j==0{goto b
}
w=f&30
*_u16(a,uint32(l1)+4)=uint16(w)
b:if e<=0{goto c
}
k= *_i32(a,uint32(l0)+4)
l=0
x= *_i32(a,uint32(k)+4)
if x<=l{g=l
goto i
}
y= *_i32(a,uint32(k)+12)
z= *_i32(a,uint32(y+0))
g=z
i:A= *_i32(a,uint32(g))
B= *_i32(a,uint32(A)+16)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==1{goto c
}
b=1
j:E=10
*_u16(a,uint32(c)+14)=uint16(E)
F=Fn35502(m,l1,c+14,0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n= *_i32(a,uint32(l0)+4)
h=0
if b<h{d=h
goto d
}
H= *_i32(a,uint32(n)+4)
if H<=b{d=h
goto d
}
I= *_i32(a,uint32(n)+12)
J= *_i32(a,uint32(I+b<<2))
d=J
d:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(K)+16)
N=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,d,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=b+1
if e!=o{b=o
goto j
}
c:m.G0=c+16
return l1
e:base.Wasm_trap_unreachable()
for{}
f:t=int32(*_u8(a,uint32(l1)+4))
if t&1!=0{goto k
}
l:goto b
k:u=2
*_u16(a,uint32(l1)+4)=uint16(u)
goto l
g:j=v
goto h
a:return 0
}
func Fn34070(m*base.Module,l0 int32){a:=m.M
var b,F,d,k,G,H,l,g,n,I,o,p,J,q,r,K int32
var s,t,h,L,N,O,P,u,Q,R,S,i,T,U,V,c int32
var W,e,v,X,Y,w,j,x,Z,y,z,aa,A,B,ab,C int32
var D,f,ac,ad,ae,af,ag,ah,ai,aj,ak,al,E,am,an,ao int32
var ap,aq,ar,as int32
_,_,_,_,_,_=ag,ai,ak,an,ap,ar
b=l0+4
F= *_i32(a,uint32(l0)+8)
if F!=0{goto b
}
e:u= *_i32(a,uint32(l0)+52)
if u!=0{goto f
}
g:i= *_i32(a,uint32(l0)+136)
if i!=0{goto h
}
i:c=l0+140
W= *_i32(a,uint32(l0)+144)
if W!=0{goto c
}
j:ag=Fn35521(m,l0+312)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35874(m,l0+284)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn35521(m,l0+220)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
E= *_i32(a,uint32(l0)+164)
if E!=0{goto k
}
d:an=Fn35874(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn35874(m,l0+28)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn35874(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return
b:d=0
k= *_i32(a,uint32(b)+4)
if d<k{goto l
}
h=d
m:if h!=0{goto n
}
o:P= *_i32(a,uint32(l0)+8)
if P!=0{goto b
}
goto e
l:G= *_i32(a,uint32(b)+12)
H= *_i32(a,uint32(0+G))
l=k-1
if l!=0{goto p
}
t=l
q: *_i32(a,uint32(b)+4)=t
h=H
goto m
p:g=d
n=d
r:I= *_i32(a,uint32(b)+12)
o=I+g
p=4
J= *_i32(a,uint32(o+p))
*_i32(a,uint32(o))=J
q=1
r=n+q
K= *_i32(a,uint32(b)+4)
s=K-q
if r<s{g=g+p
n=r
goto r
}
t=s
goto q
n:L=Fn33994(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn33742(m,L)
a=m.M
O=m.ExcPending
if O==0{goto o
}
a:return
f:Q=Fn35414(m,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn33742(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto g
h:T= *_i32(a,uint32(i))
U= *_i32(a,uint32(T)+4)
m.T0[U].(func(*base.Module,int32))(m,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
c:e=0
v= *_i32(a,uint32(c)+4)
if e<v{goto s
}
f=e
t:if f!=0{goto u
}
v:af= *_i32(a,uint32(l0)+144)
if af!=0{goto c
}
goto j
s:X= *_i32(a,uint32(c)+12)
Y= *_i32(a,uint32(0+X))
w=v-1
if w!=0{goto w
}
D=w
x: *_i32(a,uint32(c)+4)=D
f=Y
goto t
w:j=e
x=e
y:Z= *_i32(a,uint32(c)+12)
y=Z+j
z=4
aa= *_i32(a,uint32(y+z))
*_i32(a,uint32(y))=aa
A=1
B=x+A
ab= *_i32(a,uint32(c)+4)
C=ab-A
if B<C{j=j+z
x=B
goto y
}
D=C
goto x
u:ac= *_i32(a,uint32(f))
ad= *_i32(a,uint32(ac)+4)
m.T0[ad].(func(*base.Module,int32))(m,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto v
k:Fn35245(m,E)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto d
goto d
}
func Fn34137(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,f,k,b,l,g,n,o,p,q,e,r,s,c,t int32
var h,i,u,v,w,x,y,z,A,B,C,D int32
_,_,_,_=u,w,z,B
j=m.G0
d=j-144
m.G0=d
f=Fn34278(m,220)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!=0{goto c
}
d:m.G0=d+144
return f
a:return 0
c: *_i32(a,uint32(d)+76)=25893310
b=d+80
l=8
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(d+76))
if g==0{goto e
}
o=int32(*_u16(a,uint32(g+6)))
if o!=0{goto f
}
q=104
*_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(q)
*_i32(a,uint32(b)+12)=4
b:e=d+12
r=59
*_u16(a,uint32(e)+6)=uint16(r)
s=34
*_u16(a,uint32(e)+4)=uint16(s)
*_i32(a,uint32(e))=26254004
c=Fn34166(m,f,l0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=2
*_u16(a,uint32(c)+144)=uint16(h)
i=26254004
*_i32(a,uint32(c)+140)=i
*_u16(a,uint32(c)+80)=uint16(h)
*_i32(a,uint32(c)+76)=i
*_i32(a,uint32(c))=25893180
u=Fn35527(m,c+76,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35527(m,c+140,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+216)=0
y=1
*_u8(a,uint32(c)+212)=uint8(y)
*_i64(a,uint32(c)+204)=4294967312
z=Fn35521(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35521(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(d)+76)
*_i32(a,uint32(d)+8)=D
goto d
e:n=2
*_u16(a,uint32(b)+4)=uint16(n)
goto b
f:p=1
*_u16(a,uint32(b)+4)=uint16(p)
*_i64(a,uint32(b)+12)=0
goto b
}
func Fn34138(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,f,k,b,l,g,n,o,p,q,e,r,s,c,t int32
var h,i,u,v,w,x,y,z,A,B,C,D int32
_,_,_,_=u,w,z,B
j=m.G0
d=j-144
m.G0=d
f=Fn34278(m,220)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!=0{goto c
}
d:m.G0=d+144
return f
a:return 0
c: *_i32(a,uint32(d)+76)=25893318
b=d+80
l=8
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(d+76))
if g==0{goto e
}
o=int32(*_u16(a,uint32(g+4)))
if o!=0{goto f
}
q=72
*_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(q)
*_i32(a,uint32(b)+12)=3
b:e=d+12
r=59
*_u16(a,uint32(e)+6)=uint16(r)
s=34
*_u16(a,uint32(e)+4)=uint16(s)
*_i32(a,uint32(e))=26254004
c=Fn34166(m,f,l0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=2
*_u16(a,uint32(c)+144)=uint16(h)
i=26254004
*_i32(a,uint32(c)+140)=i
*_u16(a,uint32(c)+80)=uint16(h)
*_i32(a,uint32(c)+76)=i
*_i32(a,uint32(c))=25893180
u=Fn35527(m,c+76,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35527(m,c+140,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+216)=0
y=1
*_u8(a,uint32(c)+212)=uint8(y)
*_i64(a,uint32(c)+204)=4294967306
z=Fn35521(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35521(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(d)+76)
*_i32(a,uint32(d)+8)=D
goto d
e:n=2
*_u16(a,uint32(b)+4)=uint16(n)
goto b
f:p=1
*_u16(a,uint32(b)+4)=uint16(p)
*_i64(a,uint32(b)+12)=0
goto b
}
func Fn34139(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,f,k,b,l,g,n,o,p,q,e,r,s,c,t int32
var h,i,u,v,w,x,y,z,A,B,C,D int32
_,_,_,_=u,w,z,B
j=m.G0
d=j-144
m.G0=d
f=Fn34278(m,220)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f!=0{goto c
}
d:m.G0=d+144
return f
a:return 0
c: *_i32(a,uint32(d)+76)=25893324
b=d+80
l=8
*_u16(a,uint32(b)+4)=uint16(l)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(d+76))
if g==0{goto e
}
o=int32(*_u16(a,uint32(g+6)))
if o!=0{goto f
}
q=104
*_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(q)
*_i32(a,uint32(b)+12)=4
b:e=d+12
r=125
*_u16(a,uint32(e)+6)=uint16(r)
s=34
*_u16(a,uint32(e)+4)=uint16(s)
*_i32(a,uint32(e))=26254004
c=Fn34166(m,f,l0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=2
*_u16(a,uint32(c)+144)=uint16(h)
i=26254004
*_i32(a,uint32(c)+140)=i
*_u16(a,uint32(c)+80)=uint16(h)
*_i32(a,uint32(c)+76)=i
*_i32(a,uint32(c))=25893180
u=Fn35527(m,c+76,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35527(m,c+140,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+216)=0
y=1
*_u8(a,uint32(c)+212)=uint8(y)
*_i64(a,uint32(c)+204)=4294967312
z=Fn35521(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35521(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(d)+76)
*_i32(a,uint32(d)+8)=D
goto d
e:n=2
*_u16(a,uint32(b)+4)=uint16(n)
goto b
f:p=1
*_u16(a,uint32(b)+4)=uint16(p)
*_i64(a,uint32(b)+12)=0
goto b
}
func Fn34243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,b,l,r,e,s,t,f,d,g,h,n,o,p,q int32
var c,u,v,i int32
j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(k+l1<<3))
if 0<=b{goto b
}
e= *_i32(a,uint32(j))
s=int32(*_u8(a,uint32(e+(b^-1))))
t=int32(*_u8(a,uint32(e-b)))
f=e
d=s<<8|t
c:g=l3+1
if g<d{goto d
}
h=g
e:if d<=g{i=h
goto a
}
n=31
o=b>>(uint(n)%32)
p= *_i32(a,uint32(k+l2<<3))
q=p>>(uint(n)%32)
c=l3+2
f:u=int32(*_u8(a,uint32(c+(f+(b^o-o)))))
v=int32(*_u8(a,uint32(c+(f+(p^q-q)))))
if u==v{goto g
}
i=c-1
a:return i
b:l= *_i32(a,uint32(j))
r=int32(*_u8(a,uint32(l+b)))
f=l
d=r
goto c
d:h=d
goto e
g:if base.B2i32(d<=c)==0{c=c+1
goto f
}
i=h
goto a
}
func Fn34435(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,d,j,k,l,n,e,f,b,g,o,p,q,c int32
_=l
h= *_i32(a,uint32(l2))
if 0<h{c= -1
goto b
}
i=int32(*_u8(a,uint32(l0)+104))
if i==1{goto c
}
d=Fn35250(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{c=d
goto b
}
k= *_i32(a,uint32(l0)+52)
l=Fn34273(m,k,0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e= *_i32(a,uint32(l0)+52)
f= *_i32(a,uint32(e)+52)
b=0
d:g=b+2
o=int32(*_u16(a,uint32(l1+b)))
if o!=0{b=g
goto d
}
Fn34277(m,e,l1,(g-2)>>1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn35256(m,l0,l1,f,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=f
b:return c
c: *_i32(a,uint32(l2))=30
return-1
a:return 0
}
func Fn34489(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,e,q,b,r,i,s,t,L,u,j,v,w,d,x,k int32
var N,y,l,O,z,f,A,B,n,C,P,o,D,E,F,p int32
var G,g,Q,H,I,h,c,R,S,T,U,V,J,W,X int32
_,_,_=S,U,W
K=m.G0
e=K-16
m.G0=e
q=l1
d:b=q
r= -1
e:i=int32(*_i16(a,uint32(l0)+4))
s=i>>5
t=39
if b<0{goto f
}
u= *_i32(a,uint32(l0)+8)
if i<0{goto g
}
j=s
h:if b<j{goto i
}
v=j
j:w=u
d=v
k:if i<0{goto l
}
x=s
m:k=x-d
N= *_i32(a,uint32(l0)+16)
y=int32(*_u16(a,uint32(l0)+4))
if y&2!=0{goto n
}
l=N
o:O= *_i32(a,uint32(l0)+8)
z=base.I32_extend16_s(y)
if z<0{goto p
}
f=z>>5
q:if d<f{goto r
}
A=f
s:B=0
if B<=d{goto t
}
n=B
u:C=0
P=m.G0
o=P-16
m.G0=o
*_u16(a,uint32(o)+14)=uint16(t)
D=f-n
if k<D{goto v
}
E=D
w:F=0
if F<=k{goto x
}
p=F
y:if p<=0{h=C
goto a
}
G=p<<1
g=l+n<<1
z:Q=int32(*_u16(a,uint32(g)))
if t==Q{goto A
}
H=2
I=G-H
if I!=0{G=I
g=g+H
goto z
}
h=C
a:m.G0=o+16
if h!=0{goto B
}
c= -1
C:if c<0{goto b
}
if l2<=c{goto b
}
if c==r{goto D
}
U=Fn35560(m,l3,l0,b,c-b)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
J=c+1
b=J
r=J
goto e
E:W=Fn35560(m,l3,l0,b,l2-b)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
m.G0=e+16
return
b:goto E
f:L= *_i32(a,uint32(l0)+8)
w=L
d=0
goto k
g:j=u
goto h
i:v=b
goto j
l:x=w
goto m
n:l=l0+6
goto o
p:f=O
goto q
r:A=d
goto s
t:n=A
goto u
v:E=k
goto w
x:p=E
goto y
A:h=g
goto a
B:c=(h-l)>>1
goto C
D:R=39
*_u16(a,uint32(e)+14)=uint16(R)
S=Fn35502(m,l3,e+14,0,1)
a=m.M
T=m.ExcPending
if T==0{q=b+1
goto d
}
c:return
}
func Fn34676(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,e,K,L,N,O,l,P,Q,n,c,b,f,d int32
var u,v,g,w,x,h,i,y,z,A,B,C,o,R,j,p int32
var D,E,q,S,r,T,U,V,k,W,s,t,X,Y,Z,aa int32
var ab,ac,ad,ae,F int32
var G,af int64
_,_,_=N,R,ad
H=m.G0
I=m.G4
if H-I<65536{goto g
}
J=m.G0
e=J-16
m.G0=e
if l1<0{goto h
}
l=l0+112
G=base.I64_extend_i32_u(l1)
Fn35793(m,l,G)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
af=Fn35792(m,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
*_i32(a,uint32(e)+12)=n
c= *_i32(a,uint32(l0)+240)
b=base.I32_wrap_i64(af)
f=c+24
d= *_i32(a,uint32(c)+8)
u=f+d<<2
v= *_i32(a,uint32(u))
if b<v{r=n
goto b
}
g= *_i32(a,uint32(c)+12)
w=f+g<<2
x= *_i32(a,uint32(w))
if x<b{r=n
goto b
}
if b==v{goto i
}
if b!=x{goto j
}
*_i32(a,uint32(c)+20)=g
q=w
c:S= *_i32(a,uint32(q))
*_i32(a,uint32(c)+16)=S
r=1
b:if r==0{goto k
}
d:k= *_i32(a,uint32(l0)+240)
W=0
s= *_i32(a,uint32(k)+4)
t= *_i32(a,uint32(k)+16)
*_i32(a,uint32(s)+232)=t
*_u8(a,uint32(s)+288)=uint8(W)
X= *_i32(a,uint32(k)+20)
Y=int32(*_u16(a,uint32(k+X<<1+536)))
*_i32(a,uint32(s)+236)=Y
if l1<=b{goto e
}
if l1!=t{goto e
}
Z=Fn35796(m,l,G)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z== -1{goto f
}
e:if l1==t{F=1
goto l
}
m:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+52)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:F=0
l:m.G0=e+16
return F
g:base.Wasm_trap_unreachable()
for{}
h:K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+40)
N=m.T0[L].(func(*base.Module,int32)int32)(m,l0)
a=m.M
O=m.ExcPending
if O==0{goto f
}
a:return 0
i: *_i32(a,uint32(c)+20)=d
q=u
goto c
j:if d!=g{goto n
}
D=d
o:E=(D-1)&127
*_i32(a,uint32(c)+20)=E
q=f+E<<2
goto c
n:h=d
i=g
p:if i<h{goto q
}
y=0
r:z=2
A=base.I32_div_s(h+i+y,z)
B=127
C=A&B
o= *_i32(a,uint32(f+C<<(uint(z)%32)))
R=base.B2i32(b<o)
if b<o{goto s
}
j=(A+1)&B
t:if b<o{goto u
}
p=i
v:if j!=p{h=j
i=p
goto p
}
D=j
goto o
q:y=128
goto r
s:j=h
goto t
u:p=C
goto v
k:T= *_i32(a,uint32(l0)+240)
U=Fn34693(m,T,b,e+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto m
}
goto d
goto d
}
func Fn35439(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,l,e,f,g,c,h,n,o,p,q,i,r,j,s int32
var t,k,u int32
d=1114113
if d<=l1{goto e
}
b=l1
f:l= *_i32(a,uint32(l0)+32)
if l<b{goto g
}
h:return 1
e:b=d
goto f
g:if l1<=24{c=b+25
goto b
}
if uint32(l1)<=2500{c=b*5
goto b
}
e=1114113
f=b<<1
if uint32(e)<=uint32(f){goto i
}
g=f
j:c=g
b:h=Fn34278(m,c<<2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if h==0{goto k
}
k= *_i32(a,uint32(l0)+28)
if k!=l0+52{goto l
}
c: *_i32(a,uint32(l0)+32)=c
*_i32(a,uint32(l0)+28)=h
goto h
i:g=e
goto j
a:return 0
k:o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+48)
if o|p!=0{goto d
}
q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(q))=1114112
*_i32(a,uint32(l0)+16)=1
i= *_i32(a,uint32(l0)+36)
if i!=0{goto m
}
n:j= *_i32(a,uint32(l0)+44)
if j==0{goto d
}
Fn35875(m,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d:t=1
*_u8(a,uint32(l0)+20)=uint8(t)
return 0
m:Fn34280(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto n
l:Fn34280(m,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
goto c
}
func Fn35512(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,b,f,F,G,j,H,g,k,h,i,l,I,n,o int32
var p,q,r,s,t,c,d,u,J,v,K,w,L,x,N,e int32
var O,P,Q,R,y,z,S,T,U,A,B,C,V,W,X int32
D=2
*_u16(a,uint32(l0)+4)=uint16(D)
*_i32(a,uint32(l0))=26254004
if l1!=0{goto d
}
e:return l0
d:if l2<0{goto f
}
b=l2
g:f=0
F=Fn35509(m,l0,b,b,f,f,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=int32(*_u16(a,uint32(l0)+4))
if F!=0{goto h
}
if j&4==0{goto b
}
U= *_i32(a,uint32(l0)+16)
A=U-4
B= *_i32(a,uint32(A))
C=1
*_i32(a,uint32(A))=B-C
if B!=C{goto b
}
V= *_i32(a,uint32(l0)+16)
Fn34280(m,V-4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:X=1
*_u16(a,uint32(l0)+4)=uint16(X)
*_i64(a,uint32(l0)+12)=0
goto e
f:E=Fn37997(m,l1)
a=m.M
b=E
goto g
a:return 0
h:H= *_i32(a,uint32(l0)+16)
if j&2!=0{goto i
}
g=H
j:if b<=0{goto c
}
k=b&7
if k==0{goto k
}
h=l1
i=g
l=k
l:I=int32(*_u8(a,uint32(h)))
*_u16(a,uint32(i))=uint16(I)
n=i+2
o=1
p=h+o
q=l-o
if q!=0{h=p
i=n
l=q
goto l
}
r=p
s=n
t=b& -8
m:if uint32(b)<8{goto c
}
c=r
d=s
u=t+8
n:J=int32(*_u8(a,uint32(c)))
*_u16(a,uint32(d))=uint16(J)
v=2
K=int32(*_u8(a,uint32(c+1)))
*_u16(a,uint32(d+v))=uint16(K)
w=4
L=int32(*_u8(a,uint32(c+v)))
*_u16(a,uint32(d+w))=uint16(L)
x=6
N=int32(*_u8(a,uint32(c+3)))
*_u16(a,uint32(d+x))=uint16(N)
e=8
O=int32(*_u8(a,uint32(c+w)))
*_u16(a,uint32(d+e))=uint16(O)
P=int32(*_u8(a,uint32(c+5)))
*_u16(a,uint32(d+10))=uint16(P)
Q=int32(*_u8(a,uint32(c+x)))
*_u16(a,uint32(d+12))=uint16(Q)
R=int32(*_u8(a,uint32(c+7)))
*_u16(a,uint32(d+14))=uint16(R)
y=u-e
if e<y{c=c+e
d=d+16
u=y
goto n
}
c:z=int32(*_u16(a,uint32(l0)+4))
if b<=1023{goto o
}
*_i32(a,uint32(l0)+8)=b
T=z|65504
*_u16(a,uint32(l0)+4)=uint16(T)
return l0
i:g=l0+6
goto j
k:r=l1
s=g
t=b
goto m
o:S=z&31|b<<5
*_u16(a,uint32(l0)+4)=uint16(S)
return l0
}
func Fn35546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,C,j,e,k,b,c,D,l,n,f,o,p,q,r,s int32
var E,t,u,F,v,d,w,x,g,h,y,z,A,B,G,H int32
_=G
i=0
if i<=l1{C= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<0{e=C
}else{e=j>>5
}
if l1<e{k=l1
}else{k=e
}
b=k
}else{b=i
}
c=int32(*_i16(a,uint32(l0)+4))
if l2<0{D= *_i32(a,uint32(l0)+8)
p=c>>5
q=D
r=0
}else{l= *_i32(a,uint32(l0)+8)
n=c>>5
if c<0{f=l
}else{f=n
}
if l2<f{o=l2
}else{o=f
}
p=n
q=l
r=o
}
s=0
E= *_i32(a,uint32(l3)+8)
t=int32(*_i16(a,uint32(l3)+4))
if t<s{u=E
}else{u=t>>5
}
F= *_i32(a,uint32(l0)+16)
if c&2!=0{v=l0+6
}else{v=F
}
if c<0{d=q
}else{d=p
}
if b<d{w=b
}else{w=d
}
x=0
if x<=b{g=w
}else{g=x
}
h=r-b
y=d-g
if h<y{z=h
}else{z=y
}
A=0
if A<=h{B=z
}else{B=A
}
G=Fn35518(m,l3,s,u,v,g,B)
a=m.M
H=m.ExcPending
if H!=0{return
}
return
}
func Fn35793(m*base.Module,l0 int32,l1 int64){a:=m.M
var e,g,h int64
var i,j,k,l,n,f,o,p,q,r,s,c,b,t,u,v int32
var w,x,y,z,d,A,B int32
_,_=k,y
e= *_i64(a,uint32(l0)+32)
if e<=l1{goto d
}
e:i= *_i32(a,uint32(l0)+52)
j= *_i32(a,uint32(i)+24)
k=m.T0[j].(func(*base.Module,int32,int64,int32)int32)(m,l0,l1,1)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *_i32(a,uint32(l0)+40)
b=n
f:t= *_i32(a,uint32(l0)+44)
if t<=b{goto a
}
u= *_i32(a,uint32(l0)+48)
v=int32(*_u16(a,uint32(u+b<<1)))
if v&64512!=56320{goto a
}
if b==0{goto g
}
c:d= *_i32(a,uint32(l0)+40)
if d<=0{goto a
}
A= *_i32(a,uint32(l0)+48)
B=int32(*_u16(a,uint32(A+d<<1-2)))
if B&64512!=55296{goto a
}
*_i32(a,uint32(l0)+40)=d-1
a:return
h:f=base.I32_wrap_i64(l1-e)
o= *_i32(a,uint32(l0)+28)
if o<f{goto i
}
c=f
j: *_i32(a,uint32(l0)+40)=c
b=c
goto f
d:g= *_i64(a,uint32(l0)+16)
if l1<g{goto h
}
goto e
b:return
i:p= *_i32(a,uint32(l0)+52)
q= *_i32(a,uint32(p)+44)
r=m.T0[q].(func(*base.Module,int32,int64)int32)(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=r
goto j
g:h= *_i64(a,uint32(l0)+32)
w= *_i32(a,uint32(l0)+52)
x= *_i32(a,uint32(w)+24)
y=m.T0[x].(func(*base.Module,int32,int64,int32)int32)(m,l0,h,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto c
goto c
}
func Fn35972(m*base.Module,l0 int32){a:=m.M
var g,b,h,i,j,k,c,d,l,e,n,f,o,p,q int32
g=m.G0
b=g-16
m.G0=b
h=int32(*(*uint8)(unsafe.Add(a,_consts[226])))
if h&1!=0{goto b
}
c:c= *_i32(a,uint32(l0)+8)
if 0<c{goto d
}
d= *_i32(a,uint32(l0)+44)
if d!=0{goto e
}
f:e= *_i32(a,uint32(l0)+36)
if e!=0{goto g
}
h:f= *_i32(a,uint32(l0)+40)
if f!=0{goto i
}
j:Fn36083(m,l0,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
k:m.G0=b+16
return
b:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=l0
Fn36001(m,1,9770488,b)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
l:Fn37790(m,9426581,9121030,994,8461779)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if c!=1{goto l
}
*_i32(a,uint32(l0)+8)= -1
goto k
e:Fn36070(m,d,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto f
g:Fn36083(m,e,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
goto h
i:Fn36083(m,f,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto j
}
func Fn36040(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,s,b,t,h,u,n,v,w,i,d,x,o,k,y,p int32
var e,f,z,A,B,C,D,E,F,c,G,q,H,I,J,K int32
var r,l,L,N,g int32
j=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l1))
if uint32(t)<64{g=j
goto b
}
if l2!=0{goto f
}
d=0
if l0==d{e=d
goto c
}
x= *_i32(a,uint32(l0))
if x!=0{e=d
goto c
}
o= *_i32(a,uint32(l0)+1896)
if o==0{e=d
goto c
}
k= *_i32(a,uint32(o)+672)
if k==0{e=d
goto c
}
y=Fn16428(m,k)
a=m.M
if y!=0{goto g
}
p=0
h:e=p
c:f=e
i:if f==0{g=j
goto b
}
z=Fn20030(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn19074(m,z,b+8,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{g=j
goto b
}
D= *_i32(a,uint32(b)+8)
E=Fn19057(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=Fn18477(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{goto d
}
if c==24237676{goto d
}
if c==24267620{goto d
}
if c==24267732{goto d
}
if c!=24236220{q=c
goto j
}
d:q=24236444
j:H= *_i32(a,uint32(l1)+4)
I=Fn19956(m,f,q,H,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto k
}
r=0
*_i32(a,uint32(b)+12)=r
l=r
l: *_i32(a,uint32(l1))=l
if l2!=0{g=l
goto b
}
Fn20024(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+12)
g=N
b:m.G0=b+16
return g
f:h=0
if l0==h{i=h
goto e
}
u= *_i32(a,uint32(l0))
if u!=0{i=h
goto e
}
n= *_i32(a,uint32(l0)+1784)
if n==0{i=h
goto e
}
v= *_i32(a,uint32(n))
w= *_i32(a,uint32(v))
i=w
e:f=i
goto i
g:p=k
goto h
a:return 0
k:K= *_i32(a,uint32(b)+12)
l=K
goto l
}
func Fn36060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,k,b,c,e,l,n,i,j,o,p,d,q,f,r,g int32
var s,t int32
h=Fn36056(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if h!= -1{goto d
}
e: *_i32(a,uint32(l1)+4)=0
return-1
a:if l2&1==0{g=b
goto c
}
p= *_i32(a,uint32(l0)+40)
d=Fn36085(m,c+1,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l1)+4)=d
if d==0{goto f
}
f= *_i32(a,uint32(l1))
if f==0{goto g
}
if f!=0{goto h
}
i:r= *_i32(a,uint32(l1)+4)
g=r
c:if l2&2==0{goto j
}
k:return h
b:return 0
d:b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1))
e=b+c
*_i32(a,uint32(l0)+24)=e
l= *_i32(a,uint32(l0)+28)
if uint32(e)<uint32(l){goto l
}
i= -1
m: *_i32(a,uint32(l0)+8)=i
if l2&4==0{goto a
}
if c==0{goto a
}
j=0
o=Fn37982(m,b,j,c-1)
a=m.M
if o==j{goto a
}
goto e
l:n=int32(*_u8(a,uint32(e)))
i=n
goto m
f:return-1
g:g=d
goto c
h:base.MemoryCopy(m,d,b,f)
goto i
j:s= *_i32(a,uint32(l1))
t=0
*_u8(a,uint32(g+s))=uint8(t)
goto k
}
func Fn36288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,l,c,n,o,f,p,q,r,s,t,g,h,G,u int32
var v,w,x,y,i,b,z,A,H,d,I,B,J,C,K,D int32
var E,F,j int32
e=int32(*_u8(a,uint32(l0)))
k= *_i32(a,uint32(e<<2)+uint32(_consts[227]))
l=l1-l0
if k<l{c=k
}else{c=l
}
if c<2{j=e
}else{n= -1
o=int32(int64(n<<(uint(7-c)%32))^int64(n))&e
f=c-1
p=f&3
if p!=0{q=l0
r=f
s=o
t=p
for{g=1
h=q+g
G=int32(*_u8(a,uint32(h)))
u=G&63|s<<6
v=r-g
w=t-g
if w!=0{q=h
r=v
s=u
t=w
continue
}
break
break
}
x=h
y=v
i=u
}else{x=l0
y=f
i=o
}
if uint32(c-2)<3{j=i
}else{b=x+4
z=y
A=i
for{H=int32(*_u8(a,uint32(b)))
d=63
I=int32(*_u8(a,uint32(b-2)))
B=12
J=int32(*_u8(a,uint32(b-3)))
C=6
K=int32(*_u8(a,uint32(b-1)))
D=H&d|((I&d|(A<<(uint(B)%32)|J&d<<(uint(C)%32)))<<(uint(B)%32)|K&d<<(uint(C)%32))
E=4
F=z-E
if F!=0{b=b+E
z=F
A=D
continue
}
break
break
}
j=D
}
}
return j
}
func Fn36339(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,g,l,h,n,i,o,j,p,f,k,a int32
b=0
if uint32(l0)<uint32(l1){goto c
}
d:a=1
a:return a
c:c=l0
e:e=int32(*(*int8)(unsafe.Add(d,uint32(c))))
if 0<=e{f=1
goto b
}
if 4294967201<=uint32(e){goto f
}
switch e&255-142{case 0:goto g
case 1:goto h
default:a=b
goto a
}
i:goto d
b:k=f+c
if uint32(k)<uint32(l1){c=k
goto e
}
goto i
f:if e== -1{a=b
goto a
}
g=c+1
if uint32(l1)<=uint32(g){a=b
goto a
}
l=int32(*(*uint8)(unsafe.Add(d,uint32(g))))
if uint32((l+1)&255)<162{a=b
goto a
}
f=2
goto b
h:i=c+1
if uint32(l1)<=uint32(i){a=b
goto a
}
o=int32(*(*uint8)(unsafe.Add(d,uint32(i))))
if uint32((o+1)&255)<162{a=b
goto a
}
j=c+2
if uint32(l1)<=uint32(j){a=b
goto a
}
p=int32(*(*uint8)(unsafe.Add(d,uint32(j))))
if uint32((p+1)&255)<162{a=b
goto a
}
f=3
goto b
g:h=c+1
if uint32(l1)<=uint32(h){a=b
goto a
}
n=int32(*(*uint8)(unsafe.Add(d,uint32(h))))
if uint32((n+32)&255)<193{a=b
goto a
}
f=2
goto b
}
func Fn36441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,g,e,h,c,i int32
var f,j,b int64
d= *_i32(a,uint32(l2))
switch d{case 0,15,21,22,23,24,25,32:goto b
default:c=d
}
c:f= -1
switch c{case 0,9,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto d
default:b=f
}
a: *_i64(a,uint32(l3))=b
return
b:if l1==0{b= -1
goto a
}
g= *_i32(a,uint32(l0)+128)
e=Fn36534(m,l0,g+128)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l2))=e
c=e
goto c
}
return
d:switch c{case 0,15,21,22,23,24,25,32,42:default:b=f
goto a
}
i= *_i32(a,uint32(l0)+128)
j= *_i64(a,uint32(i)+184)
b=j
goto a
}
func Fn36637(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,e,f,g,c,p,h,q,r,i,j,s,t,u,k int32
var v,w,d,l,x,n int32
if l0==0{goto e
}
if l1==0{goto b
}
o= *_i32(a,uint32(l0)+320)
if o!=0{goto b
}
b=l0+884
if b!=0{goto f
}
c: *_i32(a,uint32(l0)+896)=0
b:q= *_i32(a,uint32(l0)+256)
if q!=0{goto g
}
i= *_i32(a,uint32(l0)+276)
j= *_i32(a,uint32(l0)+260)
if j!=0{goto h
}
if i!=0{n=1
goto d
}
t= *_i32(a,uint32(l0)+840)
Fn36628(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
*_u8(a,uint32(l0)+844)=uint8(k)
*_i32(a,uint32(l0)+840)=k
v= *_i32(a,uint32(l0)+848)
Fn36628(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
*_i32(a,uint32(l0)+284)=d
*_u16(a,uint32(l0)+280)=uint16(d)
*_i32(a,uint32(l0)+848)=d
return 1
e:return 0
f:e= *_i32(a,uint32(b))
if e!=26626304{goto i
}
g=256
c=Fn38022(m,g)
a=m.M
*_i32(a,uint32(b))=c
if c==0{goto j
}
p=0
*_u8(a,uint32(c))=uint8(p)
h=g
k: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=h
goto c
i:f=0
*_i32(a,uint32(b)+4)=f
*_u8(a,uint32(e))=uint8(f)
goto c
j: *_i32(a,uint32(b))=26626304
h=0
goto k
g:Fn36713(m,l0,8654374,0)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
d:return n
l:if 2<uint32(j-4){goto m
}
l=0
Fn36713(m,l0,9168656,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=l
goto d
h:if i!=0{goto l
}
Fn36713(m,l0,8544467,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
m:return 1
}
func Fn36704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,b,e,f,o,g,h,p,q,d,i,r,s,j,k,l int32
var c int32
n=m.G0
b=n-16
m.G0=b
switch l1-2{case 0:goto c
default:case 2:goto d
}
*_i32(a,uint32(b))=l1
Fn36630(m,l2+228,8495551,b)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
c= -1
a:m.G0=b+16
return c
b: *_i32(a,uint32(l0))=l
c=0
goto a
f:s= *_i32(a,uint32(l2)+792)
j=int32(*_u16(a,uint32(s+e)))
*_i32(a,uint32(l2)+804)=f
k=8
l=(j<<(uint(k)%32)|int32(uint32(j)>>(uint(k)%32)))&65535
goto b
d:g= *_i32(a,uint32(l2)+804)
h=g+4
p= *_i32(a,uint32(l2)+808)
if p<h{c= -1
goto a
}
q= *_i32(a,uint32(l2)+792)
d= *_i32(a,uint32(q+g))
*_i32(a,uint32(l2)+804)=h
i=8
l=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(d,i)
goto b
c:e= *_i32(a,uint32(l2)+804)
f=e+2
o= *_i32(a,uint32(l2)+808)
if f<=o{goto f
}
c= -1
goto a
e:return 0
}
func Fn36705(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,h,D,f,i,q,b,E,r,F,k,s,c,G,t,u int32
var l,H,I,v,J,K,L,g,j,w,d,N,x,O,n,y int32
var e,P,z,A,o,Q,R,B,S,T,p int32
C=m.G0
h=C-16
m.G0=h
switch l1-2{case 0:goto i
default:case 2:goto j
}
*_i32(a,uint32(h))=l1
Fn36630(m,l2+228,8495498,h)
a=m.M
T=m.ExcPending
if T!=0{goto k
}
e:p= -1
f:m.G0=h+16
return p
j:L= *_i32(a,uint32(l2)+828)
g=L+4
j= *_i32(a,uint32(l2)+816)
if uint32(j)<uint32(g){goto l
}
A=0
m:o=A
g:if o!=0{goto e
}
Q= *_i32(a,uint32(l2)+812)
R= *_i32(a,uint32(l2)+828)
B=8
*_i32(a,uint32(Q+R))=int32(uint32((l0^base.I32_rotr(l0,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(l0,B)
S= *_i32(a,uint32(l2)+828)
*_i32(a,uint32(l2)+828)=S+4
p=0
goto f
i:D= *_i32(a,uint32(l2)+828)
f=D+2
i= *_i32(a,uint32(l2)+816)
if uint32(i)<uint32(f){goto n
}
u=0
o:l=u
h:if l!=0{goto e
}
H= *_i32(a,uint32(l2)+812)
I= *_i32(a,uint32(l2)+828)
v=8
J=l0<<(uint(v)%32)|int32(uint32(l0&65280)>>(uint(v)%32))
*_u16(a,uint32(H+I))=uint16(J)
K= *_i32(a,uint32(l2)+828)
*_i32(a,uint32(l2)+828)=K+2
p=0
goto f
n:q=i
p:b=q<<1
if 0<b{goto q
}
r:if uint32(b)<uint32(f){k=i
goto a
}
if b<=0{k=i
goto a
}
E= *_i32(a,uint32(l2)+812)
r=Fn38025(m,E,b)
a=m.M
if r==0{goto s
}
*_i32(a,uint32(l2)+816)=b
*_i32(a,uint32(l2)+812)=r
l=0
goto h
q:if uint32(b)<uint32(f){q=b
goto p
}
goto r
a:s=k
t:c=s- -8192
if 0<c{goto u
}
v:if uint32(c)<uint32(f){goto b
}
if c<=0{goto b
}
G= *_i32(a,uint32(l2)+812)
t=Fn38025(m,G,c)
a=m.M
if t==0{goto b
}
*_i32(a,uint32(l2)+816)=c
*_i32(a,uint32(l2)+812)=t
l=0
goto h
s:F= *_i32(a,uint32(l2)+816)
k=F
goto a
u:if uint32(c)<uint32(f){s=c
goto t
}
goto v
b:Fn36746(m,l2+884,9742989)
a=m.M
u= -1
goto o
l:w=j
w:d=w<<1
if 0<d{goto x
}
y:if uint32(d)<uint32(g){n=j
goto c
}
if d<=0{n=j
goto c
}
N= *_i32(a,uint32(l2)+812)
x=Fn38025(m,N,d)
a=m.M
if x==0{goto z
}
*_i32(a,uint32(l2)+816)=d
*_i32(a,uint32(l2)+812)=x
o=0
goto g
x:if uint32(d)<uint32(g){w=d
goto w
}
goto y
c:y=n
A:e=y- -8192
if 0<e{goto B
}
C:if uint32(e)<uint32(g){goto d
}
if e<=0{goto d
}
P= *_i32(a,uint32(l2)+812)
z=Fn38025(m,P,e)
a=m.M
if z==0{goto d
}
*_i32(a,uint32(l2)+816)=e
*_i32(a,uint32(l2)+812)=z
o=0
goto g
z:O= *_i32(a,uint32(l2)+816)
n=O
goto c
B:if uint32(e)<uint32(g){y=e
goto A
}
goto C
d:Fn36746(m,l2+884,9742989)
a=m.M
A= -1
goto m
k:return 0
}
func Fn36737(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,d,q,c,r,s,e,f,t,g,u,v,h,i int32
var w,x,y,z,A,B,C,D int32
var j,k,l,E,n,F,G int64
_,_,_,_,_=r,u,w,z,C
o=m.G0
b=o-256
m.G0=b
p=int32(*_u8(a,uint32(l0)+224))
if p&1==0{goto b
}
c:B= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=8905296
C=Fn36870(m,B,9773677,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.G0=b+256
return
b:d=b+240
q=m.G0
c=q-16
m.G0=c
if d!=0{goto d
}
e:m.G0=c+16
E= *_i64(a,uint32(b)+240)
*_i64(a,uint32(b)+232)=E
e=b+184
n= *_i64(a,uint32(b+232))
if 18310926899920143615<=uint64(n-67908586878892801){goto f
}
g: *(*int32)(unsafe.Add(a,_consts[11]))=61
g=0
h:u=Fn37822(m,b+48,128,9222809,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=b+48
i=Fn37997(m,h)
a=m.M
G= *_i64(a,uint32(b)+248)
*_u32(a,uint32(b)+32)=uint32(G)
w=Fn36868(m,i+h,128-i,8443168,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(b)+16)=b+48
z=Fn36870(m,y,9843688,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
d: *_i64(a,uint32(c)+8)=0
r=Fn37745(m,0,1000,c+8)
a=m.M
j= *_i64(a,uint32(c)+8)
k=1000000000
l=base.I64_div_u_s(j,k)
*_i64(a,uint32(d))=l
s=base.I32_div_u_s(base.I32_wrap_i64(j-l*k),int32(1000))
*_i64(a,uint32(d)+8)=base.I64_extend_i32_u(s)
goto e
f:f=0
Fn37816(m,b+216,b+220,f,b+224)
a=m.M
F=int64(*_i32(a,uint32(e)+36))
t=Fn37813(m,n+F,e)
a=m.M
if f<=t{g=e
goto h
}
goto g
a:return
}
func Fn36770(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,p,d,h,i,j,q,e,r,f,c,s,b,k int32
var t,g,u int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l0)+856)
d= *_i32(a,uint32(p)+8)
h= *_i32(a,uint32(d)+8)
if h==0{goto f
}
i=l0+672
j=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,i)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
switch j{case 0:b=9058341
goto a
default:case 3:goto g
}
s= *_i32(a,uint32(i))
if s!= -1{g=j
goto c
}
b=8853595
a:k=0
Fn36713(m,l0,b,k)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
g=k
c:u=m.G0
m.G0=u+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:b=8812445
goto a
b:return 0
g:e= *_i32(a,uint32(d)+16)
if e==0{goto h
}
r=Fn37997(m,e)
a=m.M
f=r+1
c=Fn38022(m,f)
a=m.M
if c==0{goto d
}
if f==0{goto d
}
base.MemoryCopy(m,c,e,f)
d: *_i32(a,uint32(l0)+212)=c
if c!=0{g=3
goto c
}
b=8402340
goto a
h:b=8763865
goto a
}
func Fn36809(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var c,a,g,f,j,k,l,n,e,h,i,b int32
if l1<=0{b=l0
goto a
}
c=l1
a=l0
c:g=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
f=base.I32_extend8_s(g)
if 0<=f{goto d
}
switch g-142{case 0:goto e
case 1:goto f
default:}
if c==1{b=a
goto a
}
if 93<uint32((f+95)&255){b=a
goto a
}
n=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
if 93<uint32((n+95)&255){b=a
goto a
}
g:e=2
b:h=e+a
i=c-e
if 0<i{c=i
a=h
goto c
}
b=h
a:return b-l0
d:if f==0{b=a
goto a
}
e=1
goto b
f:if uint32(c)<3{b=a
goto a
}
k=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
if 93<uint32((k+95)&255){b=a
goto a
}
l=int32(*(*uint8)(unsafe.Add(d,uint32(a)+2)))
if 94<=uint32((l+95)&255){b=a
goto a
}
e=3
goto b
e:if c==1{b=a
goto a
}
j=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
if 193<=uint32((j+32)&255){goto g
}
b=a
goto a
}
func Fn36838(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,a,c,g,l,n,o,h,i,d,j,k,b int32
if l1<=0{b=l0
goto a
}
f=l1
a=l0
c:c=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
g=base.I32_extend8_s(c)
if 0<=g{goto d
}
if 4<=uint32(f){goto e
}
if f==1{b=a
goto a
}
f:if c==128{b=a
goto a
}
if c==255{b=a
goto a
}
h=2
i=int32(*(*int8)(unsafe.Add(e,uint32(a)+1)))
if i< -1{d=h
goto b
}
if uint32((i-127)&255)<193{b=a
goto a
}
d=h
b:j=d+a
k=f-d
if 0<k{f=k
a=j
goto c
}
b=j
a:return b-l0
d:if g==0{b=a
goto a
}
d=1
goto b
e:l=int32(*(*uint8)(unsafe.Add(e,uint32(a)+1)))
if 9<uint32((l-48)&255){goto f
}
if c==128{b=a
goto a
}
if c==255{b=a
goto a
}
n=int32(*(*uint8)(unsafe.Add(e,uint32(a)+2)))
if uint32((n+1)&255)<130{b=a
goto a
}
o=int32(*(*uint8)(unsafe.Add(e,uint32(a)+3)))
if 10<=uint32((o-48)&255){b=a
goto a
}
d=4
goto b
}
func Fn36944(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var k,l,b,T,U,V,W,n,X,Y,Z,o,h,aa,p,ab int32
var q,ac,ad,ae,af,r,c,s,t,i,u,v,d,w,x,y int32
var z,A,B,C,D,E,F,G,e,H,f,I,J,ag,K,L int32
var N,O,P int32
var g,ah,j,ai,aj,ak,Q,R,S,al int64
k=0
l=m.G0
b=(l-128)& -64
m.G0=b
g=0
*_i64(a,uint32(b)+20)=g
*_i64(a,uint32(b)+28)=g
*_i32(a,uint32(b)+36)=k
*_u8(a,uint32(b)+80)=uint8(k)
*_i64(a,uint32(b)+56)=g
T= *_i32(a,uint32(l3))
*_i32(a,uint32(b))=T&67108863
U= *_i32(a,uint32(l3+16))
*_i32(a,uint32(b)+40)=U
ah= *_i64(a,uint32(l3+20))
*_i64(a,uint32(b)+44)=ah
V= *_i32(a,uint32(l3+28))
*_i32(a,uint32(b)+52)=V
W= *_i32(a,uint32(l3+3))
*_i32(a,uint32(b)+4)=int32(uint32(W)>>2)&67108611
n=6
X= *_i32(a,uint32(l3+n))
*_i32(a,uint32(b)+8)=int32(uint32(X)>>4)&67092735
Y= *_i32(a,uint32(l3+9))
*_i32(a,uint32(b)+12)=int32(uint32(Y)>>(uint(n)%32))&66076671
Z= *_i32(a,uint32(l3+12))
*_i32(a,uint32(b)+16)=int32(uint32(Z)>>8)&1048575
Fn36945(m,b,l1,l2)
a=m.M
j= *_i64(a,uint32(b+56))
if j!=g{o=b- -64
h=base.I32_wrap_i64(j)
aa=1
*_u8(a,uint32(o+h))=uint8(aa)
if 15<uint64(j+1){}else{p=15-h
if p==0{}else{base.MemoryFill(m,b+h+65,int32(0),p)
}
}
ab=1
*_u8(a,uint32(b+80))=uint8(ab)
Fn36951(m,b,o,16)
a=m.M
}else{}
ai=int64(*_u32(a,uint32(b+52)))
aj=int64(*_u32(a,uint32(b+48)))
ak=int64(*_u32(a,uint32(b+44)))
q=20
ac= *_i32(a,uint32(b+q))
ad= *_i32(a,uint32(b+36))
ae= *_i32(a,uint32(b+32))
af= *_i32(a,uint32(b+28))
r= *_i32(a,uint32(b+24))
c=26
s=af+int32(uint32(r)>>(uint(c)%32))
t=ae+int32(uint32(s)>>(uint(c)%32))
i=ad+int32(uint32(t)>>(uint(c)%32))
u=5
v=ac+int32(uint32(i)>>(uint(c)%32))*u
d=67108863
w=v&d
x=w+u
y=r&d+int32(uint32(v)>>(uint(c)%32))
z=int32(uint32(x)>>(uint(c)%32))+y
A=s&d
B=int32(uint32(z)>>(uint(c)%32))+A
C=t&d
D=int32(uint32(B)>>(uint(c)%32))+C
E=int32(uint32(D)>>(uint(c)%32))+i&d
F=E-67108864
G=31
e=F>>(uint(G)%32)
H=int32(uint32(F)>>(uint(G)%32))-1
f=H&d
I=e&y|f&z
J=I<<(uint(c)%32)|(f&x|e&w)
ag= *_i32(a,uint32(b+40))
K=J+ag
*_i32(a,uint32(l0))=K
L=e&A|f&B
Q=base.I64_extend_i32_u(base.B2i32(uint32(K)<uint32(J)))+(ak+base.I64_extend_i32_u(int32(uint32(I)>>6)|L<<(uint(q)%32)))
*_u32(a,uint32(l0+4))=uint32(Q)
N=8
O=e&C|f&D
P=12
R=32
S=aj+base.I64_extend_i32_u(O<<14|int32(uint32(L)>>(uint(P)%32)))+int64(uint64(Q)>>(uint(R)%64))
*_u32(a,uint32(l0+N))=uint32(S)
al=ai+base.I64_extend_i32_u((H&E|e&i)<<(uint(N)%32)|int32(uint32(O)>>18))+int64(uint64(S)>>(uint(R)%64))
*_u32(a,uint32(l0+P))=uint32(al)
Fn37037(m,b,88)
a=m.M
m.G0=l
return 0
}
func Fn37201(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,e,u,h,b,v,G,i,H,j,k,l,n,w,I,x int32
var c,y,o,z,p,q,A,J,B,f,r,C,s,t,D,K int32
var E,g,L,N,O,d int32
F=m.G0
e=F-16
m.G0=e
u= -1
if l0==0{d=u
goto a
}
h= *_i32(a,uint32(l1)+36)
if h==0{d=u
goto a
}
b= *_i32(a,uint32(l1)+20)
if b==0{goto g
}
i= *_i32(a,uint32(b)+36)
if i==0{goto c
}
H= *_i32(a,uint32(b)+4)
if H!=1{goto c
}
if i!=h{goto h
}
i:y=1
o= *_i32(a,uint32(b)+8)
z=8515744
if o==z{goto j
}
if o==0{goto k
}
p=o
q=z
l:A=int32(*_u8(a,uint32(p)))
J=int32(*_u8(a,uint32(q)))
if A!=J{goto m
}
B=1
if A!=0{p=p+B
q=q+B
goto l
}
f=1
d:if f!=0{d=y
goto a
}
r= *_i32(a,uint32(b)+8)
C=8772739
if r==C{goto n
}
if r==0{goto o
}
s=r
t=C
p:D=int32(*_u8(a,uint32(s)))
K=int32(*_u8(a,uint32(t)))
if D!=K{goto q
}
E=1
if D!=0{s=s+E
t=t+E
goto p
}
g=1
e:if g!=0{d=y
goto a
}
c:if l2==0{goto f
}
L= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(e))=L
Fn37099(m,0,l0,l1,9728602,e)
a=m.M
N=m.ExcPending
if N!=0{goto r
}
s:O= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=O+1
f:d=0
a:m.G0=e+16
return d
g:if l2==0{goto f
}
v=0
Fn37099(m,v,l0,l1,9726195,v)
a=m.M
G=m.ExcPending
if G==0{goto s
}
r:return 0
h:j= *_i32(a,uint32(i)+8)
k= *_i32(a,uint32(h)+8)
if j==k{goto t
}
if j==0{goto u
}
if k==0{goto v
}
l=j
n=k
w:w=int32(*_u8(a,uint32(l)))
I=int32(*_u8(a,uint32(n)))
if w!=I{goto x
}
x=1
if w!=0{l=l+x
n=n+x
goto w
}
c=1
b:if c==0{goto c
}
goto i
t:c=1
goto b
u:c=0
goto b
v:c=0
goto b
x:c=0
goto b
j:f=1
goto d
k:f=0
goto d
m:f=0
goto d
n:g=1
goto e
o:g=0
goto e
q:g=0
goto e
}
func Fn37233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,c,d,g,b,h,e,i,j,k,l,n,o int32
var p,q,r int64
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
if l3==0{goto c
}
f= *_i32(a,uint32(l3)+92)
if f==0{goto c
}
c= *_i32(a,uint32(l3)+168)
if c!=0{goto d
}
c:d=0
Fn37099(m,l0,d,l2,9815238,d)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
a:return
d:b= *_i32(a,uint32(l0)+88)
h= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
p= *_i64(a,uint32(b)+56)
q= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(b)+56)=q
e= *_i32(a,uint32(l0)+244)
r= *_i64(a,uint32(b)+68)
i=Fn16247(m,c,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
*_i32(a,uint32(b)+4)=h
*_i64(a,uint32(b)+68)=r
*_i64(a,uint32(b)+56)=p
k= *_i32(a,uint32(l0)+244)
if k!=e{goto e
}
f:switch i+1{case 0:goto g
default:goto a
case 2:goto h
}
b:return
e:Fn37245(m,l0,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto f
h:n= *_i32(a,uint32(l2)+12)
Fn37243(m,l0,l1,n,0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
g: *_i32(a,uint32(l0)+92)=2
return
}
func Fn37539(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,d,e,o,p,q,r,s,t,b,u,v,f,c,w int32
var g,h int32
var i,j,k int64
l= *_i32(a,uint32(l0)+20)
if l!=0{goto a
}
n=int32(*_u8(a,uint32(l0)+12))
if n==0{*_i64(a,uint32(l2))=0
return 3
}
a:d=l0+16
*_i32(a,uint32(l0)+32)=l1
i=4294967295
j= *_i64(a,uint32(l2))
if uint64(i)<=uint64(j){goto b
}
k=j
c:e=base.I32_wrap_i64(k)
*_i32(a,uint32(l0)+36)=e
o=int32(*_u8(a,uint32(l0)+4))
if o==1{goto d
}
s=Fn15064(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
b=s
f:u= *_i32(a,uint32(l0)+36)
*_i64(a,uint32(l2))=base.I64_extend_i32_u(e-u)
switch b{case 0,1:goto g
default:case 3:h=0
goto h
case 4:goto i
}
c= *_i32(a,uint32(l0))
if uint32(b+7)<=9{goto j
}
g=20
k:if c!=0{goto l
}
m:h=2
h:return h
b:k=i
goto c
d:p=int32(*_u8(a,uint32(l0)+12))
q=Fn15058(m,d,p<<1&2)
a=m.M
r=m.ExcPending
if r==0{b=q
goto f
}
e:return 0
i:return 1
g:v= *_i32(a,uint32(l0)+20)
if v!=0{goto n
}
f=3
o:return f
n:f=0
goto o
j:w=int32(*_u8(a,uint32(b)+uint32(_consts[228])))
g=w
goto k
l: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=g
goto m
}
func Fn37547(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,h,e,i,p,q,r,s,b,t,f,c,j,g int32
var u int32
var k,d int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
if l0==0{goto d
}
k=0
*_i64(a,uint32(l0)+24)=k
*_i64(a,uint32(l0)+8)=k
h= *_i32(a,uint32(l0)+36)
if h==0{goto e
}
f=h
f:c=0
*_u8(a,uint32(f)+60)=uint8(c)
*_i32(a,uint32(f)+56)=c
j= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(j)+61)=uint8(c)
*_i32(a,uint32(j)+48)=c
g=c
a:u=m.G0
m.G0=u+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:g=11
goto a
e:e= *_i32(a,uint32(l0)+32)
if e==0{goto b
}
i= *_i32(a,uint32(e))
if i==0{goto b
}
p= *_i32(a,uint32(e)+8)
q=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,p,1,64)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
b=q
h: *_i32(a,uint32(l0)+36)=b
if b==0{goto i
}
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+8)= -1
t= *_i32(a,uint32(l0)+36)
f=t
goto f
b:s=Fn38022(m,64)
a=m.M
b=s
goto h
g:return 0
i:g=5
goto a
}
func Fn37591(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,e,j,k,l,b,g,f,c,n,h,q,o,i int32
var d int64
p=m.G0
e=p-16
*_i32(a,uint32(e)+12)=0
j=11
k= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(k){goto b
}
if l0<0{i=j
goto a
}
if l1!=0{goto c
}
b=e+12
d:g= *_i32(a,uint32(b))
if 8<uint32(g){i=j
goto a
}
d=int64(uint64(l0)>>(uint(base.I64_extend_i32_u(g*7))%64))
f=g+1
c=k
e:if uint64(d)<128{goto f
}
*_i32(a,uint32(b))=f
n=1
h=c+n
*_i32(a,uint32(l3))=h
q=base.I32_wrap_i64(d)|128
*_u8(a,uint32(l2+c))=uint8(q)
if h!=l4{d=int64(uint64(d)>>7)
f=f+n
c=h
goto e
}
if b==e+12{goto g
}
o=0
h:return o
b:if l1!=0{goto i
}
l=11
j:return l
i:l=10
goto j
a:return i
c:b=l1
goto d
f: *_i32(a,uint32(b))=f
*_i32(a,uint32(l3))=c+1
*_u8(a,uint32(l2+c))=uint8(d)
i=base.B2i32(b!=e+12)
goto a
g:o=11
goto h
}
func Fn37896(m*base.Module,l0 float64)float64{var i,d,U,v,w,V,a,F,W,j,X,Y,Z,r,aa,ab float64
var G,ac,ad,ae,H,k,e,af,x,y,ag,b,I,ah,l,ai float64
var aj,ak,s,al,am,J,an,ao,ap,K,g,f,aq,z,A,ar float64
var c,L,as,n,at,au,av,t,aw,ax,M,ay,az,aA,N,h float64
var u,aB float64
var B,O,P,Q int64
var C,aC,R,o,D,aD,S,p,E,aE,T,q int32
i=base.F64_abs(l0)
B=base.I64_reinterpret_f64(i)
if 4603122931675955200<=uint64(B){goto n
}
if 4598272728187797504<=uint64(B){goto o
}
if uint64(B)<4503599627370496{u=i
goto d
}
f=base.F64_mul(i,float64(-2))
Q=base.I64_reinterpret_f64(f)
E=base.I32_wrap_i64(int64(uint64(Q)>>32))&2147483647
if 1078159482<=uint32(E){goto p
}
if uint32(E)<1071001155{goto q
}
if 1072734897<uint32(E){goto e
}
if 0<=Q{goto r
}
T= -1
z=float64(-1.9082149292705877e-10)
A=base.F64_add(f,float64(0.6931471803691238))
f:ar=base.F64_sub(A,z)
c=ar
q=T
L=base.F64_sub(base.F64_sub(A,ar),z)
s:as=base.F64_mul(c,float64(0.5))
n=base.F64_mul(c,as)
at=base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
au=base.F64_sub(float64(3),base.F64_mul(at,as))
av=base.F64_mul(n,base.F64_div(base.F64_sub(at,au),base.F64_sub(float64(6),base.F64_mul(c,au))))
if q==0{goto t
}
t=base.F64_sub(base.F64_sub(base.F64_mul(c,base.F64_sub(av,L)),L),n)
switch q+1{case 0:goto u
default:case 2:goto v
}
ax=base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52)
if 57<=uint32(q){goto w
}
az=base.F64_reinterpret_i64(base.I64_extend_i32_u(q^1023)<<52)
if uint32(q)<=19{goto x
}
aA=base.F64_add(base.F64_sub(c,base.F64_add(t,az)),float64(1))
y:N=base.F64_mul(aA,ax)
g:h=N
a:u=base.F64_div(base.F64_neg(h),base.F64_add(h,float64(2)))
d:if base.I64_reinterpret_f64(l0)<0{goto z
}
aB=u
A:return aB
n:if 4626322721511309312<=uint64(B){goto B
}
d=base.F64_add(i,i)
O=base.I64_reinterpret_f64(d)
C=base.I32_wrap_i64(int64(uint64(O)>>32))&2147483647
if 1078159482<=uint32(C){goto C
}
if uint32(C)<1071001155{goto D
}
if 1072734897<uint32(C){goto h
}
if 0<=O{goto E
}
R= -1
v=float64(-1.9082149292705877e-10)
w=base.F64_add(d,float64(0.6931471803691238))
i:V=base.F64_sub(w,v)
a=V
o=R
F=base.F64_sub(base.F64_sub(w,V),v)
F:W=base.F64_mul(a,float64(0.5))
j=base.F64_mul(a,W)
X=base.F64_add(base.F64_mul(j,base.F64_add(base.F64_mul(j,base.F64_add(base.F64_mul(j,base.F64_add(base.F64_mul(j,base.F64_add(base.F64_mul(j,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
Y=base.F64_sub(float64(3),base.F64_mul(X,W))
Z=base.F64_mul(j,base.F64_div(base.F64_sub(X,Y),base.F64_sub(float64(6),base.F64_mul(a,Y))))
if o==0{goto G
}
r=base.F64_sub(base.F64_sub(base.F64_mul(a,base.F64_sub(Z,F)),F),j)
switch o+1{case 0:goto H
default:case 2:goto I
}
ab=base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023)<<52)
if 57<=uint32(o){goto J
}
ad=base.F64_reinterpret_i64(base.I64_extend_i32_u(o^1023)<<52)
if uint32(o)<=19{goto K
}
ae=base.F64_add(base.F64_sub(a,base.F64_add(r,ad)),float64(1))
L:H=base.F64_mul(ae,ab)
j:k=H
b:u=base.F64_sub(float64(1),base.F64_div(float64(2),base.F64_add(k,float64(2))))
goto d
B:u=base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)),i),float64(1))
goto d
D:if uint32(C)<1016070144{H=d
goto j
}
a=d
o=0
F=float64(0)
goto F
h:aC=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),d)))
U=base.F64_convert_i32_s(aC)
R=aC
v=base.F64_mul(U,float64(1.9082149292705877e-10))
w=base.F64_add(d,base.F64_mul(U,float64(-0.6931471803691238)))
goto i
C:if base.F64_ne(d,d)!=0{H=d
goto j
}
if O<0{goto M
}
if base.F64_gt(d,float64(709.782712893384))==0{goto h
}
k=base.F64_mul(d,float64(8.98846567431158e+307))
goto b
M:k=float64(-1)
goto b
E:R=1
v=float64(1.9082149292705877e-10)
w=base.F64_add(d,float64(-0.6931471803691238))
goto i
G:k=base.F64_sub(a,base.F64_sub(base.F64_mul(a,Z),j))
goto b
I:if base.F64_lt(a,float64(-0.25))!=0{goto N
}
aa=base.F64_sub(a,r)
k=base.F64_add(base.F64_add(aa,aa),float64(1))
goto b
H:k=base.F64_add(base.F64_mul(base.F64_sub(a,r),float64(0.5)),float64(-0.5))
goto b
N:k=base.F64_mul(base.F64_sub(r,base.F64_add(a,float64(0.5))),float64(-2))
goto b
J:G=base.F64_add(base.F64_sub(a,r),float64(1))
if o==1024{goto O
}
ac=base.F64_mul(G,ab)
P:k=base.F64_add(ac,float64(-1))
goto b
O:ac=base.F64_mul(base.F64_add(G,G),float64(8.98846567431158e+307))
goto P
K:ae=base.F64_add(base.F64_sub(float64(1),ad),base.F64_sub(a,r))
goto L
o:e=base.F64_add(i,i)
P=base.I64_reinterpret_f64(e)
D=base.I32_wrap_i64(int64(uint64(P)>>32))&2147483647
if 1078159482<=uint32(D){goto Q
}
if uint32(D)<1071001155{goto R
}
if 1072734897<uint32(D){goto k
}
if 0<=P{goto S
}
S= -1
x=float64(-1.9082149292705877e-10)
y=base.F64_add(e,float64(0.6931471803691238))
l:ag=base.F64_sub(y,x)
b=ag
p=S
I=base.F64_sub(base.F64_sub(y,ag),x)
T:ah=base.F64_mul(b,float64(0.5))
l=base.F64_mul(b,ah)
ai=base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
aj=base.F64_sub(float64(3),base.F64_mul(ai,ah))
ak=base.F64_mul(l,base.F64_div(base.F64_sub(ai,aj),base.F64_sub(float64(6),base.F64_mul(b,aj))))
if p==0{goto U
}
s=base.F64_sub(base.F64_sub(base.F64_mul(b,base.F64_sub(ak,I)),I),l)
switch p+1{case 0:goto V
default:case 2:goto W
}
am=base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52)
if 57<=uint32(p){goto X
}
ao=base.F64_reinterpret_i64(base.I64_extend_i32_u(p^1023)<<52)
if uint32(p)<=19{goto Y
}
ap=base.F64_add(base.F64_sub(b,base.F64_add(s,ao)),float64(1))
Z:K=base.F64_mul(ap,am)
m:g=K
c:u=base.F64_div(g,base.F64_add(g,float64(2)))
goto d
R:if uint32(D)<1016070144{K=e
goto m
}
b=e
p=0
I=float64(0)
goto T
k:aD=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),e)))
af=base.F64_convert_i32_s(aD)
S=aD
x=base.F64_mul(af,float64(1.9082149292705877e-10))
y=base.F64_add(e,base.F64_mul(af,float64(-0.6931471803691238)))
goto l
Q:if base.F64_ne(e,e)!=0{K=e
goto m
}
if P<0{goto aa
}
if base.F64_gt(e,float64(709.782712893384))==0{goto k
}
g=base.F64_mul(e,float64(8.98846567431158e+307))
goto c
aa:g=float64(-1)
goto c
S:S=1
x=float64(1.9082149292705877e-10)
y=base.F64_add(e,float64(-0.6931471803691238))
goto l
U:g=base.F64_sub(b,base.F64_sub(base.F64_mul(b,ak),l))
goto c
W:if base.F64_lt(b,float64(-0.25))!=0{goto ab
}
al=base.F64_sub(b,s)
g=base.F64_add(base.F64_add(al,al),float64(1))
goto c
V:g=base.F64_add(base.F64_mul(base.F64_sub(b,s),float64(0.5)),float64(-0.5))
goto c
ab:g=base.F64_mul(base.F64_sub(s,base.F64_add(b,float64(0.5))),float64(-2))
goto c
X:J=base.F64_add(base.F64_sub(b,s),float64(1))
if p==1024{goto ac
}
an=base.F64_mul(J,am)
ad:g=base.F64_add(an,float64(-1))
goto c
ac:an=base.F64_mul(base.F64_add(J,J),float64(8.98846567431158e+307))
goto ad
Y:ap=base.F64_add(base.F64_sub(float64(1),ao),base.F64_sub(b,s))
goto Z
q:if uint32(E)<1016070144{N=f
goto g
}
c=f
q=0
L=float64(0)
goto s
e:aE=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),f)))
aq=base.F64_convert_i32_s(aE)
T=aE
z=base.F64_mul(aq,float64(1.9082149292705877e-10))
A=base.F64_add(f,base.F64_mul(aq,float64(-0.6931471803691238)))
goto f
p:if base.F64_ne(f,f)!=0{N=f
goto g
}
if Q<0{goto ae
}
if base.F64_gt(f,float64(709.782712893384))==0{goto e
}
h=base.F64_mul(f,float64(8.98846567431158e+307))
goto a
ae:h=float64(-1)
goto a
r:T=1
z=float64(1.9082149292705877e-10)
A=base.F64_add(f,float64(-0.6931471803691238))
goto f
t:h=base.F64_sub(c,base.F64_sub(base.F64_mul(c,av),n))
goto a
v:if base.F64_lt(c,float64(-0.25))!=0{goto af
}
aw=base.F64_sub(c,t)
h=base.F64_add(base.F64_add(aw,aw),float64(1))
goto a
u:h=base.F64_add(base.F64_mul(base.F64_sub(c,t),float64(0.5)),float64(-0.5))
goto a
af:h=base.F64_mul(base.F64_sub(t,base.F64_add(c,float64(0.5))),float64(-2))
goto a
w:M=base.F64_add(base.F64_sub(c,t),float64(1))
if q==1024{goto ag
}
ay=base.F64_mul(M,ax)
ah:h=base.F64_add(ay,float64(-1))
goto a
ag:ay=base.F64_mul(base.F64_add(M,M),float64(8.98846567431158e+307))
goto ah
x:aA=base.F64_add(base.F64_sub(float64(1),az),base.F64_sub(c,t))
goto y
z:aB=base.F64_neg(u)
goto A
}
func Fn37976(m*base.Module,l0 int32)int32{a:=m.M
var h,q,c,i,j,k int64
var l,n,d,r,s,t,e,o,b,f,g,p int32
h= *_i64(a,uint32(l0)+96)
q= *_i64(a,uint32(l0)+104)
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0)+40)
c=q+base.I64_extend_i32_s(l-n)
if base.B2i32(h!=0)&base.B2i32(h<=c)==0{goto b
}
e=l
o=n
c: *_i64(a,uint32(l0)+96)= -1
*_i32(a,uint32(l0)+92)=e
*_i64(a,uint32(l0)+104)=c+base.I64_extend_i32_s(o-e)
return-1
d:i=c+1
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+8)
j= *_i64(a,uint32(l0)+96)
if j==0{g=f
goto a
}
k=j-i
if base.I64_extend_i32_s(f-b)<=k{g=f
goto a
}
g=b+base.I32_wrap_i64(k)
a: *_i32(a,uint32(l0)+92)=g
p= *_i32(a,uint32(l0)+40)
*_i64(a,uint32(l0)+104)=i+base.I64_extend_i32_s(p-b)
if uint32(b)<=uint32(p){goto e
}
f:return d
b:d=Fn37929(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
if 0<=d{goto d
}
s= *_i32(a,uint32(l0)+40)
t= *_i32(a,uint32(l0)+4)
e=t
o=s
goto c
g:return 0
e: *_u8(a,uint32(b-1))=uint8(d)
goto f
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
