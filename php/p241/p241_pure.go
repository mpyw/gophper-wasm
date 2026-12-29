//go:build !arm64 && !amd64

package p241
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p240"
"unsafe"
)
func Fn258(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,e,b,h,i,j,f,k,l,n,c,o,p,q,r,s int32
var t,d,u,v,w,x,y,z,A,B,C int32
var D,E float64
g=m.G0
e=16
b=g-e
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=b+12
if i==8{goto c
}
f=0
d:k=Fn11539(m,h,f,9242667,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(n))
o=int32(*_u8(a,uint32(c-24)))
if o==0{goto e
}
r= *_i32(a,uint32(c-20))
if r!=3{goto f
}
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
d=c-16
u= *_i32(a,uint32(d))
Fn11555(m,l1,8983849,12,u+104)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(d))
D= *_f64(a,uint32(w)+112)
Fn11553(m,l1,8967923,8,D)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d))
E= *_f64(a,uint32(y)+120)
Fn11553(m,l1,8967973,9,E)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+128)
Fn11555(m,l1,8537662,8,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
c:f=l0+e
goto d
a:return
e:p= *_i32(a,uint32(c)+16)
Fn195(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn281(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,b,n,B,o,C,c,D,E,p,q,F,r,s,t int32
var u,G,d,H,e,v,f,w,g,h,I,i,J,x,j,k int32
var y,K,z,L,N,O int32
l=0
A=m.G0
b=A-16
m.G0=b
n=1
B= *_i32(a,uint32(l0)+28)
if B!=n{goto d
}
c=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto e
}
p=1
q=Fn11520(m,c,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{d=q
goto b
}
r=c
s=9
t=p
u=4
f:Fn11503(m,s,t,0,u,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b+16
return
b:H= *_i32(a,uint32(d)+16)
e=d+20
v= *(*int32)(unsafe.Add(a,_consts[1]))
if v!=0{goto g
}
f=10236884
h:w= *_i32(a,uint32(f)+4)
if w!=0{goto i
}
j:y=0
k:if y==0{goto l
}
z= *(*int32)(unsafe.Add(a,_consts[2]))
if z!=0{goto m
}
n:N=Fn11472(m,e,H)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
*(*int32)(unsafe.Add(a,_consts[2]))=N
goto c
d:o=1
Fn11502(m,o,o)
a=m.M
C=m.ExcPending
if C==0{r=l
s=n
t=l
u=0
goto f
}
a:return
e:E= *_i32(a,uint32(c))
d=E
goto b
g:f=v
goto h
i:g=0
h=w-1
o:I= *_i32(a,uint32(f)+8)
i=int32(uint32(g+h)>>1)
J= *_i32(a,uint32(I+i<<3))
x=Fn382(m,e,J)
a=m.M
if x<0{goto p
}
if x==0{goto q
}
j=i+1
k=h
r:if j<=k{g=j
h=k
goto o
}
goto j
p:j=g
k=i-1
goto r
q:y=1
goto k
l: *_i32(a,uint32(b))=e
Fn10898(m,0,8,9018416,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:Fn11415(m,z)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=0
goto n
}
func Fn779(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,f,t,g,u,c,d,v,h,w,x,i,j,k,l int32
var y,z,A,B,n,C,o,p,D,E,F,q int32
var r,G,e int64
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto d
}
c= *_i32(a,uint32(l0)+16)
d=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
h=1
w=Fn11526(m,d,b+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
i=h
j=9
k=d
g:l=0
Fn11503(m,j,i,l,l,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
c:if 3<=uint64(e){goto h
}
A= *_i32(a,uint32(c-12))
if A!=0{goto i
}
j:n=0
Fn13876(m,n,9048417,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:G= *_i64(a,uint32(b)+8)
e=G
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{i=0
j=f
k=0
goto g
}
a:return
e:r= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=r
e=r
goto c
h:Fn11511(m,1,8539906,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
k:o= *_i32(a,uint32(c-16))
if o==0{goto l
}
E=Fn23030(m,o,base.I32_wrap_i64(e))
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto m
}
q=3
n: *_i32(a,uint32(l1)+8)=q
goto b
i:B=int32(*_u8(a,uint32(c-8)))
if B!=0{goto k
}
goto j
l:p=0
Fn13876(m,p,9048257,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m:q=2
goto n
}
func Fn791(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,b,v,h,i,w,j,x,c,k,l,n,f,g,o int32
var y,d,z,A,p,B,C,e,q,D,r,E,F,s,G,H int32
var I int32
t= *_i32(a,uint32(l0)+28)
if t!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(b-24))
if v!=0{goto d
}
e:j=0
Fn13876(m,j,9048336,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
c:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{return
}
a:return
f:c=b-8
k= *_i32(a,uint32(c))
if k!=0{goto g
}
s=i
h: *_i32(a,uint32(c))=0
*_i32(a,uint32(b-12))= -1
G= *_i32(a,uint32(s))
H=Fn22903(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto i
}
*_i32(a,uint32(l1)+8)=3
return
d:h=b-20
i= *_i32(a,uint32(h))
w=int32(*_u8(a,uint32(i)+8))
if w!=0{goto f
}
goto e
g:l=b-12
n= *_i32(a,uint32(l))
if 0<n{goto j
}
r=k
k:Fn11415(m,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(h))
s=F
goto h
j:f=0
g=n
o=0
l:y= *_i32(a,uint32(c))
d= *_i32(a,uint32(y+f))
z=int32(*_u8(a,uint32(d)+4))
if z&64!=0{e=g
goto b
}
A= *_i32(a,uint32(d))
p=A-1
*_i32(a,uint32(d))=p
if p!=0{e=g
goto b
}
Fn11415(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l))
e=C
b:q=o+1
if q<e{f=f+4
g=e
o=q
goto l
}
D= *_i32(a,uint32(c))
r=D
goto k
i: *_i32(a,uint32(l1)+8)=2
return
}
func Fn822(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,e,c,d,r,f,s int32
var t int32
var g int64
h=m.G0
b=h-48
m.G0=b
*_i64(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+24
j=Fn11538(m,i,8784306,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
g= *_i64(a,uint32(b)+24)
if g<0{goto c
}
n= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+36)
p=Fn823(m,n,o,b+40,b+32,47,base.I32_wrap_i64(g))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
e= *_i32(a,uint32(b)+40)
c= *_i32(a,uint32(b)+32)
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
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+48
return
a:return
c:Fn11511(m,2,9434711,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:base.MemoryCopy(m,f,e,c)
goto f
}
func Fn827(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,e,c,d,r,f,s int32
var t int32
var g int64
h=m.G0
b=h-48
m.G0=b
*_i64(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+24
j=Fn11538(m,i,8784306,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
g= *_i64(a,uint32(b)+24)
if g<0{goto c
}
n= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+36)
p=Fn823(m,n,o,b+40,b+32,-15,base.I32_wrap_i64(g))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
e= *_i32(a,uint32(b)+40)
c= *_i32(a,uint32(b)+32)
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
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+48
return
a:return
c:Fn11511(m,2,9434711,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:base.MemoryCopy(m,f,e,c)
goto f
}
func Fn828(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,e,c,d,r,f,s int32
var t int32
var g int64
h=m.G0
b=h-48
m.G0=b
*_i64(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+24
j=Fn11538(m,i,8784306,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
g= *_i64(a,uint32(b)+24)
if g<0{goto c
}
n= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+36)
p=Fn823(m,n,o,b+40,b+32,31,base.I32_wrap_i64(g))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
e= *_i32(a,uint32(b)+40)
c= *_i32(a,uint32(b)+32)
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
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+48
return
a:return
c:Fn11511(m,2,9434711,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:base.MemoryCopy(m,f,e,c)
goto f
}
func Fn829(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,e,c,d,r,f,s int32
var t int32
var g int64
h=m.G0
b=h-48
m.G0=b
*_i64(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+24
j=Fn11538(m,i,8784306,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
g= *_i64(a,uint32(b)+24)
if g<0{goto c
}
n= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+36)
p=Fn823(m,n,o,b+40,b+32,15,base.I32_wrap_i64(g))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto d
}
e= *_i32(a,uint32(b)+40)
c= *_i32(a,uint32(b)+32)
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
Fn11415(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+48
return
a:return
c:Fn11511(m,2,9434711,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:base.MemoryCopy(m,f,e,c)
goto f
}
func Fn854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,s,e,f,t,P,u,Q,v,g,w,h,R,x,y int32
var z,i,j,A,S,B,T,C,k,D,l,U,V,b,W,E int32
var X,F,Y,G,n,Z,aa,ab,ac,ad,H,ae,I,af,d,J int32
var ag,o,ah,K,p,ai,L,aj,ak,N,O,al,c int32
var am,an int64
_=ab
if l1==0{c= -1
goto a
}
q= *_i32(a,uint32(l1)+16)
if q==3{goto k
}
x=q
l:if x!=2{goto e
}
y=l1+20
z=8746113
if y==z{goto m
}
i=y
j=z
A=2
n:S=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(S)+uint32(_consts[3])))
T=int32(*_u8(a,uint32(j)))
C=int32(*_u8(a,uint32(T)+uint32(_consts[3])))
if B==C{goto o
}
l=B-C
f:if l!=0{goto e
}
b=1
g:W= *(*int32)(unsafe.Add(a,_consts[4]))
E=Fn13251(m,W,8663351,14)
a=m.M
if E==0{goto p
}
X= *_i32(a,uint32(E))
F= *_i32(a,uint32(20+X))
Y= *(*int32)(unsafe.Add(a,_consts[5]))
if F!=0{goto q
}
G=Y
r:n=G
s:if n==0{goto d
}
Z= *_i32(a,uint32(n)+16)
if Z==0{goto d
}
if b==0{goto d
}
Fn10898(m,8786758,16,9603324,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
return-1
a:return c
e:U= *_i32(a,uint32(l0))
am=Fn13420(m,l1,U)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
b=base.I32_wrap_i64(am)
goto g
k:r=l1+20
s=8866974
if r==s{goto t
}
e=r
f=s
t=3
u:P=int32(*_u8(a,uint32(e)))
u=int32(*_u8(a,uint32(P)+uint32(_consts[3])))
Q=int32(*_u8(a,uint32(f)))
v=int32(*_u8(a,uint32(Q)+uint32(_consts[3])))
if u==v{goto v
}
h=u-v
h:if h==0{b=0
goto g
}
R= *_i32(a,uint32(l1)+16)
x=R
goto l
t:h=0
goto h
w:h=0
goto h
v:g=1
w=t-g
if w!=0{e=e+g
f=f+g
t=w
goto u
}
goto w
m:l=0
goto f
x:l=0
goto f
o:k=1
D=A-k
if D!=0{i=i+k
j=j+k
A=D
goto n
}
goto x
c:return 0
d:ab=base.B2i32(l5!=16)
if l5!=16{goto i
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
ad= *(*int32)(unsafe.Add(a,_consts[7]))
if ad!=0{goto y
}
H=0
z:ae= *(*int32)(unsafe.Add(a,_consts[8]))
if ae!=0{goto A
}
I=0
B:if(ac|H|I)&8==0{goto i
}
Fn10898(m,8786758,2,8484583,0)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
return-1
p:n=0
goto s
q:G=F
goto r
i: *_i64(a,uint32(l2+l3))=base.I64_extend_i32_s(b)
d=0
an= *(*int64)(unsafe.Add(a,_consts[9]))
*(*int64)(unsafe.Add(a,_consts[10]))=an
if l5!=16{c=d
goto a
}
if b==0{c=d
goto a
}
J=23
ag= *(*int32)(unsafe.Add(a,_consts[7]))
if ag==0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[11]))
if o==0{goto b
}
ah= *(*int32)(unsafe.Add(a,_consts[12]))
if o<=0{goto b
}
K=o
p=ah
C:ai= *_i32(a,uint32(p))
L= *_i32(a,uint32(ai))
aj= *_i32(a,uint32(L)+16)
if aj!=J{goto j
}
ak=Fn37983(m,L+20,8738873,J)
a=m.M
if ak!=0{goto j
}
O=1
D:if O!=0{c=d
goto a
}
Fn848(m)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
c=d
goto a
y:H=16
goto z
A:I=32
goto B
b:O=0
goto D
j:N=K-1
if N!=0{K=N
p=p+4
goto C
}
goto b
goto b
}
func Fn943(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,o,p,b,d,q,e,r,f,g,h,s,t,u int32
var v,w,x,i,y,z,A,c,B,C,j,D,E int32
var F int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+28)
if o!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
d=b-96
q=int32(*_u16(a,uint32(d)))
if q==0{goto e
}
f=b-60
g= *_i32(a,uint32(f))
h=b-68
s= *_i32(a,uint32(h))
t= *_i32(a,uint32(s)+8)
if g==t{goto f
}
i=g
g:y= *_i32(a,uint32(h))
z= *_i32(a,uint32(y))
A= *_i32(a,uint32(z+i<<2))
c= *_i32(a,uint32(A))
if c!=0{goto h
}
F= *_i64(a,uint32(b-40))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=F
a:E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto a
}
b:return
e:e=0
Fn13876(m,e,8641966,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
i:j=0
Fn13876(m,j,8640584,j)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
f:u= *_i32(a,uint32(b-80))
v=m.T0[u].(func(*base.Module,int32)int32)(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto i
}
x= *_i32(a,uint32(f))
i=x
goto g
h: *_i32(a,uint32(l1))=c
B=int32(*_u8(a,uint32(c)+4))
if B&64==0{C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn1181(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c:o=base.I32_wrap_i64(r)
if uint32(o)<=101{goto h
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
h:z= *_i32(a,uint32(o<<2)+uint32(_consts[13]))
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
func Fn1215(m*base.Module,l0 int32,l1 int32){a:=m.M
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
c:o=base.I32_wrap_i64(r)
if uint32(o)<=5{goto h
}
e=8707889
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
h:z= *_i32(a,uint32(o<<2)+uint32(_consts[14]))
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
func Fn1283(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,i,j,k,l,n,c,o,p,d,q,r,s int32
var t,u,v,e,w,x,y,z,A,B,C int32
f=0
g=m.G0
b=g-16
m.G0=b
*_u8(a,uint32(b)+15)=uint8(f)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
i=Fn11538(m,h,9136266,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k=Fn13254(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=k
n=int32(*_u8(a,uint32(b)+15))
if n==1{goto c
}
Fn11571(m,l1,9139580)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d:s=int32(*_u8(a,uint32(b)+15))
if s==0{goto e
}
u= *(*int32)(unsafe.Add(a,_consts[15]))
v=Fn37990(m,u,9139580)
a=m.M
if v==0{goto f
}
e=9582854
g:Fn11555(m,l1,8956939,8,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h:x=int32(*_u8(a,uint32(b)+15))
if x==0{goto i
}
Fn11555(m,l1,8942906,7,9582801)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j:A=int32(*_u8(a,uint32(b)+15))
if A==0{goto k
}
Fn11555(m,l1,8942377,8,9582614)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
a:return
c:c=9139580
o= *(*int32)(unsafe.Add(a,_consts[16]))
p=Fn37990(m,o,c)
a=m.M
if p==0{goto l
}
d=9582854
m:Fn11555(m,l1,c,3,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
l:d=9582747
goto m
e:Fn11571(m,l1,8956939)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
f:e=9582747
goto g
i:Fn11571(m,l1,8942906)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto j
k:Fn11571(m,l1,8942377)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn1563(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,r,c,s,d,t,u,v,w,x,y,z,e,A,B int32
var C,k,D,E,F,l,G,g,n,h,i,H,o,I,J,K int32
var L,p,N,q,O,f int32
b=0
if l0==b{c=b
goto c
}
j= *_i32(a,uint32(l0))
if j==0{c=b
goto c
}
r= *_i32(a,uint32(j))
c=r
c:if c==0{goto e
}
d= *_i32(a,uint32(c)+20)
if d==0{f=b
goto b
}
t= *_i32(a,uint32(d)+4)
switch t-9{case 0,4:goto f
default:case 2:goto g
}
F= *_i32(a,uint32(l1))
l=Fn1560(m,l0,d,F,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l!=0{g=l
n=d
h=b
goto d
}
return-1
e:Fn1428(m,11,1)
a=m.M
s=m.ExcPending
if s==0{return-1
}
a:return 0
b:return f
d:i= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(i)+8)
o=H+1
if o!=0{goto h
}
i:I= *_i32(a,uint32(c)+20)
J=Fn1717(m,i,g,I,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto j
}
Fn15401(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if h==0{f=b
goto b
}
q=b
k:Fn15359(m,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=q
goto b
g:v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v)+12)
x=Fn1570(m,w+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d)+32)
e=Fn15378(m,z,x,8419902,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto l
}
C= *_i32(a,uint32(l1))
k=Fn1560(m,l0,e,C,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k!=0{g=k
n=e
h=1
goto d
}
Fn15359(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return-1
f:Fn1428(m,13,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return-1
l:Fn1428(m,11,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return-1
h: *_i32(a,uint32(i)+8)=o
goto i
j:Fn15359(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= -1
if h!=0{q=p
goto k
}
f=p
goto b
}
func Fn1682(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var e,p,g,h,d,i,q,b,r,j,k,s,l,f,t,c int32
var u,n,o,v,w,x,y,z int32
e= *_i32(a,uint32(l3))
p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
g= *_i32(a,uint32(l1))
if g==0{goto c
}
h= *_i32(a,uint32(g)+8)
if h!=0{goto f
}
l= *_i32(a,4)
if l==0{goto c
}
f=l
e:t= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+28)=t
c:c= *_i32(a,uint32(l0)+32)
if c==0{goto a
}
u= *_i32(a,uint32(c)+16)
n=u-1
*_i32(a,uint32(c)+16)=n
o=c+16
if n==0{goto g
}
w= *_i32(a,uint32(c)+20)
if w&-1008!=0{goto a
}
Fn13207(m,o)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
a: *_i64(a,uint32(l0)+8)= -1
b: *_i64(a,uint32(l0)+40)=l2
*_i32(a,uint32(l0)+32)=e-16
return
h:y= *_i32(a,uint32(b)+20)
if y&-1008!=0{goto b
}
Fn13207(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
goto b
f:d= *_i32(a,uint32(h)+4)
if d==0{goto c
}
i= *_i32(a,uint32(l0)+28)
q= *_i32(a,uint32(d)+8)
if i!=q{f=d
goto e
}
if i== -1{f=d
goto e
}
b= *_i32(a,uint32(l0)+32)
if b==0{goto b
}
r= *_i32(a,uint32(b)+16)
j=r-1
*_i32(a,uint32(b)+16)=j
k=b+16
if j!=0{goto h
}
Fn13596(m,k)
a=m.M
s=m.ExcPending
if s==0{goto b
}
d:return
g:Fn13596(m,o)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
goto a
goto a
}
func Fn1722(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,o,p,h,q,i,r,s,f,j,t,c,e,u,k,b int32
var v,w,x,y,z,A,B,C,D,E,F,l,d,n,G,H int32
var I,J,K,L int32
_=C
g= *_i32(a,uint32(l0)+4)
if g==0{goto f
}
p=int32(*_u8(a,uint32(g)+24))
if p&65535==2{goto g
}
h=27972584
h:q= *_i32(a,uint32(h))
i=q
i:r=Fn1721(m,l1,l2,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
f=0
if l0==f{c=f
goto c
}
j= *_i32(a,uint32(l0))
if j==0{c=f
goto c
}
t= *_i32(a,uint32(j))
c=t
c:e= *_i32(a,uint32(l0)+4)
if e==0{goto d
}
u= *_i32(a,uint32(e)+8)
k=u+1
if k==0{goto d
}
*_i32(a,uint32(e)+8)=k
d:b=Fn1715(m,e,c,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto b
}
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(c)+32)
y=Fn1716(m,w,c,b,0,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto j
}
E= *_i32(a,uint32(b))
if E!=0{goto b
}
F= *_i32(a,uint32(b)+4)
if F==11{goto k
}
Fn15359(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:return
f:o= *(*int32)(unsafe.Add(a,_consts[17]))
i=o
goto i
g:h=27972648
goto h
a:return
j:Fn1784(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+4)
C=Fn1717(m,B,b,c,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
k:l= *_i32(a,uint32(b)+12)
if l!=0{goto l
}
m:J= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[J].(func(*base.Module,int32))(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
l:d=l
n:n= *_i32(a,uint32(d)+24)
Fn15401(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d))
if H==0{goto o
}
e:if n!=0{d=n
goto n
}
goto m
o:Fn15359(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto e
goto e
}
func Fn1761(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
Fn13313(m,27972976)
a=m.ExcPending
if a!=0{goto a
}
Fn13313(m,27972912)
b=m.ExcPending
if b!=0{goto a
}
Fn13313(m,27973040)
c=m.ExcPending
if c!=0{goto a
}
Fn13313(m,27972784)
d=m.ExcPending
if d!=0{goto a
}
Fn13313(m,27972848)
e=m.ExcPending
if e!=0{goto a
}
Fn13313(m,27972592)
f=m.ExcPending
if f!=0{goto a
}
Fn13313(m,27972656)
g=m.ExcPending
if g!=0{goto a
}
Fn13313(m,27974152)
h=m.ExcPending
if h!=0{goto a
}
Fn13313(m,27974216)
i=m.ExcPending
if i!=0{goto a
}
Fn13313(m,27972720)
j=m.ExcPending
if j!=0{goto a
}
Fn13313(m,27973104)
k=m.ExcPending
if k!=0{goto a
}
Fn13313(m,27973168)
l=m.ExcPending
if l!=0{goto a
}
Fn13313(m,27973240)
n=m.ExcPending
if n!=0{goto a
}
Fn13313(m,27973304)
o=m.ExcPending
if o!=0{goto a
}
Fn13313(m,27973368)
p=m.ExcPending
if p!=0{goto a
}
Fn13313(m,27973432)
q=m.ExcPending
if q!=0{goto a
}
Fn13313(m,27973496)
r=m.ExcPending
if r!=0{goto a
}
Fn13313(m,27973560)
s=m.ExcPending
if s!=0{goto a
}
Fn13313(m,27973624)
t=m.ExcPending
if t!=0{goto a
}
Fn13313(m,27973688)
u=m.ExcPending
if u!=0{goto a
}
Fn13313(m,27973768)
v=m.ExcPending
if v!=0{goto a
}
Fn13313(m,27973832)
w=m.ExcPending
if w!=0{goto a
}
Fn13313(m,27973896)
x=m.ExcPending
if x!=0{goto a
}
Fn13313(m,27973960)
y=m.ExcPending
if y!=0{goto a
}
Fn13313(m,27974024)
z=m.ExcPending
if z!=0{goto a
}
Fn13313(m,27974088)
A=m.ExcPending
if A!=0{goto a
}
Fn13313(m,27974280)
B=m.ExcPending
if B!=0{goto a
}
Fn13313(m,27974344)
C=m.ExcPending
if C!=0{goto a
}
Fn13313(m,27974576)
D=m.ExcPending
if D!=0{goto a
}
Fn13313(m,27974512)
E=m.ExcPending
if E!=0{goto a
}
Fn13313(m,27972496)
F=m.ExcPending
if F==0{return 0
}
a:return 0
}
func Fn2006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,d,j,k,l,n,o,p,q,r,s,t,e,u,v int32
var f,w,x,y,c,z,g,A,h,B,C,D int32
i=m.G0
b=i-32
m.G0=b
*_i64(a,uint32(b)+8)=0
d= *_i32(a,uint32(l0))
j=Fn9457(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+4)=j
l= *(*int32)(unsafe.Add(a,_consts[19]))
n=Fn11640(m,l,d,8418371,3,0,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[19]))
q=Fn11640(m,p,d,8884994,5,0,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn9452(m,b+8,n,b+4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn9452(m,b+8,q,b+4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(e)+16)
v=0
*_u8(a,uint32(e+u)+20)=uint8(v)
f= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(f)+16)
x=Fn11472(m,f+20,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1))=x
c= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=z
g= *_i32(a,uint32(c)+4)
if g&64!=0{goto b
}
A= *_i32(a,uint32(c))
h=A-1
*_i32(a,uint32(c))=h
if h!=0{goto b
}
if g&128!=0{goto c
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C= *_i32(a,uint32(b)+4)
Fn9459(m,C)
a=m.M
D=m.ExcPending
if D==0{m.G0=b+32
return 0
}
a:return 0
c:Fn38023(m,c)
a=m.M
goto b
}
func Fn2171(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,o,c,e,f,g,b,p,h,q,r,s,t int32
var d,i,u,v,w,x int32
_,_=r,w
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-8))
o=m.G0
c=o-16
m.G0=c
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
e= *_i32(a,uint32(n))
f= *_i32(a,uint32(e)+8)
if f!=0{goto d
}
e:m.G0=c+16
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:g= *_i32(a,uint32(e))
b=g+16
f:p=int32(*_u8(a,uint32(b-8)))
if p==0{goto b
}
h=b+8
q=int32(*_u8(a,uint32(h)))
if q&254==4{goto g
}
t= *_i32(a,uint32(b+4))
d= *_i32(a,uint32(b))
i= *_i32(a,uint32(h))
*_i32(a,uint32(c)+8)=i
*_i32(a,uint32(c)+4)=t
*_i32(a,uint32(c))=d
if i&65280!=0{goto h
}
i:Fn13636(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn13656(m,l1,l1,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:if uint32(b+16)<uint32(g+f<<5){b=b+32
goto f
}
goto e
g:r=Fn13656(m,l1,l1,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:u= *_i32(a,uint32(d))
*_i32(a,uint32(d))=u+1
goto i
}
func Fn2372(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,f,g,h,i,j,k,l,d,n,o,p,q,r,s int32
var e int64
_=q
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=90
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=c+ -4
*_i32(a,uint32(b)+20)=c+ -8
*_i32(a,uint32(b)+24)=c+ -16
*_i32(a,uint32(b)+28)=c+ -24
g=Fn11538(m,f,8792687,c+-48)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
e= *_i64(a,uint32(b)+40)
if e<=0{goto c
}
if 18446744073709<=uint64(e){goto d
}
k= *_i32(a,uint32(b)+60)
l=int32(*_i16(a,uint32(b)+48))
d=Fn2407(m,k,l,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto e
}
o=0
*_u8(a,uint32(d)+uint32(_consts[20]))=uint8(o)
*_i64(a,uint32(d)+uint32(_consts[21]))=4294967297
p= *(*int32)(unsafe.Add(a,_consts[22]))
q=Fn11547(m,l1,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
*_i32(a,uint32(s-8))=d
b:m.G0=b- -64
return
a:return
c:Fn11511(m,3,9435437,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
d: *_i64(a,uint32(b))=18446744073709
Fn11511(m,3,8442122,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2373(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,f,g,h,i,j,k,l,d,n,o,p,q,r,s int32
var e int64
_=q
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=90
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=c+ -4
*_i32(a,uint32(b)+20)=c+ -8
*_i32(a,uint32(b)+24)=c+ -16
*_i32(a,uint32(b)+28)=c+ -24
g=Fn11538(m,f,8792687,c+-48)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
e= *_i64(a,uint32(b)+40)
if e<=0{goto c
}
if 18446744073709<=uint64(e){goto d
}
k= *_i32(a,uint32(b)+60)
l=int32(*_i16(a,uint32(b)+48))
d=Fn2407(m,k,l,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==0{goto e
}
o=1
*_u8(a,uint32(d)+uint32(_consts[20]))=uint8(o)
*_i64(a,uint32(d)+uint32(_consts[21]))=4294967297
p= *(*int32)(unsafe.Add(a,_consts[22]))
q=Fn11547(m,l1,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
*_i32(a,uint32(s-8))=d
b:m.G0=b- -64
return
a:return
c:Fn11511(m,3,9435437,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
d: *_i64(a,uint32(b))=18446744073709
Fn11511(m,3,8442122,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2413(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,b,y,c,z,g,A,h,B,C,f,D,E,d,F int32
var i int32
var e,j,k,l,n,G,H,I,J,o,p,q,r,K,L,N int64
var s,t,u,v int64
w=l1
x=m.G0
b=x-16
m.G0=b
e=base.I64_extend_i32_s(l2)*1000000
c:j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
y=m.G0
c=y-16
m.G0=c
z= *(*int32)(unsafe.Add(a,_consts[23]))
g=Fn37745(m,z,1,c+8)
a=m.M
if g!=0{goto d
}
*_i32(a,uint32(b)+12)=0
k= *_i64(a,uint32(c)+8)
l=1000000000
n=base.I64_div_u_s(k,l)
*_i64(a,uint32(b))=n
G=k-n*l
*_u32(a,uint32(b)+8)=uint32(G)
e:m.G0=c+16
H=int64(*_i32(a,uint32(b)+8))
I= *_i64(a,uint32(b))
*_u16(a,uint32(b)+4)=uint16(w)
*_i32(a,uint32(b))=l0
A=0
*_u16(a,uint32(b)+6)=uint16(A)
J=base.I64_div_u_s(e,int64(1000000))
h=Fn14047(m,b,1,base.I32_wrap_i64(J))
a=m.M
B=m.ExcPending
if B!=0{goto f
}
C=int32(*_i16(a,uint32(b)+6))
if 0<h{goto g
}
f=h
h:if f!= -1{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[24]))
if D!=27{goto a
}
o=0
*_i64(a,uint32(b)+8)=o
*_i64(a,uint32(b))=o
E=m.G0
d=E-16
m.G0=d
F= *(*int32)(unsafe.Add(a,_consts[23]))
i=Fn37745(m,F,1,d+8)
a=m.M
if i!=0{goto i
}
*_i32(a,uint32(b)+12)=0
p= *_i64(a,uint32(d)+8)
q=1000000000
r=base.I64_div_u_s(p,q)
*_i64(a,uint32(b))=r
K=p-r*q
*_u32(a,uint32(b)+8)=uint32(K)
j:m.G0=d+16
L=int64(*_i32(a,uint32(b)+8))
N= *_i64(a,uint32(b))
s=1000000000
t=L+N*s
u=I*s+H
if t!=u{goto k
}
b: *(*int32)(unsafe.Add(a,_consts[24]))=73
a:m.G0=b+16
return f
d: *(*int32)(unsafe.Add(a,_consts[24]))=g
goto e
f:return 0
g:f=C
goto h
i: *(*int32)(unsafe.Add(a,_consts[24]))=i
goto j
k:v=t-u
if uint64(v)<=uint64(e){e=e-v
goto c
}
goto b
goto b
}
func Fn2752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,c,g,d,e,l,n,t,u,f,h,o,p,i,v int32
var j,w,x,q,y,z,A,r,B,C,D,E,k int32
b=Fn11474(m,20)
a=m.M
s=m.ExcPending
if s!=0{return 0
}
if b!=0{c= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=c
g= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=g
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=d
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=e
if 3<c{l=0-d
}else{l=g
}
if d<0{k=l
}else{n=24
t=base.I32_div_s(int32(uint32(d)>>(uint(n)%32))*c,int32(-8))
u= *_i32(a,uint32(e)+uint32(_consts[25]))
if u!=0{k=d&16777215|t<<(uint(n)%32)+2130706432
}else{f=8
h=f-c
o=e+16
p=2
i=g<<(uint(p)%32)
v= *_i32(a,uint32(o+i))
j=d<<(uint(p)%32)
w= *_i32(a,uint32(o+j))
x=base.I32_div_s(h*v+w*c,f)
q=e+1040
y= *_i32(a,uint32(q+i))
z= *_i32(a,uint32(j+q))
A=base.I32_div_s(y*h+z*c,f)
r=e+2064
B= *_i32(a,uint32(r+i))
C= *_i32(a,uint32(j+r))
D=base.I32_div_s(B*h+C*c,f)
E=Fn2718(m,e,x,A,D,0)
a=m.M
k=E
}
}
*_i32(a,uint32(b)+16)=k
}else{}
return b
}
func Fn2785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,c,p,f,q,r,g,d,h,s,i,t,u,v,w,j int32
var k,l,x,e,n,y,z,A,B,b int32
var C,D int64
o=m.G0
c=o-16
m.G0=c
p=int32(*_u8(a,uint32(l0)+8))
if p==8{goto e
}
g=4
d=l2<<(uint(g)%32)+27980888
*_i32(a,uint32(l1))=d
h=int32(*_u8(a,uint32(l0)+8))
switch h-g{case 0:goto f
default:case 2:goto g
}
w= *(*int32)(unsafe.Add(a,_consts[27]))
j= *_i32(a,uint32(w)+32)
if j==0{goto c
}
k= *_i32(a,uint32(j)+12)
if k==0{goto c
}
l=0
x= *_i32(a,uint32(k)+4)
if x<l{b=l
goto a
}
c: *_i64(a,uint32(c)+8)=0
e=0
if h==1{goto h
}
n=e
i:if n!=0{b=e
goto a
}
y=Fn11525(m,l0,c+8,l2)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==0{b=e
goto a
}
A= *_i32(a,uint32(l1))
D= *_i64(a,uint32(c)+8)
Fn14161(m,A,D)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d:b=1
a:m.G0=c+16
return b
e:f= *_i32(a,uint32(l0))
q= *_i32(a,uint32(f)+16)
r= *(*int32)(unsafe.Add(a,_consts[26]))
if q!=r{b=0
goto a
}
*_i32(a,uint32(l1))=f-16
goto d
f:C= *_i64(a,uint32(l0))
Fn14161(m,d,C)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto d
g:s= *_i32(a,uint32(l0))
if l3!=0{goto j
}
i=l2
k:t=Fn2789(m,d,s,0,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=base.B2i32(t!= -1)
goto a
j:i=0
goto k
b:return 0
h:n=l3
goto i
}
func Fn3117(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,j,b,k,l,n,o,g,p,q,r,c,d,s,h,t int32
var u,i,v,w,e,x,y,z,A,B int32
f=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if n==8{goto c
}
g=0
d:p=Fn11539(m,l,g,8805101,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(r))
d=c-16
Fn3096(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(c-8))
if h==0{goto e
}
w= *_i32(a,uint32(b)+24)
e=c-12
x=Fn33798(m,h,w,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[29]))=z
A= *_i32(a,uint32(e))
if 0<A{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(x)
b:m.G0=b+32
return
a:return
c:g=l0+16
goto d
e:t= *_i32(a,uint32(c-12))
*(*int32)(unsafe.Add(a,_consts[29]))=t
Fn3104(m,d,9022530)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn13876(m,i,9022530,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:Fn3104(m,d,8884090)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3309(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,d,p,q,r,e,f,s,t,u,g,h,v int32
var c,i,w,x,y,j,z,A,B,C,D,k int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-32
m.G0=b
d=0
*_i32(a,uint32(b)+24)=d
Fn3096(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
e= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if r==8{goto d
}
f=0
e:s=Fn11539(m,q,f,9241041,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+24)
g= *_i32(a,uint32(u))
h=g-16
Fn3096(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(g-8))
if c==0{goto f
}
x= *_i32(a,uint32(b)+28)
y= *_i32(a,uint32(x))
j= *_i32(a,uint32(y-8))
if j==0{goto g
}
A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+44)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,c,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto h
}
k=2
i: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f=l0+16
goto e
f:i=0
Fn13876(m,i,8927173,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn3102(m,h,1,9036413)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:k=3
goto i
}
func Fn3437(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,e,f,u,g,d,h,i,j,v,k,l,n int32
var o,w,p,x,y,q,r,z,A,B,C,D,E,F,G,H int32
_=C
c=0
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+44)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
d=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto g
}
i=1
if h==i{goto b
}
j=Fn11520(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{q=j
goto c
}
k=9
l=d
n=i
o=5
h:Fn11503(m,k,n,0,o,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+48
return
a:return
e:Fn34412(m,b+8,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn34207(m,b+8,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn34397(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[29]))=E
F= *_i32(a,uint32(b)+44)
if 0<F{goto i
}
Fn3422(m,l1,A,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c:r=q+20
goto e
b:x=Fn3107(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r=x
goto e
g:p= *_i32(a,uint32(d))
if p!=0{q=p
goto c
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
k=f
l=c
n=g
o=g
goto h
i:Fn3097(m,0,8641501)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3439(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,e,f,u,g,d,h,i,j,v,k,l,n int32
var o,w,p,x,y,q,r,z,A,B,C,D,E,F,G,H int32
_=C
c=0
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+44)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
d=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto g
}
i=1
if h==i{goto b
}
j=Fn11520(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{q=j
goto c
}
k=9
l=d
n=i
o=5
h:Fn11503(m,k,n,0,o,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+48
return
a:return
e:Fn34412(m,b+8,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn34211(m,b+8,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn34397(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[29]))=E
F= *_i32(a,uint32(b)+44)
if 0<F{goto i
}
Fn3422(m,l1,A,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c:r=q+20
goto e
b:x=Fn3107(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r=x
goto e
g:p= *_i32(a,uint32(d))
if p!=0{q=p
goto c
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
k=f
l=c
n=g
o=g
goto h
i:Fn3097(m,0,8641501)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3440(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,e,f,u,g,d,h,i,j,v,k,l,n int32
var o,w,p,x,y,q,r,z,A,B,C,D,E,F,G,H int32
_=C
c=0
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+44)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
d=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto g
}
i=1
if h==i{goto b
}
j=Fn11520(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{q=j
goto c
}
k=9
l=d
n=i
o=5
h:Fn11503(m,k,n,0,o,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+48
return
a:return
e:Fn34412(m,b+8,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn34212(m,b+8,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn34397(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[29]))=E
F= *_i32(a,uint32(b)+44)
if 0<F{goto i
}
Fn3422(m,l1,A,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c:r=q+20
goto e
b:x=Fn3107(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r=x
goto e
g:p= *_i32(a,uint32(d))
if p!=0{q=p
goto c
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
k=f
l=c
n=g
o=g
goto h
i:Fn3097(m,0,8641501)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3462(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,d,h,s,e,i,t,u,v,w int32
var x,f,y,z,c,A,j,g,B,k int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-16
m.G0=b
Fn3096(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
if q!=0{goto d
}
d= *_i32(a,uint32(l0)+16)
h=d-40
Fn3096(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= *_i32(a,uint32(d-32))
if e==0{goto e
}
u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+100)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,e,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if 2147483647<=uint32(f){goto f
}
c=Fn11462(m,(f+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
g= *_i32(a,uint32(b)+12)
if g!=0{goto g
}
h: *_i32(a,uint32(l1))=c
B=0
*_u8(a,uint32(g+j))=uint8(B)
k=262
i: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+16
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
e:i=0
Fn13876(m,i,8641601,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:y= *_i32(a,uint32(d-36))
Fn3102(m,h,y,8959849)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=2
goto i
g:base.MemoryCopy(m,j,w,g)
goto h
}
func Fn3807(m*base.Module,l0 int32){a:=m.M
var l,b,d,n,o,p,q,r,s,t,u,e,v,w,x,y int32
var f,c,z,A,B,C,D,E,F,G,g,h,H,I,i,J int32
var K,j,L,N,k,O,P int32
_,_=z,D
if l0==0{goto b
}
l=int32(*_u8(a,uint32(l0)+162))
if l==1{goto c
}
d:c= *_i32(a,uint32(l0)+132)
if c!=0{goto e
}
g=0
f: *_i32(a,uint32(l0)+132)=g
h= *_i32(a,uint32(l0)+12)
if h!=0{goto g
}
h:i= *_i32(a,uint32(l0)+24)
if i!=0{goto i
}
j:j= *_i32(a,uint32(l0)+36)
if j!=0{goto k
}
l:k= *_i32(a,uint32(l0)+120)
if k!=0{goto m
}
n:return
b:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto o
}
f=0
p: *_i32(a,uint32(l0))=f
goto d
o:d= *_i32(a,uint32(b))
if d!=0{goto q
}
r:p= *_i32(a,uint32(b)+8)
q=Fn3778(m,p,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=q
s= *_i32(a,uint32(b)+4)
t=Fn3743(m,s,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+4)=t
e= *_i32(a,uint32(b)+32)
if e!=0{goto s
}
t:x=Fn4330(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=x
goto p
q:n=Fn3760(m,d)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(b))=n
goto r
}
a:return
s:v=Fn4330(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+32)=v
goto t
e:z=Fn3743(m,c,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(c)+20))
if B==1{goto u
}
v:F=Fn4330(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=F
goto f
u:C= *_i32(a,uint32(c)+16)
D=Fn3778(m,C,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto v
g:H=Fn4330(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+12)=H
goto h
i:J=Fn4330(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+24)=J
goto j
k:L=Fn4330(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+36)=L
goto l
m:O=Fn4330(m,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+120)=O
goto n
}
func Fn3914(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,n,o,b,p,q,r,s,g,t,d,h,u,v,i int32
var j,w,e,k,x,y,f,z,A,B,C,D,E,F,G,H int32
var I,J,K int32
_=x
if l0==0{goto e
}
c=l0
f:n= *_i32(a,uint32(l1)+44)
switch n-1{case 0:goto g
default:case 2:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
}
J=Fn3939(m,c,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return J
e:l= *_i32(a,uint32(l1)+16)
c=l
goto f
l:H=Fn3929(m,c,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return H
k:F=Fn3932(m,c,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return F
j:D=Fn3926(m,c,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return D
i:B=Fn3945(m,c,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return B
h:z=Fn3947(m,c,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return z
g:o= *_i32(a,uint32(c)+84)
b=Fn3780(m,o,92)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+44)=1
q= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=q
r=Fn3940(m,b,l1,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto c
}
g= *_i32(a,uint32(l1)+64)
if g==0{f=b
goto d
}
t= *_i32(a,uint32(b)+16)
d=g
m:h=Fn3917(m,t,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h==0{goto c
}
Fn3935(m,b,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i= *_i32(a,uint32(d)+68)
if i!=0{d=i
goto m
}
f=b
d:return f
b:f=0
goto d
a:return 0
c:j= *_i32(a,uint32(b)+64)
Fn3941(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j==0{goto b
}
e=j
n:k= *_i32(a,uint32(e)+68)
x=Fn3920(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if k!=0{e=k
goto n
}
goto b
goto b
}
func Fn4226(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,f,l,n,o,b,c,g,h,d,p,i,e,q,j,r int32
k=0
*_u8(a,uint32(l0)+116)=uint8(k)
f=int32(*_u8(a,uint32(l1)))
l= *_i32(a,uint32(f<<2)+uint32(_consts[31]))
if l!=255{goto a
}
if f==35{goto b
}
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=r
return l1
a: *_i32(a,uint32(l0)+96)=0
*_i32(a,uint32(l0)+92)=21559454
*_i32(a,uint32(l0))=3155
n= *_i32(a,uint32(l0)+68)
o= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=n+(o^ -1)
return l1
c: *_i32(a,uint32(l0)+124)=2
return l2
b: *_i32(a,uint32(l0)+52)=l1
b= *_i32(a,uint32(l0)+68)
c= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=b+(c^ -1)
g= *_i32(a,uint32(l0)+72)
if uint32(g)<uint32(b+1){goto d
}
e=b
e:q=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(e))=uint8(q)
*_i32(a,uint32(l0))=3156
j=1
*_i32(a,uint32(l0)+68)=e+j
return l1+j
d:h=g-c+4097
d=Fn4328(m,c,h)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
*_i32(a,uint32(l0)+64)=d
if d==0{goto c
}
*_i32(a,uint32(l0)+72)=d+h
i=d+(b-c)
*_i32(a,uint32(l0)+68)=i
e=i
goto e
f:return 0
}
func Fn4252(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,f,l,n,o,b,c,g,h,d,p,i,e,q,j,r int32
k=1
*_u8(a,uint32(l0)+116)=uint8(k)
f=int32(*_u8(a,uint32(l1)))
l= *_i32(a,uint32(f<<2)+uint32(_consts[31]))
if l!=255{goto a
}
if f==35{goto b
}
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=r
return l1
a: *_i32(a,uint32(l0)+96)=0
*_i32(a,uint32(l0)+92)=21559454
*_i32(a,uint32(l0))=3155
n= *_i32(a,uint32(l0)+68)
o= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=n+(o^ -1)
return l1
c: *_i32(a,uint32(l0)+124)=2
return l2
b: *_i32(a,uint32(l0)+52)=l1
b= *_i32(a,uint32(l0)+68)
c= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=b+(c^ -1)
g= *_i32(a,uint32(l0)+72)
if uint32(g)<uint32(b+1){goto d
}
e=b
e:q=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(e))=uint8(q)
*_i32(a,uint32(l0))=3156
j=1
*_i32(a,uint32(l0)+68)=e+j
return l1+j
d:h=g-c+4097
d=Fn4328(m,c,h)
a=m.M
p=m.ExcPending
if p!=0{goto f
}
*_i32(a,uint32(l0)+64)=d
if d==0{goto c
}
*_i32(a,uint32(l0)+72)=d+h
i=d+(b-c)
*_i32(a,uint32(l0)+68)=i
e=i
goto e
f:return 0
}
func Fn4386(m*base.Module){a:=m.M
var az,h,aA,t,aB,u,aC,d,aD,aE,T,aF,v,i,aG,w int32
var j,aH,k,aI,aJ,U,aK,V,W,aL,f,aM,aN,x,l,aO int32
var n,aP,aQ,X,aR,Y,Z,aS,aT,y,o,aU,p,aV,aW,aa int32
var aX,ab,ac,ad,ae,aY,z,aZ,A,a0,b,c,af,ag,B,e int32
var C,g,ah,D,ai,aj,q,r,ak,al,a1,am,a2,a3,an,a4 int32
var a5,ao,a6,a7,ap,a8,a9,aq,ba,bb,bc,bd,ar,as,at,au int32
var be,bf,E,F,G,H,bg,bh,av,I,J,K,aw,L,N,bi int32
var bj,ax,ay,O,P,Q,bk,R,bl,S,bm,s,bn,bo,bp int32
_=bo
az=m.G0
h=az-16
m.G0=h
aA=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if aA==0{goto q
}
r:aY=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if aY!=0{goto g
}
z= *(*int32)(unsafe.Add(a,_consts[34]))
if z!=0{goto s
}
t:A= *(*int32)(unsafe.Add(a,_consts[35]))
if A!=0{goto u
}
v:b=9370927
h:c=Fn37997(m,b)
a=m.M
if c!=4{goto i
}
af=8547355
ag=int32(*_u8(a,uint32(b)))
if ag==0{goto w
}
B=b+1
e=af
C=3
g=ag
x:ah=int32(*_u8(a,uint32(e)))
if g!=ah{q=e
r=g
goto d
}
if ah==0{q=e
r=g
goto d
}
if C==0{q=e
r=g
goto d
}
D=1
ai=e+D
aj=int32(*_u8(a,uint32(B)))
if aj!=0{B=B+D
e=ai
C=C-D
g=aj
goto x
}
q=ai
r=0
d:ak=q
al=r
y:a1=int32(*_u8(a,uint32(ak)))
if al-a1!=0{goto i
}
Q=23254548
z: *(*int32)(unsafe.Add(a,_consts[36]))=Q
*(*int32)(unsafe.Add(a,_consts[37]))=Q
g:bk=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if bk==0{goto A
}
B:m.G0=h+16
return
q:t= *(*int32)(unsafe.Add(a,_consts[39]))
if t!=0{goto C
}
D:u= *(*int32)(unsafe.Add(a,_consts[35]))
if u!=0{goto E
}
F:d=9370927
j:aD=int32(*_u8(a,uint32(d)))
if aD!=0{goto G
}
H: *_i32(a,uint32(h))=d
Fn10898(m,8846738,2,8843259,h)
a=m.M
aF=m.ExcPending
if aF!=0{goto k
}
v=23248256
I: *(*int32)(unsafe.Add(a,_consts[40]))=v
*(*int32)(unsafe.Add(a,_consts[41]))=v
i= -1
if d==0{f=i
goto b
}
aG=int32(*_u8(a,uint32(d)))
if aG==0{f=i
goto b
}
w=22570104
j=22569872
J:aH=int32(*_u8(a,uint32(w)))
if aH!=0{goto K
}
L:V= *_i32(a,uint32(j)+8)
if V!=0{w=V
j=j+8
goto J
}
f=i
b:if f== -1{goto M
}
N:if d==0{goto a
}
aT=int32(*_u8(a,uint32(d)))
if aT==0{goto a
}
y=22570104
o=22569872
O:aU=int32(*_u8(a,uint32(y)))
if aU!=0{goto P
}
Q:ab= *_i32(a,uint32(o)+8)
if ab!=0{y=ab
o=o+8
goto O
}
a:goto r
C:aB=int32(*_u8(a,uint32(t)))
if aB!=0{d=t
goto j
}
goto D
E:aC=int32(*_u8(a,uint32(u)))
if aC!=0{d=u
goto j
}
goto F
G:aE=Fn37997(m,d)
a=m.M
T=Fn4760(m,d,aE)
a=m.M
if T!=0{v=T
goto I
}
goto H
k:return
R:W= *_i32(a,uint32(j)+4)
if W==0{f=i
goto b
}
aL= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(aL))=W
f=0
goto b
K:k=w
S:aI=Fn37986(m,k,d)
a=m.M
if aI==0{goto R
}
aJ=Fn37997(m,k)
a=m.M
U=aJ+k+1
aK=int32(*_u8(a,uint32(U)))
if aK!=0{k=U
goto S
}
goto L
M:aM=9370927
aN=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if aN==0{goto e
}
x=22570104
l=22569872
T:aO=int32(*_u8(a,uint32(x)))
if aO!=0{goto U
}
V:Y= *_i32(a,uint32(l)+8)
if Y!=0{x=Y
l=l+8
goto T
}
e:goto N
W:Z= *_i32(a,uint32(l)+4)
if Z==0{goto e
}
aS= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(aS))=Z
goto e
U:n=x
X:aP=Fn37986(m,n,aM)
a=m.M
if aP==0{goto W
}
aQ=Fn37997(m,n)
a=m.M
X=aQ+n+1
aR=int32(*_u8(a,uint32(X)))
if aR!=0{n=X
goto X
}
goto V
Y:ac= *_i32(a,uint32(o)+4)
if ac==0{goto a
}
ad=Fn4759(m,d)
a=m.M
if ad==0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(ae)+8)=ad
*_i32(a,uint32(ae)+4)=ac
goto a
P:p=y
Z:aV=Fn37986(m,p,d)
a=m.M
if aV==0{goto Y
}
aW=Fn37997(m,p)
a=m.M
aa=aW+p+1
aX=int32(*_u8(a,uint32(aa)))
if aX!=0{p=aa
goto Z
}
goto Q
i:am=c-2
if 21<uint32(am){goto c
}
switch am{case 0:aq=c
goto aa
case 1,2:ap=c
goto ab
case 3:ao=c
goto ac
case 4:an=c
goto ad
default:}
a2=int32(*_u8(a,uint32(b)+6))
a3=int32(*_u8(a,uint32(a2)+uint32(_consts[44])))
an=c+a3
ad:a4=int32(*_u8(a,uint32(b)+5))
a5=int32(*_u8(a,uint32(a4)+uint32(_consts[44])))
ao=an+a5
ac:a6=int32(*_u8(a,uint32(b)+4))
a7=int32(*_u8(a,uint32(a6)+uint32(_consts[44])))
ap=ao+a7
ab:a8=int32(*_u8(a,uint32(b)+2))
a9=int32(*_u8(a,uint32(a8)+uint32(_consts[44])))
aq=ap+a9
aa:ba=int32(*_u8(a,uint32(b+c-1)))
bb=int32(*_u8(a,uint32(ba)+uint32(_consts[44])))
bc=int32(*_u8(a,uint32(b)))
bd=int32(*_u8(a,uint32(bc)+uint32(_consts[44])))
ar=bb+(aq+bd)
if 108<uint32(ar){goto c
}
as=int32(*_i8(a,uint32(ar)+uint32(_consts[45])))
if as<0{goto c
}
at= *_i32(a,uint32(as<<2)+uint32(_consts[46]))
au= *_i32(a,uint32(at)+4)
be=Fn37997(m,au)
a=m.M
if be!=c{goto c
}
bf=Fn37998(m,au,b,c)
a=m.M
if bf==0{O=at
goto l
}
c:E= *(*int32)(unsafe.Add(a,_consts[46]))
if E!=0{goto ae
}
af:O=0
l:P=O
ag:if P==0{goto g
}
Q=P
goto z
s:aZ=int32(*_u8(a,uint32(z)))
if aZ!=0{b=z
goto h
}
goto t
u:a0=int32(*_u8(a,uint32(A)))
if a0!=0{b=A
goto h
}
goto v
w:ak=af
al=0
goto y
ae:F=E
G=27819700
ah:H= *_i32(a,uint32(F)+8)
if H==0{goto m
}
bg=Fn37997(m,H)
a=m.M
if bg!=c{goto m
}
bh=Fn37998(m,H,b,c)
a=m.M
if bh==0{O=F
goto l
}
m:av= *_i32(a,uint32(G))
if av!=0{F=av
G=G+4
goto ah
}
I=27819696
J=E
ai:K= *_i32(a,uint32(J)+12)
if K==0{goto f
}
aw= *_i32(a,uint32(K))
if aw==0{goto f
}
L=aw
N=K+4
aj:bi=Fn37997(m,L)
a=m.M
if bi!=c{goto n
}
bj=Fn37998(m,b,L,c)
a=m.M
if bj!=0{goto n
}
P=J
goto ag
f:ay= *_i32(a,uint32(I)+4)
if ay!=0{I=I+4
J=ay
goto ai
}
goto af
n:ax= *_i32(a,uint32(N))
if ax!=0{L=ax
N=N+4
goto aj
}
goto f
A:R= *(*int32)(unsafe.Add(a,_consts[47]))
if R!=0{goto ak
}
al:S= *(*int32)(unsafe.Add(a,_consts[35]))
if S!=0{goto am
}
o:s=9370927
p:bn=Fn37997(m,s)
a=m.M
bo=Fn4400(m,s,bn)
a=m.M
bp=m.ExcPending
if bp!=0{goto k
}
goto B
ak:bl=int32(*_u8(a,uint32(R)))
if bl!=0{s=R
goto p
}
goto al
am:bm=int32(*_u8(a,uint32(S)))
if bm!=0{s=S
goto p
}
goto o
goto o
}
func Fn4438(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,i,y,d,z,A,j,k,B,e,f,l,n,o,C int32
var p,q,r,s,t,u,v,D,E,c,g,F,G,H,I,w int32
var J,K,x int32
b=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto d
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
j=1
k=Fn11520(m,d,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k!=0{e=k
goto c
}
p=d
q=j
r=4
f:s=9
t=p
u=r
v=q
g:Fn11503(m,s,v,0,u,t)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
b:g=Fn4414(m,c,2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g!=0{goto h
}
i:return
j:E= *_i32(a,uint32(f))
c=E
goto b
d:i=1
Fn11502(m,i,2)
a=m.M
y=m.ExcPending
if y==0{s=i
t=b
u=b
v=b
goto g
}
a:return
c:if h==1{c=b
goto b
}
f=l0- -64
l=int32(*_u8(a,uint32(l0)+72))
if l==6{goto j
}
if l==1{c=b
goto b
}
n=2
o=Fn11520(m,f,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{c=o
goto b
}
p=f
q=n
r=5
goto f
e:A= *_i32(a,uint32(d))
e=A
goto c
h:G= *_i32(a,uint32(e)+16)
H= *(*int32)(unsafe.Add(a,_consts[48]))
I= *(*int32)(unsafe.Add(a,_consts[49]))
w=Fn4490(m,0,e+20,G,g,g,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1))=w
K= *_i32(a,uint32(w)+4)
if K&64!=0{goto k
}
x=262
l: *_i32(a,uint32(l1)+8)=x
goto i
k:x=6
goto l
}
func Fn4439(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,i,y,d,z,A,j,k,B,e,f,l,n,o,C int32
var p,q,r,s,t,u,v,D,E,c,g,F,G,H,I,w int32
var J,K,x int32
b=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto d
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
j=1
k=Fn11520(m,d,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k!=0{e=k
goto c
}
p=d
q=j
r=4
f:s=9
t=p
u=r
v=q
g:Fn11503(m,s,v,0,u,t)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
b:g=Fn4414(m,c,2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g!=0{goto h
}
i:return
j:E= *_i32(a,uint32(f))
c=E
goto b
d:i=1
Fn11502(m,i,2)
a=m.M
y=m.ExcPending
if y==0{s=i
t=b
u=b
v=b
goto g
}
a:return
c:if h==1{c=b
goto b
}
f=l0- -64
l=int32(*_u8(a,uint32(l0)+72))
if l==6{goto j
}
if l==1{c=b
goto b
}
n=2
o=Fn11520(m,f,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{c=o
goto b
}
p=f
q=n
r=5
goto f
e:A= *_i32(a,uint32(d))
e=A
goto c
h:G= *_i32(a,uint32(e)+16)
H= *(*int32)(unsafe.Add(a,_consts[48]))
I= *(*int32)(unsafe.Add(a,_consts[49]))
w=Fn4490(m,1,e+20,G,g,g,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1))=w
K= *_i32(a,uint32(w)+4)
if K&64!=0{goto k
}
x=262
l: *_i32(a,uint32(l1)+8)=x
goto i
k:x=6
goto l
}
func Fn4450(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,h,e,r,s,i,j,g,k,c,d,t,l int32
var u,v,w,n,f,x int32
_=v
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+28)
if p!=0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[50]))
if h==0{goto c
}
f=h
d:x= *_i32(a,uint32(f))
*_i32(a,uint32(f))=x+1
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
e:m.G0=b+16
return
b:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto e
}
a:return
c:e=Fn11440(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn13253(m,e,80,3228,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[46]))
if i!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[50]))=e
f=e
goto d
f:j=i
g=27819700
h:k= *_i32(a,uint32(j)+4)
c=Fn37997(m,k)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{goto i
}
j:u=0
*_u8(a,uint32(c+l))=uint8(u)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
v=Fn13301(m,e,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n= *_i32(a,uint32(g))
if n!=0{j=n
g=g+4
goto h
}
goto g
i:base.MemoryCopy(m,l,k,c)
goto j
}
func Fn5658(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,ah,p,L,ai,N,aj,A,ak,al,O,P,am,Q,R,S int32
var T,an,B,c,d,q,ao,ap,C,U,V,f,W,X,D,b int32
var r,Y,g,Z,E,aa,aq,h,s,ar,t,F,u,ab,v,i int32
var e,j,G,ac,H,ad,ae,I,J,k,l,w,x,af,y,z int32
var n,o,as,ag,at,au int32
K=0
ah=m.G0
p=ah-16
m.G0=p
L=1
ai= *_i32(a,uint32(l0)+28)
if ai!=L{goto j
}
A=l0+48
ak=int32(*_u8(a,uint32(l0)+56))
if ak==6{goto k
}
O=1
P=Fn11520(m,A,O)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if P!=0{B=P
goto e
}
Q=A
R=9
S=O
T=4
l:Fn11503(m,R,S,0,T,Q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
m:m.G0=p+16
return
n:Fn13872(m,1,8402354,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:c=B+20
d=0
if c==d{y=d
goto b
}
q=Fn37997(m,c)
a=m.M
ao=int32(*_u8(a,uint32(c)))
if ao!=92{goto f
}
ap=int32(*_u8(a,uint32(c)+1))
if ap!=120{goto f
}
C=1
U=int32(uint32(q-2)>>(uint(C)%32))
if uint32(U)<=uint32(C){goto o
}
V=U
p:f=Fn38022(m,V)
a=m.M
if f==0{y=d
goto b
}
W=int32(*_u8(a,uint32(c)+2))
if W!=0{goto q
}
ab=f
r:w=ab-f
x=f
g:af=Fn38025(m,x,w+1)
a=m.M
if af==0{goto s
}
*_i32(a,uint32(p+12))=w
y=af
b:z=y
t:if z==0{goto n
}
n= *_i32(a,uint32(p)+12)
o=Fn11462(m,(n+28)&-8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ag=o+20
if n!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=o
at=0
*_u8(a,uint32(n+ag))=uint8(at)
Fn38023(m,z)
a=m.M
goto m
j:N=1
Fn11502(m,N,N)
a=m.M
aj=m.ExcPending
if aj==0{Q=K
R=L
S=K
T=0
goto l
}
a:return
k:al= *_i32(a,uint32(A))
B=al
goto e
f:v=Fn38022(m,q+1)
a=m.M
if v==0{y=d
goto b
}
if q==0{w=d
x=v
goto g
}
i=d
e=d
w:j=i+1
G=c+i
ac=int32(*_u8(a,uint32(G)))
if ac!=92{I=ac
J=j
goto h
}
H=int32(*_u8(a,uint32(c+j)))
if H==92{goto x
}
if H&252!=48{goto y
}
ad=int32(*_u8(a,uint32(G+2)))
if ad&248!=48{goto z
}
ae=int32(*_u8(a,uint32(G+3)))
if ae&248!=48{goto A
}
I=H<<6+ad<<3+ae+80
J=i+4
h: *_u8(a,uint32(e+v))=uint8(I)
k=J
l=e+1
c:if uint32(k)<uint32(q){i=k
e=l
goto w
}
w=l
x=v
goto g
o:V=C
goto p
q:X=W
D=B+22
b=f
B:r=D+1
Y=X&255
if 126<uint32(Y){goto C
}
g=int32(*_u8(a,uint32(r)))
if g==0{goto D
}
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[51])))
if Z==255{goto E
}
E=D+2
if 126<uint32(g){h=E
s=b
goto d
}
aa=int32(*_u8(a,uint32(g)+uint32(_consts[51])))
if aa==255{h=E
s=b
goto d
}
aq=aa|Z<<4
*_u8(a,uint32(b))=uint8(aq)
h=E
s=b+1
d:ar=int32(*_u8(a,uint32(h)))
t=ar
F=h
u=s
i:if t&255!=0{X=t
D=F
b=u
goto B
}
ab=u
goto r
C:h=r
s=b
goto d
D:t=g
F=r
u=b
goto i
E:t=g
F=r
u=b
goto i
x:I=92
J=i+2
goto h
y:k=j
l=e
goto c
z:k=j
l=e
goto c
A:k=j
l=e
goto c
s:Fn38023(m,x)
a=m.M
z=0
goto t
u:base.MemoryCopy(m,ag,z,n)
goto v
}
func Fn5678(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,o,y,c,z,d,b,A,i,e,B,p,C,j,k,q int32
var r,s,f,t,g,u,D,l,v,w,E,F,n,G,H,I int32
var h,J,K,L,N int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[52]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
n=b
f:if n==0{goto g
}
H= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,H+20,0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
d:o=1
Fn11502(m,o,o)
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
h:h=Fn11205(m,23291536,v,0,8685424)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
return
e:i= *_i32(a,uint32(d))
if b==0{l=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{l=i
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto j
}
s=e
k:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto b
}
if f!=0{s=f
goto k
}
g=t
b:u=g
l:if u==0{goto m
}
D= *_i32(a,uint32(d))
l=D
c:v= *_i32(a,uint32(l-16))
if v!=0{goto h
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
m:F= *(*int32)(unsafe.Add(a,_consts[52]))
n=F
goto f
j:p= *_i32(a,uint32(e)+312)
if p==0{goto n
}
C= *_i32(a,uint32(e)+328)
j=C
k=p-1
o:q= *_i32(a,uint32(j))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if k!=0{j=j+4
k=k-1
goto o
}
g=r
goto b
n:u=0
goto l
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i:K= *_i32(a,uint32(h)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=K
L=int32(*_u16(a,uint32(h)+80))
N=L|16
*_u16(a,uint32(h)+80)=uint16(N)
return
}
func Fn5839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,d,c,e,k,f,l,n,o,p,g,q,r,s,t,h int32
var b,i,u int32
var v int64
j=m.G0
d=j-16
m.G0=d
c= *_i32(a,uint32(l1)+16)
if c!=0{goto c
}
d:n=int32(*_u8(a,uint32(l1)+8))
if n!=0{goto e
}
f:if l2!=0{goto g
}
h:m.G0=d+16
return
c:e= *_i32(a,uint32(c)+4)
if e&64!=0{goto b
}
k= *_i32(a,uint32(c))
f=k-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
if e&128!=0{goto i
}
Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_i32(a,uint32(l1)+16)=0
goto d
i:Fn38023(m,c)
a=m.M
goto b
a:return
e:o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(d)+8)=o
v= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=v
Fn13803(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto f
g:g=(l2+28)& -8
if l3!=0{goto j
}
s=Fn11462(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=22
b=s
k: *_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=1
i=b+20
if l2!=0{goto l
}
m: *_i32(a,uint32(l1)+16)=b
u=0
*_u8(a,uint32(l2+i))=uint8(u)
goto h
j:q=Fn11413(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=150
b=q
goto k
l:base.MemoryCopy(m,i,l0,l2)
goto m
}
func Fn5902(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,p,g,h,e,q,i,f,b,r,s,t,u,d,v int32
var j,w,c,x,y,k,z,l,A,B int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
g=l2
f:h=0
if g==h{f=h
goto c
}
e=g
g:q=int32(*_u8(a,uint32(e+(l1-1))))
if 47!=q{goto h
}
f=l1+e-1
c:if f==0{goto d
}
b=f-l1
if b==0{goto d
}
r=int32(*_u8(a,uint32(l0)+100))
if r&128!=0{goto i
}
d=Fn11462(m,(b+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if b!=0{goto j
}
k:w=0
*_u8(a,uint32(b+j))=uint8(w)
c=d
l:x=Fn13298(m,l0+96,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k= *_i32(a,uint32(c)+4)
if k&64!=0{goto b
}
z= *_i32(a,uint32(c))
l=z-1
*_i32(a,uint32(c))=l
if l!=0{goto b
}
if k&128!=0{goto m
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:if x!=0{g=b
goto f
}
d:B=m.G0
m.G0=B+32
return
e:base.Wasm_trap_unreachable()
for{}
h:i=e-1
if i!=0{e=i
goto g
}
f=h
goto c
i:s= *(*int32)(unsafe.Add(a,_consts[53]))
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,l1,b,1)
a=m.M
u=m.ExcPending
if u==0{c=t
goto l
}
a:return
j:base.MemoryCopy(m,j,l1,b)
goto k
m:Fn38023(m,c)
a=m.M
goto b
}
func Fn5952(m*base.Module,l0 int64,l1 int64,l2 int32)int32{a:=m.M
var l,b,h,n,o,p,q,r,s,i,t,u,v,w,x,y int32
var c int32
var d,z,e,f,A,j,k,g,B int64
_,_,_,_=o,r,u,x
l=m.G0
b=l-144
m.G0=b
if l0==l1{goto e
}
h=8
n=Fn37754(m,b+h,h)
a=m.M
if n!=0{goto f
}
d=l1-l0
if d== -1{goto g
}
e= *_i64(a,uint32(b)+8)
f=d+1
if f&d==0{g=e
goto b
}
A=base.I64_rem_u_s(int64(-1),f)
j= -2-A
if uint64(e)<=uint64(j){g=e
goto b
}
h:i=8
t=Fn37754(m,b+i,i)
a=m.M
if t!=0{goto i
}
k= *_i64(a,uint32(b)+8)
if uint64(j)<uint64(k){goto h
}
g=k
b:B=base.I64_rem_u_s(g,f)
*_i64(a,uint32(l2))=B+l0
c:c=0
d:m.G0=b+144
return c
e: *_i64(a,uint32(l2))=l0
goto c
f:o=Fn11088(m,b+16,128,9516204,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[54]))
r=Fn11970(m,q,b+16,0)
a=m.M
s=m.ExcPending
if s==0{c= -1
goto d
}
a:return 0
g:z= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2))=z
goto c
i:u=Fn11088(m,b+16,128,9516204,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[54]))
x=Fn11970(m,w,b+16,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -1
goto d
}
func Fn6529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a2,G,b,a3,a4,a5,ae,af,H,d,I,k,ag,J,ah,ai int32
var s,t,aj,ak,a6,al,am,K,e,L,l,an,N,ao,ap,u int32
var v,aq,ar,a7,as,at,O,f,P,n,au,Q,av,aw,w,x int32
var ax,ay,a8,az,aA,R,g,S,o,aB,T,aC,aD,y,z,aE int32
var aF,a9,aG,aH,U,h,V,p,aI,W,aJ,aK,A,B,aL,aM int32
var ba,aN,aO,X,i,Y,q,aP,Z,aQ,aR,C,D,aS,aT,bb int32
var aU,aV,aa,j,ab,r,aW,ac,aX,aY,E,F,aZ,a0,bc,bd int32
var be,bf,ad int32
var a1,c int64
a2=m.G0
G=a2-16
m.G0=G
b=Fn6501(m,l2,G+12)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if b==0{goto k
}
ae=8847682
af=int32(*_u8(a,uint32(b)))
if af==0{goto l
}
H=b+1
d=ae
I=6
k=af
m:ag=int32(*_u8(a,uint32(d)))
if k!=ag{s=d
t=k
goto c
}
if ag==0{s=d
t=k
goto c
}
if I==0{s=d
t=k
goto c
}
J=1
ah=d+J
ai=int32(*_u8(a,uint32(H)))
if ai!=0{H=H+J
d=ah
I=I-J
k=ai
goto m
}
s=ah
t=0
c:aj=s
ak=t
n:a6=int32(*_u8(a,uint32(aj)))
if ak-a6==0{c=1
goto a
}
al=8508540
am=int32(*_u8(a,uint32(b)))
if am==0{goto o
}
K=b+1
e=al
L=3
l=am
p:an=int32(*_u8(a,uint32(e)))
if l!=an{u=e
v=l
goto d
}
if an==0{u=e
v=l
goto d
}
if L==0{u=e
v=l
goto d
}
N=1
ao=e+N
ap=int32(*_u8(a,uint32(K)))
if ap!=0{K=K+N
e=ao
L=L-N
l=ap
goto p
}
u=ao
v=0
d:aq=u
ar=v
q:a7=int32(*_u8(a,uint32(aq)))
if ar-a7==0{c=2
goto a
}
as=8459741
at=int32(*_u8(a,uint32(b)))
if at==0{goto r
}
O=b+1
f=as
P=4
n=at
s:au=int32(*_u8(a,uint32(f)))
if n!=au{w=f
x=n
goto e
}
if au==0{w=f
x=n
goto e
}
if P==0{w=f
x=n
goto e
}
Q=1
av=f+Q
aw=int32(*_u8(a,uint32(O)))
if aw!=0{O=O+Q
f=av
P=P-Q
n=aw
goto s
}
w=av
x=0
e:ax=w
ay=x
t:a8=int32(*_u8(a,uint32(ax)))
if ay-a8==0{c=3
goto a
}
az=8506053
aA=int32(*_u8(a,uint32(b)))
if aA==0{goto u
}
R=b+1
g=az
S=4
o=aA
v:aB=int32(*_u8(a,uint32(g)))
if o!=aB{y=g
z=o
goto f
}
if aB==0{y=g
z=o
goto f
}
if S==0{y=g
z=o
goto f
}
T=1
aC=g+T
aD=int32(*_u8(a,uint32(R)))
if aD!=0{R=R+T
g=aC
S=S-T
o=aD
goto v
}
y=aC
z=0
f:aE=y
aF=z
w:a9=int32(*_u8(a,uint32(aE)))
if aF-a9==0{c=4
goto a
}
aG=8829899
aH=int32(*_u8(a,uint32(b)))
if aH==0{goto x
}
U=b+1
h=aG
V=4
p=aH
y:aI=int32(*_u8(a,uint32(h)))
if p!=aI{A=h
B=p
goto g
}
if aI==0{A=h
B=p
goto g
}
if V==0{A=h
B=p
goto g
}
W=1
aJ=h+W
aK=int32(*_u8(a,uint32(U)))
if aK!=0{U=U+W
h=aJ
V=V-W
p=aK
goto y
}
A=aJ
B=0
g:aL=A
aM=B
z:ba=int32(*_u8(a,uint32(aL)))
if aM-ba==0{c=5
goto a
}
aN=8781732
aO=int32(*_u8(a,uint32(b)))
if aO==0{goto A
}
X=b+1
i=aN
Y=6
q=aO
B:aP=int32(*_u8(a,uint32(i)))
if q!=aP{C=i
D=q
goto h
}
if aP==0{C=i
D=q
goto h
}
if Y==0{C=i
D=q
goto h
}
Z=1
aQ=i+Z
aR=int32(*_u8(a,uint32(X)))
if aR!=0{X=X+Z
i=aQ
Y=Y-Z
q=aR
goto B
}
C=aQ
D=0
h:aS=C
aT=D
C:bb=int32(*_u8(a,uint32(aS)))
if aT-bb==0{c=6
goto a
}
aU=8506169
aV=int32(*_u8(a,uint32(b)))
if aV==0{goto D
}
aa=b+1
j=aU
ab=9
r=aV
E:aW=int32(*_u8(a,uint32(j)))
if r!=aW{E=j
F=r
goto i
}
if aW==0{E=j
F=r
goto i
}
if ab==0{E=j
F=r
goto i
}
ac=1
aX=j+ac
aY=int32(*_u8(a,uint32(aa)))
if aY!=0{aa=aa+ac
j=aX
ab=ab-ac
r=aY
goto E
}
E=aX
F=0
i:aZ=E
a0=F
F:bc=int32(*_u8(a,uint32(aZ)))
if a0-bc!=0{goto G
}
a1=7
H:c=a1
a:Fn11415(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
be=int32(*_u16(a,uint32(l2)+148))
if be==0{goto I
}
Fn11565(m,l3,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
J:ad=0
j:m.G0=G+16
return ad
b:return 0
k:a4=int32(*_u16(a,uint32(l2)+148))
if a4==0{goto K
}
Fn11567(m,l3,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
ad= -1
goto j
K: *_i32(a,uint32(l1)+8)=2
ad= -1
goto j
l:aj=ae
ak=0
goto n
o:aq=al
ar=0
goto q
r:ax=as
ay=0
goto t
u:aE=az
aF=0
goto w
x:aL=aG
aM=0
goto z
A:aS=aN
aT=0
goto C
D:aZ=aU
a0=0
goto F
G:a1=0
goto H
I: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
goto J
}
func Fn6575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,h,i,d,j,k,l,n,o,p,q,e,r,f,s int32
var t,u,v,w,x,y,z,A,c int32
var B int64
_=z
g=m.G0
b=g-32
m.G0=b
h=Fn6499(m,l2,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto d
}
e:j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto f
}
Fn11567(m,l3,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= -1
b:m.G0=b+32
return c
g:l=Fn13257(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=l
o=Fn6574(m,l2,b+16,base.I64_extend_i32_u(d))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto h
}
w=int32(*_u16(a,uint32(l2)+148))
if w==0{goto i
}
y= *_i32(a,uint32(l3))
z=Fn13302(m,y,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j:c=0
goto b
a:return 0
d:d= *_i32(a,uint32(b)+12)
if 0<d{goto g
}
goto e
f: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
h:q=int32(*_u8(a,uint32(b)+25))
if q==0{goto c
}
e= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(e))
f=r-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
s= *_i32(a,uint32(b)+16)
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:u=int32(*_u16(a,uint32(l2)+148))
if u==0{goto k
}
Fn11567(m,l3,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
goto b
k: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
i:x= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=x
B= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=B
goto j
}
func Fn6581(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var h,i,e,j int64
var o,b,f,c,p,q,r,k,l,s,n,g,t,u,v,w int32
var x,y,z,A,B,C,d int32
h=0
o=m.G0
b=o-48
m.G0=b
if h<l2{goto e
}
f:d=0
b:m.G0=b+48
return d
e:i=h
g:f= -1
c=Fn6501(m,l0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{d=f
goto b
}
q=Fn6494(m,l0,b+44,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto c
}
k= *_i32(a,uint32(b)+44)
l=base.B2i32(k!=36)
if l&base.B2i32(k!=42)!=0{goto c
}
e= *_i64(a,uint32(b)+16)
if e<2147483648{goto h
}
c:Fn11415(m,c)
a=m.M
s=m.ExcPending
if s==0{d=f
goto b
}
a:return 0
h:if l==0{goto i
}
x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=x
Fn6500(m,l0,b+24,base.I32_wrap_i64(e),0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
Fn11557(m,l1,c,A,b+24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=i+2
if j<l2{i=j
goto g
}
goto f
i:n=base.I32_wrap_i64(e)
g=Fn6495(m,l0,n)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if g==0{d=f
goto b
}
u= *_i32(a,uint32(b)+12)
Fn11556(m,l1,c,u,g,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
goto d
}
func Fn6703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aR,e,Z,l,g,aS,aa,x,aT,y,z,aU,ab,A,aV,B int32
var C,aW,ac,p,ad,aX,ae,af,h,ag,aY,aZ,a0,a1,a2,ah int32
var a3,ai,a4,a5,a6,f,b,D,q,a7,aj,i,ak,c,a8,al int32
var am,r,an,E,F,a9,ba,ao,s,ap,bb,G,aq,ar,as,at int32
var H,bc,au,bd,av,t,aw,I,J,be,bf,ax,u,ay,bg,K int32
var az,aA,aB,aC,L,bh,aD,bi,aE,aF,N,aG,O,P,bj,aH int32
var v,aI,aJ,Q,bk,bl,R,aK,aL,S,bm,aM,bn,d,bo,n int32
var o,j,bp,aN,bq,T,U,br,aO,bs,V,W,bt,aP,w,aQ int32
var k,X,bu,bv,bw,bx,by,bz,Y int32
var bA,bB int64
_,_=a1,bv
aR=m.G0
e=aR-32
m.G0=e
Z=e+24
l= *_i32(a,uint32(l1)+20)
g= *_i32(a,uint32(l2))
aS= *_i32(a,uint32(l1)+8)
aa=aS&4
if aa!=0{goto k
}
A=3
if uint32(l)<=uint32(g){h=A
goto b
}
aV= *_i32(a,uint32(l1)+16)
B=g
C=aV+g<<5+8
l:aW=int32(*_u8(a,uint32(C)))
if aW!=0{p=B
ad=A
goto f
}
ac=B+1
if l!=ac{B=ac
C=C+32
goto l
}
h=A
b:ag=h
m:switch ag-1{case 0:goto n
case 1:goto o
default:}
a0= *(*int32)(unsafe.Add(a,_consts[55]))
a1=Fn11970(m,a0,8648449,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
Y= -1
g:m.G0=e+32
return Y
h: *_i32(a,uint32(l3)+24)=ai
a4= *_i32(a,uint32(l0))
a5=Fn6516(m,a4,l3+24,l3+28)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
*_i32(a,uint32(l3)+32)=a5
f= *_i32(a,uint32(l3)+24)
b= *_i32(a,uint32(l3)+28)
D=0
if b<=D{i=D
goto i
}
q=D
p:a7=int32(*_u8(a,uint32(f+q)))
if a7==123{i=q
goto i
}
aj=q+1
if b!=aj{q=aj
goto p
}
q:if b<=0{goto r
}
am=0
if b!=1{goto s
}
at=f
H=am
t:bc=int32(*_u8(a,uint32(at)))
au=8
bd=int32(*_u16(a,uint32((bc^int32(uint32(H&65280)>>(uint(au)%32)))<<1)+uint32(_consts[56])))
d=bd^H<<(uint(au)%32)
a:bo=d&16383
*_u16(a,uint32(l3)+36)=uint16(bo)
n=0
o= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(l2))
bp= *_i32(a,uint32(l1)+8)
aN=bp&4
if aN!=0{goto u
}
if uint32(o)<=uint32(j){k=n
goto d
}
bs= *_i32(a,uint32(l1)+16)
V=j
W=bs+j<<5+8
v:bt=int32(*_u8(a,uint32(W)))
if bt!=0{w=V
goto j
}
aP=V+1
if o!=aP{V=aP
W=W+32
goto v
}
k=n
d:X=k
w:if X==0{goto x
}
bx= *_i32(a,uint32(l0))
by=Fn6515(m,bx,X,l3+40,l3+44)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
*_i32(a,uint32(l3)+48)=by
Y=0
goto g
n:ah= *_i32(a,uint32(e)+20)
a3= *_i32(a,uint32(ah)+16)
*_i32(a,uint32(l3)+28)=a3
ai=ah+20
goto h
o:bB= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e))=bB
aY=Fn11088(m,l3,22,9012999,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
*_i32(a,uint32(l3)+28)=aY
ai=l3
goto h
f:if uint32(l)<=uint32(p){h=ad
goto b
}
if aa!=0{goto y
}
aX= *_i32(a,uint32(l1)+16)
ae=aX+p<<5
af= *_i32(a,uint32(ae)+24)
if af!=0{goto z
}
bA= *_i64(a,uint32(ae)+16)
*_i64(a,uint32(Z))=bA
A:h=2
goto b
k:x=3
if uint32(l)<=uint32(g){h=x
goto b
}
aT= *_i32(a,uint32(l1)+16)
y=g
z=aT+g<<4+8
B:aU=int32(*_u8(a,uint32(z)))
if aU!=0{p=y
ad=x
goto f
}
ab=y+1
if l!=ab{y=ab
z=z+16
goto B
}
h=x
goto b
y: *_i64(a,uint32(Z))=base.I64_extend_i32_u(p)
goto A
z: *_i32(a,uint32(e+20))=af
ag=1
goto m
c:return 0
C:if c<=0{goto D
}
aE=f+i
aF=0
if c!=1{goto E
}
aL=aE
S=aF
F:bm=int32(*_u8(a,uint32(aL)+1))
aM=8
bn=int32(*_u16(a,uint32((bm^int32(uint32(S&65280)>>(uint(aM)%32)))<<1)+uint32(_consts[56])))
d=bn^S<<(uint(aM)%32)
goto a
e:if b<=0{goto G
}
av=0
if b!=1{goto H
}
aC=f
L=av
I:bh=int32(*_u8(a,uint32(aC)))
aD=8
bi=int32(*_u16(a,uint32((bh^int32(uint32(L&65280)>>(uint(aD)%32)))<<1)+uint32(_consts[56])))
d=bi^L<<(uint(aD)%32)
goto a
J:if i^-1+b==c{goto e
}
if c!=0{goto C
}
goto e
i:if b==i{goto q
}
ak=i+1
if b<=ak{goto e
}
c=0
K:a8=int32(*_u8(a,uint32(c+(f+ak))))
if a8==125{goto J
}
al=c+1
if i^-1+b!=al{c=al
goto K
}
goto e
r:d=0
goto a
s:r=f
an=b&2147483646
E=am
L:F=1
a9=int32(*_u8(a,uint32(r+F)))
ba=int32(*_u8(a,uint32(r)))
ao=65280
s=8
ap=int32(*_u16(a,uint32((ba^int32(uint32(E&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[56])))
bb=int32(*_u16(a,uint32((a9^int32(uint32((ap^E<<(uint(s)%32))&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[56])))
G=bb^ap<<(uint(s)%32)
aq=2
ar=r+aq
as=an-aq
if as!=0{r=ar
an=as
E=G
goto L
}
if b&1==0{d=G
goto a
}
at=ar
H=G
goto t
G:d=0
goto a
H:t=f
aw=b&2147483646
I=av
M:J=1
be=int32(*_u8(a,uint32(t+J)))
bf=int32(*_u8(a,uint32(t)))
ax=65280
u=8
ay=int32(*_u16(a,uint32((bf^int32(uint32(I&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[56])))
bg=int32(*_u16(a,uint32((be^int32(uint32((ay^I<<(uint(u)%32))&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[56])))
K=bg^ay<<(uint(u)%32)
az=2
aA=t+az
aB=aw-az
if aB!=0{t=aA
aw=aB
I=K
goto M
}
if b&1==0{d=K
goto a
}
aC=aA
L=K
goto I
D:d=0
goto a
E:N=aE
aG=c&2147483646
O=aF
N:P=1
bj=int32(*_u8(a,uint32(N+P)))
aH=65280
v=8
aI=int32(*_u16(a,uint32((bj^int32(uint32(O&aH)>>(uint(v)%32)))<<(uint(P)%32))+uint32(_consts[56])))
aJ=2
Q=N+aJ
bk=int32(*_u8(a,uint32(Q)))
bl=int32(*_u16(a,uint32((int32(uint32((aI^O<<(uint(v)%32))&aH)>>(uint(v)%32))^bk)<<(uint(P)%32))+uint32(_consts[56])))
R=bl^aI<<(uint(v)%32)
aK=aG-aJ
if aK!=0{N=Q
aG=aK
O=R
goto N
}
if c&1==0{d=R
goto a
}
aL=Q
S=R
goto F
j:if uint32(o)<=uint32(w){k=n
goto d
}
aQ= *_i32(a,uint32(l1)+16)
if aN!=0{goto O
}
k=aQ+w<<5
goto d
u:if uint32(o)<=uint32(j){k=n
goto d
}
bq= *_i32(a,uint32(l1)+16)
T=j
U=bq+j<<4+8
P:br=int32(*_u8(a,uint32(U)))
if br!=0{w=T
goto j
}
aO=T+1
if o!=aO{T=aO
U=U+16
goto P
}
k=n
goto d
O:X=aQ+w<<4
goto w
x:bu= *(*int32)(unsafe.Add(a,_consts[55]))
bv=Fn11970(m,bu,8648449,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto c
}
Y= -1
goto g
}
func Fn6976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,j,d,k,l,n,o,p,q,r,s,c,t int32
var e,u,f,v,w,x,y,z int32
var A int64
_=y
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l2)+uint32(_consts[57]))
if h==36{goto c
}
d: *_i64(a,uint32(l2)+uint32(_consts[59]))=0
e: *_i32(a,uint32(b)+8)=2
f:r= *_i32(a,uint32(l2))
s=int32(*_u16(a,uint32(r)+148))
if s!=1{goto g
}
x= *_i32(a,uint32(l2)+uint32(_consts[60]))
y=Fn13301(m,x,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
h:n= *_i32(a,uint32(l2))
o= *_i32(a,uint32(l2)+uint32(_consts[59]))
Fn6502(m,n,d,o,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11415(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto f
c:i= *_i32(a,uint32(l2)+uint32(_consts[58]))
j= *_i32(a,uint32(l2)+uint32(_consts[59]))
d=Fn6495(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{goto h
}
l= *_i32(a,uint32(l2)+uint32(_consts[57]))
if l==36{goto e
}
goto d
a:return
g:c= *_i32(a,uint32(b))
t=int32(*_u8(a,uint32(b)+8))
if t!=10{goto i
}
e= *_i32(a,uint32(c)+8)
u= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=u
*_i32(a,uint32(l1))=e
if f&65280!=0{goto j
}
k:Fn13803(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
i:A= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=A
*_i32(a,uint32(l1))=c
goto b
j:v= *_i32(a,uint32(e))
*_i32(a,uint32(e))=v+1
goto k
}
func Fn7191(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,b,C,D,E,g,h,o,F,G,p,H,q,c int32
var i,I,r,j,s,d,e,t,J,K,u,k,v,l,f,w int32
var L,N,O,x,P,Q,R,S,T int32
var y,U,V,n,W int64
_=U
z=m.G0
A=m.G4
if z-A<65536{goto h
}
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
D=Fn11538(m,C,9223099,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D== -1{goto a
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g-16))
if h==0{goto i
}
q=h+104
c= *_i32(a,uint32(b)+12)
y= *_i64(a,uint32(c)+8)
if y==0{goto j
}
n=y
k:i= *_i32(a,uint32(q)+16)
I= *_i32(a,uint32(q)+12)
r= *_i32(a,uint32(i+(I|base.I32_wrap_i64(n))<<2))
if r== -1{goto l
}
j=r+i
s= *_i32(a,uint32(j)+24)
if s==c{l=j
goto d
}
d=j
e=s
m:W= *_i64(a,uint32(d)+16)
if W!=n{goto c
}
if e==0{goto c
}
t= *_i32(a,uint32(e)+16)
J= *_i32(a,uint32(c)+16)
if t!=J{goto c
}
K=Fn37983(m,e+20,c+20,t)
a=m.M
if K==0{l=d
goto d
}
c:u= *_i32(a,uint32(d)+12)
if u== -1{goto n
}
k=u+i
v= *_i32(a,uint32(k)+24)
if v!=c{d=k
e=v
goto m
}
l=k
d:f=l
e:if f==0{goto f
}
w= *_i32(a,uint32(f))
L=int32(*_u8(a,uint32(w)+4))
if L&4!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=3
a:m.G0=b+16
return
h:base.Wasm_trap_unreachable()
for{}
b:return
i:o= *(*int32)(unsafe.Add(a,_consts[61]))
if o!=0{goto q
}
r:p=0
Fn13876(m,p,8521472,p)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
q:F= *_i32(a,uint32(o)+16)
G= *(*int32)(unsafe.Add(a,_consts[62]))
if F==G{goto a
}
goto r
f:O=int32(*_u8(a,uint32(g-24)))
if O==0{goto g
}
x= *_i32(a,uint32(g-32))
P= *_i32(a,uint32(b)+12)
Q= *_i32(a,uint32(x)+20)
R= *_i32(a,uint32(Q)+40)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,P,2,0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S==0{goto g
}
*_i32(a,uint32(l1)+8)=3
goto a
j:U=Fn13772(m,c)
a=m.M
V= *_i64(a,uint32(c)+8)
n=V
goto k
l:f=0
goto e
n:f=0
goto e
o:N= *_i32(a,uint32(w)+20)
if N!=h{goto f
}
goto p
g: *_i32(a,uint32(l1)+8)=2
goto a
}
func Fn7276(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,g,o,e,p,q,r,s,t,f,u,h int32
var c,d,v,i,w int32
_=s
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
l=Fn11538(m,k,9223099,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(b)+28)
e=Fn13252(m,28088176,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto c
}
f= *_i32(a,uint32(l0)+16)
Fn13803(m,f+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h= *_i32(a,uint32(e)+20)
c=Fn37997(m,h)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto d
}
e:w=0
*_u8(a,uint32(c+i))=uint8(w)
*_i32(a,uint32(f)+40)=262
*_i32(a,uint32(f)+32)=d
*_i32(a,uint32(g-16))=e
*_i64(a,uint32(g-12))=0
b:m.G0=b+32
return
a:return
c:q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=q
r= *(*int32)(unsafe.Add(a,_consts[62]))
s=Fn11991(m,r,0,8457328,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:base.MemoryCopy(m,i,h,c)
goto e
}
func Fn7348(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,o,p,q,d,r,e,f,s,t,g,u,h int32
var v,w,i,x,c,y,z,A,B,C,D,j int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o!=0{goto d
}
q= *(*int32)(unsafe.Add(a,_consts[63]))
if q!=2{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[64]))
if e==0{goto f
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if t==0{goto g
}
x= *_i32(a,uint32(e)+28)
c=m.T0[x].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{goto h
}
i: *_i32(a,uint32(l1))=c
D= *_i32(a,uint32(c)+4)
if D&64!=0{goto j
}
j=262
k: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
e:d=0
Fn13876(m,d,8875370,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:f=0
Fn13876(m,f,8664051,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:g=0
Fn10898(m,g,2,9556627,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=Fn7353(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1))=h
w= *_i32(a,uint32(h)+4)
if w&64!=0{goto l
}
i=262
m: *_i32(a,uint32(l1)+8)=i
goto b
l:i=6
goto m
h:z= *(*int32)(unsafe.Add(a,_consts[66]))
A= *_i32(a,uint32(z))
*_i32(a,uint32(b))=A
B= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(b)+4)=B+20
Fn13876(m,0,9523060,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:j=6
goto k
}
func Fn7511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,u,v,h,i,j,d int64
var w,b,k,x,y,e,z,A,B,C,D,f,l,g,n,E int32
var o,F,G,p,q,H,r,I,s,J,t int32
_=z
c=0
w=m.G0
b=w-16
m.G0=b
k=l0-8
x= *_i32(a,uint32(k))
if x!=0{goto c
}
f=l0-72
l= *_i32(a,uint32(f))
if l!=0{goto d
}
e:n=0
Fn13876(m,n,9022258,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=c
b: *_i64(a,uint32(l1))=d
f:t=0
g:m.G0=b+16
return t
c:y= *_i32(a,uint32(l0)+16)
e=0
z=Fn13433(m,l0,y,k,8478461,5,b,e,e,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(b)+8))
switch B{case 0:t= -1
goto g
default:case 4:goto h
}
v=Fn13641(m,b,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=v
i: *_i64(a,uint32(l1))=h
Fn13803(m,b)
a=m.M
D=m.ExcPending
if D==0{goto f
}
a:return 0
h:u= *_i64(a,uint32(b))
h=u
goto i
j:o= *_i32(a,uint32(l0-44))
if uint32(o)<=3{goto k
}
p=g
l:q=Fn7461(m,f,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q==0{goto m
}
r=q
i=c
n:j=i+1
I= *_i32(a,uint32(r)+24)
s=Fn7461(m,f,I,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if s!=0{r=s
i=j
goto n
}
d=j
goto b
d:g= *_i32(a,uint32(l))
if g!=0{goto j
}
goto e
k:F=int32(*_u8(a,uint32(o)+uint32(_consts[68])))
G= *_i32(a,uint32(g+F))
p=G
goto l
m:d=c
goto b
}
func Fn7691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,c,h,d,i,t,e,u,v,j,w,x,y,k,z int32
var l,f,n,o,p,q,r,s int32
g=0
if l0==g{goto a
}
b=l0
c=g
c:h= *_i32(a,uint32(b)+44)
if h==0{goto d
}
d=h
h:i= *_i32(a,uint32(d)+8)
if i==0{goto b
}
t=Fn37990(m,i,9021539)
a=m.M
if t!=0{goto b
}
e= *_i32(a,uint32(d)+36)
if l2==0{goto e
}
if e==0{goto e
}
u= *_i32(a,uint32(e)+8)
v=Fn37990(m,u,l2)
a=m.M
if v!=0{goto b
}
i:w= *_i32(a,uint32(d)+12)
x= *_i32(a,uint32(w)+40)
y=Fn37990(m,x,l1)
a=m.M
if y==0{s=b
goto f
}
d:k= *_i32(a,uint32(b)+12)
if k==0{goto g
}
z= *_i32(a,uint32(b)+4)
switch z-5{case 0,9:goto g
default:}
b=k
c=c+1
goto c
f:return s
a:s=0
goto f
b:j= *_i32(a,uint32(d)+24)
if j!=0{d=j
goto h
}
goto d
e:if l2|e==0{goto i
}
goto b
g:l= *_i32(a,uint32(b)+24)
if l!=0{b=l
goto c
}
if c==0{goto a
}
f=1-c
n=b
j:o= *_i32(a,uint32(n)+20)
p= *_i32(a,uint32(o)+24)
if p!=0{b=p
c=0-f
goto c
}
q=1
r=f+q
if r!=q{f=r
n=o
goto j
}
goto a
goto a
}
func Fn7733(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,d,o,p,q,r,s,g,h,t,i,e,j,b,u,k int32
var v,f,w,l,x int32
var c int64
n=m.G0
d=n-16
m.G0=d
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(d)+4)=p
*_i32(a,uint32(d))=d+12
q=Fn11538(m,o,9242667,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(s-8))
if g==0{goto c
}
i= *_i32(a,uint32(g)+84)
if i!=0{goto d
}
l=0
Fn13876(m,l,8845845,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=d+16
return
a:return
c:h=0
Fn13876(m,h,8520821,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:e=i
e:j= *_i32(a,uint32(e))
if j!=0{e=j+60
goto e
}
b=Fn11441(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(e))=b
c=0
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
k=1
*_i32(a,uint32(b)+16)=k
v= *_i32(a,uint32(d)+12)
f= *_i32(a,uint32(v))
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+k
*_i32(a,uint32(b)+48)=776
*_i32(a,uint32(b)+40)=f
goto b
}
func Fn7822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,o,c,p,q,d,e,b,f,r,s,t,g,h,u int32
var v,w,x,y,z,A,i,j,k,B,C int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
c=o-32
m.G0=c
p=int32(*_u8(a,uint32(l0)+8))
if p!=7{goto e
}
f:d= *_i32(a,uint32(l2))
if d==0{goto b
}
e=l3+72
b=l2
f=d
g:r= *_i32(a,uint32(l3)+56)
if r!=0{goto b
}
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b+4))
g=Fn13251(m,s,f,t-1)
a=m.M
if g!=0{goto h
}
v=int32(*_u8(a,uint32(b+8)))
if v==0{goto c
}
k=9051144
i:B= *_i32(a,uint32(b))
*_i32(a,uint32(c))=B
Fn7818(m,l3,k,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=c+32
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(c)+16)=8913584
Fn7818(m,l3,8635152,c+16)
a=m.M
q=m.ExcPending
if q==0{goto f
}
a:return
c:i=b+24
j= *_i32(a,uint32(i))
if j!=0{b=i
f=j
goto g
}
goto b
j:Fn13516(m,e,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b+12))
y= *_i32(a,uint32(h))
m.T0[y].(func(*base.Module,int32,int32,int32))(m,g,l1+x,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn13519(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
h:h=b+16
u= *_i32(a,uint32(h))
if u!=0{goto j
}
k=9563830
goto i
}
func Fn7989(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,x,y,z,A,k,d,B,l,C,D,g int32
var h,E,c,F,i,e,n,j,o,p,f,G,q,r,H,I int32
var J int32
var s,K int64
_=H
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+12
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+16
v=Fn11538(m,u,8572097,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto c
}
s= *_i64(a,uint32(b)+16)
if s<=0{goto d
}
k=base.I32_wrap_i64(s)
d=Fn11462(m,(k+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+28)
K=int64(*_u32(a,uint32(b)+12))
g=0
h=base.I32_wrap_i64(K)
E=m.G0
c=E-240
m.G0=c
Fn2843(m,c)
a=m.M
F=7936
*_u16(a,uint32(c)+228)=uint16(F)
*_i32(a,uint32(c)+224)=g
if h!=0{goto e
}
f:H=Fn37024(m,c,l,C)
a=m.M
m.G0=c+240
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
I= *_i32(a,uint32(b)+16)
J=0
*_u8(a,uint32(l+I))=uint8(J)
b:m.G0=b+32
return
a:return
c:x= *(*int32)(unsafe.Add(a,_consts[61]))
Fn7880(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
d:z= *(*int32)(unsafe.Add(a,_consts[70]))
Fn11514(m,z,1,9435437,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
e:i=g
e=g
g:if i==136{goto h
}
j=i
i:o=136-j
p=h-e
if uint32(o)<uint32(p){goto j
}
f=p
k:Fn36923(m,c,D+e,j,f)
a=m.M
G= *_i32(a,uint32(c)+224)
q=G+f
*_i32(a,uint32(c)+224)=q
r=f+e
if uint32(r)<uint32(h){i=q
e=r
goto g
}
goto f
h:Fn36922(m,c)
a=m.M
n=0
*_i32(a,uint32(c)+224)=n
j=n
goto i
j:f=o
goto k
}
func Fn8439(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,e,i,r,j,s,t,u,v,k,w,x,b,y int32
var f,z,l,A,B,g,c,C,D,E,F,h,G,n,H,d int32
Fn8376(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l0)+8))
if p==0{goto c
}
Fn13803(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
*_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(l0)+8)=e
i= *_i32(a,uint32(l0)+24)
if i==e{goto c
}
Fn13460(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
c:j= *_i32(a,uint32(l0)+96)
s= *_i32(a,uint32(j)+64)
t= *_i32(a,uint32(s)+4)
u=m.T0[t].(func(*base.Module,int32)int32)(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{d= -1
goto b
}
k= *_i32(a,uint32(l0)+96)
w= *_i32(a,uint32(k)+64)
x= *_i32(a,uint32(w)+8)
b=m.T0[x].(func(*base.Module,int32)int32)(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=l
*_i32(a,uint32(l0)+4)=z
*_i32(a,uint32(l0))=f
if l&65280!=0{goto d
}
e:B= *_i32(a,uint32(b))
g= *_i32(a,uint32(B)+16)
*_i32(a,uint32(l0)+16)=g
c=0
C= *_i32(a,uint32(g)+296)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,g,b,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+24)=D
Fn8376(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i64(a,uint32(l0)+64)=0
h= *_i32(a,uint32(l0)+24)
if h==0{d=c
goto b
}
G= *_i32(a,uint32(h)+64)
n= *_i32(a,uint32(G)+20)
if n==0{d=c
goto b
}
m.T0[n].(func(*base.Module,int32))(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=c
b:return d
a:return 0
d:A= *_i32(a,uint32(f))
*_i32(a,uint32(f))=A+1
goto e
}
func Fn8481(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,e,t,T,u,U,v,w,V,x,y,z,A,W,B,c int32
var C,X,D,Y,Z,E,aa,F,ab,G,H,f,ac,I,j,k int32
var ad,ae,b,l,af,J,n,K,g,h,L,ag,ah,N,o,O int32
var p,q,r,ai,aj,P,ak,d,al,Q int32
var i,am,an,R,ao,ap,s,aq int64
_=ao
S=m.G0
e=S-16
m.G0=e
t=1
T= *_i32(a,uint32(l0)+28)
if T!=t{goto j
}
w=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto k
}
x=1
y=w
z=9
A=18
l:Fn11503(m,z,x,0,A,y)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
e:m.G0=e+16
return
k:B= *_i32(a,uint32(l0)+16)
c=B-88
C= *_i32(a,uint32(w))
X= *_i32(a,uint32(B-8))
if X==0{goto m
}
ad=Fn8471(m,e,c,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad== -1{goto n
}
b= *_i32(a,uint32(e)+8)
R= *_i64(a,uint32(b)+8)
if R==0{goto o
}
s=R
p:l= *_i32(a,uint32(c)+16)
af= *_i32(a,uint32(c)+12)
J= *_i32(a,uint32(l+(af|base.I32_wrap_i64(s))<<2))
if J== -1{goto q
}
n=J+l
K= *_i32(a,uint32(n)+24)
if K==b{p=n
goto f
}
g=n
h=K
r:aq= *_i64(a,uint32(g)+16)
if aq!=s{goto c
}
if h==0{goto c
}
L= *_i32(a,uint32(h)+16)
ag= *_i32(a,uint32(b)+16)
if L!=ag{goto c
}
ah=Fn37983(m,h+20,b+20,L)
a=m.M
if ah==0{p=g
goto f
}
c:N= *_i32(a,uint32(g)+12)
if N== -1{goto s
}
o=N+l
O= *_i32(a,uint32(o)+24)
if O!=b{g=o
h=O
goto r
}
p=o
f:q=p
g:r=base.B2i32(q!=0)
ai=int32(*_u8(a,uint32(b)+4))
if ai&64!=0{d=r
goto a
}
aj= *_i32(a,uint32(b))
P=aj-1
*_i32(a,uint32(b))=P
if P!=0{d=r
goto a
}
Fn11415(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
d=r
a:al= *(*int32)(unsafe.Add(a,_consts[61]))
if al!=0{goto e
}
if d!=0{goto t
}
Q=2
u: *_i32(a,uint32(l1)+8)=Q
goto e
j:u=1
Fn11502(m,u,u)
a=m.M
U=m.ExcPending
if U==0{v=0
x=v
y=0
z=t
A=v
goto l
}
b:return
m:i=int64(*_u32(a,uint32(C)+8))
D=0
Y=int32(*_u8(a,uint32(c)+8))
if Y&4!=0{goto v
}
F= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(F+(ab|base.I32_wrap_i64(i))<<2))
if G== -1{j=D
goto d
}
H=G
w:f=H+F
an= *_i64(a,uint32(f)+16)
if an!=i{goto h
}
ac= *_i32(a,uint32(f)+24)
if ac!=0{goto h
}
k=f
i:d=base.B2i32(k!=0)
goto a
d:k=j
goto i
v:am=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(am){goto x
}
y:k=0
goto i
x:Z= *_i32(a,uint32(c)+16)
E=Z+base.I32_wrap_i64(i)<<4
aa=int32(*_u8(a,uint32(E)+8))
if aa!=0{j=E
goto d
}
goto y
z:j=D
goto d
h:I= *_i32(a,uint32(f)+12)
if I!= -1{H=I
goto w
}
goto z
n:d=1
goto a
o:ao=Fn13772(m,b)
a=m.M
ap= *_i64(a,uint32(b)+8)
s=ap
goto p
q:q=0
goto g
s:q=0
goto g
t:Q=3
goto u
}
func Fn8667(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,e,l,c,n,o,p,q,f,r,s,d,g,h int32
var t,u,i,v,w int32
var x,y,z,A,B,C int64
_=v
j=m.G0
b=j-128
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+56)=0
if k!=2{goto c
}
o=int32(*_u8(a,uint32(l0)+56))
if o!=7{goto d
}
q= *_i32(a,uint32(l0)+48)
f=l0- -64
r=Fn11608(m,f,b+80,b+60,b+56)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto e
}
Fn11603(m,b+60)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
x= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=x
y= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+24)=z
A= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=A
B= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+40)=B
C= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+48)=C
i=0
v=Fn8668(m,q,b+8,b+60,i,l1,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+128
return
c:e=2
Fn11502(m,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:Fn11503(m,9,1,0,6,l0+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:d= *_i32(a,uint32(b)+56)
if d!=0{goto f
}
g=9
g:if d!=0{goto h
}
h=12
i:Fn11503(m,g,2,d,h,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:g=2
goto g
h:h=0
goto i
}
func Fn8669(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,e,l,c,n,o,p,q,f,r,s,d,g,h int32
var t,u,i,v,w int32
var x,y,z,A,B,C int64
_=v
j=m.G0
b=j-128
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+56)=0
if k!=2{goto c
}
o=int32(*_u8(a,uint32(l0)+56))
if o!=7{goto d
}
q= *_i32(a,uint32(l0)+48)
f=l0- -64
r=Fn11608(m,f,b+80,b+60,b+56)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto e
}
Fn11603(m,b+60)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
x= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=x
y= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+24)=z
A= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=A
B= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+40)=B
C= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+48)=C
i=0
v=Fn8668(m,q,b+8,b+60,l1,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+128
return
c:e=2
Fn11502(m,e,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d:Fn11503(m,9,1,0,6,l0+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:d= *_i32(a,uint32(b)+56)
if d!=0{goto f
}
g=9
g:if d!=0{goto h
}
h=12
i:Fn11503(m,g,2,d,h,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:g=2
goto g
h:h=0
goto i
}
func Fn8688(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,l,v,c,w,x,n,o,y,d,p,z,q,r,s int32
var t,A,e,f,g,h,B,i,j,C,D,u int32
b=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto f
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto g
}
n=1
o=Fn11520(m,c,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if o!=0{d=o
goto c
}
e=9
f=c
g=n
h=4
d:Fn11503(m,e,g,0,h,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
b:j=Fn8686(m,d+20,z,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
i:i=base.B2i32(t!=0)
goto b
e:i=0
goto b
f:l=1
Fn11502(m,l,2)
a=m.M
v=m.ExcPending
if v==0{e=l
f=b
g=b
h=b
goto d
}
a:return
c:p=1
z= *_i32(a,uint32(d)+16)
if k==p{goto e
}
q=int32(*_u8(a,uint32(l0)+72))
if q==3{i=p
goto b
}
r=2
if q==r{goto e
}
s=l0- -64
t=Fn11523(m,s,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if t!=2{goto i
}
e=9
f=s
g=2
h=r
goto d
g:x= *_i32(a,uint32(c))
d=x
goto c
h: *_i32(a,uint32(l1))=j
D= *_i32(a,uint32(j)+4)
if D&64!=0{goto j
}
u=262
k: *_i32(a,uint32(l1)+8)=u
return
j:u=6
goto k
}
func Fn8699(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,h,t,i,u,f,v,j,w,x,k,l,n,o,y int32
var g,p,z,A,c,d,B,q,C int32
var r,D,s int64
_=z
e=m.G0
b=e+ -64
m.G0=b
h=1
t= *_i32(a,uint32(l0)+28)
if t!=h{goto c
}
f=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto d
}
j=1
w=Fn11526(m,f,e+-8,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
k=j
l=f
n=9
f:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g:m.G0=b- -64
return
b:g=base.I32_wrap_i64(s)
p=8
*_i32(a,uint32(b)+52)=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(g,p)
z=Fn14060(m,1,e+-12,b,40)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=Fn37997(m,b)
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
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
C=0
*_u8(a,uint32(c+q))=uint8(C)
goto g
e:D= *_i64(a,uint32(b)+56)
s=D
goto b
c:i=1
Fn11502(m,i,i)
a=m.M
u=m.ExcPending
if u==0{k=0
l=0
n=h
goto f
}
a:return
d:r= *_i64(a,uint32(f))
*_i64(a,uint32(b)+56)=r
s=r
goto b
h:base.MemoryCopy(m,q,b,c)
goto i
}
func Fn8779(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,B,j,C,k,D,E,l,F,e,f,g,n,o int32
var G,H,I,p,J,h,q,r,s,t,K,i,u,L,v,N int32
var w,O,P,Q,c,d,R,x,S,y int32
z=m.G0
b=z-4112
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=0{goto e
}
j= *_i32(a,uint32(l0)+16)
C=int32(*_u8(a,uint32(j)+56))
if C!=9{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[71]))
l= *_i32(a,uint32(j)+48)
F= *_i32(a,uint32(l)+16)
if E!=F{goto g
}
v= *_i32(a,uint32(l)+20)
N=int32(*_u8(a,uint32(v)+100))
if N&64==0{goto h
}
P=Fn11240(m,v,b+15)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto i
}
y=2
j: *_i32(a,uint32(l1)+8)=y
b:m.G0=b+4112
return
e:Fn11501(m)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
f:k=0
Fn13876(m,k,9052618,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:e=0
f= *(*int32)(unsafe.Add(a,_consts[27]))
if f==e{i=e
goto c
}
g= *_i32(a,uint32(f)+12)
n=int32(*_u8(a,uint32(g)))
if n==1{t=g
goto d
}
o= *_i32(a,uint32(f))
G=int32(*_u8(a,uint32(o)+24))
if G&252==204{goto k
}
h=g
q=n
l:switch q-1{case 0:t=h
goto d
case 1:goto m
default:i=e
}
c:u=i
n: *_i32(a,uint32(b))=u
Fn13878(m,9049063,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
d:K= *_i32(a,uint32(t)+8)
i=K+20
goto c
m:r= *_i32(a,uint32(h)+8)
if r!=0{goto o
}
s=8749315
p:u=s
goto n
k:H= *(*int32)(unsafe.Add(a,_consts[72]))
I= *_i32(a,uint32(o)+16)
p= *_i32(a,uint32(H+I<<2))
J=int32(*_u8(a,uint32(p)))
h=p
q=J
goto l
o:s=r+20
goto p
h:w=0
Fn13876(m,w,9052618,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
i:c=Fn37997(m,b+15)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
x=d+20
if c!=0{goto q
}
r: *_i32(a,uint32(l1))=d
S=0
*_u8(a,uint32(c+x))=uint8(S)
y=262
goto j
q:base.MemoryCopy(m,x,b+15,c)
goto r
}
func Fn8884(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,d,f,c,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,g,h int32
var e,D int64
_=B
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
d=28095864
d:f= *_i32(a,uint32(d))
if f!=0{goto e
}
f:h=d+4
if uint32(h)<28099960{d=h
goto d
}
g:m.G0=b+16
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto g
}
a:return
e:c=f
h:o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=o
e= *_i64(a,uint32(c))
if 0<=e{goto i
}
Fn11553(m,b,8418371,3,base.F64_convert_i64_u(e))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=int32(*_u8(a,uint32(c)+36))
Fn11552(m,b,8651686,6,s&1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+12)
v=int32(*_u16(a,uint32(c)+34))
Fn11556(m,b,8827035,8,u,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
D= *_i64(a,uint32(c)+24)
Fn11550(m,b,8587883,7,D)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(c)+8)
A=int32(*_u16(a,uint32(c)+32))
B=Fn13293(m,y,z,A,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g= *_i32(a,uint32(c)+16)
if g!=0{c=g
goto h
}
goto f
i:Fn11550(m,b,8418371,3,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn9677(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,g,o,p,d,q,r,s,t,u,v,w,x,h,e,f int32
var i,b,c,y,j,k,l int32
if l1!=0{goto e
}
e=l0
f:f= *_i32(a,uint32(e)+8)
if f==0{goto b
}
i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
b=i-f
c=Fn11462(m,(b+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
k=0
*_u8(a,uint32(b+j))=uint8(k)
return k
c:return l
e:n=int32(*_u8(a,uint32(l0)+172))
if n==0{goto i
}
j:x= *_i32(a,uint32(l0)+168)
if x!=0{goto k
}
h=0
l:e=l0+h
goto f
i:g=l0+168
Fn9766(m,l0,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+168)
if p==0{goto d
}
d=l0+84
q=Fn9752(m,d,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{l= -1
goto c
}
s= *_i32(a,uint32(g))
t=Fn9770(m,d,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
Fn9780(m,d,23633176)
a=m.M
v=m.ExcPending
if v==0{base.MemoryFill(m,d,int32(0),int32(84))
return-1
}
a:return 0
d:w=1
*_u8(a,uint32(l0)+172)=uint8(w)
goto j
k:h=84
goto l
b: *_i32(a,uint32(l2)+8)=1
l=0
goto c
g:base.MemoryCopy(m,j,f,b)
goto h
}
func Fn9689(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,g,o,p,d,q,r,s,t,u,v,w,x,h,e,f int32
var i,b,c,y,j,k,l int32
if l1!=0{goto e
}
e=l0
f:f= *_i32(a,uint32(e))
if f==0{goto b
}
i= *_i32(a,uint32(e)+4)
if i==0{goto b
}
b=i-f
c=Fn11462(m,(b+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
k=0
*_u8(a,uint32(b+j))=uint8(k)
return k
c:return l
e:n=int32(*_u8(a,uint32(l0)+172))
if n==0{goto i
}
j:x= *_i32(a,uint32(l0)+168)
if x!=0{goto k
}
h=0
l:e=l0+h
goto f
i:g=l0+168
Fn9766(m,l0,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+168)
if p==0{goto d
}
d=l0+84
q=Fn9752(m,d,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{l= -1
goto c
}
s= *_i32(a,uint32(g))
t=Fn9770(m,d,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
Fn9780(m,d,23633176)
a=m.M
v=m.ExcPending
if v==0{base.MemoryFill(m,d,int32(0),int32(84))
return-1
}
a:return 0
d:w=1
*_u8(a,uint32(l0)+172)=uint8(w)
goto j
k:h=84
goto l
b: *_i32(a,uint32(l2)+8)=1
l=0
goto c
g:base.MemoryCopy(m,j,f,b)
goto h
}
func Fn9695(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,g,o,p,d,q,r,s,t,u,v,w,x,h,e,f int32
var i,b,c,y,j,k,l int32
if l1!=0{goto e
}
e=l0
f:f= *_i32(a,uint32(e)+56)
if f==0{goto b
}
i= *_i32(a,uint32(e)+60)
if i==0{goto b
}
b=i-f
c=Fn11462(m,(b+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
k=0
*_u8(a,uint32(b+j))=uint8(k)
return k
c:return l
e:n=int32(*_u8(a,uint32(l0)+172))
if n==0{goto i
}
j:x= *_i32(a,uint32(l0)+168)
if x!=0{goto k
}
h=0
l:e=l0+h
goto f
i:g=l0+168
Fn9766(m,l0,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+168)
if p==0{goto d
}
d=l0+84
q=Fn9752(m,d,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{l= -1
goto c
}
s= *_i32(a,uint32(g))
t=Fn9770(m,d,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
Fn9780(m,d,23633176)
a=m.M
v=m.ExcPending
if v==0{base.MemoryFill(m,d,int32(0),int32(84))
return-1
}
a:return 0
d:w=1
*_u8(a,uint32(l0)+172)=uint8(w)
goto j
k:h=84
goto l
b: *_i32(a,uint32(l2)+8)=1
l=0
goto c
g:base.MemoryCopy(m,j,f,b)
goto h
}
func Fn9696(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,g,o,p,d,q,r,s,t,u,v,w,x,h,e,f int32
var i,b,c,y,j,k,l int32
if l1!=0{goto e
}
e=l0
f:f= *_i32(a,uint32(e)+64)
if f==0{goto b
}
i= *_i32(a,uint32(e)+68)
if i==0{goto b
}
b=i-f
c=Fn11462(m,(b+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
k=0
*_u8(a,uint32(b+j))=uint8(k)
return k
c:return l
e:n=int32(*_u8(a,uint32(l0)+172))
if n==0{goto i
}
j:x= *_i32(a,uint32(l0)+168)
if x!=0{goto k
}
h=0
l:e=l0+h
goto f
i:g=l0+168
Fn9766(m,l0,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+168)
if p==0{goto d
}
d=l0+84
q=Fn9752(m,d,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{l= -1
goto c
}
s= *_i32(a,uint32(g))
t=Fn9770(m,d,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
Fn9780(m,d,23633176)
a=m.M
v=m.ExcPending
if v==0{base.MemoryFill(m,d,int32(0),int32(84))
return-1
}
a:return 0
d:w=1
*_u8(a,uint32(l0)+172)=uint8(w)
goto j
k:h=84
goto l
b: *_i32(a,uint32(l2)+8)=1
l=0
goto c
g:base.MemoryCopy(m,j,f,b)
goto h
}
func Fn9932(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,f,w,x,b,y,g,h,z,c,A,i,j,k int32
var l,n,B,o,p,C,q,r,s,d,e,D,E,F int32
_=D
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto h
}
if l1!=1{goto b
}
x=int32(*_u8(a,uint32(l0)+38))
if x!=1{goto b
}
b= *_i32(a,uint32(l0)+24)
if b==0{goto c
}
y=int32(*_u8(a,uint32(b)+20))
if y==0{goto c
}
g=b+20
h= *_i32(a,uint32(b)+16)
z= *(*int32)(unsafe.Add(a,_consts[73]))
if z==0{o=g
p=h
goto d
}
d=g
e=h
a:D=Fn10962(m,d,e)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
f:F=m.G0
m.G0=F+32
return
g:base.Wasm_trap_unreachable()
for{}
h:m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
w=m.ExcPending
if w==0{goto f
}
e:return
c:q= *(*int32)(unsafe.Add(a,_consts[73]))
if q!=0{goto i
}
r=15
j:if q!=0{goto k
}
s=9339023
l:d=s
e=r
goto a
d:Fn13346(m,o,p)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
goto f
b:c= *_i32(a,uint32(l0)+20)
if c!=0{goto m
}
n:i= *(*int32)(unsafe.Add(a,_consts[73]))
if i!=0{goto o
}
j=15
p:if i!=0{goto q
}
k=9339023
r:d=k
e=j
goto a
s:l=c+20
n= *_i32(a,uint32(c)+16)
B= *(*int32)(unsafe.Add(a,_consts[73]))
if B!=0{d=l
e=n
goto a
}
o=l
p=n
goto d
m:A=int32(*_u8(a,uint32(c)+20))
if A!=0{goto s
}
goto n
o:j=8
goto p
q:k=8882296
goto r
i:r=8
goto j
k:s=8882296
goto l
}
func Fn9946(m*base.Module,l0 int32,l1 int64){a:=m.M
var k,u,c,l,n,o,f,v,b,g,h,w,x,p,d,y int32
var q,r,i,j,z,A,B,C int32
var e,s,t int64
k=0
u=m.G0
c=u-32
m.G0=c
*_u8(a,uint32(c)+20)=uint8(k)
e=l1
l=k
n=c+20
c:o=1
f=n-o
s=10
t=base.I64_div_u_s(e,s)
v=base.I32_wrap_i64(e-t*s)|48
*_u8(a,uint32(f))=uint8(v)
b=l+o
if 9<uint64(e){e=t
l=b
n=f
goto c
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto a
}
h= *_i32(a,uint32(l0))
if h==0{goto a
}
if uint32(g-1)<uint32(b+h){goto a
}
w= *_i32(a,uint32(l0)+8)
i=h
j=w
b:if b!=0{goto d
}
e:z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(l0))
B=0
*_u8(a,uint32(z+A+b))=uint8(B)
C= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=C+b
m.G0=c+32
return
a:x= *_i32(a,uint32(l0)+8)
p=1024
d=Fn38025(m,x,b+g+p)
a=m.M
*_i32(a,uint32(l0)+8)=d
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=y+b+p
q= *_i32(a,uint32(l0))
if q!=0{i=q
j=d
goto b
}
r=0
*_u8(a,uint32(d))=uint8(r)
i=r
j=d
goto b
d:base.MemoryCopy(m,i+j,f,b)
goto e
}
func Fn10085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aA,c,b,aB,H,I,aC,g,d,n,J,K,L,aD,N,O int32
var P,Q,R,o,S,T,U,V,aE,W,p,X,q,h,aF,Y int32
var aG,Z,r,s,t,aa,ab,ac,u,ad,v,ae,w,x,aH,y int32
var af,aI,aJ,ag,aK,ah,i,z,ai,A,aL,aj,ak,al,aM,aN int32
var aO,aP,aQ,aR,B,j,am,aS,an,C,e,ao,aT,aU,aV,ap int32
var aW,aX,aY,aq,k,D,ar,E,aZ,as,at,au,a0,a1,a2,a3 int32
var a4,a5,F,l,av,a6,aw,G,f,ax,a7,a8,a9,ay,ba,bb int32
var bc,az,bd int32
aA=m.G0
c=aA-16
m.G0=c
*_i32(a,uint32(c)+12)=0
if base.I32_popcnt(l0)!=1{goto c
}
switch base.I32_ctz(l0){case 0,1:goto j
case 2,3:goto k
case 4:goto l
default:}
c:bd= *_i32(a,uint32(c)+12)
m.G0=c+16
return bd
l:k= *(*int32)(unsafe.Add(a,_consts[74]))
D=Fn37997(m,l1)
a=m.M
if l1!=0{goto m
}
a3= *_i32(a,uint32(k))
a4= *_i32(a,uint32(k)+12)
a5=base.I32_rem_u_s(int32(-1237862857),a4)
F=0
l=0
av=a3+a5<<2
n:a6= *_i32(a,uint32(av))
aw= *_i32(a,uint32(a6))
if aw==0{goto d
}
G=aw
o:f= *_i32(a,uint32(G))
ax= *_i32(a,uint32(f)+12)
if l1==0{goto p
}
if ax==1{goto a
}
a8= *_i32(a,uint32(f)+8)
if F!=a8{goto a
}
a9=int32(*_u8(a,uint32(l)))
ay= *_i32(a,uint32(f)+4)
ba=int32(*_u8(a,uint32(ay)))
if a9!=ba{goto a
}
bb=Fn37983(m,l,ay,F)
a=m.M
if bb!=0{goto a
}
q:bc= *_i32(a,uint32(f))
*_i32(a,uint32(c+12))=bc
d:goto c
k:i= *(*int32)(unsafe.Add(a,_consts[75]))
z=Fn37997(m,l1)
a=m.M
if l1!=0{goto r
}
aP= *_i32(a,uint32(i))
aQ= *_i32(a,uint32(i)+12)
aR=base.I32_rem_u_s(int32(-1237862857),aQ)
B=0
j=0
am=aP+aR<<2
s:aS= *_i32(a,uint32(am))
an= *_i32(a,uint32(aS))
if an==0{goto e
}
C=an
t:e= *_i32(a,uint32(C))
ao= *_i32(a,uint32(e)+12)
if l1==0{goto u
}
if ao==1{goto b
}
aU= *_i32(a,uint32(e)+8)
if B!=aU{goto b
}
aV=int32(*_u8(a,uint32(j)))
ap= *_i32(a,uint32(e)+4)
aW=int32(*_u8(a,uint32(ap)))
if aV!=aW{goto b
}
aX=Fn37983(m,j,ap,B)
a=m.M
if aX!=0{goto b
}
v:aY= *_i32(a,uint32(e))
*_i32(a,uint32(c+12))=aY
e:goto c
j:b=Fn38022(m,8)
a=m.M
*_i64(a,uint32(b))=0
Fn9870(m,9582906,l1,b,-1)
a=m.M
aB= *(*int32)(unsafe.Add(a,_consts[76]))
H= *_i32(a,uint32(aB))
if H==0{goto w
}
I= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(I)+4)
g=aC
f:d=g+1
n=int32(*_i8(a,uint32(g)))
J=n&255
if J==32{g=d
goto f
}
if 4294967290<uint32(n-14){g=d
goto f
}
K=1
switch J-43{case 0:L=K
goto g
default:case 2:goto x
}
N=d-1
O=n
P=K
y:Q=0
R=O-48
if uint32(R)<=9{goto z
}
p=Q
A:if P!=0{goto B
}
X=p
C:q=H
D:h= *_i32(a,uint32(q))
aF= *_i32(a,uint32(h)+32)
if aF==X{goto E
}
F:ae= *_i32(a,uint32(q)+8)
if ae!=0{q=ae
goto D
}
w=h
h: *_i32(a,uint32(c)+12)=w
x=0
aH= *_i32(a,uint32(b))
if x<aH{goto G
}
H:ah= *_i32(a,uint32(b)+4)
if ah!=0{goto I
}
J:Fn38023(m,b)
a=m.M
goto c
w:w=0
goto h
g:aD=int32(*_i8(a,uint32(d)))
N=d
O=aD
P=L
goto y
x:L=0
goto g
z:o=N+1
S=R
T=Q
K:U=10
V=T*U-S
aE=int32(*_i8(a,uint32(o)))
W=aE-48
if uint32(W)<uint32(U){o=o+1
S=W
T=V
goto K
}
p=V
goto A
B:X=0-p
goto C
E:Y= *_i32(a,uint32(h)+28)
aG= *_i32(a,uint32(I))
Z= *_i32(a,uint32(Y)+16)
r=0
if Z==r{v=r
goto i
}
s=Y+20
t=aG
aa=Z
L:ab=int32(*_u8(a,uint32(s)))
ac=int32(*_u8(a,uint32(t)))
if ab==ac{goto M
}
v=ab-ac
i:if v==0{w=h
goto h
}
goto F
M:u=1
ad=aa-u
if ad!=0{s=s+u
t=t+u
aa=ad
goto L
}
v=r
goto i
G:y=x
af=x
N:aI= *_i32(a,uint32(b)+4)
aJ= *_i32(a,uint32(aI+y))
Fn38023(m,aJ)
a=m.M
ag=af+1
aK= *_i32(a,uint32(b))
if ag<aK{y=y+4
af=ag
goto N
}
goto H
I:Fn38023(m,ah)
a=m.M
goto J
r:if z==0{goto O
}
ai=5381
A=l1
P:aL=int32(*_i8(a,uint32(A)))
aj=aL^ai*33
ak=A+1
if uint32(ak)<uint32(l1+z){ai=aj
A=ak
goto P
}
al=aj
Q:aM= *_i32(a,uint32(i))
aN= *_i32(a,uint32(i)+12)
aO=base.I32_rem_u_s(al,aN)
B=z
j=l1
am=aM+aO<<2
goto s
O:al=5381
goto Q
b:aq= *_i32(a,uint32(C)+8)
if aq!=0{C=aq
goto t
}
goto e
u:if ao==0{goto b
}
aT= *_i32(a,uint32(e)+4)
if aT==j{goto v
}
goto b
m:if D==0{goto R
}
ar=5381
E=l1
S:aZ=int32(*_i8(a,uint32(E)))
as=aZ^ar*33
at=E+1
if uint32(at)<uint32(l1+D){ar=as
E=at
goto S
}
au=as
T:a0= *_i32(a,uint32(k))
a1= *_i32(a,uint32(k)+12)
a2=base.I32_rem_u_s(au,a1)
F=D
l=l1
av=a0+a2<<2
goto n
R:au=5381
goto T
a:az= *_i32(a,uint32(G)+8)
if az!=0{G=az
goto o
}
goto d
p:if ax==0{goto a
}
a7= *_i32(a,uint32(f)+4)
if a7==l{goto q
}
goto a
goto a
}
func Fn10234(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,b,h,q,r,i,j,s,t,u,k,d,l,v,c,w int32
var x,e,y,z,f,A,B,g,C,D,n,E,o,F,G int32
p=m.G0
b=p-32
m.G0=b
if l0==0{goto a
}
h= *_i32(a,uint32(l0)+92)
if h==0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
if l1!=0{goto d
}
d=h
l=2
e: *_i32(a,uint32(b)+24)=l
v=int32(*_u8(a,uint32(d)+6))
if v&4==0{f=d
goto c
}
c=Fn11446(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(l0)+92)
base.MemoryCopy(m,c,x,int32(156))
e= *_i32(a,uint32(c)+8)
y=int32(*_u8(a,uint32(e)+4))
if y&64!=0{f=c
goto c
}
z= *_i32(a,uint32(e))
*_i32(a,uint32(e))=z+1
f=c
c:A= *_i32(a,uint32(l0)+104)
B= *_i32(a,uint32(l0)+100)
g=0
Fn12023(m,f,A,B,g,2,b,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D=int32(*_u8(a,uint32(b)+25))
if D==0{goto a
}
n= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(n))
o=E-1
*_i32(a,uint32(n))=o
if o!=0{goto a
}
F= *_i32(a,uint32(b)+16)
Fn11415(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
a:m.G0=b+32
return
d:q= *_i32(a,uint32(l0)+4)
if l2!=0{goto f
}
r=Fn37997(m,l1)
a=m.M
i=r
g:j=Fn10228(m,l1,i,q)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(b)+16)=j
t= *_i32(a,uint32(l0)+92)
u=int32(*_u8(a,uint32(j)+4))
if u&64!=0{goto h
}
k=262
i:d=t
l=k
goto e
f:i=l2
goto g
b:return
h:k=6
goto i
}
func Fn10373(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,t,g,u,h,b,i,v,j,k,l,n,w,x,y,z int32
var o,A,B,c,C,p,D,q,E,d,F,G,H,r,I,J int32
var e,K,L,s,N int32
_=G
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto b
}
b=l0+48
i=9
v=int32(*_u8(a,uint32(l0)+56))
if v==i{goto c
}
j=14
k=b
l=i
n=1
d:Fn11503(m,l,n,0,j,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
c:x= *_i32(a,uint32(b))
y= *(*int32)(unsafe.Add(a,_consts[71]))
z= *(*int32)(unsafe.Add(a,_consts[77]))
o=Fn13503(m,x,8783558,y,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if o!=0{goto e
}
f:return
b:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{h=0
j=h
k=0
l=f
n=h
goto d
}
a:return
e:B= *_i32(a,uint32(o)+104)
c=Fn15561(m,7933,7934,B,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto g
}
q= *_i32(a,uint32(b))
E= *_i32(a,uint32(q))
*_i32(a,uint32(q))=E+1
d=Fn16081(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d==0{goto h
}
J= *_i32(a,uint32(l0)+16)
e=0
K=Fn11548(m,l1,J,e,e,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto i
}
Fn16088(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto f
g:p=0
Fn13876(m,p,8669829,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
h:G=Fn15550(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=0
Fn13876(m,r,8658443,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:s= *_i32(a,uint32(l1))
*_i32(a,uint32(s-4))=0
*_i32(a,uint32(s-8))=d
return
}
func Fn10399(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,n,e,f,o,g,h,p,i,q,j,b,r,s,c int32
var t,u,k int32
d= *_i32(a,uint32(l0)+16)
if d==0{goto c
}
e=l1+20
f=int32(*_u8(a,uint32(l1)+20))
if f==58{goto a
}
if f==123{goto d
}
g=58
h=Fn37989(m,e,g)
a=m.M
p=int32(*_u8(a,uint32(h)))
if p==g{goto e
}
i=0
f:if i==0{goto a
}
Fn11511(m,2,8394293,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return 0
c:l=int32(*_u8(a,uint32(l1)+4))
if l&64==0{n= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n+1
return l1
}
return l1
a:j= *_i32(a,uint32(l1)+16)
b=Fn11465(m,1,j,(d+30)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s=123
*_u8(a,uint32(b)+20)=uint8(s)
*_i32(a,uint32(b)+16)=d+j+2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c= *_i32(a,uint32(l0)+16)
if c!=0{goto g
}
h:t=125
*_u8(a,uint32(b+c+21))=uint8(t)
u= *_i32(a,uint32(l1)+16)
k=u+1
if k!=0{goto i
}
j:return b
d:Fn11511(m,2,8394222,0)
a=m.M
o=m.ExcPending
if o==0{return 0
}
b:return 0
e:i=h
goto f
g:base.MemoryCopy(m,b+21,l0+20,c)
goto h
i:base.MemoryCopy(m,b+c+22,e,k)
goto j
}
func Fn10454(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,e,l,n,o,p,q,r,s,f,t,c int32
var u,d,v,w,x,y,z int32
var A,B,g int64
h=m.G0
b=h-4128
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
j=Fn11538(m,i,9240643,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
e= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(e)+16)
if l==0{goto c
}
o=Fn10881(m,e+20)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
q= *_i32(a,uint32(b)+8)
r=Fn10879(m,q+20,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
c=Fn11436(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=Fn37442(m,b+16,0,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c))=d
if d==0{goto f
}
*_i64(a,uint32(c)+8)=0
if d==0{goto g
}
B= *_i64(a,uint32(d)+48)
g=B
h: *_i64(a,uint32(c)+16)=g
x= *(*int32)(unsafe.Add(a,_consts[78]))
y=Fn13502(m,c,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=y
b:m.G0=b+4128
return
a:return
c:Fn11516(m,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:f=0
Fn10898(m,f,2,8400506,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
A=int64(*_i32(a,uint32(b)+12))
*_i64(a,uint32(l1))=A
goto b
g:g= -1
goto h
}
func Fn10470(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,o,p,q,g,e,r,s,t,h,u,v,i,w,x int32
var y,b,z,j,f,k,A,l,B,d int32
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0)+28)
if o!=0{goto d
}
q= *_i32(a,uint32(l0)+16)
g=q-32
e= *_i32(a,uint32(g))
if e!=0{goto e
}
f:Fn13880(m,8521288,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=c+16
return
d:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
g:t=int32(*_u8(a,uint32(e)+12))
if t==0{goto h
}
v=int32(*_u8(a,uint32(e)+14))
if v==1{goto i
}
*_i32(a,uint32(c)+12)=0
x=Fn10466(m,g,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b= *_i32(a,uint32(c)+12)
if x!=0{goto j
}
f=2
k= *_i32(a,uint32(b)+4)
if k&64!=0{d=f
goto c
}
A= *_i32(a,uint32(b))
l=A-1
*_i32(a,uint32(b))=l
if l!=0{d=f
goto c
}
if k&128!=0{goto k
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=f
c: *_i32(a,uint32(l1)+8)=d
goto b
e:r= *_i32(a,uint32(e))
if r!=0{goto g
}
goto f
h:h=0
Fn13876(m,h,8851066,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
i:i=0
Fn13876(m,i,9049254,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j: *_i32(a,uint32(l1))=b
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{goto l
}
j=262
m:d=j
goto c
l:j=6
goto m
k:Fn38023(m,b)
a=m.M
d=f
goto c
}
func Fn10495(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,i,c,D,E,q,F,G,H,r,j int32
var k,I,s,J,g,h,K,L,t,l,d,n,f,N,o,O int32
var u,v,p,e,w int32
var P,x int64
y=m.G0
b=y-112
m.G0=b
*_i64(a,uint32(b)+96)=0
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+96
*_i32(a,uint32(b)+8)=b+80
*_i32(a,uint32(b)+4)=b+88
*_i32(a,uint32(b))=b+104
A=Fn11538(m,z,8784338,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A== -1{goto c
}
C= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(C-32))
if i!=0{goto f
}
g:Fn13880(m,8521288,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:m.G0=b+112
return
b:return
h:E=int32(*_u8(a,uint32(i)+14))
if E==1{goto i
}
P= *_i64(a,uint32(b)+104)
G=Fn37510(m,c,P,0,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{goto j
}
x= *_i64(a,uint32(b)+104)
r=int32(*_u8(a,uint32(b)+88))
j= *_i32(a,uint32(b)+80)
k=0
I=Fn37387(m,c,x,k,k)
a=m.M
if I==k{p= -1
goto d
}
s= *_i32(a,uint32(c)+24)
if s&2!=0{goto k
}
if s&8!=0{goto l
}
J= *_i32(a,uint32(c)+64)
g=J+base.I32_wrap_i64(x)<<4
h= *_i32(a,uint32(g))
if h==0{goto m
}
K= *_i32(a,uint32(h)+68)
L=int32(*_u8(a,uint32(h)+9))
t=K
l=L
n:d= *_i32(a,uint32(g)+4)
if base.B2i32(r==l)&base.B2i32(j==t)==0{goto o
}
o=0
if d==o{p=o
goto d
}
O= *_i32(a,uint32(d))
u=O& -17
*_i32(a,uint32(d))=u
if u==0{goto p
}
*_i32(a,uint32(d)+68)=j
*_u8(a,uint32(d+9))=uint8(l)
p=o
d:e=p
a:if e!=0{goto q
}
w=3
r: *_i32(a,uint32(l1)+8)=w
goto c
f:c= *_i32(a,uint32(i))
if c!=0{goto h
}
goto g
i:q=0
Fn13876(m,q,9049254,q)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto c
j: *_i32(a,uint32(l1)+8)=2
goto c
k:Fn37398(m,c+8,25,0)
a=m.M
e= -1
goto a
l:Fn37398(m,c+8,34,0)
a=m.M
e= -1
goto a
m:t= -2118778880
l=3
goto n
o:if d!=0{f=d
goto e
}
n=Fn37381(m,h)
a=m.M
*_i32(a,uint32(g)+4)=n
if n!=0{f=n
goto e
}
Fn37398(m,c+8,14,0)
a=m.M
e= -1
goto a
e: *_i32(a,uint32(f)+68)=j
*_u8(a,uint32(f+9))=uint8(r)
N= *_i32(a,uint32(f))
*_i32(a,uint32(f))=N|16
e=0
goto a
p:Fn37383(m,d)
a=m.M
v=0
*_i32(a,uint32(g)+4)=v
e=v
goto a
q:w=2
goto r
}
func Fn11267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,g,b,l,e,n,o,p,q,r,s,h,t,d,u int32
var v,w,x,i,y,z,j,A,f int32
var B int64
k=m.G0
c=k-32
m.G0=c
g= *_i32(a,uint32(l0)+4)
b=Fn11437(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=0
*_u8(a,uint32(b)+31)=uint8(e)
B= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(b)+20)=B
n= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b)+27)=n
o= *_i32(a,uint32(g)+8)
p=Fn12025(m,o,b,c+16,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
h=s-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:d= -1
if p==d{goto d
}
i=int32(*_u8(a,uint32(c)+24))
if i!=7{goto e
}
y= *_i32(a,uint32(c)+16)
Fn11268(m,y,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
f:Fn13803(m,c+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=j
c:m.G0=c+32
return f
a:return 0
d:u= *_i32(a,uint32(g))
v= *_i32(a,uint32(u)+12)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(c))=w+20
Fn11193(m,l0,0,2,1,39,9602137,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=d
goto c
e:if i!=0{j=d
goto f
}
f=d
goto c
}
func Fn11344(m*base.Module,l0 int32){a:=m.M
var f,c,g,h,b,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y int32
var d,e int64
_,_,_,_,_,_,_=i,l,o,q,t,v,x
f=m.G0
c=f-32
m.G0=c
g=int32(*_u8(a,uint32(l0)+16))
if g==1{goto d
}
e:b= *(*int32)(unsafe.Add(a,_consts[81]))
i=Fn37951(m,9165875,7,1,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u8(a,uint32(l0)+16))
if k==1{goto f
}
d= *_i64(a,uint32(l0))
if d==int64(-9223372036854775807-1){goto g
}
*_i64(a,uint32(c)+16)=d
q=Fn37939(m,b,9490446,c+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:s=int32(*_u8(a,uint32(l0)+17))
if s==1{goto h
}
e= *_i64(a,uint32(l0)+8)
if e==9223372036854775807{goto i
}
*_i64(a,uint32(c))=e
x=Fn37939(m,b,9160578,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=c+32
return
d:h=int32(*_u8(a,uint32(l0)+17))
if h!=0{goto b
}
goto e
a:return
f:l=Fn37951(m,9490609,4,1,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
g:o=Fn37951(m,9490453,5,1,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
h:t=Fn37951(m,9165646,3,1,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
i:v=Fn37951(m,9161233,4,1,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn11577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,c,d,e,l,f,n,b,o,g,h,i,p,q,r,s int32
var t,u,j,v,w int32
_=r
k=m.G0
c=k-16
m.G0=c
d=Fn37997(m,l3)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
f=e+20
if d!=0{goto c
}
d:n=0
*_u8(a,uint32(d+f))=uint8(n)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=e
b=Fn11462(m,(l2+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=b+20
if l2!=0{goto e
}
f:h=0
*_u8(a,uint32(l2+g))=uint8(h)
i= *_i32(a,uint32(l0))
p= *_i32(a,uint32(i)+20)
q= *_i32(a,uint32(p)+24)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,b,c,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(b)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(b))
j=u-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:Fn13803(m,c)
a=m.M
w=m.ExcPending
if w==0{m.G0=c+16
return
}
a:return
c:base.MemoryCopy(m,f,l3,d)
goto d
e:base.MemoryCopy(m,g,l1,l2)
goto f
}
func Fn11589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,d,e,j,c,f,g,h,k,l,n,o,p,q,r int32
var s int32
var t int64
i=m.G0
b=i-48
m.G0=b
d= *_i32(a,uint32(l1)+4)
if d&536870912!=0{goto c
}
e=0
d:if e==0{goto e
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=q
Fn13872(m,l2,9160427,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:e=base.B2i32(l3==16384)
goto d
e:if d&8192==0{goto b
}
j= *_i32(a,uint32(l1)+28)
c= *_i32(a,uint32(j-12))
if c&131072!=0{goto b
}
f=0
if base.B2i32(l3!=256)&base.B2i32(c&29392896!=f)==f{goto f
}
g: *_i32(a,uint32(b)+44)=l3
*_i32(a,uint32(b)+40)=0
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+8)
t= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+24)=t
n=Fn11835(m,b+24)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=k
Fn13870(m,l2,9053118,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+48
return
f:g=(l3^131071)&c
if c&32768!=0{goto h
}
h=g
i:if h==0{goto b
}
goto g
h:h=g&98303
goto i
a:return
}
func Fn11653(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,e,h,f,i,j,g,b,l,c,n,o,p,d,q int32
k=l0
e= *(*int32)(unsafe.Add(a,_consts[82]))
h= *_i32(a,uint32(e)+4)
f= *_i32(a,uint32(e))
if 16<=uint32(h-f){goto b
}
i=32
j=h-e
if uint32(j)<=uint32(i){goto c
}
g=j
d:b=Fn11462(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
*_i32(a,uint32(b)+8)=e
*(*int32)(unsafe.Add(a,_consts[82]))=b
*_i32(a,uint32(b)+4)=b+g
*_i32(a,uint32(b))=b+32
c=b+16
f: *_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
n=0
*_u16(a,uint32(c)+2)=uint16(n)
*_u16(a,uint32(c))=uint16(k)
if l1!=0{goto g
}
if l2==0{d=28088592
goto a
}
p=int32(*_u16(a,uint32(l2)))
switch p+ -64{case 0:goto h
case 1:goto i
default:}
d=l2+4
a:q= *_i32(a,uint32(d))
*_i32(a,uint32(c)+4)=q
return c
b: *_i32(a,uint32(e))=f+16
c=f
goto f
c:g=i
goto d
e:return 0
g:o=int32(*_u16(a,uint32(l1)))
switch o+ -64{case 0:goto j
case 1:goto k
default:}
d=l1+4
goto a
k:d=l1+20
goto a
j:d=l1+20
goto a
i:d=l2+20
goto a
h:d=l2+20
goto a
}
func Fn11738(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,e,s,f,g,t,u,b,h,i,j,v,k,d int32
var w,l,x,n,y,z,A,o,c,B,C int32
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
e=32
m.G0=r-e
s= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=s|e
f=1
g= *_i32(a,uint32(l0)+20)
if g==0{c=f
goto b
}
t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+16)
b=u
h=g
d:i=int32(*_u8(a,uint32(b+8)))
switch i{case 0:goto a
default:k=i
d=b
case 10:goto e
}
f:if k&255!=7{goto a
}
w=int32(*_u8(a,uint32(d)+9))
if w==0{goto a
}
l= *_i32(a,uint32(d))
x=int32(*_u8(a,uint32(l)+4))
if x&32!=0{goto g
}
z=Fn11738(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto h
}
if z!=0{goto a
}
c=0
b:B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=B& -33
C=m.G0
m.G0=C+32
return c
c:base.Wasm_trap_unreachable()
for{}
i:c=f
goto b
a:o=h-1
if o!=0{b=b+(32-t<<2&16)
h=o
goto d
}
goto i
e:j= *_i32(a,uint32(b))
v=int32(*_u8(a,uint32(j)+16))
k=v
d=j+8
goto f
g:n=0
Fn11511(m,2,8423285,n)
a=m.M
y=m.ExcPending
if y==0{c=n
goto b
}
h:return 0
}
func Fn11949(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,c,r,s,t,f,u,g,h,v,w,d,i,x int32
var e,j,y,b,z,A,B,C,D,k,E,F,G,H,l,n int32
_=G
o= *_i32(a,uint32(l0)+28)
if o!=0{goto g
}
q= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(q)+12)
r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
t=int32(*_u8(a,uint32(c)+19))
if t&1==0{goto b
}
f= *_i32(a,uint32(c)+216)
if f==0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[83]))
g= *_i32(a,uint32(u+f))
if g!=0{goto h
}
i:v=Fn11541(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
c:i= *_i32(a,uint32(d)+20)
if i==0{goto d
}
x= *_i32(a,uint32(d)+16)
e=x
j=i<<5
j:y=int32(*_u8(a,uint32(e+8)))
if y==0{goto e
}
b= *_i32(a,uint32(e))
z=int32(*_u8(a,uint32(b)+12))
if z&64==0{goto e
}
A=int32(*_u8(a,uint32(b)+8))
if A==11{goto k
}
f:k= *_i32(a,uint32(b))
E= *_i32(a,uint32(k))
*_i32(a,uint32(k))=E+1
F= *_i32(a,uint32(l1))
G=Fn13302(m,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:l=32
n=j-l
if n!=0{e=e+l
j=n
goto j
}
d:return
g:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
b:d=c+160
goto c
h:h= *_i32(a,uint32(g)+4)
if h!=0{d=h
goto c
}
goto i
k:B= *_i32(a,uint32(b)+24)
C=Fn12019(m,b,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto d
}
goto f
goto f
}
func Fn12245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
l= *_i32(a,uint32(l1)+8)
b=l0+l
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<=v{goto c
}
f:return l1+56
a:s=Fn12243(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
return s
c:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[84]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[84]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto h
}
i:p=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if p==1{goto j
}
k=j
k:return k
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
l:h= *_i32(a,uint32(b)+8)
if h!=5{goto m
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
d:if f==5{goto l
}
goto a
e:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
m:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
h: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
j:q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r==0{k=q
goto k
}
g:return 0
}
func Fn12248(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
b= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+4)
c=l0+l
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<=v{goto c
}
f:return l1+56
a:s=Fn12243(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
return s
c:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[84]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[84]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto h
}
i:p=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if p==1{goto j
}
k=j
k:return k
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
l:h= *_i32(a,uint32(b)+8)
if h!=5{goto m
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
d:if f==5{goto l
}
goto a
e:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
m:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
h: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
j:q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r==0{k=q
goto k
}
g:return 0
}
func Fn12251(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,c,f,g,h,o,p,i,j,q,r,s,k,t int32
var u int32
var v,w,x,y int64
var z,A,B,C,d,e float64
_=o
l= *_i32(a,uint32(l1)+8)
b=l0+l
n= *_i32(a,uint32(l1)+4)
c=l0+n
f= *_i32(a,uint32(c)+8)
if f!=4{goto d
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto e
}
w= *_i64(a,uint32(c))
x= *_i64(a,uint32(b))
if x<=w{goto c
}
f:return l1+56
a:t=Fn12243(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
c:o=27830836
p= *(*int32)(unsafe.Add(a,_consts[84]))
i=p-1
*(*int32)(unsafe.Add(a,_consts[84]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto h
}
i:q=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if q==1{goto j
}
k=j
k:return k
b:if base.F64_gt(e,d)!=0{goto f
}
goto c
l:h= *_i32(a,uint32(b)+8)
if h!=5{goto m
}
B= *_f64(a,uint32(c))
C= *_f64(a,uint32(b))
d=B
e=C
goto b
d:if f==5{goto l
}
goto a
e:if g!=5{goto a
}
v= *_i64(a,uint32(c))
z= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(v)
e=z
goto b
m:if h!=4{goto a
}
A= *_f64(a,uint32(c))
y= *_i64(a,uint32(b))
d=A
e=base.F64_convert_i64_s(y)
goto b
h: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
j:r=Fn12112(m,l0,j)
a=m.M
s=m.ExcPending
if s==0{k=r
goto k
}
g:return 0
}
func Fn12256(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
l= *_i32(a,uint32(l1)+8)
b=l0+l
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto e
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto f
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<v{goto c
}
g:k=l1+56
h:return k
a:s=Fn12254(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
return s
c:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[84]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[84]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if p!=1{k=j
goto h
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
return q
b:if base.F64_ge(e,d)!=0{goto g
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
e:if f==5{goto k
}
goto a
f:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
d:return 0
}
func Fn12259(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
b= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+4)
c=l0+l
f= *_i32(a,uint32(c)+8)
if f!=4{goto e
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto f
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<v{goto c
}
g:k=l1+56
h:return k
a:s=Fn12254(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
return s
c:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[84]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[84]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if p!=1{k=j
goto h
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
return q
b:if base.F64_ge(e,d)!=0{goto g
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
e:if f==5{goto k
}
goto a
f:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
d:return 0
}
func Fn12342(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,h,i,b,p,e,j,q,r,s,c,t,u,v int32
var w,d,x,f,y,z,g,k,A,B,C int32
_=v
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1)+4)
b=l0+i
p=int32(*_u8(a,uint32(b)+8))
switch p{case 0:goto e
default:c=b
case 10:goto f
}
a:t= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(t<<2)+uint32(_consts[86]))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,c,c,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
d=c
g:x=int32(*_u8(a,uint32(l1)+27))
if x==0{goto c
}
f= *_i32(a,uint32(d))
y= *_i32(a,uint32(d)+4)
z= *_i32(a,uint32(l1)+12)
g=l0+z
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=k
*_i32(a,uint32(g)+4)=y
*_i32(a,uint32(g))=f
if k&65280==0{goto c
}
A= *_i32(a,uint32(f))
*_i32(a,uint32(f))=A+1
c:B= *_i32(a,uint32(l0))
C=m.G0
m.G0=C+32
return B+28
d:base.Wasm_trap_unreachable()
for{}
e:Fn12090(m,i,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(b)+8)=1
c=b
goto a
f:e= *_i32(a,uint32(b))
j=e+8
q= *_i32(a,uint32(e)+24)
if q==0{c=j
goto a
}
Fn12339(m,e,h,l1,l0)
a=m.M
r=m.ExcPending
if r==0{d=j
goto g
}
b:return 0
}
func Fn12599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,p,q,h,r,s,t,d,u,i,v,j,w,x,y int32
var k,z,e,A,l,B,b,C,f,g,D,n,E,F,G int32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==12{goto e
}
h=c
f:r= *_i32(a,uint32(l1)+8)
Fn12598(m,h,l0+r,2,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+8)
d=l0+t
u=int32(*_u8(a,uint32(d)+9))
if u==0{goto b
}
i= *_i32(a,uint32(d))
v= *_i32(a,uint32(i))
j=v-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
w= *_i32(a,uint32(d))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l1)+4)
k=l0+y
z=int32(*_u8(a,uint32(k)+9))
if z==0{goto c
}
e= *_i32(a,uint32(k))
A= *_i32(a,uint32(e))
l=A-1
*_i32(a,uint32(e))=l
if l!=0{goto c
}
B= *_i32(a,uint32(l1)+12)
b=l0+B
C=int32(*_u8(a,uint32(b)+8))
if C!=12{goto d
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f))
D= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=g
if n&65280==0{goto d
}
E= *_i32(a,uint32(g))
*_i32(a,uint32(g))=E+1
d:Fn13802(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0))
return G+28
e:q= *_i32(a,uint32(c))
h=q
goto f
a:return 0
}
func Fn12620(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,p,q,h,r,s,t,d,u,i,v,j,w,x,y int32
var k,z,e,A,l,B,b,C,f,g,D,n,E,F,G int32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==12{goto e
}
h=c
f:r= *_i32(a,uint32(l1)+8)
Fn12619(m,h,l0+r,2,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+8)
d=l0+t
u=int32(*_u8(a,uint32(d)+9))
if u==0{goto b
}
i= *_i32(a,uint32(d))
v= *_i32(a,uint32(i))
j=v-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
w= *_i32(a,uint32(d))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l1)+4)
k=l0+y
z=int32(*_u8(a,uint32(k)+9))
if z==0{goto c
}
e= *_i32(a,uint32(k))
A= *_i32(a,uint32(e))
l=A-1
*_i32(a,uint32(e))=l
if l!=0{goto c
}
B= *_i32(a,uint32(l1)+12)
b=l0+B
C=int32(*_u8(a,uint32(b)+8))
if C!=12{goto d
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f))
D= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=g
if n&65280==0{goto d
}
E= *_i32(a,uint32(g))
*_i32(a,uint32(g))=E+1
d:Fn13802(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0))
return G+28
e:q= *_i32(a,uint32(c))
h=q
goto f
a:return 0
}
func Fn12701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,p,q,h,r,s,t,d,u,i,v,j,w,x,y int32
var k,z,e,A,l,B,b,C,f,g,D,n,E,F,G int32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==12{goto e
}
h=c
f:r= *_i32(a,uint32(l1)+8)
Fn12700(m,h,l0+r,2,l1,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+8)
d=l0+t
u=int32(*_u8(a,uint32(d)+9))
if u==0{goto b
}
i= *_i32(a,uint32(d))
v= *_i32(a,uint32(i))
j=v-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
w= *_i32(a,uint32(d))
Fn13802(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l1)+4)
k=l0+y
z=int32(*_u8(a,uint32(k)+9))
if z==0{goto c
}
e= *_i32(a,uint32(k))
A= *_i32(a,uint32(e))
l=A-1
*_i32(a,uint32(e))=l
if l!=0{goto c
}
B= *_i32(a,uint32(l1)+12)
b=l0+B
C=int32(*_u8(a,uint32(b)+8))
if C!=12{goto d
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f))
D= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=g
if n&65280==0{goto d
}
E= *_i32(a,uint32(g))
*_i32(a,uint32(g))=E+1
d:Fn13802(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0))
return G+28
e:q= *_i32(a,uint32(c))
h=q
goto f
a:return 0
}
func Fn12878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,d,e,k,f,l,n,o,p,q,r,s,g,t,h int32
var u,v,w,c,x,y,z,A,B,i int32
_=z
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(d))
k= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=e
l= *_i32(a,uint32(l1)+4)
if f&65280!=0{goto d
}
e:if f&255!=11{goto a
}
o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(o)+12)
q=Fn12019(m,b,p)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{goto a
}
s=int32(*_u8(a,uint32(b)+9))
if s==0{goto c
}
g= *_i32(a,uint32(b))
t= *_i32(a,uint32(g))
h=t-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
u= *_i32(a,uint32(b))
Fn13802(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c:w= *_i32(a,uint32(l0))
i=w
f:m.G0=b+32
return i
d:n= *_i32(a,uint32(e))
*_i32(a,uint32(e))=n+1
goto e
a: *_i32(a,uint32(b)+12)=2147483392
c= *_i32(a,uint32(l))
x=int32(*_u8(a,uint32(c)+4))
if x&64==0{goto g
}
h: *_i32(a,uint32(b)+16)=c
z=Fn11933(m,b)
a=m.M
A=m.ExcPending
if A==0{B= *_i32(a,uint32(l0))
i=B+28
goto f
}
b:return 0
g:y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=y+1
goto h
}
func Fn13015(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,b,c,s,d,i,N,t,j,u,e,f,v,O,P int32
var w,k,x,l,n,Q,y,R,S,z,T,A,U,B,C,g int32
var V,D,o,p,q,W,X,E,Y,F,Z,aa,ab,G,ac,H int32
var ad,I,ae,af,r int32
var J,ag,h,ah,ai int64
_,_=W,aa
K= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(L))
c=K
k:s=int32(*_u8(a,uint32(c)+8))
if s!=10{goto l
}
Q= *_i32(a,uint32(c))
c=Q+8
goto k
a:return r
d:ae=Fn12112(m,l0,I)
a=m.M
af=m.ExcPending
if af!=0{goto m
}
r=ae
goto a
e:aa=27830836
ab= *(*int32)(unsafe.Add(a,_consts[84]))
G=ab-1
*(*int32)(unsafe.Add(a,_consts[84]))=G
ac= *_i32(a,uint32(l1)+16)
if G==0{goto n
}
o:H=l1+ac
ad=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if ad!=1{r=H
goto a
}
I=H
goto d
f:if q==0{goto e
}
W=27830836
X= *(*int32)(unsafe.Add(a,_consts[84]))
E=X-1
*(*int32)(unsafe.Add(a,_consts[84]))=E
Y= *_i32(a,uint32(q))
if E==0{goto p
}
q:F=l1+Y
Z=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if Z!=0{I=F
goto d
}
r=F
goto a
r:h= *_i64(a,uint32(c))
y=0
R=int32(*_u8(a,uint32(b)+8))
if R&4!=0{goto s
}
A= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(A+(U|base.I32_wrap_i64(h))<<2))
if B== -1{o=y
goto b
}
C=B
t:g=C+A
ai= *_i64(a,uint32(g)+16)
if ai!=h{goto g
}
V= *_i32(a,uint32(g)+24)
if V!=0{goto g
}
p=g
h:q=p
goto f
l:switch s-4{case 0:default:goto e
case 2:goto u
}
goto r
u:d= *_i32(a,uint32(c))
i= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(b)+12)
J= *_i64(a,uint32(d)+8)
t= *_i32(a,uint32(i+(N|base.I32_wrap_i64(J))<<2))
if t== -1{goto v
}
j=t+i
u= *_i32(a,uint32(j)+24)
if u==d{l=j
goto i
}
e=j
f=u
w:ag= *_i64(a,uint32(e)+16)
if ag!=J{goto c
}
if f==0{goto c
}
v= *_i32(a,uint32(f)+16)
O= *_i32(a,uint32(d)+16)
if v!=O{goto c
}
P=Fn37983(m,f+20,d+20,v)
a=m.M
if P==0{l=e
goto i
}
c:w= *_i32(a,uint32(e)+12)
if w== -1{goto x
}
k=w+i
x= *_i32(a,uint32(k)+24)
if x!=d{e=k
f=x
goto w
}
l=k
i:n=l
j:q=n
goto f
v:n=0
goto j
x:n=0
goto j
b:p=o
goto h
s:ah=int64(*_u32(a,uint32(b)+20))
if uint64(h)<uint64(ah){goto y
}
z:p=0
goto h
y:S= *_i32(a,uint32(b)+16)
z=S+base.I32_wrap_i64(h)<<4
T=int32(*_u8(a,uint32(z)+8))
if T!=0{o=z
goto b
}
goto z
A:o=y
goto b
g:D= *_i32(a,uint32(g)+12)
if D!= -1{C=D
goto t
}
goto A
p: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
n: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
m:return 0
}
func Fn13252(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,D,E,g,F,s,h,t,c,d,i,G,j,k,l int32
var u,v,w,n,x,o,y,p,z,q,H,e,A,I,B,J int32
var C,K,L,r,N int64
f=0
b=Fn13712(m,l1,f)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
C= *_i64(a,uint32(b)+8)
if C==0{goto g
}
r=C
h:g= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(g+(F|base.I32_wrap_i64(r))<<2))
if s== -1{e=f
goto c
}
h=s+g
t= *_i32(a,uint32(h)+24)
if t==b{q=h
goto d
}
c=h
d=t
i:if d==0{goto a
}
N= *_i64(a,uint32(c)+16)
if N!=r{goto a
}
i= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(b)+16)
if i!=G{goto a
}
j=0
if i==j{o=j
goto e
}
k=d+20
l=b+20
u=i
j:v=int32(*_u8(a,uint32(k)))
w=int32(*_u8(a,uint32(l)))
if v==w{goto k
}
o=v-w
e:if o==0{q=c
goto d
}
a:y= *_i32(a,uint32(c)+12)
if y== -1{e=f
goto c
}
p=y+g
z= *_i32(a,uint32(p)+24)
if z!=b{c=p
d=z
goto i
}
q=p
d:H= *_i32(a,uint32(q))
e=H
c:A= *_i32(a,uint32(b)+4)
if A&64!=0{goto f
}
I= *_i32(a,uint32(b))
B=I-1
*_i32(a,uint32(b))=B
if B!=0{goto f
}
if A&128!=0{goto l
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
f:return e
b:return 0
g:E= *_i32(a,uint32(b)+16)
K=Fn13773(m,b+20,E)
a=m.M
*_i64(a,uint32(b)+8)=K
L= *_i64(a,uint32(b)+8)
r=L
goto h
k:n=1
x=u-n
if x!=0{k=k+n
l=l+n
u=x
goto j
}
o=j
goto e
l:Fn38023(m,b)
a=m.M
return e
}
func Fn13570(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,g,h,i,j,p,e,k,q,c,r,s,t,u int32
var l,v,f,w,x,n,y,z,A,B,C,D int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(d)+288)
if g!=0{goto e
}
Fn13565(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
e:h= *_i32(a,uint32(l1)+8)
if h&65280==0{c=l1
goto c
}
if h&255==10{goto f
}
e=l1
g:k= *_i32(a,uint32(e))
q= *_i32(a,uint32(k))
*_i32(a,uint32(k))=q+1
c=e
c:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(c)+4)
t= *_i32(a,uint32(c)+8)
u= *_i32(a,uint32(l0))
l=1
*_i32(a,uint32(l0))=u+l
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=r
v= *_i32(a,uint32(g)+12)
f=0
Fn12023(m,v,l0,d,f,l,b,f,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
n=x-1
*_i32(a,uint32(l0))=n
if n==0{goto h
}
A= *_i32(a,uint32(l0)+4)
if A&-1008==0{goto i
}
d:Fn13803(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:i= *_i32(a,uint32(l1))
j=i+8
p=int32(*_u8(a,uint32(i)+17))
if p==0{c=j
goto c
}
e=j
goto g
a:return
h:Fn13596(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i:Fn13207(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
goto d
}
func Fn13786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,b,e,c,n,f,g,h,o,i,p,j,q int32
var d,k int64
l=m.G0
b=l-32
m.G0=b
d=base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l1)
if uint64(d)<4294967296{goto b
}
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l1
i=1
*_i32(a,uint32(b))=i
Fn13872(m,i,9513995,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(b)+24)=l5
*_u32(a,uint32(b)+20)=uint32(d)
j=1
*_i32(a,uint32(b)+16)=j
Fn13872(m,j,9513995,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:k=d+base.I64_extend_i32_u(l5)
if 4294967296<=uint64(k){goto c
}
e=base.I32_wrap_i64(k)
c=Fn11462(m,(e+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if l1!=0{goto d
}
e:g=l1+f
if l3!=0{goto f
}
g:h=g+l3
if l5!=0{goto h
}
i:o=0
*_u8(a,uint32(h+l5))=uint8(o)
m.G0=b+32
return c
a:return 0
d:base.MemoryCopy(m,f,l0,l1)
goto e
f:base.MemoryCopy(m,g,l2,l3)
goto g
h:base.MemoryCopy(m,h,l4,l5)
goto i
}
func Fn13884(m*base.Module)int32{a:=m.M
var e,f,b,n,g,c,o,h,p,d,i,j,k,l,q int32
e= *(*int32)(unsafe.Add(a,_consts[87]))
f= *(*int32)(unsafe.Add(a,_consts[88]))
b= *(*int32)(unsafe.Add(a,_consts[89]))
n= *(*int32)(unsafe.Add(a,_consts[90]))
if uint32(n)<=uint32(b){goto a
}
d=b
i=f
j=e
b:k=2
l=i+j<<(uint(k)%32)+d<<(uint(k)%32)
*_i32(a,uint32(l))=0
*(*int32)(unsafe.Add(a,_consts[89]))=d+1
q= *(*int32)(unsafe.Add(a,_consts[83]))
return l-q
a:g=b&-4096+4096
*(*int32)(unsafe.Add(a,_consts[90]))=g
c=Fn11469(m,f,(g+e)<<2)
a=m.M
o=m.ExcPending
if o==0{*(*int32)(unsafe.Add(a,_consts[88]))=c
h= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[83]))=c+h<<2-1
p= *(*int32)(unsafe.Add(a,_consts[89]))
d=p
i=c
j=h
goto b
}
return 0
}
func Fn13982(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,e,f,k,g,l,n,o,p,c,q,r,s,t,u int32
var d,h,i,v,w,x,y,z int32
_,_=s,u
j=m.G0
b=j-4128
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[91]))
if e== -2{goto c
}
g=e
d:l= *(*int32)(unsafe.Add(a,_consts[92]))
if l== -2{goto e
}
c=g
f:if c<0{goto a
}
q=Fn14037(m,c,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=l1{goto g
}
d= *(*int32)(unsafe.Add(a,_consts[92]))
if d<0{goto a
}
*_i64(a,uint32(b)+uint32(_consts[93]))=0
*_i64(a,uint32(b)+uint32(_consts[94]))=1
h=1
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+16)=d
i=0
v=Fn14049(m,d+h,b+12,i,i,b+4112)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v<=0{goto a
}
h:x= *(*int32)(unsafe.Add(a,_consts[92]))
y=Fn14034(m,x,b+8,4)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if 0<y{goto h
}
a:m.G0=b+4128
return
c:f=Fn13997(m,9242285,268435456)
a=m.M
k=m.ExcPending
if k==0{*(*int32)(unsafe.Add(a,_consts[91]))=f
g=f
goto d
}
b:return
e:n=Fn13997(m,9242304,67108864)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[92]))=n
p= *(*int32)(unsafe.Add(a,_consts[91]))
c=p
goto f
g:s=27832068
t= *(*int32)(unsafe.Add(a,_consts[91]))
u=Fn14042(m,t)
a=m.M
*(*int32)(unsafe.Add(a,_consts[91]))= -1
goto a
}
func Fn14072(m*base.Module,l0 int32)int32{a:=m.M
var d,n,o,g,h,i,p,c,b,e,j,q,f,k,l int32
_=n
d=0
n=base.B2i32(l0<d)
if l0<d{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[95]))
if o<=l0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[96]))
if g==0{goto e
}
h=g+l0*20
i= *_i32(a,uint32(h))
if 0<=i{c=i
goto a
}
p=int32(*_u8(a,uint32(h)+8))
if p!=1{c=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=8
return 0
c:return l
a:b=Fn38022(m,40)
a=m.M
if b!=0{goto f
}
k=0
g:l=k
goto c
b:if l0<d{l=d
goto c
}
c=l0
goto a
e:c=l0
goto a
f:e=Fn38022(m,4096)
a=m.M
*_i32(a,uint32(b)+16)=e
if e==0{goto h
}
j=Fn37749(m,c,e,4096,0,b+28)
a=m.M
if j!=0{goto i
}
*_i64(a,uint32(b)+32)=4294967296
*_i64(a,uint32(b)+20)=17592186044416
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=c
f=b
d:k=f
goto g
h:Fn38023(m,b)
a=m.M
f=0
goto d
i:q= *_i32(a,uint32(b)+16)
Fn38023(m,q)
a=m.M
Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[24]))=j
f=0
goto d
}
func Fn14243(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,h,s,i,j,d,c,k,l,t,e,f,n,g,u int32
var o,p,v,w,q,x,y,z,A,B int32
_,_=v,A
r=m.G0
b=r-144
m.G0=b
*_i32(a,uint32(b)+12)=l1
h=Fn37964(m,b+16,128,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[97]))
j=0
if j<h{goto b
}
d=j
c:if 127<=d{goto d
}
c=d
e:k= *(*int32)(unsafe.Add(a,_consts[98]))
l=c+k+1
t= *(*int32)(unsafe.Add(a,_consts[99]))
if uint32(t)<uint32(l){goto f
}
o=i
p=k
g:if c!=0{goto h
}
i:v=28158628
w= *(*int32)(unsafe.Add(a,_consts[98]))
q=w+c
*(*int32)(unsafe.Add(a,_consts[98]))=q
x= *(*int32)(unsafe.Add(a,_consts[97]))
y=0
*_u8(a,uint32(x+q))=uint8(y)
m.G0=b+144
return
a:return
j:z= *(*int32)(unsafe.Add(a,_consts[81]))
A=Fn37951(m,9722571,24,1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:d=h
goto c
d:c=127
goto e
f:e=1
f=l<<(uint(e)%32)
*(*int32)(unsafe.Add(a,_consts[99]))=f
if uint32(f)<=uint32(e){goto k
}
n=f
l:g=Fn38025(m,i,n)
a=m.M
if g==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[97]))=g
u= *(*int32)(unsafe.Add(a,_consts[98]))
o=g
p=u
goto g
k:n=e
goto l
h:base.MemoryCopy(m,o+p,b+16,c)
goto i
}
func Fn14519(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,c,d,a,f int32
if l1==0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[100])))
if e&-2!=2{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if c==0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(c)))
switch d-6{case 0:a=757
goto a
case 1,2,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,24,25,26,27,28,29,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,50,51,52,53,54,55,56,57,58,59,60:goto b
case 4:goto c
case 14:goto d
case 23:goto e
case 30:goto f
case 49:goto g
case 61:goto h
default:}
switch d-92{case 0:goto i
default:case 9:goto j
case 25:goto k
}
b:return
a:Fn14610(m,l0,l1,a)
b=m.M
f=m.ExcPending
if f!=0{goto l
}
goto b
k:a=766
goto a
j:a=765
goto a
i:a=764
goto a
h:a=763
goto a
g:a=762
goto a
f:a=761
goto a
e:a=760
goto a
d:a=759
goto a
c:a=758
goto a
l:return
}
func Fn14620(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,e,c,h,i,j,k,l,n,o,p,q,r,s int32
var t,f,u,v,w int32
_=w
d=0
g=m.G0
b=g-80
m.G0=b
*_u8(a,uint32(l1))=uint8(d)
if l0==d{goto a
}
if l0==0{goto e
}
e= *_i32(a,uint32(l0)+44)
if e==5{goto f
}
c=base.B2i32(e==7)
c:if c!=0{goto g
}
j= *_i32(a,uint32(l0)+44)
switch j-1{case 0:goto h
default:case 3:goto i
case 5:goto j
case 12:goto k
}
f= *_i32(a,uint32(l0)+32)
if f==0{goto a
}
*_i32(a,uint32(b))=f
Fn14450(m,l1,l2,8635152,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:if l1==0{goto d
}
v=int32(*_u8(a,uint32(l1)))
if v==0{goto d
}
w=Fn37997(m,l1+1)
a=m.M
d:m.G0=b+80
return
e:c=0
goto c
f:c=1
goto c
g:h= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+64)=h
Fn14450(m,l1,l2,9337221,b- -64)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
k:r=Fn14774(m,511)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(b)+48)=r
Fn14450(m,l1,l2,8635152,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
i:o=Fn14774(m,508)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+32)=o
Fn14450(m,l1,l2,8635152,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
h:Fn14450(m,l1,l2,9357721,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
j:k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+16)=k
Fn14450(m,l1,l2,9337663,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn14639(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,f,K,L,N,O,P,Q,R,c,S,s,g,t,h,i int32
var j,u,k,l,v,w,n,x,y,z,A,o,B,C,p,D int32
var d,E,q,F,T,e,G,H,U,b,I,V,J,W int32
_,_=O,Q
r=0
f= *_i32(a,uint32(l2)+4)
if f==r{goto c
}
K= *_i32(a,uint32(f))
if 1<uint32(K-163){goto d
}
L= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(L)+28)=1
N= *_i32(a,uint32(l0)+204)
if N!=0{goto d
}
O=Fn14597(m,l0,98,1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q=Fn14597(m,l0,100,1)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d:c= *_i32(a,uint32(l2)+20)
if c==0{goto e
}
S=9510238
s=5
if c==0{goto h
}
g=int32(*_u8(a,uint32(c)))
t=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if g==t{goto i
}
x=s
y=t
z=g
j:if x==0{goto k
}
if base.I32_extend8_s(y)<base.I32_extend8_s(z){goto l
}
A= -1
m:o=A
f:p=o
g:if p!=0{goto e
}
b=393216
a:I= *_i32(a,uint32(l0)+68)
V= *_i32(a,uint32(I)+32)
*_i32(a,uint32(I)+32)=V&(b|57344)
J= *_i32(a,uint32(f)+8)
if J==0{goto c
}
m.T0[J].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
c:return
b:return
e:D= *_i32(a,uint32(l2)+4)
if D==0{b=r
goto a
}
d=57344
if l1==0{b=d
goto a
}
E= *_i32(a,uint32(l1)+28)
if E==0{b=d
goto a
}
q= *_i32(a,uint32(E)+12)
if q==0{b=d
goto a
}
F= *_i32(a,uint32(q))
if F==0{b=d
goto a
}
T= *_i32(a,uint32(D))
e=q+4
G=F
n:if G!=T{goto o
}
U= *_i32(a,uint32(e))
b=U
goto a
h:if c!=0{goto p
}
B= -1
q:if c!=S{goto r
}
C=0
s:p=C
goto g
i:h=c+1
i=9510239
j=s
u=g
t:k=0
if u==k{o=k
goto f
}
if j==0{o=k
goto f
}
l=1
v=j-l
w=int32(*_u8(a,uint32(i)))
n=int32(*_u8(a,uint32(h)))
if w==n{h=h+l
i=i+l
j=v
u=n
goto t
}
x=v
y=w
z=n
goto j
k:p=0
goto g
l:A=1
goto m
p:B=1
goto q
r:C=B
goto s
o:H= *_i32(a,uint32(e+4))
if H!=0{e=e+8
G=H
goto n
}
b=d
goto a
}
func Fn14837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,k,g,c,d,l,n,o,p,z,A,q,r,s int32
var B,C,h,i,t,j,u,v,w,x,D,E,y int32
b=0
e=8-l1
f=l3+1
if 2<=uint32(f){goto a
}
t=b
j=b
b:u=1
v=int32(*_u16(a,uint32(l0+j<<(uint(u)%32))))
if v==65535{goto c
}
w=v
d:x=2
D= *_i32(a,uint32(base.I32_extend16_s(w)<<(uint(e)%32)<<(uint(x)%32))+uint32(_consts[102]))
E= *_i32(a,uint32(l2+j<<(uint(x)%32)))
y=D*E+t
e:return int32(uint32(y)>>8)
a:k=1
if uint32(f)<=uint32(k){goto f
}
g=f
g:c=l0
d=l2
l=b
n=b
h:o=int32(*_u16(a,uint32(c+2)))
if o==65535{goto i
}
p=o
j:z= *_i32(a,uint32(base.I32_extend16_s(p)<<(uint(e)%32)<<2)+uint32(_consts[102]))
A= *_i32(a,uint32(d+4))
q=int32(*_u16(a,uint32(c)))
if q==65535{goto k
}
r=q
l:s=2
B= *_i32(a,uint32(base.I32_extend16_s(r)<<(uint(e)%32)<<(uint(s)%32))+uint32(_consts[102]))
C= *_i32(a,uint32(d))
h=z*A+(B*C+l)
i=n+s
if g&-2!=i{c=c+4
d=d+8
l=h
n=i
goto h
}
if g&1==0{y=h
goto e
}
t=h
j=i
goto b
f:g=k
goto g
i:p=1
goto j
k:r=1
goto l
c:w=u
goto d
}
func Fn15188(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,s,e,f,g,q,t,u,h,i,j,v,k,l,n int32
var r,w,x,o,p,c int32
a=0
if l1==a{c=a
goto a
}
if uint32(l0)<=65535{goto b
}
j= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if j==0{c=a
goto a
}
if j<=0{c=a
goto a
}
v= *(*int32)(unsafe.Add(b,uint32(l1)+12))
k=j-1
l=a
c:n=int32(uint32(k+l)>>1)
r=v+n<<3
w= *(*int32)(unsafe.Add(b,uint32(r)))
if uint32(l0)<uint32(w){goto d
}
x= *(*int32)(unsafe.Add(b,uint32(r)+4))
if uint32(l0)<=uint32(x){goto e
}
o=k
p=n+1
f:if p<=o{k=o
l=p
goto c
}
g:c=0
a:return c
b:d= *(*int32)(unsafe.Add(b,uint32(l1)))
if d==0{c=a
goto a
}
if d<=0{c=a
goto a
}
s= *(*int32)(unsafe.Add(b,uint32(l1)+8))
e=d-1
f=a
h:g=int32(uint32(e+f)>>1)
q=s+g<<2
t=int32(*(*uint16)(unsafe.Add(b,uint32(q))))
if l0<t{goto i
}
u=int32(*(*uint16)(unsafe.Add(b,uint32(q)+2)))
if uint32(l0&65535)<=uint32(u){goto j
}
h=e
i=g+1
k:if i<=h{e=h
f=i
goto h
}
goto g
i:h=g-1
i=f
goto k
j:return 1
d:o=n-1
p=l
goto f
e:return 1
}
func Fn15380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,i,c,j,k,b,l,e,n,o,p,q,r,s,t int32
var f,u int32
var d int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
c=Fn15378(m,l0,l1,l2,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto e
}
f:f=0
g:u=m.G0
m.G0=u+32
return f
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(c)+32)=l0
if l3!=0{goto h
}
i:f=c
goto g
b:Fn15359(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
j:Fn15359(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:k= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,60)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto b
}
d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
e=Fn15578(m,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+40)=e
if e==0{goto j
}
o= *(*int32)(unsafe.Add(a,_consts[104]))
if o==0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[105]))
if p==0{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c: *_i32(a,uint32(c)+16)=b
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+20)=c
goto i
}
func Fn15487(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,v,f,w,c,x,b,y,n,d,o,e,p,q,z,r int32
var A,g,h,B,C,s,D,E,F,G,H,I,J,K,i,L int32
var N,O,j,t,P,k int32
var u int64
l=0
v=m.G0
f=v-16
m.G0=f
if l0!=0{goto h
}
c=l
i:x= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[x].(func(*base.Module,int32)int32)(m,28)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{k=l
goto c
}
*_i32(a,uint32(b)+24)=0
u=0
*_i64(a,uint32(b)+16)=u
*_i64(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=l2
if l1!=0{goto j
}
k:k=b
c:m.G0=f+16
return k
h:w= *_i32(a,uint32(l0)+80)
c=w
goto i
a:return 0
d:Fn15488(m,l0,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k=0
goto c
j:n=f+12
d=0
if l1==d{g=d
goto b
}
if n==0{g=d
goto b
}
o=int32(*_u8(a,uint32(l1)))
if o==58{g=d
goto b
}
e=d
p=o
l:q=p&255
if q==0{goto e
}
if q!=58{goto m
}
r=l1+e+1
A=int32(*_u8(a,uint32(r)))
if A==0{goto e
}
*_i32(a,uint32(n))=e
h=r
n:if h==0{goto o
}
s= *_i32(a,uint32(f)+12)
if c==0{goto p
}
H=Fn15102(m,c,l1,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+24)=H
J=Fn15102(m,c,h,-1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=J
q: *_i32(a,uint32(b)+8)=i
L= *_i32(a,uint32(b)+24)
if L!=0{t=i
goto f
}
goto d
f:if t==0{goto d
}
goto k
g: *_i32(a,uint32(b)+8)=j
t=j
goto f
r:N=Fn15102(m,c,l1,-1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=N
goto g
b:h=g
goto n
e:g=0
goto b
m:z=int32(*_u8(a,uint32(e+(l1+1))))
e=e+1
p=z
goto l
o:if c!=0{goto r
}
B=Fn15578(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
goto g
p:D=Fn15577(m,l1,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+24)=D
F=Fn15578(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=F
goto q
}
func Fn15652(m*base.Module,l0 int32)int32{a:=m.M
var c,p,Y,j,u,Z,v,w,r,x,y,z,aa,ab,f,A int32
var ac,k,ad,ae,B,af,C,d,D,E,s,F,G,H,ag,ah int32
var g,I,ai,l,aj,ak,J,al,K,e,L,N,t,O,P,Q int32
var am,an,h,R,ao,n,ap,aq,S,ar,T,i,o,q,U,V int32
var W,X,as,at,b int32
c=0
if l0==c{b=c
goto a
}
p= *_i32(a,uint32(l0)+36)
if p==0{b=c
goto a
}
Y=int32(*_u8(a,uint32(p)+52))
if Y&1!=0{b=c
goto a
}
j= *_i32(a,uint32(p)+16)
if j==0{b=c
goto a
}
u= *_i32(a,uint32(p)+20)
if u==0{b=c
goto a
}
Z=int32(*_u8(a,uint32(u)))
if Z!=0{b=c
goto a
}
v=9178934
w=0
if j==w{goto f
}
r=Fn37997(m,v)
a=m.M
if r<=0{goto m
}
x=int32(*_u8(a,uint32(j)))
if x==0{goto f
}
y=0
if y<r{goto n
}
z=y
o:aa=int32(*(*uint8)(unsafe.Add(a,_consts[106])))
ab=int32(*_u8(a,uint32(aa)+uint32(_consts[107])))
f=j
A=x
p:ac=int32(*_u8(a,uint32(A&255)+uint32(_consts[107])))
if ac!=ab{goto i
}
if f==v{goto q
}
k=0
r:ad=int32(*_u8(a,uint32(f+k)))
ae=int32(*_u8(a,uint32(ad)+uint32(_consts[107])))
B=int32(*_u8(a,uint32(k)+uint32(_consts[106])))
af=int32(*_u8(a,uint32(B)+uint32(_consts[107])))
if ae!=af{goto i
}
if k==z-1{goto s
}
if B!=0{k=k+1
goto r
}
d=f
b:if d==0{b=c
goto a
}
D=9188306
E=0
if d==E{goto g
}
s=Fn37997(m,D)
a=m.M
if s<=0{goto t
}
F=int32(*_u8(a,uint32(d)))
if F==0{goto g
}
G=0
if G<s{goto u
}
H=G
v:ag=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
ah=int32(*_u8(a,uint32(ag)+uint32(_consts[107])))
g=d
I=F
w:ai=int32(*_u8(a,uint32(I&255)+uint32(_consts[107])))
if ai!=ah{goto j
}
if g==D{goto x
}
l=0
y:aj=int32(*_u8(a,uint32(g+l)))
ak=int32(*_u8(a,uint32(aj)+uint32(_consts[107])))
J=int32(*_u8(a,uint32(l)+uint32(_consts[108])))
al=int32(*_u8(a,uint32(J)+uint32(_consts[107])))
if ak!=al{goto j
}
if l==H-1{goto z
}
if J!=0{l=l+1
goto y
}
e=g
c:if e==0{b=c
goto a
}
L=9358863
N=0
if e==N{goto h
}
t=Fn37997(m,L)
a=m.M
if t<=0{goto A
}
O=int32(*_u8(a,uint32(e)))
if O==0{goto h
}
P=0
if P<t{goto B
}
Q=P
C:am=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
an=int32(*_u8(a,uint32(am)+uint32(_consts[107])))
h=e
R=O
D:ao=int32(*_u8(a,uint32(R&255)+uint32(_consts[107])))
if ao!=an{goto k
}
if h==L{goto E
}
n=0
F:ap=int32(*_u8(a,uint32(h+n)))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[107])))
S=int32(*_u8(a,uint32(n)+uint32(_consts[109])))
ar=int32(*_u8(a,uint32(S)+uint32(_consts[107])))
if aq!=ar{goto k
}
if n==Q-1{goto G
}
if S!=0{n=n+1
goto F
}
i=h
d:if i==0{b=c
goto a
}
o=0
H:q=int32(*_u8(a,uint32(o+(i+8))))
if uint32((q-48)&255)<10{goto e
}
if uint32((q|32-97)&255)<26{goto e
}
U=q-45
if int32(1)<<(uint(U)%32)&8197!=0{goto I
}
V=0
J:if V!=0{goto e
}
if q==95{goto e
}
W=0
if o==W{b=W
goto a
}
X=Fn15577(m,i+8,o)
a=m.M
as=m.ExcPending
if as!=0{goto l
}
if X!=0{b=X
goto a
}
Fn15273(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto l
}
b=0
a:return b
f:d=w
goto b
m:d=j
goto b
n:z=r
goto o
i:C=int32(*_u8(a,uint32(f)+1))
if C!=0{f=f+1
A=C
goto p
}
goto f
q:d=f
goto b
s:d=f
goto b
g:e=E
goto c
t:e=d
goto c
u:H=s
goto v
j:K=int32(*_u8(a,uint32(g)+1))
if K!=0{g=g+1
I=K
goto w
}
goto g
x:e=g
goto c
z:e=g
goto c
h:i=N
goto d
A:i=e
goto d
B:Q=t
goto C
k:T=int32(*_u8(a,uint32(h)+1))
if T!=0{h=h+1
R=T
goto D
}
goto h
E:i=h
goto d
G:i=h
goto d
e:o=o+1
goto H
I:V=base.B2i32(uint32(U)<=13)
goto J
l:return 0
}
func Fn15706(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,h,d,r,i,j,s,t,u,e,k,l,f,g int32
var v,w,x,y,b,c,n,z int32
_,_=s,x
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
h= *_i32(a,uint32(l0)+16)
if h!=2{goto e
}
n=0
f:z=m.G0
m.G0=z+32
return n
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0)+64)
if d==0{goto g
}
if h!=4{goto h
}
e=d
i:k= *_i32(a,uint32(e)+24)
if k!=0{goto j
}
l=1
f=2
g= *_i32(a,uint32(e)+20)
if g==0{b=l
c=f
goto a
}
v= *_i32(a,uint32(g)+4)
if v==9{goto k
}
*_i32(a,uint32(l0)+64)=g
*_i32(a,uint32(l0)+16)=4
w= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=w-1
x=Fn15706(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
b=l
c=f
a: *_i32(a,uint32(l0)+16)=c
n=b
goto f
b:b=1
c=0
goto a
g:r= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(r)+12)
if i!=0{*_i32(a,uint32(l0)+64)=i
goto b
}
b=0
c=2
goto a
h:j= *_i32(a,uint32(d)+24)
if j!=0{goto l
}
*_i32(a,uint32(l0)+16)=4
s=Fn15694(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u= *_i32(a,uint32(l0)+64)
e=u
goto i
l: *_i32(a,uint32(l0)+64)=j
goto b
c:return 0
j: *_i32(a,uint32(l0)+64)=k
goto b
k:b=0
c=f
goto a
}
func Fn15735(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,o,h,i,j,p,q,k,r,l,s,n,t,u,b int32
var v,w,x,e,f,c int32
d= -1
if l0==0{c=d
goto b
}
if l1==0{goto e
}
r= *_i32(a,uint32(l0))
if r!=0{c=d
goto b
}
l= *_i32(a,uint32(l0)+116)
if l!=0{goto f
}
g:n= *_i32(a,uint32(l0)+120)
if n!=0{goto h
}
i: *_i32(a,uint32(l0)+124)=0
b=Fn15846(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+120)=b
if b==0{c=d
goto b
}
w= *_i32(a,uint32(l0)+108)
if w==0{goto j
}
k:if b!=0{goto l
}
c: *_i64(a,uint32(l0)+128)=0
e=8
f=2
d: *_i32(a,uint32(l0+e))=f
c=0
b:return c
e:g= *_i32(a,uint32(l0)+116)
if g!=0{goto m
}
n:h=124
i=0
j= *_i32(a,uint32(l0)+120)
if j==i{e=h
f=i
goto d
}
p= *_i32(a,uint32(l0)+124)
if p==0{goto o
}
p:k=0
*_i32(a,uint32(l0)+120)=k
e=h
f=k
goto d
m:Fn15790(m,g)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(l0)+116)=0
goto n
}
a:return 0
o:Fn15847(m,j)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto p
f:Fn15790(m,l)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+116)=0
goto g
h:t= *_i32(a,uint32(l0)+124)
if t==0{goto q
}
r: *_i32(a,uint32(l0)+120)=0
goto i
q:Fn15847(m,n)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto r
j:x= *_i32(a,uint32(l0)+188)
if x==0{goto c
}
goto k
l: *_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b)+12)=10396
*_i32(a,uint32(b))=l0
goto c
}
func Fn15865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var af,ag,ah,j,r,s,t,N,ai,O,e,f,u,aj,v,w int32
var x,y,P,ak,Q,g,k,l,al,R,h,am,an,ao,S,ap int32
var aq,z,A,ar,B,as,at,n,o,au,T,C,av,U,V,D int32
var aw,W,b,E,ax,X,Y,i,ay,az,aA,Z,aB,aC,F,G int32
var aD,H,aE,aF,p,q,aG,aa,I,aH,ab,ac,J,aI,ad,c int32
var K,aJ,ae,d,L,aK int32
af=m.G0
ag=m.G4
if af-ag<65536{goto r
}
ah=m.G0
m.G0=ah-32
j= *_i32(a,uint32(l0)+8)
if j==0{goto i
}
r= *_i32(a,uint32(l1)+8)
if j==r{goto s
}
if j==0{goto t
}
if r==0{goto u
}
s=j
t=r
v:N=int32(*_u8(a,uint32(s)))
ai=int32(*_u8(a,uint32(t)))
if N!=ai{goto w
}
O=1
if N!=0{s=s+O
t=t+O
goto v
}
e=1
e:if e!=0{goto i
}
L=0
j:aK=m.G0
m.G0=aK+32
return L
r:base.Wasm_trap_unreachable()
for{}
i:f= *_i32(a,uint32(l0)+12)
if f==0{goto k
}
u= *_i32(a,uint32(l1)+36)
aj=int32(*_u8(a,uint32(f)))
if aj==0{goto x
}
v=0
if u==v{d=v
goto a
}
w= *_i32(a,uint32(u)+8)
if f==w{goto y
}
if f==0{goto z
}
if w==0{goto A
}
x=f
y=w
B:P=int32(*_u8(a,uint32(x)))
ak=int32(*_u8(a,uint32(y)))
if P!=ak{goto C
}
Q=1
if P!=0{x=x+Q
y=y+Q
goto B
}
g=1
f:if g==0{d=v
goto a
}
k:k= *_i32(a,uint32(l0)+40)
if k==0{goto g
}
l=0
al= *_i32(a,uint32(k))
switch al-2{case 0:goto D
default:d=l
case 15:goto E
}
a:L=d
goto j
s:e=1
goto e
t:e=0
goto e
u:e=0
goto e
w:e=0
goto e
x:if u==0{goto k
}
L=0
goto j
y:g=1
goto f
z:g=0
goto f
A:g=0
goto f
C:g=0
goto f
g:d=1
goto a
E:Y= *_i32(a,uint32(k)+40)
if Y==0{d=l
goto a
}
i=Y
F:ay=m.G0
az=m.G4
if ay-az<65536{goto G
}
aA=m.G0
m.G0=aA-32
Z= *_i32(a,uint32(i)+8)
if Z==0{goto l
}
aB= *_i32(a,uint32(l1)+8)
aC=Fn15581(m,Z,aB)
a=m.M
if aC!=0{goto l
}
K=0
m:aJ=m.G0
m.G0=aJ+32
if K!=0{goto g
}
ae= *_i32(a,uint32(i)+32)
if ae!=0{i=ae
goto F
}
d=l
goto a
D:R= *_i32(a,uint32(k)+24)
if R==0{goto g
}
h=R
H:am=m.G0
an=m.G4
if am-an<65536{goto I
}
ao=m.G0
m.G0=ao-32
S= *_i32(a,uint32(h)+8)
if S==0{goto n
}
ap= *_i32(a,uint32(l1)+8)
aq=Fn15581(m,S,ap)
a=m.M
if aq!=0{goto n
}
E=0
o:ax=m.G0
m.G0=ax+32
if E!=0{d=l
goto a
}
X= *_i32(a,uint32(h)+32)
if X!=0{h=X
goto H
}
goto g
I:base.Wasm_trap_unreachable()
for{}
n:z= *_i32(a,uint32(h)+12)
if z==0{goto p
}
A= *_i32(a,uint32(l1)+36)
ar=int32(*_u8(a,uint32(z)))
if ar==0{goto J
}
B=0
if A==B{b=B
goto b
}
as= *_i32(a,uint32(A)+8)
at=Fn15581(m,z,as)
a=m.M
if at==0{b=B
goto b
}
p:n= *_i32(a,uint32(h)+40)
if n==0{goto h
}
o=0
au= *_i32(a,uint32(n))
switch au-2{case 0:goto K
default:b=o
case 15:goto L
}
b:E=b
goto o
J:if A==0{goto p
}
E=0
goto o
h:b=1
goto b
L:V= *_i32(a,uint32(n)+40)
if V==0{b=o
goto b
}
D=V
M:aw=Fn15865(m,D,l1)
a=m.M
if aw!=0{goto h
}
W= *_i32(a,uint32(D)+32)
if W!=0{D=W
goto M
}
b=o
goto b
K:T= *_i32(a,uint32(n)+24)
if T==0{goto h
}
C=T
N:av=Fn15865(m,C,l1)
a=m.M
if av!=0{b=o
goto b
}
U= *_i32(a,uint32(C)+32)
if U!=0{C=U
goto N
}
goto h
G:base.Wasm_trap_unreachable()
for{}
l:F= *_i32(a,uint32(i)+12)
if F==0{goto q
}
G= *_i32(a,uint32(l1)+36)
aD=int32(*_u8(a,uint32(F)))
if aD==0{goto O
}
H=0
if G==H{c=H
goto c
}
aE= *_i32(a,uint32(G)+8)
aF=Fn15581(m,F,aE)
a=m.M
if aF==0{c=H
goto c
}
q:p= *_i32(a,uint32(i)+40)
if p==0{goto d
}
q=0
aG= *_i32(a,uint32(p))
switch aG-2{case 0:goto P
default:c=q
case 15:goto Q
}
c:K=c
goto m
O:if G==0{goto q
}
K=0
goto m
d:c=1
goto c
Q:ac= *_i32(a,uint32(p)+40)
if ac==0{c=q
goto c
}
J=ac
R:aI=Fn15865(m,J,l1)
a=m.M
if aI!=0{goto d
}
ad= *_i32(a,uint32(J)+32)
if ad!=0{J=ad
goto R
}
c=q
goto c
P:aa= *_i32(a,uint32(p)+24)
if aa==0{goto d
}
I=aa
S:aH=Fn15865(m,I,l1)
a=m.M
if aH!=0{c=q
goto c
}
ab= *_i32(a,uint32(I)+32)
if ab!=0{I=ab
goto S
}
goto d
goto d
}
func Fn16075(m*base.Module,l0 int32)int32{c:=m.M
var f,p,g,d,a,h,i,q,e,r,s,t,u,j,k,v int32
var b,l,w,x,y,z,n,o,A int32
f=1
p= *(*int32)(unsafe.Add(c,uint32(l0)+12))
g=p&15
if uint32(g)<=uint32(f){goto a
}
d=g
b:a= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if a<=0{goto c
}
b=a-1
l=100
w=base.I32_div_u_s(b,l)
x=base.I32_div_u_s(b,int32(400))
y=base.I32_rem_u_s(a,l)
if a&3==0{goto d
}
e:z=base.I32_rem_u_s(a,int32(400))
if z!=0{goto f
}
n=24107104
g:o=n
h:A= *(*int32)(unsafe.Add(c,uint32(o+d<<2-4)))
return int32(uint32(b)>>2)-w+x+b*365+A
a:d=f
goto b
c:h=0
i=h-a
q=base.I32_rem_u_s(i,int32(100))
e=a+1
r=base.I32_div_s(e,int32(400))
s=base.I32_div_s(e,int32(-100))
t=base.I32_div_s(e,int32(4))
if a&3==h{goto i
}
j:u=base.I32_rem_u_s(i,int32(400))
if u!=0{goto k
}
j=24107104
l:k=j
m:v= *(*int32)(unsafe.Add(c,uint32(k+d<<2-4)))
return v+(t+a*365+s+r)
i:if q!=0{k=24107104
goto m
}
goto j
k:j=24107152
goto l
d:if y!=0{o=24107104
goto h
}
goto e
f:n=24107152
goto g
}
func Fn16092(m*base.Module,l0 int32)int32{a:=m.M
var n,e,b,o,p,j,q,r,f,s,c,t,u,g,v,h int32
var w,x,i,y,z,A,k,B,l,C,D,d int32
_,_=o,t
n=m.G0
e=n-32
m.G0=e
if l0==0{goto c
}
j= *_i32(a,uint32(l0)+4)
if j==0{goto d
}
q= *_i32(a,uint32(j))
r= *_i32(a,uint32(q))
f=r
e:if f==0{goto f
}
g= -1
if f==0{goto g
}
v= *_i32(a,uint32(f)+8)
h=v
h:if h==0{d=g
goto a
}
w= *_i32(a,uint32(h)+4)
if w!=16{d=g
goto a
}
x= *_i32(a,uint32(l0))
i=Fn15573(m,x,9357934)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if i<0{d=g
goto a
}
z= *_i32(a,uint32(l0)+16)
if z!=0{goto i
}
l=i
j:C= *_i32(a,uint32(l0)+4)
Fn15479(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d=l
a:m.G0=e+32
return d
c: *_i32(a,uint32(e))=9831392
b=0
o=Fn15158(m,b,b,b,b,b,25,1,3,b,b,b,b,b,8635152,e)
a=m.M
p=m.ExcPending
if p==0{d= -1
goto a
}
b:return 0
d:f=0
goto e
f:s= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e)+16)=9830972
c=0
t=Fn15158(m,c,c,c,s,c,25,1,3,c,c,c,c,c,8635152,e+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d= -1
goto a
g:h=0
goto h
i:A= *_i32(a,uint32(l0))
k=Fn15573(m,A,9843598)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if k<0{d=g
goto a
}
l=i+k
goto j
}
func Fn16116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,n,d,o,p,e,q,r,s,t,u,f int32
var v,w,g,x,y,z,A,h,B,C,D,c int32
i=m.G0
b=i-16
m.G0=b
j=Fn15422(m,l1,l2,8968125,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto d
}
e:e= *_i32(a,uint32(b)+12)
if e!=0{c=e
goto b
}
q= *_i32(a,uint32(l0)+52)
if q!=0{goto f
}
g:x=Fn15422(m,l1,l2,0,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{goto h
}
c:D= *_i32(a,uint32(b)+12)
c=D
b:m.G0=b+16
return c
a:return 0
d: *_i64(a,uint32(l0)+44)=8589934593
l= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=l+1
n= *_i32(a,uint32(l0)+76)
d=0
o= *_i32(a,uint32(l0)+80)
Fn15147(m,n,d,o,11,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto e
f:r=Fn15422(m,l1,l2,8968157,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<0{goto i
}
j:g= *_i32(a,uint32(b)+12)
if g!=0{c=g
goto b
}
goto g
i: *_i64(a,uint32(l0)+44)=8589934593
t= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=t+1
u= *_i32(a,uint32(l0)+76)
f=0
v= *_i32(a,uint32(l0)+80)
Fn15147(m,u,f,v,11,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto j
h: *_i64(a,uint32(l0)+44)=8589934593
z= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=z+1
A= *_i32(a,uint32(l0)+76)
h=0
B= *_i32(a,uint32(l0)+80)
Fn15147(m,A,h,B,11,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn16153(m*base.Module,l0 int32)int32{a:=m.M
var c,o,b,g,p,q,r,h,d,i,j,k,s,l,n,t int32
var e,u,v,w,f int32
c=0
o=m.G0
b=o-32
m.G0=b
if l0==c{f=c
goto a
}
g= *_i32(a,uint32(l0)+16)
if g==0{goto c
}
q= *_i32(a,uint32(g))
switch q-1{case 0,8:goto d
default:}
*_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l0)+8)=11
f=c
a:m.G0=b+32
return f
c: *_i32(a,uint32(b))=9007568
Fn16140(m,l0,10,9742251,b)
a=m.M
p=m.ExcPending
if p==0{*_i32(a,uint32(l0)+8)=10
f=c
goto a
}
b:return 0
d:h=0
d= *_i32(a,uint32(l0)+20)
if h<d{goto e
}
e=h
f:u= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=0
v= *_i32(a,uint32(l0)+12)
Fn16146(m,v,e)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
f=u
goto a
e:i=1
j=d-i
*_i32(a,uint32(l0)+20)=j
k= *_i32(a,uint32(l0)+28)
if d!=i{goto g
}
l=c
h: *_i32(a,uint32(l0)+16)=l
n=k+j<<2
t= *_i32(a,uint32(n))
*_i32(a,uint32(n))=0
e=t
goto f
g:s= *_i32(a,uint32(k+d<<2-8))
l=s
goto h
}
func Fn16170(m*base.Module,l0 int32)int32{a:=m.M
var d,g,b,h,i,j,e,k,l,n,o,f,p,q,r,s int32
var t,u,c int32
var v,w,x,y,z,A int64
d=0
if l0==d{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,48)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{c=d
goto b
}
v= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=v
w= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=w
x= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=x
y= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=z
A= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=A
i= *_i32(a,uint32(l0))
switch i-1{case 0,8:goto d
case 1,2:c=b
goto b
case 3:goto e
default:case 7:goto f
}
t= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
b:return c
c:return 0
a:return 0
f:s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=s
return b
d:o= *_i32(a,uint32(l0)+4)
f=Fn16162(m,0,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f==0{goto g
}
*_i32(a,uint32(b)+8)=0
return b
e:j= *_i32(a,uint32(l0)+24)
e=Fn15578(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+24)=e
if e!=0{goto h
}
l= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
h:return b
g:q= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
}
func Fn16196(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,e,f,s,j,k,t,u,g,v,b,l,n,c,w,o int32
var p,q,h,r,d int32
i=0
if l0==i{goto c
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto d
}
if l1==0{goto e
}
u= *_i32(a,uint32(l1)+4)
if u==18{goto f
}
g= *_i32(a,uint32(l1)+12)
if g==0{b=l1
goto b
}
v= *_i32(a,uint32(g)+4)
switch v-14{case 0:goto g
default:d=g
case 3:b=l1
goto b
}
a:return d
c:return 0
d:return 0
e:f= *_i32(a,uint32(e)+4)
if f==0{d=i
goto a
}
s= *_i32(a,uint32(f)+4)
switch s-2{case 0,16:d=i
goto a
default:}
j= *_i32(a,uint32(e))
if j==f{goto h
}
k=f
i:t= *_i32(a,uint32(k)+12)
return t
h:k=j
goto i
f:return 0
b:l= *_i32(a,uint32(e)+4)
if l==b{goto j
}
n= *_i32(a,uint32(b)+24)
if n!=0{goto k
}
p=b
l:q=p
m:h= *_i32(a,uint32(q)+20)
if h==0{goto n
}
if h==l{goto o
}
r= *_i32(a,uint32(h)+24)
if r==0{q=h
goto m
}
d=r
goto a
g:b=g
goto b
j:return 0
p:d=c
goto a
k:c=n
q:w= *_i32(a,uint32(c)+4)
switch w-14{case 0,3:goto r
default:goto p
}
s:p=c
goto l
r:o= *_i32(a,uint32(c)+24)
if o!=0{c=o
goto q
}
goto s
n:return 0
o:return 0
}
func Fn16246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,d,h,k,l,i,n,e,o,p,q,r,f,g,s int32
var t,u,v,w,x,y,z,A,B,b int32
_=z
j=m.G0
c=j-16
m.G0=c
d= -1
h= *_i32(a,uint32(l0)+32)
if h==0{b=d
goto a
}
k= *_i32(a,uint32(l0)+28)
if k==0{goto c
}
f=h
d:g= *_i32(a,uint32(f)+12)
if g<0{goto e
}
if l1!=0{goto f
}
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(w)+212)
y= *_i32(a,uint32(f)+8)
z=Fn16250(m,l0,y+g*40)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(B)+212)=x
b=0
a:m.G0=c+16
return b
c:l= *(*int32)(unsafe.Add(a,_consts[103]))
i=m.T0[l].(func(*base.Module,int32)int32)(m,40)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+28)=i
if i==0{goto g
}
*_i32(a,uint32(l0)+24)=10
*_i64(a,uint32(l0)+16)=0
r= *_i32(a,uint32(l0)+32)
f=r
goto d
b:return 0
g: *_i32(a,uint32(l0)+8)=15
e= *_i32(a,uint32(l0)+12)
if e==0{b=d
goto a
}
o= *_i32(a,uint32(e)+132)
p= *_i32(a,uint32(e)+128)
Fn15147(m,o,0,p,12,e+136)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
b=d
goto a
e: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=d
goto a
f:t= *_i32(a,uint32(f)+8)
u=Fn16249(m,l0,t+g*40,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=u
goto a
}
func Fn16270(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,j,k,l,n,d,t,o,p,e,u,q,f,v,r int32
var g,w,s,h,x,b int32
if l0==0{goto d
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto e
}
if l1==0{goto f
}
r= *_i32(a,uint32(l1)+4)
if uint32(r-3)<6{goto b
}
switch r-1{case 0,19:goto b
default:b=0
}
a:return b
d:return 0
e:return 0
f:c= *_i32(a,uint32(i)+4)
if c==0{goto g
}
j= *_i32(a,uint32(c)+4)
if 13<uint32(j){goto h
}
k=int32(1)<<(uint(j)%32)
if k&2146==0{goto i
}
e= *_i32(a,uint32(c)+12)
if e==0{goto j
}
u= *_i32(a,uint32(e)+4)
if u==1{b=e
goto a
}
q=e
k:f= *_i32(a,uint32(q)+24)
if f==0{goto l
}
v= *_i32(a,uint32(f)+4)
if v!=1{q=f
goto k
}
b=f
goto a
g:return 0
h:return 0
i:l=0
if k&8704==l{b=l
goto a
}
if c==0{goto c
}
n= *_i32(a,uint32(c)+12)
if n==0{goto c
}
d=n
m:t= *_i32(a,uint32(d)+4)
if t==1{goto n
}
o= *_i32(a,uint32(d)+24)
if o!=0{d=o
goto m
}
c:p=0
o:return p
n:p=d
goto o
j:return 0
l:return 0
b:g= *_i32(a,uint32(l1)+24)
if g==0{goto p
}
w= *_i32(a,uint32(g)+4)
if w==1{b=g
goto a
}
s=g
q:h= *_i32(a,uint32(s)+24)
if h==0{goto r
}
x= *_i32(a,uint32(h)+4)
if x!=1{s=h
goto q
}
b=h
goto a
p:return 0
r:return 0
}
func Fn16288(m*base.Module,l0 int32)int32{a:=m.M
var p,q,P,c,Q,r,R,S,d,s,t,T,U,u,v,w int32
var b,V,x,W,X,e,y,z,Y,Z,aa,f,ab,A,ac,ad int32
var g,B,C,D,ae,af,h,ag,E,ah,ai,i,F,G,aj,ak int32
var j,al,H,am,an,k,I,J,ao,ap,aq,l,ar,K,as,at int32
var n,L,au,av,aw,ax,N int32
var O,ay,o int64
_=aw
p= *_i32(a,uint32(l0)+940)
q= *_i32(a,uint32(p)+280)
if q==0{goto j
}
c=0
if l0==c{d=c
goto b
}
Q= *_i32(a,uint32(l0))
if Q!=0{d=c
goto b
}
r= *_i32(a,uint32(l0)+48)
if r!=0{goto k
}
S= *_i32(a,uint32(l0)+44)
d=S
b:s=d
l:t=0
T=Fn17205(m,s,49,t,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u= *_i32(a,uint32(l0)+940)
v=q-T
*_i32(a,uint32(u)+284)=v
*_i32(a,uint32(u)+280)=0
w=v
m:b=0
if l0==b{e=b
goto c
}
V= *_i32(a,uint32(l0))
if V!=0{e=b
goto c
}
x= *_i32(a,uint32(l0)+48)
if x!=0{goto n
}
X= *_i32(a,uint32(l0)+44)
e=X
c:y=e
o:z=0
Y=Fn17205(m,y,49,z,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if uint32(256-Y)<=uint32(w){goto d
}
O=0
if l0==0{o=O
goto e
}
aa= *_i32(a,uint32(l0))
if aa!=0{o=O
goto e
}
ay= *_i64(a,uint32(l0)+2008)
o=ay
e:if o&4096!=0{N=b
goto p
}
f=0
if l0==f{g=f
goto f
}
ab= *_i32(a,uint32(l0))
if ab!=0{g=f
goto f
}
A= *_i32(a,uint32(l0)+48)
if A!=0{goto q
}
ad= *_i32(a,uint32(l0)+44)
g=ad
f:B=g
r:C=0
D=Fn17205(m,B,40,C,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(af)+284)=D
h=0
if l0==h{i=h
goto g
}
ag= *_i32(a,uint32(l0))
if ag!=0{i=h
goto g
}
E= *_i32(a,uint32(l0)+48)
if E!=0{goto s
}
ai= *_i32(a,uint32(l0)+44)
i=ai
g:F=i
t:G=0
aj=Fn17205(m,F,49,G,G)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if uint32(256-aj)<=uint32(D){goto d
}
j=0
if l0==j{k=j
goto h
}
al= *_i32(a,uint32(l0))
if al!=0{k=j
goto h
}
H= *_i32(a,uint32(l0)+48)
if H!=0{goto u
}
an= *_i32(a,uint32(l0)+44)
k=an
h:I=k
v:J=0
ao=Fn17205(m,I,49,J,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(aq)+284)=256-ao
l=0
if l0==l{n=l
goto i
}
ar= *_i32(a,uint32(l0))
if ar!=0{n=l
goto i
}
K= *_i32(a,uint32(l0)+48)
if K!=0{goto w
}
at= *_i32(a,uint32(l0)+44)
n=at
i:L=n
x:au= *_i32(a,uint32(l0)+940)
av= *_i32(a,uint32(au)+284)
aw=Fn17205(m,L,42,av,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d:N=1
p:return N
j:P= *_i32(a,uint32(p)+284)
w=P
goto m
k:R=Fn14761(m,r)
a=m.M
s=R
goto l
a:return 0
n:W=Fn14761(m,x)
a=m.M
y=W
goto o
q:ac=Fn14761(m,A)
a=m.M
B=ac
goto r
s:ah=Fn14761(m,E)
a=m.M
F=ah
goto t
u:am=Fn14761(m,H)
a=m.M
I=am
goto v
w:as=Fn14761(m,K)
a=m.M
L=as
goto x
}
func Fn16395(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,b,z,A,n,e,B,C,D,i,E,f,g,o,p,q int32
var r,s,F,G,t,H,j,k,l,h,I,J,K,c,L,N int32
var O,P,Q,R,S,u,v,d,T,U,V,W,w,X,Y,Z int32
var aa,ab,ac,x int32
_=R
y= *_i32(a,uint32(l1))
b=Fn19434(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto h
}
x=0
i:return x
a:return 0
h:if b==0{goto j
}
A= *_i32(a,uint32(b))
n=A
k:if n<=0{goto c
}
l:e=0
if b==e{i=e
goto d
}
B= *_i32(a,uint32(b))
if B<=e{i=e
goto d
}
C= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(C+0))
i=D
d:E= *_i32(a,uint32(i)+32)
if E!=772{goto c
}
f=0
if b==f{goto e
}
g= *_i32(a,uint32(b))
if g<=f{goto e
}
o= *_i32(a,uint32(b)+4)
if g-1!=f{goto m
}
r=g
s=f
n: *_i32(a,uint32(b))=s
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(F!=0)|base.B2i32(r<3)
e:if b==0{goto o
}
G= *_i32(a,uint32(b))
t=G
p:if 0<t{goto l
}
c:if l3==0{goto q
}
H= *_i32(a,uint32(l3))
j=H
r:if 0<j{goto s
}
t:d=Fn19434(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d==0{goto u
}
V= *_i32(a,uint32(l2))
Fn19439(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l2))=d
w=10583
X= *_i32(a,uint32(d)+16)
if X==w{goto f
}
Y= *_i32(a,uint32(d))
if Y<2{goto f
}
*_i32(a,uint32(d)+8)=0
f: *_i32(a,uint32(d)+16)=w
Z= *_i32(a,uint32(l2))
Fn19455(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1))
Fn19439(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1))=b
x=1
goto i
j:n= -1
goto k
m:p=(g+ -1)<<2
if p!=0{goto v
}
w:q= *_i32(a,uint32(b))
r=q
s=q-1
goto n
v:base.MemoryCopy(m,o+0,o+4,p)
goto w
o:t= -1
goto p
q:j= -1
goto r
s:k=j+1
x:l=k-2
h=0
if l3==h{c=h
goto b
}
if l<0{c=h
goto b
}
I= *_i32(a,uint32(l3))
if I<=l{c=h
goto b
}
J= *_i32(a,uint32(l3)+4)
K= *_i32(a,uint32(J+l<<2))
c=K
b:L= *_i32(a,uint32(l0)+1000)
N= *_i32(a,uint32(c)+24)
if L&N!=0{goto g
}
O= *_i32(a,uint32(l0)+1004)
P=int32(*_u8(a,uint32(c)+52))
Q= *_i32(a,uint32(P<<3)+uint32(_consts[110]))
if O&Q!=0{goto g
}
R=Fn19443(m,b,c,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g:u=1
v=k-u
if uint32(u)<uint32(v){k=v
goto x
}
goto t
u:Fn19439(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
}
func Fn16445(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,i,d,q,e,g,r,s,h,t,u,j,v,w,x int32
var k,y,z,A,l,B,C,D,E,F,f,G,H,n,I,o int32
var c int32
b=0
if l0!=0{goto d
}
d=b
e:if l1==0{c=b
goto b
}
if d==0{c=b
goto b
}
q= *_i32(a,uint32(l1))
if q!=0{goto f
}
e=l1
g:if e==0{c=b
goto b
}
g=0
if l1==g{h=g
goto c
}
r= *_i32(a,uint32(l1))
if r!=0{h=g
goto c
}
s= *_i32(a,uint32(l1)+1896)
h=s
c:t=Fn16566(m,l0,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=b
goto b
}
j= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l1)+12)
if j!=v{goto h
}
i:l= *_i32(a,uint32(e)+1784)
B= *_i32(a,uint32(l)+92)
*_i32(a,uint32(l)+92)=B+1
C= *_i32(a,uint32(d)+1784)
Fn16358(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(e)+1784)
*_i32(a,uint32(d)+1784)=E
F= *_i32(a,uint32(l0))
if F!=0{c=b
goto b
}
f= *_i32(a,uint32(l1)+1860)
if 33<=uint32(f){goto j
}
*_i32(a,uint32(l0)+1860)=f
if f!=0{goto k
}
l:c=1
b:return c
d:p= *_i32(a,uint32(l0))
if p!=0{goto m
}
i=l0
n:d=i
goto e
m:i=0
goto n
f:e=0
goto g
a:return 0
h:w= *_i32(a,uint32(j)+36)
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=k
y= *_i32(a,uint32(k)+28)
z=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{c=b
goto b
}
goto i
j:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133944,1057,8448199)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
Fn17930(m,20,273,n,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
k:o=1864
base.MemoryCopy(m,l0+o,l1+o,f)
goto l
}
func Fn16664(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,d,e,r,c,f,s,t,u,g,h,v,i,w int32
var x,y,z,j,A,B,C,D,k,l,E,F,G,H,I,J int32
var K int32
var b,n int64
_,_,_=y,C,G
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
d=1
e= *_i32(a,uint32(l0)+92)
r= *_i32(a,uint32(l0)+88)
if uint32(e)<uint32(r){goto d
}
i=d
e:b=0
*_i64(a,uint32(l0)+88)=b
*_i64(a,uint32(l0)+60)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+48)=b
w=0
*_u8(a,uint32(l0)+56)=uint8(w)
x= *_i32(a,uint32(l0)+28)
y=Fn17198(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
j= *_i32(a,uint32(l0)+12)
if j!=0{goto f
}
g:k=l0+12
l= *_i32(a,uint32(l0)+16)
if l!=0{goto h
}
i:n=0
*_i64(a,uint32(k)+8)=n
*_i64(a,uint32(k))=n
I= *_i32(a,uint32(l0)+68)
if I!=0{goto j
}
b:K=m.G0
m.G0=K+32
return i
c:base.Wasm_trap_unreachable()
for{}
d:c=e
f=d
k: *_i32(a,uint32(l0)+92)=c+1
s= *_i32(a,uint32(l0))
t=Fn16665(m,s,l0+96+c*40,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=t&f
h= *_i32(a,uint32(l0)+92)
v= *_i32(a,uint32(l0)+88)
if uint32(h)<uint32(v){c=h
f=g
goto k
}
i=g
goto e
a:return 0
f:A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(j)+4)
C=m.T0[B].(func(*base.Module,int32)int32)(m,A)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
h:E= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(l)+4)
G=m.T0[F].(func(*base.Module,int32)int32)(m,E)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto i
j:Fn16659(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn16681(m*base.Module,l0 int32,l1 int32)int32{q:=m.M
var a,d,e,f,g,h,i,j,l,b,n,c,o,p int64
var k int32
a= *(*int64)(unsafe.Add(q,uint32(l0)))
d=56
e=65280
f=40
g=16711680
h=24
i=4278190080
j=8
l=a<<(uint(d)%64)|a&e<<(uint(f)%64)|(a&g<<(uint(h)%64)|a&i<<(uint(j)%64))|(int64(uint64(a)>>(uint(j)%64))&i|int64(uint64(a)>>(uint(h)%64))&g|(int64(uint64(a)>>(uint(f)%64))&e|int64(uint64(a)>>(uint(d)%64))))
b= *(*int64)(unsafe.Add(q,uint32(l1)))
n=b<<(uint(d)%64)|b&e<<(uint(f)%64)|(b&g<<(uint(h)%64)|b&i<<(uint(j)%64))|(int64(uint64(b)>>(uint(j)%64))&i|int64(uint64(b)>>(uint(h)%64))&g|(int64(uint64(b)>>(uint(f)%64))&e|int64(uint64(b)>>(uint(d)%64))))
c=l-n
if base.B2i32(c<0)&base.B2i32(uint64(n)<uint64(l))!=0{k=128
goto a
}
if uint64(l)<uint64(n){goto b
}
c:if 128<c{k=128
goto a
}
o= -128
if c<=o{goto d
}
p=c
e:k=base.I32_wrap_i64(p)
a:return k
b:if 0<c{k= -128
goto a
}
goto c
d:p=o
goto e
}
func Fn16706(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,l,n,o,f,c,p,q,r,g,h,i,s,d,t int32
var u,j,v,w,x,k,y,z,A int32
b= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l0)+2492)
if e!=0{goto c
}
j=b
d:if 16385<=uint32(j){goto e
}
k=1
f:return k
b:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9125522,1024,8999211)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn16699(m,l0,30,107)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
c:if 17409<=uint32(b){goto g
}
f= *_i32(a,uint32(l1)+28)
if f==0{goto h
}
g=b
h=f
i=e
i:s= *_i32(a,uint32(l1)+20)
d=Fn17567(m,i,h,s,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d<0{goto b
}
*_i32(a,uint32(l1)+8)=d
u= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+20)=u
j=d
goto d
g:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9125522,1019,8999211)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn16699(m,l0,22,140)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
h:c=Fn18826(m,17728,9125522,995)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+28)=c
if c==0{goto b
}
q= *_i32(a,uint32(l0)+2492)
r= *_i32(a,uint32(l1)+8)
g=r
h=c
i=q
goto i
e:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9125522,1030,8999211)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn16699(m,l0,22,146)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
goto f
}
func Fn16707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,k,l,c,g,n,o,p,q,r,s,h,t,b,u,d int32
var e,v,w,x,y,z,A,f,i,B int32
var C int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
d:c= *_i32(a,uint32(l0)+2432)
g= *_i32(a,uint32(l0)+2428)
if uint32(g)<=uint32(c){goto e
}
b=l0+c*44
u= *_i32(a,uint32(b)+1020)
*_i32(a,uint32(l2))=u
d=1
*_i32(a,uint32(l0)+2432)=c+d
e=b+1020
*_i32(a,uint32(l1))=e
v= *_i32(a,uint32(b)+1024)
*_u8(a,uint32(l3))=uint8(v)
w= *_i32(a,uint32(b)+1036)
x= *_i32(a,uint32(b)+1028)
*_i32(a,uint32(l5))=x
y= *_i32(a,uint32(b)+1040)
*_i32(a,uint32(l4))=w+y
z= *_i32(a,uint32(l0)+8)
if z==0{f=d
goto b
}
A=int32(*_u16(a,uint32(e)+32))
*_u16(a,uint32(l6))=uint16(A)
C= *_i64(a,uint32(e)+34)
*_i64(a,uint32(l7))=C
f=d
b:i=f
f:B=m.G0
m.G0=B+32
return i
c:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(l0)+2436)
if g!=n{goto g
}
r= *_i32(a,uint32(l0)+2684)
s= *_i32(a,uint32(r)+20)
h=m.T0[s].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h==1{goto d
}
f=h
goto b
g:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9125522,1083,8999456)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn16699(m,l0,80,321)
a=m.M
q=m.ExcPending
if q==0{i= -2
goto f
}
a:return 0
}
func Fn16795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,k,t,h,u,v,w,x,i,j,l,y,z,n,A int32
var B,o,C,D,E,F,p,G,f,g,H,I,J,K,q,L int32
var N,O,P,Q,R,c,d,S,T,r,U,e int32
s=m.G0
b=s-16
m.G0=b
k=Fn16940(m,l0,b+4,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if k!=0{c=270
d=k
goto b
}
h=2
u= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(b))
w=Fn16796(m,l0,h,u,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{e=h
goto c
}
i=b+12
j=b+8
l= *_i32(a,uint32(l0)+2144)
if l!=0{goto f
}
z=int32(*_u8(a,uint32(l0)+2012))
if z&16!=0{goto g
}
*_i32(a,uint32(i))=24119631
*_i32(a,uint32(j))=1
e:C= *_i32(a,uint32(b)+8)
if C==0{e=h
goto c
}
if l2!=128{goto d
}
D= *_i32(a,uint32(l0)+60)
if D!=0{goto d
}
E= *_i32(a,uint32(l0)+2284)
if E==0{goto d
}
F= *_i32(a,uint32(l0)+2436)
if F!=0{goto d
}
p=Fn16749(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if uint32(p)<2{e=p
goto c
}
d:f=786691
g=289
H=Fn18870(m,l1,11,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{c=g
d=f
goto b
}
J=Fn18859(m,l1,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{c=g
d=f
goto b
}
q=1
L= *_i32(a,uint32(b)+12)
N= *_i32(a,uint32(b)+8)
O=Fn18873(m,l1,L,N,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{c=g
d=f
goto b
}
Q=Fn18860(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{e=q
goto c
}
c=g
d=f
b:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121362,c,8543253)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=0
Fn16899(m,l0,80,d,r,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=0
c:m.G0=b+16
return e
a:return 0
f: *_i32(a,uint32(i))=l
y= *_i32(a,uint32(l0)+2140)
*_i32(a,uint32(j))=y
goto e
g: *_i32(a,uint32(i))=24119628
n=3
A= *_i32(a,uint32(l0)+1784)
B=int32(*_u8(a,uint32(A)+18))
if B&n!=0{goto h
}
o=n
i: *_i32(a,uint32(j))=o
goto e
h:o=2
goto i
}
func Fn16852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,g,e,l,n,c,o,h,p,q,f,r,s,t,i int32
var u,v,w,x,j,y,d int32
k=m.G0
b=k-16
m.G0=b
g= *_i32(a,uint32(l1)+8)
if uint32(g)<2{goto c
}
e= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(e)))
n=int32(*_u8(a,uint32(e)+1))
c=l<<8|n
if g-2!=c{goto c
}
o= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=0
h=e+2
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(l1))=h+c
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=o
if c!=0{goto e
}
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123752,317,8576903)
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
if s==0{goto d
}
t= *_i32(a,uint32(l0)+952)
if t==0{goto d
}
d=1
goto b
a:return 0
d:i=0
u=Fn16628(m,l0,b+4,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,328,8576903)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn16899(m,l0,50,110,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=i
goto b
f:d=1
goto b
}
func Fn16885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,b,e,t,u,f,v,w,x,g,h,i,y,z,A,j int32
var B,C,D,c,k,E,F,l,G,H,I,n,o,p,J,K int32
var L,N,O,P,Q,R,q,S,T,U,V,W,X,d,Y,r int32
var Z int64
s=int32(*_u8(a,uint32(l0)+2281))
if s!=2{goto g
}
b= *_i32(a,uint32(l0)+1952)
if b&1==0{goto b
}
e= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(e)+116)
u=int32(*_u8(a,uint32(t)+40))
if u&8!=0{goto c
}
if b&8==0{goto c
}
f= *_i32(a,uint32(e))
if f<772{goto c
}
if f==65536{goto c
}
v= *_i32(a,uint32(l0)+2616)
if v!=3{goto b
}
c:if b&4!=0{goto j
}
k:x= *_i32(a,uint32(l0)+608)
g= *_i32(a,uint32(x)+20)
if g&80!=0{goto b
}
h=1
if base.B2i32(g&4==0)|int32(uint32(b&2)>>(uint(h)%32))!=0{i=h
goto l
}
b:i=0
l:if i==0{goto m
}
n:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9123752,2297,8915631)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn16899(m,l0,43,110,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
g:C=int32(*_u8(a,uint32(l0)+2280))
if C==0{goto o
}
c= *_i32(a,uint32(l0)+1952)
if c&1==0{goto d
}
k= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(k)+116)
F=int32(*_u8(a,uint32(E)+40))
if F&8!=0{goto e
}
if c&8==0{goto e
}
l= *_i32(a,uint32(k))
if l<772{goto e
}
if l==65536{goto e
}
G= *_i32(a,uint32(l0)+2616)
if G!=3{goto d
}
e:if c&4!=0{goto p
}
q:I= *_i32(a,uint32(l0)+608)
n= *_i32(a,uint32(I)+20)
if n&80!=0{goto d
}
o=1
if base.B2i32(n&4==0)|int32(uint32(c&2)>>(uint(o)%32))!=0{p=o
goto r
}
d:p=0
r:if p==0{goto s
}
h:K=int32(*_u8(a,uint32(l0)+2281))
if K!=1{goto i
}
L= *_i32(a,uint32(l0)+uint32(_consts[111]))
if L!=0{goto t
}
i:N=0
*_u16(a,uint32(l0)+2280)=uint16(N)
return 2
j:w= *_i32(a,uint32(l0)+2632)
if 0<w{goto b
}
goto k
m:y= *_i32(a,uint32(l0)+2616)
if y!=2{goto g
}
goto n
a:return 0
o:D=0
*_u8(a,uint32(l0)+2281)=uint8(D)
return 2
t:O=Fn18870(m,l1,19,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto f
}
Q=Fn18859(m,l1,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto f
}
q=1
Z=int64(*_u8(a,uint32(l0)+2280))
S=Fn18870(m,l1,Z,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto f
}
U=Fn18860(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{r=q
goto u
}
f:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9123752,2323,8915631)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=0
Fn16899(m,l0,80,786691,d,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=d
u:return r
p:H= *_i32(a,uint32(l0)+2632)
if 0<H{goto d
}
goto q
s:J= *_i32(a,uint32(l0)+2616)
if J!=2{goto i
}
goto h
goto h
}
func Fn16939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,j,k,l,e,f,g,n,o,d,p,q,r,h,i int32
var s,t,u int32
var v,w int64
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0)+2020)
if c==0{goto b
}
if b==c{goto b
}
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(j)+116)
l=int32(*_u8(a,uint32(k)+40))
if l&8==0{goto d
}
if b==256{goto e
}
e=b
f:if c==256{goto g
}
f=c
h:if!(e<=f){return 396
}
b:g=0
n=Fn16383(m,l0,9,g,b,g)
a=m.M
o=m.ExcPending
if o!=0{goto i
}
if n==0{goto j
}
d= *_i32(a,uint32(l0)+2024)
if d==0{goto a
}
if b==d{goto a
}
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+116)
r=int32(*_u8(a,uint32(q)+40))
if r&8==0{goto k
}
if b==256{goto l
}
h=b
m:if d==256{goto n
}
i=d
o:if i<h{goto a
}
return 166
d:if c<=b{goto b
}
return 396
e:e=65280
goto f
g:f=65280
goto h
i:return 0
j:return 396
a:v= *_i64(a,uint32(l1)+8)
w= *_i64(a,uint32(l0)+2008)
if v&w!=0{goto p
}
s=int32(*_u8(a,uint32(l1)+4))
if s&2==0{goto c
}
t= *_i32(a,uint32(l0)+1784)
u=int32(*_u8(a,uint32(t)+18))
if u&3==0{goto c
}
return 158
k:if b<d{goto a
}
return 166
l:h=65280
goto m
n:i=65280
goto o
p:return 258
c:return 0
}
func Fn16962(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,e,o,p,f,c,g,b,d,q,r,s,t,h,i int32
var u,v,w,x,j,k,y int32
if l1!=771{goto e
}
l=Fn16960(m,l0,772,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{*_i32(a,uint32(l2))=1
return
}
e:if 770<l1{goto a
}
e= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(e)+116)
p= *_i32(a,uint32(o)+40)
if p&8!=0{goto a
}
f= *_i32(a,uint32(e))
if f==65536{goto f
}
if f!=131071{goto g
}
c=24124560
h:g= *_i32(a,uint32(c))
if g==0{goto a
}
b=g
d=c
i:if b!=771{goto j
}
t= *_i32(a,uint32(l0)+60)
if t!=0{goto k
}
h=4
l:i= *_i32(a,uint32(d+h))
if i==0{goto c
}
u=m.T0[i].(func(*base.Module)int32)(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=Fn16939(m,l0,u)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto d
}
c:j=d+12
k= *_i32(a,uint32(j))
if k!=0{b=k
d=j
goto i
}
a: *_i32(a,uint32(l2))=0
return
b:return
d: *_i32(a,uint32(l2))=2
return
g:y= *_i32(a,uint32(l0)+36)
if y!=771{goto a
}
goto d
f:c=24124496
goto h
j:q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(q)+116)
s=int32(*_u8(a,uint32(r)+40))
if s&8==0{goto m
}
if b==256{goto a
}
if 771<=b{goto a
}
goto c
m:if 771<b{goto c
}
goto a
k:h=8
goto l
}
func Fn17396(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,K,s,t,h,u,i,j,v,k,l,w,n,o,x,y int32
var b,L,N,c,z,O,d,A,B,C,D,E,F,e,G,H int32
var f,P,Q,I,p,q,J,g int32
r= -1
if l1==0{g=r
goto a
}
K= *_i32(a,uint32(l0)+4)
if K==0{goto c
}
s=0
t=16
h=int32(uint32(l1)>>(uint(t)%32))
if h!=0{goto d
}
u=s
e:if h!=0{goto f
}
i=l1
g:j=int32(uint32(i)>>8)
if j!=0{goto h
}
v=0
i:if j!=0{goto j
}
k=i
k:l=int32(uint32(k)>>4)
if l!=0{goto l
}
w=0
m:if l!=0{goto n
}
n=k
o:o=int32(uint32(n)>>2)
if o!=0{goto p
}
x=0
q:if o!=0{goto r
}
y=n
s:b=32-(base.B2i32(l1!=s)|u|v|w|x+base.B2i32(1<uint32(y)))
L=Fn17387(m,l0,l0,b)
a=m.M
N=m.ExcPending
if N!=0{goto t
}
if L==0{g=r
goto a
}
c= *_i32(a,uint32(l0)+4)
if c<=0{goto u
}
z=l1<<(uint(b)%32)
O= *_i32(a,uint32(l0))
d=c<<2-4
A=0
B=O
C=c+1
v:D= *_i32(a,uint32(d+B))
E=Fn17291(m,A,D,z)
a=m.M
F= *_i32(a,uint32(l0))
*_i32(a,uint32(F+d))=E
e=D-E*z
G=1
H=C-G
if uint32(G)<uint32(H){d=d-4
A=e
B=F
C=H
goto v
}
f= *_i32(a,uint32(l0)+4)
if f<=0{p=e
q=f
goto b
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P+f<<2-4))
if Q!=0{goto w
}
I=f-1
*_i32(a,uint32(l0)+4)=I
p=e
q=I
b:J=int32(uint32(p)>>(uint(b)%32))
if q!=0{g=J
goto a
}
*_i32(a,uint32(l0)+12)=0
g=J
a:return g
c:return 0
d:u=t
goto e
f:i=h
goto g
h:v=8
goto i
j:k=j
goto k
l:w=4
goto m
n:n=l
goto o
p:x=2
goto q
r:y=o
goto s
t:return 0
u:p=0
q=c
goto b
w:return int32(uint32(e)>>(uint(b)%32))
}
func Fn17497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,c,e,n,o,h,f,p,q,i,d,j,g,k,r,s int32
var t,u,v,w,x,y,b int32
l=m.G0
c=l-16
m.G0=c
if 21<=l1{goto e
}
f=l1
f:p=Fn17210(m,l0,24146928,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=f{goto g
}
i= *_i32(a,uint32(l4))
d=0
j=base.B2i32(i&64==d)&base.B2i32(l2!=d)
g=base.B2i32(i&256==d)&base.B2i32(l3!=d)
if g!=0{goto d
}
if j!=0{goto d
}
b=1
b:m.G0=c+16
return b
e:e=l1
h:n=Fn17210(m,l0,24146928,20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=20{goto i
}
h=e-20
if 40<e{e=h
goto h
}
f=h
goto f
a:return 0
i:b=0
goto b
g:b=0
goto b
d:if j!=0{goto j
}
if g==0{goto c
}
v=Fn17213(m,l0,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if!(0<v){b=0
goto b
}
c:x=Fn17210(m,l0,9614983,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=base.B2i32(x==2)
goto b
j:k=0
r=Fn17213(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<=0{b=k
goto b
}
if g==0{goto c
}
*_i32(a,uint32(c))=l3
t=Fn17237(m,l0,9522060,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if 0<t{goto c
}
b=k
goto b
}
func Fn17534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,k,t,u,v,l,i,n,w,f,g,x,b,j,h int32
var y,z,A,c,B,C,D,E,F,G,H,o,p,q,d,I int32
var J,r,K int32
e=0
if l1==e{d=e
goto b
}
*_i32(a,uint32(l1))=0
s= *_i32(a,uint32(l0))
k=Fn19065(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
switch k-22{case 0:goto f
case 1:goto g
default:}
if k!=1059{goto h
}
g:v= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(v)+4)
if l==0{d=e
goto b
}
i=l
i:n= *_i32(a,uint32(i))
if n==0{goto j
}
w= *_i32(a,uint32(n))
f=w
k:g=Fn19436(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g!=0{goto l
}
m: *_i32(a,uint32(l1))=g
if g==0{d=e
goto b
}
if f<=0{d=1
goto b
}
b=0
n:j= *_i32(a,uint32(i))
h=0
if j==h{c=h
goto c
}
if b<0{c=h
goto c
}
y= *_i32(a,uint32(j))
if y<=b{c=h
goto c
}
z= *_i32(a,uint32(j)+4)
A= *_i32(a,uint32(z+b<<2))
c=A
c:B= *_i32(a,uint32(c))
if B!=0{goto d
}
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(c)+4)
E=Fn19824(m,C,D,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto d
}
G= *_i32(a,uint32(l1))
Fn19522(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
*_i32(a,uint32(l1))=o
return o
h:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133598,507,8598288)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=0
Fn17930(m,46,152,r,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
b:return d
f:u= *_i32(a,uint32(l0)+4)
i=u+12
goto i
a:return 0
j:f= -1
goto k
l: *_i32(a,uint32(g)+20)=11084
goto m
e:d=p
goto b
d:p=1
q=b+p
if f!=q{b=q
goto n
}
goto e
goto e
}
func Fn17627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,o,b,p,q,g,r,h,s,i,t,c,j,u,v,w int32
var x,k,l,n,y,d,e,z,A,B,C int32
f=0
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=f
p= *_i32(a,uint32(l0)+48)
q= *_i32(a,uint32(l0)+52)
g=Fn18003(m,p,9380767,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{goto d
}
h= *_i32(a,uint32(l2))
if h!=0{goto e
}
f:i=Fn18826(m,32,9119228,229)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i!=0{c=i
goto c
}
d=0
e=f
b:Fn17981(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,d,9119228,252)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
Fn18829(m,B,9119228,253)
a=m.M
C=m.ExcPending
if C==0{m.G0=b+16
return e
}
a:return 0
d:d=0
e=f
goto b
c:j=Fn19997(m,l1,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j<=0{goto g
}
v= *_i32(a,uint32(b)+12)
w=Fn18001(m,v,j,c,b+8,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto h
}
k=1
l=0
n= *_i32(a,uint32(l2))
if c==n{d=l
e=k
goto b
}
Fn18829(m,n,9119228,243)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l3))=32
*_i32(a,uint32(l2))=c
d=l
e=k
goto b
e:s= *_i32(a,uint32(l3))
if 31<uint32(s){c=h
goto c
}
goto f
g:d=c
e=f
goto b
h:d=c
e=f
goto b
}
func Fn17650(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bx,by,ai,bz,bA,bB,bC,bD,aj,bE,z,A,B,bF,ak,bG int32
var C,k,al,am,an,D,ao,ap,E,F,aq,ar,G,H,as,I int32
var J,at,K,L,au,av,aw,ax,ay,az,aA,aB,bH,N,aC,aD int32
var O,aE,P,Q,aF,R,S,aG,T,U,aH,aI,d,aJ,bI,aK int32
var V,bJ,bK,aL,bL,bM,aM,bN,l,bO,aN,bP,aO,bQ,aP,W int32
var bR,b,aQ,aR,n,o,bS,bT,f,g,c,X,aS,Y,aT,h int32
var i,aU,aV,Z,aW,aX,aa,aY,aZ,a0,a1,a2,p,bU,a3,ab int32
var a4,ac,a5,ad,a6,a7,a8,a9,ba,q,bb,bV,r,bc,bd,ae int32
var af,s,be,bf,bW,t,bg,bh,bX,u,bi,bj,bk,bl,j,bm int32
var bY,v,bn,ag,ah,w,bo,bp,bZ,x,bq,br,b0,y,bs,bt int32
var bu,e,bv,bw int32
if l0==0{goto f
}
bA= *_i32(a,uint32(l1)+12)
if bA==0{goto g
}
h:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9132514,253,8689740)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aj=0
Fn17930(m,3,115,aj,aj)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9132514,248,8689740)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ai=0
Fn17930(m,3,786690,ai,ai)
a=m.M
bz=m.ExcPending
if bz==0{return 0
}
a:return 0
i:z=0
A= *_i32(a,uint32(l1)+4)
B=A-1
bF=int32(*_u8(a,uint32(l1)+16))
if bF&4!=0{goto j
}
if A==0{goto k
}
bH= *_i32(a,uint32(l1))
N= *_i32(a,uint32(bH+B<<2))
aC=0
aD=16
O=int32(uint32(N)>>(uint(aD)%32))
if O!=0{goto l
}
aE=aC
m:if O!=0{goto n
}
P=N
o:Q=int32(uint32(P)>>8)
if Q!=0{goto p
}
aF=0
q:if Q!=0{goto r
}
R=P
s:S=int32(uint32(R)>>4)
if S!=0{goto t
}
aG=0
u:if S!=0{goto v
}
T=R
w:U=int32(uint32(T)>>2)
if U!=0{goto x
}
aH=0
y:if U!=0{goto z
}
aI=T
A:d=B<<5|base.B2i32(N!=aC)|aE|aF|aG|aH+base.B2i32(1<uint32(aI))
d:if d==1{goto B
}
bI= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bI|4
aK= -100
C:V=0
bJ=Fn17647(m,2,l0,d+1,V,V,l2)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{bw=V
goto D
}
aL=aK+1
if aL==0{goto E
}
if d<0{goto c
}
l=int32(uint32(d)>>5)
bO= *_i32(a,uint32(l0)+4)
if bO<=l{goto c
}
aN=d&31
if aN==0{goto F
}
*_i32(a,uint32(l0)+4)=l+1
bP= *_i32(a,uint32(l0))
aO=bP+l<<2
bQ= *_i32(a,uint32(aO))
aP= -1
*_i32(a,uint32(aO))=bQ&int32(int64(aP<<(uint(aN)%32))^int64(aP))
c:W=0
bR=m.G0
b=bR-16
if l1!=0{goto G
}
aQ=W
H:if aQ==0{goto I
}
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l0))
bS=int32(*_u8(a,uint32(l0)+16))
if bS&4==0{goto J
}
K:f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+4)
if f<g{goto L
}
c=g
M:if c<=0{q=W
goto N
}
X=o
aS=W
Y=n
aT=c
O:h= *_i32(a,uint32(X))
i= *_i32(a,uint32(Y))
aU=h^i
aV=31
Z=(h-i^i|aU^h)>>(uint(aV)%32)
*_i32(a,uint32(b)+12)=Z
aW= -1
aX=Z^aW
*_i32(a,uint32(b)+12)=aX
aa=(i^(h^(i-h)|aU))>>(uint(aV)%32)
*_i32(a,uint32(b)+12)=aa
aY=aa^aW
*_i32(a,uint32(b)+12)=aY
aZ=1
a0=aY&(Z|aS&aX)|aa&aZ
a1=4
a2=aT-aZ
if a2!=0{X=X+a1
aS=a0
Y=Y+a1
aT=a2
goto O
}
q=a0
N:if f<=g{j=q
goto e
}
bb=f-c
if bb&1!=0{goto P
}
ae=q
af=c
Q:if bb==1{j=ae
goto e
}
s=o+af<<2
be=f-af
bf=ae
R:bW= *_i32(a,uint32(s))
if bW!=0{goto S
}
t= -1
T: *_i32(a,uint32(b)+12)=t
bg= -1
bh=t^bg
*_i32(a,uint32(b)+12)=bh
bX= *_i32(a,uint32(s+4))
if bX!=0{goto U
}
u=bg
V: *_i32(a,uint32(b)+12)=u
bi=u^ -1
*_i32(a,uint32(b)+12)=bi
bj=1
bk=bi&bj|u&(bh&bj|bf&t)
bl=be-2
if bl!=0{s=s+8
be=bl
bf=bk
goto R
}
j=bk
e:if g<=f{e=j
goto b
}
bm=g-c
if bm&1!=0{goto W
}
ag=j
ah=c
X:if bm==1{e=ag
goto b
}
w=n+ah<<2
bo=g-ah
bp=ag
Y:bZ= *_i32(a,uint32(w))
if bZ!=0{goto Z
}
x= -1
aa: *_i32(a,uint32(b)+12)=x
bq= -1
br=x^bq
*_i32(a,uint32(b)+12)=br
b0= *_i32(a,uint32(w+4))
if b0!=0{goto ab
}
y=bq
ac: *_i32(a,uint32(b)+12)=y
bs=y^ -1
*_i32(a,uint32(b)+12)=bs
bt=bs|y&(br|bp&x)
bu=bo-2
if bu!=0{w=w+8
bo=bu
bp=bt
goto Y
}
e=bt
b:bv=e
ad:if 0<=bv{aK=aL
goto C
}
bw=1
D:return bw
g:bB= *_i32(a,uint32(l1)+4)
if base.B2i32(bB==0)==0{goto i
}
goto h
j:ak= *_i32(a,uint32(l1)+8)
if 0<ak{goto ae
}
aA=z
af:if A!=0{goto ag
}
aB=0
ah:d=aB
goto d
ae:bG= *_i32(a,uint32(l1))
C=bG
k=B
al=z
am=ak
an=z
ai:if k!=0{goto aj
}
D= -1
ak:ao=0
ap=16
E= *_i32(a,uint32(C))
F=int32(uint32(E)>>(uint(ap)%32))
if F!=0{goto al
}
aq=ao
am:ar=0
if F!=0{goto an
}
G=E
ao:H=int32(uint32(G)>>8)
if H!=0{goto ap
}
as=ar
aq:if H!=0{goto ar
}
I=G
as:J=int32(uint32(I)>>4)
if J!=0{goto at
}
at=0
au:if J!=0{goto av
}
K=I
aw:L=int32(uint32(K)>>2)
if L!=0{goto ax
}
au=0
ay:if L!=0{goto az
}
av=K
aA:if k!=0{goto aB
}
aw=aq|base.B2i32(E!=ar)|as|at|au+base.B2i32(1<uint32(av))
aC:ax=(D^-1)&32+al+aw
ay=1
az=am-ay
if az!=0{C=C+4
k=k-ay
al=ax
am=az
an=D
goto ai
}
aA=ax
goto af
aj:D=an
goto ak
al:aq=ap
goto am
an:G=F
goto ao
ap:as=8
goto aq
ar:I=H
goto as
at:at=4
goto au
av:K=J
goto aw
ax:au=2
goto ay
az:av=L
goto aA
aB:aw=ao
goto aC
ag:aB=aA
goto ah
k:d=0
goto d
l:aE=aD
goto m
n:P=O
goto o
p:aF=8
goto q
r:R=Q
goto s
t:aG=4
goto u
v:T=S
goto w
x:aH=2
goto y
z:aI=U
goto A
B:aJ=0
*_i32(a,uint32(l0)+4)=aJ
*_i32(a,uint32(l0)+12)=aJ
return 1
E:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9132514,271,8689740)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aM=0
Fn17930(m,3,113,aM,aM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
return 0
F: *_i32(a,uint32(l0)+4)=l
goto c
G:aQ=l0
goto H
I:aR=0
bv=base.B2i32(l1==aR)-base.B2i32(l0==aR)
goto ad
aD:p= *_i32(a,uint32(l0)+4)
bU= *_i32(a,uint32(l1)+4)
a3=p-bU
if a3!=0{e=a3
goto b
}
ab=0
if p<=ab{e=ab
goto b
}
a4=p<<2-4
ac=a4+n
a5=p+1
ad=o+a4
aE:a6= *_i32(a,uint32(ad))
a7= *_i32(a,uint32(ac))
if a6==a7{goto aF
}
if uint32(a7)<uint32(a6){goto aG
}
ba= -1
aH:e=ba
goto b
J:bT=int32(*_u8(a,uint32(l1)+16))
if bT&4==0{goto aD
}
goto K
L:c=f
goto M
aF:a8=4
a9=a5-1
if 2<=a9{ac=ac-a8
a5=a9
ad=ad-a8
goto aE
}
e=ab
goto b
aG:ba=1
goto aH
P:bV= *_i32(a,uint32(o+c<<2))
if bV!=0{goto aI
}
r= -1
aJ: *_i32(a,uint32(b)+12)=r
bc=r^ -1
*_i32(a,uint32(b)+12)=bc
bd=1
ae=bc&bd|r&q
af=c+bd
goto Q
aI:r=0
goto aJ
S:t=0
goto T
U:u=0
goto V
W:bY= *_i32(a,uint32(n+c<<2))
if bY!=0{goto aK
}
v= -1
aL: *_i32(a,uint32(b)+12)=v
bn=v^ -1
*_i32(a,uint32(b)+12)=bn
ag=bn|v&j
ah=c+1
goto X
aK:v=0
goto aL
Z:x=0
goto aa
ab:y=0
goto ac
}
func Fn17679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a0,a1,ab,a2,ac,a3,a4,g,h,ad,ae,E,q,a5,i,af int32
var ag,ah,a6,a7,F,G,ai,aj,ak,al,am,r,s,j,k,an int32
var ao,H,t,a8,l,ap,aq,ar,a9,ba,I,J,as,at,au,av int32
var aw,u,v,K,bb,b,ax,bc,L,d,bd,e,be,f,bf,c int32
var bg,bh,bi,bj,bk,ay,az,N,w,bl,n,aA,aB,aC,bm,bn int32
var O,P,aD,aE,aF,aG,aH,x,y,aI,aJ,Q,z,bo,o,aK int32
var aL,aM,bp,bq,R,S,aN,aO,aP,aQ,aR,A,B,p,aS,br int32
var aT,T,bs,C,aU,D,U,V,aV,aW,bt,bu,W,X,Y,aX int32
var bv,bw,Z,bx,by,aY,aZ,bz,aa int32
a0=Fn17777(m,l0,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ab=Fn17777(m,l0,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a0!=0{goto u
}
ac=1
if ab!=0{aa=ac
goto g
}
a3= *_i32(a,uint32(l1)+20)
if a3==0{goto l
}
a4= *_i32(a,uint32(l2)+20)
if a4==0{goto l
}
g= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l2)+8)
if h!=0{goto v
}
ad=0
w:if ad==0{goto x
}
E= *_i32(a,uint32(g)+12)
if E!=0{goto y
}
q=1
z:a5= *_i32(a,uint32(h)+12)
if E!=a5{r=q
goto b
}
i= *_i32(a,uint32(g)+4)
af= *_i32(a,uint32(h)+4)
if af<i{r=q
goto b
}
if E!=0{goto A
}
ag= -1
B:if i<af{goto m
}
if i<=0{goto C
}
ah=i<<2-4
a6= *_i32(a,uint32(g))
a7= *_i32(a,uint32(h))
F=ah+a6
G=a7+ah
ai=i+1
D:aj= *_i32(a,uint32(F))
ak= *_i32(a,uint32(G))
if uint32(ak)<uint32(aj){r=q
goto b
}
if uint32(aj)<uint32(ak){goto m
}
al=4
am=ai-1
if 2<=am{F=F-al
G=G-al
ai=am
goto D
}
s=0
h:if s!=0{aa=ac
goto g
}
j= *_i32(a,uint32(l1)+12)
k= *_i32(a,uint32(l2)+12)
if k!=0{goto E
}
an=0
F:if an==0{goto G
}
H= *_i32(a,uint32(j)+12)
if H!=0{goto H
}
t=1
I:a8= *_i32(a,uint32(k)+12)
if H!=a8{u=t
goto c
}
l= *_i32(a,uint32(j)+4)
ap= *_i32(a,uint32(k)+4)
if ap<l{u=t
goto c
}
if H!=0{goto J
}
aq= -1
K:if l<ap{goto n
}
if l<=0{goto L
}
ar=l<<2-4
a9= *_i32(a,uint32(j))
ba= *_i32(a,uint32(k))
I=ar+a9
J=ba+ar
as=l+1
M:at= *_i32(a,uint32(I))
au= *_i32(a,uint32(J))
if uint32(au)<uint32(at){u=t
goto c
}
if uint32(at)<uint32(au){goto n
}
av=4
aw=as-1
if 2<=aw{I=I-av
J=J-av
as=aw
goto M
}
v=0
i:return base.B2i32(v!=0)
a:return 0
u:return base.B2i32(ab==0)
g:return aa
l:if l3!=0{b=l3
ax=0
goto o
}
K=Fn17282(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if K!=0{b=K
ax=K
goto o
}
return-1
v:ad=g
goto w
x:if g!=0{goto N
}
ae=base.B2i32(h!=0)
O:s=ae
goto h
N:ae= -1
goto O
y:q= -1
goto z
b:s=r
goto h
A:ag=1
goto B
m:r=ag
goto b
C:s=0
goto h
E:an=j
goto F
G:if j!=0{goto P
}
ao=base.B2i32(k!=0)
Q:v=ao
goto i
P:ao= -1
goto Q
H:t= -1
goto I
c:v=u
goto i
J:aq=1
goto K
n:u=aq
goto c
L:v=0
goto i
o:Fn17286(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
L= -1
d=Fn17288(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
e=Fn17288(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
f=Fn17288(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=Fn17288(m,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if c==0{p=L
goto d
}
bh=Fn17776(m,l0,l1,d,e,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{p=L
goto d
}
bj=Fn17776(m,l0,l2,f,c,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{p=L
goto d
}
if f!=0{goto R
}
ay=0
S:if ay==0{goto T
}
N= *_i32(a,uint32(d)+12)
if N!=0{goto U
}
w=1
V:bl= *_i32(a,uint32(f)+12)
if N!=bl{x=w
goto e
}
n= *_i32(a,uint32(d)+4)
aA= *_i32(a,uint32(f)+4)
if aA<n{x=w
goto e
}
if N!=0{goto W
}
aB= -1
X:if n<aA{goto p
}
if n<=0{goto Y
}
aC=n<<2-4
bm= *_i32(a,uint32(d))
bn= *_i32(a,uint32(f))
O=aC+bm
P=bn+aC
aD=n+1
Z:aE= *_i32(a,uint32(O))
aF= *_i32(a,uint32(P))
if uint32(aF)<uint32(aE){x=w
goto e
}
if uint32(aE)<uint32(aF){goto p
}
aG=4
aH=aD-1
if 2<=aH{O=O-aG
P=P-aG
aD=aH
goto Z
}
y=0
j:if y!=0{p=1
goto d
}
if c!=0{goto aa
}
aI=0
ab:if aI==0{goto ac
}
Q= *_i32(a,uint32(e)+12)
if Q!=0{goto ad
}
z=1
ae:bo= *_i32(a,uint32(c)+12)
if Q!=bo{A=z
goto f
}
o= *_i32(a,uint32(e)+4)
aK= *_i32(a,uint32(c)+4)
if aK<o{A=z
goto f
}
if Q!=0{goto af
}
aL= -1
ag:if o<aK{goto q
}
if o<=0{goto ah
}
aM=o<<2-4
bp= *_i32(a,uint32(e))
bq= *_i32(a,uint32(c))
R=aM+bp
S=bq+aM
aN=o+1
ai:aO= *_i32(a,uint32(R))
aP= *_i32(a,uint32(S))
if uint32(aP)<uint32(aO){A=z
goto f
}
if uint32(aO)<uint32(aP){goto q
}
aQ=4
aR=aN-1
if 2<=aR{R=R-aQ
S=S-aQ
aN=aR
goto ai
}
B=0
k:p=base.B2i32(B!=0)
d:if b!=0{goto aj
}
r:Fn17285(m,ax)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aa=p
goto g
R:ay=d
goto S
T:if d!=0{goto ak
}
az=base.B2i32(f!=0)
al:y=az
goto j
ak:az= -1
goto al
U:w= -1
goto V
e:y=x
goto j
W:aB=1
goto X
p:x=aB
goto e
Y:y=0
goto j
aa:aI=e
goto ab
ac:if e!=0{goto am
}
aJ=base.B2i32(c!=0)
an:B=aJ
goto k
am:aJ= -1
goto an
ad:z= -1
goto ae
f:B=A
goto k
af:aL=1
goto ag
q:A=aL
goto f
ah:B=0
goto k
aj:aS= *_i32(a,uint32(b)+36)
if aS!=0{goto ao
}
br= *_i32(a,uint32(b)+24)
aT=br-1
*_i32(a,uint32(b)+24)=aT
T= *_i32(a,uint32(b)+32)
bs= *_i32(a,uint32(b)+20)
C= *_i32(a,uint32(bs+aT<<2))
if uint32(T)<=uint32(C){goto s
}
aU= *_i32(a,uint32(b)+12)
D=T-C
*_i32(a,uint32(b)+12)=aU-D
U=1
V=(aU-U)&15
if D&U==0{W=D
X=V
goto t
}
aV=1
aW=D-aV
if V!=0{W=aW
X=V-aV
goto t
}
bt= *_i32(a,uint32(b)+4)
bu= *_i32(a,uint32(bt)+320)
*_i32(a,uint32(b)+4)=bu
W=aW
X=15
t:if T==C+U{goto s
}
Y=X
aX=W
ap:if Y==0{goto aq
}
Z=Y-1
ar:if Z!=0{goto as
}
bx= *_i32(a,uint32(b)+4)
by= *_i32(a,uint32(bx)+320)
*_i32(a,uint32(b)+4)=by
aY=15
at:aZ=aX-2
if aZ!=0{Y=aY
aX=aZ
goto ap
}
s: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=C
goto r
ao: *_i32(a,uint32(b)+36)=aS-1
goto r
aq:bv= *_i32(a,uint32(b)+4)
bw= *_i32(a,uint32(bv)+320)
*_i32(a,uint32(b)+4)=bw
Z=15
goto ar
as:aY=Z-1
goto at
}
func Fn17702(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,f,l,e,c,n,o,p,g,q,r,s,t,u int32
var b,v,w,x,y,z,d,A,h,B,C int32
if l1!=0{goto c
}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9135555,1105,8553163)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn17930(m,16,786690,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
e:if l0!=0{goto f
}
g:c=Fn17725(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto h
}
r=Fn17698(m,c+8,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{b=c
goto b
}
if l0==0{h=c
goto i
}
d=c
j:A= *_i32(a,uint32(l0))
if A==d{goto k
}
h=d
i:Fn17726(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
c:i= *_i32(a,uint32(l1))
if i!=0{goto e
}
goto d
a:return 0
k:C= *_i32(a,uint32(d)+52)
*_i32(a,uint32(d)+52)=C+1
return 0
b:v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(v)+16)
if w==1172{goto l
}
m:z= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=z+1
if l0!=0{goto n
}
o:return b
p:t=Fn17698(m,e+8,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=e
goto j
}
b=e
goto b
f:e= *_i32(a,uint32(l0))
if e!=0{goto p
}
goto g
h:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9135555,1111,8553163)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,16,524304,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
l:x= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=x|4
y= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=y+1
goto m
n: *_i32(a,uint32(l0))=b
goto o
}
func Fn17958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,s,t,g,u,e,h,b,i,j,k,c,v,l,w int32
var x,y,z,A,n,B,C,o,p,q,D,E,r,F int32
f= *_i32(a,uint32(l3))
d= *_i32(a,uint32(l4))
if uint32(f)<uint32(d){goto b
}
e=f-d
if e!=0{goto c
}
h=1
d:if h!=0{goto e
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9135073,129,8669581)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r=0
Fn17930(m,32,786691,r,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return-1
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9135073,123,8669581)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,32,786691,g,g)
a=m.M
u=m.ExcPending
if u==0{return-1
}
a:return 0
c:h=l2
goto d
e:if e!=0{goto f
}
g:q=0
*_i32(a,uint32(l4))=q
*_i32(a,uint32(l3))=q
return 1
f:b=e
i=d
h:j=2147483647
if uint32(j)<=uint32(b){goto i
}
k=b
j:c=Fn17210(m,l1,l2+i,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c<=0{goto k
}
if uint32(b)<uint32(c){goto l
}
C= *_i32(a,uint32(l4))
o=C+c
*_i32(a,uint32(l4))=o
p=b-c
if p!=0{b=p
i=o
goto h
}
goto g
i:k=j
goto j
k:l= *_i32(a,uint32(l0)+44)
w= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l0)+32)=w
x= *_i32(a,uint32(l0)+28)
y= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l0)+28)=x|y&15
return c
l:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9135073,143,8669581)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=0
Fn17930(m,32,786691,n,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return-1
}
func Fn18013(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,l,n,f,o,p,q,c,e,r,g,s,t,u int32
var h,v,w,d int32
var i,x,y int64
j=m.G0
b=j-80
m.G0=b
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9127468,26,8572996)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,6,147,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= -2
b:m.G0=b+80
return d
e:p= *_i32(a,uint32(l0)+16)
if p==0{goto f
}
g:c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8775012
e=b+12
*_i32(a,uint32(e)+16)=0
i=0
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
r= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=r
x= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=x
y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=y
g=Fn18632(m,l0,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
switch g+2{case 0:goto h
default:d=g
goto b
case 3:goto i
}
c:k=int32(*_u8(a,uint32(l0)+1))
if k&8!=0{goto e
}
goto d
a:return 0
f:q= *_i32(a,uint32(l0)+60)
if q!=408{d= -1
goto b
}
goto g
i:Fn18829(m,l1,9127468,234)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=1
goto b
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127468,231,8774952)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,6,147,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= -2
goto b
}
func Fn18263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,p,q,r,e,i,j,k,l,n,c,s,t,u,v,w int32
var x,y,z,A,g,B,C,o,h,D,E,F,G,d,H,f int32
var I int32
b=0
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
e= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(e)+8)
j= *_i32(a,uint32(e)+16)
k= *_i32(a,uint32(e)+12)
l= *_i32(a,uint32(e)+64)
n= *_i32(a,uint32(e)+68)
if i==0{f=b
goto c
}
if k==0{f=b
goto c
}
if j==0{f=b
goto c
}
c=Fn18877(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{f=b
goto c
}
t=Fn18882(m,c,8696614,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=b
goto b
}
v=Fn18882(m,c,8686703,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{d=b
goto b
}
x=Fn18882(m,c,8863197,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{d=b
goto b
}
if l!=0{goto e
}
g=4
f:if n!=0{goto g
}
o=g
h:h=Fn18887(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h==0{d=b
goto b
}
E=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l1,o,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn18935(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=E
b:Fn18878(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=d
c:I=m.G0
m.G0=I+32
return f
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:z=Fn18882(m,c,9137268,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=b
goto b
}
g=6
goto f
g:B=Fn18882(m,c,8438167,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{d=b
goto b
}
o=g|1
goto h
}
func Fn18310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,c,G,aH,T,aI,aJ,aK,aL,aM,aN,aO,aP,H,d,U int32
var V,W,X,Y,Z,aa,ab,ac,I,J,e,f,j,ad,aQ,ae int32
var aR,k,aS,K,aT,af,C,L,aU,l,ag,aV,N,aW,aX,n int32
var aY,aZ,ah,a0,o,ai,a1,aj,a2,a3,p,a4,a5,a6,q,a7 int32
var a8,ak,a9,r,ba,bb,bc,s,bd,al,be,bf,D,bg,bh,bi int32
var bj,b,g,am,an,ao,ap,aq,ar,as,at,au,O,P,h,i int32
var t,av,bk,aw,bl,u,bm,Q,bn,ax,E,R,bo,v,ay,bp int32
var S,bq,br,w,bs,bt,az,bu,x,aA,bv,aB,bw,bx,y,by int32
var bz,bA,z,bB,bC,aC,bD,A,bE,bF,bG,B,bH,aD,bI,bJ int32
var F,bK,bL,bM,bN,bO,bP,bQ,aE,bR,aF int32
aG=m.G0
c=aG-400
m.G0=c
G=Fn18003(m,l0,9409721,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if G==0{goto b
}
T=0
aI=Fn18001(m,l2,32,c+160,T,G)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17981(m,G)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aI!=0{goto c
}
aE=T
d:Fn18832(m,c+160,64)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aF=aE
e:m.G0=c+400
return aF
a:return 0
b:aF=0
goto e
c:aL=int32(*_u8(a,uint32(c)+160))
aM=aL&248
*_u8(a,uint32(c)+160)=uint8(aM)
aN=int32(*_u8(a,uint32(c)+191))
aO=aN&63|64
*_u8(a,uint32(c)+191)=uint8(aO)
Fn18297(m,c,c+160)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
H=c+320
Fn18304(m,H,c+80)
a=m.M
Fn18302(m,c+272,c,H)
a=m.M
d=c+224
Fn18302(m,d,c+40,H)
a=m.M
U= *_i32(a,uint32(d)+32)
V= *_i32(a,uint32(d)+28)
W= *_i32(a,uint32(d)+24)
X= *_i32(a,uint32(d)+20)
Y= *_i32(a,uint32(d)+16)
Z= *_i32(a,uint32(d)+12)
aa= *_i32(a,uint32(d)+8)
ab= *_i32(a,uint32(d)+4)
ac= *_i32(a,uint32(d))
I= *_i32(a,uint32(d)+36)
J=19
e=25
f=26
j=((U+(V+(W+(X+(Y+(Z+(aa+(ab+(ac+(I*J+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+I)>>(uint(e)%32)*J+ac
*_u8(a,uint32(l1))=uint8(j)
ad=16
aQ=int32(uint32(j)>>(uint(ad)%32))
*_u8(a,uint32(l1)+2)=uint8(aQ)
ae=8
aR=int32(uint32(j)>>(uint(ae)%32))
*_u8(a,uint32(l1)+1)=uint8(aR)
k=ab+j>>(uint(f)%32)
aS=int32(uint32(k)>>14)
*_u8(a,uint32(l1)+5)=uint8(aS)
K=6
aT=int32(uint32(k)>>(uint(K)%32))
*_u8(a,uint32(l1)+4)=uint8(aT)
af=24
C=3
L=2
aU=int32(uint32(j)>>(uint(af)%32))&C|k<<(uint(L)%32)
*_u8(a,uint32(l1)+3)=uint8(aU)
l=aa+k>>(uint(e)%32)
ag=13
aV=int32(uint32(l)>>(uint(ag)%32))
*_u8(a,uint32(l1)+8)=uint8(aV)
N=5
aW=int32(uint32(l)>>(uint(N)%32))
*_u8(a,uint32(l1)+7)=uint8(aW)
aX=l<<(uint(C)%32)|int32(uint32(k&29360128)>>22)
*_u8(a,uint32(l1)+6)=uint8(aX)
n=Z+l>>(uint(f)%32)
aY=int32(uint32(n)>>11)
*_u8(a,uint32(l1)+11)=uint8(aY)
aZ=int32(uint32(n)>>(uint(C)%32))
*_u8(a,uint32(l1)+10)=uint8(aZ)
ah=21
a0=n<<(uint(N)%32)|int32(uint32(l&65011712)>>(uint(ah)%32))
*_u8(a,uint32(l1)+9)=uint8(a0)
o=Y+n>>(uint(e)%32)
ai=18
a1=int32(uint32(o)>>(uint(ai)%32))
*_u8(a,uint32(l1)+15)=uint8(a1)
aj=10
a2=int32(uint32(o)>>(uint(aj)%32))
*_u8(a,uint32(l1)+14)=uint8(a2)
a3=int32(uint32(o)>>(uint(L)%32))
*_u8(a,uint32(l1)+13)=uint8(a3)
p=X+o>>(uint(f)%32)
*_u8(a,uint32(l1)+16)=uint8(p)
a4=o<<(uint(K)%32)|int32(uint32(n&33030144)>>(uint(J)%32))
*_u8(a,uint32(l1)+12)=uint8(a4)
a5=int32(uint32(p)>>(uint(ad)%32))
*_u8(a,uint32(l1)+18)=uint8(a5)
a6=int32(uint32(p)>>(uint(ae)%32))
*_u8(a,uint32(l1)+17)=uint8(a6)
q=W+p>>(uint(e)%32)
a7=int32(uint32(q)>>15)
*_u8(a,uint32(l1)+21)=uint8(a7)
a8=int32(uint32(q)>>7)
*_u8(a,uint32(l1)+20)=uint8(a8)
ak=1
a9=int32(uint32(p)>>(uint(af)%32))&ak|q<<(uint(ak)%32)
*_u8(a,uint32(l1)+19)=uint8(a9)
r=V+q>>(uint(f)%32)
ba=int32(uint32(r)>>(uint(ag)%32))
*_u8(a,uint32(l1)+24)=uint8(ba)
bb=int32(uint32(r)>>(uint(N)%32))
*_u8(a,uint32(l1)+23)=uint8(bb)
bc=r<<(uint(C)%32)|int32(uint32(q&58720256)>>23)
*_u8(a,uint32(l1)+22)=uint8(bc)
s=U+r>>(uint(e)%32)
bd=int32(uint32(s)>>12)
*_u8(a,uint32(l1)+27)=uint8(bd)
al=4
be=int32(uint32(s)>>(uint(al)%32))
*_u8(a,uint32(l1)+26)=uint8(be)
bf=s<<(uint(al)%32)|int32(uint32(r&31457280)>>(uint(ah)%32))
*_u8(a,uint32(l1)+25)=uint8(bf)
D=I+s>>(uint(f)%32)
bg=int32(uint32(D)>>(uint(aj)%32))
*_u8(a,uint32(l1)+30)=uint8(bg)
bh=int32(uint32(D)>>(uint(L)%32))
*_u8(a,uint32(l1)+29)=uint8(bh)
bi=int32(uint32(D&33292288)>>(uint(ai)%32))
*_u8(a,uint32(l1)+31)=uint8(bi)
bj=D<<(uint(K)%32)|int32(uint32(s&66060288)>>20)
*_u8(a,uint32(l1)+28)=uint8(bj)
b=c+368
g=c+272
am= *_i32(a,uint32(g)+32)
an= *_i32(a,uint32(g)+28)
ao= *_i32(a,uint32(g)+24)
ap= *_i32(a,uint32(g)+20)
aq= *_i32(a,uint32(g)+16)
ar= *_i32(a,uint32(g)+12)
as= *_i32(a,uint32(g)+8)
at= *_i32(a,uint32(g)+4)
au= *_i32(a,uint32(g))
O= *_i32(a,uint32(g)+36)
P=19
h=25
i=26
t=((am+(an+(ao+(ap+(aq+(ar+(as+(at+(au+(O*P+16777216)>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32)+O)>>(uint(h)%32)*P+au
*_u8(a,uint32(b))=uint8(t)
av=16
bk=int32(uint32(t)>>(uint(av)%32))
*_u8(a,uint32(b)+2)=uint8(bk)
aw=8
bl=int32(uint32(t)>>(uint(aw)%32))
*_u8(a,uint32(b)+1)=uint8(bl)
u=at+t>>(uint(i)%32)
bm=int32(uint32(u)>>14)
*_u8(a,uint32(b)+5)=uint8(bm)
Q=6
bn=int32(uint32(u)>>(uint(Q)%32))
*_u8(a,uint32(b)+4)=uint8(bn)
ax=24
E=3
R=2
bo=int32(uint32(t)>>(uint(ax)%32))&E|u<<(uint(R)%32)
*_u8(a,uint32(b)+3)=uint8(bo)
v=as+u>>(uint(h)%32)
ay=13
bp=int32(uint32(v)>>(uint(ay)%32))
*_u8(a,uint32(b)+8)=uint8(bp)
S=5
bq=int32(uint32(v)>>(uint(S)%32))
*_u8(a,uint32(b)+7)=uint8(bq)
br=v<<(uint(E)%32)|int32(uint32(u&29360128)>>22)
*_u8(a,uint32(b)+6)=uint8(br)
w=ar+v>>(uint(i)%32)
bs=int32(uint32(w)>>11)
*_u8(a,uint32(b)+11)=uint8(bs)
bt=int32(uint32(w)>>(uint(E)%32))
*_u8(a,uint32(b)+10)=uint8(bt)
az=21
bu=w<<(uint(S)%32)|int32(uint32(v&65011712)>>(uint(az)%32))
*_u8(a,uint32(b)+9)=uint8(bu)
x=aq+w>>(uint(h)%32)
aA=18
bv=int32(uint32(x)>>(uint(aA)%32))
*_u8(a,uint32(b)+15)=uint8(bv)
aB=10
bw=int32(uint32(x)>>(uint(aB)%32))
*_u8(a,uint32(b)+14)=uint8(bw)
bx=int32(uint32(x)>>(uint(R)%32))
*_u8(a,uint32(b)+13)=uint8(bx)
y=ap+x>>(uint(i)%32)
*_u8(a,uint32(b)+16)=uint8(y)
by=x<<(uint(Q)%32)|int32(uint32(w&33030144)>>(uint(P)%32))
*_u8(a,uint32(b)+12)=uint8(by)
bz=int32(uint32(y)>>(uint(av)%32))
*_u8(a,uint32(b)+18)=uint8(bz)
bA=int32(uint32(y)>>(uint(aw)%32))
*_u8(a,uint32(b)+17)=uint8(bA)
z=ao+y>>(uint(h)%32)
bB=int32(uint32(z)>>15)
*_u8(a,uint32(b)+21)=uint8(bB)
bC=int32(uint32(z)>>7)
*_u8(a,uint32(b)+20)=uint8(bC)
aC=1
bD=int32(uint32(y)>>(uint(ax)%32))&aC|z<<(uint(aC)%32)
*_u8(a,uint32(b)+19)=uint8(bD)
A=an+z>>(uint(i)%32)
bE=int32(uint32(A)>>(uint(ay)%32))
*_u8(a,uint32(b)+24)=uint8(bE)
bF=int32(uint32(A)>>(uint(S)%32))
*_u8(a,uint32(b)+23)=uint8(bF)
bG=A<<(uint(E)%32)|int32(uint32(z&58720256)>>23)
*_u8(a,uint32(b)+22)=uint8(bG)
B=am+A>>(uint(h)%32)
bH=int32(uint32(B)>>12)
*_u8(a,uint32(b)+27)=uint8(bH)
aD=4
bI=int32(uint32(B)>>(uint(aD)%32))
*_u8(a,uint32(b)+26)=uint8(bI)
bJ=B<<(uint(aD)%32)|int32(uint32(A&31457280)>>(uint(az)%32))
*_u8(a,uint32(b)+25)=uint8(bJ)
F=O+B>>(uint(i)%32)
bK=int32(uint32(F)>>(uint(aB)%32))
*_u8(a,uint32(b)+30)=uint8(bK)
bL=int32(uint32(F)>>(uint(R)%32))
*_u8(a,uint32(b)+29)=uint8(bL)
bM=int32(uint32(F&33292288)>>(uint(aA)%32))
*_u8(a,uint32(b)+31)=uint8(bM)
bN=F<<(uint(Q)%32)|int32(uint32(B&66060288)>>20)
*_u8(a,uint32(b)+28)=uint8(bN)
bO=int32(*_u8(a,uint32(l1)+31))
bP=int32(*_u8(a,uint32(c)+368))
bQ=bO^bP<<7
*_u8(a,uint32(l1)+31)=uint8(bQ)
aE=1
goto d
}
func Fn18352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,n,g,b,d,o,p,q,r,s,h,t,i,c,u int32
var v,w,j,k,x,y,l,z int32
e= *_i32(a,uint32(l1)+12)
if e==0{goto d
}
f=32
n= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(n))
switch g-1034{case 0:b=f
goto b
case 1:goto e
default:}
if g==1087{b=f
goto b
}
b=57
b:d=Fn18843(m,e+9,b,9128858,41)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if d==0{goto f
}
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(p))
r=Fn19055(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=32
t= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(t))
switch i-1034{case 0:c=h
goto c
case 1:goto g
default:}
if i==1087{c=h
goto c
}
c=57
c:u=Fn20006(m,l0,r,-1,0,d,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto h
}
Fn18829(m,d,9128858,47)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=48
k=524299
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9128858,j,8982908)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn17930(m,16,k,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
d:j=37
k=116
goto i
e:b=56
goto b
a:return 0
f:return 0
g:c=56
goto c
h:return 1
}
func Fn18496(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,i,j,r,s,t,g,k,l,u,v,n,o,p,w int32
var x,b,c,d,y,z,q,A,f int32
e=1
switch l0-e{case 0:goto d
default:f=e
case 3:goto e
case 6,7:goto f
}
b:return f
a:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
Fn17929(m,9131175,d,8810150)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
q=0
Fn17930(m,6,c,q,q)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
f=b
goto b
f:if l1==0{goto g
}
n= -1
o=786691
p=342
w= *_i32(a,uint32(l1)+16)
if w==0{b=n
c=o
d=p
goto a
}
x= *_i32(a,uint32(l1)+32)
if x!=0{f=e
goto b
}
b=n
c=o
d=p
goto a
e:if l1==0{f=e
goto b
}
t= *_i32(a,uint32(l1))
if t==1{goto h
}
g=0
k=786691
l=329
u= *_i32(a,uint32(l1)+28)
if u==g{b=g
c=k
d=l
goto a
}
v= *_i32(a,uint32(l1)+32)
if v==0{b=g
c=k
d=l
goto a
}
f=e
goto b
d:if l1==0{goto i
}
h= -1
i=786691
j=311
r= *_i32(a,uint32(l1)+28)
if r==0{b=h
c=i
d=j
goto a
}
s= *_i32(a,uint32(l1)+32)
if s==0{b=h
c=i
d=j
goto a
}
f=e
goto b
i:b= -2
c=147
d=306
goto a
h:b= -2
c=147
d=324
goto a
g:b= -2
c=147
d=337
goto a
c:return 0
}
func Fn18605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,o,b,p,q,r,e,s,t,u,f,v,w,x,l,y int32
var z,A,g,c,B,C,D,E,n,F,G,H,I,J,h,i int32
var j,K,k int32
d=0
o=m.G0
b=o-80
m.G0=b
*_i32(a,uint32(b)+12)=d
p= *_i32(a,uint32(l0)+8)
if p&512!=0{goto f
}
e=Fn17984(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{goto g
}
w=Fn17999(m,e,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto h
}
l=l0
i:y=Fn17994(m,l,b+16,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17985(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if y!=0{goto c
}
k=0
d:m.G0=b+80
return k
b:Fn18622(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=i
goto d
c:g= -1
c=Fn18623(m,l4,l3,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{i=g
j=d
goto b
}
C=Fn18651(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<=0{h=g
goto e
}
if l0==0{goto j
}
E= *_i32(a,uint32(l0))
n=E
k:F=Fn18638(m,c,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{h=g
goto e
}
H= *_i32(a,uint32(b)+12)
I=Fn18652(m,c,l1,l2,b+16,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=I
e:i=h
j=c
goto b
f:q=Fn17994(m,l0,b+16,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto c
}
i=d
j=d
goto b
a:return 0
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9118537,34,8430157)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn17930(m,6,524294,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=f
goto d
h:l=e
goto i
j:n=0
goto k
}
func Fn18639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,n,o,p,h,q,r,s,f,t,u,v,w,x,y int32
var z,A,c,B,C,e,i,D,j,g,E,F,G,d int32
var k,H,I int64
_,_,_=r,u,w
l=m.G0
b=l-80
m.G0=b
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9134002,699,9008872)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn17930(m,6,147,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d= -2
b:m.G0=b+80
return d
e:if l2!=0{goto f
}
c=b+32
if l1!=0{goto g
}
e=9844351
h:i=0
if e==i{j=i
goto i
}
D=Fn37997(m,e)
a=m.M
j=D
i: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464842
g=b+12
*_i32(a,uint32(g)+16)=0
k=0
*_i64(a,uint32(g)+8)=k
*_i64(a,uint32(g))=k
E= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=E
H= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=I
F=Fn18629(m,l0,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=F
goto b
c:n= *_i32(a,uint32(l0))
if n&l3!=0{goto e
}
goto d
a:return 0
f:r=Fn17932(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=Fn18637(m,l0,-1,l3,l4,l1,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f== -2{goto j
}
w=Fn17935(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f<=0{d=f
goto b
}
y= *_i32(a,uint32(l0))
if y==0{d=1
goto b
}
k:z=Fn18635(m,l0,-1,l3,l4,0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
goto b
j:u=Fn17933(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto k
g:B=Fn18080(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
goto h
}
func Fn18661(m*base.Module,l0 int32)int32{var a int32
switch l0-1126{case 0:a=24243360
goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto f
case 86:goto g
case 87:goto h
case 88:goto i
case 89:goto j
case 90:goto k
case 91:goto l
default:}
switch l0-1{case 0:goto m
case 1:goto n
case 2:goto o
default:}
f:return 0
a:return a
o:a=24243724
goto a
n:return 24243696
m:return 24243668
l:return 24243640
k:return 24243612
j:return 24243584
i:return 24243556
h:return 24243528
g:return 24243500
e:return 24243472
d:return 24243444
c:return 24243416
b:return 24243388
}
func Fn18708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,i,s,t,u,j,v,c,w,x,d,l,y,n,g int32
var e,o,z,p,A,h,k,B,C,D,E,f int32
var F,G,q,H,I int64
r=m.G0
b=r-96
m.G0=b
i=Fn18405(m,l2,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if i==0{goto c
}
c=Fn18401(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18407(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l1==0{f=c
goto b
}
if c==0{f=c
goto b
}
d=b+32
l=0
if l1==l{n=l
goto d
}
y=Fn37997(m,l1)
a=m.M
n=y
d: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=n
*_i32(a,uint32(d)+8)=l1
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8464842
g=b+52
if l3!=0{goto e
}
h=g
f:k=b+12
*_i32(a,uint32(k)+16)=0
q=0
*_i64(a,uint32(k)+8)=q
*_i64(a,uint32(k))=q
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(h)+16)=B
H= *_i64(a,uint32(b)+20)
*_i64(a,uint32(h)+8)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(h))=I
C=Fn18404(m,c,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{f=c
goto b
}
Fn18402(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
b:m.G0=b+96
return f
a:return 0
c:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127827,401,8895104)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
Fn17930(m,15,524557,j,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=j
goto b
e:e=b+12
o=0
if l3==o{p=o
goto g
}
z=Fn37997(m,l3)
a=m.M
p=z
g: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=p
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8594220
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(g)+16)=A
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(g)+8)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(g))=G
h=b+72
goto f
}
func Fn18716(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,u,f,g,v,w,x,y,c,z,h,A,B,C int32
var i,D,j,k,b,d,l,e,E,n,F,G,H,I,J,K int32
var L,N,o,p,O,q,P int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
u= *_i32(a,uint32(l0)+56)
if u!=0{goto f
}
g:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
if g!=0{goto h
}
x=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
i:z= *_i32(a,uint32(l0)+40)
h=base.I32_rem_u_s(c,z)
A= *_i32(a,uint32(l0)+36)
if uint32(h)<uint32(A){goto j
}
i=h
k:D= *_i32(a,uint32(l0))
j=D+i<<2
k= *_i32(a,uint32(j))
if k==0{goto c
}
d=k
e=j
b=d
l=e
l:E= *_i32(a,uint32(b)+8)
if E!=c{goto d
}
n= *_i32(a,uint32(l0)+16)
if n!=0{goto m
}
J= *_i32(a,uint32(b))
K= *_i32(a,uint32(l0)+4)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,J,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
d:o= *_i32(a,uint32(b)+4)
if o!=0{d=o
e=b+4
b=d
l=e
goto l
}
c:q=0
n:P=m.G0
m.G0=P+32
return q
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l0)+56)=0
goto g
h:v=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l1,f)
a=m.M
w=m.ExcPending
if w==0{c=v
goto i
}
a:return 0
j:B= *_i32(a,uint32(l0)+32)
C=base.I32_rem_u_s(c,B)
i=C
goto k
o:p= *_i32(a,uint32(l))
if p==0{goto c
}
O= *_i32(a,uint32(p))
q=O
goto n
b:goto o
m:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(l0)+4)
H=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,F,l1,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto d
}
goto b
goto b
}
func Fn19059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,d,u,P,v,Q,w,R,S,T,U,V,l,W,f,b int32
var X,x,y,z,A,B,n,C,h,i,Y,o,p,Z,g,D int32
var q,E,F,c,G,aa,H,r,s,I,t,J,K,j,k,L int32
var N,ab,ac,ad,ae,af,ag,e int32
_=ac
O=m.G0
d=O-16
m.G0=d
if l1!=0{goto c
}
u=Fn19060(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if u==0{goto e
}
w=u
f:R=Fn19055(m,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=R
b:m.G0=d+16
return e
c:f=0
b=Fn17009(m,f,f,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b<=0{e=f
goto b
}
if b<0{goto g
}
x=2
if uint32(b)<128{n=x
goto h
}
y=x
z=b
i:A=y+1
B=int32(uint32(z)>>8)
if B!=0{y=A
z=B
goto i
}
n=A
h:if b^2147483647<=n{goto j
}
C=b+n
k:h=C
l:if h<0{e=f
goto b
}
i=Fn18826(m,h,9122570,378)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if i==0{e=f
goto b
}
*_i32(a,uint32(d)+12)=i
o=d+12
p= *_i32(a,uint32(o))
Z=6
*_u8(a,uint32(p))=uint8(Z)
g=p+1
if 128<=b{goto m
}
*_u8(a,uint32(g))=uint8(b)
*_i32(a,uint32(o))=p+2
n:ab= *_i32(a,uint32(d)+12)
ac=Fn17009(m,ab,b,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(d)+8)=i
ae=Fn17012(m,0,d+8,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn18829(m,i,9122570,389)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=ae
goto b
o:T=int32(*_i8(a,uint32(l0)))
if uint32(T-48)<10{goto c
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9122570,363,8813528)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=0
Fn17930(m,8,103,l,l)
a=m.M
W=m.ExcPending
if W==0{e=l
goto b
}
a:return 0
e:v=Fn19061(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if v==0{goto o
}
w=v
goto f
g:h= -1
goto l
j:C= -1
goto k
m:D=0
q=1
E=b
p:F=1
c=D+F
G=int32(uint32(E)>>8)
if G!=0{D=c
q=q+F
E=G
goto p
}
aa=c|128
*_u8(a,uint32(g))=uint8(aa)
if c&3!=0{goto q
}
J=b
K=c
r:if 3<=uint32(c-1){goto s
}
d: *_i32(a,uint32(o))=c+g+1
goto n
q:H=0
r=b
s=H
t: *_u8(a,uint32(s+(c+g)))=uint8(r)
I=int32(uint32(r)>>8)
t=s-1
if H-q&3!=t{r=I
s=t
goto t
}
J=I
K=c+t
goto r
s:j=J
k=K-3
u:L=8
*_i32(a,uint32(k+g))=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(j,L)
N=4
if N<k+3{j=0
k=k-N
goto u
}
goto d
goto d
}
func Fn19060(m*base.Module,l0 int32)int32{a:=m.M
var e,i,b,f,j,k,l,n,o,p,q,r,s,t,u,v int32
var c,w,x,g,y,z,A,h,d int32
_=n
e=0
i=m.G0
b=i-48
m.G0=b
*_i32(a,uint32(b)+24)=l0
*_i32(a,uint32(b)+20)=b+24
f=Fn19051(m,b+20,24314352,1493,4,11746,e,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if f!=0{goto d
}
n=Fn18804(m,64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn19032(m,28164096,11739)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[113]))
if r==0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[114]))
t= *_i32(a,uint32(s))
if t==1{goto e
}
b:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9122570,599,9017488)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn17930(m,8,786703,c,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=c
c:m.G0=b+48
return d
a:return 0
d:k= *_i32(a,uint32(f))
l= *_i32(a,uint32(k*24)+uint32(_consts[112]))
d=l
goto c
e: *_i32(a,uint32(b)+12)=1
*_i32(a,uint32(b)+16)=b+24
x= *(*int32)(unsafe.Add(a,_consts[115]))
g=Fn18716(m,x,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{goto f
}
h=0
g:d=h
goto c
f:z= *_i32(a,uint32(g)+4)
A= *_i32(a,uint32(z)+8)
h=A
goto g
}
func Fn19061(m*base.Module,l0 int32)int32{a:=m.M
var e,i,b,f,j,k,l,n,o,p,q,r,s,t,u,v int32
var c,w,x,g,y,z,A,h,d int32
_=n
e=0
i=m.G0
b=i-48
m.G0=b
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+20)=b+24
f=Fn19051(m,b+20,24308368,1493,4,11747,e,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if f!=0{goto d
}
n=Fn18804(m,64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn19032(m,28164096,11739)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[113]))
if r==0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[114]))
t= *_i32(a,uint32(s))
if t==1{goto e
}
b:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9122570,574,9017499)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
Fn17930(m,8,786703,c,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=c
c:m.G0=b+48
return d
a:return 0
d:k= *_i32(a,uint32(f))
l= *_i32(a,uint32(k*24)+uint32(_consts[112]))
d=l
goto c
e: *_i32(a,uint32(b)+12)=2
*_i32(a,uint32(b)+16)=b+24
x= *(*int32)(unsafe.Add(a,_consts[115]))
g=Fn18716(m,x,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g!=0{goto f
}
h=0
g:d=h
goto c
f:z= *_i32(a,uint32(g)+4)
A= *_i32(a,uint32(z)+8)
h=A
goto g
}
func Fn19263(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,l,d,n,b,o,p,q,r,s,e,f,t,g,u int32
var h,i,v,w,x,y,j,z,A,B,C,D int32
c=0
if l0==c{goto b
}
b=Fn18827(m,20,9132492,350)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto c
}
d:return 0
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9132492,346,8436570)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,6,218,d,d)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
c: *_i32(a,uint32(b)+12)=1
if l1==0{goto e
}
p= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=p+1
q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(q)+20)
s= *_i32(a,uint32(l1)+4)
e=r
f=s
f:t= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0))
if g==0{goto g
}
u= *_i32(a,uint32(g)+108)
h=u
h:i=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,h,f,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+4)=i
if i!=0{goto i
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9132492,371,8436570)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn17930(m,6,524294,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+28)
m.T0[A].(func(*base.Module,int32))(m,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,b,9132492,374)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn19264(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
e:e=c
f=0
goto f
g:h=0
goto h
i: *_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=l0
w= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=w+1
return b
}
func Fn19369(m*base.Module,l0 int32){a:=m.M
var h,i,j,c,d,e,f,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,b,I int32
var g,J,K,L,N int32
_=k
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+84)
d=1
*_i32(a,uint32(l0)+84)=c-d
if d<c{goto b
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto c
}
f= *_i32(a,uint32(e)+32)
if f==0{goto c
}
k=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c:Fn18789(m,9,l0,l0+76)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+108)
Fn19031(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
Fn17307(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+20)
Fn17307(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+24)
Fn17305(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+28)
Fn17305(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
Fn17305(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+36)
Fn17305(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+40)
Fn17305(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+44)
Fn17305(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+68)
Fn19337(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b= *_i32(a,uint32(l0)+72)
if b!=0{goto e
}
f:Fn19451(m,b,11901)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g= *_i32(a,uint32(l0)+104)
Fn19016(m,g,11908,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn19014(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,l0,9134176,163)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:N=m.G0
m.G0=N+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e: *_i32(a,uint32(b)+24)=11904
goto f
}
func Fn19906(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,f,b,s,g,h,t,u,v,w,x,y,z,A int32
var B,C,e,D,E,i,c,F,j,k,l,n,G,o,H,d int32
var I int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
f= *_i32(a,uint32(l2)+28)
b=Fn18827(m,8,9120737,637)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto e
}
f:g=0
*_i32(a,uint32(l0))=g
if b==g{goto g
}
h=Fn19855(m,l1,1,f,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h==1{goto h
}
o=h
i:Fn19850(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=o
b:I=m.G0
m.G0=I+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(b))=0
goto f
g:d= -1
goto b
h:u= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(l1)+40)
w=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,u)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto c
}
y= *_i32(a,uint32(b)+4)
z=Fn19907(m,l1,y,-1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto c
}
*_i32(a,uint32(b))=0
B= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0))=B
Fn19850(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=1
goto b
c:e=Fn19860(m,l1,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto j
}
i=0
c=Fn19908(m,l1,i,e,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0))=c
if c!=0{goto k
}
n=i
l:Fn19522(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=n
goto i
j:Fn19850(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d= -1
goto b
k:j=1
k= *_i32(a,uint32(c)+112)
*_i32(a,uint32(c)+112)=k+j
if 0<k{goto m
}
l= -1
n:n=l
goto l
m:l=j
goto n
}
func Fn20012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,h,i,c,j,k,d,l,n,o,e,f,p,q,r,s int32
var t,u,v,w,x,y,z,A,g,B int32
b=Fn18827(m,24,9118740,112)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto e
}
i= *_i32(a,uint32(b))
if i==0{goto f
}
g:k= *_i32(a,uint32(b)+4)
if k==0{goto h
}
b: *_i32(a,uint32(b)+12)=l2
n= *_i32(a,uint32(b)+16)
Fn18829(m,n,9118740,51)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
*_i32(a,uint32(b)+16)=e
if l3==e{goto c
}
f=Fn18840(m,l3,9118740,54)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=f
if f!=0{goto c
}
d:q= *_i32(a,uint32(b))
Fn17140(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+4)
Fn17052(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+8)
Fn18570(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+16)
Fn18829(m,w,9118740,91)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18829(m,b,9118740,92)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118740,118,8429237)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
Fn17930(m,13,524299,g,g)
a=m.M
B=m.ExcPending
if B==0{return 0
}
a:return 0
e:return 0
c: *_i32(a,uint32(l0))=b
return 1
f:c=Fn17099(m,24126696)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=c
if c==0{goto d
}
goto g
h:d=Fn17054(m,3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto d
}
goto b
goto b
}
func Fn20307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,p,b,j,d,g,h,k,q,l,e,n,o,r,s,t int32
var u,i,v,w,x,y,z,A,c int32
f=0
p=m.G0
b=p-16
m.G0=b
if l0==f{goto d
}
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
d=l1
g=j
h=f
k=f
e:q=Fn37990(m,8762350,g)
a=m.M
if q!=0{goto f
}
if h!=0{goto g
}
l=d
e=d
h:n=d+20
o= *_i32(a,uint32(n))
if o!=0{d=n
g=o
h=l
k=e
goto e
}
if e==0{goto b
}
r=Fn18900(m,e,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto i
}
w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(l0)+60)
if w==x{goto b
}
c=0
c:m.G0=b+16
return c
d:c=0
goto c
g:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9110028,38,8672493)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=0
goto c
b:c=1
goto c
f:l=h
e=k
goto h
a:return 0
i:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9122595,261,8567664)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,57,103,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=i
goto c
}
func Fn20513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,g,c,d,e,b,t,h,i,j,k,l,n,f int32
var u,o,v,p,w int32
q=m.G0
r=m.G4
if q-r<65536{goto a
}
s=m.G0
m.G0=s-32
g= *_i32(a,uint32(l0)+512)
if g==0{goto b
}
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32))(m,l2,l1,l3,l0+128,l0+32)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
p=1
d:w=m.G0
m.G0=w+32
return p
a:base.Wasm_trap_unreachable()
for{}
b:if 1073741824<=uint32(l3){goto e
}
l=l1
n=l2
f=l3
f:if f!=0{goto g
}
h:p=1
goto d
e:c=l1
d=l2
e=l3
i:b=1073741824
t=int32(*_u8(a,uint32(l0)+80))
h=1
Fn20502(m,d,c,b,l0+128,l0+256,l0+384,l0+32,int32(uint32(t)>>(uint(h)%32))&h)
a=m.M
i=c+b
j=d+b
k=e-b
if e<b{c=i
d=j
e=k
goto i
}
l=i
n=j
f=k
goto f
g:u=int32(*_u8(a,uint32(l0)+80))
o=1
Fn20502(m,n,l,f,l0+128,l0+256,l0+384,l0+32,int32(uint32(u)>>(uint(o)%32))&o)
a=m.M
goto h
c:return 0
}
func Fn20871(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,e,j,k,c,l,d,n,f,o,p,q,r,s,g int32
var h int32
var t int64
_=r
b=Fn18827(m,400,9135235,337)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto b
}
c:if b!=0{goto d
}
h=0
e:return h
a:return 0
b:e=0
base.MemoryFill(m,b,e,int32(200))
*_i32(a,uint32(b)+396)=e
*_i64(a,uint32(b)+372)=4294967295
j=31
*_u8(a,uint32(b)+380)=uint8(j)
*_i32(a,uint32(b)+368)=136
t= *(*int64)(unsafe.Add(a,_consts[116]))
*_i64(a,uint32(b)+384)=t
k= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(b)+392)=k
goto c
d:c=Fn18843(m,b,400,9129270,436)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=Fn18826(m,400,9129270,437)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{goto f
}
f=0
g:if f==0{goto h
}
r=Fn20783(m,c,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=400
*_i32(a,uint32(l0)+20)=g
*_i32(a,uint32(l0)+16)=d
*_i32(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=b
h=1
goto e
f:f=c
goto g
h:Fn18829(m,b,9129270,439)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn18829(m,c,9129270,440)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,d,9129270,441)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
}
func Fn20890(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,d,b,k,l,n,e,o,p,q,r,s,t,f int32
var g,u,v,w,x,y,z,A,B,C,D,E,F,G,c,H int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
d=32
m.G0=j-d
b=Fn18827(m,d,9119302,30)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto d
}
e:c=0
b:H=m.G0
m.G0=H+32
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(b))=l0
l= *_i32(a,uint32(l0)+128)
if l!=0{goto f
}
g:s= *_i32(a,uint32(l0)+144)
t= *_i32(a,uint32(s)+8)
if t!=0{goto h
}
f= *_i32(a,uint32(l0)+164)
if f==0{goto i
}
g=Fn18458(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+24)=g
if g!=0{c=b
goto b
}
j:v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(b)+12)
Fn18831(m,v,w,9119302,101)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(b)+12)
Fn18831(m,y,z,9119302,102)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(b)+20)
Fn18831(m,B,C,9119302,103)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+24)
Fn18459(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn18829(m,b,9119302,105)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
f:n= *_i32(a,uint32(l0)+144)
e= *_i32(a,uint32(n)+12)
o= *_i32(a,uint32(l0)+152)
p= *_i32(a,uint32(o))
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,b,l0+e<<1,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto j
}
goto g
h:c=b
goto b
i:c=b
goto b
}
func Fn21117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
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
Fn17929(m,9118415,1523,8978363)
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
Fn17929(m,9118415,1523,8978363)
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
if o&4096==0{goto e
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
u=Fn19122(m,13355,l0,9209536,b,l2,t,e,e)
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
func Fn21343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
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
Fn17929(m,9118415,1730,8982553)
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
Fn17929(m,9118415,1730,8982553)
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
if o&4096==0{goto e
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
u=Fn19122(m,13355,l0,9209536,b,l2,t,e,e)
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
func Fn21355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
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
Fn17929(m,9118415,1754,8982637)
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
Fn17929(m,9118415,1754,8982637)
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
if o&4096==0{goto e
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
u=Fn19122(m,13355,l0,9209536,b,l2,t,e,e)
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
func Fn21666(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,f,e,n,d,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,g,B,h,C,D,i,E,j,F,G,H,I,b int32
var k int32
c=0
l=m.G0
f=16
e=l-f
m.G0=e
*_i32(a,uint32(e)+12)=l2
n=m.G0
d=n-f
m.G0=d
*_i32(a,uint32(d)+4)=c
if c<=l1{goto c
}
d:q=Fn18869(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{b=c
goto a
}
s=Fn21667(m,l0,e+12,d+4)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{b=c
goto a
}
u=int32(*_u8(a,uint32(d)+4))
if u&128!=0{goto e
}
f:x=Fn18860(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{b=c
goto a
}
z=Fn18870(m,l0,2,1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{b=c
goto a
}
if l1<0{goto g
}
g=d+12
if g==0{goto h
}
B= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(g))=B
h=1
i:if h==0{b=c
goto a
}
C=Fn18860(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==0{b=c
goto a
}
i=d+8
if i==0{goto j
}
E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(i))=E
j=1
k:if j==0{b=c
goto a
}
F= *_i32(a,uint32(d)+12)
G= *_i32(a,uint32(d)+8)
if F==G{b=1
goto a
}
H=Fn18870(m,l0,base.I64_extend_i32_u(l1|160),1)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=base.B2i32(H!=0)
a:k=16
m.G0=d+k
m.G0=e+k
return b
c:if 30<uint32(l1){b=c
goto a
}
o=Fn18869(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{b=c
goto a
}
goto d
b:return 0
e:v=Fn18870(m,l0,0,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{b=c
goto a
}
goto f
g:b=1
goto a
h:h=0
goto i
j:j=0
goto k
}
func Fn22922(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,g,h,r,s,i,e,b,t,j,k,u,v,w,x int32
var f,y,l,z,n,A,o,B,p,d int32
c=0
if l1<c{d=c
goto a
}
q=int32(*_u16(a,uint32(l0)+152))
g=int32(uint32(q)>>2)&3
if g!=0{goto d
}
s=int32(*_u16(a,uint32(l0)+144))
if uint32(s)<=uint32(l1){d=c
goto a
}
i= *_i32(a,uint32(l0)+116)
e=i+l1*40
b= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(b)+87))
if i==0{f=c
goto b
}
j=int32(*_u16(a,uint32(e)+16))
k=514
if j&k!=k{goto c
}
u=int32(*_u8(a,uint32(e)+18))
if u!=1{goto c
}
v= *_i32(a,uint32(e)+8)
f=v
b:y=int32(*_u8(a,uint32(b)+87))
if uint32(y)<=uint32(t&255){d=f
goto a
}
l=0
z= *_i32(a,uint32(b)+200)
if z!=0{d=l
goto a
}
n=0
*_i32(a,uint32(b)+296)=n
*_u8(a,uint32(b)+87)=uint8(n)
A= *_i32(a,uint32(b)+304)
o=A-1
*_i32(a,uint32(b)+304)=o
if o!=0{goto e
}
B=int32(*_u16(a,uint32(b)+310))
p=B
f: *_u16(a,uint32(b)+308)=uint16(p)
d=l
a:return d
d:if g==1{goto g
}
h=4
h:if uint32(h)<=uint32(l1){d=c
goto a
}
r= *_i32(a,uint32(l1<<2+g<<5)+uint32(_consts[118]))
return r
g:h=8
goto h
c:if j&1!=0{f=c
goto b
}
w=Fn22866(m,e,1)
a=m.M
x=m.ExcPending
if x==0{f=w
goto b
}
return 0
e:p=0
goto f
}
func Fn23109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,d,k,l,n,e,o,y,z,p,q,r,s,t int32
var u,b,A,B,f,g,h,v,C,D,E,w,x,F int32
c=0
i=int32(*_u8(a,uint32(l1)))
if i==c{goto b
}
j=i
d=l1+1
k=c
c:l=(k+j&223)* -1640531535
n=int32(*_u8(a,uint32(d)))
if n!=0{j=n
d=d+1
k=l
goto c
}
e=l
d:o= *_i32(a,uint32(l0)+12)
if o!=0{goto e
}
q=l0+4
r=l0+8
f:s= *_i32(a,uint32(q))
if s!=0{goto g
}
h:F= *(*int32)(unsafe.Add(a,_consts[119]))
return F
b:e=c
goto d
e:y= *_i32(a,uint32(l0))
z=base.I32_rem_u_s(e,y)
p=o+z<<3
q=p
r=p+4
goto f
g:t=r
u=s
i:b= *_i32(a,uint32(t))
A= *_i32(a,uint32(b)+16)
if e!=A{goto a
}
B= *_i32(a,uint32(b)+12)
f=B
g=l1
j:h=int32(*_u8(a,uint32(f)))
v=int32(*_u8(a,uint32(g)))
if h==v{goto k
}
D=int32(*_u8(a,uint32(h)+uint32(_consts[120])))
E=int32(*_u8(a,uint32(v)+uint32(_consts[120])))
if D!=E{goto a
}
l:w=1
f=f+w
g=g+w
goto j
a:x=u-1
if x!=0{t=b
u=x
goto i
}
goto h
k:if h!=0{goto l
}
C= *_i32(a,uint32(b)+8)
return C
}
func Fn23123(m*base.Module,l0 int32){a:=m.M
var o,b,e,f,c,g,p,q,r,s,h,d,i,j,k,l int32
var t,u,v,n,w,x,y,z,A,B,C,D,E,F,G int32
_,_=B,D
o=m.G0
b=o-32
m.G0=b
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(e)+32)
if f!=0{goto b
}
c: *_i32(a,uint32(e)+32)=0
m.G0=b+32
return
b:c=f
d:g= *_i32(a,uint32(c)+8)
p= *_i32(a,uint32(c))
q= *(*int32)(unsafe.Add(a,_consts[121]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto e
}
f:x= *(*int32)(unsafe.Add(a,_consts[122]))
if x!=0{goto g
}
h:F= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if g!=0{c=g
goto d
}
goto c
a:return
e:h= *_i32(a,uint32(l0)+32)
d= *(*int32)(unsafe.Add(a,_consts[24]))
i= *(*int32)(unsafe.Add(a,_consts[124]))
if i==0{goto i
}
k=i
j:if uint32(d)<=76{goto k
}
l=0
l:t=int32(*_u16(a,uint32(l<<1)+uint32(_consts[125])))
u= *_i32(a,uint32(k)+20)
v=Fn37851(m,t+26781896,u)
a=m.M
*_i32(a,uint32(b+16))=v
if h!=0{goto m
}
n=9844351
n: *_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=8903133
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=41675
Fn22847(m,4106,8633691,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
i:j=28255024
*(*int32)(unsafe.Add(a,_consts[124]))=j
k=j
goto j
k:l=d
goto l
m:n=h
goto n
g:y= *(*int32)(unsafe.Add(a,_consts[126]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=E-1
goto h
}
func Fn23288(m*base.Module,l0 int32){a:=m.M
var av,l,T,aw,ax,n,t,U,u,V,v,w,W,o,X,Y int32
var x,y,z,Z,aa,b,A,p,d,f,ab,ay,B,C,g,e int32
var q,az,D,c,r,aA,ac,E,F,G,ad,ae,af,j,H,ag int32
var aB,aC,ah,h,ai,s,I,J,K,aD,aE,L,aj,ak,N,al int32
var am,O,aF,an,aG int32
var ao,P,ap,Q,aq,R,ar,as,at,au,aH,i,S int64
var k float64
av=m.G0
l=av-16
m.G0=l
T=int32(*_u16(a,uint32(l0)+16))
if T&45!=0{goto m
}
aw=Fn23036(m,l0,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto n
}
if aw&2!=0{goto b
}
n= *_i32(a,uint32(l0)+8)
t=l+8
U= *_i32(a,uint32(l0)+12)
u=int32(*_u8(a,uint32(l0)+18))
V=0
ao=0
v=1
if u==v{goto o
}
w=3-u
W=U& -2
if W<=w{y=w
z=V
goto c
}
o=w
p:X=int32(*_u8(a,uint32(n+o)))
Y=base.B2i32(X!=0)
if X!=0{y=o
z=Y
goto c
}
x=o+2
if x<W{o=x
goto p
}
y=x
z=Y
c:Z=1
aa=y^Z
b=2
A=z
p=n+u&Z
q:d=n+aa
if uint32(d)<=uint32(p){g=p
e=v
goto d
}
f=p
r:ab=int32(*_u8(a,uint32(f)))
ay=int32(*_u8(a,uint32(ab)+uint32(_consts[129])))
if ay&1!=0{goto s
}
switch ab-43{case 0:goto t
default:C=f
case 2:goto u
}
e:g=C
e=v
d:if uint32(d)<=uint32(g){c=g
goto f
}
q=g
v:az=int32(*_u8(a,uint32(q)))
if az!=48{c=q
goto f
}
D=q+b
if uint32(D)<uint32(d){q=D
goto v
}
c=D
f:if uint32(d)<=uint32(c){goto w
}
r=0
P=ao
x:aA=int32(*_i8(a,uint32(r+c)))
ac=aA-48
if 9<uint32(ac){F=r
Q=P
G=A
goto y
}
ap=base.I64_extend_i32_u(ac)+P*10
E=r+b
if uint32(c+E)<uint32(d){r=E
P=ap
goto x
}
F=E
Q=ap
G=1
y:if 0<=Q{ad=G
ae=F
R=Q
goto g
}
if e!=0{goto z
}
aq=int64(-9223372036854775807-1)
A:af=G
j=F
as=aq
B: *_i64(a,uint32(t))=as
if j!=0{goto h
}
if g!=c{goto h
}
h= -1
a:ai=b*19
if uint32(j)<uint32(ai){N=h
goto i
}
if uint32(ai)<uint32(j){goto C
}
s=0
I=c
D:J=int32(*_u8(a,uint32(I)))
K=int32(*_u8(a,uint32(s)+uint32(_consts[130])))
aD=base.B2i32(J!=K)
if aD==0{goto E
}
F:if J!=K{goto G
}
aE=int32(*_i8(a,uint32(c+b*18)))
L=aE-56
H:if L<0{N=h
goto i
}
if e!=0{goto I
}
at=int64(-9223372036854775807-1)
J: *_i64(a,uint32(t))=at
if e!=0{goto K
}
aj=h
L:if L!=0{goto M
}
ak=aj
N:N=ak
i:al=N
O:if 1<al{goto b
}
aH= *_i64(a,uint32(l)+8)
S=aH
j: *_i64(a,uint32(l0))=S
O=4
k:aF=int32(*_u16(a,uint32(l0)+16))
an=aF&-3520|O
P:aG=an&64493
*_u16(a,uint32(l0)+16)=uint16(aG)
m.G0=l+16
return
m:an=T
goto P
b:k= *_f64(a,uint32(l0))
if base.F64_lt(k,float64(-9.223372036854775e+18))!=0{i=int64(-9223372036854775807-1)
goto l
}
if base.F64_gt(k,float64(9.223372036854775e+18))!=0{i=9223372036854775807
goto l
}
i=base.I64_trunc_sat_f64_s(k)
l:if base.F64_eq(k,float64(0))!=0{S=i
goto j
}
am=8
if uint64(i-2251799813685248)<18442240474082181120{O=am
goto k
}
if base.I64_reinterpret_f64(k)!=base.I64_reinterpret_f64(base.F64_convert_i64_s(i)){O=am
goto k
}
S=i
goto j
n:return
o:aa=U
b=1
A=V
p=n
goto q
s:B=f+b
if uint32(B)<uint32(d){f=B
goto r
}
C=B
goto e
t:C=f+b
goto e
u:g=f+b
e=0
goto d
g:if e!=0{goto Q
}
ar=0-R
R:af=ad
j=ae
as=ar
goto B
w:ad=1
ae=0
R=ao
goto g
z:aq=9223372036854775807
goto A
Q:ar=R
goto R
h:if af!=0{h=A
goto a
}
H=j+c
S:ag=1
aB=int32(*_u8(a,uint32(H)))
aC=int32(*_u8(a,uint32(aB)+uint32(_consts[129])))
if aC&ag==0{h=ag
goto a
}
ah=H+b
if uint32(ah)<uint32(d){H=ah
goto S
}
h=0
goto a
C:if e!=0{goto T
}
au=int64(-9223372036854775807-1)
U: *_i64(a,uint32(t))=au
al=2
goto O
E:if uint32(s)<17{s=s+1
I=I+b
goto D
}
goto F
G:L=(base.I32_extend8_s(J)-base.I32_extend8_s(K))*10
goto H
I:at=9223372036854775807
goto J
K:aj=3
goto L
M:ak=2
goto N
T:au=9223372036854775807
goto U
}
func Fn23357(m*base.Module,l0 int32)int32{a:=m.M
var b,o,p,g,q,h,r,s,i,j,t,c,k,d,e,u int32
var v,w,l,x,n,y,z,A,f,B int32
b= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(b)+181))
if o!=0{goto a
}
p= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(p)+12)
q=int32(*_u8(a,uint32(g)+77))
*_u8(a,uint32(b)+84)=uint8(q)
h=l0+4
r= *_i32(a,uint32(b)+24)
s=int32(*_u8(a,uint32(g)+78))
if s&1==0{goto d
}
e:c= *_i32(a,uint32(b)+20)
if 2<=c{goto f
}
g:if r&1==0{goto h
}
i:z=int32(*_u8(a,uint32(b)+95))
if z==0{goto a
}
A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=A|16
a:return 0
b: *_i32(a,uint32(l0)+12)=f
B= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=B+1
return f
d:i=0
j=Fn23049(m,b,i,h,i)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if j!=0{f=j
goto b
}
goto e
c:return 0
f:k=4
d=c<<(uint(k)%32)-k
e=c+1
j:u= *_i32(a,uint32(b)+16)
v= *_i32(a,uint32(u+d))
w=int32(*_u8(a,uint32(v)+78))
if w&1==0{goto k
}
l:n=e-1
if 2<uint32(n){d=d-16
e=n
goto j
}
goto g
k:l=Fn23049(m,b,e-2,h,0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if l!=0{f=l
goto b
}
goto l
h:y= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=y& -2
goto i
}
func Fn23382(m*base.Module,l0 int32){a:=m.M
var P,e,Q,R,S,T,o,f,c,g,t,j,b,u,v,w int32
var x,U,y,z,V,W,A,B,X,Y,Z,aa,C,D,ab,E int32
var ac,F,ad,G,ae,H,af,ag,ah,ai,h,i,aj,I,J,d int32
var ak,p,q,r,k,al,am,s,K,an,ao,L,N,l,n,ap int32
var aq,O int64
P=m.G0
e=P-32
m.G0=e
Q=int32(*_u8(a,uint32(l0)+20))
if Q==11{goto e
}
o=l0+168
f= *_i32(a,uint32(l0)+8)
c=e+28
g= *_i32(a,uint32(o)+4)
if uint32(g)<=uint32(f){goto f
}
j= *_i32(a,uint32(o))
b=j+f
u=int32(*_u8(a,uint32(b)))
v=int32(uint32(u)>>4)
if uint32(u)<=191{h=v
i=1
goto b
}
switch v-12{case 0:goto g
case 1:goto h
case 2:goto i
default:}
C=f+8
if uint32(g)<=uint32(C){goto j
}
ab=int32(*_u8(a,uint32(b+1)))
if ab!=0{goto k
}
ac=int32(*_u8(a,uint32(b+2)))
if ac!=0{goto l
}
ad=int32(*_u8(a,uint32(b+3)))
if ad!=0{goto m
}
ae=int32(*_u8(a,uint32(b+4)))
if ae!=0{goto n
}
af=int32(*_u8(a,uint32(C+j)))
ag=int32(*_u8(a,uint32(b+6)))
ah=int32(*_u8(a,uint32(b+5)))
ai=int32(*_u8(a,uint32(b+7)))
h=af|(ag<<16|ah<<24|ai<<8)
i=9
b:O=base.I64_extend_i32_u(i)+(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(f))
if uint64(base.I64_extend_i32_u(g))<uint64(O){goto o
}
d:I=h
J=i
p: *_i32(a,uint32(c))=I
d=J
a:ak= *_i32(a,uint32(l0)+168)
p=d+(f+ak)
q=9584145
r=4
k= *_i32(a,uint32(e)+28)
if k==0{l=q
n=r
goto c
}
al=int32(*_u8(a,uint32(p)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[129])))
if am&2==0{l=q
n=r
goto c
}
s=p
K=k
q:an=int32(*_u8(a,uint32(s)))
ao=int32(*_u8(a,uint32(an)+uint32(_consts[129])))
if ao&6==0{l=q
n=r
goto c
}
L=1
N=K-L
if N!=0{s=s+L
K=N
goto q
}
l=8604712
n=2
c: *_i32(a,uint32(e)+20)=p
*_i32(a,uint32(e)+16)=k
Fn23401(m,k+n,l0+40,l,e+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto r
}
s:m.G0=e+32
return
e:R= *_i32(a,uint32(l0)+32)
S= *_i32(a,uint32(l0)+24)
aq= *_i64(a,uint32(R+S*24-8))
*_i64(a,uint32(e))=aq
Fn23401(m,30,l0+40,9160467,e)
a=m.M
T=m.ExcPending
if T==0{goto s
}
r:return
f:t=0
*_i32(a,uint32(c))=t
d=t
goto a
i:A=f+4
if uint32(g)<=uint32(A){goto t
}
X=int32(*_u8(a,uint32(A+j)))
Y=int32(*_u8(a,uint32(b+2)))
Z=int32(*_u8(a,uint32(b+1)))
aa=int32(*_u8(a,uint32(b+3)))
h=X|(Y<<16|Z<<24|aa<<8)
i=5
goto b
h:y=f+2
if uint32(g)<=uint32(y){goto u
}
V=int32(*_u8(a,uint32(y+j)))
W=int32(*_u8(a,uint32(b+1)))
h=V|W<<8
i=3
goto b
g:w=f+1
if!(uint32(g)<=uint32(w)){U=int32(*_u8(a,uint32(w+j)))
h=U
i=2
goto b
}
x=0
*_i32(a,uint32(c))=x
d=x
goto a
u:z=0
*_i32(a,uint32(c))=z
d=z
goto a
t:B=0
*_i32(a,uint32(c))=B
d=B
goto a
j:D=0
*_i32(a,uint32(c))=D
d=D
goto a
k:E=0
*_i32(a,uint32(c))=E
d=E
goto a
l:F=0
*_i32(a,uint32(c))=F
d=F
goto a
m:G=0
*_i32(a,uint32(c))=G
d=G
goto a
n:H=0
*_i32(a,uint32(c))=H
d=H
goto a
o:aj= *_i32(a,uint32(o)+40)
if uint64(base.I64_extend_i32_u(g-aj))<uint64(O){I=0
J=0
goto p
}
goto d
goto d
}
func Fn23388(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,c,h,i,j,k,l,n,o,p,b,d,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
_,_,_=r,x,z
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
c=g-32
m.G0=c
switch l2+4{case 0:goto e
case 1:goto f
default:case 3:goto g
}
*_i32(a,uint32(c))=l1
o=Fn22877(m,9236457,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
b:if l0==0{goto c
}
if b!=0{goto h
}
Fn22993(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:m.G0=c+32
return
d:base.Wasm_trap_unreachable()
for{}
e:l=Fn22877(m,8693865,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=l
goto b
g:j=Fn22877(m,9243949,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
goto b
f: *_i32(a,uint32(c)+16)=l1
h=Fn22877(m,9236432,c+16)
a=m.M
i=m.ExcPending
if i==0{b=h
goto b
}
a:return
h:d=1
*_i32(a,uint32(l0)+20)=d
q= *_i32(a,uint32(l0))
r=Fn22917(m,q,b,-1,d,-1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[122]))
if t!=0{goto i
}
j:B= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
i:u= *(*int32)(unsafe.Add(a,_consts[126]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=A-1
goto j
}
func Fn23432(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,q,c,r,b,f,j,g,d,h,s,e,t,u,k,v int32
var l,w,n,x,o,y,z,p,A int32
i=0
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l1)+44)
if r==i{goto a
}
f=l1
g=i
h=1
b=f
j=g
d=h
c: *_i32(a,uint32(b)+48)=j
s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=s|256
e= *_i32(a,uint32(b)+44)
if e==0{o=d
goto d
}
t= *_i32(a,uint32(e)+40)
if t!=0{k=9172934
goto e
}
u= *_i32(a,uint32(e)+52)
if u==0{f=e
g=b
h=d+1
b=f
j=g
d=h
goto c
}
k=9193385
e:v=int32(*_u8(a,uint32(b)))
l=(v+120)&255
if uint32(l)<=2{goto f
}
n=9248590
g: *_i32(a,uint32(c)+4)=n
*_i32(a,uint32(c))=k
Fn22913(m,l0,8912991,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
o=d+1
d:y=int32(*_u8(a,uint32(l1)+5))
if y&6!=0{goto a
}
z= *_i32(a,uint32(l0))
p= *_i32(a,uint32(z)+136)
if p<=0{goto a
}
if o<=p{goto a
}
Fn22913(m,l0,9196836,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a:m.G0=c+16
return
f:w= *_i32(a,uint32(l<<2)+uint32(_consts[131]))
n=w
goto g
b:return
}
func Fn23480(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,g,o,c,h,p,q,j,k,l,r,e,d,s,i,t int32
var u,v,b,f int32
_=t
n= *_i32(a,uint32(l0)+8)
if n==0{goto a
}
g=Fn23601(m,l0,l1,l2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if g==l2{goto a
}
if l1==0{goto c
}
c=l1
f:h= *_i32(a,uint32(c)+4)
if h&532480==0{goto d
}
if h&524288!=0{goto g
}
q=int32(*_u8(a,uint32(c)))
if q!=114{goto d
}
j=c+12
h:k= *_i32(a,uint32(j))
if k!=0{c=k
goto f
}
c:e=83
e:d= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(d)+112)
i= *_i32(a,uint32(d)+108)
if s<=i{goto i
}
*_i32(a,uint32(d)+108)=i+1
v= *_i32(a,uint32(d)+104)
b=v+i*20
f=0
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=g
*_u16(a,uint32(b)+2)=uint16(f)
*_u8(a,uint32(b))=uint8(e)
*_u8(a,uint32(b)+1)=uint8(f)
a:return
b:return
j:l=82
if h&4194304!=0{e=l
goto e
}
r=int32(*_u8(a,uint32(c)))
if r==176{e=l
goto e
}
goto c
d:goto j
g:p= *_i32(a,uint32(c)+20)
j=p+8
goto h
i:t=Fn23055(m,d,e,g,l2,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
}
func Fn23714(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,d int32
_,_=q,s
b= *_i32(a,uint32(l1)+52)
c=l1+60
if b!=c{goto e
}
f:Fn23761(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
*_i32(a,uint32(l1)+40)=d
*_u16(a,uint32(l1)+44)=uint16(d)
return
e:if l0==0{goto c
}
e= *_i32(a,uint32(l0)+356)
if uint32(e)<=uint32(b){goto d
}
f= *_i32(a,uint32(l0)+348)
if uint32(f)<=uint32(b){goto g
}
h= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(h){goto d
}
i= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=i
*_i32(a,uint32(l0)+336)=b
b:w=3
*_u16(a,uint32(l1)+48)=uint16(w)
*_i32(a,uint32(l1)+52)=c
goto f
c:if b==0{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[122]))
if l!=0{goto h
}
i:u= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d:j= *_i32(a,uint32(l0)+528)
if j==0{goto c
}
Fn22852(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
g:g= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=g
*_i32(a,uint32(l0)+344)=b
goto b
a:return
h:n= *(*int32)(unsafe.Add(a,_consts[126]))
o=m.T0[n].(func(*base.Module,int32)int32)(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=28166848
r= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=r-o
s=28166884
t= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=t-1
goto i
}
func Fn23765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,s,t,u,j,v,w,f,k,x,l,y,z,n int32
var A,g,h,o,p,B,C,D,E,F,G,H,i,q,r,e int32
c=0
d= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(d))
s=int32(*_u8(a,uint32(l1)))
switch s-168{case 0,2:goto b
default:}
z=int32(*_u8(a,uint32(b)+56))
if z&8==0{e=c
goto a
}
n=int32(*_u16(a,uint32(b)+52))
if n==0{e=c
goto a
}
A= *_i32(a,uint32(d)+4)
g=8
h=c
o=n
p=c
c:B= *_i32(a,uint32(b)+4)
C=int32(*_u16(a,uint32(B+h)))
if C==65534{goto d
}
i=o
e:q=p+1
if uint32(q)<uint32(i){g=g+16
h=h+2
o=i
p=q
goto c
}
return 0
a:return e
b:t= *_i32(a,uint32(l1)+28)
u= *_i32(a,uint32(d)+4)
if t!=u{e=c
goto a
}
j=int32(*_u16(a,uint32(b)+52))
if j!=0{goto f
}
g:y=1
*_u8(a,uint32(d)+9)=uint8(y)
return 2
f:v= *_i32(a,uint32(b)+4)
w=int32(*_u16(a,uint32(l1)+32))
f=v
k=j
h:x=int32(*_u16(a,uint32(f)))
if x==w{e=c
goto a
}
l=k-1
if l!=0{f=f+2
k=l
goto h
}
goto g
i:r=1
*_u8(a,uint32(d)+8)=uint8(r)
e=r
goto a
d:D= *_i32(a,uint32(b)+40)
E= *_i32(a,uint32(D+g))
F=Fn23652(m,0,l1,E,A)
a=m.M
G=m.ExcPending
if G!=0{goto j
}
if F==0{goto i
}
H=int32(*_u16(a,uint32(b)+52))
i=H
goto e
j:return 0
}
func Fn23821(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,p,q,b int64
var r,f,c,h,s,t,l,d,u,v,w,x,i,e,n,o int32
var y,z,A,B,g,C int32
var j float64
_=x
k=0
r=m.G0
f=r-16
m.G0=f
c= *_i32(a,uint32(l2))
h=int32(*_u16(a,uint32(c)+16))
if h&36!=0{goto d
}
if h&8!=0{goto e
}
if h&18==0{b=k
goto a
}
s= *_i32(a,uint32(c)+8)
if s==0{b=k
goto a
}
t=m.G0
l=16
d=t-l
m.G0=d
*_i64(a,uint32(d)+8)=0
u= *_i32(a,uint32(c)+8)
v= *_i32(a,uint32(c)+12)
w=int32(*_u8(a,uint32(c)+18))
x=Fn23037(m,u,d+8,v,w)
a=m.M
q= *_i64(a,uint32(d)+8)
m.G0=d+l
b=q
a:i=0
e= *_i32(a,uint32(l2)+4)
if e==i{g=i
goto b
}
n=int32(*_u16(a,uint32(e)+16))
o=514
if n&o!=o{goto c
}
y=int32(*_u8(a,uint32(e)+18))
if y!=1{goto c
}
z= *_i32(a,uint32(e)+8)
g=z
b: *_i32(a,uint32(f))=g
Fn22847(m,base.I32_wrap_i64(b),8635152,f)
a=m.M
C=m.ExcPending
if C!=0{goto f
}
m.G0=f+16
return
d:p= *_i64(a,uint32(c))
b=p
goto a
e:j= *_f64(a,uint32(c))
if base.F64_lt(j,float64(-9.223372036854775e+18))!=0{goto g
}
if base.F64_gt(j,float64(9.223372036854775e+18))!=0{goto h
}
b=base.I64_trunc_sat_f64_s(j)
goto a
g:b=int64(-9223372036854775807-1)
goto a
h:b=9223372036854775807
goto a
c:if n&1!=0{g=i
goto b
}
A=Fn22866(m,e,1)
a=m.M
B=m.ExcPending
if B==0{g=A
goto b
}
f:return
}
func Fn23863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,e,l,c,s,i,d,n,t,j,o,f,u,k,g,v int32
var h,p,w,x,y,z,b,q,A int32
r=int32(*_u16(a,uint32(l1)+6))
if r&1056!=0{goto b
}
e= *_i32(a,uint32(l1)+24)
if e==0{goto c
}
l= *_i32(a,uint32(e))
if 0<l{goto d
}
e:Fn23699(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto f
}
return 0
b:return 1
c:return 2
d:c= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(c)+12)
i=0
d=l
g:n=e+8+i*48
t= *_i32(a,uint32(n)+8)
if t!=s{b=d
goto a
}
j= *_i32(a,uint32(n))
if j==0{b=d
goto a
}
o= *_i32(a,uint32(l0))
f= *_i32(a,uint32(o)+280)
if f==0{b=d
goto a
}
u= *_i32(a,uint32(f))
if j==u{goto h
}
k=f
i:g= *_i32(a,uint32(k)+12)
if g==0{b=d
goto a
}
v= *_i32(a,uint32(g))
if v!=j{k=g
goto i
}
h=g
p=k+12
j:if c==0{b=d
goto a
}
w= *_i32(a,uint32(h)+12)
*_i32(a,uint32(p))=w
x= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=x+1
y= *_i32(a,uint32(c))
*_i32(a,uint32(h)+12)=y
*_i32(a,uint32(c))=h
z= *_i32(a,uint32(e))
b=z
a:q=i+1
if q<b{i=q
d=b
goto g
}
goto e
h:h=f
p=o+280
goto j
f:return 0
}
func Fn24118(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,F,G,p,H,I,q,J,K,g,L,N,O,P,e,Q int32
var b,R,S,T,r,s,t,h,u,U,v,i,V,W,X,f int32
var w,j,x,y,z,Y,Z,k,l,n,A,B,aa,c,ab,o int32
var ac,ad,ae,d,af,C int32
var D int64
E= *_i32(a,uint32(l1)+4)
if E==0{goto a
}
F= *_i32(a,uint32(l0)+44)
if F!=0{goto a
}
base.MemoryFill(m,l2,int32(0),int32(104))
*_i32(a,uint32(l2))=l1
G= *_i32(a,uint32(l1)+4)
p=1
*_i32(a,uint32(l2)+8)=G-p
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+68)
if I==p{goto f
}
q=15708
g: *_i32(a,uint32(l2)+36)=q
h:Fn24085(m,l0,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(l0)+44)
if K!=0{goto a
}
g= *_i32(a,uint32(l2)+12)
if g==0{goto a
}
L= *_i32(a,uint32(g)+4)
if L==4{goto h
}
*_i64(a,uint32(l2)+24)=4
N= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l2)+48)=N+1
Fn24104(m,l0,l2,0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=m.G0
e=P-16
m.G0=e
Q= *_i32(a,uint32(l0)+44)
if Q==0{goto i
}
j:m.G0=e+16
ab= *_i32(a,uint32(l2))
o= *_i32(a,uint32(ab)+32)
if o<=0{goto a
}
ac= *_i32(a,uint32(l0)+44)
if ac!=0{goto a
}
ad=Fn22857(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{goto k
}
l: *_i32(a,uint32(l0)+44)=7
return
a:return
f:q=15707
goto g
b:return
i:b= *_i32(a,uint32(l2)+24)
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+68)
if S==1{goto m
}
W= *_i32(a,uint32(l2)+12)
X= *_i32(a,uint32(W))
f=X+b
w=int32(*_i8(a,uint32(f)))
j=w&255
if 0<=w{goto n
}
x=int32(*_i8(a,uint32(f)+1))
y=x&255
if 0<=x{goto o
}
z=int32(*_i8(a,uint32(f)+2))
if 0<=z{goto p
}
Y=Fn24086(m,f,e+8)
a=m.M
Z= *_i32(a,uint32(e)+8)
k=Y
l=Z&2147483647
d:n=l
A=k+b
q:B=1
*_i32(a,uint32(l2)+96)=int32(uint32(n)>>(uint(B)%32))
aa=n&B
*_u8(a,uint32(l2)+100)=uint8(aa)
c=A
c: *_i64(a,uint32(l2)+24)=base.I64_extend_i32_s(c)
goto j
m:T=0
*_u8(a,uint32(l2)+100)=uint8(T)
*_i32(a,uint32(l2)+96)=1
r= *_i32(a,uint32(l2)+52)
s= *_i32(a,uint32(l2)+12)
t= *_i32(a,uint32(s)+8)
if r<t{goto r
}
h=t
s:if h<=b{goto t
}
u= *_i32(a,uint32(s))
U=int32(*_u8(a,uint32(u+b)))
if U!=0{goto u
}
v=1
*_u8(a,uint32(l2)+100)=uint8(v)
i=b+v
if h<=i{goto e
}
V=int32(*_u8(a,uint32(i+u)))
if V!=0{goto e
}
*_i32(a,uint32(l2)+96)=1
c=b+2
goto c
r:h=r
goto s
t:c=b
goto c
u:c=b
goto c
e: *_i32(a,uint32(l2)+96)=0
c=i
goto c
n:n=j
A=b+1
goto q
o:k=2
l=j<<7&16256|y
goto d
p:k=3
l=y<<7&16256|j<<14&2080768|z
goto d
v:C=base.I32_wrap_i64(D)
if C!=0{goto w
}
x: *_i32(a,uint32(d))=1
*_i32(a,uint32(d)+4)=o
*_i32(a,uint32(l2)+32)=d
goto a
k:D=base.I64_extend_i32_u(o+1)<<2+8
d=Fn22859(m,D)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if d!=0{goto v
}
goto l
w:base.MemoryFill(m,d,int32(0),C)
goto x
}
func Fn24332(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,w,x,g,i,e,j,f,y,k,z,l,n,h,b int32
var o,p,q,A,r,B,C,D,E,d,s,c,t,F int32
var G int64
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
x= *_i32(a,uint32(l2)+8)
g=0
i=1
f:e=0
j=l1+192+g<<2
f= *_i32(a,uint32(j))
if f==e{c=e
goto a
}
if x!=0{h=f
goto c
}
y=int32(*_u8(a,uint32(f)+17))
if y&1==0{h=f
goto c
}
k=l1+g<<4+224
G= *_i64(a,uint32(k))
if G<=0{goto g
}
l=1
h:if l==0{c=e
goto a
}
n= *_i32(a,uint32(j))
if n==0{c=e
goto a
}
h=n
c:b=h
i:o=0
p=int32(*_u8(a,uint32(b)+17))
if p&2!=0{d=o
goto d
}
q= *_i32(a,uint32(b))
if p&1!=0{goto b
}
A=int32(*_u8(a,uint32(q)+4))
if A&64!=0{goto b
}
r= *_i32(a,uint32(b)+4)
if r==0{goto b
}
B=int32(*_u8(a,uint32(r)+17))
if B&1==0{d=o
goto d
}
b:C= *_i32(a,uint32(q)+24)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,b,l0,l2)
a=m.M
E=m.ExcPending
if E!=0{goto j
}
d=D
d:s= *_i32(a,uint32(b)+4)
if s==0{c=d
goto a
}
if d==0{b=s
goto i
}
c=d
a:t=0
if i&base.B2i32(c==t)!=0{g=1
i=t
goto f
}
F=m.G0
m.G0=F+32
return c
e:base.Wasm_trap_unreachable()
for{}
g:z= *_i32(a,uint32(k)+8)
l=base.B2i32(0<z)
goto h
j:return 0
}
func Fn24390(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,q,d,r,h,n,f,i,j,k,o,s,t,u,v,e int32
var g,b,w,p,x,y,z,A,B,c int32
l=0
q=m.G0
d=q-16
m.G0=d
r=int32(*_u8(a,uint32(l0)+17))
if r&1!=0{c=l
goto a
}
h= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(h)+88)
if n==0{goto e
}
f=h+40
i=1
j=n
f:k=0
o= *_i32(a,uint32(f-4))
if o==k{e=k
g=j
goto b
}
s= *_i32(a,uint32(f))
if s!=0{e=k
g=j
goto b
}
t=Fn24331(m,o,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *_i32(a,uint32(h)+88)
e=t
g=v
b:if uint32(g)<=uint32(i){b=e
goto d
}
if e==0{f=f+28
i=i+1
j=g
goto f
}
b=e
d:if l1==0{c=b
goto a
}
w=int32(*_u8(a,uint32(l1)+1075))
if w&64==0{c=b
goto a
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto g
}
if l0==0{c=b
goto a
}
h:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+8)
if z<=0{c=b
goto a
}
A= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(d)+4)=A
*_i32(a,uint32(d))=b
Fn24491(m,l1,l0,8572850,d)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
c=b
a:m.G0=d+16
return c
e:b=l
goto d
c:return 0
g:if l0==0{c=b
goto a
}
x= *_i32(a,uint32(p)+4)
if 0<x{goto h
}
c=b
goto a
}
func Fn24548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,o,b,i,j,k,e,p,q,l,r,g,f,s,t,u int32
var v,h,w,x,y,n,z,A,B,c int32
d=0
o=m.G0
b=o-2096
m.G0=b
if l1==d{c=d
goto a
}
i= *_i32(a,uint32(l0)+404)
if i==0{c=d
goto a
}
j=d
k=i
c:e=0
*_u8(a,uint32(b)+2080)=uint8(e)
*_u8(a,uint32(b)+32)=uint8(e)
*_u8(a,uint32(b)+30)=uint8(e)
*_u8(a,uint32(b)+13)=uint8(e)
p=j&254
*_u8(a,uint32(b)+12)=uint8(p)
*_i32(a,uint32(b)+8)=2048
*_i32(a,uint32(b)+4)=b+32
q= *_i32(a,uint32(l0)+408)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+4,q)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if l!=0{goto d
}
g=43
f= *_i32(a,uint32(b)+4)
s=int32(*_u8(a,uint32(f)))
if s==0{c=g
goto a
}
t=int32(*_u8(a,uint32(b)+30))
if t!=0{c=g
goto a
}
u=int32(*_u8(a,uint32(f)+2048))
if u!=0{c=g
goto a
}
v=int32(*_u8(a,uint32(b)+13))
if v!=0{goto e
}
h=9035553
f:w=Fn37997(m,f)
a=m.M
x=Fn37997(m,h)
a=m.M
y=int32(*_u8(a,uint32(b)+12))
n=Fn24547(m,l1,f,w,h,x,y&1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if n!=0{c=n
goto a
}
A= *_i32(a,uint32(l0)+404)
B=int32(*_u8(a,uint32(b)+12))
j=B
k=A
goto c
a:m.G0=b+2096
return c
b:return 0
d:if l==2{c=42
goto a
}
c=0
goto a
e:h=b+13
goto f
}
func Fn24701(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var q,r,s,f,e,t,g,b,h,u,i,v,j,k,w,l int32
var x,c,n,o,d,y int32
var p int64
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
f=2
if l1!=0{d=f
goto a
}
if l2!=0{d=f
goto a
}
e=0
t= *_i32(a,uint32(l0)+64)
if t==e{d=e
goto a
}
g= *_i32(a,uint32(l0)+4)
if g!=0{goto e
}
f:o=l0- -64
p=0
*_i64(a,uint32(o)+8)=p
*_i64(a,uint32(o))=p
d=0
a:y=m.G0
m.G0=y+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:b=g
h=e
g: *_i32(a,uint32(b)+100)=0
*_i64(a,uint32(b)+92)=0
u= *_i32(a,uint32(b)+12)
i=u<<1&4
v= *_i32(a,uint32(b)+72)
if uint32(v)<=uint32(i){goto c
}
j=2
k= *_i32(a,uint32(b)+24)
if k==0{c=j
goto b
}
w= *_i32(a,uint32(b)+32)
l=m.T0[k].(func(*base.Module,int32,int64,int32)int32)(m,w,0,0)
a=m.M
x=m.ExcPending
if x!=0{goto h
}
switch l+1{case 0:c=j
goto b
case 1:goto c
case 2,3:goto i
default:}
c=1
b: *_i32(a,uint32(b)+360)=1
n= *_i32(a,uint32(b)+4)
if n!=0{b=n
h=c
goto g
}
if c!=0{d=c
goto a
}
goto f
c: *_i64(a,uint32(b)+80)=0
*_i32(a,uint32(b)+76)=0
*_i32(a,uint32(b)+72)=i
c=h
goto b
i:c=l
goto b
h:return 0
}
func Fn25195(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var g,n,a,i,c,j,b,k,o,d,h,p,l,e int32
g=0
n=int32(*(*uint8)(unsafe.Add(f,uint32(l0))))
if 25<uint32((n&223-65)&255){e=g
goto a
}
a=2
f:i=l0+a
c=int32(*(*uint8)(unsafe.Add(f,uint32(i-1))))
if c==0{e=g
goto a
}
if uint32((c-48)&255)<10{goto c
}
if uint32((c&-33-65)&255)<26{goto c
}
j=c-43
if 3<uint32(j){goto d
}
if j==1{goto d
}
c:if a!=40{goto g
}
o=int32(*(*uint8)(unsafe.Add(f,uint32(l0)+40)))
d=40
h=o
b:if h!=58{e=g
goto a
}
p=int32(*(*uint8)(unsafe.Add(f,uint32(l0+d)+1)))
if l1&base.B2i32(p!=47)!=0{goto h
}
l=d
i:e=l
a:return e
d:d=a-1
h=c
goto b
g:b=int32(*(*uint8)(unsafe.Add(f,uint32(i))))
if b==0{e=g
goto a
}
if uint32((b-48)&255)<10{goto e
}
if uint32((b&-33-65)&255)<26{goto e
}
k=b-43
if 3<uint32(k){d=a
h=b
goto b
}
if k==1{d=a
h=b
goto b
}
e:a=a+2
goto f
h:l=0
goto i
}
func Fn25236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,b,k,l,n,c,d,o,p,q,r,s,e,t,u,f int32
var g,v,h,w,x,y,i,z int32
j=m.G0
b=j-80
m.G0=b
k= *_i32(a,uint32(l1)+4)
if k!=0{goto d
}
e: *_i32(a,uint32(l1)+4)=0
if l4!=0{goto f
}
g:v=int32(*_u8(a,uint32(l0)+1075))
if v&64==0{goto a
}
h= *_i32(a,uint32(l0)+2064)
if h!=0{goto h
}
i:x= *_i32(a,uint32(l1)+4)
if x!=0{goto j
}
i=9529276
k: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=l2
Fn24489(m,l0,8606821,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:m.G0=b+80
return
d:l= *_i32(a,uint32(l1))
n=0
*_u8(a,uint32(l))=uint8(n)
goto e
f:c=l4
d=9844351
l:o= *_i32(a,uint32(c)+4)
if o!=l3{f=d
goto c
}
Fn25264(m,c,b+32,46)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+20)=b+32
q=Fn25396(m,l1,8606821,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{f=9716809
goto c
}
s=int32(*_u8(a,uint32(l0)+1075))
if s&64==0{goto a
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto m
}
n:Fn24489(m,l0,8435932,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
c:g= *_i32(a,uint32(c)+28)
if g!=0{c=g
d=f
goto l
}
goto g
b:return
m:t= *_i32(a,uint32(e)+4)
if t<=0{goto a
}
goto n
h:w= *_i32(a,uint32(h)+4)
if w<=0{goto a
}
goto i
j:y= *_i32(a,uint32(l1))
i=y
goto k
}
func Fn25266(m*base.Module,l0 int32)int32{a:=m.M
var l,w,f,x,y,n,z,A,B,C,h,i,o,c,d,j int32
var D,p,q,r,s,t,E,F,G,H,u,k,g,I,J,K int32
var e,L,v,N,O,P,Q,b int32
l=0
w=m.G0
f=w-16
m.G0=f
x= *_i32(a,uint32(l0)+992)
if x==l{b=l
goto a
}
y=int32(*_u8(a,uint32(l0)+1075))
if y&64==0{goto b
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[132]))
if B<=0{goto b
}
g:Fn24497(m,l0,8735493,0)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
b:h=0
i=f+8
o=16401
*_u16(a,uint32(i)+4)=uint16(h)
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto c
}
d=int32(*_u16(a,uint32(c)+84))
if d==0{goto h
}
j=d<<1
i:D=int32(*_u16(a,uint32(j+(c+84))))
if o==D{goto c
}
p=j-2
if p!=0{j=p
goto i
}
if 14<uint32(d){goto c
}
q=d
j:r=1
*_u16(a,uint32(c+q<<(uint(r)%32))+86)=uint16(o)
*_i32(a,uint32(i))=c
s=d+r
*_u16(a,uint32(c)+84)=uint16(s)
*_u16(a,uint32(i)+4)=uint16(s)
c:t=0
E= *_i32(a,uint32(l0)+996)
F= *_i32(a,uint32(l0)+992)
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,t,t,E)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
u=f+8
k=int32(*_u16(a,uint32(u)+4))
if k==0{goto d
}
g= *_i32(a,uint32(u))
if g==0{goto d
}
I= *_i32(a,uint32(g))
if I!=764702{goto d
}
J=int32(*_u16(a,uint32(g)+84))
if uint32(J)<uint32(k){goto d
}
K=k-1
*_u16(a,uint32(g)+84)=uint16(K)
d:if G==0{b=h
goto a
}
e=42
L=int32(*_u8(a,uint32(l0)+1075))
if L&64==0{b=e
goto a
}
v= *_i32(a,uint32(l0)+2064)
if v!=0{goto k
}
P= *(*int32)(unsafe.Add(a,_consts[132]))
if P<=0{b=e
goto a
}
l:Fn24497(m,l0,8874304,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
b=e
a:m.G0=f+16
return b
f:z= *_i32(a,uint32(n)+4)
if z<=0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[132]))
if 0<A{goto g
}
goto b
e:return 0
h:q=h
goto j
k:N= *_i32(a,uint32(v)+4)
if N<=0{b=e
goto a
}
O= *(*int32)(unsafe.Add(a,_consts[132]))
if 0<O{goto l
}
b=e
goto a
}
func Fn25374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,d,r,g,c,s,t,e,u,v,w,h,x,y,z,A int32
var f,B,i,C,j,D,k,E,l,b,F,G,n,H int32
var o,I,J,p,K,L int64
_,_=u,B
q= *_i32(a,uint32(l0)+16)
d=Fn25192(m,q,8746260)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
*_i32(a,uint32(l4))=g
if d==g{goto d
}
c= *_i32(a,uint32(d)+56)
if c==0{b= -39
goto c
}
s= *_i32(a,uint32(c)+56)
if uint32(l3)<=uint32(s){goto b
}
t=m.G0
e=t-16
m.G0=e
*_i64(a,uint32(e)+8)=0
o=1000000000
u=Fn37745(m,0,o,e+8)
a=m.M
I= *_i64(a,uint32(e)+8)
J=base.I64_div_u_s(I,o)
m.G0=e+16
e:v=Fn25598(m,c,l3,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!= -37{goto b
}
h= *_i32(a,uint32(c)+76)
x= *_i32(a,uint32(h)+96)
if x==0{goto b
}
y=Fn25744(m,h,J)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto e
}
b:A=m.G0
f=A-16
m.G0=f
*_i64(a,uint32(f)+8)=0
p=1000000000
B=Fn37745(m,0,p,f+8)
a=m.M
K= *_i64(a,uint32(f)+8)
L=base.I64_div_u_s(K,p)
m.G0=f+16
f:i=Fn25599(m,c,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i== -37{goto g
}
l=i
h:b=l
c:if b== -37{goto i
}
n=0
*_i32(a,uint32(d)+44)=n
if b<n{goto j
}
*_i32(a,uint32(l4))=b
return 0
a:return 0
d:return 2
g:j= *_i32(a,uint32(c)+76)
D= *_i32(a,uint32(j)+96)
if D==0{b= -37
goto c
}
k=Fn25744(m,j,L)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k==0{goto f
}
l=k
goto h
i:F= *_i32(a,uint32(d)+52)
G= *_i32(a,uint32(F)+360)
*_i32(a,uint32(d)+44)=G&3
return 81
k:H=int32(*_u8(a,uint32(b)+uint32(_consts[133])))
return H
j:if 4294967265<uint32(b){goto k
}
return 79
}
func Fn25376(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,n,b,o,e,p,f,g,q,h,i,r,s,j,d int32
var t,u,k,v,w,x,y int32
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l0)+16)
b=Fn25192(m,n,8746260)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=Fn24524(m,l0,8398643)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f=2
if b==0{d=f
goto c
}
if e==0{d=f
goto c
}
e:g=Fn25364(m,l0,b,e,c+15)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
h= *_i32(a,uint32(b)+16)
*_u8(a,uint32(l1))=uint8(base.B2i32(h==0))
i=int32(*_u8(a,uint32(c)+15))
if g!=0{goto d
}
if h==0{goto d
}
if i&1==0{goto e
}
d:if i&1!=0{goto f
}
j=0
g: *_i32(a,uint32(b)+44)=j
d=g
c:t=int32(*_u8(a,uint32(l1)))
if t!=1{goto a
}
u=int32(*_u8(a,uint32(l0)+1075))
if u&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto h
}
x= *(*int32)(unsafe.Add(a,_consts[134]))
if x<=0{goto a
}
i:Fn24501(m,l0,8890301,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
a:m.G0=c+16
return d
b:return 0
f:r= *_i32(a,uint32(b)+52)
s= *_i32(a,uint32(r)+360)
j=s&3
goto g
h:v= *_i32(a,uint32(k)+4)
if v<=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[134]))
if 0<w{goto i
}
goto a
goto a
}
func Fn25497(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,p,q,i,j,r,k,b,s,t,u,l,n,v int32
var w,x,e,y,o,z,A,c int32
var d int64
f= *_i32(a,uint32(l0)+1532)
if l1!=0{goto e
}
f:h=0
p=int32(*_u8(a,uint32(l0)+1604))
if p&1!=0{c=h
goto a
}
q=int32(*_u8(a,uint32(l0)+1625))
if q!=0{c=h
goto a
}
i= *_i32(a,uint32(l0)+1520)
j=0
if base.B2i32(j<f)&base.B2i32(j<i)&base.B2i32(uint32(int32(uint32(f)>>1))<=uint32(i))==0{c=h
goto a
}
r= *_i32(a,uint32(l0)+1520)
k=l0+1332
b=Fn25565(m,k,96)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if b!=0{goto g
}
return-901
a:return c
c:c=0
goto a
g:d=0
*_i64(a,uint32(b)+85)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
e=0
*_u8(a,uint32(b)+16)=uint8(e)
*_i32(a,uint32(b)+12)=r
*_u16(a,uint32(b)+10)=uint16(e)
*_u8(a,uint32(b)+9)=uint8(e)
y=8
*_u8(a,uint32(b)+8)=uint8(y)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=4
o=Fn25482(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if o!=0{goto h
}
*_i32(a,uint32(l0)+1520)=0
goto c
d:t=int32(*_u8(a,uint32(l0)+1624))
if t&1!=0{goto c
}
*_i32(a,uint32(l0)+492)=15
u= *_i32(a,uint32(l0)+1500)
l=0
n=Fn25474(m,l0,u,3,l,l,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if n!=0{c=n
goto a
}
w=int32(*_u8(a,uint32(l0)+1624))
x=w|1
*_u8(a,uint32(l0)+1624)=uint8(x)
goto c
e:g= *_i32(a,uint32(l0)+1520)
if base.I64_extend_i32_s(f)<base.I64_extend_i32_s(g)+base.I64_extend_i32_u(l1){goto d
}
if l1^2147483647<g{goto d
}
*_i32(a,uint32(l0)+1520)=l1+g
goto f
b:return 0
h:Fn25566(m,k,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return o
}
func Fn26007(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,v,b,w,l,x,c,d,e,n,y,z,A,B,o,h int32
var p,f,g,q,C,D,r,i,s,t,u,j int32
k=0
v=m.G0
b=v-16
m.G0=b
if 32<uint32(l2){j=k
goto a
}
*_i32(a,uint32(l1))=0
if l2!=0{goto b
}
c:j=1
a:m.G0=b+16
return j
b:w= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+8)
c=l2
d=x
e=w
n=k
d:if d==0{goto e
}
h=e
f:p=8-d
if uint32(c)<uint32(p){goto g
}
f=p
h:g=f+d
*_i32(a,uint32(l0)+8)=g
q= -1
C= *_i32(a,uint32(l))
D=int32(*_u8(a,uint32(C+h-1)))
r=8
i=c-f
s=int32(int64(int32(int64(q<<(uint(f)%32))^int64(q))&int32(uint32(D)>>(uint(r-g)%32))<<(uint(i)%32))|int64(n))
*_i32(a,uint32(l1))=s
if g==r{goto i
}
u=g
j:if i!=0{c=i
d=u
e=h
n=s
goto d
}
goto c
e:y= *_i32(a,uint32(l)+4)
if e!=y{o=e+1
*_i32(a,uint32(l0)+4)=o
h=o
goto f
}
z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=A
Fn25952(m,z,9334695,b)
a=m.M
B=m.ExcPending
if B==0{j=0
goto a
}
return 0
g:f=c
goto h
i:t=0
*_i32(a,uint32(l0)+8)=t
u=t
goto j
}
func Fn26056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,j,k,l,b,g,d,v,e,w,n,x,y,o,z,A int32
var B,C,f,p,q,r,h,s,i,D,E,t,u int32
c=base.I32_div_s(int32(65536),l1)
if l0<=0{goto a
}
j=l2>>16
k=l0&3
l=0
if 4<=uint32(l0){goto b
}
p=l
q=l5
c:r=1
h=l4+(p<<(uint(r)%32)+j<<(uint(r)%32))
s=k
i=q
d:D=int32(*_u16(a,uint32(h)))
E=int32(uint32(c*D)>>16)
*_u8(a,uint32(i))=uint8(E)
t=1
u=s-t
if u!=0{h=h+2
s=u
i=i+t
goto d
}
a:return
b:b=l4+j<<1
g=l
e:d=g+l5
v=int32(*_u16(a,uint32(b)))
e=16
w=int32(uint32(c*v)>>(uint(e)%32))
*_u8(a,uint32(d))=uint8(w)
n=2
x=int32(*_u16(a,uint32(b+n)))
y=int32(uint32(c*x)>>(uint(e)%32))
*_u8(a,uint32(d+1))=uint8(y)
o=4
z=int32(*_u16(a,uint32(b+o)))
A=int32(uint32(c*z)>>(uint(e)%32))
*_u8(a,uint32(d+n))=uint8(A)
B=int32(*_u16(a,uint32(b+6)))
C=int32(uint32(c*B)>>(uint(e)%32))
*_u8(a,uint32(d+3))=uint8(C)
f=g+o
if l0&2147483644!=f{b=b+8
g=f
goto e
}
if k==0{goto a
}
p=f
q=f+l5
goto c
}
func Fn26070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,i,c,j,k,l,d int64
var n,b,e,o,p,q,f,A,r,s,t,u,B,v,w,C int32
var D,g,x,y,z,E,F int32
h=base.I64_extend_i32_s(l3)
if 2<=l2{n=1
i=base.I64_extend_i32_s(l4)
b=l3
c=h
e=0
for{o=l0+e
j=16
p=l1+base.I32_wrap_i64(int64(uint64(c)>>(uint(j)%64)))
q=int32(*_u8(a,uint32(p)))
f=1
A=int32(*_u8(a,uint32(p+f)))
r=9
s=127
t= -64
u=7
B=q+int32(uint32((A-q)*(int32(uint32(b)>>(uint(r)%32))&s)-t)>>(uint(u)%32))
*_u8(a,uint32(o))=uint8(B)
k=c+i
v=l1+base.I32_wrap_i64(int64(uint64(k)>>(uint(j)%64)))
w=int32(*_u8(a,uint32(v)))
C=int32(*_u8(a,uint32(v+f)))
D=w+int32(uint32((C-w)*(int32(uint32(b+l4)>>(uint(r)%32))&s)-t)>>(uint(u)%32))
*_u8(a,uint32(o+f))=uint8(D)
l=k+i
g=e+2
if g<l2-n{b=b+l4<<(uint(n)%32)
c=l
e=g
continue
}
break
break
}
x=l0+g
d=l
}else{x=l0
d=h
}
if l2&1!=0{y=l1+base.I32_wrap_i64(int64(uint64(d)>>16))
z=int32(*_u8(a,uint32(y)))
E=int32(*_u8(a,uint32(y+1)))
F=z+int32(uint32((E-z)*(int32(uint32(base.I32_wrap_i64(d))>>9)&127)- -64)>>7)
*_u8(a,uint32(x))=uint8(F)
}else{}
return
}
func Fn26122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){n:=m.M
var c,o,p,q,d,e,f,a,g,h,i,r,s,j,b,k int32
var w,x,t,u,l,v int32
c=0
if c<l7{o=l7
}else{o=c
}
p=0
if p<l8{q=l8
}else{q=p
}
d=l2
e=l0+l1*-3
f=c
for{if f!=o{a=0
g=l5
h=l5
for{if a==q{break
}
r=4
s=0
j=s
b=s
k=e+h>>(uint(r)%32)*l1
for{if base.B2i32(b==16)==0{w=int32(*(*int16)(unsafe.Add(n,uint32(b+(l4+g&15<<(uint(r)%32))))))
x=int32(*(*uint8)(unsafe.Add(n,uint32(k))))
j=w*x+j
b=b+2
k=l1+k
continue
}
break
break
}
t=(j- -64)>>7
u=0
if u<t{l=t
}else{l=u
}
if 255<=l{v=255
}else{v=l
}
*(*uint8)(unsafe.Add(n,uint32(d+l3*a)))=uint8(v)
a=a+1
g=l6+g
h=l6+h
continue
break
}
i=1
d=d+i
e=e+i
f=f+i
continue
}
break
break
}
return
}
func Fn26159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,t,c,d,e,u,v,w,x,f,g,h,y,z,i,j int32
var k,A,B,l,n,o,G,C,D,E,p,q,r,H,F,s int32
var I,J,K,L int32
b=Fn26111(m,8,l1*l6)
a=m.M
if l1<l2{t=l2
}else{t=l1
}
c=Fn26111(m,8,t)
a=m.M
d=Fn26111(m,8,l1)
a=m.M
e=Fn26111(m,8,l5)
a=m.M
u=0
v=base.B2i32(b!=0)&base.B2i32(c!=0)&base.B2i32(d!=0)&base.B2i32(e!=u)
if v==u{}else{w=0
if w<l1{x=l1
}else{x=w
}
f=l0
g=x
h=b
for{if g==0{break
}
Fn26160(m,f,l2,h,l6,c)
a=m.M
f=f+l3
g=g-1
h=l6+h
continue
break
}
y=0
if y<l6{z=l6
}else{z=y
}
i=z
j=l4
k=b
for{if i==0{break
}
A=0
if A<l1{B=l1
}else{B=A
}
l=k
n=B
o=d
for{if n!=0{G=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(o))=uint8(G)
C=1
l=l+l6
n=n-C
o=o+C
continue
}
break
break
}
Fn26160(m,d,l1,e,l5,c)
a=m.M
D=0
if D<l5{E=l5
}else{E=D
}
p=j
q=E
r=e
for{if q!=0{H=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(p))=uint8(H)
F=1
p=p+l7
q=q-F
r=r+F
continue
}
break
break
}
s=1
i=i-s
j=j+s
k=k+s
continue
break
}
}
if b!=0{I= *_i32(a,uint32(b-4))
Fn38023(m,I)
a=m.M
}else{}
if c!=0{J= *_i32(a,uint32(c-4))
Fn38023(m,J)
a=m.M
}else{}
if d!=0{K= *_i32(a,uint32(d-4))
Fn38023(m,K)
a=m.M
}else{}
if e!=0{L= *_i32(a,uint32(e-4))
Fn38023(m,L)
a=m.M
}else{}
return v
}
func Fn26771(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,x,b,j,g,c,k,l,y,n,o,d,h,e,p,q int32
var r,s,z,t,u,i,v,w,A int32
f=0
x=m.G0
b=x-32
j=int32(*_u8(a,uint32(l0-1)))
*_u8(a,uint32(b)+1)=uint8(j)
*_u8(a,uint32(b))=uint8(j)
if f<l1{g=l1
}else{g=f
}
c=f
for{if c==g{break
}
A=int32(*_u8(a,uint32(l0+c)))
*_u8(a,uint32(c+b+2))=uint8(A)
c=c+1
continue
break
}
k=2
l=l0-1
y=int32(*_u8(a,uint32(l+l1)))
*_u8(a,uint32(l1+b+k))=uint8(y)
n=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0-k))=uint8(n)
o=n
d=b|3
h=g
e=l
for{if h==0{break
}
p=1
q=int32(*_u8(a,uint32(d-p)))
*_u8(a,uint32(e+p))=uint8(q)
r=255
s=int32(*_u8(a,uint32(d-2)))
z=int32(*_u8(a,uint32(d)))
t=((q+s)*9-(z+o&r)+8)>>4
u=0
if u<t{i=t
}else{i=u
}
if 255<=i{v=r
}else{v=i
}
*_u8(a,uint32(e))=uint8(v)
w=1
o=s
d=d+w
h=h-w
e=e+2
continue
break
}
return
}
func Fn26823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,d,ak,w,E,F,x,G,o,H,h,I,i,J,p,K int32
var y,L,N,O,b,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,al,e,f,z,q,r,s,t,A,u int32
var v,j,k,ag,ah,B,C,c,D,g,l,am,ai,an,ao,ap int32
var aj,aq,ar int32
n=0
b:if n==4{return
}
d=int32(*_u8(a,uint32(l3)))
ak=int32(*_u8(a,uint32(l2)))
w=n+(l0-l1<<2)
E=int32(*_u8(a,uint32(w)))
F=l1+w
x=int32(*_u8(a,uint32(F)))
G=l1+F
o=int32(*_u8(a,uint32(G)))
H=l1+G
h=int32(*_u8(a,uint32(H)))
I=l1+H
i=int32(*_u8(a,uint32(I)))
J=l1+I
p=int32(*_u8(a,uint32(J)))
K=l1+J
y=int32(*_u8(a,uint32(K)))
L=l1+K
N=int32(*_u8(a,uint32(L)))
O=o-p
b=31
P=O>>(uint(b)%32)
Q=1
R=h-i
S=R>>(uint(b)%32)
T=E-x
U=T>>(uint(b)%32)
V=x-o
W=V>>(uint(b)%32)
X=o-h
Y=X>>(uint(b)%32)
Z=p-i
aa=Z>>(uint(b)%32)
ab=y-p
ac=ab>>(uint(b)%32)
ad=N-y
ae=ad>>(uint(b)%32)
af=0-base.B2i32(uint32(int32(uint32(O^P-P)>>(uint(Q)%32))+(R^S-S)<<(uint(Q)%32))<=uint32(ak))&(base.B2i32(uint32(T^U-U)<=uint32(d))&base.B2i32(uint32(V^W-W)<=uint32(d))&base.B2i32(uint32(X^Y-Y)<=uint32(d))&base.B2i32(uint32(Z^aa-aa)<=uint32(d))&base.B2i32(uint32(ab^ac-ac)<=uint32(d))&base.B2i32(uint32(ad^ae-ae)<=uint32(d)))
al=int32(*_u8(a,uint32(l4)))
e=1
f=3
z=L+l1*-6
q=l1+z
r=l1+q
s=l1+r
t=l1+s
A=l1+t
if af==0{goto a
}
if 0-base.B2i32(uint32(o-h+e)<uint32(f))&base.B2i32(uint32(p-i+e)<uint32(f))&base.B2i32(uint32(x-h+e)<uint32(f))&base.B2i32(uint32(y-i+e)<uint32(f))&base.B2i32(uint32(E-h+e)<uint32(f))&base.B2i32(uint32(N-i+e)<uint32(f))==0{goto a
}
u=int32(*_u8(a,uint32(l1+A)))
v=int32(*_u8(a,uint32(A)))
j=int32(*_u8(a,uint32(t)))
k=int32(*_u8(a,uint32(s)))
ag=int32(*_u8(a,uint32(r)))
ah=4
B=ag+ah
C=int32(*_u8(a,uint32(w)))
c=3
D=int32(*_u8(a,uint32(z)))
g=1
l=int32(*_u8(a,uint32(q)))
am=int32(uint32(k+(B+C*c+D<<(uint(g)%32)+l))>>(uint(c)%32))
*_u8(a,uint32(z))=uint8(am)
ai=B+D
an=int32(uint32(j+(k+(ai+(l+C)<<(uint(g)%32))))>>(uint(c)%32))
*_u8(a,uint32(q))=uint8(an)
ao=int32(uint32(v+(j+(l+(D+(k+C))+ag<<(uint(g)%32)))+ah)>>(uint(c)%32))
*_u8(a,uint32(r))=uint8(ao)
ap=int32(uint32(u+(v+(j+(l+ai+k<<(uint(g)%32)))))>>(uint(c)%32))
*_u8(a,uint32(s))=uint8(ap)
aj=k+B
aq=int32(uint32(v+(l+aj)+(j+u)<<(uint(g)%32))>>(uint(c)%32))
*_u8(a,uint32(t))=uint8(aq)
ar=int32(uint32(u+(j+aj)+(u+v)<<(uint(g)%32))>>(uint(c)%32))
*_u8(a,uint32(A))=uint8(ar)
c:n=n+1
goto b
a:Fn26811(m,af,al,q,r,s,t)
a=m.M
goto c
}
func Fn27213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var e,f,g,h,x,y,i,p,q,j,k,b,c,d,r,z int32
var A,l,s,t,B,C,n,u,v,o,w int32
if l7==1{e=l0
f=l2
g=l4
h=l6
for{if h==0{break
}
x= *_i32(a,uint32(e))
y= *_i32(a,uint32(f))
i=(x*23+y*22+16)>>5
if i<l9{p=i
}else{p=l9
}
if i<l8{q=l8
}else{q=p
}
*_i32(a,uint32(g))=q
j=4
e=e+j
f=f+j
g=g+j
h=h-1
continue
break
}
}else{if l6==0{}else{k=2
b=l0
c=l2
d=l4
r=l6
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
B= *_i32(a,uint32(b+l1<<(uint(k)%32)))
C= *_i32(a,uint32(c+l3<<(uint(k)%32)))
n=(B*17+C*27+16)>>5
if n<l9{u=n
}else{u=l9
}
if n<l8{v=l8
}else{v=u
}
*_i32(a,uint32(d+l5<<(uint(k)%32)))=v
o=4
w=r-1
if w!=0{b=b+o
c=c+o
d=d+o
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
func Fn27264(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,e,u,T,U,V,v,b,W,c,w,X,i,j,k,Y int32
var x,y,l,z,A,Z,B,n,aa,C,D,E,F,ab,ac,G int32
var H,o,ad,ae,I,p,J,q,f,r,K,g,L,N,d,h int32
var s,O,P,af,Q,ag,ah,ai,t,aj,R int32
S=m.G0
e=S-592
m.G0=e
u=e+4
base.MemoryCopy(m,u,l0+1076,int32(588))
T= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+36)=T
U=Fn27249(m,l0,u)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
v=1
b= *_i32(a,uint32(l0)+2824)
W= *_i32(a,uint32(b)+208)
if W!=v{t=v
goto a
}
c= *_i32(a,uint32(b))
w=0
*_i32(a,uint32(b)+uint32(_consts[135]))=w
X=Fn29128(m,b,c+259776)
a=m.M
if X==w{goto d
}
i= *_i32(a,uint32(c)+uint32(_consts[136]))
j=1
k= *_i32(a,uint32(b)+228)
Y= *_i32(a,uint32(k)+uint32(_consts[137]))
x= -1
y= *_i32(a,uint32(k)+uint32(_consts[138]))
l= *_i32(a,uint32(y)+36)
z=int32(int64(x<<(uint(l)%32))^int64(x))
A=((Y+z)>>(uint(l)%32)+j)>>(uint(j)%32)
Z= *_i32(a,uint32(k)+uint32(_consts[139]))
B=(Z+z)>>(uint(l)%32)
if A<B{goto e
}
n=B
f:aa=int32(*_u8(a,uint32(y)+28))
C= *_i32(a,uint32(c)+uint32(_consts[140]))
D= *_i32(a,uint32(c)+uint32(_consts[141]))
if C<D{goto g
}
E=D
h:F=base.B2i32(aa==12)&base.B2i32(480<E)<<2
ab= *_i32(a,uint32(F)+uint32(_consts[142]))
ac= *_i32(a,uint32(F)+uint32(_consts[143]))
G=base.I32_div_s(n+ab,ac)
if G<=1{goto i
}
H=G
j:o=base.I32_div_s(i,H)
ad= *_i32(a,uint32(c)+uint32(_consts[144]))
if ad<=0{goto k
}
l:if o<4{goto m
}
I=o
n:p=I
o:J=1
if p<=J{goto p
}
q=p
q:if 4<=q{goto r
}
f=q
s:r= *_i32(a,uint32(b)+208)
if f<r{goto t
}
K=r
u:if r==1{goto v
}
g=K
w:if 2<=g{goto x
}
y:d=g
z:if d<2{t=d
goto a
}
h=4
s=1
A:if d==s{t=d
goto a
}
O= *_i32(a,uint32(l0)+2824)
P=Fn27230(m,O,h+O,l0+46164,l0+1696,0,-1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if P!=0{R=P
goto c
}
Q= *_i32(a,uint32(l0)+2824)
ag= *_i32(a,uint32(Q+h))
ah= *_i32(a,uint32(Q)+uint32(_consts[145]))
ai= *_i32(a,uint32(ah))
*_i32(a,uint32(ag)+uint32(_consts[146]))=ai
h=h+4
s=s+1
goto A
b:return 0
c:m.G0=e+592
return R
a:aj= *_i32(a,uint32(l0)+2824)
*_i32(a,uint32(aj)+208)=t
R=U
goto c
d:d=1
goto z
e:n=A
goto f
g:E=C
goto h
i:H=j
goto j
k:ae= *_i32(a,uint32(c)+uint32(_consts[147]))
if ae<=0{p=o
goto o
}
goto l
m:I=1
goto n
p:q=J
goto q
r:f=4
goto s
t:K=f
goto u
v:g=f
goto w
x:L=g*n
if L<i{goto B
}
N=i
C: *_i32(a,uint32(b)+uint32(_consts[135]))=N
goto y
B:N=L
goto C
}
func Fn27591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var A,B,C,k,l,D,e,n,o,p,b,c,f,d,g,h int32
var i,j,q,r,E,s,t,u,v,F,w,x,G,H,I,J int32
var K,L,N,O,y,P,z,Q,R int32
var S int64
A= *_i32(a,uint32(l1)+uint32(_consts[148]))
B= *_i32(a,uint32(l3)+16)
C= *_i32(a,uint32(A+B<<2))
*_i32(a,uint32(l2)+uint32(_consts[149]))=l2+l4&31+4484
*_i32(a,uint32(l2)+uint32(_consts[150]))=l5+C
k= *_i32(a,uint32(l1)+uint32(_consts[138]))
l=int32(*_u8(a,uint32(k)+28))
D=int32(*_u8(a,uint32(k)+77))
if D!=0{e=1
}else{e=3
}
n=0
if n<e{o=e
}else{o=n
}
p=l4&31
b=int32(*_u8(a,uint32(l)+uint32(_consts[151])))
c=int32(*_u8(a,uint32(l)+uint32(_consts[152])))
f=l0
d=l2+248
g=o
h=l2+4344
i=l0+96
j=l2+4332
for{if g!=0{q= *_i32(a,uint32(d-4))
r=int32(uint32(c)>>(uint(q)%32))
if r!=0{E= *_i32(a,uint32(j))
base.MemoryCopy(m,f,E+l5>>(uint(q)%32),r)
}else{}
s= *_i32(a,uint32(d))
t=int32(uint32(b)>>(uint(s)%32))
if t!=0{base.MemoryCopy(m,i,h+int32(uint32(p)>>(uint(s)%32)),t)
}else{}
f=f+c
d=d+1336
g=g-1
h=h+32
i=b+i
j=j+4
continue
}
break
break
}
u=0
v=base.B2i32(c==u)
if v==u{F= *_i32(a,uint32(l2)+uint32(_consts[153]))
base.MemoryCopy(m,l0+192,F+l5,c)
}else{}
w=0
x=base.B2i32(b==w)
if x==w{base.MemoryCopy(m,l0+224,l2+p+4444,b)
}else{}
if v==0{G= *_i32(a,uint32(l2)+uint32(_consts[150]))
base.MemoryCopy(m,l0+264,G,c)
}else{}
if x==0{H= *_i32(a,uint32(l2)+uint32(_consts[149]))
base.MemoryCopy(m,l0+296,H,b)
}else{}
S= *_i64(a,uint32(l2)+uint32(_consts[150]))
*_i64(a,uint32(l0)+256)=S
base.MemoryCopy(m,l0+328,l2+151592,int32(1432))
I= *_i32(a,uint32(l2)+uint32(_consts[154]))
*_i32(a,uint32(l0)+1760)=I
J= *_i32(a,uint32(l2)+uint32(_consts[155]))
base.MemoryCopy(m,l0+1764,J,int32(192))
K= *_i32(a,uint32(l1)+uint32(_consts[156]))
if K==1{base.MemoryCopy(m,l0+1960,l3+21296,int32(2464))
}else{}
base.MemoryCopy(m,l0+4424,l2+97212,int32(14872))
L= *_i32(a,uint32(l1)+uint32(_consts[157]))
N= *_i32(a,uint32(l1)+uint32(_consts[158]))
O=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
y=int32(*_u8(a,uint32(O)+uint32(_consts[152])))
P=base.I32_div_s(l4,y)
z=160
Q=base.I32_div_s(l5,y)
R= *_i32(a,uint32(L+N*P*z+Q*z)+4)
*_i32(a,uint32(l0)+uint32(_consts[160]))=R
return
}
func Fn27627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,c,i,j,k,l,b,n,g,o,p,q,D,r,E,d int32
var e,f,s,t,F,u,v,G,w,h,x,H,y,z,A,B int32
var I int32
C=m.G0
c=C-16
m.G0=c
i=31
j=l1>>(uint(i)%32)
k=j^ -1+(l1^j)
l=k>>3
if l!=0{b=base.I32_clz(l)^i
}else{b=0
}
if b!=0{n=int32(-2)<<(uint(b+2)%32)
}else{n=0
}
*_i32(a,uint32(c+12))=k+n
g= *_i32(a,uint32(c)+12)
o=int32(uint32(l1)>>31)
p=l2+54
q=2
Fn27472(m,l0+16,o,p,q)
a=m.M
D=int32(*_u8(a,uint32(l0)+48))
if D!=0{Fn27578(m,p,base.I32_extend8_s(o),q)
a=m.M
}else{}
r=11
Fn27472(m,l0+16,b,l2,r)
a=m.M
E=int32(*_u8(a,uint32(l0)+48))
if E!=0{Fn27578(m,l2,base.I32_extend8_s(b),r)
a=m.M
}else{}
d=g>>3
if b!=0{e=0
f=l2+78
for{if e==b{break
}
s=int32(uint32(d)>>(uint(e)%32))&1
t=2
Fn27472(m,l0+16,s,f,t)
a=m.M
F=int32(*_u8(a,uint32(l0)+48))
if F!=0{Fn27578(m,f,base.I32_extend8_s(s),t)
a=m.M
}else{}
e=e+1
f=f+6
continue
break
}
}else{u=l2+72
v=2
Fn27472(m,l0+16,d,u,v)
a=m.M
G=int32(*_u8(a,uint32(l0)+48))
if G!=0{Fn27578(m,u,base.I32_extend8_s(d),v)
a=m.M
}else{}
}
if l3<0{}else{w=int32(uint32(g)>>1)&3
if b!=0{h=l2+44
}else{h=l2+d*10+24
}
x=4
Fn27472(m,l0+16,w,h,x)
a=m.M
H=int32(*_u8(a,uint32(l0)+48))
if H!=0{Fn27578(m,h,base.I32_extend8_s(w),x)
a=m.M
}else{}
if l3==0{}else{y=g&1
if b!=0{z=66
}else{z=60
}
A=l2+z
B=2
Fn27472(m,l0+16,y,A,B)
a=m.M
I=int32(*_u8(a,uint32(l0)+48))
if I!=0{Fn27578(m,A,base.I32_extend8_s(y),B)
a=m.M
}else{}
}
}
m.G0=c+16
return
}
func Fn29361(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,j,k,l,n,c,o,p,d,q,e,f,r,g,s int32
var h int32
*_i32(a,uint32(l1)+uint32(_consts[161]))=2147483647
*_i64(a,uint32(l1)+uint32(_consts[162]))=0
b= *_i32(a,uint32(l0)+uint32(_consts[163]))
i=base.B2i32(b==1)
*_i32(a,uint32(l1)+uint32(_consts[164]))=i
j= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(l1)+uint32(_consts[166]))=j
k= *_i32(a,uint32(l0)+uint32(_consts[167]))
*_i32(a,uint32(l1)+uint32(_consts[168]))=k
if b==1{*_i32(a,uint32(l1)+uint32(_consts[169]))=1
c=0
}else{l= *_i32(a,uint32(l0)+uint32(_consts[170]))
*_i32(a,uint32(l1)+uint32(_consts[169]))=l
n= *_i32(a,uint32(l0)+uint32(_consts[171]))
c=n
}
*_i32(a,uint32(l1)+uint32(_consts[172]))=c
o= *_i32(a,uint32(l0)+uint32(_consts[173]))
*_i32(a,uint32(l1)+uint32(_consts[174]))=o
p= *_i32(a,uint32(l0)+uint32(_consts[175]))
*_i32(a,uint32(l1)+uint32(_consts[176]))=p
d=int32(*_u8(a,uint32(l0)+uint32(_consts[177])))
*_u8(a,uint32(l1)+uint32(_consts[178]))=uint8(d)
q=int32(*_u8(a,uint32(l0)+uint32(_consts[179])))
*_i32(a,uint32(l1)+uint32(_consts[180]))=q
e=2
if d==e{f=1
}else{f=e
}
r=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
if r!=0{g=0
}else{g=f
}
*_u8(a,uint32(l1)+uint32(_consts[182]))=uint8(g)
s= *_i32(a,uint32(l1)+uint32(_consts[183]))
if s==0{}else{h= *_i32(a,uint32(l1)+uint32(_consts[184]))
if h==0{}else{*_i64(a,uint32(h)+uint32(_consts[185]))=0
}
}
*_i32(a,uint32(l1)+uint32(_consts[183]))=0
return
}
func Fn29469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var k,g,l,h,n,o,p,q,r,i,s,t,b,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,d,V,e int32
var j,W,X,Y,Z,aa,ab,f,c int64
if l4|l5==0{goto f
}
g=l2
g:if l4!=0{goto b
}
if l5!=1{goto b
}
l= *_i32(a,uint32(l1)+uint32(_consts[189]))
h=l
h: *_i32(a,uint32(l1)+uint32(_consts[186]))=g
*_i32(a,uint32(l1)+uint32(_consts[189]))=h
c:n= *_i32(a,uint32(l1)+uint32(_consts[190]))
o= *_i32(a,uint32(l1)+uint32(_consts[191]))
p= *_i32(a,uint32(l1)+uint32(_consts[192]))
q= *_i32(a,uint32(l1)+uint32(_consts[193]))
if q<=0{goto i
}
r= *_i32(a,uint32(l1)+uint32(_consts[194]))
i=base.B2i32(0<r)
j:Fn26894(m,n+1228,l1+243744,l1+86288,l4,l4+1,l3,o,p,l1+581280,i)
a=m.M
s=m.ExcPending
if s!=0{goto k
}
t= *_i32(a,uint32(l1)+uint32(_consts[190]))
b=t+1228
u= *_i32(a,uint32(l1)+uint32(_consts[138]))
v=int32(*_u8(a,uint32(u)+76))
j=0
if v!=0{goto l
}
switch l4{case 0:goto m
case 1:goto n
case 2:goto o
default:f=j
}
d:c=f
a:d=l1+261992
V= *_i32(a,uint32(l1)+uint32(_consts[190]))
e=V+1228
switch l4-1{case 0:goto p
case 1:goto q
default:}
Fn26134(m,d,e,0)
a=m.M
e:return c
f:k= *_i32(a,uint32(l1)+uint32(_consts[186]))
g=k
goto g
b:switch l4-1{case 0:case 1:goto r
default:h=l2
goto h
}
*_i32(a,uint32(l1)+uint32(_consts[187]))=l2
goto c
r: *_i32(a,uint32(l1)+uint32(_consts[188]))=l2
goto c
i:i=0
goto j
k:return 0
l:switch l4{case 0:goto s
case 1:goto t
case 2:default:f=j
goto d
}
C= *_i32(a,uint32(l0)+48)
D= *_i32(a,uint32(l0)+36)
E= *_i32(a,uint32(b)+48)
F= *_i32(a,uint32(b)+36)
G= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(l0)+28)
Y=Fn28588(m,C,D,E,F,G,H)
a=m.M
c=Y
goto a
t:w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(b)+44)
z= *_i32(a,uint32(b)+36)
A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+28)
X=Fn28588(m,w,x,y,z,A,B)
a=m.M
c=X
goto a
s:W=Fn28590(m,l0,b)
a=m.M
c=W
goto a
o:P= *_i32(a,uint32(l0)+48)
Q= *_i32(a,uint32(l0)+36)
R= *_i32(a,uint32(b)+48)
S= *_i32(a,uint32(b)+36)
T= *_i32(a,uint32(l0)+20)
U= *_i32(a,uint32(l0)+28)
ab=Fn28580(m,P,Q,R,S,T,U)
a=m.M
f=ab
goto d
n:I= *_i32(a,uint32(l0)+44)
J= *_i32(a,uint32(l0)+36)
K= *_i32(a,uint32(b)+44)
L= *_i32(a,uint32(b)+36)
N= *_i32(a,uint32(l0)+20)
O= *_i32(a,uint32(l0)+28)
aa=Fn28580(m,I,J,K,L,N,O)
a=m.M
c=aa
goto a
m:Z=Fn28581(m,l0,b)
a=m.M
c=Z
goto a
q:Fn26136(m,d,e,0)
a=m.M
goto e
p:Fn26135(m,d,e,0)
a=m.M
goto e
}
func Fn29754(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,b,g,h,c,d,i,q,e,f,j,n,o,r int32
var p,s,t int64
k=1
if l2<=k{goto b
}
l=l2
c:b=1
g=l1
h=l0
d:if base.B2i32(b==l)==0{goto e
}
return
b:l=k
goto c
e:p= *_i64(a,uint32(l0+b<<3))
c=0
d=l0
i=l1
f:if c==b{goto a
}
s= *_i64(a,uint32(d))
if p<s{goto g
}
c=c+1
d=d+8
i=i+4
goto f
a:b=b+1
g=g+4
h=h+8
goto d
h: *_i32(a,uint32(i))=q
*_i64(a,uint32(d))=p
goto a
g:q= *_i32(a,uint32(l1+b<<2))
e=g
f=h
j=b
i:if j<=c{goto h
}
n=8
t= *_i64(a,uint32(f))
*_i64(a,uint32(f+n))=t
o=4
r= *_i32(a,uint32(e))
*_i32(a,uint32(e+o))=r
e=e-o
f=f-n
j=j-1
goto i
}
func Fn29797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int64{a:=m.M
var s,b,e,i,j,k,l,n,f,t,u,o,v,w,x,y int32
var p,d,z int32
var A,c,g,B,q,h,C,r int64
s= *_i32(a,uint32(l1)+uint32(_consts[195]))
b= *_i32(a,uint32(s))
e=l5-16
if e==0{goto b
}
j=e>>31
k=17
if 16<l5{goto c
}
l=1
d:n=(e^j-j)*k-k
f=l
e:t=int32(*_u8(a,uint32(b)+81))
*_u8(a,uint32(b)+81)=uint8(n)
u=int32(*_u8(a,uint32(b)+80))
if l2==1{goto f
}
o=f+2
g: *_u8(a,uint32(b)+80)=uint8(o)
if l6!=0{goto h
}
c=0
*_i64(a,uint32(l7)+8)=c
*_i64(a,uint32(l7))=c
*_i64(a,uint32(l7)+16)=c
*_i64(a,uint32(l7)+24)=c
x=1
*_u8(a,uint32(l7)+32)=uint8(x)
Fn29741(m,l1,l0,l7,9223372036854775807,c,l2,l4,l3)
a=m.M
y=m.ExcPending
if y!=0{goto i
}
p= *_i32(a,uint32(l1)+uint32(_consts[197]))
d= *_i32(a,uint32(l7))
if d==2147483647{goto a
}
g= *_i64(a,uint32(l7)+8)
if g==9223372036854775807{goto a
}
B= *_i64(a,uint32(l7)+16)
if B==9223372036854775807{goto a
}
if 0<=d{goto j
}
q=g<<7-(base.I64_extend_i32_s(p)*base.I64_extend_i32_u(0-d)+256)>>9
k: *_i64(a,uint32(l7)+16)=q
l:C= *_i64(a,uint32(l7)+16)
r=C
m: *_u8(a,uint32(b)+81)=uint8(t)
*_u8(a,uint32(b)+80)=uint8(u)
return r
b:i=0
n=i
f=i
goto e
c:l=2
goto d
f:o=f*3
goto g
h:v=int32(*_u8(a,uint32(l0)+uint32(_consts[196])))
A=Fn29785(m,l0+243744,l1,l2,l4,l3,0,v)
a=m.M
w=m.ExcPending
if w==0{r=A
goto m
}
i:return 0
a:z=0
*_u8(a,uint32(l7)+32)=uint8(z)
h=9223372036854775807
*_i64(a,uint32(l7)+24)=h
*_i64(a,uint32(l7)+16)=h
*_i64(a,uint32(l7)+8)=h
*_i64(a,uint32(l7))=2147483647
goto l
j:q=g<<7+(base.I64_extend_i32_s(p)*base.I64_extend_i32_u(d)+256)>>9
goto k
}
func Fn29799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,f,d,e,g,h,i,j,k,l,n,o,p,q,r,a int32
c=0
f=15
d=l2&f
e=l1&f
switch l3-6{case 0,1,2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
default:a=c
}
a:return a
c:q= *(*int32)(unsafe.Add(b,uint32(e<<2&48|d&12)+uint32(_consts[198])))
r=int32(*(*uint8)(unsafe.Add(b,uint32(l0+q))))
a=r
goto a
d:if(l1|l2)&15==0{goto h
}
if e!=0{goto b
}
if d==0{goto b
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+6)))
a=n
goto a
e:if(l1|l2)&15==0{goto i
}
if e!=0{a=c
goto a
}
if d==0{a=c
goto a
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
a=k
goto a
f:if(l1|l2)&15==0{goto j
}
if e==0{a=c
goto a
}
if d!=0{a=c
goto a
}
i=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
a=i
goto a
g:g=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
a=g
goto a
j:h=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
a=h
goto a
i:j=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
a=j
goto a
h:l=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+5)))
a=l
goto a
b:if e==0{goto k
}
if d==0{o=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+7)))
a=o
goto a
}
k:if e==0{a=c
goto a
}
if d==0{a=c
goto a
}
p=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
a=p
goto a
}
func Fn29907(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,j,k,l,n,o,p,q,c,r,s,d int32
var t,u int32
var b int64
e=int32(*_u8(a,uint32(l0+223)))
f=int32(*_u8(a,uint32(l0-25)))
g=int32(*_u8(a,uint32(l0+191)))
h=int32(*_u8(a,uint32(l0-26)))
i=int32(*_u8(a,uint32(l0+159)))
j=int32(*_u8(a,uint32(l0-27)))
k=int32(*_u8(a,uint32(l0+127)))
l=int32(*_u8(a,uint32(l0-28)))
n=int32(*_u8(a,uint32(l0+95)))
o=int32(*_u8(a,uint32(l0-29)))
p=int32(*_u8(a,uint32(l0+63)))
q=int32(*_u8(a,uint32(l0-30)))
c=31
r=int32(*_u8(a,uint32(l0+c)))
s=int32(*_u8(a,uint32(l0-c)))
d=32
t=int32(*_u8(a,uint32(l0-d)))
u=int32(*_u8(a,uint32(l0-1)))
b=base.I64_extend_i32_u(int32(uint32((e+(f+(g+(h+(i+(j+(k+(l+(n+(o+(p+(q+(r+(s+(t+u))))))))))))))+8)&65520)>>4))*72340172838076673
*_i64(a,uint32(l0+224))=b
*_i64(a,uint32(l0+192))=b
*_i64(a,uint32(l0+160))=b
*_i64(a,uint32(l0+128))=b
*_i64(a,uint32(l0+96))=b
*_i64(a,uint32(l0- -64))=b
*_i64(a,uint32(l0+d))=b
*_i64(a,uint32(l0))=b
return
}
func Fn29984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,D,i,g,j,k,l,n,o,p,E,q int32
var r,s,t,u,v,w,x,y,z,A,B,F,c,C int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{D=int32(*_u8(a,uint32(d)))
i=8
g=int32(uint32(D*19077)>>(uint(i)%32))
j=int32(*_u8(a,uint32(e)))
k=g+int32(uint32(j*33050)>>(uint(i)%32))
l=17685
n=k-l
if uint32(l)<=uint32(k){o=240
}else{o=0
}
if uint32(n)<16384{p=int32(uint32(n)>>6)
}else{p=o
}
E=p|15
*_u8(a,uint32(b+1))=uint8(E)
q=int32(*_u8(a,uint32(f)))
r=int32(uint32(q*26149)>>8)+g
s=14234
t=r-s
u=240
if uint32(s)<=uint32(r){v=u
}else{v=0
}
if uint32(t)<16384{w=int32(uint32(t)>>6)&u
}else{w=v
}
x=8
y=g-(int32(uint32(j*6419)>>(uint(x)%32))+int32(uint32(q*13320)>>(uint(x)%32)))
z=y+8708
if-8708<=y{A=240
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
F=w|int32(uint32(B)>>4)
*_u8(a,uint32(b))=uint8(F)
c=1
C=h-c
if C!=0{d=d+c
e=e+c
f=f+c
b=b+2
h=C
continue
}
break
break
}
}else{}
return
}
func Fn30023(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,x,t,b,l6,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,j,ae,l7,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,at,au,l8,av,aw,ax,ay,az,aA,aB,aC int32
var l9,aD,aE,aF,aG,aH,aI,ma,aJ,aK,aL,aM,mb,aN,aO,mc int32
var aP,aQ,md,aR,aS,aT,aU,me,aV,aW,mf,aX,aY,mg,aZ,a0 int32
var a1,a2,mh,a3,a4,mi,a5,a6,mj,a7,a8,a9,ba,mk,bb,bc int32
var ml,bd,be,u,c,mm,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,k,bK,mn,bL,bM,bN,bO,bP,bQ,bR,bS int32
var bT,bU,bV,bW,bX,bY,bZ,b0,mo,b1,b2,b3,b4,b5,b6,b7 int32
var b8,mp,b9,ca,cb,cc,cd,ce,mq,cf,cg,ch,ci,mr,cj,ck int32
var ms,cl,cm,mt,cn,co,cp,cq,mu,cr,cs,mv,ct,cu,mw,cv int32
var cw,cx,cy,mx,cz,cA,my,cB,cC,mz,cD,cE,cF,cG,mA,cH int32
var cI,mB,cJ,cK,d,mC,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da int32
var db,dc,dd,de,df,l,dg,mD,dh,di,dj,dk,dl,dm,dn,do int32
var dp,dq,dr,ds,dt,du,dv,dw,mE,dx,dy,dz,dA,dB,dC,dD int32
var dE,mF,dF,dG,dH,dI,dJ,dK,mG,dL,dM,dN,dO,mH,dP,dQ int32
var mI,dR,dS,mJ,dT,dU,dV,dW,mK,dX,dY,mL,dZ,d0,mM,d1 int32
var d2,d3,d4,mN,d5,d6,mO,d7,d8,mP,d9,ea,eb,ec,mQ,ed int32
var ee,mR,ef,eg,e,mS,eh,ei,ej,ek,el,em,en,eo,ep,eq int32
var er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var eH,eI,eJ,eK,eL,n,eM,mT,eN,eO,eP,eQ,eR,eS,eT,eU int32
var eV,eW,eX,eY,eZ,e0,e1,e2,mU,e3,e4,e5,e6,e7,e8,e9 int32
var fa,mV,fb,fc,fd,fe,ff,fg,mW,fh,fi,fj,fk,mX,fl,fm int32
var mY,fn,fo,mZ,fp,fq,fr,fs,m0,ft,fu,m1,fv,fw,m2,fx int32
var fy,fz,fA,m3,fB,fC,m4,fD,fE,m5,fF,fG,fH,fI,m6,fJ int32
var fK,m7,fL,fM,f,m8,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW int32
var fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc int32
var gd,ge,gf,gg,gh,o,gi,m9,gj,gk,gl,gm,gn,gp,gq,gr int32
var gs,gt,gu,gv,gw,gx,gy,gz,na,gA,gB,gC,gD,gE,gF,gG int32
var gH,nb,gI,gJ,gK,gL,gM,gN,nc,gO,gP,gQ,gR,nd,gS,gT int32
var ne,gU,gV,nf,gW,gX,gY,gZ,ng,g0,g1,nh,g2,g3,ni,g4 int32
var g5,g6,g7,nj,g8,g9,nk,ha,hb,nl,hc,hd,he,hf,nm,hg int32
var hh,nn,hi,hj,g,no,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht int32
var hu,hv,hw,hx,hy,hz,hA,hB,hC,hD,hE,hF,hG,hH,hI,hJ int32
var hK,hL,hM,hN,hO,p,hP,np,hQ,hR,hS,hT,hU,hV,hW,hX int32
var hY,hZ,h0,h1,h2,h3,h4,h5,nq,h6,h7,h8,h9,ia,ib,ic int32
var id,nr,ie,ig,ih,ii,ij,ik,ns,il,im,in,io,nt,ip,iq int32
var nu,ir,is,nv,it,iu,iv,iw,nw,ix,iy,nx,iz,iA,ny,iB int32
var iC,iD,iE,nz,iF,iG,nA,iH,iI,nB,iJ,iK,iL,iM,nC,iN int32
var iO,nD,iP,iQ,h,nE,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0 int32
var i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc,jd,je,jf,jg int32
var jh,ji,jj,jk,jl,q,jm,nF,jn,jo,jp,jq,jr,js,jt,ju int32
var jv,jw,jx,jy,jz,jA,jB,jC,nG,jD,jE,jF,jG,jH,jI,jJ int32
var jK,nH,jL,jM,jN,jO,jP,jQ,nI,jR,jS,jT,jU,nJ,jV,jW int32
var nK,jX,jY,nL,jZ,j0,j1,j2,nM,j3,j4,nN,j5,j6,nO,j7 int32
var j8,j9,ka,nP,kb,kc,nQ,kd,ke,nR,kf,kg,kh,ki,nS,kj int32
var kk,nT,kl,km,i,nU,kn,ko,kp,kq,kr,ks,kt,ku,kv,kw int32
var kx,ky,kz,kA,kB,kC,kD,kE,kF,kG,kH,kI,kJ,kK,kL,kM int32
var kN,kO,kP,kQ,kR,r,kS,nV,kT,kU,kV,kW,kX,kY,kZ,k0 int32
var k1,k2,k3,k4,k5,k6,k7,k8,nW,k9,la,lb,lc,ld,le,lf int32
var lg,nX,lh,li,lj,lk,ll,lm,nY,ln,lo,lp,lq,nZ,lr,ls int32
var n0,lt,lu,n1,lv,lw,lx,ly,n2,lz,lA,n3,lB,lC,n4,lD int32
var lE,lF,lG,n5,lH,lI,n6,lJ,lK,n7,lL,lM,lN,lO,n8,lP int32
var lQ,n9,lR,lS,lT,v,lU,w,lV,lW,lX,lY,lZ,l3,l4,l5 int32
s= -128
x=0
for{t=l0+s
b=t+128
l6=int32(*_u16(a,uint32(l2)+6))
y=int32(*_u8(a,uint32(b)+98))
z=int32(*_u8(a,uint32(b)+96))
A=y+z
B=int32(*_u8(a,uint32(b)+99))
C=int32(*_u8(a,uint32(b)+97))
D=B+C
E=A-D
F=int32(*_u8(a,uint32(b)+34))
G=int32(*_u8(a,uint32(b)+32))
H=F+G
I=int32(*_u8(a,uint32(b)+35))
J=int32(*_u8(a,uint32(b)+33))
K=I+J
L=H-K
N=E+L
O=int32(*_u8(a,uint32(b)+66))
P=int32(*_u8(a,uint32(b)+64))
Q=O+P
R=int32(*_u8(a,uint32(b)+67))
S=int32(*_u8(a,uint32(b)+65))
T=R+S
U=Q-T
V=int32(*_u8(a,uint32(b)+2))
W=int32(*_u8(a,uint32(b)))
X=V+W
Y=int32(*_u8(a,uint32(b)+3))
Z=int32(*_u8(a,uint32(b)+1))
aa=Y+Z
ab=X-aa
ac=U+ab
ad=N+ac
j=31
ae=ad>>(uint(j)%32)
l7=int32(*_u16(a,uint32(l2)+4))
af=z-y
ag=C-B
ah=af-ag
ai=G-F
aj=J-I
ak=ai-aj
al=ah+ak
am=P-O
an=S-R
ao=am-an
ap=W-V
aq=Z-Y
ar=ap-aq
as=ao+ar
at=al+as
au=at>>(uint(j)%32)
l8=int32(*_u16(a,uint32(l2)+2))
av=ag+af
aw=ai+aj
ax=av+aw
ay=an+am
az=aq+ap
aA=ay+az
aB=ax+aA
aC=aB>>(uint(j)%32)
l9=int32(*_u16(a,uint32(l2)))
aD=A+D
aE=K+H
aF=aD+aE
aG=Q+T
aH=X+aa
aI=aG+aH
ma=int32(*_u16(a,uint32(l2)+8))
aJ=aE-aD
aK=aH-aG
aL=aJ+aK
aM=aL>>(uint(j)%32)
mb=int32(*_u16(a,uint32(l2)+16))
aN=aK-aJ
aO=aN>>(uint(j)%32)
mc=int32(*_u16(a,uint32(l2)+24))
aP=aI-aF
aQ=aP>>(uint(j)%32)
md=int32(*_u16(a,uint32(l2)+10))
aR=aw-av
aS=az-ay
aT=aR+aS
aU=aT>>(uint(j)%32)
me=int32(*_u16(a,uint32(l2)+18))
aV=aS-aR
aW=aV>>(uint(j)%32)
mf=int32(*_u16(a,uint32(l2)+26))
aX=aA-ax
aY=aX>>(uint(j)%32)
mg=int32(*_u16(a,uint32(l2)+12))
aZ=ak-ah
a0=ar-ao
a1=aZ+a0
a2=a1>>(uint(j)%32)
mh=int32(*_u16(a,uint32(l2)+20))
a3=a0-aZ
a4=a3>>(uint(j)%32)
mi=int32(*_u16(a,uint32(l2)+28))
a5=as-al
a6=a5>>(uint(j)%32)
mj=int32(*_u16(a,uint32(l2)+14))
a7=L-E
a8=ab-U
a9=a7+a8
ba=a9>>(uint(j)%32)
mk=int32(*_u16(a,uint32(l2)+22))
bb=a8-a7
bc=bb>>(uint(j)%32)
ml=int32(*_u16(a,uint32(l2)+30))
bd=ac-N
be=bd>>(uint(j)%32)
u=l1+s
c=u+128
mm=int32(*_u16(a,uint32(l2)+6))
bf=int32(*_u8(a,uint32(c)+98))
bg=int32(*_u8(a,uint32(c)+96))
bh=bf+bg
bi=int32(*_u8(a,uint32(c)+99))
bj=int32(*_u8(a,uint32(c)+97))
bk=bi+bj
bl=bh-bk
bm=int32(*_u8(a,uint32(c)+34))
bn=int32(*_u8(a,uint32(c)+32))
bo=bm+bn
bp=int32(*_u8(a,uint32(c)+35))
bq=int32(*_u8(a,uint32(c)+33))
br=bp+bq
bs=bo-br
bt=bl+bs
bu=int32(*_u8(a,uint32(c)+66))
bv=int32(*_u8(a,uint32(c)+64))
bw=bu+bv
bx=int32(*_u8(a,uint32(c)+67))
by=int32(*_u8(a,uint32(c)+65))
bz=bx+by
bA=bw-bz
bB=int32(*_u8(a,uint32(c)+2))
bC=int32(*_u8(a,uint32(c)))
bD=bB+bC
bE=int32(*_u8(a,uint32(c)+3))
bF=int32(*_u8(a,uint32(c)+1))
bG=bE+bF
bH=bD-bG
bI=bA+bH
bJ=bt+bI
k=31
bK=bJ>>(uint(k)%32)
mn=int32(*_u16(a,uint32(l2)+4))
bL=bg-bf
bM=bj-bi
bN=bL-bM
bO=bn-bm
bP=bq-bp
bQ=bO-bP
bR=bN+bQ
bS=bv-bu
bT=by-bx
bU=bS-bT
bV=bC-bB
bW=bF-bE
bX=bV-bW
bY=bU+bX
bZ=bR+bY
b0=bZ>>(uint(k)%32)
mo=int32(*_u16(a,uint32(l2)+2))
b1=bM+bL
b2=bO+bP
b3=b1+b2
b4=bT+bS
b5=bW+bV
b6=b4+b5
b7=b3+b6
b8=b7>>(uint(k)%32)
mp=int32(*_u16(a,uint32(l2)))
b9=bh+bk
ca=br+bo
cb=b9+ca
cc=bw+bz
cd=bD+bG
ce=cc+cd
mq=int32(*_u16(a,uint32(l2)+8))
cf=ca-b9
cg=cd-cc
ch=cf+cg
ci=ch>>(uint(k)%32)
mr=int32(*_u16(a,uint32(l2)+16))
cj=cg-cf
ck=cj>>(uint(k)%32)
ms=int32(*_u16(a,uint32(l2)+24))
cl=ce-cb
cm=cl>>(uint(k)%32)
mt=int32(*_u16(a,uint32(l2)+10))
cn=b2-b1
co=b5-b4
cp=cn+co
cq=cp>>(uint(k)%32)
mu=int32(*_u16(a,uint32(l2)+18))
cr=co-cn
cs=cr>>(uint(k)%32)
mv=int32(*_u16(a,uint32(l2)+26))
ct=b6-b3
cu=ct>>(uint(k)%32)
mw=int32(*_u16(a,uint32(l2)+12))
cv=bQ-bN
cw=bX-bU
cx=cv+cw
cy=cx>>(uint(k)%32)
mx=int32(*_u16(a,uint32(l2)+20))
cz=cw-cv
cA=cz>>(uint(k)%32)
my=int32(*_u16(a,uint32(l2)+28))
cB=bY-bR
cC=cB>>(uint(k)%32)
mz=int32(*_u16(a,uint32(l2)+14))
cD=bs-bl
cE=bH-bA
cF=cD+cE
cG=cF>>(uint(k)%32)
mA=int32(*_u16(a,uint32(l2)+22))
cH=cE-cD
cI=cH>>(uint(k)%32)
mB=int32(*_u16(a,uint32(l2)+30))
cJ=bI-bt
cK=cJ>>(uint(k)%32)
d=t+132
mC=int32(*_u16(a,uint32(l2)+6))
cL=int32(*_u8(a,uint32(d)+98))
cM=int32(*_u8(a,uint32(d)+96))
cN=cL+cM
cO=int32(*_u8(a,uint32(d)+99))
cP=int32(*_u8(a,uint32(d)+97))
cQ=cO+cP
cR=cN-cQ
cS=int32(*_u8(a,uint32(d)+34))
cT=int32(*_u8(a,uint32(d)+32))
cU=cS+cT
cV=int32(*_u8(a,uint32(d)+35))
cW=int32(*_u8(a,uint32(d)+33))
cX=cV+cW
cY=cU-cX
cZ=cR+cY
c0=int32(*_u8(a,uint32(d)+66))
c1=int32(*_u8(a,uint32(d)+64))
c2=c0+c1
c3=int32(*_u8(a,uint32(d)+67))
c4=int32(*_u8(a,uint32(d)+65))
c5=c3+c4
c6=c2-c5
c7=int32(*_u8(a,uint32(d)+2))
c8=int32(*_u8(a,uint32(d)))
c9=c7+c8
da=int32(*_u8(a,uint32(d)+3))
db=int32(*_u8(a,uint32(d)+1))
dc=da+db
dd=c9-dc
de=c6+dd
df=cZ+de
l=31
dg=df>>(uint(l)%32)
mD=int32(*_u16(a,uint32(l2)+4))
dh=cM-cL
di=cP-cO
dj=dh-di
dk=cT-cS
dl=cW-cV
dm=dk-dl
dn=dj+dm
do=c1-c0
dp=c4-c3
dq=do-dp
dr=c8-c7
ds=db-da
dt=dr-ds
du=dq+dt
dv=dn+du
dw=dv>>(uint(l)%32)
mE=int32(*_u16(a,uint32(l2)+2))
dx=di+dh
dy=dk+dl
dz=dx+dy
dA=dp+do
dB=ds+dr
dC=dA+dB
dD=dz+dC
dE=dD>>(uint(l)%32)
mF=int32(*_u16(a,uint32(l2)))
dF=cN+cQ
dG=cX+cU
dH=dF+dG
dI=c2+c5
dJ=c9+dc
dK=dI+dJ
mG=int32(*_u16(a,uint32(l2)+8))
dL=dG-dF
dM=dJ-dI
dN=dL+dM
dO=dN>>(uint(l)%32)
mH=int32(*_u16(a,uint32(l2)+16))
dP=dM-dL
dQ=dP>>(uint(l)%32)
mI=int32(*_u16(a,uint32(l2)+24))
dR=dK-dH
dS=dR>>(uint(l)%32)
mJ=int32(*_u16(a,uint32(l2)+10))
dT=dy-dx
dU=dB-dA
dV=dT+dU
dW=dV>>(uint(l)%32)
mK=int32(*_u16(a,uint32(l2)+18))
dX=dU-dT
dY=dX>>(uint(l)%32)
mL=int32(*_u16(a,uint32(l2)+26))
dZ=dC-dz
d0=dZ>>(uint(l)%32)
mM=int32(*_u16(a,uint32(l2)+12))
d1=dm-dj
d2=dt-dq
d3=d1+d2
d4=d3>>(uint(l)%32)
mN=int32(*_u16(a,uint32(l2)+20))
d5=d2-d1
d6=d5>>(uint(l)%32)
mO=int32(*_u16(a,uint32(l2)+28))
d7=du-dn
d8=d7>>(uint(l)%32)
mP=int32(*_u16(a,uint32(l2)+14))
d9=cY-cR
ea=dd-c6
eb=d9+ea
ec=eb>>(uint(l)%32)
mQ=int32(*_u16(a,uint32(l2)+22))
ed=ea-d9
ee=ed>>(uint(l)%32)
mR=int32(*_u16(a,uint32(l2)+30))
ef=de-cZ
eg=ef>>(uint(l)%32)
e=u+132
mS=int32(*_u16(a,uint32(l2)+6))
eh=int32(*_u8(a,uint32(e)+98))
ei=int32(*_u8(a,uint32(e)+96))
ej=eh+ei
ek=int32(*_u8(a,uint32(e)+99))
el=int32(*_u8(a,uint32(e)+97))
em=ek+el
en=ej-em
eo=int32(*_u8(a,uint32(e)+34))
ep=int32(*_u8(a,uint32(e)+32))
eq=eo+ep
er=int32(*_u8(a,uint32(e)+35))
es=int32(*_u8(a,uint32(e)+33))
et=er+es
eu=eq-et
ev=en+eu
ew=int32(*_u8(a,uint32(e)+66))
ex=int32(*_u8(a,uint32(e)+64))
ey=ew+ex
ez=int32(*_u8(a,uint32(e)+67))
eA=int32(*_u8(a,uint32(e)+65))
eB=ez+eA
eC=ey-eB
eD=int32(*_u8(a,uint32(e)+2))
eE=int32(*_u8(a,uint32(e)))
eF=eD+eE
eG=int32(*_u8(a,uint32(e)+3))
eH=int32(*_u8(a,uint32(e)+1))
eI=eG+eH
eJ=eF-eI
eK=eC+eJ
eL=ev+eK
n=31
eM=eL>>(uint(n)%32)
mT=int32(*_u16(a,uint32(l2)+4))
eN=ei-eh
eO=el-ek
eP=eN-eO
eQ=ep-eo
eR=es-er
eS=eQ-eR
eT=eP+eS
eU=ex-ew
eV=eA-ez
eW=eU-eV
eX=eE-eD
eY=eH-eG
eZ=eX-eY
e0=eW+eZ
e1=eT+e0
e2=e1>>(uint(n)%32)
mU=int32(*_u16(a,uint32(l2)+2))
e3=eO+eN
e4=eQ+eR
e5=e3+e4
e6=eV+eU
e7=eY+eX
e8=e6+e7
e9=e5+e8
fa=e9>>(uint(n)%32)
mV=int32(*_u16(a,uint32(l2)))
fb=ej+em
fc=et+eq
fd=fb+fc
fe=ey+eB
ff=eF+eI
fg=fe+ff
mW=int32(*_u16(a,uint32(l2)+8))
fh=fc-fb
fi=ff-fe
fj=fh+fi
fk=fj>>(uint(n)%32)
mX=int32(*_u16(a,uint32(l2)+16))
fl=fi-fh
fm=fl>>(uint(n)%32)
mY=int32(*_u16(a,uint32(l2)+24))
fn=fg-fd
fo=fn>>(uint(n)%32)
mZ=int32(*_u16(a,uint32(l2)+10))
fp=e4-e3
fq=e7-e6
fr=fp+fq
fs=fr>>(uint(n)%32)
m0=int32(*_u16(a,uint32(l2)+18))
ft=fq-fp
fu=ft>>(uint(n)%32)
m1=int32(*_u16(a,uint32(l2)+26))
fv=e8-e5
fw=fv>>(uint(n)%32)
m2=int32(*_u16(a,uint32(l2)+12))
fx=eS-eP
fy=eZ-eW
fz=fx+fy
fA=fz>>(uint(n)%32)
m3=int32(*_u16(a,uint32(l2)+20))
fB=fy-fx
fC=fB>>(uint(n)%32)
m4=int32(*_u16(a,uint32(l2)+28))
fD=e0-eT
fE=fD>>(uint(n)%32)
m5=int32(*_u16(a,uint32(l2)+14))
fF=eu-en
fG=eJ-eC
fH=fF+fG
fI=fH>>(uint(n)%32)
m6=int32(*_u16(a,uint32(l2)+22))
fJ=fG-fF
fK=fJ>>(uint(n)%32)
m7=int32(*_u16(a,uint32(l2)+30))
fL=eK-ev
fM=fL>>(uint(n)%32)
f=t+136
m8=int32(*_u16(a,uint32(l2)+6))
fN=int32(*_u8(a,uint32(f)+98))
fO=int32(*_u8(a,uint32(f)+96))
fP=fN+fO
fQ=int32(*_u8(a,uint32(f)+99))
fR=int32(*_u8(a,uint32(f)+97))
fS=fQ+fR
fT=fP-fS
fU=int32(*_u8(a,uint32(f)+34))
fV=int32(*_u8(a,uint32(f)+32))
fW=fU+fV
fX=int32(*_u8(a,uint32(f)+35))
fY=int32(*_u8(a,uint32(f)+33))
fZ=fX+fY
f0=fW-fZ
f1=fT+f0
f2=int32(*_u8(a,uint32(f)+66))
f3=int32(*_u8(a,uint32(f)+64))
f4=f2+f3
f5=int32(*_u8(a,uint32(f)+67))
f6=int32(*_u8(a,uint32(f)+65))
f7=f5+f6
f8=f4-f7
f9=int32(*_u8(a,uint32(f)+2))
ga=int32(*_u8(a,uint32(f)))
gb=f9+ga
gc=int32(*_u8(a,uint32(f)+3))
gd=int32(*_u8(a,uint32(f)+1))
ge=gc+gd
gf=gb-ge
gg=f8+gf
gh=f1+gg
o=31
gi=gh>>(uint(o)%32)
m9=int32(*_u16(a,uint32(l2)+4))
gj=fO-fN
gk=fR-fQ
gl=gj-gk
gm=fV-fU
gn=fY-fX
gp=gm-gn
gq=gl+gp
gr=f3-f2
gs=f6-f5
gt=gr-gs
gu=ga-f9
gv=gd-gc
gw=gu-gv
gx=gt+gw
gy=gq+gx
gz=gy>>(uint(o)%32)
na=int32(*_u16(a,uint32(l2)+2))
gA=gk+gj
gB=gm+gn
gC=gA+gB
gD=gs+gr
gE=gv+gu
gF=gD+gE
gG=gC+gF
gH=gG>>(uint(o)%32)
nb=int32(*_u16(a,uint32(l2)))
gI=fP+fS
gJ=fZ+fW
gK=gI+gJ
gL=f4+f7
gM=gb+ge
gN=gL+gM
nc=int32(*_u16(a,uint32(l2)+8))
gO=gJ-gI
gP=gM-gL
gQ=gO+gP
gR=gQ>>(uint(o)%32)
nd=int32(*_u16(a,uint32(l2)+16))
gS=gP-gO
gT=gS>>(uint(o)%32)
ne=int32(*_u16(a,uint32(l2)+24))
gU=gN-gK
gV=gU>>(uint(o)%32)
nf=int32(*_u16(a,uint32(l2)+10))
gW=gB-gA
gX=gE-gD
gY=gW+gX
gZ=gY>>(uint(o)%32)
ng=int32(*_u16(a,uint32(l2)+18))
g0=gX-gW
g1=g0>>(uint(o)%32)
nh=int32(*_u16(a,uint32(l2)+26))
g2=gF-gC
g3=g2>>(uint(o)%32)
ni=int32(*_u16(a,uint32(l2)+12))
g4=gp-gl
g5=gw-gt
g6=g4+g5
g7=g6>>(uint(o)%32)
nj=int32(*_u16(a,uint32(l2)+20))
g8=g5-g4
g9=g8>>(uint(o)%32)
nk=int32(*_u16(a,uint32(l2)+28))
ha=gx-gq
hb=ha>>(uint(o)%32)
nl=int32(*_u16(a,uint32(l2)+14))
hc=f0-fT
hd=gf-f8
he=hc+hd
hf=he>>(uint(o)%32)
nm=int32(*_u16(a,uint32(l2)+22))
hg=hd-hc
hh=hg>>(uint(o)%32)
nn=int32(*_u16(a,uint32(l2)+30))
hi=gg-f1
hj=hi>>(uint(o)%32)
g=u+136
no=int32(*_u16(a,uint32(l2)+6))
hk=int32(*_u8(a,uint32(g)+98))
hl=int32(*_u8(a,uint32(g)+96))
hm=hk+hl
hn=int32(*_u8(a,uint32(g)+99))
ho=int32(*_u8(a,uint32(g)+97))
hp=hn+ho
hq=hm-hp
hr=int32(*_u8(a,uint32(g)+34))
hs=int32(*_u8(a,uint32(g)+32))
ht=hr+hs
hu=int32(*_u8(a,uint32(g)+35))
hv=int32(*_u8(a,uint32(g)+33))
hw=hu+hv
hx=ht-hw
hy=hq+hx
hz=int32(*_u8(a,uint32(g)+66))
hA=int32(*_u8(a,uint32(g)+64))
hB=hz+hA
hC=int32(*_u8(a,uint32(g)+67))
hD=int32(*_u8(a,uint32(g)+65))
hE=hC+hD
hF=hB-hE
hG=int32(*_u8(a,uint32(g)+2))
hH=int32(*_u8(a,uint32(g)))
hI=hG+hH
hJ=int32(*_u8(a,uint32(g)+3))
hK=int32(*_u8(a,uint32(g)+1))
hL=hJ+hK
hM=hI-hL
hN=hF+hM
hO=hy+hN
p=31
hP=hO>>(uint(p)%32)
np=int32(*_u16(a,uint32(l2)+4))
hQ=hl-hk
hR=ho-hn
hS=hQ-hR
hT=hs-hr
hU=hv-hu
hV=hT-hU
hW=hS+hV
hX=hA-hz
hY=hD-hC
hZ=hX-hY
h0=hH-hG
h1=hK-hJ
h2=h0-h1
h3=hZ+h2
h4=hW+h3
h5=h4>>(uint(p)%32)
nq=int32(*_u16(a,uint32(l2)+2))
h6=hR+hQ
h7=hT+hU
h8=h6+h7
h9=hY+hX
ia=h1+h0
ib=h9+ia
ic=h8+ib
id=ic>>(uint(p)%32)
nr=int32(*_u16(a,uint32(l2)))
ie=hm+hp
ig=hw+ht
ih=ie+ig
ii=hB+hE
ij=hI+hL
ik=ii+ij
ns=int32(*_u16(a,uint32(l2)+8))
il=ig-ie
im=ij-ii
in=il+im
io=in>>(uint(p)%32)
nt=int32(*_u16(a,uint32(l2)+16))
ip=im-il
iq=ip>>(uint(p)%32)
nu=int32(*_u16(a,uint32(l2)+24))
ir=ik-ih
is=ir>>(uint(p)%32)
nv=int32(*_u16(a,uint32(l2)+10))
it=h7-h6
iu=ia-h9
iv=it+iu
iw=iv>>(uint(p)%32)
nw=int32(*_u16(a,uint32(l2)+18))
ix=iu-it
iy=ix>>(uint(p)%32)
nx=int32(*_u16(a,uint32(l2)+26))
iz=ib-h8
iA=iz>>(uint(p)%32)
ny=int32(*_u16(a,uint32(l2)+12))
iB=hV-hS
iC=h2-hZ
iD=iB+iC
iE=iD>>(uint(p)%32)
nz=int32(*_u16(a,uint32(l2)+20))
iF=iC-iB
iG=iF>>(uint(p)%32)
nA=int32(*_u16(a,uint32(l2)+28))
iH=h3-hW
iI=iH>>(uint(p)%32)
nB=int32(*_u16(a,uint32(l2)+14))
iJ=hx-hq
iK=hM-hF
iL=iJ+iK
iM=iL>>(uint(p)%32)
nC=int32(*_u16(a,uint32(l2)+22))
iN=iK-iJ
iO=iN>>(uint(p)%32)
nD=int32(*_u16(a,uint32(l2)+30))
iP=hN-hy
iQ=iP>>(uint(p)%32)
h=t+140
nE=int32(*_u16(a,uint32(l2)+6))
iR=int32(*_u8(a,uint32(h)+98))
iS=int32(*_u8(a,uint32(h)+96))
iT=iR+iS
iU=int32(*_u8(a,uint32(h)+99))
iV=int32(*_u8(a,uint32(h)+97))
iW=iU+iV
iX=iT-iW
iY=int32(*_u8(a,uint32(h)+34))
iZ=int32(*_u8(a,uint32(h)+32))
i0=iY+iZ
i1=int32(*_u8(a,uint32(h)+35))
i2=int32(*_u8(a,uint32(h)+33))
i3=i1+i2
i4=i0-i3
i5=iX+i4
i6=int32(*_u8(a,uint32(h)+66))
i7=int32(*_u8(a,uint32(h)+64))
i8=i6+i7
i9=int32(*_u8(a,uint32(h)+67))
ja=int32(*_u8(a,uint32(h)+65))
jb=i9+ja
jc=i8-jb
jd=int32(*_u8(a,uint32(h)+2))
je=int32(*_u8(a,uint32(h)))
jf=jd+je
jg=int32(*_u8(a,uint32(h)+3))
jh=int32(*_u8(a,uint32(h)+1))
ji=jg+jh
jj=jf-ji
jk=jc+jj
jl=i5+jk
q=31
jm=jl>>(uint(q)%32)
nF=int32(*_u16(a,uint32(l2)+4))
jn=iS-iR
jo=iV-iU
jp=jn-jo
jq=iZ-iY
jr=i2-i1
js=jq-jr
jt=jp+js
ju=i7-i6
jv=ja-i9
jw=ju-jv
jx=je-jd
jy=jh-jg
jz=jx-jy
jA=jw+jz
jB=jt+jA
jC=jB>>(uint(q)%32)
nG=int32(*_u16(a,uint32(l2)+2))
jD=jo+jn
jE=jq+jr
jF=jD+jE
jG=jv+ju
jH=jy+jx
jI=jG+jH
jJ=jF+jI
jK=jJ>>(uint(q)%32)
nH=int32(*_u16(a,uint32(l2)))
jL=iT+iW
jM=i3+i0
jN=jL+jM
jO=i8+jb
jP=jf+ji
jQ=jO+jP
nI=int32(*_u16(a,uint32(l2)+8))
jR=jM-jL
jS=jP-jO
jT=jR+jS
jU=jT>>(uint(q)%32)
nJ=int32(*_u16(a,uint32(l2)+16))
jV=jS-jR
jW=jV>>(uint(q)%32)
nK=int32(*_u16(a,uint32(l2)+24))
jX=jQ-jN
jY=jX>>(uint(q)%32)
nL=int32(*_u16(a,uint32(l2)+10))
jZ=jE-jD
j0=jH-jG
j1=jZ+j0
j2=j1>>(uint(q)%32)
nM=int32(*_u16(a,uint32(l2)+18))
j3=j0-jZ
j4=j3>>(uint(q)%32)
nN=int32(*_u16(a,uint32(l2)+26))
j5=jI-jF
j6=j5>>(uint(q)%32)
nO=int32(*_u16(a,uint32(l2)+12))
j7=js-jp
j8=jz-jw
j9=j7+j8
ka=j9>>(uint(q)%32)
nP=int32(*_u16(a,uint32(l2)+20))
kb=j8-j7
kc=kb>>(uint(q)%32)
nQ=int32(*_u16(a,uint32(l2)+28))
kd=jA-jt
ke=kd>>(uint(q)%32)
nR=int32(*_u16(a,uint32(l2)+14))
kf=i4-iX
kg=jj-jc
kh=kf+kg
ki=kh>>(uint(q)%32)
nS=int32(*_u16(a,uint32(l2)+22))
kj=kg-kf
kk=kj>>(uint(q)%32)
nT=int32(*_u16(a,uint32(l2)+30))
kl=jk-i5
km=kl>>(uint(q)%32)
i=u+140
nU=int32(*_u16(a,uint32(l2)+6))
kn=int32(*_u8(a,uint32(i)+98))
ko=int32(*_u8(a,uint32(i)+96))
kp=kn+ko
kq=int32(*_u8(a,uint32(i)+99))
kr=int32(*_u8(a,uint32(i)+97))
ks=kq+kr
kt=kp-ks
ku=int32(*_u8(a,uint32(i)+34))
kv=int32(*_u8(a,uint32(i)+32))
kw=ku+kv
kx=int32(*_u8(a,uint32(i)+35))
ky=int32(*_u8(a,uint32(i)+33))
kz=kx+ky
kA=kw-kz
kB=kt+kA
kC=int32(*_u8(a,uint32(i)+66))
kD=int32(*_u8(a,uint32(i)+64))
kE=kC+kD
kF=int32(*_u8(a,uint32(i)+67))
kG=int32(*_u8(a,uint32(i)+65))
kH=kF+kG
kI=kE-kH
kJ=int32(*_u8(a,uint32(i)+2))
kK=int32(*_u8(a,uint32(i)))
kL=kJ+kK
kM=int32(*_u8(a,uint32(i)+3))
kN=int32(*_u8(a,uint32(i)+1))
kO=kM+kN
kP=kL-kO
kQ=kI+kP
kR=kB+kQ
r=31
kS=kR>>(uint(r)%32)
nV=int32(*_u16(a,uint32(l2)+4))
kT=ko-kn
kU=kr-kq
kV=kT-kU
kW=kv-ku
kX=ky-kx
kY=kW-kX
kZ=kV+kY
k0=kD-kC
k1=kG-kF
k2=k0-k1
k3=kK-kJ
k4=kN-kM
k5=k3-k4
k6=k2+k5
k7=kZ+k6
k8=k7>>(uint(r)%32)
nW=int32(*_u16(a,uint32(l2)+2))
k9=kU+kT
la=kW+kX
lb=k9+la
lc=k1+k0
ld=k4+k3
le=lc+ld
lf=lb+le
lg=lf>>(uint(r)%32)
nX=int32(*_u16(a,uint32(l2)))
lh=kp+ks
li=kz+kw
lj=lh+li
lk=kE+kH
ll=kL+kO
lm=lk+ll
nY=int32(*_u16(a,uint32(l2)+8))
ln=li-lh
lo=ll-lk
lp=ln+lo
lq=lp>>(uint(r)%32)
nZ=int32(*_u16(a,uint32(l2)+16))
lr=lo-ln
ls=lr>>(uint(r)%32)
n0=int32(*_u16(a,uint32(l2)+24))
lt=lm-lj
lu=lt>>(uint(r)%32)
n1=int32(*_u16(a,uint32(l2)+10))
lv=la-k9
lw=ld-lc
lx=lv+lw
ly=lx>>(uint(r)%32)
n2=int32(*_u16(a,uint32(l2)+18))
lz=lw-lv
lA=lz>>(uint(r)%32)
n3=int32(*_u16(a,uint32(l2)+26))
lB=le-lb
lC=lB>>(uint(r)%32)
n4=int32(*_u16(a,uint32(l2)+12))
lD=kY-kV
lE=k5-k2
lF=lD+lE
lG=lF>>(uint(r)%32)
n5=int32(*_u16(a,uint32(l2)+20))
lH=lE-lD
lI=lH>>(uint(r)%32)
n6=int32(*_u16(a,uint32(l2)+28))
lJ=k6-kZ
lK=lJ>>(uint(r)%32)
n7=int32(*_u16(a,uint32(l2)+14))
lL=kA-kt
lM=kP-kI
lN=lL+lM
lO=lN>>(uint(r)%32)
n8=int32(*_u16(a,uint32(l2)+22))
lP=lM-lL
lQ=lP>>(uint(r)%32)
n9=int32(*_u16(a,uint32(l2)+30))
lR=kQ-kB
lS=lR>>(uint(r)%32)
lT=nU*(kR^kS-kS)+(nV*(k7^k8-k8)+(nW*(lf^lg-lg)+(nX*(lj+lm)+nY*(lp^lq-lq)+nZ*(lr^ls-ls)+n0*(lt^lu-lu))+n1*(lx^ly-ly)+n2*(lz^lA-lA)+n3*(lB^lC-lC))+n4*(lF^lG-lG)+n5*(lH^lI-lI)+n6*(lJ^lK-lK))+n7*(lN^lO-lO)+n8*(lP^lQ-lQ)+n9*(lR^lS-lS)-(nE*(jl^jm-jm)+(nF*(jB^jC-jC)+(nG*(jJ^jK-jK)+(nH*(jN+jQ)+nI*(jT^jU-jU)+nJ*(jV^jW-jW)+nK*(jX^jY-jY))+nL*(j1^j2-j2)+nM*(j3^j4-j4)+nN*(j5^j6-j6))+nO*(j9^ka-ka)+nP*(kb^kc-kc)+nQ*(kd^ke-ke))+nR*(kh^ki-ki)+nS*(kj^kk-kk)+nT*(kl^km-km))
v=31
lU=lT>>(uint(v)%32)
w=5
lV=no*(hO^hP-hP)+(np*(h4^h5-h5)+(nq*(ic^id-id)+(nr*(ih+ik)+ns*(in^io-io)+nt*(ip^iq-iq)+nu*(ir^is-is))+nv*(iv^iw-iw)+nw*(ix^iy-iy)+nx*(iz^iA-iA))+ny*(iD^iE-iE)+nz*(iF^iG-iG)+nA*(iH^iI-iI))+nB*(iL^iM-iM)+nC*(iN^iO-iO)+nD*(iP^iQ-iQ)-(m8*(gh^gi-gi)+(m9*(gy^gz-gz)+(na*(gG^gH-gH)+(nb*(gK+gN)+nc*(gQ^gR-gR)+nd*(gS^gT-gT)+ne*(gU^gV-gV))+nf*(gY^gZ-gZ)+ng*(g0^g1-g1)+nh*(g2^g3-g3))+ni*(g6^g7-g7)+nj*(g8^g9-g9)+nk*(ha^hb-hb))+nl*(he^hf-hf)+nm*(hg^hh-hh)+nn*(hi^hj-hj))
lW=lV>>(uint(v)%32)
lX=mS*(eL^eM-eM)+(mT*(e1^e2-e2)+(mU*(e9^fa-fa)+(mV*(fd+fg)+mW*(fj^fk-fk)+mX*(fl^fm-fm)+mY*(fn^fo-fo))+mZ*(fr^fs-fs)+m0*(ft^fu-fu)+m1*(fv^fw-fw))+m2*(fz^fA-fA)+m3*(fB^fC-fC)+m4*(fD^fE-fE))+m5*(fH^fI-fI)+m6*(fJ^fK-fK)+m7*(fL^fM-fM)-(mC*(df^dg-dg)+(mD*(dv^dw-dw)+(mE*(dD^dE-dE)+(mF*(dH+dK)+mG*(dN^dO-dO)+mH*(dP^dQ-dQ)+mI*(dR^dS-dS))+mJ*(dV^dW-dW)+mK*(dX^dY-dY)+mL*(dZ^d0-d0))+mM*(d3^d4-d4)+mN*(d5^d6-d6)+mO*(d7^d8-d8))+mP*(eb^ec-ec)+mQ*(ed^ee-ee)+mR*(ef^eg-eg))
lY=lX>>(uint(v)%32)
lZ=mm*(bJ^bK-bK)+(mn*(bZ^b0-b0)+(mo*(b7^b8-b8)+(mp*(cb+ce)+mq*(ch^ci-ci)+mr*(cj^ck-ck)+ms*(cl^cm-cm))+mt*(cp^cq-cq)+mu*(cr^cs-cs)+mv*(ct^cu-cu))+mw*(cx^cy-cy)+mx*(cz^cA-cA)+my*(cB^cC-cC))+mz*(cF^cG-cG)+mA*(cH^cI-cI)+mB*(cJ^cK-cK)-(l6*(ad^ae-ae)+(l7*(at^au-au)+(l8*(aB^aC-aC)+(l9*(aF+aI)+ma*(aL^aM-aM)+mb*(aN^aO-aO)+mc*(aP^aQ-aQ))+md*(aT^aU-aU)+me*(aV^aW-aW)+mf*(aX^aY-aY))+mg*(a1^a2-a2)+mh*(a3^a4-a4)+mi*(a5^a6-a6))+mj*(a9^ba-ba)+mk*(bb^bc-bc)+ml*(bd^be-be))
l3=lZ>>(uint(v)%32)
l4=int32(uint32(lT^lU-lU)>>(uint(w)%32))+(int32(uint32(lV^lW-lW)>>(uint(w)%32))+(int32(uint32(lX^lY-lY)>>(uint(w)%32))+(int32(uint32(lZ^l3-l3)>>(uint(w)%32))+x)))
l5=s+128
if uint32(l5)<384{s=l5
x=l4
continue
}
break
break
}
return l4
}
func Fn30029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,f,k,d,g,h,l,u,n,o,v,w,p,x,y int32
var q,i,e,z,r,s,j,t int32
b=l1
c=0
f= -1
for{k=int32(*_u8(a,uint32(c)+uint32(_consts[199])))
d=k<<1
g=l0+d
h=int32(*_i16(a,uint32(g)))
l=h>>31
u=int32(*_u16(a,uint32(d+(l2+192))))
n=h^l-l+u
o=k<<2
v= *_i32(a,uint32(l2+128+o))
if uint32(v)<uint32(n){w=int32(*_u16(a,uint32(l2+d)))
p=2047
x= *_i32(a,uint32(o+(l2- -64)))
y=int32(*_u16(a,uint32(d+(l2+32))))
q=int32(uint32(x+n*y)>>17)
if uint32(p)<=uint32(q){i=p
}else{i=q
}
if h<0{e=0-i
}else{e=i
}
z=w*e
*_u16(a,uint32(g))=uint16(z)
*_u16(a,uint32(b))=uint16(e)
if e!=0{r=c
}else{r=f
}
j=r
}else{s=0
*_u16(a,uint32(b))=uint16(s)
*_u16(a,uint32(g))=uint16(s)
j=f
}
t=c+1
if t!=16{b=b+2
c=t
f=j
continue
}
break
break
}
return int32(uint32(j^-1)>>31)
}
func Fn30056(m*base.Module,l0 int32){a:=m.M
var e,d,c,b,f,g,h int32
e= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(e-4))
c= *_i32(a,uint32(e))
b=1
*_i32(a,uint32(l0)+124)=int32(uint32(c)>>24)&b
f=23
*_i32(a,uint32(l0)+120)=int32(uint32(c)>>(uint(f)%32))&b
*_i32(a,uint32(l0)+116)=int32(uint32(c)>>22)&b
g=19
*_i32(a,uint32(l0)+112)=int32(uint32(c)>>(uint(g)%32))&b
*_i32(a,uint32(l0)+108)=int32(uint32(c)>>18)&b
h=15
*_i32(a,uint32(l0)+104)=int32(uint32(c)>>(uint(h)%32))&b
*_i32(a,uint32(l0)+100)=int32(uint32(c)>>14)&b
*_i32(a,uint32(l0)+96)=int32(uint32(c)>>13)&b
*_i32(a,uint32(l0)+92)=int32(uint32(c)>>12)&b
*_i32(a,uint32(l0)+156)=int32(uint32(d)>>(uint(f)%32))&b
*_i32(a,uint32(l0)+152)=int32(uint32(d)>>21)&b
*_i32(a,uint32(l0)+148)=int32(uint32(d)>>(uint(g)%32))&b
*_i32(a,uint32(l0)+144)=int32(uint32(d)>>17)&b
*_i32(a,uint32(l0)+140)=int32(uint32(d)>>(uint(h)%32))&b
*_i32(a,uint32(l0)+136)=int32(uint32(d)>>11)&b
*_i32(a,uint32(l0)+132)=int32(uint32(d)>>7)&b
*_i32(a,uint32(l0)+128)=int32(uint32(d)>>3)&b
return
}
func Fn30402(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,b,e,r,s,t,u,f,g,v,h,w,x,y int32
var z,A,i,c,B,j,C,D,k,l,E,F,G,n,H,I int32
var J,d,K int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(b)+4)
if e==0{goto e
}
f=e
f:g= *_i32(a,uint32(b))
v=int32(*_u8(a,uint32(g)))
h=f-1
if h!=0{goto g
}
w= *_i32(a,uint32(b)+12)
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto h
}
z= *_i32(a,uint32(b)+4)
A= *_i32(a,uint32(b))
i=z
c=A
i:B=int32(*_u8(a,uint32(c)))
j= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+416)
*_i32(a,uint32(j)+24)=C
*_i32(a,uint32(j)+20)=91
D= *_i32(a,uint32(l0))
k=B|v<<8
l=k-2
*_i32(a,uint32(D)+28)=l
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=1
*_i32(a,uint32(b)+4)=i-n
*_i32(a,uint32(b))=c+n
if 3<=uint32(k){goto j
}
b:d=1
c:K=m.G0
m.G0=K+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:r= *_i32(a,uint32(b)+12)
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto k
}
u= *_i32(a,uint32(b)+4)
f=u
goto f
a:return 0
k:d=0
goto c
g:i=h
c=g+1
goto i
h:d=0
goto c
j:H= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(H)+16)
m.T0[I].(func(*base.Module,int32,int32))(m,l0,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn30439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,q,c,r,s,t,d,e,f,g,u,v,w,x,h,i int32
var j,k,n,y,b,z,A,B,C,D,E,o,p int32
if l4<=0{}else{l= *_i32(a,uint32(l0)+112)
if l==0{}else{q= *_i32(a,uint32(l0)+456)
c= *_i32(a,uint32(q)+36)
r= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l1))
d=l2
e=l3
f=l4
for{g=d<<2
u= *_i32(a,uint32(r+g))
v= *_i32(a,uint32(g+s))
w= *_i32(a,uint32(g+t))
x= *_i32(a,uint32(e))
h=w
i=v
j=u
k=x
n=l
for{y=int32(*_i16(a,uint32(j)))
b=2
z= *_i32(a,uint32(c+y<<(uint(b)%32))+uint32(_consts[200]))
A=int32(*_i16(a,uint32(i)))
B= *_i32(a,uint32(c+A<<(uint(b)%32))+uint32(_consts[201]))
C=int32(*_i16(a,uint32(h)))
D= *_i32(a,uint32(c+C<<(uint(b)%32)))
E=int32(uint32(z+(B+D))>>16)
*_u16(a,uint32(k))=uint16(E)
o=n-1
if o!=0{h=h+b
i=i+b
j=j+b
k=k+b
n=o
continue
}
break
break
}
p=1
if 2<=f{d=d+p
e=e+4
f=f-p
continue
}
break
break
}
}
}
return
}
func Fn30489(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,E,f,g,F,l,n,h,o,p,q,r,s,t,i,u int32
var v,b,c,d,w,j,G,x,y,z,A,H,B,C,k,D int32
e= *_i32(a,uint32(l3))
E= *_i32(a,uint32(l2))
f=(e+E)&65535
*_i32(a,uint32(l4))=f
g=l5-1
if g==0{}else{if g&1!=0{F= *_i32(a,uint32(l2)+4)
l= *_i32(a,uint32(l3)+4)
n=(F+(l+int32(uint32(f-e)>>1)))&65535
*_i32(a,uint32(l4)+4)=n
h=4
o=n
p=l5-2
q=l2+h
r=l3+h
s=l4+h
t=l
}else{o=f
p=g
q=l2
r=l3
s=l4
t=e
}
if l5==2{}else{i=8
u=o
v=p
b=q+i
c=r+i
d=s+i
w=t
for{j=4
G= *_i32(a,uint32(b-j))
x= *_i32(a,uint32(c-j))
y=1
z=65535
A=(G+(x+int32(uint32(u-w)>>(uint(y)%32))))&z
*_i32(a,uint32(d-j))=A
H= *_i32(a,uint32(b))
B= *_i32(a,uint32(c))
C=(H+(B+int32(uint32(A-x)>>(uint(y)%32))))&z
*_i32(a,uint32(d))=C
k=8
D=v-2
if D!=0{u=C
v=D
b=b+k
c=c+k
d=d+k
w=B
continue
}
break
break
}
}
}
return
}
func Fn30580(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,r,s,t,c int32
var u,v,w,d,x,y,e,z,A,B int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+432)
switch l1{case 0:goto e
default:case 2:goto f
case 3:goto g
}
e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
z= *_i32(a,uint32(e))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a: *_i64(a,uint32(b)+28)=0
B=m.G0
m.G0=B+32
return
d:base.Wasm_trap_unreachable()
for{}
f:w= *_i32(a,uint32(b)+16)
if w==0{goto h
}
c: *_i32(a,uint32(b)+4)=19529
goto a
g:t= *_i32(a,uint32(b)+16)
if t==0{goto i
}
j: *_i32(a,uint32(b)+4)=19528
goto a
e:i= *_i32(a,uint32(l0)+84)
if i==0{r= *_i32(a,uint32(l0)+452)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b)+4)=s
goto a
}
*_i32(a,uint32(b)+4)=19527
j= *_i32(a,uint32(b)+20)
if j!=0{goto a
}
k= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n)+28)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,k,0,l,1)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(b)+20)=p
goto a
}
b:return
i:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
u= *_i32(a,uint32(c))
m.T0[u].(func(*base.Module,int32))(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto j
h:d= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+20)=4
x= *_i32(a,uint32(d))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto c
goto c
}
func Fn30584(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,r,s,t,c int32
var u,v,w,d,x,y,e,z,A,B int32
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+432)
switch l1{case 0:goto e
default:case 2:goto f
case 3:goto g
}
e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
z= *_i32(a,uint32(e))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a: *_i64(a,uint32(b)+28)=0
B=m.G0
m.G0=B+32
return
d:base.Wasm_trap_unreachable()
for{}
f:w= *_i32(a,uint32(b)+16)
if w==0{goto h
}
c: *_i32(a,uint32(b)+8)=19533
goto a
g:t= *_i32(a,uint32(b)+16)
if t==0{goto i
}
j: *_i32(a,uint32(b)+8)=19532
goto a
e:i= *_i32(a,uint32(l0)+84)
if i==0{r= *_i32(a,uint32(l0)+452)
s= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b)+8)=s
goto a
}
*_i32(a,uint32(b)+8)=19531
j= *_i32(a,uint32(b)+20)
if j!=0{goto a
}
k= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n)+28)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,k,0,l,1)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(b)+20)=p
goto a
}
b:return
i:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=4
u= *_i32(a,uint32(c))
m.T0[u].(func(*base.Module,int32))(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto j
h:d= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+20)=4
x= *_i32(a,uint32(d))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto c
goto c
}
func Fn30703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var g,h,i,j,e,k,f,B,C,l,n,o,p,q,r,s int32
var b,c,t,u,d,D,E,v,F,G,w,H,I,x,J,K int32
var y,z,A int32
if l4<=0{}else{g=2
h=l0+l1<<(uint(g)%32)
i=l2+l3<<(uint(g)%32)
j=l4&3
if j==0{q=l4
r=h
s=i
}else{e=h
k=j
f=i
for{if l5!=0{B= *_i32(a,uint32(f))
C= *_i32(a,uint32(e))
base.MemoryCopy(m,B,C,l5)
}else{}
l=4
n=f+l
o=e+l
p=k-1
if p!=0{e=o
k=p
f=n
continue
}
break
break
}
q=l4& -4
r=o
s=n
}
if uint32(l4)<4{}else{b=r
c=s
t=q+4
for{u=0
d=base.B2i32(l5==u)
if d==u{D= *_i32(a,uint32(c))
E= *_i32(a,uint32(b))
base.MemoryCopy(m,D,E,l5)
}else{}
if d==0{v=4
F= *_i32(a,uint32(c+v))
G= *_i32(a,uint32(b+v))
base.MemoryCopy(m,F,G,l5)
}else{}
if d==0{w=8
H= *_i32(a,uint32(c+w))
I= *_i32(a,uint32(b+w))
base.MemoryCopy(m,H,I,l5)
}else{}
if d==0{x=12
J= *_i32(a,uint32(c+x))
K= *_i32(a,uint32(b+x))
base.MemoryCopy(m,J,K,l5)
}else{}
y=16
z=4
A=t-z
if z<A{b=b+y
c=c+y
t=A
continue
}
break
break
}
}
}
return
}
func Fn30871(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,t,u,g,v,w,h,i,x,y,j,z,e,A,k int32
var l,f,B,d,n,o,p,q,r,C,D,E,F,G,c int32
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l1)+28)
u= *_i32(a,uint32(l0)+556)
g=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1668707360,l1,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+12)=g
if g!=0{goto c
}
w= *_i32(a,uint32(b)+8)
h=int32(uint32(w)>>1)
*_i32(a,uint32(l0)+752)=h
i=0
x=Fn30786(m,t,4,i,h,i,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+756)=x
j= *_i32(a,uint32(b)+12)
if j!=0{c=j
goto b
}
z= *_i32(a,uint32(l0)+752)
e=Fn30819(m,l1,z<<1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e!=0{c=e
goto b
}
k= *_i32(a,uint32(l0)+752)
if k!=0{goto d
}
e:Fn30821(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l0)+781))
if D==0{goto f
}
F=Fn30925(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
b:m.G0=b+16
return c
a:return 0
c: *_i64(a,uint32(l0)+752)=0
c=0
goto b
d:l= *_i32(a,uint32(l0)+756)
f=l
g:B= *_i32(a,uint32(l1)+36)
d= *_i32(a,uint32(l1)+32)
if uint32(d+1)<uint32(B){goto h
}
p=0
q=d
i: *_i32(a,uint32(l1)+32)=q
*_i32(a,uint32(f))=base.I32_extend16_s(p&65535)<<6
r=f+4
if uint32(r)<uint32(l+k<<2){f=r
goto g
}
goto e
h:n=int32(*_u16(a,uint32(d)))
o=8
p=n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32))
q=d+2
goto i
f:E= *_i32(a,uint32(b)+12)
c=E
goto b
}
func Fn30928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{d:=m.M
var E,ah,e,b,F,c,f,ai,a,G,i,aj,r,s,H,t int32
var I,J,u,v,w,j,k,ak,x,y,K,z,L,N,A,l int32
var n,al,B,C,O,D,P,Q,g,R,am,h int32
var S,o,T,U,V,W,an,X,p,Y,Z,aa,ab,ao,ac,q int64
var ad,ae,af,ag,ap int64
_,_,_=aj,ak,al
E=0
ah= *(*int32)(unsafe.Add(d,uint32(l0)))
if ah==E{goto c
}
e=0
b=65536
F=E
d:c= *(*int32)(unsafe.Add(d,uint32(e+l2)))
if c==0{g=b
goto b
}
f=0
ai= *(*int32)(unsafe.Add(d,uint32(l0)+8))
a= *(*int32)(unsafe.Add(d,uint32(ai+e)))
if a==f{h=f
goto a
}
if a==c{g=b
goto b
}
if l1&16384==0{goto e
}
u= *(*int32)(unsafe.Add(d,uint32(e+l3)))
if a<=u{h=f
goto a
}
v= *(*int32)(unsafe.Add(d,uint32(e+l4)))
if v<=a{h=f
goto a
}
if a<c{goto f
}
A=v-a
l=v-c
n=0
ac=base.I64_extend_i32_s(l)
al=base.B2i32(l<n)
if l<n{goto g
}
q=ac
h:if q==0{goto i
}
ad=base.I64_extend_i32_s(A)
if A<0{goto j
}
ae=ad
k:af=base.I64_extend_i32_s(b)
if b<0{goto l
}
ag=af
m:ap=base.I64_div_u_s(ae*ag+int64(uint64(q)>>1),q)
B=base.I32_wrap_i64(ap)
n:C=0
O=b>>31|1
if A<C{goto o
}
D=O
p:if l<n{goto q
}
P=D
r:if P<0{goto s
}
Q=B
t:g=Q
b:R=F+1
am= *(*int32)(unsafe.Add(d,uint32(l0)))
if uint32(R)<uint32(am){e=e+4
b=g
F=R
goto d
}
h=g
a:return h
c:return 65536
e:G=0
if base.B2i32(a<c)&base.B2i32(G<a)==G{goto u
}
v:i=0
S=base.I64_extend_i32_s(c)
aj=base.B2i32(c<i)
if c<i{goto w
}
o=S
x:if o==0{goto y
}
T=base.I64_extend_i32_s(a)
if a<0{goto z
}
U=T
A:V=base.I64_extend_i32_s(b)
if b<0{goto B
}
W=V
C:an=base.I64_div_u_s(U*W+int64(uint64(o)>>1),o)
r=base.I32_wrap_i64(an)
D:s=0
H=b>>31|1
if a<s{goto E
}
t=H
F:if c<i{goto G
}
I=t
H:if I<0{goto I
}
J=r
J:g=J
goto b
u:if a<=c{h=f
goto a
}
if 0<=a{h=f
goto a
}
goto v
w:o=0-S
goto x
y:r=2147483647
goto D
z:U=0-T
goto A
B:W=0-V
goto C
E:t=s-H
goto F
G:I=s-t
goto H
I:J=i-r
goto J
f:w=a-u
j=c-u
k=0
X=base.I64_extend_i32_s(j)
ak=base.B2i32(j<k)
if j<k{goto K
}
p=X
L:if p==0{goto M
}
Y=base.I64_extend_i32_s(w)
if w<0{goto N
}
Z=Y
O:aa=base.I64_extend_i32_s(b)
if b<0{goto P
}
ab=aa
Q:ao=base.I64_div_u_s(Z*ab+int64(uint64(p)>>1),p)
x=base.I32_wrap_i64(ao)
R:y=0
K=b>>31|1
if w<y{goto S
}
z=K
T:if j<k{goto U
}
L=z
V:if L<0{goto W
}
N=x
X:g=N
goto b
K:p=0-X
goto L
M:x=2147483647
goto R
N:Z=0-Y
goto O
P:ab=0-aa
goto Q
S:z=y-K
goto T
U:L=y-z
goto V
W:N=k-x
goto X
g:q=0-ac
goto h
i:B=2147483647
goto n
j:ae=0-ad
goto k
l:ag=0-af
goto m
o:D=C-O
goto p
q:P=C-D
goto r
s:Q=n-B
goto t
}
func Fn31120(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,i,t,u,j,c,d,k,l,e,v,f,a,n,h,o int32
var p,q,w,x,r,s int32
_=v
g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if g==0{goto a
}
t= *(*int32)(unsafe.Add(b,uint32(l0)+20))
u= *(*int32)(unsafe.Add(b,uint32(l1)))
j=u
b:c=j+1
d=int32(uint32(g)>>1)
k=0
l=g
c:e= *(*int32)(unsafe.Add(b,uint32(t+d<<4)))
if e==c{goto d
}
v=base.B2i32(uint32(e)<uint32(c))
if uint32(e)<uint32(c){goto e
}
f=d
f:if uint32(e)<uint32(c){goto g
}
a=k
h:n=int32(uint32(f-a)>>1)+a
h=c-e+d
if uint32(h)<uint32(a){goto i
}
o=h
j:if uint32(f)<=uint32(h){goto k
}
p=o
l:if uint32(a)<uint32(f){d=p
k=a
l=f
goto c
}
if uint32(g)<=uint32(a){goto m
}
if a!=0{goto n
}
r=0
s=0
o: *(*int32)(unsafe.Add(b,uint32(l1)))=s
return r
a:i=0
*(*int32)(unsafe.Add(b,uint32(l1)))=i
return i
d:if d==0{j=c
goto b
}
*(*int32)(unsafe.Add(b,uint32(l1)))=c
return d+1
e:f=l
goto f
g:a=d+1
goto h
i:o=n
goto j
k:p=n
goto l
m:q=0
*(*int32)(unsafe.Add(b,uint32(l1)))=q
return q
n:w= *(*int32)(unsafe.Add(b,uint32(l0)+20))
x= *(*int32)(unsafe.Add(b,uint32(w+a<<4)))
r=a+1
s=x
goto o
}
func Fn31124(m*base.Module,l0 int32){a:=m.M
var b,g,h,i,j,k,l,n,o,p,q,r,s,t,u,d int32
var c,e,v,w,x int32
var f int64
if l0!=0{goto c
}
d:return
c: *_i64(a,uint32(l0)+20)=0
b= *_i32(a,uint32(l0)+100)
g= *_i32(a,uint32(l0)+368)
Fn30730(m,b,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+368)=0
i= *_i32(a,uint32(l0)+372)
Fn30730(m,b,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+372)=0
k= *_i32(a,uint32(l0)+376)
Fn30730(m,b,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+376)=0
n= *_i32(a,uint32(l0)+364)
Fn30730(m,b,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
*_i64(a,uint32(l0)+360)=f
*_i64(a,uint32(l0)+348)=f
p= *_i32(a,uint32(l0)+388)
Fn30730(m,b,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(l0)+380)=0
*_i32(a,uint32(l0)+388)=0
r= *_i32(a,uint32(l0)+416)
Fn30730(m,b,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i64(a,uint32(l0)+408)=0
*_i32(a,uint32(l0)+416)=0
t= *_i32(a,uint32(l0)+396)
Fn30730(m,b,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(l0)+392)=0
d= *_i32(a,uint32(l0)+424)
if d!=0{goto e
}
b: *_i32(a,uint32(l0)+428)=0
*_i64(a,uint32(l0)+420)=0
w= *_i32(a,uint32(l0)+32)
Fn30730(m,b,w)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l0)+32)=0
goto d
}
a:return
e:c=d
f:e= *_i32(a,uint32(c))
Fn30730(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e!=0{c=e
goto f
}
goto b
goto b
}
func Fn31441(m*base.Module,l0 int32)int32{a:=m.M
var f,b,n,o,g,c,h,d,i,j,p,q,k,r,s,t int32
var l,u,e int32
f=256
b= *_i32(a,uint32(l0)+100)
if b&f!=0{goto d
}
e:g=32
c=6
f: *_i32(a,uint32(l0)+16)=g
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+136)=20158
*_i32(a,uint32(l0)+132)=20159
*_i32(a,uint32(l0)+128)=20160
*_i32(a,uint32(l0)+124)=20161
h=1
d=h<<(uint(c)%32)
*_i32(a,uint32(l0)+4)=d
i=6
*_i32(a,uint32(l0)+12)=int32(uint32(d)>>(uint(i)%32))
*_i32(a,uint32(l0)+8)=int32(uint32(d)>>(uint(h)%32))
j=0
p=base.B2i32(b&32==j)|int32(uint32(b)>>2)&i
*_u8(a,uint32(l0)+40)=uint8(p)
q= *_i32(a,uint32(l0)+104)
k=Fn31448(m,l0,j,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if k!=0{e=k
goto b
}
s=int32(*_u8(a,uint32(l0)+101))
if s&2==0{goto g
}
c:e=0
b:return e
d:n= *_i32(a,uint32(l0)+108)
o= *_i32(a,uint32(l0)+104)
if n+o<256{g=f
c=12
goto f
}
goto e
a:return 0
g: *_i32(a,uint32(l0)+136)=20162
*_i32(a,uint32(l0)+132)=20163
*_i32(a,uint32(l0)+128)=20164
*_i32(a,uint32(l0)+124)=20165
t= *_i32(a,uint32(l0)+108)
l=Fn31448(m,l0,1,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l!=0{e=l
goto b
}
goto c
goto c
}
func Fn31546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,b,r,d,s,t,u,g,v,h,w,i,x,y,z int32
var j,e,A,B,C,k,D,c,E,F,l,n,o,G,H,I int32
var J,f int32
p=int32(*_u8(a,uint32(l0)+64))
if p!=0{f=0
goto a
}
q=1
*_u8(a,uint32(l0)+64)=uint8(q)
b= *_i32(a,uint32(l0)+20)
r=int32(*_u8(a,uint32(l0)+65))
if r!=0{goto c
}
d:z=int32(*_u16(a,uint32(b)))
j=z+1
e: *_u16(a,uint32(b))=uint16(j)
e= *_i32(a,uint32(l0)+12)
A=int32(*_u16(a,uint32(e)+22))
B=int32(*_u16(a,uint32(e)+58))
C= *_i32(a,uint32(e)+4)
if uint32(C)<uint32(A+B+1){goto f
}
g:c= *_i32(a,uint32(l0)+20)
E=int32(*_u8(a,uint32(l0)+65))
if E!=0{goto h
}
i:I=int32(*_u16(a,uint32(c)+2))
J=I+1
*_u16(a,uint32(c)+2)=uint16(J)
f=0
a:return f
c:d= *_i32(a,uint32(l0)+12)
s=int32(*_u16(a,uint32(d)+56))
t=int32(*_u16(a,uint32(d)+20))
u= *_i32(a,uint32(d)+8)
if uint32(u)<=uint32(s+t){goto j
}
k:h=int32(*_u16(a,uint32(b)))
if h==0{j=1
goto e
}
w= *_i32(a,uint32(b)+12)
i=1
x=int32(*_u16(a,uint32(b)+2))
y=x-i
*_u16(a,uint32(w+h<<(uint(i)%32)-2))=uint16(y)
goto d
j:g=Fn30733(m,d,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if g!=0{f=g
goto a
}
goto k
b:return 0
f:k=Fn30733(m,e,1,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if k!=0{f=k
goto a
}
goto g
h:F= *_i32(a,uint32(c)+4)
l=int32(*_u16(a,uint32(c)+2))
n=F+l<<3
o=10
*_i32(a,uint32(n)+4)=l2>>(uint(o)%32)
*_i32(a,uint32(n))=l1>>(uint(o)%32)
G= *_i32(a,uint32(c)+8)
H=1
*_u8(a,uint32(l+G))=uint8(H)
goto i
}
func Fn31592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,g,z,p,b,A,q,d,r,s,j,t,B,e,C,h int32
var D,f,c,u,k,v,w,l,x,E,y,F,G,n,o int32
_=D
i=0
g= *_i32(a,uint32(l0)+16)
if g!=0{goto b
}
l=i
c:x=0
if uint32(g)<=uint32(l){n=x
o=x
goto a
}
E= *_i32(a,uint32(l0)+20)
y=E+l<<3
F= *_i32(a,uint32(y))
G= *_i32(a,uint32(y)+4)
n=F&2147483647
o=G
a: *_i32(a,uint32(l1))=n
return o
b:z= *_i32(a,uint32(l1))
p=1
b=z+p
A= *_i32(a,uint32(l0)+20)
q=i
d=int32(uint32(g)>>(uint(p)%32))
r=i
s=g
d:j=A+d<<3
t= *_i32(a,uint32(j))
if b==t{goto e
}
e=t&2147483647
if e==b{goto f
}
h=r
g:D=base.B2i32(uint32(e)<uint32(b))
if uint32(e)<uint32(b){goto h
}
f=d
i:if uint32(e)<uint32(b){goto j
}
c=q
k:u=int32(uint32(f-c)>>1)+c
k=b-e+d
if uint32(k)<uint32(c){goto l
}
v=k
m:if uint32(f)<=uint32(k){goto n
}
w=v
o:if uint32(c)<uint32(f){q=c
d=w
r=h
s=f
goto d
}
if h!=0{n=b
o=h
goto a
}
l=c
goto c
e:B= *_i32(a,uint32(j)+4)
*_i32(a,uint32(l1))=b
return B
f:C= *_i32(a,uint32(j)+4)
h=C
goto g
h:f=s
goto i
j:c=d+1
goto k
l:v=u
goto m
n:w=u
goto o
}
func Fn31683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,c float64
var k,l,n,o,p,q,r,s,t,e,f,u,v,w,x,y int32
var z,A,g,h,B,C,b,D int32
d=float64(0)
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l0==l1{goto f
}
o= *_i32(a,uint32(l2))
if 0<o{goto g
}
p=int32(*_u8(a,uint32(l0)+140))
if p&1!=0{goto b
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+124)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
t= *_i32(a,uint32(l2))
if 0<t{goto h
}
e=int32(*_u8(a,uint32(l0)+140))
if e&20==4{goto i
}
f= -12
j:u=f&e|1
*_u8(a,uint32(l0)+140)=uint8(u)
v= *_i32(a,uint32(l2))
if v<=0{goto b
}
b=0
a:D=m.G0
m.G0=D+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:b=0
goto a
g:b=0
goto a
b:i= *_f64(a,uint32(l0)+128)
w=int32(*_u8(a,uint32(l1)+140))
if w&1==0{goto k
}
l:j= *_f64(a,uint32(l1)+128)
c=j
d:b=base.F64_gt(c,i)
goto a
c:return 0
h:b=0
goto a
i:f= -10
goto j
k:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+124)
m.T0[y].(func(*base.Module,int32,int32))(m,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
A= *_i32(a,uint32(l2))
if 0<A{c=d
goto d
}
g=int32(*_u8(a,uint32(l1)+140))
if g&20==4{goto m
}
h= -12
n:B=h&g|1
*_u8(a,uint32(l1)+140)=uint8(B)
C= *_i32(a,uint32(l2))
if 0<C{c=d
goto d
}
goto l
m:h= -10
goto n
}
func Fn31684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,c float64
var k,l,n,o,p,q,r,s,t,e,f,u,v,w,x,y int32
var z,A,g,h,B,C,b,D int32
d=float64(0)
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l0==l1{goto f
}
o= *_i32(a,uint32(l2))
if 0<o{goto g
}
p=int32(*_u8(a,uint32(l0)+140))
if p&1!=0{goto b
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+124)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
t= *_i32(a,uint32(l2))
if 0<t{goto h
}
e=int32(*_u8(a,uint32(l0)+140))
if e&20==4{goto i
}
f= -12
j:u=f&e|1
*_u8(a,uint32(l0)+140)=uint8(u)
v= *_i32(a,uint32(l2))
if v<=0{goto b
}
b=0
a:D=m.G0
m.G0=D+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:b=0
goto a
g:b=0
goto a
b:i= *_f64(a,uint32(l0)+128)
w=int32(*_u8(a,uint32(l1)+140))
if w&1==0{goto k
}
l:j= *_f64(a,uint32(l1)+128)
c=j
d:b=base.F64_lt(c,i)
goto a
c:return 0
h:b=0
goto a
i:f= -10
goto j
k:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+124)
m.T0[y].(func(*base.Module,int32,int32))(m,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
A= *_i32(a,uint32(l2))
if 0<A{c=d
goto d
}
g=int32(*_u8(a,uint32(l1)+140))
if g&20==4{goto m
}
h= -12
n:B=h&g|1
*_u8(a,uint32(l1)+140)=uint8(B)
C= *_i32(a,uint32(l2))
if 0<C{c=d
goto d
}
goto l
m:h= -10
goto n
}
func Fn31739(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,b,u,f,d,v,w,c,x,g,y,e,i,j,k,z int32
var l,n,A,B,C,D,E,F,o,G,p,H,q,r,I,J int32
var K,L,N,h,O,P,Q,R,S,T,s int32
_,_,_,_,_,_=A,C,I,K,P,S
t=m.G0
b=t-144
m.G0=b
u= *_i32(a,uint32(l2))
if u<=0{goto c
}
d:m.G0=b+144
return
c:f= -72
e:d=b+80
v=64
*_u16(a,uint32(d)+6)=uint16(v)
w=34
*_u16(a,uint32(d)+4)=uint16(w)
*_i32(a,uint32(d))=26254004
*_i32(a,uint32(b)+12)=25833302
c=b+16
x=8
*_u16(a,uint32(c)+4)=uint16(x)
*_i32(a,uint32(c))=26254004
g= *_i32(a,uint32(b+12))
if g==0{goto f
}
e=Fn35766(m,g)
a=m.M
i=int32(*_u16(a,uint32(c)+4))
if e<=1023{goto g
}
*_i32(a,uint32(c)+8)=e
j=i| -32
h: *_i32(a,uint32(c)+16)=g
*_u16(a,uint32(c)+4)=uint16(j)
*_i32(a,uint32(c)+12)=e+1
i:k=0
z= *_i32(a,uint32(b)+24)
l=int32(*_i16(a,uint32(b)+20))
if l<k{goto j
}
n=l>>5
k:A=Fn35560(m,d,c,k,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn35521(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=E
F= *_i32(a,uint32(f)+uint32(_consts[202]))
o=Fn35512(m,b+16,F,-1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=0
H= *_i32(a,uint32(b)+24)
q=int32(*_i16(a,uint32(b)+20))
if q<p{goto l
}
r=q>>5
m:I=Fn35560(m,d,o,p,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn35521(m,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l1))
h=Fn34278(m,64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if h!=0{goto n
}
b:Fn35252(m,N,h,l0,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35521(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
s=f+4
if s!=0{f=s
goto e
}
goto d
f:y=2
*_u16(a,uint32(c)+4)=uint16(y)
goto i
g:j=i&31|e<<5
goto h
j:n=z
goto k
a:return
l:r=H
goto m
n:P=Fn35514(m,h,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn32011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var s,f,a,h,g,t,i,j,c,d,u,k,l,v,n,w int32
var o,p,q,e,r int32
s= *(*int32)(unsafe.Add(b,uint32(l1)+8))
f=int32(*(*int16)(unsafe.Add(b,uint32(l1)+4)))
if f<0{goto c
}
a=f>>5
d:if l2<a{goto e
}
r=3
f:return r
c:a=s
goto d
e:h=1
if uint32(l2)<uint32(a){goto g
}
g=l2
h:if g==l2{e=h
goto a
}
t= *(*int32)(unsafe.Add(b,uint32(l1)+16))
if f&2!=0{goto i
}
i=t
j:j=i+l2<<1
c=0
d=j
k:u=int32(*(*uint16)(unsafe.Add(b,uint32(d))))
if 25<uint32((u&65503-65)&65535){e=1
goto a
}
k=65535
l=c+l2
if uint32(l+1)<uint32(a){goto l
}
n=k
m:if uint32(l2)<uint32(a){goto n
}
o=k
o:if n&65535!=o&65535{goto b
}
if a<=l{goto b
}
p=1
q=c+p
if g-l2==q{e=p
goto a
}
c=q
d=d+2
goto k
a: *(*int32)(unsafe.Add(b,uint32(l3)))=e
r=h
goto f
g:g=a
goto h
i:i=l1+6
goto j
p:e=c+1
goto a
b:goto p
l:v=int32(*(*uint16)(unsafe.Add(b,uint32(d+2))))
n=v
goto m
n:w=int32(*(*uint16)(unsafe.Add(b,uint32(j))))
o=w
goto o
}
func Fn32016(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,q,c,f,r,s,t,u,v,w,x,y,z,i,A int32
var B,C,D,E,F,G,H,j,b,d,g,I,J,K,L,N int32
var e,h,k,O,l,n,P,Q,R,S,T,U int32
_,_,_=B,R,T
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
c=q-144
m.G0=c
f=Fn35512(m,c+72,l1,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+uint32(_consts[150]))
u= *_i32(a,uint32(t))
v=Fn35250(m,u,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=1{goto f
}
g:T=Fn35521(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
m.G0=c+144
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x)+uint32(_consts[150]))
z= *_i32(a,uint32(y))
i=Fn34278(m,64)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!=0{goto h
}
i:Fn35256(m,z,i,1,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+140)=0
E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(E)+16)
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l2,c+140,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+136)=G
j=8
b=c+j
d= *_i32(a,uint32(c)+140)
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(c+136))
if g==0{goto j
}
if d< -1{goto b
}
if 0&base.B2i32(d== -1)!=0{goto b
}
if d== -1{goto k
}
J=int32(*_u16(a,uint32(g+d<<1)))
if J!=0{goto b
}
e=d
h=8
c:if e<=1023{goto l
}
*_i32(a,uint32(b)+8)=e
k=h| -32
m: *_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b)+12)=e+1
d:O= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c)+4)=O
l=int32(*_u16(a,uint32(l0)+12))
if l&1!=0{goto n
}
n=l&30
o: *_u16(a,uint32(l0)+12)=uint16(n)
P= *_i32(a,uint32(l0)+4)
Fn31992(m,P,b,f,1,l0+8,l4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn35521(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto g
h:B=Fn35514(m,i,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:I=2
*_u16(a,uint32(b)+4)=uint16(I)
goto d
k:if d!= -1{e=d
h=8
goto c
}
L=Fn35766(m,g)
a=m.M
N=int32(*_u16(a,uint32(b)+4))
e=L
h=N
goto c
b:K=1
*_u16(a,uint32(b)+4)=uint16(K)
*_i64(a,uint32(b)+12)=0
goto d
l:k=h&31|e<<5
goto m
n:n=2
goto o
}
func Fn32047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,i,b,g,j,c,k,l,h int32
var d int64
var e float64
f=0
i= *_i32(a,uint32(l1))
if i<=f{goto a
}
h=f
b:return h
a:b=l0
c:g= *_i32(a,uint32(b)+24)
if g!=6{goto d
}
c= *_i32(a,uint32(b)+8)
if c==0{goto e
}
k=Fn15043(m,c,26254212,25852228,0)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
if k!=0{b=c+8
goto c
}
g: *_i32(a,uint32(l1))=3
h:h=0
goto b
d:switch g-1{case 0:case 1:goto i
default:goto g
case 4:goto j
}
e= *_f64(a,uint32(b)+8)
if base.F64_gt(e,float64(2.147483647e+09))!=0{goto k
}
if base.F64_lt(e,float64(-2.147483648e+09))!=0{goto l
}
return base.I32_trunc_sat_f64_s(e)
j:d= *_i64(a,uint32(b)+8)
if 2147483648<=d{goto m
}
if d<= -2147483649{goto n
}
return base.I32_wrap_i64(d)
i:j= *_i32(a,uint32(b)+8)
return j
m: *_i32(a,uint32(l1))=3
return 2147483647
n: *_i32(a,uint32(l1))=3
return-2147483648
k: *_i32(a,uint32(l1))=3
return 2147483647
l: *_i32(a,uint32(l1))=3
return-2147483648
e: *_i32(a,uint32(l1))=7
goto h
f:return 0
}
func Fn32510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,q,j,k,l,r,s,t,u,d,e,h,n,f,v int32
var o,p,g,w,x,y,i int32
_,_=r,v
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l1
q= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<0{goto d
}
k=j>>5
e:if k==0{goto f
}
l=0
*_i32(a,uint32(b)+56)=l
*_i32(a,uint32(b)+8)=40
*_u16(a,uint32(b)+12)=uint16(l)
*_i32(a,uint32(b)+4)=c+ -51
r=Fn34276(m,c+-60,l0,c+-4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+60)
if 0<t{goto g
}
u= *_i32(a,uint32(b)+4)
d=7
e=0
h:if d<=e{goto i
}
h=int32(uint32(d+e)>>1)
n= *_i32(a,uint32(h<<2)+uint32(_consts[203]))
f=Fn37990(m,u,n)
a=m.M
v=base.B2i32(0<f)
if 0<f{goto j
}
o=h
k:if 0<f{goto l
}
p=e
m:if f!=0{d=o
e=p
goto h
}
g=n
b:w=int32(*_u8(a,uint32(b)+12))
if w==0{i=g
goto c
}
x= *_i32(a,uint32(b)+4)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=g
c:m.G0=b- -64
return i
d:k=q
goto e
f:i=9844351
goto c
a:return 0
g:g=9844351
goto b
i:g=9844351
goto b
j:o=d
goto k
l:p=h+1
goto m
}
func Fn32838(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cF,a8,cG,cH,d,cI,cJ,cK,K,p,cL,aj,a9,cM,ba,ak int32
var cN,cO,L,bb,b,cP,bc,cQ,cR,cS,N,cT,O,al,bd,cU int32
var be,bf,bg,q,r,cV,am,bh,cW,bi,an,cX,P,bj,Q,ao int32
var bk,cY,bl,cZ,c0,e,c1,ap,aq,bm,c2,bn,bo,bp,s,t int32
var c3,ar,bq,c4,br,as,c5,R,bs,S,at,bt,c6,bu,c7,c8 int32
var f,c9,au,av,bv,da,bw,bx,by,u,v,db,aw,bz,dc,bA int32
var ax,dd,T,bB,U,ay,bC,de,bD,df,dg,g,dh,az,aA,bE int32
var di,bF,bG,bH,w,x,dj,aB,bI,dk,bJ,aC,dl,V,bK,W int32
var aD,bL,dm,bM,dn,do,h,dp,aE,aF,bN,dq,bO,bP,bQ,y int32
var z,dr,aG,bR,ds,bS,aH,dt,X,bT,Y,aI,bU,du,bV,dv int32
var dw,i,dx,aJ,aK,bW,dy,bX,bY,bZ,A,B,dz,aL,b0,dA int32
var b1,aM,dB,Z,b2,aa,aN,b3,dC,b4,dD,dE,j,dF,aO,aP int32
var b5,dG,b6,b7,b8,C,D,dH,aQ,b9,dI,ca,aR,dJ,ab,cb int32
var ac,aS,cc,dK,cd,dL,dM,k,dN,aT,aU,ce,dO,cf,cg,ch int32
var E,F,dP,aV,ci,dQ,cj,aW,dR,ad,ck,ae,aX,cl,dS,cm int32
var dT,dU,l,dV,aY,aZ,cn,dW,co,cp,cq,G,H,dX,a0,cr int32
var dY,cs,a1,dZ,af,ct,ag,a2,cu,d0,cv,d1,d2,n,d3,a3 int32
var a4,cw,d4,cx,cy,cz,I,J,d5,a5,cA,d6,cB,a6,d7,ah int32
var cC,ai,a7,cD,d8,cE,d9,ea,o,c int32
cF= *_i32(a,uint32(l0)+168)
if cF!=0{goto x
}
a8= *_i32(a,uint32(l0)+152)
if a8==0{goto x
}
cG=Fn33548(m,l1,a8)
a=m.M
cH=m.ExcPending
if cH!=0{goto y
}
return cG
x:d=1
cI= *_i32(a,uint32(l0)+148)
cJ=Fn33548(m,l1,cI)
a=m.M
cK=m.ExcPending
if cK!=0{goto y
}
if cJ!=0{c=d
goto a
}
K= *_i32(a,uint32(l1)+4)
p= *_i32(a,uint32(l1))
cL= *_i32(a,uint32(p)+8)
aj=int32(*_i16(a,uint32(p)+4))
if aj<0{goto z
}
a9=aj>>5
A:if uint32(a9)<=uint32(K){L=65535
goto l
}
cM= *_i32(a,uint32(p)+16)
if aj&2!=0{goto B
}
ba=cM
C:ak=int32(*_u16(a,uint32(K<<1+ba)))
if ak&64512!=55296{L=ak
goto l
}
cN= *_i32(a,uint32(l1)+8)
if cN<=K+1{L=ak
goto l
}
cO=Fn35538(m,p,K)
a=m.M
b=cO
D:if uint32(b)<=55295{goto E
}
if uint32(b)<=65535{goto F
}
if 1114111<uint32(b){N=4756
goto m
}
cR=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[204])))
cS=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+cR<<1)+uint32(_consts[205])))
N=b&31+cS<<2
m:cT=int32(*_u16(a,uint32(N<<1)+uint32(_consts[205])))
if cT&31==9{c=d
goto a
}
O= *_i32(a,uint32(l0)+168)
if O==0{goto G
}
al=0
bd=int32(*_u16(a,uint32(O)+4))
if bd&1!=0{e=al
goto b
}
cU= *_i32(a,uint32(O)+8)
be=base.I32_extend16_s(bd)
if be<0{goto H
}
bf=be>>5
I:if bf==0{e=al
goto b
}
bg= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+4)
if bg==q{e=al
goto b
}
r= *_i32(a,uint32(l1))
cV= *_i32(a,uint32(r)+8)
am=int32(*_i16(a,uint32(r)+4))
if am<0{goto J
}
bh=am>>5
K:if uint32(bh)<=uint32(q){P=65535
goto n
}
cW= *_i32(a,uint32(r)+16)
if am&2!=0{goto L
}
bi=cW
M:an=int32(*_u16(a,uint32(q<<1+bi)))
if an&64512!=55296{P=an
goto n
}
if bg<=q+1{P=an
goto n
}
cX=Fn35538(m,r,q)
a=m.M
Q=cX
N:ao=Fn35538(m,O,0)
a=m.M
bk=base.B2i32(Q==ao)
if Q==ao{e=bk
goto b
}
cY=int32(*_u8(a,uint32(l1)+12))
if cY&1==0{e=bk
goto b
}
bl=1
cZ=Fn34913(m,Q,bl)
a=m.M
c0=Fn34913(m,ao,bl)
a=m.M
e=base.B2i32(cZ==c0)
b:if e!=0{c=d
goto a
}
c1= *_i32(a,uint32(l0)+168)
ap=c1- -64
aq=0
bm=int32(*_u16(a,uint32(ap)+4))
if bm&1!=0{f=aq
goto c
}
c2= *_i32(a,uint32(ap)+8)
bn=base.I32_extend16_s(bm)
if bn<0{goto O
}
bo=bn>>5
P:if bo==0{f=aq
goto c
}
bp= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(l1)+4)
if bp==s{f=aq
goto c
}
t= *_i32(a,uint32(l1))
c3= *_i32(a,uint32(t)+8)
ar=int32(*_i16(a,uint32(t)+4))
if ar<0{goto Q
}
bq=ar>>5
R:if uint32(bq)<=uint32(s){R=65535
goto o
}
c4= *_i32(a,uint32(t)+16)
if ar&2!=0{goto S
}
br=c4
T:as=int32(*_u16(a,uint32(s<<1+br)))
if as&64512!=55296{R=as
goto o
}
if bp<=s+1{R=as
goto o
}
c5=Fn35538(m,t,s)
a=m.M
S=c5
U:at=Fn35538(m,ap,0)
a=m.M
bt=base.B2i32(S==at)
if S==at{f=bt
goto c
}
c6=int32(*_u8(a,uint32(l1)+12))
if c6&1==0{f=bt
goto c
}
bu=1
c7=Fn34913(m,S,bu)
a=m.M
c8=Fn34913(m,at,bu)
a=m.M
f=base.B2i32(c7==c8)
c:if f!=0{c=d
goto a
}
c9= *_i32(a,uint32(l0)+168)
au=c9+128
av=0
bv=int32(*_u16(a,uint32(au)+4))
if bv&1!=0{g=av
goto d
}
da= *_i32(a,uint32(au)+8)
bw=base.I32_extend16_s(bv)
if bw<0{goto V
}
bx=bw>>5
W:if bx==0{g=av
goto d
}
by= *_i32(a,uint32(l1)+8)
u= *_i32(a,uint32(l1)+4)
if by==u{g=av
goto d
}
v= *_i32(a,uint32(l1))
db= *_i32(a,uint32(v)+8)
aw=int32(*_i16(a,uint32(v)+4))
if aw<0{goto X
}
bz=aw>>5
Y:if uint32(bz)<=uint32(u){T=65535
goto p
}
dc= *_i32(a,uint32(v)+16)
if aw&2!=0{goto Z
}
bA=dc
aa:ax=int32(*_u16(a,uint32(u<<1+bA)))
if ax&64512!=55296{T=ax
goto p
}
if by<=u+1{T=ax
goto p
}
dd=Fn35538(m,v,u)
a=m.M
U=dd
ab:ay=Fn35538(m,au,0)
a=m.M
bC=base.B2i32(U==ay)
if U==ay{g=bC
goto d
}
de=int32(*_u8(a,uint32(l1)+12))
if de&1==0{g=bC
goto d
}
bD=1
df=Fn34913(m,U,bD)
a=m.M
dg=Fn34913(m,ay,bD)
a=m.M
g=base.B2i32(df==dg)
d:if g!=0{c=d
goto a
}
dh= *_i32(a,uint32(l0)+168)
az=dh+192
aA=0
bE=int32(*_u16(a,uint32(az)+4))
if bE&1!=0{h=aA
goto e
}
di= *_i32(a,uint32(az)+8)
bF=base.I32_extend16_s(bE)
if bF<0{goto ac
}
bG=bF>>5
ad:if bG==0{h=aA
goto e
}
bH= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(l1)+4)
if bH==w{h=aA
goto e
}
x= *_i32(a,uint32(l1))
dj= *_i32(a,uint32(x)+8)
aB=int32(*_i16(a,uint32(x)+4))
if aB<0{goto ae
}
bI=aB>>5
af:if uint32(bI)<=uint32(w){V=65535
goto q
}
dk= *_i32(a,uint32(x)+16)
if aB&2!=0{goto ag
}
bJ=dk
ah:aC=int32(*_u16(a,uint32(w<<1+bJ)))
if aC&64512!=55296{V=aC
goto q
}
if bH<=w+1{V=aC
goto q
}
dl=Fn35538(m,x,w)
a=m.M
W=dl
ai:aD=Fn35538(m,az,0)
a=m.M
bL=base.B2i32(W==aD)
if W==aD{h=bL
goto e
}
dm=int32(*_u8(a,uint32(l1)+12))
if dm&1==0{h=bL
goto e
}
bM=1
dn=Fn34913(m,W,bM)
a=m.M
do=Fn34913(m,aD,bM)
a=m.M
h=base.B2i32(dn==do)
e:if h!=0{c=d
goto a
}
dp= *_i32(a,uint32(l0)+168)
aE=dp+256
aF=0
bN=int32(*_u16(a,uint32(aE)+4))
if bN&1!=0{i=aF
goto f
}
dq= *_i32(a,uint32(aE)+8)
bO=base.I32_extend16_s(bN)
if bO<0{goto aj
}
bP=bO>>5
ak:if bP==0{i=aF
goto f
}
bQ= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l1)+4)
if bQ==y{i=aF
goto f
}
z= *_i32(a,uint32(l1))
dr= *_i32(a,uint32(z)+8)
aG=int32(*_i16(a,uint32(z)+4))
if aG<0{goto al
}
bR=aG>>5
am:if uint32(bR)<=uint32(y){X=65535
goto r
}
ds= *_i32(a,uint32(z)+16)
if aG&2!=0{goto an
}
bS=ds
ao:aH=int32(*_u16(a,uint32(y<<1+bS)))
if aH&64512!=55296{X=aH
goto r
}
if bQ<=y+1{X=aH
goto r
}
dt=Fn35538(m,z,y)
a=m.M
Y=dt
ap:aI=Fn35538(m,aE,0)
a=m.M
bU=base.B2i32(Y==aI)
if Y==aI{i=bU
goto f
}
du=int32(*_u8(a,uint32(l1)+12))
if du&1==0{i=bU
goto f
}
bV=1
dv=Fn34913(m,Y,bV)
a=m.M
dw=Fn34913(m,aI,bV)
a=m.M
i=base.B2i32(dv==dw)
f:if i!=0{c=d
goto a
}
dx= *_i32(a,uint32(l0)+168)
aJ=dx+320
aK=0
bW=int32(*_u16(a,uint32(aJ)+4))
if bW&1!=0{j=aK
goto g
}
dy= *_i32(a,uint32(aJ)+8)
bX=base.I32_extend16_s(bW)
if bX<0{goto aq
}
bY=bX>>5
ar:if bY==0{j=aK
goto g
}
bZ= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
if bZ==A{j=aK
goto g
}
B= *_i32(a,uint32(l1))
dz= *_i32(a,uint32(B)+8)
aL=int32(*_i16(a,uint32(B)+4))
if aL<0{goto as
}
b0=aL>>5
at:if uint32(b0)<=uint32(A){Z=65535
goto s
}
dA= *_i32(a,uint32(B)+16)
if aL&2!=0{goto au
}
b1=dA
av:aM=int32(*_u16(a,uint32(A<<1+b1)))
if aM&64512!=55296{Z=aM
goto s
}
if bZ<=A+1{Z=aM
goto s
}
dB=Fn35538(m,B,A)
a=m.M
aa=dB
aw:aN=Fn35538(m,aJ,0)
a=m.M
b3=base.B2i32(aa==aN)
if aa==aN{j=b3
goto g
}
dC=int32(*_u8(a,uint32(l1)+12))
if dC&1==0{j=b3
goto g
}
b4=1
dD=Fn34913(m,aa,b4)
a=m.M
dE=Fn34913(m,aN,b4)
a=m.M
j=base.B2i32(dD==dE)
g:if j!=0{c=d
goto a
}
dF= *_i32(a,uint32(l0)+168)
aO=dF+384
aP=0
b5=int32(*_u16(a,uint32(aO)+4))
if b5&1!=0{k=aP
goto h
}
dG= *_i32(a,uint32(aO)+8)
b6=base.I32_extend16_s(b5)
if b6<0{goto ax
}
b7=b6>>5
ay:if b7==0{k=aP
goto h
}
b8= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(l1)+4)
if b8==C{k=aP
goto h
}
D= *_i32(a,uint32(l1))
dH= *_i32(a,uint32(D)+8)
aQ=int32(*_i16(a,uint32(D)+4))
if aQ<0{goto az
}
b9=aQ>>5
aA:if uint32(b9)<=uint32(C){ab=65535
goto t
}
dI= *_i32(a,uint32(D)+16)
if aQ&2!=0{goto aB
}
ca=dI
aC:aR=int32(*_u16(a,uint32(C<<1+ca)))
if aR&64512!=55296{ab=aR
goto t
}
if b8<=C+1{ab=aR
goto t
}
dJ=Fn35538(m,D,C)
a=m.M
ac=dJ
aD:aS=Fn35538(m,aO,0)
a=m.M
cc=base.B2i32(ac==aS)
if ac==aS{k=cc
goto h
}
dK=int32(*_u8(a,uint32(l1)+12))
if dK&1==0{k=cc
goto h
}
cd=1
dL=Fn34913(m,ac,cd)
a=m.M
dM=Fn34913(m,aS,cd)
a=m.M
k=base.B2i32(dL==dM)
h:if k!=0{c=d
goto a
}
dN= *_i32(a,uint32(l0)+168)
aT=dN+448
aU=0
ce=int32(*_u16(a,uint32(aT)+4))
if ce&1!=0{l=aU
goto i
}
dO= *_i32(a,uint32(aT)+8)
cf=base.I32_extend16_s(ce)
if cf<0{goto aE
}
cg=cf>>5
aF:if cg==0{l=aU
goto i
}
ch= *_i32(a,uint32(l1)+8)
E= *_i32(a,uint32(l1)+4)
if ch==E{l=aU
goto i
}
F= *_i32(a,uint32(l1))
dP= *_i32(a,uint32(F)+8)
aV=int32(*_i16(a,uint32(F)+4))
if aV<0{goto aG
}
ci=aV>>5
aH:if uint32(ci)<=uint32(E){ad=65535
goto u
}
dQ= *_i32(a,uint32(F)+16)
if aV&2!=0{goto aI
}
cj=dQ
aJ:aW=int32(*_u16(a,uint32(E<<1+cj)))
if aW&64512!=55296{ad=aW
goto u
}
if ch<=E+1{ad=aW
goto u
}
dR=Fn35538(m,F,E)
a=m.M
ae=dR
aK:aX=Fn35538(m,aT,0)
a=m.M
cl=base.B2i32(ae==aX)
if ae==aX{l=cl
goto i
}
dS=int32(*_u8(a,uint32(l1)+12))
if dS&1==0{l=cl
goto i
}
cm=1
dT=Fn34913(m,ae,cm)
a=m.M
dU=Fn34913(m,aX,cm)
a=m.M
l=base.B2i32(dT==dU)
i:if l!=0{c=d
goto a
}
dV= *_i32(a,uint32(l0)+168)
aY=dV+512
aZ=0
cn=int32(*_u16(a,uint32(aY)+4))
if cn&1!=0{n=aZ
goto j
}
dW= *_i32(a,uint32(aY)+8)
co=base.I32_extend16_s(cn)
if co<0{goto aL
}
cp=co>>5
aM:if cp==0{n=aZ
goto j
}
cq= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(l1)+4)
if cq==G{n=aZ
goto j
}
H= *_i32(a,uint32(l1))
dX= *_i32(a,uint32(H)+8)
a0=int32(*_i16(a,uint32(H)+4))
if a0<0{goto aN
}
cr=a0>>5
aO:if uint32(cr)<=uint32(G){af=65535
goto v
}
dY= *_i32(a,uint32(H)+16)
if a0&2!=0{goto aP
}
cs=dY
aQ:a1=int32(*_u16(a,uint32(G<<1+cs)))
if a1&64512!=55296{af=a1
goto v
}
if cq<=G+1{af=a1
goto v
}
dZ=Fn35538(m,H,G)
a=m.M
ag=dZ
aR:a2=Fn35538(m,aY,0)
a=m.M
cu=base.B2i32(ag==a2)
if ag==a2{n=cu
goto j
}
d0=int32(*_u8(a,uint32(l1)+12))
if d0&1==0{n=cu
goto j
}
cv=1
d1=Fn34913(m,ag,cv)
a=m.M
d2=Fn34913(m,a2,cv)
a=m.M
n=base.B2i32(d1==d2)
j:if n!=0{c=d
goto a
}
d3= *_i32(a,uint32(l0)+168)
a3=d3+576
a4=0
cw=int32(*_u16(a,uint32(a3)+4))
if cw&1!=0{o=a4
goto k
}
d4= *_i32(a,uint32(a3)+8)
cx=base.I32_extend16_s(cw)
if cx<0{goto aS
}
cy=cx>>5
aT:if cy==0{o=a4
goto k
}
cz= *_i32(a,uint32(l1)+8)
I= *_i32(a,uint32(l1)+4)
if cz==I{o=a4
goto k
}
J= *_i32(a,uint32(l1))
d5= *_i32(a,uint32(J)+8)
a5=int32(*_i16(a,uint32(J)+4))
if a5<0{goto aU
}
cA=a5>>5
aV:if uint32(cA)<=uint32(I){ah=65535
goto w
}
d6= *_i32(a,uint32(J)+16)
if a5&2!=0{goto aW
}
cB=d6
aX:a6=int32(*_u16(a,uint32(I<<1+cB)))
if a6&64512!=55296{ah=a6
goto w
}
if cz<=I+1{ah=a6
goto w
}
d7=Fn35538(m,J,I)
a=m.M
ai=d7
aY:a7=Fn35538(m,a3,0)
a=m.M
cD=base.B2i32(ai==a7)
if ai==a7{o=cD
goto k
}
d8=int32(*_u8(a,uint32(l1)+12))
if d8&1==0{o=cD
goto k
}
cE=1
d9=Fn34913(m,ai,cE)
a=m.M
ea=Fn34913(m,a7,cE)
a=m.M
o=base.B2i32(d9==ea)
k:c=o
a:return c
y:return 0
l:if L&63488==55296{goto aZ
}
bb=L
a0:b=bb
goto D
z:a9=cL
goto A
B:ba=p+6
goto C
aZ:bb= -1
goto a0
E:cP=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[205])))
N=b&31+cP<<2
goto m
F:if uint32(b)<56320{goto a1
}
bc=0
a2:cQ=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+bc)+uint32(_consts[205])))
N=b&31+cQ<<2
goto m
a1:bc=640
goto a2
G:return 0
H:bf=cU
goto I
n:if P&63488==55296{goto a3
}
bj=P
a4:Q=bj
goto N
J:bh=cV
goto K
L:bi=r+6
goto M
a3:bj= -1
goto a4
O:bo=c2
goto P
o:if R&63488==55296{goto a5
}
bs=R
a6:S=bs
goto U
Q:bq=c3
goto R
S:br=t+6
goto T
a5:bs= -1
goto a6
V:bx=da
goto W
p:if T&63488==55296{goto a7
}
bB=T
a8:U=bB
goto ab
X:bz=db
goto Y
Z:bA=v+6
goto aa
a7:bB= -1
goto a8
ac:bG=di
goto ad
q:if V&63488==55296{goto a9
}
bK=V
ba:W=bK
goto ai
ae:bI=dj
goto af
ag:bJ=x+6
goto ah
a9:bK= -1
goto ba
aj:bP=dq
goto ak
r:if X&63488==55296{goto bb
}
bT=X
bc:Y=bT
goto ap
al:bR=dr
goto am
an:bS=z+6
goto ao
bb:bT= -1
goto bc
aq:bY=dy
goto ar
s:if Z&63488==55296{goto bd
}
b2=Z
be:aa=b2
goto aw
as:b0=dz
goto at
au:b1=B+6
goto av
bd:b2= -1
goto be
ax:b7=dG
goto ay
t:if ab&63488==55296{goto bf
}
cb=ab
bg:ac=cb
goto aD
az:b9=dH
goto aA
aB:ca=D+6
goto aC
bf:cb= -1
goto bg
aE:cg=dO
goto aF
u:if ad&63488==55296{goto bh
}
ck=ad
bi:ae=ck
goto aK
aG:ci=dP
goto aH
aI:cj=F+6
goto aJ
bh:ck= -1
goto bi
aL:cp=dW
goto aM
v:if af&63488==55296{goto bj
}
ct=af
bk:ag=ct
goto aR
aN:cr=dX
goto aO
aP:cs=H+6
goto aQ
bj:ct= -1
goto bk
aS:cy=d4
goto aT
w:if ah&63488==55296{goto bl
}
cC=ah
bm:ai=cC
goto aY
aU:cA=d5
goto aV
aW:cB=J+6
goto aX
bl:cC= -1
goto bm
}
func Fn32930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var x,ah,ai,aj,c,ak,b,k,al,am,an,ao,ap,y,aq,ar int32
var l,as,z,at,au,av,A,n,o,aw,ax,ay,p,B,q,e int32
var i,az,C,r,D,aA,aB,E,s,aC,aD,aE,F,G,t,H int32
var I,aF,aG,u,f,J,K,aH,L,N,aI,O,P,Q,v,R int32
var aJ,g,S,d,T,U,aK,V,aL,W,aM,aN,aO,X,Y,Z int32
var aa,aP,ab,aQ,aR,aS,j int32
var w,ac,ad,ae,aT,aU,aV,aW,aX,aY,h,af int64
var ag float64
x=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto g
}
aj=m.G0
c=aj-16
m.G0=c
ak= *_i32(a,uint32(l8))
if 0<ak{j=x
goto c
}
if 1<uint32(l1){goto a
}
if 11<uint32(l3){goto a
}
if l4<=0{goto a
}
if uint32(l7-32)<4294967292{goto a
}
if 86399999<uint32(l6){goto a
}
if uint32((l5-8)&255)<249{goto a
}
if l4<=l7{goto h
}
a: *_i32(a,uint32(l8))=1
j=x
c:m.G0=c+16
return j
g:base.Wasm_trap_unreachable()
for{}
h:if l1!=0{goto i
}
b=0-l2
j:k= *_i32(a,uint32(l0)+100)
if k==0{goto d
}
al= *_i32(a,uint32(l0)+112)
if b<al{goto d
}
am= *_i32(a,uint32(k))
an= *_i32(a,uint32(am)+20)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,k,l1,b,l3,l4,l5,l6,l7,l8)
a=m.M
ap=m.ExcPending
if ap!=0{goto k
}
j=ao
goto c
i:b=l2
goto j
d:w=base.I64_extend_i32_s(b)-1
ac=w*365
if 0<b{goto l
}
l=0-b
as=base.I32_div_u_s(l,int32(400))
z= -1
at=base.I32_div_u_s(l,int32(100))
ad=base.I64_extend_i32_s(1721422-int32(uint32(l)>>2))+base.I64_extend_i32_s(as^z)+ac
ae=base.I64_extend_i32_s(at^z)
m:if b&3!=0{n=0
goto e
}
au=base.I32_rem_s(b,int32(100))
if au!=0{n=12
goto e
}
av=base.I32_rem_s(b,int32(400))
if av!=0{goto n
}
A=12
o:n=A
e:aT=int64(*_i16(a,uint32(l3<<1+n<<1)+uint32(_consts[206])))
o=c+12
aw=int32(*_u16(a,uint32(l0)+72))
ax=int32(*_u16(a,uint32(l0)+70))
ay=int32(*_u16(a,uint32(l0)+68))
p=base.I32_extend16_s(aw+(ax+ay))
if 0<p{goto p
}
aa= *_i32(a,uint32(l0)+92)
aP= *_i32(a,uint32(aa))
*_i32(a,uint32(o))=aP*1000
ab=aa+4
q:aQ= *_i32(a,uint32(ab))
*_i32(a,uint32(c+8))=aQ*1000
aR= *_i32(a,uint32(c)+8)
aS= *_i32(a,uint32(c)+12)
j=aR+aS
goto c
k:return 0
l:y=base.I32_wrap_i64(w)
aq=base.I32_div_u_s(y,int32(400))
ar=base.I32_div_u_s(y,int32(100))
ad=base.I64_extend_i32_u(aq)+(ac+int64(uint64(w)>>2)&1073741823)+1721423
ae=base.I64_extend_i32_u(ar)
goto m
n:A=0
goto o
p:ag=base.F64_floor(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_u(l6)+(aT+(base.I64_extend_i32_s(l4)+ad-ae)-2440586)*86400000),float64(1000)))
B=int32(*_i16(a,uint32(l0)+68))
q=p
e=p&65535-1
r:i=q-1
if base.I32_extend16_s(q)<=B{goto s
}
r=base.I32_extend16_s(i-B)
D=int32(*_i16(a,uint32(l0)+70))
if r<D{goto t
}
aB= *_i32(a,uint32(l0)+84)
E=aB+base.I32_extend16_s(r-D)<<3
aX=int64(*_u32(a,uint32(E)))
aY=int64(*_u32(a,uint32(E+4)))
h=aX<<32|aY
f:if base.F64_ge(ag,base.F64_convert_i64_s(h-86400))==0{af=h
goto u
}
if e==0{goto v
}
F= *_i32(a,uint32(l0)+92)
G= *_i32(a,uint32(l0)+96)
t=1
H=int32(*_u8(a,uint32(G+(e-t)&65535)))
I=F+H<<3
aF= *_i32(a,uint32(I)+4)
aG= *_i32(a,uint32(I))
u=F
f=aF+aG
J=G
K=H<<(uint(t)%32)|t
w:aH= *_i32(a,uint32(K<<2+u))
L=0
N=base.B2i32(aH==L)
aI=int32(*_u8(a,uint32(J+i&65535)))
O=u+aI<<3
P= *_i32(a,uint32(O)+4)
Q=base.B2i32(P!=L)
v=N&Q
R=Q|N^1
aJ= *_i32(a,uint32(O))
g=P+aJ
if f<=g{goto x
}
if R&1!=0{goto y
}
if v&0!=0{goto z
}
if v!=0{goto A
}
S=g
B:d=S
b:af=h+base.I64_extend_i32_s(d)
u:if base.F64_ge(ag,base.F64_convert_i64_s(af))!=0{goto C
}
T=base.I32_extend16_s(e)
if 0<T{q=T
e=e-1
goto r
}
U= *_i32(a,uint32(l0)+92)
aK= *_i32(a,uint32(U))
*_i32(a,uint32(o))=aK*1000
Y=U
Z=1
D:ab=Z<<2+Y
goto q
C:V= *_i32(a,uint32(l0)+92)
aL= *_i32(a,uint32(l0)+96)
W=aL+i&65535
aM=int32(*_u8(a,uint32(W)))
aN= *_i32(a,uint32(V+aM<<3))
*_i32(a,uint32(o))=aN*1000
aO=int32(*_u8(a,uint32(W)))
X=1
Y=V
Z=aO<<(uint(X)%32)|X
goto D
s:az= *_i32(a,uint32(l0)+76)
C=az+i&65535<<3
aU=int64(*_u32(a,uint32(C)))
aV=int64(*_u32(a,uint32(C+4)))
h=aU<<32|aV
goto f
t:aA= *_i32(a,uint32(l0)+80)
aW=int64(*_i32(a,uint32(aA+r<<2)))
h=aW
goto f
v:s= *_i32(a,uint32(l0)+92)
aC= *_i32(a,uint32(s)+4)
aD= *_i32(a,uint32(s))
aE= *_i32(a,uint32(l0)+96)
u=s
f=aC+aD
J=aE
K=1
goto w
x:if 0&R!=0{d=f
goto b
}
if 1&v!=0{d=f
goto b
}
d=g
goto b
y:d=g
goto b
z:d=g
goto b
A:S=f
goto B
}
func Fn32965(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,c,f,r,g,s,h,t,u,d,i,j,k,l,v,w int32
var x,b,y,z,e,n,A,o,B,p,C,D,E int32
_=D
q=m.G0
c=q+ -64
m.G0=c
f= *_i32(a,uint32(l0)+112)
r= *_i32(a,uint32(l0)+116)
if f==r{goto b
}
u= *_i32(a,uint32(l0)+108)
d=u
c:if d!=0{goto d
}
j=0
*_i32(a,uint32(l0)+116)=j
k=j
e: *_i32(a,uint32(l0)+112)=k
l=l0+l1<<2+80
v= *_i32(a,uint32(l))
if v!=0{goto f
}
g: *_i32(a,uint32(l))=l2
h:m.G0=c- -64
return
b:g=f+10
*_i32(a,uint32(l0)+116)=g
s= *_i32(a,uint32(l0)+108)
h=Fn34279(m,s,g<<2)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+108)=h
d=h
goto c
}
a:return
d:i= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(d+i<<2))=l2
k=i+1
goto e
f:w= *_i32(a,uint32(l0)+104)
x= *_i32(a,uint32(w)+168)
b=Fn35514(m,c,x+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+8)
e=int32(*_i16(a,uint32(b)+4))
if e<0{goto i
}
n=e>>5
j:if n!=0{goto k
}
p=65535
l:C=int32(*_u16(a,uint32(l2)+14))
D=Fn35521(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if C!=p&65535{goto h
}
goto g
i:n=z
goto j
k:A= *_i32(a,uint32(b)+16)
if e&2!=0{goto m
}
o=A
n:B=int32(*_u16(a,uint32(o)))
p=B
goto l
m:o=b+6
goto n
}
func Fn32981(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,d,e,n,o,p,q,r,s,t,f,u,v int32
var c,w,x,y,z,g,A,h,i,B,C,D,E,F,G,H int32
var I,J,K int32
_,_,_,_,_,_=r,u,y,B,H,J
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-80
m.G0=b
d=int32(*_u16(a,uint32(l1)+4))
if d&1!=0{goto d
}
e=d&30
e: *_u16(a,uint32(l1)+4)=uint16(e)
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+52)
p=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_u16(a,uint32(b)+12)=uint16(p)
r=Fn35502(m,l1,b+12,0,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=2
*_u16(a,uint32(b)+16)=uint16(t)
*_i32(a,uint32(b)+12)=26254004
f= *_i32(a,uint32(l0)+8)
if f!=0{goto f
}
c= *_i32(a,uint32(l0)+12)
if c==0{goto b
}
w= *_i32(a,uint32(c))
x= *_i32(a,uint32(w)+272)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,c,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:g=0
A= *_i32(a,uint32(b)+20)
h=int32(*_i16(a,uint32(b)+16))
if h<g{goto g
}
i=h>>5
h:B=Fn35560(m,l1,b+12,g,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+52)
F=m.T0[E].(func(*base.Module,int32)int32)(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_u16(a,uint32(b)+78)=uint16(F)
H=Fn35502(m,l1,b+78,0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35521(m,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
d:e=2
goto e
a:return
f:u=Fn35515(m,b+12,f+4,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:i=A
goto h
}
func Fn33487(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,g,o,p,q,b,c,h,i,r,j,s,d,t int32
var u,v,e,w,x,f,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
_,_,_,_=B,D,F,H
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
*_i32(a,uint32(l0))=25883752
g= *_i32(a,uint32(l0)+320)
if g!=0{goto d
}
e:b= *_i32(a,uint32(l0)+344)
if b!=0{goto f
}
g:d= *_i32(a,uint32(l0)+324)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+348)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l0)+356)
if f!=0{goto l
}
b:B=Fn34397(m,l0+284)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn35521(m,l0+220)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35521(m,l0+156)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35521(m,l0+92)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn31848(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=m.G0
m.G0=L+32
return J
c:base.Wasm_trap_unreachable()
for{}
d:o=Fn33454(m,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn33742(m,o)
a=m.M
q=m.ExcPending
if q==0{goto e
}
a:return 0
f:c=0
m:h=c+b
i= *_i32(a,uint32(h))
if i!=0{goto n
}
o:j=c+4
if j!=152{c=j
goto m
}
Fn34280(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto g
n:Fn34825(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(h))=0
goto o
h:t= *_i32(a,uint32(d))
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32))(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
j:Fn33477(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn33742(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto k
l:y= *_i32(a,uint32(f))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn33555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,p,b,q,g,r,s,h,t,u,i,v,w,x,y,j int32
var z,A,d,k,B,e,l,n,o,C,c int32
f=0
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l1))
if f<q{c=f
goto a
}
g=1
r=int32(*_i8(a,uint32(l0+101)))
s=int32(*_i8(a,uint32(l0+119)))
if s<r{goto c
}
h=19
d:if h!=19{goto b
}
t=int32(*_i8(a,uint32(l0+100)))
u=int32(*_i8(a,uint32(l0+119)))
if u<t{goto e
}
i=19
f:if i!=19{goto b
}
v=int32(*_i8(a,uint32(l0)+119))
if v<=0{goto g
}
w= *_i32(a,uint32(l0)+80)
c=w
a:m.G0=b+16
return c
b:x=int32(*_i8(a,uint32(l0)+100))
if 0<x{goto h
}
j=g
i:z=int32(*_i8(a,uint32(l0)+101))
if 0<z{goto j
}
d=1
k: *_i32(a,uint32(b)+12)=d
switch j{case 0:goto l
case 1:goto m
default:}
*_i32(a,uint32(l1))=1
n:c=0
goto a
c:h=g
goto d
e:i=0
goto f
g:c=1970
goto a
h:y= *_i32(a,uint32(l0)+4)
j=y
goto i
j:A= *_i32(a,uint32(l0)+8)
d=A
goto k
l:e=0
l=1912
n=e-d
o=l+n
*_i32(a,uint32(b+12))=o
if base.B2i32(n<e)^base.B2i32(o<l)!=0{goto o
}
C= *_i32(a,uint32(b)+12)
c=C
goto a
m:k=d+1911
*_i32(a,uint32(b+12))=k
if 0^base.B2i32(k<d)==0{B= *_i32(a,uint32(b)+12)
c=B
goto a
}
*_i32(a,uint32(l1))=1
goto n
o: *_i32(a,uint32(l1))=1
c=e
goto a
}
func Fn33902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,b,B,e,C,q,g,D,E,F,G,H,d,k,I,J int32
var r,K,L,N,O,P,Q,s,l,h,i,R,n,o,S,p int32
var t,c,u,v,w,f,j,x,y,T,U,V,W,z,X,Y int32
var Z,aa,ab,ac,ad,ae int32
_,_,_,_=N,Z,ab,ad
A=m.G0
b=A-128
m.G0=b
B= *_i32(a,uint32(l3))
if B<=0{goto f
}
g:k=0
d:I= *_i32(a,uint32(l3))
if I<=0{goto h
}
i:m.G0=b+128
return l2
f:if l0==0{goto j
}
e=3
C= *_i32(a,uint32(l0)+4)
if C!=944111087{d=e
goto a
}
q= *_i32(a,uint32(l0)+12)
if q==0{k=l0
goto d
}
g= *_i32(a,uint32(q))
if g==0{d=e
goto a
}
D= *_i32(a,uint32(g))
if D!=944111087{d=e
goto a
}
E=int32(*_u8(a,uint32(g)+4))
if E!=2{d=e
goto a
}
F=int32(*_u8(a,uint32(g)+5))
if F!=0{d=e
goto a
}
G=int32(*_u8(a,uint32(g)+6))
if G!=0{d=e
goto a
}
H=int32(*_u8(a,uint32(g)+7))
if H==0{k=l0
goto d
}
d=e
a: *_i32(a,uint32(l3))=d
goto g
j:d=1
goto a
h: *_i32(a,uint32(b)+64)=26254004
J=2
*_u16(a,uint32(b)+68)=uint16(J)
r= *(*int32)(unsafe.Add(a,_consts[207]))
K= *_i32(a,uint32(r))
L= *_i32(a,uint32(K)+12)
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,l1,b- -64,l3)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
P=2
*_u16(a,uint32(b)+4)=uint16(P)
*_i32(a,uint32(b))=26254004
Q= *_i32(a,uint32(b)+72)
s=int32(*_i16(a,uint32(b)+68))
if s<0{goto k
}
l=s>>5
l:if 0<l{goto m
}
n:z= *(*int32)(unsafe.Add(a,_consts[207]))
X= *_i32(a,uint32(z))
Y= *_i32(a,uint32(X)+12)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,z,b,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
ab=Fn35521(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
ad=Fn35521(m,b- -64)
a=m.M
ae=m.ExcPending
if ae==0{goto i
}
c:return 0
k:l=Q
goto l
m:h=0
o:i=b- -64
R= *_i32(a,uint32(i)+8)
n=int32(*_i16(a,uint32(i)+4))
if n<0{goto p
}
o=n>>5
q:if uint32(o)<=uint32(h){f=65535
goto b
}
S= *_i32(a,uint32(i)+16)
if n&2!=0{goto r
}
p=S
s:t=p+h<<1
c=int32(*_u16(a,uint32(t)))
if c&63488!=55296{f=c
goto b
}
if c&1024==0{goto t
}
if h<=0{f=c
goto b
}
w=int32(*_u16(a,uint32(t-2)))
if w&64512!=55296{f=c
goto b
}
f=c+w<<10-56613888
b:j=f
u:if uint32(j)<65536{goto v
}
x=2
w:y=x+h
T=Fn35583(m,j,5)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if T==0{goto x
}
e:if y<l{h=y
goto o
}
goto n
p:o=R
goto q
r:p=i+6
goto s
t:u=h+1
if u==o{f=c
goto b
}
v=int32(*_u16(a,uint32(p+u<<1)))
if v&64512!=56320{f=c
goto b
}
j=c<<10+v-56613888
goto u
v:x=1
goto w
x:V= *_i32(a,uint32(k)+12)
Fn33914(m,V,j,b)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
goto e
goto e
}
func Fn33905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,f,o,p,c,q,g,r,h,d,s,e,t,i int32
var u,j,v,w,x,y,k int32
var z int64
_,_=v,x
l=m.G0
b=l-160
m.G0=b
if l3<= -2{goto c
}
if l3<0{goto d
}
f=l3
e: *_i32(a,uint32(b)+92)=f
*_i32(a,uint32(b)+88)=l2
z= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=z
Fn35523(m,b+96,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=2
*_u16(a,uint32(b)+28)=uint16(p)
*_i32(a,uint32(b)+24)=26254004
c=Fn33903(m,l0,l1,b+96,b+24,l6)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
r= *_i32(a,uint32(l6))
if r<=g{goto f
}
j=g
g:v=Fn35521(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn35521(m,b+96)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=j
h:m.G0=b+160
return k
c: *_i32(a,uint32(l6))=1
k=0
goto h
d:n=Fn37997(m,l2)
a=m.M
f=n
goto e
a:return 0
f:h=0
*_i32(a,uint32(b)+20)=h
d=int32(*_i16(a,uint32(b)+28))
if d&17!=0{e=h
goto b
}
if d&2!=0{e=c+6
goto b
}
s= *_i32(a,uint32(c)+16)
e=s
b:t= *_i32(a,uint32(c)+8)
if d<0{goto i
}
i=d>>5
j:Fn35786(m,l4,l5,b+20,e,i,-1,l6)
a=m.M
u= *_i32(a,uint32(b)+20)
j=u
goto g
i:i=t
goto j
}
func Fn33979(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,q,r,s,d,b,t,u,v,w,f,l,x,e,y,z int32
var A,g,B,c,C,D,n,E,F,G,H,I,J,K,L,N int32
var O,o,P,h,p,Q,R,S int32
var i,j int64
_,_=u,R
k=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
d=s-160
m.G0=d
b=d+8
i=0
*_i64(a,uint32(b)+24)=i
t=0
*_u8(a,uint32(b)+20)=uint8(t)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=d+60
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
u=Fn35438(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+80)
if w<=0{goto c
}
f=k
l=k
f:x= *_i32(a,uint32(l0)+76)
e= *_i32(a,uint32(x+f))
y= *_i32(a,uint32(e))
z= *_i32(a,uint32(y)+60)
m.T0[z].(func(*base.Module,int32,int32))(m,e,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g= *_i32(a,uint32(e)+68)
if g==0{goto b
}
B= *_i32(a,uint32(g))
if B!=26253720{goto g
}
Fn35443(m,b,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:Fn35434(m,l1,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1)+16)
if O!=1{h=0
goto d
}
o= *_i32(a,uint32(l1)+44)
if o==0{h=1
goto d
}
P= *_i32(a,uint32(o)+4)
h=base.B2i32(P==0)
d:if h==0{goto c
}
p=l+1
Q= *_i32(a,uint32(l0)+80)
if p<Q{f=f+4
l=p
goto f
}
c:R=Fn35414(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=d+160
return
e:base.Wasm_trap_unreachable()
for{}
a:return
g:c=Fn34278(m,152)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto b
}
j=0
*_i64(a,uint32(c)+24)=j
D=0
*_u8(a,uint32(c)+20)=uint8(D)
*_i64(a,uint32(c)+12)=4294967321
*_i64(a,uint32(c)+32)=j
*_i64(a,uint32(c)+40)=j
*_i64(a,uint32(c)+48)=4785074604081152
*_i32(a,uint32(c)+8)=c+52
*_i32(a,uint32(c)+4)=26253776
*_i32(a,uint32(c))=26253720
n= *_i32(a,uint32(e)+68)
E= *_i32(a,uint32(n)+4)
F= *_i32(a,uint32(E)+20)
m.T0[F].(func(*base.Module,int32,int32))(m,n+4,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn35443(m,b,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn35414(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn33742(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn33993(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,E,F,G,o,f,p,h,H,I,J,c,q,K int32
var L,r,N,O,P,Q,s,t,i,e,R,j,k,S,l,u int32
var b,v,w,x,d,g,y,z,T,n,U,V,W,X,Y,Z int32
var A,aa int32
_,_=E,V
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
m.G0=D-32
E=Fn35438(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(G)+4)
if 0<o{goto g
}
h:aa=m.G0
m.G0=aa+32
return l1
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:f=0
i:p= *_i32(a,uint32(l0)+4)
h=0
if f<h{c=h
goto c
}
H= *_i32(a,uint32(p)+4)
if H<=f{c=h
goto c
}
I= *_i32(a,uint32(p)+12)
J= *_i32(a,uint32(I+f<<2))
c=J
c:if l2!=0{goto j
}
s= *_i32(a,uint32(c)+96)
if 0<s{goto k
}
d:A=f+1
if o!=A{f=A
goto i
}
goto h
j:q= *_i32(a,uint32(c)+16)
K= *_i32(a,uint32(q))
L= *_i32(a,uint32(K)+20)
r=m.T0[L].(func(*base.Module,int32)int32)(m,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(r))
P= *_i32(a,uint32(O)+16)
m.T0[P].(func(*base.Module,int32,int32))(m,r,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
k:t= *_i32(a,uint32(c)+92)
i=c+20
e=t
l:R= *_i32(a,uint32(i)+8)
j=int32(*_i16(a,uint32(i)+4))
if j<0{goto m
}
k=j>>5
n:if uint32(k)<=uint32(e){d=65535
goto b
}
S= *_i32(a,uint32(i)+16)
if j&2!=0{goto o
}
l=S
p:u=l+e<<1
b=int32(*_u16(a,uint32(u)))
if b&63488!=55296{d=b
goto b
}
if b&1024==0{goto q
}
if e<=0{d=b
goto b
}
x=int32(*_u16(a,uint32(u-2)))
if x&64512!=55296{d=b
goto b
}
d=b+x<<10-56613888
b:g=d
r:if uint32(g)<65536{goto s
}
y=2
t:z=y+e
T= *_i32(a,uint32(c)+104)
n=Fn33996(m,T,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if n==0{goto u
}
X= *_i32(a,uint32(n))
Y= *_i32(a,uint32(X)+20)
m.T0[Y].(func(*base.Module,int32,int32))(m,n,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:if z<s+t{e=z
goto l
}
goto d
m:k=R
goto n
o:l=c+26
goto p
q:v=e+1
if v==k{d=b
goto b
}
w=int32(*_u16(a,uint32(l+v<<1)))
if w&64512!=56320{d=b
goto b
}
g=b<<10+w-56613888
goto r
s:y=1
goto t
u:V=Fn35407(m,l1,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
goto e
}
func Fn34360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,j,b,k,l,n,f,o,p,q,r,d,h,s,t,u int32
var v,w,i,x,y,g,z,A,B,e int32
var C int64
_=v
c=0
j=m.G0
b=j-96
m.G0=b
k= *_i32(a,uint32(l4))
if c<k{e=c
goto b
}
if 0<=l3{goto e
}
f: *_i32(a,uint32(l4))=1
e=c
b:m.G0=b+96
return e
c:if l0==0{goto g
}
f=l0
h: *_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b)+28)=f
o=Fn37997(m,f)
a=m.M
*_i32(a,uint32(b)+32)=o
C= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+8)=C
Fn35302(m,b+36,b+8,b+92)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+92)
if 0<q{goto i
}
r= *_i32(a,uint32(b)+88)
if r==0{goto j
}
d:i= *_i32(a,uint32(b)+36)
x=Fn34361(m,8859707,l1,25896531,0,i,i,l2,l3,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=x
k:z=int32(*_u8(a,uint32(b)+44))
if z==0{e=g
goto b
}
A= *_i32(a,uint32(b)+36)
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=g
goto b
e:if l2!=0{goto c
}
if l3==0{goto c
}
goto f
g:l=Fn34392(m)
a=m.M
n=m.ExcPending
if n==0{f=l
goto h
}
a:return 0
i: *_i32(a,uint32(l4))=1
g=c
goto k
j:d=b+20
h=9005765
*_i32(a,uint32(d))=h
s=Fn37997(m,h)
a=m.M
*_i32(a,uint32(d)+4)=s
t= *_i32(a,uint32(d))
u= *_i32(a,uint32(d)+4)
v=Fn34270(m,b+36,t,u,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
goto d
}
func Fn34576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,o,p,q,e,r,s,t,u,v,f,w,x,c,y,z int32
var b,A,B,C,D,E,F,G,H,I,k,J,K,L,N,l int32
var g,h,O,P,Q,i,n,R,S,T,U,V int32
var j int64
_,_,_=J,L,R
d= *_i32(a,uint32(l0))
if 1114112<=uint32(l2){goto f
}
p= *_i32(a,uint32(d)+40)
if p<=l2{goto g
}
e=int32(uint32(l2)>>4)
r=int32(*_u8(a,uint32(d+e)+52))
if r==0{goto h
}
u= *_i32(a,uint32(d)+12)
v= *_i32(a,uint32(d))
f=2
w= *_i32(a,uint32(v+e<<(uint(f)%32)))
x= *_i32(a,uint32(u+w<<(uint(f)%32)+l2&15<<(uint(f)%32)))
c=x
b:if l1==0{goto d
}
if c&4194303!=0{goto d
}
y= *_i32(a,uint32(l0))
Fn35355(m,y,l2,l1|c,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
f:o= *_i32(a,uint32(d+36))
c=o
goto b
g:q= *_i32(a,uint32(d+44))
c=q
goto b
h:s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s+e<<2))
c=t
goto b
d:if c&2097152==0{goto i
}
l=l0+8
g=c&2097151
h=0
if g<h{i=h
goto e
}
O= *_i32(a,uint32(l)+4)
if O<=g{i=h
goto e
}
P= *_i32(a,uint32(l)+12)
Q= *_i32(a,uint32(P+g<<2))
i=Q
e:n=i
j:R=Fn35407(m,n,l1)
a=m.M
S=m.ExcPending
if S==0{return
}
a:return
c:return
k:T=Fn35414(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn33742(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
i:b=Fn34278(m,152)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto l
}
j=0
*_i64(a,uint32(b)+24)=j
C=0
*_u8(a,uint32(b)+20)=uint8(C)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
D= *_i32(a,uint32(l3))
if 0<D{goto k
}
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+12)
Fn35355(m,E,l2,F|c&-4194304|2097152,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn35879(m,l0+8,b,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l3))
if 0<I{goto c
}
k=c&2097151
if k==0{n=b
goto j
}
J=Fn35407(m,b,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn35407(m,b,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
l:B= *_i32(a,uint32(l3))
if 0<B{goto c
}
*_i32(a,uint32(l3))=7
return
}
func Fn34699(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,b,d,j,k,l,e,n,o,p,c,q,r,s,t int32
var u,v,f,w int32
var g int64
_,_,_=k,o,r
h=2
*_u16(a,uint32(l0)+28)=uint16(h)
*_i32(a,uint32(l0)+24)=26254004
i= *_i32(a,uint32(l2))
if 0<i{goto b
}
g=0
*_i64(a,uint32(l0)+4)=g
*_i32(a,uint32(l0))=l1
*_i64(a,uint32(l0)+12)=g
b=0
*_i32(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+88)=g
*_u8(a,uint32(l0)+96)=uint8(b)
*_i32(a,uint32(l0)+100)=b
*_i32(a,uint32(l0)+103)=b
d=Fn34278(m,24)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d!=0{goto f
}
g: *_i32(a,uint32(l0)+108)=d
e=Fn34278(m,24)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto h
}
i: *_i32(a,uint32(l0)+112)=e
c=Fn34278(m,24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto j
}
c: *_i32(a,uint32(l0)+116)=c
t= *_i32(a,uint32(l2))
if 0<t{goto d
}
u= *_i32(a,uint32(l0)+108)
if u==0{goto e
}
if c==0{goto e
}
v= *_i32(a,uint32(l0)+112)
if v!=0{goto d
}
e: *_i32(a,uint32(l2))=7
d:f=l1-7
if 8<uint32(f){goto b
}
if int32(base.Ui32(int32(263))>>(uint(f)%32))&1==0{goto b
}
w=int32(*_u8(a,uint32(f)+uint32(_consts[208])))
*_i32(a,uint32(l0)+20)=w
b:return l0
a:return 0
f:k=Fn35870(m,d,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto g
h:o=Fn35870(m,e,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
j:r=Fn35870(m,c,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn34716(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,i,d,b,j,k,l,n,o,p,q,r,f,s,g,c int32
var t,u,v,w,x,y,z,A,B,h int32
e=Fn34278(m,120)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
if e!=0{goto c
}
q= *_i32(a,uint32(d))
if 0<q{goto b
}
*_i32(a,uint32(d))=7
return
a:return
b:return
d: *_i32(a,uint32(b)+100)=l2&65535
r= *_i32(a,uint32(l1)+8)
if r==0{goto e
}
f=Fn34278(m,120)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
if f==0{goto f
}
c=Fn34699(m,f,9,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u))
if v<=0{goto g
}
w=Fn34700(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h:z=Fn34700(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn33742(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
c:b=Fn34699(m,e,3,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k))
if l<=0{goto d
}
n=Fn34700(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
e: *_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(l1)+8)=b
return
g:h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(h)+4)=c
*_i32(a,uint32(c)+8)=h
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(c)+4)=l1
goto b
f: *_i32(a,uint32(g))=7
goto h
}
func Fn34879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,R,S,T,n,U,y,z,V,A,W,c,f,o,p,X int32
var Y,g,Z,B,aa,ab,ac,q,ad,C,D,ae,E,af,d,h int32
var r,s,ag,ah,t,ai,F,G,aj,i,H,ak,I,al,am,an int32
var u,ao,J,K,ap,L,aq,e,j,v,w,ar,as,x,at,N int32
var O,au,k,P,av,aw,l,Q,ax int32
b=l3
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
m.G0=T-32
n=l1+1
U= *_i32(a,uint32(l0)+492)
y=l0+U<<4+502
z=int32(*_u16(a,uint32(y)))
if uint32(z)<=uint32(n){goto a
}
V= *_i32(a,uint32(l0))
A= *_i32(a,uint32(V)+72)
W= *_i32(a,uint32(l0)+484)
c=W+n*24
f=n
o=z
h:p=c+4
X= *_i32(a,uint32(p))
if 0<=X{l=o
goto d
}
Y= *_i32(a,uint32(c+8))
if l2<Y{goto a
}
g= *_i32(a,uint32(c))
if g<=l2{l=o
goto d
}
Z= *_i32(a,uint32(c+16))
if Z==b{goto a
}
*_u8(a,uint32(A+g))=uint8(b)
B= *_i32(a,uint32(p))
*_u8(a,uint32(A-B))=uint8(b)
*_i32(a,uint32(p))=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto i
}
ac=m.G0
m.G0=ac-32
q=f+1
ad= *_i32(a,uint32(l0)+492)
C=l0+ad<<4+502
D=int32(*_u16(a,uint32(C)))
if uint32(D)<=uint32(q){goto b
}
ae= *_i32(a,uint32(l0))
E= *_i32(a,uint32(ae)+72)
af= *_i32(a,uint32(l0)+484)
d=af+q*24
h=q
r=D
j:s=d+4
ag= *_i32(a,uint32(s))
if 0<=ag{i=r
goto e
}
ah= *_i32(a,uint32(d+8))
if g<ah{goto b
}
t= *_i32(a,uint32(d))
if t<=g{i=r
goto e
}
ai= *_i32(a,uint32(d+16))
if ai==b{goto b
}
*_u8(a,uint32(E+t))=uint8(b)
F= *_i32(a,uint32(s))
*_u8(a,uint32(E-F))=uint8(b)
G=0
*_i32(a,uint32(s))=G
Fn34879(m,l0,h,t,b)
a=m.M
Fn34879(m,l0,h,G-F,b)
a=m.M
aj=int32(*_u16(a,uint32(C)))
i=aj
e:H=h+1
if uint32(H)<uint32(i&65535){d=d+24
h=H
r=i
goto j
}
b:ak=m.G0
m.G0=ak+32
I=0-B
al=m.G0
am=m.G4
if al-am<65536{goto k
}
an=m.G0
m.G0=an-32
u=f+1
ao= *_i32(a,uint32(l0)+492)
J=l0+ao<<4+502
K=int32(*_u16(a,uint32(J)))
if uint32(K)<=uint32(u){goto c
}
ap= *_i32(a,uint32(l0))
L= *_i32(a,uint32(ap)+72)
aq= *_i32(a,uint32(l0)+484)
e=aq+u*24
j=u
v=K
l:w=e+4
ar= *_i32(a,uint32(w))
if 0<=ar{k=v
goto f
}
as= *_i32(a,uint32(e+8))
if I<as{goto c
}
x= *_i32(a,uint32(e))
if x<=I{k=v
goto f
}
at= *_i32(a,uint32(e+16))
if at==b{goto c
}
*_u8(a,uint32(L+x))=uint8(b)
N= *_i32(a,uint32(w))
*_u8(a,uint32(L-N))=uint8(b)
O=0
*_i32(a,uint32(w))=O
Fn34879(m,l0,j,x,b)
a=m.M
Fn34879(m,l0,j,O-N,b)
a=m.M
au=int32(*_u16(a,uint32(J)))
k=au
f:P=j+1
if uint32(P)<uint32(k&65535){e=e+24
j=P
v=k
goto l
}
c:av=m.G0
m.G0=av+32
aw=int32(*_u16(a,uint32(y)))
l=aw
d:Q=f+1
if uint32(Q)<uint32(l&65535){c=c+24
f=Q
o=l
goto h
}
a:ax=m.G0
m.G0=ax+32
return
g:base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
}
func Fn34953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,h,b,v,i,c,j,k,w,d,e,l,n,x,o,p int32
var f,g,q,r,y,s,t int32
u= *_i32(a,uint32(l0)+24)
h=int32(*_u16(a,uint32(l0)+12))
if h&2!=0{goto b
}
b=u
c:v= *_i32(a,uint32(l0)+16)
i=base.I32_extend16_s(h)
if i<0{goto d
}
c=i>>5
e:j=l3+1
k= *_i32(a,uint32(l0)+72)
w= *_i32(a,uint32(k+l1<<3))
d=l1
e=0
l=w
f:n=j+l
if uint32(n)<uint32(c){goto g
}
o=65535
h:p=d+1
if l2<=p{goto a
}
f=k+8+d<<3
g=p
i:q= *_i32(a,uint32(f))
r=q+j
if uint32(r)<uint32(c){goto j
}
s=65535
k:if s&65535==o&65535{goto l
}
d=g
e=e+1
l=q
goto f
b:b=l0+14
goto c
d:c=v
goto e
m:return e+1
g:x=int32(*_u16(a,uint32(b+n<<1)))
o=x
goto h
a:goto m
j:y=int32(*_u16(a,uint32(b+r<<1)))
s=y
goto k
l:t=g+1
if l2<=t{goto a
}
f=f+8
g=t
goto i
}
func Fn35285(m*base.Module,l0 int32)int32{a:=m.M
var n,o,F,p,q,c,r,g,s,e,h,i,b,t,u,v int32
var G,w,j,d,x,H,I,y,z,J,A,l,k,f,B,C int32
var D,K,E int32
n= *_i32(a,uint32(l0)+20)
if n!=0{goto d
}
q= *_i32(a,uint32(l0)+8)
if q<=0{goto e
}
c=l0+8
r=q-1
*_i32(a,uint32(l0)+8)=r
g= *_i32(a,uint32(l0))
s=int32(*_i8(a,uint32(g+r)))
e=s&255
if s<0{goto f
}
f=e
g:B= *_i32(a,uint32(l0)+12)
if 0<B{goto h
}
C= *_i32(a,uint32(c))
if 1<C{goto i
}
D=C+base.B2i32(65535<f)
j: *_i32(a,uint32(l0)+12)=D
i:if 65536<=f{goto k
}
E=f
l:return E
d:o=0
*_i32(a,uint32(l0)+20)=o
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F-4
p= *_i32(a,uint32(l0)+12)
if o<p{goto m
}
n:return(int32(uint32(n)>>10)+55232)&65535
m: *_i32(a,uint32(l0)+12)=p-1
goto n
e:return-1
f:if e&192!=128{goto a
}
h= *_i32(a,uint32(c))
if h<=0{goto a
}
i=h-1
b=int32(*_u8(a,uint32(g+i)))
if uint32((b+62)&255)<=50{goto o
}
if i<=0{goto a
}
if-65<base.I32_extend8_s(b){goto a
}
w=e&63
j=h-2
d=int32(*_u8(a,uint32(g+j)))
if uint32((d+32)&255)<=20{goto p
}
if j<=0{goto a
}
if-65<base.I32_extend8_s(d){goto a
}
y=h-3
z=int32(*_u8(a,uint32(g+y)))
if 4<uint32((z+16)&255){goto a
}
J=int32(*_u8(a,uint32(int32(uint32(d)>>4))+uint32(_consts[209])))
A=z&7
if int32(uint32(J)>>(uint(A)%32))&1==0{goto a
}
*_i32(a,uint32(c))=y
l=d<<12&258048|A<<18|(b<<6&4032|w)
c:k=l
b:f=k
goto g
q:l=65533
goto c
a:goto q
o:if uint32(b)<=223{goto r
}
if uint32(b)<=239{goto s
}
u=b&7
v=int32(uint32(e)>>4)&11+26275337
t:G=int32(*_u8(a,uint32(v)))
if int32(uint32(G)>>(uint(u)%32))&1==0{goto a
}
*_i32(a,uint32(c))=i
k=65533
goto b
r: *_i32(a,uint32(c))=i
k=e&63|b<<6-12288
goto b
s:t=5
u=int32(uint32(e)>>(uint(t)%32))&t
v=b&15+9432376
goto t
p:if uint32(d)<=239{goto u
}
I=int32(*_u8(a,uint32(int32(uint32(b)>>4))+uint32(_consts[209])))
if int32(uint32(I)>>(uint(d&7)%32))&1==0{goto a
}
*_i32(a,uint32(c))=j
k=65533
goto b
u:x=d&15
H=int32(*_u8(a,uint32(x)+uint32(_consts[210])))
if int32(uint32(H)>>(uint(int32(uint32(b)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(c))=j
l=b<<6&4032|x<<12|w
goto c
h:D=B-1
goto j
k: *_i32(a,uint32(l0)+20)=f
K= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=K+4
E=f&1023|56320
goto l
}
func Fn35414(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,d,e,l,b,n,o,p,f,q,c,r,s,t int32
var g,u,v,w,h,x,y int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
d= *_i32(a,uint32(l0)+8)
e=l0+52
if d!=e{goto c
}
d:b= *_i32(a,uint32(l0)+24)
if b!=0{goto e
}
f:f= *_i32(a,uint32(l0)+28)
if e!=f{goto g
}
h:c= *_i32(a,uint32(l0)+44)
if c!=0{goto i
}
j:g= *_i32(a,uint32(l0)+48)
if g!=0{goto k
}
l:h= *_i32(a,uint32(l0)+36)
if h!=0{goto m
}
n:y=m.G0
m.G0=y+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:Fn34280(m,d)
a=m.M
l=m.ExcPending
if l==0{goto d
}
a:return 0
e:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+4)
m.T0[o].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto f
g:Fn34280(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto h
i:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto j
k:u=Fn35494(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn33742(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto l
m:Fn34280(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto n
}
func Fn35464(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,b,j,U,l,n,V,o,y,c,z,A,B,f,C,W int32
var i,h,X,D,E,Y,p,q,Z,r,F,d,G,H,I,g int32
var J,e,s,aa,t,K,u,k,ab,L,ac,N,O,P,v,ad int32
var Q,w,R,ae,S,x int32
if l1&4==0{goto d
}
T= *_i32(a,uint32(l0)+12)
b=T
c:if b!=0{goto g
}
W= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(W)+4)
h= *_i32(a,uint32(l0))
X= *_i32(a,uint32(h)+8)
D=int32(*_i16(a,uint32(h)+4))
if D<0{goto h
}
E=D>>5
i:if E<=i{e= -1
goto e
}
Y= *_i32(a,uint32(h)+8)
p=int32(*_i16(a,uint32(h)+4))
if p<0{goto j
}
q=p>>5
k:if uint32(q)<=uint32(i){g=65535
goto a
}
Z= *_i32(a,uint32(h)+16)
if p&2!=0{goto l
}
r=Z
m:F=r+i<<1
d=int32(*_u16(a,uint32(F)))
if d&63488!=55296{g=d
goto a
}
if d&1024==0{goto n
}
if i<=0{g=d
goto a
}
I=int32(*_u16(a,uint32(F-2)))
if I&64512!=55296{g=d
goto a
}
g=d+I<<10-56613888
a:J=g
o:e=J
e:s=0
if e<s{t=s
goto f
}
if uint32(e)<=255{goto p
}
if 27<uint32(e-8206){t=s
goto f
}
t=base.B2i32(uint32(e-8232)<4294967272)
f:K=t
q:if K==0{goto d
}
if uint32(e)<65536{goto r
}
u=2
s:k= *_i32(a,uint32(l0)+12)
if k!=0{goto t
}
v= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(v)+4)
Q=ad+u
*_i32(a,uint32(v)+4)=Q
w=0
R= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(R)+8)
S=int32(*_i16(a,uint32(R)+4))
if S<w{goto u
}
x=S>>5
v:if Q<=x{b=w
goto c
}
*_i32(a,uint32(v)+4)=x
b=w
goto c
d:return
g:j= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(b)+8)
l=int32(*_i16(a,uint32(b)+4))
if l<0{goto w
}
n=l>>5
x:if uint32(n)<=uint32(j){f=65535
goto b
}
V= *_i32(a,uint32(b)+16)
if l&2!=0{goto y
}
o=V
z:y=o+j<<1
c=int32(*_u16(a,uint32(y)))
if c&63488!=55296{f=c
goto b
}
if c&1024==0{goto A
}
if j<=0{f=c
goto b
}
B=int32(*_u16(a,uint32(y-2)))
if B&64512!=55296{f=c
goto b
}
f=c+B<<10-56613888
b:C=f
B:e=C
goto e
w:n=U
goto x
y:o=b+6
goto z
A:z=j+1
if z==n{f=c
goto b
}
A=int32(*_u16(a,uint32(o+z<<1)))
if A&64512!=56320{f=c
goto b
}
C=c<<10+A-56613888
goto B
h:E=X
goto i
j:q=Y
goto k
l:r=h+6
goto m
n:G=i+1
if G==q{g=d
goto a
}
H=int32(*_u16(a,uint32(r+G<<1)))
if H&64512!=56320{g=d
goto a
}
J=d<<10+H-56613888
goto o
p:aa=int32(*_u8(a,uint32(e)+uint32(_consts[211])))
K=int32(uint32(aa)>>2)&1
goto q
r:u=1
goto s
t:ab= *_i32(a,uint32(l0)+16)
L=ab+u
*_i32(a,uint32(l0)+16)=L
ac= *_i32(a,uint32(k)+8)
N=int32(*_i16(a,uint32(k)+4))
if N<0{goto C
}
O=N>>5
D:if L!=O{b=k
goto c
}
P=0
*_i32(a,uint32(l0)+12)=P
b=P
goto c
C:O=ac
goto D
u:x=ae
goto v
}
func Fn35494(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
_=i
d=l0+4
b= *_i32(a,uint32(l0)+156)
if b==0{goto b
}
if b==d{goto b
}
e=Fn35414(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn33742(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:c= *_i32(a,uint32(l0)+164)
if c==0{goto c
}
if c==l0+192{goto c
}
Fn34280(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c:i=Fn35414(m,d)
a=m.M
j=m.ExcPending
if j==0{return l0
}
a:return 0
}
func Fn35888(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,r,b,e,s,t,u,v,g,i,h,w,x,j,k,f int32
var l,y,n,z,o,A,B,C,p,q,D,c int32
d=0
r=m.G0
b=r-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+4)
if e!=s{c=d
goto a
}
t= *_i32(a,uint32(l0)+20)
if t!=0{goto b
}
if e<=0{goto c
}
u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(l0)+12)
g=v
i=e
h=u
d:w= *_i32(a,uint32(g))
x= *_i32(a,uint32(h))
if w!=x{c=d
goto a
}
j=4
k=i-1
if k!=0{g=g+j
i=k
h=h+j
goto d
}
c=1
a:m.G0=b+16
return c
e:f=d
l=d
f:y= *_i32(a,uint32(l1)+12)
n=y+f
*_i32(a,uint32(b)+12)=n
z= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(z+f))
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=o
*_i32(a,uint32(b)+8)=o
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,b+4,b)
a=m.M
C=m.ExcPending
if C!=0{goto g
}
if B==0{goto h
}
p=1
q=l+p
D= *_i32(a,uint32(l0)+4)
if q<D{f=f+4
l=q
goto f
}
c=p
goto a
b:if e<=0{c=1
goto a
}
goto e
c:c=1
goto a
h:c=0
goto a
g:return 0
}
func Fn36128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,n,b,h,o,p,e,c,q,i,r,j,f,k,s,l int32
var t,d int32
_=o
g=0
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+4)=g
h= *_i32(a,uint32(l0)+84)
if h==g{goto c
}
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
o=Fn36271(m,h,b+8,b+4)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
e= *_i32(a,uint32(b)+4)
if e==0{goto e
}
c= *_i32(a,uint32(e)+8)
switch c{case 0:d= -11
goto a
case 1:goto f
default:}
if c<0{goto g
}
i= *_i32(a,uint32(e)+20)
if l3==0{goto b
}
if c==0{goto b
}
r= *_i32(a,uint32(l3)+8)
j=c+1
f=c<<2+i-4
h:k= *_i32(a,uint32(f))
s= *_i32(a,uint32(r+k<<2))
if s!= -1{d=k
goto a
}
l=j-1
if 2<=l{j=l
f=f-4
goto h
}
b:t= *_i32(a,uint32(i+c<<2-4))
d=t
a:m.G0=b+16
return d
c:d= -217
goto a
d:return 0
e:d= -217
goto a
f:q= *_i32(a,uint32(e)+16)
d=q
goto a
g:d=c
goto a
}
func Fn36174(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,x,k,b,d,l,n,y,o,e,f,p,q,r int32
var s,t,u,g,v,c,z,w,A int32
h=0
*_i32(a,uint32(l2))=h
if l1==h{goto b
}
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i))
if j<=0{goto b
}
x= *_i32(a,uint32(l0)+12)
if x<=1{goto d
}
k=0
e:b=i+4
d=k
l=j
f:n= *_i32(a,uint32(b+4))
y= *_i32(a,uint32(b))
o=y-1
if uint32(o)<uint32(d){goto c
}
e=Fn36144(m,l2,d,o)
a=m.M
if e==0{goto c
}
f= *_i32(a,uint32(l2))
if f==0{c=e
goto a
}
p= *_i32(a,uint32(f))
if p!=0{goto g
}
h:Fn38023(m,f)
a=m.M
return e
b:z= *_i32(a,uint32(l0)+12)
if z<=1{goto i
}
w=0
j:A=Fn36144(m,l2,w,-1)
a=m.M
return A
d:k=128
goto e
a:return c
k:u=Fn36144(m,l2,s,-1)
a=m.M
if u==0{c=q
goto a
}
g= *_i32(a,uint32(l2))
if g!=0{goto l
}
m:c=u
goto a
c:q=0
if n== -1{c=q
goto a
}
r=1
s=n+r
t=l-r
if t!=0{b=b+8
d=s
l=t
goto f
}
goto k
g:Fn38023(m,p)
a=m.M
goto h
l:v= *_i32(a,uint32(g))
if v!=0{goto n
}
o:Fn38023(m,g)
a=m.M
goto m
n:Fn38023(m,v)
a=m.M
goto o
i:w=128
goto j
}
func Fn36508(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,o,p,d,q,r,e,s,t,f,u,v,w int32
var x,y,z,A,B,C,b,g,D,E,F,h,c,i,G,H int32
var I,J,K,L int32
_=u
j=m.G0
k=m.G4
if j-k<65536{goto f
}
l=m.G0
m.G0=l-32
Fn36531(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+40)
if l0==0{goto g
}
p= *_i32(a,uint32(l0)+36)
d=p
h:Fn36549(m,o,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn36538(m,l0+128)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l0==0{goto c
}
e= *_i32(a,uint32(l0)+488)
if e==0{goto c
}
Fn38023(m,e)
a=m.M
*_i32(a,uint32(l0)+488)=0
c:s= *_i32(a,uint32(l0)+44)
Fn36491(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f= *_i32(a,uint32(l0)+516)
if f!=0{goto i
}
j:w= *_i32(a,uint32(l0)+480)
x= *_i32(a,uint32(l0)+508)
y= *_i32(a,uint32(l0)+496)
m.T0[y].(func(*base.Module,int32,int32,int32))(m,l0,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+480)=0
A= *_i32(a,uint32(l0)+544)
Fn36436(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+544)=0
Fn36466(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l1==0{goto k
}
E= *_i32(a,uint32(l0)+560)
Fn36436(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
*_i32(a,uint32(l0)+560)=h
c=l0+8
if c==h{goto d
}
i= *_i32(a,uint32(c)+20)
if i==0{goto d
}
Fn909(m,i)
a=m.M
*_i32(a,uint32(c)+20)=0
d:G=int32(*_u8(a,uint32(c)+17))
if G&1!=0{goto l
}
m:H=int32(*_u8(a,uint32(l0)+564))
if H&1!=0{goto n
}
b:L=m.G0
m.G0=L+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:d=0
goto h
i:u=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto j
k:b=l0+8
if b==0{goto e
}
g= *_i32(a,uint32(b)+20)
if g==0{goto e
}
Fn909(m,g)
a=m.M
*_i32(a,uint32(b)+20)=0
e:D=int32(*_u8(a,uint32(b)+17))
if D&1!=0{goto o
}
p:goto b
o:Fn38023(m,b)
a=m.M
goto p
l:Fn38023(m,c)
a=m.M
goto m
n:I= *_i32(a,uint32(l0)+508)
J= *_i32(a,uint32(l0)+496)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,l0,l0,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn37257(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,h,t,u,e,i,v,b,c,w,j,x,y int32
var k,d,z,A,f,g,B,l,C,D,E,n,F,o,G,H int32
var I,J,K,L int32
_=D
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
m.G0=r-32
if l1!=1{goto h
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto i
}
t= *_i32(a,uint32(h))
switch t-1{case 0,8:goto j
default:}
i:e=0
if l0==e{b=e
goto d
}
i= *_i32(a,uint32(l0)+12)
if i==0{b=e
goto d
}
v= *_i32(a,uint32(i)+100)
b=v
d:c=Fn37140(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto k
}
if b==0{goto c
}
if c==0{goto c
}
*_i32(a,uint32(c)+36)=1
k=0
*_i32(a,uint32(c)+28)=k
d= *_i32(a,uint32(b)+240)
if d==k{goto e
}
z=int32(*_u8(a,uint32(d)+44))
if z&2==0{goto e
}
A= *_i32(a,uint32(d)+32)
*_i32(a,uint32(c)+24)=A
*_i32(a,uint32(d)+32)=c
c:g=Fn16150(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=Fn15368(m,c,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn15399(m,c,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=Fn16163(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n==0{goto l
}
m:if g!=0{goto n
}
f:Fn16145(m,l0,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:L=m.G0
m.G0=L+32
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
j:Fn37182(m,l0,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
k:j=0
x= *_i32(a,uint32(b)+100)
Fn37099(m,b,j,x,9795290,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+92)=2
goto b
e:f= *_i32(a,uint32(b)+244)
*_i32(a,uint32(c)+24)=f
if f!=0{goto o
}
p: *_i32(a,uint32(b)+244)=c
goto c
o: *_i32(a,uint32(f)+28)=c
goto p
l:o=0
G= *_i32(a,uint32(b)+100)
Fn37099(m,b,o,G,9797334,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+92)=2
goto m
n:I= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[I].(func(*base.Module,int32))(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto f
goto f
}
func Fn37549(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,c,p,e,g,i,q,j,r,s,t,u,h int32
var f,k,v,w,x int32
var d int64
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
m.G0=o-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+36)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(b)+16)
if p!=0{goto g
}
h=b
f=c
h:if f==0{goto b
}
k= *_i32(a,uint32(f)+4)
if k==0{goto b
}
v= *_i32(a,uint32(f)+8)
m.T0[k].(func(*base.Module,int32,int32))(m,v,h)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
i: *_i32(a,uint32(l0)+36)=0
a:x=m.G0
m.G0=x+32
return
f:base.Wasm_trap_unreachable()
for{}
g:e=b+16
g= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+24)
if i!=0{goto j
}
if c==0{goto d
}
j= *_i32(a,uint32(c)+4)
if j==0{goto d
}
r= *_i32(a,uint32(c)+8)
m.T0[j].(func(*base.Module,int32,int32))(m,r,g)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
e:d=0
*_i64(a,uint32(e))=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(e)+8)=d
*_i64(a,uint32(e)+16)=d
*_i64(a,uint32(e)+24)=d
*_i64(a,uint32(b)+8)= -1
t= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+36)
h=u
f=t
goto h
j:m.T0[i].(func(*base.Module,int32,int32))(m,g,c)
a=m.M
q=m.ExcPending
if q==0{goto e
}
c:return
d:Fn38023(m,g)
a=m.M
goto e
b:Fn38023(m,h)
a=m.M
goto i
}
func Fn37669(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var f,G,H,aK,I,J,K,n,aL,b,aM,L,N,o,O,p int32
var P,Q,R,q,g,S,T,U,V,r,W,aN,X,s,Y,Z int32
var aa,h,t,ab,i,ac,u,ad,v,ae,af,ag,ah,ai,j,k int32
var aj,w,ak,al,x,am,an,y,ao,ap,z,aq,ar,A,as,at int32
var au,c,B,C,av,aw,D,ax,ay,E,e int32
var az,F,aO,aA,aB,aC,aD,aE,aF,aG,l,d,aH,aI,aJ int64
f=11
G= *_i32(a,uint32(l3)+12)
if 4<uint32(G){e=f
goto a
}
H= *_i32(a,uint32(l3)+16)
if 4<uint32(H){e=f
goto a
}
if 4<uint32(G+H){e=f
goto a
}
aK= *_i32(a,uint32(l3)+20)
if 4<uint32(aK){e=f
goto a
}
if l2!=4611686018427387906{goto c
}
I= *_i32(a,uint32(l3)+40)
if 1<uint32(I){goto d
}
az= *_i64(a,uint32(l3)+44)
F=az
J=base.B2i32(I!=0)|base.B2i32(az== -1)
e:K= *_i32(a,uint32(l0))
if K==0{goto f
}
b=K
g:aM= *_i32(a,uint32(l3))
*_i32(a,uint32(l4))=aM
aO= *_i64(a,uint32(l3)+4)
*_i64(a,uint32(l4)+4)=aO
L= -1
N= *_i32(a,uint32(l3)+20)
o=L<<(uint(N)%32)
O= *_i32(a,uint32(l3)+16)
p= *_i32(a,uint32(l3)+12)
P=O+p
if 23<uint32(P){goto b
}
Q=1
R=int32(768)<<(uint(P)%32)
if uint32(R)<=uint32(Q){goto h
}
q=R
i:g=b
S=q& -256
j:aA=288234774265332736
*_i64(a,uint32(g))=aA
T=8
*_i64(a,uint32(g+T))=aA
U=g+16
V=S-T
if V!=0{g=U
S=V
goto j
}
if q&1==0{goto b
}
r=U
W=1
k:aN=1024
*_u16(a,uint32(r))=uint16(aN)
X=W-1
if X!=0{r=r+2
W=X
goto k
}
b: *_i32(a,uint32(b)+uint32(_consts[212]))=p
aB=0
*_i64(a,uint32(b)+uint32(_consts[213]))=aB
*_i64(a,uint32(b)+uint32(_consts[214]))=aB
s=0
*_i32(a,uint32(b)+uint32(_consts[215]))=s
*_i32(a,uint32(b)+uint32(_consts[216]))=int32(int64(o)^int64(L))
*_i32(a,uint32(b)+uint32(_consts[217]))=5
*_i64(a,uint32(b)+uint32(_consts[218]))=4294967295
Y=256
*_i32(a,uint32(b)+uint32(_consts[219]))=Y<<(uint(O)%32)-int32(uint32(Y)>>(uint(p)%32))
Z=s-o
aa=Z&3
h=b
t=s
l:ab=0
if uint32(o)<=4294967292{goto m
}
ad=ab
n:v=ad<<1
ae=aa
o:af=v+h
ag=1024
*_u16(a,uint32(af)+uint32(_consts[220]))=uint16(ag)
*_u16(a,uint32(af)+uint32(_consts[221]))=uint16(ag)
ah=ae-1
if ah!=0{v=v+2
ae=ah
goto o
}
p:ai=1
j=t<<(uint(ai)%32)
k=1024
*_u16(a,uint32(b+24984+j))=uint16(k)
*_u16(a,uint32(j+(b+24960)))=uint16(k)
*_u16(a,uint32(j+(b+25008)))=uint16(k)
*_u16(a,uint32(j+(b+25032)))=uint16(k)
aj=t+ai
if aj!=12{h=h+32
t=aj
goto l
}
w= -128
q:ak=b+w
aD=288234774265332736
*_i64(a,uint32(ak)+uint32(_consts[222]))=aD
*_i64(a,uint32(ak)+uint32(_consts[223]))=aD
al=w+16
if al!=0{w=al
goto q
}
x= -128
r:am=b+x
aE=288234774265332736
*_i64(a,uint32(am)+uint32(_consts[224]))=aE
*_i64(a,uint32(am)+uint32(_consts[225]))=aE
an=x+16
if an!=0{x=an
goto r
}
y= -128
s:ao=b+y
aF=288234774265332736
*_i64(a,uint32(ao)+uint32(_consts[226]))=aF
*_i64(a,uint32(ao)+uint32(_consts[227]))=aF
ap=y+16
if ap!=0{y=ap
goto s
}
z= -128
t:aq=b+z
aG=288234774265332736
*_i64(a,uint32(aq)+uint32(_consts[228]))=aG
*_i64(a,uint32(aq)+uint32(_consts[229]))=aG
ar=z+16
if ar!=0{z=ar
goto t
}
A= -228
u:as=b+A
*_i32(a,uint32(as)+uint32(_consts[230]))=67109888
*_i64(a,uint32(as)+uint32(_consts[231]))=288234774265332736
at=A+12
if at!=0{A=at
goto u
}
au=67109888
*_i32(a,uint32(b)+uint32(_consts[232]))=au
*_i32(a,uint32(b)+uint32(_consts[233]))=au
l=288234774265332736
*_i64(a,uint32(b)+uint32(_consts[234]))=l
*_i64(a,uint32(b)+uint32(_consts[235]))=l
*_i64(a,uint32(b)+uint32(_consts[230]))=l
*_i64(a,uint32(b)+uint32(_consts[231]))=l
c=b
B=1
v:d=288234774265332736
*_i64(a,uint32(c)+uint32(_consts[236]))=d
*_i64(a,uint32(c)+uint32(_consts[237]))=d
*_i64(a,uint32(c)+uint32(_consts[238]))=d
*_i64(a,uint32(c)+uint32(_consts[239]))=d
*_i64(a,uint32(c)+uint32(_consts[240]))=d
*_i64(a,uint32(c)+uint32(_consts[241]))=d
*_i64(a,uint32(c)+uint32(_consts[242]))=d
*_i64(a,uint32(c)+uint32(_consts[243]))=d
if int32(uint32(B)>>(uint(N)%32))==0{c=c+16
B=B+1
goto v
}
C= -512
w:av=b+C
aH=288234774265332736
*_i64(a,uint32(av)+uint32(_consts[244]))=aH
*_i64(a,uint32(av)+uint32(_consts[232]))=aH
aw=C+16
if aw!=0{C=aw
goto w
}
D= -512
x:ax=b+D
aI=288234774265332736
*_i64(a,uint32(ax)+uint32(_consts[217]))=aI
*_i64(a,uint32(ax)+uint32(_consts[218]))=aI
ay=D+16
if ay!=0{D=ay
goto x
}
aJ=0
*_i64(a,uint32(b)+uint32(_consts[245]))=aJ
*_i32(a,uint32(b)+uint32(_consts[246]))=1
*_i64(a,uint32(b)+uint32(_consts[247]))=aJ
*_i32(a,uint32(b)+uint32(_consts[248]))=0
E= *_i32(a,uint32(l0))
*_u8(a,uint32(E)+uint32(_consts[249]))=uint8(base.B2i32(F== -1))
*_u8(a,uint32(E)+uint32(_consts[250]))=uint8(J)
*_i64(a,uint32(E)+uint32(_consts[251]))=F
e=0
a:return e
c:F= -1
J=1
goto e
d:return 8
f:n=Fn37541(m,28352,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto y
}
*_i32(a,uint32(l0))=n
if n==0{goto z
}
*_i32(a,uint32(l0)+12)=23739
*_i32(a,uint32(l0)+8)=23740
*_i32(a,uint32(l0)+4)=23741
b=n
goto g
y:return 0
z:return 5
h:q=Q
goto i
m:i=h
ac=ab
A:aC=288234774265332736
*_i64(a,uint32(i)+uint32(_consts[221]))=aC
*_i64(a,uint32(i)+uint32(_consts[220]))=aC
u=ac+4
if Z&-4!=u{i=i+8
ac=u
goto A
}
if aa==0{goto p
}
ad=u
goto n
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
