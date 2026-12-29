//go:build !arm64 && !amd64

package p244
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p243"
"unsafe"
)
func Fn194(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,i,e,B,o,C,j,k,p int32
var q,r,f,s,g,t,D,h,u,E,F,G,H,l,I,J int32
var K,v,L,w,N,O,P,Q,R,S int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[0]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
J= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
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
h:v= *_i32(a,uint32(l0)+16)
L= *(*int32)(unsafe.Add(a,_consts[1]))
if v!=0{goto i
}
w=L
j:N=Fn11547(m,l1,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto k
}
l:return
e:i= *_i32(a,uint32(d))
if b==0{h=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto m
}
r=e
n:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto n
}
g=s
b:t=g
o:if t==0{goto p
}
D= *_i32(a,uint32(d))
h=D
c:u=h-8
E= *_i32(a,uint32(u))
if E!=0{goto h
}
F= *_i32(a,uint32(h)+16)
Fn195(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
p:H= *(*int32)(unsafe.Add(a,_consts[0]))
l=H
goto f
m:o= *_i32(a,uint32(e)+312)
if o==0{goto q
}
C= *_i32(a,uint32(e)+328)
j=C
k=o-1
r:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto r
}
g=q
goto b
q:t=0
goto o
g:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:w=v
goto j
k:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(u))
R=Fn371(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(P-8))=R
goto l
}
func Fn196(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,i,e,B,o,C,j,k,p int32
var q,r,f,s,g,t,D,h,u,E,F,G,H,l,I,J int32
var K,v,L,w,N,O,P,Q,R,S int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
J= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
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
h:v= *_i32(a,uint32(l0)+16)
L= *(*int32)(unsafe.Add(a,_consts[1]))
if v!=0{goto i
}
w=L
j:N=Fn11547(m,l1,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto k
}
l:return
e:i= *_i32(a,uint32(d))
if b==0{h=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto m
}
r=e
n:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto n
}
g=s
b:t=g
o:if t==0{goto p
}
D= *_i32(a,uint32(d))
h=D
c:u=h-8
E= *_i32(a,uint32(u))
if E!=0{goto h
}
F= *_i32(a,uint32(h)+16)
Fn195(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
p:H= *(*int32)(unsafe.Add(a,_consts[2]))
l=H
goto f
m:o= *_i32(a,uint32(e)+312)
if o==0{goto q
}
C= *_i32(a,uint32(e)+328)
j=C
k=o-1
r:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto r
}
g=q
goto b
q:t=0
goto o
g:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:w=v
goto j
k:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(u))
R=Fn371(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(P-8))=R
goto l
}
func Fn198(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,i,e,B,o,C,j,k,p int32
var q,r,f,s,g,t,D,h,u,E,F,G,H,l,I,J int32
var K,v,L,w,N,O,P,Q,R,S int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[1]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
J= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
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
h:v= *_i32(a,uint32(l0)+16)
L= *(*int32)(unsafe.Add(a,_consts[0]))
if v!=0{goto i
}
w=L
j:N=Fn11547(m,l1,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto k
}
l:return
e:i= *_i32(a,uint32(d))
if b==0{h=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto m
}
r=e
n:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto n
}
g=s
b:t=g
o:if t==0{goto p
}
D= *_i32(a,uint32(d))
h=D
c:u=h-8
E= *_i32(a,uint32(u))
if E!=0{goto h
}
F= *_i32(a,uint32(h)+16)
Fn195(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
p:H= *(*int32)(unsafe.Add(a,_consts[1]))
l=H
goto f
m:o= *_i32(a,uint32(e)+312)
if o==0{goto q
}
C= *_i32(a,uint32(e)+328)
j=C
k=o-1
r:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto r
}
g=q
goto b
q:t=0
goto o
g:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:w=v
goto j
k:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(u))
R=Fn371(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(P-8))=R
goto l
}
func Fn199(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,i,e,B,o,C,j,k,p int32
var q,r,f,s,g,t,D,h,u,E,F,G,H,l,I,J int32
var K,v,L,w,N,O,P,Q,R,S int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
J= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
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
h:v= *_i32(a,uint32(l0)+16)
L= *(*int32)(unsafe.Add(a,_consts[0]))
if v!=0{goto i
}
w=L
j:N=Fn11547(m,l1,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto k
}
l:return
e:i= *_i32(a,uint32(d))
if b==0{h=i
goto c
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto m
}
r=e
n:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto n
}
g=s
b:t=g
o:if t==0{goto p
}
D= *_i32(a,uint32(d))
h=D
c:u=h-8
E= *_i32(a,uint32(u))
if E!=0{goto h
}
F= *_i32(a,uint32(h)+16)
Fn195(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
p:H= *(*int32)(unsafe.Add(a,_consts[2]))
l=H
goto f
m:o= *_i32(a,uint32(e)+312)
if o==0{goto q
}
C= *_i32(a,uint32(e)+328)
j=C
k=o-1
r:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto r
}
g=q
goto b
q:t=0
goto o
g:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i:w=v
goto j
k:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(u))
R=Fn371(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(P-8))=R
goto l
}
func Fn230(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,e,f,b,k,l,d,n,o,g,h,p,q,r,s int32
var t,u,v,i,w int32
var x,y,z,A,B int64
j=m.G0
c=j-16
m.G0=c
e= *_i32(a,uint32(l0))
f=e-8
b= *_i32(a,uint32(f))
if b==0{goto d
}
d= *_i32(a,uint32(l1))
n= *_i32(a,uint32(d-20))
switch n-1{case 0:goto e
case 1:goto f
case 2:goto g
default:}
b:i= *_i32(a,uint32(f))
B= *_i64(a,uint32(i)+176)
Fn391(m,i,B)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h:m.G0=c+16
return
d:k= *_i32(a,uint32(e)+16)
Fn195(m,k)
a=m.M
l=m.ExcPending
if l==0{goto h
}
a:return
g:u= *_i32(a,uint32(d-16))
Fn393(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:g=d-16
y= *_i64(a,uint32(g)+8)
*_i64(a,uint32(c)+8)=y
z= *_i64(a,uint32(g))
*_i64(a,uint32(c))=z
h= *_i32(a,uint32(b)+60)
if h!=0{goto i
}
c:q= *_i32(a,uint32(c)+8)
r=Fn11471(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+60)=r
*_i32(a,uint32(b)+216)=2
*_i32(a,uint32(b)+192)=1
*_i32(a,uint32(b)+64)=0
A= *_i64(a,uint32(c))
*_u32(a,uint32(b)+56)=uint32(A)
t= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+68)=t
goto b
e:x= *_i64(a,uint32(d-16))
Fn392(m,b,x)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
i:Fn11415(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto c
goto c
}
func Fn235(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,h,i,j,f,k,l,n,g,d,o,p,q,r,e int32
var s int32
var t,u,v int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(c+-48))=c+ -32
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+8)=c+ -16
*_i32(a,uint32(b)+12)=c+ -24
if i==8{goto c
}
f=0
d:k=Fn11539(m,h,f,8794554,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!= -1{goto e
}
f:m.G0=b- -64
return
c:f=l0+16
goto d
a:return
e:n= *_i32(a,uint32(b)+60)
g= *_i32(a,uint32(n))
d= *_i32(a,uint32(g-8))
if d==0{goto g
}
t= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+16)=t
u= *_i64(a,uint32(b)+40)
*_i64(a,uint32(d)+8)=u
v= *_i64(a,uint32(b)+48)
*_i64(a,uint32(d))=v
Fn387(m,d,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(r))
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
goto f
g:o= *_i32(a,uint32(g)+16)
Fn195(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn249(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,f,q,g,h,r,i,j,k,l,s,n,t,u,v int32
var w,b,c,x,y,d,z,A,B,C,o,D int32
var E int64
_=u
e=1
p= *_i32(a,uint32(l0)+28)
if p!=e{goto c
}
h=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==7{goto d
}
i=6
j=h
k=9
l=1
e:Fn11503(m,k,l,0,i,j)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return
d:n= *_i32(a,uint32(h))
t= *(*int32)(unsafe.Add(a,_consts[3]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l1))
b=Fn13251(m,n,8916319,13)
a=m.M
if b==0{goto a
}
c=Fn13251(m,n,8926112,8)
a=m.M
if c==0{goto a
}
x=int32(*_u8(a,uint32(b)+8))
if x!=4{goto a
}
E= *_i64(a,uint32(b))
if uint64(E-4)<18446744073709551613{goto a
}
y=int32(*_u8(a,uint32(c)+8))
if y!=6{goto a
}
d= *_i32(a,uint32(c))
z= *_i32(a,uint32(d)+16)
A=Fn37997(m,d+20)
a=m.M
if z!=A{goto a
}
B=Fn247(m,w-24,d,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto f
}
a:o=0
Fn13876(m,o,8521981,o)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
f:return
c:f=1
Fn11502(m,f,f)
a=m.M
q=m.ExcPending
if q==0{g=0
i=g
j=0
k=e
l=g
goto e
}
b:return
}
func Fn291(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,v,j,w,x,k,l,n,o,y,z,g,A,B,p int32
var C,q,D,r,s,e,E,F,b,t,G,f,H,I,J,K int32
var L,N,O,c,d,P,Q,u int32
var R,S,T,U,V,W,X,Y int64
h=0
i=1
v= *_i32(a,uint32(l0)+28)
if v!=i{goto e
}
x=int32(*_u8(a,uint32(l0)+56))
if x==7{goto f
}
k=9
l=6
n=1
o=l0+48
g:Fn11503(m,k,n,0,l,o)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
return
f:z= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+48)
A=Fn288(m,z-32,g)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if A==0{goto h
}
q= *_i32(a,uint32(g)+20)
if q!=0{goto i
}
j:return
e:j=1
Fn11502(m,j,j)
a=m.M
w=m.ExcPending
if w==0{k=i
l=h
n=h
o=0
goto g
}
c:return
h:p=0
Fn13876(m,p,8522407,p)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
return
i:D= *_i32(a,uint32(g)+16)
r=h
s=q
e=D
k:E=int32(*_u8(a,uint32(g)+8))
if E&4!=0{goto l
}
F= *_i32(a,uint32(e)+24)
b=F
t=e+32
m:if b==0{goto d
}
G=int32(*_u8(a,uint32(e)+8))
switch G{case 0,10:goto d
default:}
f=0
H= *_i32(a,uint32(b)+16)
switch H-3{case 0:goto n
default:c=f
case 2:goto o
case 4:goto p
case 5:goto q
case 8:goto r
case 13:goto s
case 15:goto t
}
a:d=c
b:if d!=0{goto d
}
P= *_i32(a,uint32(l0)+16)
Fn208(m,P,b,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
d:u=s-1
if u!=0{r=b
s=u
e=t
goto k
}
goto j
l:b=r
t=e+16
goto m
s:X= *_i64(a,uint32(b)+20)
Y= *_i64(a,uint32(b+28))
c=base.B2i32(X^6874010861743337065|(Y^7310575178854198885)==0)
goto a
t:U= *_i64(a,uint32(b)+20)
V= *_i64(a,uint32(b+28))
W=int64(*_u16(a,uint32(b+36)))
d=base.B2i32(U^6874010861743337065|(V^7017839073089909875)|(W^25972)==0)
goto b
r:S= *_i64(a,uint32(b)+20)
T= *_i64(a,uint32(b+23))
if S^7954890152741135730|(T^8315161612809040501)!=0{c=f
goto a
}
d=1
goto b
q:R= *_i64(a,uint32(b)+20)
if R!=7809653462537629289{c=f
goto a
}
d=1
goto b
n:N=int32(*_u16(a,uint32(b)+20))
O=int32(*_u8(a,uint32(b+22)))
if N^28261|(O^100)!=0{c=f
goto a
}
d=1
goto b
p:K= *_i32(a,uint32(b)+20)
L= *_i32(a,uint32(b+23))
if K^1920103779|(L^1953391986)!=0{c=f
goto a
}
d=1
goto b
o:I= *_i32(a,uint32(b)+20)
J=int32(*_u8(a,uint32(b+24)))
if I^1918989427|(J^116)!=0{c=f
goto a
}
d=1
goto b
}
func Fn942(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,r,b,e,s,f,t,g,h,i,u,v,w int32
var x,y,z,j,A,B,c,d,C,k,D,l,E,F int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
e=b-96
s=int32(*_u16(a,uint32(e)))
if s==0{goto e
}
g=b-60
h= *_i32(a,uint32(g))
i=b-68
u= *_i32(a,uint32(i))
v= *_i32(a,uint32(u)+8)
if h==v{goto f
}
j=h
g:A= *_i32(a,uint32(i))
B= *_i32(a,uint32(A))
c= *_i32(a,uint32(B+j<<2))
d= *_i32(a,uint32(c)+8)
C= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=k
*_i32(a,uint32(l1)+4)=C
*_i32(a,uint32(l1))=d
if k&65280!=0{goto h
}
a:F=m.G0
m.G0=F+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto a
}
b:return
e:f=0
Fn13876(m,f,8641966,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
i:l=0
Fn13876(m,l,8640622,l)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
f:w= *_i32(a,uint32(b-80))
x=m.T0[w].(func(*base.Module,int32)int32)(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto i
}
z= *_i32(a,uint32(g))
j=z
goto g
h:D= *_i32(a,uint32(d))
*_i32(a,uint32(d))=D+1
goto a
}
func Fn988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,d,c,t,j,e,f,g,k,l,n,h,o,i,p,q int32
var u,v,r,w,b,x,y,z,A,B,C int32
var D int64
s= *(*int32)(unsafe.Add(a,_consts[4]))
d= *_i32(a,uint32(s)+92)
if d!=l1{goto d
}
e:p=l0-16
q= *_i32(a,uint32(p))
if q==0{goto f
}
b=q
g: *_i32(a,uint32(l4))=b
x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto h
}
y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=y+1
*_i32(a,uint32(l4)+8)=262
return l4
a:if c!=5{goto b
}
z= *_i32(a,uint32(l1)+20)
A=int32(*_u8(a,uint32(l1+24)))
if z^1818321779|(A^101)!=0{goto b
}
D=int64(*_u32(a,uint32(l0-12)))
*_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))=D
return l4
d:c= *_i32(a,uint32(l1)+16)
t= *_i32(a,uint32(d)+16)
if c!=t{goto a
}
j=20
e=0
if c==e{i=e
goto c
}
f=l1+j
g=d+j
k=c
i:l=int32(*_u8(a,uint32(f)))
n=int32(*_u8(a,uint32(g)))
if l==n{goto j
}
i=l-n
c:if i!=0{goto a
}
goto e
j:h=1
o=k-h
if o!=0{f=f+h
g=g+h
k=o
goto i
}
i=e
goto c
f:u= *_i32(a,uint32(l0-8))
v= *_i32(a,uint32(l0-12))
r=Fn1051(m,u,v)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(p))=r
b=r
goto g
}
k:return 0
h: *_i32(a,uint32(l4)+8)=6
return l4
b:B=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto k
}
return B
}
func Fn1264(m*base.Module,l0 int32){a:=m.M
var j,k,l,d,n,o,b,p,q,r,e,s,f,c,t,u int32
var g,v,w,h,x,i,y,z,A,B,C int32
_,_=v,y
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
d= *_i32(a,uint32(l0)+44)
if d!=0{goto e
}
f:b= *_i32(a,uint32(l0)+4)
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto b
}
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(b))
e=r-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if q&32!=0{goto g
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:f=0
*_i32(a,uint32(l0)+4)=f
c= *_i32(a,uint32(l0)+12)
if c==f{goto c
}
t= *_i32(a,uint32(l0)+48)
if c==t{goto c
}
u= *_i32(a,uint32(l0)+40)
if u&32!=0{goto h
}
g=11
i:v=Fn11207(m,c,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:h= *_i32(a,uint32(l0)+48)
if h!=0{goto j
}
k:A=int32(*_u8(a,uint32(l0)+40))
if A&32!=0{goto l
}
Fn11415(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
m:C=m.G0
m.G0=C+32
return
d:base.Wasm_trap_unreachable()
for{}
e:n= *_i32(a,uint32(d)+12)
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(l0)+44)=0
goto f
}
a:return
g:Fn38023(m,b)
a=m.M
goto b
h:g=19
goto i
j:x= *_i32(a,uint32(l0)+40)
if x&32!=0{goto n
}
i=11
o:y=Fn11207(m,h,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto k
n:i=19
goto o
l:Fn38023(m,l0)
a=m.M
goto m
}
func Fn1469(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,i,j,k,c,d,e,l,n,o,p,q,f,g,r int32
var s,t,u,v,w,x,y,z,A int32
_=v
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
j=Fn11538(m,i,9240641,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
c= *_i32(a,uint32(b)+28)
if c==0{goto c
}
e=c
d:l= *_i32(a,uint32(e)+16)
if l<0{goto e
}
o= *_i32(a,uint32(b)+24)
p= *_i32(a,uint32(o)+16)
if p<0{goto f
}
f= *_i32(a,uint32(l0)+16)
g=f-16
r= *_i32(a,uint32(g))
if r==0{goto g
}
v=Fn11547(m,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(b)+24)
z= *_i32(a,uint32(b)+28)
Fn1672(m,g,x-16,0,y,z,10399680)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+32
return
a:return
c:d= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+28)=d
e=d
goto d
e:Fn11511(m,1,8841766,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:Fn11511(m,2,8841766,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g:s= *_i32(a,uint32(f)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9202913,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn1504(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,c,r,s,i,d,j,t,u,v,e,w,x,k,f,y int32
var z,l,b,A,B,C,n,g,o,h,p,D int32
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0)+28)
if r!=0{goto e
}
i= *_i32(a,uint32(l0)+16)
d=i-16
j= *_i32(a,uint32(d))
if j==0{goto f
}
e= *_i32(a,uint32(j))
w= *_i32(a,uint32(d)+4)
x= *_i32(a,uint32(w)+12)
k=x+8
f=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn1503(m,k,f,e,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l= *_i32(a,uint32(e)+12)
if l==0{goto b
}
b=l
c:A= *_i32(a,uint32(b)+4)
if A!=1{goto d
}
Fn1503(m,k,f,b,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+4)
if C!=1{goto d
}
n= *_i32(a,uint32(b)+12)
if n!=0{b=n
goto c
}
d:g=b
g:o= *_i32(a,uint32(g)+24)
if o!=0{b=o
goto c
}
h= *_i32(a,uint32(g)+20)
if h==e{goto b
}
if h!=0{g=h
goto g
}
p=0
Fn13876(m,p,9479599,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=c+16
return
e:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
f:t= *_i32(a,uint32(i)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(c))=u
Fn13876(m,0,9202913,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn1529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,c,n,o,p,q,d,e,r,s,t,u,f,g,v,w int32
var x,y,z,A,b,B,C,h,D,i,E,F,G,j,H,I int32
var J,k int32
_=x
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l3)+68)
if n==0{goto a
}
o= *_i32(a,uint32(l3)+32)
p= *_i32(a,uint32(o))
if p==8{goto d
}
e:d= *_i32(a,uint32(l3)+52)
e=d<<2
if e!=0{goto f
}
g:u= *_i32(a,uint32(l3)+44)
*_i32(a,uint32(l3)+44)=u+d
a:f= *_i32(a,uint32(l3)+44)
if f!=0{goto h
}
i:z= *_i32(a,uint32(l3)+4)
A= *_i32(a,uint32(z))
if A==8{goto j
}
k:j= *_i32(a,uint32(l3)+16)
if j!=0{goto l
}
b:k=1
m:m.G0=c+16
return k
d:q= *_i32(a,uint32(l3)+76)
if q==0{goto a
}
goto e
f:r= *_i32(a,uint32(l3)+36)
s= *_i32(a,uint32(l3)+44)
t= *_i32(a,uint32(l3)+48)
base.MemoryCopy(m,r+s<<2,t,e)
goto g
h:g=l3+4192
*_i32(a,uint32(c)+12)=g
v= *_i32(a,uint32(l3)+88)
w= *_i32(a,uint32(v)+4)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l3+4,c+12,g+f<<2)
a=m.M
y=m.ExcPending
if y==0{goto i
}
n:return 0
j:b=l3+4
B= *_i32(a,uint32(b)+24)
if B==0{goto c
}
C= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+12)
if uint32(C)<uint32(h+3){goto c
}
D= *_i32(a,uint32(b)+4)
i=D+h
E=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
*_u8(a,uint32(i)+2)=uint8(E)
F=int32(*(*uint16)(unsafe.Add(a,_consts[7])))
*_u16(a,uint32(i))=uint16(F)
G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=G+3
c:goto k
l:H= *_i32(a,uint32(l3)+44)
I=Fn1531(m,l0,l1,l2,j,l3+96,H,l4,l5)
a=m.M
J=m.ExcPending
if J!=0{goto n
}
if I==0{k=0
goto m
}
goto b
goto b
}
func Fn1537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bf,bg,bh,n,bi,j,bj,b,f,y,J,o,bk,K,L,bl int32
var N,O,bm,P,bn,bo,bp,v,Q,r,w,R,S,z,bq,A int32
var T,U,br,V,bs,bt,bu,W,X,bv,bw,Y,Z,aa,ab,ac int32
var ad,ae,af,B,C,s,p,ag,bx,d,e,g,h,q,i,ah int32
var by,ai,aj,ak,bz,bA,bB,al,am,an,ao,ap,aq,D,ar,as int32
var at,au,bC,bD,bE,av,aw,E,ax,ay,az,aA,bF,bG,bH,aB int32
var aC,aD,aE,aF,F,aG,aH,aI,aJ,bI,bJ,bK,aK,aL,G,aM int32
var aN,aO,aP,bL,bM,bN,aQ,aR,aS,aT,aU,bO,bP,bQ,aV,aW int32
var t,u,k,aX,x,l,aY,aZ,a0,a1,a2,bR,a3,bS,bT,bU int32
var bV,a4,a5,a6,H,bW,a7,a8,I,c,a9,bX,bY,bZ,ba,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,bb,bc,bd,be int32
bf=m.G0
bg=m.G4
if bf-bg<65536{goto n
}
bh=m.G0
n=bh-16
m.G0=n
bi=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(n)+12)=l1
j=l1+bi
bj= *_i32(a,uint32(l0)+12)
b=bj
o:f=n+12
y=0
*_i32(a,uint32(b)+36)=y
J=1
o= *_i32(a,uint32(f))
bk=int32(*_u8(a,uint32(b)+33))
if bk==J{goto p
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
bV= *_i32(a,uint32(b)+24)
a4=aZ&63|bV<<6
*_i32(a,uint32(b)+24)=a4
a5=1
a6=l+a5
H=x-a5
if H!=0{x=H
l=a6
goto v
}
*_i32(a,uint32(b)+12)=s+1
bW= *_i32(a,uint32(b)+4)
*_i32(a,uint32(bW+s<<2))=a4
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
bX= *_i32(a,uint32(l0)+12)
bY= *_i32(a,uint32(bX)+12)
bZ= *_i32(a,uint32(l0)+8)
ba=bZ
A:b0= *_i32(a,uint32(l0))
b1= *_i32(a,uint32(b0)+4)
b2=m.T0[b1].(func(*base.Module,int32,int32,int32)int32)(m,ba,n+8,a9+bY<<2)
a=m.M
b3=m.ExcPending
if b3!=0{goto h
}
b4= *_i32(a,uint32(l0)+24)
b5= *_i32(a,uint32(l0)+20)
b6= *_i32(a,uint32(l0)+8)
b7= *_i32(a,uint32(b6)+12)
b8= *_i32(a,uint32(l0)+28)
b9=m.T0[b8].(func(*base.Module,int32,int32,int32)int32)(m,b4,b5,b7)
a=m.M
ca=m.ExcPending
if ca!=0{goto h
}
if b9!=0{goto z
}
bb= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bb)+12)=0
if b2==15{ba=bb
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
bl= *_i32(a,uint32(b)+8)
N= *_i32(a,uint32(b)+20)
O= *_i32(a,uint32(b)+12)
if uint32(bl)<uint32(N+O){goto B
}
P=N<<2
if P!=0{goto C
}
D:bo= *_i32(a,uint32(b)+12)
bp= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bo+bp
goto q
B:bm=1
*_u8(a,uint32(b)+33)=uint8(bm)
c=15
goto a
C:bn= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bn+O<<2,L,P)
goto D
i:ab=Z
ac=r
ad=aa
ae=w
af=1
goto t
E:bv=0
*_u8(a,uint32(b)+44)=uint8(bv)
bw= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=z&63|bw<<6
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
L:bt= *_i32(a,uint32(b)+12)
bu= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bt+bu
W=r
X=w
goto s
F:Q=14
*_i32(a,uint32(b)+36)=Q
I=Q
goto d
G:bq=int32(*_u8(a,uint32(b)+45))
if uint32(z)<=uint32(bq){goto E
}
goto H
I:c=1
goto a
J:br=1
*_u8(a,uint32(b)+33)=uint8(br)
*_i32(a,uint32(f))=o
c=15
goto a
K:bs= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bs+r<<2,T,V)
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
N:bx= *_i32(a,uint32(b)+12)
d=bx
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
W:bP= *_i32(a,uint32(b)+12)
bQ= *_i32(a,uint32(b)+20)
aV=bP+bQ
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
by= *_i32(a,uint32(b)+4)
*_i32(a,uint32(by+d<<2))=i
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
Z:bA= *_i32(a,uint32(b)+12)
bB= *_i32(a,uint32(b)+20)
al=bA+bB
*_i32(a,uint32(b)+12)=al
k=al
goto b
X:c=1
goto a
Y:bz= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bz+d<<2,ai,ak)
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
aj:bD= *_i32(a,uint32(b)+12)
bE= *_i32(a,uint32(b)+20)
av=bD+bE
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
ai:bC= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bC+d<<2,ar,au)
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
an:bG= *_i32(a,uint32(b)+12)
bH= *_i32(a,uint32(b)+20)
aB=bG+bH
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
am:bF= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bF+d<<2,ax,aA)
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
ax:bJ= *_i32(a,uint32(b)+12)
bK= *_i32(a,uint32(b)+20)
aK=bJ+bK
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
aw:bI= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bI+d<<2,aG,aJ)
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
aB:bM= *_i32(a,uint32(b)+12)
bN= *_i32(a,uint32(b)+20)
aQ=bM+bN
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
aA:bL= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bL+d<<2,aM,aP)
goto aB
U:c=1
goto a
V:bO= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bO+d<<2,aS,aU)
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
aF:bT= *_i32(a,uint32(b)+12)
bU= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=bT+bU
a7=x
a8=l
goto y
aC:c=1
goto a
aD:bR=1
*_u8(a,uint32(b)+33)=uint8(bR)
*_i32(a,uint32(f))=l
c=15
goto a
aE:bS= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,bS+s<<2,a1,a3)
goto aF
h:return 0
}
func Fn1575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,h,d,i,c,j,e,k,l,n,o,p,f,q,r,s int32
var g,t int32
b=Fn11462(m,(l2+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if l2!=0{goto d
}
e:i=0
*_u8(a,uint32(l2+d))=uint8(i)
c=Fn11462(m,(l4+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c)+16)=l4
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if l4!=0{goto f
}
g:k=0
*_u8(a,uint32(l4+e))=uint8(k)
l=Fn1571(m,l0,b,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(b)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(b))
f=p-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto c
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:return l
a:return 0
d:base.MemoryCopy(m,d,l1,l2)
goto e
f:base.MemoryCopy(m,e,l3,l4)
goto g
}
func Fn1644(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,S,i,t,T,u,U,k,v,w,x,y,V,z,l,W int32
var A,e,B,C,X,Y,Z,aa,j,c,ab,f,D,ac,ad,ae int32
var af,E,d,F,ag,ah,ai,aj,ak,al,G,H,am,I,n,o int32
var an,p,ao,J,b,g,q,r,K,ap,L,h,N,O,P,Q int32
var R,aq int32
s=0
S=m.G0
i=S-16
m.G0=i
t=1
T= *_i32(a,uint32(l0)+28)
if T!=t{goto k
}
k=l0+48
v=0
w=int32(*_u8(a,uint32(l0)+56))
if w!=6{goto l
}
z= *_i32(a,uint32(k))
if z==0{e=v
goto e
}
l=z
m:W= *_i32(a,uint32(l)+16)
if W!=0{goto n
}
A=0
o:e=A
e:B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(B-16))
if C==0{goto p
}
aa= *_i32(a,uint32(C))
j=0
c=aa
f:ab= *_i32(a,uint32(c)+4)
switch ab-1{case 0:goto q
default:case 8,12:goto r
case 10,13:b=j
goto a
}
p= *_i32(a,uint32(c)+20)
if p==0{b=j
goto a
}
ao= *_i32(a,uint32(p)+4)
if ao==1{c=p
goto f
}
b=j
a:g=b
g:if e==g{goto s
}
if e==0{goto t
}
if g==0{goto u
}
q=e
r=g
v:K=int32(*_u8(a,uint32(q)))
ap=int32(*_u8(a,uint32(r)))
if K!=ap{goto w
}
L=1
if K!=0{q=q+L
r=r+L
goto v
}
h=1
b:if h!=0{goto x
}
N=2
y: *_i32(a,uint32(l1)+8)=N
h:m.G0=i+16
return
i:Fn11503(m,P,R,0,O,Q)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
goto h
k:u=1
Fn11502(m,u,u)
a=m.M
U=m.ExcPending
if U==0{O=0
P=t
Q=s
R=s
goto i
}
d:return
l:x=1
if w==x{e=v
goto e
}
y=Fn11520(m,k,1)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
if y!=0{l=y
goto m
}
O=5
P=9
Q=k
R=x
goto i
n:A=l+20
goto o
p:X= *_i32(a,uint32(B)+16)
Y= *_i32(a,uint32(X)+4)
*_i32(a,uint32(i))=Y
Fn13876(m,0,9202913,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
goto h
r:J=Fn15418(m,c)
a=m.M
if J!=0{c=J
goto f
}
b=j
goto a
q:f=c
z:D= *_i32(a,uint32(f)+36)
if D==0{goto j
}
ac= *_i32(a,uint32(D)+12)
ad=Fn15581(m,ac,0)
a=m.M
if ad==0{goto j
}
ae= *_i32(a,uint32(f)+36)
af= *_i32(a,uint32(ae)+8)
g=af
goto g
A:b=n
goto a
j:E= *_i32(a,uint32(f)+44)
if E!=0{goto B
}
C:n=0
o= *_i32(a,uint32(f)+20)
if o==n{b=n
goto a
}
an= *_i32(a,uint32(o)+4)
if an==1{f=o
goto z
}
goto A
B:d=E
D:F= *_i32(a,uint32(d)+36)
if F==0{goto c
}
ag= *(*int32)(unsafe.Add(a,_consts[8]))
ah=Fn1579(m,F,ag)
a=m.M
if ah==0{goto c
}
ai= *_i32(a,uint32(d)+36)
aj= *_i32(a,uint32(ai)+12)
if aj!=0{goto c
}
ak= *_i32(a,uint32(d)+8)
al=Fn15581(m,ak,8565601)
a=m.M
if al==0{goto c
}
G= *_i32(a,uint32(d)+12)
if G!=0{goto E
}
F:g=0
goto g
c:I= *_i32(a,uint32(d)+24)
if I!=0{d=I
goto D
}
goto C
E:H= *_i32(a,uint32(G)+40)
am=int32(*_u8(a,uint32(H)))
if am!=0{b=H
goto a
}
goto F
s:h=1
goto b
t:h=0
goto b
u:h=0
goto b
w:h=0
goto b
x:N=3
goto y
}
func Fn1859(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,h,c,r,i,j,f,d,k,l,n,s,t,u,o int32
var b,v,w,x,y,z,A,p,q int32
e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
g= *_i32(a,uint32(e)+20)
if g==0{goto b
}
h= *_i32(a,uint32(e)+16)
c=h
e:r=int32(*_u8(a,uint32(c)+8))
if r==0{goto a
}
i= *_i32(a,uint32(c))
j= *_i32(a,uint32(i)+20)
if j==0{goto a
}
f= *_i32(a,uint32(c)+24)
d= *_i32(a,uint32(i)+16)
k=j<<5
l=32
n=k-l
if n&l==0{goto f
}
o=d
g:if n==0{goto a
}
b=o
h:v=int32(*_u8(a,uint32(b+8)))
if v!=0{goto i
}
j:y=int32(*_u8(a,uint32(b+40)))
if y!=0{goto k
}
c:p=b- -64
if p!=d+k{b=p
goto h
}
a:q=c+32
if q!=h+g<<5{c=q
goto e
}
b:return
f:s=int32(*_u8(a,uint32(d)+8))
if s!=0{goto l
}
m:o=d+32
goto g
l:t= *_i32(a,uint32(d)+24)
Fn10395(m,l1,f,t)
a=m.M
u=m.ExcPending
if u==0{goto m
}
d:return
i:w= *_i32(a,uint32(b+24))
Fn10395(m,l1,f,w)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
goto j
k:z= *_i32(a,uint32(b+56))
Fn10395(m,l1,f,z)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
goto c
goto c
}
func Fn1863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,w,c,d,x,e,f,j,k,l,y,n,o,z,g,h int32
var p,A,B,C,D,E,q,F,b,r,G,s,t,H,u,I int32
var J,K,v,L,N,O,P int32
_=I
if l2==0{goto c
}
c=l2-1
d=Fn1864(m,l1,c,l3,l4,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=0
if l1==e{g=e
goto b
}
f= *_i32(a,uint32(l1)+20)
if f<=0{g=e
goto b
}
j=1
k=f-j
*_i32(a,uint32(l1)+20)=k
l= *_i32(a,uint32(l1)+28)
if f!=j{goto d
}
n=e
e: *_i32(a,uint32(l1)+16)=n
o=l+k<<2
z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=0
g=z
b:h= *_i32(a,uint32(g)+24)
if h==0{goto f
}
B= *_i32(a,uint32(l0))
C=Fn37997(m,h)
a=m.M
D=Fn1865(m,l0,B,l1,d,c,h,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=base.B2i32(D==0)
g:Fn16142(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d!=0{goto h
}
i:if q!=0{goto j
}
k:N=Fn16175(m,9844351)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn16145(m,l1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j:return
c:i=0
Fn13876(m,i,8486464,i)
a=m.M
w=m.ExcPending
if w==0{goto k
}
a:return
d:y= *_i32(a,uint32(l+f<<2-8))
n=y
goto e
f:p=0
Fn13878(m,8850238,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
q=p
goto g
h:if c!=0{goto l
}
m:Fn11415(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto i
l:b=d
r=c
n:G=int32(*_u8(a,uint32(b+8)))
if uint32((G-7)&255)<=1{goto o
}
Fn13803(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p:v=r-1
if v!=0{b=b+16
r=v
goto n
}
goto m
o:s= *_i32(a,uint32(l0)+8)
if s==0{goto q
}
u=s
r:I=Fn13302(m,u,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto p
q:t=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+8)=t
u=t
goto r
}
func Fn2141(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,o,p,b,e,f,g,c,h,q,r,s,t,d int32
var i,u,v,w,x,j int32
_,_=r,w
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
n= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(n-8))
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
e= *_i32(a,uint32(o))
f= *_i32(a,uint32(e)+8)
if f!=0{goto d
}
e:m.G0=b+16
return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
d:g= *_i32(a,uint32(e))
c=g
f:h=c+8
q=int32(*_u8(a,uint32(h)))
switch q{case 0:goto b
default:case 4,5:goto g
}
t= *_i32(a,uint32(c+4))
d= *_i32(a,uint32(c))
i= *_i32(a,uint32(h))
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=d
if i&65280!=0{goto h
}
i:Fn13636(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn13656(m,l1,l1,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:j=c+32
if uint32(j)<uint32(g+f<<5){c=j
goto f
}
goto e
g:r=Fn13656(m,l1,l1,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:u= *_i32(a,uint32(d))
*_i32(a,uint32(d))=u+1
goto i
}
func Fn2343(m*base.Module,l0 int32,l1 int64){a:=m.M
var f,i,n,b,o,p,j,k,c,g,e,d,l,h,q,r int32
f=0
if l1&524!=0{goto b
}
c:return
b:i= *_i32(a,uint32(l0))
n= *_i32(a,uint32(i)+16)
b=Fn11462(m,(n+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i64(a,uint32(b))=94489280513
*_i64(a,uint32(b)+8)=0
p= *_i32(a,uint32(l0))
j= *_i32(a,uint32(p)+16)
if j!=0{goto e
}
h=f
f: *_i32(a,uint32(b)+16)=h
q=0
*_u8(a,uint32(h+b)+20)=uint8(q)
Fn13803(m,l0)
a=m.M
r=m.ExcPending
if r==0{*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=b
goto c
}
d:return
e:k=20
c=f
g=f
g:e=int32(*_u8(a,uint32(g+(i+k))))
if base.B2i32(126<uint32(e))&base.B2i32(l1&8!=0)!=0{d=c
goto a
}
if base.B2i32(l1&4==0)|base.B2i32(31<uint32(e))==0{d=c
goto a
}
if base.B2i32(l1&512==0)|base.B2i32(e!=96)==0{d=c
goto a
}
*_u8(a,uint32(c+(b+k)))=uint8(e)
d=c+1
a:l=g+1
if uint32(l)<uint32(j){c=d
g=l
goto g
}
h=d
goto f
}
func Fn2621(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var C,b,G,p,q,H,I,J,K,c,D,E,d,L,r,s float64
var N,O,P,Q,e,f,R,t,u,S,T,U,V,g,x,F float64
var h,W,v,w,X,Y,Z,aa,i,j float64
var ab,k,y,ac,ad,l,z,ae,af,n,A,ag,ah,o,B,ai int32
C=float64(0)
if base.F64_lt(l0,float64(-3))!=0{j=C
goto e
}
if base.F64_lt(l0,float64(0))!=0{goto f
}
if base.F64_lt(l0,float64(3))==0{j=C
goto e
}
if base.F64_ne(l0,float64(0))!=0{goto g
}
x=float64(1)
h:F=base.F64_div(l0,float64(3))
if base.F64_eq(F,float64(0))!=0{j=x
goto e
}
h=base.F64_mul(F,float64(3.141592653589793))
ah=m.G0
o=ah-16
m.G0=o
B=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32))&2147483647
if uint32(B)<=1072243195{goto i
}
if 2146435072<=uint32(B){goto j
}
ai=Fn37864(m,h,o)
a=m.M
v= *_f64(a,uint32(o)+8)
w= *_f64(a,uint32(o))
switch ai&3-1{case 0:goto k
case 1:goto l
case 2:goto m
default:}
X=Fn37865(m,w,v,1)
a=m.M
i=X
a:m.G0=o+16
j=base.F64_mul(base.F64_div(i,h),x)
e:return j
f:b=base.F64_mul(l0,float64(-3.141592653589793))
ab=m.G0
k=ab-16
m.G0=k
y=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(y)<=1072243195{goto n
}
if 2146435072<=uint32(y){goto o
}
ac=Fn37864(m,b,k)
a=m.M
p= *_f64(a,uint32(k)+8)
q= *_f64(a,uint32(k))
switch ac&3-1{case 0:goto p
case 1:goto q
case 2:goto r
default:}
H=Fn37865(m,q,p,1)
a=m.M
c=H
b:m.G0=k+16
D=base.F64_div(c,b)
E=base.F64_div(l0,float64(-3))
if base.F64_eq(E,float64(0))!=0{j=D
goto e
}
d=base.F64_mul(E,float64(3.141592653589793))
ad=m.G0
l=ad-16
m.G0=l
z=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32))&2147483647
if uint32(z)<=1072243195{goto s
}
if 2146435072<=uint32(z){goto t
}
ae=Fn37864(m,d,l)
a=m.M
r= *_f64(a,uint32(l)+8)
s= *_f64(a,uint32(l))
switch ae&3-1{case 0:goto u
case 1:goto v
case 2:goto w
default:}
N=Fn37865(m,s,r,1)
a=m.M
e=N
c:m.G0=l+16
return base.F64_mul(D,base.F64_div(e,d))
n:if uint32(y)<1045430272{c=b
goto b
}
G=Fn37865(m,b,float64(0),0)
a=m.M
c=G
goto b
o:c=base.F64_sub(b,b)
goto b
r:K=Fn37863(m,q,p)
a=m.M
c=base.F64_neg(K)
goto b
q:J=Fn37865(m,q,p,1)
a=m.M
c=base.F64_neg(J)
goto b
p:I=Fn37863(m,q,p)
a=m.M
c=I
goto b
s:if uint32(z)<1045430272{e=d
goto c
}
L=Fn37865(m,d,float64(0),0)
a=m.M
e=L
goto c
t:e=base.F64_sub(d,d)
goto c
w:Q=Fn37863(m,s,r)
a=m.M
e=base.F64_neg(Q)
goto c
v:P=Fn37865(m,s,r,1)
a=m.M
e=base.F64_neg(P)
goto c
u:O=Fn37863(m,s,r)
a=m.M
e=O
goto c
g:f=base.F64_mul(l0,float64(3.141592653589793))
af=m.G0
n=af-16
m.G0=n
A=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32))&2147483647
if uint32(A)<=1072243195{goto x
}
if 2146435072<=uint32(A){goto y
}
ag=Fn37864(m,f,n)
a=m.M
t= *_f64(a,uint32(n)+8)
u= *_f64(a,uint32(n))
switch ag&3-1{case 0:goto z
case 1:goto A
case 2:goto B
default:}
S=Fn37865(m,u,t,1)
a=m.M
g=S
d:m.G0=n+16
x=base.F64_div(g,f)
goto h
x:if uint32(A)<1045430272{g=f
goto d
}
R=Fn37865(m,f,float64(0),0)
a=m.M
g=R
goto d
y:g=base.F64_sub(f,f)
goto d
B:V=Fn37863(m,u,t)
a=m.M
g=base.F64_neg(V)
goto d
A:U=Fn37865(m,u,t,1)
a=m.M
g=base.F64_neg(U)
goto d
z:T=Fn37863(m,u,t)
a=m.M
g=T
goto d
i:if uint32(B)<1045430272{i=h
goto a
}
W=Fn37865(m,h,float64(0),0)
a=m.M
i=W
goto a
j:i=base.F64_sub(h,h)
goto a
m:aa=Fn37863(m,w,v)
a=m.M
i=base.F64_neg(aa)
goto a
l:Z=Fn37865(m,w,v,1)
a=m.M
i=base.F64_neg(Z)
goto a
k:Y=Fn37863(m,w,v)
a=m.M
i=Y
goto a
}
func Fn2732(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,r,c,d,e,f,g,h,i,j,k,l,s,t,u,n int32
var o,p,q int32
b= *_i32(a,uint32(l1)+4)
if l4<b{}else{r= *_i32(a,uint32(l1))
if r+b<=l4{}else{c= *_i32(a,uint32(l1)+12)
d=c+l3
if base.B2i32(l3<0)^base.B2i32(d<c)!=0{e=d>>31^ -2147483648
}else{e=d
}
if e<=l3{}else{f= *_i32(a,uint32(l1)+8)
g=f+l2
if base.B2i32(l2<0)^base.B2i32(g<f)!=0{h=g>>31^ -2147483648
}else{h=g
}
if h<=l2{}else{i=l3
j=0
for{k=(l4-b)*(c*f)
l=l2
for{s= *_i32(a,uint32(l1)+16)
t= *_i32(a,uint32(l1)+8)
u=int32(*_u8(a,uint32(s+j*t+k)))
if u!=0{Fn2721(m,l0,l,i,l5)
a=m.M
}else{}
n=1
o=l+n
if h!=o{k=k+n
l=o
continue
}
break
break
}
p=1
q=j+p
if q!=e-l3{i=i+p
j=q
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
func Fn2876(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,e,g,h,r,c,b,i,s,t,d,u,v,j int32
var k,l,f,n,w int32
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
m.G0=q-32
e= *_i32(a,uint32(l0)+32)
g=3
h=e+l2<<(uint(g)%32)
*_i32(a,uint32(l0)+32)=h
r= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=r+base.B2i32(uint32(h)<uint32(e))+int32(uint32(l2)>>29)
c=int32(uint32(e)>>(uint(g)%32))&127
b=128-c
if uint32(b)<=uint32(l2){goto c
}
l=c
f=0
d:n=l2-f
if n!=0{goto e
}
f:w=m.G0
m.G0=w+32
return
b:base.Wasm_trap_unreachable()
for{}
c:i=l0+40
if b!=0{goto g
}
h:s= *_i32(a,uint32(l0)+172)
m.T0[s].(func(*base.Module,int32,int32))(m,l0,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if uint32(c^255)<uint32(l2){goto i
}
k=b
j:l=0
f=k
goto d
g:base.MemoryCopy(m,i+c,l1,b)
goto h
a:return
i:d=b
k:u= *_i32(a,uint32(l0)+172)
m.T0[u].(func(*base.Module,int32,int32))(m,l0,l1+d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=d+128
if uint32(d+255)<uint32(l2){d=j
goto k
}
k=j
goto j
e:base.MemoryCopy(m,l0+l+40,l1+f,n)
goto f
}
func Fn3162(m*base.Module,l0 int32){a:=m.M
var l,n,o,d,p,q,r,s,f,g,t,h,i,e,u,v int32
var j,w,x,y,z,b,c,A,k,B int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
d=o-16
m.G0=d
Fn3096(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+64)
r= *_i32(a,uint32(q)+24)
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f= *_i32(a,uint32(l0)+96)
g=f-16
Fn3096(m,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(l0)+48)
i=12
e=f-i
u= *_i32(a,uint32(h))
v= *_i32(a,uint32(u)+20)
j=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,h,d+i,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[9]))=x
y= *_i32(a,uint32(e))
if 0<y{goto d
}
if j==0{goto b
}
b= *_i32(a,uint32(d)+12)
c=Fn11462(m,(b+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l0)+88)=262
*_i32(a,uint32(l0)+80)=c
B=0
*_u8(a,uint32(b+k))=uint8(B)
b:m.G0=d+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:Fn3104(m,g,8492247)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
e:base.MemoryCopy(m,k,j,b)
goto f
}
func Fn3177(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,r,b,s,j,t,c,u,k,v,w,l,x,d,y,n int32
var z,A,o,p,q,e,f,g,h,B,C int32
var D,E,F int64
i=0
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=4{goto e
}
c=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==4{goto f
}
k=1
v=Fn11526(m,c,b+8,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
o=c
p=k
q=9
g:e=o
f=p
g=q
h=0
c:Fn11503(m,g,f,0,h,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h:m.G0=b+16
return
d:F= *_i64(a,uint32(b)+8)
Fn3175(m,l1,l0+16,F,l0+96)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto h
e:j=4
Fn11502(m,j,j)
a=m.M
t=m.ExcPending
if t==0{e=i
f=i
g=1
h=0
goto c
}
a:return
b:l=9
x=int32(*_u8(a,uint32(l0)+72))
if x!=7{goto i
}
d=l0+80
y=int32(*_u8(a,uint32(l0)+88))
if y==4{goto j
}
n=3
z=Fn11526(m,d,b,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
o=d
p=n
q=l
goto g
f:D= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=D
goto b
i:e=l0- -64
f=2
g=l
h=6
goto c
j:E= *_i64(a,uint32(d))
*_i64(a,uint32(b))=E
goto d
}
func Fn3269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{f:=m.M
var q,a,b,c,d,r,s,g,h,i,j,k,t,u,v,l int32
var w,n,x,y,z,A,F,o,p,G,B,C int32
var D,E,e int64
if 0<=l4{goto c
}
q=l0+l1
if uint32(0-l4)<uint32(l3){goto d
}
a=l0
b=q+l4
e:if l3==1{goto f
}
c=a
d=b
g:D= -1
if uint32(d)<uint32(c){e=D
goto a
}
r=0
if r<l4{goto h
}
s=r
i:g=d
h=d+s-c
j:i=0
if l3==i{n=i
goto b
}
j=g
k=l2
t=l3
k:u=int32(*(*uint8)(unsafe.Add(f,uint32(j))))
v=int32(*(*uint8)(unsafe.Add(f,uint32(k))))
if u==v{goto l
}
n=u-v
b:if n==0{goto m
}
x=1
y=g-x
if uint32(c)<=uint32(y){g=y
h=h-x
goto j
}
e=D
a:return e
f:E= -1
if uint32(b)<uint32(a){e=E
goto a
}
z=0
if z<l4{goto n
}
A=z
o:F=int32(*(*uint8)(unsafe.Add(f,uint32(l2))))
o=b
p=b+A-a
p:G=int32(*(*uint8)(unsafe.Add(f,uint32(o))))
if F==G{goto q
}
B=1
C=o-B
if uint32(a)<=uint32(C){o=C
p=p-B
goto p
}
e=E
goto a
c:a=l0+l4
b=l0+l1-l3
goto e
d:c=l0
d=q-l3
goto g
h:s=l4
goto i
l:l=1
w=t-l
if w!=0{j=j+l
k=k+l
t=w
goto k
}
n=i
goto b
m:return base.I64_extend_i32_s(h)
n:A=l4
goto o
q:return base.I64_extend_i32_s(p)
}
func Fn3355(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,f,o,p,q,r,g,s,t,u,c,h,v int32
var d,i,w,e,x,y,z,A,B,C,D,j int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
f=0
*_i32(a,uint32(b)+12)=f
Fn3096(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+12
if q==8{goto d
}
g=0
e:s=Fn11539(m,p,g,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(u))
h=c-16
Fn3096(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
e=c-12
x= *_i32(a,uint32(d))
y= *_i32(a,uint32(x)+48)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,d,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[9]))=B
C= *_i32(a,uint32(e))
if 0<C{goto g
}
if z!=0{goto h
}
j=2
i: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l0+16
goto e
f:i=0
Fn13876(m,i,8684739,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn3104(m,h,9001414)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:j=3
goto i
}
func Fn3366(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,b,k,l,n,o,e,p,q,r,f,s,t,g,u int32
var c,h,v,i,w,x int32
var y int64
d=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+20)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if n==8{goto c
}
e=0
d:p=Fn11539(m,l,e,8805101,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
y= *_i64(a,uint32(b)+24)
if 2<=uint64(y){goto e
}
t= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(t))
Fn3096(m,g-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *_i32(a,uint32(g-8))
if c==0{goto f
}
i= *_i32(a,uint32(b)+24)
if uint32(i)<=1{goto g
}
h: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:e=l0+16
goto d
e:r=int32(*_u8(a,uint32(l0)+24))
if r==8{goto i
}
f=2
j:Fn11511(m,f,9183956,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
i:f=1
goto j
f:h=0
Fn13876(m,h,8684739,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:w=int32(*_u8(a,uint32(c)+140))
x=w&31|i<<5
*_u8(a,uint32(c)+140)=uint8(x)
goto h
}
func Fn3534(m*base.Module,l0 int32)int64{b:=m.M
var a,f,g,h,d,i,j,k int32
var l,n,e,o,c int64
if l0==0{goto a
}
a=Fn37997(m,l0)
b=m.M
if a==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if base.B2i32(f!=95)&base.B2i32(f!=45)!=0{goto d
}
if uint32(a)<3{goto d
}
l=1
g=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if g==45{c=l
goto b
}
if g!=95{goto e
}
c=l
b:return c
a:c= -1
goto b
e:n=0
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if h==45{c=n
goto b
}
if h==95{c=n
goto b
}
if a==2{goto a
}
d=4
e=2
f:i=l0+d
j=int32(*(*uint8)(unsafe.Add(b,uint32(i-2))))
if base.B2i32(j!=95)&base.B2i32(j!=45)!=0{goto c
}
if uint32(a)<=uint32(d){goto c
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if base.B2i32(k!=95)&base.B2i32(k!=45)!=0{goto c
}
return e+1
d:if a==1{goto a
}
goto e
c:o=e+1
if base.I64_extend_i32_u(a)!=o{d=d+1
e=o
goto f
}
goto a
goto a
}
func Fn3608(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[11]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[12]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[12]))))
if int32(base.Ui32(int32(821559296))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[12]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[12]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3640(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,i,c,j,k,b,l,e,n,o,p,q,r,f,g int32
h=int32(*_u8(a,uint32(l0)+64))
if h&1!=0{goto b
}
c= *(*int32)(unsafe.Add(a,_consts[13]))
j= *_i32(a,uint32(c)+24)
k= *_i32(a,uint32(c)+16)
b=Fn11474(m,(j-int32(uint32(k^-1)>>30)&1)<<4+48)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto c
}
d:if b!=0{goto e
}
f=1
f: *_i32(a,uint32(l1)+8)=f
if b!=0{g=0
goto g
}
h:g= -1
g:return g
b:d=Fn13255(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto i
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
return 0
a:return 0
i: *_i32(a,uint32(l1)+8)=1
goto h
c: *_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b))=34359738369
e=0
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+24)=e
n= *_i32(a,uint32(c)+280)
*_i32(a,uint32(b)+20)=n
Fn13595(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(c)+19))
if p&64!=0{goto j
}
k: *_i32(a,uint32(b)+20)=23768808
goto d
j:q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(q)+24)
*_i64(a,uint32(b+r<<4+40))=0
goto k
e: *_i32(a,uint32(l1))=b
f=776
goto f
}
func Fn3695(m*base.Module,l0 int32)int32{a:=m.M
var n,g,o,e,p,q,r,s,f,t,u,c,v,w,x,y int32
var h,i,z,j,k,A,B,C,l,b,D,d int32
n=m.G0
g=n-16
m.G0=g
o=int32(*_u8(a,uint32(l0)+8))
switch o-2{case 0:goto d
case 1:goto e
case 2,6:goto f
default:case 4:goto g
}
h=int32(*_u8(a,uint32(l0)+8))
if h==10{goto h
}
j=l0
k=h
i:switch k&255-2{case 0:goto j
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
default:l=8793884
}
y:b=l
a: *_i32(a,uint32(g))=b
Fn13878(m,8755219,g)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
d=0
b:m.G0=g+16
return d
d:c=Fn11437(m)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
w=0
*_u8(a,uint32(c)+25)=uint8(w)
x= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(c)+20)=x
y=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
*_u8(a,uint32(c)+24)=uint8(y)
d=c
goto b
e:f=Fn11437(m)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u=0
*_u8(a,uint32(f)+24)=uint8(u)
*_i64(a,uint32(f)+16)=4995989882368163844
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
d=f
goto b
f:r=Fn13649(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
d=r
goto b
g:e= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(e)+4))
if p&64!=0{d=e
goto b
}
q= *_i32(a,uint32(e))
*_i32(a,uint32(e))=q+1
d=e
goto b
c:return 0
w:l=8787396
goto y
k:b=8879606
goto a
j:b=8905609
goto a
r:base.Wasm_trap_unreachable()
for{}
x:b=8524527
goto a
v:b=9023364
goto a
u:b=9017202
goto a
o:b=8423666
goto a
t:b=8952703
goto a
s:b=8952984
goto a
q:b=8987399
goto a
n:b=8850815
goto a
m:b=8524692
goto a
l:b=8482294
goto a
p:A= *_i32(a,uint32(j))
B= *_i32(a,uint32(A)+16)
C= *_i32(a,uint32(B)+4)
b=C+20
goto a
h:i= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(i)+16))
j=i+8
k=z
goto i
}
func Fn3795(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,i,j,u,f,v,k,l,n,w,c,o,b,g,p,x int32
var h,y,z,q,r,s,A,t,B,C,d int32
e=0
i= *_i32(a,uint32(l1))
if i==e{goto c
}
j= *_i32(a,uint32(l0))
if j==0{goto d
}
c=j
o=i
e:b= *_i32(a,uint32(l1)+4)
if b==0{goto f
}
g= *_i32(a,uint32(l0)+4)
if uint32(-2-b)<uint32(g){goto g
}
p=b+g+1
x= *_i32(a,uint32(c-4))
if uint32(x)<uint32(p){goto h
}
q=c
r=g
i:s=q+r
if b!=0{goto j
}
k:A= *_i32(a,uint32(l0)+4)
t=A+b
*_i32(a,uint32(l0)+4)=t
B= *_i32(a,uint32(l0))
C=0
*_u8(a,uint32(B+t))=uint8(C)
d=s
a:return d
c:return 0
d:u= *_i32(a,uint32(l1)+4)
f=Fn3779(m,l2,u+1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
k=0
*_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=f
if f==k{d=e
goto a
}
l=0
*_u8(a,uint32(f))=uint8(l)
n= *_i32(a,uint32(l0))
if n==l{d=e
goto a
}
w= *_i32(a,uint32(l1))
c=n
o=w
goto e
b:return 0
f:return c
g:return 0
h:h=Fn3781(m,l2,c,p)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if h==0{d=0
goto a
}
*_i32(a,uint32(l0))=h
z= *_i32(a,uint32(l0)+4)
q=h
r=z
goto i
j:base.MemoryCopy(m,s,o,b)
goto k
}
func Fn3905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,c,o,e,p,f,q,r,s,g,h,t,u,b,i,v int32
var j,k,l int32
var d int64
n= *_i32(a,uint32(l1)+56)
if n==2{goto c
}
l=0
d:return l
c:c= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+12)
if uint32(c)<=uint32(o){goto a
}
e= *_i32(a,uint32(c)+36)
if e==0{goto a
}
p= *_i32(a,uint32(l0)+44)
f=p-4
q= *_i32(a,uint32(f))
if q!=24{goto a
}
*_i32(a,uint32(l0)+44)=f
*_i32(a,uint32(c)+36)=e-1
a:Fn3865(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+20)
if uint32(s)<=uint32(g+52){goto e
}
b=g
f:i=b+52
*_i32(a,uint32(l0)+20)=i
*_i32(a,uint32(b)+12)=l3
v= *_i32(a,uint32(l2)+8)
d=0
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+84)=d
*_i32(a,uint32(b)+80)=l2
*_i32(a,uint32(b)+68)=l4
j=0
*_i32(a,uint32(b)+64)=j
*_i32(a,uint32(b)+60)=2722
*_i32(a,uint32(b)+56)=v
*_i64(a,uint32(b)+92)=d
*_i32(a,uint32(b)+100)=j
*_i32(a,uint32(b)+52)=2723
k=i
g:l=k
goto d
b:return 0
e:h=Fn3906(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+164)=h
if h!=0{k=0
goto g
}
u= *_i32(a,uint32(l0)+20)
b=u
goto f
}
func Fn3932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int64
d= *_i32(a,uint32(l0)+84)
b=Fn3780(m,d,124)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b!=0{s= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+88)=s
t= *_i64(a,uint32(l0)+100)
*_i64(a,uint32(b)+100)=t
*_i32(a,uint32(b)+80)=21377928
*_i32(a,uint32(b)+76)=2752
*_i32(a,uint32(b)+72)=2751
*_i32(a,uint32(b)+68)=2750
c=0
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+44)=9
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=3
f= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+84)=f
g= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+96)=g
h= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+108)=h
i= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(b)+112)=i
j=int32(*_u8(a,uint32(l0)+122))
*_u8(a,uint32(b)+122)=uint8(j)
k= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+52)=k
l= *_i32(a,uint32(l0)+116)
n=257
*_u16(a,uint32(b)+120)=uint16(n)
*_i32(a,uint32(b)+116)=l
*_i32(a,uint32(b)+16)=l0
o= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b)+52)=o
p= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=p
q= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(b)+112)=q
r= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(b)+56)=r
}else{}
return b
}
func Fn4157(m*base.Module,l0 int32)int32{a:=m.M
var h,i,j,b,c,k,l,n,d,e,o,f,p,q,r,s int32
var g,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O int32
_,_,_,_,_,_=k,x,A,D,G,L
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+144)
if b==0{goto b
}
c= *_i32(a,uint32(l0)+140)
if c!=0{goto d
}
d=b
e:e=d-1
*_i32(a,uint32(l0)+144)=e
if e!=0{goto b
}
if l0!=0{goto f
}
b:O=m.G0
m.G0=O+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:k=Fn4157(m,c)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l0)+140)=0
n= *_i32(a,uint32(l0)+144)
d=n
goto e
}
a:return 0
f:o= *_i32(a,uint32(l0)+140)
if o==0{goto g
}
h:I= *_i32(a,uint32(l0)+44)
J=Fn3743(m,I,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+44)=J
L=Fn4330(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
g:f= *_i32(a,uint32(l0)+120)
if f&1!=0{goto i
}
g=f
j:if g&2!=0{goto k
}
l:w= *_i32(a,uint32(l0)+28)
x=Fn3778(m,w,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+36)
A=Fn3760(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+40)
D=Fn3760(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+64)
G=Fn4330(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
i:p= *_i32(a,uint32(l0)+16)
q=Fn3770(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+16)=q
s= *_i32(a,uint32(l0)+120)
g=s
goto j
k:t= *_i32(a,uint32(l0)+20)
u=Fn3770(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+20)=u
goto l
}
func Fn4281(m*base.Module,l0 int32)int32{a:=m.M
var c,d,h,b,e,i,j,f,g int32
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c)+8)
if d!=0{goto b
}
a:g=0
c:return g
b:h= *_i32(a,uint32(c))
b=h
e=d
d:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
switch j-31{case 0,13,22,70,82,111,112,114,123,124,125,126,148,149,153,154,155,158:g=1
goto c
default:}
f=e-1
if f!=0{b=b+4
e=f
goto d
}
goto a
goto a
}
func Fn4282(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,j,b,k,v,l,n,w,o,f,p,c,x,q,r,y int32
var s,z,A,B,C,d,g,D,h,i,t,E,F,u int32
e= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(e)+8)
if j!=0{goto f
}
q=e
r=0
g:y= *_i32(a,uint32(q))
s= *_i32(a,uint32(y+r<<2-4))
z= *_i32(a,uint32(s)+4)
if z==145{goto h
}
i:B= *_i32(a,uint32(l0)+36)
Fn4291(m,B,l1,22)
a=m.M
C=m.ExcPending
if C!=0{goto j
}
k:d= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(d)+8)
if g==0{goto c
}
D= *_i32(a,uint32(d))
h=D+g<<2-4
i=g
l:t= *_i32(a,uint32(h))
E= *_i32(a,uint32(t)+4)
if E!=145{goto d
}
F= *_i32(a,uint32(t)+12)
if F!=2{goto d
}
*_i32(a,uint32(d)+8)=i-1
c:return
f:b=e
k=j
m:v= *_i32(a,uint32(b))
l= *_i32(a,uint32(v+k<<2-4))
n= *_i32(a,uint32(l)+4)
switch n-113{case 0,29,30,41,42,43,44:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:c=b
goto b
case 32:goto n
default:}
switch n-44{case 0,9:goto a
default:c=b
}
b:x= *_i32(a,uint32(c)+8)
q=c
r=x
goto g
a:o= *_i32(a,uint32(b)+8)
if o==0{goto o
}
*_i32(a,uint32(b)+8)=o-1
o:f= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(f)+8)
if p!=0{b=f
k=p
goto m
}
c=f
goto b
n:w= *_i32(a,uint32(l)+12)
if w==2{c=b
goto b
}
goto a
h:A= *_i32(a,uint32(s)+12)
if A==2{goto k
}
goto i
j:return
e: *_i32(a,uint32(d)+8)=0
goto c
d:u=i-1
if u!=0{h=h-4
i=u
goto l
}
goto e
goto e
}
func Fn4430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,l,g,n,e,f,o,h,i,j,b,c,p,k,q,r int32
var s,t,u,v int32
if l2!=0{goto c
}
d:l= *(*int32)(unsafe.Add(a,_consts[5]))
return l
a:g=l0+20
n= *_i32(a,uint32(l3)+20)
e=n&7
if e!=0{goto e
}
u=Fn4424(m,g,d,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return u
c:d= *_i32(a,uint32(l0)+16)
if l3==22922128{goto a
}
if uint32(l1)<uint32(d){goto a
}
goto d
e:f=e*l1
if uint32(d)<=uint32(f){goto f
}
h=f+g
i=e*l2
j=d-f
if uint32(i)<uint32(j){goto g
}
b=j
h:if 2<=uint32(b){goto i
}
if b==0{goto j
}
s=int32(*_u8(a,uint32(h)))
t= *_i32(a,uint32(s<<2)+uint32(_consts[16]))
return t
f:o= *(*int32)(unsafe.Add(a,_consts[5]))
return o
g:b=i
goto h
i:c=Fn11465(m,b,1,24)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto k
}
l:q=0
*_u8(a,uint32(k+b))=uint8(q)
return c
b:return 0
k:base.MemoryCopy(m,k,h,b)
goto l
j:r= *(*int32)(unsafe.Add(a,_consts[5]))
return r
}
func Fn4787(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,b,c,f,g,r,h,s,t,i,u,j,k,d,l int32
var v,e,w,n,x,o,y,z int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
c=b-16
f= *_i32(a,uint32(c))
if f==0{goto e
}
if f!=0{}
f:h=b-8
*_i64(a,uint32(h))=0
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
i=Fn4785(m,c,3554,0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=b-4
*_i32(a,uint32(j))=0
*_i32(a,uint32(h))=i
switch i{case 0,15,21,22,24,32:goto g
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
v= *_i32(a,uint32(l)+24)
e=v
b: *_i32(a,uint32(j))=e
w=int32(*_u8(a,uint32(l1)+9))
if w==0{goto c
}
n= *_i32(a,uint32(l1))
x= *_i32(a,uint32(n))
o=x-1
*_i32(a,uint32(n))=o
if o!=0{goto c
}
y= *_i32(a,uint32(l1))
Fn13802(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
g:return
d:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
a:return
e:g=0
Fn13876(m,g,9058008,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
goto f
}
func Fn4871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var r,e,b,s,c,t,h,u,v,w,x,i,y,z,A,B int32
var d,C,D,E,F,G,H,f,I,j int32
var k,J,K,g,L,N,l,n,o,p,q int64
_=t
r=m.G0
e=r-16
m.G0=e
b= *_i32(a,uint32(l0))
if l3<=0{goto d
}
if uint64(l3)<2592001{g=l3
goto c
}
s=m.G0
c=s-16
m.G0=c
*_i64(a,uint32(c)+8)=0
k=1000000000
t=Fn37745(m,0,k,c+8)
a=m.M
J= *_i64(a,uint32(c)+8)
K=base.I64_div_u_s(J,k)
m.G0=c+16
g=K+l3
c:if b==0{goto e
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if v==1{goto f
}
n=1
g:i=20
o=n+1
h:y= *_i32(a,uint32(l1)+16)
z= *_i32(a,uint32(l2)+16)
A=Fn36551(m,b,l1+i,y,l2+i,z,g,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{j=0
goto i
}
if b!=0{goto j
}
H=Fn36554(m,38)
a=m.M
f=H
b: *_i32(a,uint32(e))=f
Fn10898(m,0,2,8630733,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=1
q=o-p
if p<q{o=q
goto h
}
k:j= -1
i:m.G0=e+16
return j
d:g=0
goto c
e:h=0
Fn10898(m,h,2,8883298,h)
a=m.M
u=m.ExcPending
if u==0{goto k
}
a:return 0
f:L=Fn36448(m,b,29)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
N=Fn36448(m,b,21)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=1
n=L*(N+l)+l
goto g
j:d= *_i32(a,uint32(b)+540)
if d==0{G=Fn36554(m,0)
a=m.M
f=G
goto b
}
C= *_i32(a,uint32(d)+28)
if C==0{goto l
}
D=int32(*_u8(a,uint32(d)+32))
if D!=0{f=d+32
goto b
}
l:E= *_i32(a,uint32(d)+20)
F=Fn36554(m,E)
a=m.M
f=F
goto b
}
func Fn4911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,g,e,h int64
var q,i,c,j,k,b,r,l,s,f,d,n,o,t,u int32
p= *_i64(a,uint32(l0)+16)
if p<=0{goto b
}
i= *_i32(a,uint32(l0)+uint32(_consts[18]))
if i!=0{goto c
}
k=0
d:b=Fn11454(m,16400)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
l=0
*_i32(a,uint32(b)+8)=l
*_i64(a,uint32(b))=0
s= *_i32(a,uint32(l0)+uint32(_consts[19]))
if s==l{goto e
}
*_i32(a,uint32(k)+8)=b
f: *_i32(a,uint32(l0)+uint32(_consts[18]))=b
f=b
e=0
g: *_i64(a,uint32(f))=e+1
d=f+base.I32_wrap_i64(e)<<4+16
h: *_i32(a,uint32(l2))=d
n=65536
if uint32(n)<=uint32(l1){goto i
}
o=l1
j:t=Fn13257(m,o)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=t
if l1!=0{goto k
}
l:return 0
b:q= *_i32(a,uint32(l0))
d=q
goto h
c:c=i
m:g= *_i64(a,uint32(c))
if g!=1024{f=c
e=g
goto g
}
j= *_i32(a,uint32(c)+8)
if j!=0{c=j
goto m
}
k=c
goto d
a:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[19]))=b
goto f
i:o=n
goto j
k:h= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=h+1
*_i64(a,uint32(l0+base.I32_wrap_i64(h)<<3+24))=base.I64_extend_i32_u(l1)
goto l
}
func Fn4963(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,e,n,o,p,c,d,q,r,s int32
var t,u,v,w,f,x,y,z int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[20]))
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
f= *_i32(a,uint32(d))
x= *_i32(a,uint32(f)+76)
y=m.T0[x].(func(*base.Module,int32)int32)(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(y)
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
func Fn4978(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,e,o,p,q,c,d,r,s,t int32
var u,v,w,x,y,f,z,A,B,C,g int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-48
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+32)=b+44
if l==8{goto d
}
e=0
e:o=Fn11539(m,k,e,9242667,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(q))
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
u= *_i32(a,uint32(d)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(d))
f= *_i32(a,uint32(y))
z= *_i32(a,uint32(f)+4)
A= *_i32(a,uint32(z)+24)
B=m.T0[A].(func(*base.Module,int32)int32)(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto h
}
g=2
i: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:e=l0+16
goto e
a:return
f:r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(c)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:g=3
goto i
}
func Fn4980(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,e,n,o,p,c,d,q,r,s int32
var t,u,v,w,f,x,y,z int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[20]))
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
f= *_i32(a,uint32(d))
x= *_i32(a,uint32(f)+60)
y=m.T0[x].(func(*base.Module,int32)int32)(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(y)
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
func Fn4998(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,n,e,o,p,q,c,d,r,s,t int32
var u,v,w,x,y,f,z,A,B,C,g int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-48
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+32)=b+44
if l==8{goto d
}
e=0
e:o=Fn11539(m,k,e,9242667,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(q))
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
u= *_i32(a,uint32(d)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(d))
f= *_i32(a,uint32(y))
z= *_i32(a,uint32(f)+4)
A= *_i32(a,uint32(z)+40)
B=m.T0[A].(func(*base.Module,int32)int32)(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto h
}
g=3
i: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:e=l0+16
goto e
a:return
f:r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(c)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:g=2
goto i
}
func Fn5007(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,k,l,e,n,o,p,c,d,q,r,s int32
var t,u,v,w,x,f,y,z,A,B int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[21]))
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
if t==0{goto g
}
x= *_i32(a,uint32(d))
f= *_i32(a,uint32(x))
y= *_i32(a,uint32(f)+4)
z= *_i32(a,uint32(y)+108)
A=m.T0[z].(func(*base.Module,int32)int32)(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(A)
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
func Fn5024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,o,p,c,q,r,s int32
var t,u,d,v,w,x,y,z,A,B int32
_,_=f,o
e=m.G0
b=e-48
m.G0=b
*_i32(a,uint32(b)+28)=l3
f=Fn13849(m,b+24,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if h&2==0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[23]))
o=Fn11547(m,b+32,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(b)+24)
if c!=0{goto c
}
d:t= *(*int32)(unsafe.Add(a,_consts[23]))
u= *_i32(a,uint32(b)+32)
if l0!=0{goto e
}
d=9432357
f:Fn11637(m,t,u,8891539,8,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+24)
Fn11415(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[23]))
z= *_i32(a,uint32(b)+32)
Fn11635(m,y,z,8984818,4,base.I64_extend_i32_s(l1))
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11994(m,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g:m.G0=b+48
return
a:return
b: *_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=l1
i= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+8)=i
Fn10898(m,0,2,8632170,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(b)+24)
Fn11415(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto g
c:q= *(*int32)(unsafe.Add(a,_consts[23]))
r= *_i32(a,uint32(b)+32)
Fn11637(m,q,r,8965495,7,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e:d=l0
goto f
}
func Fn5084(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,e,f,g,r,s,t,u,h,i,v,w,j,x int32
var y,k,z,b,c,A,l,n,d int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
e=q-16
m.G0=e
f= *_i32(a,uint32(l0))
if f==0{goto d
}
u= *_i32(a,uint32(f)+8)
if u==0{goto e
}
w= *_i32(a,uint32(f))
j= *_i32(a,uint32(w))
x= *_i32(a,uint32(j)+4)
y= *_i32(a,uint32(x)+112)
k=m.T0[y].(func(*base.Module,int32)int32)(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=Fn37997(m,k)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
n=0
*_u8(a,uint32(b+l))=uint8(n)
d=n
a:m.G0=e+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:g= -1
if l2!=0{d=g
goto a
}
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(e))=s
Fn13876(m,0,9048228,e)
a=m.M
t=m.ExcPending
if t==0{d=g
goto a
}
b:return 0
e:h= -1
if l2!=0{d=h
goto a
}
i=0
Fn13876(m,i,8505515,i)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
d=h
goto a
f:base.MemoryCopy(m,l,k,b)
goto g
}
func Fn5086(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,e,f,g,r,s,t,u,h,i,v,w,j,x int32
var y,k,z,b,c,A,l,n,d int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
e=q-16
m.G0=e
f= *_i32(a,uint32(l0))
if f==0{goto d
}
u= *_i32(a,uint32(f)+8)
if u==0{goto e
}
w= *_i32(a,uint32(f))
j= *_i32(a,uint32(w))
x= *_i32(a,uint32(j)+4)
y= *_i32(a,uint32(x)+116)
k=m.T0[y].(func(*base.Module,int32)int32)(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
b=Fn37997(m,k)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
n=0
*_u8(a,uint32(b+l))=uint8(n)
d=n
a:m.G0=e+16
return d
c:base.Wasm_trap_unreachable()
for{}
d:g= -1
if l2!=0{d=g
goto a
}
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(e))=s
Fn13876(m,0,9048228,e)
a=m.M
t=m.ExcPending
if t==0{d=g
goto a
}
b:return 0
e:h= -1
if l2!=0{d=h
goto a
}
i=0
Fn13876(m,i,8505515,i)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
d=h
goto a
f:base.MemoryCopy(m,l,k,b)
goto g
}
func Fn5186(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,r,s,g,c,h,i,j,d,k,l,e,t,n,o,b int32
var p,u,v,w,x,y,f,z int32
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
g= *_i32(a,uint32(l0)+4)
if g&4194304!=0{goto f
}
if g&16777216==0{goto a
}
o=0
b= *_i32(a,uint32(l0))
if b==o{f=o
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[24]))
u= *_i32(a,uint32(p)+152)
if uint32(b)<uint32(u){goto c
}
v= *_i32(a,uint32(p)+156)
if uint32(v)<=uint32(b){goto c
}
w=Fn5171(m,b,l2)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
f=w
b: *_i32(a,uint32(l0))=f
a:z=m.G0
m.G0=z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c= *_i32(a,uint32(l0))
if c!=0{goto g
}
d=0
h:k= *_i32(a,uint32(d))
if k==0{goto a
}
l=d+4
e=l
i:Fn5186(m,e,l1,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
n=e+8
if uint32(n)<uint32(l+k<<3){e=n
goto i
}
goto a
g:h= *_i32(a,uint32(l1)+316)
i=c-h
*_i32(a,uint32(l0))=i
if c!=h{goto j
}
j=0
k:d=j
goto h
j:j=i+l3
goto k
d:return
c:y= *_i32(a,uint32(l1)+316)
f=b-y
goto b
}
func Fn5395(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,d,F,G,e,l,H,I,J,K,L,N,h,O int32
var n,o,i,b,j,c,p,k,q,r,f,g,s,t,P,u int32
var Q,v,R,S,w,x,y,z,A,T,B int32
C=m.G0
D=m.G4
if C-D<65536{goto e
}
E=m.G0
d=E-16
m.G0=d
F= *_i32(a,uint32(l0)+28)
if F!=0{goto f
}
e= *_i32(a,uint32(l0)+16)
l=e-32
H= *_i32(a,uint32(l))
if H==0{goto g
}
L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=L
h=e-88
Fn11571(m,l1,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=9432357
o=int32(*_u8(a,uint32(h)))
if o==0{goto h
}
i=h+1
b=n
j=5
c=o
i:p=int32(*_u8(a,uint32(b)))
if c!=p{f=b
g=c
goto b
}
if p==0{f=b
g=c
goto b
}
if j==0{f=b
g=c
goto b
}
k=1
q=b+k
r=int32(*_u8(a,uint32(i)))
if r!=0{i=i+k
b=q
j=j-k
c=r
goto i
}
f=q
g=0
b:s=f
t=g
j:P=int32(*_u8(a,uint32(s)))
if t-P==0{goto d
}
u= *_i32(a,uint32(l))
Q= *_i32(a,uint32(u))
v= *_i32(a,uint32(Q)+36)
if v==0{goto d
}
m.T0[v].(func(*base.Module,int32,int32,int32))(m,u,e-96,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d:S= *_i32(a,uint32(l1))
w= *_i32(a,uint32(S)+24)
if 2<w{goto c
}
x=1
y=3-w
if y<=x{goto k
}
z=y
l:A=z
m:Fn11566(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
B=A-1
if B!=0{A=B
goto m
}
c:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
G=m.ExcPending
if G==0{goto c
}
a:return
g:I= *_i32(a,uint32(e)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(d))=J+20
Fn13876(m,0,9022203,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
h:s=n
t=0
goto j
k:z=x
goto l
}
func Fn5796(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,s,i,j,k,l,t,u,n,o int32
var v,w,p,x,y,z,b,A,B,q,C,D int32
_,_=y,C
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto d
}
g=0
if c==g{n=g
goto b
}
h=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==7{goto e
}
i=9
j=1
k=h
l=6
f:Fn11503(m,i,j,0,l,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:o= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(o)+20)
w= *_i32(a,uint32(v))
p= *_i32(a,uint32(o-w))
if p==0{goto g
}
b=p+240
A=int32(*_u8(a,uint32(b)+8))
if A!=0{goto h
}
B= *_i32(a,uint32(b)+16)
q=base.B2i32(B!=0)
i:if q!=0{goto j
}
c:return
e:u= *_i32(a,uint32(h))
n=u
goto b
d:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{f=0
i=d
j=e
k=f
l=f
goto f
}
a:return
g:x= *(*int32)(unsafe.Add(a,_consts[25]))
y=Fn11991(m,x,0,8520894,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
h:q=1
goto i
j:C=Fn5835(m,b,l1,n,9142767)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn6029(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,f,g,c,h,p,i,d,e,q,b,j,r,s,t int32
var k,u,l int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[26]))
g= *(*int32)(unsafe.Add(a,_consts[27]))
if 0<g{goto b
}
c:Fn38023(m,f)
a=m.M
d=0
*(*int32)(unsafe.Add(a,_consts[27]))=d
*(*int32)(unsafe.Add(a,_consts[26]))=d
e= *(*int32)(unsafe.Add(a,_consts[28]))
q= *(*int32)(unsafe.Add(a,_consts[29]))
if d<q{goto d
}
l=0
*(*int32)(unsafe.Add(a,_consts[29]))=l
if e==l{goto e
}
f: *_i32(a,uint32(e))=0
e: *_i32(a,uint32(l1)+8)=3
return
a:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
return
b:c=f+4
h=g
g:p= *_i32(a,uint32(c))
Fn38023(m,p)
a=m.M
i=h-1
if i!=0{c=c+8
h=i
goto g
}
goto c
d:b=e
j=0
h:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r))
Fn38023(m,s)
a=m.M
t= *_i32(a,uint32(b))
Fn38023(m,t)
a=m.M
k=j+1
u= *(*int32)(unsafe.Add(a,_consts[29]))
if k<u{b=b+4
j=k
goto h
}
*(*int32)(unsafe.Add(a,_consts[29]))=0
goto f
}
func Fn6285(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,i,j,k,d,l,n,e,o,p,f,q,r,s int32
var g int32
_=r
h=m.G0
c=16
b=h-c
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=b+12
if j==8{goto c
}
d=0
d:l=Fn11539(m,i,d,9242667,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto e
}
e= *_i32(a,uint32(b)+12)
o=int32(*_u8(a,uint32(e)+8))
if o==8{goto f
}
g:q= *(*int32)(unsafe.Add(a,_consts[31]))
r=Fn11970(m,q,8421528,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=b+16
return
c:d=l0+c
goto d
b:return
e: *_i32(a,uint32(l1)+8)=2
goto a
h:g=int32(*_u16(a,uint32(f)+148))
if g&2!=0{goto i
}
if g&1!=0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
f:p= *_i32(a,uint32(e))
f= *_i32(a,uint32(p-8))
if f!=0{goto h
}
goto g
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=2
goto a
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
goto a
}
func Fn7074(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,g,n,o,h,p,q,r,s,t,d,u,v int32
var e,w,c,x,i,y,f,z,A int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto e
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-16))
if b==0{goto f
}
q=int32(*_u8(a,uint32(b)))
if q!=2{goto b
}
r= *_i32(a,uint32(b)+76)
if r==0{goto b
}
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
d= *_i32(a,uint32(b)+72)
if d&1!=0{goto g
}
e=d
h:if e!=0{f=e
goto c
}
w= *_i32(a,uint32(b)+76)
c=Fn13279(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i= *_i32(a,uint32(b)+72)
if i&1!=0{goto i
}
*_i32(a,uint32(b)+72)=c
f=c
c:z= *_i32(a,uint32(l1))
Fn13322(m,z,f,1836)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
e:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:return
f:g= *(*int32)(unsafe.Add(a,_consts[32]))
if g!=0{goto j
}
k:h=0
Fn13876(m,h,8521472,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
j:n= *_i32(a,uint32(g)+16)
o= *(*int32)(unsafe.Add(a,_consts[33]))
if n==o{goto d
}
goto k
b: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto d
g:u= *(*int32)(unsafe.Add(a,_consts[34]))
v= *_i32(a,uint32(u+d))
e=v
goto h
i:y= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(y+i))=c
f=c
goto c
}
func Fn7353(m*base.Module)int32{a:=m.M
var h,x,d,y,z,A,e,b,B,k,l,f,c,i,n,j int32
var g,C,o,p,q,r,D,s,t,u,v,E,w int32
h=0
x=m.G0
d=x-256
m.G0=d
y= *(*int32)(unsafe.Add(a,_consts[35]))
z=Fn5951(m,d,y,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!= -1{goto b
}
w=h
c:m.G0=d+256
return w
a:return 0
b:e= *(*int32)(unsafe.Add(a,_consts[35]))
b=Fn11462(m,(e+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
k=b+20
if e!=0{goto d
}
v=k
e:E=0
*_u8(a,uint32(v))=uint8(E)
w=b
goto c
d:l= -1
f=int32(*(*int8)(unsafe.Add(a,_consts[36])))
c=h
i=h
n=e
j=k
g=d
f:if c<f{goto g
}
o=c
p=i
q=g
h:r=p&65535
D=int32(*_u8(a,uint32(r&int32(int64(l<<(uint(f)%32))^int64(l)))+uint32(_consts[37])))
*_u8(a,uint32(j))=uint8(D)
s=1
t=j+s
u=n-s
if u!=0{c=o-f
i=int32(uint32(r)>>(uint(f)%32))
n=u
j=t
g=q
goto f
}
v=t
goto e
g:C=int32(*_u8(a,uint32(g)))
o=c+8
p=int32(int64(i)|int64(C<<(uint(c)%32)))
q=g+1
goto h
}
func Fn7422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,d,c,j,e,k,l,n,o,p,f,q,g,r,s,t int32
var h,b int32
i=m.G0
d=16
c=i-d
m.G0=c
if l5!=d{goto c
}
j=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if j&1==0{goto c
}
e=0
Fn13876(m,e,8767830,e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b= -1
a:m.G0=c+16
return b
c:l= *(*int32)(unsafe.Add(a,_consts[38]))
if l==2{goto e
}
if l5==8{goto d
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if o&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
p=m.ExcPending
if p==0{b= -1
goto a
}
b:return 0
e:Fn7367(m,2,8875545)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b= -1
goto a
d:f= *_i32(a,uint32(l1)+16)
q=Fn37997(m,l1+20)
a=m.M
if f!=q{goto f
}
if f!=0{goto g
}
h:if l1!=0{goto i
}
h=0
j: *_i32(a,uint32(l2+l3))=h
b=0
goto a
f:g= -1
if l5==8{b=g
goto a
}
r= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=r
Fn10898(m,0,2,8582612,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
b=g
goto a
g:Fn10898(m,8729643,8192,9043542,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto h
i:h=l1+20
goto j
}
func Fn7466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var S,e,T,U,b,V,q,l,W,r,h,n,X,s,Y,Z int32
var t,i,u,aa,f,g,v,ab,o,w,x,ac,y,ad,z,A int32
var B,j,C,k,D,E,F,G,H,I,c,d,J,K,L,N int32
var O,P,Q,R,p,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au int64
S= *_i32(a,uint32(l0)+64)
e= *_i32(a,uint32(l0)+88)
T= *_i32(a,uint32(e)+24)
U= *_i32(a,uint32(e)+16)
b=Fn11462(m,(T-int32(uint32(U^-1)>>30)&1)<<4+120)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
q=72
base.MemoryFill(m,b,int32(0),q)
*_i32(a,uint32(b)+64)=S
l=b+q
Fn13598(m,l,e)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
r=0
*_i32(a,uint32(l)+24)=r
h= *_i32(a,uint32(e)+24)
if h==r{goto a
}
n=b+104
X=int32(*_u8(a,uint32(e)+19))
if X&2==0{goto c
}
s= *_i32(a,uint32(e)+216)
if s==0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[34]))
Z= *_i32(a,uint32(Y+s))
t=Z
e:i= *_i32(a,uint32(t))
u=i+h<<4
aa=int32(*_u8(a,uint32(e)))
if aa!=1{goto f
}
B=h&3
if B!=0{goto g
}
H=n
I=i
h:if uint32((h-1)&268435455)<3{goto a
}
c=H
d=I
i:an= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=an
ao= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ao
J=24
ap= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=ap
K=16
aq= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aq
L=40
ar= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=ar
N=32
as= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=as
O=48
at= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=at
P=56
au= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=au
Q= -64
R=d-Q
if R!=u{c=c-Q
d=R
goto i
}
a: *_i32(a,uint32(b)+28)=l3
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=p
ae= *_i32(a,uint32(p)+20)
*_i32(a,uint32(p)+20)=ae+1
if l4!=0{goto j
}
k:if l5==0{goto d
}
ah=int32(*_u8(a,uint32(l5)+20))
if ah==0{goto d
}
ai=int32(*_u8(a,uint32(l5)+4))
if ai&64==0{goto l
}
m: *_i32(a,uint32(b)+24)=l6
*_i32(a,uint32(b)+20)=l5
d:Fn443(m,b,l1,0)
a=m.M
ak=m.ExcPending
if ak==0{*_i32(a,uint32(l2)+8)=776
*_i32(a,uint32(l2))=l
return
}
b:return
c:t=e+32
goto e
f:f=n
g=i
n:v=4
ab= *_i32(a,uint32(g+v))
o= *_i32(a,uint32(g))
w=8
x= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=x
*_i32(a,uint32(f+v))=ab
*_i32(a,uint32(f))=o
if x&65280!=0{goto o
}
p:y=12
ad= *_i32(a,uint32(g+y))
*_i32(a,uint32(f+y))=ad
z=16
A=g+z
if A!=u{f=f+z
g=A
goto n
}
goto a
o:ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
goto p
g:j=n
C=B
k=i
q:al= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=al
am= *_i64(a,uint32(k))
*_i64(a,uint32(j))=am
D=16
E=j+D
F=k+D
G=C-1
if G!=0{j=E
C=G
k=F
goto q
}
H=E
I=F
goto h
j:af=int32(*_u8(a,uint32(l4)+4))
if af&64==0{goto r
}
s: *_i32(a,uint32(b)+16)=l4
goto k
r:ag= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=ag+1
goto s
l:aj= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aj+1
goto m
}
func Fn7599(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,K,f,u,v,n,c,o,d,p,L,N,q,w,x,y int32
var g,h,O,P,Q,z,A,b,r,B,C,D,E,R,e,F int32
var S,i,s,j,G,H,k,I,J,T,t int32
l=Fn37997(m,l1)
a=m.M
K=Fn37997(m,l0)
a=m.M
f=l0
d:if l==0{goto e
}
u=int32(*_u8(a,uint32(f)))
if u!=0{goto f
}
y=l1
g:g=y
h=0
a:O=Fn37838(m,h)
a=m.M
P=int32(*_u8(a,uint32(g)))
Q=Fn37838(m,P)
a=m.M
z=O-Q
h:if z==0{goto i
}
I=10
J=Fn37989(m,f,I)
a=m.M
T=int32(*_u8(a,uint32(J)))
if T==I{goto j
}
t=0
k:if t!=0{f=t+1
goto d
}
return 0
e:z=0
goto h
f:v=1
n=f+v
c=l1
o=l-v
d=u
l:p=int32(*_u8(a,uint32(c)))
if p==0{g=c
h=d
goto a
}
if o==0{g=c
h=d
goto a
}
if d!=p{goto m
}
n:q=1
w=c+q
x=int32(*_u8(a,uint32(n)))
if x!=0{n=n+q
c=w
o=o-q
d=x
goto l
}
y=w
goto g
m:L=Fn37838(m,d)
a=m.M
N=Fn37838(m,p)
a=m.M
if L!=N{g=c
h=d
goto a
}
goto n
i:A=f+l
b=A
r=A
o:B=int32(*_u8(a,uint32(b)))
if base.B2i32(B!=32)&base.B2i32(B!=9)==0{goto p
}
D=10
E=Fn37989(m,b,D)
a=m.M
R=int32(*_u8(a,uint32(E)))
if R==D{goto q
}
e=0
r:if e==0{goto s
}
if uint32(e)<=uint32(b){k=e
goto b
}
F=e-1
S=int32(*_u8(a,uint32(F)))
if S==13{goto t
}
i=e
u:if uint32(i)<=uint32(b){H=i
goto c
}
s=i
v:j=s-1
G=int32(*_u8(a,uint32(j)))
if base.B2i32(G!=32)&base.B2i32(G!=9)!=0{H=s
goto c
}
if uint32(b)<uint32(j){s=j
goto v
}
k=j
b: *_i32(a,uint32(l2))=k-r
return b
p:C=1
b=b+C
r=r+C
goto o
q:e=E
goto r
s:k=l0+K
goto b
c:k=H
goto b
t:i=F
goto u
j:t=J
goto k
}
func Fn7635(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,x,y,i,z,A,B,j,C,g,k,l,d,n,o int32
var p,q,r,h,s,e,t,u,f,D,c,v,E int32
w=m.G0
b=w-16
m.G0=b
Fn7692(m,l2,b+12,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(b)+8)
i=Fn15433(m,l1,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if i!=0{goto e
}
if l2==0{goto f
}
p=Fn37997(m,l2)
a=m.M
q=0
if q<p{goto g
}
r=q
h:h=r
i:s=Fn13251(m,27997528,l2,h)
a=m.M
if s!=0{f=s
goto c
}
e=0
if l0==e{c=e
goto a
}
t= *_i32(a,uint32(l0)+64)
if t==0{c=e
goto a
}
u=Fn13251(m,t,l2,h)
a=m.M
if u==0{c=e
goto a
}
f=u
c:D= *_i32(a,uint32(f))
c=D
a:v= *_i32(a,uint32(b)+8)
if v!=0{goto j
}
d:m.G0=b+16
return c
b:return 0
e:A= *_i32(a,uint32(i)+8)
B= *_i32(a,uint32(b)+12)
j=Fn7636(m,l0,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j!=0{c=j
goto a
}
g= *_i32(a,uint32(b)+12)
k=Fn37997(m,g)
a=m.M
l=Fn13251(m,27997528,g,k)
a=m.M
if l!=0{f=l
goto c
}
d=0
if l0==d{c=d
goto a
}
n= *_i32(a,uint32(l0)+64)
if n==0{c=d
goto a
}
o=Fn13251(m,n,g,k)
a=m.M
if o!=0{f=o
goto c
}
c=d
goto a
f:h=0
goto i
g:r=p
goto h
j:Fn11415(m,v)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto d
goto d
}
func Fn7806(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,o,g,p,q,f,r,d,h,i,j,s,t,e,u int32
var v,k,w,b int32
var l int64
n=m.G0
c=n-32
m.G0=c
o=int32(*_u8(a,uint32(l0)+8))
switch o-4{case 0:goto c
default:case 2:goto d
}
f=Fn13649(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if f==0{b= -1
goto a
}
d=f
h=f
e:i=h+20
j=Fn14050(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if j==0{goto f
}
*_i32(a,uint32(l1))=j
e=0
g:if d==0{b=e
goto a
}
u=int32(*_u8(a,uint32(d)+4))
if u&64!=0{b=e
goto a
}
v= *_i32(a,uint32(d))
k=v-1
*_i32(a,uint32(d))=k
if k!=0{b=e
goto a
}
Fn11415(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=e
a:m.G0=c+32
return b
d:q= *_i32(a,uint32(l0))
d=0
h=q
goto e
c:l= *_i64(a,uint32(l0))
if!(4294967296<=uint64(l)){*_u32(a,uint32(l1))=uint32(l)
b=0
goto a
}
g= -1
*_i32(a,uint32(c)+16)=g
Fn13880(m,8446794,c+16)
a=m.M
p=m.ExcPending
if p==0{b=g
goto a
}
b:return 0
f: *_i32(a,uint32(c))=i
Fn10898(m,0,2,9005285,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
e= -1
goto g
}
func Fn7895(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,d,p int32
var q,r,s,t int64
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
if k!=64{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
q= *_i64(a,uint32(d)+24)
r= *_i64(a,uint32(d)+16)
s= *_i64(a,uint32(d)+8)
t= *_i64(a,uint32(d))
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i64(a,uint32(c)+20)=t
*_i64(a,uint32(c)+28)=s
*_i64(a,uint32(c)+36)=r
*_i64(a,uint32(c)+44)=q
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,l,1,8839414,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7896(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,d,p int32
var q,r,s,t int64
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
if k!=64{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
q= *_i64(a,uint32(d)+56)
r= *_i64(a,uint32(d)+48)
s= *_i64(a,uint32(d)+40)
t= *_i64(a,uint32(d)+32)
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i64(a,uint32(c)+20)=t
*_i64(a,uint32(c)+28)=s
*_i64(a,uint32(c)+36)=r
*_i64(a,uint32(c)+44)=q
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,l,1,8839414,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7907(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,d,p int32
var q,r,s,t int64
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
if k!=96{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
q= *_i64(a,uint32(d)+88)
r= *_i64(a,uint32(d)+80)
s= *_i64(a,uint32(d)+72)
t= *_i64(a,uint32(d)+64)
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i64(a,uint32(c)+20)=t
*_i64(a,uint32(c)+28)=s
*_i64(a,uint32(c)+36)=r
*_i64(a,uint32(c)+44)=q
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,l,1,8839513,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7911(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s int32
var t int64
c=m.G0
b=c-48
m.G0=b
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+28
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b)+12)=b+32
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+36
e=Fn11538(m,d,8543686,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto c
}
i= *_i32(a,uint32(b)+24)
if i!=64{goto d
}
l= *_i32(a,uint32(b)+28)
if l!=32{goto e
}
p= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(b)+44)
t=int64(*_u32(a,uint32(b)+32))
r= *_i32(a,uint32(b)+40)
s=Fn37000(m,p,q,t,r)
a=m.M
if s!=0{goto f
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
c:g= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
d:j= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,j,1,8837528,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:n= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,n,3,8838962,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7943(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,d,p int32
var q,r,s,t int64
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
if k!=64{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
q= *_i64(a,uint32(d)+24)
r= *_i64(a,uint32(d)+16)
s= *_i64(a,uint32(d)+8)
t= *_i64(a,uint32(d))
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i64(a,uint32(c)+20)=t
*_i64(a,uint32(c)+28)=s
*_i64(a,uint32(c)+36)=r
*_i64(a,uint32(c)+44)=q
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,l,1,8839464,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7944(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,l,n,c,o,d,p int32
var q,r,s,t int64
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
if k!=64{goto d
}
c=Fn11440(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
q= *_i64(a,uint32(d)+56)
r= *_i64(a,uint32(d)+48)
s= *_i64(a,uint32(d)+40)
t= *_i64(a,uint32(d)+32)
p=0
*_u8(a,uint32(c)+52)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i64(a,uint32(c)+20)=t
*_i64(a,uint32(c)+28)=s
*_i64(a,uint32(c)+36)=r
*_i64(a,uint32(c)+44)=q
b:m.G0=b+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,l,1,8839464,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7969(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,c,q,r int32
var s,t int32
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
f=Fn11538(m,e,8549570,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto c
}
j= *_i32(a,uint32(b)+20)
if j!=32{goto d
}
n= *_i32(a,uint32(b)+16)
if n!=32{goto e
}
c=Fn11440(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
Fn36986(m,c+20,r,s)
a=m.M
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
t=0
*_u8(a,uint32(c)+52)=uint8(t)
b:m.G0=b+32
return
a:return
c:h= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
d:k= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,k,1,8839874,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e:o= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,o,2,8839874,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn8008(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,r,c,s,g,t,u,v int32
var e,d,w,f,x,y,z,h,A,B,C,D,E int32
_=C
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
k=Fn11538(m,j,8635180,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
p= *_i32(a,uint32(b)+8)
if p!=64{goto d
}
c=Fn11454(m,3608)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=3584
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
t= *_i32(a,uint32(b)+12)
u=Fn36931(m,c+2420,g,t)
a=m.M
if u!=0{goto e
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
E=0
*_u8(a,uint32(c)+3604)=uint8(E)
b:m.G0=b+16
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[32]))
Fn7880(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:q= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,q,1,8840473,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:v=m.G0
e=v-16
*_i32(a,uint32(e)+12)=g
d=0
f:w= *_i32(a,uint32(e)+12)
f=0
*_u8(a,uint32(w+d))=uint8(f)
x= *_i32(a,uint32(e)+12)
*_u8(a,uint32(x+d+1))=uint8(f)
y= *_i32(a,uint32(e)+12)
*_u8(a,uint32(y+d+2))=uint8(f)
z= *_i32(a,uint32(e)+12)
*_u8(a,uint32(z+d+3))=uint8(f)
h=d+4
if 3584!=h{d=h
goto f
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[41]))
C=Fn11970(m,B,8647430,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn8376(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,d,k,l,n,o,p,q,b,e,r,f int32
var s,t,u,v int32
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+24)
if c==0{goto c
}
j= *_i32(a,uint32(c)+64)
d= *_i32(a,uint32(j)+24)
if d==0{goto c
}
m.T0[d].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:l=int32(*_u8(a,uint32(l0)+40))
if l!=0{goto f
}
g:o=int32(*_u8(a,uint32(l0)+56))
if o!=0{goto h
}
i:q= *_i32(a,uint32(l0)+72)
if q&-2!=2{goto d
}
b= *_i32(a,uint32(l0)+88)
if b!=0{goto j
}
k:t=int32(*_u8(a,uint32(l0)+104))
if t==0{goto d
}
Fn13803(m,l0+96)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+104)=0
d:v=m.G0
m.G0=v+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:Fn13803(m,l0+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto g
h:Fn13803(m,l0+48)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
goto i
j:e= *_i32(a,uint32(b)+4)
if e&64!=0{goto b
}
r= *_i32(a,uint32(b))
f=r-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
if e&128!=0{goto l
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b: *_i32(a,uint32(l0)+88)=0
goto k
l:Fn38023(m,b)
a=m.M
goto b
}
func Fn8440(m*base.Module,l0 int32){a:=m.M
var c,l,n,o,p,e,q,r,s,t,u,v,f,w,x,b int32
var y,d,z,g,A,h,B,i,j,C,D,E,k int32
var F int64
d:c= *_i32(a,uint32(l0)+24)
if c!=0{goto e
}
f:e= *_i32(a,uint32(l0)+96)
q= *_i32(a,uint32(e)+64)
r= *_i32(a,uint32(q)+16)
m.T0[r].(func(*base.Module,int32))(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn8439(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto d
}
b:return
g:Fn8376(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(f)+64)
x= *_i32(a,uint32(w)+8)
b=m.T0[x].(func(*base.Module,int32)int32)(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{goto c
}
d= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+40)=g
*_i32(a,uint32(l0)+36)=z
*_i32(a,uint32(l0)+32)=d
if g&65280==0{goto c
}
A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A+1
c:h= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(h)+64)
i= *_i32(a,uint32(B)+12)
if i!=0{goto h
}
F= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+48)=F
k=4
i: *_i32(a,uint32(l0)+56)=k
goto b
e:l= *_i32(a,uint32(c)+64)
n= *_i32(a,uint32(l)+4)
o=m.T0[n].(func(*base.Module,int32)int32)(m,c)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto g
}
goto f
a:return
h:j=l0+48
m.T0[i].(func(*base.Module,int32,int32))(m,h,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[32]))
if D==0{goto b
}
Fn13803(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
goto i
}
func Fn8471(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,g,s,t,h,e,u,v,i,w,x,j,y,z,f int32
var k,l,A,n,o,B,C,D,p,c,E,F,G,q,d int32
var H int64
_,_=s,w
r=m.G0
b=r-48
m.G0=b
g= *_i32(a,uint32(l1)+80)
if g!=0{goto d
}
q=0
*_i32(a,uint32(l0)+8)=q
H=int64(*_u32(a,uint32(l2)+8))
*_i64(a,uint32(l0))=H
d=q
b:m.G0=b+48
return d
d:s=28000172
t= *(*int32)(unsafe.Add(a,_consts[42]))
h=1
*(*int32)(unsafe.Add(a,_consts[42]))=t+h
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=l2
e=0
*_i32(a,uint32(b)+24)=e
u= *_i32(a,uint32(l1)+104)
Fn12023(m,g,l1+88,u,b+16,h,b+32,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
i= -1
w=28000172
x= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[42]))=x-1
j=int32(*_u8(a,uint32(b)+24))
if j!=6{goto e
}
G= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+8)=G
d=0
goto b
c:return 0
e:if j==0{d=i
goto b
}
y= *_i32(a,uint32(l1)+104)
z= *_i32(a,uint32(y)+4)
f=b+16
k=int32(*_u8(a,uint32(f)+8))
if k==10{goto f
}
n=f
o=k
g:switch o&255-2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8,9,13,15:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 14:goto t
case 16:goto u
case 17:goto v
default:p=8793884
}
w:c=p
a: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=z
Fn13878(m,9054713,b)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
Fn13803(m,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
d=i
goto b
u:p=8787396
goto w
i:c=8879606
goto a
h:c=8905609
goto a
p:base.Wasm_trap_unreachable()
for{}
v:c=8524527
goto a
t:c=9023364
goto a
s:c=9017202
goto a
m:c=8423666
goto a
r:c=8952703
goto a
q:c=8952984
goto a
o:c=8987399
goto a
l:c=8850815
goto a
k:c=8524692
goto a
j:c=8482294
goto a
n:B= *_i32(a,uint32(n))
C= *_i32(a,uint32(B)+16)
D= *_i32(a,uint32(C)+4)
c=D+20
goto a
f:l= *_i32(a,uint32(f))
A=int32(*_u8(a,uint32(l)+16))
n=l+8
o=A
goto g
}
func Fn8614(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,e,o,f,g,p,h,i,j,k,q,b,c,r,s int32
var t,l,u,v,w int32
var x int64
d=1
n= *_i32(a,uint32(l0)+28)
if n!=d{goto d
}
g=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==7{goto e
}
h=1
i=g
j=9
k=6
f:Fn11503(m,j,h,0,k,i)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
e:b= *_i32(a,uint32(g))
c= *_i32(a,uint32(b)+24)
if c==0{goto g
}
r=int32(*_u8(a,uint32(b)+8))
if r&4==0{goto a
}
s= *_i32(a,uint32(b)+20)
if s!=c{goto a
}
x= *_i64(a,uint32(b)+40)
if x!=base.I64_extend_i32_u(c){goto a
}
t= *_i32(a,uint32(l0)+52)
l= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=t
*_i32(a,uint32(l1))=b
if l&65280==0{goto c
}
u= *_i32(a,uint32(b))
*_i32(a,uint32(b))=u+1
return
d:e=1
Fn11502(m,e,e)
a=m.M
o=m.ExcPending
if o==0{f=0
h=f
i=0
j=d
k=f
goto f
}
b:return
g: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
return
c:return
a:v=Fn13323(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=v
goto c
}
func Fn8830(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,g,h,p,d,i,j,q,r,c,e,s,t,k,u int32
var l,n,f,v int32
var w int64
_=u
o=m.G0
b=o-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto d
}
if g==0{c=1
goto a
}
d=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i!=4{goto e
}
w= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=w
c=0
a:e=Fn13998(m,63)
a=m.M
s= *(*int32)(unsafe.Add(a,_consts[43]))
if s== -1{goto f
}
g:t= *_i32(a,uint32(b)+8)
if c!=0{goto h
}
k=t
i:u=Fn13998(m,k)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(e)
j:m.G0=b+16
return
b:Fn11503(m,l,f,0,f,n)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
goto j
d:h=1
Fn11502(m,0,h)
a=m.M
p=m.ExcPending
if p==0{l=h
n=0
f=0
goto b
}
c:return
k:q=Fn11526(m,d,b+8,1)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q==0{l=9
n=d
f=j
goto b
}
c=0
goto a
e:j=1
if i!=j{goto k
}
*_i64(a,uint32(b)+8)=0
c=1
goto a
f: *(*int32)(unsafe.Add(a,_consts[43]))=e
goto g
h:k=e
goto i
}
func Fn9055(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,e,k,l,n,b,o,p,q,r,f,g,s,t int32
var u,c,v,h,w int32
d=28090392
i= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=i
j=int32(*_u8(a,uint32(l0-31)))
if j!=0{goto a
}
b:f= *_i32(a,uint32(l0-56))
if f!=0{goto c
}
d:h= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(l1))=h
w= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l2))=(w-h)>>4
return 0
a:e= *(*int32)(unsafe.Add(a,_consts[45]))
k= *(*int32)(unsafe.Add(a,_consts[46]))
if e==k{goto e
}
b=e
f:o= *_i32(a,uint32(l0-36))
p= *_i32(a,uint32(l0-40))
q= *_i32(a,uint32(l0-32))
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=p
r= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[45]))=r+16
goto b
e:Fn13218(m,d)
a=m.M
l=m.ExcPending
if l==0{n= *(*int32)(unsafe.Add(a,_consts[45]))
b=n
goto f
}
g:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[45]))
s= *(*int32)(unsafe.Add(a,_consts[46]))
if g==s{goto h
}
c=g
i: *_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=f+8
v= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[45]))=v+16
goto d
h:Fn13218(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
u= *(*int32)(unsafe.Add(a,_consts[45]))
c=u
goto i
}
func Fn9183(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,i,j,r,k,l,c,s,d,t,n,u,v,e,f int32
var g,h,w,x,y,o,z,A,B,C,D,p int32
var E int64
q=m.G0
b=q-16
m.G0=b
*_i64(a,uint32(b)+8)=15
i= *_i32(a,uint32(l0)+28)
if uint32(i-3)<=4294967293{goto e
}
l=l0+48
c=9
s=int32(*_u8(a,uint32(l0)+56))
if s!=c{goto f
}
if i==1{goto b
}
d=l0- -64
t=int32(*_u8(a,uint32(l0)+72))
if t==4{goto g
}
n=2
u=Fn11526(m,d,b+8,n)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto b
}
e=n
f=d
g=c
h=0
c:Fn11503(m,g,e,0,h,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+16
return
b:x= *_i32(a,uint32(l))
y= *(*int32)(unsafe.Add(a,_consts[47]))
o=Fn13504(m,x,8546585,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if o==0{goto d
}
A= *_i32(a,uint32(o))
B= *_i32(a,uint32(b)+8)
C=Fn14081(m,A,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto h
}
p=3
i: *_i32(a,uint32(l1)+8)=p
goto d
e:j=1
Fn11502(m,j,2)
a=m.M
r=m.ExcPending
if r==0{k=0
e=k
f=0
g=j
h=k
goto c
}
a:return
f:e=1
f=l
g=c
h=14
goto c
g:E= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=E
goto b
h:p=2
goto i
}
func Fn9316(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,c,k,f,l,n,o,g,p,h,q,r,d,e,s int32
var t,u,v,w,x,i,y int32
j=m.G0
b=j-16
m.G0=b
c= *_i32(a,uint32(l1))
k=int32(*_u8(a,uint32(l1)+8))
if k==6{d=l1
e=c
goto b
}
*_i32(a,uint32(b))=c
f= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=f
l= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=l
if f&65280!=0{goto d
}
g=f
e:if g&255==6{goto f
}
h=Fn11532(m,b,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{d=b
e=h
goto b
}
Fn11508(m,1,4,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=b
g:Fn13803(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h:m.G0=b+16
return
b:s=int32(*_u8(a,uint32(l2)+8))
if s!=7{goto i
}
u= *_i32(a,uint32(e)+16)
if u==0{goto j
}
w= *_i32(a,uint32(l2))
Fn9313(m,l0,e,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:if d!=b{goto h
}
i=d
goto g
d:n= *_i32(a,uint32(c))
*_i32(a,uint32(c))=n+1
o=int32(*_u8(a,uint32(b)+8))
g=o
goto e
f:p= *_i32(a,uint32(b))
d=b
e=p
goto b
a:return
i:Fn11508(m,2,6,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
j: *_i32(a,uint32(l0)+8)=6
v= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(l0))=v
goto c
}
func Fn9350(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,c,x,d,y,z,l,n,A,o,b,B,C,p,q int32
var D,r,e,E,s,t,u,F,G,H,v,w,f,g,h,i int32
var I int32
j=0
k=1
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=uint32(k){goto e
}
d=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto f
}
l=1
n=Fn11520(m,d,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n==0{v=d
w=l
goto c
}
o=n
g:b=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B==6{goto h
}
p=2
q=Fn11520(m,b,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q==0{v=b
w=p
goto c
}
r=q
i:e=c-2
E=int32(*_u8(a,uint32(l0)+27))
if E&8!=0{goto j
}
t=20
if e!=0{goto k
}
u=0
l:F=Fn9189(m,o+t,r+t,e,u,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -3{goto m
}
d:return
b:Fn11503(m,f,h,0,i,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
e:Fn11502(m,2,-1)
a=m.M
x=m.ExcPending
if x==0{f=k
g=j
h=j
i=0
goto b
}
a:return
c:f=9
g=v
h=w
i=4
goto b
f:z= *_i32(a,uint32(d))
o=z
goto g
h:C= *_i32(a,uint32(b))
r=C
goto i
j:if e!=0{goto n
}
s=2
o:f=10
g=b
h=s
i=0
goto b
n:s=c
goto o
k:u=l0+80
goto l
m:Fn11495(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
goto d
}
func Fn9466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var W,h,o,X,x,p,y,i,j,z,Y,Z,A,q,B,r int32
var d,aa,b,ab,e,ac,c,s,C,ad,ae,D,E,t,af,ag int32
var F,ah,g,G,ai,aj,H,I,ak,k,al,am,J,K,L,an int32
var l,N,ao,O,ap,P,Q,R,u,S,aq,n,ar,as,T,at int32
var v,au,U,av,f int32
var V,aw,ax,w,ay,az int64
_=aw
W=m.G0
h=W-16
m.G0=h
V= *_i64(a,uint32(l2)+8)
if V==0{goto j
}
w=V
k:o= *_i32(a,uint32(l1)+16)
X= *_i32(a,uint32(l1)+12)
x= *_i32(a,uint32(o+(X|base.I32_wrap_i64(w))<<2))
if x== -1{goto l
}
p=x+o
y= *_i32(a,uint32(p)+24)
if y==l2{r=p
goto d
}
i=p
j=y
m:ay= *_i64(a,uint32(i)+16)
if ay!=w{goto b
}
if j==0{goto b
}
z= *_i32(a,uint32(j)+16)
Y= *_i32(a,uint32(l2)+16)
if z!=Y{goto b
}
Z=Fn37983(m,j+20,l2+20,z)
a=m.M
if Z==0{r=i
goto d
}
b:A= *_i32(a,uint32(i)+12)
if A== -1{goto n
}
q=A+o
B= *_i32(a,uint32(q)+24)
if B!=l2{i=q
j=B
goto m
}
r=q
d:d=r
e:if d==0{f= -1
goto a
}
aa=int32(*_u8(a,uint32(d)+8))
if aa!=12{n=d
goto f
}
b= *_i32(a,uint32(d))
ab=int32(*_u8(a,uint32(b)+8))
if ab!=0{n=b
goto f
}
e= *_i32(a,uint32(l4))
ac=int32(*_u8(a,uint32(e)+15))
if ac&64!=0{goto o
}
al= *_i32(a,uint32(e)+16)
am= *_i32(a,uint32(al)+224)
J= *_i32(a,uint32(am+(b-e-32)>>2))
if J!=0{S=J
goto p
}
K= *_i32(a,uint32(e)+16)
L= *_i32(a,uint32(K)+124)
if L!=0{goto q
}
r:R=0
s:u=R
t:if u==0{goto u
}
S=u
p:aq= *_i32(a,uint32(S)+28)
if aq&33554431!=0{f=0
goto a
}
u:f= -1
a:m.G0=h+16
return f
j:aw=Fn13772(m,l2)
a=m.M
ax= *_i64(a,uint32(l2)+8)
w=ax
goto k
l:d=0
goto e
n:d=0
goto e
f:ar=Fn13284(m,l0,l2,n)
a=m.M
as=m.ExcPending
if as!=0{goto g
}
if ar==0{goto v
}
v=0
au=int32(*_u8(a,uint32(n)+9))
if au==v{f=v
goto a
}
U= *_i32(a,uint32(n))
av= *_i32(a,uint32(U))
*_i32(a,uint32(U))=av+1
f=v
goto a
o:c=e
w:s=(b-c-32)>>4
if s<0{goto h
}
C= *_i32(a,uint32(c)+16)
ad= *_i32(a,uint32(C)+24)
if ad<=s{goto h
}
ae= *_i32(a,uint32(C)+224)
D= *_i32(a,uint32(ae+s<<2))
if D==0{I=c
goto i
}
k=D
c:u=k
goto t
i:ak=Fn13597(m,I,b)
a=m.M
k=ak
goto c
x:ai= *_i32(a,uint32(g)+16)
aj= *_i32(a,uint32(ai)+224)
H= *_i32(a,uint32(aj+(b-g-32)>>2))
if H!=0{k=H
goto c
}
I=g
goto i
h:E=0
t= *_i32(a,uint32(c)+12)
if t<E{k=E
goto c
}
if 1073741824<=uint32(t){goto y
}
g=c
G=t
z:if G&1073741824!=0{c=g
goto w
}
goto x
y:az=int64(*_u32(a,uint32(c)+8))
af=Fn13327(m,28089768,az)
a=m.M
ag= *_i32(a,uint32(af))
F= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(F)+12)
g=F
G=ah
goto z
q:an= *_i32(a,uint32(K)+120)
l=an
N=L<<5
A:ao=int32(*_u8(a,uint32(l+8)))
if ao!=0{goto B
}
C:P=32
Q=N-P
if Q!=0{l=l+P
N=Q
goto A
}
goto r
B:O= *_i32(a,uint32(l))
ap= *_i32(a,uint32(O))
if ap==b-e{R=O
goto s
}
goto C
g:return 0
v: *_i32(a,uint32(h))=l3
T=0
Fn10898(m,T,2,8590101,h)
a=m.M
at=m.ExcPending
if at!=0{goto g
}
f=T
goto a
}
func Fn9583(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,b,g,h,x,c,y,z,i,j,A,k,d,B,l int32
var C,D,n,o,p,q,r,s,t,E,F int32
var u,v,G,e int64
f=0
u=0
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=u
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto d
}
c=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto e
}
i=1
j=Fn11520(m,c,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j!=0{k=j
goto c
}
n=c
o=i
p=4
f:q=9
r=p
s=n
t=o
g:Fn11503(m,q,t,0,r,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h:m.G0=b+16
return
b:Fn9575(m,l1,k,e,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto h
i:G= *_i64(a,uint32(b)+8)
e=G
goto b
d:h=1
Fn11502(m,h,2)
a=m.M
x=m.ExcPending
if x==0{q=h
r=0
s=f
t=f
goto g
}
a:return
c:if g==1{goto j
}
d=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B==4{goto k
}
l=2
C=Fn11526(m,d,b+8,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
n=d
o=l
p=0
goto f
e:z= *_i32(a,uint32(c))
k=z
goto c
j:e=u
goto b
k:v= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=v
e=v
goto b
}
func Fn9655(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,u,b,g,h,i,v,j,k,l,n,w,o int32
var p,x,y,q,r,z,A,c,B,s,C int32
d=0
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto e
}
b=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g==6{goto f
}
h=1
if g==h{goto b
}
i=Fn11520(m,b,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{q=i
goto c
}
j=9
k=b
l=h
n=5
g:Fn11503(m,j,l,0,n,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:c= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=c
if s&65280!=0{goto h
}
i:return
c:r= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(r)+16)
Fn11636(m,z,r,8934007,8,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
b:p= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(p)+16)
Fn11632(m,x,p,8934007,8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
f:o= *_i32(a,uint32(b))
if o!=0{q=o
goto c
}
goto b
e:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{j=e
k=d
l=d
n=0
goto g
}
a:return
h:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
goto i
}
func Fn9656(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,u,b,g,h,i,v,j,k,l,n,w,o int32
var p,x,y,q,r,z,A,c,B,s,C int32
d=0
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto e
}
b=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g==6{goto f
}
h=1
if g==h{goto b
}
i=Fn11520(m,b,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{q=i
goto c
}
j=9
k=b
l=h
n=5
g:Fn11503(m,j,l,0,n,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:c= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=c
if s&65280!=0{goto h
}
i:return
c:r= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(r)+16)
Fn11636(m,z,r,8998892,8,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
b:p= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(p)+16)
Fn11632(m,x,p,8998892,8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
f:o= *_i32(a,uint32(b))
if o!=0{q=o
goto c
}
goto b
e:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{j=e
k=d
l=d
n=0
goto g
}
a:return
h:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
goto i
}
func Fn9660(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,u,b,g,h,i,v,j,k,l,n,w,o int32
var p,x,y,q,r,z,A,c,B,s,C int32
d=0
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto e
}
b=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g==6{goto f
}
h=1
if g==h{goto b
}
i=Fn11520(m,b,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{q=i
goto c
}
j=9
k=b
l=h
n=5
g:Fn11503(m,j,l,0,n,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:c= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=c
if s&65280!=0{goto h
}
i:return
c:r= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(r)+16)
Fn11636(m,z,r,8404567,5,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
b:p= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(p)+16)
Fn11632(m,x,p,8404567,5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
f:o= *_i32(a,uint32(b))
if o!=0{q=o
goto c
}
goto b
e:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{j=e
k=d
l=d
n=0
goto g
}
a:return
h:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
goto i
}
func Fn9661(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,t,f,u,b,g,h,i,v,j,k,l,n,w,o int32
var p,x,y,q,r,z,A,c,B,s,C int32
d=0
e=1
t= *_i32(a,uint32(l0)+28)
if t!=e{goto e
}
b=l0+48
g=int32(*_u8(a,uint32(l0)+56))
if g==6{goto f
}
h=1
if g==h{goto b
}
i=Fn11520(m,b,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{q=i
goto c
}
j=9
k=b
l=h
n=5
g:Fn11503(m,j,l,0,n,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:c= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=c
if s&65280!=0{goto h
}
i:return
c:r= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(r)+16)
Fn11636(m,z,r,8490075,8,q)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
b:p= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(p)+16)
Fn11632(m,x,p,8490075,8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
f:o= *_i32(a,uint32(b))
if o!=0{q=o
goto c
}
goto b
e:f=1
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{j=e
k=d
l=d
n=0
goto g
}
a:return
h:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
goto i
}
func Fn9665(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,k,l,n,o,c,p,q,d,e int32
var b,f int64
_,_=l,p
g=Fn3776(m,28081412,8192)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[48]))=0
*(*int64)(unsafe.Add(a,_consts[49]))=0
*(*int32)(unsafe.Add(a,_consts[50]))=28081412
i=Fn4335(m,28081712)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto b
}
base.MemoryCopy(m,int32(28081456),int32(22464464),int32(256))
k=255
*(*uint8)(unsafe.Add(a,_consts[51]))=uint8(k)
d=0
c:if d== -1{goto d
}
e=0
e:return e
b:l=Fn4337(m,28081712,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
*(*int64)(unsafe.Add(a,_consts[52]))=b
*(*int64)(unsafe.Add(a,_consts[53]))=b
*(*int64)(unsafe.Add(a,_consts[54]))=b
*(*int64)(unsafe.Add(a,_consts[55]))=b
*(*int64)(unsafe.Add(a,_consts[56]))=b
Fn4353(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
*(*int64)(unsafe.Add(a,_consts[49]))=f
*(*int64)(unsafe.Add(a,_consts[57]))=f
c=0
*(*int32)(unsafe.Add(a,_consts[48]))=c
p=Fn3778(m,28081412,c)
a=m.M
q=m.ExcPending
if q==0{*(*int64)(unsafe.Add(a,_consts[58]))=0
*(*int32)(unsafe.Add(a,_consts[59]))=0
d= -1
goto c
}
a:return 0
d:e= -1
goto e
}
func Fn9754(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a0,k,f,z,l,a1,ah,ai,A,a2,aj,B,a3,ak,v,al int32
var am,an,C,a4,ao,ap,D,a5,aq,E,F,G,a6,ar,g,b int32
var a7,q,a8,a9,ba,bb,bc,bd,be,H,bf,n,as,at,bg,au int32
var I,bh,av,J,bi,aw,ax,w,ay,az,K,bj,aA,L,bk,aB int32
var N,O,P,bl,aC,h,c,bm,r,aD,bn,bo,bp,bq,br,bs int32
var bt,Q,bu,o,aE,aF,bv,aG,R,bw,aH,S,bx,aI,aJ,x int32
var aK,aL,T,by,aM,U,bz,aN,V,W,X,bA,aO,i,d,bB int32
var s,bC,bD,bE,bF,bG,bH,bI,Y,bJ,p,aP,aQ,bK,aR,Z int32
var bL,aS,aa,bM,aT,aU,y,aV,aW,ab,bN,aX,ac,bO,aY,ad int32
var ae,af,bP,aZ,j,u,t,bQ,bR,bS,bT,bU,bV,bW,ag,bX int32
var e int32
a0=m.G0
k=a0-16
m.G0=k
f=1
if l0==0{e=f
goto a
}
if l1==0{e=f
goto a
}
if uint32(l2)<=uint32(l1){e=f
goto a
}
z=0
*_u8(a,uint32(k)+12)=uint8(z)
l=k+12
if uint32(l2)<=uint32(l1){g=z
goto b
}
a1=int32(*_u8(a,uint32(l1)))
ah=a1-48
switch ah{case 0:goto r
case 1:goto s
case 2:goto t
case 3,4,5,6,7,8,9:goto u
default:g=z
}
b:b=g
f:if b==0{e=f
goto a
}
if uint32(l2)<=uint32(b){e=f
goto a
}
a7=int32(*_u8(a,uint32(b)))
if a7!=46{e=f
goto a
}
q=k+12
a8=int32(*_u8(a,uint32(q)))
switch a8-1{case 0:goto v
case 1:goto w
case 2:goto x
default:}
y:bf=0
*_u8(a,uint32(q))=uint8(bf)
n=k+12
as=b+1
at=0
if uint32(l2)<=uint32(as){h=at
goto c
}
bg=int32(*_u8(a,uint32(as)))
au=bg-48
switch au{case 0:goto z
case 1:goto A
case 2:goto B
case 3,4,5,6,7,8,9:goto C
default:h=at
}
c:c=h
g:if c==0{e=f
goto a
}
if uint32(l2)<=uint32(c){e=f
goto a
}
bm=int32(*_u8(a,uint32(c)))
if bm!=46{e=f
goto a
}
r=k+12
aD=1
bn=int32(*_u8(a,uint32(r)))
switch bn-aD{case 0:goto D
case 1:goto E
case 2:goto F
default:}
G:bu=0
*_u8(a,uint32(r))=uint8(bu)
o=k+12
aE=c+1
aF=0
if uint32(l2)<=uint32(aE){i=aF
goto d
}
bv=int32(*_u8(a,uint32(aE)))
aG=bv-48
switch aG{case 0:goto H
case 1:goto I
case 2:goto J
case 3,4,5,6,7,8,9:goto K
default:i=aF
}
d:d=i
h:if d==0{e=f
goto a
}
if uint32(l2)<=uint32(d){e=f
goto a
}
bB=int32(*_u8(a,uint32(d)))
if bB!=46{e=f
goto a
}
s=k+12
bC=int32(*_u8(a,uint32(s)))
switch bC-1{case 0:goto L
case 1:goto M
case 2:goto N
default:}
O:bJ=0
*_u8(a,uint32(s))=uint8(bJ)
p=k+12
aP=d+1
aQ=0
if uint32(l2)<=uint32(aP){j=aQ
goto e
}
bK=int32(*_u8(a,uint32(aP)))
aR=bK-48
switch aR{case 0:goto P
case 1:goto Q
case 2:goto R
case 3,4,5,6,7,8,9:goto S
default:j=aQ
}
e:u=j
i:if u!=l2{e=f
goto a
}
t=k+12
bQ=int32(*_u8(a,uint32(t)))
switch bQ-1{case 0:goto T
case 1:goto U
case 2:goto V
default:}
W:bX=0
*_u8(a,uint32(t))=uint8(bX)
e=0
a:m.G0=k+16
return e
u:Fn9757(m,l,ah&255)
a=m.M
G=l1+1
if uint32(l2)<=uint32(G){g=l2
goto b
}
a6=int32(*_u8(a,uint32(G)))
ar=a6-48
if 9<uint32(ar&255){g=G
goto b
}
Fn9757(m,l,ar&255)
a=m.M
g=l1+2
goto b
t:Fn9757(m,l,2)
a=m.M
v=l1+1
if uint32(l2)<=uint32(v){goto X
}
al=int32(*_u8(a,uint32(v)))
am=al-48
switch am{case 0,1,2,3,4:goto Y
case 5:goto Z
case 6,7,8,9:goto aa
default:g=v
goto b
}
s:ai=1
Fn9757(m,l,ai)
a=m.M
A=l1+ai
if uint32(l2)<=uint32(A){goto ab
}
a2=int32(*_u8(a,uint32(A)))
aj=(a2-48)&255
if 9<uint32(aj){g=A
goto b
}
Fn9757(m,l,aj)
a=m.M
B=l1+2
if uint32(l2)<=uint32(B){g=l2
goto b
}
a3=int32(*_u8(a,uint32(B)))
ak=(a3-48)&255
if 9<uint32(ak){g=B
goto b
}
Fn9757(m,l,ak)
a=m.M
b=l1+3
goto f
r:Fn9757(m,l,0)
a=m.M
b=l1+1
goto f
ab:b=l2
goto f
X:b=l2
goto f
j:Fn9757(m,l,F&255)
a=m.M
b=v+E
goto f
aa:E=1
F=am
goto j
Z:Fn9757(m,l,5)
a=m.M
ap=2
D=l1+ap
if uint32(l2)<=uint32(D){g=l2
goto b
}
a5=int32(*_u8(a,uint32(D)))
aq=a5-48
if uint32(aq&255)<6{E=ap
F=aq
goto j
}
g=D
goto b
Y:Fn9757(m,l,(al-48)&255)
a=m.M
an=2
C=l1+an
if uint32(l2)<=uint32(C){g=l2
goto b
}
a4=int32(*_u8(a,uint32(C)))
ao=a4-48
if uint32(ao&255)<10{E=an
F=ao
goto j
}
g=C
goto b
k: *_u8(a,uint32(l0))=uint8(H)
goto y
x:bc=int32(*_u8(a,uint32(q)+3))
bd=int32(*_u8(a,uint32(q)+2))
be=int32(*_u8(a,uint32(q)+1))
H=bc+(bd*10+be*100)
goto k
w:ba=int32(*_u8(a,uint32(q)+2))
bb=int32(*_u8(a,uint32(q)+1))
H=ba+bb*10
goto k
v:a9=int32(*_u8(a,uint32(q)+1))
H=a9
goto k
C:Fn9757(m,n,au&255)
a=m.M
P=b+2
if uint32(l2)<=uint32(P){h=l2
goto c
}
bl=int32(*_u8(a,uint32(P)))
aC=bl-48
if 9<uint32(aC&255){h=P
goto c
}
Fn9757(m,n,aC&255)
a=m.M
h=b+3
goto c
B:ax=2
Fn9757(m,n,ax)
a=m.M
w=b+ax
if uint32(l2)<=uint32(w){goto ac
}
ay=int32(*_u8(a,uint32(w)))
az=ay-48
switch az{case 0,1,2,3,4:goto ad
case 5:goto ae
case 6,7,8,9:goto af
default:h=w
goto c
}
A:Fn9757(m,n,1)
a=m.M
I=b+2
if uint32(l2)<=uint32(I){goto ag
}
bh=int32(*_u8(a,uint32(I)))
av=(bh-48)&255
if 9<uint32(av){h=I
goto c
}
Fn9757(m,n,av)
a=m.M
J=b+3
if uint32(l2)<=uint32(J){h=l2
goto c
}
bi=int32(*_u8(a,uint32(J)))
aw=(bi-48)&255
if 9<uint32(aw){h=J
goto c
}
Fn9757(m,n,aw)
a=m.M
c=b+4
goto g
z:Fn9757(m,n,0)
a=m.M
c=b+2
goto g
ag:c=l2
goto g
ac:c=l2
goto g
l:Fn9757(m,n,O&255)
a=m.M
c=w+N
goto g
af:N=1
O=az
goto l
ae:Fn9757(m,n,5)
a=m.M
L=b+3
if uint32(l2)<=uint32(L){h=l2
goto c
}
bk=int32(*_u8(a,uint32(L)))
aB=bk-48
if uint32(aB&255)<6{N=2
O=aB
goto l
}
h=L
goto c
ad:Fn9757(m,n,(ay-48)&255)
a=m.M
K=b+3
if uint32(l2)<=uint32(K){h=l2
goto c
}
bj=int32(*_u8(a,uint32(K)))
aA=bj-48
if uint32(aA&255)<10{N=2
O=aA
goto l
}
h=K
goto c
m: *_u8(a,uint32(l0+aD))=uint8(Q)
goto G
F:br=int32(*_u8(a,uint32(r)+3))
bs=int32(*_u8(a,uint32(r)+2))
bt=int32(*_u8(a,uint32(r)+1))
Q=br+(bs*10+bt*100)
goto m
E:bp=int32(*_u8(a,uint32(r)+2))
bq=int32(*_u8(a,uint32(r)+1))
Q=bp+bq*10
goto m
D:bo=int32(*_u8(a,uint32(r)+1))
Q=bo
goto m
K:Fn9757(m,o,aG&255)
a=m.M
X=c+2
if uint32(l2)<=uint32(X){i=l2
goto d
}
bA=int32(*_u8(a,uint32(X)))
aO=bA-48
if 9<uint32(aO&255){i=X
goto d
}
Fn9757(m,o,aO&255)
a=m.M
i=c+3
goto d
J:aJ=2
Fn9757(m,o,aJ)
a=m.M
x=c+aJ
if uint32(l2)<=uint32(x){goto ah
}
aK=int32(*_u8(a,uint32(x)))
aL=aK-48
switch aL{case 0,1,2,3,4:goto ai
case 5:goto aj
case 6,7,8,9:goto ak
default:i=x
goto d
}
I:Fn9757(m,o,1)
a=m.M
R=c+2
if uint32(l2)<=uint32(R){goto al
}
bw=int32(*_u8(a,uint32(R)))
aH=(bw-48)&255
if 9<uint32(aH){i=R
goto d
}
Fn9757(m,o,aH)
a=m.M
S=c+3
if uint32(l2)<=uint32(S){i=l2
goto d
}
bx=int32(*_u8(a,uint32(S)))
aI=(bx-48)&255
if 9<uint32(aI){i=S
goto d
}
Fn9757(m,o,aI)
a=m.M
d=c+4
goto h
H:Fn9757(m,o,0)
a=m.M
d=c+2
goto h
al:d=l2
goto h
ah:d=l2
goto h
n:Fn9757(m,o,W&255)
a=m.M
d=x+V
goto h
ak:V=1
W=aL
goto n
aj:Fn9757(m,o,5)
a=m.M
U=c+3
if uint32(l2)<=uint32(U){i=l2
goto d
}
bz=int32(*_u8(a,uint32(U)))
aN=bz-48
if uint32(aN&255)<6{V=2
W=aN
goto n
}
i=U
goto d
ai:Fn9757(m,o,(aK-48)&255)
a=m.M
T=c+3
if uint32(l2)<=uint32(T){i=l2
goto d
}
by=int32(*_u8(a,uint32(T)))
aM=by-48
if uint32(aM&255)<10{V=2
W=aM
goto n
}
i=T
goto d
o: *_u8(a,uint32(l0+2))=uint8(Y)
goto O
N:bG=int32(*_u8(a,uint32(s)+3))
bH=int32(*_u8(a,uint32(s)+2))
bI=int32(*_u8(a,uint32(s)+1))
Y=bG+(bH*10+bI*100)
goto o
M:bE=int32(*_u8(a,uint32(s)+2))
bF=int32(*_u8(a,uint32(s)+1))
Y=bE+bF*10
goto o
L:bD=int32(*_u8(a,uint32(s)+1))
Y=bD
goto o
S:Fn9757(m,p,aR&255)
a=m.M
af=d+2
if uint32(l2)<=uint32(af){j=l2
goto e
}
bP=int32(*_u8(a,uint32(af)))
aZ=bP-48
if 9<uint32(aZ&255){j=af
goto e
}
Fn9757(m,p,aZ&255)
a=m.M
j=d+3
goto e
R:aU=2
Fn9757(m,p,aU)
a=m.M
y=d+aU
if uint32(l2)<=uint32(y){goto am
}
aV=int32(*_u8(a,uint32(y)))
aW=aV-48
switch aW{case 0,1,2,3,4:goto an
case 5:goto ao
case 6,7,8,9:goto ap
default:j=y
goto e
}
Q:Fn9757(m,p,1)
a=m.M
Z=d+2
if uint32(l2)<=uint32(Z){goto aq
}
bL=int32(*_u8(a,uint32(Z)))
aS=(bL-48)&255
if 9<uint32(aS){j=Z
goto e
}
Fn9757(m,p,aS)
a=m.M
aa=d+3
if uint32(l2)<=uint32(aa){j=l2
goto e
}
bM=int32(*_u8(a,uint32(aa)))
aT=(bM-48)&255
if 9<uint32(aT){j=aa
goto e
}
Fn9757(m,p,aT)
a=m.M
u=d+4
goto i
P:Fn9757(m,p,0)
a=m.M
u=d+2
goto i
aq:u=l2
goto i
am:u=l2
goto i
p:Fn9757(m,p,ae&255)
a=m.M
u=y+ad
goto i
ap:ad=1
ae=aW
goto p
ao:Fn9757(m,p,5)
a=m.M
ac=d+3
if uint32(l2)<=uint32(ac){j=l2
goto e
}
bO=int32(*_u8(a,uint32(ac)))
aY=bO-48
if uint32(aY&255)<6{ad=2
ae=aY
goto p
}
j=ac
goto e
an:Fn9757(m,p,(aV-48)&255)
a=m.M
ab=d+3
if uint32(l2)<=uint32(ab){j=l2
goto e
}
bN=int32(*_u8(a,uint32(ab)))
aX=bN-48
if uint32(aX&255)<10{ad=2
ae=aX
goto p
}
j=ab
goto e
q: *_u8(a,uint32(l0+3))=uint8(ag)
goto W
V:bU=int32(*_u8(a,uint32(t)+3))
bV=int32(*_u8(a,uint32(t)+2))
bW=int32(*_u8(a,uint32(t)+1))
ag=bU+(bV*10+bW*100)
goto q
U:bS=int32(*_u8(a,uint32(t)+2))
bT=int32(*_u8(a,uint32(t)+1))
ag=bS+bT*10
goto q
T:bR=int32(*_u8(a,uint32(t)+1))
ag=bR
goto q
}
func Fn9777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,o,h,f,p,d,b,q,r,c,s,t,i,j,e int32
var u,v,w,x,k,g,y int32
_=t
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if uint32(l1)<uint32(l2){goto e
}
f:k=l2
g:g=k
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:h= *(*int32)(unsafe.Add(a,_consts[60]))
f=l1
h:p=int32(*_u8(a,uint32(f)))
if p!=47{goto i
}
d=f+1
b=Fn9775(m,l0,d,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{k=0
goto g
}
r= *_i32(a,uint32(l3)+4)
c=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto j
}
v= *_i32(a,uint32(l0))
Fn9780(m,v,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
g=0
goto b
i:g=f
goto b
a:return 0
c:if uint32(b)<uint32(l2){f=b
goto h
}
goto f
k:x= *_i32(a,uint32(e)+52)
*_i32(a,uint32(x)+8)=c
*_i32(a,uint32(e)+52)=c
goto c
j:t=base.B2i32(b==d)
if b==d{goto l
}
i=b
m: *_i32(a,uint32(c)+4)=i
if b==d{goto n
}
j=d
o: *_i32(a,uint32(c))=j
e= *_i32(a,uint32(l0))
u= *_i32(a,uint32(e)+48)
if u!=0{goto k
}
*_i32(a,uint32(e)+52)=c
*_i32(a,uint32(e)+48)=c
goto c
l:i=h
goto m
n:j=h
goto o
}
func Fn9806(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,f,w,d,j,k,x,g,y,z,A,B,C,e,h int32
var D,l,n,i,E,o,p,c,F,q,G,H,I,J,K,r int32
var L,s,N,O,P,t,b int32
_=x
u=m.G0
v=m.G4
if u-v<65536{goto g
}
f=23633176
w=m.G0
d=w-16
m.G0=d
j=2
if l0==0{b=j
goto a
}
k=0
if base.B2i32(l1==k)==base.B2i32(l2!=k){b=j
goto a
}
x=23633176
g=0
y= *(*int32)(unsafe.Add(a,_consts[61]))
if y==0{e=g
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[62]))
if z==0{e=g
goto c
}
A= *(*int32)(unsafe.Add(a,_consts[63]))
if A==0{e=g
goto c
}
B= *(*int32)(unsafe.Add(a,_consts[64]))
if B==0{e=g
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[65]))
e=base.B2i32(C!=0)
c:if e!=1{goto h
}
if l1==0{goto e
}
h=0
if l1==h{c=h
goto b
}
if uint32(l2)<=uint32(l1){c=h
goto b
}
D=int32(*_u8(a,uint32(l1)))
switch D-65{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57:goto i
default:c=h
}
b:if c!=0{goto e
}
b=1
a:m.G0=d+16
return b
g:base.Wasm_trap_unreachable()
for{}
h:b=10
goto a
e:F= *_i32(a,uint32(l0)+76)
if F!=1{goto f
}
q= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
if q==G{goto f
}
H= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[H].(func(*base.Module,int32,int32))(m,f,q)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
f: *_i64(a,uint32(l0))=0
if l1==0{goto j
}
L= *_i32(a,uint32(l0)+76)
if L==0{goto k
}
l: *_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
O=Fn9741(m,l0,d+8,f)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
if O!=0{goto m
}
t=3
n:b=t
goto a
i:l=1
n=l1+l
if uint32(l2)<=uint32(n){c=l
goto b
}
i=n
o:E=int32(*_u8(a,uint32(i)))
switch E-43{case 0,2,3,5,6,7,8,9,10,11,12,13,14,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79:goto p
default:c=0
goto b
}
q:c=o
goto b
p:o=1
p=i+o
if p!=l2{i=p
goto o
}
goto q
d:return 0
j:J=Fn9749(m,l0,f)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
if J!=1{goto r
}
r=0
s:b=r
goto a
r:r=3
goto s
k:s=Fn9771(m,l0,f)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
if s!=0{b=s
goto a
}
goto l
m:t=0
goto n
}
func Fn9918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,f,l,n,o,p,b,q,g,r,h,e,s,i,t int32
var j,u,d int32
var v,w int64
k=m.G0
c=k-16
m.G0=c
f=l1+20
l= *_i32(a,uint32(l1)+16)
n=int32(*_u8(a,uint32(f+l-1)))
if n!=125{goto c
}
b=Fn11437(m)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(b)+16)=8
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+28)=uint8(g)
v= *_i64(a,uint32(f))
*_i64(a,uint32(b)+20)=v
w= *_i64(a,uint32(l0)+108)
r= *_i32(a,uint32(l0)+104)
h=20
*_i32(a,uint32(c)+4)=r+h
*_i64(a,uint32(c)+8)=w
*_i32(a,uint32(c))=b+h
e=Fn13852(m,g,8390265,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
i= *_i32(a,uint32(b)+4)
if i&64!=0{d=e
goto a
}
t= *_i32(a,uint32(b))
j=t-1
*_i32(a,uint32(b))=j
if j!=0{d=e
goto a
}
if i&128!=0{goto d
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
d=e
a:m.G0=c+16
return d
c:o=int32(*_u8(a,uint32(l1)+4))
if o&64!=0{d=l1
goto a
}
p= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=p+1
d=l1
goto a
b:return 0
d:Fn38023(m,b)
a=m.M
d=e
goto a
}
func Fn10102(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,d,e,X,t,Y,Z,u,aa,ab,v,ac,w,ad,ae,c int32
var x,y,af,z,ag,i,b,ah,ai,A,aj,ak,al,g,am,B int32
var j,k,C,an,D,E,ao,F,l,G,ap,aq,ar,as,at,au int32
var H,av,h,aw,I,n,o,J,ax,K,L,ay,N,p,O,az int32
var aA,aB,aC,aD,aE,aF,P,Q,R,f,aG,q,S,r,T,s int32
var U int32
var V int64
W=m.G0
d=W-16
m.G0=d
e= *_i32(a,uint32(l1))
Fn9966(m,d,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=int32(*_u8(a,uint32(d)+8))
if t==0{goto d
}
Y= *_i32(a,uint32(e)+8)
Z=Fn37990(m,Y,8574157)
a=m.M
if base.B2i32(Z==0)&base.B2i32(t==1)!=0{goto d
}
u=Fn9983(m,e,d,0,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(d)+9))
if ab==0{goto e
}
v= *_i32(a,uint32(d))
ac= *_i32(a,uint32(v))
w=ac-1
*_i32(a,uint32(v))=w
if w!=0{goto e
}
ad= *_i32(a,uint32(d))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:if u!=0{goto g
}
d:c=Fn38022(m,24)
a=m.M
V=0
*_i64(a,uint32(c)+4)=V
*_i32(a,uint32(c))=8394058
*_i64(a,uint32(c)+12)=V
*_i32(a,uint32(c)+20)=0
x=0
*_i32(a,uint32(l2)+20)=x
y=8939413
af= *_i32(a,uint32(e)+8)
z=int32(*_u8(a,uint32(af)))
if base.B2i32(z!=58)&base.B2i32(z!=36)==x{goto h
}
i=Fn9951(m)
a=m.M
Fn9945(m,i,36)
a=m.M
Fn9943(m,i,e)
a=m.M
b=i
i:ah= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(b))
A=ah+ai
aj=int32(*_u8(a,uint32(A-2)))
if aj!=58{goto f
}
ak=int32(*_u8(a,uint32(A-1)))
if ak!=58{goto f
}
Fn9950(m,b)
a=m.M
f:al=m.G0
g=al-16
m.G0=g
am= *_i32(a,uint32(l2)+20)
if am==0{goto j
}
k:F=1
*_i32(a,uint32(l2)+20)=F
l=Fn9992(m,y)
a=m.M
G=0
Fn9991(m,l,8857443,8,9393127,6,G)
a=m.M
ap= *_i32(a,uint32(b)+8)
aq= *_i32(a,uint32(b))
ar=Fn9871(m,ap,aq,g+12)
a=m.M
as= *_i32(a,uint32(g)+12)
Fn9996(m,l,ar,as,F,G)
a=m.M
Fn9994(m,c,l)
a=m.M
l:m.G0=g+16
H=8934155
av=m.G0
h=av-16
m.G0=h
aw= *_i32(a,uint32(l2)+20)
if aw==0{goto m
}
n:N=1
*_i32(a,uint32(l2)+20)=N
p=Fn9992(m,H)
a=m.M
O=0
Fn9991(m,p,8857443,8,9393127,6,O)
a=m.M
az= *_i32(a,uint32(b)+8)
aA= *_i32(a,uint32(b))
aB=Fn9871(m,az,aA,h+12)
a=m.M
aC= *_i32(a,uint32(h)+12)
Fn9996(m,p,aB,aC,N,O)
a=m.M
Fn9994(m,c,p)
a=m.M
o:m.G0=h+16
aF= *_i32(a,uint32(b)+12)
P=aF-1
*_i32(a,uint32(b)+12)=P
if P==0{goto p
}
q:R=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8922776
aG=Fn9952(m,9022244,13)
a=m.M
*_i32(a,uint32(f)+16)=R
*_i32(a,uint32(f)+12)=R
*_i32(a,uint32(f)+8)=aG
q=c+8
r:S= *_i32(a,uint32(q))
if S!=0{q=S+12
goto r
}
*_i32(a,uint32(q))=f
r=l0+12
s:T= *_i32(a,uint32(r))
if T!=0{r=T+16
goto s
}
*_i32(a,uint32(r))=c
t:m.G0=d+16
return
a:return
g:s=l0+12
u:U= *_i32(a,uint32(s))
if U!=0{s=U+16
goto u
}
*_i32(a,uint32(s))=u
goto t
h:ag=Fn9955(m,e)
a=m.M
b=ag
goto i
b:at=Fn9988(m,B,j)
a=m.M
au= *_i32(a,uint32(b))
Fn9991(m,c,y,4,at,au,1)
a=m.M
goto l
j:B= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b))
if j==0{goto b
}
k=B
C=j
v:an=int32(*_i8(a,uint32(k)))
if 31<an{goto w
}
ao= *_i32(a,uint32(l2)+16)
if ao==0{goto b
}
goto k
w:D=1
E=C-D
if E!=0{k=k+D
C=E
goto v
}
goto b
c:aD=Fn9988(m,I,n)
a=m.M
aE= *_i32(a,uint32(b))
Fn9991(m,c,H,8,aD,aE,1)
a=m.M
goto o
m:I= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(b))
if n==0{goto c
}
o=I
J=n
x:ax=int32(*_i8(a,uint32(o)))
if 31<ax{goto y
}
ay= *_i32(a,uint32(l2)+16)
if ay==0{goto c
}
goto n
y:K=1
L=J-K
if L!=0{o=o+K
J=L
goto x
}
goto c
p:Q= *_i32(a,uint32(b)+8)
if Q!=0{goto z
}
A:Fn38023(m,b)
a=m.M
goto q
z:Fn38023(m,Q)
a=m.M
goto A
}
func Fn10171(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,d,b,c,s int32
var e,t int32
_,_=l,q
f=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if f==0{goto b
}
h=0
*(*uint8)(unsafe.Add(a,_consts[66]))=uint8(h)
i= *(*int32)(unsafe.Add(a,_consts[67]))
if i!=0{goto c
}
d:d= *(*int32)(unsafe.Add(a,_consts[69]))
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
if b!=0{goto e
}
f: *_i32(a,uint32(l1))=c
t=0
*_u8(a,uint32(b+e))=uint8(t)
*_i32(a,uint32(l1)+8)=262
return
b:Fn13870(m,8,9033743,0)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l1)+8)=2
return
}
a:return
c:j=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if j==0{goto g
}
h:p= *(*int32)(unsafe.Add(a,_consts[67]))
q=Fn37923(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[67]))=0
goto d
g:k= *(*int32)(unsafe.Add(a,_consts[67]))
l=Fn37951(m,9763568,32,1,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn9927(m,3,1,9317785,8475272,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
e:base.MemoryCopy(m,e,d,b)
goto f
}
func Fn10296(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,f,h,p,q,g,c,r,s,t,u int32
var v,d,e,w,i int32
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
l=Fn11538(m,k,8805266,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l== -1{goto c
}
o= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(o-16))
if f==0{goto e
}
q= *_i32(a,uint32(b)+8)
g= -1
if f==0{d=g
goto a
}
c= *_i32(a,uint32(f)+20)
if c==0{d=g
goto a
}
switch q-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
default:d=g
}
a:e=d
d:if e== -1{goto j
}
if e!=0{goto k
}
i=2
l: *_i32(a,uint32(l1)+8)=i
c:m.G0=b+16
return
b:return
e:h=0
Fn13876(m,h,9146206,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto c
i:v= *_i32(a,uint32(c)+16)
d=v
goto a
h:u= *_i32(a,uint32(f)+8)
e=u
goto d
g:t= *_i32(a,uint32(c)+276)
e=int32(uint32(t)>>2)&1
goto d
f:r= *_i32(a,uint32(c)+276)
if r!=0{d=1
goto a
}
s= *_i32(a,uint32(c)+104)
e=base.B2i32(s!=0)
goto d
j:Fn11511(m,1,8393050,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
k:i=3
goto l
}
func Fn10364(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,p,q,g,r,s,t,u,h,i,v,d,j,k int32
var e,w,f,l,x,y,z,A,B,C,n int32
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(c+-32))=c+ -9
*_i32(a,uint32(b)+16)=c+ -16
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+28)=c+ -8
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,9137558,c+-48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+48)
u= *_i32(a,uint32(t))
h= *_i32(a,uint32(u-8))
if h==0{goto f
}
d= *_i32(a,uint32(b)+60)
if d==0{goto g
}
j=1
k=0
e=Fn15204(m,d,-1,k)
a=m.M
if e==k{f=j
goto c
}
if d==e{f=j
goto c
}
w=int32(*_u8(a,uint32(e)))
f=base.B2i32(w&255!=0)
c:l=f
h:if l!=0{goto i
}
z=int32(*_u8(a,uint32(b)+55))
A= *_i32(a,uint32(b)+60)
B=Fn16110(m,h,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b- -64
return
d:g=l0+16
goto e
a:return
f:i=0
Fn13876(m,i,8520852,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:l= -1
goto h
i: *_i32(a,uint32(b))=8938838
x= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+4)=x
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10489(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,s,h,e,t,i,j,u,f,k,v,l int32
var g,w,c,d,x,n,y int32
o=m.G0
b=o-16
m.G0=b
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=0
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
q=Fn11538(m,p,8784403,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(s-32))
if h!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+16
return
a:return
f:i=b+4
j= *_i32(a,uint32(b)+8)
u=m.G0
f=u-16
m.G0=f
if j&8==0{goto g
}
h:v= *_i32(a,uint32(e)+32)
l=v
i:g=Fn37517(m,l,f+12,j,e+8)
a=m.M
if i==0{goto c
}
if g==0{goto c
}
w= *_i32(a,uint32(f)+12)
*_i32(a,uint32(i))=w
c:m.G0=f+16
if g==0{goto j
}
c= *_i32(a,uint32(b)+4)
d=Fn11462(m,(c+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
y=0
*_u8(a,uint32(c+n))=uint8(y)
goto b
d:e= *_i32(a,uint32(h))
if e!=0{goto f
}
goto e
g:k= *_i32(a,uint32(e)+36)
if k!=0{l=k
goto i
}
goto h
j: *_i32(a,uint32(l1)+8)=2
goto b
k:base.MemoryCopy(m,n,g,c)
goto l
}
func Fn10560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,d,l,n,f,g,o,p,q,r,s,e,t int32
var u,v,w,x,y,c,h,z,A,B,C,D,E,F,G,H int32
var I int32
_=H
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
b=k-16
m.G0=b
d= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(d)+76)
n= *_i32(a,uint32(d)+72)
*_i32(a,uint32(b)+12)=l1
f=12
g=l0+700
o= *_i32(a,uint32(l0)+136)
p= *_i32(a,uint32(l0)+88)
q= *_i32(a,uint32(l0)+788)
r= *_i32(a,uint32(l0)+864)
s= *_i32(a,uint32(r)+180)
e=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,d,f,b+f,4,0,g,o,p,q,s,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l2==0{c=e
goto c
}
if e!=0{c=e
goto c
}
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+136)
w= *_i32(a,uint32(l0)+88)
x=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,u,4,0,12,1,v,w,l0+128)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
c:if l2!=0{goto e
}
if c!=0{goto b
}
C= *_i32(a,uint32(l0)+704)
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32,int32))(m,g,6)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+864)
G= *_i32(a,uint32(F)+180)
H=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:h= *_i32(a,uint32(l0)+88)
z= *_i32(a,uint32(h)+24)
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn10631(m*base.Module,l0 int32)int32{a:=m.M
var i,r,s,c,t,u,v,j,k,b,d,e,f,l,n,o int32
var w,g,p,q,h,x,y int32
i=0
if l0==i{goto d
}
r=Fn37997(m,l0)
a=m.M
s= *(*int32)(unsafe.Add(a,_consts[71]))
c=m.T0[s].(func(*base.Module,int32)int32)(m,r+6)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=42
*_u8(a,uint32(c)+2)=uint8(u)
v=12064
*_u16(a,uint32(c))=uint16(v)
j=c+3
k=int32(*_u8(a,uint32(l0)))
if k!=0{goto e
}
h=j
f:x=0
*_u8(a,uint32(h)+2)=uint8(x)
y=12074
*_u16(a,uint32(h))=uint16(y)
return c
d:return 0
b:return 0
e:b=k
d=j
e=l0+1
f=i
g:if uint32((b-48)&255)<10{goto a
}
if uint32((b&-33-65)&255)<26{goto a
}
l=b-32
if int32(1)<<(uint(l)%32)&536879105!=0{goto h
}
n=0
i:if n!=0{goto a
}
if b==95{goto a
}
if f==0{goto j
}
c:g=d
p=1
k:q=int32(*_u8(a,uint32(e)))
if q!=0{b=q
d=g
e=e+1
f=p
goto g
}
h=g
goto f
a: *_u8(a,uint32(d))=uint8(b)
g=d+1
p=f
goto k
h:n=base.B2i32(uint32(l)<=29)
goto i
j:o=0
Fn10898(m,o,2,8554348,o)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto c
goto c
}
func Fn10715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,s,d,t,b,i,j,u,k,v,l,w,g,x,y,z int32
var n,o,p,q,A,B,r int32
var h,C,D,E,F,G,e,c int64
f=0
s=m.G0
d=s-16
m.G0=d
t= *_i32(a,uint32(l3))
h= -2
if l2==f{e=h
goto a
}
b= *_i32(a,uint32(l3))
i=int32(*_u8(a,uint32(b)))
if uint32(i)<=250{goto f
}
switch i-251{case 0:goto g
case 1:goto h
case 2:goto i
default:}
if uint32(l2)<9{e=h
goto a
}
*_i32(a,uint32(l3))=b+9
G=int64(*_u32(a,uint32(b)+1))
e=G
a:c=e
b:if c!=0{goto j
}
n=f
o=f
p=f
k: *_i32(a,uint32(d)+8)=n
*_i32(a,uint32(d)+4)=o
*_i32(a,uint32(d))=p
q=Fn13852(m,0,8443290,d)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
*_i32(a,uint32(l0))=q
B= *_i32(a,uint32(q)+4)
if B&64!=0{goto l
}
r=262
m: *_i32(a,uint32(l0)+8)=r
d:m.G0=d+16
return
f: *_i32(a,uint32(l3))=b+1
C=int64(*_u8(a,uint32(b)))
c=C
goto b
i:if uint32(l2)<4{e=h
goto a
}
*_i32(a,uint32(l3))=b+4
E=int64(*_u16(a,uint32(b)+1))
F=int64(*_u8(a,uint32(b)+3))
c=E|F<<16
goto b
h:if uint32(l2)<3{e=h
goto a
}
*_i32(a,uint32(l3))=b+3
D=int64(*_u16(a,uint32(b)+1))
c=D
goto b
g: *_i32(a,uint32(l3))=b+1
c= -1
goto b
j:j=base.I32_wrap_i64(c)
if l2==0{goto e
}
u= *_i32(a,uint32(l3))
if uint32(j)<=uint32(l2+(t-u)){goto e
}
k=0
Fn10898(m,k,2,8513877,k)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
*_i32(a,uint32(l3))=0
goto d
e:if uint64(c)<=3{goto n
}
g= *_i32(a,uint32(l3))
x=int32(*_i16(a,uint32(g)))
y=int32(*_u8(a,uint32(g)+3))
z=int32(*_u8(a,uint32(g)+2))
*_i32(a,uint32(l3))=g+j
n=y
o=z
p=x
goto k
c:return
n:l=0
Fn10898(m,l,2,8922278,l)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
*_i32(a,uint32(l3))=0
goto d
l:r=6
goto m
}
func Fn10869(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,f,o,p,g,q,h,e,r,s,i,c,j,t int32
var u,b,v,d,w,x,y,z,A,B int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
f=m.G0
o= *_i32(a,uint32(l0)+788)
p= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+136)
h= *_i32(a,uint32(l1)+20)
e=h+5
if 32769<=uint32(e){goto e
}
i=f-(h+20)&-16
m.G0=i
c=i
f:j=1
t=int32(*_u8(a,uint32(l1)+14))
if t==j{goto g
}
b= *_i32(a,uint32(l1)+20)
if b==0{d=b
goto a
}
if b==0{d=b
goto a
}
v= *_i32(a,uint32(l1)+16)
base.MemoryCopy(m,c+4,v,b)
d=b
a:w= *_i32(a,uint32(g)+8)
x= *_i32(a,uint32(w)+52)
y=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,g,p,c,d,o,q)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if 32769<=uint32(e){goto h
}
c:m.G0=f
B=m.G0
m.G0=B+32
return y
d:base.Wasm_trap_unreachable()
for{}
e:r=Fn11462(m,e)
a=m.M
s=m.ExcPending
if s==0{c=r
goto f
}
b:return 0
g:u=2
*_u8(a,uint32(c)+4)=uint8(u)
d=j
goto a
h:Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto c
goto c
}
func Fn10900(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,j,k,d,l,b,n,o,p,q,r,e,s,t int32
var f,u,v,w,g,x int32
var y,z,A int64
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+8
j=Fn11538(m,i,8805266,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
y= *_i64(a,uint32(c)+8)
d=Fn13647(m,y)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=Fn11438(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=18
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
o=0
*_u8(a,uint32(b)+38)=uint8(o)
z= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+20)=z
A= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+28)=A
p=int32(*(*uint16)(unsafe.Add(a,_consts[74])))
*_u16(a,uint32(b)+36)=uint16(p)
q=Fn13409(m,b,d,1,16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto d
}
e=3
e: *_i32(a,uint32(l1)+8)=e
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto c
}
t= *_i32(a,uint32(b))
f=t-1
*_i32(a,uint32(b))=f
if f!=0{goto c
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c:v=int32(*_u8(a,uint32(d)+4))
if v&64!=0{goto b
}
w= *_i32(a,uint32(d))
g=w-1
*_i32(a,uint32(d))=g
if g!=0{goto b
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=c+16
return
a:return
d:e=2
goto e
}
func Fn10956(m*base.Module){a:=m.M
var k,l,n,o,p,q,g,r,s,c,d,t,u,e,v,w int32
var x,h,y,z,f,A,b,i,B,j,C int32
_,_,_,_=n,q,t,x
k=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if k&16!=0{goto d
}
e:b= *(*int32)(unsafe.Add(a,_consts[76]))
if b!=0{goto f
}
g:return
d:Fn10957(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[77]))=0
n=28086648
o= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=o^1048576
p= *(*int32)(unsafe.Add(a,_consts[79]))
if p==0{goto c
}
q=28086616
g= *(*int32)(unsafe.Add(a,_consts[80]))
if g<=0{goto h
}
r= *(*int32)(unsafe.Add(a,_consts[79]))
s= *(*int32)(unsafe.Add(a,_consts[81]))
c=r+s*(g-1)
i:if c==0{goto c
}
d=c
j:t=28086616
u= *(*int32)(unsafe.Add(a,_consts[80]))
*(*int32)(unsafe.Add(a,_consts[80]))=u-1
*(*int32)(unsafe.Add(a,_consts[77]))=0
e= *_i32(a,uint32(d))
if e!=0{goto k
}
l:x=28086616
h= *(*int32)(unsafe.Add(a,_consts[80]))
if h<=0{goto m
}
y= *(*int32)(unsafe.Add(a,_consts[79]))
z= *(*int32)(unsafe.Add(a,_consts[81]))
f=y+z*(h-1)
n:if f!=0{d=f
goto j
}
c:Fn13757(m,28086616)
a=m.M
A=m.ExcPending
if A==0{goto e
}
a:return
h:c=0
goto i
k: *_i32(a,uint32(d))=0
Fn10958(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto l
m:f=0
goto n
f:i= *_i32(a,uint32(b)+4)
if i&64!=0{goto b
}
B= *_i32(a,uint32(b))
j=B-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
if i&128!=0{goto o
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[76]))=0
goto g
o:Fn38023(m,b)
a=m.M
goto b
}
func Fn10986(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,d,e,f,p,q,r,s,c,t,u,v int32
var w,x,g int32
var h,i,j int64
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)=112
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+24
n=Fn11538(m,l,8792746,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto c
}
d:m.G0=b+48
return
a:return
c:h= *_i64(a,uint32(b)+32)
if h<0{goto e
}
j=h
f:d=base.I32_wrap_i64(j)
e= *_i32(a,uint32(b)+24)
f= *_i32(a,uint32(b)+44)
if f!=0{goto g
}
r=Fn10974(m,23672256,22,8496,d,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=r
h:t=Fn10975(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
g=3
j: *_i32(a,uint32(l1)+8)=g
goto d
e:i=0
*_i64(a,uint32(b)+32)=i
j=i
goto f
g:p=Fn10977(m,f,d,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=p
goto h
i:if c!=0{goto k
}
b:Fn10898(m,8786758,8,8670720,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=2
goto j
k:Fn10958(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn11095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,k,i,l,j,f,n,c,o,g,d,p,q,r,b,s int32
var t,u,v,w,e int32
if l2&64!=0{goto d
}
h= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(h))
i=Fn13327(m,k,base.I64_extend_i32_s(l1))
a=m.M
if i==0{goto e
}
l= *_i32(a,uint32(i))
j=l
f:if j!=0{goto g
}
f= *_i32(a,uint32(h))
n=m.G0
c=n-16
m.G0=c
o=int32(*_u8(a,uint32(f)+56))
if o==1{goto h
}
q=Fn11470(m,1,20)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
i:if b==0{goto c
}
s=1
*_u8(a,uint32(b)+12)=uint8(s)
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
t=Fn13297(m,f,base.I64_extend_i32_s(l1),c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{e=b
goto j
}
v=int32(*_u8(a,uint32(f)+56))
if v==1{goto k
}
Fn11415(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:e=0
j:m.G0=c+16
if e==0{goto l
}
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e)+4)=l2
return 0
d: *_i32(a,uint32(l0)+8)=11
return-1
e:j=0
goto f
g: *_i32(a,uint32(l0)+8)=4
return-1
h:g=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(20)))
d=Fn38022(m,g)
a=m.M
if d==0{goto b
}
p=int32(*_u8(a,uint32(d-4)))
if p&3==0{goto b
}
if g==0{goto b
}
base.MemoryFill(m,d,int32(0),g)
b:b=d
goto i
a:return 0
k:Fn38023(m,b)
a=m.M
goto c
l: *_i32(a,uint32(l0)+8)=2
return-1
}
func Fn11185(m*base.Module){a:=m.M
var n,c,b,o,p,q,g,h,e,f,i,r,s,j,k,l int32
var d int32
_=p
n=m.G0
c=n-16
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[82]))
if 1000<=uint32(b){goto a
}
if uint32(b)<=7{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[85]))
h=b-8
e= *(*int32)(unsafe.Add(a,_consts[86]))
if uint32(e)<=uint32(h){goto c
}
j=b
k=g
d:l=j
d=k+h*12
e: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*(*int32)(unsafe.Add(a,_consts[84]))=d
*(*int32)(unsafe.Add(a,_consts[82]))=l+1
f:m.G0=c+16
return
a: *_i32(a,uint32(c))=b
Fn10898(m,0,2,8739785,c)
a=m.M
o=m.ExcPending
if o==0{p=28009976
q= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=q+1
goto f
}
g:return
b:l=b
d=b*12+28009988
goto e
c:if e!=0{goto h
}
f=8
i:i=Fn11463(m,g,f*12)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
*(*int32)(unsafe.Add(a,_consts[86]))=f
*(*int32)(unsafe.Add(a,_consts[85]))=i
s= *(*int32)(unsafe.Add(a,_consts[82]))
j=s
k=i
goto d
h:f=e<<1
goto i
}
func Fn11205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ab,ac,ad,ae,b,H,af,ag,ah,ai,aj,ak,I,al,am,an int32
var i,y,J,z,K,o,L,A,N,p,O,P,B,Q,q,R int32
var d,c,e,j,ao,r,s,C,D,S,E,T,U,F,k,l int32
var n,f,g,h,t,u,V,W,G,X,Y,Z,v,w,ap,aq int32
var x int32
var aa int64
_=aq
if l2!=0{goto g
}
ad=Fn11447(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
b=ad
h:H=0
base.MemoryFill(m,b+8,H,int32(160))
*_u16(a,uint32(b)+80)=uint16(base.B2i32(l2!=H))
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
af= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(b)+152)=af
*_i32(a,uint32(b)+48)=b
*_i32(a,uint32(b)+24)=b
ag=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if ag==1{goto i
}
j:if l2==0{goto f
}
ah=Fn37997(m,l2)
a=m.M
ai= *(*int32)(unsafe.Add(a,_consts[89]))
aj=Fn13514(m,l2,ah,b,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if aj!=0{goto f
}
Fn38023(m,b)
a=m.M
return 0
g:ab=Fn11413(m,168)
a=m.M
ac=m.ExcPending
if ac==0{b=ab
goto h
}
c:return 0
i: *_i32(a,uint32(b)+100)=4
goto j
f:if l2!=0{goto k
}
I=27830724
l:al= *_i32(a,uint32(I))
am=Fn13502(m,b,al)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
*_i32(a,uint32(b)+104)=am
i=b+82
y=15
if(i^l3)&3!=0{goto m
}
if l3&3==0{goto n
}
J=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(i))=uint8(J)
if J==0{goto o
}
z=b+83
K=14
o=l3+1
if o&3==0{d=z
c=o
e=K
j=1
goto b
}
L=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(z))=uint8(L)
if L==0{f=z
g=o
h=K
goto a
}
A=b+84
N=13
p=l3+2
if p&3==0{d=A
c=p
e=N
j=1
goto b
}
O=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(A))=uint8(O)
if O==0{f=A
g=p
h=N
goto a
}
P=3
B=b+85
Q=12
q=l3+P
if q&P==0{d=B
c=q
e=Q
j=1
goto b
}
R=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(B))=uint8(R)
if R==0{f=B
g=q
h=Q
goto a
}
d=b+86
c=l3+4
e=11
j=1
b:if j==0{v=d
w=c
goto d
}
ao=int32(*_u8(a,uint32(c)))
if ao==0{k=d
l=c
n=e
goto e
}
if uint32(e)<4{k=d
l=c
n=e
goto e
}
r=d
s=c
C=e
p:D= *_i32(a,uint32(s))
S= -2139062144
if(16843008-D|D)&S!=S{f=r
g=s
h=C
goto a
}
*_i32(a,uint32(r))=D
E=4
T=r+E
U=s+E
F=C-E
if 3<uint32(F){r=T
s=U
C=F
goto p
}
k=T
l=U
n=F
e:if n==0{v=k
w=l
goto d
}
f=k
g=l
h=n
a:t=f
u=g
V=h
q:W=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(W)
if W==0{v=t
w=u
goto d
}
G=1
X=t+G
Y=u+G
Z=V-G
if Z!=0{t=X
u=Y
V=Z
goto q
}
v=X
w=Y
d:ap=0
*_u8(a,uint32(v))=uint8(ap)
aq=Fn37997(m,w)
a=m.M
x=0
*_i32(a,uint32(b)+156)=x
*_i32(a,uint32(b)+128)=x
*_i32(a,uint32(b)+116)=x
aa=0
*_i64(a,uint32(b)+108)=aa
*_i32(a,uint32(b)+72)=x
*_i64(a,uint32(b)+56)=aa
return b
k:I=27830728
goto l
m:k=i
l=l3
n=y
goto e
n:d=i
c=l3
e=y
j=1
goto b
o:f=i
g=l3
h=y
goto a
}
func Fn11521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e,k,l,n,o,p,q,b,r,s,t,u int32
var v,f,w,x,y,g,c int32
var z int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
d=j-16
m.G0=d
e=int32(*_u8(a,uint32(l0)+8))
if uint32(e)<=5{goto e
}
if e!=8{goto f
}
b= *_i32(a,uint32(l0))
r= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(r)+72)
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,b,d,6)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{c=0
goto b
}
v= *_i32(a,uint32(b))
f=v-1
*_i32(a,uint32(b))=f
if f==0{goto g
}
x= *_i32(a,uint32(b)+4)
if x&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:z= *_i64(a,uint32(d)+4)
*_i64(a,uint32(l0)+4)=z
g= *_i32(a,uint32(d))
*_i32(a,uint32(l0))=g
c=g
b:m.G0=d+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:if e==1{goto h
}
i:Fn13646(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
j:p= *(*int32)(unsafe.Add(a,_consts[32]))
if p!=0{goto k
}
q= *_i32(a,uint32(l0))
c=q
goto b
h:k=Fn11522(m,8850815,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto l
}
n=int32(*_u8(a,uint32(l0)+8))
if n==6{goto j
}
goto i
a:return 0
l:c=0
goto b
k:c=0
goto b
f:c=0
goto b
g:Fn13596(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn11539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var S,b,T,U,V,W,X,h,c,Y,d,Z,v,aa,i,j int32
var w,x,y,e,z,f,A,ab,ac,ad,k,l,n,B,C,ae int32
var af,ag,D,ah,o,E,F,G,H,ai,p,I,aj,q,r,s int32
var J,K,ak,al,am,L,an,t,N,O,P,Q,ao,u,R,ap int32
var g,aq,ar int32
S=m.G0
b=S-32
m.G0=b
if l1==0{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[90]))
U= *_i32(a,uint32(T)+12)
V= *_i32(a,uint32(U)+12)
if V==0{goto c
}
W=int32(*_u8(a,uint32(l1)+8))
if W==8{goto i
}
c: *_i32(a,uint32(b)+28)=l3
g=l2
a:aq=Fn11535(m,l0,g,b+28,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
m.G0=b+32
return aq
i: *_i32(a,uint32(b)+28)=l3+4
X= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+28)=l3+8
*_i32(a,uint32(X))=l1
h=l2+1
c= *_i32(a,uint32(l3)+4)
if c==0{g=h
goto a
}
Y= *_i32(a,uint32(l1))
d= *_i32(a,uint32(Y)+16)
if d==c{g=h
goto a
}
Z=int32(*_u8(a,uint32(c)+16))
if Z&1!=0{goto j
}
y=d
k:e= *_i32(a,uint32(y)+8)
z=base.B2i32(e==c)
if e==c{f=z
goto b
}
if e!=0{y=e
goto k
}
f=z
b:A=f
l:if A!=0{g=h
goto a
}
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(ab)+16)
ad= *_i32(a,uint32(ac)+4)
k=0
l= *(*int32)(unsafe.Add(a,_consts[90]))
if l==k{p=k
goto e
}
n= *_i32(a,uint32(l)+12)
B=int32(*_u8(a,uint32(n)))
if B==1{H=n
goto f
}
C= *_i32(a,uint32(l))
ae=int32(*_u8(a,uint32(C)+24))
if ae&252==204{goto m
}
o=n
E=B
n:switch E-1{case 0:H=o
goto f
case 1:goto o
default:p=k
}
e:I=p
p:aj= *_i32(a,uint32(c)+4)
q=0
r= *(*int32)(unsafe.Add(a,_consts[90]))
if r==q{u=q
goto g
}
s= *_i32(a,uint32(r)+12)
J=int32(*_u8(a,uint32(s)))
if J==1{Q=s
goto h
}
K= *_i32(a,uint32(r))
ak=int32(*_u8(a,uint32(K)+24))
if ak&252==204{goto q
}
t=s
N=J
r:switch N-1{case 0:Q=t
goto h
case 1:goto s
default:u=q
}
g:R=u
t: *_i32(a,uint32(b)+12)=R
*_i32(a,uint32(b)+8)=aj
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=ad
Fn13872(m,16,9553073,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
j:v= *_i32(a,uint32(d)+312)
if v==0{goto u
}
aa= *_i32(a,uint32(d)+328)
i=aa
j=v-1
v:w= *_i32(a,uint32(i))
x=base.B2i32(w==c)
if w==c{f=x
goto b
}
if j!=0{i=i+4
j=j-1
goto v
}
f=x
goto b
u:A=0
goto l
f:ai= *_i32(a,uint32(H)+8)
p=ai+20
goto e
o:F= *_i32(a,uint32(o)+8)
if F!=0{goto w
}
G=8749315
x:I=G
goto p
m:af= *(*int32)(unsafe.Add(a,_consts[91]))
ag= *_i32(a,uint32(C)+16)
D= *_i32(a,uint32(af+ag<<2))
ah=int32(*_u8(a,uint32(D)))
o=D
E=ah
goto n
w:G=F+20
goto x
h:ao= *_i32(a,uint32(Q)+8)
u=ao+20
goto g
s:O= *_i32(a,uint32(t)+8)
if O!=0{goto y
}
P=8749315
z:R=P
goto t
q:al= *(*int32)(unsafe.Add(a,_consts[91]))
am= *_i32(a,uint32(K)+16)
L= *_i32(a,uint32(al+am<<2))
an=int32(*_u8(a,uint32(L)))
t=L
N=an
goto r
y:P=O+20
goto z
d:return 0
}
func Fn11590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,g,f,h,i,j,d,e,k,l,n int32
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l2)+20)
if l0==g{goto c
}
d= *_i32(a,uint32(l2)+8)
e= *_i32(a,uint32(l1)+4)
switch l0{case 0:goto d
case 1:goto e
default:}
*_i32(a,uint32(b)+24)=2
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=e
Fn13870(m,l3,8536396,c+-48)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:m.G0=b- -64
return
c:if l0==0{goto a
}
f= *_i32(a,uint32(l2))
if f&768==0{goto f
}
g:h= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=h
Fn13870(m,l3,8989767,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
f:if l0==1{goto a
}
if f&3072==0{goto a
}
goto g
b:return
e: *_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=e
Fn13870(m,l3,8487661,c+-16)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
d: *_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=e
Fn13870(m,l3,8537008,c+-32)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn11741(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,i,j,f,g,h,r,k,c,s,t,d int32
var u,v,l,w,x,y,e,z,A int32
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
p=Fn11538(m,o,8696621,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p== -1{goto a
}
i= *_i32(a,uint32(b)+12)
if i==0{goto d
}
x= *_i32(a,uint32(i))
y= *_i32(a,uint32(x)+16)
e= *_i32(a,uint32(y)+4)
*_i32(a,uint32(l1))=e
z=int32(*_u8(a,uint32(e)+4))
if z&64!=0{goto e
}
A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
*_i32(a,uint32(l1)+8)=262
a:m.G0=b+16
return
b:return
d:j= *(*int32)(unsafe.Add(a,_consts[90]))
if j!=0{goto f
}
g:c=0
c:if c!=0{goto h
}
l=0
Fn13876(m,l,8548889,l)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
f:f=j
i:g= *_i32(a,uint32(f)+12)
if g!=0{goto j
}
k:k= *_i32(a,uint32(f)+32)
if k!=0{f=k
goto i
}
goto g
j:h= *_i32(a,uint32(g)+12)
r=int32(*_u8(a,uint32(g)))
if r!=1{c=h
goto c
}
if h!=0{c=h
goto c
}
goto k
h:Fn13870(m,8192,9041897,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[32]))
if t!=0{goto a
}
d= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1))=d
u=int32(*_u8(a,uint32(d)+4))
if u&64==0{v= *_i32(a,uint32(d))
*_i32(a,uint32(d))=v+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
e: *_i32(a,uint32(l1)+8)=6
goto a
}
func Fn11790(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,n,o,h,i,j,b,k,p,q,r,c,s,e,t,u int32
var f,v,w,d,x,y,l,z,A int32
g= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+27))
if n&8!=0{goto d
}
h=0
e:if g!=0{goto f
}
i=0
g:j= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+16)
k=b+48
p= *_i32(a,uint32(b)+204)
q= *_i32(a,uint32(b)+208)
r=int32(*_u8(a,uint32(b)+54))
if r&4==0{goto h
}
c=Fn11446(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.MemoryCopy(m,c,k,int32(156))
e= *_i32(a,uint32(c)+8)
t=int32(*_u8(a,uint32(e)+4))
if t&64!=0{f=c
goto b
}
u= *_i32(a,uint32(e))
*_i32(a,uint32(e))=u+1
f=c
b:Fn12023(m,f,p,q,l1,g,i,h,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn12748(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d= *_i32(a,uint32(j)+8)
x=int32(*_u8(a,uint32(d)+4))
if x&64!=0{goto c
}
y= *_i32(a,uint32(d))
l=y-1
*_i32(a,uint32(d))=l
if l!=0{goto c
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:Fn11415(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
return
d:o= *_i32(a,uint32(l0)+44)
h=o
goto e
f:i=l0+48
goto g
h:f=k
goto b
a:return
}
func Fn12112(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,l,n,o,p,c,q,r,b,s,d,e,t int32
var u,v,w,x,f,g,y int32
h=m.G0
i=m.G4
if h-i<65536{goto f
}
j=m.G0
m.G0=j-32
k=0
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(k)
*_i32(a,uint32(l0))=l1
l=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if l!=1{goto g
}
Fn12022(m)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
c:y=m.G0
m.G0=y+32
return g
d:g=f
goto c
a:w= *(*int32)(unsafe.Add(a,_consts[90]))
x= *_i32(a,uint32(w))
f=x|1
goto d
e:if d==147{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[90]))
v= *_i32(a,uint32(b)+12)
*_i32(a,uint32(u+v)+8)=0
goto a
h:if int32(1)<<(uint(e)%32)&262147!=0{goto a
}
goto e
g:n= *(*int32)(unsafe.Add(a,_consts[94]))
if n!=0{goto i
}
c= *(*int32)(unsafe.Add(a,_consts[95]))
if c==0{f=l1
goto d
}
m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[32]))
if r==0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[96]))
if b==0{goto a
}
s=int32(*_u8(a,uint32(b)+27))
if s&6==0{goto a
}
d=int32(*_u8(a,uint32(b)+24))
e=d-54
if uint32(e)<=18{goto h
}
goto e
i:Fn11491(m)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0))
g=p
goto c
}
b:return 0
}
func Fn12403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,p,q,b,r,e,j,s,t,f,u,c,v,g,w int32
var x,h,k,y,z,i,A,l,B,n,C,D,E int32
o= *_i32(a,uint32(l1)+4)
d=l0+o
p=int32(*_u8(a,uint32(d)+8))
if p==12{goto e
}
b=d
f: *_i32(a,uint32(l0))=l1
r=int32(*_u8(a,uint32(b)+8))
if r!=10{f=b
goto a
}
e= *_i32(a,uint32(b))
j=e+8
s= *_i32(a,uint32(e)+24)
if s==0{f=j
goto a
}
Fn13169(m,e,0,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=j
g:v=int32(*_u8(a,uint32(l1)+27))
if v==0{goto c
}
g= *_i32(a,uint32(c))
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(l1)+12)
h=l0+x
k= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+8)=k
*_i32(a,uint32(h)+4)=w
*_i32(a,uint32(h))=g
if k&65280==0{goto c
}
y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
c:z= *_i32(a,uint32(l1)+4)
i=l0+z
A=int32(*_u8(a,uint32(i)+9))
if A==0{goto d
}
l= *_i32(a,uint32(i))
B= *_i32(a,uint32(l))
n=B-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
C= *_i32(a,uint32(i))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d:E= *_i32(a,uint32(l0))
return E+28
e:q= *_i32(a,uint32(d))
b=q
goto f
a:Fn13702(m,f)
a=m.M
u=m.ExcPending
if u==0{c=f
goto g
}
b:return 0
}
func Fn12409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,d,p,q,b,r,e,j,s,t,f,u,c,v,g,w int32
var x,h,k,y,z,i,A,l,B,n,C,D,E int32
o= *_i32(a,uint32(l1)+4)
d=l0+o
p=int32(*_u8(a,uint32(d)+8))
if p==12{goto e
}
b=d
f: *_i32(a,uint32(l0))=l1
r=int32(*_u8(a,uint32(b)+8))
if r!=10{f=b
goto a
}
e= *_i32(a,uint32(b))
j=e+8
s= *_i32(a,uint32(e)+24)
if s==0{f=j
goto a
}
Fn13169(m,e,0,l1,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=j
g:v=int32(*_u8(a,uint32(l1)+27))
if v==0{goto c
}
g= *_i32(a,uint32(c))
w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(l1)+12)
h=l0+x
k= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+8)=k
*_i32(a,uint32(h)+4)=w
*_i32(a,uint32(h))=g
if k&65280==0{goto c
}
y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
c:z= *_i32(a,uint32(l1)+4)
i=l0+z
A=int32(*_u8(a,uint32(i)+9))
if A==0{goto d
}
l= *_i32(a,uint32(i))
B= *_i32(a,uint32(l))
n=B-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
C= *_i32(a,uint32(i))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d:E= *_i32(a,uint32(l0))
return E+28
e:q= *_i32(a,uint32(d))
b=q
goto f
a:Fn13704(m,f)
a=m.M
u=m.ExcPending
if u==0{c=f
goto g
}
b:return 0
}
func Fn12986(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,k,y,l,n,o,z,b,p,A,B,q,C,r,D int32
var s,t,d,E,u,i,e,F,f,G,v,H,I,w,J,x int32
var K,L,j int32
var g,N,O int64
c= *_i32(a,uint32(l1)+4)
h=int32(*_u8(a,uint32(c)+8))
if h==4{o=c
goto b
}
if h==10{goto f
}
l=c
n=h
g:if n&255==4{o=l
goto b
}
return l1+28
b:z= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(z))
g= *_i64(a,uint32(o))
p=0
A=int32(*_u8(a,uint32(b)+8))
if A&4!=0{goto h
}
r= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+12)
s= *_i32(a,uint32(r+(D|base.I32_wrap_i64(g))<<2))
if s== -1{i=p
goto a
}
t=s
i:d=t+r
O= *_i64(a,uint32(d)+16)
if O!=g{goto c
}
E= *_i32(a,uint32(d)+24)
if E!=0{goto c
}
e=d
d:F= *(*int32)(unsafe.Add(a,_consts[97]))
f=F-1
if e!=0{goto j
}
*(*int32)(unsafe.Add(a,_consts[97]))=f
I= *_i32(a,uint32(l1)+16)
if f==0{goto k
}
l:w=l1+I
J=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if J!=1{j=w
goto e
}
x=w
m:K=Fn12112(m,l0,x)
a=m.M
L=m.ExcPending
if L!=0{goto n
}
j=K
e:return j
f:k= *_i32(a,uint32(c))
y=int32(*_u8(a,uint32(k)+16))
l=k+8
n=y
goto g
a:e=i
goto d
h:N=int64(*_u32(a,uint32(b)+20))
if uint64(g)<uint64(N){goto o
}
p:e=0
goto d
o:B= *_i32(a,uint32(b)+16)
q=B+base.I32_wrap_i64(g)<<4
C=int32(*_u8(a,uint32(q)+8))
if C!=0{i=q
goto a
}
goto p
q:i=p
goto a
c:u= *_i32(a,uint32(d)+12)
if u!= -1{t=u
goto i
}
goto q
j: *(*int32)(unsafe.Add(a,_consts[97]))=f
G= *_i32(a,uint32(e))
if f==0{goto r
}
s:v=l1+G
H=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if H==1{x=v
goto m
}
j=v
goto e
r: *(*int32)(unsafe.Add(a,_consts[97]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
k: *(*int32)(unsafe.Add(a,_consts[97]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return 0
}
func Fn13029(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,c,n,o,d,p,q,e,r,f,s,t,u int32
var v,w,x,g,h,y,z,A,i int32
_=w
j= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(j)+72)
if b&1!=0{goto b
}
c=b
c:if c==0{goto d
}
n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(l1)+16)
d=n+o
p=int32(*_u8(a,uint32(d)+8))
if p==1{goto e
}
q= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
e=l0+q
Fn13803(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(d))
s= *_i32(a,uint32(f))
*_i32(a,uint32(f))=s+1
t= *_i32(a,uint32(d))
*_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=t
u= *(*int32)(unsafe.Add(a,_consts[32]))
if u!=0{goto f
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[97]))
g=x-1
*(*int32)(unsafe.Add(a,_consts[97]))=g
h= *_i32(a,uint32(l1)+8)
if g==0{goto g
}
h:y=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if y==1{goto i
}
i=h
j:return i
b:k= *(*int32)(unsafe.Add(a,_consts[34]))
l= *_i32(a,uint32(k+b))
c=l
goto c
d:return l1+28
e:return l1+28
a:return 0
f:v= *_i32(a,uint32(l0))
return v
g: *(*int32)(unsafe.Add(a,_consts[97]))=65536
m.Gophper.Yield(m)
a=m.M
goto h
i:z=Fn12112(m,l0,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=z
goto j
}
func Fn13199(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,c,h,i,f,j,k,l,r,g,n,s,d int32
var t,e,u,v int32
var w int64
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l0)+28)
if p!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c)+72)
if h!=3{goto e
}
i=int32(*_u8(a,uint32(c)+48))
if i&1!=0{e=8715522
goto a
}
if i&2!=0{e=8647150
goto a
}
f=c+200
j= *_i32(a,uint32(c)+208)
if j&65280==0{d=f
goto b
}
if j&255==10{goto f
}
g=f
g:n= *_i32(a,uint32(g))
s= *_i32(a,uint32(n))
*_i32(a,uint32(n))=s+1
d=g
b:w= *_i64(a,uint32(d))
t= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=t
*_i64(a,uint32(l1))=w
c:m.G0=b+16
return
d:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto c
}
h:return
a: *_i32(a,uint32(b))=e
u= *(*int32)(unsafe.Add(a,_consts[98]))
Fn13876(m,u,8626433,b)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
goto c
i:e=9053982
goto a
e:if h!=0{goto i
}
e=9034141
goto a
f:k= *_i32(a,uint32(f))
l=k+8
r=int32(*_u8(a,uint32(k)+17))
if r==0{d=l
goto b
}
g=l
goto g
}
func Fn13260(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,c,f,o,g,h,p,q,r,s,i,j,k,l,t int32
var u,v,w,d,x,e int32
n=m.G0
b=n-16
m.G0=b
c= *_i32(a,uint32(l0)+28)
f=c<<1
if 33554432<=uint32(c){goto d
}
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+16)
p=int32(*_u8(a,uint32(l0)+4))
if p&128!=0{goto e
}
s= *_i32(a,uint32(l0)+20)
i=g<<2
j=s<<4-i
k=c<<5|8
l=i+h
if l1!=0{goto f
}
v=Fn11464(m,l,k,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=v
b:if d==0{e= -1
goto c
}
*_i32(a,uint32(l0)+28)=f
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=d-x<<2
e=0
c:m.G0=b+16
return e
d: *_i64(a,uint32(b)+4)=137438953504
*_i32(a,uint32(b))=f
Fn11410(m,l1,9514060,b)
a=m.M
o=m.ExcPending
if o==0{e= -1
goto c
}
a:return 0
e:q=Fn11469(m,h+g<<2,c<<5|8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
goto b
f:t=Fn11478(m,l,k,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto b
}
func Fn13489(m*base.Module,l0 int32){a:=m.M
var b,o,p,q,r,s,c,d,t,e,i,j,f,u,k,v int32
var w,x,y,z,g,l,n,h int32
var A,B int64
_=u
b=Fn11435(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
A= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=A
B= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=B
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+4)
r=Fn11472(m,p,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=r
c= *(*int32)(unsafe.Add(a,_consts[99]))
d= *(*int32)(unsafe.Add(a,_consts[100]))
if c<d{goto b
}
e=d- -64
i=c+1
if i<e{goto c
}
j=i
d:f=e+(d^-1+j)&-64
*(*int32)(unsafe.Add(a,_consts[100]))=f
u=28094068
k= *(*int32)(unsafe.Add(a,_consts[101]))
v=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if v==1{goto e
}
y=Fn11467(m,k,4,f,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=y
f: *(*int32)(unsafe.Add(a,_consts[101]))=g
l= *(*int32)(unsafe.Add(a,_consts[99]))
n=l
h=g+l<<2
g: *(*int32)(unsafe.Add(a,_consts[103]))=h+4
*(*int32)(unsafe.Add(a,_consts[99]))=n+1
*_i32(a,uint32(h))=b
return
a:return
b:t= *(*int32)(unsafe.Add(a,_consts[103]))
n=c
h=t
goto g
c:j=e
goto d
e:w=Fn11468(m,k,4,f,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=w
goto f
}
func Fn13490(m*base.Module,l0 int32){a:=m.M
var b,j,e,k,f,l,n,o,p,q,r,c,s,g,t,u int32
var v,w,d,x,h,y,z,A,B int32
var i int64
b= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(b)+40))
if j&4!=0{goto d
}
Fn13803(m,b+24)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
s= *_i32(a,uint32(c))
g=s-1
*_i32(a,uint32(c))=g
if g==0{goto e
}
u= *_i32(a,uint32(c)+4)
if u&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:Fn11603(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d= *_i32(a,uint32(b)+16)
if d==0{goto b
}
x= *_i32(a,uint32(d))
h=x-1
*_i32(a,uint32(d))=h
if h==0{goto f
}
z= *_i32(a,uint32(d)+4)
if z&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
i=0
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
g:Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
d:e= *_i32(a,uint32(b))
k= *_i32(a,uint32(e))
f=k-1
*_i32(a,uint32(e))=f
if f==0{goto h
}
o= *_i32(a,uint32(e)+4)
if o&-1008!=0{goto g
}
Fn13207(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
h:Fn13596(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11415(m,b)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
e:Fn13596(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto c
f:Fn13596(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn13951(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,d,p,e,q,f,c,r,g,h,s int32
var i int32
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+28)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
l=Fn11538(m,k,8635180,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!= -1{goto c
}
d:m.G0=b+32
return
a:return
c:o= *_i32(a,uint32(b)+28)
d= *_i32(a,uint32(b)+24)
p=m.G0
e=p-16
m.G0=e
if 255<uint32(d){c=5
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[104]))
if q==0{c=2
goto b
}
f=d+1
if f!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[105]))=d
*_i32(a,uint32(e))=28116896
c=0
b:m.G0=e+16
if c!=0{goto g
}
i=3
h: *_i32(a,uint32(l1)+8)=i
goto d
e:base.MemoryCopy(m,int32(28116896),o,f)
goto f
g:if uint32(c)<=5{goto i
}
g=8984268
j: *_i32(a,uint32(b))=g
h=2
Fn10898(m,0,h,8623424,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=h
goto h
i:r= *_i32(a,uint32(c<<2)+uint32(_consts[106]))
g=r
goto j
}
func Fn14179(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var A,b,B,e,c,k,f,g,C,l,d,n,o,h,p,q int32
var D,r,s,t,i,u,v,E,w,F,j,x,y,G,z,H int32
var I,J,K,L int32
var N,O int64
A=m.G0
b=A-32
m.G0=b
B= *_i32(a,uint32(l1)+8)
if B==1{goto h
}
O=int64(*_i32(a,uint32(l1)))
if uint64(O*28)<=uint64(l2){goto i
}
z=Fn31603(m,l1,base.I32_wrap_i64(l2),l0,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if z==0{goto b
}
if z!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+32
return
d:if uint64(l2)<=uint64(base.I64_extend_i32_s(t)){goto b
}
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+20)=1
*_i32(a,uint32(b)+12)=1
*_i64(a,uint32(b)+4)=12884901889
*_i32(a,uint32(b)+16)=b+20
Fn14156(m,l0,l0,b+4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
c:Fn14151(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn14149(m,9722699)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e=0
c= *_i32(a,uint32(l1))
if c==e{goto k
}
k= *_i32(a,uint32(l1)+12)
if c<=0{d=e
goto e
}
f=k
g=e
l:C= *_i32(a,uint32(f))
if C!=0{d=g
goto e
}
l=g+1
if c!=l{f=f+4
g=l
goto l
}
d=c
e:n=d*28
o= *_i32(a,uint32(k+d<<2))
if o&1==0{goto m
}
s=n
n:t=s
o:N=int64(*_i32(a,uint32(l1)))
if uint64(N*28)<=uint64(l2){goto p
}
w=Fn31603(m,l1,base.I32_wrap_i64(l2),l0,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if w==0{goto d
}
if w== -2{goto j
}
goto c
k:t=0
goto o
m:h=o
p=n
q:q=h&15
D= *_i32(a,uint32(q<<2)+uint32(_consts[107]))
r=D+p
if q==0{h=int32(uint32(h)>>4)
p=r
goto q
}
s=r
goto n
p:i=0
*_i32(a,uint32(l0))=i
*_i32(a,uint32(l0)+8)=i
u= *_i32(a,uint32(l0)+4)
if u<=i{goto f
}
v=u<<2
if v==0{goto f
}
E= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,E,int32(0),v)
f:goto d
a:return
i:j=0
*_i32(a,uint32(l0))=j
*_i32(a,uint32(l0)+8)=j
x= *_i32(a,uint32(l0)+4)
if x<=j{goto g
}
y=x<<2
if y==0{goto g
}
G= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,G,int32(0),y)
g:goto b
goto b
}
func Fn14293(m*base.Module,l0 int32,l1 int32){a:=m.M
var aF,aG,c,s,t,aH,u,v,w,x,y,aI,aJ,d,z,A int32
var aK,B,C,D,E,F,aL,aM,e,aN,aO,G,aP,aQ,f,aR int32
var aS,H,aT,aU,g,I,J,aV,K,L,N,O,P,aW,aX,h int32
var Q,R,aY,S,T,U,V,W,aZ,a0,i,X,Y,a1,Z,aa int32
var ab,ac,ad,a2,a3,j,a4,a5,ae,af,a6,a7,k,a8,a9,ag int32
var ba,l,bb,bc,bd,n,ah,be,b,bf,bg,o,ai,aj,bh,ak int32
var al,am,an,ao,bi,bj,p,ap,aq,bk,ar,as,at,au,av,bl int32
var bm,q,bn,bo,aw,bp,bq,r,ax,ay,br,az,aA,aB,aC,aD int32
var aE,bs int32
aF=int32(*_u8(a,uint32(l0)+8))
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
if uint32(aG-c)<4{goto a
}
s= *_i32(a,uint32(c))
t=c+4
*_i32(a,uint32(l0))=t
aH= *_i32(a,uint32(l0)+4)
if uint32(s)<uint32(aH-t){v=s
w=0
goto i
}
a:u=1
*_u8(a,uint32(l0)+8)=uint8(u)
v=0
w=u
i:if w==0{goto j
}
y=9844351
k: *_i32(a,uint32(l1))=y
aI=int32(*_u8(a,uint32(l0)+8))
if aI!=0{goto b
}
aJ= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
if uint32(aJ-d)<4{goto b
}
z= *_i32(a,uint32(d))
A=d+4
*_i32(a,uint32(l0))=A
aK= *_i32(a,uint32(l0)+4)
if uint32(z)<uint32(aK-A){C=z
D=0
goto l
}
b:B=1
*_u8(a,uint32(l0)+8)=uint8(B)
C=0
D=B
l:if D==0{goto m
}
F=9844351
n: *_i32(a,uint32(l1)+4)=F
aL=int32(*_u8(a,uint32(l0)+8))
if aL==0{goto o
}
p:aN=1
*_u8(a,uint32(l0)+8)=uint8(aN)
G=0
q: *_i32(a,uint32(l1)+20)=G
aP=int32(*_u8(a,uint32(l0)+8))
if aP==0{goto r
}
s:aR=1
*_u8(a,uint32(l0)+8)=uint8(aR)
H=0
t: *_i32(a,uint32(l1)+24)=H
aT=int32(*_u8(a,uint32(l0)+8))
if aT!=0{goto c
}
aU= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
if uint32(aU-g)<4{goto c
}
I= *_i32(a,uint32(g))
J=g+4
*_i32(a,uint32(l0))=J
aV= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(aV-J){L=I
N=0
goto u
}
c:K=1
*_u8(a,uint32(l0)+8)=uint8(K)
L=0
N=K
u:if N==0{goto v
}
P=9844351
w: *_i32(a,uint32(l1)+8)=P
aW=int32(*_u8(a,uint32(l0)+8))
if aW!=0{goto d
}
aX= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
if uint32(aX-h)<4{goto d
}
Q= *_i32(a,uint32(h))
R=h+4
*_i32(a,uint32(l0))=R
aY= *_i32(a,uint32(l0)+4)
if uint32(Q)<uint32(aY-R){T=Q
U=0
goto x
}
d:S=1
*_u8(a,uint32(l0)+8)=uint8(S)
T=0
U=S
x:if U==0{goto y
}
W=9844351
z: *_i32(a,uint32(l1)+12)=W
aZ=int32(*_u8(a,uint32(l0)+8))
if aZ!=0{goto e
}
a0= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0))
if uint32(a0-i)<4{goto e
}
X= *_i32(a,uint32(i))
Y=i+4
*_i32(a,uint32(l0))=Y
a1= *_i32(a,uint32(l0)+4)
if uint32(X)<uint32(a1-Y){aa=X
ab=0
goto A
}
e:Z=1
*_u8(a,uint32(l0)+8)=uint8(Z)
aa=0
ab=Z
A:if ab==0{goto B
}
ad=9844351
C: *_i32(a,uint32(l1)+16)=ad
a2=int32(*_u8(a,uint32(l0)+8))
if a2==0{goto D
}
E:a4=1
*_u8(a,uint32(l0)+8)=uint8(a4)
ae=0
F: *_i32(a,uint32(l1)+28)=ae
af=0
a6=int32(*_u8(a,uint32(l0)+8))
if a6==af{goto G
}
H:a8=1
*_u8(a,uint32(l0)+8)=uint8(a8)
ag=0
I:ba=int32(*_u8(a,uint32(l0)+8))
if ba!=0{goto J
}
l=ag
K: *_i32(a,uint32(l1)+32)=l
bb=Fn11492(m,l+1,16)
a=m.M
bc=m.ExcPending
if bc!=0{goto L
}
*_i32(a,uint32(l1)+36)=bb
bd= *_i32(a,uint32(l1)+32)
if bd!=0{goto M
}
N:return
j:x= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=x+v+1
y=x
goto k
m:E= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=E+C+1
F=E
goto n
O:aO= *_i32(a,uint32(e))
*_i32(a,uint32(l0))=e+4
G=aO
goto q
o:aM= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
if 3<uint32(aM-e){goto O
}
goto p
P:aS= *_i32(a,uint32(f))
*_i32(a,uint32(l0))=f+4
H=aS
goto t
r:aQ= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
if 3<uint32(aQ-f){goto P
}
goto s
v:O= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=O+L+1
P=O
goto w
y:V= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=V+T+1
W=V
goto z
B:ac= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ac+aa+1
ad=ac
goto C
Q:a5= *_i32(a,uint32(j))
*_i32(a,uint32(l0))=j+4
ae=a5
goto F
D:a3= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0))
if 3<uint32(a3-j){goto Q
}
goto E
R:a9= *_i32(a,uint32(k))
*_i32(a,uint32(l0))=k+4
ag=a9
goto I
G:a7= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0))
if 3<uint32(a7-k){goto R
}
goto H
J:l=af
goto K
L:return
M:n=8
ah=0
S:be= *_i32(a,uint32(l1)+36)
b=be+n
bf=int32(*_u8(a,uint32(l0)+8))
if bf!=0{goto f
}
bg= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0))
if uint32(bg-o)<4{goto f
}
ai= *_i32(a,uint32(o))
aj=o+4
*_i32(a,uint32(l0))=aj
bh= *_i32(a,uint32(l0)+4)
if uint32(ai)<uint32(bh-aj){al=ai
am=0
goto T
}
f:ak=1
*_u8(a,uint32(l0)+8)=uint8(ak)
al=0
am=ak
T:if am==0{goto U
}
ao=9844351
V: *_i32(a,uint32(b-8))=ao
bi=int32(*_u8(a,uint32(l0)+8))
if bi!=0{goto g
}
bj= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0))
if uint32(bj-p)<4{goto g
}
ap= *_i32(a,uint32(p))
aq=p+4
*_i32(a,uint32(l0))=aq
bk= *_i32(a,uint32(l0)+4)
if uint32(ap)<uint32(bk-aq){as=ap
at=0
goto W
}
g:ar=1
*_u8(a,uint32(l0)+8)=uint8(ar)
as=0
at=ar
W:if at==0{goto X
}
av=9844351
Y: *_i32(a,uint32(b-4))=av
bl=int32(*_u8(a,uint32(l0)+8))
if bl==0{goto Z
}
aa:bn=1
*_u8(a,uint32(l0)+8)=uint8(bn)
aw=0
ab: *_i32(a,uint32(b+4))=aw
bp=int32(*_u8(a,uint32(l0)+8))
if bp!=0{goto h
}
bq= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0))
if uint32(bq-r)<4{goto h
}
ax= *_i32(a,uint32(r))
ay=r+4
*_i32(a,uint32(l0))=ay
br= *_i32(a,uint32(l0)+4)
if uint32(ax)<uint32(br-ay){aA=ax
aB=0
goto ac
}
h:az=1
*_u8(a,uint32(l0)+8)=uint8(az)
aA=0
aB=az
ac:if aB==0{goto ad
}
aD=9844351
ae: *_i32(a,uint32(b))=aD
aE=ah+1
bs= *_i32(a,uint32(l1)+32)
if uint32(aE)<uint32(bs){n=n+16
ah=aE
goto S
}
goto N
U:an= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=an+al+1
ao=an
goto V
X:au= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=au+as+1
av=au
goto Y
af:bo= *_i32(a,uint32(q))
*_i32(a,uint32(l0))=q+4
aw=bo
goto ab
Z:bm= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l0))
if 3<uint32(bm-q){goto af
}
goto aa
ad:aC= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aC+aA+1
aD=aC
goto ae
}
func Fn14324(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var x,b,c,h,y,z,i,A,j,B,k,l,d,C,n,f int32
var g,o,p,D,q,E,F,r,G,H,s,t,I,u,J,K int32
var v,L,N,w int32
var e,O,P,Q int64
_,_=G,L
x=m.G0
b=x-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[108]))
if c==0{goto e
}
e=int64(*_u32(a,uint32(l0)+8))
h=0
y=int32(*_u8(a,uint32(c)+8))
if y&4!=0{goto f
}
j= *_i32(a,uint32(c)+16)
B= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(j+(B|base.I32_wrap_i64(e))<<2))
if k== -1{f=h
goto b
}
l=k
g:d=l+j
P= *_i64(a,uint32(d)+16)
if P!=e{goto c
}
C= *_i32(a,uint32(d)+24)
if C!=0{goto c
}
g=d
d:if g!=0{goto h
}
o= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l1
if o!=0{r=o
goto i
}
j:p=Fn11440(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[108]))=p
q=0
Fn13253(m,p,8,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[108]))
r=F
i:Q=int64(*_u32(a,uint32(l0)+8))
G=Fn13303(m,r,Q,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l0
s= *(*int32)(unsafe.Add(a,_consts[109]))
if s!=0{goto k
}
t=Fn11440(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[109]))=t
u=0
Fn13253(m,t,8,u,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[109]))
v=K
l:L=Fn13303(m,v,l1,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=1
m:m.G0=b+16
return w
e: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=l1
goto j
b:g=f
goto d
f:O=int64(*_u32(a,uint32(c)+20))
if uint64(e)<uint64(O){goto n
}
o:g=0
goto d
n:z= *_i32(a,uint32(c)+16)
i=z+base.I32_wrap_i64(e)<<4
A=int32(*_u8(a,uint32(i)+8))
if A!=0{f=i
goto b
}
goto o
p:f=h
goto b
c:n= *_i32(a,uint32(d)+12)
if n!= -1{l=n
goto g
}
goto p
h:m.Gophper.Obj_release(m,l1)
a=m.M
w=0
goto m
a:return 0
k:v=s
goto l
}
func Fn14596(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,D,E,d,n,F,c,e,f,o,p,g,h,q,r,i int32
var s,t,u,v,w,b,x,G,j,H,y,I,J,K,k,L int32
var z,N,l,O,P,Q,A,B,R,S int32
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
if 103<uint32(l1){goto b
}
d=l1<<5
n=1
F= *_i32(a,uint32(l0)+uint32(_consts[110]))
if F==0{b=n
goto a
}
c= *_i32(a,uint32(l0+l1<<2)+72)
if c==l2{b=n
goto a
}
e=0
if l2==e{b=e
goto a
}
if c==0{b=e
goto a
}
f=int32(*_u8(a,uint32(c)))
o=int32(*_u8(a,uint32(l2)))
if f==o{goto g
}
t=f
u=o
h:if base.I32_extend8_s(u)<base.I32_extend8_s(t){goto i
}
v= -1
j:w=v
k:b=base.B2i32(w==0)
a:x=l0+l1<<2+72
G= *_i32(a,uint32(d)+uint32(_consts[111]))
if G!=0{goto c
}
j= *_i32(a,uint32(x))
if j==0{goto c
}
H= *_i32(a,uint32(d)+uint32(_consts[112]))
if j==H{goto c
}
y= *_i32(a,uint32(l0)+uint32(_consts[113]))
I= *_i32(a,uint32(y))
J= *_i32(a,uint32(I)+8)
m.T0[J].(func(*base.Module,int32,int32))(m,y,j)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
c:k=0
if l2==k{l=k
goto e
}
L=int32(*_u8(a,uint32(l2)))
if L==0{l=k
goto e
}
z=1
N=Fn37997(m,l2+z)
a=m.M
l=N+z
e:if l!=0{goto l
}
A=0
m: *_i32(a,uint32(x))=A
if b!=0{goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[110]))
if B==0{goto b
}
m.T0[B].(func(*base.Module,int32,int32))(m,l0,d+24002304)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
b:S=m.G0
m.G0=S+32
return
f:base.Wasm_trap_unreachable()
for{}
g:p=1
g=c+p
h=l2+p
q=f
n:if q==0{goto o
}
r=int32(*_u8(a,uint32(h)))
i=int32(*_u8(a,uint32(g)))
s=1
if i==r{g=g+s
h=h+s
q=i
goto n
}
t=i
u=r
goto h
o:w=0
goto k
i:v=1
goto j
d:return
l:O= *_i32(a,uint32(l0)+uint32(_consts[113]))
P=Fn14437(m,O,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
A=P
goto m
}
func Fn14606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,f,o,g,c,d,e,h,p,q,i,r,j int32
var s int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=0
f=Fn14600(m,l0,l1,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if f==0{goto a
}
g= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(l1))
if 103<uint32(c){goto c
}
d=base.B2i32(g!=0)
e=l0+c<<2+72
h= *_i32(a,uint32(l0)+uint32(_consts[110]))
if h!=0{goto e
}
*_i32(a,uint32(e))=d
c:if g==0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[110]))
if i!=0{goto f
}
*_i32(a,uint32(l0)+224)=1
a:m.G0=b+16
return f
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e:p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=d
if d==p{goto c
}
m.T0[h].(func(*base.Module,int32,int32))(m,l0,c<<5+24002304)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto c
f:r= *_i32(a,uint32(l0)+224)
j=1
*_i32(a,uint32(l0)+224)=j
if r==j{goto a
}
m.T0[i].(func(*base.Module,int32,int32))(m,l0,24003520)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
goto a
}
func Fn14650(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,c,e,i,j,k,t,l,u,b,n,v,w,d,o,f int32
var p,q,x,r,s,g,y int32
h=598
if l2==0{g=h
goto c
}
c= *_i32(a,uint32(l2)+24)
if c==0{g=h
goto c
}
if l1==0{b=c
goto a
}
e= *_i32(a,uint32(l1)+28)
if e==0{b=c
goto a
}
i= *_i32(a,uint32(e))
if i==39{goto e
}
l=i
f:if l!=36{b=c
goto a
}
u=int32(*_u8(a,uint32(c)))
switch u-43{case 0,2:goto g
default:b=c
}
a:n= *_i32(a,uint32(l2)+20)
if n==0{d=b
goto d
}
v=Fn37990(m,n,8428400)
a=m.M
if v!=0{d=b
goto d
}
w=int32(*_u8(a,uint32(b)))
d=b+base.B2i32(w==45)
d:o=int32(*_u8(a,uint32(d)))
if o==0{goto b
}
f=d+1
p=o
h:q=base.I32_extend8_s(p)
if uint32(q)<=127{goto i
}
r=0
j:if r!=0{goto k
}
g=555
c:Fn14611(m,l0,l1,l2,g)
a=m.M
y=m.ExcPending
if y!=0{goto l
}
b:return
e:j= *_i32(a,uint32(l2)+4)
if j!=0{goto m
}
n:t= *_i32(a,uint32(e))
l=t
goto f
m:k= *_i32(a,uint32(j))
if k==33{goto b
}
if k==128{goto b
}
goto n
g:b=c+1
goto a
i:x= *_i32(a,uint32(q<<2)+uint32(_consts[114]))
r=x&1
goto j
k:s=int32(*_u8(a,uint32(f)))
if s!=0{f=f+1
p=s
goto h
}
goto b
l:return
}
func Fn14671(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,P,Q,f,R,j,S,u,T,k,v,U,V,b,W,w int32
var x,y,z,g,A,B,C,D,l,X,d,Y,E,Z,n,aa int32
var ab,F,h,o,c,G,H,ac,p,q,ad,I,ae,r,af,J int32
var s,ag,e,ah,K,ai,t,aj,ak,L,i,N,al,am,an,ao int32
O=m.G0
P=m.G4
if O-P<65536{goto g
}
Q=m.G0
m.G0=Q-32
if l2!=0{goto h
}
i:Fn14611(m,l0,l1,l2,598)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j:ao=m.G0
m.G0=ao+32
return
g:base.Wasm_trap_unreachable()
for{}
k:j=0
if f==j{k=j
goto b
}
S=int32(*_u8(a,uint32(f)))
if S==0{k=j
goto b
}
u=1
T=Fn37997(m,f+u)
a=m.M
k=T+u
b:v= *_i32(a,uint32(l0)+uint32(_consts[113]))
U= *_i32(a,uint32(v))
V= *_i32(a,uint32(U))
b=m.T0[V].(func(*base.Module,int32,int32)int32)(m,v,k+1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w=0
*_u8(a,uint32(b))=uint8(w)
x= *_i32(a,uint32(l2)+24)
y=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(b))=uint8(y)
if y==w{goto l
}
z=1
g=0
m:A=int32(*_u8(a,uint32(g+(x+z))))
*_u8(a,uint32(g+(b+z)))=uint8(A)
if A!=0{g=g+1
goto m
}
l:B=9718121
C=0
if b==C{goto n
}
l=b
o:X=Fn38005(m,l,B)
a=m.M
d=X+l
Y=int32(*_u8(a,uint32(d)))
if Y==0{goto p
}
Z=Fn37992(m,d,B)
a=m.M
n=Z+d
aa=int32(*_u8(a,uint32(n)))
if aa!=0{goto q
}
*(*int32)(unsafe.Add(a,_consts[115]))=0
F=d
r:h=F
c:if h!=0{goto s
}
t:N= *_i32(a,uint32(l0)+uint32(_consts[113]))
al= *_i32(a,uint32(N))
am= *_i32(a,uint32(al)+8)
m.T0[am].(func(*base.Module,int32,int32))(m,N,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto j
h:f= *_i32(a,uint32(l2)+24)
if f!=0{goto k
}
goto i
a:return
n:D= *(*int32)(unsafe.Add(a,_consts[115]))
if D==0{F=C
goto r
}
l=D
goto o
p:E=0
*(*int32)(unsafe.Add(a,_consts[115]))=E
h=E
goto c
q: *(*int32)(unsafe.Add(a,_consts[115]))=n+1
ab=0
*_u8(a,uint32(n))=uint8(ab)
h=d
goto c
s:o=0
c=h
u:if o&1!=0{goto d
}
G=58
H=Fn37989(m,c,G)
a=m.M
ac=int32(*_u8(a,uint32(H)))
if ac==G{goto v
}
p=0
w:if p!=0{goto x
}
y:Fn14611(m,l0,l1,l2,555)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d:J=9718121
s= *(*int32)(unsafe.Add(a,_consts[115]))
if s==0{L=0
goto z
}
ag=Fn38005(m,s,J)
a=m.M
e=ag+s
ah=int32(*_u8(a,uint32(e)))
if ah==0{goto A
}
ai=Fn37992(m,e,J)
a=m.M
t=ai+e
aj=int32(*_u8(a,uint32(t)))
if aj!=0{goto B
}
*(*int32)(unsafe.Add(a,_consts[115]))=0
L=e
z:i=L
e:if i!=0{o=o^1
c=i
goto u
}
goto t
v:p=H
goto w
x:q=0
if c==q{r=q
goto f
}
ad=int32(*_u8(a,uint32(c)))
if ad==0{r=q
goto f
}
I=1
ae=Fn37997(m,c+I)
a=m.M
r=ae+I
f:if p==r+c-1{goto d
}
goto y
A:K=0
*(*int32)(unsafe.Add(a,_consts[115]))=K
i=K
goto e
B: *(*int32)(unsafe.Add(a,_consts[115]))=t+1
ak=0
*_u8(a,uint32(t))=uint8(ak)
i=e
goto e
}
func Fn14680(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,g,e,w,h,i,c,j,x,k,b,l,y,z int32
var n,A,o,d,p,B,q,f,C,D,r,E,F,G,H,s int32
var I,J,K,L,N,O,P,Q,R,S,T int32
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
m.G0=v-32
g= *_i32(a,uint32(l1)+12)
if g!=0{goto d
}
e:i= *_i32(a,uint32(l1)+20)
if i!=0{goto f
}
g:b=0
h:if b!=0{goto i
}
b:T=m.G0
m.G0=T+32
return
c:base.Wasm_trap_unreachable()
for{}
d:e=g
j:Fn14680(m,l0,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h= *_i32(a,uint32(e)+8)
if h!=0{e=h
goto j
}
goto e
a:return
f:c=i
k:j= *_i32(a,uint32(c)+4)
if j==0{goto l
}
x= *_i32(a,uint32(j))
if x==145{b=c
goto h
}
l:k= *_i32(a,uint32(c))
if k!=0{c=k
goto k
}
goto g
i:l= *_i32(a,uint32(b)+24)
if l==0{goto m
}
z= *_i32(a,uint32(l1)+32)
n=Fn14674(m,l0,z,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o= *_i32(a,uint32(l1)+20)
if o!=0{goto n
}
o:f=0
p:if f!=0{goto q
}
r= *_i32(a,uint32(l0)+uint32(_consts[113]))
E= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(r))
G= *_i32(a,uint32(F)+8)
m.T0[G].(func(*base.Module,int32,int32))(m,r,E)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s= *_i32(a,uint32(l0)+uint32(_consts[113]))
I= *_i32(a,uint32(b)+24)
J= *_i32(a,uint32(s))
K= *_i32(a,uint32(J)+8)
m.T0[K].(func(*base.Module,int32,int32))(m,s,I)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+uint32(_consts[113]))
O=Fn14437(m,N,8549002)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+20)=O
Q= *_i32(a,uint32(l0)+uint32(_consts[113]))
R=Fn14437(m,Q,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+24)=R
goto b
m:Fn14722(m,l0,l1,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
n:d=o
r:p= *_i32(a,uint32(d)+4)
if p==0{goto s
}
B= *_i32(a,uint32(p))
if B==26{f=d
goto p
}
s:q= *_i32(a,uint32(d))
if q!=0{d=q
goto r
}
goto o
q:Fn14637(m,l0,f,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn14722(m,l0,l1,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn14688(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,A,c,b,h,B,C,i,j,e,k,D,d,l,E int32
var n,o,p,F,G,q,r,s,f,g,t,H,u,I,J,v int32
var w,x int32
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
c=A-16
m.G0=c
if l1!=0{goto d
}
e:m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
d:b=l1
f:h= *_i32(a,uint32(b)+12)
if h!=0{goto g
}
h:if b==0{goto i
}
C= *_i32(a,uint32(b)+44)
i=base.B2i32(C==4)
j:if i!=0{goto k
}
l:x= *_i32(a,uint32(b)+8)
if x!=0{b=x
goto f
}
goto e
g:Fn14688(m,l0,h)
a=m.M
B=m.ExcPending
if B==0{goto h
}
a:return
i:i=0
goto j
k:j= *_i32(a,uint32(l0)+84)
e= *_i32(a,uint32(b)+36)
k=j+e
D= *_i32(a,uint32(b)+40)
if uint32(e)<uint32(D){goto m
}
v=j
w=k
n: *_i32(a,uint32(b)+40)=w-v
goto l
m:d=e
l=k
o:E= *_i32(a,uint32(l0)+84)
n=E+d
o=int32(*_i8(a,uint32(n)))
p=o&255
*_i32(a,uint32(c)+12)=p
if 0<=o{f=d
g=p
goto b
}
F=Fn14453(m,n,c+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=F+d
r= *_i32(a,uint32(c)+12)
if r!=160{f=q
g=r
goto b
}
s=32
*_i32(a,uint32(c)+12)=s
f=q
g=s
b:t=Fn14454(m,l,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
u=f+1
I= *_i32(a,uint32(b)+40)
if uint32(u)<uint32(I){d=u
l=t
goto o
}
J= *_i32(a,uint32(l0)+84)
v=J
w=t
goto n
}
func Fn15285(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,i,f,g,h,c,j,k,l,n,e int32
_=i
a=l1
b=0
if l0==b{e=b
goto a
}
if a<0{e=b
goto a
}
if 128<=uint32(a){goto c
}
*(*uint8)(unsafe.Add(d,uint32(l0)))=uint8(a)
e=1
a:return e
c:i=base.B2i32(uint32(a)<2048)
if uint32(a)<2048{goto d
}
if uint32(a)<65536{goto e
}
if 1114111<uint32(a){e=b
goto a
}
f=1
g=240
h=18
c=12
b:j=g|int32(uint32(a)>>(uint(h)%32))
*(*uint8)(unsafe.Add(d,uint32(l0)))=uint8(j)
k=int32(uint32(a)>>(uint(c)%32))&63|128
*(*uint8)(unsafe.Add(d,uint32(l0)+1))=uint8(k)
if uint32(a)<2048{goto f
}
l=int32(uint32(a)>>(uint(c-6)%32))&63|128
*(*uint8)(unsafe.Add(d,uint32(l0)+2))=uint8(l)
if f==0{goto g
}
n=int32(uint32(a)>>(uint(c-12)%32))&63|128
*(*uint8)(unsafe.Add(d,uint32(l0)+3))=uint8(n)
return l0+4-l0
d:f=b
g=192
h=6
c=0
goto b
e:f=b
g=224
h=12
c=6
goto b
f:return l0+2-l0
g:return l0+3-l0
}
func Fn15582(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,g,j,r,h,s,k,d,i,l,t,n,o,u,e int32
var p,v,q,b int32
c=0
if l0==c{goto b
}
if l1==0{b=c
goto a
}
if l2==0{b=c
goto a
}
s=int32(*_u8(a,uint32(l0)))
k=s
d=l2
i=l0+1
c:l=k&255
t=int32(*_u8(a,uint32(d)))
if l!=t{b=c
goto a
}
if l!=0{goto d
}
e:u=int32(*_u8(a,uint32(d+1)))
if u!=58{b=c
goto a
}
e=0
f:p=int32(*_u8(a,uint32(l1+e)))
v=int32(*_u8(a,uint32(e+d+2)))
if p!=v{goto g
}
q=1
if p!=0{e=e+q
goto f
}
b=q
a:return b
b:if l1==l2{goto h
}
if l1==0{goto i
}
if l2==0{goto j
}
f=l1
g=l2
k:j=int32(*_u8(a,uint32(f)))
r=int32(*_u8(a,uint32(g)))
if j==r{goto l
}
return 0
h:return 1
i:return 0
j:return 0
l:h=1
if j!=0{f=f+h
g=g+h
goto k
}
b=h
goto a
d:n=1
o=int32(*_u8(a,uint32(i)))
if o!=0{k=o
d=d+n
i=i+n
goto c
}
goto e
g:return 0
}
func Fn15685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,b,g,h,i,d,e,c,n,f,o,j,p,q,k,r int32
var s int32
_=r
l=m.G0
b=l-112
m.G0=b
base.MemoryFill(m,b+12,int32(0),int32(100))
*_i32(a,uint32(b)+20)=l0
g= *_i32(a,uint32(l0)+12)
if g!=0{h= *_i32(a,uint32(g))
*_i32(a,uint32(b)+12)=h
i=h
}else{i=l2
}
if l3!=0{d=33
}else{d=32
}
e= *(*int32)(unsafe.Add(a,_consts[116]))
if e==0{}else{c=Fn37997(m,e)
a=m.M
if uint32(c-61)<4294967236{}else{*_i32(a,uint32(b)+104)=c
n=base.I32_div_u_s(int32(60),c&255)
*_i32(a,uint32(b)+100)=n
f=0
for{if c!=0{o= *_i32(a,uint32(b)+104)
base.MemoryCopy(m,b+36+o*f,e,c)
}else{}
j=f+1
p= *_i32(a,uint32(b)+100)
if j<p{f=j
continue
}
break
break
}
}
}
if d&1!=0{*_i32(a,uint32(b)+32)=1
}else{}
q= *(*int32)(unsafe.Add(a,_consts[117]))
if q!=0{k=d|4
}else{k=d
}
*_i32(a,uint32(b)+24)=k
r=Fn15668(m,b+12,l1,i)
a=m.M
s=m.ExcPending
if s!=0{return
}
m.G0=b+112
return
}
func Fn16147(m*base.Module,l0 int32)float64{a:=m.M
var f,o,b,p,d,g,h,i,q,j,k,c,r,s,t,u int32
var v int32
var l,w,x,n,e float64
f=0
l=float64(0)
o=m.G0
b=o-32
m.G0=b
if l0==f{goto c
}
d= *_i32(a,uint32(l0)+20)
if 0<d{goto d
}
e: *_i32(a,uint32(b)+16)=9007568
Fn16140(m,l0,10,9742251,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+8)=10
e=l
b:m.G0=b+32
return e
c: *_i32(a,uint32(b))=9007568
Fn16140(m,0,10,9742251,b)
a=m.M
p=m.ExcPending
if p==0{e=l
goto b
}
a:return float64(0)
f:s= *_i32(a,uint32(c))
if s!=3{goto g
}
x= *_f64(a,uint32(c)+16)
n=x
h:u= *_i32(a,uint32(l0)+12)
Fn16146(m,u,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=n
goto b
d:g=1
h=d-g
*_i32(a,uint32(l0)+20)=h
i= *_i32(a,uint32(l0)+28)
if d!=g{goto i
}
j=f
j: *_i32(a,uint32(l0)+16)=j
k=i+h<<2
c= *_i32(a,uint32(k))
*_i32(a,uint32(k))=0
if c!=0{goto f
}
goto e
i:q= *_i32(a,uint32(i+d<<2-8))
j=q
goto j
g:w=Fn16148(m,l0,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
n=w
goto h
}
func Fn16197(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,b,p,q,e,r,c,j,d,s,k,l,n,f,o int32
var g int32
h=0
if l0==h{goto c
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto d
}
b= *_i32(a,uint32(i)+4)
if l1==0{goto e
}
if b==0{goto f
}
p= *_i32(a,uint32(b)+4)
switch p-2{case 0,16:g=h
goto a
default:}
q= *_i32(a,uint32(l1)+4)
if q==18{goto g
}
e= *_i32(a,uint32(l1)+12)
if e==0{c=l1
goto b
}
r= *_i32(a,uint32(e)+4)
switch r-14{case 0:goto h
default:g=e
case 3:c=l1
goto b
}
a:return g
c:return 0
d:return 0
e:return b
f:return 0
g:return 0
b:if b==c{goto i
}
j= *_i32(a,uint32(c)+24)
if j!=0{goto j
}
l=c
k:n=l
l:f= *_i32(a,uint32(n)+20)
if f==0{goto m
}
if b==f{goto n
}
o= *_i32(a,uint32(f)+24)
if o==0{n=f
goto l
}
g=o
goto a
h:c=e
goto b
i:return 0
o:g=d
goto a
j:d=j
p:s= *_i32(a,uint32(d)+4)
switch s-14{case 0,3:goto q
default:goto o
}
r:l=d
goto k
q:k= *_i32(a,uint32(d)+24)
if k!=0{d=k
goto p
}
goto r
m:return 0
n:return 0
}
func Fn16337(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,j,f,k,l,g,n,o,p,c,q,r,d,s,t,h int32
var u,v,w,i,x,y,z,A,B,C,D,E,e int32
b=0
if l0==b{e=b
goto c
}
j= *_i32(a,uint32(l0))
if j!=0{e=b
goto c
}
f=0
*(*int32)(unsafe.Add(a,_consts[118]))=f
k= *_i32(a,uint32(l0)+320)
if k==f{goto a
}
l= *_i32(a,uint32(l0))
if l!=0{goto a
}
g=l0+2708
n=Fn16669(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto a
}
p= *_i32(a,uint32(g)+52)
if p!=0{goto a
}
c=0
if l0==c{d=c
goto d
}
q= *_i32(a,uint32(l0))
if q!=0{d=c
goto d
}
r= *_i32(a,uint32(l0)+128)
d=r
d:if d!=0{goto a
}
Fn16897(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l0)+320)=0
t= *_i32(a,uint32(l0)+328)
h=1
*_i32(a,uint32(l0)+328)=t+h
u= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(l0)+324)=u+h
a: *_i32(a,uint32(l0)+332)=1
v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+72)
i=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,23,0,l1,l2,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if i!= -1{goto e
}
y= *_i32(a,uint32(l0)+332)
if y!=2{goto e
}
z= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=z+1
A= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(A)+72)
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,23,0,l1,l2,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=E+ -1
return C
c:return e
b:return 0
e: *_i32(a,uint32(l0)+332)=0
e=i
goto c
}
func Fn16627(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,k,l,c,d,s,t,g,h,i,n,o,j,p,q int32
var u,r,v,w,x,e int32
b=0
f= *_i32(a,uint32(l0)+8)
if f==b{e=b
goto a
}
if f&1!=0{e=b
goto a
}
k=128
l=int32(uint32(f)>>1)
if uint32(k)<=uint32(l){goto c
}
c=l
d:d=Fn18720(m,c,2,9134275,3692)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if d==0{e=b
goto a
}
t= *_i32(a,uint32(l0)+8)
g=d
h=t
i=b
e:if uint32(h)<2{goto f
}
n= *_i32(a,uint32(l0))
o=int32(*_u16(a,uint32(n)))
j=2
p=h-j
*_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l0))=n+j
q=8
u=o<<(uint(q)%32)|int32(uint32(o)>>(uint(q)%32))
*_u16(a,uint32(g))=uint16(u)
r=i+1
if c!=r{g=g+j
h=p
i=r
goto e
}
g:w= *_i32(a,uint32(l1))
Fn18829(m,w,9134275,3702)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l2))=c
*_i32(a,uint32(l1))=d
e=1
a:return e
c:c=k
goto d
b:return 0
f:if c==i{goto g
}
Fn18829(m,d,9134275,3698)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return 0
}
func Fn16739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32,l21 int32,l22 int32,l23 int32,l24 int32,l25 int32,l26 int32,l27 int32,l28 int32,l29 int32,l30 int32,l31 int32)int32{a:=m.M
var d,i,b,e,j,f,k,l,n,g,o,h,p,q,c int32
d=Fn16710(m,l0,l1,l2,l3,l4,l5,l15,l16,l18,l21,l22,l23,l26,l27,l28,l29,l31)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=1{c=d
goto b
}
switch l2-769{case 0,1,2:goto d
case 3:goto e
default:}
if l2!=65536{goto f
}
b=24122760
c:e= *_i32(a,uint32(l31))
*_i32(a,uint32(e)+2684)=b
j= *_i32(a,uint32(b))
f=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,e,l5,l9,l10,l11,l12,l13,l14,l15,l16,l17,l18,l19)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if f==1{c=1
goto b
}
h=f
g:p= *_i32(a,uint32(l31))
Fn16711(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l31))=0
c=h
b:return c
a:return 0
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9125522,1381,8653405)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,20,786691,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h= -2
goto g
d:b=24122444
goto c
e:b=24122588
goto c
}
func Fn16802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,e,b,j,k,l,f,n,c,d,o,p,q,r,s,t int32
var u,v,w,x,h,y,i int32
g=0
*_i32(a,uint32(l0)+924)=g
e= *_i32(a,uint32(l0)+2212)
b= *_i32(a,uint32(l0)+2208)
j= *_i32(a,uint32(l0)+464)
if j==g{goto d
}
k= *_i32(a,uint32(l0)+596)
if k!=0{return 2
}
d:l= *_i32(a,uint32(l0)+2396)
switch l{case 0:goto e
case 1:goto f
default:}
if b!=0{c=b
d=e
goto b
}
return 2
b:o=Fn18870(m,l1,16,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto c
}
q=Fn18859(m,l1,2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto c
}
s=Fn18873(m,l1,c,d,2)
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
if u!=0{goto g
}
c:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9121362,599,8710129)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
e:f= *_i32(a,uint32(l0)+2296)
if b==0{goto h
}
if f==0{c=b
d=e
goto b
}
i:n= *_i32(a,uint32(l0)+2300)
c=f
d=n
goto b
f:if b!=0{c=b
d=e
goto b
}
return 2
h:if f!=0{goto i
}
return 2
g:i=1
*_i32(a,uint32(l0)+924)=i
return i
a:return 0
}
func Fn16828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,k,l,f,g,n,o,h,p,q,r,i,s,j,t int32
var u,v,w,c,x,d int32
e= *_i32(a,uint32(l1)+8)
if 2<=uint32(e){goto c
}
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9121362,2125,8564350)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
Fn16899(m,l0,50,159,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:if l<<8|k!=772{goto f
}
j=1
if l2==2048{d=j
goto b
}
*_i32(a,uint32(l0)+36)=772
t=Fn16676(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{d=j
goto b
}
Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9121362,2146,8564350)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=c
b:return d
c:b= *_i32(a,uint32(l1))
k=int32(*_u8(a,uint32(b)+1))
l=int32(*_u8(a,uint32(b)))
f=2
g=e-f
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1))=b+f
if g==0{goto e
}
goto d
a:return 0
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9121362,2135,8564350)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn16899(m,l0,47,116,i,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn16845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,b,l,c,d,v,w,n,x,y,z,A,o,B,e int32
var f,g,p,q,r,h,s,i,C,D,t,E,u int32
j= *_i32(a,uint32(l1)+8)
if j!=0{goto c
}
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9123752,60,8894620)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n=0
Fn16899(m,l0,50,336,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
e: *_i32(a,uint32(l1)+8)=c-b
*_i32(a,uint32(l1))=b+d
y= *_i32(a,uint32(l0)+828)
if b!=y{goto f
}
e=0
if b==e{i=e
goto b
}
f=d
g=l0+764
p=b
g:q=int32(*_u8(a,uint32(f)))
r=int32(*_u8(a,uint32(g)))
if q==r{goto h
}
i=q-r
b:if i!=0{goto i
}
u=1
*_i32(a,uint32(l0)+900)=u
return u
c:k= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(k)))
l=1
c=j-l
*_i32(a,uint32(l1)+8)=c
d=k+l
*_i32(a,uint32(l1))=d
if uint32(b)<=uint32(c){goto e
}
goto d
a:return 0
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9123752,66,8894620)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=0
Fn16899(m,l0,40,337,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
h:h=1
s=p-h
if s!=0{f=f+h
g=g+h
p=s
goto g
}
i=e
goto b
i:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9123752,80,8894620)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
t=0
Fn16899(m,l0,40,337,t,t)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
}
func Fn16956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,j,b,e,k,l,n,f,o,p,q,r,s,t,u,g int32
var v,h,w,x,i,y,z,c int32
d=0
j=m.G0
b=j-16
m.G0=b
e=Fn20023(m,l2,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e<0{goto d
}
p=Fn18857(m,l1,e,b+12,3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto e
}
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133899,991,8513245)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn16899(m,l0,80,786691,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=d
c:m.G0=b+16
return c
a:return 0
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133899,985,8513245)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn16899(m,l0,80,524295,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=d
goto c
g:h= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(h)+116)
x=int32(*_u8(a,uint32(w)+40))
if x&8!=0{goto b
}
i= *_i32(a,uint32(h))
if i<772{goto b
}
if i==65536{goto b
}
y=Fn16753(m,l0,l1,4096,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
c=0
goto c
e:r=Fn20023(m,l2,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==e{goto g
}
goto f
b:c=1
goto c
goto b
}
func Fn17472(m*base.Module,l0 int32)int32{a:=m.M
var c,f,i,w,j,x,k,y,b,g,l,n,o,d,p,q int32
var z,r,s,t,h,u,v,A,e int32
c=l0
c:f=int32(*_u8(a,uint32(c)))
if f==0{goto a
}
if f==34{goto d
}
j=base.I32_extend8_s(f)
if uint32(j)<=127{goto e
}
k=0
f:if k!=0{goto g
}
y=int32(*_u8(a,uint32(c)))
if y==0{goto a
}
b=c
h:g=Fn37997(m,b)
a=m.M
if g<=0{e=0
goto b
}
l=b+g
n=l-1
o=int32(*_u8(a,uint32(n)))
if o!=34{goto i
}
u=l
v=n
j:if u-2==b{e=0
goto b
}
A=0
*_u8(a,uint32(v))=uint8(A)
k:e=b
b:return e
a:return 0
d:i=c+1
w=int32(*_u8(a,uint32(i)))
if w!=0{b=i
goto h
}
goto a
e:x=int32(*_u16(a,uint32(j<<1)+uint32(_consts[119])))
k=base.B2i32(8&x!=0)
goto f
g:c=c+1
goto c
i:d=b+g-2
p=o
l:q=base.I32_extend8_s(p)
if uint32(q)<=127{goto m
}
r=0
n:if r==0{goto k
}
s=0
*_u8(a,uint32(d+1))=uint8(s)
if uint32(d)<uint32(b){e=s
goto b
}
t=int32(*_u8(a,uint32(d)))
h=d-1
if t!=34{d=h
p=t
goto l
}
u=h+2
v=h+1
goto j
m:z=int32(*_u16(a,uint32(q<<1)+uint32(_consts[119])))
r=base.B2i32(8&z!=0)
goto n
}
func Fn17525(m*base.Module,l0 int32)int32{a:=m.M
var b,g,c,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,e,x,y,z,d,A,f int32
b=l0+4
g= *_i32(a,uint32(l0))
c=Fn19065(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<=204{goto d
}
if c==205{goto e
}
if c==786{goto f
}
if c!=1059{goto b
}
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+12)
return j+8
c:return f
b:e= *_i32(a,uint32(b))
x= *_i32(a,uint32(e))
if x==4{goto g
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9133598,301,8482859)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
Fn17930(m,46,152,d,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=d
goto c
f:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+12)
return w+4
e:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+20)
return u+4
h:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
return s+8
i:p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+8)
return q+4
j:n= *_i32(a,uint32(b))
o= *_i32(a,uint32(n)+12)
return o+8
k:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+8)
return l+4
a:return 0
d:switch c-21{case 0:f=b
goto c
case 1:goto k
case 2:goto j
default:goto b
case 4:goto i
case 5:goto h
}
g:return e+4
}
func Fn17685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,f,g,h,i,j,k,l,n,o,p,q,r,b,s,t int32
var u,e,v,w,x,y,z,A,B,C,D,c,E int32
d=0
if 1<uint32(l3){goto b
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f)+4)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+4)
if base.B2i32(i==0)==0{goto f
}
b:j=Fn17791(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
f:if l2==0{goto c
}
if l3!=0{goto c
}
l=Fn17790(m,l0,l1,l2,0,l6)
a=m.M
n=m.ExcPending
if n==0{return l
}
a:return 0
c:if l2!=0{goto d
}
if l3!=1{goto d
}
o= *_i32(a,uint32(l5))
p= *_i32(a,uint32(l4))
q=Fn17790(m,l0,l1,o,p,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return q
d:b=Fn17759(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto g
}
w=Fn17790(m,l0,b,l2,0,l6)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{c=d
goto e
}
y= *_i32(a,uint32(l5))
z= *_i32(a,uint32(l4))
A=Fn17790(m,l0,l1,y,z,l6)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=d
goto e
}
C=Fn17778(m,l0,l1,b,l1,l6)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=base.B2i32(C!=0)
e:Fn17756(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return c
g:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127586,902,8784546)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn17930(m,16,524304,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
}
func Fn17698(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,i,d,j,b,k,l,c,n,o,p,g,q,r,s,t int32
var u,v,h,w,x,y,z,A,e int32
f=0
i=m.G0
d=i-16
m.G0=d
j= *_i32(a,uint32(l1))
*_i32(a,uint32(d)+12)=j
b=Fn17080(m,f,d+12,l2,24167288)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
c=Fn17697(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto d
}
p= *_i32(a,uint32(b))
if p==1{goto e
}
f:g=0
q=Fn17632(m,c,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto g
}
if l0!=0{goto h
}
i:Fn17094(m,b,24167288)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l1))=A
e=c
b:m.G0=d+16
return e
a:return 0
c:Fn17094(m,0,24167288)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=f
goto b
d:Fn17094(m,b,24167288)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
goto b
e: *_i32(a,uint32(c)+24)=1
goto f
g:Fn17755(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17094(m,b,24167288)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9135555,895,8553110)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,16,129,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=0
goto b
h:x= *_i32(a,uint32(l0))
Fn17755(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0))=c
goto i
}
func Fn17842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,B,C,D,E,h,F,b,q,G,d,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,r,W,X,Y,Z,aa,e int32
var s,ab,t,i,ac,f,u,g,j,k,v,w,ad,ae,l,n int32
var o,x,af,ag,p,ah,ai,y,z,aj,A,ak int32
c=0
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
m.G0=D-32
if l3!=0{b=l3
q=c
goto c
}
E= *_i32(a,uint32(l0)+104)
h=Fn17283(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h!=0{b=h
q=h
goto c
}
A=0
h:ak=m.G0
m.G0=ak+32
return A
g:base.Wasm_trap_unreachable()
for{}
c:Fn17286(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=Fn17288(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if d==0{e=c
goto b
}
i:I= *_i32(a,uint32(l0)+40)
J=Fn17649(m,d,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{e=c
goto b
}
L= *_i32(a,uint32(d)+4)
if L==0{goto i
}
N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+128)
P=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,d,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=c
goto b
}
R= *_i32(a,uint32(l0)+40)
S=Fn17364(m,l1,l1,R,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto j
}
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+128)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l1,d,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=base.B2i32(Z!=0)
b:if b!=0{goto k
}
d:Fn17285(m,q)
a=m.M
aj=m.ExcPending
if aj==0{A=e
goto h
}
a:return 0
j:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9127565,1405,8437743)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=0
Fn17930(m,16,165,r,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=c
goto b
k:s= *_i32(a,uint32(b)+36)
if s!=0{goto l
}
ab= *_i32(a,uint32(b)+24)
t=ab-1
*_i32(a,uint32(b)+24)=t
i= *_i32(a,uint32(b)+32)
ac= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(ac+t<<2))
if uint32(i)<=uint32(f){goto e
}
u= *_i32(a,uint32(b)+12)
g=i-f
*_i32(a,uint32(b)+12)=u-g
j=1
k=(u-j)&15
if g&j==0{l=g
n=k
goto f
}
v=1
w=g-v
if k!=0{l=w
n=k-v
goto f
}
ad= *_i32(a,uint32(b)+4)
ae= *_i32(a,uint32(ad)+320)
*_i32(a,uint32(b)+4)=ae
l=w
n=15
f:if i==f+j{goto e
}
o=n
x=l
m:if o==0{goto n
}
p=o-1
o:if p!=0{goto p
}
ah= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(ah)+320)
*_i32(a,uint32(b)+4)=ai
y=15
q:z=x-2
if z!=0{o=y
x=z
goto m
}
e: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=f
goto d
l: *_i32(a,uint32(b)+36)=s-1
goto d
n:af= *_i32(a,uint32(b)+4)
ag= *_i32(a,uint32(af)+320)
*_i32(a,uint32(b)+4)=ag
p=15
goto o
p:y=p-1
goto q
}
func Fn17900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,f,g,A,b,h,R,i,S,B,C,T,D,j int32
var k,l,E,F,c,n,U,o,V,G,H,W,I,p,q,r int32
var J,K,d,s,X,t,Y,L,N,Z,O,u,v,w,P,Q int32
var aa,e int32
x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l1)+12)
if x!=y{goto b
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l1)+8)
if g!=0{goto c
}
A=0
d:if A==0{goto e
}
b=f
h=g
f:R=int32(*_i8(a,uint32(b)))
i=Fn18778(m,R)
a=m.M
S=int32(*_i8(a,uint32(h)))
B=Fn18778(m,S)
a=m.M
if i!=B{D=B
goto g
}
C=1
T=int32(*_u8(a,uint32(b)))
if T!=0{b=b+C
h=h+C
goto f
}
D=i
g:j=i-D
h:if j!=0{e=j
goto a
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l1))
if l!=0{goto i
}
E=0
j:if E==0{goto k
}
c=k
n=l
l:U=int32(*_i8(a,uint32(c)))
o=Fn18778(m,U)
a=m.M
V=int32(*_i8(a,uint32(n)))
G=Fn18778(m,V)
a=m.M
if o!=G{I=G
goto m
}
H=1
W=int32(*_u8(a,uint32(c)))
if W!=0{c=c+H
n=n+H
goto l
}
I=o
m:p=o-I
n:if p!=0{e=p
goto a
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l1)+4)
if r!=0{goto o
}
J=0
p:if J==0{goto q
}
d=q
s=r
r:X=int32(*_i8(a,uint32(d)))
t=Fn18778(m,X)
a=m.M
Y=int32(*_i8(a,uint32(s)))
L=Fn18778(m,Y)
a=m.M
if t!=L{O=L
goto s
}
N=1
Z=int32(*_u8(a,uint32(d)))
if Z!=0{d=d+N
s=s+N
goto r
}
O=t
s:u=t-O
t:if u!=0{e=u
goto a
}
v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l1)+16)
if w!=0{goto u
}
P=0
v:if P==0{goto w
}
aa=Fn37990(m,v,w)
a=m.M
e=aa
a:return e
b:if x<y{goto x
}
z=1
y:return z
x:z= -1
goto y
c:A=f
goto d
e:if f==0{j=base.B2i32(g!=0)
goto h
}
return-1
i:E=k
goto j
k:F=0
if k==F{p=base.B2i32(l!=F)
goto n
}
return-1
o:J=q
goto p
q:K=0
if q==K{u=base.B2i32(r!=K)
goto t
}
return-1
u:P=v
goto v
w:if v!=0{goto z
}
Q=base.B2i32(w!=0)
A:return Q
z:Q= -1
goto A
}
func Fn17914(m*base.Module){a:=m.M
var c,n,d,b,g,o,h,p,e,i,f,j,q,r,k,s int32
var t,l int32
c=Fn17915(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto b
}
c:return
a:return
b:d= -64
d:b=d+c
g=b+384
o=int32(*_u8(a,uint32(g)))
if o&1!=0{goto e
}
e=0
*_i32(a,uint32(b+256))=e
*_i32(a,uint32(b+320))=e
i=e
f: *_i32(a,uint32(g))=i
g: *_i32(a,uint32(b+512))= -1
f=0
*_i32(a,uint32(b+192))=f
*_i32(a,uint32(b- -64))=f
*_i32(a,uint32(b+128))=f
j=b+448
q= *_i32(a,uint32(j))
Fn18829(m,q,8835466,109)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(j))=0
k=b+576
s= *_i32(a,uint32(k))
Fn18829(m,s,8835466,111)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(k))=0
l=d+4
if l!=0{d=l
goto d
}
*_i64(a,uint32(c)+576)=0
goto c
e:h= *_i32(a,uint32(b+256))
if h==0{goto g
}
p=0
*_u8(a,uint32(h))=uint8(p)
i=1
goto f
}
func Fn18012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,n,f,o,p,q,c,d,r,g,s,t,u int32
var h,v,e int32
var i,w,x int64
j=m.G0
b=j-80
m.G0=b
*_i32(a,uint32(b)+76)=l1
if l0!=0{goto e
}
f:Fn17928(m)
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
b:e= -2
c:m.G0=b+80
return e
g:p= *_i32(a,uint32(l0)+16)
if p!=0{goto d
}
q= *_i32(a,uint32(l0)+60)
if q==408{goto d
}
e= -1
goto c
e:k=int32(*_u8(a,uint32(l0)+1))
if k&8!=0{goto g
}
goto f
a:return 0
d:if l1<=0{goto b
}
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+76
*_i32(a,uint32(c)+4)=2
*_i32(a,uint32(c))=8762434
d=b+12
*_i32(a,uint32(d)+16)=0
i=0
*_i64(a,uint32(d)+8)=i
*_i64(a,uint32(d))=i
r= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=r
w= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=w
x= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=x
g=Fn18632(m,l0,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!= -2{e=g
goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127468,171,8762370)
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
goto b
goto b
}
func Fn18245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,q,b,r,i,s,j,d,k,l,e,t,u,v,w,x int32
var f,n,y,z,g,o,p,A,B,C,D,E,F,c int32
h=0
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l1)+8)
if r!=0{goto d
}
d=h
e:switch l3{case 0:f=h
goto c
default:case 2:goto f
}
x= *_i32(a,uint32(l1)+64)
f=x
c: *_i32(a,uint32(b))=d
n=0
y=Fn17237(m,l0,9823639,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<=0{c=n
goto b
}
g=n
o=f
p=0
g:A=Fn18163(m,l0,9360579,p,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=g
goto b
}
C=Fn18163(m,l0,9614554,o,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{c=g
goto b
}
E=Fn18680(m,l0,l1+8,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=base.B2i32(E!=0)
b:m.G0=b+32
return c
d:i= *_i32(a,uint32(l1)+8)
if i==0{goto h
}
s=Fn17304(m,i)
a=m.M
j=s
i:d=j
goto e
h:j= -1
goto i
f:k= *_i32(a,uint32(l1)+64)
l= *_i32(a,uint32(l1)+68)
if l==0{f=k
goto c
}
e=0
t=Fn17217(m,l0,l2,128)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{c=e
goto b
}
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=8419125
v=Fn17237(m,l0,9823661,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<v{g=e
o=k
p=l
goto g
}
c=e
goto b
a:return 0
}
func Fn18365(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,o,i,g,j,k,p,l,q,d,e,n,b,f int32
c=0
if l1==c{goto f
}
j= *_i32(a,uint32(l0)+12)
if j==0{f=c
goto a
}
k= *_i32(a,uint32(j)+68)
if k==0{f=c
goto a
}
p= *_i32(a,uint32(l2))
l=32
q= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(q))
switch d-1034{case 0:e=l
goto b
case 1:goto g
default:}
if d==1087{e=l
goto b
}
e=57
b:if uint32(p)<uint32(e){f=c
goto a
}
n=32
switch d-1034{case 0:b=n
goto c
case 1:goto h
default:}
if d==1087{b=n
goto c
}
b=57
c: *_i32(a,uint32(l2))=b
if b==0{goto d
}
base.MemoryCopy(m,l1,k,b)
d:f=1
a:return f
f:h=32
o= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(o))
switch i-1034{case 0:g=h
goto e
case 1:goto i
default:}
if i==1087{g=h
goto e
}
g=57
e: *_i32(a,uint32(l2))=g
goto d
i: *_i32(a,uint32(l2))=56
goto d
g:e=56
goto b
h:b=56
goto c
}
func Fn18750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,e,q,f,r,s,t,b,u,v,c,d,w,g,h int32
var x,i,y,j,z,k,l,n int32
if l4==0{goto b
}
f=1
*_i32(a,uint32(l4))=f
if l2!=0{goto c
}
d:s= *_i32(a,uint32(l0)+96)
t= *_i32(a,uint32(s))
if t==1{goto e
}
l=0
f:n=base.B2i32(l!=0)
g:return n
b:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9129582,92,8719764)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
c:r= *_i32(a,uint32(l3)+12)
if r==0{n=f
goto g
}
goto d
e:b=int32(uint32(l1)>>3)
u= *_i32(a,uint32(l0)+92)
if uint32(u)<=uint32(b){goto h
}
i:x= *_i32(a,uint32(l0)+88)
i=x+b
y=int32(*_u8(a,uint32(i)))
j=1
z=int32(int64(y)|int64(j<<(uint(l1&7)%32)))
*_u8(a,uint32(i))=uint8(z)
k=j
j:l=k
goto f
h:v= *_i32(a,uint32(l0)+88)
c=b+1
d=Fn18828(m,v,c,9131519,2042)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{k=0
goto j
}
*_i32(a,uint32(l0)+88)=d
g= *_i32(a,uint32(l0)+92)
h=c-g
if h!=0{goto k
}
l: *_i32(a,uint32(l0)+92)=c
goto i
k:base.MemoryFill(m,d+g,int32(0),h)
goto l
}
func Fn19012(m*base.Module,l0 int32){a:=m.M
var t,b,u,c,f,k,v,l,w,d,g,n,x,o,y,e int32
var h,p,z,q,A,r,i,j,B int32
var C,D,E,F,G,H,s,I,J int64
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0)+12)
if u!=0{c=b+12
f= *_i32(a,uint32(l0))
k=0
if f==k{l=k
}else{v=Fn37997(m,f)
a=m.M
l=v
}
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8906213
w= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+32)=w
C= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+24)=C
D= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0)+16)=D
d=b+12
g= *_i32(a,uint32(l0)+4)
n=0
if g==n{o=n
}else{x=Fn37997(m,g)
a=m.M
o=x
}
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=o
*_i32(a,uint32(d)+8)=g
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8916620
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+52)=y
E= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+44)=E
F= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0)+36)=F
e=b+12
h= *_i32(a,uint32(l0)+8)
p=0
if h==p{q=p
}else{z=Fn37997(m,h)
a=m.M
q=z
}
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=q
*_i32(a,uint32(e)+8)=h
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=9106932
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+72)=A
G= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+64)=G
H= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0)+56)=H
r=3
}else{r=0
}
i=b+12
*_i32(a,uint32(i)+16)=0
s=0
*_i64(a,uint32(i)+8)=s
*_i64(a,uint32(i))=s
j=l0+r*20
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(j)+32)=B
I= *_i64(a,uint32(b)+20)
*_i64(a,uint32(j)+24)=I
J= *_i64(a,uint32(b)+12)
*_i64(a,uint32(j)+16)=J
m.G0=b+32
return
}
func Fn19016(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,c,q,b,j,k,g,l,i,r,n,o,s,d int32
var f,h,e int64
p=m.G0
c=p-128
m.G0=c
if l0!=0{goto b
}
c:m.G0=c+128
return
b: *_i32(a,uint32(c)+64)=0
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c))=q
f=0
b=0
d:j=b<<2
k=j+(c- -64)
g= *_i32(a,uint32(k))
if 16<=g{goto e
}
l= *_i32(a,uint32(c+j))
*_i32(a,uint32(k))=g+1
if l==0{e=f
d=b
goto a
}
i= *_i32(a,uint32(l+g<<2))
if i==0{e=f
d=b
goto a
}
h=base.I64_extend_i32_s(g)|f&-16
r= *_i32(a,uint32(l0))
if b<r-1{goto f
}
if l1==0{e=h
d=b
goto a
}
m.T0[l1].(func(*base.Module,int64,int32,int32))(m,h,i,l2)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
e=h
d=b
a:if 0<=d{f=e
b=d
goto d
}
goto c
e:e=int64(uint64(f)>>4)
d=b-1
goto a
f:n=b+1
o=n<<2
*_i32(a,uint32(c+o))=i
*_i32(a,uint32(c- -64+o))=0
e=h<<4
d=n
goto a
g:return
}
func Fn19323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,k,d,e,l,n,o,p,f,g,q,r,h,s,t int32
var u,i,v,w,x,c int32
j=m.G0
b=j-16
m.G0=b
if l1!=3{c= -2
goto b
}
k= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(k)+68)
if d!=0{goto c
}
*_i32(a,uint32(l3))=672
c=1
b:m.G0=b+16
return c
c:e=0
*_i32(a,uint32(b)+12)=e
l=Fn19353(m,d,b+8,b+4,b,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9128779,431,8785600)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,4,786691,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=e
goto b
f:w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(w))
*_i32(a,uint32(l3))=x
c=2
goto b
a:return 0
d:o= *_i32(a,uint32(b))
if o<0{goto g
}
p= *_i32(a,uint32(b)+12)
if p==1{goto f
}
f=139
g=604
h:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9128779,g,8780798)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=0
Fn17930(m,4,f,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto e
g:f=150
g=596
goto h
}
func Fn19430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Y,cI,w,Z,aa,cJ,aT,cK,ab,x,aU,aV,aW,ac,aX,aY int32
var ad,ae,aZ,a0,af,ag,a1,ah,ai,a2,aj,ak,a3,a4,a5,a6 int32
var a7,a8,a9,ba,cL,al,bb,bc,am,bd,an,ao,be,ap,aq,bf int32
var ar,as,bg,bh,at,g,au,cM,av,cN,b,bi,bj,y,z,cO int32
var cP,j,k,d,aw,bk,ax,bl,o,p,bm,bn,ay,bo,bp,az int32
var bq,br,bs,bt,bu,A,cQ,bv,aA,bw,aB,bx,aC,by,bz,bA int32
var bB,bC,B,bD,cR,C,bE,bF,aD,aE,D,bG,bH,cS,E,bI int32
var bJ,cT,F,bK,bL,bM,bN,q,bO,cU,G,bP,aF,aG,H,bQ int32
var bR,cV,I,bS,bT,cW,J,bU,bV,bW,h,bX,aH,cX,c,bY int32
var bZ,K,L,cY,cZ,l,n,e,aI,b0,aJ,b1,r,s,b2,b3 int32
var aK,b4,b5,aL,b6,b7,b8,b9,ca,N,c0,cb,aM,cc,aN,cd int32
var aO,ce,cf,cg,ch,ci,O,cj,c1,P,ck,cl,aP,aQ,Q,cm int32
var cn,c2,R,co,cp,c3,S,cq,cr,cs,ct,t,cu,c4,T,cv int32
var aR,aS,U,cw,cx,c5,V,cy,cz,c6,W,cA,cB,cC,i,cD int32
var f,c7,X,c8,cE,c9,cF,da,db,dc,dd,cG,u,v,de,df int32
var cH int32
Y=0
cI=m.G0
w=cI-32
m.G0=w
Z= *_i32(a,uint32(l2)+4)
aa=Z-1
cJ=int32(*_u8(a,uint32(l2)+16))
if cJ&4!=0{goto i
}
if Z==0{goto j
}
cL= *_i32(a,uint32(l2))
al= *_i32(a,uint32(cL+aa<<2))
bb=0
bc=16
am=int32(uint32(al)>>(uint(bc)%32))
if am!=0{goto k
}
bd=bb
l:if am!=0{goto m
}
an=al
n:ao=int32(uint32(an)>>8)
if ao!=0{goto o
}
be=0
p:if ao!=0{goto q
}
ap=an
r:aq=int32(uint32(ap)>>4)
if aq!=0{goto s
}
bf=0
t:if aq!=0{goto u
}
ar=ap
v:as=int32(uint32(ar)>>2)
if as!=0{goto w
}
bg=0
x:if as!=0{goto y
}
bh=ar
z:at=aa<<5|base.B2i32(al!=bb)|bd|be|bf|bg+base.B2i32(1<uint32(bh))
f:g=base.I32_div_s(at+7,int32(8))
au=Fn18003(m,l3,9420218,l4)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if au==0{goto A
}
if l0!=l2{goto B
}
C:if l1!=l2{goto D
}
E:f=Fn18720(m,g,2,9133775,42)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if f==0{goto e
}
X=0
if g<X{goto F
}
c8=Fn17320(m,l0,f,g,0,1)
a=m.M
cE=c8
G:if cE<0{u=X
v=f
goto d
}
if g<0{goto H
}
c9=Fn17320(m,l1,f+g,g,0,1)
a=m.M
cF=c9
I:if cF<0{u=X
v=f
goto d
}
da=Fn18001(m,f,g<<1,w,0,au)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{u=X
v=f
goto d
}
dc=Fn17317(m,w,20,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
u=dc
v=f
d:Fn17981(m,au)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn18829(m,v,9133775,51)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
cH=u
J:m.G0=w+32
return cH
i:aT= *_i32(a,uint32(l2)+8)
if 0<aT{goto K
}
a9=Y
L:if Z!=0{goto M
}
ba=0
N:at=ba
goto f
K:cK= *_i32(a,uint32(l2))
ab=cK
x=aa
aU=Y
aV=aT
aW=Y
O:if x!=0{goto P
}
ac= -1
Q:aX=0
aY=16
ad= *_i32(a,uint32(ab))
ae=int32(uint32(ad)>>(uint(aY)%32))
if ae!=0{goto R
}
aZ=aX
S:a0=0
if ae!=0{goto T
}
af=ad
U:ag=int32(uint32(af)>>8)
if ag!=0{goto V
}
a1=a0
W:if ag!=0{goto X
}
ah=af
Y:ai=int32(uint32(ah)>>4)
if ai!=0{goto Z
}
a2=0
aa:if ai!=0{goto ab
}
aj=ah
ac:ak=int32(uint32(aj)>>2)
if ak!=0{goto ad
}
a3=0
ae:if ak!=0{goto af
}
a4=aj
ag:if x!=0{goto ah
}
a5=aZ|base.B2i32(ad!=a0)|a1|a2|a3+base.B2i32(1<uint32(a4))
ai:a6=(ac^-1)&32+aU+a5
a7=1
a8=aV-a7
if a8!=0{ab=ab+4
x=x-a7
aU=a6
aV=a8
aW=ac
goto O
}
a9=a6
goto L
P:ac=aW
goto Q
R:aZ=aY
goto S
T:af=ae
goto U
V:a1=8
goto W
X:ah=ag
goto Y
Z:a2=4
goto aa
ab:aj=ai
goto ac
ad:a3=2
goto ae
af:a4=ak
goto ag
ah:a5=aX
goto ai
M:ba=a9
goto N
j:at=0
goto f
k:bd=bc
goto l
m:an=am
goto n
o:be=8
goto p
q:ap=ao
goto r
s:bf=4
goto t
u:ar=aq
goto v
w:bg=2
goto x
y:bh=as
goto z
a:return 0
A:cH=0
goto J
e:cG=0
u=cG
v=cG
goto d
B:av=0
cN=m.G0
b=cN-16
if l2!=0{goto aj
}
bi=av
ak:if bi==0{goto al
}
y= *_i32(a,uint32(l2))
z= *_i32(a,uint32(l0))
cO=int32(*_u8(a,uint32(l0)+16))
if cO&4==0{goto am
}
an:j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l2)+4)
if j<k{goto ao
}
d=k
ap:if d<=0{B=av
goto aq
}
aw=z
bk=av
ax=y
bl=d
ar:o= *_i32(a,uint32(aw))
p= *_i32(a,uint32(ax))
bm=o^p
bn=31
ay=(o-p^p|bm^o)>>(uint(bn)%32)
*_i32(a,uint32(b)+12)=ay
bo= -1
bp=ay^bo
*_i32(a,uint32(b)+12)=bp
az=(p^(o^(p-o)|bm))>>(uint(bn)%32)
*_i32(a,uint32(b)+12)=az
bq=az^bo
*_i32(a,uint32(b)+12)=bq
br=1
bs=bq&(ay|bk&bp)|az&br
bt=4
bu=bl-br
if bu!=0{aw=aw+bt
bk=bs
ax=ax+bt
bl=bu
goto ar
}
B=bs
aq:if j<=k{q=B
goto g
}
bD=j-d
if bD&1!=0{goto as
}
aD=B
aE=d
at:if bD==1{q=aD
goto g
}
D=z+aE<<2
bG=j-aE
bH=aD
au:cS= *_i32(a,uint32(D))
if cS!=0{goto av
}
E= -1
aw: *_i32(a,uint32(b)+12)=E
bI= -1
bJ=E^bI
*_i32(a,uint32(b)+12)=bJ
cT= *_i32(a,uint32(D+4))
if cT!=0{goto ax
}
F=bI
ay: *_i32(a,uint32(b)+12)=F
bK=F^ -1
*_i32(a,uint32(b)+12)=bK
bL=1
bM=bK&bL|F&(bJ&bL|bH&E)
bN=bG-2
if bN!=0{D=D+8
bG=bN
bH=bM
goto au
}
q=bM
g:if k<=j{h=q
goto b
}
bO=k-d
if bO&1!=0{goto az
}
aF=q
aG=d
aA:if bO==1{h=aF
goto b
}
H=y+aG<<2
bQ=k-aG
bR=aF
aB:cV= *_i32(a,uint32(H))
if cV!=0{goto aC
}
I= -1
aD: *_i32(a,uint32(b)+12)=I
bS= -1
bT=I^bS
*_i32(a,uint32(b)+12)=bT
cW= *_i32(a,uint32(H+4))
if cW!=0{goto aE
}
J=bS
aF: *_i32(a,uint32(b)+12)=J
bU=J^ -1
*_i32(a,uint32(b)+12)=bU
bV=bU|J&(bT|bR&I)
bW=bQ-2
if bW!=0{H=H+8
bQ=bW
bR=bV
goto aB
}
h=bV
b:bX=h
aG:if 0<=bX{goto e
}
goto C
aj:bi=l0
goto ak
al:bj=0
bX=base.B2i32(l2==bj)-base.B2i32(l0==bj)
goto aG
aH:A= *_i32(a,uint32(l0)+4)
cQ= *_i32(a,uint32(l2)+4)
bv=A-cQ
if bv!=0{h=bv
goto b
}
aA=0
if A<=aA{h=aA
goto b
}
bw=A<<2-4
aB=bw+y
bx=A+1
aC=z+bw
aI:by= *_i32(a,uint32(aC))
bz= *_i32(a,uint32(aB))
if by==bz{goto aJ
}
if uint32(bz)<uint32(by){goto aK
}
bC= -1
aL:h=bC
goto b
am:cP=int32(*_u8(a,uint32(l2)+16))
if cP&4==0{goto aH
}
goto an
ao:d=j
goto ap
aJ:bA=4
bB=bx-1
if 2<=bB{aB=aB-bA
bx=bB
aC=aC-bA
goto aI
}
h=aA
goto b
aK:bC=1
goto aL
as:cR= *_i32(a,uint32(z+d<<2))
if cR!=0{goto aM
}
C= -1
aN: *_i32(a,uint32(b)+12)=C
bE=C^ -1
*_i32(a,uint32(b)+12)=bE
bF=1
aD=bE&bF|C&B
aE=d+bF
goto at
aM:C=0
goto aN
av:E=0
goto aw
ax:F=0
goto ay
az:cU= *_i32(a,uint32(y+d<<2))
if cU!=0{goto aO
}
G= -1
aP: *_i32(a,uint32(b)+12)=G
bP=G^ -1
*_i32(a,uint32(b)+12)=bP
aF=bP|G&q
aG=d+1
goto aA
aO:G=0
goto aP
aC:I=0
goto aD
aE:J=0
goto aF
D:aH=0
cX=m.G0
c=cX-16
if l2!=0{goto aQ
}
bY=aH
aR:if bY==0{goto aS
}
K= *_i32(a,uint32(l2))
L= *_i32(a,uint32(l1))
cY=int32(*_u8(a,uint32(l1)+16))
if cY&4==0{goto aT
}
aU:l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l2)+4)
if l<n{goto aV
}
e=n
aW:if e<=0{O=aH
goto aX
}
aI=L
b0=aH
aJ=K
b1=e
aY:r= *_i32(a,uint32(aI))
s= *_i32(a,uint32(aJ))
b2=r^s
b3=31
aK=(r-s^s|b2^r)>>(uint(b3)%32)
*_i32(a,uint32(c)+12)=aK
b4= -1
b5=aK^b4
*_i32(a,uint32(c)+12)=b5
aL=(s^(r^(s-r)|b2))>>(uint(b3)%32)
*_i32(a,uint32(c)+12)=aL
b6=aL^b4
*_i32(a,uint32(c)+12)=b6
b7=1
b8=b6&(aK|b0&b5)|aL&b7
b9=4
ca=b1-b7
if ca!=0{aI=aI+b9
b0=b8
aJ=aJ+b9
b1=ca
goto aY
}
O=b8
aX:if l<=n{t=O
goto h
}
cj=l-e
if cj&1!=0{goto aZ
}
aP=O
aQ=e
a0:if cj==1{t=aP
goto h
}
Q=L+aQ<<2
cm=l-aQ
cn=aP
a1:c2= *_i32(a,uint32(Q))
if c2!=0{goto a2
}
R= -1
a3: *_i32(a,uint32(c)+12)=R
co= -1
cp=R^co
*_i32(a,uint32(c)+12)=cp
c3= *_i32(a,uint32(Q+4))
if c3!=0{goto a4
}
S=co
a5: *_i32(a,uint32(c)+12)=S
cq=S^ -1
*_i32(a,uint32(c)+12)=cq
cr=1
cs=cq&cr|S&(cp&cr|cn&R)
ct=cm-2
if ct!=0{Q=Q+8
cm=ct
cn=cs
goto a1
}
t=cs
h:if n<=l{i=t
goto c
}
cu=n-e
if cu&1!=0{goto a6
}
aR=t
aS=e
a7:if cu==1{i=aR
goto c
}
U=K+aS<<2
cw=n-aS
cx=aR
a8:c5= *_i32(a,uint32(U))
if c5!=0{goto a9
}
V= -1
ba: *_i32(a,uint32(c)+12)=V
cy= -1
cz=V^cy
*_i32(a,uint32(c)+12)=cz
c6= *_i32(a,uint32(U+4))
if c6!=0{goto bb
}
W=cy
bc: *_i32(a,uint32(c)+12)=W
cA=W^ -1
*_i32(a,uint32(c)+12)=cA
cB=cA|W&(cz|cx&V)
cC=cw-2
if cC!=0{U=U+8
cw=cC
cx=cB
goto a8
}
i=cB
c:cD=i
bd:if 0<=cD{goto e
}
goto E
aQ:bY=l1
goto aR
aS:bZ=0
cD=base.B2i32(l2==bZ)-base.B2i32(l1==bZ)
goto bd
be:N= *_i32(a,uint32(l1)+4)
c0= *_i32(a,uint32(l2)+4)
cb=N-c0
if cb!=0{i=cb
goto c
}
aM=0
if N<=aM{i=aM
goto c
}
cc=N<<2-4
aN=cc+K
cd=N+1
aO=L+cc
bf:ce= *_i32(a,uint32(aO))
cf= *_i32(a,uint32(aN))
if ce==cf{goto bg
}
if uint32(cf)<uint32(ce){goto bh
}
ci= -1
bi:i=ci
goto c
aT:cZ=int32(*_u8(a,uint32(l2)+16))
if cZ&4==0{goto be
}
goto aU
aV:e=l
goto aW
bg:cg=4
ch=cd-1
if 2<=ch{aN=aN-cg
cd=ch
aO=aO-cg
goto bf
}
i=aM
goto c
bh:ci=1
goto bi
aZ:c1= *_i32(a,uint32(L+e<<2))
if c1!=0{goto bj
}
P= -1
bk: *_i32(a,uint32(c)+12)=P
ck=P^ -1
*_i32(a,uint32(c)+12)=ck
cl=1
aP=ck&cl|P&O
aQ=e+cl
goto a0
bj:P=0
goto bk
a2:R=0
goto a3
a4:S=0
goto a5
a6:c4= *_i32(a,uint32(K+e<<2))
if c4!=0{goto bl
}
T= -1
bm: *_i32(a,uint32(c)+12)=T
cv=T^ -1
*_i32(a,uint32(c)+12)=cv
aR=cv|T&t
aS=e+1
goto a7
bl:T=0
goto bm
a9:V=0
goto ba
bb:W=0
goto bc
F:cE= -1
goto G
H:cF= -1
goto I
}
func Fn19486(m*base.Module)int32{a:=m.M
var j,k,l,b,n,c,o,p,q,d,r,e,f,g,s,t int32
var u,v,w,x,y,z,A,B,C,D,h,E,i,F int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
m.G0=l-32
b=Fn18827(m,28,9133983,25)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto d
}
e:i=0
f:F=m.G0
m.G0=F+32
return i
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=Fn19029(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+24)=c
if c==0{goto g
}
e= *(*int32)(unsafe.Add(a,_consts[120]))
if e!=0{goto h
}
f=24348320
i: *_i32(a,uint32(b))=f
g=b+12
s=Fn18786(m,11,b,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto j
}
u=int32(*_u8(a,uint32(b)+20))
if u&2!=0{goto k
}
b:z= *_i32(a,uint32(b)+4)
Fn19451(m,z,11941)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18789(m,11,b,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+24)
Fn19031(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=81
l:Fn18829(m,b,9133983,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9133983,32,9000749)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=0
Fn17930(m,40,524303,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=33
goto l
h:f=e
goto i
j:i=b
goto f
k:v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+28)
m.T0[x].(func(*base.Module,int32,int32))(m,b,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn19577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,b,o,z,A,p,g,h,i,c,q,B,r,C,d,j int32
var s,k,l,e,t,D,u,E,f,v,n,F,G,H,I,w int32
var x,J,K int32
_,_,_,_=z,F,H,J
y=m.G0
b=y-32
m.G0=b
o=9844351
*_i32(a,uint32(b+16))=o
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+12)=l3+2
z=Fn17237(m,l0,8605303,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
p=9045658
g=24351424
h=0
e:i= *_i32(a,uint32(g))
c=0
if i<c{d=c
goto a
}
if l2==0{d=c
goto a
}
q=int32(uint32(i)>>3)
B= *_i32(a,uint32(l2))
if B<=q{d=c
goto a
}
r= *_i32(a,uint32(l2)+8)
if r==0{d=c
goto a
}
C=int32(*_u8(a,uint32(r+q)))
d=base.B2i32(C&int32(base.Ui32(int32(128))>>(uint(i&7)%32))!=0)
a:if d==0{goto f
}
v=p
n=g
g:if h!=0{goto h
}
d:H=Fn17213(m,l0,v)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
w= *_i32(a,uint32(n)+16)
if w!=0{p=w
g=n+12
h=1
goto e
}
i:x=9843598
j:J=Fn17213(m,l0,x)
a=m.M
K=m.ExcPending
if K==0{m.G0=b+32
return
}
c:return
k:if h==0{x=9790002
goto j
}
goto i
f:j=g
l:s= *_i32(a,uint32(j+16))
if s==0{goto k
}
k=j+12
l= *_i32(a,uint32(k))
e=0
if l<e{f=e
goto b
}
if l2==0{f=e
goto b
}
t=int32(uint32(l)>>3)
D= *_i32(a,uint32(l2))
if D<=t{f=e
goto b
}
u= *_i32(a,uint32(l2)+8)
if u==0{f=e
goto b
}
E=int32(*_u8(a,uint32(u+t)))
f=base.B2i32(E&int32(base.Ui32(int32(128))>>(uint(l&7)%32))!=0)
b:if f==0{j=k
goto l
}
v=s
n=k
goto g
h:F=Fn17213(m,l0,9716809)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
goto d
goto d
}
func Fn19594(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,p,e,q,f,b,r,c,g,s,t,u,d,k,v,i int32
var l,w,x,y,z,A,B,C,n,D,E,o,F,G,j int32
_=B
h=0
p=m.G0
e=p-16
m.G0=e
if l2==h{goto d
}
q= *_i32(a,uint32(l2))
f=q
e:b=Fn19436(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto f
}
g:if b!=0{goto h
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9120759,105,9305654)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
Fn17930(m,34,524303,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn19439(m,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=h
c:m.G0=e+16
return j
d:f= -1
goto e
a:return 0
f: *_i32(a,uint32(b)+20)=12027
goto g
h:if 0<f{goto i
}
j:j=b
goto c
i:c=h
k:g=0
if l2==g{d=g
goto b
}
if c<0{d=g
goto b
}
s= *_i32(a,uint32(l2))
if s<=c{d=g
goto b
}
t= *_i32(a,uint32(l2)+4)
u= *_i32(a,uint32(t+c<<2))
d=u
b:k= *_i32(a,uint32(d)+8)
if k==0{goto l
}
i=k
m:l=Fn19059(m,i,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l==0{goto n
}
B=Fn19448(m,b,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=c+1
if f!=n{c=n
goto k
}
goto j
l:v= *_i32(a,uint32(d)+4)
i=v
goto m
n:Fn19451(m,b,12028)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9120759,118,9305654)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e))=i
Fn17930(m,34,110,8635152,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
goto c
}
func Fn19628(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,b,h,i,t,j,u,v,f,w,x,y,g,d,k int32
var z,A,B,l,n,C,o,D,E,F,G,p,q,H,r,I int32
var J,c int32
e=0
s=m.G0
b=s-16
m.G0=b
if l1==e{c=e
goto a
}
h= *_i32(a,uint32(l1))
if h!=0{goto d
}
r=1
I=Fn17210(m,l0,9436744,r)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I==1{c=r
goto a
}
c:c= -1
a:m.G0=b+16
return c
d:if h<=0{c=e
goto a
}
i=b+14
t= *_i32(a,uint32(l1)+8)
j=int32(*_u8(a,uint32(t)))
u=int32(*_u8(a,uint32(j&15)+uint32(_consts[121])))
*_u8(a,uint32(i)+1)=uint8(u)
v=int32(*_u8(a,uint32(int32(uint32(j)>>4))+uint32(_consts[121])))
*_u8(a,uint32(i))=uint8(v)
f=2
w=Fn17210(m,l0,b+14,f)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=2{goto c
}
y= *_i32(a,uint32(l1))
if y<2{c=f
goto a
}
g=f
d=1
e:k=35
z=base.I32_div_u_s(d,k)
if d==z*k{goto f
}
l=g
g:n=b+14
C= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(C+d)))
D=int32(*_u8(a,uint32(o&15)+uint32(_consts[121])))
*_u8(a,uint32(n)+1)=uint8(D)
E=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[121])))
*_u8(a,uint32(n))=uint8(E)
F=Fn17210(m,l0,b+14,2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!=2{goto c
}
p=l+2
q=d+1
H= *_i32(a,uint32(l1))
if q<H{g=p
d=q
goto e
}
c=p
goto a
b:return 0
f:A=Fn17210(m,l0,9774521,2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A!=2{goto c
}
l=g+2
goto g
}
func Fn19696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,d,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,c,e,w,x,y int32
_,_,_,_,_,_,_=g,i,k,n,p,t,x
f=m.G0
b=f-48
m.G0=b
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
g=Fn17237(m,l2,9612375,b+32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(l1))
if d!=0{goto d
}
k=Fn17237(m,l2,8889996,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:n=Fn17213(m,l2,9843598)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
p=Fn17237(m,l2,9614019,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(r))
t=Fn17011(m,l2,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(v)+4)
if c==0{goto c
}
e= *_i32(a,uint32(c)+8)
if e==0{goto c
}
w= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=w
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
x=Fn17237(m,l2,8604891,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c:m.G0=b+48
return 1
a:return 0
d:i=Fn17067(m,l2,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn19734(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,f,l,d,n,g,o,e,h,p,i,q,r,j,s,k int32
var c int32
_=n
a= *(*int32)(unsafe.Add(b,uint32(l1)+132))
f=a&2
if l2!=0{goto d
}
if f!=0{goto e
}
if a&4!=0{goto b
}
return 0
a:return c
d:if f==0{goto f
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+136)))
if l&4==0{return 0
}
f:if a&1!=0{goto g
}
d=8256
n=base.B2i32(a&d==d)
if a&d==d{goto h
}
g=4
i:if a&d==d{c=g
goto a
}
if f!=0{c=g
goto a
}
if a&8==0{goto c
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+144)))
if o&7==0{goto c
}
return 5
g:return int32(uint32(a)>>4)&1
h:g=3
goto i
c:return 0
b:p= *(*int32)(unsafe.Add(b,uint32(l1)+140))
if p!=64{goto j
}
i=Fn19840(m,l1,126,-1)
b=m.M
q=m.ExcPending
if q!=0{goto k
}
if 0<=i{goto l
}
m:c=1
goto a
e:e=0
if a&4==e{c=e
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l1)+136))
if h==0{c=e
goto a
}
if h&-193!=0{c=e
goto a
}
goto b
j:return 0
k:return 0
l:r= *(*int32)(unsafe.Add(b,uint32(l1)+56))
j=Fn19877(m,r,i)
b=m.M
if j==0{goto n
}
s= *(*int32)(unsafe.Add(b,uint32(j)+4))
k=base.B2i32(0<s)
o:if k==0{c=0
goto a
}
goto m
n:k=0
goto o
}
func Fn19752(m*base.Module,l0 int32)int32{a:=m.M
var c,l,b,n,o,g,p,h,i,q,r,s,t,d,u,f int32
var v,w,j,k,x,y,z,A,B,C,D,E,F,G,H,I int32
var e int32
c=0
l=m.G0
b=l-96
m.G0=b
if l0==c{goto d
}
h=b+4
i=b+8
if h!=0{goto e
}
f:if i!=0{goto g
}
h:s= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(b)+8)
d=Fn18003(m,s,9420218,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d==0{e=c
goto b
}
f=Fn17054(m,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto i
}
j=b+92
if j!=0{goto j
}
k:z= *_i32(a,uint32(b)+92)
A= *_i32(a,uint32(b)+88)
B=Fn18001(m,z,A,b+16,b+12,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto c
}
D= *_i32(a,uint32(b)+12)
E=Fn17049(m,f,b+16,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto c
}
Fn17981(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=f
b:m.G0=b+96
return e
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9132669,66,8829703)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
Fn17930(m,34,114,g,g)
a=m.M
p=m.ExcPending
if p==0{e=c
goto b
}
a:return 0
e:q= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(h))=q
goto f
g:r= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(i))=r
goto h
i:Fn17981(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=c
goto b
j:k= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(k)+8)
*_i32(a,uint32(j))=x
y= *_i32(a,uint32(k))
*_i32(a,uint32(b+88))=y
goto k
c:Fn17981(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17052(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=c
goto b
}
func Fn19799(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,x,S,y,T,j,b,U,h,z,A,V,W,k,B int32
var q,X,Y,C,d,D,Z,aa,l,r,ab,ac,E,i,F,ad int32
var ae,n,G,s,af,H,ag,I,J,o,ah,ai,p,K,t,aj int32
var c,ak,u,L,N,al,O,am,v,P,w,Q,R,an,ao,e int32
f=0
g= *_i32(a,uint32(l2)+16)
if g==16{e=f
goto b
}
if l1==0{goto g
}
if 5<=l1{goto h
}
u=l0
L=l1
N=0
i:al=int32(*_u8(a,uint32(u)))
O=(al-48)&255
if uint32(O)<=54{goto j
}
v= -1
k:if v<0{e=f
goto b
}
P=1
w=base.I32_extend8_s(v)|N<<4
Q=L-P
if Q!=0{u=u+P
L=Q
N=w
goto i
}
R=8
an=w<<(uint(R)%32)|int32(uint32(w&65280)>>(uint(R)%32))
*_u16(a,uint32(l2+g))=uint16(an)
ao= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=ao+2
l:e=1
b:return e
g:x= *_i32(a,uint32(l2)+20)
if x== -1{goto m
}
if x!=g{e=f
goto b
}
n:S= *_i32(a,uint32(l2)+24)
y=1
*_i32(a,uint32(l2)+24)=S+y
return y
m: *_i32(a,uint32(l2)+20)=g
goto n
h:if 12<g{e=f
goto b
}
T=int32(*_u8(a,uint32(l0+l1)))
if T!=0{e=f
goto b
}
j=l2+g
b=0
U=int32(*_u8(a,uint32(l0)))
h=l0
z=b
A=U
o:V=Fn18776(m,base.I32_extend8_s(A))
a=m.M
if V==0{c=b
goto a
}
W=int32(*_i8(a,uint32(h)))
k=W+z*10-48
if 255<uint32(k){c=b
goto a
}
B=h+1
q=int32(*_u8(a,uint32(B)))
if q==0{goto c
}
if q==46{goto c
}
if k!=0{h=B
z=k
A=q
goto o
}
c=b
a:if c==0{e=f
goto b
}
ak= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=ak+4
goto l
p: *_u8(a,uint32(j))=uint8(k)
X=int32(*_u8(a,uint32(h+1)))
if X!=46{c=b
goto a
}
Y=int32(*_u8(a,uint32(h+2)))
C=0
d=h+4
D=Y
q:Z=Fn18776(m,base.I32_extend8_s(D))
a=m.M
if Z==0{c=b
goto a
}
aa=int32(*_i8(a,uint32(d-2)))
l=aa+C*10-48
if 255<uint32(l){c=b
goto a
}
r=int32(*_u8(a,uint32(d-1)))
if r==0{goto d
}
if r==46{goto d
}
if l!=0{C=l
d=d+1
D=r
goto q
}
c=b
goto a
c:goto p
r: *_u8(a,uint32(j)+1)=uint8(l)
ab=int32(*_u8(a,uint32(d-1)))
if ab!=46{c=b
goto a
}
ac=int32(*_u8(a,uint32(d)))
E=0
i=d
F=ac
s:ad=Fn18776(m,base.I32_extend8_s(F))
a=m.M
if ad==0{c=b
goto a
}
ae=int32(*_i8(a,uint32(i)))
n=ae+E*10-48
if 255<uint32(n){c=b
goto a
}
G=i+1
s=int32(*_u8(a,uint32(G)))
if s==0{goto e
}
if s==46{goto e
}
if n!=0{E=n
i=G
F=s
goto s
}
c=b
goto a
d:goto r
t: *_u8(a,uint32(j)+2)=uint8(n)
af=int32(*_u8(a,uint32(i+1)))
if af!=46{c=b
goto a
}
H=i+2
ag=int32(*_u8(a,uint32(H)))
I=0
J=ag
o=H
u:ah=Fn18776(m,base.I32_extend8_s(J))
a=m.M
if ah==0{c=b
goto a
}
ai=int32(*_i8(a,uint32(o)))
p=ai+I*10-48
if 255<uint32(p){c=b
goto a
}
K=o+1
t=int32(*_u8(a,uint32(K)))
if t==0{goto f
}
if t==46{goto f
}
if p!=0{I=p
J=t
o=K
goto u
}
c=b
goto a
e:goto t
v: *_u8(a,uint32(j)+3)=uint8(p)
aj=int32(*_u8(a,uint32(o+1)))
c=base.B2i32(aj==0)
goto a
f:goto v
j:am= *_i32(a,uint32(O<<2)+uint32(_consts[122]))
v=am
goto k
}
func Fn19824(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,t,k,b,d,u,v,w,e,x,y,l,z,n,o,A int32
var p,q,f,B,C,r,s,D,h,i,E,F,j,G,g int32
c=0
if l0==c{goto h
}
if l1==0{g=c
goto b
}
if l2&4==0{goto c
}
if l0==0{goto i
}
t= *_i32(a,uint32(l0))
k=t
j:if k<=0{goto c
}
b=c
k:d=0
if l0==d{e=d
goto d
}
if b<0{e=d
goto d
}
u= *_i32(a,uint32(l0))
if u<=b{e=d
goto d
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v+b<<2))
e=w
d:x=Fn19822(m,e,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto l
}
return 1
b:return g
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9124805,i,8470542)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=0
Fn17930(m,11,h,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=j
goto b
h:h=786690
i=193
goto e
c:if l2&8==0{goto f
}
o=Fn19899(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if o==0{goto f
}
return base.B2i32(0<o)
i:k= -1
goto j
a:return 0
l:l=b+1
if l0==0{goto m
}
z= *_i32(a,uint32(l0))
n=z
n:if l<n{b=l
goto k
}
goto c
m:n= -1
goto n
f:p=l2&1
if p!=0{goto o
}
g:f=1
B=Fn19443(m,l0,l1,int32(uint32(l2)>>(uint(f)%32))&f-f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{g=f
goto b
}
r=524303
s=226
if p==0{h=r
i=s
goto e
}
Fn20024(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=r
i=s
goto e
o:q= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l1)+112)=q+1
if base.B2i32(0<q)==0{g=c
goto b
}
goto g
goto g
}
func Fn20259(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,q,r,e,s,t,j,b,c,k,i,u,l,v,w int32
var x,y,z,A,n,B,f,o,C,g,p int32
var D,E int64
h=0
d= *_i32(a,uint32(l0)+76)
if d==h{goto c
}
q= *_i32(a,uint32(d)+20)
if q==0{goto f
}
c:e= *_i32(a,uint32(l0)+72)
if e==0{goto d
}
s= *_i32(a,uint32(e)+20)
if s==0{goto g
}
d:base.MemoryCopy(m,l1,l0,int32(88))
*_i32(a,uint32(l1)+56)=0
*_i64(a,uint32(l1)+48)=0
j=16
b=l1+j
c=l0+j
D= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=D
E= *_i64(a,uint32(c))
*_i64(a,uint32(b))=E
k= *_i32(a,uint32(b)+32)
if k!=0{l=k
goto e
}
i=Fn18029(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+32)=i
if i!=0{l=i
goto e
}
p=0
h:return base.B2i32(p!=0)
f:r= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=r+1
goto c
g:t= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=t+1
goto d
a:return 0
e:v= *_i32(a,uint32(c)+32)
w=Fn18048(m,l,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{g=h
goto b
}
y= *_i32(a,uint32(b)+40)
Fn18459(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c)+40)
n=Fn18460(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+40)=n
if n==0{g=h
goto b
}
f= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+36)=f
o=1
if f==0{g=o
goto b
}
C= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=C+1
g=o
b:p=g
goto h
}
func Fn20507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ar,d,as,e,G,H,I,h,i,v,J,K,at,L,au,b int32
var av,N,w,x,O,j,P,aw,ax,Q,k,R,S,y,z,T int32
var l,U,ay,V,az,n,W,X,Y,o,Z,aa,ab,A,B,f int32
var ac,ad,ae,g,af,aA,ag,aB,c,aC,p,C,D,ah,q,ai int32
var aD,aE,aj,r,ak,al,E,F,am,s,an,aF,ao,aG,t,ap int32
var aq,u,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP int64
ar=m.G0
d=ar-16
m.G0=d
as= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(d)+12)=as
if 1073741824<=uint32(l3){e=l0+32
G=l0+384
H=l0+256
I=l0+128
h=l1
i=l2
v=l3
for{J=1073741824
K=d+12
at=int32(*_u8(a,uint32(l0)+80))
L=1
au=m.G0
b=au-16
m.G0=b
av= *_i32(a,uint32(K))
N=av&7
if int32(uint32(at)>>(uint(L)%32))&L!=0{w=i
x=h
O=J
j=N
for{if j==0{aI= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=aI
Fn20499(m,b+8,I,H,G)
a=m.M
aJ= *_i64(a,uint32(b)+8)
*_i64(a,uint32(e))=aJ
}else{}
P=e+j
aw=int32(*_u8(a,uint32(P)))
ax=int32(*_u8(a,uint32(w)))
Q=aw^ax
*_u8(a,uint32(x))=uint8(Q)
*_u8(a,uint32(P))=uint8(Q)
k=1
R=(j+k)&7
S=O-k
if S!=0{w=w+k
x=x+k
O=S
j=R
continue
}
break
break
}
Y=R
}else{y=i
z=h
T=J
l=N
for{if l==0{aK= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=aK
Fn20499(m,b+8,I,H,G)
a=m.M
aL= *_i64(a,uint32(b)+8)
*_i64(a,uint32(e))=aL
}else{}
U=e+l
ay=int32(*_u8(a,uint32(U)))
V=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(U))=uint8(V)
az=V^ay
*_u8(a,uint32(z))=uint8(az)
n=1
W=(l+n)&7
X=T-n
if X!=0{y=y+n
z=z+n
T=X
l=W
continue
}
break
break
}
Y=W
}
*_i32(a,uint32(K))=Y
m.G0=b+16
o=1073741824
Z=h+o
aa=i+o
ab=v-o
if v<o{h=Z
i=aa
v=ab
continue
}
break
break
}
A=Z
B=aa
f=ab
}else{A=l1
B=l2
f=l3
}
if f!=0{ac=l0+128
ad=l0+256
ae=l0+384
g=l0+32
af=d+12
aA=int32(*_u8(a,uint32(l0)+80))
ag=1
aB=m.G0
c=aB-16
m.G0=c
aC= *_i32(a,uint32(af))
p=aC&7
if int32(uint32(aA)>>(uint(ag)%32))&ag!=0{if f==0{u=p
}else{C=B
D=A
ah=f
q=p
for{if q==0{aM= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=aM
Fn20499(m,c+8,ac,ad,ae)
a=m.M
aN= *_i64(a,uint32(c)+8)
*_i64(a,uint32(g))=aN
}else{}
ai=g+q
aD=int32(*_u8(a,uint32(ai)))
aE=int32(*_u8(a,uint32(C)))
aj=aD^aE
*_u8(a,uint32(D))=uint8(aj)
*_u8(a,uint32(ai))=uint8(aj)
r=1
ak=(q+r)&7
al=ah-r
if al!=0{C=C+r
D=D+r
ah=al
q=ak
continue
}
break
break
}
u=ak
}
}else{if f==0{u=p
}else{E=B
F=A
am=f
s=p
for{if s==0{aO= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=aO
Fn20499(m,c+8,ac,ad,ae)
a=m.M
aP= *_i64(a,uint32(c)+8)
*_i64(a,uint32(g))=aP
}else{}
an=g+s
aF=int32(*_u8(a,uint32(an)))
ao=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(an))=uint8(ao)
aG=ao^aF
*_u8(a,uint32(F))=uint8(aG)
t=1
ap=(s+t)&7
aq=am-t
if aq!=0{E=E+t
F=F+t
am=aq
s=ap
continue
}
break
break
}
u=ap
}
}
*_i32(a,uint32(af))=u
m.G0=c+16
}else{}
aH= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+108)=aH
m.G0=d+16
return 1
}
func Fn21016(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,b,o,e,p,q,r,s,h,t,f,u,i,j,k int32
var c,v,w,l,x,y,z,A,g int32
d=0
n=m.G0
b=n-16
m.G0=b
o= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=o
e=Fn20003(m,b+12,l1,d,d,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{g=d
goto b
}
q= *_i32(a,uint32(e))
if q!=116{goto e
}
f=Fn18580(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f==0{c=0
goto c
}
i=0
j= *_i32(a,uint32(f)+80)
*_i32(a,uint32(f)+80)=j+1
if i<j{goto f
}
k=i
g:c=k
c:Fn18570(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{g=d
goto b
}
w= *_i32(a,uint32(b)+12)
l=8
Fn18670(m,c+l,b+12,b+l,b+4)
a=m.M
x= *_i32(a,uint32(b)+12)
if x==0{goto d
}
y= *_i32(a,uint32(b)+8)
if y==0{goto d
}
z= *_i32(a,uint32(b)+4)
if z!=0{goto h
}
d:Fn18226(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
b:m.G0=b+16
return g
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133819,836,8481697)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
Fn17930(m,6,129,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
goto c
f:k=f
goto g
h: *_i32(a,uint32(l0))=w
g=c
goto b
}
func Fn21520(m*base.Module,l0 int32){a:=m.M
var f,g,h,i,j,k,l,n,b,o,p,c,q,r,d,s int32
var t,e,u,v int32
f= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+64)
h= *_i32(a,uint32(l0)+92)
Fn17981(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+96)
Fn18470(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+100)
Fn18829(m,l,9135325,1134)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+16)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+24)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+32)
if e!=0{goto i
}
b:base.MemoryFill(m,l0,int32(0),int32(104))
*_i32(a,uint32(l0)+64)=g
*_i32(a,uint32(l0)+56)=19
*_i64(a,uint32(l0)+48)=4294967297
*_i64(a,uint32(l0)+40)=34359738371
*_i32(a,uint32(l0)+4)=64
*_i32(a,uint32(l0)+88)=f
return
a:return
c:o= *_i32(a,uint32(l0)+12)
Fn18831(m,b,o,9135325,1137)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto d
e:q= *_i32(a,uint32(l0)+20)
Fn18831(m,c,q,9135325,1140)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto f
g:s= *_i32(a,uint32(l0)+28)
Fn18831(m,d,s,9135325,1143)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:u= *_i32(a,uint32(l0)+36)
Fn18831(m,e,u,9135325,1146)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn21805(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,n,J,h,K,o,L,N,b,t,u,v,O,P,i,e int32
var f,w,x,y,p,j,Q,g,z,A,B,R,S,q,r,C int32
var D,E,F,G,k,l,c,d,H,T,I int32
s= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(l0)+44)
h=Fn17281(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if h!=0{goto h
}
I=0
i:return I
b:return 0
h:if l2&4==0{b=1
goto d
}
o=0
if s==o{b=o
goto d
}
if n==0{b=o
goto d
}
L=Fn17771(m,s,n,h)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=base.B2i32(L==0)
d:if l2&3!=0{goto j
}
H=b
k:Fn17285(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
I=H
goto i
j:if l2&2==0{goto e
}
t= *_i32(a,uint32(l1)+12)
u= *_i32(a,uint32(l0)+12)
if u==0{goto e
}
if t==0{goto e
}
v=1
if b==0{goto l
}
O=Fn17772(m,n,u,t,h)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c=base.B2i32(O==0)
d=v
a:H=c&d
goto k
e:i=0
if l2&1==i{c=b
d=i
goto a
}
e= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(l0)+16)
if f==0{c=b
d=i
goto a
}
if e==0{c=b
d=i
goto a
}
w=1
if b==0{goto m
}
if e!=0{goto n
}
x=0
o:if x==0{goto p
}
p= *_i32(a,uint32(f)+12)
if p!=0{goto q
}
j=1
r:Q= *_i32(a,uint32(e)+12)
if p!=Q{k=j
goto c
}
g= *_i32(a,uint32(f)+4)
z= *_i32(a,uint32(e)+4)
if z<g{k=j
goto c
}
if p!=0{goto s
}
A= -1
t:if g<z{goto g
}
if g<=0{goto u
}
B=g<<2-4
R= *_i32(a,uint32(f))
S= *_i32(a,uint32(e))
q=B+R
r=S+B
C=g+1
v:D= *_i32(a,uint32(q))
E= *_i32(a,uint32(r))
if uint32(E)<uint32(D){k=j
goto c
}
if uint32(D)<uint32(E){goto g
}
F=4
G=C-1
if 2<=G{q=q-F
r=r-F
C=G
goto v
}
l=0
f:c=base.B2i32(l==0)
d=w
goto a
l:c=0
d=v
goto a
m:c=0
d=w
goto a
n:x=f
goto o
p:if f!=0{goto w
}
y=base.B2i32(e!=0)
x:l=y
goto f
w:y= -1
goto x
q:j= -1
goto r
c:l=k
goto f
s:A=1
goto t
g:k=A
goto c
u:l=0
goto f
}
func Fn21806(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,q,b,r,h,i,s,t,u,v,d,j,w,x,k,y int32
var z,c,l,A,B,f,n,o,C,D,e,E,p int32
g=0
if l1&135==g{goto e
}
q= *_i32(a,uint32(l0)+44)
b=Fn17281(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto f
}
p=g
g:return p
e:return 1
a:return 0
f:if l1&4==0{d=1
goto d
}
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+32)
if i&8192!=0{goto h
}
u=Fn17633(m,h,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=base.B2i32(u!=0)
d:if l1&2==0{c=d
goto b
}
if l2==1{goto i
}
k=0
if d==k{c=k
goto b
}
y=Fn17736(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=base.B2i32(y!=0)
b:if l1&1!=0{goto j
}
f=c
k:n=3
if l1&n!=n{e=f
goto c
}
o=0
if f==o{e=o
goto c
}
C=Fn17738(m,l0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=base.B2i32(C!=0)
c:Fn17285(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=e
goto g
h:s=Fn17632(m,h,int32(uint32(i)>>14)&1,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=base.B2i32(0<s)
goto d
i:j=0
if d==j{c=j
goto b
}
w=Fn17735(m,l0,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=base.B2i32(w!=0)
goto b
j:l=0
if c==l{e=l
goto c
}
A=Fn17737(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=base.B2i32(A!=0)
goto k
}
func Fn22098(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,j,b,k,d,l,n,o,h,p,q,r,i,s,t,u int32
var e,v,w,x,f,y,z,A,c int32
g=0
j=m.G0
b=j-544
m.G0=b
k= *_i32(a,uint32(l0+8))
d=Fn18081(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if uint32(l2-513)<=4294966786{goto d
}
if d<=0{goto e
}
t=Fn20601(m,b+16,b+12,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
e=0
v= *_i32(a,uint32(b)+12)
w=Fn20602(m,e,672,l0+20,b+16,v,e,e,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto c
}
f=0
y= *_i32(a,uint32(b)+12)
z=Fn20602(m,l0+32,672,f,b+16,y,f,f,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{c=1
goto b
}
c:c=0
b:m.G0=b+544
return c
a:return 0
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9119955,266,8411888)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
Fn17930(m,57,105,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c=g
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9119955,289,8411888)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,57,166,i,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=g
goto b
}
func Fn22696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,f,aE,dp,d,c,aF,s,aG,e,t,g,aH,aI,aJ int32
var aK,u,aL,aM,v,dq,aN,dr,aO,aP,w,aQ,aR,x,aS,aT int32
var aU,y,aV,aW,z,aX,aY,A,aZ,a0,h,a1,a2,a3,B,a4 int32
var a5,C,ds,a6,dt,a7,a8,D,a9,ba,E,bb,bc,bd,F,be int32
var bf,G,bg,bh,H,bi,bj,i,bk,bl,bm,I,bn,bo,J,du int32
var bp,dv,bq,br,K,bs,bt,L,bu,bv,bw,N,bx,by,O,bz int32
var bA,P,bB,bC,j,bD,bE,bF,Q,bG,bH,R,dw,bI,dx,bJ int32
var bK,S,bL,bM,T,bN,bO,bP,U,bQ,bR,V,bS,bT,W,bU int32
var bV,k,bW,bX,bY,X,bZ,b0,Y,dy,b1,dz,b2,b3,Z,b4 int32
var b5,aa,b6,b7,b8,ab,b9,ca,ac,cb,cc,ad,cd,ce,l,cf int32
var cg,ch,ae,ci,cj,af,dA,ck,dB,cl,cm,ag,cn,co,ah,cp int32
var cq,cr,ai,cs,ct,aj,cu,cv,ak,cw,cx,n,cy,cz,cA,al int32
var cB,cC,am,dC,cD,dD,cE,cF,an,cG,cH,ao,cI,cJ,cK,ap int32
var cL,cM,aq,cN,cO,ar,cP,cQ,o,cR,cS,cT,as,cU,cV,at int32
var dE,cW,dF,cX,cY,au,cZ,c0,av,c1,c2,c3,aw,c4,c5,ax int32
var c6,c7,ay,c8,c9,p,da,db,dc,az,dd,de,df,dG,dH,dg int32
var dh,aA,di,dj,dk,dl,dm,aB,aC,dn,q,aD,do int32
r= *_i32(a,uint32(l0)+68)
if uint32(r)<=uint32(l3){b=l0+128
f=0
for{aE=f+l1
dp=m.G0
d=16
c=dp-d
m.G0=c
aF=f+l2
s= *_i32(a,uint32(aF))
aG= -16711936
e=8
*_i32(a,uint32(c)+8)=int32(uint32((s^base.I32_rotr(s,d))&aG)>>(uint(e)%32))^base.I32_rotr(s,e)
t= *_i32(a,uint32(aF)+4)
*_i32(a,uint32(c)+12)=int32(uint32((t^base.I32_rotr(t,d))&aG)>>(uint(e)%32))^base.I32_rotr(t,e)
g=c+e
aH= *_i32(a,uint32(g)+4)
aI= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(g))
aK=int32(uint32(aJ)>>(uint(d)%32))
u=aI*aK
if u!=0{aL=16
aM=u&65535-int32(uint32(u)>>(uint(aL)%32))
v=aM-int32(uint32(aM)>>(uint(aL)%32))
}else{v=1-(aK+aI)
}
dq= *_i32(a,uint32(b)+8)
aN=dq+int32(uint32(aH)>>(uint(d)%32))
dr= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(b)+12)
aP=aH&65535
w=aO*aP
if w!=0{aQ=16
aR=w&65535-int32(uint32(w)>>(uint(aQ)%32))
x=aR-int32(uint32(aR)>>(uint(aQ)%32))
}else{x=1-(aO+aP)
}
aS=dr+aJ
aT= *_i32(a,uint32(b)+16)
aU=(v^aN)&65535
y=aT*aU
if y!=0{aV=16
aW=y&65535-int32(uint32(y)>>(uint(aV)%32))
z=aW-int32(uint32(aW)>>(uint(aV)%32))
}else{z=1-(aT+aU)
}
aX=(x^aS+z)&65535
aY= *_i32(a,uint32(b)+20)
A=aX*aY
if A!=0{aZ=16
a0=A&65535-int32(uint32(A)>>(uint(aZ)%32))
h=a0-int32(uint32(a0)>>(uint(aZ)%32))
}else{h=1-(aX+aY)
}
a1=h+z
a2=(h^v)&65535
a3= *_i32(a,uint32(b)+24)
B=a2*a3
if B!=0{a4=16
a5=B&65535-int32(uint32(B)>>(uint(a4)%32))
C=a5-int32(uint32(a5)>>(uint(a4)%32))
}else{C=1-(a2+a3)
}
ds= *_i32(a,uint32(b)+32)
a6=ds+(a1^aS)
dt= *_i32(a,uint32(b)+28)
a7= *_i32(a,uint32(b)+36)
a8=(a1^x)&65535
D=a7*a8
if D!=0{a9=16
ba=D&65535-int32(uint32(D)>>(uint(a9)%32))
E=ba-int32(uint32(ba)>>(uint(a9)%32))
}else{E=1-(a7+a8)
}
bb=h^aN+dt
bc= *_i32(a,uint32(b)+40)
bd=(C^a6)&65535
F=bc*bd
if F!=0{be=16
bf=F&65535-int32(uint32(F)>>(uint(be)%32))
G=bf-int32(uint32(bf)>>(uint(be)%32))
}else{G=1-(bc+bd)
}
bg=(E^bb+G)&65535
bh= *_i32(a,uint32(b)+44)
H=bg*bh
if H!=0{bi=16
bj=H&65535-int32(uint32(H)>>(uint(bi)%32))
i=bj-int32(uint32(bj)>>(uint(bi)%32))
}else{i=1-(bg+bh)
}
bk=i+G
bl=(i^C)&65535
bm= *_i32(a,uint32(b)+48)
I=bl*bm
if I!=0{bn=16
bo=I&65535-int32(uint32(I)>>(uint(bn)%32))
J=bo-int32(uint32(bo)>>(uint(bn)%32))
}else{J=1-(bl+bm)
}
du= *_i32(a,uint32(b)+56)
bp=du+(bk^bb)
dv= *_i32(a,uint32(b)+52)
bq= *_i32(a,uint32(b)+60)
br=(bk^E)&65535
K=bq*br
if K!=0{bs=16
bt=K&65535-int32(uint32(K)>>(uint(bs)%32))
L=bt-int32(uint32(bt)>>(uint(bs)%32))
}else{L=1-(bq+br)
}
bu=i^a6+dv
bv= *_i32(a,uint32(b)+64)
bw=(J^bp)&65535
N=bv*bw
if N!=0{bx=16
by=N&65535-int32(uint32(N)>>(uint(bx)%32))
O=by-int32(uint32(by)>>(uint(bx)%32))
}else{O=1-(bv+bw)
}
bz=(L^bu+O)&65535
bA= *_i32(a,uint32(b)+68)
P=bz*bA
if P!=0{bB=16
bC=P&65535-int32(uint32(P)>>(uint(bB)%32))
j=bC-int32(uint32(bC)>>(uint(bB)%32))
}else{j=1-(bz+bA)
}
bD=j+O
bE=(j^J)&65535
bF= *_i32(a,uint32(b)+72)
Q=bE*bF
if Q!=0{bG=16
bH=Q&65535-int32(uint32(Q)>>(uint(bG)%32))
R=bH-int32(uint32(bH)>>(uint(bG)%32))
}else{R=1-(bE+bF)
}
dw= *_i32(a,uint32(b)+80)
bI=dw+(bD^bu)
dx= *_i32(a,uint32(b)+76)
bJ= *_i32(a,uint32(b)+84)
bK=(bD^L)&65535
S=bJ*bK
if S!=0{bL=16
bM=S&65535-int32(uint32(S)>>(uint(bL)%32))
T=bM-int32(uint32(bM)>>(uint(bL)%32))
}else{T=1-(bJ+bK)
}
bN=j^bp+dx
bO= *_i32(a,uint32(b)+88)
bP=(R^bI)&65535
U=bO*bP
if U!=0{bQ=16
bR=U&65535-int32(uint32(U)>>(uint(bQ)%32))
V=bR-int32(uint32(bR)>>(uint(bQ)%32))
}else{V=1-(bO+bP)
}
bS=(T^bN+V)&65535
bT= *_i32(a,uint32(b)+92)
W=bS*bT
if W!=0{bU=16
bV=W&65535-int32(uint32(W)>>(uint(bU)%32))
k=bV-int32(uint32(bV)>>(uint(bU)%32))
}else{k=1-(bS+bT)
}
bW=k+V
bX=(k^R)&65535
bY= *_i32(a,uint32(b)+96)
X=bX*bY
if X!=0{bZ=16
b0=X&65535-int32(uint32(X)>>(uint(bZ)%32))
Y=b0-int32(uint32(b0)>>(uint(bZ)%32))
}else{Y=1-(bX+bY)
}
dy= *_i32(a,uint32(b)+104)
b1=dy+(bW^bN)
dz= *_i32(a,uint32(b)+100)
b2= *_i32(a,uint32(b)+108)
b3=(bW^T)&65535
Z=b2*b3
if Z!=0{b4=16
b5=Z&65535-int32(uint32(Z)>>(uint(b4)%32))
aa=b5-int32(uint32(b5)>>(uint(b4)%32))
}else{aa=1-(b2+b3)
}
b6=k^bI+dz
b7= *_i32(a,uint32(b)+112)
b8=(Y^b1)&65535
ab=b7*b8
if ab!=0{b9=16
ca=ab&65535-int32(uint32(ab)>>(uint(b9)%32))
ac=ca-int32(uint32(ca)>>(uint(b9)%32))
}else{ac=1-(b7+b8)
}
cb=(aa^b6+ac)&65535
cc= *_i32(a,uint32(b)+116)
ad=cb*cc
if ad!=0{cd=16
ce=ad&65535-int32(uint32(ad)>>(uint(cd)%32))
l=ce-int32(uint32(ce)>>(uint(cd)%32))
}else{l=1-(cb+cc)
}
cf=l+ac
cg=(l^Y)&65535
ch= *_i32(a,uint32(b)+120)
ae=cg*ch
if ae!=0{ci=16
cj=ae&65535-int32(uint32(ae)>>(uint(ci)%32))
af=cj-int32(uint32(cj)>>(uint(ci)%32))
}else{af=1-(cg+ch)
}
dA= *_i32(a,uint32(b)+128)
ck=dA+(cf^b6)
dB= *_i32(a,uint32(b)+124)
cl= *_i32(a,uint32(b)+132)
cm=(cf^aa)&65535
ag=cl*cm
if ag!=0{cn=16
co=ag&65535-int32(uint32(ag)>>(uint(cn)%32))
ah=co-int32(uint32(co)>>(uint(cn)%32))
}else{ah=1-(cl+cm)
}
cp=l^b1+dB
cq= *_i32(a,uint32(b)+136)
cr=(af^ck)&65535
ai=cq*cr
if ai!=0{cs=16
ct=ai&65535-int32(uint32(ai)>>(uint(cs)%32))
aj=ct-int32(uint32(ct)>>(uint(cs)%32))
}else{aj=1-(cq+cr)
}
cu=(ah^cp+aj)&65535
cv= *_i32(a,uint32(b)+140)
ak=cu*cv
if ak!=0{cw=16
cx=ak&65535-int32(uint32(ak)>>(uint(cw)%32))
n=cx-int32(uint32(cx)>>(uint(cw)%32))
}else{n=1-(cu+cv)
}
cy=n+aj
cz=(n^af)&65535
cA= *_i32(a,uint32(b)+144)
al=cz*cA
if al!=0{cB=16
cC=al&65535-int32(uint32(al)>>(uint(cB)%32))
am=cC-int32(uint32(cC)>>(uint(cB)%32))
}else{am=1-(cz+cA)
}
dC= *_i32(a,uint32(b)+152)
cD=dC+(cy^cp)
dD= *_i32(a,uint32(b)+148)
cE= *_i32(a,uint32(b)+156)
cF=(cy^ah)&65535
an=cE*cF
if an!=0{cG=16
cH=an&65535-int32(uint32(an)>>(uint(cG)%32))
ao=cH-int32(uint32(cH)>>(uint(cG)%32))
}else{ao=1-(cE+cF)
}
cI=n^ck+dD
cJ= *_i32(a,uint32(b)+160)
cK=(am^cD)&65535
ap=cJ*cK
if ap!=0{cL=16
cM=ap&65535-int32(uint32(ap)>>(uint(cL)%32))
aq=cM-int32(uint32(cM)>>(uint(cL)%32))
}else{aq=1-(cJ+cK)
}
cN=(ao^cI+aq)&65535
cO= *_i32(a,uint32(b)+164)
ar=cN*cO
if ar!=0{cP=16
cQ=ar&65535-int32(uint32(ar)>>(uint(cP)%32))
o=cQ-int32(uint32(cQ)>>(uint(cP)%32))
}else{o=1-(cN+cO)
}
cR=o+aq
cS=(o^am)&65535
cT= *_i32(a,uint32(b)+168)
as=cS*cT
if as!=0{cU=16
cV=as&65535-int32(uint32(as)>>(uint(cU)%32))
at=cV-int32(uint32(cV)>>(uint(cU)%32))
}else{at=1-(cS+cT)
}
dE= *_i32(a,uint32(b)+176)
cW=dE+(cR^cI)
dF= *_i32(a,uint32(b)+172)
cX= *_i32(a,uint32(b)+180)
cY=(cR^ao)&65535
au=cX*cY
if au!=0{cZ=16
c0=au&65535-int32(uint32(au)>>(uint(cZ)%32))
av=c0-int32(uint32(c0)>>(uint(cZ)%32))
}else{av=1-(cX+cY)
}
c1=o^cD+dF
c2= *_i32(a,uint32(b)+184)
c3=(at^cW)&65535
aw=c2*c3
if aw!=0{c4=16
c5=aw&65535-int32(uint32(aw)>>(uint(c4)%32))
ax=c5-int32(uint32(c5)>>(uint(c4)%32))
}else{ax=1-(c2+c3)
}
c6=(av^c1+ax)&65535
c7= *_i32(a,uint32(b)+188)
ay=c6*c7
if ay!=0{c8=16
c9=ay&65535-int32(uint32(ay)>>(uint(c8)%32))
p=c9-int32(uint32(c9)>>(uint(c8)%32))
}else{p=1-(c6+c7)
}
da=p+ax
db=(p^at)&65535
dc= *_i32(a,uint32(b)+192)
az=db*dc
if az!=0{dd=16
de=az&65535-int32(uint32(az)>>(uint(dd)%32))
df=de-int32(uint32(de)>>(uint(dd)%32))
}else{df=1-(db+dc)
}
dG= *_i32(a,uint32(b)+200)
dH= *_i32(a,uint32(b)+196)
dg= *_i32(a,uint32(b)+204)
dh=(da^av)&65535
aA=dg*dh
if aA!=0{di=16
dj=aA&65535-int32(uint32(aA)>>(uint(di)%32))
dk=dj-int32(uint32(dj)>>(uint(di)%32))
}else{dk=1-(dh+dg)
}
dl=65535
dm=16
*_i32(a,uint32(g)+4)=dk&dl|(dG+(p^cW))<<(uint(dm)%32)
*_i32(a,uint32(g))=(dH+(da^c1))&dl|df<<(uint(dm)%32)
aB= *_i32(a,uint32(c)+8)
aC=16
dn= -16711936
q=8
*_i32(a,uint32(aE))=int32(uint32((aB^base.I32_rotr(aB,aC))&dn)>>(uint(q)%32))^base.I32_rotr(aB,q)
aD= *_i32(a,uint32(c)+12)
*_i32(a,uint32(aE)+4)=int32(uint32((aD^base.I32_rotr(aD,aC))&dn)>>(uint(q)%32))^base.I32_rotr(aD,q)
m.G0=c+aC
do=f+r
if uint32(do)<=uint32(l3-r){f=do
continue
}
break
break
}
}else{}
return 1
}
func Fn22947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,c,l,b,i,n,o,p,q,r,s,d,t,u,j int32
var e,k,v,w,x,y,f int32
g=0
h=int32(*_u8(a,uint32(l0)+8))
if h==g{f=g
goto d
}
c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+4)=l
if h==2{goto f
}
g:Fn22963(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
d:return f
f:b= *_i32(a,uint32(c))
i= *_i32(a,uint32(b)+44)
if i!=0{e=i
goto b
}
n= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=n+1
o=int32(*_u8(a,uint32(b)+17))
if o!=2{goto c
}
p=int32(*_u8(a,uint32(b)+4))
if p==0{goto c
}
q=int32(*_u8(a,uint32(b)+5))
if q!=1{goto c
}
r=1
*_u8(a,uint32(b)+17)=uint8(r)
e:k=1
*_u8(a,uint32(c)+20)=uint8(k)
v= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=v-k
w= *_i32(a,uint32(c)+64)
Fn22962(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+64)=0
goto g
b:if l1!=0{goto e
}
if e!=0{f=e
goto d
}
goto e
c:s=int32(*_u8(a,uint32(b)+20))
d=Fn22959(m,b,s,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
switch d&255-10{case 0,3:default:e=d
goto b
}
u=6
*_u8(a,uint32(b)+17)=uint8(u)
*_i32(a,uint32(b)+44)=d
if d!=0{goto h
}
j=15574
i: *_i32(a,uint32(b)+220)=j
e=d
goto b
a:return 0
h:j=15573
goto i
}
func Fn22972(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,d,x int32
_,_=r,t
c= *_i32(a,uint32(l0)+492)
if c!=0{goto d
}
e:x=0
*_u8(a,uint32(l0)+93)=uint8(x)
*_i64(a,uint32(l0)+504)=0
return
d:b=c
f:e= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+492)=e
f= *_i32(a,uint32(l0)+356)
if uint32(f)<=uint32(b){goto b
}
g= *_i32(a,uint32(l0)+348)
if uint32(g)<=uint32(b){goto g
}
i= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(i){goto b
}
j= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=j
*_i32(a,uint32(l0)+336)=b
a:d= *_i32(a,uint32(l0)+492)
if d!=0{b=d
goto f
}
goto e
b:k= *_i32(a,uint32(l0)+528)
if k!=0{goto h
}
n= *(*int32)(unsafe.Add(a,_consts[123]))
if n!=0{goto i
}
j:v= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
goto a
g:h= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=h
*_i32(a,uint32(l0)+344)=b
goto a
h:Fn22852(m,l0,b)
a=m.M
l=m.ExcPending
if l==0{goto a
}
c:return
i:o= *(*int32)(unsafe.Add(a,_consts[125]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=u-1
goto j
}
func Fn23127(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var r,s,t,b,d,u,v,e,w,c,f,g,h,i,j,x int32
var y,z,k,l,A,n int32
var o,p,B,q int64
r=m.G0
s=m.G4
if r-s<65536{goto b
}
t=m.G0
b=t-32
m.G0=b
d= *_i32(a,uint32(l0)+40)
if 0<d{goto c
}
q=l1
d:u= *_i32(a,uint32(l0)+12)
e:v= *(*int32)(unsafe.Add(a,_consts[128]))
e=m.T0[v].(func(*base.Module,int32,int64)int32)(m,u,q)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<=e{goto f
}
if c==27{goto e
}
f:if e==0{goto g
}
*_i32(a,uint32(l0)+20)=c
f= *_i32(a,uint32(l0)+32)
g= *(*int32)(unsafe.Add(a,_consts[129]))
if g==0{goto h
}
i=g
i:if uint32(c)<=76{goto j
}
j=0
k:x=int32(*_u16(a,uint32(j<<1)+uint32(_consts[130])))
y= *_i32(a,uint32(i)+20)
z=Fn37851(m,x+26781896,y)
a=m.M
*_i32(a,uint32(b+16))=z
if f!=0{goto l
}
k=9844351
m: *_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=8897231
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=44176
l=1546
Fn22847(m,l,8633691,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=l
n:m.G0=b+32
return n
b:base.Wasm_trap_unreachable()
for{}
c:o=base.I64_extend_i32_u(d)
p=l1+o-1
B=base.I64_rem_s(p,o)
q=p-B
goto d
a:return 0
g:n=0
goto n
h:h=28255024
*(*int32)(unsafe.Add(a,_consts[129]))=h
i=h
goto i
j:j=c
goto k
l:k=f
goto m
}
func Fn23226(m*base.Module,l0 int32)int32{a:=m.M
var d,b,h,p,c,i,e,j,k,q,l,r,f,n,o,s int32
var t,u,v,w,x,g,y,z,A int32
var B,C,D int64
d=0
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+24)
if d<h{goto a
}
b:s= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+104)=s
t= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+108)=t
u= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+88)=u
v= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+20)=v
w= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+96)=w
x= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+24)=x
g= *_i32(a,uint32(b))
B= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(g)+40)=B
C= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+40)=C
D= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(g)+104)=D
Fn23228(m,g,b+228,-1,0)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+228)=z
*_i32(a,uint32(l0)+40)=0
A= *_i32(a,uint32(l0)+48)
return A
a:p= *_i32(a,uint32(b)+96)
c=d
i=h
e=p
j=d
d:k= *_i32(a,uint32(c+e))
if k!=0{goto e
}
f=i
n=e
f:o=j+1
if o<f{c=c+4
i=f
e=n
j=o
goto d
}
goto b
e:Fn23227(m,b,k)
a=m.M
q=m.ExcPending
if q==0{l= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l+c))=0
r= *_i32(a,uint32(b)+24)
f=r
n=l
goto f
}
c:return 0
}
func Fn23279(m*base.Module,l0 int32)int64{a:=m.M
var j,v,k,w,c,b,l,x,n,y,z,A,e,o,f,p int32
var B,q int32
var g,r,C,d,D,E,F,h,s,t,G,u,i int64
j=0
v=int32(*_u8(a,uint32(l0)))
if v!=0{goto b
}
k= *_i32(a,uint32(l0)+116)
w=int32(*_u8(a,uint32(k)+8))
if w==0{goto c
}
g=int64(*_u16(a,uint32(k)+24))
c=int32(*_i8(a,uint32(l0)+68))
if c<=0{i=g
goto a
}
if 4<=uint32(c){goto d
}
s=g
o=j
e:f=o<<2+l0+120
t=s
p=c&3
f:B= *_i32(a,uint32(f))
G=int64(*_u16(a,uint32(B)+24))
u=(G+1)*t
q=p-1
if q!=0{f=f+4
t=u
p=q
goto f
}
i=u
a:return i
b:return 0
c:return-1
d:b=l0+132
r=g
l=j
g:x= *_i32(a,uint32(b))
C=int64(*_u16(a,uint32(x)+24))
d=1
n=4
y= *_i32(a,uint32(b-n))
D=int64(*_u16(a,uint32(y)+24))
z= *_i32(a,uint32(b-8))
E=int64(*_u16(a,uint32(z)+24))
A= *_i32(a,uint32(b-12))
F=int64(*_u16(a,uint32(A)+24))
h=(C+d)*((D+d)*((E+d)*((F+d)*r)))
e=l+n
if c&124!=e{b=b+16
r=h
l=e
goto g
}
if c&3==0{i=h
goto a
}
s=h
o=e
goto e
}
func Fn23371(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,c,z int32
_,_=t,v
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
Fn23372(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+36)
if b==0{goto c
}
h= *_i32(a,uint32(b)+356)
if uint32(h)<=uint32(l0){goto d
}
i= *_i32(a,uint32(b)+348)
if uint32(i)<=uint32(l0){goto f
}
k= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(k){goto d
}
l= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=l
*_i32(a,uint32(b)+336)=l0
c=0
b:z=m.G0
m.G0=z+32
return c
e:base.Wasm_trap_unreachable()
for{}
a:return 0
c:p= *(*int32)(unsafe.Add(a,_consts[123]))
if p!=0{goto g
}
h:x= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
goto b
d:n= *_i32(a,uint32(b)+528)
if n==0{goto c
}
Fn22852(m,b,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
goto b
f:j= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=j
*_i32(a,uint32(b)+344)=l0
c=0
goto b
g:q= *(*int32)(unsafe.Add(a,_consts[125]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=w-1
goto h
}
func Fn23387(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,l,E,n,h,o,i,p,F,j,b,c,q,G,H,e int32
var r,s,I,J,K,L,N,O,t,u,v,P,Q,R,S,d int32
var k,f,T,w,x,y,z,U,A,V,W,X,Y,B,Z,C int32
var aa,ab,ac,ad,D int32
_,_=W,ab
g= *_i32(a,uint32(l0)+12)
l=Fn23375(m,l0,0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
n=int32(*_u8(a,uint32(l0)+35))
if n!=0{goto f
}
if l<=0{goto f
}
h=l-1
h:o=1
i=h+o
p=int32(*_u8(a,uint32(h+g+o)))
F=int32(*_u8(a,uint32(p)+uint32(_consts[131])))
if F!=0{h=i
goto h
}
if p==0{goto i
}
j=i+g
b=0
b:c=j+b
q=int32(*_u8(a,uint32(c)))
switch q-9{case 0,1,2,3,4,23:goto j
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto a
case 38:goto k
default:}
switch q-194{case 0:goto l
default:case 31:goto m
case 32:goto n
case 33:goto o
case 45:goto p
}
a:z=b+i
U=int32(*_u8(a,uint32(z+g)))
if U!=0{goto q
}
Y=1
*_u8(a,uint32(l0)+37)=uint8(Y)
B=0
if B<z{D=B
goto r
}
f:if l1==0{goto d
}
if n!=0{goto s
}
C=1
*_i32(a,uint32(l1)+20)=C
aa= *_i32(a,uint32(l1))
ab=Fn22917(m,aa,9243949,-1,C,-1)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
d:Fn23377(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
D=1
r:return D
c:return 0
i:return 0
t:d=b+2
u:k=j+d
f=int32(*_u8(a,uint32(k)))
if f!=226{goto v
}
T=int32(*_u8(a,uint32(k+1)))
if T!=128{goto e
}
w=int32(*_u8(a,uint32(k+2)))
if w&254==168{goto w
}
e:d=d+1
goto u
l:S=int32(*_u8(a,uint32(c+1)))
if S!=160{goto a
}
b=b+2
goto b
m:Q=int32(*_u8(a,uint32(c+1)))
if Q!=154{goto a
}
R=int32(*_u8(a,uint32(c+2)))
if R!=128{goto a
}
b=b+3
goto b
n:O=int32(*_u8(a,uint32(c+1)))
switch O-128{case 0:goto x
case 1:goto y
default:goto a
}
o:L=int32(*_u8(a,uint32(c+1)))
if L!=128{goto a
}
N=int32(*_u8(a,uint32(c+2)))
if N!=128{goto a
}
b=b+3
goto b
p:J=int32(*_u8(a,uint32(c+1)))
if J!=187{goto a
}
K=int32(*_u8(a,uint32(c+2)))
if K!=191{goto a
}
b=b+3
goto b
k:G=int32(*_u8(a,uint32(c+1)))
switch G-42{case 0:goto z
default:goto a
case 5:goto t
}
j:b=b+1
goto b
z:H=int32(*_u8(a,uint32(c+2)))
if H==0{goto a
}
e=b+4
A:r=j+e
s=int32(*_u8(a,uint32(r-1)))
if s!=47{goto B
}
I=int32(*_u8(a,uint32(r-2)))
if I==42{b=e
goto b
}
C:e=e+1
goto A
B:if s==0{goto a
}
goto C
y:P=int32(*_u8(a,uint32(c+2)))
if P!=159{goto a
}
b=b+3
goto b
x:t=int32(*_u8(a,uint32(c+2)))
if 0<=base.I32_extend8_s(t){goto a
}
u=t&255
if 139<=uint32(u){goto D
}
E:b=b+3
goto b
D:v=u-168
if 7<uint32(v){goto a
}
if int32(1)<<(uint(v)%32)&131==0{goto a
}
goto E
g:b=x+base.B2i32(y!=0)
goto b
w:x=d+2
y=w
goto g
v:if 13<uint32(f){goto e
}
if int32(1)<<(uint(f)%32)&9217==0{goto e
}
x=d
y=f
goto g
q:if l1==0{goto d
}
A=1
*_i32(a,uint32(l1)+20)=A
V= *_i32(a,uint32(l1))
W=Fn22917(m,V,9243949,-1,A,-1)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
goto d
s:Fn22993(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
goto d
goto d
}
func Fn23686(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,c,l,n,o,f,p,q,d,r,g,s,t,u,v int32
var h,w,x,i,j,e int32
k=m.G0
b=k-48
m.G0=b
c= *_i32(a,uint32(l0))
l=int32(*_u8(a,uint32(c)+181))
if l!=0{e=0
goto b
}
n= *_i32(a,uint32(c)+368)
o= *_i32(a,uint32(c)+16)
f= *_i32(a,uint32(o+l3<<4))
p= *_i32(a,uint32(l0)+260)
q= *_i32(a,uint32(c)+364)
d=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,n,20,l1,l2,f,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==1{goto d
}
if d&-3==0{e=d
goto b
}
Fn22913(m,l0,8720278,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=d
j=1
e: *_i32(a,uint32(l0)+12)=j
e=i
b:m.G0=b+48
return e
a:return 0
d: *_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=l1
g=Fn22877(m,8610122,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l3==0{goto f
}
c: *_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=f
u=Fn22877(m,8391964,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=u
g: *_i32(a,uint32(b))=h
Fn22913(m,l0,9035594,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=1
j=23
goto e
f:t= *_i32(a,uint32(c)+20)
if t<3{h=g
goto g
}
goto c
goto c
}
func Fn23763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,n,d,b,o,p,q,r,s,t,f,u,v,w,x,y int32
var z,A,B,C,D,g,h,c int32
var i,E,j,k,l int64
e= *_i32(a,uint32(l0))
if e==0{c=l0
goto b
}
n=int32(*_u8(a,uint32(l1)+16))
d=l0
b=e
e:o=int32(*_u8(a,uint32(b)+16))
if o!=n{goto a
}
p=int32(*_u8(a,uint32(b)+17))
q=int32(*_u8(a,uint32(l1)+17))
if p!=q{goto a
}
r=int32(*_u8(a,uint32(b)+41))
if r&64==0{goto d
}
s=int32(*_u16(a,uint32(l1)+46))
if s!=0{goto d
}
t= *_i32(a,uint32(l1)+40)
f=513
if t&f!=f{goto d
}
i= *_i64(a,uint32(l1))
E= *_i64(a,uint32(b))
if i&E==i{c=d
goto b
}
d:j= *_i64(a,uint32(l1))
k= *_i64(a,uint32(b))
l=j&k
if l!=k{goto c
}
u=int32(*_i16(a,uint32(b)+18))
v=int32(*_i16(a,uint32(l1)+18))
if v<u{goto c
}
w=int32(*_i16(a,uint32(b)+20))
x=int32(*_i16(a,uint32(l1)+20))
if x<w{goto c
}
y=int32(*_i16(a,uint32(b)+22))
z=int32(*_i16(a,uint32(l1)+22))
if z<y{goto c
}
return 0
b:return c
f:c=g
goto b
a:g=b+56
h= *_i32(a,uint32(b)+56)
if h!=0{d=g
b=h
goto e
}
goto f
c:if j!=l{goto a
}
A=int32(*_i16(a,uint32(b)+20))
B=int32(*_i16(a,uint32(l1)+20))
if A<B{goto a
}
C=int32(*_i16(a,uint32(b)+22))
D=int32(*_i16(a,uint32(l1)+22))
if D<=C{c=d
goto b
}
goto a
goto a
}
func Fn23974(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,j,k,g,l,n,o,d,h,p,q,r,s,f,t int32
var e,u,v,w,x int32
var y,z,i int64
_=q
b= *_i32(a,uint32(l2))
c=int32(*_u16(a,uint32(b)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(c))%64)&281474976776193==0{goto c
}
if c&2==0{goto d
}
j=int32(*_u8(a,uint32(b)+18))
if j!=1{goto d
}
k= *_i32(a,uint32(b)+12)
d=k
b:if 1<d{goto e
}
c:h=1
*_i32(a,uint32(l0)+20)=h
p= *_i32(a,uint32(l0))
q=Fn22917(m,p,9555586,-1,h,-1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
e:s= *_i32(a,uint32(l2))
f=Fn22979(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f!=0{goto f
}
Fn22993(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
d:if c&16!=0{goto g
}
if c&1!=0{goto c
}
n=Fn22983(m,b,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
goto b
g:g= *_i32(a,uint32(b)+12)
if c&1024==0{d=g
goto b
}
l= *_i32(a,uint32(b))
d=l+g
goto b
a:return
f:y=int64(*_u8(a,uint32(f)+1))
z=int64(*_u8(a,uint32(f)))
i=y|z<<8
e= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(e)+17))
if u&144==0{w=4
*_u16(a,uint32(e)+16)=uint16(w)
*_i64(a,uint32(e))=i
return
}
Fn22916(m,e,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
}
func Fn24020(m*base.Module,l0 int32)int32{a:=m.M
var e,l,b,c,n,f,g,h,o,p,q,i,r,s,t,j int32
var u,v,k,w,x,y,d int32
var z,A int64
e=0
l=m.G0
b=l-48
m.G0=b
*_i32(a,uint32(l0)+8)=e
c= *_i32(a,uint32(l0))
n= *_i32(a,uint32(c))
f= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+44)=g
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b)+32)=f
h=Fn23985(m,n,e,9359909,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{d=h
goto b
}
p= *_i32(a,uint32(c)+56)
if p!=0{goto d
}
e:s= *_i32(a,uint32(c)+36)
if s==3{goto f
}
c:v= *_i32(a,uint32(l0)+4)
k=Fn24054(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k!=0{d=k
goto b
}
x=Fn24034(m,l0,8742621,0,4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
b:m.G0=b+48
return d
a:return 0
d:q= *_i32(a,uint32(c))
z= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+16)=z
i=Fn23985(m,q,0,9360292,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i!=0{d=i
goto b
}
goto e
f:t= *_i32(a,uint32(c))
A= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b))=A
j=Fn23985(m,t,0,9359997,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j!=0{d=j
goto b
}
goto c
goto c
}
func Fn24057(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var c,f,l,y int64
var z,A,n,R,B,S,T,U,o,V,W,C,D,b,E,X int32
var Y,Z,g,h,p,i,aa,q,r,ab,ac,F,G,e,s,j int32
var H,ad,I,J,ae,af,ag,K,k,L,N,t,u,O,ah,v int32
var P,w,d,ai,aj,ak,al,am,an,ao,ap,Q,x,aq int32
c=l2
z= *_i32(a,uint32(l1)+4)
A=z+9
n= *_i32(a,uint32(l1)+8)
if uint32(A)<=uint32(n){goto d
}
if n!=0{goto e
}
B=64
f:f=base.I64_extend_i32_s(B)
g:if uint64(f)<uint64(base.I64_extend_i32_u(A)){f=f<<1
goto g
}
S= *_i32(a,uint32(l1))
T=Fn22857(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto b
}
o=Fn22861(m,S,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if o==0{goto b
}
*_i32(a,uint32(l1))=o
*_u32(a,uint32(l1)+8)=uint32(f)
W= *_i32(a,uint32(l1)+4)
C=o
D=W
h:b=C+D
if uint64(c)<=127{goto i
}
if uint64(c)<=16383{goto j
}
if uint64(c)<=72057594037927935{goto k
}
*_u8(a,uint32(b)+8)=uint8(c)
w=base.I32_wrap_i64(c)
d=128
ai=int32(uint32(w)>>8)|d
*_u8(a,uint32(b)+7)=uint8(ai)
aj=int32(uint32(w)>>15)|d
*_u8(a,uint32(b)+6)=uint8(aj)
ak=int32(uint32(w)>>22)|d
*_u8(a,uint32(b)+5)=uint8(ak)
al=base.I32_wrap_i64(int64(uint64(c)>>29))|d
*_u8(a,uint32(b)+4)=uint8(al)
am=base.I32_wrap_i64(int64(uint64(c)>>36))|d
*_u8(a,uint32(b)+3)=uint8(am)
an=base.I32_wrap_i64(int64(uint64(c)>>43))|d
*_u8(a,uint32(b)+2)=uint8(an)
ao=base.I32_wrap_i64(int64(uint64(c)>>50))|d
*_u8(a,uint32(b)+1)=uint8(ao)
ap=base.I32_wrap_i64(int64(uint64(c)>>57))|d
*_u8(a,uint32(b))=uint8(ap)
Q=9
l:x=Q
c:aq= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=x+aq
return
b: *_i32(a,uint32(l0))=7
return
d:R= *_i32(a,uint32(l1))
C=R
D=z
goto h
e:B=n
goto f
a:return
i: *_u8(a,uint32(b))=uint8(c)
x=1
goto c
j:E=base.I32_wrap_i64(c)
X=E&127
*_u8(a,uint32(b)+1)=uint8(X)
Y=int32(uint32(E)>>7)|128
*_u8(a,uint32(b))=uint8(Y)
x=2
goto c
k:Z=m.G0
g=Z-16
l=c
h=1
p=g+3
i=0
m:aa=base.I32_wrap_i64(l)|128
*_u8(a,uint32(i+(g+6)))=uint8(aa)
q=1
r=i+q
y=int64(uint64(l)>>7)
if y!=0{l=y
h=h+q
p=p+q
i=r
goto m
}
ab=int32(*_u8(a,uint32(g)+6))
ac=ab&127
*_u8(a,uint32(g)+6)=uint8(ac)
F=h&3
G=0
if 4<=uint32(h){goto n
}
L=i
N=G
o:t=b+N
u=g+6+L
O=F
p:ah=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(ah)
v=1
P=O-v
if P!=0{t=t+v
u=u-v
O=P
goto p
}
q:Q=r
goto l
n:e=p
s=G
r:j=b+s
H=3
ad=int32(*_u8(a,uint32(e+H)))
*_u8(a,uint32(j))=uint8(ad)
I=1
J=2
ae=int32(*_u8(a,uint32(e+J)))
*_u8(a,uint32(j+I))=uint8(ae)
af=int32(*_u8(a,uint32(e+I)))
*_u8(a,uint32(j+J))=uint8(af)
ag=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(j+H))=uint8(ag)
K=4
k=s+K
if h&-4!=k{e=e-K
s=k
goto r
}
if F==0{goto q
}
L=k^ -1+r
N=k
goto o
}
func Fn24360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var p,q,r,s,c,f,t,b,u,g,h,i,v,e,w,j int32
var k,d,l,n,x,y,z,A,B,o int32
p=l4
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
c=s-16
m.G0=c
f=0
*_i32(a,uint32(c)+12)=f
if l6!=0{goto d
}
g=43
e:h=0
*_i32(a,uint32(l0))=h
d=h
l=g
n=f
f:x= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[x].(func(*base.Module,int32))(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c)+12)=0
if d!=0{goto g
}
b:o=l
h:m.G0=c+16
return o
c:base.Wasm_trap_unreachable()
for{}
i:i=0
base.MemoryFill(m,b,i,int32(320))
Fn24797(m,b,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_u8(a,uint32(b)+316)=uint8(p)
*_i32(a,uint32(b)+160)= -1
base.MemoryCopy(m,b+16,l6,int32(144))
e=Fn24308(m,c+12,27920616,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j= *_i32(a,uint32(c)+12)
if e!=0{goto j
}
k=j
k: *_i32(a,uint32(l0))=k
if e==0{o=i
goto h
}
d=b
l=e
n=j
goto f
d:t= *(*int32)(unsafe.Add(a,_consts[132]))
b=m.T0[t].(func(*base.Module,int32,int32)int32)(m,1,320)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=0{goto i
}
g=27
goto e
a:return 0
j:k=0
goto k
g:Fn24796(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[A].(func(*base.Module,int32))(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn24637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,t,f,u,b,v,w,c,d,l,x,e,n,y,i,g int32
var o,z,p,A,q,B,C,D,E,F,j,k int32
var r,s int64
h=0
t=m.G0
f=t-16
m.G0=f
*_i32(a,uint32(f)+12)=h
u= *(*int32)(unsafe.Add(a,_consts[132]))
b=m.T0[u].(func(*base.Module,int32,int32)int32)(m,1,148)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto c
}
c=b+72
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+12)=640
*_i32(a,uint32(c)+4)=16384
d=b+8
l=0
x= *_i32(a,uint32(c)+4)
r=0
*_i64(a,uint32(d)+8)=r
*_i32(a,uint32(d)+20)=640
*_i32(a,uint32(d)+28)=l
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d))=r
*_i32(a,uint32(d)+24)=x
*_i32(a,uint32(d)+12)=c
e=b+40
n=0
y= *_i32(a,uint32(c)+4)
s=0
*_i64(a,uint32(e)+8)=s
*_i32(a,uint32(e)+20)=1
*_i32(a,uint32(e)+28)=n
*_i32(a,uint32(e)+16)=n
*_i64(a,uint32(e))=s
*_i32(a,uint32(e)+24)=y
*_i32(a,uint32(e)+12)=c
i=b+88
*_i32(a,uint32(i)+12)=102400
*_i32(a,uint32(i)+8)=0
*_i64(a,uint32(i))=0
g=b+104
o=0
*_i32(a,uint32(g)+12)=o
*_i32(a,uint32(g)+4)=16240
*_i32(a,uint32(g))=o
*_i32(a,uint32(g)+8)=63
*_i32(a,uint32(b)+136)=2147483647
z=int32(*_u8(a,uint32(b)+144))
if l3!=0{goto d
}
p=1
e:A=z&252|p
*_u8(a,uint32(b)+144)=uint8(A)
q=Fn24308(m,f+12,27921348,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if q!=0{goto f
}
D= *_i32(a,uint32(f)+12)
Fn24309(m,l1,l2,0,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(f)+12)
j=0
k=F
b: *_i32(a,uint32(l0))=k
m.G0=f+16
return j
a:return 0
c:Fn24606(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=27
k=h
goto b
d:p=3
goto e
f:Fn24606(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=q
k=h
goto b
}
func Fn24717(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var i,d,j,e,k,l int64
var p,b,f,g,q,n,h,r,s,o,t,c int32
i=0
p=m.G0
b=p-4128
m.G0=b
if l2<=i{goto c
}
f= *_i32(a,uint32(l1)+8)
d=i
d:j=l2-d
if j<=4096{goto e
}
g=4096
f:q= *_i32(a,uint32(f)+16)
g:n=0
*_u8(a,uint32(b)+uint32(_consts[134]))=uint8(n)
h=Fn24703(m,q,b+16,g,b+4127,n)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if h== -2{goto g
}
e=d+base.I64_extend_i32_u(h)
if uint32(g)<=uint32(h-1){goto h
}
if e<l2{d=e
goto d
}
o=0
k= *_i64(a,uint32(f)+24)
if k<=0{c=o
goto a
}
l=k-l2
*_i64(a,uint32(f)+24)=l
if 0<l{c=o
goto a
}
Fn24486(m,l0,9075466,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=18
a:m.G0=b+4128
return c
c:c=0
goto a
e:g=base.I32_wrap_i64(j)
goto f
b:return 0
h: *_i64(a,uint32(b))=e
Fn24486(m,l0,8454731,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=26
goto a
}
func Fn24793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,e,b,d,f,g,k,l,n,h,o,p,q,i,r,s int32
var t,u,v,w,x,y,z int32
var c int64
j=l3
e=m.G0
b=e+ -64
m.G0=b
d= *_i32(a,uint32(l4))
if d==0{goto b
}
*_i32(a,uint32(l4))=0
f= *_i32(a,uint32(d)+12)
if f!=0{goto c
}
d:k= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b:c=0
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
n=Fn37997(m,l2)
a=m.M
*_u16(a,uint32(b)+56)=uint16(j)
*_i32(a,uint32(b)+20)=n
h=Fn24794(m,l0,e+-52,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h==0{goto e
}
i=h
f:r= *_i32(a,uint32(b)+40)
s= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[s].(func(*base.Module,int32))(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+44)
v= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[v].(func(*base.Module,int32))(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+48)
y= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.G0=b- -64
return i
c:g=f-1
*_i32(a,uint32(d)+12)=g
if g!=0{goto b
}
goto d
a:return 0
e:p=Fn24795(m,e+-52,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=p
goto f
}
func Fn24986(m*base.Module,l0 int32,l1 int32,l2 int64)int32{b:=m.M
var r,a,s,t,c,f,g,h,u,i,j,k,l,e,n,o int32
var p,q,d int32
r=m.G0
a=r-32
m.G0=a
if l0&l1== -1{goto b
}
if l0== -1{goto c
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=513
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c=1
d:if l1!= -1{goto e
}
g=c
f:h=Fn24987(m,a,g,l2)
b=m.M
u=m.ExcPending
if u!=0{goto g
}
if h<=0{d=h
goto a
}
if l0== -1{goto h
}
j=int32(*(*uint16)(unsafe.Add(b,uint32(a)+6)))
k=base.B2i32(j&12289!=0)
if j&16896!=0{goto i
}
l=k
j:e=l
n=1
k:if l1== -1{d=e
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(a+n<<3)+6)))
p=e|o&2
if o&29184!=0{goto l
}
q=p
m:d=q
a:m.G0=a+32
return d
b:s=Fn25429(m,l2)
b=m.M
t=m.ExcPending
if t==0{d=s
goto a
}
g:return 0
c:c=0
goto d
e:f=a+c<<3
*(*int32)(unsafe.Add(b,uint32(f)+4))=514
*(*int32)(unsafe.Add(b,uint32(f)))=l1
g=c+1
goto f
h:i=0
e=i
n=i
goto k
i:l=k|4
goto j
l:q=p|4
goto m
}
func Fn25082(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,g,o,p,e,q,h,i,j,r,k,f,s,t,b int32
var u,l,v,w,x,y,z,c int32
n=m.G0
d=n-16
m.G0=d
g=Fn24524(m,l0,8398560)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if g==0{goto d
}
p= *_i32(a,uint32(l0)+16)
e=Fn25192(m,p,8746156)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
*_u8(a,uint32(l1))=uint8(h)
if e==h{goto e
}
i=0
j=Fn24830(m,l0,e,i,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
k= *_i32(a,uint32(e)+108)
*_u8(a,uint32(l1))=uint8(base.B2i32(k==0))
if k|j!=0{b=j
goto c
}
f=0
s= *_i32(a,uint32(g))
if s==f{b=f
goto c
}
Fn25138(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=f
c:u=int32(*_u8(a,uint32(l0)+1075))
if u&64==0{c=b
goto b
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto f
}
x= *(*int32)(unsafe.Add(a,_consts[135]))
if x<=0{c=b
goto b
}
g:y=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(d)+4)=y
*_i32(a,uint32(d))=b
Fn24499(m,l0,9093593,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=b
b:m.G0=d+16
return c
a:return 0
d:c=2
goto b
e:b=2
goto c
f:v= *_i32(a,uint32(l)+4)
if v<=0{c=b
goto b
}
w= *(*int32)(unsafe.Add(a,_consts[135]))
if 0<w{goto g
}
c=b
goto b
}
func Fn25135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,j,b,k,l,n,d,o,p,e,f,q,r,c,s int32
var t,u,g,v,w,x,y int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k)+36)
n= *_i32(a,uint32(l)+4)
d= *_i32(a,uint32(n)+48)
if d!=0{goto f
}
if l2==0{goto g
}
h:if l3!=0{goto i
}
f=1
j:q=Fn25019(m,l0,f,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c=q
c:if l3==0{goto d
}
if c!=0{goto d
}
s=int32(*_u16(a,uint32(l0)+277))
t=s|24
*_u16(a,uint32(l0)+277)=uint16(t)
d:u=int32(*_u8(a,uint32(l0)+1075))
if u&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto k
}
x= *(*int32)(unsafe.Add(a,_consts[136]))
if x<=0{goto a
}
l: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
Fn24496(m,l0,9104069,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
a:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
f:o=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
p=m.ExcPending
if p==0{c=o
goto c
}
b:return 0
g:e=0
if l3==e{c=e
goto c
}
goto h
i:f=129
goto j
k:v= *_i32(a,uint32(g)+4)
if v<=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[136]))
if 0<w{goto l
}
goto a
goto a
}
func Fn25237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,p,c,q,b,d,r,g,s,t,u,h,v,w,i,x int32
var j,y,z,e,A,k,B,C,l,n,o int32
f=0
p=m.G0
c=p-16
m.G0=c
q=int32(*_u8(a,uint32(l0)+17))
if q&1==f{goto e
}
o=f
f:m.G0=c+16
return o
e:b= *_i32(a,uint32(l0)+8)
d=int32(*_u8(a,uint32(b)+30))
if d&1!=0{goto a
}
if l1==0{e=d
goto b
}
r=int32(*_u8(a,uint32(l1)+1075))
if r&64==0{e=d
goto b
}
g= *_i32(a,uint32(l1)+2064)
if g!=0{goto g
}
h:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+8)
if u<=0{e=d
goto b
}
h= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(h)+4)
w=int32(*_u16(a,uint32(h)+20))
i=int32(*_u8(a,uint32(b)+28))
if uint32(i)<=7{goto i
}
j=9335120
j: *_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+4)=w
*_i32(a,uint32(c))=v
Fn24491(m,l1,l0,8607411,c)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z=int32(*_u8(a,uint32(b)+30))
e=z
b:A=e|1
*_u8(a,uint32(b)+30)=uint8(A)
k=Fn25235(m,l0,l1,b)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
*_i32(a,uint32(b)+8)=k
if k==0{goto k
}
d:l= *_i32(a,uint32(l1)+20)
if l==0{goto a
}
n= *_i32(a,uint32(l1)+4)
if n== -1{goto a
}
Fn25155(m,l+48,n)
a=m.M
a:o=0
goto f
g:s= *_i32(a,uint32(g)+4)
if s<=0{e=d
goto b
}
goto h
i:x= *_i32(a,uint32(i<<2)+uint32(_consts[137]))
j=x
goto j
c:return 0
k:C= *_i32(a,uint32(b))
if C==0{goto a
}
goto d
goto d
}
func Fn25459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,h,i,d,f,j,e,k,l,n,o,p,g,q,r int32
var s,t,u,v,w,x,y int32
var z int64
if l2!=0{goto a
}
b:return
c:Fn37790(m,9426715,9131746,1233,9077171)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
a:c=l2-1
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+16)
if uint32(h-i)<uint32(c){goto c
}
d= *_i32(a,uint32(b)+12)
f=1
z= *_i64(a,uint32(d))
*_i64(a,uint32(d-f))=z
j=int32(*_u8(a,uint32(d)+8))
*_u8(a,uint32(d+7))=uint8(j)
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=e-f
k=int32(*_u8(a,uint32(e)+3))
l=k|8
*_u8(a,uint32(e)+3)=uint8(l)
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n))
p=Fn2322(m,o)
a=m.M
g= *_i32(a,uint32(b)+12)
q=int32(*_u8(a,uint32(g)+3))
r=Fn2322(m,q|(p+l2<<8)&-256)
a=m.M
*_i32(a,uint32(g))=r
if l3==0{goto e
}
f:v= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=v+l2
w=int32(*_u8(a,uint32(l1)+9))
x=w|8
*_u8(a,uint32(l1)+9)=uint8(x)
goto b
e:s= *_i32(a,uint32(b)+12)
*_u8(a,uint32(s)+9)=uint8(c)
if c!=0{goto g
}
h:u= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=u+c
goto f
g:t= *_i32(a,uint32(b)+16)
base.MemoryFill(m,t,int32(0),c)
goto h
d:return
}
func Fn25859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,c,k,l,n,f,g,o,d,p,h,z,A,q,e int32
var B,i,r,C,s,D,E,t,F,j,G,u,H,v,w int32
var x int64
y=m.G0
b=y+ -64
m.G0=b
c= *_i32(a,uint32(l0)+228)
if c!=0{goto d
}
e:x=0
*_i64(a,uint32(l0)+244)=x
*_i64(a,uint32(l0)+232)=x
q= *_i32(a,uint32(l0)+672)
e=12
B=base.B2i32(q&e!=e)
*_u8(a,uint32(l0)+448)=uint8(B)
if q&e!=e{goto f
}
i=15
g:r=l0+232
C=int32(*_u8(a,uint32(l0)+220))
if C&2==0{goto h
}
t=Fn15005(m,r,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if t!=0{j=t
goto b
}
i: *_i32(a,uint32(l0)+228)=l1
w=0
j:m.G0=b- -64
return w
d:k=8
*_i32(a,uint32(b))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(c,k)
l=4
if b==0{goto k
}
n=int32(*(*uint8)(unsafe.Add(a,_consts[138])))
if n==0{h=l
goto c
}
f=8781302
g=l
o=n
l: *_u8(a,uint32(b+g))=uint8(o)
d=g+1
p=int32(*_u8(a,uint32(f)))
if p==0{h=d
goto c
}
if uint32(d)<63{f=f+1
g=d
o=p
goto l
}
h=d
c:z=0
*_u8(a,uint32(b+h))=uint8(z)
k:Fn25813(m,l0,b)
a=m.M
A=m.ExcPending
if A==0{*_i32(a,uint32(l0)+228)=0
goto e
}
a:return 0
f:i=0
goto g
b:G= *_i32(a,uint32(l0)+256)
if G==0{goto m
}
n:w=j
goto j
h:s=Fn15006(m,r,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if s!=0{j=s
goto b
}
E= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=E|2
goto i
m:u=j+7
if uint32(u)<=9{goto o
}
v=8984415
p: *_i32(a,uint32(l0)+256)=v
goto n
o:H= *_i32(a,uint32(u<<2)+uint32(_consts[139]))
v=H
goto p
}
func Fn26013(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,e,i,d,j,c,k,l,n,f,o,p,q,r,s int32
var t,g int32
h=m.G0
b=h-32
m.G0=b
e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(e)+4)
d= *_i32(a,uint32(l0)+4)
if 4<=uint32(i-d){goto b
}
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=s
Fn25952(m,r,9334741,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:g=0
d:m.G0=b+32
return g
b:j= *_i32(a,uint32(e))
c=j+d
k=int32(*_u8(a,uint32(c)+3))
l=int32(*_u8(a,uint32(c)+2))
n=int32(*_u8(a,uint32(c)+1))
f=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l0)+4)=d+4
if l1!=0{goto e
}
f:if f==0{g=1
goto d
}
o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=p
Fn25952(m,o,8445432,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
e: *_i32(a,uint32(l1))=l<<8|n<<16|k
goto f
a:return 0
}
func Fn26120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){l:=m.M
var c,n,o,p,d,e,f,a,g,h,q,i,b,j,u,v int32
var r,s,k,t int32
c=0
if c<l8{n=l8
}else{n=c
}
o=0
if o<l7{p=l7
}else{p=o
}
d=l0
e=l2
f=c
for{if f!=n{a=0
g=l5
h=l5
for{if a==p{break
}
q=4
i=l4+g&15<<(uint(q)%32)
b= -3
j=0
for{if base.B2i32(b==5)==0{u=int32(*(*int16)(unsafe.Add(l,uint32(i))))
v=int32(*(*uint8)(unsafe.Add(l,uint32(b+(d+h>>(uint(q)%32))))))
i=i+2
b=b+1
j=u*v+j
continue
}
break
break
}
r=(j- -64)>>7
s=0
if s<r{k=r
}else{k=s
}
if 255<=k{t=255
}else{t=k
}
*(*uint8)(unsafe.Add(l,uint32(e+a)))=uint8(t)
a=a+1
g=l6+g
h=l6+h
continue
break
}
d=d+l1
e=e+l3
f=f+1
continue
}
break
break
}
return
}
func Fn26152(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,l,c,d,n,e,b,h,i,o,p,q,r,j,s,t int32
var u,v,w,k,x,y,z,f int32
g=0
l= *_i32(a,uint32(l0)+uint32(_consts[140]))
if l==g{goto c
}
y= *_i32(a,uint32(l0)+uint32(_consts[141]))
*_i32(a,uint32(l1))=y
z= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(l2))=z
f=1
a:return f
c:c=l0+15380
d=g
d:n= *_i32(a,uint32(l0)+uint32(_consts[143]))
if n<=d{goto e
}
t= *_i32(a,uint32(l0)+uint32(_consts[144]))
u= *_i32(a,uint32(t)+32)
v= *_i32(a,uint32(c))
w= *_i32(a,uint32(c-4))
k=u*(v-w)
if d==0{goto b
}
x= *_i32(a,uint32(l1))
if k==x{goto b
}
return 0
e:e=l0+15640
b=0
f:h= *_i32(a,uint32(l0)+uint32(_consts[145]))
i=base.B2i32(h<=b)
if h<=b{f=i
goto a
}
o= *_i32(a,uint32(l0)+uint32(_consts[144]))
p= *_i32(a,uint32(o)+32)
q= *_i32(a,uint32(e))
r= *_i32(a,uint32(e-4))
j=p*(q-r)
if b!=0{goto g
}
h: *_i32(a,uint32(l2))=j
e=e+4
b=b+1
goto f
g:s= *_i32(a,uint32(l2))
if j!=s{f=i
goto a
}
goto h
b: *_i32(a,uint32(l1))=k
c=c+4
d=d+1
goto d
}
func Fn26853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var w,b,as,at,E,x,y,o,p,q,i,F,r,j,s,t int32
var z,A,G,H,I,J,c,K,L,N,O,e,P,Q,R,S int32
var T,U,V,W,X,Y,Z,aa,ab,au,f,ac,g,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,u,v,k,l,ao,ap,B,C int32
var d,D,h,n,av,aq,aw,ax,ay,ar,az,aA int32
w=4
b=l0-8
b:if w==0{return
}
as=int32(*_u8(a,uint32(l3)))
at=int32(*_u8(a,uint32(l2)))
E=int32(*_u16(a,uint32(b)))
x=b+2
y=int32(*_u16(a,uint32(x)))
o=b+4
p=int32(*_u16(a,uint32(o)))
q=b+6
i=int32(*_u16(a,uint32(q)))
F=8
r=b+F
j=int32(*_u16(a,uint32(r)))
s=b+10
t=int32(*_u16(a,uint32(s)))
z=b+12
A=int32(*_u16(a,uint32(z)))
G=b+14
H=int32(*_u16(a,uint32(G)))
I=l5-F
J=p-t
c=31
K=J>>(uint(c)%32)
L=1
N=i-j
O=N>>(uint(c)%32)
e=base.I32_extend16_s(as<<(uint(I)%32))
P=H-A
Q=P>>(uint(c)%32)
R=A-t
S=R>>(uint(c)%32)
T=t-j
U=T>>(uint(c)%32)
V=p-i
W=V>>(uint(c)%32)
X=E-y
Y=X>>(uint(c)%32)
Z=y-p
aa=Z>>(uint(c)%32)
ab=0-base.B2i32(int32(uint32(J^K-K)>>(uint(L)%32))+(N^O-O)<<(uint(L)%32)<=base.I32_extend16_s(at<<(uint(I)%32)))&(base.B2i32(P^Q-Q<=e)&(base.B2i32(R^S-S<=e)&(base.B2i32(T^U-U<=e)&(base.B2i32(V^W-W<=e)&(base.B2i32(X^Y-Y<=e)&base.B2i32(Z^aa-aa<=e))))))
au=int32(*_u8(a,uint32(l4)))
f=int32(65536)<<(uint(l5-8)%32)>>16
ac=H-j
g=31
ad=ac>>(uint(g)%32)
ae=E-i
af=ae>>(uint(g)%32)
ag=A-j
ah=ag>>(uint(g)%32)
ai=y-i
aj=ai>>(uint(g)%32)
ak=p-i
al=ak>>(uint(g)%32)
am=t-j
an=am>>(uint(g)%32)
if ab==0{goto a
}
if 0-base.B2i32(ac^ad-ad<=f)&(base.B2i32(ae^af-af<=f)&(base.B2i32(ag^ah-ah<=f)&(base.B2i32(ai^aj-aj<=f)&(base.B2i32(ak^al-al<=f)&base.B2i32(am^an-an<=f)))))==0{goto a
}
u=int32(*_u16(a,uint32(G)))
v=int32(*_u16(a,uint32(z)))
k=int32(*_u16(a,uint32(s)))
l=int32(*_u16(a,uint32(o)))
ao=int32(*_u16(a,uint32(q)))
ap=4
B=ao+ap
C=int32(*_u16(a,uint32(b)))
d=3
D=int32(*_u16(a,uint32(x)))
h=1
n=int32(*_u16(a,uint32(r)))
av=int32(uint32(l+(B+C*d+D<<(uint(h)%32))+n)>>(uint(d)%32))
*_u16(a,uint32(x))=uint16(av)
aq=B+D
aw=int32(uint32(k+(n+(aq+(l+C)<<(uint(h)%32))))>>(uint(d)%32))
*_u16(a,uint32(o))=uint16(aw)
ax=int32(uint32(v+(k+(l+(D+(n+C))+ao<<(uint(h)%32)))+ap)>>(uint(d)%32))
*_u16(a,uint32(q))=uint16(ax)
ay=int32(uint32(u+(v+(k+(aq+l+n<<(uint(h)%32)))))>>(uint(d)%32))
*_u16(a,uint32(r))=uint16(ay)
ar=B+n
az=int32(uint32(v+(l+ar)+(k+u)<<(uint(h)%32))>>(uint(d)%32))
*_u16(a,uint32(s))=uint16(az)
aA=int32(uint32(u+(k+ar)+(u+v)<<(uint(h)%32))>>(uint(d)%32))
*_u16(a,uint32(z))=uint16(aA)
c:w=w-1
b=b+l1<<1
goto b
a:Fn26836(m,ab,au,o,q,r,s,l5)
a=m.M
goto c
}
func Fn26928(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var an,e,r,E,ao,s,c,b,F,G,H,I,J,K,L,N int32
var O,P,Q,t,R,ap,aq,ar,g,S,T,U,as,at,V,W int32
var X,f,h,Y,i,au,av,aw,ax,d,u,ay,az,aA,aB,aC int32
var aD,aE,aF,l,aG,aH,n,o,v,Z,aa,ab,ac,ad,aI,j int32
var ae,af,p,ag,aJ,aK,w,x,y,aL,aM,ah,ai,aN,aO,k int32
var aj,ak,q,al,aP,aQ,z,A,B,aR,am,aS,aT,C,D int32
var aU,aV,aW,aX int64
an=m.G0
e=an-160
m.G0=e
r= *_i32(a,uint32(l1))
if r==0{D=8
goto b
}
E= *_i32(a,uint32(l0)+uint32(_consts[146]))
if E==0{D=1
goto b
}
ao= *_i32(a,uint32(E)+16)
s=8
c=r+s
b=e+12
F= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=F
G= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=G
H= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=H
I= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=I
J= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=J
aU= *_i64(a,uint32(c)+48)
K= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=K
L= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=L
N= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(K+N)>>(uint(N)%32))
O= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(L+O)>>(uint(O)%32))
P= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(I+P)>>(uint(P)%32))
*_i64(a,uint32(b)+128)=aU
Q= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(J+Q)>>(uint(Q)%32))
t= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=t
R= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=R
ap= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=ap
aV= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=aV
aW= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=aW
aq= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(aq)
ar=int32(*_u8(a,uint32(c)+1))
if ar&s==0{goto f
}
g=1
*_i32(a,uint32(b)+48)=int32(uint32(H)>>(uint(g)%32))
*_i32(a,uint32(b)+44)=int32(uint32(G)>>(uint(g)%32))
*_i32(a,uint32(b)+40)=int32(uint32(F)>>(uint(g)%32))
*_i32(a,uint32(b)+36)=R>>(uint(g)%32)
S=t>>(uint(g)%32)
*_i32(a,uint32(b)+32)=S
T=S
U=s
g: *_i32(a,uint32(b)+140)=U
aX= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=aX
as= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=as
at= *_i32(a,uint32(c)+28)
V=base.I32_div_s(T-(at+31)&-32,int32(2))
W=0
if W<V{goto h
}
X=W
i: *_i32(a,uint32(b)+84)=X
f= *_i32(a,uint32(ao))
h=e+12
Y= *_i32(a,uint32(r))
if uint32(Y)<=7{goto j
}
k:Fn26096(m,f+334644,1,8932990)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
av= *_i32(a,uint32(f)+uint32(_consts[147]))
C=av
d:D=C
b:m.G0=e+160
return D
f:T=t
U=0
goto g
h:X=V
goto i
l:aw= *_i32(a,uint32(f)+uint32(_consts[148]))
ax=int32(*_u8(a,uint32(aw)+77))
d=i+1228
u=0
ay= *_i32(a,uint32(d)+8)
az= *_i32(a,uint32(h)+8)
if ay!=az{l=u
goto a
}
aA= *_i32(a,uint32(d))
aB= *_i32(a,uint32(h))
if aA!=aB{l=u
goto a
}
aC= *_i32(a,uint32(d)+12)
aD= *_i32(a,uint32(h)+12)
if aC!=aD{l=u
goto a
}
aE= *_i32(a,uint32(d)+4)
aF= *_i32(a,uint32(h)+4)
l=base.B2i32(aE==aF)
a:if l==0{goto m
}
if ax!=0{goto n
}
n=3
o:o=0
if o<n{goto p
}
v=o
q:Z=e+44
aa=i+1260
ab=i+1236
ac=e+52
ad=i+1268
aI=int32(*_u8(a,uint32(d)+140))
if aI&8!=0{goto r
}
k=o
s:if k==v{goto e
}
aj=0
ak=2
q=base.B2i32(k!=aj)<<(uint(ak)%32)
al=k<<(uint(ak)%32)
aP= *_i32(a,uint32(ac+al))
aQ= *_i32(a,uint32(al+ad))
z=aP
A=aQ
B=aj
t:aR= *_i32(a,uint32(q+ab))
if aR<=B{goto u
}
am= *_i32(a,uint32(d+q))
if am!=0{goto v
}
w:aS= *_i32(a,uint32(Z+q))
aT= *_i32(a,uint32(q+aa))
z=z+aS
A=A+aT
B=B+1
goto t
j:i= *_i32(a,uint32(f+Y<<2)+uint32(_consts[149]))
if i!=0{goto l
}
goto k
c:return 0
m:Fn26096(m,f+334644,1,8565110)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
aH= *_i32(a,uint32(f)+uint32(_consts[147]))
C=aH
goto d
n:n=1
goto o
x:C=0
goto d
p:v=n
goto q
e:Fn26132(m,h,n)
a=m.M
goto x
r:j=o
y:if j==v{goto e
}
ae=0
af=2
p=base.B2i32(j!=ae)<<(uint(af)%32)
ag=j<<(uint(af)%32)
aJ= *_i32(a,uint32(ac+ag))
aK= *_i32(a,uint32(ag+ad))
w=aJ
x=aK
y=ae
z:aL= *_i32(a,uint32(p+ab))
if aL<=y{goto A
}
aM= *_i32(a,uint32(d+p))
ah=aM<<1
if ah!=0{goto B
}
C:aN= *_i32(a,uint32(Z+p))
aO= *_i32(a,uint32(p+aa))
w=w+aN
x=x+aO
y=y+1
goto z
A:j=j+1
goto y
B:ai=1
base.MemoryCopy(m,w<<(uint(ai)%32),x<<(uint(ai)%32),ah)
goto C
u:k=k+1
goto s
v:base.MemoryCopy(m,z,A,am)
goto w
}
func Fn27064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var q,e,a,f,g,r,h,b,C,s,t,D,i,E,j,k int32
var F,u,l,c,v,n,w,x,y,o,d,z,p,A,B int32
q=0
e=q
a=q
d:if e!=0{goto e
}
f=l2
f:if l1<=int32(int64(int32(3)<<(uint(f)%32))+int64(a)){goto g
}
E=Fn27037(m,l0+8)
if E!=0{goto h
}
j=f
k=0
i:if 0<j{goto j
}
l=k+a
k:if uint32(l3<<1)<=uint32(l1){goto l
}
w=1
x=l1-w
y=65535
o=(x-l3)&y
d=l&y
if uint32(o<<(uint(w)%32))<uint32(d){p=d
goto a
}
if d&1==0{goto m
}
z=1
p=o-int32(uint32(d+z)>>(uint(z)%32))
a:A=x-p&65535
n:return A&65535
h:B=1
e=e+B
a=int32(int64(B<<(uint(f)%32))+int64(a))
goto d
e:f=e+(l2-1)
goto f
g:g=(l1-a)&65535
if uint32(g)<2{i=0
goto b
}
r=base.I32_clz(g)^31
h=r
b=0
o:if 0<h{goto p
}
t=int32(2)<<(uint(r)%32)-g
if b<t{i=b
goto b
}
D=Fn27037(m,l0+8)
i=D+(b<<1-t)
b:l=i+a
goto k
p:C=Fn27066(m,l0)
s=h-1
h=s
b=int32(int64(C<<(uint(s)%32))|int64(b))
goto o
j:F=Fn27066(m,l0)
u=j-1
j=u
k=int32(int64(F<<(uint(u)%32))|int64(k))
goto i
l:c=l&65535
if uint32(l3<<1)<uint32(c){n=c
goto c
}
if c&1==0{goto q
}
v=1
n=l3-int32(uint32(c+v)>>(uint(v)%32))
c:A=n&65535
goto n
q:n=int32(uint32(c)>>1)+l3
goto c
m:p=int32(uint32(d)>>1)+o
goto a
}
func Fn27460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var g,c,p,h,i,q,r,s,d,j,t,k,e,l,b,u int32
var n,f int32
var v,w,o int64
g=0
c= *_i32(a,uint32(l7))
p= *_i32(a,uint32(l2)+56)
h= *_i32(a,uint32(l7)+12)
i= *_i32(a,uint32(l7)+8)
q= *_i32(a,uint32(l2)+68)
r=int32(*_i16(a,uint32(q)))
s= *_i32(a,uint32(l2)+44)
v=int64(*_i16(a,uint32(s)))
d=l1<<2
j=base.B2i32(d==g)
if j==g{base.MemoryFill(m,l3,int32(0),d)
}else{}
if j==0{base.MemoryFill(m,l4,int32(0),d)
}else{}
if i!=0{w=int64(*_u8(a,uint32(i)))
o=w
}else{o=32
}
if h!=0{t=int32(*_u8(a,uint32(h)))
k=t
}else{k=32
}
e= *_i32(a,uint32(l0))
l=31
b=e>>(uint(l)%32)
u=int32(*_i16(a,uint32(p)))
n=1
f=base.I32_wrap_i64(base.I64_extend_i32_s(e^b+int32(uint32(e)>>(uint(l)%32))+(u+n<<(uint(c)%32)>>(uint(n)%32))>>(uint(c)%32))*(v*o)>>(uint(base.I64_extend_i32_u(21-c))%64))
*_i32(a,uint32(l3))=b^f-b
*_u16(a,uint32(l5))=uint16(base.B2i32(f!=0))
*_i32(a,uint32(l4))=(k*r+16)>>5*f>>(uint(c)%32)^b-b
return
}
func Fn27615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,r,c,h,s,t,u,v,i,w,x,y,z,A,B,j int32
var C,D,k,E,d,b,l,n,o,p,F,e,G,q,f int32
g=0
r= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(r))
h=int32(*_u16(a,uint32(c)+155))
s= *_i32(a,uint32(l0+h&7<<2)+uint32(_consts[150]))
if s!=0{f=g
goto a
}
if int32(1)<<(uint(l4)%32)&399376!=0{f=g
goto a
}
if l1==0{goto e
}
i=h&128
if i!=0{goto c
}
w=int32(*_i8(a,uint32(c)+16))
if 0<w{goto c
}
x=int32(*_u8(a,uint32(c)+3))
y=int32(*_u8(a,uint32(x)+uint32(_consts[151])))
z=int32(*_u8(a,uint32(y)+uint32(_consts[152])))
d=z
b=g
d:l=0
n=int32(1)<<(uint(l4)%32)
if n&399376!=0{e=l
goto b
}
if n&99848!=0{e=b
goto b
}
if b!=0{goto f
}
o=2
g:if l5!=0{e=o
goto b
}
p=1
F=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l4)%32))&p|b<<(uint(p)%32))+uint32(_consts[153])))
e=F
b:G= *_i32(a,uint32(e&255<<6+d&255<<2)+uint32(_consts[154]))
if G!=0{goto h
}
q=l
i:f=q
a:return f&255
e:t= *_i32(a,uint32(l0)+4072)
u= *_i32(a,uint32(l0)+4076)
v=int32(*_u8(a,uint32(t+u*l2+l3)))
f=v
goto a
c:A= *_i32(a,uint32(l0)+4072)
B= *_i32(a,uint32(l0)+4076)
j=l0+l1*1336
C= *_i32(a,uint32(j)+24)
D= *_i32(a,uint32(j)+20)
k=int32(*_u8(a,uint32(int32(int64(A+B*(l2<<(uint(C)%32)))+int64(l3<<(uint(D)%32))))))
if i!=0{d=k
b=1
goto d
}
E=int32(*_i8(a,uint32(c)+16))
d=k
b=base.B2i32(0<E)
goto d
f:o=1
goto g
h:q=d
goto i
}
func Fn29072(m*base.Module,l0 int32){a:=m.M
var o,d,b,i,c,h,p,q,j,r,s,e,t,u,v,w int32
var k,x,y,z,l,n,f,g,A int32
o=int32(*_u8(a,uint32(l0)+uint32(_consts[155])))
d=261936
b=1
e:if d!=261964{goto f
}
return
a:if c==0{goto c
}
if f&1==0{goto c
}
*_i32(a,uint32(i))=0
A= *_i32(a,uint32(c))
*_i32(a,uint32(c))=A-1
c:d=d+4
b=g
goto e
d:f=b
g=b
goto a
f:i=l0+d
c= *_i32(a,uint32(i))
if d!=261948{f=1
g=b
goto a
}
h=0
p=Fn27568(m,l0)
a=m.M
if p==h{e=h
goto b
}
q= *_i32(a,uint32(l0)+uint32(_consts[156]))
if q!=0{e=h
goto b
}
j=1
r=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if r==j{e=j
goto b
}
s= *_i32(a,uint32(l0)+uint32(_consts[158]))
e=base.B2i32(1<s)
b:if e==0{goto d
}
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+uint32(_consts[159]))
if u!=0{goto d
}
if c==0{f=b
g=b
goto a
}
v= *_i32(a,uint32(c)+1244)
w= *_i32(a,uint32(l0)+uint32(_consts[160]))
k= *_i32(a,uint32(l0+244140+w<<2))
x= *_i32(a,uint32(k)+1244)
if v==x{goto g
}
l=0
h:n=l|o
f=n
g=n
goto a
g:y= *_i32(a,uint32(c)+1252)
z= *_i32(a,uint32(k)+1252)
l=base.B2i32(y==z)
goto h
}
func Fn29112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,r,c,h,s,t,u,v,i,w,x,y,z,A,B,j int32
var C,D,k,E,d,b,l,n,o,p,F,e,G,q,f int32
g=0
r= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(r))
h=int32(*_u16(a,uint32(c)+155))
s= *_i32(a,uint32(l0+h&7<<2)+uint32(_consts[150]))
if s!=0{f=g
goto a
}
if int32(1)<<(uint(l4)%32)&399376!=0{f=g
goto a
}
if l1==0{goto e
}
i=h&128
if i!=0{goto c
}
w=int32(*_i8(a,uint32(c)+16))
if 0<w{goto c
}
x=int32(*_u8(a,uint32(c)+3))
y=int32(*_u8(a,uint32(x)+uint32(_consts[161])))
z=int32(*_u8(a,uint32(y)+uint32(_consts[162])))
d=z
b=g
d:l=0
n=int32(1)<<(uint(l4)%32)
if n&399376!=0{e=l
goto b
}
if n&99848!=0{e=b
goto b
}
if b!=0{goto f
}
o=2
g:if l5!=0{e=o
goto b
}
p=1
F=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l4)%32))&p|b<<(uint(p)%32))+uint32(_consts[163])))
e=F
b:G= *_i32(a,uint32(e&255<<6+d&255<<2)+uint32(_consts[164]))
if G!=0{goto h
}
q=l
i:f=q
a:return f&255
e:t= *_i32(a,uint32(l0)+4072)
u= *_i32(a,uint32(l0)+4076)
v=int32(*_u8(a,uint32(t+u*l2+l3)))
f=v
goto a
c:A= *_i32(a,uint32(l0)+4072)
B= *_i32(a,uint32(l0)+4076)
j=l0+l1*1336
C= *_i32(a,uint32(j)+24)
D= *_i32(a,uint32(j)+20)
k=int32(*_u8(a,uint32(int32(int64(A+B*(l2<<(uint(C)%32)))+int64(l3<<(uint(D)%32))))))
if i!=0{d=k
b=1
goto d
}
E=int32(*_i8(a,uint32(c)+16))
d=k
b=base.B2i32(0<E)
goto d
f:o=1
goto g
h:q=d
goto i
}
func Fn29138(m*base.Module,l0 int32)int32{a:=m.M
var g,B,b,C,h,i,j,k,l,n,o,c,d,e,f,p int32
var q,D,E,F,r,s,t,G,H,I,u,v,w,x,y,z int32
var A int32
g=0
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+uint32(_consts[165]))
if 2<=C{h=l0+243744
i= *_i32(a,uint32(l0)+uint32(_consts[166]))
j=0
if j<i{k=i
}else{k=j
}
l= *_i32(a,uint32(l0)+uint32(_consts[167]))
n=0
if n<l{o=l
}else{o=n
}
c=g
d=g
for{if d!=k{e=0
f=c
for{if e==o{break
}
p=b+8
Fn26144(m,p,h,d)
a=m.M
Fn26145(m,p,h,e)
a=m.M
q=b+8
D=int32(*_u8(a,uint32(l0)+uint32(_consts[168])))
E= *_i32(a,uint32(q)+4)
F= *_i32(a,uint32(q))
r=int32(*_u8(a,uint32(D)+uint32(_consts[169])))
s=int32(int64(E+(F^-1))+int64(int32(1)<<(uint(r)%32)))>>(uint(r)%32)
t=b+8
G=int32(*_u8(a,uint32(l0)+uint32(_consts[168])))
H= *_i32(a,uint32(t)+12)
I= *_i32(a,uint32(t)+8)
u=int32(*_u8(a,uint32(G)+uint32(_consts[170])))
v=1
w=(int32(int64(H+(I^-1))+int64(int32(1)<<(uint(u)%32)))>>(uint(u)%32)+v)>>(uint(v)%32)
if w<s{x=w
}else{x=s
}
e=e+1
f=f+x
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
y= *_i32(a,uint32(l0)+uint32(_consts[165]))
if y<c{z=y
}else{z=c
}
A=z
}else{A=1
}
m.G0=b+32
return A
}
func Fn29316(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var f,g,h,i,b,j,k,t,u,l,v,n,o,e,d,c int32
var w,x,p,q,r,s int32
var y int64
if l3!=0{*_i64(a,uint32(l3))=0
}else{}
f=0
if f<l4{g=l4
}else{g=f
}
h=1
if l5<=h{i=h
}else{i=l5
}
b=0
for{if b!=g{j=1
k=l0+b<<(uint(j)%32)
t=int32(*_i16(a,uint32(k)))
u=int32(*_i16(a,uint32(l1)))
l=l2+b
v=0
*_u8(a,uint32(l))=uint8(v)
n=t-u
o=n>>31
e=l1+2
d=j
c=n^o-o
for{if d==i{break
}
w=int32(*_i16(a,uint32(k)))
x=int32(*_i16(a,uint32(e)))
p=w-x
q=p>>31
r=p^q-q
if uint32(r)<uint32(c){*_u8(a,uint32(l))=uint8(d)
s=r
}else{s=c
}
e=e+2
d=d+1
c=s
continue
break
}
if l3!=0{y= *_i64(a,uint32(l3))
*_i64(a,uint32(l3))=y+base.I64_extend_i32_u(c*c)
}else{}
b=b+1
continue
}
break
break
}
return
}
func Fn29359(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,D,k,E,l,F,G,n,f,H,I,o,J,p,q int32
var g,r,h,s,K,t,i,L,N,O,P,c,u,v,Q,w int32
var R,S,T,x,y int32
var d,U,z,A,V,b,B,C int64
e= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
D=int32(*_u8(a,uint32(e+j)+256))
k= *_i32(a,uint32(e+j<<2)+1008)
E=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
l= *_i32(a,uint32(e)+uint32(_consts[173]))
F= *_i32(a,uint32(l0)+uint32(_consts[174]))
G= *_i32(a,uint32(F)+72)
n=l0+253536
f= *_i32(a,uint32(l0)+uint32(_consts[175]))
H=int32(*_u8(a,uint32(l0)+uint32(_consts[176])))
if H==0{h=f
}else{I=int32(*_u8(a,uint32(n+l1&255<<2)+132))
if I&1==0{h=f
}else{o=4
J=int32(*_i16(a,uint32(n+l1<<(uint(o)%32)+o)))
p=f+J
q=0
if q<p{g=p
}else{g=q
}
if 255<=g{r=255
}else{r=g
}
h=r
}
}
s=1
K= *_i32(a,uint32(l0)+uint32(_consts[177]))
t= *_i32(a,uint32(l0)+uint32(_consts[178]))
if uint32(s)<uint32(t){c=s
}else{i=0
if t!=0{c=i
}else{L=int32(*_u8(a,uint32(l0)+uint32(_consts[179])))
if L!=0{c=i
}else{N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+uint32(_consts[180]))
if O==0{c=i
}else{P=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
c=base.B2i32(P!=1)
}
}
}
}
u=6
if u<=k{v=u
}else{v=k
}
Q=base.I32_div_s(l,int32(100))
if 1599<l{w=15
}else{w=Q
}
R= *_i32(a,uint32(l0)+uint32(_consts[181]))
S=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
T=Fn29522(m,G,D,h,R,S)
a=m.M
d=base.I64_extend_i32_s(T)
if E==0{b=d
}else{if K!=0{b=d
}else{if c==0{b=d
}else{x=2
U=int64(*_i32(a,uint32(v<<(uint(x)%32))+uint32(_consts[182])))
z=7
A=U*d>>(uint(z)%64)
V=int64(*_i32(a,uint32(w<<(uint(x)%32))+uint32(_consts[183])))
b=A*V>>(uint(z)%64)+A
}
}
}
B=2147483647
if B<=b{C=B
}else{C=b
}
if b<=0{y=1
}else{y=base.I32_wrap_i64(C)
}
return y
}
func Fn29384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,j,b int32
var g,h,k,l,c,d,i int64
e= *_i32(a,uint32(l1))
if e==2147483647{goto a
}
f= *_i32(a,uint32(l2))
if f==2147483647{goto a
}
g= *_i64(a,uint32(l1)+8)
if g==9223372036854775807{goto a
}
h= *_i64(a,uint32(l2)+8)
if h==9223372036854775807{goto a
}
k= *_i64(a,uint32(l1)+16)
if k==9223372036854775807{goto a
}
l= *_i64(a,uint32(l2)+16)
if l!=9223372036854775807{goto b
}
a:j=0
*_u8(a,uint32(l3)+32)=uint8(j)
c=9223372036854775807
*_i64(a,uint32(l3)+24)=c
*_i64(a,uint32(l3)+16)=c
*_i64(a,uint32(l3)+8)=c
*_i64(a,uint32(l3))=2147483647
return
b:d=g-h
*_i64(a,uint32(l3)+8)=d
b=e-f
*_i32(a,uint32(l3))=b
if 0<=b{goto c
}
i=d<<7-(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(0-b)+256)>>9
d: *_i64(a,uint32(l3)+16)=i
return
c:i=d<<7+(base.I64_extend_i32_s(l0)*base.I64_extend_i32_u(b)+256)>>9
goto d
}
func Fn29627(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,k,l,n,o,p,i,c,d,j,b,q,r,g,e,f int32
var s,t int32
var u,v,w,x,y,z,A,B,C int64
h=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
*_u8(a,uint32(l1)+360)=uint8(h)
*_i32(a,uint32(l1)+320)=h
k= *_i32(a,uint32(l0)+uint32(_consts[185]))
l= *_i32(a,uint32(k))
base.MemoryCopy(m,l1,l,int32(160))
n=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
*_i32(a,uint32(l1)+320)=n
o= *_i32(a,uint32(l0)+uint32(_consts[185]))
p= *_i32(a,uint32(o))
i=p+16
c=int32(*_i8(a,uint32(i)))
d=int32(*_i8(a,uint32(i)+1))
if d<=0{g=c
goto a
}
j=5
if base.B2i32(c<j)&base.B2i32(uint32(j)<=uint32(d))!=0{goto b
}
b=0
d:if b==9{goto b
}
q=int32(*_u8(a,uint32(b)+uint32(_consts[186])))
if q==c&255{goto e
}
c:b=b+1
goto d
f:e=base.I32_extend8_s(g)&255
f=l0+e<<5
u= *_i64(a,uint32(f)+uint32(_consts[187]))
*_i64(a,uint32(l1)+184)=u
v= *_i64(a,uint32(f)+uint32(_consts[188]))
*_i64(a,uint32(l1)+176)=v
w= *_i64(a,uint32(f)+uint32(_consts[189]))
*_i64(a,uint32(l1)+168)=w
x= *_i64(a,uint32(f)+uint32(_consts[190]))
*_i64(a,uint32(l1)+160)=x
y= *_i64(a,uint32(l0+e<<3)+uint32(_consts[191]))
*_i64(a,uint32(l1)+192)=y
s=int32(*_u16(a,uint32(l0+e<<1)+uint32(_consts[192])))
*_u16(a,uint32(l1)+236)=uint16(s)
t=int32(*_u8(a,uint32(l0+e)+uint32(_consts[193])))
*_u8(a,uint32(l1)+200)=uint8(t)
z= *_i64(a,uint32(l0)+uint32(_consts[194]))
*_i64(a,uint32(l1)+204)=z
A= *_i64(a,uint32(l0)+uint32(_consts[195]))
*_i64(a,uint32(l1)+212)=A
B= *_i64(a,uint32(l0)+uint32(_consts[196]))
*_i64(a,uint32(l1)+220)=B
C= *_i64(a,uint32(l0)+uint32(_consts[197]))
*_i64(a,uint32(l1)+228)=C
return
a:goto f
b:g=d<<2+c-13
goto a
g:g=b+20
goto a
e:r=int32(*_u8(a,uint32(b)+uint32(_consts[198])))
if r==d&255{goto g
}
goto c
goto c
}
func Fn29753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,q,c,h,r,s,t,u,i,v,w,x,y,z,A,B int32
var C,j,D,d,b,k,l,n,o,E,e,F,p,f int32
g=0
q= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(q))
h=int32(*_u16(a,uint32(c)+155))
r= *_i32(a,uint32(l0+h&7<<2)+uint32(_consts[150]))
if r!=0{f=g
goto a
}
if int32(1)<<(uint(l4)%32)&399376!=0{f=g
goto a
}
if l1==0{goto e
}
i=h&128
if i!=0{goto c
}
v=int32(*_i8(a,uint32(c)+16))
if 0<v{goto c
}
w=int32(*_u8(a,uint32(c)+3))
x=int32(*_u8(a,uint32(w)+uint32(_consts[199])))
y=int32(*_u8(a,uint32(x)+uint32(_consts[200])))
d=y
b=g
d:k=0
l=int32(1)<<(uint(l4)%32)
if l&399376!=0{e=k
goto b
}
if l&99848!=0{e=b
goto b
}
if b!=0{goto f
}
n=2
g:if l5!=0{e=n
goto b
}
o=1
E=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l4)%32))&o|b<<(uint(o)%32))+uint32(_consts[201])))
e=E
b:F= *_i32(a,uint32(e&255<<6+d&255<<2)+uint32(_consts[202]))
if F!=0{goto h
}
p=k
i:f=p
a:return f&255
e:s= *_i32(a,uint32(l0)+4072)
t= *_i32(a,uint32(l0)+4076)
u=int32(*_u8(a,uint32(s+t*l2+l3)))
f=u
goto a
c:z= *_i32(a,uint32(l0)+4072)
A= *_i32(a,uint32(l0)+4076)
B= *_i32(a,uint32(l0)+1360)
C= *_i32(a,uint32(l0)+1356)
j=int32(*_u8(a,uint32(int32(int64(z+A*(l2<<(uint(B)%32)))+int64(l3<<(uint(C)%32))))))
if i!=0{d=j
b=1
goto d
}
D=int32(*_i8(a,uint32(c)+16))
d=j
b=base.B2i32(0<D)
goto d
f:n=1
goto g
h:p=d
goto i
}
func Fn29787(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,b,c,d,f,h int32
var k,l,i,j int64
e=0
if e<l3{goto b
}
g=e
c:b=e
c=l2
d:if g!=b{goto e
}
f:i= *_i64(a,uint32(l2+l4<<3))
if base.B2i32(i!=9223372036854775807)&base.F64_gt(base.F64_convert_i64_s(l0),base.F64_convert_i64_s(i))!=0{goto a
}
j= *_i64(a,uint32(l1))
if l0!=9223372036854775807{goto g
}
h:if l0<j{goto i
}
j:return 0
b:g=l3
goto c
e:k= *_i64(a,uint32(c))
if!(l0<k){b=b+1
c=c+8
goto d
}
d=l3<<3+l2-16
f=l3-1
k:if!(f<=b){h=8
l= *_i64(a,uint32(d))
*_i64(a,uint32(d+h))=l
d=d-h
f=f-1
goto k
}
*_i64(a,uint32(c))=l0
goto f
a:return 1
g:if base.F64_gt(base.F64_convert_i64_s(l0),base.F64_mul(base.F64_convert_i64_s(j),float64(1.5)))!=0{goto a
}
goto h
i: *_i64(a,uint32(l1))=l0
goto j
}
func Fn29892(m*base.Module,l0 int32){a:=m.M
var o,h,b,i,j,c,d,k,l,e,n,f,p,g int32
o=int32(*_u8(a,uint32(l0-28)))
h=int32(*_u8(a,uint32(l0-30)))
b=2
i=h+b
j=int32(*_u8(a,uint32(l0-29)))
c=1
d=int32(uint32(o+(i+j<<(uint(c)%32)))>>(uint(b)%32))
*_u8(a,uint32(l0)+99)=uint8(d)
k=int32(*_u8(a,uint32(l0-31)))
l=k+b
e=int32(uint32(j+(l+h<<(uint(c)%32)))>>(uint(b)%32))
*_u8(a,uint32(l0)+98)=uint8(e)
n=int32(*_u8(a,uint32(l0-32)))
f=int32(uint32(i+n+k<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l0)+97)=uint8(f)
p=int32(*_u8(a,uint32(l0-33)))
g=int32(uint32(l+p+n<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l0)+96)=uint8(g)
*_u8(a,uint32(l0)+67)=uint8(d)
*_u8(a,uint32(l0)+66)=uint8(e)
*_u8(a,uint32(l0)+65)=uint8(f)
*_u8(a,uint32(l0)+64)=uint8(g)
*_u8(a,uint32(l0)+35)=uint8(d)
*_u8(a,uint32(l0)+34)=uint8(e)
*_u8(a,uint32(l0)+33)=uint8(f)
*_u8(a,uint32(l0)+32)=uint8(g)
*_u8(a,uint32(l0)+3)=uint8(d)
*_u8(a,uint32(l0)+2)=uint8(e)
*_u8(a,uint32(l0)+1)=uint8(f)
*_u8(a,uint32(l0))=uint8(g)
return
}
func Fn29967(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,A,l,c,B,n,C,o,p,e,f,g,h,q,r int32
var i,s,t,u,d,v,w,x,j,y,z int32
var D int64
k=0
b= *_i32(a,uint32(l0)+8)
if k<b{A= *_i32(a,uint32(l0)+52)
l=A*b
c=k
for{if c<l{D=int64(*_u32(a,uint32(l0)+12))
B= *_i32(a,uint32(l0)+80)
n= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(l0)+36)
o=0
p=o
e=o
f=c
g=c
for{h=p+C
if h<=0{v=h
w=e
x=g
j=0
}else{q=h
r=e
i=g
for{s=i+b
t=int32(*_u8(a,uint32(l1+i)))
u=r+t
d=q-n
if 0<d{q=d
r=u
i=s
continue
}
break
break
}
v=d
w=u
x=s
j=d*t
}
*_i32(a,uint32(B+f<<2))=j+w*n
y=b+f
if y<l{p=v
e=base.I32_wrap_i64(int64(uint64(D*base.I64_extend_i32_u(0-j)+2147483648)>>32))
f=y
g=x
continue
}
break
break
}
}else{}
z=c+1
if z!=b{c=z
continue
}
break
break
}
}else{}
return
}
func Fn29997(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,g,r,h,i,s,j,k,t,l,n,o,u,v int32
var w,x,y,p,f,c,q,z,A,B,C int32
d=0
if l2<=d{goto a
}
if l2!=1{goto b
}
c=l0
q=d
c:z=int32(*_u8(a,uint32(c)))
A=int32(*_u8(a,uint32(c)+1))
B=int32(*_u8(a,uint32(c)+2))
C=int32(uint32(z*16839+A*33059+B*6420+1081344)>>16)
*_u8(a,uint32(l1+q))=uint8(C)
a:return
b:b=l0
e=d
d:g=l1+e
r=int32(*_u8(a,uint32(b)))
h=16839
i=1
s=int32(*_u8(a,uint32(b+i)))
j=33059
k=2
t=int32(*_u8(a,uint32(b+k)))
l=6420
n=1081344
o=16
u=int32(uint32(r*h+s*j+t*l+n)>>(uint(o)%32))
*_u8(a,uint32(g))=uint8(u)
v=int32(*_u8(a,uint32(b+3)))
w=int32(*_u8(a,uint32(b+4)))
x=int32(*_u8(a,uint32(b+5)))
y=int32(uint32(v*h+w*j+x*l+n)>>(uint(o)%32))
*_u8(a,uint32(g+i))=uint8(y)
p=b+6
f=e+k
if l2&2147483646!=f{b=p
e=f
goto d
}
if l2&1==0{goto a
}
c=p
q=f
goto c
}
func Fn29998(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,g,h,r,i,j,s,k,t,l,n,o,u,v int32
var w,x,y,p,f,c,q,z,A,B,C int32
d=0
if l2<=d{goto a
}
if l2!=1{goto b
}
c=l0
q=d
c:z=int32(*_u8(a,uint32(c)+2))
A=int32(*_u8(a,uint32(c)+1))
B=int32(*_u8(a,uint32(c)))
C=int32(uint32(z*16839+A*33059+B*6420+1081344)>>16)
*_u8(a,uint32(l1+q))=uint8(C)
a:return
b:b=l0
e=d
d:g=l1+e
h=2
r=int32(*_u8(a,uint32(b+h)))
i=16839
j=1
s=int32(*_u8(a,uint32(b+j)))
k=33059
t=int32(*_u8(a,uint32(b)))
l=6420
n=1081344
o=16
u=int32(uint32(r*i+s*k+t*l+n)>>(uint(o)%32))
*_u8(a,uint32(g))=uint8(u)
v=int32(*_u8(a,uint32(b+5)))
w=int32(*_u8(a,uint32(b+4)))
x=int32(*_u8(a,uint32(b+3)))
y=int32(uint32(v*i+w*k+x*l+n)>>(uint(o)%32))
*_u8(a,uint32(g+j))=uint8(y)
p=b+6
f=e+h
if l2&2147483646!=f{b=p
e=f
goto d
}
if l2&1==0{goto a
}
c=p
q=f
goto c
}
func Fn30001(m*base.Module,l0 int32)int32{a:=m.M
var b,s,f,t,g,u,h,v,i,d,w,x,y,j,k,l int32
var z,A,n,o,B,p,e,C,D,E,q,r,c int32
b=0
if l0==b{c=b
goto a
}
s= *_i32(a,uint32(l0))
if s!=0{goto c
}
l= *_i32(a,uint32(l0)+36)
if l==0{c=b
goto a
}
z= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+12)
o= *(*int32)(unsafe.Add(a,_consts[203]))
B= *(*int32)(unsafe.Add(a,_consts[204]))
if o!=B{goto d
}
e:if n<=0{c=b
goto a
}
p=n+1
e=l
f:C= *(*int32)(unsafe.Add(a,_consts[205]))
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,e,A)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{goto g
}
q=1
r=p-q
if q<r{p=r
e=e+z
goto f
}
h:c=0
a:return c
c:f= *_i32(a,uint32(l0)+52)
if f==0{c=b
goto a
}
t= *_i32(a,uint32(l0)+56)
g= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+8)
h= *(*int32)(unsafe.Add(a,_consts[203]))
v= *(*int32)(unsafe.Add(a,_consts[204]))
if h!=v{goto i
}
j:if g<=0{c=b
goto a
}
i=g+1
d=f+3
k:w= *(*int32)(unsafe.Add(a,_consts[206]))
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,u)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto l
}
j=1
k=i-j
if j<k{i=k
d=d+t<<2
goto k
}
goto h
i: *(*int32)(unsafe.Add(a,_consts[207]))=18828
*(*int32)(unsafe.Add(a,_consts[208]))=18829
*(*int32)(unsafe.Add(a,_consts[209]))=18830
*(*int32)(unsafe.Add(a,_consts[210]))=18831
*(*int32)(unsafe.Add(a,_consts[211]))=18832
*(*int32)(unsafe.Add(a,_consts[212]))=18833
*(*int32)(unsafe.Add(a,_consts[213]))=18834
*(*int32)(unsafe.Add(a,_consts[214]))=18835
*(*int32)(unsafe.Add(a,_consts[215]))=18836
*(*int32)(unsafe.Add(a,_consts[205]))=18837
*(*int32)(unsafe.Add(a,_consts[206]))=18838
*(*int32)(unsafe.Add(a,_consts[216]))=18839
*(*int32)(unsafe.Add(a,_consts[204]))=h
goto j
b:return 0
l:return 1
d: *(*int32)(unsafe.Add(a,_consts[207]))=18828
*(*int32)(unsafe.Add(a,_consts[208]))=18829
*(*int32)(unsafe.Add(a,_consts[209]))=18830
*(*int32)(unsafe.Add(a,_consts[210]))=18831
*(*int32)(unsafe.Add(a,_consts[211]))=18832
*(*int32)(unsafe.Add(a,_consts[212]))=18833
*(*int32)(unsafe.Add(a,_consts[213]))=18834
*(*int32)(unsafe.Add(a,_consts[214]))=18835
*(*int32)(unsafe.Add(a,_consts[215]))=18836
*(*int32)(unsafe.Add(a,_consts[205]))=18837
*(*int32)(unsafe.Add(a,_consts[206]))=18838
*(*int32)(unsafe.Add(a,_consts[216]))=18839
*(*int32)(unsafe.Add(a,_consts[204]))=o
goto e
g:return 1
}
func Fn30067(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,i,c,g,j,k,l,n,o,p,d,q,h,r,s int32
var e,t int32
f=0
if l1<=f{goto a
}
if l1!=1{goto b
}
r=f
c:s=l0+r<<2
e= *_i32(a,uint32(s))
t=int32(uint32(e)>>8)
*_i32(a,uint32(s))=(e-t)&255|e&-16711936|(e-t<<16)&16711680
a:return
b:b=l0
i=f
d:c= *_i32(a,uint32(b))
g=8
j=int32(uint32(c)>>(uint(g)%32))
k=255
l= -16711936
n=16
o=16711680
*_i32(a,uint32(b))=(c-j)&k|c&l|(c-j<<(uint(n)%32))&o
p=b+4
d= *_i32(a,uint32(p))
q=int32(uint32(d)>>(uint(g)%32))
*_i32(a,uint32(p))=(d-q)&k|d&l|(d-q<<(uint(n)%32))&o
h=i+2
if l1&2147483646!=h{b=b+g
i=h
goto d
}
if l1&1==0{goto a
}
r=h
goto c
}
func Fn30081(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,j,d,k,b,w,e,x,g,l,y,z,n,o,A,B int32
var p,q,C,D,h,r,s,f,i,t,E,F,u,v int32
c=0
if l2<=c{goto a
}
j=l2&3
if 4<=uint32(l2){goto b
}
r=c
c:s=r<<2
f=l1+s
i=l0+s
t=j
d:E= *_i32(a,uint32(f))
F= *_i32(a,uint32(i))
*_i32(a,uint32(f))=E+F
u=4
v=t-1
if v!=0{f=f+u
i=i+u
t=v
goto d
}
a:return
b:d=c
k=c
e:b=l1+d
w= *_i32(a,uint32(b))
e=l0+d
x= *_i32(a,uint32(e))
*_i32(a,uint32(b))=w+x
g=4
l=b+g
y= *_i32(a,uint32(l))
z= *_i32(a,uint32(e+g))
*_i32(a,uint32(l))=y+z
n=8
o=b+n
A= *_i32(a,uint32(o))
B= *_i32(a,uint32(e+n))
*_i32(a,uint32(o))=A+B
p=12
q=b+p
C= *_i32(a,uint32(q))
D= *_i32(a,uint32(e+p))
*_i32(a,uint32(q))=C+D
h=k+g
if l2&2147483644!=h{d=d+16
k=h
goto e
}
if j==0{goto a
}
r=h
goto c
}
func Fn30129(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,j,b,B,k,C,l int64
var n,D,o,p,q,E,r,s,t,u,d,v,w,F,c,x int32
var G,e,y,z,A int32
f=0
n=0
g=base.I64_extend_i32_s(l2)*base.I64_extend_i32_s(l1)
D= *_i32(a,uint32(l0)+60)
if D!=0{goto b
}
E= *_i32(a,uint32(l0)+52)
if E==0{i=f
u=n
j=0
goto c
}
h=f
r=n
d:s=3
t=2
i=h
u=r
j=base.I64_extend_i32_u(int32(uint32(l2+s)>>(uint(t)%32)))*base.I64_extend_i32_u(int32(uint32(l1+s)>>(uint(t)%32)))
c:b=j+(i+g)+16
d= *_i32(a,uint32(l0)+24)
if d!=0{goto e
}
f:Fn38023(m,d)
a=m.M
k=0
*_i64(a,uint32(l0)+24)=k
v=4
w=0
if b!=k{goto g
}
h:F=Fn38022(m,v*base.I32_wrap_i64(b))
a=m.M
c=F
a:if c==0{goto i
}
*_u32(a,uint32(l0)+28)=uint32(b)
*_i32(a,uint32(l0)+24)=c
*_i32(a,uint32(l0)+12)=0
e=c
j: *_i32(a,uint32(l0)+32)=l1
*_i32(a,uint32(l0)+8)=e
y=2
z= -32
A=(e+base.I32_wrap_i64(g)<<(uint(y)%32)+31)&z
*_i32(a,uint32(l0)+16)=A
*_i32(a,uint32(l0)+20)=(A+u<<(uint(y)%32)+28)&z
return 1
b:o=2
p=l1<<1+o
q=int32(uint32(p)>>(uint(o)%32))+p
h=base.I64_extend_i32_u(q)
r=q
goto d
e:B=int64(*_u32(a,uint32(l0)+28))
if uint64(b)<=uint64(B){e=d
goto j
}
goto f
g:C=base.I64_div_u_s(int64(2147418112),b)
l=base.I64_extend_i32_u(v)
if 4294967295<uint64(b*l){c=w
goto a
}
if uint64(C)<uint64(l){c=w
goto a
}
goto h
i:x= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(x)+92)
if G==0{goto k
}
l:return 0
k: *_i32(a,uint32(x)+92)=1
goto l
}
func Fn30195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var f,b,c,g,h,i,j,k,l,n,d,e,o,p,a,q int32
var r,s,t,u,v,w,x int32
if l5<=0{}else{f=l5&3
if f==0{k=l0
l=l2
n=l5
}else{b=l0
c=l2
g=f
for{if l4!=0{base.MemoryCopy(m,c,b,l4)
}else{}
h=c+l3
i=b+l1
j=g-1
if j!=0{b=i
c=h
g=j
continue
}
break
break
}
k=i
l=h
n=l5& -4
}
if uint32(l5)<4{}else{d=k
e=l
o=n+4
for{p=0
a=base.B2i32(l4==p)
if a==p{base.MemoryCopy(m,e,d,l4)
}else{}
q=d+l1
r=e+l3
if a==0{base.MemoryCopy(m,r,q,l4)
}else{}
s=q+l1
t=r+l3
if a==0{base.MemoryCopy(m,t,s,l4)
}else{}
u=s+l1
v=t+l3
if a==0{base.MemoryCopy(m,v,u,l4)
}else{}
w=4
x=o-w
if w<x{d=u+l1
e=v+l3
o=x
continue
}
break
break
}
}
}
return
}
func Fn30742(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,d,c,b,g,h,r,s,i,j,t,u,k,l int32
var e,n,v,w,x,f,y,z,A int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
if l0!=0{goto d
}
e:A=m.G0
m.G0=A+32
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(l0)+4)
if c!=0{goto f
}
f=d
g:if f!=0{goto h
}
b: *_i32(a,uint32(l0)+20)=0
goto e
f:if c!=1{goto i
}
e=d
j:n= *_i32(a,uint32(e))
if n!=0{goto k
}
l: *_i32(a,uint32(e))=0
m:x= *_i32(a,uint32(l0)+20)
f=x
goto g
i:b=d
g=c& -2
n:h= *_i32(a,uint32(b))
if h!=0{goto o
}
p: *_i32(a,uint32(b))=0
i=b+4
j= *_i32(a,uint32(i))
if j!=0{goto q
}
r: *_i32(a,uint32(i))=0
k=b+8
l=g-2
if l!=0{b=k
g=l
goto n
}
if c&1==0{goto m
}
e=k
goto j
o:r= *_i32(a,uint32(l1)+8)
m.T0[r].(func(*base.Module,int32,int32))(m,l1,h)
a=m.M
s=m.ExcPending
if s==0{goto p
}
a:return
q:t= *_i32(a,uint32(l1)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,l1,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto r
k:v= *_i32(a,uint32(l1)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,l1,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto l
h:y= *_i32(a,uint32(l1)+8)
m.T0[y].(func(*base.Module,int32,int32))(m,l1,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn30877(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,c,j,d,k,l,n,o,p,q,e,r,s int32
var t,u,v,w,x,y,f,z,A int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0!=0{goto d
}
e:A=m.G0
m.G0=A+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l0)+580)
c= *_i32(a,uint32(l0)+104)
j= *_i32(a,uint32(l0)+100)
d= *_i32(a,uint32(l0)+764)
if d!=0{goto f
}
g:if b!=0{goto h
}
b:p= *_i32(a,uint32(l0)+104)
Fn30820(m,p,l0+820)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+816)=0
e= *_i32(a,uint32(l0)+104)
r= *_i32(a,uint32(e)+28)
s= *_i32(a,uint32(l0)+840)
Fn30730(m,r,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+840)=0
Fn30820(m,e,l0+824)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+756)
Fn30730(m,j,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(l0)+752)=0
Fn30820(m,c,l0+740)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn30820(m,c,l0+748)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
*_i32(a,uint32(l0)+744)=f
*_i32(a,uint32(l0)+736)=f
Fn30878(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
f:k= *_i32(a,uint32(l0)+760)
m.T0[d].(func(*base.Module,int32))(m,k)
a=m.M
l=m.ExcPending
if l==0{goto g
}
a:return
h:n= *_i32(a,uint32(b)+12)
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn31001(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,c,l,n,o,d,p,e,f,x,h,y,q,z,r int32
var A,i,s,t,j,k,u,B,v,w int32
g=0
b= *_i32(a,uint32(l0)+532)
if b==g{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto a
}
l=c&3
n= *_i32(a,uint32(b)+136)
o= *_i32(a,uint32(b)+140)
if 4<=uint32(c){goto c
}
s=g
d:t=s<<2
j=o+t
k=t+n
u=l
e:B= *_i32(a,uint32(j))
*_i32(a,uint32(k))=B
v=4
w=u-1
if w!=0{j=j+v
k=k+v
u=w
goto e
}
a:return 0
b:return 6
c:d=0
p=g
f:e=d+n
f=d+o
x= *_i32(a,uint32(f))
*_i32(a,uint32(e))=x
h=4
y= *_i32(a,uint32(f+h))
*_i32(a,uint32(e+h))=y
q=8
z= *_i32(a,uint32(f+q))
*_i32(a,uint32(e+q))=z
r=12
A= *_i32(a,uint32(f+r))
*_i32(a,uint32(e+r))=A
i=p+h
if c&-4!=i{d=d+16
p=i
goto f
}
if l==0{goto a
}
s=i
goto d
}
func Fn31071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,C,D,E,c,F,p,G,i,q,r,j,s,H,I,J int32
var t,e,u,K,v,L,N,w,O,f,x,P,Q,R,S,T int32
var U,k,g,l,y,z,h,A,B,n,V,b,o,W int32
d=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
c= *_i32(a,uint32(l0)+760)
F=int32(*_u8(a,uint32(c)+24))
if F==2{goto g
}
w= *_i32(a,uint32(c)+3080)
if w==0{goto h
}
O= *_i32(a,uint32(c)+1188)
f=int32(*_u16(a,uint32(O+l1<<1)))
if f==65535{b=d
goto a
}
if 391<=uint32(f){goto i
}
S= *_i32(a,uint32(w)+20)
T=m.T0[S].(func(*base.Module,int32)int32)(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
k=T
j:if k==0{b=d
goto a
}
if uint32(l3)<2{n=l2
goto d
}
g=l2
l=k
y=l3
k:z=int32(*_u8(a,uint32(l)))
if z==0{n=g
goto d
}
*_u8(a,uint32(g))=uint8(z)
h=1
A=g+h
B=y-h
if uint32(h)<uint32(B){g=A
l=l+h
y=B
goto k
}
n=A
d:V=0
*_u8(a,uint32(n))=uint8(V)
b=d
a:o=b
e:W=m.G0
m.G0=W+32
return o
f:base.Wasm_trap_unreachable()
for{}
g:p=11
G= *_i32(a,uint32(l0)+96)
i= *_i32(a,uint32(G)+4)
if i==0{goto l
}
q= *_i32(a,uint32(i)+16)
if q==0{goto m
}
r=i+20
j=r
n:s= *_i32(a,uint32(j))
H= *_i32(a,uint32(s))
I= *_i32(a,uint32(H)+8)
J=Fn37990(m,I,8482298)
a=m.M
if J==0{goto o
}
t=j+4
if uint32(t)<uint32(r+q<<2){j=t
goto n
}
e=0
c:u=Fn30793(m,e,8518190,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if u==0{b=p
goto a
}
v= *_i32(a,uint32(u))
if v==0{b=p
goto a
}
L=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
o=L
goto e
l:e=0
goto c
m:e=0
goto c
o:e=s
goto c
b:return 0
h:o=11
goto e
i:x=f-391
P= *_i32(a,uint32(c)+1356)
if uint32(P)<=uint32(x){b=d
goto a
}
Q= *_i32(a,uint32(c)+1360)
R= *_i32(a,uint32(Q+x<<2))
k=R
goto j
}
func Fn31208(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,r,s,j,t,u,k,b,v,w,l int32
var n,x,y,z,A,o,p,B,C,q,D,E,c int32
d=0
if 65535<uint32(l1){c=d
goto a
}
e= *_i32(a,uint32(l0)+16)
f=e+518
g=e+6
h=int32(uint32(l1)>>8)
if h==0{goto b
}
j=g+h<<1
t=int32(*_u8(a,uint32(j)))
u=int32(*_u8(a,uint32(j)+1))
k=t<<8|u&248
if k==0{c=d
goto a
}
b=f+k
c:v=int32(*_u8(a,uint32(b)+1))
w=int32(*_u8(a,uint32(b)))
l=8
n=l1&255-(v|w<<(uint(l)%32))
x=int32(*_u8(a,uint32(b)+3))
y=int32(*_u8(a,uint32(b)+2))
if uint32(x|y<<(uint(l)%32))<=uint32(n){c=d
goto a
}
z=int32(*_u8(a,uint32(b)+7))
A=int32(*_u8(a,uint32(b)+6))
o=z|A<<8
if o==0{c=d
goto a
}
p=b+6+o+n<<1
B=int32(*_u8(a,uint32(p)))
C=int32(*_u8(a,uint32(p)+1))
q=B<<8|C
if q==0{c=d
goto a
}
D=int32(*_u8(a,uint32(b)+5))
E=int32(*_u8(a,uint32(b)+4))
c=(q+(D|E<<8))&65535
a:return c
b:i=g+l1<<1
r=int32(*_u8(a,uint32(i)+1))
s=int32(*_u8(a,uint32(i)))
if r|s==0{b=f
goto c
}
c=d
goto a
}
func Fn31242(m*base.Module,l0 int32){a:=m.M
var d,k,s,t,u,b,e,f,l,g,n,o,c,h,p,i int32
var q,j,v,r,w int32
d= *_i32(a,uint32(l0)+44)
k= *_i32(a,uint32(l0)+48)
if uint32(d)<uint32(k){goto b
}
c:w=0
*_u8(a,uint32(l0)+32)=uint8(w)
return
b:s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(l0)+36)
u= *_i32(a,uint32(l0))
b=s+d*12
e=d
f=t+1
d:l=16
g= *_i32(a,uint32(b+l))
n=8
o=int32(uint32((g^base.I32_rotr(g,l))&-16711936)>>(uint(n)%32))^base.I32_rotr(g,n)
if uint32(o)<uint32(f){goto e
}
c=o
f:h= *_i32(a,uint32(b+20))
p=8
if uint32(int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(h,p))<uint32(c){goto a
}
i= *_i32(a,uint32(b+24))
q=8
j=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(i,q)
if j==0{goto a
}
v= *_i32(a,uint32(u)+16)
if!(uint32(v)<=uint32(j)){*_i32(a,uint32(l0)+44)=e
*_i32(a,uint32(l0)+40)=j
*_i32(a,uint32(l0)+36)=c
return
}
a:r=e+1
if k!=r{b=b+12
e=r
f=c
goto d
}
goto c
e:c=f
goto f
}
func Fn31281(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,q,r,s,f,t,g,u,h,i,j,b,v,k,l,w int32
var d,c,n,e,o,x,y,z int32
switch l1{case 0:goto d
case 1:goto e
default:}
h=142
i=int32(*_u16(a,uint32(l0)+152))
if i==0{e=h
goto b
}
j= *_i32(a,uint32(l0)+156)
b=j
f:v= *_i32(a,uint32(b))
if l1==v{goto g
}
h:l=b+16
if uint32(l)<uint32(j+i<<4){b=l
goto f
}
e=h
b:return e
c:x= *_i32(a,uint32(l0)+104)
y=Fn30816(m,x,d,l3,o)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
return y
a:if l4==0{goto j
}
n= *_i32(a,uint32(l4))
if n!=0{o=n
goto c
}
*_i32(a,uint32(l4))=c
e=0
goto b
e:r=int32(*_u16(a,uint32(l0)+152))
s= *_i32(a,uint32(l0)+144)
f=int32(*_u16(a,uint32(l0)+4))
t= *_i32(a,uint32(l0)+140)
if f<t{goto k
}
g=0
l:u= *_i32(a,uint32(s+g<<2))
d=u+l2
c=r<<4|12
goto a
d:p= *_i32(a,uint32(l0)+104)
q= *_i32(a,uint32(p)+4)
d=l2
c=q
goto a
k:g=f
goto l
m:w= *_i32(a,uint32(b+8))
d=w+l2
c=k
goto a
g:k= *_i32(a,uint32(b+12))
if k!=0{goto m
}
goto h
j:o=c
goto c
i:return 0
}
func Fn31446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,o,d,e,f,p,q,g,c,b,h,r,s,t int32
var u,v,y,z,i,w,j,x,A,B,C,D int32
k=0
l= *_i32(a,uint32(l0)+4)
n=k-l
o= *_i32(a,uint32(l0))
d=l3&n>>(uint(o)%32)
if d<k{goto a
}
e=(l+l2-1)&n>>(uint(o)%32)
f= *_i32(a,uint32(l0)+108)
if f<e{goto a
}
p= *_i32(a,uint32(l0)+120)
q=0
if q<e{goto c
}
g=q
d:c=int32(uint32(g)>>3)
b=p+c
if d<f{goto e
}
h=f
f:r=7
s=int32(-128)>>(uint(h&r)%32)
t=int32(base.Ui32(int32(255))>>(uint(g&r)%32))
u=h>>3
v=u-c
if 0<v{goto g
}
C=int32(*_u8(a,uint32(b)))
D=C|t&s
*_u8(a,uint32(b))=uint8(D)
a:return
c:g=e
goto d
e:h=d
goto f
g:y=int32(*_u8(a,uint32(b)))
z=y|t
*_u8(a,uint32(b))=uint8(z)
if v==1{goto h
}
i=u-1
w=i-c
if w==0{j=i
goto b
}
base.MemoryFill(m,b+1,int32(255),w)
j=i
b:x=j+p
A=int32(*_u8(a,uint32(x)+1))
B=A|s
*_u8(a,uint32(x)+1)=uint8(B)
return
h:j=c
goto b
}
func Fn31686(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,c,r,d,s,t,u,e,v,f,g,h,i,w int32
var j,x,y,z,k,A,B,C,l,D,E,b,n,F int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
c=0
r= *_i32(a,uint32(l2))
if c<r{b=c
goto a
}
if 24<=uint32(l1){goto e
}
d=int32(*_u8(a,uint32(l0)+140))
if d&1==0{goto f
}
j=d
g:if j&2==0{goto h
}
b:E= *_i32(a,uint32(l0+l1<<2)+4)
b=E
a:n=b
i:F=m.G0
m.G0=F+32
return n
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l2))=1
n=0
goto i
f:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+124)
m.T0[t].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
e=0
v= *_i32(a,uint32(l2))
if e<v{b=e
goto a
}
f=int32(*_u8(a,uint32(l0)+140))
if f&20==4{goto j
}
g= -12
k:h=g&f|1
*_u8(a,uint32(l0)+140)=uint8(h)
i=0
w= *_i32(a,uint32(l2))
if i<w{b=i
goto a
}
j=h
goto g
c:return 0
j:g= -10
goto k
h:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+128)
m.T0[y].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
k=0
A= *_i32(a,uint32(l2))
if k<A{b=k
goto a
}
B=int32(*_u8(a,uint32(l0)+140))
C=B|6
*_u8(a,uint32(l0)+140)=uint8(C)
l=0
D= *_i32(a,uint32(l2))
if l<D{b=l
goto a
}
goto b
goto b
}
func Fn31768(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,q,b,r,h,s,t,f,u,v,i,w,x,y,z,d int32
var A,B,e,j,C,k,l,n,o,D,c int32
var p int64
g=0
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l1))
if g<r{c=g
goto a
}
h=1
s=int32(*_i8(a,uint32(l0+101)))
t=int32(*_i8(a,uint32(l0+100)))
if t<s{goto c
}
f=0
d:u=int32(*_i8(a,uint32(l0+100+f)))
v=int32(*_i8(a,uint32(l0+119)))
if v<u{goto e
}
i=19
f:if i==19{goto g
}
y=int32(*_i8(a,uint32(l0)+100))
if 0<y{goto h
}
d=h
i: *_i32(a,uint32(b)+8)=d
A=int32(*_i8(a,uint32(l0)+101))
if 0<A{goto j
}
e=1
k: *_i32(a,uint32(b)+12)=e
j=d+ -1
*_i32(a,uint32(b+8))=j
if 1^base.B2i32(j<d)!=0{goto b
}
C= *_i32(a,uint32(b)+8)
p=base.I64_extend_i32_s(int32(60))*base.I64_extend_i32_s(C)
*_u32(a,uint32(b+8))=uint32(p)
if uint64(p-2147483648)<18446744069414584320{goto b
}
k= *_i32(a,uint32(b)+8)
l=e+k
*_i32(a,uint32(b+12))=l
if base.B2i32(k<0)^base.B2i32(l<e)!=0{goto b
}
n= *_i32(a,uint32(b)+12)
o=n+ -2637
*_i32(a,uint32(b+12))=o
if 1^base.B2i32(o<n)==0{goto l
}
b: *_i32(a,uint32(l1))=1
c=0
a:m.G0=b+16
return c
c:f=h
goto d
e:i=f
goto f
g:w=int32(*_i8(a,uint32(l0)+119))
if w<=0{c=1
goto a
}
x= *_i32(a,uint32(l0)+80)
c=x
goto a
h:z= *_i32(a,uint32(l0)+4)
d=z
goto i
j:B= *_i32(a,uint32(l0)+8)
e=B
goto k
l:D= *_i32(a,uint32(b)+12)
c=D
goto a
}
func Fn31791(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,S,T,U,V,W,v,X,Y,w,g,h,x,y,c,f int32
var i,j,d,z,A,k,B,l,n,o,C,p,q,D,E,F int32
var G,r,H,e,s,I,J,K,L,N,Z,aa,ab,b,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,O,ao,P,ap,aq,t int32
var ar,as,at,Q,R,au int32
u=0
S=m.G0
T=m.G4
if S-T<65536{goto d
}
U=m.G0
m.G0=U-32
V= *_i32(a,uint32(l1))
if V<=0{goto e
}
Q=u
f:R=Q
g:au=m.G0
m.G0=au+32
return R
d:base.Wasm_trap_unreachable()
for{}
e:W=25831280
v= *(*int32)(unsafe.Add(a,_consts[217]))
if v== -1{goto h
}
X=int32(*_i8(a,uint32(l0)+104))
Y=int32(*_i8(a,uint32(l0)+105))
w=v
g=25831284
h=0
i:x=W+h*384
y=0
c=w
f=24
i=g
j=y
d=y
j:z=base.B2i32(31<c)<<2
A= *_i32(a,uint32(z+(x+j<<5)))
if A== -1{goto k
}
k=0
B=A
l=z+i
l:n=int32(*_i8(a,uint32(B+(l0+100))))
if n==0{e=f
s=d
goto b
}
if n<k{goto m
}
o=n
n:C= *_i32(a,uint32(l))
if C!= -1{k=o
B=C
l=l+4
goto l
}
p=o
o:if p<=d{e=f
s=d
goto b
}
if c<32{goto p
}
q=c&31
D=base.B2i32(q!=5)|base.B2i32(base.I32_extend8_s(X)<base.I32_extend8_s(Y))
if D!=0{goto q
}
E=f
r:if D!=0{goto s
}
F=5
t:G=F
r=E
u:if G==r{goto v
}
H=d
w:e=r
s=H
b:I=j+1
J= *_i32(a,uint32(x+I<<5))
if J!= -1{c=J
f=e
i=i+32
j=I
d=s
goto j
}
K=h+1
L= *_i32(a,uint32(K*384)+uint32(_consts[217]))
if L!= -1{goto x
}
y:N=e
z:if N==2{goto A
}
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(aa)+12)
b=m.T0[ab].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn31688(m,b,2,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn31688(m,b,22,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn31688(m,b,5,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+96)
ah= *_i32(a,uint32(b))
ai= *_i32(a,uint32(ah)+36)
m.T0[ai].(func(*base.Module,int32,int32,int32,int32))(m,b,2,ag,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1))
if 0<ak{t=u
goto c
}
al=Fn31686(m,b,22,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=1
*_u8(a,uint32(l0)+122)=uint8(an)
*_i32(a,uint32(l0)+92)=al
O=Fn31686(m,b,2,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
P=0
ap= *_i32(a,uint32(l1))
if P<ap{t=P
goto c
}
aq=1
*_u8(a,uint32(l0)+102)=uint8(aq)
*_i32(a,uint32(l0)+12)=O
t=O
c:ar= *_i32(a,uint32(b))
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32))(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Q=t
goto f
h:N=24
goto z
k:p=0
goto o
m:o=k
goto n
p:G=c
r=c
goto u
q:E=q
goto r
s:F=q
goto t
v:H=p
goto w
x:if e==24{w=L
g=g+384
h=K
goto i
}
goto y
A:Z= *_i32(a,uint32(l0)+12)
R=Z
goto g
a:return 0
}
func Fn32154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,l,n,c,o,p,q,g,r,b,d,h,s,t,u int32
var v,w,x,y int32
var i,e,f int64
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l3))
if n<=0{goto f
}
c:y=m.G0
m.G0=y+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if base.B2i32(l1!=23)&base.B2i32(l1!=2)==0{goto g
}
Fn31701(m,l0,l1,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
g:c=Fn31686(m,l0,2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn31686(m,l0,1,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=12
e=base.I64_rem_s(base.I64_extend_i32_s(p)*i+17,int64(19))
if e<0{goto h
}
f=i
i:if e<f{goto j
}
g=13
k:r=base.I32_rem_s(l2,g)
b=c+r
if f<=e{d=b
goto d
}
if l2<=0{goto b
}
if 4<c{goto b
}
if b<5{goto b
}
d=b+1
d:h=13
s=base.I32_rem_s(d+h,h)
Fn31688(m,l0,2,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+204)
m.T0[v].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
w=m.ExcPending
if w==0{goto c
}
a:return
h:f= -7
goto i
j:g=12
goto k
b:d=b-base.B2i32(l2<0)&base.B2i32(b<6)&base.B2i32(5<c)
goto d
}
func Fn32365(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,q,a,g,r,s,t,h,u,i,v,j,e,w,f,k int32
var l,x,n,y,z,o,A,d,B,C,D,E,p int32
_,_=B,D
c=0
q=m.G0
a=q-144
m.G0=a
g=Fn15043(m,l1,25842296,25853244,c)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
if g!=0{goto c
}
p=c
d:m.G0=a+144
return p&1
a:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+140))=0
Fn32713(m,a+76,l0+80,a+140)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn32713(m,a+12,g+80,a+140)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
h=int32(*(*uint16)(unsafe.Add(b,uint32(a)+80)))
if h&1!=0{goto e
}
i=int32(*(*uint16)(unsafe.Add(b,uint32(a)+16)))
if i&1!=0{d=c
goto b
}
v= *(*int32)(unsafe.Add(b,uint32(a)+84))
j=base.I32_extend16_s(h)
if j<0{goto f
}
e=j>>5
g:w= *(*int32)(unsafe.Add(b,uint32(a)+20))
f=base.I32_extend16_s(i)
if f<0{goto h
}
k=f>>5
i:if e!=k{d=c
goto b
}
l=a+76
x= *(*int32)(unsafe.Add(b,uint32(a)+28))
if f&2!=0{goto j
}
n=x
k:y= *(*int32)(unsafe.Add(b,uint32(l)+16))
z=int32(*(*uint16)(unsafe.Add(b,uint32(l)+4)))
if z&2!=0{goto l
}
o=y
m:A=Fn37983(m,o,n,e<<1)
b=m.M
d=base.B2i32(base.B2i32(A==0)!=0)
b:B=Fn35521(m,a+12)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn35521(m,a+76)
b=m.M
E=m.ExcPending
if E!=0{goto a
}
p=d
goto d
e:u=int32(*(*uint16)(unsafe.Add(b,uint32(a)+16)))
d=u
goto b
f:e=v
goto g
h:k=w
goto i
j:n=a+18
goto k
l:o=a+82
goto m
}
func Fn32443(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,o,d,e,B,C,D,p,f,g,E,F,G,q,r,s int32
var j,t,u,H,v,w,k,I,x,l,h,J,K,L,y,n int32
var i,N,O,P,Q,b,R,c,S,T,U,V,W,X,Y,Z int32
var z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=A
aa= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=aa
o=16
d=l0+o
e=l1+o
B= *_i32(a,uint32(e)+4)
*_i32(a,uint32(d)+4)=B
*_i32(a,uint32(d))=25849780
C=int32(*_u16(a,uint32(e)+8))
*_u16(a,uint32(d)+8)=uint16(C)
D=int32(*_u8(a,uint32(e)+10))
*_u8(a,uint32(d)+10)=uint8(D)
*_i32(a,uint32(e)+4)=0
p=28
f=l0+p
g=l1+p
E= *_i32(a,uint32(g)+4)
*_i32(a,uint32(f)+4)=E
*_i32(a,uint32(f))=25849780
F=int32(*_u16(a,uint32(g)+8))
*_u16(a,uint32(f)+8)=uint16(F)
G=int32(*_u8(a,uint32(g)+10))
*_u8(a,uint32(f)+10)=uint8(G)
*_i32(a,uint32(g)+4)=0
q=40
base.MemoryCopy(m,l0+q,l1+q,int32(69))
r=112
s=l0+r
j=l1+r
t= *_i32(a,uint32(j))
*_i32(a,uint32(s))=t
u=1
if uint32(t-u)<=uint32(u){goto b
}
c:ab= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+128)=ab
ac= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+120)=ac
v=136
w=l0+v
k=l1+v
ad= *_i64(a,uint32(k))
*_i64(a,uint32(w))=ad
I= *_i32(a,uint32(k)+8)
*_i32(a,uint32(w)+8)=I
*_i32(a,uint32(k)+4)=0
x=148
l=l0+x
h=l1+x
J= *_i32(a,uint32(h))
*_i32(a,uint32(l))=J
K=int32(*_u16(a,uint32(h)+4))
*_u16(a,uint32(l)+4)=uint16(K)
L= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l)+8)=L
*_i32(a,uint32(h))=0
y=160
n=l0+y
i=l1+y
N= *_i32(a,uint32(i))
*_i32(a,uint32(n))=N
O=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(n)+4)=uint16(O)
P= *_i32(a,uint32(i)+8)
*_i32(a,uint32(n)+8)=P
*_i32(a,uint32(i))=0
Q= *_i32(a,uint32(l1)+180)
*_i32(a,uint32(l0)+180)=Q
ae= *_i64(a,uint32(l1)+172)
*_i64(a,uint32(l0)+172)=ae
*_i32(a,uint32(l0+184))=25897020
z=188
b=l0+z
R=0
*_u8(a,uint32(b))=uint8(R)
c=l1+z
S=int32(*_u8(a,uint32(c)))
switch S{case 0:goto a
case 1:goto d
case 2:goto e
default:}
base.Wasm_trap_unreachable()
for{}
b:H= *_i32(a,uint32(j)+4)
*_i32(a,uint32(s)+4)=H
*_i32(a,uint32(j)+4)=0
goto c
f:return
a:goto f
d:ag= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=ag
ah= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=ah
ai= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ai
aj= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aj
goto a
e:T=2
*_u8(a,uint32(b))=uint8(T)
U= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+24)=U
V=0
*_u8(a,uint32(c))=uint8(V)
W= *_i32(a,uint32(c)+9)
*_i32(a,uint32(b)+9)=W
af= *_i64(a,uint32(c)+1)
*_i64(a,uint32(b)+1)=af
X=int32(*_u16(a,uint32(c)+17))
*_u16(a,uint32(b)+17)=uint16(X)
Y= *_i32(a,uint32(c)+13)
*_i32(a,uint32(b)+13)=Y
Z= *_i32(a,uint32(c)+19)
*_i32(a,uint32(b)+19)=Z
goto a
}
func Fn32448(m*base.Module,l0 int32){a:=m.M
var e,f,g,d,h,i,j,b,c,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J int32
_,_,_,_,_,_,_,_=o,q,s,u,w,z,F,H
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
d= *_i32(a,uint32(l0)+224)
if d!=0{goto d
}
e:b= *_i32(a,uint32(l0)+236)
if b!=0{goto f
}
g:z=Fn34397(m,l0+184)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn32724(m,l0+160)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn32724(m,l0+148)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn32607(m,l0+136)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn32717(m,l0+112)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn32298(m,l0+28)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn32298(m,l0+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=m.G0
m.G0=J+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h=Fn32446(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,h)
a=m.M
j=m.ExcPending
if j==0{goto e
}
a:return
f:c= *_i32(a,uint32(b)+2388)
if c!=0{goto h
}
b:o=Fn31912(m,b+268)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=25857024
q=Fn35521(m,b+200)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn35521(m,b+136)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,b+72)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
h:k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+4)
m.T0[l].(func(*base.Module,int32))(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn32542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,b,e,f,r,s,t,c,u,v,g,h,i,d,w,j int32
var x,y,k,l,n,z,o,A,B,C,D,E,F,G,H,I int32
var p int64
_,_,_,_,_=s,x,B,E,H
q=m.G0
b=q-32
m.G0=b
e=4
f=Fn31828(m,b+e,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn31828(m,l0+e,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=b+24
u=int32(*_u8(a,uint32(l2)+4))
switch u{case 0:i=9844351
goto b
case 1:goto e
case 2:goto f
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(c))=d
if d==0{goto g
}
w=Fn37997(m,d)
a=m.M
*_i32(a,uint32(c)+4)=w
h:j=0
*_i32(a,uint32(l0)+76)=j
*_i32(a,uint32(l0)+28)=40
*_i32(a,uint32(l0)+24)=l0+33
*_u16(a,uint32(l0)+32)=uint16(j)
p= *_i64(a,uint32(c))
x=Fn34270(m,l0+24,base.I32_wrap_i64(p),base.I32_wrap_i64(int64(uint64(p)>>32)),l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=2
*_u16(a,uint32(l0)+148)=uint16(k)
l=26254004
*_i32(a,uint32(l0)+144)=l
*_u16(a,uint32(l0)+84)=uint16(k)
*_i32(a,uint32(l0)+80)=l
n=l0+80
Fn35503(m,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=l0+144
Fn35503(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn32298(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l3)+2424))
if D!=0{goto i
}
j:G=int32(*_u8(a,uint32(l3)+2425))
if G!=0{goto k
}
d:m.G0=b+32
return l0
b:d=i
goto c
e:i=l2+19
goto b
f:v= *_i32(a,uint32(l2)+28)
g= *_i32(a,uint32(v)+4)
if g!=0{goto l
}
h=9844351
m:d=h
goto c
l:h=g
goto m
g: *_i32(a,uint32(c)+4)=0
goto h
i:E=Fn35527(m,n,l3+516)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto j
k:H=Fn35527(m,o,l3+580)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn32731(m*base.Module,l0 int32)int32{a:=m.M
var g,s,t,u,h,b,i,j,v,k,w,x,y,z,c,l int32
var A,B,C,n,o,d,p,q,D,e,E,F,G,H,f,r int32
var I,J,K,L int32
g=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
*_i32(a,uint32(l0))=25861576
h= *_i32(a,uint32(l0)+52)
if 0<h{goto d
}
e:A=int32(*_u8(a,uint32(l0)+64))
if A!=0{goto f
}
g:n= *_i32(a,uint32(l0)+4)
if 0<n{goto h
}
i:I=int32(*_u8(a,uint32(l0)+16))
if I!=0{goto j
}
b:L=m.G0
m.G0=L+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:b=g
i=h
j=g
k:v= *_i32(a,uint32(l0)+56)
k= *_i32(a,uint32(v+b))
if k!=0{goto l
}
c=i
m:l=j+1
if l<c{b=b+4
i=c
j=l
goto k
}
goto e
l:w=Fn32732(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,w)
a=m.M
y=m.ExcPending
if y==0{z= *_i32(a,uint32(l0)+52)
c=z
goto m
}
a:return 0
f:B= *_i32(a,uint32(l0)+56)
Fn34280(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
h:o=0
d=o
p=o
q=n
n:D= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(D+d))
if e!=0{goto o
}
f=q
p:r=p+1
if r<f{d=d+4
p=r
q=f
goto n
}
goto i
o:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+4)
f=H
goto p
j:J= *_i32(a,uint32(l0)+8)
Fn34280(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn32733(m*base.Module,l0 int32){a:=m.M
var g,s,t,u,h,b,i,j,v,k,w,x,y,z,c,l int32
var A,B,C,n,o,d,p,q,D,e,E,F,G,H,f,r int32
var I,J,K,L,N int32
g=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
*_i32(a,uint32(l0))=25861576
h= *_i32(a,uint32(l0)+52)
if 0<h{goto d
}
e:A=int32(*_u8(a,uint32(l0)+64))
if A!=0{goto f
}
g:n= *_i32(a,uint32(l0)+4)
if 0<n{goto h
}
i:I=int32(*_u8(a,uint32(l0)+16))
if I!=0{goto j
}
b:Fn33742(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=m.G0
m.G0=N+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=g
i=h
j=g
k:v= *_i32(a,uint32(l0)+56)
k= *_i32(a,uint32(v+b))
if k!=0{goto l
}
c=i
m:l=j+1
if l<c{b=b+4
i=c
j=l
goto k
}
goto e
l:w=Fn32732(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,w)
a=m.M
y=m.ExcPending
if y==0{z= *_i32(a,uint32(l0)+52)
c=z
goto m
}
a:return
f:B= *_i32(a,uint32(l0)+56)
Fn34280(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
h:o=0
d=o
p=o
q=n
n:D= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(D+d))
if e!=0{goto o
}
f=q
p:r=p+1
if r<f{d=d+4
p=r
q=f
goto n
}
goto i
o:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+4)
f=H
goto p
j:J= *_i32(a,uint32(l0)+8)
Fn34280(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn32830(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,j,e,k,l,n,f,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,c,E,F,G,d,H int32
var I,J int32
_,_,_,_=s,u,y,A
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
b=i+ -64
m.G0=b
j= *_i32(a,uint32(l0)+4)
e=l1+72
k=Fn32828(m,j,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto b
}
n= *_i32(a,uint32(l0)+8)
f=l1+136
o=Fn32828(m,n,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q=int32(*_u8(a,uint32(l1)+76))
if q&1!=0{goto e
}
f:w=int32(*_u8(a,uint32(l1)+140))
if w&1!=0{goto g
}
h:C= *_i32(a,uint32(l1)+68)
D= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+68)=C|D
c= *_i32(a,uint32(l0)+4)
if c!=0{goto i
}
c:d= *_i32(a,uint32(l0)+8)
if d==0{goto b
}
H= *_i32(a,uint32(d))
I= *_i32(a,uint32(H)+20)
m.T0[I].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:r=2
*_u16(a,uint32(b)+4)=uint16(r)
*_i32(a,uint32(b))=26254004
s=Fn35529(m,e,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto f
g:x=2
*_u16(a,uint32(b)+4)=uint16(x)
*_i32(a,uint32(b))=26254004
y=Fn35529(m,f,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn35521(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto h
i:E= *_i32(a,uint32(c))
F= *_i32(a,uint32(E)+20)
m.T0[F].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
goto c
}
func Fn33111(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,d,h,i,t,u,j,k,l,n,e,o,v,c int32
var w,x,y,z,A,b,B,C,p,D,E,F,G,H,f,I int32
var J,K,g int32
_=y
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
d=s-48
m.G0=d
h=12
i=l0+h
t=int32(*_u8(a,uint32(i)+4))
switch t{case 0:l=9844351
goto d
case 1:goto h
case 2:goto i
default:}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
b:y=Fn34397(m,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l2))
if 0<A{goto c
}
b=Fn34278(m,20)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto j
}
p=0
*_i32(a,uint32(b)+12)=p
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b))=25874276
D= *_i32(a,uint32(l2))
if D<=p{goto k
}
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:f=0
if c==f{g=f
goto e
}
I= *_i32(a,uint32(c))
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32))(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=f
e:m.G0=d+48
return g
f:e=0
o=Fn34401(m,d+h,n,e,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=Fn33112(m,o,0,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c!=0{goto b
}
x= *_i32(a,uint32(l2))
if 0<x{goto b
}
*_i32(a,uint32(l2))=7
goto b
d:n=l
goto f
h:l=l0+31
goto d
i:u= *_i32(a,uint32(i)+28)
j= *_i32(a,uint32(u)+4)
if j!=0{goto l
}
k=9844351
m:n=k
goto f
l:k=j
goto m
a:return 0
j:C= *_i32(a,uint32(l2))
if 0<C{goto c
}
*_i32(a,uint32(l2))=7
goto c
k:E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=E+1
g=b
goto e
}
func Fn33194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,b,h,r,i,s,t,u,c,j,v,d,e,w int32
var x,y,z,A,f,B,C,k,D,g,E,F,l,G,n,H int32
var I int32
_,_=z,H
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-48
m.G0=b
h=Fn15043(m,l1,25987672,25987892,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l2==0{goto b
}
i=int32(*_u16(a,uint32(l2)+4))
if i&1!=0{goto d
}
u= *_i32(a,uint32(l2)+8)
c=base.I32_extend16_s(i)
if c<0{goto e
}
j=c>>5
f:if j==0{goto b
}
v=c&30
*_u16(a,uint32(l2)+4)=uint16(v)
b:d=0
e=Fn34401(m,b+12,9844351,d,d,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(h))
y= *_i32(a,uint32(x)+44)
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,h,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=Fn33805(m,e,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l3))
if C<=0{goto g
}
h:g=0
if f==g{n=g
goto i
}
l=g
j:Fn34825(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=l
i:H=Fn34397(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
m.G0=b+48
return n
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:s=int32(*_u8(a,uint32(l2)+4))
if s&1!=0{goto k
}
l:goto b
k:t=2
*_u16(a,uint32(l2)+4)=uint16(t)
goto l
e:j=u
goto f
m:E=Fn33365(m,k,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=E
goto j
g:k=Fn34278(m,64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k!=0{goto m
}
*_i32(a,uint32(l3))=7
goto h
}
func Fn33355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aj,ak,al,b,am,an,ao,r,d,ap,D,e,E,s,aq,ar int32
var k,as,F,t,at,au,f,l,G,u,H,av,I,aw,ax,J int32
var K,c,ay,n,g,v,L,N,O,az,P,Q,R,S,T,w int32
var U,V,W,X,aA,Y,x,o,Z,aB,aa,aC,ab,aD,aE,aF int32
var aG,aH,aI,ac,aJ,h,y,aK,ad,i,ae,z,aL,aM,p,aN int32
var A,aO,aP,j,q,af,B,ag,aQ,ah,aR,aS,ai,C int32
aj=m.G0
ak=m.G4
if aj-ak<65536{goto h
}
al=m.G0
b=al-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
am= *_i32(a,uint32(l2))
an= *_i32(a,uint32(am)+44)
m.T0[an].(func(*base.Module,int32,int32,int32))(m,b+4,l2,l4)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
r=0
*_i32(a,uint32(b))=r
d=b+4
ap= *_i32(a,uint32(d)+16)
if ap<=r{K=r
goto i
}
D= *_i32(a,uint32(d))
if D!=0{goto j
}
k= *_i32(a,uint32(l2)+4)
as= *_i32(a,uint32(d)+4)
F=0
t= *_i32(a,uint32(as+F))
if F<=t{goto k
}
au= *_i32(a,uint32(k)+12)
f=k
l=au+t&2147483647
a: *_i32(a,uint32(b+28))=l
G= *_i32(a,uint32(d)+8)
if G!=0{goto l
}
aw= *_i32(a,uint32(d)+12)
ax= *_i32(a,uint32(aw+0))
J=ax
m: *_i32(a,uint32(l2)+12)=J
K=1
i:if K!=0{goto n
}
o:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
d:return
j:e= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(e)+20)
s=int32(*_u16(a,uint32(D+0)))
if!(s<E){ar= *_i32(a,uint32(e)+12)
f=e
l=ar+s-E
goto a
}
aq= *_i32(a,uint32(e)+4)
f=e
l=aq+s
goto a
k:at= *_i32(a,uint32(k)+4)
f=k
l=at+t
goto a
l:u=int32(*_u16(a,uint32(G+0)))
H= *_i32(a,uint32(f)+32)
if H<=u{goto p
}
I=u
q:J=I|1610612736
goto m
p:av= *_i32(a,uint32(f)+28)
I=av+(u-H)
goto q
n:c=1
r:ay= *_i32(a,uint32(b)+28)
n=ay
e:g=n+1
v=int32(*_i8(a,uint32(n)))
L=v&255
if L==32{n=g
goto e
}
if 4294967290<uint32(v-14){n=g
goto e
}
N=1
switch L-43{case 0:O=N
goto f
default:case 2:goto s
}
P=g-1
Q=v
R=N
t:S=0
T=Q-48
if uint32(T)<=9{goto u
}
x=S
v:if R!=0{goto w
}
o=x
x:if o< -2{goto b
}
Z=o+2
aB= *_i32(a,uint32(l0)+8)
if aB<=Z{goto b
}
aa=Z*12
aC= *_i32(a,uint32(l0)+4)
ab=aa+aC
aD= *_i32(a,uint32(ab)+8)
if aD!=0{goto b
}
*_i32(a,uint32(ab))=o
aE= *_i32(a,uint32(l2))
aF= *_i32(a,uint32(aE)+16)
aG=m.T0[aF].(func(*base.Module,int32,int32,int32)int32)(m,l2,b,l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
aI= *_i32(a,uint32(l0)+4)
ac=aI+aa
*_i32(a,uint32(ac)+8)=aG
aJ= *_i32(a,uint32(b))
*_i32(a,uint32(ac)+4)=aJ
b:h=b+4
y=0
if c<y{C=y
goto g
}
aK= *_i32(a,uint32(h)+16)
if aK<=c{C=y
goto g
}
ad= *_i32(a,uint32(h))
if ad!=0{goto y
}
p= *_i32(a,uint32(l2)+4)
aN= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(aN+c<<2))
if 0<=A{goto z
}
aP= *_i32(a,uint32(p)+12)
j=p
q=aP+A&2147483647
c: *_i32(a,uint32(b+28))=q
af= *_i32(a,uint32(h)+8)
if af!=0{goto A
}
aR= *_i32(a,uint32(h)+12)
aS= *_i32(a,uint32(aR+c<<2))
ai=aS
B: *_i32(a,uint32(l2)+12)=ai
C=1
g:if C!=0{c=c+1
goto r
}
goto o
f:az=int32(*_i8(a,uint32(g)))
P=g
Q=az
R=O
goto t
s:O=0
goto f
u:w=P+1
U=T
V=S
C:W=10
X=V*W-U
aA=int32(*_i8(a,uint32(w)))
Y=aA-48
if uint32(Y)<uint32(W){w=w+1
U=Y
V=X
goto C
}
x=X
goto v
w:o=0-x
goto x
y:i= *_i32(a,uint32(l2)+4)
ae= *_i32(a,uint32(i)+20)
z=int32(*_u16(a,uint32(ad+c<<1)))
if!(z<ae){aM= *_i32(a,uint32(i)+12)
j=i
q=aM+z-ae
goto c
}
aL= *_i32(a,uint32(i)+4)
j=i
q=aL+z
goto c
z:aO= *_i32(a,uint32(p)+4)
j=p
q=aO+A
goto c
A:B=int32(*_u16(a,uint32(af+c<<1)))
ag= *_i32(a,uint32(j)+32)
if ag<=B{goto D
}
ah=B
E:ai=ah|1610612736
goto B
D:aQ= *_i32(a,uint32(j)+28)
ah=aQ+(B-ag)
goto E
}
func Fn33371(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,k,c,l,b,n,o,g,p,q,i,d,r,s,t,u int32
var v,w,x,y,z,A,e int32
var h,j int64
_=v
f=0
k=m.G0
c=k-96
m.G0=c
l= *_i32(a,uint32(l1))
if f<l{e=f
goto b
}
b=Fn34278(m,152)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
h=0
*_i64(a,uint32(b)+24)=h
o=0
*_u8(a,uint32(b)+20)=uint8(o)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
g= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(g)+16)
if p==0{goto d
}
j=0
*_i64(a,uint32(c)+88)=j
q=2
*_u16(a,uint32(c)+28)=uint16(q)
*_i32(a,uint32(c)+20)=b
*_i64(a,uint32(c)+12)=j
*_i32(a,uint32(c)+24)=26254004
i= *_i32(a,uint32(l1))
if i<=0{goto e
}
f:v=Fn35521(m,c+24)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
if x<=0{goto g
}
y=Fn35414(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn33742(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=f
b:m.G0=c+96
return e
a:return 0
c: *_i32(a,uint32(l1))=7
e=f
goto b
d:e=b
goto b
e:d=c+12
*_i32(a,uint32(d))=g
*_i32(a,uint32(d)+80)=i
r= *_i32(a,uint32(g)+16)
*_i32(a,uint32(d)+4)=r
s= *_i32(a,uint32(g))
Fn35848(m,s,0,21405,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(d)+80)
*_i32(a,uint32(l1))=u
goto f
g:e=b
goto b
}
func Fn33456(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,f,g,c,n,d,o,x,h,e,p,y,q,i,z,j int32
var r,s,A,t,B,C,u,D,v,k,w,b int32
l=1
if l0==l1{b=l
goto a
}
if l2<=0{b=l
goto a
}
f=l2<<6
g=l0
c=l1
n=l2+1
b:d=g+f
o=int32(*_u16(a,uint32(d-60)))
if o&1!=0{goto c
}
h=0
e=c+f
p=int32(*_u16(a,uint32(e-60)))
if p&1!=0{b=h
goto a
}
y= *_i32(a,uint32(d-56))
q=base.I32_extend16_s(o)
if q<0{goto d
}
i=q>>5
e:z= *_i32(a,uint32(e-56))
j=base.I32_extend16_s(p)
if j<0{goto f
}
r=j>>5
g:if i!=r{b=h
goto a
}
s=d+ -64
A= *_i32(a,uint32(e-48))
if j&2!=0{goto h
}
t=A
i:B= *_i32(a,uint32(s)+16)
C=int32(*_u16(a,uint32(s)+4))
if C&2!=0{goto j
}
u=B
k:D=Fn37983(m,u,t,i<<1)
a=m.M
if base.B2i32(D==0)==0{b=h
goto a
}
l:v= -64
k=1
w=n-k
if k<w{g=g+v
c=c+v
n=w
goto b
}
b=k
a:return b
c:x=int32(*_u16(a,uint32(c+f-60)))
if x&1!=0{goto l
}
return 0
d:i=y
goto e
f:r=z
goto g
h:t=e-58
goto i
j:u=d+ -58
goto k
}
func Fn33549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,J,av,K,L,N,g,h,aw,z,O,ax,P,A,ay,B int32
var C,az,D,Q,d,R,S,T,i,U,t,V,b,W,aA,E int32
var F,aB,G,j,X,o,c,Y,aC,aD,Z,aE,aF,aG,p,q int32
var aa,ab,e,u,ac,ad,ae,aH,af,aI,aJ,H,ag,ah,ai,aK int32
var aj,aL,aM,v,k,aN,ak,aO,aP,aQ,r,s,al,am,f,w int32
var an,ao,ap,aR,aq,aS,aT,I,ar,as,at,aU,au,aV,aW,x int32
var l,n int32
y=0
J=int32(*_u16(a,uint32(l1)+4))
if J&1!=0{n=y
goto b
}
av= *_i32(a,uint32(l1)+8)
K=base.I32_extend16_s(J)
if K<0{goto o
}
L=K>>5
p:if L==0{n=y
goto b
}
N= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+4)
if N==g{n=y
goto b
}
h= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(h)+8)
z=int32(*_i16(a,uint32(h)+4))
if z<0{goto q
}
O=z>>5
r:if uint32(O)<=uint32(g){t=65535
goto j
}
ax= *_i32(a,uint32(h)+16)
if z&2!=0{goto s
}
P=ax
t:A=int32(*_u16(a,uint32(g<<1+P)))
if A&64512!=55296{t=A
goto j
}
if N<=g+1{t=A
goto j
}
ay= *_i32(a,uint32(h)+8)
B=int32(*_i16(a,uint32(h)+4))
if B<0{goto u
}
C=B>>5
v:if uint32(C)<=uint32(g){i=65535
goto a
}
az= *_i32(a,uint32(h)+16)
if B&2!=0{goto w
}
D=az
x:Q=D+g<<1
d=int32(*_u16(a,uint32(Q)))
if d&63488!=55296{i=d
goto a
}
if d&1024==0{goto y
}
if g<=0{i=d
goto a
}
T=int32(*_u16(a,uint32(Q-2)))
if T&64512!=55296{i=d
goto a
}
i=d+T<<10-56613888
a:U=i
z:b=U
A:W=0
aA= *_i32(a,uint32(l1)+8)
E=int32(*_i16(a,uint32(l1)+4))
if E<W{goto B
}
F=E>>5
C:if uint32(F)<=uint32(W){o=65535
goto e
}
aB= *_i32(a,uint32(l1)+16)
if E&2!=0{goto D
}
G=aB
E:j=int32(*_u16(a,uint32(G+0)))
if j&63488!=55296{o=j
goto e
}
if j&1024==0{goto F
}
o=j
e:c=o
G:Y=base.B2i32(b==c)
if b==c{n=Y
goto b
}
aC=int32(*_u8(a,uint32(l0)+12))
if aC&1==0{n=Y
goto b
}
if uint32(b)<=55295{goto H
}
if uint32(b)<=65535{goto I
}
if 1114111<uint32(b){p=3596
goto f
}
if 919551<uint32(b){p=13540
goto f
}
aF=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[218])))
aG=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aF<<1)+uint32(_consts[219])))
p=b&31+aG<<2
f:q=int32(*_u16(a,uint32(p<<1)+uint32(_consts[219])))
if q&8==0{goto J
}
aa=int32(uint32(q)>>3)&8190
ab=int32(*_i16(a,uint32(aa)+uint32(_consts[220])))
if 0<=ab{goto k
}
if b==73{goto K
}
if b!=304{goto k
}
k=105
c:if uint32(c)<=55295{goto L
}
if uint32(c)<=65535{goto M
}
if 1114111<uint32(c){r=3596
goto g
}
if 919551<uint32(c){r=13540
goto g
}
aP=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[218])))
aQ=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+aP<<1)+uint32(_consts[219])))
r=c&31+aQ<<2
g:s=int32(*_u16(a,uint32(r<<1)+uint32(_consts[219])))
if s&8==0{goto N
}
al=int32(uint32(s)>>3)&8190
am=int32(*_i16(a,uint32(al)+uint32(_consts[220])))
if 0<=am{goto l
}
if c==73{goto O
}
if c!=304{goto l
}
l=105
d:n=base.B2i32(k==l)
b:return n
o:L=av
goto p
j:if t&63488==55296{goto P
}
V=t
Q:b=V
goto A
q:O=aw
goto r
s:P=h+6
goto t
u:C=ay
goto v
w:D=h+6
goto x
y:R=g+1
if R==C{i=d
goto a
}
S=int32(*_u16(a,uint32(D+R<<1)))
if S&64512!=56320{i=d
goto a
}
U=d<<10+S-56613888
goto z
P:V= -1
goto Q
B:F=aA
goto C
D:G=l1+6
goto E
F:if 1==F{o=j
goto e
}
X=int32(*_u16(a,uint32(G+2)))
if X&64512!=56320{o=j
goto e
}
c=j<<10+X-56613888
goto G
h:k=v
goto c
H:aD=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[219])))
p=b&31+aD<<2
goto f
I:if uint32(b)<56320{goto R
}
Z=0
S:aE=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+Z)+uint32(_consts[219])))
p=b&31+aE<<2
goto f
R:Z=640
goto S
J:if q&2==0{v=b
goto h
}
k=b+base.I32_extend16_s(q)>>7
goto c
k:e=ab&65535
if e&512!=0{v=b
goto h
}
u=aa+26021906
if e&16!=0{goto T
}
ac=0
U:if ac==0{goto V
}
ad=int32(*_u8(a,uint32(e&15)+uint32(_consts[221])))
ae=0
if e&256==ae{goto W
}
af=u+ad<<2
aI=int32(*_u16(a,uint32(af)))
aJ=int32(*_u16(a,uint32(af)+2))
H=aI<<16|aJ
X:if e&1024!=0{goto Y
}
ag=H
Z:k=ag+b
goto c
K:k=305
goto c
m:ai=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(ah)%32))^int64(int32(-1)))&e)+uint32(_consts[221])))
if e&256==0{goto aa
}
aj=u+ai<<2
aL=int32(*_u16(a,uint32(aj)))
aM=int32(*_u16(a,uint32(aj)+2))
v=aL<<16|aM
goto h
ab:if e&1==0{v=b
goto h
}
ah=0
goto m
T:ac=q&2
goto U
V:if e&2==0{goto ab
}
ah=1
goto m
W:aH=int32(*_u16(a,uint32(u+ad<<1)))
H=aH
goto X
Y:ag=ae-H
goto Z
aa:aK=int32(*_u16(a,uint32(u+ai<<1)))
k=aK
goto c
i:l=x
goto d
L:aN=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[219])))
r=c&31+aN<<2
goto g
M:if uint32(c)<56320{goto ac
}
ak=0
ad:aO=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+ak)+uint32(_consts[219])))
r=c&31+aO<<2
goto g
ac:ak=640
goto ad
N:if s&2==0{x=c
goto i
}
l=c+base.I32_extend16_s(s)>>7
goto d
l:f=am&65535
if f&512!=0{x=c
goto i
}
w=al+26021906
if f&16!=0{goto ae
}
an=0
af:if an==0{goto ag
}
ao=int32(*_u8(a,uint32(f&15)+uint32(_consts[221])))
ap=0
if f&256==ap{goto ah
}
aq=w+ao<<2
aS=int32(*_u16(a,uint32(aq)))
aT=int32(*_u16(a,uint32(aq)+2))
I=aS<<16|aT
ai:if f&1024!=0{goto aj
}
ar=I
ak:l=ar+c
goto d
O:l=305
goto d
n:at=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(as)%32))^int64(int32(-1)))&f)+uint32(_consts[221])))
if f&256==0{goto al
}
au=w+at<<2
aV=int32(*_u16(a,uint32(au)))
aW=int32(*_u16(a,uint32(au)+2))
x=aV<<16|aW
goto i
am:if f&1==0{x=c
goto i
}
as=0
goto n
ae:an=s&2
goto af
ag:if f&2==0{goto am
}
as=1
goto n
ah:aR=int32(*_u16(a,uint32(w+ao<<1)))
I=aR
goto ai
aj:ar=ap-I
goto ak
al:aU=int32(*_u16(a,uint32(w+at<<1)))
l=aU
goto d
}
func Fn33640(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,c,l,n,o,d,p,q,r,s,t,u,v,w int32
var x,y,z,b,g,A,h,e,f,B,C,D,E,F,G,H int32
var I int32
_,_,_,_=y,C,E,G
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
*_i32(a,uint32(l0))=25886072
c= *_i32(a,uint32(l0)+188)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+40)
if d!=0{goto f
}
g:s= *_i32(a,uint32(l0)+44)
Fn35245(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+48)
Fn35245(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+236)
Fn33742(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn33685(m,l0+200)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=l0+192
g= *_i32(a,uint32(b)+4)
if g!=0{goto h
}
i:h= *_i32(a,uint32(b))
if h!=0{goto j
}
b:C=Fn34827(m,l0+120)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn34827(m,l0+52)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn34397(m,l0+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=m.G0
m.G0=I+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o==0{goto e
}
a:return 0
f:p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto g
h:Fn35245(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto i
j:e=h
k:f= *_i32(a,uint32(e))
Fn33742(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=f
if f!=0{e=f
goto k
}
goto b
goto b
}
func Fn33678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,b,j,k,d,l,n,e,o,f,p,g,q,c,r,s int32
var t,u,v,w,x,y,h,z int32
_,_=l,w
i= *_i32(a,uint32(l4))
if 0<i{goto b
}
b=Fn34278(m,76)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto e
}
p= *_i32(a,uint32(l4))
if 0<p{goto b
}
*_i32(a,uint32(l4))=7
return
d:Fn35879(m,h,b,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:return
c:w=Fn35521(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:g=Fn34278(m,24)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g==0{goto g
}
c=Fn35873(m,g,21795,0,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
s= *_i32(a,uint32(l4))
if s<=0{h=c
goto d
}
t= *_i32(a,uint32(c))
u= *_i32(a,uint32(t)+4)
m.T0[u].(func(*base.Module,int32))(m,c)
a=m.M
v=m.ExcPending
if v==0{*_i32(a,uint32(l0)+4)=0
goto c
}
a:return
e:k=2
*_u16(a,uint32(b)+8)=uint16(k)
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+4)=26254004
d=b+4
l=Fn35515(m,d,l3,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
*_u8(a,uint32(b)+72)=uint8(e)
o= *_i32(a,uint32(l4))
if e<o{goto c
}
f= *_i32(a,uint32(l0)+4)
if f==0{goto f
}
h=f
goto d
g: *_i32(a,uint32(l4))=7
*_i32(a,uint32(l0)+4)=0
goto c
}
func Fn33688(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,t,u,v,k,w,f,l,x,g,h,n,b,y,o,p int32
var q,c,d,r,s,z,A,B,i,j int32
e=Fn35554(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l2))
if 0<u{i=25886564
goto b
}
v= *_i32(a,uint32(l0)+4)
k=Fn35250(m,v,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k!=0{i=k
goto b
}
f=0
d:l=f+2
x=int32(*_u16(a,uint32(e+f)))
if x!=0{f=l
goto d
}
g=(l-2)>>1
h= *_i32(a,uint32(l0))
n= *_i32(a,uint32(h)+4)
if g<2000-n{goto e
}
if 2000<=g{goto f
}
b=Fn34278(m,4008)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{goto g
}
*_i32(a,uint32(l0))=b
o=0
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=h
p=b
q=o
h:c=p+q<<1+8
d=0
i:r=int32(*_u16(a,uint32(e+d)))
*_u16(a,uint32(c+d))=uint16(r)
if r!=0{d=d+2
goto i
}
s= *_i32(a,uint32(l0))
z= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=g+z+1
A= *_i32(a,uint32(l0)+4)
Fn35252(m,A,c,c,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=c
b:j=i
c:return j
a:return 0
e:p=h
q=n
goto h
f: *_i32(a,uint32(l2))=5
j=25886564
goto c
g: *_i32(a,uint32(l2))=7
*_i32(a,uint32(l0))=0
j=25886564
goto c
}
func Fn33720(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,b,X,r,s,t,u,v,Y,w,c,k,Z,x,d,l int32
var y,aa,ab,ac,z,A,B,C,D,ad,E,e,n,ae,F,f int32
var G,H,I,J,K,af,L,g,o,ag,N,h,p,O,ah,ai int32
var aj,P,Q,R,S,T,ak,U,i,q,al,V,j int32
W=m.G0
b=W-16
m.G0=b
X= *_i32(a,uint32(l1))
if 0<X{goto a
}
*_i32(a,uint32(b)+12)= -1
r= *_i32(a,uint32(l0)+48)
s=b+12
t= *_i32(a,uint32(s))
u=t+1
v= *_i32(a,uint32(r)+28)
if v<=u{goto g
}
Y= *_i32(a,uint32(r))
w=12
c=Y+t*w+w
k=u
h:Z= *_i32(a,uint32(c))
if 0<=Z{goto i
}
x=k+1
if x<v{c=c+12
k=x
goto h
}
d=0
b:if d!=0{goto j
}
k: *_i32(a,uint32(b)+12)= -1
G= *_i32(a,uint32(l0)+44)
H=b+12
I= *_i32(a,uint32(H))
J=I+1
K= *_i32(a,uint32(G)+28)
if K<=J{goto l
}
af= *_i32(a,uint32(G))
L=12
g=af+I*L+L
o=J
m:ag= *_i32(a,uint32(g))
if 0<=ag{goto n
}
N=o+1
if N<K{g=g+12
o=N
goto m
}
h=0
c:if h==0{goto a
}
p=h
o:O= *_i32(a,uint32(p)+4)
if O!=25886724{goto p
}
q:P= *_i32(a,uint32(l0)+44)
Q=b+12
R= *_i32(a,uint32(Q))
S=R+1
T= *_i32(a,uint32(P)+28)
if T<=S{goto r
}
ak= *_i32(a,uint32(P))
U=12
i=ak+R*U+U
q=S
s:al= *_i32(a,uint32(i))
if 0<=al{goto t
}
V=q+1
if V<T{i=i+12
q=V
goto s
}
j=0
d:if j!=0{p=j
goto o
}
a:m.G0=b+16
return
g:d=0
goto b
i: *_i32(a,uint32(s))=k
d=c
goto b
j:l=d
u:y= *_i32(a,uint32(l)+4)
if y!=25886724{goto v
}
w:z= *_i32(a,uint32(l0)+48)
A=b+12
B= *_i32(a,uint32(A))
C=B+1
D= *_i32(a,uint32(z)+28)
if D<=C{goto x
}
ad= *_i32(a,uint32(z))
E=12
e=ad+B*E+E
n=C
y:ae= *_i32(a,uint32(e))
if 0<=ae{goto z
}
F=n+1
if F<D{e=e+12
n=F
goto y
}
f=0
e:if f!=0{l=f
goto u
}
goto k
v:aa= *_i32(a,uint32(l)+8)
Fn33722(m,y,aa,0,l0+56,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto f
}
ac= *_i32(a,uint32(l1))
if 0<ac{goto a
}
goto w
f:return
x:f=0
goto e
z: *_i32(a,uint32(A))=n
f=e
goto e
l:h=0
goto c
n: *_i32(a,uint32(H))=o
h=g
goto c
p:ah= *_i32(a,uint32(p)+8)
Fn33722(m,O,0,ah,l0+56,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto f
}
aj= *_i32(a,uint32(l1))
if 0<aj{goto a
}
goto q
r:j=0
goto d
t: *_i32(a,uint32(Q))=q
j=i
goto d
}
func Fn33837(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,o,g,p,c,q,r,s,h,t,u,v,d,w int32
var e,i,x,j,f,b,y int32
_=u
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+380)
if o<=2{goto c
}
d= *_i32(a,uint32(l0)+388)
w= *_i32(a,uint32(l0)+408)
e=int32(*_i16(a,uint32(l0)+404))
if e<0{goto d
}
i=e>>5
e:if uint32(i)<=uint32(d){b=65535
goto a
}
x= *_i32(a,uint32(l0)+416)
if e&2!=0{goto f
}
j=x
g:f=int32(*_u16(a,uint32(d<<1+j)))
if f&64512!=56320{b=f
goto a
}
*_i32(a,uint32(l0)+388)=d+1
b=f
a:y=m.G0
m.G0=y+32
return b&65535
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(l0)+376)
p= *_i32(a,uint32(g)+44)
c=m.T0[p].(func(*base.Module,int32)int32)(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
if c&-1024==56320{goto i
}
if c<0{b=c
goto a
}
h= *_i32(a,uint32(l0)+376)
t= *_i32(a,uint32(h)+48)
u=m.T0[t].(func(*base.Module,int32)int32)(m,h)
a=m.M
v=m.ExcPending
if v==0{b=c
goto a
}
h:return 0
i:r= *_i32(a,uint32(l0)+380)
if r!=2{b=c
goto a
}
s= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=s+1
b=c
goto a
d:i=w
goto e
f:j=l0+406
goto g
}
func Fn34221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,j,b,f,k,l,g,h,i,n,d,o,e,p,q,r int32
var s int32
a=l1
j=m.G0
b=j-16
m.G0=b
f=1
if uint32(a)<=127{goto a
}
if uint32(a)<=2047{goto b
}
if uint32(a)<=65535{goto c
}
l=int32(uint32(a)>>12)&63|128
*(*uint8)(unsafe.Add(c,uint32(b)+13))=uint8(l)
g=b+14
h=int32(uint32(a)>>18)| -16
i=3
d:n=int32(uint32(a)>>6)&63|128
*(*uint8)(unsafe.Add(c,uint32(g)))=uint8(n)
*(*uint8)(unsafe.Add(c,uint32(b)+12))=uint8(h)
d=i
e:o=a&63|128
*(*uint8)(unsafe.Add(c,uint32(b+12+d)))=uint8(o)
e=d+1
f:if l3!=0{goto g
}
h:q= *(*int32)(unsafe.Add(c,uint32(l2)))
r= *(*int32)(unsafe.Add(c,uint32(q)+8))
m.T0[r].(func(*base.Module,int32,int32,int32))(m,l2,b+12,e)
c=m.M
s=m.ExcPending
if s!=0{goto i
}
m.G0=b+16
return
a: *(*uint8)(unsafe.Add(c,uint32(b)+12))=uint8(a)
e=f
goto f
b:k=int32(uint32(a)>>6)|192
*(*uint8)(unsafe.Add(c,uint32(b)+12))=uint8(k)
d=f
goto e
c:g=b+13
h=int32(uint32(a)>>12)| -32
i=2
goto d
g:Fn34293(m,l3,l0,e)
c=m.M
p=m.ExcPending
if p==0{goto h
}
i:return
}
func Fn34251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,o,h,p,q,r,c,f,i,b,d,s,t,u,v,j int32
var e,w,x,k,l,n,y int32
g= *_i32(a,uint32(l0)+24)
if g==0{goto a
}
o= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(o+l1<<3))
p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(p))
r= *_i32(a,uint32(l0)+32)
c=r+l3
f= *_i32(a,uint32(l0)+28)
if f<c{goto c
}
k=f
l=g
d: *_i32(a,uint32(l0)+32)=c
if l3==0{goto a
}
n=h>>31
base.MemoryCopy(m,l+(k-c),q+(h^n-n)+l2+1,l3)
a:y= *_i32(a,uint32(l0)+32)
return y
c:i=f
e:b=i<<1
if b<=c{i=b
goto e
}
d=Fn34278(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if d==0{goto f
}
j= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l0)+32)
if e!=0{goto g
}
h:Fn34280(m,j)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+24)=d
k=b
l=d
goto d
}
b:return 0
f:t= *_i32(a,uint32(l0)+24)
Fn34280(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i64(a,uint32(l0)+24)=0
v= *_i32(a,uint32(l0)+32)
return v
g:w= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,d+(b-e),j+(w-e),e)
goto h
}
func Fn34362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,n,b,o,p,q,g,r,s,t,u,d,i,h,j,k int32
var l,v,w,e,x,y,z,f int32
var A int64
c=0
n=m.G0
b=n-80
m.G0=b
o= *_i32(a,uint32(l4))
if c<o{f=c
goto a
}
if 0<=l3{goto f
}
g: *_i32(a,uint32(l4))=1
f=c
a:m.G0=b+80
return f
d:if l0==0{goto h
}
g=l0
i: *_i32(a,uint32(b)+76)=0
*_i32(a,uint32(b)+12)=g
r=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+16)=r
A= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b))=A
Fn35305(m,b+20,b,b+76)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(b)+76)
if 0<t{goto j
}
u= *_i32(a,uint32(b)+72)
if u==0{goto k
}
l= *_i32(a,uint32(b)+20)
v=Fn34361(m,8745638,l1,25896572,0,l,l,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
e=v
e:x=int32(*_u8(a,uint32(b)+28))
if x==0{f=e
goto a
}
y= *_i32(a,uint32(b)+20)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
f=e
goto a
f:if l2!=0{goto d
}
if l3==0{goto d
}
goto g
h:p=Fn34392(m)
a=m.M
q=m.ExcPending
if q==0{g=p
goto i
}
b:return 0
j: *_i32(a,uint32(l4))=1
e=c
goto e
k:d=0
if l4==d{goto c
}
i= *_i32(a,uint32(l4))
if 0<i{goto c
}
if d<l3{goto l
}
if l3==d{goto m
}
j=15
n:k=j
o: *_i32(a,uint32(l4))=k
c:e=d
goto e
l:h=0
*_u16(a,uint32(l2+h))=uint16(h)
if i== -124{k=h
goto o
}
goto c
m:j= -124
goto n
}
func Fn34363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,n,b,o,p,q,g,r,s,t,u,d,i,h,j,k int32
var l,v,w,e,x,y,z,f int32
var A int64
c=0
n=m.G0
b=n-80
m.G0=b
o= *_i32(a,uint32(l4))
if c<o{f=c
goto a
}
if 0<=l3{goto f
}
g: *_i32(a,uint32(l4))=1
f=c
a:m.G0=b+80
return f
d:if l0==0{goto h
}
g=l0
i: *_i32(a,uint32(b)+76)=0
*_i32(a,uint32(b)+12)=g
r=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+16)=r
A= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b))=A
Fn35306(m,b+20,b,b+76)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(b)+76)
if 0<t{goto j
}
u= *_i32(a,uint32(b)+72)
if u==0{goto k
}
l= *_i32(a,uint32(b)+20)
v=Fn34361(m,8859707,l1,25896582,0,l,l,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
e=v
e:x=int32(*_u8(a,uint32(b)+28))
if x==0{f=e
goto a
}
y= *_i32(a,uint32(b)+20)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
f=e
goto a
f:if l2!=0{goto d
}
if l3==0{goto d
}
goto g
h:p=Fn34392(m)
a=m.M
q=m.ExcPending
if q==0{g=p
goto i
}
b:return 0
j: *_i32(a,uint32(l4))=1
e=c
goto e
k:d=0
if l4==d{goto c
}
i= *_i32(a,uint32(l4))
if 0<i{goto c
}
if d<l3{goto l
}
if l3==d{goto m
}
j=15
n:k=j
o: *_i32(a,uint32(l4))=k
c:e=d
goto e
l:h=0
*_u16(a,uint32(l2+h))=uint16(h)
if i== -124{k=h
goto o
}
goto c
m:j= -124
goto n
}
func Fn34667(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,b,d,e,f,u,v,c,l,h,w,i,x,j int32
var n,o,p,k,y,g,z,A,B,C,D,E,F int32
var q int64
_,_=u,E
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
b=t-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
e= *_i32(a,uint32(l0)+240)
*_u16(a,uint32(e)+536)=uint16(d)
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=d
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
f= *_i32(a,uint32(l0)+244)
q=0
*_i64(a,uint32(f)+28)=q
*_i32(a,uint32(f)+24)= -1
*_i64(a,uint32(f)+36)=q
Fn24989(m,f+4)
a=m.M
u=Fn35803(m,l0+112,l1,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=l0+264
l=int32(*_u16(a,uint32(l1)+4))
h=base.I32_extend16_s(l)
if l&17!=0{i=0
goto b
}
if h&2!=0{i=l1+6
goto b
}
w= *_i32(a,uint32(l1)+16)
i=w
b: *_i32(a,uint32(b)+8)=i
x= *_i32(a,uint32(l1)+8)
if h<0{goto e
}
j=h>>5
f: *_i64(a,uint32(c)+8)=0
n= *_i32(a,uint32(b+8))
*_i32(a,uint32(c)+20)=n
o=0
if o<j{goto g
}
p=o
h:if n!=0{goto i
}
k=0
j: *_i32(a,uint32(c)+16)=k
*_i32(a,uint32(c)+4)=k
y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=y
g= *_i32(a,uint32(l0)+260)
if g==c{goto c
}
if g==0{goto c
}
z= *_i32(a,uint32(g))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c: *_i32(a,uint32(l0)+260)=c
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+40)
E=m.T0[D].(func(*base.Module,int32)int32)(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:j=x
goto f
g:p=j
goto h
i:k=p
goto j
}
func Fn34695(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,b,n,o,d,p,q,e,f,r,s,t,u,v,h int32
var y,g,i,w,x,j,z,k int32
_=y
l=0
c=l0+24
b= *_i32(a,uint32(l0)+8)
n=c+b<<2
o= *_i32(a,uint32(n))
if l1<o{k=l
}else{d= *_i32(a,uint32(l0)+12)
p=c+d<<2
q= *_i32(a,uint32(p))
if q<l1{k=l
}else{if l1==o{*_i32(a,uint32(l0)+20)=b
j=n
}else{if l1!=q{if b!=d{e=b
f=d
for{if f<e{r=128
}else{r=0
}
s=2
t=base.I32_div_s(e+f+r,s)
u=127
v=t&u
h= *_i32(a,uint32(c+v<<(uint(s)%32)))
y=base.B2i32(l1<h)
if l1<h{g=e
}else{g=(t+1)&u
}
if l1<h{i=v
}else{i=f
}
if g!=i{e=g
f=i
continue
}
break
break
}
w=g
}else{w=b
}
x=(w-1)&127
*_i32(a,uint32(l0)+20)=x
j=c+x<<2
}else{*_i32(a,uint32(l0)+20)=d
j=p
}
}
z= *_i32(a,uint32(j))
*_i32(a,uint32(l0)+16)=z
k=1
}
}
return k
}
func Fn34771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,n,d,o,g,h,i,p,q,f,e,c,r,j,s,k int32
var t,u,l,v,w,x,y,z int32
_,_=w,y
b=Fn34740(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+68)=l4
*_i32(a,uint32(b))=25987840
d=Fn35514(m,b+72,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=2
*_u16(a,uint32(b)+204)=uint16(g)
h=26254004
*_i32(a,uint32(b)+200)=h
*_u16(a,uint32(b)+140)=uint16(g)
*_i32(a,uint32(b)+136)=h
i=b+136
Fn35503(m,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l3==0{goto b
}
q= *_i32(a,uint32(b)+80)
f=int32(*_i16(a,uint32(b)+76))
if f<0{goto d
}
e=f>>5
e:if e==0{goto b
}
c=int32(*_i16(a,uint32(l3)+4))
if f&1!=0{goto f
}
if c&1!=0{goto c
}
r= *_i32(a,uint32(l3)+8)
if c<0{goto g
}
j=c>>5
h:if e!=j{goto c
}
s= *_i32(a,uint32(l3)+16)
if c&2!=0{goto i
}
k=s
j:t= *_i32(a,uint32(d)+16)
u=int32(*_u16(a,uint32(d)+4))
if u&2!=0{goto k
}
l=t
l:v=Fn37983(m,l,k,e<<1)
a=m.M
if v==0{goto b
}
c:w=Fn35527(m,i,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y=Fn35527(m,b+200,d)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
d:e=q
goto e
f:if c&1==0{goto c
}
goto b
g:j=r
goto h
i:k=l3+6
goto j
k:l=d+6
goto l
}
func Fn34833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,c,h,p,q,r,d,s,e,i,f,b,j,k,t,u int32
var v,l,n,g int32
_,_=p,t
o=m.G0
c=o-16
m.G0=c
if l4<=0{goto a
}
h=l4<<2
if h==0{goto a
}
base.MemoryFill(m,l3,int32(255),h)
a:if l2==0{goto d
}
r=int32(*_u16(a,uint32(l1)))
d=Fn35505(m,l0,l2+(r^-1),0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if l2<2{goto c
}
e=1
e:i=1
f=e+i
b=int32(*_u16(a,uint32(l1+e<<(uint(i)%32))))
if 257<=uint32(b){goto f
}
if b<l4{goto g
}
h:g=f
i:if g<l2{e=g
goto e
}
c:m.G0=c+16
return
d:p=Fn35505(m,l0,-1,0)
a=m.M
q=m.ExcPending
if q==0{goto c
}
b:return
f:j=l1+f<<1
k=b-256
t=Fn35502(m,d,j,0,k)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(c)+12)=j
g=k+f
goto i
g:v= *_i32(a,uint32(d)+8)
l=int32(*_i16(a,uint32(d)+4))
if l<0{goto j
}
n=l>>5
k: *_i32(a,uint32(l3+b<<2))=n
goto h
j:n=v
goto k
}
func Fn35148(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,j,e,k,l,n,c,d,o,b,p,q,r,s,f int32
var g,t,u,v,w,x,y,z,A,B,C,D,E,F int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
e=0
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l1)+8)
m.T0[l].(func(*base.Module,int32,int32,int32))(m,k,e,160)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=e
d=2304
d:o= *_i32(a,uint32(c*12)+uint32(_consts[222]))
b=0
e:p=int32(*_u8(a,uint32(b)+uint32(_consts[223])))
if o&p|base.B2i32(c==6)&base.B2i32(b==49)!=0{goto f
}
b:f=b+1
if f!=128{b=f
goto e
}
g=c+1
if g!=9{c=g
d=d+128
goto d
}
t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l1)+4)
m.T0[u].(func(*base.Module,int32,int32))(m,t,2404)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(l1)+4)
m.T0[x].(func(*base.Module,int32,int32))(m,w,2405)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(l1)+4)
m.T0[A].(func(*base.Module,int32,int32))(m,z,8204)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(l1)+4)
m.T0[D].(func(*base.Module,int32,int32))(m,C,8205)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=m.G0
m.G0=F+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
f:q= *_i32(a,uint32(l1))
r= *_i32(a,uint32(l1)+4)
m.T0[r].(func(*base.Module,int32,int32))(m,q,b+d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn35287(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,g,A,B,C,h,D,o,p,i,q,d,e,j,k,b int32
var r,s,t,E,u,l,c,v,F,G,w,x,H,y,n,f int32
z=m.G0
g=z-16
m.G0=g
if l2==0{goto b
}
A= *_i32(a,uint32(l2))
if 0<A{goto b
}
if l0==0{goto e
}
B= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(l0)+20)
if l1==B<<1|base.B2i32(C!=0){goto b
}
if l1&-7!=1{goto f
}
g: *_i32(a,uint32(l2))=8
b:m.G0=g+16
return
e: *_i32(a,uint32(l2))=1
goto b
h: *_i32(a,uint32(l0)+8)=h
if 4<=uint32(l1){goto i
}
o=h
j: *_i32(a,uint32(l0)+12)=o
if l1&1==0{goto k
}
p=h-1
*_i32(a,uint32(g)+12)=p
i= *_i32(a,uint32(l0))
q=int32(*_i8(a,uint32(i+p)))
if q<0{goto l
}
m: *_i32(a,uint32(l2))=8
goto b
f:h=int32(uint32(l1)>>1)
D= *_i32(a,uint32(l0)+16)
if h<=D{goto h
}
goto g
i:o= -1
goto j
k: *_i32(a,uint32(l0)+20)=0
goto b
n: *_i32(a,uint32(l0)+20)=f
goto b
l:d=g+12
e=q&255
if e&192!=128{goto a
}
j= *_i32(a,uint32(d))
if j<=0{goto a
}
k=j-1
b=int32(*_u8(a,uint32(i+k)))
if uint32((b+62)&255)<=50{goto o
}
if k<=0{goto a
}
if-65<base.I32_extend8_s(b){goto a
}
u=e&63
l=j-2
c=int32(*_u8(a,uint32(i+l)))
if uint32((c+32)&255)<=20{goto p
}
if l<=0{goto a
}
if-65<base.I32_extend8_s(c){goto a
}
w=j-3
x=int32(*_u8(a,uint32(i+w)))
if 4<uint32((x+16)&255){goto a
}
H=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[224])))
y=x&7
if int32(uint32(H)>>(uint(y)%32))&1==0{goto a
}
*_i32(a,uint32(d))=w
n=c<<12&258048|y<<18|(b<<6&4032|u)
d:f=n
c:if 65535<f{goto n
}
goto m
q:n=65533
goto d
a:goto q
o:if uint32(b)<=223{goto r
}
if uint32(b)<=239{goto s
}
s=b&7
t=int32(uint32(e)>>4)&11+26275337
t:E=int32(*_u8(a,uint32(t)))
if int32(uint32(E)>>(uint(s)%32))&1==0{goto a
}
*_i32(a,uint32(d))=k
f=65533
goto c
r: *_i32(a,uint32(d))=k
f=e&63|b<<6-12288
goto c
s:r=5
s=int32(uint32(e)>>(uint(r)%32))&r
t=b&15+9432376
goto t
p:if uint32(c)<=239{goto u
}
G=int32(*_u8(a,uint32(int32(uint32(b)>>4))+uint32(_consts[224])))
if int32(uint32(G)>>(uint(c&7)%32))&1==0{goto a
}
*_i32(a,uint32(d))=l
f=65533
goto c
u:v=c&15
F=int32(*_u8(a,uint32(v)+uint32(_consts[225])))
if int32(uint32(F)>>(uint(int32(uint32(b)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(d))=l
n=b<<6&4032|v<<12|u
goto d
}
func Fn35315(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,f,b,g,d,h int32
var e int64
c=0
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(l0)+52)=c
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(c)
*_i32(a,uint32(l0))=l0+9
g= *_i32(a,uint32(l2))
if g<=c{goto a
}
b:m.G0=b+32
return
a:d=b+16
*_i32(a,uint32(d)+4)=l0
*_i32(a,uint32(d))=25895284
e= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+24)=e
Fn35314(m,b+8,d,0,l2)
a=m.M
h=m.ExcPending
if h==0{goto b
}
return
}
func Fn35429(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,E,F,g,s,t,i,u,G,v,w,x,y,h,j int32
var H,d,k,l,I,J,K,b,L,z,N,n,o,O,p,c int32
var A,e,B,C,D,P,f int32
q= *_i32(a,uint32(l0)+16)
r=2
E=base.I32_div_s(q,r)
if r<=q{goto f
}
g:h=0
j= *_i32(a,uint32(l0)+44)
if j==h{f=h
goto a
}
H= *_i32(a,uint32(j)+4)
if H<=0{f=h
goto a
}
d=0
k=j
h:l=0
if d<l{b=l
goto c
}
I= *_i32(a,uint32(k)+4)
if I<=d{b=l
goto c
}
J= *_i32(a,uint32(k)+12)
K= *_i32(a,uint32(J+d<<2))
b=K
c:L=int32(*_u16(a,uint32(b)+4))
if uint32(L)<32{goto d
}
z=0
N= *_i32(a,uint32(b)+8)
n=int32(*_i16(a,uint32(b)+4))
if n<z{goto i
}
o=n>>5
j:if uint32(o)<=uint32(z){e=65535
goto b
}
O= *_i32(a,uint32(b)+16)
if n&2!=0{goto k
}
p=O
l:c=int32(*_u16(a,uint32(p+0)))
if c&63488!=55296{e=c
goto b
}
if c&1024==0{goto m
}
e=c
b:B=e
n:if l1!=B&255{goto d
}
return 1
a:return f
f:F= *_i32(a,uint32(l0)+8)
g=F
s=E
o:t= *_i32(a,uint32(g))
i=255
u=t&i
G= *_i32(a,uint32(g+4))
v=G-1
w=v&i
if uint32(t^v)<=uint32(i){goto p
}
x=1
if uint32(u)<=uint32(l1){f=x
goto a
}
if uint32(l1)<=uint32(w){f=x
goto a
}
e:y=s-1
if y!=0{g=g+8
s=y
goto o
}
goto g
p:if uint32(l1)<uint32(u){goto e
}
if uint32(w)<uint32(l1){goto e
}
return 1
q:f=h
goto a
d:C=d+1
D= *_i32(a,uint32(l0)+44)
P= *_i32(a,uint32(D)+4)
if C<P{d=C
k=D
goto h
}
goto q
i:o=N
goto j
k:p=b+6
goto l
m:if 1==o{e=c
goto b
}
A=int32(*_u16(a,uint32(p+2)))
if A&64512!=56320{e=c
goto b
}
B=c<<10+A-56613888
goto n
}
func Fn35450(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,g,h,d,c,i,l,n,o,p,e,q,f,j,r int32
var s,t,u,v int32
_,_,_=o,s,u
k=m.G0
b=k-16
m.G0=b
if l2!=0{goto f
}
g=0
if l1<32{goto g
}
if uint32(l1)<127{d=g
goto b
}
if uint32(l1)<160{goto h
}
if uint32(l1)<55296{d=g
goto b
}
h=65534
if l1&h==h{goto i
}
if uint32(l1)<57344{goto j
}
if uint32(l1-64976)<32{d=1
goto b
}
d=base.B2i32(1114111<uint32(l1))
b:c=d
a:i=c
k:if i!=0{goto l
}
switch l1-36{case 0,2,9,22,55,56,57,58,87,89:goto m
default:}
e=0
if l1<e{f=e
goto d
}
if uint32(l1)<=255{goto n
}
if 27<uint32(l1-8206){f=e
goto d
}
f=base.B2i32(uint32(l1-8232)<4294967272)
d:j=f
o:if j==0{goto e
}
r=92
*_u16(a,uint32(b)+14)=uint16(r)
s=Fn35502(m,l0,b+14,0,1)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
e:u=Fn35532(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
p:m.G0=b+16
return
f:i=base.B2i32(uint32(l1-127)<4294967201)
goto k
g:c=1
goto a
h:c=1
goto a
i:c=1
goto a
j:c=1
goto a
l:Fn35836(m,l0,l1)
a=m.M
l=m.ExcPending
if l==0{goto p
}
c:return
m:n=92
*_u16(a,uint32(b)+12)=uint16(n)
o=Fn35502(m,l0,b+12,0,1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
goto e
n:q=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
j=int32(uint32(q)>>2)&1
goto o
}
func Fn35491(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,a,i,j,c,e,k,t,f,l,n,o,d,g,u,p int32
var q,r,v,s,w int32
h=l1
a=0
c:i=l0+a
j=i-1
c=h
a:e=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if e!=32{goto d
}
k=c+1
if a==0{c=k
goto a
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(j))))
if t==32{c=k
goto a
}
e: *(*uint8)(unsafe.Add(b,uint32(i)))=uint8(e)
f=1
l=a|f
n=l0+l
o=n-f
d=c+f
f:g=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if g!=32{goto g
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(o))))
if u==32{d=d+1
goto f
}
h:if a==126{goto i
}
*(*uint8)(unsafe.Add(b,uint32(n)))=uint8(g)
h=d+1
a=a+2
goto c
j:if r!=0{goto k
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(q))))
s=p-base.B2i32(v==32)
l:w=0
*(*uint8)(unsafe.Add(b,uint32(s+l0)))=uint8(w)
return 1
b:goto j
d:if e!=0{goto e
}
p=a
q=j
r=base.B2i32(a==0)
goto b
g:if g!=0{goto h
}
p=l
q=o
r=0
goto b
i:return 0
k:s=0
goto l
}
func Fn35555(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,l,c,d,e,n,o,p,q,f,g,h,r,s,t,u int32
var i,j,k,v,w,x int32
b=int32(*_u16(a,uint32(l0)+4))
if b&16==0{goto e
}
f:return
e:if l1==0{goto g
}
if l2<0{goto h
}
if b&4==0{goto b
}
u= *_i32(a,uint32(l0)+16)
i=u-4
j= *_i32(a,uint32(i))
k=1
*_i32(a,uint32(i))=j-k
if j!=k{goto b
}
v= *_i32(a,uint32(l0)+16)
Fn34280(m,v-4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=l1
x=0
*_u16(a,uint32(l0)+4)=uint16(x)
*_i32(a,uint32(l0)+12)=l2
goto f
g:if b&4==0{goto c
}
l= *_i32(a,uint32(l0)+16)
c=l-4
d= *_i32(a,uint32(c))
e=1
*_i32(a,uint32(c))=d-e
if d!=e{goto c
}
n= *_i32(a,uint32(l0)+16)
Fn34280(m,n-4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:p=2
*_u16(a,uint32(l0)+4)=uint16(p)
return
a:return
h:if b&4==0{goto d
}
q= *_i32(a,uint32(l0)+16)
f=q-4
g= *_i32(a,uint32(f))
h=1
*_i32(a,uint32(f))=g-h
if g!=h{goto d
}
r= *_i32(a,uint32(l0)+16)
Fn34280(m,r-4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d:t=1
*_u16(a,uint32(l0)+4)=uint16(t)
*_i64(a,uint32(l0)+12)=0
return
}
func Fn35651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ad,B,ae,b,c,af,o,C,q,D,ag,ah,e,k,ai,aj int32
var ak,al,am,r,an,h,i,ao,d,g,l,E,F,s,G,t int32
var H,u,ap,I,aq,ar,J,K,L,N,v,as,at,O,P,w int32
var Q,au,R,S,T,U,V,x,av,W,X,aw,f,y,ax,ay int32
var az,aA,p,n,z,aB,Y,aC,aD,aE,Z,aF,A,aa,aG,ab int32
var j,ac,aH,aI,aJ,aK,aL int32
if l3==0{goto g
}
ad= *_i32(a,uint32(l3))
if 0<ad{goto e
}
if l0==0{goto h
}
B= *_i32(a,uint32(l0)+104)
ae= *_i32(a,uint32(l0)+108)
if B==ae-1{goto i
}
b=B+1
*_i32(a,uint32(l0)+104)=b
c= *_i32(a,uint32(l0)+88)
switch int32(uint32(c)>>28){case 0,6:goto j
case 1,7,14:goto k
case 2,4,5:goto l
case 3:goto m
case 8,9:goto n
default:}
e:return 0
g:return 0
h: *_i32(a,uint32(l3))=1
return 0
i: *_i32(a,uint32(l3))=8
return 0
k: *_i32(a,uint32(l3))=17
goto e
m:aK=Fn35652(m,l0,c,b,l1,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
return aK
n:aA= *_i32(a,uint32(l0)+4)
p=aA+20
n= -1
if b<0{j=n
goto b
}
z=c&268435455
switch int32(uint32(c)>>28)-8{case 0:goto o
case 1:goto p
default:j=n
}
b:ac=j
q:aH= *_i32(a,uint32(l0)+104)
aI=Fn35652(m,l0,ac,aH,l1,l3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto d
}
return aI
l:ao= *_i32(a,uint32(l0)+4)
d=ao+20
g= -1
if b<0{f=g
goto a
}
l=c&268435455
switch int32(uint32(c)>>28)-2{case 0:goto r
default:f=g
case 2:goto s
case 3:goto t
}
a:y=f
f:ax= *_i32(a,uint32(l0)+104)
ay=Fn35652(m,l0,y,ax,l1,l3)
a=m.M
az=m.ExcPending
if az!=0{goto d
}
return ay
j:af= *_i32(a,uint32(l0)+4)
o=af+20
C=0
if c&-268435456==1610612736{goto u
}
if 268435455<uint32(c){h=C
i=C
goto c
}
if c!=0{goto v
}
r=26272368
w:an= *_i32(a,uint32(r))
h=r+4
i=an
c:if l1!=0{goto x
}
y:return h
u:q=c&268435455
D= *_i32(a,uint32(o)+28)
if q<D{goto z
}
ah= *_i32(a,uint32(o)+8)
e=ah+(q-D)<<1
A:k=int32(*_u16(a,uint32(e)))
if k&64512!=56320{goto B
}
if uint32(k)<=57326{goto C
}
if uint32(k)<=57342{goto D
}
ak=int32(*_u16(a,uint32(e)+4))
al=int32(*_u16(a,uint32(e)+2))
h=e+6
i=ak|al<<16
goto c
z:ag= *_i32(a,uint32(o)+24)
e=ag+q<<1
goto A
B:ai=Fn35766(m,e)
a=m.M
h=e
i=ai
goto c
C:h=e+2
i=k&1023
goto c
D:aj=int32(*_u16(a,uint32(e)+2))
h=e+4
i=aj|k<<16+537985024
goto c
v:am= *_i32(a,uint32(o)+4)
r=am+c<<2
goto w
x: *_i32(a,uint32(l1))=i
goto y
s:if l==0{f=g
goto a
}
S= *_i32(a,uint32(d)+4)
T=S+l<<2
U= *_i32(a,uint32(T))
if U<=b{f=g
goto a
}
V=T+4
if l2!=0{goto E
}
F:X=2
aw= *_i32(a,uint32(V+U<<(uint(X)%32)+b<<(uint(X)%32)))
f=aw
goto a
t:ar= *_i32(a,uint32(d)+8)
J=ar+l<<1
K=int32(*_u16(a,uint32(J)))
if uint32(K)<=uint32(b){f=g
goto a
}
L=J+2
if l2!=0{goto G
}
H:P=1
w=int32(*_u16(a,uint32(L+b<<(uint(P)%32)+K<<(uint(P)%32))))
Q= *_i32(a,uint32(d)+32)
if Q<=w{goto I
}
R=w
J:y=R|1610612736
goto f
r:if l==0{f=g
goto a
}
E= *_i32(a,uint32(d)+4)
F=E+l<<2
s=int32(*_u16(a,uint32(F)))
if uint32(s)<=uint32(b){f=g
goto a
}
G=F+2
t=1
if l2!=0{goto K
}
L:aq= *_i32(a,uint32(G+s<<(uint(t)%32)+(s^-1)&t<<(uint(t)%32)+b<<2))
y=aq
goto f
K:H= *_i32(a,uint32(d)+20)
u=int32(*_u16(a,uint32(G+b<<1)))
if u<H{goto M
}
ap= *_i32(a,uint32(d)+12)
I=ap+u-H
N: *_i32(a,uint32(l2))=I
goto L
M:I=u+E
goto N
G:N= *_i32(a,uint32(d)+20)
v=int32(*_u16(a,uint32(L+b<<1)))
if v<N{goto O
}
at= *_i32(a,uint32(d)+12)
O=at+v-N
P: *_i32(a,uint32(l2))=O
goto H
O:as= *_i32(a,uint32(d)+4)
O=as+v
goto P
I:au= *_i32(a,uint32(d)+28)
R=au+(w-Q)
goto J
E:x= *_i32(a,uint32(V+b<<2))
if 0<=x{goto Q
}
av= *_i32(a,uint32(d)+12)
W=av+x&2147483647
R: *_i32(a,uint32(l2))=W
goto F
Q:W=x+S
goto R
d:return 0
p:aE= *_i32(a,uint32(p)+8)
Z=aE+z<<1
aF=int32(*_u16(a,uint32(Z)))
if uint32(aF)<=uint32(b){j=n
goto b
}
A=int32(*_u16(a,uint32(Z+b<<1)+2))
aa= *_i32(a,uint32(p)+32)
if aa<=A{goto S
}
ab=A
T:j=ab|1610612736
goto b
o:if z==0{j=n
goto b
}
aB= *_i32(a,uint32(p)+4)
Y=aB+z<<2
aC= *_i32(a,uint32(Y))
if aC<=b{j=n
goto b
}
aD= *_i32(a,uint32(Y+b<<2)+4)
ac=aD
goto q
S:aG= *_i32(a,uint32(p)+28)
ab=aG+(A-aa)
goto T
}
func Fn35713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,r,k,b,l,g,s,t,d,u,h,v,w,c,e,n int32
var i,o,x,p,y,z,q,j int32
f=0
if l1<f{j=f
}else{r= *_i32(a,uint32(l0)+16)
if r<=l1{j=f
}else{k= *_i32(a,uint32(l0))
if k!=0{b= *_i32(a,uint32(l3)+4)
l= *_i32(a,uint32(b)+20)
g=int32(*_u16(a,uint32(k+l1<<1)))
if g<l{s= *_i32(a,uint32(b)+4)
c=b
e=s+g
}else{t= *_i32(a,uint32(b)+12)
c=b
e=t+g-l
}
}else{d= *_i32(a,uint32(l3)+4)
u= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(u+l1<<2))
if 0<=h{v= *_i32(a,uint32(d)+4)
c=d
e=v+h
}else{w= *_i32(a,uint32(d)+12)
c=d
e=w+h&2147483647
}
}
*_i32(a,uint32(l2))=e
n= *_i32(a,uint32(l0)+8)
if n!=0{i=int32(*_u16(a,uint32(n+l1<<1)))
o= *_i32(a,uint32(c)+32)
if o<=i{x= *_i32(a,uint32(c)+28)
p=x+(i-o)
}else{p=i
}
q=p|1610612736
}else{y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y+l1<<2))
q=z
}
*_i32(a,uint32(l3)+12)=q
j=1
}
}
return j
}
func Fn36014(m*base.Module)int32{a:=m.M
var n,e,k,f,g,o,h,p,q,c,r,s,t,l,u,v int32
var w,x,d,i,y,z,j,A,B,C,D,E,F,G,H,I int32
var J,b,K int32
_,_,_=A,G,I
n=m.G0
e=n-4096
m.G0=e
k= *(*int32)(unsafe.Add(a,_consts[227]))
if k!=0{j=k
goto d
}
f=0
g=Fn37783(m,9303019)
a=m.M
if g!=0{goto e
}
f:h=Fn37783(m,9298737)
a=m.M
if h==0{d=f
goto b
}
p=int32(*_u8(a,uint32(h)))
if p==0{d=f
goto b
}
q=Fn37997(m,h)
a=m.M
if 4096<=uint32(q+6){d=f
goto b
}
c=Fn37991(m,e,h)
a=m.M
r=Fn37997(m,c)
a=m.M
s=47
*_u16(a,uint32(r+c))=uint16(s)
t=Fn37997(m,c)
a=m.M
l=t+c
u=int32(*(*uint8)(unsafe.Add(a,_consts[228])))
*_u8(a,uint32(l)+4)=uint8(u)
v= *(*int32)(unsafe.Add(a,_consts[229]))
*_i32(a,uint32(l))=v
i=c
g:if i!=0{j=i
goto d
}
y= *(*int32)(unsafe.Add(a,_consts[230]))
if y==0{goto c
}
Fn36001(m,-1,9776529,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:I=Fn16409(m,524288)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=Fn17226(m,1124,8880088)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+8)=10958
*_i32(a,uint32(b)+12)=23100
*_i32(a,uint32(b)+16)=10960
*_i32(a,uint32(b)+20)=23101
*_i32(a,uint32(b)+24)=23102
*_i32(a,uint32(b)+28)=23103
*_i32(a,uint32(b)+32)=23104
*_i32(a,uint32(b)+36)=23105
*_i32(a,uint32(b)+40)=23106
*(*int32)(unsafe.Add(a,_consts[231]))=b
m.G0=e+4096
return 0
d:A=Fn19303(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn19277(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto h
}
G=Fn19304(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
b:i=d
goto g
i:w=Fn37997(m,g)
a=m.M
if 4096<=uint32(w+1){d=f
goto b
}
x=Fn37991(m,e,g)
a=m.M
d=x
goto b
e:o=int32(*_u8(a,uint32(g)))
if o!=0{goto i
}
goto f
a:return 0
h:E= *(*int32)(unsafe.Add(a,_consts[230]))
if E==0{goto c
}
Fn36001(m,-1,9773997,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
goto c
}
func Fn36082(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,b,l,n,d,e,o,f,g,h,i,j,c,p,q,r int32
var s,t,u,v,w int32
_=p
k=m.G0
b=k-160
m.G0=b
if l1!=0{goto b
}
Fn37790(m,9260470,9121416,240,8690432)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560245,9121416,241,8690432)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:l=int32(*_u16(a,uint32(l1)))
if l!=2{goto c
}
if l0&16!=0{goto d
}
e:m.G0=b+160
return
d:if l2==1{goto f
}
o= *_i32(a,uint32(l1)+28)
f= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(l1)+20)
h=f
i=g
j=o
c=f-g
g: *_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=i
p=Fn37959(m,b+16,9763996,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[r].(func(*base.Module,int32))(m,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1)+24)
Fn36081(m,t,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto e
f:n= *_i32(a,uint32(l1)+20)
d= *_i32(a,uint32(l1)+28)
e= *_i32(a,uint32(l1)+24)
h=e
i=n
j=d
c=d-e
goto g
a:return
}
func Fn36084(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,d,b,c,e,f,n,g,h,i,o,p,q,r int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
if l0!=0{goto e
}
b:r=m.G0
m.G0=r+32
return
d:base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0))
if d!=0{goto h
}
i:if l1!=0{goto j
}
c:Fn38023(m,l0)
a=m.M
goto b
h:b=d
c=l0+4
k:if l1!=0{goto l
}
m:Fn38023(m,b)
a=m.M
n:g= *_i32(a,uint32(c))
if g!=0{b=g
c=c+4
goto k
}
goto i
o:f= *_i32(a,uint32(e)+12)
if f==0{goto g
}
m.T0[f].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto n
l:e= *(*int32)(unsafe.Add(a,_consts[233]))
if e!=0{goto o
}
goto m
a:return
p:i= *_i32(a,uint32(h)+12)
if i==0{goto f
}
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
j:h= *(*int32)(unsafe.Add(a,_consts[233]))
if h!=0{goto p
}
goto c
goto c
}
func Fn36735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,c,n,f,g,o,p,d,b,j,q,r,s,t,u,v int32
var h,k,e,w,x,i,y,z,A int32
_,_,_,_,_=o,r,u,w,y
l=m.G0
c=l-16
m.G0=c
if l4!=0{i=9576728
goto b
}
n= *_i32(a,uint32(l3))
f=l2+n
g=0
o=Fn36870(m,l0,9582283,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<l1{goto c
}
e=g
d:if l1<=e{i=9582284
goto b
}
w=Fn37951(m,e+f,1,l1-e,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=9582284
b:y=Fn36870(m,l0,i,0)
a=m.M
z=m.ExcPending
if z==0{A= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=A+l1
m.G0=c+16
return
}
a:return
c:d=g
b=0
e:j=b+f
q=int32(*_u8(a,uint32(j)))
if 95<=uint32((q-32)&255){goto f
}
h=d
g:k=b+1
if l1!=k{d=h
b=k
goto e
}
e=h
goto d
f:r=Fn37951(m,d+f,1,b-d,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(j)))
*_i32(a,uint32(c))=t
u=Fn36870(m,l0,8432143,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=b+1
goto g
}
func Fn36795(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,c,h,w,i,d,e,x,f,j,k,l,y,n int32
var o,g,p,q,z,A,B,r,s,b int32
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
c=v-16
m.G0=c
h=l0-44032
if uint32(h)<=11171{goto d
}
*_i32(a,uint32(c)+12)=l0
d=1
e=Fn37970(m,c+12,26633248,6843,8,23389)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if e==0{b=d
goto a
}
f=int32(*_u8(a,uint32(e)+5))
j=f&31
if j==0{b=d
goto a
}
if f&32!=0{goto e
}
k=1
f:if k==0{b=d
goto a
}
l=int32(*_u16(a,uint32(e)+6))
if f&64!=0{goto g
}
n=l<<2+26688000
o=j
h:g=n
p=0
q=o
i:z= *_i32(a,uint32(g))
A=Fn36795(m,z,l1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
r=A+p
s=q-1
if s!=0{g=g+4
p=r
q=s
goto i
}
b=r
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:w=base.I32_rem_u_s(h&65535,int32(28))
if w!=0{goto j
}
i=2
k:b=i
goto a
j:i=3
goto k
b:return 0
e:k=l1
goto f
g:y=28253536
*(*int32)(unsafe.Add(a,_consts[234]))=l
n=y
o=1
goto h
}
func Fn36928(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,x,j,k,l,n,o,y,c,p,z,A,d,f,q int32
var B,C,D,g,r,E,F,s,e,h,t,G,H,I,i,u int32
var v,J int32
w=m.G0
b=w-16
m.G0=b
x=int32(*_u8(a,uint32(l0+236)))
if x!=0{Fn36922(m,l0)
a=m.M
}else{j=l0+224
k= *_i32(a,uint32(j))
l=l0+228
n= *_i32(a,uint32(l))
if k==n{Fn36922(m,l0)
a=m.M
o=0
*_i32(a,uint32(j))=o
y= *_i32(a,uint32(l))
c=o
p=y
}else{c=k
p=n
}
if p-1==c{z=134
*_u8(a,uint32(b)+15)=uint8(z)
s=c
}else{A=6
*_u8(a,uint32(b)+15)=uint8(A)
d=l0+(c+0)
f=b+15
q=1
for{B=int32(*_u8(a,uint32(d)))
C=int32(*_u8(a,uint32(f)))
D=B^C
*_u8(a,uint32(d))=uint8(D)
g=1
r=q-g
if r!=0{d=d+g
f=f+g
q=r
continue
}
break
break
}
E=128
*_u8(a,uint32(b)+15)=uint8(E)
F= *_i32(a,uint32(l0+228))
s=F-1
}
e=l0+(s+0)
h=b+15
t=1
for{G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(h)))
I=G^H
*_u8(a,uint32(e))=uint8(I)
i=1
u=t-i
if u!=0{e=e+i
h=h+i
t=u
continue
}
break
break
}
Fn36922(m,l0)
a=m.M
}
v= *_i32(a,uint32(l0+232))
if v!=0{base.MemoryCopy(m,l1,l0+0,v)
}else{}
J=1
*_u8(a,uint32(l0+236))=uint8(J)
*_i32(a,uint32(l0+224))=0
m.G0=b+16
return
}
func Fn37435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,r,h,i,c,s,j,t,u,k,l,n,d,v,w,o int32
var p int32
var e,f,g,x,q int64
if l2|l3!=0{goto e
}
p=0
f:return p
e:b=Fn38022(m,l2+l3)
a=m.M
if b==0{goto g
}
e=base.I64_extend_i32_u(l2)
if l0!=0{goto h
}
q=Fn37497(m,l1,b,e)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
if q<0{goto j
}
if uint64(q)<uint64(e){goto k
}
if l3==0{goto a
}
l:l=l2+b
n=0
*_u8(a,uint32(l))=uint8(n)
if l2==n{goto a
}
d=b
m:v=int32(*_u8(a,uint32(d)))
if v==0{goto n
}
o:o=d+1
if uint32(o)<uint32(l){d=o
goto m
}
a:p=b
goto f
g:if l4!=0{goto p
}
q:return 0
p: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=14
goto q
h:r=int32(*_u8(a,uint32(l0)))
if r!=1{goto b
}
f= *_i64(a,uint32(l0)+16)
g=f+e
if uint64(g)<uint64(f){goto b
}
x= *_i64(a,uint32(l0)+8)
if uint64(g)<=uint64(x){goto r
}
b:h=0
*_u8(a,uint32(l0))=uint8(h)
c=h
c:if c==0{goto s
}
if l2!=0{goto t
}
u:if l3!=0{goto l
}
goto a
r:i= *_i32(a,uint32(l0)+4)
if i!=0{*_i64(a,uint32(l0)+16)=g
c=i+base.I32_wrap_i64(f)
goto c
}
c=0
goto c
s:if l4!=0{goto v
}
w:Fn38023(m,b)
a=m.M
return 0
v: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=14
goto w
t:base.MemoryCopy(m,b,c,l2)
goto u
i:return 0
j:if l1==0{goto x
}
j=Fn37471(m,l1)
a=m.M
if l4==0{goto d
}
t= *_i32(a,uint32(j))
*_i32(a,uint32(l4))=t
u= *_i32(a,uint32(j)+4)
k=u
y: *_i32(a,uint32(l4)+4)=k
d:Fn38023(m,b)
a=m.M
return 0
x:if l4==0{goto d
}
*_i32(a,uint32(l4))=18
k=0
goto y
k:if l4!=0{goto z
}
A:Fn38023(m,b)
a=m.M
return 0
z: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=17
goto A
n:w=32
*_u8(a,uint32(d))=uint8(w)
goto o
}
func Fn37519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,y,z,A,B,C,b,p,D,t,E,u,U,l,q,c int32
var r,d,F,n,v,V,w,x,s,W,X,G,Y,o,g,h int32
var H,I,J,e,f,i,K,L,N,O,P,Q,R,j,S,T int32
var Z,aa int32
_=V
k=l1
if k!=0{goto f
}
g:return 0
f:y=1
z=int32(uint32(l2)>>11)&3
switch z-y{case 0:goto h
case 1:goto i
case 2:goto j
default:B=y
C=z
}
k:b=Fn38022(m,20)
a=m.M
if b==0{goto l
}
p=Fn38022(m,k+1)
a=m.M
*_i32(a,uint32(b))=p
if p==0{goto m
}
if k!=0{goto n
}
o:D=0
*_i32(a,uint32(b)+16)=D
*_i64(a,uint32(b)+8)=0
*_u16(a,uint32(b)+4)=uint16(k)
*_u8(a,uint32(k+p))=uint8(D)
if B!=0{goto p
}
t=0
if b==t{goto q
}
E= *_i32(a,uint32(b)+8)
if E==0{goto r
}
S=E
s:T=S
t:if T!=5{goto u
}
Z= *_i32(a,uint32(b))
Fn38023(m,Z)
a=m.M
aa= *_i32(a,uint32(b)+12)
Fn38023(m,aa)
a=m.M
Fn38023(m,b)
a=m.M
if l3!=0{goto v
}
w:goto g
d:B=0
C=A
goto k
h:A=2
goto d
j:if l3!=0{goto x
}
y:return 0
i:A=4
goto d
x: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=18
goto y
l:if l3!=0{goto z
}
A:return 0
z: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=14
goto A
m:Fn38023(m,b)
a=m.M
return 0
n:base.MemoryCopy(m,p,l0,k)
goto o
p:return b
q:T=1
goto t
r:u=int32(*_u16(a,uint32(b)+4))
if u==0{goto B
}
U= *_i32(a,uint32(b))
l=0
q=1
c=t
C:r=l+U
d=int32(*_u8(a,uint32(r)))
if 0<=base.I32_extend8_s(d){goto D
}
n=1
v=0
V=base.B2i32(d&224==192)
if d&224==192{w=v
x=n
goto e
}
if d&240==224{goto E
}
if d&248!=240{goto F
}
w=v
x=3
e:s=x+l
if uint32(u)<=uint32(s){goto G
}
W=int32(*_i8(a,uint32(r)+1))
if-64<=W{goto H
}
if d&224==192{goto I
}
X=int32(*_i8(a,uint32(r)+2))
if-65<X{goto J
}
if w!=0{goto K
}
G=0
Y=int32(*_i8(a,uint32(r)+3))
if-64<=Y{e=G
f=c
i=n
goto a
}
o=s
g=G
h=c
b:H=o+1
if uint32(H)<uint32(u){l=H
q=g
c=h
goto C
}
I=g
J=h
L:e=I
f=J
i=0
a:switch C{case 0:goto M
case 1:goto N
case 2,3:goto O
default:j=4
case 5:goto P
}
c: *_i32(a,uint32(b)+8)=j
S=j
goto s
B:I=1
J=t
goto L
D:if 31<uint32(d){o=l
g=q
h=c
goto b
}
if int32(1)<<(uint(d)%32)&9728!=0{goto Q
}
F=0
R:if F!=0{o=l
g=q
h=c
goto b
}
o=l
g=q
h=1
goto b
Q:F=base.B2i32(uint32(d)<=13)
goto R
E:w=1
x=2
goto e
F:e=v
f=c
i=n
goto a
G:e=0
f=c
i=n
goto a
H:e=0
f=c
i=n
goto a
I:o=s
g=0
h=c
goto b
J:e=0
f=c
i=n
goto a
K:o=s
g=0
h=c
goto b
P:j=5
goto c
M:O=1
if(e^-1|f)&O==0{j=O
goto c
}
P=4
if e&f!=0{goto S
}
Q=3
T:if i!=0{goto U
}
R=Q
V:j=R
goto c
N:if f!=0{goto W
}
L=1
X:if e!=0{goto Y
}
N=5
Z:j=N
goto c
O:if i!=0{goto aa
}
K=2
ab:j=K
goto c
aa:K=5
goto ab
W:L=5
goto X
Y:N=L
goto Z
S:Q=P
goto T
U:R=P
goto V
u:return b
v: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=18
goto w
}
func Fn37625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,b,c,i,j,k,q,l,n,r,o,d,s,t,u int32
var v,e,f,p int32
g=0
if 4<=uint32(l4){h=4
b=g
for{c=b+l3
i=int32(*_u8(a,uint32(c)+1))
if i&248!=240{e=b
}else{j=int32(*_u8(a,uint32(c)+3))
k=248
if j&k!=k{e=b
}else{q=int32(*_u8(a,uint32(c)))
l=b+2
n=l3+l
r=int32(*_u8(a,uint32(n)))
o=(j<<8&1792|(i<<19&3670016|q<<11)|r)<<1
if l2!=0{d=b+(l1+h)+o
}else{d=o-(b+l1)-4
}
s=int32(uint32(d)>>12)
*_u8(a,uint32(c))=uint8(s)
t=int32(uint32(d)>>1)
*_u8(a,uint32(n))=uint8(t)
u=int32(uint32(d)>>9)|248
*_u8(a,uint32(c)+3)=uint8(u)
v=int32(uint32(d)>>20)&7|240
*_u8(a,uint32(c)+1)=uint8(v)
e=l
}
}
f=e+2
if uint32(f)<=uint32(l4-h){b=f
continue
}
break
break
}
p=f
}else{p=g
}
return p
}
func Fn37723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,c,b,o,g,d,e,p,i,q,j,k,r,s,f,t int32
var u,v,w,l int32
var n int64
h=l2
c=l0+8
if l1==0{goto a
}
if uint32((h-260)&65535)<65533{goto a
}
if l4!=0{goto d
}
a:if c!=0{goto e
}
f:return 0
d:b=Fn38022(m,52)
a=m.M
if b==0{goto g
}
o=Fn37997(m,l4)
a=m.M
g=o+1
d=Fn38022(m,g)
a=m.M
if d==0{goto b
}
if g==0{goto b
}
base.MemoryCopy(m,d,l4,g)
b: *_i32(a,uint32(b))=d
if d==0{goto h
}
n=0
*_i64(a,uint32(b)+28)=n
*_u16(a,uint32(b)+4)=uint16(h)
e=b+40
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=n
p=0
*_u8(a,uint32(b)+36)=uint8(p)
i=Fn37486(m,l0,l1,23798,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if i!=0{goto i
}
j= *_i32(a,uint32(b))
k=Fn37997(m,j)
a=m.M
if k!=0{goto j
}
k:r= *_i32(a,uint32(b))
Fn38023(m,r)
a=m.M
s= *_i32(a,uint32(e)+8)
Fn38023(m,s)
a=m.M
*_i32(a,uint32(e)+8)=0
f= *_i32(a,uint32(b)+28)
if f!=0{goto l
}
m:v= *_i32(a,uint32(b)+32)
Fn37720(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
Fn38023(m,b)
a=m.M
l=0
n:return l
e: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=18
goto f
g:if c!=0{goto o
}
p:return 0
o: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=14
goto p
h:Fn38023(m,b)
a=m.M
if c!=0{goto q
}
r:return 0
q: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=14
goto r
c:return 0
i:l=i
goto n
j:base.MemoryFill(m,j,int32(0),k)
goto k
l:t=int32(*_u8(a,uint32(f)+1))
if t==1{goto s
}
t:Fn38023(m,f)
a=m.M
goto m
s:u= *_i32(a,uint32(f)+4)
Fn38023(m,u)
a=m.M
goto t
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
