//go:build !arm64 && !amd64

package p235
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p234"
"unsafe"
)
func Fn180(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,z,b,A,l,B,d,C,n,D,E,e,F,o,G,H int32
var f,I,p,J,K,g,h,q,r,s,t,L,u,v,i,j int32
var N,O,w,P,c,x,y,Q,R,S int64
k=0
z=m.G0
b=z-32
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=3{goto h
}
d=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==4{goto i
}
n=1
D=Fn11526(m,d,b+24,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{g=d
h=n
goto b
}
j:e=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto k
}
o=2
G=Fn11526(m,e,b+16,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{g=e
h=o
goto b
}
l:f=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto m
}
p=3
J=Fn11526(m,f,b+8,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto n
}
g=f
h=p
b:q=g
r=h
s=9
o:t=0
Fn11503(m,s,r,t,t,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:m.G0=b+32
return
d:if 18446744073709518849<=uint64(c-32768){goto p
}
q: *_i32(a,uint32(l1)+8)=2
goto c
n:P= *_i64(a,uint32(b)+8)
c=P
goto d
h:l=3
Fn11502(m,l,l)
a=m.M
B=m.ExcPending
if B==0{q=k
r=k
s=1
goto o
}
a:return
i:N= *_i64(a,uint32(d))
*_i64(a,uint32(b)+24)=N
goto j
k:O= *_i64(a,uint32(e))
*_i64(a,uint32(b)+16)=O
goto l
m:w= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=w
c=w
goto d
r: *_i32(a,uint32(l1)+8)=3
goto c
p:x= *_i64(a,uint32(b)+24)
y= *_i64(a,uint32(b)+16)
u=0
if uint64(x-13)<18446744073709551604{j=u
goto e
}
if y<=0{j=u
goto e
}
if c&3==0{goto s
}
f:i=9854304
g:S=int64(*_i32(a,uint32(i+base.I32_wrap_i64(x)<<2)))
j=base.B2i32(y<=S)
e:if j!=0{goto r
}
goto q
s:v=9854240
Q=base.I64_rem_s(c,int64(100))
if Q!=0{i=v
goto g
}
R=base.I64_rem_s(c,int64(400))
if R==0{i=v
goto g
}
goto f
goto f
}
func Fn223(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,p,z,c,A,d,b,B,C,e,D,q,E,i,j,r int32
var s,t,f,u,g,v,F,k,G,H,I,J,l,K,n,o int32
var L,N,h,O,P,Q,w,R,S,T,U,V,x,W,X int32
y= *_i32(a,uint32(l0)+28)
if y!=1{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[0]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto f
}
k=b
g:if k==0{goto h
}
H= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,H+20,0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
e:p=1
Fn11502(m,p,p)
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
b:J= *_i32(a,uint32(l0)+16)
l=Fn132(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=l-8
o= *_i32(a,uint32(n))
if o==0{goto i
}
h= *_i32(a,uint32(d))
O=int32(*_u8(a,uint32(h-8)))
if O==0{goto j
}
w= *_i32(a,uint32(h-16))
R= *_i32(a,uint32(h-12))
if R==2{goto k
}
U=Fn401(m,o,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
x=U
l:W= *_i32(a,uint32(n))
Fn369(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(n))=x
d: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=l
return
f:if b==0{goto b
}
C= *_i32(a,uint32(d))
e= *_i32(a,uint32(C)+16)
if e==b{goto b
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto m
}
t=e
n:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto c
}
if f!=0{t=f
goto n
}
g=u
c:v=g
o:if v!=0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[0]))
k=F
goto g
m:q= *_i32(a,uint32(e)+312)
if q==0{goto p
}
E= *_i32(a,uint32(e)+328)
i=E
j=q-1
q:r= *_i32(a,uint32(i))
s=base.B2i32(r==b)
if r==b{g=s
goto c
}
if j!=0{i=i+4
j=j-1
goto q
}
g=s
goto c
p:v=0
goto o
h:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i:L= *_i32(a,uint32(l)+16)
Fn195(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
j:P= *_i32(a,uint32(h)+16)
Fn195(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
k:S=Fn402(m,o,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
x=S
goto l
}
func Fn347(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var r,b,g,s,t,u,e,D,v,w,h,c,E,d,f,i int32
var j,k,l,n,x,F,y,G,z,o,A,p,H,B,I int32
var C,J,q int64
r= *_i32(a,uint32(l0))
b=r
g=r
d:s=int32(*_u8(a,uint32(b)))
switch s-9{case 0,23,36,38:goto e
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
i:d=9872808
f=8454669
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
y=int32(*_u8(a,uint32(F)+uint32(_consts[1])))
G=int32(*_u8(a,uint32(n)))
z=int32(*_u8(a,uint32(G)+uint32(_consts[1])))
if y==z{goto o
}
p=y-z
c:if p==0{goto p
}
q=C
q:B= *_i32(a,uint32(d+4))
if B!=0{d=d+12
f=B
C=q
goto j
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return q
e:t=1
u=b+t
*_i32(a,uint32(l0))=u
b=u
g=g+t
goto d
f:e=b+1
r: *_i32(a,uint32(l0))=e
D=int32(*_u8(a,uint32(e)))
v=e+1
if uint32((D&223-65)&255)<26{e=v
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
p:H= *_i32(a,uint32(d-4))
*_i32(a,uint32(l1))=H
J=int64(*_i32(a,uint32(d)))
q=J
goto q
}
func Fn477(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,e,i,j,k,f,l,n,o,p,b,q,r,s,t,u int32
var v,w,x,y,z,A,B,c,C,D,d,E,g,F,G,H int32
var I,J,K int32
_,_,_,_,_=o,s,x,A,G
h=m.G0
e=h-16
m.G0=e
i= *_i32(a,uint32(l0)+28)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+16)
f=k-8
l= *_i32(a,uint32(f))
if l==0{goto d
}
b=Fn17197(m,24127388)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto e
}
u= *_i32(a,uint32(f))
v=Fn16577(m,b,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto f
}
c=Fn17205(m,b,3,0,e+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(e)+12)
d=Fn11462(m,(c+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto g
}
h:F=0
*_u8(a,uint32(c+g))=uint8(F)
G=Fn17198(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
Fn11554(m,l1,8779516,3,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=e+16
return
c:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto b
}
a:return
d:n= *(*int32)(unsafe.Add(a,_consts[2]))
o=Fn11970(m,n,9019099,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r= *(*int32)(unsafe.Add(a,_consts[2]))
s=Fn11970(m,r,8737108,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:x=Fn17198(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[2]))
A=Fn11970(m,z,8737108,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:base.MemoryCopy(m,g,D,c)
goto h
}
func Fn755(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,c,n,o,p,d,q,f,r,s,t,u,v,w,e int32
var g,x,h,i,y,j,z,k,A,B,C,D,E,F,G,H int32
_=v
l=m.G0
b=l-32
m.G0=b
c= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
o=Fn11538(m,n,9223099,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
d=c-72
q=int32(*_u8(a,uint32(d)))
if q==0{goto c
}
s= *_i32(a,uint32(b)+24)
t= *_i32(a,uint32(s)+16)
if t==0{goto d
}
u= *(*int32)(unsafe.Add(a,_consts[3]))
v=Fn11547(m,l1,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e= *_i32(a,uint32(l1))
*_i32(a,uint32(e-12))=d
g= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(g))
*_i32(a,uint32(g))=x+1
h=e-16
*_i32(a,uint32(b)+28)=h
i=c-68
y= *_i32(a,uint32(i))
j= *_i32(a,uint32(b)+24)
z= *_i32(a,uint32(j)+16)
k=Fn22908(m,y,j+20,z,h,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{goto e
}
G=1
*_u8(a,uint32(e-8))=uint8(G)
Fn13516(m,c-32,b+28)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+32
return
a:return
c:f=0
Fn13876(m,f,9048417,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:B= *_i32(a,uint32(i))
C=Fn22924(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b))=C
Fn743(m,d,k,8621706,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn889(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,z,b,A,h,B,c,C,D,i,j,E,k,d,F,l int32
var G,H,e,I,n,J,K,o,p,q,r,s,t,u,v,w int32
var L,x,f,N,O,P,Q,R,y int32
var S,T int64
g=0
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=3{goto e
}
c=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto f
}
i=1
j=Fn11520(m,c,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if j!=0{k=j
goto b
}
q=c
r=i
s=4
g:t=s
u=q
v=r
w=9
h:Fn11503(m,w,v,0,t,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i:m.G0=b+16
return
c:x= *(*int32)(unsafe.Add(a,_consts[4]))
if x!=0{goto j
}
k:P= *(*int32)(unsafe.Add(a,_consts[5]))
Q=Fn915(m,P,k,503,b,0,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto l
}
y=2
m: *_i32(a,uint32(l1)+8)=y
goto i
e:h=3
Fn11502(m,h,h)
a=m.M
B=m.ExcPending
if B==0{t=0
u=g
v=g
w=1
goto h
}
a:return
b:d=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto n
}
l=2
G=Fn11526(m,d,b,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{o=d
p=l
goto o
}
p:e=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto q
}
n=3
J=Fn11526(m,e,b|8,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
o=e
p=n
o:q=o
r=p
s=0
goto g
f:D= *_i32(a,uint32(c))
k=D
goto b
n:S= *_i64(a,uint32(d))
*_i64(a,uint32(b))=S
goto p
q:T= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=T
goto c
j:f= *(*int32)(unsafe.Add(a,_consts[5]))
if f==0{goto d
}
N= *_i32(a,uint32(f)+12)
if N!=0{goto d
}
O=Fn874(m,x)
a=m.M
*_i32(a,uint32(f)+12)=O
d:goto k
l:y=3
goto m
}
func Fn1452(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,c,i,v,j,w,f,x,y,k,l,z,n,o,p int32
var q,A,g,b,d,r,B,C,D,s,E,e,F,t,G,H int32
var I,J,K int32
h=0
u=m.G0
c=u-16
m.G0=c
i=1
v= *_i32(a,uint32(l0)+28)
if v!=i{goto d
}
f=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==6{goto e
}
k=1
l=Fn11520(m,f,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l!=0{g=l
goto c
}
n=9
o=f
p=k
q=4
f:Fn11503(m,n,p,0,q,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=c+16
return
c:b= *_i32(a,uint32(l0)+16)
d=b-16
r= *_i32(a,uint32(d))
if r==0{goto g
}
s= *_i32(a,uint32(r))
E= *_i32(a,uint32(g)+16)
e=Fn1446(m,d,s,g+20,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e==0{goto h
}
H= *_i32(a,uint32(e)+4)
if H==18{goto i
}
Fn1735(m,e,l1,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
d:j=1
Fn11502(m,j,j)
a=m.M
w=m.ExcPending
if w==0{n=i
o=h
p=h
q=0
goto f
}
a:return
e:y= *_i32(a,uint32(f))
g=y
goto c
g:B= *_i32(a,uint32(b)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(c))=C
Fn13876(m,0,9202913,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:t= *_i32(a,uint32(b-12))
if t==0{goto j
}
G=int32(*_u8(a,uint32(t)+24))
if G==2{*_i32(a,uint32(l1)+8)=1
goto b
}
j: *_i32(a,uint32(l1)+8)=2
goto b
i:I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I+1
Fn1783(m,s,e,l1,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn1489(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,v,R,d,S,e,b,T,n,f,U,w,V,o,p,x int32
var y,z,g,A,h,B,W,q,i,c,X,Y,Z,j,aa,C int32
var ab,r,s,D,E,F,k,G,l,H,ac,t,I,ad,ae,u int32
var J,K,L,af,ag,N,O,P,ah,ai int32
Q= *_i32(a,uint32(l0)+28)
if Q!=2{goto g
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[6]))
T=int32(*_u8(a,uint32(l0)+56))
if T==8{goto h
}
u=b
i:J=1
if u!=0{goto j
}
K=J
L=e
k:Fn11503(m,9,K,0,18,L)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
g:v=2
Fn11502(m,v,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
S=m.ExcPending
if S==0{return
}
a:return
b:Fn1487(m,l0,l1,Y,i)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
e:Fn11503(m,3,N,P,0,O)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return
j:ag= *_i32(a,uint32(u)+4)
N=J
O=e
P=ag+20
goto e
h:n= *_i32(a,uint32(e))
if b==0{q=n
goto f
}
f= *_i32(a,uint32(n)+16)
if f==b{q=n
goto f
}
U=int32(*_u8(a,uint32(b)+16))
if U&1!=0{goto l
}
z=f
m:g= *_i32(a,uint32(z)+8)
A=base.B2i32(g==b)
if g==b{h=A
goto c
}
if g!=0{z=g
goto m
}
h=A
c:B=h
n:if B==0{goto o
}
W= *_i32(a,uint32(e))
q=W
f:i=l0- -64
c= *(*int32)(unsafe.Add(a,_consts[7]))
X=int32(*_u8(a,uint32(l0)+72))
if X==8{goto p
}
t=c
q:I=2
if t==0{K=I
L=i
goto k
}
ad= *_i32(a,uint32(t)+4)
N=I
O=i
P=ad+20
goto e
o:ae= *(*int32)(unsafe.Add(a,_consts[6]))
u=ae
goto i
l:w= *_i32(a,uint32(f)+312)
if w==0{goto r
}
V= *_i32(a,uint32(f)+328)
o=V
p=w-1
s:x= *_i32(a,uint32(o))
y=base.B2i32(x==b)
if x==b{h=y
goto c
}
if p!=0{o=o+4
p=p-1
goto s
}
h=y
goto c
r:B=0
goto n
p:Y= *_i32(a,uint32(q-8))
if c==0{goto b
}
Z= *_i32(a,uint32(i))
j= *_i32(a,uint32(Z)+16)
if j==c{goto b
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto t
}
F=j
u:k= *_i32(a,uint32(F)+8)
G=base.B2i32(k==c)
if k==c{l=G
goto d
}
if k!=0{F=k
goto u
}
l=G
d:H=l
v:if H!=0{goto b
}
ac= *(*int32)(unsafe.Add(a,_consts[7]))
t=ac
goto q
t:C= *_i32(a,uint32(j)+312)
if C==0{goto w
}
ab= *_i32(a,uint32(j)+328)
r=ab
s=C-1
x:D= *_i32(a,uint32(r))
E=base.B2i32(D==c)
if D==c{l=E
goto d
}
if s!=0{r=r+4
s=s-1
goto x
}
l=E
goto d
w:H=0
goto v
}
func Fn1591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,h,i,p,b,q,f,j,r,s,t,g,u,d int32
var e,v,k,w,x,y,c,z int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
h=0
if l0==h{b=h
goto d
}
i= *_i32(a,uint32(l0))
if i==0{b=h
goto d
}
p= *_i32(a,uint32(i))
b=p
d:if b==0{goto f
}
f= *_i32(a,uint32(b)+4)
if uint32(f)<=18{goto g
}
h: *_i32(a,uint32(l1)+8)=1
c=0
a:z=m.G0
m.G0=z+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{c= -1
goto a
}
b:return 0
i:t= *_i32(a,uint32(b)+12)
g=Fn15408(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if g!=0{goto j
}
*_i32(a,uint32(l1)+8)=1
c=0
goto a
c:Fn1786(m,b,l1,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=0
goto a
k:j= *_i32(a,uint32(l0)+4)
if j==0{goto c
}
r=int32(*_u8(a,uint32(j)+24))
if r!=2{goto c
}
*_i32(a,uint32(l1)+8)=1
c=0
goto a
g:if int32(1)<<(uint(f)%32)&412!=0{goto c
}
if f==1{goto k
}
if f==18{goto i
}
goto h
j:d=Fn37997(m,g)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1))=e
w=0
*_u8(a,uint32(d+k))=uint8(w)
*_i32(a,uint32(l1)+8)=262
x= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[x].(func(*base.Module,int32))(m,g)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=0
goto a
l:base.MemoryCopy(m,k,g,d)
goto m
}
func Fn1773(m*base.Module,l0 int32){a:=m.M
var q,r,s,e,t,u,f,v,g,b,w,h,c,x,i,j int32
var y,z,A,B,C,k,D,l,E,F,G,H,n,d,I,o int32
var p,J int32
_=y
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
e=m.G0
t= *(*int32)(unsafe.Add(a,_consts[9]))
if uint32(e)<=uint32(t){goto h
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto b
}
b=g
d:w= *_i32(a,uint32(b)+4)
switch w-1{case 0:goto i
default:case 2:goto j
}
c:p= *_i32(a,uint32(b)+24)
if p!=0{b=p
goto d
}
b:m.G0=e
J=m.G0
m.G0=J+32
return
g:base.Wasm_trap_unreachable()
for{}
h:u= *(*int32)(unsafe.Add(a,_consts[10]))
if u!=0{goto b
}
f=0
Fn13876(m,f,9333652,f)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
i:Fn1773(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n= *_i32(a,uint32(b)+44)
if n==0{goto c
}
d=n
k:Fn1773(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
o= *_i32(a,uint32(d)+24)
if o!=0{d=o
goto k
}
goto c
j:h= *_i32(a,uint32(b)+24)
if h==0{goto e
}
c=h
l:x= *_i32(a,uint32(c)+4)
if x!=3{goto e
}
i= *_i32(a,uint32(c)+24)
j= *_i32(a,uint32(c)+40)
if j!=0{goto m
}
n:Fn15401(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(c))
if B==0{goto o
}
p:if i!=0{c=i
goto l
}
e:k= *_i32(a,uint32(b)+40)
if k!=0{goto q
}
r:l= *_i32(a,uint32(b)+24)
Fn15401(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b))
if F==0{goto s
}
f:if l==0{goto b
}
b=l
goto d
m:y=Fn15430(m,b,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto n
o:Fn15359(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto p
q:D=int32(*_u8(a,uint32(k)))
if D!=0{goto c
}
goto r
s:Fn15359(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
goto f
}
func Fn1891(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,h,b,q,r,s,i,g,t,u,v,f,w,x,y int32
var z,j,c,A,B,C,D,k,d,E,F,G,l,H,I,e int32
var J,n int32
*_i32(a,uint32(l0))=1240
o= *_i32(a,uint32(l1)+8)
switch o{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
default:}
*_i32(a,uint32(l0)+20)=1
return 0
b:J= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(J))
*_i32(a,uint32(n)+16)=e
return n
a: *_i32(a,uint32(l0))=1241
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H))
return I
i:D= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(D)+28)
if k==0{goto a
}
d=k
j:E=int32(*_u8(a,uint32(d)+4))
if E==1{goto k
}
d:l= *_i32(a,uint32(d)+28)
if l!=0{d=l
goto j
}
goto a
h:z= *_i32(a,uint32(l1)+16)
j=z
l:c= *_i32(a,uint32(j)+28)
if c==0{goto a
}
A=int32(*_u8(a,uint32(c)+4))
if A!=1{j=c
goto l
}
B=Fn1894(m,l0,l1,c)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if B==0{goto a
}
e=c
goto b
g:v= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(v)+20)
if f==0{goto a
}
w=int32(*_u8(a,uint32(f)+4))
if w!=1{goto a
}
x=Fn1894(m,l0,l1,f)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x!=0{e=f
goto b
}
goto a
f:g= *_i32(a,uint32(l1)+16)
t=Fn1894(m,l0,l1,g)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if g==0{goto a
}
if t!=0{e=g
goto b
}
goto a
e:p= *_i32(a,uint32(l1)+16)
h= *_i32(a,uint32(p)+20)
if h==0{goto a
}
b=h
m:q=int32(*_u8(a,uint32(b)+4))
if q==1{goto n
}
o:i= *_i32(a,uint32(b)+20)
if i!=0{b=i
goto m
}
goto a
n:r=Fn1894(m,l0,l1,b)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r!=0{e=b
goto b
}
goto o
c:return 0
k:F=Fn1894(m,l0,l1,d)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if F!=0{e=d
goto b
}
goto d
goto d
}
func Fn1895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,k,c,q,l,n,e,r,s,o,t,u,j,v,w int32
var f,g,x,d,y,z,p,A,h int32
b= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(b))
k= *_i32(a,uint32(i)+20)
if k==0{e=i
goto a
}
c=k
b:q= *_i32(a,uint32(c)+8)
switch q-1{case 0:goto e
case 1,2:goto c
default:}
*_i32(a,uint32(l0))=1239
*_i32(a,uint32(b))=c
return c
a:r= *_i32(a,uint32(e)+12)
s= *_i32(a,uint32(r)+48)
o= *_i32(a,uint32(s)+12)
if o==0{goto f
}
*_i32(a,uint32(l0))=1239
j= *_i32(a,uint32(e)+28)
if j!=0{goto g
}
w= *_i32(a,uint32(o)+4)
f=w
g=0
h:x= *_i32(a,uint32(l0)+4)
d=Fn3761(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto i
}
*_i32(a,uint32(d)+8)=1
*_i32(a,uint32(d)+12)=f
if g!=0{goto j
}
k:z= *_i32(a,uint32(f)+4)
if z==1{goto l
}
d: *_i32(a,uint32(e)+28)=d
A= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+16)=A
h=d
m: *_i32(a,uint32(b))=h
*_i32(a,uint32(b)+24)=h
return h
c:n= *_i32(a,uint32(c)+20)
if n!=0{c=n
goto b
}
e=c
goto a
e:l= *_i32(a,uint32(c)+20)
if l!=0{c=l
goto b
}
goto c
f:t= *_i32(a,uint32(b)+20)
if t!=0{u= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0))=u
return i
}
return 0
g:v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(j)+16)=v
h=j
goto m
i:return 0
j: *_i32(a,uint32(d)+24)=g
*_i32(a,uint32(g)+20)=d
goto k
l:p= *_i32(a,uint32(f)+44)
if p!=0{f=p
g=d
goto h
}
goto d
goto d
}
func Fn1935(m*base.Module,l0 int32){a:=m.M
var b,s,c,h,d,i,j int64
var t,k,l,n,e,o,p,q,f,u,g,v,r,w,x,y int32
var z,A int32
b= *_i64(a,uint32(l0)+16)
if b==0{goto c
}
c= *_i64(a,uint32(l0)+24)
if b<c{goto d
}
h= *_i64(a,uint32(l0)+8)
d=h-b
if d<b-c{goto e
}
f=Fn1910(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=base.I32_wrap_i64(d)<<4
if g!=0{goto f
}
g:r=base.I32_wrap_i64(c)<<4
if r!=0{goto h
}
i:x= *_i32(a,uint32(l0))
Fn11415(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0))=f
a: *_i64(a,uint32(l0)+16)=0
i= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+24)=i
j=i
j:z= *_i32(a,uint32(l0))
Fn37972(m,z,base.I32_wrap_i64(j),16,1253)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return
c:s= *_i64(a,uint32(l0)+32)
j=s
goto j
d:t= *_i32(a,uint32(l0)+32)
k=t<<4
if k==0{goto a
}
l= *_i32(a,uint32(l0))
base.MemoryCopy(m,l,l+base.I32_wrap_i64(b)<<4,k)
goto a
e:n=4
e=base.I32_wrap_i64(d)<<(uint(n)%32)
o=base.I32_wrap_i64(c)<<(uint(n)%32)
if o!=0{goto k
}
l:if e==0{goto a
}
q= *_i32(a,uint32(l0))
base.MemoryCopy(m,q,q+base.I32_wrap_i64(b)<<4,e)
goto a
k:p= *_i32(a,uint32(l0))
base.MemoryCopy(m,p+e,p,o)
goto l
b:return
f:v= *_i32(a,uint32(l0))
base.MemoryCopy(m,f,v+base.I32_wrap_i64(b)<<4,g)
goto g
h:w= *_i32(a,uint32(l0))
base.MemoryCopy(m,f+g,w,r)
goto i
}
func Fn1936(m*base.Module,l0 int32){a:=m.M
var b,s,c,h,d,i,j int64
var t,k,l,n,e,o,p,q,f,u,g,v,r,w,x,y int32
var z,A int32
b= *_i64(a,uint32(l0)+16)
if b==0{goto c
}
c= *_i64(a,uint32(l0)+24)
if b<c{goto d
}
h= *_i64(a,uint32(l0)+8)
d=h-b
if d<b-c{goto e
}
f=Fn1910(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=base.I32_wrap_i64(d)<<4
if g!=0{goto f
}
g:r=base.I32_wrap_i64(c)<<4
if r!=0{goto h
}
i:x= *_i32(a,uint32(l0))
Fn11415(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0))=f
a: *_i64(a,uint32(l0)+16)=0
i= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+24)=i
j=i
j:z= *_i32(a,uint32(l0))
Fn37972(m,z,base.I32_wrap_i64(j),16,1252)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return
c:s= *_i64(a,uint32(l0)+32)
j=s
goto j
d:t= *_i32(a,uint32(l0)+32)
k=t<<4
if k==0{goto a
}
l= *_i32(a,uint32(l0))
base.MemoryCopy(m,l,l+base.I32_wrap_i64(b)<<4,k)
goto a
e:n=4
e=base.I32_wrap_i64(d)<<(uint(n)%32)
o=base.I32_wrap_i64(c)<<(uint(n)%32)
if o!=0{goto k
}
l:if e==0{goto a
}
q= *_i32(a,uint32(l0))
base.MemoryCopy(m,q,q+base.I32_wrap_i64(b)<<4,e)
goto a
k:p= *_i32(a,uint32(l0))
base.MemoryCopy(m,p+e,p,o)
goto l
b:return
f:v= *_i32(a,uint32(l0))
base.MemoryCopy(m,f,v+base.I32_wrap_i64(b)<<4,g)
goto g
h:w= *_i32(a,uint32(l0))
base.MemoryCopy(m,f+g,w,r)
goto i
}
func Fn2017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,q,r,f,s,e,t,g,u,v,w,x,y,h,z int32
var d,A,B,i,j,C,D,k,E,F,G,c,H,l,I,n int32
var J,K,o,L int32
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q-8))
f=Fn9457(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=f
e= *_i32(a,uint32(r))
t= *_i32(a,uint32(e)+12)
if t==0{goto c
}
*_i64(a,uint32(b))=0
h= *_i32(a,uint32(e))
z= *_i32(a,uint32(e)+8)
d=h
d:A=int32(*_u8(a,uint32(d+8)))
if A!=0{goto e
}
f:i=d+32
if uint32(i)<uint32(h+z<<5){d=i
goto d
}
j= *_i32(a,uint32(b))
C= *_i32(a,uint32(j)+16)
D=0
*_u8(a,uint32(j+C)+20)=uint8(D)
k= *_i32(a,uint32(b))
E= *_i32(a,uint32(k)+16)
F=Fn11472(m,k+20,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1))=F
c= *_i32(a,uint32(b))
H= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2))=H
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto b
}
I= *_i32(a,uint32(c))
n=I-1
*_i32(a,uint32(c))=n
if n!=0{goto b
}
if l&128!=0{goto g
}
Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:K= *_i32(a,uint32(b)+12)
o=K
h:Fn9459(m,o)
a=m.M
L=m.ExcPending
if L==0{m.G0=b+16
return 0
}
a:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[11]))
u= *_i32(a,uint32(g)+16)
v=Fn11472(m,g+20,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=v
x= *(*int32)(unsafe.Add(a,_consts[11]))
y= *_i32(a,uint32(x)+16)
*_i32(a,uint32(l2))=y
o=f
goto h
e:Fn9452(m,b,d,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto f
g:Fn38023(m,c)
a=m.M
goto b
}
func Fn2610(m*base.Module,l0 float64,l1 float64)float64{if base.F64_lt(l0,float64(-2))!=0{return float64(0)
}
if base.F64_lt(l0,float64(-1))!=0{return base.F64_mul(base.F64_add(base.F64_mul(l0,base.F64_add(base.F64_mul(l0,base.F64_add(l0,float64(5))),float64(8))),float64(4)),float64(0.5))
}
if base.F64_lt(l0,float64(0))!=0{return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0,l0),base.F64_add(base.F64_mul(l0,float64(-3)),float64(-5))),float64(2)),float64(0.5))
}
if base.F64_lt(l0,float64(1))!=0{return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0,l0),base.F64_add(base.F64_mul(l0,float64(3)),float64(-5))),float64(2)),float64(0.5))
}
if base.F64_lt(l0,float64(2))==0{return float64(0)
}
return base.F64_mul(base.F64_add(base.F64_mul(l0,base.F64_add(base.F64_mul(l0,base.F64_sub(float64(5),l0)),float64(-8))),float64(4)),float64(0.5))
}
func Fn2805(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14156(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2806(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14157(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2807(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14177(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2808(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14191(m,j,0,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2810(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14180(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2811(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14182(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2812(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,an,d,ao,z,ap,t,h,aq,ar,as,A,B,at,C,D int32
var au,av,aw,E,b,ax,u,i,ay,az,aA,F,G,aB,H,I int32
var aC,aD,aE,J,c,aF,n,o,K,aG,g,aH,aI,j,aJ,v int32
var aK,L,p,w,aL,N,aM,aN,O,q,P,aO,k,l,Q,aP int32
var x,R,S,aQ,T,aR,U,V,W,r,X,s,Y,Z,aa,ab int32
var ac,ad,e,f,ae,af,ag,ah,ai,aj,ak,al,aS,aT,aU,aV int32
var am,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int64
y=0
an=m.G0
d=an-32
m.G0=d
ao= *_i32(a,uint32(l0)+28)
if ao!=2{goto g
}
t=1
h=l0+48
aq=Fn2785(m,h,d+28,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if aq==0{goto h
}
u=2
i=l0- -64
ay=Fn2785(m,i,d+24,u,0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
aA= *(*int32)(unsafe.Add(a,_consts[10]))
if aA!=0{n=i
o=u
goto d
}
F=int32(*_u8(a,uint32(i)+8))
if F==10{goto j
}
H=i
I=F
k:switch I&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:J=8793884
}
A:c=J
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
n=i
o=u
d:K=0
Fn11503(m,1,o,K,K,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
B:m.G0=d+32
return
i:g= *(*int32)(unsafe.Add(a,_consts[12]))
aH= *_i32(a,uint32(g)+24)
aI= *_i32(a,uint32(g)+16)
j=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
am=0
*_i64(a,uint32(j)+8)=am
*_i64(a,uint32(j))=am
v=j+16
Fn13598(m,v,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
L=0
*_i32(a,uint32(v)+24)=L
p= *_i32(a,uint32(g)+24)
if p==L{goto e
}
w=j+48
aL=int32(*_u8(a,uint32(g)+19))
if aL&2==0{goto f
}
N= *_i32(a,uint32(g)+216)
if N==0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(aM+N))
O=aN
C:q= *_i32(a,uint32(O))
P=q+p<<4
aO=int32(*_u8(a,uint32(g)))
if aO!=1{goto D
}
W=p&3
if W!=0{goto E
}
ac=w
ad=q
F:if uint32((p-1)&268435455)<3{goto e
}
e=ac
f=ad
G:aY= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=aY
aZ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=aZ
ae=24
a0= *_i64(a,uint32(f+ae))
*_i64(a,uint32(e+ae))=a0
af=16
a1= *_i64(a,uint32(f+af))
*_i64(a,uint32(e+af))=a1
ag=40
a2= *_i64(a,uint32(f+ag))
*_i64(a,uint32(e+ag))=a2
ah=32
a3= *_i64(a,uint32(f+ah))
*_i64(a,uint32(e+ah))=a3
ai=48
a4= *_i64(a,uint32(f+ai))
*_i64(a,uint32(e+ai))=a4
aj=56
a5= *_i64(a,uint32(f+aj))
*_i64(a,uint32(e+aj))=a5
ak= -64
al=f-ak
if al!=P{e=e-ak
f=al
goto G
}
e:Fn14160(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=v
aT= *_i32(a,uint32(d)+28)
aU= *_i32(a,uint32(d)+24)
Fn14181(m,j,aT,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto B
g:z=2
Fn11502(m,z,z)
a=m.M
ap=m.ExcPending
if ap==0{n=y
o=y
goto d
}
c:return
h:as= *(*int32)(unsafe.Add(a,_consts[10]))
if as!=0{n=h
o=t
goto d
}
A=int32(*_u8(a,uint32(h)+8))
if A==10{goto H
}
C=h
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:b=E
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
n=h
o=t
goto d
W:E=8787396
goto Y
K:b=8879606
goto b
J:b=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:b=8524527
goto b
V:b=9023364
goto b
U:b=9017202
goto b
O:b=8423666
goto b
T:b=8952703
goto b
S:b=8952984
goto b
Q:b=8987399
goto b
N:b=8850815
goto b
M:b=8524692
goto b
L:b=8482294
goto b
P:au= *_i32(a,uint32(C))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto b
H:B= *_i32(a,uint32(h))
at=int32(*_u8(a,uint32(B)+16))
C=B+8
D=at
goto I
y:J=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aC= *_i32(a,uint32(H))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto a
j:G= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aB
goto k
f:O=g+32
goto C
D:k=w
l=q
Z:Q=4
aP= *_i32(a,uint32(l+Q))
x= *_i32(a,uint32(l))
R=8
S= *_i32(a,uint32(l+R))
*_i32(a,uint32(k+R))=S
*_i32(a,uint32(k+Q))=aP
*_i32(a,uint32(k))=x
if S&65280!=0{goto aa
}
ab:T=12
aR= *_i32(a,uint32(l+T))
*_i32(a,uint32(k+T))=aR
U=16
V=l+U
if V!=P{k=k+U
l=V
goto Z
}
goto e
aa:aQ= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aQ+1
goto ab
E:r=w
X=W
s=q
ac:aW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=aW
aX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=aX
Y=16
Z=r+Y
aa=s+Y
ab=X-1
if ab!=0{r=Z
X=ab
s=aa
goto ac
}
ac=Z
ad=aa
goto F
}
func Fn2827(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,d,B,n,C,j,e,D,E,F,o,p,G,q,r int32
var H,I,J,s,b,K,k,f,L,N,O,t,u,P,v,w int32
var Q,R,S,x,c,T,g,h,y,U,V,W,X,i,z,Y int32
var Z,aa,ab int32
l=0
A=m.G0
d=A-32
m.G0=d
B= *_i32(a,uint32(l0)+28)
if B!=2{goto e
}
j=1
e=l0+48
D=Fn2785(m,e,d+28,j,0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
if D==0{goto f
}
k=2
f=l0- -64
L=Fn2785(m,f,d+24,k,0)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L!=0{goto g
}
O= *(*int32)(unsafe.Add(a,_consts[10]))
if O!=0{g=f
h=k
goto d
}
t=int32(*_u8(a,uint32(f)+8))
if t==10{goto h
}
v=f
w=t
i:switch w&255-2{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8,9,13,15:goto r
case 10:goto s
case 11:goto t
case 12:goto u
case 14:goto v
case 16:goto w
case 17:goto x
default:x=8793884
}
y:c=x
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
g=f
h=k
d:y=0
Fn11503(m,1,h,y,y,g)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
z:m.G0=d+32
return
g:V= *_i32(a,uint32(d)+28)
W= *_i32(a,uint32(d)+24)
X=m.G0
i=X-16
m.G0=i
z=Fn31613(m,V,W,i+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
if z!=0{goto A
}
aa= *_i32(a,uint32(i)+12)
m.G0=i+16
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(aa)
goto z
e:n=2
Fn11502(m,n,n)
a=m.M
C=m.ExcPending
if C==0{g=l
h=l
goto d
}
c:return
f:F= *(*int32)(unsafe.Add(a,_consts[10]))
if F!=0{g=e
h=j
goto d
}
o=int32(*_u8(a,uint32(e)+8))
if o==10{goto B
}
q=e
r=o
C:switch r&255-2{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8,9,13,15:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 14:goto P
case 16:goto Q
case 17:goto R
default:s=8793884
}
S:b=s
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
g=e
h=j
goto d
Q:s=8787396
goto S
E:b=8879606
goto b
D:b=8905609
goto b
L:base.Wasm_trap_unreachable()
for{}
R:b=8524527
goto b
P:b=9023364
goto b
O:b=9017202
goto b
I:b=8423666
goto b
N:b=8952703
goto b
M:b=8952984
goto b
K:b=8987399
goto b
H:b=8850815
goto b
G:b=8524692
goto b
F:b=8482294
goto b
J:H= *_i32(a,uint32(q))
I= *_i32(a,uint32(H)+16)
J= *_i32(a,uint32(I)+4)
b=J+20
goto b
B:p= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(p)+16))
q=p+8
r=G
goto C
w:x=8787396
goto y
k:c=8879606
goto a
j:c=8905609
goto a
r:base.Wasm_trap_unreachable()
for{}
x:c=8524527
goto a
v:c=9023364
goto a
u:c=9017202
goto a
o:c=8423666
goto a
t:c=8952703
goto a
s:c=8952984
goto a
q:c=8987399
goto a
n:c=8850815
goto a
m:c=8524692
goto a
l:c=8482294
goto a
p:Q= *_i32(a,uint32(v))
R= *_i32(a,uint32(Q)+16)
S= *_i32(a,uint32(R)+4)
c=S+20
goto a
h:u= *_i32(a,uint32(f))
P=int32(*_u8(a,uint32(u)+16))
v=u+8
w=P
goto i
T:Fn14149(m,9722699)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
A:if z== -2{goto T
}
Fn14151(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2978(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c int64
var e,g,h,l,i,j,k,n,f int32
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
if l1==0{goto a
}
e=Fn13251(m,l1,9072615,4)
a=m.M
if e==0{goto a
}
g=int32(*_u8(a,uint32(e)+8))
if g==10{goto b
}
i=e
j=g
c:if j&255==4{goto d
}
k=0
Fn10898(m,k,8192,9435162,k)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
a:d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0))=d
*_i64(a,uint32(l0)+8)= -8796714834081922008
*_i32(a,uint32(l0)+20)=1640531535
return
d:f= *_i32(a,uint32(i))
c=0
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0))=c
*_i32(a,uint32(l0)+16)=f
*_i32(a,uint32(l0)+12)=f-2048144777
*_i32(a,uint32(l0)+8)=f+606290984
*_i32(a,uint32(l0)+20)=f+1640531535
return
b:h= *_i32(a,uint32(e))
l=int32(*_u8(a,uint32(h)+16))
i=h+8
j=l
goto c
e:return
}
func Fn3340(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,k,b,l,n,o,p,g,q,r,s,h,t,u,c,i int32
var v,d,j,w,x,e,y,z,A,B,C,D,E int32
var F int64
var G float64
f=0
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+28)=f
Fn3096(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+40
if o==8{goto c
}
g=0
d:q=Fn11539(m,n,g,8800212,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
F= *_i64(a,uint32(b)+40)
if 24<=uint64(F){goto e
}
u= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(u))
i=c-16
Fn3096(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
G= *_f64(a,uint32(b)+32)
x= *_i32(a,uint32(b)+40)
e=c-12
y= *_i32(a,uint32(d))
z= *_i32(a,uint32(y)+44)
A=m.T0[z].(func(*base.Module,int32,float64,int32,int32)int32)(m,d,G,x,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[15]))=C
D= *_i32(a,uint32(e))
if 0<D{goto g
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(A)
b:m.G0=b+48
return
a:return
c:g=l0+16
goto d
e:s=int32(*_u8(a,uint32(l0)+24))
if s==8{goto h
}
h=3
i:Fn11511(m,h,9015892,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
h:h=2
goto i
f:j=0
Fn13876(m,j,8684739,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn3104(m,i,9059163)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3343(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,f,o,p,q,r,g,s,t,u,h,v,w int32
var c,i,x,d,j,y,z,e,A,B,C,D,E,F,G int32
var H int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-32
m.G0=b
f=0
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if q==8{goto d
}
g=0
e:s=Fn11539(m,p,g,8805101,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
H= *_i64(a,uint32(b)+24)
if uint64(H-8)<=18446744073709551608{goto f
}
w= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(w))
i=c-16
Fn3096(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto g
}
z= *_i32(a,uint32(b)+24)
e=c-12
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+96)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,d,z,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[15]))=E
F= *_i32(a,uint32(e))
if 0<F{goto h
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l0+16
goto e
f:u=int32(*_u8(a,uint32(l0)+24))
if u==8{goto i
}
h=2
j:Fn11511(m,h,8808827,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
i:h=1
goto j
g:j=0
Fn13876(m,j,8684739,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:Fn3104(m,i,9059163)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3354(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,f,o,p,q,r,g,s,t,u,h,v,w int32
var c,i,x,d,j,y,z,e,A,B,C,D,E,F,G int32
var H int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-32
m.G0=b
f=0
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if q==8{goto d
}
g=0
e:s=Fn11539(m,p,g,8805101,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
H= *_i64(a,uint32(b)+24)
if uint64(H-8)<=18446744073709551608{goto f
}
w= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(w))
i=c-16
Fn3096(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto g
}
z= *_i32(a,uint32(b)+24)
e=c-12
A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+100)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,d,z,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[15]))=E
F= *_i32(a,uint32(e))
if 0<F{goto h
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l0+16
goto e
f:u=int32(*_u8(a,uint32(l0)+24))
if u==8{goto i
}
h=2
j:Fn11511(m,h,8808827,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
i:h=1
goto j
g:j=0
Fn13876(m,j,8684739,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:Fn3104(m,i,9001414)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3461(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,v,w,x,d,i,y,j,e,k,z,l,b,A int32
var B,f,C,n,c,D,o,E,F,g,G,p,H,I,J,h int32
var q,K,r,L int32
var N int64
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
Fn3096(m,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+28)
if w!=0{goto e
}
d= *_i32(a,uint32(l0)+16)
i=d-40
Fn3096(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=d-32
e= *_i32(a,uint32(j))
if e==0{goto f
}
l=0
b=d-36
A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A)+80)
f=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,l,l,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b))=0
if 1073741823<uint32(f){goto g
}
n=f<<2
h:c=Fn15053(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o= *_i32(a,uint32(j))
E= *_i32(a,uint32(o))
F= *_i32(a,uint32(E)+80)
g=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,c,f,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p= *_i32(a,uint32(b))
if 0<p{goto i
}
I=Fn13257(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
if 0<g{goto j
}
c:Fn38023(m,c)
a=m.M
b:L=m.G0
m.G0=L+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11501(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:k=0
Fn13876(m,k,8641601,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:n= -1
goto h
i:Fn3102(m,i,p,8580019)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
Fn38023(m,c)
a=m.M
goto b
j:h=c
q=g
k:N=int64(*_i32(a,uint32(h)))
Fn11565(m,l1,N)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r=q-1
if r!=0{h=h+4
q=r
goto k
}
goto c
goto c
}
func Fn3684(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,t,u,f,g,v,w,d,x,h int32
var y,z,A,B,i,e,j,C,c,k,l,D int32
_=A
n=m.G0
b=n-32
m.G0=b
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+4)=p
q= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+12)=q
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
r=Fn11538(m,o,9241041,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
t= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(t))
f= *_i32(a,uint32(u-24))
if f==0{goto c
}
w= *_i32(a,uint32(b)+24)
d= *_i32(a,uint32(w))
x= *_i32(a,uint32(d-24))
h=Fn35957(m,f,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h==0{goto d
}
z= *(*int32)(unsafe.Add(a,_consts[17]))
A=Fn11547(m,l1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=16
e= *_i32(a,uint32(d-i))
j=12
C= *_i32(a,uint32(d-j))
c= *_i32(a,uint32(l1))
k=8
l= *_i32(a,uint32(d-k))
*_i32(a,uint32(c-k))=l
*_i32(a,uint32(c-j))=C
*_i32(a,uint32(c-i))=e
if l&65280!=0{goto e
}
f: *_i32(a,uint32(c-24))=h
*_i32(a,uint32(c-20))=0
b:m.G0=b+32
return
a:return
c:g=0
Fn13876(m,g,9048938,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:D= *_i32(a,uint32(e))
*_i32(a,uint32(e))=D+1
goto f
}
func Fn3852(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,B,b,C,D,g,e,h,E,l,F,n,G,H,o,I int32
var J,i,d,K,L,N,p,O,P,q,r,f,s,t,Q,R int32
var u,v,j,S,k,w,T,U,x,V,W,X,Y,Z,y,aa int32
var ab,z,ac,A int32
c= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(c)+4)
b=Fn3826(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if b==0{goto c
}
g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(g)+4)
if e!=0{goto d
}
*_i32(a,uint32(g))=b
l=g
e: *_i32(a,uint32(l)+4)=b
*_i32(a,uint32(b))=6
F= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=F
n=b+8
G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(G)+4)
o=Fn3909(m,l1,n,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o==0{goto f
}
A=o
g:return A
a:return 0
c:D=0
*_u8(a,uint32(l0)+160)=uint8(D)
*_i32(a,uint32(l0)+164)=2
return 1
d:h= *_i32(a,uint32(e)+40)
if h!=0{goto h
}
i: *_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(e)+40)=b
E= *_i32(a,uint32(c)+4)
l=E
goto e
h: *_i32(a,uint32(h)+44)=b
goto i
f:J=21370752
i= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
K=int32(*_u8(a,uint32(i+d-1)))
L=int32(*_u8(a,uint32(K)+uint32(_consts[18])))
N=int32(*_u8(a,uint32(i)))
p=int32(*_u8(a,uint32(N)+uint32(_consts[18])))
O= *(*int32)(unsafe.Add(a,_consts[19]))
P=base.I32_rem_u_s(L*(p*p)+d,O)
q=P<<4
r= *_i32(a,uint32(q)+uint32(_consts[20]))
if r==0{goto b
}
f=q+21370768
s=r
j:t= *_i32(a,uint32(f)+8)
if d==t{goto k
}
if uint32(d)<uint32(t){goto b
}
l:R= *_i32(a,uint32(f)+12)
u=R<<4
v= *_i32(a,uint32(u)+uint32(_consts[21]))
if v!=0{f=J+u
s=v
goto j
}
b:j=0
m:if j!=0{goto n
}
k=0
o:if k==0{goto p
}
x= *_i32(a,uint32(k)+8)
switch x-5{case 0,1,8,9,10,11,13,14,15,19,23,24,30,31,32,33,34,35,36:goto q
default:}
z=0
*_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+24)=x
Fn3865(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
A=z
goto g
k:Q=Fn3799(m,s,i,d)
a=m.M
if Q==0{goto l
}
j=f
goto m
n:S= *_i32(a,uint32(j)+4)
k=S
goto o
p:w=12
*_i32(a,uint32(l0)+164)=w
T= *_i32(a,uint32(l0)+20)
U=1
*_u8(a,uint32(T)+51)=uint8(U)
return w
q:V= *_i32(a,uint32(l0)+132)
W= *_i32(a,uint32(n))
X=Fn3806(m,V,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{y=12
*_i32(a,uint32(l0)+164)=y
aa= *_i32(a,uint32(l0)+20)
ab=1
*_u8(a,uint32(aa)+51)=uint8(ab)
return y
}
Z=0
*_u8(a,uint32(l0)+160)=uint8(Z)
*_i32(a,uint32(l0)+164)=2
return 1
}
func Fn4153(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,E,k,F,G,e,o,f,l,p,q,n,r,s,t int32
var u,v,g,c,w,h,x,i,y,j,z,A,B,H,C,D int32
_=F
d= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+36)
k=d-(b+E)
F=Fn3788(m,l1,l2,k)
a=m.M
G=m.ExcPending
if G!=0{return 0
}
e= *_i32(a,uint32(l1))
if e==0{return 2
}
if uint32(b)<uint32(d){o=(d-b)&3
if o==0{u=e
v=b
}else{f=e
l=b
p=o
for{q=int32(*_u8(a,uint32(l)))
if q!=0{*_u8(a,uint32(f))=uint8(q)
n=f+1
}else{n=f
}
r=1
s=l+r
t=p-r
if t!=0{f=n
l=s
p=t
continue
}
break
break
}
u=n
v=s
}
if uint32(b-d)<=4294967292{g=u
c=v
for{w=int32(*_u8(a,uint32(c)))
if w!=0{*_u8(a,uint32(g))=uint8(w)
h=g+1
}else{h=g
}
x=int32(*_u8(a,uint32(c+1)))
if x!=0{*_u8(a,uint32(h))=uint8(x)
i=h+1
}else{i=h
}
y=int32(*_u8(a,uint32(c+2)))
if y!=0{*_u8(a,uint32(i))=uint8(y)
j=i+1
}else{j=i
}
z=int32(*_u8(a,uint32(c+3)))
if z!=0{*_u8(a,uint32(j))=uint8(z)
A=j+1
}else{A=j
}
B=c+4
if B!=d{g=A
c=B
continue
}
break
break
}
}else{}
H= *_i32(a,uint32(l1))
C=H
}else{C=e
}
D=0
*_u8(a,uint32(C+k))=uint8(D)
*_i32(a,uint32(l1)+4)=k
return D
}
func Fn4341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var C,s,a,i,t,D,E,b,j,f,d,u,g,k,h,F int32
var v,G,H,I,e,w,l,x,y,n,z,o,p,q,A,J int32
var K,r,B int32
if l3!=0{goto e
}
C=m.G0
s=4096
a=C-s
m.G0=a
i=l0+l1<<2
t=a+s
if l1==0{goto f
}
b=a
j=l0
f=a
d=t
g:u= *(*int32)(unsafe.Add(c,uint32(j)))
if uint32(u)<=127{goto h
}
o=b
p=f
q=d
i:A=j+4
if uint32(A)<uint32(i){b=o
j=A
f=p
d=q
goto g
}
J=Fn4331(m,l0,i,p,o,q,a,l2)
c=m.M
K=m.ExcPending
if K!=0{goto a
}
r=J
c:m.G0=a+4096
B=r
j:return B
e:B=l3
goto j
f:D=Fn4331(m,l0,i,a,a,t,a,l2)
c=m.M
E=m.ExcPending
if E==0{r=D
goto c
}
a:return 0
h:if uint32(f)<uint32(d){goto k
}
g=d-b
k=g<<1
if b==a{goto l
}
v=Fn4328(m,b,k)
c=m.M
G=m.ExcPending
if G!=0{goto a
}
if v!=0{e=v
goto b
}
H=Fn4330(m,b)
c=m.M
I=m.ExcPending
if I!=0{goto a
}
w=b
l=H
x=d
m:if l!=0{y=w
n=l
z=x
goto d
}
n:r=2
goto c
d: *(*uint8)(unsafe.Add(c,uint32(n)))=uint8(u)
o=y
p=n+1
q=z
goto i
k:y=b
n=f
z=d
goto d
b:w=e
l=e+g
x=e+k
goto m
l:h=Fn4327(m,k)
c=m.M
F=m.ExcPending
if F!=0{goto a
}
if h==0{goto n
}
if g==0{e=h
goto b
}
base.MemoryCopy(m,h,b,g)
e=h
goto b
}
func Fn4852(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,c,t,g,u,e,v,h,w,x,i,y,z,b,A int32
var d,B,C,D,E,F,G,j,k,l,H,I,J,K,n,o int32
var p,q,r,L int32
var N int64
f=0
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
e=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
h=1
w=Fn11526(m,e,c+8,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{o=e
p=h
q=9
goto c
}
g:i=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==10{goto h
}
b=i
i:A=int32(*_u8(a,uint32(b)+8))
if A!=7{goto b
}
d= *_i32(a,uint32(b))
B= *_i32(a,uint32(d))
if uint32(B)<2{goto b
}
C=Fn13279(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=C
E=int32(*_u8(a,uint32(d)+4))
if E&64!=0{goto b
}
F= *_i32(a,uint32(d))
*_i32(a,uint32(d))=F-1
b:G= *_i32(a,uint32(l0)+16)
j=G-16
k= *_i32(a,uint32(j))
if k==0{goto j
}
if k!=0{}
I= *_i32(a,uint32(c)+8)
J=Fn4853(m,j,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto k
}
n=2
l: *_i32(a,uint32(l1)+8)=n
d:m.G0=c+16
return
c:r=0
Fn11503(m,q,p,r,r,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
e:g=2
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{o=f
p=f
q=1
goto c
}
a:return
f:N= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=N
goto g
h:z= *_i32(a,uint32(i))
b=z+8
goto i
j:l=0
Fn13876(m,l,9058008,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
k:n=3
goto l
}
func Fn4944(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,l,n,o,g,p,q,r,d,e,s,t,u,h,v int32
var w,x,f,y,z,A,B,C,i,D,j,E,F,k,G,H int32
var I int32
c=m.G0
b=c+ -64
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=c+ -4
if n==8{goto c
}
g=0
d:p=Fn11539(m,l,g,9242667,c+-16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(r))
e= *_i32(a,uint32(d-8))
if e==0{goto e
}
h= *_i32(a,uint32(e)+8)
if h==0{goto f
}
f= *_i32(a,uint32(e))
y= *_i32(a,uint32(f))
if y==0{goto g
}
Fn4943(m,f,0,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(b)+60)
D= *_i32(a,uint32(i))
j=8
E= *_i32(a,uint32(D-j))
*_i32(a,uint32(E)+8)=0
F= *_i32(a,uint32(i))
k=F-j
G= *_i32(a,uint32(k))
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(k))=0
Fn11415(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:s= *_i32(a,uint32(d)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(d)+16)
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
func Fn4996(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,k,l,n,g,o,p,q,d,e,r,s,t,u,v int32
var w,x,y,h,z,A,B,i,C,D,j int32
var f int64
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto c
}
g=0
d:o=Fn11539(m,k,g,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto e
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto f
}
y= *_i32(a,uint32(e))
h= *_i32(a,uint32(y))
z= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(z)+84)
f=m.T0[A].(func(*base.Module,int32)int64)(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if uint64(f)<=9223372036854775806{goto g
}
*_i64(a,uint32(b)+32)=f
i=Fn13852(m,0,8442292,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=i
D= *_i32(a,uint32(i)+4)
if D&64!=0{goto h
}
j=262
i: *_i32(a,uint32(l1)+8)=j
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto b
h:j=6
goto i
}
func Fn4999(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,k,l,n,g,o,p,q,d,e,r,s,t,u,v int32
var w,x,y,h,z,A,B,i,C,D,j int32
var f int64
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto c
}
g=0
d:o=Fn11539(m,k,g,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto e
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto f
}
y= *_i32(a,uint32(e))
h= *_i32(a,uint32(y))
z= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(z)+92)
f=m.T0[A].(func(*base.Module,int32)int64)(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if uint64(f)<=9223372036854775806{goto g
}
*_i64(a,uint32(b)+32)=f
i=Fn13852(m,0,8442292,c+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=i
D= *_i32(a,uint32(i)+4)
if D&64!=0{goto h
}
j=262
i: *_i32(a,uint32(l1)+8)=j
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto b
h:j=6
goto i
}
func Fn5061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,c,f,g,h,u,v,w,x,i,j,y,k,l int32
var z,A,B,n,C,D,o,E,d,e,F,p,q,b int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-32
m.G0=c
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:h= -1
if l2!=0{b=h
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c))=v
Fn13876(m,0,9048228,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=h
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(f)+8)
if x==0{goto g
}
k= *_i32(a,uint32(g))
if k==0{goto h
}
n= *_i32(a,uint32(k))
C= *_i32(a,uint32(n)+864)
D= *_i32(a,uint32(C)+72)
o=m.T0[D].(func(*base.Module,int32)int32)(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=Fn37997(m,o)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
q=0
*_u8(a,uint32(d+p))=uint8(q)
b=q
goto a
d:g= *_i32(a,uint32(f))
if g!=0{goto f
}
goto e
b:return 0
g:i= -1
if l2!=0{b=i
goto a
}
j=0
Fn13876(m,j,8505515,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=i
goto a
h:l= -1
if l2!=0{b=l
goto a
}
z= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c)+16)=A
Fn13876(m,0,9022407,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=l
goto a
i:base.MemoryCopy(m,p,o,d)
goto j
}
func Fn5064(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,c,f,g,h,u,v,w,x,i,j,y,k,l int32
var z,A,B,n,C,D,o,E,d,e,F,p,q,b int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-32
m.G0=c
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:h= -1
if l2!=0{b=h
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c))=v
Fn13876(m,0,9048228,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=h
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
k= *_i32(a,uint32(g))
if k==0{goto h
}
n= *_i32(a,uint32(k))
C= *_i32(a,uint32(n)+864)
D= *_i32(a,uint32(C)+100)
o=m.T0[D].(func(*base.Module,int32)int32)(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=Fn37997(m,o)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
q=0
*_u8(a,uint32(d+p))=uint8(q)
b=q
goto a
d:g= *_i32(a,uint32(f))
if g!=0{goto f
}
goto e
b:return 0
g:i= -1
if l2!=0{b=i
goto a
}
j=0
Fn13876(m,j,8505515,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=i
goto a
h:l= -1
if l2!=0{b=l
goto a
}
z= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c)+16)=A
Fn13876(m,0,9022407,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=l
goto a
i:base.MemoryCopy(m,p,o,d)
goto j
}
func Fn5067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,c,f,g,h,u,v,w,x,i,j,y,k,l int32
var z,A,B,n,C,D,o,E,d,e,F,p,q,b int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-32
m.G0=c
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:h= -1
if l2!=0{b=h
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c))=v
Fn13876(m,0,9048228,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=h
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
k= *_i32(a,uint32(g))
if k==0{goto h
}
n= *_i32(a,uint32(k))
C= *_i32(a,uint32(n)+864)
D= *_i32(a,uint32(C)+92)
o=m.T0[D].(func(*base.Module,int32)int32)(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=Fn37997(m,o)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
q=0
*_u8(a,uint32(d+p))=uint8(q)
b=q
goto a
d:g= *_i32(a,uint32(f))
if g!=0{goto f
}
goto e
b:return 0
g:i= -1
if l2!=0{b=i
goto a
}
j=0
Fn13876(m,j,8505515,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=i
goto a
h:l= -1
if l2!=0{b=l
goto a
}
z= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c)+16)=A
Fn13876(m,0,9022407,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=l
goto a
i:base.MemoryCopy(m,p,o,d)
goto j
}
func Fn5069(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,c,f,g,h,u,v,w,x,i,j,y,k,l int32
var z,A,B,n,C,D,o,E,d,e,F,p,q,b int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-32
m.G0=c
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:h= -1
if l2!=0{b=h
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c))=v
Fn13876(m,0,9048228,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=h
a:m.G0=c+32
return b
c:base.Wasm_trap_unreachable()
for{}
f:x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
k= *_i32(a,uint32(g))
if k==0{goto h
}
n= *_i32(a,uint32(k))
C= *_i32(a,uint32(n)+864)
D= *_i32(a,uint32(C)+76)
o=m.T0[D].(func(*base.Module,int32)int32)(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=Fn37997(m,o)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
q=0
*_u8(a,uint32(d+p))=uint8(q)
b=q
goto a
d:g= *_i32(a,uint32(f))
if g!=0{goto f
}
goto e
b:return 0
g:i= -1
if l2!=0{b=i
goto a
}
j=0
Fn13876(m,j,8505515,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
b=i
goto a
h:l= -1
if l2!=0{b=l
goto a
}
z= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c)+16)=A
Fn13876(m,0,9022407,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=l
goto a
i:base.MemoryCopy(m,p,o,d)
goto j
}
func Fn5198(m*base.Module,l0 int32){a:=m.M
var q,r,s,t,d,e,u,f,v,g,h,i,c,j,w,b int32
var x,y,k,z,A,l,B,C,D,E,n,F,o,p,G int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
t=int32(*_u8(a,uint32(l0)+6))
if t&64!=0{goto e
}
h=l0
i=l0+8
f:c=h
g:j= *_i32(a,uint32(c+4))
if j&4194304!=0{goto h
}
if j&16777216==0{goto a
}
b= *_i32(a,uint32(c))
x= *(*int32)(unsafe.Add(a,_consts[24]))
y=int32(*_u8(a,uint32(x)+296))
if y==0{goto i
}
j:C= *_i32(a,uint32(b)+16)
D=Fn5218(m,b,C+21)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[24]))
F= *_i32(a,uint32(n)+320)
*_i32(a,uint32(n)+320)=D+F
k:o=b
l: *_i32(a,uint32(c))=o
a:p=c+8
if uint32(p)<uint32(i){c=p
goto g
}
G=m.G0
m.G0=G+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d= *(*int32)(unsafe.Add(a,_consts[24]))
e= *_i32(a,uint32(l0))
u= *_i32(a,uint32(e))
f=u<<3
v= *_i32(a,uint32(d)+320)
*_i32(a,uint32(d)+320)=f+v+8
g=e+4
h=g
i=g+f
goto f
h:Fn5198(m,c)
a=m.M
w=m.ExcPending
if w==0{goto a
}
b:return
i:k= *(*int32)(unsafe.Add(a,_consts[25]))
z= *_i32(a,uint32(k)+152)
if uint32(z)<=uint32(b){goto m
}
c:l=Fn5233(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if l!=b{o=l
goto l
}
goto j
m:A= *_i32(a,uint32(k)+156)
if uint32(b)<uint32(A){goto k
}
goto c
goto c
}
func Fn5444(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var n,o,p,b,q,e,r,s,t,u,v,w,x,f,y,z int32
var A,B,g,C,D,E,F,G,h,H,I,J,K,L,N,i int32
var O,P,d,Q,R,S,T,U,j,V,W,X,Y,Z,aa,ab int32
var k,l,c int64
_=S
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
b= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(b))
e= *_i32(a,uint32(q))
r= *_i32(a,uint32(l1)+16)
s= *_i32(a,uint32(e)+864)
t= *_i32(a,uint32(s)+12)
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,e,l1+20,r)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto e
}
x= *_i32(a,uint32(b))
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(f)+864)
z= *_i32(a,uint32(y)+124)
k=m.T0[z].(func(*base.Module,int32)int64)(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!= -1{goto f
}
Fn5440(m,l0,0,9124145,269)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+16)
if aa!=0{goto g
}
l=0
h:c=l
b:ab=m.G0
m.G0=ab+32
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:Fn5440(m,l0,0,9124145,264)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= -1
goto b
f:B= *_i32(a,uint32(b))
g= *_i32(a,uint32(B))
C= *_i32(a,uint32(g)+864)
D= *_i32(a,uint32(C)+36)
E=m.T0[D].(func(*base.Module,int32)int32)(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
i:c=base.I64_extend32_s(k)
goto b
c:G= *_i32(a,uint32(b))
h= *_i32(a,uint32(G))
H= *_i32(a,uint32(h)+864)
I= *_i32(a,uint32(H)+32)
J=m.T0[I].(func(*base.Module,int32)int32)(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto j
}
N= *_i32(a,uint32(b))
i= *_i32(a,uint32(N))
O= *_i32(a,uint32(i)+864)
P= *_i32(a,uint32(O)+28)
d=m.T0[P].(func(*base.Module,int32)int32)(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d!=0{goto k
}
l:U= *_i32(a,uint32(b))
j= *_i32(a,uint32(U))
V= *_i32(a,uint32(j)+864)
W= *_i32(a,uint32(V)+36)
X=m.T0[W].(func(*base.Module,int32)int32)(m,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto c
}
goto i
j:Fn5440(m,l0,0,9124145,277)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= -1
goto b
k:R= *_i32(a,uint32(d)+108)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,d,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto l
g:l= -1
goto h
}
func Fn5799(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,e,n,o,c,d,p,q,r,s,t,u,v int32
var w,f,x,y,g,z,A,h,B,C,D,E,F,i,G,H int32
var I,J,K int32
_,_,_,_=q,v,E,H
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(e)+20)
o= *_i32(a,uint32(n))
c=e-o
d= *_i32(a,uint32(c))
if d==0{goto e
}
s=int32(*_u16(a,uint32(d)+268))
t=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if t!=1{goto c
}
if s&128!=0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[26]))
v=Fn11991(m,u,0,8407218,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[26]))
q=Fn11991(m,p,0,8520894,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:f=d+240
x=int32(*_u8(a,uint32(f)+8))
if x!=0{goto f
}
y= *_i32(a,uint32(f)+16)
g=base.B2i32(y!=0)
g:if g==0{goto h
}
z= *_i32(a,uint32(c))
Fn5827(m,z+240)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h= *_i32(a,uint32(c))
B=int32(*_u16(a,uint32(h)+268))
C=B|2
*_u16(a,uint32(h)+268)=uint16(C)
D= *_i32(a,uint32(c))
E=Fn5833(m,D,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i= *_i32(a,uint32(b)+12)
if i!=0{goto i
}
*_i32(a,uint32(l1)+8)=3
goto b
f:g=1
goto g
h: *_i32(a,uint32(l1)+8)=3
goto b
i: *_i32(a,uint32(b))=i
G= *(*int32)(unsafe.Add(a,_consts[28]))
H=Fn11991(m,G,0,8635152,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+12)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn6497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,i,j,k,l,c,n,o,p,f,d,q,r,s,t int32
var u,v,w,x,g,y,z,A,B,C,e int32
var D int64
_,_=v,B
h=m.G0
b=h-48
m.G0=b
i=Fn6499(m,l2,b+4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<0{goto d
}
c= *_i32(a,uint32(b)+4)
if c== -1{goto e
}
if 0<c{goto f
}
g: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
b:y=int32(*_u16(a,uint32(l2)+148))
if y==0{goto h
}
A= *_i32(a,uint32(l3))
B=Fn13302(m,A,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i:e=0
c:m.G0=b+48
return e
a:return 0
d:k=int32(*_u16(a,uint32(l2)+148))
if k==0{goto j
}
Fn11567(m,l3,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e= -1
goto c
j: *_i32(a,uint32(l1)+8)=2
e= -1
goto c
f:o=Fn13257(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=o
f=c
k:d=Fn6501(m,l2,b+28)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{goto l
}
s= *_i32(a,uint32(b)+28)
Fn6502(m,l2,d,s,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+8)
v=Fn13302(m,u,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m:g=f-1
if g!=0{f=g
goto k
}
goto b
e:n=int32(*_u8(a,uint32(l2)+186))
if n!=1{goto g
}
*_i32(a,uint32(b)+16)=1
goto b
l:Fn11567(m,b+8,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto m
h:z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=z
D= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=D
goto i
}
func Fn6639(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,f,h,q,r,i,s,t,g,u,v,w int32
var x,y,z,j,c,d,A,k,B,e int32
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
f=2
if o==8{goto c
}
h=0
d:q=Fn11539(m,n,h,8603560,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{e=f
goto a
}
i= *_i32(a,uint32(b)+28)
s=int32(*_u8(a,uint32(i)+8))
if s!=8{e=f
goto a
}
t= *_i32(a,uint32(i))
g= *_i32(a,uint32(t-8))
if g==0{e=f
goto a
}
u= *_i32(a,uint32(b)+24)
v= *_i32(a,uint32(b)+20)
w=Fn6673(m,g,u,v,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto e
}
y= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(y+z<<2))
c= *_i32(a,uint32(j)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1))=d
B=0
*_u8(a,uint32(c+k))=uint8(B)
e=262
a: *_i32(a,uint32(l1)+8)=e
m.G0=b+32
return
c:h=l0+16
goto d
b:return
e:e=1
goto a
f:base.MemoryCopy(m,k,j+20,c)
goto g
}
func Fn6866(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,g,i,u,v,d,j,w,k,x,e,b,y,l,h,f int32
var z,A,B,n,o,c,p,C,D,E,q,F,G,H,r,s int32
t= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(t-17760))
i= *_i32(a,uint32(g)+20)
if i!=0{u= *_i32(a,uint32(g)+8)
v= *_i32(a,uint32(g)+16)
d=v
j=i
for{w=int32(*_u8(a,uint32(d)+8))
if w==0{}else{k= *_i32(a,uint32(d))
x= *_i32(a,uint32(k))
*_i64(a,uint32(x)+192)=0
e= *_i32(a,uint32(k)+40)
if e==0{}else{b= *_i32(a,uint32(e)+20)
if b==0{}else{y= *_i32(a,uint32(e)+8)
l=y<<2&16
h=32-l
f= *_i32(a,uint32(e)+16)
if b&1!=0{z=int32(*_u8(a,uint32(f)+8))
if z!=0{A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A))
*_i64(a,uint32(B)+192)=0
}else{}
n=f+h
o=b-1
}else{n=f
o=b
}
if b==1{}else{c=n
p=o
for{C=int32(*_u8(a,uint32(c+8)))
if C!=0{D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D))
*_i64(a,uint32(E)+192)=0
}else{}
q=c+(0-l)
F=int32(*_u8(a,uint32(q+40)))
if F!=0{G= *_i32(a,uint32(q+32))
H= *_i32(a,uint32(G))
*_i64(a,uint32(H)+192)=0
}else{}
r=p-2
if r!=0{c=c+h+h
p=r
continue
}
break
break
}
}
}
}
}
s=j-1
if s!=0{d=d+(32-u<<2&16)
j=s
continue
}
break
break
}
}else{}
return
}
func Fn6904(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,d,N,g,O,P,l,Q,e,n,R,f,S,o,T,h int32
var p,q,i,j,r,s,U,t,u,v,w,x,y,z,b,c int32
var A,B,V,C,D,W,E,F,X,G,H,Y,I,J,k,K int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq int32
var ar,as,at,au,av int64
_=ai
L=m.G0
d=L-16
m.G0=d
N= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
g=N-83320
O= *_i32(a,uint32(g))
P=int32(*_u16(a,uint32(O)+148))
if P==1{goto e
}
e= *_i32(a,uint32(l0)+28)
if e<=1{goto f
}
f=Fn11470(m,e,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[30]))
T= *_i32(a,uint32(o)+28)
if uint32(T)<uint32(e){k= -1
goto c
}
h=0
if e==h{k=h
goto c
}
p=o+48
q=e&3
if q==0{goto g
}
i=f
j=p
r=q
h:ar= *_i64(a,uint32(j))
s=8
U= *_i32(a,uint32(j+s))
*_i32(a,uint32(i+s))=U
*_i64(a,uint32(i))=ar
t=16
u=j+t
v=i+t
w=r-1
if w!=0{i=v
j=u
r=w
goto h
}
x=v
y=u
z=e& -4
i:if uint32(e)<4{k=h
goto c
}
b=x
c=y
A=z
j:as= *_i64(a,uint32(c))
B=8
V= *_i32(a,uint32(c+B))
*_i32(a,uint32(b+B))=V
*_i64(a,uint32(b))=as
C=16
at= *_i64(a,uint32(c+C))
D=24
W= *_i32(a,uint32(c+D))
*_i32(a,uint32(b+D))=W
*_i64(a,uint32(b+C))=at
E=32
au= *_i64(a,uint32(c+E))
F=40
X= *_i32(a,uint32(c+F))
*_i32(a,uint32(b+F))=X
*_i64(a,uint32(b+E))=au
G=48
av= *_i64(a,uint32(c+G))
H=56
Y= *_i32(a,uint32(c+H))
*_i32(a,uint32(b+H))=Y
*_i64(a,uint32(b+G))=av
I= -64
J=A-4
if J!=0{b=b-I
c=c-I
A=J
goto j
}
k=h
c:if k== -1{goto d
}
K=Fn6884(m,g,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if K<0{goto d
}
aa=Fn6351(m,d,e-1,f+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto k
}
d:Fn11415(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
e:l=0
Fn10898(m,l,2,8972528,l)
a=m.M
Q=m.ExcPending
if Q==0{*_i32(a,uint32(l1)+8)=2
goto b
}
a:return
f:n=0
Fn10898(m,n,2,8968793,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(d)+4)
af=Fn6956(m,g,K,ad,ae,-1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af<0{goto l
}
Fn7000(m,l0,l1,g,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(d))
Fn11415(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn11415(m,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
g:x=f
y=p
z=e
goto i
l:ah= *(*int32)(unsafe.Add(a,_consts[31]))
ai=Fn11970(m,ah,8968403,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(d))
Fn11415(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn11415(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6983(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var i,w,b,d,e,f,x,y,z,A,B,j,C,c,h,D int32
var E,F,G,H,k,I,J,l,K,n,L,N,O,P,o,p int32
var q,r,s int32
var t,g,u,v int64
var Q float64
i=0
w=m.G0
b=w-32
m.G0=b
if base.I32_wrap_i64(l2)&1!=0{goto d
}
if l2!=0{goto e
}
f:s=0
g:m.G0=b+32
return s
d:s= -1
goto g
e:t=l2
g=0
d=i
e=i
h:f=Fn6501(m,l0,b+28)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f!=0{goto i
}
u=g
q=d
r=e
j:v=t-1
if v!=0{t=v
g=u
d=q
e=r
goto h
}
goto f
a:return 0
i:if base.I32_wrap_i64(g)&1==0{goto k
}
Fn6502(m,l0,d,e,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+16))
if A==6{goto l
}
j=Fn13655(m,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=j
h=j
m:D= *_i32(a,uint32(h)+16)
Q=Fn37967(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn11553(m,l1,h+20,D,Q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c==0{goto b
}
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto b
}
H= *_i32(a,uint32(c))
k=H-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:J=int32(*_u8(a,uint32(b)+17))
if J==0{goto c
}
l= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(l))
n=K-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
L= *_i32(a,uint32(b)+8)
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11415(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=d
p=e
n:u=g+1
q=o
r=p
goto j
k:y= *_i32(a,uint32(b)+28)
o=f
p=y
goto n
l:B= *_i32(a,uint32(b)+8)
c=0
h=B
goto m
}
func Fn7002(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,b,k,l,d,n,o,p,q,r,s,t,u,v int32
var c,w,x,y,z,A,B,C int32
var D,e,E,F,f,g,G int64
_=A
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0))
switch k-36{case 0:goto f
default:case 6:goto g
case 7:goto h
case 22:goto i
}
Fn11567(m,l2,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
g:if l1==0{goto c
}
E= *_i64(a,uint32(l0)+24)
if 0<=E{goto c
}
Fn11566(m,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:e= *_i64(a,uint32(l0)+8)
if 0<=e{goto j
}
Fn11566(m,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:d= *_i32(a,uint32(l0)+16)
if d!=0{goto k
}
Fn11567(m,l2,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
i:D=int64(*_u32(a,uint32(l0)+4))
Fn11565(m,l2,D)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
k:n= *_i32(a,uint32(l0)+8)
Fn11572(m,l2,d,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
j:q= *_i32(a,uint32(l0)+16)
Fn11572(m,l2,q,base.I32_wrap_i64(e))
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
F= *_i64(a,uint32(l0)+24)
if 0<F{goto l
}
d:z= *_i32(a,uint32(l2))
A=Fn13301(m,z,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
l:c=0
f=0
m:w= *_i32(a,uint32(l0)+32)
x= *_i32(a,uint32(w+c))
Fn7002(m,x,l1,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=f+1
G= *_i64(a,uint32(l0)+24)
if g<G{c=c+4
f=g
goto m
}
goto d
goto d
}
func Fn7012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
k= *_i32(a,uint32(l2)+uint32(_consts[32]))
l= *_i32(a,uint32(l2)+uint32(_consts[33]))
n=Fn6569(m,k,l,base.B2i32(l3== -559038242),b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<0{goto d
}
w= *_i32(a,uint32(l2))
x=int32(*_u16(a,uint32(w)+148))
if x!=1{goto e
}
C= *_i32(a,uint32(l2)+uint32(_consts[34]))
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
func Fn7022(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,f,n,g,o,p,h,q,r,s,b,c,t,i,u,j int32
var v,w,k,e,x,l,y,z,A,B,C,D,E,F,G int32
var H,I int64
_=C
d= *_i32(a,uint32(l3)+4)
f=base.I32_div_s(d,int32(2))
n= *_i32(a,uint32(l2)+uint32(_consts[35]))
if n==58{goto e
}
i=0
Fn10898(m,i,2,9174042,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if uint32(d+1)<3{goto c
}
j=f
f:v= *_i32(a,uint32(l3))
Fn11567(m,v,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=j-1
if k!=0{j=k
goto f
}
c:return
d:Fn11415(m,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
b:E= *_i32(a,uint32(l3))
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
g:A= *_i32(a,uint32(l2)+uint32(_consts[34]))
B= *_i32(a,uint32(l3))
C=Fn13301(m,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:e= *_i32(a,uint32(c)+8)
x= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=e
if l&65280!=0{goto i
}
j:Fn13803(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
e:if 3<=uint32(d+1){goto k
}
l:q=int32(*_u16(a,uint32(l3)+8))
if q==0{goto d
}
r= *_i32(a,uint32(l2))
s=int32(*_u16(a,uint32(r)+148))
if s==1{goto g
}
b= *_i32(a,uint32(l3))
c= *_i32(a,uint32(b))
t=int32(*_u8(a,uint32(b)+8))
if t==10{goto h
}
I= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=I
*_i32(a,uint32(l1))=c
goto b
k:g=f
m:o= *_i32(a,uint32(l3))
H= *_i64(a,uint32(l2)+uint32(_consts[33]))
Fn11565(m,o,H)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=g-1
if h!=0{g=h
goto m
}
goto l
a:return
i:y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
goto j
}
func Fn7271(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,o,E,c,F,d,b,G,h,e,H,p,I,i,j,q int32
var r,s,f,t,g,u,J,k,K,v,w,L,N,x,O,P int32
var l,Q,R,S,y,z,A,B,T,U,C,n int32
D= *_i32(a,uint32(l0)+28)
if D!=1{goto f
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[36]))
G=int32(*_u8(a,uint32(l0)+56))
if G==8{goto g
}
l=b
h:if l==0{goto i
}
R= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,R+20,0,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
f:o=1
Fn11502(m,o,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
F=m.ExcPending
if F==0{return
}
a:return
c:return
j:y=2
z= *_i32(a,uint32(v))
if z==0{n=y
goto d
}
A= *_i32(a,uint32(z)+36)
if A==0{n=y
goto d
}
B=2
T= *_i32(a,uint32(k-8))
U= *_i32(a,uint32(A+base.B2i32(T!=1)<<(uint(B)%32)))
if U!=0{goto k
}
C=B
l:n=C
d: *_i32(a,uint32(l1)+8)=n
goto c
g:h= *_i32(a,uint32(d))
if b==0{k=h
goto e
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto e
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto m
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
J= *_i32(a,uint32(d))
k=J
e:K= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(K-16))
if v!=0{goto j
}
w= *(*int32)(unsafe.Add(a,_consts[10]))
if w!=0{goto q
}
r:x=0
Fn13876(m,x,8521472,x)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
p:P= *(*int32)(unsafe.Add(a,_consts[36]))
l=P
goto h
m:p= *_i32(a,uint32(e)+312)
if p==0{goto s
}
I= *_i32(a,uint32(e)+328)
i=I
j=p-1
t:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto b
}
if j!=0{i=i+4
j=j-1
goto t
}
g=r
goto b
s:u=0
goto o
q:L= *_i32(a,uint32(w)+16)
N= *(*int32)(unsafe.Add(a,_consts[37]))
if L==N{goto c
}
goto r
i:Fn11503(m,9,1,0,18,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
k:C=3
goto l
}
func Fn7527(m*base.Module,l0 int32)int32{a:=m.M
var B,ai,d,p,g,C,aj,ak,D,o,al,q,am,an,E,r int32
var b,h,F,i,G,ao,ap,H,aq,ar,as,I,at,J,s,K int32
var L,N,O,P,t,au,Q,R,e,S,av,u,aw,ax,T,j int32
var U,v,ay,V,az,W,aA,X,c,k,Y,l,Z,aB,w,aC int32
var aD,aa,aE,aF,aG,ab,aH,ac,x,ad,ae,af,ag,ah,n,y int32
var z,A,aI,aJ,aK,f int32
B=0
ai=m.G0
d=ai-32
m.G0=d
if l0==B{goto s
}
p= *_i32(a,uint32(l0)+44)
if p==0{goto t
}
if p!=0{goto u
}
v:o=0
w:if o!=0{goto x
}
y:Q= *_i32(a,uint32(l0)+44)
R=8856155
if Q!=0{goto z
}
A:j=0
i:if j==0{goto B
}
U=j+12
v=0
ay= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(ay)+12)
az= *_i32(a,uint32(j)+12)
W= *_i32(a,uint32(az)+40)
aA=int32(*_u8(a,uint32(W)))
X=8856155
if V==v{goto c
}
c=V
k=v
d:Y= *_i32(a,uint32(c)+44)
if Y==0{goto j
}
l=Y
C:Z= *_i32(a,uint32(l)+8)
if Z==0{goto b
}
aB=Fn37990(m,Z,9021539)
a=m.M
if aB!=0{goto b
}
w= *_i32(a,uint32(l)+36)
if w==0{goto D
}
aC= *_i32(a,uint32(w)+8)
aD=Fn37990(m,aC,X)
a=m.M
if aD!=0{goto b
}
E:aE= *_i32(a,uint32(l)+12)
aF= *_i32(a,uint32(aE)+40)
aG=Fn37990(m,aF,W+base.B2i32(aA==35))
a=m.M
if aG==0{n=c
goto k
}
j:ab= *_i32(a,uint32(c)+12)
if ab==0{goto l
}
aH= *_i32(a,uint32(c)+4)
switch aH-5{case 0,9:goto l
default:}
c=ab
k=k+1
goto d
a:m.G0=d+32
return f
s:f=B
goto a
t:f=l0
goto a
e:aI= *_i32(a,uint32(z))
aJ= *_i32(a,uint32(aI)+40)
*_i32(a,uint32(d))=aJ
Fn13870(m,1,A,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto m
}
f=y
goto a
u:g=p
F:C= *_i32(a,uint32(g)+8)
if C==0{goto n
}
aj=Fn37990(m,C,8867711)
a=m.M
if aj!=0{goto n
}
ak= *_i32(a,uint32(g)+36)
if 0|ak==0{o=g
goto w
}
n:D= *_i32(a,uint32(g)+24)
if D!=0{g=D
goto F
}
goto v
x:al= *_i32(a,uint32(o)+12)
q= *_i32(a,uint32(al)+40)
am=int32(*_u8(a,uint32(q)))
if am==35{goto G
}
*_i32(a,uint32(d)+16)=q
Fn13870(m,1,9570037,d+16)
a=m.M
au=m.ExcPending
if au!=0{goto m
}
goto y
G:an= *_i32(a,uint32(l0)+32)
E= *_i32(a,uint32(an)+12)
r=0
if E==r{goto f
}
b=E
h=r
g:F= *_i32(a,uint32(b)+44)
if F==0{goto o
}
i=F
H:G= *_i32(a,uint32(i)+8)
if G==0{goto p
}
ao=Fn37990(m,G,9021539)
a=m.M
if ao!=0{goto p
}
ap= *_i32(a,uint32(i)+36)
if r|ap==0{goto I
}
p:H= *_i32(a,uint32(i)+24)
if H!=0{i=H
goto H
}
o:I= *_i32(a,uint32(b)+12)
if I==0{goto q
}
at= *_i32(a,uint32(b)+4)
switch at-5{case 0,9:goto q
default:}
b=I
h=h+1
goto g
J:if t!=0{f=t
goto a
}
y=0
z=o+12
A=9570083
goto e
r:goto J
f:t=0
goto r
I:aq= *_i32(a,uint32(i)+12)
ar= *_i32(a,uint32(aq)+40)
as=Fn37990(m,ar,q+1)
a=m.M
if as==0{t=b
goto r
}
goto o
q:J= *_i32(a,uint32(b)+24)
if J!=0{b=J
goto g
}
if h==0{goto f
}
s=1-h
K=b
K:L= *_i32(a,uint32(K)+20)
N= *_i32(a,uint32(L)+24)
if N!=0{b=N
h=0-s
goto g
}
O=1
P=s+O
if P!=O{s=P
K=L
goto K
}
goto f
m:return 0
z:e=Q
L:S= *_i32(a,uint32(e)+8)
if S==0{goto h
}
av=Fn37990(m,S,8867817)
a=m.M
if av!=0{goto h
}
u= *_i32(a,uint32(e)+36)
if u==0{goto M
}
aw= *_i32(a,uint32(u)+8)
ax=Fn37990(m,aw,R)
a=m.M
if ax==0{j=e
goto i
}
h:T= *_i32(a,uint32(e)+24)
if T!=0{e=T
goto L
}
goto A
M:if R|u!=0{goto h
}
j=e
goto i
B:f=l0
goto a
N:if n==0{y=v
z=U
A=9570083
goto e
}
if l0!=n{goto O
}
y=n
z=U
A=9564714
goto e
k:goto N
c:n=0
goto k
b:aa= *_i32(a,uint32(l)+24)
if aa!=0{l=aa
goto C
}
goto j
D:if X|w==0{goto E
}
goto b
l:ac= *_i32(a,uint32(c)+24)
if ac!=0{c=ac
goto d
}
if k==0{goto c
}
x=1-k
ad=c
P:ae= *_i32(a,uint32(ad)+20)
af= *_i32(a,uint32(ae)+24)
if af!=0{c=af
k=0-x
goto d
}
ag=1
ah=x+ag
if ah!=ag{x=ah
ad=ae
goto P
}
goto c
O:f=n
goto a
}
func Fn7546(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,C,q,r,b,c,h,s,i,j,t,k,u,v,w int32
var d,l,n,e,x,y,z,A,D,E,F,o,p,B int32
f=0
g=Fn11465(m,4,l0,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q=l0<<2
if q!=0{goto d
}
e:r=int32(*_u8(a,uint32(l1)))
if r!=0{goto f
}
t=l1
k=f
g:u=t+k
v=int32(*_u8(a,uint32(u)))
if v!=0{goto h
}
i:return g
a:return 0
d:base.MemoryFill(m,g,int32(0),q)
goto e
f:b=r
c=l1
j:if b&255==42{i=b
j=c
goto b
}
if uint32((b-48)&255)<10{i=b
j=c
goto b
}
h=c+1
s=int32(*_u8(a,uint32(h)))
if s!=0{b=s
c=h
goto j
}
i=0
j=h
b:t=j
k=base.B2i32(i&255==42)
goto g
h:w=1
d=v
l=u+w
n=f
e=k-w
k:if uint32((d-48)&255)<=9{goto l
}
if d&255!=42{goto m
}
Fn13870(m,1,8460232,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=n
p=e
c:B=int32(*_u8(a,uint32(l)))
if B!=0{d=B
l=l+1
n=o
e=p
goto k
}
goto i
l:x=d&255
y=e+base.B2i32(n==0)
z=g+y<<2
A= *_i32(a,uint32(z))
D=base.I32_div_u_s(-2147483601-x,int32(10))
if D<A{goto n
}
o: *_i32(a,uint32(z))=x-48+A*10
o=1
p=y
goto c
n:Fn13870(m,1,8960840,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto o
m:o=0
p=e
goto c
}
func Fn7750(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,b,h,i,j,f,k,l,g,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,d int32
e=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+52)=e
*_u8(a,uint32(b)+31)=uint8(e)
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -32
*_i32(a,uint32(c+-44))=c+ -33
*_i32(a,uint32(c+-40))=c+ -12
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -8
*_i32(a,uint32(b)+8)=c+ -16
*_i32(a,uint32(b)+12)=c+ -20
i=Fn11538(m,h,9602910,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
f=l0+16
k=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if k&2!=0{goto e
}
g=1
n=int32(*_u8(a,uint32(b)+31))
if n!=g{goto c
}
o= *_i32(a,uint32(b)+60)
p= *_i32(a,uint32(b)+56)
q= *_i32(a,uint32(b)+48)
r= *_i32(a,uint32(b)+32)
s= *_i32(a,uint32(b)+52)
t=Fn7596(m,f,o,p,q,r,s,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{d=g
goto d
}
v= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(l1))=v
d=6
d: *_i32(a,uint32(l1)+8)=d
b:m.G0=b- -64
return
a:return
c:w= *_i32(a,uint32(b)+60)
x= *_i32(a,uint32(b)+56)
y= *_i32(a,uint32(b)+48)
z= *_i32(a,uint32(b)+32)
A= *_i32(a,uint32(b)+52)
B=Fn7596(m,f,w,x,y,z,A,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto b
}
d=1
goto d
e:l=0
*_u8(a,uint32(b)+31)=uint8(l)
goto c
}
func Fn7778(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,o,A,d,B,e,b,C,i,f,D,p,E,j,k,q int32
var r,s,g,t,h,u,F,c,v,w,x,G,H,l,I,J int32
var K,y,L,N,O,n,P,Q,R,S,T int32
_,_=R,T
z= *_i32(a,uint32(l0)+28)
if z!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[39]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto f
}
l=b
g:if l==0{goto h
}
J= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,J+20,0,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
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
if B==0{return
}
a:return
i:y=c-8
L=int32(*_u8(a,uint32(y)))
if L!=0{goto j
}
T=Fn14042(m,w)
a=m.M
b: *_i32(a,uint32(v))= -1
*_i32(a,uint32(y))=0
return
f:i= *_i32(a,uint32(e))
if b==0{c=i
goto d
}
f= *_i32(a,uint32(i)+16)
if f==b{c=i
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
c=F
d:v=c-32
w= *_i32(a,uint32(v))
if 0<=w{goto i
}
x=0
Fn11514(m,x,1,9049039,x)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
n:H= *(*int32)(unsafe.Add(a,_consts[39]))
l=H
goto g
k:p= *_i32(a,uint32(f)+312)
if p==0{goto o
}
E= *_i32(a,uint32(f)+328)
j=E
k=p-1
p:q= *_i32(a,uint32(j))
r=base.B2i32(q==b)
if q==b{h=r
goto c
}
if k!=0{j=j+4
k=k-1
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
return
j:N= *(*int32)(unsafe.Add(a,_consts[40]))
O= *(*int32)(unsafe.Add(a,_consts[41]))
n=Fn13506(m,c-16,8783558,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if n==0{goto b
}
Q=int32(*_u16(a,uint32(n)+80))
R=Fn11207(m,n,Q<<4&16|67)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
goto b
}
func Fn7845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,n,b,o,i,g,p,d,h,c,j,q,r,s,t,u int32
var v,w,x,k,e,y,z,A,B,C,l int32
var D,E,F,G,H int64
f=0
n=m.G0
b=n-160
m.G0=b
*_i32(a,uint32(b)+156)=l4
*_i32(a,uint32(l5))=f
o= *_i32(a,uint32(l6))
if o==f{goto b
}
l=f
c:m.G0=b+160
return l
b:i=b+16
g=0
base.MemoryFill(m,i,g,int32(136))
Fn13253(m,i,8,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=b+88
h=0
*_u8(a,uint32(d)+20)=uint8(h)
*_i32(a,uint32(d)+16)=h
*_i32(a,uint32(d)+12)=4
*_i32(a,uint32(d)+8)=h
*_i64(a,uint32(d))=0
c=b+116
j=0
*_u8(a,uint32(c)+20)=uint8(j)
*_i32(a,uint32(c)+16)=5913
*_i32(a,uint32(c)+12)=4
*_i32(a,uint32(c)+8)=j
*_i64(a,uint32(c))=0
*_i32(a,uint32(b)+144)=l1
q=Fn11470(m,1,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=q
Fn13516(m,d,b+156)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13516(m,c,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l0,u,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+72)
if w!=0{goto d
}
e=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l5))=e
F= *_i64(a,uint32(c))
*_i64(a,uint32(e))=F
G= *_i64(a,uint32(c)+8)
*_i64(a,uint32(e)+8)=G
H= *_i64(a,uint32(c)+16)
*_i64(a,uint32(e)+16)=H
z= *_i32(a,uint32(c)+24)
*_i32(a,uint32(e)+24)=z
e:Fn13518(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13313(m,b+16)
a=m.M
B=m.ExcPending
if B==0{C= *_i32(a,uint32(b)+12)
l=C
goto c
}
a:return 0
d:Fn13518(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=b+72
D= *_i64(a,uint32(k))
*_i64(a,uint32(l6))=D
E= *_i64(a,uint32(k)+8)
*_i64(a,uint32(l6)+8)=E
*_i32(a,uint32(b)+12)=0
goto e
}
func Fn7850(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,g,d,l,n,o,p,q,b,i,e,r,s,f,t,u int32
var c,v,j,w,x,h int32
k=m.G0
g=k-16
m.G0=g
d=Fn11438(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(d)+16)=15
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
n=Fn14060(m,1,l0,d+20,16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
b= *_i32(a,uint32(l1))
i=b+20
e=Fn37997(m,i)
a=m.M
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
if s!=1{goto b
}
f=Fn11467(m,b,1,e,24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=e
u= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=u& -513
h=f
c: *_i32(a,uint32(l1))=h
e:m.G0=g+16
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(g))=p
Fn7834(m,l2,9537966,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
b:c=Fn11462(m,(e+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=e+1
if j!=0{goto f
}
g:w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{h=c
goto c
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x-1
h=c
goto c
f:base.MemoryCopy(m,c+20,i,j)
goto g
}
func Fn7854(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,g,d,l,n,o,p,q,b,i,e,r,s,f,t,u int32
var c,v,j,w,x,h int32
k=m.G0
g=k-16
m.G0=g
d=Fn11442(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(d)+16)=45
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
n=Fn14060(m,2,l0,d+20,46)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
b= *_i32(a,uint32(l1))
i=b+20
e=Fn37997(m,i)
a=m.M
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
if s!=1{goto b
}
f=Fn11467(m,b,1,e,24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=e
u= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=u& -513
h=f
c: *_i32(a,uint32(l1))=h
e:m.G0=g+16
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(g))=p
Fn7834(m,l2,9537914,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto e
b:c=Fn11462(m,(e+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=e+1
if j!=0{goto f
}
g:w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{h=c
goto c
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x-1
h=c
goto c
f:base.MemoryCopy(m,c+20,i,j)
goto g
}
func Fn8039(m*base.Module,l0 int32)int32{a:=m.M
var l,b,n,o,p,q,c,r,t,u,v,w,x,y,z,h int32
var A,d,B,i,C,D,E,F,G,H,e,I,J,K,f,j int32
var g,s,L,N,O,k int32
_,_,_,_=u,x,G,J
l= *_i32(a,uint32(l0)+24)
if l&16777216==0{goto f
}
c=l0
g:r=c+56
t= *_i32(a,uint32(c)+68)
if 1073741824<=uint32(t){goto h
}
w= *_i32(a,uint32(c)+80)
if w!=0{goto b
}
x=Fn13538(m,r)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:return c+80
i:z=int32(*_u8(a,uint32(b)+8))
if z==7{goto j
}
h= *_i32(a,uint32(b))
A= *_i32(a,uint32(h)+12)
if uint32(A)<1073741824{e=h
goto c
}
d=Fn13494(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d==0{goto k
}
F= *_i32(a,uint32(d)+12)
if uint32(F)<1073741824{e=d
goto c
}
G=Fn13497(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=d
d:j=f+24
g= *_i32(a,uint32(f)+24)
s= *_i32(a,uint32(g))
if uint32(s)<2{k=j
goto e
}
L=int32(*_u8(a,uint32(g)+4))
if L&64==0{goto l
}
m:N=Fn13279(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(j))=N
k=j
e:return k
f:b=l0
n=l
n:if n&33554432==0{goto i
}
o= *_i32(a,uint32(b))
p=o-56
q= *_i32(a,uint32(o-32))
if q&16777216==0{b=p
n=q
goto n
}
c=p
goto g
h:u=Fn13497(m,r)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return 0
j:return b
c:I= *_i32(a,uint32(e)+24)
if I!=0{f=e
goto d
}
J=Fn13538(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=e
goto d
k:i=b+16
C= *_i32(a,uint32(b)+16)
if C!=0{k=i
goto e
}
D=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(i))=D
return i
l: *_i32(a,uint32(g))=s-1
goto m
}
func Fn8121(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,j,u,k,v,l,w,n,b,x,g,h,i,f,y int32
var o,c,d,e,z,p,A,B,C,q,D,E,F,r,G,H int32
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
j= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(j-4128))
if u==0{goto f
}
l=j-4100
w=Fn37997(m,l)
a=m.M
n=0
b=Fn9274(m,l,w,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=b+20
h= *_i32(a,uint32(b)+16)
i=0
if h==i{c=i
goto b
}
f=h
g:y=int32(*_u8(a,uint32(f+(g-1))))
if 46!=y{goto h
}
c=g+f-1
b:if c!=0{goto i
}
E=int32(*_u8(a,uint32(b)+4))
if E&64!=0{goto c
}
F= *_i32(a,uint32(b))
r=F-1
*_i32(a,uint32(b))=r
if r!=0{goto c
}
Fn11415(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=6
H= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(l1))=H
d:return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
f:k=0
Fn13876(m,k,9022530,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
h:o=f-1
if o!=0{f=o
goto g
}
c=i
goto b
i:d=h+(c-g^ -1)
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
A=0
*_u8(a,uint32(d+p))=uint8(A)
B=int32(*_u8(a,uint32(b)+4))
if B&64!=0{goto d
}
C= *_i32(a,uint32(b))
q=C-1
*_i32(a,uint32(b))=q
if q!=0{goto d
}
Fn11415(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
j:base.MemoryCopy(m,p,c+1,d)
goto k
}
func Fn8513(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,z,A,c,B,k,C,D,l,E,n,F,o,p,d int32
var G,q,g,e,r,s,b,t,H,u,v,h,I,J,K,L int32
var N,O,P,Q,R,i int32
var f,S,T,U,V int64
var j,W,w float64
if l1==0{goto e
}
x=int32(*_u8(a,uint32(l1)+8))
if x!=8{goto e
}
y= *_i32(a,uint32(l0-16))
if y&1==0{goto h
}
e:z=Fn13567(m,l0,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return z
h:c=l0-88
B= *_i32(a,uint32(l1))
f=int64(*_u32(a,uint32(B)+8))
k=0
C=int32(*_u8(a,uint32(c)+8))
if C&4!=0{goto i
}
n= *_i32(a,uint32(c)+16)
F= *_i32(a,uint32(c)+12)
o= *_i32(a,uint32(n+(F|base.I32_wrap_i64(f))<<2))
if o== -1{g=k
goto c
}
p=o
j:d=p+n
T= *_i64(a,uint32(d)+16)
if T!=f{goto f
}
G= *_i32(a,uint32(d)+24)
if G!=0{goto f
}
e=d
g:if e==0{goto k
}
if l2==0{goto l
}
r=e
m:s= *_i32(a,uint32(r))
b=s+8
t=int32(*_u8(a,uint32(s)+16))
if t==10{r=b
goto m
}
switch t-3{case 0:goto a
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
t:return 0
b:return 0
c:e=g
goto g
i:S=int64(*_u32(a,uint32(c)+20))
if uint64(f)<uint64(S){goto u
}
v:e=0
goto g
u:D= *_i32(a,uint32(c)+16)
l=D+base.I32_wrap_i64(f)<<4
E=int32(*_u8(a,uint32(l)+8))
if E!=0{g=l
goto c
}
goto v
w:g=k
goto c
f:q= *_i32(a,uint32(d)+12)
if q!= -1{p=q
goto j
}
goto w
k:return 0
l:return 1
d:return i
s:R= *_i32(a,uint32(b))
V= *_i64(a,uint32(R)+8)
i=base.B2i32(V!=0)
goto d
r:L= *_i32(a,uint32(b))
N= *_i32(a,uint32(L)+20)
O= *_i32(a,uint32(N)+72)
if O==3658{goto x
}
P=Fn13669(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
return P
q:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+24)
return base.B2i32(K!=0)
a:return 1
p:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+16)
if 1<uint32(v){goto a
}
h=0
if v==h{i=h
goto d
}
I=int32(*_u8(a,uint32(u)+20))
if I==48{i=h
goto d
}
goto a
o:j= *_f64(a,uint32(b))
if base.F64_ne(j,j)!=0{goto y
}
w=j
z:if base.F64_ne(w,float64(0))!=0{goto a
}
goto t
n:U= *_i64(a,uint32(b))
return base.B2i32(U!=0)
y:Fn13644(m,18)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
W= *_f64(a,uint32(b))
w=W
goto z
x:return 1
}
func Fn8696(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,s,b,h,t,i,u,e,v,w,j,k,x,l,n,o int32
var p,y,f,z,q,A,B,c,d,C,r,D int32
g=0
s=m.G0
b=s-48
m.G0=b
h=1
t= *_i32(a,uint32(l0)+28)
if t!=h{goto e
}
e=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto f
}
j=1
k=Fn11520(m,e,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{f=k
goto c
}
l=e
n=9
o=j
p=4
g:Fn11503(m,n,o,0,p,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+48
return
c:z= *_i32(a,uint32(f)+16)
switch z-4{case 0:goto h
default:case 12:q=2
goto d
}
*_i32(a,uint32(l1)+8)=2
goto b
e:i=1
Fn11502(m,i,i)
a=m.M
u=m.ExcPending
if u==0{l=g
n=h
o=g
p=0
goto g
}
a:return
f:w= *_i32(a,uint32(e))
f=w
goto c
d:A=Fn14060(m,q,f+20,b,40)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto i
}
c=Fn37997(m,b)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
r=d+20
if c!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
D=0
*_u8(a,uint32(c+r))=uint8(D)
goto b
h:q=1
goto d
i: *_i32(a,uint32(l1)+8)=2
goto b
j:base.MemoryCopy(m,r,b,c)
goto k
}
func Fn8970(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,d,e,c,b,y,f,l,g,z,h,A,B,n,C,o int32
var p,q,D,E,r,i,s,j,F,k,G,H,t,I,u,v int32
var w,J int32
_,_=A,G
x=m.G0
d=x-16
m.G0=d
e=l1+20
c= *_i32(a,uint32(l1)+16)
if c!=0{goto b
}
c:i= *_i32(a,uint32(l0))
if i!=0{goto d
}
k=c
e:G=Fn13743(m,l0,k,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t= *_i32(a,uint32(l0))
I= *_i32(a,uint32(t)+16)
u=k
v=t
w=I
f:if c!=0{goto g
}
h:J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+16)=u
i:m.G0=d+16
return
b:b=0
j:y=int32(*_u8(a,uint32(b+e)))
switch y-10{case 0,3:goto k
default:}
r=b+1
if c!=r{b=r
goto j
}
goto c
k:f= *_i32(a,uint32(l0))
if f!=0{goto l
}
h=b
m:A=Fn13743(m,l0,h,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n= *_i32(a,uint32(l0))
C= *_i32(a,uint32(n)+16)
o=h
p=n
q=C
n:if b!=0{goto o
}
p:D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+16)=o
*_i32(a,uint32(d))=l2
Fn10898(m,0,2,9040795,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto i
l:l= *_i32(a,uint32(f)+16)
g=l+b
z= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(z){o=g
p=f
q=l
goto n
}
h=g
goto m
a:return
o:base.MemoryCopy(m,p+q+20,e,b)
goto p
d:s= *_i32(a,uint32(i)+16)
j=s+c
F= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(F){u=j
v=i
w=s
goto f
}
k=j
goto e
g:base.MemoryCopy(m,v+w+20,e,c)
goto h
}
func Fn9241(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,d,h,F,i,G,j,k,H,I,g,J,K,L,N,l int32
var n,o,p,q,r,s,O,c,P,t,u,Q,R,v,w,S int32
var T,U,x,V,W,X,b,e,Y,Z,y,z,A,aa,f,ab int32
var B,C,D int32
_,_=V,Y
E=m.G0
d=E-16
m.G0=d
h=1
F= *_i32(a,uint32(l0)+28)
if F!=h{goto h
}
k=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==9{goto i
}
j:l= *(*int32)(unsafe.Add(a,_consts[10]))
if l!=0{goto k
}
n=9
l:if l!=0{goto m
}
o=14
n:p=o
q=k
r=n
s=1
o:Fn11503(m,r,s,0,p,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:m.G0=d+16
return
d:c= *_i32(a,uint32(g)+20)
Fn11185(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=536870915
u=0
Q=Fn11115(m,c,t,u,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{x=t
goto e
}
v=536870913
w=0
S=Fn11115(m,c,v,w,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{x=v
goto e
}
Fn11188(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
h:i=1
Fn11502(m,i,i)
a=m.M
G=m.ExcPending
if G==0{j=0
p=j
q=0
r=h
s=j
goto o
}
a:return
i:I= *(*int32)(unsafe.Add(a,_consts[40]))
g= *_i32(a,uint32(k))
J= *_i32(a,uint32(g)+16)
if I==J{goto d
}
K= *(*int32)(unsafe.Add(a,_consts[41]))
L= *_i32(a,uint32(g)+16)
if K==L{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto j
k:n=1
goto l
m:o=0
goto n
e:V=Fn11115(m,c,x,d+12,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn11188(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b= *_i32(a,uint32(d)+12)
e=0
Y=base.B2i32(b<e)
if b<e{goto f
}
Z= *(*int32)(unsafe.Add(a,_consts[43]))
if Z<=b{goto f
}
y= *(*int32)(unsafe.Add(a,_consts[44]))
if y==0{goto p
}
z=y+b*20
A= *_i32(a,uint32(z))
if 0<=A{f=A
goto b
}
aa=int32(*_u8(a,uint32(z)+8))
if aa!=1{f=b
goto b
}
*(*int32)(unsafe.Add(a,_consts[42]))=8
C=0
q:if C!=0{goto r
}
D=2
s: *_i32(a,uint32(l1)+8)=D
goto c
g:C=B
goto q
b:ab=Fn37767(m,f)
a=m.M
B=ab
goto g
f:if b<e{B=e
goto g
}
f=b
goto b
p:f=b
goto b
r:D=3
goto s
}
func Fn9251(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var e,a,d,f,p,q,g,h,i,r,j,s,k,t,u,v int32
var l,w,n,x,y,c,o int32
base.MemoryFill(m,l2,int32(0),int32(256))
if l1!=0{goto e
}
f:return
e:e=l0+l1
a=l0
g:d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=a+3
if uint32(e)<=uint32(f){goto b
}
p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if p!=46{goto b
}
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if q!=46{goto b
}
g=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if uint32(g)<uint32(d){goto b
}
h=(g-d)&255+1
if h==0{goto h
}
base.MemoryFill(m,l2+d,int32(1),h)
c=f
a:o=c+1
if uint32(o)<uint32(e){a=o
goto g
}
goto f
b:i=a+1
if uint32(e)<=uint32(i){goto c
}
if d!=46{goto c
}
r=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if r!=46{goto c
}
if uint32(a)<=uint32(l0){goto i
}
if uint32(e)<=uint32(a+2){goto j
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(a-1))))
v=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if uint32(v)<uint32(u){goto k
}
n=0
Fn10898(m,n,2,8960330,n)
b=m.M
x=m.ExcPending
if x!=0{goto d
}
c=a
goto a
h:c=f
goto a
c:y=1
*(*uint8)(unsafe.Add(b,uint32(l2+d)))=uint8(y)
c=a
goto a
i:j=0
Fn10898(m,j,2,9580249,j)
b=m.M
s=m.ExcPending
if s==0{c=a
goto a
}
d:return
j:k=0
Fn10898(m,k,2,9580195,k)
b=m.M
t=m.ExcPending
if t!=0{goto d
}
c=a
goto a
k:l=0
Fn10898(m,l,2,8843679,l)
b=m.M
w=m.ExcPending
if w!=0{goto d
}
c=a
goto a
}
func Fn10209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,c,k,f,x,l,n,y,z,g,h,o,A,B,C int32
var D,i,E,p,d,q,F,G,H,I,J,K,j,e,r,s int32
var L,N,O,P,t,u int32
var v int64
w=m.G0
b=w-32
m.G0=b
c=Fn38022(m,16)
a=m.M
v=0
*_i64(a,uint32(c)+8)=v
*_i64(a,uint32(c))=v
k=0
*_i32(a,uint32(b)+28)=k
f= *(*int32)(unsafe.Add(a,_consts[45]))
if f==k{goto e
}
x=int32(*_u8(a,uint32(f)))
if x!=0{goto f
}
l=0
g:n=l
h:if l0==0{goto b
}
y=int32(*_u8(a,uint32(l0)))
if y==0{goto b
}
z=Fn37997(m,l0)
a=m.M
g=z+1
h=Fn38022(m,g)
a=m.M
if h==0{goto c
}
if g==0{goto c
}
base.MemoryCopy(m,h,l0,g)
c:j=n
e=h
d:if l2&8!=0{goto i
}
r=8451809
j:if l2&1!=0{goto k
}
s=9136329
l:L=Fn9880(m,c,e,r,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto m
}
n:t= *_i32(a,uint32(b)+28)
if t!=0{goto o
}
p:Fn38023(m,e)
a=m.M
u=c
q:m.G0=b+32
return u
e:n=0
goto h
f:l=f
goto g
b:o= *(*int32)(unsafe.Add(a,_consts[46]))
A=int32(*_u8(a,uint32(o)))
if A!=0{goto r
}
s: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
D= *_i32(a,uint32(c)+12)
Fn38023(m,D)
a=m.M
Fn38023(m,c)
a=m.M
u=0
goto q
t:i= *(*int32)(unsafe.Add(a,_consts[45]))
if i==0{goto u
}
E=int32(*_u8(a,uint32(i)))
if E!=0{goto v
}
p=0
w:d=p
x:q= *_i32(a,uint32(b)+28)
F=Fn37997(m,d)
a=m.M
G=int32(*_u8(a,uint32(F+d-1)))
if G==47{goto y
}
*_i32(a,uint32(b)+24)=q
*_i32(a,uint32(b)+20)=47
*_i32(a,uint32(b)+16)=d
J=Fn9949(m,8607028,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=d
e=J
goto d
r:B=Fn9864(m,b+28,o,l1+20)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<B{goto t
}
goto s
a:return 0
u:d=0
goto x
v:p=i
goto w
y: *_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=d
H=Fn9949(m,8606821,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j=d
e=H
goto d
i:r=0
goto j
k:s=9140360
goto l
m:O= *_i32(a,uint32(b)+28)
Fn9928(m,5,j,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto n
o:Fn38023(m,t)
a=m.M
goto p
}
func Fn10255(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,b,o,p,q,r,s,c,d,t,f,u,g,v,e int32
var w,h,i,x,y,z,j,k,A,B,C,D,E int32
l=0
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+35
*_u8(a,uint32(b)+35)=uint8(l)
p= *(*int32)(unsafe.Add(a,_consts[47]))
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
c= *_i32(a,uint32(s))
d=c-10
t=int32(*_u8(a,uint32(d)))
if t==1{goto d
}
g=c-288
v= *_i32(a,uint32(g))
e= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(e)+360)
h=int32(*_u8(a,uint32(c-9)))
if h!=0{goto e
}
i=0
f: *_i32(a,uint32(e)+360)=w&-524289|i
x=int32(*_u8(a,uint32(b)+35))
y= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(b)+40)
j= *_i32(a,uint32(e)+296)
if h!=0{goto g
}
k=100000000
h:if j==0{goto c
}
*_i32(a,uint32(j)+28)=k
c:A=1
*_u8(a,uint32(d))=uint8(A)
B= *_i32(a,uint32(g))
C=Fn10268(m,B,z,y,x)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=0
*_u8(a,uint32(d))=uint8(E)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(C)
b:m.G0=b+48
return
a:return
d:f=0
Fn13876(m,f,8409680,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
e:i=524288
goto f
g:k=0
goto h
goto c
}
func Fn10459(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,d,y,z,g,c,A,B,h int32
var C,i,D,E,F,j,k,l int32
var n,o,e,p,f,q int64
r=m.G0
b=r-32
m.G0=b
*_i64(a,uint32(b)+16)=0
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+16
t=Fn11538(m,s,8784310,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(v))
x= *(*int32)(unsafe.Add(a,_consts[48]))
d=Fn13504(m,w,8399737,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto b
}
n= *_i64(a,uint32(b)+16)
if n<=0{goto c
}
e=n
d:z= *_i32(a,uint32(d))
if z==0{goto e
}
p=4026531840
if uint64(p)<=uint64(e){goto f
}
f=e
g:g=base.I32_wrap_i64(f)
c=Fn11465(m,1,g,24)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
B= *_i32(a,uint32(d))
h=c+20
q=Fn37425(m,B,h,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<q{goto h
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[11]))
j=F
k=6
i: *_i32(a,uint32(l1))=j
l=k
j: *_i32(a,uint32(l1)+8)=l
b:m.G0=b+32
return
a:return
c:o=1024
*_i64(a,uint32(b)+16)=o
e=o
goto d
e:l=2
goto j
f:f=p
goto g
h:i=base.I32_wrap_i64(q)
D=0
*_u8(a,uint32(h+i))=uint8(D)
*_i32(a,uint32(c)+16)=i
j=c
k=262
goto i
}
func Fn10485(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,c,d,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
var y,z,A,B,C,D,E int64
e=m.G0
b=e-96
m.G0=b
*_i64(a,uint32(b)+80)=0
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+80
*_i32(a,uint32(b))=b+88
g=Fn11538(m,f,8784366,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-32))
if c!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:m.G0=b+96
return
a:return
e:y= *_i64(a,uint32(b)+88)
k= *_i32(a,uint32(b)+80)
l=Fn37510(m,d,y,k,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto f
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
q= *_i32(a,uint32(b)+24)
Fn11555(m,l1,8939413,4,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
z= *_i64(a,uint32(b)+32)
Fn11550(m,l1,8428798,5,z)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
A=int64(*_u32(a,uint32(b)+64))
Fn11550(m,l1,9107309,3,A)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
B= *_i64(a,uint32(b)+40)
Fn11550(m,l1,8872313,4,B)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
C= *_i64(a,uint32(b)+56)
Fn11550(m,l1,8929620,5,C)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
D= *_i64(a,uint32(b)+48)
Fn11550(m,l1,8870102,9,D)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
E=int64(*_u16(a,uint32(b)+68))
Fn11550(m,l1,9000763,11,E)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
c:d= *_i32(a,uint32(c))
if d!=0{goto e
}
goto d
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn11136(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,g,h,i,j,w,k,l,x,n,c,y,o,d,z int32
var p,A,q,B,C,D,r,s,t,f,u,v,E int32
if l2!=4097{goto a
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
e= *_i32(a,uint32(b)+48)
g=int32(*_u8(a,uint32(b)+80))
if g!=0{goto c
}
h=0
d:i= *_i32(a,uint32(b+h))
if uint32(e)<uint32(i){goto e
}
*_i32(a,uint32(b)+48)=i
v= *_i32(a,uint32(b)+56)
if v==0{goto a
}
Fn11415(m,v)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b)+56)=0
a:return-1
c:h=76
goto d
e:j=b+48
w= *_i32(a,uint32(b)+16)
if g!=0{goto f
}
n=e
g:c= *_i32(a,uint32(w+n<<2))
y=Fn37997(m,c)
a=m.M
o=Fn37984(m,c,47,y+1)
a=m.M
if o!=0{goto h
}
d=c
i:z= *_i32(a,uint32(b)+52)
if z&1!=0{goto j
}
r=e
k: *_i32(a,uint32(j))=r+1
s=4095
t=Fn37997(m,d)
a=m.M
if uint32(s)<=uint32(t){goto l
}
f=t
m:if f!=0{goto n
}
o:u=0
*_u8(a,uint32(l1)+uint32(_consts[49]))=uint8(u)
*_u8(a,uint32(l1+f))=uint8(u)
return 4097
f:k= *_i32(a,uint32(b)+72)
if k!=0{goto p
}
l=j
q:x= *_i32(a,uint32(l))
n=x
goto g
p:l=k+e<<2
goto q
h:d=o+1
goto i
j:p= *_i32(a,uint32(b)+56)
if p!=0{goto r
}
s:q=d-base.B2i32(1<d-c)-c
*_i32(a,uint32(b)+60)=q
B=Fn11472(m,c,q)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(b)+56)=B
D= *_i32(a,uint32(b)+48)
r=D
goto k
r:Fn11415(m,p)
a=m.M
A=m.ExcPending
if A==0{goto s
}
b:return 0
l:f=s
goto m
n:base.MemoryCopy(m,l1,d,f)
goto o
}
func Fn11160(m*base.Module,l0 int32)int32{a:=m.M
var i,r,b,e,s,j,t,k,u,l,g,v,w,x,y,c int32
var f,z,n,d,A,o,p,B,C,D,E,F,q,G,h int32
_=F
i=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=i
e=b+12
if e!=0{goto e
}
f:if l0==0{goto c
}
s=int32(*_u8(a,uint32(l0)))
if s==0{goto c
}
j=Fn11024(m,l0,8693501,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if j!= -1{c=j
goto b
}
k=0
Fn10898(m,k,8,8400457,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:l= -1
g=Fn11022(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g==0{c=l
goto b
}
w=int32(*_u8(a,uint32(g)))
if w==0{c=l
goto b
}
x=Fn11024(m,g,8693501,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
b:if c== -1{h=i
goto d
}
f=Fn11447(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=0
base.MemoryFill(m,f,n,int32(168))
*_i64(a,uint32(f)+8)=34359738400
*_i32(a,uint32(f)+4)=c
d=Fn11205(m,27830688,f,n,9140525)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d!=0{goto g
}
F=Fn14042(m,c)
a=m.M
q=0
Fn10898(m,q,2,8782681,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
d:m.G0=b+16
return h
e: *_i32(a,uint32(e))=0
goto f
a:return 0
g: *_i32(a,uint32(d)+56)=27830676
o= *_i32(a,uint32(d)+4)
p= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(p)+16)
C=Fn11472(m,p+20,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+112)=C
*_i32(a,uint32(o)+12)=8
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(o)+16)=E
h=d
goto d
}
func Fn11190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var n,c,o,b,p,q,r,g,h,e,f,i,s,t,j,k int32
var l,d,u,v,w int32
_=q
n=m.G0
c=n-16
m.G0=c
o= *(*int32)(unsafe.Add(a,_consts[50]))
if o==0{goto b
}
Fn11191(m,l5,l0,l6,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:m.G0=c+16
return
b:b= *(*int32)(unsafe.Add(a,_consts[51]))
if 1000<=uint32(b){goto d
}
if uint32(b)<=7{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[53]))
h=b-8
e= *(*int32)(unsafe.Add(a,_consts[54]))
if uint32(e)<=uint32(h){goto f
}
j=b
k=g
g:l=j
d=k+h*12
h: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*(*int32)(unsafe.Add(a,_consts[50]))=d
*(*int32)(unsafe.Add(a,_consts[51]))=l+1
i:Fn11191(m,l5,l0,l6,l2,l3,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11186(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
d: *_i32(a,uint32(c))=b
Fn10898(m,0,2,8739785,c)
a=m.M
p=m.ExcPending
if p==0{q=28009976
r= *(*int32)(unsafe.Add(a,_consts[52]))
*(*int32)(unsafe.Add(a,_consts[52]))=r+1
goto i
}
a:return
e:l=b
d=b*12+28009988
goto h
f:if e!=0{goto j
}
f=8
k:i=Fn11463(m,g,f*12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=f
*(*int32)(unsafe.Add(a,_consts[53]))=i
t= *(*int32)(unsafe.Add(a,_consts[51]))
j=t
k=i
goto g
j:f=e<<1
goto k
}
func Fn11260(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,Q,R,S,T,c,p,U,z,q,A,f,g,B,V int32
var W,C,r,D,s,h,X,Y,i,E,j,d,t,Z,F,u int32
var G,k,l,H,aa,ab,I,v,J,w,n,ac,ad,K,L,ae int32
var af,ag,ah,ai,aj,ak,al,N,am,o int32
var O,an,ao,x,ap,P,aq,ar,y,as int64
_,_,_,_=T,ag,an,aq
e=m.G0
b=e+ -64
m.G0=b
Q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=e+ -4
R=Fn11538(m,Q,9223099,e+-16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!= -1{goto j
}
k:m.G0=b- -64
return
a:return
j:T=28087856
c= *_i32(a,uint32(b)+60)
O= *_i64(a,uint32(c)+8)
if O==0{goto l
}
x=O
m:p= *(*int32)(unsafe.Add(a,_consts[55]))
U= *(*int32)(unsafe.Add(a,_consts[56]))
z= *_i32(a,uint32(p+(U|base.I32_wrap_i64(x))<<2))
if z== -1{goto n
}
q=z+p
A= *_i32(a,uint32(q)+24)
if A==c{s=q
goto e
}
f=q
g=A
o:ap= *_i64(a,uint32(f)+16)
if ap!=x{goto b
}
if g==0{goto b
}
B= *_i32(a,uint32(g)+16)
V= *_i32(a,uint32(c)+16)
if B!=V{goto b
}
W=Fn37983(m,g+20,c+20,B)
a=m.M
if W==0{s=f
goto e
}
b:C= *_i32(a,uint32(f)+12)
if C== -1{goto p
}
r=C+p
D= *_i32(a,uint32(r)+24)
if D!=c{f=r
g=D
goto o
}
s=r
e:h=s
f:if h==0{goto q
}
i= *_i32(a,uint32(h))
E= *(*int32)(unsafe.Add(a,_consts[57]))
if E!=0{goto r
}
j=28087856
s:if j!=28087856{goto t
}
u:ad= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+16)=ad+20
K=0
L=8
Fn11192(m,i,K,L,L,K,47,8912339,e+-48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
o=3
c: *_i32(a,uint32(l1)+8)=o
goto k
l:an=Fn13772(m,c)
a=m.M
ao= *_i64(a,uint32(c)+8)
x=ao
goto m
n:h=0
goto f
p:h=0
goto f
q:X= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=X+20
Fn11189(m,8994677,0,8,42,8912299,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
o=2
goto c
g:af= *_i32(a,uint32(b)+60)
ag=Fn11235(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+60)
aj=Fn11234(m,ai,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!= -1{o=3
goto c
}
al= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+32)=al+20
N=2
Fn11192(m,i,0,8,N,1,47,8661981,e+-32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
o=N
goto c
r:j=E
goto s
t:d= *_i32(a,uint32(b)+60)
P= *_i64(a,uint32(d)+8)
if P==0{goto v
}
y=P
w:t= *_i32(a,uint32(j)+16)
Z= *_i32(a,uint32(j)+12)
F= *_i32(a,uint32(t+(Z|base.I32_wrap_i64(y))<<2))
if F== -1{goto x
}
u=F+t
G= *_i32(a,uint32(u)+24)
if G==d{w=u
goto h
}
k=u
l=G
y:as= *_i64(a,uint32(k)+16)
if as!=y{goto d
}
if l==0{goto d
}
H= *_i32(a,uint32(l)+16)
aa= *_i32(a,uint32(d)+16)
if H!=aa{goto d
}
ab=Fn37983(m,l+20,d+20,H)
a=m.M
if ab==0{w=k
goto h
}
d:I= *_i32(a,uint32(k)+12)
if I== -1{goto z
}
v=I+t
J= *_i32(a,uint32(v)+24)
if J!=d{k=v
l=J
goto y
}
w=v
h:n=w
i:if n==0{goto g
}
ac= *_i32(a,uint32(n))
if ac!=i{goto g
}
goto u
v:aq=Fn13772(m,d)
a=m.M
ar= *_i64(a,uint32(d)+8)
y=ar
goto w
x:n=0
goto i
z:n=0
goto i
}
func Fn11303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,c,d,l,n,e,o,p,f,q,r,g,s,t,h int32
var u,v,i,w,x,j int32
if l2<l3{goto b
}
a:return 0
b:k= *_i32(a,uint32(l0)+36)
b=k+l2*36
c=l3-l2
c:d= *_i32(a,uint32(b+12))
if d<0{goto d
}
l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l+d<<5))
if n==l1{return 1
}
d:e= *_i32(a,uint32(b+16))
if e<0{goto e
}
o= *_i32(a,uint32(l0)+40)
p= *_i32(a,uint32(o+e<<5))
if p==l1{return 1
}
e:f= *_i32(a,uint32(b+20))
if f<0{goto f
}
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(q+f<<5))
if r==l1{return 1
}
f:g= *_i32(a,uint32(b))
if g<0{goto g
}
s= *_i32(a,uint32(l0)+40)
t= *_i32(a,uint32(s+g<<5))
if t==l1{return 1
}
g:h= *_i32(a,uint32(b+4))
if h<0{goto h
}
u= *_i32(a,uint32(l0)+40)
v= *_i32(a,uint32(u+h<<5))
if v==l1{return 1
}
h:i= *_i32(a,uint32(b+8))
if i<0{goto i
}
w= *_i32(a,uint32(l0)+40)
x= *_i32(a,uint32(w+i<<5))
if x==l1{return 1
}
i:j=c-1
if j!=0{b=b+36
c=j
goto c
}
goto a
goto a
}
func Fn11330(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,u,R,v,f,w,b,S,T,c,x,y,U,j,V,z int32
var k,A,g,h,B,W,X,C,l,D,n,o,E,Y,Z,F int32
var aa,G,ab,H,I,i,ac,J,p,q,d,K,ad,L,N,ae int32
var af,ag,ah,ai,aj,ak,al,r,am,O,an,P int32
var ao,e,Q,ap,aq,s,ar,as,at,au,av int64
_=ap
t=0
u= *_i32(a,uint32(l1)+20)
if u!=0{goto j
}
k:return
j:R= *_i32(a,uint32(l1)+16)
v=t
f=t
w=u
b=R
l:S=int32(*_u8(a,uint32(l1)+8))
if S&4!=0{goto m
}
T= *_i32(a,uint32(b)+24)
ao= *_i64(a,uint32(b)+16)
c=T
x=f
e=ao
y=b+32
n:U=int32(*_u8(a,uint32(b)+8))
if U==0{goto a
}
if c!=0{goto o
}
E=0
Y=int32(*_u8(a,uint32(l2)+8))
if Y&4!=0{goto p
}
G= *_i32(a,uint32(l2)+16)
ab= *_i32(a,uint32(l2)+12)
H= *_i32(a,uint32(G+(ab|base.I32_wrap_i64(e))<<2))
if H== -1{p=E
goto d
}
I=H
q:i=I+G
at= *_i64(a,uint32(i)+16)
if at!=e{goto f
}
ac= *_i32(a,uint32(i)+24)
if ac!=0{goto f
}
q=i
g:d=q
r:if d==0{goto a
}
K=int32(*_u8(a,uint32(b)+8))
ad=int32(*_u8(a,uint32(d)+8))
if K!=ad{goto a
}
switch K-5{case 0:goto s
default:case 2:goto t
}
ag=Fn13691(m,b,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag!=0{goto c
}
a:P=w-1
if P!=0{v=c
f=x
w=P
b=y
goto l
}
goto k
m:c=v
x=f+1
e=base.I64_extend_i32_u(f)
y=b+16
goto n
o:Q= *_i64(a,uint32(c)+8)
if Q==0{goto u
}
s=Q
v:j= *_i32(a,uint32(l2)+16)
V= *_i32(a,uint32(l2)+12)
z= *_i32(a,uint32(j+(V|base.I32_wrap_i64(s))<<2))
if z== -1{goto w
}
k=z+j
A= *_i32(a,uint32(k)+24)
if A==c{n=k
goto h
}
g=k
h=A
x:ar= *_i64(a,uint32(g)+16)
if ar!=s{goto e
}
if h==0{goto e
}
B= *_i32(a,uint32(h)+16)
W= *_i32(a,uint32(c)+16)
if B!=W{goto e
}
X=Fn37983(m,h+20,c+20,B)
a=m.M
if X==0{n=g
goto h
}
e:C= *_i32(a,uint32(g)+12)
if C== -1{goto y
}
l=C+j
D= *_i32(a,uint32(l)+24)
if D!=c{g=l
h=D
goto x
}
n=l
h:o=n
i:d=o
goto r
u:ap=Fn13772(m,c)
a=m.M
aq= *_i64(a,uint32(c)+8)
s=aq
goto v
w:o=0
goto i
y:o=0
goto i
d:q=p
goto g
p:as=int64(*_u32(a,uint32(l2)+20))
if uint64(e)<uint64(as){goto z
}
A:q=0
goto g
z:Z= *_i32(a,uint32(l2)+16)
F=Z+base.I32_wrap_i64(e)<<4
aa=int32(*_u8(a,uint32(F)+8))
if aa!=0{p=F
goto d
}
goto A
B:p=E
goto d
f:J= *_i32(a,uint32(i)+12)
if J!= -1{I=J
goto q
}
goto B
c:if c!=0{goto C
}
ak=Fn13300(m,l0,e,b)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
r=ak
D:am=int32(*_u8(a,uint32(r)+9))
if am==0{goto a
}
O= *_i32(a,uint32(r))
an= *_i32(a,uint32(O))
*_i32(a,uint32(O))=an+1
goto a
s:au= *_i64(a,uint32(b))
av= *_i64(a,uint32(d))
if au!=av{goto a
}
goto c
t:L= *_i32(a,uint32(b))
N= *_i32(a,uint32(d))
if L==N{goto c
}
ae=Fn13342(m,L,N,8626,1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{goto c
}
goto a
b:return
C:ai=Fn13285(m,l0,c,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
r=ai
goto D
}
func Fn11364(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,b,l,n,c,h,o,e,p,f,q,r,s,g int32
var i,t,j,u,v,w,x,y,z,A,B int64
d=0
k=m.G0
b=k-32
m.G0=b
l=Fn11363(m,l0,l1,l2,1,b+8)
a=m.M
if l==d{g=d
goto d
}
n= *_i32(a,uint32(l1)+44)
c=n+l2*40
h=int32(*_u8(a,uint32(c)+4))
if h&1==0{goto e
}
e=int32(*_u8(a,uint32(b)+24))
if e!=0{goto b
}
p=int32(*_u8(a,uint32(c)+24))
if p!=0{goto b
}
i= *_i64(a,uint32(c)+8)
t= *_i64(a,uint32(b)+8)
if t<=i{goto b
}
*_i64(a,uint32(b)+8)=i
b:f=int32(*_u8(a,uint32(b)+25))
if f!=0{goto c
}
q=int32(*_u8(a,uint32(c)+25))
if q!=0{goto c
}
j= *_i64(a,uint32(c)+16)
u= *_i64(a,uint32(b)+16)
if j<=u{goto c
}
*_i64(a,uint32(b)+16)=j
c:if e!=0{goto f
}
g:if f!=0{goto h
}
i:v= *_i64(a,uint32(c)+8)
w= *_i64(a,uint32(b)+8)
if v!=w{goto a
}
x= *_i64(a,uint32(c)+16)
y= *_i64(a,uint32(b)+16)
if x!=y{goto a
}
r=int32(*_u8(a,uint32(c)+24))
if r!=e{goto a
}
s=int32(*_u8(a,uint32(c)+25))
if s==f{g=d
goto d
}
a:z= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=z
A= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=A
B= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=B
g=1
d:m.G0=b+32
return g
e:o=h|1
*_u8(a,uint32(c)+4)=uint8(o)
goto a
f: *_i64(a,uint32(b)+8)=int64(-9223372036854775807-1)
goto g
h: *_i64(a,uint32(b)+16)=9223372036854775807
goto i
}
func Fn12196(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,o,p,q,b,r,s,f,t,g,u,v,h,i int32
var w,x,y,j,k,z,l,n,A,B int32
_,_=u,x
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
d=int32(*_u8(a,uint32(c)+8))
e= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(e)+8))
if d!=o{b=0
goto a
}
if uint32(d)<4{b=1
goto a
}
p=Fn13691(m,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
b=p
a:r= *(*int32)(unsafe.Add(a,_consts[10]))
if r!=0{goto d
}
f=int32(*_u8(a,uint32(l1)+27))
if f!=18{goto e
}
if b!=0{goto f
}
u=27830836
v= *(*int32)(unsafe.Add(a,_consts[58]))
h=v-1
*(*int32)(unsafe.Add(a,_consts[58]))=h
i= *_i32(a,uint32(l1)+36)
if h==0{goto g
}
h:w=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if w!=1{l=i
goto b
}
n=i
i:A=Fn12112(m,l0,n)
a=m.M
B=m.ExcPending
if B==0{return A
}
c:return 0
d:s= *_i32(a,uint32(l0))
return s
b:return l
j:if b==0{goto k
}
x=27830836
y= *(*int32)(unsafe.Add(a,_consts[58]))
j=y-1
*(*int32)(unsafe.Add(a,_consts[58]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto l
}
m:z=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if z==1{n=k
goto i
}
l=k
goto b
e:if f==34{goto j
}
t= *_i32(a,uint32(l1)+12)
if b!=0{goto n
}
g=2
o: *_i32(a,uint32(l0+t)+8)=g
return l1+28
n:g=3
goto o
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12202(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,o,p,q,b,r,s,f,t,g,u,v,h,i int32
var w,x,y,j,k,z,l,n,A,B int32
_,_=u,x
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
d=int32(*_u8(a,uint32(c)+8))
e= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(e)+8))
if d!=o{b=1
goto a
}
if uint32(d)<4{b=0
goto a
}
p=Fn13691(m,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
b=p^1
a:r= *(*int32)(unsafe.Add(a,_consts[10]))
if r!=0{goto d
}
f=int32(*_u8(a,uint32(l1)+27))
if f!=18{goto e
}
if b!=0{goto f
}
u=27830836
v= *(*int32)(unsafe.Add(a,_consts[58]))
h=v-1
*(*int32)(unsafe.Add(a,_consts[58]))=h
i= *_i32(a,uint32(l1)+36)
if h==0{goto g
}
h:w=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if w!=1{l=i
goto b
}
n=i
i:A=Fn12112(m,l0,n)
a=m.M
B=m.ExcPending
if B==0{return A
}
c:return 0
d:s= *_i32(a,uint32(l0))
return s
b:return l
j:if b==0{goto k
}
x=27830836
y= *(*int32)(unsafe.Add(a,_consts[58]))
j=y-1
*(*int32)(unsafe.Add(a,_consts[58]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto l
}
m:z=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if z==1{n=k
goto i
}
l=k
goto b
e:if f==34{goto j
}
t= *_i32(a,uint32(l1)+12)
if b!=0{goto n
}
g=2
o: *_i32(a,uint32(l0+t)+8)=g
return l1+28
n:g=3
goto o
f:return l1+56
g: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12270(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,c,p,q,g,r,s,t,u,j,v,d,h,w,k int32
var e,x,y,l,z,A,B,f,i,C,n,D,E int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+8)
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+9))
if p==0{f=c
goto b
}
q=int32(*_u8(a,uint32(c)+8))
if q==10{goto d
}
d=c
e:h= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=k
*_i32(a,uint32(d)+4)=w
e= *_i32(a,uint32(d))
*_i32(a,uint32(d))=h
if k&65280!=0{goto f
}
g:y= *_i32(a,uint32(e))
l=y-1
*_i32(a,uint32(e))=l
if l==0{goto h
}
A= *_i32(a,uint32(e)+4)
if A&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
a:E= *_i32(a,uint32(l0))
return E+28
b:i= *_i32(a,uint32(b))
C= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+8)=n
*_i32(a,uint32(f)+4)=C
*_i32(a,uint32(f))=i
if n&65280==0{goto a
}
D= *_i32(a,uint32(i))
*_i32(a,uint32(i))=D+1
goto a
d:g= *_i32(a,uint32(c))
r= *_i32(a,uint32(g)+24)
if r!=0{goto i
}
j=g+8
v=int32(*_u8(a,uint32(g)+17))
if v==0{f=j
goto b
}
d=j
goto e
i:s= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(s)+4)
Fn12093(m,c,b,1,int32(uint32(t)>>31))
a=m.M
u=m.ExcPending
if u==0{goto a
}
c:return 0
f:x= *_i32(a,uint32(h))
*_i32(a,uint32(h))=x+1
goto g
h:Fn13802(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto a
goto a
}
func Fn12467(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,b,E,F,n,o,p,q,G,c,h,H,r,i,s,e int32
var f,t,I,J,u,j,v,k,g,w,l,K,x,y,L,z int32
var N,O,P,A,B,Q,R,S,T,d,U,V,W int32
var X,C,Y int64
_=E
D=m.G0
b=D-16
m.G0=b
E=28089332
X=int64(*(*int32)(unsafe.Add(a,_consts[60])))
F= *_i32(a,uint32(l1)+12)
n=l0+F
*_i32(a,uint32(n)+8)=4
*_i64(a,uint32(n))=X
o= *(*int32)(unsafe.Add(a,_consts[60]))
if o&-4438==0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=o&4437
p= *(*int32)(unsafe.Add(a,_consts[61]))
if p==0{goto f
}
l=p
g:K=int32(*_u8(a,uint32(l)+38))
if K!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[62]))
if x==0{goto h
}
A=l
B=x
i:Q= *(*int32)(unsafe.Add(a,_consts[63]))
R= *_i32(a,uint32(Q)+80)
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=A
S=Fn13284(m,B,R,b)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
if S==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[61]))
U=1
*_u8(a,uint32(d)+38)=uint8(U)
V= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+24)=V
W=int32(*_u8(a,uint32(d)+36))
*_u8(a,uint32(d)+37)=uint8(W)
a:m.G0=b+16
return l1+28
f:q= *(*int32)(unsafe.Add(a,_consts[64]))
G= *(*int32)(unsafe.Add(a,_consts[63]))
c= *_i32(a,uint32(G)+80)
h= *_i32(a,uint32(q)+16)
H= *_i32(a,uint32(q)+12)
C= *_i64(a,uint32(c)+8)
r= *_i32(a,uint32(h+(H|base.I32_wrap_i64(C))<<2))
if r== -1{goto j
}
i=r+h
s= *_i32(a,uint32(i)+24)
if s==c{k=i
goto d
}
e=i
f=s
k:Y= *_i64(a,uint32(e)+16)
if Y!=C{goto b
}
if f==0{goto b
}
t= *_i32(a,uint32(f)+16)
I= *_i32(a,uint32(c)+16)
if t!=I{goto b
}
J=Fn37983(m,f+20,c+20,t)
a=m.M
if J==0{k=e
goto d
}
b:u= *_i32(a,uint32(e)+12)
if u== -1{goto l
}
j=u+h
v= *_i32(a,uint32(j)+24)
if v!=c{e=j
f=v
goto k
}
k=j
d:g=k
e:if g==0{goto a
}
w= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[61]))=w
l=w
goto g
j:g=0
goto e
l:g=0
goto e
h:y=Fn11440(m)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
*(*int32)(unsafe.Add(a,_consts[62]))=y
z=0
Fn13253(m,y,8,z,z)
a=m.M
N=m.ExcPending
if N==0{O= *(*int32)(unsafe.Add(a,_consts[62]))
P= *(*int32)(unsafe.Add(a,_consts[61]))
A=P
B=O
goto i
}
c:return 0
}
func Fn12558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,t,c,g,h,u,v,i,d,w,x,e,y int32
var b,j,k,z,A,B,C,D,l,E,F,f,G,n,H,o int32
var I,J,K,L int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+4)
c=l0+t
g=int32(*_u8(a,uint32(c)+8))
if g==8{i=c
goto c
}
if g!=10{goto a
}
h= *_i32(a,uint32(c))
u=int32(*_u8(a,uint32(h)+16))
switch u{case 0:goto f
default:case 8:i=h+8
goto c
}
a:F= *_i32(a,uint32(l1)+8)
f=l0+F
G=int32(*_u8(a,uint32(f)+9))
if G==0{goto d
}
n= *_i32(a,uint32(f))
H= *_i32(a,uint32(n))
o=H-1
*_i32(a,uint32(n))=o
if o!=0{goto d
}
I= *_i32(a,uint32(f))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d:K= *_i32(a,uint32(l0))
L=m.G0
m.G0=L+32
return K+28
e:base.Wasm_trap_unreachable()
for{}
c:d=l0+s
w=int32(*_u8(a,uint32(d)+8))
if w==6{goto g
}
e=Fn13649(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if e==0{goto a
}
b=e
j=e
h:k= *_i32(a,uint32(i))
z= *_i32(a,uint32(k)+20)
A= *_i32(a,uint32(z)+44)
m.T0[A].(func(*base.Module,int32,int32,int32))(m,k,j,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if b==0{goto a
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto a
}
D= *_i32(a,uint32(b))
l=D-1
*_i32(a,uint32(b))=l
if l!=0{goto a
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
f:Fn12084(m,l0)
a=m.M
v=m.ExcPending
if v==0{goto a
}
b:return 0
g:x= *_i32(a,uint32(d))
b=0
j=x
goto h
}
func Fn12797(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,h,q,r,s,t,c,u,v,f,w,i,x,j,y int32
var z,A,B,d,e,C,k,l,D,n,E,F,G,H,I,o int32
var J,g int32
var K int64
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(l0))=l1
h=l0+4
q= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(q))
s= *_i32(a,uint32(l0)+40)
t= *_i32(a,uint32(l1)+12)
c=Fn12109(m,h,r,b+12,s+t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto e
}
B= *_i32(a,uint32(h))
d= *_i32(a,uint32(B)+12)
e= *_i32(a,uint32(b)+12)
if uint32(e)<=12{goto f
}
k=e-1
l= *_i32(a,uint32(d)+20)
if uint32(l)<=uint32(k){goto g
}
n=k
h:E= *_i32(a,uint32(d)+28)
F=int32(*_u8(a,uint32(E+n*20)+11))
if F&2==0{goto b
}
i:G=Fn12794(m,l0,l1,e,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=G
c:m.G0=b+16
return g
a:return 0
e:v= *_i32(a,uint32(l1)+4)
f=l0+v
w=int32(*_u8(a,uint32(f)+9))
if w==0{goto d
}
i= *_i32(a,uint32(f))
x= *_i32(a,uint32(i))
j=x-1
*_i32(a,uint32(i))=j
if j!=0{goto d
}
y= *_i32(a,uint32(f))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d:A= *_i32(a,uint32(l0))
g=A
goto c
b:I= *_i32(a,uint32(l1)+4)
o=l0+I
K= *_i64(a,uint32(o))
J= *_i32(a,uint32(o)+8)
*_i32(a,uint32(c)+8)=J
*_i64(a,uint32(c))=K
g=l1+28
goto c
f:C= *_i32(a,uint32(d))
if int32(uint32(C)>>(uint(e<<1)%32))&64!=0{goto i
}
goto b
g:D=int32(*_u8(a,uint32(d)+5))
if D&64==0{goto b
}
n=l
goto h
}
func Fn12861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,g,q,b,h,i,r,j,d,k,s,t,e,u int32
var v,c,w,x,y,z,A,f,B,C,l,D,E,F,G int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+4)
b=l0+q
h=int32(*_u8(a,uint32(b)+8))
if h!=8{goto e
}
j=b
f:d= *_i32(a,uint32(j))
k= *_i32(a,uint32(g))
s= *_i32(a,uint32(l0)+40)
t= *_i32(a,uint32(l1)+16)
e=s+t
u= *_i32(a,uint32(d)+20)
v= *_i32(a,uint32(u)+36)
c=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,k,2,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto g
}
x=int32(*_u8(a,uint32(c)+8))
if x!=15{goto h
}
y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+y)+8)=1
b:F= *_i32(a,uint32(l0))
G=m.G0
m.G0=G+32
return F+28
d:base.Wasm_trap_unreachable()
for{}
g:Fn12855(m,d,k,e,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:f= *_i32(a,uint32(e)+8)
if f==0{goto i
}
C= *_i32(a,uint32(f)+28)
if C&33554431!=0{goto j
}
l=0
k:Fn12421(m,c,l,l1,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
c:Fn12307(m,b,g,l1,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
l:Fn12084(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
e:switch h{case 0:goto l
default:goto c
case 10:}
i= *_i32(a,uint32(b))
r=int32(*_u8(a,uint32(i)+16))
if r!=8{goto c
}
j=i+8
goto f
a:return 0
i:Fn12421(m,c,0,l1,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
j:l=f
goto k
}
func Fn12932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,p,q,r,s,g,h,i,t,u,d,j,v,c,e int32
var w,f,x,y,k,z,A,l int32
var n,B int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
o=int32(*_u8(a,uint32(b)+204))
if o&2!=0{goto c
}
Fn13803(m,b+56)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn13803(m,b+72)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+64)=1
g= *_i32(a,uint32(l1)+8)
h=l0+g
i=int32(*_u8(a,uint32(h)+8))
if i==0{goto d
}
d=h
j=i
e:if j&255==10{goto f
}
c=d
g:e= *_i32(a,uint32(c))
w= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=f
*_i32(a,uint32(b)+76)=w
*_i32(a,uint32(b)+72)=e
if f&65280!=0{goto h
}
k=f
i:if k&255!=4{goto b
}
n= *_i64(a,uint32(b)+72)
B= *_i64(a,uint32(b)+112)
if n<=B{goto b
}
*_i64(a,uint32(b)+112)=n
b:z=int32(*_u8(a,uint32(l1)+27))
if z!=0{goto j
}
*_i32(a,uint32(b)+104)=0
k: *_i32(a,uint32(l0))=l1
return 1
c:p=Fn12917(m,l0,l1)
a=m.M
q=m.ExcPending
if q==0{return p
}
a:return 0
d:Fn12090(m,g,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
d=28089048
j=u
goto e
f:v= *_i32(a,uint32(d))
c=v+8
goto g
h:x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
y=int32(*_u8(a,uint32(b)+80))
k=y
goto i
j:A= *_i32(a,uint32(l1)+12)
l=l0+A
*_i32(a,uint32(b)+104)=l
*_i32(a,uint32(l)+8)=1
goto k
}
func Fn13004(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,n,o,p,q,r,b,s,t,f,u,g,v,w,h int32
var i,x,y,z,j,k,A,l,B,C,d int32
_,_=v,y
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
n=int32(*_u8(a,uint32(c)+8))
if n==7{goto d
}
Fn13006(m,c,e,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=0
e:s= *(*int32)(unsafe.Add(a,_consts[10]))
if s!=0{goto f
}
f=int32(*_u8(a,uint32(l1)+27))
if f!=18{goto g
}
if b!=0{goto h
}
v=27830836
w= *(*int32)(unsafe.Add(a,_consts[58]))
h=w-1
*(*int32)(unsafe.Add(a,_consts[58]))=h
i= *_i32(a,uint32(l1)+36)
if h==0{goto i
}
j:x=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if x==1{l=i
goto b
}
d=i
c:return d
d:o= *_i32(a,uint32(c))
p=Fn13005(m,o,e,l0)
a=m.M
q=m.ExcPending
if q==0{b=p
goto e
}
a:return 0
f:t= *_i32(a,uint32(l0))
return t
b:B=Fn12112(m,l0,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=B
goto c
k:if b==0{goto l
}
y=27830836
z= *(*int32)(unsafe.Add(a,_consts[58]))
j=z-1
*(*int32)(unsafe.Add(a,_consts[58]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto m
}
n:A=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if A!=1{d=k
goto c
}
l=k
goto b
g:if f==34{goto k
}
u= *_i32(a,uint32(l1)+12)
if b!=0{goto o
}
g=2
p: *_i32(a,uint32(l0+u)+8)=g
return l1+28
o:g=3
goto p
h:return l1+56
i: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn13016(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,b,d,N,c,i,O,t,j,u,e,f,v,P,Q int32
var w,k,x,l,n,R,S,T,U,y,V,W,z,X,A,Y int32
var B,C,g,Z,D,o,p,q,aa,ab,E,ac,F,ad,ae,af int32
var G,ag,H,ah,I,ai,aj,r int32
var J,ak,al,s,am,h,an,ao int64
_,_,_=aa,ae,ak
K= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(L))
d=l0+K
c:N=int32(*_u8(a,uint32(d)+8))
switch N{case 0:goto k
default:case 4:goto l
case 6:goto m
case 10:goto n
}
o:ae=27830836
af= *(*int32)(unsafe.Add(a,_consts[58]))
G=af-1
*(*int32)(unsafe.Add(a,_consts[58]))=G
ag= *_i32(a,uint32(l1)+16)
if G==0{goto p
}
q:H=l1+ag
ah=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if ah!=1{r=H
goto d
}
I=H
r:ai=Fn12112(m,l0,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
r=ai
d:return r
f:if q==0{goto o
}
aa=27830836
ab= *(*int32)(unsafe.Add(a,_consts[58]))
E=ab-1
*(*int32)(unsafe.Add(a,_consts[58]))=E
ac= *_i32(a,uint32(q))
if E==0{goto s
}
t:F=l1+ac
ad=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if ad==1{I=F
goto r
}
r=F
goto d
l:h= *_i64(a,uint32(d))
y=0
V=int32(*_u8(a,uint32(b)+8))
if V&4!=0{goto u
}
A= *_i32(a,uint32(b)+16)
Y= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(A+(Y|base.I32_wrap_i64(h))<<2))
if B== -1{o=y
goto a
}
C=B
v:g=C+A
ao= *_i64(a,uint32(g)+16)
if ao!=h{goto g
}
Z= *_i32(a,uint32(g)+24)
if Z!=0{goto g
}
p=g
h:q=p
goto f
w:U= *_i32(a,uint32(l0))
return U
k: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
T= *(*int32)(unsafe.Add(a,_consts[10]))
if T==0{d=28089048
goto c
}
goto w
n:R= *_i32(a,uint32(d))
d=R+8
goto c
m:c= *_i32(a,uint32(d))
J= *_i64(a,uint32(c)+8)
if J==0{goto x
}
s=J
y:i= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(i+(O|base.I32_wrap_i64(s))<<2))
if t== -1{goto z
}
j=t+i
u= *_i32(a,uint32(j)+24)
if u==c{l=j
goto i
}
e=j
f=u
A:am= *_i64(a,uint32(e)+16)
if am!=s{goto b
}
if f==0{goto b
}
v= *_i32(a,uint32(f)+16)
P= *_i32(a,uint32(c)+16)
if v!=P{goto b
}
Q=Fn37983(m,f+20,c+20,v)
a=m.M
if Q==0{l=e
goto i
}
b:w= *_i32(a,uint32(e)+12)
if w== -1{goto B
}
k=w+i
x= *_i32(a,uint32(k)+24)
if x!=c{e=k
f=x
goto A
}
l=k
i:n=l
j:q=n
goto f
x:ak=Fn13772(m,c)
a=m.M
al= *_i64(a,uint32(c)+8)
s=al
goto y
z:n=0
goto j
B:n=0
goto j
e:return 0
a:p=o
goto h
u:an=int64(*_u32(a,uint32(b)+20))
if uint64(h)<uint64(an){goto C
}
D:p=0
goto h
C:W= *_i32(a,uint32(b)+16)
z=W+base.I32_wrap_i64(h)<<4
X=int32(*_u8(a,uint32(z)+8))
if X!=0{o=z
goto a
}
goto D
E:o=y
goto a
g:D= *_i32(a,uint32(g)+12)
if D!= -1{C=D
goto v
}
goto E
s: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto t
p: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn13017(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,e,f,p,q,r,b,s,t,g,u,h,v,w,i int32
var j,x,y,z,k,l,A,n,B,C,c int32
_,_=v,y
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
d=l0+o
e=int32(*_u8(a,uint32(d)+8))
f= *_i32(a,uint32(l1)+8)
p=int32(*_u8(a,uint32(f)+8))
if e!=p{b=0
goto a
}
if uint32(e)<4{b=1
goto a
}
q=Fn13691(m,d,f)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=q
a:s= *(*int32)(unsafe.Add(a,_consts[10]))
if s!=0{goto e
}
g=int32(*_u8(a,uint32(l1)+27))
if g!=18{goto f
}
if b!=0{goto g
}
v=27830836
w= *(*int32)(unsafe.Add(a,_consts[58]))
i=w-1
*(*int32)(unsafe.Add(a,_consts[58]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto h
}
i:x=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if x==1{n=j
goto c
}
c=j
d:return c
b:return 0
e:t= *_i32(a,uint32(l0))
return t
c:B=Fn12112(m,l0,n)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=B
goto d
j:if b==0{goto k
}
y=27830836
z= *(*int32)(unsafe.Add(a,_consts[58]))
k=z-1
*(*int32)(unsafe.Add(a,_consts[58]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto l
}
m:A=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if A!=1{c=l
goto d
}
n=l
goto c
f:if g==34{goto j
}
u= *_i32(a,uint32(l1)+12)
if b!=0{goto n
}
h=2
o: *_i32(a,uint32(l0+u)+8)=h
return l1+28
n:h=3
goto o
g:return l1+56
h: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[58]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn13231(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,b,u,v,w,x,y,z,i,j,c,k,l,n,f int32
var A,B,C,d,D,E,g,o,p,q,F,h,r,G,e,H int32
var I int64
s= *_i32(a,uint32(l0)+28)
if s!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
u=int32(*_u8(a,uint32(b)+64))
if u!=0{goto a
}
v= *_i32(a,uint32(b)+48)
if v==0{goto a
}
w= *_i32(a,uint32(b)+136)
if w!=0{goto a
}
Fn13228(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=int32(*_u8(a,uint32(b)+204))
z=y|4
*_u8(a,uint32(b)+204)=uint8(z)
a:i= *_i32(a,uint32(b)+136)
if i==0{d=b
goto c
}
j= *_i32(a,uint32(b)+148)
if j==0{goto g
}
f=j
h:A= *_i32(a,uint32(f)+48)
if A!=0{d=f
goto c
}
B=Fn13227(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=B
c:D= *_i32(a,uint32(b)+48)
if D==0{goto d
}
E=int32(*_u8(a,uint32(d)+64))
if E==0{goto d
}
g=d+56
o= *_i32(a,uint32(d)+64)
if o&65280==0{e=g
goto e
}
if o&255==10{goto i
}
h=g
j:r= *_i32(a,uint32(h))
G= *_i32(a,uint32(r))
*_i32(a,uint32(r))=G+1
e=h
e:I= *_i64(a,uint32(e))
H= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l1)+8)=H
*_i64(a,uint32(l1))=I
d:return
f:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
b:return
g:c=i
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
goto h
l:n=0
*_i32(a,uint32(l)+148)=n
*_i32(a,uint32(c)+148)=n
goto m
i:p= *_i32(a,uint32(g))
q=p+8
F=int32(*_u8(a,uint32(p)+17))
if F==0{e=q
goto e
}
h=q
goto j
}
func Fn13232(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,b,u,v,w,x,y,z,i,j,c,k,l,n,f int32
var A,B,C,d,D,E,g,o,p,q,F,h,r,G,e,H int32
var I int64
s= *_i32(a,uint32(l0)+28)
if s!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
u=int32(*_u8(a,uint32(b)+64))
if u!=0{goto a
}
v= *_i32(a,uint32(b)+48)
if v==0{goto a
}
w= *_i32(a,uint32(b)+136)
if w!=0{goto a
}
Fn13228(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=int32(*_u8(a,uint32(b)+204))
z=y|4
*_u8(a,uint32(b)+204)=uint8(z)
a:i= *_i32(a,uint32(b)+136)
if i==0{d=b
goto c
}
j= *_i32(a,uint32(b)+148)
if j==0{goto g
}
f=j
h:A= *_i32(a,uint32(f)+48)
if A!=0{d=f
goto c
}
B=Fn13227(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=B
c:D= *_i32(a,uint32(b)+48)
if D==0{goto d
}
E=int32(*_u8(a,uint32(d)+80))
if E==0{goto d
}
g=d+72
o= *_i32(a,uint32(d)+80)
if o&65280==0{e=g
goto e
}
if o&255==10{goto i
}
h=g
j:r= *_i32(a,uint32(h))
G= *_i32(a,uint32(r))
*_i32(a,uint32(r))=G+1
e=h
e:I= *_i64(a,uint32(e))
H= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l1)+8)=H
*_i64(a,uint32(l1))=I
d:return
f:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{return
}
b:return
g:c=i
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
goto h
l:n=0
*_i32(a,uint32(l)+148)=n
*_i32(a,uint32(c)+148)=n
goto m
i:p= *_i32(a,uint32(g))
q=p+8
F=int32(*_u8(a,uint32(p)+17))
if F==0{e=q
goto e
}
h=q
goto j
}
func Fn13288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bP,u,bQ,au,j,S,bR,av,bS,bT,bU,bV,bW,bX,bY,I int32
var aw,ax,bZ,ay,az,b0,b1,b2,T,b3,b4,aA,b5,aB,aC,b6 int32
var aD,b7,aE,U,V,aF,aG,b8,aH,J,aI,b9,aJ,aK,aL,aM int32
var c,ca,cb,cc,cd,aN,ce,aO,aP,cf,v,w,cg,aQ,K,aR int32
var aS,ch,ci,aT,cj,ck,cl,aU,cm,cn,L,aV,W,co,cp,aW int32
var cq,cr,cs,X,Y,aX,ct,b,d,x,cu,aY,k,Z,aZ,l int32
var h,a0,cv,cw,a1,cx,cy,cz,a2,cA,aa,ab,a3,a4,a5,y int32
var ac,a6,a7,cB,cC,ad,a8,a9,ba,bb,ae,n,z,cD,af,bc int32
var bd,A,cE,ag,be,bf,ah,bg,ai,bh,i,B,bi,C,e,o int32
var bj,cF,cG,bk,cH,cI,cJ,bl,cK,f,N,D,aj,bm,bn,ak int32
var cL,bo,E,cM,cN,cO,O,p,cP,bp,cQ,cR,bq,cS,br,g int32
var al,cT,am,bs,bt,an,P,F,q,cU,ao,bu,bv,G,cV,ap int32
var bw,bx,aq,by,bz,Q,r,bA,bB,bC,ar,bD,as,bE,H,R int32
var cW,bF,s,at,bG,bH,cX,cY,cZ,bI,t,c0,bJ,c1,c2,bK int32
var c3,bL,bM int32
var c4,bN,c5,bO int64
bP=m.G0
u=bP-16
m.G0=u
bQ= *_i32(a,uint32(l0)+20)
au= *_i32(a,uint32(l0)+24)
if uint32(int32(uint32(au)>>5)+au)<uint32(bQ){goto c
}
j= *_i32(a,uint32(l0)+28)
if uint32(j)<=33554431{goto r
}
*_i64(a,uint32(u)+4)=137438953508
*_i32(a,uint32(u))=j<<1
Fn11410(m,l1,9514060,u)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
s:bM= -1
t:m.G0=u+16
return bM
c:T=0
b3= *_i32(a,uint32(l0)+24)
if b3==T{goto u
}
ce= *_i32(a,uint32(l0)+12)
aO=ce<<2
aP=0-aO
if aP!=0{goto v
}
w:v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+20)
cg= *_i32(a,uint32(l0)+24)
if w==cg{goto x
}
cn=int32(*_u8(a,uint32(v)+8))
if cn==0{goto y
}
L=0
aV=T
z:W=L+v
co= *_i32(a,uint32(l0)+12)
cp= *_i32(a,uint32(W+16))
aW=(co|cp)<<2
cq= *_i32(a,uint32(l0)+16)
cr= *_i32(a,uint32(aW+cq))
*_i32(a,uint32(W+12))=cr
cs= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cs+aW))=L
X=aV+1
Y= *_i32(a,uint32(l0)+20)
if uint32(Y)<=uint32(X){goto A
}
aX=L+32
ct=int32(*_u8(a,uint32(W+40)))
if ct!=0{L=aX
aV=X
goto z
}
b=Y
d=X
x=aX+v
B:cu=int32(*_u8(a,uint32(l0)+10))
if cu==0{goto C
}
a5= *(*int32)(unsafe.Add(a,_consts[66]))
if a5==0{ai=b
goto g
}
y= *(*int32)(unsafe.Add(a,_consts[67]))
ac=12
a6=a5*ac
a7=a6-ac
cB=base.I32_div_u_s(a7,ac)
if cB&1==0{goto D
}
bb=y
ae=b
E:if uint32(a7)<12{ai=ae
goto g
}
n=bb
z=ae
F:cD= *_i32(a,uint32(n))
if l0==cD{goto G
}
A=z
H:cE= *_i32(a,uint32(n+12))
if l0==cE{goto I
}
ah=A
J:bg=n+24
if bg!=y+a6{n=bg
z=ah
goto F
}
ai=ah
g:bh=d+1
if uint32(b)<=uint32(bh){H=d
goto d
}
i=x
B=bh
bi=b
C=ai
e=d
o=x
K:bj= *_i32(a,uint32(o)+40)
if bj!=0{goto L
}
bC=i
ar=bi
bD=C
as=e
M:bE=B+1
if uint32(bE)<uint32(ar){i=bC
B=bE
bi=ar
C=bD
e=as
o=o+32
goto K
}
H=as
d: *_i32(a,uint32(l0)+20)=H
R=H
N:cW=int32(*_u8(a,uint32(l0)+10))
if cW==0{goto a
}
bF= *(*int32)(unsafe.Add(a,_consts[66]))
if bF==0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[67]))
at=12
bG=bF*at
bH=bG-at
cX=base.I32_div_u_s(bH,at)
if cX&1==0{goto O
}
bI=s
P:if uint32(bH)<12{goto a
}
t=bI
Q:c0= *_i32(a,uint32(t))
if c0!=l0{goto h
}
bJ=t+4
c1= *_i32(a,uint32(bJ))
if c1!=w{goto h
}
*_i32(a,uint32(bJ))=R
h:c2= *_i32(a,uint32(t+12))
if c2!=l0{goto i
}
bK=t+16
c3= *_i32(a,uint32(bK))
if c3!=w{goto i
}
*_i32(a,uint32(bK))=R
i:bL=t+24
if bL!=s+bG{t=bL
goto Q
}
a:bM=0
goto t
r:S=j*80
bR= *_i32(a,uint32(l0)+12)
av= *_i32(a,uint32(l0)+16)
bS=int32(*_u8(a,uint32(l0)+4))
if bS&128!=0{goto R
}
if l1!=0{goto S
}
bX=Fn11462(m,S)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
I=bX
j:if I==0{goto s
}
aw=2
*_i32(a,uint32(l0)+12)=0-j<<(uint(aw)%32)
*_i32(a,uint32(l0)+28)=j<<1
ax=I+j<<4
*_i32(a,uint32(l0)+16)=ax
bZ= *_i32(a,uint32(l0)+20)
ay=bZ<<5
if ay!=0{goto T
}
U:az=bR<<(uint(aw)%32)+av
b0=int32(*_u8(a,uint32(l0)+4))
if b0&128!=0{goto V
}
Fn11415(m,az)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
goto c
R:bT=Fn11413(m,S)
a=m.M
bU=m.ExcPending
if bU==0{I=bT
goto j
}
b:return 0
S:bV=Fn11474(m,S)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
I=bV
goto j
T:base.MemoryCopy(m,ax,av,ay)
goto U
V:Fn38023(m,az)
a=m.M
goto c
u:b4=int32(*_u8(a,uint32(l0)+8))
if b4&8!=0{goto a
}
aA=0
*_i32(a,uint32(l0)+20)=aA
b5= *_i32(a,uint32(l0)+12)
aB=b5<<2
aC=aA-aB
if aC!=0{goto W
}
X:aD=0
*_i32(a,uint32(l0)+32)=aD
b7=int32(*_u8(a,uint32(l0)+10))
if b7==aD{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[66]))
if aE==0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[67]))
V=12
aF=aE*V
aG=aF-V
b8=base.I32_div_u_s(aG,V)
aH=(b8+1)&3
if aH!=0{goto Y
}
aM=U
Z:if uint32(aG)<36{goto a
}
c=aM
aa:ca= *_i32(a,uint32(c))
if l0==ca{goto ab
}
ac:cb= *_i32(a,uint32(c+12))
if l0==cb{goto ad
}
ae:cc= *_i32(a,uint32(c+24))
if l0==cc{goto af
}
ag:cd= *_i32(a,uint32(c+36))
if l0==cd{goto ah
}
ai:aN=c+48
if aN!=aF+U{c=aN
goto aa
}
goto a
W:b6= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,b6+aB,int32(255),aC)
goto X
Y:J=U
aI=aH*12
aj:b9= *_i32(a,uint32(J))
if l0==b9{goto ak
}
al:aJ=12
aK=J+aJ
aL=aI-aJ
if aL!=0{J=aK
aI=aL
goto aj
}
aM=aK
goto Z
ak: *_i32(a,uint32(J+4))=0
goto al
ab: *_i32(a,uint32(c+4))=0
goto ac
ad: *_i32(a,uint32(c+16))=0
goto ae
af: *_i32(a,uint32(c+28))=0
goto ag
ah: *_i32(a,uint32(c+40))=0
goto ai
v:cf= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cf+aO,int32(255),aP)
goto w
x:aQ=0
K=aQ
aR=aQ
am:aS=K+v
ch= *_i32(a,uint32(l0)+12)
ci= *_i32(a,uint32(aS+16))
aT=(ch|ci)<<2
cj= *_i32(a,uint32(l0)+16)
ck= *_i32(a,uint32(aT+cj))
*_i32(a,uint32(aS+12))=ck
cl= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cl+aT))=K
aU=aR+1
cm= *_i32(a,uint32(l0)+20)
if uint32(aU)<uint32(cm){K=K+32
aR=aU
goto am
}
goto a
A:R=Y
goto N
y:b=w
d=T
x=v
goto B
C:aY=d+1
if uint32(b)<=uint32(aY){H=d
goto d
}
k=x+32
Z=aY
aZ=b
l=d
h=x
an:a0= *_i32(a,uint32(k+8))
if a0!=0{goto ao
}
aa=aZ
ab=l
a3=h
ap:a4=Z+1
if uint32(a4)<uint32(aa){k=k+32
Z=a4
aZ=aa
l=ab
h=a3
goto an
}
H=ab
goto d
ao:c4= *_i64(a,uint32(k))
*_i32(a,uint32(h)+8)=a0
*_i64(a,uint32(h))=c4
bN= *_i64(a,uint32(k+16))
*_i64(a,uint32(h)+16)=bN
cv= *_i32(a,uint32(k+24))
*_i32(a,uint32(h)+24)=cv
cw= *_i32(a,uint32(l0)+12)
a1=(cw|base.I32_wrap_i64(bN))<<2
cx= *_i32(a,uint32(l0)+16)
cy= *_i32(a,uint32(a1+cx))
*_i32(a,uint32(h)+12)=cy
cz= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cz+a1))=l<<5
a2= *_i32(a,uint32(l0)+32)
if uint32(a2)<=uint32(l){goto k
}
if uint32(Z)<uint32(a2){goto k
}
*_i32(a,uint32(l0)+32)=l
k:cA= *_i32(a,uint32(l0)+20)
aa=cA
ab=l+1
a3=h+32
goto ap
D:cC= *_i32(a,uint32(y))
if l0==cC{goto aq
}
ba=b
ar:bb=y+12
ae=ba
goto E
aq:ad= *_i32(a,uint32(y)+4)
if uint32(ad)<uint32(b){goto as
}
a8=b
at:if uint32(d)<uint32(ad){goto au
}
a9=b
av:ba=a9
goto ar
as:a8=ad
goto at
au:a9=a8
goto av
G:af= *_i32(a,uint32(n+4))
if uint32(af)<uint32(z){goto aw
}
bc=z
ax:if uint32(d)<uint32(af){goto ay
}
bd=z
az:A=bd
goto H
aw:bc=af
goto ax
ay:bd=bc
goto az
I:ag= *_i32(a,uint32(n+16))
if uint32(ag)<uint32(A){goto aA
}
be=A
aB:if uint32(d)<uint32(ag){goto aC
}
bf=A
aD:ah=bf
goto J
aA:be=ag
goto aB
aC:bf=be
goto aD
L:c5= *_i64(a,uint32(o)+32)
*_i32(a,uint32(i)+8)=bj
*_i64(a,uint32(i))=c5
bO= *_i64(a,uint32(o)+48)
*_i64(a,uint32(i)+16)=bO
cF= *_i32(a,uint32(o)+56)
*_i32(a,uint32(i)+24)=cF
cG= *_i32(a,uint32(l0)+12)
bk=(cG|base.I32_wrap_i64(bO))<<2
cH= *_i32(a,uint32(l0)+16)
cI= *_i32(a,uint32(bk+cH))
*_i32(a,uint32(i)+12)=cI
cJ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cJ+bk))=e<<5
bl= *_i32(a,uint32(l0)+32)
if uint32(bl)<=uint32(e){goto l
}
if uint32(B)<uint32(bl){goto l
}
*_i32(a,uint32(l0)+32)=e
l:if uint32(B)<uint32(C){goto aE
}
f= *(*int32)(unsafe.Add(a,_consts[67]))
N=12
D=f+N
aj= *(*int32)(unsafe.Add(a,_consts[66]))
bm=aj*N
bn=f+bm
ak=bm-N
cL=base.I32_div_u_s(ak,N)
bo=cL&1
E=C
aF:cM=int32(*_u8(a,uint32(l0)+10))
if cM==0{goto m
}
if aj==0{goto aG
}
if bo!=0{O=f
goto e
}
cN= *_i32(a,uint32(f))
if cN!=l0{O=D
goto e
}
cO= *_i32(a,uint32(f)+4)
if cO!=E{O=D
goto e
}
*_i32(a,uint32(f)+4)=e
O=D
e:if uint32(ak)<12{goto m
}
p=O
aH:cP= *_i32(a,uint32(p))
if cP!=l0{goto n
}
bp=p+4
cQ= *_i32(a,uint32(bp))
if cQ!=E{goto n
}
*_i32(a,uint32(bp))=e
n:cR= *_i32(a,uint32(p+12))
if cR!=l0{goto o
}
bq=p+16
cS= *_i32(a,uint32(bq))
if cS!=E{goto o
}
*_i32(a,uint32(bq))=e
o:br=p+24
if br!=bn{p=br
goto aH
}
m:g= *_i32(a,uint32(l0)+20)
if aj==0{goto aI
}
al=E+1
if bo!=0{an=f
P=g
goto p
}
cT= *_i32(a,uint32(f))
if cT!=l0{an=D
P=g
goto p
}
am= *_i32(a,uint32(f)+4)
if uint32(am)<uint32(g){goto aJ
}
bs=g
aK:if uint32(am)<uint32(al){goto aL
}
bt=bs
aM:an=D
P=bt
p:if uint32(ak)<12{Q=g
r=P
goto f
}
F=P
q=an
aN:cU= *_i32(a,uint32(q))
if l0==cU{goto aO
}
G=F
aP:cV= *_i32(a,uint32(q+12))
if l0==cV{goto aQ
}
aq=G
aR:by=q+24
if by!=bn{F=aq
q=by
goto aN
}
Q=g
r=aq
f:if uint32(r)<=uint32(B){E=r
goto aF
}
bA=Q
bB=r
aS:bC=i+32
ar=bA
bD=bB
as=e+1
goto M
aE:cK= *_i32(a,uint32(l0)+20)
bA=cK
bB=C
goto aS
aG:bz= *_i32(a,uint32(l0)+20)
Q=bz
r=bz
goto f
aI:Q=g
r=g
goto f
aJ:bs=am
goto aK
aL:bt=g
goto aM
aO:ao= *_i32(a,uint32(q+4))
if uint32(ao)<uint32(F){goto aT
}
bu=F
aU:if uint32(ao)<uint32(al){goto aV
}
bv=bu
aW:G=bv
goto aP
aT:bu=ao
goto aU
aV:bv=F
goto aW
aQ:ap= *_i32(a,uint32(q+16))
if uint32(ap)<uint32(G){goto aX
}
bw=G
aY:if uint32(ap)<uint32(al){goto aZ
}
bx=bw
a0:aq=bx
goto aR
aX:bw=ap
goto aY
aZ:bx=G
goto a0
O:cY= *_i32(a,uint32(s))
if cY!=l0{goto q
}
cZ= *_i32(a,uint32(s)+4)
if cZ!=w{goto q
}
*_i32(a,uint32(s)+4)=R
q:bI=s+12
goto P
}
func Fn13585(m*base.Module,l0 int32)int32{a:=m.M
var z,b,n,o,p,e,f,g,A,q,h,B,r,d,C,s int32
var t,i,j,u,k,v,D,c,w,x,l,E,y,F,G,H int32
var I int32
z= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(z)+228)
if b!=0{goto c
}
d:return 0
c:n= *_i32(a,uint32(b)+4)
if n&1!=0{goto e
}
o= *(*int32)(unsafe.Add(a,_consts[68]))
if o==0{goto f
}
r=n
d=o
g:C= *_i32(a,uint32(b)+12)
if d==C{goto h
}
if r&4!=0{goto a
}
s= *_i32(a,uint32(b)+16)
if s!=0{goto i
}
t=b
j:i= *_i32(a,uint32(t)+12)
if i!=0{goto k
}
l:if d==0{goto a
}
k=d
m:if k==i{goto n
}
v= *_i32(a,uint32(k)+8)
if v!=0{k=v
goto m
}
a:D=m.G0
c=D-32
m.G0=c
w= *_i32(a,uint32(b)+4)
if w&4!=0{goto o
}
x=9037322
p:if w&1!=0{goto q
}
l=x
r:E= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(E)+4)
if d!=0{goto s
}
*_i32(a,uint32(c)+4)=y
*_i32(a,uint32(c))=l
Fn13876(m,0,8925161,c)
a=m.M
H=m.ExcPending
if H!=0{goto t
}
u:m.G0=c+32
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=I|256
goto d
e:return b
f:p= *(*int32)(unsafe.Add(a,_consts[30]))
if p!=0{goto v
}
w:h=0
b:B= *_i32(a,uint32(b)+4)
r=B
d=h
goto g
v:e=p
x:f= *_i32(a,uint32(e)+12)
if f!=0{goto y
}
z:q= *_i32(a,uint32(e)+32)
if q!=0{e=q
goto x
}
goto w
y:g= *_i32(a,uint32(f)+12)
A=int32(*_u8(a,uint32(f)))
if A!=1{h=g
goto b
}
if g!=0{h=g
goto b
}
goto z
h:return b
i:t=s
goto j
k:j=i
A:if j==d{goto B
}
u= *_i32(a,uint32(j)+8)
if u!=0{j=u
goto A
}
goto l
B:return b
n:return b
o:x=8891405
goto p
q:l=9114399
goto r
s:F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+24)=F
*_i32(a,uint32(c)+20)=y
*_i32(a,uint32(c)+16)=l
Fn13876(m,0,9204161,c+16)
a=m.M
G=m.ExcPending
if G==0{goto u
}
t:return 0
}
func Fn13620(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,f,p,q,h,g,r,d,i,e,s,t,j,u,c int32
var v,w,k,x,y,l,n,z int32
var A,B int64
o=m.G0
b=o-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
if f==0{goto d
}
p= *_i32(a,uint32(l0)+20)
q=int32(*_u8(a,uint32(l0)+5))
if q&64!=0{goto f
}
h=1
g:g=p+h
if g==0{goto e
}
A= *_i64(a,uint32(f-16))
*_i64(a,uint32(b)+8)=A
Fn13621(m,b+8,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==1{goto e
}
d=f
i=g-1
h:e= *_i32(a,uint32(d))
s=int32(*_u8(a,uint32(e)+4))
if s&64!=0{goto c
}
t= *_i32(a,uint32(e))
j=t-1
*_i32(a,uint32(e))=j
if j!=0{goto c
}
if l1!=0{goto i
}
Fn11415(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:c= *_i32(a,uint32(d+12))
if c==0{goto b
}
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto b
}
w= *_i32(a,uint32(c))
k=w-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
if l1!=0{goto j
}
Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:B= *_i64(a,uint32(d+4))
*_i64(a,uint32(b))=B
Fn13621(m,b,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=i-1
if l!=0{d=d+20
i=l
goto h
}
e:n=f-20
if l1!=0{goto k
}
Fn11415(m,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d:m.G0=b+16
return
f:h=2
goto g
a:return
i:Fn38023(m,e)
a=m.M
goto c
j:Fn38023(m,c)
a=m.M
goto b
k:Fn38023(m,n)
a=m.M
goto d
}
func Fn13647(m*base.Module,l0 int64)int32{a:=m.M
var t,b,u,k,v,g,w,h,x,y,l,i,z,j,d,c int32
var A,n,B,o int32
var e,p,q,f,r,s int64
t=m.G0
b=t-32
m.G0=b
if uint64(l0)<=9{goto a
}
k=b+20
if l0<0{goto b
}
y=0
*_u8(a,uint32(b)+20)=uint8(y)
f=l0
l=k
c:i=l-1
r=10
s=base.I64_div_u_s(f,r)
z=base.I32_wrap_i64(f-s*r)|48
*_u8(a,uint32(i))=uint8(z)
if 9<uint64(f){f=s
l=i
goto c
}
j=i
d:d=k-j
c=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto e
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c))=1
n=c+20
if d!=0{goto f
}
g: *_i32(a,uint32(c)+4)=534
B=0
*_u8(a,uint32(d+n))=uint8(B)
o=c
h:m.G0=b+32
return o
a:u= *_i32(a,uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[69]))
o=u
goto h
b:v=0
*_u8(a,uint32(b)+20)=uint8(v)
e=0-l0
g=b+19
i:p=10
q=base.I64_div_u_s(e,p)
w=base.I32_wrap_i64(e-q*p)|48
*_u8(a,uint32(g))=uint8(w)
h=g-1
if 9<uint64(e){e=q
g=h
goto i
}
x=45
*_u8(a,uint32(h))=uint8(x)
j=h
goto d
e:return 0
f:base.MemoryCopy(m,n,j,d)
goto g
}
func Fn13667(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,v,w,x,i,j,h,k,b,l,y,z,n,A,B,C int32
var D,o,d,e,p,q,r,f,s,E,F,t,G,H,I,J int32
var g,u,K int32
c=0
v=m.G0
w=m.G4
if v-w<65536{goto i
}
x=m.G0
m.G0=x-32
i=int32(*_u8(a,uint32(l1)+8))
switch i-2{case 0:d=l1
e=c
goto b
case 1:o=l1
goto d
default:b=l1
l=i
case 8:goto j
}
k:if l!=8{goto e
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+20)
n= *_i32(a,uint32(z)+92)
if n==0{goto e
}
A=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,15,l0,b,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto f
}
e:C=Fn13668(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=b
e=C
b:p=int32(*_u8(a,uint32(l2)+8))
switch p-2{case 0:g=c
goto c
case 1:goto g
default:f=l2
s=p
case 8:goto l
}
m:if s!=8{goto h
}
E= *_i32(a,uint32(f))
F= *_i32(a,uint32(E)+20)
t= *_i32(a,uint32(F)+92)
if t==0{goto h
}
G=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,15,l0,d,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto f
}
h:I=Fn13668(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=I
c:if e==g{goto n
}
u=3
o: *_i32(a,uint32(l0)+8)=u
f:K=m.G0
m.G0=K+32
return 0
i:base.Wasm_trap_unreachable()
for{}
d:d=o
e=1
goto b
j:j= *_i32(a,uint32(l1))
h=j+8
k=int32(*_u8(a,uint32(j)+16))
switch k-2{case 0:d=h
e=c
goto b
case 1:o=h
goto d
default:b=h
l=k
goto k
}
a:return 0
g:g=1
goto c
l:q= *_i32(a,uint32(l2))
r=int32(*_u8(a,uint32(q)+16))
switch r-2{case 0:g=c
goto c
case 1:goto g
default:}
f=q+8
s=r
goto m
n:u=2
goto o
}
func Fn13926(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,d,q,c,r,s,e,f,t,g,u,v,h,w int32
var i,x,y,z,A,B int32
var j,k,l,n,C,D,E,F,G,H int64
_,_,_=r,y,A
o=m.G0
b=o-160
m.G0=b
p= *(*int32)(unsafe.Add(a,_consts[70]))
if p<l0{goto a
}
d=b+144
q=m.G0
c=q-16
m.G0=c
if d!=0{goto d
}
e:m.G0=c+16
e=b+96
n= *_i64(a,uint32(b+144))
if 18310926899920143615<=uint64(n-67908586878892801){goto f
}
g: *(*int32)(unsafe.Add(a,_consts[42]))=61
g=0
h:if g!=0{goto i
}
j:D= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(b)+55)=D
E= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+48)=E
F= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+40)=F
G= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+32)=G
c:i= *(*int32)(unsafe.Add(a,_consts[75]))
H= *(*int64)(unsafe.Add(a,_consts[76]))
if 2<=H{goto k
}
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=b+32
A=Fn37939(m,i,9739308,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a:m.G0=b+160
return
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
l:h=Fn37997(m,b+32)
a=m.M
if h!=0{goto m
}
*_i64(a,uint32(b)+32)=31093567915781749
goto c
f:f=0
Fn37816(m,b+128,b+132,f,b+136)
a=m.M
C=int64(*_i32(a,uint32(e)+36))
t=Fn37813(m,n+C,e)
a=m.M
if f<=t{g=e
goto h
}
goto g
i:u=Fn37810(m,b+96,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto l
}
goto j
b:return
m:w=0
*_u8(a,uint32(h+b+31))=uint8(w)
goto c
k:x=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b))=x
*_i32(a,uint32(b)+4)=b+32
y=Fn37939(m,i,9739302,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
goto a
}
func Fn14077(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,l,h,e,i,j,k int64
var n,b,c,o,p,q,f int32
g=0
n=m.G0
b=n-32
m.G0=b
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
c:c=m.Gophper.Proc_wait(m,int32(-1),l1&1,b+28,b)
a=m.M
if c== -27{goto d
}
if 0<=c{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[42]))=0-c
f= -1
a:m.G0=b+32
return f
e:if l0==0{goto b
}
if c==0{goto b
}
q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0))=q
b:if l2==0{f=c
goto a
}
if c==0{f=c
goto a
}
d=0
*_i64(a,uint32(l2)+36)=d
l= *_i64(a,uint32(b)+16)
*_u32(a,uint32(l2)+32)=uint32(l)
*_i64(a,uint32(l2)+44)=d
*_i64(a,uint32(l2)+52)=d
*_i64(a,uint32(l2)+60)=d
*_i64(a,uint32(l2)+68)=d
*_i64(a,uint32(l2)+76)=d
*_i32(a,uint32(l2)+84)=0
h= *_i64(a,uint32(b)+8)
e=1000000
i=base.I64_div_s(h,e)
*_i64(a,uint32(l2)+16)=i
j= *_i64(a,uint32(b))
k=base.I64_div_s(j,e)
*_i64(a,uint32(l2))=k
*_i64(a,uint32(l2)+24)=h-i*e
*_i64(a,uint32(l2)+8)=j-k*e
f=c
goto a
d:o=Fn14117(m)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
if o!=0{goto c
}
goto f
g:return 0
}
func Fn14537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,n,e,q,g,c,r,o,h,i,p,s,j,k,t int32
var u,l,d int32
f= *_i32(a,uint32(l1)+44)
if 13<uint32(f){goto b
}
if int32(1)<<(uint(f)%32)&7948==0{goto i
}
*_i32(a,uint32(l1))=l0
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+4)=g
if g==0{goto c
}
*_i32(a,uint32(g)+8)=l1
d: *_i32(a,uint32(l0)+16)=l1
j:d=1
a:return d
e: *_i32(a,uint32(l1))=b
*_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(b)+12)=l1
goto j
k: *_i32(a,uint32(b)+16)=l1
goto e
c: *_i32(a,uint32(l0)+12)=l1
goto d
b:c=0
r= *_i32(a,uint32(l1)+28)
if r==c{d=c
goto a
}
if l1==0{goto l
}
o= *_i32(a,uint32(l1)+44)
if o==5{goto m
}
h=base.B2i32(o==7)
f:if h==0{d=c
goto a
}
i=0
if l1==i{j=i
goto g
}
p= *_i32(a,uint32(l1)+28)
if p==0{j=i
goto g
}
s= *_i32(a,uint32(p)+16)
j=s&1
g:if j==0{d=c
goto a
}
k= *_i32(a,uint32(l1)+28)
if k!=0{goto n
}
h:u=int32(*_u8(a,uint32(k)+9))
if u&224==0{d=c
goto a
}
*_i32(a,uint32(l1))=l0
l= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+4)=l
if l==0{goto c
}
*_i32(a,uint32(l)+8)=l1
goto d
i:if f!=13{goto b
}
b=l0
o:if b==0{goto b
}
n= *_i32(a,uint32(b))
if n!=0{b=n
goto o
}
e= *_i32(a,uint32(b)+12)
if e==0{goto k
}
q= *_i32(a,uint32(e)+44)
if q==13{goto b
}
*_i32(a,uint32(e)+4)=l1
goto e
l:h=0
goto f
m:h=1
goto f
n:t= *_i32(a,uint32(k))
if t!=0{d=c
goto a
}
goto h
goto h
}
func Fn14652(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,aw,ax,ay,az,aA,t,u,h,v,aB,w,x,y,aC,aD int32
var aE,aF,c,z,i,A,aG,B,C,aH,j,d,D,E,aI,aJ int32
var aK,F,G,H,I,k,J,aL,l,aM,aN,K,L,aO,aP,N int32
var O,e,P,Q,aQ,aR,aS,R,S,T,U,n,V,aT,o,aU int32
var aV,W,X,aW,aX,Y,Z,f,aa,ab,aY,aZ,a0,ac,ad,ae int32
var af,p,ag,a1,q,a2,a3,ah,ai,a4,a5,aj,ak,g,al,am int32
var a6,a7,a8,an,ao,ap,aq,r,ar,a9,s,ba,bb,as,at,bc int32
var bd,au,av,be int32
if l2!=0{goto e
}
f:Fn14611(m,l0,l1,l2,598)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *_i32(a,uint32(l2)+24)
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+uint32(_consts[77]))
az=Fn14437(m,ay,8926596)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i32(a,uint32(l2)+24)=az
return
a:return
g:t=int32(*_u8(a,uint32(b)))
if t!=0{goto h
}
d=b
i:D=8926596
E=int32(*_i8(a,uint32(d)))
aI=Fn14713(m,E)
a=m.M
aJ=int32(*(*int8)(unsafe.Add(a,_consts[78])))
aK=Fn14713(m,aJ)
a=m.M
if aI==aK{goto j
}
K=d
L=D
k:aO=int32(*_i8(a,uint32(K)))
aP=int32(*_i8(a,uint32(L)))
if aP<aO{goto l
}
N= -1
m:O=N
n:if O==0{goto a
}
e= *_i32(a,uint32(l2)+24)
if e==0{goto c
}
P=8505263
Q=int32(*_i8(a,uint32(e)))
aQ=Fn14713(m,Q)
a=m.M
aR=int32(*(*int8)(unsafe.Add(a,_consts[79])))
aS=Fn14713(m,aR)
a=m.M
if aQ==aS{goto o
}
W=e
X=P
p:aW=int32(*_i8(a,uint32(W)))
aX=int32(*_i8(a,uint32(X)))
if aX<aW{goto q
}
Y= -1
r:Z=Y
s:if Z==0{goto a
}
f= *_i32(a,uint32(l2)+24)
if f==0{goto c
}
aa=8504015
ab=int32(*_i8(a,uint32(f)))
aY=Fn14713(m,ab)
a=m.M
aZ=int32(*(*int8)(unsafe.Add(a,_consts[80])))
a0=Fn14713(m,aZ)
a=m.M
if aY==a0{goto t
}
ah=f
ai=aa
u:a4=int32(*_i8(a,uint32(ah)))
a5=int32(*_i8(a,uint32(ai)))
if a5<a4{goto v
}
aj= -1
w:ak=aj
x:if ak==0{goto a
}
g= *_i32(a,uint32(l2)+24)
if g==0{goto c
}
al=8796765
am=int32(*_i8(a,uint32(g)))
a6=Fn14713(m,am)
a=m.M
a7=int32(*(*int8)(unsafe.Add(a,_consts[81])))
a8=Fn14713(m,a7)
a=m.M
if a6==a8{goto y
}
as=g
at=al
z:bc=int32(*_i8(a,uint32(as)))
bd=int32(*_i8(a,uint32(at)))
if bd<bc{goto A
}
au= -1
B:av=au
C:if av==0{goto a
}
c:Fn14611(m,l0,l1,l2,555)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
goto a
e:b= *_i32(a,uint32(l2)+24)
if b!=0{goto g
}
goto f
b:return
h:u=t
h=b+1
D:v=base.I32_extend8_s(u)
if uint32(v)<=127{goto E
}
w=0
F:if w==0{goto G
}
y= *_i32(a,uint32(l0)+68)
aC= *_i32(a,uint32(y)+28)
if aC!=0{goto H
}
I:aF= *_i32(a,uint32(l0)+256)
if aF==0{goto d
}
J:c= *_i32(a,uint32(l2)+24)
z=int32(*_u8(a,uint32(c)))
if z!=0{goto K
}
L: *_i32(a,uint32(l2)+24)=c
j=c
M:if j==0{goto c
}
d=j
goto i
d:aH= *_i32(a,uint32(l2)+24)
j=aH
goto M
E:aB= *_i32(a,uint32(v<<2)+uint32(_consts[82]))
w=int32(uint32(aB)>>6)&1
goto F
G:x=int32(*_u8(a,uint32(h)))
if x!=0{u=x
h=h+1
goto D
}
goto d
H:Fn14611(m,l0,l1,l2,550)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
aE= *_i32(a,uint32(y)+28)
if aE!=0{goto J
}
goto I
K:i=c
A=z
N:aG=Fn14713(m,base.I32_extend8_s(A))
a=m.M
*_u8(a,uint32(i))=uint8(aG)
B=i+1
C=int32(*_u8(a,uint32(B)))
if C!=0{i=B
A=C
goto N
}
goto L
j:F=d
G=D
H=E
O:if H&255==0{goto P
}
I=1
k=F+I
J=int32(*_i8(a,uint32(k)))
aL=Fn14713(m,J)
a=m.M
l=G+I
aM=int32(*_i8(a,uint32(l)))
aN=Fn14713(m,aM)
a=m.M
if aL==aN{F=k
G=l
H=J
goto O
}
K=k
L=l
goto k
P:O=0
goto n
l:N=1
goto m
o:R=e
S=P
T=Q
Q:if T&255==0{goto R
}
U=1
n=R+U
V=int32(*_i8(a,uint32(n)))
aT=Fn14713(m,V)
a=m.M
o=S+U
aU=int32(*_i8(a,uint32(o)))
aV=Fn14713(m,aU)
a=m.M
if aT==aV{R=n
S=o
T=V
goto Q
}
W=n
X=o
goto p
R:Z=0
goto s
q:Y=1
goto r
t:ac=f
ad=aa
ae=ab
S:if ae&255==0{goto T
}
af=1
p=ac+af
ag=int32(*_i8(a,uint32(p)))
a1=Fn14713(m,ag)
a=m.M
q=ad+af
a2=int32(*_i8(a,uint32(q)))
a3=Fn14713(m,a2)
a=m.M
if a1==a3{ac=p
ad=q
ae=ag
goto S
}
ah=p
ai=q
goto u
T:ak=0
goto x
v:aj=1
goto w
y:an=g
ao=al
ap=am
U:if ap&255==0{goto V
}
aq=1
r=an+aq
ar=int32(*_i8(a,uint32(r)))
a9=Fn14713(m,ar)
a=m.M
s=ao+aq
ba=int32(*_i8(a,uint32(s)))
bb=Fn14713(m,ba)
a=m.M
if a9==bb{an=r
ao=s
ap=ar
goto U
}
as=r
at=s
goto z
V:av=0
goto C
A:au=1
goto B
}
func Fn14974(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,o,i,d,p,q,j,e,r,b,f,c,g,s int32
var t,u,v,h,w int32
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
m.G0=n-32
if l0!=0{goto g
}
h:h=0
b:w=m.G0
m.G0=w+32
return h
f:base.Wasm_trap_unreachable()
for{}
g:o= *_i32(a,uint32(l0)+uint32(_consts[83]))
if o!=0{goto i
}
i= *_i32(a,uint32(l0)+uint32(_consts[84]))
d= *_i32(a,uint32(l0)+uint32(_consts[85]))
p= *_i32(a,uint32(l0)+uint32(_consts[86]))
Fn14966(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j=0
*_i32(a,uint32(l0)+uint32(_consts[87]))=j
*_i64(a,uint32(l0)+uint32(_consts[86]))=0
e= *_i32(a,uint32(l0)+uint32(_consts[88]))
if e==j{goto c
}
if d!=0{goto j
}
Fn38023(m,e)
a=m.M
c: *_i32(a,uint32(l0)+uint32(_consts[88]))=0
b= *_i32(a,uint32(l0)+uint32(_consts[89]))
if b!=0{goto k
}
l:if d!=0{goto m
}
Fn38023(m,l0)
a=m.M
goto h
i:h= -64
goto b
a:return 0
j:m.T0[d].(func(*base.Module,int32,int32))(m,i,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
k:f= *_i32(a,uint32(l0)+uint32(_consts[84]))
c= *_i32(a,uint32(l0)+uint32(_consts[85]))
g= *_i32(a,uint32(b))
if g!=0{goto n
}
if c==0{goto d
}
m.T0[c].(func(*base.Module,int32,int32))(m,f,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e: *_i32(a,uint32(l0)+uint32(_consts[89]))=0
goto l
d:Fn38023(m,b)
a=m.M
goto e
o:Fn38023(m,g)
a=m.M
goto d
n:if c==0{goto o
}
m.T0[c].(func(*base.Module,int32,int32))(m,f,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
m.T0[c].(func(*base.Module,int32,int32))(m,f,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto e
m:m.T0[d].(func(*base.Module,int32,int32))(m,i,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
goto b
}
func Fn15286(m*base.Module,l0 int32,l1 int32){c:=m.M
var j,u,d,v,f,w,k,a,l,n,o,p,q,h,x,y int32
var z,e,A,B,r,i,s,b,g,C,t,D int32
j=0
u=m.G0
d=u-32
m.G0=d
*(*int32)(unsafe.Add(c,uint32(d)+28))=j
if l0==j{goto c
}
v= *(*int32)(unsafe.Add(c,uint32(l0)+36))
if v==0{goto c
}
f=Fn15118(m,l1,d+28)
c=m.M
w=m.ExcPending
if w!=0{goto d
}
if f!=0{goto i
}
y= *(*int32)(unsafe.Add(c,uint32(l0)+36))
z= *(*int32)(unsafe.Add(c,uint32(d)+28))
e=Fn15287(m,y,z)
c=m.M
A=m.ExcPending
if A!=0{goto d
}
switch e-1524{case 0:goto j
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto e
case 19:i=2
goto f
default:}
if e==0{goto k
}
if e!=1500{goto e
}
j:B= *(*int32)(unsafe.Add(c,uint32(l0)+104))
if B!=0{goto l
}
r=1
m:i=r
f:switch e-1{case 0:goto n
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto o
case 3:goto p
case 4:goto q
case 5:s=8883099
goto r
case 6:goto s
case 7:goto t
case 8:goto u
case 17:goto v
case 18:goto w
case 19:goto x
case 20:goto y
case 22:goto z
case 23:goto A
case 24:goto B
case 31:goto C
case 32:goto D
case 33:goto E
case 35,36:goto F
case 37:goto G
case 38:goto H
case 42:goto I
case 43:goto J
case 45:goto K
case 47:goto L
case 48:goto M
case 49:goto N
case 50:goto O
case 51:goto P
case 53:goto Q
case 54:goto R
case 55:goto S
case 56:goto T
case 58:goto U
case 59:goto V
case 60:goto W
case 61:goto X
case 63:goto Y
case 66:goto Z
case 68:goto aa
case 69:goto ab
case 70:goto ac
case 72:goto ad
case 73:goto ae
case 74:goto af
case 77:goto ag
case 78:goto ah
case 79:goto ai
case 80:goto aj
case 81:goto ak
case 82:goto al
case 83:goto am
case 84:goto an
case 85:goto ao
case 87:goto ap
case 88:goto aq
case 91:goto ar
case 94:goto as
case 95:goto at
case 109:goto au
case 113:goto av
case 114:goto g
case 115:goto aw
case 116:goto ax
case 117:goto ay
default:}
switch e-1500{case 0:goto az
case 1:goto aA
case 2:goto aB
case 3:goto aC
case 4:goto aD
case 5:goto aE
case 6:goto aF
case 7:goto aG
case 8:goto aH
case 9:goto aI
case 10:goto aJ
case 11:goto aK
case 12:goto aL
case 13:goto aM
case 14:goto aN
case 15:goto g
case 16:goto aO
case 17:goto aP
case 18:goto aQ
case 19:goto aR
case 20:goto aS
case 21:goto aT
case 22:goto aU
case 23:goto aV
case 24:goto aW
case 25:goto aX
case 26:goto aY
case 27:goto aZ
case 28:goto a0
case 29:goto a1
case 30:goto a2
case 31:goto a3
case 32:goto a4
case 33:goto a5
case 34:goto a6
case 35:goto a7
case 36:goto a8
case 37:goto a9
case 38:goto ba
case 39:goto bb
case 40:goto bc
case 41:goto bd
case 42:goto be
case 43:goto bf
case 44:goto bg
case 45:goto bh
case 46:goto bi
case 47:goto bj
case 48:goto bk
case 49:goto bl
case 50:goto bm
case 51:goto bn
case 52:goto bo
case 53:goto bp
case 54:goto bq
case 55:goto br
case 56:goto bs
case 57:goto bt
default:}
o:s=8965022
r:b=s
a:g=0
*(*int32)(unsafe.Add(c,uint32(d)+4))=g
*(*int32)(unsafe.Add(c,uint32(d)))=b
Fn15275(m,l0,8,e,i,g,g,g,g,9742251,d)
c=m.M
C=m.ExcPending
if C!=0{goto d
}
c:m.G0=d+32
return
d:return
i:switch f-1{case 0:goto bu
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto bv
case 3:goto bw
case 4:goto bx
case 5:k=8883099
goto by
case 6:goto bz
case 7:goto bA
case 8:goto bB
case 17:goto bC
case 18:goto bD
case 19:goto bE
case 20:goto bF
case 22:goto bG
case 23:goto bH
case 24:goto bI
case 31:goto bJ
case 32:goto bK
case 33:goto bL
case 35,36:goto bM
case 37:goto bN
case 38:goto bO
case 42:goto bP
case 43:goto bQ
case 45:goto bR
case 47:goto bS
case 48:goto bT
case 49:goto bU
case 50:goto bV
case 51:goto bW
case 53:goto bX
case 54:goto bY
case 55:goto bZ
case 56:goto b0
case 58:goto b1
case 59:goto b2
case 60:goto b3
case 61:goto b4
case 63:goto b5
case 66:goto b6
case 68:goto b7
case 69:goto b8
case 70:goto b9
case 72:goto ca
case 73:goto cb
case 74:goto cc
case 77:goto cd
case 78:goto ce
case 79:goto cf
case 80:goto cg
case 81:goto ch
case 82:goto ci
case 83:goto cj
case 84:goto ck
case 85:goto cl
case 87:goto cm
case 88:goto cn
case 91:goto co
case 94:goto cp
case 95:goto cq
case 109:goto cr
case 113:goto cs
case 114:goto h
case 115:goto ct
case 116:goto cu
case 117:goto cv
default:}
switch f-1500{case 0:goto cw
case 1:goto cx
case 2:goto cy
case 3:goto cz
case 4:goto cA
case 5:goto cB
case 6:goto cC
case 7:goto cD
case 8:goto cE
case 9:goto cF
case 10:goto cG
case 11:goto cH
case 12:goto cI
case 13:goto cJ
case 14:goto cK
case 15:goto h
case 16:goto cL
case 17:goto cM
case 18:goto cN
case 19:goto cO
case 20:goto cP
case 21:goto cQ
case 22:goto cR
case 23:goto cS
case 24:goto cT
case 25:goto cU
case 26:goto cV
case 27:goto cW
case 28:goto cX
case 29:goto cY
case 30:goto cZ
case 31:goto c0
case 32:goto c1
case 33:goto c2
case 34:goto c3
case 35:goto c4
case 36:goto c5
case 37:goto c6
case 38:goto c7
case 39:goto c8
case 40:goto c9
case 41:goto da
case 42:goto db
case 43:goto dc
case 44:goto dd
case 45:goto de
case 46:goto df
case 47:goto dg
case 48:goto dh
case 49:goto di
case 50:goto dj
case 51:goto dk
case 52:goto dl
case 53:goto dm
case 54:goto dn
case 55:goto do
case 56:goto dp
case 57:goto dq
default:}
bv:k=8965022
by:a=k
b:l= *(*int32)(unsafe.Add(c,uint32(l0)+32))
*(*int32)(unsafe.Add(c,uint32(d)+16))=a
if l!=0{goto dr
}
n=1
ds:o=3
if l!=0{goto dt
}
p=o
du:if f!=32{goto dv
}
q=p
dw:h=0
Fn15275(m,l0,n,f,q,h,h,h,h,9742251,d+16)
c=m.M
x=m.ExcPending
if x!=0{goto d
}
goto c
dq:a=8787806
goto b
dp:a=8409473
goto b
do:a=8901728
goto b
dn:a=8901802
goto b
dm:a=8806164
goto b
dl:a=9045684
goto b
dk:a=9039155
goto b
dj:a=8512433
goto b
di:a=8647886
goto b
dh:a=8794115
goto b
dg:a=8452425
goto b
df:a=8647964
goto b
de:a=8647644
goto b
dd:a=8645848
goto b
dc:a=8396465
goto b
db:a=8807967
goto b
da:a=8453898
goto b
c9:a=8546509
goto b
c8:a=8808976
goto b
c7:a=8778283
goto b
c6:a=8959337
goto b
c5:a=8925436
goto b
c4:a=9027454
goto b
c3:a=8545182
goto b
c2:a=8730351
goto b
c1:a=9032687
goto b
c0:a=8394202
goto b
cZ:a=8400999
goto b
cY:a=9035292
goto b
cX:a=8992767
goto b
cW:a=8994910
goto b
cV:a=8954023
goto b
cU:a=8645244
goto b
cT:a=8400506
goto b
cS:a=8992791
goto b
cR:a=8778210
goto b
cQ:a=8842196
goto b
cP:a=8825046
goto b
cO:a=8572677
goto b
cN:a=8592207
goto b
cM:a=8401125
goto b
cL:a=8644837
goto b
cK:a=8796114
goto b
cJ:a=8544986
goto b
cI:a=8959873
goto b
cH:a=8545393
goto b
cG:a=8533453
goto b
cF:a=8646801
goto b
cE:a=9074315
goto b
cD:a=8586881
goto b
cC:a=9065352
goto b
cB:a=8398486
goto b
cA:a=8965354
goto b
cz:a=8638062
goto b
cy:a=8953029
goto b
cx:a=9067831
goto b
cw:a=8649245
goto b
bB:a=8661031
goto b
bJ:a=8857146
goto b
cu:a=8396496
goto b
ct:a=8597662
goto b
h:a=8487519
goto b
cs:a=9074777
goto b
cg:a=8856671
goto b
cr:a=8842295
goto b
cq:a=8741849
goto b
cl:a=8807405
goto b
ck:a=9076110
goto b
bx:a=8488001
goto b
bw:a=8394469
goto b
cd:a=9572346
goto b
ce:a=8938641
goto b
bK:a=9599145
goto b
bL:a=9581444
goto b
cc:a=9576886
goto b
cb:a=9002826
goto b
b3:a=9039574
goto b
bG:a=9577189
goto b
ch:a=8926623
goto b
b0:a=9038780
goto b
bZ:a=9051539
goto b
b1:a=9048598
goto b
cp:a=9038396
goto b
b2:a=8507841
goto b
cv:a=8507981
goto b
ci:a=9038705
goto b
ca:a=9576873
goto b
bF:a=8507920
goto b
bY:a=9038859
goto b
bX:a=9038897
goto b
b7:a=9038742
goto b
bW:a=9038819
goto b
bV:a=8730860
goto b
b6:a=8730820
goto b
bU:a=8730778
goto b
co:a=9023870
goto b
cj:a=9051353
goto b
bT:a=8731552
goto b
bS:a=8913724
goto b
b5:a=8939402
goto b
bR:a=8937370
goto b
cf:a=9525911
goto b
b9:a=8845089
goto b
b8:a=8845402
goto b
b4:a=8482982
goto b
bQ:a=9038962
goto b
bP:a=9038932
goto b
bN:a=8580054
goto b
bO:a=9039038
goto b
cm:a=8507878
goto b
bM:a=9039009
goto b
cn:a=8690002
goto b
bI:a=9577214
goto b
bH:a=8938179
goto b
bE:a=8836639
goto b
bD:a=8836601
goto b
bC:a=8487946
goto b
bu:a=8647430
goto b
bA:a=8884539
goto b
bz:a=8883134
goto b
dr:n=5
goto ds
dt:p=2
goto du
dv:q=o
goto dw
k:if l1!=0{goto c
}
t= *(*int32)(unsafe.Add(c,uint32(l0)+36))
D= *(*int32)(unsafe.Add(c,uint32(t)+52))
*(*int32)(unsafe.Add(c,uint32(t)+52))=D& -2
goto c
e:i=3
goto f
l:r=2
goto m
bt:b=8787806
goto a
bs:b=8409473
goto a
br:b=8901728
goto a
bq:b=8901802
goto a
bp:b=8806164
goto a
bo:b=9045684
goto a
bn:b=9039155
goto a
bm:b=8512433
goto a
bl:b=8647886
goto a
bk:b=8794115
goto a
bj:b=8452425
goto a
bi:b=8647964
goto a
bh:b=8647644
goto a
bg:b=8645848
goto a
bf:b=8396465
goto a
be:b=8807967
goto a
bd:b=8453898
goto a
bc:b=8546509
goto a
bb:b=8808976
goto a
ba:b=8778283
goto a
a9:b=8959337
goto a
a8:b=8925436
goto a
a7:b=9027454
goto a
a6:b=8545182
goto a
a5:b=8730351
goto a
a4:b=9032687
goto a
a3:b=8394202
goto a
a2:b=8400999
goto a
a1:b=9035292
goto a
a0:b=8992767
goto a
aZ:b=8994910
goto a
aY:b=8954023
goto a
aX:b=8645244
goto a
aW:b=8400506
goto a
aV:b=8992791
goto a
aU:b=8778210
goto a
aT:b=8842196
goto a
aS:b=8825046
goto a
aR:b=8572677
goto a
aQ:b=8592207
goto a
aP:b=8401125
goto a
aO:b=8644837
goto a
aN:b=8796114
goto a
aM:b=8544986
goto a
aL:b=8959873
goto a
aK:b=8545393
goto a
aJ:b=8533453
goto a
aI:b=8646801
goto a
aH:b=9074315
goto a
aG:b=8586881
goto a
aF:b=9065352
goto a
aE:b=8398486
goto a
aD:b=8965354
goto a
aC:b=8638062
goto a
aB:b=8953029
goto a
aA:b=9067831
goto a
az:b=8649245
goto a
u:b=8661031
goto a
C:b=8857146
goto a
ax:b=8396496
goto a
aw:b=8597662
goto a
g:b=8487519
goto a
av:b=9074777
goto a
aj:b=8856671
goto a
au:b=8842295
goto a
at:b=8741849
goto a
ao:b=8807405
goto a
an:b=9076110
goto a
q:b=8488001
goto a
p:b=8394469
goto a
ag:b=9572346
goto a
ah:b=8938641
goto a
D:b=9599145
goto a
E:b=9581444
goto a
af:b=9576886
goto a
ae:b=9002826
goto a
W:b=9039574
goto a
z:b=9577189
goto a
ak:b=8926623
goto a
T:b=9038780
goto a
S:b=9051539
goto a
U:b=9048598
goto a
as:b=9038396
goto a
V:b=8507841
goto a
ay:b=8507981
goto a
al:b=9038705
goto a
ad:b=9576873
goto a
y:b=8507920
goto a
R:b=9038859
goto a
Q:b=9038897
goto a
aa:b=9038742
goto a
P:b=9038819
goto a
O:b=8730860
goto a
Z:b=8730820
goto a
N:b=8730778
goto a
ar:b=9023870
goto a
am:b=9051353
goto a
M:b=8731552
goto a
L:b=8913724
goto a
Y:b=8939402
goto a
K:b=8937370
goto a
ai:b=9525911
goto a
ac:b=8845089
goto a
ab:b=8845402
goto a
X:b=8482982
goto a
J:b=9038962
goto a
I:b=9038932
goto a
G:b=8580054
goto a
H:b=9039038
goto a
ap:b=8507878
goto a
F:b=9039009
goto a
aq:b=8690002
goto a
B:b=9577214
goto a
A:b=8938179
goto a
x:b=8836639
goto a
w:b=8836601
goto a
v:b=8487946
goto a
n:b=8647430
goto a
t:b=8884539
goto a
s:b=8883134
goto a
}
func Fn15488(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,F,f,b,e,q,r,s,c,t,g,u,h,G,v,w int32
var n,x,H,I,J,i,y,j,z,k,K,A,B,o,C,L int32
var N,O,P,Q,D,R,S,d,T,U,V,W,X,p,E int32
l=0
if l1==l{goto c
}
if l0!=0{goto h
}
f=l
i:b=l1
e=l
d:q= *_i32(a,uint32(b)+12)
if q==0{goto j
}
s=q
k:b=s
e=e+1
goto d
c:return
h:F= *_i32(a,uint32(l0)+80)
f=F
goto i
l:c= *_i32(a,uint32(b)+8)
if f!=0{goto m
}
if c!=0{goto n
}
o:D= *_i32(a,uint32(b)+24)
if D==0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[R].(func(*base.Module,int32))(m,D)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:if e!=0{goto p
}
q:T= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[T].(func(*base.Module,int32))(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
j:r= *_i32(a,uint32(b)+16)
if r==0{goto l
}
s=r
goto k
m:if c==0{goto e
}
t= -1
if c==0{n=t
goto f
}
g=f
r:if g==0{n=t
goto f
}
u= *_i32(a,uint32(g)+16)
if u!=0{goto s
}
t:w= *_i32(a,uint32(g)+20)
if w!=0{g=w
goto r
}
n=0
f:x=n
u:if x!=0{goto e
}
H= *_i32(a,uint32(b)+8)
I= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[I].(func(*base.Module,int32))(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e:i= *_i32(a,uint32(b)+24)
if i==0{goto b
}
y= -1
if i==0{o=y
goto g
}
j=f
v:if j==0{o=y
goto g
}
z= *_i32(a,uint32(j)+16)
if z!=0{goto w
}
x:B= *_i32(a,uint32(j)+20)
if B!=0{j=B
goto v
}
o=0
g:C=o
y:if C!=0{goto b
}
L= *_i32(a,uint32(b)+24)
N= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[N].(func(*base.Module,int32))(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
s:h=u
z:if uint32(c)<uint32(h+20){goto A
}
G= *_i32(a,uint32(h)+4)
if!(uint32(G)<uint32(c)){x=1
goto u
}
A:v= *_i32(a,uint32(h))
if v!=0{h=v
goto z
}
goto t
a:return
w:k=z
B:if uint32(i)<uint32(k+20){goto C
}
K= *_i32(a,uint32(k)+4)
if!(uint32(K)<uint32(i)){C=1
goto y
}
C:A= *_i32(a,uint32(k))
if A!=0{k=A
goto B
}
goto x
n:P= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto o
D:V= *_i32(a,uint32(d)+12)
if V==b{goto E
}
*_i32(a,uint32(d)+16)=0
F:W= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[W].(func(*base.Module,int32))(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p= *_i32(a,uint32(d)+16)
if p!=0{goto G
}
E=d
H:b=E
e=e-base.B2i32(p==0)
goto d
p:d= *_i32(a,uint32(b)+20)
if d!=0{goto D
}
goto q
E: *_i32(a,uint32(d)+12)=0
goto F
G:E=p
goto H
}
func Fn15665(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var l,f,g,i,j,d,n,o,k,a,b,p,q,e,r,s int32
var h,t int32
l=m.G0
f=l-48
m.G0=f
if l0!=0{goto i
}
if l1==2{goto b
}
if l1!=32{goto e
}
*(*int32)(unsafe.Add(c,uint32(f)+16))=l2
d=0
n=Fn15158(m,d,d,d,d,d,7,l1,2,d,l2,d,d,d,8626149,f+16)
c=m.M
o=m.ExcPending
if o!=0{goto c
}
if n<0{goto b
}
d:m.G0=f+48
return
b:h=0
Fn15147(m,h,h,h,7,h)
c=m.M
t=m.ExcPending
if t!=0{goto c
}
goto d
f: *(*int32)(unsafe.Add(c,uint32(l0)+28))=2
goto b
j: *(*int32)(unsafe.Add(c,uint32(f)+32))=l2
e=0
r=Fn15158(m,e,e,e,e,e,7,l1,2,e,l2,e,e,e,8626149,f+32)
c=m.M
s=m.ExcPending
if s!=0{goto c
}
if 0<=r{goto d
}
goto f
e:switch l1-1{case 0:goto k
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto l
case 3:goto m
case 4:goto n
case 5:k=8883099
goto o
case 6:goto p
case 7:goto q
case 8:goto r
case 17:goto s
case 18:goto t
case 19:goto u
case 20:goto v
case 22:goto w
case 23:goto x
case 24:goto y
case 31:goto z
case 32:goto A
case 33:goto B
case 35,36:goto C
case 37:goto D
case 38:goto E
case 42:goto F
case 43:goto G
case 45:goto H
case 47:goto I
case 48:goto J
case 49:goto K
case 50:goto L
case 51:goto M
case 53:goto N
case 54:goto O
case 55:goto P
case 56:goto Q
case 58:goto R
case 59:goto S
case 60:goto T
case 61:goto U
case 63:goto V
case 66:goto W
case 68:goto X
case 69:goto Y
case 70:goto Z
case 72:goto aa
case 73:goto ab
case 74:goto ac
case 77:goto ad
case 78:goto ae
case 79:goto af
case 80:goto ag
case 81:goto ah
case 82:goto ai
case 83:goto aj
case 84:goto ak
case 85:goto al
case 87:goto am
case 88:goto an
case 91:goto ao
case 94:goto ap
case 95:goto aq
case 109:goto ar
case 113:goto as
case 114:goto g
case 115:goto at
case 116:goto au
case 117:goto av
default:}
switch l1-1500{case 0:goto aw
case 1:goto ax
case 2:goto ay
case 3:goto az
case 4:goto aA
case 5:goto aB
case 6:goto aC
case 7:goto aD
case 8:goto aE
case 9:goto aF
case 10:goto aG
case 11:goto aH
case 12:goto aI
case 13:goto aJ
case 14:goto aK
case 15:goto g
case 16:goto aL
case 17:goto aM
case 18:goto aN
case 19:goto aO
case 20:goto aP
case 21:goto aQ
case 22:goto aR
case 23:goto aS
case 24:goto aT
case 25:goto aU
case 26:goto aV
case 27:goto aW
case 28:goto aX
case 29:goto aY
case 30:goto aZ
case 31:goto a0
case 32:goto a1
case 33:goto a2
case 34:goto a3
case 35:goto a4
case 36:goto a5
case 37:goto a6
case 38:goto a7
case 39:goto a8
case 40:goto a9
case 41:goto ba
case 42:goto bb
case 43:goto bc
case 44:goto bd
case 45:goto be
case 46:goto bf
case 47:goto bg
case 48:goto bh
case 49:goto bi
case 50:goto bj
case 51:goto bk
case 52:goto bl
case 53:goto bm
case 54:goto bn
case 55:goto bo
case 56:goto bp
case 57:goto bq
default:}
l:k=8965022
o:a=k
a:b=0
*(*int32)(unsafe.Add(c,uint32(f)))=b
p=Fn15158(m,b,b,b,b,b,7,l1,2,b,b,b,b,b,a,f)
c=m.M
q=m.ExcPending
if q!=0{goto c
}
if 0<=p{goto d
}
if l0==0{goto b
}
goto f
br: *(*int32)(unsafe.Add(c,uint32(l0)+28))=l1
if l1==32{goto j
}
goto e
i:g= *(*int32)(unsafe.Add(c,uint32(l0)+28))
if g!=0{goto bs
}
bt:if l1!=2{goto br
}
*(*int32)(unsafe.Add(c,uint32(l0)+28))=2
goto b
bs:i=1
if uint32(g-i)<2{j=i
goto h
}
if uint32(g-115)<2{j=i
goto h
}
j=base.B2i32(uint32(g-1500)<100)
h:if j!=0{goto d
}
goto bt
c:return
bq:a=8787806
goto a
bp:a=8409473
goto a
bo:a=8901728
goto a
bn:a=8901802
goto a
bm:a=8806164
goto a
bl:a=9045684
goto a
bk:a=9039155
goto a
bj:a=8512433
goto a
bi:a=8647886
goto a
bh:a=8794115
goto a
bg:a=8452425
goto a
bf:a=8647964
goto a
be:a=8647644
goto a
bd:a=8645848
goto a
bc:a=8396465
goto a
bb:a=8807967
goto a
ba:a=8453898
goto a
a9:a=8546509
goto a
a8:a=8808976
goto a
a7:a=8778283
goto a
a6:a=8959337
goto a
a5:a=8925436
goto a
a4:a=9027454
goto a
a3:a=8545182
goto a
a2:a=8730351
goto a
a1:a=9032687
goto a
a0:a=8394202
goto a
aZ:a=8400999
goto a
aY:a=9035292
goto a
aX:a=8992767
goto a
aW:a=8994910
goto a
aV:a=8954023
goto a
aU:a=8645244
goto a
aT:a=8400506
goto a
aS:a=8992791
goto a
aR:a=8778210
goto a
aQ:a=8842196
goto a
aP:a=8825046
goto a
aO:a=8572677
goto a
aN:a=8592207
goto a
aM:a=8401125
goto a
aL:a=8644837
goto a
aK:a=8796114
goto a
aJ:a=8544986
goto a
aI:a=8959873
goto a
aH:a=8545393
goto a
aG:a=8533453
goto a
aF:a=8646801
goto a
aE:a=9074315
goto a
aD:a=8586881
goto a
aC:a=9065352
goto a
aB:a=8398486
goto a
aA:a=8965354
goto a
az:a=8638062
goto a
ay:a=8953029
goto a
ax:a=9067831
goto a
aw:a=8649245
goto a
r:a=8661031
goto a
z:a=8857146
goto a
au:a=8396496
goto a
at:a=8597662
goto a
g:a=8487519
goto a
as:a=9074777
goto a
ag:a=8856671
goto a
ar:a=8842295
goto a
aq:a=8741849
goto a
al:a=8807405
goto a
ak:a=9076110
goto a
n:a=8488001
goto a
m:a=8394469
goto a
ad:a=9572346
goto a
ae:a=8938641
goto a
A:a=9599145
goto a
B:a=9581444
goto a
ac:a=9576886
goto a
ab:a=9002826
goto a
T:a=9039574
goto a
w:a=9577189
goto a
ah:a=8926623
goto a
Q:a=9038780
goto a
P:a=9051539
goto a
R:a=9048598
goto a
ap:a=9038396
goto a
S:a=8507841
goto a
av:a=8507981
goto a
ai:a=9038705
goto a
aa:a=9576873
goto a
v:a=8507920
goto a
O:a=9038859
goto a
N:a=9038897
goto a
X:a=9038742
goto a
M:a=9038819
goto a
L:a=8730860
goto a
W:a=8730820
goto a
K:a=8730778
goto a
ao:a=9023870
goto a
aj:a=9051353
goto a
J:a=8731552
goto a
I:a=8913724
goto a
V:a=8939402
goto a
H:a=8937370
goto a
af:a=9525911
goto a
Z:a=8845089
goto a
Y:a=8845402
goto a
U:a=8482982
goto a
G:a=9038962
goto a
F:a=9038932
goto a
D:a=8580054
goto a
E:a=9039038
goto a
am:a=8507878
goto a
C:a=9039009
goto a
an:a=8690002
goto a
y:a=9577214
goto a
x:a=8938179
goto a
u:a=8836639
goto a
t:a=8836601
goto a
s:a=8487946
goto a
k:a=8647430
goto a
q:a=8884539
goto a
p:a=8883134
goto a
}
func Fn15757(m*base.Module,l0 int32){a:=m.M
var f,s,t,u,g,b,h,i,v,c,j,w,x,y,z,A int32
var d,k,l,B,C,n,o,D,E,p,q,F,G,H,e,r int32
var I,J,K,L,N int32
f=0
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
if l0!=0{goto f
}
g:N=m.G0
m.G0=N+32
return
e:base.Wasm_trap_unreachable()
for{}
f:g= *_i32(a,uint32(l0)+52)
if 0<g{goto h
}
i:l= *_i32(a,uint32(l0)+56)
if l!=0{goto j
}
k:n= *_i32(a,uint32(l0)+4)
if n!=5{e=n
goto c
}
o= *_i32(a,uint32(l0)+20)
if o!=0{goto l
}
d:q= *_i32(a,uint32(l0)+24)
if q==0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[F].(func(*base.Module,int32))(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+4)
e=H
c:if e!=136{goto b
}
r= *_i32(a,uint32(l0)+20)
if r==0{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[I].(func(*base.Module,int32))(m,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:K= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto g
h:b=f
h=g
i=f
m:v= *_i32(a,uint32(l0)+56)
c= *_i32(a,uint32(v+b))
if c!=0{goto n
}
d=h
o:k=i+1
if k<d{b=b+4
h=d
i=k
goto m
}
goto i
n:j= *_i32(a,uint32(c)+16)
if j!=0{goto p
}
q:y= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+52)
d=A
goto o
p:w= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x==0{goto q
}
a:return
j:B= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[B].(func(*base.Module,int32))(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto k
l:D= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[D].(func(*base.Module,int32))(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p= *_i32(a,uint32(l0)+4)
if p!=5{e=p
goto c
}
goto d
goto d
}
func Fn15844(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,e,f,g,h,i,d,j,u,b,v,k,w,l int32
var x,y,z,A,n,B,o,p,C,q,D,E,F,G,H,c int32
var I int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
e= *_i32(a,uint32(l0)+80)
if e==0{goto c
}
f= *_i32(a,uint32(l0)+72)
if f<=0{goto c
}
g=f-1
*_i32(a,uint32(l0)+72)=g
h= *_i32(a,uint32(e+g<<2))
*_i32(a,uint32(h))=0
c=h
b:I=m.G0
m.G0=I+32
return c
d:base.Wasm_trap_unreachable()
for{}
c:i=16
if l1<=i{goto e
}
d=l1
f:j=d<<2
u= *(*int32)(unsafe.Add(a,_consts[90]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,j+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto g
}
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=0
A= *(*int32)(unsafe.Add(a,_consts[90]))
n=m.T0[A].(func(*base.Module,int32)int32)(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+8)=n
if n!=0{goto h
}
o=0
p= *_i32(a,uint32(l0)+12)
if p==o{goto i
}
q=o
j:D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=D+1
E= *_i32(a,uint32(l0))
Fn15147(m,p,q,E,19,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=0
goto b
e:d=i
goto f
a:return 0
g:k= *_i32(a,uint32(l0)+12)
if k==0{goto k
}
l=0
l:x= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=x+1
y= *_i32(a,uint32(l0))
Fn15147(m,k,l,y,19,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
goto b
k:w= *_i32(a,uint32(l0)+4)
l=w
goto l
h:c=b
goto b
i:C= *_i32(a,uint32(l0)+4)
q=C
goto j
}
func Fn16165(m*base.Module,l0 int32)int32{a:=m.M
var h,s,b,t,i,j,g,e,k,u,c,v,l,w,n,x int32
var y,o,z,A,B,C,D,d,p,E,q,F,G,H,I,r int32
var f int64
h=0
s= *(*int32)(unsafe.Add(a,_consts[90]))
b=m.T0[s].(func(*base.Module,int32)int32)(m,48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto d
}
f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=1
r=b
e:return r
a:return 0
d:if l0==0{r=h
goto e
}
i= *_i32(a,uint32(l0)+8)
if i!=0{goto f
}
g:H= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[H].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
f:j= *_i32(a,uint32(l0))
if 0<j{goto h
}
q=i
i:F= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[F].(func(*base.Module,int32))(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto g
h:g=0
e=j
k=h
j:u= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(u+g))
if c==0{d=e
goto b
}
v= *_i32(a,uint32(c)+4)
if v!=18{d=e
goto b
}
l= *_i32(a,uint32(c))
if l==0{d=e
goto b
}
w= *_i32(a,uint32(l)+4)
if w==18{d=e
goto b
}
n= *_i32(a,uint32(c)+8)
if n!=0{goto k
}
l:o= *_i32(a,uint32(c)+12)
if o!=0{goto m
}
c:B= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0))
d=D
b:p=k+1
if p<d{g=g+4
e=d
k=p
goto j
}
E= *_i32(a,uint32(l0)+8)
q=E
goto i
k:x= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[x].(func(*base.Module,int32))(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto l
m:z= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[z].(func(*base.Module,int32))(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
goto c
}
func Fn16356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,c,n,o,p,d,b,e,q,f,g,h,r,i,j int32
var s,t,u,v,w,x int32
if l1!=0{goto e
}
c=0
if l0==c{d=c
goto c
}
n= *_i32(a,uint32(l0))
if n!=0{d=c
goto c
}
o= *_i32(a,uint32(l0)+1784)
p= *_i32(a,uint32(o)+80)
d=p
c:b=d
f:e=0
q=base.B2i32(e<b)
if q==e{goto g
}
if e<b{goto h
}
f=0
i:if 5<=f{goto j
}
g=f
k:h= *_i32(a,uint32(g<<2)+uint32(_consts[91]))
switch l2-9{case 0:goto l
case 1:goto m
case 2,3,4,5:goto d
case 6:goto n
default:}
if 3<=uint32(l2-65537){goto d
}
if l3<h{goto a
}
r=int32(*_u8(a,uint32(l5)+20))
if r&4!=0{goto a
}
i= *_i32(a,uint32(l5)+28)
if i&1!=0{goto a
}
if i&2!=0{goto o
}
j=0
p:if j!=0{goto a
}
if uint32(b)<3{goto b
}
s= *_i32(a,uint32(l5)+32)
if s==772{goto b
}
t=int32(*_u16(a,uint32(l5)+16))
if t&390!=0{goto b
}
a:return 0
e:k= *_i32(a,uint32(l1)+216)
l= *_i32(a,uint32(k)+80)
b=l
goto f
g:return base.B2i32(l2!=262151)|base.B2i32(79<l3)
h:f=b
goto i
j:g=5
goto k
b:return 1
d:if h<=l3{goto b
}
goto a
m:if uint32(b)<=2{goto b
}
goto a
n:if b==1{goto b
}
goto a
l:if l0==0{goto a
}
u= *_i32(a,uint32(l0))
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+116)
x=int32(*_u8(a,uint32(w)+40))
if x&8==0{goto q
}
if l4==256{goto a
}
if 65277<l4{goto a
}
goto b
o:j=base.B2i32(4<=uint32(b))
goto p
q:if 771<=l4{goto b
}
goto a
goto a
}
func Fn16479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,e,f,b,q,r,s,g,h,i,t,u,j,c,v,w int32
var x,k,l,n,y,z,o,A,B,C,d int32
if l0==0{return base.B2i32(l1<=0)
}
if 0<l1{d=0
goto a
}
p= *_i32(a,uint32(l0))
if p!=0{goto d
}
e= *_i32(a,uint32(l0)+124)
switch e-1{case 0:d=e
goto a
case 1:goto b
default:}
f= *_i32(a,uint32(l0)+52)
if f==3{goto e
}
j=f
f:if j==2{goto g
}
h:z= *_i32(a,uint32(l0)+52)
o=z-4
if uint32(o)<5{goto i
}
c:A=int32(*_u8(a,uint32(l0)+72))
if A&2==0{goto b
}
B= *_i32(a,uint32(l0)+304)
if B!=0{goto b
}
return 6
a:return d
d:return 1
i:C=int32(*_u8(a,uint32(o)+uint32(_consts[92])))
d=C
goto a
b:return 5
e:b= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(b)+28)
if q&1!=0{goto j
}
r= *_i32(a,uint32(b)+28)
if r&2!=0{goto k
}
s= *_i32(a,uint32(b)+28)
if s&4!=0{goto l
}
t= *_i32(a,uint32(l0))
if t!=0{goto c
}
u= *_i32(a,uint32(l0)+52)
j=u
goto f
j:return 2
k:return 3
l:g= *_i32(a,uint32(b)+32)
if g==3{goto m
}
h=5
n:if g==2{goto o
}
i=h
p:return i
m:h=8
goto n
o:i=7
goto p
g:c= *_i32(a,uint32(l0)+44)
v= *_i32(a,uint32(c)+28)
if v&2!=0{goto q
}
w= *_i32(a,uint32(c)+28)
if w&1!=0{goto r
}
x= *_i32(a,uint32(c)+28)
if x&4!=0{goto s
}
y= *_i32(a,uint32(l0))
if y!=0{goto c
}
goto h
q:return 3
r:return 2
s:k= *_i32(a,uint32(c)+32)
if k==3{goto t
}
l=5
u:if k==2{goto v
}
n=l
w:return n
t:l=8
goto u
v:n=7
goto w
}
func Fn16709(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,d,t,R,u,v,e,S,T,w,f,x,U,y,z,g int32
var V,W,X,A,h,B,Y,C,D,i,Z,aa,E,j,F,ab int32
var G,H,k,ac,ad,I,l,J,ae,K,L,n,af,ag,o,ah int32
var N,p,O,ai,P,Q,q,aj,ak,b,al,am,r,an,c int32
if l1==0{goto e
}
s= *_i32(a,uint32(l1))
if s==0{goto e
}
d=l1
t=s
n:R=Fn37990(m,8561775,t)
a=m.M
if R==0{goto o
}
u=d+20
v= *_i32(a,uint32(u))
if v!=0{d=u
t=v
goto n
}
e:e=0
p:if e==0{goto f
}
S=Fn18906(m,e,l0+48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto f
}
b=1154
b:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9125522,b,8561278)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=0
Fn17930(m,20,316,r,r)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=r
d:return c
f:if l1==0{goto g
}
w= *_i32(a,uint32(l1))
if w==0{goto g
}
f=l1
x=w
q:U=Fn37990(m,8972887,x)
a=m.M
if U==0{goto r
}
y=f+20
z= *_i32(a,uint32(y))
if z!=0{f=y
x=z
goto q
}
g:g=0
s:if g==0{goto h
}
V=Fn18900(m,g,l0+56)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto h
}
b=1160
goto b
o:e=d
goto p
a:return 0
h:X= *_i32(a,uint32(l0)+20)
if X==0{goto t
}
if l1==0{goto i
}
E= *_i32(a,uint32(l1))
if E==0{goto i
}
j=l1
F=E
u:ab=Fn37990(m,8858990,F)
a=m.M
if ab==0{goto v
}
G=j+20
H= *_i32(a,uint32(G))
if H!=0{j=G
F=H
goto u
}
i:k=0
w:if k==0{goto j
}
ac=Fn18900(m,k,l0+2512)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto j
}
b=1175
goto b
r:g=f
goto s
c:o=1
ah= *_i32(a,uint32(l0)+24)
if ah!=3{c=o
goto d
}
if l1==0{goto k
}
N= *_i32(a,uint32(l1))
if N==0{goto k
}
p=l1
O=N
x:ai=Fn37990(m,9090312,O)
a=m.M
if ai==0{goto y
}
P=p+20
Q= *_i32(a,uint32(P))
if Q!=0{p=P
O=Q
goto x
}
k:q=0
z:if q==0{c=o
goto d
}
aj=Fn18895(m,q,l0+2464)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{c=o
goto d
}
b=1196
goto b
t:if l1==0{goto l
}
A= *_i32(a,uint32(l1))
if A==0{goto l
}
h=l1
B=A
A:Y=Fn37990(m,8763029,B)
a=m.M
if Y==0{goto B
}
C=h+20
D= *_i32(a,uint32(C))
if D!=0{h=C
B=D
goto A
}
l:i=0
C:if i==0{goto c
}
Z=Fn18900(m,i,l0+996)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto c
}
b=1168
goto b
B:i=h
goto C
j:if l1==0{goto m
}
I= *_i32(a,uint32(l1))
if I==0{goto m
}
l=l1
J=I
D:ae=Fn37990(m,8858979,J)
a=m.M
if ae==0{goto E
}
K=l+20
L= *_i32(a,uint32(K))
if L!=0{l=K
J=L
goto D
}
m:n=0
F:if n==0{goto c
}
af=Fn18900(m,n,l0+2516)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto c
}
b=1181
goto b
v:k=j
goto w
E:n=l
goto F
y:q=p
goto z
}
func Fn16888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,d,e,b,t,u,f,v,g,h,w,x,i,y,j int32
var z,c,k,l,A,n,o,p,B,C,D,q,E int32
r= *_i32(a,uint32(l0)+uint32(_consts[93]))
if r==0{goto c
}
d= *_i32(a,uint32(l1)+8)
if d!=0{goto d
}
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123752,2426,8915735)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
c:s=0
*_u16(a,uint32(l0)+2282)=uint16(s)
return 1
f:g=0
*_i32(a,uint32(l1)+8)=g
h=e+1
*_i32(a,uint32(l1))=h+b
if b==g{goto g
}
j= *_i32(a,uint32(l0)+uint32(_consts[94]))
if j==0{goto b
}
z= *_i32(a,uint32(l0)+uint32(_consts[93]))
c=z
k=j
h:l=int32(*_u8(a,uint32(c)))
A=Fn37982(m,h,l,b)
a=m.M
if A==0{goto i
}
p=1
*_u8(a,uint32(l0)+2283)=uint8(p)
*_u8(a,uint32(l0)+2282)=uint8(l)
return p
d:e= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(e)))
if d-1==b{goto f
}
goto e
a:return 0
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,2431,8915735)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn16899(m,l0,50,110,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:B=2
*_u8(a,uint32(l0)+2283)=uint8(B)
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9123752,2446,8915735)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=0
Fn16899(m,l0,43,110,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
i:n=1
o=k-n
if o!=0{c=c+n
k=o
goto h
}
goto b
goto b
}
func Fn17065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,c,h,p,q,b,r,s,t,i,u,j,v,k,l,e int32
var w,x,y,z,n,A,f,B,C,D,g,E,F,G,d int32
o=m.G0
c=o-16
m.G0=c
h=Fn17064(m,0,l0,l1,l2,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{d=h
goto b
}
q= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+12)=q
b=Fn17080(m,0,c+12,l2,24126600)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+12)=s
if b==0{goto d
}
t= *_i32(a,uint32(b))
i=t
e:if i==6{goto f
}
if b==0{goto g
}
u= *_i32(a,uint32(b))
j=u
h:if j==4{goto i
}
if b==0{goto j
}
v= *_i32(a,uint32(b))
k=v
k:if k!=3{goto l
}
l=0
e=Fn17069(m,c+12,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn19451(m,b,10930)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{goto m
}
f=Fn18386(m,e,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17071(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f==0{d=l
goto b
}
D= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=D
if l0!=0{goto n
}
o:d=f
b:m.G0=c+16
return d
a:return 0
c:Fn19451(m,b,10930)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn17063(m,g,l0,l1,l2,l3,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=F
goto b
d:i= -1
goto e
f:g=116
goto c
g:j= -1
goto h
i:g=408
goto c
j:k= -1
goto k
l:g=6
goto c
m:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9123975,210,8420843)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=0
Fn17930(m,13,167,n,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=l
goto b
n: *_i32(a,uint32(l0))=f
goto o
}
func Fn17310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,d,n,e,o,p,f,q,r,s,t,u,b,c int32
var g,h,v,i,w,x,y int32
j= *_i32(a,uint32(l0)+8)
if j<l1{goto d
}
e:return l0
d:if 16777216<=l1{goto f
}
e= *_i32(a,uint32(l0)+16)
if e&2!=0{goto g
}
if e&8!=0{goto h
}
t=Fn18721(m,l1,4,9133880,279)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
i:if b==0{goto j
}
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
if g<=0{goto c
}
h=g<<2
if h==0{goto c
}
base.MemoryCopy(m,b,c,h)
c:if c==0{goto b
}
v= *_i32(a,uint32(l0)+8)
i=v<<2
w=int32(*_u8(a,uint32(l0)+16))
if w&8!=0{goto k
}
Fn18831(m,c,i,9133880,207)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b: *_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=b
goto e
f:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9133880,269,8802411)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,3,114,d,d)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
g:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133880,273,8802411)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,3,105,f,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
h:r=Fn18721(m,l1,4,9133880,277)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto i
j:return 0
k:Fn18836(m,c,i,9133880,205)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn17379(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var G,c,b,aA,aB,h,i,bg,H,bh,bi,bj,bk,bl,I,aC int32
var aD,aE,J,bm,aF,aG,bn,K,bo,L,N,aH,bp,bq,br,bs int32
var bt,j,k,bu,O,bv,bw,bx,by,bz,P,aI,aJ,aK,Q,bA int32
var aL,aM,bB,R,bC,S,T,aN,bD,bE,bF,bG,l,r,U,aO int32
var aP,bH,V,bI,d,n,bJ,W,bK,bL,bM,bN,bO,bP,bQ,bR int32
var X,s,Y,t,bS,bT,bU,bV,u,Z,bW,bX,bY,bZ,b0,b1 int32
var aQ,b2,b3,e,o,b4,aa,b5,b6,b7,b8,b9,ca,cb,cc,ab int32
var v,ac,w,cd,ce,cf,cg,x,ad,ch,ci,cj,ck,cl,cm,aR int32
var cn,co,f,p,cp,ae,cq,cr,cs,ct,cu,cv,cw,cx,af,y int32
var ag,z,cy,cz,cA,cB,A,ah,cC,cD,cE,cF,cG,cH,aS,cI int32
var cJ,cK,g,q,cL,ai,cM,cN,cO,cP,cQ,cR,cS,cT,aj,B int32
var ak,C,cU,cV,cW,cX,D,al,cY,cZ,c0,c1,c2,c3 int32
var c4,am,c5,el,c6,em,an,c7,en,c8,eo,c9,da,db,E,dc int64
var ep,dd,de,df,eq,dg,er,ao,dh,es,di,et,dj,dk,ap,dl int64
var eu,dm,ev,aq,dn,ew,do,ex,dp,aT,dq,F,dr,ey,ds,aU int64
var dt,ez,du,eA,ar,dv,eB,dw,eC,dx,dy,aV,dz,as,dA,eD int64
var eE,dB,eF,eG,at,dC,eH,eI,dD,eJ,eK,dE,aW,aX,aY,eL int64
var eM,dF,aZ,dG,eN,eO,dH,eP,dI,eQ,dJ,dK,a0,dL,au,dM int64
var eR,eS,dN,eT,eU,av,dO,eV,eW,dP,eX,eY,dQ,a1,a2,a3 int64
var eZ,e0,dR,a4,dS,e1,e2,dT,e3,dU,e4,dV,dW,a5,dX,aw int64
var dY,e5,e6,dZ,e7,e8,ax,d0,e9,fa,d1,fb,fc,d2,a6,a7 int64
var a8,fd,fe,d3,a9,d4,ff,fg,d5,fh,d6,fi,d7,d8,ba,d9 int64
var ay,ea,fj,fk,eb,fl,fm,az,ec,fn,fo,ed,fp,fq,ee,bb int64
var bc,bd,fr,fs,ef,be,eg,ft,fu,eh,fv,ei,fw,ej,ek,bf int64
if l4<=l2{goto h
}
G=l2
c=l3
b=l4
aA=l1
i:if G<=0{goto j
}
bs=l0+b<<2
bt= *_i32(a,uint32(aA))
dk=0
if b<=0{goto k
}
if 4<=uint32(b){goto l
}
aI=l0
aJ=c
aK=b
dq=dk
m:F=base.I64_extend_i32_u(bt)
Q=0
dr=dq
bA=aK
n:ey=int64(*_u32(a,uint32(aJ+Q)))
ds=ey*F+dr
*_u32(a,uint32(aI+Q))=uint32(ds)
aL=Q+4
aU=int64(uint64(ds)>>32)
aM=bA-1
if aM!=0{Q=aL
dr=aU
bA=aM
goto n
}
if uint32(aK)<4{aV=aU
goto c
}
bB=0
R=bB
bC=bB
dt=aU
o:S=R+(aI+aL)
T=R+(aJ+aL)
ez=int64(*_u32(a,uint32(T)))
du=ez*F+dt
*_u32(a,uint32(S))=uint32(du)
aN=4
eA=int64(*_u32(a,uint32(T+aN)))
ar=32
dv=eA*F+int64(uint64(du)>>(uint(ar)%64))
*_u32(a,uint32(S+aN))=uint32(dv)
bD=8
eB=int64(*_u32(a,uint32(T+bD)))
dw=eB*F+int64(uint64(dv)>>(uint(ar)%64))
*_u32(a,uint32(S+bD))=uint32(dw)
bE=12
eC=int64(*_u32(a,uint32(T+bE)))
dx=eC*F+int64(uint64(dw)>>(uint(ar)%64))
*_u32(a,uint32(S+bE))=uint32(dx)
dy=int64(uint64(dx)>>(uint(ar)%64))
bF=bC+aN
if aM!=bF{R=R+16
bC=bF
dt=dy
goto o
}
aV=dy
c:bG=base.I32_wrap_i64(aV)
p: *_i32(a,uint32(bs))=bG
if G==1{goto a
}
l=G
r=0
q:U=r+bs
aO=4
aP=l0+r
bH=aP+aO
V=r+aA
bI= *_i32(a,uint32(V+aO))
dz=0
if b<=0{goto r
}
if 4<=uint32(b){goto s
}
s=bH
Y=c
t=b
aX=dz
t:aY=base.I64_extend_i32_u(bI)
if t&1!=0{goto u
}
bT=s
bU=Y
aZ=aX
bV=t
v:if t==1{a0=aZ
goto d
}
u=bT
Z=bU
dG=aZ
bW=bV
w:eN=int64(*_u32(a,uint32(u)))
eO=int64(*_u32(a,uint32(Z)))
dH=dG+eN+eO*aY
*_u32(a,uint32(u))=uint32(dH)
bX=4
bY=u+bX
eP=int64(*_u32(a,uint32(bY)))
dI=32
eQ=int64(*_u32(a,uint32(Z+bX)))
dJ=eP+int64(uint64(dH)>>(uint(dI)%64))+eQ*aY
*_u32(a,uint32(bY))=uint32(dJ)
dK=int64(uint64(dJ)>>(uint(dI)%64))
bZ=8
b0=bW-2
if b0!=0{u=u+bZ
Z=Z+bZ
dG=dK
bW=b0
goto w
}
a0=dK
d:b1=base.I32_wrap_i64(a0)
x: *_i32(a,uint32(U+aO))=b1
if l==2{goto a
}
aQ=8
b2=aP+aQ
b3= *_i32(a,uint32(V+aQ))
dL=0
if b<=0{goto y
}
if 4<=uint32(b){goto z
}
v=b2
ac=c
w=b
a2=dL
A:a3=base.I64_extend_i32_u(b3)
if w&1!=0{goto B
}
ce=v
cf=ac
a4=a2
cg=w
C:if w==1{a5=a4
goto e
}
x=ce
ad=cf
dS=a4
ch=cg
D:e1=int64(*_u32(a,uint32(x)))
e2=int64(*_u32(a,uint32(ad)))
dT=dS+e1+e2*a3
*_u32(a,uint32(x))=uint32(dT)
ci=4
cj=x+ci
e3=int64(*_u32(a,uint32(cj)))
dU=32
e4=int64(*_u32(a,uint32(ad+ci)))
dV=e3+int64(uint64(dT)>>(uint(dU)%64))+e4*a3
*_u32(a,uint32(cj))=uint32(dV)
dW=int64(uint64(dV)>>(uint(dU)%64))
ck=8
cl=ch-2
if cl!=0{x=x+ck
ad=ad+ck
dS=dW
ch=cl
goto D
}
a5=dW
e:cm=base.I32_wrap_i64(a5)
E: *_i32(a,uint32(U+aQ))=cm
if uint32(l)<4{goto a
}
aR=12
cn=aP+aR
co= *_i32(a,uint32(V+aR))
dX=0
if b<=0{goto F
}
if 4<=uint32(b){goto G
}
y=cn
ag=c
z=b
a7=dX
H:a8=base.I64_extend_i32_u(co)
if z&1!=0{goto I
}
cz=y
cA=ag
a9=a7
cB=z
J:if z==1{ba=a9
goto f
}
A=cz
ah=cA
d4=a9
cC=cB
K:ff=int64(*_u32(a,uint32(A)))
fg=int64(*_u32(a,uint32(ah)))
d5=d4+ff+fg*a8
*_u32(a,uint32(A))=uint32(d5)
cD=4
cE=A+cD
fh=int64(*_u32(a,uint32(cE)))
d6=32
fi=int64(*_u32(a,uint32(ah+cD)))
d7=fh+int64(uint64(d5)>>(uint(d6)%64))+fi*a8
*_u32(a,uint32(cE))=uint32(d7)
d8=int64(uint64(d7)>>(uint(d6)%64))
cF=8
cG=cC-2
if cG!=0{A=A+cF
ah=ah+cF
d4=d8
cC=cG
goto K
}
ba=d8
f:cH=base.I32_wrap_i64(ba)
L: *_i32(a,uint32(U+aR))=cH
if l==4{goto a
}
aS=16
cI=r+aS
cJ=cI+l0
cK= *_i32(a,uint32(V+aS))
d9=0
if b<=0{goto M
}
if 4<=uint32(b){goto N
}
B=cJ
ak=c
C=b
bc=d9
O:bd=base.I64_extend_i32_u(cK)
if C&1!=0{goto P
}
cV=B
cW=ak
be=bc
cX=C
Q:if C==1{bf=be
goto g
}
D=cV
al=cW
eg=be
cY=cX
R:ft=int64(*_u32(a,uint32(D)))
fu=int64(*_u32(a,uint32(al)))
eh=eg+ft+fu*bd
*_u32(a,uint32(D))=uint32(eh)
cZ=4
c0=D+cZ
fv=int64(*_u32(a,uint32(c0)))
ei=32
fw=int64(*_u32(a,uint32(al+cZ)))
ej=fv+int64(uint64(eh)>>(uint(ei)%64))+fw*bd
*_u32(a,uint32(c0))=uint32(ej)
ek=int64(uint64(ej)>>(uint(ei)%64))
c1=8
c2=cY-2
if c2!=0{D=D+c1
al=al+c1
eg=ek
cY=c2
goto R
}
bf=ek
g:c3=base.I32_wrap_i64(bf)
S: *_i32(a,uint32(U+aS))=c3
if 5<uint32(l){l=l-4
r=cI
goto q
}
a:return
h:G=l4
c=l1
b=l2
aA=l3
goto i
j:aB=0
c4=0
if b<=aB{goto b
}
if 4<=uint32(b){goto T
}
aC=l0
aD=c
aE=b
db=c4
U:E=base.I64_extend_i32_u(aB)
J=0
dc=db
bm=aE
V:ep=int64(*_u32(a,uint32(aD+J)))
dd=ep*E+dc
*_u32(a,uint32(aC+J))=uint32(dd)
aF=J+4
de=int64(uint64(dd)>>32)
aG=bm-1
if aG!=0{J=aF
dc=de
bm=aG
goto V
}
if uint32(aE)<4{goto b
}
bn=0
K=bn
bo=bn
df=de
W:L=K+(aC+aF)
N=K+(aD+aF)
eq=int64(*_u32(a,uint32(N)))
dg=eq*E+df
*_u32(a,uint32(L))=uint32(dg)
aH=4
er=int64(*_u32(a,uint32(N+aH)))
ao=32
dh=er*E+int64(uint64(dg)>>(uint(ao)%64))
*_u32(a,uint32(L+aH))=uint32(dh)
bp=8
es=int64(*_u32(a,uint32(N+bp)))
di=es*E+int64(uint64(dh)>>(uint(ao)%64))
*_u32(a,uint32(L+bp))=uint32(di)
bq=12
et=int64(*_u32(a,uint32(N+bq)))
dj=et*E+int64(uint64(di)>>(uint(ao)%64))
*_u32(a,uint32(L+bq))=uint32(dj)
br=bo+aH
if aG!=br{K=K+16
bo=br
df=int64(uint64(dj)>>(uint(ao)%64))
goto W
}
b:return
T:am=base.I64_extend_i32_u(aB)
h=l0
i=c
bg=b
c5=c4
X:el=int64(*_u32(a,uint32(i)))
c6=el*am+c5
*_u32(a,uint32(h))=uint32(c6)
H=4
em=int64(*_u32(a,uint32(i+H)))
an=32
c7=em*am+int64(uint64(c6)>>(uint(an)%64))
*_u32(a,uint32(h+H))=uint32(c7)
bh=8
en=int64(*_u32(a,uint32(i+bh)))
c8=en*am+int64(uint64(c7)>>(uint(an)%64))
*_u32(a,uint32(h+bh))=uint32(c8)
bi=12
eo=int64(*_u32(a,uint32(i+bi)))
c9=eo*am+int64(uint64(c8)>>(uint(an)%64))
*_u32(a,uint32(h+bi))=uint32(c9)
da=int64(uint64(c9)>>(uint(an)%64))
bj=16
bk=h+bj
bl=i+bj
I=bg-H
if uint32(H)<=uint32(I){h=bk
i=bl
bg=I
c5=da
goto X
}
if I==0{goto b
}
aC=bk
aD=bl
aE=I
db=da
goto U
k:bG=0
goto p
l:ap=base.I64_extend_i32_u(bt)
j=l0
k=c
bu=b
dl=dk
Y:eu=int64(*_u32(a,uint32(k)))
dm=eu*ap+dl
*_u32(a,uint32(j))=uint32(dm)
O=4
ev=int64(*_u32(a,uint32(k+O)))
aq=32
dn=ev*ap+int64(uint64(dm)>>(uint(aq)%64))
*_u32(a,uint32(j+O))=uint32(dn)
bv=8
ew=int64(*_u32(a,uint32(k+bv)))
do=ew*ap+int64(uint64(dn)>>(uint(aq)%64))
*_u32(a,uint32(j+bv))=uint32(do)
bw=12
ex=int64(*_u32(a,uint32(k+bw)))
dp=ex*ap+int64(uint64(do)>>(uint(aq)%64))
*_u32(a,uint32(j+bw))=uint32(dp)
aT=int64(uint64(dp)>>(uint(aq)%64))
bx=16
by=j+bx
bz=k+bx
P=bu-O
if uint32(O)<=uint32(P){j=by
k=bz
bu=P
dl=aT
goto Y
}
if P==0{aV=aT
goto c
}
aI=by
aJ=bz
aK=P
dq=aT
goto m
r:b1=0
goto x
s:as=base.I64_extend_i32_u(bI)
d=bH
n=c
bJ=b
dA=dz
Z:eD=int64(*_u32(a,uint32(d)))
eE=int64(*_u32(a,uint32(n)))
dB=dA+eD+eE*as
*_u32(a,uint32(d))=uint32(dB)
W=4
bK=d+W
eF=int64(*_u32(a,uint32(bK)))
eG=int64(*_u32(a,uint32(n+W)))
at=32
dC=eF+eG*as+int64(uint64(dB)>>(uint(at)%64))
*_u32(a,uint32(bK))=uint32(dC)
bL=8
bM=d+bL
eH=int64(*_u32(a,uint32(bM)))
eI=int64(*_u32(a,uint32(n+bL)))
dD=eH+eI*as+int64(uint64(dC)>>(uint(at)%64))
*_u32(a,uint32(bM))=uint32(dD)
bN=12
bO=d+bN
eJ=int64(*_u32(a,uint32(bO)))
eK=int64(*_u32(a,uint32(n+bN)))
dE=eJ+eK*as+int64(uint64(dD)>>(uint(at)%64))
*_u32(a,uint32(bO))=uint32(dE)
aW=int64(uint64(dE)>>(uint(at)%64))
bP=16
bQ=d+bP
bR=n+bP
X=bJ-W
if uint32(W)<=uint32(X){d=bQ
n=bR
bJ=X
dA=aW
goto Z
}
if X==0{a0=aW
goto d
}
s=bQ
Y=bR
t=X
aX=aW
goto t
u:eL=int64(*_u32(a,uint32(s)))
eM=int64(*_u32(a,uint32(Y)))
dF=aX+eL+eM*aY
*_u32(a,uint32(s))=uint32(dF)
bS=4
bT=s+bS
bU=Y+bS
aZ=int64(uint64(dF)>>32)
bV=t-1
goto v
y:cm=0
goto E
z:au=base.I64_extend_i32_u(b3)
e=b2
o=c
b4=b
dM=dL
aa:eR=int64(*_u32(a,uint32(e)))
eS=int64(*_u32(a,uint32(o)))
dN=dM+eR+eS*au
*_u32(a,uint32(e))=uint32(dN)
aa=4
b5=e+aa
eT=int64(*_u32(a,uint32(b5)))
eU=int64(*_u32(a,uint32(o+aa)))
av=32
dO=eT+eU*au+int64(uint64(dN)>>(uint(av)%64))
*_u32(a,uint32(b5))=uint32(dO)
b6=8
b7=e+b6
eV=int64(*_u32(a,uint32(b7)))
eW=int64(*_u32(a,uint32(o+b6)))
dP=eV+eW*au+int64(uint64(dO)>>(uint(av)%64))
*_u32(a,uint32(b7))=uint32(dP)
b8=12
b9=e+b8
eX=int64(*_u32(a,uint32(b9)))
eY=int64(*_u32(a,uint32(o+b8)))
dQ=eX+eY*au+int64(uint64(dP)>>(uint(av)%64))
*_u32(a,uint32(b9))=uint32(dQ)
a1=int64(uint64(dQ)>>(uint(av)%64))
ca=16
cb=e+ca
cc=o+ca
ab=b4-aa
if uint32(aa)<=uint32(ab){e=cb
o=cc
b4=ab
dM=a1
goto aa
}
if ab==0{a5=a1
goto e
}
v=cb
ac=cc
w=ab
a2=a1
goto A
B:eZ=int64(*_u32(a,uint32(v)))
e0=int64(*_u32(a,uint32(ac)))
dR=a2+eZ+e0*a3
*_u32(a,uint32(v))=uint32(dR)
cd=4
ce=v+cd
cf=ac+cd
a4=int64(uint64(dR)>>32)
cg=w-1
goto C
F:cH=0
goto L
G:aw=base.I64_extend_i32_u(co)
f=cn
p=c
cp=b
dY=dX
ab:e5=int64(*_u32(a,uint32(f)))
e6=int64(*_u32(a,uint32(p)))
dZ=dY+e5+e6*aw
*_u32(a,uint32(f))=uint32(dZ)
ae=4
cq=f+ae
e7=int64(*_u32(a,uint32(cq)))
e8=int64(*_u32(a,uint32(p+ae)))
ax=32
d0=e7+e8*aw+int64(uint64(dZ)>>(uint(ax)%64))
*_u32(a,uint32(cq))=uint32(d0)
cr=8
cs=f+cr
e9=int64(*_u32(a,uint32(cs)))
fa=int64(*_u32(a,uint32(p+cr)))
d1=e9+fa*aw+int64(uint64(d0)>>(uint(ax)%64))
*_u32(a,uint32(cs))=uint32(d1)
ct=12
cu=f+ct
fb=int64(*_u32(a,uint32(cu)))
fc=int64(*_u32(a,uint32(p+ct)))
d2=fb+fc*aw+int64(uint64(d1)>>(uint(ax)%64))
*_u32(a,uint32(cu))=uint32(d2)
a6=int64(uint64(d2)>>(uint(ax)%64))
cv=16
cw=f+cv
cx=p+cv
af=cp-ae
if uint32(ae)<=uint32(af){f=cw
p=cx
cp=af
dY=a6
goto ab
}
if af==0{ba=a6
goto f
}
y=cw
ag=cx
z=af
a7=a6
goto H
I:fd=int64(*_u32(a,uint32(y)))
fe=int64(*_u32(a,uint32(ag)))
d3=a7+fd+fe*a8
*_u32(a,uint32(y))=uint32(d3)
cy=4
cz=y+cy
cA=ag+cy
a9=int64(uint64(d3)>>32)
cB=z-1
goto J
M:c3=0
goto S
N:ay=base.I64_extend_i32_u(cK)
g=cJ
q=c
cL=b
ea=d9
ac:fj=int64(*_u32(a,uint32(g)))
fk=int64(*_u32(a,uint32(q)))
eb=ea+fj+fk*ay
*_u32(a,uint32(g))=uint32(eb)
ai=4
cM=g+ai
fl=int64(*_u32(a,uint32(cM)))
fm=int64(*_u32(a,uint32(q+ai)))
az=32
ec=fl+fm*ay+int64(uint64(eb)>>(uint(az)%64))
*_u32(a,uint32(cM))=uint32(ec)
cN=8
cO=g+cN
fn=int64(*_u32(a,uint32(cO)))
fo=int64(*_u32(a,uint32(q+cN)))
ed=fn+fo*ay+int64(uint64(ec)>>(uint(az)%64))
*_u32(a,uint32(cO))=uint32(ed)
cP=12
cQ=g+cP
fp=int64(*_u32(a,uint32(cQ)))
fq=int64(*_u32(a,uint32(q+cP)))
ee=fp+fq*ay+int64(uint64(ed)>>(uint(az)%64))
*_u32(a,uint32(cQ))=uint32(ee)
bb=int64(uint64(ee)>>(uint(az)%64))
cR=16
cS=g+cR
cT=q+cR
aj=cL-ai
if uint32(ai)<=uint32(aj){g=cS
q=cT
cL=aj
ea=bb
goto ac
}
if aj==0{bf=bb
goto g
}
B=cS
ak=cT
C=aj
bc=bb
goto O
P:fr=int64(*_u32(a,uint32(B)))
fs=int64(*_u32(a,uint32(ak)))
ef=bc+fr+fs*bd
*_u32(a,uint32(B))=uint32(ef)
cU=4
cV=B+cU
cW=ak+cU
be=int64(uint64(ef)>>32)
cX=C-1
goto Q
}
func Fn17473(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,B,p,i,q,j,r,s,t,g,e,C,u,v,k int32
var w,l,x,y,z,f,b,D,c,E,n,o,F,G,H,A int32
h=0
if l0==h{g=h
goto b
}
d=Fn18840(m,l0,9131723,893)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d==0{goto e
}
p=int32(*_u8(a,uint32(d)))
if p==0{g=d
goto b
}
i=d
q=p
f:j=base.I32_extend8_s(q)
if uint32(j-65)<26{goto g
}
r=j
h: *_u8(a,uint32(i))=uint8(r)
s=i+1
t=int32(*_u8(a,uint32(s)))
if t!=0{i=s
q=t
goto f
}
g=d
b:if l1==0{f=h
goto c
}
e=Fn18840(m,l1,9131723,899)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto i
}
v=int32(*_u8(a,uint32(e)))
if v==0{f=e
goto c
}
k=e
w=v
j:l=base.I32_extend8_s(w)
if uint32(l-65)<26{goto k
}
x=l
l: *_u8(a,uint32(k))=uint8(x)
y=k+1
z=int32(*_u8(a,uint32(y)))
if z!=0{k=y
w=z
goto j
}
f=e
c:b=Fn18826(m,12,9131723,904)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto m
}
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=g
c=Fn19438(m,11078)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{goto n
}
o:if c!=0{goto p
}
q: *_i32(a,uint32(b)+8)=c
if c!=0{A=b
goto r
}
n=b
o=f
d:Fn18829(m,g,9131723,914)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn18829(m,o,9131723,915)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18829(m,n,9131723,916)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:A=0
r:return A
a:return 0
g:r=j^32
goto h
i:u=0
n=u
o=u
goto d
k:x=l^32
goto l
m:n=0
o=f
goto d
n: *_i32(a,uint32(c)+20)=11079
goto o
p: *_i32(a,uint32(c)+24)=11076
goto q
}
func Fn17513(m*base.Module,l0 int32)int32{a:=m.M
var k,b,l,n,o,e,p,q,r,s,t,u,v,w,x,y int32
var g,h,i,z,A,B,j,d,C,D,E,F,G,H,I,J int32
var K,f,L,N,O,P,c int32
_,_=D,L
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+48)
if l!=0{goto f
}
g:e=1
p=Fn18588(m,l0,9276512)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{c=e
goto b
}
r=Fn18588(m,l0,9174540)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{c=e
goto b
}
t=Fn18588(m,l0,9328846)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto h
}
v=Fn18588(m,l0,9323131)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{c=e
goto b
}
x=Fn18588(m,l0,9328761)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto i
}
g= *_i32(a,uint32(l0)+8)
if g==0{goto c
}
h= *_i32(a,uint32(g)+92)
if h==0{goto c
}
i=8
z=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,i,0,b+i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<=0{goto c
}
B= *_i32(a,uint32(b)+8)
c=B
b:m.G0=b+16
return c
d:P= *_i32(a,uint32(b)+12)
c=P
goto b
f:n=Fn18602(m,l0,8916676,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
goto g
a:return 0
h:c= -1
goto b
i:c=0
goto b
c:j=0
*_i32(a,uint32(b)+12)=j
d=Fn18625(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto j
}
k:Fn18622(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
j:D=Fn17932(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn17948(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<F{f=j
goto e
}
H=Fn18398(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<H{goto l
}
J=Fn18413(m,d,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{goto m
}
f=5
e: *_i32(a,uint32(b)+12)=f
m:L=Fn17933(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
l:f=1
goto e
}
func Fn17519(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,h,y,z,i,j,k,l,c,b,A,n,B,d int32
var C,o,e,D,E,p,F,G,H,q,f,I,r,J,s,g int32
var K,t,L,N,O,u int32
v= *_i32(a,uint32(l0)+8)
switch v-1{case 0:i=l0
j=24
k=28
goto b
default:case 4:goto d
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9120591,1496,8499094)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,46,155,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:l= *_i32(a,uint32(i)+4)
c= *_i32(a,uint32(l+k))
b= *_i32(a,uint32(l+j))
if b==0{goto e
}
A= *_i32(a,uint32(b))
n=A
f:if n!=0{goto g
}
if l1!=0{goto h
}
u=0
i:return u
d:z= *_i32(a,uint32(l0)+4)
i=z
j=40
k=44
goto b
a:return 0
e:n=0
goto f
g:if b==0{goto j
}
B= *_i32(a,uint32(b))
d=B
k:if d==0{goto l
}
C= *_i32(a,uint32(d)+16)
o=C&983047
m:return base.B2i32(o==65538)
j:d=0
goto k
l:o=0
goto m
h:e= *_i32(a,uint32(l1)+8)
if e<=0{goto n
}
G=Fn18073(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==44{f=8694376
goto c
}
if uint32(e)<17{f=8694485
goto c
}
if uint32(e)<25{goto o
}
q=8694535
p:f=q
c:if c==0{goto q
}
I= *_i32(a,uint32(c))
r=I
r:if c==0{goto s
}
J= *_i32(a,uint32(c)+4)
s=J
t:g=Fn18049(m,r,f,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if g==0{goto u
}
t=0
L=Fn18041(m,b,g,t,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn18028(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=L
goto i
n:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9120591,1511,8499094)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=0
Fn17930(m,46,118,p,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
o:q=8694593
goto p
q:r=0
goto r
s:s=0
goto t
u:return 0
}
func Fn17535(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,v,k,w,x,l,y,z,n,A,B,C,o,f,p,D int32
var g,h,E,e,j,i,F,G,H,b,I,q,r,J,K,L int32
var N,O,P,s,t,u,c int32
d=0
if l1==d{c=d
goto b
}
*_i32(a,uint32(l1))=0
v= *_i32(a,uint32(l0))
k=Fn19065(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
switch k-22{case 0:goto g
case 1:goto h
default:}
if k==1059{goto i
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9133598,590,8598260)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=0
Fn17930(m,46,152,n,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
b:return c
c:p= *_i32(a,uint32(f))
if p==0{goto j
}
D= *_i32(a,uint32(p))
g=D
k:h=Fn19436(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{goto l
}
m: *_i32(a,uint32(l1))=h
if h==0{c=d
goto b
}
if g<=0{c=1
goto b
}
e=0
n:j= *_i32(a,uint32(f))
i=0
if j==i{b=i
goto d
}
if e<0{b=i
goto d
}
F= *_i32(a,uint32(j))
if F<=e{b=i
goto d
}
G= *_i32(a,uint32(j)+4)
H= *_i32(a,uint32(G+e<<2))
b=H
d:I= *_i32(a,uint32(b))
if I!=0{goto e
}
q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(q)+68)
*_i32(a,uint32(q)+68)=r+1
if 0<r{goto o
}
f:O= *_i32(a,uint32(l1))
Fn19451(m,O,221)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s=0
*_i32(a,uint32(l1))=s
return s
i:C= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(C)+4)
if o==0{c=d
goto b
}
f=o+4
goto c
g:B= *_i32(a,uint32(l0)+4)
f=B+16
goto c
h:x= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(x)+4)
if l==0{c=d
goto b
}
f=l+4
goto c
a:return 0
j:g= -1
goto k
l: *_i32(a,uint32(h)+20)=11085
goto m
p:c=t
goto b
e:t=1
u=e+t
if g!=u{e=u
goto n
}
goto p
o:J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(b)+4)
L=Fn19448(m,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto e
}
goto f
goto f
}
func Fn17645(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,b,s,t,u,d,e,v,j,k,w,f,l,x,y int32
var n,z,g,h,A,o,B,p,C,D,E,q,F,i int32
c=0
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+4)
if l1<s{i=c
goto b
}
t=Fn17313(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto d
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9125394,180,9023381)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=0
Fn17930(m,3,524291,q,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=c
b:m.G0=b+16
return i
a:return 0
d:if l1==0{goto c
}
if l1!=1{goto e
}
h=c
f:A= *_i32(a,uint32(l0)+4)
o=(h-A)>>31
*_i32(a,uint32(b)+12)=o
B= *_i32(a,uint32(l0))
p=B+h<<2
C= *_i32(a,uint32(p))
*_i32(a,uint32(p))=C&o
c: *_i32(a,uint32(l0)+4)=l1
i=1
goto b
e:d=c
e=4
g:v= *_i32(a,uint32(l0)+4)
j=31
k=(d-v)>>(uint(j)%32)
*_i32(a,uint32(b)+12)=k
w= *_i32(a,uint32(l0))
f=w+e
l=f-4
x= *_i32(a,uint32(l))
*_i32(a,uint32(l))=x&k
y= *_i32(a,uint32(l0)+4)
n=(d-y+1)>>(uint(j)%32)
*_i32(a,uint32(b)+12)=n
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=n&z
g=d+2
if l1&-2!=g{d=g
e=e+8
goto g
}
if l1&1==0{goto c
}
h=g
goto f
}
func Fn18176(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,v,c,w,x,y,z,A,i,j,B,C,D,f,k,l int32
var n,o,d,g,E,F,G,H,I,J,p,e,K,L,N,O int32
var P,Q,q,R,S,r,s,t,T,U,h,V,u,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
_=Y
b=Fn18146(m,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto g
}
c=Fn17080(m,0,l1,l2,24179272)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto h
}
if l0!=0{goto i
}
j:A= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c)+8)
j= *_i32(a,uint32(c))
B= *_i32(a,uint32(b)+8)
if j|B==0{goto d
}
C= *_i32(a,uint32(b)+16)
if i|C==0{goto d
}
Fn18669(m,b+8,j,A,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=0
if b==f{goto b
}
k=0
*_i32(a,uint32(b)+36)=k
l= *_i32(a,uint32(b)+8)
if l==k{goto b
}
n= *_i32(a,uint32(b)+16)
if n==0{goto b
}
o= *_i32(a,uint32(b)+12)
d=f
g=f
k:E= *_i32(a,uint32(d)+uint32(_consts[95]))
F=Fn17326(m,l,E)
a=m.M
if F!=0{goto c
}
G= *_i32(a,uint32(d)+uint32(_consts[96]))
H=Fn17326(m,n,G)
a=m.M
if H!=0{goto c
}
if o==0{goto l
}
I= *_i32(a,uint32(d)+uint32(_consts[97]))
J=Fn17326(m,o,I)
a=m.M
if J!=0{goto c
}
e=g*28+24243360
e:if e==0{goto b
}
K= *_i32(a,uint32(b)+12)
if K==0{goto m
}
n:N=Fn2675(m,e)
a=m.M
*_i32(a,uint32(b)+36)=N
O=Fn18076(m,e)
a=m.M
*_i32(a,uint32(b)+60)=O
P= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=P+1
b:Q= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=Q+1
d:q=b+8
R= *_i32(a,uint32(c)+12)
Fn18671(m,q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
r= *_i32(a,uint32(c)+16)
if r!=0{goto o
}
p:Fn18829(m,c,9135535,131)
a=m.M
ai=m.ExcPending
if ai==0{aj= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=aj& -61441
ak= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=ak|4096
return b
}
a:return 0
g:return 0
h:Fn18147(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
i:y= *_i32(a,uint32(l0))
Fn18147(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=b
goto j
l:e=d+24243360
goto e
q:e=0
goto e
c:p=d+28
if p!=392{d=p
g=g+1
goto k
}
goto q
m:L=Fn14765(m,e)
a=m.M
*_i32(a,uint32(b)+12)=L
goto n
o:s= *_i32(a,uint32(r)+4)
t= *_i32(a,uint32(s)+4)
if 1<t{goto r
}
if t!=1{goto s
}
T= *_i32(a,uint32(s))
U= *_i32(a,uint32(T))
h=U
f:V= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(V))
W= *_i32(a,uint32(u)+8)
X= *_i32(a,uint32(u))
Y=Fn18675(m,q,W,X,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(aa))
Fn17052(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+16)
ae= *_i32(a,uint32(ad)+4)
Fn17307(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(c)+16)
Fn18829(m,ag,9135535,127)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+16)=0
goto p
r:h= -1
goto f
s:h=0
goto f
}
func Fn18428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,B,b,o,i,c,d,C,j,D,E,F,p,G,q,H int32
var r,I,s,J,t,u,v,e,f,w,x,y,g,k,l,K int32
var z,L,n int32
var N,O,A,P,Q int64
_=L
h=0
B=m.G0
b=B-320
m.G0=b
o=b+144
i=100
base.MemoryFill(m,o,h,i)
base.MemoryFill(m,b+32,h,i)
c=b+256
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+8)=o
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8464472
d=b+12
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=100
*_i32(a,uint32(d)+8)=b+32
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8464455
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+292)=C
N= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+284)=N
O= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+276)=O
j=b+12
*_i32(a,uint32(j)+16)=0
A=0
*_i64(a,uint32(j)+8)=A
*_i64(a,uint32(j))=A
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+312)=D
P= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+304)=P
Q= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+296)=Q
E=Fn18442(m,l0,l1,b+256)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if E==0{n=h
goto a
}
p=b+276
if p==0{goto d
}
G= *_i32(a,uint32(p)+16)
q=base.B2i32(G!= -1)
e:if q!=0{goto f
}
r=b+256
if r==0{goto g
}
I= *_i32(a,uint32(r)+16)
s=base.B2i32(I!= -1)
h:if s==0{goto i
}
J= *_i32(a,uint32(b)+272)
t=b+144
u=1
v=J
j:if uint32(v)<2{goto k
}
e=t
l:if 2<=uint32(l3){goto m
}
if l3==0{z=e
goto n
}
k=l2
l=e
b:K=0
*_u8(a,uint32(k))=uint8(K)
z=l
n:L=Fn37997(m,z)
a=m.M
n=u
a:m.G0=b+320
return n
c:return 0
d:q=0
goto e
f:H= *_i32(a,uint32(b)+292)
t=b+32
u=2
v=H
goto j
g:s=0
goto h
i:n= -2
goto a
k:e=9286501
goto l
m:f=0
o:w=l2+f
x=e+f
y=int32(*_u8(a,uint32(x)))
if y==0{goto p
}
*_u8(a,uint32(w))=uint8(y)
g=f+1
if l3-1!=g{f=g
goto o
}
k=l2+g
l=e+g
goto b
p:k=w
l=x
goto b
}
func Fn18660(m*base.Module,l0 int32)int32{a:=m.M
var b,q,aK,r,aL,T,U,aM,V,c,s,aN,t,aO,W,X int32
var aP,Y,d,u,aQ,v,aR,Z,aa,aS,ab,e,w,aT,x,aU int32
var ac,ad,aV,ae,f,y,aW,z,aX,af,ag,aY,ah,g,A,aZ int32
var B,a0,ai,aj,a1,ak,h,C,a2,D,a3,al,am,a4,an,i int32
var E,a5,F,a6,ao,ap,a7,aq,j,G,a8,H,a9,ar,as,ba int32
var at,k,I,bb,J,bc,au,av,bd,aw,l,K,be,L,bf,ax int32
var ay,bg,az,n,N,bh,O,bi,aA,aB,bj,aC,o,P,bk,Q int32
var bl,aD,aE,bm,aF,p,R,bn,S,bo,aG,aH,bp,aI,aJ int32
b=9368489
q=l0
a:aK=int32(*_i8(a,uint32(b)))
r=Fn18778(m,aK)
a=m.M
aL=int32(*_i8(a,uint32(q)))
T=Fn18778(m,aL)
a=m.M
if r!=T{V=T
goto b
}
U=1
aM=int32(*_u8(a,uint32(b)))
if aM!=0{b=b+U
q=q+U
goto a
}
V=r
b:if r-V==0{goto c
}
c=9406403
s=l0
d:aN=int32(*_i8(a,uint32(c)))
t=Fn18778(m,aN)
a=m.M
aO=int32(*_i8(a,uint32(s)))
W=Fn18778(m,aO)
a=m.M
if t!=W{Y=W
goto e
}
X=1
aP=int32(*_u8(a,uint32(c)))
if aP!=0{c=c+X
s=s+X
goto d
}
Y=t
e:if t-Y==0{goto f
}
d=9375011
u=l0
g:aQ=int32(*_i8(a,uint32(d)))
v=Fn18778(m,aQ)
a=m.M
aR=int32(*_i8(a,uint32(u)))
Z=Fn18778(m,aR)
a=m.M
if v!=Z{ab=Z
goto h
}
aa=1
aS=int32(*_u8(a,uint32(d)))
if aS!=0{d=d+aa
u=u+aa
goto g
}
ab=v
h:if v-ab==0{goto i
}
e=9393785
w=l0
j:aT=int32(*_i8(a,uint32(e)))
x=Fn18778(m,aT)
a=m.M
aU=int32(*_i8(a,uint32(w)))
ac=Fn18778(m,aU)
a=m.M
if x!=ac{ae=ac
goto k
}
ad=1
aV=int32(*_u8(a,uint32(e)))
if aV!=0{e=e+ad
w=w+ad
goto j
}
ae=x
k:if x-ae==0{goto l
}
f=9405887
y=l0
m:aW=int32(*_i8(a,uint32(f)))
z=Fn18778(m,aW)
a=m.M
aX=int32(*_i8(a,uint32(y)))
af=Fn18778(m,aX)
a=m.M
if z!=af{ah=af
goto n
}
ag=1
aY=int32(*_u8(a,uint32(f)))
if aY!=0{f=f+ag
y=y+ag
goto m
}
ah=z
n:if z-ah==0{goto o
}
g=9381638
A=l0
p:aZ=int32(*_i8(a,uint32(g)))
B=Fn18778(m,aZ)
a=m.M
a0=int32(*_i8(a,uint32(A)))
ai=Fn18778(m,a0)
a=m.M
if B!=ai{ak=ai
goto q
}
aj=1
a1=int32(*_u8(a,uint32(g)))
if a1!=0{g=g+aj
A=A+aj
goto p
}
ak=B
q:if B-ak==0{goto r
}
h=9368499
C=l0
s:a2=int32(*_i8(a,uint32(h)))
D=Fn18778(m,a2)
a=m.M
a3=int32(*_i8(a,uint32(C)))
al=Fn18778(m,a3)
a=m.M
if D!=al{an=al
goto t
}
am=1
a4=int32(*_u8(a,uint32(h)))
if a4!=0{h=h+am
C=C+am
goto s
}
an=D
t:if D-an==0{goto u
}
i=9406413
E=l0
v:a5=int32(*_i8(a,uint32(i)))
F=Fn18778(m,a5)
a=m.M
a6=int32(*_i8(a,uint32(E)))
ao=Fn18778(m,a6)
a=m.M
if F!=ao{aq=ao
goto w
}
ap=1
a7=int32(*_u8(a,uint32(i)))
if a7!=0{i=i+ap
E=E+ap
goto v
}
aq=F
w:if F-aq==0{goto x
}
j=9375021
G=l0
y:a8=int32(*_i8(a,uint32(j)))
H=Fn18778(m,a8)
a=m.M
a9=int32(*_i8(a,uint32(G)))
ar=Fn18778(m,a9)
a=m.M
if H!=ar{at=ar
goto z
}
as=1
ba=int32(*_u8(a,uint32(j)))
if ba!=0{j=j+as
G=G+as
goto y
}
at=H
z:if H-at==0{goto A
}
k=9393795
I=l0
B:bb=int32(*_i8(a,uint32(k)))
J=Fn18778(m,bb)
a=m.M
bc=int32(*_i8(a,uint32(I)))
au=Fn18778(m,bc)
a=m.M
if J!=au{aw=au
goto C
}
av=1
bd=int32(*_u8(a,uint32(k)))
if bd!=0{k=k+av
I=I+av
goto B
}
aw=J
C:if J-aw==0{goto D
}
l=9405897
K=l0
E:be=int32(*_i8(a,uint32(l)))
L=Fn18778(m,be)
a=m.M
bf=int32(*_i8(a,uint32(K)))
ax=Fn18778(m,bf)
a=m.M
if L!=ax{az=ax
goto F
}
ay=1
bg=int32(*_u8(a,uint32(l)))
if bg!=0{l=l+ay
K=K+ay
goto E
}
az=L
F:if L-az==0{goto G
}
n=9429152
N=l0
H:bh=int32(*_i8(a,uint32(n)))
O=Fn18778(m,bh)
a=m.M
bi=int32(*_i8(a,uint32(N)))
aA=Fn18778(m,bi)
a=m.M
if O!=aA{aC=aA
goto I
}
aB=1
bj=int32(*_u8(a,uint32(n)))
if bj!=0{n=n+aB
N=N+aB
goto H
}
aC=O
I:if O-aC==0{goto J
}
o=9394306
P=l0
K:bk=int32(*_i8(a,uint32(o)))
Q=Fn18778(m,bk)
a=m.M
bl=int32(*_i8(a,uint32(P)))
aD=Fn18778(m,bl)
a=m.M
if Q!=aD{aF=aD
goto L
}
aE=1
bm=int32(*_u8(a,uint32(o)))
if bm!=0{o=o+aE
P=P+aE
goto K
}
aF=Q
L:if Q-aF==0{goto M
}
p=9376529
R=l0
N:bn=int32(*_i8(a,uint32(p)))
S=Fn18778(m,bn)
a=m.M
bo=int32(*_i8(a,uint32(R)))
aG=Fn18778(m,bo)
a=m.M
if S!=aG{aI=aG
goto O
}
aH=1
bp=int32(*_u8(a,uint32(p)))
if bp!=0{p=p+aH
R=R+aH
goto N
}
aI=S
O:if S-aI!=0{goto P
}
aJ=24243724
Q:return aJ
c:return 24243360
f:return 24243388
i:return 24243416
l:return 24243444
o:return 24243472
r:return 24243500
u:return 24243528
x:return 24243556
A:return 24243584
D:return 24243612
G:return 24243640
J:return 24243668
M:return 24243696
P:aJ=0
goto Q
}
func Fn18873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,c,j,k,b,l,n,e,o,p,q,r,s,t,u,v int32
var f,d,w,g,x,y,h int32
i=m.G0
c=i-16
m.G0=c
j= *_i32(a,uint32(l0)+20)
if j==0{goto a
}
if l3!=0{goto d
}
e:b=Fn18827(m,20,9122434,380)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if b==0{goto a
}
*_i32(a,uint32(b)+8)=l3
n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+20)=b
e= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=e+l3
if l3==0{goto f
}
*_i32(a,uint32(b)+4)=e
o=Fn18856(m,l0,l3,c+8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{goto a
}
q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=q+l3
r= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=r+l3
g:if l2==0{goto c
}
s=Fn18856(m,l0,l2,c+12)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto a
}
u= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=u+l2
v= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=v+l2
f= *_i32(a,uint32(c)+12)
if f==0{goto c
}
if l2==0{goto c
}
base.MemoryCopy(m,f,l1,l2)
c:d= *_i32(a,uint32(l0)+20)
if d==0{goto a
}
w= *_i32(a,uint32(d))
if w==0{goto a
}
g=1
x=Fn18858(m,l0,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{h=g
goto h
}
a:h=0
h:m.G0=c+16
return h
d:k=int32(*_u8(a,uint32(l0)+24))
if k&1!=0{goto a
}
goto e
b:return 0
f: *_i32(a,uint32(b)+4)=0
goto g
}
func Fn18901(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,l,n,e,o,p,q,r,s,b,f,d,g,t,h,i int32
var u,v,j,w,x,y,k,z int32
c= *_i32(a,uint32(l0)+8)
if c==0{goto c
}
p= *_i32(a,uint32(l0)+4)
switch p-1{case 0:goto d
case 1:goto e
default:}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9123201,244,8479096)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=0
Fn17930(m,15,124,k,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123201,237,8479096)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
e:b= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(l2){goto f
}
if l2==b{goto b
}
d=l2+c
g=b-l2
g:t=int32(*_u8(a,uint32(d)))
if t==0{goto h
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,15,126,j,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
d:q= *_i32(a,uint32(l0)+12)
r=Fn18905(m,l1,l2,c,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return r
f:f=l2-b
if f!=0{goto i
}
j:if b!=0{goto k
}
l:return 1
i:base.MemoryFill(m,l1+b,int32(0),f)
goto j
k:base.MemoryCopy(m,l1,c,b)
goto l
b:if l2!=0{goto m
}
n:return 1
h:h=1
i=g-h
if i!=0{d=d+h
g=i
goto g
}
goto b
m:base.MemoryCopy(m,l1,c,l2)
goto n
}
func Fn19315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,k,b,h,l,i,n,o,d,p,e,q,r,s,f,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,j,G,H,I int32
var J,K,c int32
g=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=g
h= *_i32(a,uint32(l1)+12)
l= *_i32(a,uint32(h)+88)
if l&61440!=4096{d=5
goto c
}
i= *_i32(a,uint32(h)+68)
if i==0{d= -1
goto c
}
n=Fn17060(m,i,24342612,b+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
d=16
c:p= *_i32(a,uint32(l1)+12)
e=Fn19340(m,p,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e<=0{goto e
}
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(w))
y=Fn19055(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(b)+12)
C=Fn17072(m,l0,y,d,A,B,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto f
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9128779,164,8973084)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=0
Fn17930(m,4,524301,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+8)
Fn17052(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+12)
Fn18831(m,J,e,9128779,166)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=0
b:m.G0=b+16
return c
d:c=0
goto b
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128779,157,8973084)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,4,524301,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+8)
Fn17052(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=f
goto b
f:c=1
goto b
}
func Fn19742(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,x,o,p,y,z,q,A,B,C,c,r,b,D,s,t int32
var f,E,F,G,H,g,h,I,u,e,J,d,K,L,N,i int32
var j,k,l,O,P,v,Q,R,S,w int32
if l0!=0{goto g
}
h:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9126157,431,8797362)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q=0
Fn17930(m,34,125,q,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
b:return w
c:r= -1
i:b=Fn19948(m,c,48,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b<0{goto d
}
if l2!=0{goto d
}
s=524301
t=453
f=0
if c==f{goto j
}
E= *_i32(a,uint32(c))
F=Fn19452(m,E)
a=m.M
if b<0{g=f
goto e
}
if F<=b{g=f
goto e
}
G= *_i32(a,uint32(c))
H=Fn19453(m,G,b)
a=m.M
g=H
e:h=g
k:if h==0{goto l
}
I= *_i32(a,uint32(h)+4)
u=I
m:e=Fn17050(m,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if e==0{goto n
}
d=Fn17099(m,24349032)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if d==0{goto o
}
*_i32(a,uint32(d))=1
*_i32(a,uint32(d)+4)=e
L=Fn19448(m,l1,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{r=b
goto i
}
i=d
j=0
k=524303
l=460
f:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9126157,l,8797362)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=0
Fn17930(m,34,k,v,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn19549(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17052(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
p:C= *_i32(a,uint32(p)+16)
c=C
goto c
q:B= *_i32(a,uint32(o)+40)
c=B
goto c
g:n=1
x=int32(*_u8(a,uint32(l0)))
if x&n!=0{w=n
goto b
}
o= *_i32(a,uint32(l0)+8)
if o!=0{goto q
}
p= *_i32(a,uint32(l0)+12)
if p!=0{goto p
}
goto h
a:return 0
d:w=int32(uint32(b)>>31)
goto b
j:h=0
goto k
l:u=0
goto m
n:i=0
j=e
k=s
l=t
goto f
o:i=0
j=e
k=s
l=t
goto f
}
func Fn19797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,w,c,f,g,x,y,z,h,i,j,o,p,q,k,r int32
var l,e,A,B,s,C,t,n,D,E,u,F,G,v,H,I int32
var J,K,L,b int32
d=0
w=m.G0
c=w-16
m.G0=c
f= *_i32(a,uint32(l0)+8)
if f==d{b=d
goto a
}
g= *_i32(a,uint32(l0))
if g==0{b=d
goto a
}
if 0<l1{goto f
}
n=Fn17029(m,c+12,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if 0<=n{goto g
}
d:b= -1
a:m.G0=c+16
return b
f:x= *_i32(a,uint32(l0)+4)
if l1!=x{b=d
goto a
}
if l1==22{goto h
}
if l5!=g{b=d
goto a
}
h=0
if l5==h{l=h
goto e
}
i=f
j=l4
o=l5
i:p=int32(*_u8(a,uint32(i)))
q=int32(*_u8(a,uint32(j)))
if p==q{goto j
}
l=p-q
e:e=base.B2i32(l==0)
k:if l6==0{b=e
goto a
}
if e<=0{b=e
goto a
}
A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l0))
s=Fn18841(m,A,B,9127126,841)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(l6))=s
if s!=0{goto l
}
t= -1
m:b=t
goto a
h:y=m.T0[l2].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,g,l4,l5,l3)
a=m.M
z=m.ExcPending
if z==0{e=y
goto k
}
b:return 0
j:k=1
r=o-k
if r!=0{i=i+k
j=j+k
o=r
goto i
}
l=h
goto e
l:t=e
goto m
c:K= *_i32(a,uint32(c)+12)
Fn18829(m,K,9127126,864)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
b=u
goto a
g:E= *_i32(a,uint32(c)+12)
u=m.T0[l2].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,E,n,l4,l5,l3)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if l6==0{goto c
}
if u<=0{goto c
}
G= *_i32(a,uint32(c)+12)
v=Fn18841(m,G,n,9127126,858)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(l6))=v
if v!=0{goto c
}
I= *_i32(a,uint32(c)+12)
Fn18829(m,I,9127126,860)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto d
goto d
}
func Fn20573(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,c,e,l,f,h,i,n,t,o,g,p,q,u,v int32
var w,x,j,y,r,z,A,k,B,C,D,E,b int32
d=0
s=m.G0
c=s-16
m.G0=c
if l0==d{b=d
goto b
}
e=1
if l1==0{b=e
goto b
}
l= *_i32(a,uint32(l1))
if l==0{b=e
goto b
}
f=l1
h=l
i=d
n=d
c:t=Fn37990(m,8872313,h)
a=m.M
if t!=0{goto d
}
if i!=0{goto e
}
o=f
g=f
f:p=f+20
q= *_i32(a,uint32(p))
if q!=0{f=p
h=q
i=o
n=g
goto c
}
if g==0{b=e
goto b
}
u=Fn18900(m,g,c+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto g
}
r= *_i32(a,uint32(c)+12)
if uint32(r-33)<=4294967263{goto h
}
*_u8(a,uint32(l0+120))=uint8(r)
b=e
b:m.G0=c+16
return b
e:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9109330,75,8673582)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c))=h
Fn17930(m,57,252,9040380,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=0
goto b
d:o=i
g=n
goto f
a:return 0
g:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9120355,192,8567769)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn17930(m,57,103,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=j
goto b
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9120355,192,8567769)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
Fn17930(m,57,218,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=k
goto b
}
func Fn21028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,r,h,j,s,e,t,k,l,u,f,n,v,w,i int32
var o,p,g,x,q,y,z,A,B,C,D,E,b,F int32
var G,H,I,J,K,L int64
c=0
d= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l2)+260)
h= *_i32(a,uint32(r)+12)
j= *_i32(a,uint32(l2))
s=m.G0
e=s-16
m.G0=e
if j==c{goto c
}
t= *_i32(a,uint32(j)+4)
k=t
d:l=h-1454
if uint32(l)<=2{goto e
}
f=0
f:if f==0{b=c
goto a
}
n=h-1454
if 2<uint32(n){b=c
goto a
}
v= *_i32(a,uint32(f)+12)
if l1!=v+22{b=c
goto a
}
G= *_i64(a,uint32(d))
w= *_i32(a,uint32(n<<2)+uint32(_consts[99]))
i= *_i32(a,uint32(w))
H= *_i64(a,uint32(i))
o=8
I= *_i64(a,uint32(d+o))
J= *_i64(a,uint32(i+o))
p=14
K= *_i64(a,uint32(d+p))
L= *_i64(a,uint32(i+p))
if G^H|(I^J)|(K^L)!=0{b=c
goto a
}
g=Fn20906(m,k,l2+4,h)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if g==0{b=c
goto a
}
q=22
y=Fn20912(m,d+q,l1-q,g)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
Fn17929(m,9123640,258,9170844)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(f))
*_i32(a,uint32(e))=C
Fn17930(m,57,141,9271840,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn20907(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
b=c
a:m.G0=e+16
if b!=0{goto h
}
i:return b
c:k=0
goto d
e:u= *_i32(a,uint32(l<<2)+uint32(_consts[98]))
f=u
goto f
b:return 0
g:b=g
goto a
h:F= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=F+l1
goto i
}
func Fn21037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,r,h,j,s,e,t,k,l,u,f,n,v,w,i int32
var o,p,g,x,q,y,z,A,B,C,D,E,b,F int32
var G,H,I,J,K,L int64
c=0
d= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l2)+260)
h= *_i32(a,uint32(r)+12)
j= *_i32(a,uint32(l2))
s=m.G0
e=s-16
m.G0=e
if j==c{goto c
}
t= *_i32(a,uint32(j)+4)
k=t
d:l=h-1457
if uint32(l)<=2{goto e
}
f=0
f:if f==0{b=c
goto a
}
n=h-1457
if 2<uint32(n){b=c
goto a
}
v= *_i32(a,uint32(f)+52)
if l1!=v+22{b=c
goto a
}
G= *_i64(a,uint32(d))
w= *_i32(a,uint32(n<<2)+uint32(_consts[101]))
i= *_i32(a,uint32(w))
H= *_i64(a,uint32(i))
o=8
I= *_i64(a,uint32(d+o))
J= *_i64(a,uint32(i+o))
p=14
K= *_i64(a,uint32(d+p))
L= *_i64(a,uint32(i+p))
if G^H|(I^J)|(K^L)!=0{b=c
goto a
}
g=Fn20669(m,k,l2+4,h)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if g==0{b=c
goto a
}
q=22
y=Fn20646(m,g,d+q,l1-q)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
Fn17929(m,9123696,131,9170867)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(f))
*_i32(a,uint32(e))=C
Fn17930(m,57,141,9271840,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn20671(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
b=c
a:m.G0=e+16
if b!=0{goto h
}
i:return b
c:k=0
goto d
e:u= *_i32(a,uint32(l<<2)+uint32(_consts[100]))
f=u
goto f
b:return 0
g:b=g
goto a
h:F= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=F+l1
goto i
}
func Fn21054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,q,b,g,r,h,s,t,c,d,u,e,l,v,w,f int32
var n,x,o,y,i,z,A,B,C,j int32
var D,E,F,G,H,I,p,J,K int64
k=0
q=m.G0
b=q-144
m.G0=b
g=Fn18405(m,l5,9286560,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if g==0{j=k
goto b
}
h=Fn18401(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18407(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h==0{j=k
goto b
}
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8498039
d=b+12
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l4
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8547355
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=u
D= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=D
E= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=E
e=b+12
l=9420218
v=Fn37997(m,l)
a=m.M
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=v
*_i32(a,uint32(e)+8)=l
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8464842
w= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=w
F= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=F
G= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=G
f=b+12
n=0
if l6==n{o=n
goto c
}
x=Fn37997(m,l6)
a=m.M
o=x
c: *_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=o
*_i32(a,uint32(f)+8)=l6
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8594220
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=y
H= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=I
i=b+12
*_i32(a,uint32(i)+16)=0
p=0
*_i64(a,uint32(i)+8)=p
*_i64(a,uint32(i))=p
z= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=z
J= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=J
K= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=K
A=Fn18403(m,h,l0,20,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18402(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=A
b:m.G0=b+144
return j
a:return 0
}
func Fn21629(m*base.Module,l0 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,u,v,w,x,e int32
var f,d,g,y,z,h,A,i,B,C,D,E,F,G,H,I int32
var J,K,L,N,O int32
var c int64
j= *_i32(a,uint32(l0))
b=Fn18827(m,40,9130811,75)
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
u= *_i32(a,uint32(l0)+32)
v= *_i32(a,uint32(l0)+36)
w=Fn20074(m,u,v,b+32,b+36)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
e=4
f=b+e
d=l0+e
g= *_i32(a,uint32(d)+4)
if g!=0{goto e
}
h=0
f: *_i32(a,uint32(f)+4)=h
A= *_i32(a,uint32(d))
*_i32(a,uint32(f))=A
i=1
g:if i!=0{B=int32(*_u8(a,uint32(l0)+28))
*_u8(a,uint32(b)+28)=uint8(B)
return b
}
b:C= *_i32(a,uint32(b))
Fn20067(m,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(b)+16)
Fn18831(m,E,F,9130811,98)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(b)+24)
Fn18831(m,H,I,9130811,99)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+32)
L= *_i32(a,uint32(b)+36)
Fn18831(m,K,L,9130811,100)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+36)=0
c=0
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=C
Fn18829(m,b,9130811,88)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
e:y=Fn17989(m,g)
a=m.M
if y!=0{z= *_i32(a,uint32(d)+4)
h=z
goto f
}
i=0
goto g
}
func Fn21695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,o,b,p,i,c,q,r,s,t,u,v,w,x,y,d int32
var z,j,k,A,e,B,C,D,E,F,l,G,H,f,g,I int32
var J,n int32
h=0
o=m.G0
b=o-80
m.G0=b
p= *_i32(a,uint32(l0)+76)
if p!=0{goto c
}
i=9364157
d:c=Fn18701(m,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+28)
if uint32(l3)<uint32(r){goto e
}
w= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
d=Fn18708(m,9286569,w,x,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{goto f
}
j=int32(*_u16(a,uint32(c)))
k=8
A=j<<(uint(k)%32)|int32(uint32(j)>>(uint(k)%32))
*_u16(a,uint32(b)+14)=uint16(A)
e=0
B= *_i32(a,uint32(c)+16)
C=Fn18706(m,d,b+16,B,e,e,24482764,b+14,2,8806148,l2,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{f=d
g=e
goto b
}
E= *_i32(a,uint32(c)+28)
F= *_i32(a,uint32(c)+16)
l=0
G=Fn18707(m,d,l1,E,b+16,F,24482764,b+14,2,8806122,l,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=d
g=base.B2i32(G!=0)
b:Fn18832(m,b+16,64)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18402(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=g
g:m.G0=b+80
return n
c:i=9368451
goto d
a:return 0
e:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9126375,342,8890862)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=l3
Fn17930(m,57,230,8439366,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=0
g=h
goto b
f:n=h
goto g
}
func Fn21879(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,e,f,l,g,n,h,i,t,b,o,p,q,u,v int32
var w,j,x,y,k,z,r,A,B,C,D,E,c int32
d=0
s=m.G0
e=s-16
m.G0=e
if l0==d{c=d
goto a
}
f=1
if l1==0{c=f
goto a
}
l= *_i32(a,uint32(l1))
if l==0{c=f
goto a
}
g=l1
n=d
h=l
i=d
c:t=Fn37990(m,8438167,h)
a=m.M
if t!=0{goto d
}
if i!=0{goto e
}
b=g
o=g
f:p=g+20
q= *_i32(a,uint32(p))
if q!=0{g=p
n=b
h=q
i=o
goto c
}
if b==0{c=f
goto a
}
u= *_i32(a,uint32(b)+4)
if u!=5{goto g
}
y= *_i32(a,uint32(b)+12)
k=Fn18826(m,y,9121663,429)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l0)+8)=k
if k==0{goto h
}
r= *_i32(a,uint32(b)+12)
if r!=0{goto i
}
j:B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=B
c=f
a:m.G0=e+16
return c
e:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn17929(m,9109628,310,8675851)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(e))=h
Fn17930(m,57,252,9040380,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=0
goto a
d:b=n
o=i
goto f
g:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn17929(m,9121663,426,8711828)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
j=0
Fn17930(m,57,524550,j,j)
a=m.M
x=m.ExcPending
if x==0{c=j
goto a
}
b:return 0
h:c=0
goto a
i:A= *_i32(a,uint32(b)+8)
base.MemoryCopy(m,k,A,r)
goto j
}
func Fn22102(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,i,k,j,f,d,e,q,r,s,l,t,u,v,b int32
var c,n,o,w,x,y,z,A,B,C,D,g int32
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
w= *_i32(a,uint32(l0)+16)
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
Fn17929(m,9109053,l,8675145)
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
l=129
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
l=105
goto f
a:return 0
e:if c==0{goto c
}
z= *_i32(a,uint32(l0+8))
A=Fn18081(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn18897(m,c,A)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto c
}
g=0
goto b
}
func Fn22173(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,l,t,g,u,v,h,w,x,c,i,y,z,A,B int32
var n,o,C,D,E,F,G,H,I,J,K,L,N,j,p,O int32
var P,d,Q,q,r,s,e,R,S,k int32
_,_,_,_=u,y,D,K
f=0
b= *_i32(a,uint32(l0)+140)
l= *_i32(a,uint32(l0)+4)
if l==f{goto e
}
t= *_i32(a,uint32(l)+4)
g=t
f:u=Fn17932(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= *_i32(a,uint32(l1))
if h==0{c=f
goto c
}
w= *_i32(a,uint32(h)+4)
if w!=4{c=f
goto c
}
x= *_i32(a,uint32(h)+8)
c=x
c:i= *_i32(a,uint32(l1)+12)
if i==0{goto g
}
A= *_i32(a,uint32(i)+4)
if A==4{goto h
}
i:D=Fn17933(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(l1))
H=Fn20070(m,b,F,G,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
return 0
e:g=0
goto f
a:return 0
b:j= *_i32(a,uint32(b))
if j!=0{goto j
}
k:R=Fn22142(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=R
d:return k
g:y=Fn17935(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
l:Fn17981(m,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17935(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn20071(m,b,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:B= *_i32(a,uint32(i)+8)
if c!=0{goto m
}
n=8496992
n:o=Fn18003(m,g,B,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{goto l
}
goto i
m:n=c
goto n
j:p=0
O=Fn22143(m,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{k=p
goto d
}
d=Fn18082(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d<=0{k=p
goto d
}
*_i32(a,uint32(b)+12)=d
if 32<uint32(d){goto o
}
q=55
p: *_i32(a,uint32(l0)+132)=q
r=256
s=d<<3& -64
if uint32(r)<=uint32(s){goto q
}
e=s
r: *_i32(a,uint32(l0)+64)=e
*_i32(a,uint32(l0)+80)=int32(uint32(e)>>4)
*_i32(a,uint32(l0)+72)=int32(uint32(e)>>3)
goto k
o:q=111
goto p
q:e=r
goto r
}
func Fn22184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,e,f,t,u,i,v,w,q,x,y,z,k,g,l,d int32
var n,r,o,A,B,C,D,E,F,p,G,H,I,J,h,K int32
var L,s,j,N,O,b int32
c=0
e= *_i32(a,uint32(l0))
if l3==c{goto d
}
if l4==0{goto d
}
f=0
t=Fn22183(m,l0,f,l3,l4,f,f,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{b=c
goto b
}
i=0
v=Fn22183(m,l0,1,l3,l4,i,i,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=c
goto b
}
d:q=l0+16
x= *_i32(a,uint32(l0)+12)
y=Fn18462(m,e,q,x,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto c
}
k=l0+80
l=l1
n=l2
o=k
g=l
d=n
r=o
e:A= *_i32(a,uint32(l0)+12)
B=Fn18463(m,e,r,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto c
}
D= *_i32(a,uint32(l0)+12)
if uint32(D)<uint32(d){goto f
}
I=Fn18464(m,e,k,0,64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{b=c
goto b
}
if d!=0{goto g
}
h:h=0
K=Fn22183(m,l0,h,l3,l4,h,h,h,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto c
}
s=1
if l4==0{b=s
goto b
}
j=0
N=Fn22183(m,l0,1,l3,l4,j,j,j,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{b=s
goto b
}
c:b=0
b:return b
a:return 0
f:E=Fn18464(m,e,g,0,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{b=c
goto b
}
p= *_i32(a,uint32(l0)+12)
G=Fn18462(m,e,q,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{l=g+p
n=d-p
o=g
g=l
d=n
r=o
goto e
}
b=c
goto b
g:base.MemoryCopy(m,g,k,d)
goto h
}
func Fn22931(m*base.Module,l0 int32)int32{a:=m.M
var g,r,f,b,s,t,u,v,h,i,w,x,y,j,z,k int32
var A,B,d,C,D,E,F,l,G,n,H,o,p,e,I,q int32
var c int32
g=0
r=m.G0
f=r-16
m.G0=f
b= *_i32(a,uint32(l0))
s= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(s)+20)
if t!=0{c=g
goto a
}
u=int32(*_u8(a,uint32(l0)+219))
if u!=0{c=g
goto a
}
v= *_i32(a,uint32(b))
h=0
i=Fn23053(m,v,h,b,f+12,h,542)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if i!=0{goto c
}
y= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(f)+12)
*_i32(a,uint32(y)+20)=j
z= *_i32(a,uint32(b)+100)
k=0
A=Fn22935(m,j,z,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A!=7{c=g
goto a
}
d=1
C=int32(*_u8(a,uint32(b)+87))
if C!=0{c=d
goto a
}
D=int32(*_u8(a,uint32(b)+88))
if D!=0{c=d
goto a
}
E=1
*_u8(a,uint32(b)+87)=uint8(E)
F= *_i32(a,uint32(b)+200)
if 0<F{goto d
}
e:l=0
*_u16(a,uint32(b)+308)=uint16(l)
G= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=G+1
n= *_i32(a,uint32(b)+268)
if n==l{c=d
goto a
}
Fn22913(m,n,8402340,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
o= *_i32(a,uint32(b)+268)
*_i32(a,uint32(o)+12)=7
p= *_i32(a,uint32(o)+168)
if p==0{c=d
goto a
}
e=p
f: *_i32(a,uint32(e)+12)=7
I= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=I+1
q= *_i32(a,uint32(e)+168)
if q!=0{e=q
goto f
}
c=d
a:m.G0=f+16
return c
b:return 0
c:Fn22913(m,l0,8592531,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l0)+12)=i
c=1
goto a
d: *_i32(a,uint32(b)+296)=1
goto e
}
func Fn23124(m*base.Module,l0 int32){a:=m.M
var n,o,p,b,f,q,r,s,g,d,h,i,j,k,t,u int32
var v,l,w,e,x,y,z,A,B,C,D,E,F,G int32
var c int64
_,_=B,D
n=m.G0
o=m.G4
if n-o<65536{goto b
}
p=m.G0
b=p-32
m.G0=b
f= *_i32(a,uint32(l0)+12)
if 0<=f{goto c
}
d:e= *_i32(a,uint32(l0)+28)
if e!=0{goto e
}
f: *_i32(a,uint32(l0)+48)=0
c=0
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
m.G0=b+32
return
b:base.Wasm_trap_unreachable()
for{}
c:q= *(*int32)(unsafe.Add(a,_consts[102]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto g
}
h: *_i32(a,uint32(l0)+12)= -1
goto d
a:return
g:g= *_i32(a,uint32(l0)+32)
d= *(*int32)(unsafe.Add(a,_consts[42]))
h= *(*int32)(unsafe.Add(a,_consts[103]))
if h==0{goto i
}
j=h
j:if uint32(d)<=76{goto k
}
k=0
l:t=int32(*_u16(a,uint32(k<<1)+uint32(_consts[104])))
u= *_i32(a,uint32(j)+20)
v=Fn37851(m,t+26781896,u)
a=m.M
*_i32(a,uint32(b+16))=v
if g!=0{goto m
}
l=9844351
n: *_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=8903133
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=42509
Fn22847(m,4106,8633691,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:i=28255024
*(*int32)(unsafe.Add(a,_consts[103]))=i
j=i
goto j
k:k=d
goto l
m:l=g
goto n
e:x= *(*int32)(unsafe.Add(a,_consts[105]))
if x!=0{goto o
}
p:F= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
o:y= *(*int32)(unsafe.Add(a,_consts[107]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=E-1
goto p
}
func Fn23150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,l,n,e,o,p,b,f,q,r,s,g,t,h,i int32
var j,c,u int32
_=r
d=l1
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
e= *_i32(a,uint32(l0)+24)
o=int32(*_u8(a,uint32(l0)+16))
if o!=0{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[111]))
g=m.T0[s].(func(*base.Module,int32,int32)int32)(m,e,511)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
if g<0{goto e
}
*_u8(a,uint32(l0)+16)=uint8(d)
j=g
f:c=j
a:u=m.G0
m.G0=u+32
return c
b:base.Wasm_trap_unreachable()
for{}
c: *_u8(a,uint32(l0)+16)=uint8(d)
p=m.G0
b=p-48
m.G0=b
f=Fn14097(m,e,b+44,28254700,28254704,1)
a=m.M
if f== -1{goto g
}
q= *(*int32)(unsafe.Add(a,_consts[110]))
r=Fn37759(m,f,q,0)
a=m.M
h:m.G0=b+48
c=0
goto a
g: *(*int32)(unsafe.Add(a,_consts[42]))=44
goto h
d:return 0
e:h= *(*int32)(unsafe.Add(a,_consts[42]))
switch h-2{case 0,4,8,18,25,44,71:j=5
goto f
default:case 61:i=3
goto i
}
i=3850
i: *_i32(a,uint32(l0)+20)=h
c=i
goto a
}
func Fn23184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var q,z,A,r,B,s,C,t int64
var u,j,D,c,v,w,k,d,x,l,e,n,f,g,o,h int32
var p,i,b,y int32
q=l3+base.I64_extend_i32_s(l2)
z= *_i64(a,uint32(l0)+16)
if q<=z{goto c
}
y=522
d:return y
c:if l3!=0{goto e
}
f:u=l0+12
r=0
g:j= *_i32(a,uint32(u))
if j==0{goto h
}
B=int64(*_i32(a,uint32(l0)+4))
s=r+B
if s<=l3{u=j
r=s
goto g
}
c=j
b:v= *_i32(a,uint32(l0)+4)
C=base.I64_rem_s(l3,base.I64_extend_i32_s(v))
w=base.I32_wrap_i64(C)
k=v-w
if l2<k{goto i
}
d=k
j:if d!=0{goto k
}
l:x=0
l=l2-k
if l<x{b=c
goto a
}
e= *_i32(a,uint32(c))
if l==0{b=e
goto a
}
if e==0{b=e
goto a
}
n=l1+d
f=l
g=e
m:o= *_i32(a,uint32(l0)+4)
if f<o{goto n
}
h=o
o:if h!=0{goto p
}
q:p=f-o
if p<0{b=g
goto a
}
i= *_i32(a,uint32(g))
if p==0{b=i
goto a
}
if i!=0{n=n+h
f=p
g=i
goto m
}
b=i
a: *_i32(a,uint32(l0)+40)=b
if b!=0{goto r
}
t=0
s: *_i64(a,uint32(l0)+32)=t
y=x
goto d
t:D= *_i32(a,uint32(l0)+40)
c=D
goto b
e:A= *_i64(a,uint32(l0)+32)
if A==l3{goto t
}
goto f
h:c=0
goto b
i:d=l2
goto j
k:base.MemoryCopy(m,l1,c+w+4,d)
goto l
n:h=f
goto o
p:base.MemoryCopy(m,n,g+4,h)
goto q
r:t=q
goto s
}
func Fn23188(m*base.Module,l0 int32)int32{a:=m.M
var g,w,c,b,h,x,i,y,j,k,l,z,n,o,f,p int32
var A,B,C,D,q,E,F,G,H,r,I,s,d,J,t,e int32
var u,v,K,L int64
g=0
w=m.G0
c=w-16
m.G0=c
b= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+12)=g
h= *_i32(a,uint32(b)+232)
if h==g{goto c
}
x= *_i32(a,uint32(l0)+24)
i=Fn23189(m,h,x,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i!=0{e=i
goto b
}
j= *_i32(a,uint32(c)+12)
if j==0{goto c
}
k= *_i32(a,uint32(b)+232)
l= *_i32(a,uint32(k)+8)
z= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(b)+168)
o=int32(*_u16(a,uint32(k)+66))
f=(o<<16|o)&130560
if n<f{goto d
}
p=f
e:A= *_i32(a,uint32(l))
B= *_i32(a,uint32(A)+8)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int64)int32)(m,l,z,p,base.I64_extend_i32_u(f|24)*base.I64_extend_i32_u(j-1)+56)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
f:J= *_i32(a,uint32(l0)+24)
if J!=1{e=d
goto b
}
if d!=0{goto g
}
t= *_i32(a,uint32(l0)+4)
K= *_i64(a,uint32(t)+32)
*_i64(a,uint32(b)+120)=K
L= *_i64(a,uint32(t)+24)
*_i64(a,uint32(b)+112)=L
e=0
b:m.G0=c+16
return e
c:q= *_i32(a,uint32(b)+64)
E= *_i32(a,uint32(l0)+4)
u= *_i64(a,uint32(b)+168)
F= *_i32(a,uint32(l0)+24)
G= *_i32(a,uint32(q))
H= *_i32(a,uint32(G)+8)
r=m.T0[H].(func(*base.Module,int32,int32,int32,int64)int32)(m,q,E,base.I32_wrap_i64(u),u*base.I64_extend_i32_u(F-1))
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if r!=522{goto h
}
s=0
i:d=s
goto f
a:return 0
d:p=n
goto e
h:s=r
goto i
g:v= -1
*_i64(a,uint32(b)+120)=v
*_i64(a,uint32(b)+112)=v
e=d
goto b
}
func Fn23217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,c,h,o,i,p,e,b,q,r,s,j,d,t,u,f int32
var v,w,x,k,y,l,g int32
n=m.G0
c=n-16
m.G0=c
h= *_i32(a,uint32(l0))
o= *_i32(a,uint32(h)+220)
i=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,l1,c+12,l3)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if i==0{goto c
}
*_i32(a,uint32(l2))=0
g=i
b:m.G0=c+16
return g
a:return 0
c:e= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(e)+8)
q= *_i32(a,uint32(b)+4)
if q==l1{goto d
}
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+52)=l0
*_i32(a,uint32(b)+4)=l1
s= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+56)=s
if l1==1{goto e
}
j=0
f: *_u8(a,uint32(b)+9)=uint8(j)
d=e
g: *_i32(a,uint32(l2))=b
t= *_i32(a,uint32(d)+32)
if 2<=t{goto h
}
l=0
*_u8(a,uint32(b))=uint8(l)
g=l
goto b
d:r= *_i32(a,uint32(b)+72)
d=r
goto g
e:j=100
goto f
h:u=int32(*_u8(a,uint32(d)+28))
if u&32!=0{goto i
}
Fn22906(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j: *_i32(a,uint32(l2))=0
*_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=75689
*_i32(a,uint32(c))=8713303
k=11
Fn22847(m,k,9158234,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=k
goto b
i:f= *_i32(a,uint32(d)+20)
v= *_i32(a,uint32(f)+144)
*_i32(a,uint32(f)+144)=d
*_i32(a,uint32(d)+16)=v
w= *_i32(a,uint32(f)+128)
*_i32(a,uint32(f)+128)=w-1
goto j
}
func Fn23219(m*base.Module,l0 int32)int32{a:=m.M
var q,b,g,h,r,c,s,i,d,t,u,v,j,w,x,k int32
var y,z,e,l,A,n,B,C,D,f,o,E,F,p int32
q=m.G0
b=q-16
m.G0=b
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+52)
r=int32(*_u8(a,uint32(l0)))
if r!=0{goto c
}
c=Fn23221(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=c
if c!=0{p=c
goto d
}
e:i=int32(*_u16(a,uint32(l0)+24))
if i!=0{goto f
}
g:B=int32(*_u8(a,uint32(l0)+8))
if B==0{goto h
}
b:F= *_i32(a,uint32(b)+12)
p=F
d:m.G0=b+16
return p
c: *_i32(a,uint32(b)+12)=0
goto e
a:return 0
f:d=0
i:t= *_i32(a,uint32(l0)+56)
u=int32(*_u16(a,uint32(l0)+26))
v= *_i32(a,uint32(l0)+64)
j=v+d
w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(j+1)))
k=t+u&(w<<8|x)
Fn23222(m,l0,l0,k,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l0)+8))
if z==0{goto j
}
k:n=d+2
if i<<1!=n{d=n
goto i
}
goto g
j:e= *_i32(a,uint32(k))
l=8
Fn23220(m,h,int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(e,l),5,g,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto k
h:C= *_i32(a,uint32(l0)+56)
D=int32(*_u8(a,uint32(l0)+9))
f= *_i32(a,uint32(C+D)+8)
o=8
Fn23220(m,h,int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(f,o),5,g,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn23582(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,e,f,j,s,k,g,t,l,b,u,v,w,x int32
var n,y,o,z,p,q,d,A,r int32
h= *_i32(a,uint32(l0)+120)
if h!=0{goto c
}
c=l0
d:i= *_i32(a,uint32(c)+272)
e= *_i32(a,uint32(c)+224)
if 0<e{goto e
}
f:g=Fn22861(m,i,base.I64_extend_i32_s(e<<2+4))
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if g!=0{goto g
}
b= *_i32(a,uint32(c))
u=int32(*_u8(a,uint32(b)+87))
if u!=0{goto a
}
v=int32(*_u8(a,uint32(b)+88))
if v!=0{goto a
}
w=1
*_u8(a,uint32(b)+87)=uint8(w)
x= *_i32(a,uint32(b)+200)
if 0<x{goto h
}
i:n=0
*_u16(a,uint32(b)+308)=uint16(n)
y= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=y+1
o= *_i32(a,uint32(b)+268)
if o==n{goto a
}
Fn22913(m,o,8402340,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
p= *_i32(a,uint32(b)+268)
*_i32(a,uint32(p)+12)=7
q= *_i32(a,uint32(p)+168)
if q==0{goto a
}
d=q
j: *_i32(a,uint32(d)+12)=7
A= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=A+1
r= *_i32(a,uint32(d)+168)
if r!=0{d=r
goto j
}
a:return
c:c=h
goto d
e:f=i
j=e
k:s= *_i32(a,uint32(f))
if l1==s{goto a
}
k=j-1
if k!=0{f=f+4
j=k
goto k
}
goto f
b:return
g: *_i32(a,uint32(c)+272)=g
l= *_i32(a,uint32(c)+224)
*_i32(a,uint32(c)+224)=l+1
*_i32(a,uint32(g+l<<2))=l1
return
h: *_i32(a,uint32(b)+296)=1
goto i
}
func Fn23611(m*base.Module,l0 int32){a:=m.M
var y,q,z,c,r,g,s,A,h,b,t,d,e,i,j,B int32
var f,u,C,v,k,l,n,o,p,D,E,w,x int32
var F,G int64
y=int32(*_u8(a,uint32(l0)+85))
if y==0{}else{q= *_i32(a,uint32(l0)+20)
if q<=0{}else{z= *_i32(a,uint32(l0)+16)
c=z+4
r=q+1
for{g= *_i32(a,uint32(c))
if g!=0{s= *_i32(a,uint32(g)+4)
A= *_i32(a,uint32(g))
*_i32(a,uint32(s)+4)=A
h=1
b= *_i32(a,uint32(s))
t=0
F=int64(*_u8(a,uint32(c+4)))
G= *_i64(a,uint32(l0)+32)
d=base.I32_wrap_i64(F|G&56)
e=d&7
if e==h{i=0
k=i
l=i
n=h
o=t
p=i
}else{j=0
B=int32(*_u8(a,uint32(b)+12))
if B!=0{k=j
l=j
n=h
o=t
p=j
}else{if d&8!=0{f=3
}else{f=2
}
if d&16!=0{u=12
}else{u=f<<2
}
C=base.B2i32(2<uint32(e))
if 2<uint32(e){v=f
}else{v=0
}
k=f
l=u|v
n=0
o=C
p=base.B2i32(e==4)
}
}
*_u8(a,uint32(b)+11)=uint8(l)
*_u8(a,uint32(b)+10)=uint8(k)
*_u8(a,uint32(b)+9)=uint8(p)
*_u8(a,uint32(b)+8)=uint8(o)
*_u8(a,uint32(b)+7)=uint8(n)
D=int32(*_u8(a,uint32(b)+21))
E=base.B2i32(d&32==0)|D&254
*_u8(a,uint32(b)+21)=uint8(E)
}else{}
w=1
x=r-w
if uint32(w)<uint32(x){c=c+16
r=x
continue
}
break
break
}
}
}
return
}
func Fn23656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,c,f,o,g,h,p,i,q,r,e,s,t,u,v int32
var w,j,k,x,y,z,A,B,C,D,l,E,F,d int32
n=m.G0
b=n-32
m.G0=b
c= *_i32(a,uint32(l1)+12)
f=int32(*_u8(a,uint32(c)))
if f==176{goto d
}
g=f
e:h=g&255
if h!=177{goto f
}
i=c
g:q= *_i32(a,uint32(i)+20)
r= *_i32(a,uint32(q))
e=r
h:s=int32(*_u8(a,uint32(l1)+5))
if s&16==0{goto c
}
t= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(t)+87))
if u!=0{goto c
}
v= *_i32(a,uint32(l1)+20)
w= *_i32(a,uint32(v)+20)
j= *_i32(a,uint32(w))
if j==e{goto i
}
k=1
x= *_i32(a,uint32(l0)+40)
if x!=0{d=k
goto a
}
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=j
Fn22913(m,l0,9102292,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
d=k
a:m.G0=b+32
return d
d:o=int32(*_u8(a,uint32(c)+2))
g=o
goto e
f:if h!=139{e=1
goto h
}
p= *_i32(a,uint32(c)+20)
i=p
goto g
c:if e==1{goto j
}
z=int32(*_u8(a,uint32(c)+5))
if z&16!=0{goto k
}
Fn22913(m,l0,9045603,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
l:d=1
goto a
i:d=0
goto a
b:return 0
j:d=0
goto a
k:A= *_i32(a,uint32(l0)+40)
if A!=0{goto l
}
B= *_i32(a,uint32(c)+20)
C= *_i32(a,uint32(B)+20)
D= *_i32(a,uint32(C))
l=1
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=D
Fn22913(m,l0,9102292,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=l
goto a
}
func Fn23701(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,f,d,e,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,g int32
_,_=q,x
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-32
m.G0=b
if l1==0{goto a
}
c=l1
e:k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(c)+4)
if k&l!=0{goto a
}
f=int32(*_u8(a,uint32(c)))
if f!=44{goto f
}
B= *_i32(a,uint32(c)+16)
Fn23701(m,l0,B)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
g= *_i32(a,uint32(c)+12)
if g!=0{c=g
goto e
}
a:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
f:if f!=54{goto a
}
d= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(c)+16)
n=int32(*_u8(a,uint32(e)))
if n!=168{goto c
}
o= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=15580
*_i32(a,uint32(b)+8)=15581
*_i32(a,uint32(b)+4)=o
p=1
*_u16(a,uint32(b)+24)=uint16(p)
if d!=0{goto g
}
h:Fn23733(m,l0,e,d,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c:u=int32(*_u8(a,uint32(d)))
if u!=168{goto a
}
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=15580
*_i32(a,uint32(b)+8)=15581
*_i32(a,uint32(b)+4)=v
w=1
*_u16(a,uint32(b)+24)=uint16(w)
x=Fn23462(m,b+4,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z=int32(*_u16(a,uint32(b)+24))
if z==0{goto a
}
Fn23733(m,l0,d,e,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
g:q=Fn23462(m,b+4,d)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s=int32(*_u16(a,uint32(b)+24))
if s==0{goto c
}
goto h
b:return
}
func Fn23740(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var c,p,B,C,q,r,s,D,l,h,E,F,t,G,d,u int32
var i,H,I,J,K,j,v,w,k,e,L,x,f,y,N,g int32
var O,n,P,Q,R,z,A,o,b int32
var S int64
c=0
p= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l1)+16)
if p!=B{b=c
goto a
}
C=int32(*_u8(a,uint32(l0)+12))
if C&130==0{b=c
goto a
}
q=int32(*_u8(a,uint32(l1)+12))
if q&88==0{goto f
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+4)
if s&3==0{b=c
goto a
}
D= *_i32(a,uint32(r)+36)
if D!=p{b=c
goto a
}
if q&24==0{goto f
}
if s&2!=0{b=c
goto a
}
f:S= *_i64(a,uint32(l0)+32)
if S&l2!=0{b=c
goto a
}
l= *_i32(a,uint32(l0)+24)
if l<0{b=c
goto a
}
h= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E)+4)
t=int32(*_i8(a,uint32(F+l*12)+5))
G= *_i32(a,uint32(h)+12)
d=Fn23572(m,G)
a=m.M
u= *_i32(a,uint32(h)+16)
if u!=0{goto j
}
H=int32(*_u8(a,uint32(h)+5))
if H&16!=0{goto k
}
if d!=0{k=d
goto d
}
e=1
b:if e==0{b=c
goto a
}
L= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(L)+8)
if x!=0{goto l
}
m:o=1
g:b=o
a:return b
c:e=base.B2i32(66<t)
goto b
d:if k<66{goto n
}
if k!=66{goto c
}
e=base.B2i32(t==66)
goto b
h:if i<65{goto o
}
w=i
p:k=w|64
goto d
j:i=Fn23572(m,u)
a=m.M
if d<65{goto h
}
if i<65{goto h
}
if 66<uint32(d){goto c
}
if 66<uint32(i){goto c
}
e=1
goto b
k:I= *_i32(a,uint32(h)+20)
J= *_i32(a,uint32(I)+20)
K= *_i32(a,uint32(J)+8)
j=Fn23572(m,K)
a=m.M
if d<65{goto i
}
if j<65{goto i
}
if 66<uint32(d){goto c
}
if 66<uint32(j){goto c
}
e=1
goto b
i:if j<65{goto q
}
v=j
r:k=v|64
goto d
q:v=d
goto r
o:w=d
goto p
n:e=1
goto b
l:f=x
s:y=int32(*_u16(a,uint32(f)+50))
if y==0{goto e
}
N= *_i32(a,uint32(f)+4)
g=0
t:O=int32(*_i16(a,uint32(g+N)))
if O==l{goto u
}
z=g+2
if y<<1!=z{g=z
goto t
}
e:A= *_i32(a,uint32(f)+20)
if A!=0{f=A
goto s
}
goto m
u:n=0
if g==n{o=n
goto g
}
P=int32(*_u8(a,uint32(f)+55))
if P&128==0{goto e
}
Q= *_i32(a,uint32(f)+8)
R=int32(*_i16(a,uint32(Q+g+2)))
if R<=20{goto e
}
o=n
goto g
}
func Fn23937(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,t,B,C,D,E,c,o,p,q,u,d,j,g,i,e int32
var v,k,b,f,h,r,l,w,x,F,G int32
var s,y,z,A int64
n=0
t= *_i32(a,uint32(l0)+8)
B=int32(*_i16(a,uint32(t)+16))
if n<=B{goto d
}
E= *_i32(a,uint32(t)+8)
c=E
e:if c!=0{goto f
}
g:return
d:C=Fn23012(m,l0,0)
a=m.M
D=m.ExcPending
if D==0{c=C
goto e
}
return
f:s= *_i64(a,uint32(c)+16)
if uint64(s)<2{goto c
}
o=1
p= *_i32(a,uint32(c)+4)
q=p+o
u=int32(*_u8(a,uint32(q)))
if u==44{w=o
z=1
goto h
}
d=o
j=0
g=u
i=n
e=n
a:if g!=92{goto i
}
k=d+1
b=j
f=e
b:h=k+1
y=base.I64_extend_i32_u(h)
if uint64(s)<=uint64(y){goto c
}
r=base.B2i32(b!=0)
l=int32(*_u8(a,uint32(h+p)))
if l!=44{d=h
j=b
g=l
i=r
e=f
goto a
}
if b!=0{d=h
j=b
g=l
i=r
e=f
goto a
}
if f!=0{d=h
j=b
g=l
i=r
e=f
goto a
}
w=h
z=y
h:A=s-z
*_i64(a,uint32(c)+16)=A
x=base.I32_wrap_i64(A)-1
if x!=0{goto j
}
k:F= *_i32(a,uint32(c)+16)
G=0
*_u8(a,uint32(p+F))=uint8(G)
goto g
c: *_i64(a,uint32(c)+16)=1
return
l:if i!=0{k=d
b=1
f=e
goto b
}
v=g&223
k=d
b=0
f=e+base.B2i32(v==91)-base.B2i32(v==93)
goto b
i:if g!=34{goto l
}
k=d
b=(i^ -1)&1
f=e
goto b
j:base.MemoryCopy(m,q,w+q,x)
goto k
}
func Fn24138(m*base.Module,l0 int32){a:=m.M
var am,b,an,ao,ap,d,A,o,B,C,D,p,E,h,F,j int32
var G,q,H,I,r,k,J,K,L,N,O,P,aq,Q,e,c int32
var s,R,S,T,U,f,t,V,W,X,u,Y,i,Z,l,aa int32
var v,ab,ac,w,n,ad,ae,af,ag,ah,ai,ar,aj,g,as,x int32
var y,ak,z,al int32
var at,au int64
am=m.G0
b=am-16
m.G0=b
an= *_i32(a,uint32(l0)+20)
ao= *_i32(a,uint32(l0)+16)
ap= *_i32(a,uint32(l0)+24)
d=an+(ao+ap)
A= *_i32(a,uint32(l0))
if uint32(A)<=uint32(d){*_i32(a,uint32(l0)+16)=0
}else{o=int32(*_i8(a,uint32(d)))
if 0<=o{*_i64(a,uint32(b))=base.I64_extend_i32_u(o)&255
e=1
}else{B=255
C=o&B
D=int32(*_i8(a,uint32(d)+1))
p=D&B
if 0<=D{*_i64(a,uint32(b))=base.I64_extend_i32_u(C<<7&16256|p)
e=2
}else{E=int32(*_i8(a,uint32(d)+2))
h=(E&127|C<<14)&2080895
if 0<=E{*_i64(a,uint32(b))=base.I64_extend_i32_u(h|p<<7&16256)
e=3
}else{F=int32(*_i8(a,uint32(d)+3))
j=(p<<14|F&127)&2080895
if 0<=F{*_i64(a,uint32(b))=base.I64_extend_i32_u(j|h<<7)
e=4
}else{G=int32(*_u8(a,uint32(d)+4))
q=G|h<<14
H=base.I32_extend8_s(G)
if 0<=H{*_i64(a,uint32(b))=base.I64_extend_i32_u(q|j<<7)|base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
e=5
}else{I=int32(*_i8(a,uint32(d)+5))
r=I&255|j<<14
k=j|h<<7
if 0<=I{*_i64(a,uint32(b))=base.I64_extend_i32_u(r|q<<7&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
e=6
}else{J=int32(*_i8(a,uint32(d)+6))
K=J&255|q<<14
if 0<=J{L=7
*_i64(a,uint32(b))=base.I64_extend_i32_u(K&-266354561|r<<(uint(L)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
e=L
}else{N=int32(*_i8(a,uint32(d)+7))
O=N&255|r<<14
P=K&2080895
if 0<=N{*_i64(a,uint32(b))=base.I64_extend_i32_u(O&-266354561|P<<7)|base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
e=8
}else{aq=int32(*_u8(a,uint32(d)+8))
Q=15
*_i64(a,uint32(b))=base.I64_extend_i32_u(O<<8&532709120|(aq|P<<(uint(Q)%32)))|base.I64_extend_i32_u(int32(uint32(H)>>3)&Q|k<<4)<<32
e=9
}
}
}
}
}
}
}
}
at= *_i64(a,uint32(l0)+8)
au= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+8)=at+au
c=e+d
s=int32(*_u8(a,uint32(c)))
R=base.I32_extend8_s(s)
if R<0{S=int32(*_i8(a,uint32(c)+1))
T=S&255
if 0<=S{x=s<<7&16256|T
y=2
}else{U=int32(*_i8(a,uint32(c)+2))
if 0<=U{x=T<<7&16256|s<<14&2080768|U
y=3
}else{f=b+8
t=int32(*_i8(a,uint32(c)))
if 0<=t{*_i64(a,uint32(f))=base.I64_extend_i32_u(t)&255
g=1
}else{V=255
W=t&V
X=int32(*_i8(a,uint32(c)+1))
u=X&V
if 0<=X{*_i64(a,uint32(f))=base.I64_extend_i32_u(W<<7&16256|u)
g=2
}else{Y=int32(*_i8(a,uint32(c)+2))
i=(Y&127|W<<14)&2080895
if 0<=Y{*_i64(a,uint32(f))=base.I64_extend_i32_u(i|u<<7&16256)
g=3
}else{Z=int32(*_i8(a,uint32(c)+3))
l=(u<<14|Z&127)&2080895
if 0<=Z{*_i64(a,uint32(f))=base.I64_extend_i32_u(l|i<<7)
g=4
}else{aa=int32(*_u8(a,uint32(c)+4))
v=aa|i<<14
ab=base.I32_extend8_s(aa)
if 0<=ab{*_i64(a,uint32(f))=base.I64_extend_i32_u(v|l<<7)|base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
g=5
}else{ac=int32(*_i8(a,uint32(c)+5))
w=ac&255|l<<14
n=l|i<<7
if 0<=ac{*_i64(a,uint32(f))=base.I64_extend_i32_u(w|v<<7&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
g=6
}else{ad=int32(*_i8(a,uint32(c)+6))
ae=ad&255|v<<14
if 0<=ad{af=7
*_i64(a,uint32(f))=base.I64_extend_i32_u(ae&-266354561|w<<(uint(af)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
g=af
}else{ag=int32(*_i8(a,uint32(c)+7))
ah=ag&255|w<<14
ai=ae&2080895
if 0<=ag{*_i64(a,uint32(f))=base.I64_extend_i32_u(ah&-266354561|ai<<7)|base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
g=8
}else{ar=int32(*_u8(a,uint32(c)+8))
aj=15
*_i64(a,uint32(f))=base.I64_extend_i32_u(ah<<8&532709120|(ar|ai<<(uint(aj)%32)))|base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|n<<4)<<32
g=9
}
}
}
}
}
}
}
}
as= *_i32(a,uint32(b)+8)
x=as&2147483647
y=g
}
}
*_i32(a,uint32(l0)+24)=y
z=int32(uint32(x)>>1)
}else{ak=1
*_i32(a,uint32(l0)+24)=ak
z=int32(uint32(R&254)>>(uint(ak)%32))
}
*_i32(a,uint32(l0)+20)=z
if uint32(z+c)<=uint32(A){al=c
}else{al=0
}
*_i32(a,uint32(l0)+16)=al
}
m.G0=b+16
return
}
func Fn24147(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,y,j,z,k,A,l,B,e,n,o,C,p,D int64
var E,d,q,F,G,c,r,s,b,t,f,u,g,v,w,H int32
var x int32
h=0
E= *_i32(a,uint32(l0))
d= *_i32(a,uint32(E)+20)
q=Fn24021(m,d,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if q!=0{goto c
}
*_i64(a,uint32(l2))=0
G= *_i32(a,uint32(d))
c= *_i32(a,uint32(G)+16)
if l1<0{goto d
}
if c<=l1{goto e
}
H= *_i32(a,uint32(d)+24)
D= *_i64(a,uint32(H+l1<<3))
*_i64(a,uint32(l2))=D
a:x=0
f:return x
b:return 0
c:x=q
goto f
d:if c<=0{goto a
}
r=c&3
s= *_i32(a,uint32(d)+24)
if uint32(c)<4{goto g
}
b=s
i=h
t=0
h:y= *_i64(a,uint32(b))
j=y+i
*_i64(a,uint32(l2))=j
z= *_i64(a,uint32(b+8))
k=z+j
*_i64(a,uint32(l2))=k
A= *_i64(a,uint32(b+16))
l=A+k
*_i64(a,uint32(l2))=l
B= *_i64(a,uint32(b+24))
e=B+l
*_i64(a,uint32(l2))=e
f=t+4
if c&2147483644!=f{b=b+32
i=e
t=f
goto h
}
if r==0{goto a
}
n=e
u=f
i:g=s+u<<3
v=r
o=n
j:C= *_i64(a,uint32(g))
p=C+o
*_i64(a,uint32(l2))=p
w=v-1
if w!=0{g=g+8
v=w
o=p
goto j
}
goto a
g:n=h
u=0
goto i
e:return 25
}
func Fn24185(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,c,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
_,_,_,_,_,_=k,n,v,x,F,H
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:L=m.G0
m.G0=L+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+144)
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+128)
if c!=0{goto g
}
h:B= *(*int32)(unsafe.Add(a,_consts[105]))
if B!=0{goto i
}
j:J= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[J].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
e:g= *(*int32)(unsafe.Add(a,_consts[105]))
if g!=0{goto k
}
l:p= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto f
k:h= *(*int32)(unsafe.Add(a,_consts[107]))
i=m.T0[h].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j==0{k=28166848
l= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=l-i
n=28166884
o= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=o-1
goto l
}
a:return
g:r= *(*int32)(unsafe.Add(a,_consts[105]))
if r!=0{goto m
}
n:z= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto h
m:s= *(*int32)(unsafe.Add(a,_consts[107]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=28166848
w= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=y-1
goto n
i:C= *(*int32)(unsafe.Add(a,_consts[107]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=I-1
goto j
}
func Fn24352(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,l,b,c,e,n,o,p,f,g,q,r,s,h,i,t int32
var u,v,w,x,j,y,z,k,A,B int32
d=0
l=m.G0
b=l-432
m.G0=b
c= *_i32(a,uint32(l0)+8)
*_u16(a,uint32(c)+258)=uint16(d)
*_u8(a,uint32(c)+210)=uint8(d)
e= *_i32(a,uint32(c)+160)
if e== -1{goto a
}
n= *_i32(a,uint32(l1)+16)
o= *_i32(a,uint32(n)+36)
p=int32(*_u8(a,uint32(o)+9))
if p&8!=0{goto a
}
f=128
*_i32(a,uint32(b)+300)=f
g=b+304
base.MemoryFill(m,g,int32(0),f)
q=Fn14026(m,e,g,b+300)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto d
}
x= *_i32(a,uint32(b)+300)
j=Fn24365(m,b+304,x,c+210,c+258)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if j==0{goto a
}
z=int32(*_u8(a,uint32(l1)+1075))
if z&64==0{goto a
}
k= *_i32(a,uint32(l1)+2064)
if k!=0{goto e
}
c: *_i32(a,uint32(b))=j
Fn24489(m,l1,9099950,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a:m.G0=b+432
return
b:return
d:s=int32(*_u8(a,uint32(l1)+1075))
if s&64==0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[42]))
i= *_i32(a,uint32(l1)+2064)
if i!=0{goto f
}
g:u=Fn25408(m,h,b+32,256)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(b)+20)=u
*_i32(a,uint32(b)+16)=h
Fn24489(m,l1,8631145,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
f:t= *_i32(a,uint32(i)+4)
if t<=0{goto a
}
goto g
e:A= *_i32(a,uint32(k)+4)
if A<=0{goto a
}
goto c
goto c
}
func Fn24526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,n,b,i,o,p,q,f,g,h,j,c,r,s,t,u int32
var v,w,x,k,l,y,d int32
e=0
n=m.G0
b=n-32
m.G0=b
if l0==e{d=e
goto a
}
if l1<0{d=e
goto a
}
if l1!=0{f=l1
goto e
}
i=Fn37997(m,l0)
a=m.M
if i!=0{f=i
goto e
}
o= *(*int32)(unsafe.Add(a,_consts[112]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,9844351)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
d=p
a:m.G0=b+32
return d
e:if 268435455<uint32(f){d=e
goto a
}
g=b+16
*_i32(a,uint32(g)+12)=f*3+1
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
h=l0
j=f
f:c=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(b)+15)=uint8(c)
if uint32((c-48)&255)<10{goto b
}
if uint32((c&-33-65)&255)<26{goto b
}
if uint32(c-45)<2{goto b
}
if c==126{goto b
}
if c!=95{goto g
}
b:r=Fn25394(m,b+16,b+15,1)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r==0{goto d
}
d=e
goto a
c:return 0
h:y= *_i32(a,uint32(b+16))
d=y
goto a
d:k=1
l=j-k
if l!=0{h=h+k
j=l
goto f
}
goto h
g:t=37
*_u8(a,uint32(b)+12)=uint8(t)
u=int32(*_u8(a,uint32(c&15)+uint32(_consts[113])))
*_u8(a,uint32(b)+14)=uint8(u)
v=int32(*_u8(a,uint32(int32(uint32(c&240)>>4))+uint32(_consts[113])))
*_u8(a,uint32(b)+13)=uint8(v)
w=Fn25394(m,b+16,b+12,3)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if w!=0{d=e
goto a
}
goto d
goto d
}
func Fn24665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,p,d,e,q,r,s,h,t,i,u,v,w,x,y,j int32
var c,b,k,l,z,A,B,C,D,n,E,f,o,F,G,H int32
var I int32
g=0
p=m.G0
d=p-16
m.G0=d
*_i32(a,uint32(d)+12)=g
if l2==g{goto e
}
if l0!=0{goto f
}
s= *_i32(a,uint32(l2))
h=s
g:if l1!=0{goto h
}
t= *_i32(a,uint32(l2)+4)
i=t
i:u= *_i32(a,uint32(l2)+8)
v= *_i32(a,uint32(l2)+12)
w= *_i32(a,uint32(l2)+16)
x=Fn24663(m,h,i,u,v,w,l3,d+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=x
j:c= *_i32(a,uint32(l4))
b= *_i32(a,uint32(d)+12)
if c!=b{goto k
}
if b==0{goto b
}
E= *_i32(a,uint32(b)+20)
f=E
l:if f!=0{goto m
}
c:F= *_i32(a,uint32(b)+28)
Fn25406(m,b,F+36)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=d+16
return j
e:e=0
q=Fn24663(m,l0,l1,e,e,e,l3,d+12)
a=m.M
r=m.ExcPending
if r==0{j=q
goto j
}
a:return 0
f:h=l0
goto g
h:i=l1
goto i
k:if c==0{goto d
}
*_i32(a,uint32(l4))=0
k= *_i32(a,uint32(c)+20)
if k!=0{goto n
}
o:z= *_i32(a,uint32(c)+28)
Fn25406(m,c,z+36)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d: *_i32(a,uint32(l4))=b
if b==0{goto b
}
D= *_i32(a,uint32(b)+20)
n=D+1
*_i32(a,uint32(b)+20)=n
f=n
goto l
n:l=k-1
*_i32(a,uint32(c)+20)=l
if l!=0{goto d
}
goto o
m:o=f-1
*_i32(a,uint32(b)+20)=o
if o!=0{goto b
}
goto c
goto c
}
func Fn24829(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,c,l,n,o,p,f,q,e,r,s,t,u int32
var g,h,v,w,x,y,z,A,B,C,D,E,F,G,H,d int32
_=F
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
b=k-16
m.G0=b
c=Fn24524(m,l0,8398663)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto e
}
n= *_i32(a,uint32(c))
if n!=0{goto f
}
p= *_i32(a,uint32(l0)+1952)
f=Fn24527(m,p,0,b+12,b+8,4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!=0{d=f
goto b
}
e= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(b)+8)
s=Fn37982(m,e,0,r)
a=m.M
if s!=0{goto g
}
g=0
h=Fn14064(m,e,67108864,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=w
x= *_i32(a,uint32(c)+4)
y= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+8)=h
A= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=A
if h!= -1{goto c
}
B= *_i32(a,uint32(l0)+2164)
if B&65536!=0{goto c
}
C=int32(*_u8(a,uint32(c)+12))
if C!=0{goto c
}
D= *_i32(a,uint32(l0)+1952)
*_i32(a,uint32(b))=D
Fn24486(m,l0,8618098,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn24828(m,l0,b,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=37
b:m.G0=b+16
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:d=2
goto b
f:o=1
*_u8(a,uint32(l1))=uint8(o)
d=0
goto b
g:t= *(*int32)(unsafe.Add(a,_consts[114]))
m.T0[t].(func(*base.Module,int32))(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=3
goto b
c:H=1
*_u8(a,uint32(l1))=uint8(H)
d=g
goto b
}
func Fn24955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,b,g,d,o,L,p,h,N,e,q,i,r,s,t,O int32
var j,k,u,v,w,l,x,y,c,z,A,P,f,B,Q,C int32
var R,D,S,E,F,G,H,I,J,n int32
K=m.G0
b=K-16
m.G0=b
if l2==0{goto b
}
g=l1
d=l2
c:o=Fn25310(m,l0,b+12)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
if o!=0{n=o
goto a
}
p= *_i32(a,uint32(b)+12)
h=4
N=base.B2i32(uint32(d)<uint32(h))
if uint32(d)<uint32(h){goto e
}
e=h
f:q=e&3
if q==0{goto g
}
i=g
r=p
s=e
t=q
h: *_u8(a,uint32(i))=uint8(r)
O= *_i32(a,uint32(b)+12)
j=int32(uint32(O)>>8)
*_i32(a,uint32(b)+12)=j
k=1
u=s-k
v=i+k
w=t-k
if w!=0{i=v
r=j
s=u
t=w
goto h
}
l=v
x=j
y=u
i:if N==0{goto j
}
I=l
k:J=d-e
if J!=0{g=I
d=J
goto c
}
n=0
a:m.G0=b+16
return n
b:n=43
goto a
d:return 0
e:e=d
goto f
g:l=g
x=p
y=e
goto i
j:c=l
z=x
A=y
l: *_u8(a,uint32(c))=uint8(z)
P= *_i32(a,uint32(b)+12)
f=8
B=int32(uint32(P)>>(uint(f)%32))
*_i32(a,uint32(b)+12)=B
*_u8(a,uint32(c+1))=uint8(B)
Q= *_i32(a,uint32(b)+12)
C=int32(uint32(Q)>>(uint(f)%32))
*_i32(a,uint32(b)+12)=C
*_u8(a,uint32(c+2))=uint8(C)
R= *_i32(a,uint32(b)+12)
D=int32(uint32(R)>>(uint(f)%32))
*_i32(a,uint32(b)+12)=D
*_u8(a,uint32(c+3))=uint8(D)
S= *_i32(a,uint32(b)+12)
E=int32(uint32(S)>>(uint(f)%32))
*_i32(a,uint32(b)+12)=E
F=4
G=c+F
H=A-F
if H!=0{c=G
z=E
A=H
goto l
}
I=G
goto k
}
func Fn24961(m*base.Module,l0 int32)int64{a:=m.M
var w,b,x,y,c,z,A,B,C,D,p,E,F,d int32
var G,H,I,q,J,K,L,N,g,O,P,e,Q,h,i,R int64
var S,j,r,s,T,k,t,l,f,n,u,v,U,o int64
_=C
w=m.G0
b=w-16
m.G0=b
x=int32(*_u8(a,uint32(l0)+72))
if x&1!=0{o=0
goto b
}
G= *_i64(a,uint32(l0)+16)
if G==0{o=9223372036854775807
goto b
}
y=m.G0
c=y-32
m.G0=c
z=Fn37733(m,26781864,c+16)
a=m.M
if z==0{goto d
}
C=Fn37732(m,c)
a=m.M
I= *_i64(a,uint32(c))
D= *_i32(a,uint32(c)+8)
q=I
p=D
e: *_i32(a,uint32(b)+8)=p
*_i64(a,uint32(b))=q
m.G0=c+32
J= *_i64(a,uint32(l0)+56)
K= *_i64(a,uint32(b))
if J==K{goto f
}
g:d=l0+56
L= *_i64(a,uint32(b))
N= *_i64(a,uint32(d))
g=L-N
if 9223372036853<g{goto h
}
if g< -9223372036853{goto i
}
O=int64(*_i32(a,uint32(b)+8))
P=int64(*_i32(a,uint32(d)+8))
e=O+g*1000000-P
c:if e<0{goto a
}
Q= *_i64(a,uint32(l0)+48)
h=Q+e
i= *_i64(a,uint32(l0)+32)
if h<i{goto a
}
R= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=R
S= *_i64(a,uint32(b))
*_i64(a,uint32(d))=S
j=base.I64_div_s(h,i)
*_i64(a,uint32(l0)+48)=h-j*i
r=9223372036854775807
s= *_i64(a,uint32(l0)+16)
T=base.I64_div_s(r,j)
if T<s{goto j
}
k=s*j
k:t= *_i64(a,uint32(l0)+40)
l=k+t
if base.B2i32(t<0)^base.B2i32(l<k)!=0{goto l
}
f=l
m:n= *_i64(a,uint32(l0)+24)
if f<n{goto n
}
u=n
o:if n==0{goto p
}
v=u
q: *_i64(a,uint32(l0)+40)=v
a:U= *_i64(a,uint32(l0)+40)
o=U
b:m.G0=b+16
return o
d:H= *_i64(a,uint32(c)+16)
A= *_i32(a,uint32(c)+24)
B=base.I32_div_s(A,int32(1000))
q=H
p=B
goto e
f:E= *_i32(a,uint32(l0)+64)
F= *_i32(a,uint32(b)+8)
if E==F{goto a
}
goto g
h:e=9223372036854775807
goto c
i:e=int64(-9223372036854775807-1)
goto c
j:k=r
goto k
l:f=l>>63^int64(-9223372036854775807-1)
goto m
n:u=f
goto o
p:v=f
goto q
}
func Fn24980(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,c,g,o,h,p,d,q,r,i,s,e,j,k,t,f int32
var u,v,l,w,x,y,z,A,b int32
n=m.G0
c=n-32
m.G0=c
g=2
o= *_i32(a,uint32(l0)+16)
h=Fn25192(m,o,8746218)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
d=Fn24524(m,l0,8398601)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if h==0{b=g
goto a
}
if d==0{b=g
goto a
}
r=int32(*_u8(a,uint32(l0)+1058))
i=Fn24581(m,l0,l1,l2|base.B2i32(r==11))
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if l1|i!=0{b=i
goto a
}
e= *_i32(a,uint32(d)+4)
j=int32(*_u8(a,uint32(l0)+1058))
if j==11{goto d
}
k= *_i32(a,uint32(d))
if k==e{goto d
}
*_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+16)=k
Fn24486(m,l0,8446388,c+16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=85
a:m.G0=c+32
return b
b:return 0
d:f=0
if j!=11{b=f
goto a
}
u= *_i32(a,uint32(h)+16)
if u!= -1{goto c
}
v=int32(*_u8(a,uint32(l0)+1075))
if v&64==0{goto c
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto f
}
e: *_i32(a,uint32(c))=e
Fn24489(m,l0,8446265,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y=int32(*_u8(a,uint32(l0)+1058))
if y!=11{b=f
goto a
}
c:z=int32(*_u8(a,uint32(l0)+277))
if z&16==0{b=f
goto a
}
Fn24486(m,l0,9458001,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
b=56
goto a
f:w= *_i32(a,uint32(l)+4)
if w<=0{goto c
}
goto e
goto e
}
func Fn25185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,x,a,h,i,j,k,l,n,o,p,q,r,s,t,d int32
var e,y,u,z,f,v,A,w,g,B,C,D,E int32
c=Fn37982(m,l0,58,l1)
b=m.M
if l4!=0{goto d
}
a=0
e:if c!=0{goto f
}
if a!=0{goto g
}
n=l1
h:o=n
p=0
i:q=0
if a!=0{goto j
}
d=0
k:e=Fn25405(m,l0,o)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{g=q
goto b
}
if c==0{goto l
}
u=Fn25405(m,c+1,p)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
if u!=0{f=u
goto c
}
g=0
b:B= *(*int32)(unsafe.Add(b,_consts[114]))
m.T0[B].(func(*base.Module,int32))(m,e)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(b,_consts[114]))
m.T0[D].(func(*base.Module,int32))(m,g)
b=m.M
E=m.ExcPending
if E!=0{goto a
}
return 27
d:x=Fn37982(m,l0,59,l1)
b=m.M
a=x
goto e
f:if uint32(a)<uint32(c){goto m
}
h=c
n:if a!=0{goto o
}
i=c
p:j=l0+l1
if uint32(c)<uint32(a){goto q
}
k=j
r:if a!=0{goto s
}
l=j
t:o=i-l0
p=c^ -1+l
goto i
m:h=a
goto n
o:i=h
goto p
q:k=a
goto r
s:l=k
goto t
g:n=a-l0
goto h
j:r=l0+l1
if uint32(a)<uint32(c){goto u
}
s=r
v:if c!=0{goto w
}
t=r
x:d=a^ -1+t
goto k
u:s=c
goto v
w:t=s
goto x
a:return 0
c:if l4!=0{goto y
}
z: *(*int32)(unsafe.Add(b,uint32(l2)))=e
*(*int32)(unsafe.Add(b,uint32(l3)))=f
return 0
l:f=q
goto c
y:if d==0{goto A
}
v=Fn25405(m,a+1,d)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
if v==0{g=f
goto b
}
w=v
B: *(*int32)(unsafe.Add(b,uint32(l4)))=w
goto z
A:w=0
goto B
}
func Fn25381(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,e,d,j,k,l,n,o,f,p,q,r,s,t,b,u int32
var v,g,w,x,y,z,c,A,B,h int32
_=A
i=m.G0
e=i-16
m.G0=e
d=Fn25192(m,l1,8746260)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn24524(m,l0,8398643)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d==0{goto d
}
n= *_i32(a,uint32(d)+52)
if n==0{goto e
}
if l0==0{goto c
}
o=int32(*_u8(a,uint32(l0)+1075))
if o&64==0{goto c
}
f= *_i32(a,uint32(l0)+2064)
if f!=0{goto f
}
r= *(*int32)(unsafe.Add(a,_consts[115]))
if r<=0{goto c
}
g:Fn24501(m,l0,8434659,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:Fn25384(m,l0,d,47)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=Fn25366(m,l0,d,k,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l0==0{c=b
goto b
}
v=int32(*_u8(a,uint32(l0)+1075))
if v&64==0{c=b
goto b
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto h
}
y= *(*int32)(unsafe.Add(a,_consts[115]))
if y<=0{c=b
goto b
}
i: *_i32(a,uint32(e))=b
Fn24501(m,l0,9103162,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=b
b:A=Fn25378(m,d,l0,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=c
j:m.G0=e+16
return h
a:return 0
d:h=0
goto j
e:c=0
goto b
f:p= *_i32(a,uint32(f)+4)
if p<=0{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<q{goto g
}
goto c
h:w= *_i32(a,uint32(g)+4)
if w<=0{c=b
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<x{goto i
}
c=b
goto b
}
func Fn25647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,n,o,p,g,h,q,b,c,r,i,s,t,u,v,w int32
var d,x,y,z,A,B,j,C,D,E,e,F,G,f,k,H int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l3==1{goto e
}
k= -1
f:H=m.G0
m.G0=H+32
return k
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(l5))
g= *_i32(a,uint32(l4))
h= *_i32(a,uint32(l4)+4)
q=m.G0
b=q-16
m.G0=b
c=Fn17984(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=0
if c!=0{goto g
}
e=0
*_i32(a,uint32(l1))=e
*_i32(a,uint32(l2))=e
F= *_i32(a,uint32(l0)+12)
m.T0[F].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f= -1
c:m.G0=b+16
k=f
goto f
a:return 0
g:i=0
s=Fn18449(m,c,i,i,p)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=1{goto b
}
u=Fn18455(m,c,0,b+12,g,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=1{goto b
}
w= *_i32(a,uint32(b)+12)
if w!=64{goto b
}
d=Fn25725(m,l0,64)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto b
}
y=Fn18455(m,c,d,b+12,g,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==1{goto h
}
j=0
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l2))=j
C= *_i32(a,uint32(l0)+12)
m.T0[C].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:Fn17985(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f= -1
goto c
h: *_i32(a,uint32(l1))=d
A= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2))=A
Fn17985(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
goto c
}
func Fn25735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var h,i,f,w,x,y,j,k,z,d,A,B,b,C,D,E int32
var e,F,l,n,G,o,p,g,q,H,I,J,r,s,c,t int32
var K,u,L,N,v,O,P,Q int64
_,_=A,F
h=Fn37997(m,l1)
a=m.M
if h!=0{goto f
}
g:K= *_i64(a,uint32(l7))
if K==0{goto h
}
c:B= *_i32(a,uint32(l0)+356)
if B== -1{goto i
}
b=Fn25763(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if 0<=b{goto d
}
if b== -37{goto d
}
c=b
a: *_i64(a,uint32(l7))=0
t=c
j:return t
e:c=0
goto a
f:i=h
f=l1
k:w=int32(*_u8(a,uint32(f)))
x=Fn25733(m,l0,w,l2,l3,l4,l5,l6)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto e
}
j=1
k=i-j
if k!=0{i=k
f=f+j
goto k
}
goto g
b:return 0
h:z=m.G0
d=z-16
m.G0=d
*_i64(a,uint32(d)+8)=0
u=1000000000
A=Fn37745(m,0,u,d+8)
a=m.M
L= *_i64(a,uint32(d)+8)
N=base.I64_div_u_s(L,u)
m.G0=d+16
*_i64(a,uint32(l7))=N
goto c
l:p=Fn37997(m,l1)
a=m.M
if p==0{goto m
}
g=l1
q=p
n:H=int32(*_u8(a,uint32(g)))
I=Fn25733(m,l0,H,l2,l3,l4,l5,l6)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==0{goto e
}
r=1
s=q-r
if s!=0{g=g+r
q=s
goto n
}
c= -1
goto a
i:c= -13
goto a
d:if b<=0{goto o
}
p:n=Fn37989(m,l1,b)
a=m.M
G=int32(*_u8(a,uint32(n)))
if G==b&255{goto q
}
o=0
r:if o==0{goto c
}
goto l
o:D= *_i32(a,uint32(l0)+uint32(_consts[116]))
E=m.G0
e=E-16
m.G0=e
*_i64(a,uint32(e)+8)=0
v=1000000000
F=Fn37745(m,0,v,e+8)
a=m.M
O= *_i64(a,uint32(e)+8)
P=base.I64_div_u_s(O,v)
m.G0=e+16
Q= *_i64(a,uint32(l7))
if D+base.I32_wrap_i64(Q-P)<=0{goto s
}
l= -37
if b==l{t=l
goto j
}
goto p
s:c= -9
goto a
q:o=n
goto r
m:c= -1
goto a
}
func Fn25935(m*base.Module,l0 int32){a:=m.M
var w,x,y,c,b,z,A,B,d,i,C,D,E,F,G,H int32
var I,j,J,e,k,K,l,L,N,O,n,P,Q,R,S,T int32
var U,V,W,o,p,X,q,Y,r,Z,aa,f,s,ab,t,ac int32
var u,ad,ae,af int32
var g,h,v int64
w=m.G0
x=m.G4
if w-x<65536{goto b
}
y=m.G0
m.G0=y-32
c= *_i32(a,uint32(l0)+160)
if c!=0{goto c
}
d:Q= *_i32(a,uint32(l0)+12)
if Q!=0{goto e
}
f:V= *_i32(a,uint32(l0)+60)
if V!=0{goto g
}
h:o=0
*_i32(a,uint32(l0)+60)=o
v=0
*_i64(a,uint32(l0)+52)=v
p=l0+68
X= *_i32(a,uint32(p))
Fn38023(m,X)
a=m.M
*_i64(a,uint32(p))=v
q=l0+136
Y= *_i32(a,uint32(q))
Fn38023(m,Y)
a=m.M
*_i64(a,uint32(q))=0
r=l0+144
Z= *_i32(a,uint32(r))
Fn38023(m,Z)
a=m.M
*_i64(a,uint32(r))=0
aa= *_i32(a,uint32(l0)+156)
if aa!=0{goto i
}
a:ae= *_i32(a,uint32(l0)+152)
Fn38023(m,ae)
a=m.M
*_i64(a,uint32(l0)+152)=0
Fn38023(m,l0)
a=m.M
af=m.G0
m.G0=af+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(c))
if b!=0{goto j
}
k:n=c+144
P= *_i32(a,uint32(n))
Fn38023(m,P)
a=m.M
*_i64(a,uint32(n))=0
Fn38023(m,c)
a=m.M
goto d
j:z=m.G0
A=m.G4
if z-A<65536{goto l
}
B=m.G0
m.G0=B-32
d= *_i32(a,uint32(b)+160)
if d!=0{goto m
}
n:C= *_i32(a,uint32(b)+12)
if C!=0{goto o
}
p:H= *_i32(a,uint32(b)+60)
if H!=0{goto q
}
r:j=0
*_i32(a,uint32(b)+60)=j
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
J= *_i32(a,uint32(b)+156)
if J!=0{goto s
}
t:N= *_i32(a,uint32(b)+152)
Fn38023(m,N)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
O=m.G0
m.G0=O+32
goto k
l:base.Wasm_trap_unreachable()
for{}
m:i= *_i32(a,uint32(d))
if i!=0{goto u
}
v:Fn25955(m,d+144)
a=m.M
Fn38023(m,d)
a=m.M
goto n
u:Fn25935(m,i)
a=m.M
goto v
o:D= *_i32(a,uint32(b)+48)
if D!=0{goto w
}
x: *_i32(a,uint32(b)+48)=0
g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
goto p
w:E= *_i32(a,uint32(b)+24)
Fn38023(m,E)
a=m.M
F= *_i32(a,uint32(b)+28)
Fn38023(m,F)
a=m.M
G= *_i32(a,uint32(b)+32)
Fn38023(m,G)
a=m.M
goto x
q:I= *_i32(a,uint32(b)+52)
Fn38023(m,I)
a=m.M
goto r
s:e=20
k=j
y:K= *_i32(a,uint32(b)+152)
Fn25955(m,K+e)
a=m.M
l=k+1
L= *_i32(a,uint32(b)+156)
if uint32(l)<uint32(L){e=e+28
k=l
goto y
}
goto t
e:R= *_i32(a,uint32(l0)+48)
if R!=0{goto z
}
A: *_i32(a,uint32(l0)+48)=0
h=0
*_i64(a,uint32(l0)+40)=h
*_i64(a,uint32(l0)+32)=h
*_i64(a,uint32(l0)+24)=h
goto f
z:S= *_i32(a,uint32(l0)+24)
Fn38023(m,S)
a=m.M
T= *_i32(a,uint32(l0)+28)
Fn38023(m,T)
a=m.M
U= *_i32(a,uint32(l0)+32)
Fn38023(m,U)
a=m.M
goto A
g:W= *_i32(a,uint32(l0)+52)
Fn38023(m,W)
a=m.M
goto h
i:f=20
s=o
B:ab= *_i32(a,uint32(l0)+152)
t=ab+f
ac= *_i32(a,uint32(t))
Fn38023(m,ac)
a=m.M
*_i64(a,uint32(t))=0
u=s+1
ad= *_i32(a,uint32(l0)+156)
if uint32(u)<uint32(ad){f=f+28
s=u
goto B
}
goto a
goto a
}
func Fn26963(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,w,b,f,g,x,p,y,z,q,r,s,t,h,d int32
var i,A,j,B,u,v,k,e,l,C,n,D,E int32
c= *_i32(a,uint32(l1))
if c==0{return 8
}
o= *_i32(a,uint32(l0)+uint32(_consts[117]))
if o==0{return 1
}
w= *_i32(a,uint32(o)+16)
b= *_i32(a,uint32(w))
f= *_i32(a,uint32(b)+uint32(_consts[118]))
g= *_i32(a,uint32(b)+uint32(_consts[119]))
x= *_i32(a,uint32(b)+uint32(_consts[120]))
if x!=0{p=1
y= *_i32(a,uint32(b)+uint32(_consts[121]))
z= *_i32(a,uint32(b)+uint32(_consts[122]))
q=p<<(uint(z)%32)
r=p<<(uint(y)%32)
}else{q=f
r=g
}
*_i32(a,uint32(c))=r
*_i32(a,uint32(c)+4)=q
s=0
if s<g{t=g
}else{t=s
}
h=t
d=b+26612
i=c+8
for{if h!=0{A= *_i32(a,uint32(d))
j=4
B= *_i32(a,uint32(d-j))
*_i32(a,uint32(i))=A-B
h=h-1
d=d+j
i=i+j
continue
}
break
break
}
u=0
if u<f{v=f
}else{v=u
}
k=v
e=b+26872
l=c+264
for{if k!=0{C= *_i32(a,uint32(e))
n=4
D= *_i32(a,uint32(e-n))
*_i32(a,uint32(l))=C-D
k=k-1
e=e+n
l=l+n
continue
}
break
break
}
E= *_i32(a,uint32(b)+uint32(_consts[123]))
*_i32(a,uint32(c)+520)=E
return 0
}
func Fn27117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,r,c,h,s,i,t,u,v,j,w,x,y,z,A,B int32
var k,C,D,l,E,d,b,n,o,F,g,p,G,q,e int32
f=0
r= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(r))
h=int32(*_u16(a,uint32(c)+155))
s= *_i32(a,uint32(l0+h&7<<2)+uint32(_consts[124]))
if s!=0{e=f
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
w=int32(*_i8(a,uint32(c)+16))
if 0<w{goto b
}
x=int32(*_u8(a,uint32(c)+3))
y=int32(*_u8(a,uint32(x)+uint32(_consts[125])))
z=int32(*_u8(a,uint32(y)+uint32(_consts[126])))
d=z
b=f
c:if i&99848!=0{g=b
goto d
}
if l5!=0{goto f
}
o=1
F=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l4)%32))&o|b<<(uint(o)%32))+uint32(_consts[127])))
g=F
d:p=255
G= *_i32(a,uint32(g&p<<6+d&p<<2)+uint32(_consts[128]))
if G!=0{goto g
}
q=0
h:e=q
a:return e&255
e:t= *_i32(a,uint32(l0)+4072)
u= *_i32(a,uint32(l0)+4076)
v=int32(*_u8(a,uint32(t+u*l2+l3)))
e=v
goto a
b:A= *_i32(a,uint32(l0)+4072)
B= *_i32(a,uint32(l0)+4076)
k=l0+l1*1336
C= *_i32(a,uint32(k)+24)
D= *_i32(a,uint32(k)+20)
l=int32(*_u8(a,uint32(int32(int64(A+B*(l2<<(uint(C)%32)))+int64(l3<<(uint(D)%32))))))
if j!=0{d=l
b=1
goto c
}
E=int32(*_i8(a,uint32(c)+16))
d=l
b=base.B2i32(0<E)
goto c
f:if b!=0{goto i
}
n=2
j:g=n
goto d
i:n=1
goto j
g:q=d
goto h
}
func Fn27234(m*base.Module,l0 int32)int32{a:=m.M
var u,e,f,g,h,i,j,k,l,n,o,b,p,v,c,d int32
var q,w,x,y,z,A,r,s,B,t,C,D,E int32
u= *_i32(a,uint32(l0)+2828)
Fn38023(m,u)
a=m.M
e=l0+1628
f= *_i32(a,uint32(e))
if 0!=f{goto c
}
d:g=l0+1632
h= *_i32(a,uint32(g))
if 0!=h{goto e
}
f:i=l0+1164
j= *_i32(a,uint32(i))
if 9510092!=j{goto g
}
h:k=l0+1172
l= *_i32(a,uint32(k))
if 8447882!=l{goto i
}
j:n=l0+1336
o= *_i32(a,uint32(n))
if 0!=o{goto k
}
l:b= *_i32(a,uint32(l0)+2824)
if b==0{goto b
}
p= *_i32(a,uint32(b)+228)
if p!=0{goto m
}
n:c=16
o:if c==160{goto p
}
A= *_i32(a,uint32(c+b))
Fn38023(m,A)
a=m.M
c=c+48
goto o
c:Fn26114(m,f)
a=m.M
*_i32(a,uint32(e))=0
goto d
e:Fn26114(m,h)
a=m.M
*_i32(a,uint32(g))=0
goto f
g:Fn26114(m,j)
a=m.M
*_i32(a,uint32(i))=0
goto h
i:Fn26114(m,l)
a=m.M
*_i32(a,uint32(k))=0
goto j
k:Fn26114(m,o)
a=m.M
*_i32(a,uint32(n))=0
goto l
b:r= *_i32(a,uint32(l0)+uint32(_consts[129]))
s= *_i32(a,uint32(l0)+uint32(_consts[130]))
if s!=0{goto q
}
r:t= *_i32(a,uint32(l0)+uint32(_consts[131]))
if t!=0{goto s
}
t:if r!=0{goto u
}
v:if l0!=0{goto w
}
x:return 0
m:Fn27446(m,p+590924)
a=m.M
v=m.ExcPending
if v==0{goto n
}
a:return 0
p:d=0
y:if d==16{goto z
}
y= *_i32(a,uint32(d+b))
Fn27231(m,y,l0+46164)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=d+4
goto y
z: *_i32(a,uint32(b)+228)=0
q= *_i32(a,uint32(b)+232)
if q!=0{goto A
}
B:Fn29051(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
A:Fn27231(m,q,l0+46168)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto B
q:B= *_i32(a,uint32(s-4))
Fn38023(m,B)
a=m.M
goto r
s:C= *_i32(a,uint32(t-4))
Fn38023(m,C)
a=m.M
goto t
u:D= *_i32(a,uint32(r-4))
Fn38023(m,D)
a=m.M
goto v
w:E= *_i32(a,uint32(l0-4))
Fn38023(m,E)
a=m.M
goto x
}
func Fn27479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,B,C,D,E,F,G,H,c,d,I,k,J,K,h,e int32
var L,l,f,N,i,b,O,j,n,o,p,q,r,P,Q,R int32
var s,S,T,U,t,u,ae,v,V,af,ag,W,ah,ai,X,aj int32
var ak,w,Y,x,y,al,z,Z,am,an,aa,ao,ap,ab,aq,ar int32
var A,ac,ad int32
g=1
B=l1-g
C=l3+B
D=l1<<(uint(g)%32)
E=D-g
F=65535
G=E&F
H=l2+B
c=H&F
if uint32(c<<(uint(g)%32))<=uint32(G){goto c
}
J=D-2
K=65535
h=(J-H)&K
e=(J-C)&K
if uint32(h<<1)<uint32(e){l=e
goto a
}
if uint32(h)<=uint32(e){goto d
}
L=1
l=(h-e)<<(uint(L)%32)-L
a:f=l&65535
e:N=0
i=N
b=N
f:O=3
if i!=0{goto g
}
j=O
h:if G<=int32(int64(b)+int64(O<<(uint(j)%32))){goto i
}
w=int32(int64(int32(1)<<(uint(j)%32))+int64(b))
Y=base.B2i32(w<=f)
x= *_i32(a,uint32(l0)+4)
y=base.I32_div_s(x,int32(8))
al= *_i32(a,uint32(l0))
z=y+al
Z=x-y<<3
if Z==0{goto j
}
an=int32(*_u8(a,uint32(z)))
aa=7-Z
ao=an&base.I32_rotl(int32(-2),aa)
*_u8(a,uint32(z))=uint8(ao)
ap= *_i32(a,uint32(l0))
ab=ap+y
aq=int32(*_u8(a,uint32(ab)))
ar=int32(int64(aq)|int64(Y<<(uint(aa)%32)))
*_u8(a,uint32(ab))=uint8(ar)
k: *_i32(a,uint32(l0)+4)=x+1
if w<=f{i=i+1
b=w
goto f
}
A=j
l:if 0<A{goto m
}
n:return
c:d=C&65535
if uint32(c<<1)<uint32(d){k=d
goto b
}
if uint32(c)<=uint32(d){goto o
}
I=1
k=(c-d)<<(uint(I)%32)-I
b:f=k&65535
goto e
o:k=(d-c)<<1
goto b
d:l=(e-h)<<1
goto a
g:j=i+2
goto h
i:n=(E-b)&65535
if uint32(n)<2{goto n
}
o=(f-b)&65535
p=base.I32_clz(n)^31
q=int32(2)<<(uint(p)%32)-n
if o<q{goto p
}
R=o-q
s=p
q:if 0<s{goto r
}
U=R&1
t= *_i32(a,uint32(l0)+4)
u=base.I32_div_s(t,int32(8))
ae= *_i32(a,uint32(l0))
v=u+ae
V=t-u<<3
if V==0{goto s
}
ag=int32(*_u8(a,uint32(v)))
W=7-V
ah=ag&base.I32_rotl(int32(-2),W)
*_u8(a,uint32(v))=uint8(ah)
ai= *_i32(a,uint32(l0))
X=ai+u
aj=int32(*_u8(a,uint32(X)))
ak=int32(int64(aj)|int64(U<<(uint(W)%32)))
*_u8(a,uint32(X))=uint8(ak)
t: *_i32(a,uint32(l0)+4)=t+1
return
p:r=p
u:if!(0<r){return
}
P=1
Q=r-P
Fn27475(m,l0,int32(uint32(o)>>(uint(Q)%32))&P)
a=m.M
r=Q
goto u
r:S=1
T=s-S
Fn27475(m,l0,int32(uint32(int32(uint32(R)>>1)+q)>>(uint(T)%32))&S)
a=m.M
s=T
goto q
s:af=U<<7
*_u8(a,uint32(v))=uint8(af)
goto t
j:am=Y<<7
*_u8(a,uint32(z))=uint8(am)
goto k
m:ac=1
ad=A-ac
Fn27475(m,l0,int32(uint32(f-b)>>(uint(ad)%32))&ac)
a=m.M
A=ad
goto l
}
func Fn29099(m*base.Module,l0 int32){a:=m.M
var c,x,Y,Z,n,y,aa,ab,z,ac,A,ad,B,ae,af,ag int32
var ah,C,ai,D,aj,r,d,e,ak,i,al,E,o,am,F,G int32
var H,I,an,ao,J,h,K,ap,aq,L,ar,j,N,O,P,f int32
var as,k,s,at,au,b,g,av,aw,t,u,Q,ax,l,p,R int32
var ay,az,S,aA,T,aB,U,aC,aD,aE,aF,aG,V,v,w,W int32
var aH,q int32
var X int64
c=l0+243744
x=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
if x&253==0{goto h
}
Y=int32(*_u8(a,uint32(l0)+uint32(_consts[138])))
if Y!=0{goto h
}
Z=int32(*_u8(a,uint32(l0)+uint32(_consts[139])))
if Z!=1{C=x
goto k
}
h:Fn27012(m,l0+253536)
a=m.M
n= *_i32(a,uint32(l0)+uint32(_consts[133]))
y= *_i32(a,uint32(n)+80)
if y!=0{goto l
}
A=n
m:Fn27024(m,A+1404)
a=m.M
ad= *_i32(a,uint32(l0)+uint32(_consts[133]))
B=0
*_u16(a,uint32(ad)+1412)=uint16(B)
ae=257
*_u16(a,uint32(l0)+uint32(_consts[134]))=uint16(ae)
Fn27024(m,l0+257590)
a=m.M
*_u16(a,uint32(l0)+uint32(_consts[135]))=uint16(B)
Fn27018(m,c)
a=m.M
af= *_i32(a,uint32(l0)+uint32(_consts[136]))
Fn27023(m,af)
a=m.M
Fn27022(m,c)
a=m.M
ag= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(ag)+uint32(_consts[137]))=1
Fn27026(m,c)
a=m.M
ah=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
C=ah
k:switch C&255{case 0:goto n
default:case 3:goto i
}
o:t=0
u= *_i32(a,uint32(l0)+uint32(_consts[140]))
if u==7{l=t
goto d
}
if u&248!=0{l=t
goto d
}
Q= *_i32(a,uint32(c+(u+1)&15<<2+216))
if Q== -1{l=t
goto d
}
ax= *_i32(a,uint32(c+Q<<2+396))
l=ax
d:if l==0{goto p
}
aG= *_i32(a,uint32(l0)+uint32(_consts[136]))
base.MemoryCopy(m,aG,l+1416,int32(21244))
e:V= *_i32(a,uint32(l0)+uint32(_consts[133]))
X=0
*_i64(a,uint32(V)+1396)=X
*_i64(a,uint32(V)+1388)=X
v=0
w= *_i32(a,uint32(l0)+uint32(_consts[140]))
if w==7{q=v
goto f
}
if w&248!=0{q=v
goto f
}
W= *_i32(a,uint32(c+(w+1)&15<<2+216))
if W== -1{q=v
goto f
}
aH= *_i32(a,uint32(c+W<<2+396))
q=aH
f: *_i32(a,uint32(l0)+uint32(_consts[141]))=0
*_i32(a,uint32(l0)+uint32(_consts[142]))=q
return
l:aa= *_i32(a,uint32(n)+260)
ab= *_i32(a,uint32(n)+256)
z=aa*ab
if z!=0{goto q
}
r:ac= *_i32(a,uint32(l0)+uint32(_consts[133]))
A=ac
goto m
q:base.MemoryFill(m,y,int32(0),z)
goto r
i:D= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(D)+240)
if aj!=0{goto e
}
r= *_i32(a,uint32(l0)+uint32(_consts[143]))
d= *_i32(a,uint32(l0)+uint32(_consts[144]))
e= *_i32(a,uint32(l0)+uint32(_consts[145]))
ak= *_i32(a,uint32(D)+uint32(_consts[146]))
i=12
al= *_i32(a,uint32(l0)+uint32(_consts[147]))
switch al{case 0:b=i
goto a
case 1:goto s
default:}
E=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
o=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if o==2{goto t
}
u:if 1<ak{b=i
goto a
}
if E&255==6{b=i
goto a
}
am=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if am!=0{goto v
}
if o==1{goto w
}
f=15
as= *_i32(a,uint32(l0)+uint32(_consts[151]))
if as!=0{b=f
goto a
}
if d<e{goto x
}
k=e
y:s= *_i32(a,uint32(l0)+uint32(_consts[152]))
if base.B2i32(k<=480)&base.B2i32(0<s)!=0{goto g
}
if base.B2i32(k<481)==base.B2i32(k<1081){goto j
}
if o!=0{goto j
}
at=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
if at!=1{b=f
goto a
}
if s<5{b=f
goto a
}
au= *_i32(a,uint32(l0)+uint32(_consts[154]))
if 1<au{goto g
}
b=f
a:g=b
b: *_u8(a,uint32(r)+28)=uint8(g)
av=int32(*_u8(a,uint32(g)+uint32(_consts[155])))
*_i32(a,uint32(r)+36)=av
aw=int32(*_u8(a,uint32(g)+uint32(_consts[156])))
*_i32(a,uint32(r)+32)=aw
goto e
n:ai= *_i32(a,uint32(l0)+uint32(_consts[157]))
if ai==0{goto o
}
goto i
s:g=15
goto b
t:if uint32((E-3)&255)<2{b=i
goto a
}
goto u
v:F= *_i32(a,uint32(l0)+uint32(_consts[158]))
G= *_i32(a,uint32(l0)+uint32(_consts[159]))
if F<G{goto z
}
H=G
A:if 720<H{goto B
}
I=12
C:g=I
goto b
z:H=F
goto A
B:I=15
goto C
w:an= *_i32(a,uint32(l0)+uint32(_consts[160]))
if an==1{goto D
}
if d<e{goto E
}
O=e
F:if 720<O{goto G
}
P=12
H:g=P
goto b
D:ao=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
if ao==0{goto I
}
if d<e{goto J
}
h=e
K:if h<720{j=h
goto c
}
K= *_i32(a,uint32(l0)+uint32(_consts[154]))
if K<4{j=h
goto c
}
ap= *_i32(a,uint32(l0)+uint32(_consts[161]))
aq= *_i32(a,uint32(l0)+uint32(_consts[162]))
L=int32(1)<<(uint(ap)%32)<<(uint(aq)%32)
if K<L{j=h
goto c
}
ar=base.I32_div_s(d*e,L<<14)
if ar<40{b=i
goto a
}
j=h
c:if 719<j{goto L
}
N=12
M:g=N
goto b
I:if d<e{goto N
}
J=e
O:j=J
goto c
N:J=d
goto O
J:h=d
goto K
L:N=15
goto M
E:O=d
goto F
G:P=15
goto H
g:b=12
goto a
x:k=d
goto y
j:if o!=2{b=f
goto a
}
if 2159<k{b=f
goto a
}
if s<9{b=f
goto a
}
goto g
p:Fn27012(m,l0+253536)
a=m.M
p= *_i32(a,uint32(l0)+uint32(_consts[133]))
R= *_i32(a,uint32(p)+80)
if R!=0{goto P
}
T=p
Q:Fn27024(m,T+1404)
a=m.M
aB= *_i32(a,uint32(l0)+uint32(_consts[133]))
U=0
*_u16(a,uint32(aB)+1412)=uint16(U)
aC=257
*_u16(a,uint32(l0)+uint32(_consts[134]))=uint16(aC)
Fn27024(m,l0+257590)
a=m.M
*_u16(a,uint32(l0)+uint32(_consts[135]))=uint16(U)
Fn27018(m,c)
a=m.M
aD= *_i32(a,uint32(l0)+uint32(_consts[136]))
Fn27023(m,aD)
a=m.M
Fn27022(m,c)
a=m.M
aE= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(aE)+uint32(_consts[137]))=1
Fn27026(m,c)
a=m.M
aF=257
*_u16(a,uint32(l0)+uint32(_consts[163]))=uint16(aF)
goto e
P:ay= *_i32(a,uint32(p)+260)
az= *_i32(a,uint32(p)+256)
S=ay*az
if S!=0{goto R
}
S:aA= *_i32(a,uint32(l0)+uint32(_consts[133]))
T=aA
goto Q
R:base.MemoryFill(m,R,int32(0),S)
goto S
}
func Fn29129(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U,V,W,X,Y,Z,aa,ab,ac,w,g,h,ad,c,i int32
var ae,x,y,b,d,z,j,A,B,k,af,l,n,o,p,ag int32
var C,D,q,E,F,ah,G,r,ai,H,I,J,K,aj,ak,L int32
var N,s,al,am,O,t,P,u,e,v,Q,f,R,S int32
*_i32(a,uint32(l0)+uint32(_consts[164]))=0
T= *_i32(a,uint32(l1)+196)
if uint32(T-1)<2{goto a
}
U= *_i32(a,uint32(l0)+uint32(_consts[167]))
if U!=0{goto a
}
V=int32(*_u8(a,uint32(l1)+876))
if V!=0{goto a
}
W=int32(*_u8(a,uint32(l1)+946))
if W!=0{goto a
}
X=int32(*_u8(a,uint32(l1)+1096))
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(l1)+302))
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(l1)+252))
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+1080)
if aa!=2{goto a
}
ab= *_i32(a,uint32(l1)+1032)
if ab<2{goto a
}
ac=int32(*_u8(a,uint32(l1)+1098))
if ac==0{goto a
}
l=1
b:if l==0{goto c
}
n= *_i32(a,uint32(l1)+1032)
o=1
p= *_i32(a,uint32(l0)+228)
ag= *_i32(a,uint32(p)+uint32(_consts[168]))
C= -1
D= *_i32(a,uint32(p)+uint32(_consts[143]))
q= *_i32(a,uint32(D)+36)
E=int32(int64(C<<(uint(q)%32))^int64(C))
F=((ag+E)>>(uint(q)%32)+o)>>(uint(o)%32)
ah= *_i32(a,uint32(p)+uint32(_consts[169]))
G=(ah+E)>>(uint(q)%32)
if F<G{goto d
}
r=G
e:ai=int32(*_u8(a,uint32(D)+28))
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+28)
if H<I{goto f
}
J=I
g:K=base.B2i32(ai==12)&base.B2i32(480<J)<<2
aj= *_i32(a,uint32(K)+uint32(_consts[170]))
ak= *_i32(a,uint32(K)+uint32(_consts[171]))
L=base.I32_div_s(r+aj,ak)
if L<=1{goto h
}
N=L
i:s=base.I32_div_s(n,N)
al= *_i32(a,uint32(l1)+348)
if al<=0{goto j
}
k:if s<4{goto l
}
O=s
m:t=O
n:P=1
if t<=P{goto o
}
u=t
p:if 4<=u{goto q
}
e=u
r:v= *_i32(a,uint32(l0)+208)
if e<v{goto s
}
Q=v
t:if v==1{goto u
}
f=Q
v:if 2<=f{goto w
}
x:return f
a:w= *_i32(a,uint32(l0)+208)
if w<2{goto y
}
g=w-1
h=l0+4
z:if g==0{goto A
}
B= *_i32(a,uint32(h))
k= *_i32(a,uint32(B)+uint32(_consts[133]))
if k!=0{goto B
}
C:g=g-1
h=h+4
goto z
y:l=0
goto b
A:ad= *_i32(a,uint32(l0)+228)
c=int32(*_u8(a,uint32(ad)+uint32(_consts[165])))
i=l0+c<<2
ae= *_i32(a,uint32(l0)+uint32(_consts[166]))
x=ae-c
y=0
if y<x{goto D
}
b=y
E:d=b<<2
z=0
j=base.B2i32(d==z)
if j==z{goto F
}
G:if b!=0{goto H
}
I:if j==0{goto J
}
K:A=b<<5
if A!=0{goto L
}
M:if j==0{goto N
}
O: *_i32(a,uint32(l0)+208)=1
l=0
goto b
D:b=x
goto E
F:base.MemoryFill(m,i+12524,int32(0),d)
goto G
H:base.MemoryFill(m,l0+c+13524,int32(0),b)
goto I
J:base.MemoryFill(m,i+6524,int32(0),d)
goto K
L:base.MemoryFill(m,l0+c<<5+14024,int32(255),A)
goto M
N:base.MemoryFill(m,i+22024,int32(255),d)
goto O
B: *_i32(a,uint32(B)+uint32(_consts[133]))=0
af= *_i32(a,uint32(k))
*_i32(a,uint32(k))=af-1
goto C
c:return 1
d:r=F
goto e
f:J=H
goto g
h:N=o
goto i
j:am= *_i32(a,uint32(l1)+352)
if am<=0{t=s
goto n
}
goto k
l:O=1
goto m
o:u=P
goto p
q:e=4
goto r
s:Q=e
goto t
u:f=e
goto v
w:R=f*r
if R<n{goto P
}
S=n
Q: *_i32(a,uint32(l0)+uint32(_consts[164]))=S
goto x
P:S=R
goto Q
}
func Fn29305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var u,b,c,v,w,x,y,l,d,g,h,i,z,A,B,C int32
var D,n,j,o,E,F,p,G,H,e,I,J,K,L,N,f int32
var O,q,r,s,P,t,Q,k int32
u=m.G0
b=u-16
m.G0=b
c=l0+48
v= *_i32(a,uint32(l0)+44)
w=int32(*_u16(a,uint32(l3)+2))
x=int32(*_u16(a,uint32(l3)))
y= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
d=0
g=l9
d:if d==3{m.G0=b+16
return
}
h= *_i32(a,uint32(g))
i=v+l7*136+h<<3
z=int32(*_u16(a,uint32(i)))
A=z+x
*_u16(a,uint32(b)+12)=uint16(A)
B=int32(*_u16(a,uint32(i)+2))
C=B+w
*_u16(a,uint32(b)+14)=uint16(C)
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=D
n=b+8
j=0
o=int32(*_i16(a,uint32(n)+2))
E= *_i32(a,uint32(c))
if o<E{e=j
goto a
}
F= *_i32(a,uint32(c)+4)
if F<o{e=j
goto a
}
p=int32(*_i16(a,uint32(n)))
G= *_i32(a,uint32(c)+8)
if p<G{e=j
goto a
}
H= *_i32(a,uint32(c)+12)
e=base.B2i32(p<=H)
a:if e==0{goto e
}
I= *_i32(a,uint32(l))
J= *_i32(a,uint32(l)+16)
K= *_i32(a,uint32(i)+4)
L= *_i32(a,uint32(y)+16)
N= *_i32(a,uint32(l0)+132)
f=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,I,J,l4+K,L)
a=m.M
O=m.ExcPending
if O!=0{goto f
}
if l10!=0{goto g
}
h:q=b+12
r=0
s= *_i32(a,uint32(l5))
if uint32(s)<=uint32(f){k=r
goto c
}
P=Fn29270(m,q,l1)
a=m.M
t=P+f
if uint32(s)<=uint32(t){k=r
goto c
}
if l6!=0{goto i
}
j: *_i32(a,uint32(l5))=t
Q= *_i32(a,uint32(q))
*_i32(a,uint32(l2))=Q
k=1
c:if k==0{goto b
}
*_i32(a,uint32(l8))=d
b:d=d+1
g=g+4
goto d
e:if l10==0{goto b
}
*_i32(a,uint32(l10+h<<2+4))=2147483647
goto b
f:return
g: *_i32(a,uint32(l10+h<<2+4))=f
goto h
i: *_i32(a,uint32(l6))=f
goto j
}
func Fn29404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,t,u,h,i,j,d,e,f,v,w,k,x,y,l,n int32
var o,p,c,q,b,z,A,r,B,C,s,D,E int32
g= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(l3)+8)
if g!=t{goto a
}
u= *_i32(a,uint32(l3)+16)
if u!=g{goto a
}
h=0
if h<l1{goto c
}
i=h
d:j=20
d=i
e=l3+l2<<2+j
f=l0+j
e:if d==0{goto b
}
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+12)
k=v*w<<2
if k!=0{goto f
}
g:l=4
d=d-1
e=e+l
f=f+l
goto e
b:return
a:n=0
if n<l1{goto h
}
o=n
i:p=20
c=0
j:if c==o{goto b
}
q=c<<2
b=0
k:z= *_i32(a,uint32(l3)+12)
if z<=b{goto l
}
A= *_i32(a,uint32(l3)+8)
r=A<<2
if r!=0{goto m
}
n:b=b+1
goto k
c:i=l1
goto d
f:x= *_i32(a,uint32(e))
y= *_i32(a,uint32(f))
base.MemoryCopy(m,x,y,k)
goto g
h:o=l1
goto i
l:c=c+1
goto j
m:B= *_i32(a,uint32(q+(l3+l2<<2+p)))
C= *_i32(a,uint32(l3)+16)
s=2
D= *_i32(a,uint32(l0+p+q))
E= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,B+C*b<<(uint(s)%32),D+E*b<<(uint(s)%32),r)
goto n
}
func Fn29611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,o,p,h,d,f,E,q,r,F,s,G,t,i,u int32
var H,v,I,w,g,j,b,J,x,y,z,K,A,L,B,k int32
var C,l,N,O,D,c int32
e=0
n=int32(*_u8(a,uint32(l0)+2))
if 24<uint32(n){c=e
goto a
}
o=int32(1)<<(uint(n)%32)
if o&6569984==0{goto c
}
g=1
j=e
b:if g==3{c=j
goto a
}
b=g+1
J=int32(*_u8(a,uint32(l1+l3+1160)))
if uint32(J)<=uint32(b){g=b
goto b
}
x=1
y=l1+l3<<3+928+(b-x)<<(uint(x)%32)
z=int32(*_u16(a,uint32(y)+2))
K=base.B2i32(uint32(z)<640)
if uint32(z)<640{goto d
}
A=0
e:L=int32(*_u16(a,uint32(y)))
if 639<uint32(L){goto f
}
B=A
g:k=3
C=int32(*_u16(a,uint32(l0)+155))
l=2
N=base.B2i32(int32(uint32(C)>>4)&k+l!=b)
O= *_i32(a,uint32(l2+B<<(uint(k)%32)+N<<(uint(l)%32)))
D=O+j
if int32(uint32(C)>>4)&k+l!=b{g=b
j=D
goto b
}
c=D
a:return c
c:if o&16842752==0{c=e
goto a
}
p=0
h=e
h:d=p-1
i:if d==1{c=h
goto a
}
f=d+1
E=int32(*_u8(a,uint32(l1+l3+1160)))
if uint32(E)<=uint32(d+2){d=f
goto i
}
q=l1+l3<<3+928+f<<1
r=int32(*_u16(a,uint32(q)+2))
F=base.B2i32(uint32(r)<640)
if uint32(r)<640{goto j
}
s=0
k:G=int32(*_u16(a,uint32(q)))
if 639<uint32(G){goto l
}
t=s
m:i=3
u=int32(*_u16(a,uint32(l0)+155))
H=base.B2i32(int32(uint32(u)>>4)&i!=f)
v=2
I= *_i32(a,uint32(l2+t<<(uint(i)%32)+H<<(uint(v)%32)))
w=I+h
if int32(uint32(u)>>4)&i!=f{p=d+v
h=w
goto h
}
c=w
goto a
j:s=2
goto k
l:t=F
goto m
d:A=2
goto e
f:B=K
goto g
}
func Fn29719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int64{a:=m.M
var u,V,b,d,e,f,g,v,w,W,x,y,j,z,A,k int32
var B,C,D,X,E,F,l,G,H,I,J,K,h,i,Y,L int32
var N,O,P,Q,n,o,p,q,R,S,T int32
var r,c,s,Z,U,t int64
u=0
r=0
V=m.G0
b=V-16
m.G0=b
d=int32(*_u8(a,uint32(l5)+uint32(_consts[172])))
e=int32(*_u8(a,uint32(l5)+uint32(_consts[173])))
f=b+8
g=b+12
v= *_i32(a,uint32(l0)+uint32(_consts[174]))
if u<=v{goto d
}
W=int32(*_u8(a,uint32(l4)+uint32(_consts[173])))
x=1
y= *_i32(a,uint32(l0+l1*1336+248))
j=W-(l2<<2+(x<<(uint(y)%32)>>(uint(x)%32)-v)>>(uint(y)%32))
if j<e{goto e
}
z=e
f:A=0
if A<=j{goto g
}
k=A
h:B= *_i32(a,uint32(l0)+uint32(_consts[175]))
if 0<=B{J=k
K=d
goto i
}
C=k
D=B
j:X=int32(*_u8(a,uint32(l4)+uint32(_consts[172])))
E=1
F= *_i32(a,uint32(l0+l1*1336+244))
l=X-(l3<<2+(E<<(uint(F)%32)>>(uint(E)%32)-D)>>(uint(F)%32))
if l<d{goto k
}
G=d
l:H=0
if H<=l{goto m
}
I=H
n:J=C
K=I
i:if f==0{goto a
}
if g==0{goto a
}
*_i32(a,uint32(f))=K
*_i32(a,uint32(g))=J
a:h= *_i32(a,uint32(b)+8)
if h<=0{goto b
}
i= *_i32(a,uint32(b)+12)
if i<=0{goto b
}
Y= *_i32(a,uint32(l0+l1*72))
L=int32(*_u8(a,uint32(l4)+uint32(_consts[172])))
N=0
if N<i{goto o
}
O=N
p:P=0
if P<h{goto q
}
Q=P
r:n=Y+(l2*L+l3)<<3
c=r
o=u
s:if o!=O{goto t
}
if l6==0{t=c
goto c
}
Z=base.I64_div_u_s(c<<8,base.I64_extend_i32_u(h*i))
T=base.I32_wrap_i64(Z)
U=c
u: *_i32(a,uint32(l6))=T
t=U
c:m.G0=b+16
return t
d:w= *_i32(a,uint32(l0)+uint32(_consts[175]))
if w<0{C=e
D=w
goto j
}
if f==0{goto a
}
if g==0{goto a
}
*_i32(a,uint32(g))=e
*_i32(a,uint32(f))=d
goto a
e:z=j
goto f
g:k=z
goto h
k:G=l
goto l
m:I=G
goto n
b:S=0
if l6==S{t=r
goto c
}
T=S
U=r
goto u
o:O=i
goto p
q:Q=h
goto r
t:p=Q
q=n
s=c
v:if p==0{n=n+L<<1
c=s
o=o+1
goto s
}
R=int32(*_i16(a,uint32(q)))
p=p-1
q=q+2
s=s+base.I64_extend_i32_u(R*R)
goto v
}
func Fn30166(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,d,u,j,e,f,k,l,n,o,g,p,v,b,w int32
var x,y,q,r,z,A int32
var s,h,B,t,C int64
i= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(l1)+8)
d=i-c
u= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+8)
e=u-j
s=base.I64_extend_i32_u(d)+base.I64_extend_i32_u(e)
if 4294967296<=uint64(s){goto d
}
f=base.I32_wrap_i64(s)
k= *_i32(a,uint32(l1)+16)
l=k-c
if c==k{goto a
}
if uint32(l)<uint32(f){goto a
}
q=c
r=j
e:if e!=0{goto f
}
g:C= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=C
z= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=z
A= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+12)=A+e
return 1
d: *_i32(a,uint32(l1)+20)=1
return 0
a:h=1
n=int32(uint32(l*3)>>1)
if uint32(f)<uint32(n){goto h
}
o=f
i:g=o&-1024+1024
p=0
B=base.I64_div_u_s(int64(2147418112),h)
t=base.I64_extend_i32_u(g)
if 4294967295<uint64(h*t){b=p
goto b
}
if uint64(B)<uint64(t){b=p
goto b
}
v=Fn38022(m,g*base.I32_wrap_i64(h))
a=m.M
b=v
b:if b==0{goto j
}
if c==i{goto c
}
if d==0{goto c
}
w= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,b,w,d)
c:x= *_i32(a,uint32(l1)+8)
Fn38023(m,x)
a=m.M
*_i32(a,uint32(l1)+8)=b
*_i32(a,uint32(l1)+16)=b+g
*_i32(a,uint32(l1)+12)=b+d
y= *_i32(a,uint32(l0)+8)
q=b
r=y
goto e
h:o=n
goto i
j: *_i32(a,uint32(l1)+20)=1
return 0
f:base.MemoryCopy(m,q,r,e)
goto g
}
func Fn30286(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,c,l,n,o,p,d,q,r,s,e,t int32
var u,v,f,w,x,g,y,z,A int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b)+16)=0
k= *_i32(a,uint32(l0)+244)
if 2<=k{goto f
}
c= *_i32(a,uint32(l0)+248)
l= *_i32(a,uint32(l0)+240)
if l!=1{goto g
}
o= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+28)=o
c: *_i64(a,uint32(b)+20)=0
switch l1{case 0:goto h
default:case 2:goto i
case 3:goto j
}
g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=4
y= *_i32(a,uint32(g))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+28)=1
goto c
g:n= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+28)=n
goto c
i:v= *_i32(a,uint32(b)+72)
if v==0{goto k
}
d: *_i32(a,uint32(b)+8)=19150
goto b
j:s= *_i32(a,uint32(b)+72)
if s==0{goto l
}
m: *_i32(a,uint32(b)+8)=19149
goto b
h:p= *_i32(a,uint32(b)+72)
if p!=0{goto n
}
o: *_i32(a,uint32(b)+8)=19148
goto b
n:d= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+20)=4
q= *_i32(a,uint32(d))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r==0{goto o
}
a:return
l:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
t= *_i32(a,uint32(e))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto m
k:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=4
w= *_i32(a,uint32(f))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn30290(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,c,l,n,o,p,d,q,r,s,e,t int32
var u,v,f,w,x,g,y,z,A int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
b= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b)+16)=0
k= *_i32(a,uint32(l0)+244)
if 2<=k{goto f
}
c= *_i32(a,uint32(l0)+248)
l= *_i32(a,uint32(l0)+240)
if l!=1{goto g
}
o= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+28)=o
c: *_i64(a,uint32(b)+20)=0
switch l1{case 0:goto h
default:case 2:goto i
case 3:goto j
}
g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=4
y= *_i32(a,uint32(g))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+28)=1
goto c
g:n= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+28)=n
goto c
i:v= *_i32(a,uint32(b)+72)
if v==0{goto k
}
d: *_i32(a,uint32(b)+4)=19154
goto b
j:s= *_i32(a,uint32(b)+72)
if s==0{goto l
}
m: *_i32(a,uint32(b)+4)=19153
goto b
h:p= *_i32(a,uint32(b)+72)
if p!=0{goto n
}
o: *_i32(a,uint32(b)+4)=19152
goto b
n:d= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+20)=4
q= *_i32(a,uint32(d))
m.T0[q].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r==0{goto o
}
a:return
l:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
t= *_i32(a,uint32(e))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto m
k:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=4
w= *_i32(a,uint32(f))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn30666(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,c,p,q,r,s,e,d,t,u,v,w,f,x int32
var y,z,b,A,B,C,D,g,E,h,F,i,j,k,G int32
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
m.G0=o-32
c= *_i32(a,uint32(l0)+4)
if 1000000001<=uint32(l2){goto c
}
d:e=(l2+7)& -8
d=e+19
if 1000000001<=uint32(d){goto e
}
f:if 2<=uint32(l1){goto g
}
h:b=Fn38022(m,d)
a=m.M
if b==0{goto i
}
j:g=c+l1<<2+60
E= *_i32(a,uint32(g))
*_i32(a,uint32(b))=E
h=0
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=e
F= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+76)=F+d
*_i32(a,uint32(g))=b
i=b+12
j=i&7
if j!=0{goto k
}
k=h
l:G=m.G0
m.G0=G+32
return i+k
b:base.Wasm_trap_unreachable()
for{}
c:p= *_i32(a,uint32(l0))
*_i64(a,uint32(p)+20)=34359738422
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q))
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s==0{goto d
}
a:return 0
e:t= *_i32(a,uint32(l0))
*_i64(a,uint32(t)+20)=12884901942
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
g:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+24)=l1
*_i32(a,uint32(f)+20)=14
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto h
i:A= *_i32(a,uint32(l0))
*_i64(a,uint32(A)+20)=17179869238
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(B))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto j
k:k=8-j
goto l
}
func Fn30763(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,g,w,h,i,x,j,y,k,z,l,A,n int32
var B,o,C,p,D,q,r,s,c,t,E,u,F,v int32
if l0==0{goto a
}
d=int32(*_u16(a,uint32(l0)+2))
if d==0{goto a
}
e=d&3
f= *_i32(a,uint32(l0)+4)
if 4<=uint32(d){goto b
}
s=f
c:c=s
t=0
d:E= *_i32(a,uint32(c))
*_i32(a,uint32(c))=E+l1
u=c+4
F= *_i32(a,uint32(u))
*_i32(a,uint32(u))=F+l2
v=t+1
if v&65535!=e{c=c+8
t=v
goto d
}
a:return
b:b=f
g=0
e:w= *_i32(a,uint32(b))
*_i32(a,uint32(b))=w+l1
h=4
i=b+h
x= *_i32(a,uint32(i))
*_i32(a,uint32(i))=x+l2
j=b+8
y= *_i32(a,uint32(j))
*_i32(a,uint32(j))=y+l1
k=b+12
z= *_i32(a,uint32(k))
*_i32(a,uint32(k))=z+l2
l=b+16
A= *_i32(a,uint32(l))
*_i32(a,uint32(l))=A+l1
n=b+20
B= *_i32(a,uint32(n))
*_i32(a,uint32(n))=B+l2
o=b+24
C= *_i32(a,uint32(o))
*_i32(a,uint32(o))=C+l1
p=b+28
D= *_i32(a,uint32(p))
*_i32(a,uint32(p))=D+l2
q=b+32
r=g+h
if r&65535!=d&65532{b=q
g=r
goto e
}
if e==0{goto a
}
s=q
goto c
}
func Fn30943(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,c,o,D,p,q,r,g,h,i,j,s,t,u,d,E int32
var F,v,G,H,w,x,b,e,f,y,k,z,l,A,B,C int32
n=0
c= *_i32(a,uint32(l0)+816)
if uint32(l1)<uint32(c){goto b
}
l=n
A=n
c:B=A-l
C=l
d: *_i32(a,uint32(l2))=B
return C
b:o= *_i32(a,uint32(l0)+820)
D=int32(*_u16(a,uint32(l0)+210))
if D!=0{goto e
}
t=1
u=l1<<(uint(t)%32)
d=o+u
E=int32(*_u8(a,uint32(d)))
F=int32(*_u8(a,uint32(d)+1))
v=E<<8|F
if uint32(u+4)<=uint32(c<<(uint(t)%32)){goto f
}
w=v
g:x=1
b=v<<(uint(x)%32)
e=w<<(uint(x)%32)
a:f= *_i32(a,uint32(l0)+772)
if uint32(f)<uint32(b){goto h
}
if uint32(f)<uint32(e){goto i
}
k=e
j:if uint32(k)<uint32(b){goto k
}
z=k
l:l=b
A=z
goto c
e:p=2
q=l1<<(uint(p)%32)
r=o+q
g= *_i32(a,uint32(r))
h=8
i=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(h)%32))^base.I32_rotr(g,h)
if!(uint32(c<<(uint(p)%32))<uint32(q+h)){j= *_i32(a,uint32(r)+4)
s=8
b=i
e=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(j,s)
goto a
}
b=i
e=i
goto a
f:G=int32(*_u8(a,uint32(d)+3))
H=int32(*_u8(a,uint32(d)+2))
w=G|H<<8
goto g
h:y=0
*_i32(a,uint32(l2))=y
return y
i:if l1!=c-2{B=0
C=0
goto d
}
k=f
goto j
k:z=f
goto l
}
func Fn31149(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,aw,b,ax,ay,az,e,P,c,v,w,aA,x,Q,y int32
var z,aB,A,R,B,C,aC,D,S,E,F,aD,G,T,H,I int32
var aE,J,U,aF,K,V,aG,d,L,f,g,W,h,X,i,Y int32
var j,Z,N,k,l,n,o,p,aa,ab,ac,ad,ae,O,aH,aI int32
var af,q,ag,ah,aJ,ai,r,aj,ak,aK,al,s,am,an,aL,ao int64
var t,ap,aq,aM,ar,u,as,at,aN,aO int64
au=m.G0
av=m.G4
if au-av<65536{base.Wasm_trap_unreachable()
for{}
}else{aw=m.G0
b=aw-32
m.G0=b
ax= *_i32(a,uint32(l1)+52)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,6,b,0)
a=m.M
az=m.ExcPending
if az!=0{return
}
if ay<=5{*_i32(a,uint32(l1)+12)=3
}else{e= *_i32(a,uint32(b)+12)
if e==0{*_i32(a,uint32(l1)+12)=3
}else{P=e>>31
c=e^P-P
if c!=65536{v= *_i32(a,uint32(b))
w=0
af=base.I64_extend_i32_s(c)
aA=base.B2i32(c<w)
if c<w{q=0-af
}else{q=af
}
if q==0{x=2147483647
}else{ag=base.I64_extend_i32_s(v)
if v<0{ah=0-ag
}else{ah=ag
}
aJ=base.I64_div_u_s(ah<<16+int64(uint64(q)>>1),q)
x=base.I32_wrap_i64(aJ)
}
if base.B2i32(v<0)^aA!=0{Q=w-x
}else{Q=x
}
*_i32(a,uint32(b))=Q
y= *_i32(a,uint32(b)+4)
z=0
ai=base.I64_extend_i32_s(c)
aB=base.B2i32(c<z)
if c<z{r=0-ai
}else{r=ai
}
if r==0{A=2147483647
}else{aj=base.I64_extend_i32_s(y)
if y<0{ak=0-aj
}else{ak=aj
}
aK=base.I64_div_u_s(ak<<16+int64(uint64(r)>>1),r)
A=base.I32_wrap_i64(aK)
}
if base.B2i32(y<0)^aB!=0{R=z-A
}else{R=A
}
*_i32(a,uint32(b)+4)=R
B= *_i32(a,uint32(b)+8)
C=0
al=base.I64_extend_i32_s(c)
aC=base.B2i32(c<C)
if c<C{s=0-al
}else{s=al
}
if s==0{D=2147483647
}else{am=base.I64_extend_i32_s(B)
if B<0{an=0-am
}else{an=am
}
aL=base.I64_div_u_s(an<<16+int64(uint64(s)>>1),s)
D=base.I32_wrap_i64(aL)
}
if base.B2i32(B<0)^aC!=0{S=C-D
}else{S=D
}
*_i32(a,uint32(b)+8)=S
E= *_i32(a,uint32(b)+16)
F=0
ao=base.I64_extend_i32_s(c)
aD=base.B2i32(c<F)
if c<F{t=0-ao
}else{t=ao
}
if t==0{G=2147483647
}else{ap=base.I64_extend_i32_s(E)
if E<0{aq=0-ap
}else{aq=ap
}
aM=base.I64_div_u_s(aq<<16+int64(uint64(t)>>1),t)
G=base.I32_wrap_i64(aM)
}
if base.B2i32(E<0)^aD!=0{T=F-G
}else{T=G
}
*_i32(a,uint32(b)+16)=T
H= *_i32(a,uint32(b)+20)
I=0
ar=base.I64_extend_i32_s(c)
aE=base.B2i32(c<I)
if c<I{u=0-ar
}else{u=ar
}
if u==0{J=2147483647
}else{as=base.I64_extend_i32_s(H)
if H<0{at=0-as
}else{at=as
}
aN=base.I64_div_u_s(at<<16+int64(uint64(u)>>1),u)
J=base.I32_wrap_i64(aN)
}
if base.B2i32(H<0)^aE!=0{U=I-J
}else{U=J
}
*_i32(a,uint32(b)+20)=U
aF= *_i32(a,uint32(b)+12)
if aF<0{K= -65536
}else{K=65536
}
*_i32(a,uint32(b)+12)=K
V=K
}else{V=e
}
aG= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+440)=aG
*_i32(a,uint32(l0)+452)=V
aO= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l0)+444)=base.I64_rotl(aO,int64(32))
d=l0+440
L=0
if d==L{O=L
}else{f= *_i32(a,uint32(d)+4)
g=31
W=f>>(uint(g)%32)
h= *_i32(a,uint32(d))
X=h>>(uint(g)%32)
i= *_i32(a,uint32(d)+8)
Y=i>>(uint(g)%32)
j= *_i32(a,uint32(d)+12)
Z=j>>(uint(g)%32)
N=f^W-W|(h^X-X)|(i^Y-Y)|(j^Z-Z)
if N<=0{O=L
}else{if 32768<=uint32(N){k=17-base.I32_clz(N)
l=j>>(uint(k)%32)
n=h>>(uint(k)%32)
o=i>>(uint(k)%32)
p=f>>(uint(k)%32)
}else{l=j
n=h
o=i
p=f
}
aa=0
ab=o*p
ac=l*n
ad=ac-ab
if ad<aa{ae=aa-(ab+ac)
}else{ae=ad
}
O=base.B2i32(uint32(int32(uint32(o*o+l*l+p*p+n*n)>>5))<uint32(ae))
}
}
if O==0{*_i32(a,uint32(l1)+12)=3
}else{aH=int32(*_i16(a,uint32(b)+18))
*_i32(a,uint32(l0)+456)=aH
aI=int32(*_i16(a,uint32(b)+22))
*_i32(a,uint32(l0)+460)=aI
}
}
}
m.G0=b+32
return
}
}
func Fn31512(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,K,b,n,p,i,L,j,A,N,q,r,s,c,g,B int32
var C,D,E,F,G,t,d,u,H,v,k,O,l,I,P,w int32
var x,y,h,Q,R,o,J,e,f int32
z=0
K=m.G0
b=K-16
m.G0=b
n= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0))
if uint32(n)<=uint32(p){s=p
goto d
}
i=p
g:L=int32(*_u8(a,uint32(i)))
switch L{case 0,9,10,12,13,32:q=i
goto b
default:s=i
case 37:goto h
}
d: *_i32(a,uint32(l0))=s
c= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=g
if uint32(c)<=uint32(g){goto i
}
B=int32(*_u8(a,uint32(g)))
if B==91{goto j
}
if B!=123{goto k
}
C=125
l:D=g+1
*_i32(a,uint32(b)+12)=D
E=D
F=C
G=0
m:t=E
d=0
u=l2
n:if uint32(c)<=uint32(t){e=t
f=d
goto a
}
H=b+12
v= *_i32(a,uint32(H))
if uint32(c)<=uint32(v){y=v
goto e
}
k=v
o:O=int32(*_u8(a,uint32(k)))
switch O{case 0,9,10,12,13,32:w=k
goto c
default:y=k
case 37:goto p
}
e: *_i32(a,uint32(H))=y
h= *_i32(a,uint32(b)+12)
if uint32(c)<=uint32(h){goto q
}
Q=int32(*_u8(a,uint32(h)))
if Q==F{goto r
}
if l2==0{goto f
}
if d<l1{goto f
}
e=h
f=d
a: *_i32(a,uint32(l0))=e
m.G0=b+16
return f
s:s=r
goto d
b:r=q+1
if uint32(r)<uint32(n){i=r
goto g
}
goto s
h:j=i+1
A=37
t:switch A-10{case 0,3:goto u
default:}
if n!=j{goto v
}
q=n
goto b
u:q=j-1
goto b
v:N=int32(*_u8(a,uint32(j)))
j=j+1
A=N
goto t
i:e=g
f=z
goto a
j:C=93
goto l
k:E=g
F=z
G=1
goto m
w:e=o
f=J
goto a
x:y=x
goto e
c:x=w+1
if uint32(x)<uint32(c){k=x
goto o
}
goto x
p:l=k+1
I=37
y:switch I-10{case 0,3:goto z
default:}
if c!=l{goto A
}
w=c
goto c
z:w=l-1
goto c
A:P=int32(*_u8(a,uint32(l)))
l=l+1
I=P
goto y
q:e=h
f=d
goto a
r:e=h+1
f=d
goto a
f:R=Fn31508(m,b+12,c,l3)
a=m.M
if l2!=0{goto B
}
C:o= *_i32(a,uint32(b)+12)
if o==h{goto D
}
J=d+1
if G==0{t=o
d=J
u=u+4
goto n
}
goto w
B: *_i32(a,uint32(u))=R
goto C
D:e=o
f= -1
goto a
}
func Fn32075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,i,b,o,p,f,q,r,s,t,j,u,k,v,w,x int32
var c,y,l,g,z,e,h,A,n,B int32
d=l2
i=l3
if uint32(d)<65536{goto d
}
b=2
e:o= *_i32(a,uint32(l4))
if 0<o{goto a
}
if l1!=0{goto b
}
p= *_i32(a,uint32(l0)+124)
f=p-b
if f<0{goto b
}
*_i32(a,uint32(l0)+124)=f
q= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=q+b
c=f
c:y= *_i32(a,uint32(l0)+84)
l=int32(*_u8(a,uint32(l0)))
if l!=0{goto f
}
g=l0+84
g:z= *_i32(a,uint32(l0)+4)
if l!=0{goto h
}
e=l0+4
i:if uint32(d)<=65535{goto j
}
h=1
A=int32(uint32(d)>>10)-10304
*_u16(a,uint32(e+c<<(uint(h)%32)))=uint16(A)
n=c+h
B=d&1023|56320
*_u16(a,uint32(e+n<<(uint(h)%32)))=uint16(B)
*_u8(a,uint32(n+g))=uint8(i)
k: *_u8(a,uint32(g+c))=uint8(i)
a:return b
d:b=1
goto e
b:r= *_i32(a,uint32(l0)+128)
if l1!=r{goto l
}
s= *_i32(a,uint32(l0)+8)
t=int32(*_u8(a,uint32(l0)))
if t!=0{goto m
}
j=40
n:u= *_i32(a,uint32(l0)+124)
k=u+l1
if!(j-k<b){*_i32(a,uint32(l0)+128)=l1+b
c=k
goto c
}
l:v=Fn32076(m,l0,l1,b,l4)
a=m.M
w=m.ExcPending
if w!=0{goto o
}
x= *_i32(a,uint32(l4))
if 0<x{goto a
}
c=v
goto c
m:j=s
goto n
o:return 0
f:g=y
goto g
h:e=z
goto i
j: *_u16(a,uint32(e+c<<1))=uint16(d)
goto k
}
func Fn32290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,b,c,q,r,i,e,j,k,s,l,t,u,f,n int32
var v,w,x,y,z,g,A,B,C,D,E,F,d,G,o,H int32
var I,J int32
_=I
h=0
p=m.G0
b=p-32
m.G0=b
if l0==l1{goto b
}
c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
e:z= *_i32(a,uint32(l1)+4)
if z!=0{goto f
}
*_i32(a,uint32(l0)+4)=0
g:E=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(E)
F=int32(*_u16(a,uint32(l1)+8))
*_u16(a,uint32(l0)+8)=uint16(F)
b:m.G0=b+32
return l0
d:q= *_i32(a,uint32(c)+52)
Fn33742(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i= *_i32(a,uint32(c)+4)
if 0<i{goto h
}
i:v=int32(*_u8(a,uint32(c)+16))
if v!=0{goto j
}
k:Fn33742(m,c)
a=m.M
y=m.ExcPending
if y==0{goto e
}
a:return 0
h:e=h
j=i
k=h
l:s= *_i32(a,uint32(c)+8)
l= *_i32(a,uint32(s+e))
if l!=0{goto m
}
f=j
n:n=k+1
if n<f{e=e+4
j=f
k=n
goto l
}
goto i
m:Fn33742(m,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+4)
f=u
goto n
j:w= *_i32(a,uint32(c)+8)
Fn34280(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto k
c:d=b+12
G=17
*_u8(a,uint32(d)+10)=uint8(G)
o=0
*_u16(a,uint32(d)+8)=uint16(o)
*_i32(a,uint32(d)+4)=o
*_i32(a,uint32(d))=25849780
Fn32292(m,l0,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn32298(m,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=25895776
g=Fn34278(m,64)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{goto o
}
B= *_i32(a,uint32(l1)+4)
Fn32291(m,g,B,b+28)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+4)=g
D= *_i32(a,uint32(b)+28)
if 0<D{goto c
}
goto g
o: *_i32(a,uint32(l0)+4)=0
goto c
}
func Fn32390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,j,k,n,i,l,g,h,o,c,p,d,q,e int32
_,_=n,p
f= *_i32(a,uint32(l0))
if l1==0{goto g
}
b=int32(*_u16(a,uint32(f)))
j=48
k=l2+j
if base.B2i32(uint32((b-j)&65535)<=9)&base.B2i32(uint32(b)<uint32(k))!=0{goto c
}
n=base.B2i32(uint32(l2)<11)
if uint32(l2)<11{goto d
}
if uint32(b)<97{goto d
}
if uint32(b)<uint32(l2+87){goto c
}
d:if uint32(l2)<11{goto e
}
if uint32(b)<65{goto e
}
if uint32(b)<uint32(l2+55){goto c
}
e:d=f+2
b: *_i32(a,uint32(l0))=d
q= *_i32(a,uint32(l3))
e=base.B2i32(d==q)
a:return e
g:d=f+2
goto b
c:i=f+2
*_i32(a,uint32(l0))=i
l= *_i32(a,uint32(l3))
if l==i{goto h
}
g=0
h=f+4
if h==l{e=g
goto a
}
o=int32(*_u16(a,uint32(i)))
if o!=l1{e=g
goto a
}
c=int32(*_u16(a,uint32(h)))
if base.B2i32(uint32((c-48)&65535)<=9)&base.B2i32(uint32(c)<uint32(k))!=0{d=h
goto b
}
p=base.B2i32(uint32(l2)<11)
if uint32(l2)<11{goto f
}
if uint32(c)<97{goto f
}
if uint32(c)<uint32(l2+87){d=h
goto b
}
f:if uint32(l2)<11{e=g
goto a
}
if uint32(c)<65{e=g
goto a
}
if uint32(l2+55)<=uint32(c){e=g
goto a
}
d=h
goto b
h:return 1
}
func Fn32843(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n int64
var d,o,p,e,q,r,f,s,t,u,v,g,w,x,y,z int32
var h,A,B,C,D,b,i,j,c,E,F,G,H int32
_,_=o,q
k= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=k
d=12
o=Fn35529(m,l0+d,l1+d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=76
q=Fn35529(m,l0+e,l1+e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
l= *_i64(a,uint32(l1)+148)
*_i64(a,uint32(l0)+148)=l
n= *_i64(a,uint32(l1)+140)
*_i64(a,uint32(l0)+140)=n
f= *_i32(a,uint32(l0)+156)
if f!=0{goto c
}
d:v= *_i32(a,uint32(l1)+156)
*_i32(a,uint32(l0)+156)=v
*_i32(a,uint32(l1)+156)=0
g= *_i32(a,uint32(l0)+160)
if g!=0{goto e
}
f:z= *_i32(a,uint32(l1)+160)
*_i32(a,uint32(l0)+160)=z
*_i32(a,uint32(l1)+160)=0
h= *_i32(a,uint32(l0)+164)
if h!=0{goto g
}
h:D= *_i32(a,uint32(l1)+164)
*_i32(a,uint32(l0)+164)=D
*_i32(a,uint32(l1)+164)=0
b= *_i32(a,uint32(l0)+168)
if b!=0{goto i
}
j:H= *_i32(a,uint32(l1)+168)
*_i32(a,uint32(l0)+168)=H
*_i32(a,uint32(l1)+168)=0
return l0
a:return 0
c:s=Fn35414(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn33742(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
e:w=Fn35414(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
g:A=Fn35414(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn33742(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto h
i:i=b-4
j= *_i32(a,uint32(i))
if j!=0{goto k
}
b:Fn33742(m,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto j
k:c=j<<6+b+ -64
l:E=Fn35521(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b!=E{c=c+ -64
goto l
}
goto b
goto b
}
func Fn33295(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var H,I,o,c,d,g,e,J,h,K,f,p,q,i,r,s int32
var t,u,v,w,x,L,j,y,k,b,z,N,A,O,B,l int32
var P,n,C,D,Q,E,R,S,F,T,G,U int32
H= *_i32(a,uint32(l5))
if 0<H{goto a
}
I= *_i32(a,uint32(l2)+8)
o=int32(*_i16(a,uint32(l2)+4))
if o<0{goto d
}
c=o>>5
e:d=c&(c>>31)
g=c-d
e=int32(*_i16(a,uint32(l2)+4))
if e&1!=0{x= -1
goto f
}
J= *_i32(a,uint32(l2)+16)
if e&2!=0{goto g
}
h=J
h:K= *_i32(a,uint32(l2)+8)
if e<0{goto i
}
f=e>>5
j:if d<f{goto k
}
p=f
l:q=0
if q<=d{goto m
}
i=q
n:r=f-i
if g<r{goto o
}
s=r
p:t=0
if t<=g{goto q
}
u=t
r:v=Fn35764(m,h+i<<1,u,25879844,2)
a=m.M
if v!=0{goto s
}
w= -1
t:x=w
f:if x==0{goto u
}
L= *_i32(a,uint32(l5))
if 0<L{goto a
}
j= *_i32(a,uint32(l0)+112)
if j==0{goto a
}
y= *_i32(a,uint32(j))
if y!=0{goto v
}
w: *_i32(a,uint32(l5))=1
a:return l3
c:Fn33290(m,l0,l1,b,l3,l5)
a=m.M
U=m.ExcPending
if U!=0{goto x
}
return l3
d:c=I
goto e
g:h=l2+6
goto h
i:f=K
goto j
k:p=d
goto l
m:i=p
goto n
o:s=g
goto p
q:u=s
goto r
s:w=(v-h)>>1
goto t
u: *_i32(a,uint32(l5))=1
return l3
v:k=j+4
b=y
y:z=int32(*_u16(a,uint32(b)+8))
if z&1!=0{goto z
}
A=int32(*_u16(a,uint32(l2)+4))
if A&1!=0{goto b
}
O= *_i32(a,uint32(b)+12)
B=base.I32_extend16_s(z)
if B<0{goto A
}
l=B>>5
B:P= *_i32(a,uint32(l2)+8)
n=base.I32_extend16_s(A)
if n<0{goto C
}
C=n>>5
D:if l!=C{goto b
}
D=b+4
Q= *_i32(a,uint32(l2)+16)
if n&2!=0{goto E
}
E=Q
F:R= *_i32(a,uint32(D)+16)
S=int32(*_u16(a,uint32(D)+4))
if S&2!=0{goto G
}
F=R
H:T=Fn37983(m,F,E,l<<1)
a=m.M
if T==0{goto c
}
b:G= *_i32(a,uint32(k))
if G!=0{k=k+4
b=G
goto y
}
goto w
z:N=int32(*_u16(a,uint32(l2)+4))
if N&1==0{goto b
}
goto c
A:l=O
goto B
C:C=P
goto D
E:E=l2+6
goto F
G:F=b+10
goto H
x:return 0
}
func Fn33296(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var H,I,o,c,d,g,e,J,h,K,f,p,q,i,r,s int32
var t,u,v,w,x,L,j,y,k,b,z,N,A,O,B,l int32
var P,n,C,D,Q,E,R,S,F,T,G,U int32
H= *_i32(a,uint32(l5))
if 0<H{goto a
}
I= *_i32(a,uint32(l2)+8)
o=int32(*_i16(a,uint32(l2)+4))
if o<0{goto d
}
c=o>>5
e:d=c&(c>>31)
g=c-d
e=int32(*_i16(a,uint32(l2)+4))
if e&1!=0{x= -1
goto f
}
J= *_i32(a,uint32(l2)+16)
if e&2!=0{goto g
}
h=J
h:K= *_i32(a,uint32(l2)+8)
if e<0{goto i
}
f=e>>5
j:if d<f{goto k
}
p=f
l:q=0
if q<=d{goto m
}
i=q
n:r=f-i
if g<r{goto o
}
s=r
p:t=0
if t<=g{goto q
}
u=t
r:v=Fn35764(m,h+i<<1,u,25879844,2)
a=m.M
if v!=0{goto s
}
w= -1
t:x=w
f:if x==0{goto u
}
L= *_i32(a,uint32(l5))
if 0<L{goto a
}
j= *_i32(a,uint32(l0)+112)
if j==0{goto a
}
y= *_i32(a,uint32(j))
if y!=0{goto v
}
w: *_i32(a,uint32(l5))=1
a:return l3
c:Fn33293(m,l0,l1,b,l3,l5)
a=m.M
U=m.ExcPending
if U!=0{goto x
}
return l3
d:c=I
goto e
g:h=l2+6
goto h
i:f=K
goto j
k:p=d
goto l
m:i=p
goto n
o:s=g
goto p
q:u=s
goto r
s:w=(v-h)>>1
goto t
u: *_i32(a,uint32(l5))=1
return l3
v:k=j+4
b=y
y:z=int32(*_u16(a,uint32(b)+8))
if z&1!=0{goto z
}
A=int32(*_u16(a,uint32(l2)+4))
if A&1!=0{goto b
}
O= *_i32(a,uint32(b)+12)
B=base.I32_extend16_s(z)
if B<0{goto A
}
l=B>>5
B:P= *_i32(a,uint32(l2)+8)
n=base.I32_extend16_s(A)
if n<0{goto C
}
C=n>>5
D:if l!=C{goto b
}
D=b+4
Q= *_i32(a,uint32(l2)+16)
if n&2!=0{goto E
}
E=Q
F:R= *_i32(a,uint32(D)+16)
S=int32(*_u16(a,uint32(D)+4))
if S&2!=0{goto G
}
F=R
H:T=Fn37983(m,F,E,l<<1)
a=m.M
if T==0{goto c
}
b:G= *_i32(a,uint32(k))
if G!=0{k=k+4
b=G
goto y
}
goto w
z:N=int32(*_u16(a,uint32(l2)+4))
if N&1==0{goto b
}
goto c
A:l=O
goto B
C:C=P
goto D
E:E=l2+6
goto F
G:F=b+10
goto H
x:return 0
}
func Fn33345(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,G,H,I,J,j,K,k,L,l,d,N,e,n,o,O int32
var p,P,Q,q,R,r,S,s,T,t,f,U,g,u,v,V int32
var w,W,X,x,Y,y,z,A,B,Z,aa,C,D,h,ab,ac int32
var E,F,i,ad,b int32
c=0
G=Fn31849(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if G==0{b=c
goto a
}
I= *_i32(a,uint32(l0)+228)
J= *_i32(a,uint32(l1)+228)
if I!=J{b=c
goto a
}
j=int32(*_u16(a,uint32(l0)+100))
if j&1!=0{goto e
}
k=int32(*_u16(a,uint32(l1)+100))
if k&1!=0{b=c
goto a
}
L= *_i32(a,uint32(l0)+104)
l=base.I32_extend16_s(j)
if l<0{goto f
}
d=l>>5
g:N= *_i32(a,uint32(l1)+104)
e=base.I32_extend16_s(k)
if e<0{goto h
}
n=e>>5
i:if d!=n{b=c
goto a
}
o=l0+96
O= *_i32(a,uint32(l1)+112)
if e&2!=0{goto j
}
p=O
k:P= *_i32(a,uint32(o)+16)
Q=int32(*_u16(a,uint32(o)+4))
if Q&2!=0{goto l
}
q=P
m:R=Fn37983(m,q,p,d<<1)
a=m.M
if base.B2i32(R==0)==0{b=c
goto a
}
n:r=int32(*_u16(a,uint32(l0)+164))
if r&1!=0{goto o
}
s=int32(*_u16(a,uint32(l1)+164))
if s&1!=0{b=c
goto a
}
T= *_i32(a,uint32(l0)+168)
t=base.I32_extend16_s(r)
if t<0{goto p
}
f=t>>5
q:U= *_i32(a,uint32(l1)+168)
g=base.I32_extend16_s(s)
if g<0{goto r
}
u=g>>5
s:if f!=u{b=c
goto a
}
v=l0+160
V= *_i32(a,uint32(l1)+176)
if g&2!=0{goto t
}
w=V
u:W= *_i32(a,uint32(v)+16)
X=int32(*_u16(a,uint32(v)+4))
if X&2!=0{goto v
}
x=W
w:Y=Fn37983(m,x,w,f<<1)
a=m.M
if base.B2i32(Y==0)==0{b=c
goto a
}
x:y=232
z=l0+y
A=l1+y
B=9844351
Z=int32(*_u8(a,uint32(A)+4))
switch Z{case 0:h=B
goto b
case 1:goto y
case 2:goto z
default:}
A:base.Wasm_trap_unreachable()
for{}
a:return b
d:return 0
e:K=int32(*_u16(a,uint32(l1)+100))
if K&1!=0{goto n
}
b=c
goto a
f:d=L
goto g
h:n=N
goto i
j:p=l1+102
goto k
l:q=l0+102
goto m
o:S=int32(*_u16(a,uint32(l1)+164))
if S&1!=0{goto x
}
b=c
goto a
p:f=T
goto q
r:u=U
goto s
t:w=l1+166
goto u
v:x=l0+166
goto w
B:b=base.B2i32(ad==0)
goto a
c:ad=Fn37990(m,h,i)
a=m.M
goto B
C:i=l0+251
goto c
b:ab=int32(*_u8(a,uint32(z)+4))
switch ab{case 0:i=B
goto c
case 1:goto C
case 2:goto D
default:goto A
}
y:h=l1+251
goto b
z:aa= *_i32(a,uint32(A)+28)
C= *_i32(a,uint32(aa)+4)
if C!=0{goto E
}
D=9844351
F:h=D
goto b
E:D=C
goto F
D:ac= *_i32(a,uint32(z)+28)
E= *_i32(a,uint32(ac)+4)
if E!=0{goto G
}
F=9844351
H:i=F
goto c
G:F=E
goto H
}
func Fn33484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var W,X,Y,b,Z,aa,ab,ac,d,B,ad,C,e,D,q,ae int32
var af,k,ag,E,r,ah,ai,f,l,F,s,G,aj,H,ak,al int32
var I,J,K,am,g,an,ao,ap,L,N,t,u,v,O,n,P int32
var aq,h,c,w,ar,Q,i,R,x,as,at,o,au,y,av,aw int32
var j,p,S,z,T,ax,U,ay,az,V,A int32
W=m.G0
X=m.G4
if W-X<65536{goto g
}
Y=m.G0
b=Y-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
Z= *_i32(a,uint32(l2))
aa= *_i32(a,uint32(Z)+44)
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,b+4,l2,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto h
}
ac= *_i32(a,uint32(l4))
if 0<ac{goto d
}
d=b+4
B=0
ad= *_i32(a,uint32(d)+16)
if ad<=B{J=B
goto i
}
C= *_i32(a,uint32(d))
if C!=0{goto j
}
k= *_i32(a,uint32(l2)+4)
ag= *_i32(a,uint32(d)+4)
E=0
r= *_i32(a,uint32(ag+E))
if E<=r{goto k
}
ai= *_i32(a,uint32(k)+12)
f=k
l=ai+r&2147483647
b: *_i32(a,uint32(b+28))=l
F= *_i32(a,uint32(d)+8)
if F!=0{goto l
}
ak= *_i32(a,uint32(d)+12)
al= *_i32(a,uint32(ak+0))
I=al
m: *_i32(a,uint32(l2)+12)=I
J=1
i:if J==0{goto d
}
K=0
n:am= *_i32(a,uint32(l4))
if 0<am{n= -1
goto e
}
g= *_i32(a,uint32(b)+28)
an=int32(*_u8(a,uint32(g)))
if an!=115{goto a
}
ao=int32(*_u8(a,uint32(g)+1))
if ao!=101{goto a
}
ap=int32(*_u8(a,uint32(g)+2))
if ap!=116{goto a
}
L=int32(*_u8(a,uint32(g)+3))
if L==0{goto a
}
N=0
t=L
u=g+4
o:if 9<uint32((t-48)&255){goto a
}
v=N*10+t&255-48
O=int32(*_u8(a,uint32(u)))
if O!=0{N=v
t=O
u=u+1
goto o
}
if v!=0{n=v
goto e
}
a: *_i32(a,uint32(l4))=3
n= -1
e:P= *(*int32)(unsafe.Add(a,_consts[176]))
aq= *_i32(a,uint32(P)+8)
if aq<n{goto p
}
q:h=b+4
c=K+1
w=0
if c<w{A=w
goto f
}
ar= *_i32(a,uint32(h)+16)
if ar<=c{A=w
goto f
}
Q= *_i32(a,uint32(h))
if Q!=0{goto r
}
o= *_i32(a,uint32(l2)+4)
au= *_i32(a,uint32(h)+4)
y= *_i32(a,uint32(au+c<<2))
if 0<=y{goto s
}
aw= *_i32(a,uint32(o)+12)
j=o
p=aw+y&2147483647
c: *_i32(a,uint32(b+28))=p
S= *_i32(a,uint32(h)+8)
if S!=0{goto t
}
ay= *_i32(a,uint32(h)+12)
az= *_i32(a,uint32(ay+c<<2))
V=az
u: *_i32(a,uint32(l2)+12)=V
A=1
f:if A!=0{K=c
goto n
}
d:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
h:return
j:e= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(e)+20)
q=int32(*_u16(a,uint32(C+0)))
if!(q<D){af= *_i32(a,uint32(e)+12)
f=e
l=af+q-D
goto b
}
ae= *_i32(a,uint32(e)+4)
f=e
l=ae+q
goto b
k:ah= *_i32(a,uint32(k)+4)
f=k
l=ah+r
goto b
l:s=int32(*_u16(a,uint32(F+0)))
G= *_i32(a,uint32(f)+32)
if G<=s{goto v
}
H=s
w:I=H|1610612736
goto m
v:aj= *_i32(a,uint32(f)+28)
H=aj+(s-G)
goto w
p: *_i32(a,uint32(P)+8)=n
goto q
r:i= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(i)+20)
x=int32(*_u16(a,uint32(Q+c<<1)))
if!(x<R){at= *_i32(a,uint32(i)+12)
j=i
p=at+x-R
goto c
}
as= *_i32(a,uint32(i)+4)
j=i
p=as+x
goto c
s:av= *_i32(a,uint32(o)+4)
j=o
p=av+y
goto c
t:z=int32(*_u16(a,uint32(S+c<<1)))
T= *_i32(a,uint32(j)+32)
if T<=z{goto x
}
U=z
y:V=U|1610612736
goto u
x:ax= *_i32(a,uint32(j)+28)
U=ax+(z-T)
goto y
}
func Fn33635(m*base.Module,l0 int32)int32{a:=m.M
var c,u,b,e,v,d,w,f,i,j,x,k,l,n,y,z int32
var A,B,o,C,D,E,F,G,H,p,I,J,g,K,h,q int32
var L,r,s,t,N,O int32
var P int64
_,_=I,N
c=0
u=m.G0
b=u-96
m.G0=b
e= *_i32(a,uint32(l0))
v=2
*_u16(a,uint32(b)+28)=uint16(v)
*_i32(a,uint32(b)+24)=26254004
d= *_i32(a,uint32(e))
if d!=0{goto b
}
l=c
n=c
c: *_i32(a,uint32(b)+92)=n
*_i32(a,uint32(b)+88)=l
P= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=P
Fn35561(m,b+24,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=38
*_u16(a,uint32(b)+88)=uint16(z)
A=Fn35502(m,b+24,b+88,0,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o= *_i32(a,uint32(e)+4)
C=Fn35502(m,A,o,0,-1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=35
*_u16(a,uint32(b)+88)=uint16(E)
F=Fn35502(m,C,b+88,0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(e)+8))
if H!=0{goto d
}
p=83
e: *_u16(a,uint32(b)+88)=uint16(p)
I=Fn35502(m,F,b+88,0,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+12)=o
g=b+24
K= *_i32(a,uint32(g)+16)
h=int32(*_i16(a,uint32(g)+4))
if h&2!=0{goto f
}
q=K
g:L= *_i32(a,uint32(g)+8)
if h<0{goto h
}
r=h>>5
i:s=Fn35782(m,q,r)
a=m.M
if uint32(s)<=1{goto j
}
t=s
k:N=Fn35521(m,b+24)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
m.G0=b+96
return t
b:w=int32(*_u16(a,uint32(d)))
if w==0{goto l
}
f=d+2
i=c
m:j=i+1
x=int32(*_u16(a,uint32(f)))
if x!=0{f=f+2
i=j
goto m
}
k=j
n:l=d
n=k
goto c
l:k=c
goto n
a:return 0
d:p=76
goto e
f:q=b+30
goto g
h:r=L
goto i
j:t=1
goto k
}
func Fn33985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,j,C,g,aa,D,k,b,h,l,n,ab,o,E,p,F int32
var ac,q,i,G,H,r,I,J,K,d,ad,L,s,ae,e,af int32
var t,u,N,O,v,P,w,Q,R,S,T,U,f,V,x,y int32
var z,ag,ah,W,X,A,Y,B,ai,aj,c int32
Z= *_i32(a,uint32(l1)+28)
j=int32(*_i16(a,uint32(l1)+24))
if j<0{goto e
}
C=j>>5
f:g= *_i32(a,uint32(l1)+92)
aa= *_i32(a,uint32(l0)+28)
D=int32(*_u16(a,uint32(l0)+24))
k=base.I32_extend16_s(D)
if k<0{goto g
}
b=k>>5
h:h= *_i32(a,uint32(l0)+92)
if D&1!=0{goto i
}
l=l1+20
n=g-h
ab= *_i32(a,uint32(l0)+36)
if k&2!=0{goto j
}
o=ab
k:E=0
if E<b{goto l
}
p=E
m:F=int32(*_u16(a,uint32(l)+4))
if F&1!=0{f=255
goto b
}
ac= *_i32(a,uint32(l)+8)
q=base.I32_extend16_s(F)
if q<0{goto n
}
i=q>>5
o:if n<i{goto p
}
G=i
q:H=0
if H<=n{goto r
}
r=H
s:I=i-r
if b<I{goto t
}
J=I
u:K=0
if K<=b{goto v
}
d=K
w:if o==0{goto x
}
ad= *_i32(a,uint32(l)+16)
L=b&(b>>31)<<1
s=o+L
if p<0{goto y
}
e=p
z:af=base.B2i32(d<e)
t=base.B2i32(e<d)-af
if d<e{goto A
}
u=e
B:if u<=0{f=t
goto b
}
if q&2!=0{goto C
}
N=ad
D:O=r<<1+N
if O==s{f=t
goto b
}
v=O
P=u+1
w=s
E:Q=int32(*_u16(a,uint32(v)))
R=int32(*_u16(a,uint32(w)))
if Q==R{goto F
}
f=int32(uint32(Q-R)>>15)|1
b:V=base.I32_extend8_s(f)
G:x=V
H:y=C-g
z=b-h
if g!=h{goto c
}
if z!=y{goto c
}
if x!=0{goto c
}
ag= *_i32(a,uint32(l0)+96)
ah= *_i32(a,uint32(l1)+96)
if ah<ag{goto c
}
W=1
X=int32(*_u8(a,uint32(l0)+100))
A=int32(*_u8(a,uint32(l1)+100))
if X==A{c=W
goto a
}
if X&3==0{c=W
goto a
}
Y=0
if A&1==Y{c=Y
goto a
}
return int32(uint32(A&2)>>1)
e:C=Z
goto f
g:b=aa
goto h
i:x=(j^ -1)&1
goto H
j:o=l0+26
goto k
l:p=b
goto m
n:i=ac
goto o
p:G=n
goto q
r:r=G
goto s
t:J=b
goto u
v:d=J
goto w
x:V=base.I32_extend8_s(base.B2i32(d!=0))
goto G
y:ae=Fn35766(m,s+L)
a=m.M
e=ae
goto z
A:u=d
goto B
C:N=l1+26
goto D
F:S=2
T=1
U=P-T
if T<U{v=v+S
P=U
w=w+S
goto E
}
f=t
goto b
a:return c
c:B=0
if g<h{c=B
goto a
}
if y<=z{goto I
}
d:c=base.B2i32(x==0)
goto a
I:if z!=y{c=B
goto a
}
ai= *_i32(a,uint32(l0)+96)
aj= *_i32(a,uint32(l1)+96)
if aj<ai{c=B
goto a
}
goto d
goto d
}
func Fn34102(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,q,r,d,i,j,k,s,e,t,u,v,f,w,x int32
var y,l,g,z,A,B,h,C,D,E,F,n,G,o,b,H int32
c=l1
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
d= *_i32(a,uint32(l0))
if c<0{goto f
}
if c!=0{goto g
}
k= *_i32(a,uint32(l0)+8)
s=int32(*_i8(a,uint32(l0)+24))
if 0<=s{g=k
goto b
}
e=k
h:t= *_i32(a,uint32(l0)+4)
if e<=t{o= -1
goto c
}
u= *_i32(a,uint32(d))
v= *_i32(a,uint32(u)+40)
f=m.T0[v].(func(*base.Module,int32,int32)int32)(m,d,e-1)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
if f<0{goto i
}
y= *_i32(a,uint32(l0)+8)
if uint32(f)<65536{goto j
}
l= -2
k: *_i32(a,uint32(l0)+8)=y+l
b=f
a:H=m.G0
m.G0=H+32
return b
e:base.Wasm_trap_unreachable()
for{}
c:b=o
goto a
b:z= *_i32(a,uint32(l0)+12)
if g<z{goto l
}
G=1
*_u8(a,uint32(l0)+25)=uint8(G)
o= -1
goto c
f: *_u8(a,uint32(l0)+24)=uint8(c)
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=i
e=i
goto h
g: *_u8(a,uint32(l0)+24)=uint8(c)
j= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+8)=j
g=j
goto b
d:return 0
i:x= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+4)=x
b= -1
goto a
j:l= -1
goto k
l:A= *_i32(a,uint32(d))
B= *_i32(a,uint32(A)+40)
h=m.T0[B].(func(*base.Module,int32,int32)int32)(m,d,g)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
if h<0{goto m
}
F= *_i32(a,uint32(l0)+8)
if uint32(h)<65536{goto n
}
n=2
o: *_i32(a,uint32(l0)+8)=F+n
b=h
goto a
m:D=1
*_u8(a,uint32(l0)+25)=uint8(D)
E= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=E
b= -1
goto a
n:n=1
goto o
}
func Fn34262(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,u,v,w,x,h,i,y,d,j,z,A,B,C,e,k int32
var D,l,n,E,F,o,G,f,p,H,I,b,g,q,J,r int32
var K,s,t,L,N,O int32
_,_,_=w,E,N
c=l1+92
u=int32(*_u8(a,uint32(l1)+68))
if u!=0{goto c
}
h=int32(*_u16(a,uint32(l1)+96))
if h&1!=0{goto d
}
i=h&30
e: *_u16(a,uint32(l1)+96)=uint16(i)
y= *_i32(a,uint32(l1)+76)
if 0<y{goto f
}
g:f= *_i32(a,uint32(l1)+88)
if 0<f{goto h
}
b:L=1
*_u8(a,uint32(l1)+68)=uint8(L)
i:N=Fn35514(m,l0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
c:Fn35503(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35514(m,l0,c)
a=m.M
x=m.ExcPending
if x==0{return
}
a:return
d:i=2
goto e
f:d=0
j=0
j:z= *_i32(a,uint32(l1)+72)
A= *_i32(a,uint32(z+d))
B= *_i32(a,uint32(l1)+84)
C= *_i32(a,uint32(B+d))
e=A+C<<6
k=0
D= *_i32(a,uint32(e)+8)
l=int32(*_i16(a,uint32(e)+4))
if l<k{goto k
}
n=l>>5
l:E=Fn35560(m,c,e,k,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=j+1
G= *_i32(a,uint32(l1)+76)
if o<G{d=d+4
j=o
goto j
}
goto g
k:n=D
goto l
h:p=f<<2-4
H= *_i32(a,uint32(l1)+84)
I= *_i32(a,uint32(l1)+80)
b=p+H
g=I+p
q=f+1
m:J= *_i32(a,uint32(b))
r=J+1
*_i32(a,uint32(b))=r
K= *_i32(a,uint32(g))
if r<K{goto i
}
*_i32(a,uint32(b))=0
s=4
t=q-1
if 2<=uint32(t){b=b-s
g=g-s
q=t
goto m
}
goto b
goto b
}
func Fn34503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,B,C,b,D,E,n,F,f,G,o,p,H,q,I,r int32
var s,J,K,L,t,u,N,O,P,v,c,Q,g,h,R,w int32
var d,S,e,i,T,k,l,x,j,y,U int32
var z int64
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
b=C-48
m.G0=b
D= *_i32(a,uint32(l3))
if 0<D{goto g
}
n=int32(*_u16(a,uint32(l1)+4))
if n&17!=0{goto c
}
if l1==l2{goto c
}
F= *_i32(a,uint32(l1)+16)
if n&2!=0{goto h
}
f=F
i:if f!=0{goto j
}
c: *_i32(a,uint32(l3))=1
Fn35503(m,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+48
return l2
f:base.Wasm_trap_unreachable()
for{}
g:Fn35503(m,l2)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return 0
j:o=int32(*_u16(a,uint32(l2)+4))
if o&1!=0{goto k
}
p=o&30
l: *_u16(a,uint32(l2)+4)=uint16(p)
z=0
*_i64(a,uint32(b)+20)=z
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+28)=z
H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=H
q=0
*_u8(a,uint32(b)+36)=uint8(q)
I= *_i32(a,uint32(l1)+8)
r=int32(*_i16(a,uint32(l1)+4))
if r<q{goto m
}
s=r>>5
n:J=Fn34544(m,b+12,s,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto o
}
p:v= *_i32(a,uint32(b)+20)
if v==0{goto b
}
c= *_i32(a,uint32(b)+16)
Q= *_i32(a,uint32(b)+28)
g=(Q-v)>>1
if g< -1{goto d
}
h=int32(*_u16(a,uint32(c)+4))
if h&16==0{goto d
}
R= *_i32(a,uint32(c)+12)
w=h&2
if w!=0{goto q
}
d=R
r:if g== -1{goto s
}
if g<d{goto t
}
x=d
u:j=x
v:if j<=1023{goto w
}
*_i32(a,uint32(c)+8)=j
y=h| -32
x:U=y&65519
*_u16(a,uint32(c)+4)=uint16(U)
d:goto b
h:f=l1+6
goto i
k:p=2
goto l
m:s=I
goto n
o:L= *_i32(a,uint32(l1)+8)
t=int32(*_i16(a,uint32(l1)+4))
if t<0{goto y
}
u=t>>5
z:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+72)
m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,f,f+u<<1,b+12,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto p
y:u=L
goto z
q:d=29
goto r
s:S= *_i32(a,uint32(c)+16)
if w!=0{goto A
}
e=S
B:if d<=0{l=e
goto e
}
i=e
C:T=int32(*_u16(a,uint32(i)))
if T==0{l=i
goto e
}
k=i+2
if uint32(k)<uint32(e+d<<1){i=k
goto C
}
l=k
e:j=(l-e)>>1
goto v
A:e=c+6
goto B
t:x=g
goto u
w:y=h&31|j<<5
goto x
}
func Fn34880(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,n,e,f,w,x,c,b,g,h,y,o,i,z,p,q int32
var j,r,A,B,C,s,k,D,E,l,t,u,F,d,G,H int32
var I int32
v= *_i32(a,uint32(l0)+492)
n=l0+v<<4
e=n+496
f=int32(*_u16(a,uint32(n+502)))
w= *_i32(a,uint32(l0)+488)
if f<w{goto b
}
c=f*48
b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b)+52)
if g==0{goto c
}
o= *_i32(a,uint32(b)+28)
if c<=o{goto d
}
i=Fn34279(m,g,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i==0{goto e
}
*_i32(a,uint32(b)+52)=i
p=i
f: *_i32(a,uint32(b)+28)=c
q=c
j=p
g:r=l0+4
A= *_i32(a,uint32(l0)+484)
if r==A{goto h
}
s=q
k=j
i: *_i32(a,uint32(l0)+484)=k
D=base.I32_div_u_s(s,int32(24))
*_i32(a,uint32(l0)+488)=D
E=int32(*_u16(a,uint32(e)+6))
l=E
t=k
j:u=1
F=l+u
*_u16(a,uint32(e)+6)=uint16(F)
d=t+l*24
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=l2
G= *_i32(a,uint32(e)+12)
*_i32(a,uint32(d)+16)=G
H=0
*_u16(a,uint32(d)+12)=uint16(H)
I= *_i32(a,uint32(e))
*_i32(a,uint32(d)+8)=I
return u
b:x= *_i32(a,uint32(l0)+484)
l=f
t=x
goto j
c:h=Fn34278(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+52)=h
if h!=0{p=h
goto f
}
return 0
a:return 0
d:q=o
j=g
goto g
e:return 0
h:base.MemoryCopy(m,j,r,int32(480))
B= *_i32(a,uint32(b)+52)
C= *_i32(a,uint32(b)+28)
s=C
k=B
goto i
}
func Fn35074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,k,G,f,g,b,l,H,i,I,J,j,K,L,s,N int32
var t,u,O,v,w,n,x,y,z,A,B,e,P,C,c,h int32
var Q,o,R,S,D,p,T,U,E,q,F,V,r int32
d=l1
k=0
G=m.G0
f=G-16
m.G0=f
g= *_i32(a,uint32(l0+d<<2))
b=int32(*_u16(a,uint32(l3)))
l=f+12
if 65536<=b{goto h
}
i:i= *_i32(a,uint32(g)+52)
I=int32(*_u8(a,uint32(g)+200))
switch I{case 0:goto j
case 1:goto k
default:B= -1
}
l:e=B
c:if 0<e{goto m
}
V=1
*_u8(a,uint32(d+l5))=uint8(V)
r=k
d:m.G0=f+16
return r
a:y= *_i32(a,uint32(g)+224)
if y==0{goto n
}
z=Fn35056(m,y,b,l,k)
a=m.M
A=z>>31
B=z^A-A
goto l
h:H=int32(*_u8(a,uint32(g)+201))
if H&1==0{goto a
}
goto i
k:N= *_i32(a,uint32(g)+188)
t=2
u=1
O=int32(*_u16(a,uint32(i+b>>10<<(uint(u)%32))))
v= *_i32(a,uint32(i+int32(uint32(b)>>(uint(t)%32))&252+O<<(uint(t)%32)))
w=b&15
n=int32(*_u16(a,uint32(N+v<<5&2097120+w<<(uint(u)%32))))
if int32(uint32(v)>>(uint(w)%32))&65536==0{goto o
}
p: *_i32(a,uint32(l))=n
if uint32(n)<256{goto q
}
x=2
r:e=x
goto c
j:J= *_i32(a,uint32(g)+188)
j=1
K=int32(*_u16(a,uint32(i+b>>10<<(uint(j)%32))))
L=int32(*_u16(a,uint32(i+int32(uint32(b)>>3)&126+K<<(uint(j)%32))))
s=int32(*_u16(a,uint32(J+b&15<<(uint(j)%32)+L<<(uint(j)%32))))
if uint32(s&65535)<3072{goto a
}
*_i32(a,uint32(l))=s&255
e=1
goto c
o:if uint32(b-57344)<6400{goto s
}
if 131071<uint32(b-983040){goto a
}
s:if n==0{goto a
}
goto p
q:x=1
goto r
n:e=0
goto c
m: *_u8(a,uint32(l4))=uint8(d)
if d==0{c=l2
goto b
}
P=int32(*_u8(a,uint32(l0)+80))
if P==d{c=l2
goto b
}
*_u8(a,uint32(l2))=uint8(d)
C=l2+1
if uint32(d)<16{c=C
goto b
}
if e!=1{c=C
goto b
}
*_u8(a,uint32(l2)+1)=uint8(d)
c=l2+2
b:h= *_i32(a,uint32(f)+12)
if e==1{goto t
}
u:switch e-1{case 0:E=h
q=c
goto e
case 1:D=h
p=c
goto f
case 2:o=c
goto g
case 3:goto v
default:F=c
}
w:r=F-l2
goto d
t:if h&(int32(224)<<(uint(e<<3-8)%32))==0{r=k
goto d
}
goto u
e: *_u8(a,uint32(q))=uint8(E)
F=q+1
goto w
f:T=int32(uint32(D)>>8)
*_u8(a,uint32(p))=uint8(T)
U= *_i32(a,uint32(f)+12)
E=U
q=p+1
goto e
g:R=int32(uint32(h)>>16)
*_u8(a,uint32(o))=uint8(R)
S= *_i32(a,uint32(f)+12)
D=S
p=o+1
goto f
v:Q=int32(uint32(h)>>24)
*_u8(a,uint32(c))=uint8(Q)
o=c+1
goto g
}
func Fn35331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,r,c,f,s,k,g,l,n,t,u,v,w,x,d int32
var y,z,e,h,A,B,C,o,D,i int32
var p,q int64
j=0
b= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0))
if b==r{goto e
}
f:d=Fn34278(m,4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto b
}
p= *_i64(a,uint32(l1))
*_i32(a,uint32(d))=0
q=int64(uint64(p)>>32)
if q==0{goto b
}
Fn33742(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=base.I32_wrap_i64(q)
h=Fn34278(m,e+1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d))=h
if h==0{goto b
}
if e!=0{goto g
}
h:B= *_i32(a,uint32(d))
C=0
*_u8(a,uint32(B+e))=uint8(C)
b:o= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=o+1
D= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(D+o<<2))=d
i=d
c:return i
e:if b==8{goto i
}
c=b<<1
j:if c<=0{i=j
goto c
}
f=Fn34278(m,c<<2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{i=j
goto c
}
if b<=0{goto d
}
k= *_i32(a,uint32(l0)+8)
if b<k{goto k
}
g=k
l:if g<c{goto m
}
l=c
n:n=l<<2
if n==0{goto d
}
t= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,f,t,n)
d:u=int32(*_u8(a,uint32(l0)+12))
if u!=0{goto o
}
p:x=1
*_u8(a,uint32(l0)+12)=uint8(x)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=f
goto f
i:c=32
goto j
a:return 0
k:g=b
goto l
m:l=g
goto n
o:v= *_i32(a,uint32(l0)+4)
Fn34280(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto p
g:base.MemoryCopy(m,h,base.I32_wrap_i64(p),e)
goto h
}
func Fn35355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,f,g,b,h,i,r,c,s,j,k,t,d,e,u int32
var v,w,l,n,x,y,o int32
p= *_i32(a,uint32(l3))
if p<=0{goto c
}
d:return
c:q= *_i32(a,uint32(l3))
if q<=0{goto e
}
f:goto d
e:if 1114112<=uint32(l1){goto g
}
f= *_i32(a,uint32(l0)+40)
if f<=l1{goto h
}
i:n=Fn35356(m,l0,int32(uint32(l1)>>4))
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<=n{goto j
}
k: *_i32(a,uint32(l3))=7
b:goto f
g: *_i32(a,uint32(l3))=1
goto b
j:y= *_i32(a,uint32(l0)+12)
o=2
*_i32(a,uint32(y+n<<(uint(o)%32)+l1&15<<(uint(o)%32)))=l2
goto b
h:g=4
b=f>>(uint(g)%32)
h=(l1+512)&4193792
i=int32(uint32(h)>>(uint(g)%32))
r= *_i32(a,uint32(l0)+4)
if r<i{goto l
}
m:d=b
e=b<<2
n:u=0
*_u8(a,uint32(l0+d+52))=uint8(u)
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(v+e))=w
l=d+1
if l<i{d=l
e=e+4
goto n
}
*_i32(a,uint32(l0)+40)=h
goto i
l:c=Fn34278(m,278528)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto k
}
j= *_i32(a,uint32(l0))
k=b<<2
if k!=0{goto o
}
p:Fn34280(m,j)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+4)=69632
*_i32(a,uint32(l0))=c
goto m
}
a:return
o:base.MemoryCopy(m,c,j,k)
goto p
}
func Fn35434(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,l,d,n,e,b,f,o,p,q,c,i,r,s,t int32
var j,k,u int32
g= *_i32(a,uint32(l1)+16)
if g<=0{goto b
}
h= *_i32(a,uint32(l1)+8)
if h==0{goto b
}
Fn35406(m,l0,h,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:d= *_i32(a,uint32(l1)+44)
if d==0{goto c
}
n= *_i32(a,uint32(d)+4)
if n<=0{goto c
}
e=d
b=0
f:f=0
if b<f{c=f
goto d
}
o= *_i32(a,uint32(e)+4)
if o<=b{c=f
goto d
}
p= *_i32(a,uint32(e)+12)
q= *_i32(a,uint32(p+b<<2))
c=q
d:i= *_i32(a,uint32(l0)+44)
if i!=0{goto g
}
e:Fn35435(m,l0,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h:j=b+1
k= *_i32(a,uint32(l1)+44)
u= *_i32(a,uint32(k)+4)
if j<u{e=k
b=j
goto f
}
c:return
a:return
g:r=Fn35887(m,i,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if 0<=r{goto h
}
goto e
goto e
}
func Fn35697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,o,e,c,f,j,p,q,b,d,g,k,r,s,t,u int32
var v,h,w,l,n int32
i=0
o= *_i32(a,uint32(l2))
if o<=i{goto a
}
n=i
b:return n
a:e= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
if c&-268435456==1610612736{goto c
}
if uint32(c)<=268435455{goto d
}
*_i32(a,uint32(l2))=17
l=0
*_i32(a,uint32(l1))=l
n=l
goto b
c:f=c&268435455
j= *_i32(a,uint32(e)+28)
if f<j{goto e
}
q= *_i32(a,uint32(e)+8)
b=q+(f-j)<<1
f:d=int32(*_u16(a,uint32(b)))
if d&64512!=56320{goto g
}
if uint32(d)<=57326{goto h
}
if uint32(d)<=57342{goto i
}
t=int32(*_u16(a,uint32(b)+4))
u=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l1))=t|u<<16
return b+6
e:p= *_i32(a,uint32(e)+24)
b=p+f<<1
goto f
g:g=0
j:k=g+2
r=int32(*_u16(a,uint32(b+g)))
if r!=0{g=k
goto j
}
*_i32(a,uint32(l1))=(k-2)>>1
return b
h: *_i32(a,uint32(l1))=d&1023
return b+2
i:s=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(l1))=s|d<<16+537985024
return b+4
d:if c!=0{goto k
}
h=26272368
l:w= *_i32(a,uint32(h))
*_i32(a,uint32(l1))=w
return h+4
k:v= *_i32(a,uint32(e)+4)
h=v+c<<2
goto l
}
func Fn35765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,e,k,l,f,n,o,p,q,b,r,d,u,s int32
var v,g,t,c int32
if l1&63488!=55296{goto e
}
if l0==0{goto f
}
l=int32(*_u16(a,uint32(l0)))
if l==0{goto g
}
f=l0+2
if l1==l{goto h
}
o=int32(*_u16(a,uint32(f)))
if o!=0{p=o
goto b
}
return 0
a:return c
e:h=int32(*_u16(a,uint32(l0)))
if h==l1{c=l0
goto a
}
i=l0
j=h
i:if j==0{goto j
}
e=i+2
k=int32(*_u16(a,uint32(e)))
if k!=l1{i=e
j=k
goto i
}
c=e
goto a
j:return 0
f:return 0
g:return 0
b:q=l1&56320
b=l0
r=p
d=f
k:if l1!=r{goto c
}
if base.B2i32(q==55296)==0{goto l
}
s=int32(*_u16(a,uint32(b+4)))
if s&64512==56320{g=s
goto d
}
c=b+2
goto a
h:if l1&56320!=55296{c=l0
goto a
}
n=int32(*_u16(a,uint32(f)))
if n&64512!=56320{c=l0
goto a
}
p=n
goto b
m:return 0
d:t=2
if g!=0{b=b+t
r=g
d=d+t
goto k
}
goto m
c:v=int32(*_u16(a,uint32(b+4)))
g=v
goto d
l:if q!=56320{goto n
}
u=int32(*_u16(a,uint32(b)))
if u&64512==55296{goto c
}
return d
n:return d
}
func Fn35929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,d,b,c,l,f,n,e,o,p,q,r,s,j,k,t int32
var u,v,w,g,x,h int32
i=0
d=m.G0
b=d+ -64
m.G0=b
c=Fn35964(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{h=i
goto c
}
f= *_i32(a,uint32(l0))
n= *_i32(a,uint32(f)+8)
e=n+1
*_i32(a,uint32(f)+8)=e
*_i32(a,uint32(l6))=e
if l3!=0{goto e
}
*_i32(a,uint32(d+-48))=l4
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=108
*_i32(a,uint32(b))=e
r=Fn36067(m,c,8390519,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=r
f:k= -3
if j<0{g=k
goto b
}
t=Fn35917(m,l0,l5,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto d
}
v=Fn36067(m,c,8390571,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<0{g=k
goto b
}
h=c
c:m.G0=b- -64
return h
a:return 0
d:Fn36070(m,c,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=i
goto c
b: *_i32(a,uint32(l0)+4)=g
goto d
e:o= *_i32(a,uint32(f)+56)
if o<3{g= -12
goto b
}
*_i32(a,uint32(d+-8))=l3
*_i32(a,uint32(d+-12))=128
*_i32(a,uint32(d+-16))=l4
*_i32(a,uint32(b)+44)=l2
*_i32(a,uint32(b)+40)=l1
*_i32(a,uint32(b)+36)=108
*_i32(a,uint32(b)+32)=e
p=Fn36067(m,c,8390485,d+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
j=p
goto f
}
func Fn35988(m*base.Module,l0 int32)int32{a:=m.M
var G,l,an,H,I,d,J,ao,e,K,L,ap,t,aq,b,N int32
var c,O,P,Q,u,f,v,k,R,w,S,T,n,o,U,V int32
var ar,W,as,X,Y,x,g,y,h,z,at,au,A,Z,aa,ab int32
var p,q,av,aw,ax,ac,ay,ad,ae,B,i,C,j,D,az,aA int32
var E,af,ag,ah,r,s,aB,aC,aD,ai,aj,ak,al,am,F int32
if l0!=0{goto h
}
i:F=0
f:return F
h:G= *(*int32)(unsafe.Add(a,_consts[177]))
l=l0
j:an= *_i32(a,uint32(l)+36)
if an==0{goto b
}
H= *_i32(a,uint32(l)+32)
I= *_i32(a,uint32(H))
if I==0{goto b
}
d=I
J=0
k:ao=int32(*_u8(a,uint32(d)))
if ao!=33{goto a
}
e=d+1
K=61
L=Fn37989(m,e,K)
a=m.M
ap=int32(*_u8(a,uint32(L)))
if ap==K{goto l
}
t=0
m:if t!=0{goto n
}
aq=Fn37997(m,e)
a=m.M
b=aq
o:N=10
if G==0{F=N
goto f
}
c=27933192
O=G
p:if b==O{goto q
}
r:as= *_i32(a,uint32(c-16))
if as==b{goto s
}
t:ay= *_i32(a,uint32(c-8))
if ay==b{goto u
}
v:aj= *_i32(a,uint32(c))
if aj!=0{c=c+24
O=aj
goto p
}
F=N
goto f
b:am= *_i32(a,uint32(l))
if am!=0{l=am
goto j
}
goto i
a:ak=J+1
al= *_i32(a,uint32(H+ak<<2))
if al!=0{d=al
J=ak
goto k
}
goto b
l:t=L
goto m
n:b=t-e
goto o
q:P= *_i32(a,uint32(c-20))
if b==0{goto w
}
Q=int32(*_u8(a,uint32(e)))
if Q==0{goto x
}
u=d+2
f=P
v=b-1
k=Q
y:R=int32(*_u8(a,uint32(f)))
if k!=R{n=f
o=k
goto c
}
if R==0{n=f
o=k
goto c
}
if v==0{n=f
o=k
goto c
}
w=1
S=f+w
T=int32(*_u8(a,uint32(u)))
if T!=0{u=u+w
f=S
v=v-w
k=T
goto y
}
n=S
o=0
c:U=n
V=o
z:ar=int32(*_u8(a,uint32(U)))
W=V-ar
A:if W==0{goto a
}
goto r
w:W=0
goto A
x:U=P
V=0
goto z
s:X= *_i32(a,uint32(c-12))
if b==0{goto B
}
Y=int32(*_u8(a,uint32(e)))
if Y!=0{goto C
}
ab=X
D:p=ab
q=0
d:av=Fn37838(m,q)
a=m.M
aw=int32(*_u8(a,uint32(p)))
ax=Fn37838(m,aw)
a=m.M
ac=av-ax
E:if ac==0{goto a
}
goto t
B:ac=0
goto E
C:x=d+2
g=X
y=b-1
h=Y
F:z=int32(*_u8(a,uint32(g)))
if z==0{p=g
q=h
goto d
}
if y==0{p=g
q=h
goto d
}
if h!=z{goto G
}
H:A=1
Z=g+A
aa=int32(*_u8(a,uint32(x)))
if aa!=0{x=x+A
g=Z
y=y-A
h=aa
goto F
}
ab=Z
goto D
G:at=Fn37838(m,h)
a=m.M
au=Fn37838(m,z)
a=m.M
if at!=au{p=g
q=h
goto d
}
goto H
u:ad= *_i32(a,uint32(c-4))
if b==0{goto I
}
ae=int32(*_u8(a,uint32(e)))
if ae!=0{goto J
}
ah=ad
K:r=ah
s=0
e:aB=Fn37838(m,s)
a=m.M
aC=int32(*_u8(a,uint32(r)))
aD=Fn37838(m,aC)
a=m.M
ai=aB-aD
L:if ai==0{goto a
}
goto v
I:ai=0
goto L
J:B=d+2
i=ad
C=b-1
j=ae
M:D=int32(*_u8(a,uint32(i)))
if D==0{r=i
s=j
goto e
}
if C==0{r=i
s=j
goto e
}
if j!=D{goto N
}
g:E=1
af=i+E
ag=int32(*_u8(a,uint32(B)))
if ag!=0{B=B+E
i=af
C=C-E
j=ag
goto M
}
ah=af
goto K
N:az=Fn37838(m,j)
a=m.M
aA=Fn37838(m,D)
a=m.M
if az!=aA{r=i
s=j
goto e
}
goto g
goto g
}
func Fn36029(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,q,b,f,r,h,s,t,c,u,i,d,v,w,j,k int32
var l,n,x,o,p,y,z,g,A,B,C int32
e=0
q=m.G0
b=q-48
m.G0=b
f= *_i32(a,uint32(l1)+100)
r= *_i32(a,uint32(l1)+96)
h= *_i32(a,uint32(l1)+104)
s= *_i32(a,uint32(h)+40)
t= *_i32(a,uint32(h)+28)
c=Fn19864(m,s,e,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
d=Fn19864(m,t,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l0==0{goto e
}
k=e
f:l= *(*int32)(unsafe.Add(a,_consts[178]))
if l&1==0{g=l
goto b
}
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=r
if c!=0{goto g
}
n=9510134
h: *_i32(a,uint32(b)+40)=n
Fn36001(m,1,9510618,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[178]))
if o&1==0{g=o
goto b
}
if d!=0{goto i
}
p=9510134
j: *_i32(a,uint32(b)+16)=p
Fn36001(m,1,9740403,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[178]))
g=z
b:if l0!=0{goto c
}
if g==0{goto c
}
*_i32(a,uint32(b))=k
Fn36001(m,-1,9741865,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:if c!=0{goto k
}
l:if d!=0{goto m
}
d:m.G0=b+48
return l0
a:return 0
e:if uint32(f)<=103{goto n
}
j=8646597
o:k=j
goto f
n:w= *_i32(a,uint32(f<<2)+uint32(_consts[179]))
j=w
goto o
g:n=c
goto h
i:p=d
goto j
k:Fn18829(m,c,9125277,1798)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto l
m:Fn18829(m,d,9125277,1800)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
goto d
}
func Fn36163(m*base.Module,l0 int32)int32{a:=m.M
var c,k,d,g,l,b,n,o,p,h,i,j,e,q,f int32
var r,s,t,u,v,w,x,y int64
c= *_i32(a,uint32(l0)+52)
k= *(*int32)(unsafe.Add(a,_consts[180]))
if c<k{goto c
}
if k!=0{return-210
}
c:d=c+1
if c<7{f=d
goto a
}
g= *_i32(a,uint32(l0)+60)
if d<g{f=d
goto a
}
l= *_i32(a,uint32(l0)+128)
if l==0{goto d
}
n=Fn38025(m,l,g<<4)
a=m.M
if n==0{goto e
}
o= *_i32(a,uint32(l0)+52)
p=1
h=n
i=o+p
j=o
e=g<<(uint(p)%32)
f:if e<=i{goto b
}
q=(e+(j^ -1))<<3
if q==0{goto b
}
base.MemoryFill(m,h+j<<3+8,int32(0),q)
b: *_i32(a,uint32(l0)+60)=e
*_i32(a,uint32(l0)+128)=h
f=i
a: *_i32(a,uint32(l0)+52)=f
return f
d:b=Fn38022(m,128)
a=m.M
if b!=0{r= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(b)+56)=r
s= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(b)+48)=s
t= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(b)+40)=t
u= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(b)+32)=u
v= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+24)=v
w= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+16)=w
x= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+8)=x
y= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b))=y
h=b
i=d
j=c
e=16
goto f
}
return-5
e:return-5
}
func Fn36213(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,G,H,b,h,o,I,p,J,K,L,c,i,q,N,r int32
var s,t,O,P,Q,R,S,T,U,u,V,W,X,e,Y,v int32
var j,Z,w,aa,ab,ac,ad,ae,af,ag,x,ah,ai,aj,ak,d int32
var k,y,al,z,A,B,am,an,ao,ap,aq,ar,as,C,at,au int32
var av,f,aw,D,l,ax,ay,g,az,E,n,aA int32
F=m.G0
G=m.G4
if F-G<65536{goto p
}
H=m.G0
m.G0=H-32
if 14<l2{goto j
}
b=l0
h=l2+1
q:o=0
I= *_i32(a,uint32(b))
switch I{case 0:goto r
case 1:goto g
case 2:goto s
default:case 4:goto t
case 5:goto u
case 6,10:g=o
goto a
case 7:goto v
case 9:goto d
}
j:n= -1
m:aA=m.G0
m.G0=aA+32
return n
p:base.Wasm_trap_unreachable()
for{}
w:goto j
d:az= *_i32(a,uint32(b)+12)
E=h+1
if E!=16{b=az
h=E
goto q
}
goto w
g: *_i32(a,uint32(l1))=b
n=1
goto m
a:n=g
goto m
u:ag= *_i32(a,uint32(b)+16)
if ag!=0{goto d
}
x= *_i32(a,uint32(b)+4)
if x&8!=0{g= -1
goto a
}
*_i32(a,uint32(b)+4)=x|8
ah= *_i32(a,uint32(b)+12)
ai=m.G0
aj=m.G4
if ai-aj<65536{goto x
}
ak=m.G0
m.G0=ak-32
if 14<h{goto k
}
d=ah
k=h+1
y:y=0
al= *_i32(a,uint32(d))
switch al{case 0:goto z
case 1:goto h
case 2:goto A
default:case 4:goto B
case 5:goto C
case 6,10:f=y
goto b
case 7:goto D
case 9:goto e
}
k:l= -1
n:ax=m.G0
m.G0=ax+32
ay= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ay& -9
g=l
goto a
t:af= *_i32(a,uint32(b)+16)
if af!=0{goto d
}
goto j
r:ab= *_i32(a,uint32(b)+16)
ac= *_i32(a,uint32(b)+12)
if uint32(ab)<=uint32(ac){g=o
goto a
}
ad=int32(*_u8(a,uint32(b)+6))
if ad&32==0{goto g
}
ae=int32(*_u8(a,uint32(b)+20))
if ae&1!=0{goto g
}
g= -1
goto a
s:w= -1
aa= *_i32(a,uint32(b)+12)
if aa==w{g=w
goto a
}
goto g
v:p= *_i32(a,uint32(b)+16)
if p==0{goto d
}
J=m.G0
K=m.G4
if J-K<65536{goto E
}
L=m.G0
m.G0=L-32
if 14<h{goto l
}
c=p
i=h+1
F:q=0
N= *_i32(a,uint32(c))
switch N{case 0:goto G
case 1:goto i
case 2:goto H
default:case 4:goto I
case 5:goto J
case 6,10:e=q
goto c
case 7:goto K
case 9:goto f
}
l:j= -1
o:Z=m.G0
m.G0=Z+32
if j==0{goto d
}
g=j
goto a
E:base.Wasm_trap_unreachable()
for{}
L:goto l
f:Y= *_i32(a,uint32(c)+12)
v=i+1
if v!=16{c=Y
i=v
goto F
}
goto L
i: *_i32(a,uint32(l1))=c
j=1
goto o
c:j=e
goto o
J:U= *_i32(a,uint32(c)+16)
if U!=0{goto f
}
u= *_i32(a,uint32(c)+4)
if u&8!=0{e= -1
goto c
}
*_i32(a,uint32(c)+4)=u|8
V= *_i32(a,uint32(c)+12)
W=Fn36213(m,V,l1,i)
a=m.M
X= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=X& -9
e=W
goto c
I:T= *_i32(a,uint32(c)+16)
if T!=0{goto f
}
goto l
G:P= *_i32(a,uint32(c)+16)
Q= *_i32(a,uint32(c)+12)
if uint32(P)<=uint32(Q){e=q
goto c
}
R=int32(*_u8(a,uint32(c)+6))
if R&32==0{goto i
}
S=int32(*_u8(a,uint32(c)+20))
if S&1!=0{goto i
}
e= -1
goto c
H:t= -1
O= *_i32(a,uint32(c)+12)
if O==t{e=t
goto c
}
goto i
K:r= *_i32(a,uint32(c)+16)
if r==0{goto f
}
s=Fn36213(m,r,l1,i)
a=m.M
if s==0{goto f
}
e=s
goto c
x:base.Wasm_trap_unreachable()
for{}
M:goto k
e:aw= *_i32(a,uint32(d)+12)
D=k+1
if D!=16{d=aw
k=D
goto y
}
goto M
h: *_i32(a,uint32(l1))=d
l=1
goto n
b:l=f
goto n
C:as= *_i32(a,uint32(d)+16)
if as!=0{goto e
}
C= *_i32(a,uint32(d)+4)
if C&8!=0{f= -1
goto b
}
*_i32(a,uint32(d)+4)=C|8
at= *_i32(a,uint32(d)+12)
au=Fn36213(m,at,l1,k)
a=m.M
av= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=av& -9
f=au
goto b
B:ar= *_i32(a,uint32(d)+16)
if ar!=0{goto e
}
goto k
z:an= *_i32(a,uint32(d)+16)
ao= *_i32(a,uint32(d)+12)
if uint32(an)<=uint32(ao){f=y
goto b
}
ap=int32(*_u8(a,uint32(d)+6))
if ap&32==0{goto h
}
aq=int32(*_u8(a,uint32(d)+20))
if aq&1!=0{goto h
}
f= -1
goto b
A:B= -1
am= *_i32(a,uint32(d)+12)
if am==B{f=B
goto b
}
goto h
D:z= *_i32(a,uint32(d)+16)
if z==0{goto e
}
A=Fn36213(m,z,l1,k)
a=m.M
if A==0{goto e
}
f=A
goto b
}
func Fn36724(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,h,b,H,j,I,J,K,o,L,p,N,O,k,c,f int32
var q,r,s,P,t,u,Q,v,e,R,w,l,S,x,i,T int32
var U,y,g,d,z,A,B,C,n,D,V,W,X,Y,E,Z int32
var F int32
G=m.G0
h=G-16
m.G0=h
b=Fn36625(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto e
}
if b==0{goto a
}
j= *_i32(a,uint32(l0)+804)
I= *_i32(a,uint32(l0)+808)
if j<I{goto g
}
o= -1
h:if o!=0{goto a
}
L=int32(*_i8(a,uint32(l0)+288))
*_i32(a,uint32(b)+96)=L
p=b+4
N=Fn36704(m,p,2,l0)
a=m.M
O=m.ExcPending
if O!=0{goto e
}
if N!=0{goto a
}
k= *_i32(a,uint32(p))
if 0<k{goto i
}
j: *_i32(a,uint32(l0)+840)=b
F=0
k:m.G0=h+16
return F
a:Fn36628(m,b)
a=m.M
Z=m.ExcPending
if Z==0{F= -1
goto k
}
e:return 0
g: *_i32(a,uint32(l0)+804)=j+1
J= *_i32(a,uint32(l0)+792)
K=int32(*_u8(a,uint32(J+j)))
*_u8(a,uint32(l0+288))=uint8(K)
o=0
goto h
i:c=k*28
f=0
if b==f{g=f
goto b
}
if c==0{goto l
}
q= *_i32(a,uint32(b)+148)
r=base.I32_rem_s(q,int32(8))
if r==0{goto m
}
s=8-r
*_i32(a,uint32(b)+148)=s+q
P= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+152)=P-s
m:t= *_i32(a,uint32(b)+152)
if uint32(c)<=uint32(t){goto n
}
if 1024<=uint32(c){goto o
}
i=Fn38022(m,2048)
a=m.M
if i==0{g=f
goto b
}
T= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=i
*_i32(a,uint32(i))=T
U= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=U+2048
*_i32(a,uint32(b)+152)=2040-c
y=8
*_i32(a,uint32(b)+148)=y+c
g=y+i
b:d=g
c: *_i32(a,uint32(b)+8)=d
if d==0{goto a
}
if 1024<uint32(c){goto f
}
if d&3!=0{goto f
}
if c==0{goto d
}
z=d+c
A=d+4
if uint32(A)<uint32(z){goto p
}
B=A
q:C=(d^-1+B)&-4+4
if C==0{goto d
}
base.MemoryFill(m,d,int32(0),C)
d:n=12
D=k
r:V=Fn36704(m,h+12,2,l0)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
if V!=0{goto a
}
X= *_i32(a,uint32(b)+8)
Y=int32(*_i16(a,uint32(h)+12))
*_i32(a,uint32(X+n))=Y
E=D-1
if E!=0{n=n+28
D=E
goto r
}
goto j
l:d=b+140
goto c
n: *_i32(a,uint32(b)+152)=t-c
u= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=u+c
Q= *_i32(a,uint32(b)+144)
d=u+Q
goto c
o:if 4294967287<uint32(c){g=f
goto b
}
v=c+8
e=Fn38022(m,v)
a=m.M
if e==0{g=f
goto b
}
R= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=R+v
w=e+8
l= *_i32(a,uint32(b)+144)
if l==0{x=0
*_i32(a,uint32(b)+152)=x
*_i32(a,uint32(b)+144)=e
*_i32(a,uint32(e))=x
d=w
goto c
}
S= *_i32(a,uint32(l))
*_i32(a,uint32(e))=S
*_i32(a,uint32(l))=e
d=w
goto c
f:if c==0{goto d
}
base.MemoryFill(m,d,int32(0),c)
goto d
p:B=z
goto q
}
func Fn36956(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,e,o,f,p,q,r,s,b,g,c,t,h int32
var i,d int32
if l0==0{goto d
}
j= *_i32(a,uint32(l0))
if j==0{goto e
}
k= *_i32(a,uint32(l0+4))
if uint32(k)<16{goto f
}
l= *_i32(a,uint32(l0+8))
if l!=0{goto a
}
n= *_i32(a,uint32(l0+12))
if n==0{goto a
}
return-18
d:return-25
e:return-1
f:return-2
a:e= *_i32(a,uint32(l0+20))
o= *_i32(a,uint32(l0+16))
if o==0{goto g
}
if uint32(e)<8{goto h
}
p= *_i32(a,uint32(l0+24))
if p!=0{goto b
}
q= *_i32(a,uint32(l0+28))
if q==0{goto b
}
return-20
g:if e!=0{goto i
}
f= -6
j:return f
i:f= -19
goto j
h:return-6
b:r= *_i32(a,uint32(l0+32))
if r!=0{goto k
}
s= *_i32(a,uint32(l0+36))
if s!=0{return-21
}
k:b= *_i32(a,uint32(l0+48))
if b==0{goto l
}
if 16777215<uint32(b){goto m
}
g= -14
c= *_i32(a,uint32(l0+44))
if uint32(c)<8{d=g
goto c
}
if 2097152<uint32(c){goto n
}
if uint32(c)<uint32(b<<3){d=g
goto c
}
t= *_i32(a,uint32(l0+40))
if t==0{goto o
}
h= *_i32(a,uint32(l0+52))
if h==0{goto p
}
if 16777215<uint32(h){goto q
}
i=0
r:d=i
c:return d
l:return-16
m:return-17
n:return-15
o:return-12
p:return-28
q:i= -29
goto r
}
func Fn37021(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,c,D,o,p,E,q,r,d,h,s,F,G,H,i,t int32
var u,e,j,v,I,J,K,k,w,L,f,N,l,g,x,n int32
var y,z,b,O,A,B int32
C=m.G0
c=C-16
m.G0=c
D=int32(*_u8(a,uint32(l0+228)))
if D==0{goto a
}
b:if l2!=0{goto c
}
d:m.G0=c+16
return 0
a:o=l0+224
p= *_i32(a,uint32(o))
switch p-167{case 0:goto e
case 1:goto f
default:r=p
}
g:d=l0+(r+0)
h=l0+229
s=1
h:F=int32(*_u8(a,uint32(d)))
G=int32(*_u8(a,uint32(h)))
H=F^G
*_u8(a,uint32(d))=uint8(H)
i=1
t=s-i
if t!=0{d=d+i
h=h+i
s=t
goto h
}
u=128
i: *_u8(a,uint32(c)+15)=uint8(u)
e=l0+167
j=c+15
v=1
j:I=int32(*_u8(a,uint32(e)))
J=int32(*_u8(a,uint32(j)))
K=I^J
*_u8(a,uint32(e))=uint8(K)
k=1
w=v-k
if w!=0{e=e+k
j=j+k
v=w
goto j
}
Fn36922(m,l0)
a=m.M
L=1
*_u8(a,uint32(l0+228))=uint8(L)
*_i32(a,uint32(l0+224))=0
goto b
f:Fn36922(m,l0)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto g
e:E=int32(*_u8(a,uint32(l0+229)))
u=E^ -128
goto i
c:f=l0+224
N= *_i32(a,uint32(f))
l=N
g=0
k:if l==168{goto l
}
n=l
m:y=168-n
z=l2-g
if uint32(y)<uint32(z){goto n
}
b=z
o:if b!=0{goto p
}
q:O= *_i32(a,uint32(f))
A=O+b
*_i32(a,uint32(f))=A
B=g+b
if uint32(B)<uint32(l2){l=A
g=B
goto k
}
goto d
l:Fn36922(m,l0)
a=m.M
x=0
*_i32(a,uint32(f))=x
n=x
goto m
n:b=y
goto o
p:base.MemoryCopy(m,l1+g,l0+n,b)
goto q
}
func Fn37024(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,c,D,o,p,E,q,r,d,h,s,F,G,H,i,t int32
var u,e,j,v,I,J,K,k,w,L,f,N,l,g,x,n int32
var y,z,b,O,A,B int32
C=m.G0
c=C-16
m.G0=c
D=int32(*_u8(a,uint32(l0+228)))
if D==0{goto a
}
b:if l2!=0{goto c
}
d:m.G0=c+16
return 0
a:o=l0+224
p= *_i32(a,uint32(o))
switch p-135{case 0:goto e
case 1:goto f
default:r=p
}
g:d=l0+(r+0)
h=l0+229
s=1
h:F=int32(*_u8(a,uint32(d)))
G=int32(*_u8(a,uint32(h)))
H=F^G
*_u8(a,uint32(d))=uint8(H)
i=1
t=s-i
if t!=0{d=d+i
h=h+i
s=t
goto h
}
u=128
i: *_u8(a,uint32(c)+15)=uint8(u)
e=l0+135
j=c+15
v=1
j:I=int32(*_u8(a,uint32(e)))
J=int32(*_u8(a,uint32(j)))
K=I^J
*_u8(a,uint32(e))=uint8(K)
k=1
w=v-k
if w!=0{e=e+k
j=j+k
v=w
goto j
}
Fn36922(m,l0)
a=m.M
L=1
*_u8(a,uint32(l0+228))=uint8(L)
*_i32(a,uint32(l0+224))=0
goto b
f:Fn36922(m,l0)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto g
e:E=int32(*_u8(a,uint32(l0+229)))
u=E^ -128
goto i
c:f=l0+224
N= *_i32(a,uint32(f))
l=N
g=0
k:if l==136{goto l
}
n=l
m:y=136-n
z=l2-g
if uint32(y)<uint32(z){goto n
}
b=z
o:if b!=0{goto p
}
q:O= *_i32(a,uint32(f))
A=O+b
*_i32(a,uint32(f))=A
B=g+b
if uint32(B)<uint32(l2){l=A
g=B
goto k
}
goto d
l:Fn36922(m,l0)
a=m.M
x=0
*_i32(a,uint32(f))=x
n=x
goto m
n:b=y
goto o
p:base.MemoryCopy(m,l1+g,l0+n,b)
goto q
}
func Fn37025(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,c,D,o,p,E,q,r,d,h,s,F,G,H,i,t int32
var u,e,j,v,I,J,K,k,w,L,f,N,l,g,x,n int32
var y,z,b,O,A,B int32
C=m.G0
c=C-16
m.G0=c
D=int32(*_u8(a,uint32(l0+228)))
if D==0{goto a
}
b:if l2!=0{goto c
}
d:m.G0=c+16
return 0
a:o=l0+224
p= *_i32(a,uint32(o))
switch p-167{case 0:goto e
case 1:goto f
default:r=p
}
g:d=l0+(r+0)
h=l0+229
s=1
h:F=int32(*_u8(a,uint32(d)))
G=int32(*_u8(a,uint32(h)))
H=F^G
*_u8(a,uint32(d))=uint8(H)
i=1
t=s-i
if t!=0{d=d+i
h=h+i
s=t
goto h
}
u=128
i: *_u8(a,uint32(c)+15)=uint8(u)
e=l0+167
j=c+15
v=1
j:I=int32(*_u8(a,uint32(e)))
J=int32(*_u8(a,uint32(j)))
K=I^J
*_u8(a,uint32(e))=uint8(K)
k=1
w=v-k
if w!=0{e=e+k
j=j+k
v=w
goto j
}
Fn36925(m,l0)
a=m.M
L=1
*_u8(a,uint32(l0+228))=uint8(L)
*_i32(a,uint32(l0+224))=0
goto b
f:Fn36925(m,l0)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto g
e:E=int32(*_u8(a,uint32(l0+229)))
u=E^ -128
goto i
c:f=l0+224
N= *_i32(a,uint32(f))
l=N
g=0
k:if l==168{goto l
}
n=l
m:y=168-n
z=l2-g
if uint32(y)<uint32(z){goto n
}
b=z
o:if b!=0{goto p
}
q:O= *_i32(a,uint32(f))
A=O+b
*_i32(a,uint32(f))=A
B=g+b
if uint32(B)<uint32(l2){l=A
g=B
goto k
}
goto d
l:Fn36925(m,l0)
a=m.M
x=0
*_i32(a,uint32(f))=x
n=x
goto m
n:b=y
goto o
p:base.MemoryCopy(m,l1+g,l0+n,b)
goto q
}
func Fn37026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,c,D,o,p,E,q,r,d,h,s,F,G,H,i,t int32
var u,e,j,v,I,J,K,k,w,L,f,N,l,g,x,n int32
var y,z,b,O,A,B int32
C=m.G0
c=C-16
m.G0=c
D=int32(*_u8(a,uint32(l0+228)))
if D==0{goto a
}
b:if l2!=0{goto c
}
d:m.G0=c+16
return 0
a:o=l0+224
p= *_i32(a,uint32(o))
switch p-135{case 0:goto e
case 1:goto f
default:r=p
}
g:d=l0+(r+0)
h=l0+229
s=1
h:F=int32(*_u8(a,uint32(d)))
G=int32(*_u8(a,uint32(h)))
H=F^G
*_u8(a,uint32(d))=uint8(H)
i=1
t=s-i
if t!=0{d=d+i
h=h+i
s=t
goto h
}
u=128
i: *_u8(a,uint32(c)+15)=uint8(u)
e=l0+135
j=c+15
v=1
j:I=int32(*_u8(a,uint32(e)))
J=int32(*_u8(a,uint32(j)))
K=I^J
*_u8(a,uint32(e))=uint8(K)
k=1
w=v-k
if w!=0{e=e+k
j=j+k
v=w
goto j
}
Fn36925(m,l0)
a=m.M
L=1
*_u8(a,uint32(l0+228))=uint8(L)
*_i32(a,uint32(l0+224))=0
goto b
f:Fn36925(m,l0)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto g
e:E=int32(*_u8(a,uint32(l0+229)))
u=E^ -128
goto i
c:f=l0+224
N= *_i32(a,uint32(f))
l=N
g=0
k:if l==136{goto l
}
n=l
m:y=136-n
z=l2-g
if uint32(y)<uint32(z){goto n
}
b=z
o:if b!=0{goto p
}
q:O= *_i32(a,uint32(f))
A=O+b
*_i32(a,uint32(f))=A
B=g+b
if uint32(B)<uint32(l2){l=A
g=B
goto k
}
goto d
l:Fn36925(m,l0)
a=m.M
x=0
*_i32(a,uint32(f))=x
n=x
goto m
n:b=y
goto o
p:base.MemoryCopy(m,l1+g,l0+n,b)
goto q
}
func Fn37069(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,n,e,o,f,p,q,r,s,g,b,c,t,h int32
var i,u,d int32
if l0==0{goto e
}
j= *_i32(a,uint32(l0))
if j==0{goto f
}
k= *_i32(a,uint32(l0)+4)
if uint32(k)<4{goto g
}
l= *_i32(a,uint32(l0)+8)
if l!=0{goto b
}
n= *_i32(a,uint32(l0)+12)
if n==0{goto b
}
return-18
e:return-25
f:return-1
g:return-2
b:e= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+16)
if o==0{goto h
}
if uint32(e)<8{goto i
}
p= *_i32(a,uint32(l0)+24)
if p!=0{goto c
}
q= *_i32(a,uint32(l0)+28)
if q==0{goto c
}
return-20
h:if e!=0{goto j
}
f= -6
k:return f
j:f= -19
goto k
i:return-6
c:r= *_i32(a,uint32(l0)+32)
if r!=0{goto l
}
s= *_i32(a,uint32(l0)+36)
if s!=0{return-21
}
l:g= -14
b= *_i32(a,uint32(l0)+44)
if uint32(b)<8{d=g
goto a
}
if 2097152<uint32(b){goto m
}
c= *_i32(a,uint32(l0)+48)
if uint32(b)<uint32(c<<3){d=g
goto a
}
t= *_i32(a,uint32(l0)+40)
if t==0{goto n
}
if c==0{goto o
}
if 16777215<uint32(c){goto p
}
h= *_i32(a,uint32(l0)+52)
if h==0{goto q
}
if 16777215<uint32(h){goto r
}
i= *_i32(a,uint32(l0)+64)
u= *_i32(a,uint32(l0)+60)
if u!=0{goto s
}
if i==0{goto d
}
return-24
a:return d
m:return-15
n:return-12
o:return-16
p:return-17
q:return-28
r:return-29
d:d=0
goto a
s:if i!=0{goto d
}
return-23
}
func Fn37096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,i,f,j,g,k,l,d,n,o,p,q,h,r int32
var s,t,u int32
if l0==0{goto b
}
if l1==0{goto b
}
b= *_i32(a,uint32(l1))
if b<=0{goto a
}
e=int32(*_i8(a,uint32(l0)))
c=e&255
if e<0{goto d
}
*_i32(a,uint32(l1))=1
return c
c:return-1
a: *_i32(a,uint32(l1))=0
goto c
b:if l1==0{goto c
}
goto a
d:if b==1{goto a
}
i=int32(*_i8(a,uint32(l0)+1))
if-65<i{goto a
}
f=224
if c&f!=f{*_i32(a,uint32(l1))=2
t=int32(*_u8(a,uint32(l0)+1))
u=int32(*_u8(a,uint32(l0)))
return t&63|u&31<<6
}
if uint32(b)<3{goto a
}
j=int32(*_i8(a,uint32(l0)+2))
if-65<j{goto a
}
g=240
if c&g!=g{*_i32(a,uint32(l1))=3
q=int32(*_u8(a,uint32(l0)+2))
h=63
r=int32(*_u8(a,uint32(l0)+1))
s=int32(*_u8(a,uint32(l0)))
return q&h|(r&h<<6|s&15<<12)
}
if b==3{goto a
}
if c&248!=240{goto a
}
k=int32(*_i8(a,uint32(l0)+3))
if-65<k{goto a
}
*_i32(a,uint32(l1))=4
l=int32(*_u8(a,uint32(l0)+3))
d=63
n=int32(*_u8(a,uint32(l0)+1))
o=int32(*_u8(a,uint32(l0)))
p=int32(*_u8(a,uint32(l0)+2))
return l&d|(n&d<<12|o&7<<18|p&d<<6)
}
func Fn37099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,u,v,c,k,l,w,n,x,f,g,y,h,i,j,z int32
var o,A,p,B,d,b,e,C,q,r,D,s,E,F,G,H int32
var I,J int32
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
c=v-16
m.G0=c
k= *(*int32)(unsafe.Add(a,_consts[181]))
l= *(*int32)(unsafe.Add(a,_consts[182]))
if l0==0{h=l2
i=l
j=k
goto b
}
w= *_i32(a,uint32(l0)+92)
if w==0{goto f
}
g:n= *_i32(a,uint32(l0)+156)
if n!=0{goto h
}
f=l
g=k
i:if l2!=0{h=l2
i=f
j=g
goto b
}
y= *_i32(a,uint32(l0)+100)
h=y
i=f
j=g
b:Fn37100(m,l0,l1,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=150
A= *(*int32)(unsafe.Add(a,_consts[90]))
p=m.T0[A].(func(*base.Module,int32)int32)(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p==0{goto c
}
d=o
b=p
j:if 63999<d{goto d
}
*_i32(a,uint32(c)+12)=l4
e=Fn37964(m,b,d,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if base.B2i32(0<=e)&base.B2i32(e<d)!=0{goto d
}
if e<0{goto k
}
q=e+1
l:r=q+d
D= *(*int32)(unsafe.Add(a,_consts[183]))
s=m.T0[D].(func(*base.Module,int32,int32)int32)(m,b,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if s!=0{d=r
b=s
goto j
}
F= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=c+16
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l0)+92)=1
goto g
h:x= *_i32(a,uint32(l0)+160)
f=n
g=x
goto i
a:return
d: *_i32(a,uint32(c))=b
m.T0[i].(func(*base.Module,int32,int32,int32))(m,j,8635152,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
k:q=100
goto l
}
func Fn37166(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,aM,n,k,N,aN,h,O,P,Q,R,S,T,p,U,V int32
var q,W,X,r,Y,Z,aa,ab,s,t,u,v,ac,ad,w,ae int32
var af,ag,e,ah,x,ai,aO,aP,aQ,aR,aS,aT,aj,y,z,ak int32
var aU,f,l,i,al,am,an,ao,ap,aq,A,ar,as,B,at,au int32
var C,av,aw,ax,ay,D,E,F,G,az,aA,H,aB,aC,aD,g int32
var aE,I,aF,aV,aW,aX,aY,aZ,a0,aG,J,K,aH,a1,b,aI int32
var L,a2,a3,j,a4,o,a5,a6,a7,a8,aJ,a9,aK,ba,bb,bc int32
var aL,bd,d int32
c=0
aM=m.G0
n=aM-16
m.G0=n
if l0==c{d=c
goto a
}
if l1==0{d=c
goto a
}
k= *_i32(a,uint32(l0)+52)
if k==0{goto m
}
h=0
if k==h{f=h
goto c
}
if l1==0{f=h
goto c
}
O= *_i32(a,uint32(k)+4)
if O==0{f=h
goto c
}
P= *_i32(a,uint32(k)+16)
Q=base.I32_rotl(P,int32(15))
R=P^15104
S=int32(*_u8(a,uint32(l1)))
if S!=0{goto n
}
r=R
Y=Q
o:Z= *_i32(a,uint32(k))
aa=r*81
ab=7
s=5
t=base.I32_rotl(aa+base.I32_rotl(Y+r*9,ab)*s,ab)*s
u=t^aa+base.I32_rotl(t,int32(14))
v=u^t+base.I32_rotl(u,int32(26))
ac=v^u+base.I32_rotl(v,s)
ad=ac^v+base.I32_rotl(ac,int32(24))
w=O-1
ae=ad&w
af=Z+ae*20
ag= *_i32(a,uint32(af))
if ag==0{f=h
goto c
}
e=af
ah=ag
x=0
p:if ah!=ad|-2147483648{goto e
}
ai= *_i32(a,uint32(e)+4)
aO= *_i32(a,uint32(k)+12)
if aO==0{goto f
}
if l1!=ai{goto f
}
aP= *_i32(a,uint32(e)+8)
if aP!=0{goto f
}
aQ= *_i32(a,uint32(e)+12)
if aQ==0{goto i
}
f:aR=Fn37990(m,ai,l1)
a=m.M
if aR!=0{goto e
}
aS= *_i32(a,uint32(e)+8)
if aS!=0{goto e
}
aT= *_i32(a,uint32(e)+12)
if aT==0{goto i
}
e:aj=x+(ae+1)
if aj&w!=0{goto q
}
y=Z
r:z= *_i32(a,uint32(y))
if z==0{f=h
goto c
}
ak=x+1
if uint32(ak)<=uint32((aj-z)&w){e=y
ah=z
x=ak
goto p
}
f=h
c:if f!=0{aL=f
goto j
}
s:l= *(*int32)(unsafe.Add(a,_consts[184]))
i=0
if l==i{b=i
goto d
}
if l1==0{b=i
goto d
}
al= *_i32(a,uint32(l)+4)
if al==0{b=i
goto d
}
am= *_i32(a,uint32(l)+16)
an=base.I32_rotl(am,int32(15))
ao=am^15104
ap=int32(*_u8(a,uint32(l1)))
if ap!=0{goto t
}
C=ao
av=an
u:aw= *_i32(a,uint32(l))
ax=C*81
ay=7
D=5
E=base.I32_rotl(ax+base.I32_rotl(av+C*9,ay)*D,ay)*D
F=E^ax+base.I32_rotl(E,int32(14))
G=F^E+base.I32_rotl(F,int32(26))
az=G^F+base.I32_rotl(G,D)
aA=az^G+base.I32_rotl(az,int32(24))
H=al-1
aB=aA&H
aC=aw+aB*20
aD= *_i32(a,uint32(aC))
if aD==0{b=i
goto d
}
g=aC
aE=aD
I=0
v:if aE!=aA|-2147483648{goto g
}
aF= *_i32(a,uint32(g)+4)
aV= *_i32(a,uint32(l)+12)
if aV==0{goto h
}
if l1!=aF{goto h
}
aW= *_i32(a,uint32(g)+8)
if aW!=0{goto h
}
aX= *_i32(a,uint32(g)+12)
if aX==0{goto k
}
h:aY=Fn37990(m,aF,l1)
a=m.M
if aY!=0{goto g
}
aZ= *_i32(a,uint32(g)+8)
if aZ!=0{goto g
}
a0= *_i32(a,uint32(g)+12)
if a0==0{goto k
}
g:aG=I+(aB+1)
if aG&H!=0{goto w
}
J=aw
x:K= *_i32(a,uint32(J))
if K==0{b=i
goto d
}
aH=I+1
if uint32(aH)<=uint32((aG-K)&H){g=J
aE=K
I=aH
goto v
}
b=i
d:if b==0{d=c
goto a
}
aI= *_i32(a,uint32(b))
if aI==0{d=c
goto a
}
L=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if L==0{d=c
goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[90]))
j=m.T0[a3].(func(*base.Module,int32)int32)(m,8)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if j==0{goto y
}
*_i32(a,uint32(j)+4)=L
*_i32(a,uint32(j))=b
a6= *_i32(a,uint32(l0)+52)
a7=Fn15172(m,a6,l1,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if 0<=a7{aL=j
goto j
}
z: *_i32(a,uint32(n))=l1
aJ=0
Fn37099(m,l0,aJ,aJ,9741105,n)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
aK= *_i32(a,uint32(b)+4)
if aK!=0{goto A
}
l:if j==0{d=c
goto a
}
bb= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[bb].(func(*base.Module,int32))(m,j)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
d=c
a:m.G0=n+16
return d
j:bd= *_i32(a,uint32(aL)+4)
d=bd
goto a
m:N=Fn15163(m,10)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l0)+52)=N
if N!=0{goto s
}
d=c
goto a
b:return 0
n:T=S
p=l1+1
U=R
V=Q
B:q=(U+T&255)*9
W=base.I32_rotl(q+V,int32(7))*5
X=int32(*_u8(a,uint32(p)))
if X!=0{T=X
p=p+1
U=q
V=W
goto B
}
r=q
Y=W
goto o
C:aU= *_i32(a,uint32(e)+16)
f=aU
goto c
i:goto C
q:y=e+20
goto r
t:aq=ap
A=l1+1
ar=ao
as=an
D:B=(ar+aq&255)*9
at=base.I32_rotl(B+as,int32(7))*5
au=int32(*_u8(a,uint32(A)))
if au!=0{aq=au
A=A+1
ar=B
as=at
goto D
}
C=B
av=at
goto u
E:a1= *_i32(a,uint32(g)+16)
b=a1
goto d
k:goto E
w:J=g+20
goto x
y:o=0
Fn37099(m,o,o,o,9768776,o)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
goto z
A:m.T0[aK].(func(*base.Module,int32,int32,int32))(m,l0,l1,L)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
goto l
goto l
}
func Fn37198(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,i,aI,aJ,R,aK,b,aL,o,S,p,q,r,s,T,aM int32
var U,f,t,V,u,v,W,aN,X,j,w,Y,x,y,Z,aO int32
var aa,k,z,ab,A,B,ac,aP,ad,l,C,ae,D,E,af,aQ int32
var ag,n,ah,g,h,d,ai,aj,ak,al,am,an,F,ao,ap,G int32
var aq,ar,H,as,at,au,av,I,J,K,L,aw,ax,N,ay,az int32
var aA,c,aB,O,aC,aR,aS,aT,aU,aV,aW,aD,P,Q,aE,aX int32
var e,aF,aY,aZ,aG,a0,a1 int32
aH=m.G0
i=aH-16
m.G0=i
if l0==0{goto a
}
aI= *_i32(a,uint32(l1)+36)
if aI==0{goto a
}
aJ= *_i32(a,uint32(l0)+204)
if aJ!=0{goto a
}
R= *_i32(a,uint32(l1)+20)
if R!=0{goto n
}
aG=0
Fn37099(m,aG,l0,l1,9726195,aG)
a=m.M
a0=m.ExcPending
if a0!=0{goto j
}
o:a1= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=a1+1
a:m.G0=i+16
return
n:aK= *_i32(a,uint32(l0)+172)
b=R
p:aL= *_i32(a,uint32(b)+4)
if aL!=9{goto q
}
r:aY= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(i))=aY
Fn37099(m,0,l0,l1,9747803,i)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto j
}
goto o
q:o= *_i32(a,uint32(b)+36)
S= *_i32(a,uint32(l1)+36)
if o!=S{goto s
}
t:t= *_i32(a,uint32(b)+8)
V=8894421
if t==V{goto u
}
if t==0{goto v
}
u=t
v=V
w:W=int32(*_u8(a,uint32(u)))
aN=int32(*_u8(a,uint32(v)))
if W!=aN{goto x
}
X=1
if W!=0{u=u+X
v=v+X
goto w
}
j=1
d:if j!=0{goto a
}
w= *_i32(a,uint32(b)+8)
Y=8781093
if w==Y{goto y
}
if w==0{goto z
}
x=w
y=Y
A:Z=int32(*_u8(a,uint32(x)))
aO=int32(*_u8(a,uint32(y)))
if Z!=aO{goto B
}
aa=1
if Z!=0{x=x+aa
y=y+aa
goto A
}
k=1
e:if k!=0{goto a
}
z= *_i32(a,uint32(b)+8)
ab=8888280
if z==ab{goto C
}
if z==0{goto D
}
A=z
B=ab
E:ac=int32(*_u8(a,uint32(A)))
aP=int32(*_u8(a,uint32(B)))
if ac!=aP{goto F
}
ad=1
if ac!=0{A=A+ad
B=B+ad
goto E
}
l=1
f:if l!=0{goto a
}
C= *_i32(a,uint32(b)+8)
ae=8955414
if C==ae{goto G
}
if C==0{goto H
}
D=C
E=ae
I:af=int32(*_u8(a,uint32(D)))
aQ=int32(*_u8(a,uint32(E)))
if af!=aQ{goto J
}
ag=1
if af!=0{D=D+ag
E=E+ag
goto I
}
n=1
g:if n!=0{goto a
}
k:if aK==0{goto l
}
ah= *_i32(a,uint32(b)+36)
if ah==0{goto l
}
g= *_i32(a,uint32(l0)+172)
h= *_i32(a,uint32(ah)+8)
d=0
if g==d{e=d
goto b
}
if h==0{e=d
goto b
}
ai= *_i32(a,uint32(g)+4)
if ai==0{e=d
goto b
}
aj= *_i32(a,uint32(g)+16)
ak=base.I32_rotl(aj,int32(15))
al=aj^15104
am=int32(*_u8(a,uint32(h)))
if am!=0{goto K
}
H=al
as=ak
L:at= *_i32(a,uint32(g))
au=H*81
av=7
I=5
J=base.I32_rotl(au+base.I32_rotl(as+H*9,av)*I,av)*I
K=J^au+base.I32_rotl(J,int32(14))
L=K^J+base.I32_rotl(K,int32(26))
aw=L^K+base.I32_rotl(L,I)
ax=aw^L+base.I32_rotl(aw,int32(24))
N=ai-1
ay=ax&N
az=at+ay*20
aA= *_i32(a,uint32(az))
if aA==0{e=d
goto b
}
c=az
aB=aA
O=0
M:if aB!=ax|-2147483648{goto h
}
aC= *_i32(a,uint32(c)+4)
aR= *_i32(a,uint32(g)+12)
if aR==0{goto i
}
if h!=aC{goto i
}
aS= *_i32(a,uint32(c)+8)
if aS!=0{goto i
}
aT= *_i32(a,uint32(c)+12)
if aT==0{goto m
}
i:aU=Fn37990(m,aC,h)
a=m.M
if aU!=0{goto h
}
aV= *_i32(a,uint32(c)+8)
if aV!=0{goto h
}
aW= *_i32(a,uint32(c)+12)
if aW==0{goto m
}
h:aD=O+(ay+1)
if aD&N!=0{goto N
}
P=at
O:Q= *_i32(a,uint32(P))
if Q==0{e=d
goto b
}
aE=O+1
if uint32(aE)<=uint32((aD-Q)&N){c=P
aB=Q
O=aE
goto M
}
e=d
b:if e!=0{goto a
}
l:aF= *_i32(a,uint32(b)+20)
if aF!=0{b=aF
goto p
}
goto r
s:if o==0{goto k
}
p= *_i32(a,uint32(o)+8)
q= *_i32(a,uint32(S)+8)
if p==q{goto P
}
if p==0{goto Q
}
if q==0{goto R
}
r=p
s=q
S:T=int32(*_u8(a,uint32(r)))
aM=int32(*_u8(a,uint32(s)))
if T!=aM{goto T
}
U=1
if T!=0{r=r+U
s=s+U
goto S
}
f=1
c:if f==0{goto k
}
goto t
P:f=1
goto c
Q:f=0
goto c
R:f=0
goto c
T:f=0
goto c
u:j=1
goto d
v:j=0
goto d
x:j=0
goto d
y:k=1
goto e
z:k=0
goto e
B:k=0
goto e
C:l=1
goto f
D:l=0
goto f
F:l=0
goto f
G:n=1
goto g
H:n=0
goto g
J:n=0
goto g
K:an=am
F=h+1
ao=al
ap=ak
U:G=(ao+an&255)*9
aq=base.I32_rotl(G+ap,int32(7))*5
ar=int32(*_u8(a,uint32(F)))
if ar!=0{an=ar
F=F+1
ao=G
ap=aq
goto U
}
H=G
as=aq
goto L
V:aX= *_i32(a,uint32(c)+16)
e=aX
goto b
m:goto V
N:P=c+20
goto O
j:return
}
func Fn37229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,i,j,k,l,n,e,o,p,q,r,s,t,c,u,f int32
var v,w,x,y,d,z,g,A,B,C,D,E,h,F,G,H int32
_,_,_,_,_=j,p,w,B,D
b= *_i32(a,uint32(l0)+84)
if b==0{goto a
}
i= *_i32(a,uint32(l1)+4)
switch i-1{case 0:goto d
case 1:goto e
case 2,3:goto f
default:case 6:goto g
case 7:goto h
case 17:goto i
}
a:h= *_i32(a,uint32(l1)+4)
if 13<uint32(h){goto c
}
if int32(1)<<(uint(h)%32)&8706==0{goto c
}
F= *_i32(a,uint32(l0)+72)
G= *_i32(a,uint32(l2)+12)
Fn37243(m,l0,F,G,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c: *_i32(a,uint32(l0)+84)=b
return
i:D=Fn37250(m,l0,l2,b,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
h:y= *_i32(a,uint32(l1)+40)
d=Fn15387(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if d==0{goto a
}
g= *_i32(a,uint32(l0)+84)
if g==0{goto j
}
B=Fn15399(m,g,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
g:r= *_i32(a,uint32(b)+32)
s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+40)
c=Fn15377(m,r,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if c==0{goto a
}
f= *_i32(a,uint32(l0)+84)
if f==0{goto k
}
w=Fn15399(m,f,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
e:p=Fn37249(m,l0,l2,b,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
d:l=Fn37246(m,l0,l1,b,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+84)=l
e= *_i32(a,uint32(l3)+56)
if e==0{goto a
}
Fn37191(m,l0,l1,l2,e)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
f:j=Fn37242(m,l0,b,l1,0)
a=m.M
k=m.ExcPending
if k==0{goto a
}
b:return
k:Fn15359(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
j:Fn15359(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
goto a
}
func Fn37556(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,E,c,k,F,g,G,H,d,I,J,b,K,L,l,n int32
var N,O,o,P,Q,h,R,S,T,p,q,U,r,V,s,W int32
var X,i,Y,Z,e,t,u,v,w,x,aa,ab,ac,f,y,z int32
var A,B,C,ad,ae,D int32
j=l1
for{E= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(l0)+20)
if uint32(E-c)<=3{k=1
*_i32(a,uint32(l0)+20)=c+k
F= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=F+k
}else{g= *_i32(a,uint32(l0)+48)
G= *_i32(a,uint32(l0)+64)
H= *_i32(a,uint32(l0))
d=H+c
I=int32(*_u8(a,uint32(d)+2))
J=int32(*_u8(a,uint32(d)))
b=2
K= *_i32(a,uint32(J<<(uint(b)%32))+uint32(_consts[185]))
L=int32(*_u8(a,uint32(d)+1))
l=K^L
n=I<<8^l
N=int32(*_u8(a,uint32(d)+3))
O= *_i32(a,uint32(N<<(uint(b)%32))+uint32(_consts[185]))
o=g+G&(n^O<<5)<<(uint(b)%32)
P= *_i32(a,uint32(o)+uint32(_consts[186]))
Q= *_i32(a,uint32(l0)+16)
h=Q+c
*_i32(a,uint32(g+l&1023<<(uint(b)%32)))=h
*_i32(a,uint32(g+n&65535<<(uint(b)%32))+uint32(_consts[49]))=h
*_i32(a,uint32(o)+uint32(_consts[186]))=h
R= *_i32(a,uint32(l0)+52)
S= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(R+S<<(uint(b)%32)))=P
T= *_i32(a,uint32(l0)+20)
p=1
q=T+p
*_i32(a,uint32(l0)+20)=q
U= *_i32(a,uint32(l0)+56)
r=U+p
V= *_i32(a,uint32(l0)+60)
if r!=V{s=r
}else{s=0
}
*_i32(a,uint32(l0)+56)=s
W= *_i32(a,uint32(l0)+16)
if W+q!= -1{}else{X= *_i32(a,uint32(l0)+60)
i=X^ -1
Y= *_i32(a,uint32(l0)+84)
if Y!=0{Z= *_i32(a,uint32(l0)+48)
e=Z
t=0
for{u= *_i32(a,uint32(e))
v=u-i
if uint32(v)<=uint32(u){w=v
}else{w=0
}
*_i32(a,uint32(e))=w
x=t+1
aa= *_i32(a,uint32(l0)+84)
if uint32(x)<uint32(aa){e=e+4
t=x
continue
}
break
break
}
}else{}
ab= *_i32(a,uint32(l0)+88)
if ab!=0{ac= *_i32(a,uint32(l0)+52)
f=ac
y=0
for{z= *_i32(a,uint32(f))
A=z-i
if uint32(A)<=uint32(z){B=A
}else{B=0
}
*_i32(a,uint32(f))=B
C=y+1
ad= *_i32(a,uint32(l0)+88)
if uint32(C)<uint32(ad){f=f+4
y=C
continue
}
break
break
}
}else{}
ae= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ae-i
}
}
D=j-1
if D!=0{j=D
continue
}
break
break
}
return
}
func Fn37643(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var i,j,k,e,a,f,l,n,o,p,c,q int32
var d,g,h int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
d= *(*int64)(unsafe.Add(b,uint32(l1)))
g=d-3
if 30<uint64(g){goto e
}
switch base.I32_wrap_i64(g)-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:goto b
case 29:goto n
default:}
a=26772896
a:f= *(*int32)(unsafe.Add(b,uint32(a)+20))
if f==0{goto o
}
n= *(*int32)(unsafe.Add(b,uint32(l1)+8))
o=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,n)
b=m.M
p=m.ExcPending
if p!=0{goto p
}
c=o
c:q=m.G0
m.G0=q+32
return c
d:base.Wasm_trap_unreachable()
for{}
n:a=26772608
goto a
f:a=26772640
goto a
g:a=26772672
goto a
h:a=26772704
goto a
i:a=26772736
goto a
j:a=26772768
goto a
l:a=26772800
goto a
k:a=26772832
goto a
m:a=26772864
goto a
b:if 0<=d{goto q
}
e=11
r:c=e
goto c
e:h=d-4611686018427387905
if 1<uint64(h){goto b
}
if base.I32_wrap_i64(h)-1!=0{a=26772544
goto a
}
a=26772576
goto a
q:e=8
goto r
o:l= *(*int32)(unsafe.Add(b,uint32(a)+24))
*(*int32)(unsafe.Add(b,uint32(l0)))=l
c=0
goto c
p:return 0
}
func Fn37808(m*base.Module,l0 int32){a:=m.M
var d,c,j,k,t,u,e,f,v,w,l,n,o,p,g,q int32
var h,i,r,b,s int32
d=0
c= *_i32(a,uint32(l0))
j=c&128
k=c&15
if k==d{h=d
i=d
goto a
}
t=28255056
u= *(*int32)(unsafe.Add(a,_consts[187]))
if u!=t{goto e
}
f:w= *(*int32)(unsafe.Add(a,_consts[196]))
l= *_i32(a,uint32(l0)+4)
if w!=l&1073741823{goto b
}
if c&3!=1{goto c
}
n= *_i32(a,uint32(l0)+20)
if n==0{goto c
}
*_i32(a,uint32(l0)+20)=n-1
return
b:return
a:r=l0+4
g:b= *_i32(a,uint32(r))
if b==b{goto h
}
s=b
i: *_i32(a,uint32(r))=s
if b!=b{goto g
}
if k==0{goto d
}
if j==0{goto d
}
*_i32(a,uint32(i)+80)=0
d:goto b
e:e=28255056
*(*int32)(unsafe.Add(a,_consts[187]))=e
*(*int32)(unsafe.Add(a,_consts[188]))=0
f=8388608
*(*int32)(unsafe.Add(a,_consts[189]))=f
*(*int32)(unsafe.Add(a,_consts[190]))=f
v= *(*int32)(unsafe.Add(a,_consts[191]))
*(*int32)(unsafe.Add(a,_consts[192]))=v
*(*int32)(unsafe.Add(a,_consts[193]))=f
*(*int32)(unsafe.Add(a,_consts[194]))=e
*(*int32)(unsafe.Add(a,_consts[195]))=e
goto f
c:if j!=0{goto j
}
k:o=l<<1&(c<<29)>>31&2147483647
p= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(p))=g
q=28255056
if g==28255128{h=o
i=q
goto a
}
*_i32(a,uint32(g-4))=p
h=o
i=q
goto a
j: *(*int32)(unsafe.Add(a,_consts[197]))=l0+16
goto k
h:s=h
goto i
}
func Fn37841(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,k,l,e,z,n,o,A,B,C,D,p,f,q,r int32
var g,h,s,i,t,u,c,E,v,w,x,F,y,j int32
_=F
if 131071<uint32(l0){goto a
}
d=255
b=l0&d
k=3
l=base.I32_div_u_s(b,k)
e=2
z= *_i32(a,uint32((l0-l*k)&d<<(uint(e)%32))+uint32(_consts[198]))
n=8
o=int32(uint32(l0)>>(uint(n)%32))
A=int32(*_u8(a,uint32(o)+uint32(_consts[199])))
B=int32(*_u8(a,uint32(A*86+l)+uint32(_consts[199])))
C=base.I32_rem_u_s(int32(uint32(z*B)>>11),int32(6))
D=int32(*_u8(a,uint32(o)+uint32(_consts[200])))
p= *_i32(a,uint32(C<<(uint(e)%32)+D<<(uint(e)%32))+uint32(_consts[201]))
f=p>>(uint(n)%32)
q=p&d
if uint32(q)<=1{goto b
}
r=f&255
if r==0{goto a
}
g=r
h=int32(uint32(f)>>8)
c:s=1
i=int32(uint32(g)>>(uint(s)%32))
t=i+h
u=t<<(uint(s)%32)
c=int32(*_u8(a,uint32(u)+uint32(_consts[202])))
if c==b{goto d
}
F=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto e
}
y=t
f:if uint32(b)<uint32(c){goto g
}
j=g-i
h:if j!=0{g=j
h=y
goto c
}
a:return l0
b:return f&(0-(l1^q))+l0
d:E=int32(*_u8(a,uint32(u)+uint32(_consts[203])))
v= *_i32(a,uint32(E<<2)+uint32(_consts[201]))
w=v&255
if uint32(w)<=1{goto i
}
if l1!=0{goto j
}
x=1
k:return x+l0
i:return(0-(l1^w))&(v>>8)+l0
j:x= -1
goto k
e:y=h
goto f
g:j=i
goto h
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
