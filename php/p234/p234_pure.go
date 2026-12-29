//go:build !arm64 && !amd64

package p234
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p233"
"unsafe"
)
func Fn237(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,w,x,y,o,z,A,B,p,q,d,C,D,r,g int32
var E,h,F,G,i,H int32
var s,I,J,f,j,k,e,K,l,t,u,n,v int64
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+32)=1
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(c+-48))=c+ -32
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+8)=c+ -16
*_i32(a,uint32(b)+12)=c+ -24
if x==8{goto c
}
o=0
d:z=Fn11539(m,w,o,8784344,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!= -1{goto e
}
f:m.G0=b- -64
return
c:o=l0+16
goto d
a:return
e:B= *_i32(a,uint32(b)+60)
p= *_i32(a,uint32(B))
q=p-8
d= *_i32(a,uint32(q))
if d==0{goto g
}
s=1
*_i64(a,uint32(d)+16)=s
*_i64(a,uint32(d)+8)=s
I= *_i64(a,uint32(b)+40)
J= *_i64(a,uint32(b)+32)
f= *_i64(a,uint32(b)+48)
*_i64(a,uint32(d))=f
base.MemoryFill(m,d+72,int32(0),int32(104))
j=base.I64_rem_s(f,int64(100))
k=base.I64_rem_s(f,int64(400))
if f&3==0{goto h
}
i:g=9854432
b:e=7
K=int64(*_i32(a,uint32(g)+4))
l=63
t=j>>(uint(l)%64)&100+j
E=base.I32_div_u_s(base.I32_wrap_i64(k>>(uint(l)%64)&400+k)&65535,int32(100))
u=base.I64_rem_s(K+(t+int64(uint64(t)>>2)-base.I64_extend_i32_u(E<<1))+e,e)
n=u>>(uint(l)%64)&e+u
if 4<n{goto j
}
v=n
k:h= *_i32(a,uint32(q))
*_i32(a,uint32(h)+196)=1
*_i64(a,uint32(h)+88)=I*e+J-v-7
Fn387(m,h,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l:G= *_i32(a,uint32(b)+60)
i= *_i32(a,uint32(G))
H= *_i32(a,uint32(i))
*_i32(a,uint32(i))=H+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=i
goto f
g:C= *_i32(a,uint32(p)+16)
Fn195(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto l
h:r=9854368
if j!=0{g=r
goto b
}
if k==0{g=r
goto b
}
goto i
j:v=n-e
goto k
}
func Fn251(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,t,u,e,j,v,w,x,f,y,z,A,B,C,D int32
var h,E,k,F,l,b,n,G,o,p,H,I,d,i,g,J int32
var K,L,N,q,O,r int32
var P int64
_,_=z,C
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
if t!=0{goto e
}
e= *_i32(a,uint32(l0)+16)
j=e-24
v=int32(*_u8(a,uint32(j)))
if v==0{goto f
}
f=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
P=int64(*_i32(a,uint32(e-20)))
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=P
z=Fn13293(m,f,8916319,13,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn252(m,j,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn13293(m,f,8926112,8,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=Fn13540(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k= *_i32(a,uint32(h)+20)
if k==0{goto b
}
F= *_i32(a,uint32(h)+16)
l=k
b=F
n=0
g:G=int32(*_u8(a,uint32(h)+8))
if G&4!=0{goto h
}
o=b+32
p= *_i32(a,uint32(b)+24)
H=int32(*_u8(a,uint32(b)+8))
if H!=12{d=b
i=o
g=p
goto d
}
I= *_i32(a,uint32(b))
d=I
i=o
g=p
d:J=int32(*_u8(a,uint32(d)+8))
if J==0{goto c
}
K=Fn13284(m,f,g,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto c
}
N=int32(*_u8(a,uint32(d)+9))
if N==0{goto c
}
q= *_i32(a,uint32(d))
O= *_i32(a,uint32(q))
*_i32(a,uint32(q))=O+1
c:r=l-1
if r!=0{l=r
b=i
n=g
goto g
}
b:m.G0=c+16
return
e:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto b
}
a:return
f:w= *_i32(a,uint32(e)+16)
Fn195(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:d=b
i=b+16
g=n
goto d
}
func Fn503(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,F,q,G,e,H,c,r,k,b,f,I,s,J,l,n int32
var t,u,v,g,w,h,x,K,L,y,N,z,O,A,P,Q int32
var R,B,i,d,o,S,C,D,p,T,U,V,E,W,X int32
j=0
F= *_i32(a,uint32(l0)+28)
if F!=2{goto f
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==8{goto g
}
y=r
h:if y&255==6{goto i
}
z=Fn11520(m,c,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if z!=0{B=z
goto d
}
A= *(*int32)(unsafe.Add(a,_consts[1]))
if A==0{goto j
}
Q= *_i32(a,uint32(A)+4)
Fn11503(m,5,1,Q+20,0,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
f:q=2
Fn11502(m,q,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
H=m.ExcPending
if H==0{return
}
a:return
b:o=Fn567(m,i,d,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if o==0{goto k
}
C=2
*_i32(a,uint32(l1)+8)=C
D=0
p=Fn577(m,l0- -64,D,9844351,D,C)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if p!=0{goto l
}
m:if d!=0{goto n
}
e:return
d:i=0
d=B
goto b
g:k= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==0{i=k
d=j
goto b
}
f= *_i32(a,uint32(k)+16)
if f==b{i=k
d=j
goto b
}
I=int32(*_u8(a,uint32(b)+16))
if I&1!=0{goto o
}
v=f
p:g= *_i32(a,uint32(v)+8)
w=base.B2i32(g==b)
if g==b{h=w
goto c
}
if g!=0{v=g
goto p
}
h=w
c:x=h
q:if x!=0{goto r
}
L=int32(*_u8(a,uint32(l0)+56))
y=L
goto h
o:s= *_i32(a,uint32(f)+312)
if s==0{goto s
}
J= *_i32(a,uint32(f)+328)
l=J
n=s-1
t:t= *_i32(a,uint32(l))
u=base.B2i32(t==b)
if t==b{h=u
goto c
}
if n!=0{l=l+4
n=n-1
goto t
}
h=u
goto c
s:x=0
goto q
r:K= *_i32(a,uint32(c))
i=K
d=j
goto b
i:N= *_i32(a,uint32(c))
B=N
goto d
j:Fn11503(m,9,1,0,34,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
k: *_i32(a,uint32(l1)+8)=2
return
l:U=Fn19830(m,o,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto u
}
E=2
v: *_i32(a,uint32(l1)+8)=E
Fn18570(m,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto m
u:E=3
goto v
n:Fn20024(m,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
goto e
}
func Fn526(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,e,s,t,u,v,f,c,w,x,g int32
var h,d,y,z,i,A,B,C int32
var D,j,k,l int64
n=m.G0
b=n-32
m.G0=b
*_i64(a,uint32(b)+16)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b)+8)=b+16
p=Fn11538(m,o,8784289,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(l0)+28)
if r==3{goto c
}
d:D= *_i64(a,uint32(b)+16)
if D<0{goto e
}
v= *_i32(a,uint32(b)+28)
f=0
c=Fn577(m,v,f,9844351,f,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto f
}
x= *_i32(a,uint32(b)+24)
g=1
h=0
d=Fn577(m,x,g,h,h,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto g
}
j=4026531840
k= *_i64(a,uint32(b)+16)
if j<=k{goto h
}
l=k
i:i=Fn579(m,c,d,base.I32_wrap_i64(l))
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18570(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18570(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=0{goto j
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c:e=0
Fn10898(m,e,8192,8416037,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[2]))
if t!=0{goto b
}
goto d
e:Fn11511(m,3,9434711,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn18570(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:l=j
goto i
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
goto b
}
func Fn613(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,o,p,g,q,h,i,r,s,e,t,j,k,u,v int32
var w,l,x,y,n,z,A,f,B,C,D,E,c int32
var F,G,H,I int64
_=u
b= *_i32(a,uint32(l0)+4)
d= -1
switch l1{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
default:c=d
}
a:return c
g:A= *_i32(a,uint32(b)+64)
if A!=0{c=d
goto a
}
f=0
if l2==f{c=f
goto a
}
*_i32(a,uint32(l2)+4)=2
B= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=B
H= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=H
I= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+16)=I
C=int32(*_u8(a,uint32(b)+4))
D=int32(*_u8(a,uint32(l2)+24))
E=C|D&254
*_u8(a,uint32(l2)+24)=uint8(E)
c=f
goto a
e:y= *_i32(a,uint32(b)+64)
if y!=0{c=d
goto a
}
n=0
if l2==n{c=n
goto a
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=z
return 0
h:l=0
if l2==l{c=l
goto a
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=x
return 0
f:i=0
if l2==i{c=i
goto a
}
F= *_i64(a,uint32(l0)+144)
G= *_i64(a,uint32(l0)+136)
if F!=G{goto b
}
r= *_i32(a,uint32(b)+64)
if r==0{goto b
}
s= *_i32(a,uint32(b)+32)
e=Fn16442(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if e==0{goto b
}
j= *_i32(a,uint32(l0)+152)
if uint32(e)<uint32(j){goto i
}
k=j
j:u=Fn11209(m,l0,k)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b:w= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=w
return 0
d:o= *_i32(a,uint32(b)+64)
if o!=0{c=d
goto a
}
if l2==0{goto k
}
p= *_i32(a,uint32(b))
g=Fn37915(m,p,l0+82)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(l2))=g
if g!=0{goto l
}
h= -1
m:return h
k:return 0
c:return 0
l:h=0
goto m
i:k=e
goto j
}
func Fn663(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,x,y,k,l,c,d,n,o,p,q,e,z,r,s int32
var f,g,t,u,v,w,h,A,b int32
if l1==0{goto c
}
switch l0{case 0:goto d
case 1,8,13:goto e
default:b= -34
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 9:goto k
case 10:goto l
case 11:goto m
case 12:goto n
case 14:goto o
case 15:goto p
}
a:return b
m:s=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if s!=0{goto q
}
h=l1
r:A=0
*_u8(a,uint32(h))=uint8(A)
b=h-l1+1
goto a
k: *_i32(a,uint32(l1))=1
return 0
b:return r+1
l:k= *(*int32)(unsafe.Add(a,_consts[3]))
l=int32(*_u8(a,uint32(k)))
if l!=0{goto s
}
e=l1
t:z=0
*_u8(a,uint32(e))=uint8(z)
r=e-l1
goto b
u:x= *(*int32)(unsafe.Add(a,_consts[3]))
y=Fn37997(m,x)
a=m.M
r=y
goto b
c:i= -34
if 15<uint32(l0){b=i
goto a
}
if int32(1)<<(uint(l0)%32)&62459!=0{return 4
}
if l0==10{goto u
}
if l0!=11{b=i
goto a
}
return 17
p: *_i32(a,uint32(l1))=1088
return 0
e:j=0
*_i32(a,uint32(l1))=j
return j
i: *_i32(a,uint32(l1))=250
return 0
h: *_i32(a,uint32(l1))=2
return 0
g: *_i32(a,uint32(l1))=10000000
return 0
f: *_i32(a,uint32(l1))=2
return 0
n: *_i32(a,uint32(l1))=20000000
return 0
j: *_i32(a,uint32(l1))=10000000
return 0
o: *_i32(a,uint32(l1))=1
return 0
d: *_i32(a,uint32(l1))=1
return 0
s:c=k+1
d=l1
n=l
v: *_u8(a,uint32(d))=uint8(n)
o=1
p=d+o
q=int32(*_u8(a,uint32(c)))
if q!=0{c=c+o
d=p
n=q
goto v
}
e=p
goto t
q:f=9373675
g=l1
t=s
w: *_u8(a,uint32(g))=uint8(t)
u=1
v=g+u
w=int32(*_u8(a,uint32(f)))
if w!=0{f=f+u
g=v
t=w
goto w
}
h=v
goto r
}
func Fn785(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,c,r,f,g,s,t,h,d,e,u,i,v,j int32
var k,l,w,n,x,o,y,z,A,B,C,D,E int32
p=m.G0
b=p-48
m.G0=b
q= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+20)=r
f=16
g=c-f
*_i32(a,uint32(b)+44)=g
*_i32(a,uint32(b)+24)=b+36
*_i32(a,uint32(b)+16)=b+40
s=Fn11538(m,q,9211129,b+f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
h= *_i32(a,uint32(b)+40)
d= *_i32(a,uint32(h))
e=d-72
u=int32(*_u8(a,uint32(e)))
if u==0{goto c
}
j= *_i32(a,uint32(b)+36)
k= *_i32(a,uint32(j)+16)
if k==0{goto d
}
*_i32(a,uint32(c-12))=e
l= *_i32(a,uint32(h))
w= *_i32(a,uint32(l))
*_i32(a,uint32(l))=w+1
n=d-68
x= *_i32(a,uint32(n))
o=Fn22908(m,x,j+20,k,g,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if o!=0{goto e
}
D=1
*_u8(a,uint32(c-8))=uint8(D)
Fn13516(m,d-32,b+44)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+48
return
a:return
c:i=0
Fn13876(m,i,9048417,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:z= *_i32(a,uint32(n))
A=Fn22924(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b))=A
Fn743(m,e,o,8621706,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn817(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,b,p,q,r,s,e,t,f,g,u,h,i,c,v int32
var j,w,x,k,l,y,z,A,B,C,D,E,F,G,H int32
var d int64
_,_=B,G
n=0
o=m.G0
b=o-8224
m.G0=b
*_u8(a,uint32(b)+15)=uint8(n)
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8220
*_i32(a,uint32(b)+4)=b+8216
*_i32(a,uint32(b)+8)=b+15
q=Fn11538(m,p,9136247,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto b
}
s=int32(*_u8(a,uint32(b)+15))
if s!=0{goto c
}
e=8
d:t= *_i32(a,uint32(b)+uint32(_consts[6]))
f= *(*int32)(unsafe.Add(a,_consts[7]))
if f==0{goto e
}
h=f
f:i=0
c=Fn863(m,i,t,9137603,e,i,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto g
}
j=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
Fn13263(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=b+16
l=0
base.MemoryFill(m,k,l,int32(8192))
y=Fn11221(m,c,k,8191,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto h
}
i:G=Fn11207(m,c,3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+8224
return
a:return
c:e=9
goto d
e:g=Fn11243(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=g
h=g
goto f
g: *_i32(a,uint32(l1)+8)=2
goto b
h:d=0
j:A= *(*int32)(unsafe.Add(a,_consts[8]))
if A!=0{goto k
}
Fn11563(m,l1,d,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn11221(m,c,b+16,8191,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{d=d+1
goto j
}
goto i
k:B=Fn11207(m,c,3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn1200(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,p,z,c,A,d,b,B,i,e,C,q,D,j,k,r int32
var s,t,f,u,g,v,E,l,w,x,F,n,G,H,o,I int32
var J,K,L,N,O,h,P,Q int32
y= *_i32(a,uint32(l0)+28)
if y!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[9]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto e
}
o=b
f:if o==0{goto g
}
J= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
d:p=1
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
h: *_i32(a,uint32(l1)+8)=1
return
i:L= *_i32(a,uint32(n)+16)
N=0
*_u8(a,uint32(n+L)+20)=uint8(N)
O= *_i32(a,uint32(w))
h= *_i32(a,uint32(O)+24)
*_i32(a,uint32(l1))=h
P=int32(*_u8(a,uint32(h)+4))
if P&64!=0{goto j
}
Q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Q+1
*_i32(a,uint32(l1)+8)=262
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
if C&1!=0{goto k
}
t=e
l:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto b
}
if f!=0{t=f
goto l
}
g=u
b:v=g
m:if v==0{goto n
}
E= *_i32(a,uint32(d))
l=E
c:w=l-496
x= *_i32(a,uint32(w))
F= *_i32(a,uint32(x)+32)
if F!=4{goto h
}
n= *_i32(a,uint32(x)+24)
if n!=0{goto i
}
*_i32(a,uint32(l1)+8)=6
G= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(l1))=G
return
n:H= *(*int32)(unsafe.Add(a,_consts[9]))
o=H
goto f
k:q= *_i32(a,uint32(e)+312)
if q==0{goto o
}
D= *_i32(a,uint32(e)+328)
j=D
k=q-1
p:r= *_i32(a,uint32(j))
s=base.B2i32(r==b)
if r==b{g=s
goto b
}
if k!=0{j=j+4
k=k-1
goto p
}
g=s
goto b
o:v=0
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
j: *_i32(a,uint32(l1)+8)=6
return
}
func Fn1209(m*base.Module,l0 int32){a:=m.M
var x,y,z,e,l,A,f,n,o,g,h,p,q,B,C,r int32
var i,s,j,t,k,D,E,F,d,G,b,H,u,I,J,K int32
var L,c,N,v,O,P,Q,R int32
var w int64
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
e=z-16
m.G0=e
l=l0-56
A= *_i32(a,uint32(l))
if A==0{goto d
}
f=l0-52
n=e+12
if n!=0{goto f
}
o=f+24
g:g= *_i32(a,uint32(f))
*_i32(a,uint32(o))=g
if g!=0{goto h
}
h=0
i:if h!=0{goto j
}
k:D= *_i32(a,uint32(l))
Fn24741(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13518(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=l0-24
G= *_i32(a,uint32(d))
if G==0{goto d
}
b= *_i32(a,uint32(l0-12))
if b==0{goto c
}
H= *_i32(a,uint32(b))
u=H-1
*_i32(a,uint32(b))=u
if u==0{goto l
}
J= *_i32(a,uint32(b)+4)
if J&-1008!=0{goto c
}
Fn13207(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:Fn11603(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= *_i32(a,uint32(l0-8))
if c==0{goto b
}
N= *_i32(a,uint32(c))
v=N-1
*_i32(a,uint32(c))=v
if v==0{goto m
}
P= *_i32(a,uint32(c)+4)
if P&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b: *_i32(a,uint32(d)+16)=0
w=0
*_i64(a,uint32(d)+8)=w
*_i64(a,uint32(d))=w
d:Fn13600(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
m.G0=e+16
return
e:base.Wasm_trap_unreachable()
for{}
f:o=n
goto g
h:h=g+8
goto i
j:p=h
n:q= *_i32(a,uint32(p))
B=int32(*_u8(a,uint32(q)+5))
if B&2==0{goto o
}
p:r=e+12
if r!=0{goto q
}
i=f+24
r:s= *_i32(a,uint32(i))
if s==0{goto s
}
j= *_i32(a,uint32(s))
*_i32(a,uint32(i))=j
if j!=0{goto t
}
t=0
u:k=t
v:if k!=0{p=k
goto n
}
goto k
o:Fn1136(m,q-504,0)
a=m.M
C=m.ExcPending
if C==0{goto p
}
a:return
q:i=r
goto r
s:k=0
goto v
t:t=j+8
goto u
l:Fn13596(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
m:Fn13596(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn1237(m*base.Module,l0 int32)int32{a:=m.M
var g,q,b,c,r,k,s,l,t,u,v,w,x,y,z,n int32
var d,A,B,o,C,D,E,e,j,F,G,p,H,I,J,h int32
var i,K,L,f int32
var N,O int64
_=t
g=0
q=m.G0
b=q-16
m.G0=b
c= *_i32(a,uint32(l0))
r= *_i32(a,uint32(c)+uint32(_consts[11]))
if r!=0{f=g
goto b
}
k= *_i32(a,uint32(c)+uint32(_consts[12]))
s= *_i32(a,uint32(c)+uint32(_consts[13]))
if uint32(s)<=uint32(k){f=g
goto b
}
l= *_i32(a,uint32(c)+uint32(_consts[14]))
t=Fn11225(m,l,base.I64_extend_i32_u(k),0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
N= *_i64(a,uint32(l)+120)
O=int64(*_u32(a,uint32(c)+uint32(_consts[12])))
if N!=O{f=g
goto b
}
v= *_i32(a,uint32(c)+uint32(_consts[14]))
w=Fn11211(m,v,b,8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<8{f=g
goto b
}
y= *_i32(a,uint32(b))
*_i32(a,uint32(b+12))=y
z= *_i32(a,uint32(b+4))
*_i32(a,uint32(b+8))=z
n= *_i32(a,uint32(b)+12)
d=Fn11462(m,(n+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=n
*_i64(a,uint32(d)+8)=0
B= *_i32(a,uint32(c)+uint32(_consts[14]))
o=d+20
C= *_i32(a,uint32(b)+12)
D=Fn11211(m,B,o,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if uint32(D)<uint32(e){goto d
}
J=0
*_u8(a,uint32(o+e))=uint8(J)
h=d
i=e
c:K= *_i32(a,uint32(c)+uint32(_consts[12]))
L= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+uint32(_consts[12]))=K+(i+L)+8
f=h
b:m.G0=b+16
return f
a:return 0
d:j=0
F=int32(*_u8(a,uint32(d)+4))
if F&64!=0{h=j
i=e
goto c
}
G= *_i32(a,uint32(d))
p=G-1
*_i32(a,uint32(d))=p
if p!=0{h=j
i=e
goto c
}
Fn11415(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+12)
h=j
i=I
goto c
}
func Fn1425(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,t,u,v,w,h,i,f,x,j,y,k,z,A,l,d int32
var n,o,p,b,c,B,q,C,D,E,F,e,G,r,s int32
var H int64
g=1
t= *_i32(a,uint32(l0)+48)
u= *_i32(a,uint32(t-16))
v= *_i32(a,uint32(u)+52)
w=int32(*_u8(a,uint32(v)+21))
if w==g{goto d
}
h= *_i32(a,uint32(l0)+80)
i= *_i32(a,uint32(h-16))
if i!=0{goto e
}
s=g
f: *_i32(a,uint32(l1)+8)=s
return
d:H= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l1))=H
*_i32(a,uint32(l1)+8)=4
return
e:f= *_i32(a,uint32(i))
x= *_i32(a,uint32(f)+4)
if x!=2{goto a
}
j= *_i32(a,uint32(h-12))
if j==0{goto a
}
y=int32(*_u8(a,uint32(j)+24))
if y!=2{goto a
}
k=Fn1589(m,f,0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l1))=k
A=int32(*_u8(a,uint32(k)+4))
if A&64!=0{goto g
}
l=262
h: *_i32(a,uint32(l1)+8)=l
return
a:d= *_i32(a,uint32(f)+8)
if d==0{goto i
}
n=Fn37997(m,d)
a=m.M
o=0
if o<n{goto j
}
p=o
k:b=p
l:if 2<=uint32(b){goto m
}
if b==0{goto n
}
E=int32(*_u8(a,uint32(d)))
F= *_i32(a,uint32(E<<2)+uint32(_consts[15]))
e=F
c: *_i32(a,uint32(l1))=e
G=int32(*_u8(a,uint32(e)+4))
if G&64!=0{goto o
}
r=262
p:s=r
goto f
b:return
g:l=6
goto h
i:b=0
goto l
j:p=n
goto k
m:c=Fn11465(m,b,1,24)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
q=c+20
if b!=0{goto q
}
r:C=0
*_u8(a,uint32(b+q))=uint8(C)
e=c
goto c
q:base.MemoryCopy(m,q,d,b)
goto r
n:D= *(*int32)(unsafe.Add(a,_consts[10]))
e=D
goto c
o:r=6
goto p
}
func Fn1633(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,c,y,l,z,d,A,e,b,B,C,f,D,n,E,i int32
var j,o,p,q,g,r,h,s,F,k,G,H,I,t,u,J int32
var K,L,v,w,N,O,P,Q,R int32
x=m.G0
c=x-32
m.G0=c
y= *_i32(a,uint32(l0)+28)
if y!=1{goto e
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[16]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto f
}
k=b
g:if k==0{goto h
}
H= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,H+20,0,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:m.G0=c+32
return
e:l=1
Fn11502(m,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
A=m.ExcPending
if A==0{goto a
}
b:return
c:t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t-16))
if u==0{goto i
}
v= *_i32(a,uint32(e))
w= *_i32(a,uint32(v-16))
if w==0{goto j
}
Q= *_i32(a,uint32(u))
R= *_i32(a,uint32(w))
if Q==R{goto k
}
*_i32(a,uint32(l1)+8)=2
goto a
f:if b==0{goto c
}
C= *_i32(a,uint32(e))
f= *_i32(a,uint32(C)+16)
if f==b{goto c
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto l
}
q=f
m:g= *_i32(a,uint32(q)+8)
r=base.B2i32(g==b)
if g==b{h=r
goto d
}
if g!=0{q=g
goto m
}
h=r
d:s=h
n:if s!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[16]))
k=F
goto g
l:n= *_i32(a,uint32(f)+312)
if n==0{goto o
}
E= *_i32(a,uint32(f)+328)
i=E
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{h=p
goto d
}
if j!=0{i=i+4
j=j-1
goto p
}
h=p
goto d
o:s=0
goto n
h:Fn11503(m,9,1,0,18,e)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
i:J= *_i32(a,uint32(t)+16)
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(c))=K
Fn13876(m,0,9202913,c)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto a
j:N= *_i32(a,uint32(v)+16)
O= *_i32(a,uint32(N)+4)
*_i32(a,uint32(c)+16)=O
Fn13876(m,0,9202913,c+16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto a
k: *_i32(a,uint32(l1)+8)=3
goto a
}
func Fn1744(m*base.Module,l0 int32)int32{a:=m.M
var N,b,O,g,d,P,v,Q,n,o,w,x,y,h,z,i int32
var A,j,e,R,B,S,p,q,C,D,E,k,F,l,G,H int32
var I,f,r,s,t,T,U,V,W,X,c,J,Y,u,Z,K int32
var aa,ab,ac,ad,ae,af,ag,ah,L,ai int32
N= *_i32(a,uint32(l0)+16)
b=Fn1764(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
d= *(*int32)(unsafe.Add(a,_consts[16]))
if g==d{goto c
}
P=int32(*_u8(a,uint32(d)+16))
if P&1!=0{goto h
}
y=g
i:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==d)
if h==d{i=z
goto d
}
if h!=0{y=h
goto i
}
i=z
d:A=i
j:if A!=0{goto c
}
j= *_i32(a,uint32(l0)+16)
e= *(*int32)(unsafe.Add(a,_consts[17]))
if j==e{goto c
}
R=int32(*_u8(a,uint32(e)+16))
if R&1!=0{goto k
}
E=j
l:k= *_i32(a,uint32(E)+8)
F=base.B2i32(k==e)
if k==e{l=F
goto e
}
if k!=0{E=k
goto l
}
l=F
e:G=l
m:if G==0{goto b
}
c:H=l0-16
I= *_i32(a,uint32(H))
if I==0{goto b
}
f= *_i32(a,uint32(I))
if f==0{goto b
}
r=0
s=l0-12
t= *_i32(a,uint32(s))
if t==r{c=r
goto f
}
T=int32(*_u8(a,uint32(t)+24))
if T!=2{c=r
goto f
}
U= *_i32(a,uint32(f)+4)
switch U-9{case 0,4:goto n
default:}
X= *_i32(a,uint32(t)+12)
c=X
f:if c!=0{goto o
}
J=0
p:Y= *_i32(a,uint32(f)+32)
u=Fn1765(m,J,f,Y,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if u==0{goto g
}
K= *_i32(a,uint32(u)+32)
aa= *_i32(a,uint32(f)+32)
if K==aa{goto q
}
r:Fn445(m,b,K)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn443(m,b,u,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(s))
af= *_i32(a,uint32(b)+4)
if ae==af{goto g
}
Fn1737(m,H,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g:if c==0{goto b
}
ah= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ah)+12)=c
b:L=b+16
Fn13604(m,L,l0)
a=m.M
ai=m.ExcPending
if ai==0{return L
}
a:return 0
h:v= *_i32(a,uint32(g)+312)
if v==0{goto s
}
Q= *_i32(a,uint32(g)+328)
n=Q
o=v-1
t:w= *_i32(a,uint32(n))
x=base.B2i32(w==d)
if w==d{i=x
goto d
}
if o!=0{n=n+4
o=o-1
goto t
}
i=x
goto d
s:A=0
goto j
k:B= *_i32(a,uint32(j)+312)
if B==0{goto u
}
S= *_i32(a,uint32(j)+328)
p=S
q=B-1
v:C= *_i32(a,uint32(p))
D=base.B2i32(C==e)
if C==e{l=D
goto e
}
if q!=0{p=p+4
q=q-1
goto v
}
l=D
goto e
u:G=0
goto m
n:V=Fn1795(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=V
goto f
o:J=c+8
goto p
q:ab= *_i32(a,uint32(s))
*_i32(a,uint32(b)+4)=ab
goto r
}
func Fn1813(m*base.Module,l0 int32){a:=m.M
var s,t,u,b,v,w,g,x,y,z,A,B,c,h,i,j int32
var o,C,p,d,D,q,E,F,G,e,H,I,J,k,K,L int32
var r,f,N,O,P,Q,l,n,R,S,T,U,V,W int32
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l0)+64)
w= *_i32(a,uint32(v))
g=Fn15437(m,w,8549002,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{goto c
}
y= *_i32(a,uint32(g)+12)
if y==0{goto c
}
z=Fn449(m,g,b+14)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
h:h= *_i32(a,uint32(l0)+56)
if c==h{goto i
}
if c==0{goto j
}
if h==0{goto k
}
i=c
j=h
l:o=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(j)))
if o!=C{goto m
}
p=1
if o!=0{i=i+p
j=j+p
goto l
}
d=1
b:if d!=0{goto d
}
D= *_i32(a,uint32(l0)+60)
q=D+1
if q!=0{goto n
}
o:E= *_i32(a,uint32(l0)+56)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn13313(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
Fn13253(m,l0,e,e,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+64)
J= *_i32(a,uint32(I))
k=Fn15437(m,J,8549002,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k!=0{goto p
}
q:r=0
*_u8(a,uint32(b)+15)=uint8(r)
l=e
n=r
e: *_i32(a,uint32(l0)+56)=l
R=int32(*_u8(a,uint32(b)+15))
if R!=1{goto d
}
S= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[S].(func(*base.Module,int32))(m,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:U=int32(*_u8(a,uint32(b)+14))
if U==1{goto r
}
f:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
c:B=0
*_u8(a,uint32(b)+14)=uint8(B)
c=0
goto h
a:return
i:d=1
goto b
j:d=0
goto b
k:d=0
goto b
m:d=0
goto b
n: *_i32(a,uint32(l0)+60)=q
goto o
s:f=Fn449(m,k,b+15)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==0{goto t
}
Fn1807(m,l0,f,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn11471(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
l=P
n=f
goto e
p:L= *_i32(a,uint32(k)+12)
if L!=0{goto s
}
goto q
t:l=e
n=0
goto e
r:V= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[V].(func(*base.Module,int32))(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
goto f
}
func Fn1954(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,T,l,U,e,V,x,W,X,Y,Z,aa,ab,y,z,A int32
var ac,ad,B,n,g,C,h,o,ae,af,D,ag,E,ah,ai,f int32
var p,aj,ak,F,al,q,G,H,am,r,i,s,I,b,c,j int32
var J,K,an,ao,ap,L,aq,ar,N,t,u,O,P,as,Q,at int32
var d,au,av,R,aw,ax,v,ay,S,az,w,aA,aB int32
var aC,aD,aE,aF int64
k=Fn1942(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=Fn1943(m,l0,l1,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l2))=l
if l==0{goto c
}
d:return base.B2i32(l!=0)
a:return 0
c:e= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+16)
if e==V{goto e
}
Q=e
f:at= *_i32(a,uint32(l0))
d=at+Q<<5
*_i32(a,uint32(d)+12)=k
au= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(l0)+16)
R=au+(av-1)&k<<2
aw= *_i32(a,uint32(R))
*_i32(a,uint32(d)+28)=aw
ax= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(R))=ax
v= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(d)+8)=S
*_i32(a,uint32(d)+4)=ay
*_i32(a,uint32(d))=v
if S&65280!=0{goto g
}
h:w=1
*_i32(a,uint32(d)+24)=w
*_i32(a,uint32(l2))=d
aA= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aA+w
aB= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aB+w
goto d
e:x= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(int32(uint32(x)>>5)+x){goto i
}
j:y=0
z= *_i32(a,uint32(l0)+16)
A=z<<2
if A!=0{goto k
}
l:ad= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=ad
B= *_i32(a,uint32(l0)+12)
if B==0{goto m
}
n=z-1
g= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+8)
if C==B{goto n
}
ai=int32(*_u8(a,uint32(g)+8))
if ai==0{goto o
}
f=g
p=y
p:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(f+12))
F=aj+ak&n<<2
al= *_i32(a,uint32(F))
*_i32(a,uint32(f+28))=al
*_i32(a,uint32(F))=p
q=p+1
G= *_i32(a,uint32(l0)+8)
if uint32(G)<=uint32(q){goto b
}
H=f+32
am=int32(*_u8(a,uint32(f+40)))
if am!=0{f=H
p=q
goto p
}
r=H
i=q
s=G
q:I=i+1
if uint32(I)<uint32(s){goto r
}
P=i
s: *_i32(a,uint32(l0)+8)=P
b:as= *_i32(a,uint32(l0)+8)
Q=as
goto f
i:W= *_i32(a,uint32(l0))
X=Fn11463(m,W,e<<6)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0))=X
Z= *_i32(a,uint32(l0)+4)
aa=Fn11463(m,Z,e<<3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+16)=e<<1
*_i32(a,uint32(l0)+4)=aa
goto j
k:ac= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,ac,int32(255),A)
goto l
m: *_i32(a,uint32(l0)+8)=0
goto b
n:h=g+28
o=0
t:ae= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(h-16))
D=ae+af&n<<2
ag= *_i32(a,uint32(D))
*_i32(a,uint32(h))=ag
*_i32(a,uint32(D))=o
E=o+1
ah= *_i32(a,uint32(l0)+8)
if uint32(E)<uint32(ah){h=h+32
o=E
goto t
}
goto b
o:r=g
i=y
s=C
goto q
r:b=r
c=r+32
j=i
J=s
K=I
u:an=int32(*_u8(a,uint32(c+8)))
if an!=0{goto v
}
N=b
t=j
u=J
w:O=K+1
if uint32(O)<uint32(u){b=N
c=c+32
j=t
J=u
K=O
goto u
}
P=t
goto s
v:aC= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=aC
aD= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=aD
aE= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=aE
aF= *_i64(a,uint32(c))
*_i64(a,uint32(b))=aF
ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(b)+12)
L=ao+ap&n<<2
aq= *_i32(a,uint32(L))
*_i32(a,uint32(b)+28)=aq
*_i32(a,uint32(L))=j
ar= *_i32(a,uint32(l0)+8)
N=b+32
t=j+1
u=ar
goto w
g:az= *_i32(a,uint32(v))
*_i32(a,uint32(v))=az+1
goto h
}
func Fn2129(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,u,v,w,b,x,y,g,h,c,d,z,i int32
var A,B,j,C,D,k,l,e,E,F,G,H,n,I,o,J int32
var f,p,K int32
q= *_i32(a,uint32(l0)+28)
if q!=0{goto b
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s-8))
Fn1973(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(v-8))
b= *_i32(a,uint32(w))
x= *_i32(a,uint32(b)+12)
if x==0{goto c
}
g= *_i32(a,uint32(b)+8)
if g!=0{goto d
}
e: *_i64(a,uint32(b)+8)=0
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=l
e=l
f:if uint32(e)<=8{goto g
}
F= *_i32(a,uint32(b))
G=Fn11463(m,F,256)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b))=G
n=32
I= *_i32(a,uint32(b)+4)
o=Fn11463(m,I,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+16)=8
*_i32(a,uint32(b)+4)=o
f=n
p=o
h:if f!=0{goto i
}
j:K= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+20)=K
return
b:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{return
}
a:return
c:y= *_i32(a,uint32(b)+16)
e=y
goto f
d:h= *_i32(a,uint32(b))
c=h
k:d=c+8
z=int32(*_u8(a,uint32(d)))
if z!=0{goto l
}
m:k=c+32
if uint32(k)<uint32(h+g<<5){c=k
goto k
}
goto e
l:i=c+24
A=int32(*_u8(a,uint32(i)))
if A!=0{goto n
}
o:Fn13803(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d))=0
p: *_i32(a,uint32(c+28))= -1
goto m
n:Fn13803(m,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=0
*_i32(a,uint32(i))=j
C=int32(*_u8(a,uint32(d)))
if C==j{goto p
}
goto o
g:E= *_i32(a,uint32(b)+4)
f=e<<2
p=E
goto h
i:base.MemoryFill(m,p,int32(255),f)
goto j
}
func Fn2443(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,t,f,u,c,v,g,w,x,d,y,h,z,A int32
var i,j,k,l,n,o,B,C,D,p,E,F,G,H,I int32
var J,K,q,r int64
_=G
e=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto d
}
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
g=1
w=Fn11526(m,c,b+8,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{i=c
j=g
goto f
}
g:d=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==4{goto h
}
h=2
z=Fn11526(m,d,b,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
i=d
j=h
f:k=i
l=j
n=9
i:o=0
Fn11503(m,n,l,o,o,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
c:q= *_i64(a,uint32(b)+8)
if uint64(q-2147483647)<=18446744071562067969{goto j
}
r= *_i64(a,uint32(b))
if uint64(r-2147483647)<=18446744071562067969{goto k
}
p=Fn2712(m,base.I32_wrap_i64(q),base.I32_wrap_i64(r))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p==0{goto l
}
F= *(*int32)(unsafe.Add(a,_consts[19]))
G=Fn11547(m,l1,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
*_i32(a,uint32(I-8))=p
goto b
d:f=2
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{k=e
l=e
n=1
goto i
}
a:return
e:J= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=J
goto g
h:K= *_i64(a,uint32(d))
*_i64(a,uint32(b))=K
goto c
j:Fn11511(m,1,9435437,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
k:Fn11511(m,2,9435437,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
l: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2462(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,t,f,u,c,v,g,w,x,d,y,h,z,A int32
var i,j,k,l,n,o,B,C,D,p,E,F,G,H,I int32
var J,K,q,r int64
_=G
e=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto d
}
c=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
g=1
w=Fn11526(m,c,b+8,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{i=c
j=g
goto f
}
g:d=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y==4{goto h
}
h=2
z=Fn11526(m,d,b,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
i=d
j=h
f:k=i
l=j
n=9
i:o=0
Fn11503(m,n,l,o,o,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
c:q= *_i64(a,uint32(b)+8)
if uint64(q-2147483647)<=18446744071562067969{goto j
}
r= *_i64(a,uint32(b))
if uint64(r-2147483647)<=18446744071562067969{goto k
}
p=Fn2711(m,base.I32_wrap_i64(q),base.I32_wrap_i64(r))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p==0{goto l
}
F= *(*int32)(unsafe.Add(a,_consts[19]))
G=Fn11547(m,l1,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
*_i32(a,uint32(I-8))=p
goto b
d:f=2
Fn11502(m,f,f)
a=m.M
u=m.ExcPending
if u==0{k=e
l=e
n=1
goto i
}
a:return
e:J= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=J
goto g
h:K= *_i64(a,uint32(d))
*_i64(a,uint32(b))=K
goto c
j:Fn11511(m,1,9435437,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
k:Fn11511(m,2,9435437,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
l: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2540(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,G,b,u,H,v,I,w,d,c,J,j,e,K,x,L int32
var k,l,y,z,A,f,B,g,C,N,n,D,h,O,P,Q int32
var R,E,S,T,U,V,W,X,Y,o,F,Z,p,q,r,s int32
var t,aa int32
var ab,ac,ad,ae int64
i=0
G=m.G0
b=G-16
m.G0=b
u=1
H= *_i32(a,uint32(l0)+28)
if H!=u{goto e
}
d=l0+48
c= *(*int32)(unsafe.Add(a,_consts[19]))
J=int32(*_u8(a,uint32(l0)+56))
if J==8{goto f
}
o=c
g:F=1
if o==0{goto h
}
Z= *_i32(a,uint32(o)+4)
p=F
q=3
r=d
s=Z+20
t=0
c:Fn11503(m,q,p,s,t,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i:m.G0=b+16
return
e:v=1
Fn11502(m,v,v)
a=m.M
I=m.ExcPending
if I==0{w=0
p=w
q=u
r=i
s=i
t=w
goto c
}
a:return
f:j= *_i32(a,uint32(d))
if c==0{n=j
goto d
}
e= *_i32(a,uint32(j)+16)
if e==c{n=j
goto d
}
K=int32(*_u8(a,uint32(c)+16))
if K&1!=0{goto j
}
A=e
k:f= *_i32(a,uint32(A)+8)
B=base.B2i32(f==c)
if f==c{g=B
goto b
}
if f!=0{A=f
goto k
}
g=B
b:C=g
l:if C==0{goto m
}
N= *_i32(a,uint32(d))
n=N
d:D=8
h= *_i32(a,uint32(n-D))
O= *_i32(a,uint32(h)+uint32(_consts[20]))
*_i32(a,uint32(b+12))=O
P= *_i32(a,uint32(h)+uint32(_consts[21]))
*_i32(a,uint32(b+D))=P
Q= *_i32(a,uint32(h)+uint32(_consts[22]))
*_i32(a,uint32(b+4))=Q
R= *_i32(a,uint32(h)+uint32(_consts[23]))
*_i32(a,uint32(b))=R
E=Fn13254(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
Fn13263(m,E)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
ab=int64(*_i32(a,uint32(b)+12))
Fn11558(m,l1,0,ab)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
ac=int64(*_i32(a,uint32(b)+8))
Fn11558(m,l1,1,ac)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
ad=int64(*_i32(a,uint32(b)+4))
Fn11558(m,l1,2,ad)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
ae=int64(*_i32(a,uint32(b)))
Fn11558(m,l1,3,ae)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto i
m:Y= *(*int32)(unsafe.Add(a,_consts[19]))
o=Y
goto g
j:x= *_i32(a,uint32(e)+312)
if x==0{goto n
}
L= *_i32(a,uint32(e)+328)
k=L
l=x-1
o:y= *_i32(a,uint32(k))
z=base.B2i32(y==c)
if y==c{g=z
goto b
}
if l!=0{k=k+4
l=l-1
goto o
}
g=z
goto b
n:C=0
goto l
h:p=F
q=9
r=d
s=i
t=18
goto c
}
func Fn2666(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,d,e,j,k,b,v,l,f,c,w,x,n,y int32
var o,z,p,A,B,q,C,D,E,F,G,H,g,I,h,i int32
var r,J,K int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
if 0<l1{goto e
}
f:K=m.G0
m.G0=K+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(d)+4)
if e<l1{goto g
}
i=l1
r=e
h: *_i32(a,uint32(d)+4)=r-i
J= *_i32(a,uint32(d))
*_i32(a,uint32(d))=J+i
goto f
g:j=l1
k=e
i:b= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(b)+32)
l=0
base.MemoryFill(m,v,l,int32(4096))
f=j-k
c=l
j:if 4095<c{g=c
goto b
}
w= *_i32(a,uint32(b)+32)
x= *_i32(a,uint32(b)+28)
n=Fn2655(m,w+c,4096-c,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=1
if uint32(o)<uint32(n+o){c=n+c
goto j
}
if 0<c{g=c
goto b
}
z= *_i32(a,uint32(b)+36)
if z!=0{goto k
}
c:q= *_i32(a,uint32(l0))
*_i32(a,uint32(q)+20)=120
C= *_i32(a,uint32(q)+4)
m.T0[C].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+32)
F=255
*_u8(a,uint32(E))=uint8(F)
G= *_i32(a,uint32(b)+32)
H=217
*_u8(a,uint32(G)+1)=uint8(H)
g=2
b: *_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b)+36)=0
I= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b))=I
h= *_i32(a,uint32(d)+4)
if h<f{j=f
k=h
goto i
}
i=f
r=h
goto h
a:return
k:p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+20)=42
A= *_i32(a,uint32(p))
m.T0[A].(func(*base.Module,int32))(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn2729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var e,q,c,a,f,r,g,h,z,s,i,j,t,k,l,A int32
var u,n,d,o,v,w,x,p,y int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[24])))
if 2<=e{goto b
}
if l3<l2{goto c
}
w=l2
d:if l2<l3{goto e
}
x=l2
f:p=w
g:Fn2721(m,l0,l1,p,l4)
b=m.M
y=p+1
if x+1!=y{p=y
goto g
}
a:return
b:q=int32(uint32(e)>>1)
c=l1+e+(q^ -1)
a=l1-q
if l2!=l3{goto h
}
if a==c{Fn2721(m,l0,a,l3,l4)
b=m.M
return
}
h:if l2<l3{goto i
}
f=l3
j:r=0
if r<f{goto k
}
g=r
l:if l3<l2{goto m
}
h=l3
n:z= *(*int32)(unsafe.Add(b,uint32(l0)+8))
s=z-1
if h<s{goto o
}
i=s
p:if i<g{goto a
}
if a<c{goto q
}
j=c
r:t=0
if t<j{goto s
}
k=t
t:if c<a{goto u
}
l=c
v:A= *(*int32)(unsafe.Add(b,uint32(l0)+4))
u=A-1
if l<u{goto w
}
n=u
x:if n<k{goto a
}
d=g
y:o=k
z:Fn2721(m,l0,o,d,l4)
b=m.M
v=o+1
if n+1!=v{o=v
goto z
}
if d<i{d=d+1
goto y
}
goto a
i:f=l2
goto j
k:g=f
goto l
m:h=l2
goto n
o:i=h
goto p
q:j=a
goto r
s:k=j
goto t
u:l=a
goto v
w:n=l
goto x
c:w=l3
goto d
e:x=l3
goto f
}
func Fn2730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var e,q,c,a,f,r,g,h,z,s,i,j,t,k,l,A int32
var u,n,d,o,v,w,x,p,y int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[24])))
if 2<=e{goto b
}
if l3<l2{goto c
}
w=l2
d:if l2<l3{goto e
}
x=l2
f:p=w
g:Fn2721(m,l0,p,l1,l4)
b=m.M
y=p+1
if x+1!=y{p=y
goto g
}
a:return
b:q=int32(uint32(e)>>1)
c=l1+e+(q^ -1)
a=l1-q
if l2!=l3{goto h
}
if a==c{Fn2721(m,l0,l3,a,l4)
b=m.M
return
}
h:if l2<l3{goto i
}
f=l3
j:r=0
if r<f{goto k
}
g=r
l:if l3<l2{goto m
}
h=l3
n:z= *(*int32)(unsafe.Add(b,uint32(l0)+4))
s=z-1
if h<s{goto o
}
i=s
p:if i<g{goto a
}
if a<c{goto q
}
j=c
r:t=0
if t<j{goto s
}
k=t
t:if c<a{goto u
}
l=c
v:A= *(*int32)(unsafe.Add(b,uint32(l0)+8))
u=A-1
if l<u{goto w
}
n=u
x:if n<k{goto a
}
d=g
y:o=k
z:Fn2721(m,l0,d,o,l4)
b=m.M
v=o+1
if n+1!=v{o=v
goto z
}
if d<i{d=d+1
goto y
}
goto a
i:f=l2
goto j
k:g=f
goto l
m:h=l2
goto n
o:i=h
goto p
q:j=a
goto r
s:k=j
goto t
u:l=a
goto v
w:n=l
goto x
c:w=l3
goto d
e:x=l3
goto f
}
func Fn2831(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,V,W,X,Y,e,Z,aa,f,ab,n,ac,q,i,o int32
var ad,r,ae,af,s,j,t,ag,g,h,u,ah,p,v,w,ai int32
var x,aj,y,z,A,k,B,l,C,D,E,F,G,H,c,d int32
var I,J,K,L,N,O,P,Q,ak,al,am,an,ao,ap,aq,ar int32
var as int32
var at,R,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,S,T,aF int64
U=m.G0
b=U-48
m.G0=b
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+32
W=Fn11538(m,V,8805266,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto c
}
at= *_i64(a,uint32(b)+32)
if uint64(at-67108864)<=18446744073642442752{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[25]))
Z= *_i32(a,uint32(e)+24)
aa= *_i32(a,uint32(e)+16)
f=Fn11462(m,(Z-int32(uint32(aa^-1)>>30)&1)<<4- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
R=0
*_i64(a,uint32(f)+8)=R
*_i64(a,uint32(f))=R
n=f+16
Fn13598(m,n,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
q=0
*_i32(a,uint32(n)+24)=q
i= *_i32(a,uint32(e)+24)
if i==q{goto b
}
o=f+48
ad=int32(*_u8(a,uint32(e)+19))
if ad&2==0{goto d
}
r= *_i32(a,uint32(e)+216)
if r==0{goto d
}
ae= *(*int32)(unsafe.Add(a,_consts[26]))
af= *_i32(a,uint32(ae+r))
s=af
f:j= *_i32(a,uint32(s))
t=j+i<<4
ag=int32(*_u8(a,uint32(e)))
if ag!=1{goto g
}
A=i&3
if A!=0{goto h
}
G=o
H=j
i:if uint32((i-1)&268435455)<3{goto b
}
c=G
d=H
j:aw= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aw
ax= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ax
I=24
ay= *_i64(a,uint32(d+I))
*_i64(a,uint32(c+I))=ay
J=16
az= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=az
K=40
aA= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aA
L=32
aB= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=aB
N=48
aC= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aC
O=56
aD= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aD
P= -64
Q=d-P
if Q!=t{c=c-P
d=Q
goto j
}
b:Fn14160(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1))=n
*_i32(a,uint32(l1)+8)=776
al=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if al==0{goto k
}
l:aF= *_i64(a,uint32(b)+32)
Fn14204(m,f,27978404,aF)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c:m.G0=b+48
return
a:return
e: *_i64(a,uint32(b))=67108863
Fn11511(m,1,9012454,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
d:s=e+32
goto f
g:g=o
h=j
m:u=4
ah= *_i32(a,uint32(h+u))
p= *_i32(a,uint32(h))
v=8
w= *_i32(a,uint32(h+v))
*_i32(a,uint32(g+v))=w
*_i32(a,uint32(g+u))=ah
*_i32(a,uint32(g))=p
if w&65280!=0{goto n
}
o:x=12
aj= *_i32(a,uint32(h+x))
*_i32(a,uint32(g+x))=aj
y=16
z=h+y
if z!=t{g=g+y
h=z
goto m
}
goto b
n:ai= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ai+1
goto o
h:k=o
B=A
l=j
p:au= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=au
av= *_i64(a,uint32(l))
*_i64(a,uint32(k))=av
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
goto i
k:Fn14203(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(b)+40)=0
an=Fn5951(m,b+40,8,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!= -1{goto q
}
S=Fn5991(m,27992962)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i64(a,uint32(b)+40)=S
T=S
r:Fn14198(m,27978404,T)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=1
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(ar)
goto l
q:aE= *_i64(a,uint32(b)+40)
T=aE
goto r
}
func Fn3380(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,b,q,r,s,t,f,u,v,w,g,x,y,h,z int32
var i,j,A,c,k,B,l,n,C,D,d,o int32
var E int64
e=0
p=m.G0
b=p-48
m.G0=b
*_i32(a,uint32(b)+36)=e
Fn3096(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+20)=t
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+40
if s==8{goto d
}
f=0
e:u=Fn11539(m,r,f,8805101,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
E= *_i64(a,uint32(b)+40)
if uint64(E-2147483648)<=18446744069414584319{goto f
}
y= *_i32(a,uint32(b)+36)
h= *_i32(a,uint32(y))
Fn3096(m,h-16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i= *_i32(a,uint32(h-8))
if i==0{goto g
}
c= *_i32(a,uint32(b)+40)
k= *_i32(a,uint32(i)+244)
B=base.B2i32(c<k)
l=c&3
n=B&base.B2i32(l==0)
if c<k{d=n
goto c
}
if l!=0{d=n
goto c
}
C=base.I32_rem_s(c,int32(100))
if C!=0{d=1
goto c
}
D=base.I32_rem_s(c,int32(400))
d=base.B2i32(D==0)
c:if d!=0{goto h
}
o=2
i: *_i32(a,uint32(l1)+8)=o
b:m.G0=b+48
return
a:return
d:f=l0+16
goto e
f:w=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if w==8{goto j
}
g=2
k:Fn11511(m,g,9101494,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
j:g=1
goto k
g:j=0
Fn13876(m,j,8684739,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:o=3
goto i
}
func Fn3425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,n,h,o,p,q,r,s,f,t,i,u,g,v int32
var w,x,y,j,d,e,z,k,A,B,C int32
_,_,_,_=o,q,v,B
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(l1))=1
c=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= *_i32(a,uint32(l0-32))
if h==0{goto c
}
*_i32(a,uint32(b)+8)=3
q=Fn13293(m,c,9019611,5,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(l0-16)))
if s==0{goto d
}
f=l0-24
t=int32(*_u8(a,uint32(l0-15)))
if t==0{g=f
goto b
}
i= *_i32(a,uint32(f))
u= *_i32(a,uint32(i))
*_i32(a,uint32(i))=u+1
g=f
b:v=Fn13293(m,c,8451051,4,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(h))
y= *_i32(a,uint32(x-4))
j= *_i32(a,uint32(y)+4)
d=Fn37997(m,j)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if d!=0{goto e
}
f:A=0
*_u8(a,uint32(d+k))=uint8(A)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=e
B=Fn13293(m,c,8922776,4,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g:m.G0=b+16
return c
a:return 0
c: *_i32(a,uint32(b)+8)=2
o=Fn13293(m,c,9019611,5,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
d: *_i32(a,uint32(b)+8)=1
g=b
goto b
e:base.MemoryCopy(m,k,j,d)
goto f
}
func Fn3449(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,v,b,e,f,w,g,x,h,y,d,z,i,A,B,j int32
var k,l,n,C,o,D,p,q,E,F,r,s,G,H,t,I int32
var J int32
var K,u int64
c=0
v=m.G0
b=v-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
Fn3096(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=1
x= *_i32(a,uint32(l1)+28)
if x!=g{goto d
}
d=l1+48
z=int32(*_u8(a,uint32(l1)+56))
if z==4{goto e
}
i=1
A=Fn11526(m,d,b+8,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
j=d
k=i
l=9
f:n=0
Fn11503(m,l,k,n,n,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
a:return
c:o= *_i32(a,uint32(l1)+16)
Fn3096(m,o-40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p= *_i32(a,uint32(o-32))
if p==0{goto g
}
u= *_i64(a,uint32(b)+8)
if uint64(u-2147483648)<=18446744069414584319{goto h
}
r=1
s=p+e>>(uint(r)%32)
if e&r!=0{goto i
}
t=f
j:I=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,base.I32_wrap_i64(u))
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(I)
goto b
d:h=1
Fn11502(m,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=c
k=c
l=g
goto f
e:K= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=K
goto c
g:q=0
Fn13876(m,q,8641601,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:G= *_i32(a,uint32(s))
H= *_i32(a,uint32(G+f))
t=H
goto j
}
func Fn3858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o,p,q,d,g,c,r,s,e,h,t,u,v,w int32
var x,y,z,i,A,B,f,C,D,E,j,k,F,G,l int32
var H,I int64
b=Fn3864(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
q= *_i32(a,uint32(b)+56)
switch q-1{case 0:goto d
default:case 11:goto e
}
f:k=12
*_i32(a,uint32(l0)+164)=k
F= *_i32(a,uint32(l0)+20)
G=1
*_u8(a,uint32(F)+51)=uint8(G)
l=k
g:return l
a:return 0
c:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+52)
return p
e:y= *_i32(a,uint32(b)+12)
if y!=42{goto f
}
Fn3865(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
I= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+16)=I
*_i32(a,uint32(l1))=1
i=2
A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(A)+4)
f=Fn3779(m,B,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=f
if f==0{l=i
goto g
}
D=42
*_u8(a,uint32(f))=uint8(D)
E= *_i32(a,uint32(l1)+8)
j=0
*_u8(a,uint32(E)+1)=uint8(j)
*_i32(a,uint32(l1)+12)=1
return j
d:d= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(d)+4)
c= *_i32(a,uint32(g)+24)
r= *_i32(a,uint32(d)+8)
if r==0{e=c&511+1|c&-512
goto b
}
if uint32(c)<512{e=1
goto b
}
s= *_i32(a,uint32(d)+12)
if s!=1{goto h
}
e=c&-512|1
b: *_i32(a,uint32(g)+24)=e
h: *_i32(a,uint32(l1))=2
H= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+16)=H
h=l1+8
*_i64(a,uint32(h))=0
t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(t)+4)
v=Fn3909(m,b,h,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn3865(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return v
}
func Fn4014(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,j,w,k,x,l,n,o,p,e,d,f,b,g,q,h int32
var y,i,r,s,t,u,v int32
c=0
j= *_i32(a,uint32(l0)+40)
if j==c{goto b
}
*_i32(a,uint32(l0)+40)=0
k=1
x= *_i32(a,uint32(l1))
l=x
n=c
o=j-k
p=k
c:e=p
d=l
f=n
b=o
a:if e==0{goto d
}
h=d+1
*_i32(a,uint32(l1))=h
y=int32(*_u8(a,uint32(d)))
i=y|b<<8
r= *_i32(a,uint32(l0)+28)
if r!=0{goto e
}
if b&16777208!=216{v=i
goto f
}
u=220
if b&u==u{goto g
}
*_i32(a,uint32(l0)+28)=i
if uint32(h)<uint32(l2){goto h
}
i:v=3145727
f:return v
b:w= *_i32(a,uint32(l1))
l=c
n=w
o=c
p=0
goto c
j:e=1
d=g
b=q
goto a
h:e=0
f=h
goto a
d:g=f+1
*_i32(a,uint32(l1))=g
q=int32(*_u8(a,uint32(f)))
if uint32(g)<uint32(l2){goto j
}
*_i32(a,uint32(l0)+40)=q+1
goto i
e:s=i-56320
if!(uint32(s)<=1023){*_i32(a,uint32(l1))=d
*_i32(a,uint32(l0)+28)=0
*_i32(a,uint32(l0)+40)=b+1
return 2097151
}
*_i32(a,uint32(l0)+28)=0
t=r<<10+s-56557568
*_i32(a,uint32(l0)+24)=t
return t
g:return 2097151
}
func Fn4139(m*base.Module,l0 int32)int32{a:=m.M
var n,g,o,p,q,r,s,t,u,v,w,x,y,z,A,d int32
var h,B,i,C,j,k,D,E,F,b,c,G,e,H,I,f int32
var J,K int32
var l,L int64
n= *_i32(a,uint32(l0)+144)
if 2<=uint32(n){goto c
}
d:d= *_i32(a,uint32(l0)+108)
if d==0{goto e
}
E= *_i32(a,uint32(d)+20)
if E==0{goto b
}
Fn4146(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:b= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+20)=1
c= *_i32(a,uint32(b))
L= *_i64(a,uint32(l0)+92)
*_i64(a,uint32(c)+16)=L
G= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(c)+24)=G
e= *_i32(a,uint32(b)+4)
*_i32(a,uint32(e)+4)=l0
H= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=e
*_i32(a,uint32(b)+8)=H
I= *_i32(a,uint32(e))
f=Fn4159(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+24)=f
if f!=0{goto f
}
g:return f
c:g=0
*_i32(a,uint32(l0)+132)=g
*_i32(a,uint32(l0)+144)=g
*_i64(a,uint32(l0)+124)=0
o= *_i32(a,uint32(l0)+16)
if l0==o{goto h
}
i:l=0
*_i64(a,uint32(l0)+32)=l
*_i64(a,uint32(l0)+60)=l
goto d
h:p= *_i32(a,uint32(l0)+84)
Fn3777(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+88)
Fn3777(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+92)
Fn3769(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+104)
Fn3769(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+96)
Fn3769(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+100)
Fn3769(m,z)
a=m.M
A=m.ExcPending
if A==0{goto i
}
a:return 0
j:Fn4147(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return i
e:h=Fn4144(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+108)=h
i=Fn4145(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j= *_i32(a,uint32(l0)+108)
if i!=0{goto j
}
k= *_i32(a,uint32(j))
D= *_i32(a,uint32(k)+120)
*_i32(a,uint32(k)+120)=D|16
goto b
f: *_i32(a,uint32(b)+20)=4
goto g
}
func Fn4169(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,n,d,e,o,b,x,p,y,q,f,r,s,g int32
var h,t,c,z,u,A,v,i,w int32
j=60
k=int32(*_u8(a,uint32(l1)))
if k!=j{goto b
}
s= *_i32(a,uint32(l0)+72)
g= *_i32(a,uint32(l0)+68)
if uint32(s)<uint32(g+1){goto c
}
v=j
i=g
d: *_u8(a,uint32(i))=uint8(v)
w=1
*_i32(a,uint32(l0)+68)=i+w
return l1+w
e: *_i32(a,uint32(l0)+124)=2
return l2
f: *_i32(a,uint32(l0)+124)=2
return l2
g: *_i32(a,uint32(l0))=3093
return l1
b:l=33
if k!=l{goto g
}
n= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(l0)+68)
if uint32(n)<uint32(d+1){goto h
}
q=l
f=d
i: *_u8(a,uint32(f))=uint8(q)
*_i32(a,uint32(l0))=3099
r=1
*_i32(a,uint32(l0)+68)=f+r
return l1+r
h:e= *_i32(a,uint32(l0)+64)
o=n-e+4097
b=Fn4328(m,e,o)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+64)=b
if b==0{goto f
}
*_i32(a,uint32(l0)+72)=b+o
p=b+(d-e)
*_i32(a,uint32(l0)+68)=p
y=int32(*_u8(a,uint32(l1)))
q=y
f=p
goto i
a:return 0
c:h= *_i32(a,uint32(l0)+64)
t=s-h+4097
c=Fn4328(m,h,t)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+64)=c
if c==0{goto e
}
*_i32(a,uint32(l0)+72)=c+t
u=c+(g-h)
*_i32(a,uint32(l0)+68)=u
A=int32(*_u8(a,uint32(l1)))
v=A
i=u
goto d
}
func Fn4234(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,f,e,p,g,q,r,h,s,i,j,t,u,k int32
var v,w,b,x,y,z,A,B,C,D,E,F,G,d,H int32
var c int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
f=int32(*_u8(a,uint32(l1)))
if f!=0{goto e
}
A=int32(*_u8(a,uint32(l0)+128))
if A!=1{goto c
}
B= *_i32(a,uint32(l0)+44)
C= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(C)+4)
Fn3912(m,B,D,16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=l2
b:H=m.G0
m.G0=H+32
return d
d:base.Wasm_trap_unreachable()
for{}
c:F= *_i32(a,uint32(l0)+44)
Fn3912(m,F,l1,47)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0))=3123
d=l1
goto b
e:if f!=62{goto c
}
e= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(e)+44)
g=p|2
*_i32(a,uint32(e)+44)=g
*_i32(a,uint32(l0))=3087
q=int32(*_u8(a,uint32(l0)+120))
if q&16!=0{goto f
}
Fn4163(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(l0)+32)
s= *_i32(a,uint32(h)+44)
i=h
j=s
g:if j&1!=0{goto h
}
k=i
i:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(l0)+8)
b=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l0,k,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto j
}
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=z
d=l1+1
goto b
f:i=e
j=g
goto g
a:return 0
h:Fn4164(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+32)
k=u
goto i
j:y= *_i32(a,uint32(l0)+124)
if y==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto b
}
d=l2
goto b
}
func Fn4289(m*base.Module,l0 int32)int32{a:=m.M
var f,K,b,g,k,l,h,t,u,n,L,o,v,N,w,x int32
var y,p,i,z,A,q,O,r,B,P,C,D,E,s,c,Q int32
var F,j,G,H,R,I,S,J,T,e int32
var d int64
f=0
K=m.G0
b=K-48
m.G0=b
g= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(g)+8)
if k==f{e=f
goto a
}
l= *_i32(a,uint32(g))
h=k-1
t= *_i32(a,uint32(l+h<<2))
if t==27983344{e=f
goto a
}
u= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(u)+8)
if n==0{goto c
}
L= *_i32(a,uint32(u))
o=L+n<<2-4
v=1-n
e:N= *_i32(a,uint32(o))
if t!=N{goto f
}
y=1
g:if y!=0{e=f
goto a
}
if h==0{c=h
goto b
}
p=k<<2+l-8
i=h
h:z= *_i32(a,uint32(p))
if z==27983344{c=i
goto b
}
A= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(A)+8)
if q==0{goto d
}
O= *_i32(a,uint32(A))
r=O+q<<2-4
B=1-q
i:P= *_i32(a,uint32(r))
if z!=P{goto j
}
E=1
k:if E!=0{c=i
goto b
}
s=i-1
if s!=0{p=p-4
i=s
goto h
}
c=s
b:d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
Q= *_i32(a,uint32(g)+8)
if uint32(c)<uint32(Q){goto l
}
m:e=0
a:m.G0=b+48
return e
c:y=0
goto g
f:w=1
x=v+w
if x!=w{o=o-4
v=x
goto e
}
goto c
d:E=0
goto k
j:C=1
D=B+C
if D!=C{r=r-4
B=D
goto i
}
goto d
l:F=2
j=l+c<<(uint(F)%32)
G=c
n:H= *_i32(a,uint32(j))
*_i32(a,uint32(b)+32)=H
R= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b)+40)=R
I=Fn4268(m,l0,b,2)
a=m.M
S=m.ExcPending
if S!=0{goto o
}
if I==0{e=F
goto a
}
*_i32(a,uint32(j))=I
J=G+1
T= *_i32(a,uint32(g)+8)
if uint32(J)<uint32(T){j=j+4
G=J
goto n
}
goto m
o:return 0
}
func Fn4295(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,h,w,x,y,z,A,B,C,D,l,E,F,G,H int32
var I,J,n,K,L,d,i,o,p,e,j,k,q,r,N,f int32
var g,s,O,t,P,Q,u,R,S,T,U,c int32
v=m.G0
b=v-16
m.G0=b
h= *_i32(a,uint32(l1)+40)
switch h-1{case 0:goto g
case 1:goto h
case 2:goto d
case 3:goto i
case 4:goto j
default:}
if h==101{goto k
}
if h!=138{goto d
}
w=Fn4311(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
b:m.G0=b+16
return c
e:S= *_i32(a,uint32(l0)+60)
if S==0{goto l
}
m:T= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(T)+8)=0
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(U)+144)=3
c=1
goto b
c:c=1
goto b
d:Fn4265(m,l0,l1,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
h:I= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(I)+88)
n=Fn4152(m,l1,b+8,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+60)=n
if n!=0{goto e
}
L= *_i32(a,uint32(b)+12)
d=b+8
i=0
o= *_i32(a,uint32(d)+4)
if o==i{goto n
}
p= *_i32(a,uint32(d))
e=i
j=i
k=o
o:q=int32(*_u8(a,uint32(j+p)))
r=q-9
if 23<uint32(r){f=e
g=k
goto f
}
if int32(1)<<(uint(r)%32)&8388635==0{f=e
g=k
goto f
}
*_u8(a,uint32(e+p))=uint8(q)
N= *_i32(a,uint32(d)+4)
f=e+1
g=N
f:s=j+1
if uint32(s)<uint32(g){e=f
j=s
k=g
goto o
}
*_i32(a,uint32(d)+4)=f
p:O= *_i32(a,uint32(b)+12)
if O!=0{goto q
}
u=0
r:if L==u{goto c
}
goto d
g:H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(H)+144)=3
*_i32(a,uint32(l0)+60)=0
goto c
k:l=1
E=int32(*_u8(a,uint32(l1)+44))
if E&l!=0{goto s
}
F=Fn4303(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto b
j:Fn4265(m,l0,l1,34)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
i:y=Fn4274(m,l0,l1,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
A= *_i32(a,uint32(l0)+60)
if A==0{goto t
}
u:B= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(B)+8)=0
C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(C)+144)=3
c=1
goto b
a:return 0
t: *_i32(a,uint32(l0)+60)=16
goto u
s: *_i32(a,uint32(l0)+48)=3196
c=l
goto b
n: *_i32(a,uint32(d)+4)=0
goto p
q:t=Fn4273(m,l0,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+60)=t
if t!=0{goto e
}
Q= *_i32(a,uint32(b)+12)
u=Q
goto r
l: *_i32(a,uint32(l0)+60)=16
goto m
}
func Fn4538(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,g,c,h,i,j,q,r,l,s,n,k,o,p,t,d int32
var e,b int32
a=0
if l1==a{goto d
}
g=l0+l1
c=l0
h=a
e:i=c+1
j=int32(*(*uint8)(unsafe.Add(f,uint32(c))))
if j==27{goto f
}
k=base.I32_extend8_s(j)
if k&-2==14{b=a
goto a
}
if h!=3{goto c
}
if 93<uint32((k-33)&255){goto c
}
if i==g{b=a
goto a
}
o=int32(*(*uint8)(unsafe.Add(f,uint32(c)+1)))
if 93<uint32((o-33)&255){b=a
goto a
}
p=j*94+o-3102
if 7840<uint32(p){b=a
goto a
}
t=int32(*(*uint16)(unsafe.Add(f,uint32(p<<1)+uint32(_consts[29]))))
if t==0{b=a
goto a
}
d=c+2
e=3
b:if uint32(d)<uint32(g){c=d
h=e
goto e
}
b=base.B2i32(e==0)
a:return b
d:return 1
f:if g-i<2{b=a
goto a
}
q=int32(*(*uint8)(unsafe.Add(f,uint32(c)+1)))
switch q-36{case 0:goto g
default:b=a
goto a
case 4:}
s=int32(*(*uint8)(unsafe.Add(f,uint32(c)+2)))
n=c+3
switch s-66{case 0:goto h
default:b=a
goto a
case 8:d=n
e=1
goto b
}
g:r=int32(*(*uint8)(unsafe.Add(f,uint32(c)+2)))
if r&253!=64{b=a
goto a
}
l=3
d=c+l
e=l
goto b
h:d=n
e=0
goto b
c:if k<0{b=a
goto a
}
d=i
e=h
goto b
}
func Fn4758(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,y,b,j,k,z,c,l,n,A,d,o,p,B,e,q int32
var r,C,f,s,t,D,g,u,v,E,i,w,F,x int32
h=int32(uint32(l0)>>28)
if h!=0{y=int32(*_i8(a,uint32(h)+uint32(_consts[30])))
*_i32(a,uint32(l1))=y
b=l1+4
}else{b=l1
}
j=int32(uint32(l0)>>24)&15
k=j|h
if k!=0{z=int32(*_i8(a,uint32(j)+uint32(_consts[30])))
*_i32(a,uint32(b))=z
c=b+4
}else{c=b
}
l=int32(uint32(l0)>>20)&15
n=l|k
if n!=0{A=int32(*_i8(a,uint32(l)+uint32(_consts[30])))
*_i32(a,uint32(c))=A
d=c+4
}else{d=c
}
o=int32(uint32(l0)>>16)&15
p=o|n
if p!=0{B=int32(*_i8(a,uint32(o)+uint32(_consts[30])))
*_i32(a,uint32(d))=B
e=d+4
}else{e=d
}
q=int32(uint32(l0)>>12)&15
r=q|p
if r!=0{C=int32(*_i8(a,uint32(q)+uint32(_consts[30])))
*_i32(a,uint32(e))=C
f=e+4
}else{f=e
}
s=int32(uint32(l0)>>8)&15
t=s|r
if t!=0{D=int32(*_i8(a,uint32(s)+uint32(_consts[30])))
*_i32(a,uint32(f))=D
g=f+4
}else{g=f
}
u=int32(uint32(l0)>>4)&15
v=u|t
if v!=0{E=int32(*_i8(a,uint32(u)+uint32(_consts[30])))
*_i32(a,uint32(g))=E
i=g+4
}else{i=g
}
w=l0&15
if w|v!=0{F=int32(*_i8(a,uint32(w)+uint32(_consts[30])))
x=F
}else{x=48
}
*_i32(a,uint32(i))=x
return i+4
}
func Fn4854(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,j,C,k,D,l,E,n,o,p,q,F,G,r,s,t int32
var H,f,u,I,g,v,b,d,w,J,K,L,x,h,y,z int32
var N,i,O,P,Q,e,A,B int32
c=0
j=1
C= *_i32(a,uint32(l0)+28)
if C!=j{goto c
}
l=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==7{goto d
}
n=1
o=l
p=9
q=6
e:Fn11503(m,p,n,0,q,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:G= *_i32(a,uint32(l0)+16)
r=G-16
s= *_i32(a,uint32(r))
if s==0{goto f
}
if s!=0{}
f= *_i32(a,uint32(l))
u= *_i32(a,uint32(f)+20)
if u==0{goto g
}
I= *_i32(a,uint32(f)+16)
g=1
v=u
b=I
d=c
w=c
h:J=int32(*_u8(a,uint32(f)+8))
if J&4!=0{goto i
}
K= *_i32(a,uint32(b)+16)
L= *_i32(a,uint32(b)+24)
x=d
h=L
y=K
z=b+32
j:N=int32(*_u8(a,uint32(b)+8))
if N==0{e=g
goto b
}
if h!=0{goto k
}
P=Fn4853(m,r,y,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=P&g
b:A=v-1
if A!=0{g=e
v=A
b=z
d=x
w=h
goto h
}
if e&1!=0{goto l
}
B=2
m: *_i32(a,uint32(l1)+8)=B
return
c:k=1
Fn11502(m,k,k)
a=m.M
D=m.ExcPending
if D==0{n=c
o=c
p=j
q=0
goto e
}
a:return
f:t=0
Fn13876(m,t,9058008,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
g: *_i32(a,uint32(l1)+8)=3
return
i:x=d+1
h=w
y=d
z=b+16
goto j
k:i=0
Fn10898(m,i,2,8714015,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=i
goto b
l:B=3
goto m
}
func Fn5004(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,e,n,o,p,f,q,r,s,c,d,t,u int32
var v,w,x,y,z,A,g,B,C,D,h,E,F,G,H,I int32
var i int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-80
m.G0=b
e=0
*_i32(a,uint32(b)+76)=e
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+52)=p
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b- -64
if o==8{goto d
}
f=e
e:q=Fn11539(m,n,f,8805101,b+48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(s))
d= *_i32(a,uint32(c-8))
if d==0{goto f
}
w= *_i32(a,uint32(d)+8)
if w==0{goto g
}
A= *_i32(a,uint32(d))
g= *_i32(a,uint32(A))
if g==0{goto h
}
h= *_i32(a,uint32(g))
E=int32(*_u8(a,uint32(b)+64))
F= *_i32(a,uint32(h)+864)
G= *_i32(a,uint32(F)+44)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,h,E)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto i
}
i=3
j: *_i32(a,uint32(l1)+8)=i
b:m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:t= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9048228,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:x= *_i32(a,uint32(c)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+16)=y
Fn13876(m,0,9022407,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h:B= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+32)=C
Fn13876(m,0,9022407,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:i=2
goto j
}
func Fn5085(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,x,b,g,y,o,p,z,e,A,B,C,D,q,h,r int32
var s,i,j,f,E,F,G,t,H,I,J,K,L,N,O,P int32
var Q,u,k,v,l,w,n,c int32
var R int64
_=L
d=0
x=m.G0
b=x-32
m.G0=b
g= *_i32(a,uint32(l0))
if g!=0{goto d
}
e:o= -1
if l2!=0{c=o
goto b
}
p=0
Fn13876(m,p,8505515,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=o
b:m.G0=b+32
return c
f:e= *_i32(a,uint32(g))
if e==0{goto c
}
A= *_i32(a,uint32(e))
if A==0{goto c
}
B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
D= *_i32(a,uint32(e))
q= *_i32(a,uint32(D))
if q==0{c=d
goto b
}
h= *_i32(a,uint32(q)+88)
if h==0{c=d
goto b
}
r=b+28
if r!=0{goto g
}
s=h+548
h:i= *_i32(a,uint32(h+524))
*_i32(a,uint32(s))=i
if i!=0{goto i
}
j=0
j:if j==0{c=d
goto b
}
f=j
k:E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=E
R=int64(*_u32(a,uint32(f)+12))
Fn11550(m,b+8,8699358,5,R)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
t=8
Fn11555(m,b+t,8891539,t,f+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(f))
Fn11555(m,b+8,8649546,5,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1))
L=Fn13301(m,K,b+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(e))
P= *_i32(a,uint32(O))
Q= *_i32(a,uint32(P)+88)
u=b+28
if u!=0{goto l
}
k=Q+548
m:v= *_i32(a,uint32(k))
if v==0{goto n
}
l= *_i32(a,uint32(v))
*_i32(a,uint32(k))=l
if l!=0{goto o
}
w=0
p:n=w
q:if n!=0{f=n
goto k
}
c=d
goto b
d:y= *_i32(a,uint32(g)+8)
if y!=0{goto f
}
goto e
a:return 0
c: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
c=d
goto b
g:s=r
goto h
i:j=i+8
goto j
l:k=u
goto m
n:n=0
goto q
o:w=l+8
goto p
}
func Fn5165(m*base.Module,l0 int32){a:=m.M
var r,i,j,g,h,s,t,k,u,l,v,n,c,b,w,o int32
var d,x,y,e,z,A,B,f,C,D,p,q int32
r=int32(*_u8(a,uint32(l0)+10))
if r&1==0{goto a
}
i= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
g=i+j*28
if j!=0{goto b
}
c:u= *_i32(a,uint32(l0)+304)
l=Fn11462(m,u<<4)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
*_i32(a,uint32(l0)+312)=l
n= *_i32(a,uint32(l0)+72)
if uint32(g)<=uint32(n){goto a
}
c=n
b=l
e:w=int32(*_u8(a,uint32(c+24)))
if w==145{goto f
}
p=b
g:q=c+28
if uint32(q)<uint32(g){c=q
b=p
goto e
}
a:return
b:h=i
h:s=int32(*_u8(a,uint32(h+24)))
if s==145{goto i
}
j:k=h+28
if uint32(k)<uint32(g){h=k
goto h
}
goto c
i:t= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=t+1
goto j
d:return
f:o= *_i32(a,uint32(c+4))
d= *_i32(a,uint32(o))
x=int32(*_u8(a,uint32(d)+4))
if x&64==0{goto k
}
l: *_i32(a,uint32(b))=d
e= *_i32(a,uint32(o)+16)
z=int32(*_u8(a,uint32(e)+4))
if z&64==0{goto m
}
n: *_i32(a,uint32(b)+4)=e
B= *_i32(a,uint32(c+8))
f= *_i32(a,uint32(B))
C=int32(*_u8(a,uint32(f)+4))
if C&64==0{goto o
}
p: *_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+8)=f
p=b+16
goto g
k:y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
goto l
m:A= *_i32(a,uint32(e))
*_i32(a,uint32(e))=A+1
goto n
o:D= *_i32(a,uint32(f))
*_i32(a,uint32(f))=D+1
goto p
}
func Fn5494(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var o,d,w,S,T,U,e,V,b,W,p,X,Y,f,g,x int32
var h,Z,q,aa,ab,ac,ad,ae,af,i,c,r,y,z,A,ag int32
var B,C,D,E,s,F,ah,G,ai,aj,j,H,ak,al,am,k int32
var an,l,t,ao,u,ap,I,J,n,aq,K,ar,as,L int32
var N,O,P,v,Q,R int64
o= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(o))
w=4
if d==0{e=w
goto c
}
S= *_i32(a,uint32(d)+256)
if S!=0{e=w
goto c
}
T= *_i32(a,uint32(d)+260)
if T!=0{e=1
goto c
}
U= *_i32(a,uint32(d)+264)
e=U
c:V= *_i32(a,uint32(o))
b=Fn36649(m,V,l1+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto i
}
if b==0{goto j
}
Y= *_i32(a,uint32(b)+28)
f=Y
k:if uint32(f-3)<=4294967293{goto l
}
ac=Fn36671(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(o)+24)=ac
if f==1{goto m
}
R=0
n:Fn36628(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if e==0{goto b
}
aj= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(aj))
H=4
if j==0{k=H
goto d
}
ak= *_i32(a,uint32(j)+256)
if ak!=0{k=H
goto d
}
al= *_i32(a,uint32(j)+260)
if al!=0{k=1
goto d
}
am= *_i32(a,uint32(j)+264)
k=am
d:if k!=0{goto b
}
an= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(an)+36)
if l==0{goto b
}
t= *_i32(a,uint32(l)+20)
if t==0{goto b
}
ao= *_i32(a,uint32(l)+8)
u=ao<<2&16
ap= *_i32(a,uint32(l)+16)
I=32
J=t
n=ap+((I-u)*t+u)-I
o:aq=int32(*_u8(a,uint32(n+8)))
if aq==0{goto e
}
K= *_i32(a,uint32(n))
ar= *_i32(a,uint32(K)+16)
if ar<0{goto e
}
Fn13501(m,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:L=J-1
if L!=0{J=L
n=n+(u| -32)
goto o
}
b:return R
a:return 0
i:p=0
Fn5482(m,l0,p,7,p,p,9124182,406)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return-1
j:f=7
goto k
l:g=0
if b==g{q=g
goto f
}
x=b+132
p:h= *_i32(a,uint32(x))
if h==0{q=g
goto f
}
Z=int32(*_i8(a,uint32(h)+4))
if 67!=Z{x=h
goto p
}
q=h+5
f:Fn5482(m,l0,g,f,q,0,9124182,411)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn36628(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return-1
m:ae=Fn36672(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
N=0
i=ae
g:c=i+1
r=int32(*_i8(a,uint32(i)))
y=r&255
if y==32{i=c
goto g
}
if 4294967290<uint32(r-14){i=c
goto g
}
z=1
switch y-43{case 0:A=z
goto h
default:case 2:goto q
}
B=c-1
C=r
D=z
r:E=C-48
if uint32(E)<=9{goto s
}
v=N
t:if D!=0{goto u
}
Q=v
v:R=Q
goto n
h:ag=int32(*_i8(a,uint32(c)))
B=c
C=ag
D=A
goto r
q:A=0
goto h
s:s=B+1
F=E
O=N
w:P=O*10-base.I64_extend_i32_u(F)
ah=int32(*_i8(a,uint32(s)))
G=ah-48
if uint32(G)<10{s=s+1
F=G
O=P
goto w
}
v=P
goto t
u:Q=0-v
goto v
}
func Fn5825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,c,r,s,t,u,d,v,w,i,x,y,z,e,A,B int32
var j,h,C,k,l,g,D,f,E,F,n,o,p,G,b int32
_=y
q=m.G0
c=q-16
m.G0=c
if l5!=0{goto e
}
f:r=Fn38006(m,l0,8683154)
a=m.M
s=Fn5842(m,l0,l1,l2,base.B2i32(r==0),l3,l4,l5)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto g
}
if l5==0{goto c
}
u= *_i32(a,uint32(l5))
if u==0{goto c
}
b= -1
a:m.G0=c+16
return b
e: *_i32(a,uint32(l5))=0
goto f
b:return 0
g:b=0
goto a
c:d= -1
v=Fn10881(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{b=d
goto a
}
i=Fn11241(m,l0,9137603,18,c+12,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if i==0{goto h
}
h= *_i32(a,uint32(c)+12)
if h!=0{goto i
}
k=l1
l=l0
j:g=Fn5846(m,i,l,k,l2,l4,l5)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
f= *_i32(a,uint32(c)+12)
if f==0{b=g
goto a
}
E=int32(*_u8(a,uint32(f)+4))
if E&64!=0{b=g
goto a
}
F= *_i32(a,uint32(f))
n=F-1
*_i32(a,uint32(f))=n
if n!=0{b=g
goto a
}
o=f
p=g
k:Fn11415(m,o)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=p
goto a
h:if l3&8==0{goto d
}
if l5==0{goto d
}
*_i32(a,uint32(c))=l0
y=Fn13850(m,l5,0,9591069,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d:e= *_i32(a,uint32(c)+12)
if e==0{b=d
goto a
}
A=int32(*_u8(a,uint32(e)+4))
if A&64!=0{b=d
goto a
}
B= *_i32(a,uint32(e))
j=B-1
*_i32(a,uint32(e))=j
if j==0{o=e
p=d
goto k
}
b=d
goto a
i:C= *_i32(a,uint32(h)+16)
k=C
l=h+20
goto j
}
func Fn5850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var s,F,b,G,t,u,l,e,n,f,o,H,I,p,v,w int32
var x,h,i,J,K,L,y,z,j,q,N,O,A,k,P,r int32
var B,g,c,Q,C,D,E,R,S,T,U,d int32
s=0
F=m.G0
b=F-16
m.G0=b
if l5!=0{goto e
}
f:G=Fn37997(m,l0)
a=m.M
if G!=l1{d=s
goto a
}
t=9439202
u=int32(*_u8(a,uint32(l0)))
if u!=0{goto g
}
x=t
h:h=x
i=0
b:J=Fn37838(m,i)
a=m.M
K=int32(*_u8(a,uint32(h)))
L=Fn37838(m,K)
a=m.M
y=J-L
if y!=0{goto i
}
z=7
j:j=l0+z
if y!=0{goto k
}
q=l1-7
l:N=Fn5841(m,j,q,b+12,b+8,l3,l4,0)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
A= *_i32(a,uint32(b)+8)
if N!= -1{goto m
}
if A== -1{r=s
goto d
}
k=0
if l5==k{d=k
goto a
}
P= *_i32(a,uint32(b)+12)
if P!=0{d=k
goto a
}
*_i32(a,uint32(l5))=j
d=k
a:m.G0=b+16
return d
e: *_i32(a,uint32(l5))=0
goto f
g:l=l0+1
e=t
n=6
f=u
n:o=int32(*_u8(a,uint32(e)))
if o==0{h=e
i=f
goto b
}
if n==0{h=e
i=f
goto b
}
if f!=o{goto o
}
p:p=1
v=e+p
w=int32(*_u8(a,uint32(l)))
if w!=0{l=l+p
e=v
n=n-p
f=w
goto n
}
x=v
goto h
o:H=Fn37838(m,f)
a=m.M
I=Fn37838(m,o)
a=m.M
if H!=I{h=e
i=f
goto b
}
goto p
i:z=0
goto j
k:q=l1
goto l
c:return 0
d:B= *_i32(a,uint32(b)+12)
g=B-j+r
c=Fn11462(m,(g+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
C=c+20
if g!=0{goto q
}
r:D=0
*_u8(a,uint32(g+C))=uint8(D)
if l2==D{d=c
goto a
}
E=B+r
R=int32(*_u8(a,uint32(E)))
if R!=0{goto s
}
U= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(l2))=U
d=c
goto a
m:r=A
goto d
q:base.MemoryCopy(m,C,j,g)
goto r
s:S=Fn5849(m,E,q-g,0)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*_i32(a,uint32(l2))=S
d=c
goto a
}
func Fn5932(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,c,x,j,y,f,z,e,A,B,C,D,E,k,l,F int32
var n,o,G,H,I,p,b,J,K,d,g,L,N,q,r,s int32
var O,h,P,t,u,Q int32
var v,R,i int64
_=L
w=m.G0
c=w-32
m.G0=c
*_i64(a,uint32(c)+24)=0
x= *_i32(a,uint32(l0)+28)
if x!=1{goto i
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
switch A-4{case 0:goto j
default:case 5:goto k
}
D=Fn11526(m,e,c+24,1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{goto e
}
k=int32(*_u8(a,uint32(e)+8))
if k==10{goto l
}
n=e
o=k
m:switch o&255-2{case 0:goto n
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
default:p=8793884
}
C:b=p
a: *_i32(a,uint32(c)+16)=b
Fn10898(m,0,2,8757006,c+16)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=c+32
return
i:j=1
Fn11502(m,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
z=m.ExcPending
if z==0{goto c
}
b:return
f:if 2147483648<=uint64(i){goto D
}
d=base.I32_wrap_i64(i)
g=0
L=base.B2i32(d<g)
if d<g{goto g
}
N= *(*int32)(unsafe.Add(a,_consts[33]))
if N<=d{goto g
}
q= *(*int32)(unsafe.Add(a,_consts[34]))
if q==0{goto E
}
r=q+d*20
s= *_i32(a,uint32(r))
if 0<=s{h=s
goto d
}
O=int32(*_u8(a,uint32(r)+8))
if O!=1{h=d
goto d
}
*(*int32)(unsafe.Add(a,_consts[35]))=8
u=0
F:if u!=0{goto G
}
*_i32(a,uint32(l1)+8)=2
Q= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[36]))=Q
goto c
e:R= *_i64(a,uint32(c)+24)
i=R
goto f
j:v= *_i64(a,uint32(e))
*_i64(a,uint32(c)+24)=v
i=v
goto f
k:B=Fn5931(m,e,c+24)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!= -1{goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
A:p=8787396
goto C
o:b=8879606
goto a
n:b=8905609
goto a
v:base.Wasm_trap_unreachable()
for{}
B:b=8524527
goto a
z:b=9023364
goto a
y:b=9017202
goto a
s:b=8423666
goto a
x:b=8952703
goto a
w:b=8952984
goto a
u:b=8987399
goto a
r:b=8850815
goto a
q:b=8524692
goto a
p:b=8482294
goto a
t:G= *_i32(a,uint32(n))
H= *_i32(a,uint32(G)+16)
I= *_i32(a,uint32(H)+4)
b=I+20
goto a
l:l= *_i32(a,uint32(e))
F=int32(*_u8(a,uint32(l)+16))
n=l+8
o=F
goto m
D: *_i32(a,uint32(c))=2147483647
Fn10898(m,0,2,9102127,c)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[36]))=8
goto c
h:u=t
goto F
d:P=Fn37767(m,h)
a=m.M
t=P
goto h
g:if d<g{t=g
goto h
}
h=d
goto d
E:h=d
goto d
G: *_i32(a,uint32(l1)+8)=3
goto c
}
func Fn6476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,j,k,c,f,l,n,o,p,q,r,s,t,d int32
var e,u,g,v,w,x int32
_=r
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,9223099,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto c
}
c= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(c)+16)
if f!=0{goto d
}
e: *_i32(a,uint32(l1))=c
n=int32(*_u8(a,uint32(c)+4))
if n&64!=0{goto f
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
*_i32(a,uint32(l1)+8)=262
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
g:p=Fn6597(m,l2,b+4,b+8,c+20,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto h
}
t= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b)+8)
e=Fn11462(m,(d+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
g=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
v=0
*_u8(a,uint32(d+g))=uint8(v)
w= *_i32(a,uint32(b)+4)
Fn11415(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
d:l= *_i32(a,uint32(l2)+120)
if l!=0{goto g
}
goto e
f: *_i32(a,uint32(l1)+8)=6
goto b
h:r=Fn11970(m,l3,8646698,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:base.MemoryCopy(m,g,t,d)
goto j
}
func Fn7902(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,c,w,h,e,x,d,y,z,l,b,A,B,n,C int32
var D,o,E,p,f,k,q,r,F,G,H,I,i,g,J,j int32
var K,L,N,s,O int32
var t,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int64
var ae int64
u= *_i32(a,uint32(l0)+28)
if u!=0{goto b
}
c=Fn11445(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=96
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+84
e=c+20
x=m.G0
d=x-192
m.G0=d
Fn37028(m,d,32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=m.G0
l=208
b=z-l
m.G0=b
t=0
*_i64(a,uint32(b)+72)=t
*_i64(a,uint32(b)+64)=t
P= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(b))=P
Q= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+8)=Q
R= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+16)=R
S= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+24)=S
T= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b)+32)=T
U= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(b)+40)=U
V= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(b)+48)=V
W= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+56)=W
Fn36909(m,b,d,32)
a=m.M
Fn36911(m,b,e)
a=m.M
m.G0=b+l
A=int32(*_u8(a,uint32(e)))
B=A&248
*_u8(a,uint32(e))=uint8(B)
n=c+51
C=int32(*_u8(a,uint32(n)))
D=C&63|64
*_u8(a,uint32(n))=uint8(D)
o=d+32
Fn36982(m,o,e)
a=m.M
E=m.G0
p=176
f=E-p
m.G0=f
k=f+96
Fn36968(m,k,d+112)
a=m.M
q=f+48
Fn36970(m,q,o,k)
a=m.M
Fn36970(m,f,d+72,k)
a=m.M
Fn36967(m,h,f)
a=m.M
Fn36967(m,f+144,q)
a=m.M
r=c+115
F=int32(*_u8(a,uint32(r)))
G=int32(*_u8(a,uint32(f)+144))
H=F^G<<7
*_u8(a,uint32(r))=uint8(H)
m.G0=f+p
X= *_i64(a,uint32(d)+24)
*_i64(a,uint32(e)+24)=X
Y= *_i64(a,uint32(d)+16)
*_i64(a,uint32(e)+16)=Y
Z= *_i64(a,uint32(d)+8)
*_i64(a,uint32(e)+8)=Z
aa= *_i64(a,uint32(d))
*_i64(a,uint32(e))=aa
ab= *_i64(a,uint32(h)+8)
ac= *_i64(a,uint32(h)+16)
ad= *_i64(a,uint32(h)+24)
ae= *_i64(a,uint32(h))
*_i64(a,uint32(c+52))=ae
*_i64(a,uint32(c+76))=ad
*_i64(a,uint32(c+68))=ac
*_i64(a,uint32(c+60))=ab
I=m.G0
i=I-16
*_i32(a,uint32(i)+12)=d
g=0
c:J= *_i32(a,uint32(i)+12)
j=0
*_u8(a,uint32(J+g))=uint8(j)
K= *_i32(a,uint32(i)+12)
*_u8(a,uint32(K+g+1))=uint8(j)
L= *_i32(a,uint32(i)+12)
*_u8(a,uint32(L+g+2))=uint8(j)
N= *_i32(a,uint32(i)+12)
*_u8(a,uint32(N+g+3))=uint8(j)
s=g+4
if 32!=s{g=s
goto c
}
m.G0=d+192
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
O=0
*_u8(a,uint32(c)+116)=uint8(O)
return
b:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{return
}
a:return
}
func Fn7906(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,f,g,h,i,j,k,l,n,b,o,d,p int32
var q,r,s,t,u,v,w,x int64
e=m.G0
c=e-16
m.G0=c
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
g=Fn11538(m,f,8635180,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto c
}
k= *_i32(a,uint32(c)+8)
if k!=96{goto d
}
b=Fn11443(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=64
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d= *_i32(a,uint32(c)+12)
q= *_i64(a,uint32(d)+56)
r= *_i64(a,uint32(d)+48)
s= *_i64(a,uint32(d)+40)
t= *_i64(a,uint32(d)+32)
u= *_i64(a,uint32(d)+24)
v= *_i64(a,uint32(d)+16)
w= *_i64(a,uint32(d)+8)
x= *_i64(a,uint32(d))
p=0
*_u8(a,uint32(b)+84)=uint8(p)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
*_i64(a,uint32(b)+20)=x
*_i64(a,uint32(b)+28)=w
*_i64(a,uint32(b)+36)=v
*_i64(a,uint32(b)+44)=u
*_i64(a,uint32(b)+52)=t
*_i64(a,uint32(b)+60)=s
*_i64(a,uint32(b)+68)=r
*_i64(a,uint32(b)+76)=q
b:m.G0=c+16
return
a:return
c:i= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
d:l= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,l,1,8839513,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn7949(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,d,p,q,r,s,t,u,v,w,e,x,h,y,z,c int32
var A,k,b,B,C,D,E,F,g,f,G,i,H,I,J,l int32
var K,L,n int32
var j,N,O,P,Q,R,S,T,U,V,W,X,Y int64
o=m.G0
d=o-16
m.G0=d
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+4)=d+8
*_i32(a,uint32(d))=d+12
q=Fn11538(m,p,8635180,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
u= *_i32(a,uint32(d)+8)
if u!=64{goto d
}
e=Fn11440(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e)+16)=32
j=0
*_i64(a,uint32(e)+8)=j
*_i64(a,uint32(e))=94489280513
h=e+20
y= *_i32(a,uint32(d)+12)
z=m.G0
c=z+ -64
m.G0=c
A=m.G0
k=208
b=A-k
m.G0=b
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
N= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(b))=N
O= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+8)=O
P= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+16)=P
Q= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+24)=Q
R= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b)+32)=R
S= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(b)+40)=S
T= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(b)+48)=T
U= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+56)=U
Fn36909(m,b,y,32)
a=m.M
Fn36911(m,b,c)
a=m.M
m.G0=b+k
V= *_i64(a,uint32(c)+8)
*_i64(a,uint32(h)+8)=V
W= *_i64(a,uint32(c)+16)
*_i64(a,uint32(h)+16)=W
B=int32(*_u8(a,uint32(c)))
C=B&248
*_u8(a,uint32(c))=uint8(C)
X= *_i64(a,uint32(c))
*_i64(a,uint32(h))=X
D=int32(*_u8(a,uint32(c)+31))
E=D&63|64
*_u8(a,uint32(c)+31)=uint8(E)
Y= *_i64(a,uint32(c)+24)
*_i64(a,uint32(h)+24)=Y
F=m.G0
g=F-16
*_i32(a,uint32(g)+12)=c
f=0
e:G= *_i32(a,uint32(g)+12)
i=0
*_u8(a,uint32(G+f))=uint8(i)
H= *_i32(a,uint32(g)+12)
*_u8(a,uint32(H+f+1))=uint8(i)
I= *_i32(a,uint32(g)+12)
*_u8(a,uint32(I+f+2))=uint8(i)
J= *_i32(a,uint32(g)+12)
*_u8(a,uint32(J+f+3))=uint8(i)
l=f+4
if 64!=l{f=l
goto e
}
m.G0=c- -64
*_i32(a,uint32(l1))=e
K=0
*_u8(a,uint32(e)+52)=uint8(K)
L= *_i32(a,uint32(e)+4)
if L&64!=0{goto f
}
n=262
g: *_i32(a,uint32(l1)+8)=n
b:m.G0=d+16
return
a:return
c:s= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:v= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,v,1,8838693,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:n=6
goto g
}
func Fn8078(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,b,x,c,P,Q,f,R,S,T,U,V,g,k,y,W int32
var X,z,l,i,Y,Z,n,o,aa,A,ab,p,q,ac,B,r int32
var ad,ae,af,ag,ah,ai,aj,C,ak,al,D,am,E,d,e,an int32
var F,ao,s,t,ap,G,H,aq,u,v,ar,I,h,as,w,at int32
var au,J,j,K,av,aw,ax int32
var L,N int64
_,_,_=ad,as,aw
O=m.G0
b=O-32
m.G0=b
x= *_i32(a,uint32(l0)+16)
c=x-56
P=Fn8039(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f= *_i32(a,uint32(P))
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
S=Fn11538(m,R,8805266,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto e
}
L= *_i64(a,uint32(b)+24)
if L<0{goto f
}
U=Fn8039(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g= *_i32(a,uint32(U))
k=x-36
y= *_i32(a,uint32(k))
if y== -1{goto j
}
X= *(*int32)(unsafe.Add(a,_consts[46]))
z=4
l=X+y*12+z
i= *_i32(a,uint32(g)+20)
Y=int32(*_u8(a,uint32(g)+8))
if Y&z!=0{goto k
}
if i!=0{goto l
}
*_i32(a,uint32(l))=0
g:ad=Fn8051(m,c,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h:N= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=N-1
if N<=0{goto m
}
af=Fn8039(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(af))
ai=Fn8079(m,c,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto h
}
f: *_i64(a,uint32(b))=L
av= *(*int32)(unsafe.Add(a,_consts[47]))
aw=Fn11991(m,av,0,8961224,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:m.G0=b+32
return
a:return
j:Fn8050(m,g,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto h
c: *_i32(a,uint32(l))=r
goto g
i:r=i
goto c
l:ab= *_i32(a,uint32(g)+16)
p=0
q=ab+8
n:ac=int32(*_u8(a,uint32(q)))
if ac!=0{r=p
goto c
}
B=p+1
if i!=B{p=B
q=q+32
goto n
}
goto i
o:Z= *_i32(a,uint32(g)+16)
n=0
o=Z+8
p:aa=int32(*_u8(a,uint32(o)))
if aa!=0{r=n
goto c
}
A=n+1
if i!=A{n=A
o=o+16
goto p
}
goto i
k:if i!=0{goto o
}
*_i32(a,uint32(l))=0
goto g
m:C= *_i32(a,uint32(k))
if C== -1{goto q
}
D=C
r:am= *(*int32)(unsafe.Add(a,_consts[46]))
E=4
d= *_i32(a,uint32(f)+20)
e= *_i32(a,uint32(am+D*12+E))
an= *_i32(a,uint32(f)+8)
F=an&E
if F==0{goto s
}
H=3
if uint32(d)<=uint32(e){j=H
goto b
}
aq= *_i32(a,uint32(f)+16)
u=e
v=aq+e<<4+8
t:ar=int32(*_u8(a,uint32(v)))
if ar!=0{h=u
goto d
}
I=u+1
if d!=I{u=I
v=v+16
goto t
}
j=H
b:K=j
u:if K!=3{goto e
}
goto f
q:Fn8050(m,f,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(k))
D=al
goto r
d:as=base.B2i32(uint32(d)<=uint32(h))
if uint32(d)<=uint32(h){goto v
}
w=2
w:if F!=0{j=w
goto b
}
if uint32(d)<=uint32(h){j=w
goto b
}
at= *_i32(a,uint32(f)+16)
au= *_i32(a,uint32(at+h<<5)+24)
if au!=0{goto x
}
J=2
y:j=J
goto b
s:if uint32(d)<=uint32(e){h=e
goto d
}
ao= *_i32(a,uint32(f)+16)
s=e
t=ao+e<<5+8
z:ap=int32(*_u8(a,uint32(t)))
if ap!=0{h=s
goto d
}
G=s+1
if d!=G{s=G
t=t+32
goto z
}
K=3
goto u
v:w=3
goto w
x:J=1
goto y
}
func Fn8217(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,l,g,n,h,o,p,q,r,i,s,d,j int32
var t,k,u,v,w int32
var x,y int64
b= *_i32(a,uint32(l0)+96)
x= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+48)=x+1
e=b+68
y= *_i64(a,uint32(b)+24)
e:c= *_i32(a,uint32(b)+16)
if c!=0{goto f
}
g:h= *_i32(a,uint32(b)+40)
if h!=0{goto h
}
i:q=0
*_u8(a,uint32(e))=uint8(q)
j:if y&4096==0{goto b
}
r=int32(*_u8(a,uint32(e)))
if r!=46{goto b
}
i=int32(*_u8(a,uint32(b)+69))
if i==0{goto e
}
if i!=46{goto b
}
s=int32(*_u8(a,uint32(b)+70))
if s==0{goto e
}
b:d= *_i32(a,uint32(b)+16)
if d!=0{goto k
}
l:v=int32(*_u8(a,uint32(l0)+88))
if v!=0{goto m
}
n:return
f:f= *_i32(a,uint32(c)+4)
if f&64!=0{goto c
}
l= *_i32(a,uint32(c))
g=l-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
if f&128!=0{goto o
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c: *_i32(a,uint32(b)+16)=0
goto g
o:Fn38023(m,c)
a=m.M
goto c
a:return
h:o=Fn11240(m,h,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto j
}
goto i
k:j= *_i32(a,uint32(d)+4)
if j&64!=0{goto d
}
t= *_i32(a,uint32(d))
k=t-1
*_i32(a,uint32(d))=k
if k!=0{goto d
}
if j&128!=0{goto p
}
Fn11415(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d: *_i32(a,uint32(b)+16)=0
goto l
p:Fn38023(m,d)
a=m.M
goto d
m:Fn13803(m,l0+80)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
goto n
}
func Fn8455(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,t,f,u,j,v,w,b,c,k,l,d,x,y,z,A int32
var e,B,C,n,D,E,o,F,g,p,G,H,I,J,h,K int32
var q,r,L,s,N,O,P int32
i=28090392
t= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[49]))=t
f=l0-88
u= *_i32(a,uint32(f))
if u==0{goto a
}
j=l0-84
v= *_i32(a,uint32(j))
if v<0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[49]))
b=w
c=0
k= -1
c:l= *_i32(a,uint32(f))
d=l+c
x=int32(*_u8(a,uint32(d+17)))
if x!=0{goto d
}
g=b
p=l
e:G= *_i32(a,uint32(p+c))
H= *(*int32)(unsafe.Add(a,_consts[50]))
if H==g{goto f
}
h=g
g: *_i32(a,uint32(h)+8)=776
*_i32(a,uint32(h))=G
K= *(*int32)(unsafe.Add(a,_consts[49]))
q=K+16
*(*int32)(unsafe.Add(a,_consts[49]))=q
r=k+1
L= *_i32(a,uint32(j))
if r<L{b=q
c=c+40
k=r
goto c
}
a:s= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(l1))=s
N= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l2))=(N-s)>>4
O=Fn13540(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return O
d:y= *(*int32)(unsafe.Add(a,_consts[50]))
if y==b{goto h
}
e=b
i:B= *_i32(a,uint32(d+8))
C= *_i32(a,uint32(d+12))
n=16
D= *_i32(a,uint32(d+n))
*_i32(a,uint32(e)+8)=D
*_i32(a,uint32(e)+4)=C
*_i32(a,uint32(e))=B
E= *(*int32)(unsafe.Add(a,_consts[49]))
o=E+n
*(*int32)(unsafe.Add(a,_consts[49]))=o
F= *_i32(a,uint32(f))
g=o
p=F
goto e
h:Fn13218(m,i)
a=m.M
z=m.ExcPending
if z==0{A= *(*int32)(unsafe.Add(a,_consts[49]))
e=A
goto i
}
b:return 0
f:Fn13218(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *(*int32)(unsafe.Add(a,_consts[49]))
h=J
goto g
}
func Fn8518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,b,Z,q,l,aa,r,h,n,ab,s,ac,ad,t,i int32
var u,ae,e,f,v,af,o,w,x,ag,y,ah,z,A,B,j int32
var C,k,D,E,F,G,H,I,c,d,J,K,L,N,O,P int32
var Q,R,S,ai,T,p,aj,U,ak,al,am,g,an,ao,ap,aq int32
var V,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,W int64
_=ar
X= *_i32(a,uint32(l0)+24)
Y= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(X-int32(uint32(Y^-1)>>30)&1)<<4+136)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=88
base.MemoryFill(m,b,int32(0),q)
l=b+q
Fn13598(m,l,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
r=0
*_i32(a,uint32(l)+24)=r
h= *_i32(a,uint32(l0)+24)
if h==r{goto c
}
n=b+120
ab=int32(*_u8(a,uint32(l0)+19))
if ab&2==0{goto d
}
s= *_i32(a,uint32(l0)+216)
if s==0{goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[26]))
ad= *_i32(a,uint32(ac+s))
t=ad
h:i= *_i32(a,uint32(t))
u=i+h<<4
ae=int32(*_u8(a,uint32(l0)))
if ae!=1{goto i
}
B=h&3
if B!=0{goto j
}
H=n
I=i
k:if uint32((h-1)&268435455)<3{goto c
}
c=H
d=I
l:av= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=av
aw= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aw
J=24
ax= *_i64(a,uint32(d+J))
*_i64(a,uint32(c+J))=ax
K=16
ay= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=ay
L=40
az= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=az
N=32
aA= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aA
O=48
aB= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aB
P=56
aC= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=aC
Q= -64
R=d-Q
if R!=u{c=c-Q
d=R
goto l
}
c:S=0
Fn13253(m,b,S,6554,S)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[51]))
p=l0
m:if p==T{goto n
}
V= *_i32(a,uint32(p)+8)
if V!=0{p=V
goto m
}
b:if l1!=0{goto o
}
e:return l
a:return 0
d:t=l0+32
goto h
i:e=n
f=i
p:v=4
af= *_i32(a,uint32(f+v))
o= *_i32(a,uint32(f))
w=8
x= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=x
*_i32(a,uint32(e+v))=af
*_i32(a,uint32(e))=o
if x&65280!=0{goto q
}
r:y=12
ah= *_i32(a,uint32(f+y))
*_i32(a,uint32(e+y))=ah
z=16
A=f+z
if A!=u{e=e+z
f=A
goto p
}
goto c
q:ag= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ag+1
goto r
j:j=n
C=B
k=i
s:at= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=at
au= *_i64(a,uint32(k))
*_i64(a,uint32(j))=au
D=16
E=j+D
F=k+D
G=C-1
if G!=0{j=E
C=G
k=F
goto s
}
H=E
I=F
goto k
f: *_i64(a,uint32(b)+72)=W|4
goto b
t:aG= *_i64(a,uint32(b)+72)
W=aG|3
goto f
g:goto t
n:if l0==T{goto b
}
aj=Fn13251(m,l0+48,8829535,7)
a=m.M
U= *_i32(a,uint32(aj))
ak= *_i32(a,uint32(U)+12)
al= *(*int32)(unsafe.Add(a,_consts[51]))
if ak!=al{goto u
}
am= *_i32(a,uint32(b)+80)
if am!=0{goto g
}
g= *_i32(a,uint32(l0)+288)
if g==0{goto b
}
an= *_i32(a,uint32(g))
if an==0{goto v
}
w:aD= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=aD|1
x:ap= *_i32(a,uint32(g)+8)
if ap!=0{goto y
}
z:aq= *_i32(a,uint32(g)+12)
if aq==0{goto b
}
aF= *_i64(a,uint32(b)+72)
W=aF
goto f
u: *_i32(a,uint32(b)+80)=U
goto g
v:ao= *_i32(a,uint32(g)+4)
if ao==0{goto x
}
goto w
y:aE= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=aE|2
goto z
o:ar=Fn8478(m,b,l1-88)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto e
goto e
}
func Fn8742(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,u,i,v,c,w,j,k,x,y,d,z,e,A,l int32
var n,o,p,q,B,b,r,s,C,D,t,E,F,G,f int32
var H int64
g=0
h=1
u= *_i32(a,uint32(l0)+28)
if u!=h{goto c
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w!=6{goto d
}
y= *_i32(a,uint32(c))
d=y
e:z= *_i32(a,uint32(d)+16)
e=d+20
A=Fn37997(m,e)
a=m.M
if z==A{goto f
}
l=1
g:n=c
o=9
p=l
q=16
h:Fn11503(m,o,p,0,q,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
f:b= -264
i:r= *_i32(a,uint32(b)+uint32(_consts[52]))
s= *_i32(a,uint32(b)+uint32(_consts[53]))
C=Fn37990(m,s,e)
a=m.M
if C==0{goto b
}
D=Fn37990(m,r,e)
a=m.M
if D==0{goto b
}
t=b+12
if t!=0{b=t
goto i
}
f=0
j:if f==0{goto k
}
H=int64(*_i32(a,uint32(f)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=H
return
c:i=1
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{n=g
o=h
p=g
q=0
goto h
}
a:return
d:j=1
k=Fn11520(m,c,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{d=k
goto e
}
l=j
goto g
b:E=28119968
*(*int32)(unsafe.Add(a,_consts[54]))=r
F=28119956
*(*int32)(unsafe.Add(a,_consts[55]))=s
*(*int32)(unsafe.Add(a,_consts[56]))=E
G= *_i32(a,uint32(b)+uint32(_consts[57]))
*(*int32)(unsafe.Add(a,_consts[58]))=G
f=F
goto j
k: *_i32(a,uint32(l1)+8)=2
return
}
func Fn8930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,b,d,h,q,i,r,j,k,s,t,u,v,w,x int32
var y,z,f,A,g,l,B,n,C,e,D,E,F,G,o int32
_,_=D,F
c=0
p=m.G0
b=p-528
m.G0=b
d= *_i32(a,uint32(l1)+60)
if d==c{goto e
}
h=l1+82
q=Fn37992(m,h,9510940)
a=m.M
i=q+h
r=int32(*_u8(a,uint32(i)))
if r!=0{goto f
}
j=0
g:if j==0{e=c
goto b
}
k=0
*_u8(a,uint32(b)+16)=uint8(k)
s=Fn11221(m,d,b+16,511,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{g=c
goto d
}
h:u=int32(*_u8(a,uint32(b)+16))
if 9<uint32((u-48)&255){goto c
}
v=int32(*_u8(a,uint32(b)+17))
if 9<uint32((v-48)&255){goto c
}
w=int32(*_u8(a,uint32(b)+18))
if 9<uint32((w-48)&255){goto c
}
x=int32(*_u8(a,uint32(b)+19))
if x==32{goto i
}
c:y=Fn11221(m,d,b+16,511,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto h
}
g=c
d:l= *_i32(a,uint32(l1)+116)
if l!=0{goto j
}
n=c
k: *_i32(a,uint32(b))=g
*_i32(a,uint32(b)+4)=b+16
Fn11192(m,l0,n,8,2,1,60,8609382,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e= -1
b:D=Fn11217(m,d,9835661,6)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11207(m,d,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+60)=0
o=e
l:m.G0=b+528
return o
e:o=c
goto l
f:j=i
goto g
a:return 0
i:f=Fn37981(m,b+16,0,10)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==226{e=c
goto b
}
if f==250{e=c
goto b
}
g=f
goto d
j:B= *_i32(a,uint32(l)+20)
n=B
goto k
}
func Fn9071(m*base.Module,l0 int32)int32{a:=m.M
var c,J,K,L,j,o,d,p,N,O,P,Q,q,R,r,s int32
var f,t,S,u,T,U,V,W,k,X,Y,Z,v,l,w,aa int32
var x,ab,ac,ad,y,g,z,ae,A,af,ag,ah,ai,B,e,C int32
var aj,D,ak,al,am,an,E,F,h,G,H,ao,ap,aq,ar,n int32
var I,i,as,at,au,b int32
var av int64
c=1
J=int32(*_u8(a,uint32(l0)))
if J==0{b=c
goto a
}
K=int32(*_u8(a,uint32(l0)+166))
if K==0{b=c
goto a
}
L=int32(*_u8(a,uint32(l0)+264))
if L==0{b=c
goto a
}
j=int32(*_u8(a,uint32(l0)+49))
if j==0{goto e
}
o=int32(*_u8(a,uint32(l0)+52))
if o==0{goto e
}
d=l0+53
p=o
j:N=int32(*_u8(a,uint32(d+1)))
if N!=j{goto i
}
O=int32(*_u8(a,uint32(d+2)))
if O!=1{goto i
}
P=1
*_u8(a,uint32(l0)+24)=uint8(P)
Q=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(l0)+25)=uint8(Q)
e:R=int32(*_u8(a,uint32(l0)+24))
if R!=0{goto f
}
r=int32(*_u8(a,uint32(l0)+2))
if r==0{goto g
}
s=int32(*_u8(a,uint32(l0)+101))
if s==0{goto g
}
f=l0+103
t=s
k:S=int32(*_u8(a,uint32(f-1)))
if r!=S{goto l
}
T=1
*_u8(a,uint32(l0)+24)=uint8(T)
U=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(l0)+25)=uint8(U)
f:k=int32(*_u8(a,uint32(l0)+3))
X=m.G0
Y=m.G4
if X-Y<65536{goto m
}
Z=m.G0
m.G0=Z-32
v=int32(*_u8(a,uint32(l0)+101))
if v!=0{goto n
}
o:F=int32(*_u8(a,uint32(l0)+52))
if F==0{goto p
}
h=l0+54
G=0
H=F
q:ao=int32(*_u8(a,uint32(h)))
if ao==k{goto r
}
n=H
s:I=G+1
if uint32(I)<uint32(n){h=h+3
G=I
H=n
goto q
}
p:i=1
h:as=m.G0
m.G0=as+32
if i!=0{b=c
goto a
}
at=int32(*_u8(a,uint32(l0)+1))
if at!=0{goto t
}
u:b=0
a:return b
i:q=p-1
if q!=0{d=d+3
p=q
goto j
}
goto e
g:V=int32(*_u8(a,uint32(l0)+50))
if V==0{b=c
goto a
}
if j==0{goto f
}
W=int32(*_u8(a,uint32(l0)+51))
if W==0{b=c
goto a
}
goto f
l:u=t-1
if u!=0{f=f+2
t=u
goto k
}
goto g
m:base.Wasm_trap_unreachable()
for{}
n:l=0
v:w=l0+102+l<<1
aa=int32(*_u8(a,uint32(w)+1))
if k!=aa{goto b
}
x=int32(*_u8(a,uint32(w)))
ab=int32(*_u8(a,uint32(l0)+3))
if k!=ab{goto c
}
ac= *_i32(a,uint32(l0)+8)
if ac!=0{goto w
}
x:y=int32(*_u8(a,uint32(l0)+166))
if y==0{goto c
}
g=l0+176
z=y
y:ae=int32(*_u8(a,uint32(g-8)))
if x!=ae{goto z
}
av= *_i64(a,uint32(g-4))
*_i64(a,uint32(l0)+8)=av
af= *_i32(a,uint32(l0)+16)
if af==0{goto d
}
ag= *_i32(a,uint32(l0)+20)
if ag==0{goto d
}
i=0
goto h
b:E=l+1
if E!=v{l=E
goto v
}
goto o
d:B=int32(*_u8(a,uint32(l0)+264))
if B==0{goto b
}
e=l0+267
C=B
A:aj=int32(*_u8(a,uint32(e-2)))
if x!=aj{goto B
}
ak=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(l0)+20)=ak
al=int32(*_u8(a,uint32(e-1)))
*_i32(a,uint32(l0)+16)=al
am= *_i32(a,uint32(l0)+8)
if am==0{goto b
}
an= *_i32(a,uint32(l0)+12)
if an==0{goto b
}
i=0
goto h
c:ah= *_i32(a,uint32(l0)+16)
if ah==0{goto d
}
ai= *_i32(a,uint32(l0)+20)
if ai!=0{goto b
}
goto d
w:ad= *_i32(a,uint32(l0)+12)
if ad!=0{goto c
}
goto x
z:A=z-1
if A!=0{g=g+12
z=A
goto y
}
goto c
B:D=C-1
if D!=0{e=e+3
C=D
goto A
}
goto b
r:ap=int32(*_u8(a,uint32(h-1)))
aq=Fn9072(m,l0,ap,1)
a=m.M
if aq!=0{ar=int32(*_u8(a,uint32(l0)+52))
n=ar
goto s
}
i=0
goto h
t:au= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=au+1
goto u
}
func Fn9224(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,u,f,v,g,h,w,i,j,k,l,x,n,o,p,y int32
var b,c,q,r,z,d,s,A,B,C,D,E,F,G,H,I int32
var J,t,K int32
e=1
u= *_i32(a,uint32(l0)+28)
if u!=e{goto d
}
h=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==7{goto e
}
i=1
j=9
k=h
l=6
f:Fn11503(m,j,i,0,l,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
e:n= *_i32(a,uint32(h))
o= *(*int32)(unsafe.Add(a,_consts[7]))
if o==0{goto g
}
b=o
h:c=Fn13251(m,n,8783558,6)
a=m.M
if c==0{goto b
}
q=int32(*_u8(a,uint32(c)+8))
if q==10{goto i
}
d=c
s=q
j:if s&255!=7{goto b
}
A= *_i32(a,uint32(d))
B=Fn13251(m,A,8969280,10)
a=m.M
if B!=0{goto c
}
C= *_i32(a,uint32(d))
D=Fn13251(m,C,8912406,11)
a=m.M
if D!=0{goto c
}
E= *_i32(a,uint32(d))
F=Fn13251(m,E,8663540,13)
a=m.M
if F==0{goto b
}
c:Fn13880(m,8448485,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
d:f=1
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v==0{g=0
i=g
j=e
k=0
l=g
goto f
}
a:return
g:p=Fn11243(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=p
b=p
goto h
b:H=Fn9216(m,b,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto k
}
l:return
i:r= *_i32(a,uint32(c))
z=int32(*_u8(a,uint32(r)+16))
d=r+8
s=z
goto j
k:J= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=J
t= *_i32(a,uint32(b)+24)
K= *_i32(a,uint32(t))
*_i32(a,uint32(t))=K+1
goto l
}
func Fn9264(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,K,b,q,r,L,c,s,N,t,u,O,P,v,d,e int32
var w,x,y,f,g,h,i,Q,z,j,k,l,A,B,R,S int32
var T,C,U,n,D,E,F,G,V,o,H,W,X,Y,I,J int32
var Z int32
p=0
K=m.G0
b=K-16
m.G0=b
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto h
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s!=6{goto i
}
P= *_i32(a,uint32(c))
v=P
j:d=v
e=0
k:if q==1{goto b
}
w=l0- -64
x=7
y=int32(*_u8(a,uint32(l0)+72))
if y==x{goto l
}
if y==1{goto b
}
f=9
g=w
h=2
i=x
d:Fn11503(m,f,h,0,i,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:m.G0=b+16
return
e:Fn9263(m,J,I,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
m:Y= *(*int32)(unsafe.Add(a,_consts[10]))
I=e
J=Y
goto e
n:if d!=0{I=z
J=d
goto e
}
Fn11510(m,1,8751173,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
b:if e!=0{goto m
}
j=0
k= *(*int32)(unsafe.Add(a,_consts[59]))
if k==j{o=j
goto f
}
l= *_i32(a,uint32(k)+12)
A=int32(*_u8(a,uint32(l)))
if A==1{G=l
goto g
}
B= *_i32(a,uint32(k))
R=int32(*_u8(a,uint32(B)+24))
if R&252==204{goto o
}
n=l
D=A
p:switch D-1{case 0:G=n
goto g
case 1:goto q
default:o=j
}
f:H=o
r: *_i32(a,uint32(b))=H
Fn13878(m,8757823,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
l:z= *_i32(a,uint32(w))
if z!=0{goto n
}
goto b
h:r=1
Fn11502(m,r,2)
a=m.M
L=m.ExcPending
if L==0{f=r
g=p
h=p
i=0
goto d
}
a:return
i:if s==7{goto s
}
t=1
u=Fn11520(m,c,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if u!=0{v=u
goto j
}
f=9
g=c
h=t
i=26
goto d
s:N= *_i32(a,uint32(c))
d=0
e=N
goto k
g:V= *_i32(a,uint32(G)+8)
o=V+20
goto f
q:E= *_i32(a,uint32(n)+8)
if E!=0{goto t
}
F=8749315
u:H=F
goto r
o:S= *(*int32)(unsafe.Add(a,_consts[60]))
T= *_i32(a,uint32(B)+16)
C= *_i32(a,uint32(S+T<<2))
U=int32(*_u8(a,uint32(C)))
n=C
D=U
goto p
t:F=E+20
goto u
}
func Fn9481(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,d,c,l,e,n,o,p,q,r int32
var s,t,u,v,w int32
_,_,_,_,_=n,p,r,t,v
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
i= *(*int32)(unsafe.Add(a,_consts[61]))
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,8885954,16,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=j
c=Fn11597(m,b+8,d,536879136)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[62]))=c
*_i32(a,uint32(c)+292)=7345
e=28080528
*_i32(a,uint32(c)+280)=e
base.MemoryCopy(m,e,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[63]))=7346
*(*int32)(unsafe.Add(a,_consts[64]))=7347
*(*int32)(unsafe.Add(a,_consts[65]))=16
*(*int32)(unsafe.Add(a,_consts[66]))=207
*(*int32)(unsafe.Add(a,_consts[67]))=0
n=Fn11936(m,9193567,14,1,1,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn11936(m,9249777,10,6,1,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn11936(m,9277641,10,49,1,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn11936(m,9228570,11,2,1,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9186689,10,4,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn9485(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,c,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,I int64
d=m.G0
b=d-96
m.G0=b
e= *_i32(a,uint32(l0)+28)
f= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=b+92
g=Fn11538(m,e,9242667,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto b
}
i= *_i32(a,uint32(b)+92)
j= *_i32(a,uint32(i))
c=8
k= *_i32(a,uint32(j-c))
l=Fn14146(m,k,2,b+c)
a=m.M
if l!=0{goto c
}
n=Fn13257(m,10)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=n
z=int64(*_u32(a,uint32(b)+12))
Fn11550(m,l1,9016762,12,z)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
A=int64(*_u32(a,uint32(b)+16))
Fn11550(m,l1,9019844,12,A)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
B=int64(*_u32(a,uint32(b)+28))
Fn11550(m,l1,8969540,13,B)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
C= *_i64(a,uint32(b)+32)
Fn11550(m,l1,8929475,9,C)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
D= *_i64(a,uint32(b)+40)
Fn11550(m,l1,8929492,9,D)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
E= *_i64(a,uint32(b)+48)
Fn11550(m,l1,8929879,9,E)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
F= *_i64(a,uint32(b)+64)
Fn11550(m,l1,8769172,8,F)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
G= *_i64(a,uint32(b)+72)
Fn11550(m,l1,8580910,10,G)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
H=int64(*_i32(a,uint32(b)+80))
Fn11550(m,l1,9017121,9,H)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
I=int64(*_i32(a,uint32(b)+84))
Fn11550(m,l1,9017131,9,I)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+96
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn9598(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,D,c,E,j,F,G,p,H,I,q,d,r,k,b,e int32
var J,s,K,l,n,t,u,v,f,w,g,x,L,N,y,z int32
var O,P,Q,h,A,o,B,C,R int32
i= *_i32(a,uint32(l0)+28)
if uint32(i-4)<=4294967292{goto e
}
j=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto f
}
p=Fn11520(m,j,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p!=0{q=p
goto d
}
Fn11503(m,9,1,0,4,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
e:Fn11502(m,1,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
d:if i!=1{goto g
}
o=0
B=0
h:if o!=0{goto i
}
C=0
j:Fn9590(m,l0,l1,q,C,l2,l2,B)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
f:G= *_i32(a,uint32(j))
q=G
goto d
g:d=l0- -64
r=int32(*_u8(a,uint32(l0)+72))
if r==8{goto k
}
y=r
l:if y&255==1{h=0
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[68]))
if z==0{goto m
}
P= *_i32(a,uint32(z)+4)
Fn11503(m,4,2,P+20,0,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
b:if i==3{goto n
}
A=0
o:o=h
B=A
goto h
k:k= *_i32(a,uint32(d))
b= *(*int32)(unsafe.Add(a,_consts[68]))
if b==0{h=k
goto b
}
e= *_i32(a,uint32(k)+16)
if e==b{h=k
goto b
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto p
}
v=e
q:f= *_i32(a,uint32(v)+8)
w=base.B2i32(f==b)
if f==b{g=w
goto c
}
if f!=0{v=f
goto q
}
g=w
c:x=g
r:if x!=0{goto s
}
N=int32(*_u8(a,uint32(l0)+72))
y=N
goto l
p:s= *_i32(a,uint32(e)+312)
if s==0{goto t
}
K= *_i32(a,uint32(e)+328)
l=K
n=s-1
u:t= *_i32(a,uint32(l))
u=base.B2i32(t==b)
if t==b{g=u
goto c
}
if n!=0{l=l+4
n=n-1
goto u
}
g=u
goto c
t:x=0
goto r
s:L= *_i32(a,uint32(d))
h=L
goto b
m:Fn11503(m,9,2,0,19,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
n:A=l0+80
goto o
i:C=o-8
goto j
}
func Fn10501(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,C,D,h,c,E,F,n,G,f,o int32
var p,q,r,d,H,i,s,I,j,t,J,k,g,K,e,u int32
var l,v,w,L int64
x=m.G0
b=x-80
m.G0=b
*_i64(a,uint32(b)+56)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+72
*_i32(a,uint32(b)+36)=b- -64
*_i32(a,uint32(b)+40)=b+56
z=Fn11538(m,y,8784345,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z== -1{goto a
}
l= *_i64(a,uint32(b)+72)
if l<0{goto g
}
v= *_i64(a,uint32(b)+64)
if uint64(v-2147483648)<=18446744071562067966{goto h
}
w= *_i64(a,uint32(b)+56)
if 65536<=uint64(w){goto i
}
D= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(D-32))
if h!=0{goto j
}
k:Fn13880(m,8521288,0)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
a:m.G0=b+80
return
c:return
g: *_i32(a,uint32(l1)+8)=2
goto a
h: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9101560,b)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
goto a
i: *_i32(a,uint32(b)+16)=65535
Fn11511(m,3,8446915,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
goto a
l:F=int32(*_u8(a,uint32(h)+14))
if F==1{goto m
}
f=base.I32_wrap_i64(v)
o=0
L= *_i64(a,uint32(c)+48)
if uint64(L)<=uint64(l){goto n
}
p= *_i32(a,uint32(c)+24)
if p&2!=0{goto o
}
if p&8!=0{goto p
}
if f==0{s=1
goto q
}
q=26754544
if 4294967293<uint32(f){d=q
goto b
}
if f&65535==8{d=q
goto b
}
r=f&65535
switch r-12{case 0:d=26754556
goto b
case 1:i=o
goto e
case 2:goto r
default:}
switch r-93{case 0:goto s
default:i=o
case 2:goto t
}
e:s=i
q:if s==0{goto u
}
I= *_i32(a,uint32(c)+64)
j=I+base.I32_wrap_i64(l)<<4
t= *_i32(a,uint32(j)+4)
if t!=0{g=t
goto f
}
J= *_i32(a,uint32(j))
k=Fn37381(m,J)
a=m.M
*_i32(a,uint32(j)+4)=k
if k!=0{g=k
goto f
}
Fn37398(m,c+8,14,0)
a=m.M
e= -1
d:if e!=0{goto v
}
u=3
w: *_i32(a,uint32(l1)+8)=u
goto a
j:c= *_i32(a,uint32(h))
if c!=0{goto l
}
goto k
m:n=0
Fn13876(m,n,9049254,n)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
goto a
n:Fn37398(m,c+8,18,0)
a=m.M
e= -1
goto d
o:Fn37398(m,c+8,25,0)
a=m.M
e= -1
goto d
p:Fn37398(m,c+8,34,0)
a=m.M
e= -1
goto d
b:H= *_i32(a,uint32(d+4))
i=base.B2i32(H!=0)
goto e
s:d=26754592
goto b
t:d=26754580
goto b
r:d=26754568
goto b
u:Fn37398(m,c+8,16,0)
a=m.M
e= -1
goto d
f: *_i32(a,uint32(g)+16)=f
*_i32(a,uint32(g)+80)=base.I32_wrap_i64(w)&65535
K= *_i32(a,uint32(g))
*_i32(a,uint32(g))=K|1
e=0
goto d
v:u=2
goto w
}
func Fn10590(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,o,p,q,r,s,t,e,u,v,w,f,b,x int32
var c,y,z,A,B,C,d,D,g,E,h,F,G,H,i,j int32
var I int32
var J,K int64
_=G
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+712)
if o!=0{goto f
}
i=0
g:j=i
h:I=m.G0
m.G0=I+32
return j
e:base.Wasm_trap_unreachable()
for{}
f:p= *_i32(a,uint32(l0)+708)
if p==1{goto i
}
j:e= *_i32(a,uint32(l0)+136)
u= *_i32(a,uint32(e)+556)
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32,int32,int32,int32))(m,e,2014,9431854,8434805)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
goto h
k:f=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if f!=1{goto b
}
b= *(*int32)(unsafe.Add(a,_consts[70]))
if b==0{goto b
}
x= *_i32(a,uint32(b))
if x==27{goto b
}
J= *_i64(a,uint32(b)+224)
*_i64(a,uint32(b)+224)=J+1
b:if f==0{goto c
}
c= *_i32(a,uint32(l0)+788)
if c==0{goto c
}
y= *_i32(a,uint32(c))
if y==27{goto c
}
K= *_i64(a,uint32(c)+224)
*_i64(a,uint32(c)+224)=K+1
c:z= *_i32(a,uint32(l0)+864)
A= *_i32(a,uint32(z)+164)
B=m.T0[A].(func(*base.Module,int32)int32)(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d= *_i32(a,uint32(l0)+712)
*_i32(a,uint32(d))=B
D= *_i32(a,uint32(d)+40)
g=m.T0[D].(func(*base.Module,int32,int32)int32)(m,d,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g==0{goto l
}
d: *_i32(a,uint32(l0)+712)=0
i=g
goto g
i:q= *_i32(a,uint32(l0)+704)
r= *_i32(a,uint32(q))
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0+700)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==4{goto k
}
goto j
a:return 0
l:h= *_i32(a,uint32(l0)+712)
F= *_i32(a,uint32(h)+108)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,h,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
goto d
}
func Fn10618(m*base.Module,l0 int32){a:=m.M
var k,l,n,b,c,o,p,q,d,r,s,t,e,u,v,w int32
var f,x,y,g,z,A,h,B,C,i,D,E,j,F,G,H int32
_=p
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
b=int32(*_u8(a,uint32(l0)+868))
c= *_i32(a,uint32(l0)+712)
if c!=0{goto c
}
d:d= *_i32(a,uint32(l0))
if d!=0{goto e
}
f:e= *_i32(a,uint32(l0)+4)
if e!=0{goto g
}
h:f= *_i32(a,uint32(l0)+12)
if f!=0{goto i
}
j:g= *_i32(a,uint32(l0)+32)
if g!=0{goto k
}
l:h= *_i32(a,uint32(l0)+36)
if h!=0{goto m
}
n:i= *_i32(a,uint32(l0)+40)
if i!=0{goto o
}
p:j= *_i32(a,uint32(l0)+128)
if j!=0{goto q
}
r: *_i64(a,uint32(l0)+48)=0
H=m.G0
m.G0=H+32
return
b:base.Wasm_trap_unreachable()
for{}
c:o= *_i32(a,uint32(c)+108)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,c,1)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l0)+712)=0
goto d
}
a:return
e:r= *_i32(a,uint32(d)+8)
s= *_i32(a,uint32(r)+64)
m.T0[s].(func(*base.Module,int32))(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
g:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+124)
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:x= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[x].(func(*base.Module,int32,int32))(m,f,b&1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
goto j
k:z= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[z].(func(*base.Module,int32,int32))(m,g,b&1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
goto l
m:B= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[B].(func(*base.Module,int32,int32))(m,h,b&1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
goto n
o:D= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[D].(func(*base.Module,int32,int32))(m,i,b&1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(l0)+40)=0
goto p
q:F= *(*int32)(unsafe.Add(a,_consts[72]))
m.T0[F].(func(*base.Module,int32))(m,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
goto r
}
func Fn10740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,d,b,j,x,k,y,z,A,e,l,B,C,D int32
var E,F,n,G,H,I,f,o,p,J,q,K,g,h,r,L int32
var N,O,s,t,P,c,i,Q int32
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
d=1
if l0==0{c=d
goto b
}
b= *_i32(a,uint32(l0))
if b==0{c=d
goto b
}
j= *_i32(a,uint32(b))
if j==0{c=d
goto b
}
x= *_i32(a,uint32(b)+24)
if x==0{goto e
}
e= *_i32(a,uint32(b)+88)
l= *_i32(a,uint32(e)+556)
B= *_i32(a,uint32(b)+32)
if uint32(B)<=uint32(l1){goto f
}
E= *_i32(a,uint32(l))
m.T0[E].(func(*base.Module,int32))(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n= *_i32(a,uint32(j)+136)
G= *_i32(a,uint32(n)+556)
H= *_i32(a,uint32(G))
m.T0[H].(func(*base.Module,int32))(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=0
o= *_i32(a,uint32(b)+32)
if o==f{c=f
goto b
}
p= *_i32(a,uint32(b)+48)
if p==0{goto g
}
g=p
h:h=l1*24
r=g+h
L=int32(*_u8(a,uint32(r)+16))
if L==1{goto i
}
s=g
j:t=1
*_i32(a,uint32(h+s)+8)=t
P= *_i32(a,uint32(b)+48)
*_u8(a,uint32(P+h)+16)=uint8(t)
c=f
b:i=c
c:Q=m.G0
m.G0=Q+32
return i
d:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(b)+88)
y= *_i32(a,uint32(k)+556)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32,int32,int32,int32))(m,k,2030,9431854,9052991)
a=m.M
A=m.ExcPending
if A==0{i=1
goto c
}
a:return 0
f:C= *_i32(a,uint32(l)+4)
m.T0[C].(func(*base.Module,int32,int32,int32,int32))(m,e,2034,9431854,8679360)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=1
goto c
g:J= *(*int32)(unsafe.Add(a,_consts[73]))
q=m.T0[J].(func(*base.Module,int32,int32)int32)(m,o,24)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+48)=q
g=q
goto h
i:Fn13803(m,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+48)
s=O
goto j
}
func Fn10808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,n,e,f,b,o,p,q,r,d,s,c,g,t int32
var h,u,v,w,x,i,y,z,A,B,C,D,E,F int32
var G int64
_,_,_=v,y,B
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
n= *_i32(a,uint32(l1))
if l2!=0{goto e
}
e=2
f:f=0
b=Fn11241(m,n+7,9510924,e,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto g
}
if l2==0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[74]))
if d==0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[75]))
c=s+d<<5-32
g=d
h:t=int32(*_u8(a,uint32(c+8)))
if t==0{goto c
}
h= *_i32(a,uint32(c))
u= *_i32(a,uint32(h)+20)
if u!=b{goto c
}
v=28089616
w= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=0
Fn13308(m,28089568,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[76]))=w
Fn38023(m,h)
a=m.M
b:y=28089560
z= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=0
A= *_i32(a,uint32(b)+104)
G= *_i64(a,uint32(A)+8)
B=Fn13312(m,28089512,G)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=z
D= *_i32(a,uint32(b)+104)
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+104)=0
i:F=m.G0
m.G0=F+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:e=2050
goto f
a:return 0
g:p= *_i32(a,uint32(l4)+556)
q= *_i32(a,uint32(p)+4)
m.T0[q].(func(*base.Module,int32,int32,int32,int32))(m,l4,2002,9431854,8844275)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto i
c:i=g-1
if i!=0{c=c-32
g=i
goto h
}
goto b
goto b
}
func Fn11058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,r,s,t,u,c,g,h,v,p,w,C,x,i,j int32
var y,k,l,d,n,z,e,o,D,E,A,F,G,H,B,q int32
var I int32
b= *_i32(a,uint32(l1))
f=int32(*_u8(a,uint32(b)))
r=base.B2i32(f==0)
if f==0{goto c
}
s=l2&255
if f==s{e=b
o=r
goto a
}
t=b
u=f
d:c=t+1
g=u&255
switch g-34{case 0,5:goto e
default:d=c
}
f:n=int32(*_u8(a,uint32(d)))
z=base.B2i32(n==0)
if n==0{e=d
o=z
goto a
}
if n!=s{t=d
u=n
goto d
}
e=d
o=z
a:if o!=0{goto g
}
G=Fn11472(m,b,e-b)
a=m.M
H=m.ExcPending
if H!=0{goto h
}
B=e-1
i:q=B+1
I=int32(*_u8(a,uint32(q)))
if I==l2&255{B=q
goto i
}
*_i32(a,uint32(l1))=q
return G
c:e=b
o=r
goto a
e:h=int32(*_u8(a,uint32(c)))
v=base.B2i32(h==0)
if h==0{k=c
l=v
goto b
}
if h==g{k=c
l=v
goto b
}
p=c
w=h
j:if w&255==92{goto k
}
l:x=1
m:i=x+p
j=int32(*_u8(a,uint32(i)))
y=base.B2i32(j==0)
if j==0{k=i
l=y
goto b
}
if j!=g{p=i
w=j
goto j
}
k=i
l=y
b:d=k+base.B2i32(l==0)
goto f
k:C=int32(*_u8(a,uint32(p)+1))
if C==g{x=2
goto m
}
goto l
g:D=Fn11471(m,b)
a=m.M
E=m.ExcPending
if E==0{A= *_i32(a,uint32(l1))
F=Fn37997(m,A)
a=m.M
*_i32(a,uint32(l1))=F+A
return D
}
h:return 0
}
func Fn11093(m*base.Module,l0 int32)int32{a:=m.M
var v,i,f,w,x,y,b,n,c,z,j,k,g,A,B,C int32
var d,o,D,E,p,F,q,r,s,t,e,h,G,H,I,l int32
var J,K,L,N int32
var u int64
v=int32(*_u8(a,uint32(l0)+16))
if v&2!=0{goto f
}
x=Fn11470(m,1,12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
g:if b==0{goto h
}
n= *_i32(a,uint32(l0)+12)
if n<=0{goto i
}
c=n
j:z=int32(*_u8(a,uint32(l0)+16))
j=int32(uint32(z&2)>>1)
if j!=0{goto k
}
B=Fn11470(m,1,64)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=B
l:if d!=0{goto m
}
n: *_i32(a,uint32(b))=d
E=int32(*_u8(a,uint32(l0)+16))
p=E&2
if d==0{goto o
}
if p!=0{goto p
}
H=Fn11470(m,c,8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=H
q: *_i32(a,uint32(b)+4)=l
if l==0{goto r
}
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(b)+8)=c
return 0
f:i=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
f=Fn38022(m,i)
a=m.M
if f==0{goto b
}
w=int32(*_u8(a,uint32(f-4)))
if w&3==0{goto b
}
if i==0{goto b
}
base.MemoryFill(m,f,int32(0),i)
b:b=f
goto g
a:return 0
h: *_i32(a,uint32(l0)+8)=2
return-1
i:c=64
goto j
k:k=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(64)))
g=Fn38022(m,k)
a=m.M
if g==0{goto c
}
A=int32(*_u8(a,uint32(g-4)))
if A&3==0{goto c
}
if k==0{goto c
}
base.MemoryFill(m,g,int32(0),k)
c:d=g
goto l
m:if c<=0{goto s
}
o=c
t:Fn13253(m,d,o,0,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_u8(a,uint32(d)+56)=uint8(j)
goto n
s:o=64
goto t
o:if p!=0{goto u
}
Fn11415(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
v: *_i32(a,uint32(l0)+8)=2
return-1
u:Fn38023(m,b)
a=m.M
goto v
p:q=8
r=0
if c==r{e=r
goto e
}
u=base.I64_extend_i32_u(c)*base.I64_extend_i32_u(q)
s=base.I32_wrap_i64(u)
if uint32(c|q)<65536{e=s
goto e
}
if base.I32_wrap_i64(int64(uint64(u)>>32))!=0{goto w
}
t=s
x:e=t
e:h=Fn38022(m,e)
a=m.M
if h==0{goto d
}
G=int32(*_u8(a,uint32(h-4)))
if G&3==0{goto d
}
if e==0{goto d
}
base.MemoryFill(m,h,int32(0),e)
d:l=h
goto q
w:t= -1
goto x
r:J= *_i32(a,uint32(b))
Fn11108(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(l0)+16))
if L&2!=0{goto y
}
Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
z: *_i32(a,uint32(l0)+8)=2
return-1
y:Fn38023(m,b)
a=m.M
goto z
}
func Fn11245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,d,b,o,i,p,q,r,s,g,t,j,u,v,w,x int32
var y,z,e,A,B,f,C,k,D,c,E,l,F,G,H,I int32
var h,J,K,L int32
_=K
n=m.G0
d=n-16
m.G0=d
b= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(b))
if uint32(o)<2{goto d
}
i=Fn13279(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+16)=775
*_i32(a,uint32(l0)+8)=i
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{g=i
goto b
}
r= *_i32(a,uint32(b))
*_i32(a,uint32(b))=r-1
s= *_i32(a,uint32(l0)+8)
g=s
b:t=Fn37997(m,l1)
a=m.M
j=Fn13251(m,g,l1,t)
a=m.M
if j==0{goto e
}
e=j
f:A=int32(*_u8(a,uint32(l3)+8))
if A==10{goto g
}
f=l3
h:C=int32(*_u8(a,uint32(f)+9))
if C!=0{goto i
}
j:c= *_i32(a,uint32(e))
E= *_i32(a,uint32(c))
if uint32(E)<2{goto k
}
l=Fn13279(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=l
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{h=l
goto c
}
H= *_i32(a,uint32(c))
*_i32(a,uint32(c))=H-1
I= *_i32(a,uint32(e))
h=I
c:J=Fn37997(m,l2)
a=m.M
K=Fn13293(m,h,l2,J,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
m.G0=d+16
return
d:g=b
goto b
a:return
e:u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=u
w= *_i32(a,uint32(l0)+8)
x=Fn37997(m,l1)
a=m.M
y=Fn13293(m,w,l1,x,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
goto f
g:B= *_i32(a,uint32(l3))
f=B+8
goto h
i:k= *_i32(a,uint32(f))
D= *_i32(a,uint32(k))
*_i32(a,uint32(k))=D+1
goto j
k:h=c
goto c
}
func Fn11297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,l,d,e,n,h,o,p,q,r,i,s,f,t,j int32
var k,c int32
b=0
if b<=l2{c=b
}else{g= *_i32(a,uint32(l0))
l= *_i32(a,uint32(g)+40)
d=l+l1<<5
e= *_i32(a,uint32(d)+8)
if e<0{c=b
}else{n= *_i32(a,uint32(g)+36)
h=n+e*36
o= *_i32(a,uint32(h)+20)
if o!=l1{c=b
}else{p= *_i32(a,uint32(d)+20)
if p!=0{c=b
}else{q= *_i32(a,uint32(d)+12)
r= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(r)+68)
s=base.I32_div_s(l3-i,int32(28))
if q!=s{c=b
}else{f=i+e*28
t=int32(*_u8(a,uint32(f)+24))
switch t-22{case 0,1,2,3,4,5,6,7,8,10,11,12,13,38,51,107,108,109,110,111,129,138,144:j=0
*_i32(a,uint32(f)+12)=j
*_u8(a,uint32(f)+27)=uint8(j)
k= -1
*_i32(a,uint32(h)+20)=k
*_i32(a,uint32(d)+8)=k
c=1
default:c=b
}
}
}
}
}
}
return c
}
func Fn11530(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,c,q,f,g,h,r,e,i,b,j,s,k,l,n,t int32
var o,u,v,w,d int32
var x float64
p=m.G0
c=p-16
m.G0=c
q= *(*int32)(unsafe.Add(a,_consts[59]))
f= *_i32(a,uint32(q)+32)
if f==0{goto d
}
g= *_i32(a,uint32(f)+12)
if g==0{goto d
}
h=0
r= *_i32(a,uint32(g)+4)
if r<h{d=h
goto b
}
d:e=int32(*_u8(a,uint32(l0)+8))
if e==6{goto f
}
if uint32(e)<=2{goto g
}
if e!=3{d=0
goto b
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=1
a: *_i32(a,uint32(l1))=l0
d=1
b:m.G0=c+16
return d
f:i=c+8
b= *_i32(a,uint32(l0))
j=Fn13703(m,b,i,c)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
switch j-4{case 0:k=j
l=i
goto e
case 1:goto h
default:}
d=0
goto b
e: *_i32(a,uint32(l0)+8)=k
x= *_f64(a,uint32(l))
*_f64(a,uint32(l0))=x
n= *_i32(a,uint32(b)+4)
if n&64!=0{goto a
}
t= *_i32(a,uint32(b))
o=t-1
*_i32(a,uint32(b))=o
if o!=0{goto a
}
if n&128!=0{goto i
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
goto a
h:k=5
l=c
goto e
c:return 0
i:Fn38023(m,b)
a=m.M
goto a
g:if e!=1{goto j
}
v=Fn11522(m,8524527,l2)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if v==0{d=0
goto b
}
j: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
goto a
}
func Fn11672(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,q,r,s,c,t,e,i,u,j,v,w,f,k,b,l int32
var x,y,z,A,g,n,h,o,B,p,C int32
d=0
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
c=int32(*_u16(a,uint32(l0)))
if c&128!=0{goto d
}
if c&65535==3{goto e
}
f=int32(uint32(c)>>8)&255
if f==0{goto b
}
k=f&3
if 1024<=uint32(c&65535){goto f
}
n=d
g:h=n<<2+l0+8
o=k
h:m.T0[l1].(func(*base.Module,int32,int32))(m,h,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=o-1
if p!=0{h=h+4
o=p
goto h
}
b:C=m.G0
m.G0=C+32
return
c:base.Wasm_trap_unreachable()
for{}
d:t= *_i32(a,uint32(l0)+8)
if t==0{goto b
}
e=l0+12
i=d
i:m.T0[l1].(func(*base.Module,int32,int32))(m,e,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=i+1
v= *_i32(a,uint32(l0)+8)
if uint32(j)<uint32(v){e=e+4
i=j
goto i
}
goto b
a:return
e:m.T0[l1].(func(*base.Module,int32,int32))(m,l0+16,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:b=l0+20
l=d
j:m.T0[l1].(func(*base.Module,int32,int32))(m,b-12,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.T0[l1].(func(*base.Module,int32,int32))(m,b-8,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.T0[l1].(func(*base.Module,int32,int32))(m,b-4,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.T0[l1].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=l+4
if f&252!=g{b=b+16
l=g
goto j
}
if k==0{goto b
}
n=g
goto g
}
func Fn11720(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,b,e,f,v,g,c,h,i,w,x,j,k,l int32
var n,y,o,z,d,p,A,B,C,D,E int32
var q,F,r int64
_=B
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b))=0
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto h
}
if e==0{goto c
}
c=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto i
}
if h==4{goto j
}
i=1
w=Fn11533(m,c,b+12,b,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto k
}
j=9
k=c
l=i
n=28
l:Fn11503(m,j,l,0,n,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
b:Fn11995(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
e: *(*uint32)(unsafe.Add(a,_consts[78]))=uint32(r)
goto b
m:p= *_i32(a,uint32(d)+16)
if p==0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[79]))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,d+20,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[2]))
if D!=0{goto d
}
goto b
c:F= *_i64(a,uint32(b))
r=F
goto e
f:if d!=0{goto m
}
goto c
k:z= *_i32(a,uint32(b)+12)
d=z
goto f
i:o= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=o
d=o
goto f
h:f=1
Fn11502(m,0,f)
a=m.M
v=m.ExcPending
if v==0{g=0
j=f
k=g
l=0
n=g
goto l
}
a:return
j: *_i32(a,uint32(b)+12)=0
q= *_i64(a,uint32(c))
*_i64(a,uint32(b))=q
r=q
goto e
}
func Fn11758(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,d,u,g,v,w,x,h,y,i,z,A,e,c,B int32
var C,j,D,k,E,l,n,o,F,p,q,r,f,s,G int32
t=m.G0
b=t-16
m.G0=b
d= *_i32(a,uint32(l1))
u=int32(*_u8(a,uint32(l1)+8))
if u==6{e=l1
c=d
goto b
}
*_i32(a,uint32(b))=d
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=g
v= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=v
if g&65280!=0{goto e
}
h=g
f:if h&255==6{goto g
}
i=Fn11532(m,b,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i!=0{e=b
c=i
goto b
}
Fn11508(m,1,4,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
s=b
h:Fn13803(m,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i:m.G0=b+16
return
b:B=int32(*_u8(a,uint32(c)+4))
if B&32==0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[80]))
j= *_i32(a,uint32(c))
if uint32(C)<=uint32(int32(uint32(j-1)>>2)){goto c
}
D= *(*int32)(unsafe.Add(a,_consts[26]))
k= *_i32(a,uint32(D+j))
if k==0{goto c
}
E= *_i32(a,uint32(k)+16)
if E&11==8{goto j
}
l=2
k:f=l
d: *_i32(a,uint32(l0)+8)=f
if e!=b{goto i
}
s=e
goto h
e:w= *_i32(a,uint32(d))
*_i32(a,uint32(d))=w+1
x=int32(*_u8(a,uint32(b)+8))
h=x
goto f
g:y= *_i32(a,uint32(b))
e=b
c=y
goto b
a:return
c:n=2
o=Fn12028(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o==0{f=n
goto d
}
p= *_i32(a,uint32(o)+16)
if p&8==0{f=n
goto d
}
q=3
if p&q!=0{goto l
}
r=q
m:f=r
goto d
j:l=3
goto k
l:r=2
goto m
}
func Fn11826(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,q,f,r,b,h,j,s,k,c,t,l,n,i,o,p int32
var u,v,w,x,y,g,z,A,B,d int32
_,_=x,A
e=0
q=m.G0
f=q-16
m.G0=f
r= *_i32(a,uint32(l1)+8)
if r==e{goto f
}
b=e
h=l1+12
j=e
g:s= *_i32(a,uint32(h))
k= *_i32(a,uint32(s)+8)
c=Fn11825(m,l0,k)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if c==0{goto h
}
l=7
if c&l!=0{goto i
}
n=0
j:if n!=0{g=9024745
goto a
}
i=b|c
o=96
if i&o==o{goto k
}
switch l0{case 0,3:goto e
default:}
d:if b&c==0{goto l
}
v= *_i32(a,uint32(k<<2)+uint32(_consts[81]))
*_i32(a,uint32(f))=v
w= *(*int32)(unsafe.Add(a,_consts[82]))
x=Fn11991(m,w,0,9024666,f)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
d=0
b:m.G0=f+16
return d
f:d=e
goto b
a:z= *(*int32)(unsafe.Add(a,_consts[82]))
A=Fn11970(m,z,g,0)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
d=0
goto b
m:g=9000927
goto a
c:return 0
h:d=0
goto b
i:n=b&l
goto j
e:if b&7168==0{goto d
}
if 1024<=uint32(c){g=9024745
goto a
}
goto d
k:switch l0{case 0:g=8392823
goto a
case 1:goto m
default:goto d
case 3:goto e
}
l:p=j+1
u= *_i32(a,uint32(l1)+8)
if uint32(u)<=uint32(p){d=i
goto b
}
b=i
h=h+4
j=p
goto g
}
func Fn12284(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,b,d,u,c,l,h,G,n,o,f,v,p,w,x,y int32
var q,H,z,A,B,I,e,J,K,L,N,g,O,P,Q,R int32
var C,S,T,U,i int32
var V,D,r,E,s,j,W,X,t,k,Y int64
F=m.G0
b=F-16
m.G0=b
d=l1
f:u=int32(*_u8(a,uint32(d)+8))
if u!=4{goto g
}
V= *_i64(a,uint32(d))
t=V
h: *_i64(a,uint32(b)+8)=t
k=t
i:Q=int32(*_u8(a,uint32(l0)+8))
if Q&4==0{goto e
}
Y=int64(*_u32(a,uint32(l0)+20))
if uint64(Y)<=uint64(k){goto e
}
R= *_i32(a,uint32(l0)+16)
C=R+base.I32_wrap_i64(k)<<4
S=int32(*_u8(a,uint32(C)+8))
if S!=0{i=C
goto c
}
e:T=Fn13305(m,l0,k)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
i=T
c:m.G0=b+16
return i
j:i=0
goto c
k:X= *_i64(a,uint32(b))
t=X
goto h
a:O=Fn13290(m,l0,g)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
i=O
goto c
l:K=Fn12083(m,l0,d,b,l2)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
switch K-4{case 0:goto k
default:goto j
case 2:goto m
}
n:goto l
o:J= *_i32(a,uint32(d))
d=J+8
goto f
p:c= *_i32(a,uint32(d))
l=int32(*_i8(a,uint32(c)+20))
if 57<l{g=c
goto a
}
h= *_i32(a,uint32(c)+16)
if l<=47{goto q
}
r:n=c+20
o=b+8
f=0
v=int32(*_u8(a,uint32(n)))
p=base.B2i32(v==45)
w=n+p
D=int64(*_i8(a,uint32(w)))
if base.B2i32(1<uint32(h))&base.B2i32(D==48)!=0{e=f
goto b
}
if 19<h-p{e=f
goto b
}
r=D-48
*_i64(a,uint32(o))=r
if v==45{goto s
}
x=1
t:if h!=x{goto u
}
j=r
v:I=int32(*_u8(a,uint32(n)))
if I==45{goto w
}
if j<0{e=f
goto b
}
x:e=1
b:if e==0{g=c
goto a
}
W= *_i64(a,uint32(b)+8)
k=W
goto i
g:switch u-6{case 0:goto p
default:goto n
case 4:goto o
}
q:if l!=45{g=c
goto a
}
G=int32(*_u8(a,uint32(c)+21))
if uint32((G-58)&255)<246{g=c
goto a
}
goto r
s:x=2
goto t
u:y=p^ -1+h
E=r
q=w+1
y:H=int32(*_u8(a,uint32(q)))
z=H-48
if 9<uint32(z&255){e=f
goto b
}
s=E*10+base.I64_extend_i32_u(z)&255
*_i64(a,uint32(o))=s
A=1
B=y-A
if B!=0{y=B
E=s
q=q+A
goto y
}
j=s
goto v
w:if j-1<0{e=f
goto b
}
*_i64(a,uint32(o))=0-j
goto x
m:N= *_i32(a,uint32(b))
g=N
goto a
d:return 0
}
func Fn12415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,o,p,h,q,d,r,e,s,t,u,v,b,f,w int32
var x,g,i,y,z,A int32
var B,j,k,l int64
n= *_i32(a,uint32(l1)+4)
c=l0+n
o=int32(*_u8(a,uint32(c)+8))
if o==4{goto c
}
q= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
d=l0+q
r=int32(*_u8(a,uint32(d)+8))
switch r{case 0:goto d
default:b=d
case 10:goto e
}
b:f= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(l1)+12)
g=l0+x
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+8)=i
*_i32(a,uint32(g)+4)=w
*_i32(a,uint32(g))=f
if i&65280!=0{goto f
}
g:Fn13702(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h:A= *_i32(a,uint32(l0))
return A+28
c:B= *_i64(a,uint32(c))
p= *_i32(a,uint32(l1)+12)
h=l0+p
*_i32(a,uint32(h)+8)=4
*_i64(a,uint32(h))=B
j= *_i64(a,uint32(c))
k=j+1
if k<j{goto i
}
l=k
j: *_i64(a,uint32(c))=l
return l1+28
i: *_i32(a,uint32(c)+8)=5
l=4890909195324358656
goto j
d:Fn12084(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+8)=1
b=d
goto b
e:e= *_i32(a,uint32(d))
s= *_i32(a,uint32(e)+24)
if s==0{goto k
}
t= *_i32(a,uint32(l1)+12)
Fn13169(m,e,l0+t,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto h
k:b=e+8
goto b
a:return 0
f:y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=y+1
goto g
}
func Fn12417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,o,p,h,q,d,r,e,s,t,u,v,b,f,w int32
var x,g,i,y,z,A int32
var B,j,k,l int64
n= *_i32(a,uint32(l1)+4)
c=l0+n
o=int32(*_u8(a,uint32(c)+8))
if o==4{goto c
}
q= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
d=l0+q
r=int32(*_u8(a,uint32(d)+8))
switch r{case 0:goto d
default:b=d
case 10:goto e
}
b:f= *_i32(a,uint32(b))
w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(l1)+12)
g=l0+x
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+8)=i
*_i32(a,uint32(g)+4)=w
*_i32(a,uint32(g))=f
if i&65280!=0{goto f
}
g:Fn13704(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h:A= *_i32(a,uint32(l0))
return A+28
c:B= *_i64(a,uint32(c))
p= *_i32(a,uint32(l1)+12)
h=l0+p
*_i32(a,uint32(h)+8)=4
*_i64(a,uint32(h))=B
j= *_i64(a,uint32(c))
k=j-1
if j<=k{goto i
}
l=k
j: *_i64(a,uint32(c))=l
return l1+28
i: *_i32(a,uint32(c)+8)=5
l= -4332462841530417152
goto j
d:Fn12084(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+8)=1
b=d
goto b
e:e= *_i32(a,uint32(d))
s= *_i32(a,uint32(e)+24)
if s==0{goto k
}
t= *_i32(a,uint32(l1)+12)
Fn13169(m,e,l0+t,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto h
k:b=e+8
goto b
a:return 0
f:y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=y+1
goto g
}
func Fn12851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,g,q,b,h,i,r,j,d,k,s,t,e,u int32
var v,c,w,x,y,z,A,B,f,C,D,l,E,F,G,H int32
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
y=int32(*_u8(a,uint32(l1)+27))
if y==0{goto b
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=1
b:G= *_i32(a,uint32(l0))
H=m.G0
m.G0=H+32
return G+28
d:base.Wasm_trap_unreachable()
for{}
g:Fn12845(m,d,k,e,l1,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:f= *_i32(a,uint32(e)+8)
if f==0{goto i
}
D= *_i32(a,uint32(f)+28)
if D&33554431!=0{goto j
}
l=0
k:Fn12419(m,c,l,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
c:Fn12307(m,b,g,l1,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
l:Fn12084(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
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
i:Fn12419(m,c,0,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:l=f
goto k
}
func Fn12919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,n,o,p,q,r,s,t,c,f,u,g,d,h,v int32
var i,e,w,x,y,j int32
var z,k int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(b)+204))
if l&2!=0{goto c
}
Fn13803(m,b+56)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13803(m,b+72)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+12)
s=int32(*_u8(a,uint32(r)+5))
if s&16!=0{goto d
}
d= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(d))
v= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+64)=i
*_i32(a,uint32(b)+60)=v
*_i32(a,uint32(b)+56)=h
if i&65280==0{goto b
}
e=h
e:w= *_i32(a,uint32(e))
*_i32(a,uint32(e))=w+1
b: *_i32(a,uint32(b)+80)=4
z= *_i64(a,uint32(b)+112)
k=z+1
*_i64(a,uint32(b)+72)=k
*_i64(a,uint32(b)+112)=k
x=int32(*_u8(a,uint32(l1)+27))
if x!=0{goto f
}
*_i32(a,uint32(b)+104)=0
g: *_i32(a,uint32(l0))=l1
return 1
c:n=Fn12917(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
a:return 0
d:Fn13870(m,8,8990232,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c))
u= *_i32(a,uint32(c)+4)
g= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=g
*_i32(a,uint32(b)+60)=u
*_i32(a,uint32(b)+56)=f
if g&65280!=0{e=f
goto e
}
goto b
f:y= *_i32(a,uint32(l1)+12)
j=l0+y
*_i32(a,uint32(b)+104)=j
*_i32(a,uint32(j)+8)=1
goto g
}
func Fn12980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,b,f,h,i,o,d,p,q,r,s,t,g,j,u int32
var c,v,k,w,e,x,y,z int32
var A int64
l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1)+8)
b=l0+n
f=int32(*_u8(a,uint32(b)+8))
h= *_i32(a,uint32(l1)+16)
if h&1!=0{goto d
}
if f!=0{goto e
}
if h&2!=0{c=b
goto c
}
*_i32(a,uint32(l0))=l1
Fn12086(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[2]))
if s!=0{goto f
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
g=28089048
j=t
g:if j&255!=10{c=g
goto c
}
u= *_i32(a,uint32(g))
c=u+8
c:v=int32(*_u8(a,uint32(c)+9))
if v==0{e=c
goto b
}
k= *_i32(a,uint32(c))
w= *_i32(a,uint32(k))
*_i32(a,uint32(k))=w+1
e=c
b:x= *_i32(a,uint32(l1)+16)
Fn11815(m,l0+l,x&-4,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return l1+28
f:z= *_i32(a,uint32(l0))
return z
d:switch f{case 0:goto h
default:case 10:goto i
}
j:d=Fn11437(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
A= *_i64(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=A
e=b
goto b
h: *_i32(a,uint32(b)+8)=1
goto j
i:i= *_i32(a,uint32(b))
o= *_i32(a,uint32(i))
*_i32(a,uint32(i))=o+1
e=b
goto b
a:return 0
e:g=b
j=f
goto g
}
func Fn13012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,e,c,o,p,q,r,s,b,t,u,f,v,g,w,x int32
var h,i,y,z,A,j,k,B,l,C,D,d int32
_,_=w,z
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+4)
e=l0+n
c= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(c)+8))
if o==7{goto d
}
Fn13006(m,c,e,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
e:t= *(*int32)(unsafe.Add(a,_consts[2]))
if t!=0{goto f
}
f=int32(*_u8(a,uint32(l1)+27))
if f!=18{goto g
}
if b!=0{goto h
}
w=27830836
x= *(*int32)(unsafe.Add(a,_consts[84]))
h=x-1
*(*int32)(unsafe.Add(a,_consts[84]))=h
i= *_i32(a,uint32(l1)+36)
if h==0{goto i
}
j:y=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if y==1{l=i
goto b
}
d=i
c:return d
d:p= *_i32(a,uint32(c))
q=Fn13005(m,p,e,l0)
a=m.M
r=m.ExcPending
if r==0{b=q
goto e
}
a:return 0
f:u= *_i32(a,uint32(l0))
return u
b:C=Fn12112(m,l0,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto c
k:if b==0{goto l
}
z=27830836
A= *(*int32)(unsafe.Add(a,_consts[84]))
j=A-1
*(*int32)(unsafe.Add(a,_consts[84]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto m
}
n:B=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if B!=1{d=k
goto c
}
l=k
goto b
g:if f==34{goto k
}
v= *_i32(a,uint32(l1)+12)
if b!=0{goto o
}
g=2
p: *_i32(a,uint32(l0+v)+8)=g
return l1+28
o:g=3
goto p
h:return l1+56
i: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
l:return l1+56
m: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn13089(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,o,p,e,q,r,s,b,t,u,v,h,w,x int32
var f,y,i,z,j,A,B,C,D,k,l,E,F,G,n int32
_=C
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto d
}
e=l0+c
q=int32(*_u8(a,uint32(e)+8))
switch q{case 0:goto e
default:b=e
case 10:goto f
}
a:t=int32(*_u8(a,uint32(b)+8))
if t==7{goto g
}
h=0
h:w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x= *_i32(a,uint32(l1)+4)
f=l0+x
y=int32(*_u8(a,uint32(f)+9))
if y==0{goto b
}
i= *_i32(a,uint32(f))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
A= *_i32(a,uint32(f))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b:if h!=0{goto i
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[84]))
k=D-1
*(*int32)(unsafe.Add(a,_consts[84]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:E=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if E==1{goto l
}
n=l
m:return n
d:if g==2{goto n
}
d=l0+c
o=int32(*_u8(a,uint32(d)+8))
if o!=10{b=d
goto a
}
p= *_i32(a,uint32(d))
b=p+8
goto a
n:b=l0+c
goto a
f:s= *_i32(a,uint32(e))
b=s+8
goto a
e:Fn12090(m,c,l0)
a=m.M
r=m.ExcPending
if r==0{b=28089048
goto a
}
c:return 0
g:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+24)
h=base.B2i32(v==0)
goto h
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
l:F=Fn12112(m,l0,l)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n=F
goto m
}
func Fn13090(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,o,p,e,q,r,s,b,t,u,v,h,w,x int32
var f,y,i,z,j,A,B,C,D,k,l,E,F,G,n int32
_=C
c= *_i32(a,uint32(l1)+4)
g=int32(*_u8(a,uint32(l1)+25))
if g&6!=0{goto d
}
e=l0+c
q=int32(*_u8(a,uint32(e)+8))
switch q{case 0:goto e
default:b=e
case 10:goto f
}
a:t=int32(*_u8(a,uint32(b)+8))
if t==7{goto g
}
h=0
h:w=int32(*_u8(a,uint32(l1)+25))
if w&6==0{goto b
}
x= *_i32(a,uint32(l1)+4)
f=l0+x
y=int32(*_u8(a,uint32(f)+9))
if y==0{goto b
}
i= *_i32(a,uint32(f))
z= *_i32(a,uint32(i))
j=z-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
A= *_i32(a,uint32(f))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
b:if h==0{goto i
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[84]))
k=D-1
*(*int32)(unsafe.Add(a,_consts[84]))=k
l= *_i32(a,uint32(l1)+36)
if k==0{goto j
}
k:E=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if E==1{goto l
}
n=l
m:return n
d:if g==2{goto n
}
d=l0+c
o=int32(*_u8(a,uint32(d)+8))
if o!=10{b=d
goto a
}
p= *_i32(a,uint32(d))
b=p+8
goto a
n:b=l0+c
goto a
f:s= *_i32(a,uint32(e))
b=s+8
goto a
e:Fn12090(m,c,l0)
a=m.M
r=m.ExcPending
if r==0{b=28089048
goto a
}
c:return 0
g:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+24)
h=base.B2i32(v==0)
goto h
i:return l1+56
j: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
l:F=Fn12112(m,l0,l)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
n=F
goto m
}
func Fn13356(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,n,o,H,p,I,e,f,q,r,s,c,t,d int32
var u,g,v,J,w,K,L,N,x,O,y,h,z,P,Q,i int32
var R,A,S,j,B,T,C,U,V,k,W,X,Y,D,Z,b int32
var l,aa int32
E=m.G0
F=m.G4
if E-F<65536{goto h
}
G=m.G0
m.G0=G-32
n=1
if l0==l1{b=n
goto b
}
o= *_i32(a,uint32(l0)+16)
if o&8!=0{goto i
}
g= *_i32(a,uint32(l0)+8)
if g==0{goto e
}
if o&131072==0{goto j
}
w=g
k:K=Fn13356(m,w,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{b=n
goto b
}
e:N= *_i32(a,uint32(l0)+312)
if N!=0{goto l
}
f:b=0
b:l=b
g:aa=m.G0
m.G0=aa+32
return l
h:base.Wasm_trap_unreachable()
for{}
i:H=int32(*_u8(a,uint32(l1)+16))
if H&1!=0{goto m
}
s=l0
n:c= *_i32(a,uint32(s)+8)
t=base.B2i32(c==l1)
if c==l1{d=t
goto c
}
if c!=0{s=c
goto n
}
d=t
c:u=d
o:l=u
goto g
m:p= *_i32(a,uint32(l0)+312)
if p==0{goto p
}
I= *_i32(a,uint32(l0)+328)
e=I
f=p-1
q:q= *_i32(a,uint32(e))
r=base.B2i32(q==l1)
if q==l1{d=r
goto c
}
if f!=0{e=e+4
f=f-1
goto q
}
d=r
goto c
p:u=0
goto o
j:v=Fn12027(m,g,0,1152)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if v==0{goto e
}
w=v
goto k
a:return 0
l:x=4
O=int32(*_u8(a,uint32(l0)+18))
if O&x!=0{goto r
}
j=x
B=0
s:T= *_i32(a,uint32(l0)+328)
C=T+j
U= *_i32(a,uint32(C-4))
V= *_i32(a,uint32(C))
k=Fn12027(m,U,V,1152)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if k==0{goto d
}
if l0==k{goto d
}
X=Fn13356(m,k,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto d
}
l=1
goto g
r:y=0
h=y
z=y
t:P= *_i32(a,uint32(l0)+328)
Q= *_i32(a,uint32(P+h))
i=Fn13356(m,Q,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if i!=0{b=i
goto b
}
A=z+1
S= *_i32(a,uint32(l0)+312)
if uint32(A)<uint32(S){h=h+4
z=A
goto t
}
b=i
goto b
d:D=B+1
Z= *_i32(a,uint32(l0)+312)
if uint32(D)<uint32(Z){j=j+8
B=D
goto s
}
goto f
goto f
}
func Fn13388(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,c,w,b,x,d,e,l,f,y,g,z,A,n,B,o int32
var p,q,r,C,s,D,t,E,h,F,i,G,j,H,I,J int32
var u,k,K,L int32
var N int64
_,_=z,H
v=m.G0
c=v-16
m.G0=c
w= *_i32(a,uint32(l2)+8)
if w&33554431==0{goto c
}
N= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(c)+8)=N
b=Fn11832(m,c+8,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(l0))
if e!=0{goto d
}
g=d
e:z=Fn13743(m,l0,g,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= *_i32(a,uint32(l0))
B= *_i32(a,uint32(n)+16)
o=g
p=n
q=B
f:if d!=0{goto g
}
h:C= *_i32(a,uint32(l0))
*_i32(a,uint32(C)+16)=o
s= *_i32(a,uint32(b)+4)
if s&64!=0{goto b
}
D= *_i32(a,uint32(b))
t=D-1
*_i32(a,uint32(b))=t
if t!=0{goto b
}
if s&128!=0{goto i
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:if l3!=0{goto c
}
h= *_i32(a,uint32(l0))
if h==0{goto j
}
F= *_i32(a,uint32(h)+16)
i=F+1
G= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(G){u=h
k=i
goto k
}
j=i
l:H=Fn13743(m,l0,j,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
u=J
k=j
k:K=32
*_u8(a,uint32(u+k+19))=uint8(K)
L= *_i32(a,uint32(l0))
*_i32(a,uint32(L)+16)=k
c:m.G0=c+16
return
a:return
d:l= *_i32(a,uint32(e)+16)
f=l+d
y= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(y){o=f
p=e
q=l
goto f
}
g=f
goto e
g:r=20
base.MemoryCopy(m,p+q+r,b+r,d)
goto h
i:Fn38023(m,b)
a=m.M
goto b
j:j=1
goto l
}
func Fn13390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,j,c,k,e,q,b,r,s,t,f,d,u,v,g int32
var w,h,x,i,y,z,l,A,n int32
_=w
o=l1
p=m.G0
j=16
c=p-j
m.G0=c
*_i32(a,uint32(c)+12)=l4
*_i32(a,uint32(c)+8)=l3
k=8
*(*int32)(unsafe.Add(a,_consts[86]))=c+k
e= -1
q=m.G0
b=q-j
m.G0=b
r=Fn13764(m,l0,b+12,b+k)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{i=e
goto b
}
if 3<=uint32(l2){goto d
}
*(*int32)(unsafe.Add(a,_consts[88]))=l2
*(*int32)(unsafe.Add(a,_consts[89]))=1
f=0
*(*int32)(unsafe.Add(a,_consts[90]))=l0
if l0==f{g=f
goto c
}
d= *_i32(a,uint32(l0)+20)
u=int32(*_u8(a,uint32(d)+4))
if u&64!=0{g=d
goto c
}
v= *_i32(a,uint32(d))
*_i32(a,uint32(d))=v+1
g=d
c: *(*int32)(unsafe.Add(a,_consts[91]))=g
w=28093456
*(*int32)(unsafe.Add(a,_consts[92]))=0
*(*int64)(unsafe.Add(a,_consts[93]))=0
*(*int32)(unsafe.Add(a,_consts[94]))=4
*(*int32)(unsafe.Add(a,_consts[95]))=0
h= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[96]))=h
*(*int32)(unsafe.Add(a,_consts[97]))=h
x= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[98]))=h+x
i=f
b:m.G0=b+16
if i!= -1{goto e
}
n=e
f:m.G0=c+16
return n
a:return 0
d:Fn13870(m,2,8970961,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=e
goto b
e: *(*uint8)(unsafe.Add(a,_consts[87]))=uint8(o)
y=Fn13391(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto g
}
l=0
h:Fn13399(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=l
goto f
g:l= -1
goto h
}
func Fn14099(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,h,i,e,j,p,q,k,f,r,s,g,t,l,n int32
var d int32
var c,u,v,w int64
o=m.G0
b=o-8208
m.G0=b
h=int32(*_u8(a,uint32(l0)))
if h!=47{goto c
}
g=l0
d:t=Fn37997(m,g)
a=m.M
l=m.Gophper.Path_space(m,g,t,b+4112)
a=m.M
if l!=0{goto e
}
c=0
*_i64(a,uint32(l1)+64)=c
*_i64(a,uint32(l1)+88)=c
*_i64(a,uint32(l1)+80)=c
*_i64(a,uint32(l1)+72)=c
*_i64(a,uint32(l1)+56)=c
*_i64(a,uint32(l1)+48)=c
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+32)=c
n= *_i32(a,uint32(b)+uint32(_consts[100]))
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1))=n
u= *_i64(a,uint32(b)+uint32(_consts[101]))
*_i64(a,uint32(l1)+8)=u
v= *_i64(a,uint32(b)+uint32(_consts[102]))
*_i64(a,uint32(l1)+16)=v
w= *_i64(a,uint32(b)+uint32(_consts[103]))
*_i64(a,uint32(l1)+24)=w
*_i32(a,uint32(l1)+68)=255
d=0
a:m.G0=b+8208
return d
c:if h==0{goto f
}
i=b+4112
e= *(*int32)(unsafe.Add(a,_consts[99]))
if i==0{goto g
}
p=Fn37997(m,e)
a=m.M
if 4096<uint32(p+1){goto h
}
q=Fn37991(m,i,e)
a=m.M
k=q
i:f=k
b:if f!=0{goto j
}
k:d= -1
goto a
f: *(*int32)(unsafe.Add(a,_consts[35]))=44
d= -1
goto a
l:g=b+16
goto d
g:j=Fn37993(m,e)
a=m.M
if j!=0{k=j
goto i
}
*(*int32)(unsafe.Add(a,_consts[35]))=48
f=0
goto b
h: *(*int32)(unsafe.Add(a,_consts[35]))=68
f=0
goto b
j: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=b+4112
r=Fn37958(m,b+16,4096,8609615,b)
a=m.M
s=m.ExcPending
if s!=0{goto m
}
if uint32(r)<4096{goto l
}
*(*int32)(unsafe.Add(a,_consts[35]))=37
goto k
m:return 0
e: *(*int32)(unsafe.Add(a,_consts[35]))=l
d= -1
goto a
}
func Fn14137(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,d,e,f,k,l,n,g,h,i,c int32
var o,p,q,r,s,t,u,v,w,x,y,z,A int64
j=m.G0
b=j-112
m.G0=b
switch l1{case 0:goto c
case 1:goto d
case 2:goto e
default:}
*(*int32)(unsafe.Add(a,_consts[35]))=28
a:c= -1
b:m.G0=b+112
return c
c:h=0
i=m.Gophper.Ipc_remove(m,int32(1),l0)
a=m.M
if i==h{c=h
goto b
}
*(*int32)(unsafe.Add(a,_consts[35]))=i
goto a
d:f=0
k= *_i32(a,uint32(l2)+4)
l= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(l2)+20)
g=m.Gophper.Ipc_set(m,int32(1),l0,k,l,n,int64(0))
a=m.M
if g==f{c=f
goto b
}
*(*int32)(unsafe.Add(a,_consts[35]))=g
goto a
e:d=m.Gophper.Ipc_stat(m,int32(1),l0,b)
a=m.M
if d==0{e=0
*_i32(a,uint32(l2)+68)=e
o= *_i64(a,uint32(b)+96)
*_u32(a,uint32(l2)+64)=uint32(o)
p= *_i64(a,uint32(b)+88)
*_u32(a,uint32(l2)+60)=uint32(p)
q= *_i64(a,uint32(b)+80)
*_u32(a,uint32(l2)+56)=uint32(q)
r= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l2)+48)=r
s= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l2)+40)=s
t= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l2)+32)=t
u= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l2)+24)=u
v= *_i64(a,uint32(b)+40)
*_u32(a,uint32(l2)+20)=uint32(v)
w= *_i64(a,uint32(b)+32)
*_u32(a,uint32(l2)+16)=uint32(w)
x= *_i64(a,uint32(b)+24)
*_u32(a,uint32(l2)+12)=uint32(x)
y= *_i64(a,uint32(b)+16)
*_u32(a,uint32(l2)+8)=uint32(y)
z= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l2)+4)=uint32(z)
A= *_i64(a,uint32(b))
*_u32(a,uint32(l2))=uint32(A)
c=e
goto b
}
*(*int32)(unsafe.Add(a,_consts[35]))=d
goto a
}
func Fn14256(m*base.Module){a:=m.M
var h,i,t,e,u,v,j,k,l,n,o,p,f,w,q,b int32
var x,c,r,s,d,y,g,z,A,B,C,D,E,F int32
_,_,_,_=u,w,B,E
h= *(*int32)(unsafe.Add(a,_consts[104]))
i= *(*int32)(unsafe.Add(a,_consts[105]))
if i==500{goto b
}
k=h
l=i
c:n=1
o=l<<4+16
if uint32(o)<=uint32(n){goto d
}
p=o
e:f=Fn38025(m,k,p)
a=m.M
if f!=0{goto f
}
A= *(*int32)(unsafe.Add(a,_consts[108]))
B=Fn37951(m,9722571,24,1,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:t= *_i32(a,uint32(h))
Fn38023(m,t)
a=m.M
e= *(*int32)(unsafe.Add(a,_consts[104]))
base.MemoryCopy(m,e,e+16,int32(7984))
u=28158464
v= *(*int32)(unsafe.Add(a,_consts[105]))
j=v-1
*(*int32)(unsafe.Add(a,_consts[105]))=j
k=e
l=j
goto c
g:D= *(*int32)(unsafe.Add(a,_consts[108]))
E=Fn37951(m,9722571,24,1,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:p=n
goto e
f: *(*int32)(unsafe.Add(a,_consts[104]))=f
w=28158464
q= *(*int32)(unsafe.Add(a,_consts[105]))
b=1
*(*int32)(unsafe.Add(a,_consts[105]))=q+b
x= *(*int32)(unsafe.Add(a,_consts[106]))
c= *(*int32)(unsafe.Add(a,_consts[107]))
r=c+b
if uint32(r)<=uint32(b){goto h
}
s=r
i:d=Fn38022(m,s)
a=m.M
if d==0{goto g
}
if c!=0{goto j
}
k:y=0
*_u8(a,uint32(c+d))=uint8(y)
g=f+q<<4
*_i64(a,uint32(g)+8)=0
z= *(*int32)(unsafe.Add(a,_consts[109]))
*_i32(a,uint32(g)+4)=z
*_i32(a,uint32(g))=d
return
h:s=b
goto i
j:base.MemoryCopy(m,d,x,c)
goto k
a:return
}
func Fn14287(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,c,h,f,p,i,q,r,g,j,k,s,t,u,l int32
var v,n,w,x,y,z,A,d int32
var o,B int64
_=z
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l2+4
c= *_i32(a,uint32(l2))
if l1!=8{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[110]))
if h==0{goto c
}
f=h
e:p= *_i32(a,uint32(f)+4)
if p==l0{goto f
}
i= *_i32(a,uint32(f))
if i!=0{f=i
goto e
}
c: *_i32(a,uint32(b))=c
q=Fn14043(m,l0,l1,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=q
b:m.G0=b- -64
return d
f:o= *_i64(a,uint32(c)+8)
if o<=120{goto g
}
g=0
h:j=int32(*_u16(a,uint32(c)))
if j!=1{goto i
}
*_i32(a,uint32(b)+32)=c
l=Fn14043(m,l0,8,e+-32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l!=0{d=l
goto b
}
n=0
w=Fn14285(m,l0,n)
a=m.M
if w!=0{goto j
}
d:y=2
*_u16(a,uint32(c))=uint16(y)
*_i32(a,uint32(b)+16)=c
z=Fn14043(m,l0,8,e+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=29
k:d= -1
goto b
a:return 0
g:B= *_i64(a,uint32(c)+16)
g=base.B2i32(120<B+o)
goto h
i:k=0
s=Fn14285(m,l0,g|base.B2i32(j==k))
a=m.M
if s==k{goto l
}
*_i32(a,uint32(b)+48)=c
t=Fn14043(m,l0,8,e+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=t
goto b
l: *(*int32)(unsafe.Add(a,_consts[35]))=29
goto k
j:x=Fn14286(m,l0,g)
a=m.M
if x!=0{d=n
goto b
}
goto d
goto d
}
func Fn14380(m*base.Module,l0 int32){a:=m.M
var s,g,e,t,c,h,i,j,u,v,f,k,l,n,o,p int32
var q,r,d int32
var b int64
s= *_i32(a,uint32(l0))
switch s-3{case 0:goto d
default:case 2:goto e
case 3:goto f
case 4:goto g
case 6:goto h
}
a:b=0
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
b:Fn38023(m,d)
a=m.M
goto a
c:r= *_i32(a,uint32(l0)+8)
if r==0{goto a
}
d=r
goto b
h:q= *_i32(a,uint32(l0)+4)
if q==0{goto c
}
Fn38023(m,q)
a=m.M
goto c
g:p= *_i32(a,uint32(l0)+4)
if p==0{goto c
}
Fn38023(m,p)
a=m.M
goto c
f:l= *_i32(a,uint32(l0)+4)
if l!=0{goto i
}
j:n= *_i32(a,uint32(l0)+8)
if n!=0{goto k
}
l:o= *_i32(a,uint32(l0)+12)
if o!=0{d=o
goto b
}
goto a
e:k= *_i32(a,uint32(l0)+4)
if k!=0{d=k
goto b
}
goto a
d:g= *_i32(a,uint32(l0)+4)
if g!=0{goto m
}
n:e= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
if e!=t{goto o
}
f=e
p:if f!=0{d=f
goto b
}
goto a
m:Fn38023(m,g)
a=m.M
goto n
o:c=e
q:h= *_i32(a,uint32(c))
if h!=0{goto r
}
s:i= *_i32(a,uint32(c+4))
if i!=0{goto t
}
u:j=c+8
u= *_i32(a,uint32(l0)+12)
if j!=u{c=j
goto q
}
v= *_i32(a,uint32(l0)+8)
f=v
goto p
r:Fn38023(m,h)
a=m.M
goto s
t:Fn38023(m,i)
a=m.M
goto u
i:Fn38023(m,l)
a=m.M
goto j
k:Fn38023(m,n)
a=m.M
goto l
}
func Fn14538(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,b,y,z,A,j,k,h,B,l,e,n,C,o,p int32
var f,q,D,r,c,i,s,t,u,v,w,x,E,F,G,H int32
d= *_i32(a,uint32(l2)+8)
g= *_i32(a,uint32(l2)+4)
if g!=0{goto g
}
h:if d!=0{goto i
}
j:b= *_i32(a,uint32(l2))
if b==0{goto c
}
y= *_i32(a,uint32(b)+12)
if l2==y{goto k
}
l:z= *_i32(a,uint32(b)+16)
if z!=l2{goto c
}
A= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+16)=A
c:j=0
*_i32(a,uint32(l2)+8)=j
*_i64(a,uint32(l2))=0
if l2==j{goto m
}
k= *_i32(a,uint32(l2)+44)
if k==5{goto n
}
h=base.B2i32(k==7)
d:if h!=0{goto o
}
Fn14607(m,l0,l1,l2,565,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn14716(m,l0,l2)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
e:return
g: *_i32(a,uint32(g)+8)=d
goto h
i: *_i32(a,uint32(d)+4)=g
goto j
k: *_i32(a,uint32(b)+12)=d
goto l
m:h=0
goto d
n:h=1
goto d
o:Fn14607(m,l0,l1,l2,638,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if l0==0{goto a
}
l= *_i32(a,uint32(l0)+12)
if l==0{goto a
}
e=l
p:n= *_i32(a,uint32(e)+28)
if n!=0{goto q
}
r:o= *_i32(a,uint32(e)+8)
if o!=0{e=o
goto p
}
a:c=0
s: *_i32(a,uint32(l2))=c
i= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2)+4)=i
if i!=0{goto t
}
*_i32(a,uint32(c)+12)=l2
u: *_i32(a,uint32(c)+16)=l2
s= *_i32(a,uint32(l2)+28)
t= *_i32(a,uint32(s)+20)
if t==0{goto e
}
u= *_i32(a,uint32(l0)+68)
v= *_i32(a,uint32(s)+16)
if v&1==0{goto v
}
x=8
w: *_i32(a,uint32(x+u))=0
x:E= *_i32(a,uint32(l2)+44)
if E==7{goto e
}
*_i32(a,uint32(u)+72)=l2
m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,l2,0)
a=m.M
F=m.ExcPending
if F==0{return
}
b:return
y:p= *_i32(a,uint32(e)+12)
if p==0{goto a
}
f=p
z:q= *_i32(a,uint32(f)+28)
if q==0{goto f
}
D= *_i32(a,uint32(q))
if D!=46{goto f
}
c=f
goto s
q:C= *_i32(a,uint32(n))
if C==48{goto y
}
goto r
f:r= *_i32(a,uint32(f)+8)
if r!=0{f=r
goto z
}
goto a
t: *_i32(a,uint32(i)+8)=l2
goto u
v:w=16
if v&w!=0{goto x
}
x=w
goto w
}
func Fn14543(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,n,h,i,o,p,q,r,s,d,t,j,k,e,u,v int32
var w,x,b,y,f,z,A,B,C,g,l,D,E int32
c= *_i32(a,uint32(l0)+68)
if l2==0{goto c
}
n= *_i32(a,uint32(l2)+44)
h=base.B2i32(n==4)
d:if h==0{goto a
}
i= *_i32(a,uint32(l2)+36)
o= *_i32(a,uint32(c)+84)
p=int32(*_u8(a,uint32(i+o)))
if p!=32{goto a
}
q= *_i32(a,uint32(l2)+40)
if uint32(q)<=uint32(i){goto a
}
r= *_i32(a,uint32(l1)+28)
s= *_i32(a,uint32(r)+16)
if s&1040!=16{goto b
}
d= *_i32(a,uint32(l1)+4)
if d==0{goto e
}
t= *_i32(a,uint32(d)+44)
j=base.B2i32(t==4)
f:if j!=0{goto g
}
x= *_i32(a,uint32(c)+124)
b=Fn14718(m,x,c)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
f= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=f+1
*_i32(a,uint32(b)+36)=f
z= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+40)=z
A= *_i32(a,uint32(c)+84)
B=32
*_u8(a,uint32(f+A))=uint8(B)
C= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(b)+8)=l1
g= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=g
l= *_i32(a,uint32(b)+4)
if l!=0{goto i
}
j:D= *_i32(a,uint32(g)+12)
if D!=l1{goto b
}
*_i32(a,uint32(g)+12)=b
b:E= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=E+1
a:return
c:h=0
goto d
e:j=0
goto f
g:k= *_i32(a,uint32(c)+84)
e= *_i32(a,uint32(d)+40)
if e!=0{goto k
}
l: *_i32(a,uint32(d)+40)=e+1
v=32
*_u8(a,uint32(e+k))=uint8(v)
m:w= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=w+1
goto b
k:u=int32(*_u8(a,uint32(e+k-1)))
if u==32{goto m
}
goto l
h:return
i: *_i32(a,uint32(l)+8)=b
goto j
}
func Fn14605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,j,A,k,l,B,n,o,C,D,b,E,p,e int32
var F,q,r,s,t,G,u,H,I,f,c,d,J,v,g,h int32
var w,K,L,N,O,i,P int32
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
m.G0=z-32
j= *_i32(a,uint32(l0)+916)
if uint32(j)<=127{goto f
}
k=0
g:if k==0{goto b
}
h:l= *_i32(a,uint32(l0)+916)
if uint32(l)<=127{goto i
}
n=0
j:if n!=0{goto b
}
o= *_i32(a,uint32(l0)+920)
if o!=0{goto k
}
b= -1
l: *_i32(a,uint32(l0)+916)=b
if uint32(b)<=127{goto m
}
p=0
n:if p!=0{goto h
}
b:e= *_i32(a,uint32(l0)+916)
if uint32(e)<=127{goto o
}
q=0
p:if q!=0{goto q
}
N= *_i32(a,uint32(l1)+8)
Fn14612(m,l0,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=0
c:P=m.G0
m.G0=P+32
return i
e:base.Wasm_trap_unreachable()
for{}
f:A= *_i32(a,uint32(j<<2)+uint32(_consts[111]))
k=int32(uint32(A)>>3)&1
goto g
i:B= *_i32(a,uint32(l<<2)+uint32(_consts[111]))
n=int32(uint32(B)>>4)&1
goto j
k:C=Fn14467(m,o)
a=m.M
D=m.ExcPending
if D==0{b=C
goto l
}
a:return 0
m:E= *_i32(a,uint32(b<<2)+uint32(_consts[111]))
p=int32(uint32(E)>>3)&1
goto n
o:F= *_i32(a,uint32(e<<2)+uint32(_consts[111]))
q=F&1
goto p
q:r=e
s=0
r:t= -1
G= *_i32(a,uint32(l0)+916)
if G!=t{goto s
}
c=t
t:d=r+s*10-48
if uint32(c)<=127{goto u
}
v=0
v:if v!=0{r=c
s=d
goto r
}
g= *_i32(a,uint32(l1))
if 103<uint32(g){goto d
}
h=l0+72+g<<2
w= *_i32(a,uint32(l0)+uint32(_consts[112]))
if w!=0{goto w
}
*_i32(a,uint32(h))=d
d:i=1
goto c
s:u= *_i32(a,uint32(l0)+920)
if u!=0{goto x
}
f= -1
y: *_i32(a,uint32(l0)+916)=f
c=f
goto t
x:H=Fn14467(m,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=H
goto y
u:J= *_i32(a,uint32(c<<2)+uint32(_consts[111]))
v=J&1
goto v
w:K= *_i32(a,uint32(h))
*_i32(a,uint32(h))=d
if d==K{goto d
}
m.T0[w].(func(*base.Module,int32,int32))(m,l0,g<<5+24002304)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=1
goto c
}
func Fn14715(m*base.Module,l0 int32){a:=m.M
var b,d,e,c,f,g,p,q,r,s,h,t,u,v,w,i int32
var x,y,z,A,j,B,C,D,k,E,F,G,H,I,J,K int32
var l,L,N,O,P,n,Q,R,S,T,o,U,V,W int32
b= *_i32(a,uint32(l0)+68)
if b!=0{goto e
}
f:return
e:d= *_i32(a,uint32(l0)+68)
if d==0{goto b
}
e= *_i32(a,uint32(d)+120)
if e==0{goto b
}
c=e
g:f= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(l0)+uint32(_consts[113]))
p= *_i32(a,uint32(c))
q= *_i32(a,uint32(g))
r= *_i32(a,uint32(q)+8)
m.T0[r].(func(*base.Module,int32,int32))(m,g,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[113]))
t= *_i32(a,uint32(c)+4)
u= *_i32(a,uint32(h))
v= *_i32(a,uint32(u)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,h,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[113]))
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(i))
z= *_i32(a,uint32(y)+8)
m.T0[z].(func(*base.Module,int32,int32))(m,i,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j= *_i32(a,uint32(l0)+uint32(_consts[113]))
B= *_i32(a,uint32(j))
C= *_i32(a,uint32(B)+8)
m.T0[C].(func(*base.Module,int32,int32))(m,j,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f!=0{c=f
goto g
}
b:k= *_i32(a,uint32(b)+64)
E= *_i32(a,uint32(b)+12)
if E==0{goto h
}
Fn14716(m,l0,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i:G= *_i32(a,uint32(b)+60)
Fn14716(m,l0,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j:I= *_i32(a,uint32(b)+112)
if I!=0{goto c
}
d:l= *_i32(a,uint32(l0)+uint32(_consts[113]))
L= *_i32(a,uint32(b)+104)
N= *_i32(a,uint32(l))
O= *_i32(a,uint32(N)+8)
m.T0[O].(func(*base.Module,int32,int32))(m,l,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n= *_i32(a,uint32(l0)+uint32(_consts[113]))
Q= *_i32(a,uint32(b)+84)
R= *_i32(a,uint32(n))
S= *_i32(a,uint32(R)+8)
m.T0[S].(func(*base.Module,int32,int32))(m,n,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o= *_i32(a,uint32(l0)+uint32(_consts[113]))
U= *_i32(a,uint32(o))
V= *_i32(a,uint32(U)+8)
m.T0[V].(func(*base.Module,int32,int32))(m,o,b)
a=m.M
W=m.ExcPending
if W==0{*_i32(a,uint32(l0)+68)=0
goto f
}
a:return
h:if k!=0{goto i
}
goto j
c:Fn14476(m,l0,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+112)
if K!=0{goto c
}
goto d
goto d
}
func Fn14812(m*base.Module,l0 int32){a:=m.M
var n,o,p,i,k,q,r,d,b,c,f,s,j,l,g,t int32
var u,v int32
var e,h int64
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
m.G0=p-32
i= *_i32(a,uint32(l0)+2460)
if i==0{goto b
}
k= *_i32(a,uint32(l0)+724)
if k!=0{goto g
}
Fn38023(m,i)
a=m.M
b:d=l0+2460
b= *_i32(a,uint32(l0)+2476)
if b==0{goto a
}
c=b+16
f= *_i32(a,uint32(b)+16)
if uint32(f)<=uint32(b){goto h
}
j=1
i:l= *_i32(a,uint32(b)+uint32(_consts[114]))
g= *_i32(a,uint32(b)+uint32(_consts[115]))
*_i32(a,uint32(c)+40)=0
e=0
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
if f!=0{goto j
}
c:if j==0{goto a
}
if g==0{goto d
}
m.T0[g].(func(*base.Module,int32,int32))(m,l,b)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
a: *_i32(a,uint32(d)+32)=0
h=0
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
v=m.G0
m.G0=v+32
return
f:base.Wasm_trap_unreachable()
for{}
g:q= *_i32(a,uint32(l0)+728)
m.T0[k].(func(*base.Module,int32,int32))(m,q,i)
a=m.M
r=m.ExcPending
if r==0{goto b
}
e:return
h:s= *_i32(a,uint32(b)+20)
j=base.B2i32(uint32(s)<=uint32(b))
goto i
d:Fn38023(m,b)
a=m.M
goto a
k:Fn38023(m,f)
a=m.M
if j==0{goto a
}
goto d
j:if g==0{goto k
}
m.T0[g].(func(*base.Module,int32,int32))(m,l,f)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
goto c
goto c
}
func Fn15140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var j,u,k,d,a,l,n,c,o,v,w,p,q,x,y,z int32
var e,f,r,s,t,g,h,i int32
j= *(*int32)(unsafe.Add(b,uint32(l4)))
if 0<j{goto d
}
r=l3
s=l1
e:t=s-l1
g=r
h=t
i=t
b: *(*int32)(unsafe.Add(b,uint32(l2)))=h
*(*int32)(unsafe.Add(b,uint32(l4)))=g-l3
return i
a:g=d
h=a-l1
i= -3
goto b
d:u= *(*int32)(unsafe.Add(b,uint32(l2)))
k=l1+u
d=l3
a=l1
f:l=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
n=base.I32_extend8_s(l)
if 0<=n{goto g
}
c=int32(*(*uint16)(unsafe.Add(b,uint32(l0+l<<1-256))))
if c==0{goto h
}
o=k-a
if uint32(c)<=2047{goto i
}
if o<3{goto a
}
p=63
q=128
x=c&p|q
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(x)
y=int32(uint32(c)>>12)|224
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(y)
z=int32(uint32(c)>>6)&p|q
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(z)
e=a+3
c:f=d+1
if uint32(f)<uint32(l3+j){d=f
a=e
goto f
}
r=f
s=e
goto e
g:if uint32(k)<=uint32(a){goto a
}
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(n)
e=a+1
goto c
h:g=d
h=a-l1
i= -2
goto b
i:if o<2{goto a
}
v=c&63|128
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(v)
w=int32(uint32(c)>>6)|192
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(w)
e=a+2
goto c
}
func Fn15287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,C,h,b,D,E,q,j,r,k,l,F,G,s,H,t int32
var u,v,w,I,e,n,J,o,K,L,c,x,N,O,d,P int32
var y,Q,R,S,T,z,U,V,W,A,X,B,i,p,Y,f int32
g=0
C=m.G0
h=C-16
m.G0=h
if l0!=0{goto f
}
g:Fn15129(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=115
b:m.G0=h+16
return f
h:E= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=E|1
q=0
if l1==q{e=q
goto d
}
j= *_i32(a,uint32(l1))
r=9370927
if j!=r{goto i
}
j:v=0
k:w=v
l:if w!=0{e=l1
goto d
}
Fn15129(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=0
d:n= *_i32(a,uint32(b)+12)
if e==n{f=g
goto b
}
if n!=0{goto m
}
o=Fn15070(m,6000)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o==0{goto n
}
*_i32(a,uint32(b)+12)=e
c= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=o
*_i32(a,uint32(b)+20)=c
x= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l0)+20)
if uint32(x)<uint32(N){goto o
}
B=g
i=o
p:if i==0{goto e
}
if l0==0{goto e
}
p= *_i32(a,uint32(i))
*_i32(a,uint32(l0)+16)=p
*_i32(a,uint32(l0)+12)=p
Y= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+20)=p+Y
e:f=B
goto b
f:b= *_i32(a,uint32(l0))
if b!=0{goto h
}
goto g
a:return 0
i:if j==0{goto q
}
k=j
l=r
r:F=int32(*_u8(a,uint32(k)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[116])))
s=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[116])))
t=G-H
if t!=0{v=t
goto k
}
u=1
if s!=0{k=k+u
l=l+u
goto r
}
goto j
q:w= -1
goto l
m:Fn15129(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+12)=e
f=g
goto b
n:Fn15129(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=2
goto b
o:O= *_i32(a,uint32(l0)+16)
d=O-x
if c==0{goto c
}
if d==0{goto c
}
P= *_i32(a,uint32(c)+20)
if P&3!=0{goto c
}
y= *_i32(a,uint32(c)+8)
if uint32(y)<uint32(d){goto c
}
*_i32(a,uint32(c)+8)=y-d
Q= *_i32(a,uint32(c))
*_i32(a,uint32(c))=Q+d
R= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=R-d
c: *_i32(a,uint32(b)+32)=d
S= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=S+d
T= *_i32(a,uint32(l0)+52)
if T&64!=0{goto s
}
z=4000
t: *_i32(a,uint32(h)+12)=z
U=Fn15126(m,b,h+12,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto u
}
A=g
v:X= *_i32(a,uint32(b)+16)
B=A
i=X
goto p
s:z= -1
goto t
u:W= *_i32(a,uint32(b)+28)
A=W
goto v
}
func Fn15320(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,z,A,B,b,h,i,j,C,d,k,l,n,o,p,q int32
var r,s,D,E,F,f,G,e,t,H,u,v,w,x,I,y int32
var J,K,L,N,O,P,Q,R,S,c int32
g=0
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
b=B-16
m.G0=b
h=0
*_i32(a,uint32(b)+12)=h
if l0==h{c=g
goto b
}
if l2!=0{goto d
}
y=g
e:J=Fn15294(m,l0,y,l1,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
N= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[N].(func(*base.Module,int32))(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=J
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
f:Fn15278(m,l0,114,8842399)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+12)
R= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[R].(func(*base.Module,int32))(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=0
goto b
d:i= *_i32(a,uint32(l0)+36)
if i!=0{goto g
}
h:C= *_i32(a,uint32(l0)+180)
d=C
i:if l2==0{goto j
}
k=Fn37997(m,l2)
a=m.M
l=0
if l<k{goto k
}
n=l
l:o=n
m:if o<=2000{goto n
}
o:Fn15278(m,l0,114,8842399)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto b
g:j= *_i32(a,uint32(i)+4)
if j!=0{d=j
goto i
}
goto h
p:E=Fn15467(m,l2,d,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto q
}
if f==0{goto r
}
u=Fn37997(m,f)
a=m.M
v=0
if v<u{goto s
}
w=v
t:x=w
u:if 2000<x{goto f
}
I= *_i32(a,uint32(b)+12)
y=I
goto e
j:o=0
goto m
k:n=k
goto l
n:if d==0{goto v
}
p=Fn37997(m,d)
a=m.M
q=0
if q<p{goto w
}
r=q
x:s=r
y:if s<2001{goto p
}
goto o
v:s=0
goto y
w:r=p
goto x
a:return 0
q:if E<0{goto z
}
*_i32(a,uint32(b))=l2
e=0
t=1
Fn15275(m,l0,t,91,t,l2,e,e,e,9741202,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=e
goto b
z:Fn15273(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=0
goto b
r:x=0
goto u
s:w=u
goto t
}
func Fn15591(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,l,n,b,q,h,r,s,e,t,i,u,v,j,o int32
var f,p,w,g,x,y,d int32
c=0
if l2<c{goto d
}
b=l2
e:if l0!=0{goto f
}
if l1!=0{goto g
}
return 0
a:return d
h:j=Fn37997(m,l0)
a=m.M
if b^2147483647<j{d=c
goto a
}
o=0
if o<j{goto i
}
f=o
j:p=f+b
w= *(*int32)(unsafe.Add(a,_consts[117]))
g=m.T0[w].(func(*base.Module,int32)int32)(m,p+1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if g==0{d=c
goto a
}
if f!=0{goto k
}
l:if b!=0{goto m
}
n:y=0
*_u8(a,uint32(g+p))=uint8(y)
d=g
goto a
c:e=Fn37997(m,l0)
a=m.M
if e<0{d=c
goto a
}
t= *(*int32)(unsafe.Add(a,_consts[117]))
i=m.T0[t].(func(*base.Module,int32)int32)(m,e+1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if i==0{d=c
goto a
}
if e!=0{goto o
}
p:v=0
*_u8(a,uint32(i+e))=uint8(v)
return i
f:if l1==0{goto c
}
if b!=0{goto h
}
goto c
g:q= *(*int32)(unsafe.Add(a,_consts[117]))
h=m.T0[q].(func(*base.Module,int32)int32)(m,b+1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if h==0{d=c
goto a
}
if b!=0{goto q
}
r:s=0
*_u8(a,uint32(h+b))=uint8(s)
return h
s:if l0!=0{goto c
}
return 0
d:if l1==0{goto s
}
k=Fn37997(m,l1)
a=m.M
l=0
if l<k{goto t
}
n=l
u:b=n
goto e
t:n=k
goto u
b:return 0
q:base.MemoryCopy(m,h,l1,b)
goto r
o:base.MemoryCopy(m,i,l0,e)
goto p
i:f=j
goto j
k:base.MemoryCopy(m,g,l0,f)
goto l
m:base.MemoryCopy(m,f+g,l1,b)
goto n
}
func Fn15614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,b,h,d,t,u,v,w,i,j,k,l,n,o int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,p int32
var N,O,e,P,f,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var c,ab,g int32
_,_,_,_,_,_,_=v,A,D,H,K,U,Z
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
b=s-16
m.G0=b
if l1!=0{goto f
}
h=0
g:if h==0{goto h
}
u= *_i32(a,uint32(l1)+16)
v=Fn15573(m,u,9718121)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(l0)+36)
if i==0{goto b
}
j= *_i32(a,uint32(i)+12)
if j==0{goto i
}
k=Fn37997(m,j)
a=m.M
l=0
if l<k{goto j
}
n=l
k:o=n
l:if o<=0{goto b
}
x= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(l0)+36)
z= *_i32(a,uint32(y)+12)
A=Fn15573(m,x,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l1)+16)
D=Fn15573(m,C,9362624)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F= *_i32(a,uint32(l1)+16)
G= *_i32(a,uint32(l0)+8)
H=Fn15573(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l1)+16)
K=Fn15573(m,J,9597001)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p=1
N= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l0)+12)
e=Fn15371(m,N,O,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e!=0{goto m
}
c:Y= *_i32(a,uint32(l1)+16)
Z=Fn15573(m,Y,9599225)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=p
d:m.G0=b+16
return g
e:base.Wasm_trap_unreachable()
for{}
f:h=l0
goto g
h:d=0
*_i32(a,uint32(b))=d
Fn15604(m,l1,d,115,d,9726295,b)
a=m.M
t=m.ExcPending
if t==0{g=0
goto d
}
a:return 0
i:o=0
goto l
j:n=k
goto k
n: *_i32(a,uint32(l1)+40)=2
c=0
Fn15147(m,c,c,c,21,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g=0
goto d
m:f=Fn15611(m,e,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[R].(func(*base.Module,int32))(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if f==0{goto n
}
T= *_i32(a,uint32(l1)+16)
U=Fn15573(m,T,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[W].(func(*base.Module,int32))(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
goto c
}
func Fn15650(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,d,b,f,o,p,g,q,h,i,r,j,s,t,k,u int32
var v,e,w,l,x,c int32
n=m.G0
d=n-16
m.G0=d
b=int32(*_u8(a,uint32(l1)))
if uint32(b)<194{goto a
}
if uint32(b)<=223{goto c
}
if uint32(b)<=239{goto d
}
i=4
if uint32(l2)<uint32(i){goto a
}
r=int32(*_u8(a,uint32(l1)+1))
j=r<<16
if uint32(j|b<<24+191889408)<4227858432{goto a
}
s=int32(*_u8(a,uint32(l1)+3))
t=int32(*_u8(a,uint32(l1)+2))
if(s|t<<8|j)&12632256==8421504{c=i
goto b
}
a:k= -1
u= *_i32(a,uint32(l0)+36)
v=int32(*_u8(a,uint32(u)+52))
if v&32!=0{c=k
goto b
}
*_i64(a,uint32(d))=0
e=0
Fn15275(m,l0,5,81,2,e,e,e,e,9756732,d)
a=m.M
w=m.ExcPending
if w!=0{goto e
}
l= *_i32(a,uint32(l0)+36)
x= *_i32(a,uint32(l)+52)
*_i32(a,uint32(l)+52)=x|32
c=k
b:m.G0=d+16
return c
c:f=2
if uint32(l2)<uint32(f){goto a
}
o=int32(*_i8(a,uint32(l1)+1))
if-64<=o{goto a
}
c=f
goto b
d:if uint32(l2)<3{goto a
}
p=int32(*_u8(a,uint32(l1)+1))
g=p<<8
q=int32(*_u8(a,uint32(l1)+2))
if(g|q)&49344!=32896{goto a
}
h=(g|b<<16)&991232
if h==0{goto a
}
if h==860160{goto a
}
c=3
goto b
e:return 0
}
func Fn15790(m*base.Module,l0 int32){a:=m.M
var t,u,v,e,w,f,x,g,c,h,y,i,b,j,k,z int32
var A,l,B,n,C,D,E,o,F,p,d,q,G,H,I,r int32
var J,K,s,L,N,O,P,Q int32
t=m.G0
u=m.G4
if t-u<65536{goto b
}
v=m.G0
m.G0=v-32
if l0!=0{goto c
}
d:Q=m.G0
m.G0=Q+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0)+4)
if e!=0{goto e
}
f:f= *_i32(a,uint32(l0)+8)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+24)
if g!=0{goto i
}
j:i= *_i32(a,uint32(l0)+28)
if i!=0{goto k
}
l:o= *_i32(a,uint32(l0)+36)
if o!=0{goto m
}
n:O= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[O].(func(*base.Module,int32))(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
e:Fn15791(m,e)
a=m.M
w=m.ExcPending
if w==0{goto f
}
a:return
g:Fn15366(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto h
i:c=g
o:h= *_i32(a,uint32(c))
Fn15792(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h!=0{c=h
goto o
}
goto j
k:b=i
p:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(b)+4)
if k!=0{goto q
}
r:l= *_i32(a,uint32(b)+8)
if l!=0{goto s
}
t:n= *_i32(a,uint32(b)+16)
if n!=0{goto u
}
v:D= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if j!=0{b=j
goto p
}
goto l
q:z= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[z].(func(*base.Module,int32))(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto r
s:Fn15366(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto t
u:Fn15790(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto v
m:F= *_i32(a,uint32(l0)+32)
if 0<F{goto w
}
s=o
x:L= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[L].(func(*base.Module,int32))(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto n
w:p=0
d=p
q=p
y:G= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(G+d))
Fn15793(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=q+1
J= *_i32(a,uint32(l0)+32)
if r<J{d=d+4
q=r
goto y
}
K= *_i32(a,uint32(l0)+36)
s=K
goto x
}
func Fn15937(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,g,v,h,w,x,i,y,z,A,B,C,d,c int32
var e,D,E,F,j,G,H,I,k,l,J,K,L,f,b,n int32
var N,O,P,Q,R,S,o,p,T,q,U,V,W,X,r,Y int32
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+48)
if g&256!=0{goto a
}
*_i32(a,uint32(l0)+48)=g|256
v= *_i32(a,uint32(l0)+28)
if v!=0{goto c
}
h= *_i32(a,uint32(l0)+56)
if h==0{goto c
}
w= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l0)+60)
i=Fn15938(m,w,h,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if i==0{goto g
}
*_i32(a,uint32(l0)+28)=i
c:d= *_i32(a,uint32(l0)+64)
if d!=0{goto h
}
i:Q= *_i32(a,uint32(l0)+28)
q=Q
j:if q!=0{goto a
}
U= *_i32(a,uint32(l0)+56)
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+64)
if V!=0{goto a
}
W=Fn16054(m,45)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
r=W
k: *_i32(a,uint32(l0)+28)=r
a:Y=m.G0
m.G0=Y+32
return
f:base.Wasm_trap_unreachable()
for{}
b:return
g:z= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(l0)+56)
B= *_i32(a,uint32(l0)+60)
Fn15939(m,l1,l0,z,8922776,A,B,1,8719248)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto c
l:Fn15937(m,b,l1)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l0)+80)=b
S= *_i32(a,uint32(l0)+28)
if S!=0{goto a
}
o= *_i32(a,uint32(b)+28)
if o!=0{r=o
goto k
}
p=Fn16054(m,45)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(l0)+28)=p
q=p
goto j
h:c= *_i32(a,uint32(l1)+36)
e= *_i32(a,uint32(l0)+68)
if c==0{goto m
}
if d==0{goto n
}
D= *_i32(a,uint32(c)+4)
E=Fn15581(m,e,D)
a=m.M
if E!=0{goto o
}
p:G= *_i32(a,uint32(c)+48)
H=Fn15184(m,G)
a=m.M
if H<2{goto q
}
I= *_i32(a,uint32(c)+48)
if e!=0{goto r
}
k=9582942
s:l=Fn15177(m,I,k)
a=m.M
if l==0{f=0
goto e
}
J= *_i32(a,uint32(l)+52)
K= *_i32(a,uint32(J)+40)
L=Fn15177(m,K,d)
a=m.M
f=L
e:b=f
d:if b!=0{goto l
}
n=0
N= *_i32(a,uint32(l0)+64)
O= *_i32(a,uint32(l0)+68)
Fn15939(m,l1,l0,n,8687714,N,O,14,n)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto i
m:b=0
goto d
n:b=0
goto d
o:F= *_i32(a,uint32(c)+40)
j=Fn15177(m,F,d)
a=m.M
if j!=0{f=j
goto e
}
goto p
q:b=0
goto d
r:k=e
goto s
}
func Fn16130(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,h,i,e,y,f,j,z,A,B int32
var C,D,E,F,k,l,c,n,d,G,o,p,g,q,r,H int32
var I,J,K,L,N,O,P int32
_,_,_,_,_=w,B,E,K,O
s=m.G0
b=s-80
m.G0=b
t= *_i32(a,uint32(l0)+124)
if t==0{goto a
}
if l1==0{goto f
}
if l1==0{goto g
}
h=1
i=0
e=Fn15204(m,l1,-1,i)
a=m.M
if e==i{f=h
goto c
}
if l1==e{f=h
goto c
}
y=int32(*_u8(a,uint32(e)))
f=base.B2i32(y&255!=0)
c:j=f
h:if j!=0{goto i
}
j:k= *_i32(a,uint32(l0)+120)
if k==0{goto a
}
l= -1
if l1==0{g=l
goto d
}
c=k
k:if c==0{g=l
goto d
}
n= *_i32(a,uint32(c)+16)
if n!=0{goto l
}
m:p= *_i32(a,uint32(c)+20)
if p!=0{c=p
goto k
}
g=0
d:q=g
n:if q!=0{goto a
}
r= *_i32(a,uint32(l0)+112)
if r!=0{goto o
}
e:I= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=I+1
J= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=5035
K=Fn37939(m,J,9614525,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=l1
O=Fn37939(m,N,9563418,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
a:m.G0=b+80
return
f:u= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=u+1
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=9259887
*_i32(a,uint32(b))=5015
w=Fn37939(m,v,8631356,b)
a=m.M
x=m.ExcPending
if x==0{goto a
}
b:return
g:j= -1
goto h
i:z= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=z+1
A= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=5034
B=Fn37939(m,A,9614525,b- -64)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=l1
E=Fn37939(m,D,9569117,b+48)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto j
l:d=n
p:if uint32(l1)<uint32(d+20){goto q
}
G= *_i32(a,uint32(d)+4)
if!(uint32(G)<uint32(l1)){q=1
goto n
}
q:o= *_i32(a,uint32(d))
if o!=0{d=o
goto p
}
goto m
o:H=int32(*_u8(a,uint32(r)+89))
if H&18!=0{goto a
}
goto e
goto e
}
func Fn16187(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,o,j,k,p,e,q,r,s,f,t,u,v,b int32
var w,l,n,x,y,z,g,A,B,C int32
var d int64
h=0
i= *_i32(a,uint32(l0)+12)
if i==h{goto b
}
c= *_i32(a,uint32(i)+200)
if c==0{goto b
}
o= *_i32(a,uint32(c)+4)
if o==0{goto b
}
if l1!=0{goto d
}
j=9844351
e:k=Fn15578(m,j)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if k==0{goto f
}
f= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f))=4
t= *_i32(a,uint32(f)+24)
*_i32(a,uint32(c)+4)=t
u= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=u-1
*_i32(a,uint32(f)+24)=k
return f
b:v= *(*int32)(unsafe.Add(a,_consts[117]))
b=m.T0[v].(func(*base.Module,int32)int32)(m,48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b!=0{goto g
}
h: *_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g!=0{goto i
}
c:return h
d:j=l1
goto e
a:return 0
f: *_i32(a,uint32(l0)+8)=15
e= *_i32(a,uint32(l0)+12)
if e==0{goto j
}
q= *_i32(a,uint32(e)+132)
r= *_i32(a,uint32(e)+128)
Fn15147(m,q,0,r,12,e+136)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
j:return 0
g:d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b))=4
if l1!=0{goto k
}
l=9844351
l:n=Fn15578(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+24)=n
if n!=0{goto m
}
y= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto h
k:l=l1
goto l
m:return b
i:A= *_i32(a,uint32(g)+132)
B= *_i32(a,uint32(g)+128)
Fn15147(m,A,0,B,12,g+136)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn16751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,b,s,t,e,h,u,v,i,j,k,l,c,f,n,o int32
var p,q,r,w,x,y,z,A,B,C,d int32
g=1
b=l3+l1*28
s= *_i32(a,uint32(b)+12)
if s==0{d=g
goto a
}
t= *_i32(a,uint32(b)+16)
if t!=0{d=g
goto a
}
*_i32(a,uint32(b)+16)=1
if 30<uint32(l1){goto c
}
e=l2&2048
h= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(h)+116)
v= *_i32(a,uint32(u)+40)
i=v&8
if e|i==0{goto f
}
k=int32(uint32(e)>>11)
l=0
if base.B2i32(i==l)&base.B2i32(e!=l)!=0{c=k
goto b
}
if int32(base.Ui32(int32(1049100287))>>(uint(l1)%32))&1!=0{c=k
goto b
}
return 1
a:return d
c:y= *_i32(a,uint32(b)+20)
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(b)+8)
B=Fn16841(m,l0,l2,y,z,A,l4,l5)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
d=B
goto a
b:if c==0{goto e
}
if int32(base.Ui32(int32(8399193))>>(uint(l1)%32))&1==0{goto e
}
return 1
f:j= *_i32(a,uint32(h))
c=base.B2i32(771<j)&base.B2i32(j!=65536)
goto b
e:f=1
n=int32(base.Ui32(int32(546275327))>>(uint(l1)%32))
if(n|int32(uint32(l2)>>7)|c)&f==0{d=f
goto a
}
o= *_i32(a,uint32(l0)+60)
p=0
if c|base.B2i32(o==p)|n&1==p{d=f
goto a
}
if o!=0{goto g
}
q=20
h:r= *_i32(a,uint32(l1*36+24122912+q))
if r==0{goto c
}
w=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l4,l5)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
return w
g:q=16
goto h
d:return 0
}
func Fn16969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,p,q,r,s,g,t,u,v,k,c,e,w,x,y int32
var b,h,z,A,B,C,D,l,E,n,F,G,H,I,i,J int32
var K,L,j,N,f int32
o=m.G0
d=o-16
m.G0=d
p=Fn18859(m,l2,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto f
}
if l1==0{goto c
}
u=int32(*_u8(a,uint32(l0)+2009))
if u&2!=0{goto c
}
if l1==0{goto g
}
v= *_i32(a,uint32(l1))
k=v
h:if k<=0{goto c
}
c=0
i:e=0
if l1==e{b=e
goto d
}
if c<0{b=e
goto d
}
w= *_i32(a,uint32(l1))
if w<=c{b=e
goto d
}
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(x+c<<2))
b=y
d:if b==0{goto b
}
h=Fn19981(m,b,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h<0{goto b
}
A=Fn18857(m,l2,h,d+12,2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
C=Fn19981(m,b,d+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=h{goto b
}
l=c+1
if l1==0{goto j
}
E= *_i32(a,uint32(l1))
n=E
k:if l<n{c=l
goto i
}
c:F=Fn18860(m,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{f=1
goto e
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9133899,2783,8590866)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=i
e:m.G0=d+16
return f
a:return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133899,2759,8590866)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn16899(m,l0,80,786691,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=g
goto e
b:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9133899,2776,8590866)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=j
goto e
g:k= -1
goto h
j:n= -1
goto k
}
func Fn17019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,J,K,d,b,e,L,p,N,q,O,r,P,s,Q,t int32
var R,u,S,v,w,f,x,y,z,A,B,l,n,C,D,E int32
var F,G,i,j,g,c,h,k,T,H,U,o int32
I=m.G0
J=m.G4
if I-J<65536{goto f
}
K=m.G0
d=K-16
m.G0=d
if l1!=0{goto g
}
h:o=1
e:m.G0=d+16
return o
f:base.Wasm_trap_unreachable()
for{}
g:b=l0
e=l1
i:switch l2-4097{case 0:goto j
case 1:goto k
default:case 3:goto l
}
if e<=0{goto m
}
w=int32(*_i8(a,uint32(b)))
f=w&255
if 0<=w{i=f
j=1
goto c
}
if f&224==192{goto n
}
if f&240==224{goto o
}
if f&248!=240{goto p
}
if uint32(e)<4{goto q
}
n= -3
C=int32(*_u8(a,uint32(b)+1))
if C&192!=128{g=n
goto b
}
D=int32(*_i8(a,uint32(b)+2))
if-65<D{g=n
goto b
}
E=int32(*_i8(a,uint32(b)+3))
if-65<E{g=n
goto b
}
F=C<<12&258048|f<<18&1835008
if uint32(F-1114112)<4293918720{goto r
}
G=63
i=E&G|D&G<<6|F
j=4
c: *_i32(a,uint32(d+12))=i
g=j
b:c=g
a:if c<0{goto s
}
h=e-c
k=b+c
d:if l3!=0{goto t
}
u:if h!=0{b=k
e=h
goto i
}
goto h
l:P=int32(*_u8(a,uint32(b)))
s=P<<24
*_i32(a,uint32(d)+12)=s
Q=int32(*_u8(a,uint32(b)+1))
t=Q<<16|s
*_i32(a,uint32(d)+12)=t
R=int32(*_u8(a,uint32(b)+2))
u=R<<8|t
*_i32(a,uint32(d)+12)=u
S=int32(*_u8(a,uint32(b)+3))
*_i32(a,uint32(d)+12)=u|S
v=4
h=e-v
k=b+v
goto d
k:N=int32(*_u8(a,uint32(b)))
q=N<<8
*_i32(a,uint32(d)+12)=q
O=int32(*_u8(a,uint32(b)+1))
*_i32(a,uint32(d)+12)=q|O
r=2
h=e-r
k=b+r
goto d
j:L=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(d)+12)=L
p=1
h=e-p
k=b+p
goto d
m:c=0
goto a
n:if e==1{goto v
}
x=int32(*_u8(a,uint32(b)+1))
if x&192!=128{goto w
}
y=f<<6&1984
if uint32(y)<128{goto x
}
i=x&63|y
j=2
goto c
v:c= -1
goto a
w:c= -3
goto a
x:c= -4
goto a
o:if uint32(e)<3{goto y
}
z= -3
A=int32(*_u8(a,uint32(b)+1))
if A&192!=128{g=z
goto b
}
B=int32(*_i8(a,uint32(b)+2))
if-65<B{g=z
goto b
}
l=A<<6&4032|f<<12&61440
if uint32(l)<2048{goto z
}
if l&63488!=55296{goto A
}
c= -2
goto a
y:c= -1
goto a
z:c= -4
goto a
A:i=l|B&63
j=3
goto c
p:c= -2
goto a
q:c= -1
goto a
r:c= -4
goto a
s:o= -1
goto e
t:T= *_i32(a,uint32(d)+12)
H=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,T,l4)
a=m.M
U=m.ExcPending
if U!=0{goto B
}
if H<=0{o=H
goto e
}
goto u
B:return 0
}
func Fn17103(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,i,o,j,p,q,r,k,s,t,u,l,f,v,g int32
var b,n,w,c,x,y,z,h int32
d=0
if l1==d{h=d
goto b
}
e= *_i32(a,uint32(l1)+16)
if e==0{goto c
}
if l2!=0{goto e
}
j= *_i32(a,uint32(e)+8)
if j==0{goto c
}
p=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return p
b:return h
c:r=int32(*_u8(a,uint32(l1)))
if r==5{g= -1
goto f
}
k= *_i32(a,uint32(l1)+4)
switch k+4{case 0:goto g
default:g=k
case 5:goto h
case 9:goto i
case 10:goto j
}
f:if l2!=0{goto k
}
n=Fn17054(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0))=n
c=n
l:x=int32(*_u8(a,uint32(l1)))
if x!=5{goto d
}
if c==0{goto d
}
y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=y|64
d:z= *_i32(a,uint32(l0))
h=base.B2i32(z!=0)
goto b
e:i= *_i32(a,uint32(e)+16)
if i==0{goto c
}
m.T0[i].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return 1
}
a:return 0
g:f=Fn18826(m,8,9119649,299)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{h=d
goto b
}
*_i64(a,uint32(f))=4294967295
*_i32(a,uint32(l0))=f
goto d
i:l=1
*_i32(a,uint32(l0))=l
return l
h:u= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0))=u
return 1
j:s=Fn19055(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0))=s
return 1
k:b= *_i32(a,uint32(l0))
*_i64(a,uint32(b))=0
*_i64(a,uint32(b)+8)=549755813888
*_i32(a,uint32(b)+4)=g
c=b
goto l
}
func Fn17135(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,d,r,s,c,t,u,f,i,v,w,x,y,z,j,k int32
var A,B,C,D,g,E,l,F,G,n,e,H,o,p,I,J int32
var h,K,b int32
q=m.G0
d=q-16
m.G0=d
r=int32(*_u8(a,uint32(l1)+1))
if r&3==0{b=l1
goto b
}
s= *_i32(a,uint32(l1)+16)
c=m.T0[s].(func(*base.Module)int32)(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(l0+u))
if f==0{goto e
}
v=int32(*_u8(a,uint32(l1)+1))
if v&1!=0{goto f
}
y=Fn17001(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=y
g: *_i32(a,uint32(d)+12)=j
k= *_i32(a,uint32(c)+8)
if k==0{goto c
}
A=m.T0[k].(func(*base.Module,int32)int32)(m,d+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9127103,263,9139584)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=0
Fn17930(m,13,164,g,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=g
b:m.G0=d+16
return b
d:if l2==0{goto h
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9127103,288,9139584)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
Fn17930(m,13,164,h,h)
a=m.M
K=m.ExcPending
if K==0{b=h
goto b
}
a:return 0
e:i= *_i32(a,uint32(c)+24)
if i==0{goto d
}
b=i
goto b
f:w=Fn19065(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=w
goto g
c:l= *_i32(a,uint32(c)+16)
if 0<l{goto i
}
j:p= *_i32(a,uint32(c)+20)
if p!=0{b=p
goto b
}
goto d
i:F= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(d)+12)
n=l
e=F
k:H= *_i32(a,uint32(e))
if G==H{goto l
}
o=n-1
if o!=0{n=o
e=e+24
goto k
}
goto j
l:b=e+4
goto b
h:b=0
goto b
}
func Fn17332(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,d,i,z,j,k,e,l,A,n,b,o,p,q,r,s int32
var f,g,t,u,v,w,x,y,c int32
if 0<=l3{goto b
}
h=2
d=l2<<(uint(h)%32)-l3<<(uint(h)%32)+l1-4
i=l3
d:z= *_i32(a,uint32(d))
if z==0{goto e
}
return-1
b:if l3<=0{goto c
}
k=2
e=l3<<(uint(k)%32)+l2<<(uint(k)%32)+l0-4
l=l3+1
f:A= *_i32(a,uint32(e))
if A==0{goto g
}
return 1
e:j=i+1
if j!=0{d=d-4
i=j
goto d
}
goto b
c:b=0
if l2==b{c=b
goto a
}
o=(l2-1)<<2
p= *_i32(a,uint32(l0+o))
q= *_i32(a,uint32(l1+o))
if p!=q{goto h
}
if l2<2{c=b
goto a
}
s=l2<<2-8
f=l0+s
g=l1+s
t=l2-1
i:u= *_i32(a,uint32(f))
v= *_i32(a,uint32(g))
if u==v{goto j
}
if uint32(v)<uint32(u){goto k
}
y= -1
l:c=y
a:return c
g:n=l-1
if 2<=n{e=e-4
l=n
goto f
}
goto c
h:if uint32(q)<uint32(p){goto m
}
r= -1
n:return r
m:r=1
goto n
j:w=4
x=t-1
if 0<x{f=f-w
g=g-w
t=x
goto i
}
c=b
goto a
k:y=1
goto l
}
func Fn17546(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,L,n,c,g,N,O,P,h,v,o,Q,w,R,S int32
var T,x,y,z,A,U,p,e,i,V,W,X,j,B,q,Y int32
var C,Z,aa,ab,D,E,F,k,ac,G,ad,H,ae,af,I,ag int32
var f,r,ah,ai,aj,d,s,ak,t,al,am,J,an,ao,l,K int32
u=0
b= *_i32(a,uint32(l0)+12)
if b==u{goto b
}
if b==0{goto i
}
L= *_i32(a,uint32(b))
n=L
j:if n<=0{goto b
}
c=u
k:g=0
if b==g{h=g
goto c
}
if c<0{h=g
goto c
}
N= *_i32(a,uint32(b))
if N<=c{h=g
goto c
}
O= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(O+c<<2))
h=P
c:v= *_i32(a,uint32(h))
o= *_i32(a,uint32(v)+12)
Q= *_i32(a,uint32(l1)+12)
w=o-Q
if w!=0{goto l
}
if o==0{goto m
}
R= *_i32(a,uint32(v)+16)
S= *_i32(a,uint32(l1)+16)
T=Fn37983(m,R,S,o)
a=m.M
x=T
n:y=x
o:if y!=0{goto p
}
A=c|c>>31+1
if b==0{goto q
}
U= *_i32(a,uint32(b))
p=U
r:if A<p{goto s
}
t:k=Fn19808(m,b,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if k==0{goto b
}
G= *_i32(a,uint32(k)+4)
if G==0{goto u
}
ad= *_i32(a,uint32(G))
H=ad
v:if H==1{goto w
}
b:K=0
x:return K
w:if k==0{goto y
}
f=0
r= *_i32(a,uint32(k)+4)
if r==f{d=f
goto f
}
ah= *_i32(a,uint32(r))
if ah<=f{d=f
goto f
}
ai= *_i32(a,uint32(r)+4)
aj= *_i32(a,uint32(ai+0))
d=aj
f:if d==0{l=f
goto d
}
if l2&-5!=1{goto z
}
g:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9120913,433,9143906)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
J=0
Fn17930(m,11,122,J,J)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
l=0
d:K=l
goto x
i:n= -1
goto j
l:x=w
goto n
m:y=0
goto o
p:z=c+1
if z<n{c=z
goto k
}
goto b
q:p= -1
goto r
s:e=A
A:i=0
if b==i{j=i
goto e
}
if e<0{j=i
goto e
}
V= *_i32(a,uint32(b))
if V<=e{j=i
goto e
}
W= *_i32(a,uint32(b)+4)
X= *_i32(a,uint32(W+e<<2))
j=X
e:B= *_i32(a,uint32(j))
q= *_i32(a,uint32(B)+12)
Y= *_i32(a,uint32(l1)+12)
C=q-Y
if C!=0{goto B
}
if q==0{goto C
}
Z= *_i32(a,uint32(B)+16)
aa= *_i32(a,uint32(l1)+16)
ab=Fn37983(m,Z,aa,q)
a=m.M
D=ab
D:E=D
E:if E==0{goto b
}
F=e+1
if F<p{e=F
goto A
}
goto t
B:D=C
goto D
C:E=0
goto E
a:return 0
u:H= -1
goto v
y:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9120913,442,8916533)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
I=0
Fn17930(m,11,786690,I,I)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=0
goto d
F:ao= *_i32(a,uint32(d)+4)
l=ao
goto d
z:s= *_i32(a,uint32(d))
switch s-1{case 0,4:t=s
goto h
default:}
ak= *_i32(a,uint32(d)+4)
if ak!=0{t=s
goto h
}
t=0
h:if t==l2{goto F
}
goto g
goto g
}
func Fn17630(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,l,n,f,o,b,p,q,r,s,g,t,h,u,v int32
var w,x,i,y,z,c,d,A,B,j,C,D int32
if l0==0{goto d
}
b=l0
e:p= *_i32(a,uint32(b)+32)
if p!=0{goto f
}
if l1==0{goto g
}
q= *_i32(a,uint32(b)+36)
if q!=0{goto h
}
h=Fn18840(m,l1,9133838,238)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{goto i
}
j:c=134
d=112
b:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133838,c,9077782)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=0
Fn17930(m,37,d,j,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l0==0{goto k
}
c:return 0
d:e=Fn17628(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{goto l
}
*_i32(a,uint32(e)+12)=0
b=e
goto e
a:return 0
l:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133838,112,9077782)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,37,524325,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
f:c=125
d=110
goto b
g:c=139
d=111
goto b
i:v= *_i32(a,uint32(b)+32)
Fn18829(m,v,9133838,241)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+32)=h
x= *_i32(a,uint32(b))
i= *_i32(a,uint32(x)+4)
if i==0{goto m
}
y=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto n
}
c=147
d=103
goto b
h:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133838,234,8934477)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,37,110,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto j
m:c=143
d=108
goto b
n:return b
k:Fn17629(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn17847(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,z,A,B,j,f,g,l,q,c,C,D,r,E,s int32
var t,k,h,n,u,F,o,G,p,H,I,v,w,J,i,K int32
var x,L,N,O,y,d int32
e=0
if l1==e{d=e
goto a
}
if l2==0{d=e
goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{d=e
goto a
}
z= *_i32(a,uint32(l0)+44)
if z==0{d=e
goto a
}
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=A& -16
B= *_i32(a,uint32(b)+12)
j=l1
f=l2
g=B
l=e
c:q= *_i32(a,uint32(b)+16)
if g!=0{goto d
}
t=j
k=f
h=l
n=q
e:u= *_i32(a,uint32(b)+8)
F=base.I32_div_s(k+n+4095,int32(4096))
o=F<<12
G= *_i32(a,uint32(b))
if G<o{goto f
}
v=u
w=n
g:J= *_i32(a,uint32(l0)+44)
i=Fn17207(m,J,v+w,k)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if i<=0{goto h
}
*_i32(a,uint32(b)+12)=i
j=t
f=k
g=i
l=h
goto c
a:return d
i:d=y
goto a
d:if g<f{goto j
}
c=f
k:if c!=0{goto l
}
m:D= *_i32(a,uint32(b)+16)
r=D+c
*_i32(a,uint32(b)+16)=r
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=E-c
s=c+l
if f<=g{d=s
goto a
}
t=j+c
k=f-c
h=s
n=r
goto e
j:c=g
goto k
l:C= *_i32(a,uint32(b)+8)
base.MemoryCopy(m,j,C+q,c)
goto m
f:p=Fn18828(m,u,o,9130532,97)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if p==0{goto n
}
*_i32(a,uint32(b))=o
*_i32(a,uint32(b)+8)=p
I= *_i32(a,uint32(b)+16)
v=p
w=I
goto g
b:return 0
n:return 0
h:x= *_i32(a,uint32(l0)+44)
L= *_i32(a,uint32(x)+32)
*_i32(a,uint32(l0)+32)=L
N= *_i32(a,uint32(l0)+28)
O= *_i32(a,uint32(x)+28)
*_i32(a,uint32(l0)+28)=N|O&15
if 0<=i{d=h
goto a
}
if 0<h{goto o
}
y=i
p:goto i
o:y=h
goto p
}
func Fn18580(m*base.Module,l0 int32)int32{a:=m.M
var f,r,d,g,s,t,u,v,h,w,x,i,y,z,A,B int32
var j,k,l,n,C,D,o,e,b,p,q,E,F,G,H,I int32
var J,K,c int32
f=0
r=m.G0
d=r-16
m.G0=d
*_i32(a,uint32(d)+12)=f
if l0==f{goto e
}
g= *_i32(a,uint32(l0)+12)
if g!=0{goto c
}
s= *_i32(a,uint32(l0)+52)
if s!=0{goto c
}
c=0
a:m.G0=d+16
return c
e:c=f
goto a
c:t= *_i32(a,uint32(l0)+48)
if t==0{c=g
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u))
if base.B2i32(v==1)==0{goto f
}
h= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+24)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{c=0
goto a
}
if h!=0{c=h
goto a
}
i=0
y=Fn18560(m,d+12,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==0{e=i
goto d
}
A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(A))
if base.B2i32(B==1)==0{e=i
goto d
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto g
}
n=j
h:C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(C))
if D==1{goto i
}
o=0
j:e=o
d:b= *_i32(a,uint32(d)+12)
if b==0{c=e
goto a
}
p= *_i32(a,uint32(b)+20)
q=1
*_i32(a,uint32(b)+20)=p-q
if q<p{c=e
goto a
}
Fn18565(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn18789(m,17,b,b+40)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(b)+24)
Fn19031(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(b)+28)
Fn19451(m,I,11585)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
Fn18829(m,b,9133819,1769)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c=e
goto a
f:c=0
goto a
b:return 0
g:k= *_i32(a,uint32(d)+12)
l= *_i32(a,uint32(k)+12)
*_i32(a,uint32(l0)+16)=l
*_i32(a,uint32(k)+12)=0
n=l
goto h
i:o=n
goto j
}
func Fn18595(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,r,s,t,u,v,b,c,f,w,i,x,j,y,k,z int32
var A,l,B,C,g,D,n,o,p,E,F,d,h,G int32
var q,H,I int64
e=0
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
if l0==0{goto f
}
u= *_i32(a,uint32(l0)+48)
if u!=0{goto g
}
if l2<0{d=e
goto a
}
o= *_i32(a,uint32(l0)+8)
if o==0{d=e
goto a
}
p= *_i32(a,uint32(o)+92)
if p==0{d=e
goto a
}
E=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,9,l2,l1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E<=0{d=e
goto a
}
d=1
a:h=d
c:G=m.G0
m.G0=G+32
return h
e:base.Wasm_trap_unreachable()
for{}
f:h=0
goto c
g:v=m.G0
b=v-80
m.G0=b
c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8414207
f=b+12
*_i32(a,uint32(f)+16)=0
q=0
*_i64(a,uint32(f)+8)=q
*_i64(a,uint32(f))=q
w= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=w
H= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=I
if l0==0{goto d
}
i= *_i32(a,uint32(l0)+48)
if i==0{goto d
}
x= *_i32(a,uint32(l0)+56)
j=1
*_i32(a,uint32(l0)+56)=x+j
y= *_i32(a,uint32(l0)+52)
k= *_i32(a,uint32(i)+48)
if k==0{l=j
goto h
}
z=m.T0[k].(func(*base.Module,int32,int32)int32)(m,y,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
l=z
h:n=l
i:m.G0=b+80
h=n
goto c
d:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn17929(m,9133819,2368,8569366)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
g=0
Fn17930(m,6,163,g,g)
a=m.M
D=m.ExcPending
if D==0{n=g
goto i
}
b:return 0
}
func Fn18617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,i,r,j,e,s,t,u,k,v,b,f,c,d int32
var w,x,y,z,A,B,C,l,D,E,F,n,g,G,h int32
if l0!=0{goto f
}
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9126013,314,9141852)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=0
Fn17930(m,6,150,i,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return-2
h:if l1==0{h= -1
goto b
}
j= *_i32(a,uint32(l1))
if j!=0{b=j
f=0
goto c
}
e=Fn18566(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1))=e
if e!=0{b=e
f=e
goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9126013,325,9141852)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
Fn17930(m,6,524294,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return-1
f:o=int32(*_u8(a,uint32(l0)))
if o&8!=0{goto h
}
goto g
a:return 0
b:return h
c:c= *_i32(a,uint32(l0)+16)
d=Fn18438(m,c,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto d
}
x=Fn18444(m,c,d,l2,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto d
}
if b==0{goto e
}
if c==0{goto e
}
z=Fn18562(m,b,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto i
}
e:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133552,65,8412346)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
Fn17930(m,6,786691,l,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d:Fn18439(m,c,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
j:if n!=0{goto k
}
g=0
if f==g{h=g
goto b
}
*_i32(a,uint32(l1))=0
Fn18570(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=g
goto b
i: *_i32(a,uint32(b)+52)=d
Fn18418(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=d
goto j
k:return 1
}
func Fn18706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var e,o,b,f,g,d,c,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,h,C,i,D,E,F,G,j,H,I,k,J int32
var K,l,L,N,O,P,n int32
e=0
o=m.G0
b=o-32
m.G0=b
f=Fn37997(m,l5)
a=m.M
g=Fn37997(m,l8)
a=m.M
d=f+(l7+l10)+g+7
*_i32(a,uint32(b)+28)=d
c=Fn18826(m,d,9127827,316)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto c
}
q=Fn18862(m,b,c,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s=Fn18872(m,b,24243809,7)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto b
}
u=Fn18872(m,b,l5,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
w=Fn18872(m,b,l6,l7)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
y=Fn18872(m,b,l8,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A=Fn18872(m,b,l9,l10)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
h=b+28
if h==0{goto d
}
C= *_i32(a,uint32(b)+12)
*_i32(a,uint32(h))=C
i=1
e:if i==0{goto b
}
D=Fn18868(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto f
}
b:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9127827,329,8523535)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=0
Fn17930(m,57,106,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=e
g:Fn18876(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+28)
Fn18832(m,c,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18829(m,c,9127827,338)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=l
h:m.G0=b+32
return n
a:return 0
c:n=e
goto h
f:I= *_i32(a,uint32(b)+28)
k=0
J=Fn18705(m,l0,l1,l2,1,l3,l4,c,I,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=J
goto g
d:i=0
goto e
}
func Fn19124(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,f,u,b,d,v,h,e,i,j,w,k,x,l,g int32
var n,o,p,y,q,z,r,c,A int32
if l3==0{b=l1
goto b
}
if uint32(l1)<4{b=l1
goto b
}
s=int32(*_u16(a,uint32(l0)))
t=int32(*_u8(a,uint32(l0+2)))
if s^48111|(t^191)!=0{b=l1
goto b
}
f=l1-3
if f!=0{goto c
}
d:u=0
*_u8(a,uint32(l0+f))=uint8(u)
b=f
b:if l2&2!=0{goto e
}
if l2&4!=0{goto f
}
g=0
g:n=l0+g
o=int32(*_u8(a,uint32(n)))
switch o-10{case 0,3:c=g
goto a
default:}
p=base.I32_extend8_s(o)
if uint32(p)<=127{goto h
}
q=0
i:if q!=0{goto j
}
k:r=g+1
if b!=r{g=r
goto g
}
l:c=b
a:A=10
*_u16(a,uint32(l0+c))=uint16(A)
return c+1
c:base.MemoryCopy(m,l0,l0+3,f)
goto d
e:d=b
m:v=int32(*_i8(a,uint32(l0+d)))
if 32<v{goto n
}
if 0<d{d=d-1
goto m
}
h= -1
o:c=h+1
goto a
n:h=d
goto o
f:e=0
p:i=l0+e
j=int32(*_i8(a,uint32(i)))
if uint32(j)<=127{goto q
}
k=0
r:if k==0{c=e
goto a
}
x=int32(*_u8(a,uint32(i)))
switch x-10{case 0,3:c=e
goto a
default:}
l=e+1
if b!=l{e=l
goto p
}
goto l
q:w=int32(*_u16(a,uint32(j<<1)+uint32(_consts[118])))
k=base.B2i32(1024&w!=0)
goto r
h:y=int32(*_u16(a,uint32(p<<1)+uint32(_consts[118])))
q=base.B2i32(64&y!=0)
goto i
j:z=32
*_u8(a,uint32(n))=uint8(z)
goto k
}
func Fn19197(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,w,e,A,p,B,f,c,q,j,C,D,E,k,F int32
var G,H,I,x,y,J,K,L,d,z,N,g,O,l,P,Q int32
var R,S,T,U,V,r,h,s,W,t,n,X,Y,Z,o,aa int32
var ab,ac,ad,u,v int32
_=ac
i=0
b=l0+12
w= *_i32(a,uint32(b))
if w!=0{p=w
goto e
}
e=Fn19435(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e!=0{goto j
}
k: *_i32(a,uint32(b))=e
if e!=0{p=e
goto e
}
v=0
f:return v
e:if p==0{goto l
}
B= *_i32(a,uint32(p))
f=B
m:if 0<f{goto n
}
y=i
o:J= *_i32(a,uint32(b))
K=Fn19448(m,J,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{u=i
goto g
}
d=y
p:z=Fn19055(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if z==0{goto b
}
g=Fn17099(m,24362176)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if g==0{goto b
}
*_i32(a,uint32(g))=z
l=Fn17099(m,24126376)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l==0{goto h
}
Q= *_i32(a,uint32(g)+4)
R=Fn19448(m,Q,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto h
}
Fn17036(m,l,l2,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=g
q:if r==0{goto r
}
t= *_i32(a,uint32(b))
n=0
if t==n{o=n
goto c
}
if d<0{o=n
goto c
}
X= *_i32(a,uint32(t))
if X<=d{o=n
goto c
}
Y= *_i32(a,uint32(t)+4)
Z= *_i32(a,uint32(Y+d<<2))
o=Z
c:Fn19961(m,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b))
ac=Fn19454(m,ab,d,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u=1
g:v=u
goto f
a:return 0
j: *_i32(a,uint32(e)+24)=11812
goto k
l:f= -1
goto m
n:c=i
s:q= *_i32(a,uint32(b))
j=0
if q==j{k=j
goto d
}
if c<0{k=j
goto d
}
C= *_i32(a,uint32(q))
if C<=c{k=j
goto d
}
D= *_i32(a,uint32(q)+4)
E= *_i32(a,uint32(D+c<<2))
k=E
d:F=Fn19815(m,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn19065(m,F)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==l1{d=c
goto p
}
x=c+1
if f!=x{c=x
goto s
}
y=f
goto o
b:r=0
goto q
h:Fn17094(m,g,24362176)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17124(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
r:if f!=d{u=i
goto g
}
h= *_i32(a,uint32(b))
if h==0{goto i
}
s= *_i32(a,uint32(h))
if s==0{goto i
}
*_i32(a,uint32(h))=s-1
W= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=base.B2i32(W!=0)|base.B2i32(s<3)
i:v=0
goto f
}
func Fn19224(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,b,e,j,k,l,n,f,o,p,q,r,g,s,t int32
var u,v,h,w,x,y,z,d int32
c=0
i=m.G0
b=i-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
if e==c{d=c
goto a
}
j= *_i32(a,uint32(e)+4)
k= *_i32(a,uint32(j))
if base.B2i32(k==1)==0{d=c
goto a
}
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=e
l= *_i32(a,uint32(e))
Fn19016(m,l,11832,b+8)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f= *_i32(a,uint32(l0)+4)
if f==0{d=c
goto a
}
o= *_i32(a,uint32(f)+20)
p= *_i32(a,uint32(o))
if base.B2i32(p==1)==0{d=c
goto a
}
*_i32(a,uint32(b)+8)=f+16
*_i32(a,uint32(b)+12)=l1
q= *_i32(a,uint32(f)+16)
Fn19016(m,q,11832,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
g= *_i32(a,uint32(l0)+4)
if g==0{d=c
goto a
}
s= *_i32(a,uint32(g)+36)
t= *_i32(a,uint32(s))
if base.B2i32(t==1)==0{d=c
goto a
}
*_i32(a,uint32(b)+8)=g+32
*_i32(a,uint32(b)+12)=l1
u= *_i32(a,uint32(g)+32)
Fn19016(m,u,11832,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
h= *_i32(a,uint32(l0)+4)
if h==0{d=c
goto a
}
w= *_i32(a,uint32(h)+52)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{d=c
goto a
}
*_i32(a,uint32(b)+8)=h+48
*_i32(a,uint32(b)+12)=l1
y= *_i32(a,uint32(h)+48)
Fn19016(m,y,11832,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=1
a:m.G0=b+16
return d
b:return 0
}
func Fn19348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,l,c,e,n,f,o,g,p,h,i,j,q,r,s,t int32
var u,v,w,x,y,z,k,A,B,C,D,E,F,G,H,d int32
var I,J,K int32
b=0
l=m.G0
c=l-16
m.G0=c
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+8)=b
*_i32(a,uint32(c)+4)=b
e=Fn19435(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto d
}
e:f=Fn19435(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f!=0{goto f
}
g:g=Fn19435(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if g!=0{goto h
}
i:if l0==0{d=b
goto b
}
if e==0{d=b
goto b
}
if f==0{d=b
goto b
}
if g==0{d=b
goto b
}
h=c+8
i=c+4
j=c+12
if h!=0{goto j
}
k:if i!=0{goto l
}
m:if j!=0{goto n
}
o:Fn19384(m,l0,e,f,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+8)
v=Fn18891(m,l1,l2,8768921,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{d=b
goto b
}
x= *_i32(a,uint32(c)+4)
y=Fn18891(m,l1,l2,8996497,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=b
goto b
}
if l3==0{goto c
}
k= *_i32(a,uint32(c)+12)
if k==0{goto c
}
A=Fn18891(m,l1,l2,9106488,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=b
goto b
}
C=Fn18892(m,l1,l2,27910832,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{d=b
goto b
}
E=Fn18892(m,l1,l2,27910880,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{d=b
goto b
}
G=Fn18892(m,l1,l2,27910928,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{d=b
goto b
}
c:d=1
b:Fn19439(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn19439(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn19439(m,g)
a=m.M
K=m.ExcPending
if K==0{m.G0=c+16
return d
}
a:return 0
d: *_i32(a,uint32(e)+24)=11896
goto e
f: *_i32(a,uint32(f)+24)=11896
goto g
h: *_i32(a,uint32(g)+24)=11896
goto i
j:q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(h))=q
goto k
l:r= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(i))=r
goto m
n:s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(j))=s
goto o
}
func Fn19575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,b,r,h,f,s,t,u,d,i,v,j,w,x,y,z int32
var A,B,C,D,k,e,E,F,g,G,H,I,c,l,J,n int32
var K,L,N,O,P,Q,R,o,S,p int32
_,_,_,_,_=y,B,E,N,Q
q=m.G0
b=q-32
m.G0=b
if l1==0{goto e
}
r= *_i32(a,uint32(l1))
h=r
f:if h<=0{goto c
}
f=0
if l1==f{d=f
goto d
}
s= *_i32(a,uint32(l1))
if s<=f{d=f
goto d
}
t= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(t+0))
d=u
d:i= *_i32(a,uint32(d))
if i!=0{goto g
}
h:j= *_i32(a,uint32(d)+4)
if j!=0{goto i
}
j:x= *_i32(a,uint32(d)+8)
if x!=0{goto k
}
l:if l1==0{goto m
}
D= *_i32(a,uint32(l1))
k=D
n:if k<2{goto c
}
e=1
o:E=Fn17213(m,l2,9843598)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=0
if l1==g{c=g
goto b
}
if e<0{c=g
goto b
}
G= *_i32(a,uint32(l1))
if G<=e{c=g
goto b
}
H= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(H+e<<2))
c=I
b:l= *_i32(a,uint32(c))
if l!=0{goto p
}
q:n= *_i32(a,uint32(c)+4)
if n!=0{goto r
}
s:L= *_i32(a,uint32(c)+8)
if L!=0{goto t
}
u:o=e+1
if l1==0{goto v
}
S= *_i32(a,uint32(l1))
p=S
w:if o<p{e=o
goto o
}
c:m.G0=b+32
return 1
e:h= -1
goto f
g:Fn19576(m,l2,i,l3)
a=m.M
v=m.ExcPending
if v==0{goto h
}
a:return 0
i:Fn19577(m,l2,8561035,j,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto j
k: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
y=Fn17237(m,l2,9792269,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(d)+8)
B=Fn19803(m,l2,A,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto l
m:k= -1
goto n
p:Fn19576(m,l2,l,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto q
r:Fn19577(m,l2,8561035,n,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto s
t: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
N=Fn17237(m,l2,9792269,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(c)+8)
Q=Fn19803(m,l2,P,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto u
v:p= -1
goto w
}
func Fn19660(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,c,d,p,q,i,e,f,r,s,t,b,j,u,v,w int32
var x,y,z,k,A,l,B,C,n,D,E,F,G,H,I,J int32
var h,K,g int32
o=m.G0
c=o-16
m.G0=c
d=Fn17099(m,24354640)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d!=0{goto e
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123054,67,9206531)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
Fn17930(m,34,524301,h,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=h
b:m.G0=c+16
return g
a:return 0
e:if l2==0{goto f
}
q= *_i32(a,uint32(l2))
i=q
g:if i<=0{g=d
goto b
}
e=0
h:f=0
if l2==f{b=f
goto c
}
if e<0{b=f
goto c
}
r= *_i32(a,uint32(l2))
if r<=e{b=f
goto c
}
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(s+e<<2))
b=t
c:j= *_i32(a,uint32(b)+4)
u=Fn37990(m,j,8396815)
a=m.M
if u==0{goto i
}
x=Fn37990(m,j,8762867)
a=m.M
if x!=0{goto j
}
y=Fn19789(m,b,d+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto d
}
k:k=e+1
if l2==0{goto l
}
A= *_i32(a,uint32(l2))
l=A
m:if k<l{e=k
goto h
}
g=d
goto b
f:i= -1
goto g
d:Fn17094(m,d,24354640)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=0
goto b
j:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123054,79,9206531)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=0
Fn17930(m,34,106,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+12)=F
*_i32(a,uint32(c)+8)=9358681
*_i32(a,uint32(c)+4)=E
*_i32(a,uint32(c))=9358730
Fn17926(m,4,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
i:v=Fn19788(m,b,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto k
}
goto d
l:l= -1
goto m
}
func Fn19801(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,k,l,n,o,p,q,c,d,e,f,h,r,s,i int32
var g,t,u,v,w,x int32
_,_=p,u
j=m.G0
b=j-96
m.G0=b
switch l1-4{case 0:goto c
default:case 12:goto d
}
*_i32(a,uint32(b))=l1
u=Fn17239(m,b+48,40,9342821,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w=Fn18840(m,b+48,9127126,1111)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=b+96
return w
d:c=l0
d=8
e=b+48
f=40
e:h=1
r=int32(*_u8(a,uint32(c+h)))
s=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(b)+32)=r|s<<8
if uint32(h)<uint32(d){goto f
}
i=9176604
g:g=Fn17239(m,e,f,i,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if uint32(d)<2{goto b
}
if 0<=g{c=c+2
d=d-1
e=g+e
f=f-g
goto e
}
goto b
c:k=int32(*_u8(a,uint32(l0)))
l=int32(*_u8(a,uint32(l0)+1))
n=int32(*_u8(a,uint32(l0)+2))
o=int32(*_u8(a,uint32(l0)+3))
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+20)=l
*_i32(a,uint32(b)+16)=k
p=Fn17239(m,b+48,40,9095146,b+16)
a=m.M
q=m.ExcPending
if q==0{goto b
}
a:return 0
f:i=9362127
goto g
}
func Fn19908(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,R,w,d,i,p,S,T,U,c,V,x,W,y,j,X int32
var u,k,q,Y,Z,aa,r,ab,ac,z,ad,ae,af,ag,ah,A int32
var B,ai,e,C,D,aj,b,E,ak,al,F,am,an,v,ao,f int32
var G,ap,aq,H,s,l,I,J,K,t,n,L,ar,N,O int32
var as,g,at,h,au,av,P,Q,aw int64
_,_=as,at
o=0
if l2==o{goto k
}
R= *_i32(a,uint32(l2))
w=R
l:if 0<w{goto m
}
O=o
n:return O
k:w= -1
goto l
m:d=o
i=o
o:p=0
if l2==p{c=p
goto b
}
if i<0{c=p
goto b
}
S= *_i32(a,uint32(l2))
if S<=i{c=p
goto b
}
T= *_i32(a,uint32(l2)+4)
U= *_i32(a,uint32(T+i<<2))
c=U
b:if l1==0{goto c
}
V=int32(*_u8(a,uint32(l3)+132))
if V&32!=0{goto p
}
q:j= *_i32(a,uint32(l0)+84)
if j==0{goto r
}
X= *_i32(a,uint32(j))
u=X
s:if u<=0{goto c
}
k=0
t:q=0
if j==q{r=q
goto d
}
if k<0{r=q
goto d
}
Y= *_i32(a,uint32(j))
if Y<=k{r=q
goto d
}
Z= *_i32(a,uint32(j)+4)
aa= *_i32(a,uint32(Z+k<<2))
r=aa
d:ab=Fn19822(m,r,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
if ab==0{n=d
goto f
}
z=k+1
if u!=z{k=z
goto t
}
c:ad= *_i32(a,uint32(l0)+40)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,l0,l3,c)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if ae==0{n=d
goto f
}
ag=Fn19907(m,l0,c,-1)
a=m.M
ah=m.ExcPending
if ah!=0{goto e
}
if ag!=0{goto u
}
if d!=0{goto v
}
w:n=c
f:L=i+1
if l2==0{goto x
}
ar= *_i32(a,uint32(l2))
N=ar
y:if L<N{d=n
i=L
goto o
}
O=n
goto n
p:x= *_i32(a,uint32(l0)+84)
if x==0{goto z
}
W= *_i32(a,uint32(x))
y=W
A:if y==1{goto c
}
goto q
z:y= -1
goto A
r:u= -1
goto s
e:return 0
u:return c
v:A= *_i32(a,uint32(c)+36)
B= *_i32(a,uint32(d)+36)
ai=m.G0
e=ai-16
m.G0=e
C=e+12
D=e+8
aj=m.G0
b=aj-112
m.G0=b
if B==0{goto B
}
al=Fn17490(m,b+56,B)
a=m.M
if al!=0{goto i
}
l=0
a:m.G0=b+112
if l==0{goto C
}
I=1
J= *_i32(a,uint32(e)+12)
if 0<J{t=I
goto g
}
K= *_i32(a,uint32(e)+8)
if 0<K{t=I
goto g
}
t=(J|K)>>31
g:m.G0=e+16
if t<=0{n=d
goto f
}
goto w
i:if A==0{goto D
}
an=Fn17490(m,b+8,A)
a=m.M
if an!=0{goto j
}
l=0
goto a
B:E=b+8
as=Fn37737(m,E)
a=m.M
g=0
*_i64(a,uint32(b)+96)=g
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=g
*_i64(a,uint32(b)+72)=g
*_i64(a,uint32(b)+64)=g
*_i64(a,uint32(b)+56)=g
ak=Fn17483(m,E,b+56)
a=m.M
if ak!=0{goto i
}
l=0
goto a
j:v=0
ao=m.G0
f=ao-16
m.G0=f
G=8
ap=Fn17481(m,b+G,f+G)
a=m.M
if ap==v{s=v
goto h
}
aq=Fn17481(m,b+56,f)
a=m.M
if aq==0{s=v
goto h
}
au= *_i64(a,uint32(f)+8)
av= *_i64(a,uint32(f))
P=au-av
Q=base.I64_div_s(P,int64(86400))
if D!=0{goto E
}
F:H=1
if C==0{s=H
goto h
}
*_u32(a,uint32(C))=uint32(Q)
s=H
h:m.G0=f+16
l=s
goto a
D:F=b+104
at=Fn37737(m,F)
a=m.M
h=0
*_i64(a,uint32(b)+48)=h
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
am=Fn17483(m,F,b+8)
a=m.M
if am!=0{goto j
}
l=0
goto a
E:aw=P-Q*86400
*_u32(a,uint32(D))=uint32(aw)
goto F
C:t= -2
goto g
x:N= -1
goto y
}
func Fn20083(m*base.Module,l0 int32)int32{a:=m.M
var b,j,k,e,f,c,l,n,d,o,p,g,q,h,r,s int32
var t,u,v,w,x,y,z,i,A int32
var B,C,D,E,F int64
b=Fn18827(m,44,9133150,349)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto e
}
f:return 0
a:return 0
e:B= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=B
k= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+40)=k
C= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=C
D= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=D
E= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=E
F= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=F
e= *_i32(a,uint32(b)+4)
if e==0{goto b
}
f= *_i32(a,uint32(e)+84)
*_i32(a,uint32(e)+84)=f+1
if 0<f{goto b
}
i=355
g:Fn18829(m,b,9133150,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto f
b:c= *_i32(a,uint32(b)+16)
if c==0{goto c
}
l= *_i32(a,uint32(c)+16)
if l==0{goto h
}
c:d= *_i32(a,uint32(b)+20)
if d==0{goto d
}
o= *_i32(a,uint32(d)+16)
if o==0{goto i
}
d:g= *_i32(a,uint32(b)+24)
if g==0{goto j
}
q= *_i32(a,uint32(b)+28)
h=Fn18843(m,g,q,9133150,373)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+24)=h
if h!=0{goto k
}
s= *_i32(a,uint32(b)+4)
Fn19369(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+16)
Fn17981(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+20)
Fn17981(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+24)
Fn18829(m,y,9133150,336)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=338
goto g
h:n= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=n+1
goto c
i:p= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=p+1
goto d
j:return b
k:return b
}
func Fn20584(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
if uint32(r-65)<=4294967231{goto h
}
*_u8(a,uint32(l0+232))=uint8(r)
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
Fn17929(m,9120355,193,8568363)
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
Fn17929(m,9120355,193,8568363)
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
func Fn20908(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,s,h,y,c,t,i,j,k,u,b,d,e,v,w,l int32
var n,x,z,f,o int32
var p,q,r,A,B,C,D int64
g=0
s= *_i32(a,uint32(l2)+32)
if s==g{o=g
}else{h= *_i32(a,uint32(l2))
y= *_i32(a,uint32(h)+12)
if l1!=y{o=g
}else{c= *_i32(a,uint32(l2)+24)
t= *_i32(a,uint32(h)+40)
if 0<t{i=s
j=t
k=l0
for{u=0
b=u
p=0
d=k
e=u
for{v=b+12
q=int64(*_u16(a,uint32(i+e)))
if b<=51{r=q<<(uint(base.I64_extend_i32_u(b))%64)|p
l=d
n=v
}else{*_i64(a,uint32(d))=q<<(uint(base.I64_extend_i32_u(b))%64)|p
w=d+8
if v==64{r=0
l=w
n=0
}else{r=int64(uint64(q)>>(uint(base.I64_extend_i32_u(64-b))%64))
l=w
n=b-52
}
}
if uint32(e)<510{b=n
p=r
d=l
e=e+2
continue
}
break
break
}
x=1
if x<j{i=i+512
j=j-x
k=k+384
continue
}
break
break
}
}else{}
z= *_i32(a,uint32(h)+24)
f=l0+z
A= *_i64(a,uint32(c)+24)
*_i64(a,uint32(f)+24)=A
B= *_i64(a,uint32(c)+16)
*_i64(a,uint32(f)+16)=B
C= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+8)=C
D= *_i64(a,uint32(c))
*_i64(a,uint32(f))=D
o=1
}
}
return o
}
func Fn21711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,t,c,d,k,f,h,l,i,u,g,n,o,p,v,q int32
var r,s,w,x,y,z,A,j,B,C,D,E,F,b int32
e=0
t=m.G0
c=t-16
m.G0=c
if l0==e{goto d
}
d=1
if l1==0{b=d
goto a
}
k= *_i32(a,uint32(l1))
if k==0{b=d
goto a
}
f=l1
h=k
l=e
i=e
e:u=Fn37990(m,8929411,h)
a=m.M
if u!=0{goto f
}
if i!=0{goto g
}
g=f
n=f
h:o=f+20
p= *_i32(a,uint32(o))
if p!=0{f=o
h=p
l=g
i=n
goto e
}
v= *_i32(a,uint32(l0)+40)
if v!=4096{b=d
goto a
}
if g==0{b=d
goto a
}
q=l0+4
*_i32(a,uint32(l0)+36)=q
r=32
*_i32(a,uint32(c)+12)=r
s=l0+36
w=Fn18914(m,g,s,r,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto c
}
y= *_i32(a,uint32(c)+12)
if y!=32{goto c
}
*_i32(a,uint32(l0)+44)=1
b=d
a:m.G0=c+16
return b
d:b=e
goto a
g:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9110661,38,8672836)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(c))=h
Fn17930(m,57,252,9040380,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
b=0
goto a
f:g=l
n=i
goto h
c:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn17929(m,9126436,160,8567948)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
j=0
Fn17930(m,57,154,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn18832(m,q,32)
a=m.M
C=m.ExcPending
if C==0{*_i32(a,uint32(s))=0
b=j
goto a
}
b:return 0
}
func Fn21958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,v,h,k,n,e,b,c,d,w,x,o,p,y,l,q int32
var z,r,f,g,s,t,u,A,B,C,i int32
j=0
v=m.G0
h=v-16
m.G0=h
*_i64(a,uint32(l1))=0
k=1
if l0==j{i=k
goto b
}
n= *_i32(a,uint32(l0))
if n==0{i=k
goto b
}
e=l0
b=n
c=j
d=j
f:w=int32(*_u8(a,uint32(b)))
if w!=112{f=c
g=d
goto a
}
x=int32(*_u8(a,uint32(b)+1))
switch x-114{case 0:goto g
default:f=c
g=d
case 3:goto h
}
a:s=e+20
t= *_i32(a,uint32(s))
if t!=0{e=s
b=t
c=f
d=g
goto f
}
i=k
b:m.G0=h+16
return i
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
Fn17929(m,9109683,u,8672093)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
*_i32(a,uint32(h))=b
Fn17930(m,57,252,9040380,h)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
i=0
goto b
d:goto i
h:q=int32(*_u8(a,uint32(b)+2))
if q!=98{goto j
}
z=int32(*_u8(a,uint32(b)+3))
r=z
k:if r!=0{f=c
g=d
goto a
}
if d!=0{goto l
}
*_i32(a,uint32(l1)+4)=e
f=c
g=e
goto a
g:o=int32(*_u8(a,uint32(b)+2))
if o!=105{goto m
}
p=int32(*_u8(a,uint32(b)+3))
if p!=118{goto n
}
y=int32(*_u8(a,uint32(b)+4))
l=y
e:if l!=0{f=c
g=d
goto a
}
if c!=0{goto o
}
*_i32(a,uint32(l1))=e
f=e
g=d
goto a
m:l=105-o
goto e
n:l=118-p
goto e
o:u=48
goto d
j:r=98-q
goto k
l:u=59
goto d
c:return 0
}
func Fn22000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,c,j,k,d,l,n,f,o,g,h,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,e int32
if l0==0{goto b
}
b=Fn18827(m,168,9118904,148)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
base.MemoryCopy(m,b,l0,int32(168))
*_i32(a,uint32(b)+128)=0
*_i64(a,uint32(b)+136)=0
c= *_i32(a,uint32(l0)+160)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+156)
if d!=0{goto f
}
g:f= *_i32(a,uint32(l0)+164)
if f!=0{goto h
}
i:g= *_i32(a,uint32(l0)+136)
if g!=0{goto j
}
k:if l1&3==0{e=b
goto c
}
q= *_i32(a,uint32(l0)+128)
if q!=0{goto l
}
m:if l1&1==0{e=b
goto c
}
t= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(b)+140)=t
e=b
c:return e
b:e=0
goto c
a:return 0
d:j= *_i32(a,uint32(c)+16)
if j==0{goto n
}
o:goto e
n:k= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=k+1
goto o
f:l= *_i32(a,uint32(d)+16)
if l==0{goto p
}
q:goto g
p:n= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=n+1
goto q
h:o= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=o+1
goto i
r:Fn18829(m,0,9118904,25)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+160)
Fn17981(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+156)
Fn17981(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+164)
Fn18470(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(b)+156)=0
Fn18832(m,b,64)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,b,9118904,130)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:h=Fn18840(m,g,9118904,156)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+136)=h
if h==0{goto r
}
goto k
l:r= *_i32(a,uint32(b)+144)
s= *_i32(a,uint32(r)+12)
*_i32(a,uint32(b)+128)=b+s<<1
goto m
}
func Fn22062(m*base.Module,l0 int32)int32{a:=m.M
var z,l,b,A,c,B,h,d,C,n,i,o,D,e,E,F int32
var G,H,p,f,q,r,s,t,I,g,u,v,j,w,J,K int32
var x,L,y,N,O,P,k,Q int32
z= *_i32(a,uint32(l0))
l=67
b=Fn18827(m,16,9120084,65)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{k=l
goto b
}
c=Fn22057(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{k=l
goto b
}
*_i32(a,uint32(b))=z
h=0
d= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(d)+132)
if C== -1{g=h
goto c
}
n= *_i32(a,uint32(d))
i=0
if n==i{e=i
goto d
}
o= *_i32(a,uint32(n))
if o==0{e=i
goto d
}
D= *_i32(a,uint32(o)+4)
e=D
d:if e==0{g=h
goto c
}
E= *_i32(a,uint32(c))
F= *_i32(a,uint32(d))
G=Fn18048(m,E,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{g=h
goto c
}
p=0
f=base.B2i32(e==p)
if f==p{goto f
}
g:if f==0{goto h
}
i:if f==0{goto j
}
k:if f==0{goto l
}
m:I= *_i32(a,uint32(d)+132)
*_i32(a,uint32(c)+132)=I
g=1
c:if g==0{goto e
}
u=8
v=b+u
j=l0+u
w= *_i32(a,uint32(j)+4)
if w!=0{goto n
}
x=0
o: *_i32(a,uint32(v)+4)=x
L= *_i32(a,uint32(j))
*_i32(a,uint32(v))=L
y=1
p:if y==0{goto e
}
return b
b:Fn18829(m,b,9120084,k)
a=m.M
Q=m.ExcPending
if Q==0{return 0
}
a:return 0
f:q=4
base.MemoryCopy(m,c+q,d+q,e)
goto g
h:r=36
base.MemoryCopy(m,c+r,d+r,e)
goto i
j:s=68
base.MemoryCopy(m,c+s,d+s,e)
goto k
l:t=100
base.MemoryCopy(m,c+t,d+t,e)
goto m
e:N= *_i32(a,uint32(b)+4)
Fn22058(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn20064(m,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k=84
goto b
n:J=Fn18033(m,w)
a=m.M
if J!=0{K= *_i32(a,uint32(j)+4)
x=K
goto o
}
y=0
goto p
}
func Fn22588(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,s,g,t,k,l,i,h,j,n,u,o,d,p,q,f int32
var v,c,w,x,y,r,z,A,B,C,D,E,F,G,b int32
e=0
s=m.G0
g=s-16
m.G0=g
if l0==e{goto c
}
t= *_i32(a,uint32(l0)+4)
k=t
d:if l2==0{b=e
goto a
}
if l1&2==0{b=e
goto a
}
l= *_i32(a,uint32(l2))
if l==0{b=e
goto a
}
i=l
h=l2
j=e
n=e
e:u=Fn37990(m,8581150,i)
a=m.M
if u!=0{goto f
}
if j!=0{goto g
}
o=h
d=h
h:p=h+20
q= *_i32(a,uint32(p))
if q!=0{i=q
h=p
j=o
n=d
goto e
}
f=0
if d==f{b=f
goto a
}
v= *_i32(a,uint32(d)+4)
if v!=5{b=f
goto a
}
c=Fn18827(m,16,9133288,55)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if c==0{b=f
goto a
}
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=k
x= *_i32(a,uint32(d)+8)
y= *_i32(a,uint32(d)+12)
r=Fn18843(m,x,y,9133288,64)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(c)+8)=r
if r!=0{goto i
}
B= *_i32(a,uint32(c)+12)
Fn18831(m,0,B,9133288,31)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn18829(m,c,9133288,32)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=f
a:m.G0=g+16
return b
c:k=0
goto d
g:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn17929(m,9112421,37,8672122)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(g))=i
Fn17930(m,57,252,9040380,g)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=0
goto a
f:o=j
d=n
goto h
b:return 0
i:A= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+12)=A
b=c
goto a
}
func Fn22883(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,n,b,c,g,j,h,d,o,p,q,r,s,t,u,k int32
var i,v,l,w,x,y,z,A,B,e int32
var C int64
f=0
n=m.G0
b=n-176
m.G0=b
*_u8(a,uint32(l1))=uint8(f)
g=f
h=28167072
c=g
j=h
d:d= *_i32(a,uint32(j))
if d==0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[119]))
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,d,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto c
}
r= *_i32(a,uint32(b)+56)
if r&61440!=16384{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[120]))
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,d,3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto e
}
c:if c==24{goto f
}
g=c+4
h=c+27913264
c=g
j=h
goto d
b:m.G0=b+176
return e
e:k=l0+l1-2
i=0
g:Fn22879(m,8,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
*_u8(a,uint32(k))=uint8(l)
*_i32(a,uint32(b+16))=l
*_i32(a,uint32(b))=d
C= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+8)=C
w=Fn22878(m,l0,l1,9135784,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(k)))
if y!=0{goto h
}
if 10<uint32(i){goto i
}
z= *(*int32)(unsafe.Add(a,_consts[120]))
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,w,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{i=i+1
goto g
}
e=f
goto b
a:return 0
f:e=6410
goto b
h:e=1
goto b
i:e=1
goto b
}
func Fn22936(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,p,e,q,i,b,j,k,r,s,t,l,u,d,v int32
var w,x,y,f,g int32
var n,z,o int64
c= *_i32(a,uint32(l0)+104)
h=7
p= *_i32(a,uint32(l0)+100)
e=Fn22861(m,p,base.I64_extend_i32_u(l1*48))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{g=h
goto b
}
i=(l1-c)*48
if i!=0{goto c
}
d: *_i32(a,uint32(l0)+100)=e
if c<l1{goto e
}
f:g=0
b:return g
a:return 0
c:base.MemoryFill(m,e+c*48,int32(0),i)
goto d
e:b=e+c*48
j=c
g:k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=k
r= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(r))
if s!=0{goto h
}
i:z=int64(*_u32(a,uint32(l0)+156))
o=z
j: *_i64(a,uint32(b))=o
t= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b+24))=t
l=Fn23114(m,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b+28))=1
*_i32(a,uint32(b+16))=l
if l==0{g=h
goto b
}
d= *_i32(a,uint32(l0)+232)
if d!=0{goto k
}
l:f=j+1
*_i32(a,uint32(l0)+104)=f
if l1!=f{b=b+48
j=f
goto g
}
goto f
h:n= *_i64(a,uint32(l0)+80)
if 0<n{o=n
goto j
}
goto i
k:v= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b+32))=v
w= *_i32(a,uint32(d)+76)
*_i32(a,uint32(b+36))=w
x= *_i32(a,uint32(d)+80)
*_i32(a,uint32(b+40))=x
y= *_i32(a,uint32(d)+112)
*_i32(a,uint32(b+44))=y
goto l
}
func Fn23035(m*base.Module,l0 int32)int32{a:=m.M
var av,l,R,aw,ax,n,S,t,T,u,v,U,o,V,W,w int32
var x,y,X,Y,b,z,p,d,f,Z,ay,A,B,g,e,q int32
var az,C,c,r,aA,aa,D,E,F,ab,ac,ad,j,G,ae,aB int32
var aC,af,h,ag,s,H,I,J,aD,aE,K,ah,ai,L,aj,N int32
var aF,ak,al,am,aG int32
var an,k,ao,O,ap,P,aq,Q,ar,as,at,au int64
var i float64
av=m.G0
l=av-16
m.G0=l
an=int64(*_u16(a,uint32(l0)+16))
if int64(1)<<(uint(an)%64)&1125899907104772==0{goto m
}
R=Fn23036(m,l0,l+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto n
}
if R<=0{goto o
}
i= *_f64(a,uint32(l)+8)
if R&2!=0{goto b
}
if base.F64_lt(i,float64(-9.223372036854775e+18))!=0{k=int64(-9223372036854775807-1)
goto c
}
if base.F64_gt(i,float64(9.223372036854775e+18))!=0{k=9223372036854775807
goto c
}
k=base.I64_trunc_sat_f64_s(i)
c:if base.F64_ne(i,float64(0))!=0{goto p
}
q: *_i64(a,uint32(l0))=k
N=4
d:aF=int32(*_u16(a,uint32(l0)+16))
ak=N|aF&-3
*_u16(a,uint32(l0)+16)=uint16(ak)
al=ak
r:am=al&63
s:aG=int32(*_u8(a,uint32(am)+uint32(_consts[121])))
m.G0=l+16
return aG
m:am=base.I32_wrap_i64(an&63)
goto s
n:return 0
o:ax=int32(*_u16(a,uint32(l0)+16))
al=ax
goto r
b: *_f64(a,uint32(l0))=i
N=8
goto d
e:n= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0)+12)
t=int32(*_u8(a,uint32(l0)+18))
T=0
ao=0
u=1
if t==u{goto t
}
v=3-t
U=S& -2
if U<=v{x=v
y=T
goto f
}
o=v
u:V=int32(*_u8(a,uint32(n+o)))
W=base.B2i32(V!=0)
if V!=0{x=o
y=W
goto f
}
w=o+2
if w<U{o=w
goto u
}
x=w
y=W
f:X=1
Y=x^X
b=2
z=y
p=n+t&X
v:d=n+Y
if uint32(d)<=uint32(p){g=p
e=u
goto g
}
f=p
w:Z=int32(*_u8(a,uint32(f)))
ay=int32(*_u8(a,uint32(Z)+uint32(_consts[122])))
if ay&1!=0{goto x
}
switch Z-43{case 0:goto y
default:B=f
case 2:goto z
}
h:g=B
e=u
g:if uint32(d)<=uint32(g){c=g
goto i
}
q=g
A:az=int32(*_u8(a,uint32(q)))
if az!=48{c=q
goto i
}
C=q+b
if uint32(C)<uint32(d){q=C
goto A
}
c=C
i:if uint32(d)<=uint32(c){goto B
}
r=0
O=ao
C:aA=int32(*_i8(a,uint32(r+c)))
aa=aA-48
if 9<uint32(aa){E=r
P=O
F=z
goto D
}
ap=base.I64_extend_i32_u(aa)+O*10
D=r+b
if uint32(c+D)<uint32(d){r=D
O=ap
goto C
}
E=D
P=ap
F=1
D:if 0<=P{ab=F
ac=E
Q=P
goto j
}
if e!=0{goto E
}
aq=int64(-9223372036854775807-1)
F:ad=F
j=E
as=aq
G: *_i64(a,uint32(l0))=as
if j!=0{goto k
}
if g!=c{goto k
}
h= -1
a:ag=b*19
if uint32(j)<uint32(ag){L=h
goto l
}
if uint32(ag)<uint32(j){goto H
}
s=0
H=c
I:I=int32(*_u8(a,uint32(H)))
J=int32(*_u8(a,uint32(s)+uint32(_consts[123])))
aD=base.B2i32(I!=J)
if aD==0{goto J
}
K:if I!=J{goto L
}
aE=int32(*_i8(a,uint32(c+b*18)))
K=aE-56
M:if K<0{L=h
goto l
}
if e!=0{goto N
}
at=int64(-9223372036854775807-1)
O: *_i64(a,uint32(l0))=at
if e!=0{goto P
}
ah=h
Q:if K!=0{goto R
}
ai=ah
S:L=ai
l:aj=L
T:if aj!=0{goto b
}
N=4
goto d
p:if uint64(k-2251799813685248)<18442240474082181120{goto e
}
if base.I64_reinterpret_f64(i)!=base.I64_reinterpret_f64(base.F64_convert_i64_s(k)){goto e
}
goto q
t:Y=S
b=1
z=T
p=n
goto v
x:A=f+b
if uint32(A)<uint32(d){f=A
goto w
}
B=A
goto h
y:B=f+b
goto h
z:g=f+b
e=0
goto g
j:if e!=0{goto U
}
ar=0-Q
V:ad=ab
j=ac
as=ar
goto G
B:ab=1
ac=0
Q=ao
goto j
E:aq=9223372036854775807
goto F
U:ar=Q
goto V
k:if ad!=0{h=z
goto a
}
G=j+c
W:ae=1
aB=int32(*_u8(a,uint32(G)))
aC=int32(*_u8(a,uint32(aB)+uint32(_consts[122])))
if aC&ae==0{h=ae
goto a
}
af=G+b
if uint32(af)<uint32(d){G=af
goto W
}
h=0
goto a
H:if e!=0{goto X
}
au=int64(-9223372036854775807-1)
Y: *_i64(a,uint32(l0))=au
aj=2
goto T
J:if uint32(s)<17{s=s+1
H=H+b
goto I
}
goto K
L:K=(base.I32_extend8_s(I)-base.I32_extend8_s(J))*10
goto M
N:at=9223372036854775807
goto O
P:ah=3
goto Q
R:ai=2
goto S
X:au=9223372036854775807
goto Y
}
func Fn23285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,c,j,b,k,t,u,f,v,g,l,d,n,w,x,h int32
var y,i,o,z,p,q,A,r,B,C,D,E,e int32
s=m.G0
c=s-16
m.G0=c
j=1
b= *_i32(a,uint32(l0)+4)
if uint32(l1)<=uint32(j){goto b
}
f=l1
c: *_i32(a,uint32(l4)+112)=l3
v=255
*_u8(a,uint32(l4)+68)=uint8(v)
*_i32(a,uint32(l4)+64)=f
*_i32(a,uint32(l4)+20)=b
*_i32(a,uint32(l4)+8)=l0
g=0
*_u8(a,uint32(l4)+1)=uint8(g)
l= *_i32(a,uint32(b)+8)
if l!=0{goto d
}
p=j
q=g
e: *_i32(a,uint32(l4)+24)=q
A=1
*_u8(a,uint32(l4))=uint8(A)
*_i32(a,uint32(b)+8)=l4
if l2!=0{goto f
}
E=2
*_u8(a,uint32(l4)+2)=uint8(E)
e=0
a:m.G0=c+16
return e
b:if l1!=0{u= *_i32(a,uint32(b)+48)
f=base.B2i32(u!=0)
goto c
}
*_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=77946
*_i32(a,uint32(c))=8713303
k=11
Fn22847(m,k,9158234,c)
a=m.M
t=m.ExcPending
if t==0{e=k
goto a
}
g:return 0
d:d=l
n=g
h:w= *_i32(a,uint32(d)+64)
if f==w{goto i
}
i=n
j:o= *_i32(a,uint32(d)+24)
if o!=0{d=o
n=i
goto h
}
z= *_i32(a,uint32(b)+8)
p=i|1
q=z
goto e
i:x=int32(*_u8(a,uint32(d)+1))
h=32
y=x|h
*_u8(a,uint32(d)+1)=uint8(y)
*_u8(a,uint32(l4)+1)=uint8(h)
i=h
goto j
f:r=0
*_u8(a,uint32(l4)+2)=uint8(r)
*_u8(a,uint32(l4)+1)=uint8(p)
B= *_i32(a,uint32(b)+84)
if B!=0{e=r
goto a
}
C=Fn23286(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto g
}
e=C
goto a
}
func Fn23309(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,h,f,i,j,k,l,d,c,b,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D int32
var g int64
_,_=y,A
e=0
if l2==e{c=e
goto b
}
h=Fn37997(m,l2)
a=m.M
f=h+1
g=base.I64_extend_i32_u(f)
if l1!=0{goto e
}
k=Fn22859(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
f:if d==0{c=e
goto b
}
if f!=0{goto g
}
h:c=d
b:b= *_i32(a,uint32(l0))
if b!=0{goto i
}
j: *_i32(a,uint32(l0))=c
return
e:i=Fn22872(m,l1,g)
a=m.M
j=m.ExcPending
if j==0{d=i
goto f
}
a:return
g:base.MemoryCopy(m,d,l2,f)
goto h
i:if l1==0{goto c
}
n= *_i32(a,uint32(l1)+356)
if uint32(n)<=uint32(b){goto d
}
o= *_i32(a,uint32(l1)+348)
if uint32(o)<=uint32(b){goto k
}
q= *_i32(a,uint32(l1)+352)
if uint32(b)<uint32(q){goto d
}
r= *_i32(a,uint32(l1)+336)
*_i32(a,uint32(b))=r
*_i32(a,uint32(l1)+336)=b
*_i32(a,uint32(l0))=c
return
c:u= *(*int32)(unsafe.Add(a,_consts[124]))
if u!=0{goto l
}
m:C= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto j
d:s= *_i32(a,uint32(l1)+528)
if s==0{goto c
}
Fn22852(m,l1,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0))=c
return
k:p= *_i32(a,uint32(l1)+344)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l1)+344)=b
*_i32(a,uint32(l0))=c
return
l:v= *(*int32)(unsafe.Add(a,_consts[125]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=B-1
goto m
}
func Fn23374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,j,P,Q,k,R,S,q,T,U,V,e,r,n,s,l int32
var d,f,t,b,u,v,w,x,W,y,z,X,Y,A,B,Z int32
var aa,ab,ac,C,D,ad,E,ae,F,af,G,ag,H,ah,ai,aj int32
var ak,g,h,al,I,J,c,o,K,p,L,am,i int32
var an,N int64
O=m.G0
j=O-16
m.G0=j
an=int64(*_u16(a,uint32(l0)+16))
if int64(1)<<(uint(an)%64)&281474976776193==0{i=0
goto c
}
P=Fn22979(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto f
}
*_i32(a,uint32(l1))=P
k=int32(*_u16(a,uint32(l0)+16))
if k&2==0{goto g
}
R=int32(*_u8(a,uint32(l0)+18))
if R!=1{goto g
}
S= *_i32(a,uint32(l0)+12)
e=S
e: *_i32(a,uint32(l1)+4)=e
if e==0{goto b
}
r= *_i32(a,uint32(l1))
if r==0{goto b
}
n=int32(*_u8(a,uint32(r)))
s=n&15
if 12<uint32(s){goto b
}
l=0
d=j+12
f= *_i32(a,uint32(l1)+4)
if uint32(f)<=uint32(l){goto i
}
b= *_i32(a,uint32(l1))
u=int32(*_u8(a,uint32(b+l)))
v=int32(uint32(u)>>4)
if uint32(u)<=191{g=v
h=1
goto d
}
switch v-12{case 0:goto j
case 1:goto k
case 2:goto l
default:}
C=8
if uint32(f)<=uint32(C){goto m
}
ad=int32(*_u8(a,uint32(b+1)))
if ad!=0{goto n
}
ae=int32(*_u8(a,uint32(b+2)))
if ae!=0{goto o
}
af=int32(*_u8(a,uint32(b+3)))
if af!=0{goto p
}
ag=int32(*_u8(a,uint32(b+4)))
if ag!=0{goto q
}
ah=int32(*_u8(a,uint32(C+b)))
ai=int32(*_u8(a,uint32(b+6)))
aj=int32(*_u8(a,uint32(b+5)))
ak=int32(*_u8(a,uint32(b+7)))
g=ah|(ai<<16|aj<<24|ak<<8)
h=9
d:N=base.I64_extend_i32_u(h)+(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(l))
if uint64(base.I64_extend_i32_u(f))<uint64(N){goto r
}
s:I=g
J=h
t: *_i32(a,uint32(d))=I
c=J
a:if c==0{goto b
}
o= *_i32(a,uint32(j)+12)
if o+c!=e{goto b
}
if o!=0{goto u
}
K=0
v:if K!=0{goto b
}
p=1
if 7<uint32(o){i=p
goto c
}
if n&223!=91{goto w
}
h:L=0
am=Fn23386(m,l1,L,e,1)
a=m.M
if am==L{i=p
goto c
}
b: *_i64(a,uint32(l1))=0
i=0
c:m.G0=j+16
return i
f:return 0
g:if k&16!=0{goto x
}
if k&1!=0{goto b
}
U=Fn22983(m,l0,1)
a=m.M
V=m.ExcPending
if V!=0{goto f
}
e=U
goto e
x:q= *_i32(a,uint32(l0)+12)
if k&1024==0{e=q
goto e
}
T= *_i32(a,uint32(l0))
e=T+q
goto e
i:t=0
*_i32(a,uint32(d))=t
c=t
goto a
l:A=4
if uint32(f)<=uint32(A){goto y
}
Z=int32(*_u8(a,uint32(A+b)))
aa=int32(*_u8(a,uint32(b+2)))
ab=int32(*_u8(a,uint32(b+1)))
ac=int32(*_u8(a,uint32(b+3)))
g=Z|(aa<<16|ab<<24|ac<<8)
h=5
goto d
k:y=2
if uint32(f)<=uint32(y){goto z
}
X=int32(*_u8(a,uint32(y+b)))
Y=int32(*_u8(a,uint32(b+1)))
g=X|Y<<8
h=3
goto d
j:w=1
if!(uint32(f)<=uint32(w)){W=int32(*_u8(a,uint32(w+b)))
g=W
h=2
goto d
}
x=0
*_i32(a,uint32(d))=x
c=x
goto a
z:z=0
*_i32(a,uint32(d))=z
c=z
goto a
y:B=0
*_i32(a,uint32(d))=B
c=B
goto a
m:D=0
*_i32(a,uint32(d))=D
c=D
goto a
n:E=0
*_i32(a,uint32(d))=E
c=E
goto a
o:F=0
*_i32(a,uint32(d))=F
c=F
goto a
p:G=0
*_i32(a,uint32(d))=G
c=G
goto a
q:H=0
*_i32(a,uint32(d))=H
c=H
goto a
r:al= *_i32(a,uint32(l1)+40)
if uint64(base.I64_extend_i32_u(f-al))<uint64(N){I=l
J=0
goto t
}
goto s
u:K=base.B2i32(uint32(s)<=2)
goto v
w:if uint32((n-58)&255)<246{i=p
goto c
}
goto h
goto h
}
func Fn23446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,c,h,i,j,k,e,f,l,n,o,b,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_=A,C
if l2==0{goto d
}
g= *_i32(a,uint32(l2))
d= *_i32(a,uint32(l1))
c=Fn23563(m,l0,l1,g,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto e
}
k= *_i32(a,uint32(l2))
e=k*48
if e!=0{goto f
}
g:l=int32(*_u8(a,uint32(c)+20))
n=int32(*_u8(a,uint32(l2)+20))
o=l|n&64
*_u8(a,uint32(c)+20)=uint8(o)
b= *_i32(a,uint32(l0))
if b==0{goto b
}
p= *_i32(a,uint32(b)+356)
if uint32(p)<=uint32(l2){goto c
}
q= *_i32(a,uint32(b)+348)
if uint32(q)<=uint32(l2){goto h
}
s= *_i32(a,uint32(b)+352)
if uint32(l2)<uint32(s){goto c
}
t= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l2))=t
*_i32(a,uint32(b)+336)=l2
return c
d:return l1
a:return 0
e:i= *_i32(a,uint32(l0))
Fn23321(m,i,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return l1
f:f=8
base.MemoryCopy(m,c+d*48+f,l2+f,e)
goto g
b:w= *(*int32)(unsafe.Add(a,_consts[124]))
if w!=0{goto i
}
j:E= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[E].(func(*base.Module,int32))(m,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return c
c:u= *_i32(a,uint32(b)+528)
if u==0{goto b
}
Fn22852(m,b,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return c
h:r= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l2))=r
*_i32(a,uint32(b)+344)=l2
return c
i:x= *(*int32)(unsafe.Add(a,_consts[125]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=D-1
goto j
}
func Fn23488(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,j,i,d,b,k,e,f,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,g,D,E,F,c int32
_,_=x,z
h=0
j=Fn37997(m,l1)
a=m.M
i=Fn37984(m,l1,95,j+1)
a=m.M
if i==0{c=h
goto b
}
d=i-l1
b=Fn22872(m,l0,base.I64_extend_i32_s(d)+1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{c=h
goto b
}
if d!=0{goto f
}
g:e=0
*_u8(a,uint32(b+d))=uint8(e)
f=Fn23050(m,l0,b,e)
a=m.M
if l0==e{goto d
}
l= *_i32(a,uint32(l0)+356)
if uint32(l)<=uint32(b){goto e
}
n= *_i32(a,uint32(l0)+348)
if uint32(n)<=uint32(b){goto h
}
p= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(p){goto e
}
q= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=q
*_i32(a,uint32(l0)+336)=b
c:g=0
if f==g{c=g
goto b
}
D=int32(*_u8(a,uint32(f)+43))
if D!=1{c=g
goto b
}
E=Fn23628(m,l0,f,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
b:return c
a:return 0
f:base.MemoryCopy(m,b,l1,d)
goto g
d:t= *(*int32)(unsafe.Add(a,_consts[124]))
if t!=0{goto i
}
j:B= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
e:r= *_i32(a,uint32(l0)+528)
if r==0{goto d
}
Fn22852(m,l0,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
h:o= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=o
*_i32(a,uint32(l0)+344)=b
goto c
i:u= *(*int32)(unsafe.Add(a,_consts[125]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=A-1
goto j
}
func Fn23741(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,e,f,c,i,j,g,k,b,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,d int32
_,_=x,z
h=int32(*_u16(a,uint32(l1)+48))
if l2<=h{d=0
goto c
}
e=7
f=(l2+e)& -8
c=Fn22872(m,l0,base.I64_extend_i32_u(f<<2))
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if c==0{d=e
goto c
}
j=int32(*_u16(a,uint32(l1)+48))
g=j<<2
if g!=0{goto f
}
g:b= *_i32(a,uint32(l1)+52)
if b==l1+60{goto a
}
if l0==0{goto d
}
l= *_i32(a,uint32(l0)+356)
if uint32(l)<=uint32(b){goto e
}
n= *_i32(a,uint32(l0)+348)
if uint32(n)<=uint32(b){goto h
}
p= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(p){goto e
}
q= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=q
*_i32(a,uint32(l0)+336)=b
a: *_u16(a,uint32(l1)+48)=uint16(f)
*_i32(a,uint32(l1)+52)=c
d=0
c:return d
b:return 0
f:k= *_i32(a,uint32(l1)+52)
base.MemoryCopy(m,c,k,g)
goto g
d:if b==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[124]))
if t!=0{goto i
}
j:B= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
e:r= *_i32(a,uint32(l0)+528)
if r==0{goto d
}
Fn22852(m,l0,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
h:o= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=o
*_i32(a,uint32(l0)+344)=b
goto a
i:u= *(*int32)(unsafe.Add(a,_consts[125]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=A-1
goto j
}
func Fn23762(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,p,q,r,s,t,u,v,w,x,h,i,e,d,y int32
var f,j,k,z,g,l,A,n,B,C,b int32
c=0
o=int32(*_i16(a,uint32(l0)+20))
p=int32(*_i16(a,uint32(l1)+20))
if o<=p{goto f
}
q=int32(*_i16(a,uint32(l0)+22))
r=int32(*_i16(a,uint32(l1)+22))
if!(q<=r){return 0
}
f:s=int32(*_u16(a,uint32(l0)+24))
t=int32(*_u16(a,uint32(l1)+24))
if uint32(t)<=uint32(s){goto b
}
u= *_i32(a,uint32(l0)+32)
v= *_i32(a,uint32(l1)+32)
if u!=v{goto b
}
w=int32(*_u16(a,uint32(l0)+46))
if w!=0{goto b
}
x=int32(*_u16(a,uint32(l1)+46))
if x==0{goto c
}
b:h=int32(*_u16(a,uint32(l1)+46))
i=int32(*_u16(a,uint32(l0)+46))
if uint32(i)<uint32(h){b=c
goto a
}
e=int32(*_u16(a,uint32(l0)+44))
d=int32(*_u16(a,uint32(l1)+44))
if d-h<=e-i{b=c
goto a
}
if e!=0{goto g
}
d:B=int32(*_u8(a,uint32(l0)+40))
if B&64==0{goto c
}
C=int32(*_u8(a,uint32(l1)+40))
if C&64==0{b=c
goto a
}
c:b=1
a:return b
g:y= *_i32(a,uint32(l0)+52)
f=e
h:j=f-1
k= *_i32(a,uint32(y+j<<2))
if k==0{goto e
}
if d==0{b=c
goto a
}
z= *_i32(a,uint32(l1)+52)
g=z+(d<<2-4)
l=d+1
i:A= *_i32(a,uint32(g))
if A==k{goto e
}
n=l-1
if 2<=n{g=g-4
l=n
goto i
}
b=c
goto a
e:if 1<f{f=j
goto h
}
goto d
goto d
}
func Fn23911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,d,g,c,b,x,y,z,k,l,n,h,i,o,p,q int32
var r,j,e,s,A,B,t,u,C,v,f int32
w=m.G0
d=w-16
*_i32(a,uint32(d)+12)=l2
g=l0
c=l1
b=0
b:x=int32(*_u8(a,uint32(c)+1))
y=int32(*_i8(a,uint32(c)+2))
z=int32(*_u16(a,uint32(y<<1)+uint32(_consts[129])))
k=int32(*_u8(a,uint32(c)+3))
l=int32(*_u8(a,uint32(c)))
if l==48{goto c
}
n=l-49
h=g
i=n
o=0
d:p=int32(*_u8(a,uint32(h)))
if uint32((p-58)&255)<246{f=b
goto a
}
q=1
r=o*10+p-48
if i&255!=0{h=h+q
i=i-q
o=r
goto d
}
j=g+n&255+1
e=r
e:if e<base.I32_extend8_s(x-48){f=b
goto a
}
if z<e{f=b
goto a
}
if k==0{goto f
}
B=int32(*_u8(a,uint32(j)))
if k!=B{f=b
goto a
}
t= *_i32(a,uint32(d)+12)
u=4
*_i32(a,uint32(d)+12)=t+u
C= *_i32(a,uint32(t))
*_i32(a,uint32(C))=e
v=1
g=j+v
c=c+u
b=b+v
goto b
g:return f
a:goto g
c:j=g
e=0
goto e
f:s= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=s+4
A= *_i32(a,uint32(s))
*_i32(a,uint32(A))=e
f=b+1
goto a
}
func Fn24032(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,o,b,p,q,d,r,e,s,f,t,u,v,w,x int32
var c,g,y,z,A,B,C,D,E,F,G,H,h,i,j,k int32
_,_=C,E
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-112
m.G0=b
*_i32(a,uint32(b)+4)=l2
p=Fn22857(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto e
}
h=0
i= *_i32(a,uint32(l0)+160)
if i==h{goto b
}
j=i
k=h
f: *_i32(a,uint32(j))=k
b:m.G0=b+112
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:d=0
*_u16(a,uint32(b)+28)=uint16(d)
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e= *_i32(a,uint32(b)+12)
if e==0{goto c
}
s= *_i32(a,uint32(b)+24)
f=0
*_u8(a,uint32(e+s))=uint8(f)
t= *_i32(a,uint32(b)+20)
if t==f{goto c
}
u=int32(*_u8(a,uint32(b)+29))
if u&4!=0{goto c
}
v=Fn22875(m,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
g:g= *_i32(a,uint32(l0)+160)
if g!=0{j=g
k=c
goto f
}
if c==0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[124]))
if y!=0{goto h
}
i:G= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
c:x= *_i32(a,uint32(b)+12)
c=x
goto g
h:z= *(*int32)(unsafe.Add(a,_consts[125]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[126]))
*(*int32)(unsafe.Add(a,_consts[126]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=F-1
goto i
}
func Fn24356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,p,b,c,q,f,r,g,s,l,n,h,t,u,v,i int32
var d,w,o,x,y,z,A,B,e,C,k,D,E int32
var F,G int64
_=s
j=0
p=m.G0
b=p-288
m.G0=b
*_i32(a,uint32(l4))=j
c= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(c)+160)
f=Fn14031(m,q,l2,l3,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
s=base.B2i32(g<=f)
if g<=f{goto f
}
l=g
g: *_i32(a,uint32(l4))=l
if g<=f{i=j
goto c
}
n=81
h= *(*int32)(unsafe.Add(a,_consts[35]))
if h==6{i=n
goto c
}
if h==27{i=n
goto c
}
t=Fn25408(m,h,b+32,256)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=t
Fn24486(m,l1,8626955,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+1620)=h
d=56
h:w=int32(*_u8(a,uint32(l1)+1075))
if w&64==0{e=d
goto b
}
o= *_i32(a,uint32(l1)+2064)
if o!=0{goto i
}
d:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+8)
if z<=0{e=d
goto b
}
A= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l3
Fn24491(m,l1,l0,8441184,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=d
b:if e!=0{goto e
}
C=int32(*_u8(a,uint32(c)+317))
if C&1!=0{goto e
}
k=l1+1096
Fn25425(m,k)
a=m.M
F= *_i64(a,uint32(k)+8)
*_i64(a,uint32(c)+304)=F
G= *_i64(a,uint32(k))
*_i64(a,uint32(c)+296)=G
D=int32(*_u8(a,uint32(c)+317))
E=D|1
*_u8(a,uint32(c)+317)=uint8(E)
e:m.G0=b+288
return e
c:if l1==0{e=i
goto b
}
d=i
goto h
a:return 0
f:l=f
goto g
i:x= *_i32(a,uint32(o)+4)
if x<=0{e=d
goto b
}
goto d
goto d
}
func Fn24369(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,l,n,o,p,e,c,q,r,d,s,t,f int32
var u,v,w,x,y,g,z,h,A,B,C,D,E int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
b=k-16
m.G0=b
l=int32(*_u8(a,uint32(l0)+17))
if l&1!=0{goto e
}
o=1
*_u8(a,uint32(l2))=uint8(o)
p= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(p)+8)
if e!=0{goto f
}
g:if l1==0{goto a
}
z=int32(*_u8(a,uint32(l1)+1075))
if z&64==0{goto a
}
h= *_i32(a,uint32(l1)+2064)
if h!=0{goto h
}
if l0==0{goto a
}
i:B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(B)+8)
if C<=0{goto a
}
D=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=0
Fn24491(m,l1,l0,9093434,b)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
a:m.G0=b+16
return 0
d:base.Wasm_trap_unreachable()
for{}
e:n=1
*_u8(a,uint32(l2))=uint8(n)
goto a
f:c=e
j:q=0
*_u8(a,uint32(b)+15)=uint8(q)
r=int32(*_u8(a,uint32(c)+184))
if r&2!=0{goto b
}
d= *_i32(a,uint32(c)+160)
if d==0{goto b
}
s= *_i32(a,uint32(d))
t= *_i32(a,uint32(s)+20)
f=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,d,l1,b+15)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
*_i32(a,uint32(c)+168)=f
if f==0{goto k
}
l:w=int32(*_u8(a,uint32(c)+184))
x=w|2
*_u8(a,uint32(c)+184)=uint8(x)
b:g= *_i32(a,uint32(c))
if g!=0{c=g
goto j
}
goto g
c:return 0
m:y=0
*_u8(a,uint32(l2))=uint8(y)
goto b
k:v=int32(*_u8(a,uint32(b)+15))
if v&1==0{goto m
}
goto l
h:if l0==0{goto a
}
A= *_i32(a,uint32(h)+4)
if 0<A{goto i
}
goto a
goto a
}
func Fn24760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,q,k,r,s,t,u,v,l,w,n,x,y,o,z,A int64
var e,f,B,C,p,d,K,L,N,h,D,E int64
var i,b,g,O,P,Q,R,S,F,G,H,T,U,V,I,W int32
var X,Y,c,Z,aa,ab,ac,ad,ae,af,J,ag,ah int32
_=ag
j=0
i=m.G0
b=i+ -64
m.G0=b
g= *_i32(a,uint32(l0)+16)
if g==0{goto e
}
q= *_i64(a,uint32(g)+224)
if 0<q{goto f
}
O= *_i32(a,uint32(g)+232)
if O<=0{goto e
}
if q!=0{goto f
}
d=0
b:if 0<=d{goto g
}
S= *_i32(a,uint32(l0)+8)
if uint32(S)<7{goto j
}
F=1
k:G=l0+1096
Fn25425(m,G)
a=m.M
switch F-1{case 0:H=1360
goto h
case 1:goto l
default:h=0
}
m:T= *_i32(a,uint32(l0)+8)
if T==4{goto n
}
D= *_i64(a,uint32(l0)+136)
E= *_i64(a,uint32(l0)+120)
if E!= -1{goto o
}
*_i64(a,uint32(b)+24)=D
*_i64(a,uint32(b)+16)=h
Fn24486(m,l0,9026564,i+-48)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
i: *_i32(a,uint32(l3))=28
c= *_i32(a,uint32(l0)+16)
if c==0{goto g
}
Z= *_i32(a,uint32(l0)+8)
if 8<=uint32(Z){goto p
}
J=28
q:ag=Fn24743(m,l0,J,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
g:m.G0=b- -64
return base.I32_wrap_i64(int64(uint64(d)>>63))
d:d=p
goto b
e:Q= *_i32(a,uint32(l0)+8)
if 7<=uint32(Q){goto r
}
u=0
v= *_i64(a,uint32(l0)+960)
if v<=u{goto s
}
l=v
t:w=Fn24820(m,l0,l1,2)
a=m.M
if l==w{goto u
}
n=l-w
v:x= *_i64(a,uint32(l0)+952)
if x==0{e=u
f=n
goto w
}
y=n
o=x
x:z=Fn24820(m,l0,l1,1)
a=m.M
if z==o{goto y
}
A=o-z
z:e=A
f=y
w:if f==0{goto A
}
if f<e{goto B
}
B=e
C:if e==0{goto D
}
C=B
E:p=C
goto d
f:k= *_i64(a,uint32(g)+256)
if k<=0{p=j
goto d
}
P=Fn24802(m,l0)
a=m.M
r=Fn25426(m,P,g+224)
a=m.M
if k==r{goto F
}
s=k-r
G:d=s
goto b
F:s= -1
goto G
r:t= *_i64(a,uint32(l0)+952)
if t==0{goto H
}
R=int32(*_u8(a,uint32(l0)+1072))
if R&1==0{y=j
o=t
goto x
}
p=j
goto d
H:d=0
goto b
s:l=300000
goto t
u:n= -1
goto v
y:A= -1
goto z
A:d=e
goto b
B:B=f
goto C
D:C=f
goto E
j:F=2
goto k
h:K=Fn25427(m,G,l0+1112)
a=m.M
L= *_i64(a,uint32(l0+H))
N=base.I64_div_s(K-L,int64(1000))
h=N
goto m
l:H=1368
goto h
n:U= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(U)+440)
*_i64(a,uint32(b)+8)=h
if V&16777216!=0{goto I
}
I=8842769
J: *_i32(a,uint32(b))=I
Fn24486(m,l0,8599684,b)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
goto i
I:I=8724337
goto J
c:return 0
o: *_i64(a,uint32(i+-16))=E
*_i64(a,uint32(b)+40)=D
*_i64(a,uint32(b)+32)=h
Fn24486(m,l0,9026633,i+-32)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
goto i
p:if c==0{goto a
}
switch int32(2){case 0:goto K
case 1:goto L
case 2:goto M
default:}
a:ae=1
*_u8(a,uint32(l2))=uint8(ae)
af= *_i32(a,uint32(l3))
J=af
goto q
M:ac=Fn24323(m,c)
a=m.M
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=ad|4
goto a
L:ab= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=ab|4
goto a
K:aa= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=aa& -5
goto a
}
func Fn24794(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ax,f,ac,h,g,ay,ad,N,O,az,o,ae,af,ag,ah,aA int32
var ai,aj,E,k,p,q,b,d,P,Q,ak,al,am,aB,an,i int32
var R,ao,r,l,ap,s,t,u,v,F,G,S,T,H,aC,aD int32
var w,x,c,e,U,V,aq,ar,as,aE,at,j,W,au,y,n int32
var av,z,A,B,C,I,J,X,Y,K,L,aF,Z,aa,aw,aG int32
var ab,aH,aI,aJ,D int32
var aK,aL int64
ax=m.G0
f=ax-80
m.G0=f
ac=2
h= *_i32(a,uint32(l1)+4)
if h==0{D=ac
goto a
}
g= *_i32(a,uint32(l1)+8)
if g==0{D=ac
goto a
}
ay=int32(*_u8(a,uint32(h)))
if ay==91{goto s
}
if l2==0{goto h
}
w=l1+12
x=l1+20
c=0
if w!=0{goto t
}
u:if x!=0{goto v
}
w:if g==0{z=c
A=c
B=c
C=c
goto b
}
e=c
x:U=h+e
V=int32(*_u8(a,uint32(U)))
if V==0{goto y
}
if uint32((V-48)&255)<10{goto i
}
switch V-37{case 0:goto z
default:z=e
A=e
B=c
C=c
case 9,21,28,29,30,31,32,33,60,61,62,63,64,65:goto i
}
b:if g!=A{K=c
goto f
}
I=z
J=B
X=C
j:if w==0{goto k
}
if I==0{goto k
}
*_i32(a,uint32(w)+4)=I
*_i32(a,uint32(w))=h
k:Y=1
if x==0{K=Y
goto f
}
if J==0{K=Y
goto f
}
*_i32(a,uint32(x)+4)=J
*_i32(a,uint32(x))=X
K=Y
f:if K==0{goto h
}
L= *_i32(a,uint32(l1)+8)
if uint32(L)<=45{goto A
}
aJ=1
*_u8(a,uint32(l1)+46)=uint8(aJ)
l:D=0
a:m.G0=f+80
return D
s:ad=1
*_i32(a,uint32(f)+76)=h+ad
N=f+76
O=f+16
az= *_i32(a,uint32(N))
*_i64(a,uint32(O))=0
o=0
B:ae=o+az
af=int32(*_u8(a,uint32(ae)))
if af==0{goto m
}
if af==93{goto m
}
ag=1
ah=o+ag
if uint32(ah)<=uint32(g-ad){o=ah
goto B
}
ai=ag
C:aj=ai
D:if aj==0{goto E
}
F:D=3
goto a
G:aD=1
*_u8(a,uint32(l1)+46)=uint8(aD)
goto l
H:if o==0{goto I
}
aA= *_i32(a,uint32(N))
*_i32(a,uint32(O))=aA
*_i32(a,uint32(O)+4)=o
*_i32(a,uint32(N))=ae
ai=0
goto C
m:goto H
I:aj=2
goto D
E:E= *_i32(a,uint32(f)+16)
k= *_i32(a,uint32(f)+20)
p=l1+12
q=l1+20
b=0
if p!=0{goto J
}
K:if q!=0{goto L
}
M:if k==0{s=b
t=b
u=b
v=b
goto c
}
d=b
N:P=E+d
Q=int32(*_u8(a,uint32(P)))
if Q==0{goto O
}
if uint32((Q-48)&255)<10{goto n
}
switch Q-37{case 0:goto P
default:s=d
t=d
u=b
v=b
case 9,21,28,29,30,31,32,33,60,61,62,63,64,65:goto n
}
c:if k!=t{H=b
goto g
}
F=s
G=u
S=v
o:if p==0{goto p
}
if F==0{goto p
}
*_i32(a,uint32(p)+4)=F
*_i32(a,uint32(p))=E
p:T=1
if q==0{H=T
goto g
}
if G==0{H=T
goto g
}
*_i32(a,uint32(q)+4)=G
*_i32(a,uint32(q))=S
H=T
g:if H!=0{goto G
}
aK= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(f))=base.I64_rotl(aK,int64(32))
Fn24486(m,l0,9561724,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto Q
}
goto F
J: *_i64(a,uint32(p))=0
goto K
L: *_i64(a,uint32(q))=0
goto M
P:al=1
am=int32(*_u8(a,uint32(P+al)))
if am!=50{goto R
}
aB=int32(*_u8(a,uint32(P+2)))
an=53-aB
S:if an!=0{goto T
}
i=d+3
U:R=i+E
if uint32(k)<=uint32(i){s=d
t=i
u=b
v=R
goto c
}
ao=k-i
r=b
V:l=int32(*_u8(a,uint32(r+(E+i))))
if l==0{goto q
}
if uint32((l&223-65)&255)<26{goto d
}
if uint32((l-48)&255)<10{goto d
}
if uint32(l-45)<2{goto d
}
if l==126{goto d
}
if l!=95{goto q
}
d:ap=r+1
if ao!=ap{r=ap
goto V
}
F=d
G=ao
S=R
goto o
W:F=k
G=b
S=b
goto o
O:s=d
t=d
u=b
v=b
goto c
n:ak=d+1
if k!=ak{d=ak
goto N
}
goto W
R:an=50-am
goto S
T:i=d+al
goto U
q:s=d
t=i+r
u=r
v=R
goto c
Q:return 0
h:aL= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l1)+12)=aL
goto l
t: *_i64(a,uint32(w))=0
goto u
v: *_i64(a,uint32(x))=0
goto w
z:ar=1
as=int32(*_u8(a,uint32(U+ar)))
if as!=50{goto X
}
aE=int32(*_u8(a,uint32(U+2)))
at=53-aE
Y:if at!=0{goto Z
}
j=e+3
aa:W=j+h
if uint32(g)<=uint32(j){z=e
A=j
B=c
C=W
goto b
}
au=g-j
y=c
ab:n=int32(*_u8(a,uint32(y+(h+j))))
if n==0{goto r
}
if uint32((n&223-65)&255)<26{goto e
}
if uint32((n-48)&255)<10{goto e
}
if uint32(n-45)<2{goto e
}
if n==126{goto e
}
if n!=95{goto r
}
e:av=y+1
if au!=av{y=av
goto ab
}
I=e
J=au
X=W
goto j
ac:I=g
J=c
X=c
goto j
y:z=e
A=e
B=c
C=c
goto b
i:aq=e+1
if g!=aq{e=aq
goto x
}
goto ac
X:at=50-as
goto Y
Z:j=e+ar
goto aa
r:z=e
A=j+y
B=y
C=W
goto b
A:if L!=0{goto ad
}
ae:Z=0
aa=16
aw=f+aa
*_u8(a,uint32(aw+L))=uint8(Z)
aG=m.G0
ab=aG-aa
m.G0=ab
aH=Fn25401(m,1,aw,ab+12)
a=m.M
m.G0=ab+aa
aI=base.B2i32(Z<aH)^1
*_u8(a,uint32(l1)+46)=uint8(aI)
D=Z
goto a
ad:aF= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,f+16,aF,L)
goto ae
}
func Fn25007(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,B,C,D,h,e,E,q,i,j,k,l,r,s,F,G int32
var t,b,H,u,v,I,J,n,K,w,o,L,N,f,c,O int32
var P,x,y,Q,z,g,A,R,S,T,U,d int32
p=0
B=m.G0
C=m.G4
if B-C<65536{goto e
}
D=m.G0
h=D-16
m.G0=h
e= *_i32(a,uint32(l2))
if e==0{d=p
goto a
}
E=int32(*_u8(a,uint32(l1)+204))
if E&1!=0{d=p
goto a
}
f:q= *_i32(a,uint32(e))
if q==0{goto g
}
j=q
l=e
i=j
k=l
h:r= *_i32(a,uint32(i))
if r!=0{j=r
l=i
i=j
k=l
goto h
}
s=Fn25007(m,l0,l1,k)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if s!=0{d=s
goto a
}
G= *_i32(a,uint32(k))
if G==0{goto f
}
d=0
a:m.G0=h+16
return d
e:base.Wasm_trap_unreachable()
for{}
g:t= *_i32(a,uint32(e)+20)
b=e+4
H= *_i32(a,uint32(b)+4)
if H!=0{goto i
}
u=2
if t!=u{goto c
}
v=u
j:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(b)+4)
n=Fn25009(m,l0,l1,v,I,J,h+12)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if n!=0{goto k
}
w=0
l:if w!=0{d=n
goto a
}
o= *_i32(a,uint32(h)+12)
if o==0{goto c
}
L= *_i32(a,uint32(b)+4)
if o==L{goto m
}
f= *_i32(a,uint32(b)+4)
c=f-o
if uint32(f)<uint32(c){goto n
}
if c==f{goto o
}
if c==0{goto p
}
if c!=0{goto q
}
r: *_i32(a,uint32(b)+4)=c
Q= *_i32(a,uint32(b))
z=0
*_u8(a,uint32(Q+c))=uint8(z)
g=z
d:if g!=0{d=g
goto a
}
c:A=0
R= *_i32(a,uint32(b)+4)
if R!=0{d=A
goto a
}
Fn25153(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[T].(func(*base.Module,int32))(m,e)
a=m.M
U=m.ExcPending
if U==0{*_i32(a,uint32(l2))=0
d=A
goto a
}
b:return 0
i:v=t
goto j
k:w=base.B2i32(n!=81)
goto l
m:Fn25153(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto c
n:g=43
goto d
o:g=0
goto d
p:if f!=0{goto s
}
t:x=0
*_i32(a,uint32(b)+4)=x
g=x
goto d
s:O= *_i32(a,uint32(b))
P=0
*_u8(a,uint32(O))=uint8(P)
goto t
q:y= *_i32(a,uint32(b))
base.MemoryCopy(m,y,y+(f-c),c)
goto r
}
func Fn25116(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,c,n,o,d,e,f,g,h,i,j,k,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
_=y
l=m.G0
b=l-32
m.G0=b
if l2!=31{goto b
}
c= *_i32(a,uint32(l0)+16)
n=31
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(n)
o=64255
*_u16(a,uint32(l1)+uint32(_consts[132]))=uint16(o)
d=int32(*_u16(a,uint32(l1)+uint32(_consts[133])))
e=8
f=(d<<(uint(e)%32)|int32(uint32(d)>>(uint(e)%32)))&65535
g=int32(*_u16(a,uint32(l1)+uint32(_consts[134])))
h=l1+7212
*_i32(a,uint32(l1)+uint32(_consts[135]))=h
i=8
j=(g<<(uint(i)%32)|int32(uint32(g)>>(uint(i)%32)))&65535
*_u8(a,uint32(l1)+uint32(_consts[136]))=uint8(j)
k=8
p=int32(uint32(f)>>(uint(k)%32))
*_u8(a,uint32(l1)+uint32(_consts[137]))=uint8(p)
*_u8(a,uint32(l1)+uint32(_consts[138]))=uint8(f)
*_i32(a,uint32(l1)+uint32(_consts[139]))=l1+7221
q=61695
*_u16(a,uint32(l1)+uint32(_consts[140]))=uint16(q)
r=int32(uint32(j)>>(uint(k)%32))
*_u8(a,uint32(l1)+uint32(_consts[141]))=uint8(r)
Fn25117(m,l0,62,l1+7214,7)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c)+216)
u=Fn14035(m,t,h,3,16384)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{goto d
}
c:y=Fn25118(m,l0,l1,l1+7215,4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c)+216)
B=Fn14035(m,A,l1+7219,2,16384)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b))=D
Fn24486(m,l0,9537630,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+32
return
a:return
d:w= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+16)=w
Fn24486(m,l0,9537630,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn25128(m*base.Module,l0 int32)int32{a:=m.M
var r,b,j,s,t,u,k,h,v,l,c,f,w,i,g,x int32
var n,y,z,A,o,B,e,C,p int32
var d,q,D,E int64
_=C
r=m.G0
b=r-32
m.G0=b
j= *_i32(a,uint32(l0)+280)
s=Fn24802(m,j)
a=m.M
d=Fn24396(m,j,s)
a=m.M
if d<0{goto d
}
k=3
if 3599998<uint64(d-1){c=k
f=15
goto b
}
h=base.I32_div_u_s(base.I32_wrap_i64(d)+500,int32(1000))
if uint64(d)<14500{c=k
f=h
goto b
}
v=base.I32_div_u_s(h&65535,int32(5))
if 254499<uint64(d){goto e
}
l=v
f:c=l
f=h
b: *_i32(a,uint32(l0)+296)=c
w=base.I32_div_u_s(f&65535,c)
if uint32(f)<uint32(c){goto g
}
i=w
h: *_i32(a,uint32(l0)+292)=i
g= *_i32(a,uint32(l0)+280)
if g==0{goto a
}
x=int32(*_u8(a,uint32(g)+1075))
if x&64==0{goto a
}
n= *_i32(a,uint32(g)+2064)
if n!=0{goto i
}
c:z= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(b+20))=c
*_i32(a,uint32(b+16))=i
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b))=z
Fn24489(m,g,9095962,b)
a=m.M
A=m.ExcPending
if A!=0{goto j
}
a:o=0
B=m.G0
e=B-16
m.G0=e
*_i64(a,uint32(e)+8)=0
q=1000000000
C=Fn37745(m,o,q,e+8)
a=m.M
D= *_i64(a,uint32(e)+8)
E=base.I64_div_u_s(D,q)
m.G0=e+16
*_i64(a,uint32(l0)+304)=E
p=o
k:m.G0=b+32
return p
d:t= *_i32(a,uint32(l0)+280)
Fn24486(m,t,8453795,0)
a=m.M
u=m.ExcPending
if u==0{p=28
goto k
}
j:return 0
e:l=50
goto f
g:i=1
goto h
i:y= *_i32(a,uint32(n)+4)
if y<=0{goto a
}
goto c
goto c
}
func Fn25166(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,o,p,I,g,q,r,d,h,s,b,c,t,u,v,J int32
var K,L,w,N,O,P,x,Q,R,y,S,T,U,z,V,W int32
var X,i,j,k,A,l,B,C,Y,n,D,E,F,G,e,H int32
var Z,aa,ab,ac,ad int32
f=0
o= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(l0)+62))
I=int32(*_u8(a,uint32(p)+uint32(_consts[142])))
g=I&l1
q=o+g<<2
r= *_i32(a,uint32(q))
if r==f{F=l1
G=l2
e=g
H=f
}else{d=l1
h=l2
s=o
b=g
c=f
t=p
u=q
v=r
for{J= *_i32(a,uint32(l0)+8)
K=int32(*_u8(a,uint32(J+b)))
if uint32(K)<uint32(c&255){*_i32(a,uint32(u))=h
L= *_i32(a,uint32(l0)+8)
w=L+b
N=int32(*_u8(a,uint32(w)))
O=N^c
*_u8(a,uint32(w))=uint8(O)
P= *_i32(a,uint32(l0)+8)
x=P+b
Q=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(x))=uint8(c)
R= *_i32(a,uint32(l0)+4)
y=R+b
S=int32(*_u8(a,uint32(y)))
T=S^d
*_u8(a,uint32(y))=uint8(T)
U= *_i32(a,uint32(l0)+4)
z=U+b
V=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(z))=uint8(d)
W= *_i32(a,uint32(l0))
X=int32(*_u8(a,uint32(l0)+62))
i=d^V
j=v
k=W
A=c^Q
l=X
}else{i=d
j=h
k=s
A=c
l=t
}
B=1
C=A+B
Y=int32(*_u8(a,uint32(l)+uint32(_consts[142])))
n=Y&(b+B)
D=k+n<<2
E= *_i32(a,uint32(D))
if E!=0{d=i
h=j
s=k
b=n
c=C
t=l
u=D
v=E
continue
}
break
break
}
F=i
G=j
e=n
H=C
}
Z= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(Z+e))=uint8(F)
aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa+e<<2))=G
ab= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ab+e))=uint8(H)
ac=int32(*_u16(a,uint32(l0)+60))
ad=ac+1
*_u16(a,uint32(l0)+60)=uint16(ad)
return
}
func Fn25499(m*base.Module,l0 int32)int32{a:=m.M
var D,E,F,b,i,G,c,H,I,n,J,o,e,K,p,L int32
var f,N,j,O,P,q,r,s,Q,t,R,u,g,S,T,v int32
var w,x,U,d,V,W,y,X,k,Y,h int32
var z,Z,A,l,B,C,aa int64
D=m.G0
E=m.G4
if D-E<65536{goto e
}
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i=Fn25490(m,l0,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if i<=0{h=i
goto c
}
c=i
f:H= *_i32(a,uint32(b)+12)
I= *_i32(a,uint32(l0)+1352)
n= *_i32(a,uint32(l0)+1220)
if n!=0{goto g
}
J= *_i32(a,uint32(l0)+1216)
o=J
h:e=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,H,c,0,I)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if e<0{goto i
}
if e==0{goto a
}
f= *_i32(a,uint32(l0)+328)
if f==0{goto a
}
N=int32(*_u8(a,uint32(f)+8))
if N!=0{goto a
}
j= *_i32(a,uint32(f))
if c!=j+9{goto a
}
z=int64(*_i32(a,uint32(f)+4))
O= *_i32(a,uint32(l0)+1516)
*_i32(a,uint32(l0)+1516)=O-j
P= *_i32(a,uint32(l0)+24)
if P==0{goto d
}
q= *_i32(a,uint32(l0)+4)
Z= *_i64(a,uint32(l0)+16)
A=Z^z
l=33
B=(int64(uint64(A)>>(uint(l)%64))^A)* -49064778989728563
C=(int64(uint64(B)>>(uint(l)%64))^B)* -4265267296055464877
r= *_i32(a,uint32(l0)+28)
s=base.I32_wrap_i64(int64(uint64(int64(uint64(C)>>(uint(l)%64))^C)>>(uint(base.I64_extend_i32_u(64-r))%64)))
Q= *_i32(a,uint32(q+s<<2))
if Q==0{goto d
}
t= -1
R= *_i32(a,uint32(l0))
u=1
g=s
j:aa= *_i64(a,uint32(R+g<<3))
if z==aa{goto k
}
v=1
w=u+v
x=(g+v)&int32(int64(t<<(uint(r)%32))^int64(t))
U= *_i32(a,uint32(q+x<<2))
if uint32(w)<=uint32(U){u=w
g=x
goto j
}
d:d=0
l:if d==0{goto a
}
V=int32(*_u8(a,uint32(d)+92))
if V&2!=0{goto a
}
W= *_i32(a,uint32(d)+60)
*_i32(a,uint32(d)+60)=W-j
a:y= *_i32(a,uint32(l0)+336)
X= *_i32(a,uint32(y)+12)
*_i32(a,uint32(y)+12)=X+(e-c)
k=Fn25490(m,l0,b+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if 0<k{c=k
goto f
}
h=k
c:m.G0=b+16
return h
e:base.Wasm_trap_unreachable()
for{}
b:return 0
g:o=n
goto h
i:if e!= -504{h= -902
goto c
}
p= *_i32(a,uint32(l0)+336)
L= *_i32(a,uint32(p)+12)
*_i32(a,uint32(p)+12)=L-c
h=0
goto c
k:S= *_i32(a,uint32(l0)+8)
T= *_i32(a,uint32(S+g<<2))
d=T
goto l
}
func Fn25749(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,d,i,j,b,k,v,w,l,x,y,e,f,z,A,B int32
var C,n,D,E,o,p,c,q,F,G,r,H,I,g,h,J int32
var K,L,N,O,s,t int32
u= *_i32(a,uint32(l0))
d= *_i32(a,uint32(u)+76)
i=l0+16
j= *_i32(a,uint32(i)+4)
if j!=0{goto g
}
h:x= *_i32(a,uint32(d)+356)
if x==0{goto b
}
return-13
c:return t
d:O= *_i32(a,uint32(l4))
if uint32(O)<uint32(l5){goto i
}
s=0
j:t=s
goto c
b:n=Fn25762(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if n<0{t=n
goto c
}
E= *_i32(a,uint32(l0))
o= *_i32(a,uint32(E)+76)
p= *_i32(a,uint32(i)+4)
if p!=0{goto k
}
l:H= *_i32(a,uint32(d)+356)
if H==0{goto b
}
return-13
e: *_i32(a,uint32(l3))=k
y= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=y
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(b)+4)
if f!=0{goto m
}
z= *_i32(a,uint32(b)+8)
*_i32(a,uint32(z)+4)=e
n:if e!=0{goto o
}
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(A))=f
p:B= *_i32(a,uint32(d)+12)
m.T0[B].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
g:b=j
q:k= *_i32(a,uint32(b)+16)
v=int32(*_u8(a,uint32(k)))
if l1==v{goto r
}
s:l= *_i32(a,uint32(b))
if l!=0{b=l
goto q
}
goto h
r:if l1==2{goto e
}
w= *_i32(a,uint32(b)+12)
if w==l2{goto e
}
goto s
m: *_i32(a,uint32(f))=e
goto n
o: *_i32(a,uint32(e)+4)=f
goto p
a:return 0
f: *_i32(a,uint32(l3))=q
I= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l4))=I
g= *_i32(a,uint32(c))
h= *_i32(a,uint32(c)+4)
if h!=0{goto t
}
J= *_i32(a,uint32(c)+8)
*_i32(a,uint32(J)+4)=g
u:if g!=0{goto v
}
K= *_i32(a,uint32(c)+8)
*_i32(a,uint32(K))=h
w:L= *_i32(a,uint32(o)+12)
m.T0[L].(func(*base.Module,int32,int32))(m,c,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
k:c=p
x:q= *_i32(a,uint32(c)+16)
F=int32(*_u8(a,uint32(q)))
if l1==F{goto y
}
z:r= *_i32(a,uint32(c))
if r!=0{c=r
goto x
}
goto l
y:if l1==2{goto f
}
G= *_i32(a,uint32(c)+12)
if G==l2{goto f
}
goto z
t: *_i32(a,uint32(h))=g
goto u
v: *_i32(a,uint32(g)+4)=h
goto w
i:s= -38
goto j
}
func Fn25765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,O,c,P,l,ar,Q,as,at,v,w,au,av,bs,aw,ax int32
var ay,R,d,S,n,az,T,aA,aB,x,y,aC,aD,bt,aE,aF int32
var U,e,V,o,aG,W,aH,aI,z,A,aJ,aK,bu,aL,X,aM int32
var Y,f,Z,p,aN,aa,aO,aP,B,C,aQ,aR,bv,aS,aT,ab int32
var g,ac,q,aU,ad,aV,aW,D,E,aX,aY,bw,aZ,a0,ae,h int32
var af,r,a1,ag,a2,a3,F,G,a4,a5,bx,a6,a7,ah,i,ai int32
var s,a8,aj,a9,ba,H,I,bb,bc,by,bd,be,ak,j,al,t int32
var bf,am,bg,bh,J,K,bi,bj,bz,bk,bA,bl,an,k,ao,u int32
var bm,ap,bn,bo,L,N,bp,bq,bB,br,bC,b int32
var bD,bE,bF,bG,bH,bI,bJ int64
if l1==0{goto k
}
aq=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
if aq==0{goto l
}
O=8774369
c=l0
P=l1-1
l=aq
m:ar=int32(*_u8(a,uint32(c)))
if l!=ar{v=c
w=l
goto b
}
if ar==0{v=c
w=l
goto b
}
if P==0{v=c
w=l
goto b
}
Q=1
as=c+Q
at=int32(*_u8(a,uint32(O)))
if at!=0{O=O+Q
c=as
P=P-Q
l=at
goto m
}
v=as
w=0
b:au=v
av=w
n:bs=int32(*_u8(a,uint32(au)))
aw=av-bs
o:if aw==0{goto p
}
ax=12
if l1==0{goto q
}
ay=int32(*(*uint8)(unsafe.Add(a,_consts[144])))
if ay==0{goto r
}
R=8774478
d=l0
S=l1-1
n=ay
s:az=int32(*_u8(a,uint32(d)))
if n!=az{x=d
y=n
goto c
}
if az==0{x=d
y=n
goto c
}
if S==0{x=d
y=n
goto c
}
T=1
aA=d+T
aB=int32(*_u8(a,uint32(R)))
if aB!=0{R=R+T
d=aA
S=S-T
n=aB
goto s
}
x=aA
y=0
c:aC=x
aD=y
t:bt=int32(*_u8(a,uint32(aC)))
aE=aD-bt
u:if aE==0{b=ax
goto a
}
if l1==0{goto v
}
aF=int32(*(*uint8)(unsafe.Add(a,_consts[145])))
if aF==0{goto w
}
U=8774553
e=l0
V=l1-1
o=aF
x:aG=int32(*_u8(a,uint32(e)))
if o!=aG{z=e
A=o
goto d
}
if aG==0{z=e
A=o
goto d
}
if V==0{z=e
A=o
goto d
}
W=1
aH=e+W
aI=int32(*_u8(a,uint32(U)))
if aI!=0{U=U+W
e=aH
V=V-W
o=aI
goto x
}
z=aH
A=0
d:aJ=z
aK=A
y:bu=int32(*_u8(a,uint32(aJ)))
aL=aK-bu
z:if aL==0{b=ax
goto a
}
X=19
if l1==0{goto A
}
aM=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
if aM==0{goto B
}
Y=8774437
f=l0
Z=l1-1
p=aM
C:aN=int32(*_u8(a,uint32(f)))
if p!=aN{B=f
C=p
goto e
}
if aN==0{B=f
C=p
goto e
}
if Z==0{B=f
C=p
goto e
}
aa=1
aO=f+aa
aP=int32(*_u8(a,uint32(Y)))
if aP!=0{Y=Y+aa
f=aO
Z=Z-aa
p=aP
goto C
}
B=aO
C=0
e:aQ=B
aR=C
D:bv=int32(*_u8(a,uint32(aQ)))
aS=aR-bv
E:if aS==0{b=X
goto a
}
if l1==0{goto F
}
aT=int32(*(*uint8)(unsafe.Add(a,_consts[147])))
if aT==0{goto G
}
ab=8774512
g=l0
ac=l1-1
q=aT
H:aU=int32(*_u8(a,uint32(g)))
if q!=aU{D=g
E=q
goto f
}
if aU==0{D=g
E=q
goto f
}
if ac==0{D=g
E=q
goto f
}
ad=1
aV=g+ad
aW=int32(*_u8(a,uint32(ab)))
if aW!=0{ab=ab+ad
g=aV
ac=ac-ad
q=aW
goto H
}
D=aV
E=0
f:aX=D
aY=E
I:bw=int32(*_u8(a,uint32(aX)))
aZ=aY-bw
J:if aZ==0{b=X
goto a
}
if l1==0{goto K
}
a0=int32(*(*uint8)(unsafe.Add(a,_consts[148])))
if a0==0{goto L
}
ae=8774587
h=l0
af=l1-1
r=a0
M:a1=int32(*_u8(a,uint32(h)))
if r!=a1{F=h
G=r
goto g
}
if a1==0{F=h
G=r
goto g
}
if af==0{F=h
G=r
goto g
}
ag=1
a2=h+ag
a3=int32(*_u8(a,uint32(ae)))
if a3!=0{ae=ae+ag
h=a2
af=af-ag
r=a3
goto M
}
F=a2
G=0
g:a4=F
a5=G
N:bx=int32(*_u8(a,uint32(a4)))
a6=a5-bx
O:if a6==0{b=X
goto a
}
if l1==0{goto P
}
a7=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
if a7==0{goto Q
}
ah=8774401
i=l0
ai=l1-1
s=a7
R:a8=int32(*_u8(a,uint32(i)))
if s!=a8{H=i
I=s
goto h
}
if a8==0{H=i
I=s
goto h
}
if ai==0{H=i
I=s
goto h
}
aj=1
a9=i+aj
ba=int32(*_u8(a,uint32(ah)))
if ba!=0{ah=ah+aj
i=a9
ai=ai-aj
s=ba
goto R
}
H=a9
I=0
h:bb=H
bc=I
S:by=int32(*_u8(a,uint32(bb)))
bd=bc-by
T:if bd==0{goto U
}
if l1==0{goto V
}
be=int32(*(*uint8)(unsafe.Add(a,_consts[150])))
if be==0{goto W
}
ak=8774434
j=l0
al=l1-1
t=be
X:bf=int32(*_u8(a,uint32(j)))
if t!=bf{J=j
K=t
goto i
}
if bf==0{J=j
K=t
goto i
}
if al==0{J=j
K=t
goto i
}
am=1
bg=j+am
bh=int32(*_u8(a,uint32(ak)))
if bh!=0{ak=ak+am
j=bg
al=al-am
t=bh
goto X
}
J=bg
K=0
i:bi=J
bj=K
Y:bz=int32(*_u8(a,uint32(bi)))
bk=bj-bz
Z:if bk==0{goto aa
}
if l1==0{goto ab
}
bl=int32(*(*uint8)(unsafe.Add(a,_consts[151])))
if bl==0{goto ac
}
an=8774398
k=l0
ao=l1-1
u=bl
ad:bm=int32(*_u8(a,uint32(k)))
if u!=bm{L=k
N=u
goto j
}
if bm==0{L=k
N=u
goto j
}
if ao==0{L=k
N=u
goto j
}
ap=1
bn=k+ap
bo=int32(*_u8(a,uint32(an)))
if bo!=0{an=an+ap
k=bn
ao=ao-ap
u=bo
goto ad
}
L=bn
N=0
j:bp=L
bq=N
ae:bB=int32(*_u8(a,uint32(bp)))
br=bq-bB
af:if br!=0{b=l1
goto a
}
bC=int32(*(*uint16)(unsafe.Add(a,_consts[152])))
*_u16(a,uint32(l0)+24)=uint16(bC)
bH= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(l0)+16)=bH
bI= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(l0)+8)=bI
bJ= *(*int64)(unsafe.Add(a,_consts[155]))
*_i64(a,uint32(l0))=bJ
b=26
a:return b
k:aw=0
goto o
l:au=l0
av=0
goto n
p:return 7
q:aE=0
goto u
r:aC=l0
aD=0
goto t
v:aL=0
goto z
w:aJ=l0
aK=0
goto y
A:aS=0
goto E
B:aQ=l0
aR=0
goto D
F:aZ=0
goto J
G:aX=l0
aY=0
goto I
K:a6=0
goto O
L:a4=l0
a5=0
goto N
P:bd=0
goto T
Q:bb=l0
bc=0
goto S
U:return 11
V:bk=0
goto Z
W:bi=l0
bj=0
goto Y
aa:bA=int32(*(*uint16)(unsafe.Add(a,_consts[156])))
*_u16(a,uint32(l0)+32)=uint16(bA)
bD= *(*int64)(unsafe.Add(a,_consts[157]))
*_i64(a,uint32(l0)+24)=bD
bE= *(*int64)(unsafe.Add(a,_consts[158]))
*_i64(a,uint32(l0)+16)=bE
bF= *(*int64)(unsafe.Add(a,_consts[159]))
*_i64(a,uint32(l0)+8)=bF
bG= *(*int64)(unsafe.Add(a,_consts[160]))
*_i64(a,uint32(l0))=bG
return 34
ab:br=0
goto af
ac:bp=l0
bq=0
goto ae
}
func Fn25906(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,h,b,q,i,j,k,c,r,s,t,d,u,v,l,n int32
var w,x,o,f,g,y,z,p int32
e= *_i32(a,uint32(l1)+208)
if e==0{goto c
}
if e<=0{goto c
}
h= *_i32(a,uint32(l1)+204)
b=h
e:q=int32(*_u8(a,uint32(b+16)))
if l2&q==0{goto a
}
if l0==0{goto b
}
if b==0{goto b
}
i= *_i32(a,uint32(l0)+724)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+728)
k=5
c=j+i*k-k
f:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(c))
if r==s{goto g
}
if uint32(j)<uint32(c){c=c-5
goto f
}
b:d=0
h:if d==1{goto a
}
if d==3{goto d
}
u=int32(*_u8(a,uint32(b+3)))
if u&32!=0{goto d
}
if d!=0{goto a
}
v= *_i32(a,uint32(l0)+720)
if v!=3{goto a
}
d:l=b+12
n= *_i32(a,uint32(l))
if n==0{goto i
}
o=n
j:f= *_i32(a,uint32(b))
g=8
y= *_i32(a,uint32(b+g))
Fn25910(m,l0,int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(g)%32))^base.I32_rotr(f,g),y,o)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
a:p=b+20
if uint32(p)<uint32(h+e*20){b=p
goto e
}
c:return
g:t=int32(*_u8(a,uint32(c+4)))
d=t
goto h
i:Fn25808(m,l0,8807314)
a=m.M
w=m.ExcPending
if w==0{x= *_i32(a,uint32(l))
o=x
goto j
}
k:return
}
func Fn26026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,f,k,d,s,b,I,t,u,l,c,J,e,n,o,K int32
var g,h,L,p,N,O,v,w,P,Q,R,x,S,q,y,z int32
var i,A,T,U,B,V,C,r,D,W,E,F,G,j int32
if 31<uint32(l2){goto c
}
if int32(uint32(l1)>>(uint(l2)%32))!=0{return 24
}
c:if l2!=0{goto d
}
e:j=0
a:return j
d:H= *_i32(a,uint32(l0)+8)
f=l2
k=H
f:d= *_i32(a,uint32(l0)+4)
if k==0{goto g
}
q=k
y=d
h:z=8-q
if uint32(f)<uint32(z){goto i
}
i=z
j:A=i+q
*_i32(a,uint32(l0)+8)=A
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T))
B=U+y-1
V=int32(*_u8(a,uint32(B)))
C= -1
r=f-i
D=8
W=int32(int64(V)|int64(int32(int64(C<<(uint(i)%32))^int64(C))&int32(uint32(l1)>>(uint(r)%32))<<(uint(D-A)%32)))
*_u8(a,uint32(B))=uint8(W)
E= *_i32(a,uint32(l0)+8)
if E==D{goto k
}
G=E
l:if r!=0{f=r
k=G
goto f
}
goto e
g:s=26
if d== -1{j=s
goto a
}
b= *_i32(a,uint32(l0))
I= *_i32(a,uint32(b)+4)
if uint32(I)<=uint32(d){goto m
}
v=b
w=d
n:P= *_i32(a,uint32(v))
Q=0
*_u8(a,uint32(P+w))=uint8(Q)
R= *_i32(a,uint32(l0)+4)
x=R+1
*_i32(a,uint32(l0)+4)=x
S= *_i32(a,uint32(l0)+8)
q=S
y=x
goto h
m:t=d+1
u=t&1048575
if u!=0{goto o
}
l=0
p:if uint32(l^-1)<=uint32(d){j=s
goto a
}
c=l+t
J= *_i32(a,uint32(b)+4)
if c!=J{goto q
}
r:p=0
s:if p!=0{j=p
goto a
}
N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0))
v=O
w=N
goto n
o:l=1048576-u
goto p
q:if c==0{goto t
}
e=Fn25953(m,c)
a=m.M
if e==0{goto u
}
n= *_i32(a,uint32(b)+4)
if n==0{g=c
h=e
goto b
}
if uint32(n)<uint32(c){goto v
}
o=c
w:if o==0{g=c
h=e
goto b
}
K= *_i32(a,uint32(b))
base.MemoryCopy(m,e,K,o)
g=c
h=e
b:L= *_i32(a,uint32(b))
Fn38023(m,L)
a=m.M
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=h
goto r
t:g=0
h=0
goto b
u:p=26
goto s
v:o=n
goto w
i:i=f
goto j
k:F=0
*_i32(a,uint32(l0)+8)=F
G=F
goto l
}
func Fn26479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,b,i,j,p,q,f,d,k,l,r,c,s,t,n,g int32
var u,h,e,v,w,x int32
o=m.G0
b=o-16
i=24792236
j=1
p=int32(*_u8(a,uint32(l2+l4-j)))
q=int32(*_u8(a,uint32(l3+l5-j)))
f=l0
d=0
for{if base.B2i32(l3==d)==0{k=0
l=int32(*_u8(a,uint32(d+(l3+i))))
r=k-l
c=k
for{if base.B2i32(l2==c)==0{*_u8(a,uint32(b)+13)=uint8(q)
*_u8(a,uint32(b)+15)=uint8(p)
s=int32(*_u8(a,uint32(l5+d)))
*_u8(a,uint32(b)+14)=uint8(s)
t=int32(*_u8(a,uint32(l4+c)))
*_u8(a,uint32(b)+12)=uint8(t)
*_u8(a,uint32(b)+9)=uint8(r)
*_u8(a,uint32(b)+8)=uint8(l)
n=int32(*_u8(a,uint32(c+(l2+i))))
*_u8(a,uint32(b)+10)=uint8(n)
g=0
u=g-n
*_u8(a,uint32(b)+11)=uint8(u)
h=g
e=g
for{if base.B2i32(e==4)==0{v=int32(*_u8(a,uint32(b+12+e)))
w=int32(*_u8(a,uint32(b+8+e)))
h=v*w+h
e=e+1
continue
}
break
break
}
x=int32(uint32(h+256)>>9)
*_u8(a,uint32(f+c))=uint8(x)
c=c+1
continue
}
break
break
}
f=f+l1
d=d+1
continue
}
break
break
}
return
}
func Fn26833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,n,g,X,q,r,s,o,t,k,u,c,v,d,w,l int32
var x,p,y,z,A,e,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,Y,h,i,Z,f,S,aa,T,ab,U int32
var ac,V,ad,W,ae,j int32
b=l0-7
n=4
for{if n!=0{g=int32(*_u8(a,uint32(l3)))
X=int32(*_u8(a,uint32(l2)))
q=b+3
r=int32(*_u8(a,uint32(q)))
s=b+4
o=int32(*_u8(a,uint32(s)))
t=b+5
k=int32(*_u8(a,uint32(t)))
u=b+6
c=int32(*_u8(a,uint32(u)))
v=b+7
d=int32(*_u8(a,uint32(v)))
w=b+8
l=int32(*_u8(a,uint32(w)))
x=b+9
p=int32(*_u8(a,uint32(x)))
y=b+10
z=int32(*_u8(a,uint32(y)))
A=k-l
e=31
B=A>>(uint(e)%32)
C=1
D=c-d
E=D>>(uint(e)%32)
F=r-o
G=F>>(uint(e)%32)
H=o-k
I=H>>(uint(e)%32)
J=k-c
K=J>>(uint(e)%32)
L=l-d
N=L>>(uint(e)%32)
O=p-l
P=O>>(uint(e)%32)
Q=z-p
R=Q>>(uint(e)%32)
Y=int32(*_u8(a,uint32(l4)))
h=1
i=3
Z=int32(*_u8(a,uint32(b)))
f=1
S=b+f
aa=int32(*_u8(a,uint32(S)))
T=b+2
ab=int32(*_u8(a,uint32(T)))
U=b+11
ac=int32(*_u8(a,uint32(U)))
V=b+12
ad=int32(*_u8(a,uint32(V)))
W=b+13
ae=int32(*_u8(a,uint32(W)))
j=3
Fn26832(m,0-base.B2i32(uint32(int32(uint32(A^B-B)>>(uint(C)%32))+(D^E-E)<<(uint(C)%32))<=uint32(X))&(base.B2i32(uint32(F^G-G)<=uint32(g))&base.B2i32(uint32(H^I-I)<=uint32(g))&base.B2i32(uint32(J^K-K)<=uint32(g))&base.B2i32(uint32(L^N-N)<=uint32(g))&base.B2i32(uint32(O^P-P)<=uint32(g))&base.B2i32(uint32(Q^R-R)<=uint32(g))),Y,0-base.B2i32(uint32(k-c+h)<uint32(i))&base.B2i32(uint32(l-d+h)<uint32(i))&base.B2i32(uint32(o-c+h)<uint32(i))&base.B2i32(uint32(p-d+h)<uint32(i))&base.B2i32(uint32(r-c+h)<uint32(i))&base.B2i32(uint32(z-d+h)<uint32(i)),0-base.B2i32(uint32(ab-c+f)<uint32(j))&base.B2i32(uint32(ac-d+f)<uint32(j))&base.B2i32(uint32(aa-c+f)<uint32(j))&base.B2i32(uint32(ad-d+f)<uint32(j))&base.B2i32(uint32(Z-c+f)<uint32(j))&base.B2i32(uint32(ae-d+f)<uint32(j)),b,S,T,q,s,t,u,v,w,x,y,U,V,W)
a=m.M
b=b+l1
n=n-1
continue
}
break
break
}
return
}
func Fn26883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,e,y,o,p,f,z,q,r,s,A,g,c,h,B,i int32
var b,d,t,u,j,k,v,C,D,E,F,l,w,G,x int32
n=0
if l4&253==13{goto c
}
e=16
d:y= *_i32(a,uint32(l0)+12)
o=y-l1
if e<o{goto e
}
p=o
f:if l4&254==14{goto g
}
f=16
h:z= *_i32(a,uint32(l0)+16)
q=z-l2
if f<q{goto i
}
r=q
j:s=2
A= *_i32(a,uint32(l0)+36)
g=n
c=n
h=l1<<(uint(s)%32)
k:if c<p{goto l
}
return g
c:e=32
goto d
e:p=e
goto f
g:f=32
goto h
i:r=f
goto j
l:B=int32(uint32(c)>>1)
i=A+l2<<(uint(s)%32)
b=g
d=0
m:if r<=d{goto n
}
t=2
u= *_i32(a,uint32(l0)+44)
j=u*h
k=t
o:if k==0{x=b
goto a
}
v=j+i
C= *_i32(a,uint32(v))
D=int32(*_u8(a,uint32(C)+132))
if D==0{goto b
}
E= *_i32(a,uint32(v+4))
F=int32(*_u8(a,uint32(E)+132))
if F==0{goto b
}
j=j+u<<(uint(t)%32)
k=k-1
goto o
n:g=b
c=c+2
h=h+8
goto k
a:i=i+8
b=x
d=d+2
goto m
p:l=1
w=l3+b<<(uint(l)%32)
G=int32(uint32(d)>>(uint(l)%32))
*_u8(a,uint32(w)+1)=uint8(G)
*_u8(a,uint32(w))=uint8(B)
x=b+l
goto a
b:goto p
}
func Fn26918(m*base.Module,l0 int32)int32{a:=m.M
var E,F,G,j,H,I,d,b,u,J,v,K,e,k,L,l int32
var n,N,O,w,x,P,f,y,Q,R,o,S,g,p,T,U int32
var V,W,X,q,r,s,Y,Z,aa,h,z,i,t,A,ab,ac int32
var ad,ae,af,ag,ah,B,ai,C,aj,c,D,ak,al,am,an int32
_=ag
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
m.G0=G-32
j= *_i32(a,uint32(l0)+uint32(_consts[161]))
if j!=0{goto h
}
i:X= *_i32(a,uint32(l0)+uint32(_consts[162]))
if X==0{goto d
}
q=0
r=l0+19504
j:s= *_i32(a,uint32(l0)+uint32(_consts[162]))
Y= *_i32(a,uint32(l0)+uint32(_consts[163]))
if uint32(Y)<=uint32(q){goto k
}
ae= *_i32(a,uint32(s))
af= *_i32(a,uint32(s)+8)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,ae,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
q=q+1
r=r+12
goto j
g:base.Wasm_trap_unreachable()
for{}
l:an=m.G0
m.G0=an+32
return 0
h:H= *(*int32)(unsafe.Add(a,_consts[164]))
m.T0[H].(func(*base.Module,int32))(m,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d= *_i32(a,uint32(j)+16)
if d==0{goto b
}
b= *_i32(a,uint32(d))
if b==0{goto b
}
u= *_i32(a,uint32(b)+uint32(_consts[165]))
if u!=0{goto m
}
n: *_i32(a,uint32(b)+uint32(_consts[165]))=0
v=b+11232
Fn26221(m,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=0
o:if e==12{goto p
}
x=e+(b+25388)
P= *_i32(a,uint32(x))
Fn26114(m,P)
a=m.M
*_i32(a,uint32(x))=0
e=e+4
goto o
a:return 0
b:if d!=0{goto q
}
r:goto i
m:J= *_i32(a,uint32(u-4))
Fn38023(m,J)
a=m.M
goto n
s:f=0
t:if f!=132{goto u
}
R= *_i32(a,uint32(b)+uint32(_consts[166]))
Fn26114(m,R)
a=m.M
o=0
*_i32(a,uint32(b)+uint32(_consts[166]))=o
S= *_i32(a,uint32(b)+uint32(_consts[167]))
Fn26114(m,S)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[167]))=o
g=o
v:if g!=132{goto w
}
Fn26181(m,b+25228)
a=m.M
Fn27190(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
c:goto s
p:Fn26210(m,b+25376,b+25400)
a=m.M
Fn26211(m,b+27528)
a=m.M
k= *_i32(a,uint32(b)+uint32(_consts[168]))
if k<2{goto c
}
L= *_i32(a,uint32(b)+uint32(_consts[169]))
if L==0{goto c
}
l=k
n=k*420-412
x:if!(l<=1){O= *_i32(a,uint32(b)+uint32(_consts[169]))
w=O+n
Fn26210(m,w,w+12)
a=m.M
l=l-1
n=n-420
goto x
}
N= *_i32(a,uint32(b)+uint32(_consts[169]))
Fn26114(m,N)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[169]))=0
goto c
u:y=f+(b+25088)
Q= *_i32(a,uint32(y)+20)
Fn26114(m,Q)
a=m.M
*_i32(a,uint32(y)+20)=0
f=f+44
goto t
w:p=v+g
T= *_i32(a,uint32(p)+uint32(_consts[170]))
Fn26114(m,T)
a=m.M
U= *_i32(a,uint32(p)+uint32(_consts[171]))
Fn26114(m,U)
a=m.M
*_i64(a,uint32(p)+uint32(_consts[170]))=0
g=g+44
goto v
q:W= *_i32(a,uint32(d-4))
Fn38023(m,W)
a=m.M
goto r
d:B= *_i32(a,uint32(l0)+uint32(_consts[161]))
if B!=0{goto y
}
z:C= *_i32(a,uint32(l0)+uint32(_consts[162]))
if C!=0{goto A
}
B:c=l0+232
if c==0{goto e
}
Fn26106(m,c)
a=m.M
D= *_i32(a,uint32(c)+108)
if D==0{goto f
}
ak= *_i32(a,uint32(c)+112)
if ak==0{goto f
}
Fn26114(m,D)
a=m.M
f:al= *_i32(a,uint32(c)+116)
if al==0{goto e
}
Fn38023(m,c)
a=m.M
e:if l0!=0{goto C
}
D:goto l
k:Fn26208(m,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+uint32(_consts[162]))
h=aa+20
z=0
i=z
t=z
E:A= *_i32(a,uint32(h)+4)
ab= *_i32(a,uint32(h))
if!(ab<=t){ac= *_i32(a,uint32(i+A))
Fn26114(m,ac)
a=m.M
ad= *_i32(a,uint32(h)+4)
*_i32(a,uint32(ad+i))=0
i=i+12
t=t+1
goto E
}
Fn26114(m,A)
a=m.M
*_i64(a,uint32(h))=0
goto d
y:ai= *_i32(a,uint32(B-4))
Fn38023(m,ai)
a=m.M
goto z
A:aj= *_i32(a,uint32(C-4))
Fn38023(m,aj)
a=m.M
goto B
C:am= *_i32(a,uint32(l0-4))
Fn38023(m,am)
a=m.M
goto D
}
func Fn27062(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,s,b,z,t,u,d,v,w,e,f,g,h,A,i,j int32
var k,l,n,o,B,x,p,q,r,C,y int32
c=0
s=m.G0
b=(s+ -8192)& -32
m.G0=b
z=int32(*_u8(a,uint32(l3)+1))
t=z<<2
u= *_i32(a,uint32(t)+uint32(_consts[172]))
if c<u{d=u
}else{d=c
}
v= *_i32(a,uint32(t)+uint32(_consts[173]))
w=0
if w<v{e=v
}else{e=w
}
f=c
g=b
h=l1
for{if f==d{break
}
p=e
q=g
r=h
for{if p!=0{C=int32(*_u8(a,uint32(r)))
*_u16(a,uint32(q))=uint16(C)
y=1
p=p-y
q=q+2
r=r+y
continue
}
break
break
}
f=f+1
g=g+128
h=l2+h
continue
break
}
Fn27061(m,l0,int32(uint32(b)>>1),64,l3)
a=m.M
A=m.ExcPending
if A!=0{return
}
i=l1
j=0
k=b
for{if j==d{break
}
l=e
n=i
o=k
for{if l!=0{B=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(B)
x=1
l=l-x
n=n+x
o=o+2
continue
}
break
break
}
i=i+l2
j=j+1
k=k+128
continue
break
}
m.G0=s
return
}
func Fn29187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,aD,b,ag,y,z,c,f,g,e,j,ah,d,A,B,C int32
var D,h,ai,E,k,F,aj,i,G,H,ak,I,J,al,K,l int32
var n,L,am,an,ao,ap,N,O,P,o,Q,R,aq,ar,S,aE int32
var p,as,T,U,q,r,V,W,at,s,X,Y,au,av,Z,aa int32
var t,u,ab,ac,aw,v,ad,ae,ax int32
var w int64
var ay,af,aF,aG,aH,aI,aJ,aK,aL,aM,aN,az,aO,aA,aP,aQ float64
var aR,aS,aT,aU,aB,aC,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 float64
var a5,a6 float64
x=0
aD=m.G0
b=aD-192
m.G0=b
base.MemoryFill(m,b- -64,x,int32(128))
w=0
*_i64(a,uint32(b)+56)=w
*_i64(a,uint32(b)+48)=w
*_i64(a,uint32(b)+40)=w
*_i64(a,uint32(b)+32)=w
if x<l2{goto c
}
ag=x
d:y=l1
z=ag
e:if z==0{goto f
}
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=4607182418800017408
aE= *_i32(a,uint32(y))
p=l0+aE<<5
aB= *_f64(a,uint32(p)+8)
*_f64(a,uint32(b)+24)=aB
aC= *_f64(a,uint32(p))
*_f64(a,uint32(b)+16)=aC
aV= *_f64(a,uint32(p)+24)
as=32
aW= *_f64(a,uint32(p)+16)
T=4
U=b- -64
q=0
g:if T!=q{goto h
}
s=b+as
X=b
Y=T
i:if Y!=0{goto j
}
*_f64(a,uint32(b)+24)=base.F64_neg(aC)
*_f64(a,uint32(b)+16)=aB
*_i64(a,uint32(b)+8)=4607182418800017408
*_i64(a,uint32(b))=0
av=32
Z=4
aa=b- -64
t=0
k:if Z!=t{goto l
}
v=b+av
ad=b
ae=Z
m:if ae!=0{goto n
}
y=y+4
z=z-1
goto e
c:ag=l2
goto d
f:c=b- -64
f=32
g=b+f
e=4
j=3
ah= -32
d=0
A=c+f
B=c
o:if j==d{goto p
}
i=j
G=c+64
H=c+96
q:if i<=d{goto r
}
J=3
al=d<<(uint(J)%32)
K=i-1
aI= *_f64(a,uint32(al+(c+K*e<<(uint(J)%32))))
aJ= *_f64(a,uint32(c+e*i<<(uint(J)%32)+al))
if base.F64_lt(base.F64_abs(aI),base.F64_abs(aJ))!=0{goto s
}
t:i=K
G=G+ah
H=H+ah
goto q
a:if S!=0{goto u
}
v:m.G0=b+192
return S
w:S=0
goto a
b:goto w
p:C=c+128
D=0
h=j
x:if h<0{goto y
}
ai=3
E=h<<(uint(ai)%32)
ay= *_f64(a,uint32(E+(c+e*h<<(uint(ai)%32))))
if base.F64_lt(base.F64_abs(ay),float64(1e-16))!=0{goto b
}
k=D
F=C
af=float64(0)
z:if k!=0{goto A
}
aH= *_f64(a,uint32(g+E))
*_f64(a,uint32(l3+E))=base.F64_div(base.F64_sub(aH,af),ay)
C=C+ -40
D=D-8
h=h-1
goto x
y:S=1
goto a
A:aF= *_f64(a,uint32(F))
aG= *_f64(a,uint32(k+(l3+32)))
aj=8
k=k+aj
F=F+aj
af=base.F64_add(base.F64_mul(aF,aG),af)
goto z
B:N=d
O=A
C:if N!=j{goto D
}
d=d+1
A=f+A
B=f+B
goto o
r:ak=3
I=d<<(uint(ak)%32)
goto B
s:l=G
n=H
L=e
E:if L==0{an=3
ao=g+i<<(uint(an)%32)
aM= *_f64(a,uint32(ao))
ap=g+K<<(uint(an)%32)
aN= *_f64(a,uint32(ap))
*_f64(a,uint32(ao))=aN
*_f64(a,uint32(ap))=aM
goto t
}
aK= *_f64(a,uint32(n))
aL= *_f64(a,uint32(l))
*_f64(a,uint32(n))=aL
*_f64(a,uint32(l))=aK
am=8
l=l+am
n=n+am
L=L-1
goto E
F:ar=g+P<<3
aR= *_f64(a,uint32(g+I))
aS= *_f64(a,uint32(ar))
*_f64(a,uint32(ar))=base.F64_add(base.F64_mul(aA,aR),aS)
N=P
O=O+f
goto C
D:az= *_f64(a,uint32(I+(c+e*d<<(uint(ak)%32))))
if base.F64_lt(base.F64_abs(az),float64(1e-16))!=0{goto b
}
P=N+1
aO= *_f64(a,uint32(c+P*e<<3+I))
aA=base.F64_div(base.F64_neg(aO),az)
o=O
Q=e
R=B
G:if Q==0{goto F
}
aP= *_f64(a,uint32(R))
aQ= *_f64(a,uint32(o))
*_f64(a,uint32(o))=base.F64_add(base.F64_mul(aA,aP),aQ)
aq=8
o=o+aq
Q=Q-1
R=R+aq
goto G
u:aT= *_f64(a,uint32(l3)+16)
*_f64(a,uint32(l3)+40)=aT
aU= *_f64(a,uint32(l3)+24)
*_f64(a,uint32(l3)+32)=base.F64_neg(aU)
goto v
h:r=U
V=T
W=b
H:if V==0{U=U+as
q=q+1
goto g
}
aX= *_f64(a,uint32(b+q<<3))
aY= *_f64(a,uint32(W))
aZ= *_f64(a,uint32(r))
*_f64(a,uint32(r))=base.F64_add(base.F64_mul(aX,aY),aZ)
at=8
r=r+at
V=V-1
W=W+at
goto H
j:a0= *_f64(a,uint32(X))
a1= *_f64(a,uint32(s))
*_f64(a,uint32(s))=base.F64_add(base.F64_mul(a0,aW),a1)
au=8
s=s+au
X=X+au
Y=Y-1
goto i
l:u=aa
ab=Z
ac=b
I:if ab==0{aa=aa+av
t=t+1
goto k
}
a2= *_f64(a,uint32(b+t<<3))
a3= *_f64(a,uint32(ac))
a4= *_f64(a,uint32(u))
*_f64(a,uint32(u))=base.F64_add(base.F64_mul(a2,a3),a4)
aw=8
u=u+aw
ab=ab-1
ac=ac+aw
goto I
n:a5= *_f64(a,uint32(ad))
a6= *_f64(a,uint32(v))
*_f64(a,uint32(v))=base.F64_add(base.F64_mul(a5,aV),a6)
ax=8
v=v+ax
ad=ad+ax
ae=ae-1
goto m
}
func Fn29424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32)float64{a:=m.M
var C,j,D,E,F,G int32
var c,k,l,n,d,o,e,H,p,f,q,g,r,s,I,t float64
var u,v,w,b,x,h,y,z,i,A,B float64
C= *_i32(a,uint32(l0)+uint32(_consts[174]))
j= *_i32(a,uint32(l1)+28)
switch j-8{case 0:c=float64(0.25)
goto a
default:k=float64(-1)
case 2:goto b
case 4:goto c
}
d:l=base.F64_add(base.F64_mul(k,float64(0.015)),float64(0.5))
n=float64(1.5)
if base.F64_lt(l,n)!=0{goto e
}
d=n
f:o=float64(0.5)
e=float64(1)
H= *_f64(a,uint32(l2)+88)
p= *_f64(a,uint32(l2)+96)
E= *_i32(a,uint32(l1)+16)
f=base.F64_sub(e,base.F64_add(base.F64_mul(H,o),base.F64_div(base.F64_add(p,p),base.F64_convert_i32_s(E))))
if base.F64_gt(f,e)!=0{goto g
}
q=f
h:if base.F64_lt(f,float64(0.5))!=0{goto i
}
g=q
j:F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(l1)+4)
if uint32(F*G)<230401{goto k
}
r=float64(1000)
l:s=base.F64_mul(g,r)
I= *_f64(a,uint32(l2)+16)
t=base.F64_mul(g,I)
if base.F64_lt(t,s)!=0{goto m
}
u=t
n:v= *_f64(a,uint32(l2)+32)
if base.F64_lt(v,float64(0))!=0{goto o
}
w=float64(1e-06)
p:b=base.F64_mul(d,base.F64_mul(base.F64_div(u,base.F64_add(v,w)),float64(12.5)))
if base.F64_gt(l3,float64(0))!=0{goto q
}
z=float64(90)
i=base.F64_add(base.F64_mul(b,base.F64_mul(l3,float64(0.5))),b)
r:A=base.F64_mul(d,z)
if base.F64_lt(i,A)!=0{goto s
}
B=A
t:return B
a:D=Fn27029(m,C,0,j)
a=m.M
k=base.F64_mul(c,base.F64_convert_i32_s(D))
goto d
c:c=float64(0.015625)
goto a
b:c=float64(0.0625)
goto a
e:d=l
goto f
g:q=e
goto h
i:g=o
goto j
k:r=float64(500)
goto l
m:u=s
goto n
o:w=float64(-1e-06)
goto p
q:x=base.F64_add(l3,l3)
h=float64(90)
if l4!=0{goto u
}
y=h
v:z=y
i=base.F64_add(base.F64_mul(b,x),b)
goto r
u:y=base.F64_add(base.F64_mul(x,h),h)
goto v
s:B=i
goto t
}
func Fn29698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int64
var f,u,g,d,v,w,x,y,h,z,i,j,k,l,A,n int32
var o,c,B,e,p,q,r,s,t,C,D int32
_=B
b=0
*_i64(a,uint32(l3)+24)=b
*_i64(a,uint32(l3)+16)=b
*_i64(a,uint32(l3)+8)=b
*_i64(a,uint32(l3))=b
if l1!=0{f=26992
}else{f=25872
}
*_i32(a,uint32(l3)+28)=l0+f
u= *_i32(a,uint32(l0)+uint32(_consts[175]))
if l1!=0{g=10574
}else{g=9944
}
*_i32(a,uint32(l3)+24)=u+g
d=l0+l1*1336
v= *_i32(a,uint32(d+352))
*_i32(a,uint32(l3)+20)=v
w= *_i32(a,uint32(l0)+uint32(_consts[176]))
x= *_i32(a,uint32(w))
y=int32(*_u8(a,uint32(x+l1+130)))
h=d+248
z= *_i32(a,uint32(h))
i= *_i32(a,uint32(l0)+uint32(_consts[177]))
j= *_i32(a,uint32(l0)+uint32(_consts[178]))
k=int32(*_u8(a,uint32(l2)+uint32(_consts[179])))
l=d+244
A= *_i32(a,uint32(l))
n=int32(uint32(k)>>(uint(A)%32))
if uint32(n)<4{o=2
}else{o=0
}
c=0
B=base.B2i32(c<l1)
if c<l1{e=o
}else{e=c
}
*_i32(a,uint32(l3)+12)=e+n
p=int32(*_u8(a,uint32(l2)+uint32(_consts[180])))
if uint32(int32(uint32(p)>>(uint(z)%32)))<4{q=2
}else{q=0
}
if c<l1{r=q
}else{r=0
}
s=31
t=3
C= *_i32(a,uint32(h))
*_i32(a,uint32(l3))=r+(j&(j>>(uint(s)%32))>>(uint(t)%32)+p)>>(uint(C)%32)
*_i32(a,uint32(l3)+8)=y
D= *_i32(a,uint32(l))
*_i32(a,uint32(l3)+4)=(k+i&(i>>(uint(s)%32))>>(uint(t)%32))>>(uint(D)%32)+e
return
}
func Fn29726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aE,c,aF,b,H,I,J,aG,e,aH,f,K,L,aI,aJ,aK int32
var aL,N,O,h,i,j,P,aM,Q,k,R,aN,S,T,l,n int32
var o,p,aO,U,aP,V,q,W,aQ,X,Y,r,s,t,u,aR int32
var Z,aa,ab,ac,v,w,x,y,aS,ad,aT,ae int32
var af,z,A,ag,ah,ai,aj,ak,B,C,al,am,an,ao,ap,aq int64
var ar,as,D,E,at,F,G,au,av,aw,ax,ay,g,d,az,aA int64
var aB,aC,aD int64
aE=m.G0
c=aE-16
m.G0=c
if 12<uint32(l3){goto b
}
if int32(1)<<(uint(l3)%32)&6160==0{goto b
}
b=1024
c:H=1
I=l2<<6
J=l0+l1*72
aG= *_i32(a,uint32(J)+4)
e=I+aG
aH= *_i32(a,uint32(J)+12)
f=aH+I
K=(int32(base.Ui32(int32(400920))>>(uint(l3)%32))&H+int32(base.Ui32(int32(6160))>>(uint(l3)%32))&H)<<1
L=2-K
aI= *_i32(a,uint32(l0)+uint32(_consts[182]))
aJ=int32(*_u8(a,uint32(aI)+140))
if aJ&8!=0{goto d
}
if l4!=0{goto e
}
f:X=0
as=0
if X<b{goto g
}
Y=X
h:r=f
s=e
t=Y
D=as
E=as
i:if t!=0{goto j
}
*_i64(a,uint32(c+8))=E
d=D
a:az= *_i64(a,uint32(c)+8)
if L<0{goto k
}
aB=base.I64_extend_i32_u(L)
aC=az>>(uint(aB)%64)
aD=d>>(uint(aB)%64)
l: *_i64(a,uint32(l6))=aD
*_i64(a,uint32(l7))=aC
m.G0=c+16
return
b:if!(uint32((l3-17)&255)<2){aF= *_i32(a,uint32(l3<<2)+uint32(_consts[181]))
b=aF
goto c
}
b=512
goto c
d:if l4!=0{goto m
}
n:aL= *_i32(a,uint32(l0)+uint32(_consts[183]))
af=0
N=0
if N<b{goto o
}
O=N
p:h=f
i=e
j=O
z=af
A=af
q:if j!=0{goto r
}
k=1
R=aL<<(uint(k)%32)-16
ai=base.I64_extend_i32_u(int32(uint32(k<<(uint(R)%32))>>(uint(k)%32)))
aj=base.I64_extend_i32_u(R)
*_i64(a,uint32(c+8))=int64(uint64(z+ai)>>(uint(aj)%64))
d=int64(uint64(ai+A)>>(uint(aj)%64))
goto a
s:aN= *_i32(a,uint32(l0)+uint32(_consts[183]))
ak=0
S=0
if S<b{goto t
}
T=S
u:l=f
n=e
o=T
p=l5
B=ak
C=ak
v:if o!=0{goto w
}
q=1
W=aN<<(uint(q)%32)-16
aq=base.I64_extend_i32_u(int32(uint32(q<<(uint(W)%32))>>(uint(q)%32)))
ar=base.I64_extend_i32_u(W)
*_i64(a,uint32(c+8))=int64(uint64(B+aq)>>(uint(ar)%64))
d=int64(uint64(C+aq)>>(uint(ar)%64))
goto a
m:aK= *_i32(a,uint32(l0)+uint32(_consts[184]))
if aK!=0{goto s
}
goto n
o:O=b
goto p
r:P= *_i32(a,uint32(h))
ag=base.I64_extend_i32_s(P)
aM= *_i32(a,uint32(i))
ah=base.I64_extend_i32_s(P-aM)
Q=4
h=h+Q
i=i+Q
j=j-1
z=ag*ag+z
A=ah*ah+A
goto q
t:T=b
goto u
w:aO=int32(*_i16(a,uint32(p)))
al=int64(*_u8(a,uint32(l4+aO)))
U= *_i32(a,uint32(l))
aP= *_i32(a,uint32(n))
am=al*base.I64_extend_i32_s(U-aP)
an=512
ao=10
V=4
ap=base.I64_extend_i32_s(U)*al
l=l+V
n=n+V
o=o-1
p=p+2
B=int64(uint64(ap*ap+an)>>(uint(ao)%64))+B
C=C+int64(uint64(am*am+an)>>(uint(ao)%64))
goto v
x:at=0
ab=0
if ab<b{goto y
}
ac=ab
z:v=f
w=e
x=ac
y=l5
F=at
G=at
A:if x!=0{goto B
}
g=base.I64_extend_i32_u(int32(0))
*_i64(a,uint32(c+8))=int64(uint64(F+g)>>(uint(g)%64))
d=int64(uint64(G+g)>>(uint(g)%64))
goto a
e:aQ= *_i32(a,uint32(l0)+uint32(_consts[184]))
if aQ!=0{goto x
}
goto f
g:Y=b
goto h
j:u= *_i32(a,uint32(r))
aR= *_i32(a,uint32(s))
Z=u-aR
aa=4
r=r+aa
s=s+aa
t=t-1
D=D+base.I64_extend_i32_u(Z*Z)
E=E+base.I64_extend_i32_u(u*u)
goto i
y:ac=b
goto z
B:aS=int32(*_i16(a,uint32(y)))
au=int64(*_u8(a,uint32(l4+aS)))
ad= *_i32(a,uint32(v))
aT= *_i32(a,uint32(w))
av=au*base.I64_extend_i32_s(ad-aT)
aw=512
ax=10
ae=4
ay=base.I64_extend_i32_s(ad)*au
v=v+ae
w=w+ae
x=x-1
y=y+2
F=int64(uint64(ay*ay+aw)>>(uint(ax)%64))+F
G=G+int64(uint64(av*av+aw)>>(uint(ax)%64))
goto A
k:aA=base.I64_extend_i32_u(K-2)
aC=az<<(uint(aA)%64)
aD=d<<(uint(aA)%64)
goto l
}
func Fn29766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,s,e,g,t,d,h,i,j,k,u,l,n,o,v,f int32
var w,x,p,y,q,r,z,c int32
b=0
if b<l2{c=b
goto a
}
s= *_i32(a,uint32(l1)+4048)
e= *_i32(a,uint32(s))
g=int32(*_u16(a,uint32(e)+155))
if g&128==0{goto b
}
d=1
c:h=int32(1)<<(uint(l3)%32)
if h&399376!=0{c=b
goto a
}
i=int32(*_u8(a,uint32(l3)+uint32(_consts[185])))
if h&99848!=0{goto d
}
if l5!=0{goto e
}
k=1
u=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l3)%32))&k|d<<(uint(k)%32))+uint32(_consts[188])))
l=u
f:n=l&255
if n==0{c=b
goto a
}
o=n
g:v= *_i32(a,uint32(l1+g&7<<2)+uint32(_consts[186]))
if v!=0{c=b
goto a
}
f= *_i32(a,uint32(d*24+o<<2)+uint32(_consts[187]))
if d!=0{goto h
}
if f<=0{c=b
goto a
}
w=int32(*_u8(a,uint32(e)+79))
if w!=0{goto i
}
p=e+2
j:y=int32(*_u8(a,uint32(p)))
q=l0+f*3328+i*832+33256
r=y
k:z= *_i32(a,uint32(q+r<<6+l4<<2))
c=z
a:return c
b:t=int32(*_i8(a,uint32(e)+16))
d=base.B2i32(0<t)
goto c
d:l=d
goto f
e:if d!=0{goto l
}
j=2
m:o=j
goto g
l:j=1
goto m
h:if f<=0{c=b
goto a
}
q=l0+f<<8+32232
r=i
goto k
i:x=int32(*_u8(a,uint32(e)+78))
p=x+25619648
goto j
}
func Fn29804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var h,i,l,b,c,f,g,n,d,e int32
var j,o,k,p int64
if l6&1==0{h=l6
}else{if l10==0{h=l6
}else{h=l6-base.B2i32(int32(1)<<(uint(l1)%32)&131077!=0)
}
}
if l7&1==0{i=l7
}else{if l9==0{i=l7
}else{i=l7-base.B2i32(int32(1)<<(uint(l1)%32)&65539!=0)
}
}
l=2
b=h<<(uint(l)%32)>>(uint(l10)%32)
c=i<<(uint(l)%32)>>(uint(l9)%32)
if l8==0{d=b
e=c
}else{f= *_i32(a,uint32(l8))
if f== -1{d=b
e=c
}else{g= *_i32(a,uint32(l8)+4)
if g== -1{d=b
e=c
}else{n=16384
if base.B2i32(f==n)&base.B2i32(g==n)!=0{d=b
e=c
}else{j=base.I64_extend_i32_s(f<<3-131072)+base.I64_extend_i32_s(f)*base.I64_extend_i32_s(c)
if j<0{o=0-int64(uint64(128-j)>>8)
}else{o=int64(uint64(j+128)>>8)
}
k=base.I64_extend_i32_s(g<<3-131072)+base.I64_extend_i32_s(g)*base.I64_extend_i32_s(b)
if k<0{p=0-int64(uint64(128-k)>>8)
}else{p=int64(uint64(k+128)>>8)
}
d=base.I32_wrap_i64(p)>>6
e=base.I32_wrap_i64(o)>>6
}
}
}
}
*_i32(a,uint32(l0)+16)=l5
*_i32(a,uint32(l0)+12)=l4
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l2+l5*d+e
return
}
func Fn29890(m*base.Module,l0 int32){a:=m.M
var k,b,l,n,o,c,p,q,s,t,e,f,g,d,h,i int32
var j,r,u int32
k=int32(*_u8(a,uint32(l0-29)))
b=2
l=k+b
n=int32(*_u8(a,uint32(l0-31)))
o=int32(*_u8(a,uint32(l0-30)))
c=1
p=int32(uint32(l+n+o<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l0)+32)=uint8(p)
q=o+b
s=int32(*_u8(a,uint32(l0-32)))
t=int32(uint32(q+s+n<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l0))=uint8(t)
e=int32(*_u8(a,uint32(l0-28)))
f=int32(uint32(e+(q+k<<(uint(c)%32)))>>(uint(b)%32))
*_u8(a,uint32(l0)+64)=uint8(f)
*_u8(a,uint32(l0)+1)=uint8(p)
*_u8(a,uint32(l0)+33)=uint8(f)
g=int32(*_u8(a,uint32(l0-27)))
d=int32(uint32(l+e<<(uint(c)%32)+g)>>(uint(b)%32))
*_u8(a,uint32(l0)+96)=uint8(d)
*_u8(a,uint32(l0)+2)=uint8(f)
*_u8(a,uint32(l0)+65)=uint8(d)
*_u8(a,uint32(l0)+34)=uint8(d)
*_u8(a,uint32(l0)+3)=uint8(d)
h=int32(*_u8(a,uint32(l0-26)))
i=int32(uint32(h+(e+g<<(uint(c)%32))+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+97)=uint8(i)
j=int32(*_u8(a,uint32(l0-25)))
r=int32(uint32(j+(g+h<<(uint(c)%32))+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+98)=uint8(r)
*_u8(a,uint32(l0)+35)=uint8(i)
*_u8(a,uint32(l0)+66)=uint8(i)
u=int32(uint32(j+h+j<<(uint(c)%32)+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+99)=uint8(u)
*_u8(a,uint32(l0)+67)=uint8(r)
return
}
func Fn29891(m*base.Module,l0 int32){a:=m.M
var s,j,b,k,l,c,t,n,o,p,e,f,g,d,u,q int32
var h,i,r,v int32
s=int32(*_u8(a,uint32(l0)+95))
j=int32(*_u8(a,uint32(l0)+31))
b=2
k=j+b
l=int32(*_u8(a,uint32(l0)+63))
c=1
t=int32(uint32(s+(k+l<<(uint(c)%32)))>>(uint(b)%32))
*_u8(a,uint32(l0)+96)=uint8(t)
n=int32(*_u8(a,uint32(l0-c)))
o=n+b
p=int32(uint32(l+(o+j<<(uint(c)%32)))>>(uint(b)%32))
*_u8(a,uint32(l0)+97)=uint8(p)
*_u8(a,uint32(l0)+64)=uint8(p)
e=int32(*_u8(a,uint32(l0-33)))
f=int32(uint32(k+n<<(uint(c)%32)+e)>>(uint(b)%32))
*_u8(a,uint32(l0)+98)=uint8(f)
*_u8(a,uint32(l0)+65)=uint8(f)
*_u8(a,uint32(l0)+32)=uint8(f)
g=int32(*_u8(a,uint32(l0-32)))
d=int32(uint32(o+g+e<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l0)+99)=uint8(d)
*_u8(a,uint32(l0)+66)=uint8(d)
*_u8(a,uint32(l0)+33)=uint8(d)
*_u8(a,uint32(l0))=uint8(d)
u=int32(*_u8(a,uint32(l0-29)))
q=int32(*_u8(a,uint32(l0-30)))
h=int32(*_u8(a,uint32(l0-31)))
i=int32(uint32(e+h+g<<(uint(c)%32)+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+67)=uint8(i)
*_u8(a,uint32(l0)+34)=uint8(i)
*_u8(a,uint32(l0)+1)=uint8(i)
r=int32(uint32(q+g+h<<(uint(c)%32)+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+35)=uint8(r)
*_u8(a,uint32(l0)+2)=uint8(r)
v=int32(uint32(h+u+q<<(uint(c)%32)+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+3)=uint8(v)
return
}
func Fn30003(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,o,e,Q,R,S,f,T,U,p,V,W,X,h,q,Y int32
var i,b,r,s,t,u,v,w,x,y,z,A,B,C,D,E int32
var Z,F,j,k,G,aa,ab,H,ac,I,ad,ae,af,J,K,L int32
var N,O,P,ag,ah,l,g,n int32
var d int64
c=0
if l0==c{n=c
goto d
}
if l1==0{n=c
goto d
}
o=l2>>31
e= *_i32(a,uint32(l0)+8)
if l2^o-o<e<<2{l=c
goto a
}
Q= *_i32(a,uint32(l0))
if Q==0{goto f
}
f= *_i32(a,uint32(l0)+12)
if l0==0{goto g
}
T= *_i32(a,uint32(l0)+156)
Fn38023(m,T)
a=m.M
U= *_i32(a,uint32(l0)+160)
Fn38023(m,U)
a=m.M
d=0
*_i64(a,uint32(l0)+52)=d
*_i64(a,uint32(l0)+156)=d
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+32)=d
p=0
*_i32(a,uint32(l0)+40)=p
V= *_i32(a,uint32(l0))
if V==p{goto h
}
X=Fn30008(m,l0)
a=m.M
h=X
e:if h==0{l=c
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[189]))
Y= *(*int32)(unsafe.Add(a,_consts[190]))
if q!=Y{goto i
}
j:E= *(*int32)(unsafe.Add(a,_consts[189]))
Z= *(*int32)(unsafe.Add(a,_consts[191]))
if E!=Z{goto k
}
l:F= *_i32(a,uint32(l0)+52)
if f<=0{l=1
goto a
}
if f!=1{goto m
}
O=l1
P=F
n:ag= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[ag].(func(*base.Module,int32,int32,int32))(m,O,e,P)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
g=1
c:n=g
d:return n
o:g=1
goto c
a:g=l
goto c
f:R=Fn30002(m,l1,l1+1,l1+2,l1+3,l2,float32(0),0,l0)
a=m.M
S=m.ExcPending
if S==0{g=R
goto c
}
b:return 0
g:h=1
goto e
h:W=Fn30009(m,l0)
a=m.M
h=W
goto e
i:i=18890
*(*int32)(unsafe.Add(a,_consts[193]))=i
*(*int32)(unsafe.Add(a,_consts[194]))=i
*(*int32)(unsafe.Add(a,_consts[195]))=18891
*(*int32)(unsafe.Add(a,_consts[196]))=18892
*(*int32)(unsafe.Add(a,_consts[197]))=18893
*(*int32)(unsafe.Add(a,_consts[198]))=18894
*(*int32)(unsafe.Add(a,_consts[199]))=18895
*(*int32)(unsafe.Add(a,_consts[200]))=18896
*(*int32)(unsafe.Add(a,_consts[201]))=18897
*(*int32)(unsafe.Add(a,_consts[202]))=18898
*(*int32)(unsafe.Add(a,_consts[203]))=18899
*(*int32)(unsafe.Add(a,_consts[204]))=18900
*(*int32)(unsafe.Add(a,_consts[205]))=18901
*(*int32)(unsafe.Add(a,_consts[206]))=18902
*(*int32)(unsafe.Add(a,_consts[207]))=18903
*(*int32)(unsafe.Add(a,_consts[208]))=i
b=18904
*(*int32)(unsafe.Add(a,_consts[209]))=b
*(*int32)(unsafe.Add(a,_consts[210]))=b
r=18905
*(*int32)(unsafe.Add(a,_consts[211]))=r
s=18906
*(*int32)(unsafe.Add(a,_consts[212]))=s
t=18907
*(*int32)(unsafe.Add(a,_consts[213]))=t
u=18908
*(*int32)(unsafe.Add(a,_consts[214]))=u
v=18909
*(*int32)(unsafe.Add(a,_consts[215]))=v
w=18910
*(*int32)(unsafe.Add(a,_consts[216]))=w
x=18911
*(*int32)(unsafe.Add(a,_consts[217]))=x
y=18912
*(*int32)(unsafe.Add(a,_consts[218]))=y
z=18913
*(*int32)(unsafe.Add(a,_consts[219]))=z
A=18914
*(*int32)(unsafe.Add(a,_consts[220]))=A
B=18915
*(*int32)(unsafe.Add(a,_consts[221]))=B
C=18916
*(*int32)(unsafe.Add(a,_consts[222]))=C
D=18917
*(*int32)(unsafe.Add(a,_consts[223]))=D
*(*int32)(unsafe.Add(a,_consts[224]))=b
*(*int32)(unsafe.Add(a,_consts[225]))=b
*(*int32)(unsafe.Add(a,_consts[226]))=b
*(*int32)(unsafe.Add(a,_consts[227]))=r
*(*int32)(unsafe.Add(a,_consts[228]))=s
*(*int32)(unsafe.Add(a,_consts[229]))=t
*(*int32)(unsafe.Add(a,_consts[230]))=u
*(*int32)(unsafe.Add(a,_consts[231]))=v
*(*int32)(unsafe.Add(a,_consts[232]))=w
*(*int32)(unsafe.Add(a,_consts[233]))=x
*(*int32)(unsafe.Add(a,_consts[234]))=y
*(*int32)(unsafe.Add(a,_consts[235]))=z
*(*int32)(unsafe.Add(a,_consts[236]))=A
*(*int32)(unsafe.Add(a,_consts[237]))=B
*(*int32)(unsafe.Add(a,_consts[238]))=C
*(*int32)(unsafe.Add(a,_consts[239]))=D
*(*int32)(unsafe.Add(a,_consts[240]))=b
*(*int32)(unsafe.Add(a,_consts[241]))=18918
*(*int32)(unsafe.Add(a,_consts[242]))=18919
*(*int32)(unsafe.Add(a,_consts[192]))=18920
*(*int32)(unsafe.Add(a,_consts[243]))=18921
*(*int32)(unsafe.Add(a,_consts[244]))=18922
*(*int32)(unsafe.Add(a,_consts[245]))=18923
*(*int32)(unsafe.Add(a,_consts[246]))=18924
*(*int32)(unsafe.Add(a,_consts[247]))=18925
*(*int32)(unsafe.Add(a,_consts[248]))=18926
*(*int32)(unsafe.Add(a,_consts[190]))=q
goto j
k: *(*int32)(unsafe.Add(a,_consts[249]))=18828
*(*int32)(unsafe.Add(a,_consts[250]))=18829
*(*int32)(unsafe.Add(a,_consts[251]))=18830
*(*int32)(unsafe.Add(a,_consts[252]))=18831
*(*int32)(unsafe.Add(a,_consts[253]))=18832
*(*int32)(unsafe.Add(a,_consts[254]))=18833
*(*int32)(unsafe.Add(a,_consts[255]))=18834
*(*int32)(unsafe.Add(a,_consts[256]))=18835
*(*int32)(unsafe.Add(a,_consts[257]))=18836
*(*int32)(unsafe.Add(a,_consts[258]))=18837
*(*int32)(unsafe.Add(a,_consts[259]))=18838
*(*int32)(unsafe.Add(a,_consts[260]))=18839
*(*int32)(unsafe.Add(a,_consts[191]))=E
goto l
m:j=l1
k=F
G=f&2147483646
p:aa= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,j,e,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
H=j+l2
ac= *_i32(a,uint32(l0)+56)
I=k+ac<<2
ad= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[ad].(func(*base.Module,int32,int32,int32))(m,H,e,I)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(l0)+56)
J=2
K=I+af<<(uint(J)%32)
L=H+l2
N=G-J
if N!=0{j=L
k=K
G=N
goto p
}
if f&1==0{goto o
}
O=L
P=K
goto n
}
func Fn30230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,i,w,x,y,z,A,B,C,j,b int32
var k,l,s,d,D,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{i=g<<2
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(i+w))
y= *_i32(a,uint32(l2)+4)
z= *_i32(a,uint32(y+i))
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(A+i))
C= *_i32(a,uint32(f))
j=x
b=C
k=z
l=B
s=r
for{d=2
D=int32(*_u8(a,uint32(b+d)))
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b+c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[261]))
L= *_i32(a,uint32(o)+uint32(_consts[262]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[263]))
Q= *_i32(a,uint32(o)+uint32(_consts[264]))
R= *_i32(a,uint32(p)+uint32(_consts[261]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+3
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,i,w,x,y,z,A,B,C,j,b int32
var k,l,s,d,D,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{i=g<<2
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(i+w))
y= *_i32(a,uint32(l2)+4)
z= *_i32(a,uint32(y+i))
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(A+i))
C= *_i32(a,uint32(f))
j=x
b=C
k=z
l=B
s=r
for{d=2
D=int32(*_u8(a,uint32(b+d)))
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b+c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[261]))
L= *_i32(a,uint32(o)+uint32(_consts[262]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[263]))
Q= *_i32(a,uint32(o)+uint32(_consts[264]))
R= *_i32(a,uint32(p)+uint32(_consts[261]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,i,w,x,y,z,A,B,C,j,b int32
var k,l,s,D,d,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{i=g<<2
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(i+w))
y= *_i32(a,uint32(l2)+4)
z= *_i32(a,uint32(y+i))
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(A+i))
C= *_i32(a,uint32(f))
j=x
b=C
k=z
l=B
s=r
for{D=int32(*_u8(a,uint32(b)))
d=2
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b+c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b+d)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[261]))
L= *_i32(a,uint32(o)+uint32(_consts[262]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[263]))
Q= *_i32(a,uint32(o)+uint32(_consts[264]))
R= *_i32(a,uint32(p)+uint32(_consts[261]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+3
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,e,f,g,h,i,w,x,y,z,A,B,C,j,b int32
var k,l,s,D,d,n,E,c,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
e= *_i32(a,uint32(v)+20)
f=l1
g=l3
h=l4
for{i=g<<2
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(i+w))
y= *_i32(a,uint32(l2)+4)
z= *_i32(a,uint32(y+i))
A= *_i32(a,uint32(l2))
B= *_i32(a,uint32(A+i))
C= *_i32(a,uint32(f))
j=x
b=C
k=z
l=B
s=r
for{D=int32(*_u8(a,uint32(b)))
d=2
n=e+D<<(uint(d)%32)
E= *_i32(a,uint32(n)+2048)
c=1
F=int32(*_u8(a,uint32(b+c)))
o=e+F<<(uint(d)%32)
G= *_i32(a,uint32(o)+1024)
H=int32(*_u8(a,uint32(b+d)))
p=e+H<<(uint(d)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u8(a,uint32(l))=uint8(J)
K= *_i32(a,uint32(n)+uint32(_consts[261]))
L= *_i32(a,uint32(o)+uint32(_consts[262]))
N= *_i32(a,uint32(p)+3072)
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u8(a,uint32(k))=uint8(O)
P= *_i32(a,uint32(n)+uint32(_consts[263]))
Q= *_i32(a,uint32(o)+uint32(_consts[264]))
R= *_i32(a,uint32(p)+uint32(_consts[261]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u8(a,uint32(j))=uint8(S)
t=s-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
s=t
continue
}
break
break
}
u=1
if 2<=h{f=f+4
g=g+u
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30313(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,J,K,d,k,l,n,o,p,q,f,g,h,r,s,t int32
var u,v,w,x,c,y,b,z,A,B,i,C,D,E,F,G int32
var L,H,j,N,I,O,P,Q int32
e=int32(*_i16(a,uint32(l2)))
J=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=e-J
K= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{}else{k=d&3
if k!=0{l=l2
n=d
o=l4
p=k
q=e
for{f=o+4
g=l+2
h=int32(*_i16(a,uint32(g)))
*_i32(a,uint32(f))=h-q
r=1
s=n-r
t=p-r
if t!=0{l=g
n=s
o=f
p=t
q=h
continue
}
break
break
}
u=g
v=s
w=f
x=h
}else{u=l2
v=d
w=l4
x=e
}
if uint32(l5-2)<3{}else{c=u
y=v
b=w+16
z=x
for{A=int32(*_i16(a,uint32(c+2)))
*_i32(a,uint32(b-12))=A-z
B=8
i=4
C=int32(*_i16(a,uint32(c+i)))
*_i32(a,uint32(b-B))=C-A
D=int32(*_i16(a,uint32(c+6)))
*_i32(a,uint32(b-i))=D-C
E=c+B
F=int32(*_i16(a,uint32(E)))
*_i32(a,uint32(b))=F-D
G=y-i
if G!=0{c=E
y=G
b=b+16
z=F
continue
}
break
break
}
}
}
L= *_i32(a,uint32(l0)+200)
if L==0{}else{H=K+l1<<2
j=H+52
N= *_i32(a,uint32(j))
I=N-1
*_i32(a,uint32(j))=I
if I!=0{}else{O= *_i32(a,uint32(l0)+200)
P= *_i32(a,uint32(l0)+264)
Q=base.I32_div_u_s(O,P)
*_i32(a,uint32(j))=Q
*_i32(a,uint32(H+12))=19174
}
}
return
}
func Fn30323(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,J,K,d,k,l,n,o,p,q,f,g,h,r,s,t int32
var u,v,w,x,c,y,b,z,A,B,i,C,D,E,F,G int32
var L,H,j,N,I,O,P,Q int32
e=int32(*_u16(a,uint32(l2)))
J=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=e-J
K= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{}else{k=d&3
if k!=0{l=l2
n=d
o=l4
p=k
q=e
for{f=o+4
g=l+2
h=int32(*_u16(a,uint32(g)))
*_i32(a,uint32(f))=h-q
r=1
s=n-r
t=p-r
if t!=0{l=g
n=s
o=f
p=t
q=h
continue
}
break
break
}
u=g
v=s
w=f
x=h
}else{u=l2
v=d
w=l4
x=e
}
if uint32(l5-2)<3{}else{c=u
y=v
b=w+16
z=x
for{A=int32(*_u16(a,uint32(c+2)))
*_i32(a,uint32(b-12))=A-z
B=8
i=4
C=int32(*_u16(a,uint32(c+i)))
*_i32(a,uint32(b-B))=C-A
D=int32(*_u16(a,uint32(c+6)))
*_i32(a,uint32(b-i))=D-C
E=c+B
F=int32(*_u16(a,uint32(E)))
*_i32(a,uint32(b))=F-D
G=y-i
if G!=0{c=E
y=G
b=b+16
z=F
continue
}
break
break
}
}
}
L= *_i32(a,uint32(l0)+200)
if L==0{}else{H=K+l1<<2
j=H+52
N= *_i32(a,uint32(j))
I=N-1
*_i32(a,uint32(j))=I
if I!=0{}else{O= *_i32(a,uint32(l0)+200)
P= *_i32(a,uint32(l0)+264)
Q=base.I32_div_u_s(O,P)
*_i32(a,uint32(j))=Q
*_i32(a,uint32(H+12))=19185
}
}
return
}
func Fn30369(m*base.Module,l0 int32){a:=m.M
var t,u,v,e,f,b,g,h,w,x,c,i,y,j,z,k int32
var A,l,n,B,C,D,E,F,o,p,G,H,q,d,I,J int32
var r,s,K int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
e= *_i32(a,uint32(l0)+72)
if e!=0{goto e
}
f:K=m.G0
m.G0=K+32
return
d:base.Wasm_trap_unreachable()
for{}
e:f=int32(*_u8(a,uint32(e)+uint32(_consts[265])))
b=f-1
if 16<=uint32(f){goto g
}
h:c=b<<4
i= *_i32(a,uint32(l0)+68)
y= *_i32(a,uint32(l0)+28)
if y!=0{goto i
}
l=2
n= *_i32(a,uint32(l0+i<<(uint(l)%32)+92))
B= *_i32(a,uint32(n+c<<(uint(l)%32)))
C=int32(*_i8(a,uint32(c+n+1024)))
Fn30368(m,l0,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j:if b!=0{goto k
}
b:o=0
*_i32(a,uint32(l0)+72)=o
p= *_i32(a,uint32(l0)+76)
if p==o{goto c
}
G= *_i32(a,uint32(l0)+28)
if G!=0{goto c
}
H= *_i32(a,uint32(l0)+80)
q=p
d=H
l:I=int32(*_i8(a,uint32(d)))
Fn30368(m,l0,I,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=1
s=q-r
if s!=0{q=s
d=d+r
goto l
}
c: *_i32(a,uint32(l0)+76)=0
goto f
g:g= *_i32(a,uint32(l0)+48)
h= *_i32(a,uint32(g))
*_i32(a,uint32(h)+20)=40
w= *_i32(a,uint32(h))
m.T0[w].(func(*base.Module,int32))(m,g)
a=m.M
x=m.ExcPending
if x==0{goto h
}
a:return
i:j=2
z= *_i32(a,uint32(l0+i<<(uint(j)%32)+108))
k=z+c<<(uint(j)%32)
A= *_i32(a,uint32(k))
*_i32(a,uint32(k))=A+1
goto j
k:E= *_i32(a,uint32(l0)+72)
Fn30368(m,l0,E,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn30420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var H,I,f,g,h,i,j,b,k,t,J,u,l,n,c,v int32
var o,d,w,p,e,x,y,z,A,q,B,C,D,E,F,r int32
var G,K,s int32
if 0<l4{H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(l0)+112)
f=l2
g=l3
h=l4
i=I
for{j= *_i32(a,uint32(H+f<<2))
b= *_i32(a,uint32(g))
if b&3!=0{k=int32(*_u8(a,uint32(j)))
t=3
J=k<<(uint(t)%32)&2016|int32(uint32(k)>>(uint(t)%32))|k<<8&63488
*_u16(a,uint32(b))=uint16(J)
u=1
l=b+2
n=j+u
c=i-u
}else{l=b
n=j
c=i
}
v=int32(uint32(c)>>1)
if v!=0{o=l
d=n
w=v
for{p=int32(*_u8(a,uint32(d)))
e=3
x=2016
y=8
z=63488
A=1
q=int32(*_u8(a,uint32(d+A)))
*_i32(a,uint32(o))=p<<(uint(e)%32)&x|int32(uint32(p)>>(uint(e)%32))|p<<(uint(y)%32)&z|(q<<(uint(y)%32)&z|q<<(uint(e)%32)&x|int32(uint32(q)>>(uint(e)%32)))<<16
B=d+2
C=o+4
D=w-A
if D!=0{o=C
d=B
w=D
continue
}
break
break
}
E=C
F=B
}else{E=l
F=n
}
if c&1!=0{r=int32(*_u8(a,uint32(F)))
G=3
K=r<<(uint(G)%32)&2016|int32(uint32(r)>>(uint(G)%32))|r<<8&63488
*_u16(a,uint32(E))=uint16(K)
}else{}
s=1
if uint32(s)<uint32(h){f=f+s
g=g+4
h=h-s
i=c
continue
}
break
break
}
}else{}
return
}
func Fn30449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,G,f,g,h,i,j,b,k,u,H,l,n,c,v,o int32
var d,w,p,e,x,q,y,r,z,A,B,C,D,s,E,I int32
var t int32
if 0<l4{F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(l0)+112)
f=l2
g=l3
h=l4
i=G
for{j= *_i32(a,uint32(F+f<<2))
b= *_i32(a,uint32(g))
if b&3!=0{k=int32(*_i16(a,uint32(j)))
u=3
H=k<<(uint(u)%32)&2016|int32(uint32(k)>>(uint(u)%32))|k<<8&63488
*_u16(a,uint32(b))=uint16(H)
l=b+4
n=j+2
c=i-1
}else{l=b
n=j
c=i
}
v=int32(uint32(c)>>1)
if v!=0{o=l
d=n
w=v
for{p=int32(*_i16(a,uint32(d)))
e=3
x=2016
q=8
y=63488
r=int32(*_i16(a,uint32(d+2)))
*_i32(a,uint32(o))=p<<(uint(e)%32)&x|int32(uint32(p)>>(uint(e)%32))|p<<(uint(q)%32)&y|(r<<(uint(e)%32)&x|int32(uint32(r)>>(uint(e)%32))|r<<(uint(q)%32)&y)<<16
z=d+4
A=o+q
B=w-1
if B!=0{o=A
d=z
w=B
continue
}
break
break
}
C=A
D=z
}else{C=l
D=n
}
if c&1!=0{s=int32(*_i16(a,uint32(D)))
E=3
I=s<<(uint(E)%32)&2016|int32(uint32(s)>>(uint(E)%32))|s<<8&63488
*_u16(a,uint32(C))=uint16(I)
}else{}
t=1
if uint32(t)<uint32(h){f=f+t
g=g+4
h=h-t
i=c
continue
}
break
break
}
}else{}
return
}
func Fn30472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,G,f,g,h,i,j,b,k,u,H,l,n,c,v,o int32
var d,w,p,e,x,q,y,r,z,A,B,C,D,s,E,I int32
var t int32
if 0<l4{F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(l0)+112)
f=l2
g=l3
h=l4
i=G
for{j= *_i32(a,uint32(F+f<<2))
b= *_i32(a,uint32(g))
if b&3!=0{k=int32(*_u16(a,uint32(j)))
u=3
H=k<<(uint(u)%32)&2016|int32(uint32(k)>>(uint(u)%32))|k<<8&63488
*_u16(a,uint32(b))=uint16(H)
l=b+4
n=j+2
c=i-1
}else{l=b
n=j
c=i
}
v=int32(uint32(c)>>1)
if v!=0{o=l
d=n
w=v
for{p=int32(*_u16(a,uint32(d+2)))
e=3
x=2016
q=8
y=63488
r=int32(*_u16(a,uint32(d)))
*_i32(a,uint32(o))=(p<<(uint(e)%32)&x|int32(uint32(p)>>(uint(e)%32))|p<<(uint(q)%32)&y)<<16|(r<<(uint(e)%32)&x|int32(uint32(r)>>(uint(e)%32))|r<<(uint(q)%32)&y)
z=d+4
A=o+q
B=w-1
if B!=0{o=A
d=z
w=B
continue
}
break
break
}
C=A
D=z
}else{C=l
D=n
}
if c&1!=0{s=int32(*_u16(a,uint32(D)))
E=3
I=s<<(uint(E)%32)&2016|int32(uint32(s)>>(uint(E)%32))|s<<8&63488
*_u16(a,uint32(C))=uint16(I)
}else{}
t=1
if uint32(t)<uint32(h){f=f+t
g=g+4
h=h-t
i=c
continue
}
break
break
}
}else{}
return
}
func Fn30595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,k,l,n,o,p,d,e,h,f,q,D,E,b,F,G int32
var r,H,s,t,I,u,v,w,J,K,c,L,N,x,O,y int32
var z,i,P,j,A,B,C int32
g=0
k= *_i32(a,uint32(l0)+312)
if k<=g{}else{l= *_i32(a,uint32(l1)+40)
if l==0{}else{n= *_i32(a,uint32(l3))
o=1
p=k
d=l
e=g
h=g
for{if o!=0{f=l2+h<<2
q= *_i32(a,uint32(f))
if d!=0{D= *_i32(a,uint32(f-4))
E= *_i32(a,uint32(n+e<<2))
b=0
for{F=int32(*_u8(a,uint32(b+D)))
G=int32(*_u8(a,uint32(b+q)))
r=1
H=int32(uint32(F+G*3+r)>>2)
*_u8(a,uint32(b+E))=uint8(H)
s=b+r
t= *_i32(a,uint32(l1)+40)
if uint32(s)<uint32(t){b=s
continue
}
break
break
}
I= *_i32(a,uint32(f))
u=I
v=t
}else{u=q
v=d
}
if v==0{i=0
}else{w=4
J= *_i32(a,uint32(f+w))
K= *_i32(a,uint32(n+e<<2+w))
c=0
for{L=int32(*_u8(a,uint32(c+J)))
N=int32(*_u8(a,uint32(c+u)))
x=2
O=int32(uint32(L+N*3+x)>>(uint(x)%32))
*_u8(a,uint32(c+K))=uint8(O)
y=c+1
z= *_i32(a,uint32(l1)+40)
if uint32(y)<uint32(z){c=y
continue
}
break
break
}
i=z
}
P= *_i32(a,uint32(l0)+312)
j=P
A=i
B=i
}else{j=p
A=d
B=0
}
C=e+2
if C<j{o=B
p=j
d=A
e=C
h=h+1
continue
}
break
break
}
}
}
return
}
func Fn30612(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,d,o,p,g,h,q,i,j,r,s,e,f,k int32
var l,t,u,v,w,x int32
var y,z,A,B int64
_,_=u,w
n=m.G0
c=n-48
m.G0=c
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+20)
if d<=0{goto b
}
o= *_i32(a,uint32(b)+116)
if o<d{goto b
}
p= *_i32(a,uint32(b)+112)
i=p+d<<2
d:j= *_i32(a,uint32(i))
if j!=0{e=j
goto e
}
a: *_i32(a,uint32(b)+24)=d
r= *_i32(a,uint32(b)+112)
s= *_i32(a,uint32(r))
e=s
e:f=e
f:k=int32(*_u8(a,uint32(f)))
if k==0{goto c
}
l=f+1
if k!=37{f=l
goto f
}
t=int32(*_u8(a,uint32(l)))
if t!=115{goto c
}
*_i32(a,uint32(c)+32)=b+24
u=Fn37958(m,l1,200,e,c+32)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
h:m.G0=c+48
return
b:g= *_i32(a,uint32(b)+120)
if g==0{goto a
}
h= *_i32(a,uint32(b)+124)
if d<h{goto a
}
q= *_i32(a,uint32(b)+128)
if q<d{goto a
}
i=g+(d-h)<<2
goto d
c:y= *_i64(a,uint32(b)+24)
z= *_i64(a,uint32(b)+32)
A= *_i64(a,uint32(b)+40)
B= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c+24))=B
*_i64(a,uint32(c+16))=A
*_i64(a,uint32(c)+8)=z
*_i64(a,uint32(c))=y
w=Fn37958(m,l1,200,e,c)
a=m.M
x=m.ExcPending
if x==0{goto h
}
g:return
}
func Fn31511(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,K,b,n,p,i,L,j,A,N,q,r,s,c,g,B int32
var C,D,E,F,G,t,d,u,H,v,k,O,l,I,P,w int32
var x,y,h,Q,R,S,o,J,e,f int32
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
f:R=Fn31508(m,b+12,c,0)
a=m.M
if l2!=0{goto B
}
C:o= *_i32(a,uint32(b)+12)
if o==h{goto D
}
J=d+1
if G==0{t=o
d=J
u=u+2
goto n
}
goto w
B:S=int32(uint32(R)>>16)
*_u16(a,uint32(u))=uint16(S)
goto C
D:e=o
f= -1
goto a
}
func Fn31517(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,i,j,k,l,n,o,p,e,f,g,h,q,r,s int32
var b,t int64
c=l2
d=0
*_i32(a,uint32(l0)+56)=d
b=0
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=i
j= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=j
k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=l
*_i32(a,uint32(l0)+8)=k
n= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+40)=l1+48
*_i32(a,uint32(l0)+36)=l1+40
*_i32(a,uint32(l0)+32)=l1+32
*_i32(a,uint32(l0)+28)=l1+28
*_i32(a,uint32(l0)+24)=l1+24
o= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=o
if c!=0{e=69
f=68
g=d
h=70
}else{p=int32(*_u8(a,uint32(l1)+64))
e=66
f=65
g=p
h=67
}
q=int32(*_u8(a,uint32(l1+f)))
r=int32(*_u8(a,uint32(l1+e)))
s=int32(*_u8(a,uint32(l1+h)))
t= *(*int64)(unsafe.Add(a,_consts[266]))
*_i64(a,uint32(l0)+52)=t
*_u8(a,uint32(l0)+48)=uint8(c)
*_u8(a,uint32(l0)+47)=uint8(s)
*_u8(a,uint32(l0)+46)=uint8(r)
*_u8(a,uint32(l0)+45)=uint8(q)
*_u8(a,uint32(l0)+44)=uint8(g)
return
}
func Fn31603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,P,j,r,s,Q,t,R,c,u,S,T,v,f,U,w int32
var k,l,x,y,V,z,b,g,n,W,A,B,C,D,d,E int32
var F,G,H,I,J,K,L,o,X,h,Y,p,q,Z,N,O int32
var i int32
e=Fn31601(m,l0,l2)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
if l1<=0{goto h
}
if e!=0{i=e
goto a
}
if l3!=0{goto i
}
j:if 28<=uint32(l1){goto k
}
l:b=base.I32_rem_u_s(l1,int32(28))
if b==0{goto b
}
g= *_i32(a,uint32(l2))
if g<=0{goto b
}
n=28-b
W= *_i32(a,uint32(l2)+12)
A=g-1
B=W+A<<2
if A==0{goto m
}
C= -1
D=0
d=B
E=g&2147483646
n:F= *_i32(a,uint32(d))
*_i32(a,uint32(d))=int32(int64(D<<(uint(n)%32))|int64(int32(uint32(F)>>(uint(b)%32))))
G=d-4
H= *_i32(a,uint32(G))
*_i32(a,uint32(G))=F<<(uint(n)%32)&268435455|int32(uint32(H)>>(uint(b)%32))
I=d-8
J=H&int32(int64(C<<(uint(b)%32))^int64(C))
K=E-2
if K!=0{D=J
d=I
E=K
goto n
}
if g&1==0{goto b
}
L=J
o=I
o:X= *_i32(a,uint32(o))
*_i32(a,uint32(o))=int32(int64(L<<(uint(n)%32))|int64(int32(uint32(X)>>(uint(b)%32))))
b:h= *_i32(a,uint32(l2))
if 0<h{goto p
}
if h!=0{goto d
}
e: *_i32(a,uint32(l2)+8)=0
d:i=0
a:return i
c:return 0
h:if l3==0{i=e
goto a
}
j=0
*_i32(a,uint32(l3))=j
*_i32(a,uint32(l3)+8)=j
r= *_i32(a,uint32(l3)+4)
if r<=j{goto f
}
s=r<<2
if s==0{goto f
}
Q= *_i32(a,uint32(l3)+12)
base.MemoryFill(m,Q,int32(0),s)
f:return e
i:t=Fn31617(m,l0,l1,l3)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
if t!=0{i=t
goto a
}
goto j
k:c=base.I32_div_u_s(l1,int32(28))
u=0
if u<c{goto q
}
g:goto l
q:S= *_i32(a,uint32(l2))
if S<=c{goto r
}
T= *_i32(a,uint32(l2)+12)
v=u
f=T
s:U= *_i32(a,uint32(f+c<<2))
*_i32(a,uint32(f))=U
w=f+4
k=v+1
l= *_i32(a,uint32(l2))
if k<l-c{v=k
f=w
goto s
}
x=l-k
if 0<x{goto t
}
z=l
u: *_i32(a,uint32(l2))=z-c
goto g
r:Fn31624(m,l2)
a=m.M
goto g
t:y=x<<2
if y!=0{goto v
}
w:V= *_i32(a,uint32(l2))
z=V
goto u
v:base.MemoryFill(m,w,int32(0),y)
goto w
m:L=0
o=B
goto o
p:Y= *_i32(a,uint32(l2)+12)
p=Y+h<<2-4
q=h+1
x:Z= *_i32(a,uint32(p))
if Z!=0{goto d
}
*_i32(a,uint32(l2))=q-2
N=1
O=q-N
if N<O{p=p-4
q=O
goto x
}
goto e
goto e
}
func Fn32595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ai,b,aj,ak,al,z,A,am,an,ao,ap,aq,B,k,C,p int32
var t,ar,u,as,q,l,e,D,at,E,F,g,G,au,av,aw int32
var H,I,J,c,K,ax,L,N,h,O,P,Q,ay,az,aA,aB int32
var aC,aD,R,S,T,d,U,aE,V,W,i,X,aF,aG,aH,Y int32
var n,Z,r,v,aI,w,aJ,s,o,f,aa,aK,ab,ac,j,ad int32
var ae,aL,aM,aN,aO,x,af,aP,aQ,aR,aS,aT,ag,aU,aV,ah int32
var aW,aX,y int32
_,_,_=aS,aU,aW
ai=m.G0
b=ai-368
m.G0=b
aj= *_i32(a,uint32(l0)+124)
ak= *_i32(a,uint32(l0)+84)
al=int32(*_u8(a,uint32(l0)))
if al!=0{goto k
}
z=l0+84
l:A=aj+z+l1
if l2==0{goto m
}
an=int32(*_u8(a,uint32(A)))
if an==39{goto n
}
y=0
f:m.G0=b+368
return y
k:z=ak
goto l
g:Q=0
Fn32592(m,b+216,l3,Q,l2,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35425(m,b+216,P)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto o
}
ah=Q
p:aW=Fn35414(m,b+216)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
y=ah
goto f
n:au= *_i32(a,uint32(l0)+124)
av= *_i32(a,uint32(l0)+4)
aw=int32(*_u8(a,uint32(l0)))
if aw!=0{goto q
}
H=l0+4
r:I=au<<1+H
J=I+l1<<1
c=int32(*_u16(a,uint32(J)))
if c&63488!=55296{h=c
goto b
}
if c&1024==0{goto s
}
if l1<=0{h=c
goto b
}
N=int32(*_u16(a,uint32(J-2)))
if N&64512!=55296{h=c
goto b
}
h=c+N<<10-56613888
b:O=h
t:P=O
goto g
u:ao= *_i32(a,uint32(l0)+124)
ap= *_i32(a,uint32(l0)+4)
aq=int32(*_u8(a,uint32(l0)))
if aq!=0{goto v
}
B=l0+4
w:k=ao<<1+B
C=1
p=l1-C
t=int32(*_u16(a,uint32(k+p<<(uint(C)%32))))
if l1<2{q=t
l=p
goto h
}
if t&64512!=56320{q=t
l=p
goto h
}
ar=int32(*_u16(a,uint32(k+l1<<1-4)))
if ar&64512==55296{goto x
}
u=p
y:as=int32(*_u16(a,uint32(k+u<<1)))
q=as
l=u
h:e=q&65535
if q&63488!=55296{g=e
goto c
}
if e&1024==0{goto z
}
if l<=0{g=e
goto c
}
F=int32(*_u16(a,uint32(k+l<<1-2)))
if F&64512!=55296{g=e
goto c
}
g=e+F<<10-56613888
c:G=g
A:P=G
goto g
m:am=int32(*_u8(a,uint32(A-1)))
if am==39{goto u
}
y=0
goto f
v:B=ap
goto w
x:u=l1-2
goto y
z:D=l+1
at= *_i32(a,uint32(l0)+128)
if D==at{g=e
goto c
}
E=int32(*_u16(a,uint32(k+D<<1)))
if E&64512!=56320{g=e
goto c
}
G=e<<10+E-56613888
goto A
q:H=av
goto r
s:K=l1+1
ax= *_i32(a,uint32(l0)+128)
if K==ax{h=c
goto b
}
L=int32(*_u16(a,uint32(I+K<<1)))
if L&64512!=56320{h=c
goto b
}
O=c<<10+L-56613888
goto t
a:return 0
o:if l2==0{goto B
}
aF= *_i32(a,uint32(l0)+124)
aG= *_i32(a,uint32(l0)+4)
aH=int32(*_u8(a,uint32(l0)))
if aH!=0{goto C
}
Y=l0+4
D:n=aF<<1+Y
Z=1
r=l1-Z
v=int32(*_u16(a,uint32(n+r<<(uint(Z)%32))))
if l1<2{s=v
o=r
goto i
}
if v&64512!=56320{s=v
o=r
goto i
}
aI=int32(*_u16(a,uint32(n+l1<<1-4)))
if aI&64512==55296{goto E
}
w=r
F:aJ=int32(*_u16(a,uint32(n+w<<1)))
s=aJ
o=w
i:f=s&65535
if s&63488!=55296{j=f
goto d
}
if f&1024==0{goto G
}
if o<=0{j=f
goto d
}
ac=int32(*_u16(a,uint32(n+o<<1-2)))
if ac&64512!=55296{j=f
goto d
}
j=f+ac<<10-56613888
d:ad=j
H:ae=ad
I:Fn32592(m,b- -64,l3,1,l2,l4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn35425(m,b- -64,ae)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto J
}
aO= *_i32(a,uint32(l4))
if 0<aO{goto K
}
if l2==1{goto L
}
x=l3+2360
j:af=Fn35514(m,b,x)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn32077(m,l0,l1,af,0,l4)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn35521(m,af)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ag=aQ
M:aU=Fn35414(m,b- -64)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ah=ag
goto p
B:aB= *_i32(a,uint32(l0)+124)
aC= *_i32(a,uint32(l0)+4)
aD=int32(*_u8(a,uint32(l0)))
if aD!=0{goto N
}
R=l0+4
O:S=aB<<1+R
T=S+l1<<1
d=int32(*_u16(a,uint32(T)))
if d&63488!=55296{i=d
goto e
}
if d&1024==0{goto P
}
if l1<=0{i=d
goto e
}
W=int32(*_u16(a,uint32(T-2)))
if W&64512!=55296{i=d
goto e
}
i=d+W<<10-56613888
e:X=i
Q:ae=X
goto I
N:R=aC
goto O
P:U=l1+1
aE= *_i32(a,uint32(l0)+128)
if U==aE{i=d
goto e
}
V=int32(*_u16(a,uint32(S+U<<1)))
if V&64512!=56320{i=d
goto e
}
X=d<<10+V-56613888
goto Q
C:Y=aG
goto D
E:w=l1-2
goto F
G:aa=o+1
aK= *_i32(a,uint32(l0)+128)
if aa==aK{j=f
goto d
}
ab=int32(*_u16(a,uint32(n+aa<<1)))
if ab&64512!=56320{j=f
goto d
}
ad=f<<10+ab-56613888
goto H
J:ag=0
goto M
K:x=l3+1860
goto j
L:x=l3+2168
goto j
}
func Fn32766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,D,E,d,b,F,G,g,H,I,c,J,k,K,l,L int32
var N,O,P,Q,e,s,R,S,n,j,t,T,f,o,p,U int32
var h,V,W,X,Y,Z,aa,ab,ac,ad int32
var u,i,v,w,x,y,z,A,B,q,r int64
var ae float64
_,_=aa,ac
C=m.G0
D=m.G4
if C-D<65536{goto d
}
E=m.G0
d=E-112
m.G0=d
b=Fn32037(m,d+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
u= *_i64(a,uint32(l1))
*_i64(a,uint32(d)+8)=u
*_i64(a,uint32(d))=u
G=m.G0
g=G-16
m.G0=g
H= *_i32(a,uint32(l4))
if 0<H{goto c
}
Fn32040(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=Fn34278(m,64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i=0
*_i64(a,uint32(c)+8)=i
k=0
*_u8(a,uint32(c)+4)=uint8(k)
*_u16(a,uint32(c)+16)=uint16(k)
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+40)=i
*_i64(a,uint32(c)+48)=i
*_u16(a,uint32(c)+56)=uint16(k)
*_i32(a,uint32(c))=25855028
v= *_i64(a,uint32(d))
*_i64(a,uint32(g)+8)=v
*_i64(a,uint32(g))=v
Fn32431(m,c,g,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l= *_i32(a,uint32(b)+20)
if l!=0{goto e
}
f: *_i32(a,uint32(b)+20)=c
P=Fn32432(m,c,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto g
}
*_i32(a,uint32(b)+24)=1
W= *_i32(a,uint32(b)+20)
ae=Fn32416(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_f64(a,uint32(b)+8)=ae
c:m.G0=g+16
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+24)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,l2,l3,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn32044(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
m.G0=d+112
return l2
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:L= *_i32(a,uint32(l))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32))(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto f
g:e= *_i32(a,uint32(b)+20)
w=0
s= *_i32(a,uint32(e)+12)
R= *_i32(a,uint32(e)+8)
S= *_i32(a,uint32(e)+44)
n=R+S
j=s+n-1
if 0<=j{goto h
}
q=w
i:V=int32(*_u8(a,uint32(e)+16))
if V&1!=0{goto j
}
r=q
k: *_i64(a,uint32(b)+8)=r
if uint64(r+2147483648)<=4294967295{goto l
}
*_i32(a,uint32(b)+24)=5
goto c
h:t=2
x= *_i64(a,uint32(e)+48)
T=int32(*_u8(a,uint32(e)+56))
f=j-n
y=w
o=j<<(uint(t)%32)-n<<(uint(t)%32)
z=base.I64_extend_i32_u(j)+1
m:if T&1!=0{goto n
}
if 15<uint32(f){h=0
goto b
}
h=base.I32_wrap_i64(int64(uint64(x)>>(uint(base.I64_extend_i32_u(o))%64)))&15
b:A=base.I64_extend8_s(base.I64_extend_i32_u(h))+y*10
B=z-1
if 0<B{f=f-1
y=A
o=o-4
z=B
goto m
}
q=A
goto i
n:p=0
if f<p{h=p
goto b
}
if s<=f{h=p
goto b
}
U=int32(*_u8(a,uint32(f+base.I32_wrap_i64(x))))
h=U
goto b
j:r=0-q
goto k
l: *_i32(a,uint32(b)+24)=2
goto c
}
func Fn33514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,t,b,d,u,h,v,l,n,i,w,j,e,x,o,p int32
var y,q,z,k,f,r,A,s,B,C,g int32
_=y
c=0
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
d=int32(*_i16(a,uint32(l0)+4))
if d&17!=0{h=c
goto b
}
if d&2!=0{h=l0+6
goto b
}
u= *_i32(a,uint32(l0)+16)
h=u
b:v= *_i32(a,uint32(l0)+8)
if d<0{goto d
}
l=d>>5
e:n=int32(*_u16(a,uint32(l2)+4))
i=base.I32_extend16_s(n)
if n&17!=0{j=c
goto c
}
if i&2!=0{goto f
}
w= *_i32(a,uint32(l2)+16)
j=w
c:e=0
x= *_i32(a,uint32(l2)+8)
if i<e{goto g
}
o=i>>5
h:p=0
y=Fn35747(m,h+l1<<1,l-l1,j,o,p,b+8,b+4,b+12)
a=m.M
q= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(l2)+8)
k=int32(*_i16(a,uint32(l2)+4))
if k<p{goto i
}
f=k>>5
j:if q!=f{goto k
}
l:C= *_i32(a,uint32(b)+8)
g=C
a:m.G0=b+16
return g
d:l=v
goto e
f:j=l2+6
goto c
g:o=x
goto h
i:f=z
goto j
k:if f==0{g=e
goto a
}
r=f-1
if q!=r{g=e
goto a
}
A= *_i32(a,uint32(l2)+16)
if k&2!=0{goto m
}
s=A
n:B=int32(*_u16(a,uint32(r<<1+s)))
if B!=46{g=e
goto a
}
goto l
m:s=l2+6
goto n
}
func Fn33592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,v,k,l,w,x,y,c,n,o,z,p,A,B,C,D int32
var q,r,E,F,G,j,s,H,b,t,d,g,I,J,K,L int32
var N,e,h,u,O,P,Q,R,S,T,U,i int32
_,_=O,Q
f=0
v= *_i32(a,uint32(l1))
if f<v{i=f
goto b
}
k= *_i32(a,uint32(l0)+108)
if k==0{i=f
goto b
}
l= *_i32(a,uint32(l0)+120)
w= *_i32(a,uint32(l0)+116)
if w<=l{i=f
goto b
}
x= *_i32(a,uint32(k+l<<2))
y=m.G0
c=y-80
m.G0=c
n=0
*_i32(a,uint32(c)+76)=n
o=Fn35679(m,n,9393026,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=Fn35666(m,o,8591141,o,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn35656(m,p,x,c+76,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l1))
if 0<D{goto g
}
*_i32(a,uint32(c)+8)=B
b=c+12
t=8
d= *_i32(a,uint32(c)+76)
*_u16(a,uint32(b)+4)=uint16(t)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(c+t))
if g==0{goto h
}
if d< -1{goto c
}
if 0&base.B2i32(d== -1)!=0{goto c
}
if d== -1{goto i
}
J=int32(*_u16(a,uint32(g+d<<1)))
if J!=0{goto c
}
e=d
h=8
e:if e<=1023{goto j
}
*_i32(a,uint32(b)+8)=e
u=h| -32
k: *_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(u)
*_i32(a,uint32(b)+12)=e+1
f:O=Fn35528(m,l0+4,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+4)=S
d:Fn35641(m,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
m.G0=c+80
U= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=U+1
i=l0+4
b:return i
a:return 0
g:q=int32(*_u16(a,uint32(l0)+8))
if q&1!=0{goto l
}
G= *_i32(a,uint32(l0)+12)
j=base.I32_extend16_s(q)
if j<0{goto m
}
s=j>>5
n:if s==0{goto d
}
H=j&30
*_u16(a,uint32(l0)+8)=uint16(H)
goto d
l:r=l0+4
E=int32(*_u8(a,uint32(r)+4))
if E&1!=0{goto o
}
p:goto d
o:F=2
*_u16(a,uint32(r)+4)=uint16(F)
goto p
m:s=G
goto n
h:I=2
*_u16(a,uint32(b)+4)=uint16(I)
goto f
i:if d!= -1{e=d
h=8
goto e
}
L=Fn35766(m,g)
a=m.M
N=int32(*_u16(a,uint32(b)+4))
e=L
h=N
goto e
c:K=1
*_u16(a,uint32(b)+4)=uint16(K)
*_i64(a,uint32(b)+12)=0
goto f
j:u=h&31|e<<5
goto k
}
func Fn33600(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,r,s,t,u,v,w,x,y,z,A,B,b,d int32
var C,h,i,c,e,f,D,E,F,g,j,G,k,l,H,I int32
var n int32
o=Fn33602(m,l0+188,1,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+808)=o
q=Fn33602(m,l0+252,2,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+812)=q
s=Fn33602(m,l0+316,1,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+816)=s
u=Fn33602(m,l0+380,2,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+820)=u
w=Fn33602(m,l0+444,0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+824)=w
y=Fn33602(m,l0+508,0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+828)=y
A= *_i32(a,uint32(l1))
if 0<A{goto b
}
B=0
*_u8(a,uint32(l0)+832)=uint8(B)
b=0
c:d= *_i32(a,uint32(l0+808+b<<2))
C= *_i32(a,uint32(d)+4)
if C<=0{goto e
}
i=0
c=i
e=i
f:f=0
if c<f{g=f
goto d
}
D= *_i32(a,uint32(d)+4)
if D<=c{g=f
goto d
}
E= *_i32(a,uint32(d)+12)
F= *_i32(a,uint32(E+c<<2))
g=F
d:j= *_i32(a,uint32(g)+8)
if j!=0{goto g
}
if e!=0{goto h
}
k=0
i:l=c+1
H= *_i32(a,uint32(d)+4)
if l<H{c=l
e=k
goto f
}
h:I=int32(*_u8(a,uint32(l0)+832))
if I!=0{goto b
}
n=b+1
if n!=6{b=n
goto c
}
b:return
a:return
e:h=b+1
if h==6{goto b
}
b=h
goto c
g:if e==0{k=base.B2i32(j==1)
goto i
}
G=1
*_u8(a,uint32(l0)+832)=uint8(G)
return
}
func Fn33615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,v,w,h,d,x,y,z,A,e,i,B,f,C,D int32
var E,g,F,G,H,j,k,I,J,K,L,c,N,O,l,P int32
var n,o,Q,R,S,p,T,q,r,U,V int32
var W,X,s,Y int64
var Z,t float64
_,_,_=x,Q,U
u=m.G0
b=u-336
m.G0=b
v= *_i32(a,uint32(l4))
if 0<v{goto b
}
w=m.G0
h=16
d=w-h
m.G0=d
x=Fn37732(m,d)
a=m.M
W= *_i64(a,uint32(d))
X= *_i64(a,uint32(d)+8)
m.G0=d+h
s=1000
Y=base.I64_div_s(X,s)
y= *_i32(a,uint32(l1)+24)
if y!=6{goto b
}
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+24)
if A==6{goto d
}
e=0
e:if e==0{goto b
}
i=Fn15043(m,e,26254212,25885348,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if i==0{goto f
}
t=base.F64_convert_i64_s(W*s+Y)
g=i
g:F= *_i32(a,uint32(g))
G= *_i32(a,uint32(F)+24)
m.T0[G].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,g,t,0,b+332,b+328,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=b- -64
k=0
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b))=26254004
if j==k{goto h
}
J=0
*_i32(a,uint32(b)+16)=j
*_u16(a,uint32(b)+4)=uint16(J)
*_i32(a,uint32(b)+12)=128
i:K= *_i32(a,uint32(b)+328)
L= *_i32(a,uint32(b)+332)
c=Fn33611(m,l0,K+L,0,b,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l4))
if 0<O{goto c
}
l=0
P= *_i32(a,uint32(c)+8)
n=int32(*_i16(a,uint32(c)+4))
if n<l{goto j
}
o=n>>5
k:Q=Fn35560(m,l2,c,l,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l3)+4)
if S!=17{goto c
}
p=0
*_i32(a,uint32(l3)+8)=p
T= *_i32(a,uint32(c)+8)
q=int32(*_i16(a,uint32(c)+4))
if q<p{goto l
}
r=q>>5
m: *_i32(a,uint32(l3)+12)=r
c:U=Fn35521(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+336
return l2
d:e=z
goto e
a:return 0
f:f=Fn15043(m,e,26254212,25829636,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f==0{goto b
}
D= *_i32(a,uint32(f)+136)
Z=Fn31681(m,f,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t=Z
g=D
goto g
h:I=2
*_u16(a,uint32(b)+4)=uint16(I)
goto i
j:o=P
goto k
l:r=T
goto m
}
func Fn34451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,ac,ad,ae,c,af,F,G,H,f,I,j,k,J,l,ag int32
var ah,K,n,L,o,p,N,ai,q,r,s,g,t,aj,ak,O int32
var P,u,v,w,x,Q,y,R,al,S,am,an,T,e,ao,ap int32
var aq,ar,h,z,as,at,au,av,A,d,B,C,aw,U,D,V int32
var W,ax,X,ay,az,Y,E,Z,aA,aB,aC,aD,aE,aF,aG,aa int32
var ab,aH,b int32
i=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto h
}
ae=m.G0
c=ae-32
m.G0=c
af= *_i32(a,uint32(l6))
if 0<af{b=i
goto a
}
F=0
G= *_i32(a,uint32(l1))
if G!=0{goto i
}
N= *_i32(a,uint32(l1)+16)
if N<=0{goto j
}
ai= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(l3)+4)
r=N
s=F
k:g=int32(uint32(r+s)>>1)
t= *_i32(a,uint32(ai+g<<2))
if 0<=t{goto l
}
ak= *_i32(a,uint32(q)+12)
O=ak+t&2147483647
m:P=Fn37990(m,l2,O)
a=m.M
if P<0{goto n
}
if P==0{w=g
x=q
goto d
}
u=r
v=g+1
o:if v<u{r=u
s=v
goto k
}
e=0
c:if e==0{goto p
}
ao= *_i32(a,uint32(l3))
ap= *_i32(a,uint32(ao)+40)
m.T0[ap].(func(*base.Module,int32,int32,int32))(m,c+16,l3,l6)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
ar= *_i32(a,uint32(l6))
if 0<ar{b=i
goto a
}
h= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l5))=h
if h==0{goto q
}
if h<=0{goto e
}
z=Fn34278(m,h<<2)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if z==0{goto e
}
at= *_i32(a,uint32(l4))
Fn34280(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l4))=z
av= *_i32(a,uint32(l5))
if av<=0{b=1
goto a
}
A=z
d=0
r:B=c+16
C=0
if d<C{E=C
goto f
}
aw= *_i32(a,uint32(B)+8)
if aw<=d{E=C
goto f
}
U= *_i32(a,uint32(B))
if U!=0{goto s
}
ay= *_i32(a,uint32(B)+4)
az= *_i32(a,uint32(ay+d<<2))
Y=az
t: *_i32(a,uint32(l3)+12)=Y
E=1
f:if E!=0{goto u
}
g:aa=1
ab=d+aa
aH= *_i32(a,uint32(l5))
if ab<aH{A=A+4
d=ab
goto r
}
b=aa
a:m.G0=c+32
return b
h:base.Wasm_trap_unreachable()
for{}
d:Q= *_i32(a,uint32(l1)+8)
if Q!=0{goto v
}
am= *_i32(a,uint32(l1)+12)
an= *_i32(a,uint32(am+w<<2))
T=an
w: *_i32(a,uint32(l3)+12)=T
e=1
goto c
i:H= *_i32(a,uint32(l1)+16)
if H<=0{goto x
}
f= *_i32(a,uint32(l3)+4)
I= *_i32(a,uint32(f)+20)
j=H
k=F
y:J=j+k
l=int32(*_u16(a,uint32(G+J&-2)))
if l<I{goto z
}
ah= *_i32(a,uint32(f)+12)
K=ah+l+(0-I)
A:n=int32(uint32(J)>>1)
L=Fn37990(m,l2,K)
a=m.M
if L<0{goto B
}
if L==0{w=n
x=f
goto d
}
o=j
p=n+1
C:if p<o{j=o
k=p
goto y
}
e=0
goto c
x:e=0
goto c
z:ag= *_i32(a,uint32(f)+4)
K=ag+l
goto A
B:o=n
p=k
goto C
j:e=0
goto c
l:aj= *_i32(a,uint32(q)+4)
O=aj+t
goto m
n:u=g
v=s
goto o
v:y=int32(*_u16(a,uint32(Q+w<<1)))
R= *_i32(a,uint32(x)+32)
if R<=y{goto D
}
S=y
E:T=S|1610612736
goto w
D:al= *_i32(a,uint32(x)+28)
S=al+(y-R)
goto E
p:b=1
goto a
b:return 0
q:b=1
goto a
e: *_i32(a,uint32(l6))=7
b=i
goto a
s:D=int32(*_u16(a,uint32(U+d<<1)))
V= *_i32(a,uint32(l3)+4)
W= *_i32(a,uint32(V)+32)
if W<=D{goto F
}
X=D
G:Y=X|1610612736
goto t
F:ax= *_i32(a,uint32(V)+28)
X=ax+(D-W)
goto G
u:Z=0
*_i32(a,uint32(c)+12)=Z
aA= *_i32(a,uint32(l3))
aB= *_i32(a,uint32(aA)+16)
aC=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,l3,c+12,l6)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
aE=Fn34435(m,l0+4,aC,l6)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(A))=aE
aG= *_i32(a,uint32(l6))
if 0<aG{b=Z
goto a
}
goto g
goto g
}
func Fn34704(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,n,o,f,g,b,e,c,p,q,r,h,s,t,u int32
var v,w,x,y,z,A,d,B,C,D,i,E,F,G,H,I int32
var J,K,L,N,j,O int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l1))
if 0<o{goto b
}
if l2<=3500{goto e
}
f: *_i32(a,uint32(l1))=31
b:O=m.G0
m.G0=O+32
return
d:base.Wasm_trap_unreachable()
for{}
e:f=3501
if l2<=f{goto g
}
g=l2
h:b=l0
e=l2
i:c= *_i32(a,uint32(b)+8)
if c==0{goto c
}
p= *_i32(a,uint32(c))
if p==0{goto j
}
Fn34704(m,c,l1,e+1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:d= *_i32(a,uint32(b)+12)
if d==0{goto b
}
B= *_i32(a,uint32(d))
if B==0{goto k
}
N= *_i32(a,uint32(l1))
if 0<N{goto b
}
j=e+1
if g!=j{b=d
e=j
goto i
}
goto f
g:g=f
goto h
j:q= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(q)+8)
h=Fn34702(m,r,l1,e+1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+8)=h
t= *_i32(a,uint32(l1))
if t<=0{goto l
}
x=Fn34700(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn33742(m,x)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
l: *_i32(a,uint32(h)+4)=b
u=Fn34700(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn33742(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
k:C= *_i32(a,uint32(d)+8)
D= *_i32(a,uint32(C)+8)
i=Fn34702(m,D,l1,e+1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+12)=i
F= *_i32(a,uint32(l1))
if 0<F{goto m
}
*_i32(a,uint32(i)+4)=b
J=Fn34700(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn33742(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
m:G=Fn34700(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn33742(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn34805(m*base.Module,l0 int32)int32{a:=m.M
var i,p,q,r,d,b,s,c,t,u,v,j,w,k,l,e int32
var g,x,y,z,f,A,B,n,C,D,E,o,F,G,H,I int32
var J,K,h int32
var L int64
i=0
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
d=r-16
m.G0=d
*_i32(a,uint32(d)+12)=0
b=Fn34278(m,144)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{h=i
goto b
}
c=d+12
*_i32(a,uint32(b)+104)=32
t=2
*_u16(a,uint32(b)+8)=uint16(t)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
*_i32(a,uint32(b))=25988120
L= *_i64(a,uint32(l0)+108)
*_i64(a,uint32(b)+108)=L
u=Fn35873(m,b+116,20621,0,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
*_i32(a,uint32(b)+140)=j
w= *_i32(a,uint32(c))
if j<w{goto c
}
k= *_i32(a,uint32(l0)+120)
if 0<k{goto g
}
h:G= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(b)+140)=G
c:H= *_i32(a,uint32(d)+12)
if H<=0{goto i
}
I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32))(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=i
b:m.G0=d+16
return h
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:l=l0+116
e=0
j:g=0
if e<g{f=g
goto d
}
x= *_i32(a,uint32(l)+4)
if x<=e{f=g
goto d
}
y= *_i32(a,uint32(l)+12)
z= *_i32(a,uint32(y+e<<2))
f=z
d:A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A)+28)
n=m.T0[B].(func(*base.Module,int32)int32)(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if n!=0{goto e
}
D= *_i32(a,uint32(c))
if 0<D{goto e
}
*_i32(a,uint32(c))=7
e:Fn35879(m,u,n,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=e+1
if k!=o{e=o
goto j
}
F= *_i32(a,uint32(c))
if 0<F{goto c
}
goto h
i:h=b
goto b
}
func Fn34929(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,k,e,l,n,o,c,f,g,h,a,i,j int32
d= -1
if 34<uint32((l1-2)&255){a=d
goto a
}
if uint32(l0)<=55295{goto d
}
if uint32(l0)<=65535{goto e
}
if 1114111<uint32(l0){c=4756
goto b
}
n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[268]))))
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&126+n<<1)+uint32(_consts[267]))))
c=l0&31+o<<2
b:f=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[267]))))
if 703<uint32(f){goto c
}
g=int32(uint32(f)>>6)
if g==0{goto c
}
a=g-1
a:i=base.I32_extend8_s(a)
if l1<=i{goto f
}
j=i
g:return j
c:if uint32(l0-97)<=25{a=l0-87
goto a
}
if uint32(l0-65)<=25{a=l0-55
goto a
}
if uint32(l0-65345)<=25{a=l0-55
goto a
}
if 26<=uint32(l0-65313){goto h
}
h=l0-23
i:a=h
goto a
d:k=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[267]))))
c=l0&31+k<<2
goto b
e:if uint32(l0)<56320{goto j
}
e=0
k:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[267]))))
c=l0&31+l<<2
goto b
j:e=640
goto k
h:h= -1
goto i
f:j=d
goto g
}
func Fn34939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,f,y,z,T,aG,A,B,U,C,b,V,aH,r,aI int32
var aJ,aK,D,E,F,W,i,o,X,Y,Z,c,aL,aa,s,ab int32
var aM,aN,aO,G,H,ac,ad,ae,af,aP,ag,j,ah,aQ,ai,aj int32
var ak,t,u,k,aR,I,J,al,K,d,am,aS,v,aT,aU,aV int32
var L,N,O,an,l,p,ao,ap,aq,e,aW,ar,w,as,aX,aY int32
var aZ,P,Q,at,au,av,aw,a0,ax,n,ay,a1,az,aA,aB,x int32
var R,S,a2,aC,aD,aE,aF,q int32
g= *_i32(a,uint32(l0)+8)
if g==0{goto o
}
h=g+2
f=int32(*_u16(a,uint32(g)))
y= *_i32(a,uint32(l0)+12)
if 0<=y{goto p
}
if uint32(f)<48{goto q
}
if uint32(f)<64{goto r
}
if base.I32_extend16_s(f)<0{goto b
}
u=f&63
if uint32(f)<16448{k=h
goto g
}
if 32704<=uint32(f){goto s
}
k=g+4
g:if 47<uint32(u){R=k
S=u
goto h
}
if u!=0{goto t
}
aR=int32(*_u16(a,uint32(k)))
I=aR
J=k+2
u:al=I+1
if 5<=I{goto v
}
ao=al
ap=J
w:aq=ao+1
e=ap
x:aW=int32(*_u16(a,uint32(e)))
if aW==l1{goto y
}
a0=int32(*_u16(a,uint32(e)+2))
ax=a0&32767
if uint32(ax)<16384{n=e+4
goto i
}
if ax!=32767{n=e+6
goto i
}
n=e+8
i:ay=aq-1
if 2<ay{aq=ay
e=n
goto x
}
a1=int32(*_u16(a,uint32(n)))
if a1==l1{goto z
}
aA=0
*_i32(a,uint32(l0)+8)=aA
aB=aA
A:x=aB
c:return x
o:return 0
a:return q
b:aF=0
*_i32(a,uint32(l0)+8)=aF
q=aF
goto a
p:if l1!=f{goto b
}
*_i32(a,uint32(l0)+8)=h
z=1
*_i32(a,uint32(l0)+12)=y-z
if y!=0{q=z
goto a
}
T=int32(*_u16(a,uint32(h)))
if uint32(T)<64{q=z
goto a
}
return int32(uint32(T)>>15)^3
q:if f!=0{goto B
}
aG=int32(*_u16(a,uint32(h)))
A=aG
B=g+4
C:U=A+1
if 5<=A{goto D
}
X=U
Y=B
E:Z=X+1
c=Y
F:aL=int32(*_u16(a,uint32(c)))
if aL==l1{goto G
}
aP=int32(*_u16(a,uint32(c)+2))
ag=aP&32767
if uint32(ag)<16384{j=c+4
goto j
}
if ag!=32767{j=c+6
goto j
}
j=c+8
j:ah=Z-1
if 2<ah{Z=ah
c=j
goto F
}
aQ=int32(*_u16(a,uint32(j)))
if aQ==l1{goto H
}
aj=0
*_i32(a,uint32(l0)+8)=aj
ak=aj
I:t=ak
d:return t
B:A=f
B=h
goto C
D:C=U
b=B
J:V=int32(uint32(C)>>1)
aH=int32(*_u16(a,uint32(b)))
if l1<aH{goto K
}
F=C-V
W=int32(*_u16(a,uint32(b)+2))
if uint32(W)<64512{goto L
}
if W==65535{goto M
}
i=F
o=b+6
e:if 5<i{C=i
b=o
goto J
}
X=i
Y=o
goto E
K:r=int32(*_u16(a,uint32(b)+2))
if uint32(r)<64512{D=r
E=b+4
goto k
}
if r==65535{goto N
}
aK=int32(*_u16(a,uint32(b)+4))
D=aK|r<<16+67108864
E=b+6
k:i=V
o=E+D<<1
goto e
N:aI=int32(*_u16(a,uint32(b)+6))
aJ=int32(*_u16(a,uint32(b)+4))
D=aI|aJ<<16
E=b+8
goto k
L:i=F
o=b+4
goto e
M:i=F
o=b+8
goto e
G:aa=c+2
s=int32(*_i16(a,uint32(aa)))
if s<0{goto O
}
ab=s&65535
if uint32(s)<16384{G=ab
H=c+4
goto l
}
if s!=32767{goto P
}
aN=int32(*_u16(a,uint32(c)+6))
aO=int32(*_u16(a,uint32(c)+4))
G=aN|aO<<16
H=c+8
l:ac=1
ad=H+G<<(uint(ac)%32)
ae=int32(*_u16(a,uint32(ad)))
if 64<=uint32(ae){goto Q
}
af=ac
R: *_i32(a,uint32(l0)+8)=ad
t=af
goto d
O: *_i32(a,uint32(l0)+8)=aa
t=2
goto d
P:aM=int32(*_u16(a,uint32(c)+4))
G=aM|ab<<16-1073741824
H=c+6
goto l
Q:af=int32(uint32(ae)>>15)^3
goto R
H: *_i32(a,uint32(l0)+8)=j+2
ai=int32(*_u16(a,uint32(j)+2))
if uint32(ai)<64{ak=1
goto I
}
t=int32(uint32(ai)>>15)^3
goto d
h:a2=int32(*_u16(a,uint32(R)))
if l1!=a2{goto b
}
aC=R+2
*_i32(a,uint32(l0)+8)=aC
*_i32(a,uint32(l0)+12)=S-49
aD=1
if S!=48{q=aD
goto a
}
aE=int32(*_u16(a,uint32(aC)))
if uint32(aE)<64{q=aD
goto a
}
return int32(uint32(aE)>>15)^3
r:R=h
S=f
goto h
s:k=g+6
goto g
t:I=u
J=k
goto u
v:K=al
d=J
S:am=int32(uint32(K)>>1)
aS=int32(*_u16(a,uint32(d)))
if l1<aS{goto T
}
O=K-am
an=int32(*_u16(a,uint32(d)+2))
if uint32(an)<64512{goto U
}
if an==65535{goto V
}
l=O
p=d+6
f:if 5<l{K=l
d=p
goto S
}
ao=l
ap=p
goto w
T:v=int32(*_u16(a,uint32(d)+2))
if uint32(v)<64512{L=v
N=d+4
goto m
}
if v==65535{goto W
}
aV=int32(*_u16(a,uint32(d)+4))
L=aV|v<<16+67108864
N=d+6
m:l=am
p=N+L<<1
goto f
W:aT=int32(*_u16(a,uint32(d)+6))
aU=int32(*_u16(a,uint32(d)+4))
L=aT|aU<<16
N=d+8
goto m
U:l=O
p=d+4
goto f
V:l=O
p=d+8
goto f
y:ar=e+2
w=int32(*_i16(a,uint32(ar)))
if w<0{goto X
}
as=w&65535
if uint32(w)<16384{P=as
Q=e+4
goto n
}
if w!=32767{goto Y
}
aY=int32(*_u16(a,uint32(e)+6))
aZ=int32(*_u16(a,uint32(e)+4))
P=aY|aZ<<16
Q=e+8
n:at=1
au=Q+P<<(uint(at)%32)
av=int32(*_u16(a,uint32(au)))
if 64<=uint32(av){goto Z
}
aw=at
aa: *_i32(a,uint32(l0)+8)=au
x=aw
goto c
X: *_i32(a,uint32(l0)+8)=ar
x=2
goto c
Y:aX=int32(*_u16(a,uint32(e)+4))
P=aX|as<<16-1073741824
Q=e+6
goto n
Z:aw=int32(uint32(av)>>15)^3
goto aa
z: *_i32(a,uint32(l0)+8)=n+2
az=int32(*_u16(a,uint32(n)+2))
if uint32(az)<64{aB=1
goto A
}
x=int32(uint32(az)>>15)^3
goto c
}
func Fn34952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,o,d,y,p,e,z,q,A,c,f,g,B,h,r int32
var s,t,b,i,j,u,C,v,D,w,x,k int32
l=int32(*_u16(a,uint32(l0)+12))
n=l&2
o= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(o+l1<<3))
y= *_i32(a,uint32(l0)+16)
p=base.I32_extend16_s(l)
if p<0{goto b
}
e=p>>5
c:if uint32(d)<uint32(e){goto d
}
c=65535
e:f=l3+1
if f<c{goto f
}
g=f
g:if c<=f{k=g
goto a
}
B= *_i32(a,uint32(l0)+24)
if n!=0{goto h
}
h=B
i:r=1
s=4
t= *_i32(a,uint32(o+l2<<3))
b=l3+2
i=(t+l3)<<(uint(r)%32)+h+s
j=h+(l3+d)<<(uint(r)%32)+s
j:u=65535
if uint32(b+d)<uint32(e){goto k
}
v=u
l:if uint32(b+t)<uint32(e){goto m
}
w=u
n:if v&65535==w&65535{goto o
}
k=b-1
a:return k
b:e=y
goto c
d:z= *_i32(a,uint32(l0)+24)
if n!=0{goto p
}
q=z
q:A=int32(*_u16(a,uint32(d<<1+q)))
c=A
goto e
p:q=l0+14
goto q
f:g=c
goto g
h:h=l0+14
goto i
k:C=int32(*_u16(a,uint32(j)))
v=C
goto l
m:D=int32(*_u16(a,uint32(i)))
w=D
goto n
o:x=2
if c<=b{k=g
goto a
}
b=b+1
i=i+x
j=j+x
goto j
}
func Fn34959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,d,b,O,P,i,Q,j,w,R,x,S,f,k,l,T int32
var e,U,y,n,g,z,A,o,B,C,D,p,E,q,r,V int32
var W,F,X,s,h,Y,G,c,H,I,Z,J,t,K,aa,L int32
var N,u,ab,ac int32
_,_=V,ab
v=m.G0
d=v+ -64
m.G0=d
b=Fn34278(m,32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b!=0{goto e
}
f:m.G0=d- -64
return b
a:return 0
e:P= *_i32(a,uint32(l0)+72)
i= *_i32(a,uint32(P+l1<<3))
Q= *_i32(a,uint32(l0)+16)
j=int32(*_i16(a,uint32(l0)+12))
if j<0{goto g
}
w=j>>5
h:if uint32(i)<uint32(w){goto i
}
f=65535
j:k=l0+8
l=i+1
T=m.G0
e=T-16
m.G0=e
U= *_i32(a,uint32(k)+8)
y=int32(*_u16(a,uint32(k)+4))
n=base.I32_extend16_s(y)
if n<0{goto k
}
g=n>>5
l:if l<g{goto m
}
z=g
n:A=0
if A<=l{goto o
}
o=A
p:if y&17==0{goto q
}
r:q= -2
r=l0+14
b: *_i32(a,uint32(e)+12)=r+o<<1
V=Fn35510(m,d,0,e+12,q)
a=m.M
W= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=W
m.G0=e+16
F=int32(*_u16(a,uint32(d)+4))
if F&17!=0{s=0
goto c
}
if F&2!=0{goto s
}
X= *_i32(a,uint32(d)+16)
s=X
c:h=s+l2<<1
if l4!=0{goto t
}
G=0
u: *_i32(a,uint32(b)+24)=l4
*_i32(a,uint32(b)+20)=l3
c=0
*_i32(a,uint32(b)+16)=c
*_u8(a,uint32(b)+12)=uint8(c)
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+28)=h
*_i32(a,uint32(b))=26224200
H=l3*37+G+298634171
*_i32(a,uint32(b)+4)=H
if h==c{u=c
goto d
}
I=32
Z=base.I32_div_s(l3-I,I)
if l3<=0{u=c
goto d
}
J=1
t=h
K=c
v:aa=int32(*_u16(a,uint32(t)))
L=aa+K*37
N=t+(Z<<(uint(J)%32)+2)
if uint32(N)<uint32(h+l3<<(uint(J)%32)){t=N
K=L
goto v
}
u=L
d: *_i32(a,uint32(b)+4)=u+H*37
ab=Fn35521(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto f
g:w=Q
goto h
i:R= *_i32(a,uint32(l0)+24)
if j&2!=0{goto w
}
x=R
x:S=int32(*_u16(a,uint32(i<<1+x)))
f=S
goto j
w:x=l0+14
goto x
k:g=U
goto l
m:z=l
goto n
o:o=z
goto p
q:B=g-o
if f<B{goto y
}
C=B
z:D=0
if D<=f{goto A
}
p=D
B:if n&2!=0{goto C
}
E= *_i32(a,uint32(k)+16)
if E!=0{q=p
r=E
goto b
}
goto r
y:C=f
goto z
A:p=C
goto B
C:q=p
r=l0+14
goto b
s:s=v+ -58
goto c
t:Y= *_i32(a,uint32(l4)+4)
G=Y
goto u
}
func Fn35028(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,q,r,g,s,t,i,j,u,c,v,e,k,l,w int32
var x,y,b,z,d,A,B,n,C,D,E,F,o,G,H,f int32
h=0
p= *_i32(a,uint32(l1))
if h<p{f=h
goto c
}
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+20)
g=Fn35224(m,q,26227656,r,22708,0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
if 0<t{f=h
goto c
}
i=0
if g==i{c=i
goto d
}
j= *_i32(a,uint32(g)+4)
if j==0{c=i
goto d
}
u=Fn35210(m,j)
a=m.M
c=u+j
d:v= *_i32(a,uint32(l1))
if 0<v{goto e
}
e=13
k=int32(*_i8(a,uint32(c)+69))
if 33<uint32(k&65534){d=e
goto b
}
if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&515!=0{d=e
goto b
}
l= *_i32(a,uint32(k<<2)+uint32(_consts[269]))
w=int32(*_u8(a,uint32(l)+17))
if w==0{d=e
goto b
}
x= *_i32(a,uint32(l)+4)
if x!=1{d=e
goto b
}
y= *_i32(a,uint32(c))
if y!=100{d=e
goto b
}
b=Fn34278(m,228)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b!=0{goto f
}
d=7
b: *_i32(a,uint32(l1))=d
e:Fn35230(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
c:return f
a:return 0
f:base.MemoryCopy(m,b,l,int32(228))
A=0
*_u8(a,uint32(b)+16)=uint8(A)
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=g
B= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(B)+4)
if n!=0{goto g
}
o=b
h:G= *_i32(a,uint32(l1))
if G<=0{f=o
goto c
}
goto e
g:C= *_i32(a,uint32(c))
m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,b,l0,c+C,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
if E<=0{f=b
goto c
}
Fn34280(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
goto h
}
func Fn35178(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,c,b,q,r,s,g,h,e,d,i,t,u int32
var j,f,k,l,n,o int64
p=int32(*_u8(a,uint32(l1)+8))
if p==0{goto c
}
d:return
c:c= *_i32(a,uint32(l1)+24)
b=Fn34278(m,84)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
*_i32(a,uint32(l0)+8)=b
if b!=0{goto f
}
*_i32(a,uint32(l2))=7
g:t=255
*_u8(a,uint32(l0)+61)=uint8(t)
u=65533
*_u16(a,uint32(l0)+108)=uint16(u)
goto d
e:return
f:if c==0{goto a
}
r=int32(*_u8(a,uint32(c)))
if r!=106{goto a
}
s=int32(*_u8(a,uint32(c)+1))
if s!=97{goto a
}
j=433760635709555203
g=1
h=int32(*_u8(a,uint32(c)+2))
if h==0{e=g
f=j
goto b
}
if h==95{e=g
f=j
goto b
}
a:e=0
f=73751958669950983
b: *_u8(a,uint32(b)+74)=uint8(e)
d=0
*_i32(a,uint32(b)+65)=d
i=1
*_u8(a,uint32(b)+64)=uint8(i)
*_u8(a,uint32(l0)+36)=uint8(d)
*_u16(a,uint32(b)+72)=uint16(i)
*_i64(a,uint32(b)+76)=f
*_u8(a,uint32(b)+75)=uint8(d)
k= *(*int64)(unsafe.Add(a,_consts[270]))
*_i64(a,uint32(b))=k
l= *(*int64)(unsafe.Add(a,_consts[271]))
*_i64(a,uint32(b)+8)=l
n= *(*int64)(unsafe.Add(a,_consts[272]))
*_i64(a,uint32(b)+16)=n
o= *(*int64)(unsafe.Add(a,_consts[273]))
*_i64(a,uint32(b)+24)=o
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+40)=l
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+56)=o
*_i32(a,uint32(l0)+56)=d
goto g
}
func Fn35338(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,x,e,a,c,y,o,z,i,f,p,A,B,q,r,s int32
var t,d,j,u,C,k,v,g,D,E,l,w,n int32
h=0
if l1<h{goto e
}
e=l1
f:if e<=0{n=h
goto a
}
a=h
c=l0
b:y=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if y==45{goto g
}
if a!=0{goto h
}
d=c
i:j=c+1
if j-l0<e{a=d
c=j
goto b
}
u=j-d
if u<0{goto j
}
k=u
k:if 6<uint32(k-2){goto l
}
v=k
g=d
m:D=int32(*(*int8)(unsafe.Add(b,uint32(g))))
if uint32((D&223-65)&255)<26{goto c
}
E=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if uint32((E-48)&255)<=9{goto c
}
return 0
e:x=Fn37997(m,l0)
b=m.M
e=x
goto f
a:return n
g:if a==0{goto n
}
o=c-a
if o<0{goto o
}
i=o
p:if 6<uint32(i-2){goto q
}
f=a
p=i
r:A=int32(*(*int8)(unsafe.Add(b,uint32(f))))
if base.B2i32(uint32((A&223-65)&255)<26)==0{goto s
}
t:q=1
r=p-q
if r!=0{f=f+q
p=r
goto r
}
s=0
t=c+1
if t-l0<e{a=s
c=t
goto b
}
n=s
goto a
n:return 0
o:z=Fn37997(m,a)
b=m.M
i=z
goto p
q:return 0
u:return 0
s:B=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if 9<uint32((B-48)&255){goto u
}
goto t
h:d=a
goto i
j:C=Fn37997(m,d)
b=m.M
k=C
goto k
l:return 0
d:n=l
goto a
c:l=1
w=v-l
if w!=0{v=w
g=g+l
goto m
}
goto d
goto d
}
func Fn35339(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,x,e,a,c,y,o,z,i,f,p,A,B,q,r,s int32
var t,d,j,u,C,k,v,g,D,E,l,w,n int32
h=0
if l1<h{goto e
}
e=l1
f:if e<=0{n=h
goto a
}
a=h
c=l0
b:y=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if y==45{goto g
}
if a!=0{goto h
}
d=c
i:j=c+1
if j-l0<e{a=d
c=j
goto b
}
u=j-d
if u<0{goto j
}
k=u
k:if 7<uint32(k-1){goto l
}
v=k
g=d
m:D=int32(*(*int8)(unsafe.Add(b,uint32(g))))
if uint32((D&223-65)&255)<26{goto c
}
E=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if uint32((E-48)&255)<=9{goto c
}
return 0
e:x=Fn37997(m,l0)
b=m.M
e=x
goto f
a:return n
g:if a==0{goto n
}
o=c-a
if o<0{goto o
}
i=o
p:if 7<uint32(i-1){goto q
}
f=a
p=i
r:A=int32(*(*int8)(unsafe.Add(b,uint32(f))))
if base.B2i32(uint32((A&223-65)&255)<26)==0{goto s
}
t:q=1
r=p-q
if r!=0{f=f+q
p=r
goto r
}
s=0
t=c+1
if t-l0<e{a=s
c=t
goto b
}
n=s
goto a
n:return 0
o:z=Fn37997(m,a)
b=m.M
i=z
goto p
q:return 0
u:return 0
s:B=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if 9<uint32((B-48)&255){goto u
}
goto t
h:d=a
goto i
j:C=Fn37997(m,d)
b=m.M
k=C
goto k
l:return 0
d:n=l
goto a
c:l=1
w=v-l
if w!=0{v=w
g=g+l
goto m
}
goto d
goto d
}
func Fn35340(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,x,e,a,c,y,o,z,i,f,p,A,B,q,r,s int32
var t,d,j,u,C,k,v,g,D,E,l,w,n int32
h=0
if l1<h{goto e
}
e=l1
f:if e<=0{n=h
goto a
}
a=h
c=l0
b:y=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if y==45{goto g
}
if a!=0{goto h
}
d=c
i:j=c+1
if j-l0<e{a=d
c=j
goto b
}
u=j-d
if u<0{goto j
}
k=u
k:if 5<uint32(k-3){goto l
}
v=k
g=d
m:D=int32(*(*int8)(unsafe.Add(b,uint32(g))))
if uint32((D&223-65)&255)<26{goto c
}
E=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if uint32((E-48)&255)<=9{goto c
}
return 0
e:x=Fn37997(m,l0)
b=m.M
e=x
goto f
a:return n
g:if a==0{goto n
}
o=c-a
if o<0{goto o
}
i=o
p:if 5<uint32(i-3){goto q
}
f=a
p=i
r:A=int32(*(*int8)(unsafe.Add(b,uint32(f))))
if base.B2i32(uint32((A&223-65)&255)<26)==0{goto s
}
t:q=1
r=p-q
if r!=0{f=f+q
p=r
goto r
}
s=0
t=c+1
if t-l0<e{a=s
c=t
goto b
}
n=s
goto a
n:return 0
o:z=Fn37997(m,a)
b=m.M
i=z
goto p
q:return 0
u:return 0
s:B=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if 9<uint32((B-48)&255){goto u
}
goto t
h:d=a
goto i
j:C=Fn37997(m,d)
b=m.M
k=C
goto k
l:return 0
d:n=l
goto a
c:l=1
w=v-l
if w!=0{v=w
g=g+l
goto m
}
goto d
goto d
}
func Fn35670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
if l2==0{goto a
}
b= *_i32(a,uint32(l2))
if b<=0{goto b
}
c:return 0
a:return 0
b:if l0==0{goto d
}
switch l1{case 0:goto e
case 1:goto f
default:}
*_i32(a,uint32(l2))=1
goto c
d: *_i32(a,uint32(l2))=1
return 0
f:e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(e))
return f
e:c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
return d
}
func Fn35825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,o,p,g,q,r,c,s,h,t,u,b,v,w,e int32
var i,x,y,z,A,B,d,f,C int32
var j,D,E,F,k int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l3))
if 0<p{d=0
goto b
}
if l2!=0{goto e
}
g= *_i32(a,uint32(l1)+60)
q= *_i32(a,uint32(g))
r= *_i32(a,uint32(q)+32)
c=m.T0[r].(func(*base.Module,int32)int32)(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
t= *_i32(a,uint32(l3))
if h<t{d=h
goto b
}
u= *_i32(a,uint32(c)+12)
if 0<u{goto f
}
b=Fn35800(m,l0,64,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l3))
if 0<w{d=b
goto b
}
*_i32(a,uint32(b)+28)=1
*_i64(a,uint32(b)+40)=1
*_i32(a,uint32(b)+60)=c
*_i32(a,uint32(b)+52)=26275256
*_i32(a,uint32(b)+8)=0
j= -1
*_i64(a,uint32(b)+88)=j
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+16)=0
D=int64(*_i32(a,uint32(c)+16))
*_i64(a,uint32(b)+80)=D
e= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+64)=e
*_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+68)=e+32
i= *_i32(a,uint32(l1)+40)
x= *_i32(a,uint32(l1)+28)
if i<=x{goto g
}
y= *_i32(a,uint32(l1)+52)
z= *_i32(a,uint32(y)+40)
F=m.T0[z].(func(*base.Module,int32)int64)(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=F
h:Fn35793(m,b,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+72)=c
d=b
b:f=d
c:C=m.G0
m.G0=C+32
return f
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l3))=16
f=0
goto c
a:return 0
f: *_i32(a,uint32(l3))=16
f=0
goto c
g:E= *_i64(a,uint32(l1)+32)
k=E+base.I64_extend_i32_s(i)
goto h
}
func Fn35900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,h,s,c,i,j,k,d,l,e,t,n,u,v,f,o int32
var g,p,q,w,r,x int32
if l2<0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b<l2{goto a
}
h= *_i32(a,uint32(l0)+8)
if h<=b{goto c
}
f=b
d:o= *_i32(a,uint32(l0)+16)
if l2<f{goto e
}
b: *_i32(a,uint32(o+l2<<2))=l1
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=x+1
a:return
c:s= *_i32(a,uint32(l3))
if 0<s{goto a
}
c= *_i32(a,uint32(l0)+12)
if c<=0{goto f
}
if!(b<c){*_i32(a,uint32(l3))=15
return
}
f:if 1073741824<=h{goto g
}
i=1
j=h<<(uint(i)%32)
k=b+i
if k<j{goto h
}
d=k
i:if d<c{goto j
}
l=c
k:if 0<c{goto l
}
e=d
m:if 536870912<=e{goto n
}
t= *_i32(a,uint32(l0)+16)
n=Fn34279(m,t,e<<2)
a=m.M
u=m.ExcPending
if u!=0{goto o
}
if n==0{goto p
}
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+16)=n
v= *_i32(a,uint32(l0)+4)
f=v
goto d
g: *_i32(a,uint32(l3))=1
return
h:d=j
goto i
j:l=d
goto k
l:e=l
goto m
n: *_i32(a,uint32(l3))=1
return
o:return
p: *_i32(a,uint32(l3))=7
return
e:g=f<<2+o-4
p=f
q:q=4
w= *_i32(a,uint32(g))
*_i32(a,uint32(g+q))=w
r=p-1
if uint32(l2)<uint32(r){g=g-q
p=r
goto q
}
goto b
goto b
}
func Fn35908(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32){a:=m.M
var b,h,s,c,i,j,k,e,l,f,t,n,u,v,d,o int32
var g,p,q,r int32
var w int64
if l2<0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b<l2{goto a
}
h= *_i32(a,uint32(l0)+8)
if h<=b{goto c
}
d=b
d:o= *_i32(a,uint32(l0)+16)
if l2<d{goto e
}
b: *_i32(a,uint32(l0)+4)=d+1
*_i64(a,uint32(o+l2<<3))=l1
a:return
c:s= *_i32(a,uint32(l3))
if 0<s{goto a
}
c= *_i32(a,uint32(l0)+12)
if c<=0{goto f
}
if!(b<c){*_i32(a,uint32(l3))=15
return
}
f:if 1073741824<=h{goto g
}
i=1
j=h<<(uint(i)%32)
k=b+i
if k<j{goto h
}
e=k
i:if e<c{goto j
}
l=c
k:if 0<c{goto l
}
f=e
m:if 268435456<=f{goto n
}
t= *_i32(a,uint32(l0)+16)
n=Fn34279(m,t,f<<3)
a=m.M
u=m.ExcPending
if u!=0{goto o
}
if n==0{goto p
}
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+16)=n
v= *_i32(a,uint32(l0)+4)
d=v
goto d
g: *_i32(a,uint32(l3))=1
return
h:e=j
goto i
j:l=e
goto k
l:f=l
goto m
n: *_i32(a,uint32(l3))=1
return
o:return
p: *_i32(a,uint32(l3))=7
return
e:g=d<<3+o-8
p=d
q:q=8
w= *_i64(a,uint32(g))
*_i64(a,uint32(g+q))=w
r=p-1
if uint32(l2)<uint32(r){g=g-q
p=r
goto q
}
goto b
goto b
}
func Fn35989(m*base.Module,l0 int32)int32{a:=m.M
var b,s,c,d,e,t,f,g,u,h,i,v,j,k,w,l int32
var n,x,o,p,y,z,q int32
var A,B,C,D,E,r int64
if l0!=0{goto c
}
d:q=0
e:return q
c:b=Fn36085(m,40,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{q=0
goto e
}
A= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=A
B= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=B
C= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=C
D= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=D
E= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=E
r=0
*_i64(a,uint32(b))=r
c=0
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+32)=c
*_i64(a,uint32(b)+16)=r
d= *_i32(a,uint32(l0)+4)
if d!=0{goto f
}
g:f= *_i32(a,uint32(l0)+8)
if f!=0{goto h
}
i:h= *_i32(a,uint32(l0)+16)
if h!=0{goto j
}
k:j= *_i32(a,uint32(l0)+28)
if j!=0{goto l
}
m:l= *_i32(a,uint32(l0)+20)
if l!=0{goto n
}
o:o= *_i32(a,uint32(l0)+32)
if o==0{goto p
}
p=Fn36003(m,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+32)=p
if p==0{goto b
}
return b
a:return 0
b:Fn35987(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
f:e=Fn36095(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto b
}
goto g
h:g=Fn36095(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+8)=g
if g==0{goto b
}
goto i
j:i=Fn36095(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+16)=i
if i==0{goto b
}
goto k
l:k=Fn36095(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+28)=k
if k==0{goto b
}
goto m
n:n=Fn36003(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+20)=n
if n==0{goto b
}
goto o
p:return b
}
func Fn36440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int64,l6 int32,l7 int32)int32{a:=m.M
var K,b,f,L,N,O,P,d,g,h,Q,i,R,j,S,k int32
var l,n,T,U,o,V,p,W,e,q,r,X,s,t,Y,u int32
var Z,v,aa,ab int32
var c,w,x,y,z,A,B,C,D,E,F,G,H,I,J int64
K=m.G0
b=K-80
m.G0=b
c=0
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
f=b+32
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=L+1
N=128
*_u8(a,uint32(f))=uint8(N)
O=int32(*_u16(a,uint32(l0)+28))
P=Fn2321(m,O)
a=m.M
*_i32(a,uint32(f)+12)=P
if l1==6{d=22
}else{d=l1
}
if d==5{g=21
}else{g=d
}
if l7!=0{h=l1
}else{h=g
}
*_u8(a,uint32(b)+33)=uint8(h)
Q= *_i32(a,uint32(l0)+128)
i= *_i32(a,uint32(Q)+544)
if i==0{j=0
}else{R= *_i32(a,uint32(i)+4)
j=R
}
S=20
*_u16(a,uint32(b)+36)=uint16(S)
k=65535
l=(j+l3)&k
n=8
T=(l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32)))&k
*_u16(a,uint32(b)+34)=uint16(T)
U= *_i32(a,uint32(l0)+128)
o= *_i32(a,uint32(U)+544)
if o==0{p=0
}else{V= *_i32(a,uint32(o)+4)
p=V
}
W=int32(*_u8(a,uint32(b)+36))
e=p+l3+W
q=8
*_i32(a,uint32(b)+40)=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(e,q)
w=56
x=65280
y=40
z=16711680
A=24
B=4278190080
C=8
*_i64(a,uint32(b)+56)=l4<<(uint(w)%64)|l4&x<<(uint(y)%64)|(l4&z<<(uint(A)%64)|l4&B<<(uint(C)%64))|(int64(uint64(l4)>>(uint(C)%64))&B|int64(uint64(l4)>>(uint(A)%64))&z|(int64(uint64(l4)>>(uint(y)%64))&x|int64(uint64(l4)>>(uint(w)%64))))
D=56
E=65280
F=40
G=16711680
H=24
I=4278190080
J=8
*_i64(a,uint32(b)+64)=l5<<(uint(D)%64)|l5&E<<(uint(F)%64)|(l5&G<<(uint(H)%64)|l5&I<<(uint(J)%64))|(int64(uint64(l5)>>(uint(J)%64))&I|int64(uint64(l5)>>(uint(H)%64))&G|(int64(uint64(l5)>>(uint(F)%64))&E|int64(uint64(l5)>>(uint(D)%64))))
r=8
*_i32(a,uint32(b)+72)=int32(uint32((l6^base.I32_rotr(l6,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(l6,r)
*_i32(a,uint32(b)+12)=44
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=b+32
X= *_i32(a,uint32(l0)+128)
s= *_i32(a,uint32(X)+544)
if s!=0{t=s+8
}else{t=0
}
*_i32(a,uint32(b)+16)=t
Y= *_i32(a,uint32(l0)+128)
u= *_i32(a,uint32(Y)+544)
if u==0{v=0
}else{Z= *_i32(a,uint32(u)+4)
v=Z
}
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=v
aa=Fn36455(m,l0,b,4,1)
a=m.M
ab=m.ExcPending
if ab!=0{return 0
}
m.G0=b+80
return aa
}
func Fn36762(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,b,t,u,v,j,w,f,x,g,e,k,l,y int32
var c,n,h,i,z,o,A,d int32
var p,B,C,D int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
b=s-32
m.G0=b
p=0
*_i64(a,uint32(b)+16)=p
*_i64(a,uint32(b)+24)=p
t= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(b)+8)=t
u= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(b)+12)=u
v= *(*int32)(unsafe.Add(a,_consts[274]))
j=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,1,l0,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<j{goto f
}
if j!=0{goto g
}
n=9530121
h:h=n
c:i=0
Fn36713(m,l0,h,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o= *_i32(a,uint32(b)+20)
if o==0{d=i
goto b
}
m.T0[o].(func(*base.Module,int32,int32))(m,l0,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=i
b:m.G0=b+32
return d
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:f= *_i32(a,uint32(b)+24)
if f!=0{goto i
}
c=Fn38022(m,24)
a=m.M
if c==0{h=8402340
goto c
}
*_i32(a,uint32(l0)+668)=23382
*_i32(a,uint32(l0)+664)=23383
B= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+16)=B
C= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=C
D= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=D
*_i32(a,uint32(l1)+8)=c
d=1
goto b
i:x=Fn37997(m,f)
a=m.M
g=x+1
e=Fn38022(m,g)
a=m.M
if e==0{goto d
}
if g==0{goto d
}
base.MemoryCopy(m,e,f,g)
d: *_i32(a,uint32(l0)+212)=e
if e==0{h=8402340
goto c
}
k=1
l= *_i32(a,uint32(b)+20)
if l==0{d=k
goto b
}
m.T0[l].(func(*base.Module,int32,int32))(m,l0,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=k
goto b
g:n=9058341
goto h
}
func Fn36819(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var n,o,a,d,f,e,c,t,u,p,v,w,l,x,y,i int32
var j,k,q,r,s,g,h int32
n=0
if l2<=n{goto d
}
a=l0
d=l1
f=l2
e=n
e:c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if c==0{g=d
h=e
goto a
}
if 0<=base.I32_extend8_s(c){goto c
}
if c&224==192{goto f
}
if c&240==224{goto g
}
if c&248!=240{goto c
}
if uint32(f)<4{g=d
h=e
goto a
}
w=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
l=63
x=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
y=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
i=w&l|(c<<18&1835008|x&l<<12|y&l<<6)
j= -4
k=a+4
b: *(*int32)(unsafe.Add(b,uint32(d)))=i
q=e+1
r=d+4
s=f+j
if 0<s{a=k
d=r
f=s
e=q
goto e
}
g=r
h=q
a: *(*int32)(unsafe.Add(b,uint32(g)))=0
return h
d:o=0
*(*int32)(unsafe.Add(b,uint32(l1)))=o
return o
c:i=c
j= -1
k=a+1
goto b
f:if f==1{g=d
h=e
goto a
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
i=c<<6&1984|t&63
j= -2
k=a+2
goto b
g:if uint32(f)<3{g=d
h=e
goto a
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
p=63
v=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
i=u&p|(c<<12&61440|v&p<<6)
j= -3
k=a+3
goto b
}
func Fn36937(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,n,w,o,x,y,p,z,f,A,B,q,c,g,h int32
var r,C,s,D,E,F,i,G,H,t,d,j,k,u,I,J int32
var K,L,l,N,O,v int32
b=l1
e=0
for{n=l0+e
w=int32(*_u8(a,uint32(b)))
o=b+1
x=int32(*_u8(a,uint32(o)))
y=w|x<<8&3840
*_u16(a,uint32(n))=uint16(y)
p=2
z=int32(*_u8(a,uint32(b+p)))
f=4
A=int32(*_u8(a,uint32(o)))
B=z<<(uint(f)%32)|int32(uint32(A)>>(uint(f)%32))
*_u16(a,uint32(n+p))=uint16(B)
q=e+f
if q!=512{b=b+3
e=q
continue
}
break
break
}
c=l0+514
g=0
for{h=l1+g
r=h+385
C=int32(*_u8(a,uint32(r)))
s=384
D=int32(*_u8(a,uint32(h+s)))
E=C<<8&3840|D
*_u16(a,uint32(c-2))=uint16(E)
F=int32(*_u8(a,uint32(h+386)))
i=4
G=int32(*_u8(a,uint32(r)))
H=F<<(uint(i)%32)|int32(uint32(G)>>(uint(i)%32))
*_u16(a,uint32(c))=uint16(H)
t=g+3
if t!=s{c=c+i
g=t
continue
}
break
break
}
d=l0+1026
j=0
for{k=l1+j
u=k+769
I=int32(*_u8(a,uint32(u)))
J=int32(*_u8(a,uint32(k+768)))
K=I<<8&3840|J
*_u16(a,uint32(d-2))=uint16(K)
L=int32(*_u8(a,uint32(k+770)))
l=4
N=int32(*_u8(a,uint32(u)))
O=L<<(uint(l)%32)|int32(uint32(N)>>(uint(l)%32))
*_u16(a,uint32(d))=uint16(O)
v=j+3
if v!=384{d=d+l
j=v
continue
}
break
break
}
return
}
func Fn37095(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,T,U,V,x,d,i,j,k,y,W,z,e,A,B,l int32
var n,o,C,X,D,f,E,F,p,q,r,G,Y,H,g,Z int32
var aa,I,ab,ac,ad,J,s,K,ae,L,af,N,ag,O,ah,t int32
var P,Q,ai,u,v,w,R,aj,S,h,ak,al,am,b int32
c=0
if l0==c{b=c
goto a
}
if l2==0{goto i
}
V= *_i32(a,uint32(l0)+4)
switch V-1{case 0:goto j
default:case 17:b=c
goto a
}
h:s= *_i32(a,uint32(l0)+32)
if s==0{b=c
goto a
}
K= *_i32(a,uint32(s)+44)
if K==0{b=c
goto a
}
ae= *_i32(a,uint32(l0)+8)
L=Fn15517(m,K,ae,l1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if L==0{goto k
}
t=L
l:P= *_i32(a,uint32(t)+56)
if P==0{b=c
goto a
}
Q=Fn15433(m,l0,P)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if Q==0{b=c
goto a
}
u= *_i32(a,uint32(Q)+8)
if u==l2{goto m
}
if u==0{goto n
}
if l2==0{goto o
}
v=u
w=l2
p:R=int32(*_u8(a,uint32(v)))
aj=int32(*_u8(a,uint32(w)))
if R!=aj{goto q
}
S=1
if R!=0{v=v+S
w=w+S
goto p
}
h=1
c:if h==0{b=c
goto a
}
ak= *_i32(a,uint32(t)+48)
al=Fn15578(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
b=al
a:return b
i:T=Fn15438(m,l0,l1)
a=m.M
U=m.ExcPending
if U==0{return T
}
b:return 0
j:x= *_i32(a,uint32(l0)+44)
if x==0{goto h
}
d=x
r:i= *_i32(a,uint32(d)+8)
if i==l1{goto s
}
if i==0{goto t
}
if l1==0{goto u
}
j=i
k=l1
v:y=int32(*_u8(a,uint32(j)))
W=int32(*_u8(a,uint32(k)))
if y!=W{goto w
}
z=1
if y!=0{j=j+z
k=k+z
goto v
}
e=1
d:if e==0{goto e
}
A= *_i32(a,uint32(d)+36)
if A==0{goto x
}
F=A
y:p= *_i32(a,uint32(F)+8)
if p==l2{goto z
}
if p==0{goto A
}
if l2==0{goto B
}
q=p
r=l2
C:G=int32(*_u8(a,uint32(q)))
Y=int32(*_u8(a,uint32(r)))
if G!=Y{goto D
}
H=1
if G!=0{q=q+H
r=r+H
goto C
}
g=1
f:if g==0{goto e
}
E:Z= *_i32(a,uint32(l0)+32)
aa= *_i32(a,uint32(d)+12)
I=Fn15371(m,Z,aa,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if I!=0{b=I
goto a
}
ac=Fn15578(m,9844351)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return ac
e:J= *_i32(a,uint32(d)+24)
if J!=0{d=J
goto r
}
goto h
s:e=1
goto d
t:e=0
goto d
u:e=0
goto d
w:e=0
goto d
x:B= *_i32(a,uint32(l0)+36)
if B==0{goto e
}
l= *_i32(a,uint32(B)+8)
if l==l2{goto F
}
if l==0{goto G
}
if l2==0{goto H
}
n=l
o=l2
I:C=int32(*_u8(a,uint32(n)))
X=int32(*_u8(a,uint32(o)))
if C!=X{goto J
}
D=1
if C!=0{n=n+D
o=o+D
goto I
}
f=1
g:if f!=0{goto E
}
E= *_i32(a,uint32(d)+36)
if E==0{goto e
}
F=E
goto y
F:f=1
goto g
G:f=0
goto g
H:f=0
goto g
J:f=0
goto g
z:g=1
goto f
A:g=0
goto f
B:g=0
goto f
D:g=0
goto f
k:N= *_i32(a,uint32(s)+48)
if N==0{b=c
goto a
}
ag= *_i32(a,uint32(l0)+8)
O=Fn15517(m,N,ag,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if O==0{b=c
goto a
}
t=O
goto l
m:h=1
goto c
n:h=0
goto c
o:h=0
goto c
q:h=0
goto c
}
func Fn37230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,k,l,e,f,n,b,o,d,p,c,q,r,s,t int32
var u,v,w,x,g,y,z,h,A,B int32
var C,D,E int64
_=u
i=m.G0
j=m.G4
if i-j<65536{goto f
}
k=m.G0
m.G0=k-32
if l0==0{goto b
}
if l1==0{goto b
}
if l2==0{goto b
}
if l3==0{goto c
}
l= *_i32(a,uint32(l3)+100)
if l==0{goto c
}
e= *_i32(a,uint32(l3)+168)
if e!=0{goto g
}
c:f=0
Fn37099(m,l0,f,l2,9815154,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d:B=m.G0
m.G0=B+32
return
f:base.Wasm_trap_unreachable()
for{}
h:h=0
Fn37099(m,l0,h,l2,9796111,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
goto d
b:goto d
g:b= *_i32(a,uint32(l0)+88)
o= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
C= *_i64(a,uint32(b)+56)
D= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(b)+56)=D
E= *_i64(a,uint32(b)+68)
d=Fn16244(m,e,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=o
*_i64(a,uint32(b)+68)=E
*_i64(a,uint32(b)+56)=C
if d==0{goto h
}
c=Fn16151(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto i
}
g=0
Fn37099(m,l0,g,l2,9808626,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
j:Fn16142(m,d)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
i:r=int32(*_u8(a,uint32(c)))
if r!=0{goto k
}
e:w= *(*int32)(unsafe.Add(a,_consts[18]))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto j
k:s= *_i32(a,uint32(l0)+84)
t= *_i32(a,uint32(l3)+64)
u=Fn37238(m,l0,s,c,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
goto e
}
func Fn37420(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var r,s,t,u,v,w,x,C,i,j,y,k,l,D,h,f int32
var E,F,z,n,c,b,d,G,H,o,g,I,p,J,A,B int32
var q int32
var K,e int64
r=l2
s=18
K= *_i64(a,uint32(l0)+48)
if uint64(K)<=uint64(l1){i=s
goto a
}
t=base.I32_wrap_i64(l1)
u= *_i32(a,uint32(l0)+64)
v= *_i32(a,uint32(u+t<<4)+4)
if v!=0{j=v
goto b
}
w=u+t<<4
x= *_i32(a,uint32(w))
if x==0{i=s
goto a
}
C=int32(*_u8(a,uint32(w)+12))
if C&1==0{j=x
goto b
}
i=23
a:Fn37398(m,l0+8,i,0)
a=m.M
j=0
b:if j==0{q= -1
goto c
}
y= *_i32(a,uint32(l0)+24)
if y&2!=0{goto e
}
if y&8!=0{goto f
}
D= *_i32(a,uint32(l0)+64)
h=D+base.I32_wrap_i64(l1)<<4
f= *_i32(a,uint32(h))
if f==0{goto g
}
E= *_i32(a,uint32(f)+68)
F=int32(*_u8(a,uint32(f)+9))
z=E
n=F
h:c= *_i32(a,uint32(h)+4)
if base.B2i32(r==n)&base.B2i32(l3==z)==0{goto i
}
p=0
if c==p{q=p
goto c
}
J= *_i32(a,uint32(c))
A=J& -17
*_i32(a,uint32(c))=A
if A==0{goto j
}
*_i32(a,uint32(c)+68)=l3
*_u8(a,uint32(c+9))=uint8(n)
q=p
c:return q
e:k=l0+8
if k!=0{goto k
}
l:return-1
k: *_i32(a,uint32(k)+4)=0
*_i32(a,uint32(k))=25
goto l
f:l=l0+8
if l!=0{goto m
}
n:return-1
m: *_i32(a,uint32(l)+4)=0
*_i32(a,uint32(l))=34
goto n
g:z= -2118778880
n=3
goto h
i:if c!=0{g=c
goto d
}
b=Fn38022(m,104)
a=m.M
if b!=0{goto o
}
p: *_i32(a,uint32(h)+4)=b
if b!=0{g=b
goto d
}
o=l0+8
if o!=0{goto q
}
r:return-1
d: *_i32(a,uint32(g)+68)=l3
*_u8(a,uint32(g+9))=uint8(r)
I= *_i32(a,uint32(g))
*_i32(a,uint32(g))=I|16
return 0
o:if f!=0{goto s
}
e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)= -1
d=0
*_u16(a,uint32(b)+12)=uint16(d)
*_i32(a,uint32(b)+8)=656191
G=1
*_u16(a,uint32(b)+6)=uint16(G)
*_u8(a,uint32(b)+4)=uint8(d)
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+56)=e
*_u16(a,uint32(b)+64)=uint16(d)
*_i32(a,uint32(b)+88)=d
*_u16(a,uint32(b)+84)=uint16(d)
*_i32(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=e
*_i32(a,uint32(b)+68)= -2118778880
t:H=1
*_u8(a,uint32(b)+5)=uint8(H)
*_i32(a,uint32(b))=0
goto p
s:base.MemoryCopy(m,b,f,int32(104))
goto t
q: *_i32(a,uint32(o)+4)=0
*_i32(a,uint32(o))=14
goto r
j:if c!=0{goto u
}
v:B=0
*_i32(a,uint32(h)+4)=B
return B
u:Fn37382(m,c)
a=m.M
Fn38023(m,c)
a=m.M
goto v
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
